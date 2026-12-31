package p184

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p183"
	"sync/atomic"
	p "unsafe"
)

func Fn980(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, e, o, G, H, q, r, J, f, K, L, N, s, O, P, Q i
	var R, g, S, T, U, V, W, t, w, x, y, X, Y, h, Z, aa i
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, k, al, am, z, A, an i
	var ao, C, D, d, l, ap, aq, ar, as, at, b, au, av, aw, E, ax i
	var ay, c i
	var az, n j
	F = m.G0
	e = F - 16
	m.G0 = e
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 116, 4)))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 40, 1))))
	if H&8 != 0 {
		goto d
	}
	q = *I(p.Add(a, u(o)))
	if q < 772 {
		goto d
	}
	if q == 65536 {
		goto d
	}
	f = 1
	n = 771
f:
	K = Fn3788(m, l1, n, 2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto i
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1840, 4)))
	if N == 1 {
		goto j
	}
	s = l0 + 224
k:
	O = Fn3792(m, l1, s, 32)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto l
	}
i:
	Fn2571(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn2573(m, 523954, 2494, 254775)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	g = 0
	Fn863(m, l0, 80, 786691, g, g)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = g
b:
	m.G0 = e + 16
	return c
d:
	r = 1
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1840, 4)))
	if J == r {
		f = r
		n = 771
		goto f
	}
	az = j(*I(p.Add(a, v(u(l0))+36)))
	f = 0
	n = az
	goto f
l:
	T = *I(p.Add(a, v(u(l0))+4))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 40, 1))))
	if U&2 != 0 {
		goto g
	}
	V = *I(p.Add(a, v(u(l0))+936))
	if V != 0 {
		goto g
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1880, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 584, 4))) = 0
g:
	if f == 0 {
		goto m
	}
	w = l0 + 1932
	x = l0 + 1900
n:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if u(y) < 33 {
		goto o
	}
	Fn2571(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn2573(m, 523954, 2529, 254775)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	h = 0
	Fn863(m, l0, 80, 786691, h, h)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		c = h
		goto b
	}
a:
	return 0
j:
	s = 9374768
	goto k
m:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1880, 4)))
	w = t + 584
	x = t + 588
	goto n
o:
	aa = Fn3793(m, l1, x, y, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto h
	}
	ac = *I(p.Add(a, v(u(l0))+604))
	ad = *I(p.Add(a, v(u(l0))+12))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 96, 4)))
	af = m.T0[ae].(func(*base.Module, i, i, i) i)(m, ac, l1, e+12)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto h
	}
	ah = Fn3788(m, l1, 0, 1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto p
	}
h:
	Fn2571(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn2573(m, 523954, 2547, 254775)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	k = 0
	Fn863(m, l0, 80, 786691, k, k)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	c = k
	goto b
p:
	am = *I(p.Add(a, v(u(l0))+1840))
	if am == 1 {
		d = 2048
		goto e
	}
	z = 256
	A = *I(p.Add(a, v(u(l0))+12))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 116, 4)))
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 40, 1))))
	if ao&8 != 0 {
		d = z
		goto e
	}
	C = *I(p.Add(a, u(A)))
	if C < 772 {
		d = z
		goto e
	}
	if C == 65536 {
		goto q
	}
	D = 512
r:
	d = D
e:
	l = 0
	ap = Fn719(m, l0, l1, d, l, l)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		c = l
		goto b
	}
	ar = *I(p.Add(a, v(u(l0))+1840))
	if ar != 1 {
		goto s
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1880, 4)))
	Fn456(m, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	b = 0
	*I(p.Add(a, v(u(l0))+936)) = b
	*I(p.Add(a, v(u(l0))+1880)) = b
	au = Fn966(m, l0, b, b, b, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		goto c
	}
	c = b
	goto b
q:
	D = 256
	goto r
c:
	c = 1
	goto b
s:
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1936, 1))))
	if aw&1 != 0 {
		goto c
	}
	E = 0
	ax = Fn139(m, l0, E)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		c = E
		goto b
	}
	goto c
	goto c
}
func Fn1804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var F, aG, k, G, aH, aI, H, aJ, aK, g, c, aL, aM, aN, aa, aO i
	var aP, aQ, b, aR, ab, aS, h, aT, y, aU, j, aV, z, ac, aW, aX i
	var q, J, r, aY, ad, ae, af, A, l, K, L, ag, aZ, N, a0, a1 i
	var a2, ah, ai, a3, a4, a5, O, a6, s, P, t, a7, aj, ak, al, C i
	var n, Q, R, am, a8, S, a9, ba, bb, an, ao, bc, bd, be, T, bf i
	var U, bg, bh, w, V, x, bi, ap, aq, ar, D, o, W, X, as, bj i
	var Y, bk, bl, bm, at, au, bn, bo, bp, Z, av, aw, bq, br, bs, bt i
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ i
	var bK, ax, ay, bL, bM, bN, bO, bP, bQ, az, bR, bS, bT, bU, bV, bW i
	var bX, aA, E, aB, d, e, f, bY, bZ, aC, b0, b1, b2, aD, aE, aF i
	var b3, b4 i
	_, _, _ = aZ, a8, bj
	F = 0
	aG = m.G0
	k = aG - 16
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = F
	G = 101
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if aH == F {
		E = G
		goto c
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	if aI == 0 {
		E = G
		goto c
	}
	H = 0
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	if aJ == H {
		d = G
		e = H
		f = H
		goto b
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 68, 4)))
	if aK != 0 {
		goto k
	}
	E = 111
c:
	aB = 0
	d = E
	e = aB
	f = aB
b:
	Fn2571(m)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	Fn2573(m, 526140, 195, 77379)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aC = 0
	Fn2574(m, 10, d, aC, aC)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	Fn1812(m, f)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = *I(p.Add(a, v(u(k))+12))
	aD = F
	aE = e
	aF = b2
l:
	Fn1420(m, aE)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	Fn1360(m, aF)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	m.G0 = k + 16
	return aD
k:
	g = 524291
	c = Fn1811(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if c == 0 {
		E = g
		goto c
	}
	aM = Fn1365(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = aM
	aa = Fn1365(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = aa
	aP = *I(p.Add(a, u(c)))
	if aP == 0 {
		goto d
	}
	if aa == 0 {
		goto d
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	b = Fn1416(m, aQ)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	ab = Fn1423(m, b)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	h = Fn1423(m, b)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	y = Fn1423(m, b)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	j = Fn1423(m, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if j == 0 {
		d = g
		e = b
		f = c
		goto b
	}
	z = l1
	ac = 0
m:
	aW = Fn1805(m, l2, b, k+12, c, l0, z, l3, l4, l5, l6)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		d = g
		e = b
		f = c
		goto b
	}
	q = *I(p.Add(a, v(u(l2))+12))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	r = J + -1
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 1))))
	if aY&4 == 0 {
		goto n
	}
	ad = *I(p.Add(a, v(u(q))+8))
	ae = 0
	if ae < ad {
		goto o
	}
	af = ae
p:
	A = 0
	l = A
	K = A
	L = A
	ag = A
q:
	if af == l {
		goto r
	}
	aZ = base.B2i32(r == l)
	if r == l {
		goto s
	}
	N = ag
t:
	a0 = *I(p.Add(a, u(q)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0+K)), 0, 4)))
	a2 = Fn1357(m, a1)
	a = m.M
	if r == l {
		goto u
	}
	ah = 0
v:
	l = l + 1
	K = K + 4
	L = (N^-1)&32 + L + ah
	ag = N
	goto q
a:
	return 0
d:
	d = g
	e = 0
	f = c
	goto b
h:
	d = 116
	e = b
	f = c
	goto b
i:
	bg = Fn1374(m, l0, U, ab)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg == 0 {
		d = g
		e = b
		f = c
		goto b
	}
w:
	w = *I(p.Add(a, v(u(l2))+12))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	x = V + -1
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 1))))
	if bi&4 == 0 {
		goto x
	}
	ap = *I(p.Add(a, v(u(w))+8))
	aq = 0
	if aq < ap {
		goto y
	}
	ar = aq
z:
	D = 0
	o = D
	W = D
	X = D
	as = D
A:
	if ar == o {
		goto B
	}
	bj = base.B2i32(x == o)
	if x == o {
		goto C
	}
	Y = as
D:
	bk = *I(p.Add(a, u(w)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk+W)), 0, 4)))
	bm = Fn1357(m, bl)
	a = m.M
	if x == o {
		goto E
	}
	at = 0
F:
	o = o + 1
	W = W + 4
	X = (Y^-1)&32 + X + at
	as = Y
	goto A
e:
	a6 = base.I32_div_s(O+7, i(8))
	if z <= a6 {
		U = z
		goto i
	}
	s = *I(p.Add(a, v(u(l2))+12))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	t = P + -1
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 1))))
	if a7&4 == 0 {
		goto G
	}
	aj = *I(p.Add(a, v(u(s))+8))
	ak = 0
	if ak < aj {
		goto H
	}
	al = ak
I:
	C = 0
	n = C
	Q = C
	R = C
	am = C
J:
	if al == n {
		goto K
	}
	a8 = base.B2i32(t == n)
	if t == n {
		goto L
	}
	S = am
M:
	a9 = *I(p.Add(a, u(s)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9+Q)), 0, 4)))
	bb = Fn1357(m, ba)
	a = m.M
	if t == n {
		goto N
	}
	an = 0
O:
	n = n + 1
	Q = Q + 4
	R = (S^-1)&32 + R + an
	am = S
	goto J
n:
	if J != 0 {
		goto P
	}
	O = 0
	goto e
o:
	af = ad
	goto p
r:
	if J != 0 {
		goto Q
	}
	ai = 0
R:
	O = ai
	goto e
s:
	N = -1
	goto t
u:
	ah = a2
	goto v
Q:
	ai = L
	goto R
P:
	a3 = *I(p.Add(a, u(q)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3+r<<2)), 0, 4)))
	a5 = Fn1357(m, a4)
	a = m.M
	O = a5 + r<<5
	goto e
f:
	bf = base.I32_div_s(T+7, i(8))
	U = bf
	goto i
G:
	if P != 0 {
		goto S
	}
	T = 0
	goto f
H:
	al = aj
	goto I
K:
	if P != 0 {
		goto T
	}
	ao = 0
U:
	T = ao
	goto f
L:
	S = -1
	goto M
N:
	an = bb
	goto O
T:
	ao = R
	goto U
S:
	bc = *I(p.Add(a, u(s)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc+t<<2)), 0, 4)))
	be = Fn1357(m, bd)
	a = m.M
	T = be + t<<5
	goto f
V:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	*I(p.Add(a, v(u(h))+16)) = bt | 4
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 4)))
	*I(p.Add(a, v(u(y))+16)) = bu | 4
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 4)))
	*I(p.Add(a, v(u(j))+16)) = bv | 4
	bw = *I(p.Add(a, v(u(l2))+68))
	bx = *I(p.Add(a, v(u(l2))+12))
	by = Fn1447(m, j, h, bw, bx, b)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by == 0 {
		d = g
		e = b
		f = c
		goto b
	}
	bA = *I(p.Add(a, u(c)))
	bB = *I(p.Add(a, v(u(l2))+12))
	bC = Fn1447(m, j, j, bA, bB, b)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC == 0 {
		d = g
		e = b
		f = c
		goto b
	}
	bE = *I(p.Add(a, v(u(l2))+12))
	bF = Fn1447(m, y, h, ab, bE, b)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF == 0 {
		d = g
		e = b
		f = c
		goto b
	}
	bH = *I(p.Add(a, v(u(c))+4))
	bI = *I(p.Add(a, v(u(l2))+12))
	bJ = Fn1443(m, bH, j, y, bI)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ == 0 {
		d = g
		e = b
		f = c
		goto b
	}
	ax = *I(p.Add(a, v(u(c))+4))
	ay = *I(p.Add(a, v(u(k))+12))
	bL = *I(p.Add(a, v(u(l2))+12))
	bM = Fn1447(m, ax, ax, ay, bL, b)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM == 0 {
		d = g
		e = b
		f = c
		goto b
	}
	bO = *I(p.Add(a, v(u(l2))+12))
	bP = Fn1452(m, h, h, bO, b)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bP == 0 {
		d = g
		e = b
		f = c
		goto b
	}
	az = *I(p.Add(a, v(u(c))+4))
	bR = *I(p.Add(a, v(u(l2))+12))
	bS = Fn1447(m, az, az, h, bR, b)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if bS == 0 {
		d = g
		e = b
		f = c
		goto b
	}
	bU = *I(p.Add(a, u(c)))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 4, 4)))
	if bV == 0 {
		goto j
	}
	bW = *I(p.Add(a, v(u(c))+4))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 4, 4)))
	if bX == 0 {
		goto j
	}
	aD = c
	aE = b
	aF = ay
	goto l
g:
	av = -1
	aw = 0
	bq = Fn1677(m, h, Z+av, av, aw, aw, b)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq == 0 {
		d = g
		e = b
		f = c
		goto b
	}
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if bs == 0 {
		goto w
	}
	goto V
x:
	if V != 0 {
		goto W
	}
	Z = 0
	goto g
y:
	ar = ap
	goto z
B:
	if V != 0 {
		goto X
	}
	au = 0
Y:
	Z = au
	goto g
C:
	Y = -1
	goto D
E:
	at = bm
	goto F
X:
	au = X
	goto Y
W:
	bn = *I(p.Add(a, u(w)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn+x<<2)), 0, 4)))
	bp = Fn1357(m, bo)
	a = m.M
	Z = bp + x<<5
	goto g
j:
	aA = ac + 1
	if aA != 10 {
		z = U
		ac = aA
		goto m
	}
	goto h
	goto h
}
func Fn3830(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, y, f, z, b, A, B, g, C, E, F, G, H, K, h, L i
	var N, O, P, k, Q, R, l, S, T, V, n, W, X, o, Y, Z i
	var aa, ab, q, ac, ad, r, ae, af, ag, s, ah, ai, aj, t, ak i
	var w, e j
	var c d
	if l0 == 0 {
		goto c
	}
	if l1 != 0 {
		goto d
	}
c:
	Fn2571(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn2573(m, 523578, 549, 1065812)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 15, 786690, f, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return 0
d:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn2573(m, 523578, 554, 1065812)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 15, 786690, g, g)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		return 0
	}
a:
	return 0
e:
	E = *I(p.Add(a, v(u(l0))+4))
	switch E + -1 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	default:
	}
	Fn2571(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn2573(m, 523578, 623, 1065812)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	t = 0
	Fn2574(m, 15, 129, t, t)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	return 0
h:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if ab != 8 {
		goto i
	}
	c = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	if base.F64_ge(c, d(0)) == 0 {
		goto b
	}
	if base.F64_le(c, d(4.294967295e+09)) == 0 {
		goto b
	}
	q = base.I32_trunc_sat_f64_u(c)
	if base.F64_ne(c, base.F64_convert_i32_u(q)) != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = q
	return 1
f:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	switch P + -4 {
	case 0:
		goto j
	default:
	case 4:
		goto k
	}
	Z = Fn3831(m, l0, l1, 4)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	return Z
g:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	switch F + -4 {
	case 0:
		goto l
	default:
	case 4:
		goto m
	}
	N = Fn3831(m, l0, l1, 4)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return N
m:
	w = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	if 4294967295 < v(w) {
		goto n
	}
	*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = u(w)
	return 1
l:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = G
	return 1
n:
	Fn2571(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn2573(m, 523578, 572, 1065812)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 15, 126, h, h)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return 0
k:
	e = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	if 4294967295 < v(e) {
		goto o
	}
	*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = u(e)
	return 1
j:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if !(k < 0) {
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = k
		return 1
	}
	Fn2571(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn2573(m, 523578, 589, 1065812)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	l = 0
	Fn2574(m, 15, 125, l, l)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	return 0
o:
	Fn2571(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if -1 < e {
		goto p
	}
	Fn2573(m, 523578, 598, 1065812)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	n = 0
	Fn2574(m, 15, 125, n, n)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	return 0
p:
	Fn2573(m, 523578, 600, 1065812)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	o = 0
	Fn2574(m, 15, 126, o, o)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return 0
i:
	Fn2571(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn2573(m, 523578, 619, 1065812)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	s = 0
	Fn2574(m, 15, 130, s, s)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	return 0
b:
	Fn2571(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn2573(m, 523578, 616, 1065812)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	r = 0
	Fn2574(m, 15, 123, r, r)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	return 0
}
func Fn4679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var aa, f, ab, ac, G, ad, g, ae, af, ag, H, ah, ai, aj, ak, al i
	var q, J, K, L, N, h, r, O, am, an, P, s, ao, j, ap, aq i
	var t, Q, ar, as, R, d, w, e, x, y, z, S, T, U, A, at i
	var k, au, av, l, V, W, X, C, n, aw, o, ax, ay, D, c, Y i
	var az, aA, aB, aC, aD, aE, Z, aF, E, aG, F i
	aa = m.G0
	f = aa - 256
	m.G0 = f
	if l4 < 1 {
		goto c
	}
	if l2 < 1 {
		goto c
	}
	if l5 == l4 {
		goto f
	}
c:
	Fn2571(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn2573(m, 532353, 419, 1063008)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	G = 0
	Fn2574(m, 4, 786691, G, G)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	F = -1
d:
	m.G0 = f + 256
	return F
f:
	g = Fn3730(m, l5, 532353, 424)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if g != 0 {
		goto g
	}
	Fn2571(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn2573(m, 532353, 426, 1063008)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	H = 0
	Fn2574(m, 4, 786688, H, H)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		F = -1
		goto d
	}
a:
	return 0
g:
	ai = Fn4680(m, l0, g, l5, 426293, 7, l6, l5<<3&65528)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai < 0 {
		goto e
	}
	ak = Fn4680(m, l0, f, 256, 331605, 6, l6, 2048)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak < 0 {
		goto e
	}
	q = (l5 + 65526) & 65535
	J = i(u(q)>>1) | q
	K = i(u(J)>>2) | J
	L = i(u(K)>>4) | K
	N = 0
	h = N
	r = N
h:
	if 255 < u(h) {
		goto i
	}
	O = f + h
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(O+1)), 0, 1))))
	P = (am<<8 | an) & (i(u(L)>>8) | L)
	if u(P) < u(q) {
		goto j
	}
	s = 0
k:
	ao = m.G0
	j = ao - 16
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4))) = s
	ap = *I(p.Add(a, v(u(j))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4))) = s ^ -1
	aq = *I(p.Add(a, v(u(j))+12))
	h = h + 2
	r = aq&r | ap&P
	goto h
b:
	Fn3734(m, g, 532353, 521)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	F = E
	goto d
e:
	Fn2571(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn2573(m, 532353, 520, 1063008)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Z = 0
	Fn2574(m, 4, 786691, Z, Z)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	E = -1
	goto b
i:
	t = 2
	if t < l5 {
		goto l
	}
	Q = t
m:
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 1, 1))))
	as = i(*B(p.Add(a, u(l3))))
	R = 0
	w = R
	x = t
	z = R
	d = w
	e = x
	y = z
n:
	if Q == e {
		goto o
	}
	S = -1
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+e)), 0, 1))))
	if T != 0 {
		goto p
	}
	U = S
q:
	if T != 0 {
		goto r
	}
	A = y ^ S
s:
	at = m.G0
	k = at - 16
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4))) = A
	au = *I(p.Add(a, v(u(k))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = A ^ -1
	av = *I(p.Add(a, v(u(k))+12))
	w = av&d | au&e
	x = e + 1
	z = U
	d = w
	e = x
	y = z
	goto n
j:
	s = -1
	goto k
l:
	Q = l5
	goto m
o:
	l = 0
	if ar&255 == 2 {
		goto t
	}
	V = l
u:
	if as&255 != 0 {
		goto v
	}
	W = V
w:
	X = d + 1
	C = l5 - X
	if l2-C^C|(C^l2)^l2 < 0 {
		goto x
	}
	n = W
y:
	aw = m.G0
	o = aw - 16
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = n
	ax = *I(p.Add(a, v(u(o))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4))) = n ^ -1
	ay = *I(p.Add(a, v(u(o))+12))
	D = ay&(l5-r) | ax&X
	c = l
z:
	if l5 <= D+c {
		E = c
		goto b
	}
	if l2 <= c {
		E = c
		goto b
	}
	Y = 255
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+D+c)), 0, 1))))
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+D+c)), 0, 1))))
	aB = Fn4677(m, n&Y, az, aA)
	a = m.M
	aC = aB & Y
	*B(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 1))) = b(aC)
	c = c + 1
	goto z
p:
	U = y
	goto q
r:
	A = 0
	goto s
t:
	V = (9 - d | d) >> 31
	goto u
v:
	W = l
	goto w
x:
	n = l
	goto y
}
func Fn5062(m *base.Module, l0 int32) int32 {
	a := m.M
	var bT, d, w, bU, aV, x, bV, aW, Z, bW, bX, bY, k, H, aa, ab i
	var bZ, b0, b1, y, z, ac, b2, b3, b4, f, b5, aX, aY, c, l, b6 i
	var aZ, A, b7, b8, b9, h, J, ad, ca, cb, cc, j, a0, ae, cd, af i
	var ce, cf, ag, cg, ch, ci, cj, a1, ck, cl, K, a2, ah, cm, ai, cn i
	var co, aj, cp, cq, cr, cs, a3, ct, cu, L, ak, al, am, a4, a5, a6 i
	var a7, a8, an, V, ao, ap, a9, ba, bb, bc, bd, aq, C, ar, as, be i
	var bf, bg, bh, bi, at, au, bj, bk, bl, bm, cv, av, aw, ax, bn, bo i
	var bp, bq, br, ay, cw, az, aA, D, cx, cy, n, aB, o, bs, cz, bt i
	var bu, cA, aC, aD, N, bv, bw, W, O, q, bx, E, by, cB, bz, aE i
	var aF, cC, cD, cE, g, cF, bA, aG, cG, aH, cH, cI, aI, cJ, cK, cL i
	var cM, bB, cN, cO, P, Q, aJ, aK, bC, bD, bE, bF, bG, aL, aM, aN i
	var F, cP, cQ, r, aO, s, bH, cR, bI, bJ, cS, aP, aQ, R, bK, bL i
	var X, S, t, bM, G, bN, aR, cT, cU, cV, T, Y, aS, cW, cX, cY i
	var U, cZ, c0, c1, c2, c3, bO, c4, c5, bP, c6, aT, aU, bQ, bR, bS i
	var e i
	bT = m.G0
	d = bT - 64
	m.G0 = d
	if l0 == 0 {
		goto r
	}
	w = 0
D:
	if l0 != 0 {
		goto E
	}
	aV = -1
F:
	if w < aV+-1 {
		goto G
	}
	x = 0
H:
	if l0 != 0 {
		goto I
	}
	aW = -1
J:
	if aW <= x {
		goto r
	}
	Z = 0
	if l0 == Z {
		k = Z
		goto k
	}
	if x < 0 {
		k = Z
		goto k
	}
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if bW <= x {
		k = 0
		goto k
	}
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(bX+x<<2)), 0, 4)))
	k = bY
k:
	H = 0
	if k == H {
		y = H
		goto f
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if aa == 0 {
		y = H
		goto f
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 4)))
	if ab == 0 {
		y = H
		goto f
	}
	bZ = *I(p.Add(a, u(aa)))
	if bZ < 2 {
		y = H
		goto f
	}
	b0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))))
	b1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 1, 1))))
	y = b0<<8 | b1
f:
	z = 0
	if k == z {
		e = z
		goto a
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if ac == 0 {
		e = z
		goto a
	}
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	switch b2 {
	case 0:
		goto g
	case 1:
		goto K
	default:
		e = z
	}
a:
	m.G0 = d + 64
	return e
r:
	e = 1
	goto a
l:
	e = 0
	goto a
G:
	aR = 0
	if l0 == aR {
		T = aR
		goto m
	}
	if w < 0 {
		T = aR
		goto m
	}
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if cT <= w {
		T = 0
		goto m
	}
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(cU+w<<2)), 0, 4)))
	T = cV
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4))) = T
	Y = w + 1
	aS = 0
	if l0 == aS {
		U = aS
		goto n
	}
	if Y < 0 {
		U = aS
		goto n
	}
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if cW <= Y {
		U = 0
		goto n
	}
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(cX+Y<<2)), 0, 4)))
	U = cY
n:
	*I(p.Add(a, v(u(d))+32)) = U
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(cZ)), 0, 4)))
	if c0&-2 != 2 {
		goto l
	}
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(c1)), 0, 4)))
	if c2&-2 != 2 {
		goto l
	}
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(d+48)), 0, 4)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(c3)), 0, 4)))
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 8, 4)))
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 4)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(c5)), 0, 4)))
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 8, 4)))
	aT = *I(p.Add(a, u(bO)))
	aU = *I(p.Add(a, u(bP)))
	if aT < aU {
		goto L
	}
	bQ = aU
M:
	bR = Fn9463(m, c4, c6, bQ)
	a = m.M
	if bR != 0 {
		goto N
	}
	bS = aT - aU
O:
	if bS < 0 {
		w = Y
		goto D
	}
	e = 0
	goto a
E:
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aV = bU
	goto F
I:
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aW = bV
	goto J
g:
	x = x + 1
	goto H
K:
	b3 = *I(p.Add(a, u(k)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 0, 4)))
	if b4&-2 != 2 {
		e = z
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	if f != 0 {
		goto P
	}
	aX = -1
Q:
	if aX == 0 {
		e = z
		goto a
	}
	if y == 2 {
		goto R
	}
	aY = 0
S:
	if y == 1 {
		goto T
	}
	c = aY
U:
	l = 0
s:
	if f != 0 {
		goto V
	}
	aZ = -1
W:
	if aZ+-1 <= l {
		goto X
	}
	A = 0
	if f == A {
		h = A
		goto o
	}
	if l < 0 {
		h = A
		goto o
	}
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if b7 <= l {
		h = 0
		goto o
	}
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(b8+l<<2)), 0, 4)))
	h = b9
o:
	J = l + 1
	ad = 0
	if f == ad {
		j = ad
		goto p
	}
	if J < 0 {
		j = ad
		goto p
	}
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if ca <= J {
		j = 0
		goto p
	}
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(cb+J<<2)), 0, 4)))
	j = cc
p:
	a0 = d + 48
	ae = 0
	if h == ae {
		K = ae
		goto h
	}
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	switch cd {
	case 0:
		goto Y
	case 1:
		goto Z
	default:
		K = ae
	}
h:
	if K == 0 {
		e = A
		goto a
	}
	a2 = d + 16
	ah = 0
	if j == ah {
		L = ah
		goto i
	}
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	switch cm {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
		L = ah
	}
i:
	if L == 0 {
		e = A
		goto a
	}
	ak = 0
	if c == ak {
		an = ak
		goto t
	}
	al = d + 48
	am = d + 16
	a4 = c
ac:
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 1))))
	if a5 != a6 {
		goto ad
	}
	a7 = 1
	a8 = a4 + -1
	if a8 != 0 {
		al = al + a7
		am = am + a7
		a4 = a8
		goto ac
	}
	an = ak
t:
	if -1 < an {
		e = A
		goto a
	}
	V = 0
	if c == V {
		aq = V
		goto u
	}
	ao = d + 48
	ap = d + 32
	a9 = c
ae:
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 1))))
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 1))))
	if ba != bb {
		goto af
	}
	bc = 1
	bd = a9 + -1
	if bd != 0 {
		ao = ao + bc
		ap = ap + bc
		a9 = bd
		goto ae
	}
	aq = V
u:
	if 0 < aq {
		e = V
		goto a
	}
	C = 0
	if c == C {
		at = C
		goto v
	}
	ar = d + 16
	as = d
	be = c
ag:
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))))
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 1))))
	if bf != bg {
		goto ah
	}
	bh = 1
	bi = be + -1
	if bi != 0 {
		ar = ar + bh
		as = as + bh
		be = bi
		goto ag
	}
	at = C
v:
	if 0 < at {
		e = C
		goto a
	}
	au = c
ai:
	if au < 1 {
		goto aj
	}
	bj = -1
	bk = au + bj
	bl = bk + (d + 16)
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 1))))
	cv = bm + bj
	*B(p.Add(a, u(bl))) = b(cv)
	if bm == 0 {
		au = bk
		goto ai
	}
aj:
	av = 0
	if c == av {
		ay = av
		goto w
	}
	aw = d + 32
	ax = d + 16
	bn = c
ak:
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 1))))
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 1))))
	if bo != bp {
		goto al
	}
	bq = 1
	br = bn + -1
	if br != 0 {
		aw = aw + bq
		ax = ax + bq
		bn = br
		goto ak
	}
	ay = av
w:
	if -1 < ay {
		e = C
		goto a
	}
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if cw != 1 {
		l = J
		goto s
	}
	az = d + 48
	aA = d + 32
	D = 0
am:
	if c != D {
		goto an
	}
	n = c
ao:
	aB = c
	o = c + -1
ap:
	bs = 1
	if bs <= o+bs {
		goto aq
	}
	aC = -1
	aD = 0
x:
	if n < aC {
		E = -1
		goto b
	}
	if n < aD {
		goto ar
	}
	by = n << 3
as:
	if by <= -1 {
		l = J
		goto s
	}
	e = C
	goto a
P:
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	aX = b5
	goto Q
R:
	aY = 16
	goto S
T:
	c = 4
	goto U
X:
	if f != 0 {
		goto at
	}
	bz = -1
au:
	aE = bz + -1
	aF = 0
	if f == aF {
		g = aF
		goto q
	}
	if aE < 0 {
		g = aF
		goto q
	}
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if cC <= aE {
		g = 0
		goto q
	}
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(cD+aE<<2)), 0, 4)))
	g = cE
q:
	if g == 0 {
		goto g
	}
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if cF != 1 {
		goto g
	}
	bA = d + 48
	aG = 0
	if g == aG {
		P = aG
		goto j
	}
	cG = *I(p.Add(a, u(g)))
	switch cG {
	case 0:
		goto av
	case 1:
		goto aw
	default:
		P = aG
	}
j:
	if P == 0 {
		goto l
	}
	Q = 0
	if c == Q {
		aL = Q
		goto y
	}
	aJ = d + 48
	aK = d + 32
	bC = c
ax:
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 1))))
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 1))))
	if bD != bE {
		goto ay
	}
	bF = 1
	bG = bC + -1
	if bG != 0 {
		aJ = aJ + bF
		aK = aK + bF
		bC = bG
		goto ax
	}
	aL = Q
y:
	if 0 < aL {
		e = Q
		goto a
	}
	aM = d + 48
	aN = d + 32
	F = 0
az:
	if c != F {
		goto aA
	}
	r = c
aB:
	aO = c
	s = c + -1
aC:
	bH = 1
	if bH <= s+bH {
		goto aD
	}
	aP = -1
	aQ = 0
z:
	if r < aP {
		G = -1
		goto c
	}
	if r < aQ {
		goto aE
	}
	bN = r << 3
aF:
	if -1 < bN {
		e = Q
		goto a
	}
	goto g
V:
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	aZ = b6
	goto W
A:
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4)))
	cl = Fn5061(m, d+32, ck, c, 255)
	a = m.M
	K = cl
	goto h
Z:
	ag = 0
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(cg)), 0, 4)))
	ci = Fn5061(m, a0, ch, c, ag)
	a = m.M
	if ci == ag {
		K = ag
		goto h
	}
	cj = *I(p.Add(a, v(u(h))+4))
	a1 = cj + 4
	goto A
Y:
	af = 0
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	cf = Fn5061(m, a0, ce, c, af)
	a = m.M
	if cf == af {
		K = af
		goto h
	}
	a1 = h + 4
	goto A
B:
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	cu = Fn5061(m, d, ct, c, 255)
	a = m.M
	L = cu
	goto i
ab:
	aj = 0
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(cp)), 0, 4)))
	cr = Fn5061(m, a2, cq, c, aj)
	a = m.M
	if cr == aj {
		L = aj
		goto i
	}
	cs = *I(p.Add(a, v(u(j))+4))
	a3 = cs + 4
	goto B
aa:
	ai = 0
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	co = Fn5061(m, a2, cn, c, ai)
	a = m.M
	if co == ai {
		L = ai
		goto i
	}
	a3 = j + 4
	goto B
ad:
	an = a5 - a6
	goto t
af:
	aq = ba - bb
	goto u
ah:
	at = bf - bg
	goto v
al:
	ay = bo - bp
	goto w
an:
	cx = i(*B(p.Add(a, base.MemoryEA(m, v(u(az+D)), 0, 1))))
	cy = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA+D)), 0, 1))))
	if cx != cy {
		n = D
		goto ao
	}
	D = D + 1
	goto am
aG:
	aC = o
	aD = o + 1
	goto x
aq:
	cz = i(*B(p.Add(a, base.MemoryEA(m, v(u(az+o)), 0, 1))))
	if cz != 0 {
		goto aG
	}
	bt = -1
	bu = aB + bt
	cA = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA+o)), 0, 1))))
	if cA == 255 {
		aB = bu
		o = o + bt
		goto ap
	}
	aC = bu
	aD = aB
	goto x
b:
	by = E
	goto as
ar:
	N = -1
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA+n)), 0, 1))))
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(az+n)), 0, 1))))
	W = bv ^ bw
	O = W & 255
	switch O + N {
	case 0:
		q = 7
		goto d
	case 1, 3, 4, 5:
		E = N
		goto b
	case 2:
		goto aH
	case 6:
		goto aI
	default:
	}
	if O == 15 {
		goto aJ
	}
	if O == 31 {
		goto aK
	}
	if O == 63 {
		goto aL
	}
	if O != 127 {
		E = N
		goto b
	}
	q = 1
d:
	if W&bw&255 != 0 {
		E = N
		goto b
	}
	bx = 255
	if W&bv&bx != W&bx {
		E = N
		goto b
	}
	E = q | n<<3
	goto b
aL:
	q = 2
	goto d
aK:
	q = 3
	goto d
aJ:
	q = 4
	goto d
aI:
	q = 5
	goto d
aH:
	q = 6
	goto d
at:
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	bz = cB
	goto au
C:
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 4)))
	cO = Fn5061(m, d+32, cN, c, 255)
	a = m.M
	P = cO
	goto j
aw:
	aI = 0
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(cJ)), 0, 4)))
	cL = Fn5061(m, bA, cK, c, aI)
	a = m.M
	if cL == aI {
		P = aI
		goto j
	}
	cM = *I(p.Add(a, v(u(g))+4))
	bB = cM + 4
	goto C
av:
	aH = 0
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	cI = Fn5061(m, bA, cH, c, aH)
	a = m.M
	if cI == aH {
		P = aH
		goto j
	}
	bB = g + 4
	goto C
ay:
	aL = bD - bE
	goto y
aA:
	cP = i(*B(p.Add(a, base.MemoryEA(m, v(u(aM+F)), 0, 1))))
	cQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aN+F)), 0, 1))))
	if cP != cQ {
		r = F
		goto aB
	}
	F = F + 1
	goto az
aM:
	aP = s
	aQ = s + 1
	goto z
aD:
	cR = i(*B(p.Add(a, base.MemoryEA(m, v(u(aM+s)), 0, 1))))
	if cR != 0 {
		goto aM
	}
	bI = -1
	bJ = aO + bI
	cS = i(*B(p.Add(a, base.MemoryEA(m, v(u(aN+s)), 0, 1))))
	if cS == 255 {
		aO = bJ
		s = s + bI
		goto aC
	}
	aP = bJ
	aQ = aO
	goto z
c:
	bN = G
	goto aF
aE:
	R = -1
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(aN+r)), 0, 1))))
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(aM+r)), 0, 1))))
	X = bK ^ bL
	S = X & 255
	switch S + R {
	case 0:
		t = 7
		goto e
	case 1, 3, 4, 5:
		G = R
		goto c
	case 2:
		goto aN
	case 6:
		goto aO
	default:
	}
	if S == 15 {
		goto aP
	}
	if S == 31 {
		goto aQ
	}
	if S == 63 {
		goto aR
	}
	if S != 127 {
		G = R
		goto c
	}
	t = 1
e:
	if X&bL&255 != 0 {
		G = R
		goto c
	}
	bM = 255
	if X&bK&bM != X&bM {
		G = R
		goto c
	}
	G = t | r<<3
	goto c
aR:
	t = 2
	goto e
aQ:
	t = 3
	goto e
aP:
	t = 4
	goto e
aO:
	t = 5
	goto e
aN:
	t = 6
	goto e
L:
	bQ = aT
	goto M
N:
	bS = bR
	goto O
}
func Fn6061(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, D, E, l, F, G, H, J, n, K, o, g, q, h, j i
	var r, L, N, s, O, t, P, Q, w, R, e, S, T, U, V, W i
	var X, x, Y, f, Z, aa, ab, k, ac, ad, y, ae, af, ag, ah, z i
	var ai, aj, ak, al, am, an, ao, A, ap, C i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 1))))
	if d&8 != 0 {
		goto f
	}
	Fn2571(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn2573(m, 525066, 427, 313592)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = 0
	Fn2574(m, 57, 114, l, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return 0
c:
	return C
f:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	if G == 0 {
		goto g
	}
	Fn2571(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn2573(m, 525066, 433, 313592)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	n = 0
	Fn2574(m, 57, 102, n, n)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		return 0
	}
a:
	return 0
g:
	if d&2 == 0 {
		goto h
	}
	if d&1 == 0 {
		goto i
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0+72)), 0, 4)))
	g = c - o
	if u(c) < u(g) {
		goto j
	}
	q = g
k:
	h = l0 + 16 + o
	j = q
l:
	if j == 0 {
		goto d
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(g)
	h = h + 1
	j = j + -1
	goto l
b:
	C = 1
	goto c
d:
	if u(c) <= u(l3) {
		goto m
	}
	Fn2571(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn2573(m, 525066, 449, 313592)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	z = 0
	Fn2574(m, 57, 106, z, z)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	return 0
h:
	t = *I(p.Add(a, v(u(l0))+72))
	if t == c {
		goto n
	}
	if d&1 != 0 {
		goto e
	}
	if t != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 0
	goto b
i:
	r = *I(p.Add(a, v(u(l0))+72))
	if r != 0 {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 0
	goto b
j:
	q = 0
	goto k
o:
	if r == c {
		goto d
	}
	Fn2571(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn2573(m, 525066, 444, 313592)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	s = 0
	Fn2574(m, 57, 107, s, s)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return 0
n:
	e = l0 + 16
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	U = m.T0[T].(func(*base.Module, i, i, i, i) i)(m, l0, e, e, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto p
	}
	Fn2571(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn2573(m, 525066, 472, 313592)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	x = 0
	Fn2574(m, 57, 102, x, x)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return 0
e:
	Fn2571(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn2573(m, 525066, 467, 313592)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	w = 0
	Fn2574(m, 57, 107, w, w)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return 0
p:
	f = l0 + 72
	Z = i(*B(p.Add(a, v(u(l0))+80)))
	if Z&1 == 0 {
		goto q
	}
	aa = Fn7860(m, e, f, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		C = 0
		goto c
	}
q:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if u(k) <= u(l3) {
		goto r
	}
	Fn2571(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn2573(m, 525066, 482, 313592)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	y = 0
	Fn2574(m, 57, 106, y, y)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	return 0
r:
	if k == 0 {
		goto s
	}
	base.MemoryCopy(m, l1, e, k)
s:
	af = *I(p.Add(a, u(f)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = af
	*I(p.Add(a, u(f))) = 0
	goto b
m:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	al = m.T0[ak].(func(*base.Module, i, i, i, i) i)(m, l0, l1, l0+16, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		goto t
	}
	Fn2571(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn2573(m, 525066, 453, 313592)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	A = 0
	Fn2574(m, 57, 102, A, A)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	return 0
t:
	*I(p.Add(a, v(u(l0))+72)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = c
	goto b
}
func Fn6309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, c, t, w, x, y, f, z, A, g, C, D, E, h, F, G i
	var H, b, J, K, L, j, N, O, P, Q, k, R, S, T, l, U i
	var V, W, X, n, Y, Z, o, aa, ab, q, ac, ad, ae, r, af, d i
	var ag, ah, s, ai i
	e = 0
	if u(l1) < 16 {
		d = e
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	switch t + -6 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		d = e
	}
b:
	return d
j:
	Fn2571(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn2573(m, 522781, 184, 236012)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	s = 0
	Fn2574(m, 9, 120, s, s)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	return 0
c:
	*I(p.Add(a, u(l5))) = g
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	if C == 2 {
		goto k
	}
	Fn2571(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn2573(m, 522781, 196, 236012)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 9, 117, h, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return 0
i:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	if A == 1 {
		goto j
	}
	g = 0
	goto c
h:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	if w != 0 {
		g = 1
		goto c
	}
	Fn2571(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn2573(m, 522781, 176, 236012)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 9, 119, f, f)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		return 0
	}
a:
	return 0
k:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = G
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = H
	b = *I(p.Add(a, u(l2)))
	if b == 826364754 {
		goto l
	}
	if b == 844321604 {
		goto d
	}
	if b == 843141970 {
		goto d
	}
	if b != 827544388 {
		goto m
	}
l:
	J = *I(p.Add(a, u(l5)))
	if J != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn2573(m, 522781, 209, 236012)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 9, 119, j, j)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	return 0
f:
	d = -1
	goto b
e:
	if b == 826364754 {
		goto g
	}
	if b == 844321604 {
		goto n
	}
	if b == 843141970 {
		goto g
	}
	if b != 827544388 {
		goto o
	}
n:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if V == 0 {
		goto p
	}
	o = 1
q:
	*I(p.Add(a, u(l0))) = c + 16
	*I(p.Add(a, u(l4))) = o
	return 1
m:
	Fn2571(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn2573(m, 522781, 223, 236012)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	l = 0
	Fn2574(m, 9, 116, l, l)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto f
d:
	O = *I(p.Add(a, u(l5)))
	if O != 1 {
		goto e
	}
	Fn2571(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn2573(m, 522781, 217, 236012)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 9, 120, k, k)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return 0
o:
	Fn2571(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn2573(m, 522781, 247, 236012)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	r = 0
	Fn2574(m, 9, 116, r, r)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto f
r:
	Fn2571(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn2573(m, 522781, 240, 236012)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	q = 0
	Fn2574(m, 9, 132, q, q)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	return 0
g:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if Z == 1 {
		goto r
	}
	o = 0
	goto q
p:
	Fn2571(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn2573(m, 522781, 232, 236012)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	n = 0
	Fn2574(m, 9, 131, n, n)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return 0
}
func Fn8751(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var at, e, z, c, A, C, D, E, f, g, au, av, F, G, aw, H i
	var d, K, L, N, O, P, h, k, ax, ay, Q, R, az, aA, S, aB i
	var aC, aD, aE, T, l, U, V, W, n, o, aF, aG, X, Y, aH, Z i
	var q, aa, ab, ac, ad, ae, af, r, s, aI, ag, ah, ai, aj, aJ, aK i
	var aL, aM, ak, t, al, am, an, ao, w, x, aN, ap, aq, ar, as, aO i
	var aP i
	var y, aQ j
	at = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	if v(y) < 4294967296 {
		d = e
		goto c
	}
	z = *I(p.Add(a, u(l1)))
	c = base.I32_wrap_i64(j(v(y) >> 32))
	A = e + c
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(A) <= u(C) {
		F = e
		G = z
		goto d
	}
	D = C << 1
	E = A + 992
	if u(E) < u(D) {
		goto e
	}
	f = E
f:
	*I(p.Add(a, v(u(l1))+8)) = f
	g = Fn9061(m, z, f)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = g
	if g == 0 {
		goto b
	}
	av = *I(p.Add(a, v(u(l1))+4))
	F = av
	G = g
d:
	if c == 0 {
		goto g
	}
	base.MemoryCopy(m, G+F, base.I32_wrap_i64(y), c)
g:
	aw = *I(p.Add(a, v(u(l1))+4))
	H = aw + c
	*I(p.Add(a, v(u(l1))+4)) = H
	d = H
c:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, v(u(l1))+20)) = 0
	L = *I(p.Add(a, u(l1)))
	N = *I(p.Add(a, v(u(l1))+8))
	if u(d+1) <= u(N) {
		Q = d
		R = L
		goto h
	}
	O = N << 1
	P = d + 993
	if u(P) < u(O) {
		goto i
	}
	h = P
j:
	*I(p.Add(a, v(u(l1))+8)) = h
	k = Fn9061(m, L, h)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = k
	if k == 0 {
		goto b
	}
	ay = *I(p.Add(a, v(u(l1))+4))
	Q = ay
	R = k
h:
	az = 60
	*B(p.Add(a, base.MemoryEA(m, v(u(R+Q)), 0, 1))) = b(az)
	aA = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = aA + 1
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 16, 4)))
	m.T0[aC].(func(*base.Module, i, i))(m, S, l1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto k
	}
	T = *I(p.Add(a, u(l1)))
	l = *I(p.Add(a, v(u(l1))+4))
	U = *I(p.Add(a, v(u(l1))+8))
	if u(l+1) <= u(U) {
		X = T
		Y = l
		goto l
	}
	V = U << 1
	W = l + 993
	if u(W) < u(V) {
		goto m
	}
	n = W
n:
	*I(p.Add(a, v(u(l1))+8)) = n
	o = Fn9061(m, T, n)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = o
	if o == 0 {
		goto b
	}
	aG = *I(p.Add(a, v(u(l1))+4))
	X = o
	Y = aG
l:
	aH = 62
	*B(p.Add(a, base.MemoryEA(m, v(u(X+Y)), 0, 1))) = b(aH)
	Z = 1
	*I(p.Add(a, v(u(l1))+20)) = K + Z
	q = *I(p.Add(a, v(u(l1))+4))
	aa = q + Z
	*I(p.Add(a, v(u(l1))+4)) = aa
	ab = *I(p.Add(a, u(l1)))
	ac = q + 2
	ad = *I(p.Add(a, v(u(l1))+8))
	if u(ac) <= u(ad) {
		ah = ab
		ai = aa
		aj = ac
		goto o
	}
	ae = ad << 1
	af = q + 994
	if u(af) < u(ae) {
		goto p
	}
	r = af
q:
	*I(p.Add(a, v(u(l1))+8)) = r
	s = Fn9061(m, ab, r)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = s
	if s == 0 {
		goto b
	}
	ag = *I(p.Add(a, v(u(l1))+4))
	ah = s
	ai = ag
	aj = ag + 1
o:
	*I(p.Add(a, v(u(l1))+4)) = aj
	aJ = 40
	*B(p.Add(a, base.MemoryEA(m, v(u(ah+ai)), 0, 1))) = b(aJ)
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	Fn8730(m, aK, l1, 19, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+20)) = aM + -1
	ak = *I(p.Add(a, u(l1)))
	t = *I(p.Add(a, v(u(l1))+4))
	al = t + 1
	am = *I(p.Add(a, v(u(l1))+8))
	if u(al) <= u(am) {
		aq = t
		ar = ak
		as = al
		goto r
	}
	an = am << 1
	ao = t + 993
	if u(ao) < u(an) {
		goto s
	}
	w = ao
t:
	*I(p.Add(a, v(u(l1))+8)) = w
	x = Fn9061(m, ak, w)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = x
	if x == 0 {
		goto b
	}
	ap = *I(p.Add(a, v(u(l1))+4))
	aq = ap
	ar = x
	as = ap + 1
r:
	*I(p.Add(a, v(u(l1))+4)) = as
	aO = 41
	*B(p.Add(a, base.MemoryEA(m, v(u(ar+aq)), 0, 1))) = b(aO)
	return
b:
	Fn9185(m)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f = D
	goto f
a:
	return
i:
	h = O
	goto j
k:
	aE = i(m.ExcTag)
	aQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = at
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4))) = K
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(aQ)
		m.ExcPending = 1
	}
	goto a
m:
	n = V
	goto n
p:
	r = ae
	goto q
s:
	w = an
	goto t
}
func Fn8805(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, z, g, j, k, ah, A, C, l, n, ai, D, E, F, G, aj i
	var e, ak, al, am, an, ao, ap, aq, J, o, K, L, N, O, q, r i
	var ar, P, Q, R, S, as, T, U, s, t, at, V, W, X, Y, au i
	var f, av, aw, ax, ay, az, aA, aB, Z, aC, aa, w, ab, ac, ad, x i
	var y, aD, aE, ae, af, ag, aF, aG, aH, aI, aJ, c, aK, aL, aM, aN i
	var aO, aP, aQ, aR i
	_ = aF
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	z = 1
	g = d + z
	j = *I(p.Add(a, u(l1)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if ah != z {
		goto d
	}
	if u(g) <= u(k) {
		E = d
		F = g
		G = j
		goto e
	}
	A = k << 1
	C = d + 993
	if u(C) < u(A) {
		goto f
	}
	l = C
g:
	*I(p.Add(a, v(u(l1))+8)) = l
	n = Fn9061(m, j, l)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = n
	if n == 0 {
		goto b
	}
	D = *I(p.Add(a, v(u(l1))+4))
	E = D
	F = D + 1
	G = n
e:
	*I(p.Add(a, v(u(l1))+4)) = F
	aj = 91
	*B(p.Add(a, base.MemoryEA(m, v(u(G+E)), 0, 1))) = b(aj)
	e = *I(p.Add(a, v(u(l0))+8))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 16, 4)))
	m.T0[al].(func(*base.Module, i, i))(m, e, l1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 5, 2))))
	if an&192 == 64 {
		goto h
	}
	ao = *I(p.Add(a, u(e)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 20, 4)))
	m.T0[ap].(func(*base.Module, i, i))(m, e, l1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
h:
	J = *I(p.Add(a, u(l1)))
	o = *I(p.Add(a, v(u(l1))+4))
	K = o + 1
	L = *I(p.Add(a, v(u(l1))+8))
	if u(K) <= u(L) {
		Q = K
		R = o
		S = J
		goto i
	}
	N = L << 1
	O = o + 993
	if u(O) < u(N) {
		goto j
	}
	q = O
k:
	*I(p.Add(a, v(u(l1))+8)) = q
	r = Fn9061(m, J, q)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = r
	if r == 0 {
		goto b
	}
	P = *I(p.Add(a, v(u(l1))+4))
	Q = P + 1
	R = P
	S = r
i:
	*I(p.Add(a, v(u(l1))+4)) = Q
	as = 93
	*B(p.Add(a, base.MemoryEA(m, v(u(S+R)), 0, 1))) = b(as)
c:
	Z = *I(p.Add(a, v(u(l0))+12))
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 1))))
	if u((aC+-81)&255) < 2 {
		c = Z
		goto l
	}
	aa = *I(p.Add(a, u(l1)))
	w = *I(p.Add(a, v(u(l1))+4))
	ab = *I(p.Add(a, v(u(l1))+8))
	if u(w+3) <= u(ab) {
		ae = w
		af = aa
		goto m
	}
	ac = ab << 1
	ad = w + 995
	if u(ad) < u(ac) {
		goto n
	}
	x = ad
o:
	*I(p.Add(a, v(u(l1))+8)) = x
	y = Fn9061(m, aa, x)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = y
	if y == 0 {
		goto b
	}
	aE = *I(p.Add(a, v(u(l1))+4))
	ae = aE
	af = y
m:
	ag = af + ae
	aF = 0
	aG = i(*H(p.Add(a, base.MemoryEA(m, 0, 1536612, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 2))) = h(aG)
	aH = i(*B(p.Add(a, base.MemoryEA(m, 0, 1536614, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ag+2)), 0, 1))) = b(aH)
	aI = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = aI + 3
	aJ = *I(p.Add(a, v(u(l0))+12))
	c = aJ
l:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 16, 4)))
	m.T0[aL].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 2))))
	if aN&192 == 64 {
		goto p
	}
	aO = *I(p.Add(a, u(c)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 20, 4)))
	m.T0[aP].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
p:
	return
b:
	Fn9185(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if u(g) <= u(k) {
		W = d
		X = g
		Y = j
		goto q
	}
	T = k << 1
	U = d + 993
	if u(U) < u(T) {
		goto r
	}
	s = U
s:
	*I(p.Add(a, v(u(l1))+8)) = s
	t = Fn9061(m, j, s)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = t
	if t == 0 {
		goto b
	}
	V = *I(p.Add(a, v(u(l1))+4))
	W = V
	X = V + 1
	Y = t
q:
	*I(p.Add(a, v(u(l1))+4)) = X
	au = 46
	*B(p.Add(a, base.MemoryEA(m, v(u(Y+W)), 0, 1))) = b(au)
	f = *I(p.Add(a, v(u(l0))+8))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 16, 4)))
	m.T0[aw].(func(*base.Module, i, i))(m, f, l1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 5, 2))))
	if ay&192 == 64 {
		goto c
	}
	az = *I(p.Add(a, u(f)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 20, 4)))
	m.T0[aA].(func(*base.Module, i, i))(m, f, l1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto c
f:
	l = A
	goto g
a:
	return
j:
	q = N
	goto k
r:
	s = T
	goto s
n:
	x = ac
	goto o
}
func Fn9823(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, F, c, n, o, G, H, q, r, J, K, s, L, t, N, O i
	var P, Q, w, R, S, T, x, U, V, W, X, y, Y, z, Z, aa i
	var ab, A, C, ac, ad, ae, af, ag, ah, ai, aj, ak, f, al, am, an i
	var ao, ap, aq, g, ar, as, at, au, D, av, e, aw, ax, h, ay, az i
	var aA, d, aB, aC, k, aD, aE, aF, aG, E, aH i
	var aI, aJ j
	l = 0
	F = m.G0
	c = F - 176
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 1))) = b(l)
	n = 80
	*I(p.Add(a, v(u(c))+88)) = n
	*I(p.Add(a, v(u(c))+84)) = 15060140
	*I(p.Add(a, v(u(c))+80)) = n
	*I(p.Add(a, v(u(c))+76)) = c + 96
	o = 1
	*B(p.Add(a, v(u(c))+64)) = b(o)
	*B(p.Add(a, v(u(c))+44)) = b(o)
	*I(p.Add(a, v(u(c))+40)) = l
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	q = l0 + 68
	r = l0 + 52
	J = Fn9852(m, H, q, c+76, c+40, r)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto g
	}
	if J == 0 {
		goto j
	}
	s = 1
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	if L != s {
		d = s
		goto a
	}
	t = 1
	N = *I(p.Add(a, v(u(l0))+16))
	*B(p.Add(a, base.MemoryEA(m, v(u(N)), 106, 1))) = b(t)
	d = t
a:
	aB = i(*B(p.Add(a, v(u(c))+64)))
	if aB != 1 {
		goto d
	}
	aC = i(*B(p.Add(a, v(u(c))+44)))
	if aC&1 != 0 {
		goto d
	}
	k = *I(p.Add(a, v(u(c))+40))
	if k == 0 {
		goto d
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 4, 4)))
	m.T0[aE].(func(*base.Module, i))(m, k)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
d:
	aG = i(*B(p.Add(a, v(u(c))+92)))
	if aG != 1 {
		goto k
	}
	E = 0
	*I(p.Add(a, v(u(c))+88)) = E
	*B(p.Add(a, v(u(c))+92)) = b(E)
	aH = *I(p.Add(a, v(u(c))+76))
	Fn9058(m, aH)
	a = m.M
k:
	m.G0 = c + 176
	return d
c:
	aw = i(*B(p.Add(a, v(u(c))+32)))
	if aw != 1 {
		d = e
		goto a
	}
	ax = i(*B(p.Add(a, v(u(c))+12)))
	if ax&1 != 0 {
		d = e
		goto a
	}
	h = *I(p.Add(a, v(u(c))+8))
	if h == 0 {
		d = e
		goto a
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 4, 4)))
	m.T0[az].(func(*base.Module, i))(m, h)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	d = e
	goto a
g:
	ao = i(m.ExcTag)
	aJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 1))))
	if ap != 1 {
		goto e
	}
	aq = i(*B(p.Add(a, v(u(c))+44)))
	if aq&1 != 0 {
		goto e
	}
	g = *I(p.Add(a, v(u(c))+40))
	if g == 0 {
		goto e
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 4, 4)))
	m.T0[as].(func(*base.Module, i))(m, g)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
e:
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 1))))
	if au != 1 {
		goto l
	}
	D = 0
	*I(p.Add(a, v(u(c))+88)) = D
	*B(p.Add(a, v(u(c))+92)) = b(D)
	av = *I(p.Add(a, v(u(c))+76))
	Fn9058(m, av)
	a = m.M
l:
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(aJ)
		m.ExcPending = 1
	}
b:
	return 0
j:
	O = *I(p.Add(a, u(l0)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 106, 1))))
	if Q != 1 {
		goto m
	}
	w = -1
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	if R != 1 {
		d = w
		goto a
	}
	S = *I(p.Add(a, v(u(l0))+16))
	T = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(S)), 106, 1))) = b(T)
	d = w
	goto a
m:
	x = 1
	*B(p.Add(a, v(u(c))+32)) = b(x)
	*B(p.Add(a, v(u(c))+12)) = b(x)
	*I(p.Add(a, v(u(c))+8)) = 0
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	W = Fn9852(m, V, q, c+76, c+8, r)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto h
	}
	if W == 0 {
		goto n
	}
	y = 1
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	if Y != 0 {
		C = y
		goto i
	}
	e = y
	goto c
o:
	e = ag
	goto c
h:
	ai = i(m.ExcTag)
	aI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))))
	if aj != 1 {
		goto f
	}
	ak = i(*B(p.Add(a, v(u(c))+12)))
	if ak&1 != 0 {
		goto f
	}
	f = *I(p.Add(a, v(u(c))+8))
	if f == 0 {
		goto f
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 4, 4)))
	m.T0[am].(func(*base.Module, i))(m, f)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
f:
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(aI)
		m.ExcPending = 1
	}
	goto g
p:
	if z&1 == 0 {
		goto q
	}
	ae = *I(p.Add(a, v(u(l0))+16))
	af = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 106, 1))) = b(af)
q:
	ag = Fn28912(m, c+40, c+8, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto h
	}
	goto o
i:
	ac = *I(p.Add(a, v(u(l0))+16))
	ad = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 106, 1))) = b(ad)
	e = C
	goto c
n:
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	Z = *I(p.Add(a, v(u(l0))+4))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 106, 1))))
	if ab != 1 {
		goto p
	}
	A = -1
	if z&1 == 0 {
		e = A
		goto c
	}
	C = A
	goto i
	goto b
}
func Fn9844(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, c, L, N, q, r, O, n, s, P, Q, d, R, S, T, U i
	var t, V, w, x, y, W, X, Y, Z, aa, k, e, ab, ac, z, ad i
	var ae, af, A, ag, ah, ai, C, l, D, f, aj, ak, al, am, E, g i
	var an, ao, ap, aq, ar, F, as, at, au, h, av, G, aw, o i
	var ax, H, ay j
	K = m.G0
	c = K - 96
	m.G0 = c
	L = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 290, 1))) = b(L)
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 1432, 8)))
	H = ax & 1048576
	N = *I(p.Add(a, v(u(l0))+128))
	if 2 < u(N) {
		goto g
	}
	q = 0
	if H == 0 {
		goto h
	}
	r = q
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 292, 4))) = r
	o = q
e:
	m.G0 = c + 96
	return o
g:
	O = *I(p.Add(a, v(u(l0))+116))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 1))) = b(s)
	*I(p.Add(a, v(u(c))+88)) = s
	*I(p.Add(a, v(u(c))+84)) = 15060140
	*J(p.Add(a, v(u(c))+76)) = 0
	P = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 144, 4)))
	d = m.T0[Q].(func(*base.Module, i, i) i)(m, n, c+76)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 72, 4)))
	if T == 3 {
		h = 1
		goto c
	}
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 106, 1))))
	if U != 1 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 292, 4))) = 92
f:
	h = 0
c:
	av = i(*B(p.Add(a, v(u(c))+92)))
	if av != 1 {
		o = h
		goto e
	}
	G = 0
	*I(p.Add(a, v(u(c))+88)) = G
	*B(p.Add(a, v(u(c))+92)) = b(G)
	aw = *I(p.Add(a, v(u(c))+76))
	Fn9058(m, aw)
	a = m.M
	o = h
	goto e
h:
	r = 92
	goto i
d:
	h = 1
	goto c
k:
	au = i(*B(p.Add(a, v(u(c))+71)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 292, 4))) = au
	goto f
l:
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 292, 4))) = at
	goto f
a:
	aq = i(m.ExcTag)
	ay = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 1))))
	if ar != 1 {
		goto m
	}
	F = 0
	*I(p.Add(a, v(u(c))+88)) = F
	*B(p.Add(a, v(u(c))+92)) = b(F)
	as = *I(p.Add(a, v(u(c))+76))
	Fn9058(m, as)
	a = m.M
m:
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(ay)
		m.ExcPending = 1
	}
	return 0
j:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if t != 0 {
		goto n
	}
	if H == 0 {
		goto o
	}
	*I(p.Add(a, u(c))) = 924724
	Fn52178(m, 1210, 0, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto d
n:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	y = *I(p.Add(a, u(d)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 108, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 12, 4)))
	Y = m.T0[X].(func(*base.Module, i, i, i) i)(m, x, y, y+t)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if u(Y) < 2 {
		goto p
	}
	*I(p.Add(a, v(u(c))+16)) = 924724
	Fn52178(m, 1210, 0, c+16)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto d
o:
	w = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 292, 4))) = w
	h = w
	goto c
p:
	k = *I(p.Add(a, u(d)))
	e = *I(p.Add(a, v(u(l0))+224))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 108, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	if ac == 0 {
		goto q
	}
	z = *I(p.Add(a, v(u(d))+8))
	ad = *I(p.Add(a, v(u(d))+4))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 108, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 32, 4)))
	A = m.T0[af].(func(*base.Module, i, i, i, i) i)(m, z, c+72, k, k+ad)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if 0 < A {
		goto r
	}
	*I(p.Add(a, v(u(c))+48)) = 924724
	Fn52178(m, 1210, 0, c+48)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
s:
	h = base.B2i32(A < 1)
	goto c
q:
	C = *I(p.Add(a, v(u(d))+4))
	l = *I(p.Add(a, v(u(d))+8))
	D = c + 72
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = f
	if l == e {
		g = f
		goto b
	}
	if e == 0 {
		g = f
		goto b
	}
	if e == 15060140 {
		g = f
		goto b
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	ak = *I(p.Add(a, v(u(e))+16))
	al = Fn9471(m, aj, ak)
	a = m.M
	if al == 0 {
		g = f
		goto b
	}
	if l != 15060140 {
		goto t
	}
	am = *I(p.Add(a, v(u(e))+84))
	E = base.I32_rem_u_s(C, am)
	*I(p.Add(a, u(D))) = E
	if E == 0 {
		g = f
		goto b
	}
t:
	g = 1
b:
	if g == 0 {
		goto l
	}
	an = Fn65624(m, c+71, 1, e, k, C, l, c+64)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		goto k
	}
	*I(p.Add(a, v(u(c))+32)) = 924724
	Fn52178(m, 1210, 0, c+32)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto d
r:
	ai = *I(p.Add(a, v(u(c))+72))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 292, 4))) = ai
	goto s
}
func Fn10171(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, y, z, A, C, D, E, F, G, H, K, L, N, O, P, Q i
	var R, S, T, U, V, o, W, X, Y, Z, aa, ab, ac, ad, q, ae i
	var af, ag, c, ah, ai, e, aj, ak, al, am, an, ao, ap, f, d, aq i
	var ar, g, as, at, au, av, aw, ax, ay, h, r, az, aA, aB, aC, aD i
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, k, s, aN, aO, aP, aQ, t i
	var aR, l, w, aS, aT, n, aU, aV, aW, aX, aY, aZ, a0, a1 i
	var a2, a3 j
	_, _, _, _ = z, K, T, ab
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = l1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 668, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 116, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	E = Fn10169(m, l1, l2, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = E
	G = *I(p.Add(a, u(l1)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 668, 4)))
	K = m.T0[H].(func(*base.Module, i) i)(m, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, v(u(l1))+116))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	P = Fn10169(m, l1, l2, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = P
	R = *I(p.Add(a, u(l1)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 668, 4)))
	T = m.T0[S].(func(*base.Module, i) i)(m, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *I(p.Add(a, v(u(l1))+116))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 188, 4)))
	a2 = m.T0[X].(func(*base.Module, i) j)(m, o)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = a2
	Z = *I(p.Add(a, u(l1)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 668, 4)))
	ab = m.T0[aa].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *I(p.Add(a, v(u(l1))+116))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 4, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 188, 4)))
	a3 = m.T0[af].(func(*base.Module, i) j)(m, q)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = a3
	c = *I(p.Add(a, v(u(l0))+4))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4)))
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))))
	if ai == 5 {
		goto e
	}
	e = ah
f:
	aj = *I(p.Add(a, u(c)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 84, 4)))
	al = m.T0[ak].(func(*base.Module, i) i)(m, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		f = e
		goto g
	}
	an = *I(p.Add(a, v(u(c))+44))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 88, 4)))
	ap = base.I32_div_u_s(e, ao)
	f = ap
g:
	d = *I(p.Add(a, v(u(l0))+8))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 4)))
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 98, 1))))
	if ar == 5 {
		goto h
	}
	g = aq
i:
	as = *I(p.Add(a, u(d)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 84, 4)))
	au = m.T0[at].(func(*base.Module, i) i)(m, d)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		h = g
		goto j
	}
	aw = *I(p.Add(a, v(u(d))+44))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 88, 4)))
	ay = base.I32_div_u_s(g, ax)
	h = ay
j:
	if u(h) < u(f) {
		goto k
	}
	r = h
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = r
	az = *I(p.Add(a, u(l1)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 672, 4)))
	aB = m.T0[aA].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 2 {
		goto m
	}
	k = 0
d:
	s = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))) = b(s)
	aN = k & s
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 37, 1))) = b(aN)
	aO = m.G1
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO+384)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 1024, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 932, 4)))
	if t != 0 {
		goto n
	}
	l = 0
o:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 284, 4)))
	if w == 0 {
		goto p
	}
	if l|base.B2i32(w != 3) == 0 {
		goto b
	}
c:
	return l0
a:
	return 0
e:
	e = 22
	goto f
h:
	g = 22
	goto i
k:
	r = f
	goto l
m:
	aD = *I(p.Add(a, u(l1)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 676, 4)))
	aF = m.T0[aE].(func(*base.Module, i, i) i)(m, l1, 0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(aF)), 105, 1))))
	if aH != 0 {
		k = 1
		goto d
	}
	aI = *I(p.Add(a, u(l1)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 676, 4)))
	aK = m.T0[aJ].(func(*base.Module, i, i) i)(m, l1, 1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 105, 1))))
	k = aM
	goto d
n:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	l = base.B2i32(aR != 0)
	goto o
b:
	aS = *I(p.Add(a, u(l1)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 292, 4)))
	n = m.T0[aT].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *I(p.Add(a, v(u(l0))+32))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 88, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 112, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 20, 4)))
	aZ = m.T0[aY].(func(*base.Module, i, i) i)(m, n, aV*aW)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if u(aZ) < 1025 {
		goto c
	}
	a1 = 0
	*B(p.Add(a, v(u(l0))+36)) = b(a1)
	goto c
p:
	if l != 0 {
		goto c
	}
	goto b
	goto b
}
func Fn11978(m *base.Module, l0 float64) float64 {
	var e j
	var f i
	var k, c, l, b, n, o, q, a, h, g, r, s d
	e = base.I64_reinterpret_f64(l0)
	f = base.I32_wrap_i64(j(v(e)>>32)) & 2147483647
	if u(f) < 1072693248 {
		goto b
	}
	if f+-1072693248|base.I32_wrap_i64(e) != 0 {
		goto c
	}
	if -1 < e {
		goto d
	}
	k = d(3.141592653589793)
e:
	return k
b:
	if 1071644671 < u(f) {
		goto f
	}
	if u(f) < 1012924417 {
		s = d(1.5707963267948966)
		goto a
	}
	c = base.F64_mul(l0, l0)
	return base.F64_add(base.F64_sub(base.F64_sub(d(6.123233995736766e-17), base.F64_mul(l0, base.F64_div(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1))))), l0), d(1.5707963267948966))
c:
	return base.F64_div(d(0), base.F64_sub(l0, l0))
d:
	k = d(0)
	goto e
a:
	return s
f:
	if !(-1 < e) {
		l = d(1)
		b = base.F64_mul(base.F64_add(l0, l), d(0.5))
		n = base.F64_sqrt(b)
		o = base.F64_sub(d(1.5707963267948966), base.F64_add(n, base.F64_add(base.F64_mul(n, base.F64_div(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), l))), d(-6.123233995736766e-17))))
		return base.F64_add(o, o)
	}
	q = d(1)
	a = base.F64_mul(base.F64_sub(q, l0), d(0.5))
	h = base.F64_sqrt(a)
	g = base.F64_reinterpret_i64(base.I64_reinterpret_f64(h) & -4294967296)
	r = base.F64_add(base.F64_add(base.F64_mul(base.F64_div(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), q)), h), base.F64_div(base.F64_sub(a, base.F64_mul(g, g)), base.F64_add(h, g))), g)
	s = base.F64_add(r, r)
	goto a
}
func Fn12328(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var K, e, k, c, r, s, L, t, N, O, P, w, Q, l, R, x i
	var y, S, T, V, z, W, X, Y, A, Z, C, aa, ab, n, ac, o i
	var ad, q, E, g, ae, af, ag, ah, ai, aj, f, ak, al, am, an, ao i
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA i
	var aB, aC, aD, aE, aF, aG, aH j
	var aI, aJ, F, aK, G, aL, H, h d
	_, _, _, _, _, _ = O, R, V, ab, ac, ap
	K = m.G0
	e = K - 48
	m.G0 = e
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 36, 4)))
	if 23 < u(k) {
		goto c
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	r = i(1) << (uint(k) % 32)
	if r&14778398 != 0 {
		goto e
	}
	if r&1048672 != 0 {
		goto f
	}
	if k != 9 {
		goto c
	}
	s = 17820852
	L = i(*B(p.Add(a, base.MemoryEA(m, 17820852, 0, 1))))
	if L&15 != 0 {
		goto g
	}
	t = 0
	N = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, s, i(4), 4))), base.Ui32(t), base.Ui32(i(10))))
	if N == t {
		goto h
	}
g:
	O = Fn9547(m, s, 0)
	a = m.M
h:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 456, 4)))
	l = *I(p.Add(a, v(u(c))+220))
	R = base.B2i32(l == 1)
	if l == 1 {
		goto i
	}
	x = 0
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4))) = x
	if l == 1 {
		goto k
	}
	y = 0
l:
	*I(p.Add(a, v(u(e))+40)) = y
	aB = *J(p.Add(a, v(u(e))+40))
	*J(p.Add(a, v(u(e))+16)) = aB
	S = Fn22958(m, l2, w, w, P, e+16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aI = *D(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8)))
	*D(p.Add(a, v(u(c))+176)) = aI
	V = Fn9550(m, 17820852)
	a = m.M
	z = i(*B(p.Add(a, v(u(c))+106)))
	*B(p.Add(a, v(u(c))+204)) = b(z)
	W = *I(p.Add(a, v(u(l0))+4))
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(W)), 6184, 8)))
	*J(p.Add(a, v(u(c))+208)) = aC
	if z != 0 {
		goto m
	}
	aJ = *D(p.Add(a, v(u(c))+176))
	F = aJ
n:
	X = i(*B(p.Add(a, v(u(c))+216)))
	Y = X | 2
	*B(p.Add(a, v(u(c))+216)) = b(Y)
	h = F
b:
	m.G0 = e + 48
	return h
c:
	az = *I(p.Add(a, v(u(l2))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = az
	Fn52178(m, 1233, 0, e)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	h = d(0)
	goto b
e:
	aG = Fn12321(m, c)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	H = base.F64_convert_i64_s(aG)
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 8))) = H
	av = i(*B(p.Add(a, v(u(c))+106)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 204, 1))) = b(av)
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 216, 1))))
	ax = aw | 2
	*B(p.Add(a, v(u(c))+216)) = b(ax)
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(ay)), 6184, 8)))
	*J(p.Add(a, v(u(c))+208)) = aH
	h = H
	goto b
f:
	A = 17820852
	Z = i(*B(p.Add(a, base.MemoryEA(m, 17820852, 0, 1))))
	if Z&15 != 0 {
		goto o
	}
	C = 0
	aa = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, A, i(4), 4))), base.Ui32(C), base.Ui32(i(10))))
	if aa == C {
		goto p
	}
o:
	ab = Fn9547(m, A, 0)
	a = m.M
p:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 220, 4)))
	ac = base.B2i32(n == 1)
	if n == 1 {
		goto q
	}
	o = 0
r:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 456, 4)))
	if n == 1 {
		goto s
	}
	q = 0
t:
	E = *I(p.Add(a, v(u(c))+160))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ae = *I(p.Add(a, v(u(l2))+36))
	if ae != 5 {
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4))) = q
	*I(p.Add(a, v(u(e))+40)) = o
	aD = *J(p.Add(a, v(u(e))+40))
	*J(p.Add(a, v(u(e))+24)) = aD
	af = Fn22958(m, l2, g, g, E, e+24)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	f = af
v:
	if f == 0 {
		goto d
	}
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if ak == 0 {
		goto d
	}
	al = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	am = Fn9478(m, f)
	a = m.M
	aK = Fn13009(m, al, f, f+am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	G = aK
w:
	*D(p.Add(a, v(u(c))+176)) = G
	ap = Fn9550(m, 17820852)
	a = m.M
	aq = i(*B(p.Add(a, v(u(c))+106)))
	*B(p.Add(a, v(u(c))+204)) = b(aq)
	ar = *I(p.Add(a, v(u(l0))+4))
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(ar)), 6184, 8)))
	*J(p.Add(a, v(u(c))+208)) = aF
	as = i(*B(p.Add(a, v(u(c))+216)))
	at = as | 2
	*B(p.Add(a, v(u(c))+216)) = b(at)
	aL = *D(p.Add(a, v(u(c))+176))
	h = aL
	goto b
i:
	x = Q
	goto j
k:
	y = c + 236
	goto l
a:
	return d(0)
m:
	*J(p.Add(a, v(u(c))+176)) = 0
	F = d(0)
	goto n
q:
	o = c + 236
	goto r
s:
	q = ad
	goto t
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4))) = q
	*I(p.Add(a, v(u(e))+40)) = o
	aE = *J(p.Add(a, v(u(e))+40))
	*J(p.Add(a, v(u(e))+32)) = aE
	ah = Fn22958(m, l2, g, g, E, e+32)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	f = aj
	goto v
d:
	ao = 1
	*B(p.Add(a, v(u(c))+106)) = b(ao)
	G = d(0)
	goto w
}
func Fn13452(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, y, N, O, f, P, k, Q, R, S, l, T, U, g, V, n i
	var W, X, Y, o, z, Z, A, aa, ab, C, q, ac, h, c, ad, ae i
	var af, ag, ah, r, D, E, F, ai, aj, ak, G, al, H, am, an, J i
	var s, ao, t, d, ap, aq, ar, as, at, K, au, j, av, aw, ax, ay i
	var w, e, az, aA, L, aB, aC, aD, aE, aF, aG, aH i
	x = m.G0
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))))
	switch y + -247 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	if y == 6 {
		goto g
	}
	aj = Fn13266(m, l0, l1, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	w = aj
h:
	if w == 0 {
		goto c
	}
	e = w
i:
	if l2 == 0 {
		goto b
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 168, 4)))
	L = m.T0[aA].(func(*base.Module, i) i)(m, e)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if 12 < u(L) {
		goto b
	}
	if i(1)<<(uint(L)%32)&5248 == 0 {
		goto b
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if aC != 0 {
		goto b
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 100, 4)))
	*I(p.Add(a, v(u(e))+100)) = aD | 4096
b:
	aE = *I(p.Add(a, v(u(l0))+48))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 332, 4)))
	m.T0[aG].(func(*base.Module, i, i))(m, e, aE)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	return e
c:
	return 0
g:
	av = *I(p.Add(a, u(l0)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 40, 4)))
	ax = m.T0[aw].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	w = ax
	goto h
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 24, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 36, 4))) = l1 + 232
	e = j
	goto i
j:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	H = 0
	am = *I(p.Add(a, v(u(l0))+80))
	an = i(*B(p.Add(a, v(u(l0))+105)))
	if an != 0 {
		goto k
	}
	J = H
l:
	s = 0
	ao = *I(p.Add(a, v(u(l0))+56))
	t = *I(p.Add(a, v(u(l0))+44))
	d = Fn10623(m, l, H, am, J, s, s, ao)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 4))) = t
	*I(p.Add(a, u(d))) = 9767332
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 1))))
	if ap&16 == s {
		goto m
	}
	aq = *I(p.Add(a, v(u(d))+100))
	*I(p.Add(a, v(u(d))+100)) = aq | 128
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 148, 4))) = 2
	ar = *I(p.Add(a, v(u(d))+96))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 88, 4)))
	at = base.I32_div_u_s(ar, as)
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 152, 4))) = at
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 4))) = G
	*I(p.Add(a, u(d))) = 9778120
	if al < 256 {
		goto n
	}
	K = 2
o:
	*I(p.Add(a, v(u(d))+156)) = K
	au = *I(p.Add(a, v(u(d))+100))
	*I(p.Add(a, v(u(d))+100)) = au | 256
	j = d
	goto d
f:
	T = m.G1
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T+380)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	n = *I(p.Add(a, v(u(g))+4))
	if u(V-n) < 184 {
		goto p
	}
	*I(p.Add(a, v(u(g))+4)) = n + 184
	o = n
q:
	if o == 0 {
		goto c
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	A = 0
	aa = *I(p.Add(a, v(u(l0))+80))
	ab = i(*B(p.Add(a, v(u(l0))+105)))
	if ab != 0 {
		goto r
	}
	C = A
s:
	q = 0
	ac = *I(p.Add(a, v(u(l0))+56))
	h = *I(p.Add(a, v(u(l0))+44))
	c = Fn10623(m, o, A, aa, C, q, q, ac)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4))) = h
	*I(p.Add(a, u(c))) = 9767332
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if ad&16 == q {
		goto t
	}
	ae = *I(p.Add(a, v(u(c))+100))
	*I(p.Add(a, v(u(c))+100)) = ae | 128
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 148, 4))) = 2
	af = *I(p.Add(a, v(u(c))+96))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 88, 4)))
	ah = base.I32_div_u_s(af, ag)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 4))) = ah
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = z
	r = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 1))) = b(r)
	*I(p.Add(a, v(u(c))+176)) = r
	*I(p.Add(a, v(u(c))+172)) = h
	*I(p.Add(a, v(u(c))+168)) = r
	*I(p.Add(a, v(u(c))+164)) = 9359917
	*I(p.Add(a, u(c))) = 9778520
	D = 8
	E = base.I32_div_s(Z+7, D)
	if 4 < u(E) {
		goto u
	}
	F = E
v:
	*I(p.Add(a, v(u(c))+156)) = F
	ai = *I(p.Add(a, v(u(c))+100))
	*I(p.Add(a, v(u(c))+100)) = ai&-2305 | 2048
	j = c
	goto d
e:
	N = m.G1
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N+380)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	k = *I(p.Add(a, v(u(f))+4))
	if u(P-k) < 168 {
		goto w
	}
	*I(p.Add(a, v(u(f))+4)) = k + 168
	l = k
x:
	if l != 0 {
		goto j
	}
	goto c
w:
	Q = Fn52150(m, f, 168)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		l = Q
		goto x
	}
	m.ExcPending = 0
	m.G0 = x
	Fn8954(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
p:
	W = Fn52150(m, g, 184)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		o = W
		goto q
	}
	m.ExcPending = 0
	m.G0 = x
	Fn8954(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	C = 14770904
	goto s
u:
	F = D
	goto v
k:
	J = 14770904
	goto l
n:
	K = 1
	goto o
}
func Fn15062(m *base.Module, l0 int32) {
	a := m.M
	var A, c, n, C, o, D, E, F, e, G, q, r, f, H, s, K i
	var g, t, d, L, N, O, P, Q, R, T, V, W, X, Y, Z, aa i
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, w, am, an, ao, ap i
	var aq, ar, as, x, at, au, av, aw, ax, ay, az, y, h, l, aA, z i
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ i
	var aK, aL, aM j
	_, _, _, _, _, _ = E, F, K, Z, ac, aC
	A = m.G0
	c = A - 48
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = l0
	n = 17708212
	C = i(*B(p.Add(a, base.MemoryEA(m, 17708212, 0, 1))))
	if C&15 != 0 {
		goto d
	}
	o = 0
	D = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, n, i(4), 4))), base.Ui32(o), base.Ui32(i(10))))
	if D == o {
		goto e
	}
d:
	E = Fn9547(m, n, 0)
	a = m.M
e:
	F = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17822380, 4)))
	G = i(*B(p.Add(a, k[0])))
	if G != 1 {
		goto f
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if q == r {
		goto g
	}
	f = q
h:
	Fn15063(m, l0, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	s = f + 36
	if s != r {
		f = s
		goto h
	}
g:
	K = Fn9550(m, 17708212)
	a = m.M
c:
	m.G0 = c + 48
	return
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if g == t {
		goto i
	}
	d = t + -36
j:
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 35, 1))))
	if -1 < L {
		goto k
	}
	N = *I(p.Add(a, v(u(d))+24))
	O = *I(p.Add(a, v(u(d))+32))
	Fn9018(m, N, O&2147483647)
	a = m.M
k:
	P = i(*S(p.Add(a, v(u(d))+23)))
	if -1 < P {
		goto l
	}
	Q = *I(p.Add(a, v(u(d))+12))
	R = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, Q, R&2147483647)
	a = m.M
l:
	T = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < T {
		goto m
	}
	V = *I(p.Add(a, u(d)))
	W = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, V, W&2147483647)
	a = m.M
m:
	if g != d {
		d = d + -36
		goto j
	}
i:
	X = 0
	Y = 1
	*B(p.Add(a, k[0])) = b(Y)
	*I(p.Add(a, v(u(e))+4)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = X
	*J(p.Add(a, v(u(c))+32)) = 0
	Z = 0
	aa = *I(p.Add(a, k[1]))
	ab = *I(p.Add(a, k[2]))
	ac = Fn7953(m, c+32, aa, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = i(*S(p.Add(a, v(u(c))+43)))
	if ae < 0 {
		goto n
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = af
	aK = *J(p.Add(a, v(u(c))+32))
	*J(p.Add(a, v(u(c))+16)) = aK
o:
	*I(p.Add(a, v(u(c))+12)) = 9967936
	*I(p.Add(a, v(u(c))+8)) = 8671
	*I(p.Add(a, u(c))) = c + 44
	Fn15065(m, c+16, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto p
	}
	as = *I(p.Add(a, v(u(c))+12))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 4, 4)))
	if x == 0 {
		goto q
	}
	at = *I(p.Add(a, u(c)))
	m.T0[x].(func(*base.Module, i))(m, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto r
	}
q:
	aw = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < aw {
		goto s
	}
	ax = *I(p.Add(a, v(u(c))+16))
	ay = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, ax, ay&2147483647)
	a = m.M
s:
	az = 0
	y = *I(p.Add(a, k[3]))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	aA = base.I32_div_s(l-h, i(36))
	if l == h {
		goto t
	}
	z = 62 - base.I32_clz(aA)<<1
u:
	Fn15066(m, h, l, z, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = Fn9550(m, 17708212)
	a = m.M
	aH = i(*S(p.Add(a, v(u(c))+43)))
	if -1 < aH {
		goto c
	}
	aI = *I(p.Add(a, v(u(c))+32))
	aJ = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, aI, aJ&2147483647)
	a = m.M
	goto c
b:
	return
a:
	aD = i(m.ExcTag)
	aM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aE = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < aE {
		goto v
	}
	aF = *I(p.Add(a, v(u(c))+32))
	aG = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, aF, aG&2147483647)
	a = m.M
v:
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(aM)
		m.ExcPending = 1
	}
	goto b
n:
	ag = *I(p.Add(a, v(u(c))+32))
	ah = *I(p.Add(a, v(u(c))+36))
	Fn7948(m, c+16, ag, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto o
p:
	ak = i(m.ExcTag)
	aL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	al = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 4, 4)))
	if w == 0 {
		goto w
	}
	am = *I(p.Add(a, u(c)))
	m.T0[w].(func(*base.Module, i))(m, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto x
	}
w:
	ap = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < ap {
		goto y
	}
	aq = *I(p.Add(a, v(u(c))+16))
	ar = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, aq, ar&2147483647)
	a = m.M
y:
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(aL)
		m.ExcPending = 1
	}
	goto a
x:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	z = az
	goto u
}
func Fn15217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var af, e, k, c, l, n, z, b, f, o, r, A, C, D, E, ag i
	var ah, F, G, s, ai, aj, ak, g, h, al, am, H, J, K, an, ao i
	var L, N, t, ap, O, P, aq, ar, Q, R, w, as, S, T, at, au i
	var U, V, x, av, aw, ax, ay, az, aA, d, aB, aC, W, aD, aE, X i
	var aF, aG, aH, aI, aJ, aK, aL, Y, Z, aa, aM, aN, ab, ac, y, aO i
	var aP, aQ, q, j, aR, ad, aS, ae, aT, aU, aV i
	_, _, _, _, _, _, _, _ = aj, al, az, aB, aD, aF, aH, aK
	af = m.G0
	e = af - 16
	m.G0 = e
	k = l0
	c = l1
	l = l3
	n = l4
c:
	z = c + -40
	b = k
	f = n
	o = 1 - l
k:
	r = c - b
	A = base.I32_div_s(r, i(40))
	switch A {
	case 0, 1:
		goto b
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	default:
	}
	if 959 < r {
		goto p
	}
	if f&1 == 0 {
		goto q
	}
	Fn15318(m, b, c, l2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	return
r:
	Fn15322(m, e+8, b, c, l2)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	q = 0 - o
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if aR != 1 {
		goto d
	}
	ad = Fn15323(m, b, j, l2)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	ae = j + 40
	aT = Fn15323(m, ae, c, l2)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		goto s
	}
	if ad == 0 {
		k = b
		c = j
		l = q
		n = f
		goto c
	}
	goto b
o:
	Fn15317(m, b, b+40, b+80, b+120, c+-40, l2)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
n:
	g = b + 40
	h = b + 80
	al = Fn15316(m, b, g, h, l2)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	H = c + -40
	J = c + -16
	K = b + 104
	an = Fn15126(m, J, K)
	a = m.M
	if 0 <= base.I32_extend8_s(an) {
		goto t
	}
	t = 255
e:
	if -1 < base.I32_extend8_s(t) {
		goto b
	}
	Fn15315(m, h, H)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	O = b + 104
	P = b + 64
	aq = Fn15126(m, O, P)
	a = m.M
	if 0 <= base.I32_extend8_s(aq) {
		goto u
	}
	w = 255
f:
	if -1 < base.I32_extend8_s(w) {
		goto b
	}
	Fn15315(m, g, h)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	S = b + 64
	T = b + 24
	at = Fn15126(m, S, T)
	a = m.M
	if 0 <= base.I32_extend8_s(at) {
		goto v
	}
	x = 255
g:
	if -1 < base.I32_extend8_s(x) {
		goto b
	}
	Fn15315(m, b, g)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
m:
	aj = Fn15316(m, b, b+40, c+-40, l2)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
l:
	C = c + -40
	D = c + -16
	E = b + 24
	ag = Fn15126(m, D, E)
	a = m.M
	if 0 <= base.I32_extend8_s(ag) {
		goto w
	}
	s = 255
h:
	if -1 < base.I32_extend8_s(s) {
		goto b
	}
	Fn15315(m, b, C)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
w:
	ah = Fn15126(m, E, D)
	a = m.M
	if !(0 <= base.I32_extend8_s(ah)) {
		s = 1
		goto h
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 36, 1))))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 1))))
	s = base.B2i32(u(G) < u(F)) - base.B2i32(u(F) < u(G))
	goto h
a:
	return
t:
	ao = Fn15126(m, K, J)
	a = m.M
	if !(0 <= base.I32_extend8_s(ao)) {
		t = 1
		goto e
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 36, 1))))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 36, 1))))
	t = base.B2i32(u(N) < u(L)) - base.B2i32(u(L) < u(N))
	goto e
u:
	ar = Fn15126(m, P, O)
	a = m.M
	if !(0 <= base.I32_extend8_s(ar)) {
		w = 1
		goto f
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 36, 1))))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 1))))
	w = base.B2i32(u(R) < u(Q)) - base.B2i32(u(Q) < u(R))
	goto f
v:
	au = Fn15126(m, T, S)
	a = m.M
	if !(0 <= base.I32_extend8_s(au)) {
		x = 1
		goto g
	}
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 1))))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 1))))
	x = base.B2i32(u(V) < u(U)) - base.B2i32(u(U) < u(V))
	goto g
p:
	if o != 1 {
		goto x
	}
	if b == c {
		goto b
	}
	az = Fn15320(m, b, c, c, l2)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
q:
	Fn15319(m, b, c, l2)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
x:
	d = b + i(u(A)>>1)*40
	if u(r) < 5121 {
		goto y
	}
	aB = Fn15316(m, b, d, z, l2)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	W = d + -40
	aD = Fn15316(m, b+40, W, c+-80, l2)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	X = d + 40
	aF = Fn15316(m, b+80, X, c+-120, l2)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = Fn15316(m, W, d, X, l2)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn15315(m, b, d)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
z:
	Y = f & 1
	if Y != 0 {
		goto i
	}
	Z = b + -16
	aa = b + 24
	aM = Fn15126(m, Z, aa)
	a = m.M
	if 0 <= base.I32_extend8_s(aM) {
		goto A
	}
	y = 255
j:
	if base.I32_extend8_s(y) < 0 {
		goto i
	}
	aO = Fn15321(m, b, c, l2)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	b = aO
	f = 0
	o = o + 1
	goto k
y:
	aK = Fn15316(m, d, b, z, l2)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto z
i:
	goto r
A:
	aN = Fn15126(m, aa, Z)
	a = m.M
	if !(0 <= base.I32_extend8_s(aN)) {
		y = 1
		goto j
	}
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+-40)), 36, 1))))
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 1))))
	y = base.B2i32(u(ac) < u(ab)) - base.B2i32(u(ab) < u(ac))
	goto j
d:
	Fn15217(m, b, j, l2, q, Y)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	k = j + 40
	l = q
	n = 0
	goto c
s:
	if ad == 0 {
		goto d
	}
	k = ae
	l = q
	n = f
	goto c
}
func Fn15649(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ab, c, ac, ad, g, n, o, D, ae, E, af, ag, ah, F, G, ai i
	var f, aj, ak, q, al, H, am, K, an, ao, ap, L, N, aq, ar, r i
	var as, O, at, P, au, av, aw, Q, R, ax, ay, az, s, aA, x, aB i
	var aC, aD, h, aE, aF, aG, T, t, k, U, y, aH, V, aI, z, W i
	var aJ, aK, aL, aM, aN, d, aO, e, aP, aQ, aR, aS, aT, aU, aV, aW i
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc i
	var X, w, l, Y, A, bd, Z, be, C, aa, bf, bg, bh, bi, bj, bk i
	var bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx i
	var by, bz, bA j
	_, _ = al, as
	ab = m.G0
	c = ab - 96
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4))) = 0
	*J(p.Add(a, v(u(c))+80)) = 0
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 840, 4)))
	ad = *I(p.Add(a, v(u(l0))+836))
	g = ad
c:
	if g != ac {
		goto d
	}
	n = *I(p.Add(a, v(u(c))+84))
	o = *I(p.Add(a, v(u(c))+80))
	if n == o {
		F = o
		G = n
		goto e
	}
	D = 40
	ae = base.I32_div_s(n-o, D)
	E = 1
	Fn15217(m, o, n, c+D, 62-base.I32_clz(ae)<<(uint(E)%32), E)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *I(p.Add(a, v(u(c))+84))
	ah = *I(p.Add(a, v(u(c))+80))
	F = ah
	G = ag
e:
	ai = m.G1
	f = F
f:
	if f == G {
		goto g
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	al = base.B2i32(q < 0)
	if q < 0 {
		goto h
	}
	H = f
i:
	am = *I(p.Add(a, v(u(f))+4))
	if q < 0 {
		goto j
	}
	K = q
k:
	an = Fn52155(m, aj, H, K)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+40)) = an
	ap = *I(p.Add(a, v(u(f))+4))
	L = i(*S(p.Add(a, v(u(f))+11)))
	if L < 0 {
		goto l
	}
	N = L
m:
	*I(p.Add(a, v(u(c))+44)) = N
	aq = *I(p.Add(a, v(u(l1))+12))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 23, 1))))
	as = base.B2i32(r < 0)
	if r < 0 {
		goto n
	}
	O = f + 12
o:
	at = *I(p.Add(a, v(u(f))+16))
	if r < 0 {
		goto p
	}
	P = r
q:
	au = Fn52155(m, aq, O, P)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = au
	aw = *I(p.Add(a, v(u(f))+16))
	Q = i(*S(p.Add(a, v(u(f))+23)))
	if Q < 0 {
		goto r
	}
	R = Q
s:
	*I(p.Add(a, v(u(c))+8)) = R
	ax = Fn28189(m, l1, c+40, c+4)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ai+380)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	x = *I(p.Add(a, v(u(s))+4))
	if u(aA-x) < 8 {
		goto t
	}
	*I(p.Add(a, v(u(s))+4)) = x + 8
	h = x
u:
	if h != 0 {
		goto v
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4))) = 0
w:
	f = f + 40
	goto f
x:
	bg = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 35, 1))))
	if -1 < bg {
		goto y
	}
	bh = *I(p.Add(a, v(u(e))+24))
	bi = *I(p.Add(a, v(u(e))+32))
	Fn9018(m, bh, bi&2147483647)
	a = m.M
y:
	bj = i(*S(p.Add(a, v(u(e))+23)))
	if -1 < bj {
		goto z
	}
	bk = *I(p.Add(a, v(u(e))+12))
	bl = *I(p.Add(a, v(u(e))+20))
	Fn9018(m, bk, bl&2147483647)
	a = m.M
z:
	bm = i(*S(p.Add(a, v(u(e))+11)))
	if -1 < bm {
		goto A
	}
	bn = *I(p.Add(a, u(e)))
	bo = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, bn, bo&2147483647)
	a = m.M
A:
	bp = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 35, 1))))
	if -1 < bp {
		goto B
	}
	bq = *I(p.Add(a, v(u(d))+24))
	br = *I(p.Add(a, v(u(d))+32))
	Fn9018(m, bq, br&2147483647)
	a = m.M
B:
	bs = i(*S(p.Add(a, v(u(d))+23)))
	if -1 < bs {
		goto C
	}
	bt = *I(p.Add(a, v(u(d))+12))
	bu = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, bt, bu&2147483647)
	a = m.M
C:
	bv = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < bv {
		goto D
	}
	bw = *I(p.Add(a, u(d)))
	bx = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, bw, bx&2147483647)
	a = m.M
D:
	g = g + 16
	goto c
a:
	bc = i(m.ExcTag)
	bA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = c + 80
	X = c + 92
	w = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if l == 0 {
		goto E
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if l == Y {
		C = l
		aa = w
		goto F
	}
	A = Y + -40
G:
	bd = Fn15513(m, A)
	a = m.M
	if l != bd {
		A = A + -40
		goto G
	}
	Z = *I(p.Add(a, u(X)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	C = be
	aa = Z
F:
	*I(p.Add(a, v(u(w))+4)) = l
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 4)))
	Fn9018(m, C, bf-C)
	a = m.M
E:
	{
		m.ExcTag = u(bc)
		m.ExcVals[0] = v(bA)
		m.ExcPending = 1
	}
	return
d:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	d = Fn15509(m, c+4, aK, aL, aM, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	e = Fn15512(m, c+40, d)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	aQ = 0
	*B(p.Add(a, v(u(c))+76)) = b(aQ)
	Fn15253(m, c+80, e)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto H
	}
	goto x
g:
	*I(p.Add(a, v(u(c))+40)) = c + 80
	T = c + 40
	t = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if k == 0 {
		goto I
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if k == U {
		z = k
		W = t
		goto J
	}
	y = U + -40
K:
	aH = Fn15513(m, y)
	a = m.M
	if k != aH {
		y = y + -40
		goto K
	}
	V = *I(p.Add(a, u(T)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	z = aI
	W = V
J:
	*I(p.Add(a, v(u(t))+4)) = k
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 4)))
	Fn9018(m, z, aJ-z)
	a = m.M
I:
	m.G0 = c + 96
	return
h:
	H = ak
	goto i
j:
	K = am
	goto k
l:
	N = ap
	goto m
n:
	O = ar
	goto o
p:
	P = at
	goto q
r:
	R = aw
	goto s
t:
	aB = Fn52150(m, s, 8)
	a = m.M
	aC = m.ExcPending
	if aC == 0 {
		h = aB
		goto u
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4))) = ax
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	*I(p.Add(a, v(u(l2))+4)) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4))) = h
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	*I(p.Add(a, v(u(l2))+8)) = aG + 1
	goto w
b:
	a2 = i(m.ExcTag)
	bz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 35, 1))))
	if -1 < a3 {
		goto L
	}
	a4 = *I(p.Add(a, v(u(d))+24))
	a5 = *I(p.Add(a, v(u(d))+32))
	Fn9018(m, a4, a5&2147483647)
	a = m.M
L:
	a6 = i(*S(p.Add(a, v(u(d))+23)))
	if -1 < a6 {
		goto M
	}
	a7 = *I(p.Add(a, v(u(d))+12))
	a8 = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, a7, a8&2147483647)
	a = m.M
M:
	a9 = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < a9 {
		goto N
	}
	ba = *I(p.Add(a, u(d)))
	bb = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, ba, bb&2147483647)
	a = m.M
N:
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(bz)
		m.ExcPending = 1
	}
	goto a
H:
	aS = i(m.ExcTag)
	by = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aT = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 35, 1))))
	if -1 < aT {
		goto O
	}
	aU = *I(p.Add(a, v(u(e))+24))
	aV = *I(p.Add(a, v(u(e))+32))
	Fn9018(m, aU, aV&2147483647)
	a = m.M
O:
	aW = i(*S(p.Add(a, v(u(e))+23)))
	if -1 < aW {
		goto P
	}
	aX = *I(p.Add(a, v(u(e))+12))
	aY = *I(p.Add(a, v(u(e))+20))
	Fn9018(m, aX, aY&2147483647)
	a = m.M
P:
	aZ = i(*S(p.Add(a, v(u(e))+11)))
	if -1 < aZ {
		goto Q
	}
	a0 = *I(p.Add(a, u(e)))
	a1 = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, a0, a1&2147483647)
	a = m.M
Q:
	{
		m.ExcTag = u(aS)
		m.ExcVals[0] = v(by)
		m.ExcPending = 1
	}
	goto b
}
func Fn16062(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var am, c, an, ao, ap, aq, K, L, N, O, P, l, n, Q, R, o i
	var S, ar, as, at, au, av, aw, T, q, ax, ay, az, aA, V, W, X i
	var aB, aC, d, aD, aE, r, Y, aF, s, Z, t, aa, aG, w, ab, g i
	var ac, x, ad, y, aH, z, A, aI, C, D, e, aJ, ae, aK, af, aL i
	var h, E, F, ag, ah, aM, aN, aO, aP, f, ai, aQ, aj, aR, aS, aT i
	var aU, aV, aW, aX, aY, G, aZ, ak, a0, al, a1, a2, H i
	var a3 j
	_, _, _, _, _, _, _, _ = av, aB, aC, aN, aS, aV, aX, a2
	am = m.G0
	c = am - 688
	m.G0 = c
	an = Fn52202(m, l0, c+544, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		goto i
	}
	ap = Fn9211(m, l0, 2)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto b
	}
d:
	if l1 == 0 {
		goto j
	}
	aC = Fn9550(m, 17823448)
	a = m.M
j:
	d = Fn9626(m, c+16)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	r = 0
	Y = Fn64572(m, aE, 65536, r, r)
	a = m.M
	if Y == r {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8))) = 1
k:
	aF = *I(p.Add(a, u(d)))
	s = 0
	Z = Fn64572(m, aF, 2, s, s)
	a = m.M
	if Z == s {
		goto l
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8))) = 10187
l:
	t = 513486
m:
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if aa == 47 {
		goto e
	}
	if aa == 92 {
		goto e
	}
	t = t + -1
	goto m
c:
	m.G0 = c + 688
	return H
b:
	av = 0
	aw = *I(p.Add(a, base.MemoryEA(m, 0, 9720784, 4)))
	T = *I(p.Add(a, k[4]))
	q = -2
n:
	ax = Fn52190(m, l0, 544487, T)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = Fn52190(m, l0, 544487, aw)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	V = 0
	W = base.B2i32(ax == 0) | base.B2i32(az == V)
	if q == V {
		goto o
	}
	if W != 0 {
		q = q + 1
		goto n
	}
o:
	if W != 0 {
		goto d
	}
	X = 0
	aB = Fn9422(m, T, X, 2, 1024)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, 0, 17823480, 4))) = l0
	H = X
	goto c
i:
	K = c + 32
	L = 0
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if N == L {
		o = L
		goto p
	}
	O = 0
	P = N
	l = l0
q:
	if P&255 == 47 {
		goto r
	}
	n = O
s:
	Q = l + 1
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	if R != 0 {
		O = n
		P = R
		l = Q
		goto q
	}
	o = n
p:
	if o != 0 {
		goto t
	}
	S = 0
u:
	ar = Fn52068(m, K, l0, l0+S)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = ar - K
	as = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if as == 0 {
		goto b
	}
	at = Fn9211(m, c+32, 2)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		goto d
	}
	goto b
a:
	return 0
r:
	n = l
	goto s
t:
	S = o - l0 + 1
	goto u
e:
	aG = *I(p.Add(a, u(d)))
	w = 0
	ab = Fn64572(m, aG, 128, w, w)
	a = m.M
	if ab == w {
		goto v
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8))) = 2124
v:
	g = 23
w:
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[5]))), 0, 1))))
	if ac == 47 {
		goto f
	}
	if ac == 92 {
		goto f
	}
	x = -1
	ad = g + x
	if ad != x {
		g = ad
		goto w
	}
	y = x
x:
	aH = *I(p.Add(a, u(d)))
	z = 0
	A = Fn64572(m, aH, 64, z, z)
	a = m.M
	if A == z {
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = 22 - y
	*I(p.Add(a, u(A))) = y + 513464
y:
	aI = *I(p.Add(a, u(d)))
	C = 0
	D = Fn64572(m, aI, 256, C, C)
	a = m.M
	if D == C {
		goto z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4))) = 14
	*I(p.Add(a, u(D))) = 342405
z:
	e = c + 32
	aJ = m.G4
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	aK = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(aK)
	af = ae + -120
	if 89 < u(af) {
		goto A
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(af<<2)), 11141184, 4)))
	h = e
	E = aL
	F = 127
B:
	if F == 0 {
		goto C
	}
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(ag)
	ah = 1
	if ag != 0 {
		h = h + ah
		E = E + ah
		F = F + -1
		goto B
	}
g:
	aO = i(*B(p.Add(a, u(e))))
	if aO == 0 {
		goto D
	}
	aP = Fn9471(m, e, 276951)
	a = m.M
	if aP != 0 {
		goto h
	}
D:
	f = 0
E:
	ai = e + f
	if 127 == f {
		goto F
	}
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[6]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))) = b(aQ)
	aj = f + 1
	if aj != 14 {
		f = aj
		goto E
	}
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = e
	*I(p.Add(a, v(u(c))+4)) = 1550077
	*I(p.Add(a, u(c))) = l0
	aS = Fn9627(m, d, 10187, c)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto G
	}
	aX = Fn9629(m, d)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	G = 1
	Fn64665(m, G)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if l1 == 0 {
		H = G
		goto c
	}
	ak = 17823448
	a0 = i(*B(p.Add(a, base.MemoryEA(m, 17823448, 0, 1))))
	if a0&15 != 0 {
		goto H
	}
	al = 0
	a1 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, ak, i(4), 4))), base.Ui32(al), base.Ui32(i(10))))
	if a1 == al {
		goto I
	}
H:
	a2 = Fn9547(m, ak, 0)
	a = m.M
I:
	H = G
	goto c
f:
	y = g
	goto x
G:
	aU = i(m.ExcTag)
	a3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aV = Fn9629(m, d)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	{
		m.ExcTag = u(aU)
		m.ExcVals[0] = v(a3)
		m.ExcPending = 1
	}
	goto a
A:
	aN = Fn9475(m, ae, e, 128)
	a = m.M
	goto g
C:
	aM = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(aM)
	goto g
F:
	aR = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))) = b(aR)
	goto h
}
func Fn16287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ak, b, H, al, K, L, f, am, l, an, y, ao, z, N, O, A i
	var g, n, c, ap, aq, o, ar, P, as, Q, at, q, au, r, av, C i
	var aw, D, R, T, s, E, t, ax, w, ay, F, az, G, U, V, h i
	var d, aA, aB, aC, W, X, aD, Y, Z, aa, ab, aE, aF, aG, aH, ac i
	var aI, ad, aJ, ae, af, ag, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT i
	var aU, aV, ah, aW, aX, aY, ai, aj, k, aZ, a0, a1, e, a2, a3, a4 i
	var x i
	var a5, a6, a7, a8 j
	_, _, _, _ = an, ar, av, ay
	ak = m.G0
	b = ak - 48
	m.G0 = b
	H = 1
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if K < 0 {
		goto g
	}
	L = K
h:
	if L == 0 {
		x = H
		goto b
	}
	f = 0
	am = *I(p.Add(a, v(u(l0))+4))
	l = i(*S(p.Add(a, v(u(l0))+11)))
	an = base.B2i32(l < f)
	if l < f {
		goto i
	}
	y = l
j:
	if u(y) <= u(f) {
		A = -1
		goto k
	}
	ao = *I(p.Add(a, u(l0)))
	if l < f {
		goto l
	}
	z = l0
m:
	N = Fn9462(m, z+f, 36, y-f)
	a = m.M
	if N != 0 {
		goto n
	}
	O = -1
o:
	A = O
k:
	if A == -1 {
		x = H
		goto b
	}
	g = 1
	n = A + g
	c = Fn7955(m, b+32, l0, n, g, b+20)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto e
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	ar = base.B2i32(o < 0)
	if o < 0 {
		goto p
	}
	P = o
q:
	if P != 1 {
		e = g
		goto a
	}
	as = *I(p.Add(a, u(c)))
	if o < 0 {
		goto r
	}
	Q = c
s:
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	if at != 65 {
		e = g
		goto a
	}
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = q
	au = *I(p.Add(a, v(u(l0))+4))
	r = i(*S(p.Add(a, v(u(l0))+11)))
	av = base.B2i32(r < q)
	if r < q {
		goto t
	}
	C = r
u:
	if u(C) <= u(n) {
		s = -1
		goto v
	}
	aw = *I(p.Add(a, u(l0)))
	if r < q {
		goto w
	}
	D = l0
x:
	R = Fn9462(m, D+n, 36, C-n)
	a = m.M
	if R != 0 {
		goto y
	}
	T = -1
z:
	s = T
v:
	if s == -1 {
		e = g
		goto a
	}
	E = 1
	t = s + E
	ax = *I(p.Add(a, v(u(l0))+4))
	w = i(*S(p.Add(a, v(u(l0))+11)))
	ay = base.B2i32(w < 0)
	if w < 0 {
		goto A
	}
	F = w
B:
	if u(F) <= u(t) {
		h = -1
		goto C
	}
	az = *I(p.Add(a, u(l0)))
	if w < 0 {
		goto D
	}
	G = l0
E:
	U = Fn9462(m, G+t, 36, F-t)
	a = m.M
	if U != 0 {
		goto F
	}
	V = -1
G:
	h = V
C:
	if h == -1 {
		e = E
		goto a
	}
	if h-s != 4 {
		e = E
		goto a
	}
	d = Fn7955(m, b+20, l0, t, 3, b+8)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto c
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if aC < 0 {
		goto H
	}
	W = d
I:
	X = Fn9460(m, W, 0, 16)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto c
	}
	if X != 0 {
		goto J
	}
	k = 1
d:
	aZ = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < aZ {
		e = k
		goto a
	}
	a0 = *I(p.Add(a, u(d)))
	a1 = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, a0, a1&2147483647)
	a = m.M
	e = k
a:
	a2 = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < a2 {
		x = e
		goto b
	}
	a3 = *I(p.Add(a, u(c)))
	a4 = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, a3, a4&2147483647)
	a = m.M
	x = e
b:
	m.G0 = b + 48
	return x
g:
	L = al
	goto h
i:
	y = am
	goto j
l:
	z = ao
	goto m
n:
	O = N - z
	goto o
e:
	return 0
p:
	P = aq
	goto q
r:
	Q = as
	goto s
t:
	C = au
	goto u
w:
	D = aw
	goto x
y:
	T = R - D
	goto z
A:
	F = ax
	goto B
D:
	G = az
	goto E
F:
	V = U - G
	goto G
K:
	aT = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if -1 < aT {
		goto L
	}
	aU = *I(p.Add(a, u(l3)))
	aV = *I(p.Add(a, v(u(l3))+8))
	Fn9018(m, aU, aV&2147483647)
	a = m.M
L:
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8)))
	*J(p.Add(a, u(l3))) = a8
	ah = 8
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ag+ah)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3+ah)), 0, 4))) = aW
	aX = *I(p.Add(a, u(l1)))
	if aX != 0 {
		k = ad
		goto d
	}
	aY = *I(p.Add(a, v(u(l3))+4))
	ai = i(*S(p.Add(a, v(u(l3))+11)))
	if ai < 0 {
		goto M
	}
	aj = ai
N:
	k = base.B2i32(aj != 43)
	goto d
c:
	aP = i(m.ExcTag)
	a7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < aQ {
		goto O
	}
	aR = *I(p.Add(a, u(c)))
	aS = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aR, aS&2147483647)
	a = m.M
O:
	{
		m.ExcTag = u(aP)
		m.ExcVals[0] = v(a7)
		m.ExcPending = 1
	}
	goto e
J:
	Y = X * 1000
	Z = 4095000
	if u(Y) < u(Z) {
		goto P
	}
	aa = Z
Q:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = aa
	ab = Fn7955(m, b+8, l0, h+1, 20, b+47)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto f
	}
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if -1 < aF {
		goto R
	}
	aG = *I(p.Add(a, u(l2)))
	aH = *I(p.Add(a, v(u(l2))+8))
	Fn9018(m, aG, aH&2147483647)
	a = m.M
R:
	a5 = *J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8)))
	*J(p.Add(a, u(l2))) = a5
	ac = 8
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ab+ac)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2+ac)), 0, 4))) = aI
	ad = 1
	aJ = *I(p.Add(a, v(u(l2))+4))
	ae = i(*S(p.Add(a, v(u(l2))+11)))
	if ae < 0 {
		goto S
	}
	af = ae
T:
	if af != 20 {
		k = ad
		goto d
	}
	ag = Fn7955(m, b+8, l0, h+21, -1, b+47)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto f
	}
	goto K
H:
	W = aB
	goto I
P:
	aa = Y
	goto Q
f:
	aL = i(m.ExcTag)
	a6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < aM {
		goto U
	}
	aN = *I(p.Add(a, u(d)))
	aO = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, aN, aO&2147483647)
	a = m.M
U:
	{
		m.ExcTag = u(aL)
		m.ExcVals[0] = v(a6)
		m.ExcPending = 1
	}
	goto c
S:
	af = aJ
	goto T
M:
	aj = aY
	goto N
}
func Fn16716(m *base.Module, l0 int32) int64 {
	a := m.M
	var d9, c, ea, eb, ec, ed, ee, ef, bu, eg, eh, bv, x, ei, ej, ek i
	var aq, e, bw, el, bx, by, L, ar, t, l, em, bz, en, bA, C, g i
	var bB, U, eo, n, bC, as, r, bD, bE, at, bF, au, bG, av, ep, eq i
	var bH, bI, bJ, bK, bL, er, D, bM, y, bN, aw, bO, ax, es, bP, bQ i
	var bR, et, bS, V, bT, eu, ay, az, ev, E, bU, aA, bV, bW, bX, bY i
	var bZ, b0, b1, aB, O, ac, ew, b2, b3, b4, ex, aC, b5, b6, b7, b8 i
	var W, ey, aD, ad, aE, b9, aF, aG, ez, aH, ca, cb, cc, cd, ce, cf i
	var cg, X, P, ch, ci, eA, eB, cj, ck, ae, af, cl, eC, cm, cn, aI i
	var co, cp, cq, cr, cs, ct, aJ, cu, eD, cv, aK, cw, Q, cx, cy, cz i
	var aL, cA, aM, cB, aN, eE, eF, aO, aP, cC, cD, aQ, cE, eG, cF, aR i
	var cG, cH, eH, eI, aS, eJ, eK, eL, eM, eN, eO, aT, z, f, cI, eP i
	var cJ, cK, N, aU, w, o, eQ, cL, eR, cM, F, h, cN, Y, eS, q i
	var cO, aV, s, cP, cQ, aW, cR, aX, cS, aY, eT, eU, cT, cU, cV, cW i
	var cX, eV, G, cY, A, cZ, aZ, c0, a0, eW, c1, c2, c3, eX, c4, Z i
	var c5, eY, a1, a2, eZ, H, c6, a3, c7, c8, c9, da, db, dc, dd, a4 i
	var R, ag, e0, de, df, dg, e1, a5, dh, di, dj, dk, aa, e2, a6, ah i
	var a7, dl, a8, a9, e3, ba, dm, dn, do, dp, dq, dr, ds, ab, S, dt i
	var du, e4, e5, dv, dw, ai, aj, dx, e6, dy, dz, bb, dA, dB, dC, dD i
	var dE, dF, bc, dG, e7, dH, bd, dI, T, dJ, dK, dL, be, dM, bf, dN i
	var bg, e8, e9, bh, bi, dO, dP, bj, dQ, fa, dR, bk, dS, dT, fb, fc i
	var fd, fe, ff, fg, dU, fh, fi i
	var bl, bm d
	var bn, ak, dV, fj, bo, dW, bp, bq, dX, dY, al, dZ, d0, am, d1, fk j
	var an, d2, fl, br, d3, bs, bt, d4, d5, ao, d6, d7, ap, d8, fm, K j
	_, _, _, _, _, _, _, _ = eo, ew, ex, eH, eS, e0, e1, fb
	d9 = m.G0
	c = d9 - 128
	m.G0 = c
	ea = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	if ea == 0 {
		goto K
	}
	eb = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if eb != 1 {
		goto L
	}
	ec = *I(p.Add(a, u(l0)))
	ed = *I(p.Add(a, base.MemoryEA(m, v(u(ec)), 128, 4)))
	bl = m.T0[ed].(func(*base.Module, i) d)(m, l0)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	if base.F64_lt(bl, d(-9.223372036854776e+18)) != 0 {
		goto M
	}
	if base.F64_gt(bl, d(9.223372036854775e+18)) == 0 {
		goto N
	}
M:
	ef = i(*B(p.Add(a, v(u(l0))+107)))
	if ef != 0 {
		goto O
	}
	bu = 774777
P:
	Fn13471(m, l0, bu)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	eh = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(eh)
	K = 0
b:
	m.G0 = c + 128
	return K
K:
	aS = *I(p.Add(a, v(u(l0))+160))
	if aS == 0 {
		goto Q
	}
	eJ = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4)))
	eK = *I(p.Add(a, base.MemoryEA(m, v(u(eJ)), 24, 4)))
	m.T0[eK].(func(*base.Module, i))(m, aS)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
Q:
	eM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if eM != 4 {
		goto R
	}
	eN = i(*B(p.Add(a, v(u(l0))+107)))
	eO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 336, 4)))
	aT = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = aT
	*I(p.Add(a, v(u(c))+88)) = c + 92
	*I(p.Add(a, v(u(c))+80)) = 9
	*B(p.Add(a, v(u(c))+84)) = b(aT)
	*J(p.Add(a, v(u(c))+72)) = 1
	z = l0 + eO*56 + 224
	f = c + 72
	cI = base.I32_div_s(i(1), i(9))
	eP = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	cJ = 8
	cK = 9
	N = base.I32_div_s(eP+cJ, cK)
	aU = *I(p.Add(a, u(z)))
	w = base.I32_div_s(aU+cJ, cK)
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	switch i(2) {
	case 0:
		goto S
	case 1, 2:
		goto T
	case 3:
		goto U
	case 4:
		goto V
	default:
		F = 0
	}
e:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	cN = o - w
	Y = w + cI
	eS = base.B2i32(o < Y)
	if o < Y {
		goto W
	}
	q = aT
X:
	if -1 < q+aU {
		goto Y
	}
	cO = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = cO
	*B(p.Add(a, v(u(f))+12)) = b(cO)
	*J(p.Add(a, u(f))) = 1
k:
	if eN != 1 {
		goto Z
	}
	aj = c + 72
	dx = c + 8
	e6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 12, 1))))
	if e6 != 0 {
		bs = 0
		goto l
	}
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 16, 4)))
	dz = *I(p.Add(a, u(aj)))
	if 1 <= dz {
		goto aa
	}
	dD = dy
	d3 = 0
ab:
	*J(p.Add(a, base.MemoryEA(m, v(u(dx)), 0, 8))) = d3
	dE = 0
	dF = *I(p.Add(a, v(u(aj))+4))
	if dF < 1 {
		bd = dE
		goto m
	}
	bc = dD
	dG = dF + 9
ac:
	e7 = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 4)))
	if e7 == 0 {
		goto ad
	}
	dI = 1
ae:
	dT = dI
af:
	fb = Fn28811(m, z, 30, dT)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	fm = *J(p.Add(a, v(u(c))+8))
	K = fm
	goto b
L:
	bn = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = bn
	bv = 0
	*I(p.Add(a, v(u(c))+28)) = bv
	*I(p.Add(a, v(u(c))+24)) = c + 28
	*I(p.Add(a, v(u(c))+16)) = 9
	*B(p.Add(a, v(u(c))+20)) = b(bv)
	*J(p.Add(a, v(u(c))+8)) = 1
	x = Fn16717(m, l0, c+8)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	if x == 0 {
		K = bn
		goto b
	}
	ej = i(*B(p.Add(a, v(u(l0))+106)))
	if ej&1 != 0 {
		K = bn
		goto b
	}
	ek = i(*B(p.Add(a, v(u(l0))+107)))
	aq = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = aq
	*I(p.Add(a, v(u(c))+88)) = c + 92
	*I(p.Add(a, v(u(c))+80)) = 9
	*B(p.Add(a, v(u(c))+84)) = b(aq)
	*J(p.Add(a, v(u(c))+72)) = 1
	e = c + 72
	bw = base.I32_div_s(i(1), i(9))
	el = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	bx = 8
	by = 9
	L = base.I32_div_s(el+bx, by)
	ar = *I(p.Add(a, u(x)))
	t = base.I32_div_s(ar+bx, by)
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	switch i(2) {
	case 0:
		goto ag
	case 1, 2:
		goto ah
	case 3:
		goto ai
	case 4:
		goto aj
	default:
		C = 0
	}
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	bB = l - t
	U = t + bw
	eo = base.B2i32(l < U)
	if l < U {
		goto ak
	}
	n = aq
al:
	if -1 < n+ar {
		goto am
	}
	bC = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = bC
	*B(p.Add(a, v(u(e))+12)) = b(bC)
	*J(p.Add(a, u(e))) = 1
n:
	if ek != 1 {
		goto an
	}
	af = c + 72
	cl = c + 64
	eC = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 12, 1))))
	if eC != 0 {
		bp = 0
		goto o
	}
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 16, 4)))
	cn = *I(p.Add(a, u(af)))
	if 1 <= cn {
		goto ao
	}
	cr = cm
	dW = 0
ap:
	*J(p.Add(a, base.MemoryEA(m, v(u(cl)), 0, 8))) = dW
	cs = 0
	ct = *I(p.Add(a, v(u(af))+4))
	if ct < 1 {
		aK = cs
		goto p
	}
	aJ = cr
	cu = ct + 9
aq:
	eD = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	if eD == 0 {
		goto ar
	}
	cw = 1
as:
	cH = cw
at:
	eH = Fn28811(m, x, 30, cH)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	fk = *J(p.Add(a, v(u(c))+64))
	K = fk
	goto b
N:
	K = base.I64_trunc_sat_f64_s(base.F64_nearest(bl))
	goto b
a:
	return 0
O:
	bu = 984066
	goto P
ag:
	C = 10
	goto f
aj:
	en = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 1))))
	if en != 0 {
		goto au
	}
	bA = 10
av:
	C = bA
	goto f
ai:
	em = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 1))))
	if em != 0 {
		goto aw
	}
	bz = 0
ax:
	C = bz
	goto f
ah:
	C = 5
	goto f
aw:
	bz = 10
	goto ax
au:
	bA = 0
	goto av
am:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4)))
	if l < U {
		goto ay
	}
	r = bw
az:
	if e == x {
		bI = as
		goto aA
	}
	if r < L {
		goto aB
	}
	bD = r
aC:
	bE = 2
	at = bD<<(uint(bE)%32) + t<<(uint(bE)%32)
	if at < 1 {
		goto aD
	}
	bF = at + as
	au = at + g + -4
aE:
	bG = -4
	av = bF + bG
	ep = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4))) = ep
	if u(as) < u(av) {
		bF = av
		au = au + bG
		goto aE
	}
aD:
	eq = i(*B(p.Add(a, v(u(x))+12)))
	*B(p.Add(a, v(u(e))+12)) = b(eq)
	if l < t {
		goto aF
	}
	bH = t
aG:
	*I(p.Add(a, u(e))) = bH * 9
	bI = g
aA:
	if r <= L {
		goto aH
	}
	if l < U {
		goto aI
	}
	bJ = U
aJ:
	bK = (bJ - (t + L)) << 2
	if bK == 0 {
		ae = n
		goto q
	}
	bL = 2
	base.MemoryFill(m, g+t<<(uint(bL)%32)+L<<(uint(bL)%32), i(0), bK)
	ae = n
q:
	*I(p.Add(a, v(u(e))+4)) = ae
	goto n
ak:
	n = bB * 9
	goto al
ay:
	r = bB
	goto az
aB:
	bD = L
	goto aC
aF:
	bH = l
	goto aG
aH:
	er = *I(p.Add(a, v(u(x))+4))
	if er <= n {
		ae = n
		goto q
	}
	D = r + t
	bM = D<<2 + -4
	y = g + bM
	bN = r * 9
	if n != bN {
		goto aK
	}
	aw = bI + bM
	if C == 5 {
		goto aL
	}
	if C != 0 {
		goto g
	}
	bO = L - r
	if bO < 1 {
		goto g
	}
	ax = aw + bO<<2
aM:
	es = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	if es != 0 {
		goto r
	}
	bP = ax + -4
	if u(bP) <= u(aw) {
		goto g
	}
	ax = bP
	goto aM
aI:
	bJ = l
	goto aJ
h:
	if L <= r {
		goto s
	}
	if u(ar+16) < 17 {
		goto aN
	}
	bU = D
aO:
	if n != 0 {
		goto aP
	}
	aA = bU
aQ:
	if l <= aA {
		goto s
	}
	bV = 2
	bW = aA << (uint(bV) % 32)
	bX = g + bW
	bY = bX + 4
	bZ = l<<(uint(bV)%32) + g
	if u(bZ) < u(bY) {
		goto aR
	}
	b0 = bZ
aS:
	b1 = (g^-1-bW+b0)&-4 + 4
	if b1 == 0 {
		goto s
	}
	base.MemoryFill(m, bX, i(0), b1)
s:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if 999999999 < aB {
		goto aT
	}
	if aB != 0 {
		X = E
		P = n
		goto c
	}
	aF = E
aU:
	if aF == g {
		goto aV
	}
	aG = aF + -4
	ez = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	if ez != 0 {
		X = aG
		P = n
		goto c
	}
	aF = aG
	goto aU
aW:
	ev = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, u(y))) = ev + 1
	E = y
	goto h
r:
	if 1 <= D {
		goto aW
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = 1000000000
	E = y + 4
	goto h
aK:
	et = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u((bN+(n^-1))<<2+i(k[7]))), 0, 4)))
	V = base.I32_div_s(et, bS)
	bT = 10
	eu = base.I32_div_s(V, bT)
	ay = V - eu*bT
	if C < ay {
		goto aX
	}
	if C != 5 {
		az = V
		goto y
	}
	if ay != 5 {
		az = V
		goto y
	}
aX:
	az = V + 10
y:
	*I(p.Add(a, u(y))) = (az - ay) * bS
	E = y
	goto h
g:
	if r != 0-t {
		E = y
		goto h
	}
	bR = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = bR
	*B(p.Add(a, v(u(e))+12)) = b(bR)
	*J(p.Add(a, u(e))) = 1
	goto n
aL:
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 4, 4)))
	if 599999999 < bQ {
		goto r
	}
	if 99999999 < u(bQ+-500000000) {
		goto g
	}
	goto r
aN:
	bU = 1
	goto aO
aP:
	aA = D
	goto aQ
aR:
	b0 = bY
	goto aS
c:
	ch = *I(p.Add(a, u(e)))
	ci = base.I32_rem_s(ch, i(9))
	if ci == 0 {
		goto z
	}
	eA = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	eB = *I(p.Add(a, base.MemoryEA(m, v(u(ci<<2+i(k[7]))), 0, 4)))
	if eA < eB {
		goto z
	}
	*I(p.Add(a, u(e))) = ch + 1
z:
	cj = 0
	if cj < P {
		goto aY
	}
	ck = cj
aZ:
	ae = ck
	goto q
aT:
	*I(p.Add(a, u(E))) = aB + -1000000000
	O = E + -4
a0:
	if u(O) < u(g) {
		goto a1
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	ew = base.B2i32(999999998 < ac)
	if 999999998 < ac {
		goto a2
	}
	b2 = 1
a3:
	*I(p.Add(a, u(O))) = b2 + ac
	if 999999998 < ac {
		O = O + -4
		goto a0
	}
	X = O + 0
	P = n
	goto c
a1:
	b3 = t << 2
	b4 = r + -1
	ex = base.B2i32(D < l)
	if D < l {
		goto a4
	}
	aC = b4
a5:
	b5 = 0
	if b5 < aC {
		goto a6
	}
	b6 = b5
a7:
	b7 = b6 << 2
	b8 = g + b3 + b7
	if 1 <= b7+b3 {
		goto a8
	}
	ad = b8
a9:
	if D < l {
		goto ba
	}
	aE = b4 * 9
bb:
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4))) = 1
	b9 = *I(p.Add(a, u(e)))
	if b9 < l*9 {
		goto bc
	}
	X = ad
	P = aE
	goto c
a2:
	b2 = -999999999
	goto a3
a4:
	aC = r
	goto a5
a6:
	b6 = aC
	goto a7
a8:
	W = b8
bd:
	if u(g+l<<2) <= u(W) {
		goto be
	}
	ey = *I(p.Add(a, base.MemoryEA(m, v(u(W+-4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4))) = ey
be:
	aD = W + -4
	if u(g) < u(aD) {
		W = aD
		goto bd
	}
	ad = aD
	goto a9
ba:
	aE = n
	goto bb
bc:
	*I(p.Add(a, u(e))) = b9 + 1
	X = ad
	P = aE
	goto c
aV:
	aH = 0
	*B(p.Add(a, v(u(e))+12)) = b(aH)
	*I(p.Add(a, u(e))) = 1
	if aH < n {
		goto bf
	}
	ca = aH
bg:
	*I(p.Add(a, v(u(e))+4)) = ca
	if r < 0 {
		goto A
	}
	cb = 2
	cc = D << (uint(cb) % 32)
	cd = t << (uint(cb) % 32)
	ce = cc - cd
	if u(g-cd+cc) < u(ce) {
		goto bh
	}
	cf = ce
bi:
	cg = cf + 4
	if cg == 0 {
		goto A
	}
	base.MemoryFill(m, g, i(0), cg)
A:
	goto n
bf:
	ca = n
	goto bg
bh:
	cf = 0
	goto bi
aY:
	ck = P
	goto aZ
an:
	Q = c + 72
	cx = c + 64
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 16, 4)))
	cz = *I(p.Add(a, u(Q)))
	if cz < 1 {
		goto bj
	}
	aL = cy
	cA = cz + 9
	bq = 0
bk:
	if bq < -9223372036 {
		goto B
	}
	dX = bq * 1000000000
	dY = j(*I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4))))
	if dX < dY|j(-9223372036854775807-1) {
		goto B
	}
	al = dX - dY
	aM = aL + 4
	cB = cA + -9
	if 9 < cB {
		aL = aM
		cA = cB
		bq = al
		goto bk
	}
	aN = i(*B(p.Add(a, v(u(Q))+12)))
	if aN != 0 {
		aO = aM
		aP = aN
		am = al
		goto C
	}
	if al == j(-9223372036854775807-1) {
		d0 = 9223372036854775807
		goto D
	}
	aO = aM
	aP = aN
	am = al
C:
	if aP&1 != 0 {
		goto bl
	}
	d1 = 0 - am
bm:
	*J(p.Add(a, base.MemoryEA(m, v(u(cx)), 0, 8))) = d1
	cC = 0
	cD = *I(p.Add(a, v(u(Q))+4))
	if cD < 1 {
		aR = cC
		goto t
	}
	aQ = aO
	cE = cD + 9
bn:
	eG = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	if eG == 0 {
		goto bo
	}
	cG = 1
bp:
	cH = cG
	goto at
p:
	cw = aK
	goto as
o:
	*J(p.Add(a, base.MemoryEA(m, v(u(cl)), 0, 8))) = bp
	aK = 2
	goto p
ao:
	aI = cm
	co = cn + 9
	ak = 0
bq:
	dV = -1
	if 18446744073 < v(ak) {
		bp = dV
		goto o
	}
	fj = j(*I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4))))
	bo = ak*1000000000 + fj
	if v(bo) < v(ak) {
		bp = dV
		goto o
	}
	cp = aI + 4
	cq = co + -9
	if 9 < cq {
		aI = cp
		co = cq
		ak = bo
		goto bq
	}
	cr = cp
	dW = bo
	goto ap
ar:
	cv = cu + -9
	if 9 < cv {
		aJ = aJ + 4
		cu = cv
		goto aq
	}
	aK = cs
	goto p
t:
	cG = aR
	goto bp
bj:
	eF = i(*B(p.Add(a, v(u(Q))+12)))
	aO = cy
	aP = eF
	am = 0
	goto C
D:
	*J(p.Add(a, base.MemoryEA(m, v(u(cx)), 0, 8))) = d0
	aR = 2
	goto t
B:
	eE = i(*B(p.Add(a, v(u(Q))+12)))
	if eE != 0 {
		goto br
	}
	dZ = 9223372036854775807
bs:
	d0 = dZ
	goto D
br:
	dZ = j(-9223372036854775807 - 1)
	goto bs
bl:
	d1 = am
	goto bm
bt:
	aR = cC
	goto t
bo:
	cF = cE + -9
	if 9 < cF {
		aQ = aQ + 4
		cE = cF
		goto bn
	}
	goto bt
R:
	fd = *I(p.Add(a, u(l0)))
	fe = *I(p.Add(a, base.MemoryEA(m, v(u(fd)), 128, 4)))
	bm = m.T0[fe].(func(*base.Module, i) d)(m, l0)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	if base.F64_lt(bm, d(-9.223372036854776e+18)) != 0 {
		goto bu
	}
	if base.F64_gt(bm, d(9.223372036854775e+18)) == 0 {
		goto bv
	}
bu:
	fg = i(*B(p.Add(a, v(u(l0))+107)))
	if fg != 0 {
		goto bw
	}
	dU = 774777
bx:
	Fn13471(m, l0, dU)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	fi = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(fi)
	K = 0
	goto b
S:
	F = 10
	goto e
V:
	eR = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if eR != 0 {
		goto by
	}
	cM = 10
bz:
	F = cM
	goto e
U:
	eQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if eQ != 0 {
		goto bA
	}
	cL = 0
bB:
	F = cL
	goto e
T:
	F = 5
	goto e
bA:
	cL = 10
	goto bB
by:
	cM = 0
	goto bz
Y:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 4)))
	if o < Y {
		goto bC
	}
	s = cI
bD:
	if f == z {
		cU = aV
		goto bE
	}
	if s < N {
		goto bF
	}
	cP = s
bG:
	cQ = 2
	aW = cP<<(uint(cQ)%32) + w<<(uint(cQ)%32)
	if aW < 1 {
		goto bH
	}
	cR = aW + aV
	aX = aW + h + -4
bI:
	cS = -4
	aY = cR + cS
	eT = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 4))) = eT
	if u(aV) < u(aY) {
		cR = aY
		aX = aX + cS
		goto bI
	}
bH:
	eU = i(*B(p.Add(a, v(u(z))+12)))
	*B(p.Add(a, v(u(f))+12)) = b(eU)
	if o < w {
		goto bJ
	}
	cT = w
bK:
	*I(p.Add(a, u(f))) = cT * 9
	cU = h
bE:
	if s <= N {
		goto bL
	}
	if o < Y {
		goto bM
	}
	cV = Y
bN:
	cW = (cV - (w + N)) << 2
	if cW == 0 {
		ai = q
		goto u
	}
	cX = 2
	base.MemoryFill(m, h+w<<(uint(cX)%32)+N<<(uint(cX)%32), i(0), cW)
	ai = q
u:
	*I(p.Add(a, v(u(f))+4)) = ai
	goto k
W:
	q = cN * 9
	goto X
bC:
	s = cN
	goto bD
bF:
	cP = N
	goto bG
bJ:
	cT = o
	goto bK
bL:
	eV = *I(p.Add(a, v(u(z))+4))
	if eV <= q {
		ai = q
		goto u
	}
	G = s + w
	cY = G<<2 + -4
	A = h + cY
	cZ = s * 9
	if q != cZ {
		goto bO
	}
	aZ = cU + cY
	if F == 5 {
		goto bP
	}
	if F != 0 {
		goto i
	}
	c0 = N - s
	if c0 < 1 {
		goto i
	}
	a0 = aZ + c0<<2
bQ:
	eW = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
	if eW != 0 {
		goto v
	}
	c1 = a0 + -4
	if u(c1) <= u(aZ) {
		goto i
	}
	a0 = c1
	goto bQ
bM:
	cV = o
	goto bN
j:
	if N <= s {
		goto w
	}
	if u(aU+16) < 17 {
		goto bR
	}
	c6 = G
bS:
	if q != 0 {
		goto bT
	}
	a3 = c6
bU:
	if o <= a3 {
		goto w
	}
	c7 = 2
	c8 = a3 << (uint(c7) % 32)
	c9 = h + c8
	da = c9 + 4
	db = o<<(uint(c7)%32) + h
	if u(db) < u(da) {
		goto bV
	}
	dc = db
bW:
	dd = (h^-1-c8+dc)&-4 + 4
	if dd == 0 {
		goto w
	}
	base.MemoryFill(m, c9, i(0), dd)
w:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if 999999999 < a4 {
		goto bX
	}
	if a4 != 0 {
		ab = H
		S = q
		goto d
	}
	a8 = H
bY:
	if a8 == h {
		goto bZ
	}
	a9 = a8 + -4
	e3 = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 4)))
	if e3 != 0 {
		ab = a9
		S = q
		goto d
	}
	a8 = a9
	goto bY
b0:
	eZ = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	*I(p.Add(a, u(A))) = eZ + 1
	H = A
	goto j
v:
	if 1 <= G {
		goto b0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = 1000000000
	H = A + 4
	goto j
bO:
	eX = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u((cZ+(q^-1))<<2+i(k[7]))), 0, 4)))
	Z = base.I32_div_s(eX, c4)
	c5 = 10
	eY = base.I32_div_s(Z, c5)
	a1 = Z - eY*c5
	if F < a1 {
		goto b1
	}
	if F != 5 {
		a2 = Z
		goto E
	}
	if a1 != 5 {
		a2 = Z
		goto E
	}
b1:
	a2 = Z + 10
E:
	*I(p.Add(a, u(A))) = (a2 - a1) * c4
	H = A
	goto j
i:
	if s != 0-w {
		H = A
		goto j
	}
	c3 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = c3
	*B(p.Add(a, v(u(f))+12)) = b(c3)
	*J(p.Add(a, u(f))) = 1
	goto k
bP:
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 4, 4)))
	if 599999999 < c2 {
		goto v
	}
	if 99999999 < u(c2+-500000000) {
		goto i
	}
	goto v
bR:
	c6 = 1
	goto bS
bT:
	a3 = G
	goto bU
bV:
	dc = da
	goto bW
d:
	dt = *I(p.Add(a, u(f)))
	du = base.I32_rem_s(dt, i(9))
	if du == 0 {
		goto F
	}
	e4 = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	e5 = *I(p.Add(a, base.MemoryEA(m, v(u(du<<2+i(k[7]))), 0, 4)))
	if e4 < e5 {
		goto F
	}
	*I(p.Add(a, u(f))) = dt + 1
F:
	dv = 0
	if dv < S {
		goto b2
	}
	dw = dv
b3:
	ai = dw
	goto u
bX:
	*I(p.Add(a, u(H))) = a4 + -1000000000
	R = H + -4
b4:
	if u(R) < u(h) {
		goto b5
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	e0 = base.B2i32(999999998 < ag)
	if 999999998 < ag {
		goto b6
	}
	de = 1
b7:
	*I(p.Add(a, u(R))) = de + ag
	if 999999998 < ag {
		R = R + -4
		goto b4
	}
	ab = R + 0
	S = q
	goto d
b5:
	df = w << 2
	dg = s + -1
	e1 = base.B2i32(G < o)
	if G < o {
		goto b8
	}
	a5 = dg
b9:
	dh = 0
	if dh < a5 {
		goto ca
	}
	di = dh
cb:
	dj = di << 2
	dk = h + df + dj
	if 1 <= dj+df {
		goto cc
	}
	ah = dk
cd:
	if G < o {
		goto ce
	}
	a7 = dg * 9
cf:
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4))) = 1
	dl = *I(p.Add(a, u(f)))
	if dl < o*9 {
		goto cg
	}
	ab = ah
	S = a7
	goto d
b6:
	de = -999999999
	goto b7
b8:
	a5 = s
	goto b9
ca:
	di = a5
	goto cb
cc:
	aa = dk
ch:
	if u(h+o<<2) <= u(aa) {
		goto ci
	}
	e2 = *I(p.Add(a, base.MemoryEA(m, v(u(aa+-4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = e2
ci:
	a6 = aa + -4
	if u(h) < u(a6) {
		aa = a6
		goto ch
	}
	ah = a6
	goto cd
ce:
	a7 = q
	goto cf
cg:
	*I(p.Add(a, u(f))) = dl + 1
	ab = ah
	S = a7
	goto d
bZ:
	ba = 0
	*B(p.Add(a, v(u(f))+12)) = b(ba)
	*I(p.Add(a, u(f))) = 1
	if ba < q {
		goto cj
	}
	dm = ba
ck:
	*I(p.Add(a, v(u(f))+4)) = dm
	if s < 0 {
		goto G
	}
	dn = 2
	do = G << (uint(dn) % 32)
	dp = w << (uint(dn) % 32)
	dq = do - dp
	if u(h-dp+do) < u(dq) {
		goto cl
	}
	dr = dq
cm:
	ds = dr + 4
	if ds == 0 {
		goto G
	}
	base.MemoryFill(m, h, i(0), ds)
G:
	goto k
cj:
	dm = q
	goto ck
cl:
	dr = 0
	goto cm
b2:
	dw = S
	goto b3
Z:
	T = c + 72
	dJ = c + 8
	dK = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 16, 4)))
	dL = *I(p.Add(a, u(T)))
	if dL < 1 {
		goto cn
	}
	be = dK
	dM = dL + 9
	bt = 0
co:
	if bt < -9223372036 {
		goto H
	}
	d4 = bt * 1000000000
	d5 = j(*I(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 4))))
	if d4 < d5|j(-9223372036854775807-1) {
		goto H
	}
	ao = d4 - d5
	bf = be + 4
	dN = dM + -9
	if 9 < dN {
		be = bf
		dM = dN
		bt = ao
		goto co
	}
	bg = i(*B(p.Add(a, v(u(T))+12)))
	if bg != 0 {
		bh = bf
		bi = bg
		ap = ao
		goto I
	}
	if ao == j(-9223372036854775807-1) {
		d7 = 9223372036854775807
		goto J
	}
	bh = bf
	bi = bg
	ap = ao
I:
	if bi&1 != 0 {
		goto cp
	}
	d8 = 0 - ap
cq:
	*J(p.Add(a, base.MemoryEA(m, v(u(dJ)), 0, 8))) = d8
	dO = 0
	dP = *I(p.Add(a, v(u(T))+4))
	if dP < 1 {
		bk = dO
		goto x
	}
	bj = bh
	dQ = dP + 9
cr:
	fa = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 4)))
	if fa == 0 {
		goto cs
	}
	dS = 1
ct:
	dT = dS
	goto af
m:
	dI = bd
	goto ae
l:
	*J(p.Add(a, base.MemoryEA(m, v(u(dx)), 0, 8))) = bs
	bd = 2
	goto m
aa:
	bb = dy
	dA = dz + 9
	an = 0
cu:
	d2 = -1
	if 18446744073 < v(an) {
		bs = d2
		goto l
	}
	fl = j(*I(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 4))))
	br = an*1000000000 + fl
	if v(br) < v(an) {
		bs = d2
		goto l
	}
	dB = bb + 4
	dC = dA + -9
	if 9 < dC {
		bb = dB
		dA = dC
		an = br
		goto cu
	}
	dD = dB
	d3 = br
	goto ab
ad:
	dH = dG + -9
	if 9 < dH {
		bc = bc + 4
		dG = dH
		goto ac
	}
	bd = dE
	goto m
x:
	dS = bk
	goto ct
cn:
	e9 = i(*B(p.Add(a, v(u(T))+12)))
	bh = dK
	bi = e9
	ap = 0
	goto I
J:
	*J(p.Add(a, base.MemoryEA(m, v(u(dJ)), 0, 8))) = d7
	bk = 2
	goto x
H:
	e8 = i(*B(p.Add(a, v(u(T))+12)))
	if e8 != 0 {
		goto cv
	}
	d6 = 9223372036854775807
cw:
	d7 = d6
	goto J
cv:
	d6 = j(-9223372036854775807 - 1)
	goto cw
cp:
	d8 = ap
	goto cq
cx:
	bk = dO
	goto x
cs:
	dR = dQ + -9
	if 9 < dR {
		bj = bj + 4
		dQ = dR
		goto cr
	}
	goto cx
bv:
	K = base.I64_trunc_sat_f64_s(base.F64_nearest(bm))
	goto b
bw:
	dU = 984066
	goto bx
}
func Fn17397(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, l, n, o, q, r, s, t, w, x, y, z, A, C, D, E i
	var F, G, H, f, g, J, K, L, N, O, P, Q, R, S, c, T i
	var V, W, X, Y, Z, aa, ab, d, ac, ad, ae, af, ag, ah, ai, h i
	var aj, ak, al, am, k, an, ao, ap, aq, ar, as, at, au, av, aw, ax i
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ i
	var e, aK j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = l, o, r, t, x, z, C, E, G, K, N, P, R, T, W, Y
	_, _, _, _, _, _, _, _, _, _, _, _, _ = aj, al, ao, aq, as, au, aw, ay, aA, aC, aE, aG, aI
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 1))))
	e = base.I64_extend_i32_u(b) & 255
	switch l0 {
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
	case 7:
		goto j
	case 8:
		goto k
	case 9:
		goto l
	case 10:
		goto m
	case 11:
		goto n
	case 12:
		goto o
	case 13:
		goto p
	case 14:
		goto q
	case 15:
		goto r
	case 16:
		goto s
	case 17:
		goto t
	default:
	}
b:
	return
t:
	aI = Fn28764(m, l2, 270349, 18)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
s:
	aG = Fn28764(m, l2, 286480, 12)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	return
r:
	aE = Fn28764(m, l2, 348491, 15)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	return
q:
	aC = Fn28764(m, l2, 76259, 10)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	return
p:
	aA = Fn28764(m, l2, 286501, 7)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	return
o:
	ay = Fn28764(m, l2, 348515, 10)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	return
n:
	aw = Fn28764(m, l2, 76623, 5)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	return
m:
	au = Fn28764(m, l2, 412659, 6)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	return
l:
	as = Fn28764(m, l2, 99090, 5)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	return
k:
	aq = Fn28764(m, l2, 262054, 4)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	return
i:
	c = *I(p.Add(a, v(u(l1))+44))
	if c != 15060140 {
		goto u
	}
	T = Fn28764(m, l2, 22998, 6)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aK = j(*U(p.Add(a, v(u(l1))+80)))
	W = Fn28768(m, l2, aK)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	return
j:
	G = Fn28764(m, l2, 1475951, 8)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(l1))+80))
	g = 0
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 107, 1))))
	K = Fn28765(m, l2, base.I64_extend_i32_u(f-base.B2i32(b&255 != g)-base.B2i32(f != g)&(J^1)))
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn28764(m, l2, 1553880, 2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn28765(m, l2, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn9813(m, l2, 41)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	return
g:
	C = Fn28764(m, l2, 396564, 8)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if b&255 == 0 {
		goto b
	}
	E = Fn28768(m, l2, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return
f:
	x = Fn28764(m, l2, 397532, 4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if b&255 == 0 {
		goto b
	}
	z = Fn28768(m, l2, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return
h:
	t = Fn28764(m, l2, 238402, 4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return
e:
	r = Fn28764(m, l2, 378184, 4)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return
d:
	o = Fn28764(m, l2, 475132, 8)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return
c:
	l = Fn28764(m, l2, 475229, 6)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return
	}
a:
	return
u:
	Y = Fn28764(m, l2, 238371, 4)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, v(u(l1))+80))
	ab = i(*B(p.Add(a, v(u(l1))+98)))
	if ab == 5 {
		goto v
	}
	d = aa
w:
	ac = *I(p.Add(a, u(l1)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 84, 4)))
	ae = m.T0[ad].(func(*base.Module, i) i)(m, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		h = d
		goto x
	}
	ag = *I(p.Add(a, v(u(l1))+44))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 88, 4)))
	ai = base.I32_div_u_s(d, ah)
	h = ai
x:
	aj = Fn28768(m, l2, base.I64_extend_i32_u(h))
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if c == 15996320 {
		goto b
	}
	al = Fn28764(m, l2, 1512217, 15)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	an = Fn9478(m, k)
	a = m.M
	ao = Fn28764(m, l2, k, an)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	return
v:
	d = 22
	goto w
}
func Fn19341(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, r, X, g, Y, Z, aa, s, t, w, ab, ac, ad, ae, af, d i
	var x, y, h, z, ag, ah, ai, aj, ak, al, am, an, ao, e, A, C i
	var D, k, E, F, l, ap, aq, ar, as, at, au, av, aw, ax, ay, az i
	var aA, aB, aC, G, aD, aE, aF, f i
	var aG, H, J, K, n, L, N, b, O, P, Q, o, R, T, V, c j
	var W j
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if q == 0 {
		goto j
	}
	r = q
o:
	Fn18651(m, l0+392, r)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1488, 4)))
	if g == 0 {
		s = 1
		goto p
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 132, 4)))
	aG = m.T0[Z].(func(*base.Module, i) j)(m, g)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	s = base.B2i32(aG != 0)
p:
	t = 1
	w = *I(p.Add(a, v(u(l0))+4))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8964, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 72, 4)))
	if ac == 3 {
		f = t
		goto f
	}
	ad = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, w, i(6288), 4)))))
	if ad == 0 {
		goto q
	}
	ae = *I(p.Add(a, v(u(l0))+4))
	Fn24151(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	return 1
f:
	return f
k:
	f = 0
	goto f
j:
	ap = Fn19340(m, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		f = 1
		goto f
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1416, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1424, 4)))
	if base.B2i32(ar != 0)&base.B2i32(as == -1) != 0 {
		goto g
	}
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1492, 1))))
	if at&1 != 0 {
		goto g
	}
	au = *I(p.Add(a, v(u(l0))+1484))
	switch au + -1 {
	case 0:
		goto r
	case 1:
		goto l
	default:
	}
g:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2624, 4)))
	switch ax {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	default:
	}
b:
	return -1
h:
	*I(p.Add(a, v(u(l0))+32)) = l
	goto k
v:
	if c == 0 {
		l = C
		goto h
	}
	W = 1
	l = e + base.I32_wrap_i64(j(v(c)>>(uint(W)%64))^(0-c&W))
	goto h
a:
	return 0
q:
	if s != 0 {
		goto w
	}
	d = *I(p.Add(a, v(u(l0))+32))
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	H = base.I64_extend_i32_u(x)
	if x < 0 {
		goto x
	}
	b = H & 255
m:
	if b != 0 {
		goto y
	}
z:
	*I(p.Add(a, v(u(l0))+32)) = 0
	goto j
i:
	goto v
y:
	V = 1
	F = d + base.I32_wrap_i64(j(v(b)>>(uint(V)%64))^(0-b&V))
	*I(p.Add(a, v(u(l0))+32)) = F
	r = F
	goto o
w:
	ag = Fn19340(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		f = t
		goto f
	}
	ai = *I(p.Add(a, v(u(l0))+1484))
	switch ai {
	case 0, 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	default:
	}
n:
	e = *I(p.Add(a, v(u(l0))+32))
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	O = base.I64_extend_i32_u(A)
	C = 0
	if A < C {
		goto D
	}
	c = O & 255
	goto i
x:
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	J = base.I64_extend_i32_u(y)&255<<7 | H&127
	if -1 < y {
		b = J
		goto m
	}
	h = d + 2
	K = J
	n = 14
E:
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	L = (base.I64_extend_i32_u(z)&255+-1)<<(uint(n)%64) + K
	if 0 <= z {
		b = L
		goto m
	}
	N = n + 7
	if N == 70 {
		goto z
	}
	h = h + 1
	K = L
	n = N
	goto E
A:
	*I(p.Add(a, v(u(l0))+8)) = 5
	goto n
B:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2624, 4)))
	switch am {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	default:
	}
c:
	return -1
C:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2624, 4)))
	switch aj {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	default:
	}
d:
	goto n
J:
	al = i(*B(p.Add(a, v(u(l0))+1493)))
	if al != 1 {
		goto L
	}
	*I(p.Add(a, v(u(l0))+8)) = 2
	goto d
K:
	ak = *I(p.Add(a, v(u(l0))+1484))
	if ak != 0 {
		goto M
	}
	*I(p.Add(a, v(u(l0))+8)) = 0
	goto d
I:
	*I(p.Add(a, v(u(l0))+8)) = 0
	goto d
M:
	*I(p.Add(a, v(u(l0))+8)) = 2
	goto d
L:
	*I(p.Add(a, v(u(l0))+8)) = 1
	goto d
G:
	ao = i(*B(p.Add(a, v(u(l0))+1493)))
	if ao != 1 {
		goto N
	}
	*I(p.Add(a, v(u(l0))+8)) = 2
	goto c
H:
	an = *I(p.Add(a, v(u(l0))+1484))
	if an != 0 {
		goto O
	}
	*I(p.Add(a, v(u(l0))+8)) = 0
	goto c
F:
	*I(p.Add(a, v(u(l0))+8)) = 0
	goto c
O:
	*I(p.Add(a, v(u(l0))+8)) = 2
	goto c
N:
	*I(p.Add(a, v(u(l0))+8)) = 1
	goto c
D:
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	P = base.I64_extend_i32_u(D)&255<<7 | O&127
	if -1 < D {
		c = P
		goto i
	}
	k = e + 2
	Q = P
	o = 14
P:
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	R = (base.I64_extend_i32_u(E)&255+-1)<<(uint(o)%64) + Q
	if 0 <= E {
		c = R
		goto i
	}
	T = o + 7
	if T != 70 {
		k = k + 1
		Q = R
		o = T
		goto P
	}
	l = 0
	goto h
l:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2624, 4)))
	switch aA {
	case 0:
		goto Q
	case 1:
		goto R
	case 2:
		goto S
	default:
	}
e:
	G = *I(p.Add(a, v(u(l0))+24))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 16, 4)))
	m.T0[aE].(func(*base.Module, i, i))(m, G, 1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto k
r:
	av = *I(p.Add(a, v(u(l0))+8))
	if av != 4 {
		goto g
	}
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2628, 1))))
	if aw&1 == 0 {
		goto l
	}
	goto g
t:
	az = i(*B(p.Add(a, v(u(l0))+1493)))
	if az != 1 {
		goto T
	}
	*I(p.Add(a, v(u(l0))+8)) = 2
	goto b
u:
	ay = *I(p.Add(a, v(u(l0))+1484))
	if ay != 0 {
		goto U
	}
	*I(p.Add(a, v(u(l0))+8)) = 0
	goto b
s:
	*I(p.Add(a, v(u(l0))+8)) = 0
	goto b
U:
	*I(p.Add(a, v(u(l0))+8)) = 2
	goto b
T:
	*I(p.Add(a, v(u(l0))+8)) = 1
	goto b
R:
	aC = i(*B(p.Add(a, v(u(l0))+1493)))
	if aC != 1 {
		goto V
	}
	*I(p.Add(a, v(u(l0))+8)) = 2
	goto e
S:
	aB = *I(p.Add(a, v(u(l0))+1484))
	if aB != 0 {
		goto W
	}
	*I(p.Add(a, v(u(l0))+8)) = 0
	goto e
Q:
	*I(p.Add(a, v(u(l0))+8)) = 0
	goto e
W:
	*I(p.Add(a, v(u(l0))+8)) = 2
	goto e
V:
	*I(p.Add(a, v(u(l0))+8)) = 1
	goto e
}
func Fn19645(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, d, ac, ad, ae, F, G, af, ag, k, ah, ai, aj, l, H, y i
	var K, L, ak, N, al, z, O, am, an, c, P, ao, Q, R, ap, n i
	var aq, ar, as, g, A, o, C, D, at, E, au, S, av, aw, T, ax i
	var ay, az, aA, aB, q, aC, aD, aE, f, r, h, s, t, aF, w, aG i
	var V, aH, aI, W, aJ, aK, X, aL, aM, aN, aO, e i
	var x, aP, Y, Z, aa j
	ab = m.G0
	d = ab - 32
	m.G0 = d
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	ae = *I(p.Add(a, v(u(l3))+24))
	F = ad - ae
	if 4294967292 < u(F+-5) {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = ac
	G = 0
	Fn52178(m, 1582, G, d)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	e = G
a:
	m.G0 = d + 32
	return e
d:
	switch F + -2 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	default:
		e = 0
		goto a
	}
b:
	return 0
g:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	q = Fn9693(m, 184, aB, 9685386)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	if q == 0 {
		e = q
		goto a
	}
	aa = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = aa
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = aa
	aD = *I(p.Add(a, v(u(l3))+20))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	f = 2
	r = aD + aE<<(uint(f)%32)
	h = *I(p.Add(a, v(u(l3))+24))
	s = 6
	t = 67108860
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(u(h)>>(uint(s)%32))&t)), 0, 4)))
	w = 255
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF+h&w<<(uint(f)%32))), 0, 4)))
	V = h + 1
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(u(V)>>(uint(s)%32))&t)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH+V&w<<(uint(f)%32))), 0, 4)))
	W = h + f
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(u(W)>>(uint(s)%32))&t)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ+W&w<<(uint(f)%32))), 0, 4)))
	X = h + 3
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(u(X)>>(uint(s)%32))&t)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL+X&w<<(uint(f)%32))), 0, 4)))
	aN = Fn19647(m, q, d+16, aG, aI, aK, aM)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4))) = 9876824
	e = q
	goto a
f:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	n = Fn9693(m, 184, ap, 9685386)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	if n == 0 {
		e = n
		goto a
	}
	Z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = Z
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = Z
	ar = *I(p.Add(a, v(u(l3))+20))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	g = 2
	A = ar + as<<(uint(g)%32)
	o = *I(p.Add(a, v(u(l3))+24))
	C = 6
	D = 67108860
	at = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(o)>>(uint(C)%32))&D)), 0, 4)))
	E = 255
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at+o&E<<(uint(g)%32))), 0, 4)))
	S = o + 1
	av = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(S)>>(uint(C)%32))&D)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av+S&E<<(uint(g)%32))), 0, 4)))
	T = o + g
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(T)>>(uint(C)%32))&D)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax+T&E<<(uint(g)%32))), 0, 4)))
	az = Fn19646(m, n, d+16, au, aw, ay)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4))) = 9876824
	e = n
	goto a
e:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	k = Fn9693(m, 184, ag, 9685386)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if k == 0 {
		e = k
		goto a
	}
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = x
	ai = *I(p.Add(a, v(u(l3))+20))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	l = 2
	H = ai + aj<<(uint(l)%32)
	y = *I(p.Add(a, v(u(l3))+24))
	K = 6
	L = 67108860
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(H+i(u(y)>>(uint(K)%32))&L)), 0, 4)))
	N = 255
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak+y&N<<(uint(l)%32))), 0, 4)))
	z = 1
	O = y + z
	am = *I(p.Add(a, base.MemoryEA(m, v(u(H+i(u(O)>>(uint(K)%32))&L)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am+O&N<<(uint(l)%32))), 0, 4)))
	c = Fn12992(m, k, d+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = x
	*I(p.Add(a, v(u(c))+136)) = z
	*B(p.Add(a, v(u(c))+132)) = b(z)
	*I(p.Add(a, v(u(c))+128)) = l
	P = 0
	*I(p.Add(a, v(u(c))+112)) = P
	*I(p.Add(a, v(u(c))+124)) = an
	*I(p.Add(a, v(u(c))+120)) = al
	ao = 8
	*B(p.Add(a, v(u(c))+98)) = b(ao)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(P)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = x
	aP = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	Y = aP * 21
	if base.I32_wrap_i64(j(v(Y)>>32)) != 0 {
		goto h
	}
	Q = base.I32_wrap_i64(Y)
i:
	*I(p.Add(a, v(u(c))+80)) = Q
	R = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))) = b(R)
	*I(p.Add(a, v(u(c))+172)) = R
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = 0
	*I(p.Add(a, u(c))) = 9876824
	e = k
	goto a
h:
	Q = -1
	goto i
}
func Fn19799(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, d, aj, C, D, E, F, ak, al, c, am, G, an, ao, K, L i
	var ap, aq, ar, N, o, as, at, q, au, O, r, P, Q, av, aw, s i
	var R, t, S, T, ax, U, ay, l, V, az, aA, aB, W, w, aC, aD i
	var aE, X, Y, Z, aF, aG, k, x, n, y, z, aH, A, aI, aa, aJ i
	var aK, ab, aL, aM, ac, aN, e i
	var f, aO, aP, ad, ae, g, aQ, aR, af, ag, ah j
	ai = m.G0
	d = ai - 32
	m.G0 = d
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	D = *I(p.Add(a, v(u(l3))+24))
	if C == D {
		goto c
	}
	E = C - D
	if u(E) < 4 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = aj
	F = 0
	Fn52178(m, 1582, F, d)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	e = F
a:
	m.G0 = d + 32
	return e
d:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 168, al, 9685386)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	switch E + -1 {
	default:
	case 1:
		goto e
	case 2:
		goto f
	}
	if c == 0 {
		e = c
		goto a
	}
	G = d + 24
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	an = *I(p.Add(a, v(u(l3))+20))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	K = 2
	L = *I(p.Add(a, v(u(l3))+24))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(an+ao<<(uint(K)%32)+i(u(L)>>6)&67108860)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap+L&255<<(uint(K)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aO
	ar = 12
	aP = *J(p.Add(a, u(G)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+ar)), 0, 8))) = aP
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	N = 15060140
	*I(p.Add(a, v(u(c))+44)) = N
	o = 0
	*B(p.Add(a, v(u(c))+40)) = b(o)
	*I(p.Add(a, v(u(c))+36)) = o
	*I(p.Add(a, v(u(c))+32)) = N
	*I(p.Add(a, v(u(c))+28)) = o
	*J(p.Add(a, v(u(c))+20)) = f
	*I(p.Add(a, u(c))) = 9948048
	as = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(as)
	at = 256
	*H(p.Add(a, v(u(c))+96)) = h(at)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = f
	q = 1
	*B(p.Add(a, v(u(c))+76)) = b(q)
	*J(p.Add(a, v(u(c))+68)) = f
	*B(p.Add(a, v(u(c))+64)) = b(q)
	*J(p.Add(a, v(u(c))+56)) = f
	au = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if au&4096 != 0 {
		goto g
	}
	O = 3
h:
	*I(p.Add(a, v(u(c))+52)) = O
	ad = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = ad
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = ad
	ae = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = ae
	r = 1
	*I(p.Add(a, v(u(c))+136)) = r
	*B(p.Add(a, v(u(c))+132)) = b(r)
	*I(p.Add(a, v(u(c))+128)) = r
	P = 0
	*I(p.Add(a, v(u(c))+112)) = P
	*I(p.Add(a, v(u(c))+120)) = aq
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = P
	*I(p.Add(a, u(c))) = 10846220
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = ae
	e = c
	goto a
b:
	return 0
f:
	if c == 0 {
		e = c
		goto a
	}
	ah = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = ah
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = ah
	aF = *I(p.Add(a, v(u(l3))+20))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	k = 2
	x = aF + aG<<(uint(k)%32)
	n = *I(p.Add(a, v(u(l3))+24))
	y = 6
	z = 67108860
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(u(n)>>(uint(y)%32))&z)), 0, 4)))
	A = 255
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH+n&A<<(uint(k)%32))), 0, 4)))
	aa = n + 1
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(u(aa)>>(uint(y)%32))&z)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ+aa&A<<(uint(k)%32))), 0, 4)))
	ab = n + k
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(u(ab)>>(uint(y)%32))&z)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL+ab&A<<(uint(k)%32))), 0, 4)))
	ac = Fn19406(m, c, d+16, aI, aK, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 160, 4))) = 0
	*I(p.Add(a, u(ac))) = 10846220
	e = c
	goto a
e:
	if c == 0 {
		e = c
		goto a
	}
	Q = d + 24
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = g
	av = *I(p.Add(a, v(u(l3))+20))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	s = 2
	R = av + aw<<(uint(s)%32)
	t = *I(p.Add(a, v(u(l3))+24))
	S = 6
	T = 67108860
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(R+i(u(t)>>(uint(S)%32))&T)), 0, 4)))
	U = 255
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax+t&U<<(uint(s)%32))), 0, 4)))
	l = 1
	V = t + l
	az = *I(p.Add(a, base.MemoryEA(m, v(u(R+i(u(V)>>(uint(S)%32))&T)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az+V&U<<(uint(s)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	aQ = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aQ
	aB = 12
	aR = *J(p.Add(a, u(Q)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aB)), 0, 8))) = aR
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	W = 15060140
	*I(p.Add(a, v(u(c))+44)) = W
	w = 0
	*B(p.Add(a, v(u(c))+40)) = b(w)
	*I(p.Add(a, v(u(c))+36)) = w
	*I(p.Add(a, v(u(c))+32)) = W
	*I(p.Add(a, v(u(c))+28)) = w
	*J(p.Add(a, v(u(c))+20)) = g
	*I(p.Add(a, u(c))) = 9948048
	aC = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(aC)
	aD = 256
	*H(p.Add(a, v(u(c))+96)) = h(aD)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = g
	*B(p.Add(a, v(u(c))+76)) = b(l)
	*J(p.Add(a, v(u(c))+68)) = g
	*B(p.Add(a, v(u(c))+64)) = b(l)
	*J(p.Add(a, v(u(c))+56)) = g
	aE = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if aE&4096 != 0 {
		goto i
	}
	X = 3
j:
	*I(p.Add(a, v(u(c))+52)) = X
	af = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = af
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = af
	ag = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = ag
	Y = 1
	*I(p.Add(a, v(u(c))+136)) = Y
	*B(p.Add(a, v(u(c))+132)) = b(Y)
	*I(p.Add(a, v(u(c))+128)) = 2
	Z = 0
	*I(p.Add(a, v(u(c))+112)) = Z
	*I(p.Add(a, v(u(c))+124)) = aA
	*I(p.Add(a, v(u(c))+120)) = ay
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = Z
	*I(p.Add(a, u(c))) = 10846220
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = ag
	e = c
	goto a
g:
	O = q
	goto h
i:
	X = l
	goto j
}
func Fn19801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, d, ah, D, E, F, G, ai, aj, c, ak, K, al, am, L, N i
	var an, ao, ap, O, q, aq, ar, r, as, P, l, Q, at, au, s, R i
	var t, S, T, av, U, aw, n, V, ax, ay, az, W, w, aA, aB, aC i
	var X, x, aD, aE, k, y, o, z, A, aF, C, aG, Y, aH, aI, Z i
	var aJ, aK, aa, aL, e i
	var f, aM, aN, ab, ac, g, aO, aP, ad, ae, af j
	ag = m.G0
	d = ag - 32
	m.G0 = d
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	E = *I(p.Add(a, v(u(l3))+24))
	if D == E {
		goto c
	}
	F = D - E
	if u(F) < 4 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = ah
	G = 0
	Fn52178(m, 1582, G, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	e = G
a:
	m.G0 = d + 32
	return e
d:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 168, aj, 9685386)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	switch F + -1 {
	default:
	case 1:
		goto e
	case 2:
		goto f
	}
	if c == 0 {
		e = c
		goto a
	}
	K = d + 24
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	al = *I(p.Add(a, v(u(l3))+20))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	L = 2
	N = *I(p.Add(a, v(u(l3))+24))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(al+am<<(uint(L)%32)+i(u(N)>>6)&67108860)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an+N&255<<(uint(L)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aM
	ap = 12
	aN = *J(p.Add(a, u(K)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+ap)), 0, 8))) = aN
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	O = 15060140
	*I(p.Add(a, v(u(c))+44)) = O
	q = 0
	*B(p.Add(a, v(u(c))+40)) = b(q)
	*I(p.Add(a, v(u(c))+36)) = q
	*I(p.Add(a, v(u(c))+32)) = O
	*I(p.Add(a, v(u(c))+28)) = q
	*J(p.Add(a, v(u(c))+20)) = f
	*I(p.Add(a, u(c))) = 9948048
	aq = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(aq)
	ar = 256
	*H(p.Add(a, v(u(c))+96)) = h(ar)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = f
	r = 1
	*B(p.Add(a, v(u(c))+76)) = b(r)
	*J(p.Add(a, v(u(c))+68)) = f
	*B(p.Add(a, v(u(c))+64)) = b(r)
	*J(p.Add(a, v(u(c))+56)) = f
	as = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if as&4096 != 0 {
		goto g
	}
	P = 3
h:
	*I(p.Add(a, v(u(c))+52)) = P
	ab = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = ab
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = ab
	ac = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = ac
	l = 1
	*I(p.Add(a, v(u(c))+136)) = l
	*B(p.Add(a, v(u(c))+132)) = b(l)
	*I(p.Add(a, v(u(c))+128)) = l
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+120)) = ao
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = l
	*I(p.Add(a, u(c))) = 10846220
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = ac
	e = c
	goto a
b:
	return 0
f:
	if c == 0 {
		e = c
		goto a
	}
	af = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = af
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = af
	aD = *I(p.Add(a, v(u(l3))+20))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	k = 2
	y = aD + aE<<(uint(k)%32)
	o = *I(p.Add(a, v(u(l3))+24))
	z = 6
	A = 67108860
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(y+i(u(o)>>(uint(z)%32))&A)), 0, 4)))
	C = 255
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF+o&C<<(uint(k)%32))), 0, 4)))
	Y = o + 1
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(y+i(u(Y)>>(uint(z)%32))&A)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH+Y&C<<(uint(k)%32))), 0, 4)))
	Z = o + k
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(y+i(u(Z)>>(uint(z)%32))&A)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ+Z&C<<(uint(k)%32))), 0, 4)))
	aa = Fn19406(m, c, d+16, aG, aI, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 160, 4))) = 1
	*I(p.Add(a, u(aa))) = 10846220
	e = c
	goto a
e:
	if c == 0 {
		e = c
		goto a
	}
	Q = d + 24
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = g
	at = *I(p.Add(a, v(u(l3))+20))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	s = 2
	R = at + au<<(uint(s)%32)
	t = *I(p.Add(a, v(u(l3))+24))
	S = 6
	T = 67108860
	av = *I(p.Add(a, base.MemoryEA(m, v(u(R+i(u(t)>>(uint(S)%32))&T)), 0, 4)))
	U = 255
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av+t&U<<(uint(s)%32))), 0, 4)))
	n = 1
	V = t + n
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(R+i(u(V)>>(uint(S)%32))&T)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax+V&U<<(uint(s)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aO
	az = 12
	aP = *J(p.Add(a, u(Q)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+az)), 0, 8))) = aP
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	W = 15060140
	*I(p.Add(a, v(u(c))+44)) = W
	w = 0
	*B(p.Add(a, v(u(c))+40)) = b(w)
	*I(p.Add(a, v(u(c))+36)) = w
	*I(p.Add(a, v(u(c))+32)) = W
	*I(p.Add(a, v(u(c))+28)) = w
	*J(p.Add(a, v(u(c))+20)) = g
	*I(p.Add(a, u(c))) = 9948048
	aA = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(aA)
	aB = 256
	*H(p.Add(a, v(u(c))+96)) = h(aB)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = g
	*B(p.Add(a, v(u(c))+76)) = b(n)
	*J(p.Add(a, v(u(c))+68)) = g
	*B(p.Add(a, v(u(c))+64)) = b(n)
	*J(p.Add(a, v(u(c))+56)) = g
	aC = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if aC&4096 != 0 {
		goto i
	}
	X = 3
j:
	*I(p.Add(a, v(u(c))+52)) = X
	ad = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = ad
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = ad
	ae = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = ae
	x = 1
	*I(p.Add(a, v(u(c))+136)) = x
	*B(p.Add(a, v(u(c))+132)) = b(x)
	*I(p.Add(a, v(u(c))+128)) = 2
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+124)) = ay
	*I(p.Add(a, v(u(c))+120)) = aw
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = x
	*I(p.Add(a, u(c))) = 10846220
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = ae
	e = c
	goto a
g:
	P = r
	goto h
i:
	X = n
	goto j
}
func Fn19805(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, d, ai, C, D, E, F, aj, ak, c, al, G, am, an, K, L i
	var ao, ap, aq, N, o, ar, as, q, at, O, r, P, au, av, s, Q i
	var t, R, S, aw, T, ax, l, U, ay, az, aA, V, w, aB, aC, aD i
	var W, X, Y, aE, aF, k, x, n, y, z, aG, A, aH, Z, aI, aJ i
	var aa, aK, aL, ab, aM, e i
	var f, aN, aO, ac, ad, g, aP, aQ, ae, af, ag j
	ah = m.G0
	d = ah - 32
	m.G0 = d
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	D = *I(p.Add(a, v(u(l3))+24))
	if C == D {
		goto c
	}
	E = C - D
	if u(E) < 4 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = ai
	F = 0
	Fn52178(m, 1582, F, d)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	e = F
a:
	m.G0 = d + 32
	return e
d:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 168, ak, 9685386)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	switch E + -1 {
	default:
	case 1:
		goto e
	case 2:
		goto f
	}
	if c == 0 {
		e = c
		goto a
	}
	G = d + 24
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	am = *I(p.Add(a, v(u(l3))+20))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	K = 2
	L = *I(p.Add(a, v(u(l3))+24))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(am+an<<(uint(K)%32)+i(u(L)>>6)&67108860)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao+L&255<<(uint(K)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aN
	aq = 12
	aO = *J(p.Add(a, u(G)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aq)), 0, 8))) = aO
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	N = 15060140
	*I(p.Add(a, v(u(c))+44)) = N
	o = 0
	*B(p.Add(a, v(u(c))+40)) = b(o)
	*I(p.Add(a, v(u(c))+36)) = o
	*I(p.Add(a, v(u(c))+32)) = N
	*I(p.Add(a, v(u(c))+28)) = o
	*J(p.Add(a, v(u(c))+20)) = f
	*I(p.Add(a, u(c))) = 9948048
	ar = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(ar)
	as = 256
	*H(p.Add(a, v(u(c))+96)) = h(as)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = f
	q = 1
	*B(p.Add(a, v(u(c))+76)) = b(q)
	*J(p.Add(a, v(u(c))+68)) = f
	*B(p.Add(a, v(u(c))+64)) = b(q)
	*J(p.Add(a, v(u(c))+56)) = f
	at = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if at&4096 != 0 {
		goto g
	}
	O = 3
h:
	*I(p.Add(a, v(u(c))+52)) = O
	ac = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = ac
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = ac
	ad = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = ad
	r = 1
	*I(p.Add(a, v(u(c))+136)) = r
	*B(p.Add(a, v(u(c))+132)) = b(r)
	*I(p.Add(a, v(u(c))+128)) = r
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+120)) = ap
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = 2
	*I(p.Add(a, u(c))) = 10846220
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = ad
	e = c
	goto a
b:
	return 0
f:
	if c == 0 {
		e = c
		goto a
	}
	ag = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = ag
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = ag
	aE = *I(p.Add(a, v(u(l3))+20))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	k = 2
	x = aE + aF<<(uint(k)%32)
	n = *I(p.Add(a, v(u(l3))+24))
	y = 6
	z = 67108860
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(u(n)>>(uint(y)%32))&z)), 0, 4)))
	A = 255
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG+n&A<<(uint(k)%32))), 0, 4)))
	Z = n + 1
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(u(Z)>>(uint(y)%32))&z)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI+Z&A<<(uint(k)%32))), 0, 4)))
	aa = n + k
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(u(aa)>>(uint(y)%32))&z)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK+aa&A<<(uint(k)%32))), 0, 4)))
	ab = Fn19406(m, c, d+16, aH, aJ, aL)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 160, 4))) = 2
	*I(p.Add(a, u(ab))) = 10846220
	e = c
	goto a
e:
	if c == 0 {
		e = c
		goto a
	}
	P = d + 24
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = g
	au = *I(p.Add(a, v(u(l3))+20))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	s = 2
	Q = au + av<<(uint(s)%32)
	t = *I(p.Add(a, v(u(l3))+24))
	R = 6
	S = 67108860
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(Q+i(u(t)>>(uint(R)%32))&S)), 0, 4)))
	T = 255
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw+t&T<<(uint(s)%32))), 0, 4)))
	l = 1
	U = t + l
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(Q+i(u(U)>>(uint(R)%32))&S)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay+U&T<<(uint(s)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	aP = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aP
	aA = 12
	aQ = *J(p.Add(a, u(P)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aA)), 0, 8))) = aQ
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	V = 15060140
	*I(p.Add(a, v(u(c))+44)) = V
	w = 0
	*B(p.Add(a, v(u(c))+40)) = b(w)
	*I(p.Add(a, v(u(c))+36)) = w
	*I(p.Add(a, v(u(c))+32)) = V
	*I(p.Add(a, v(u(c))+28)) = w
	*J(p.Add(a, v(u(c))+20)) = g
	*I(p.Add(a, u(c))) = 9948048
	aB = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(aB)
	aC = 256
	*H(p.Add(a, v(u(c))+96)) = h(aC)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = g
	*B(p.Add(a, v(u(c))+76)) = b(l)
	*J(p.Add(a, v(u(c))+68)) = g
	*B(p.Add(a, v(u(c))+64)) = b(l)
	*J(p.Add(a, v(u(c))+56)) = g
	aD = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if aD&4096 != 0 {
		goto i
	}
	W = 3
j:
	*I(p.Add(a, v(u(c))+52)) = W
	ae = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = ae
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = ae
	af = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = af
	X = 1
	*I(p.Add(a, v(u(c))+136)) = X
	*B(p.Add(a, v(u(c))+132)) = b(X)
	Y = 2
	*I(p.Add(a, v(u(c))+128)) = Y
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+124)) = az
	*I(p.Add(a, v(u(c))+120)) = ax
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = Y
	*I(p.Add(a, u(c))) = 10846220
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = af
	e = c
	goto a
g:
	O = q
	goto h
i:
	W = l
	goto j
}
func Fn19809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, d, ah, C, D, E, F, ai, aj, c, ak, G, al, am, K, L i
	var an, ao, ap, N, o, aq, ar, q, as, O, r, P, at, au, s, Q i
	var t, R, S, av, T, aw, l, U, ax, ay, az, V, w, aA, aB, aC i
	var W, X, aD, aE, k, x, n, y, z, aF, A, aG, Y, aH, aI, Z i
	var aJ, aK, aa, aL, e i
	var f, aM, aN, ab, ac, g, aO, aP, ad, ae, af j
	ag = m.G0
	d = ag - 32
	m.G0 = d
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	D = *I(p.Add(a, v(u(l3))+24))
	if C == D {
		goto c
	}
	E = C - D
	if u(E) < 4 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = ah
	F = 0
	Fn52178(m, 1582, F, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	e = F
a:
	m.G0 = d + 32
	return e
d:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 168, aj, 9685386)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	switch E + -1 {
	default:
	case 1:
		goto e
	case 2:
		goto f
	}
	if c == 0 {
		e = c
		goto a
	}
	G = d + 24
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	al = *I(p.Add(a, v(u(l3))+20))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	K = 2
	L = *I(p.Add(a, v(u(l3))+24))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(al+am<<(uint(K)%32)+i(u(L)>>6)&67108860)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an+L&255<<(uint(K)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aM
	ap = 12
	aN = *J(p.Add(a, u(G)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+ap)), 0, 8))) = aN
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	N = 15060140
	*I(p.Add(a, v(u(c))+44)) = N
	o = 0
	*B(p.Add(a, v(u(c))+40)) = b(o)
	*I(p.Add(a, v(u(c))+36)) = o
	*I(p.Add(a, v(u(c))+32)) = N
	*I(p.Add(a, v(u(c))+28)) = o
	*J(p.Add(a, v(u(c))+20)) = f
	*I(p.Add(a, u(c))) = 9948048
	aq = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(aq)
	ar = 256
	*H(p.Add(a, v(u(c))+96)) = h(ar)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = f
	q = 1
	*B(p.Add(a, v(u(c))+76)) = b(q)
	*J(p.Add(a, v(u(c))+68)) = f
	*B(p.Add(a, v(u(c))+64)) = b(q)
	*J(p.Add(a, v(u(c))+56)) = f
	as = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if as&4096 != 0 {
		goto g
	}
	O = 3
h:
	*I(p.Add(a, v(u(c))+52)) = O
	ab = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = ab
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = ab
	ac = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = ac
	r = 1
	*I(p.Add(a, v(u(c))+136)) = r
	*B(p.Add(a, v(u(c))+132)) = b(r)
	*I(p.Add(a, v(u(c))+128)) = r
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+120)) = ao
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = 3
	*I(p.Add(a, u(c))) = 10846220
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = ac
	e = c
	goto a
b:
	return 0
f:
	if c == 0 {
		e = c
		goto a
	}
	af = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = af
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = af
	aD = *I(p.Add(a, v(u(l3))+20))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	k = 2
	x = aD + aE<<(uint(k)%32)
	n = *I(p.Add(a, v(u(l3))+24))
	y = 6
	z = 67108860
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(u(n)>>(uint(y)%32))&z)), 0, 4)))
	A = 255
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF+n&A<<(uint(k)%32))), 0, 4)))
	Y = n + 1
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(u(Y)>>(uint(y)%32))&z)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH+Y&A<<(uint(k)%32))), 0, 4)))
	Z = n + k
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(u(Z)>>(uint(y)%32))&z)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ+Z&A<<(uint(k)%32))), 0, 4)))
	aa = Fn19406(m, c, d+16, aG, aI, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 160, 4))) = 3
	*I(p.Add(a, u(aa))) = 10846220
	e = c
	goto a
e:
	if c == 0 {
		e = c
		goto a
	}
	P = d + 24
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = g
	at = *I(p.Add(a, v(u(l3))+20))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	s = 2
	Q = at + au<<(uint(s)%32)
	t = *I(p.Add(a, v(u(l3))+24))
	R = 6
	S = 67108860
	av = *I(p.Add(a, base.MemoryEA(m, v(u(Q+i(u(t)>>(uint(R)%32))&S)), 0, 4)))
	T = 255
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av+t&T<<(uint(s)%32))), 0, 4)))
	l = 1
	U = t + l
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(Q+i(u(U)>>(uint(R)%32))&S)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax+U&T<<(uint(s)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aO
	az = 12
	aP = *J(p.Add(a, u(P)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+az)), 0, 8))) = aP
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	V = 15060140
	*I(p.Add(a, v(u(c))+44)) = V
	w = 0
	*B(p.Add(a, v(u(c))+40)) = b(w)
	*I(p.Add(a, v(u(c))+36)) = w
	*I(p.Add(a, v(u(c))+32)) = V
	*I(p.Add(a, v(u(c))+28)) = w
	*J(p.Add(a, v(u(c))+20)) = g
	*I(p.Add(a, u(c))) = 9948048
	aA = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(aA)
	aB = 256
	*H(p.Add(a, v(u(c))+96)) = h(aB)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = g
	*B(p.Add(a, v(u(c))+76)) = b(l)
	*J(p.Add(a, v(u(c))+68)) = g
	*B(p.Add(a, v(u(c))+64)) = b(l)
	*J(p.Add(a, v(u(c))+56)) = g
	aC = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if aC&4096 != 0 {
		goto i
	}
	W = 3
j:
	*I(p.Add(a, v(u(c))+52)) = W
	ad = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = ad
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = ad
	ae = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = ae
	X = 1
	*I(p.Add(a, v(u(c))+136)) = X
	*B(p.Add(a, v(u(c))+132)) = b(X)
	*I(p.Add(a, v(u(c))+128)) = 2
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+124)) = ay
	*I(p.Add(a, v(u(c))+120)) = aw
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = 3
	*I(p.Add(a, u(c))) = 10846220
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = ae
	e = c
	goto a
g:
	O = q
	goto h
i:
	W = l
	goto j
}
func Fn19819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, d, ah, C, D, E, F, ai, aj, c, ak, G, al, am, K, L i
	var an, ao, ap, N, o, aq, ar, q, as, O, r, P, at, au, s, Q i
	var t, R, S, av, T, aw, l, U, ax, ay, az, V, w, aA, aB, aC i
	var W, X, aD, aE, k, x, n, y, z, aF, A, aG, Y, aH, aI, Z i
	var aJ, aK, aa, aL, e i
	var f, aM, aN, ab, ac, g, aO, aP, ad, ae, af j
	ag = m.G0
	d = ag - 32
	m.G0 = d
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	D = *I(p.Add(a, v(u(l3))+24))
	if C == D {
		goto c
	}
	E = C - D
	if u(E) < 4 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = ah
	F = 0
	Fn52178(m, 1582, F, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	e = F
a:
	m.G0 = d + 32
	return e
d:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 168, aj, 9685386)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	switch E + -1 {
	default:
	case 1:
		goto e
	case 2:
		goto f
	}
	if c == 0 {
		e = c
		goto a
	}
	G = d + 24
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	al = *I(p.Add(a, v(u(l3))+20))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	K = 2
	L = *I(p.Add(a, v(u(l3))+24))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(al+am<<(uint(K)%32)+i(u(L)>>6)&67108860)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an+L&255<<(uint(K)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aM
	ap = 12
	aN = *J(p.Add(a, u(G)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+ap)), 0, 8))) = aN
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	N = 15060140
	*I(p.Add(a, v(u(c))+44)) = N
	o = 0
	*B(p.Add(a, v(u(c))+40)) = b(o)
	*I(p.Add(a, v(u(c))+36)) = o
	*I(p.Add(a, v(u(c))+32)) = N
	*I(p.Add(a, v(u(c))+28)) = o
	*J(p.Add(a, v(u(c))+20)) = f
	*I(p.Add(a, u(c))) = 9948048
	aq = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(aq)
	ar = 256
	*H(p.Add(a, v(u(c))+96)) = h(ar)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = f
	q = 1
	*B(p.Add(a, v(u(c))+76)) = b(q)
	*J(p.Add(a, v(u(c))+68)) = f
	*B(p.Add(a, v(u(c))+64)) = b(q)
	*J(p.Add(a, v(u(c))+56)) = f
	as = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if as&4096 != 0 {
		goto g
	}
	O = 3
h:
	*I(p.Add(a, v(u(c))+52)) = O
	ab = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = ab
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = ab
	ac = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = ac
	r = 1
	*I(p.Add(a, v(u(c))+136)) = r
	*B(p.Add(a, v(u(c))+132)) = b(r)
	*I(p.Add(a, v(u(c))+128)) = r
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+120)) = ao
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = 4
	*I(p.Add(a, u(c))) = 10846220
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = ac
	e = c
	goto a
b:
	return 0
f:
	if c == 0 {
		e = c
		goto a
	}
	af = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = af
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = af
	aD = *I(p.Add(a, v(u(l3))+20))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	k = 2
	x = aD + aE<<(uint(k)%32)
	n = *I(p.Add(a, v(u(l3))+24))
	y = 6
	z = 67108860
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(u(n)>>(uint(y)%32))&z)), 0, 4)))
	A = 255
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF+n&A<<(uint(k)%32))), 0, 4)))
	Y = n + 1
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(u(Y)>>(uint(y)%32))&z)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH+Y&A<<(uint(k)%32))), 0, 4)))
	Z = n + k
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(u(Z)>>(uint(y)%32))&z)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ+Z&A<<(uint(k)%32))), 0, 4)))
	aa = Fn19406(m, c, d+16, aG, aI, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 160, 4))) = 4
	*I(p.Add(a, u(aa))) = 10846220
	e = c
	goto a
e:
	if c == 0 {
		e = c
		goto a
	}
	P = d + 24
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = g
	at = *I(p.Add(a, v(u(l3))+20))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	s = 2
	Q = at + au<<(uint(s)%32)
	t = *I(p.Add(a, v(u(l3))+24))
	R = 6
	S = 67108860
	av = *I(p.Add(a, base.MemoryEA(m, v(u(Q+i(u(t)>>(uint(R)%32))&S)), 0, 4)))
	T = 255
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av+t&T<<(uint(s)%32))), 0, 4)))
	l = 1
	U = t + l
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(Q+i(u(U)>>(uint(R)%32))&S)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax+U&T<<(uint(s)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aO
	az = 12
	aP = *J(p.Add(a, u(P)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+az)), 0, 8))) = aP
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	V = 15060140
	*I(p.Add(a, v(u(c))+44)) = V
	w = 0
	*B(p.Add(a, v(u(c))+40)) = b(w)
	*I(p.Add(a, v(u(c))+36)) = w
	*I(p.Add(a, v(u(c))+32)) = V
	*I(p.Add(a, v(u(c))+28)) = w
	*J(p.Add(a, v(u(c))+20)) = g
	*I(p.Add(a, u(c))) = 9948048
	aA = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(aA)
	aB = 256
	*H(p.Add(a, v(u(c))+96)) = h(aB)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = g
	*B(p.Add(a, v(u(c))+76)) = b(l)
	*J(p.Add(a, v(u(c))+68)) = g
	*B(p.Add(a, v(u(c))+64)) = b(l)
	*J(p.Add(a, v(u(c))+56)) = g
	aC = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if aC&4096 != 0 {
		goto i
	}
	W = 3
j:
	*I(p.Add(a, v(u(c))+52)) = W
	ad = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = ad
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = ad
	ae = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = ae
	X = 1
	*I(p.Add(a, v(u(c))+136)) = X
	*B(p.Add(a, v(u(c))+132)) = b(X)
	*I(p.Add(a, v(u(c))+128)) = 2
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+124)) = ay
	*I(p.Add(a, v(u(c))+120)) = aw
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = 4
	*I(p.Add(a, u(c))) = 10846220
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = ae
	e = c
	goto a
g:
	O = q
	goto h
i:
	W = l
	goto j
}
func Fn19855(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, d, ah, C, D, E, F, ai, aj, c, ak, G, al, am, K, L i
	var an, ao, ap, N, o, aq, ar, q, as, O, r, P, at, au, s, Q i
	var t, R, S, av, T, aw, l, U, ax, ay, az, V, w, aA, aB, aC i
	var W, X, aD, aE, k, x, n, y, z, aF, A, aG, Y, aH, aI, Z i
	var aJ, aK, aa, aL, e i
	var f, aM, aN, ab, ac, g, aO, aP, ad, ae, af j
	ag = m.G0
	d = ag - 32
	m.G0 = d
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	D = *I(p.Add(a, v(u(l3))+24))
	if C == D {
		goto c
	}
	E = C - D
	if u(E) < 4 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = ah
	F = 0
	Fn52178(m, 1582, F, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	e = F
a:
	m.G0 = d + 32
	return e
d:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 168, aj, 9685386)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	switch E + -1 {
	default:
	case 1:
		goto e
	case 2:
		goto f
	}
	if c == 0 {
		e = c
		goto a
	}
	G = d + 24
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	al = *I(p.Add(a, v(u(l3))+20))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	K = 2
	L = *I(p.Add(a, v(u(l3))+24))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(al+am<<(uint(K)%32)+i(u(L)>>6)&67108860)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an+L&255<<(uint(K)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aM
	ap = 12
	aN = *J(p.Add(a, u(G)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+ap)), 0, 8))) = aN
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	N = 15060140
	*I(p.Add(a, v(u(c))+44)) = N
	o = 0
	*B(p.Add(a, v(u(c))+40)) = b(o)
	*I(p.Add(a, v(u(c))+36)) = o
	*I(p.Add(a, v(u(c))+32)) = N
	*I(p.Add(a, v(u(c))+28)) = o
	*J(p.Add(a, v(u(c))+20)) = f
	*I(p.Add(a, u(c))) = 9948048
	aq = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(aq)
	ar = 256
	*H(p.Add(a, v(u(c))+96)) = h(ar)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = f
	q = 1
	*B(p.Add(a, v(u(c))+76)) = b(q)
	*J(p.Add(a, v(u(c))+68)) = f
	*B(p.Add(a, v(u(c))+64)) = b(q)
	*J(p.Add(a, v(u(c))+56)) = f
	as = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if as&4096 != 0 {
		goto g
	}
	O = 3
h:
	*I(p.Add(a, v(u(c))+52)) = O
	ab = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = ab
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = ab
	ac = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = ac
	r = 1
	*I(p.Add(a, v(u(c))+136)) = r
	*B(p.Add(a, v(u(c))+132)) = b(r)
	*I(p.Add(a, v(u(c))+128)) = r
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+120)) = ao
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = 5
	*I(p.Add(a, u(c))) = 10846220
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = ac
	e = c
	goto a
b:
	return 0
f:
	if c == 0 {
		e = c
		goto a
	}
	af = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = af
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = af
	aD = *I(p.Add(a, v(u(l3))+20))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	k = 2
	x = aD + aE<<(uint(k)%32)
	n = *I(p.Add(a, v(u(l3))+24))
	y = 6
	z = 67108860
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(u(n)>>(uint(y)%32))&z)), 0, 4)))
	A = 255
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF+n&A<<(uint(k)%32))), 0, 4)))
	Y = n + 1
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(u(Y)>>(uint(y)%32))&z)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH+Y&A<<(uint(k)%32))), 0, 4)))
	Z = n + k
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(u(Z)>>(uint(y)%32))&z)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ+Z&A<<(uint(k)%32))), 0, 4)))
	aa = Fn19406(m, c, d+16, aG, aI, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 160, 4))) = 5
	*I(p.Add(a, u(aa))) = 10846220
	e = c
	goto a
e:
	if c == 0 {
		e = c
		goto a
	}
	P = d + 24
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = g
	at = *I(p.Add(a, v(u(l3))+20))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	s = 2
	Q = at + au<<(uint(s)%32)
	t = *I(p.Add(a, v(u(l3))+24))
	R = 6
	S = 67108860
	av = *I(p.Add(a, base.MemoryEA(m, v(u(Q+i(u(t)>>(uint(R)%32))&S)), 0, 4)))
	T = 255
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av+t&T<<(uint(s)%32))), 0, 4)))
	l = 1
	U = t + l
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(Q+i(u(U)>>(uint(R)%32))&S)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax+U&T<<(uint(s)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aO
	az = 12
	aP = *J(p.Add(a, u(P)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+az)), 0, 8))) = aP
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	V = 15060140
	*I(p.Add(a, v(u(c))+44)) = V
	w = 0
	*B(p.Add(a, v(u(c))+40)) = b(w)
	*I(p.Add(a, v(u(c))+36)) = w
	*I(p.Add(a, v(u(c))+32)) = V
	*I(p.Add(a, v(u(c))+28)) = w
	*J(p.Add(a, v(u(c))+20)) = g
	*I(p.Add(a, u(c))) = 9948048
	aA = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(aA)
	aB = 256
	*H(p.Add(a, v(u(c))+96)) = h(aB)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = g
	*B(p.Add(a, v(u(c))+76)) = b(l)
	*J(p.Add(a, v(u(c))+68)) = g
	*B(p.Add(a, v(u(c))+64)) = b(l)
	*J(p.Add(a, v(u(c))+56)) = g
	aC = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if aC&4096 != 0 {
		goto i
	}
	W = 3
j:
	*I(p.Add(a, v(u(c))+52)) = W
	ad = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = ad
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = ad
	ae = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = ae
	X = 1
	*I(p.Add(a, v(u(c))+136)) = X
	*B(p.Add(a, v(u(c))+132)) = b(X)
	*I(p.Add(a, v(u(c))+128)) = 2
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+124)) = ay
	*I(p.Add(a, v(u(c))+120)) = aw
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = 5
	*I(p.Add(a, u(c))) = 10846220
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = ae
	e = c
	goto a
g:
	O = q
	goto h
i:
	W = l
	goto j
}
func Fn19872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, d, ah, C, D, E, F, ai, aj, c, ak, G, al, am, K, L i
	var an, ao, ap, N, o, aq, ar, q, as, O, r, P, at, au, s, Q i
	var t, R, S, av, T, aw, l, U, ax, ay, az, V, w, aA, aB, aC i
	var W, X, aD, aE, k, x, n, y, z, aF, A, aG, Y, aH, aI, Z i
	var aJ, aK, aa, aL, e i
	var f, aM, aN, ab, ac, g, aO, aP, ad, ae, af j
	ag = m.G0
	d = ag - 32
	m.G0 = d
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	D = *I(p.Add(a, v(u(l3))+24))
	if C == D {
		goto c
	}
	E = C - D
	if u(E) < 4 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = ah
	F = 0
	Fn52178(m, 1582, F, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	e = F
a:
	m.G0 = d + 32
	return e
d:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 168, aj, 9685386)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	switch E + -1 {
	default:
	case 1:
		goto e
	case 2:
		goto f
	}
	if c == 0 {
		e = c
		goto a
	}
	G = d + 24
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	al = *I(p.Add(a, v(u(l3))+20))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	K = 2
	L = *I(p.Add(a, v(u(l3))+24))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(al+am<<(uint(K)%32)+i(u(L)>>6)&67108860)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an+L&255<<(uint(K)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aM
	ap = 12
	aN = *J(p.Add(a, u(G)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+ap)), 0, 8))) = aN
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	N = 15060140
	*I(p.Add(a, v(u(c))+44)) = N
	o = 0
	*B(p.Add(a, v(u(c))+40)) = b(o)
	*I(p.Add(a, v(u(c))+36)) = o
	*I(p.Add(a, v(u(c))+32)) = N
	*I(p.Add(a, v(u(c))+28)) = o
	*J(p.Add(a, v(u(c))+20)) = f
	*I(p.Add(a, u(c))) = 9948048
	aq = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(aq)
	ar = 256
	*H(p.Add(a, v(u(c))+96)) = h(ar)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = f
	q = 1
	*B(p.Add(a, v(u(c))+76)) = b(q)
	*J(p.Add(a, v(u(c))+68)) = f
	*B(p.Add(a, v(u(c))+64)) = b(q)
	*J(p.Add(a, v(u(c))+56)) = f
	as = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if as&4096 != 0 {
		goto g
	}
	O = 3
h:
	*I(p.Add(a, v(u(c))+52)) = O
	ab = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = ab
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = ab
	ac = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = ac
	r = 1
	*I(p.Add(a, v(u(c))+136)) = r
	*B(p.Add(a, v(u(c))+132)) = b(r)
	*I(p.Add(a, v(u(c))+128)) = r
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+120)) = ao
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = 6
	*I(p.Add(a, u(c))) = 10846220
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = ac
	e = c
	goto a
b:
	return 0
f:
	if c == 0 {
		e = c
		goto a
	}
	af = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = af
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = af
	aD = *I(p.Add(a, v(u(l3))+20))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	k = 2
	x = aD + aE<<(uint(k)%32)
	n = *I(p.Add(a, v(u(l3))+24))
	y = 6
	z = 67108860
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(u(n)>>(uint(y)%32))&z)), 0, 4)))
	A = 255
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF+n&A<<(uint(k)%32))), 0, 4)))
	Y = n + 1
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(u(Y)>>(uint(y)%32))&z)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH+Y&A<<(uint(k)%32))), 0, 4)))
	Z = n + k
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(u(Z)>>(uint(y)%32))&z)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ+Z&A<<(uint(k)%32))), 0, 4)))
	aa = Fn19406(m, c, d+16, aG, aI, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 160, 4))) = 6
	*I(p.Add(a, u(aa))) = 10846220
	e = c
	goto a
e:
	if c == 0 {
		e = c
		goto a
	}
	P = d + 24
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = g
	at = *I(p.Add(a, v(u(l3))+20))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	s = 2
	Q = at + au<<(uint(s)%32)
	t = *I(p.Add(a, v(u(l3))+24))
	R = 6
	S = 67108860
	av = *I(p.Add(a, base.MemoryEA(m, v(u(Q+i(u(t)>>(uint(R)%32))&S)), 0, 4)))
	T = 255
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av+t&T<<(uint(s)%32))), 0, 4)))
	l = 1
	U = t + l
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(Q+i(u(U)>>(uint(R)%32))&S)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax+U&T<<(uint(s)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aO
	az = 12
	aP = *J(p.Add(a, u(P)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+az)), 0, 8))) = aP
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	V = 15060140
	*I(p.Add(a, v(u(c))+44)) = V
	w = 0
	*B(p.Add(a, v(u(c))+40)) = b(w)
	*I(p.Add(a, v(u(c))+36)) = w
	*I(p.Add(a, v(u(c))+32)) = V
	*I(p.Add(a, v(u(c))+28)) = w
	*J(p.Add(a, v(u(c))+20)) = g
	*I(p.Add(a, u(c))) = 9948048
	aA = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(aA)
	aB = 256
	*H(p.Add(a, v(u(c))+96)) = h(aB)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = g
	*B(p.Add(a, v(u(c))+76)) = b(l)
	*J(p.Add(a, v(u(c))+68)) = g
	*B(p.Add(a, v(u(c))+64)) = b(l)
	*J(p.Add(a, v(u(c))+56)) = g
	aC = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if aC&4096 != 0 {
		goto i
	}
	W = 3
j:
	*I(p.Add(a, v(u(c))+52)) = W
	ad = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = ad
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = ad
	ae = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = ae
	X = 1
	*I(p.Add(a, v(u(c))+136)) = X
	*B(p.Add(a, v(u(c))+132)) = b(X)
	*I(p.Add(a, v(u(c))+128)) = 2
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+124)) = ay
	*I(p.Add(a, v(u(c))+120)) = aw
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = 6
	*I(p.Add(a, u(c))) = 10846220
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = ae
	e = c
	goto a
g:
	O = q
	goto h
i:
	W = l
	goto j
}
func Fn19890(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, d, ah, C, D, E, F, ai, aj, c, ak, G, al, am, K, L i
	var an, ao, ap, N, o, aq, ar, q, as, O, r, P, at, au, s, Q i
	var t, R, S, av, T, aw, l, U, ax, ay, az, V, w, aA, aB, aC i
	var W, X, aD, aE, k, x, n, y, z, aF, A, aG, Y, aH, aI, Z i
	var aJ, aK, aa, aL, e i
	var f, aM, aN, ab, ac, g, aO, aP, ad, ae, af j
	ag = m.G0
	d = ag - 32
	m.G0 = d
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	D = *I(p.Add(a, v(u(l3))+24))
	if C == D {
		goto c
	}
	E = C - D
	if u(E) < 4 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = ah
	F = 0
	Fn52178(m, 1582, F, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	e = F
a:
	m.G0 = d + 32
	return e
d:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 168, aj, 9685386)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	switch E + -1 {
	default:
	case 1:
		goto e
	case 2:
		goto f
	}
	if c == 0 {
		e = c
		goto a
	}
	G = d + 24
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	al = *I(p.Add(a, v(u(l3))+20))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	K = 2
	L = *I(p.Add(a, v(u(l3))+24))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(al+am<<(uint(K)%32)+i(u(L)>>6)&67108860)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an+L&255<<(uint(K)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aM
	ap = 12
	aN = *J(p.Add(a, u(G)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+ap)), 0, 8))) = aN
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	N = 15060140
	*I(p.Add(a, v(u(c))+44)) = N
	o = 0
	*B(p.Add(a, v(u(c))+40)) = b(o)
	*I(p.Add(a, v(u(c))+36)) = o
	*I(p.Add(a, v(u(c))+32)) = N
	*I(p.Add(a, v(u(c))+28)) = o
	*J(p.Add(a, v(u(c))+20)) = f
	*I(p.Add(a, u(c))) = 9948048
	aq = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(aq)
	ar = 256
	*H(p.Add(a, v(u(c))+96)) = h(ar)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = f
	q = 1
	*B(p.Add(a, v(u(c))+76)) = b(q)
	*J(p.Add(a, v(u(c))+68)) = f
	*B(p.Add(a, v(u(c))+64)) = b(q)
	*J(p.Add(a, v(u(c))+56)) = f
	as = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if as&4096 != 0 {
		goto g
	}
	O = 3
h:
	*I(p.Add(a, v(u(c))+52)) = O
	ab = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = ab
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = ab
	ac = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = ac
	r = 1
	*I(p.Add(a, v(u(c))+136)) = r
	*B(p.Add(a, v(u(c))+132)) = b(r)
	*I(p.Add(a, v(u(c))+128)) = r
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+120)) = ao
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = 7
	*I(p.Add(a, u(c))) = 10846220
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = ac
	e = c
	goto a
b:
	return 0
f:
	if c == 0 {
		e = c
		goto a
	}
	af = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = af
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = af
	aD = *I(p.Add(a, v(u(l3))+20))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	k = 2
	x = aD + aE<<(uint(k)%32)
	n = *I(p.Add(a, v(u(l3))+24))
	y = 6
	z = 67108860
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(u(n)>>(uint(y)%32))&z)), 0, 4)))
	A = 255
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF+n&A<<(uint(k)%32))), 0, 4)))
	Y = n + 1
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(u(Y)>>(uint(y)%32))&z)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH+Y&A<<(uint(k)%32))), 0, 4)))
	Z = n + k
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(u(Z)>>(uint(y)%32))&z)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ+Z&A<<(uint(k)%32))), 0, 4)))
	aa = Fn19406(m, c, d+16, aG, aI, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 160, 4))) = 7
	*I(p.Add(a, u(aa))) = 10846220
	e = c
	goto a
e:
	if c == 0 {
		e = c
		goto a
	}
	P = d + 24
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = g
	at = *I(p.Add(a, v(u(l3))+20))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	s = 2
	Q = at + au<<(uint(s)%32)
	t = *I(p.Add(a, v(u(l3))+24))
	R = 6
	S = 67108860
	av = *I(p.Add(a, base.MemoryEA(m, v(u(Q+i(u(t)>>(uint(R)%32))&S)), 0, 4)))
	T = 255
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av+t&T<<(uint(s)%32))), 0, 4)))
	l = 1
	U = t + l
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(Q+i(u(U)>>(uint(R)%32))&S)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax+U&T<<(uint(s)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aO
	az = 12
	aP = *J(p.Add(a, u(P)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+az)), 0, 8))) = aP
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	V = 15060140
	*I(p.Add(a, v(u(c))+44)) = V
	w = 0
	*B(p.Add(a, v(u(c))+40)) = b(w)
	*I(p.Add(a, v(u(c))+36)) = w
	*I(p.Add(a, v(u(c))+32)) = V
	*I(p.Add(a, v(u(c))+28)) = w
	*J(p.Add(a, v(u(c))+20)) = g
	*I(p.Add(a, u(c))) = 9948048
	aA = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(aA)
	aB = 256
	*H(p.Add(a, v(u(c))+96)) = h(aB)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = g
	*B(p.Add(a, v(u(c))+76)) = b(l)
	*J(p.Add(a, v(u(c))+68)) = g
	*B(p.Add(a, v(u(c))+64)) = b(l)
	*J(p.Add(a, v(u(c))+56)) = g
	aC = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if aC&4096 != 0 {
		goto i
	}
	W = 3
j:
	*I(p.Add(a, v(u(c))+52)) = W
	ad = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = ad
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = ad
	ae = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = ae
	X = 1
	*I(p.Add(a, v(u(c))+136)) = X
	*B(p.Add(a, v(u(c))+132)) = b(X)
	*I(p.Add(a, v(u(c))+128)) = 2
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+124)) = ay
	*I(p.Add(a, v(u(c))+120)) = aw
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = 7
	*I(p.Add(a, u(c))) = 10846220
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = ae
	e = c
	goto a
g:
	O = q
	goto h
i:
	W = l
	goto j
}
func Fn19898(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, d, ah, C, D, E, F, ai, aj, c, ak, G, al, am, K, L i
	var an, ao, ap, N, o, aq, ar, q, as, O, r, P, at, au, s, Q i
	var t, R, S, av, T, aw, l, U, ax, ay, az, V, w, aA, aB, aC i
	var W, X, aD, aE, k, x, n, y, z, aF, A, aG, Y, aH, aI, Z i
	var aJ, aK, aa, aL, e i
	var f, aM, aN, ab, ac, g, aO, aP, ad, ae, af j
	ag = m.G0
	d = ag - 32
	m.G0 = d
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	D = *I(p.Add(a, v(u(l3))+24))
	if C == D {
		goto c
	}
	E = C - D
	if u(E) < 4 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = ah
	F = 0
	Fn52178(m, 1582, F, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	e = F
a:
	m.G0 = d + 32
	return e
d:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 168, aj, 9685386)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	switch E + -1 {
	default:
	case 1:
		goto e
	case 2:
		goto f
	}
	if c == 0 {
		e = c
		goto a
	}
	G = d + 24
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	al = *I(p.Add(a, v(u(l3))+20))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	K = 2
	L = *I(p.Add(a, v(u(l3))+24))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(al+am<<(uint(K)%32)+i(u(L)>>6)&67108860)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an+L&255<<(uint(K)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aM
	ap = 12
	aN = *J(p.Add(a, u(G)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+ap)), 0, 8))) = aN
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	N = 15060140
	*I(p.Add(a, v(u(c))+44)) = N
	o = 0
	*B(p.Add(a, v(u(c))+40)) = b(o)
	*I(p.Add(a, v(u(c))+36)) = o
	*I(p.Add(a, v(u(c))+32)) = N
	*I(p.Add(a, v(u(c))+28)) = o
	*J(p.Add(a, v(u(c))+20)) = f
	*I(p.Add(a, u(c))) = 9948048
	aq = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(aq)
	ar = 256
	*H(p.Add(a, v(u(c))+96)) = h(ar)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = f
	q = 1
	*B(p.Add(a, v(u(c))+76)) = b(q)
	*J(p.Add(a, v(u(c))+68)) = f
	*B(p.Add(a, v(u(c))+64)) = b(q)
	*J(p.Add(a, v(u(c))+56)) = f
	as = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if as&4096 != 0 {
		goto g
	}
	O = 3
h:
	*I(p.Add(a, v(u(c))+52)) = O
	ab = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = ab
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = ab
	ac = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = ac
	r = 1
	*I(p.Add(a, v(u(c))+136)) = r
	*B(p.Add(a, v(u(c))+132)) = b(r)
	*I(p.Add(a, v(u(c))+128)) = r
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+120)) = ao
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = 9
	*I(p.Add(a, u(c))) = 10846220
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = ac
	e = c
	goto a
b:
	return 0
f:
	if c == 0 {
		e = c
		goto a
	}
	af = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = af
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = af
	aD = *I(p.Add(a, v(u(l3))+20))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	k = 2
	x = aD + aE<<(uint(k)%32)
	n = *I(p.Add(a, v(u(l3))+24))
	y = 6
	z = 67108860
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(u(n)>>(uint(y)%32))&z)), 0, 4)))
	A = 255
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF+n&A<<(uint(k)%32))), 0, 4)))
	Y = n + 1
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(u(Y)>>(uint(y)%32))&z)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH+Y&A<<(uint(k)%32))), 0, 4)))
	Z = n + k
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(u(Z)>>(uint(y)%32))&z)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ+Z&A<<(uint(k)%32))), 0, 4)))
	aa = Fn19406(m, c, d+16, aG, aI, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 160, 4))) = 9
	*I(p.Add(a, u(aa))) = 10846220
	e = c
	goto a
e:
	if c == 0 {
		e = c
		goto a
	}
	P = d + 24
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = g
	at = *I(p.Add(a, v(u(l3))+20))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	s = 2
	Q = at + au<<(uint(s)%32)
	t = *I(p.Add(a, v(u(l3))+24))
	R = 6
	S = 67108860
	av = *I(p.Add(a, base.MemoryEA(m, v(u(Q+i(u(t)>>(uint(R)%32))&S)), 0, 4)))
	T = 255
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av+t&T<<(uint(s)%32))), 0, 4)))
	l = 1
	U = t + l
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(Q+i(u(U)>>(uint(R)%32))&S)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax+U&T<<(uint(s)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aO
	az = 12
	aP = *J(p.Add(a, u(P)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+az)), 0, 8))) = aP
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	V = 15060140
	*I(p.Add(a, v(u(c))+44)) = V
	w = 0
	*B(p.Add(a, v(u(c))+40)) = b(w)
	*I(p.Add(a, v(u(c))+36)) = w
	*I(p.Add(a, v(u(c))+32)) = V
	*I(p.Add(a, v(u(c))+28)) = w
	*J(p.Add(a, v(u(c))+20)) = g
	*I(p.Add(a, u(c))) = 9948048
	aA = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(aA)
	aB = 256
	*H(p.Add(a, v(u(c))+96)) = h(aB)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = g
	*B(p.Add(a, v(u(c))+76)) = b(l)
	*J(p.Add(a, v(u(c))+68)) = g
	*B(p.Add(a, v(u(c))+64)) = b(l)
	*J(p.Add(a, v(u(c))+56)) = g
	aC = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if aC&4096 != 0 {
		goto i
	}
	W = 3
j:
	*I(p.Add(a, v(u(c))+52)) = W
	ad = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = ad
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = ad
	ae = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = ae
	X = 1
	*I(p.Add(a, v(u(c))+136)) = X
	*B(p.Add(a, v(u(c))+132)) = b(X)
	*I(p.Add(a, v(u(c))+128)) = 2
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+124)) = ay
	*I(p.Add(a, v(u(c))+120)) = aw
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = 9
	*I(p.Add(a, u(c))) = 10846220
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = ae
	e = c
	goto a
g:
	O = q
	goto h
i:
	W = l
	goto j
}
func Fn19902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, d, ah, C, D, E, F, ai, aj, c, ak, G, al, am, K, L i
	var an, ao, ap, N, o, aq, ar, q, as, O, r, P, at, au, s, Q i
	var t, R, S, av, T, aw, l, U, ax, ay, az, V, w, aA, aB, aC i
	var W, X, aD, aE, k, x, n, y, z, aF, A, aG, Y, aH, aI, Z i
	var aJ, aK, aa, aL, e i
	var f, aM, aN, ab, ac, g, aO, aP, ad, ae, af j
	ag = m.G0
	d = ag - 32
	m.G0 = d
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	D = *I(p.Add(a, v(u(l3))+24))
	if C == D {
		goto c
	}
	E = C - D
	if u(E) < 4 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = ah
	F = 0
	Fn52178(m, 1582, F, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	e = F
a:
	m.G0 = d + 32
	return e
d:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 168, aj, 9685386)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	switch E + -1 {
	default:
	case 1:
		goto e
	case 2:
		goto f
	}
	if c == 0 {
		e = c
		goto a
	}
	G = d + 24
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	al = *I(p.Add(a, v(u(l3))+20))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	K = 2
	L = *I(p.Add(a, v(u(l3))+24))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(al+am<<(uint(K)%32)+i(u(L)>>6)&67108860)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an+L&255<<(uint(K)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aM
	ap = 12
	aN = *J(p.Add(a, u(G)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+ap)), 0, 8))) = aN
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	N = 15060140
	*I(p.Add(a, v(u(c))+44)) = N
	o = 0
	*B(p.Add(a, v(u(c))+40)) = b(o)
	*I(p.Add(a, v(u(c))+36)) = o
	*I(p.Add(a, v(u(c))+32)) = N
	*I(p.Add(a, v(u(c))+28)) = o
	*J(p.Add(a, v(u(c))+20)) = f
	*I(p.Add(a, u(c))) = 9948048
	aq = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(aq)
	ar = 256
	*H(p.Add(a, v(u(c))+96)) = h(ar)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = f
	q = 1
	*B(p.Add(a, v(u(c))+76)) = b(q)
	*J(p.Add(a, v(u(c))+68)) = f
	*B(p.Add(a, v(u(c))+64)) = b(q)
	*J(p.Add(a, v(u(c))+56)) = f
	as = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if as&4096 != 0 {
		goto g
	}
	O = 3
h:
	*I(p.Add(a, v(u(c))+52)) = O
	ab = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = ab
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = ab
	ac = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = ac
	r = 1
	*I(p.Add(a, v(u(c))+136)) = r
	*B(p.Add(a, v(u(c))+132)) = b(r)
	*I(p.Add(a, v(u(c))+128)) = r
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+120)) = ao
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = 10
	*I(p.Add(a, u(c))) = 10846220
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = ac
	e = c
	goto a
b:
	return 0
f:
	if c == 0 {
		e = c
		goto a
	}
	af = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = af
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = af
	aD = *I(p.Add(a, v(u(l3))+20))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	k = 2
	x = aD + aE<<(uint(k)%32)
	n = *I(p.Add(a, v(u(l3))+24))
	y = 6
	z = 67108860
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(u(n)>>(uint(y)%32))&z)), 0, 4)))
	A = 255
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF+n&A<<(uint(k)%32))), 0, 4)))
	Y = n + 1
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(u(Y)>>(uint(y)%32))&z)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH+Y&A<<(uint(k)%32))), 0, 4)))
	Z = n + k
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(u(Z)>>(uint(y)%32))&z)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ+Z&A<<(uint(k)%32))), 0, 4)))
	aa = Fn19406(m, c, d+16, aG, aI, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 160, 4))) = 10
	*I(p.Add(a, u(aa))) = 10846220
	e = c
	goto a
e:
	if c == 0 {
		e = c
		goto a
	}
	P = d + 24
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = g
	at = *I(p.Add(a, v(u(l3))+20))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	s = 2
	Q = at + au<<(uint(s)%32)
	t = *I(p.Add(a, v(u(l3))+24))
	R = 6
	S = 67108860
	av = *I(p.Add(a, base.MemoryEA(m, v(u(Q+i(u(t)>>(uint(R)%32))&S)), 0, 4)))
	T = 255
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av+t&T<<(uint(s)%32))), 0, 4)))
	l = 1
	U = t + l
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(Q+i(u(U)>>(uint(R)%32))&S)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax+U&T<<(uint(s)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aO
	az = 12
	aP = *J(p.Add(a, u(P)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+az)), 0, 8))) = aP
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	V = 15060140
	*I(p.Add(a, v(u(c))+44)) = V
	w = 0
	*B(p.Add(a, v(u(c))+40)) = b(w)
	*I(p.Add(a, v(u(c))+36)) = w
	*I(p.Add(a, v(u(c))+32)) = V
	*I(p.Add(a, v(u(c))+28)) = w
	*J(p.Add(a, v(u(c))+20)) = g
	*I(p.Add(a, u(c))) = 9948048
	aA = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(aA)
	aB = 256
	*H(p.Add(a, v(u(c))+96)) = h(aB)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = g
	*B(p.Add(a, v(u(c))+76)) = b(l)
	*J(p.Add(a, v(u(c))+68)) = g
	*B(p.Add(a, v(u(c))+64)) = b(l)
	*J(p.Add(a, v(u(c))+56)) = g
	aC = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if aC&4096 != 0 {
		goto i
	}
	W = 3
j:
	*I(p.Add(a, v(u(c))+52)) = W
	ad = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = ad
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = ad
	ae = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = ae
	X = 1
	*I(p.Add(a, v(u(c))+136)) = X
	*B(p.Add(a, v(u(c))+132)) = b(X)
	*I(p.Add(a, v(u(c))+128)) = 2
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+124)) = ay
	*I(p.Add(a, v(u(c))+120)) = aw
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = 10
	*I(p.Add(a, u(c))) = 10846220
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = ae
	e = c
	goto a
g:
	O = q
	goto h
i:
	W = l
	goto j
}
func Fn19906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, d, ah, C, D, E, F, ai, aj, c, ak, G, al, am, K, L i
	var an, ao, ap, N, o, aq, ar, q, as, O, r, P, at, au, s, Q i
	var t, R, S, av, T, aw, l, U, ax, ay, az, V, w, aA, aB, aC i
	var W, X, aD, aE, k, x, n, y, z, aF, A, aG, Y, aH, aI, Z i
	var aJ, aK, aa, aL, e i
	var f, aM, aN, ab, ac, g, aO, aP, ad, ae, af j
	ag = m.G0
	d = ag - 32
	m.G0 = d
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	D = *I(p.Add(a, v(u(l3))+24))
	if C == D {
		goto c
	}
	E = C - D
	if u(E) < 4 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = ah
	F = 0
	Fn52178(m, 1582, F, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	e = F
a:
	m.G0 = d + 32
	return e
d:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 168, aj, 9685386)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	switch E + -1 {
	default:
	case 1:
		goto e
	case 2:
		goto f
	}
	if c == 0 {
		e = c
		goto a
	}
	G = d + 24
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	al = *I(p.Add(a, v(u(l3))+20))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	K = 2
	L = *I(p.Add(a, v(u(l3))+24))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(al+am<<(uint(K)%32)+i(u(L)>>6)&67108860)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an+L&255<<(uint(K)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aM
	ap = 12
	aN = *J(p.Add(a, u(G)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+ap)), 0, 8))) = aN
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	N = 15060140
	*I(p.Add(a, v(u(c))+44)) = N
	o = 0
	*B(p.Add(a, v(u(c))+40)) = b(o)
	*I(p.Add(a, v(u(c))+36)) = o
	*I(p.Add(a, v(u(c))+32)) = N
	*I(p.Add(a, v(u(c))+28)) = o
	*J(p.Add(a, v(u(c))+20)) = f
	*I(p.Add(a, u(c))) = 9948048
	aq = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(aq)
	ar = 256
	*H(p.Add(a, v(u(c))+96)) = h(ar)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = f
	q = 1
	*B(p.Add(a, v(u(c))+76)) = b(q)
	*J(p.Add(a, v(u(c))+68)) = f
	*B(p.Add(a, v(u(c))+64)) = b(q)
	*J(p.Add(a, v(u(c))+56)) = f
	as = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if as&4096 != 0 {
		goto g
	}
	O = 3
h:
	*I(p.Add(a, v(u(c))+52)) = O
	ab = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = ab
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = ab
	ac = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = ac
	r = 1
	*I(p.Add(a, v(u(c))+136)) = r
	*B(p.Add(a, v(u(c))+132)) = b(r)
	*I(p.Add(a, v(u(c))+128)) = r
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+120)) = ao
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = 11
	*I(p.Add(a, u(c))) = 10846220
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = ac
	e = c
	goto a
b:
	return 0
f:
	if c == 0 {
		e = c
		goto a
	}
	af = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = af
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = af
	aD = *I(p.Add(a, v(u(l3))+20))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	k = 2
	x = aD + aE<<(uint(k)%32)
	n = *I(p.Add(a, v(u(l3))+24))
	y = 6
	z = 67108860
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(u(n)>>(uint(y)%32))&z)), 0, 4)))
	A = 255
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF+n&A<<(uint(k)%32))), 0, 4)))
	Y = n + 1
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(u(Y)>>(uint(y)%32))&z)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH+Y&A<<(uint(k)%32))), 0, 4)))
	Z = n + k
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(u(Z)>>(uint(y)%32))&z)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ+Z&A<<(uint(k)%32))), 0, 4)))
	aa = Fn19406(m, c, d+16, aG, aI, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 160, 4))) = 11
	*I(p.Add(a, u(aa))) = 10846220
	e = c
	goto a
e:
	if c == 0 {
		e = c
		goto a
	}
	P = d + 24
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = g
	at = *I(p.Add(a, v(u(l3))+20))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	s = 2
	Q = at + au<<(uint(s)%32)
	t = *I(p.Add(a, v(u(l3))+24))
	R = 6
	S = 67108860
	av = *I(p.Add(a, base.MemoryEA(m, v(u(Q+i(u(t)>>(uint(R)%32))&S)), 0, 4)))
	T = 255
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av+t&T<<(uint(s)%32))), 0, 4)))
	l = 1
	U = t + l
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(Q+i(u(U)>>(uint(R)%32))&S)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax+U&T<<(uint(s)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aO
	az = 12
	aP = *J(p.Add(a, u(P)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+az)), 0, 8))) = aP
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	V = 15060140
	*I(p.Add(a, v(u(c))+44)) = V
	w = 0
	*B(p.Add(a, v(u(c))+40)) = b(w)
	*I(p.Add(a, v(u(c))+36)) = w
	*I(p.Add(a, v(u(c))+32)) = V
	*I(p.Add(a, v(u(c))+28)) = w
	*J(p.Add(a, v(u(c))+20)) = g
	*I(p.Add(a, u(c))) = 9948048
	aA = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(aA)
	aB = 256
	*H(p.Add(a, v(u(c))+96)) = h(aB)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = g
	*B(p.Add(a, v(u(c))+76)) = b(l)
	*J(p.Add(a, v(u(c))+68)) = g
	*B(p.Add(a, v(u(c))+64)) = b(l)
	*J(p.Add(a, v(u(c))+56)) = g
	aC = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if aC&4096 != 0 {
		goto i
	}
	W = 3
j:
	*I(p.Add(a, v(u(c))+52)) = W
	ad = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = ad
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = ad
	ae = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = ae
	X = 1
	*I(p.Add(a, v(u(c))+136)) = X
	*B(p.Add(a, v(u(c))+132)) = b(X)
	*I(p.Add(a, v(u(c))+128)) = 2
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+124)) = ay
	*I(p.Add(a, v(u(c))+120)) = aw
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = 11
	*I(p.Add(a, u(c))) = 10846220
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = ae
	e = c
	goto a
g:
	O = q
	goto h
i:
	W = l
	goto j
}
func Fn19910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, d, ah, C, D, E, F, ai, aj, c, ak, G, al, am, K, L i
	var an, ao, ap, N, o, aq, ar, q, as, O, r, P, at, au, s, Q i
	var t, R, S, av, T, aw, l, U, ax, ay, az, V, w, aA, aB, aC i
	var W, X, aD, aE, k, x, n, y, z, aF, A, aG, Y, aH, aI, Z i
	var aJ, aK, aa, aL, e i
	var f, aM, aN, ab, ac, g, aO, aP, ad, ae, af j
	ag = m.G0
	d = ag - 32
	m.G0 = d
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	D = *I(p.Add(a, v(u(l3))+24))
	if C == D {
		goto c
	}
	E = C - D
	if u(E) < 4 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = ah
	F = 0
	Fn52178(m, 1582, F, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	e = F
a:
	m.G0 = d + 32
	return e
d:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 168, aj, 9685386)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	switch E + -1 {
	default:
	case 1:
		goto e
	case 2:
		goto f
	}
	if c == 0 {
		e = c
		goto a
	}
	G = d + 24
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	al = *I(p.Add(a, v(u(l3))+20))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	K = 2
	L = *I(p.Add(a, v(u(l3))+24))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(al+am<<(uint(K)%32)+i(u(L)>>6)&67108860)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an+L&255<<(uint(K)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aM
	ap = 12
	aN = *J(p.Add(a, u(G)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+ap)), 0, 8))) = aN
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	N = 15060140
	*I(p.Add(a, v(u(c))+44)) = N
	o = 0
	*B(p.Add(a, v(u(c))+40)) = b(o)
	*I(p.Add(a, v(u(c))+36)) = o
	*I(p.Add(a, v(u(c))+32)) = N
	*I(p.Add(a, v(u(c))+28)) = o
	*J(p.Add(a, v(u(c))+20)) = f
	*I(p.Add(a, u(c))) = 9948048
	aq = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(aq)
	ar = 256
	*H(p.Add(a, v(u(c))+96)) = h(ar)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = f
	q = 1
	*B(p.Add(a, v(u(c))+76)) = b(q)
	*J(p.Add(a, v(u(c))+68)) = f
	*B(p.Add(a, v(u(c))+64)) = b(q)
	*J(p.Add(a, v(u(c))+56)) = f
	as = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if as&4096 != 0 {
		goto g
	}
	O = 3
h:
	*I(p.Add(a, v(u(c))+52)) = O
	ab = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = ab
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = ab
	ac = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = ac
	r = 1
	*I(p.Add(a, v(u(c))+136)) = r
	*B(p.Add(a, v(u(c))+132)) = b(r)
	*I(p.Add(a, v(u(c))+128)) = r
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+120)) = ao
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = 12
	*I(p.Add(a, u(c))) = 10846220
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = ac
	e = c
	goto a
b:
	return 0
f:
	if c == 0 {
		e = c
		goto a
	}
	af = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = af
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = af
	aD = *I(p.Add(a, v(u(l3))+20))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	k = 2
	x = aD + aE<<(uint(k)%32)
	n = *I(p.Add(a, v(u(l3))+24))
	y = 6
	z = 67108860
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(u(n)>>(uint(y)%32))&z)), 0, 4)))
	A = 255
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF+n&A<<(uint(k)%32))), 0, 4)))
	Y = n + 1
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(u(Y)>>(uint(y)%32))&z)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH+Y&A<<(uint(k)%32))), 0, 4)))
	Z = n + k
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(u(Z)>>(uint(y)%32))&z)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ+Z&A<<(uint(k)%32))), 0, 4)))
	aa = Fn19406(m, c, d+16, aG, aI, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 160, 4))) = 12
	*I(p.Add(a, u(aa))) = 10846220
	e = c
	goto a
e:
	if c == 0 {
		e = c
		goto a
	}
	P = d + 24
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = g
	at = *I(p.Add(a, v(u(l3))+20))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	s = 2
	Q = at + au<<(uint(s)%32)
	t = *I(p.Add(a, v(u(l3))+24))
	R = 6
	S = 67108860
	av = *I(p.Add(a, base.MemoryEA(m, v(u(Q+i(u(t)>>(uint(R)%32))&S)), 0, 4)))
	T = 255
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av+t&T<<(uint(s)%32))), 0, 4)))
	l = 1
	U = t + l
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(Q+i(u(U)>>(uint(R)%32))&S)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax+U&T<<(uint(s)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aO
	az = 12
	aP = *J(p.Add(a, u(P)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+az)), 0, 8))) = aP
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	V = 15060140
	*I(p.Add(a, v(u(c))+44)) = V
	w = 0
	*B(p.Add(a, v(u(c))+40)) = b(w)
	*I(p.Add(a, v(u(c))+36)) = w
	*I(p.Add(a, v(u(c))+32)) = V
	*I(p.Add(a, v(u(c))+28)) = w
	*J(p.Add(a, v(u(c))+20)) = g
	*I(p.Add(a, u(c))) = 9948048
	aA = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(aA)
	aB = 256
	*H(p.Add(a, v(u(c))+96)) = h(aB)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = g
	*B(p.Add(a, v(u(c))+76)) = b(l)
	*J(p.Add(a, v(u(c))+68)) = g
	*B(p.Add(a, v(u(c))+64)) = b(l)
	*J(p.Add(a, v(u(c))+56)) = g
	aC = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if aC&4096 != 0 {
		goto i
	}
	W = 3
j:
	*I(p.Add(a, v(u(c))+52)) = W
	ad = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = ad
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = ad
	ae = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = ae
	X = 1
	*I(p.Add(a, v(u(c))+136)) = X
	*B(p.Add(a, v(u(c))+132)) = b(X)
	*I(p.Add(a, v(u(c))+128)) = 2
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+124)) = ay
	*I(p.Add(a, v(u(c))+120)) = aw
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = 12
	*I(p.Add(a, u(c))) = 10846220
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = ae
	e = c
	goto a
g:
	O = q
	goto h
i:
	W = l
	goto j
}
func Fn19930(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, d, ah, C, D, E, F, ai, aj, c, ak, G, al, am, K, L i
	var an, ao, ap, N, o, aq, ar, q, as, O, r, P, at, au, s, Q i
	var t, R, S, av, T, aw, l, U, ax, ay, az, V, w, aA, aB, aC i
	var W, X, aD, aE, k, x, n, y, z, aF, A, aG, Y, aH, aI, Z i
	var aJ, aK, aa, aL, e i
	var f, aM, aN, ab, ac, g, aO, aP, ad, ae, af j
	ag = m.G0
	d = ag - 32
	m.G0 = d
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	D = *I(p.Add(a, v(u(l3))+24))
	if C == D {
		goto c
	}
	E = C - D
	if u(E) < 4 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = ah
	F = 0
	Fn52178(m, 1582, F, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	e = F
a:
	m.G0 = d + 32
	return e
d:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 168, aj, 9685386)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	switch E + -1 {
	default:
	case 1:
		goto e
	case 2:
		goto f
	}
	if c == 0 {
		e = c
		goto a
	}
	G = d + 24
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	al = *I(p.Add(a, v(u(l3))+20))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	K = 2
	L = *I(p.Add(a, v(u(l3))+24))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(al+am<<(uint(K)%32)+i(u(L)>>6)&67108860)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an+L&255<<(uint(K)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aM
	ap = 12
	aN = *J(p.Add(a, u(G)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+ap)), 0, 8))) = aN
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	N = 15060140
	*I(p.Add(a, v(u(c))+44)) = N
	o = 0
	*B(p.Add(a, v(u(c))+40)) = b(o)
	*I(p.Add(a, v(u(c))+36)) = o
	*I(p.Add(a, v(u(c))+32)) = N
	*I(p.Add(a, v(u(c))+28)) = o
	*J(p.Add(a, v(u(c))+20)) = f
	*I(p.Add(a, u(c))) = 9948048
	aq = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(aq)
	ar = 256
	*H(p.Add(a, v(u(c))+96)) = h(ar)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = f
	q = 1
	*B(p.Add(a, v(u(c))+76)) = b(q)
	*J(p.Add(a, v(u(c))+68)) = f
	*B(p.Add(a, v(u(c))+64)) = b(q)
	*J(p.Add(a, v(u(c))+56)) = f
	as = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if as&4096 != 0 {
		goto g
	}
	O = 3
h:
	*I(p.Add(a, v(u(c))+52)) = O
	ab = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = ab
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = ab
	ac = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = ac
	r = 1
	*I(p.Add(a, v(u(c))+136)) = r
	*B(p.Add(a, v(u(c))+132)) = b(r)
	*I(p.Add(a, v(u(c))+128)) = r
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+120)) = ao
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = 13
	*I(p.Add(a, u(c))) = 10846220
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = ac
	e = c
	goto a
b:
	return 0
f:
	if c == 0 {
		e = c
		goto a
	}
	af = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = af
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = af
	aD = *I(p.Add(a, v(u(l3))+20))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	k = 2
	x = aD + aE<<(uint(k)%32)
	n = *I(p.Add(a, v(u(l3))+24))
	y = 6
	z = 67108860
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(u(n)>>(uint(y)%32))&z)), 0, 4)))
	A = 255
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF+n&A<<(uint(k)%32))), 0, 4)))
	Y = n + 1
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(u(Y)>>(uint(y)%32))&z)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH+Y&A<<(uint(k)%32))), 0, 4)))
	Z = n + k
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(u(Z)>>(uint(y)%32))&z)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ+Z&A<<(uint(k)%32))), 0, 4)))
	aa = Fn19406(m, c, d+16, aG, aI, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 160, 4))) = 13
	*I(p.Add(a, u(aa))) = 10846220
	e = c
	goto a
e:
	if c == 0 {
		e = c
		goto a
	}
	P = d + 24
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = g
	at = *I(p.Add(a, v(u(l3))+20))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	s = 2
	Q = at + au<<(uint(s)%32)
	t = *I(p.Add(a, v(u(l3))+24))
	R = 6
	S = 67108860
	av = *I(p.Add(a, base.MemoryEA(m, v(u(Q+i(u(t)>>(uint(R)%32))&S)), 0, 4)))
	T = 255
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av+t&T<<(uint(s)%32))), 0, 4)))
	l = 1
	U = t + l
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(Q+i(u(U)>>(uint(R)%32))&S)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax+U&T<<(uint(s)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aO
	az = 12
	aP = *J(p.Add(a, u(P)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+az)), 0, 8))) = aP
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	V = 15060140
	*I(p.Add(a, v(u(c))+44)) = V
	w = 0
	*B(p.Add(a, v(u(c))+40)) = b(w)
	*I(p.Add(a, v(u(c))+36)) = w
	*I(p.Add(a, v(u(c))+32)) = V
	*I(p.Add(a, v(u(c))+28)) = w
	*J(p.Add(a, v(u(c))+20)) = g
	*I(p.Add(a, u(c))) = 9948048
	aA = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(aA)
	aB = 256
	*H(p.Add(a, v(u(c))+96)) = h(aB)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = g
	*B(p.Add(a, v(u(c))+76)) = b(l)
	*J(p.Add(a, v(u(c))+68)) = g
	*B(p.Add(a, v(u(c))+64)) = b(l)
	*J(p.Add(a, v(u(c))+56)) = g
	aC = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if aC&4096 != 0 {
		goto i
	}
	W = 3
j:
	*I(p.Add(a, v(u(c))+52)) = W
	ad = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = ad
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = ad
	ae = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = ae
	X = 1
	*I(p.Add(a, v(u(c))+136)) = X
	*B(p.Add(a, v(u(c))+132)) = b(X)
	*I(p.Add(a, v(u(c))+128)) = 2
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+124)) = ay
	*I(p.Add(a, v(u(c))+120)) = aw
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = 13
	*I(p.Add(a, u(c))) = 10846220
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = ae
	e = c
	goto a
g:
	O = q
	goto h
i:
	W = l
	goto j
}
func Fn19936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, d, ah, C, D, E, F, ai, aj, c, ak, G, al, am, K, L i
	var an, ao, ap, N, o, aq, ar, q, as, O, r, P, at, au, s, Q i
	var t, R, S, av, T, aw, l, U, ax, ay, az, V, w, aA, aB, aC i
	var W, X, aD, aE, k, x, n, y, z, aF, A, aG, Y, aH, aI, Z i
	var aJ, aK, aa, aL, e i
	var f, aM, aN, ab, ac, g, aO, aP, ad, ae, af j
	ag = m.G0
	d = ag - 32
	m.G0 = d
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	D = *I(p.Add(a, v(u(l3))+24))
	if C == D {
		goto c
	}
	E = C - D
	if u(E) < 4 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = ah
	F = 0
	Fn52178(m, 1582, F, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	e = F
a:
	m.G0 = d + 32
	return e
d:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 168, aj, 9685386)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	switch E + -1 {
	default:
	case 1:
		goto e
	case 2:
		goto f
	}
	if c == 0 {
		e = c
		goto a
	}
	G = d + 24
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	al = *I(p.Add(a, v(u(l3))+20))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	K = 2
	L = *I(p.Add(a, v(u(l3))+24))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(al+am<<(uint(K)%32)+i(u(L)>>6)&67108860)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an+L&255<<(uint(K)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aM
	ap = 12
	aN = *J(p.Add(a, u(G)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+ap)), 0, 8))) = aN
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	N = 15060140
	*I(p.Add(a, v(u(c))+44)) = N
	o = 0
	*B(p.Add(a, v(u(c))+40)) = b(o)
	*I(p.Add(a, v(u(c))+36)) = o
	*I(p.Add(a, v(u(c))+32)) = N
	*I(p.Add(a, v(u(c))+28)) = o
	*J(p.Add(a, v(u(c))+20)) = f
	*I(p.Add(a, u(c))) = 9948048
	aq = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(aq)
	ar = 256
	*H(p.Add(a, v(u(c))+96)) = h(ar)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = f
	q = 1
	*B(p.Add(a, v(u(c))+76)) = b(q)
	*J(p.Add(a, v(u(c))+68)) = f
	*B(p.Add(a, v(u(c))+64)) = b(q)
	*J(p.Add(a, v(u(c))+56)) = f
	as = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if as&4096 != 0 {
		goto g
	}
	O = 3
h:
	*I(p.Add(a, v(u(c))+52)) = O
	ab = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = ab
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = ab
	ac = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = ac
	r = 1
	*I(p.Add(a, v(u(c))+136)) = r
	*B(p.Add(a, v(u(c))+132)) = b(r)
	*I(p.Add(a, v(u(c))+128)) = r
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+120)) = ao
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = 14
	*I(p.Add(a, u(c))) = 10846220
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = ac
	e = c
	goto a
b:
	return 0
f:
	if c == 0 {
		e = c
		goto a
	}
	af = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = af
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = af
	aD = *I(p.Add(a, v(u(l3))+20))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	k = 2
	x = aD + aE<<(uint(k)%32)
	n = *I(p.Add(a, v(u(l3))+24))
	y = 6
	z = 67108860
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(u(n)>>(uint(y)%32))&z)), 0, 4)))
	A = 255
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF+n&A<<(uint(k)%32))), 0, 4)))
	Y = n + 1
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(u(Y)>>(uint(y)%32))&z)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH+Y&A<<(uint(k)%32))), 0, 4)))
	Z = n + k
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(u(Z)>>(uint(y)%32))&z)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ+Z&A<<(uint(k)%32))), 0, 4)))
	aa = Fn19406(m, c, d+16, aG, aI, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 160, 4))) = 14
	*I(p.Add(a, u(aa))) = 10846220
	e = c
	goto a
e:
	if c == 0 {
		e = c
		goto a
	}
	P = d + 24
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = g
	at = *I(p.Add(a, v(u(l3))+20))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	s = 2
	Q = at + au<<(uint(s)%32)
	t = *I(p.Add(a, v(u(l3))+24))
	R = 6
	S = 67108860
	av = *I(p.Add(a, base.MemoryEA(m, v(u(Q+i(u(t)>>(uint(R)%32))&S)), 0, 4)))
	T = 255
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av+t&T<<(uint(s)%32))), 0, 4)))
	l = 1
	U = t + l
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(Q+i(u(U)>>(uint(R)%32))&S)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax+U&T<<(uint(s)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aO
	az = 12
	aP = *J(p.Add(a, u(P)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+az)), 0, 8))) = aP
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	V = 15060140
	*I(p.Add(a, v(u(c))+44)) = V
	w = 0
	*B(p.Add(a, v(u(c))+40)) = b(w)
	*I(p.Add(a, v(u(c))+36)) = w
	*I(p.Add(a, v(u(c))+32)) = V
	*I(p.Add(a, v(u(c))+28)) = w
	*J(p.Add(a, v(u(c))+20)) = g
	*I(p.Add(a, u(c))) = 9948048
	aA = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(aA)
	aB = 256
	*H(p.Add(a, v(u(c))+96)) = h(aB)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = g
	*B(p.Add(a, v(u(c))+76)) = b(l)
	*J(p.Add(a, v(u(c))+68)) = g
	*B(p.Add(a, v(u(c))+64)) = b(l)
	*J(p.Add(a, v(u(c))+56)) = g
	aC = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if aC&4096 != 0 {
		goto i
	}
	W = 3
j:
	*I(p.Add(a, v(u(c))+52)) = W
	ad = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = ad
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = ad
	ae = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = ae
	X = 1
	*I(p.Add(a, v(u(c))+136)) = X
	*B(p.Add(a, v(u(c))+132)) = b(X)
	*I(p.Add(a, v(u(c))+128)) = 2
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+124)) = ay
	*I(p.Add(a, v(u(c))+120)) = aw
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = 14
	*I(p.Add(a, u(c))) = 10846220
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = ae
	e = c
	goto a
g:
	O = q
	goto h
i:
	W = l
	goto j
}
func Fn19940(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, d, ah, C, D, E, F, ai, aj, c, ak, G, al, am, K, L i
	var an, ao, ap, N, o, aq, ar, q, as, O, r, P, at, au, s, Q i
	var t, R, S, av, T, aw, l, U, ax, ay, az, V, w, aA, aB, aC i
	var W, X, aD, aE, k, x, n, y, z, aF, A, aG, Y, aH, aI, Z i
	var aJ, aK, aa, aL, e i
	var f, aM, aN, ab, ac, g, aO, aP, ad, ae, af j
	ag = m.G0
	d = ag - 32
	m.G0 = d
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	D = *I(p.Add(a, v(u(l3))+24))
	if C == D {
		goto c
	}
	E = C - D
	if u(E) < 4 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = ah
	F = 0
	Fn52178(m, 1582, F, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	e = F
a:
	m.G0 = d + 32
	return e
d:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 168, aj, 9685386)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	switch E + -1 {
	default:
	case 1:
		goto e
	case 2:
		goto f
	}
	if c == 0 {
		e = c
		goto a
	}
	G = d + 24
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	al = *I(p.Add(a, v(u(l3))+20))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	K = 2
	L = *I(p.Add(a, v(u(l3))+24))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(al+am<<(uint(K)%32)+i(u(L)>>6)&67108860)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an+L&255<<(uint(K)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aM
	ap = 12
	aN = *J(p.Add(a, u(G)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+ap)), 0, 8))) = aN
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	N = 15060140
	*I(p.Add(a, v(u(c))+44)) = N
	o = 0
	*B(p.Add(a, v(u(c))+40)) = b(o)
	*I(p.Add(a, v(u(c))+36)) = o
	*I(p.Add(a, v(u(c))+32)) = N
	*I(p.Add(a, v(u(c))+28)) = o
	*J(p.Add(a, v(u(c))+20)) = f
	*I(p.Add(a, u(c))) = 9948048
	aq = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(aq)
	ar = 256
	*H(p.Add(a, v(u(c))+96)) = h(ar)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = f
	q = 1
	*B(p.Add(a, v(u(c))+76)) = b(q)
	*J(p.Add(a, v(u(c))+68)) = f
	*B(p.Add(a, v(u(c))+64)) = b(q)
	*J(p.Add(a, v(u(c))+56)) = f
	as = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if as&4096 != 0 {
		goto g
	}
	O = 3
h:
	*I(p.Add(a, v(u(c))+52)) = O
	ab = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = ab
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = ab
	ac = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = ac
	r = 1
	*I(p.Add(a, v(u(c))+136)) = r
	*B(p.Add(a, v(u(c))+132)) = b(r)
	*I(p.Add(a, v(u(c))+128)) = r
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+120)) = ao
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = 15
	*I(p.Add(a, u(c))) = 10846220
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = ac
	e = c
	goto a
b:
	return 0
f:
	if c == 0 {
		e = c
		goto a
	}
	af = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = af
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = af
	aD = *I(p.Add(a, v(u(l3))+20))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	k = 2
	x = aD + aE<<(uint(k)%32)
	n = *I(p.Add(a, v(u(l3))+24))
	y = 6
	z = 67108860
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(u(n)>>(uint(y)%32))&z)), 0, 4)))
	A = 255
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF+n&A<<(uint(k)%32))), 0, 4)))
	Y = n + 1
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(u(Y)>>(uint(y)%32))&z)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH+Y&A<<(uint(k)%32))), 0, 4)))
	Z = n + k
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(u(Z)>>(uint(y)%32))&z)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ+Z&A<<(uint(k)%32))), 0, 4)))
	aa = Fn19406(m, c, d+16, aG, aI, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 160, 4))) = 15
	*I(p.Add(a, u(aa))) = 10846220
	e = c
	goto a
e:
	if c == 0 {
		e = c
		goto a
	}
	P = d + 24
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = g
	at = *I(p.Add(a, v(u(l3))+20))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	s = 2
	Q = at + au<<(uint(s)%32)
	t = *I(p.Add(a, v(u(l3))+24))
	R = 6
	S = 67108860
	av = *I(p.Add(a, base.MemoryEA(m, v(u(Q+i(u(t)>>(uint(R)%32))&S)), 0, 4)))
	T = 255
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av+t&T<<(uint(s)%32))), 0, 4)))
	l = 1
	U = t + l
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(Q+i(u(U)>>(uint(R)%32))&S)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax+U&T<<(uint(s)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aO
	az = 12
	aP = *J(p.Add(a, u(P)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+az)), 0, 8))) = aP
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	V = 15060140
	*I(p.Add(a, v(u(c))+44)) = V
	w = 0
	*B(p.Add(a, v(u(c))+40)) = b(w)
	*I(p.Add(a, v(u(c))+36)) = w
	*I(p.Add(a, v(u(c))+32)) = V
	*I(p.Add(a, v(u(c))+28)) = w
	*J(p.Add(a, v(u(c))+20)) = g
	*I(p.Add(a, u(c))) = 9948048
	aA = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(aA)
	aB = 256
	*H(p.Add(a, v(u(c))+96)) = h(aB)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = g
	*B(p.Add(a, v(u(c))+76)) = b(l)
	*J(p.Add(a, v(u(c))+68)) = g
	*B(p.Add(a, v(u(c))+64)) = b(l)
	*J(p.Add(a, v(u(c))+56)) = g
	aC = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if aC&4096 != 0 {
		goto i
	}
	W = 3
j:
	*I(p.Add(a, v(u(c))+52)) = W
	ad = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = ad
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = ad
	ae = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = ae
	X = 1
	*I(p.Add(a, v(u(c))+136)) = X
	*B(p.Add(a, v(u(c))+132)) = b(X)
	*I(p.Add(a, v(u(c))+128)) = 2
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+124)) = ay
	*I(p.Add(a, v(u(c))+120)) = aw
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = 15
	*I(p.Add(a, u(c))) = 10846220
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = ae
	e = c
	goto a
g:
	O = q
	goto h
i:
	W = l
	goto j
}
func Fn20147(m *base.Module, l0 int32) int32 {
	a := m.M
	var K, c, L, N, h, O, P, t, Q, w, R, T, g, U, V, W i
	var x, X, Y, Z, y, aa, ab, z, ac, ad, A, ae, C, af, ag, ah i
	var k, l, ai, d, aj, n, D, o, e, E, q, f, F, G, ak, al i
	var am, an, ao, ap, aq, ar, as, at, au, av, r, aw, s i
	var ax, ay, az j
	_ = aj
	K = m.G0
	c = K - 64
	m.G0 = c
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 740, 4)))
	h = m.T0[N].(func(*base.Module, i) i)(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if h == -1 {
		goto d
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if u(P) <= u(h) {
		goto d
	}
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 1))) = b(t)
	*I(p.Add(a, v(u(c))+52)) = 5
	*I(p.Add(a, v(u(c))+48)) = 15060140
	*I(p.Add(a, v(u(c))+44)) = t
	*I(p.Add(a, v(u(c))+40)) = c + 57
	Q = *I(p.Add(a, v(u(l0))+116))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(Q+h<<2)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 144, 4)))
	g = m.T0[T].(func(*base.Module, i, i) i)(m, w, c+40)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto e
	}
	if g == 0 {
		goto h
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	x = Fn9782(m, c+28, V, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto e
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(x+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = ac
	ad = 1
	*B(p.Add(a, v(u(c))+20)) = b(ad)
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, v(u(c))+8)) = ay
i:
	A = 1
	ae = i(*B(p.Add(a, v(u(c))+56)))
	if ae != A {
		goto j
	}
	C = 0
	*I(p.Add(a, v(u(c))+52)) = C
	*B(p.Add(a, v(u(c))+56)) = b(C)
	af = *I(p.Add(a, v(u(c))+40))
	Fn9058(m, af)
	a = m.M
j:
	if g == 0 {
		s = A
		goto f
	}
k:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	ah = i(*H(p.Add(a, base.MemoryEA(m, v(u(ag)), 12, 2))))
	if ah&1040 != 0 {
		goto l
	}
	k = 2
m:
	l = *I(p.Add(a, v(u(c))+8))
	ai = *I(p.Add(a, v(u(c))+12))
	d = i(*S(p.Add(a, v(u(c))+19)))
	aj = base.B2i32(d < 0)
	if d < 0 {
		goto n
	}
	n = d
o:
	if n == 0 {
		G = k
		goto p
	}
	if d < 0 {
		goto q
	}
	D = c + 8
r:
	o = D
	e = k
	E = n
s:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	switch q + -105 {
	case 0:
		goto t
	case 1, 2, 3:
		goto g
	case 4:
		goto u
	case 5:
		goto v
	default:
	}
	if q == 117 {
		goto w
	}
	if q != 99 {
		goto g
	}
	f = e & -3
a:
	F = E + -1
	if F != 0 {
		o = o + 1
		e = f
		E = F
		goto s
	}
	G = f
p:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	al = *I(p.Add(a, v(u(l0))+116))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 4, 4)))
	an = Fn22685(m, ak, am, G)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	r = an
x:
	if -1 < d {
		s = r
		goto f
	}
	aw = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, l, aw&2147483647)
	a = m.M
	s = r
f:
	m.G0 = c + 64
	return s
h:
	z = 0
	*B(p.Add(a, v(u(c))+20)) = b(z)
	*B(p.Add(a, v(u(c))+8)) = b(z)
	goto i
d:
	ab = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 1))) = b(ab)
	*I(p.Add(a, v(u(c))+16)) = 0
	*J(p.Add(a, v(u(c))+8)) = 0
	goto k
b:
	return 0
e:
	Y = i(m.ExcTag)
	ax = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 1))))
	if Z != 1 {
		goto y
	}
	y = 0
	*I(p.Add(a, v(u(c))+52)) = y
	*B(p.Add(a, v(u(c))+56)) = b(y)
	aa = *I(p.Add(a, v(u(c))+40))
	Fn9058(m, aa)
	a = m.M
y:
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(ax)
		m.ExcPending = 1
	}
	goto b
l:
	k = 0
	goto m
c:
	au = i(m.ExcTag)
	az = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if -1 < d {
		goto z
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	Fn9018(m, l, av&2147483647)
	a = m.M
z:
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(az)
		m.ExcPending = 1
	}
	goto b
g:
	ap = *I(p.Add(a, u(l0)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 664, 4)))
	ar = m.T0[aq].(func(*base.Module, i) i)(m, l0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto c
	}
	*I(p.Add(a, u(c))) = ar
	Fn52178(m, 1210, 0, c)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto c
	}
	r = 1
	goto x
n:
	n = ai
	goto o
q:
	D = l
	goto r
w:
	f = e | 1
	goto a
v:
	f = e | 32
	goto a
u:
	f = e | 8
	goto a
t:
	f = e | 2
	goto a
}
func Fn20216(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ar, c, as, N, at, au, av, aw, O, ax, ay, az, P, aA, d, aB i
	var Q, s, e, R, S, aC, t, h, f, T, U, aD, V, aE, W, aF i
	var w, X, aG, Y, k, Z, x, aa, aH, aI, l, n, y, ab, aJ, ac i
	var aK, ad, aL, z, ae, aM, af, o, ag, A, ah, aN, C, ai, aO, D i
	var aj, aP, g, ak, E, al, F, aQ, am, aR, aS, an, aT, aU, ao, aV i
	var G, H, K, ap, aq, aW, aX, L, aY, q, aZ, a0, r, a1 i
	var a2, a3 j
	ar = m.G0
	c = ar - 48
	m.G0 = c
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = 0
	*J(p.Add(a, v(u(c))+36)) = 0
	at = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 732, 4)))
	m.T0[au].(func(*base.Module, i, i))(m, N, c+36)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = aw
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	az = 0
	*B(p.Add(a, v(u(c))+12)) = b(az)
	P = 24
	aA = base.I32_div_s(ay-ax, P)
	d = Fn13838(m, c+P, aA, c+12)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	s = *I(p.Add(a, v(u(l0))+160))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	R = *I(p.Add(a, v(u(c))+36))
	S = *I(p.Add(a, v(u(c))+40))
	if R != S {
		goto f
	}
	D = Q
	aj = 0
g:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if aP == e {
		L = D
		goto h
	}
	g = 0
	ak = e
	E = D
	al = s
	F = aj
i:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(E+i(u(g)>>3)&536870908)), 0, 4)))
	if i(u(aQ)>>(uint(g)%32))&1 == 0 {
		G = ak
		H = E
		K = al
		ap = F
		goto j
	}
	*I(p.Add(a, v(u(c))+20)) = 0
	*I(p.Add(a, v(u(c))+12)) = g
	am = F + -1
	*I(p.Add(a, v(u(c))+16)) = am
	Fn20209(m, l1, c+12)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto k
	}
	aU = *I(p.Add(a, u(d)))
	ao = *I(p.Add(a, v(u(l0))+160))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	G = aV
	H = aU
	K = ao
	ap = am
j:
	aq = g + 1
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	aX = base.I32_div_s(aW-G, i(24))
	if u(aq) < u(aX) {
		g = aq
		ak = G
		E = H
		al = K
		F = ap
		goto i
	}
	L = H
h:
	if L == 0 {
		goto l
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	Fn9018(m, L, aY<<2)
	a = m.M
l:
	q = *I(p.Add(a, v(u(c))+36))
	if q == 0 {
		goto m
	}
	*I(p.Add(a, v(u(c))+40)) = q
	aZ = *I(p.Add(a, v(u(c))+44))
	Fn9018(m, q, aZ-q)
	a = m.M
m:
	m.G0 = c + 48
	return
a:
	a0 = i(m.ExcTag)
	a3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	if r == 0 {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = r
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	Fn9018(m, r, a1-r)
	a = m.M
n:
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(a3)
		m.ExcPending = 1
	}
	return
f:
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 1))))
	t = R
	h = 0
o:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if aC&1 == 0 {
		k = h
		goto b
	}
	T = e + f*24
	U = *I(p.Add(a, v(u(l0))+164))
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	if aD != 42 {
		goto p
	}
	w = 1
c:
	if w == 0 {
		k = h
		goto b
	}
	X = Q + i(u(f)>>3)&536870908
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	Y = 1
	*I(p.Add(a, u(X))) = i(j(aG) | j(Y<<(uint(f)%32)))
	k = h + Y
b:
	Z = 24
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e+f*Z)), 8, 4)))
	aa = e + x*Z
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 4)))
	if aH == x {
		C = k
		goto q
	}
	aI = *I(p.Add(a, u(d)))
	l = x
	n = k
	y = aa
r:
	if f == 0 {
		o = n
		goto d
	}
	ab = *I(p.Add(a, v(u(l0))+164))
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))))
	if aJ != 42 {
		goto s
	}
	z = 1
e:
	if z == 0 {
		o = n
		goto d
	}
	ae = aI + i(u(l)>>3)&536870908
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	af = 1
	*I(p.Add(a, u(ae))) = i(j(aM) | j(af<<(uint(l)%32)))
	o = n + af
d:
	ag = 24
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e+l*ag)), 8, 4)))
	ah = e + A*ag
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	if aN != A {
		l = A
		n = o
		y = ah
		goto r
	}
	C = o
q:
	ai = t + 12
	if ai != S {
		t = ai
		h = C
		goto o
	}
	aO = *I(p.Add(a, u(d)))
	D = aO
	aj = C
	goto g
p:
	V = *I(p.Add(a, v(u(l0))+168))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 16, 4)))
	W = *I(p.Add(a, v(u(T))+12))
	if V != aE-W {
		w = 0
		goto c
	}
	aF = Fn9463(m, U, W, V)
	a = m.M
	w = base.B2i32(aF == 0)
	goto c
s:
	ac = *I(p.Add(a, v(u(l0))+168))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 4)))
	ad = *I(p.Add(a, v(u(y))+12))
	if ac != aK-ad {
		z = 0
		goto e
	}
	aL = Fn9463(m, ab, ad, ac)
	a = m.M
	z = base.B2i32(aL == 0)
	goto e
k:
	aS = i(m.ExcTag)
	a2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	an = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if an == 0 {
		goto t
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	Fn9018(m, an, aT<<2)
	a = m.M
t:
	{
		m.ExcTag = u(aS)
		m.ExcVals[0] = v(a2)
		m.ExcPending = 1
	}
	goto a
}
func Fn20892(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, c, n, o, q, r, s, t, w, x, y, z, g, A, B i
	var C, D, E, f, F, G, H, K, L, N, O, P, d, Q, e, R i
	var T, h, k, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag i
	var ah, ai, aj, ak, al, am, an, ao, ap i
	var aq, ar, as, at, au j
	_, _, _, _, _, _, _, _ = o, A, C, F, H, L, O, aa
	l = m.G0
	b = l - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = 0
	c = Fn9646(m, b+4, 56431)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn28858(m, l1, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto e
	}
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < x {
		goto f
	}
	y = *I(p.Add(a, u(c)))
	z = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, y, z&2147483647)
	a = m.M
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if g&2 == 0 {
		goto g
	}
	A = Fn7953(m, b+16, 858108, 13)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
h:
	d = Fn9646(m, b+4, 389411)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	e = Fn52206(m, 20, 16)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto i
	}
	if e == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 9823728
	h = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = h
	k = e + 8
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if U < h {
		goto j
	}
	ar = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = ar
	V = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 4))) = V
c:
	aa = Fn28845(m, l1, d, e)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto d
	}
	ak = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < ak {
		goto k
	}
	al = *I(p.Add(a, u(d)))
	am = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, al, am&2147483647)
	a = m.M
k:
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < an {
		goto l
	}
	ao = *I(p.Add(a, v(u(b))+16))
	ap = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, ao, ap&2147483647)
	a = m.M
l:
	m.G0 = b + 32
	return
a:
	ag = i(m.ExcTag)
	au = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ah = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < ah {
		goto m
	}
	ai = *I(p.Add(a, v(u(b))+16))
	aj = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, ai, aj&2147483647)
	a = m.M
m:
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(au)
		m.ExcPending = 1
	}
	return
e:
	r = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < s {
		goto n
	}
	t = *I(p.Add(a, u(c)))
	w = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, t, w&2147483647)
	a = m.M
n:
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	goto a
g:
	if g&4 == 0 {
		f = g
		goto o
	}
	C = Fn7953(m, b+16, 1533462, 8)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(l0))+44))
	f = E
o:
	if f&1 == 0 {
		goto p
	}
	F = Fn7953(m, b+16, 1530166, 6)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	O = Fn7953(m, b+16, 858591, 4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto h
p:
	if f&8 == 0 {
		goto q
	}
	H = Fn7953(m, b+16, 1530083, 11)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
q:
	if f&16 == 0 {
		goto b
	}
	L = Fn7953(m, b+16, 1530070, 12)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
i:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ac = i(m.ExcTag)
	at = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < ad {
		goto r
	}
	ae = *I(p.Add(a, u(d)))
	af = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, ae, af&2147483647)
	a = m.M
r:
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(at)
		m.ExcPending = 1
	}
	goto a
j:
	W = *I(p.Add(a, v(u(b))+16))
	X = *I(p.Add(a, v(u(b))+20))
	Fn7948(m, k, W, X)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		goto c
	}
	Z = i(m.ExcTag)
	as = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9058(m, e)
	a = m.M
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(as)
		m.ExcPending = 1
	}
	goto d
}
func Fn22376(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, f, K, e, L, N, O, P, Q, R, S, k, T, V, W, l i
	var X, Y, Z, n, aa, ab, ac, o, ad, ae, af, q, ag, ah, ai, r i
	var aj, ak, al, am, s, an, ao, d, ap, aq, ar, as, at, au, t, av i
	var aw, w, x, ax, ay, az, aA, y, aB, aC, aD, z, aE, aF, aG, A i
	var aH, aI, aJ, aK, C, aL, aM, c, D, g, aN, aO, aP, aQ, aR, aS i
	var E, F, aT i
	var aU, G j
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 1740, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	if K != 15 {
		goto e
	}
	*I(p.Add(a, v(u(l1))+36)) = 253
e:
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	L = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 1))) = b(L)
	N = *I(p.Add(a, u(l0)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 80, 4)))
	P = m.T0[O].(func(*base.Module, i, i) i)(m, l0, 512)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto f
	}
	R = Fn22377(m, l0, 358470, 3, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto b
	}
	k = *I(p.Add(a, u(l1)))
	T = Fn9478(m, k)
	a = m.M
	V = Fn22377(m, l0, k, T, e)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto b
	}
	l = *I(p.Add(a, v(u(l1))+4))
	X = Fn9478(m, l)
	a = m.M
	Y = Fn22377(m, l0, l, X, e)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto b
	}
	n = *I(p.Add(a, v(u(l1))+8))
	aa = Fn9478(m, n)
	a = m.M
	ab = Fn22377(m, l0, n, aa, e)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto b
	}
	o = *I(p.Add(a, v(u(l1))+12))
	ad = Fn9478(m, o)
	a = m.M
	ae = Fn22377(m, l0, o, ad, e)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto b
	}
	q = *I(p.Add(a, v(u(l1))+16))
	ag = Fn9478(m, q)
	a = m.M
	ah = Fn22377(m, l0, q, ag, e)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto b
	}
	r = *I(p.Add(a, v(u(l0))+16))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	ak = Fn28751(m, r, aj+12, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto g
	}
b:
	am = 0
	*B(p.Add(a, v(u(l0))+44)) = b(am)
	return 1
c:
	F = *I(p.Add(a, v(u(l0))+16))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = E - aT
	return 0
f:
	y = *I(p.Add(a, v(u(l1))+4))
	aB = Fn9478(m, y)
	a = m.M
	aC = Fn22377(m, l0, y, aB, e)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 0 {
		goto d
	}
	z = *I(p.Add(a, v(u(l1))+12))
	aE = Fn9478(m, z)
	a = m.M
	aF = Fn22377(m, l0, z, aE, e)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		goto d
	}
	A = *I(p.Add(a, v(u(l0))+16))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	aI = Fn28751(m, A, aH+10, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto h
	}
d:
	aK = 0
	*B(p.Add(a, v(u(l0))+44)) = b(aK)
	return 1
a:
	return 0
g:
	s = *I(p.Add(a, v(u(l0))+16))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	d = an + ao
	ap = 12
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(ap)
	if l2 == 15060140 {
		goto i
	}
	if f != 0 {
		goto j
	}
i:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 2))) = h(aq)
	ar = *I(p.Add(a, v(u(l1))+20))
	x = ar
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 4))) = x
	ax = *I(p.Add(a, v(u(l1))+36))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 7, 1))) = b(ax)
	ay = *I(p.Add(a, v(u(l1))+28))
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 2))) = h(ay)
	az = *I(p.Add(a, v(u(l1))+32))
	aA = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 2))) = h(aA)
	*B(p.Add(a, v(u(d))+10)) = b(az)
	E = d + 13
	goto c
j:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 2))) = h(as)
	at = *I(p.Add(a, v(u(l1))+20))
	au = *I(p.Add(a, v(u(l1))+36))
	if u(au+-249) < 4 {
		goto l
	}
	t = 88
m:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l2+t)), 0, 4)))
	aw = base.I32_div_u_s(at, av)
	aU = j(*U(p.Add(a, base.MemoryEA(m, v(u(f)), 88, 4))))
	G = base.I64_extend_i32_u(aw) * aU
	if base.I32_wrap_i64(j(v(G)>>32)) != 0 {
		goto n
	}
	w = base.I32_wrap_i64(G)
o:
	x = w
	goto k
l:
	t = 84
	goto m
n:
	w = -1
	goto o
h:
	C = *I(p.Add(a, v(u(l0))+16))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	c = aL + aM
	D = 3
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(D)
	g = *I(p.Add(a, v(u(l1))+20))
	aN = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))) = b(aN)
	*B(p.Add(a, v(u(c))+1)) = b(g)
	aO = i(u(g) >> 16)
	*B(p.Add(a, v(u(c))+3)) = b(aO)
	aP = i(u(g) >> 8)
	*B(p.Add(a, v(u(c))+2)) = b(aP)
	aQ = *I(p.Add(a, v(u(l1))+36))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 6, 1))) = b(D)
	*B(p.Add(a, v(u(c))+5)) = b(aQ)
	aR = *I(p.Add(a, v(u(l1))+28))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 7, 2))) = h(aR)
	aS = *I(p.Add(a, v(u(l1))+32))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 9, 1))) = b(aS)
	E = c + 10
	goto c
}
func Fn23080(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, W, c, X, C, Y, Z, aa, g, ab, b, ac, ad, ae, o, af i
	var D, ag, E, ah, ai, d, h, F, aj, q, G, ak, K, L, e, l i
	var al, z, am, an, r, ao, N, ap, O, aq, s, ar, P, as, Q, at i
	var au, av, R, t, aw, ax, ay, w, T, x, az, n, aA, U, A, aB i
	var aC, aD, aE, V, aF, f, aG, aH, aI, aJ i
	var aK j
	_, _, _ = af, ao, ar
	y = 0
	W = m.G0
	c = W - 32
	m.G0 = c
	X = 0
	C = *I(p.Add(a, base.MemoryEA(m, 0, 17902196, 4)))
	if C == X {
		f = y
		goto a
	}
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if Y == 0 {
		f = y
		goto a
	}
	if l2 != 4 {
		goto d
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	if Z != -1 {
		goto d
	}
	aa = i(*H(p.Add(a, v(u(l1))+29)))
	if aa&260 != 0 {
		f = y
		goto a
	}
d:
	g = *I(p.Add(a, k[8]))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	b = Fn9646(m, c+4, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = 1
	*J(p.Add(a, v(u(c))+16)) = 4
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	af = base.B2i32(o < 0)
	if o < 0 {
		goto j
	}
	D = b
k:
	ag = *I(p.Add(a, v(u(b))+4))
	if o < 0 {
		goto l
	}
	E = o
m:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4)))
	m.T0[ah].(func(*base.Module, i, i, i, i, i))(m, ad, D, E, c+24, c+16)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto e
	}
	d = *I(p.Add(a, v(u(g))+4))
	if d == 0 {
		goto f
	}
	h = *I(p.Add(a, v(u(c))+24))
	F = base.I32_popcnt(d)
	if 1 < u(F) {
		goto n
	}
	q = (d + -1) & h
g:
	G = 1
	ak = *I(p.Add(a, u(g)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(ak+q<<2)), 0, 4)))
	if K == 0 {
		t = G
		goto c
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if L == 0 {
		t = G
		goto c
	}
	e = L
o:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if l == h {
		goto p
	}
	if 1 < u(F) {
		goto q
	}
	z = l & (d + -1)
h:
	if z != q {
		goto f
	}
r:
	R = *I(p.Add(a, u(e)))
	if R != 0 {
		e = R
		goto o
	}
f:
	t = 1
c:
	aw = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < aw {
		goto s
	}
	ax = *I(p.Add(a, u(b)))
	ay = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, ax, ay&2147483647)
	a = m.M
s:
	w = 0
	if t == w {
		f = w
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4292, 4)))
	if T == 0 {
		f = w
		goto a
	}
	x = Fn290(m, T)
	a = m.M
	if x == 0 {
		n = x
		goto i
	}
	az = Fn5418(m, x)
	a = m.M
	if az != 0 {
		n = x
		goto i
	}
	n = 0
i:
	if n == 0 {
		f = w
		goto a
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	U = 0
	A = Fn5412(m, aA, U, U)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	if A == 0 {
		V = 0
		goto t
	}
	aC = *I(p.Add(a, k[9]))
	aD = Fn9471(m, aC, A)
	a = m.M
	Fn3734(m, A, 509583, 1633)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	V = base.B2i32(aD == 0)
t:
	Fn5659(m, n)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	f = V
a:
	m.G0 = c + 32
	return f
e:
	aG = i(m.ExcTag)
	aK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aH = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < aH {
		goto u
	}
	aI = *I(p.Add(a, u(b)))
	aJ = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, aI, aJ&2147483647)
	a = m.M
u:
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(aK)
		m.ExcPending = 1
	}
b:
	return 0
j:
	D = ae
	goto k
l:
	E = ag
	goto m
n:
	if u(h) < u(d) {
		q = h
		goto g
	}
	aj = base.I32_rem_u_s(h, d)
	q = aj
	goto g
p:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 19, 1))))
	ao = base.B2i32(r < 0)
	if r < 0 {
		goto v
	}
	N = e + 8
w:
	ap = *I(p.Add(a, v(u(e))+12))
	if r < 0 {
		goto x
	}
	O = r
y:
	aq = *I(p.Add(a, u(b)))
	s = i(*S(p.Add(a, v(u(b))+11)))
	ar = base.B2i32(s < 0)
	if s < 0 {
		goto z
	}
	P = b
A:
	as = *I(p.Add(a, v(u(b))+4))
	if s < 0 {
		goto B
	}
	Q = s
C:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	au = m.T0[at].(func(*base.Module, i, i, i, i, i) i)(m, am, N, O, P, Q)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto e
	}
	if au != 0 {
		goto r
	}
	t = 0
	goto c
q:
	if u(l) < u(d) {
		z = l
		goto h
	}
	al = base.I32_rem_u_s(l, d)
	z = al
	goto h
v:
	N = an
	goto w
x:
	O = ap
	goto y
z:
	P = aq
	goto A
B:
	Q = as
	goto C
	goto b
}
func Fn23832(m *base.Module, l0 int32) int32 {
	a := m.M
	var aa, c, F, ab, G, ac, ad, h, l, ae, af, H, ag, K, ah, e i
	var ai, aj, ak, L, al, N, am, an, O, b, ao, ap, n, P, aq, o i
	var Q, d, R, q, ar, as, at, S, f, au, r, s, av, aw, t, T i
	var g, V, w, W, x, ax, y, z, ay, A, C, az, aA, aB, aC, aD i
	var X, Y, aE, aF, aG, aH, D, aI i
	var E, Z, aJ, aK j
	_, _, _, _, _, _, _ = ad, ag, an, az, aC, aG, aI
	aa = m.G0
	c = aa - 32
	m.G0 = c
	F = 17902492
	ab = i(*B(p.Add(a, base.MemoryEA(m, 17902492, 0, 1))))
	if ab&15 != 0 {
		goto i
	}
	G = 0
	ac = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, F, i(4), 4))), base.Ui32(G), base.Ui32(i(10))))
	if ac == G {
		goto j
	}
i:
	ad = Fn9547(m, F, 0)
	a = m.M
j:
	h = 1
	l = 0
	base.AtomicStore32_8(m, l, i(17902488), h)
	ae = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(17902484), 4)))))
	if ae == l {
		D = h
		goto b
	}
	af = m.G1
	H = 6001
k:
	ag = Fn9550(m, 17902492)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = 10000000
	K = 16
	ah = m.G0
	e = ah - K
	m.G0 = e
	E = *J(p.Add(a, base.MemoryEA(m, v(u(c+K)), 0, 8)))
	if E < 1 {
		goto d
	}
	Z = base.I64_div_u_s(E, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = Z
	aJ = Z*3294967296 + E
	*U(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = u(aJ)
	ai = m.G1
l:
	aj = Fn9094(m, e, e)
	a = m.M
	if aj != -1 {
		goto d
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(ai+28)), 0, 4)))
	if ak == 27 {
		goto l
	}
d:
	m.G0 = e + 16
	L = 17902492
	al = i(*B(p.Add(a, k[10])))
	if al&15 != 0 {
		goto m
	}
	N = 0
	am = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, L, i(4), 4))), base.Ui32(N), base.Ui32(i(10))))
	if am == N {
		goto n
	}
m:
	an = Fn9547(m, L, 0)
	a = m.M
n:
	O = H + -1
	if O != 0 {
		goto o
	}
	b = Fn9626(m, c+16)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	n = 0
	P = Fn64572(m, ap, 65536, n, n)
	a = m.M
	if P == n {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = 3
p:
	aq = *I(p.Add(a, u(b)))
	o = 0
	Q = Fn64572(m, aq, 2, o, o)
	a = m.M
	if Q == o {
		goto q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = 13272
q:
	d = 0
r:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[11]))), 0, 1))))
	if R == 47 {
		goto e
	}
	if R == 92 {
		goto e
	}
	d = d + -1
	goto r
b:
	aI = Fn9550(m, 17902492)
	a = m.M
	m.G0 = c + 32
	return D
f:
	D = 0
	goto b
s:
	aG = Fn9629(m, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto f
o:
	if l0 != 0 {
		Y = l0
		goto t
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(af+384)), 0, 4)))
	if X == 0 {
		goto u
	}
	Y = X
t:
	aE = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, Y, i(6288), 4)))))
	if aE != 0 {
		goto f
	}
u:
	aF = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17902484), 4)))))
	if aF != 0 {
		H = O
		goto k
	}
	D = h
	goto b
a:
	return 0
e:
	q = 0
	if d != -5 {
		f = q
		goto c
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[12]))), 0, 1))))
	if ar != 112 {
		f = q
		goto c
	}
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[13]))), 0, 1))))
	if as != 108 {
		f = q
		goto c
	}
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[14]))), 0, 1))))
	if at == 95 {
		goto v
	}
	S = 0
w:
	f = S
c:
	if f == 0 {
		goto g
	}
	au = *I(p.Add(a, u(b)))
	r = 0
	s = Fn64572(m, au, 512, r, r)
	a = m.M
	if s == r {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = f
	av = Fn9478(m, f)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4))) = av
g:
	aw = *I(p.Add(a, u(b)))
	t = 0
	T = Fn64572(m, aw, 128, t, t)
	a = m.M
	if T == t {
		goto x
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8))) = 447
x:
	g = 33
y:
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[15]))), 0, 1))))
	if V == 47 {
		goto h
	}
	if V == 92 {
		goto h
	}
	w = -1
	W = g + w
	if W != w {
		g = W
		goto y
	}
	x = w
z:
	ax = *I(p.Add(a, u(b)))
	y = 0
	z = Fn64572(m, ax, 64, y, y)
	a = m.M
	if z == y {
		goto A
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))) = 32 - x
	*I(p.Add(a, u(z))) = x + 508735
A:
	ay = *I(p.Add(a, u(b)))
	A = 0
	C = Fn64572(m, ay, 256, A, A)
	a = m.M
	if C == A {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = 18
	*I(p.Add(a, u(C))) = 275393
B:
	*I(p.Add(a, u(c))) = 1414701
	az = Fn9627(m, b, 13272, c)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto C
	}
	goto s
v:
	S = 305676
	goto w
C:
	aB = i(m.ExcTag)
	aK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aC = Fn9629(m, b)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(aK)
		m.ExcPending = 1
	}
	goto a
h:
	x = g
	goto z
}
func Fn23996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var ah, c, w, k, o, d, ai, aj, F, G, ak, al, am, e, K, an i
	var ao, ap, x, y, l, q, f, aq, ar, L, N, as, at, au, g, O i
	var av, aw, ax, z, P, ay, Q, az, A, C, aA, aB, R, aC, S, aD i
	var aE, aF, aG, n, T, aH, aI, U, aJ, V, aK, r, aL, aM, aN, aO i
	var aP, s, aQ, aR, aS, aT, W, aU, aV, aW, X, Y, aX, aY, aZ, a0 i
	var a1, a2, a3, Z, a4, a5, a6, a7, D, aa, h, a8, a9, ab, ba, bb i
	var bc, t, bd, be, ac, bf, bg, bh, bi, bj, E i
	var ad, ae, af, ag j
	ah = m.G0
	c = ah - 48
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l3
	w = c + 32
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	ad = 32
	ae = base.I64_extend_i32_u(k)
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8))) = base.I64_extend_i32_u(o)<<(uint(ad)%64) | ae
	d = *I(p.Add(a, v(u(k))+4))
	*J(p.Add(a, u(w))) = base.I64_extend_i32_u(d)<<(uint(ad)%64) | ae
	if d == o {
		goto e
	}
	ai = *I(p.Add(a, u(k)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	F = 2
	G = ai + aj<<(uint(F)%32)
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(d)>>6)&67108860)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak+d&255<<(uint(F)%32))), 0, 4)))
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 109, 1))))
	if am != 1 {
		x = d
		goto c
	}
	e = d + 1
j:
	if o == e {
		goto k
	}
	K = 1
	an = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(e)>>6)&67108860)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an+e&255<<2)), 0, 4)))
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 109, 1))))
	if ap != K {
		goto l
	}
	e = e + K
	goto j
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l2
	y = c + 12
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	af = 32
	ag = base.I64_extend_i32_u(l)
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8))) = base.I64_extend_i32_u(q)<<(uint(af)%64) | ag
	f = *I(p.Add(a, v(u(l))+4))
	*J(p.Add(a, u(y))) = base.I64_extend_i32_u(f)<<(uint(af)%64) | ag
	if f == q {
		goto f
	}
	aq = *I(p.Add(a, u(l)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	L = 2
	N = aq + ar<<(uint(L)%32)
	as = *I(p.Add(a, base.MemoryEA(m, v(u(N+i(u(f)>>6)&67108860)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as+f&255<<(uint(L)%32))), 0, 4)))
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(at)), 109, 1))))
	if au != 1 {
		z = f
		goto d
	}
	g = f + 1
n:
	if q == g {
		goto o
	}
	O = 1
	av = *I(p.Add(a, base.MemoryEA(m, v(u(N+i(u(g)>>6)&67108860)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av+g&255<<2)), 0, 4)))
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 109, 1))))
	if ax != O {
		goto p
	}
	g = g + O
	goto n
e:
	goto m
c:
	*I(p.Add(a, v(u(w))+4)) = x
	goto e
l:
	x = e + 0
	goto c
k:
	x = o
	goto c
q:
	P = *I(p.Add(a, v(u(c))+16))
	ay = *I(p.Add(a, v(u(c))+28))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 8, 4)))
	if P == Q {
		goto g
	}
	az = *I(p.Add(a, v(u(c))+12))
	A = az
	C = P
r:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 20, 4)))
	R = 2
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aA+aB<<(uint(R)%32)+i(u(C)>>6)&67108860)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(aC+C&255<<(uint(R)%32))), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 556, 4)))
	aF = m.T0[aE].(func(*base.Module, i) i)(m, S)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 156, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 20, 4)))
	U = aH + aI<<2
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	V = *I(p.Add(a, v(u(c))+36))
s:
	aK = *I(p.Add(a, v(u(c))+36))
	r = aK + 1
	*I(p.Add(a, v(u(c))+36)) = r
	if r == aJ {
		goto t
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(U+i(u(r)>>6)&67108860)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL+r&255<<2)), 0, 4)))
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(aM)), 109, 1))))
	if aN != 0 {
		goto s
	}
t:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(U+i(u(V)>>6)&67108860)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO+V&255<<2)), 0, 4)))
	s = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 104, 2))))
	if l4 == 0 {
		goto u
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(aQ+i(u(s)>>3))), 0, 1))))
	if i(u(aR)>>(uint(s&7)%32))&1 == 0 {
		goto b
	}
u:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 364, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4)))
	W = aT + i(u(s)>>3)
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	aV = i(j(aU) | j(i(1)<<(uint(s&7)%32)))
	*B(p.Add(a, u(W))) = b(aV)
	if l5 == 0 {
		goto v
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	X = i(*H(p.Add(a, v(u(n))+104)))
	Y = aW + i(u(X)>>3)
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
	aY = i(j(aX) | j(i(1)<<(uint(X&7)%32)))
	*B(p.Add(a, u(Y))) = b(aY)
v:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 132, 4)))
	if aZ != 0 {
		goto b
	}
	if l6 == 0 {
		goto h
	}
	a0 = *I(p.Add(a, v(u(l1))+168))
	if n != a0 {
		goto h
	}
	a1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1701, 1))) = b(a1)
h:
	a2 = Fn13080(m, aP, n, 0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if -1 < a2 {
		goto w
	}
	Z = 0
	Fn52178(m, 1105, Z, Z)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
x:
	E = 1
i:
	m.G0 = c + 48
	return E
f:
	goto q
d:
	*I(p.Add(a, v(u(y))+4)) = z
	goto f
p:
	z = g + 0
	goto d
o:
	z = q
	goto d
g:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 176, 4)))
	if bd == 0 {
		goto y
	}
	if l4 != 0 {
		ac = l4
		goto z
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 344, 4)))
	ac = be
z:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 364, 4)))
	bg = Fn28182(m, l1, ac, 0, bf)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg != 0 {
		E = 1
		goto i
	}
y:
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 72, 4)))
	E = base.B2i32(bj == 3)
	goto i
a:
	return 0
b:
	a7 = *I(p.Add(a, v(u(c))+16))
	D = *I(p.Add(a, v(u(c))+12))
	aa = *I(p.Add(a, v(u(c))+24))
	h = a7 + 1
A:
	if aa == h {
		t = aa
		goto B
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 20, 4)))
	ab = 2
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a8+a9<<(uint(ab)%32)+i(u(h)>>6)&67108860)), 0, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba+h&255<<(uint(ab)%32))), 0, 4)))
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(bb)), 109, 1))))
	if bc != 0 {
		h = h + 1
		goto A
	}
	t = h + 0
B:
	*I(p.Add(a, v(u(c))+16)) = t
	if t != Q {
		A = D
		C = t
		goto r
	}
	goto g
w:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 72, 4)))
	if a6 == 3 {
		goto x
	}
	goto b
	goto b
}
func Fn25284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var G, g, ag, ah, H, K, L, ai, r, N, aj, O, P, Q, ak, s i
	var R, al, S, T, U, V, am, t, W, an, X, ao, n, ap, w, aq i
	var ar, as, c, x, at, au, av, aw, o, ax, y, ay, az, aA, e, q i
	var aB, aC, aD, h, aE, aF, Y, aG i
	var z, k, Z, A, C, l, aa, E j
	var ab, aH, ac, aI, ad, ae, af d
	var aJ f
	G = m.G0
	if l2 == 0 {
		goto e
	}
	g = l2
f:
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))))
	ah = ag&254 | l5
	*B(p.Add(a, v(u(g))+2)) = b(ah)
	H = i(*B(p.Add(a, u(g))))
	if H == 14 {
		goto g
	}
	switch H + -13 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
a:
	h = l2
b:
	if l4 == 0 {
		goto j
	}
	ab = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 56, 8))) = ab
	aH = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 8)))
	aJ = *F(p.Add(a, base.MemoryEA(m, v(u(l4)), 16, 4)))
	ac = base.F64_mul(ab, base.F64_promote_f32(aJ))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(aE)), 97, 1))))
	if aF != 0 {
		goto k
	}
	Y = 8988
l:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l0+Y)), 8, 4)))
	aI = *D(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 8)))
	ad = base.F64_add(aH, base.F64_mul(ac, aI))
	ae = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 24, 8)))
	if base.F64_le(ae, d(0)) != 0 {
		af = ad
		goto m
	}
	af = base.F64_div(base.F64_mul(ac, ad), ae)
m:
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 64, 8))) = af
j:
	return h
e:
	if l3 == 0 {
		goto c
	}
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 1070, 1))))
	if ao != 1 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	w = *I(p.Add(a, v(u(n))+4))
	if u(ap-w) < 136 {
		goto n
	}
	*I(p.Add(a, v(u(n))+4)) = w + 136
	c = w
o:
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(x)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4))) = x
	z = -4436860832214679552
	*J(p.Add(a, v(u(c))+88)) = z
	k = 0
	*J(p.Add(a, v(u(c))+80)) = k
	*J(p.Add(a, v(u(c))+72)) = z
	*J(p.Add(a, v(u(c))+64)) = z
	Z = -4616189618054758400
	*J(p.Add(a, v(u(c))+56)) = Z
	*I(p.Add(a, v(u(c))+48)) = x
	*J(p.Add(a, v(u(c))+40)) = k
	A = 1
	*J(p.Add(a, v(u(c))+32)) = A
	*J(p.Add(a, v(u(c))+24)) = A
	*J(p.Add(a, v(u(c))+16)) = Z
	*J(p.Add(a, v(u(c))+4)) = k
	at = 255
	*B(p.Add(a, v(u(c))+3)) = b(at)
	*J(p.Add(a, v(u(c))+96)) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(c+102)), 0, 8))) = k
	au = i(*B(p.Add(a, v(u(c))+2)))
	*I(p.Add(a, v(u(c))+96)) = l1
	av = 11
	*B(p.Add(a, u(c))) = b(av)
	aw = au&252 | l5
	*B(p.Add(a, v(u(c))+2)) = b(aw)
	h = c
	goto b
i:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 100, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4)))
	if V == 0 {
		goto a
	}
	am = *I(p.Add(a, v(u(U))+4))
	t = am
	W = V << 2
p:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	Fn25286(m, an, l5)
	a = m.M
	X = W + -4
	if X != 0 {
		t = t + 4
		W = X
		goto p
	}
	goto a
g:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 100, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	if Q == 0 {
		goto q
	}
	ak = *I(p.Add(a, v(u(P))+4))
	s = ak
	R = Q << 2
r:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	Fn25286(m, al, l5)
	a = m.M
	S = R + -4
	if S != 0 {
		s = s + 4
		R = S
		goto r
	}
q:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 104, 4)))
	if T != 0 {
		g = T
		goto f
	}
	goto a
h:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 104, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	if L == 0 {
		goto a
	}
	ai = *I(p.Add(a, v(u(K))+4))
	r = ai
	N = L << 2
s:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	Fn25286(m, aj, l5)
	a = m.M
	O = N + -4
	if O != 0 {
		r = r + 4
		N = O
		goto s
	}
	goto a
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	y = *I(p.Add(a, v(u(o))+4))
	if u(ax-y) < 136 {
		goto t
	}
	*I(p.Add(a, v(u(o))+4)) = y + 136
	e = y
u:
	q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))) = b(q)
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 4))) = q
	C = -4436860832214679552
	*J(p.Add(a, v(u(e))+88)) = C
	l = 0
	*J(p.Add(a, v(u(e))+80)) = l
	*J(p.Add(a, v(u(e))+72)) = C
	*J(p.Add(a, v(u(e))+64)) = C
	aa = -4616189618054758400
	*J(p.Add(a, v(u(e))+56)) = aa
	*I(p.Add(a, v(u(e))+48)) = q
	*J(p.Add(a, v(u(e))+40)) = l
	E = 1
	*J(p.Add(a, v(u(e))+32)) = E
	*J(p.Add(a, v(u(e))+24)) = E
	*J(p.Add(a, v(u(e))+16)) = aa
	*J(p.Add(a, v(u(e))+4)) = l
	aB = 255
	*B(p.Add(a, v(u(e))+3)) = b(aB)
	*J(p.Add(a, v(u(e))+96)) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 120, 8))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(e+102)), 0, 8))) = l
	aC = i(*B(p.Add(a, v(u(e))+2)))
	*I(p.Add(a, v(u(e))+96)) = l1
	*B(p.Add(a, u(e))) = b(q)
	aD = aC&252 | l5
	*B(p.Add(a, v(u(e))+2)) = b(aD)
	h = e
	goto b
n:
	aq = Fn52150(m, n, 136)
	a = m.M
	ar = m.ExcPending
	if ar == 0 {
		c = aq
		goto o
	}
	m.ExcPending = 0
	m.G0 = G
	Fn8954(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
t:
	ay = Fn52150(m, o, 136)
	a = m.M
	az = m.ExcPending
	if az == 0 {
		e = ay
		goto u
	}
	m.ExcPending = 0
	m.G0 = G
	Fn8954(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Y = 9000
	goto l
}
func Fn27032(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, c, F, G, H, K, n, L, N, O, P, o, Q, q, d, f i
	var r, s, R, S, T, U, t, V, W, X, Y, w, Z, aa, ab, ac i
	var ad, ae, af, ag, x, y, ah, g, h, ai, aj, k, ak, al, am, an i
	var ao, z, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, A, aB i
	var aC, C, aD, l, aE, D, aF, e i
	var aG, aH, aI j
	_, _ = aG, aH
	E = m.G0
	c = E - 576
	m.G0 = c
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	if F != 0 {
		goto g
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	H = Fn27030(m, G, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+44)) = H
g:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 108, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 36, 4)))
	O = m.T0[N].(func(*base.Module, i, i, i, i) i)(m, n, 44, c+572, c+576)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l1))+44))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if Q == 0 {
		goto f
	}
	q = 0
	d = q
	f = o
	r = q
h:
	s = *I(p.Add(a, v(u(l1))+60))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+d)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T+d)), 0, 4)))
	t = 0
	V = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 112, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 36, 4)))
	X = m.T0[W].(func(*base.Module, i, i, i, i, i, i, i) i)(m, s, S, U, c+572, O, t, t)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto i
	}
	w = *I(p.Add(a, v(u(l1))+44))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z+d)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab+d)), 0, 4)))
	ad = *I(p.Add(a, v(u(l1))+60))
	ae = Fn25226(m, c+56, 512, aa, ac, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = 93010
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 568, 4))) = ae
	*I(p.Add(a, v(u(c))+36)) = c + 56
	Fn52178(m, 1367, 0, c+32)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	e = 1
c:
	m.G0 = c + 576
	return e
a:
	return 0
f:
	g = *I(p.Add(a, v(u(l1))+24))
	if g == 0 {
		goto d
	}
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 47, 1))) = b(h)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 1))) = b(h)
	*I(p.Add(a, v(u(c))+68)) = h
	*I(p.Add(a, v(u(c))+64)) = 15060140
	*J(p.Add(a, v(u(c))+56)) = 0
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 144, 4)))
	k = m.T0[aj].(func(*base.Module, i, i) i)(m, g, c+56)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	if k != 0 {
		goto j
	}
	al = i(*B(p.Add(a, v(u(l1))+36)))
	if al&1 == 0 {
		goto k
	}
	am = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(c))+16)) = am
	Fn52178(m, 1067, 0, c+16)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
l:
	l = 1
	aE = i(*B(p.Add(a, v(u(c))+72)))
	if aE != l {
		e = l
		goto c
	}
	D = 0
	*I(p.Add(a, v(u(c))+68)) = D
	*B(p.Add(a, v(u(c))+72)) = b(D)
	aF = *I(p.Add(a, v(u(c))+56))
	Fn9058(m, aF)
	a = m.M
	e = l
	goto c
i:
	x = r + 1
	y = *I(p.Add(a, v(u(l1))+44))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if u(x) < u(ah) {
		d = d + 4
		f = y
		r = x
		goto h
	}
	goto f
d:
	e = 0
	goto c
m:
	aC = i(*B(p.Add(a, v(u(c))+72)))
	if aC != 1 {
		goto d
	}
	C = 0
	*I(p.Add(a, v(u(c))+68)) = C
	*B(p.Add(a, v(u(c))+72)) = b(C)
	aD = *I(p.Add(a, v(u(c))+56))
	Fn9058(m, aD)
	a = m.M
	goto d
b:
	az = i(m.ExcTag)
	aI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 1))))
	if aA != 1 {
		goto n
	}
	A = 0
	*I(p.Add(a, v(u(c))+68)) = A
	*B(p.Add(a, v(u(c))+72)) = b(A)
	aB = *I(p.Add(a, v(u(c))+56))
	Fn9058(m, aB)
	a = m.M
n:
	{
		m.ExcTag = u(az)
		m.ExcVals[0] = v(aI)
		m.ExcPending = 1
	}
	goto a
e:
	aw = i(*B(p.Add(a, v(u(c))+47)))
	if aw != 1 {
		goto m
	}
	ax = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(c))) = ax
	Fn52178(m, 1067, 0, c)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	goto l
j:
	ar = *I(p.Add(a, v(u(l1))+44))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	au = *I(p.Add(a, v(u(l1))+60))
	aH = Fn27602(m, ar, as, at, au, c+52, c+48, c+47)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	goto e
k:
	ao = *I(p.Add(a, v(u(l1))+44))
	z = 0
	ap = *I(p.Add(a, v(u(l1))+60))
	aG = Fn27602(m, ao, z, z, ap, c+52, c+48, c+47)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn27462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) int32 {
	a := m.M
	var f, r, e, g, s, t, w, x, y, b, h, z, A, C, D, E i
	var F, G, H, K, L, k, N, l, O, P, Q, c, R, S, T, U i
	var V, n, W, X, Y, Z, aa, ab, o i
	var d, ac, ad, q j
	f = m.G0
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	e = *I(p.Add(a, v(u(l1))+4))
	g = r - e
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 96, 1))))
	if t != 1 {
		goto c
	}
	if u(g) < 144 {
		goto d
	}
	*I(p.Add(a, v(u(l1))+4)) = e + 144
	b = e
e:
	if b == 0 {
		goto a
	}
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = d
	h = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 4))) = h
	*I(p.Add(a, v(u(b))+8)) = 9957064
	*I(p.Add(a, u(b))) = 10821420
	*I(p.Add(a, v(u(b))+4)) = l0
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, u(l2))) = h
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l8)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4))) = l0
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = D
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 4))) = C
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l10)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 4))) = F
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 116, 4))) = E
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 8)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4)))
	L = *I(p.Add(a, u(l8)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l8)), 8, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l9)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 120, 8))) = d
	*I(p.Add(a, v(u(b))+72)) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(b+128)), 0, 8))) = d
	*I(p.Add(a, v(u(b))+108)) = N
	*I(p.Add(a, v(u(b))+104)) = k
	if k != 0 {
		goto f
	}
	l = b + 96
g:
	*I(p.Add(a, v(u(b))+100)) = l
	*I(p.Add(a, v(u(b))+96)) = L
	*I(p.Add(a, v(u(b))+92)) = K
	*I(p.Add(a, v(u(b))+88)) = H
	*I(p.Add(a, v(u(b))+84)) = G
	*I(p.Add(a, v(u(b))+64)) = 10821084
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 8))) = ac
	return b
a:
	return 0
c:
	if u(g) < 80 {
		goto h
	}
	*I(p.Add(a, v(u(l1))+4)) = e + 80
	c = e
i:
	if c == 0 {
		goto a
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, u(l2))) = 0
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 8)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l8)), 4, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l10)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l9)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l8)), 8, 4)))
	W = *I(p.Add(a, u(l8)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = q
	*I(p.Add(a, v(u(c))+16)) = ab
	*I(p.Add(a, v(u(c))+12)) = aa
	*I(p.Add(a, v(u(c))+20)) = Z
	*I(p.Add(a, v(u(c))+24)) = Y
	*I(p.Add(a, v(u(c))+28)) = X
	*I(p.Add(a, v(u(c))+32)) = W
	*I(p.Add(a, v(u(c))+40)) = n
	*I(p.Add(a, v(u(c))+44)) = V
	*I(p.Add(a, v(u(c))+52)) = U
	*I(p.Add(a, v(u(c))+48)) = T
	*I(p.Add(a, v(u(c))+4)) = l0
	*I(p.Add(a, v(u(c))+8)) = R
	*I(p.Add(a, u(c))) = 10821084
	if n != 0 {
		goto j
	}
	o = c + 32
k:
	*I(p.Add(a, v(u(c))+36)) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8))) = ad
	return c
d:
	w = Fn52150(m, l1, 144)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		b = w
		goto e
	}
	m.ExcPending = 0
	m.G0 = f
	Fn8954(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
f:
	l = A
	goto g
h:
	O = Fn52150(m, l1, 80)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		c = O
		goto i
	}
	m.ExcPending = 0
	m.G0 = f
	Fn8954(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	o = S
	goto k
}
func Fn27488(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, ad, c, ae, z, A, af, ag, ah, ai, aj, ak, al, C, D, E i
	var am, an, q, F, ao, ap, aq, G, ar, as, H, K, at, au, d, av i
	var L, aw, ax, ay, az, aA, aB, N, aC, aD, aE, aF, aG, O, r, s i
	var l, n, e, aH, aI, P, Q, aJ, aK, aL, f, R, aM, aN, aO, t i
	var S, aP, T, aQ, w, x, aR, aS, U, aT, V, aU, aV, W, aW, aX i
	var aY, y, X, g, aZ, a0, Y, a1, a2, a3, o, Z, a4, a5, h i
	var aa, ab j
	_ = ac
	ac = 0
	ad = m.G0
	c = ad - 48
	m.G0 = c
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 68, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	af = *I(p.Add(a, k[16]))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 112, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 32, 4)))
	aj = m.T0[ai].(func(*base.Module, i, i, i) i)(m, A, af, ag)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		goto d
	}
	al = *I(p.Add(a, v(u(l2))+12))
	C = l2 + 452
	D = l2 + 456
	E = 0
	am = Fn15060(m, l0, 2097152, al, C, D, E, E)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		h = 1
		goto b
	}
	q = 1
	F = 0
	ao = Fn15134(m, l0, 2097152, l2, F, q, F)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		h = q
		goto b
	}
	if l3 == 0 {
		goto d
	}
	aq = *I(p.Add(a, v(u(l2))+12))
	G = 0
	ar = Fn15060(m, l0, 32, aq, C, D, G, G)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		h = q
		goto b
	}
	H = 1
	K = 0
	at = Fn15134(m, l0, 32, l2, K, H, K)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		h = H
		goto b
	}
d:
	if l1 == 0 {
		goto h
	}
	d = l1
i:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 4)))
	L = 0
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 172, 4)))
	if base.B2i32(av != L)&base.B2i32(aw == L) != 0 {
		goto e
	}
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1070, 1))))
	if ax&1 != 0 {
		goto e
	}
	ay = *I(p.Add(a, v(u(d))+120))
	if ay == 0 {
		goto j
	}
e:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 452, 4)))
	*I(p.Add(a, v(u(d))+452)) = az | 1
k:
	O = *I(p.Add(a, v(u(d))+4))
	if O != 0 {
		d = O
		goto i
	}
h:
	if z == 0 {
		goto f
	}
	r = z
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = r + 32
	s = c + 28
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c+44)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	aa = 32
	ab = base.I64_extend_i32_u(l)
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8))) = base.I64_extend_i32_u(n)<<(uint(aa)%64) | ab
	e = *I(p.Add(a, v(u(l))+4))
	*J(p.Add(a, u(s))) = base.I64_extend_i32_u(e)<<(uint(aa)%64) | ab
	if e == n {
		goto g
	}
	aH = *I(p.Add(a, u(l)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	P = 2
	Q = aH + aI<<(uint(P)%32)
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(Q+i(u(e)>>6)&67108860)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ+e&255<<(uint(P)%32))), 0, 4)))
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 109, 1))))
	if aL != 1 {
		t = e
		goto c
	}
	f = e + 1
m:
	if n == f {
		goto n
	}
	R = 1
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(Q+i(u(f)>>6)&67108860)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM+f&255<<2)), 0, 4)))
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(aN)), 109, 1))))
	if aO != R {
		goto o
	}
	f = f + R
	goto m
b:
	m.G0 = c + 48
	return h
a:
	return 0
j:
	aA = Fn15148(m, l0, 15, d)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		goto p
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4260, 4)))
	aC = *I(p.Add(a, v(u(d))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = aC
	*I(p.Add(a, u(c))) = 752849
	*I(p.Add(a, v(u(c))+8)) = N + 564
	*I(p.Add(a, v(u(c))+4)) = N + 100
	Fn52178(m, 1142, 0, c)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	h = 1
	goto b
p:
	aE = *I(p.Add(a, v(u(d))+12))
	aF = *I(p.Add(a, v(u(d))+16))
	Fn15237(m, l0, d+444, aE, aF)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto k
f:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 72, 4)))
	h = base.B2i32(a5 == 3)
	goto b
q:
	S = *I(p.Add(a, v(u(c))+32))
	aP = *I(p.Add(a, v(u(c))+44))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 8, 4)))
	if S == T {
		goto r
	}
	aQ = *I(p.Add(a, v(u(c))+28))
	w = aQ
	x = S
s:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 20, 4)))
	U = 2
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aR+aS<<(uint(U)%32)+i(u(x)>>6)&67108860)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(aT+x&255<<(uint(U)%32))), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 556, 4)))
	W = m.T0[aV].(func(*base.Module, i) i)(m, V)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if W == 0 {
		goto t
	}
	aX = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(W)), 208, 1))) = b(aX)
t:
	aY = *I(p.Add(a, v(u(c))+32))
	y = *I(p.Add(a, v(u(c))+28))
	X = *I(p.Add(a, v(u(c))+40))
	g = aY + 1
u:
	if X == g {
		o = X
		goto v
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 20, 4)))
	Y = 2
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ+a0<<(uint(Y)%32)+i(u(g)>>6)&67108860)), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1+g&255<<(uint(Y)%32))), 0, 4)))
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a2)), 109, 1))))
	if a3 != 0 {
		g = g + 1
		goto u
	}
	o = g + 0
v:
	*I(p.Add(a, v(u(c))+32)) = o
	if o != T {
		w = y
		x = o
		goto s
	}
r:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 520, 4)))
	if Z != 0 {
		r = Z
		goto l
	}
	goto f
g:
	goto q
c:
	*I(p.Add(a, v(u(s))+4)) = t
	goto g
o:
	t = f + 0
	goto c
n:
	t = n
	goto c
}
func Fn28699(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, y, K, c, z, L, al, A, r, am, C, D, e, N, O, an i
	var ao, ap, aq, ar, as, at, au, av, aw, P, Q, g, s, R, ax, T i
	var ay, az, aA, V, E, aB, aC, l, F, W, aD, G, aE, X, t, Y i
	var Z, aa, d, ab, aF, aG, w, aH, n, ac, ad, aI, aJ, x, aK, o i
	var ae, af, ag, ah, q, ai, J, aL, aM, aN, aO, aP, aQ, aR, aS, aj i
	var aT, ak j
	_, _, _, _, _, _, _, _ = aq, ar, au, aw, aH, aK, aP, aQ
	f = l2
	y = 0
	K = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 696, 4)))
	if z&1048576 == y {
		A = y
		goto c
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 844, 4)))
	if L == 0 {
		A = y
		goto c
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 24, 4)))
	A = al
c:
	r = K - (f+A+507)&-16
	m.G0 = r
	am = *I(p.Add(a, v(u(c))+616))
	C = 96
	D = am
	e = r
e:
	if C == 0 {
		goto f
	}
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(N)
	O = 1
	if N != 0 {
		C = C + -1
		D = D + O
		e = e + O
		goto e
	}
g:
	if f != 0 {
		goto h
	}
	ao = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))) = b(ao)
d:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if P != 0 {
		goto i
	}
	Q = 9359917
j:
	g = -192
k:
	s = e + f + g
	if g == 0 {
		goto l
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q+g+192)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(s+194)), 0, 1))) = b(R)
	if R != 0 {
		g = g + 1
		goto k
	}
m:
	T = s + 195
	if z&512 == 0 {
		V = z
		E = T
		goto n
	}
	ay = *I(p.Add(a, v(u(c))+644))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	*H(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 2))) = h(az)
	aA = *I(p.Add(a, v(u(c))+696))
	V = aA
	E = s + 197
n:
	if V&524288 == 0 {
		G = E
		goto o
	}
	aB = *I(p.Add(a, v(u(l0))+24))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 8, 4)))
	l = 0
p:
	F = E + l
	if l == 192 {
		goto q
	}
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC+l)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))) = b(W)
	if W != 0 {
		l = l + 1
		goto p
	}
r:
	G = F + 1
o:
	aE = i(*B(p.Add(a, v(u(c))+698)))
	if aE&16 == 0 {
		q = G
		goto a
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 844, 4)))
	if X != 0 {
		goto s
	}
	ak = 0
t:
	t = Fn52250(m, G, ak)
	a = m.M
	Y = *I(p.Add(a, v(u(c))+844))
	if Y == 0 {
		q = t
		goto a
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 16, 4)))
	if Z == 0 {
		q = t
		goto a
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 4)))
	if aa == 0 {
		q = t
		goto a
	}
	d = aa
	ab = t
u:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 19, 1))))
	aH = base.B2i32(w < 0)
	if w < 0 {
		goto v
	}
	n = w
w:
	ac = Fn52250(m, ab, base.I64_extend_i32_u(n))
	a = m.M
	if n == 0 {
		goto x
	}
	if w < 0 {
		goto y
	}
	ad = d + 8
z:
	base.MemoryCopy(m, ac, ad, n)
x:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 31, 1))))
	aK = base.B2i32(x < 0)
	if x < 0 {
		goto A
	}
	o = x
B:
	ae = Fn52250(m, ac+n, base.I64_extend_i32_u(o))
	a = m.M
	if o == 0 {
		goto C
	}
	if x < 0 {
		goto D
	}
	af = d + 20
E:
	base.MemoryCopy(m, ae, af, o)
C:
	ag = ae + o
	ah = *I(p.Add(a, u(d)))
	if ah != 0 {
		d = ah
		ab = ag
		goto u
	}
	q = ag
a:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 884, 4)))
	if ai == 0 {
		goto F
	}
	J = 0
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	aM = m.T0[aL].(func(*base.Module, i, i, i, i, i, i, i, i) i)(m, c, 17, J, J, r, q-r, 1, J)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto G
	}
	aj = aM
H:
	m.G0 = K
	return aj
f:
	an = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(an)
	goto g
b:
	aj = 1
	goto H
h:
	if f < 256 {
		goto I
	}
	if c == 0 {
		goto J
	}
	*I(p.Add(a, v(u(c))+80)) = 2027
	ap = *I(p.Add(a, base.MemoryEA(m, 0, 14841932, 4)))
	aq = Fn9465(m, c+85, ap)
	a = m.M
	ar = 0
	as = i(*H(p.Add(a, k[17])))
	*H(p.Add(a, base.MemoryEA(m, v(u(c+601)), 0, 2))) = h(as)
	at = *I(p.Add(a, k[18]))
	*I(p.Add(a, v(u(c))+597)) = at
	goto b
I:
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))) = b(f)
	if f == 0 {
		goto d
	}
	base.MemoryCopy(m, e+2, l1, f)
	goto d
J:
	au = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18366164, 4))) = 2027
	av = *I(p.Add(a, k[19]))
	aw = Fn9465(m, 18366176, av)
	a = m.M
	goto b
i:
	Q = P
	goto j
l:
	ax = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(s+194)), 0, 1))) = b(ax)
	goto m
q:
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))) = b(aD)
	goto r
s:
	aT = j(*U(p.Add(a, base.MemoryEA(m, v(u(X)), 24, 4))))
	ak = aT
	goto t
v:
	n = aG
	goto w
y:
	ad = aF
	goto z
A:
	o = aJ
	goto B
D:
	af = aI
	goto E
F:
	*I(p.Add(a, v(u(c))+80)) = 2014
	aO = *I(p.Add(a, base.MemoryEA(m, 0, 14841880, 4)))
	aP = Fn9465(m, c+85, aO)
	a = m.M
	aQ = 0
	aR = i(*H(p.Add(a, k[17])))
	*H(p.Add(a, base.MemoryEA(m, v(u(c+601)), 0, 2))) = h(aR)
	aS = *I(p.Add(a, k[18]))
	*I(p.Add(a, v(u(c))+597)) = aS
	goto b
G:
	return 0
}
func Fn28862(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, d, x, y, z, b, A, O, P, Q, R, h, S, T, U, e i
	var B, V, W, X, Y, C, D, k, Z, aa, ab, l, ac, ad, ae, af i
	var c, ag, ah, n, ai, o, aj, ak, al, am, q, f, E, an, ao, ap i
	var aq, ar, F, as, at, au, G, H, r, J, s, t, av, w, g, K i
	var aw, ax, L i
	var ay j
	_ = S
	N = m.G0
	d = N - 16
	m.G0 = d
	x = l1 + 8
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	z = l1 + 12
	if y != z {
		goto f
	}
	K = 0
g:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	Fn15689(m, x, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	Fn9058(m, l1)
	a = m.M
	L = K
h:
	m.G0 = d + 16
	return L
f:
	b = y
i:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	Q = m.T0[P].(func(*base.Module, i) i)(m, A)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	h = b + 16
	if Q != 0 {
		goto j
	}
	S = Fn28858(m, l0, h)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
k:
	H = *I(p.Add(a, v(u(b))+4))
	if H == 0 {
		goto l
	}
	r = H
m:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if J != 0 {
		r = J
		goto m
	}
	w = r
n:
	if w != z {
		b = w
		goto i
	}
	g = 0
c:
	if l1 == 0 {
		L = g
		goto h
	}
	K = g
	goto g
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = l0
	goto k
e:
	au = *I(p.Add(a, v(u(e))+28))
	G = au
	goto d
o:
	if an == 0 {
		goto e
	}
	g = 1
	goto c
p:
	F = 1
	if f == 0 {
		g = F
		goto c
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	Fn15689(m, f+8, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	Fn9058(m, f)
	a = m.M
	g = F
	goto c
a:
	ap = i(m.ExcTag)
	ay = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	if l1 == 0 {
		goto q
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	Fn15689(m, x, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	Fn9058(m, l1)
	a = m.M
q:
	{
		m.ExcTag = u(ap)
		m.ExcVals[0] = v(ay)
		m.ExcPending = 1
	}
b:
	return 0
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = 0
	Fn28856(m, d+8, l0+8, h, h, d+4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	B = *I(p.Add(a, v(u(b))+28))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4)))
	X = m.T0[W].(func(*base.Module, i) i)(m, B)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 6 {
		goto r
	}
	C = *I(p.Add(a, v(u(b))+28))
	D = 0
	*I(p.Add(a, v(u(b))+28)) = D
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	*I(p.Add(a, v(u(e))+28)) = C
	if k == D {
		G = C
		goto d
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	m.T0[aa].(func(*base.Module, i))(m, k)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	goto e
r:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	if l == 0 {
		goto s
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	ae = m.T0[ad].(func(*base.Module, i) i)(m, l)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 6 {
		goto t
	}
s:
	c = Fn52206(m, 24, 16)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto u
	}
	if c == 0 {
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10836904
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = n
	*I(p.Add(a, v(u(c))+12)) = n
	ai = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, v(u(c))+16)) = ai
	*I(p.Add(a, v(u(c))+8)) = c + 12
v:
	o = *I(p.Add(a, v(u(e))+28))
	*I(p.Add(a, v(u(e))+28)) = c
	if o == 0 {
		q = c
		goto w
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	m.T0[ak].(func(*base.Module, i))(m, o)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto x
	}
t:
	am = *I(p.Add(a, v(u(e))+28))
	q = am
w:
	f = *I(p.Add(a, v(u(b))+28))
	E = 0
	*I(p.Add(a, v(u(b))+28)) = E
	if q == E {
		goto p
	}
	an = Fn28862(m, q, f)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto o
u:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	goto b
l:
	s = b
y:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if s != av {
		s = t
		goto y
	}
	w = t
	goto n
}
func Fn29452(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aj, c, ak, e, C, E, al, am, f, an, F, l, o, g, t, q i
	var ao, ap, aq, ar, as, G, at, au, w, av, K, aw, L, ax, ay, x i
	var N, az, aA, O, P, Q, aB, y, R, aC, k, aD, aE, aF, aG, S i
	var n, T, aH, aI, aJ, aK, aL, aM, aN, aO, z, aP, aQ, U, V, aR i
	var W, X, aS, aT, Y, r, Z, aa, ab, ac, aU, A i
	var ad, ae, af, ag, aV, aW, aX, aY j
	var aZ, a0, a1, a2, ah, ai, a3, a4, a5, a6, a7, a8, s, a9, ba d
	_, _ = at, aP
	aj = m.G0
	c = aj - 224
	m.G0 = c
	ak = base.I32_div_s(l2-l1, i(24))
	if l2 == l1 {
		goto a
	}
	e = c + 136
	ad = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 8))) = ad
	ae = -1
	*J(p.Add(a, v(u(e))+56)) = ae
	C = -1
	*I(p.Add(a, v(u(e))+16)) = C
	*J(p.Add(a, v(u(e))+8)) = ae
	E = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 2))) = h(E)
	*I(p.Add(a, v(u(e))+76)) = C
	*B(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 1))) = b(E)
	Fn29288(m, c+160)
	a = m.M
	*J(p.Add(a, u(e))) = ad
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aZ = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 8))) = aZ
	a0 = *D(p.Add(a, v(u(l1))+8))
	*D(p.Add(a, v(u(c))+120)) = a0
	f = c + 160
	an = base.I32_div_s(am-al, i(88))
	F = 1
	l = l1 + 40
	o = F
	g = an
	t = 0
	q = F
f:
	if l+-16 != l2 {
		goto g
	}
	ao = *I(p.Add(a, v(u(e))+64))
	if ao == 0 {
		w = g
		goto h
	}
	ap = i(*B(p.Add(a, v(u(e))+72)))
	if ap != 0 {
		G = g
		goto i
	}
	aq = *I(p.Add(a, v(u(l0))+4))
	ar = *I(p.Add(a, u(l0)))
	as = base.I32_div_s(aq-ar, i(88))
	G = as
i:
	at = Fn29455(m, l0, e)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	w = G
h:
	av = *I(p.Add(a, v(u(l0))+4))
	K = *I(p.Add(a, u(l0)))
	aw = base.I32_div_s(av-K, i(88))
	if u(aw) <= u(w) {
		goto a
	}
	L = K + w*88
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 72, 1))))
	if ax != 0 {
		goto a
	}
	ay = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(L)), 81, 1))) = b(ay)
a:
	m.G0 = c + 224
	return
g:
	a1 = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*D(p.Add(a, v(u(c))+112)) = a1
	a2 = *D(p.Add(a, base.MemoryEA(m, v(u(l+-8)), 0, 8)))
	*D(p.Add(a, v(u(c))+104)) = a2
	*I(p.Add(a, v(u(c))+100)) = c + 104
	*I(p.Add(a, v(u(c))+96)) = c + 120
	*J(p.Add(a, v(u(c))+88)) = 0
	x = c + 96
	N = c + 88
	az = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 8)))
	aA = *I(p.Add(a, u(x)))
	ai = *D(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 8)))
	if base.F64_lt(ah, ai) != 0 {
		goto j
	}
	O = 0
k:
	if base.F64_gt(ah, ai) != 0 {
		goto l
	}
	P = O
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = P
	Fn29460(m, x, N)
	a = m.M
	Q = 0
	aB = *I(p.Add(a, v(u(c))+88))
	if aB != 0 {
		n = Q
		goto c
	}
	y = c + 96
	R = 0
	aC = m.G0
	k = aC - 16
	m.G0 = k
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	a3 = *D(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = a3
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	a4 = *D(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 8)))
	*D(p.Add(a, u(k))) = a4
	aF = Fn29370(m, k+8, k)
	a = m.M
	if aF == R {
		S = R
		goto n
	}
	aG = Fn29461(m, y)
	a = m.M
	S = aG
n:
	m.G0 = k + 16
	if S == 0 {
		n = Q
		goto c
	}
	*J(p.Add(a, v(u(c))+88)) = -420906795107
	n = 1
c:
	T = *I(p.Add(a, v(u(e))+64))
	if T == 0 {
		W = g
		goto o
	}
	aH = *I(p.Add(a, v(u(c))+88))
	aI = *I(p.Add(a, u(e)))
	if aH != aI {
		goto d
	}
	if u(l6) < u(T) {
		goto d
	}
	aJ = *I(p.Add(a, v(u(c))+92))
	aK = *I(p.Add(a, v(u(e))+4))
	if aJ == aK {
		Z = g
		goto e
	}
d:
	aL = i(*B(p.Add(a, v(u(e))+72)))
	if aL != 0 {
		z = g
		goto p
	}
	aM = *I(p.Add(a, v(u(l0))+4))
	aN = *I(p.Add(a, u(l0)))
	aO = base.I32_div_s(aM-aN, i(88))
	z = aO
p:
	aP = Fn29455(m, l0, e)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	af = 0
	*J(p.Add(a, v(u(c))+64)) = af
	ag = -1
	*J(p.Add(a, v(u(c))+56)) = ag
	U = -1
	*I(p.Add(a, v(u(c))+16)) = U
	*J(p.Add(a, v(u(c))+8)) = ag
	V = 0
	*H(p.Add(a, v(u(c))+80)) = h(V)
	*I(p.Add(a, v(u(c))+76)) = U
	*B(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 1))) = b(V)
	Fn29288(m, c+24)
	a = m.M
	*J(p.Add(a, u(c))) = af
	base.MemoryCopy(m, e, c, i(82))
	aR = *I(p.Add(a, v(u(e))+64))
	if aR != 0 {
		Z = z
		goto e
	}
	W = z
o:
	X = -1
	*I(p.Add(a, v(u(e))+56)) = o + X
	*I(p.Add(a, v(u(e))+76)) = t
	*B(p.Add(a, v(u(e))+72)) = b(n)
	*I(p.Add(a, v(u(e))+68)) = ak
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = aV
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l5+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 4))) = aS
	if (n|(q^X))&1 != 0 {
		Y = q
		goto q
	}
	aT = 1
	*B(p.Add(a, v(u(e))+80)) = b(aT)
	Y = 0
q:
	aW = *J(p.Add(a, v(u(c))+88))
	*J(p.Add(a, u(e))) = aW
	r = c + 120
	a5 = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = a5
	a6 = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = a6
	a7 = *D(p.Add(a, u(r)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = a7
	a8 = *D(p.Add(a, v(u(r))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8))) = a8
	Fn29459(m, f, c+104)
	a = m.M
	ab = W
	ac = Y
r:
	*I(p.Add(a, v(u(e))+60)) = o
	aU = *I(p.Add(a, v(u(e))+64))
	A = 1
	*I(p.Add(a, v(u(e))+64)) = aU + A
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8))) = aX
	aY = *J(p.Add(a, v(u(c))+104))
	*J(p.Add(a, v(u(c))+120)) = aY
	l = l + 24
	o = o + A
	g = ab
	t = t + (n ^ A)
	q = ac
	goto f
b:
	return
j:
	O = -1
	goto k
l:
	P = 1
	goto m
e:
	aa = c + 104
	s = *D(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8)))
	a9 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(s, a9) == 0 {
		goto s
	}
	*D(p.Add(a, u(f))) = s
s:
	ba = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(s, ba) == 0 {
		goto t
	}
	*D(p.Add(a, v(u(f))+16)) = s
t:
	Fn29472(m, f, aa)
	a = m.M
	ab = Z
	ac = q
	goto r
}
func Fn29519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ax, e, f, l, ay, F, G, H, K, L, x, N, O, n, az, y i
	var aA, P, aB, aC, aD, aE, g, h, Q, aF, aG, aH, aI, c, R, aJ i
	var aK, aL, aM, aN, r, S, aO, aP, aQ, aR, s, T, aS, aT, aU, aV i
	var d, k, U, V, W, X, Y, t, aW, Z, aa, ab, ac, o, aX, ad i
	var ae, af, z, aY, ag, ah, A, ai, aj, ak, aZ, al, a0, a1, a2, a3 i
	var C, am, an, D, E, a4, a5, a6, a7, ao, ap, q, a8, aq, ar, w i
	var a9, as, at, au, av i
	var ba, bb, aw, bc, bd, be, bf, bg, bh, bi, bj, bk j
	_, _, _, _ = aW, aX, a8, a9
	ax = m.G0
	e = ax - 32
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = 3
	ba = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*J(p.Add(a, u(l2))) = ba
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(l3+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8))) = bb
	f = l2 + 56
	l = 0
h:
	if l == 8 {
		goto i
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+l)), 0, 4)))
	switch ay + 1 {
	case 0:
		goto j
	default:
	case 2:
		goto k
	}
	if l != 0 {
		goto l
	}
	L = 40
m:
	x = l3 + L
	bi = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = bi
	N = 16
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(x+N)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+N)), 0, 8))) = bj
	O = 8
	bk = *J(p.Add(a, base.MemoryEA(m, v(u(x+O)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+O)), 0, 8))) = bk
b:
	f = f + 64
	l = l + 4
	goto h
n:
	n = Fn29563(m, l0)
	a = m.M
	az = base.B2i32(n == 2)
	y = Fn29563(m, l1)
	a = m.M
	aA = base.B2i32(y == 2)
	if n == 2 {
		g = 0
		goto o
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 12, 4)))
	aD = Fn29554(m, l5)
	a = m.M
	aE = Fn29558(m, aB, aC, aD)
	a = m.M
	g = aE
o:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 28, 4)))
	if y == 2 {
		c = 0
		goto p
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4)))
	aH = Fn29557(m, l5)
	a = m.M
	aI = Fn29558(m, aF, aG, aH)
	a = m.M
	c = aI
p:
	if c*h == -1 {
		goto q
	}
	R = 0
	if az|aA != 0 {
		r = R
		goto r
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 12, 4)))
	aL = Fn29557(m, l5)
	a = m.M
	aM = Fn29554(m, l5)
	a = m.M
	aN = Fn29558(m, aK, aL, aM)
	a = m.M
	r = aN
r:
	if n == 2 {
		s = R
		goto s
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4)))
	aQ = Fn29554(m, l5)
	a = m.M
	aR = Fn29558(m, aO, aP, aQ)
	a = m.M
	s = aR
s:
	if y == 2 {
		d = 0
		goto t
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	aU = Fn29557(m, l5)
	a = m.M
	aV = Fn29558(m, aS, aT, aU)
	a = m.M
	d = aV
t:
	k = base.B2i32(c == 0) & base.B2i32(d*h != 1)
	if s == h {
		goto c
	}
	if s == c {
		goto c
	}
	if c|h != 0 {
		goto d
	}
	if s == -1 {
		goto d
	}
c:
	if base.B2i32(r != 0)|k != 0 {
		goto u
	}
	U = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = U
	*I(p.Add(a, v(u(l2))+32)) = U
	return
i:
	m.G0 = e + 32
	goto n
j:
	H = 8
	au = 16
	K = e + au
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = 0
	Fn29578(m, e+H)
	a = m.M
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+au)), 0, 8))) = bf
	bg = *J(p.Add(a, u(K)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+H)), 0, 8))) = bg
	bh = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = bh
	goto b
k:
	F = 8
	av = 16
	G = e + av
	aw = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = aw
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = aw
	Fn29578(m, e+F)
	a = m.M
	bc = *J(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+av)), 0, 8))) = bc
	bd = *J(p.Add(a, u(G)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+F)), 0, 8))) = bd
	be = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = be
	goto b
l:
	L = 64
	goto m
a:
	return
q:
	if n == 2 {
		C = 0
		goto v
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 8, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 12, 4)))
	a2 = Fn29554(m, l5)
	a = m.M
	a3 = Fn29558(m, a0, a1, a2)
	a = m.M
	C = a3
v:
	if C != h {
		goto e
	}
	if g != 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = 3
	am = 1
	if c == am {
		goto x
	}
	an = 2
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = an
	return
d:
	ag = 1
	if d == ag {
		goto z
	}
	ah = ag
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = ah
	A = 1
	if c == A {
		goto B
	}
	ai = 2
C:
	if h == 1 {
		goto D
	}
	aj = ai
E:
	if k != 0 {
		goto F
	}
	ak = aj
G:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = ak
	if k != 0 {
		goto a
	}
	aZ = 1
	*B(p.Add(a, v(u(l2))+20)) = b(aZ)
	return
u:
	if g != 0 {
		goto H
	}
	V = 3
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = V
	W = 1
	if d == W {
		goto I
	}
	X = W
J:
	if k != 0 {
		goto K
	}
	Y = X
L:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = Y
	return
H:
	if g != r {
		goto f
	}
	if d*g == -1 {
		goto f
	}
	t = 1
	aW = base.B2i32(d == t)
	if d == t {
		goto M
	}
	Z = 2
N:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = Z
	if d == t {
		goto O
	}
	aa = 1
P:
	if k != 0 {
		goto Q
	}
	ab = aa
R:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = ab
	return
I:
	X = 2
	goto J
K:
	Y = V
	goto L
f:
	ac = 0 - d
	if r != ac {
		goto S
	}
	o = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 1))) = b(o)
	aX = base.B2i32(d == o)
	if d == o {
		goto T
	}
	ad = 2
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = ad
	if d == o {
		goto V
	}
	ae = 1
W:
	*I(p.Add(a, v(u(l2))+32)) = ae
	return
M:
	Z = t
	goto N
O:
	aa = 2
	goto P
Q:
	ab = 3
	goto R
S:
	if g != ac {
		goto a
	}
	af = 1
	if d == af {
		goto X
	}
	z = af
Y:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = z
	*I(p.Add(a, v(u(l2))+32)) = z
	if k == 0 {
		goto Z
	}
	*I(p.Add(a, v(u(l2))+96)) = 3
	return
T:
	ad = o
	goto U
V:
	ae = 2
	goto W
X:
	z = 2
	goto Y
Z:
	aY = 1
	*B(p.Add(a, v(u(l2))+20)) = b(aY)
	return
z:
	ah = 2
	goto A
B:
	ai = A
	goto C
D:
	aj = A
	goto E
F:
	ak = 3
	goto G
e:
	if C != c {
		goto g
	}
	if n == 2 {
		goto aa
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 12, 4)))
	a6 = Fn29557(m, l5)
	a = m.M
	a7 = Fn29554(m, l5)
	a = m.M
	ao = Fn29558(m, a5, a6, a7)
	a = m.M
	if ao != 0 {
		goto ab
	}
aa:
	ap = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = ap
	*I(p.Add(a, v(u(l2))+32)) = ap
	return
w:
	if g != c {
		goto e
	}
	D = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 1))) = b(D)
	if c == D {
		goto ac
	}
	E = 2
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = E
	*I(p.Add(a, v(u(l2))+32)) = E
	return
x:
	an = am
	goto y
ac:
	E = D
	goto ad
g:
	w = 1
	a9 = base.B2i32(c == w)
	if c == w {
		goto ae
	}
	as = 2
af:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = as
	if c == w {
		goto ag
	}
	at = 1
ah:
	*I(p.Add(a, v(u(l2))+32)) = at
	goto a
ab:
	if ao != c {
		goto g
	}
	q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 1))) = b(q)
	a8 = base.B2i32(c == q)
	if c == q {
		goto ai
	}
	aq = q
aj:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = aq
	if c == q {
		goto ak
	}
	ar = 2
al:
	*I(p.Add(a, v(u(l2))+32)) = ar
	return
ai:
	aq = 2
	goto aj
ak:
	ar = 1
	goto al
ae:
	as = w
	goto af
ag:
	at = 2
	goto ah
}
func Fn30002(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ax, e, f, l, ay, F, G, H, K, L, x, N, O, n, az, y i
	var aA, P, aB, aC, aD, aE, g, h, Q, aF, aG, aH, aI, c, R, aJ i
	var aK, aL, aM, aN, r, S, aO, aP, aQ, aR, s, T, aS, aT, aU, aV i
	var d, k, U, V, W, X, Y, t, aW, Z, aa, ab, ac, o, aX, ad i
	var ae, af, z, aY, ag, ah, A, ai, aj, ak, aZ, al, a0, a1, a2, a3 i
	var C, am, an, D, E, a4, a5, a6, a7, ao, ap, q, a8, aq, ar, w i
	var a9, as, at, au, av i
	var ba, bb, aw, bc, bd, be, bf, bg, bh, bi, bj, bk j
	_, _, _, _ = aW, aX, a8, a9
	ax = m.G0
	e = ax - 32
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = 3
	ba = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*J(p.Add(a, u(l2))) = ba
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(l3+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8))) = bb
	f = l2 + 56
	l = 0
h:
	if l == 8 {
		goto i
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+l)), 0, 4)))
	switch ay + 1 {
	case 0:
		goto j
	default:
	case 2:
		goto k
	}
	if l != 0 {
		goto l
	}
	L = 40
m:
	x = l3 + L
	bi = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = bi
	N = 16
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(x+N)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+N)), 0, 8))) = bj
	O = 8
	bk = *J(p.Add(a, base.MemoryEA(m, v(u(x+O)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+O)), 0, 8))) = bk
b:
	f = f + 64
	l = l + 4
	goto h
n:
	n = Fn30044(m, l0)
	a = m.M
	az = base.B2i32(n == 2)
	y = Fn30044(m, l1)
	a = m.M
	aA = base.B2i32(y == 2)
	if n == 2 {
		g = 0
		goto o
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 12, 4)))
	aD = Fn30035(m, l5)
	a = m.M
	aE = Fn30039(m, l5, aB, aC, aD)
	a = m.M
	g = aE
o:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 28, 4)))
	if y == 2 {
		c = 0
		goto p
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4)))
	aH = Fn30038(m, l5)
	a = m.M
	aI = Fn30039(m, l5, aF, aG, aH)
	a = m.M
	c = aI
p:
	if c*h == -1 {
		goto q
	}
	R = 0
	if az|aA != 0 {
		r = R
		goto r
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 12, 4)))
	aL = Fn30038(m, l5)
	a = m.M
	aM = Fn30035(m, l5)
	a = m.M
	aN = Fn30039(m, l5, aK, aL, aM)
	a = m.M
	r = aN
r:
	if n == 2 {
		s = R
		goto s
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4)))
	aQ = Fn30035(m, l5)
	a = m.M
	aR = Fn30039(m, l5, aO, aP, aQ)
	a = m.M
	s = aR
s:
	if y == 2 {
		d = 0
		goto t
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	aU = Fn30038(m, l5)
	a = m.M
	aV = Fn30039(m, l5, aS, aT, aU)
	a = m.M
	d = aV
t:
	k = base.B2i32(c == 0) & base.B2i32(d*h != 1)
	if s == h {
		goto c
	}
	if s == c {
		goto c
	}
	if c|h != 0 {
		goto d
	}
	if s == -1 {
		goto d
	}
c:
	if base.B2i32(r != 0)|k != 0 {
		goto u
	}
	U = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = U
	*I(p.Add(a, v(u(l2))+32)) = U
	return
i:
	m.G0 = e + 32
	goto n
j:
	H = 8
	au = 16
	K = e + au
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = 0
	Fn29578(m, e+H)
	a = m.M
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+au)), 0, 8))) = bf
	bg = *J(p.Add(a, u(K)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+H)), 0, 8))) = bg
	bh = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = bh
	goto b
k:
	F = 8
	av = 16
	G = e + av
	aw = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = aw
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = aw
	Fn29578(m, e+F)
	a = m.M
	bc = *J(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+av)), 0, 8))) = bc
	bd = *J(p.Add(a, u(G)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+F)), 0, 8))) = bd
	be = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = be
	goto b
l:
	L = 64
	goto m
a:
	return
q:
	if n == 2 {
		C = 0
		goto v
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 8, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 12, 4)))
	a2 = Fn30035(m, l5)
	a = m.M
	a3 = Fn30039(m, l5, a0, a1, a2)
	a = m.M
	C = a3
v:
	if C != h {
		goto e
	}
	if g != 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = 3
	am = 1
	if c == am {
		goto x
	}
	an = 2
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = an
	return
d:
	ag = 1
	if d == ag {
		goto z
	}
	ah = ag
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = ah
	A = 1
	if c == A {
		goto B
	}
	ai = 2
C:
	if h == 1 {
		goto D
	}
	aj = ai
E:
	if k != 0 {
		goto F
	}
	ak = aj
G:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = ak
	if k != 0 {
		goto a
	}
	aZ = 1
	*B(p.Add(a, v(u(l2))+20)) = b(aZ)
	return
u:
	if g != 0 {
		goto H
	}
	V = 3
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = V
	W = 1
	if d == W {
		goto I
	}
	X = W
J:
	if k != 0 {
		goto K
	}
	Y = X
L:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = Y
	return
H:
	if g != r {
		goto f
	}
	if d*g == -1 {
		goto f
	}
	t = 1
	aW = base.B2i32(d == t)
	if d == t {
		goto M
	}
	Z = 2
N:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = Z
	if d == t {
		goto O
	}
	aa = 1
P:
	if k != 0 {
		goto Q
	}
	ab = aa
R:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = ab
	return
I:
	X = 2
	goto J
K:
	Y = V
	goto L
f:
	ac = 0 - d
	if r != ac {
		goto S
	}
	o = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 1))) = b(o)
	aX = base.B2i32(d == o)
	if d == o {
		goto T
	}
	ad = 2
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = ad
	if d == o {
		goto V
	}
	ae = 1
W:
	*I(p.Add(a, v(u(l2))+32)) = ae
	return
M:
	Z = t
	goto N
O:
	aa = 2
	goto P
Q:
	ab = 3
	goto R
S:
	if g != ac {
		goto a
	}
	af = 1
	if d == af {
		goto X
	}
	z = af
Y:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = z
	*I(p.Add(a, v(u(l2))+32)) = z
	if k == 0 {
		goto Z
	}
	*I(p.Add(a, v(u(l2))+96)) = 3
	return
T:
	ad = o
	goto U
V:
	ae = 2
	goto W
X:
	z = 2
	goto Y
Z:
	aY = 1
	*B(p.Add(a, v(u(l2))+20)) = b(aY)
	return
z:
	ah = 2
	goto A
B:
	ai = A
	goto C
D:
	aj = A
	goto E
F:
	ak = 3
	goto G
e:
	if C != c {
		goto g
	}
	if n == 2 {
		goto aa
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 12, 4)))
	a6 = Fn30038(m, l5)
	a = m.M
	a7 = Fn30035(m, l5)
	a = m.M
	ao = Fn30039(m, l5, a5, a6, a7)
	a = m.M
	if ao != 0 {
		goto ab
	}
aa:
	ap = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = ap
	*I(p.Add(a, v(u(l2))+32)) = ap
	return
w:
	if g != c {
		goto e
	}
	D = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 1))) = b(D)
	if c == D {
		goto ac
	}
	E = 2
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = E
	*I(p.Add(a, v(u(l2))+32)) = E
	return
x:
	an = am
	goto y
ac:
	E = D
	goto ad
g:
	w = 1
	a9 = base.B2i32(c == w)
	if c == w {
		goto ae
	}
	as = 2
af:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = as
	if c == w {
		goto ag
	}
	at = 1
ah:
	*I(p.Add(a, v(u(l2))+32)) = at
	goto a
ab:
	if ao != c {
		goto g
	}
	q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 1))) = b(q)
	a8 = base.B2i32(c == q)
	if c == q {
		goto ai
	}
	aq = q
aj:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = aq
	if c == q {
		goto ak
	}
	ar = 2
al:
	*I(p.Add(a, v(u(l2))+32)) = ar
	return
ai:
	aq = 2
	goto aj
ak:
	ar = 1
	goto al
ae:
	as = w
	goto af
ag:
	at = 2
	goto ah
}
func Fn30066(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) int32 {
	a := m.M
	var bt, c, e, ak, bu, F, bv, al, am, an, bw, ao, ap, bx, f, aq i
	var by, G, bz, ar, as, at, bA, au, av, bB, aw, ax, bC, ay, H, az i
	var bD, aA, K, bE, aB, A, bF, bG, bH, aC, R, bI, S, bJ, T, bK i
	var U, bL, V, bM, aD, aE, aF, bN, aG, g, bO, bP, aH, W, bQ, y i
	var C, aI, z, E, aJ, bR, bS, h, bT, aK, bU, bV, L, aL, bW, k i
	var bX, aM, bY, bZ, N, b0, s i
	var aN, aO, aP, aQ, aR, aS j
	var aT, b1, aU, b2, b3, aV, b4, aW, aX, b5, b6, aY, aZ, X, b7, b8 d
	var b9, ca, Y, cb, a0, cc, cd, ce, cf, cg, ch, ci, cj, a1, ck, a2 d
	var a3, cl, cm, a4, a5, Z, cn, co, cp, cq, aa, cr, a6, cs, ct, cu d
	var cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK d
	var cL, cM, a7, a8, cN, cO, cP, cQ, cR, a9, ba, bb, cS, cT, bc, cU d
	var cV, bd, cW, be, cX, cY, cZ, c0, c1, c2, c3, c4, t, w, l, ab d
	var n, bf, bg, c5, c6, bh, bi, ac, ad, c7, o, x, q, ae, r, bj d
	var bk, c8, c9, bl, bm, af, O, ag, P, bn, bo, ah, bp, ai, Q, bq d
	var br, aj, bs d
	_ = bO
	bt = m.G0
	c = bt - 320
	m.G0 = c
	aN = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 312, 8))) = aN
	aT = *D(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 8)))
	b1 = *D(p.Add(a, base.MemoryEA(m, v(u(l12)), 8, 8)))
	aU = base.F64_div(base.F64_sub(aT, b1), aT)
	*D(p.Add(a, v(u(c))+304)) = aU
	e = c + 168
	ak = c + 304
	bu = m.G0
	F = bu - 16
	m.G0 = F
	b2 = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = b2
	b3 = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = b3
	aV = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = aV
	b4 = *D(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8)))
	aW = base.F64_sub(d(1), b4)
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = aW
	aX = *D(p.Add(a, u(ak)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8))) = base.F64_mul(aX, base.F64_sub(d(2), aX))
	b5 = *D(p.Add(a, u(l1)))
	b6 = Fn11987(m, aV)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 8))) = b6
	aY = Fn11989(m, b5)
	a = m.M
	*D(p.Add(a, v(u(e))+40)) = aY
	aZ = base.F64_mul(aW, aY)
	*D(p.Add(a, v(u(e))+48)) = aZ
	X = Fn11980(m, aZ)
	a = m.M
	*D(p.Add(a, v(u(e))+56)) = X
	b7 = Fn11987(m, X)
	a = m.M
	*D(p.Add(a, v(u(e))+64)) = b7
	b8 = Fn11986(m, X)
	a = m.M
	*D(p.Add(a, v(u(e))+72)) = b8
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8))) = aN
	bv = Fn30077(m, c+184)
	a = m.M
	b9 = *D(p.Add(a, v(u(e))+72))
	ca = *D(p.Add(a, v(u(e))+80))
	Y = base.F64_mul(base.F64_mul(b9, base.F64_convert_i32_s(bv)), ca)
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 88, 8))) = Y
	cb = *D(p.Add(a, v(u(e))+16))
	if base.F64_ge(cb, d(0)) != 0 {
		goto l
	}
	al = -1
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 4))) = al
	a0 = base.F64_mul(Y, Y)
	*D(p.Add(a, v(u(e))+96)) = a0
	*D(p.Add(a, v(u(e))+104)) = base.F64_sqrt(base.F64_sub(d(1), a0))
	am = c + 272
	an = F + 8
	bw = Fn29370(m, am, an)
	a = m.M
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 116, 1))) = b(bw)
	ao = c + 256
	ap = Fn29370(m, ao, an)
	a = m.M
	aO = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 120, 8))) = aO
	*B(p.Add(a, v(u(e))+117)) = b(ap)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+296)), 0, 8))) = aO
	if ap != 0 {
		goto n
	}
	cc = *D(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8)))
	cd = *D(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c+288)), 0, 8))) = base.F64_div(cc, cd)
n:
	bx = i(*B(p.Add(a, v(u(e))+116)))
	if bx != 0 {
		goto o
	}
	ce = *D(p.Add(a, v(u(e))+48))
	cf = *D(p.Add(a, v(u(e))+88))
	cg = *D(p.Add(a, v(u(e))+104))
	ch = Fn11979(m, base.F64_div(base.F64_mul(ce, cf), cg))
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 128, 8))) = ch
o:
	m.G0 = F + 16
	f = c + 32
	aq = c + 304
	by = m.G0
	G = by - 16
	m.G0 = G
	ci = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = ci
	cj = *D(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = cj
	a1 = *D(p.Add(a, base.MemoryEA(m, v(u(l9)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = a1
	ck = *D(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8)))
	a2 = base.F64_sub(d(1), ck)
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8))) = a2
	a3 = *D(p.Add(a, u(aq)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 8))) = base.F64_mul(a3, base.F64_sub(d(2), a3))
	cl = *D(p.Add(a, u(l6)))
	cm = Fn11987(m, a1)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 80, 8))) = cm
	a4 = Fn11989(m, cl)
	a = m.M
	*D(p.Add(a, v(u(f))+40)) = a4
	a5 = base.F64_mul(a2, a4)
	*D(p.Add(a, v(u(f))+48)) = a5
	Z = Fn11980(m, a5)
	a = m.M
	*D(p.Add(a, v(u(f))+56)) = Z
	cn = Fn11987(m, Z)
	a = m.M
	*D(p.Add(a, v(u(f))+64)) = cn
	co = Fn11986(m, Z)
	a = m.M
	*D(p.Add(a, v(u(f))+72)) = co
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 8))) = 0
	bz = Fn30077(m, c+48)
	a = m.M
	cp = *D(p.Add(a, v(u(f))+72))
	cq = *D(p.Add(a, v(u(f))+80))
	aa = base.F64_mul(base.F64_mul(cp, base.F64_convert_i32_s(bz)), cq)
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 88, 8))) = aa
	cr = *D(p.Add(a, v(u(f))+16))
	if base.F64_ge(cr, d(0)) != 0 {
		goto p
	}
	ar = -1
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 112, 4))) = ar
	a6 = base.F64_mul(aa, aa)
	*D(p.Add(a, v(u(f))+96)) = a6
	*D(p.Add(a, v(u(f))+104)) = base.F64_sqrt(base.F64_sub(d(1), a6))
	as = c + 136
	at = G + 8
	bA = Fn29370(m, as, at)
	a = m.M
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 116, 1))) = b(bA)
	au = c + 120
	av = Fn29370(m, au, at)
	a = m.M
	aP = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 120, 8))) = aP
	*B(p.Add(a, v(u(f))+117)) = b(av)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = aP
	if av != 0 {
		goto r
	}
	cs = *D(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 8)))
	ct = *D(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = base.F64_div(cs, ct)
r:
	bB = i(*B(p.Add(a, v(u(f))+116)))
	if bB != 0 {
		goto s
	}
	cu = *D(p.Add(a, v(u(f))+48))
	cv = *D(p.Add(a, v(u(f))+88))
	cw = *D(p.Add(a, v(u(f))+104))
	cx = Fn11979(m, base.F64_div(base.F64_mul(cu, cv), cw))
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 128, 8))) = cx
s:
	m.G0 = G + 16
	aw = i(*B(p.Add(a, v(u(f))+116)))
	ax = i(*B(p.Add(a, v(u(e))+116)))
	if ax != 1 {
		goto t
	}
	if aw&1 != 0 {
		s = 0
		goto a
	}
t:
	if ax == 0 {
		goto u
	}
	bC = m.G0
	ay = 16
	H = bC - ay
	m.G0 = H
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 8))) = 0
	cy = Fn30078(m, f, H+8)
	a = m.M
	cz = *D(p.Add(a, u(f)))
	cA = *D(p.Add(a, v(u(f))+88))
	cB = *D(p.Add(a, v(u(f))+48))
	cC = *D(p.Add(a, v(u(f))+104))
	cD = Fn11979(m, base.F64_div(base.F64_mul(cA, cB), cC))
	a = m.M
	m.G0 = H + ay
	*D(p.Add(a, base.MemoryEA(m, v(u(l10)), 0, 8))) = base.F64_add(cy, base.F64_sub(cz, cD))
	*J(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 8))) = 0
	s = 1
a:
	m.G0 = c + 320
	return s
l:
	al = 1
	goto m
p:
	ar = 1
	goto q
u:
	az = 1
	if aw&az != 0 {
		bD = m.G0
		aA = 16
		K = bD - aA
		m.G0 = K
		*J(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 8))) = 0
		cE = Fn30078(m, e, K+8)
		a = m.M
		cF = *D(p.Add(a, u(e)))
		cG = *D(p.Add(a, v(u(e))+88))
		cH = *D(p.Add(a, v(u(e))+48))
		cI = *D(p.Add(a, v(u(e))+104))
		cJ = Fn11979(m, base.F64_div(base.F64_mul(cG, cH), cI))
		a = m.M
		m.G0 = K + aA
		*D(p.Add(a, base.MemoryEA(m, v(u(l10)), 0, 8))) = base.F64_add(cE, base.F64_sub(cF, cJ))
		*J(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 8))) = 0
		s = az
		goto a
	}
	bE = m.G0
	aB = 16
	A = bE - aB
	m.G0 = A
	cK = *D(p.Add(a, u(e)))
	cL = *D(p.Add(a, u(f)))
	*D(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8))) = base.F64_sub(cK, cL)
	Fn29844(m, A+8)
	a = m.M
	cM = *D(p.Add(a, v(u(A))+8))
	m.G0 = A + aB
	*D(p.Add(a, v(u(c))+24)) = cM
	bF = i(*B(p.Add(a, v(u(e))+117)))
	if bF != 1 {
		goto h
	}
	bG = i(*B(p.Add(a, v(u(f))+117)))
	if bG&1 == 0 {
		goto h
	}
	bH = m.G0
	aC = 16
	R = bH - aC
	m.G0 = R
	bI = Fn29441(m, c+24, c+312, R+15)
	a = m.M
	m.G0 = R + aC
	if bI != 0 {
		goto v
	}
	a7 = *D(p.Add(a, v(u(c))+24))
	if base.F64_lt(a7, d(0)) != 0 {
		goto w
	}
	a8 = d(-3.141592653589793)
x:
	*D(p.Add(a, v(u(c))+16)) = base.F64_add(a7, a8)
	S = 16
	bJ = m.G0
	T = bJ - S
	m.G0 = T
	bK = Fn29441(m, c+S, c+312, T+15)
	a = m.M
	m.G0 = T + S
	if bK != 0 {
		s = 0
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l10)), 0, 8))) = 0
	cN = *D(p.Add(a, u(l1)))
	*D(p.Add(a, v(u(c))+16)) = base.F64_abs(cN)
	cO = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*D(p.Add(a, v(u(c))+8)) = base.F64_abs(cO)
	U = 16
	bL = m.G0
	V = bL - U
	m.G0 = V
	bM = Fn29441(m, c+U, c+8, V+15)
	a = m.M
	m.G0 = V + U
	if bM != 0 {
		ba = d(1.5707963267948966)
		goto y
	}
	cP = *D(p.Add(a, v(u(c))+16))
	cQ = *D(p.Add(a, v(u(c))+8))
	if base.F64_gt(cP, cQ) != 0 {
		goto z
	}
	aD = l3
A:
	cR = *D(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 8)))
	if base.F64_ge(cR, d(0)) != 0 {
		goto B
	}
	a9 = d(-1.5707963267948966)
C:
	ba = a9
y:
	*D(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 8))) = ba
	s = 1
	goto a
v:
	s = 0
	goto a
h:
	aQ = 0
	*J(p.Add(a, v(u(c))+16)) = aQ
	*J(p.Add(a, v(u(c))+8)) = aQ
	aE = 16
	aF = 8
	bN = m.G0
	aG = 80
	g = bN - aG
	m.G0 = g
	bb = *D(p.Add(a, u(l0)))
	cS = Fn11986(m, bb)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 72, 8))) = cS
	cT = Fn11987(m, bb)
	a = m.M
	*D(p.Add(a, v(u(g))+64)) = cT
	bc = *D(p.Add(a, u(l5)))
	cU = Fn11986(m, bc)
	a = m.M
	*D(p.Add(a, v(u(g))+56)) = cU
	cV = Fn11987(m, bc)
	a = m.M
	*D(p.Add(a, v(u(g))+48)) = cV
	bd = *D(p.Add(a, u(l1)))
	cW = Fn11987(m, bd)
	a = m.M
	*D(p.Add(a, v(u(g))+40)) = cW
	be = *D(p.Add(a, u(l6)))
	cX = Fn11987(m, be)
	a = m.M
	*D(p.Add(a, v(u(g))+32)) = cX
	cY = Fn11986(m, bd)
	a = m.M
	*D(p.Add(a, v(u(g))+24)) = cY
	cZ = Fn11986(m, be)
	a = m.M
	*D(p.Add(a, v(u(g))+16)) = cZ
	c0 = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	c1 = Fn11989(m, c0)
	a = m.M
	*D(p.Add(a, v(u(g))+8)) = c1
	c2 = *D(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 8)))
	c3 = Fn11989(m, c2)
	a = m.M
	*D(p.Add(a, u(g))) = c3
	bO = Fn30079(m, l0, l2, l5, l7, g+64, g+72, g+40, g+24, g+48, g+56, g+32, g+aE, g+aF, g, c+aE, c+aF)
	a = m.M
	m.G0 = g + aG
	bP = m.G0
	aH = 16
	W = bP - aH
	m.G0 = W
	bQ = Fn29441(m, c+304, c+312, W+15)
	a = m.M
	m.G0 = W + aH
	if bQ == 0 {
		goto D
	}
	c4 = *D(p.Add(a, v(u(c))+16))
	*D(p.Add(a, base.MemoryEA(m, v(u(l10)), 0, 8))) = c4
	t = *D(p.Add(a, v(u(c))+8))
	aR = base.I64_reinterpret_f64(t)
	y = base.I32_wrap_i64(j(v(aR)>>32)) & 2147483647
	if u(y) < 1141899264 {
		goto E
	}
	if base.F64_ne(t, t) != 0 {
		ac = t
		goto d
	}
	ad = base.F64_copysign(d(1.5707963267948966), t)
i:
	*D(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 8))) = ad
	s = 1
	goto a
w:
	a8 = d(3.141592653589793)
	goto x
z:
	aD = l1
	goto A
B:
	a9 = d(1.5707963267948966)
	goto C
D:
	c7 = *D(p.Add(a, v(u(c))+8))
	o = base.F64_mul(base.F64_sub(d(1), aU), c7)
	aS = base.I64_reinterpret_f64(o)
	z = base.I32_wrap_i64(j(v(aS)>>32)) & 2147483647
	if u(z) < 1141899264 {
		goto F
	}
	if base.F64_ne(o, o) != 0 {
		af = o
		goto e
	}
	O = base.F64_copysign(d(1.5707963267948966), o)
j:
	bR = Fn30074(m, e, f, O, o, c+24, c+16, l10, l11)
	a = m.M
	if bR == 0 {
		goto k
	}
	bS = m.G0
	h = bS - 32
	m.G0 = h
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8))) = 0
	bT = i(*B(p.Add(a, v(u(e))+117)))
	if bT != 0 {
		L = 1
		goto f
	}
	ag = Fn29860(m, l0, l10)
	a = m.M
	*D(p.Add(a, v(u(h))+16)) = ag
	P = Fn29860(m, l0, l2)
	a = m.M
	*D(p.Add(a, v(u(h))+8)) = P
	if base.F64_lt(P, d(0)) == 0 {
		ah = ag
		bp = P
		goto G
	}
	bn = base.F64_neg(P)
	*D(p.Add(a, v(u(h))+8)) = bn
	bo = base.F64_neg(ag)
	*D(p.Add(a, v(u(h))+16)) = bo
	ah = bo
	bp = bn
G:
	aK = 1
	if base.F64_ge(ah, d(0)) == 0 {
		goto H
	}
	if base.F64_le(ah, bp) != 0 {
		L = aK
		goto f
	}
H:
	bU = Fn29370(m, h+16, h+24)
	a = m.M
	if bU != 0 {
		L = aK
		goto f
	}
	bV = Fn29370(m, h+16, h+8)
	a = m.M
	L = bV
f:
	m.G0 = h + 32
	if L == 0 {
		goto k
	}
	aL = 1
	bW = m.G0
	k = bW - 32
	m.G0 = k
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 8))) = 0
	bX = i(*B(p.Add(a, v(u(f))+117)))
	if bX != 0 {
		N = aL
		goto g
	}
	ai = Fn29860(m, l5, l10)
	a = m.M
	*D(p.Add(a, v(u(k))+16)) = ai
	Q = Fn29860(m, l5, l7)
	a = m.M
	*D(p.Add(a, v(u(k))+8)) = Q
	if base.F64_lt(Q, d(0)) == 0 {
		aj = ai
		bs = Q
		goto I
	}
	bq = base.F64_neg(Q)
	*D(p.Add(a, v(u(k))+8)) = bq
	br = base.F64_neg(ai)
	*D(p.Add(a, v(u(k))+16)) = br
	aj = br
	bs = bq
I:
	aM = 1
	if base.F64_ge(aj, d(0)) == 0 {
		goto J
	}
	if base.F64_le(aj, bs) != 0 {
		N = aM
		goto g
	}
J:
	bY = Fn29370(m, k+16, k+24)
	a = m.M
	if bY != 0 {
		N = aM
		goto g
	}
	bZ = Fn29370(m, k+16, k+8)
	a = m.M
	N = bZ
g:
	m.G0 = k + 32
	if N != 0 {
		s = aL
		goto a
	}
k:
	b0 = Fn30076(m, e, f, O, o, c+24, c+16, l10, l11)
	a = m.M
	s = b0
	goto a
d:
	ad = ac
	goto i
E:
	if 1071382527 < u(y) {
		goto K
	}
	if 1044381696 <= u(y) {
		l = t
		C = -1
		goto b
	}
	ac = t
	goto d
b:
	ab = base.F64_mul(l, l)
	n = base.F64_mul(ab, ab)
	bf = base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	bg = base.F64_mul(ab, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(y) {
		goto L
	}
	ad = base.F64_sub(l, base.F64_mul(l, base.F64_add(bf, bg)))
	goto i
K:
	w = base.F64_abs(t)
	if 1072889855 < u(y) {
		goto M
	}
	if 1072037887 < u(y) {
		goto N
	}
	l = base.F64_div(base.F64_add(base.F64_add(w, w), d(-1)), base.F64_add(w, d(2)))
	C = 0
	goto b
M:
	if 1073971199 < u(y) {
		goto O
	}
	l = base.F64_div(base.F64_add(w, d(-1.5)), base.F64_add(base.F64_mul(w, d(1.5)), d(1)))
	C = 2
	goto b
N:
	l = base.F64_div(base.F64_add(w, d(-1)), base.F64_add(w, d(1)))
	C = 1
	goto b
O:
	l = base.F64_div(d(-1), w)
	C = 3
	goto b
L:
	aI = C << 3
	c5 = *D(p.Add(a, base.MemoryEA(m, v(u(aI)), 9826080, 8)))
	c6 = *D(p.Add(a, base.MemoryEA(m, v(u(aI)), 9826112, 8)))
	bh = base.F64_sub(c5, base.F64_sub(base.F64_sub(base.F64_mul(l, base.F64_add(bf, bg)), c6), l))
	if aR < 0 {
		goto P
	}
	bi = bh
Q:
	ac = bi
	goto d
P:
	bi = base.F64_neg(bh)
	goto Q
e:
	O = af
	goto j
F:
	if 1071382527 < u(z) {
		goto R
	}
	if 1044381696 <= u(z) {
		q = o
		E = -1
		goto c
	}
	af = o
	goto e
c:
	ae = base.F64_mul(q, q)
	r = base.F64_mul(ae, ae)
	bj = base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	bk = base.F64_mul(ae, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(z) {
		goto S
	}
	O = base.F64_sub(q, base.F64_mul(q, base.F64_add(bj, bk)))
	goto j
R:
	x = base.F64_abs(o)
	if 1072889855 < u(z) {
		goto T
	}
	if 1072037887 < u(z) {
		goto U
	}
	q = base.F64_div(base.F64_add(base.F64_add(x, x), d(-1)), base.F64_add(x, d(2)))
	E = 0
	goto c
T:
	if 1073971199 < u(z) {
		goto V
	}
	q = base.F64_div(base.F64_add(x, d(-1.5)), base.F64_add(base.F64_mul(x, d(1.5)), d(1)))
	E = 2
	goto c
U:
	q = base.F64_div(base.F64_add(x, d(-1)), base.F64_add(x, d(1)))
	E = 1
	goto c
V:
	q = base.F64_div(d(-1), x)
	E = 3
	goto c
S:
	aJ = E << 3
	c8 = *D(p.Add(a, base.MemoryEA(m, v(u(aJ)), 9826080, 8)))
	c9 = *D(p.Add(a, base.MemoryEA(m, v(u(aJ)), 9826112, 8)))
	bl = base.F64_sub(c8, base.F64_sub(base.F64_sub(base.F64_mul(q, base.F64_add(bj, bk)), c9), q))
	if aS < 0 {
		goto W
	}
	bm = bl
X:
	af = bm
	goto e
W:
	bm = base.F64_neg(bl)
	goto X
}
func Fn30783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var al, b, q, r, s, t, w, am, an, x, y, z, ao, ap, A, B i
	var C, aq, ar, D, E, F, G, H, as, d, K, L, h, at, N, O i
	var P, Q, R, au, av, S, T, U, V, aw, ax, W, X, Y, ay, az i
	var Z, aA, c, g, k, aB, e, l, aC, aD, aa, ab, aE, aF, ac, aG i
	var aH, aI, aJ, aK, aL, aM, f, aN, n, ad, o, aO, ae, aP, aQ, aR i
	var aS, aT, aU, aV, aW, aX, af, aY, aZ, a0, a1, a2, a3, a4, a5, a6 i
	var ag, ah, ai, aj, ak, a7, a8, a9 j
	_, _ = a2, a5
	al = m.G0
	b = al - 112
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = l5
	q = b + 96
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	t = base.I32_div_u_s(s, i(24))
	w = r + t<<2
	am = *I(p.Add(a, v(u(l3))+8))
	if am != r {
		goto f
	}
	x = 0
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4))) = x
	*I(p.Add(a, u(q))) = w
	y = b + 88
	z = *I(p.Add(a, v(u(l3))+4))
	ao = *I(p.Add(a, v(u(l3))+16))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 4)))
	A = ao + ap
	B = base.I32_div_u_s(A, i(24))
	C = z + B<<2
	aq = *I(p.Add(a, v(u(l3))+8))
	if aq != z {
		goto h
	}
	D = 0
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = D
	*I(p.Add(a, u(y))) = C
	ag = *J(p.Add(a, v(u(b))+96))
	*J(p.Add(a, v(u(b))+16)) = ag
	ah = *J(p.Add(a, v(u(b))+88))
	*J(p.Add(a, v(u(b))+8)) = ah
	*J(p.Add(a, v(u(b))+64)) = ag
	*J(p.Add(a, v(u(b))+40)) = ah
	E = b + 16
	F = 8
	G = b + F
	H = 32
	as = m.G0
	d = as - H
	m.G0 = d
	K = Fn30985(m, G, E)
	a = m.M
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8))) = ai
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	*J(p.Add(a, u(d))) = aj
	*J(p.Add(a, v(u(d))+8)) = ai
	*J(p.Add(a, v(u(d))+16)) = aj
	if K != 0 {
		goto j
	}
	L = 0
k:
	Fn30986(m, d+F, d, b+H, L, 1)
	a = m.M
	m.G0 = d + 32
	*I(p.Add(a, v(u(b))+64)) = 10842864
	h = 0
	at = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, v(u(b))+80)) = at
	*I(p.Add(a, v(u(b))+76)) = h
	*J(p.Add(a, v(u(b))+68)) = 0
	ak = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(b+52)), 0, 8))) = ak
	*J(p.Add(a, v(u(b))+44)) = ak
	*I(p.Add(a, v(u(b))+40)) = h
	N = b + 32
	O = *I(p.Add(a, v(u(l3))+4))
	P = *I(p.Add(a, v(u(l3))+16))
	Q = base.I32_div_u_s(P, i(24))
	R = O + Q<<2
	au = *I(p.Add(a, v(u(l3))+8))
	if au != O {
		goto l
	}
	S = 0
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4))) = S
	*I(p.Add(a, u(N))) = R
	T = 24
	U = b + T
	V = *I(p.Add(a, v(u(l3))+4))
	aw = *I(p.Add(a, v(u(l3))+16))
	ax = *I(p.Add(a, v(u(l3))+20))
	W = aw + ax
	X = base.I32_div_u_s(W, T)
	Y = V + X<<2
	ay = *I(p.Add(a, v(u(l3))+8))
	if ay != V {
		goto n
	}
	Z = 0
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4))) = Z
	*I(p.Add(a, u(U))) = Y
	aA = *I(p.Add(a, v(u(b))+36))
	c = aA
	g = h
	k = 1
c:
	aB = *I(p.Add(a, v(u(b))+28))
	if c == aB {
		goto p
	}
	e = c + 40
	l = k & 1
	aC = Fn30794(m, c, e, l, l0, l1, l6)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aa = g | aC
	ab = aa & 1
	aE = Fn30795(m, c, e, ab, l, l0, l1, l6)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	ac = 1
	if aE != 0 {
		f = ac
		goto b
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if 2 < u(aG+-2) {
		goto q
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	Fn30796(m, b+64, l0, b+40, aH, c, e, l6, l4, b+108)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	f = ac
b:
	aN = *I(p.Add(a, v(u(b))+36))
	n = aN + 168
	*I(p.Add(a, v(u(b))+36)) = n
	ad = 0
	o = *I(p.Add(a, v(u(b))+32))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if n-aO != 4032 {
		c = n
		g = f
		k = ad
		goto c
	}
	*I(p.Add(a, v(u(b))+32)) = o + 4
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, v(u(b))+36)) = ae
	c = ae
	g = f
	k = ad
	goto c
f:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	x = an + (s-t*24)*168
	goto g
h:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	D = ar + (A-B*24)*168
	goto i
j:
	L = 62 - base.I32_clz(K)<<1
	goto k
l:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	S = av + (P-Q*24)*168
	goto m
n:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	Z = az + (W-X*24)*168
	goto o
d:
	a4 = *I(p.Add(a, v(u(b))+108))
	a5 = Fn30458(m, b+64)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto e
	}
	m.G0 = b + 112
	return a4
a:
	a1 = i(m.ExcTag)
	a9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a2 = Fn30458(m, b+64)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto e
	}
	{
		m.ExcTag = u(a1)
		m.ExcVals[0] = v(a9)
		m.ExcPending = 1
	}
e:
	return 0
p:
	if g&1 != 0 {
		goto r
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 44, 4)))
	aR = m.T0[aQ].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn30775(m, l0, b+40, aR+-1, l6, l4, b+64)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
r:
	aU = *I(p.Add(a, v(u(b))+64))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 44, 4)))
	aW = m.T0[aV].(func(*base.Module, i) i)(m, b+64)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if u(aW) < 2 {
		goto d
	}
	af = *I(p.Add(a, v(u(b))+108))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 28, 4)))
	m.T0[aZ].(func(*base.Module, i, i))(m, af, b+64)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto d
q:
	aJ = Fn30797(m, c, e, ab, l, l0, l1, l6)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		f = aa
		goto b
	}
	Fn30776(m, b+64, c, l6)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(c+60)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 4))) = aM
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = a7
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 8)))
	*J(p.Add(a, v(u(b))+40)) = a8
	f = 0
	goto b
}
func Fn31047(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var al, b, q, r, s, t, w, am, an, x, y, z, ao, ap, A, B i
	var C, aq, ar, D, E, F, G, H, as, d, K, L, h, at, N, O i
	var P, Q, R, au, av, S, T, U, V, aw, ax, W, X, Y, ay, az i
	var Z, aA, c, g, k, aB, e, l, aC, aD, aa, ab, aE, aF, ac, aG i
	var aH, aI, aJ, aK, aL, aM, f, aN, n, ad, o, aO, ae, aP, aQ, aR i
	var aS, aT, aU, aV, aW, aX, af, aY, aZ, a0, a1, a2, a3, a4, a5, a6 i
	var ag, ah, ai, aj, ak, a7, a8, a9 j
	_, _ = a2, a5
	al = m.G0
	b = al - 112
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = l5
	q = b + 96
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	t = base.I32_div_u_s(s, i(24))
	w = r + t<<2
	am = *I(p.Add(a, v(u(l3))+8))
	if am != r {
		goto f
	}
	x = 0
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4))) = x
	*I(p.Add(a, u(q))) = w
	y = b + 88
	z = *I(p.Add(a, v(u(l3))+4))
	ao = *I(p.Add(a, v(u(l3))+16))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 4)))
	A = ao + ap
	B = base.I32_div_u_s(A, i(24))
	C = z + B<<2
	aq = *I(p.Add(a, v(u(l3))+8))
	if aq != z {
		goto h
	}
	D = 0
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = D
	*I(p.Add(a, u(y))) = C
	ag = *J(p.Add(a, v(u(b))+96))
	*J(p.Add(a, v(u(b))+16)) = ag
	ah = *J(p.Add(a, v(u(b))+88))
	*J(p.Add(a, v(u(b))+8)) = ah
	*J(p.Add(a, v(u(b))+64)) = ag
	*J(p.Add(a, v(u(b))+40)) = ah
	E = b + 16
	F = 8
	G = b + F
	H = 32
	as = m.G0
	d = as - H
	m.G0 = d
	K = Fn30985(m, G, E)
	a = m.M
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8))) = ai
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	*J(p.Add(a, u(d))) = aj
	*J(p.Add(a, v(u(d))+8)) = ai
	*J(p.Add(a, v(u(d))+16)) = aj
	if K != 0 {
		goto j
	}
	L = 0
k:
	Fn30986(m, d+F, d, b+H, L, 1)
	a = m.M
	m.G0 = d + 32
	*I(p.Add(a, v(u(b))+64)) = 10842864
	h = 0
	at = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, v(u(b))+80)) = at
	*I(p.Add(a, v(u(b))+76)) = h
	*J(p.Add(a, v(u(b))+68)) = 0
	ak = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(b+52)), 0, 8))) = ak
	*J(p.Add(a, v(u(b))+44)) = ak
	*I(p.Add(a, v(u(b))+40)) = h
	N = b + 32
	O = *I(p.Add(a, v(u(l3))+4))
	P = *I(p.Add(a, v(u(l3))+16))
	Q = base.I32_div_u_s(P, i(24))
	R = O + Q<<2
	au = *I(p.Add(a, v(u(l3))+8))
	if au != O {
		goto l
	}
	S = 0
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4))) = S
	*I(p.Add(a, u(N))) = R
	T = 24
	U = b + T
	V = *I(p.Add(a, v(u(l3))+4))
	aw = *I(p.Add(a, v(u(l3))+16))
	ax = *I(p.Add(a, v(u(l3))+20))
	W = aw + ax
	X = base.I32_div_u_s(W, T)
	Y = V + X<<2
	ay = *I(p.Add(a, v(u(l3))+8))
	if ay != V {
		goto n
	}
	Z = 0
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4))) = Z
	*I(p.Add(a, u(U))) = Y
	aA = *I(p.Add(a, v(u(b))+36))
	c = aA
	g = h
	k = 1
c:
	aB = *I(p.Add(a, v(u(b))+28))
	if c == aB {
		goto p
	}
	e = c + 40
	l = k & 1
	aC = Fn31050(m, c, e, l, l0, l1, l6)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aa = g | aC
	ab = aa & 1
	aE = Fn31051(m, c, e, ab, l, l0, l1, l6)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	ac = 1
	if aE != 0 {
		f = ac
		goto b
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if 2 < u(aG+-2) {
		goto q
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	Fn30796(m, b+64, l0, b+40, aH, c, e, l6, l4, b+108)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	f = ac
b:
	aN = *I(p.Add(a, v(u(b))+36))
	n = aN + 168
	*I(p.Add(a, v(u(b))+36)) = n
	ad = 0
	o = *I(p.Add(a, v(u(b))+32))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if n-aO != 4032 {
		c = n
		g = f
		k = ad
		goto c
	}
	*I(p.Add(a, v(u(b))+32)) = o + 4
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, v(u(b))+36)) = ae
	c = ae
	g = f
	k = ad
	goto c
f:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	x = an + (s-t*24)*168
	goto g
h:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	D = ar + (A-B*24)*168
	goto i
j:
	L = 62 - base.I32_clz(K)<<1
	goto k
l:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	S = av + (P-Q*24)*168
	goto m
n:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	Z = az + (W-X*24)*168
	goto o
d:
	a4 = *I(p.Add(a, v(u(b))+108))
	a5 = Fn30458(m, b+64)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto e
	}
	m.G0 = b + 112
	return a4
a:
	a1 = i(m.ExcTag)
	a9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a2 = Fn30458(m, b+64)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto e
	}
	{
		m.ExcTag = u(a1)
		m.ExcVals[0] = v(a9)
		m.ExcPending = 1
	}
e:
	return 0
p:
	if g&1 != 0 {
		goto r
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 44, 4)))
	aR = m.T0[aQ].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn30775(m, l0, b+40, aR+-1, l6, l4, b+64)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
r:
	aU = *I(p.Add(a, v(u(b))+64))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 44, 4)))
	aW = m.T0[aV].(func(*base.Module, i) i)(m, b+64)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if u(aW) < 2 {
		goto d
	}
	af = *I(p.Add(a, v(u(b))+108))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 28, 4)))
	m.T0[aZ].(func(*base.Module, i, i))(m, af, b+64)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto d
q:
	aJ = Fn31052(m, c, e, ab, l, l0, l1, l6)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		f = aa
		goto b
	}
	Fn30776(m, b+64, c, l6)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(c+60)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 4))) = aM
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = a7
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 8)))
	*J(p.Add(a, v(u(b))+40)) = a8
	f = 0
	goto b
}
func Fn36781(m *base.Module, l0 int32) int64 {
	a := m.M
	var s, E, c, F, t, G, H, w, K, L, N, O, P, Q, R, S i
	var x, T, U, V, W, X, Y, n, d, Z, aa, ab, k, ac, ad, ae i
	var af, ag, o, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, q, as i
	var at, au, av, e, aw, y, ax, ay, az, aA, f, aB, z, aC, aD, aE i
	var aF, aG, aH, r, A, aI, aJ, aK, g, aL, C, aM i
	var D, aN, aO, aP, aQ, l, h j
	_, _ = at, aG
	s = 0
	E = m.G0
	c = E - 48
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))) = b(s)
	*I(p.Add(a, v(u(c))+40)) = s
	*I(p.Add(a, v(u(c))+36)) = 15060140
	*J(p.Add(a, v(u(c))+28)) = 0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 144, 4)))
	w = m.T0[H].(func(*base.Module, i, i) i)(m, t, c+28)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = m.G1
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+384)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8964, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 72, 4)))
	if P != 3 {
		goto g
	}
	Q = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(Q)
	h = 0
b:
	g = c + 28
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 1))))
	if aL != 1 {
		goto h
	}
	C = 0
	*I(p.Add(a, v(u(g))+12)) = C
	*B(p.Add(a, v(u(g))+16)) = b(C)
	aM = *I(p.Add(a, u(g)))
	Fn9058(m, aM)
	a = m.M
	*J(p.Add(a, u(g))) = 0
h:
	m.G0 = c + 48
	return h
d:
	aG = Fn35208(m, c+16)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto c
	}
	r = *I(p.Add(a, v(u(c))+20))
	A = 0
	*I(p.Add(a, v(u(c))+20)) = A
	if r == A {
		h = l
		goto b
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 4, 4)))
	m.T0[aJ].(func(*base.Module, i))(m, r)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto c
	}
	h = l
	goto b
i:
	aD = Fn37138(m, an, am, aq, c+15)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto c
	}
	if aD == 0 {
		goto j
	}
	aF = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(aF)
	l = 0
	goto d
a:
	aA = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	f = c + 28
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))))
	if aB != 1 {
		goto k
	}
	z = 0
	*I(p.Add(a, v(u(f))+12)) = z
	*B(p.Add(a, v(u(f))+16)) = b(z)
	aC = *I(p.Add(a, u(f)))
	Fn9058(m, aC)
	a = m.M
	*J(p.Add(a, u(f))) = 0
k:
	{
		m.ExcTag = u(aA)
		m.ExcVals[0] = v(aP)
		m.ExcPending = 1
	}
c:
	return 0
g:
	R = *I(p.Add(a, v(u(l0))+116))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(x)
	D = 0
	if x != 0 {
		h = D
		goto b
	}
	if w != 0 {
		goto l
	}
	T = *I(p.Add(a, u(l0)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 664, 4)))
	V = m.T0[U].(func(*base.Module, i) i)(m, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = V
	Fn52178(m, 3037, 0, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(Y)
	h = D
	goto b
l:
	n = 0
	*I(p.Add(a, v(u(c))+24)) = n
	*I(p.Add(a, v(u(c))+20)) = n
	d = Fn9012(m, 48)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		e = n
		goto e
	}
	aa = m.G1
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa+384)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = k
	base.MemoryFill(m, d+4, i(0), i(40))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4))) = ac
	*I(p.Add(a, v(u(k))+184)) = d
	*I(p.Add(a, v(u(c))+16)) = d
	ad = m.G1
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad+384)), 0, 4)))
	af = *I(p.Add(a, u(l0)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 664, 4)))
	o = m.T0[ag].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		q = k
		goto f
	}
	ai = Fn36553(m, ae, o, w, c+24, c+20, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		q = o
		goto f
	}
	if ai == 0 {
		goto m
	}
	ak = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(ak)
	l = 0
	goto d
e:
	aw = i(m.ExcTag)
	aO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	y = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = y
	if e == y {
		goto n
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	m.T0[ay].(func(*base.Module, i))(m, e)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto c
	}
n:
	{
		m.ExcTag = u(aw)
		m.ExcVals[0] = v(aO)
		m.ExcPending = 1
	}
	goto a
f:
	as = i(m.ExcTag)
	aN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	at = Fn35208(m, c+16)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		e = q
		goto e
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	{
		m.ExcTag = u(as)
		m.ExcVals[0] = v(aN)
		m.ExcPending = 1
	}
	e = av
	goto e
m:
	al = 0
	*B(p.Add(a, v(u(c))+15)) = b(al)
	am = *I(p.Add(a, v(u(c))+20))
	an = *I(p.Add(a, v(u(c))+24))
	ao = *I(p.Add(a, u(l0)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 664, 4)))
	aq = m.T0[ap].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		q = o
		goto f
	}
	goto i
j:
	aQ = j(*B(p.Add(a, v(u(c))+15)))
	l = aQ
	goto d
}
func Fn36817(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, c, O, t, P, Q, w, R, S, T, U, V, W, X, Y, Z i
	var aa, x, ab, y, l, d, ac, ad, ae, g, af, ag, ah, ai, aj, n i
	var ak, al, am, z, an, A, ao, ap, aq, ar, as, C, at, D, E, au i
	var av, aw, ax, F, ay, G, az, o, H, aA, aB, aC, q, aD, aE, aF i
	var aG, e, aH, J, aI, aJ, aK, h, r, K, aL, aM, aN, f, aO, aP i
	var s, L, aQ, aR, aS, k i
	var aT, aU, aV j
	_, _ = aE, aO
	N = m.G0
	c = N - 32
	m.G0 = c
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 144, 4)))
	w = m.T0[Q].(func(*base.Module, i, i) i)(m, t, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *I(p.Add(a, v(u(l0))+116))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 106, 1))))
	if U != 1 {
		goto h
	}
	V = 1
	*B(p.Add(a, v(u(l0))+106)) = b(V)
	k = 0
b:
	m.G0 = c + 32
	return k
a:
	return 0
h:
	if w != 0 {
		goto i
	}
	W = *I(p.Add(a, u(l0)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 664, 4)))
	Y = m.T0[X].(func(*base.Module, i) i)(m, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = Y
	Fn52178(m, 3037, 0, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	x = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(x)
	if x != 0 {
		y = 0
		goto j
	}
	ab = Fn9923(m, l0)
	a = m.M
	y = ab
j:
	k = y
	goto b
i:
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l
	*I(p.Add(a, v(u(c))+24)) = l
	d = Fn9012(m, 48)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		e = l
		goto c
	}
	ad = m.G1
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad+384)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = g
	base.MemoryFill(m, d+4, i(0), i(40))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4))) = af
	*I(p.Add(a, v(u(g))+184)) = d
	*I(p.Add(a, v(u(c))+20)) = d
	ag = m.G1
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag+384)), 0, 4)))
	ai = *I(p.Add(a, u(l0)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 664, 4)))
	n = m.T0[aj].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		q = g
		goto d
	}
	al = Fn36553(m, ah, n, w, c+28, c+24, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		q = n
		goto d
	}
	if al == 0 {
		goto k
	}
	z = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(z)
	if z != 0 {
		A = 0
		goto l
	}
	an = Fn9923(m, l0)
	a = m.M
	A = an
l:
	f = A
e:
	aO = Fn35208(m, c+20)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(c))+24))
	L = 0
	*I(p.Add(a, v(u(c))+24)) = L
	if s == L {
		k = f
		goto b
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 4, 4)))
	m.T0[aR].(func(*base.Module, i))(m, s)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	k = f
	goto b
f:
	r = *I(p.Add(a, v(u(c))+16))
	K = 0
	*I(p.Add(a, v(u(c))+16)) = K
	if r == K {
		f = h
		goto e
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 4, 4)))
	m.T0[aM].(func(*base.Module, i))(m, r)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	f = h
	goto e
c:
	aH = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	J = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = J
	if e == J {
		goto m
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 4, 4)))
	m.T0[aJ].(func(*base.Module, i))(m, e)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
m:
	{
		m.ExcTag = u(aH)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
	goto a
n:
	h = G
	goto f
d:
	aD = i(m.ExcTag)
	aU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aE = Fn35208(m, c+20)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		e = q
		goto c
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(aU)
		m.ExcPending = 1
	}
	e = aG
	goto c
k:
	*I(p.Add(a, v(u(c))+16)) = 0
	ao = *I(p.Add(a, v(u(c))+28))
	ap = *I(p.Add(a, u(l0)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 732, 4)))
	ar = m.T0[aq].(func(*base.Module, i, i, i, i) i)(m, l0, ao, c+24, c+16)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto g
	}
	if ar == 0 {
		goto o
	}
	C = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(C)
	if C != 0 {
		D = 0
		goto p
	}
	at = Fn9923(m, l0)
	a = m.M
	D = at
p:
	h = D
	goto f
g:
	az = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	H = 0
	*I(p.Add(a, v(u(c))+16)) = H
	if o == H {
		goto q
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 4, 4)))
	m.T0[aB].(func(*base.Module, i))(m, o)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
q:
	{
		m.ExcTag = u(az)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
	q = n
	goto d
o:
	E = *I(p.Add(a, v(u(c))+16))
	if E == 0 {
		au = 1
		*B(p.Add(a, v(u(l0))+106)) = b(au)
		f = 0
		goto e
	}
	av = *I(p.Add(a, v(u(c))+28))
	aw = Fn36558(m, av, E, l1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto g
	}
	if aw == 0 {
		h = l1
		goto f
	}
	F = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(F)
	if F != 0 {
		G = 0
		goto r
	}
	ay = Fn9923(m, l0)
	a = m.M
	G = ay
r:
	goto n
	goto a
}
func Fn39658(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ax, e, f, l, ay, F, G, H, K, L, x, N, O, n, az, y i
	var aA, P, aB, aC, aD, aE, g, h, Q, aF, aG, aH, aI, c, R, aJ i
	var aK, aL, aM, aN, r, S, aO, aP, aQ, aR, s, T, aS, aT, aU, aV i
	var d, k, U, V, W, X, Y, t, aW, Z, aa, ab, ac, o, aX, ad i
	var ae, af, z, aY, ag, ah, A, ai, aj, ak, aZ, al, a0, a1, a2, a3 i
	var C, am, an, D, E, a4, a5, a6, a7, ao, ap, q, a8, aq, ar, w i
	var a9, as, at, au, av i
	var ba, bb, aw, bc, bd, be, bf, bg, bh, bi, bj, bk j
	_, _, _, _ = aW, aX, a8, a9
	ax = m.G0
	e = ax - 32
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = 3
	ba = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*J(p.Add(a, u(l2))) = ba
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(l3+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8))) = bb
	f = l2 + 56
	l = 0
h:
	if l == 8 {
		goto i
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+l)), 0, 4)))
	switch ay + 1 {
	case 0:
		goto j
	default:
	case 2:
		goto k
	}
	if l != 0 {
		goto l
	}
	L = 40
m:
	x = l3 + L
	bi = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = bi
	N = 16
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(x+N)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+N)), 0, 8))) = bj
	O = 8
	bk = *J(p.Add(a, base.MemoryEA(m, v(u(x+O)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+O)), 0, 8))) = bk
b:
	f = f + 64
	l = l + 4
	goto h
n:
	n = Fn39690(m, l0)
	a = m.M
	az = base.B2i32(n == 2)
	y = Fn39690(m, l1)
	a = m.M
	aA = base.B2i32(y == 2)
	if n == 2 {
		g = 0
		goto o
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 12, 4)))
	aD = Fn39686(m, l5)
	a = m.M
	aE = Fn30039(m, l5, aB, aC, aD)
	a = m.M
	g = aE
o:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 28, 4)))
	if y == 2 {
		c = 0
		goto p
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4)))
	aH = Fn39688(m, l5)
	a = m.M
	aI = Fn30039(m, l5, aF, aG, aH)
	a = m.M
	c = aI
p:
	if c*h == -1 {
		goto q
	}
	R = 0
	if az|aA != 0 {
		r = R
		goto r
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 12, 4)))
	aL = Fn39688(m, l5)
	a = m.M
	aM = Fn39686(m, l5)
	a = m.M
	aN = Fn30039(m, l5, aK, aL, aM)
	a = m.M
	r = aN
r:
	if n == 2 {
		s = R
		goto s
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4)))
	aQ = Fn39686(m, l5)
	a = m.M
	aR = Fn30039(m, l5, aO, aP, aQ)
	a = m.M
	s = aR
s:
	if y == 2 {
		d = 0
		goto t
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	aU = Fn39688(m, l5)
	a = m.M
	aV = Fn30039(m, l5, aS, aT, aU)
	a = m.M
	d = aV
t:
	k = base.B2i32(c == 0) & base.B2i32(d*h != 1)
	if s == h {
		goto c
	}
	if s == c {
		goto c
	}
	if c|h != 0 {
		goto d
	}
	if s == -1 {
		goto d
	}
c:
	if base.B2i32(r != 0)|k != 0 {
		goto u
	}
	U = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = U
	*I(p.Add(a, v(u(l2))+32)) = U
	return
i:
	m.G0 = e + 32
	goto n
j:
	H = 8
	au = 16
	K = e + au
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = 0
	Fn29578(m, e+H)
	a = m.M
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+au)), 0, 8))) = bf
	bg = *J(p.Add(a, u(K)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+H)), 0, 8))) = bg
	bh = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = bh
	goto b
k:
	F = 8
	av = 16
	G = e + av
	aw = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = aw
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = aw
	Fn29578(m, e+F)
	a = m.M
	bc = *J(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+av)), 0, 8))) = bc
	bd = *J(p.Add(a, u(G)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+F)), 0, 8))) = bd
	be = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = be
	goto b
l:
	L = 64
	goto m
a:
	return
q:
	if n == 2 {
		C = 0
		goto v
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 8, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 12, 4)))
	a2 = Fn39686(m, l5)
	a = m.M
	a3 = Fn30039(m, l5, a0, a1, a2)
	a = m.M
	C = a3
v:
	if C != h {
		goto e
	}
	if g != 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = 3
	am = 1
	if c == am {
		goto x
	}
	an = 2
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = an
	return
d:
	ag = 1
	if d == ag {
		goto z
	}
	ah = ag
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = ah
	A = 1
	if c == A {
		goto B
	}
	ai = 2
C:
	if h == 1 {
		goto D
	}
	aj = ai
E:
	if k != 0 {
		goto F
	}
	ak = aj
G:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = ak
	if k != 0 {
		goto a
	}
	aZ = 1
	*B(p.Add(a, v(u(l2))+20)) = b(aZ)
	return
u:
	if g != 0 {
		goto H
	}
	V = 3
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = V
	W = 1
	if d == W {
		goto I
	}
	X = W
J:
	if k != 0 {
		goto K
	}
	Y = X
L:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = Y
	return
H:
	if g != r {
		goto f
	}
	if d*g == -1 {
		goto f
	}
	t = 1
	aW = base.B2i32(d == t)
	if d == t {
		goto M
	}
	Z = 2
N:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = Z
	if d == t {
		goto O
	}
	aa = 1
P:
	if k != 0 {
		goto Q
	}
	ab = aa
R:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = ab
	return
I:
	X = 2
	goto J
K:
	Y = V
	goto L
f:
	ac = 0 - d
	if r != ac {
		goto S
	}
	o = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 1))) = b(o)
	aX = base.B2i32(d == o)
	if d == o {
		goto T
	}
	ad = 2
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = ad
	if d == o {
		goto V
	}
	ae = 1
W:
	*I(p.Add(a, v(u(l2))+32)) = ae
	return
M:
	Z = t
	goto N
O:
	aa = 2
	goto P
Q:
	ab = 3
	goto R
S:
	if g != ac {
		goto a
	}
	af = 1
	if d == af {
		goto X
	}
	z = af
Y:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = z
	*I(p.Add(a, v(u(l2))+32)) = z
	if k == 0 {
		goto Z
	}
	*I(p.Add(a, v(u(l2))+96)) = 3
	return
T:
	ad = o
	goto U
V:
	ae = 2
	goto W
X:
	z = 2
	goto Y
Z:
	aY = 1
	*B(p.Add(a, v(u(l2))+20)) = b(aY)
	return
z:
	ah = 2
	goto A
B:
	ai = A
	goto C
D:
	aj = A
	goto E
F:
	ak = 3
	goto G
e:
	if C != c {
		goto g
	}
	if n == 2 {
		goto aa
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 12, 4)))
	a6 = Fn39688(m, l5)
	a = m.M
	a7 = Fn39686(m, l5)
	a = m.M
	ao = Fn30039(m, l5, a5, a6, a7)
	a = m.M
	if ao != 0 {
		goto ab
	}
aa:
	ap = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = ap
	*I(p.Add(a, v(u(l2))+32)) = ap
	return
w:
	if g != c {
		goto e
	}
	D = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 1))) = b(D)
	if c == D {
		goto ac
	}
	E = 2
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = E
	*I(p.Add(a, v(u(l2))+32)) = E
	return
x:
	an = am
	goto y
ac:
	E = D
	goto ad
g:
	w = 1
	a9 = base.B2i32(c == w)
	if c == w {
		goto ae
	}
	as = 2
af:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = as
	if c == w {
		goto ag
	}
	at = 1
ah:
	*I(p.Add(a, v(u(l2))+32)) = at
	goto a
ab:
	if ao != c {
		goto g
	}
	q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 1))) = b(q)
	a8 = base.B2i32(c == q)
	if c == q {
		goto ai
	}
	aq = q
aj:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = aq
	if c == q {
		goto ak
	}
	ar = 2
al:
	*I(p.Add(a, v(u(l2))+32)) = ar
	return
ai:
	aq = 2
	goto aj
ak:
	ar = 1
	goto al
ae:
	as = w
	goto af
ag:
	at = 2
	goto ah
}
func Fn41245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, c, q, N, r, ag, h, ah, ai, s, O, y, z, A, aj, ak i
	var al, k, C, D, E, am, P, l, an, ao, Q, ap, R, S, aq, T i
	var F, t, U, V, ar, as, at, w, au, x, av, W, X, Y, Z, aa i
	var f, g, aw, ax, n, o, ay, az, aA, aB, aC, aD, aE, aF, d, aG i
	var aH, aI, aJ, ab, aK, aL, aM, aN, e, aO, aP, aQ, aR, ac, ad, aS i
	var G, H, aT, ae, K i
	var L, aU j
	af = m.G0
	c = af - 32
	m.G0 = c
	L = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = L
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = L
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 8))) = L
	*I(p.Add(a, u(l0))) = l2
	q = l0 + 16
	N = 4
	r = l0 + N
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	h = ag
i:
	if h == l2+N {
		goto j
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	O = ai + s
	y = *I(p.Add(a, base.MemoryEA(m, v(u(ah+i(u(O)>>2)&1073741820)), 0, 4)))
	z = O & 15 * 248
	A = y + z
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 36, 1))))
	if aj != 0 {
		goto d
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 40, 4)))
	if ak != 2 {
		goto k
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 144, 4)))
	if al == 2 {
		goto b
	}
k:
	k = 0
	C = y
	D = y
l:
	if k == 2 {
		goto d
	}
	E = C + z
	am = *I(p.Add(a, base.MemoryEA(m, v(u(E+100)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(E+104)), 0, 4)))
	if P == -1 {
		goto m
	}
	l = P
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l
	an = *I(p.Add(a, base.MemoryEA(m, v(u(E+40)), 0, 4)))
	switch an + -2 {
	case 0, 2:
		goto o
	case 1:
		goto p
	default:
	}
a:
	k = k + 1
	C = C + 104
	D = D + -104
	goto l
c:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 1))) = b(K)
	m.G0 = c + 32
	return l0
b:
	K = 0
	goto c
d:
	ad = *I(p.Add(a, v(u(h))+4))
	if ad == 0 {
		goto q
	}
	aS = Fn31424(m, ad)
	a = m.M
	ae = aS
r:
	h = ae
	goto i
j:
	W = 1
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if X == Y {
		K = W
		goto c
	}
	Z = *I(p.Add(a, v(u(l0))+8))
	aa = *I(p.Add(a, v(u(l0))+4))
	f = aa
s:
	if f != Z {
		goto t
	}
	g = X
u:
	if g != Y {
		goto v
	}
	aw = *I(p.Add(a, v(u(l0))+20))
	ax = *I(p.Add(a, v(u(l0))+16))
	n = aa
w:
	if n == Z {
		K = W
		goto c
	}
	o = ax
x:
	if o == aw {
		goto y
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(o+8)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	if ay != az {
		goto z
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(o+12)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	if aA == aB {
		goto b
	}
z:
	o = o + 16
	goto x
m:
	l = am
	goto n
e:
	at = i(m.ExcTag)
	aU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	w = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if w == 0 {
		goto A
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4))) = w
	au = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	Fn9018(m, w, au-w)
	a = m.M
A:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if x == 0 {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = x
	av = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	Fn9018(m, x, av-x)
	a = m.M
B:
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(aU)
		m.ExcPending = 1
	}
	return 0
p:
	Q = D + z
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(Q+204)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+208)), 0, 4)))
	if R == -1 {
		goto C
	}
	S = R
D:
	if l == S {
		goto a
	}
	aq = *I(p.Add(a, u(l0)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4)))
	F = aq + 4
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if t != 0 {
		goto E
	}
	V = 0
F:
	if V != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+24)) = -1
	ar = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, v(u(c))+20)) = ar
	*I(p.Add(a, v(u(c))+16)) = k
	*I(p.Add(a, v(u(c))+12)) = s
	Fn41249(m, q, c+12)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto e
	}
	goto a
o:
	if l == s {
		goto b
	}
	*I(p.Add(a, v(u(c))+24)) = -1
	*I(p.Add(a, v(u(c))+20)) = l
	*I(p.Add(a, v(u(c))+16)) = k
	*I(p.Add(a, v(u(c))+12)) = s
	Fn41249(m, r, c+12)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto e
	}
	goto a
C:
	S = ap
	goto D
E:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4)))
	if T < U {
		F = t
		goto f
	}
	if !(U < T) {
		V = 1
		goto F
	}
	F = t + 4
	goto f
t:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	aL = *I(p.Add(a, u(f)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	aN = *I(p.Add(a, u(l3)))
	e = aN
G:
	if e != aM {
		goto H
	}
	ac = -1
I:
	*I(p.Add(a, base.MemoryEA(m, v(u(f+12)), 0, 4))) = ac
	f = f + 16
	goto s
v:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	aD = *I(p.Add(a, u(g)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	aF = *I(p.Add(a, u(l3)))
	d = aF
J:
	if d != aE {
		goto K
	}
	ab = -1
L:
	*I(p.Add(a, base.MemoryEA(m, v(u(g+12)), 0, 4))) = ab
	g = g + 16
	goto u
y:
	n = n + 16
	goto w
K:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 4)))
	if aG != aD {
		goto g
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(d+36)), 0, 4)))
	if aH != aC {
		goto g
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(d+40)), 0, 4)))
	if aI == 1 {
		aJ = *I(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 4)))
		ab = aJ
		goto L
	}
g:
	d = d + 80
	goto J
H:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(e+32)), 0, 4)))
	if aO != aL {
		goto h
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(e+36)), 0, 4)))
	if aP != aK {
		goto h
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(e+40)), 0, 4)))
	if aQ == 1 {
		aR = *I(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 4)))
		ac = aR
		goto I
	}
h:
	e = e + 80
	goto G
q:
	G = h
M:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if G != aT {
		G = H
		goto M
	}
	ae = H
	goto r
}
func Fn41452(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, c, q, N, r, ag, h, ah, ai, s, O, y, z, A, aj, ak i
	var al, k, C, D, E, am, P, l, an, ao, Q, ap, R, S, aq, T i
	var F, t, U, V, ar, as, at, w, au, x, av, W, X, Y, Z, aa i
	var f, g, aw, ax, n, o, ay, az, aA, aB, aC, aD, aE, aF, d, aG i
	var aH, aI, aJ, ab, aK, aL, aM, aN, e, aO, aP, aQ, aR, ac, ad, aS i
	var G, H, aT, ae, K i
	var L, aU j
	af = m.G0
	c = af - 32
	m.G0 = c
	L = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = L
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = L
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 8))) = L
	*I(p.Add(a, u(l0))) = l2
	q = l0 + 16
	N = 4
	r = l0 + N
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	h = ag
i:
	if h == l2+N {
		goto j
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	O = ai + s
	y = *I(p.Add(a, base.MemoryEA(m, v(u(ah+i(u(O)>>2)&1073741820)), 0, 4)))
	z = O & 15 * 248
	A = y + z
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 36, 1))))
	if aj != 0 {
		goto d
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 40, 4)))
	if ak != 2 {
		goto k
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 144, 4)))
	if al == 2 {
		goto b
	}
k:
	k = 0
	C = y
	D = y
l:
	if k == 2 {
		goto d
	}
	E = C + z
	am = *I(p.Add(a, base.MemoryEA(m, v(u(E+100)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(E+104)), 0, 4)))
	if P == -1 {
		goto m
	}
	l = P
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l
	an = *I(p.Add(a, base.MemoryEA(m, v(u(E+40)), 0, 4)))
	switch an + -2 {
	case 0, 2:
		goto o
	case 1:
		goto p
	default:
	}
a:
	k = k + 1
	C = C + 104
	D = D + -104
	goto l
c:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 1))) = b(K)
	m.G0 = c + 32
	return l0
b:
	K = 0
	goto c
d:
	ad = *I(p.Add(a, v(u(h))+4))
	if ad == 0 {
		goto q
	}
	aS = Fn31424(m, ad)
	a = m.M
	ae = aS
r:
	h = ae
	goto i
j:
	W = 1
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if X == Y {
		K = W
		goto c
	}
	Z = *I(p.Add(a, v(u(l0))+8))
	aa = *I(p.Add(a, v(u(l0))+4))
	f = aa
s:
	if f != Z {
		goto t
	}
	g = X
u:
	if g != Y {
		goto v
	}
	aw = *I(p.Add(a, v(u(l0))+20))
	ax = *I(p.Add(a, v(u(l0))+16))
	n = aa
w:
	if n == Z {
		K = W
		goto c
	}
	o = ax
x:
	if o == aw {
		goto y
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(o+8)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	if ay != az {
		goto z
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(o+12)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	if aA == aB {
		goto b
	}
z:
	o = o + 16
	goto x
m:
	l = am
	goto n
e:
	at = i(m.ExcTag)
	aU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	w = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if w == 0 {
		goto A
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4))) = w
	au = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	Fn9018(m, w, au-w)
	a = m.M
A:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if x == 0 {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = x
	av = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	Fn9018(m, x, av-x)
	a = m.M
B:
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(aU)
		m.ExcPending = 1
	}
	return 0
p:
	Q = D + z
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(Q+204)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+208)), 0, 4)))
	if R == -1 {
		goto C
	}
	S = R
D:
	if l == S {
		goto a
	}
	aq = *I(p.Add(a, u(l0)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4)))
	F = aq + 4
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if t != 0 {
		goto E
	}
	V = 0
F:
	if V != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+24)) = -1
	ar = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, v(u(c))+20)) = ar
	*I(p.Add(a, v(u(c))+16)) = k
	*I(p.Add(a, v(u(c))+12)) = s
	Fn41456(m, q, c+12)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto e
	}
	goto a
o:
	if l == s {
		goto b
	}
	*I(p.Add(a, v(u(c))+24)) = -1
	*I(p.Add(a, v(u(c))+20)) = l
	*I(p.Add(a, v(u(c))+16)) = k
	*I(p.Add(a, v(u(c))+12)) = s
	Fn41456(m, r, c+12)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto e
	}
	goto a
C:
	S = ap
	goto D
E:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4)))
	if T < U {
		F = t
		goto f
	}
	if !(U < T) {
		V = 1
		goto F
	}
	F = t + 4
	goto f
t:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	aL = *I(p.Add(a, u(f)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	aN = *I(p.Add(a, u(l3)))
	e = aN
G:
	if e != aM {
		goto H
	}
	ac = -1
I:
	*I(p.Add(a, base.MemoryEA(m, v(u(f+12)), 0, 4))) = ac
	f = f + 16
	goto s
v:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	aD = *I(p.Add(a, u(g)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	aF = *I(p.Add(a, u(l3)))
	d = aF
J:
	if d != aE {
		goto K
	}
	ab = -1
L:
	*I(p.Add(a, base.MemoryEA(m, v(u(g+12)), 0, 4))) = ab
	g = g + 16
	goto u
y:
	n = n + 16
	goto w
K:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 4)))
	if aG != aD {
		goto g
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(d+36)), 0, 4)))
	if aH != aC {
		goto g
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(d+40)), 0, 4)))
	if aI == 1 {
		aJ = *I(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 4)))
		ab = aJ
		goto L
	}
g:
	d = d + 80
	goto J
H:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(e+32)), 0, 4)))
	if aO != aL {
		goto h
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(e+36)), 0, 4)))
	if aP != aK {
		goto h
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(e+40)), 0, 4)))
	if aQ == 1 {
		aR = *I(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 4)))
		ac = aR
		goto I
	}
h:
	e = e + 80
	goto G
q:
	G = h
M:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if G != aT {
		G = H
		goto M
	}
	ae = H
	goto r
}
func Fn42385(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var s, e, t, w, x, y, z, A, B, C, E, F, G, H, I, J i
	var K, L, N, O, P, Q, R, S, T, U, V, W, g, h, X, Y i
	var j, Z, l, c, n, o, aa, ab i
	var b, ac, ad, ae, af, ag, f, q, ah, ai, aj, r, ak, al, am, an d
	var ao, ap, aq, ar, as d
	s = m.G0
	e = s - 16
	m.G0 = e
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = b
	t = base.AtomicLoad32_8u(m, i(0), i(18373520))
	if t&1 != 0 {
		goto c
	}
	w = Fn8947(m, 18373520)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto c
	}
	ac = Fn42379(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, 0, 18373512, 8))) = ac
	Fn8949(m, 18373520)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	A = base.AtomicLoad32_8u(m, i(0), i(18373536))
	if A&1 != 0 {
		goto d
	}
	B = Fn8947(m, 18373536)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto d
	}
	ad = Fn42380(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, 0, 18373528, 8))) = ad
	Fn8949(m, 18373536)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
d:
	G = base.AtomicLoad32_8u(m, i(0), i(18373552))
	if G&1 != 0 {
		goto e
	}
	H = Fn8947(m, 18373552)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto e
	}
	ae = Fn42386(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, 0, 18373544, 8))) = ae
	Fn8949(m, 18373552)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
e:
	L = base.AtomicLoad32_8u(m, i(0), i(18373568))
	if L&1 != 0 {
		goto f
	}
	N = Fn8947(m, 18373568)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto f
	}
	af = Fn42387(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, 0, 18373560, 8))) = af
	Fn8949(m, 18373568)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
f:
	R = base.AtomicLoad32_8u(m, i(0), i(18373584))
	if R&1 != 0 {
		goto g
	}
	S = Fn8947(m, 18373584)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto g
	}
	ag = Fn42382(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, 0, 18373576, 8))) = ag
	Fn8949(m, 18373584)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
g:
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	W = 0
	q = *D(p.Add(a, base.MemoryEA(m, 0, 18373512, 8)))
	if base.F64_ge(f, q) == W {
		goto i
	}
	ah = *D(p.Add(a, base.MemoryEA(m, 0, 18373544, 8)))
	if base.F64_le(b, base.F64_neg(ah)) != 0 {
		goto j
	}
	g = 2
k:
	c = g
b:
	n = c*24 + l0
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(n+344)), 0, 8)))
	*D(p.Add(a, v(u(e))+8)) = base.F64_sub(b, ao)
	o = n + 328
	if 4294967289 < u(c+-9) {
		goto l
	}
	Fn42310(m, l0+296, e+8, f, l4, l5)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
h:
	ap = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	aq = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*D(p.Add(a, u(l4))) = base.F64_add(ap, aq)
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	as = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	*D(p.Add(a, u(l5))) = base.F64_add(ar, as)
	m.G0 = e + 16
	return
a:
	return
i:
	if base.F64_ge(f, d(0)) == 0 {
		goto m
	}
	ai = *D(p.Add(a, base.MemoryEA(m, 0, 18373544, 8)))
	if base.F64_le(b, base.F64_neg(ai)) != 0 {
		goto n
	}
	h = 4
o:
	c = h
	goto b
j:
	g = 1
	goto k
m:
	X = 0
	aj = *D(p.Add(a, base.MemoryEA(m, 0, 18373576, 8)))
	r = base.F64_neg(aj)
	if base.F64_ge(f, base.F64_neg(q)) == X {
		goto p
	}
	if base.F64_le(b, r) == 0 {
		goto q
	}
	c = 5
	goto b
n:
	h = 3
	goto o
p:
	if base.F64_le(b, r) == 0 {
		goto r
	}
	c = 9
	goto b
q:
	Y = 0
	ak = *D(p.Add(a, k[20]))
	if base.F64_le(b, base.F64_neg(ak)) != Y {
		c = 6
		goto b
	}
	al = *D(p.Add(a, k[21]))
	if base.F64_le(b, al) != 0 {
		goto s
	}
	j = 8
t:
	c = j
	goto b
s:
	j = 7
	goto t
r:
	Z = 0
	am = *D(p.Add(a, k[20]))
	if base.F64_le(b, base.F64_neg(am)) != Z {
		c = 10
		goto b
	}
	an = *D(p.Add(a, k[21]))
	if base.F64_le(b, an) != 0 {
		goto u
	}
	l = 12
v:
	c = l
	goto b
u:
	l = 11
	goto v
l:
	Fn42266(m, l0+320, e+8, f, l4, l5)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn44238(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, b, w, x, d, y, z, A, c, B, e, C, D, l, E, F i
	var G, f, K, L, N, g, O, P, Q, h, R, T, U, n, o, k i
	var V, W, X, q, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, r i
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, s, av, aw, ax i
	var ay, az, aA, aB, aC, aD i
	var aE, aF j
	_, _, _, _, _, _, _, _, _, _, _ = z, C, E, K, O, R, ad, ah, ap, ar, aC
	t = m.G0
	b = t - 304
	m.G0 = b
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+-12)), 0, 4)))
	d = l0 + x
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 8)))
	y = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 2))))
	if y != 0 {
		goto c
	}
	z = Fn9646(m, b+20, 9359917)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
d:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = aE
	at = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	au = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	if au < 0 {
		goto e
	}
	s = b + 20
f:
	*I(p.Add(a, v(u(b))+8)) = s
	av = Fn9423(m, b+32, 256, 172545, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	ax = i(*S(p.Add(a, v(u(b))+31)))
	if -1 < ax {
		goto g
	}
	ay = *I(p.Add(a, v(u(b))+20))
	az = *I(p.Add(a, v(u(b))+28))
	Fn9018(m, ay, az&2147483647)
	a = m.M
g:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 48, 4)))
	aC = m.T0[aB].(func(*base.Module, i, i, i, i) i)(m, l1, b+32, av, 15060140)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	m.G0 = b + 304
	return 0
c:
	c = Fn15194(m, b+32)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	e = c + 8
	C = Fn9639(m, e, 1027126, 7)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = i(*H(p.Add(a, v(u(d))+104)))
	if l&1 == 0 {
		f = l
		goto h
	}
	E = Fn9639(m, e, 903601, 11)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = i(*H(p.Add(a, v(u(d))+104)))
	f = G
h:
	if f&2 == 0 {
		g = f
		goto i
	}
	K = Fn9639(m, e, 903551, 24)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = i(*H(p.Add(a, v(u(d))+104)))
	g = N
i:
	if g&4 == 0 {
		h = g
		goto j
	}
	O = Fn9639(m, e, 903576, 24)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = i(*H(p.Add(a, v(u(d))+104)))
	h = Q
j:
	if h&8 == 0 {
		n = h
		goto k
	}
	R = Fn9639(m, e, 903534, 16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = i(*H(p.Add(a, v(u(d))+104)))
	n = U
k:
	o = n & 65520
	if o == 0 {
		goto l
	}
	k = Fn9639(m, e, 1476139, 14)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W+-12)), 0, 4)))
	q = k + X
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	*I(p.Add(a, v(u(q))+4)) = Y&-75 | 8
	Z = Fn9639(m, k, 40081, 2)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = Fn8117(m, Z, o)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = Fn9639(m, ab, 1475708, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
l:
	Fn15195(m, b+20, c+12, b+303)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, 0, 9687200, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = r
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(r+-12)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, 32, 9687200, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+aj)), 0, 4))) = ak
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 9686584
	al = *I(p.Add(a, base.MemoryEA(m, 36, 9687200, 4)))
	*I(p.Add(a, v(u(c))+8)) = al
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 55, 1))))
	if -1 < am {
		goto m
	}
	an = *I(p.Add(a, v(u(c))+44))
	ao = *I(p.Add(a, v(u(c))+52))
	Fn9018(m, an, ao&2147483647)
	a = m.M
m:
	*I(p.Add(a, v(u(c))+12)) = 9686480
	ap = Fn8423(m, c+16)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	ar = Fn8075(m, c+64)
	a = m.M
	as = m.ExcPending
	if as == 0 {
		goto d
	}
b:
	return 0
a:
	ag = i(m.ExcTag)
	aF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ah = Fn15197(m, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(aF)
		m.ExcPending = 1
	}
	goto b
e:
	s = at
	goto f
}
func Fn45303(m *base.Module, l0 int32) int32 {
	a := m.M
	var H, b, d, K, o, L, N, q, O, P, r, Q, R, e, T, c i
	var U, V, W, s, t, X, Y, g, h, w, Z, aa, ab, x, k, l i
	var y, ac, ad, ae, z, af, ag, ah, ai, aj, ak, al, f, A, B, am i
	var an, ao, ap, aq, ar, as, at, au, C, D, E, F, av i
	var aw, ax, G, n, ay, az, aA, aB, aC, aD j
	_, _, _, _ = L, O, Q, aj
	H = m.G0
	b = H - 48
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11015632
	d = Fn9646(m, b, 224835)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		e = b
		goto a
	}
	o = d + 12
	L = Fn9646(m, o, 484305)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		e = o
		goto a
	}
	q = d + 24
	O = Fn9646(m, q, 103260)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		e = q
		goto a
	}
	r = d + 36
	Q = Fn9646(m, r, 103345)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		e = r
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
	*J(p.Add(a, v(u(l0))+4)) = 0
	s = 4
	t = l0 + s
	Fn16335(m, t, d, d+48, s)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto e
	}
	k = 48
f:
	l = b + k
	y = -1
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(l+y)), 0, 1))))
	if y < ac {
		goto g
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l+-12)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l+-4)), 0, 4)))
	Fn9018(m, ad, ae&2147483647)
	a = m.M
g:
	z = k + -12
	if z != 0 {
		k = z
		goto f
	}
	af = Fn9646(m, l0+16, 305464)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	ah = Fn9646(m, l0+28, 224841)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = 6
	aj = Fn9646(m, l0+44, 484252)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto h
	}
	G = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 8))) = G
	*J(p.Add(a, v(u(l0))+96)) = G
	*I(p.Add(a, v(u(l0))+64)) = 11015616
	*I(p.Add(a, v(u(l0))+56)) = 4
	*I(p.Add(a, v(u(l0))+92)) = 0
	*I(p.Add(a, v(u(l0))+104)) = l0 + 108
	al = m.G0
	f = al - 32
	A = f + 16
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = n
	B = f + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = n
	ay = *J(p.Add(a, v(u(f))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+68)), 0, 8))) = ay
	az = *J(p.Add(a, u(A)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+76)), 0, 8))) = az
	aA = *J(p.Add(a, u(B)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+84)), 0, 8))) = aA
	m.G0 = b + 48
	return l0
a:
	T = i(m.ExcTag)
	aw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if b == e {
		goto i
	}
	c = e + -12
j:
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(c+11)), 0, 1))))
	if -1 < U {
		goto k
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	Fn9018(m, V, W&2147483647)
	a = m.M
k:
	if c != b {
		c = c + -12
		goto j
	}
i:
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(aw)
		m.ExcPending = 1
	}
d:
	return 0
e:
	Y = i(m.ExcTag)
	ax = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	g = 48
l:
	h = b + g
	w = -1
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(h+w)), 0, 1))))
	if w < Z {
		goto m
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(h+-12)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(h+-4)), 0, 4)))
	Fn9018(m, aa, ab&2147483647)
	a = m.M
m:
	x = g + -12
	if x != 0 {
		g = x
		goto l
	}
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(ax)
		m.ExcPending = 1
	}
	goto d
b:
	au = i(m.ExcTag)
	aD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = t
	C = *I(p.Add(a, u(b)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if D == 0 {
		goto n
	}
	Fn14958(m, C, D)
	a = m.M
	E = *I(p.Add(a, u(b)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	Fn9018(m, F, av-F)
	a = m.M
n:
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(aD)
		m.ExcPending = 1
	}
	goto d
c:
	aq = i(m.ExcTag)
	aC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ar = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 27, 1))))
	if -1 < ar {
		goto o
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	at = *I(p.Add(a, v(u(l0))+24))
	Fn9018(m, as, at&2147483647)
	a = m.M
o:
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(aC)
		m.ExcPending = 1
	}
	goto b
h:
	am = i(m.ExcTag)
	aB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 39, 1))))
	if -1 < an {
		goto p
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	ap = *I(p.Add(a, v(u(l0))+36))
	Fn9018(m, ao, ap&2147483647)
	a = m.M
p:
	{
		m.ExcTag = u(am)
		m.ExcVals[0] = v(aB)
		m.ExcPending = 1
	}
	goto c
}
func Fn46994(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, b, l, n, z, A, B, o, C, D, q, E, F, f, G, H i
	var r, K, L, N, O, P, Q, s, d, t, R, T, g, U, w, h i
	var V, W, X, e, Y, Z, aa, x, ab, ac, ad, ae, af, ag, ah, ai i
	var aj, ak, al, am, c, an, ao, ap, aq i
	var ar, as, at, au j
	_, _, _, _, _ = P, ah, aj, an, ap
	y = m.G0
	b = y - 112
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4))) = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	*I(p.Add(a, v(u(b))+100)) = l
	*I(p.Add(a, v(u(b))+52)) = l0
	base.MemoryFill(m, b+56, i(0), i(40))
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = n
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	*I(p.Add(a, v(u(b))+96)) = z
	*I(p.Add(a, v(u(l0))+184)) = b + 52
	*I(p.Add(a, v(u(b))+48)) = n
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	B = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if B < 0 {
		goto g
	}
	o = l1
h:
	C = Fn46334(m, l, o, 2, b+104)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto d
	}
	q = 1
	if C != 0 {
		c = q
		goto a
	}
	E = Fn46840(m, l0, l1, b+48)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto d
	}
	if E != 0 {
		c = q
		goto a
	}
	f = *I(p.Add(a, v(u(b))+48))
	if f != 0 {
		goto i
	}
	c = 0
a:
	an = Fn46843(m, b+52)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	ap = Fn46335(m, b+100)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	m.G0 = b + 112
	return c
e:
	*I(p.Add(a, v(u(d))+1764)) = t
	*I(p.Add(a, v(u(b))+8)) = 11027476
	al = i(*S(p.Add(a, v(u(b))+43)))
	if -1 < al {
		c = g
		goto a
	}
	am = *I(p.Add(a, v(u(b))+32))
	Fn9058(m, am)
	a = m.M
	c = g
	goto a
d:
	ag = i(m.ExcTag)
	au = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ah = Fn46843(m, b+52)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	aj = Fn46335(m, b+100)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(au)
		m.ExcPending = 1
	}
b:
	return 0
g:
	o = A
	goto h
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4))) = 0
	*J(p.Add(a, v(u(b))+32)) = 0
	*I(p.Add(a, v(u(b))+8)) = 11027476
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G+-48)), 0, 4)))
	r = f + H
	K = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 12, 4)))
	ar = m.T0[L].(func(*base.Module, i) j)(m, r)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto f
	}
	*J(p.Add(a, v(u(b))+24)) = ar
	*J(p.Add(a, v(u(b))+12)) = 8589934593
	O = *I(p.Add(a, base.MemoryEA(m, 0, 17820812, 4)))
	P = Fn12400(m, b+32, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto f
	}
	if O != 0 {
		goto j
	}
	s = 16044116
k:
	*I(p.Add(a, v(u(b))+44)) = s
	d = *I(p.Add(a, v(u(l0))+132))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1764, 4)))
	R = 0
	*I(p.Add(a, v(u(b))+4)) = R
	T = *I(p.Add(a, k[22]))
	*I(p.Add(a, v(u(d))+1764)) = T
	g = Fn46841(m, l0, b+8, b+4, b+3, b+2)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	if g != 0 {
		goto e
	}
	w = *I(p.Add(a, v(u(b))+4))
	if w == 0 {
		goto l
	}
	h = Fn8999(m, w, 10282704, 10282788, -1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	if h != 0 {
		goto m
	}
l:
	*I(p.Add(a, u(l3))) = 0
	goto e
f:
	ad = i(m.ExcTag)
	at = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 11027476
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	if -1 < ae {
		goto n
	}
	af = *I(p.Add(a, v(u(b))+32))
	Fn9058(m, af)
	a = m.M
n:
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(at)
		m.ExcPending = 1
	}
	goto d
j:
	s = 16043996
	goto k
c:
	ac = i(m.ExcTag)
	as = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 1764, 4))) = t
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(as)
		m.ExcPending = 1
	}
	goto f
m:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 236, 4)))
	e = m.T0[X].(func(*base.Module, i) i)(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	*I(p.Add(a, u(l3))) = e
	if e != 0 {
		goto o
	}
	x = 0
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = x
	Fn46851(m, l0, b+108)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	goto e
o:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z+-48)), 0, 4)))
	x = e + aa
	goto p
}
func Fn47724(m *base.Module, l0 int32) {
	a := m.M
	var V, c, W, X, Y, Z, d, aa, ab, l, G, ac, n, H, f, K i
	var o, ad, ae, af, L, g, ag, q, r, ah, ai, s, N, h, O, t i
	var P, w, aj, x, y, ak, z, A, al, am, an, ao, ap, aq, ar, as i
	var at, au, av, aw, C, Q, R, D, e, E, ax, ay, az, F, T, aA i
	var U i
	var aB, aC j
	_, _, _, _, _, _ = W, al, ao, ar, at, av
	V = m.G0
	c = V - 64
	m.G0 = c
	W = Fn47710(m, c+28, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 236, 4))) = 0
	Fn47720(m, l0, c+28)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Z = *I(p.Add(a, v(u(l0))+12))
	if Z == 0 {
		goto d
	}
	d = Fn9626(m, c+12)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = 0
	G = Fn64572(m, ab, 65536, l, l)
	a = m.M
	if G == l {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = 2
h:
	ac = *I(p.Add(a, u(d)))
	n = 0
	H = Fn64572(m, ac, 2, n, n)
	a = m.M
	if H == n {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = 10025
i:
	f = 0
j:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[23]))), 0, 1))))
	if K == 47 {
		goto e
	}
	if K == 92 {
		goto e
	}
	f = f + -1
	goto j
a:
	return
d:
	av = Fn47715(m, c+28)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	C = *I(p.Add(a, v(u(l0))+224))
	Q = *I(p.Add(a, v(u(l0))+228))
	if C == Q {
		U = C
		goto k
	}
	R = Q
	D = C
l:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if e == 0 {
		F = R
		goto m
	}
	E = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 60, 1))) = b(E)
	*B(p.Add(a, v(u(e))+32)) = b(E)
	*B(p.Add(a, v(u(e))+8)) = b(E)
	*I(p.Add(a, v(u(e))+36)) = 11027416
	ax = i(*S(p.Add(a, v(u(e))+55)))
	if -1 < ax {
		goto n
	}
	ay = *I(p.Add(a, v(u(e))+44))
	Fn9058(m, ay)
	a = m.M
n:
	Fn9018(m, e, 72)
	a = m.M
	az = *I(p.Add(a, v(u(l0))+228))
	F = az
m:
	T = D + 4
	if T != F {
		R = F
		D = T
		goto l
	}
	aA = *I(p.Add(a, v(u(l0))+224))
	U = aA
k:
	*I(p.Add(a, v(u(l0))+228)) = U
	m.G0 = c + 64
	return
o:
	at = Fn9629(m, d)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto d
b:
	aq = i(m.ExcTag)
	aC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ar = Fn47715(m, c+28)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(aC)
		m.ExcPending = 1
	}
	goto a
e:
	o = 0
	if f != -17 {
		g = o
		goto c
	}
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[24]))), 0, 1))))
	if ad != 112 {
		g = o
		goto c
	}
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[25]))), 0, 1))))
	if ae != 108 {
		g = o
		goto c
	}
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[26]))), 0, 1))))
	if af == 95 {
		goto p
	}
	L = 0
q:
	g = L
c:
	if g == 0 {
		goto f
	}
	ag = *I(p.Add(a, u(d)))
	q = 0
	r = Fn64572(m, ag, 512, q, q)
	a = m.M
	if r == q {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = g
	ah = Fn9478(m, g)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = ah
f:
	ai = *I(p.Add(a, u(d)))
	s = 0
	N = Fn64572(m, ai, 128, s, s)
	a = m.M
	if N == s {
		goto r
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = 155
r:
	h = 50
s:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[27]))), 0, 1))))
	if O == 47 {
		goto g
	}
	if O == 92 {
		goto g
	}
	t = -1
	P = h + t
	if P != t {
		h = P
		goto s
	}
	w = t
t:
	aj = *I(p.Add(a, u(d)))
	x = 0
	y = Fn64572(m, aj, 64, x, x)
	a = m.M
	if y == x {
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = 49 - w
	*I(p.Add(a, u(y))) = w + 510381
u:
	ak = *I(p.Add(a, u(d)))
	z = 0
	A = Fn64572(m, ak, 256, z, z)
	a = m.M
	if A == z {
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = 8
	*I(p.Add(a, u(A))) = 259016
v:
	al = Fn9627(m, d, 10025, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto w
	}
	goto o
p:
	L = 305676
	goto q
w:
	an = i(m.ExcTag)
	aB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ao = Fn9629(m, d)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(aB)
		m.ExcPending = 1
	}
	goto b
g:
	w = h
	goto t
}
func Fn48599(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, c, b, y, h, z, A, B, C, D, d, E, k, F, l, G i
	var H, K, L, N, O, P, e, Q, n, R, o, T, U, V, W, X i
	var Y, Z, f, aa, q, ab, r, ac, ad, ae, af, ag, ah, ai, g, aj i
	var s, ak, t, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax i
	var ay, az, aA, w, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM i
	var aN i
	var aO, aP, aQ, aR j
	_, _, _, _, _, _, _, _, _ = E, Q, aa, aj, ax, az, aD, aK, aM
	x = m.G0
	c = x - 176
	m.G0 = c
	b = Fn23158(m, c+24)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	h = b + 8
	z = Fn9639(m, h, 1509498, 21)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn9639(m, z, 1544685, 15)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 47, 1))))
	E = base.B2i32(d < 0)
	if d < 0 {
		goto c
	}
	k = l0 + 36
d:
	F = *I(p.Add(a, v(u(l0))+40))
	if d < 0 {
		goto e
	}
	l = d
f:
	G = Fn9639(m, B, k, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn9639(m, G, 1536772, 2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9639(m, K, 1544670, 14)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 59, 1))))
	Q = base.B2i32(e < 0)
	if e < 0 {
		goto g
	}
	n = l0 + 48
h:
	R = *I(p.Add(a, v(u(l0))+52))
	if e < 0 {
		goto i
	}
	o = e
j:
	T = Fn9639(m, N, n, o)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = Fn9639(m, T, 1536772, 2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn9639(m, V, 1544544, 14)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 71, 1))))
	aa = base.B2i32(f < 0)
	if f < 0 {
		goto k
	}
	q = l0 + 60
l:
	ab = *I(p.Add(a, v(u(l0))+64))
	if f < 0 {
		goto m
	}
	r = f
n:
	ac = Fn9639(m, X, q, r)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn9639(m, ac, 1536772, 2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn9639(m, ae, 1544601, 15)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 83, 1))))
	aj = base.B2i32(g < 0)
	if g < 0 {
		goto o
	}
	s = l0 + 72
p:
	ak = *I(p.Add(a, v(u(l0))+76))
	if g < 0 {
		goto q
	}
	t = g
r:
	al = Fn9639(m, ag, s, t)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = Fn9639(m, al, 1536772, 2)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = Fn9639(m, an, 1536793, 15)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 8)))
	ar = Fn8127(m, ap, aO)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = Fn9639(m, ar, 1536772, 2)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = Fn9639(m, at, 1544472, 15)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	aP = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 8)))
	ax = Fn8127(m, av, aP)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = Fn9639(m, h, 10484, 2)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	w = 12
	Fn23159(m, c+w, b+w, c+175)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if -1 < aF {
		goto s
	}
	aG = *I(p.Add(a, u(l1)))
	Fn9058(m, aG)
	a = m.M
s:
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8)))
	*J(p.Add(a, u(l1))) = aR
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 4))) = aH
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = 10274716
	*I(p.Add(a, u(b))) = 10274676
	*I(p.Add(a, v(u(b))+12)) = 10275044
	*I(p.Add(a, v(u(b))+8)) = 10274696
	aI = i(*S(p.Add(a, v(u(b))+55)))
	if -1 < aI {
		goto t
	}
	aJ = *I(p.Add(a, v(u(b))+44))
	Fn9058(m, aJ)
	a = m.M
t:
	*I(p.Add(a, v(u(b))+12)) = 9686480
	aK = Fn8423(m, b+16)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	aM = Fn8075(m, b+64)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	m.G0 = c + 176
	return
a:
	aC = i(m.ExcTag)
	aQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aD = Fn23160(m, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(aQ)
		m.ExcPending = 1
	}
b:
	return
c:
	k = D
	goto d
e:
	l = F
	goto f
g:
	n = P
	goto h
i:
	o = R
	goto j
k:
	q = Z
	goto l
m:
	r = ab
	goto n
o:
	s = ai
	goto p
q:
	t = ak
	goto r
}
func Fn49851(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, C, r, D, s, t, E, F, G, w, x, H, K, y, L, N i
	var O, P, z, Q, R, T, V, W, e, n, X, Y, Z, aa, ab, ac i
	var ad, ae, h, d, af, ag, ah, ai, aj, ak, f, o, al, am, an, ao i
	var ap, aq, ar, as, k, at, au, av, aw, ax, ay, g, q, az, aA, aB i
	var aC, aD, aE, aF, aG, l, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ i
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, c i
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be j
	A = i(*B(p.Add(a, base.MemoryEA(m, 0, 17818900, 1))))
	if A != 0 {
		goto f
	}
	C = *I(p.Add(a, base.MemoryEA(m, 0, 18385916, 4)))
	if u(C) < 80021 {
		goto g
	}
f:
	r = 1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 155, 1))))
	if s < 0 {
		goto h
	}
	t = s
i:
	E = Fn47988(m, l1, 15, l0+144, base.B2i32(t == 0))
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		c = r
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 167, 1))))
	if w < 0 {
		goto j
	}
	x = w
k:
	H = Fn47988(m, l1, 16, l0+156, base.B2i32(x == 0))
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H != 0 {
		c = r
		goto b
	}
g:
	y = 1
	a5 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	L = Fn47984(m, l1, 0, a5)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		c = y
		goto b
	}
	O = Fn47988(m, l1, 2, l0+16, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		c = y
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 60, 4)))
	a6 = m.T0[R].(func(*base.Module, i) j)(m, z)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 48, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if n == 0 {
		goto l
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 106, 1))))
	Z = X & (Y ^ -1)
	*B(p.Add(a, u(n))) = b(Z)
	aa = *I(p.Add(a, u(l1)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 48, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	h = ac
c:
	d = 1
	af = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 32, 4)))
	ah = m.T0[ag].(func(*base.Module, i, j, i) i)(m, h, a6, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		c = d
		goto b
	}
	a7 = j(*I(p.Add(a, v(u(l0))+120)))
	aj = *I(p.Add(a, u(l1)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 48, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 12, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if o == 0 {
		goto m
	}
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 106, 1))))
	an = al & (am ^ -1)
	*B(p.Add(a, u(o))) = b(an)
	ao = *I(p.Add(a, u(l1)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 48, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 12, 4)))
	k = aq
d:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 32, 4)))
	av = m.T0[au].(func(*base.Module, i, j, i) i)(m, k, a7, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		c = d
		goto b
	}
	a8 = j(*I(p.Add(a, v(u(l0))+124)))
	ax = *I(p.Add(a, u(l1)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 48, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 16, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if q == 0 {
		goto n
	}
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 106, 1))))
	aB = az & (aA ^ -1)
	*B(p.Add(a, u(q))) = b(aB)
	aC = *I(p.Add(a, u(l1)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 48, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 16, 4)))
	l = aE
e:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 32, 4)))
	aJ = m.T0[aI].(func(*base.Module, i, j, i) i)(m, l, a8, 0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		c = d
		goto b
	}
	a9 = j(*B(p.Add(a, v(u(l0))+128)))
	aL = Fn47989(m, l1, 5, a9, 0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != 0 {
		c = d
		goto b
	}
	ba = j(*B(p.Add(a, v(u(l0))+129)))
	aN = Fn47989(m, l1, 6, ba, 0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		c = d
		goto b
	}
	bb = j(*B(p.Add(a, v(u(l0))+37)))
	aP = Fn47989(m, l1, 7, bb, 0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 0 {
		c = d
		goto b
	}
	bc = j(*B(p.Add(a, v(u(l0))+36)))
	aR = Fn47989(m, l1, 8, bc, 0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR != 0 {
		c = d
		goto b
	}
	bd = j(*U(p.Add(a, v(u(l0))+40)))
	aT = Fn47985(m, l1, 9, bd, 0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		c = d
		goto b
	}
	aV = Fn47988(m, l1, 10, l0+44, 0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV != 0 {
		c = d
		goto b
	}
	aX = Fn47990(m, l1, 11, l0+56)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != 0 {
		c = d
		goto b
	}
	aZ = Fn47990(m, l1, 12, l0+88)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ != 0 {
		c = d
		goto b
	}
	be = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 8)))
	a1 = Fn47987(m, l1, 13, be)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 != 0 {
		c = d
		goto b
	}
	a3 = Fn47988(m, l1, 14, l0+132, 0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	c = a3
b:
	return c
h:
	t = D
	goto i
a:
	return 0
j:
	x = G
	goto k
l:
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))))
	if ad != 1 {
		h = e
		goto c
	}
	ae = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 17, 1))) = b(ae)
	h = e
	goto c
m:
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))))
	if ar != 1 {
		k = f
		goto d
	}
	as = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 17, 1))) = b(as)
	k = f
	goto d
n:
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 1))))
	if aF != 1 {
		l = g
		goto e
	}
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 17, 1))) = b(aG)
	l = g
	goto e
}
func Fn50425(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, c, o, q, r, s, t, w, x, y, z, A, B, C, D i
	var d, E, f, F, g, G, H, K, L, N, O, P, Q, e, R, h i
	var T, k, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah i
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, l, at, au, av, aw i
	var ax, ay, az, aA, aB, aC, aD, aE, aF i
	var aG, aH, aI, aJ j
	_, _, _, _, _, _ = E, R, ak, av, aC, aE
	n = m.G0
	b = n - 176
	m.G0 = b
	c = Fn23158(m, b+24)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	q = Fn9639(m, c+8, 1548018, 10)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 60, 4)))
	aG = m.T0[t].(func(*base.Module, i) j)(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn8127(m, q, aG)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn9639(m, x, 1536637, 3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn9639(m, z, 1544715, 21)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 47, 1))))
	E = base.B2i32(d < 0)
	if d < 0 {
		goto d
	}
	f = l0 + 36
e:
	F = *I(p.Add(a, v(u(l0))+40))
	if d < 0 {
		goto f
	}
	g = d
g:
	G = Fn9639(m, B, f, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn9639(m, G, 1026634, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9639(m, K, 1542116, 13)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn50424(m, b+12, l0+56)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
	R = base.B2i32(e < 0)
	if e < 0 {
		goto h
	}
	h = b + 12
i:
	T = *I(p.Add(a, v(u(b))+16))
	if e < 0 {
		goto j
	}
	k = e
k:
	U = Fn9639(m, N, h, k)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	W = Fn9639(m, U, 1026634, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	Y = Fn9639(m, W, 1544114, 21)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	ab = Fn8117(m, Y, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	ad = Fn9639(m, ab, 1536771, 3)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	af = Fn9639(m, ad, 1536775, 17)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	ai = Fn8117(m, af, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	ak = Fn9639(m, ai, 747384, 3)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	aq = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < aq {
		goto l
	}
	ar = *I(p.Add(a, v(u(b))+12))
	as = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, ar, as&2147483647)
	a = m.M
l:
	l = 12
	Fn23159(m, b+l, c+l, b+175)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if -1 < ax {
		goto m
	}
	ay = *I(p.Add(a, u(l1)))
	Fn9058(m, ay)
	a = m.M
m:
	aJ = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, u(l1))) = aJ
	az = *I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 4))) = az
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = 10274716
	*I(p.Add(a, u(c))) = 10274676
	*I(p.Add(a, v(u(c))+12)) = 10275044
	*I(p.Add(a, v(u(c))+8)) = 10274696
	aA = i(*S(p.Add(a, v(u(c))+55)))
	if -1 < aA {
		goto n
	}
	aB = *I(p.Add(a, v(u(c))+44))
	Fn9058(m, aB)
	a = m.M
n:
	*I(p.Add(a, v(u(c))+12)) = 9686480
	aC = Fn8423(m, c+16)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto c
	}
	aE = Fn8075(m, c+64)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto c
	}
	m.G0 = b + 176
	return
a:
	au = i(m.ExcTag)
	aI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	av = Fn23160(m, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto c
	}
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(aI)
		m.ExcPending = 1
	}
c:
	return
d:
	f = D
	goto e
f:
	g = F
	goto g
b:
	am = i(m.ExcTag)
	aH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
	if -1 < an {
		goto o
	}
	ao = *I(p.Add(a, v(u(b))+12))
	ap = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, ao, ap&2147483647)
	a = m.M
o:
	{
		m.ExcTag = u(am)
		m.ExcVals[0] = v(aH)
		m.ExcPending = 1
	}
	goto a
h:
	h = Q
	goto i
j:
	k = T
	goto k
}
func Fn52292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, r, s, x, d, f, e, G, H, aT, ad, ae, af, aU, g, K i
	var y, h, ag, ah, ai, aj, L, N, ak, O, t, al, am, an, ao, aV i
	var ap, P, aW, aX, aq, z, aY, A, aZ, Q, R, ar, as, c, S, at i
	var w, au, av, aw, T, ax, ay, az, aA, aB, V, W, aC, C, aD, aE i
	var X, aF, Y, Z, aG, D, aH, E, l, n, o i
	var aI, a0, aJ, a1, q, aK, aL, aa, F, aM, aN, aO, aP, aQ, ab, ac j
	var aR j
	aS = m.G0
	r = aS - 32
	m.G0 = r
	s = l0 + l1 + -1
	x = r + 21
	d = l0
	f = l2
	e = l3
i:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if G == 37 {
		goto j
	}
	if G == 0 {
		H = d
		goto k
	}
	if d != s {
		goto l
	}
	H = s
k:
	aT = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))) = b(aT)
	m.G0 = r + 32
	return H - l0
b:
	d = l
	f = n + 1
	e = o
	goto i
j:
	ad = 0
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
	if ae == 108 {
		goto m
	}
	g = f + 1
	K = ae
	y = ad
d:
	h = K & 255
	switch h + -112 {
	case 0:
		goto e
	case 1, 2, 4, 6, 7:
		l = d
		n = g
		o = e
		goto b
	case 3:
		goto n
	case 5, 8:
		goto f
	default:
	}
	if h == 105 {
		goto f
	}
	if h != 100 {
		l = d
		n = g
		o = e
		goto b
	}
f:
	if y == 0 {
		goto o
	}
	ag = (e + 7) & -8
	ah = ag + 8
	aI = *J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8)))
	if h == 117 {
		ai = ah
		aJ = aI
		goto g
	}
	L = 1
	N = ah
	q = aI
p:
	ak = 16
	if h == 112 {
		goto q
	}
	O = 10
r:
	if h == 120 {
		goto s
	}
	t = O
t:
	if h != 117 {
		goto u
	}
	al = O
	am = L
	an = N
	aK = q
	ao = t
	aL = 0
v:
	aV = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 21, 1))) = b(aV)
	aa = base.I64_extend_i32_u(al)
	ap = x
	F = aL
w:
	P = ap + -1
	aM = base.I64_div_u_s(F, aa)
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(F-aM*aa))), 11141552, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))) = b(aW)
	if base.B2i32(v(F) < v(aa)) == 0 {
		ap = P
		F = aM
		goto w
	}
	w = an
	au = P
	av = am
	aR = aK
	aw = ao
x:
	T = 0
	if -1 < aR {
		goto y
	}
	ax = 8
z:
	if av != 0 {
		goto A
	}
	ay = ax
B:
	if aw != 16 {
		goto C
	}
	az = ay
D:
	aA = au + az
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))))
	if aB == 0 {
		l = d
		n = g
		o = w
		goto b
	}
	if u(s) <= u(d) {
		l = d
		n = g
		o = w
		goto b
	}
	V = d
	W = aA + 1
	aC = aB
E:
	*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))) = b(aC)
	C = V + 1
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	if aD == 0 {
		l = C
		n = g
		o = w
		goto b
	}
	if u(C) < u(s) {
		V = C
		W = W + 1
		aC = aD
		goto E
	}
	l = C
	n = g
	o = w
	goto b
l:
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(G)
	l = d + 1
	n = f
	o = e
	goto b
m:
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))))
	if af != 108 {
		g = f + 2
		K = af
		y = ad
		goto d
	}
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 3, 1))))
	g = f + 3
	K = aU
	y = 1
	goto d
n:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if aE != 0 {
		goto F
	}
	X = 1428874
G:
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	if aF == 0 {
		E = d
		goto c
	}
	if u(s) <= u(d) {
		E = d
		goto c
	}
	Y = d
	Z = X + 1
	aG = aF
H:
	*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))) = b(aG)
	D = Y + 1
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))))
	if aH == 0 {
		E = D
		goto c
	}
	if u(D) < u(s) {
		Y = D
		Z = Z + 1
		aG = aH
		goto H
	}
	E = D
c:
	l = E
	n = g
	o = e + 4
	goto b
u:
	aX = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(aX)
	aq = base.B2i32(t == 16) & base.B2i32(q < 0)
	if aq == 1 {
		goto I
	}
	aN = q >> 63
	aP = q ^ aN - aN
J:
	aQ = base.I64_extend_i32_s(t)
	ab = aP
	z = r + 20
K:
	ac = base.I64_div_s(ab, aQ)
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(ab-ac*aQ)+i(k[28]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(aY)
	A = z + -1
	if ac != 0 {
		ab = ac
		z = A
		goto K
	}
	if t != 10 {
		Q = A
		goto h
	}
	if -1 < q {
		Q = A
		goto h
	}
	aZ = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(aZ)
	Q = z + -2
h:
	if aq == 0 {
		at = Q
		goto L
	}
	R = -1
M:
	ar = x + R
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))))
	switch as + -48 {
	case 0:
		c = 102
		goto a
	case 1:
		goto N
	case 2:
		goto O
	case 3:
		goto P
	case 4:
		goto Q
	case 5:
		goto R
	case 6:
		goto S
	case 7:
		goto T
	case 8:
		goto U
	case 9:
		goto V
	default:
	}
	switch as + -97 {
	case 0:
		goto W
	case 1:
		goto X
	case 2:
		goto Y
	case 3:
		goto Z
	case 4:
		goto aa
	case 5:
		goto ab
	default:
	}
ac:
	S = R + -1
	if S != -17 {
		R = S
		goto M
	}
	at = x + S
L:
	w = N
	au = at + 1
	av = L
	aR = q
	aw = t
	goto x
e:
	a1 = j(*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))))
	L = 0
	N = e + 4
	q = a1
	goto p
g:
	aj = 10
	al = aj
	am = y
	an = ai
	aK = 0
	ao = aj
	aL = aJ
	goto v
o:
	if h != 117 {
		goto e
	}
	a0 = j(*U(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))))
	ai = e + 4
	aJ = a0
	goto g
q:
	O = ak
	goto r
s:
	t = ak
	goto t
I:
	aO = 3472328296227680304
	*J(p.Add(a, base.MemoryEA(m, v(u(r+5)), 0, 8))) = aO
	*J(p.Add(a, base.MemoryEA(m, v(u(r+13)), 0, 8))) = aO
	aP = q ^ -1
	goto J
a:
	*B(p.Add(a, u(ar))) = b(c)
	goto ac
ab:
	c = 48
	goto a
aa:
	c = 49
	goto a
Z:
	c = 50
	goto a
Y:
	c = 51
	goto a
X:
	c = 52
	goto a
W:
	c = 53
	goto a
V:
	c = 54
	goto a
U:
	c = 55
	goto a
T:
	c = 56
	goto a
S:
	c = 57
	goto a
R:
	c = 97
	goto a
Q:
	c = 98
	goto a
P:
	c = 99
	goto a
O:
	c = 100
	goto a
N:
	c = 101
	goto a
y:
	ax = T
	goto z
A:
	ay = T
	goto B
C:
	az = T
	goto D
F:
	X = aE
	goto G
}
func Fn52295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ac, h, ad, j, z, k, ae, A, C, D, E, F, G, l, H, n i
	var o, q, J, K, c, r, b, s, L, f, N, af, t, w, O, x i
	var P, y, Q, R, S, T, U, V, W, X, Y, Z, g, aa, ab, d i
	var e, ag i
	ac = m.G0
	h = ac - 128
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = 0
	ad = *I(p.Add(a, base.MemoryEA(m, 36, 15078284, 4)))
	j = l0
g:
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	k = j + 1
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad+1+z)), 0, 1))))
	if ae&8 != 0 {
		j = k
		goto g
	}
	A = 31
	C = l3 >> (uint(A) % 32)
	D = C - (l3 ^ C)
	E = l2 >> (uint(A) % 32)
	F = E - (l2 ^ E)
	switch z + -43 {
	case 0:
		G = k
		goto h
	default:
	case 2:
		goto i
	}
	G = j + 0
h:
	l = G
	H = 1
j:
	if D < F {
		goto k
	}
	n = F
l:
	o = 0
m:
	q = o + 1
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+o)), 0, 1))))
	if J == 48 {
		o = q
		goto m
	}
	K = l + q
	c = J
	r = h + -4
	b = 0
	s = 1 - q
n:
	L = (c + -48) & 255
	if u(L) <= 9 {
		f = L
		goto b
	}
	if 25 < u((c+-65)&255) {
		goto o
	}
	f = c&255 + -55
b:
	N = r + 4
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = f
	if l1 <= f {
		goto c
	}
	if 19 < u(b) {
		goto c
	}
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(K+b)), 0, 1))))
	c = af
	r = N
	b = b + 1
	s = s + -1
	goto n
i:
	l = k
	H = 0
	goto j
k:
	n = D
	goto l
p:
	if s == 0 {
		goto q
	}
	if u(b) < 2 {
		goto r
	}
	t = -1
	w = r
	O = 0
	x = n
	P = b
s:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if x <= 0-y {
		goto t
	}
	d = 0
	e = 68
a:
	ag = m.G4
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4))) = e
	m.G0 = h + 128
	return d
o:
	if 25 < u((c+-97)&255) {
		f = 127
		goto b
	}
	f = c&255 + -87
	goto b
c:
	goto p
q:
	d = 0
	e = 18
	goto a
d:
	if H == 0 {
		goto u
	}
	if g == -2147483648 {
		goto v
	}
	aa = 0 - g
	if aa <= l3 {
		ab = aa
		goto e
	}
v:
	d = 0
	e = 68
	goto a
f:
	Y = 0
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if X <= Y-Z {
		goto w
	}
	d = Y
	e = 68
	goto a
r:
	U = 0
	if b != 1 {
		g = U
		goto d
	}
	V = -1
	W = U
	X = n
	goto f
t:
	Q = y*t + O
	R = base.I32_div_s(y+x, l1)
	S = t * l1
	T = P + -1
	if 1 < T {
		t = S
		w = w + -4
		O = Q
		x = R
		P = T
		goto s
	}
	V = S
	W = Q
	X = R
	goto f
w:
	g = Z*V + W
	goto d
e:
	*I(p.Add(a, u(l4))) = ab
	d = K + b + -1
	e = 0
	goto a
u:
	if l2 <= g {
		ab = g
		goto e
	}
	d = 0
	e = 68
	goto a
}
func Fn52625(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, n, c, Q, C, g, h, R, D, d, e, S, q, T, E, U i
	var r, F, V, s, k, W, t, X, w, Y, o, Z, aa, ab, ac, ad i
	var ae, af, ag, ah, ai, aj, ak, x, G, al, H, y, K, am, z, L i
	var an, N, A, O, ao, f i
	var l, ap j
	P = m.G0
	n = P - 16
	m.G0 = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = l1
	c = Fn52576(m, l0, n+12, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	C = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4))) = C
	*I(p.Add(a, v(u(c))+120)) = C
	*I(p.Add(a, u(c))) = 11144928
	g = c + 124
	*I(p.Add(a, v(u(c))+128)) = g
	*I(p.Add(a, v(u(c))+124)) = g
	h = c + 112
	*I(p.Add(a, v(u(c))+116)) = h
	*I(p.Add(a, v(u(c))+112)) = h
	R = i(*B(p.Add(a, v(u(c))+82)))
	if R != 1 {
		goto f
	}
	D = 0
	*I(p.Add(a, v(u(c))+104)) = D
	*I(p.Add(a, v(u(c))+92)) = D
	d = *I(p.Add(a, v(u(c))+12))
	e = *I(p.Add(a, v(u(c))+8))
	if u(d) < u(e) {
		goto g
	}
	l = *J(p.Add(a, v(u(c))+24))
	if l != base.I64_extend_i32_s(d-e) {
		goto h
	}
g:
	*I(p.Add(a, v(u(c))+32)) = 163899
	f = 0
a:
	*B(p.Add(a, v(u(c))+82)) = b(f)
f:
	m.G0 = n + 16
	return c
c:
	return 0
h:
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	q = d + 1
	*I(p.Add(a, v(u(c))+12)) = q
	T = *I(p.Add(a, v(u(c))+32))
	if T != 0 {
		f = 0
		goto a
	}
	if u(q) < u(e) {
		goto i
	}
	if 3 < v(l-base.I64_extend_i32_s(q-e)) {
		goto j
	}
i:
	E = 0
	*I(p.Add(a, v(u(c))+96)) = E
	*I(p.Add(a, v(u(c))+32)) = 163899
	f = E
	goto a
j:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 4)))
	*I(p.Add(a, v(u(c))+96)) = U
	r = d + 5
	*I(p.Add(a, v(u(c))+12)) = r
	if u(r) < u(e) {
		goto k
	}
	if l != base.I64_extend_i32_s(r-e) {
		goto l
	}
k:
	F = 0
	*B(p.Add(a, v(u(c))+100)) = b(F)
	*I(p.Add(a, v(u(c))+32)) = 163899
	f = F
	goto a
l:
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 5, 1))))
	s = d + 6
	*I(p.Add(a, v(u(c))+12)) = s
	k = 0
	*B(p.Add(a, v(u(c))+100)) = b(base.B2i32(V != k))
	if u(s) < u(e) {
		goto m
	}
	if 3 < v(l-base.I64_extend_i32_s(s-e)) {
		goto n
	}
m:
	*I(p.Add(a, v(u(c))+108)) = 0
	*I(p.Add(a, v(u(c))+32)) = 163899
	f = k
	goto a
n:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 6, 4)))
	*I(p.Add(a, v(u(c))+108)) = W
	t = d + 10
	*I(p.Add(a, v(u(c))+12)) = t
	if u(t) < u(e) {
		goto o
	}
	if 3 < v(l-base.I64_extend_i32_s(t-e)) {
		goto p
	}
o:
	*I(p.Add(a, v(u(c))+32)) = 163899
	f = k
	goto a
p:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 10, 4)))
	w = d + 14
	*I(p.Add(a, v(u(c))+12)) = w
	if u(w) < u(e) {
		goto q
	}
	if 3 < v(l-base.I64_extend_i32_s(w-e)) {
		goto r
	}
q:
	*I(p.Add(a, v(u(c))+32)) = 163899
	f = k
	goto a
r:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 14, 4)))
	*I(p.Add(a, v(u(c))+12)) = d + 18
	o = c + 8
	Z = Fn52581(m, o, S)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+92)) = Z
	ab = *I(p.Add(a, v(u(c))+32))
	if ab != 0 {
		f = k
		goto a
	}
	ac = *I(p.Add(a, v(u(c))+108))
	ad = Fn52626(m, o, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+104)) = ad
	af = *I(p.Add(a, v(u(c))+32))
	if af != 0 {
		f = k
		goto a
	}
	Fn52664(m, o, X, h)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	ah = *I(p.Add(a, v(u(c))+32))
	if ah != 0 {
		f = k
		goto a
	}
	Fn52664(m, o, Y, g)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		ao = *I(p.Add(a, v(u(c))+32))
		f = base.B2i32(ao == 0)
		goto a
	}
b:
	aj = i(m.ExcTag)
	ap = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = n
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if ak == 0 {
		goto d
	}
	*I(p.Add(a, v(u(g))+8)) = 0
	x = *I(p.Add(a, v(u(g))+4))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	al = *I(p.Add(a, u(g)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = H
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = G
	if x == g {
		goto d
	}
	y = x
s:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	Fn9018(m, y, 12)
	a = m.M
	if K != g {
		y = K
		goto s
	}
d:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	if am == 0 {
		goto e
	}
	*I(p.Add(a, v(u(h))+8)) = 0
	z = *I(p.Add(a, v(u(h))+4))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	an = *I(p.Add(a, u(h)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4))) = N
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = L
	if z == h {
		goto e
	}
	A = z
t:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	Fn9018(m, A, 12)
	a = m.M
	if O != h {
		A = O
		goto t
	}
e:
	{
		m.ExcTag = u(aj)
		m.ExcVals[0] = v(ap)
		m.ExcPending = 1
	}
	goto c
}
func Fn53071(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, ac, b, ad, ae, af, ag, h, ah, ai, aj, ak, al, am, an, l i
	var ao, J, ap, aq, ar, as, at, au, av, aw, ax, A, ay, az, aA, aB i
	var K, aC, aD, aE, n, L, aF, o, B, C, N, O, aG, P, aH, c i
	var Q, q, r, s, R, aI, t, D, E, T, U, aJ, V, W, X, aK i
	var f, w, x, y, g, aL, z, F, G, Y, Z, aM, aa, aN, ab, d i
	var e i
	var aO, aP, aQ j
	H = 0
	ac = m.G0
	b = ac - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = H
	*I(p.Add(a, v(u(b))+24)) = H
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 72, 4)))
	af = m.T0[ae].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto e
	}
	h = Fn11138(m, b+12, 459957)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto e
	}
	ai = Fn46405(m, af, h, b+28)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	if ai != 0 {
		A = 1
		goto f
	}
	ak = *I(p.Add(a, u(l0)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 72, 4)))
	am = m.T0[al].(func(*base.Module, i) i)(m, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	l = Fn11138(m, b, 140802)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	J = Fn46405(m, am, l, b+24)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto i
	}
	aw = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aw {
		A = J
		goto f
	}
	ax = *I(p.Add(a, u(l)))
	Fn9058(m, ax)
	a = m.M
	A = J
f:
	ay = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < ay {
		goto j
	}
	az = *I(p.Add(a, u(h)))
	Fn9058(m, az)
	a = m.M
j:
	if A != 0 {
		e = 1
		goto b
	}
	aA = *I(p.Add(a, u(l0)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA+-48)), 0, 4)))
	K = l0 + aB
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 12, 4)))
	aQ = m.T0[aD].(func(*base.Module, i) j)(m, K)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto g
	}
	n = *I(p.Add(a, v(u(b))+28))
	if aQ != 1 {
		goto h
	}
	if n != -2 {
		goto h
	}
	d = 0
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = d
	e = 0
b:
	m.G0 = b + 32
	return e
c:
	at = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	au = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < au {
		goto k
	}
	av = *I(p.Add(a, u(h)))
	Fn9058(m, av)
	a = m.M
k:
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(aP)
		m.ExcPending = 1
	}
g:
	return 0
e:
	goto g
i:
	aq = i(m.ExcTag)
	aO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ar = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < ar {
		goto l
	}
	as = *I(p.Add(a, u(l)))
	Fn9058(m, as)
	a = m.M
l:
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(aO)
		m.ExcPending = 1
	}
	goto c
h:
	if n == 0 {
		d = 1
		goto a
	}
	L = 2
	if u(n+50800016) < 50800000 {
		d = L
		goto a
	}
	aF = 0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	if o == aF {
		c = n
		goto m
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	C = *I(p.Add(a, u(o)))
	if B != C {
		goto n
	}
	P = 0
o:
	if P != 0 {
		d = L
		goto a
	}
	aH = *I(p.Add(a, v(u(b))+28))
	c = aH
m:
	Q = 3
	if u(c+51200015) < 399999 {
		d = Q
		goto a
	}
	q = *I(p.Add(a, k[29]))
	if c == q {
		d = Q
		goto a
	}
	r = *I(p.Add(a, v(u(b))+24))
	s = c + 50800016
	if u(s) < 50800000 {
		f = c
		w = r
		x = q
		y = s
		goto d
	}
	if c == 0 {
		f = c
		w = r
		x = q
		y = s
		goto d
	}
	if r&2048 == 0 {
		f = c
		w = r
		x = q
		y = s
		goto d
	}
	R = 4
	aI = 0
	t = *I(p.Add(a, k[30]))
	if t == aI {
		d = R
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	E = *I(p.Add(a, u(t)))
	if D != E {
		goto p
	}
	V = 0
q:
	W = *I(p.Add(a, k[29]))
	if V != 0 {
		goto r
	}
	if c != W {
		d = R
		goto a
	}
r:
	X = *I(p.Add(a, v(u(b))+28))
	aK = *I(p.Add(a, v(u(b))+24))
	f = X
	w = aK
	x = W
	y = X + 50800016
d:
	g = 1
	if u(y) < 50800000 {
		e = g
		goto b
	}
	if f == 0 {
		e = g
		goto b
	}
	if w&2048 != 0 {
		e = g
		goto b
	}
	aL = 0
	z = *I(p.Add(a, k[30]))
	if z == aL {
		ab = x
		goto s
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	G = *I(p.Add(a, u(z)))
	if F != G {
		goto t
	}
	aa = 0
u:
	if aa != 0 {
		e = g
		goto b
	}
	aN = *I(p.Add(a, k[29]))
	ab = aN
s:
	if u(f+51200015) < 399999 {
		e = g
		goto b
	}
	if f == ab {
		e = g
		goto b
	}
	d = 5
	goto a
n:
	N = Fn9494(m, C, n, (B-C)>>2)
	a = m.M
	if N != 0 {
		goto v
	}
	O = B
w:
	aG = *I(p.Add(a, v(u(o))+4))
	P = base.B2i32(O != aG)
	goto o
v:
	O = N
	goto w
p:
	T = Fn9494(m, E, c, (D-E)>>2)
	a = m.M
	if T != 0 {
		goto x
	}
	U = D
y:
	aJ = *I(p.Add(a, v(u(t))+4))
	V = base.B2i32(U != aJ)
	goto q
x:
	U = T
	goto y
t:
	Y = Fn9494(m, G, f, (F-G)>>2)
	a = m.M
	if Y != 0 {
		goto z
	}
	Z = F
A:
	aM = *I(p.Add(a, v(u(z))+4))
	aa = base.B2i32(Z != aM)
	goto u
z:
	Z = Y
	goto A
}
func Fn53421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, c, D, E, F, G, d, e, H, K, L, f, N, O, g, P i
	var Q, h, R, T, l, U, V, W, X, Y, n, Z, aa, o, q, ab i
	var ac, ad, ae, af, ag, r, ah, ai, s, aj, ak, al, am, t, an, ao i
	var w, x, ap, aq, ar, as, at, au, y, av, aw, z, A, ax, ay, az i
	var aA, aB, aC, aD, aE, aF, aG, aH i
	var aI j
	_, _, _ = ac, aq, aC
	C = m.G0
	c = C - 480
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c+472)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 464, 8))) = 0
	D = Fn53499(m, l0, l1, c+464)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if G < 0 {
		goto c
	}
	d = l0
d:
	e = Fn57620(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(c))+464))
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 475, 1))))
	if L < 0 {
		goto e
	}
	f = c + 464
f:
	N = Fn57620(m, f)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = N ^ 1
	if l2 == 0 {
		goto g
	}
	if e|g != 0 {
		goto b
	}
	P = *I(p.Add(a, v(u(c))+464))
	Q = i(*S(p.Add(a, v(u(c))+475)))
	if Q < 0 {
		goto h
	}
	h = c + 464
i:
	R = *I(p.Add(a, u(l0)))
	T = i(*S(p.Add(a, v(u(l0))+11)))
	if T < 0 {
		goto j
	}
	l = l0
k:
	U = Fn57603(m, h, l)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	W = i(*B(p.Add(a, base.MemoryEA(m, 0, 18405925, 1))))
	if W&1 != 0 {
		goto b
	}
	X = *I(p.Add(a, v(u(c))+464))
	Y = i(*S(p.Add(a, v(u(c))+475)))
	if Y < 0 {
		goto l
	}
	n = c + 464
m:
	*I(p.Add(a, v(u(c))+308)) = n
	Z = *I(p.Add(a, u(l0)))
	aa = i(*S(p.Add(a, v(u(l0))+11)))
	if aa < 0 {
		goto n
	}
	o = l0
o:
	*I(p.Add(a, v(u(c))+304)) = o
	q = Fn53500(m, c+312, 3, 13512, c+308, c+304)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = 11150376
	ac = Fn59015(m, q)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = 1
	*B(p.Add(a, k[31])) = b(ae)
b:
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 475, 1))))
	if -1 < aF {
		goto p
	}
	aG = *I(p.Add(a, v(u(c))+464))
	aH = *I(p.Add(a, v(u(c))+472))
	Fn9018(m, aG, aH&2147483647)
	a = m.M
p:
	m.G0 = c + 480
	return
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = 11150376
	aC = Fn59015(m, A)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto r
	}
	aE = 1
	*B(p.Add(a, k[32])) = b(aE)
	goto b
a:
	ay = i(m.ExcTag)
	aI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 475, 1))))
	if -1 < az {
		goto s
	}
	aA = *I(p.Add(a, v(u(c))+464))
	aB = *I(p.Add(a, v(u(c))+472))
	Fn9018(m, aA, aB&2147483647)
	a = m.M
s:
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(aI)
		m.ExcPending = 1
	}
r:
	return
c:
	d = F
	goto d
e:
	f = K
	goto f
g:
	if e&g != 1 {
		goto b
	}
	af = *I(p.Add(a, u(l0)))
	ag = i(*S(p.Add(a, v(u(l0))+11)))
	if ag < 0 {
		goto t
	}
	r = l0
u:
	ah = *I(p.Add(a, v(u(c))+464))
	ai = i(*S(p.Add(a, v(u(c))+475)))
	if ai < 0 {
		goto v
	}
	s = c + 464
w:
	aj = Fn57603(m, r, s)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		goto b
	}
	if l3 == 0 {
		goto x
	}
	al = *I(p.Add(a, u(l0)))
	am = i(*S(p.Add(a, v(u(l0))+11)))
	if am < 0 {
		goto y
	}
	t = l0
z:
	*I(p.Add(a, v(u(c))+308)) = t
	an = *I(p.Add(a, v(u(c))+464))
	ao = i(*S(p.Add(a, v(u(c))+475)))
	if ao < 0 {
		goto A
	}
	w = c + 464
B:
	*I(p.Add(a, v(u(c))+304)) = w
	x = Fn53500(m, c+152, 3, 13513, c+308, c+304)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = 11150376
	aq = Fn59015(m, x)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
h:
	h = P
	goto i
j:
	l = R
	goto k
l:
	n = X
	goto m
n:
	o = Z
	goto o
t:
	r = af
	goto u
v:
	s = ah
	goto w
x:
	as = i(*B(p.Add(a, base.MemoryEA(m, 0, 18405924, 1))))
	if as != 0 {
		goto b
	}
	at = *I(p.Add(a, u(l0)))
	au = i(*S(p.Add(a, v(u(l0))+11)))
	if au < 0 {
		goto C
	}
	y = l0
D:
	*I(p.Add(a, v(u(c))+308)) = y
	av = *I(p.Add(a, v(u(c))+464))
	aw = i(*S(p.Add(a, v(u(c))+475)))
	if aw < 0 {
		goto E
	}
	z = c + 464
F:
	*I(p.Add(a, v(u(c))+304)) = z
	A = Fn53500(m, c, 3, 13511, c+308, c+304)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto q
y:
	t = al
	goto z
A:
	w = an
	goto B
C:
	y = at
	goto D
E:
	z = av
	goto F
}
func Fn53548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, W, b, X, C, f, r, s, D, E, Y, F, G, Z, H, aa i
	var ab, K, ac, ad, ae, af, ag, ah, ai, g, aj, h, ak, L, al, l i
	var am, t, an, n, ao, o, w, x, y, z, N, O, P, Q, R, A i
	var ap, aq, ar, as, T, at, au, U, V, av, aw, ax, ay, az, aA, aB i
	var aC, aD, aE, aF, q, aG, aH, aI, d, aJ, aK, aL, c i
	var aM, aN j
	_, _, _, _ = ak, am, ar, aE
	e = 0
	W = m.G0
	b = W - 192
	m.G0 = b
	if l2 != 0 {
		goto g
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, 0, 17706336, 1))))
	if X&1 != 0 {
		c = e
		goto a
	}
g:
	if l2 == 0 {
		goto h
	}
	if u(l0+50800016) < 50800000 {
		c = e
		goto a
	}
	if l0 == 0 {
		c = e
		goto a
	}
	if l1&2048 != 0 {
		c = e
		goto a
	}
	C = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	if f == C {
		goto i
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	s = *I(p.Add(a, u(f)))
	if r != s {
		goto j
	}
	F = 0
k:
	if F != 0 {
		c = C
		goto a
	}
i:
	G = 0
	if u(l0+51200015) < 399999 {
		c = G
		goto a
	}
	Z = *I(p.Add(a, k[29]))
	if l0 == Z {
		c = G
		goto a
	}
h:
	H = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b+184)), 0, 4))) = H
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 176, 8))) = 0
	aa = Fn53459(m, l4, 1, b+176)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if aa == 0 {
		d = H
		goto c
	}
	K = 0
	ac = Fn54129(m, b+176, K, b+164)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if ac == 0 {
		d = K
		goto c
	}
	Fn54239(m, b+176)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if l2 == 0 {
		goto l
	}
	Fn54238(m, b+176, l3)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
l:
	ag = 0
	ah = i(*B(p.Add(a, base.MemoryEA(m, 0, 17706336, 1))))
	if ah != 0 {
		d = ag
		goto c
	}
	Fn53460(m, b+164, l4, b+176, 1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	g = 0
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(l4)), 11, 1))))
	ak = base.B2i32(h < g)
	if h < g {
		goto m
	}
	L = l4
n:
	al = *I(p.Add(a, v(u(b))+164))
	l = i(*S(p.Add(a, v(u(b))+175)))
	am = base.B2i32(l < 0)
	if l < 0 {
		goto o
	}
	t = b + 164
p:
	an = *I(p.Add(a, v(u(b))+168))
	if l < 0 {
		goto q
	}
	n = l
r:
	ao = *I(p.Add(a, v(u(l4))+4))
	if h < g {
		goto s
	}
	o = h
t:
	if u(n) < u(o) {
		goto u
	}
	w = o
v:
	x = 0
	if w == x {
		A = x
		goto e
	}
	y = L
	z = t
	N = w
w:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if O != P {
		goto x
	}
	Q = 1
	R = N + -1
	if R != 0 {
		y = y + Q
		z = z + Q
		N = R
		goto w
	}
	A = x
e:
	if o != n {
		goto y
	}
	if A == 0 {
		q = g
		goto f
	}
y:
	ap = Fn57620(m, t)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto d
	}
	if ap == 0 {
		goto z
	}
	ar = Fn9696(m, l4, b+164)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto d
	}
	q = 1
f:
	aG = i(*S(p.Add(a, v(u(b))+175)))
	if -1 < aG {
		d = q
		goto c
	}
	aH = *I(p.Add(a, v(u(b))+164))
	aI = *I(p.Add(a, v(u(b))+172))
	Fn9018(m, aH, aI&2147483647)
	a = m.M
	d = q
c:
	aJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 187, 1))))
	if -1 < aJ {
		c = d
		goto a
	}
	aK = *I(p.Add(a, v(u(b))+176))
	aL = *I(p.Add(a, v(u(b))+184))
	Fn9018(m, aK, aL&2147483647)
	a = m.M
	c = d
a:
	m.G0 = b + 192
	return c
j:
	D = Fn9494(m, s, l0, (r-s)>>2)
	a = m.M
	if D != 0 {
		goto A
	}
	E = r
B:
	Y = *I(p.Add(a, v(u(f))+4))
	F = base.B2i32(E != Y)
	goto k
A:
	E = D
	goto B
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4))) = 11150336
	aE = Fn59015(m, V)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto D
	}
	q = T
	goto f
b:
	aA = i(m.ExcTag)
	aN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aB = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 187, 1))))
	if -1 < aB {
		goto E
	}
	aC = *I(p.Add(a, v(u(b))+176))
	aD = *I(p.Add(a, v(u(b))+184))
	Fn9018(m, aC, aD&2147483647)
	a = m.M
E:
	{
		m.ExcTag = u(aA)
		m.ExcVals[0] = v(aN)
		m.ExcPending = 1
	}
D:
	return 0
m:
	L = aj
	goto n
o:
	t = al
	goto p
q:
	n = an
	goto r
s:
	o = ao
	goto t
u:
	w = n
	goto v
x:
	A = O - P
	goto e
d:
	aw = i(m.ExcTag)
	aM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 175, 1))))
	if -1 < ax {
		goto F
	}
	ay = *I(p.Add(a, v(u(b))+164))
	az = *I(p.Add(a, v(u(b))+172))
	Fn9018(m, ay, az&2147483647)
	a = m.M
F:
	{
		m.ExcTag = u(aw)
		m.ExcVals[0] = v(aM)
		m.ExcPending = 1
	}
	goto b
z:
	T = 0
	at = *I(p.Add(a, v(u(b))+164))
	au = i(*S(p.Add(a, v(u(b))+175)))
	if au < T {
		goto G
	}
	U = b + 164
H:
	*I(p.Add(a, v(u(b))+8)) = U
	V = Fn52841(m, b+12, 2, 13514, b+8)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto d
	}
	goto C
G:
	U = at
	goto H
}
func Fn53825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32) int64 {
	a := m.M
	var q, r, d, E, s, t, ah, F, ai, G, aj, J, ak, K, b, al i
	var w, e, L, N, O, am, an, P, ao, ap, x, Q, aq, ar, R, y i
	var S, f, g, as, T, at, U, au, V, av, W, aw, X, c, Y, ax i
	var z, h, Z, aa, ab, ay, az, ac, aA, aB, A, ad, aC, aD, ae, k i
	var af, ag, l, n, aE i
	var B, aF, C, o, aG, D j
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if u(l2) < u(q) {
		goto e
	}
	r = 0
f:
	if u(l2) < u(q) {
		goto g
	}
	d = q
h:
	if d == 0 {
		o = l4
		goto i
	}
	E = 0
	B = l4
	s = E
	t = E
j:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 44, 4)))
	F = ah & 67108864
	if F == 0 {
		b = s
		goto k
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 60, 4)))
	G = ai + t
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 16, 4)))
	ak = i(*H(p.Add(a, base.MemoryEA(m, v(u(G+8)), 0, 2))))
	if ak&4095 != 0 {
		goto l
	}
	K = J & 32767
m:
	b = K
k:
	if b != 0 {
		goto n
	}
	w = 0
o:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1+12+b<<2)), 0, 4)))
	if 0 <= e {
		goto p
	}
	R = -1
q:
	y = R
	S = l0 + w
r:
	if y == -1 {
		C = B
		goto s
	}
	f = y
	g = S
a:
	aF = Fn53832(m, g, f, B)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto c
	}
	C = aF
s:
	T = s + 1
	if d != T {
		B = C
		s = T
		t = t + 12
		goto j
	}
	o = C
i:
	if r == 0 {
		D = o
		goto d
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 44, 4)))
	U = at & 67108864
	if U == 0 {
		c = d
		goto t
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 60, 4)))
	V = au + d*12
	av = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 16, 4)))
	aw = i(*H(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 2))))
	if aw&4095 != 0 {
		goto u
	}
	X = W & 32767
v:
	c = X
t:
	Y = 0
	if c == Y {
		z = Y
		goto w
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l1+c<<2)), 8, 4)))
	z = ax & 268435455
w:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1+c<<2+12)), 0, 4)))
	if 0 <= h {
		goto x
	}
	ae = -1
y:
	k = ae
	af = l0 + z
z:
	if k == -1 {
		D = o
		goto d
	}
	if u(r) < u(k) {
		goto A
	}
	ag = k
B:
	l = ag
	n = af
b:
	aG = Fn53832(m, n, l, o)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto c
	}
	D = aG
d:
	return D
e:
	r = l3
	goto f
g:
	d = l2
	goto h
l:
	K = i(u(J) >> 16)
	goto m
n:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l1+8+b<<2)), 0, 4)))
	w = al & 268435455
	goto o
p:
	if e&536870912 != 0 {
		goto C
	}
	L = 0
	if e&268435456 != 0 {
		f = L
		g = L
		goto a
	}
	N = 0
	O = e&268435455 - w
	switch O + 5 {
	case 0:
		f = N
		g = N
		goto a
	default:
		R = O
		goto q
	case 3:
	}
C:
	if F == 0 {
		P = b
		goto D
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 64, 4)))
	an = i(*H(p.Add(a, base.MemoryEA(m, v(u(am+b<<1)), 0, 2))))
	P = an
D:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 60, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao+P*12)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	if x == 0 {
		Q = 0
		f = Q
		g = Q
		goto a
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	y = ar
	S = aq
	goto r
c:
	return 0
u:
	X = i(u(W) >> 16)
	goto v
x:
	if h&536870912 != 0 {
		goto E
	}
	Z = 0
	if h&268435456 != 0 {
		l = Z
		n = Z
		goto b
	}
	aa = 0
	ab = h&268435455 - z
	switch ab + 5 {
	case 0:
		l = aa
		n = aa
		goto b
	default:
		ae = ab
		goto y
	case 3:
	}
E:
	if U == 0 {
		ac = c
		goto F
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 64, 4)))
	az = i(*H(p.Add(a, base.MemoryEA(m, v(u(ay+c<<1)), 0, 2))))
	ac = az
F:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 60, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA+ac*12)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	if A == 0 {
		ad = 0
		l = ad
		n = ad
		goto b
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	k = aD
	af = aC
	goto z
A:
	ag = l3
	goto B
}
func Fn56244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var C, b, D, d, h, E, F, G, c, k, H, K, L, l, n, N i
	var O, P, Q, R, S, o, T, U, V, W, e, X, f, Y, Z, aa i
	var ab, g, ac, q, ad, ae, af, ag, r, ah, ai, aj, ak, s, al, am i
	var an, ao, t, ap, aq, ar, w, x, as, at, y, au, av i
	var z, A, B, aw, ax, ay j
	C = m.G0
	b = C - 48
	m.G0 = b
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = z
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = D
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto d
	}
	E = m.T0[h].(func(*base.Module, i) i)(m, base.I32_wrap_i64(z))
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+32)) = E
d:
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*J(p.Add(a, v(u(b))+16)) = A
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	*I(p.Add(a, v(u(b))+24)) = G
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 12, 4)))
	*I(p.Add(a, v(u(b))+28)) = c
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if k == 0 {
		goto e
	}
	H = m.T0[k].(func(*base.Module, i) i)(m, base.I32_wrap_i64(A))
	a = m.M
	K = m.ExcPending
	if K != 0 {
		g = d
		goto b
	}
	*I(p.Add(a, v(u(b))+16)) = H
e:
	B = *J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	*J(p.Add(a, u(b))) = B
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	*I(p.Add(a, v(u(b))+8)) = L
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 12, 4)))
	*I(p.Add(a, v(u(b))+12)) = l
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if n == 0 {
		goto f
	}
	N = m.T0[n].(func(*base.Module, i) i)(m, base.I32_wrap_i64(B))
	a = m.M
	O = m.ExcPending
	if O != 0 {
		e = c
		goto c
	}
	*I(p.Add(a, u(b))) = N
f:
	P = Fn58272(m, l1, l2, b+32, b+16, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto g
	}
	ag = *I(p.Add(a, v(u(b))+12))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4)))
	if r == 0 {
		goto h
	}
	ah = *I(p.Add(a, u(b)))
	m.T0[r].(func(*base.Module, i))(m, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto i
	}
h:
	ak = *I(p.Add(a, v(u(b))+28))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4)))
	if s == 0 {
		goto j
	}
	al = *I(p.Add(a, v(u(b))+16))
	m.T0[s].(func(*base.Module, i))(m, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto k
	}
j:
	ao = *I(p.Add(a, v(u(b))+44))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 4, 4)))
	if t == 0 {
		goto l
	}
	ap = *I(p.Add(a, v(u(b))+32))
	m.T0[t].(func(*base.Module, i))(m, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto m
	}
l:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if w == 0 {
		goto n
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 44, 4)))
	if x != 0 {
		y = x
		goto o
	}
n:
	as = m.G1
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as+384)), 0, 4)))
	y = at
o:
	au = Fn52799(m, P, 0, y)
	a = m.M
	av = m.ExcPending
	if av == 0 {
		m.G0 = b + 48
		return au
	}
a:
	return 0
b:
	ac = i(m.ExcTag)
	ay = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if q == 0 {
		goto p
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	m.T0[q].(func(*base.Module, i))(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto q
	}
p:
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(ay)
		m.ExcPending = 1
	}
	goto a
c:
	X = i(m.ExcTag)
	ax = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if f == 0 {
		goto r
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	m.T0[f].(func(*base.Module, i))(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto s
	}
r:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(ax)
		m.ExcPending = 1
	}
	g = ab
	goto b
g:
	R = i(m.ExcTag)
	aw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	S = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	if o == 0 {
		goto t
	}
	T = *I(p.Add(a, u(b)))
	m.T0[o].(func(*base.Module, i))(m, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto u
	}
t:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(aw)
		m.ExcPending = 1
	}
	e = W
	goto c
u:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		e = c
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		g = f
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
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
	aj = m.ExcPending
	if aj != 0 {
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
	an = m.ExcPending
	if an != 0 {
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
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn56342(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var K, e, l, L, N, f, O, P, Q, R, T, U, V, n, W, X i
	var h, Y, o, q, b, r, s, Z, aa, t, g, ab, w, x, y, ac i
	var ad, ae, af, z, ag, ah, ai, aj, ak, al, A, am, an, ao, ap, B i
	var aq, ar, as, at, au, av, aw, ax, C, ay, az, D, aA, aB, aC, aD i
	var aE, k, aF, aG, E, aH, aI, aJ, aK, aL, aM, aN, aO, F, aP, aQ i
	var G, aR, H, aS, aT, c, aU, aV, aW, aX, aY, aZ, a0, a1, J, a2 i
	var d, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd i
	var be j
	_, _ = ab, ak
	K = m.G0
	e = K - 16
	m.G0 = e
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 36, 4)))
	f = m.T0[N].(func(*base.Module, i) i)(m, l)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 132, 4)))
	R = m.T0[Q].(func(*base.Module, i) i)(m, f)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if R != 0 {
		goto b
	}
	U = *I(p.Add(a, u(f)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U+-148)), 0, 4)))
	n = f + V
	W = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 112, 4)))
	h = m.T0[X].(func(*base.Module, i) i)(m, n)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if o == q {
		goto b
	}
	b = o
e:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if r != 0 {
		goto f
	}
	s = 0
g:
	Z = Fn54099(m, s)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto h
	}
	t = b + 4
	g = *I(p.Add(a, v(u(h))+4))
	ab = base.B2i32(b == g)
	if b == g {
		goto i
	}
	w = t
j:
	if b == g {
		goto k
	}
	x = t
l:
	if x != q {
		b = w
		goto e
	}
b:
	if l1 != 0 {
		goto m
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 40, 4)))
	ao = m.T0[an].(func(*base.Module, i) i)(m, A)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	B = *I(p.Add(a, v(u(l0))+48))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 36, 4)))
	as = m.T0[ar].(func(*base.Module, i) i)(m, B)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn54169(m, ao, as)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
m:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	aw = *I(p.Add(a, v(u(l0))+48))
	Fn54140(m, av, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	C = *I(p.Add(a, v(u(l0))+52))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 40, 4)))
	D = m.T0[az].(func(*base.Module, i) i)(m, C)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 232, 4)))
	aD = m.T0[aC].(func(*base.Module, i) i)(m, D)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto n
	}
	k = *I(p.Add(a, v(u(l0))+52))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 36, 4)))
	E = m.T0[aG].(func(*base.Module, i) i)(m, k)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 344, 4)))
	aK = m.T0[aJ].(func(*base.Module, i) i)(m, E)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4)))
	if k != aN {
		goto c
	}
n:
	aO = *I(p.Add(a, v(u(l0))+24))
	F = *I(p.Add(a, v(u(l0))+52))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 40, 4)))
	G = m.T0[aQ].(func(*base.Module, i) i)(m, F)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	H = *I(p.Add(a, v(u(l0))+48))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 36, 4)))
	c = m.T0[aT].(func(*base.Module, i) i)(m, H)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Fn54143(m, aO, G, c, 0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 132, 4)))
	aY = m.T0[aX].(func(*base.Module, i) i)(m, c)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY != 0 {
		goto c
	}
	a0 = *I(p.Add(a, u(c)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 192, 4)))
	J = m.T0[a1].(func(*base.Module, i) i)(m, c)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto d
	}
	d = Fn11138(m, e+4, 307376)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto d
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 40, 4)))
	a6 = m.T0[a5].(func(*base.Module, i, i) i)(m, J, d)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto o
	}
	bb = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < bb {
		goto p
	}
	bc = *I(p.Add(a, u(d)))
	Fn9058(m, bc)
	a = m.M
p:
	if a6 == 0 {
		goto c
	}
	Fn54138(m, G, c)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
c:
	m.G0 = e + 16
	return
a:
	return
h:
	y = *I(p.Add(a, v(u(l0))+48))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 36, 4)))
	ae = m.T0[ad].(func(*base.Module, i) i)(m, y)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 40, 4)))
	ai = m.T0[ah].(func(*base.Module, i) i)(m, z)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = Fn54150(m, ae, ai, -1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
f:
	s = r + 32
	goto g
i:
	w = b
	goto j
k:
	x = g
	goto l
o:
	a8 = i(m.ExcTag)
	be = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	a9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < a9 {
		goto q
	}
	ba = *I(p.Add(a, u(d)))
	Fn9058(m, ba)
	a = m.M
q:
	{
		m.ExcTag = u(a8)
		m.ExcVals[0] = v(be)
		m.ExcPending = 1
	}
	goto a
d:
	goto a
}
func Fn56964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Y, c, x, g, Z, aa, y, n, ab, ac, z, ad, ae, A, d, h i
	var C, af, ag, D, E, ah, q, e, ai, aj, ak, al, am, an, ao, ap i
	var aq, ar, as, at, au, av, aw, F, G, H, ax, K, ay, az, aA, aB i
	var aC, aD, aE, aF i
	var r, s, L, l, f, N, o, O, P, Q, R, S, T, V, t, aG j
	var W, X, aH, w j
	_, _ = av, ay
	Y = m.G0
	c = Y - 96
	m.G0 = c
	x = l0 | 32
	if l2 == 1 {
		goto g
	}
	g = x
h:
	if g&256 != 0 {
		goto c
	}
	if g&8192 == 0 {
		goto i
	}
	Z = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	n = Z + 98392
d:
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	Fn52871(m, c+40, ab+16, c+95)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	z = c + 16
	s = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8)))
	L = 0
	l = 4294967295
	f = 32
	N = j(v(r) >> (uint(f) % 64))
	o = r&l*1048577 + N ^ 1653893711
	O = j(v(o) >> (uint(f) % 64))
	P = j(v(s) >> (uint(f) % 64))
	Q = o & l
	R = s & l
	S = Q * R
	T = j(v(S)>>(uint(f)%64)) + Q*P
	V = T&l + O*R
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8))) = L*s + L*o + O*P + j(v(T)>>(uint(f)%64)) + j(v(V)>>(uint(f)%64))
	*J(p.Add(a, u(z))) = V<<(uint(f)%64) | S&l
	ad = *I(p.Add(a, u(n)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 40, 4)))
	t = *J(p.Add(a, v(u(c))+40))
	aG = *J(p.Add(a, v(u(c))+24))
	W = o - t*aG
	if v(W) < v(t) {
		goto j
	}
	X = t
k:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(ae+base.I32_wrap_i64(W-X)<<2)), 0, 4)))
	if A == 0 {
		goto c
	}
	d = A
	h = 0
l:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	if af != base.I32_wrap_i64(r) {
		q = h
		goto e
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	if ag != base.I32_wrap_i64(N) {
		q = h
		goto e
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	E = *I(p.Add(a, u(d)))
	if E != l4 {
		goto f
	}
	if D != g {
		goto f
	}
	ah = *I(p.Add(a, v(u(d))+28))
	if u(l2) < u(ah) {
		goto m
	}
f:
	q = i(u(D&256)>>8) | h
e:
	if C != 0 {
		d = C
		h = q
		goto l
	}
c:
	e = Fn56903(m, c+40, l3, l1, l2, g)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if l5 != 0 {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = 1615
	*I(p.Add(a, v(u(c))+32)) = 512797
	aH = *J(p.Add(a, v(u(c))+32))
	*J(p.Add(a, v(u(c))+8)) = aH
	Fn52839(m, l4, c+8)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	al = *I(p.Add(a, v(u(e))+8))
	am = *I(p.Add(a, v(u(e))+12))
	an = Fn56949(m, l4, ak, al, e+24, am)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn56950(m, e, an)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l4, i(0), 4))), u(aq))
	ar = base.AtomicLoad32_8u(m, l4, i(28))
	if ar != 1 {
		goto b
	}
	as = 0
	base.AtomicStore32_8(m, l4, i(28), as)
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	Fn57688(m, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = 0
	aw = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[33])) = aw + 1
b:
	m.G0 = c + 96
	return
n:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	aB = *I(p.Add(a, v(u(e))+8))
	aC = *I(p.Add(a, v(u(e))+12))
	aD = Fn56949(m, l4, aA, aB, e+24, aC)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Fn56950(m, e, aD)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
m:
	F = i(1) << (uint(l2&7) % 32)
	G = d + i(u(l2)>>3)
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 56, 1))))
	if F&H != 0 {
		goto b
	}
	ax = i(j(H) | j(F))
	*B(p.Add(a, base.MemoryEA(m, v(u(G+56)), 0, 1))) = b(ax)
	K = 1
	ay = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, E, i(192), 4))), base.Ui32(K)))
	if h&K == 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+48)) = l2
	w = *J(p.Add(a, v(u(d))+20))
	*J(p.Add(a, v(u(c))+40)) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = w&4294967295*1048577 + j(v(w)>>32) ^ 1653893711
	Fn56965(m, d, c+40)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
g:
	g = x & -1537
	goto h
i:
	aa = 0
	y = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	if g&16384 != aa {
		n = y + 98408
		goto d
	}
	n = y + 98376
	goto d
a:
	return
j:
	X = 0
	goto k
}
func Fn57437(m *base.Module) {
	a := m.M
	var l, c, g, n, o, q, r, s, t, w, x, y, z, A, C, D i
	var E, F, G, H, K, L, N, O, P, Q, R, S, T, U, V, W i
	var X, Y, Z, e, aa, ab, ac, ad, ae, h, af, ag, ah, ai, aj, ak i
	var al i
	var am, f, d j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = n, q, s, w, y, A, D, F, H, L, O, Q, S, U, W, Y
	_, _, _, _, _ = ab, ad, af, ai, ak
	l = m.G0
	c = l - 112
	m.G0 = c
	base.MemoryCopy(m, c+8, i(11178428), i(96))
	g = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = g
	*I(p.Add(a, v(u(c))+104)) = c + g
	am = *J(p.Add(a, v(u(c))+104))
	*J(p.Add(a, u(c))) = am
	n = Fn52780(m, 18411840, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn9255(m, 23975, 0, 1024)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn11138(m, 18411860, 404434)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn9255(m, 23976, 0, 1024)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn11138(m, 18411872, 404450)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn9255(m, 23977, 0, 1024)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn11138(m, 18411884, 152595)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn9255(m, 23978, 0, 1024)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn11138(m, 18411896, 125528)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn9255(m, 23979, 0, 1024)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn11138(m, 18411908, 161942)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn9255(m, 23980, 0, 1024)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn11138(m, 18411920, 141385)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn9255(m, 23981, 0, 1024)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn11138(m, 18411932, 130403)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = Fn9255(m, 23982, 0, 1024)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	e = 0
	f = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 18411944, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, 0, 18411952, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, 0, 18411957, 8))) = f
	aa = *I(p.Add(a, base.MemoryEA(m, 0, 18515244, 4)))
	*I(p.Add(a, k[34])) = aa + 1
	*B(p.Add(a, k[35])) = b(e)
	*I(p.Add(a, k[36])) = e
	ab = Fn9255(m, 23983, e, 1024)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = Fn9255(m, 23984, 0, 1024)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	h = 0
	*I(p.Add(a, k[37])) = h
	*B(p.Add(a, k[38])) = b(h)
	base.MemoryFill(m, i(18412000), i(0), i(4097))
	af = Fn9255(m, 23985, 0, 1024)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.MemoryFill(m, i(18416108), i(0), i(52))
	ah = 0
	d = 0
	*J(p.Add(a, k[39])) = d
	*J(p.Add(a, k[40])) = -1
	*J(p.Add(a, k[41])) = d
	*J(p.Add(a, k[42])) = d
	*J(p.Add(a, k[43])) = d
	*J(p.Add(a, k[44])) = d
	ai = Fn9255(m, 23986, ah, 1024)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = Fn9255(m, 23987, 0, 1024)
	a = m.M
	al = m.ExcPending
	if al == 0 {
		m.G0 = c + 112
		return
	}
a:
	return
}
func Fn58614(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var an, c, w, l, e, ao, ap, aq, ar, x, n, as, at, au, y, av i
	var aw, z, A, ax, ay, C, az, D, aA, E, aB, o, aC, aD, F, G i
	var aE, aF, H, aG, K, aH, L, aI, aJ, aK, N, O, aL, aM, P, aN i
	var Q, aO, R, aP, aQ, aR, S, T, V, q, W, r, f, X, aS, aT i
	var Y, Z, aa, ab, aU, aV, ac, ad, aW, ae, aX, aY, aZ, a0, a1, af i
	var s, g, a2, ag, a3, ah, a4, a5, a6, a7, a8, a9, ba i
	var d, ai, bb, bc, aj, t, ak, bd, al, am, be, bf, bg, bh, h j
	_, _ = ar, a4
	an = m.G0
	c = an - 64
	m.G0 = c
	w = m.G1
	l = w + 528
	d = 0
h:
	e = 0
i:
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = ai
	*J(p.Add(a, v(u(c))+24)) = ai
	ao = Fn58610(m, l0, l1, c+24)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto j
	}
	if d == 0 {
		goto b
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	*I(p.Add(a, v(u(l0))+56)) = aq + base.I32_wrap_i64(d)
b:
	m.G0 = c + 64
	return
k:
	Fn58989(m, 206055, 500973, 69)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto k
l:
	Fn58598(m, s, c+44)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	d = d + 1
	goto h
m:
	X = Fn9143(m)
	a = m.M
	if X != 0 {
		goto n
	}
o:
	aT = 0
	Y = *I(p.Add(a, base.MemoryEA(m, 0, 18515156, 4)))
	if Y == aT {
		goto c
	}
	h = *J(p.Add(a, u(l2)))
	Z = 0
	aa = base.B2i32(Y == 1)
p:
	ab = *I(p.Add(a, base.MemoryEA(m, 0, 18515160, 4)))
	if aa&1 != 0 {
		af = ab
		goto q
	}
	aU = m.G1
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(aU+504)), 0, 1))))
	if aV != 0 {
		goto d
	}
	ac = m.G1
	ad = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(ac+504)), 0, 1))) = b(ad)
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac+512)), 0, 1))))
	if aW&ad != 0 {
		goto d
	}
	ae = m.G1
	aX = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(ae+512)), 0, 1))) = b(aX)
	aY = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(ae+508)), 0, 4))) = aY
d:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(w+508)), 0, 4)))
	a0 = *I(p.Add(a, k[45]))
	a1 = base.I32_rem_u_s(aZ, a0)
	af = ab + a1<<2
q:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = h
	s = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	*J(p.Add(a, v(u(c))+16)) = h
	g = Fn58592(m, s, l0, 2, c+16)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	ag = Z + 1
	a3 = *I(p.Add(a, k[45]))
	if u(a3) <= u(ag) {
		goto r
	}
	ah = 0
	if g == ah {
		Z = ag
		aa = ah
		goto p
	}
	*I(p.Add(a, v(u(c))+44)) = g
e:
	a4 = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, l0, i(4), 1)), 255, base.Ui32(i(0)), base.Ui32(i(1))))
	*J(p.Add(a, v(u(c))+8)) = h
	*J(p.Add(a, v(u(c))+32)) = h
	a5 = Fn58610(m, l0, l1, c+8)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 == 0 {
		goto l
	}
	Fn58593(m, s, c+44)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	*I(p.Add(a, v(u(l0))+56)) = a8 + base.I32_wrap_i64(d)
	goto b
j:
	ar = base.AtomicFence(m)
	x = *I(p.Add(a, base.MemoryEA(m, 0, 14870652, 4)))
	if u(x) <= u(e) {
		r = x
		f = e
		goto f
	}
	n = e
s:
	as = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	if as < 268435457 {
		goto t
	}
	at = *I(p.Add(a, k[46]))
	r = at
	f = n
f:
	if u(f) < u(r) {
		e = f
		goto i
	}
	goto m
a:
	return
u:
	r = W
	f = q
	goto f
t:
	au = 0
	y = *I(p.Add(a, base.MemoryEA(m, 0, 14870656, 4)))
	if y == au {
		goto g
	}
	av = m.G1
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(av+536)), 0, 1))))
	if aw != 0 {
		goto v
	}
	z = m.G1
	A = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(z+536)), 0, 1))) = b(A)
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+512)), 0, 1))))
	if ax&A == 0 {
		goto w
	}
	ay = m.G1
	E = ay + 508
x:
	aB = m.G1
	Fn53267(m)
	a = m.M
	bb = j(*U(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(aB+528)), 0, 8))) = bb
v:
	bc = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	aj = 0
	o = 14870720
	t = aj
	ak = aj
y:
	bd = *J(p.Add(a, base.MemoryEA(m, v(u(o+base.I32_wrap_i64(j(v(bc)>>(uint(t)%64)))&255<<6)), 0, 8)))
	al = bd ^ ak
	am = t + 8
	if am != 64 {
		o = o + 8
		t = am
		ak = al
		goto y
	}
	aC = m.G1
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC+536)), 0, 1))))
	if aD != 0 {
		goto z
	}
	F = m.G1
	G = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(F+536)), 0, 1))) = b(G)
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(F+512)), 0, 1))))
	if aE&G == 0 {
		goto A
	}
	aF = m.G1
	L = aF + 508
B:
	aI = m.G1
	Fn53267(m)
	a = m.M
	be = j(*U(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(aI+528)), 0, 8))) = be
z:
	*J(p.Add(a, u(l))) = al
	aJ = m.G1
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(aJ+536)), 0, 1))))
	if aK != 0 {
		goto C
	}
	N = m.G1
	O = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(N+536)), 0, 1))) = b(O)
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(N+512)), 0, 1))))
	if aL&O == 0 {
		goto D
	}
	aM = m.G1
	R = aM + 508
E:
	aP = m.G1
	Fn53267(m)
	a = m.M
	bf = j(*U(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(aP+528)), 0, 8))) = bf
C:
	aQ = 0
	aR = *I(p.Add(a, base.MemoryEA(m, 0, 14887104, 4)))
	bg = *J(p.Add(a, u(l)))
	bh = base.I64_rem_u_s(bg, base.I64_extend_i32_u(y))
	S = aR * base.I32_wrap_i64(bh)
	if S == aQ {
		goto g
	}
	T = S
F:
	V = T + -1
	if V != 0 {
		T = V
		goto F
	}
g:
	q = n + 1
	W = *I(p.Add(a, k[46]))
	if u(q) < u(W) {
		n = q
		goto s
	}
	goto u
w:
	C = m.G1
	az = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(C+512)), 0, 1))) = b(az)
	D = C + 508
	aA = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = aA
	E = D
	goto x
A:
	H = m.G1
	aG = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(H+512)), 0, 1))) = b(aG)
	K = H + 508
	aH = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = aH
	L = K
	goto B
D:
	P = m.G1
	aN = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(P+512)), 0, 1))) = b(aN)
	Q = P + 508
	aO = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = aO
	R = Q
	goto E
n:
	aS = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aS+28)), 0, 4))) = X
	goto o
r:
	*I(p.Add(a, v(u(c))+44)) = g
	if g == 0 {
		goto c
	}
	goto e
	goto e
}
func Fn61311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, ao, S, ap, aq, T, ar, V, f, x, y, z, A, C, c, d i
	var as, D, at, l, n, W, au, X, E, av, aw, F, G, Y, g, h i
	var k, ax, Z, H, ay, o, az, aA, aB, aC, aD, aa, K, ab, aE, aF i
	var aG, q, ac, L, aH, aI, aJ, ad, ae, af, ag, ah, r, N, s, O i
	var t, ai, aK, aj, aL, aM, aN, aO, P, aP, ak, Q, al, aQ, aR, aS i
	var w, am, an, aT, aU, aV, aW, aX, R j
	_, _, _ = aq, aO, aS
	e = l0 + 116
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if ao&15 != 0 {
		goto i
	}
	S = 0
	ap = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(S), base.Ui32(i(10))))
	if ap == S {
		goto j
	}
i:
	aq = Fn9547(m, e, 0)
	a = m.M
j:
	T = 0
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if ar == T {
		aj = T
		goto c
	}
	V = l1 & 32
	f = 0
	x = f
	w = 0
	y = 1
	z = f
	A = f
	C = f
	c = f
k:
	d = m.T0[l2].(func(*base.Module, i) i)(m, l3)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if d != 0 {
		goto l
	}
	if V != 0 {
		r = x
		R = w
		N = y
		s = 1
		O = A
		t = c
		goto b
	}
	P = c
d:
	aP = m.G1
	ak = aP + 496
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4))) = 143
	Q = ak
	al = P
m:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if al != 1 {
		goto n
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	Fn9058(m, aR)
	a = m.M
	*I(p.Add(a, v(u(l0))+112)) = 0
n:
	aS = Fn9550(m, e)
	a = m.M
	*I(p.Add(a, u(Q))) = aQ
	return 1
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4))) = aj
	aL = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 1))) = b(aL)
	aM = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+12)) = aM
	aN = *I(p.Add(a, v(u(l0))+52))
	*I(p.Add(a, v(u(l0))+52)) = aN & -32773
	aO = Fn9550(m, e)
	a = m.M
	return 0
o:
	if s&1 != 0 {
		P = t
		goto d
	}
	aj = r
	goto c
b:
	ai = C + 1
	aK = *I(p.Add(a, v(u(l0))+48))
	if u(ai) < u(aK) {
		x = r
		w = R
		y = N
		z = s
		A = O
		C = ai
		c = t
		goto k
	}
	goto o
l:
	if y&1 != 0 {
		goto p
	}
	g = x
	h = A
	k = c
e:
	ax = *I(p.Add(a, u(l0)))
	Z = ax + C<<4
	*J(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 8))) = w
	*I(p.Add(a, u(Z))) = d
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	am = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 40, 8)))
	an = am + w
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	o = *I(p.Add(a, u(d)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 268, 4)))
	if ay == az {
		goto q
	}
	if V != 0 {
		goto r
	}
	P = k
	goto d
a:
	return 0
p:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 268, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))) = at
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 336, 4)))
	W = *I(p.Add(a, v(u(D))+304))
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))))
	if au != 1 {
		goto s
	}
	if l == 0 {
		goto f
	}
	Fn9058(m, l)
	a = m.M
	*I(p.Add(a, v(u(l0))+112)) = 0
f:
	X = n << 2
	E = Fn52206(m, X, 16)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+112)) = E
	if E != 0 {
		F = 1
		G = X
		Y = E
		goto g
	}
	aw = m.G1
	Q = aw + 496
	al = c
	goto m
g:
	if G == 0 {
		g = W
		h = n
		k = F
		goto e
	}
	base.MemoryFill(m, Y, i(0), G)
	g = W
	h = n
	k = F
	goto e
s:
	if l == 0 {
		goto f
	}
	F = c
	G = n << 2
	Y = l
	goto g
h:
	r = af
	R = an
	N = ag
	s = ah
	O = h
	t = k
	goto b
q:
	aC = *I(p.Add(a, v(u(l0))+52))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 528, 4)))
	*I(p.Add(a, v(u(l0))+52)) = aC | aD
	aT = *J(p.Add(a, v(u(l0))+16))
	aU = *J(p.Add(a, u(H)))
	*J(p.Add(a, v(u(l0))+16)) = aT + aU
	aV = *J(p.Add(a, v(u(l0))+24))
	aW = *J(p.Add(a, v(u(H))+8))
	*J(p.Add(a, v(u(l0))+24)) = aV + aW
	aX = *J(p.Add(a, v(u(l0))+32))
	*J(p.Add(a, v(u(l0))+32)) = aX + am
	aa = *I(p.Add(a, v(u(o))+304))
	if u(g) < u(aa) {
		goto t
	}
	K = aa
u:
	ab = 0
	if h != 0 {
		goto v
	}
	r = K
	R = an
	N = ab
	s = z
	O = 0
	t = k
	goto b
r:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 4)))
	Fn61252(m, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	af = g
	ag = 0
	ah = 1
	goto h
t:
	K = g
	goto u
v:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	aF = *I(p.Add(a, v(u(l0))+48))
	aG = *I(p.Add(a, v(u(o))+120))
	q = aE
	ac = h
	L = aG
w:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	aJ = base.I32_div_u_s(aI, aF)
	*I(p.Add(a, u(q))) = aH + aJ
	ad = 4
	ae = ac + -1
	if ae != 0 {
		q = q + ad
		ac = ae
		L = L + ad
		goto w
	}
	af = K
	ag = ab
	ah = z
	goto h
}
func Fn63177(m *base.Module, l0 int32) int32 {
	var d u
	a := m.M
	var e, G, f, g, y, H, K, z, L, A, c, h, N, O, k, P i
	var Q, l, R, S, n, T, V, B, C, o, W, X, b, D, Y, Z i
	var aa, E, q, r, s, ab, ac, ad, ae, t, F, w, af, x, ag, ah i
	var ai j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 444, 4)))
	*I(p.Add(a, v(u(l0))+432)) = e
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 448, 8)))
	*J(p.Add(a, v(u(l0))+436)) = ai
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18540964), 4)))))
	if u(G) <= u(e) {
		goto c
	}
	f = e
h:
	d++
	if d&1023 == 0 {
		base.SpinRelax()
	}
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(f)>>5)&134217724, i(18541104), 4)))))
	if g == 0 {
		goto c
	}
	y = f & 127
	H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(72), 4)))))
	if u(H) <= u(y) {
		goto c
	}
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(68), 4)))))
	z = K + y*896
	L = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, z, i(436), 4)))))
	if L&3 != 2 {
		goto e
	}
	A = *I(p.Add(a, v(u(l0))+436))
	if 8 < u(A) {
		goto e
	}
	c = A
i:
	d++
	if d&2047 == 0 {
		base.SpinRelax()
	}
	switch c + -1 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	case 6:
		goto p
	case 7:
		goto q
	default:
		t = 0
	}
f:
	F = 1
	*I(p.Add(a, v(u(l0))+440)) = F
	w = t + F
	*I(p.Add(a, v(u(l0))+436)) = w
	if u(w) < 9 {
		c = w
		goto i
	}
e:
	*J(p.Add(a, v(u(l0))+436)) = 4294967297
	af = *I(p.Add(a, v(u(l0))+432))
	x = af + 1
	*I(p.Add(a, v(u(l0))+432)) = x
	ag = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18540964), 4)))))
	if u(x) < u(ag) {
		f = x
		goto h
	}
c:
	*J(p.Add(a, v(u(l0))+436)) = 4294967297
	ah = *I(p.Add(a, v(u(l0))+432))
	*I(p.Add(a, v(u(l0))+432)) = ah + 1
	return 137
a:
	ae = *I(p.Add(a, v(u(l0))+436))
	t = ae
	goto f
d:
	*I(p.Add(a, v(u(l0))+452)) = s
	*I(p.Add(a, v(u(l0))+448)) = q
	ab = *I(p.Add(a, v(u(l0))+432))
	*I(p.Add(a, v(u(l0))+444)) = ab
	ac = Fn63178(m, l0, z, r)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto r
	}
	return ac
g:
	q = c
	r = E
	s = 2
	goto d
q:
	aa = *I(p.Add(a, v(u(l0))+440))
	if aa != 1 {
		goto a
	}
	E = 18700608
	goto g
p:
	Z = *I(p.Add(a, v(u(l0))+440))
	if Z != 1 {
		goto a
	}
	E = 18700416
	goto g
b:
	D = *I(p.Add(a, v(u(l0))+436))
	if b == 0 {
		t = D
		goto f
	}
	Y = *I(p.Add(a, v(u(l0))+440))
	q = D
	r = b
	s = Y + 1
	goto d
o:
	o = *I(p.Add(a, v(u(l0))+440))
	if o == 0 {
		goto a
	}
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701420), 4)))))
	if u(W) < u(o) {
		goto a
	}
	X = *I(p.Add(a, base.MemoryEA(m, 0, 18701348, 4)))
	b = X + o*320 + -320
	goto b
n:
	B = *I(p.Add(a, v(u(l0))+440))
	if B == 1 {
		goto s
	}
	if B == 2 {
		goto t
	}
	C = 0
u:
	b = C
	goto b
m:
	n = *I(p.Add(a, v(u(l0))+440))
	if n == 0 {
		goto a
	}
	T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701396), 4)))))
	if u(T) < u(n) {
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, 0, 18701308, 4)))
	b = V + n*320 + -320
	goto b
l:
	l = *I(p.Add(a, v(u(l0))+440))
	if l == 0 {
		goto a
	}
	R = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701368), 4)))))
	if u(R) < u(l) {
		goto a
	}
	S = *I(p.Add(a, base.MemoryEA(m, 0, 18699172, 4)))
	b = S + l<<8 + -256
	goto b
k:
	k = *I(p.Add(a, v(u(l0))+440))
	if k == 0 {
		goto a
	}
	P = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701360), 4)))))
	if u(P) < u(k) {
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, 0, 18699168, 4)))
	b = Q + k<<8 + -256
	goto b
j:
	h = *I(p.Add(a, v(u(l0))+440))
	if h == 0 {
		goto a
	}
	N = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701352), 4)))))
	if u(N) < u(h) {
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, 0, 18699164, 4)))
	b = O + h<<8 + -256
	goto b
s:
	q = c
	r = 18700032
	s = 2
	goto d
t:
	C = 18700224
	goto u
r:
	return 0
}
func Fn63193(m *base.Module, l0 int32) int32 {
	var d u
	a := m.M
	var e, G, f, g, y, H, K, z, L, A, c, h, N, O, k, P i
	var Q, l, R, S, n, T, V, B, C, o, W, X, b, D, Y, Z i
	var aa, E, q, r, s, ab, ac, ad, ae, t, F, w, af, x, ag, ah i
	var ai j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 348, 4)))
	*I(p.Add(a, v(u(l0))+336)) = e
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 352, 8)))
	*J(p.Add(a, v(u(l0))+340)) = ai
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18542348), 4)))))
	if u(G) <= u(e) {
		goto c
	}
	f = e
h:
	d++
	if d&1023 == 0 {
		base.SpinRelax()
	}
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(f)>>5)&134217724, i(18542488), 4)))))
	if g == 0 {
		goto c
	}
	y = f & 127
	H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(72), 4)))))
	if u(H) <= u(y) {
		goto c
	}
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(68), 4)))))
	z = K + y*768
	L = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, z, i(436), 4)))))
	if L&3 != 2 {
		goto e
	}
	A = *I(p.Add(a, v(u(l0))+340))
	if 8 < u(A) {
		goto e
	}
	c = A
i:
	d++
	if d&2047 == 0 {
		base.SpinRelax()
	}
	switch c + -1 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	case 6:
		goto p
	case 7:
		goto q
	default:
		t = 0
	}
f:
	F = 1
	*I(p.Add(a, v(u(l0))+344)) = F
	w = t + F
	*I(p.Add(a, v(u(l0))+340)) = w
	if u(w) < 9 {
		c = w
		goto i
	}
e:
	*J(p.Add(a, v(u(l0))+340)) = 4294967297
	af = *I(p.Add(a, v(u(l0))+336))
	x = af + 1
	*I(p.Add(a, v(u(l0))+336)) = x
	ag = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18542348), 4)))))
	if u(x) < u(ag) {
		f = x
		goto h
	}
c:
	*J(p.Add(a, v(u(l0))+340)) = 4294967297
	ah = *I(p.Add(a, v(u(l0))+336))
	*I(p.Add(a, v(u(l0))+336)) = ah + 1
	return 137
a:
	ae = *I(p.Add(a, v(u(l0))+340))
	t = ae
	goto f
d:
	*I(p.Add(a, v(u(l0))+356)) = s
	*I(p.Add(a, v(u(l0))+352)) = q
	ab = *I(p.Add(a, v(u(l0))+336))
	*I(p.Add(a, v(u(l0))+348)) = ab
	ac = Fn63194(m, l0, z, r)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto r
	}
	return ac
g:
	q = c
	r = E
	s = 2
	goto d
q:
	aa = *I(p.Add(a, v(u(l0))+344))
	if aa != 1 {
		goto a
	}
	E = 18700608
	goto g
p:
	Z = *I(p.Add(a, v(u(l0))+344))
	if Z != 1 {
		goto a
	}
	E = 18700416
	goto g
b:
	D = *I(p.Add(a, v(u(l0))+340))
	if b == 0 {
		t = D
		goto f
	}
	Y = *I(p.Add(a, v(u(l0))+344))
	q = D
	r = b
	s = Y + 1
	goto d
o:
	o = *I(p.Add(a, v(u(l0))+344))
	if o == 0 {
		goto a
	}
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701420), 4)))))
	if u(W) < u(o) {
		goto a
	}
	X = *I(p.Add(a, base.MemoryEA(m, 0, 18701348, 4)))
	b = X + o*320 + -320
	goto b
n:
	B = *I(p.Add(a, v(u(l0))+344))
	if B == 1 {
		goto s
	}
	if B == 2 {
		goto t
	}
	C = 0
u:
	b = C
	goto b
m:
	n = *I(p.Add(a, v(u(l0))+344))
	if n == 0 {
		goto a
	}
	T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701396), 4)))))
	if u(T) < u(n) {
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, 0, 18701308, 4)))
	b = V + n*320 + -320
	goto b
l:
	l = *I(p.Add(a, v(u(l0))+344))
	if l == 0 {
		goto a
	}
	R = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701368), 4)))))
	if u(R) < u(l) {
		goto a
	}
	S = *I(p.Add(a, base.MemoryEA(m, 0, 18699172, 4)))
	b = S + l<<8 + -256
	goto b
k:
	k = *I(p.Add(a, v(u(l0))+344))
	if k == 0 {
		goto a
	}
	P = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701360), 4)))))
	if u(P) < u(k) {
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, 0, 18699168, 4)))
	b = Q + k<<8 + -256
	goto b
j:
	h = *I(p.Add(a, v(u(l0))+344))
	if h == 0 {
		goto a
	}
	N = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701352), 4)))))
	if u(N) < u(h) {
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, 0, 18699164, 4)))
	b = O + h<<8 + -256
	goto b
s:
	q = c
	r = 18700032
	s = 2
	goto d
t:
	C = 18700224
	goto u
r:
	return 0
}
func Fn63225(m *base.Module, l0 int32) int32 {
	var d u
	a := m.M
	var e, G, f, g, y, H, K, z, L, A, c, h, N, O, k, P i
	var Q, l, R, S, n, T, V, B, C, o, W, X, b, D, Y, Z i
	var aa, E, q, r, s, ab, ac, ad, ae, t, F, w, af, x, ag, ah i
	var ai j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4)))
	*I(p.Add(a, v(u(l0))+176)) = e
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 8)))
	*J(p.Add(a, v(u(l0))+180)) = ai
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18541656), 4)))))
	if u(G) <= u(e) {
		goto c
	}
	f = e
h:
	d++
	if d&1023 == 0 {
		base.SpinRelax()
	}
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(f)>>5)&134217724, i(18541796), 4)))))
	if g == 0 {
		goto c
	}
	y = f & 127
	H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(72), 4)))))
	if u(H) <= u(y) {
		goto c
	}
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(68), 4)))))
	z = K + y*576
	L = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, z, i(436), 4)))))
	if L&3 != 2 {
		goto e
	}
	A = *I(p.Add(a, v(u(l0))+180))
	if 8 < u(A) {
		goto e
	}
	c = A
i:
	d++
	if d&2047 == 0 {
		base.SpinRelax()
	}
	switch c + -1 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	case 6:
		goto p
	case 7:
		goto q
	default:
		t = 0
	}
f:
	F = 1
	*I(p.Add(a, v(u(l0))+184)) = F
	w = t + F
	*I(p.Add(a, v(u(l0))+180)) = w
	if u(w) < 9 {
		c = w
		goto i
	}
e:
	*J(p.Add(a, v(u(l0))+180)) = 4294967297
	af = *I(p.Add(a, v(u(l0))+176))
	x = af + 1
	*I(p.Add(a, v(u(l0))+176)) = x
	ag = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18541656), 4)))))
	if u(x) < u(ag) {
		f = x
		goto h
	}
c:
	*J(p.Add(a, v(u(l0))+180)) = 4294967297
	ah = *I(p.Add(a, v(u(l0))+176))
	*I(p.Add(a, v(u(l0))+176)) = ah + 1
	return 137
a:
	ae = *I(p.Add(a, v(u(l0))+180))
	t = ae
	goto f
d:
	*I(p.Add(a, v(u(l0))+196)) = s
	*I(p.Add(a, v(u(l0))+192)) = q
	ab = *I(p.Add(a, v(u(l0))+176))
	*I(p.Add(a, v(u(l0))+188)) = ab
	ac = Fn63226(m, l0, z, r)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto r
	}
	return ac
g:
	q = c
	r = E
	s = 2
	goto d
q:
	aa = *I(p.Add(a, v(u(l0))+184))
	if aa != 1 {
		goto a
	}
	E = 18700608
	goto g
p:
	Z = *I(p.Add(a, v(u(l0))+184))
	if Z != 1 {
		goto a
	}
	E = 18700416
	goto g
b:
	D = *I(p.Add(a, v(u(l0))+180))
	if b == 0 {
		t = D
		goto f
	}
	Y = *I(p.Add(a, v(u(l0))+184))
	q = D
	r = b
	s = Y + 1
	goto d
o:
	o = *I(p.Add(a, v(u(l0))+184))
	if o == 0 {
		goto a
	}
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701420), 4)))))
	if u(W) < u(o) {
		goto a
	}
	X = *I(p.Add(a, base.MemoryEA(m, 0, 18701348, 4)))
	b = X + o*320 + -320
	goto b
n:
	B = *I(p.Add(a, v(u(l0))+184))
	if B == 1 {
		goto s
	}
	if B == 2 {
		goto t
	}
	C = 0
u:
	b = C
	goto b
m:
	n = *I(p.Add(a, v(u(l0))+184))
	if n == 0 {
		goto a
	}
	T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701396), 4)))))
	if u(T) < u(n) {
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, 0, 18701308, 4)))
	b = V + n*320 + -320
	goto b
l:
	l = *I(p.Add(a, v(u(l0))+184))
	if l == 0 {
		goto a
	}
	R = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701368), 4)))))
	if u(R) < u(l) {
		goto a
	}
	S = *I(p.Add(a, base.MemoryEA(m, 0, 18699172, 4)))
	b = S + l<<8 + -256
	goto b
k:
	k = *I(p.Add(a, v(u(l0))+184))
	if k == 0 {
		goto a
	}
	P = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701360), 4)))))
	if u(P) < u(k) {
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, 0, 18699168, 4)))
	b = Q + k<<8 + -256
	goto b
j:
	h = *I(p.Add(a, v(u(l0))+184))
	if h == 0 {
		goto a
	}
	N = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701352), 4)))))
	if u(N) < u(h) {
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, 0, 18699164, 4)))
	b = O + h<<8 + -256
	goto b
s:
	q = c
	r = 18700032
	s = 2
	goto d
t:
	C = 18700224
	goto u
r:
	return 0
}
func Fn64449(m *base.Module) {
	a := m.M
	var b, o, f, q, r, c, g, d, h, e, l i
	var n, s j
	_, _ = o, q
	b = 0
	for {
		n = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(b+i(k[47]))), 0, 8))) = n
		*J(p.Add(a, base.MemoryEA(m, v(u(b+i(k[48]))), 0, 8))) = n
		*I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[49]))), 0, 4))) = 1065353216
		o = Fn8041(m, b+18744852)
		a = m.M
		f = b + 192
		if f != 3145728 {
			b = f
			continue
		}
		break
		break
	}
	q = Fn9255(m, 27741, 0, 1024)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		return
	}
	c = -1048576
	for {
		*I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[50]))), 0, 4))) = 0
		g = c + 64
		if g != 0 {
			c = g
			continue
		}
		break
		break
	}
	d = 1048576
	for {
		*J(p.Add(a, base.MemoryEA(m, v(u(d+i(k[51]))), 0, 8))) = 0
		h = d + 64
		if h != 2097152 {
			d = h
			continue
		}
		break
		break
	}
	e = 1048576
	for {
		s = -1
		atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, e+21890560, i(0), 8))), v(s))
		l = e + 64
		if l != 2097152 {
			e = l
			continue
		}
		break
		break
	}
	return
}
func Fn65903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, c, X, Y, Z, aa, J, a1, ab, ac, a2, K, L, ad, a3, ae i
	var a4, af, N, ag, D, O, ah, a5, ai, h, aj, a6, ak, a7, al, am i
	var an, ao, ap, b, aq, d, e, ar, P, a8, a9, as, at, E, au, Q i
	var av, aw, ax, R, ba, y, ay, F, az, aA, aB, k, aC, aD, aE, aF i
	var aG, z, l, bb, bc, aH, S, n, bd, be, aI, f, G, aJ, aK, aL i
	var aM, aN, o, aO, aP, aQ, aR, aS, A, q, bf, bg, aT, T, r, bh i
	var bi, aU, U, aV, s, C, bj, bk, aW, t, V, bl, bm, aX, g, w i
	var aY, aZ, W, a0 i
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = l1 - x
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4)))
	Y = i(1) << (uint(X) % 32)
	Z = c - Y
	if u(c) < u(Z) {
		goto k
	}
	aa = Z
l:
	J = *I(p.Add(a, v(u(l0))+16))
	a1 = *I(p.Add(a, v(u(l0))+184))
	ab = i(1) << (uint(a1) % 32)
	if u(ab) < u(c-J) {
		goto m
	}
	ac = J
n:
	a2 = *I(p.Add(a, v(u(l0))+24))
	if a2 != 0 {
		goto o
	}
	K = ac
p:
	L = *I(p.Add(a, v(u(l0))+28))
	if u(c) < u(L) {
		goto q
	}
	ad = c
r:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 4)))
	ae = 32 - a3
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	af = *I(p.Add(a, v(u(l0))+8))
	N = *I(p.Add(a, v(u(l0))+12))
	ag = af + N
	D = x + N
	O = -1
	ah = *I(p.Add(a, v(u(l0))+92))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	ai = *I(p.Add(a, v(u(l0))+100))
	h = L
s:
	if ad == h {
		goto t
	}
	aj = 2
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(x+h)), 0, 4)))
	ak = ah + i(u(a6*-1640531535)>>(uint(ae)%32))<<(uint(aj)%32)
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ai+h&i(j(O<<(uint(X)%32))^j(O))<<(uint(aj)%32))), 0, 4))) = a7
	*I(p.Add(a, u(ak))) = h
	if a5 == 0 {
		h = h + 1
		goto s
	}
t:
	*I(p.Add(a, v(u(l0))+28)) = c
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(ah+i(u(al*-1640531535)>>(uint(ae)%32))<<2)), 0, 4)))
	if u(am) < u(K) {
		W = 3
		goto c
	}
	an = -3
	ao = 4
	ap = 3
	b = l1 + ao
	aq = l2 + an
	d = am
	e = ap
	ar = i(1) << (uint(a4) % 32)
u:
	if u(d) < u(N) {
		goto v
	}
	P = x + d
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(P+e+-3)), 0, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(l1+an+e)), 0, 4)))
	if a8 != a9 {
		w = e
		goto a
	}
	if u(l1) < u(aq) {
		goto w
	}
	s = l1
	C = P
x:
	if u(l2+-1) <= u(s) {
		t = s
		V = C
		goto d
	}
	bj = i(*H(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 2))))
	bk = i(*H(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 2))))
	if bj != bk {
		t = s
		V = C
		goto d
	}
	aW = 2
	t = s + aW
	V = C + aW
d:
	if u(l2) <= u(t) {
		aX = t
		goto y
	}
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	aX = t + base.B2i32(bl == bm)
y:
	g = aX - l1
b:
	if u(g) <= u(e) {
		w = e
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c + ap - d
	if l1+g == l2 {
		W = g
		goto c
	}
	w = g
a:
	if u(d) <= u(aa) {
		goto e
	}
	aY = ar + -1
	if aY == 0 {
		goto e
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(ai+d&i(j(Y)+j(O))<<2)), 0, 4)))
	if u(K) <= u(aZ) {
		d = aZ
		e = w
		ar = aY
		goto u
	}
	W = w
c:
	return W
k:
	aa = 0
	goto l
m:
	ac = c - ab
	goto n
o:
	K = J
	goto p
q:
	ad = L
	goto r
e:
	return w
z:
	g = i(u(base.I32_ctz(at^as)) >> 3)
	goto b
v:
	R = af + d
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if ba != al {
		w = e
		goto a
	}
	y = R + 4
	ay = b + (ag - y)
	if u(ay) < u(l2) {
		goto A
	}
	F = l2
B:
	az = F + -3
	if u(az) <= u(b) {
		z = y
		l = b
		goto f
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if aA != aB {
		goto C
	}
	a0 = 8
	k = 0
D:
	aC = l1 + a0 + k
	if u(az) <= u(aC) {
		goto E
	}
	aD = k + 4
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(R+a0+k)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	if aE == aF {
		k = aD
		goto D
	}
	f = i(u(base.I32_ctz(aF^aE))>>3) + aD
g:
	if y+f != ag {
		aV = f
		goto F
	}
	G = b + f
	aJ = l2 + -3
	if u(G) < u(aJ) {
		goto G
	}
	A = D
	q = G
H:
	if u(l2+-1) <= u(q) {
		T = A
		r = q
		goto h
	}
	bf = i(*H(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 2))))
	bg = i(*H(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 2))))
	if bf != bg {
		T = A
		r = q
		goto h
	}
	aT = 2
	T = A + aT
	r = q + aT
h:
	if u(l2) <= u(r) {
		aU = r
		goto I
	}
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	aU = r + base.B2i32(bh == bi)
I:
	U = aU - G
i:
	aV = U + f
F:
	g = aV + 4
	goto b
w:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	at = *I(p.Add(a, u(l1)))
	if as != at {
		goto z
	}
	E = 0
J:
	au = x + ao + d + E
	Q = b + E
	if u(aq) <= u(Q) {
		s = Q
		C = au
		goto x
	}
	av = E + 4
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if aw == ax {
		E = av
		goto J
	}
	g = i(u(base.I32_ctz(ax^aw))>>3) + av
	goto b
C:
	f = i(u(base.I32_ctz(aB^aA)) >> 3)
	goto g
f:
	if u(F+-1) <= u(l) {
		S = z
		n = l
		goto j
	}
	bb = i(*H(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 2))))
	bc = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 2))))
	if bb != bc {
		S = z
		n = l
		goto j
	}
	aH = 2
	S = z + aH
	n = l + aH
j:
	if u(F) <= u(n) {
		aI = n
		goto K
	}
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))))
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	aI = n + base.B2i32(bd == be)
K:
	f = aI - b
	goto g
A:
	F = ay
	goto B
E:
	aG = 4
	z = y + k + aG
	l = b + k + aG
	goto f
L:
	U = i(u(base.I32_ctz(aL^aK)) >> 3)
	goto i
G:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if aK != aL {
		goto L
	}
	aM = 4
	aN = b + f
	o = 0
M:
	aO = aN + aM + o
	if u(aJ) <= u(aO) {
		goto N
	}
	aP = o + 4
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(D+aM+o)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	if aQ == aR {
		o = aP
		goto M
	}
	U = i(u(base.I32_ctz(aR^aQ))>>3) + aP
	goto i
N:
	aS = 4
	A = D + o + aS
	q = aN + o + aS
	goto H
}
func Fn65989(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var g, c, N, e, O, w, x, k, y, z, A, P, l, C, Q, R i
	var S, U, n, o, D, q, V, W, X, Y, r, E, Z, aa, aq, ar i
	var ab, ac, ad, F, f, ae, af, G, ag, ah, s, ai, aj, ak, d, K i
	var al, am, L, as, an, ao, at, au, av, ap i
	var t j
	g = l0 + 12
	c = i(1) << (uint(l5) % 32)
	N = -1
	e = i(j(c) + j(N))
	if l2 != N {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l5
	*I(p.Add(a, u(l0))) = 1
b:
	V = 3
	W = 1
	X = i(u(c)>>(uint(V)%32)) + i(u(c)>>(uint(W)%32)) + V
	Y = 0
	r = Y
	E = Y
c:
	Z = 3
	aa = l6 + E
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa+106)), 0, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+r&e<<(uint(Z)%32))), 0, 4))) = aq
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa+107)), 0, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+(r+X)&e<<(uint(Z)%32))), 0, 4))) = ar
	ab = E + 2
	if u(ab) < u(c) {
		r = (r + X<<(uint(W)%32)) & e
		E = ab
		goto c
	}
d:
	ak = c
	d = l0 + 12
e:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	al = 1
	am = l6 + K<<(uint(al)%32)
	L = i(*H(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 2))))
	as = L + al
	*H(p.Add(a, u(am))) = h(as)
	an = -1
	ao = l5 + -31 + base.I32_clz(L)
	*B(p.Add(a, base.MemoryEA(m, v(u(d+an)), 0, 1))) = b(ao)
	at = L<<(uint(ao&255)%32) - c
	*H(p.Add(a, base.MemoryEA(m, v(u(d+-4)), 0, 2))) = h(at)
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4+K)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d+-2)), 0, 1))) = b(au)
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l3+K<<2)), 0, 4)))
	*I(p.Add(a, u(d))) = av
	ap = ak + an
	if ap != 0 {
		ak = ap
		d = d + 8
		goto e
	}
	return
f:
	ac = 3
	ad = 0
	F = ad
	f = ad
g:
	ae = 1
	af = i(*T(p.Add(a, base.MemoryEA(m, v(u(l1+f<<(uint(ae)%32))), 0, 2))))
	if af < ae {
		aj = F
		goto h
	}
	G = F
	ag = 0
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(g+G<<3)), 0, 4))) = f
	ah = G
j:
	s = (i(u(c)>>(uint(ac)%32)) + i(u(c)>>1) + ac + ah) & e
	if u(l) < u(s) {
		ah = s
		goto j
	}
	ai = ag + 1
	if ai != af {
		G = s
		ag = ai
		goto i
	}
	aj = s
h:
	if f != l2 {
		F = aj
		f = f + 1
		goto g
	}
	goto d
a:
	O = 1
	w = l1
	x = l6
	k = e
	y = O
	z = 0
k:
	A = i(*H(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 2))))
	if A != 65535 {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g+k<<3)), 0, 4))) = z
	l = k + -1
	C = y
	Q = 1
m:
	*H(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 2))) = h(Q)
	R = 2
	S = z + 1
	if l2+O != S {
		w = w + R
		x = x + R
		k = l
		y = C
		z = S
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l5
	*I(p.Add(a, u(l0))) = C
	if l != e {
		goto f
	}
	U = 0
	n = U
	o = U
	t = 0
n:
	*J(p.Add(a, base.MemoryEA(m, v(u(l6+106+n)), 0, 8))) = t
	D = i(*T(p.Add(a, base.MemoryEA(m, v(u(l1+o<<1)), 0, 2))))
	if D < 9 {
		goto o
	}
	q = 114
p:
	*J(p.Add(a, base.MemoryEA(m, v(u(l6+n+q)), 0, 8))) = t
	if q+-98 < D {
		q = q + 8
		goto p
	}
o:
	if base.B2i32(o == l2) == 0 {
		n = n + D
		o = o + 1
		t = t + 72340172838076673
		goto n
	}
	goto b
l:
	if base.I32_extend16_s(A) < i(65536)<<(uint(l5+-1)%32)>>16 {
		goto q
	}
	P = 0
r:
	l = k
	C = P
	Q = A
	goto m
q:
	P = y
	goto r
}
func Fn66272(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c9, z, c, s, da, A, d, Z, a4, a5, a6, a7, a8, e, db, P i
	var Q, a9, ba, aa, bb, ab, ac, C, bc, D, bd, be, bf, bg, dc, dd i
	var bh, bi, ad, ae, af, bj, bk, bl, bm, bn, t, ag, bo, bp, bq, de i
	var br, ah, bs, df, ai, bt, aj, dg, bu, bv, R, bw, bx, by, ak, dh i
	var bz, bA, di, dj, dk, dl, dm, al, dn, bB, l, am, bC, bD, do, bE i
	var bF, n, bG, bH, bI, bJ, S, an, ao, bK, bL, bM, bN, ap, aq, dp i
	var dq, ar, bO, bP, bQ, E, as, at, bR, bS, bT, bU, dr, bV, ds, dt i
	var au, av, aw, bW, du, dv, ax, ay, az, aA, bX, bY, bZ, aB, b0, b1 i
	var b2, aC, aD, aE, dw, aF, dx, dy, dz, dA, b3, dB, b4, dC, b5, dD i
	var w, dE, b6, aG, dF, T, U, b7, dG, b8, dH, f, dI, b9, dJ, g i
	var ca, dK, dL, V, dM, aH, cb, cc, cd, F, G, ce, cf, cg, ch, ci i
	var dN, cj, ck, aI, q, aJ, K, cl, aK, x, cm, dO, cn, co, aL, cp i
	var aM, dP, cq, cr, cs, aN, ct, cu, cv, aO, cw, dQ, dR, dS, cx, dT i
	var W, cy, aP, cz, cA, cB, aQ, cC, dU, dV, dW, o, dX, cD, k, cE i
	var dY, dZ, X, d0, aR, cF, cG, cH, L, N, cI, cJ, cK, cL, cM, d1 i
	var cN, cO, aS, r, aT, O, cP, aU, y, cQ, d2, cR, cS, aV, cT, aW i
	var d3, cU, cV, cW, aX, cX, cY, cZ, aY, c0, d4, d5, d6, c1, d7, Y i
	var c2, aZ, c3, c4, c5, a0, c6, d8, a1, c7, d9, c8, a2, a3 i
	var ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep j
	var eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF j
	var eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP j
	c9 = m.G0
	z = c9 - 16
	m.G0 = z
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	da = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c == da {
		goto n
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
	if A == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(s+(A+-1)&255<<2+248)), 0, 4)))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 6, 1))))
	if 9 < u(Z) {
		goto a
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	a5 = 255
	a6 = 10
	a7 = i(u((a6-Z)&a5) >> (uint(base.B2i32(u(a4&254) < u(a6))) % 32))
	a8 = 1
	if u(a8) < u(a7) {
		goto o
	}
	e = a8
p:
	if u(e) <= u(a4&a5) {
		goto q
	}
	if 9 < u((e+Z)&255) {
		goto a
	}
q:
	db = i(*B(p.Add(a, v(u(d))+6)))
	P = 24
	Q = d + db*P
	a9 = *I(p.Add(a, u(d)))
	ba = i(*B(p.Add(a, v(u(d))+4)))
	aa = a9 + ba*P
	ea = *J(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 8))) = ea
	bb = 16
	eb = *J(p.Add(a, base.MemoryEA(m, v(u(aa+bb)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(Q+bb)), 0, 8))) = eb
	ec = *J(p.Add(a, base.MemoryEA(m, v(u(aa+P)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(Q+P)), 0, 8))) = ec
	ab = c + 8
	ac = e + -1
	if ac == 0 {
		bh = a9
		bi = ba
		goto r
	}
	C = Q + 32
	bc = ac * 24
	D = ab
s:
	ed = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = ed
	bd = 16
	ee = *J(p.Add(a, base.MemoryEA(m, v(u(D+bd)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(C+bd)), 0, 8))) = ee
	be = 8
	ef = *J(p.Add(a, base.MemoryEA(m, v(u(D+be)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(C+be)), 0, 8))) = ef
	bf = 24
	bg = bc + -24
	if bg != 0 {
		C = C + bf
		bc = bg
		D = D + bf
		goto s
	}
	dc = i(*B(p.Add(a, v(u(d))+4)))
	dd = *I(p.Add(a, u(d)))
	bh = dd
	bi = dc
r:
	ad = 24
	ae = bh + bi*ad
	af = ab + ac*ad
	eg = *J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 8))) = eg
	bj = 16
	eh = *J(p.Add(a, base.MemoryEA(m, v(u(af+bj)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ae+ad)), 0, 8))) = eh
	ei = *J(p.Add(a, base.MemoryEA(m, v(u(af+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ae+bj)), 0, 8))) = ei
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 6, 1))))
	if bk == e {
		goto t
	}
	bl = 24
	bm = e * bl
	bn = bk * bl
	t = ab
u:
	ag = t + bm
	ej = *J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = ej
	bo = 16
	ek = *J(p.Add(a, base.MemoryEA(m, v(u(ag+bo)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t+bo)), 0, 8))) = ek
	bp = 8
	el = *J(p.Add(a, base.MemoryEA(m, v(u(ag+bp)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t+bp)), 0, 8))) = el
	bq = bn + -24
	if bm != bq {
		bn = bq
		t = t + 24
		goto u
	}
t:
	de = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 7, 1))))
	if de != 0 {
		goto f
	}
	if e == 0 {
		goto v
	}
	br = 248
	ah = c + br
	bs = 0
w:
	df = i(*B(p.Add(a, v(u(d))+6)))
	ai = bs + 1
	bt = df + ai
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+br+bt&255<<2)), 0, 4))) = aj
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 1))) = b(bt)
	if e != ai {
		ah = ah + 4
		bs = ai
		goto w
	}
v:
	dg = i(*B(p.Add(a, v(u(c))+6)))
	if u(dg) < u(e) {
		goto f
	}
	bu = c + 248
	bv = 0
	R = bv
	bw = bv
x:
	bx = 2
	by = 255
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(bu+(R+e)&by<<(uint(bx)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bu+bw<<(uint(bx)%32))), 0, 4))) = ak
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4))) = c
	*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 1))) = b(R)
	dh = i(*B(p.Add(a, v(u(c))+6)))
	bz = R + 1
	bA = bz & by
	if bA <= dh-e {
		R = bz
		bw = bA
		goto x
	}
f:
	di = i(*B(p.Add(a, v(u(d))+6)))
	dj = di + e
	*B(p.Add(a, v(u(d))+6)) = b(dj)
	dk = i(*B(p.Add(a, v(u(c))+6)))
	dl = dk - e
	*B(p.Add(a, v(u(c))+6)) = b(dl)
	dm = i(*B(p.Add(a, v(u(l1))+4)))
	al = dm - e
	*I(p.Add(a, v(u(l1))+4)) = al
	if -1 < al {
		goto b
	}
	dn = i(*B(p.Add(a, v(u(d))+6)))
	a2 = al + dn + 1
	a3 = d
g:
	*I(p.Add(a, u(l1))) = a3
	*I(p.Add(a, v(u(l1))+4)) = a2
b:
	m.G0 = z + 16
	return
c:
	b7 = l0 + 4
	dG = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 1))))
	b8 = dG + 1
	dH = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 7, 1))))
	if dH == 0 {
		goto y
	}
	f = Fn66269(m, b7, 248)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto d
	}
	b9 = 10
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 7, 1))) = b(b9)
	dJ = 0
	*H(p.Add(a, v(u(f))+5)) = h(dJ)
	*B(p.Add(a, v(u(f))+4)) = b(b8)
	*I(p.Add(a, u(f))) = U
	g = *I(p.Add(a, u(l1)))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if ca != b9 {
		goto z
	}
	V = 0
h:
	*B(p.Add(a, v(u(f))+6)) = b(V)
	dM = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 6, 1))))
	aH = dM - V
	*B(p.Add(a, v(u(g))+6)) = b(aH)
	cb = g + 8
	cc = i(*B(p.Add(a, v(u(f))+6)))
	if cc == 0 {
		cj = aH
		goto A
	}
	cd = 24
	F = cb + aH&255*cd
	G = f + 8
	ce = cc * cd
B:
	ey = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = ey
	cf = 16
	ez = *J(p.Add(a, base.MemoryEA(m, v(u(F+cf)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(G+cf)), 0, 8))) = ez
	cg = 8
	eA = *J(p.Add(a, base.MemoryEA(m, v(u(F+cg)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(G+cg)), 0, 8))) = eA
	ch = 24
	ci = ce + -24
	if ci != 0 {
		F = F + ch
		G = G + ch
		ce = ci
		goto B
	}
	dN = i(*B(p.Add(a, v(u(g))+6)))
	cj = dN
A:
	ck = cj + -1
	*B(p.Add(a, v(u(g))+6)) = b(ck)
	aI = cb + ck&255*24
	q = *I(p.Add(a, u(g)))
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 6, 1))))
	K = i(*B(p.Add(a, v(u(g))+4)))
	if u(aJ) <= u(K) {
		cn = aJ
		goto C
	}
	cl = 24
	aK = (aJ - K) & 255 * cl
D:
	x = q + K*cl + aK
	eB = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x+24)), 0, 8))) = eB
	eC = *J(p.Add(a, base.MemoryEA(m, v(u(x+-16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x+8)), 0, 8))) = eC
	eD = *J(p.Add(a, base.MemoryEA(m, v(u(x+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x+16)), 0, 8))) = eD
	cm = aK + -24
	if cm != 0 {
		aK = cm
		goto D
	}
	dO = i(*B(p.Add(a, v(u(q))+6)))
	cn = dO
C:
	co = 24
	aL = q + K*co
	eE = *J(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aL)), 8, 8))) = eE
	eF = *J(p.Add(a, base.MemoryEA(m, v(u(aI+8)), 0, 8)))
	cp = 16
	eG = *J(p.Add(a, base.MemoryEA(m, v(u(aI+cp)), 0, 8)))
	aM = cn + 1
	*B(p.Add(a, v(u(q))+6)) = b(aM)
	*J(p.Add(a, base.MemoryEA(m, v(u(aL+co)), 0, 8))) = eG
	*J(p.Add(a, base.MemoryEA(m, v(u(aL+cp)), 0, 8))) = eF
	dP = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 7, 1))))
	if dP != 0 {
		goto i
	}
	cq = K + 1
	cr = aM & 255
	if u(cr) <= u(cq) {
		goto i
	}
	cs = q + 248
	aN = aM
	ct = cr
E:
	cu = 2
	cv = aN + -1
	aO = cv & 255
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(cs+aO<<(uint(cu)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(cs+ct<<(uint(cu)%32))), 0, 4))) = cw
	*B(p.Add(a, base.MemoryEA(m, v(u(cw)), 4, 1))) = b(aN)
	if u(cq) < u(aO) {
		aN = cv
		ct = aO
		goto E
	}
i:
	dQ = *I(p.Add(a, u(g)))
	dR = i(*B(p.Add(a, v(u(g))+4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(dQ+(dR+1)&255<<2+248)), 0, 4))) = f
	dS = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 7, 1))))
	if dS != 0 {
		goto F
	}
	cx = 248
	dT = i(*B(p.Add(a, v(u(g))+6)))
	W = 0
	cy = dT
G:
	aP = 255
	cz = 2
	cA = 1
	cB = cy + cA
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(g+cx+cB&aP<<(uint(cz)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+cx+W&aP<<(uint(cz)%32))), 0, 4))) = aQ
	*I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4))) = f
	*B(p.Add(a, base.MemoryEA(m, v(u(aQ)), 4, 1))) = b(W)
	cC = W + cA
	dU = i(*B(p.Add(a, v(u(f))+6)))
	if u(cC&aP) <= u(dU) {
		W = cC
		cy = cB
		goto G
	}
F:
	dV = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	dW = *I(p.Add(a, u(l1)))
	if dV != dW {
		a1 = f
		goto j
	}
	*I(p.Add(a, v(u(l0))+8)) = f
	a1 = f
j:
	c7 = *I(p.Add(a, v(u(l1))+4))
	d9 = *I(p.Add(a, u(l1)))
	c8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d9)), 6, 1))))
	if c7 <= c8 {
		goto b
	}
	a2 = c7 + (c8 ^ -1)
	a3 = a1
	goto g
n:
	w = Fn66269(m, l0+4, 292)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto d
	}
	b6 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4))) = b6
	*I(p.Add(a, u(w))) = s
	aG = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w+248)), 0, 4))) = aG
	*I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4))) = w
	*B(p.Add(a, base.MemoryEA(m, v(u(aG)), 4, 1))) = b(b6)
	*I(p.Add(a, u(l0))) = w
	dF = *I(p.Add(a, u(l1)))
	T = dF
	U = w
	goto c
a:
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 6, 1))))
	if u(bB) <= u(A) {
		goto e
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(s+(A+1)&255<<2+248)), 0, 4)))
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 6, 1))))
	if 9 < u(am) {
		goto e
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	bD = 255
	do = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 6, 1))))
	bE = i(u((10-am)&bD) >> (uint(base.B2i32(0 < bC)) % 32))
	bF = 1
	if u(bF) < u(bE) {
		goto H
	}
	n = bF
I:
	if bC&bD <= do-n {
		goto J
	}
	if 9 < u((n+am)&255) {
		goto e
	}
J:
	bG = l + 8
	bH = i(*B(p.Add(a, v(u(l))+6)))
	if bH == 0 {
		goto K
	}
	bI = l + -16
	bJ = 24
	S = bH * bJ
L:
	an = bI + n*bJ + S
	ao = bI + S
	em = *J(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8))) = em
	bK = 16
	en = *J(p.Add(a, base.MemoryEA(m, v(u(ao+bK)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(an+bK)), 0, 8))) = en
	bL = 8
	eo = *J(p.Add(a, base.MemoryEA(m, v(u(ao+bL)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(an+bL)), 0, 8))) = eo
	bM = S + -24
	if bM != 0 {
		S = bM
		goto L
	}
K:
	bN = n + -1
	ap = 24
	aq = bG + bN*ap
	dp = *I(p.Add(a, u(c)))
	dq = i(*B(p.Add(a, v(u(c))+4)))
	ar = dp + dq*ap
	ep = *J(p.Add(a, base.MemoryEA(m, v(u(ar)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8))) = ep
	bO = 16
	eq = *J(p.Add(a, base.MemoryEA(m, v(u(ar+ap)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aq+bO)), 0, 8))) = eq
	bP = 8
	er = *J(p.Add(a, base.MemoryEA(m, v(u(ar+bO)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aq+bP)), 0, 8))) = er
	bQ = i(*B(p.Add(a, v(u(c))+6)))
	if bN == 0 {
		bV = bQ
		goto M
	}
	E = bG
	as = n * -24
N:
	at = bQ*24 + c + 32 + as
	es = *J(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = es
	bR = 16
	et = *J(p.Add(a, base.MemoryEA(m, v(u(at+bR)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(E+bR)), 0, 8))) = et
	bS = 8
	eu = *J(p.Add(a, base.MemoryEA(m, v(u(at+bS)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(E+bS)), 0, 8))) = eu
	bT = 24
	bU = as + bT
	if bU != -24 {
		E = E + bT
		as = bU
		goto N
	}
	dr = i(*B(p.Add(a, v(u(c))+6)))
	bV = dr
M:
	ds = *I(p.Add(a, u(c)))
	dt = i(*B(p.Add(a, v(u(c))+4)))
	au = 24
	av = ds + dt*au
	aw = c + bP + (bV-n)*au
	ev = *J(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(av)), 8, 8))) = ev
	bW = 16
	ew = *J(p.Add(a, base.MemoryEA(m, v(u(aw+bW)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(av+au)), 0, 8))) = ew
	ex = *J(p.Add(a, base.MemoryEA(m, v(u(aw+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(av+bW)), 0, 8))) = ex
	du = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 7, 1))))
	if du != 0 {
		goto k
	}
	dv = i(*B(p.Add(a, v(u(l))+6)))
	ax = dv + 1
	ay = ax & 255
	if ay != ax {
		goto O
	}
	az = ay
	aA = ay<<2 + l + 244
	bX = ax
P:
	bY = n + -1 + az
	bZ = 255
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l+248+bY&bZ<<2)), 0, 4))) = aB
	*I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4))) = l
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 4, 1))) = b(bY)
	b0 = -1
	b1 = bX + b0
	if b1&bZ != 0 {
		az = az + b0
		aA = aA + -4
		bX = b1
		goto P
	}
O:
	if n == 0 {
		goto k
	}
	b2 = 248
	aC = l + b2
	aD = 0
Q:
	aE = aD + 1
	dw = i(*B(p.Add(a, v(u(c))+6)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(c+b2+(aE-n+dw)&255<<2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4))) = aF
	*I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4))) = l
	*B(p.Add(a, base.MemoryEA(m, v(u(aF)), 4, 1))) = b(aD)
	if n != aE {
		aC = aC + 4
		aD = aE
		goto Q
	}
k:
	dx = i(*B(p.Add(a, v(u(c))+6)))
	dy = dx - n
	*B(p.Add(a, v(u(c))+6)) = b(dy)
	dz = i(*B(p.Add(a, v(u(l))+6)))
	dA = dz + n
	*B(p.Add(a, v(u(l))+6)) = b(dA)
	b3 = *I(p.Add(a, v(u(l1))+4))
	dB = *I(p.Add(a, u(l1)))
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(dB)), 6, 1))))
	if b3 <= b4 {
		goto b
	}
	a2 = b3 + (b4 ^ -1)
	a3 = l
	goto g
o:
	e = a7
	goto p
e:
	if bB == 10 {
		goto R
	}
	T = c
	U = s
	goto c
H:
	n = bE
	goto I
R:
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4))) = A
	*I(p.Add(a, v(u(z))+8)) = s
	Fn66272(m, l0, z+8)
	a = m.M
	dC = m.ExcPending
	if dC == 0 {
		b5 = *I(p.Add(a, u(l1)))
		dD = *I(p.Add(a, base.MemoryEA(m, v(u(b5)), 0, 4)))
		T = b5
		U = dD
		goto c
	}
d:
	return
y:
	o = Fn66269(m, b7, 292)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto d
	}
	cD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 7, 1))) = b(cD)
	*H(p.Add(a, v(u(o))+5)) = h(cD)
	*B(p.Add(a, v(u(o))+4)) = b(b8)
	*I(p.Add(a, u(o))) = U
	k = *I(p.Add(a, u(l1)))
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if cE != 10 {
		goto S
	}
	X = 0
l:
	*B(p.Add(a, v(u(o))+6)) = b(X)
	d0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 6, 1))))
	aR = d0 - X
	*B(p.Add(a, v(u(k))+6)) = b(aR)
	cF = k + 8
	cG = i(*B(p.Add(a, v(u(o))+6)))
	if cG == 0 {
		cN = aR
		goto T
	}
	cH = 24
	L = cF + aR&255*cH
	N = o + 8
	cI = cG * cH
U:
	eH = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = eH
	cJ = 16
	eI = *J(p.Add(a, base.MemoryEA(m, v(u(L+cJ)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(N+cJ)), 0, 8))) = eI
	cK = 8
	eJ = *J(p.Add(a, base.MemoryEA(m, v(u(L+cK)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(N+cK)), 0, 8))) = eJ
	cL = 24
	cM = cI + -24
	if cM != 0 {
		L = L + cL
		N = N + cL
		cI = cM
		goto U
	}
	d1 = i(*B(p.Add(a, v(u(k))+6)))
	cN = d1
T:
	cO = cN + -1
	*B(p.Add(a, v(u(k))+6)) = b(cO)
	aS = cF + cO&255*24
	r = *I(p.Add(a, u(k)))
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 6, 1))))
	O = i(*B(p.Add(a, v(u(k))+4)))
	if u(aT) <= u(O) {
		cR = aT
		goto V
	}
	cP = 24
	aU = (aT - O) & 255 * cP
W:
	y = r + O*cP + aU
	eK = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(y+24)), 0, 8))) = eK
	eL = *J(p.Add(a, base.MemoryEA(m, v(u(y+-16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(y+8)), 0, 8))) = eL
	eM = *J(p.Add(a, base.MemoryEA(m, v(u(y+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(y+16)), 0, 8))) = eM
	cQ = aU + -24
	if cQ != 0 {
		aU = cQ
		goto W
	}
	d2 = i(*B(p.Add(a, v(u(r))+6)))
	cR = d2
V:
	cS = 24
	aV = r + O*cS
	eN = *J(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aV)), 8, 8))) = eN
	eO = *J(p.Add(a, base.MemoryEA(m, v(u(aS+8)), 0, 8)))
	cT = 16
	eP = *J(p.Add(a, base.MemoryEA(m, v(u(aS+cT)), 0, 8)))
	aW = cR + 1
	*B(p.Add(a, v(u(r))+6)) = b(aW)
	*J(p.Add(a, base.MemoryEA(m, v(u(aV+cS)), 0, 8))) = eP
	*J(p.Add(a, base.MemoryEA(m, v(u(aV+cT)), 0, 8))) = eO
	d3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 7, 1))))
	if d3 != 0 {
		goto m
	}
	cU = O + 1
	cV = aW & 255
	if u(cV) <= u(cU) {
		goto m
	}
	cW = r + 248
	aX = aW
	cX = cV
X:
	cY = 2
	cZ = aX + -1
	aY = cZ & 255
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(cW+aY<<(uint(cY)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(cW+cX<<(uint(cY)%32))), 0, 4))) = c0
	*B(p.Add(a, base.MemoryEA(m, v(u(c0)), 4, 1))) = b(aX)
	if u(cU) < u(aY) {
		aX = cZ
		cX = aY
		goto X
	}
m:
	d4 = *I(p.Add(a, u(k)))
	d5 = i(*B(p.Add(a, v(u(k))+4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d4+(d5+1)&255<<2+248)), 0, 4))) = o
	d6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 7, 1))))
	if d6 != 0 {
		goto Y
	}
	c1 = 248
	d7 = i(*B(p.Add(a, v(u(k))+6)))
	Y = 0
	c2 = d7
Z:
	aZ = 255
	c3 = 2
	c4 = 1
	c5 = c2 + c4
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(k+c1+c5&aZ<<(uint(c3)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+c1+Y&aZ<<(uint(c3)%32))), 0, 4))) = a0
	*I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4))) = o
	*B(p.Add(a, base.MemoryEA(m, v(u(a0)), 4, 1))) = b(Y)
	c6 = Y + c4
	d8 = i(*B(p.Add(a, v(u(o))+6)))
	if u(c6&aZ) <= u(d8) {
		Y = c6
		c2 = c5
		goto Z
	}
Y:
	a1 = o
	goto j
z:
	if ca == 0 {
		dK = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 6, 1))))
		V = dK + -1
		goto h
	}
	dL = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 6, 1))))
	V = i(u(dL) >> 1)
	goto h
S:
	if cE == 0 {
		dY = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 6, 1))))
		X = dY + -1
		goto l
	}
	dZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 6, 1))))
	X = i(u(dZ) >> 1)
	goto l
}
func Fn66293(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, b, t, e, U, w, V, W, x, y, o, f, X, Y, Z, z i
	var aa, g, ab, A, h, B, ac, k, ad, C, D, l, q, ae, E, af i
	var ag, ah, ai, F, aj, G, H, ak, al, am, an, ao, ap, K, L, aq i
	var N, ar, O, as, at, au, av, P, r, n, d, Q, aw, ax, ay, az i
	var aA, R, aB, S, s, c i
	var aC, aD, aE, aF j
	_, _ = V, ao
	T = m.G0
	b = T - 64
	m.G0 = b
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = t - l1
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if U != 0 {
		goto e
	}
	w = e + 16
	if w < l2 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = l2
	*I(p.Add(a, v(u(b))+48)) = l1
	aC = *J(p.Add(a, v(u(b))+48))
	*J(p.Add(a, v(u(b))+24)) = aC
	V = Fn66373(m, l3, b+24)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	c = l1 + l2
b:
	m.G0 = b + 64
	return c
e:
	k = 0
	ad = *I(p.Add(a, v(u(l0))+16))
	C = ad + e
	if C < l2 {
		c = k
		goto b
	}
	D = 16
	l = e + D
	if D < e {
		goto g
	}
	q = l0 + 24
	if u(l1-q) < 33 {
		goto h
	}
g:
	Fn66372(m, l3)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(l0))+20))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 12, 4)))
	m.T0[ag].(func(*base.Module, i, i))(m, E, l)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	r = ai + l
i:
	*I(p.Add(a, v(u(l0))+64)) = r
	n = r
	d = l2
d:
	if n < d {
		c = k
		goto b
	}
	*I(p.Add(a, v(u(l0))+64)) = n - d
	Q = *I(p.Add(a, v(u(l0))+20))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 24, 4)))
	ay = m.T0[ax].(func(*base.Module, i, i, i) i)(m, Q, l3, d)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		c = k
		goto b
	}
	aA = *I(p.Add(a, v(u(l0))+20))
	R = Fn66294(m, l0, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	S = *I(p.Add(a, v(u(l0))+4))
	s = R - S + (C - l2)
	*I(p.Add(a, v(u(l0))+16)) = s
	*I(p.Add(a, u(l0))) = S + s>>31&s
	c = R
	goto b
f:
	x = l1
	y = l2
	o = w
j:
	f = 0
	X = *I(p.Add(a, v(u(l0))+8))
	if X == f {
		c = f
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = o
	aD = *J(p.Add(a, v(u(b))+56))
	*J(p.Add(a, v(u(b))+16)) = aD
	Fn66375(m, l3, b+16, 4)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *I(p.Add(a, v(u(l0))+16))
	if Z < 17 {
		c = f
		goto b
	}
	z = Fn66288(m, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if z == 0 {
		c = f
		goto b
	}
	g = y - o
	ab = *I(p.Add(a, v(u(l0))+4))
	A = 16
	h = z + A
	B = ab - h + A
	if B < g {
		x = h
		y = g
		o = B
		goto j
	}
	*I(p.Add(a, v(u(b))+60)) = g
	*I(p.Add(a, v(u(b))+56)) = h
	aE = *J(p.Add(a, v(u(b))+56))
	*J(p.Add(a, v(u(b))+8)) = aE
	Fn66375(m, l3, b+8, 4)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		c = h + g
		goto b
	}
a:
	return 0
h:
	if t != l1 {
		goto c
	}
	F = *I(p.Add(a, v(u(l0))+8))
	if F == 0 {
		goto c
	}
	if F == q {
		goto c
	}
	Fn66372(m, l3)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	G = *I(p.Add(a, v(u(l0))+20))
	H = *I(p.Add(a, v(u(l0))+12))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 12, 4)))
	m.T0[al].(func(*base.Module, i, i))(m, G, H)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	r = H + an
	goto i
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = l
	aF = *J(p.Add(a, v(u(b))+40))
	*J(p.Add(a, v(u(b))+32)) = aF
	ao = Fn66373(m, l3, b+32)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	K = l2 - l
	L = *I(p.Add(a, v(u(l0))+8))
	if L == q {
		aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
		n = aq
		d = K
		goto d
	}
	if L == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4))) = 1
		c = k
		goto b
	}
	N = *I(p.Add(a, v(u(l0))+20))
	ar = *I(p.Add(a, v(u(l0))+12))
	O = ar + -16
	as = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 12, 4)))
	m.T0[at].(func(*base.Module, i, i))(m, N, O)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	P = av + O
	*I(p.Add(a, v(u(l0))+64)) = P
	n = P
	d = K
	goto d
}
