package p154

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p153"
	"sync/atomic"
	p "unsafe"
)

func Fn242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var al, aE, bv, e, f, aF, w, H, aG, aH, c, h, j, k, J, K i
	var L, N, O, x, g, b, P, am, Q, aI, bw, bx, aJ, by, an, d i
	var ao, aK, ap, l, aq, y, aL, aM, aN, aO, R, S, aP, aQ, bz, aR i
	var bA, T, aS, ar, n, as, z, aT, aU, aV, aW, U, V, aX, aY, bB i
	var aZ, bC, at, a0, W, au, a1, X, av, a2, Y, aw, a3, Z, ax, a4 i
	var a5, o, bD, bE, aa, ab, A, ac, a6, a7, ay, bF, az, a8, a9, aA i
	var q, aB, C, ba, bb, bc, bd, ad, ae, be, bf, bG, bg, bh, bi, aC i
	var r, aD, D, bj, bk, bl, bm, af, ag, bn, bo, bH, ah, bI, bJ, bp i
	var bK, bq, br, E, ai, bs, bL, bM, aj, F, ak, bt, G, s, t, bu i
	al = l0
	aE = 1
v:
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	e = al
	f = aE
	aF = bv
w:
	w = 0
	H = aF & 255
	switch H + -43 {
	case 0:
		goto x
	case 1:
		goto f
	case 2:
		goto y
	default:
	}
	aG = 1
	switch H + -58 {
	case 0, 1:
		goto f
	case 2, 3, 4, 5:
		c = e
		h = w
		j = aG
		goto c
	case 6:
		goto z
	default:
	}
	switch H + -32 {
	case 0:
		goto f
	case 1:
		goto A
	default:
	}
	if H != 0 {
		c = e
		h = w
		j = aG
		goto c
	}
	bu = f
B:
	return bu
C:
	bu = s
	goto B
d:
	if t&255 != 0 {
		e = G
		f = s
		aF = t
		goto w
	}
	goto C
g:
	F = g + b
D:
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	bt = ak + -32
	if 27 < u(bt) {
		goto E
	}
	if i(1)<<(uint(bt)%32)&201330689 != 0 {
		G = F
		s = aj
		t = ak
		goto d
	}
E:
	if ak == 0 {
		G = F
		s = aj
		t = ak
		goto d
	}
	F = F + 1
	goto D
n:
	aj = 0
	goto g
F:
	bL = Fn241(m, l1, l2)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL != 0 {
		aj = f
		goto g
	}
	goto n
f:
	al = e + 1
	aE = f
	goto v
c:
	k = 0
	J = k
	K = k
	L = k
	N = k
	O = k
	x = k
	g = c
G:
	b = 0
H:
	P = g + b
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	if u((am&223+-65)&255) < 26 {
		goto e
	}
	if u((am+-48)&255) < 10 {
		goto e
	}
	Q = am & 255
	aI = Q + -45
	if 16 < u(aI) {
		goto I
	}
	if i(1)<<(uint(aI)%32)&65539 != 0 {
		goto e
	}
I:
	if Q == 95 {
		goto e
	}
	if b != 0 {
		goto J
	}
	Fn2571(m)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	Fn2573(m, 527806, 1023, 202937)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aJ = 0
	Fn2574(m, 20, 280, aJ, aJ)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	return 0
z:
	aH = 1
	c = e + aH
	h = aH
	j = 5
	goto c
A:
	c = e + 1
	h = w
	j = 2
	goto c
x:
	c = e + 1
	h = w
	j = 4
	goto c
y:
	c = e + 1
	h = w
	j = 3
	goto c
b:
	bq = g + b
	if Q == 43 {
		goto K
	}
	br = bq
L:
	E = br
M:
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	bs = ai + -32
	if 27 < u(bs) {
		goto N
	}
	if i(1)<<(uint(bs)%32)&201330689 != 0 {
		G = E
		s = f
		t = ai
		goto d
	}
N:
	if ai == 0 {
		G = E
		s = f
		t = ai
		goto d
	}
	E = E + 1
	goto M
O:
	az = 1185
	switch b + -8 {
	case 0:
		goto P
	default:
		ah = az
	case 2:
		goto Q
	}
h:
	Fn2571(m)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	Fn2573(m, 527806, ah, 202937)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bp = 0
	Fn2574(m, 20, 280, bp, bp)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto n
R:
	Fn240(m, ac, W, X, Y, Z, A, ay, j, -1, l1, l2)
	a = m.M
	bF = i(*B(p.Add(a, u(P))))
	G = P
	s = f
	t = bF
	goto d
J:
	if h != 0 {
		goto O
	}
	an = l3
S:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	if d == 0 {
		goto b
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if b != 0 {
		goto T
	}
	aR = 0
U:
	if aR != 0 {
		goto V
	}
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao+b)), 0, 1))))
	if bA == 0 {
		goto o
	}
V:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if T == 0 {
		goto p
	}
	if b != 0 {
		goto W
	}
	aZ = 0
X:
	if aZ != 0 {
		goto p
	}
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(T+b)), 0, 1))))
	if bC == 0 {
		goto o
	}
p:
	an = an + 4
	goto S
e:
	b = b + 1
	goto H
a:
	return 0
Y:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if at == 0 {
		W = J
		goto q
	}
	if J != 0 {
		goto Z
	}
	W = at
q:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	if au == 0 {
		X = K
		goto r
	}
	if K != 0 {
		goto aa
	}
	X = au
r:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	if av == 0 {
		Y = L
		goto s
	}
	if L != 0 {
		goto ab
	}
	Y = av
s:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	if aw == 0 {
		Z = N
		goto t
	}
	if N != 0 {
		goto ac
	}
	Z = aw
t:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	a4 = ax & 31
	if a4 != 0 {
		goto ad
	}
	o = O
u:
	bD = *I(p.Add(a, u(d)))
	if bD == 0 {
		goto ae
	}
	bE = *I(p.Add(a, v(u(d))+12))
	A = x
	ac = bE
i:
	a6 = 32
	if o&a6 != 0 {
		goto af
	}
	a7 = o | a6
ag:
	if i(u(ax&32)>>5) != 0 {
		goto ah
	}
	ay = o
ai:
	if Q == 43 {
		J = W
		K = X
		L = Y
		N = Z
		O = ay
		x = A
		g = P + 1
		goto G
	}
	goto R
o:
	goto Y
T:
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if aK != 0 {
		goto aj
	}
	aP = ao
	aQ = 0
ak:
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 1))))
	aR = aQ - bz
	goto U
aj:
	ap = g + 1
	l = ao
	aq = b + -1
	y = aK
al:
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if y&255 != aL {
		R = l
		S = y
		goto j
	}
	if aL == 0 {
		R = l
		S = y
		goto j
	}
	if aq == 0 {
		R = l
		S = y
		goto j
	}
	aM = 1
	aN = l + aM
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 1))))
	if aO != 0 {
		ap = ap + aM
		l = aN
		aq = aq + -1
		y = aO
		goto al
	}
	R = aN
	S = 0
j:
	aP = R
	aQ = S & 255
	goto ak
W:
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if aS != 0 {
		goto am
	}
	aX = T
	aY = 0
an:
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 1))))
	aZ = aY - bB
	goto X
am:
	ar = g + 1
	n = T
	as = b + -1
	z = aS
ao:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if z&255 != aT {
		U = n
		V = z
		goto k
	}
	if aT == 0 {
		U = n
		V = z
		goto k
	}
	if as == 0 {
		U = n
		V = z
		goto k
	}
	aU = 1
	aV = n + aU
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))))
	if aW != 0 {
		ar = ar + aU
		n = aV
		as = as + -1
		z = aW
		goto ao
	}
	U = aV
	V = 0
k:
	aX = U
	aY = V & 255
	goto an
Z:
	a0 = at & J
	if a0 == 0 {
		goto b
	}
	W = a0
	goto q
aa:
	a1 = au & K
	if a1 == 0 {
		goto b
	}
	X = a1
	goto r
ab:
	a2 = av & L
	if a2 == 0 {
		goto b
	}
	Y = a2
	goto s
ac:
	a3 = aw & N
	if a3 == 0 {
		goto b
	}
	Z = a3
	goto t
ad:
	if O&31 == 0 {
		o = a4
		goto u
	}
	a5 = (ax | -32) & O
	if a5&31 == 0 {
		goto b
	}
	o = a5
	goto u
ae:
	aa = 0
	ab = *I(p.Add(a, v(u(d))+32))
	if ab == aa {
		A = x
		ac = aa
		goto i
	}
	if x == 0 {
		A = ab
		ac = aa
		goto i
	}
	if x != ab {
		goto b
	}
	A = ab
	ac = aa
	goto i
af:
	a7 = o
	goto ag
ah:
	ay = a7
	goto ai
P:
	bh = 887271
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if bi != 0 {
		goto ap
	}
	bn = bh
	bo = 0
aq:
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 1))))
	if bo-bH == 0 {
		goto F
	}
	ah = az
	goto h
Q:
	a8 = 1019862
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if a9 != 0 {
		goto ar
	}
	be = a8
	bf = 0
as:
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 1))))
	if bf-bG != 0 {
		ah = az
		goto h
	}
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 9, 1))))
	if u((bg+-54)&255) < 250 {
		ah = 1179
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 80, 4))) = bg + -48
	aj = f
	goto g
ar:
	aA = c + 1
	q = a8
	aB = 8
	C = a9
at:
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if C&255 != ba {
		ad = q
		ae = C
		goto l
	}
	if ba == 0 {
		ad = q
		ae = C
		goto l
	}
	if aB == 0 {
		ad = q
		ae = C
		goto l
	}
	bb = 1
	bc = q + bb
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))))
	if bd != 0 {
		aA = aA + bb
		q = bc
		aB = aB + -1
		C = bd
		goto at
	}
	ad = bc
	ae = 0
l:
	be = ad
	bf = ae & 255
	goto as
ap:
	aC = c + 1
	r = bh
	aD = 7
	D = bi
au:
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if D&255 != bj {
		af = r
		ag = D
		goto m
	}
	if bj == 0 {
		af = r
		ag = D
		goto m
	}
	if aD == 0 {
		af = r
		ag = D
		goto m
	}
	bk = 1
	bl = r + bk
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 1))))
	if bm != 0 {
		aC = aC + bk
		r = bl
		aD = aD + -1
		D = bm
		goto au
	}
	af = bl
	ag = 0
m:
	bn = af
	bo = ag & 255
	goto aq
K:
	br = bq + 1
	goto L
}
func Fn449(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var t, ao, e, ap, d, aq, L, N, ar, c, as, w, O, at, P, au i
	var Q, av, aw, R, S, ax, f, x, g, ay, az, y, T, z, h, k i
	var aA, aB, A, aC, aD, aE, aF, aG, aH, V, C, aI, aJ, W, aK, l i
	var D, n, aL, aM, E, X, aN, F, aO, aP, G, aQ, aR, Y, aS, aT i
	var aU, aV, o, aW, aX, Z, aY, aZ, a0, q, aa, a1, a2, ab, ac, a3 i
	var a4, a5, r, a6, a7, ad, ae, a8, a9, ba, H, K, bb, bc, af, bd i
	var s, be, bf, bg, ag i
	var ah, bh, ai, aj, ak, al, bi, am, an, bj, bk j
	t = 0
	ao = m.G0
	e = ao - 16
	m.G0 = e
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = ap
	d = Fn1116(m, t, e+12, l2, 9369728)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if d == 0 {
		s = t
		goto c
	}
	if l0 == 0 {
		goto j
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if L != 0 {
		c = L
		goto k
	}
j:
	N = Fn454(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if N == 0 {
		s = t
		goto c
	}
	c = N
k:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if as == 1 {
		goto l
	}
	H = 286
	K = 254
d:
	Fn2571(m)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Fn2573(m, 532274, H, 38494)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	af = 0
	Fn2574(m, 20, K, af, af)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
b:
	s = c
c:
	Fn1129(m, d, 9369728)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if l0 == 0 {
		goto m
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if bf == s {
		goto n
	}
m:
	Fn456(m, s)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
n:
	ag = 0
o:
	m.G0 = e + 16
	return ag
a:
	return 0
l:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	O = w >> 8
	if O == 3 {
		goto e
	}
	if O == 254 {
		goto e
	}
	if w != 256 {
		H = 293
		K = 259
		goto d
	}
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = w
	at = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 716, 4))) = at
	P = *I(p.Add(a, v(u(d))+8))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if au != 2 {
		H = 302
		K = 137
		goto d
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 1, 1))))
	R = av<<8 | aw | 50331648
	*I(p.Add(a, v(u(c))+712)) = R
	S = Fn154(m, R)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+708)) = S
	if S == 0 {
		goto b
	}
	f = *I(p.Add(a, v(u(d))+20))
	x = 0
	if f == x {
		y = x
		goto f
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if g == 0 {
		y = x
		goto f
	}
	if 32 < u(g) {
		T = 0
		goto p
	}
	if g == 0 {
		goto q
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	base.MemoryCopy(m, c+588, ay, g)
q:
	az = *I(p.Add(a, u(f)))
	y = az
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+584)), 0, 4))) = y
	T = 1
p:
	if T == 0 {
		goto b
	}
	z = 0
	h = *I(p.Add(a, v(u(d))+16))
	if h == z {
		A = z
		goto g
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if k == 0 {
		A = z
		goto g
	}
	if 512 < u(k) {
		goto b
	}
	if k == 0 {
		goto r
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	base.MemoryCopy(m, c+72, aA, k)
r:
	aB = *I(p.Add(a, u(h)))
	A = aB
g:
	*I(p.Add(a, v(u(c))+4)) = A
	ah = *J(p.Add(a, v(u(d))+32))
	if ah == 0 {
		goto s
	}
	ai = ah * 1000000000
t:
	*J(p.Add(a, v(u(c))+688)) = ai
	aj = *J(p.Add(a, v(u(d))+40))
	if aj == 0 {
		goto u
	}
	ak = aj * 1000000000
v:
	*J(p.Add(a, v(u(c))+680)) = ak
	al = *J(p.Add(a, v(u(c))+688))
	bi = *J(p.Add(a, v(u(c))+680))
	am = al + bi
	if v(am) < v(al) {
		goto w
	}
	an = am
x:
	*J(p.Add(a, v(u(c))+696)) = an
	aD = *I(p.Add(a, v(u(c))+664))
	Fn5659(m, aD)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *I(p.Add(a, v(u(d))+48))
	*I(p.Add(a, v(u(c))+664)) = aF
	*I(p.Add(a, v(u(d))+48)) = 0
	aG = *I(p.Add(a, v(u(c))+660))
	Fn3229(m, aG)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	V = 0
	*I(p.Add(a, v(u(c))+660)) = V
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	if C == V {
		goto y
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = aI
	aJ = *I(p.Add(a, u(C)))
	W = Fn5633(m, 0, e+8, aJ, l3, l4)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+660)) = W
	if W == 0 {
		goto b
	}
y:
	l = *I(p.Add(a, v(u(d))+52))
	D = 0
	if l == D {
		E = D
		goto h
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if n == 0 {
		E = D
		goto h
	}
	if 32 < u(n) {
		X = 0
		goto z
	}
	if n == 0 {
		goto A
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	base.MemoryCopy(m, c+624, aL, n)
A:
	aM = *I(p.Add(a, u(l)))
	E = aM
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+620)), 0, 4))) = E
	X = 1
z:
	if X == 0 {
		goto b
	}
	aN = *I(p.Add(a, v(u(d))+56))
	*I(p.Add(a, v(u(c))+672)) = aN
	F = *I(p.Add(a, v(u(d))+60))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 728, 4)))
	Fn3734(m, aO, 532274, 231)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	G = 0
	*I(p.Add(a, v(u(c))+728)) = G
	if F == G {
		goto B
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	aR = *I(p.Add(a, u(F)))
	Y = Fn3748(m, aQ, aR, 532274, 235)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+728)) = Y
	if Y == 0 {
		goto b
	}
B:
	bj = *J(p.Add(a, v(u(d))+64))
	*U(p.Add(a, base.MemoryEA(m, v(u(c)), 740, 4))) = u(bj)
	aT = *I(p.Add(a, v(u(d))+72))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 744, 4))) = aT
	aU = *I(p.Add(a, v(u(c))+732))
	Fn3734(m, aU, 532274, 371)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(d))+76))
	if o == 0 {
		Z = G
		goto C
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	*I(p.Add(a, v(u(c))+736)) = aW
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	*I(p.Add(a, v(u(o))+8)) = 0
	Z = aX
C:
	*I(p.Add(a, v(u(c))+732)) = Z
	bk = *J(p.Add(a, v(u(d))+80))
	*U(p.Add(a, base.MemoryEA(m, v(u(c)), 772, 4))) = u(bk)
	aY = *I(p.Add(a, v(u(d))+88))
	*I(p.Add(a, v(u(c))+748)) = aY
	aZ = *I(p.Add(a, v(u(c))+752))
	Fn3734(m, aZ, 532274, 399)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	q = *I(p.Add(a, v(u(d))+92))
	if q != 0 {
		goto D
	}
	aa = 0
	ab = aa
	ac = aa
E:
	*I(p.Add(a, v(u(c))+756)) = ac
	*I(p.Add(a, v(u(c))+752)) = ab
	a3 = *I(p.Add(a, v(u(d))+96))
	*B(p.Add(a, v(u(c))+760)) = b(a3)
	a4 = *I(p.Add(a, v(u(c))+764))
	Fn3734(m, a4, 532274, 411)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(d))+100))
	if r != 0 {
		goto F
	}
	ad = 0
	ae = 0
G:
	*I(p.Add(a, v(u(c))+768)) = ae
	*I(p.Add(a, v(u(c))+764)) = ad
	Fn1129(m, d, 9369728)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if l0 == 0 {
		goto i
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if a9 != 0 {
		goto i
	}
	*I(p.Add(a, u(l0))) = c
i:
	ba = *I(p.Add(a, v(u(e))+12))
	*I(p.Add(a, u(l1))) = ba
	ag = c
	goto o
s:
	bh = Fn4041(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	ai = bh
	goto t
u:
	ak = 3000000000
	goto v
w:
	an = -1
	goto x
D:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	*I(p.Add(a, v(u(q))+8)) = 0
	a2 = *I(p.Add(a, u(q)))
	ab = a1
	ac = a2
	goto E
F:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	*I(p.Add(a, v(u(r))+8)) = 0
	a7 = *I(p.Add(a, u(r)))
	ad = a6
	ae = a7
	goto G
}
func Fn2162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var H, J, K, L, N, O, P, Q, R, S, T, c, f, U, d, V i
	var n, W, g, X, h, Y, o, Z, e, aa, ab, ac, ad, ae, af, ag i
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw i
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM i
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 i
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi i
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by i
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, q, r, bM i
	var bN, bO, s, bP, bQ, bR, t, w, bS, bT, bU, x, bV, bW, bX, bY i
	var bZ, b0, b1, b2, b3, y, b4, z, b5, b6, b7, b8, A, b, B, b9 i
	var C, ca, j, D, E, F, k, l, cb, cc, G i
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	if base.B2i32(J == 0) == 0 {
		goto f
	}
	K = Fn2064(m, l0, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return K
f:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	if base.B2i32(O == 0) == 0 {
		goto g
	}
	P = Fn2037(m, l1, l3)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto h
	}
	return 0
a:
	return 0
g:
	Fn1421(m, l4)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	c = 0
	f = Fn1423(m, l4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	d = Fn1423(m, l4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	n = Fn1423(m, l4)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	g = Fn1423(m, l4)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	h = Fn1423(m, l4)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	o = Fn1423(m, l4)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	e = Fn1423(m, l4)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if e == 0 {
		b = c
		goto b
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	ad = Fn1449(m, h, ab, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		b = c
		goto b
	}
	af = *I(p.Add(a, v(u(l1))+8))
	ag = *I(p.Add(a, u(l0)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 128, 4)))
	ai = m.T0[ah].(func(*base.Module, i, i, i, i, i) i)(m, l0, e, af, h, l4)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		b = c
		goto b
	}
	ak = *I(p.Add(a, v(u(l2))+16))
	al = *I(p.Add(a, u(l0)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 128, 4)))
	an = m.T0[am].(func(*base.Module, i, i, i, i, i) i)(m, l0, e, ak, e, l4)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		b = c
		goto b
	}
	ap = *I(p.Add(a, v(u(l1))+16))
	aq = *I(p.Add(a, u(l0)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 128, 4)))
	as = m.T0[ar].(func(*base.Module, i, i, i, i, i) i)(m, l0, o, ap, e, l4)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		b = c
		goto b
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	av = *I(p.Add(a, v(u(l0))+40))
	aw = Fn1449(m, d, au, av)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		b = c
		goto b
	}
	ay = *I(p.Add(a, v(u(l2))+16))
	az = *I(p.Add(a, u(l0)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 128, 4)))
	aB = m.T0[aA].(func(*base.Module, i, i, i, i, i) i)(m, l0, d, ay, d, l4)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		b = c
		goto b
	}
	aD = *I(p.Add(a, v(u(l1))+16))
	aE = *I(p.Add(a, u(l0)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 132, 4)))
	aG = m.T0[aF].(func(*base.Module, i, i, i, i) i)(m, l0, g, aD, l4)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		b = c
		goto b
	}
	aI = *I(p.Add(a, u(l0)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 128, 4)))
	aK = m.T0[aJ].(func(*base.Module, i, i, i, i, i) i)(m, l0, n, g, d, l4)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		b = c
		goto b
	}
	aM = *I(p.Add(a, v(u(l1))+16))
	aN = *I(p.Add(a, v(u(l0))+68))
	aO = *I(p.Add(a, u(l0)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 128, 4)))
	aQ = m.T0[aP].(func(*base.Module, i, i, i, i, i) i)(m, l0, e, aM, aN, l4)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		b = c
		goto b
	}
	aS = *I(p.Add(a, v(u(l3))+8))
	aT = *I(p.Add(a, v(u(l1))+8))
	aU = *I(p.Add(a, u(l0)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 128, 4)))
	aW = m.T0[aV].(func(*base.Module, i, i, i, i, i) i)(m, l0, d, aS, aT, l4)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		b = c
		goto b
	}
	aY = *I(p.Add(a, v(u(l0))+40))
	aZ = Fn1443(m, d, d, e, aY)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		b = c
		goto b
	}
	a1 = *I(p.Add(a, v(u(l2))+16))
	a2 = *I(p.Add(a, u(l0)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 128, 4)))
	a4 = m.T0[a3].(func(*base.Module, i, i, i, i, i) i)(m, l0, d, a1, d, l4)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 == 0 {
		b = c
		goto b
	}
	a6 = *I(p.Add(a, v(u(l3))+8))
	a7 = *I(p.Add(a, v(u(l1))+16))
	a8 = *I(p.Add(a, u(l0)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 128, 4)))
	ba = m.T0[a9].(func(*base.Module, i, i, i, i, i) i)(m, l0, f, a6, a7, l4)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba == 0 {
		b = c
		goto b
	}
	bc = *I(p.Add(a, v(u(l1))+8))
	bd = *I(p.Add(a, v(u(l0))+40))
	be = Fn1443(m, e, bc, f, bd)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be == 0 {
		b = c
		goto b
	}
	bg = *I(p.Add(a, u(l0)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 128, 4)))
	bi = m.T0[bh].(func(*base.Module, i, i, i, i, i) i)(m, l0, e, e, d, l4)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 0 {
		b = c
		goto b
	}
	bk = *I(p.Add(a, v(u(l0))+40))
	bl = Fn1443(m, e, e, n, bk)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl == 0 {
		b = c
		goto b
	}
	bn = *I(p.Add(a, v(u(l1))+8))
	bo = *I(p.Add(a, v(u(l0))+40))
	bp = Fn1446(m, f, f, bn, bo)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp == 0 {
		b = c
		goto b
	}
	br = *I(p.Add(a, u(l0)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 132, 4)))
	bt = m.T0[bs].(func(*base.Module, i, i, i, i) i)(m, l0, f, f, l4)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt == 0 {
		b = c
		goto b
	}
	bv = *I(p.Add(a, v(u(l2))+8))
	bw = *I(p.Add(a, u(l0)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 128, 4)))
	by = m.T0[bx].(func(*base.Module, i, i, i, i, i) i)(m, l0, f, f, bv, l4)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by == 0 {
		b = c
		goto b
	}
	bA = *I(p.Add(a, v(u(l0))+40))
	bB = Fn1446(m, f, e, f, bA)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB == 0 {
		b = c
		goto b
	}
	bD = *I(p.Add(a, v(u(l2))+16))
	bE = *I(p.Add(a, u(l0)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 128, 4)))
	bG = m.T0[bF].(func(*base.Module, i, i, i, i, i) i)(m, l0, d, bD, h, l4)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG == 0 {
		b = c
		goto b
	}
	bI = *I(p.Add(a, u(l0)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 128, 4)))
	bK = m.T0[bJ].(func(*base.Module, i, i, i, i, i) i)(m, l0, d, g, d, l4)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK == 0 {
		b = c
		goto b
	}
	q = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 148, 4)))
	if r == 0 {
		s = q
		goto i
	}
	bM = m.T0[r].(func(*base.Module, i, i, i, i) i)(m, l0, d, d, l4)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM == 0 {
		b = c
		goto b
	}
	bO = *I(p.Add(a, u(l0)))
	s = bO
i:
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 140, 4)))
	bQ = m.T0[bP].(func(*base.Module, i, i, i, i) i)(m, l0, d, d, l4)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ == 0 {
		b = c
		goto b
	}
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 144, 4)))
	if w == 0 {
		x = t
		goto j
	}
	bS = m.T0[w].(func(*base.Module, i, i, i, i) i)(m, l0, d, d, l4)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if bS == 0 {
		b = c
		goto b
	}
	bU = *I(p.Add(a, u(l0)))
	x = bU
j:
	bV = *I(p.Add(a, v(u(l1))+8))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 128, 4)))
	bX = m.T0[bW].(func(*base.Module, i, i, i, i, i) i)(m, l0, bV, o, d, l4)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX == 0 {
		b = c
		goto b
	}
	bZ = *I(p.Add(a, v(u(l1))+12))
	b0 = *I(p.Add(a, u(l0)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 128, 4)))
	b2 = m.T0[b1].(func(*base.Module, i, i, i, i, i) i)(m, l0, bZ, f, d, l4)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 == 0 {
		b = c
		goto b
	}
	y = *I(p.Add(a, v(u(l1))+16))
	b4 = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 152, 4)))
	if z == 0 {
		goto k
	}
	b5 = m.T0[z].(func(*base.Module, i, i, i) i)(m, l0, y, l4)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 != 0 {
		goto c
	}
	b = c
b:
	if l4 == 0 {
		goto d
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 36, 4)))
	if B == 0 {
		goto l
	}
	*I(p.Add(a, v(u(l4))+36)) = B + -1
m:
	return b
h:
	R = Fn2072(m, l0, l1, l4)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	return base.B2i32(R != 0)
c:
	A = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4))) = A
	b = A
	goto b
k:
	b7 = Fn1373(m, y, 1)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if b7 == 0 {
		b = c
		goto b
	}
	goto c
d:
	goto m
l:
	b9 = *I(p.Add(a, v(u(l4))+24))
	C = b9 + -1
	*I(p.Add(a, v(u(l4))+24)) = C
	ca = *I(p.Add(a, v(u(l4))+20))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(ca+C<<2)), 0, 4)))
	D = *I(p.Add(a, v(u(l4))+32))
	if u(D) <= u(j) {
		goto e
	}
	E = *I(p.Add(a, v(u(l4))+12))
	F = j - D
	*I(p.Add(a, v(u(l4))+12)) = E + F
	k = F
	l = (E + -1) & 15
n:
	if k == 0 {
		goto e
	}
	if l != 0 {
		goto o
	}
	cb = *I(p.Add(a, v(u(l4))+4))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(cb)), 320, 4)))
	*I(p.Add(a, v(u(l4))+4)) = cc
	G = 15
p:
	k = k + 1
	l = G
	goto n
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 40, 4))) = 0
	*I(p.Add(a, v(u(l4))+32)) = j
	goto d
o:
	G = l + -1
	goto p
}
func Fn2851(m *base.Module, l0 int32) int32 {
	a := m.M
	var aI, b, q, aJ, aK, ab, aL, ac, f, x, ad, ae, aM, y, g, aN i
	var z, d, aO, aP, aQ, c, aR, aS, aT, aU, A, C, af, D, ag, aV i
	var aW, ah, r, E, aX, F, aY, ai, aj, aZ, ak, a0, a1, a2, al, s i
	var G, a3, H, a4, am, an, a5, ao, a6, a7, a8, a9, ba, ap, bb, bc i
	var aq, bd, be, ar, bf, bg, bh, K, bi, as, at, bj, h, k, L, au i
	var bk, av, aw, l, ax, bl, ay, bm, e, n, bn, bo, N, bp, O, bq i
	var az, t, P, br, Q, bs, R, T, aA, U, bt, aB, aC, bu, bv, bw i
	var bx, V, W, X, by, bz, aD, o, Y, w, bA, bB, aE, bC, bD, Z i
	var bE, bF, aF, bG, bH, bI, aa i
	var bJ, bK, bL, bM, bN, aG, bO, bP, bQ, aH j
	_, _, _ = by, bC, bE
	aI = m.G0
	b = aI - 240
	m.G0 = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if q != 0 {
		goto l
	}
	aJ = *I(p.Add(a, u(l0)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 8, 4)))
	if aK != 0 {
		goto m
	}
	ab = -1
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = ab
l:
	aL = *I(p.Add(a, v(u(l0))+8))
	ac = 1
	f = aL
b:
	if f < 1 {
		o = 0
		Y = ac
		w = -1
		goto d
	}
	x = 0
	if q == x {
		y = x
		goto e
	}
	ad = 0
	ae = *I(p.Add(a, v(u(l0))+16))
	if ae == ad {
		y = ad
		goto e
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	y = aM
e:
	g = 0
	aN = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 12, 4)))
	d = f + -1
	if z == g {
		c = g
		goto c
	}
	if d < 0 {
		c = g
		goto c
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if aO <= d {
		c = 0
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP+d<<2)), 0, 4)))
	c = aQ
c:
	if c == 0 {
		A = x
		C = g
		af = g
		D = g
		goto o
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	aS = *I(p.Add(a, v(u(c))+8))
	aT = *I(p.Add(a, v(u(c))+4))
	aU = *I(p.Add(a, u(c)))
	A = aS
	C = aU
	af = aT
	D = aR
o:
	base.MemoryFill(m, b+36, i(0), i(36))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = c
	*I(p.Add(a, v(u(b))+40)) = d
	ag = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+32)) = ag
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = aV
	aW = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(b))+44)) = aW + 1
	if q != 0 {
		goto p
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4)))
	if ah == 0 {
		goto f
	}
	r = A
	E = ah
q:
	aX = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	F = Fn3556(m, aX)
	a = m.M
	aY = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	ai = Fn3556(m, aY)
	a = m.M
	if F != ai {
		ak = ai
		goto r
	}
	aj = 1
	aZ = i(*B(p.Add(a, u(r))))
	if aZ != 0 {
		r = r + aj
		E = E + aj
		goto q
	}
	ak = F
r:
	if F-ak != 0 {
		f = d
		goto b
	}
f:
	a2 = *I(p.Add(a, u(l0)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 8, 4)))
	if al == 0 {
		goto g
	}
	if D == 0 {
		goto g
	}
	s = al
	G = D
s:
	a3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	H = Fn3556(m, a3)
	a = m.M
	a4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	am = Fn3556(m, a4)
	a = m.M
	if H != am {
		ao = am
		goto t
	}
	an = 1
	a5 = i(*B(p.Add(a, u(s))))
	if a5 != 0 {
		s = s + an
		G = G + an
		goto s
	}
	ao = H
t:
	if H-ao != 0 {
		f = d
		goto b
	}
	a6 = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = a6 + 1
g:
	a7 = Fn2851(m, b+32)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = a9
	bJ = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 8))) = bJ
	switch a7 + 1 {
	case 0:
		goto u
	case 1:
		f = d
		goto b
	case 2:
		goto v
	default:
	}
	az = 0
	t = az
	P = az
h:
	if q != 0 {
		goto w
	}
	br = *I(p.Add(a, v(u(l0))+4))
	T = 0
	aA = br
x:
	U = Fn2326(m, aA)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if U != 0 {
		goto y
	}
	aB = 0
	V = T
	W = aB
	X = aB
i:
	by = Fn2325(m, X)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+24)) = c
	o = V
	Y = base.B2i32(t == 0)
	w = W
d:
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	Fn3734(m, bA, 531123, 684)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	aE = 0
	*I(p.Add(a, v(u(l0))+28)) = aE
	if o == aE {
		goto z
	}
	bC = Fn1277(m, o, 115, 0, b+12)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	bQ = *J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 8))) = base.I64_rotl(bQ, j(32))
	aH = 0
	*J(p.Add(a, u(Z))) = aH
	*J(p.Add(a, base.MemoryEA(m, v(u(Z+8)), 0, 8))) = aH
z:
	bE = Fn1260(m, o)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if Y != 0 {
		aa = w
		goto j
	}
	aF = *I(p.Add(a, u(l0)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 24, 4)))
	bH = *I(p.Add(a, v(u(aF))+20))
	m.T0[bH].(func(*base.Module, i))(m, bG)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aa = w
j:
	m.G0 = b + 240
	return aa
m:
	ab = 0
	goto n
k:
	o = 0
	Y = ac
	w = aD
	goto d
v:
	bf = *I(p.Add(a, v(u(l0))+28))
	if bf != 0 {
		goto A
	}
	Fn2571(m)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Fn2573(m, 531123, 614, 115796)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	K = 0
	Fn2574(m, 59, 786691, K, K)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	aD = K
	goto k
u:
	ba = *I(p.Add(a, v(u(l0))+20))
	if ba != 0 {
		goto B
	}
	aa = 0
	goto j
p:
	a0 = Fn2880(m, y, A)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		f = d
		goto b
	}
	goto f
a:
	return 0
B:
	ap = *I(p.Add(a, u(l0)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 24, 4)))
	bc = *I(p.Add(a, v(u(ap))+16))
	aq = m.T0[bc].(func(*base.Module, i, i) i)(m, c, bb)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = be
	ar = 0
	if aq != 0 {
		t = aq
		P = ar
		goto h
	}
	aD = ar
	goto k
A:
	as = 0
	at = *I(p.Add(a, v(u(l0))+24))
	if at == as {
		h = as
		goto C
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 12, 4)))
	h = bj
C:
	k = b + 32
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	au = 0
	if L == au {
		av = au
		goto D
	}
	bk = Fn9478(m, L)
	a = m.M
	av = bk
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4))) = -1
	*I(p.Add(a, v(u(k))+12)) = av
	*I(p.Add(a, v(u(k))+8)) = L
	*I(p.Add(a, v(u(k))+4)) = 4
	*I(p.Add(a, u(k))) = 390063
	aw = b + 52
	if h == 0 {
		e = aw
		goto E
	}
	l = b + 12
	ax = 0
	if h == ax {
		ay = ax
		goto F
	}
	bl = Fn9478(m, h)
	a = m.M
	ay = bl
F:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4))) = -1
	*I(p.Add(a, v(u(l))+12)) = ay
	*I(p.Add(a, v(u(l))+8)) = h
	*I(p.Add(a, v(u(l))+4)) = 4
	*I(p.Add(a, u(l))) = 384686
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 4))) = bm
	bK = *J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 8))) = bK
	bL = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 8))) = bL
	e = b + 72
E:
	n = b + 12
	bn = *I(p.Add(a, v(u(l0))+28))
	bo = *I(p.Add(a, v(u(l0))+32))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4))) = -1
	*I(p.Add(a, v(u(n))+12)) = bo
	*I(p.Add(a, v(u(n))+8)) = bn
	*I(p.Add(a, v(u(n))+4)) = 5
	*I(p.Add(a, u(n))) = 538467
	N = b + 28
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 4))) = bp
	O = b + 20
	bM = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 8))) = bM
	bN = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = bN
	aG = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 8))) = aG
	*I(p.Add(a, u(N))) = 0
	*J(p.Add(a, u(O))) = aG
	bq = *I(p.Add(a, u(N)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+36)), 0, 4))) = bq
	bO = *J(p.Add(a, u(O)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+28)), 0, 8))) = bO
	bP = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 8))) = bP
	t = 0
	P = b + 32
	goto h
w:
	Q = Fn1259(m, 9376944)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if Q != 0 {
		T = Q
		aA = Q
		goto x
	}
	R = 0
	V = R
	W = R
	X = R
	goto i
y:
	aC = *I(p.Add(a, u(l0)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 52, 4)))
	bw = m.T0[bv].(func(*base.Module, i, i, i, i, i, i, i) i)(m, af, U, t, P, bu, 833, aC+28)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	V = T
	W = bw
	X = U
	goto i
}
func Fn5412(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ay, c, V, W, g, az, X, aA, aB, aC, aD, aE, aF, Y, Z, d i
	var aa, ab, k, F, ac, aG, ad, G, K, aH, aI, aJ, e, aK, ae, aL i
	var af, aM, aN, aO, aP, L, z, ag, N, l, ah, aQ, O, A, n, aR i
	var aS, aT, aU, ai, aj, C, ak, o, q, aV, al, am, P, an, Q, aW i
	var aX, aY, ao, ap, aZ, aq, ar, as, a0, a1, a2, r, f, a3, D, a4 i
	var at, au, a5, a6, a7, R, S, a8, a9, ba, bb, s, bc, E, T, bd i
	var be, t, w, x, bf, bg, U, bh, bi, y i
	var av, aw, ax j
	_, _ = aO, bd
	ay = m.G0
	c = ay - 96
	m.G0 = c
	if l1 != 0 {
		goto m
	}
	V = 524295
	W = 175
	g = Fn1489(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if g != 0 {
		goto n
	}
	t = V
	w = W
	x = 0
b:
	Fn2571(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	Fn2573(m, 526857, w, 394429)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	U = 0
	Fn2574(m, 11, t, U, U)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	Fn1490(m, x)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	y = U
c:
	m.G0 = c + 96
	return y
g:
	bd = Fn9466(m, E, 930960, T)
	a = m.M
	be = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(E+T+-1)), 0, 1))) = b(be)
	y = E
	goto c
h:
	aa = 0
	ab = -1
	k = aa
	F = aa
o:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if ac != 0 {
		goto p
	}
	ad = -1
q:
	if ad <= k {
		goto r
	}
	G = *I(p.Add(a, u(l0)))
	K = 0
	if G == K {
		e = K
		goto d
	}
	if k < 0 {
		e = K
		goto d
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if aH <= k {
		e = 0
		goto d
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI+k<<2)), 0, 4)))
	e = aJ
d:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ae = Fn4149(m, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if ae == 0 {
		goto s
	}
	af = Fn4140(m, ae)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if af != 0 {
		L = af
		goto t
	}
s:
	aN = *I(p.Add(a, u(e)))
	aO = Fn1105(m, c, 80, aN)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	L = c
t:
	z = Fn9478(m, L)
	a = m.M
	ag = 134
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if l <= 1048576 {
		goto u
	}
	t = ag
	w = 75
	x = d
	goto b
m:
	if l2 != 0 {
		goto v
	}
	y = 0
	goto c
n:
	X = 200
	aA = Fn1491(m, g, X)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		t = V
		w = W
		x = g
		goto b
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 1))) = b(aD)
	if l0 != 0 {
		Z = X
		d = g
		goto h
	}
	aE = *I(p.Add(a, v(u(g))+4))
	Fn3734(m, g, 526857, 54)
	a = m.M
	aF = m.ExcPending
	if aF == 0 {
		E = aE
		T = 200
		goto g
	}
a:
	return 0
v:
	Y = 0
	if l0 == Y {
		E = l1
		T = l2
		goto g
	}
	Z = l2
	d = Y
	goto h
e:
	if k != 0 {
		y = s
		goto c
	}
	bc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(bc)
	y = s
	goto c
r:
	if d == 0 {
		s = l1
		goto e
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn3734(m, d, 526857, 168)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	s = ba
	goto e
p:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	ad = aG
	goto q
u:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	if l&3 != 0 {
		goto i
	}
	aQ = *I(p.Add(a, v(u(N))+4))
	if aQ != 27 {
		goto i
	}
	av = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 8))) = av
	*J(p.Add(a, v(u(c))+80)) = av
	O = 0
	if O < l {
		goto w
	}
	A = O
x:
	n = O
y:
	if A == n {
		goto z
	}
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah+n)), 0, 1))))
	if aR == 0 {
		goto A
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+80|n&3<<2)), 0, 4))) = 1
A:
	n = n + 1
	goto y
f:
	ak = 0
	o = ak
	q = ak
B:
	if C == o {
		goto C
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(c+80|o&3<<2)), 0, 4)))
	if aV == 0 {
		P = q
		goto j
	}
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah+o)), 0, 1))))
	switch al + -43 {
	case 0, 4:
		goto D
	default:
	}
	if u((al+-127)&255) < 161 {
		goto E
	}
	am = 1
F:
	P = am + q
j:
	o = o + 1
	q = P
	goto B
i:
	ax = 4294967297
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 8))) = ax
	*J(p.Add(a, v(u(c))+80)) = ax
	ai = 0
	if ai < l {
		goto G
	}
	aj = ai
H:
	C = aj
	goto f
w:
	A = l
	goto x
z:
	aS = *I(p.Add(a, v(u(c))+84))
	aT = *I(p.Add(a, v(u(c))+80))
	aU = *I(p.Add(a, v(u(c))+88))
	if aS|aT|aU != 0 {
		aw = 4294967297
		*J(p.Add(a, v(u(c))+88)) = aw
		*J(p.Add(a, v(u(c))+80)) = aw
		C = A
		goto f
	}
	*J(p.Add(a, v(u(c))+88)) = 4294967296
	*J(p.Add(a, v(u(c))+80)) = 0
	C = A
	goto f
G:
	aj = l
	goto H
C:
	an = F + z + q
	Q = an + 2
	if Q <= 1048576 {
		goto I
	}
	t = ag
	w = 116
	x = d
	goto b
D:
	P = q + 2
	goto j
E:
	am = 4
	goto F
I:
	if d == 0 {
		goto J
	}
	aW = Fn1491(m, d, an+3)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW != 0 {
		goto K
	}
	t = 524295
	w = 175
	x = d
	goto b
k:
	ap = ao + F
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if ab == aZ {
		goto L
	}
	aq = 47
M:
	*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 1))) = b(aq)
	ar = ap + 1
	if z == 0 {
		goto N
	}
	base.MemoryCopy(m, ar, L, z)
N:
	as = ar + z
	a0 = 61
	*B(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 1))) = b(a0)
	a1 = *I(p.Add(a, v(u(e))+4))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 8, 4)))
	r = 0
	f = as + 1
O:
	if C == r {
		goto P
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(c+80|r&3<<2)), 0, 4)))
	if a3 == 0 {
		S = f
		goto l
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(a2+r)), 0, 1))))
	if 160 < u((D+-127)&255) {
		goto Q
	}
	a4 = 30812
	*H(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 2))) = h(a4)
	at = f + 2
	au = D & 255
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(au&15)), 9514224, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(at)), 1, 1))) = b(a5)
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(au)>>4))), 9514224, 1))))
	*B(p.Add(a, u(at))) = b(a6)
	S = f + 4
l:
	r = r + 1
	f = S
	goto O
K:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	ao = aY
	goto k
J:
	if Q < Z {
		ao = l1
		goto k
	}
	s = l1
	goto e
L:
	aq = 43
	goto M
P:
	a8 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(a8)
	a9 = *I(p.Add(a, v(u(e))+8))
	ab = a9
	k = k + 1
	F = Q
	goto o
Q:
	if D&123 != 43 {
		R = f
		goto R
	}
	a7 = 92
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(a7)
	R = f + 1
R:
	*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))) = b(D)
	S = R + 1
	goto l
}
func Fn8262(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aj, c, A, ak, al, am, an, C, ao, D, d, E, ap, aq, ar, as i
	var F, at, G, h, au, av, aw, ax, H, J, ay, az, aA, aB, K, L i
	var aC, aD, aE, aF, N, O, e, aG, aH, aI, aJ, aK, aL, P, aM, aN i
	var aO, aP, aQ, Q, f, R, k, l, aR, aS, T, V, aT, aU, aV, aW i
	var W, n, o, g, w, q, X, r, s, aX, aY, Y, Z, aZ, aa, a0 i
	var ab, a1, a2, ac, a3, ad, ae, a4, af, ag, x, y, a5, a6, a7, a8 i
	var a9, ah, z, ba, bb, bc, bd, be, t, ai, bf, bg, bh i
	var bi j
	_ = aA
	aj = m.G0
	c = aj - 32
	m.G0 = c
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	ak = 17640416
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = ak
	al = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640416), 4)))))
	if al == -1 {
		goto h
	}
	*I(p.Add(a, v(u(c))+12)) = c + 24
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = c + 12
	Fn7918(m, 17640416, c+28, 3642)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
h:
	an = *I(p.Add(a, base.MemoryEA(m, 4, 17640416, 4)))
	C = an + -1
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4)))
	D = *I(p.Add(a, v(u(A))+8))
	if u((ao-D)>>2) <= u(C) {
		goto c
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(D+C<<2)), 0, 4)))
	if d == 0 {
		goto c
	}
	E = *I(p.Add(a, u(l6)))
	ap = 17640472
	*I(p.Add(a, v(u(c))+24)) = ap
	aq = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640472), 4)))))
	if aq == -1 {
		goto i
	}
	*I(p.Add(a, v(u(c))+12)) = c + 24
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = c + 12
	Fn7918(m, 17640472, c+28, 3642)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto j
	}
i:
	as = *I(p.Add(a, base.MemoryEA(m, 4, 17640472, 4)))
	F = as + -1
	at = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	G = *I(p.Add(a, v(u(E))+8))
	if u((at-G)>>2) <= u(F) {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(G+F<<2)), 0, 4)))
	if h == 0 {
		goto c
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 20, 4)))
	m.T0[av].(func(*base.Module, i, i))(m, c+12, h)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	ax = *I(p.Add(a, v(u(c))+16))
	H = i(*S(p.Add(a, v(u(c))+23)))
	if H < 0 {
		goto k
	}
	J = H
l:
	if J != 0 {
		goto m
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 32, 4)))
	aA = m.T0[az].(func(*base.Module, i, i, i, i) i)(m, d, l0, l2, l3)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	K = l3 + (l2 - l0)
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = K
	t = K
d:
	if l1 == l2 {
		goto n
	}
	ai = l3 + (l1 - l0)
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = ai
	bf = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < bf {
		goto p
	}
	bg = *I(p.Add(a, v(u(c))+12))
	bh = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, bg, bh&2147483647)
	a = m.M
p:
	m.G0 = c + 32
	return
b:
	return
a:
	bb = i(m.ExcTag)
	bi = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bc = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))))
	if -1 < bc {
		goto q
	}
	bd = *I(p.Add(a, v(u(c))+12))
	be = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, bd, be&2147483647)
	a = m.M
q:
	{
		m.ExcTag = u(bb)
		m.ExcVals[0] = v(bi)
		m.ExcPending = 1
	}
	goto b
c:
	Fn8163(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	goto b
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = l3
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	switch L + -43 {
	case 0, 2:
		goto r
	default:
		e = l0
	}
s:
	if l2-e < 2 {
		f = e
		goto e
	}
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if aG != 48 {
		f = e
		goto e
	}
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	if aH|32 != 120 {
		f = e
		goto e
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 28, 4)))
	aK = m.T0[aJ].(func(*base.Module, i, i) i)(m, d, 48)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	P = *I(p.Add(a, u(l5)))
	*I(p.Add(a, u(l5))) = P + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))) = b(aK)
	aM = i(*S(p.Add(a, v(u(e))+1)))
	aN = *I(p.Add(a, u(d)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 28, 4)))
	aP = m.T0[aO].(func(*base.Module, i, i) i)(m, d, aM)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Q = *I(p.Add(a, u(l5)))
	*I(p.Add(a, u(l5))) = Q + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))) = b(aP)
	f = e + 2
e:
	if f == l2 {
		goto f
	}
	R = l2 + -1
	if u(R) <= u(f) {
		goto f
	}
	k = f
	l = R
t:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	*B(p.Add(a, u(k))) = b(aS)
	*B(p.Add(a, u(l))) = b(aR)
	T = k + 1
	V = l + -1
	if u(T) < u(V) {
		k = T
		l = V
		goto t
	}
f:
	aT = *I(p.Add(a, u(h)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 16, 4)))
	aV = m.T0[aU].(func(*base.Module, i) i)(m, h)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	W = 0
	n = W
	o = f
	g = W
u:
	if u(o) < u(l2) {
		goto v
	}
	w = l3 + (f - l0)
	q = *I(p.Add(a, u(l5)))
	if w == q {
		t = q
		goto d
	}
	X = q + -1
	if u(X) <= u(w) {
		t = q
		goto d
	}
	r = X
	s = w
w:
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	*B(p.Add(a, u(s))) = b(aY)
	*B(p.Add(a, u(r))) = b(aX)
	Y = s + 1
	Z = r + -1
	if u(Y) < u(Z) {
		r = Z
		s = Y
		goto w
	}
	aZ = *I(p.Add(a, u(l5)))
	t = aZ
	goto d
k:
	J = ax
	goto l
r:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 28, 4)))
	aE = m.T0[aD].(func(*base.Module, i, i) i)(m, d, base.I32_extend8_s(L))
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	N = *I(p.Add(a, u(l5)))
	O = 1
	*I(p.Add(a, u(l5))) = N + O
	*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))) = b(aE)
	e = l0 + O
	goto s
v:
	aa = *I(p.Add(a, v(u(c))+12))
	a0 = i(*S(p.Add(a, v(u(c))+23)))
	if a0 < 0 {
		goto x
	}
	ab = c + 12
y:
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab+g)), 0, 1))))
	if a1 == 0 {
		x = n
		y = g
		goto g
	}
	a2 = i(*S(p.Add(a, v(u(c))+23)))
	if a2 < 0 {
		goto z
	}
	ac = c + 12
A:
	a3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(ac+g)), 0, 1))))
	if n != a3 {
		x = n
		y = g
		goto g
	}
	ad = *I(p.Add(a, u(l5)))
	*I(p.Add(a, u(l5))) = ad + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))) = b(aV)
	ae = 0
	a4 = *I(p.Add(a, v(u(c))+16))
	af = i(*S(p.Add(a, v(u(c))+23)))
	if af < ae {
		goto B
	}
	ag = af
C:
	x = ae
	y = g + base.B2i32(u(g) < u(ag+-1))
g:
	a5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 28, 4)))
	a8 = m.T0[a7].(func(*base.Module, i, i) i)(m, d, a5)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ah = *I(p.Add(a, u(l5)))
	z = 1
	*I(p.Add(a, u(l5))) = ah + z
	*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))) = b(a8)
	n = x + z
	o = o + z
	g = y
	goto u
x:
	ab = aa
	goto y
z:
	ac = aa
	goto A
B:
	ag = a4
	goto C
n:
	ai = t
	goto o
}
func Fn8279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ai, c, z, aj, ak, al, am, A, an, C, d, D, ao, ap, aq, ar i
	var E, as, F, h, at, au, av, aw, G, H, ax, ay, az, aA, J, K i
	var aB, aC, aD, aE, L, e, aF, aG, aH, aI, aJ, aK, N, aL, aM, aN i
	var aO, aP, O, f, P, k, l, aQ, aR, Q, R, aS, aT, aU, aV, T i
	var n, o, g, w, q, V, r, s, aW, aX, W, X, aY, Y, aZ, Z i
	var a0, a1, aa, a2, ab, ac, a3, ad, ae, x, y, a4, a5, a6, a7, a8 i
	var af, ag, a9, ba, bb, bc, bd, t, ah, be, bf, bg i
	var bh j
	_ = az
	ai = m.G0
	c = ai - 32
	m.G0 = c
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	aj = 17640408
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = aj
	ak = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640408), 4)))))
	if ak == -1 {
		goto h
	}
	*I(p.Add(a, v(u(c))+12)) = c + 24
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = c + 12
	Fn7918(m, 17640408, c+28, 3642)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
h:
	am = *I(p.Add(a, base.MemoryEA(m, 4, 17640408, 4)))
	A = am + -1
	an = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4)))
	C = *I(p.Add(a, v(u(z))+8))
	if u((an-C)>>2) <= u(A) {
		goto c
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(C+A<<2)), 0, 4)))
	if d == 0 {
		goto c
	}
	D = *I(p.Add(a, u(l6)))
	ao = 17640480
	*I(p.Add(a, v(u(c))+24)) = ao
	ap = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640480), 4)))))
	if ap == -1 {
		goto i
	}
	*I(p.Add(a, v(u(c))+12)) = c + 24
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = c + 12
	Fn7918(m, 17640480, c+28, 3642)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto j
	}
i:
	ar = *I(p.Add(a, base.MemoryEA(m, 4, 17640480, 4)))
	E = ar + -1
	as = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4)))
	F = *I(p.Add(a, v(u(D))+8))
	if u((as-F)>>2) <= u(E) {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(F+E<<2)), 0, 4)))
	if h == 0 {
		goto c
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 20, 4)))
	m.T0[au].(func(*base.Module, i, i))(m, c+12, h)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	aw = *I(p.Add(a, v(u(c))+16))
	G = i(*S(p.Add(a, v(u(c))+23)))
	if G < 0 {
		goto k
	}
	H = G
l:
	if H != 0 {
		goto m
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 48, 4)))
	az = m.T0[ay].(func(*base.Module, i, i, i, i) i)(m, d, l0, l2, l3)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	J = l3 + (l2-l0)<<2
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = J
	t = J
d:
	if l1 == l2 {
		goto n
	}
	ah = l3 + (l1-l0)<<2
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = ah
	be = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < be {
		goto p
	}
	bf = *I(p.Add(a, v(u(c))+12))
	bg = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, bf, bg&2147483647)
	a = m.M
p:
	m.G0 = c + 32
	return
b:
	return
a:
	ba = i(m.ExcTag)
	bh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bb = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))))
	if -1 < bb {
		goto q
	}
	bc = *I(p.Add(a, v(u(c))+12))
	bd = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, bc, bd&2147483647)
	a = m.M
q:
	{
		m.ExcTag = u(ba)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
	goto b
c:
	Fn8163(m)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	goto b
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = l3
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	switch K + -43 {
	case 0, 2:
		goto r
	default:
		e = l0
	}
s:
	if l2-e < 2 {
		f = e
		goto e
	}
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if aF != 48 {
		f = e
		goto e
	}
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	if aG|32 != 120 {
		f = e
		goto e
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 44, 4)))
	aJ = m.T0[aI].(func(*base.Module, i, i) i)(m, d, 48)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	N = *I(p.Add(a, u(l5)))
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = aJ
	*I(p.Add(a, u(l5))) = N + 4
	aL = i(*S(p.Add(a, v(u(e))+1)))
	aM = *I(p.Add(a, u(d)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 44, 4)))
	aO = m.T0[aN].(func(*base.Module, i, i) i)(m, d, aL)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	O = *I(p.Add(a, u(l5)))
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = aO
	*I(p.Add(a, u(l5))) = O + 4
	f = e + 2
e:
	if f == l2 {
		goto f
	}
	P = l2 + -1
	if u(P) <= u(f) {
		goto f
	}
	k = f
	l = P
t:
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	*B(p.Add(a, u(k))) = b(aR)
	*B(p.Add(a, u(l))) = b(aQ)
	Q = k + 1
	R = l + -1
	if u(Q) < u(R) {
		k = Q
		l = R
		goto t
	}
f:
	aS = *I(p.Add(a, u(h)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 16, 4)))
	aU = m.T0[aT].(func(*base.Module, i) i)(m, h)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	T = 0
	n = T
	o = f
	g = T
u:
	if u(o) < u(l2) {
		goto v
	}
	w = l3 + (f-l0)<<2
	q = *I(p.Add(a, u(l5)))
	if w == q {
		t = q
		goto d
	}
	V = q + -4
	if u(V) <= u(w) {
		t = q
		goto d
	}
	r = V
	s = w
w:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, u(s))) = aX
	*I(p.Add(a, u(r))) = aW
	W = s + 4
	X = r + -4
	if u(W) < u(X) {
		r = X
		s = W
		goto w
	}
	aY = *I(p.Add(a, u(l5)))
	t = aY
	goto d
k:
	H = aw
	goto l
r:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 44, 4)))
	aD = m.T0[aC].(func(*base.Module, i, i) i)(m, d, base.I32_extend8_s(K))
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	L = *I(p.Add(a, u(l5)))
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = aD
	*I(p.Add(a, u(l5))) = L + 4
	e = l0 + 1
	goto s
v:
	Y = *I(p.Add(a, v(u(c))+12))
	aZ = i(*S(p.Add(a, v(u(c))+23)))
	if aZ < 0 {
		goto x
	}
	Z = c + 12
y:
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z+g)), 0, 1))))
	if a0 == 0 {
		x = n
		y = g
		goto g
	}
	a1 = i(*S(p.Add(a, v(u(c))+23)))
	if a1 < 0 {
		goto z
	}
	aa = c + 12
A:
	a2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(aa+g)), 0, 1))))
	if n != a2 {
		x = n
		y = g
		goto g
	}
	ab = *I(p.Add(a, u(l5)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = aU
	*I(p.Add(a, u(l5))) = ab + 4
	ac = 0
	a3 = *I(p.Add(a, v(u(c))+16))
	ad = i(*S(p.Add(a, v(u(c))+23)))
	if ad < ac {
		goto B
	}
	ae = ad
C:
	x = ac
	y = g + base.B2i32(u(g) < u(ae+-1))
g:
	a4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 44, 4)))
	a7 = m.T0[a6].(func(*base.Module, i, i) i)(m, d, a4)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	af = *I(p.Add(a, u(l5)))
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4))) = a7
	*I(p.Add(a, u(l5))) = af + 4
	ag = 1
	n = x + ag
	o = o + ag
	g = y
	goto u
x:
	Z = Y
	goto y
z:
	aa = Y
	goto A
B:
	ae = a3
	goto C
n:
	ah = t
	goto o
}
func Fn9057(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, F, w, c, b, s, at, au, av, G, aw, ax, ay, t, n, H i
	var f, x, az, aA, o, K, L, N, O, P, g, q, y, r, Q, R i
	var d, S, T, aB, aC, aD, aE, z, A, U, aF, e, V, W, X, Y i
	var Z, aa, aG, B, ab, ac, C, ad, ae, af, ag, ah, ai, aj, l, ak i
	var al, am, an, aH, D, h, aI, ao, ap, aq, ar, as i
	_, _, _, _ = au, ax, az, aC
	E = -8
	F = 15
	w = l0 + (E-l0)&F
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4))) = l2 | 3
	c = l1 + (E-l1)&F
	b = w + l2
	s = c - b
	at = *I(p.Add(a, base.MemoryEA(m, 0, 17642652, 4)))
	if c != at {
		goto f
	}
	au = 0
	*I(p.Add(a, k[0])) = b
	av = *I(p.Add(a, k[1]))
	G = av + s
	*I(p.Add(a, k[1])) = G
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = G | 1
b:
	return w + 8
f:
	aw = *I(p.Add(a, k[2]))
	if c == aw {
		ax = 0
		*I(p.Add(a, k[2])) = b
		ay = *I(p.Add(a, k[3]))
		t = ay + s
		*I(p.Add(a, k[3])) = t
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = t | 1
		*I(p.Add(a, base.MemoryEA(m, v(u(b+t)), 0, 4))) = t
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if n&3 != 1 {
		e = s
		V = n
		W = c
		goto g
	}
	H = n & -8
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if 255 < u(n) {
		goto h
	}
	x = *I(p.Add(a, v(u(c))+8))
	if f != x {
		goto i
	}
	az = 0
	aA = *I(p.Add(a, k[4]))
	*I(p.Add(a, k[4])) = aA & base.I32_rotl(i(-2), i(u(n)>>3))
a:
	U = c + H
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	e = H + s
	V = aF
	W = U
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4))) = V & -2
	*I(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = e | 1
	if 255 < u(e) {
		goto j
	}
	X = e & -8
	ar = X + i(k[5])
	Y = X + 17642668
	Z = *I(p.Add(a, k[4]))
	aa = i(1) << (uint(i(u(e)>>3)) % 32)
	if Z&aa != 0 {
		goto k
	}
	*I(p.Add(a, k[4])) = i(j(Z) | j(aa))
	B = Y
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(B)), 12, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(ar)), 8, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = Y
	*I(p.Add(a, v(u(b))+8)) = B
	goto b
h:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if f == c {
		goto m
	}
	K = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 12, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = K
	d = f
c:
	if o == 0 {
		goto a
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	T = S << 2
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 17642932, 4)))
	if c != aB {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(T+i(k[6]))), 0, 4))) = d
	if d != 0 {
		goto d
	}
	aC = 0
	aD = *I(p.Add(a, k[7]))
	*I(p.Add(a, k[7])) = aD & base.I32_rotl(i(-2), S)
	goto a
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4))) = f
	goto a
m:
	L = *I(p.Add(a, v(u(c))+20))
	if L == 0 {
		goto o
	}
	O = L
	P = c + 20
p:
	q = O
	r = P
	g = q
	y = r
e:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	if Q != 0 {
		q = Q
		r = g + 20
		g = q
		y = r
		goto e
	}
	R = *I(p.Add(a, v(u(g))+16))
	if R != 0 {
		q = R
		r = g + 16
		g = q
		y = r
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = 0
	d = g
	goto c
q:
	d = 0
	goto c
o:
	N = *I(p.Add(a, v(u(c))+16))
	if N == 0 {
		goto q
	}
	O = N
	P = c + 16
	goto p
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = o
	z = *I(p.Add(a, v(u(c))+16))
	if z == 0 {
		goto r
	}
	*I(p.Add(a, v(u(d))+16)) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 24, 4))) = d
r:
	A = *I(p.Add(a, v(u(c))+20))
	if A == 0 {
		goto a
	}
	*I(p.Add(a, v(u(d))+20)) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 24, 4))) = d
	goto a
n:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	if aE != c {
		goto s
	}
	*I(p.Add(a, v(u(o))+16)) = d
t:
	if d == 0 {
		goto a
	}
	goto d
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4))) = d
	goto t
j:
	if 16777215 < u(e) {
		l = 31
		goto u
	}
	ab = 8
	ac = i(u(e) >> (uint(ab) % 32))
	C = 16
	ad = i(u(ac+1048320)>>(uint(C)%32)) & ab
	ae = ac << (uint(ad) % 32)
	af = i(u(i(j(ae)+j(i(520192))))>>(uint(C)%32)) & 4
	ag = ae << (uint(af) % 32)
	ah = i(u(i(j(ag)+j(i(245760))))>>(uint(C)%32)) & 2
	ai = i(u(ag<<(uint(ah)%32))>>15) - (af | ad | ah)
	aj = 1
	l = ai<<(uint(aj)%32) | i(u(e)>>(uint(ai+21)%32))&aj + 28
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l
	*J(p.Add(a, v(u(b))+16)) = 0
	ak = l << 2
	as = ak + i(k[6])
	al = *I(p.Add(a, k[7]))
	am = i(1) << (uint(l) % 32)
	if al&am != 0 {
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4))) = b
	*I(p.Add(a, k[7])) = i(j(al) | j(am))
	*I(p.Add(a, v(u(b))+24)) = ak + 17642932
	*I(p.Add(a, v(u(b))+8)) = b
	*I(p.Add(a, v(u(b))+12)) = b
	goto b
k:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 8, 4)))
	B = aG
	goto l
v:
	if l == 31 {
		goto w
	}
	an = 25 - i(u(l)>>1)
x:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	D = e << (uint(an) % 32)
	h = aH
y:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if aI&-8 == e {
		goto z
	}
	ao = h + i(u(D)>>29)&4
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 16, 4)))
	if ap != 0 {
		D = D << 1
		h = ap
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ao+16)), 0, 4))) = b
	*I(p.Add(a, v(u(b))+24)) = h
	*I(p.Add(a, v(u(b))+12)) = b
	*I(p.Add(a, v(u(b))+8)) = b
	goto b
w:
	an = 0
	goto x
z:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aq)), 12, 4))) = b
	*I(p.Add(a, v(u(h))+8)) = b
	*I(p.Add(a, v(u(b))+24)) = 0
	*I(p.Add(a, v(u(b))+12)) = h
	*I(p.Add(a, v(u(b))+8)) = aq
	goto b
}
func Fn9082(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var af, c, t, g, h, w, ag, x, e, y, z, ah, ai, A, C, k i
	var D, aj, E, F, l, G, ak, al, H, K, n, L, am, an, ao, N i
	var O, o, P, ap, Q, R, q, S, aq, T, V, W, r, ar, as, f i
	var at, X, Y, au, Z, aa, s, av, d i
	var aw, ax, ay, ab, ac, ad, ae, az j
	af = m.G0
	c = af - 48
	m.G0 = c
	t = base.B2i32(l1 == 41) & base.B2i32(l2 == 26)
	if t != 0 {
		goto d
	}
	g = l1
e:
	if t != 0 {
		goto f
	}
	h = l2
g:
	w = base.B2i32(g == 6) & base.B2i32(h == 1)
	if g == 2147483647 {
		goto b
	}
	if w != 0 {
		goto b
	}
	ag = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(ag+28)), 0, 4))) = 50
	d = -1
a:
	m.G0 = c + 48
	return d
d:
	g = 2147483647
	goto e
f:
	h = 5
	goto g
b:
	x = -1
	if w != 0 {
		goto h
	}
	e = h
i:
	switch e + -1 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 9, 11, 13:
		goto j
	default:
	case 10:
		goto k
	case 12:
		goto l
	case 14, 15, 22, 23:
		goto m
	case 18, 19, 20, 21:
		goto n
	case 24:
		goto o
	case 25:
		goto p
	}
	av = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(av+28)), 0, 4))) = 50
	d = x
	goto a
o:
	ar = Fn9120(m, l0, c+8)
	a = m.M
	if ar == 0 {
		goto q
	}
	as = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(as+28)), 0, 4))) = 8
	d = -1
	goto a
p:
	S = Fn9178(m, l0, 26, c+8)
	a = m.M
	if S == 0 {
		goto r
	}
	aq = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aq+28)), 0, 4))) = S
	d = -1
	goto a
m:
	P = Fn9178(m, l0, e, c+8)
	a = m.M
	if P == 0 {
		goto s
	}
	ap = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(ap+28)), 0, 4))) = P
	d = -1
	goto a
n:
	L = Fn9176(m, l0, e, c+8)
	a = m.M
	if L == 0 {
		goto t
	}
	am = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(am+28)), 0, 4))) = L
	d = -1
	goto a
l:
	G = Fn9176(m, l0, 13, c+8)
	a = m.M
	if G == 0 {
		goto u
	}
	ak = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(ak+28)), 0, 4))) = G
	d = -1
	goto a
k:
	D = Fn9178(m, l0, 11, c+8)
	a = m.M
	if D == 0 {
		goto v
	}
	aj = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aj+28)), 0, 4))) = D
	d = -1
	goto a
j:
	y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))) = b(y)
	z = Fn9174(m, l0, e, c+32)
	a = m.M
	if z == y {
		goto w
	}
	ah = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(ah+28)), 0, 4))) = z
	d = x
	goto a
h:
	e = 3
	goto i
w:
	ai = i(*B(p.Add(a, v(u(c))+32)))
	*I(p.Add(a, v(u(c))+8)) = base.B2i32(ai == 1)
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	C = 4
	if u(A) < u(C) {
		goto x
	}
	k = C
y:
	if k == 0 {
		goto z
	}
	base.MemoryCopy(m, l3, c+8, k)
z:
	*I(p.Add(a, u(l4))) = 4
	d = 0
	goto a
x:
	k = A
	goto y
v:
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*U(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = u(aw)
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	F = 4
	if u(E) < u(F) {
		goto A
	}
	l = F
B:
	if l == 0 {
		goto C
	}
	base.MemoryCopy(m, l3, c+32, l)
C:
	*I(p.Add(a, u(l4))) = 4
	d = 0
	goto a
A:
	l = E
	goto B
u:
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = base.B2i32(al == 1)
	ax = *J(p.Add(a, v(u(c))+16))
	ay = base.I64_div_u_s(ax, j(1000000000))
	*U(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = u(ay)
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	K = 8
	if u(H) < u(K) {
		goto D
	}
	n = K
E:
	if n == 0 {
		goto F
	}
	base.MemoryCopy(m, l3, c+32, n)
F:
	*I(p.Add(a, u(l4))) = 8
	d = 0
	goto a
D:
	n = H
	goto E
t:
	ab = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = ab
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = ab
	an = i(*B(p.Add(a, v(u(c))+8)))
	if an != 1 {
		goto G
	}
	ac = *J(p.Add(a, v(u(c))+16))
	ad = 1000000000
	ae = base.I64_div_u_s(ac, ad)
	*J(p.Add(a, v(u(c))+32)) = ae
	ao = base.I32_div_u_s(base.I32_wrap_i64(ac-ae*ad), i(1000))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = base.I64_extend_i32_u(ao)
G:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	O = 16
	if u(N) < u(O) {
		goto H
	}
	o = O
I:
	if o == 0 {
		goto J
	}
	base.MemoryCopy(m, l3, c+32, o)
J:
	*I(p.Add(a, u(l4))) = 16
	d = 0
	goto a
H:
	o = N
	goto I
s:
	az = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*U(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = u(az)
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	R = 4
	if u(Q) < u(R) {
		goto K
	}
	q = R
L:
	if q == 0 {
		goto M
	}
	base.MemoryCopy(m, l3, c+32, q)
M:
	*I(p.Add(a, u(l4))) = 4
	d = 0
	goto a
K:
	q = Q
	goto L
r:
	T = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = T
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	W = 4
	if u(V) < u(W) {
		goto N
	}
	r = W
O:
	if r == 0 {
		goto P
	}
	base.MemoryCopy(m, l3, c+32, r)
P:
	*I(p.Add(a, u(l4))) = 4
	d = T
	goto a
N:
	r = V
	goto O
q:
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))))
	if 9 < u(f) {
		goto Q
	}
	if i(1)<<(uint(f)%32)&864 != 0 {
		goto R
	}
Q:
	at = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(at+28)), 0, 4))) = 57
	d = -1
	goto a
R:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = f
	X = f + -5
	Y = X & 255
	if 4 < u(Y) {
		goto c
	}
	if i(base.Ui32(i(27))>>(uint(Y)%32))&1 == 0 {
		goto c
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(X&255<<2)), 9708216, 4)))
	*I(p.Add(a, v(u(c))+32)) = au
c:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	aa = 4
	if u(Z) < u(aa) {
		goto S
	}
	s = aa
T:
	if s == 0 {
		goto U
	}
	base.MemoryCopy(m, l3, c+32, s)
U:
	*I(p.Add(a, u(l4))) = 4
	d = 0
	goto a
S:
	s = Z
	goto T
}
func Fn11137(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, c, O, P, Q, R, T, U, V, W, X, Y, Z, aa, ab, ac i
	var ad, ae, af, ag, ah, ai, aj, ak, g, al, am, d, s, an, ao, C i
	var ap, aq, t, ar, as, at, D, au, av, aw, ax, ay, az, aA, f, o i
	var aB, w, aC, aD, aE, x, e, aF, aG, aH, aI, aJ, E, y, F, aK i
	var aL, q, r, aM, aN, G, aO, aP, aQ, h, aR, aS, aT, k, aU, aV i
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, H, J, a7, a8, z i
	var K, a9, ba, bb, l, bc, L, bd, be, A, bf, bg, bh, bi, bj, bk i
	var bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, n i
	var bw, bx, by, bz j
	_, _, _ = a7, bq, bs
	N = m.G0
	c = N - 80
	m.G0 = c
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 116, 4)))
	Q = m.T0[P].(func(*base.Module, i) i)(m, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 2 {
		goto i
	}
	T = *I(p.Add(a, u(l1)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 84, 4)))
	V = m.T0[U].(func(*base.Module, i) i)(m, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto j
	}
	X = *I(p.Add(a, u(l1)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 652, 4)))
	Z = m.T0[Y].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		goto k
	}
j:
	ab = *I(p.Add(a, u(l1)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 180, 4)))
	ad = m.T0[ac].(func(*base.Module, i, i) i)(m, l1, l2)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	d = ad
f:
	s = 0
	if d == s {
		n = s
		goto c
	}
	an = *I(p.Add(a, u(l1)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 116, 4)))
	C = m.T0[ao].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if C == 21 {
		goto l
	}
	if C != 1 {
		goto m
	}
l:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 156, 4)))
	f = aq
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	w = *I(p.Add(a, v(u(o))+4))
	if u(aB-w) < 136 {
		goto n
	}
	*I(p.Add(a, v(u(o))+4)) = w + 136
	x = w
o:
	if x == 0 {
		n = s
		goto c
	}
	e = Fn16370(m, x, d, f)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *I(p.Add(a, u(l1)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 116, 4)))
	aI = m.T0[aH].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI != 1 {
		goto p
	}
	E = 0
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 332, 4)))
	if aK == E {
		q = E
		goto q
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 544, 4)))
	q = aL
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = q
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	*I(p.Add(a, v(u(c))+28)) = r
	base.MemoryFill(m, c+32, i(0), i(40))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 184, 4)))
	*I(p.Add(a, v(u(c))+72)) = aM
	*I(p.Add(a, v(u(r))+184)) = c + 28
	if q == 0 {
		goto r
	}
	aN = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 1))) = b(aN)
	z = q
	K = e + 64
s:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9+-148)), 0, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	l = Fn11138(m, c+16, bb)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	L = z + ba
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 120, 4)))
	A = m.T0[be].(func(*base.Module, i, i) i)(m, L, l)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto t
	}
	bj = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < bj {
		goto u
	}
	bk = *I(p.Add(a, u(l)))
	Fn9058(m, bk)
	a = m.M
u:
	if A == 0 {
		goto e
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 56, 4)))
	bn = m.T0[bm].(func(*base.Module, i) i)(m, A)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))) = b(bn)
e:
	bs = Fn46843(m, c+28)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
p:
	bu = i(*B(p.Add(a, v(u(l1))+105)))
	if bu != 1 {
		n = e
		goto c
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4)))
	*I(p.Add(a, v(u(e))+36)) = bv & -2
	n = e
c:
	m.G0 = c + 80
	return n
i:
	ah = *I(p.Add(a, u(l1)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 116, 4)))
	aj = m.T0[ai].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	g = 0
	al = Fn27301(m, l0, l2, l1, aj, g, c+28, c+16, g, g, g, g)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		d = al
		goto f
	}
a:
	return 0
k:
	af = Fn13266(m, l1, l2, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	d = af
	goto f
m:
	t = 0
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 105, 1))))
	if ar != 0 {
		f = t
		goto d
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 168, 4)))
	D = m.T0[at].(func(*base.Module, i) i)(m, d)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if 12 < u(D) {
		goto g
	}
	if i(1)<<(uint(D)%32)&5248 == 0 {
		goto g
	}
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1434, 1))))
	if av&96 != 0 {
		goto v
	}
g:
	aw = *I(p.Add(a, u(d)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 168, 4)))
	ay = m.T0[ax].(func(*base.Module, i) i)(m, d)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 255 {
		f = t
		goto d
	}
v:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 100, 4)))
	*I(p.Add(a, v(u(d))+100)) = aA | 4096
	f = t
	goto d
n:
	aC = Fn52150(m, o, 136)
	a = m.M
	aD = m.ExcPending
	if aD == 0 {
		x = aC
		goto o
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bp = i(m.ExcTag)
	bz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bq = Fn46843(m, c+28)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	{
		m.ExcTag = u(bp)
		m.ExcVals[0] = v(bz)
		m.ExcPending = 1
	}
	goto a
r:
	G = *I(p.Add(a, u(y)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	if aO == 0 {
		aP = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 1))) = b(aP)
		goto e
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 196, 4)))
	h = Fn11138(m, c+16, aQ)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	aS = *I(p.Add(a, u(y)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 204, 4)))
	k = Fn11138(m, c+4, aT)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto h
	}
	aV = Fn46957(m, r, h, k, c+76)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto w
	}
	a3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < a3 {
		goto x
	}
	a4 = *I(p.Add(a, u(k)))
	Fn9058(m, a4)
	a = m.M
x:
	a5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < a5 {
		goto y
	}
	a6 = *I(p.Add(a, u(h)))
	Fn9058(m, a6)
	a = m.M
y:
	if aV != 0 {
		goto z
	}
	H = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 1))) = b(H)
	J = *I(p.Add(a, v(u(c))+76))
	if J == H {
		goto e
	}
	z = J
	K = e + 64
	goto s
h:
	a0 = i(m.ExcTag)
	bx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < a1 {
		goto A
	}
	a2 = *I(p.Add(a, u(h)))
	Fn9058(m, a2)
	a = m.M
A:
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(bx)
		m.ExcPending = 1
	}
	goto b
w:
	aX = i(m.ExcTag)
	bw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aY = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aY {
		goto B
	}
	aZ = *I(p.Add(a, u(k)))
	Fn9058(m, aZ)
	a = m.M
B:
	{
		m.ExcTag = u(aX)
		m.ExcVals[0] = v(bw)
		m.ExcPending = 1
	}
	goto h
z:
	a7 = Fn46843(m, c+28)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	n = 0
	goto c
t:
	bg = i(m.ExcTag)
	by = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bh = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < bh {
		goto C
	}
	bi = *I(p.Add(a, u(l)))
	Fn9058(m, bi)
	a = m.M
C:
	{
		m.ExcTag = u(bg)
		m.ExcVals[0] = v(by)
		m.ExcPending = 1
	}
	goto b
}
func Fn14788(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ag, s, y, e, ah, ai, aj, ak, al, am, f, an, ao, ap, aq, z i
	var ar, A, C, D, as, E, F, G, at, au, av, K, L, aw, ax, N i
	var ay, az, aA, aB, aC, aD, O, aE, aF, aG, aH, t, aI, P, l, aJ i
	var Q, aK, R, aL, aM, S, aN, c, aO, aP, T, aQ, U, w, aR, aS i
	var aT, aU, V, aV, n, W, aW, aX, aY, aZ, a0, a1, a2, a3, a4, g i
	var X, a5, Y, a6, a7, a8, a9, ba, bb, Z, bc, bd, be, o, bf, bg i
	var bh, bi, k, bj, bk, aa, bl, ab, ac, bm, x, ad, bn, d, bo, bp i
	var bq, br, bs, bt, q, ae, bu, bv, bw, bx, by, af, bz, bA, bB, bC i
	var r i
	var bD, bE, bF, bG j
	_, _, _, _ = bp, bs, bx, bB
	ag = m.G0
	s = ag - 16
	m.G0 = s
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 44, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 220, 4)))
	ai = *I(p.Add(a, u(l0)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 276, 4)))
	ak = Fn20624(m, e, ah, aj, 3, 64)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if l4&72 != 0 {
		goto g
	}
	if ak != 0 {
		goto h
	}
g:
	am = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 30, 1))) = b(am)
	f = *I(p.Add(a, u(l0)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ao = m.T0[an].(func(*base.Module, i, i, i) i)(m, l2, l3, l4)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 152, 4))) = ao
	bD = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 156, 8))) = bD
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+164)), 0, 4))) = aq
	z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 177, 1))) = b(z)
	ar = i(u(l4)>>3) & 1
	*B(p.Add(a, v(u(f))+176)) = b(ar)
	r = z
c:
	m.G0 = s + 16
	return r
a:
	return 0
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = A
	C = l4 & 4
	D = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 29, 1))) = b(base.B2i32(C == D))
	if C != 0 {
		F = D
		goto i
	}
	as = *I(p.Add(a, v(u(l0))+4))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 44, 4)))
	bE = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 2112, 8)))
	*J(p.Add(a, v(u(E))+2112)) = bE + 1
	F = 4
i:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	at = *I(p.Add(a, u(l0)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 280, 4)))
	av = base.I32_rem_u_s(G-A, au+F)
	K = G - av
	*I(p.Add(a, v(u(l0))+24)) = K
	*I(p.Add(a, v(u(l0))+20)) = K
	L = *I(p.Add(a, v(u(l0))+8))
	if L != 0 {
		t = L
		goto j
	}
	aw = Fn16390(m, e, 100000, s+12)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto f
	}
	N = *I(p.Add(a, u(l0)))
	ay = *I(p.Add(a, v(u(l0))+4))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 220, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 12, 4)))
	O = m.T0[aD].(func(*base.Module, i, i, i) i)(m, N, aA, aB)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if O == 0 {
		goto f
	}
	*I(p.Add(a, v(u(l0))+8)) = O
	aF = *I(p.Add(a, v(u(l0))+4))
	Fn28157(m, aF)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *I(p.Add(a, v(u(l0))+8))
	t = aH
j:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 276, 4)))
	if aI != 64 {
		goto d
	}
	P = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 276, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 456, 4)))
	Q = Fn14789(m, t, e, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if Q != 0 {
		d = Q
		goto b
	}
	R = *I(p.Add(a, v(u(l0))+8))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 260, 4)))
	S = m.T0[aM].(func(*base.Module, i, i) i)(m, R, 7)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if S != 0 {
		d = S
		goto b
	}
	c = *I(p.Add(a, v(u(l0))+8))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 468, 4)))
	T = m.T0[aP].(func(*base.Module, i, i, i) i)(m, c, l, 0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if T == 0 {
		goto k
	}
	U = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 260, 4))) = U
	*B(p.Add(a, v(u(c))+177)) = b(U)
	d = T
b:
	bo = *I(p.Add(a, v(u(l0))+8))
	bp = Fn13846(m, bo)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *I(p.Add(a, v(u(l0))+8))
	bs = Fn14789(m, br, e, 2)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	q = *I(p.Add(a, v(u(l0))+8))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 468, 4)))
	if ae == 0 {
		goto l
	}
	Fn28420(m, ae)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*I(p.Add(a, v(u(q))+468)) = 0
l:
	bv = *I(p.Add(a, u(q)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 464, 4)))
	bx = m.T0[bw].(func(*base.Module, i) i)(m, q)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	af = *I(p.Add(a, v(u(l0))+8))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 0, 4)))
	bB = m.T0[bA].(func(*base.Module, i) i)(m, af)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = 0
	r = d
	goto c
e:
	d = 1
	goto b
f:
	r = 1
	goto c
d:
	g = *I(p.Add(a, v(u(l0))+8))
	X = *I(p.Add(a, u(l0)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 288, 4)))
	if a5 != 1 {
		goto m
	}
	*I(p.Add(a, v(u(l0))+8)) = 0
	Y = Fn14703(m, X)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = g
	if Y != 0 {
		d = Y
		goto b
	}
m:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	a8 = m.T0[a7].(func(*base.Module, i, i, i) i)(m, l2, l3, l4)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 152, 4))) = a8
	bF = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 156, 8))) = bF
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+164)), 0, 4))) = ba
	bb = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(g)), 176, 2))) = h(bb)
	Z = Fn14791(m, l0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if Z != 0 {
		d = Z
		goto b
	}
	bd = i(*B(p.Add(a, v(u(l0))+28)))
	if bd != 1 {
		goto n
	}
	be = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4))) = be
n:
	o = *I(p.Add(a, u(l0)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 288, 4)))
	switch bf + -1 {
	case 0:
		goto o
	case 1:
		x = o
		goto p
	default:
		k = o
	}
q:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 476, 4)))
	aa = m.T0[bk].(func(*base.Module, i, i) i)(m, k, 0)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	ab = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 260, 4))) = ab
	if aa != 0 {
		goto r
	}
	ac = 2
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 288, 4))) = ac
	if aa != 0 {
		goto e
	}
	bm = *I(p.Add(a, u(l0)))
	x = bm
p:
	ad = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 30, 1))) = b(ad)
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(x+164)), 0, 4))) = bn
	bG = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 156, 8))) = bG
	r = ad
	goto c
k:
	w = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 260, 4))) = w
	*B(p.Add(a, v(u(c))+177)) = b(w)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 4))) = 1
	aR = *I(p.Add(a, v(u(l0))+4))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 160, 4)))
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(aS+l*112)), 6, 1))))
	if aT&8 == w {
		goto t
	}
	aU = *I(p.Add(a, v(u(l0))+8))
	V = Fn14790(m, aU, 52)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if V != 0 {
		d = V
		goto b
	}
t:
	n = *I(p.Add(a, v(u(l0))+8))
	W = *I(p.Add(a, u(l0)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 304, 4)))
	if l != aW {
		goto u
	}
	aX = *I(p.Add(a, v(u(W))+300))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 392, 4)))
	a0 = m.T0[aZ].(func(*base.Module, i, i, i) i)(m, n, l, aX)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto d
	}
	goto e
u:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 396, 4)))
	m.T0[a3].(func(*base.Module, i))(m, n)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto d
o:
	bg = Fn14703(m, o)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg != 0 {
		goto e
	}
	bi = *I(p.Add(a, u(l0)))
	k = bi
	goto q
r:
	ac = ab
	goto s
}
func Fn16370(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, c, F, G, H, K, L, N, O, P, Q, R, l, S, T, V i
	var W, X, Y, Z, d, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak i
	var al, f, am, an, ao, ap, n, aq, o, ar, as, at, au, av, aw, ax i
	var ay, az, q, aA, r, aB, s, aC, e, t, aD, g, w, aE, aF, aG i
	var x, aH, aI, aJ, y, aK, aL, aM, aN, z, aO, aP, aQ, h, aR, aS i
	var aT, aU, aV, k, aW, aX, aY, aZ, a0, a1, a2, A, a3, a4, C, a5 i
	var a6, a7, a8 i
	var a9, ba, bb, D, bc, bd j
	_ = aZ
	E = m.G0
	c = E - 784
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = 0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, u(l0))) = F
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	*I(p.Add(a, v(u(l0))+4)) = G
	a9 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = a9
	H = *I(p.Add(a, u(l1)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 172, 4)))
	L = m.T0[K].(func(*base.Module, i) i)(m, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = L
	O = *I(p.Add(a, u(l1)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 208, 4)))
	Q = m.T0[P].(func(*base.Module, i) i)(m, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = Q
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))) = l
	*I(p.Add(a, v(u(l0))+52)) = l0 + 48
	*I(p.Add(a, v(u(l0))+48)) = 14814388
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	*I(p.Add(a, v(u(l0))+36)) = S
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 107, 1))))
	*B(p.Add(a, v(u(l0))+40)) = b(T)
	V = *I(p.Add(a, u(l1)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 308, 4)))
	X = m.T0[W].(func(*base.Module, i) i)(m, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *I(p.Add(a, v(u(l1))+12))
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+84)), 0, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 81, 4))) = d
	*I(p.Add(a, v(u(l0))+72)) = l1
	*I(p.Add(a, v(u(l0))+68)) = d
	*B(p.Add(a, v(u(l0))+64)) = b(d)
	*I(p.Add(a, v(u(l0))+60)) = X
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(d)
	*B(p.Add(a, v(u(l0))+80)) = b(base.B2i32(Z != d))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 140, 4)))
	ab = i(*B(p.Add(a, v(u(l1))+136)))
	ac = *I(p.Add(a, v(u(l1))+132))
	*B(p.Add(a, v(u(l0))+100)) = b(d)
	*I(p.Add(a, v(u(l0))+88)) = ac
	*B(p.Add(a, v(u(l0))+92)) = b(ab)
	*I(p.Add(a, v(u(l0))+96)) = aa
	ad = *I(p.Add(a, u(l1)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 376, 4)))
	af = m.T0[ae].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 1))) = b(af)
	ba = *J(p.Add(a, v(u(l1))+112))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8))) = ba
	bb = *J(p.Add(a, v(u(l1))+120))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8))) = bb
	ah = *I(p.Add(a, u(l1)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 348, 4)))
	aj = m.T0[ai].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 1))) = b(al)
	*I(p.Add(a, v(u(l0))+128)) = aj
	f = *I(p.Add(a, v(u(l0))+28))
	switch f + -249 {
	case 0, 1, 2, 3:
		goto h
	case 4:
		goto b
	case 5:
		goto i
	case 6:
		goto j
	default:
	}
	if f == 8 {
		goto k
	}
	if f != 13 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+128)) = 4
b:
	q = *I(p.Add(a, v(u(l0))+36))
	if q&2304 == 0 {
		r = l
		goto l
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4)))
	r = aA
l:
	*I(p.Add(a, v(u(l0))+24)) = 0
	*I(p.Add(a, v(u(l0))+44)) = r
	if q&4112 != 0 {
		goto c
	}
	if l2 == 0 {
		goto c
	}
	aB = *I(p.Add(a, v(u(l1))+4))
	if aB == 0 {
		goto c
	}
	s = *I(p.Add(a, v(u(l0))+28))
	if 18 < u(s) {
		goto m
	}
	if i(1)<<(uint(s)%32)&397440 != 0 {
		goto n
	}
m:
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 107, 1))))
	g = aC
g:
	if g&10 != 0 {
		goto c
	}
	w = *I(p.Add(a, v(u(l2))+24))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 128, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 56, 4)))
	x = aF - aG
	aH = *I(p.Add(a, u(l2)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 256, 4)))
	m.T0[aI].(func(*base.Module, i, i))(m, l2, x)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(l2))+12))
	if y == 0 {
		goto o
	}
	aK = i(*B(p.Add(a, v(u(l2))+106)))
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if aK&aL == 0 {
		goto e
	}
f:
	a6 = *I(p.Add(a, u(l2)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 256, 4)))
	m.T0[a7].(func(*base.Module, i, i))(m, l2, 0-x)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
c:
	m.G0 = c + 784
	return l0
a:
	return 0
k:
	aw = *I(p.Add(a, u(l1)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 12, 4)))
	ay = m.T0[ax].(func(*base.Module, i) i)(m, l1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*B(p.Add(a, v(u(l0))+82)) = b(ay)
	goto b
j:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 232, 4)))
	*I(p.Add(a, v(u(l0))+68)) = av
	D = *J(p.Add(a, v(u(l1))+224))
	*U(p.Add(a, v(u(l0))+100)) = u(D)
	bc = j(v(D) >> 32)
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 1))) = b(bc)
	goto b
i:
	ar = *I(p.Add(a, u(l1)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 168, 4)))
	at = m.T0[as].(func(*base.Module, i) i)(m, l1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 253 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+28)) = 15
	goto b
h:
	am = *I(p.Add(a, u(l1)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 108, 4)))
	ao = m.T0[an].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	n = ao + -9
	if 2 < u(n) {
		o = 251
		goto p
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(n<<2)), 9975772, 4)))
	o = aq
p:
	*I(p.Add(a, v(u(l0))+28)) = o
	goto b
n:
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 107, 1))))
	t = e & 6
	*B(p.Add(a, v(u(l0))+40)) = b(t)
	if e&8 == 0 {
		g = e
		goto g
	}
	aD = t | 8
	*B(p.Add(a, v(u(l0))+40)) = b(aD)
	g = e
	goto g
e:
	z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))) = b(z)
	*I(p.Add(a, v(u(c))+12)) = 766
	*I(p.Add(a, v(u(c))+4)) = z
	aO = *I(p.Add(a, v(u(l0))+60))
	*I(p.Add(a, v(u(c))+8)) = aO
	*I(p.Add(a, u(c))) = c + 17
	aP = *I(p.Add(a, u(l2)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 76, 4)))
	h = m.T0[aQ].(func(*base.Module, i, i, i) i)(m, l2, c, c)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto d
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	aU = Fn28306(m, aS, aT)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto d
	}
	k = Fn9798(m, 128)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto d
	}
	if k == 0 {
		goto q
	}
	aX = *I(p.Add(a, v(u(h))+4))
	aY = *I(p.Add(a, v(u(l0))+60))
	aZ = Fn11994(m, k, aU, aX, aY, 4, 3)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto d
	}
q:
	*I(p.Add(a, v(u(l0))+24)) = k
	a4 = i(*B(p.Add(a, v(u(c))+16)))
	if a4 != 1 {
		goto f
	}
	C = 0
	*I(p.Add(a, v(u(c))+12)) = C
	*B(p.Add(a, v(u(c))+16)) = b(C)
	a5 = *I(p.Add(a, u(c)))
	Fn9058(m, a5)
	a = m.M
	goto f
o:
	aM = i(*B(p.Add(a, v(u(l2))+16)))
	if aM != 1 {
		goto e
	}
	aN = i(*B(p.Add(a, v(u(l2))+17)))
	if aN != 0 {
		goto f
	}
	goto e
d:
	a1 = i(m.ExcTag)
	bd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if a2 != 1 {
		goto r
	}
	A = 0
	*I(p.Add(a, v(u(c))+12)) = A
	*B(p.Add(a, v(u(c))+16)) = b(A)
	a3 = *I(p.Add(a, u(c)))
	Fn9058(m, a3)
	a = m.M
r:
	{
		m.ExcTag = u(a1)
		m.ExcVals[0] = v(bd)
		m.ExcPending = 1
	}
	goto a
}
func Fn18801(m *base.Module) {
	a := m.M
	var g, ab, c, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao i
	var ap, aq, ar, as, at, w, au, av, L, N, h, x, y, o, r, O i
	var aw, z, l, P, Q, R, A, ax, ay, T, s, t, f, az, aA, U i
	var V, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, n, aM, aN, aO i
	var aP, aQ, aR, C, D, W, aS, aT, aU, X, aV, aW, Y, aX, aY, aZ i
	var a0, a1, a2, E, F, Z, G, H, aa, a3, a4, a5, K, a6, a7, e i
	var d, a8, q, a9, ba, bb i
	var bc, bd, be, bf j
	_, _, _, _, _, _, _, _, _, _, _, _, _ = ac, ae, ag, ai, ak, am, ao, aq, as, au, aX, a0, a6
	g = 0
	ab = m.G0
	c = ab - 176
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 8
	ac = Fn9646(m, c+8, 396564)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		e = g
		d = c + 4
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 6
	ae = Fn9646(m, c+24, 378184)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		e = g
		d = c + 20
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = 7
	ag = Fn9646(m, c+40, 397532)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		e = g
		d = c + 36
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = 2
	ai = Fn9646(m, c+56, 77674)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		e = g
		d = c + 52
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4))) = 3
	ak = Fn9646(m, c+72, 75867)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		e = g
		d = c + 68
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = 4
	am = Fn9646(m, c+88, 412659)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		e = g
		d = c + 84
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4))) = 5
	ao = Fn9646(m, c+104, 313876)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		e = g
		d = c + 100
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4))) = 1
	aq = Fn9646(m, c+120, 349238)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		e = g
		d = c + 116
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4))) = 9
	as = Fn9646(m, c+136, 298558)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		e = g
		d = c + 132
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 148, 4))) = 10
	w = c + 148
	au = Fn9646(m, c+152, 93010)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		e = g
		d = w
		goto a
	}
	L = 0
	N = 17826096
	*I(p.Add(a, base.MemoryEA(m, 0, 17826092, 4))) = N
	*J(p.Add(a, base.MemoryEA(m, 0, 17826096, 8))) = 0
	h = L
	x = N
	y = L
j:
	o = c + 4 + y
	if x == 17826096 {
		goto k
	}
	if h == 0 {
		goto c
	}
	r = h
l:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if O != 0 {
		r = O
		goto l
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if aw < z {
		A = r
		goto d
	}
	l = h
e:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	if P <= z {
		goto m
	}
	Q = *I(p.Add(a, u(l)))
	if Q != 0 {
		l = Q
		goto e
	}
	s = l
	t = l
b:
	f = Fn9012(m, 32)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		n = h
		goto f
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4))) = aA
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 4))) = 17826092
	U = f + 20
	V = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 1))) = b(V)
	aB = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 15, 1))))
	if aB < V {
		goto n
	}
	bc = *J(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8))) = bc
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(o+12)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+28)), 0, 4))) = aC
o:
	*J(p.Add(a, u(f))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = f
	*I(p.Add(a, v(u(f))+8)) = s
	aV = 0
	aW = *I(p.Add(a, k[8]))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4)))
	if Y == aV {
		goto p
	}
	*I(p.Add(a, k[8])) = Y
p:
	aX = 0
	aY = *I(p.Add(a, k[9]))
	Fn13373(m, aY, f)
	a = m.M
	aZ = *I(p.Add(a, k[10]))
	*I(p.Add(a, k[10])) = aZ + 1
	a0 = 0
	a1 = *I(p.Add(a, k[9]))
	a2 = *I(p.Add(a, k[8]))
	E = a1
	F = a2
g:
	Z = y + 16
	if Z != 160 {
		h = E
		x = F
		y = Z
		goto j
	}
	G = 160
q:
	H = c + 4 + G
	aa = -1
	a3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(H+aa)), 0, 1))))
	if aa < a3 {
		goto r
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(H+-12)), 0, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(H+-4)), 0, 4)))
	Fn9018(m, a4, a5&2147483647)
	a = m.M
r:
	K = G + -16
	if K != 0 {
		G = K
		goto q
	}
	a6 = Fn9255(m, 10616, 0, 1024)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		e = K
		d = w
		goto a
	}
	m.G0 = c + 176
	return
a:
	a8 = i(m.ExcTag)
	bf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if e != 0 {
		goto h
	}
	if c+4 == d {
		goto h
	}
	q = d + -12
s:
	a9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(q+11)), 0, 1))))
	if -1 < a9 {
		goto t
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(q+8)), 0, 4)))
	Fn9018(m, ba, bb&2147483647)
	a = m.M
t:
	if q+-4 != c+4 {
		q = q + -16
		goto s
	}
h:
	{
		m.ExcTag = u(a8)
		m.ExcVals[0] = v(bf)
		m.ExcPending = 1
	}
	return
c:
	T = 17826096
	s = T
	t = T
	goto b
k:
	if h == 0 {
		goto c
	}
	ax = 0
	ay = *I(p.Add(a, k[10]))
	if ay == ax {
		goto u
	}
	E = h
	F = 17826096
	goto g
d:
	s = A
	t = A + 4
	goto b
v:
	A = l
	goto d
m:
	if z <= P {
		E = h
		F = x
		goto g
	}
	R = *I(p.Add(a, v(u(l))+4))
	if R != 0 {
		l = R
		goto e
	}
	goto v
u:
	s = 17826096
	t = 17826100
	goto b
f:
	aM = i(m.ExcTag)
	be = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if n == 0 {
		goto w
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	Fn18708(m, aN)
	a = m.M
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	Fn18708(m, aO)
	a = m.M
	aP = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 31, 1))))
	if -1 < aP {
		goto x
	}
	aQ = *I(p.Add(a, v(u(n))+20))
	aR = *I(p.Add(a, v(u(n))+28))
	Fn9018(m, aQ, aR&2147483647)
	a = m.M
x:
	Fn9018(m, n, 32)
	a = m.M
w:
	C = 160
y:
	D = c + 4 + C
	W = -1
	aS = i(*S(p.Add(a, base.MemoryEA(m, v(u(D+W)), 0, 1))))
	if W < aS {
		goto z
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(D+-12)), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(D+-4)), 0, 4)))
	Fn9018(m, aT, aU&2147483647)
	a = m.M
z:
	X = C + -16
	if X != 0 {
		C = X
		goto y
	}
	{
		m.ExcTag = u(aM)
		m.ExcVals[0] = v(be)
		m.ExcPending = 1
	}
	e = 1
	d = w
	goto a
n:
	aD = *I(p.Add(a, v(u(o))+4))
	aE = *I(p.Add(a, v(u(o))+8))
	Fn7948(m, U, aD, aE)
	a = m.M
	aF = m.ExcPending
	if aF == 0 {
		goto o
	}
	aG = i(m.ExcTag)
	bd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4))) = 0
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+168)), 4, 1))))
	if aH != 1 {
		goto i
	}
	aI = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 31, 1))))
	if -1 < aI {
		goto i
	}
	aJ = *I(p.Add(a, v(u(f))+20))
	aK = *I(p.Add(a, v(u(f))+28))
	Fn9018(m, aJ, aK&2147483647)
	a = m.M
i:
	Fn9018(m, f, 32)
	a = m.M
	aL = *I(p.Add(a, base.MemoryEA(m, 0, 17826096, 4)))
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(bd)
		m.ExcPending = 1
	}
	n = aL
	goto f
}
func Fn22194(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ad, c, H, ae, af, g, ag, ah, K, L, ai, aj, ak, al, am, N i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, d, aN, aO, o, O, aP i
	var q, P, e, Q, r, aQ, aR, aS, R, f, aT, s, t, aU, aV, w i
	var S, h, T, x, V, y, aW, z, A, aX, C, D, aY, aZ, a0, a1 i
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, E, F, l, W, G i
	var bd, X, be, Y, Z, aa, bf, bg, bh, bi, bj, bk, bl, ab, bm, bn i
	var ac, bo, n i
	var bp, bq, br, bs, bt j
	_, _, _, _, _, _, _, _, _, _, _ = aq, as, au, aw, ay, aG, aI, a3, a6, a8, bf
	ad = m.G0
	c = ad - 3136
	m.G0 = c
	H = 1
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 20, 4)))
	g = m.T0[af].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if l1 == 186 {
		goto l
	}
	if l1 != 160 {
		n = H
		goto c
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 1024, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 1048, 4)))
	if K == 0 {
		goto m
	}
	L = 1
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 139, 1))))
	if ai&L != 0 {
		n = L
		goto c
	}
m:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ak = *I(p.Add(a, v(u(l0))+8))
	Fn22143(m, aj, g, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
e:
	n = 0
c:
	m.G0 = c + 3136
	return n
b:
	return 0
l:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if am == 0 {
		n = H
		goto c
	}
	N = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 1))) = b(N)
	*I(p.Add(a, v(u(c))+56)) = 3072
	an = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+52)) = an
	*I(p.Add(a, v(u(c))+48)) = N
	*I(p.Add(a, v(u(c))+44)) = c + 64
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 1024, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 4, 4)))
	if ap != 3 {
		goto n
	}
	aq = Fn28764(m, c+44, 1540709, 36)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bp = j(*U(p.Add(a, v(u(l0))+24)))
	as = Fn28765(m, c+44, bp)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = Fn28764(m, c+44, 1548709, 45)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
o:
	aA = *I(p.Add(a, v(u(l0))+28))
	aB = *I(p.Add(a, v(u(l0))+8))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 56, 4)))
	aD = *I(p.Add(a, v(u(l0))+12))
	aE = Fn26182(m, aA, aC, aD, c+40)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto p
	}
	aG = Fn28764(m, c+44, 1016608, 1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
q:
	aK = *I(p.Add(a, v(u(l0))+28))
	aL = *I(p.Add(a, v(u(l0))+8))
	Fn26246(m, c+44, aK, aL)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	d = Fn9626(m, c+24)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	o = 0
	O = Fn64572(m, aO, 65536, o, o)
	a = m.M
	if O == o {
		goto r
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = 1
r:
	aP = *I(p.Add(a, u(d)))
	q = 0
	P = Fn64572(m, aP, 2, q, q)
	a = m.M
	if P == q {
		goto s
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = 10237
s:
	e = 54
t:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[11]))), 0, 1))))
	if Q == 47 {
		goto f
	}
	if Q == 92 {
		goto f
	}
	e = e + -1
	goto t
u:
	*I(p.Add(a, v(u(l0))+28)) = 0
	bn = i(*B(p.Add(a, v(u(c))+60)))
	if bn != 1 {
		goto e
	}
	ac = 0
	*I(p.Add(a, v(u(c))+56)) = ac
	*B(p.Add(a, v(u(c))+60)) = b(ac)
	bo = *I(p.Add(a, v(u(c))+44))
	Fn9058(m, bo)
	a = m.M
	goto e
a:
	bk = i(m.ExcTag)
	bt = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 1))))
	if bl != 1 {
		goto v
	}
	ab = 0
	*I(p.Add(a, v(u(c))+56)) = ab
	*B(p.Add(a, v(u(c))+60)) = b(ab)
	bm = *I(p.Add(a, v(u(c))+44))
	Fn9058(m, bm)
	a = m.M
v:
	{
		m.ExcTag = u(bk)
		m.ExcVals[0] = v(bt)
		m.ExcPending = 1
	}
	goto b
n:
	bq = j(*U(p.Add(a, v(u(l0))+24)))
	aw = Fn28765(m, c+44, bq)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = Fn28764(m, c+44, 1512845, 13)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto o
p:
	br = j(*U(p.Add(a, v(u(c))+40)))
	aI = Fn28765(m, c+44, br)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto q
f:
	r = 0
	if j(1)<<(uint(base.I64_extend_i32_u(e+-3))%64)&70373039669248 == 0 {
		f = r
		goto d
	}
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[12]))), 0, 1))))
	if aQ != 112 {
		f = r
		goto d
	}
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[13]))), 0, 1))))
	if aR != 108 {
		f = r
		goto d
	}
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[14]))), 0, 1))))
	if aS == 95 {
		goto w
	}
	R = 0
x:
	f = R
d:
	if f == 0 {
		goto g
	}
	aT = *I(p.Add(a, u(d)))
	s = 0
	t = Fn64572(m, aT, 512, s, s)
	a = m.M
	if t == s {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = f
	aU = Fn9478(m, f)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = aU
g:
	aV = *I(p.Add(a, u(d)))
	w = 0
	S = Fn64572(m, aV, 128, w, w)
	a = m.M
	if S == w {
		goto y
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8))) = 957
y:
	h = 50
z:
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[14]))), 0, 1))))
	if T == 47 {
		goto h
	}
	if T == 92 {
		goto h
	}
	x = -1
	V = h + x
	if V != x {
		h = V
		goto z
	}
	y = x
A:
	aW = *I(p.Add(a, u(d)))
	z = 0
	A = Fn64572(m, aW, 64, z, z)
	a = m.M
	if A == z {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = 49 - y
	*I(p.Add(a, u(A))) = y + 508620
B:
	aX = *I(p.Add(a, u(d)))
	C = 0
	D = Fn64572(m, aX, 256, C, C)
	a = m.M
	if D == C {
		goto C
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4))) = 21
	*I(p.Add(a, u(D))) = 210797
C:
	aY = *I(p.Add(a, v(u(l0))+8))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 204, 4)))
	a1 = Fn11009(m, c+44)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto i
	}
	*I(p.Add(a, v(u(c))+20)) = a1
	*I(p.Add(a, v(u(c))+16)) = a0
	a3 = Fn9627(m, d, 10237, c+16)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto i
	}
	a8 = Fn9629(m, d)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *I(p.Add(a, v(u(c))+48))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 1756, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 52, 4)))
	E = 1863
	F = 0
	l = -40
D:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(k[15]))), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(k[16]))), 0, 4)))
	if E < G {
		goto j
	}
	if W+G <= E {
		goto j
	}
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 4, 4)))
	X = 2
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd+(E-G)<<(uint(X)%32)+F<<(uint(X)%32))), 0, 4)))
	Z = be
E:
	aa = Fn9478(m, Z)
	a = m.M
	if u(ba) < u(512-aa) {
		goto F
	}
	*I(p.Add(a, v(u(c))+48)) = 508 - aa
	bf = Fn28764(m, c+44, 1378229, 3)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
F:
	bh = Fn11009(m, c+44)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = bh
	Fn52178(m, 1863, 0, c)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto u
w:
	R = 305676
	goto x
i:
	a5 = i(m.ExcTag)
	bs = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a6 = Fn9629(m, d)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	{
		m.ExcTag = u(a5)
		m.ExcVals[0] = v(bs)
		m.ExcPending = 1
	}
	goto a
h:
	y = h
	goto A
k:
	Z = 433701
	goto E
j:
	Y = l + 4
	if Y != 0 {
		F = W + F
		l = Y
		goto D
	}
	goto k
	goto k
}
func Fn22477(m *base.Module, l0 int32) int32 {
	a := m.M
	var F, k, G, H, al, am, an, s, ao, c, l, ap, K, aq, ar, as i
	var at, au, av, t, aw, L, ax, n, ay, w, az, aA, aB, e, aC, aD i
	var aE, N, aF, aG, aH, O, aI, aJ, x, P, Q, aK, o, R, S, aL i
	var aM, aN, T, d, y, V, W, X, f, Y, aO, aP, Z, aQ, aa, ab i
	var aR, aS, aT, aU, ac, aV, aW, ad, aX, ae, aY, aZ, a0, z, a1, a2 i
	var a3, a4, a5, a6, A, a7, a8, a9, ba, bb, bc, g, bd, be, bf, bg i
	var bh, bi, bj, af, bk, ag, q, bl, bm, bn, bo, r, bp, bq, br, ah i
	var bs, bt, bu, bv, C, ai, bw, bx, by, bz, bA, bB, h, aj, bC, D i
	var bD, bE, bF, bG, bH, ak i
	var bI, E, bJ, bK, bL j
	_, _, _, _, _, _ = at, aD, aF, bu, by, bF
	F = m.G0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 304, 4)))
	if H == 0 {
		goto j
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 56, 4)))
	am = *I(p.Add(a, v(u(G))+128))
	base.MemoryCopy(m, al, am, H)
j:
	an = *I(p.Add(a, u(k)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 356, 4)))
	if s == 0 {
		goto e
	}
	if s == 0 {
		goto e
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 236, 4)))
	base.MemoryFill(m, ao, i(255), s)
e:
	c = *I(p.Add(a, v(u(l0))+8))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1697, 1))))
	if ap != 0 {
		t = c
		goto f
	}
	K = 1
	*B(p.Add(a, v(u(c))+1697)) = b(K)
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1706, 1))))
	if aq != K {
		t = c
		goto f
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 260, 4)))
	at = m.T0[as].(func(*base.Module, i, i) i)(m, l, 7)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *I(p.Add(a, v(u(l0))+8))
	t = av
f:
	Fn28157(m, t)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if L != 0 {
		goto k
	}
	ax = *I(p.Add(a, v(u(l0))+4))
	bI = j(*U(p.Add(a, base.MemoryEA(m, v(u(ax)), 1600, 4))))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	w = *I(p.Add(a, v(u(n))+4))
	if u(ay-w) < 1472 {
		goto l
	}
	*I(p.Add(a, v(u(n))+4)) = w + 1472
	e = w
m:
	if e == 0 {
		goto n
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 280, 4)))
	aD = Fn28402(m, e, 13400, l, aC, bI)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
n:
	N = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = e
	if N == 0 {
		O = e
		goto o
	}
	aF = Fn28404(m, N)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *I(p.Add(a, v(u(l0))+12))
	O = aH
o:
	if O == 0 {
		goto d
	}
	aI = *I(p.Add(a, v(u(l0))+8))
	d = aI
g:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1698, 1))))
	V = 0
	*B(p.Add(a, v(u(d))+1698)) = b(V)
	E = *J(p.Add(a, v(u(d))+104))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if W == V {
		q = d
		goto p
	}
	X = *I(p.Add(a, v(u(l0))+28))
	f = X
q:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 40, 4)))
	Z = m.T0[aP].(func(*base.Module, i) i)(m, Y)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	aa = *I(p.Add(a, v(u(l0))+8))
	bJ = j(*U(p.Add(a, base.MemoryEA(m, v(u(Z)), 16, 4))))
	bK = *J(p.Add(a, base.MemoryEA(m, v(u(aa)), 104, 8)))
	*J(p.Add(a, v(u(aa))+104)) = j(1)<<(uint(bJ)%64) | bK
	ab = *I(p.Add(a, u(f)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 8, 4)))
	aT = m.T0[aS].(func(*base.Module, i) i)(m, ab)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	if aT != 0 {
		goto c
	}
h:
	ac = *I(p.Add(a, u(f)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 12, 4)))
	ad = m.T0[aW].(func(*base.Module, i) i)(m, ac)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	if ad == 0 {
		goto r
	}
	if ad != -1 {
		goto c
	}
	ae = f + 4
	if ae != X+W<<2 {
		f = ae
		goto q
	}
	aY = *I(p.Add(a, v(u(l0))+8))
	q = aY
p:
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 1698, 1))) = b(y)
	*J(p.Add(a, v(u(q))+104)) = E
	bl = *I(p.Add(a, v(u(l0))+12))
	bm = Fn28411(m, bl, q)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm != 0 {
		goto d
	}
	bo = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))) = b(bo)
	r = *I(p.Add(a, v(u(l0))+8))
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 1697, 1))))
	if bp != 1 {
		goto i
	}
	bq = 0
	*B(p.Add(a, v(u(r))+1697)) = b(bq)
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 1706, 1))))
	if br != 1 {
		goto i
	}
	ah = *I(p.Add(a, v(u(r))+4))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 260, 4)))
	bu = m.T0[bt].(func(*base.Module, i, i) i)(m, ah, 8)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
i:
	C = *I(p.Add(a, v(u(l0))+16))
	ai = 0
	*I(p.Add(a, v(u(l0))+16)) = ai
	if C == ai {
		goto s
	}
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 0, 4)))
	by = m.T0[bx].(func(*base.Module, i) i)(m, C)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
s:
	bA = *I(p.Add(a, v(u(l0))+4))
	bB = *I(p.Add(a, v(u(l0))+8))
	h = 0
	aj = Fn25310(m, bA, bB, h, h, h, h, h)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	D = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = aj
	if D == 0 {
		ak = aj
		goto t
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 0, 4)))
	bF = m.T0[bE].(func(*base.Module, i) i)(m, D)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *I(p.Add(a, v(u(l0))+16))
	ak = bH
t:
	return base.B2i32(ak == 0)
a:
	return 0
d:
	return 1
k:
	Fn28407(m, L)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(l0))+8))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 1784, 4)))
	Q = 0
	*I(p.Add(a, v(u(x))+1784)) = Q
	if P == Q {
		o = x
		goto u
	}
	Fn9058(m, P)
	a = m.M
	aK = *I(p.Add(a, v(u(l0))+8))
	o = aK
u:
	R = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 1780, 1))) = b(R)
	S = *I(p.Add(a, v(u(o))+1776))
	if S == R {
		d = o
		goto g
	}
	Fn52066(m, S)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *I(p.Add(a, v(u(l0))+8))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 1776, 4)))
	Fn9058(m, aN)
	a = m.M
	T = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 1776, 4))) = 0
	d = T
	goto g
l:
	az = Fn52150(m, n, 1472)
	a = m.M
	aA = m.ExcPending
	if aA == 0 {
		e = az
		goto m
	}
	m.ExcPending = 0
	m.G0 = F
	Fn8954(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bk = i(m.ExcTag)
	bL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = F
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 1698, 1))) = b(y)
	*J(p.Add(a, v(u(ag))+104)) = E
	{
		m.ExcTag = u(bk)
		m.ExcVals[0] = v(bL)
		m.ExcPending = 1
	}
	goto a
v:
	af = *I(p.Add(a, v(u(l0))+8))
	*B(p.Add(a, base.MemoryEA(m, v(u(af)), 1698, 1))) = b(y)
	*J(p.Add(a, v(u(af))+104)) = E
	goto d
c:
	goto v
r:
	aZ = *I(p.Add(a, v(u(l0))+4))
	a0 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, aZ, i(6288), 4)))))
	if a0 != 0 {
		goto c
	}
	z = *I(p.Add(a, v(u(l0))+20))
	if z == 0 {
		goto w
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 40, 4)))
	a3 = m.T0[a2].(func(*base.Module, i) i)(m, z)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	a5 = Fn22516(m, a3)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	if a5 != 0 {
		goto h
	}
w:
	A = *I(p.Add(a, v(u(Z))+12))
	a7 = *I(p.Add(a, v(u(l0))+8))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 56, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 248, 4)))
	m.T0[ba].(func(*base.Module, i, i))(m, A, a8)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 36, 4)))
	g = *I(p.Add(a, v(u(l0))+12))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 1380, 4)))
	be = *I(p.Add(a, v(u(g))+904))
	if u(bd) <= u(be) {
		goto x
	}
	bf = Fn28405(m, g)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	if bf != 0 {
		goto c
	}
x:
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 1400, 4)))
	bi = Fn52312(m, g+1104, bc, 0, bh)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	if bi != 0 {
		goto h
	}
	goto c
	goto c
}
func Fn22870(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aC, h, k, aD, n, aE, aF, T, U, V, aG, W, aH, X, Y, d i
	var c, aI, aJ, aK, A, aL, Z, aM, aa, aN, aO, l, e, ab, aP, o i
	var aQ, ac, ad, s, w, aR, L, aS, aT, C, aU, ae, aV, af, aW, D i
	var aX, ag, aY, ah, aZ, a0, a1, ai, x, g, a2, aj, a3, a4, N, ak i
	var a5, a6, y, al, am, an, a7, a8, ao, ap, a9, ba, bb, z, bc, bd i
	var be, bf, q, bg, t, E, aq, ar, O, bh, as, G, at, bi, P, bj i
	var au, bk, H, Q, bl, bm, bn, bo, bp, K, bq, r, br, bs, av, aw i
	var ax, bt, ay, az, R i
	var bu, bv, bw, bx j
	var aA, aB f
	_, _, _ = aL, aU, aX
	aC = m.G0
	h = aC - 32
	m.G0 = h
	k = Fn52206(m, 12, 16)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto d
	}
	if k != 0 {
		goto q
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if n == 0 {
		goto f
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	if aE == 0 {
		goto f
	}
	aF = *I(p.Add(a, v(u(n))+12))
	Fn22864(m, n, aF)
	a = m.M
	T = 0
	*I(p.Add(a, v(u(n))+12)) = T
	U = *I(p.Add(a, v(u(n))+4))
	if U == T {
		goto g
	}
	V = U << 2
	if V == 0 {
		goto g
	}
	aG = *I(p.Add(a, u(n)))
	base.MemoryFill(m, aG, i(0), V)
g:
	*I(p.Add(a, v(u(n))+20)) = 0
f:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if W == 0 {
		goto r
	}
	Fn9058(m, W)
	a = m.M
	*I(p.Add(a, v(u(l0))+4)) = 0
r:
	R = 1
h:
	m.G0 = h + 32
	return R
q:
	aH = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 1))) = b(aH)
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(k))) = X
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, v(u(k))+4)) = Y
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn9782(m, h+4, X, Y)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		K = k
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8))) = 1
	*J(p.Add(a, v(u(h))+16)) = 4
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	aL = base.B2i32(A < 0)
	if A < 0 {
		goto s
	}
	Z = c
t:
	aM = *I(p.Add(a, v(u(c))+4))
	if A < 0 {
		goto u
	}
	aa = A
v:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	m.T0[aN].(func(*base.Module, i, i, i, i, i))(m, aJ, Z, aa, h+24, h+16)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		z = k
		goto a
	}
	l = *I(p.Add(a, v(u(h))+24))
	e = *I(p.Add(a, v(u(d))+4))
	if e != 0 {
		goto w
	}
	x = 0
b:
	g = Fn52206(m, 24, 1040)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		z = k
		goto a
	}
	if g != 0 {
		goto x
	}
	aj = Fn9036(m, 4)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))) = 9706628
	Fn9040(m, aj, 9706744, 3542)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		z = k
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
i:
	az = Q ^ 1
	if H == 0 {
		R = az
		goto h
	}
	Fn9058(m, H)
	a = m.M
	R = az
	goto h
y:
	r = *I(p.Add(a, u(l0)))
	if r == 0 {
		goto j
	}
	br = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4)))
	if br == 0 {
		goto j
	}
	bs = *I(p.Add(a, v(u(r))+12))
	Fn22864(m, r, bs)
	a = m.M
	av = 0
	*I(p.Add(a, v(u(r))+12)) = av
	aw = *I(p.Add(a, v(u(r))+4))
	if aw == av {
		goto k
	}
	ax = aw << 2
	if ax == 0 {
		goto k
	}
	bt = *I(p.Add(a, u(r)))
	base.MemoryFill(m, bt, i(0), ax)
k:
	*I(p.Add(a, v(u(r))+20)) = 0
j:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if ay == 0 {
		goto z
	}
	Fn9058(m, ay)
	a = m.M
	*I(p.Add(a, v(u(l0))+4)) = 0
z:
	goto i
e:
	bq = i(m.ExcTag)
	bx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = h
	if K == 0 {
		goto A
	}
	Fn9058(m, K)
	a = m.M
A:
	{
		m.ExcTag = u(bq)
		m.ExcVals[0] = v(bx)
		m.ExcPending = 1
	}
	goto d
l:
	bl = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < bl {
		goto B
	}
	bm = *I(p.Add(a, u(c)))
	bn = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, bm, bn&2147483647)
	a = m.M
B:
	if Q != 0 {
		goto i
	}
	bo = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(h))) = bo
	Fn52178(m, 3026, 0, h)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		K = H
		goto e
	}
	goto y
c:
	aq = *I(p.Add(a, u(d)))
	ar = aq + E<<2
	O = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	if O != 0 {
		goto C
	}
	bh = *I(p.Add(a, v(u(d))+12))
	*I(p.Add(a, u(g))) = bh
	*I(p.Add(a, v(u(d))+12)) = g
	*I(p.Add(a, u(ar))) = d + 12
	as = *I(p.Add(a, u(g)))
	if as == 0 {
		goto m
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 4, 4)))
	at = t + -1
	if t&at != 0 {
		goto D
	}
	P = G & at
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(aq+P<<2)), 0, 4))) = g
m:
	au = 1
	bk = *I(p.Add(a, v(u(d))+20))
	*I(p.Add(a, v(u(d))+20)) = bk + au
	H = 0
	Q = au
	goto l
E:
	q = *I(p.Add(a, v(u(d))+4))
	if q&(q+-1) != 0 {
		goto F
	}
	t = q
	E = (q + -1) & l
	goto c
a:
	bc = i(m.ExcTag)
	bw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = h
	bd = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < bd {
		goto G
	}
	be = *I(p.Add(a, u(c)))
	bf = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, be, bf&2147483647)
	a = m.M
G:
	{
		m.ExcTag = u(bc)
		m.ExcVals[0] = v(bw)
		m.ExcPending = 1
	}
	K = z
	goto e
s:
	Z = aK
	goto t
u:
	aa = aM
	goto v
w:
	ab = base.I32_popcnt(e)
	if 1 < u(ab) {
		goto H
	}
	o = (e + -1) & l
o:
	aQ = *I(p.Add(a, u(d)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(aQ+o<<2)), 0, 4)))
	if ac == 0 {
		x = o
		goto b
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if ad == 0 {
		x = o
		goto b
	}
	s = ad
I:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if w == l {
		goto J
	}
	if 1 < u(ab) {
		goto K
	}
	L = w & (e + -1)
p:
	if L != o {
		x = o
		goto b
	}
L:
	ai = *I(p.Add(a, u(s)))
	if ai != 0 {
		s = ai
		goto I
	}
	x = o
	goto b
H:
	if u(l) < u(e) {
		o = l
		goto o
	}
	aP = base.I32_rem_u_s(l, e)
	o = aP
	goto o
J:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 19, 1))))
	aU = base.B2i32(C < 0)
	if C < 0 {
		goto M
	}
	ae = s + 8
N:
	aV = *I(p.Add(a, v(u(s))+12))
	if C < 0 {
		goto O
	}
	af = C
P:
	aW = *I(p.Add(a, u(c)))
	D = i(*S(p.Add(a, v(u(c))+11)))
	aX = base.B2i32(D < 0)
	if D < 0 {
		goto Q
	}
	ag = c
R:
	aY = *I(p.Add(a, v(u(c))+4))
	if D < 0 {
		goto S
	}
	ah = D
T:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	a0 = m.T0[aZ].(func(*base.Module, i, i, i, i, i) i)(m, aS, ae, af, ag, ah)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		z = k
		goto a
	}
	if a0 != 0 {
		goto L
	}
	H = k
	Q = 0
	goto l
K:
	if u(w) < u(e) {
		L = w
		goto p
	}
	aR = base.I32_rem_u_s(w, e)
	L = aR
	goto p
M:
	ae = aT
	goto N
O:
	af = aV
	goto P
Q:
	ag = aW
	goto R
S:
	ah = aY
	goto T
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = l
	N = 0
	*I(p.Add(a, u(g))) = N
	bu = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = bu
	ak = c + 8
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 4))) = a5
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4))) = k
	*J(p.Add(a, u(c))) = 0
	*I(p.Add(a, u(ak))) = N
	aA = *F(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	a6 = *I(p.Add(a, v(u(d))+20))
	aB = base.F32_convert_i32_u(a6 + 1)
	if e == N {
		goto U
	}
	if base.F32_lt(base.F32_mul(aA, base.F32_convert_i32_u(e)), aB) == 0 {
		t = e
		E = x
		goto c
	}
U:
	y = g + 8
	al = e<<1 | (base.B2i32(u(e) < 3) | base.B2i32(e&(e+-1) != 0))
	am = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(aB, aA)))
	if u(am) < u(al) {
		goto V
	}
	an = am
W:
	Fn22868(m, d, an)
	a = m.M
	a7 = m.ExcPending
	if a7 == 0 {
		goto E
	}
	a8 = i(m.ExcTag)
	bv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = h
	ao = 0
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4)))
	*I(p.Add(a, v(u(y))+12)) = ao
	if ap == ao {
		goto X
	}
	Fn9058(m, ap)
	a = m.M
X:
	a9 = i(*S(p.Add(a, v(u(y))+11)))
	if -1 < a9 {
		goto Y
	}
	ba = *I(p.Add(a, u(y)))
	bb = *I(p.Add(a, v(u(y))+8))
	Fn9018(m, ba, bb&2147483647)
	a = m.M
Y:
	Fn9058(m, g)
	a = m.M
	{
		m.ExcTag = u(a8)
		m.ExcVals[0] = v(bv)
		m.ExcPending = 1
	}
	z = 0
	goto a
V:
	an = al
	goto W
F:
	if !(u(q) <= u(l)) {
		t = q
		E = l
		goto c
	}
	bg = base.I32_rem_u_s(l, q)
	t = q
	E = bg
	goto c
C:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	*I(p.Add(a, u(g))) = bj
	*I(p.Add(a, u(O))) = g
	goto m
D:
	if u(G) < u(t) {
		P = G
		goto n
	}
	bi = base.I32_rem_u_s(G, t)
	P = bi
	goto n
}
func Fn22982(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bl, g, ab, bm, ay, bn, bo, bp, az, aA, l, ac, c, S, aB, bq i
	var br, bs, aC, ad, bt, ae, bu, bv, aD, T, af, bw, aE, bx, by, bz i
	var bA, s, ag, bB, bC, aF, aG, n, aH, bD, f, V, ah, aI, aJ, ai i
	var bE, aj, bF, bG, bH, bI, bJ, aK, W, ak, bK, aL, aM, bL, bM, bN i
	var bO, t, al, bP, bQ, aN, aO, X, am, bR, D, an, ao, E, o, q i
	var aP, bS, F, aQ, aR, G, bT, K, aS, aT, L, bU, N, aU, aV, aW i
	var O, bV, aX, r, d, e, bW, Y, ap, bX, aY, aZ, a0, aq, ar, Z i
	var y, z, aa, a1, bY, a2, a3, a4, bZ, b0, b1, b2, w, as, b3, b4 i
	var a5, a6, P, a7, a8, a9, ba, at, b5, au, b6, b7, b8, b9, bb, ca i
	var cb, cc, cd, x, av, ce, cf, bc, bd, Q, be, bf, bg, bh, aw, cg i
	var ax, ch, ci, cj, ck, bi, A i
	var bj, R, cl, bk, cm, C j
	_, _, _, _, _, _, _, _, _ = bC, bG, bQ, b4, b5, b7, cf, cg, ci
	bl = m.G0
	g = bl - 16
	m.G0 = g
	ab = 0
	bm = m.G1
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(bm+384)), 0, 4)))
	if ay == ab {
		az = ab
		goto m
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 4260, 4)))
	Fn15659(m, g+8, bn, 825039, 28)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto c
	}
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 1))))
	az = bp
m:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if aA == 0 {
		A = ab
		goto d
	}
	l = l3 + 8
	ac = aA
n:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 20, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	aB = 0
	if (base.B2i32(S&131072 == aB)|az)&1 == aB {
		goto a
	}
	if l2 == 0 {
		goto o
	}
	switch l1 {
	case 0:
		goto p
	case 1:
		goto q
	case 2, 3, 4:
		goto r
	default:
		aC = 0
	}
s:
	ad = aC
h:
	if ad == 0 {
		goto a
	}
	bt = *I(p.Add(a, v(u(c))+28))
	ae = bt
i:
	if ae&4096 != 0 {
		goto a
	}
	bu = *I(p.Add(a, base.MemoryEA(m, 0, 17902168, 4)))
	if l0 != bu {
		goto t
	}
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 1))))
	if bv&128 == 0 {
		goto u
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	T = *I(p.Add(a, v(u(l3))+4))
	if T < 0 {
		goto v
	}
	af = T
w:
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	if -1 < T {
		goto x
	}
	aE = bw
y:
	if af != aE {
		s = T
		ag = aD
		goto j
	}
	bx = Fn22983(m, l3, af<<1)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto c
	}
	if bx == 0 {
		goto z
	}
	A = 1
d:
	m.G0 = g + 16
	return A
c:
	return 0
A:
	A = 0
	goto d
a:
	bi = *I(p.Add(a, u(ac)))
	if bi != 0 {
		ac = bi
		goto n
	}
	goto A
o:
	if l1 != 2 {
		ae = S
		goto i
	}
	if S&3 == 0 {
		goto a
	}
	ae = S
	goto i
p:
	bs = i(*B(p.Add(a, v(u(c))+28)))
	aC = base.B2i32(bs&6 != 0)
	goto s
q:
	br = i(*B(p.Add(a, v(u(c))+28)))
	ad = base.B2i32(br&6 != 0)
	goto h
r:
	bq = i(*B(p.Add(a, v(u(c))+28)))
	ad = base.B2i32(bq&3 != 0)
	goto h
t:
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	D = *I(p.Add(a, v(u(l3))+4))
	if -1 < D {
		goto B
	}
	an = bR
C:
	ao = *I(p.Add(a, v(u(l3))+12))
	if D < 0 {
		goto D
	}
	E = D
E:
	C = *J(p.Add(a, v(u(c))+8))
	o = *I(p.Add(a, v(u(c))+8))
	q = *I(p.Add(a, v(u(c))+12))
	aP = 0
	if o&3 == aP {
		goto k
	}
	if q == 0 {
		goto k
	}
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if bS != 46 {
		goto F
	}
	y = o
	z = q
e:
	aa = y
	a1 = z
G:
	bY = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))))
	if bY != 46 {
		goto H
	}
	a3 = aa
I:
	if a3 != 0 {
		goto J
	}
	if E != an {
		w = D
		as = ao
		goto K
	}
	a4 = 1
	bZ = Fn22983(m, l3, E<<(uint(a4)%32))
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto c
	}
	if bZ != 0 {
		A = a4
		goto d
	}
	b1 = *I(p.Add(a, v(u(l3))+12))
	b2 = *I(p.Add(a, v(u(l3))+4))
	w = b2
	as = b1
K:
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	b4 = base.B2i32(w < 0)
	if w < 0 {
		goto L
	}
	a5 = l
M:
	if w < 0 {
		goto N
	}
	a6 = w
O:
	P = a5 + a6*408
	if w < 0 {
		goto P
	}
	*I(p.Add(a, v(u(l3))+4)) = w + 1
Q:
	a7 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(P)), 12, 1))) = b(a7)
	*B(p.Add(a, v(u(P))+4)) = b(a7)
	*I(p.Add(a, u(P))) = 2
	a8 = P + 16
	a9 = base.I32_wrap_i64(j(v(C) >> 32))
	ba = 192
	if u(a9) < u(ba) {
		goto R
	}
	at = ba
S:
	b5 = Fn9466(m, a8, base.I32_wrap_i64(C), at)
	a = m.M
	au = a8 + at
	b6 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 1))) = b(b6)
	if v(C) < 828928688128 {
		goto T
	}
	b7 = 0
	b8 = i(*H(p.Add(a, k[17])))
	*H(p.Add(a, base.MemoryEA(m, v(u(au+-3)), 0, 2))) = h(b8)
	b9 = i(*B(p.Add(a, k[18])))
	*B(p.Add(a, base.MemoryEA(m, v(u(au+-1)), 0, 1))) = b(b9)
T:
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 212, 4))) = 0
	goto a
u:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	W = *I(p.Add(a, v(u(l3))+4))
	if W < 0 {
		goto U
	}
	ak = W
V:
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	if -1 < W {
		goto W
	}
	aL = bK
X:
	if ak != aL {
		t = W
		al = aK
		goto Y
	}
	aM = 1
	bL = Fn22983(m, l3, ak<<(uint(aM)%32))
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto c
	}
	if bL != 0 {
		A = aM
		goto d
	}
	bN = *I(p.Add(a, v(u(l3))+12))
	bO = *I(p.Add(a, v(u(l3))+4))
	t = bO
	al = bN
Y:
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	bQ = base.B2i32(t < 0)
	if t < 0 {
		goto Z
	}
	aN = l
aa:
	if t < 0 {
		goto ab
	}
	aO = t
ac:
	X = aN + aO*408
	if t < 0 {
		goto ad
	}
	*I(p.Add(a, v(u(l3))+4)) = t + 1
ae:
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 16, 4))) = c
	am = 0
	*B(p.Add(a, v(u(X))+12)) = b(am)
	*B(p.Add(a, v(u(X))+4)) = b(am)
	*I(p.Add(a, u(X))) = am
	goto a
j:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	bC = base.B2i32(s < 0)
	if s < 0 {
		goto af
	}
	aF = l
ag:
	if s < 0 {
		goto ah
	}
	aG = s
ai:
	n = aF + aG*408
	if s < 0 {
		goto aj
	}
	*I(p.Add(a, v(u(l3))+4)) = s + 1
ak:
	bj = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = bj
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = bj
	aH = 0
	bD = m.G0
	f = bD - 32
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 240, 4))) = c
	*B(p.Add(a, v(u(n))+12)) = b(aH)
	*B(p.Add(a, v(u(n))+4)) = b(aH)
	*I(p.Add(a, u(n))) = 1
	V = n + 16
	R = *J(p.Add(a, v(u(c))+8))
	ah = *I(p.Add(a, v(u(g))+4))
	if ah != 0 {
		goto al
	}
	*I(p.Add(a, v(u(n))+236)) = 0
	aI = base.I32_wrap_i64(j(v(R) >> 32))
	aJ = 217
	if u(aI) < u(aJ) {
		goto am
	}
	ai = aJ
an:
	bE = Fn9482(m, V, base.I32_wrap_i64(R), ai)
	a = m.M
	aj = bE + ai
	bF = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 1))) = b(bF)
	if v(R) < 936302870528 {
		goto f
	}
	bG = 0
	bH = i(*H(p.Add(a, k[17])))
	*H(p.Add(a, base.MemoryEA(m, v(u(aj+-3)), 0, 2))) = h(bH)
	bI = i(*B(p.Add(a, k[18])))
	*B(p.Add(a, base.MemoryEA(m, v(u(aj+-1)), 0, 1))) = b(bI)
f:
	m.G0 = f + 32
	goto a
v:
	af = aD
	goto w
x:
	aE = 200
	goto y
z:
	bz = *I(p.Add(a, v(u(l3))+12))
	bA = *I(p.Add(a, v(u(l3))+4))
	s = bA
	ag = bz
	goto j
af:
	aF = bB
	goto ag
ah:
	aG = ag
	goto ai
aj:
	*I(p.Add(a, v(u(l3))+12)) = ag + 1
	goto ak
al:
	*U(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4))) = u(R)
	cl = j(v(R) >> 32)
	*U(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4))) = u(cl)
	bk = *J(p.Add(a, u(g)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8))) = bk
	*J(p.Add(a, v(u(f))+8)) = bk
	cm = *J(p.Add(a, v(u(f))+16))
	*J(p.Add(a, u(f))) = cm
	Fn22965(m, V, 218, f+8, f)
	a = m.M
	if 192 < u(ah) {
		goto ao
	}
	*I(p.Add(a, v(u(n))+236)) = ah
	goto f
am:
	ai = aI
	goto an
ao:
	bJ = Fn9469(m, V, 46)
	a = m.M
	*I(p.Add(a, v(u(n))+236)) = bJ - V
	goto f
U:
	ak = aK
	goto V
W:
	aL = 200
	goto X
Z:
	aN = bP
	goto aa
ab:
	aO = al
	goto ac
ad:
	*I(p.Add(a, v(u(l3))+12)) = al + 1
	goto ae
B:
	an = 200
	goto C
D:
	E = ao
	goto E
J:
	if E != an {
		x = D
		av = ao
		goto ap
	}
	bb = 1
	ca = Fn22983(m, l3, E<<(uint(bb)%32))
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto c
	}
	if ca != 0 {
		A = bb
		goto d
	}
	cc = *I(p.Add(a, v(u(l3))+12))
	cd = *I(p.Add(a, v(u(l3))+4))
	x = cd
	av = cc
ap:
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	cf = base.B2i32(x < 0)
	if x < 0 {
		goto aq
	}
	bc = l
ar:
	if x < 0 {
		goto as
	}
	bd = x
at:
	Q = bc + bd*408
	if x < 0 {
		goto au
	}
	*I(p.Add(a, v(u(l3))+4)) = x + 1
av:
	be = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 1))) = b(be)
	*B(p.Add(a, v(u(Q))+4)) = b(be)
	*I(p.Add(a, u(Q))) = 3
	bf = Q + 16
	bg = base.I32_wrap_i64(j(v(C) >> 32))
	bh = 385
	if u(bg) < u(bh) {
		goto aw
	}
	aw = bh
ax:
	cg = Fn9466(m, bf, base.I32_wrap_i64(C), aw)
	a = m.M
	ax = bf + aw
	ch = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 1))) = b(ch)
	if v(C) < 1657857376256 {
		goto ay
	}
	ci = 0
	cj = i(*H(p.Add(a, k[17])))
	*H(p.Add(a, base.MemoryEA(m, v(u(ax+-3)), 0, 2))) = h(cj)
	ck = i(*B(p.Add(a, k[18])))
	*B(p.Add(a, base.MemoryEA(m, v(u(ax+-1)), 0, 1))) = b(ck)
ay:
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 404, 4))) = 0
	goto a
g:
	a3 = 0
	goto I
b:
	if r == 0 {
		goto g
	}
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if bW == 46 {
		ar = d
		Z = e
		goto l
	}
	if u(e) < 4 {
		ar = d
		Z = e
		goto l
	}
	Y = d
	ap = e
az:
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	aY = bX ^ 774778414
	aZ = -2139062144
	if (16843008-aY|aY)&aZ != aZ {
		y = Y
		z = ap
		goto e
	}
	a0 = Y + 4
	aq = ap + -4
	if 3 < u(aq) {
		Y = a0
		ap = aq
		goto az
	}
	ar = a0
	Z = aq
l:
	if Z == 0 {
		goto g
	}
	y = ar
	z = Z
	goto e
k:
	r = base.B2i32(q != aP)
	d = o
	e = q
	goto b
F:
	F = q + -1
	aQ = 0
	aR = base.B2i32(F != aQ)
	G = o + 1
	if G&3 == aQ {
		r = aR
		d = G
		e = F
		goto b
	}
	if F == 0 {
		r = aR
		d = G
		e = F
		goto b
	}
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	if bT == 46 {
		y = G
		z = F
		goto e
	}
	K = q + -2
	aS = 0
	aT = base.B2i32(K != aS)
	L = o + 2
	if L&3 == aS {
		r = aT
		d = L
		e = K
		goto b
	}
	if K == 0 {
		r = aT
		d = L
		e = K
		goto b
	}
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	if bU == 46 {
		y = L
		z = K
		goto e
	}
	N = q + -3
	aU = 0
	aV = base.B2i32(N != aU)
	aW = 3
	O = o + aW
	if O&aW == aU {
		r = aV
		d = O
		e = N
		goto b
	}
	if N == 0 {
		r = aV
		d = O
		e = N
		goto b
	}
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	if bV == 46 {
		y = O
		z = N
		goto e
	}
	aX = q + -4
	r = base.B2i32(aX != 0)
	d = o + 4
	e = aX
	goto b
H:
	a2 = a1 + -1
	if a2 != 0 {
		aa = aa + 1
		a1 = a2
		goto G
	}
	goto g
L:
	a5 = b3
	goto M
N:
	a6 = as
	goto O
P:
	*I(p.Add(a, v(u(l3))+12)) = as + 1
	goto Q
R:
	at = a9
	goto S
aq:
	bc = ce
	goto ar
as:
	bd = av
	goto at
au:
	*I(p.Add(a, v(u(l3))+12)) = av + 1
	goto av
aw:
	aw = bg
	goto ax
}
func Fn23943(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, c, aa, ab, ac, ad, D, g, ae, af, ag, ah, ai, aj, ak, E i
	var F, al, G, am, n, an, H, ao, ap, K, L, aq, ar, as, at, N i
	var au, av, aw, ax, e, ay, az, o, O, aA, q, P, aB, r, Q, h i
	var R, s, S, t, aC, w, x, aD, y, z, aE, aF, aG, aH, aI, aJ i
	var aK, d, aL, aM, A, aN, aO, aP, aQ, aR, aS, aT, aU, T, V, aV i
	var aW, aX, aY, aZ, a0, a1, a2, l, a3, a4, a5, a6, a7, a8, a9, ba i
	var bb, bc, bd, W, be, bf, bg, bh, bi, X, bj, bk, bl, bm, C, bn i
	var Y, bo, f i
	var bp, bq, br j
	_, _, _, _, _, _, _, _, _, _ = aj, ao, as, aG, aJ, aT, ba, bf, bh, bl
	Z = m.G0
	c = Z - 9312
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 9308, 4))) = l0
	if l2 == 0 {
		goto e
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 360, 4)))
	ac = m.T0[ab].(func(*base.Module, i) i)(m, l2)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if ac == 0 {
		goto e
	}
	D = 1
	g = Fn28261(m, l3)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if g == 0 {
		f = D
		goto d
	}
	af = Fn28267(m, g, l0, l2)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if af == 0 {
		goto g
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	aj = m.T0[ai].(func(*base.Module, i) i)(m, g)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	f = D
d:
	m.G0 = c + 9312
	return f
e:
	E = 0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 292, 1))))
	if al != 1 {
		f = E
		goto d
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	if G == 0 {
		goto h
	}
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 1216, 1))))
	if am != 0 {
		f = E
		goto d
	}
h:
	n = 0
	*B(p.Add(a, v(u(F))+292)) = b(n)
	an = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(18379848), 4)))))
	if an == 1 {
		f = n
		goto d
	}
	H = 0
	*B(p.Add(a, v(u(c))+v(k[19]))) = b(H)
	*I(p.Add(a, v(u(c))+v(k[20]))) = H
	*I(p.Add(a, v(u(c))+v(k[21]))) = 15060140
	*J(p.Add(a, v(u(c))+v(k[22]))) = 0
	ao = Fn28764(m, c+9288, 1534958, 15)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 196, 4)))
	L = *I(p.Add(a, v(u(c))+v(k[23])))
	aq = Fn9478(m, K)
	a = m.M
	Fn26873(m, L, c+9288, K, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = Fn28764(m, c+9288, 1409169, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 204, 4)))
	au = Fn9478(m, N)
	a = m.M
	Fn26873(m, L, c+9288, N, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = Fn28764(m, c+9288, 1089542, 63)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto i
	}
	e = Fn9626(m, c+16)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	o = 0
	O = Fn64572(m, az, 65536, o, o)
	a = m.M
	if O == o {
		goto j
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = 1
j:
	aA = *I(p.Add(a, u(e)))
	q = 0
	P = Fn64572(m, aA, 2, q, q)
	a = m.M
	if P == q {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = 10724
k:
	aB = *I(p.Add(a, u(e)))
	r = 0
	Q = Fn64572(m, aB, 128, r, r)
	a = m.M
	if Q == r {
		goto l
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = 3916
l:
	h = 28
m:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[24]))), 0, 1))))
	if R == 47 {
		goto f
	}
	if R == 92 {
		goto f
	}
	s = -1
	S = h + s
	if S != s {
		h = S
		goto m
	}
	t = s
n:
	aC = *I(p.Add(a, u(e)))
	w = 0
	x = Fn64572(m, aC, 64, w, w)
	a = m.M
	if x == w {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = 27 - t
	*I(p.Add(a, u(x))) = t + 514684
o:
	aD = *I(p.Add(a, u(e)))
	y = 0
	z = Fn64572(m, aD, 256, y, y)
	a = m.M
	if z == y {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))) = 21
	*I(p.Add(a, u(z))) = 323425
p:
	aE = *I(p.Add(a, v(u(l1))+196))
	aF = *I(p.Add(a, v(u(l1))+204))
	*I(p.Add(a, v(u(c))+4)) = aF
	*I(p.Add(a, u(c))) = aE
	aG = Fn9627(m, e, 10724, c)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto q
	}
	bh = Fn9629(m, e)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 216, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 8, 4)))
	bl = m.T0[bk].(func(*base.Module, i) i)(m, X)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	C = 1
r:
	bn = i(*B(p.Add(a, v(u(c))+v(k[19]))))
	if bn != 1 {
		f = C
		goto d
	}
	Y = 0
	*I(p.Add(a, v(u(c))+v(k[20]))) = Y
	*B(p.Add(a, v(u(c))+v(k[19]))) = b(Y)
	bo = *I(p.Add(a, v(u(c))+v(k[22])))
	Fn9058(m, bo)
	a = m.M
	f = C
	goto d
b:
	return 0
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 216, 4))) = g
	goto e
s:
	bf = Fn24126(m, d)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	C = aZ
	goto r
a:
	bc = i(m.ExcTag)
	br = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 9304, 1))))
	if bd != 1 {
		goto t
	}
	W = 0
	*I(p.Add(a, v(u(c))+v(k[20]))) = W
	*B(p.Add(a, v(u(c))+v(k[19]))) = b(W)
	be = *I(p.Add(a, v(u(c))+v(k[22])))
	Fn9058(m, be)
	a = m.M
t:
	{
		m.ExcTag = u(bc)
		m.ExcVals[0] = v(br)
		m.ExcPending = 1
	}
	goto b
i:
	d = Fn24075(m, c+16, 1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 3380, 4))) = c + 9308
	aM = *I(p.Add(a, base.MemoryEA(m, 0, 17901396, 4)))
	A = Fn20551(m, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto c
	}
	*I(p.Add(a, v(u(d))+3120)) = A
	*I(p.Add(a, v(u(d))+1712)) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 6208, 4))) = A
	*I(p.Add(a, v(u(d))+3124)) = d + 4444
	aO = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aO+384)), 0, 4))) = d
	aP = 1
	*B(p.Add(a, v(u(d))+v(k[25]))) = b(aP)
	aQ = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aQ+380)), 0, 4))) = d + 12
	aR = Fn9565(m)
	a = m.M
	*I(p.Add(a, v(u(d))+v(k[26]))) = aR
	aS = *I(p.Add(a, v(u(c))+v(k[23])))
	aT = Fn24114(m, d, aS+1072)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto c
	}
	T = 0
	*B(p.Add(a, v(u(d))+1816)) = b(T)
	*I(p.Add(a, v(u(d))+1792)) = T
	V = *I(p.Add(a, k[27]))
	Fn20544(m, V, d)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto c
	}
	aW = Fn11009(m, c+9288)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto c
	}
	aY = *I(p.Add(a, v(u(c))+v(k[28])))
	aZ = Fn43745(m, 18376512, d, aW, aY, 8)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto c
	}
	*I(p.Add(a, v(u(d))+v(k[26]))) = 0
	a1 = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(a1+384)), 0, 4))) = 0
	a2 = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(a2+380)), 0, 4))) = 0
	l = *I(p.Add(a, v(u(c))+v(k[23])))
	a3 = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(a3+384)), 0, 4))) = l
	a4 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 4404, 1))) = b(a4)
	a5 = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(a5+380)), 0, 4))) = l + 12
	a6 = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 6204, 4))) = a6
	Fn24123(m, d)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto c
	}
	Fn20548(m, V, d)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto c
	}
	goto s
f:
	t = h
	goto n
q:
	aI = i(m.ExcTag)
	bp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aJ = Fn9629(m, e)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	{
		m.ExcTag = u(aI)
		m.ExcVals[0] = v(bp)
		m.ExcPending = 1
	}
	goto a
c:
	a9 = i(m.ExcTag)
	bq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ba = Fn24126(m, d)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	{
		m.ExcTag = u(a9)
		m.ExcVals[0] = v(bq)
		m.ExcPending = 1
	}
	goto a
}
func Fn25732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var F, G, H, K, L, N, O, P, r, s, o, t, w, x, Q, R i
	var S, T, U, V, W, X, Y, Z, h, q, l, b, c, aa, ab, y i
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar i
	var as, at, au, n, av, z, aw, ax, ay, az, aA, aB, aC, aD, aE, aF i
	var aG, aH, d, aI, A, B, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS i
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, e, a5, C, a6 i
	var a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, f i
	var bm, D, E, bn, bo, bp, bq, g i
	var br, bs, bt, bu j
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 116, 4)))
	H = m.T0[G].(func(*base.Module, i) i)(m, l3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H != 12 {
		goto i
	}
	L = *I(p.Add(a, u(l3)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 672, 4)))
	O = m.T0[N].(func(*base.Module, i) i)(m, l3)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	r = l3 + 164
j:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	t = 0
	w = base.B2i32(o != t)
	if o == t {
		g = w
		goto c
	}
	if O == 14 {
		goto k
	}
	x = o
l:
	Q = Fn25732(m, l0, l1, x, o, l4, l5)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		r = s
		goto j
	}
	g = w
c:
	return g
i:
	S = *I(p.Add(a, u(l3)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 204, 4)))
	U = m.T0[T].(func(*base.Module, i) i)(m, l3)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 1 {
		goto b
	}
	W = *I(p.Add(a, u(l3)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 668, 4)))
	Y = m.T0[X].(func(*base.Module, i) i)(m, l3)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 116, 4)))
	if Y != 0 {
		goto m
	}
	q = 0
n:
	l = q + 4
	b = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aa = *I(p.Add(a, u(l3)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 672, 4)))
	y = m.T0[ab].(func(*base.Module, i) i)(m, l3)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 80, 4)))
	af = m.T0[ae].(func(*base.Module, i, i, i) i)(m, b, l4, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto d
	}
	if c == l5 {
		goto d
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 88, 4)))
	if ah != ai {
		goto d
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 84, 4)))
	al = m.T0[ak].(func(*base.Module, i) i)(m, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		goto g
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 84, 4)))
	ap = m.T0[ao].(func(*base.Module, i) i)(m, l5)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		goto g
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 44, 4)))
	if ar != as {
		goto d
	}
g:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 200, 4)))
	n = m.T0[au].(func(*base.Module, i) i)(m, l5)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	z = 1
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 72, 4)))
	if ax == 3 {
		g = z
		goto c
	}
	if n == 0 {
		goto b
	}
	br = *J(p.Add(a, v(u(b))+44))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 44, 8))) = br
	ay = *I(p.Add(a, v(u(b))+52))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 52, 4))) = ay
	az = *I(p.Add(a, v(u(l0))+v(k[29])))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 16, 4)))
	if aA == 3 {
		goto o
	}
	Fn24138(m, l0, l, n)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = n
	aC = *I(p.Add(a, u(l3)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 224, 4)))
	m.T0[aD].(func(*base.Module, i))(m, l3)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if l2 == l3 {
		goto e
	}
	if u(y+-3) < 4294967294 {
		goto e
	}
	aF = *I(p.Add(a, u(c)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 188, 4)))
	bs = m.T0[aG].(func(*base.Module, i) j)(m, c)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if bs == 0 {
		goto e
	}
	*I(p.Add(a, v(u(l3))+84)) = 2
	d = Fn25754(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 0
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = d
	*I(p.Add(a, u(d))) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l3
	*I(p.Add(a, v(u(d))+8)) = l2
	B = 4
	*I(p.Add(a, v(u(d))+4)) = l1 + B
	*I(p.Add(a, v(u(l1))+4)) = d + B
e:
	aJ = *I(p.Add(a, u(l3)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 732, 4)))
	aL = m.T0[aK].(func(*base.Module, i) i)(m, l3)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		goto b
	}
	g = z
	goto c
a:
	return 0
k:
	x = l3
	goto l
b:
	g = 0
	goto c
m:
	q = h
	goto n
d:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 80, 4)))
	aP = m.T0[aO].(func(*base.Module, i, i, i) i)(m, c, l4, 0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		goto b
	}
	if b == l5 {
		goto b
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 88, 4)))
	if aR != aS {
		goto b
	}
	aT = *I(p.Add(a, u(b)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 84, 4)))
	aV = m.T0[aU].(func(*base.Module, i) i)(m, b)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV != 0 {
		goto h
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 84, 4)))
	aZ = m.T0[aY].(func(*base.Module, i) i)(m, l5)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ != 0 {
		goto h
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 44, 4)))
	if a1 != a2 {
		goto b
	}
h:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 200, 4)))
	e = m.T0[a4].(func(*base.Module, i) i)(m, l5)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	C = 1
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 72, 4)))
	if a7 == 3 {
		g = C
		goto c
	}
	if e == 0 {
		goto b
	}
	bt = *J(p.Add(a, v(u(c))+44))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 8))) = bt
	a8 = *I(p.Add(a, v(u(c))+52))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 52, 4))) = a8
	a9 = *I(p.Add(a, v(u(l0))+v(k[29])))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 16, 4)))
	if ba == 3 {
		goto p
	}
	Fn24138(m, l0, h, e)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
p:
	*I(p.Add(a, u(h))) = e
	bc = *I(p.Add(a, u(l3)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 224, 4)))
	m.T0[bd].(func(*base.Module, i))(m, l3)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if l2 == l3 {
		goto f
	}
	if u(y+-3) < 4294967294 {
		goto f
	}
	bf = *I(p.Add(a, u(b)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 188, 4)))
	bu = m.T0[bg].(func(*base.Module, i) j)(m, b)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bu == 0 {
		goto f
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, u(h))) = bi
	bj = *I(p.Add(a, v(u(l0))+v(k[29])))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 16, 4)))
	if bk == 3 {
		goto q
	}
	Fn24138(m, l0, l, e)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
q:
	*I(p.Add(a, v(u(l3))+84)) = 2
	*I(p.Add(a, u(l))) = e
	f = Fn25754(m)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 0
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = f
	*I(p.Add(a, u(f))) = D
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = l3
	*I(p.Add(a, v(u(f))+8)) = l2
	E = 4
	*I(p.Add(a, v(u(f))+4)) = l1 + E
	*I(p.Add(a, v(u(l1))+4)) = f + E
f:
	bn = *I(p.Add(a, u(l3)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 732, 4)))
	bp = m.T0[bo].(func(*base.Module, i) i)(m, l3)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp != 0 {
		g = C
		goto c
	}
	goto b
	goto b
}
func Fn25779(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ao, ap, aq, ar, as j
	var k, at, au, d, Z, aa, l, av, aw, ax, e, g, ay, t, ab, az i
	var aA, U, w, aB, c, x, aC, ac, y, z, ad, aD, A, ae, B, h i
	var C, D, aE, o, E, aF, V, G, aG, aH, aI, W, H, af, b, q i
	var aJ, K, X, ag, L, r, N, s, aK, Y, ah, ai, aj, n, O, aL i
	var P, aM, ak, Q, aN, aO, al, R, aP, S, T, aQ i
	var am, an, aR f
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	k = Fn25781(m, l0, ao)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+4)) = k
	am = *F(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	au = *I(p.Add(a, v(u(l0))+20))
	an = base.F32_convert_i32_u(au + 1)
	d = *I(p.Add(a, v(u(l0))+4))
	if d == 0 {
		goto q
	}
	if base.F32_lt(base.F32_mul(am, base.F32_convert_i32_u(d)), an) == 0 {
		b = d
		goto b
	}
q:
	Z = d<<1 | (base.B2i32(u(d) < 3) | base.B2i32(d&(d+-1) != 0))
	aa = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(an, am)))
	if u(aa) < u(Z) {
		goto r
	}
	l = aa
s:
	if l == 1 {
		e = d
		g = 2
		goto g
	}
	if l&(l+-1) != 0 {
		goto t
	}
	e = d
	g = l
g:
	if u(e) < u(g) {
		c = g
		goto h
	}
	if u(e) <= u(g) {
		b = e
		goto b
	}
	ay = *I(p.Add(a, v(u(l0))+20))
	aR = *F(p.Add(a, v(u(l0))+24))
	t = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(ay), aR)))
	if u(e) < 3 {
		goto i
	}
	if 1 < u(base.I32_popcnt(e)) {
		goto i
	}
	if u(t) < 2 {
		goto u
	}
	ab = i(1) << (uint(32-base.I32_clz(t+-1)) % 32)
v:
	U = ab
w:
	if u(U) < u(g) {
		goto x
	}
	w = U
y:
	if u(w) < u(e) {
		goto z
	}
	aB = *I(p.Add(a, v(u(l0))+4))
	b = aB
b:
	q = base.I32_popcnt(b)
	if 1 < u(q) {
		goto A
	}
	K = (b + -1) & k
j:
	X = *I(p.Add(a, u(l0)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(X+K<<2)), 0, 4)))
	if ag != 0 {
		goto B
	}
	n = 0
c:
	O = *I(p.Add(a, v(u(l1))+4))
	if 1 < u(q) {
		goto C
	}
	P = O & (b + -1)
k:
	if n != 0 {
		goto D
	}
	aM = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, u(l1))) = aM
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(X+P<<2)), 0, 4))) = l0 + 12
	ak = *I(p.Add(a, u(l1)))
	if ak == 0 {
		goto d
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4)))
	if 1 < u(q) {
		goto E
	}
	T = Q & (b + -1)
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(X+T<<2)), 0, 4))) = l1
d:
	aQ = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = aQ + 1
	return l1
a:
	return 0
r:
	l = Z
	goto s
t:
	av = Fn7927(m, l)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *I(p.Add(a, v(u(l0))+4))
	e = ax
	g = av
	goto g
f:
	b = c
	goto b
F:
	*J(p.Add(a, u(l0))) = 0
	b = 0
	goto b
h:
	x = Fn25829(m, l0+8, c)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = c
	*I(p.Add(a, u(l0))) = x
	ac = c << 2
	if ac == 0 {
		goto G
	}
	base.MemoryFill(m, x, i(0), ac)
G:
	y = *I(p.Add(a, v(u(l0))+12))
	if y == 0 {
		goto f
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	ad = base.I32_popcnt(c)
	if 1 < u(ad) {
		goto H
	}
	A = z & (c + -1)
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(x+A<<2)), 0, 4))) = l0 + 12
	ae = *I(p.Add(a, u(y)))
	if ae == 0 {
		goto f
	}
	B = A
	h = ae
	C = y
I:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if 1 < u(ad) {
		goto J
	}
	o = D & (c + -1)
m:
	if o != B {
		goto K
	}
	W = B
	H = h
n:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if af == 0 {
		goto f
	}
	B = W
	h = af
	C = H
	goto I
i:
	az = Fn7927(m, t)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	U = az
	goto w
u:
	ab = t
	goto v
z:
	if w == 0 {
		goto F
	}
	c = w
	goto h
x:
	w = g
	goto y
H:
	if u(z) < u(c) {
		A = z
		goto l
	}
	aD = base.I32_rem_u_s(z, c)
	A = aD
	goto l
J:
	if u(D) < u(c) {
		o = D
		goto m
	}
	aE = base.I32_rem_u_s(D, c)
	o = aE
	goto m
K:
	E = x + o<<2
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if aF == 0 {
		*I(p.Add(a, u(E))) = C
		W = o
		H = h
		goto n
	}
	V = h
L:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	if G == 0 {
		goto M
	}
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 8)))
	if ap == aq {
		V = G
		goto L
	}
M:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = G
	aG = *I(p.Add(a, u(E)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	*I(p.Add(a, u(V))) = aH
	aI = *I(p.Add(a, u(E)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4))) = h
	W = B
	H = C
	goto n
A:
	if u(k) < u(b) {
		K = k
		goto j
	}
	aJ = base.I32_rem_u_s(k, b)
	K = aJ
	goto j
B:
	ar = *J(p.Add(a, v(u(l1))+8))
	L = 0
	r = ag
N:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if N == 0 {
		n = r
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	if 1 < u(q) {
		goto O
	}
	Y = s & (b + -1)
o:
	if Y != K {
		n = r
		goto c
	}
	if s != k {
		ah = 0
		goto P
	}
	as = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 8)))
	ah = base.B2i32(as == ar)
P:
	ai = 1
	aj = base.B2i32(ah != L&ai)
	if L&aj != ai {
		L = L | aj
		r = N
		goto N
	}
	n = r
	goto c
O:
	if u(s) < u(b) {
		Y = s
		goto o
	}
	aK = base.I32_rem_u_s(s, b)
	Y = aK
	goto o
C:
	if u(O) < u(b) {
		P = O
		goto k
	}
	aL = base.I32_rem_u_s(O, b)
	P = aL
	goto k
D:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, u(l1))) = aO
	*I(p.Add(a, u(n))) = l1
	al = *I(p.Add(a, u(l1)))
	if al == 0 {
		goto d
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 4, 4)))
	if 1 < u(q) {
		goto Q
	}
	S = R & (b + -1)
p:
	if S == P {
		goto d
	}
	T = S
	goto e
E:
	if u(Q) < u(b) {
		T = Q
		goto e
	}
	aN = base.I32_rem_u_s(Q, b)
	T = aN
	goto e
Q:
	if u(R) < u(b) {
		S = R
		goto p
	}
	aP = base.I32_rem_u_s(R, b)
	S = aP
	goto p
}
func Fn25807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aB, c, aC, V, aD, aE, aF, aG, aH, aI, W, aJ, x, y, E, X i
	var aK, F, G, Y, z, H, Z, aa, ab, K, aL, ac, ad, aM, L, k i
	var aN, t, r, aO, aP, aQ, aR, ae, af, ag, aS, N, ah, s, aT, aU i
	var aV, ai, aW, aX, aj, ak, aY, aZ, al, a0, a1, a2, a3, a4, am, l i
	var a5, a6, a7, a8, an, a9, ba, bb i
	var bc, bd, h, w, ao, be, bf, bg, ap, bh, bi, bj, aq, bk, bl, O d
	var bm, bn, bo, bp, bq, br, bs, bt, bu, ar, as, bv, bw, n, A, bx d
	var by, bz d
	var bA, bB, P, Q, R, S, bC, bD, e, g, f, bE, at, au, C, bF j
	var bG, av, T, bH, bI, aw, ax, bJ, o, q, ay, bK, az, aA j
	aB = m.G0
	c = aB - 48
	m.G0 = c
	bc = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 56, 8))) = bc
	bd = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 88, 8)))
	*D(p.Add(a, v(u(l5))+64)) = bd
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = 1
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 324, 4)))
	if 63 < u(V) {
		goto f
	}
	*J(p.Add(a, v(u(c))+32)) = 1
d:
	*I(p.Add(a, v(u(c))+4)) = 0
	*I(p.Add(a, u(c))) = l6
	x = 64
	y = *I(p.Add(a, u(c)))
	E = *I(p.Add(a, v(u(c))+4))
	if E != 0 {
		goto g
	}
	z = x
	H = y
h:
	Z = i(u(z) >> 5)
	if u(z) < 32 {
		goto e
	}
	aa = Z << 2
	if aa == 0 {
		goto e
	}
	base.MemoryFill(m, H, i(0), aa)
e:
	ab = z & 31
	if ab == 0 {
		goto i
	}
	K = H + Z<<2
	*I(p.Add(a, u(c))) = K
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	ac = -1
	*I(p.Add(a, u(K))) = aL & (i(u(ac)>>(uint(32-ab)%32)) ^ ac)
i:
	ad = *I(p.Add(a, v(u(l0))+40))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 332, 4)))
	if aM != 0 {
		goto j
	}
	bA = *J(p.Add(a, v(u(c))+32))
	bB = *J(p.Add(a, v(u(c))+40))
	A = d(0)
	az = bA
	aA = bB
k:
	*J(p.Add(a, v(u(l5))+32)) = az
	*J(p.Add(a, v(u(l5))+24)) = aA
	if l4 == 0 {
		goto l
	}
	Fn25815(m, l0, l5)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	a6 = *I(p.Add(a, u(l0)))
	a7 = *I(p.Add(a, v(u(l0))+4))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 300, 4)))
	an = *I(p.Add(a, v(u(l0))+40))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 332, 4)))
	Fn13952(m, a6, l5, a8, an+316, a9)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	bb = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 104, 1))) = b(bb)
	bx = *D(p.Add(a, v(u(l5))+64))
	*D(p.Add(a, v(u(l5))+64)) = base.F64_add(A, bx)
	by = *D(p.Add(a, v(u(l5))+72))
	*D(p.Add(a, v(u(l5))+72)) = base.F64_add(A, by)
	bz = *D(p.Add(a, v(u(l5))+80))
	*D(p.Add(a, v(u(l5))+80)) = base.F64_add(A, bz)
l:
	m.G0 = c + 48
	return
f:
	aD = *I(p.Add(a, u(l0)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 12, 4)))
	Fn19048(m, c+40, aE, V)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	aG = *I(p.Add(a, u(l0)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 12, 4)))
	aI = *I(p.Add(a, v(u(l0))+40))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 324, 4)))
	*J(p.Add(a, v(u(c))+32)) = 1
	if u(W) < 64 {
		goto d
	}
	Fn19048(m, c+32, aH, W)
	a = m.M
	aJ = m.ExcPending
	if aJ == 0 {
		goto d
	}
b:
	return
g:
	X = y + 4
	*I(p.Add(a, u(c))) = X
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	F = 32 - E
	if u(x) < u(F) {
		goto m
	}
	G = F
n:
	Y = -1
	*I(p.Add(a, u(y))) = aK & (i(base.Ui32(i(-1))>>(uint(F-G)%32))&(Y<<(uint(E)%32)) ^ Y)
	z = x - G
	H = X
	goto h
m:
	G = x
	goto n
j:
	P = 1
	Q = P << (uint(base.I64_extend_i32_u(l1)) % 64)
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	S = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	L = 8
	bC = *J(p.Add(a, v(u(c))+40))
	bD = *J(p.Add(a, v(u(c))+32))
	k = ad
	h = d(0)
	e = bD
	g = bC
	f = 0
o:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 320, 4)))
	t = base.I32_wrap_i64(f)
	r = aN + t*80
	if S&P == 0 {
		goto p
	}
	at = f + 1
	au = S
q:
	C = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 8)))
	if j(v(au)>>(uint(at)%64))&1 == 0 {
		goto r
	}
	if C != Q {
		goto s
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 40, 4)))
	*I(p.Add(a, u(l6))) = aO | aP
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 4, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 44, 4)))
	*I(p.Add(a, v(u(l6))+4)) = aQ | aR
	l = k
	n = h
	o = e
	q = g
a:
	ay = f + 1
	bK = j(*U(p.Add(a, base.MemoryEA(m, v(u(l)), 332, 4))))
	if v(ay) < v(bK) {
		k = l
		h = n
		e = o
		g = q
		f = ay
		goto o
	}
	A = n
	az = o
	aA = q
	goto k
p:
	bE = *J(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(S)+L+i(u(t)>>3)&536870904)), 0, 8)))
	at = f & 63
	au = bE
	goto q
r:
	if C != Q {
		goto t
	}
	if g&1 == 0 {
		goto u
	}
	av = g | j(2)<<(uint(f)%64)
v:
	T = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = T
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = T
	*J(p.Add(a, base.MemoryEA(m, v(u(c+L)), 0, 8))) = T
	w = *D(p.Add(a, v(u(l5))+56))
	ao = base.F64_mul(w, d(0.1))
	*D(p.Add(a, v(u(c))+16)) = ao
	*D(p.Add(a, u(c))) = ao
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 72, 4)))
	if ag == 0 {
		goto w
	}
	aS = *I(p.Add(a, v(u(r))+68))
	N = *I(p.Add(a, u(l0)))
	ah = ag * 12
	s = aS
x:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 1))))
	switch aT {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	default:
	}
c:
	al = ah + -12
	if al != 0 {
		ah = al
		s = s + 12
		goto x
	}
w:
	bp = *D(p.Add(a, v(u(l5))+64))
	if l4 == 0 {
		goto B
	}
	bq = *D(p.Add(a, v(u(c))+24))
	br = *D(p.Add(a, v(u(c))+16))
	ar = base.F64_add(h, bq)
	as = br
C:
	*D(p.Add(a, v(u(l5))+64)) = base.F64_add(bp, as)
	if R&P == 0 {
		goto D
	}
	aw = R
	ax = f + 1
E:
	if base.I32_wrap_i64(j(v(aw)>>(uint(ax)%64)))&1 != 0 {
		goto F
	}
	bv = *D(p.Add(a, v(u(l5))+56))
	bw = *D(p.Add(a, v(u(r))+24))
	*D(p.Add(a, v(u(l5))+56)) = base.F64_mul(bv, bw)
F:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	a1 = *I(p.Add(a, v(u(r))+40))
	*I(p.Add(a, u(l6))) = a0 | a1
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 4, 4)))
	a3 = *I(p.Add(a, v(u(r))+44))
	*I(p.Add(a, v(u(l6))+4)) = a2 | a3
	a4 = *I(p.Add(a, v(u(l0))+40))
	l = a4
	n = ar
	o = e
	q = av
	goto a
s:
	if e&1 != 0 {
		l = k
		n = h
		o = e | j(2)<<(uint(f)%64)
		q = g
		goto a
	}
	ae = base.I32_wrap_i64(e) + i(u(t)>>3)&536870904
	bF = *J(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 8)))
	*J(p.Add(a, v(u(ae))+8)) = bF | j(1)<<(uint(f)%64)
	l = k
	n = h
	o = e
	q = g
	goto a
t:
	if C < 0 {
		l = k
		n = h
		o = e
		q = g
		goto a
	}
	if C&Q == 0 {
		l = k
		n = h
		o = e
		q = g
		goto a
	}
	if e&1 == 0 {
		goto G
	}
	l = k
	n = h
	o = e | j(2)<<(uint(f)%64)
	q = g
	goto a
u:
	af = base.I32_wrap_i64(g) + i(u(t)>>3)&536870904
	bG = *J(p.Add(a, base.MemoryEA(m, v(u(af)), 8, 8)))
	*J(p.Add(a, v(u(af))+8)) = bG | j(1)<<(uint(f)%64)
	av = g
	goto v
A:
	aZ = *I(p.Add(a, u(s)))
	O = *D(p.Add(a, base.MemoryEA(m, v(u(aZ)), 64, 8)))
	bm = *D(p.Add(a, v(u(c))+16))
	*D(p.Add(a, v(u(c))+16)) = base.F64_add(O, bm)
	bn = *D(p.Add(a, u(c)))
	*D(p.Add(a, u(c))) = base.F64_add(O, bn)
	bo = *D(p.Add(a, v(u(c))+8))
	*D(p.Add(a, v(u(c))+8)) = base.F64_add(O, bo)
	goto c
z:
	aY = *I(p.Add(a, u(s)))
	bj = *D(p.Add(a, base.MemoryEA(m, v(u(aY)), 64, 8)))
	aq = base.F64_mul(w, bj)
	bk = *D(p.Add(a, u(c)))
	*D(p.Add(a, u(c))) = base.F64_add(aq, bk)
	bl = *D(p.Add(a, v(u(c))+16))
	*D(p.Add(a, v(u(c))+16)) = base.F64_add(aq, bl)
	goto c
y:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 1024, 4)))
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(aU)), 97, 1))))
	if aV != 0 {
		goto H
	}
	ai = 8988
I:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(N+ai)), 8, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	bH = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 1360, 8)))
	if base.F64_lt(base.F64_mul(w, base.F64_convert_i32_s(aX)), base.F64_convert_i64_u(bH)) != 0 {
		goto J
	}
	aj = 40
K:
	be = *D(p.Add(a, base.MemoryEA(m, v(u(aW+aj)), 0, 8)))
	bf = *D(p.Add(a, v(u(c))+24))
	ak = *I(p.Add(a, u(s)))
	bg = *D(p.Add(a, base.MemoryEA(m, v(u(ak)), 56, 8)))
	ap = *D(p.Add(a, base.MemoryEA(m, v(u(ak)), 64, 8)))
	*D(p.Add(a, v(u(c))+24)) = base.F64_add(bf, base.F64_add(base.F64_mul(bg, d(0.1)), ap))
	bh = *D(p.Add(a, u(c)))
	*D(p.Add(a, u(c))) = base.F64_add(base.F64_mul(w, ap), bh)
	bi = *D(p.Add(a, v(u(c))+16))
	*D(p.Add(a, v(u(c))+16)) = base.F64_add(bi, base.F64_mul(be, base.F64_add(w, d(0))))
	goto c
H:
	ai = 9000
	goto I
J:
	aj = 24
	goto K
B:
	bs = *D(p.Add(a, v(u(l5))+72))
	bt = *D(p.Add(a, v(u(c))+8))
	*D(p.Add(a, v(u(l5))+72)) = base.F64_add(bs, bt)
	bu = *D(p.Add(a, u(c)))
	ar = h
	as = bu
	goto C
D:
	bI = *J(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(R)+L+i(u(t)>>3)&536870904)), 0, 8)))
	aw = bI
	ax = f & 63
	goto E
G:
	am = base.I32_wrap_i64(e) + i(u(t)>>3)&536870904
	bJ = *J(p.Add(a, base.MemoryEA(m, v(u(am)), 8, 8)))
	*J(p.Add(a, v(u(am))+8)) = bJ | j(1)<<(uint(f)%64)
	l = k
	n = h
	o = e
	q = g
	goto a
}
func Fn26234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aN, f, e, aO, s, S, aP, g, n, T, aQ, k, t, aR, b, aS i
	var aT, aU, aV, aW, aX, aY, h, U, w, aZ, V, a0, a1, a2, x, a3 i
	var y, W, X, Y, Z, z, aa, ab, ac, ad, A, ae, a4, af, o, ag i
	var ah, a5, ai, a6, C, aj, ak, a7, al, am, D, a8, an, ao, ap, a9 i
	var ba, aq, bb, E, ar, as, bc, at, au, F, bd, av, be, bf, aw, bg i
	var G, ax, ay, bh, az, d, c, K, L, N, aA, bi, aB, aC, aD, bj i
	var O, aE, aF, bk, aG, bl, P, aH, bm, bn, q, aI, l, Q, aJ, R i
	var aK, aL, aM i
	var bo, r, bp, bq, br j
	aN = m.G0
	f = aN - 16
	m.G0 = f
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1800, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 264, 4)))
	s = *I(p.Add(a, v(u(e))+248))
	if s != 0 {
		goto i
	}
	S = 1
j:
	aP = *I(p.Add(a, v(u(e))+260))
	g = S * aP
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4))) = g + -1
	n = 0
	*I(p.Add(a, u(l4))) = n
	*I(p.Add(a, v(u(f))+8)) = g
	if 63 < u(l2) {
		d = n
		c = n
		goto a
	}
	if l3 == 0 {
		d = n
		c = n
		goto a
	}
	T = 0
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	if aQ != 0 {
		d = T
		c = T
		goto a
	}
	k = 0
	bo = *J(p.Add(a, v(u(e))+232))
	r = j(1) << (uint(base.I64_extend_i32_u(l2)) % 64)
	if base.B2i32(bo&r == 0) == k {
		goto k
	}
	d = k
	c = 0
a:
	K = *I(p.Add(a, v(u(f))+12))
	L = *I(p.Add(a, v(u(f))+8))
	if L != g {
		goto l
	}
	if K == g {
		goto m
	}
l:
	N = *I(p.Add(a, v(u(e))+264))
	if L == g {
		goto n
	}
	aA = N * L
	aB = aA
	aC = N + aA + -1
o:
	*I(p.Add(a, v(u(l4))+4)) = aC
	*I(p.Add(a, u(l4))) = aB
m:
	if d == 0 {
		goto d
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if aD == 0 {
		goto d
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	O = bj
	aE = aD
p:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 100, 4)))
	*I(p.Add(a, v(u(aF))+100)) = bk & -262145
	aG = aE + -1
	if aG != 0 {
		O = O + 24
		aE = aG
		goto p
	}
d:
	bl = *I(p.Add(a, v(u(l0))+1800))
	P = bl + 132
	aH = *I(p.Add(a, u(l4)))
	if aH == 0 {
		goto q
	}
	bm = Fn52165(m, P, aH+-1)
	a = m.M
	q = bm
r:
	*I(p.Add(a, u(l4))) = q
	aI = *I(p.Add(a, v(u(l4))+4))
	if u(aI) < u(q) {
		aM = aI
		goto s
	}
	Q = q
	R = -1
	l = Q
	aJ = R
t:
	if aJ != -1 {
		goto u
	}
	*I(p.Add(a, u(l4))) = l
u:
	aK = Fn52165(m, P, l)
	a = m.M
	aL = *I(p.Add(a, v(u(l4))+4))
	if u(aK) <= u(aL) {
		Q = aK
		R = l
		l = Q
		aJ = R
		goto t
	}
	if l != -1 {
		goto v
	}
	aM = aL
s:
	*I(p.Add(a, u(l4))) = aM + 1
b:
	m.G0 = f + 16
	return
i:
	S = aO
	goto j
e:
	*I(p.Add(a, u(l4))) = g
	goto b
k:
	t = *I(p.Add(a, v(u(l3))+4))
	aR = *I(p.Add(a, v(u(l0))+160))
	b = aR + l2*112
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if t != aS {
		goto w
	}
	bp = *J(p.Add(a, v(u(e))+208))
	if bp&r == 0 {
		goto x
	}
	Fn26231(m, l0, l1, b, l3, l4)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto c
	}
	goto d
w:
	if t < 1 {
		d = k
		c = b
		goto a
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	h = aY
	U = t
	w = 0
y:
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+21)), 0, 1))))
	V = U - base.B2i32(aZ != 0)
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+20)), 0, 1))))
	if a0 != 19 {
		x = V
		goto z
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 152, 4)))
	x = V - base.B2i32(a2 != 0)
z:
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+18)), 0, 1))))
	if a3&40 != 0 {
		goto A
	}
	y = x
B:
	W = i(*H(p.Add(a, base.MemoryEA(m, v(u(h+12)), 0, 2))))
	if u(y) < u(W) {
		aa = w
		goto C
	}
	X = y - W
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 100, 4)))
	if Z&524288 == 0 {
		z = w
		goto D
	}
	*I(p.Add(a, v(u(Y))+100)) = Z | 262144
	z = 1
D:
	if 0 < X {
		h = h + 24
		U = X
		w = z
		goto y
	}
	aa = z
C:
	ab = 0
	if aa&1 == ab {
		d = ab
		c = b
		goto a
	}
	ac = *I(p.Add(a, v(u(e))+84))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if ad == 0 {
		goto f
	}
	A = ac + 4
	ae = ad
E:
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 102, 1))))
	if a4&4 == 0 {
		goto F
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if af == 0 {
		goto f
	}
	A = A + 4
	ae = af
	goto E
x:
	if s == 0 {
		d = k
		c = b
		goto a
	}
	bq = *J(p.Add(a, v(u(e))+224))
	if bq&r == 0 {
		goto G
	}
	aU = Fn26235(m, l0, l1, b, l3, f+12)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto c
	}
	if aU == 0 {
		d = k
		c = b
		goto a
	}
	goto e
c:
	return
G:
	br = *J(p.Add(a, v(u(e))+216))
	if br&r == 0 {
		d = k
		c = b
		goto a
	}
	aW = Fn26236(m, l0, l1, b, l3, f+8)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto c
	}
	if aW != 0 {
		goto e
	}
	d = k
	c = b
	goto a
A:
	y = x + -2
	goto B
g:
	be = Fn26236(m, l0, l1, b, l3, f+8)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto c
	}
	if be == 0 {
		d = o
		c = b
		goto a
	}
	*I(p.Add(a, u(l4))) = g
	aw = *I(p.Add(a, v(u(b))+12))
	if aw == 0 {
		goto b
	}
	bg = *I(p.Add(a, v(u(b))+52))
	G = bg
	ax = aw
H:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 100, 4)))
	*I(p.Add(a, v(u(ay))+100)) = bh & -262145
	az = ax + -1
	if az != 0 {
		G = G + 24
		ax = az
		goto H
	}
	goto b
I:
	au = ap
	F = ao + 4
J:
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(au)), 102, 1))))
	if bd&4 == 0 {
		d = o
		c = b
		goto a
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if av != 0 {
		au = av
		F = F + 4
		goto J
	}
	goto g
h:
	a9 = Fn26235(m, l0, l1, b, l3, f+12)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto c
	}
	if a9 == 0 {
		d = o
		c = b
		goto a
	}
	*I(p.Add(a, u(l4))) = g
	aq = *I(p.Add(a, v(u(b))+12))
	if aq == 0 {
		goto b
	}
	bb = *I(p.Add(a, v(u(b))+52))
	E = bb
	ar = aq
K:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 100, 4)))
	*I(p.Add(a, v(u(as))+100)) = bc & -262145
	at = ar + -1
	if at != 0 {
		E = E + 24
		ar = at
		goto K
	}
	goto b
L:
	am = ah
	D = ag + 4
M:
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 102, 1))))
	if a8&4 == 0 {
		goto N
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if an == 0 {
		goto h
	}
	am = an
	D = D + 4
	goto M
f:
	Fn26231(m, l0, l1, b, l3, l4)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto c
	}
	ai = *I(p.Add(a, v(u(b))+12))
	if ai == 0 {
		goto d
	}
	a6 = *I(p.Add(a, v(u(b))+52))
	C = a6
	aj = ai
O:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 100, 4)))
	*I(p.Add(a, v(u(ak))+100)) = a7 & -262145
	al = aj + -1
	if al != 0 {
		C = C + 24
		aj = al
		goto O
	}
	goto d
F:
	o = 1
	if s == 0 {
		d = o
		c = b
		goto a
	}
	ag = *I(p.Add(a, v(u(e))+72))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	if ah == 0 {
		goto h
	}
	goto L
N:
	ao = *I(p.Add(a, v(u(e))+68))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	if ap == 0 {
		goto g
	}
	goto I
n:
	bi = *I(p.Add(a, v(u(e))+260))
	aB = K
	aC = (bi+-1)*N + K
	goto o
q:
	bn = Fn52164(m, P)
	a = m.M
	q = bn
	goto r
v:
	*I(p.Add(a, v(u(l4))+4)) = l
	goto b
}
func Fn26510(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, au, e, av, aw, ax, r, O, P, ay, az, Q, aA, aB, aC, aD i
	var aE, aF, aG, aH, n, s, o, R, t, S, aI, aJ, aK, T, aL, aM i
	var aN, aO, w, q, V, x, aP, aQ, aR, W, y, z, f, A, X, C i
	var Y, aS, Z, aT, c, aa, D, aU, ab, aV, ac, ad, aW, ae, af, ag i
	var E, g, F, ah, G, ai, aX, aj, aY, d, ak, K, aZ, al, a0, am i
	var an, a1, L, l i
	var a2, ao, a3, ap, aq, a4, a5, ar, a6, as, at, a7 j
	N = 0
	au = m.G0
	e = au - 32
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4))) = 9976000
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4))) = N
	*I(p.Add(a, v(u(e))+12)) = 9976296
	*J(p.Add(a, v(u(e))+16)) = 0
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 1042, 1))))
	if aw == N {
		goto f
	}
	r = e + 24
g:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6944, 4)))
	if O == 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = O
h:
	*I(p.Add(a, v(u(l0))+v(k[30]))) = r
i:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 156, 4)))
	Q = m.T0[az].(func(*base.Module, i) i)(m, P)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto c
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 72, 4)))
	aD = *I(p.Add(a, v(u(l0))+1024))
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(aD)), 1042, 1))))
	if aE != 0 {
		goto j
	}
	aF = i(*B(p.Add(a, v(u(l0))+1434)))
	if aF&96 == 0 {
		goto k
	}
j:
	aG = *I(p.Add(a, v(u(l0))+v(k[30])))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 4, 4)))
	*I(p.Add(a, v(u(l0))+v(k[30]))) = aH
k:
	n = 1
	if aC == 3 {
		l = n
		goto a
	}
	if Q == 0 {
		goto l
	}
	if l2 == 0 {
		goto m
	}
	*I(p.Add(a, u(l1))) = 0
b:
	L = 0
	if l3 == L {
		l = L
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(Q)
	l = L
a:
	m.G0 = e + 32
	return l
f:
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1434, 1))))
	if ax&96 == 0 {
		goto i
	}
	r = e + 12
	goto g
c:
	return 0
d:
	ai = Fn9693(m, 168, ah, 9685386)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto c
	}
	if ai != 0 {
		goto n
	}
	aj = 0
	*I(p.Add(a, u(l1))) = aj
	if g == aj {
		l = n
		goto a
	}
	a5 = *J(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 8))) = a5
	aY = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4))) = aY
	*I(p.Add(a, v(u(l0))+8)) = G
	*I(p.Add(a, v(u(l0))+20)) = F
	*I(p.Add(a, v(u(l0))+12)) = E
	l = n
	goto a
e:
	ag = 0
	E = ag
	g = ae
	F = af
	ah = s
	G = ag
	goto d
l:
	T = *I(p.Add(a, u(l1)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 116, 4)))
	aN = m.T0[aM].(func(*base.Module, i) i)(m, T)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto c
	}
	if aN == 6 {
		goto b
	}
	w = *I(p.Add(a, v(u(l0))+12))
	q = *I(p.Add(a, v(u(l0))+v(k[29])))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	if V == 3 {
		W = 0
		goto o
	}
	x = *I(p.Add(a, v(u(q))+8))
	if w != x {
		goto p
	}
	W = 0
o:
	y = 0
	z = y
	f = y
	A = W
	X = w
	C = y
q:
	Y = Fn9693(m, 168, X, 9685386)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto c
	}
	if Y != 0 {
		goto r
	}
	Z = 0
	*I(p.Add(a, u(l1))) = Z
	if f == Z {
		l = n
		goto a
	}
	a2 = *J(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 8))) = a2
	aT = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4))) = aT
	*I(p.Add(a, v(u(l0))+8)) = A
	*I(p.Add(a, v(u(l0))+20)) = C
	*I(p.Add(a, v(u(l0))+12)) = z
	l = n
	goto a
m:
	s = *I(p.Add(a, v(u(l0))+12))
	o = *I(p.Add(a, v(u(l0))+v(k[29])))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	if R == 3 {
		ae = 0
		af = 0
		goto e
	}
	t = *I(p.Add(a, v(u(o))+8))
	if s == t {
		S = 0
		ae = S
		af = S
		goto e
	}
	*I(p.Add(a, v(u(l0))+12)) = t
	aI = *I(p.Add(a, v(u(l0))+8))
	aJ = *I(p.Add(a, v(u(o))+4))
	*I(p.Add(a, v(u(l0))+8)) = aJ
	aK = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = R
	E = s
	g = o
	F = aK
	ah = t
	G = aI
	goto d
p:
	*I(p.Add(a, v(u(l0))+12)) = x
	aP = *I(p.Add(a, v(u(l0))+8))
	aQ = *I(p.Add(a, v(u(q))+4))
	*I(p.Add(a, v(u(l0))+8)) = aQ
	aR = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = V
	z = w
	f = q
	A = aP
	X = x
	C = aR
	goto q
r:
	ao = 0
	c = Fn12990(m, Y)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = ao
	aa = 1
	*I(p.Add(a, v(u(c))+136)) = aa
	*B(p.Add(a, v(u(c))+132)) = b(aa)
	D = 0
	*I(p.Add(a, v(u(c))+128)) = D
	*I(p.Add(a, v(u(c))+112)) = D
	aU = 8
	*B(p.Add(a, v(u(c))+98)) = b(aU)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(D)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = ao
	a3 = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	ap = a3 * 21
	if base.I32_wrap_i64(j(v(ap)>>32)) != 0 {
		goto s
	}
	ab = base.I32_wrap_i64(ap)
t:
	*I(p.Add(a, v(u(c))+80)) = ab
	aq = 0
	*J(p.Add(a, v(u(c))+144)) = aq
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = aq
	aV = 8
	*B(p.Add(a, v(u(c))+98)) = b(aV)
	ac = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(ac)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	ad = 1
	*I(p.Add(a, v(u(c))+80)) = ad
	*H(p.Add(a, v(u(c))+103)) = h(ad)
	*I(p.Add(a, u(c))) = 9756752
	*I(p.Add(a, u(l1))) = c
	if f == ac {
		goto b
	}
	a4 = *J(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 8))) = a4
	aW = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4))) = aW
	*I(p.Add(a, v(u(l0))+8)) = A
	*I(p.Add(a, v(u(l0))+20)) = C
	*I(p.Add(a, v(u(l0))+12)) = z
	goto b
s:
	ab = -1
	goto t
n:
	ar = 0
	d = Fn12990(m, ai)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 8))) = ar
	ak = 1
	*I(p.Add(a, v(u(d))+136)) = ak
	*B(p.Add(a, v(u(d))+132)) = b(ak)
	K = 0
	*I(p.Add(a, v(u(d))+128)) = K
	*I(p.Add(a, v(u(d))+112)) = K
	aZ = 8
	*B(p.Add(a, v(u(d))+98)) = b(aZ)
	*I(p.Add(a, u(d))) = 9918340
	*B(p.Add(a, v(u(d))+104)) = b(K)
	*J(p.Add(a, v(u(d))+48)) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	*I(p.Add(a, v(u(d))+116)) = d + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(d+152)), 0, 8))) = ar
	a6 = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	as = a6 * 21
	if base.I32_wrap_i64(j(v(as)>>32)) != 0 {
		goto u
	}
	al = base.I32_wrap_i64(as)
v:
	*I(p.Add(a, v(u(d))+80)) = al
	at = 0
	*J(p.Add(a, v(u(d))+144)) = at
	*J(p.Add(a, base.MemoryEA(m, v(u(d+152)), 0, 8))) = at
	a0 = 8
	*B(p.Add(a, v(u(d))+98)) = b(a0)
	am = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 1))) = b(am)
	*J(p.Add(a, v(u(d))+48)) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	an = 1
	*I(p.Add(a, v(u(d))+80)) = an
	*H(p.Add(a, v(u(d))+103)) = h(an)
	*I(p.Add(a, u(d))) = 9755912
	*I(p.Add(a, u(l1))) = d
	if g == am {
		goto b
	}
	a7 = *J(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 8))) = a7
	a1 = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4))) = a1
	*I(p.Add(a, v(u(l0))+8)) = G
	*I(p.Add(a, v(u(l0))+20)) = F
	*I(p.Add(a, v(u(l0))+12)) = E
	goto b
u:
	al = -1
	goto v
}
func Fn27145(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var bW, c, G, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, aR, aS, aT i
	var ah, aU, b7, b8, b9, ai, ca, aV, aW, w, cb, aX, cc, aj, K, aY i
	var cd, ce, aZ, cf, cg, ak, ch, ci, cj, a0, ck, cl, cm, cn, L, co i
	var cp, al, cq, cr, cs, f, am, a1, an, a2, ao, a3, ap, a4, aq, a5 i
	var a6, ar, a7, as, a8, x, l, n, N, ct, T, at, V, au, a9, ba i
	var bb, bc, av, aw, W, X, bd, be, bf, ax, ay, Y, bg, bh, bi, bj i
	var az, y, o, O, cu, cv, aA, cw, cx, cy, g, aB, bk, aC, bl, aD i
	var bm, aE, bn, aF, bo, bp, aG, bq, aH, br, z, q, r, P, cz, Z i
	var aI, aa, aJ, bs, bt, bu, bv, aK, aL, ab, ac, bw, bx, by, aM, aN i
	var ad, bz, bA, bB, bC, aO, A, s, cA, bD, cB, cC, cD, cE, bE, cF i
	var cG, cH, cI, cJ, d, cK, C, cL, D, bF, bG, cM, ae, Q, bH, bI i
	var bJ, cN, cO, cP, cQ, bK, aP, cR, cS, e, cT, E, cU, F, bL, bM i
	var cV, af, R, bN, bO, bP, cW, cX, cY, cZ, bQ, aQ, c0, c1, bR, ag i
	var c2, bS, bT, bU, c3, c4, c5, c6, c7, c8, bV, c9, da, db, dc, dd i
	var de, df, dg, dh, t i
	var di j
	_, _, _ = cD, cH, c2
	bW = m.G0
	c = bW - 432
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	G = 1
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	bZ = Fn27085(m, l0, bX, bY, l4, 10, l6, c+8, l7)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ != 0 {
		t = G
		goto b
	}
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 24, 4)))
	b2 = *I(p.Add(a, v(u(l3))+12))
	if b1 != b2 {
		goto o
	}
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	b4 = *I(p.Add(a, v(u(l3))+16))
	if b3 == b4 {
		goto p
	}
o:
	b5 = Fn26996(m, l0, l2, l5, 10, c+8, l7)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 == 0 {
		goto g
	}
	t = G
b:
	m.G0 = c + 432
	return t
a:
	return 0
g:
	if l6 == l5 {
		goto q
	}
	c3 = *I(p.Add(a, v(u(l1))+12))
	c4 = *I(p.Add(a, v(u(l1))+16))
	c5 = Fn27078(m, l0, c3, c4, l6, 10, c+8)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	if c5 == 0 {
		goto h
	}
	t = G
	goto b
p:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	if aR == 0 {
		goto g
	}
	aS = c + 12
	aT = *I(p.Add(a, v(u(l4))+4))
	ah = aT
r:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 4, 4)))
	if b7 != 2 {
		goto i
	}
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 316, 4)))
	ai = m.T0[b9].(func(*base.Module, i) i)(m, l2)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 4, 4)))
	if aV == aW {
		goto i
	}
	w = aV
s:
	cb = 0
	aX = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	cc = *I(p.Add(a, u(aU)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	K = aj + 32
	if aj != 0 {
		goto t
	}
	aY = cb
u:
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 32, 4)))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(cd+-48)), 0, 4)))
	aZ = aY + ce
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 4)))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(cf)), 20, 4)))
	ak = m.T0[cg].(func(*base.Module, i) i)(m, aZ)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	cj = i(*S(p.Add(a, base.MemoryEA(m, v(u(ak)), 11, 1))))
	if cj < 0 {
		goto v
	}
	a0 = ak
w:
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 112, 4)))
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(ck)), 32, 4)))
	cm = m.T0[cl].(func(*base.Module, i, i, i) i)(m, aX, cc, a0)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm != 0 {
		goto x
	}
	L = c + 224
	co = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 84, 4)))
	al = m.T0[cp].(func(*base.Module, i) i)(m, K)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	cs = i(*S(p.Add(a, base.MemoryEA(m, v(u(al)), 11, 1))))
	if cs < 0 {
		goto y
	}
	f = al
z:
	am = 192
	if (f^L)&3 == 0 {
		goto A
	}
	aw = f
	W = am
	X = L
l:
	if W == 0 {
		az = X
		goto j
	}
	bd = aw
	be = W
	bf = X
B:
	ax = bd
	ay = be
	Y = bf
C:
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))) = b(bg)
	if bg != 0 {
		goto D
	}
	y = Y
	o = ay
c:
	if o == 0 {
		goto E
	}
	base.MemoryFill(m, y, i(0), o)
E:
	O = c + 16
	cu = *I(p.Add(a, u(K)))
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(cu)), 92, 4)))
	aA = m.T0[cv].(func(*base.Module, i) i)(m, K)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	cy = i(*S(p.Add(a, base.MemoryEA(m, v(u(aA)), 11, 1))))
	if cy < 0 {
		goto F
	}
	g = aA
G:
	aB = 192
	if (g^O)&3 == 0 {
		goto H
	}
	aL = g
	ab = aB
	ac = O
m:
	if ab == 0 {
		aO = ac
		goto k
	}
	bw = aL
	bx = ab
	by = ac
I:
	aM = bw
	aN = bx
	ad = by
J:
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))) = b(bz)
	if bz != 0 {
		goto K
	}
	A = ad
	s = aN
d:
	if s == 0 {
		goto L
	}
	base.MemoryFill(m, A, i(0), s)
L:
	cA = *I(p.Add(a, k[31]))
	if cA != 2 {
		goto M
	}
	bD = *I(p.Add(a, k[32]))
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 108, 4)))
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(cB)), 48, 4)))
	cD = m.T0[cC].(func(*base.Module, i, i) i)(m, bD, c+224)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	bE = *I(p.Add(a, k[32]))
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 108, 4)))
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(cF)), 48, 4)))
	cH = m.T0[cG].(func(*base.Module, i, i) i)(m, bE, c+16)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
M:
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = Fn16235(m, 424, cJ, 9685386)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if d == 0 {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 416, 8))) = 0
	base.MemoryFill(m, d, i(0), i(413))
	C = d + 20
	cL = 4
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 6, 1))) = b(cL)
	D = 0
N:
	bF = C + D
	if D == 192 {
		goto O
	}
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+224+D)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(bF+7)), 0, 1))) = b(bG)
	if bG != 0 {
		D = D + 1
		goto N
	}
P:
	*H(p.Add(a, v(u(C))+2)) = h(D)
	ae = 0
	Q = D + 8
Q:
	bH = C + Q
	if ae == 192 {
		goto R
	}
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+16+ae)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(bH)), 0, 1))) = b(bI)
	bJ = 1
	if bI != 0 {
		ae = ae + bJ
		Q = Q + bJ
		goto Q
	}
S:
	cO = Q + -5
	*H(p.Add(a, u(C))) = h(cO)
	cP = i(*H(p.Add(a, v(u(C))+2)))
	cQ = Q - cP + -8
	*H(p.Add(a, v(u(C))+4)) = h(cQ)
	*I(p.Add(a, v(u(d))+420)) = 13293
	*I(p.Add(a, v(u(d))+416)) = 515174
	bK = 0
	*I(p.Add(a, v(u(d))+16)) = bK
	*J(p.Add(a, u(d))) = 10
	aP = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, v(u(d))+8)) = aP
	if aP == bK {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aP)), 12, 4))) = d + 8
T:
	*I(p.Add(a, v(u(d))+12)) = aS
	*I(p.Add(a, v(u(c))+12)) = d
	cR = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+8)) = cR + 1
	cS = *I(p.Add(a, v(u(l0))+12))
	e = Fn16235(m, 424, cS, 9685386)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	if e == 0 {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 416, 8))) = 0
	base.MemoryFill(m, e, i(0), i(413))
	E = e + 20
	cU = 3
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 6, 1))) = b(cU)
	F = 0
U:
	bL = E + F
	if F == 192 {
		goto V
	}
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+224+F)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(bL+7)), 0, 1))) = b(bM)
	if bM != 0 {
		F = F + 1
		goto U
	}
W:
	*H(p.Add(a, v(u(E))+2)) = h(F)
	af = 0
	R = F + 8
X:
	bN = E + R
	if af == 192 {
		goto Y
	}
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(af+i(k[33]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(bN)), 0, 1))) = b(bO)
	bP = 1
	if bO != 0 {
		af = af + bP
		R = R + bP
		goto X
	}
Z:
	cX = R + -5
	*H(p.Add(a, u(E))) = h(cX)
	cY = i(*H(p.Add(a, v(u(E))+2)))
	cZ = R - cY + -8
	*H(p.Add(a, v(u(E))+4)) = h(cZ)
	*I(p.Add(a, v(u(e))+420)) = 13301
	*I(p.Add(a, v(u(e))+416)) = 515174
	bQ = 0
	*I(p.Add(a, v(u(e))+16)) = bQ
	*J(p.Add(a, u(e))) = 0
	aQ = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, v(u(e))+8)) = aQ
	if aQ == bQ {
		goto aa
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 12, 4))) = e + 8
aa:
	*I(p.Add(a, v(u(e))+12)) = aS
	*I(p.Add(a, v(u(c))+12)) = e
	c0 = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+8)) = c0 + 1
	Fn26999(m, l7, c+224, c+16, l5, 0)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
i:
	bU = ah + 4
	if bU != aT+aR<<2 {
		ah = bU
		goto r
	}
	goto g
n:
	t = 1
	goto b
x:
	bR = w + 4
	ag = *I(p.Add(a, v(u(ai))+4))
	c2 = base.B2i32(w == ag)
	if w == ag {
		goto ab
	}
	bS = bR
ac:
	if w == ag {
		goto ad
	}
	bT = bR
ae:
	if bT != aW {
		w = bS
		goto s
	}
	goto i
t:
	aY = K
	goto u
v:
	a0 = ci
	goto w
y:
	f = cr
	goto z
j:
	y = az
	o = 0
	goto c
A:
	if f&3 != 0 {
		goto af
	}
	x = f
	l = am
	n = L
	N = 1
e:
	if N == 0 {
		az = n
		goto j
	}
	ct = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if ct != 0 {
		goto ag
	}
	y = n
	o = l
	goto c
af:
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))) = b(a1)
	if a1 == 0 {
		y = L
		o = am
		goto c
	}
	an = c + 225
	a2 = 191
	ao = f + 1
	if ao&3 == 0 {
		goto ah
	}
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 1))) = b(a3)
	if a3 == 0 {
		y = an
		o = a2
		goto c
	}
	ap = c + 226
	a4 = 190
	aq = f + 2
	if aq&3 == 0 {
		goto ai
	}
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 1))) = b(a5)
	if a5 == 0 {
		y = ap
		o = a4
		goto c
	}
	a6 = 3
	ar = c + 227
	a7 = 189
	as = f + a6
	if as&a6 == 0 {
		goto aj
	}
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))) = b(a8)
	if a8 == 0 {
		y = ar
		o = a7
		goto c
	}
	x = f + 4
	l = 188
	n = c + 228
	N = 1
	goto e
ah:
	x = ao
	l = a2
	n = an
	N = 1
	goto e
ai:
	x = aq
	l = a4
	n = ap
	N = 1
	goto e
aj:
	x = as
	l = a7
	n = ar
	N = 1
	goto e
ag:
	if u(l) < 4 {
		aw = x
		W = l
		X = n
		goto l
	}
	T = x
	at = l
	V = n
ak:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	a9 = -2139062144
	if (16843008-au|au)&a9 != a9 {
		bd = T
		be = at
		bf = V
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4))) = au
	ba = 4
	bb = V + ba
	bc = T + ba
	av = at + -4
	if 3 < u(av) {
		T = bc
		at = av
		V = bb
		goto ak
	}
	aw = bc
	W = av
	X = bb
	goto l
al:
	az = bi
	goto j
D:
	bh = 1
	bi = Y + bh
	bj = ay + -1
	if bj != 0 {
		ax = ax + bh
		ay = bj
		Y = bi
		goto C
	}
	goto al
F:
	g = cx
	goto G
k:
	A = aO
	s = 0
	goto d
H:
	if g&3 != 0 {
		goto am
	}
	z = g
	q = aB
	r = O
	P = 1
f:
	if P == 0 {
		aO = r
		goto k
	}
	cz = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if cz != 0 {
		goto an
	}
	A = r
	s = q
	goto d
am:
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))) = b(bk)
	if bk == 0 {
		A = O
		s = aB
		goto d
	}
	aC = c + 17
	bl = 191
	aD = g + 1
	if aD&3 == 0 {
		goto ao
	}
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 1))) = b(bm)
	if bm == 0 {
		A = aC
		s = bl
		goto d
	}
	aE = c + 18
	bn = 190
	aF = g + 2
	if aF&3 == 0 {
		goto ap
	}
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 1))) = b(bo)
	if bo == 0 {
		A = aE
		s = bn
		goto d
	}
	bp = 3
	aG = c + 19
	bq = 189
	aH = g + bp
	if aH&bp == 0 {
		goto aq
	}
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 1))) = b(br)
	if br == 0 {
		A = aG
		s = bq
		goto d
	}
	z = g + 4
	q = 188
	r = c + 20
	P = 1
	goto f
ao:
	z = aD
	q = bl
	r = aC
	P = 1
	goto f
ap:
	z = aF
	q = bn
	r = aE
	P = 1
	goto f
aq:
	z = aH
	q = bq
	r = aG
	P = 1
	goto f
an:
	if u(q) < 4 {
		aL = z
		ab = q
		ac = r
		goto m
	}
	Z = z
	aI = q
	aa = r
ar:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	bs = -2139062144
	if (16843008-aJ|aJ)&bs != bs {
		bw = Z
		bx = aI
		by = aa
		goto I
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = aJ
	bt = 4
	bu = aa + bt
	bv = Z + bt
	aK = aI + -4
	if 3 < u(aK) {
		Z = bv
		aI = aK
		aa = bu
		goto ar
	}
	aL = bv
	ab = aK
	ac = bu
	goto m
as:
	aO = bB
	goto k
K:
	bA = 1
	bB = ad + bA
	bC = aN + -1
	if bC != 0 {
		aM = aM + bA
		aN = bC
		ad = bB
		goto J
	}
	goto as
O:
	cM = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(bF+7)), 0, 1))) = b(cM)
	goto P
R:
	cN = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(bH)), 0, 1))) = b(cN)
	goto S
V:
	cV = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(bL+7)), 0, 1))) = b(cV)
	goto W
Y:
	cW = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(bN)), 0, 1))) = b(cW)
	goto Z
ab:
	bS = w
	goto ac
ad:
	bT = ag
	goto ae
h:
	bV = *I(p.Add(a, v(u(l3))+24))
	c9 = *I(p.Add(a, v(u(l3))+12))
	if bV != c9 {
		goto at
	}
	da = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	db = *I(p.Add(a, v(u(l3))+16))
	if da == db {
		goto au
	}
at:
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 32, 4)))
	dd = Fn27078(m, l0, bV, dc, l6, 10, c+8)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	if dd != 0 {
		t = G
		goto b
	}
au:
	df = *I(p.Add(a, v(u(c))+12))
	if df == 0 {
		goto av
	}
	di = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 1500, 4))))
	dg = Fn15020(m, l0+776, c+8, di)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if dg != 0 {
		t = G
		goto b
	}
av:
	t = 0
	goto b
q:
	c7 = Fn26997(m, l0, l2, 10, c+8)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	if c7 != 0 {
		t = G
		goto b
	}
	goto h
	goto h
}
func Fn27223(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, D, c, E, F, w, G, H, g, K, L, h, N, O, P, Q i
	var R, T, U, n, V, W, X, Y, o, Z, aa, x, ab, ac, ad, l i
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at i
	var au, y, e, av, aw, ax, ay, az, z, aA, aB, aC, aD, A, aE, aF i
	var aG, d, q, aH, aI, C, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS i
	var aT, r, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, f, a6 i
	var a7, s, a8, a9 i
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm j
	_, _, _, _ = a1, a4, a6, a8
	t = 0
	D = m.G0
	c = D - 256
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 252, 4))) = t
	*B(p.Add(a, v(u(c))+248)) = b(t)
	*I(p.Add(a, v(u(c))+244)) = l1
	E = Fn15245(m, l1, 268435456)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	w = 1
	if E != 0 {
		s = w
		goto e
	}
	ba = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, v(u(c))+232)) = ba
	bb = *J(p.Add(a, v(u(c))+232))
	*J(p.Add(a, v(u(c))+48)) = bb
	G = Fn27202(m, l1, c+48)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	if G != 0 {
		s = w
		goto e
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1028, 4)))
	*I(p.Add(a, v(u(c))+184)) = g
	base.MemoryFill(m, c+188, i(0), i(40))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 184, 4)))
	*I(p.Add(a, v(u(c))+228)) = K
	*I(p.Add(a, v(u(g))+184)) = c + 184
	L = *I(p.Add(a, v(u(l0))+16))
	h = Fn11138(m, c+64, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn27206(m, c+176, g, h)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto f
	}
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < T {
		goto g
	}
	U = *I(p.Add(a, u(h)))
	Fn9058(m, U)
	a = m.M
g:
	n = *I(p.Add(a, v(u(c))+176))
	if n != 0 {
		goto h
	}
	V = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, u(c))) = V
	Fn52178(m, 3510, 0, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
i:
	f = 1
b:
	a6 = Fn46843(m, c+184)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto d
	}
	s = f
e:
	a8 = Fn27209(m, c+244)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto d
	}
	m.G0 = c + 256
	return s
c:
	a3 = i(m.ExcTag)
	bm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a4 = Fn27209(m, c+244)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto d
	}
	{
		m.ExcTag = u(a3)
		m.ExcVals[0] = v(bm)
		m.ExcPending = 1
	}
d:
	return 0
a:
	a0 = i(m.ExcTag)
	bl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a1 = Fn46843(m, c+184)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto c
	}
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(bl)
		m.ExcPending = 1
	}
	goto c
f:
	P = i(m.ExcTag)
	bc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < Q {
		goto j
	}
	R = *I(p.Add(a, u(h)))
	Fn9058(m, R)
	a = m.M
j:
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(bc)
		m.ExcPending = 1
	}
	goto a
h:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if u(X) < 513 {
		goto k
	}
	*I(p.Add(a, v(u(c))+16)) = 935925
	Fn52178(m, 1680, 0, c+16)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto i
k:
	o = *I(p.Add(a, v(u(c))+180))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 100, 4)))
	x = m.T0[aa].(func(*base.Module, i) i)(m, o)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *I(p.Add(a, v(u(l0))+28))
	ad = *I(p.Add(a, v(u(l0))+32))
	l = Fn18321(m, c+64, ac, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 20, 4)))
	m.T0[ag].(func(*base.Module, i, i))(m, x, l)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto l
	}
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < al {
		goto m
	}
	am = *I(p.Add(a, u(l)))
	Fn9058(m, am)
	a = m.M
m:
	*I(p.Add(a, v(u(c))+172)) = 0
	an = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 84, 4)))
	ap = m.T0[ao].(func(*base.Module, i) i)(m, n)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *I(p.Add(a, v(u(l0))+24))
	as = *I(p.Add(a, v(u(l0))+16))
	at = Fn27212(m, l1, ap, ar+80, as, 935900, c+172, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	y = 1
	if at != 0 {
		f = y
		goto b
	}
	e = *I(p.Add(a, v(u(c))+172))
	*I(p.Add(a, v(u(c))+252)) = e
	av = Fn14661(m, e)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto n
	}
	ax = 0
	ay = *I(p.Add(a, base.MemoryEA(m, 0, 17821000, 4)))
	az = *I(p.Add(a, k[34]))
	if az < ax {
		goto o
	}
	z = 17821000
p:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(z+aA<<2)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	*I(p.Add(a, v(u(c))+32)) = aC
	Fn52178(m, 3161, 0, c+32)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	f = y
	goto b
l:
	ai = i(m.ExcTag)
	bd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aj {
		goto q
	}
	ak = *I(p.Add(a, u(l)))
	Fn9058(m, ak)
	a = m.M
q:
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(bd)
		m.ExcPending = 1
	}
	goto a
n:
	A = 1
	aE = *I(p.Add(a, v(u(l0))+16))
	aF = Fn27198(m, A, aE, e)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		f = A
		goto b
	}
	d = *I(p.Add(a, v(u(l0))+24))
	be = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8)))
	bf = *J(p.Add(a, v(u(d))+16))
	bg = *J(p.Add(a, v(u(d))+8))
	bh = *J(p.Add(a, u(d)))
	q = 0
	*B(p.Add(a, v(u(c))+120)) = b(q)
	*I(p.Add(a, v(u(c))+84)) = q
	*J(p.Add(a, v(u(c))+68)) = 4294967296
	*B(p.Add(a, v(u(c))+128)) = b(q)
	aH = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(c))+80)) = aH
	aI = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(c))+64)) = aI
	*J(p.Add(a, v(u(c))+88)) = bh
	*J(p.Add(a, v(u(c))+96)) = bg
	*J(p.Add(a, v(u(c))+104)) = bf
	*J(p.Add(a, v(u(c))+112)) = be
	C = 1
	*I(p.Add(a, v(u(c))+76)) = C
	bi = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 8)))
	*J(p.Add(a, v(u(c))+136)) = bi
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 8)))
	*J(p.Add(a, v(u(c))+144)) = bj
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 4)))
	*I(p.Add(a, v(u(c))+152)) = aJ
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 68, 1))))
	*B(p.Add(a, v(u(c))+156)) = b(aK)
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 4)))
	*I(p.Add(a, v(u(c))+160)) = aL
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 4)))
	*I(p.Add(a, v(u(c))+164)) = aM
	aN = i(*B(p.Add(a, v(u(d))+40)))
	if aN != C {
		goto r
	}
	bk = *J(p.Add(a, v(u(d))+32))
	aO = 1
	*B(p.Add(a, v(u(c))+128)) = b(aO)
	*J(p.Add(a, v(u(c))+120)) = bk
r:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 120, 4)))
	aQ = m.T0[aP].(func(*base.Module, i, i, i, i, i) i)(m, e, l1, c+64, n, o)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = Fn27207(m, aQ, 935900, c+64)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	r = 1
	if aS != 0 {
		f = r
		goto b
	}
	aU = Fn46989(m, g, o)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU != 0 {
		f = r
		goto b
	}
	aW = Fn27205(m, l1, e)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW != 0 {
		f = r
		goto b
	}
	*I(p.Add(a, v(u(c))+60)) = c + 244
	aY = Fn27224(m, l1, e, c+60)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	f = aY
	goto b
o:
	z = ay
	goto p
}
func Fn28399(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, aH, c, w, x, K, L, aI, an, y, ao, z, h, aJ, aK, aL i
	var N, O, P, e, ap, Q, A, aq, ar, R, aM, S, T, aN, b, f i
	var d, C, g, aO, aP, k, aQ, aR, aS, U, V, as, W, aT, D, at i
	var au, av, l, aw, aU, aV, aW, n, o, aX, ax, aY, X, Y, Z, ay i
	var aZ, aa, ab, a0, a1, ac, a2, ad, a3, ae, a4, a5, af, a6, az, a7 i
	var a8, aA, a9, q i
	var ba, bb, aB, r, E, bc, ag, F, bd, ah, G, ai, aC, s, aj, aD j
	var aE, aF, ak, al, am, aG, H, be, bf, bg j
	_, _ = aO, aQ
	t = 0
	aH = m.G0
	c = aH - 6752
	m.G0 = c
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	x = *I(p.Add(a, v(u(l0))+8))
	if x == t {
		y = t
		goto c
	}
	K = 0
	L = w + 4
i:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if aI == 0 {
		y = K
		goto c
	}
	an = K + 1
	if x != an {
		K = an
		L = L + 8
		goto i
	}
	y = x
c:
	ao = 0
	*I(p.Add(a, v(u(l0))+16)) = ao
	if y == x {
		goto j
	}
	z = y
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = w + z<<3
	h = *I(p.Add(a, v(u(l0))+4))
	if h == 0 {
		N = t
		O = z
		goto d
	}
	aJ = *I(p.Add(a, v(u(l0))+20))
	ba = *J(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 8)))
	if ba != j(-9223372036854775807-1) {
		N = t
		O = z
		goto d
	}
	aK = *I(p.Add(a, v(u(l0))+24))
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 1))))
	N = 1
	O = aL
d:
	P = 0
	e = *I(p.Add(a, u(l0)))
	if e == P {
		S = P
		T = P
		goto e
	}
	ap = *I(p.Add(a, v(u(l0))+32))
	Q = ap
	A = 0
l:
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8)))
	if bb != j(-9223372036854775807-1) {
		goto m
	}
	aq = A + 1
	if e != aq {
		Q = Q + 16
		A = aq
		goto l
	}
	R = e
n:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(ap+R<<4+-8)), 0, 4)))
	S = R
	T = aM
e:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(w+O<<3)), 0, 4)))
	aB = j(-9223372036854775807 - 1)
	b = N
	f = 0
	d = S
	C = T
	g = aN
	r = aB
	E = aB
o:
	aO = base.B2i32(u(h) <= u(b))
	if u(h) <= u(b) {
		ag = 9223372036854775807
		goto p
	}
	aP = *I(p.Add(a, v(u(l0))+20))
	bc = *J(p.Add(a, base.MemoryEA(m, v(u(aP+b<<3)), 0, 8)))
	ag = bc + -1
p:
	k = g - C
	F = base.I64_extend_i32_s(k)
	aQ = base.B2i32(u(e) <= u(d))
	if u(e) <= u(d) {
		ah = 9223372036854775807
		goto q
	}
	aR = *I(p.Add(a, v(u(l0))+32))
	bd = *J(p.Add(a, base.MemoryEA(m, v(u(aR+d<<4)), 0, 8)))
	ah = bd + -1
q:
	if ah < ag {
		goto r
	}
	G = ag
s:
	ai = F ^ 9223372036854775807
	if G < ai {
		goto t
	}
	aC = ai
u:
	aS = base.B2i32(k < 1)
	if k < 1 {
		goto v
	}
	s = aC
w:
	aj = s + F
	if aj <= r {
		l = f
		aG = r
		goto x
	}
	aD = j(-9223372036854775807-1) - F
	if aD < E {
		goto y
	}
	aE = aD
z:
	if k < 0 {
		goto A
	}
	aF = E
B:
	ak = aF + F
	if r != j(-9223372036854775807-1) {
		goto C
	}
	am = ak
	D = f
f:
	at = D + 1
	*I(p.Add(a, v(u(l0))+16)) = at
	au = D << 3
	av = c + au
	*I(p.Add(a, base.MemoryEA(m, v(u(av)), 4, 4))) = 0
	*I(p.Add(a, u(av))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(c+3376+au)), 0, 8))) = am
	l = at
	aG = aj
x:
	if s == 9223372036854775807 {
		goto g
	}
	if aS|base.B2i32(s < ai) == 0 {
		goto g
	}
	H = s + 1
	if h == 0 {
		n = b
		o = g
		goto a
	}
	if u(h) <= u(b) {
		n = b
		o = g
		goto a
	}
	aw = *I(p.Add(a, v(u(l0))+20))
	be = *J(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 8)))
	if H < be {
		n = b
		o = g
		goto a
	}
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(aw+b<<3)), 0, 8)))
	if H != bf {
		n = b
		o = g
		goto a
	}
	aU = *I(p.Add(a, v(u(l0))+24))
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(aU+b)), 0, 1))))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(w+aV<<3)), 0, 4)))
	n = b + 1
	o = aW
a:
	if u(e) <= u(d) {
		X = d
		Y = C
		goto h
	}
	aX = *I(p.Add(a, v(u(l0))+32))
	ax = aX + d<<4
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 8)))
	if H != bg {
		X = d
		Y = C
		goto h
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 8, 4)))
	X = d + 1
	Y = aY
h:
	if u(l) < 421 {
		b = n
		f = l
		d = X
		C = Y
		g = o
		r = aG
		E = H
		goto o
	}
g:
	Z = 1
	if l == 421 {
		q = Z
		goto b
	}
	ay = l << 3
	*J(p.Add(a, base.MemoryEA(m, v(u(c+3376+ay)), 0, 8))) = aj
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	aa = *I(p.Add(a, v(u(l1))+4))
	ab = (ay + 15) & -8
	if u(aZ-aa) < u(ab) {
		goto D
	}
	*I(p.Add(a, v(u(l1))+4)) = aa + ab
	ac = aa
E:
	*I(p.Add(a, v(u(l0))+36)) = ac
	if ac == 0 {
		q = Z
		goto b
	}
	a2 = *I(p.Add(a, v(u(l1))+8))
	ad = *I(p.Add(a, v(u(l1))+4))
	a3 = *I(p.Add(a, v(u(l0))+16))
	ae = a3 << 3
	if u(a2-ad) < u(ae) {
		goto F
	}
	*I(p.Add(a, v(u(l1))+4)) = ad + ae
	af = ad
G:
	*I(p.Add(a, v(u(l0))+40)) = af
	if af == 0 {
		q = Z
		goto b
	}
	a6 = *I(p.Add(a, v(u(l0))+16))
	az = a6<<3 + 8
	if az == 0 {
		goto H
	}
	a7 = *I(p.Add(a, v(u(l0))+36))
	base.MemoryCopy(m, a7, c+3376, az)
H:
	a8 = *I(p.Add(a, v(u(l0))+16))
	aA = a8 << 3
	if aA == 0 {
		goto I
	}
	a9 = *I(p.Add(a, v(u(l0))+40))
	base.MemoryCopy(m, a9, c, aA)
I:
	q = 0
b:
	m.G0 = c + 6752
	return q
j:
	z = ao
	goto k
m:
	if A != 0 {
		R = A
		goto n
	}
	ar = 0
	S = ar
	T = ar
	goto e
r:
	G = ah
	goto s
t:
	aC = G
	goto u
v:
	s = G
	goto w
y:
	aE = E
	goto z
A:
	aF = aE
	goto B
C:
	al = r + 1
	if !(al < ak) {
		am = al
		D = f
		goto f
	}
	U = 1
	V = f + U
	*I(p.Add(a, v(u(l0))+16)) = V
	as = f << 3
	*J(p.Add(a, base.MemoryEA(m, v(u(c+3376+as)), 0, 8))) = al
	W = c + as
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4))) = U
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(W+-8)), 0, 4)))
	*I(p.Add(a, u(W))) = aT
	if V == 421 {
		q = U
		goto b
	}
	am = ak
	D = V
	goto f
D:
	a0 = Fn52150(m, l1, ab)
	a = m.M
	a1 = m.ExcPending
	if a1 == 0 {
		ac = a0
		goto E
	}
J:
	return 0
F:
	a4 = Fn52150(m, l1, ae)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto J
	}
	af = a4
	goto G
}
func Fn28988(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, O, r, s, P, Q, R, e, S, au, t, T, U, av i
	var j, w, V, aw, x, W, X, Y, ax, k, y, Z, ay, z, aa, ab i
	var az, f, A, ac, ad, aA, l, C, ae, aB, D, af, ag, aC, g, E i
	var ah, ai, aD, n, F, aj, ak, aE, G, al, am, aF, o, H, an, aG i
	var J, ao, ap, aH, h, K, aq, ar, aI, q, L, as, aJ, N, at i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b != c {
		goto a
	}
	P = 0
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = P
	return 1
c:
	Q = 255
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 10036800, 1))))
	e = i(u(Q)>>(uint(R)%32)) & r
	if u((s+112)&Q) < 48 {
		goto d
	}
	S = e
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = S
	switch R + -2 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	default:
		at = O
	case 8:
		goto k
	case 9:
		goto l
	}
m:
	return at
a:
	d = b + 1
	*I(p.Add(a, u(l0))) = d
	O = 0
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	s = base.I32_extend8_s(r)
	if s < O {
		goto c
	}
	P = s
	goto b
d:
	S = 0
	goto e
l:
	ao = 0
	if d == c {
		h = d
		K = ao
		goto n
	}
	ap = b + 2
	*I(p.Add(a, u(l0))) = ap
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	h = ap
	K = aH
n:
	aq = e<<6 | K&63
	*I(p.Add(a, u(l1))) = aq
	if h != c {
		goto o
	}
	q = h
	L = ao
p:
	as = aq<<6 | L&63
	*I(p.Add(a, u(l1))) = as
	if q != c {
		goto q
	}
	N = 0
r:
	*I(p.Add(a, u(l1))) = as<<6 | N&63
	at = base.B2i32(u((K+112)&255) < 48) & base.B2i32(base.I32_extend8_s(L) < -64) & base.B2i32(base.I32_extend8_s(N) < -64)
	goto m
k:
	al = 0
	if d == c {
		o = d
		H = al
		goto s
	}
	am = b + 2
	*I(p.Add(a, u(l0))) = am
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	o = am
	H = aF
s:
	an = e<<6 | H&63
	*I(p.Add(a, u(l1))) = an
	if o == c {
		J = al
		goto t
	}
	*I(p.Add(a, u(l0))) = o + 1
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	J = aG
t:
	*I(p.Add(a, u(l1))) = an<<6 | J&63
	return base.B2i32(H&224 == 160) & base.B2i32(base.I32_extend8_s(J) < -64)
j:
	af = 0
	if d == c {
		g = d
		E = af
		goto u
	}
	ag = b + 2
	*I(p.Add(a, u(l0))) = ag
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	g = ag
	E = aC
u:
	ah = e<<6 | E&63
	*I(p.Add(a, u(l1))) = ah
	if g != c {
		goto v
	}
	n = g
	F = af
w:
	aj = ah<<6 | F&63
	*I(p.Add(a, u(l1))) = aj
	ak = -64
	if n != c {
		goto x
	}
	G = 0
y:
	*I(p.Add(a, u(l1))) = aj<<6 | G&63
	return base.B2i32(base.I32_extend8_s(E) < ak) & base.B2i32(base.I32_extend8_s(F) < ak) & base.B2i32(base.I32_extend8_s(G) < -64)
i:
	aa = 0
	if d == c {
		f = d
		A = aa
		goto z
	}
	ab = b + 2
	*I(p.Add(a, u(l0))) = ab
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	f = ab
	A = az
z:
	ac = e<<6 | A&63
	*I(p.Add(a, u(l1))) = ac
	if f != c {
		goto A
	}
	l = f
	C = aa
B:
	ae = ac<<6 | C&63
	*I(p.Add(a, u(l1))) = ae
	if l != c {
		goto C
	}
	D = 0
D:
	*I(p.Add(a, u(l1))) = ae<<6 | D&63
	return base.B2i32(base.I32_extend8_s(A) < -112) & base.B2i32(base.I32_extend8_s(C) < -64) & base.B2i32(base.I32_extend8_s(D) < -64)
h:
	X = 0
	if d == c {
		k = d
		y = X
		goto E
	}
	Y = b + 2
	*I(p.Add(a, u(l0))) = Y
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	k = Y
	y = ax
E:
	Z = e<<6 | y&63
	*I(p.Add(a, u(l1))) = Z
	if k == c {
		z = X
		goto F
	}
	*I(p.Add(a, u(l0))) = k + 1
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	z = ay
F:
	*I(p.Add(a, u(l1))) = Z<<6 | z&63
	return base.B2i32(base.I32_extend8_s(y) < -96) & base.B2i32(base.I32_extend8_s(z) < -64)
g:
	T = 0
	if d == c {
		j = d
		w = T
		goto G
	}
	U = b + 2
	*I(p.Add(a, u(l0))) = U
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	j = U
	w = av
G:
	V = e<<6 | w&63
	*I(p.Add(a, u(l1))) = V
	if j == c {
		x = T
		goto H
	}
	*I(p.Add(a, u(l0))) = j + 1
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	x = aw
H:
	*I(p.Add(a, u(l1))) = V<<6 | x&63
	W = -64
	return base.B2i32(base.I32_extend8_s(w) < W) & base.B2i32(base.I32_extend8_s(x) < W)
f:
	if d != c {
		goto I
	}
	t = 0
J:
	*I(p.Add(a, u(l1))) = e<<6 | t&63
	return base.B2i32(base.I32_extend8_s(t) < -64)
I:
	*I(p.Add(a, u(l0))) = b + 2
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	t = au
	goto J
A:
	ad = f + 1
	*I(p.Add(a, u(l0))) = ad
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	l = ad
	C = aA
	goto B
C:
	*I(p.Add(a, u(l0))) = l + 1
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	D = aB
	goto D
v:
	ai = g + 1
	*I(p.Add(a, u(l0))) = ai
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	n = ai
	F = aD
	goto w
x:
	*I(p.Add(a, u(l0))) = n + 1
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	G = aE
	goto y
o:
	ar = h + 1
	*I(p.Add(a, u(l0))) = ar
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	q = ar
	L = aI
	goto p
q:
	*I(p.Add(a, u(l0))) = q + 1
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	N = aJ
	goto r
}
func Fn30948(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) {
	a := m.M
	var A, av, c, C, x, f, E, aw, F, o, G, ax, H, K, ay, n i
	var q, L, N, az, O, g, P, Q, R, S, T, U, h, V, W, X i
	var aA, Y, k, aB, Z, aa, ab, aC, y, e, ac, ad, ae, aD, af, l i
	var ag, ah, ai, aj, ak, al, z, r, aE, am, an, ao, ap, aq i
	var s, t, ar, w, as, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP j
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 j
	var a6, a7, a8, a9, ba, bb, bc, bd, be, bf j
	var bg, bh, bi, bj, bk, bl, bm, bn, at, au d
	A = 0
	av = m.G0
	c = av - 128
	m.G0 = c
	s = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = s
	*J(p.Add(a, v(u(l0))+16)) = s
	*I(p.Add(a, u(l0))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = s
	*J(p.Add(a, v(u(l0))+40)) = s
	C = 10841320
	*I(p.Add(a, v(u(l0))+8)) = C
	*I(p.Add(a, v(u(l0))+32)) = C
	x = A
e:
	f = l0 + x
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f+72)), 0, 8))) = t
	ar = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(f+64)), 0, 8))) = ar
	E = 56
	*J(p.Add(a, base.MemoryEA(m, v(u(f+E)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(f+80)), 0, 8))) = t
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f+104)), 0, 1))) = b(aw)
	*J(p.Add(a, base.MemoryEA(m, v(u(f+96)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(f+88)), 0, 8))) = ar
	F = x + E
	if F != 112 {
		x = F
		goto e
	}
	o = c + 24
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = w
	as = 4607182418800017408
	*J(p.Add(a, v(u(c))+8)) = as
	*J(p.Add(a, u(c))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = w
	*J(p.Add(a, v(u(c))+32)) = as
	if u(l4+-1) <= 2 {
		goto f
	}
	n = 0
	q = c
g:
	if l6 != 2 {
		h = n
		goto h
	}
	L = l0 + n*24
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	bi = *D(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(L)), 16, 8))) = bi
	bj = *D(p.Add(a, base.MemoryEA(m, v(u(N)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(L)), 24, 8))) = bj
	Fn29602(m, c+48)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	O = 56
	g = l0 + n*O
	P = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 104, 1))) = b(P)
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(l10)), 0, 8)))
	*J(p.Add(a, v(u(g))+56)) = aL
	Q = 64
	R = 8
	S = l10 + R
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+Q)), 0, 8))) = aM
	T = 16
	U = l10 + T
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+72)), 0, 8))) = aN
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8)))
	*J(p.Add(a, v(u(g))+80)) = aO
	aP = *J(p.Add(a, base.MemoryEA(m, v(u(c+O)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+88)), 0, 8))) = aP
	aQ = *J(p.Add(a, base.MemoryEA(m, v(u(c+Q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+96)), 0, 8))) = aQ
	aR = *J(p.Add(a, u(U)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q+T)), 0, 8))) = aR
	aS = *J(p.Add(a, u(S)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q+R)), 0, 8))) = aS
	aT = *J(p.Add(a, u(l10)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = aT
	h = n + P
h:
	if 2 < u(l5+-1) {
		e = h
		goto b
	}
	if 1 < u(h) {
		e = h
		goto b
	}
	V = h * 24
	W = l0 + V
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	bk = *D(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 8))) = bk
	bl = *D(p.Add(a, base.MemoryEA(m, v(u(X)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(W)), 24, 8))) = bl
	Fn29605(m, c+48)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Y = 56
	k = l0 + h*Y
	aB = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 104, 1))) = b(aB)
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8)))
	*J(p.Add(a, v(u(k))+56)) = aU
	Z = 64
	aa = c + Y
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k+Z)), 0, 8))) = aV
	ab = c + Z
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k+72)), 0, 8))) = aW
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(l9)), 0, 8)))
	*J(p.Add(a, v(u(k))+80)) = aX
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(l9+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k+88)), 0, 8))) = aY
	aZ = *J(p.Add(a, base.MemoryEA(m, v(u(l9+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k+96)), 0, 8))) = aZ
	Fn29605(m, c+48)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	y = c + V
	a0 = *J(p.Add(a, u(ab)))
	*J(p.Add(a, base.MemoryEA(m, v(u(y+16)), 0, 8))) = a0
	a1 = *J(p.Add(a, u(aa)))
	*J(p.Add(a, base.MemoryEA(m, v(u(y+8)), 0, 8))) = a1
	a2 = *J(p.Add(a, v(u(c))+48))
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = a2
	e = h + 1
b:
	if l7 != 2 {
		r = e
		goto c
	}
	if 1 < u(e) {
		r = e
		goto c
	}
	ac = e * 24
	ad = l0 + ac
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	bm = *D(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(ad)), 16, 8))) = bm
	bn = *D(p.Add(a, base.MemoryEA(m, v(u(ae)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(ad)), 24, 8))) = bn
	Fn29605(m, c+48)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	af = 56
	l = l0 + e*af
	ag = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 104, 1))) = b(ag)
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 8)))
	*J(p.Add(a, v(u(l))+56)) = a3
	ah = 64
	ai = 8
	aj = l11 + ai
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l+ah)), 0, 8))) = a4
	ak = 16
	al = l11 + ak
	a5 = *J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l+72)), 0, 8))) = a5
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8)))
	*J(p.Add(a, v(u(l))+80)) = a6
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(c+af)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l+88)), 0, 8))) = a7
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(c+ah)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l+96)), 0, 8))) = a8
	z = c + ac
	a9 = *J(p.Add(a, u(al)))
	*J(p.Add(a, base.MemoryEA(m, v(u(z+ak)), 0, 8))) = a9
	ba = *J(p.Add(a, u(aj)))
	*J(p.Add(a, base.MemoryEA(m, v(u(z+ai)), 0, 8))) = ba
	bb = *J(p.Add(a, u(l11)))
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = bb
	r = e + ag
c:
	if r != 2 {
		goto d
	}
	at = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 8)))
	au = *D(p.Add(a, v(u(c))+16))
	if base.F64_lt(base.F64_abs(base.F64_sub(at, au)), d(50)) == 0 {
		goto i
	}
	aE = Fn29607(m, o, c)
	a = m.M
	am = aE
j:
	if am == 0 {
		goto d
	}
	an = l0 + 56
	base.MemoryCopy(m, c+48, an, i(56))
	ao = l0 + 112
	base.MemoryCopy(m, an, ao, i(49))
	base.MemoryCopy(m, ao, c+48, i(49))
	bc = *J(p.Add(a, v(u(l0))+40))
	bd = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, v(u(l0))+40)) = bd
	*J(p.Add(a, v(u(l0))+16)) = bc
	ap = l0 + 48
	be = *J(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8)))
	aq = l0 + 24
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8)))
	*J(p.Add(a, u(ap))) = bf
	*J(p.Add(a, u(aq))) = be
d:
	*I(p.Add(a, u(l0))) = r
	m.G0 = c + 128
	return
f:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bg = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 8)))
	*D(p.Add(a, v(u(l0))+16)) = bg
	bh = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 16, 8)))
	*D(p.Add(a, v(u(l0))+24)) = bh
	Fn29602(m, c+48)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	H = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(H)
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8)))
	*J(p.Add(a, v(u(l0))+56)) = aF
	K = 64
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+K)), 0, 8))) = aG
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(c+K)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+72)), 0, 8))) = aH
	aI = *J(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 8)))
	*J(p.Add(a, v(u(l0))+80)) = aI
	aJ = *J(p.Add(a, base.MemoryEA(m, v(u(l8+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+88)), 0, 8))) = aJ
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(l8+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+96)), 0, 8))) = aK
	Fn29602(m, c)
	a = m.M
	ay = m.ExcPending
	if ay == 0 {
		n = H
		q = o
		goto g
	}
a:
	return
i:
	am = base.F64_lt(at, au)
	goto j
}
func Fn32990(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) {
	a := m.M
	var A, av, c, C, x, f, E, aw, F, o, G, ax, H, K, ay, n i
	var q, L, N, az, O, g, P, Q, R, S, T, U, h, V, W, X i
	var aA, Y, k, aB, Z, aa, ab, aC, y, e, ac, ad, ae, aD, af, l i
	var ag, ah, ai, aj, ak, al, z, r, aE, am, an, ao, ap, aq i
	var s, t, ar, w, as, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP j
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 j
	var a6, a7, a8, a9, ba, bb, bc, bd, be, bf j
	var bg, bh, bi, bj, bk, bl, bm, bn, at, au d
	A = 0
	av = m.G0
	c = av - 128
	m.G0 = c
	s = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = s
	*J(p.Add(a, v(u(l0))+16)) = s
	*I(p.Add(a, u(l0))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = s
	*J(p.Add(a, v(u(l0))+40)) = s
	C = 10841392
	*I(p.Add(a, v(u(l0))+8)) = C
	*I(p.Add(a, v(u(l0))+32)) = C
	x = A
e:
	f = l0 + x
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f+72)), 0, 8))) = t
	ar = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(f+64)), 0, 8))) = ar
	E = 56
	*J(p.Add(a, base.MemoryEA(m, v(u(f+E)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(f+80)), 0, 8))) = t
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f+104)), 0, 1))) = b(aw)
	*J(p.Add(a, base.MemoryEA(m, v(u(f+96)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(f+88)), 0, 8))) = ar
	F = x + E
	if F != 112 {
		x = F
		goto e
	}
	o = c + 24
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = w
	as = 4607182418800017408
	*J(p.Add(a, v(u(c))+8)) = as
	*J(p.Add(a, u(c))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = w
	*J(p.Add(a, v(u(c))+32)) = as
	if u(l4+-1) <= 2 {
		goto f
	}
	n = 0
	q = c
g:
	if l6 != 2 {
		h = n
		goto h
	}
	L = l0 + n*24
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	bi = *D(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(L)), 16, 8))) = bi
	bj = *D(p.Add(a, base.MemoryEA(m, v(u(N)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(L)), 24, 8))) = bj
	Fn29602(m, c+48)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	O = 56
	g = l0 + n*O
	P = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 104, 1))) = b(P)
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(l10)), 0, 8)))
	*J(p.Add(a, v(u(g))+56)) = aL
	Q = 64
	R = 8
	S = l10 + R
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+Q)), 0, 8))) = aM
	T = 16
	U = l10 + T
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+72)), 0, 8))) = aN
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8)))
	*J(p.Add(a, v(u(g))+80)) = aO
	aP = *J(p.Add(a, base.MemoryEA(m, v(u(c+O)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+88)), 0, 8))) = aP
	aQ = *J(p.Add(a, base.MemoryEA(m, v(u(c+Q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+96)), 0, 8))) = aQ
	aR = *J(p.Add(a, u(U)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q+T)), 0, 8))) = aR
	aS = *J(p.Add(a, u(S)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q+R)), 0, 8))) = aS
	aT = *J(p.Add(a, u(l10)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = aT
	h = n + P
h:
	if 2 < u(l5+-1) {
		e = h
		goto b
	}
	if 1 < u(h) {
		e = h
		goto b
	}
	V = h * 24
	W = l0 + V
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	bk = *D(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 8))) = bk
	bl = *D(p.Add(a, base.MemoryEA(m, v(u(X)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(W)), 24, 8))) = bl
	Fn29605(m, c+48)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Y = 56
	k = l0 + h*Y
	aB = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 104, 1))) = b(aB)
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8)))
	*J(p.Add(a, v(u(k))+56)) = aU
	Z = 64
	aa = c + Y
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k+Z)), 0, 8))) = aV
	ab = c + Z
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k+72)), 0, 8))) = aW
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(l9)), 0, 8)))
	*J(p.Add(a, v(u(k))+80)) = aX
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(l9+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k+88)), 0, 8))) = aY
	aZ = *J(p.Add(a, base.MemoryEA(m, v(u(l9+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k+96)), 0, 8))) = aZ
	Fn29605(m, c+48)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	y = c + V
	a0 = *J(p.Add(a, u(ab)))
	*J(p.Add(a, base.MemoryEA(m, v(u(y+16)), 0, 8))) = a0
	a1 = *J(p.Add(a, u(aa)))
	*J(p.Add(a, base.MemoryEA(m, v(u(y+8)), 0, 8))) = a1
	a2 = *J(p.Add(a, v(u(c))+48))
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = a2
	e = h + 1
b:
	if l7 != 2 {
		r = e
		goto c
	}
	if 1 < u(e) {
		r = e
		goto c
	}
	ac = e * 24
	ad = l0 + ac
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	bm = *D(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(ad)), 16, 8))) = bm
	bn = *D(p.Add(a, base.MemoryEA(m, v(u(ae)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(ad)), 24, 8))) = bn
	Fn29605(m, c+48)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	af = 56
	l = l0 + e*af
	ag = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 104, 1))) = b(ag)
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 8)))
	*J(p.Add(a, v(u(l))+56)) = a3
	ah = 64
	ai = 8
	aj = l11 + ai
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l+ah)), 0, 8))) = a4
	ak = 16
	al = l11 + ak
	a5 = *J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l+72)), 0, 8))) = a5
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8)))
	*J(p.Add(a, v(u(l))+80)) = a6
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(c+af)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l+88)), 0, 8))) = a7
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(c+ah)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l+96)), 0, 8))) = a8
	z = c + ac
	a9 = *J(p.Add(a, u(al)))
	*J(p.Add(a, base.MemoryEA(m, v(u(z+ak)), 0, 8))) = a9
	ba = *J(p.Add(a, u(aj)))
	*J(p.Add(a, base.MemoryEA(m, v(u(z+ai)), 0, 8))) = ba
	bb = *J(p.Add(a, u(l11)))
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = bb
	r = e + ag
c:
	if r != 2 {
		goto d
	}
	at = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 8)))
	au = *D(p.Add(a, v(u(c))+16))
	if base.F64_lt(base.F64_abs(base.F64_sub(at, au)), d(50)) == 0 {
		goto i
	}
	aE = Fn29607(m, o, c)
	a = m.M
	am = aE
j:
	if am == 0 {
		goto d
	}
	an = l0 + 56
	base.MemoryCopy(m, c+48, an, i(56))
	ao = l0 + 112
	base.MemoryCopy(m, an, ao, i(49))
	base.MemoryCopy(m, ao, c+48, i(49))
	bc = *J(p.Add(a, v(u(l0))+40))
	bd = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, v(u(l0))+40)) = bd
	*J(p.Add(a, v(u(l0))+16)) = bc
	ap = l0 + 48
	be = *J(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8)))
	aq = l0 + 24
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8)))
	*J(p.Add(a, u(ap))) = bf
	*J(p.Add(a, u(aq))) = be
d:
	*I(p.Add(a, u(l0))) = r
	m.G0 = c + 128
	return
f:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bg = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 8)))
	*D(p.Add(a, v(u(l0))+16)) = bg
	bh = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 16, 8)))
	*D(p.Add(a, v(u(l0))+24)) = bh
	Fn29602(m, c+48)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	H = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(H)
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8)))
	*J(p.Add(a, v(u(l0))+56)) = aF
	K = 64
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+K)), 0, 8))) = aG
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(c+K)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+72)), 0, 8))) = aH
	aI = *J(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 8)))
	*J(p.Add(a, v(u(l0))+80)) = aI
	aJ = *J(p.Add(a, base.MemoryEA(m, v(u(l8+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+88)), 0, 8))) = aJ
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(l8+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+96)), 0, 8))) = aK
	Fn29602(m, c)
	a = m.M
	ay = m.ExcPending
	if ay == 0 {
		n = H
		q = o
		goto g
	}
a:
	return
i:
	am = base.F64_lt(at, au)
	goto j
}
func Fn36812(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ab, c, ac, t, ad, ae, w, af, ag, x, ah, ai, aj, y, ak, al i
	var am, an, ao, ap, aq, ar, as, at, z, au, A, f, av, aw, ax, h i
	var ay, az, aA, aB, aC, aD, aE, aF, aG, C, aH, E, F, aI, aJ, aK i
	var aL, G, aM, aN, aO, aP, aQ, aR, aS, aT, H, aU, J, aV, K, aW i
	var L, aX, aY, N, aZ, a0, O, a1, P, a2, a3, a4, a5, a6, a7, a8 i
	var a9, ba, Q, bb, R, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm i
	var bn, S, bo, k, T, l, bp, bq, br, bs, bt, U, bu, V, bv, bw i
	var bx, by, n, bz, bA, bB, bC, o, W, bD, bE, bF, bG, bH, X, q i
	var bI, bJ, bK, e, r, Y, bL, bM, bN, bO, bP, s i
	var Z, aa, g d
	var bQ, bR j
	_, _, _ = bw, bG, bO
	ab = m.G0
	c = ab - 96
	m.G0 = c
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 144, 4)))
	w = m.T0[ae].(func(*base.Module, i, i) i)(m, t, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *I(p.Add(a, v(u(l0))+116))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 128, 4)))
	Z = m.T0[ai].(func(*base.Module, i) d)(m, x)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+116))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 106, 1))))
	if al != 0 {
		goto g
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 106, 1))))
	if an != 1 {
		goto h
	}
g:
	ao = 1
	*B(p.Add(a, v(u(l0))+106)) = b(ao)
	s = 0
e:
	m.G0 = c + 96
	return s
a:
	return 0
h:
	if w != 0 {
		goto i
	}
	ap = *I(p.Add(a, u(l0)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 664, 4)))
	ar = m.T0[aq].(func(*base.Module, i) i)(m, l0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = ar
	Fn52178(m, 1815, 0, c)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	z = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(z)
	if z != 0 {
		A = 0
		goto j
	}
	au = Fn9923(m, l0)
	a = m.M
	A = au
j:
	s = A
	goto e
i:
	f = Fn9012(m, 48)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = m.G1
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw+384)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = h
	base.MemoryFill(m, f+4, i(0), i(40))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 44, 4))) = ay
	*I(p.Add(a, v(u(h))+184)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = f
	*I(p.Add(a, v(u(c))+84)) = 0
	az = m.G1
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az+384)), 0, 4)))
	aB = *I(p.Add(a, u(l0)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 664, 4)))
	aD = m.T0[aC].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	aF = Fn36553(m, aA, aD, w, c+88, c+84, 0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	if aF == 0 {
		goto k
	}
	C = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(C)
	if C != 0 {
		E = 0
		goto l
	}
	aH = Fn9923(m, l0)
	a = m.M
	E = aH
l:
	e = E
c:
	r = *I(p.Add(a, v(u(c))+84))
	Y = 0
	*I(p.Add(a, v(u(c))+84)) = Y
	if r == Y {
		goto m
	}
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 4, 4)))
	m.T0[bM].(func(*base.Module, i))(m, r)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
m:
	bO = Fn35208(m, c+92)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	s = e
	goto e
f:
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 4, 4)))
	m.T0[bJ].(func(*base.Module, i))(m, q)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	e = X
	goto c
b:
	bC = i(m.ExcTag)
	bR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4)))
	W = 0
	*I(p.Add(a, v(u(c))+84)) = W
	if o == W {
		goto n
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 4, 4)))
	m.T0[bE].(func(*base.Module, i))(m, o)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
n:
	bG = Fn35208(m, c+92)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	{
		m.ExcTag = u(bC)
		m.ExcVals[0] = v(bR)
		m.ExcPending = 1
	}
	goto a
k:
	F = *I(p.Add(a, v(u(c))+84))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 12, 4)))
	aK = m.T0[aJ].(func(*base.Module, i) i)(m, F)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	if aK == 2 {
		goto o
	}
	G = *I(p.Add(a, v(u(c))+84))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 12, 4)))
	aO = m.T0[aN].(func(*base.Module, i) i)(m, G)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	aQ = *I(p.Add(a, u(l0)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 664, 4)))
	aS = m.T0[aR].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+56)) = aS
	H = aO + -1
	if 6 < u(H) {
		J = 842672
		goto p
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(H<<2)), 10844992, 4)))
	J = aU
p:
	*I(p.Add(a, v(u(c))+52)) = J
	*I(p.Add(a, v(u(c))+48)) = 899342
	Fn52178(m, 3516, 0, c+48)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	K = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(K)
	if K != 0 {
		L = 0
		goto q
	}
	aW = Fn9923(m, l0)
	a = m.M
	L = aW
q:
	e = L
	goto c
o:
	aX = *I(p.Add(a, v(u(c))+88))
	aY = *I(p.Add(a, v(u(c))+84))
	N = l0 + 106
	aZ = Fn40292(m, aX, aY, c+72, N)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	if aZ == 0 {
		goto r
	}
	O = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(O)
	if O != 0 {
		P = 0
		goto s
	}
	a1 = Fn9923(m, l0)
	a = m.M
	P = a1
s:
	e = P
	goto c
r:
	a2 = *I(p.Add(a, u(l0)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 732, 4)))
	a4 = m.T0[a3].(func(*base.Module, i) i)(m, l0)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	aa = *D(p.Add(a, v(u(c))+72))
	if a4 != 0 {
		goto t
	}
	g = Z
u:
	if base.F64_lt(g, d(0)) != 0 {
		goto v
	}
	if base.F64_gt(g, aa) == 0 {
		goto w
	}
v:
	a6 = *I(p.Add(a, u(l0)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 664, 4)))
	a8 = m.T0[a7].(func(*base.Module, i) i)(m, l0)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+20)) = a8
	*I(p.Add(a, v(u(c))+16)) = 436779
	Fn52178(m, 1690, 0, c+16)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	Q = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(Q)
	if Q != 0 {
		R = 0
		goto x
	}
	bb = Fn9923(m, l0)
	a = m.M
	R = bb
x:
	e = R
	goto c
w:
	*I(p.Add(a, v(u(c))+68)) = 0
	bc = *I(p.Add(a, v(u(c))+84))
	bd = *I(p.Add(a, v(u(c))+88))
	be = *I(p.Add(a, u(l0)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 736, 4)))
	bg = m.T0[bf].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto d
	}
	bi = *I(p.Add(a, u(l0)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 664, 4)))
	bk = m.T0[bj].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto d
	}
	bm = Fn41576(m, bd, bc, g, bg, bk, c+68, N)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto d
	}
	if bm == 0 {
		goto y
	}
	S = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(S)
	if S != 0 {
		k = 0
		goto z
	}
	bo = Fn9923(m, l0)
	a = m.M
	k = bo
z:
	T = *I(p.Add(a, v(u(c))+68))
	if T == 0 {
		e = k
		goto c
	}
	X = k
	q = T
	goto f
t:
	g = base.F64_mul(Z, aa)
	goto u
A:
	X = l1
	q = l
	goto f
d:
	by = i(m.ExcTag)
	bQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4)))
	if n == 0 {
		goto B
	}
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 4, 4)))
	m.T0[bA].(func(*base.Module, i))(m, n)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
B:
	{
		m.ExcTag = u(by)
		m.ExcVals[0] = v(bQ)
		m.ExcPending = 1
	}
	goto b
y:
	l = *I(p.Add(a, v(u(c))+68))
	if l != 0 {
		goto C
	}
	bp = *I(p.Add(a, u(l0)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 664, 4)))
	br = m.T0[bq].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto d
	}
	*I(p.Add(a, v(u(c))+32)) = br
	Fn52178(m, 3037, 0, c+32)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto d
	}
	U = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(U)
	if U != 0 {
		V = 0
		goto D
	}
	bu = Fn9923(m, l0)
	a = m.M
	V = bu
D:
	e = V
	goto c
C:
	bv = *I(p.Add(a, v(u(c))+88))
	bw = Fn36558(m, bv, l, l1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto d
	}
	goto A
	goto a
}
func Fn42481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bk, ab, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by i
	var bz, bA, bB, bC, L, aA, bD, aB, bE, N, aC, bF, bG, O, aD, bH i
	var aE, aY, aZ, bI, P, aF, bJ, bK, Q, aG, bL, t, R, a0, aH, bM i
	var S, aI, bN, bO, T, aJ, bP, bQ, bR, U, aK, bS, bT, V, aL, bU i
	var bV, W, aM, bW, bX, X, aN, bY, bZ, Y, aO, b0, b1, Z, aP, b2 i
	var aQ, F, a1, c, b3, a2, a3, b4, b5, b6, b7, ac, b8, a4, a5, a6 d
	var a7, a8, a9, e, aa, b9, ad, ae, ca, cb, cc, cd, w, ce, af, ag d
	var cf, cg, ch, ci, n, ba, aR, x, cj, ah, ai, ck, cl, cm, cn, o d
	var y, co, aj, ak, cp, cq, cr, cs, q, r, s, f, aS, g, bb, bc d
	var ct, cu, bd, be, aT, aU, b, cv, al, am, cw, cx, cy, cz, h, cA d
	var an, ao, cB, cC, cD, cE, z, cF, cG, cH, ap, aq, cI, cJ, cK, cL d
	var l, cM, cN, cO, cP, cQ, cR, ar, as, cS, cT, cU, cV, A, cW, G d
	var cX, cY, cZ, c0, at, bf, bg, c1, H, c2, au, av, c3, c4, c5, c6 d
	var B, c7, c8, I, c9, aw, ax, da, db, dc, dd, C, aV, aW, aX, bh d
	var de, df, K, dg, ay, az, dh, di, dj, dk, E, dl d
	var bi, bj j
	bk = m.G0
	ab = bk - 16
	m.G0 = ab
	aQ = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	bl = base.AtomicLoad32_8u(m, i(0), i(18374864))
	if bl&1 != 0 {
		goto q
	}
	bm = Fn8947(m, 18374864)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm == 0 {
		goto q
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18374856, 8))) = 4605249457297304856
	Fn8949(m, 18374864)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
q:
	bp = base.AtomicLoad32_8u(m, i(0), i(18374880))
	if bp&1 != 0 {
		goto r
	}
	bq = Fn8947(m, 18374880)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq == 0 {
		goto r
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18374872, 8))) = 4609753056924675352
	Fn8949(m, 18374880)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
r:
	bt = base.AtomicLoad32_8u(m, i(0), i(18374896))
	if bt&1 != 0 {
		goto s
	}
	bu = Fn8947(m, 18374896)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu == 0 {
		goto s
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18374888, 8))) = 4616991696741409234
	Fn8949(m, 18374896)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
s:
	bx = base.AtomicLoad32_8u(m, i(0), i(18374912))
	if bx&1 != 0 {
		goto t
	}
	by = Fn8947(m, 18374912)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by == 0 {
		goto t
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18374904, 8))) = 4620528815617423454
	Fn8949(m, 18374912)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
t:
	bB = 0
	F = *D(p.Add(a, base.MemoryEA(m, 0, 18374872, 8)))
	if base.F64_gt(aQ, F) != 0 {
		c = F
		goto u
	}
	a1 = base.F64_neg(F)
	if base.F64_lt(aQ, a1) == 0 {
		c = aQ
		goto u
	}
	c = a1
u:
	b3 = *D(p.Add(a, base.MemoryEA(m, 0, 18374888, 8)))
	if base.F64_ge(c, d(0)) != 0 {
		goto z
	}
	a2 = b3
A:
	a3 = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	bC = m.G0
	L = bC - 16
	m.G0 = L
	aA = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(aA) {
		goto B
	}
	if u(aA) < 1044381696 {
		ac = c
		goto n
	}
	b4 = Fn11988(m, c, d(0), 0)
	a = m.M
	ac = b4
n:
	m.G0 = L + 16
	b8 = *D(p.Add(a, base.MemoryEA(m, 0, 18374904, 8)))
	a4 = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 408, 8)))
	a5 = *D(p.Add(a, v(u(l0))+400))
	a6 = *D(p.Add(a, v(u(l0))+384))
	a7 = *D(p.Add(a, v(u(l0))+368))
	a8 = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	a9 = *D(p.Add(a, v(u(l0))+376))
	aB = bB
	e = a2
v:
	aa = base.F64_add(base.F64_mul(a7, e), a8)
	bE = m.G0
	N = bE - 16
	m.G0 = N
	aC = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(aa))>>32)) & 2147483647
	if 1072243195 < u(aC) {
		goto C
	}
	if u(aC) < 1044816030 {
		w = d(1)
		goto b
	}
	b9 = Fn11982(m, aa, d(0))
	a = m.M
	w = b9
b:
	m.G0 = N + 16
	bG = m.G0
	O = bG - 16
	m.G0 = O
	aD = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(aD) {
		goto D
	}
	if u(aD) < 1045430272 {
		n = e
		goto c
	}
	ce = Fn11985(m, e, d(0), 0)
	a = m.M
	n = ce
c:
	m.G0 = O + 16
	if base.F64_lt(w, d(0)) != 0 {
		goto E
	}
	ba = base.F64_neg(n)
F:
	aE = aB
G:
	aY = -51
	aR = e
H:
	aZ = aY + 1
	if aZ == 0 {
		goto I
	}
	x = base.F64_add(base.F64_mul(a7, aR), a8)
	bI = m.G0
	P = bI - 16
	m.G0 = P
	aF = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(x))>>32)) & 2147483647
	if 1072243195 < u(aF) {
		goto J
	}
	if u(aF) < 1044816030 {
		o = d(1)
		goto d
	}
	cj = Fn11982(m, x, d(0))
	a = m.M
	o = cj
d:
	m.G0 = P + 16
	if base.F64_lt(base.F64_abs(o), d(1e-07)) != 0 {
		goto K
	}
	y = x
L:
	bK = m.G0
	Q = bK - 16
	m.G0 = Q
	aG = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(y))>>32)) & 2147483647
	if 1072243195 < u(aG) {
		goto M
	}
	if u(aG) < 1045430272 {
		q = y
		goto e
	}
	co = Fn11985(m, y, d(0), 0)
	a = m.M
	q = co
e:
	m.G0 = Q + 16
	r = base.F64_div(base.F64_add(base.F64_mul(base.F64_mul(ac, a3), a9), base.F64_mul(a6, q)), o)
	bi = base.I64_reinterpret_f64(r)
	t = base.I32_wrap_i64(j(v(bi)>>32)) & 2147483647
	if u(t) < 1141899264 {
		goto N
	}
	if base.F64_ne(r, r) != 0 {
		aT = r
		goto o
	}
	aU = base.F64_copysign(d(1.5707963267948966), r)
w:
	b = base.F64_add(base.F64_add(base.F64_mul(ba, F), e), aU)
	if base.F64_lt(base.F64_abs(base.F64_sub(base.F64_abs(aR), base.F64_abs(b))), d(1e-07)) == 0 {
		aY = aZ
		aR = b
		goto H
	}
	if aE == 2 {
		goto x
	}
	if base.F64_gt(b, a5) == 0 {
		goto O
	}
	if base.F64_lt(b, a4) != 0 {
		goto x
	}
O:
	aH = aE + 1
	if base.F64_le(b, a5) == 0 {
		goto P
	}
	aB = aH
	e = b8
	goto v
a:
	return
z:
	a2 = F
	goto A
B:
	if !(u(aA) < 2146435072) {
		ac = base.F64_sub(c, c)
		goto n
	}
	bD = Fn11984(m, c, L)
	a = m.M
	b5 = *D(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
	b6 = *D(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 8)))
	b7 = Fn11988(m, b5, b6, bD&1)
	a = m.M
	ac = b7
	goto n
y:
	m.G0 = ab + 16
	return
I:
	bj = 9218868437227405312
	*J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = bj
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = bj
	goto y
Q:
	bM = m.G0
	S = bM - 16
	m.G0 = S
	aI = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(aI) {
		goto R
	}
	if u(aI) < 1045430272 {
		h = c
		goto f
	}
	cv = Fn11985(m, c, d(0), 0)
	a = m.M
	h = cv
f:
	m.G0 = S + 16
	bO = m.G0
	T = bO - 16
	m.G0 = T
	aJ = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(aJ) {
		goto S
	}
	if u(aJ) < 1044816030 {
		z = d(1)
		goto g
	}
	cA = Fn11982(m, c, d(0))
	a = m.M
	z = cA
g:
	m.G0 = T + 16
	cF = *D(p.Add(a, v(u(l1))+24))
	*D(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 8))) = base.F64_div(base.F64_sub(base.F64_mul(base.F64_mul(a3, a6), h), base.F64_mul(base.F64_mul(z, a9), q)), base.F64_sqrt(base.F64_sub(d(1), base.F64_mul(h, base.F64_mul(h, cF)))))
	cG = Fn42012(m, ab+8)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = m.G0
	U = bR - 16
	m.G0 = U
	aK = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(aK) {
		goto T
	}
	if u(aK) < 1045430272 {
		l = b
		goto h
	}
	cH = Fn11985(m, b, d(0), 0)
	a = m.M
	l = cH
h:
	m.G0 = U + 16
	cM = *D(p.Add(a, v(u(l0))+336))
	cN = *D(p.Add(a, v(u(l0))+360))
	cO = *D(p.Add(a, v(u(l0))+344))
	cP = *D(p.Add(a, v(u(l0))+376))
	cQ = *D(p.Add(a, v(u(l0))+368))
	bT = m.G0
	V = bT - 16
	m.G0 = V
	aL = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(aL) {
		goto U
	}
	if u(aL) < 1044816030 {
		A = d(1)
		goto i
	}
	cR = Fn11982(m, b, d(0))
	a = m.M
	A = cR
i:
	m.G0 = V + 16
	cW = *D(p.Add(a, k[35]))
	G = base.F64_add(base.F64_mul(cG, d(0.5)), cW)
	bV = m.G0
	W = bV - 16
	m.G0 = W
	aM = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(G))>>32)) & 2147483647
	if 1072243195 < u(aM) {
		goto V
	}
	if u(aM) < 1044381696 {
		at = G
		goto p
	}
	cX = Fn11988(m, G, d(0), 0)
	a = m.M
	at = cX
p:
	m.G0 = W + 16
	bf = Fn9283(m, at)
	a = m.M
	bg = *D(p.Add(a, v(u(l0))+392))
	c1 = *D(p.Add(a, v(u(l0))+296))
	H = base.F64_add(b, b)
	bX = m.G0
	X = bX - 16
	m.G0 = X
	aN = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(H))>>32)) & 2147483647
	if 1072243195 < u(aN) {
		goto W
	}
	if u(aN) < 1045430272 {
		B = H
		goto j
	}
	c2 = Fn11985(m, H, d(0), 0)
	a = m.M
	B = c2
j:
	m.G0 = X + 16
	c7 = *D(p.Add(a, v(u(l0))+312))
	c8 = *D(p.Add(a, v(u(l0))+304))
	I = base.F64_mul(b, d(4))
	bZ = m.G0
	Y = bZ - 16
	m.G0 = Y
	aO = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(I))>>32)) & 2147483647
	if 1072243195 < u(aO) {
		goto X
	}
	if u(aO) < 1045430272 {
		C = I
		goto k
	}
	c9 = Fn11985(m, I, d(0), 0)
	a = m.M
	C = c9
k:
	m.G0 = Y + 16
	aV = base.F64_mul(l, l)
	aW = d(1)
	aX = base.F64_mul(base.F64_mul(A, base.F64_mul(cQ, cP)), base.F64_sqrt(base.F64_div(base.F64_add(base.F64_mul(cO, aV), aW), base.F64_mul(base.F64_add(base.F64_mul(cN, aV), aW), base.F64_add(base.F64_mul(cM, aV), aW)))))
	bh = base.F64_sqrt(base.F64_add(base.F64_mul(bg, bg), base.F64_mul(aX, aX)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_sub(base.F64_add(base.F64_mul(c8, C), base.F64_add(base.F64_mul(c7, b), base.F64_mul(B, c1))), base.F64_div(base.F64_mul(bf, aX), bh))
	de = *D(p.Add(a, v(u(l0))+392))
	df = *D(p.Add(a, v(u(l0))+328))
	K = base.F64_mul(b, d(3))
	b1 = m.G0
	Z = b1 - 16
	m.G0 = Z
	aP = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(K))>>32)) & 2147483647
	if 1072243195 < u(aP) {
		goto Y
	}
	if u(aP) < 1045430272 {
		E = K
		goto l
	}
	dg = Fn11985(m, K, d(0), 0)
	a = m.M
	E = dg
l:
	m.G0 = Z + 16
	dl = *D(p.Add(a, v(u(l0))+320))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_add(base.F64_add(base.F64_mul(l, dl), base.F64_mul(E, df)), base.F64_div(base.F64_mul(bf, de), bh))
	goto y
C:
	if !(u(aC) < 2146435072) {
		w = base.F64_sub(aa, aa)
		goto b
	}
	bF = Fn11984(m, aa, N)
	a = m.M
	ad = *D(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 8)))
	ae = *D(p.Add(a, u(N)))
	switch bF & 3 {
	default:
	case 1:
		goto Z
	case 2:
		goto aa
	case 3:
		goto ab
	}
	ca = Fn11982(m, ae, ad)
	a = m.M
	w = ca
	goto b
ab:
	cd = Fn11985(m, ae, ad, 1)
	a = m.M
	w = cd
	goto b
aa:
	cc = Fn11982(m, ae, ad)
	a = m.M
	w = base.F64_neg(cc)
	goto b
Z:
	cb = Fn11985(m, ae, ad, 1)
	a = m.M
	w = base.F64_neg(cb)
	goto b
D:
	if !(u(aD) < 2146435072) {
		n = base.F64_sub(e, e)
		goto c
	}
	bH = Fn11984(m, e, O)
	a = m.M
	af = *D(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 8)))
	ag = *D(p.Add(a, u(O)))
	switch bH & 3 {
	default:
	case 1:
		goto ac
	case 2:
		goto ad
	case 3:
		goto ae
	}
	cf = Fn11985(m, ag, af, 1)
	a = m.M
	n = cf
	goto c
ae:
	ci = Fn11982(m, ag, af)
	a = m.M
	n = base.F64_neg(ci)
	goto c
ad:
	ch = Fn11985(m, ag, af, 1)
	a = m.M
	n = base.F64_neg(ch)
	goto c
ac:
	cg = Fn11982(m, ag, af)
	a = m.M
	n = cg
	goto c
E:
	ba = n
	goto F
x:
	goto Q
af:
	aB = aH
	e = F
	goto v
J:
	if !(u(aF) < 2146435072) {
		o = base.F64_sub(x, x)
		goto d
	}
	bJ = Fn11984(m, x, P)
	a = m.M
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 8)))
	ai = *D(p.Add(a, u(P)))
	switch bJ & 3 {
	default:
	case 1:
		goto ag
	case 2:
		goto ah
	case 3:
		goto ai
	}
	ck = Fn11982(m, ai, ah)
	a = m.M
	o = ck
	goto d
ai:
	cn = Fn11985(m, ai, ah, 1)
	a = m.M
	o = cn
	goto d
ah:
	cm = Fn11982(m, ai, ah)
	a = m.M
	o = base.F64_neg(cm)
	goto d
ag:
	cl = Fn11985(m, ai, ah, 1)
	a = m.M
	o = base.F64_neg(cl)
	goto d
K:
	y = base.F64_add(x, d(-1e-07))
	goto L
M:
	if !(u(aG) < 2146435072) {
		q = base.F64_sub(y, y)
		goto e
	}
	bL = Fn11984(m, y, Q)
	a = m.M
	aj = *D(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 8)))
	ak = *D(p.Add(a, u(Q)))
	switch bL & 3 {
	default:
	case 1:
		goto aj
	case 2:
		goto ak
	case 3:
		goto al
	}
	cp = Fn11985(m, ak, aj, 1)
	a = m.M
	q = cp
	goto e
al:
	cs = Fn11982(m, ak, aj)
	a = m.M
	q = base.F64_neg(cs)
	goto e
ak:
	cr = Fn11985(m, ak, aj, 1)
	a = m.M
	q = base.F64_neg(cr)
	goto e
aj:
	cq = Fn11982(m, ak, aj)
	a = m.M
	q = cq
	goto e
o:
	aU = aT
	goto w
N:
	if 1071382527 < u(t) {
		goto am
	}
	if 1044381696 <= u(t) {
		f = r
		R = -1
		goto m
	}
	aT = r
	goto o
m:
	aS = base.F64_mul(f, f)
	g = base.F64_mul(aS, aS)
	bb = base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	bc = base.F64_mul(aS, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(t) {
		goto an
	}
	aU = base.F64_sub(f, base.F64_mul(f, base.F64_add(bb, bc)))
	goto w
am:
	s = base.F64_abs(r)
	if 1072889855 < u(t) {
		goto ao
	}
	if 1072037887 < u(t) {
		goto ap
	}
	f = base.F64_div(base.F64_add(base.F64_add(s, s), d(-1)), base.F64_add(s, d(2)))
	R = 0
	goto m
ao:
	if 1073971199 < u(t) {
		goto aq
	}
	f = base.F64_div(base.F64_add(s, d(-1.5)), base.F64_add(base.F64_mul(s, d(1.5)), d(1)))
	R = 2
	goto m
ap:
	f = base.F64_div(base.F64_add(s, d(-1)), base.F64_add(s, d(1)))
	R = 1
	goto m
aq:
	f = base.F64_div(d(-1), s)
	R = 3
	goto m
an:
	a0 = R << 3
	ct = *D(p.Add(a, base.MemoryEA(m, v(u(a0)), 9826080, 8)))
	cu = *D(p.Add(a, base.MemoryEA(m, v(u(a0)), 9826112, 8)))
	bd = base.F64_sub(ct, base.F64_sub(base.F64_sub(base.F64_mul(f, base.F64_add(bb, bc)), cu), f))
	if bi < 0 {
		goto ar
	}
	be = bd
as:
	aT = be
	goto o
ar:
	be = base.F64_neg(bd)
	goto as
P:
	if base.F64_ge(b, a4) == 0 {
		aE = aH
		goto G
	}
	goto af
R:
	if !(u(aI) < 2146435072) {
		h = base.F64_sub(c, c)
		goto f
	}
	bN = Fn11984(m, c, S)
	a = m.M
	al = *D(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 8)))
	am = *D(p.Add(a, u(S)))
	switch bN & 3 {
	default:
	case 1:
		goto at
	case 2:
		goto au
	case 3:
		goto av
	}
	cw = Fn11985(m, am, al, 1)
	a = m.M
	h = cw
	goto f
av:
	cz = Fn11982(m, am, al)
	a = m.M
	h = base.F64_neg(cz)
	goto f
au:
	cy = Fn11985(m, am, al, 1)
	a = m.M
	h = base.F64_neg(cy)
	goto f
at:
	cx = Fn11982(m, am, al)
	a = m.M
	h = cx
	goto f
S:
	if !(u(aJ) < 2146435072) {
		z = base.F64_sub(c, c)
		goto g
	}
	bP = Fn11984(m, c, T)
	a = m.M
	an = *D(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 8)))
	ao = *D(p.Add(a, u(T)))
	switch bP & 3 {
	default:
	case 1:
		goto aw
	case 2:
		goto ax
	case 3:
		goto ay
	}
	cB = Fn11982(m, ao, an)
	a = m.M
	z = cB
	goto g
ay:
	cE = Fn11985(m, ao, an, 1)
	a = m.M
	z = cE
	goto g
ax:
	cD = Fn11982(m, ao, an)
	a = m.M
	z = base.F64_neg(cD)
	goto g
aw:
	cC = Fn11985(m, ao, an, 1)
	a = m.M
	z = base.F64_neg(cC)
	goto g
T:
	if !(u(aK) < 2146435072) {
		l = base.F64_sub(b, b)
		goto h
	}
	bS = Fn11984(m, b, U)
	a = m.M
	ap = *D(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 8)))
	aq = *D(p.Add(a, u(U)))
	switch bS & 3 {
	default:
	case 1:
		goto az
	case 2:
		goto aA
	case 3:
		goto aB
	}
	cI = Fn11985(m, aq, ap, 1)
	a = m.M
	l = cI
	goto h
aB:
	cL = Fn11982(m, aq, ap)
	a = m.M
	l = base.F64_neg(cL)
	goto h
aA:
	cK = Fn11985(m, aq, ap, 1)
	a = m.M
	l = base.F64_neg(cK)
	goto h
az:
	cJ = Fn11982(m, aq, ap)
	a = m.M
	l = cJ
	goto h
U:
	if !(u(aL) < 2146435072) {
		A = base.F64_sub(b, b)
		goto i
	}
	bU = Fn11984(m, b, V)
	a = m.M
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 8)))
	as = *D(p.Add(a, u(V)))
	switch bU & 3 {
	default:
	case 1:
		goto aC
	case 2:
		goto aD
	case 3:
		goto aE
	}
	cS = Fn11982(m, as, ar)
	a = m.M
	A = cS
	goto i
aE:
	cV = Fn11985(m, as, ar, 1)
	a = m.M
	A = cV
	goto i
aD:
	cU = Fn11982(m, as, ar)
	a = m.M
	A = base.F64_neg(cU)
	goto i
aC:
	cT = Fn11985(m, as, ar, 1)
	a = m.M
	A = base.F64_neg(cT)
	goto i
V:
	if !(u(aM) < 2146435072) {
		at = base.F64_sub(G, G)
		goto p
	}
	bW = Fn11984(m, G, W)
	a = m.M
	cY = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8)))
	cZ = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 8)))
	c0 = Fn11988(m, cY, cZ, bW&1)
	a = m.M
	at = c0
	goto p
W:
	if !(u(aN) < 2146435072) {
		B = base.F64_sub(H, H)
		goto j
	}
	bY = Fn11984(m, H, X)
	a = m.M
	au = *D(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 8)))
	av = *D(p.Add(a, u(X)))
	switch bY & 3 {
	default:
	case 1:
		goto aF
	case 2:
		goto aG
	case 3:
		goto aH
	}
	c3 = Fn11985(m, av, au, 1)
	a = m.M
	B = c3
	goto j
aH:
	c6 = Fn11982(m, av, au)
	a = m.M
	B = base.F64_neg(c6)
	goto j
aG:
	c5 = Fn11985(m, av, au, 1)
	a = m.M
	B = base.F64_neg(c5)
	goto j
aF:
	c4 = Fn11982(m, av, au)
	a = m.M
	B = c4
	goto j
X:
	if !(u(aO) < 2146435072) {
		C = base.F64_sub(I, I)
		goto k
	}
	b0 = Fn11984(m, I, Y)
	a = m.M
	aw = *D(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 8)))
	ax = *D(p.Add(a, u(Y)))
	switch b0 & 3 {
	default:
	case 1:
		goto aI
	case 2:
		goto aJ
	case 3:
		goto aK
	}
	da = Fn11985(m, ax, aw, 1)
	a = m.M
	C = da
	goto k
aK:
	dd = Fn11982(m, ax, aw)
	a = m.M
	C = base.F64_neg(dd)
	goto k
aJ:
	dc = Fn11985(m, ax, aw, 1)
	a = m.M
	C = base.F64_neg(dc)
	goto k
aI:
	db = Fn11982(m, ax, aw)
	a = m.M
	C = db
	goto k
Y:
	if !(u(aP) < 2146435072) {
		E = base.F64_sub(K, K)
		goto l
	}
	b2 = Fn11984(m, K, Z)
	a = m.M
	ay = *D(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 8)))
	az = *D(p.Add(a, u(Z)))
	switch b2 & 3 {
	default:
	case 1:
		goto aL
	case 2:
		goto aM
	case 3:
		goto aN
	}
	dh = Fn11985(m, az, ay, 1)
	a = m.M
	E = dh
	goto l
aN:
	dk = Fn11982(m, az, ay)
	a = m.M
	E = base.F64_neg(dk)
	goto l
aM:
	dj = Fn11985(m, az, ay, 1)
	a = m.M
	E = base.F64_neg(dj)
	goto l
aL:
	di = Fn11982(m, az, ay)
	a = m.M
	E = di
	goto l
}
func Fn45248(m *base.Module, l0 int32) int32 {
	a := m.M
	var ai, aj, c, ak, d, al, r, am, e, an, ao, G, ap, aq, ar, as i
	var s, at, au, av, aw, ax, ay, t, az, aA, aB, aC, aD, w, aE, aF i
	var aG, aH, aI, x, aJ, f, aK, aL, K, aM, aN, aO, aP, y, aQ, g i
	var aR, aS, L, aT, aU, aV, aW, z, aX, aY, aZ, a0, a1, a2, a3, N i
	var a4, O, a5, a6, P, A, l, a7, a8, a9, ba, bb, bc, bd, Q, be i
	var bf, bg, bh, bi, bj, R, bk, bl, bm, bn, bo, S, bp, bq, br, bs i
	var bt, bu, bv, bw, bx, by, bz, bA, bB, bC, T, n, o, bD, V, W i
	var X, Y, C, q, Z, aa, ab, bE, bF, ac, D, ad, ae, bG, bH, bI i
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, E i
	var F, af, bX, ag, bY, ah, bZ, b0, b1, b2 j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ar, au, aw, aA, aC, aF, aH, aO, aV, aY, a0, a6, bc, bh, bn, bs
	_, _, _, _, _, _ = bw, bA, bK, bO, bU, bV
	ai = 0
	aj = m.G0
	c = aj - 80
	m.G0 = c
	F = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = F
	*H(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 2))) = h(ai)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = F
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = ak
	d = Fn24176(m, l0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	r = Fn9798(m, 128)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if r == 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+4)) = 9
	*I(p.Add(a, u(c))) = 492865
	af = 0
	e = Fn12990(m, r)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8))) = 4294967301
	*I(p.Add(a, v(u(e))+44)) = 15078284
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 8))) = af
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 120, 8))) = af
	*I(p.Add(a, u(e))) = 9948728
	an = 8
	*B(p.Add(a, v(u(e))+98)) = b(an)
	*I(p.Add(a, v(u(e))+80)) = 10
	ao = i(*B(p.Add(a, v(u(e))+107)))
	if ao&1 != 0 {
		goto d
	}
	*I(p.Add(a, v(u(e))+80)) = 11
d:
	bX = *J(p.Add(a, u(c)))
	G = 1
	*B(p.Add(a, v(u(e))+103)) = b(G)
	*B(p.Add(a, v(u(e))+64)) = b(G)
	*J(p.Add(a, v(u(e))+56)) = bX
	ap = 1
	*B(p.Add(a, v(u(e))+107)) = b(ap)
	aq = 3
	*B(p.Add(a, v(u(e))+98)) = b(aq)
	*I(p.Add(a, u(e))) = 10284176
c:
	*I(p.Add(a, u(c))) = r
	ar = Fn12334(m, c+48, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	s = Fn9798(m, 128)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if s == 0 {
		goto e
	}
	au = Fn14813(m, s, 61801, 255, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
e:
	*I(p.Add(a, u(c))) = s
	aw = Fn12334(m, c+48, c)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = i(*B(p.Add(a, base.MemoryEA(m, 0, 17711212, 1))))
	if ay != 1 {
		goto f
	}
	t = Fn9798(m, 128)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if t == 0 {
		goto g
	}
	aA = Fn14813(m, t, 228628, 32, 0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
g:
	*I(p.Add(a, u(c))) = t
	aC = Fn12334(m, c+48, c)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	w = Fn9798(m, 128)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if w == 0 {
		goto h
	}
	aF = Fn14813(m, w, 441962, 20, 0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
h:
	*I(p.Add(a, u(c))) = w
	aH = Fn12334(m, c+48, c)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
f:
	x = Fn9798(m, 128)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if x == 0 {
		goto i
	}
	*I(p.Add(a, v(u(c))+4)) = 4
	*I(p.Add(a, u(c))) = 68177
	ag = 0
	f = Fn12990(m, x)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 8))) = 4294967301
	*I(p.Add(a, v(u(f))+44)) = 15078284
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 112, 8))) = ag
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 120, 8))) = ag
	*I(p.Add(a, u(f))) = 9948728
	aK = 8
	*B(p.Add(a, v(u(f))+98)) = b(aK)
	*I(p.Add(a, v(u(f))+80)) = 7
	aL = i(*B(p.Add(a, v(u(f))+107)))
	if aL&1 != 0 {
		goto j
	}
	*I(p.Add(a, v(u(f))+80)) = 8
j:
	bY = *J(p.Add(a, u(c)))
	K = 1
	*B(p.Add(a, v(u(f))+103)) = b(K)
	*B(p.Add(a, v(u(f))+64)) = b(K)
	*J(p.Add(a, v(u(f))+56)) = bY
	aM = 1
	*B(p.Add(a, v(u(f))+107)) = b(aM)
	aN = 3
	*B(p.Add(a, v(u(f))+98)) = b(aN)
	*I(p.Add(a, u(f))) = 10284176
i:
	*I(p.Add(a, u(c))) = x
	aO = Fn12334(m, c+48, c)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	y = Fn9798(m, 128)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if y == 0 {
		goto k
	}
	*I(p.Add(a, v(u(c))+4)) = 9
	*I(p.Add(a, u(c))) = 492875
	ah = 0
	g = Fn12990(m, y)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 8))) = 4294967301
	*I(p.Add(a, v(u(g))+44)) = 15078284
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 112, 8))) = ah
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 120, 8))) = ah
	*I(p.Add(a, u(g))) = 9948728
	aR = 8
	*B(p.Add(a, v(u(g))+98)) = b(aR)
	*I(p.Add(a, v(u(g))+80)) = 10
	aS = i(*B(p.Add(a, v(u(g))+107)))
	if aS&1 != 0 {
		goto l
	}
	*I(p.Add(a, v(u(g))+80)) = 11
l:
	bZ = *J(p.Add(a, u(c)))
	L = 1
	*B(p.Add(a, v(u(g))+103)) = b(L)
	*B(p.Add(a, v(u(g))+64)) = b(L)
	*J(p.Add(a, v(u(g))+56)) = bZ
	aT = 1
	*B(p.Add(a, v(u(g))+107)) = b(aT)
	aU = 3
	*B(p.Add(a, v(u(g))+98)) = b(aU)
	*I(p.Add(a, u(g))) = 10284176
k:
	*I(p.Add(a, u(c))) = y
	aV = Fn12334(m, c+48, c)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	z = Fn9798(m, 128)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if z == 0 {
		goto m
	}
	aY = Fn14813(m, z, 967875, 36, 0)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
m:
	*I(p.Add(a, u(c))) = z
	a0 = Fn12334(m, c+48, c)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = Fn24164(m, l0, c+48, 5)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 != 0 {
		E = 1
		goto b
	}
	N = 17711184
	a4 = i(*B(p.Add(a, base.MemoryEA(m, 17711184, 0, 1))))
	if a4&15 != 0 {
		goto n
	}
	O = 0
	a5 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, N, i(4), 4))), base.Ui32(O), base.Ui32(i(10))))
	if a5 == O {
		goto o
	}
n:
	a6 = Fn9547(m, N, 0)
	a = m.M
o:
	P = 18381588
p:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if A == 0 {
		goto q
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 88, 4)))
	m.T0[a8].(func(*base.Module, i))(m, d)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	b0 = j(*U(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))))
	ba = *I(p.Add(a, u(d)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 36, 4)))
	bc = m.T0[bb].(func(*base.Module, i, j, i) i)(m, d, b0, 0)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Q = l + 12
	be = Fn9478(m, Q)
	a = m.M
	bf = *I(p.Add(a, u(d)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 48, 4)))
	bh = m.T0[bg].(func(*base.Module, i, i, i, i) i)(m, d, Q, be, 15060140)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = i(*B(p.Add(a, k[36])))
	if bj != 1 {
		goto r
	}
	R = l + 268
	bk = Fn9478(m, R)
	a = m.M
	bl = *I(p.Add(a, u(d)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 48, 4)))
	bn = m.T0[bm].(func(*base.Module, i, i, i, i) i)(m, d, R, bk, 15060140)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	S = l + 365
	bp = Fn9478(m, S)
	a = m.M
	bq = *I(p.Add(a, u(d)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 48, 4)))
	bs = m.T0[br].(func(*base.Module, i, i, i, i) i)(m, d, S, bp, 15060140)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
r:
	b1 = j(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 398, 2))))
	bu = *I(p.Add(a, u(d)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 36, 4)))
	bw = m.T0[bv].(func(*base.Module, i, j, i) i)(m, d, b1, 0)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	b2 = j(*U(p.Add(a, v(u(l))+8)))
	by = *I(p.Add(a, u(d)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 36, 4)))
	bA = m.T0[bz].(func(*base.Module, i, j, i) i)(m, d, b2, 0)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 420, 1))))
	if bC != 1 {
		goto s
	}
	T = l + 404
	n = c
	o = 0
t:
	if o == 0 {
		V = n
		goto u
	}
	bD = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(bD)
	V = n + 1
u:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(o<<2)), 14721328, 4)))
	X = 1
	if X < W {
		goto v
	}
	Y = X
w:
	C = T
	q = V
	Z = Y
x:
	aa = 1
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab&15)), 14722384, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(q+aa)), 0, 1))) = b(bE)
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(ab)>>4))), 14722384, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(bF)
	ac = C + aa
	D = q + 2
	ad = Z + -1
	if ad != 0 {
		C = ac
		q = D
		Z = ad
		goto x
	}
	ae = o + 1
	if ae != 5 {
		T = ac
		n = D
		o = ae
		goto t
	}
	bG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))) = b(bG)
	bH = Fn9478(m, c)
	a = m.M
	bI = *I(p.Add(a, u(d)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 48, 4)))
	bK = m.T0[bJ].(func(*base.Module, i, i, i, i) i)(m, d, c, bH, 15060140)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
y:
	bQ = *I(p.Add(a, u(d)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 92, 4)))
	bS = m.T0[bR].(func(*base.Module, i) i)(m, d)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if bS == 0 {
		P = A
		goto p
	}
	bU = Fn9550(m, 17711184)
	a = m.M
	E = 1
b:
	m.G0 = c + 80
	return E
a:
	return 0
q:
	bV = Fn9550(m, 17711184)
	a = m.M
	Fn24192(m, l0)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	E = 0
	goto b
s:
	bM = *I(p.Add(a, u(d)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 48, 4)))
	bO = m.T0[bN].(func(*base.Module, i, i, i, i) i)(m, d, 9359917, 0, 15060140)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto y
v:
	Y = W
	goto w
}
func Fn45410(m *base.Module, l0 int32) int32 {
	a := m.M
	var am, g, an, ao, ap, aq, ar, as, V, at, c, au, av, q, W, aw i
	var r, X, e, Y, s, ax, ay, az, Z, h, aA, t, w, aB, aC, x i
	var aa, n, ab, y, ac, z, aD, A, C, aE, D, E, aF, aG, aH, aI i
	var aJ, aK, aL, aM, ad, ae, aN, aO, d, aP, aQ, F, af, aR, G, ag i
	var f, ah, H, aS, aT, aU, ai, l, aV, K, L, aW, aX, N, aj, o i
	var ak, O, al, P, aY, Q, R, aZ, S, T, a0, a1, a2, a3, a4, a5 i
	var a6, U i
	var a7, a8 j
	_, _, _, _, _, _, _ = aq, aF, aI, aK, a0, a3, a5
	am = m.G0
	g = am - 16
	m.G0 = g
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12928, 4)))
	if an != 0 {
		goto k
	}
	ao = *I(p.Add(a, v(u(l0))+v(k[37])))
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 10272, 1))))
	if ap != 1 {
		U = 0
		goto b
	}
k:
	aq = 0
	ar = *I(p.Add(a, base.MemoryEA(m, 0, 14840788, 4)))
	as = *I(p.Add(a, k[38]))
	V = Fn45461(m, 13, ar, as, l0+1516, 18381800)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if V == 0 {
		goto e
	}
	c = Fn9626(m, g)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = 0
	W = Fn64572(m, av, 65536, q, q)
	a = m.M
	if W == q {
		goto l
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8))) = 1
l:
	aw = *I(p.Add(a, u(c)))
	r = 0
	X = Fn64572(m, aw, 2, r, r)
	a = m.M
	if X == r {
		goto m
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8))) = 10420
m:
	e = 36
n:
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[39]))), 0, 1))))
	if Y == 47 {
		goto f
	}
	if Y == 92 {
		goto f
	}
	e = e + -1
	goto n
b:
	m.G0 = g + 16
	return U
e:
	*I(p.Add(a, v(u(l0))+v(k[40]))) = 0
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12956, 1))))
	if aM != 1 {
		goto o
	}
	ad = *I(p.Add(a, v(u(l0))+v(k[41])))
	if ad == 0 {
		goto p
	}
	Fn9058(m, ad)
	a = m.M
	*I(p.Add(a, v(u(l0))+v(k[41]))) = 0
p:
	ae = 0
	*B(p.Add(a, v(u(l0))+v(k[42]))) = b(ae)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12960, 4))) = ae
o:
	aN = Fn45643(m, l0, 1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		goto q
	}
	U = base.B2i32(V != 0)
	goto b
a:
	return 0
f:
	s = 0
	if e == 30 {
		goto r
	}
	if e != 16 {
		h = s
		goto c
	}
r:
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[43]))), 0, 1))))
	if ax != 112 {
		h = s
		goto c
	}
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[44]))), 0, 1))))
	if ay != 108 {
		h = s
		goto c
	}
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[45]))), 0, 1))))
	if az == 95 {
		goto s
	}
	Z = 0
t:
	h = Z
c:
	if h == 0 {
		goto g
	}
	aA = *I(p.Add(a, u(c)))
	t = 0
	w = Fn64572(m, aA, 512, t, t)
	a = m.M
	if w == t {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = h
	aB = Fn9478(m, h)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4))) = aB
g:
	aC = *I(p.Add(a, u(c)))
	x = 0
	aa = Fn64572(m, aC, 128, x, x)
	a = m.M
	if aa == x {
		goto u
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8))) = 281
u:
	n = 36
v:
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[39]))), 0, 1))))
	if ab == 47 {
		goto h
	}
	if ab == 92 {
		goto h
	}
	y = -1
	ac = n + y
	if ac != y {
		n = ac
		goto v
	}
	z = y
w:
	aD = *I(p.Add(a, u(c)))
	A = 0
	C = Fn64572(m, aD, 64, A, A)
	a = m.M
	if C == A {
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = 35 - z
	*I(p.Add(a, u(C))) = z + 503060
x:
	aE = *I(p.Add(a, u(c)))
	D = 0
	E = Fn64572(m, aE, 256, D, D)
	a = m.M
	if E == D {
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = 13
	*I(p.Add(a, u(E))) = 121143
y:
	aF = Fn9627(m, c, 10420, 0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto z
	}
	aK = Fn9629(m, c)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto e
s:
	Z = 305676
	goto t
z:
	aH = i(m.ExcTag)
	a7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	aI = Fn9629(m, c)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	{
		m.ExcTag = u(aH)
		m.ExcVals[0] = v(a7)
		m.ExcPending = 1
	}
	goto a
h:
	z = n
	goto w
q:
	d = Fn9626(m, g)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	F = 0
	af = Fn64572(m, aQ, 65536, F, F)
	a = m.M
	if af == F {
		goto A
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8))) = 1
A:
	aR = *I(p.Add(a, u(d)))
	G = 0
	ag = Fn64572(m, aR, 2, G, G)
	a = m.M
	if ag == G {
		goto B
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8))) = 10421
B:
	f = 36
C:
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[39]))), 0, 1))))
	if ah == 47 {
		goto D
	}
	if ah != 92 {
		f = f + -1
		goto C
	}
D:
	H = 0
	if f == 30 {
		goto E
	}
	if f != 16 {
		l = H
		goto d
	}
E:
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[43]))), 0, 1))))
	if aS != 112 {
		l = H
		goto d
	}
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[44]))), 0, 1))))
	if aT != 108 {
		l = H
		goto d
	}
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[45]))), 0, 1))))
	if aU == 95 {
		goto F
	}
	ai = 0
G:
	l = ai
d:
	if l == 0 {
		goto i
	}
	aV = *I(p.Add(a, u(d)))
	K = 0
	L = Fn64572(m, aV, 512, K, K)
	a = m.M
	if L == K {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = l
	aW = Fn9478(m, l)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4))) = aW
i:
	aX = *I(p.Add(a, u(d)))
	N = 0
	aj = Fn64572(m, aX, 128, N, N)
	a = m.M
	if aj == N {
		goto H
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8))) = 287
H:
	o = 36
I:
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[39]))), 0, 1))))
	if ak == 47 {
		goto j
	}
	if ak == 92 {
		goto j
	}
	O = -1
	al = o + O
	if al != O {
		o = al
		goto I
	}
	P = O
J:
	aY = *I(p.Add(a, u(d)))
	Q = 0
	R = Fn64572(m, aY, 64, Q, Q)
	a = m.M
	if R == Q {
		goto K
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4))) = 35 - P
	*I(p.Add(a, u(R))) = P + 503060
K:
	aZ = *I(p.Add(a, u(d)))
	S = 0
	T = Fn64572(m, aZ, 256, S, S)
	a = m.M
	if T == S {
		goto L
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4))) = 13
	*I(p.Add(a, u(T))) = 121143
L:
	a0 = Fn9627(m, d, 10421, 0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto M
	}
	a5 = Fn9629(m, d)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	U = 1
	goto b
F:
	ai = 305676
	goto G
M:
	a2 = i(m.ExcTag)
	a8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	a3 = Fn9629(m, d)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(a8)
		m.ExcPending = 1
	}
	goto a
j:
	P = o
	goto J
}
func Fn48397(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, b, c, z, d, A, B, C, D, E, F, G, H, e, J, f i
	var K, g, t, w, L, N, O, P, Q, R, T, U, V, W, X, h i
	var Y, k, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, l, al i
	var n, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, o, ay, q i
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, r, aL, s, aM i
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, x, aW, aX, aY, aZ, a0, a1 i
	var a2, a3 i
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf j
	_, _, _, _ = B, aV, aY, aZ
	y = m.G0
	b = y - 64
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11022072
	c = Fn49950(m, l0, 11045172)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11045112
	d = Fn11138(m, b+52, 110985)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn12400(m, c+24, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto h
	}
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < G {
		goto i
	}
	H = *I(p.Add(a, u(d)))
	Fn9058(m, H)
	a = m.M
i:
	e = Fn11138(m, b+52, 966457)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = Fn11138(m, b+40, 872344)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	g = c + 8
	t = c + 48
	w = c + 60
	Fn46625(m, g, 0, e, f, t, w)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto j
	}
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < U {
		goto k
	}
	V = *I(p.Add(a, u(f)))
	Fn9058(m, V)
	a = m.M
k:
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < W {
		goto l
	}
	X = *I(p.Add(a, u(e)))
	Fn9058(m, X)
	a = m.M
l:
	h = Fn11138(m, b+52, 760619)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	k = Fn11138(m, b+28, 872594)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto d
	}
	Fn46625(m, g, 1, h, k, t, w)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto m
	}
	ah = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < ah {
		goto n
	}
	ai = *I(p.Add(a, u(k)))
	Fn9058(m, ai)
	a = m.M
n:
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < aj {
		goto o
	}
	ak = *I(p.Add(a, u(h)))
	Fn9058(m, ak)
	a = m.M
o:
	l = Fn11138(m, b+52, 930682)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	n = Fn11138(m, b+16, 873530)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto e
	}
	Fn46625(m, g, 2, l, n, t, w)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto p
	}
	au = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < au {
		goto q
	}
	av = *I(p.Add(a, u(n)))
	Fn9058(m, av)
	a = m.M
q:
	aw = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aw {
		goto r
	}
	ax = *I(p.Add(a, u(l)))
	Fn9058(m, ax)
	a = m.M
r:
	o = Fn11138(m, b+52, 760675)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	q = Fn11138(m, b+4, 1411673)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto f
	}
	Fn46625(m, g, 0, o, q, c+72, c+84)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto s
	}
	aH = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < aH {
		goto t
	}
	aI = *I(p.Add(a, u(q)))
	Fn9058(m, aI)
	a = m.M
t:
	aJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aJ {
		goto u
	}
	aK = *I(p.Add(a, u(o)))
	Fn9058(m, aK)
	a = m.M
u:
	r = Fn11138(m, b+52, 966497)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	s = Fn11138(m, b+4, 1438823)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto g
	}
	Fn46625(m, g, 0, r, s, c+96, c+108)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto v
	}
	a0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < a0 {
		goto w
	}
	a1 = *I(p.Add(a, u(s)))
	Fn9058(m, a1)
	a = m.M
w:
	a2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < a2 {
		goto x
	}
	a3 = *I(p.Add(a, u(r)))
	Fn9058(m, a3)
	a = m.M
x:
	m.G0 = b + 64
	return c
b:
	return 0
a:
	aU = i(m.ExcTag)
	bf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aV = 11045172
	x = *I(p.Add(a, base.MemoryEA(m, 11045172, 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = x
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(x+-60)), 0, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, 11045172, 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+aW)), 0, 4))) = aX
	aY = Fn46627(m, c+160)
	a = m.M
	aZ = Fn46627(m, c+8)
	a = m.M
	{
		m.ExcTag = u(aU)
		m.ExcVals[0] = v(bf)
		m.ExcPending = 1
	}
	goto b
h:
	D = i(m.ExcTag)
	a4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < E {
		goto y
	}
	F = *I(p.Add(a, u(d)))
	Fn9058(m, F)
	a = m.M
y:
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(a4)
		m.ExcPending = 1
	}
	goto a
c:
	Q = i(m.ExcTag)
	a6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < R {
		goto z
	}
	T = *I(p.Add(a, u(e)))
	Fn9058(m, T)
	a = m.M
z:
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(a6)
		m.ExcPending = 1
	}
	goto a
j:
	N = i(m.ExcTag)
	a5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < O {
		goto A
	}
	P = *I(p.Add(a, u(f)))
	Fn9058(m, P)
	a = m.M
A:
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(a5)
		m.ExcPending = 1
	}
	goto c
d:
	ae = i(m.ExcTag)
	a8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	af = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < af {
		goto B
	}
	ag = *I(p.Add(a, u(h)))
	Fn9058(m, ag)
	a = m.M
B:
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(a8)
		m.ExcPending = 1
	}
	goto a
m:
	ab = i(m.ExcTag)
	a7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < ac {
		goto C
	}
	ad = *I(p.Add(a, u(k)))
	Fn9058(m, ad)
	a = m.M
C:
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(a7)
		m.ExcPending = 1
	}
	goto d
e:
	ar = i(m.ExcTag)
	ba = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	as = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < as {
		goto D
	}
	at = *I(p.Add(a, u(l)))
	Fn9058(m, at)
	a = m.M
D:
	{
		m.ExcTag = u(ar)
		m.ExcVals[0] = v(ba)
		m.ExcPending = 1
	}
	goto a
p:
	ao = i(m.ExcTag)
	a9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ap = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < ap {
		goto E
	}
	aq = *I(p.Add(a, u(n)))
	Fn9058(m, aq)
	a = m.M
E:
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(a9)
		m.ExcPending = 1
	}
	goto e
f:
	aE = i(m.ExcTag)
	bc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aF {
		goto F
	}
	aG = *I(p.Add(a, u(o)))
	Fn9058(m, aG)
	a = m.M
F:
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(bc)
		m.ExcPending = 1
	}
	goto a
s:
	aB = i(m.ExcTag)
	bb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < aC {
		goto G
	}
	aD = *I(p.Add(a, u(q)))
	Fn9058(m, aD)
	a = m.M
G:
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(bb)
		m.ExcPending = 1
	}
	goto f
g:
	aR = i(m.ExcTag)
	be = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aS = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < aS {
		goto H
	}
	aT = *I(p.Add(a, u(r)))
	Fn9058(m, aT)
	a = m.M
H:
	{
		m.ExcTag = u(aR)
		m.ExcVals[0] = v(be)
		m.ExcPending = 1
	}
	goto a
v:
	aO = i(m.ExcTag)
	bd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aP = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < aP {
		goto I
	}
	aQ = *I(p.Add(a, u(s)))
	Fn9058(m, aQ)
	a = m.M
I:
	{
		m.ExcTag = u(aO)
		m.ExcVals[0] = v(bd)
		m.ExcPending = 1
	}
	goto g
}
func Fn48486(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, b, c, z, d, A, B, C, D, E, F, G, H, e, J, f i
	var K, g, t, w, L, N, O, P, Q, R, T, U, V, W, X, h i
	var Y, k, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, l, al i
	var n, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, o, ay, q i
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, r, aL, s, aM i
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, x, aW, aX, aY, aZ, a0, a1 i
	var a2, a3 i
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf j
	_, _, _, _ = B, aV, aY, aZ
	y = m.G0
	b = y - 64
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11022072
	c = Fn49950(m, l0, 11049684)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11049624
	d = Fn11138(m, b+52, 110961)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn12400(m, c+24, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto h
	}
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < G {
		goto i
	}
	H = *I(p.Add(a, u(d)))
	Fn9058(m, H)
	a = m.M
i:
	e = Fn11138(m, b+52, 965324)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = Fn11138(m, b+40, 872083)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	g = c + 8
	t = c + 48
	w = c + 60
	Fn46625(m, g, 0, e, f, t, w)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto j
	}
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < U {
		goto k
	}
	V = *I(p.Add(a, u(f)))
	Fn9058(m, V)
	a = m.M
k:
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < W {
		goto l
	}
	X = *I(p.Add(a, u(e)))
	Fn9058(m, X)
	a = m.M
l:
	h = Fn11138(m, b+52, 760619)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	k = Fn11138(m, b+28, 872594)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto d
	}
	Fn46625(m, g, 1, h, k, t, w)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto m
	}
	ah = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < ah {
		goto n
	}
	ai = *I(p.Add(a, u(k)))
	Fn9058(m, ai)
	a = m.M
n:
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < aj {
		goto o
	}
	ak = *I(p.Add(a, u(h)))
	Fn9058(m, ak)
	a = m.M
o:
	l = Fn11138(m, b+52, 930682)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	n = Fn11138(m, b+16, 873530)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto e
	}
	Fn46625(m, g, 2, l, n, t, w)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto p
	}
	au = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < au {
		goto q
	}
	av = *I(p.Add(a, u(n)))
	Fn9058(m, av)
	a = m.M
q:
	aw = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aw {
		goto r
	}
	ax = *I(p.Add(a, u(l)))
	Fn9058(m, ax)
	a = m.M
r:
	o = Fn11138(m, b+52, 760639)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	q = Fn11138(m, b+4, 1411632)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto f
	}
	Fn46625(m, g, 0, o, q, c+72, c+84)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto s
	}
	aH = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < aH {
		goto t
	}
	aI = *I(p.Add(a, u(q)))
	Fn9058(m, aI)
	a = m.M
t:
	aJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aJ {
		goto u
	}
	aK = *I(p.Add(a, u(o)))
	Fn9058(m, aK)
	a = m.M
u:
	r = Fn11138(m, b+52, 965308)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	s = Fn11138(m, b+4, 1438060)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto g
	}
	Fn46625(m, g, 0, r, s, c+96, c+108)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto v
	}
	a0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < a0 {
		goto w
	}
	a1 = *I(p.Add(a, u(s)))
	Fn9058(m, a1)
	a = m.M
w:
	a2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < a2 {
		goto x
	}
	a3 = *I(p.Add(a, u(r)))
	Fn9058(m, a3)
	a = m.M
x:
	m.G0 = b + 64
	return c
b:
	return 0
a:
	aU = i(m.ExcTag)
	bf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aV = 11049684
	x = *I(p.Add(a, base.MemoryEA(m, 11049684, 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = x
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(x+-60)), 0, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, 11049684, 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+aW)), 0, 4))) = aX
	aY = Fn46627(m, c+160)
	a = m.M
	aZ = Fn46627(m, c+8)
	a = m.M
	{
		m.ExcTag = u(aU)
		m.ExcVals[0] = v(bf)
		m.ExcPending = 1
	}
	goto b
h:
	D = i(m.ExcTag)
	a4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < E {
		goto y
	}
	F = *I(p.Add(a, u(d)))
	Fn9058(m, F)
	a = m.M
y:
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(a4)
		m.ExcPending = 1
	}
	goto a
c:
	Q = i(m.ExcTag)
	a6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < R {
		goto z
	}
	T = *I(p.Add(a, u(e)))
	Fn9058(m, T)
	a = m.M
z:
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(a6)
		m.ExcPending = 1
	}
	goto a
j:
	N = i(m.ExcTag)
	a5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < O {
		goto A
	}
	P = *I(p.Add(a, u(f)))
	Fn9058(m, P)
	a = m.M
A:
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(a5)
		m.ExcPending = 1
	}
	goto c
d:
	ae = i(m.ExcTag)
	a8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	af = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < af {
		goto B
	}
	ag = *I(p.Add(a, u(h)))
	Fn9058(m, ag)
	a = m.M
B:
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(a8)
		m.ExcPending = 1
	}
	goto a
m:
	ab = i(m.ExcTag)
	a7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < ac {
		goto C
	}
	ad = *I(p.Add(a, u(k)))
	Fn9058(m, ad)
	a = m.M
C:
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(a7)
		m.ExcPending = 1
	}
	goto d
e:
	ar = i(m.ExcTag)
	ba = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	as = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < as {
		goto D
	}
	at = *I(p.Add(a, u(l)))
	Fn9058(m, at)
	a = m.M
D:
	{
		m.ExcTag = u(ar)
		m.ExcVals[0] = v(ba)
		m.ExcPending = 1
	}
	goto a
p:
	ao = i(m.ExcTag)
	a9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ap = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < ap {
		goto E
	}
	aq = *I(p.Add(a, u(n)))
	Fn9058(m, aq)
	a = m.M
E:
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(a9)
		m.ExcPending = 1
	}
	goto e
f:
	aE = i(m.ExcTag)
	bc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aF {
		goto F
	}
	aG = *I(p.Add(a, u(o)))
	Fn9058(m, aG)
	a = m.M
F:
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(bc)
		m.ExcPending = 1
	}
	goto a
s:
	aB = i(m.ExcTag)
	bb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < aC {
		goto G
	}
	aD = *I(p.Add(a, u(q)))
	Fn9058(m, aD)
	a = m.M
G:
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(bb)
		m.ExcPending = 1
	}
	goto f
g:
	aR = i(m.ExcTag)
	be = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aS = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < aS {
		goto H
	}
	aT = *I(p.Add(a, u(r)))
	Fn9058(m, aT)
	a = m.M
H:
	{
		m.ExcTag = u(aR)
		m.ExcVals[0] = v(be)
		m.ExcPending = 1
	}
	goto a
v:
	aO = i(m.ExcTag)
	bd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aP = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < aP {
		goto I
	}
	aQ = *I(p.Add(a, u(s)))
	Fn9058(m, aQ)
	a = m.M
I:
	{
		m.ExcTag = u(aO)
		m.ExcVals[0] = v(bd)
		m.ExcPending = 1
	}
	goto g
}
func Fn49548(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, c, o, q, r, s, t, d, w, f, x, g, y, z, A i
	var C, D, E, F, G, H, K, L, N, e, O, h, P, k, Q, R i
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai i
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay i
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO i
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 i
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk i
	var l, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz i
	var bA, bB i
	var bC, bD, bE j
	_, _, _, _, _, _ = w, O, bj, bp, by, bA
	n = m.G0
	b = n - 192
	m.G0 = b
	c = Fn23158(m, b+40)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 0
	Fn50485(m, l0, b+24)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn9639(m, c+8, 1509594, 19)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(b))+24))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	w = base.B2i32(d < 0)
	if d < 0 {
		goto c
	}
	f = b + 24
d:
	x = *I(p.Add(a, v(u(b))+28))
	if d < 0 {
		goto e
	}
	g = d
f:
	y = Fn9639(m, r, f, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn9639(m, y, 1544041, 20)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	E = Fn8117(m, A, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn9639(m, E, 1536772, 2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn9639(m, G, 1548494, 25)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 235, 1))))
	O = base.B2i32(e < 0)
	if e < 0 {
		goto g
	}
	h = l0 + 224
h:
	P = *I(p.Add(a, v(u(l0))+228))
	if e < 0 {
		goto i
	}
	k = e
j:
	Q = Fn9639(m, K, h, k)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	T = Fn9639(m, Q, 1536772, 2)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = Fn9639(m, T, 1541825, 25)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 236, 1))))
	Y = Fn8113(m, V, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = Fn9639(m, Y, 1536772, 2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = Fn9639(m, aa, 1542014, 22)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 237, 1))))
	af = Fn8113(m, ac, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = Fn9639(m, af, 1536772, 2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = Fn9639(m, ah, 1546678, 22)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 238, 1))))
	am = Fn8113(m, aj, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = Fn9639(m, am, 1536772, 2)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = Fn9639(m, ao, 1541021, 28)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 244, 4)))
	at = Fn8119(m, aq, as)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = Fn9639(m, at, 1536772, 2)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = Fn9639(m, av, 1541737, 33)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = i(*B(p.Add(a, v(u(l0))+239)))
	aA = Fn8113(m, ax, az)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = Fn9639(m, aA, 1536772, 2)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = Fn9639(m, aC, 1545388, 24)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 4)))
	aH = Fn8119(m, aE, aG)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = Fn9639(m, aH, 1536772, 2)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = Fn9639(m, aJ, 1541868, 29)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = i(*B(p.Add(a, v(u(l0))+240)))
	aO = Fn8113(m, aL, aN)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = Fn9639(m, aO, 1536772, 2)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = Fn9639(m, aQ, 1540968, 29)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 252, 4)))
	aV = Fn8119(m, aS, aU)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = Fn9639(m, aV, 1536772, 2)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = Fn9639(m, aX, 1541674, 34)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = i(*B(p.Add(a, v(u(l0))+241)))
	a2 = Fn8113(m, aZ, a1)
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
	a6 = Fn9639(m, a4, 1542247, 22)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 256, 4)))
	a9 = Fn8123(m, a6, a8)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = Fn9639(m, a9, 1536772, 2)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = Fn9639(m, bb, 1546256, 23)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bC = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 8)))
	bf = Fn8127(m, bd, bC)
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
	bj = Fn9639(m, bh, 1509310, 2)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	l = 12
	Fn23159(m, b+l, c+l, b+191)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	br = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if -1 < br {
		goto k
	}
	bs = *I(p.Add(a, u(l1)))
	Fn9058(m, bs)
	a = m.M
k:
	bE = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, u(l1))) = bE
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 4))) = bt
	bu = i(*S(p.Add(a, v(u(b))+35)))
	if -1 < bu {
		goto l
	}
	bv = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, bv)
	a = m.M
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = 10274716
	*I(p.Add(a, u(c))) = 10274676
	*I(p.Add(a, v(u(c))+12)) = 10275044
	*I(p.Add(a, v(u(c))+8)) = 10274696
	bw = i(*S(p.Add(a, v(u(c))+55)))
	if -1 < bw {
		goto m
	}
	bx = *I(p.Add(a, v(u(c))+44))
	Fn9058(m, bx)
	a = m.M
m:
	*I(p.Add(a, v(u(c))+12)) = 9686480
	by = Fn8423(m, c+16)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	bA = Fn8075(m, c+64)
	a = m.M
	bB = m.ExcPending
	if bB == 0 {
		m.G0 = b + 192
		return
	}
b:
	return
a:
	bm = i(m.ExcTag)
	bD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bn = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < bn {
		goto n
	}
	bo = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, bo)
	a = m.M
n:
	bp = Fn23160(m, c)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	{
		m.ExcTag = u(bm)
		m.ExcVals[0] = v(bD)
		m.ExcPending = 1
	}
	goto b
c:
	f = t
	goto d
e:
	g = x
	goto f
g:
	h = N
	goto h
i:
	k = P
	goto j
}
func Fn50491(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, c, F, r, G, H, K, L, N, O, P, Q, R, T, U i
	var V, f, W, X, Y, Z, aa, g, ab, ac, ad, ae, af, h, ag, ah i
	var ai, aj, ak, k, al, am, an, ao, ap, l, aq, ar, as, at, au, n i
	var av, aw, ax, ay, az, o, aA, aB, aC, aD, aE, s, t, aF, aG, aH i
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX i
	var aY, aZ, a0, a1, a2, a3, w, a4, a5, a6, a7, a8, a9, ba, x, y i
	var z, A, C, D, E i
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, q, bl, bm, bn, bo, bp j
	var bq, br, bs, bt, bu, bv, bw j
	_ = aH
	d = m.G0
	e = l1 + 4
	c = Fn48790(m, l0, e, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = r
	G = *I(p.Add(a, base.MemoryEA(m, v(u(r+-24)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+G)), 0, 4))) = H
	K = *I(p.Add(a, u(c)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K+-20)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+L)), 0, 4))) = N
	O = *I(p.Add(a, u(c)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+-28)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = R
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = T
	*I(p.Add(a, base.MemoryEA(m, v(u(c+P)), 0, 4))) = Q
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = U
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))) = b(V)
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = bb
	bc = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = bc
	bd = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = bd
	f = c + 72
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 83, 1))))
	if W < 0 {
		goto i
	}
	be = *J(p.Add(a, base.MemoryEA(m, v(u(l2+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = be
	x = 80
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l2+x)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+x)), 0, 4))) = X
j:
	g = c + 84
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 95, 1))))
	if ab < 0 {
		goto k
	}
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(l2+84)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = bf
	y = 92
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l2+y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+y)), 0, 4))) = ac
l:
	h = c + 96
	ag = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 107, 1))))
	if ag < 0 {
		goto m
	}
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(l2+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = bg
	z = 104
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l2+z)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+z)), 0, 4))) = ah
n:
	k = c + 108
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 119, 1))))
	if al < 0 {
		goto o
	}
	bh = *J(p.Add(a, base.MemoryEA(m, v(u(l2+108)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = bh
	A = 116
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l2+A)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+A)), 0, 4))) = am
p:
	l = c + 120
	aq = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 131, 1))))
	if aq < 0 {
		goto q
	}
	bi = *J(p.Add(a, base.MemoryEA(m, v(u(l2+120)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = bi
	C = 128
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l2+C)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+C)), 0, 4))) = ar
r:
	n = c + 132
	av = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 143, 1))))
	if av < 0 {
		goto s
	}
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(l2+132)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = bj
	D = 140
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l2+D)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+D)), 0, 4))) = aw
t:
	o = c + 144
	aA = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 155, 1))))
	if aA < 0 {
		goto u
	}
	bk = *J(p.Add(a, base.MemoryEA(m, v(u(l2+144)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = bk
	E = 152
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l2+E)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+E)), 0, 4))) = aB
v:
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(c+172)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(c+164)), 0, 8))) = q
	bl = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 184, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 8))) = bl
	bm = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 192, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 8))) = bm
	bn = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 200, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 8))) = bn
	bo = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 208, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 208, 8))) = bo
	s = 156
	t = c + s
	Fn46229(m, t, l2+s, c)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto w
	}
	return c
b:
	return 0
c:
	a3 = i(m.ExcTag)
	bw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = w
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(w+-24)), 0, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+a4)), 0, 4))) = a5
	a6 = *I(p.Add(a, u(c)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6+-20)), 0, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+a7)), 0, 4))) = a8
	a9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < a9 {
		goto x
	}
	ba = *I(p.Add(a, v(u(c))+16))
	Fn9058(m, ba)
	a = m.M
x:
	{
		m.ExcTag = u(a3)
		m.ExcVals[0] = v(bw)
		m.ExcPending = 1
	}
	goto b
i:
	Y = *I(p.Add(a, v(u(l2))+72))
	Z = *I(p.Add(a, v(u(l2))+76))
	Fn16351(m, f, Y, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	goto j
d:
	a0 = i(m.ExcTag)
	bv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	a1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 83, 1))))
	if -1 < a1 {
		goto y
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn9058(m, a2)
	a = m.M
y:
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(bv)
		m.ExcPending = 1
	}
	goto c
k:
	ad = *I(p.Add(a, v(u(l2))+84))
	ae = *I(p.Add(a, v(u(l2))+88))
	Fn16351(m, g, ad, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto d
	}
	goto l
e:
	aX = i(m.ExcTag)
	bu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	aY = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 95, 1))))
	if -1 < aY {
		goto z
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn9058(m, aZ)
	a = m.M
z:
	{
		m.ExcTag = u(aX)
		m.ExcVals[0] = v(bu)
		m.ExcPending = 1
	}
	goto d
m:
	ai = *I(p.Add(a, v(u(l2))+96))
	aj = *I(p.Add(a, v(u(l2))+100))
	Fn16351(m, h, ai, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto e
	}
	goto n
f:
	aU = i(m.ExcTag)
	bt = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	aV = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 107, 1))))
	if -1 < aV {
		goto A
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn9058(m, aW)
	a = m.M
A:
	{
		m.ExcTag = u(aU)
		m.ExcVals[0] = v(bt)
		m.ExcPending = 1
	}
	goto e
o:
	an = *I(p.Add(a, v(u(l2))+108))
	ao = *I(p.Add(a, v(u(l2))+112))
	Fn16351(m, k, an, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto f
	}
	goto p
g:
	aR = i(m.ExcTag)
	bs = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	aS = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 119, 1))))
	if -1 < aS {
		goto B
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	Fn9058(m, aT)
	a = m.M
B:
	{
		m.ExcTag = u(aR)
		m.ExcVals[0] = v(bs)
		m.ExcPending = 1
	}
	goto f
q:
	as = *I(p.Add(a, v(u(l2))+120))
	at = *I(p.Add(a, v(u(l2))+124))
	Fn16351(m, l, as, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto g
	}
	goto r
h:
	aO = i(m.ExcTag)
	br = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	aP = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 131, 1))))
	if -1 < aP {
		goto C
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Fn9058(m, aQ)
	a = m.M
C:
	{
		m.ExcTag = u(aO)
		m.ExcVals[0] = v(br)
		m.ExcPending = 1
	}
	goto g
s:
	ax = *I(p.Add(a, v(u(l2))+132))
	ay = *I(p.Add(a, v(u(l2))+136))
	Fn16351(m, n, ax, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto h
	}
	goto t
a:
	aL = i(m.ExcTag)
	bq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 143, 1))))
	if -1 < aM {
		goto D
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	Fn9058(m, aN)
	a = m.M
D:
	{
		m.ExcTag = u(aL)
		m.ExcVals[0] = v(bq)
		m.ExcPending = 1
	}
	goto h
u:
	aC = *I(p.Add(a, v(u(l2))+144))
	aD = *I(p.Add(a, v(u(l2))+148))
	Fn16351(m, o, aC, aD)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto v
w:
	aG = i(m.ExcTag)
	bp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	aH = Fn50474(m, t)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 155, 1))))
	if -1 < aJ {
		goto E
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Fn9058(m, aK)
	a = m.M
E:
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(bp)
		m.ExcPending = 1
	}
	goto a
}
func Fn54525(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, S, e, w, T, U, V, W, X, n, x, Y, c, Z, aa, ab i
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, g, ap, o i
	var q, aq, ar, y, k, f, z, A, d, as, at, au, av, aw, ax, ay i
	var az, aA, aB, aC, aD, aE, aF, aG, aH, j, aI, C, D, aJ, E, aK i
	var aL, aM, r, F, aN, s, G, J, l, K, t, L, aO, aP, N, O i
	var P, Q, aQ, aR i
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	S = 255
	*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))) = b(S)
	e = *I(p.Add(a, u(l1)))
	w = e + 1
	*I(p.Add(a, u(l1))) = w
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	switch T + 3 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	}
	x = e + 3
	*I(p.Add(a, u(l1))) = x
	Y = *I(p.Add(a, u(l0)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 12, 4)))
	if 127 < u(c) {
		goto f
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(c)
	g = 1
a:
	ap = *I(p.Add(a, u(l1)))
	o = ap + g
	*I(p.Add(a, u(l1))) = o
	q = *I(p.Add(a, u(l0)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	if aq != 0 {
		goto g
	}
	l = 0
	K = q
	t = o
h:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 20, 4)))
	if L == 0 {
		O = t
		goto i
	}
	if l == 0 {
		goto j
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	base.MemoryCopy(m, t, aO, l)
j:
	aP = *I(p.Add(a, u(l1)))
	N = aP + l
	*I(p.Add(a, u(l1))) = N
	O = N
i:
	P = O - w
	Q = 8
	aQ = P<<(uint(Q)%32) | i(u(P&65280)>>(uint(Q)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 2))) = h(aQ)
	aR = *I(p.Add(a, u(l1)))
	return aR
c:
	*I(p.Add(a, u(l1))) = n
	return n
d:
	W = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 2))) = h(W)
	X = *I(p.Add(a, u(l1)))
	n = X + 2
	goto c
e:
	U = 256
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 2))) = h(U)
	V = *I(p.Add(a, u(l1)))
	n = V + 2
	goto c
f:
	if !(16383 < u(c)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))) = b(c)
		Z = i(u(c)>>8) | 128
		*B(p.Add(a, v(u(e))+3)) = b(Z)
		g = 2
		goto a
	}
	if !(2097151 < u(c)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 5, 1))) = b(c)
		aa = i(u(c) >> 8)
		*B(p.Add(a, v(u(e))+4)) = b(aa)
		ab = i(u(c)>>16) | 192
		*B(p.Add(a, v(u(e))+3)) = b(ab)
		g = 3
		goto a
	}
	if !(268435455 < u(c)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 6, 1))) = b(c)
		ac = i(u(c) >> 8)
		*B(p.Add(a, v(u(e))+5)) = b(ac)
		ad = i(u(c) >> 16)
		*B(p.Add(a, v(u(e))+4)) = b(ad)
		ae = i(u(c)>>24) | 224
		*B(p.Add(a, v(u(e))+3)) = b(ae)
		g = 4
		goto a
	}
	if !(u(c) < 4294966272) {
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))) = b(c)
		af = i(u(c)>>8) & 251
		*B(p.Add(a, v(u(e))+3)) = b(af)
		g = 2
		goto a
	}
	if !(u(c) < 4294836224) {
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 5, 1))) = b(c)
		ag = i(u(c) >> 8)
		*B(p.Add(a, v(u(e))+4)) = b(ag)
		ah = i(u(c)>>16) & 253
		*B(p.Add(a, v(u(e))+3)) = b(ah)
		g = 3
		goto a
	}
	if !(u(c) < 4278190080) {
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 6, 1))) = b(c)
		ai = 254
		*B(p.Add(a, v(u(e))+3)) = b(ai)
		aj = i(u(c) >> 8)
		*B(p.Add(a, v(u(e))+5)) = b(aj)
		ak = i(u(c) >> 16)
		*B(p.Add(a, v(u(e))+4)) = b(ak)
		g = 4
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 7, 1))) = b(c)
	al = 240
	*B(p.Add(a, v(u(e))+3)) = b(al)
	am = i(u(c) >> 8)
	*B(p.Add(a, v(u(e))+6)) = b(am)
	an = i(u(c) >> 16)
	*B(p.Add(a, v(u(e))+5)) = b(an)
	ao = i(u(c) >> 24)
	*B(p.Add(a, v(u(e))+4)) = b(ao)
	g = 5
	goto a
g:
	ar = *I(p.Add(a, v(u(q))+4))
	y = 0
	k = y
	f = o
	z = ar
	A = y
k:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(z+k)), 0, 4)))
	if 127 < u(d) {
		goto l
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(d)
	j = 1
b:
	aI = *I(p.Add(a, u(l1)))
	C = aI + j
	*I(p.Add(a, u(l1))) = C
	D = *I(p.Add(a, u(l0)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(aJ+k)), 0, 4)))
	if E == 0 {
		goto m
	}
	aK = *I(p.Add(a, u(D)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK+k)), 0, 4)))
	base.MemoryCopy(m, C, aL, E)
m:
	aM = *I(p.Add(a, u(l1)))
	r = *I(p.Add(a, u(l0)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(F+k)), 0, 4)))
	s = aM + aN
	*I(p.Add(a, u(l1))) = s
	G = A + 1
	J = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	if u(G) < u(J) {
		k = k + 4
		f = s
		z = F
		A = G
		goto k
	}
	l = i(u(J+7) >> 3)
	K = r
	t = s
	goto h
l:
	if !(16383 < u(d)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))) = b(d)
		as = i(u(d)>>8) | 128
		*B(p.Add(a, u(f))) = b(as)
		j = 2
		goto b
	}
	if !(2097151 < u(d)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))) = b(d)
		at = i(u(d) >> 8)
		*B(p.Add(a, v(u(f))+1)) = b(at)
		au = i(u(d)>>16) | 192
		*B(p.Add(a, u(f))) = b(au)
		j = 3
		goto b
	}
	if !(268435455 < u(d)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(f)), 3, 1))) = b(d)
		av = i(u(d) >> 8)
		*B(p.Add(a, v(u(f))+2)) = b(av)
		aw = i(u(d) >> 16)
		*B(p.Add(a, v(u(f))+1)) = b(aw)
		ax = i(u(d)>>24) | 224
		*B(p.Add(a, u(f))) = b(ax)
		j = 4
		goto b
	}
	if !(u(d) < 4294966272) {
		*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))) = b(d)
		ay = i(u(d)>>8) & 251
		*B(p.Add(a, u(f))) = b(ay)
		j = 2
		goto b
	}
	if !(u(d) < 4294836224) {
		*B(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))) = b(d)
		az = i(u(d) >> 8)
		*B(p.Add(a, v(u(f))+1)) = b(az)
		aA = i(u(d)>>16) & 253
		*B(p.Add(a, u(f))) = b(aA)
		j = 3
		goto b
	}
	if !(u(d) < 4278190080) {
		*B(p.Add(a, base.MemoryEA(m, v(u(f)), 3, 1))) = b(d)
		aB = 254
		*B(p.Add(a, u(f))) = b(aB)
		aC = i(u(d) >> 8)
		*B(p.Add(a, v(u(f))+2)) = b(aC)
		aD = i(u(d) >> 16)
		*B(p.Add(a, v(u(f))+1)) = b(aD)
		j = 4
		goto b
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 1))) = b(d)
	aE = 240
	*B(p.Add(a, u(f))) = b(aE)
	aF = i(u(d) >> 8)
	*B(p.Add(a, v(u(f))+3)) = b(aF)
	aG = i(u(d) >> 16)
	*B(p.Add(a, v(u(f))+2)) = b(aG)
	aH = i(u(d) >> 24)
	*B(p.Add(a, v(u(f))+1)) = b(aH)
	j = 5
	goto b
}
func Fn54526(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, n, t, F, G, J, K, L, e, o, ag, ah, ai, aj, ak, al i
	var w, N, O, P, am, an, ao, ap, aq, ar, Q, d, k, A, R, C i
	var as, at, D, E, f, T, au, x, c, V, g, q, av, aw, ax, ay i
	var az, aA, y, W, X, Y, aB, aC, aD, aE, aF, aG, Z, h, l, aH i
	var aa, aI, ab, ac, r, aJ, s, ad, ae, aK, z, aL i
	var aM j
	af = m.G0
	n = af - 16
	m.G0 = n
	t = l0 + 3
	F = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 2))))
	G = 8
	J = (F<<(uint(G)%32) | i(u(F)>>(uint(G)%32))) & 65535
	switch J {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	o = e & 255
	if e < 0 {
		goto h
	}
	d = o
	k = 1
a:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 40, 4)))
	aM = j(*U(p.Add(a, v(u(A))+28)))
	if v(base.I64_extend_i32_u(R)+24) <= v(aM) {
		D = A
		E = R
		goto e
	}
	C = Fn59052(m, l2, 24)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto c
	}
	if C != 0 {
		goto i
	}
	f = 0
j:
	T = t + k
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = -4
	*I(p.Add(a, u(l1))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = d
	Fn54522(m, f, d, 0, l2)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto c
	}
	if d == 0 {
		r = T
		goto k
	}
	x = 0
	c = T
	V = d
l:
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	q = g & 255
	if g < 0 {
		goto m
	}
	h = q
	l = 1
b:
	aH = *I(p.Add(a, u(f)))
	aa = c + l
	*I(p.Add(a, base.MemoryEA(m, v(u(aH+x)), 0, 4))) = aa
	aI = *I(p.Add(a, v(u(f))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(aI+x)), 0, 4))) = h
	ab = aa + h
	ac = V + -1
	if ac != 0 {
		x = x + 4
		c = ab
		V = ac
		goto l
	}
	r = ab
k:
	if u(l0+1+J) <= u(r) {
		z = r
		goto d
	}
	Fn54523(m, f, l2, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto c
	}
	s = i(u(d+7) >> 3)
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = s
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 4, 4)))
	*I(p.Add(a, v(u(n))+8)) = ae
	if s != ae {
		goto n
	}
	if s == 0 {
		goto o
	}
	aK = *I(p.Add(a, u(ad)))
	base.MemoryCopy(m, aK, r, s)
o:
	z = r + s
d:
	m.G0 = n + 16
	return z
n:
	Fn54527(m, 1447980, n+12, 1020433, 1466531, n+8, 518523, 1067)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = -3
	L = 0
	*B(p.Add(a, v(u(l1))+4)) = b(L)
	*I(p.Add(a, u(l1))) = L
	z = t
	goto d
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = -1
	K = 0
	*B(p.Add(a, v(u(l1))+4)) = b(K)
	*I(p.Add(a, u(l1))) = K
	z = t
	goto d
h:
	if !(4294967231 < u(e)) {
		ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
		d = o<<8&16128 | ag
		k = 2
		goto a
	}
	if !(4294967263 < u(e)) {
		ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
		ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 5, 1))))
		d = ah<<8 | o<<16&2031616 | ai
		k = 3
		goto a
	}
	if 4294967279 < u(e) {
		goto p
	}
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 5, 1))))
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6, 1))))
	Q = aj<<16 | o<<24&251658240 | ak<<8 | al
q:
	d = Q
	k = 4
	goto a
p:
	if !(4294967287 < u(e)) {
		w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		N = 24
		O = 65280
		P = 8
		d = w<<(uint(N)%32) | w&O<<(uint(P)%32) | (i(u(w)>>(uint(P)%32))&O | i(u(w)>>(uint(N)%32)))
		k = 5
		goto a
	}
	if !(4294967291 < u(e)) {
		am = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
		d = o<<8 | am | -1024
		k = 2
		goto a
	}
	if !(4294967293 < u(e)) {
		an = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
		ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 5, 1))))
		d = o<<16 | an<<8 | ao | -131072
		k = 3
		goto a
	}
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 5, 1))))
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6, 1))))
	Q = ap<<16 | aq<<8 | ar | -16777216
	goto q
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 40, 4))) = E + 24
	f = D + E
	goto j
i:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 40, 4)))
	D = C
	E = at
	goto e
c:
	return 0
m:
	if !(4294967231 < u(g)) {
		av = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
		h = q<<8&16128 | av
		l = 2
		goto b
	}
	if !(4294967263 < u(g)) {
		aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
		ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
		h = aw<<8 | q<<16&2031616 | ax
		l = 3
		goto b
	}
	if 4294967279 < u(g) {
		goto r
	}
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
	Z = ay<<16 | q<<24&251658240 | az<<8 | aA
s:
	h = Z
	l = 4
	goto b
r:
	if !(4294967287 < u(g)) {
		y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 4)))
		W = 24
		X = 65280
		Y = 8
		h = y<<(uint(W)%32) | y&X<<(uint(Y)%32) | (i(u(y)>>(uint(Y)%32))&X | i(u(y)>>(uint(W)%32)))
		l = 5
		goto b
	}
	if !(4294967291 < u(g)) {
		aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
		h = q<<8 | aB | -1024
		l = 2
		goto b
	}
	if !(4294967293 < u(g)) {
		aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
		aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
		h = q<<16 | aC<<8 | aD | -131072
		l = 3
		goto b
	}
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
	Z = aE<<16 | aF<<8 | aG | -16777216
	goto s
}
func Fn55096(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, aB, b, V, aC, W, X, K, L, q, r, aD, s, aE, N, aF i
	var aG, Y, Z, e, f, g, aa, t, w, aH, O, ab, ac, ad, ae, x i
	var aI, aJ, P, h, aK, af, ag, Q, R, y, A, ah, aL, C, ai, D i
	var aj, aM, k, aN, aO, aP, ak, aQ, aR, aS, aT, aU, aV, al, aW, aX i
	var aY, am, S, l, an, aZ, E, a0, F, ao, ap, a1, a2, a3, aq, a4 i
	var a5, ar, T, as, a6, a7, at, n, a8, a9, ba i
	var bb, c, d, au, av, aw, ax, ay, az, aA, o, bc, z, G, bd, be j
	var bf, bg, bh, bi, U, bj, bk, bl j
	_, _ = a6, a9
	H = 0
	aB = m.G0
	b = aB - 48
	m.G0 = b
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 120, 4)))
	W = aC + -1
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	if v(bb) < 16384 {
		C = V
		ai = H
		goto i
	}
	X = 0
	K = X
	c = -1
	L = X
	q = H
	r = H
j:
	aD = *I(p.Add(a, u(l1)))
	s = aD + K
	d = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 8)))
	au = 56
	av = 65280
	aw = 40
	ax = 16711680
	ay = 24
	az = 4278190080
	aA = 8
	o = d<<(uint(au)%64) | d&av<<(uint(aw)%64) | (d&ax<<(uint(ay)%64) | d&az<<(uint(aA)%64)) | (j(v(d)>>(uint(aA)%64))&az | j(v(d)>>(uint(ay)%64))&ax | (j(v(d)>>(uint(aw)%64))&av | j(v(d)>>(uint(au)%64))))
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+1)), 0, 1))))
	switch aE {
	case 0:
		goto k
	case 1:
		goto l
	default:
		N = -1
	}
e:
	if N != W {
		G = c
		y = q
		A = r
		goto d
	}
	aF = Fn55021(m, s)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		G = c
		y = q
		A = r
		goto d
	}
	switch L {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	default:
		z = c
		e = q
		f = r
	}
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 116, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 120, 4)))
	if u(aa) <= u(g) {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4))) = s
	*J(p.Add(a, v(u(g))+8)) = o
	*I(p.Add(a, v(u(g))+4)) = e
	*I(p.Add(a, u(g))) = f
	R = g + 24
f:
	*I(p.Add(a, v(u(l1))+116)) = R
	G = z
	y = e
	A = f
d:
	bd = *J(p.Add(a, v(u(l1))+8))
	ah = L + 1
	if v(base.I64_extend_i32_u(ah)) < v(j(v(bd)>>14)) {
		K = K + 16384
		c = G
		L = ah
		q = y
		r = A
		goto j
	}
	aL = *I(p.Add(a, u(l0)))
	C = aL
	ai = y
i:
	D = C + 88
	be = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 32, 8)))
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 72, 8)))
	aj = Fn55069(m, D, 0, be, W, 0, bf)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aj != 10 {
		at = aj
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 11159076
	*I(p.Add(a, v(u(b))+8)) = 23331
	*I(p.Add(a, u(b))) = D
	k = Fn55098(m, b+16, b)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto r
	}
	aV = *I(p.Add(a, v(u(b))+12))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 4, 4)))
	if al == 0 {
		goto s
	}
	aW = *I(p.Add(a, u(b)))
	m.T0[al].(func(*base.Module, i))(m, aW)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto t
	}
s:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 116, 4)))
	S = *I(p.Add(a, v(u(l1))+112))
	if am != S {
		goto u
	}
	as = 10
v:
	a6 = Fn55100(m, k)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		n = k
		goto b
	}
	at = as
q:
	m.G0 = b + 48
	return at
b:
	a8 = i(m.ExcTag)
	bl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a9 = Fn55100(m, n)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	{
		m.ExcTag = u(a8)
		m.ExcVals[0] = v(bl)
		m.ExcPending = 1
	}
a:
	return 0
w:
	Fn55099(m)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn9770(m)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bc = base.I64_div_u_s(o, j(2043))
	N = base.I32_wrap_i64(bc)
	goto e
k:
	N = base.I32_wrap_i64(o)
	goto e
m:
	Z = 0
	z = c
	e = Z
	f = Z
	goto c
o:
	Y = 1
	if c != -1 {
		goto z
	}
	z = c
	e = Y
	f = 1
	goto c
n:
	z = o
	e = 0
	f = 1
	goto c
z:
	if v(c) < v(o) {
		z = c
		e = Y
		f = 1
		goto c
	}
	G = c
	y = q
	A = r
	goto d
p:
	t = *I(p.Add(a, v(u(l1))+112))
	w = g - t
	aH = base.I32_div_s(w, i(24))
	O = aH + 1
	if 178956971 <= u(O) {
		goto w
	}
	ab = aa - t
	ac = base.I32_div_s(ab, i(24))
	ad = ac << 1
	if u(O) < u(ad) {
		goto A
	}
	ae = O
B:
	if u(ac) < 89478485 {
		goto C
	}
	x = 178956970
D:
	if x != 0 {
		goto E
	}
	P = 0
F:
	h = P + w
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4))) = s
	*J(p.Add(a, v(u(h))+8)) = o
	*I(p.Add(a, v(u(h))+4)) = e
	*I(p.Add(a, u(h))) = f
	aK = base.I32_div_s(w, i(-24))
	af = h + aK*24
	if w == 0 {
		goto G
	}
	base.MemoryCopy(m, af, t, w)
G:
	ag = 24
	*I(p.Add(a, v(u(l1))+120)) = P + x*ag
	Q = h + ag
	*I(p.Add(a, v(u(l1))+116)) = Q
	*I(p.Add(a, v(u(l1))+112)) = af
	if t == 0 {
		R = Q
		goto f
	}
	Fn9018(m, t, ab)
	a = m.M
	R = Q
	goto f
E:
	if 178956971 <= u(x) {
		goto x
	}
	aI = Fn9012(m, x*24)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	P = aI
	goto F
A:
	ae = ad
	goto B
C:
	x = ae
	goto D
r:
	aO = i(m.ExcTag)
	bg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 4, 4)))
	if ak == 0 {
		goto H
	}
	aQ = *I(p.Add(a, u(b)))
	m.T0[ak].(func(*base.Module, i))(m, aQ)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto I
	}
H:
	{
		m.ExcTag = u(aO)
		m.ExcVals[0] = v(bg)
		m.ExcPending = 1
	}
	goto a
I:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		n = ai
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	goto a
t:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		n = k
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	l = am - S
	an = base.I32_div_s(l, i(24))
	if u(an) < 178956971 {
		goto J
	}
	Fn55099(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		n = k
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	E = Fn9012(m, l)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		n = k
		goto b
	}
	if l == 0 {
		goto K
	}
	base.MemoryCopy(m, E, S, l)
K:
	F = E + 16
	ao = an
L:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 1, 1))))
	if a1 != 1 {
		U = 0
		goto M
	}
	bh = *J(p.Add(a, base.MemoryEA(m, v(u(F+-8)), 0, 8)))
	bi = base.I64_rem_u_s(bh, j(2043))
	U = bi<<14 + 16384
M:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	Fn57606(m, b+32, a2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto g
	}
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
	if v(bj) < v(U) {
		T = 10
		goto h
	}
	aq = Fn54980(m, D, 0, ap, base.I32_wrap_i64(U), 16384)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto g
	}
	if aq != 10 {
		T = aq
		goto h
	}
	ar = ao + -1
	if ar != 0 {
		F = F + 24
		ao = ar
		goto L
	}
	T = 10
h:
	Fn9018(m, E, l)
	a = m.M
	as = T
	goto v
g:
	a5 = i(m.ExcTag)
	bk = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, E, l)
	a = m.M
	{
		m.ExcTag = u(a5)
		m.ExcVals[0] = v(bk)
		m.ExcPending = 1
	}
	n = k
	goto b
}
func Fn55395(m *base.Module, l0 int32) int32 {
	a := m.M
	var K, c, L, N, o, g, d, O, t, P, Q, h, R, S, T, V i
	var w, x, W, X, y, z, q, k, Y, Z, aa, ab, ac, ad, ae, A i
	var l, af, ag, C, ah, D, ai, aj, f, ak, E, al, am, an, ao, ap i
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, F, aB, aC, aD, aE i
	var aF, aG, aH, aI, aJ, r, aK, aL, aM, aN, aO, aP, aQ, n, aR, aS i
	var aT, G, H, aU, aV, aW, aX i
	var e, s, aY, aZ, a0, a1, a2 j
	_, _, _, _, _, _ = ao, as, aw, az, aC, aH
	K = m.G0
	c = K - 192
	m.G0 = c
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if L == 0 {
		goto k
	}
	Fn58989(m, 204048, 509443, 290)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	o = *I(p.Add(a, u(l0)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 132, 4)))
	d = Fn9055(m, 80)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if d != 0 {
		goto l
	}
	t = Fn9036(m, 4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = 9706628
	Fn9040(m, t, 9706744, 3542)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
l:
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d+44)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d+49)), 0, 8))) = e
	*I(p.Add(a, u(d))) = o
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 1))) = b(h)
	*I(p.Add(a, v(u(d))+60)) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 68, 4))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 76, 4))) = h
	R = base.B2i32(u(g) < 2)
	*B(p.Add(a, v(u(d))+4)) = b(R)
	S = *I(p.Add(a, v(u(o))+132))
	*I(p.Add(a, v(u(d))+72)) = S
	if u(g) < 2 {
		goto m
	}
	T = Fn57687(m, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto g
	}
	w = 0
	*B(p.Add(a, v(u(d))+64)) = b(w)
	*I(p.Add(a, v(u(d))+60)) = w
	*I(p.Add(a, v(u(d))+68)) = T
	x = d + 36
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(d+44)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(d+49)), 0, 8))) = s
	Fn53123(m, x, 93, 509443, 251)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto g
	}
m:
	*I(p.Add(a, v(u(l0))+16)) = d
	y = *I(p.Add(a, v(u(l0))+4))
	z = *I(p.Add(a, v(u(l0))+8))
	if y == z {
		goto h
	}
	q = y
n:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	Y = base.AtomicLoad32_8u(m, k, i(4))
	if Y == 1 {
		goto o
	}
	Fn58989(m, 1000189, 509443, 302)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto c
f:
	return 0
g:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 4))) = 0
	*J(p.Add(a, v(u(c))+168)) = 0
	if u(g) < 2 {
		goto d
	}
	l = 1
p:
	af = *I(p.Add(a, u(l0)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 132, 4)))
	if u(ag) <= u(l) {
		goto d
	}
	C = Fn9012(m, 4)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	D = Fn8057(m, C)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4))) = D
	f = Fn9012(m, 12)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = l
	*I(p.Add(a, v(u(f))+4)) = l0
	*I(p.Add(a, u(f))) = D
	*I(p.Add(a, v(u(c))+184)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 188, 4))) = f
	E = Fn9533(m, c+164, 0, 23405, f)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto i
	}
	if E == 0 {
		goto r
	}
	Fn8001(m, E, 476932)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto i
	}
	goto c
o:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 33, 1))))
	if ab&16 != 0 {
		goto s
	}
	Fn55332(m, k)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4))) = -1
	*I(p.Add(a, v(u(c))+168)) = k
	ad = *I(p.Add(a, v(u(l0))+16))
	Fn55393(m, ad, c+168)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
s:
	A = q + 4
	if A != z {
		q = A
		goto n
	}
	goto h
d:
	aJ = *I(p.Add(a, v(u(l0))+16))
	r = Fn55399(m, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if u(g) < 2 {
		goto j
	}
	if r == 10 {
		goto t
	}
	aL = *I(p.Add(a, v(u(l0))+16))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 68, 4)))
	Fn57688(m, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto u
	}
t:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4)))
	aQ = *I(p.Add(a, v(u(c))+168))
	n = aQ
v:
	if n == aP {
		goto j
	}
	Fn8049(m, n)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	n = n + 4
	goto v
w:
	aH = Fn8048(m, c+164)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	l = l + 1
	goto p
b:
	ay = i(m.ExcTag)
	a2 = j(m.ExcVals[0])
	m.ExcPending = 0
	if ay == 0 {
		goto x
	}
	m.ExcPending = 1
	goto a
q:
	aj = i(m.ExcTag)
	aY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, C, 4)
	a = m.M
	{
		m.ExcTag = u(aj)
		m.ExcVals[0] = v(aY)
		m.ExcPending = 1
	}
	goto b
r:
	*I(p.Add(a, v(u(c))+188)) = 0
	as = Fn55397(m, c+188)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	Fn55227(m, c+168, c+164)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto y
	}
	goto w
e:
	aq = i(m.ExcTag)
	a0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn53170(m, c+184, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(a0)
		m.ExcPending = 1
	}
	goto b
i:
	an = i(m.ExcTag)
	aZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ao = Fn55397(m, c+188)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto e
	}
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(aZ)
		m.ExcPending = 1
	}
	goto e
y:
	av = i(m.ExcTag)
	a1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aw = Fn8048(m, c+164)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(a1)
		m.ExcPending = 1
	}
	goto b
x:
	m.G0 = c
	az = Fn9042(m, i(a2))
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	F = Fn52838(m, c+12, 2, 13778)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = 11150336
	aC = Fn59015(m, F)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	Fn55398(m, aE)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto d
j:
	if r != 10 {
		G = r
		goto z
	}
	aS = *I(p.Add(a, u(l0)))
	aT = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, aS, i(0), 4)))))
	G = aT
z:
	H = *I(p.Add(a, v(u(l0))+16))
	if H == 0 {
		goto A
	}
	aU = Fn55386(m, H)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn9058(m, aU)
	a = m.M
A:
	*I(p.Add(a, v(u(l0))+16)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 188, 4))) = c + 168
	Fn55215(m, c+188)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.G0 = c + 192
	return G
u:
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
}
func Fn55458(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, ap, c, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, K i
	var f, aC, L, aD, aE, aF, aG, N, n, g, O, P, z, Q, aH, A i
	var R, aI, e, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV i
	var aW, aX, aY, d, aZ, a0, o, a1, T, a2, U, a3, a4, q, a5, a6 i
	var r, a7, V, a8, W, a9, ba, bb, bc, bd, be, bf, bg, X, Y, C i
	var bh, bi, bj, Z, bk, bl, bm, bn, bo, aa, bp, bq, br, bs, s, bt i
	var bu, t, bv, ab, bw, ac, bx, by, bz, bA, bB, bC, bD, bE, bF, bG i
	var bH, bI, bJ, bK, bL, bM, ad, w, h, ae, af, D, ag, bN, E, ah i
	var bO, bP, bQ, F, bR, bS, bT, ai, x, l, aj, ak, G, al, bU, H i
	var am, bV, an i
	var bW, bX, bY, bZ, b0, ao, b1, b2, b3, b4 j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = aD, a1, a3, a7, a9, bc, bh, bl, br, bv, bx, bA, bF, bP
	y = 0
	ap = m.G0
	c = ap - 192
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = y
	aq = *I(p.Add(a, base.MemoryEA(m, 0, 18405552, 4)))
	if aq == y {
		an = y
		goto g
	}
	ar = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if ar < 0 {
		goto h
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = as
	bW = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = bW
i:
	aw = Fn9646(m, c+20, 9359917)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto j
	}
	K = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4))) = K
	*J(p.Add(a, v(u(c))+176)) = 0
	*B(p.Add(a, v(u(c))+168)) = b(K)
	*I(p.Add(a, v(u(c))+164)) = c + 176
	f = Fn9012(m, 24)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto e
	}
	*I(p.Add(a, v(u(c))+180)) = f
	*I(p.Add(a, v(u(c))+176)) = f
	L = f + 24
	*I(p.Add(a, v(u(c))+184)) = L
	aD = Fn16108(m, f, c+8)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto k
	}
	*I(p.Add(a, v(u(c))+180)) = L
	aP = i(*S(p.Add(a, v(u(c))+31)))
	if 0 <= aP {
		goto l
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	aR = *I(p.Add(a, v(u(c))+28))
	Fn9018(m, aQ, aR&2147483647)
	a = m.M
l:
	aS = i(*S(p.Add(a, v(u(c))+19)))
	if -1 < aS {
		goto m
	}
	aT = *I(p.Add(a, v(u(c))+8))
	aU = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, aT, aU&2147483647)
	a = m.M
m:
	aV = *I(p.Add(a, k[46]))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 16, 4)))
	aX = m.T0[aW].(func(*base.Module, i, i) i)(m, l0, c+176)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto d
	}
	d = Fn9646(m, c+164, 1540844)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto d
	}
	a0 = *I(p.Add(a, u(l1)))
	o = i(*S(p.Add(a, v(u(l1))+11)))
	a1 = base.B2i32(o < 0)
	if o < 0 {
		goto n
	}
	T = l1
o:
	a2 = *I(p.Add(a, v(u(l1))+4))
	if o < 0 {
		goto p
	}
	U = o
q:
	a3 = Fn7953(m, d, T, U)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if aX == 0 {
		goto r
	}
	q = Fn52838(m, c+8, 1, 11974)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = 11150416
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	a7 = base.B2i32(r < 0)
	if r < 0 {
		goto s
	}
	V = d
t:
	a8 = *I(p.Add(a, v(u(d))+4))
	if r < 0 {
		goto u
	}
	W = r
v:
	a9 = Fn9639(m, q+4, V, W)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto w
	}
	bP = Fn59015(m, q)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	F = 0
f:
	bR = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < bR {
		goto x
	}
	bS = *I(p.Add(a, u(d)))
	bT = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, bS, bT&2147483647)
	a = m.M
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = c + 176
	ai = c + 8
	x = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if l == 0 {
		goto y
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if l == aj {
		H = l
		am = x
		goto z
	}
	ak = aj
A:
	G = ak + -24
	Fn16124(m, G)
	a = m.M
	if G != l {
		ak = G
		goto A
	}
	al = *I(p.Add(a, u(ai)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	H = bU
	am = al
z:
	*I(p.Add(a, v(u(x))+4)) = l
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 8, 4)))
	Fn9018(m, H, bV-H)
	a = m.M
y:
	an = F
g:
	m.G0 = c + 192
	return an
h:
	at = *I(p.Add(a, u(l1)))
	au = *I(p.Add(a, v(u(l1))+4))
	Fn7948(m, c+8, at, au)
	a = m.M
	av = m.ExcPending
	if av == 0 {
		goto i
	}
b:
	return 0
j:
	ay = i(m.ExcTag)
	bX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < az {
		goto B
	}
	aA = *I(p.Add(a, v(u(c))+8))
	aB = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, aA, aB&2147483647)
	a = m.M
B:
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(bX)
		m.ExcPending = 1
	}
	goto b
e:
	aG = i(m.ExcTag)
	bZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	N = c + 164
	n = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if g == 0 {
		goto C
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if g == O {
		A = g
		R = n
		goto D
	}
	P = O
E:
	z = P + -24
	Fn16124(m, z)
	a = m.M
	if z != g {
		P = z
		goto E
	}
	Q = *I(p.Add(a, u(N)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	A = aH
	R = Q
D:
	*I(p.Add(a, v(u(n))+4)) = g
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	Fn9018(m, A, aI-A)
	a = m.M
C:
	e = c + 8
	aJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 23, 1))))
	if -1 < aJ {
		goto F
	}
	aK = *I(p.Add(a, v(u(e))+12))
	aL = *I(p.Add(a, v(u(e))+20))
	Fn9018(m, aK, aL&2147483647)
	a = m.M
F:
	aM = i(*S(p.Add(a, v(u(e))+11)))
	if -1 < aM {
		goto G
	}
	aN = *I(p.Add(a, u(e)))
	aO = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, aN, aO&2147483647)
	a = m.M
G:
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(bZ)
		m.ExcPending = 1
	}
	goto b
k:
	aF = i(m.ExcTag)
	bY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 4))) = f
	{
		m.ExcTag = u(aF)
		m.ExcVals[0] = v(bY)
		m.ExcPending = 1
	}
	goto e
H:
	*I(p.Add(a, u(l2))) = bf
	F = 1
	goto f
d:
	bM = i(m.ExcTag)
	b4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 188, 4))) = c + 176
	ad = c + 188
	w = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if h == 0 {
		goto I
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if h == ae {
		E = h
		ah = w
		goto J
	}
	af = ae
K:
	D = af + -24
	Fn16124(m, D)
	a = m.M
	if D != h {
		af = D
		goto K
	}
	ag = *I(p.Add(a, u(ad)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	E = bN
	ah = ag
J:
	*I(p.Add(a, v(u(w))+4)) = h
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	Fn9018(m, E, bO-E)
	a = m.M
I:
	{
		m.ExcTag = u(bM)
		m.ExcVals[0] = v(b4)
		m.ExcPending = 1
	}
	goto b
a:
	bI = i(m.ExcTag)
	b3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < bJ {
		goto L
	}
	bK = *I(p.Add(a, u(d)))
	bL = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, bK, bL&2147483647)
	a = m.M
L:
	{
		m.ExcTag = u(bI)
		m.ExcVals[0] = v(b3)
		m.ExcPending = 1
	}
	goto d
n:
	T = a0
	goto o
p:
	U = a2
	goto q
r:
	be = *I(p.Add(a, v(u(c))+176))
	bf = Fn7975(m, be+12, 0, 10)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto M
	}
	goto H
w:
	bb = i(m.ExcTag)
	b0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bc = Fn59015(m, q)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	{
		m.ExcTag = u(bb)
		m.ExcVals[0] = v(b0)
		m.ExcPending = 1
	}
	goto a
s:
	V = a6
	goto t
u:
	W = a8
	goto v
M:
	X = i(m.ExcTag)
	ao = j(m.ExcVals[0])
	m.ExcPending = 0
	if X != 0 {
		m.ExcPending = 1
		goto a
	}
	Y = i(ao)
	m.G0 = c
	C = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = 11162200
	*I(p.Add(a, u(C))) = 0
	bh = Fn9026(m, Y)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	if bj != 1 {
		goto N
	}
	Z = Fn9042(m, Y)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = Fn7953(m, d, 1540696, 12)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto c
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 8, 4)))
	aa = m.T0[bo].(func(*base.Module, i) i)(m, Z)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	bq = Fn9478(m, aa)
	a = m.M
	br = Fn7953(m, d, aa, bq)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto c
	}
	s = Fn52838(m, c+8, 1, 11974)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = 11150416
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	bv = base.B2i32(t < 0)
	if t < 0 {
		goto O
	}
	ab = d
P:
	bw = *I(p.Add(a, v(u(d))+4))
	if t < 0 {
		goto Q
	}
	ac = t
R:
	bx = Fn9639(m, s+4, ab, ac)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto S
	}
	bF = Fn59015(m, s)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	F = 0
	goto f
N:
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(ao)
		m.ExcPending = 1
	}
	goto a
c:
	bC = i(m.ExcTag)
	b2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto T
	}
	{
		m.ExcTag = u(bC)
		m.ExcVals[0] = v(b2)
		m.ExcPending = 1
	}
	goto a
S:
	bz = i(m.ExcTag)
	b1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bA = Fn59015(m, s)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto c
	}
	{
		m.ExcTag = u(bz)
		m.ExcVals[0] = v(b1)
		m.ExcPending = 1
	}
	goto c
O:
	ab = bu
	goto P
Q:
	ac = bw
	goto R
T:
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
}
func Fn55498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ai, c, g, aj, h, ak, al, am, an, ao, ap, aq, ar, as, at, au i
	var av, aw, ax, ay, l, az, aA, aB, e, aC, y, d, aD, aE, P, Q i
	var aF, aG, R, aH, n, z, T, A, C, D, o, V, W, aI, X, E i
	var Y, F, G, H, q, Z, aa, aJ, ab, aK, K, aL, ac, aM, aN, ad i
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, r i
	var a3, s, a4, a5, ae, a6, a7, af, a8, a9, L, ba, bb, bc, f, bd i
	var be, N, bf, bg, bh, bi, bj, bk, bl, t, ag, bm, bn, bo, bp, bq i
	var br, bs, bt, bu, bv, bw, w, bx, x, by, bz, bA, bB, bC, bD, bE i
	var bF, bG, bH, bI, bJ, O, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT i
	var bU, bV, bW, bX, bY, bZ, b0, b1, b2, ah, b3, b4, b5, b6, b7, b8 i
	var b9, ca i
	var cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ak, ao, aq, as, av, ax, az, aO, aP, aT, aY, a2, br, by, bB, bD
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = bF, bI, bL, bO, bQ, bS, bV, bX, bZ, b1, b3, b4, b7, b9
	ai = m.G0
	c = ai - 2272
	m.G0 = c
	g = Fn52838(m, c+588, 3, 11977)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 11150376
	h = g + 4
	ak = Fn9639(m, h, 1537399, 25)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ao = Fn8121(m, h, (am-an)>>2)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	aq = Fn9639(m, h, 1542108, 7)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto c
	}
	as = Fn8123(m, h, l4)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto c
	}
	ax = Fn59015(m, g)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	az = base.B2i32(l4 == l)
	if l4 == l {
		e = l1
		goto n
	}
	aA = Fn27255(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	e = aA
n:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 6224, 4)))
	y = *I(p.Add(a, v(u(e))+v(k[47])))
	d = Fn15634(m, c+588, y)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	aE = base.AtomicLoad32_8u(m, e, i(9081))
	P = 228328
	Q = 61366
	aF = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 76, 1))))
	if aG != 1 {
		goto o
	}
	R = 0
	*I(p.Add(a, v(u(d))+72)) = R
	*B(p.Add(a, v(u(d))+76)) = b(R)
	aH = *I(p.Add(a, v(u(d))+60))
	Fn9058(m, aH)
	a = m.M
o:
	n = 0
	*B(p.Add(a, v(u(d))+76)) = b(n)
	*I(p.Add(a, v(u(d))+72)) = n
	*I(p.Add(a, v(u(d))+64)) = n
	*I(p.Add(a, v(u(d))+60)) = 9359917
	*I(p.Add(a, v(u(d))+68)) = aF
	z = Fn9478(m, P)
	a = m.M
	if z == n {
		goto p
	}
	T = 95
	if u(z) < u(T) {
		goto q
	}
	A = T
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 196, 4))) = A
	C = P
	D = A
	o = d + 100
s:
	if D == 0 {
		goto t
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(V)
	W = 1
	if V != 0 {
		C = C + W
		D = D + -1
		o = o + W
		goto s
	}
i:
	E = Fn9478(m, Q)
	a = m.M
	if E == 0 {
		goto u
	}
	Y = 255
	if u(E) < u(Y) {
		goto v
	}
	F = Y
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 820, 4))) = F
	G = F
	H = Q
	q = d + 564
x:
	if G == 0 {
		goto y
	}
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(Z)
	aa = 1
	if Z != 0 {
		G = G + -1
		H = H + aa
		q = q + aa
		goto x
	}
j:
	aK = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 853, 1))) = b(aK)
	*I(p.Add(a, v(u(d))+824)) = 2147483647
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 872, 4)))
	if K == 0 {
		goto k
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4260, 4)))
	if aL != d {
		goto k
	}
	ac = 1
	base.AtomicStore32_8(m, K, i(9081), ac)
	aM = *I(p.Add(a, v(u(d))+872))
	base.AtomicStore32_8(m, aM, i(9082), ac)
k:
	base.AtomicStore32_8(m, e, i(9081), aE)
	aN = *I(p.Add(a, v(u(e))+v(k[47])))
	if d == aN {
		goto z
	}
	ad = e + 3240
	aO = Fn9546(m, ad)
	a = m.M
	*I(p.Add(a, v(u(e))+v(k[47]))) = d
	aP = Fn9550(m, ad)
	a = m.M
z:
	aQ = 0
	cc = *J(p.Add(a, k[48]))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 14, 8))) = cc
	cd = *J(p.Add(a, k[49]))
	*J(p.Add(a, v(u(c))+8)) = cd
	ce = *J(p.Add(a, k[50]))
	*J(p.Add(a, u(c))) = ce
	aR = Fn55497(m, e, c, l4, aQ)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		goto A
	}
	aT = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(i(1))))
A:
	aU = 0
	aV = i(*B(p.Add(a, k[51])))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 1))) = b(aV)
	cf = *J(p.Add(a, k[52]))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = cf
	cg = *J(p.Add(a, k[53]))
	*J(p.Add(a, v(u(c))+8)) = cg
	ch = *J(p.Add(a, k[54]))
	*J(p.Add(a, u(c))) = ch
	aW = Fn55497(m, e, c, l4, aU)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		goto B
	}
	aY = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(i(1))))
B:
	if l4 == l {
		goto l
	}
	aZ = 0
	ci = *J(p.Add(a, k[55]))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+22)), 0, 8))) = ci
	cj = *J(p.Add(a, k[56]))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = cj
	ck = *J(p.Add(a, k[57]))
	*J(p.Add(a, v(u(c))+8)) = ck
	cl = *J(p.Add(a, k[58]))
	*J(p.Add(a, u(c))) = cl
	a0 = Fn55497(m, e, c, l4, aZ)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto l
	}
	a2 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(i(1))))
l:
	r = c + 1468
	a3 = *I(p.Add(a, u(l2)))
	s = a3
C:
	a4 = *I(p.Add(a, u(l3)))
	if s == a4 {
		goto d
	}
	a5 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	if a5 != 0 {
		goto d
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6+-48)), 0, 4)))
	af = ae + a7
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 20, 4)))
	L = m.T0[a9].(func(*base.Module, i) i)(m, af)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	bc = i(*S(p.Add(a, base.MemoryEA(m, v(u(L)), 11, 1))))
	if bc < 0 {
		goto D
	}
	f = L
E:
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 9, 1))))
	if bd != 1 {
		goto F
	}
	be = 0
	N = 1
	bf = *I(p.Add(a, k[59]))
	bg = Fn9471(m, f, bf)
	a = m.M
	if bg == be {
		t = N
		goto h
	}
	bh = Fn9471(m, f, 100811)
	a = m.M
	if bh == 0 {
		t = N
		goto h
	}
	bi = Fn9471(m, f, 542566)
	a = m.M
	if bi == 0 {
		t = N
		goto h
	}
	bj = 0
	bk = *I(p.Add(a, k[60]))
	bl = Fn9471(m, f, bk)
	a = m.M
	t = base.B2i32(bl == bj)
h:
	if t != 0 {
		goto e
	}
	ag = 0
	bm = Fn55508(m, l0, e, f, ag, ag, l4)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm != 0 {
		goto d
	}
e:
	s = s + 4
	goto C
b:
	return
c:
	au = i(m.ExcTag)
	cb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	av = Fn59015(m, g)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(cb)
		m.ExcPending = 1
	}
	goto b
m:
	b9 = Fn15630(m, d)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto b
	}
	m.G0 = c + 2272
	return
a:
	b6 = i(m.ExcTag)
	co = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b7 = Fn15630(m, d)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto b
	}
	{
		m.ExcTag = u(b6)
		m.ExcVals[0] = v(co)
		m.ExcPending = 1
	}
	goto b
p:
	X = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 196, 4))) = X
	*B(p.Add(a, v(u(d))+100)) = b(X)
	goto i
q:
	A = z
	goto r
t:
	aI = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(aI)
	goto i
u:
	ab = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 820, 4))) = ab
	*B(p.Add(a, v(u(d))+564)) = b(ab)
	goto j
v:
	F = E
	goto w
y:
	aJ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(aJ)
	goto j
d:
	b2 = *I(p.Add(a, v(u(e))+v(k[47])))
	if y == b2 {
		goto G
	}
	ah = e + 3240
	b3 = Fn9546(m, ah)
	a = m.M
	*I(p.Add(a, v(u(e))+v(k[47]))) = y
	b4 = Fn9550(m, ah)
	a = m.M
G:
	*I(p.Add(a, v(u(e))+v(k[61]))) = aC
	if l4 == l {
		goto m
	}
	Fn27256(m, e)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto m
H:
	bZ = Fn59015(m, w)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(i(1))))
	goto d
D:
	f = bb
	goto E
F:
	bo = 0
	bp = *I(p.Add(a, k[60]))
	bq = Fn9471(m, f, bp)
	a = m.M
	if bq == bo {
		goto e
	}
	br = Fn26990(m, f, c+1760, 512)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = Fn52202(m, c+1760, c+1616, 0)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt != 0 {
		goto e
	}
	bv = Fn52211(m, c+1760, 511, 0)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if -1 < bv {
		goto I
	}
	w = Fn52838(m, c+1464, 1, 11974)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = 11150416
	x = w + 4
	by = Fn9639(m, x, 1536835, 42)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto f
	}
	bA = Fn9478(m, f)
	a = m.M
	bB = Fn9639(m, x, f, bA)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto f
	}
	bD = Fn9639(m, x, 1542108, 7)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto f
	}
	bF = Fn8123(m, x, l4)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto f
	}
	goto H
I:
	O = Fn52838(m, c+1464, 3, 11977)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = 11150376
	bL = Fn9639(m, r, 1547059, 21)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto g
	}
	bN = Fn9478(m, f)
	a = m.M
	bO = Fn9639(m, r, f, bN)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto g
	}
	bQ = Fn9639(m, r, 1542108, 7)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto g
	}
	bS = Fn8123(m, r, l4)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto g
	}
	bX = Fn59015(m, O)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto e
f:
	bH = i(m.ExcTag)
	cm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bI = Fn59015(m, w)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	{
		m.ExcTag = u(bH)
		m.ExcVals[0] = v(cm)
		m.ExcPending = 1
	}
	goto a
g:
	bU = i(m.ExcTag)
	cn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bV = Fn59015(m, O)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	{
		m.ExcTag = u(bU)
		m.ExcVals[0] = v(cn)
		m.ExcPending = 1
	}
	goto a
}
func Fn55941(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32 {
	a := m.M
	var aT, t, aU, aV, g, w, G, H, h, x, ac, J, ad, ae, K, aW i
	var aX, L, N, aY, af, O, ag, ah, ai, P, aZ, a0, Q, R, c, a1 i
	var a2, k, aj, a3, S, ak, al, a4, T, am, an, a5, V, ao, ap, a6 i
	var W, aq, ar, a7, X, as, at, a8, Y, au, av, a9, aw, ax, ba, bb i
	var bc, bd, y, ay, az, aA, aB, be, l, aC, bf, bg, bh, bi, bj, z i
	var aD, aE, bk, bl, bm, bn, bo, bp, Z, aF, aG, bq, aH, aa, A, br i
	var ab, bs, bt, bu, bv, C, n, aI, bw, aJ, aK, aL, bx, q i
	var aM, E, by, bz, bA, bB, e, aN, aO, aP, aQ, aR, r, aS, s, o j
	var bC f
	var bD d
	aT = m.G0
	t = aT - 16
	m.G0 = t
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 8, 4)))
	g = aV + l1*20
	if l3 != 4294967295 {
		goto j
	}
	aJ = -1
	aK = 0
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = aK
	aL = aJ
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4))) = aL
	bx = 0
	*B(p.Add(a, v(u(g))+4)) = b(bx)
	q = 10
c:
	m.G0 = t + 16
	return q
j:
	w = 2000
	G = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	H = G & 255
	if H == 8 {
		q = w
		goto c
	}
	h = i(u(G)>>8) & 65535
	x = *I(p.Add(a, u(g)))
	if 15 < u(H) {
		goto f
	}
	if i(1)<<(uint(H)%32)&45086 == 0 {
		goto f
	}
	if G&16776960 == 0 {
		goto f
	}
	aM = base.I64_extend_i32_u(h)
	if v(l3) < v(aM) {
		goto m
	}
	E = aM
n:
	if x == 0 {
		goto o
	}
	by = j(*U(p.Add(a, v(u(g))+8)))
	if v(E) <= v(by) {
		e = E
		c = x
		goto g
	}
o:
	ac = *I(p.Add(a, u(l0)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 20, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 40, 4)))
	ae = (h + 7) & 131064
	bz = j(*U(p.Add(a, v(u(J))+28)))
	if v(base.I64_extend_i32_u(ad)+base.I64_extend_i32_u(ae)) <= v(bz) {
		L = J
		N = ad
		goto p
	}
	K = Fn59052(m, ac, h)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if K == 0 {
		goto q
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 40, 4)))
	L = K
	N = aX
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 40, 4))) = N + ae
	e = E
	c = L + N
g:
	a1 = i(*B(p.Add(a, v(u(g))+16)))
	switch a1 + -1 {
	case 0, 2, 3, 4, 10, 13, 15:
		goto r
	case 1:
		goto s
	case 5:
		goto t
	default:
	case 7:
		goto u
	case 8:
		goto v
	case 9:
		goto w
	case 11, 12:
		goto x
	case 14:
		goto y
	}
	Fn58989(m, 0, 512983, 1979)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if x == 0 {
		goto z
	}
	bA = j(*U(p.Add(a, v(u(g))+8)))
	if v(l3) <= v(bA) {
		e = l3
		c = x
		goto g
	}
z:
	af = *I(p.Add(a, u(l0)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 20, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 40, 4)))
	ah = base.I32_wrap_i64(l3)
	ai = (ah + 7) & -8
	bB = j(*U(p.Add(a, v(u(O))+28)))
	if v(base.I64_extend_i32_u(ag)+base.I64_extend_i32_u(ai)) <= v(bB) {
		Q = O
		R = ag
		goto i
	}
	P = Fn59052(m, af, ah)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if P != 0 {
		goto A
	}
	q = 13
	goto c
m:
	E = l3
	goto n
q:
	Fn58989(m, 205227, 512983, 1851)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 40, 4))) = R + ai
	e = l3
	c = Q + R
	goto g
A:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 40, 4)))
	Q = P
	R = a0
	goto i
b:
	aI = base.I32_wrap_i64(o)
	bw = *I(p.Add(a, u(g)))
	if n == bw {
		aL = aI
		goto l
	}
	aJ = aI
	aK = n
	goto k
e:
	n = c
	o = base.I64_extend_i32_u(C)
	goto b
d:
	n = c
	o = s
	goto b
B:
	Fn58989(m, 1455831, 512983, 1964)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn58989(m, 1428160, 512983, 1956)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn58989(m, 205533, 512983, 1955)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	*I(p.Add(a, u(g))) = l2
	n = l2
	o = e
	goto b
x:
	aB = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4))) = aB
	be = *I(p.Add(a, v(u(g))+12))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(be)>>14)&131068)), 18390048, 4)))
	if l == aB {
		r = e
		goto h
	}
	if e == 0 {
		r = e
		goto h
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 88, 4)))
	if u(aC) < 2 {
		r = e
		goto h
	}
	bf = base.I32_div_u_s(h, aC)
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 108, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 20, 4)))
	bi = m.T0[bh].(func(*base.Module, i, i, i, i, i) i)(m, l, l2, l2+base.I32_wrap_i64(e), bf, t+12)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	aQ = base.I64_extend_i32_u(bi)
	if v(e) < v(aQ) {
		goto F
	}
	aR = aQ
G:
	r = aR
h:
	z = base.I32_wrap_i64(r)
	if z == 0 {
		goto H
	}
	base.MemoryCopy(m, c, l2, z)
H:
	aD = *I(p.Add(a, v(u(g))+16))
	if aD&255 != 13 {
		s = r
		goto d
	}
	aS = base.I64_extend_i32_u(h)
	if v(aS) <= v(r) {
		Z = aD
		goto I
	}
	if l == 0 {
		goto D
	}
	aE = h - z
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 84, 4)))
	bl = base.I32_rem_u_s(aE, bk)
	if bl != 0 {
		goto C
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 108, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 72, 4)))
	m.T0[bn].(func(*base.Module, i, i, i, i))(m, l, c+z, aE, 32)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *I(p.Add(a, v(u(g))+16))
	Z = bp
I:
	aF = i(u(Z) >> 8)
	aG = 65535
	bq = base.I32_div_u_s(i(u(Z)>>24)&31, i(5))
	aH = bq & 255
	aa = base.I32_div_u_s(aF&aG, aH)
	if (aF-aa*aH)&aG != 0 {
		goto B
	}
	if u(h) <= u(aa) {
		n = c
		o = aS
		goto b
	}
	A = h
J:
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+-1+A)), 0, 1))))
	if br != 32 {
		C = A
		goto e
	}
	ab = A + -1
	if u(ab) <= u(aa) {
		C = ab
		goto e
	}
	A = ab
	goto J
r:
	if l4 == 0 {
		goto E
	}
	aA = base.I32_wrap_i64(e)
	if aA == 0 {
		s = e
		goto d
	}
	base.MemoryCopy(m, c, l2, aA)
	s = e
	goto d
y:
	az = base.I32_wrap_i64(e)
	if az == 0 {
		s = e
		goto d
	}
	base.MemoryCopy(m, c, l2, az)
	s = e
	goto d
s:
	y = base.I32_wrap_i64(e)
	if y == 0 {
		goto K
	}
	base.MemoryCopy(m, c, l2, y)
K:
	ay = h - y
	if ay == 0 {
		C = h
		goto e
	}
	base.MemoryFill(m, c+y, i(32), ay)
	C = h
	goto e
u:
	Fn58989(m, 0, 512983, 1891)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aP = 8
	if e != aP {
		q = w
		goto c
	}
	bD = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = bD
	n = c
	o = aP
	goto b
v:
	aO = 4
	if e != aO {
		q = w
		goto c
	}
	bC = *F(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*F(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = bC
	n = c
	o = aO
	goto b
t:
	aN = base.I64_extend_i32_u(h)
	if e != aN {
		q = w
		goto c
	}
	a2 = *I(p.Add(a, v(u(g))+12))
	k = c + h
	switch h & 7 {
	default:
	case 1:
		aw = l2
		ax = k
		goto L
	case 2:
		Y = l2
		au = k
		goto M
	case 3:
		X = l2
		as = k
		goto N
	case 4:
		W = l2
		aq = k
		goto O
	case 5:
		V = l2
		ao = k
		goto P
	case 6:
		T = l2
		am = k
		goto Q
	case 7:
		S = l2
		ak = k
		goto R
	}
	aj = k + -1
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 1))) = b(a3)
	S = l2 + 1
	ak = aj
R:
	al = ak + -1
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))) = b(a4)
	T = S + 1
	am = al
Q:
	an = am + -1
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 1))) = b(a5)
	V = T + 1
	ao = an
P:
	ap = ao + -1
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 1))) = b(a6)
	W = V + 1
	aq = ap
O:
	ar = aq + -1
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))) = b(a7)
	X = W + 1
	as = ar
N:
	at = as + -1
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 1))) = b(a8)
	Y = X + 1
	au = at
M:
	av = au + -1
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 1))) = b(a9)
	aw = Y + 1
	ax = av
L:
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ax+-1)), 0, 1))) = b(ba)
	if i(u(a2&512)>>9) != 0 {
		goto S
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	bc = bb ^ 128
	*B(p.Add(a, u(c))) = b(bc)
S:
	n = c
	o = aN
	goto b
F:
	aR = e
	goto G
}
func Fn56186(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aB, f, d, P, q, Q, aC, k, r, aD, aE, s, t, w, R, x i
	var S, aF, T, V, y, aG, aH, z, A, W, aI, X, Y, Z, l, aa i
	var ab, g, aJ, aK, C, D, aL, c, E, aM, aN, aO, F, aP, aQ, aR i
	var aS, ac, aT, ad, aU, aV, aW, ae, aX, aY, aZ, a0, a1, a2, a3, a4 i
	var a5, a6, a7, af, ag, G, J, n, a8, a9, ba, bb, bc, bd, ah, be i
	var ai, aj, ak, bf, bg, bh, e, bi, al, bj, bk, am, bl, bm, bn, an i
	var bo, bp, ao, bq, br, bs, bt, ap, bu, aq, bv, ar, K, as, at, au i
	var L, bw, bx, N, O, av, by, o, aw, bz, bA, bB, ax, ay, az, bC i
	var bD, aA i
	var bE, bF, bG j
	aB = m.G0
	f = aB - 16
	m.G0 = f
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 60, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 20, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 4)))
	aC = *I(p.Add(a, v(u(l0))+52))
	k = aC * 40
	bE = j(*U(p.Add(a, v(u(q))+28)))
	if v(base.I64_extend_i32_u(Q)+base.I64_extend_i32_u(k)) <= v(bE) {
		s = q
		t = Q
		goto c
	}
	r = Fn59052(m, P, k)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if r != 0 {
		goto g
	}
	w = 0
h:
	if k == 0 {
		goto i
	}
	base.MemoryFill(m, w, i(0), k)
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 4))) = w
	R = *I(p.Add(a, v(u(d))+60))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 20, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 40, 4)))
	aF = *I(p.Add(a, v(u(l0))+52))
	T = aF << 2
	V = (T + 7) & -8
	bF = j(*U(p.Add(a, v(u(x))+28)))
	if v(base.I64_extend_i32_u(S)+base.I64_extend_i32_u(V)) <= v(bF) {
		z = x
		A = S
		goto d
	}
	y = Fn59052(m, R, T)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if y != 0 {
		goto j
	}
	W = 0
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 148, 4))) = W
	aI = *I(p.Add(a, v(u(l0))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 112, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	if Y == 0 {
		goto l
	}
	Z = 0
	l = Z
	aa = Y
	ab = X
	g = Z
m:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 72, 4)))
	C = aJ
n:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if D == 0 {
		goto o
	}
	if aK != D {
		C = C + 4
		goto n
	}
o:
	if D != 0 {
		ax = g
		goto p
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(aL+l<<2)), 0, 4)))
	E = Fn52863(m, f+12, c)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 376, 4)))
	F = m.T0[aO].(func(*base.Module, i) i)(m, c)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4)))
	if aQ == 0 {
		goto b
	}
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 1))))
	if aR != 0 {
		goto b
	}
	aS = *I(p.Add(a, u(c)))
	if F != 0 {
		goto q
	}
	ac = 108
r:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS+ac)), 0, 4)))
	ad = m.T0[aT].(func(*base.Module, i) i)(m, c)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *I(p.Add(a, u(c)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 168, 4)))
	ae = m.T0[aW].(func(*base.Module, i) i)(m, c)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *I(p.Add(a, v(u(c))+12))
	aZ = *I(p.Add(a, u(c)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 152, 4)))
	a1 = m.T0[a0].(func(*base.Module, i) i)(m, c)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if u(E) < 6 {
		goto e
	}
	if u(E+-12) <= 1 {
		goto e
	}
	ag = 0
s:
	if aY != 0 {
		goto t
	}
	G = ae | 256
u:
	if a1 != 0 {
		goto v
	}
	J = G
w:
	if a3 != 0 {
		goto x
	}
	n = J
y:
	a8 = *I(p.Add(a, u(c)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 168, 4)))
	ba = m.T0[a9].(func(*base.Module, i) i)(m, c)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if F|base.B2i32(ba != 15) != 0 {
		aj = n
		ak = ad
		goto z
	}
	bc = *I(p.Add(a, u(c)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 380, 4)))
	ah = m.T0[bd].(func(*base.Module, i) i)(m, c)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if ah == 2 {
		goto A
	}
	ai = n
B:
	aj = ai
	ak = ad - ah
z:
	bf = Fn54297(m, aj, ag)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *I(p.Add(a, v(u(d))+144))
	e = g * 40
	*I(p.Add(a, base.MemoryEA(m, v(u(bh+e)), 4, 4))) = bf
	bi = *I(p.Add(a, v(u(d))+144))
	al = bi + e
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 4, 4)))
	*I(p.Add(a, v(u(al))+4)) = bj | 8192
	if F == 0 {
		goto C
	}
	bk = *I(p.Add(a, v(u(d))+144))
	am = bk + e
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 4, 4)))
	*I(p.Add(a, v(u(am))+4)) = bl | 16384
C:
	bm = *I(p.Add(a, v(u(d))+144))
	*B(p.Add(a, base.MemoryEA(m, v(u(bm+e)), 8, 1))) = b(E)
	bn = *I(p.Add(a, v(u(d))+144))
	an = bn + e
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 8, 4)))
	*I(p.Add(a, v(u(an))+8)) = bo&-16776961 | ak<<8&16776960
	bp = *I(p.Add(a, v(u(d))+144))
	ao = bp + e
	bq = i(*H(p.Add(a, base.MemoryEA(m, v(u(ao)), 12, 2))))
	br = bq&64512 | l&1023
	*H(p.Add(a, v(u(ao))+12)) = h(br)
	bs = *I(p.Add(a, v(u(d))+144))
	bt = *I(p.Add(a, v(u(c))+132))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 44, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bs+e)), 28, 4))) = ap
	bu = *I(p.Add(a, v(u(d))+148))
	aq = 2
	bv = *I(p.Add(a, v(u(c))+40))
	*I(p.Add(a, base.MemoryEA(m, v(u(bu+g<<(uint(aq)%32))), 0, 4))) = bv
	ar = *I(p.Add(a, v(u(d))+60))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 20, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 40, 4)))
	at = ap << (uint(aq) % 32)
	au = (at + 7) & -8
	bG = j(*U(p.Add(a, v(u(K))+28)))
	if v(base.I64_extend_i32_u(as)+base.I64_extend_i32_u(au)) <= v(bG) {
		N = K
		O = as
		goto f
	}
	L = Fn59052(m, ar, at)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if L != 0 {
		goto D
	}
	av = 0
E:
	by = *I(p.Add(a, v(u(d))+144))
	o = by + e
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 4))) = av
	aw = *I(p.Add(a, v(u(d))+68))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 60, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 36, 4))) = 0
	bA = *I(p.Add(a, v(u(l0))+56))
	*I(p.Add(a, v(u(o))+32)) = g - bA + bz&1023
	Fn52935(m, aw, c, o)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	ax = g + 1
p:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 4, 4)))
	if az != 0 {
		l = l + 1
		aa = az
		ab = ay
		g = ax
		goto m
	}
l:
	aA = 0
F:
	m.G0 = f + 16
	return aA
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 4))) = t + k
	w = s + t
	goto h
g:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 40, 4)))
	s = r
	t = aE
	goto c
a:
	return 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 40, 4))) = A + V
	W = z + A
	goto k
j:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 40, 4)))
	z = y
	A = aH
	goto d
b:
	bC = *I(p.Add(a, v(u(c))+40))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = bC
	Fn52178(m, 1167, 0, f)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aA = 1
	goto F
q:
	ac = 164
	goto r
e:
	a4 = *I(p.Add(a, u(c)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 308, 4)))
	a6 = m.T0[a5].(func(*base.Module, i) i)(m, c)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 4)))
	if 32767 < u(af) {
		goto b
	}
	ag = af
	goto s
t:
	G = ae
	goto u
v:
	J = G | 1024
	goto w
x:
	n = J | 512
	goto y
A:
	ai = n | 4096
	goto B
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 40, 4))) = O + au
	av = N + O
	goto E
D:
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 40, 4)))
	N = L
	O = bx
	goto f
}
func Fn56319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var R, c, T, V, W, f, X, Y, Z, aa, ab, n, ac, ad, ae, af i
	var ag, ah, ai, aj, y, ak, al, g, am, an, ao, ap, aq, z, d, ar i
	var A, r, as, at, au, av, C, aw, s, ax, D, e, ay, az, aA, aB i
	var aC, aD, aE, aF, aG, aH, aI, E, aJ, aK, F, aL, G, aM, H, aN i
	var t, K, aO, L, aP, aQ, aR, w, N, aS, x, O, aT, o, aU, aV i
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, h, a7, a8, a9, ba i
	var bb, bc, q, bd, be, bf, bg, bh, bi, bj, l i
	var bk, P, bl, Q, bm, bn, bo j
	_, _ = ag, bh
	R = m.G0
	c = R - 592
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 588, 4))) = 9134
	*I(p.Add(a, v(u(c))+584)) = 508076
	bk = *J(p.Add(a, v(u(c))+584))
	*J(p.Add(a, v(u(c))+8)) = bk
	T = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	Fn52839(m, T, c+8)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 62, 1))))
	if X&16 == 0 {
		goto e
	}
	Fn53913(m, f)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 413, 1))) = b(Z)
	aa = *I(p.Add(a, v(u(f))+60))
	*I(p.Add(a, v(u(f))+60)) = aa | 2097152
e:
	ab = 0
	n = *I(p.Add(a, k[62]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4))), u(ab))
	ac = base.AtomicLoad32_8u(m, n, i(28))
	if ac != 1 {
		goto f
	}
	ad = 0
	base.AtomicStore32_8(m, n, i(28), ad)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	Fn57688(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = 0
	ah = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[63])) = ah + 1
f:
	ai = *I(p.Add(a, v(u(l0))+20))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	y = 0
	Fn53890(m, aj, y, y)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *I(p.Add(a, v(u(l0))+4))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 264, 4)))
	am = Fn56225(m, l0, l3, 0, c+64)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto g
	}
	l = 207
c:
	m.G0 = c + 592
	return l
a:
	return 0
g:
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 1))))
	if ao != 0 {
		goto h
	}
	ap = Fn52971(m, g, c+64, l3, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	h = ap
i:
	if h == 0 {
		goto j
	}
	*I(p.Add(a, v(u(c))+52)) = 8339
	*I(p.Add(a, v(u(c))+48)) = 508076
	bo = *J(p.Add(a, v(u(c))+48))
	*J(p.Add(a, u(c))) = bo
	a7 = *I(p.Add(a, k[62]))
	Fn52839(m, a7, c)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = Fn56231(m, c+64)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 != 0 {
		goto k
	}
	bb = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 4))) = 0
k:
	bc = 0
	q = *I(p.Add(a, k[62]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, q, i(0), 4))), u(bc))
	bd = base.AtomicLoad32_8u(m, q, i(28))
	if bd != 1 {
		l = h
		goto c
	}
	be = 0
	base.AtomicStore32_8(m, q, i(28), be)
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	Fn57688(m, bf)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = 0
	bi = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[63])) = bi + 1
	l = h
	goto c
h:
	z = 0
	d = Fn59055(m, z, 512, z)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if d == 0 {
		goto l
	}
	A = d + 16
	P = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = P
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = P
	r = d + 24
	as = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = as
	*I(p.Add(a, u(A))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = d
	at = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, r, i(0), 4)))))
	au = at + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, r, i(0), 4))), u(au))
l:
	av = *I(p.Add(a, v(u(l0))+20))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 20, 4)))
	bl = *J(p.Add(a, v(u(C))+8))
	s = Fn54287(m, d, aw, bl)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	D = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = D
	Q = 0
	*J(p.Add(a, v(u(c))+48)) = Q
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = D
	*J(p.Add(a, v(u(c))+32)) = Q
	e = Fn9646(m, c+20, s)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	Fn54115(m, e, c+48, c+32)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto m
	}
	aE = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aE {
		goto n
	}
	aF = *I(p.Add(a, u(e)))
	aG = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, aF, aG&2147483647)
	a = m.M
n:
	aH = *I(p.Add(a, v(u(c))+48))
	aI = i(*S(p.Add(a, v(u(c))+59)))
	if aI < 0 {
		goto o
	}
	E = c + 48
p:
	aJ = *I(p.Add(a, v(u(c))+32))
	aK = i(*S(p.Add(a, v(u(c))+43)))
	if aK < 0 {
		goto q
	}
	F = c + 32
r:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 1500, 4)))
	G = Fn46534(m, g, 4, E, F, 0, aL, 1, c+20)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	if G == 0 {
		goto s
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	Fn59059(m, d)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	if H != 0 {
		goto t
	}
	o = e
d:
	aU = i(*S(p.Add(a, v(u(c))+43)))
	if -1 < aU {
		goto u
	}
	aV = *I(p.Add(a, v(u(c))+32))
	aW = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, aV, aW&2147483647)
	a = m.M
u:
	aX = i(*S(p.Add(a, v(u(c))+59)))
	if -1 < aX {
		goto v
	}
	aY = *I(p.Add(a, v(u(c))+48))
	aZ = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, aY, aZ&2147483647)
	a = m.M
v:
	if G != 0 {
		l = 168
		goto c
	}
	h = o
	goto i
b:
	a0 = i(m.ExcTag)
	bn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < a1 {
		goto w
	}
	a2 = *I(p.Add(a, v(u(c))+32))
	a3 = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, a2, a3&2147483647)
	a = m.M
w:
	a4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))))
	if -1 < a4 {
		goto x
	}
	a5 = *I(p.Add(a, v(u(c))+48))
	a6 = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, a5, a6&2147483647)
	a = m.M
x:
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(bn)
		m.ExcPending = 1
	}
	goto a
m:
	aA = i(m.ExcTag)
	bm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aB = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aB {
		goto y
	}
	aC = *I(p.Add(a, u(e)))
	aD = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, aC, aD&2147483647)
	a = m.M
y:
	{
		m.ExcTag = u(aA)
		m.ExcVals[0] = v(bm)
		m.ExcPending = 1
	}
	goto b
o:
	E = aH
	goto p
q:
	F = aJ
	goto r
s:
	L = Fn52973(m, g, c+64, s, l3, l3, 0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	if L != 0 {
		w = L
		goto z
	}
	aQ = Fn52971(m, g, s, l3, 0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	w = aQ
z:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	Fn59059(m, d)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	if N == 0 {
		o = w
		goto d
	}
	x = N
A:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	Fn59057(m, d, x)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	if O != 0 {
		x = O
		goto A
	}
	o = w
	goto d
t:
	t = H
B:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	Fn59057(m, d, t)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	if K != 0 {
		t = K
		goto B
	}
	o = e
	goto d
j:
	bj = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 4))) = 0
	l = h
	goto c
}
func Fn56742(m *base.Module, l0 int32) {
	a := m.M
	var f, ai, c, C, D, aj, ak, E, al, F, G, am, an, ao, d, t i
	var g, K, L, ap, aq, ar, N, O, as, at, au, P, av, w, aw, ax i
	var ay, n, az, Q, aA, R, aB, S, o, aC, x, aD, T, r, W, X i
	var y, aE, aF, aG, Y, Z, aH, aI, aJ, q, aK, z, aL, aa, s, ab i
	var ac, A, aM, aN, aO, ad, ae, aP, aQ, aR, aS, aT, aU, af, aV, aW i
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 i
	var l, e, ba, bb, bc, bd, be, ag, ah, bf j
	_, _, _, _, _, _, _, _, _, _, _ = aj, am, ap, as, a6, a8, ba, bb, bc, bd, be
	f = 0
	l = 0
	ai = m.G0
	c = ai - 1200
	m.G0 = c
	C = c + 72
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 4))) = f
	D = c + 84
	*I(p.Add(a, u(C))) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 604, 4))) = f
	*J(p.Add(a, v(u(c))+596)) = l
	*I(p.Add(a, v(u(c))+68)) = D
	aj = 76
	ak = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(76), 4)))))
	E = 1
	al = ak + E
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(76), 4))), u(al))
	F = c + 616
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c+624)), 0, 4))) = f
	G = c + 628
	*I(p.Add(a, u(F))) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 608, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1148, 4))) = f
	*J(p.Add(a, v(u(c))+1140)) = l
	*I(p.Add(a, v(u(c))+612)) = G
	am = 620
	an = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(620), 4)))))
	ao = an + E
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(620), 4))), u(ao))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1156, 4))) = f
	*B(p.Add(a, v(u(c))+1154)) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1168, 4))) = f
	d = c + 64
	t = 1
	g = 0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = e
	K = c + 616
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(t)
	*I(p.Add(a, v(u(d))+1084)) = g
	*J(p.Add(a, v(u(d))+1076)) = e
	L = c + 628
	*I(p.Add(a, v(u(d))+548)) = L
	*I(p.Add(a, base.MemoryEA(m, v(u(c+624)), 0, 4))) = g
	*I(p.Add(a, u(K))) = L
	ap = 556
	aq = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	ar = aq + t
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(ar))
	*J(p.Add(a, u(d))) = e
	N = c + 72
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = e
	*I(p.Add(a, v(u(d))+540)) = g
	*J(p.Add(a, v(u(d))+532)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 4))) = g
	O = c + 84
	*I(p.Add(a, v(u(d))+4)) = O
	*I(p.Add(a, u(N))) = O
	as = 12
	at = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	au = at + t
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(au))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = e
	*H(p.Add(a, v(u(d))+1088)) = h(g)
	*B(p.Add(a, v(u(d))+1090)) = b(g)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	P = *I(p.Add(a, v(u(c))+1164))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 1100, 4)))
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(P<<2+w)), 14862256, 1))))
	if aw != 1 {
		goto h
	}
	*I(p.Add(a, v(u(c))+1164)) = w
h:
	if w != 2 {
		goto d
	}
	if P != 2 {
		goto d
	}
	ax = i(*B(p.Add(a, v(u(c))+1154)))
	if ax != 1 {
		goto i
	}
	ay = *I(p.Add(a, v(u(c))+1156))
	n = ay<<6&8128 + 18416584
	az = *I(p.Add(a, base.MemoryEA(m, 18416520, 8200, 4)))
	switch az + -1 {
	case 0, 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	default:
	}
	ba = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, n, i(0), 8))), base.Ui64(j(1))))
b:
	Q = 0
	*I(p.Add(a, v(u(c))+1156)) = Q
	*B(p.Add(a, v(u(c))+1154)) = b(Q)
i:
	*I(p.Add(a, v(u(c))+1164)) = 2
d:
	Fn56743(m, l0, c+64)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	R = 0
	*I(p.Add(a, v(u(c))+60)) = R
	*I(p.Add(a, v(u(c))+48)) = R
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(c))+56)) = aB
	*I(p.Add(a, v(u(c))+52)) = c + 64
	S = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 184, 4)))
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 72, 1))))
	x = 8
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 73, 1))))
	T = aC<<(uint(x)%32) | aD
	*I(p.Add(a, v(u(c))+44)) = T
	r = *I(p.Add(a, v(u(o))+68))
	W = 24
	X = 65280
	y = r<<(uint(W)%32) | r&X<<(uint(x)%32) | (i(u(r)>>(uint(x)%32))&X | i(u(r)>>(uint(W)%32)))
	*I(p.Add(a, v(u(c))+40)) = y
	if y == -1 {
		goto e
	}
	if 37 < u(T) {
		goto e
	}
	Fn58989(m, 1009710, 500625, 82)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	a8 = Fn53157(m, c+64)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto f
	}
	m.G0 = c + 1200
	return
a:
	a5 = i(m.ExcTag)
	bf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a6 = Fn53157(m, c+64)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto f
	}
	{
		m.ExcTag = u(a5)
		m.ExcVals[0] = v(bf)
		m.ExcPending = 1
	}
f:
	return
m:
	be = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, n, i(0), 8))), base.Ui64(j(1))))
	goto b
l:
	bd = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, n, i(0), 8))), base.Ui64(j(1))))
	goto b
k:
	bc = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, n, i(0), 8))), base.Ui64(j(1))))
	goto b
j:
	bb = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, n, i(0), 8))), base.Ui64(j(1))))
	goto b
e:
	aF = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if 37 < u((aF+-1)&(o+68)) {
		goto o
	}
	Fn58989(m, 1009765, 500625, 83)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto c
o:
	Y = *I(p.Add(a, v(u(S))+4))
	Z = y
p:
	if Z == -1 {
		goto q
	}
	aH = Fn56741(m, l0, c+40, c+64)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+48)) = aH
	Fn56767(m, c+48, Y)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	q = *I(p.Add(a, v(u(c))+48))
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 1))))
	z = 8
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 21, 1))))
	aa = aK<<(uint(z)%32) | aL
	*I(p.Add(a, v(u(c))+36)) = aa
	s = *I(p.Add(a, v(u(q))+16))
	ab = 24
	ac = 65280
	A = s<<(uint(ab)%32) | s&ac<<(uint(z)%32) | (i(u(s)>>(uint(z)%32))&ac | i(u(s)>>(uint(ab)%32)))
	*I(p.Add(a, v(u(c))+32)) = A
	if A == -1 {
		goto g
	}
	if 37 < u(aa) {
		goto g
	}
	Fn58989(m, 1009710, 500625, 82)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto c
q:
	Fn56736(m, o+64, c+64)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *I(p.Add(a, u(l0)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 184, 4)))
	Fn56736(m, a2+80, c+64)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Fn57561(m, c+64)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto n
g:
	aN = *I(p.Add(a, k[64]))
	if 38 <= u((aN+-1)&(q+16)) {
		goto r
	}
	Fn58989(m, 1009765, 500625, 83)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto c
r:
	ad = q
	ae = A
s:
	if ae == -1 {
		goto t
	}
	aP = Fn56741(m, l0, c+32, c+64)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+28)) = 0
	*I(p.Add(a, v(u(c))+16)) = aP
	aR = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(c))+24)) = aR
	*I(p.Add(a, v(u(c))+20)) = c + 64
	Fn56767(m, c+16, Y)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn56719(m, c+8, c+16)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	ag = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(c))+32)) = ag
	Fn56744(m, l0, c+64)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	af = Fn56741(m, l0, c+40, c+64)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+48)) = af
	ad = af
	ae = base.I32_wrap_i64(ag)
	goto s
t:
	aW = *I(p.Add(a, v(u(c))+52))
	Fn56736(m, ad+12, aW)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Fn56719(m, c+16, c+48)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ah = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, v(u(c))+40)) = ah
	*I(p.Add(a, v(u(c))+48)) = 0
	Fn56744(m, l0, c+64)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Z = base.I32_wrap_i64(ah)
	goto p
}
func Fn56846(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, af, c, E, F, ag, ah, G, ai, K, L, aj, ak, al, d, t i
	var g, N, O, am, an, ao, P, Q, ap, aq, ar, R, as, w, at, au i
	var av, n, aw, S, ax, ay, o, az, x, aA, T, q, W, X, y, aB i
	var aC, aD, Y, aE, Z, z, aF, aG, aH, aI, r, aJ, A, aK, aa, s i
	var ab, ac, C, aL, aM, ad, D, aN, aO, aP, ae, aQ, aR, aS, aT, aU i
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba i
	var l, e, bb, bc, bd, be, bf, bg, bh, bi j
	_, _, _, _, _, _, _, _, _, _, _ = ag, aj, am, ap, a5, a9, bb, bc, bd, be, bf
	f = 0
	af = m.G0
	c = af - 1216
	m.G0 = c
	E = c + 88
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 4))) = f
	F = c + 100
	*I(p.Add(a, u(E))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 620, 4))) = f
	*J(p.Add(a, v(u(c))+612)) = l
	*I(p.Add(a, v(u(c))+84)) = F
	ag = 92
	ah = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(92), 4)))))
	G = 1
	ai = ah + G
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(92), 4))), u(ai))
	K = c + 632
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c+640)), 0, 4))) = f
	L = c + 644
	*I(p.Add(a, u(K))) = L
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 624, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1164, 4))) = f
	*J(p.Add(a, v(u(c))+1156)) = l
	*I(p.Add(a, v(u(c))+628)) = L
	aj = 636
	ak = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(636), 4)))))
	al = ak + G
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(636), 4))), u(al))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1172, 4))) = f
	*B(p.Add(a, v(u(c))+1170)) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1184, 4))) = f
	d = c + 80
	t = 1
	g = 0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = e
	N = c + 632
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(t)
	*I(p.Add(a, v(u(d))+1084)) = g
	*J(p.Add(a, v(u(d))+1076)) = e
	O = c + 644
	*I(p.Add(a, v(u(d))+548)) = O
	*I(p.Add(a, base.MemoryEA(m, v(u(c+640)), 0, 4))) = g
	*I(p.Add(a, u(N))) = O
	am = 556
	an = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	ao = an + t
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(ao))
	*J(p.Add(a, u(d))) = e
	P = c + 88
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = e
	*I(p.Add(a, v(u(d))+540)) = g
	*J(p.Add(a, v(u(d))+532)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 4))) = g
	Q = c + 100
	*I(p.Add(a, v(u(d))+4)) = Q
	*I(p.Add(a, u(P))) = Q
	ap = 12
	aq = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	ar = aq + t
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(ar))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = e
	*H(p.Add(a, v(u(d))+1088)) = h(g)
	*B(p.Add(a, v(u(d))+1090)) = b(g)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	R = *I(p.Add(a, v(u(c))+1180))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 1100, 4)))
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(R<<2+w)), 14862256, 1))))
	if at != 1 {
		goto g
	}
	*I(p.Add(a, v(u(c))+1180)) = w
g:
	if w != 2 {
		goto d
	}
	if R != 2 {
		goto d
	}
	au = i(*B(p.Add(a, v(u(c))+1170)))
	if au != 1 {
		goto h
	}
	av = *I(p.Add(a, v(u(c))+1172))
	n = av<<6&8128 + 18416584
	aw = *I(p.Add(a, base.MemoryEA(m, 18416520, 8200, 4)))
	switch aw + -1 {
	case 0, 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	default:
	}
	bb = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, n, i(0), 8))), base.Ui64(j(1))))
b:
	S = 0
	*I(p.Add(a, v(u(c))+1172)) = S
	*B(p.Add(a, v(u(c))+1170)) = b(S)
h:
	*I(p.Add(a, v(u(c))+1180)) = 2
d:
	Fn56841(m, l0, c+80)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 184, 4)))
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 96, 1))))
	x = 8
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 97, 1))))
	T = az<<(uint(x)%32) | aA
	*I(p.Add(a, v(u(c))+76)) = T
	q = *I(p.Add(a, v(u(o))+92))
	W = 24
	X = 65280
	y = q<<(uint(W)%32) | q&X<<(uint(x)%32) | (i(u(q)>>(uint(x)%32))&X | i(u(q)>>(uint(W)%32)))
	*I(p.Add(a, v(u(c))+72)) = y
	if y == -1 {
		goto e
	}
	if 37 < u(T) {
		goto e
	}
	Fn58989(m, 1009710, 500625, 82)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	a8 = i(m.ExcTag)
	bi = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a9 = Fn53157(m, c+80)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto m
	}
	{
		m.ExcTag = u(a8)
		m.ExcVals[0] = v(bi)
		m.ExcPending = 1
	}
m:
	return 0
l:
	bf = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, n, i(0), 8))), base.Ui64(j(1))))
	goto b
k:
	be = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, n, i(0), 8))), base.Ui64(j(1))))
	goto b
j:
	bd = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, n, i(0), 8))), base.Ui64(j(1))))
	goto b
i:
	bc = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, n, i(0), 8))), base.Ui64(j(1))))
	goto b
e:
	aC = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if 37 < u((aC+-1)&(o+92)) {
		goto n
	}
	Fn58989(m, 1009765, 500625, 83)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto c
n:
	*J(p.Add(a, v(u(c))+64)) = -4294967296
	Y = 0
	*I(p.Add(a, v(u(c))+52)) = Y
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(c))+60)) = aE
	*I(p.Add(a, v(u(c))+56)) = c + 80
	Z = y
	z = Y
o:
	if Z == -1 {
		goto p
	}
	aF = Fn56794(m, l0, c+72, c+80)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+52)) = aF
	aH = Fn56815(m, c+52, c+80)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(c))+52))
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 1))))
	A = 8
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 21, 1))))
	aa = aJ<<(uint(A)%32) | aK
	*I(p.Add(a, v(u(c))+44)) = aa
	s = *I(p.Add(a, v(u(r))+16))
	ab = 24
	ac = 65280
	C = s<<(uint(ab)%32) | s&ac<<(uint(A)%32) | (i(u(s)>>(uint(A)%32))&ac | i(u(s)>>(uint(ab)%32)))
	*I(p.Add(a, v(u(c))+40)) = C
	if C == -1 {
		goto f
	}
	if 37 < u(aa) {
		goto f
	}
	Fn58989(m, 1009710, 500625, 82)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto c
q:
	Fn58989(m, 1009765, 500625, 83)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto c
p:
	Fn56837(m, o+88, c+80)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *I(p.Add(a, u(l0)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 184, 4)))
	Fn56837(m, a2+72, c+80)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Fn57561(m, c+80)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = Fn53157(m, c+80)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	m.G0 = c + 1216
	return z
f:
	aM = *I(p.Add(a, k[64]))
	if u((aM+-1)&(r+16)) < 38 {
		goto q
	}
	ad = C
	D = aH + z
r:
	if ad == -1 {
		goto s
	}
	aN = Fn56794(m, l0, c+40, c+80)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+16)) = aN
	aP = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(c))+24)) = aP
	ae = c + 80
	*I(p.Add(a, v(u(c))+20)) = ae
	aQ = Fn56815(m, c+16, ae)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn56795(m, c+8, c+16)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bg = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(c))+40)) = bg
	Fn56842(m, l0, c+80)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = Fn56794(m, l0, c+72, c+80)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+52)) = aU
	aW = *I(p.Add(a, v(u(c))+40))
	ad = aW
	D = aQ + D
	goto r
s:
	Fn56795(m, c+16, c+52)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	bh = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, v(u(c))+72)) = bh
	*I(p.Add(a, v(u(c))+52)) = 0
	Fn56842(m, l0, c+80)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *I(p.Add(a, v(u(c))+72))
	Z = aZ
	z = D
	goto o
}
func Fn57034(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var W, X, c, Y, Z, aa, ab, ac, g, ad, x, ae, af, ag, ah, ai i
	var aj, ak, al, am, o, q, y, z, an, f, r, A, d, C, ao, ap i
	var D, aq, ar, as, E, F, G, s, H, at, au, av, h, aw, ax, ay i
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, l, aK, aL, aM, aN i
	var aO, aP, aQ, aR, aS, aT, aU, K, L, N, t, O, P, n, Q, aV i
	var R, w, aW, e, aX, aY, aZ, T, a0, a1, a2, a3, a4, a5, a6, V i
	var a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm i
	var bn i
	var bo, bp, bq, br, bs j
	_, _, _, _, _, _, _, _, _, _ = ae, ag, aj, al, aB, aO, a2, bc, bk, bm
	W = 0
	X = m.G0
	c = X - 192
	m.G0 = c
	Y = *I(p.Add(a, base.MemoryEA(m, 0, 18411420, 4)))
	Fn9420(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, k[65]))
	Fn59098(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = i(*B(p.Add(a, base.MemoryEA(m, 0, 18459670, 1))))
	if ac != 1 {
		goto f
	}
	g = Fn52838(m, c+40, 3, 12468)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 11150376
	x = g + 4
	ae = Fn9639(m, x, 349931, 39)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	ag = Fn9639(m, x, 1216738, 22)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	al = Fn59015(m, g)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, u(l0)))
	if o == q {
		t = W
		O = q
		P = o
		goto g
	}
	y = (o - q) >> 2
	z = 0
	an = *I(p.Add(a, k[66]))
	f = z
	r = z
h:
	A = *I(p.Add(a, u(l0)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(A+r)), 0, 4)))
	if f != 0 {
		goto i
	}
	C = y
j:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(A+C<<2+-4)), 0, 4)))
	ap = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ao, i(116), 4)))))
	D = Fn57024(m, ap, d)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if D == 0 {
		goto k
	}
	Fn57033(m, f, 850853)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = 6108
	*I(p.Add(a, v(u(c))+40)) = 512797
	bp = *J(p.Add(a, v(u(c))+40))
	*J(p.Add(a, v(u(c))+16)) = bp
	Fn52839(m, d, c+16)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(192), 4)))))
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(184), 4)))))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 172, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 32, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 48, 4)))
	if H == 0 {
		h = s
		goto d
	}
	at = 0
	au = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, H, i(0), 4)))))
	if au == at {
		h = s
		goto d
	}
	av = *I(p.Add(a, k[64]))
	h = av + s
d:
	aw = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), u(aw))
	ax = base.AtomicLoad32_8u(m, d, i(28))
	if ax != 1 {
		goto l
	}
	ay = 0
	base.AtomicStore32_8(m, d, i(28), ay)
	az = *I(p.Add(a, v(u(d))+4))
	Fn57688(m, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = 0
	aC = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[63])) = aC + 1
l:
	*I(p.Add(a, v(u(c))+32)) = 6114
	*I(p.Add(a, v(u(c))+28)) = 512797
	bq = *J(p.Add(a, v(u(c))+28))
	*J(p.Add(a, v(u(c))+8)) = bq
	aD = *I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4)))
	Fn52839(m, aD+440, c+8)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *I(p.Add(a, k[65]))
	Fn58909(m, aF, d, 3000, E, F, h)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = i(*B(p.Add(a, k[67])))
	if aH != 1 {
		goto m
	}
	Fn58909(m, an, d, 3000, E, F, h)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
m:
	aJ = 0
	l = *I(p.Add(a, k[68]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(440), 4))), u(aJ))
	aK = base.AtomicLoad32_8u(m, l, i(468))
	if aK != 1 {
		goto n
	}
	aL = 0
	base.AtomicStore32_8(m, l, i(468), aL)
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 444, 4)))
	Fn57688(m, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = 0
	aP = *I(p.Add(a, k[63]))
	*I(p.Add(a, k[63])) = aP + 1
n:
	Fn57033(m, f, 1446743)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Fn57032(m, D)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn57033(m, f, 976402)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(116), 4)))))
	Fn57032(m, aT)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	K = f + 1
	if y != K {
		f = K
		r = r + 4
		goto h
	}
	L = *I(p.Add(a, v(u(l0))+4))
	N = *I(p.Add(a, u(l0)))
	t = (L - N) >> 2
	O = N
	P = L
g:
	if t == 0 {
		goto e
	}
	n = O
	Q = t
o:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if aV != l1 {
		goto p
	}
	w = n
q:
	aW = *I(p.Add(a, u(l0)))
	e = Fn57015(m, c+40)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = Fn9639(m, e, 1476842, 30)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	if w != 0 {
		goto r
	}
	T = P
s:
	a0 = Fn8121(m, aY, (T-aW)>>2+1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	a2 = Fn9639(m, a0, 9336351, 2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	Fn57016(m, c+28, e+4)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	a6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 39, 1))))
	if a6 < 0 {
		goto t
	}
	V = c + 28
u:
	Fn57031(m, V)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto v
	}
	bf = i(*S(p.Add(a, v(u(c))+39)))
	if -1 < bf {
		goto w
	}
	bg = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, bg)
	a = m.M
w:
	bh = 1
	*B(p.Add(a, k[69])) = b(bh)
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 4))) = 11176476
	*I(p.Add(a, u(e))) = 11176456
	*I(p.Add(a, v(u(e))+4)) = 11176664
	bi = i(*S(p.Add(a, v(u(e))+47)))
	if -1 < bi {
		goto x
	}
	bj = *I(p.Add(a, v(u(e))+36))
	Fn9058(m, bj)
	a = m.M
x:
	*I(p.Add(a, v(u(e))+4)) = 9686480
	bk = Fn8423(m, e+8)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = Fn8075(m, e+56)
	a = m.M
	bn = m.ExcPending
	if bn == 0 {
		m.G0 = c + 192
		return
	}
a:
	return
c:
	ai = i(m.ExcTag)
	bo = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aj = Fn59015(m, g)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(bo)
		m.ExcPending = 1
	}
	goto a
k:
	Fn58989(m, 318701, 512797, 6169)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	C = f
	goto j
e:
	w = 0
	goto q
p:
	R = Q + -1
	if R != 0 {
		n = n + 4
		Q = R
		goto o
	}
	goto e
b:
	bb = i(m.ExcTag)
	bs = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bc = Fn57017(m, e)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	{
		m.ExcTag = u(bb)
		m.ExcVals[0] = v(bs)
		m.ExcPending = 1
	}
	goto a
r:
	T = w
	goto s
v:
	a8 = i(m.ExcTag)
	br = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 39, 1))))
	if -1 < a9 {
		goto y
	}
	ba = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, ba)
	a = m.M
y:
	{
		m.ExcTag = u(a8)
		m.ExcVals[0] = v(br)
		m.ExcPending = 1
	}
	goto b
t:
	V = a5
	goto u
}
func Fn57420(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int64 {
	a := m.M
	var z, b, A, o, q, B, C, D, E, F, r, c, G, H, s, K i
	var t, L, N, O, e, P, d, Q, w, R, T, W, X, Y, Z, aa i
	var ab, ac, ad, ae, af, ag, ah, f, ai, aj, ak, al, g, am, an, x i
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD i
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT i
	var aU, aV, aW i
	var y, aX, aY, aZ, a0, a1, h, a2, l, a3, a4, n j
	_, _, _, _ = aw, aF, aN, aV
	z = m.G0
	b = z - 32
	m.G0 = b
	y = 1
	A = m.G1
	o = A + 384
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if q == 0 {
		n = y
		goto d
	}
	B = Fn57395(m, q, 859234)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto h
	}
	n = y
d:
	m.G0 = b + 32
	return n
h:
	D = *I(p.Add(a, u(o)))
	E = Fn52798(m, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18411836, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 1679
	*I(p.Add(a, v(u(b))+16)) = 518255
	aX = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(b))+8)) = aX
	Fn52839(m, c+2820, b+8)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+20)) = 1681
	*I(p.Add(a, v(u(b))+16)) = 518255
	aY = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, u(b))) = aY
	Fn52839(m, c+1600, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	s = 0
	K = *I(p.Add(a, base.MemoryEA(m, 0, 18416192, 4)))
	t = base.B2i32(r == s) | base.B2i32(K != s)
	if t != 0 {
		goto e
	}
	L = 0
	N = *I(p.Add(a, k[70]))
	if N == L {
		goto i
	}
	Fn58989(m, 204909, 518255, 1687)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
j:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	aH = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(1600), 4))), u(aH))
	aI = base.AtomicLoad32_8u(m, c, i(1628))
	if aI != 1 {
		goto k
	}
	aJ = 0
	base.AtomicStore32_8(m, c, i(1628), aJ)
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1604, 4)))
	Fn57688(m, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto l
	}
	aN = 0
	aO = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[63])) = aO + 1
k:
	aP = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(2820), 4))), u(aP))
	aQ = base.AtomicLoad32_8u(m, c, i(2848))
	if aQ != 1 {
		goto m
	}
	aR = 0
	base.AtomicStore32_8(m, c, i(2848), aR)
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 2824, 4)))
	Fn57688(m, aS)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto n
	}
	aV = 0
	aW = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[63])) = aW + 1
m:
	n = base.I64_extend_i32_u(t)
	goto d
o:
	*I(p.Add(a, k[71])) = r
	goto e
c:
	ay = i(m.ExcTag)
	a4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	az = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(2820), 4))), u(az))
	aA = base.AtomicLoad32_8u(m, c, i(2848))
	if aA != 1 {
		goto p
	}
	aB = 0
	base.AtomicStore32_8(m, c, i(2848), aB)
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 2824, 4)))
	Fn57688(m, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto q
	}
	aF = 0
	aG = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[63])) = aG + 1
p:
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(a4)
		m.ExcPending = 1
	}
	goto a
b:
	ap = i(m.ExcTag)
	a3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aq = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(1600), 4))), u(aq))
	ar = base.AtomicLoad32_8u(m, c, i(1628))
	if ar != 1 {
		goto r
	}
	as = 0
	base.AtomicStore32_8(m, c, i(1628), as)
	at = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1604, 4)))
	Fn57688(m, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto s
	}
	aw = 0
	ax = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[63])) = ax + 1
r:
	{
		m.ExcTag = u(ap)
		m.ExcVals[0] = v(a3)
		m.ExcPending = 1
	}
	goto c
i:
	e = Fn9012(m, 24)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	d = Fn9646(m, b+16, 1007472)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 11177248
	w = e + 4
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if R < 0 {
		goto t
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = 0
	aZ = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = aZ
	T = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+12)), 0, 4))) = T
g:
	ah = 0
	f = *I(p.Add(a, k[70]))
	*I(p.Add(a, k[70])) = e
	if f == ah {
		g = e
		goto u
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 4, 4)))
	m.T0[aj].(func(*base.Module, i))(m, f)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *I(p.Add(a, k[70]))
	g = al
u:
	h = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, c, i(2856), 8)))))
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	if h&511 == 0 {
		goto v
	}
	l = h
w:
	if v(a2) <= v(l) {
		goto x
	}
	Fn58989(m, 261153, 508444, 50)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	goto j
y:
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = 0
	ae = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < ae {
		goto g
	}
	af = *I(p.Add(a, u(d)))
	ag = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, af, ag&2147483647)
	a = m.M
	goto g
f:
	ad = i(m.ExcTag)
	a1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, e, 24)
	a = m.M
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(a1)
		m.ExcPending = 1
	}
	goto b
t:
	W = *I(p.Add(a, u(d)))
	X = *I(p.Add(a, v(u(d))+4))
	Fn7948(m, w, W, X)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		goto y
	}
	Z = i(m.ExcTag)
	a0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < aa {
		goto z
	}
	ab = *I(p.Add(a, u(d)))
	ac = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, ab, ac&2147483647)
	a = m.M
z:
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(a0)
		m.ExcPending = 1
	}
	goto f
x:
	*J(p.Add(a, v(u(g))+16)) = l
	an = *I(p.Add(a, k[70]))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = an
	x = b + 28
	Fn57138(m, b+16, c+2484, x, x)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	goto o
v:
	l = h | 12
	goto w
s:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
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
l:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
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
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn57792(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var O, c, P, s, g, Q, t, R, S, e, f, w, x, T, V, y i
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al i
	var am, an, ao, ap, z, d, aq, A, C, h, ar, as, l, n, o, D i
	var E, F, G, H, q, K, at, au, av, aw, ax, ay, L, r, az, aA i
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ i
	var N, aK j
	_, _ = av, aA
	O = m.G0
	c = O - 16
	m.G0 = c
	if l1 == 0 {
		goto i
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	switch P + -14 {
	case 0:
		goto j
	default:
	case 2:
		goto k
	}
	Fn58989(m, 868954, 506371, 567)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 16
	return
d:
	*I(p.Add(a, v(u(l1))+24)) = 0
	aJ = *I(p.Add(a, v(u(l1))+28))
	*I(p.Add(a, v(u(l1))+28)) = aJ&-536870912 | 1030
	goto b
e:
	Fn58989(m, 0, 506371, 531)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if u(f+-265) < 6 {
		goto d
	}
	goto e
l:
	Fn58989(m, 1430827, 506371, 504)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn58989(m, 1430827, 506371, 498)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn58989(m, 341670, 506371, 484)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn58989(m, 1003213, 506371, 465)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn58989(m, 427846, 506371, 549)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 1))))
	if an != 0 {
		goto b
	}
	ao = 0
	ap = *I(p.Add(a, base.MemoryEA(m, 0, 18425300, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 20, 4)))
	if z == ao {
		goto p
	}
	d = z
q:
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 1))))
	if aq != 1 {
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 68, 4)))
	switch A + -97 {
	case 0, 3:
		goto r
	case 1, 2:
		goto c
	default:
	}
	if A != 91 {
		goto c
	}
r:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 4)))
	if C == 0 {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 76, 4)))
	if h != ar {
		goto c
	}
	as = *I(p.Add(a, v(u(l1))+72))
	l = 0
	if h == l {
		q = l
		goto g
	}
	n = as
	o = C
	D = h
s:
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if E != F {
		goto t
	}
	G = 1
	H = D + -1
	if H != 0 {
		n = n + G
		o = o + G
		D = H
		goto s
	}
	q = l
g:
	if q == 0 {
		goto u
	}
c:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	if K != 0 {
		d = K
		goto q
	}
p:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = at
	au = *I(p.Add(a, k[66]))
	av = Fn9386(m, au, 1561658, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn58989(m, 427953, 506371, 599)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	if s != 0 {
		goto v
	}
	e = 0
w:
	f = *I(p.Add(a, v(u(l1))+36))
	if 290 < f {
		goto x
	}
	w = f + -42
	if 20 < u(w) {
		goto f
	}
	x = i(1) << (uint(w) % 32)
	if x&43 != 0 {
		goto h
	}
	if x&1835008 == 0 {
		goto f
	}
	goto d
v:
	g = s
y:
	Fn57792(m, l0, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if t != 0 {
		g = t
		goto y
	}
	R = *I(p.Add(a, u(l1)))
	if R != 16 {
		goto o
	}
	S = *I(p.Add(a, v(u(l1))+44))
	e = S
	goto w
a:
	return
z:
	*I(p.Add(a, v(u(l1))+24)) = 4
	ah = i(*B(p.Add(a, v(u(l1))+31)))
	*I(p.Add(a, v(u(l1))+28)) = ah<<24 | 1
	Fn52803(m, 0, c+12, c+8)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	al = *I(p.Add(a, v(u(l1))+28))
	*I(p.Add(a, v(u(l1))+28)) = (aj*5+ak)<<24&520093696 | al&-520093697
	goto b
A:
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 1))))
	if u((ab+-5)&255) <= 251 {
		goto l
	}
	*I(p.Add(a, v(u(l1))+24)) = 4
	ac = i(*B(p.Add(a, v(u(l1))+31)))
	*I(p.Add(a, v(u(l1))+28)) = ac<<24 | 1
	Fn52803(m, 0, c+12, c+8)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	ag = *I(p.Add(a, v(u(l1))+28))
	*I(p.Add(a, v(u(l1))+28)) = (ae*5+af)<<24&520093696 | ag&-520093697
	goto b
B:
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 1))))
	if u((Z+-5)&255) <= 251 {
		goto m
	}
	*I(p.Add(a, v(u(l1))+24)) = 0
	aa = *I(p.Add(a, v(u(l1))+28))
	*I(p.Add(a, v(u(l1))+28)) = aa&-536870912 | 1030
	goto b
C:
	y = l1 + 24
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 1))))
	if W != 6 {
		goto D
	}
	Fn57796(m, y, 1, 4)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
E:
	if e == 0 {
		goto n
	}
	*I(p.Add(a, v(u(l1))+24)) = 0
	V = *I(p.Add(a, v(u(l1))+28))
	*I(p.Add(a, v(u(l1))+28)) = V&-536870912 | 1030
	goto b
h:
	N = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	*J(p.Add(a, v(u(l1))+24)) = N
	if N&1095216660480 == 25769803776 {
		goto b
	}
	Fn58989(m, 774285, 506371, 480)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	switch f + -325 {
	case 0:
		goto d
	case 1:
		goto C
	case 2, 3:
		goto A
	case 4, 5:
		goto B
	case 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto e
	case 16, 17, 18, 19:
		goto z
	default:
	}
	switch f + -291 {
	case 0:
		goto h
	case 1:
		goto E
	default:
		goto e
	}
D:
	Fn57796(m, y, 4, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
u:
	*I(p.Add(a, v(u(l1))+68)) = 92
	ay = 1
	*B(p.Add(a, v(u(l1))+64)) = b(ay)
	*I(p.Add(a, v(u(l1))+40)) = d
	*I(p.Add(a, v(u(l1))+36)) = d
	if l0 == 0 {
		goto F
	}
	L = 0
	*I(p.Add(a, v(u(l1))+48)) = L
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	*I(p.Add(a, v(u(l1))+44)) = r
	if r == L {
		goto G
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 48, 4))) = l1
G:
	*I(p.Add(a, v(u(l0))+100)) = l1
	az = *I(p.Add(a, v(u(l0))+96))
	if az != 0 {
		goto H
	}
	*I(p.Add(a, v(u(l0))+96)) = l1
H:
	aA = 104
	aB = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(104), 4)))))
	aC = aB + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(104), 4))), u(aC))
F:
	aK = *J(p.Add(a, v(u(d))+24))
	*J(p.Add(a, v(u(l1))+24)) = aK
	goto b
t:
	q = E - F
	goto g
}
func Fn58888(m *base.Module) {
	a := m.M
	var am, an, b, ao, K, L, N, o, ap, aq, O, ar, as, q, P, Q i
	var r, s, at, au, t, R, S, w, av, aw, T, ax, V, ay, W, az i
	var aA, X, aB, aC, aD, g, c, aE, Y, aF, h, f, Z, aG, aa, ab i
	var x, aH, ac, ad, ae, y, af, aI, aJ, aK, aL, aM, aN, aO, aP, aQ i
	var aR, z, aS, aT, ag, A, ah, C, ai, l, aj, aU, aV, aW, aX, aY i
	var aZ, D, E, ak, a0, a1, n, F, d, a2, a3, a4, a5, al, e, G i
	var a6, a7, a8, a9, ba, H, bb, bc i
	var bd, be, bf j
	_, _, _ = aQ, a7, bb
	am = 0
	an = m.G0
	b = an - 32
	m.G0 = b
	ao = i(*B(p.Add(a, base.MemoryEA(m, 0, 18515084, 1))))
	if ao == am {
		goto f
	}
	K = *I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 68, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 72, 4)))
	if L == N {
		goto g
	}
	o = L
h:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Fn58889(m, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	O = o + 4
	if O != N {
		o = O
		goto h
	}
g:
	ar = *I(p.Add(a, k[72]))
	Fn52827(m, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	q = *I(p.Add(a, k[72]))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if P == Q {
		X = q
		goto c
	}
	r = P
i:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 28, 4)))
	Fn52830(m, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(s))+28))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if R == S {
		V = t
		goto j
	}
	w = R
k:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	Fn58889(m, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	T = w + 4
	if T != S {
		w = T
		goto k
	}
	ax = *I(p.Add(a, v(u(s))+28))
	V = ax
j:
	Fn52831(m, V)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	W = r + 4
	if W == Q {
		goto l
	}
	r = W
	goto i
c:
	Fn52836(m, X)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 0
	aC = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = aC
	aD = *I(p.Add(a, k[68]))
	g = 704
m:
	if g == 49856 {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 1114
	*I(p.Add(a, v(u(b))+24)) = 503479
	bd = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, u(b))) = bd
	c = aD + g
	Fn52839(m, c, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	if Y == 0 {
		goto o
	}
	aF = *I(p.Add(a, v(u(b))+16))
	h = Y
	f = aF
p:
	Z = *I(p.Add(a, v(u(b))+20))
	if u(Z) <= u(f) {
		goto q
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = aG
	l = f + 4
d:
	*I(p.Add(a, v(u(b))+16)) = l
	aj = *I(p.Add(a, u(h)))
	if aj != 0 {
		h = aj
		f = l
		goto p
	}
o:
	aU = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), u(aU))
	aV = base.AtomicLoad32_8u(m, c, i(28))
	if aV != 1 {
		goto r
	}
	aW = 0
	base.AtomicStore32_8(m, c, i(28), aW)
	aX = *I(p.Add(a, v(u(c))+4))
	Fn57688(m, aX)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto s
	}
	bb = 0
	bc = *I(p.Add(a, k[63]))
	*I(p.Add(a, k[63])) = bc + 1
r:
	g = g + 192
	goto m
l:
	aA = *I(p.Add(a, k[72]))
	X = aA
	goto c
f:
	Fn58989(m, 465463, 503479, 1086)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	ba = i(m.ExcTag)
	bf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if H == 0 {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = H
	Fn9058(m, H)
	a = m.M
t:
	{
		m.ExcTag = u(ba)
		m.ExcVals[0] = v(bf)
		m.ExcPending = 1
	}
	goto a
n:
	D = *I(p.Add(a, v(u(b))+12))
	E = *I(p.Add(a, v(u(b))+16))
	if E == D {
		goto u
	}
	ak = 62 - base.I32_clz((E-D)>>2)<<1
v:
	Fn58890(m, D, E, ak, 1)
	a = m.M
	a0 = *I(p.Add(a, v(u(b))+16))
	a1 = *I(p.Add(a, v(u(b))+12))
	n = a1
w:
	if n != a0 {
		goto x
	}
	F = *I(p.Add(a, v(u(b))+12))
	if F == 0 {
		goto y
	}
	*I(p.Add(a, v(u(b))+16)) = F
	Fn9058(m, F)
	a = m.M
y:
	m.G0 = b + 32
	return
q:
	aa = *I(p.Add(a, v(u(b))+12))
	ab = f - aa
	x = ab>>2 + 1
	if u(x) < 1073741824 {
		goto z
	}
	Fn57075(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	z = af + ab
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = aS
	aT = *I(p.Add(a, v(u(b))+16))
	ag = *I(p.Add(a, v(u(b))+12))
	A = aT - ag
	ah = z - A
	if A == 0 {
		goto B
	}
	base.MemoryCopy(m, ah, ag, A)
B:
	*I(p.Add(a, v(u(b))+20)) = af + y<<2
	C = z + 4
	*I(p.Add(a, v(u(b))+16)) = C
	ai = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, v(u(b))+12)) = ah
	if ai == 0 {
		l = C
		goto d
	}
	Fn9058(m, ai)
	a = m.M
	l = C
	goto d
e:
	aJ = i(m.ExcTag)
	be = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aK = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), u(aK))
	aL = base.AtomicLoad32_8u(m, c, i(28))
	if aL != 1 {
		goto C
	}
	aM = 0
	base.AtomicStore32_8(m, c, i(28), aM)
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn57688(m, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto D
	}
	aQ = 0
	aR = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[63])) = aR + 1
C:
	{
		m.ExcTag = u(aJ)
		m.ExcVals[0] = v(be)
		m.ExcPending = 1
	}
	goto b
z:
	ac = Z - aa
	ad = ac >> 1
	if u(x) < u(ad) {
		goto E
	}
	ae = x
F:
	if u(ac) < 2147483644 {
		goto G
	}
	y = 1073741823
H:
	af = Fn57076(m, b+12, y, 0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto e
	}
	goto A
E:
	ae = ad
	goto F
G:
	y = ae
	goto H
D:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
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
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ak = 0
	goto v
x:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	a2 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(64), 4)))))
	if a2 == 2 {
		goto I
	}
	a3 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(64), 4)))))
	if a3 != 3 {
		goto J
	}
I:
	a4 = *I(p.Add(a, k[68]))
	Fn55791(m, a4+624, d+48)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
J:
	al = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 76, 4))) = al
	e = *I(p.Add(a, k[68]))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 536, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 4))) = G
	if G == al {
		goto K
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 76, 4))) = d
K:
	*I(p.Add(a, v(u(e))+536)) = d
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 540, 4)))
	if a6 != 0 {
		goto L
	}
	*I(p.Add(a, v(u(e))+540)) = d
L:
	a7 = 544
	a8 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(544), 4)))))
	a9 = a8 + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(544), 4))), u(a9))
	n = n + 4
	goto w
}
func Fn59013(m *base.Module, l0 int32) int32 {
	var b, a i
	if 999 < l0 {
		goto b
	}
	switch l0 + -9 {
	case 0:
		goto c
	case 1:
		a = 116010
		goto a
	case 2:
		goto d
	case 3:
		goto e
	case 4:
		goto f
	case 5, 6:
		goto g
	case 7:
		goto h
	case 8:
		goto i
	case 9:
		goto j
	case 10:
		goto k
	case 11:
		goto l
	case 12:
		goto m
	case 13:
		goto n
	case 14:
		goto o
	default:
	case 21:
		goto p
	case 22:
		goto q
	case 23:
		goto r
	case 24:
		goto s
	case 25:
		goto t
	case 26:
		goto u
	case 27:
		goto v
	case 28:
		goto w
	case 29:
		goto x
	case 30:
		goto y
	case 31:
		goto z
	case 32:
		goto A
	case 33:
		goto B
	case 34:
		goto C
	case 35:
		goto D
	case 36:
		goto E
	case 37:
		goto F
	case 38:
		goto G
	case 39:
		goto H
	case 40:
		goto I
	case 41:
		goto J
	case 42:
		goto K
	case 43:
		goto L
	case 44:
		goto M
	case 45:
		goto N
	case 46:
		goto O
	case 47:
		goto P
	case 48:
		goto Q
	case 49:
		goto R
	case 50:
		goto S
	case 51:
		goto T
	case 52:
		goto U
	case 53:
		goto V
	case 54:
		goto W
	case 55:
		goto X
	case 56:
		goto Y
	case 57:
		goto Z
	case 58:
		goto aa
	case 59:
		goto ab
	case 91:
		goto ac
	case 92:
		goto ad
	case 93:
		goto ae
	case 94:
		goto af
	case 95:
		goto ag
	case 96:
		goto ah
	case 97:
		goto ai
	case 98:
		goto aj
	case 99:
		goto ak
	case 100:
		goto al
	case 101:
		goto am
	case 102:
		goto an
	case 103:
		goto ao
	case 104:
		goto ap
	case 105:
		goto aq
	case 106:
		goto ar
	case 107:
		goto as
	case 108:
		goto at
	case 109:
		goto au
	case 110:
		goto av
	case 111:
		goto aw
	case 112:
		goto ax
	case 113:
		goto ay
	case 114:
		goto az
	case 115:
		goto aA
	case 116:
		goto aB
	case 117:
		goto aC
	}
aD:
	Fn58989(m, 0, 504166, 501)
	b = m.ExcPending
	if b != 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return a
c:
	a = 469073
	goto a
aC:
	return 1215043
aB:
	return 1313801
aA:
	return 1258379
az:
	return 478655
ay:
	return 1296252
aF:
	return 336993
ax:
	return 160413
aG:
	return 351865
ar:
	return 486354
ab:
	return 797613
o:
	return 469360
aa:
	return 439242
aq:
	return 15788
ap:
	return 277349
as:
	return 438928
av:
	return 436624
au:
	return 438862
at:
	return 438792
an:
	return 477666
ao:
	return 287019
am:
	return 399306
ak:
	return 270621
aj:
	return 478776
ah:
	return 315168
ai:
	return 439151
ag:
	return 439199
af:
	return 302272
ae:
	return 66976
ad:
	return 315121
Z:
	return 336847
al:
	return 466526
Y:
	return 411669
X:
	return 98278
W:
	return 386205
V:
	return 87132
U:
	return 345346
T:
	return 278333
aH:
	return 445003
aw:
	return 335451
aI:
	return 335437
S:
	return 321220
ac:
	return 213806
aJ:
	return 317761
aK:
	return 36648
P:
	return 355558
O:
	return 466192
R:
	return 254012
M:
	return 417862
L:
	return 416869
aL:
	return 444957
aM:
	return 41051
aN:
	return 484734
aO:
	return 41422
aP:
	return 41366
aQ:
	return 484708
J:
	return 62142
I:
	return 287177
H:
	return 463438
G:
	return 127515
K:
	return 329136
F:
	return 101332
E:
	return 306354
D:
	return 444936
C:
	return 467844
B:
	return 104693
A:
	return 76400
z:
	return 77121
y:
	return 263403
x:
	return 77144
w:
	return 487524
v:
	return 444837
u:
	return 57464
N:
	return 355493
t:
	return 355578
s:
	return 470199
r:
	return 486216
q:
	return 444920
p:
	return 444688
l:
	return 467805
k:
	return 29152
j:
	return 321894
i:
	return 317438
h:
	return 87932
g:
	return 440375
f:
	return 19285
e:
	return 466890
Q:
	return 270802
d:
	return 213778
n:
	return 137467
m:
	return 163538
b:
	switch l0 + -1000 {
	case 0:
		goto aQ
	case 1:
		goto aP
	case 2:
		goto aO
	case 3:
		goto aN
	case 4:
		goto aM
	default:
	}
	switch l0 + -1500 {
	case 0:
		goto aL
	case 1:
		goto aJ
	case 2:
		goto aK
	case 3:
		goto aG
	case 4:
		goto aH
	default:
	}
	switch l0 + -2000 {
	case 0:
		goto aI
	case 1:
		goto aF
	default:
		goto aD
	}
aE:
	return 0
}
func Fn59658(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var P, ar, k, as, b, e, q, w, at, Q, au, R, t, av, T, U i
	var aw, ax, V, ay, W, x, az, X, r, aA, Y, Z, l, aB, aC, aa i
	var aD, aE, aF, ab, aG, ac, ad, aH, aI, y, z, A, f, ae, aJ, D i
	var c, E, aK, j, aL, aM, F, aN, aO, aP, aQ, aR, aS, aT, aU, aV i
	var aW, n, s, aX, aY, aZ, a0, a1, a2, a3, C, a4, af, a5, d, o i
	var ag, a6, a7, ah, ai, a8, a9, ba, bb, bc, aj, G, bd, be, ak, al i
	var bf, bg, am, bh, an, bi, bj, bk, ao, bl, ap, J, K, bm, L, bn i
	var bo, aq, bp, bq, br, bs, N, O, bt, g i
	_ = aN
	P = 0
	ar = m.G0
	k = ar - 16
	m.G0 = k
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	if P < as {
		g = P
		goto b
	}
	if u(l1) < u(l2) {
		goto o
	}
	g = l1
b:
	m.G0 = k + 16
	return g
o:
	b = l1
e:
	e = b + 1
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	w = q & 255
	if q < 0 {
		goto p
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	D = at
	c = e
	E = w
l:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	j = i(*H(p.Add(a, base.MemoryEA(m, v(u(aK+E<<1)), 0, 2))))
	aL = i(*H(p.Add(a, v(u(l0))+22)))
	if u(j) < u(aL) {
		goto q
	}
	aM = i(*H(p.Add(a, v(u(l0))+30)))
	if u(j) < u(aM) {
		goto r
	}
	if 64511 < u(j) {
		goto s
	}
	F = 0
t:
	aN = base.B2i32(l3 != 1)
	if l3 != 1 {
		goto u
	}
	if F&255 == 0 {
		g = b
		goto b
	}
u:
	aO = Fn59659(m, b, c)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto c
	}
	aQ = Fn59637(m, l5, aO, F&255, l6)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto c
	}
	if aQ == 0 {
		goto f
	}
	if l3 != 1 {
		goto g
	}
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 24, 1))))
	if 2 <= u(aS&255) {
		goto g
	}
m:
	g = c
	goto b
f:
	g = 0
	goto b
p:
	if e == l2 {
		f = e
		goto a
	}
	if u(q) < 4294967264 {
		goto v
	}
	if 4294967279 < u(q) {
		goto w
	}
	Q = w & 15
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 1081431, 1))))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if i(u(au)>>(uint(i(u(R)>>5))%32))&1 == 0 {
		f = e
		goto a
	}
	t = b + 2
	if t == l2 {
		f = t
		goto a
	}
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	T = (av ^ -128) & 255
	if 63 < u(T) {
		f = t
		goto a
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	ax = i(*H(p.Add(a, base.MemoryEA(m, v(u(aw+Q<<7+R&63<<1)), 0, 2))))
	y = U
	z = t
	A = ax + T
h:
	D = y
	c = z + 1
	E = A
	goto l
a:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 12, 4)))
	D = ae
	c = f
	E = aJ + -1
	goto l
v:
	if u(q) < 4294967234 {
		f = e
		goto a
	}
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	ac = (aG ^ -128) & 255
	if 63 < u(ac) {
		f = e
		goto a
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	aI = i(*H(p.Add(a, base.MemoryEA(m, v(u(aH+w&31<<1)), 0, 2))))
	y = ad
	z = e
	A = aI + ac
	goto h
w:
	if 4294967284 < u(q) {
		f = e
		goto a
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	ay = i(*S(p.Add(a, base.MemoryEA(m, v(u(i(u(V)>>4))), 11257516, 1))))
	W = w + -240
	if i(u(ay)>>(uint(W)%32))&1 == 0 {
		f = e
		goto a
	}
	x = b + 2
	if x == l2 {
		f = x
		goto a
	}
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	X = (az ^ -128) & 255
	if 63 < u(X) {
		f = x
		goto a
	}
	r = b + 3
	if r == l2 {
		f = r
		goto a
	}
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	Y = (aA ^ -128) & 255
	if 63 < u(Y) {
		f = r
		goto a
	}
	Z = V&63 | W<<6
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	aB = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 2))))
	if !(u(Z) < u(aB)) {
		aC = *I(p.Add(a, v(u(l))+12))
		y = l
		z = r
		A = aC + -2
		goto h
	}
	aa = X<<6 | Z<<12 | Y
	aD = *I(p.Add(a, v(u(l))+16))
	if aa < aD {
		goto x
	}
	aE = *I(p.Add(a, v(u(l))+12))
	ab = aE + -2
y:
	y = l
	z = r
	A = ab
	goto h
x:
	aF = Fn60021(m, l, aa)
	a = m.M
	ab = aF
	goto y
g:
	if u(c) < u(l2) {
		b = c
		goto e
	}
	g = c
	goto b
d:
	ag = i(*H(p.Add(a, v(u(l0))+10)))
	if u(ag) <= u(d) {
		goto z
	}
	if -1 < o {
		ah = o
		goto A
	}
	a6 = Fn59659(m, b, c)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto c
	}
	ah = a6
A:
	ai = 0
	a8 = Fn59637(m, l5, ah, ai, l6)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto c
	}
	if a8 != 0 {
		goto i
	}
	g = ai
	goto b
q:
	af = -1
	if l3 == 0 {
		d = j
		o = af
		goto d
	}
	a5 = i(*H(p.Add(a, v(u(l0))+18)))
	if u(j) < u(a5&65535) {
		g = b
		goto b
	}
	d = j
	o = af
	goto d
r:
	aT = i(*H(p.Add(a, v(u(l0))+26)))
	if u(aT) <= u(j) {
		d = j
		o = -1
		goto d
	}
	if l3 != 0 {
		g = b
		goto b
	}
	aU = Fn59659(m, b, c)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto c
	}
	aW = i(*H(p.Add(a, v(u(l0))+24)))
	n = aU + i(u(j)>>3) - aW
	s = *I(p.Add(a, v(u(l0))+32))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if 65535 < u(n) {
		goto B
	}
	aY = *I(p.Add(a, u(s)))
	aZ = i(*H(p.Add(a, base.MemoryEA(m, v(u(aY+i(u(n)>>5)&134217726)), 0, 2))))
	C = n&63 + aZ
j:
	a4 = i(*H(p.Add(a, base.MemoryEA(m, v(u(aX+C<<1)), 0, 2))))
	d = a4
	o = n
	goto d
s:
	F = i(u(j) >> 1)
	goto t
c:
	return 0
B:
	if 1114111 < u(n) {
		goto C
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	if n < a0 {
		goto D
	}
	a1 = *I(p.Add(a, v(u(s))+12))
	C = a1 + -2
	goto j
C:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	C = a3 + -1
	goto j
D:
	a2 = Fn60021(m, s, n)
	a = m.M
	C = a2
	goto j
i:
	switch l3 + -1 {
	case 0:
		goto E
	case 1:
		goto F
	default:
		goto g
	}
z:
	if d == ag {
		goto G
	}
	ba = i(*H(p.Add(a, v(u(l0))+12)))
	if d != ba|1 {
		goto H
	}
G:
	if -1 < o {
		aj = o
		goto I
	}
	bb = Fn59659(m, b, c)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto c
	}
	aj = bb
I:
	G = aj + -44032
	bd = base.I32_div_s(G, i(588))
	be = bd + 4352
	*H(p.Add(a, base.MemoryEA(m, v(u(k)), 10, 2))) = h(be)
	ak = 28
	al = base.I32_div_s(G, ak)
	bf = base.I32_rem_s(al, i(21))
	bg = bf + 4449
	*H(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 2))) = h(bg)
	am = G - al*ak
	if am == 0 {
		an = k + 14
		goto J
	}
	bh = am + 4519
	*H(p.Add(a, base.MemoryEA(m, v(u(k)), 14, 2))) = h(bh)
	an = k + 16
J:
	bi = Fn59639(m, l5, k+10, an, l6)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto c
	}
	if bi == 0 {
		goto f
	}
	goto i
H:
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	ao = i(*H(p.Add(a, v(u(l0))+26)))
	bl = i(*H(p.Add(a, v(u(l0))+22)))
	if u(d) < u(ao) {
		goto K
	}
	ap = d - ao + bl
L:
	J = bk + ap&65534
	K = i(*H(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 2))))
	if K&128 == 0 {
		L = 0
		goto M
	}
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(J+-1)), 0, 1))))
	L = bm
M:
	if l3 != 1 {
		goto N
	}
	if L&255 == 0 {
		g = b
		goto b
	}
N:
	bn = Fn59634(m, l5, J+2, K&31, 1, L&255, i(u(K)>>8), l6)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto c
	}
	if bn == 0 {
		goto f
	}
	goto i
K:
	ap = d
	goto L
E:
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 24, 1))))
	if u(bt) < 2 {
		goto m
	}
	if u(c) < u(l2) {
		b = c
		goto e
	}
	g = c
	goto b
F:
	aq = 0
	if d&1 == aq {
		N = aq
		goto k
	}
	if d != 1 {
		goto O
	}
	O = 1
n:
	if O != 0 {
		goto m
	}
	if u(c) < u(l2) {
		b = c
		goto e
	}
	g = c
	goto b
k:
	O = N
	goto n
O:
	if l4 == 0 {
		N = 1
		goto k
	}
	bp = i(*H(p.Add(a, v(u(l0))+22)))
	if u(d) < u(bp) {
		goto P
	}
	bq = i(*H(p.Add(a, v(u(l0))+26)))
	if !(u(bq&65535) <= u(d)) {
		O = base.B2i32(u(d&6) < 3)
		goto n
	}
P:
	br = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	bs = i(*H(p.Add(a, base.MemoryEA(m, v(u(br+d&65534)), 0, 2))))
	N = base.B2i32(u(bs) < 512)
	goto k
}
func Fn60617(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var F, G, aG, aH, aI, aJ, aK, aj, w, x, e, ak, J, aL, o, aM i
	var al, f, b, q, y, W, r, K, aN, aO, aP, L, am, an, ao, ap i
	var z, h, aQ, aR, aq, ar, as, X, j, d, A, Y, N, aS, aT, aU i
	var s, O, t, Z, P, aa, aV, aW, at, ab, aX, aY, aZ, Q, R, au i
	var av, a0, a1, ac, S, T, U, V, aw, ax, ay, az, aA, l, c, n i
	var B, C, aB, D, g, ad, E, aC, aD, a2, a3, aE, a4, a5, a6, ae i
	var af, a7, aF, a8, a9, ag, ah, ai, ba, bb i
	_ = ba
	if l4 == 0 {
		goto b
	}
	if l3 != 0 {
		goto m
	}
	F = 25035
n:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	if G != 0 {
		goto o
	}
	aG = i(*H(p.Add(a, v(u(l0))+22)))
	aH = i(*H(p.Add(a, v(u(l0))+20)))
	aI = *I(p.Add(a, u(l0)))
	aj = l0 + 8
	w = aG
	x = aH
	e = aI
p:
	ak = *I(p.Add(a, v(u(l0))+32))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	aL = *I(p.Add(a, v(u(l0))+24))
	o = m.T0[F].(func(*base.Module, i, i) i)(m, l5, aL)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if l2 <= l1 {
		goto e
	}
	if ak <= l1 {
		goto e
	}
	al = -1
	f = l1
	b = l1
	q = 0
	y = al
	W = al
q:
	r = b + 2048
	if l2 < r {
		goto r
	}
	K = r
s:
	if 65535 < b {
		goto t
	}
	if b&-2048 == 55296 {
		goto u
	}
	z = K
	h = b >> 5
d:
	if h != x {
		goto v
	}
	if q != o {
		goto w
	}
	l = f
	c = r
	n = o
	B = y
	C = x
c:
	aB = base.B2i32(c < l2)
	if l2 <= c {
		D = l
		g = c
		ad = aB
		E = n
		goto f
	}
	if c < ak {
		f = l
		b = c
		q = n
		y = B
		W = C
		goto q
	}
	D = l
	g = c
	ad = aB
	E = n
f:
	if ad != 0 {
		goto x
	}
	if g < l2 {
		goto y
	}
	aC = l2
z:
	aF = aC
A:
	ag = aF
	ah = E
	ai = D
g:
	ba = m.T0[l4].(func(*base.Module, i, i, i, i) i)(m, l5, ai, ag+-1, ah)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
b:
	return
m:
	F = l3
	goto n
o:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 144160, 4)))
	aK = *I(p.Add(a, v(u(G))+v(k[73])))
	aj = G + 144128
	w = aJ
	x = aK
	e = 0
	goto p
a:
	return
e:
	D = l1
	g = l1
	ad = base.B2i32(l1 < l2)
	E = 0
	goto f
r:
	K = l2
	goto s
u:
	am = b & 1024
	an = am + 56320
	if an < l2 {
		goto B
	}
	ao = l2
C:
	if am != 0 {
		goto D
	}
	ap = 2048
E:
	z = ao
	h = ap
	goto d
t:
	if e == 0 {
		goto F
	}
	aN = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+4160+i(u(b)>>10)&4194302)), 0, 2))))
	L = aN
G:
	if L != W {
		z = K
		h = L
		goto d
	}
	if b-f <= 2047 {
		z = K
		h = L
		goto d
	}
	l = f
	c = r
	n = q
	B = y
	C = W
	goto c
F:
	aO = *I(p.Add(a, v(u(l0))+52))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO+i(u(b)>>9)&8388604)), 0, 4)))
	L = aP
	goto G
B:
	ao = an
	goto C
D:
	ap = 1728
	goto E
v:
	aq = 5
	ar = 63
	as = i(u(b)>>(uint(aq)%32)) & ar
	if u(z^b) < 2048 {
		goto H
	}
	X = 64
I:
	if u(X) <= u(as) {
		ax = f
		ay = b
		az = q
		aA = y
		goto J
	}
	j = f
	d = b
	A = q
	Y = y
	N = as
K:
	if e == 0 {
		goto L
	}
	aS = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+h<<1+N<<1)), 0, 2))))
	s = aS << 2
M:
	if s != Y {
		goto h
	}
	if d-j < 32 {
		goto h
	}
	S = j
	T = d + 32
	U = A
	V = Y
i:
	aw = N + 1
	if aw != X {
		j = S
		d = T
		A = U
		Y = V
		N = aw
		goto K
	}
	ax = S
	ay = T
	az = U
	aA = V
J:
	l = ax
	c = ay
	n = az
	B = aA
	C = h
	goto c
w:
	if !(f < b) {
		l = b
		c = r
		n = o
		B = w
		C = x
		goto c
	}
	aQ = m.T0[l4].(func(*base.Module, i, i, i, i) i)(m, l5, f, b+-1, q)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ != 0 {
		l = b
		c = r
		n = o
		B = w
		C = x
		goto c
	}
	goto b
H:
	X = i(u(z)>>(uint(aq)%32)) & ar
	goto I
L:
	aT = *I(p.Add(a, v(u(l0))+52))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT+(N+h)<<2+2176)), 0, 4)))
	s = aU
	goto M
h:
	if s == w {
		goto N
	}
	O = j
	t = d
	Z = J + s<<2
	P = A
	aa = 0
O:
	if J == 0 {
		goto P
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	at = aV
Q:
	ab = m.T0[F].(func(*base.Module, i, i) i)(m, l5, at)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if ab == P {
		Q = O
		R = P
		goto j
	}
	if O < t {
		goto R
	}
	Q = t
	R = ab
j:
	au = t + 1
	av = aa + 2
	if av != 64 {
		O = Q
		t = au
		Z = Z + 4
		P = R
		aa = av
		goto O
	}
	S = Q
	T = au
	U = R
	V = s
	goto i
N:
	if A != o {
		goto S
	}
	ac = j
k:
	S = ac
	T = d + 32
	U = o
	V = w
	goto i
P:
	aW = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+s<<1+aa)), 0, 2))))
	at = aW
	goto Q
R:
	aY = m.T0[l4].(func(*base.Module, i, i, i, i) i)(m, l5, O, t+-1, P)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		goto b
	}
	Q = t
	R = ab
	goto j
S:
	if d <= j {
		ac = d
		goto k
	}
	a0 = m.T0[l4].(func(*base.Module, i, i, i, i) i)(m, l5, j, d+-1, A)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto b
	}
	ac = d
	goto k
T:
	if g <= D {
		ag = l2
		ah = af
		ai = g
		goto g
	}
	a8 = m.T0[l4].(func(*base.Module, i, i, i, i) i)(m, l5, D, g+-1, E)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 == 0 {
		goto b
	}
	ag = l2
	ah = af
	ai = g
	goto g
x:
	if e == 0 {
		goto U
	}
	aD = *I(p.Add(a, v(u(l0))+36))
	if J == 0 {
		goto V
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(J+aD<<2)), 0, 4)))
	ae = a2
l:
	af = m.T0[F].(func(*base.Module, i, i) i)(m, l5, ae)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if af != E {
		goto T
	}
	aF = l2
	goto A
y:
	aC = g
	goto z
U:
	aE = *I(p.Add(a, v(u(l0))+52))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 144128, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 144148, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a4+a5<<2+-16)), 0, 4)))
	ae = a6
	goto l
V:
	a3 = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+aD<<1)), 0, 2))))
	ae = a3
	goto l
}
func Fn62323(m *base.Module, l0 int32, l1 int32) {
	var bS u
	a := m.M
	var N, av, bT, O, bU, a7, bV, bW, bX, a8, aw, a9, b, ba, bb, bY i
	var bc, P, bd, bZ, b0 i
	var Q, c, e, R, S, T, f, V, g, W, h, l, X, n, Y, o j
	var Z, q, be, bf, bg, bh, bi, b1, ax, ay, az, aA, bj, bk, bl, bm j
	var bn, b2, aB, aC, aD, aE, bo, bp, bq, br, bs, b3, aF, aG, aH, aI j
	var bt, bu, bv, bw, bx, b4, r, s, t, w, x, y, z, A, C, D j
	var E, F, G, H, K, L, aa, d, ab, aJ, aK, aL, ac, aM, ad, aN j
	var ae, af, aO, ag, aP, ah, aQ, ai, by, bz, bA, bB, bC, b5, aR, aS j
	var aT, aU, bD, bE, bF, bG, bH, b6, aV, aW, aX, aY, bI, bJ, bK, bL j
	var bM, b7, aZ, a0, a1, a2, bN, bO, bP, bQ, bR, b8, aj, ak, a3, a4 j
	var al, a5, am, a6, an, ao, ap, aq, ar, as, at, au, b9, ca, cb, cc j
	var cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co j
	_ = bU
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	av = 0
i:
	bS++
	if bS&8191 == 0 {
		base.SpinRelax()
	}
	bT = 0
	O = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18576192+av, i(0), 4)))))
	if O == bT {
		goto b
	}
	bU = 68
	a7 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, O, i(68), 4)))))
	bV = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, O, i(68), 4)))))
	bW = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, O, i(72), 4)))))
	if u(N) < u(a7) {
		goto b
	}
	if u(bV+bW*704) <= u(N) {
		goto b
	}
	bX = base.I32_rem_u_s(N-a7, i(704))
	if bX == 0 {
		aw = N
		goto j
	}
b:
	a8 = av + 4
	if a8 != 16384 {
		av = a8
		goto i
	}
	aw = 0
j:
	if aw == 0 {
		goto a
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 404, 4)))
	if 63 < u(a9+-1) {
		goto k
	}
	Q = -1
	c = 0
	b = l1
	ba = a9
	e = Q
	R = c
	bb = 0
	S = c
	T = c
	f = Q
	V = c
	g = Q
	W = c
	h = Q
	l = c
	X = c
	n = c
	Y = c
	o = c
	Z = c
	q = c
l:
	bY = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 1))))
	if bY != 1 {
		r = e
		s = R
		P = bb
		t = S
		w = T
		x = f
		y = V
		z = g
		A = W
		C = h
		D = l
		E = X
		F = n
		G = Y
		H = o
		K = Z
		L = q
		goto d
	}
	be = *J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8)))
	if be == 0 {
		ax = e
		ay = R
		az = S
		aA = q
		goto m
	}
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8)))
	if v(bf) < v(q) {
		goto n
	}
	bg = bf
o:
	bh = *J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8)))
	if v(e) < v(bh) {
		goto p
	}
	bi = bh
q:
	b1 = *J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8)))
	ax = bi
	ay = be + R
	az = b1 + S
	aA = bg
m:
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 8)))
	if bj == 0 {
		aB = T
		aC = f
		aD = o
		aE = Z
		goto r
	}
	bk = *J(p.Add(a, base.MemoryEA(m, v(u(b+104)), 0, 8)))
	if v(bk) < v(o) {
		goto s
	}
	bl = bk
t:
	bm = *J(p.Add(a, base.MemoryEA(m, v(u(b+96)), 0, 8)))
	if v(f) < v(bm) {
		goto u
	}
	bn = bm
v:
	b2 = *J(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 8)))
	aB = b2 + T
	aC = bn
	aD = bl
	aE = bj + Z
r:
	bo = *J(p.Add(a, base.MemoryEA(m, v(u(b+112)), 0, 8)))
	if bo == 0 {
		aF = V
		aG = g
		aH = n
		aI = Y
		goto w
	}
	bp = *J(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8)))
	if v(bp) < v(n) {
		goto x
	}
	bq = bp
y:
	br = *J(p.Add(a, base.MemoryEA(m, v(u(b+128)), 0, 8)))
	if v(g) < v(br) {
		goto z
	}
	bs = br
A:
	b3 = *J(p.Add(a, base.MemoryEA(m, v(u(b+120)), 0, 8)))
	aF = b3 + V
	aG = bs
	aH = bq
	aI = bo + Y
w:
	bc = 1
	bt = *J(p.Add(a, base.MemoryEA(m, v(u(b+144)), 0, 8)))
	if bt == 0 {
		r = ax
		s = ay
		P = bc
		t = az
		w = aB
		x = aC
		y = aF
		z = aG
		A = W
		C = h
		D = l
		E = X
		F = aH
		G = aI
		H = aD
		K = aE
		L = aA
		goto d
	}
	bu = *J(p.Add(a, base.MemoryEA(m, v(u(b+168)), 0, 8)))
	if v(bu) < v(l) {
		goto B
	}
	bv = bu
C:
	bw = *J(p.Add(a, base.MemoryEA(m, v(u(b+160)), 0, 8)))
	if v(h) < v(bw) {
		goto D
	}
	bx = bw
E:
	b4 = *J(p.Add(a, base.MemoryEA(m, v(u(b+152)), 0, 8)))
	r = ax
	s = ay
	P = bc
	t = az
	w = aB
	x = aC
	y = aF
	z = aG
	A = b4 + W
	C = bx
	D = bv
	E = bt + X
	F = aH
	G = aI
	H = aD
	K = aE
	L = aA
d:
	bd = ba + -1
	if bd != 0 {
		b = b + 136
		ba = bd
		e = r
		R = s
		bb = P
		S = t
		T = w
		f = x
		V = y
		g = z
		W = A
		h = C
		l = D
		X = E
		n = F
		Y = G
		o = H
		Z = K
		q = L
		goto l
	}
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8744, 1))))
	if bZ != 0 {
		ab = r
		aJ = s
		aK = t
		aL = w
		ac = x
		aM = y
		ad = z
		aN = A
		ae = C
		af = D
		aO = E
		ag = F
		aP = G
		ah = H
		aQ = K
		ai = L
		goto e
	}
	if P&1 != 0 {
		aj = r
		ak = s
		a3 = t
		a4 = w
		al = x
		a5 = y
		am = z
		a6 = A
		an = C
		ao = D
		ap = E
		aq = F
		ar = G
		as = H
		at = K
		au = L
		goto c
	}
a:
	return
c:
	if ak == 0 {
		goto f
	}
	b9 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = b9 + ak
	ca = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, v(u(l0))+16)) = ca + a3
	cb = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	if v(cb) <= v(aj) {
		goto F
	}
	*J(p.Add(a, v(u(l0))+24)) = aj
F:
	cc = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	if v(au) <= v(cc) {
		goto f
	}
	*J(p.Add(a, v(u(l0))+32)) = au
f:
	if at == 0 {
		goto g
	}
	cd = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = cd + at
	ce = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, v(u(l0))+16)) = ce + a4
	cf = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	if v(cf) <= v(al) {
		goto G
	}
	*J(p.Add(a, v(u(l0))+24)) = al
G:
	cg = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	if v(as) <= v(cg) {
		goto g
	}
	*J(p.Add(a, v(u(l0))+32)) = as
g:
	if ar == 0 {
		goto h
	}
	ch = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = ch + ar
	ci = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, v(u(l0))+16)) = ci + a5
	cj = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	if v(cj) <= v(am) {
		goto H
	}
	*J(p.Add(a, v(u(l0))+24)) = am
H:
	ck = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	if v(aq) <= v(ck) {
		goto h
	}
	*J(p.Add(a, v(u(l0))+32)) = aq
h:
	if ap == 0 {
		goto a
	}
	cl = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = cl + ap
	cm = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, v(u(l0))+16)) = cm + a6
	cn = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	if v(cn) <= v(an) {
		goto I
	}
	*J(p.Add(a, v(u(l0))+24)) = an
I:
	co = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	if v(ao) <= v(co) {
		goto a
	}
	*J(p.Add(a, v(u(l0))+32)) = ao
	goto a
e:
	by = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8752, 8)))
	if by == 0 {
		aR = ab
		aS = aJ
		aT = aK
		aU = ai
		goto J
	}
	bz = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8776, 8)))
	if v(bz) < v(ai) {
		goto K
	}
	bA = bz
L:
	bB = *J(p.Add(a, v(u(l1))+v(k[74])))
	if v(ab) < v(bB) {
		goto M
	}
	bC = bB
N:
	b5 = *J(p.Add(a, v(u(l1))+v(k[75])))
	aR = bC
	aS = by + aJ
	aT = b5 + aK
	aU = bA
J:
	bD = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8784, 8)))
	if bD == 0 {
		aV = aL
		aW = ac
		aX = ah
		aY = aQ
		goto O
	}
	bE = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8808, 8)))
	if v(bE) < v(ah) {
		goto P
	}
	bF = bE
Q:
	bG = *J(p.Add(a, v(u(l1))+v(k[76])))
	if v(ac) < v(bG) {
		goto R
	}
	bH = bG
S:
	b6 = *J(p.Add(a, v(u(l1))+v(k[77])))
	aV = b6 + aL
	aW = bH
	aX = bF
	aY = bD + aQ
O:
	bI = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8816, 8)))
	if bI == 0 {
		aZ = aM
		a0 = ad
		a1 = ag
		a2 = aP
		goto T
	}
	bJ = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8840, 8)))
	if v(bJ) < v(ag) {
		goto U
	}
	bK = bJ
V:
	bL = *J(p.Add(a, v(u(l1))+v(k[78])))
	if v(ad) < v(bL) {
		goto W
	}
	bM = bL
X:
	b7 = *J(p.Add(a, v(u(l1))+v(k[79])))
	aZ = b7 + aM
	a0 = bM
	a1 = bK
	a2 = bI + aP
T:
	bN = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8848, 8)))
	if bN == 0 {
		aj = aR
		ak = aS
		a3 = aT
		a4 = aV
		al = aW
		a5 = aZ
		am = a0
		a6 = aN
		an = ae
		ao = af
		ap = aO
		aq = a1
		ar = a2
		as = aX
		at = aY
		au = aU
		goto c
	}
	bO = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8872, 8)))
	if v(bO) < v(af) {
		goto Y
	}
	bP = bO
Z:
	bQ = *J(p.Add(a, v(u(l1))+v(k[80])))
	if v(ae) < v(bQ) {
		goto aa
	}
	bR = bQ
ab:
	b8 = *J(p.Add(a, v(u(l1))+v(k[81])))
	aj = aR
	ak = aS
	a3 = aT
	a4 = aV
	al = aW
	a5 = aZ
	am = a0
	a6 = b8 + aN
	an = bR
	ao = bP
	ap = bN + aO
	aq = a1
	ar = a2
	as = aX
	at = aY
	au = aU
	goto c
k:
	b0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8744, 1))))
	if b0 != 1 {
		goto a
	}
	aa = -1
	d = 0
	ab = aa
	aJ = d
	aK = d
	aL = d
	ac = aa
	aM = d
	ad = aa
	aN = d
	ae = aa
	af = d
	aO = d
	ag = d
	aP = d
	ah = d
	aQ = d
	ai = d
	goto e
n:
	bg = q
	goto o
p:
	bi = e
	goto q
s:
	bl = o
	goto t
u:
	bn = f
	goto v
x:
	bq = n
	goto y
z:
	bs = g
	goto A
B:
	bv = l
	goto C
D:
	bx = h
	goto E
K:
	bA = ai
	goto L
M:
	bC = ab
	goto N
P:
	bF = ah
	goto Q
R:
	bH = ac
	goto S
U:
	bK = ag
	goto V
W:
	bM = ad
	goto X
Y:
	bP = af
	goto Z
aa:
	bR = ae
	goto ab
}
func Fn64364(m *base.Module, l0 int32, l1 int32) int32 {
	var R u
	a := m.M
	var A, T, c, V, C, W, f, d, X, Y, Z, aa, ab, ac, ad, ae i
	var af, ag, ah, ai, aj, ak, D, x, al, am, E, an, ao, ap, F, g i
	var e, aq, G, y, H, z, ar, as, at, au, av, aw, ax, ay, az, aA i
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ i
	var aR, aS, aT, h, aU, l, aV, K, aW, n, aX, o, aY, L, aZ, q i
	var a0, r, a1, N, a2, s, a3, t, a4, O, a5, a6, a7, a8, a9, ba i
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq i
	var br, bs, P i
	var Q, w, bt, bu j
	_, _, _, _, _, _, _, _, _, _ = Y, aa, ae, ai, an, as, aU, aX, a0, a3
	A = 0
	T = m.G0
	c = T - 128
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 936, 4))) = A
	Q = 0
	*J(p.Add(a, v(u(l0))+672)) = Q
	*J(p.Add(a, v(u(l0))+472)) = Q
	*I(p.Add(a, v(u(l0))+212)) = A
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 952, 4)))
	C = *I(p.Add(a, v(u(l0))+948))
	W = base.I32_div_s(V-C, i(56))
	if u(W) <= u(l1) {
		P = 137
		goto d
	}
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+120)), 0, 4))) = f
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 4))) = f
	*J(p.Add(a, v(u(c))+96)) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4))) = f
	*J(p.Add(a, v(u(c))+80)) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = f
	*J(p.Add(a, v(u(c))+64)) = w
	d = Fn45317(m, c+8, C+l1*56)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	Y = Fn9696(m, c+112, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = Fn9696(m, c+96, d+12)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	ad = *I(p.Add(a, v(u(d))+24))
	ae = Fn9696(m, c+64, d+44)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = 0
	ah = *I(p.Add(a, base.MemoryEA(m, 0, 18381864, 4)))
	ai = Fn9559(m, ah+4, ag)
	a = m.M
	aj = *I(p.Add(a, v(u(c))+112))
	ak = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 123, 1))))
	if ak < 0 {
		goto e
	}
	D = c + 112
f:
	x = Fn45594(m, 18381844, D)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if x == 0 {
		goto g
	}
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 8333, 1))))
	if am != 0 {
		goto h
	}
	E = 9359917
i:
	an = Fn7951(m, c+80, E)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
g:
	ap = 0
	F = *I(p.Add(a, k[82]))
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))) = b(ap)
	g = F + 4
j:
	R++
	if R&16383 == 0 {
		base.SpinRelax()
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	G = 0
	y = e & 2147483647
	if y == 1 {
		goto k
	}
	H = e + -1
l:
	if y == 2147483647 {
		goto m
	}
	z = H
n:
	ar = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), base.Ui32(e), base.Ui32(z)))
	if e != ar {
		goto j
	}
	if z != 0 {
		goto c
	}
	if aq != 0 {
		goto o
	}
	if -1 < e {
		goto c
	}
o:
	as = Fn9368(m, g, y)
	a = m.M
c:
	aT = *I(p.Add(a, v(u(c))+116))
	h = i(*S(p.Add(a, v(u(c))+123)))
	aU = base.B2i32(h < 0)
	if h < 0 {
		goto p
	}
	l = h
q:
	*I(p.Add(a, v(u(l0))+212)) = l
	if l == 0 {
		goto r
	}
	aV = *I(p.Add(a, v(u(c))+112))
	if h < 0 {
		goto s
	}
	K = c + 112
t:
	base.MemoryCopy(m, l0+20, K, l)
r:
	aW = *I(p.Add(a, v(u(c))+100))
	n = i(*S(p.Add(a, v(u(c))+107)))
	aX = base.B2i32(n < 0)
	if n < 0 {
		goto u
	}
	o = n
v:
	*I(p.Add(a, v(u(l0))+472)) = o
	if o == 0 {
		goto w
	}
	aY = *I(p.Add(a, v(u(c))+96))
	if n < 0 {
		goto x
	}
	L = c + 96
y:
	base.MemoryCopy(m, l0+216, L, o)
w:
	*I(p.Add(a, v(u(l0))+476)) = ad
	aZ = *I(p.Add(a, v(u(c))+84))
	q = i(*S(p.Add(a, v(u(c))+91)))
	a0 = base.B2i32(q < 0)
	if q < 0 {
		goto z
	}
	r = q
A:
	*I(p.Add(a, v(u(l0))+672)) = r
	if r == 0 {
		goto B
	}
	a1 = *I(p.Add(a, v(u(c))+80))
	if q < 0 {
		goto C
	}
	N = c + 80
D:
	base.MemoryCopy(m, l0+480, N, r)
B:
	*I(p.Add(a, v(u(l0))+676)) = ac
	a2 = *I(p.Add(a, v(u(c))+68))
	s = i(*S(p.Add(a, v(u(c))+75)))
	a3 = base.B2i32(s < 0)
	if s < 0 {
		goto E
	}
	t = s
F:
	*I(p.Add(a, v(u(l0))+936)) = t
	if t == 0 {
		goto G
	}
	a4 = *I(p.Add(a, v(u(c))+64))
	if s < 0 {
		goto H
	}
	O = c + 64
I:
	base.MemoryCopy(m, l0+680, O, t)
G:
	a5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 55, 1))))
	if -1 < a5 {
		goto J
	}
	a6 = *I(p.Add(a, v(u(d))+44))
	a7 = *I(p.Add(a, v(u(d))+52))
	Fn9018(m, a6, a7&2147483647)
	a = m.M
J:
	a8 = i(*S(p.Add(a, v(u(d))+39)))
	if -1 < a8 {
		goto K
	}
	a9 = *I(p.Add(a, v(u(d))+28))
	ba = *I(p.Add(a, v(u(d))+36))
	Fn9018(m, a9, ba&2147483647)
	a = m.M
K:
	bb = i(*S(p.Add(a, v(u(d))+23)))
	if -1 < bb {
		goto L
	}
	bc = *I(p.Add(a, v(u(d))+12))
	bd = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, bc, bd&2147483647)
	a = m.M
L:
	be = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < be {
		goto M
	}
	bf = *I(p.Add(a, u(d)))
	bg = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, bf, bg&2147483647)
	a = m.M
M:
	bh = i(*S(p.Add(a, v(u(c))+75)))
	if -1 < bh {
		goto N
	}
	bi = *I(p.Add(a, v(u(c))+64))
	bj = *I(p.Add(a, v(u(c))+72))
	Fn9018(m, bi, bj&2147483647)
	a = m.M
N:
	bk = i(*S(p.Add(a, v(u(c))+91)))
	if -1 < bk {
		goto O
	}
	bl = *I(p.Add(a, v(u(c))+80))
	bm = *I(p.Add(a, v(u(c))+88))
	Fn9018(m, bl, bm&2147483647)
	a = m.M
O:
	bn = i(*S(p.Add(a, v(u(c))+107)))
	if -1 < bn {
		goto P
	}
	bo = *I(p.Add(a, v(u(c))+96))
	bp = *I(p.Add(a, v(u(c))+104))
	Fn9018(m, bo, bp&2147483647)
	a = m.M
P:
	bq = i(*S(p.Add(a, v(u(c))+123)))
	if -1 < bq {
		goto Q
	}
	br = *I(p.Add(a, v(u(c))+112))
	bs = *I(p.Add(a, v(u(c))+120))
	Fn9018(m, br, bs&2147483647)
	a = m.M
Q:
	P = 0
d:
	m.G0 = c + 128
	return P
b:
	aG = i(m.ExcTag)
	bu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aH = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 75, 1))))
	if -1 < aH {
		goto R
	}
	aI = *I(p.Add(a, v(u(c))+64))
	aJ = *I(p.Add(a, v(u(c))+72))
	Fn9018(m, aI, aJ&2147483647)
	a = m.M
R:
	aK = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 91, 1))))
	if -1 < aK {
		goto S
	}
	aL = *I(p.Add(a, v(u(c))+80))
	aM = *I(p.Add(a, v(u(c))+88))
	Fn9018(m, aL, aM&2147483647)
	a = m.M
S:
	aN = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 107, 1))))
	if -1 < aN {
		goto T
	}
	aO = *I(p.Add(a, v(u(c))+96))
	aP = *I(p.Add(a, v(u(c))+104))
	Fn9018(m, aO, aP&2147483647)
	a = m.M
T:
	aQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 123, 1))))
	if -1 < aQ {
		goto U
	}
	aR = *I(p.Add(a, v(u(c))+112))
	aS = *I(p.Add(a, v(u(c))+120))
	Fn9018(m, aR, aS&2147483647)
	a = m.M
U:
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(bu)
		m.ExcPending = 1
	}
	return 0
a:
	at = i(m.ExcTag)
	bt = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	au = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 55, 1))))
	if -1 < au {
		goto V
	}
	av = *I(p.Add(a, v(u(d))+44))
	aw = *I(p.Add(a, v(u(d))+52))
	Fn9018(m, av, aw&2147483647)
	a = m.M
V:
	ax = i(*S(p.Add(a, v(u(d))+39)))
	if -1 < ax {
		goto W
	}
	ay = *I(p.Add(a, v(u(d))+28))
	az = *I(p.Add(a, v(u(d))+36))
	Fn9018(m, ay, az&2147483647)
	a = m.M
W:
	aA = i(*S(p.Add(a, v(u(d))+23)))
	if -1 < aA {
		goto X
	}
	aB = *I(p.Add(a, v(u(d))+12))
	aC = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, aB, aC&2147483647)
	a = m.M
X:
	aD = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < aD {
		goto Y
	}
	aE = *I(p.Add(a, u(d)))
	aF = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, aE, aF&2147483647)
	a = m.M
Y:
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(bt)
		m.ExcPending = 1
	}
	goto b
e:
	D = aj
	goto f
h:
	E = x + 8333
	goto i
k:
	H = G
	goto l
m:
	z = G
	goto n
p:
	l = aT
	goto q
s:
	K = aV
	goto t
u:
	o = aW
	goto v
x:
	L = aY
	goto y
z:
	r = aZ
	goto A
C:
	N = a1
	goto D
E:
	t = a2
	goto F
H:
	O = a4
	goto I
}
func Fn65441(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ax, b, ay, az, aA, aB, r, Y, aC, s, t, w, Z, aa, aD, aE i
	var aF, aG, ab, aH, aI, aJ, c, e, aK, ac, aL, ad, ae, aM, n, aN i
	var af, x, y, aO, z, A, C, ag, ah, D, aP, l, E, aQ, F, G i
	var aR, K, L, N, ai, aj, O, aS, f, P, aT, ak, aU, al, aV, am i
	var aW, aX, aY, Q, an, g, R, aZ, ao, ap, a0, a1, aq, a2, a3, T i
	var ar, as, a4, a5, a6, at, au, a7, d, k i
	var U, a8, a9, ba, o, V, q, W, av, aw, X j
	_, _ = aP, aS
	ax = m.G0
	b = ax - 80
	m.G0 = b
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 24, 4)))
	aA = m.T0[az].(func(*base.Module, i, i, i) i)(m, l0, l2, l3)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto c
	}
	U = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = U
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = U
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l2 + aA
	*I(p.Add(a, v(u(b))+12)) = l2
	r = 0
	*I(p.Add(a, v(u(b))+8)) = r
	Y = 14050636
	*I(p.Add(a, v(u(b))+4)) = Y
	*I(p.Add(a, u(b))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = U
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = r
	*I(p.Add(a, v(u(b))+56)) = l2
	*I(p.Add(a, v(u(b))+52)) = r
	*I(p.Add(a, v(u(b))+48)) = l0
	aC = *I(p.Add(a, v(u(l0))+52))
	*I(p.Add(a, v(u(b))+20)) = aC
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = a8
	s = b + 24
	a9 = *J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	ba = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	w = Y
	V = a9
	W = ba
	t = w
	o = V
	q = W
i:
	Z = i(*H(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 2))))
	if Z == 0 {
		goto d
	}
	aa = t + 2
	*I(p.Add(a, v(u(b))+4)) = aa
	d = Z
	k = aa
b:
	av = 63
	aw = 8
	X = (q&av+o)*base.I64_extend_i32_u(i(u(d)>>8)) + q<<(uint(aw)%64) ^ q
	w = k
	V = o + 6
	W = (o+X&av+3)*base.I64_extend_i32_u(d&255) + X<<(uint(aw)%64) ^ X
	t = w
	o = V
	q = W
	goto i
c:
	return
e:
	*J(p.Add(a, u(l4))) = q
	*J(p.Add(a, u(l5))) = o
	m.G0 = b + 80
	return
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = 0
	aD = *I(p.Add(a, v(u(b))+68))
	aE = *I(p.Add(a, v(u(b))+12))
	aF = *I(p.Add(a, v(u(b))+16))
	aG = *I(p.Add(a, v(u(b))+64))
	ab = m.T0[aG].(func(*base.Module, i, i, i, i) i)(m, aD, b+76, aE, aF)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto c
	}
	if ab <= 0 {
		goto e
	}
	aI = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, v(u(b))+12)) = aI + ab
	aJ = *I(p.Add(a, v(u(b))+60))
	*I(p.Add(a, v(u(b))+60)) = aJ + 1
	c = *I(p.Add(a, v(u(b))+76))
	e = *I(p.Add(a, v(u(b))+20))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if u(c) <= u(aK) {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = 0
	ac = 14050636
	*I(p.Add(a, v(u(b))+4)) = ac
	d = 65533
	k = ac
	goto b
f:
	au = at & 65535
	if au == 0 {
		goto e
	}
	a7 = *I(p.Add(a, v(u(b))+4))
	d = au
	k = a7
	goto b
k:
	a4 = *I(p.Add(a, v(u(b))+60))
	a5 = *I(p.Add(a, v(u(b))+72))
	*I(p.Add(a, v(u(b))+60)) = a4 + a5
	a6 = i(*H(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 2))))
	at = a6
	goto f
l:
	d = aq + 64448
	k = s
	goto b
g:
	as = T + 2
	*I(p.Add(a, v(u(b))+4)) = as
	d = ar
	k = as
	goto b
j:
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 1))))
	if aL != 1 {
		g = c
		R = e
		goto h
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(ad+c&4095)), 0, 1))))
	if -1 < ae {
		goto a
	}
	aM = *I(p.Add(a, v(u(b))+4))
	if aM == 14050636 {
		goto a
	}
	n = *I(p.Add(a, v(u(b))+44))
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad+n&4095)), 0, 1))))
	if aN&64 == 0 {
		goto a
	}
	af = *I(p.Add(a, v(u(e))+28))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	if x == y {
		goto a
	}
	aO = base.I32_div_s(y-x, i(84))
	z = x
	A = aO
m:
	C = i(u(A) >> 1)
	ag = 84
	ah = z + C*ag
	D = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	aP = base.B2i32(u(D) < u(c))
	if u(D) < u(c) {
		goto n
	}
	l = z
o:
	if u(D) < u(c) {
		goto p
	}
	E = C
q:
	if E != 0 {
		z = l
		A = E
		goto m
	}
	if l == y {
		goto a
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if aQ != c {
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	if F == G {
		goto a
	}
	aR = base.I32_div_s(G-F, i(84))
	K = aR
	L = F
r:
	N = i(u(K) >> 1)
	ai = 84
	aj = L + N*ai
	O = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	aS = base.B2i32(u(O) < u(n))
	if u(O) < u(n) {
		goto s
	}
	f = L
t:
	if u(O) < u(n) {
		goto u
	}
	P = N
v:
	if P != 0 {
		K = P
		L = f
		goto r
	}
	if f == G {
		goto a
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if aT != n {
		goto a
	}
	ak = *I(p.Add(a, u(b)))
	aU = *I(p.Add(a, u(e)))
	if aU != 2 {
		goto w
	}
	*I(p.Add(a, v(u(b))+52)) = 7
	al = f + ak<<1 + 34
x:
	*I(p.Add(a, v(u(b))+44)) = 0
	*I(p.Add(a, v(u(b))+8)) = 3
	*I(p.Add(a, v(u(b))+4)) = al
	aV = i(*H(p.Add(a, base.MemoryEA(m, v(u(f+ak<<1)), 28, 2))))
	at = aV
	goto f
h:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 20, 4)))
	ao = i(u(g) >> 8)
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(aZ+ao<<2)), 0, 4)))
	if ap != 0 {
		goto y
	}
	a0 = 0
	*H(p.Add(a, v(u(b))+26)) = h(a0)
	*I(p.Add(a, v(u(b))+8)) = 3
	*I(p.Add(a, v(u(b))+4)) = s
	a1 = g | 32768
	*H(p.Add(a, v(u(b))+24)) = h(a1)
	if u(g+-13312) < 6582 {
		d = 64384
		k = s
		goto b
	}
	aq = i(u(g) >> 15)
	if 20901 < u(g+-19968) {
		goto l
	}
	d = aq | 64320
	k = s
	goto b
a:
	if ae&1 == 0 {
		Q = c
		an = e
		goto z
	}
	am = Fn65415(m, b, c, b+72)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto c
	}
	if am != 0 {
		goto k
	}
	aX = *I(p.Add(a, v(u(b))+20))
	aY = *I(p.Add(a, v(u(b))+76))
	Q = aY
	an = aX
z:
	*I(p.Add(a, v(u(b))+44)) = Q
	g = Q
	R = an
	goto h
n:
	l = ah + ag
	goto o
p:
	E = A + (C ^ -1)
	goto q
s:
	f = aj + ai
	goto t
u:
	P = K + (N ^ -1)
	goto v
w:
	al = f + 30
	goto x
y:
	a2 = *I(p.Add(a, v(u(R))+12))
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a2+ao)), 0, 1))))
	*I(p.Add(a, v(u(b))+8)) = 768
	T = ap + a3*(g&255)<<1
	*I(p.Add(a, v(u(b))+4)) = T
	ar = i(*H(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 2))))
	if ar == 0 {
		goto d
	}
	goto g
	goto g
}
