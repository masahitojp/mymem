package p194

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p193"
	"sync/atomic"
	p "unsafe"
)

func Fn1049(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, b, t, w, x, g, y, h, k, z, l, f, c, A, e, C i
	var D, E, F, G, H, K, L, N, O, P, Q, R, T, U, V, d i
	var W, n, X, Y, o, Z, aa, q, ab, ac, r, ad j
	s = m.G0
	b = s - 176
	m.G0 = b
	t = Fn1040(m, b+128, l1)
	a = m.M
	if t != 0 {
		goto d
	}
	w = Fn1274(m, l0, 371352, 14)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto e
	}
	g = 0
f:
	d = g
b:
	m.G0 = b + 176
	return d
d:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if y != 24 {
		goto c
	}
	h = *I(p.Add(a, u(l1)))
	if h < 16 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 14, 1))))
	if z != 46 {
		goto c
	}
	l = h + -15
	f = k + 15
	c = 0
g:
	if l == c {
		e = l
		goto h
	}
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(f+c)), 0, 1))))
	if u(A+-48) < 10 {
		goto i
	}
	e = c
h:
	if e == 0 {
		goto c
	}
	if l2&15 != 1 {
		goto j
	}
	W = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 8)))
	n = 32
	*J(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 8))) = base.I64_rotl(W, n)
	*I(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b+92)), 0, 4))) = f
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 148, 4)))
	*I(p.Add(a, v(u(b))+64)) = C + 1900
	D = *I(p.Add(a, v(u(b))+144))
	*I(p.Add(a, v(u(b))+68)) = D + 1
	X = *J(p.Add(a, v(u(b))+136))
	*J(p.Add(a, v(u(b))+72)) = base.I64_rotl(X, n)
	E = Fn1302(m, l0, 747486, b+64)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		d = base.B2i32(0 < E)
		goto b
	}
a:
	return 0
e:
	g = -1
	goto f
c:
	if l2&15 != 1 {
		goto k
	}
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 8)))
	q = 32
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = base.I64_rotl(aa, q)
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 148, 4)))
	*I(p.Add(a, u(b))) = N + 1900
	O = *I(p.Add(a, v(u(b))+144))
	*I(p.Add(a, v(u(b))+4)) = O + 1
	ab = *J(p.Add(a, v(u(b))+136))
	*J(p.Add(a, v(u(b))+8)) = base.I64_rotl(ab, q)
	P = Fn1302(m, l0, 747573, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	d = base.B2i32(0 < P)
	goto b
i:
	c = c + 1
	goto g
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+116)), 0, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b+120)), 0, 4))) = f
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 148, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+124)), 0, 4))) = G + 1900
	Y = *J(p.Add(a, v(u(b))+136))
	o = 32
	*J(p.Add(a, v(u(b))+100)) = base.I64_rotl(Y, o)
	Z = *J(p.Add(a, v(u(b))+128))
	*J(p.Add(a, v(u(b))+108)) = base.I64_rotl(Z, o)
	H = *I(p.Add(a, v(u(b))+144))
	*I(p.Add(a, v(u(b))+96)) = H<<2 + 9375600
	K = Fn1302(m, l0, 779878, b+96)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = base.B2i32(0 < K)
	goto b
k:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 148, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+52)), 0, 4))) = R + 1900
	ac = *J(p.Add(a, v(u(b))+136))
	r = 32
	*J(p.Add(a, v(u(b))+36)) = base.I64_rotl(ac, r)
	ad = *J(p.Add(a, v(u(b))+128))
	*J(p.Add(a, v(u(b))+44)) = base.I64_rotl(ad, r)
	T = *I(p.Add(a, v(u(b))+144))
	*I(p.Add(a, v(u(b))+32)) = T<<2 + 9375600
	U = Fn1302(m, l0, 779912, b+32)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	d = base.B2i32(0 < U)
	goto b
}
func Fn1254(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var w, X, c, j, x, o, y, z, Y, f, A, C, D, E, q, k i
	var r, n, F, Z, G, d, g, J, aa, K, ab, ac, L, N, ad, ae i
	var O, af, P, e, l, Q, R, S, ag, T, U, V, ah, W, s, ai i
	var t i
	_, _ = ab, ad
	w = 0
	X = m.G0
	c = X - 336
	m.G0 = c
	if w < l4 {
		goto d
	}
	j = w
e:
	x = 64
	if j < x {
		goto f
	}
	o = x
g:
	y = 6
	if j < y {
		goto h
	}
	z = y
i:
	Y = base.I32_div_s(base.I32_extend8_s(o-z+3), i(-4))
	f = (Y + 16) & 255
	A = base.I32_div_s(l3, f)
	C = A + base.B2i32(A*f < l3)
	D = 0
	if D < C {
		goto j
	}
	E = D
k:
	q = 0
	k = q
	r = q
	n = q
l:
	if n == E {
		t = r
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 9359917
	*I(p.Add(a, v(u(c))+16)) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = n * f
	F = Fn1308(m, c+32, 289, 1553565, c+16)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if 0 <= F {
		goto m
	}
	t = -1
b:
	m.G0 = c + 336
	return t
d:
	j = l4
	goto e
f:
	o = j
	goto g
h:
	z = j
	goto i
j:
	E = C
	goto k
n:
	k = k + f
	r = s + r
	n = n + 1
	goto l
m:
	G = l2 + k
	d = F
	g = 0
o:
	J = d + -290
	if f == g {
		goto p
	}
	if 4294967291 < u(J) {
		L = d
		goto q
	}
	if k+g < l3 {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32+d)), 0, 4))) = 2105376
s:
	L = d + 3
q:
	d = L
	g = g + 1
	goto o
a:
	return 0
p:
	if 4294967292 < u(J) {
		P = d
		goto t
	}
	N = c + 32 + d
	ad = 0
	ae = i(*H(p.Add(a, base.MemoryEA(m, 0, 1555544, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 2))) = h(ae)
	O = 2
	af = i(*B(p.Add(a, base.MemoryEA(m, 0, 1555546, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(N+O)), 0, 1))) = b(af)
	P = d + O
t:
	e = P
	l = 0
u:
	Q = e & -2
	if u(f) <= u(l) {
		goto c
	}
	if l3 <= k+l {
		goto c
	}
	if Q == 288 {
		V = e
		goto v
	}
	R = c + 32
	S = e + 1
	ag = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(R+S)), 0, 1))) = b(ag)
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(G+l)), 0, 1))))
	if u((T+-32)&255) < 95 {
		goto w
	}
	U = 46
x:
	*B(p.Add(a, base.MemoryEA(m, v(u(R+e)), 0, 1))) = b(U)
	V = S
v:
	e = V
	l = l + 1
	goto u
r:
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(G+g)), 0, 1))))
	if g == 7 {
		goto y
	}
	K = 32
z:
	*I(p.Add(a, v(u(c))+4)) = K
	*I(p.Add(a, u(c))) = aa
	ab = Fn1308(m, c+32+d, 4, 532472, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto s
y:
	K = 45
	goto z
c:
	if Q == 288 {
		W = e
		goto A
	}
	ah = 10
	*H(p.Add(a, base.MemoryEA(m, v(u(c+32+e)), 0, 2))) = h(ah)
	W = e + 1
A:
	s = m.T0[l0].(func(*base.Module, i, i, i) i)(m, c+32, W, l1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if 0 <= s {
		goto n
	}
	t = s
	goto b
w:
	U = T
	goto x
}
func Fn1925(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aU, b, ae, aV, aW, s, aX, t, aY, l, z, n, aZ, af, ag, ah i
	var w, e, A, C, ai, a0, D, a1, a2, a3, aj, ak, a4, a5, a6, E i
	var d, o, F, q, a7, al, am, an, x, f, G, H, ao, a8, K, a9 i
	var ba, bb, ap, aq, bc, bd, be, L, ar, as, at, au, g, N, y, bf i
	var O, av, aw, bg, bh, bi, bj, bk, bl, ax, bm, bn, bo, bp, bq, br i
	var bs, P, Q, ay, r, h, bt, bu, az, bv, bw, aA, bx, by, R, aB i
	var aC, S, T, U, aD, aE, aF, aG, aH, V, W, X, Y, aI, aJ, aK i
	var aL, aM, Z, bz, bA, aN, c, bB, aO, bC, aP, bD, aa, aQ, aR, aS i
	var ab, ac, bE, bF, aT i
	var ad j
	_, _ = a0, a8
	aU = m.G0
	b = aU - 32
	m.G0 = b
	ad = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = ad
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = ad
	*J(p.Add(a, u(b))) = ad
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	aV = *I(p.Add(a, u(l0)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	aX = *I(p.Add(a, v(u(l0))+32))
	t = *I(p.Add(a, v(u(l0))+12))
	Fn1421(m, l1)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	l = *I(p.Add(a, v(u(l0))+8))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	n = z + -1
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 1))))
	if aZ&4 == 0 {
		goto m
	}
	af = *I(p.Add(a, v(u(l))+8))
	ag = 0
	if ag < af {
		goto n
	}
	ah = ag
o:
	w = 0
	e = w
	A = w
	C = w
	ai = w
p:
	if ah == e {
		goto q
	}
	a0 = base.B2i32(n == e)
	if n == e {
		goto r
	}
	D = ai
s:
	a1 = *I(p.Add(a, u(l)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1+A)), 0, 4)))
	a3 = Fn1357(m, a2)
	a = m.M
	if n == e {
		goto t
	}
	aj = 0
u:
	e = e + 1
	A = A + 4
	C = (D^-1)&32 + C + aj
	ai = D
	goto p
b:
	return 0
d:
	d = -1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	q = F + d
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 1))))
	if a7&4 == 0 {
		goto v
	}
	al = *I(p.Add(a, v(u(o))+8))
	am = 0
	if am < al {
		goto w
	}
	an = am
x:
	x = 0
	f = x
	G = x
	H = x
	ao = x
y:
	if an == f {
		goto z
	}
	a8 = base.B2i32(q == f)
	if q == f {
		goto A
	}
	K = ao
B:
	a9 = *I(p.Add(a, u(o)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9+G)), 0, 4)))
	bb = Fn1357(m, ba)
	a = m.M
	if q == f {
		goto C
	}
	ap = 0
D:
	f = f + 1
	G = G + 4
	H = (K^-1)&32 + H + ap
	ao = K
	goto y
m:
	if z != 0 {
		goto E
	}
	E = 0
	goto d
n:
	ah = af
	goto o
q:
	if z != 0 {
		goto F
	}
	ak = 0
G:
	E = ak
	goto d
r:
	D = -1
	goto s
t:
	aj = a3
	goto u
F:
	ak = C
	goto G
E:
	a4 = *I(p.Add(a, u(l)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4+n<<2)), 0, 4)))
	a6 = Fn1357(m, a5)
	a = m.M
	E = a6 + n<<5
	goto d
a:
	Fn3734(m, y, 529121, 3175)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto b
	}
	if l1 == 0 {
		goto f
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	if aO == 0 {
		goto H
	}
	*I(p.Add(a, v(u(l1))+36)) = aO + -1
I:
	m.G0 = b + 32
	return c
e:
	ar = 7
	as = 8
	at = base.I32_div_s(L+ar, as)
	au = base.I32_div_s(E+ar, as)
	if au < at {
		goto J
	}
	g = au
K:
	N = g * 6
	y = Fn3730(m, N, 529121, 3114)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	if y == 0 {
		c = d
		goto a
	}
	O = 0
L:
	av = O + 4
	if av == 28 {
		goto M
	}
	aw = Fn1423(m, l1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b+O)), 0, 4))) = aw
	if aw != 0 {
		O = av
		goto L
	}
	c = d
	goto a
v:
	if F != 0 {
		goto N
	}
	L = 0
	goto e
w:
	an = al
	goto x
z:
	if F != 0 {
		goto O
	}
	aq = 0
P:
	L = aq
	goto e
A:
	K = -1
	goto B
C:
	ap = bb
	goto D
O:
	aq = H
	goto P
N:
	bc = *I(p.Add(a, u(o)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc+q<<2)), 0, 4)))
	be = Fn1357(m, bd)
	a = m.M
	L = be + q<<5
	goto e
J:
	g = at
	goto K
M:
	bh = *I(p.Add(a, u(b)))
	bi = *I(p.Add(a, v(u(b))+4))
	bj = *I(p.Add(a, v(u(b))+8))
	bk = Fn2057(m, l0, bh, bi, bj, l1)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	if bk == 0 {
		c = d
		goto a
	}
	ax = *I(p.Add(a, v(u(l0))+4))
	if ax == 0 {
		c = d
		goto a
	}
	bm = *I(p.Add(a, v(u(b))+12))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	bo = Fn2068(m, l0, ax, bm, bn, l1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	if bo == 0 {
		c = d
		goto a
	}
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	br = Fn2041(m, l0, bq, l1)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	if br == 0 {
		c = d
		goto a
	}
	P = 0
	Q = y
Q:
	ay = P + 4
	if ay != 28 {
		goto R
	}
	r = -1296
S:
	if r != 0 {
		goto T
	}
	c = 0
	goto a
U:
	c = d
	goto a
R:
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(b+P)), 0, 4)))
	if 0 <= g {
		goto V
	}
	aN = -1
W:
	if 1 <= aN {
		P = ay
		Q = Q + g
		goto Q
	}
	goto U
T:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(k[0]))), 0, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if bt != aW {
		goto c
	}
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	if g != bu {
		goto c
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(k[1]))), 0, 4)))
	if base.B2i32(ae < 1)|base.B2i32(ae == az) == 0 {
		goto c
	}
	bv = *I(p.Add(a, v(u(h))+4))
	if t == 0 {
		goto g
	}
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if bw == 0 {
		goto g
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	bx = Fn1402(m, t, aA)
	a = m.M
	if bx != 0 {
		goto X
	}
	R = 0
h:
	if R == 0 {
		goto c
	}
g:
	aB = h + 16
	aC = *I(p.Add(a, v(u(h))+4))
	if aC == 0 {
		goto i
	}
	if s == 0 {
		goto i
	}
	if aC != s {
		goto c
	}
	S = 0
	if s == S {
		V = S
		goto j
	}
	T = aB
	U = aX
	aD = s
Y:
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	if aE != aF {
		goto Z
	}
	aG = 1
	aH = aD + -1
	if aH != 0 {
		T = T + aG
		U = U + aG
		aD = aH
		goto Y
	}
	V = S
j:
	if V != 0 {
		goto c
	}
i:
	W = 0
	if N == W {
		Z = W
		goto k
	}
	X = y
	Y = aB + bv
	aI = N
aa:
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
	if aJ != aK {
		goto ab
	}
	aL = 1
	aM = aI + -1
	if aM != 0 {
		X = X + aL
		Y = Y + aL
		aI = aM
		goto aa
	}
	Z = W
k:
	if Z == 0 {
		c = az
		goto a
	}
c:
	r = r + 16
	goto S
X:
	if aA == 0 {
		R = 1
		goto h
	}
	by = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	R = base.B2i32(by == 0)
	goto h
Z:
	V = aE - aF
	goto j
ab:
	Z = aJ - aK
	goto k
V:
	bA = Fn1378(m, bz, Q, g, 0, 1)
	a = m.M
	aN = bA
	goto W
f:
	goto I
H:
	bC = *I(p.Add(a, v(u(l1))+24))
	aP = bC + -1
	*I(p.Add(a, v(u(l1))+24)) = aP
	bD = *I(p.Add(a, v(u(l1))+20))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(bD+aP<<2)), 0, 4)))
	aQ = *I(p.Add(a, v(u(l1))+32))
	if u(aQ) <= u(aa) {
		goto l
	}
	aR = *I(p.Add(a, v(u(l1))+12))
	aS = aa - aQ
	*I(p.Add(a, v(u(l1))+12)) = aR + aS
	ab = aS
	ac = (aR + -1) & 15
ac:
	if ab == 0 {
		goto l
	}
	if ac != 0 {
		goto ad
	}
	bE = *I(p.Add(a, v(u(l1))+4))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 320, 4)))
	*I(p.Add(a, v(u(l1))+4)) = bF
	aT = 15
ae:
	ab = ab + 1
	ac = aT
	goto ac
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = 0
	*I(p.Add(a, v(u(l1))+32)) = aa
	goto f
ad:
	aT = ac + -1
	goto ae
}
func Fn2167(m *base.Module, l0 int32, l1 int32) {
	c := m.M
	var aS, a, L, z, U, N, A, V, aT, W, X, aU, aV, aW, Y, O i
	var C, D, aX, q, Z, f, d, aa, g, h, j, ab, ac, P, aY, ad i
	var x, ae, af, r, ag, E, F, ah, ai, aj, ak, al, aZ, s, am, an i
	var ao, ap, aq, ar, as, at, au, av, aw, Q, ax, ay, az, aA, aB, R i
	var G, H, a0, t, aC, k, e, aD, l, n, o, aE, aF, T, a1, aG i
	var y, aH, aI, w, aJ, J, K, aK, aL, aM, aN, aO, a2, aP, aQ, aR i
	var a3, a4 i
	aS = m.G0
	a = aS - 464
	m.G0 = a
	L = l1
	z = 0
	for {
		if z != 64 {
			aP = a + 400 + z
			aQ = 1
			aR = i(*B(p.Add(c, base.MemoryEA(m, v(u(L)), 0, 1))))
			a3 = i(u(aR) >> 4)
			*B(p.Add(c, base.MemoryEA(m, v(u(aP+aQ)), 0, 1))) = b(a3)
			a4 = aR & 15
			*B(p.Add(c, base.MemoryEA(m, v(u(aP)), 0, 1))) = b(a4)
			L = L + aQ
			z = z + 2
			continue
		}
		break
		break
	}
	U = 0
	N = U
	A = U
	for {
		if A == 63 {
			break
		}
		V = a + 400 + A
		aT = i(*B(p.Add(c, base.MemoryEA(m, v(u(V)), 0, 1))))
		W = aT + N
		X = W + 8
		aU = W - X&240
		*B(p.Add(c, u(V))) = b(aU)
		N = base.I32_extend8_s(X) >> 4
		A = A + 1
		continue
		break
	}
	aV = i(*B(p.Add(c, base.MemoryEA(m, v(u(a)), 463, 1))))
	aW = aV + N
	*B(p.Add(c, v(u(a))+463)) = b(aW)
	base.MemoryFill(m, l0, i(0), i(40))
	base.MemoryFill(m, l0+44, i(0), i(36))
	Y = 1
	*I(p.Add(c, base.MemoryEA(m, v(u(l0)), 40, 4))) = Y
	base.MemoryFill(m, l0+84, i(0), i(36))
	*I(p.Add(c, base.MemoryEA(m, v(u(l0)), 80, 4))) = 1
	base.MemoryFill(m, l0+120, i(0), i(40))
	O = 0
	C = Y
	for {
		if 63 < u(C) {
			break
		}
		D = i(*S(p.Add(c, base.MemoryEA(m, v(u(a+400+C)), 0, 1))))
		aX = m.G0
		q = aX - 128
		m.G0 = q
		base.MemoryFill(m, a+4, i(0), i(36))
		*I(p.Add(c, u(a))) = 1
		base.MemoryFill(m, a+44, i(0), i(36))
		*I(p.Add(c, v(u(a))+40)) = 1
		Z = a + 80
		base.MemoryFill(m, Z, i(0), i(40))
		f = O * 960
		d = 31
		aa = 1
		g = D - D>>(uint(d)%32)&D<<(uint(aa)%32)
		h = 255
		j = -1
		Fn2194(m, a, f+9419648, i(u((g^aa)&h+j)>>(uint(d)%32)))
		c = m.M
		Fn2194(m, a, f+9419768, i(u((g^2)&h+j)>>(uint(d)%32)))
		c = m.M
		Fn2194(m, a, f+9419888, i(u((g^3)&h+j)>>(uint(d)%32)))
		c = m.M
		Fn2194(m, a, f+9420008, i(u((g^4)&h+j)>>(uint(d)%32)))
		c = m.M
		Fn2194(m, a, f+9420128, i(u((g^5)&h+j)>>(uint(d)%32)))
		c = m.M
		Fn2194(m, a, f+9420248, i(u((g^6)&h+j)>>(uint(d)%32)))
		c = m.M
		Fn2194(m, a, f+9420368, i(u((g^7)&h+j)>>(uint(d)%32)))
		c = m.M
		Fn2194(m, a, f+9420488, i(u((g^8)&h+j)>>(uint(d)%32)))
		c = m.M
		ab = 40
		base.MemoryCopy(m, q+8, a+ab, ab)
		base.MemoryCopy(m, q+48, a, i(40))
		Fn2185(m, q+88, Z)
		c = m.M
		ac = 128
		Fn2194(m, a, q+8, i(u(D&ac)>>7))
		c = m.M
		m.G0 = q + ac
		P = a + 240
		aY = m.G0
		ad = 48
		x = aY - ad
		m.G0 = x
		ae = 40
		af = l0 + ae
		Fn2183(m, P, af, l0)
		c = m.M
		r = a + 280
		Fn2182(m, r, af, l0)
		c = m.M
		ag = 80
		E = a + 320
		Fn2176(m, E, P, a)
		c = m.M
		Fn2176(m, r, r, a+ae)
		c = m.M
		F = a + 360
		Fn2176(m, F, a+ag, l0+120)
		c = m.M
		ah = l0 + ag
		Fn2183(m, x, ah, ah)
		c = m.M
		Fn2182(m, P, E, r)
		c = m.M
		Fn2183(m, r, E, r)
		c = m.M
		Fn2183(m, E, x, F)
		c = m.M
		Fn2182(m, F, x, F)
		c = m.M
		m.G0 = x + ad
		ai = a + 240
		aj = a + 360
		Fn2176(m, l0, ai, aj)
		c = m.M
		ak = a + 280
		al = a + 320
		Fn2176(m, l0+40, ak, al)
		c = m.M
		Fn2176(m, l0+80, al, aj)
		c = m.M
		Fn2176(m, l0+120, ai, ak)
		c = m.M
		O = O + 1
		C = C + 2
		continue
		break
	}
	aZ = m.G0
	s = aZ - 128
	m.G0 = s
	base.MemoryCopy(m, s+8, l0, i(40))
	am = 40
	base.MemoryCopy(m, s+48, l0+am, am)
	base.MemoryCopy(m, s+88, l0+80, i(40))
	Fn2174(m, a+240, s+8)
	c = m.M
	m.G0 = s + 128
	an = a + 360
	Fn2176(m, a+120, a+240, an)
	c = m.M
	ao = a + 320
	Fn2176(m, a+160, a+280, ao)
	c = m.M
	Fn2176(m, a+200, ao, an)
	c = m.M
	ap = a + 240
	aq = a + 120
	Fn2174(m, ap, aq)
	c = m.M
	ar = a + 360
	Fn2176(m, aq, ap, ar)
	c = m.M
	as = a + 320
	Fn2176(m, a+160, a+280, as)
	c = m.M
	Fn2176(m, a+200, as, ar)
	c = m.M
	at = a + 240
	au = a + 120
	Fn2174(m, at, au)
	c = m.M
	av = a + 360
	Fn2176(m, au, at, av)
	c = m.M
	aw = a + 320
	Fn2176(m, a+160, a+280, aw)
	c = m.M
	Fn2176(m, a+200, aw, av)
	c = m.M
	Q = a + 240
	ax = 120
	Fn2174(m, Q, a+ax)
	c = m.M
	ay = a + 360
	Fn2176(m, l0, Q, ay)
	c = m.M
	az = a + 280
	aA = a + 320
	Fn2176(m, l0+40, az, aA)
	c = m.M
	Fn2176(m, l0+80, aA, ay)
	c = m.M
	Fn2176(m, l0+ax, Q, az)
	c = m.M
	aB = 0
	R = aB
	G = aB
	for {
		if 63 < u(G) {
			break
		}
		H = i(*S(p.Add(c, base.MemoryEA(m, v(u(a+400+G)), 0, 1))))
		a0 = m.G0
		t = a0 - 128
		m.G0 = t
		base.MemoryFill(m, a+4, i(0), i(36))
		*I(p.Add(c, u(a))) = 1
		base.MemoryFill(m, a+44, i(0), i(36))
		*I(p.Add(c, v(u(a))+40)) = 1
		aC = a + 80
		base.MemoryFill(m, aC, i(0), i(40))
		k = R * 960
		e = 31
		aD = 1
		l = H - H>>(uint(e)%32)&H<<(uint(aD)%32)
		n = 255
		o = -1
		Fn2194(m, a, k+9419648, i(u((l^aD)&n+o)>>(uint(e)%32)))
		c = m.M
		Fn2194(m, a, k+9419768, i(u((l^2)&n+o)>>(uint(e)%32)))
		c = m.M
		Fn2194(m, a, k+9419888, i(u((l^3)&n+o)>>(uint(e)%32)))
		c = m.M
		Fn2194(m, a, k+9420008, i(u((l^4)&n+o)>>(uint(e)%32)))
		c = m.M
		Fn2194(m, a, k+9420128, i(u((l^5)&n+o)>>(uint(e)%32)))
		c = m.M
		Fn2194(m, a, k+9420248, i(u((l^6)&n+o)>>(uint(e)%32)))
		c = m.M
		Fn2194(m, a, k+9420368, i(u((l^7)&n+o)>>(uint(e)%32)))
		c = m.M
		Fn2194(m, a, k+9420488, i(u((l^8)&n+o)>>(uint(e)%32)))
		c = m.M
		aE = 40
		base.MemoryCopy(m, t+8, a+aE, aE)
		base.MemoryCopy(m, t+48, a, i(40))
		Fn2185(m, t+88, aC)
		c = m.M
		aF = 128
		Fn2194(m, a, t+8, i(u(H&aF)>>7))
		c = m.M
		m.G0 = t + aF
		T = a + 240
		a1 = m.G0
		aG = 48
		y = a1 - aG
		m.G0 = y
		aH = 40
		aI = l0 + aH
		Fn2183(m, T, aI, l0)
		c = m.M
		w = a + 280
		Fn2182(m, w, aI, l0)
		c = m.M
		aJ = 80
		J = a + 320
		Fn2176(m, J, T, a)
		c = m.M
		Fn2176(m, w, w, a+aH)
		c = m.M
		K = a + 360
		Fn2176(m, K, a+aJ, l0+120)
		c = m.M
		aK = l0 + aJ
		Fn2183(m, y, aK, aK)
		c = m.M
		Fn2182(m, T, J, w)
		c = m.M
		Fn2183(m, w, J, w)
		c = m.M
		Fn2183(m, J, y, K)
		c = m.M
		Fn2182(m, K, y, K)
		c = m.M
		m.G0 = y + aG
		aL = a + 240
		aM = a + 360
		Fn2176(m, l0, aL, aM)
		c = m.M
		aN = a + 280
		aO = a + 320
		Fn2176(m, l0+40, aN, aO)
		c = m.M
		Fn2176(m, l0+80, aO, aM)
		c = m.M
		Fn2176(m, l0+120, aL, aN)
		c = m.M
		R = R + 1
		G = G + 2
		continue
		break
	}
	Fn3737(m, a+400, 64)
	c = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		return
	}
	m.G0 = a + 464
	return
}
func Fn2177(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, t, c, z, d, A, C, D, E, F, G, H, J, e, K, U i
	var L, V, f, W, w, X, x, N, q, Y, g, O, Z, y, aa, ab i
	var h, ac, ad, P, ae, j, Q, af, R, ag, ah, k, ai, aj, ak, l i
	var al, am, S, an, n, ao, ap, aq, o, ar, T, as, at, r, au, av i
	var aw, ax i
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	t = 19
	c = 25
	z = *I(p.Add(a, u(l1)))
	d = 26
	A = *I(p.Add(a, v(u(l1))+4))
	C = *I(p.Add(a, v(u(l1))+8))
	D = *I(p.Add(a, v(u(l1))+12))
	E = *I(p.Add(a, v(u(l1))+16))
	F = *I(p.Add(a, v(u(l1))+20))
	G = *I(p.Add(a, v(u(l1))+24))
	H = *I(p.Add(a, v(u(l1))+28))
	J = *I(p.Add(a, v(u(l1))+32))
	e = (((((((((((s*t+16777216)>>(uint(c)%32)+z)>>(uint(d)%32)+A)>>(uint(c)%32)+C)>>(uint(d)%32)+D)>>(uint(c)%32)+E)>>(uint(d)%32)+F)>>(uint(c)%32)+G)>>(uint(d)%32)+H)>>(uint(c)%32)+J)>>(uint(d)%32)+s)>>(uint(c)%32)*t + z
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(e)
	K = 16
	U = i(u(e) >> (uint(K) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 1))) = b(U)
	L = 8
	V = i(u(e) >> (uint(L) % 32))
	*B(p.Add(a, v(u(l0))+1)) = b(V)
	f = A + e>>(uint(d)%32)
	W = i(u(f) >> 14)
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 5, 1))) = b(W)
	w = 6
	X = i(u(f) >> (uint(w) % 32))
	*B(p.Add(a, v(u(l0))+4)) = b(X)
	x = 2
	N = 24
	q = 3
	Y = f<<(uint(x)%32) | i(u(e)>>(uint(N)%32))&q
	*B(p.Add(a, v(u(l0))+3)) = b(Y)
	g = C + f>>(uint(c)%32)
	O = 13
	Z = i(u(g) >> (uint(O) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(Z)
	y = 5
	aa = i(u(g) >> (uint(y) % 32))
	*B(p.Add(a, v(u(l0))+7)) = b(aa)
	ab = g<<(uint(q)%32) | i(u(f&29360128)>>22)
	*B(p.Add(a, v(u(l0))+6)) = b(ab)
	h = D + g>>(uint(d)%32)
	ac = i(u(h) >> 11)
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))) = b(ac)
	ad = i(u(h) >> (uint(q) % 32))
	*B(p.Add(a, v(u(l0))+10)) = b(ad)
	P = 21
	ae = h<<(uint(y)%32) | i(u(g&65011712)>>(uint(P)%32))
	*B(p.Add(a, v(u(l0))+9)) = b(ae)
	j = E + h>>(uint(c)%32)
	Q = 18
	af = i(u(j) >> (uint(Q) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 15, 1))) = b(af)
	R = 10
	ag = i(u(j) >> (uint(R) % 32))
	*B(p.Add(a, v(u(l0))+14)) = b(ag)
	ah = i(u(j) >> (uint(x) % 32))
	*B(p.Add(a, v(u(l0))+13)) = b(ah)
	k = F + j>>(uint(d)%32)
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))) = b(k)
	ai = j<<(uint(w)%32) | i(u(h&33030144)>>(uint(t)%32))
	*B(p.Add(a, v(u(l0))+12)) = b(ai)
	aj = i(u(k) >> (uint(K) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 18, 1))) = b(aj)
	ak = i(u(k) >> (uint(L) % 32))
	*B(p.Add(a, v(u(l0))+17)) = b(ak)
	l = G + k>>(uint(c)%32)
	al = i(u(l) >> 15)
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 21, 1))) = b(al)
	am = i(u(l) >> 7)
	*B(p.Add(a, v(u(l0))+20)) = b(am)
	S = 1
	an = l<<(uint(S)%32) | i(u(k)>>(uint(N)%32))&S
	*B(p.Add(a, v(u(l0))+19)) = b(an)
	n = H + l>>(uint(d)%32)
	ao = i(u(n) >> (uint(O) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))) = b(ao)
	ap = i(u(n) >> (uint(y) % 32))
	*B(p.Add(a, v(u(l0))+23)) = b(ap)
	aq = n<<(uint(q)%32) | i(u(l&58720256)>>23)
	*B(p.Add(a, v(u(l0))+22)) = b(aq)
	o = J + n>>(uint(c)%32)
	ar = i(u(o) >> 12)
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 27, 1))) = b(ar)
	T = 4
	as = i(u(o) >> (uint(T) % 32))
	*B(p.Add(a, v(u(l0))+26)) = b(as)
	at = o<<(uint(T)%32) | i(u(n&31457280)>>(uint(P)%32))
	*B(p.Add(a, v(u(l0))+25)) = b(at)
	r = s + o>>(uint(d)%32)
	au = i(u(r) >> (uint(R) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 30, 1))) = b(au)
	av = i(u(r) >> (uint(x) % 32))
	*B(p.Add(a, v(u(l0))+29)) = b(av)
	aw = i(u(r&33292288) >> (uint(Q) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 31, 1))) = b(aw)
	ax = r<<(uint(w)%32) | i(u(o&66060288)>>20)
	*B(p.Add(a, v(u(l0))+28)) = b(ax)
	return
}
func Fn3081(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, b, w, x, o, y, z, k, c, d, j, e, A, B, C, D i
	var E, F, G, H, J, K, L, N, O, P, Q, R, S, T, V, W i
	var X, Y, Z, aa, ab, ac, ad, f, g, h, q, r, ae, af, l, n i
	var ag, ah, s, ai, aj i
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	b = Fn3731(m, 72, 527625, 49)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if b != 0 {
		goto f
	}
	l = 524294
	n = 66
c:
	Fn2571(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	Fn2573(m, 527625, n, 300650)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	s = 0
	Fn2574(m, 6, l, s, s)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
d:
	Fn3083(m, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	return 0
f:
	x = 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(16), 4))), u(x))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l0
	o = Fn3507(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = o
	if o == 0 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = z
	k = 0
	c = k
	d = k
	j = t
	e = k
g:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	switch A {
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
		f = c
		g = d
		h = e
	}
a:
	c = f
	d = g
	j = j + 8
	e = h
	goto g
b:
	return 0
h:
	q = 193
	r = 159
	if e+d != 3 {
		l = q
		n = r
		goto c
	}
	if c != 2 {
		l = q
		n = r
		goto c
	}
	if l2 == 0 {
		goto v
	}
	ae = Fn3937(m, l2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if ae == 0 {
		goto d
	}
v:
	*I(p.Add(a, u(b))) = l2
	return b
e:
	f = c
	g = d
	h = 1
	goto a
u:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4)))
	if ac != 0 {
		f = c
		g = d
		h = e
		goto a
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(j+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+68)) = ad
	goto e
q:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4)))
	if aa != 0 {
		f = c
		g = d
		h = e
		goto a
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(j+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+64)) = ab
	f = c
	g = d
	h = e
	goto a
p:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4)))
	if Y != 0 {
		f = c
		g = d
		h = e
		goto a
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(j+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+60)) = Z
	f = c
	g = d
	h = e
	goto a
o:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	if W != 0 {
		f = c
		g = d
		h = e
		goto a
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(j+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+56)) = X
	f = c
	g = d
	h = e
	goto a
t:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	if T != 0 {
		f = c
		g = d
		h = e
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(j+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+52)) = V
	f = c
	g = d
	h = e
	goto a
s:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	if R != 0 {
		f = c
		g = d
		h = e
		goto a
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(j+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+48)) = S
	f = c
	g = d
	h = e
	goto a
r:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	if P != 0 {
		f = c
		g = d
		h = e
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(j+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+44)) = Q
	f = c
	g = d
	h = e
	goto a
n:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if N != 0 {
		f = c
		g = d
		h = e
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(j+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+40)) = O
	f = c
	g = d + 1
	h = e
	goto a
m:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if K != 0 {
		f = c
		g = d
		h = e
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(j+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+36)) = L
	f = c
	g = d + 1
	h = e
	goto a
l:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	if H != 0 {
		f = c
		g = d
		h = e
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(j+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+32)) = J
	goto e
k:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	if F != 0 {
		f = c
		g = d
		h = e
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(j+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+28)) = G
	f = c + 1
	g = d
	h = e
	goto a
j:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if D != 0 {
		f = c
		g = d
		h = e
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(j+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+24)) = E
	f = c
	g = d
	h = e
	goto a
i:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if B != 0 {
		f = c
		g = d
		h = e
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(j+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+20)) = C
	f = c + 1
	g = d
	h = e
	goto a
}
func Fn3232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, b, q, r, f, s, t, w, x, y, z, A, B, C, D, E i
	var F, G, g, H, J, K, L, c, N, O, P, Q, R, h, S, l i
	var T, V, n, e, W, X, Y, j, Z, aa, k, ab, d i
	_, _, _, _ = C, F, O, T
	o = m.G0
	b = o - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l1
	if l1|l2 == 0 {
		goto c
	}
	if l5 == 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn2573(m, 531237, 1562, 389236)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 6, 786691, f, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = f
b:
	m.G0 = b + 16
	return d
c:
	if l0 == 0 {
		goto g
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if t != 0 {
		goto h
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if w == 0 {
		goto i
	}
h:
	Fn3231(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
i:
	y = *I(p.Add(a, u(l0)))
	if y == 0 {
		goto d
	}
	z = *I(p.Add(a, v(u(l0))+4))
	if l2 != z {
		goto d
	}
	A = *I(p.Add(a, v(u(l0))+8))
	if A != 0 {
		d = 1
		goto b
	}
d:
	B = *I(p.Add(a, v(u(l0))+12))
	C = Fn2430(m, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+12)) = 0
	E = *I(p.Add(a, v(u(l0))+16))
	F = Fn2430(m, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+16)) = 0
g:
	if l1 != 0 {
		goto j
	}
	g = b + 12
k:
	if l3 == 0 {
		goto l
	}
	H = Fn1059(m, g, l3, l4)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	c = H
e:
	if l0|l1 != 0 {
		goto m
	}
	N = *I(p.Add(a, v(u(b))+12))
	O = Fn2430(m, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
m:
	if l5|c != 0 {
		goto n
	}
	Fn2571(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn2573(m, 531237, 1612, 389236)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 6, 156, h, h)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		d = h
		goto b
	}
a:
	return 0
j:
	g = 0
	goto k
l:
	if l2 == 0 {
		c = 0
		goto e
	}
	K = Fn1057(m, g, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = K
	goto e
n:
	l = 1
	if l0 == 0 {
		d = l
		goto b
	}
	if l5 == 0 {
		goto o
	}
	T = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l5, i(24), 4))), base.Ui32(i(1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))) = l5
p:
	*I(p.Add(a, u(l0))) = l2
	if c != 0 {
		goto q
	}
	n = -1
r:
	*I(p.Add(a, u(l0))) = n
s:
	e = *I(p.Add(a, v(u(b))+12))
	if l1 == 0 {
		j = e
		goto f
	}
	if e == 0 {
		j = e
		goto f
	}
	W = Fn2429(m, e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto t
	}
	Y = *I(p.Add(a, v(u(b))+12))
	j = Y
f:
	*I(p.Add(a, v(u(l0))+12)) = j
	d = l
	goto b
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))) = 0
	*I(p.Add(a, v(u(l0))+8)) = c
	goto p
q:
	if l2 != 0 {
		goto s
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = V
	goto r
t:
	Fn2571(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn2573(m, 531237, 1652, 389236)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 6, 134, k, k)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	d = k
	goto b
}
func Fn3955(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, c, f, L, N, O, P, Q, r, R, S, T, V, W, b, X i
	var Y, Z, aa, s, h, l, g, t, ab, ac, ad, d, ae, af, ag, o i
	var ah, ai, aj, ak, al, am, an, z, ao, ap, aq, ar, w, A, j, x i
	var as, at, au, q, av, aw, C, D, E, k, y, ax, ay, az, e, F i
	var G, aA, aB, aC, H, aD, aE, aF, aG, aH, J, aI, aJ, n i
	_, _, _, _, _, _, _, _, _, _, _ = P, Z, ai, al, an, ap, ar, aA, aD, aF, aI
	K = m.G0
	c = K - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 0
	f = Fn3934(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn3492(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto i
	}
	P = Fn3692(m, 64, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
i:
	if f != 0 {
		goto j
	}
	n = 1
b:
	m.G0 = c + 16
	return n
a:
	return 0
j:
	r = 0
	R = Fn3954(m, f)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		n = r
		goto b
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	V = Fn9558(m, T)
	a = m.M
	if base.B2i32(V == 0) == 0 {
		n = r
		goto b
	}
	W = *I(p.Add(a, v(u(f))+4))
	b = Fn4777(m, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if b == 0 {
		Y = *I(p.Add(a, v(u(f))+16))
		Z = Fn9562(m, Y)
		a = m.M
		n = r
		goto b
	}
	if b != 0 {
		goto k
	}
	s = -1
l:
	h = s
	l = s
m:
	if l < 1 {
		goto n
	}
	g = l + -1
	t = 0
	if b == t {
		d = t
		goto c
	}
	if g < 0 {
		d = t
		goto c
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if ab <= g {
		d = 0
		goto c
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac+g<<2)), 0, 4)))
	d = ad
c:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	af = Fn9558(m, ae)
	a = m.M
	if base.B2i32(af == 0) == 0 {
		goto o
	}
	ag = i(*B(p.Add(a, u(d))))
	if ag&2 == 0 {
		goto p
	}
	o = 1
	ah = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(8), 4))), base.Ui32(o)))
	*I(p.Add(a, v(u(c))+12)) = ah + o
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	aj = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d+16, i(0), 4))), base.Ui32(o)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = aj + o
	z = h
q:
	ao = *I(p.Add(a, v(u(d))+4))
	ap = Fn9562(m, ao)
	a = m.M
	h = z
	l = g
	goto m
k:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	s = aa
	goto l
g:
	D = 0
	if D < l {
		goto r
	}
	E = D
s:
	k = E
t:
	if h <= k {
		goto u
	}
	y = 0
	if b == y {
		e = y
		goto d
	}
	if k < 0 {
		e = y
		goto d
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if ax <= k {
		e = 0
		goto d
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay+k<<2)), 0, 4)))
	e = az
d:
	F = e + 16
	G = -1
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	aB = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, F, i(0), 4))), base.Ui32(G)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = aB + G
	aC = *I(p.Add(a, v(u(c))+12))
	if 0 < aC {
		goto v
	}
	H = 1
	aD = *I(p.Add(a, v(u(e))+12))
	aE = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, F, i(0), 4))), base.Ui32(H)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = aE + H
	aF = Fn3947(m, e, 0, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
v:
	aH = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, e, i(8), 4))), base.Ui32(i(1))))
	J = aH + -1
	*I(p.Add(a, v(u(c))+12)) = J
	if J != 0 {
		goto w
	}
	aI = base.AtomicFence(m)
w:
	k = k + 1
	goto t
h:
	C = 0
	goto g
n:
	aq = *I(p.Add(a, v(u(f))+16))
	ar = Fn9562(m, aq)
	a = m.M
	w = 0
	if w < h {
		goto x
	}
	A = w
y:
	j = w
z:
	if A == j {
		C = 1
		goto g
	}
	x = 0
	if b == x {
		q = x
		goto e
	}
	if j < 0 {
		q = x
		goto e
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if as <= j {
		q = 0
		goto e
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at+j<<2)), 0, 4)))
	q = au
e:
	av = m.T0[l1].(func(*base.Module, i, i) i)(m, q, l2)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		j = j + 1
		goto z
	}
	goto h
p:
	if b == 0 {
		goto f
	}
	if g < 0 {
		goto f
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if am <= g {
		goto f
	}
	an = Fn4787(m, b, g)
	a = m.M
f:
	z = h + -1
	goto q
o:
	ak = *I(p.Add(a, v(u(f))+16))
	al = Fn9562(m, ak)
	a = m.M
	goto h
x:
	A = h
	goto y
r:
	E = l
	goto s
u:
	Fn4778(m, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	n = C
	goto b
}
func Fn5144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, b, q, r, e, C, s, D, E, j, F, G, H, f, g, t i
	var J, w, d, K, L, n, o, N, O, P, h, Q, R, S, T, U i
	var V, W, X, k, x, Y, Z, aa, ab, ac, ad, ae, af, ag, l, ah i
	var ai, y, z, aj, ak, al, am, an, ao, A, ap, aq, ar, as, at, au i
	var av, c i
	B = m.G0
	b = B - 80
	m.G0 = b
	q = l3 + 8
	r = l3 + 4
	e = 0
f:
	if l1 != 0 {
		goto g
	}
	s = -1
h:
	if e < s {
		goto i
	}
	c = 1
b:
	m.G0 = b + 80
	return c
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4))) = 9359917
	*I(p.Add(a, v(u(b))+64)) = l3
	D = Fn1302(m, l2, 9324828, b+64)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if 1 <= D {
		goto j
	}
	c = 0
	goto b
g:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	s = C
	goto h
j:
	j = 0
	if l1 == j {
		f = j
		goto c
	}
	if e < 0 {
		f = j
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if F <= e {
		f = 0
		goto c
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G+e<<2)), 0, 4)))
	f = H
c:
	g = j
k:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if t != 0 {
		goto l
	}
	w = -1
m:
	if w <= g {
		goto n
	}
	*I(p.Add(a, v(u(b))+36)) = 9359917
	*I(p.Add(a, v(u(b))+32)) = r
	d = 0
	K = Fn1302(m, l2, 9324790, b+32)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K < 1 {
		c = d
		goto b
	}
	n = *I(p.Add(a, u(f)))
	o = 0
	if n == o {
		h = o
		goto d
	}
	if g < 0 {
		h = o
		goto d
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if N <= g {
		h = 0
		goto d
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+g<<2)), 0, 4)))
	h = P
d:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	switch Q {
	case 0:
		goto o
	case 1:
		goto p
	default:
		c = d
		goto b
	}
a:
	return 0
e:
	g = g + 1
	goto k
n:
	*I(p.Add(a, v(u(b))+52)) = 9359917
	*I(p.Add(a, v(u(b))+48)) = r
	A = 0
	ap = Fn1302(m, l2, 1541080, b+48)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap < 1 {
		c = A
		goto b
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	as = Fn5241(m, l2, ar)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as < 1 {
		c = A
		goto b
	}
	au = Fn1278(m, l2, 9359890)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if 0 < au {
		e = e + 1
		goto f
	}
	c = 0
	goto b
l:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	w = J
	goto m
p:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	x = Fn5334(m, k)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = Fn4149(m, x)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+20)) = 9359917
	*I(p.Add(a, v(u(b))+16)) = q
	ab = Fn1302(m, l2, 1538497, b+16)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab < 1 {
		c = d
		goto b
	}
	ad = Fn1106(m, l2, x)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad < 1 {
		c = d
		goto b
	}
	af = Fn1278(m, l2, 9359890)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af < 1 {
		c = d
		goto b
	}
	l = 0
q:
	if k != 0 {
		goto r
	}
	y = 0
s:
	if y <= l {
		goto e
	}
	z = 0
	aj = Fn5333(m, k, l)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = Fn5578(m, l2, Z, aj, l3+12)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al < 1 {
		c = z
		goto b
	}
	an = Fn1278(m, l2, 9359890)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if 1 <= an {
		l = l + 1
		goto q
	}
	c = z
	goto b
o:
	*I(p.Add(a, v(u(b))+4)) = 9359917
	*I(p.Add(a, u(b))) = q
	R = Fn1302(m, l2, 1544387, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R < 1 {
		c = d
		goto b
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	U = Fn1106(m, l2, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U < 1 {
		c = d
		goto b
	}
	W = Fn1278(m, l2, 9359890)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W < 1 {
		c = d
		goto b
	}
	goto e
r:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	ai = Fn4797(m, ah)
	a = m.M
	y = ai
	goto s
}
func Fn5156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var K, L, b, e, ad, N, O, w, x, y, P, Q, R, f, z, A i
	var o, q, g, h, k, C, T, r, U, V, d, s, ae, l, W, D i
	var X, af, E, Y, t, ag, n, F, ah, Z, G, H, aa, J, ab, ac i
	var ai, a i
	K = 0
	L = *I(p.Add(c, base.MemoryEA(m, v(u(l3)), 0, 4)))
	b = K
	e = K
d:
	if l1 == e {
		goto e
	}
	ad = i(*B(p.Add(c, base.MemoryEA(m, v(u(l0+e)), 0, 1))))
	if ad == 45 {
		goto f
	}
	N = b
g:
	b = N
	e = e + 1
	goto d
e:
	O = 0
	if b == O {
		R = O
		goto b
	}
	if u(L) < u(b) {
		a = 0
		goto a
	}
	w = b
	x = l0
	y = l2
h:
	if w == 0 {
		goto i
	}
	P = 0
	Q = i(*S(p.Add(c, base.MemoryEA(m, v(u(x)), 0, 1))))
	if Q < P {
		a = P
		goto a
	}
	*I(p.Add(c, base.MemoryEA(m, v(u(y)), 0, 4))) = Q
	w = w + -1
	x = x + 1
	y = y + 4
	goto h
f:
	N = e
	goto g
a:
	return a
b:
	f = b
	z = R
	A = 128
	o = 72
	q = 0
j:
	if u(l1) <= u(z) {
		goto k
	}
	g = z
	h = 1
	k = 36
	C = q
l:
	T = 0
	if l1 == g {
		a = T
		goto a
	}
	r = i(*B(p.Add(c, base.MemoryEA(m, v(u(l0+g)), 0, 1))))
	U = r + -65
	if u(U&255) <= 25 {
		d = U
		goto c
	}
	V = r + -97
	if u(V&255) <= 25 {
		d = V
		goto c
	}
	if 9 < u((r+-48)&255) {
		a = T
		goto a
	}
	d = r + -22
c:
	s = 0
	if d < s {
		a = s
		goto a
	}
	ae = base.I32_div_u_s(C^-1, h)
	if u(ae) < u(d) {
		a = s
		goto a
	}
	l = d*h + C
	if u(k) < u(o+26) {
		goto m
	}
	W = 26
n:
	if u(o) < u(k) {
		goto o
	}
	D = 1
p:
	if u(d) < u(D) {
		goto q
	}
	X = 36 - D
	if base.I32_wrap_i64(j(v(base.I64_extend_i32_u(X)*base.I64_extend_i32_u(h))>>32)) != 0 {
		a = s
		goto a
	}
	g = g + 1
	h = X * h
	k = k + 36
	C = l
	goto l
i:
	R = b + 1
	goto b
k:
	*I(p.Add(c, u(l3))) = f
	a = 1
	goto a
q:
	if q != 0 {
		goto r
	}
	af = base.I32_div_u_s(l, i(700))
	E = af
s:
	Y = 1
	t = f + Y
	ag = base.I32_div_u_s(E, t)
	n = ag + E
	F = 0
t:
	if u(n) < 456 {
		goto u
	}
	ah = base.I32_div_u_s(n, i(35))
	n = ah
	F = F + 36
	goto t
m:
	W = 0 - o + k
	goto n
o:
	D = W
	goto p
r:
	E = i(u(l-q) >> 1)
	goto s
u:
	Z = 0
	G = base.I32_div_u_s(l, t)
	if u(A^-1) < u(G) {
		a = Z
		goto a
	}
	if u(L) <= u(f) {
		a = Z
		goto a
	}
	H = l - G*t
	aa = 2
	J = l2 + H<<(uint(aa)%32)
	ab = (f - H) << (uint(aa) % 32)
	if ab == 0 {
		goto v
	}
	base.MemoryCopy(m, J+4, J, ab)
v:
	ac = G + A
	*I(p.Add(c, base.MemoryEA(m, v(u(J)), 0, 4))) = ac
	ai = base.I32_div_u_s(n*36&65532, (n+38)&65535)
	f = t
	z = g + Y
	A = ac
	o = F + ai
	q = H + 1
	goto j
}
func Fn6313(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, P, b, Q, g, R, x, k, S, T, y, z, U, V, A, W i
	var X, B, Y, Z, aa, ab, ac, ad, d, ae, l, af, h, ag, C, D i
	var ah, ai, aj, j, n, o, E, ak, al, am, an, ao, q, r, s, t i
	var w, ap, aq, F, ar, as, e, f, at, au, G, av, aw, ax, ay, H i
	var J, K, L, N, az, aA, aB, aC, aD, aE, aF, aG, O i
	c = 0
	P = m.G0
	b = P - 32
	m.G0 = b
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = Q
	*I(p.Add(a, v(u(b))+20)) = c
	*I(p.Add(a, v(u(b))+16)) = c
	*I(p.Add(a, v(u(b))+8)) = c
	g = Fn1785(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if g == 0 {
		r = c
		s = c
		t = c
		w = c
		goto d
	}
	x = 0
	k = i(u(l1+7) >> 3)
	S = Fn6314(m, b+28, k, b+24)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		e = x
		f = x
		goto b
	}
	y = 0
	z = 20
	U = Fn6314(m, b+28, z, b+z)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		e = y
		f = y
		goto b
	}
	A = 0
	W = Fn6314(m, b+28, k, b+16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		e = A
		f = A
		goto b
	}
	if l2 == 0 {
		goto e
	}
	B = 0
	Y = Fn6314(m, b+28, k, b+8)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		e = B
		f = B
		goto b
	}
	aa = *I(p.Add(a, v(u(b))+16))
	ab = *I(p.Add(a, v(u(b))+24))
	j = 0
	n = aa
	o = ab
f:
	E = *I(p.Add(a, v(u(b))+20))
	ak = Fn1789(m, g, o, E, n)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		r = j
		s = n
		t = E
		w = o
		goto d
	}
	am = *I(p.Add(a, v(u(b))+8))
	an = Fn1796(m, g, am, j)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		goto g
	}
	q = 0
	r = j
	s = q
	t = q
	w = q
d:
	Fn2571(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn2573(m, 522781, 431, 235831)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	F = 0
	Fn2574(m, 9, 524298, F, F)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	H = r
	J = s
	K = t
	L = w
	N = 0
h:
	Fn1783(m, g)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn1363(m, L)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn1363(m, K)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn1363(m, J)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *I(p.Add(a, v(u(b))+8))
	Fn1363(m, aD)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Fn1363(m, H)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn1420(m, N)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	O = 0
i:
	m.G0 = b + 32
	return O
b:
	Fn2571(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn2573(m, 522781, 434, 235831)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	G = 0
	Fn2574(m, 9, 524291, G, G)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *I(p.Add(a, v(u(b))+16))
	ax = *I(p.Add(a, v(u(b))+20))
	ay = *I(p.Add(a, v(u(b))+24))
	H = e
	J = aw
	K = ax
	L = ay
	N = f
	goto h
c:
	e = d
	f = 0
	goto b
g:
	as = *I(p.Add(a, v(u(b))+28))
	*I(p.Add(a, u(l0))) = as
	O = g
	goto i
a:
	return 0
e:
	ac = Fn6314(m, b+28, 20, b+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(b))+12))
	if ac == 0 {
		goto c
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	*I(p.Add(a, v(u(d))+16)) = ae | 4
	l = Fn1365(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+8)) = l
	if l == 0 {
		goto c
	}
	h = Fn1417(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	C = *I(p.Add(a, v(u(b))+16))
	D = *I(p.Add(a, v(u(b))+24))
	ah = Fn1665(m, l, C, d, D, h)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		e = d
		f = h
		goto b
	}
	Fn1420(m, h)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	j = d
	n = C
	o = D
	goto f
}
func Fn6349(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var n, C, b, k, D, t, E, w, x, F, G, H, K, L, N, O i
	var P, Q, R, S, T, o, c, q, U, y, d, z, V, e, W, f i
	var g, A, X, Y, h, Z, l, aa, ab, ac, ad, r, s, ae i
	var af, ag, ah, ai, aj, ak, al, am, B, an, ao j
	n = 0
	C = m.G0
	b = C - 224
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 220, 4))) = l0
	*I(p.Add(a, v(u(b))+216)) = n
	*I(p.Add(a, v(u(b))+212)) = n
	*I(p.Add(a, v(u(b))+28)) = 2
	k = Fn5618(m, b+220, l1, l7, l8)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if k != 0 {
		goto e
	}
	r = 1
	s = n
b:
	Fn5619(m, s)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.G0 = b + 224
	return r
e:
	t = b + 216
	if t == 0 {
		goto f
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = E
f:
	w = 0
	x = b + 212
	F = *I(p.Add(a, v(u(b))+216))
	if x == w {
		goto g
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = G
g:
	H = *I(p.Add(a, v(u(b))+212))
	K = Fn4149(m, H)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 408 {
		goto c
	}
	N = *I(p.Add(a, v(u(b))+216))
	O = Fn1916(m, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto c
	}
	*I(p.Add(a, v(u(b))+160)) = 3296595
d:
	Fn5619(m, k)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	o = 0
	c = b + 32
	q = b + 160
	if q == o {
		y = o
		goto h
	}
	U = Fn9478(m, q)
	a = m.M
	y = U
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = -1
	*I(p.Add(a, v(u(c))+12)) = y
	*I(p.Add(a, v(u(c))+8)) = q
	*I(p.Add(a, v(u(c))+4)) = 4
	*I(p.Add(a, u(c))) = 390063
	d = b + 8
	z = 831768
	V = Fn9478(m, z)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = -1
	*I(p.Add(a, v(u(d))+12)) = V
	*I(p.Add(a, v(u(d))+8)) = z
	*I(p.Add(a, v(u(d))+4)) = 4
	*I(p.Add(a, u(d))) = 389963
	e = b + 24
	W = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 4))) = W
	f = b + 16
	af = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 8))) = af
	ag = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, v(u(b))+52)) = ag
	g = b + 8
	A = 257349
	X = Fn9478(m, A)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4))) = -1
	*I(p.Add(a, v(u(g))+12)) = X
	*I(p.Add(a, v(u(g))+8)) = A
	*I(p.Add(a, v(u(g))+4)) = 4
	*I(p.Add(a, u(g))) = 384686
	Y = *I(p.Add(a, u(e)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 4))) = Y
	ah = *J(p.Add(a, u(f)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 8))) = ah
	ai = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, v(u(b))+72)) = ai
	h = b + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4))) = -1
	*I(p.Add(a, v(u(h))+12)) = l1
	*I(p.Add(a, v(u(h))+8)) = l0
	*I(p.Add(a, v(u(h))+4)) = 5
	*I(p.Add(a, u(h))) = 538467
	Z = *I(p.Add(a, u(e)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+108)), 0, 4))) = Z
	aj = *J(p.Add(a, u(f)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+100)), 0, 8))) = aj
	ak = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, v(u(b))+92)) = ak
	l = b + 8
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(l))+8)) = b + 28
	*I(p.Add(a, v(u(l))+4)) = 1
	*I(p.Add(a, u(l))) = 392301
	aa = *I(p.Add(a, u(e)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+128)), 0, 4))) = aa
	al = *J(p.Add(a, u(f)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+120)), 0, 8))) = al
	am = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, v(u(b))+112)) = am
	B = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = B
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = B
	ab = *I(p.Add(a, u(e)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+148)), 0, 4))) = ab
	an = *J(p.Add(a, u(f)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+140)), 0, 8))) = an
	ao = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, v(u(b))+132)) = ao
	ac = m.T0[l3].(func(*base.Module, i, i) i)(m, b+32, l4)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		r = ac
		s = o
		goto b
	}
a:
	return 0
i:
	r = w
	s = k
	goto b
c:
	Q = *I(p.Add(a, v(u(b))+212))
	R = Fn4148(m, b+160, 50, Q, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R < 1 {
		goto i
	}
	goto d
	goto d
}
func Fn6788(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, c, R, S, k, T, l, E, U, V, n, W, h, o, q, F i
	var X, Y, r, Z, s, G, aa, ab, t, ac, w, d, ad, ae, x, af i
	var y, f, ag, H, J, K, j, e, z, A, L, ah, C, ai, aj, ak i
	var N, O, al, am, an, D, g, ao, ap, aq, ar, as, at, au, av, P i
	var aw, ax, b i
	_ = ah
	Q = m.G0
	c = Q - 32
	m.G0 = c
	if l0 == 0 {
		goto g
	}
	if l1 != 0 {
		goto h
	}
g:
	Fn2571(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn2573(m, 521937, 52, 55835)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 57, 786690, k, k)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	b = k
b:
	m.G0 = c + 32
	return b
h:
	if l2&1 != 0 {
		goto i
	}
	l = 0
	if l2&2 == l {
		goto j
	}
	h = l
	o = 30500
d:
	q = 0
	if l2&3 == q {
		s = q
		goto e
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 68, 4)))
	if F != 0 {
		s = F
		goto e
	}
	Fn2571(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn2573(m, 521937, 73, 55835)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	r = 0
	Fn2574(m, 57, 220, r, r)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		b = r
		goto b
	}
a:
	return 0
j:
	h = l
	o = l2 << 29 >> 31 & 119917
	goto d
i:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 4)))
	if E != 0 {
		h = E
		o = 30485
		goto d
	}
	Fn2571(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn2573(m, 521937, 66, 55835)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	n = 0
	Fn2574(m, 57, 221, n, n)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	b = n
	goto b
e:
	if l2&4 == 0 {
		w = q
		goto f
	}
	G = l1 + 8
	if G != 0 {
		w = G
		goto f
	}
	Fn2571(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn2573(m, 521937, 80, 55835)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	t = 0
	Fn2574(m, 57, 226, t, t)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	b = t
	goto b
f:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if d != 0 {
		goto k
	}
	Fn2571(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn2573(m, 521937, 87, 55835)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	x = 0
	Fn2574(m, 57, 158, x, x)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	b = x
	goto b
k:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	f = y + -1
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
	if ag&4 == 0 {
		goto l
	}
	H = *I(p.Add(a, v(u(d))+8))
	J = 0
	if J < H {
		goto m
	}
	K = J
n:
	j = 0
	e = j
	z = j
	A = j
	L = j
o:
	if K == e {
		goto p
	}
	ah = base.B2i32(f == e)
	if f == e {
		goto q
	}
	C = L
r:
	ai = *I(p.Add(a, u(d)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai+z)), 0, 4)))
	ak = Fn1357(m, aj)
	a = m.M
	if f == e {
		goto s
	}
	N = 0
t:
	e = e + 1
	z = z + 4
	A = (C^-1)&32 + A + N
	L = C
	goto o
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = D
	*I(p.Add(a, v(u(c))+16)) = o
	g = 0
	ao = Fn1302(m, l0, 9330836, c+16)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao < 1 {
		b = g
		goto b
	}
	if h == 0 {
		goto u
	}
	aq = Fn2864(m, l0, 1026636, h)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		b = g
		goto b
	}
u:
	if s == 0 {
		goto v
	}
	as = Fn2864(m, l0, 1026649, s)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		b = g
		goto b
	}
v:
	if w == 0 {
		goto w
	}
	au = Fn2866(m, l0, w)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		b = g
		goto b
	}
w:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4)))
	if P < 1 {
		goto x
	}
	*I(p.Add(a, u(c))) = P
	aw = Fn1302(m, l0, 1558882, c)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw < 1 {
		b = g
		goto b
	}
x:
	b = 1
	goto b
l:
	if y != 0 {
		goto y
	}
	D = 0
	goto c
m:
	K = H
	goto n
p:
	if y != 0 {
		goto z
	}
	O = 0
A:
	D = O
	goto c
q:
	C = -1
	goto r
s:
	N = ak
	goto t
z:
	O = A
	goto A
y:
	al = *I(p.Add(a, u(d)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al+f<<2)), 0, 4)))
	an = Fn1357(m, am)
	a = m.M
	D = an + f<<5
	goto c
}
func Fn7673(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, c, D, k, j, E, F, d, G, H, J, K, g, L, N, O i
	var P, Q, l, n, R, S, o, T, V, W, X, Y, Z, q, aa, r i
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, e, s, t, w, al, am i
	var an, ao, ap, aq, x, f, y, z, A, ar, as, at, h i
	_, _, _ = ai, am, as
	C = m.G0
	c = C - 64
	m.G0 = c
	if l2 != 0 {
		k = l2
		goto e
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = D
e:
	j = 1
	if l1 == 0 {
		h = j
		goto c
	}
	E = Fn9478(m, l1)
	a = m.M
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = Fn2612(m, F, l1, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if d != 0 {
		goto f
	}
	Fn2571(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn2573(m, 528226, 385, 447790)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = l1
	Fn2574(m, 57, 122, 483470, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	Fn2603(m, d)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	h = 0
c:
	m.G0 = c + 64
	return h
f:
	g = Fn7643(m, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if g != 0 {
		goto g
	}
	Fn2571(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn2573(m, 528226, 391, 447790)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = l1
	Fn2574(m, 57, 174, 173148, c+16)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		goto b
	}
a:
	return 0
g:
	if d != 0 {
		goto h
	}
	n = 0
i:
	if n == 0 {
		goto j
	}
	Fn2571(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn2573(m, 528226, 402, 447790)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	o = 0
	Fn2574(m, 57, 183, o, o)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
j:
	V = Fn7674(m, l0, l1, 0, g)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto b
	}
	if u(E) < 50 {
		goto k
	}
	Fn2571(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn2573(m, 528226, 424, 447790)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = l1
	Fn2574(m, 57, 122, 330729, c+32)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
h:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	l = 1
	n = i(u(Q)>>(uint(l)%32)) & l
	goto i
k:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if q&2 != 0 {
		goto l
	}
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	if aa == 0 {
		goto d
	}
	r = l0 + 32
	ab = Fn2816(m, d, r)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn2573(m, 528226, 431, 447790)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = r
	*I(p.Add(a, v(u(c))+48)) = l1
	Fn2574(m, 57, 174, 185231, c+48)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
l:
	if q&4 != 0 {
		goto m
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if ah != 0 {
		goto n
	}
	ai = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4))), base.Ui32(i(1))))
n:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	Fn2603(m, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4))) = g
	*I(p.Add(a, v(u(l0))+88)) = d
	e = 0
o:
	s = l1 + e
	t = l0 + 96 + e
	if 49 == e {
		goto p
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if w != 0 {
		goto q
	}
p:
	al = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(al)
	am = Fn9478(m, s)
	a = m.M
m:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	Fn2608(m, an)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *I(p.Add(a, v(u(l0))+20))
	Fn2603(m, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = g
	*I(p.Add(a, v(u(l0))+20)) = d
	x = 0
	*I(p.Add(a, v(u(l0))+24)) = x
	f = x
r:
	y = l1 + f
	z = l0 + 32 + f
	if 49 == f {
		goto s
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if A != 0 {
		goto t
	}
s:
	ar = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(ar)
	as = Fn9478(m, y)
	a = m.M
	h = j
	goto c
d:
	Fn2603(m, d)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	h = j
	goto c
q:
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(w)
	e = e + 1
	goto o
t:
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(A)
	f = f + 1
	goto r
}
func Fn7845(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, t, l, w, g, x, h, y, n, z, A, o, B, C, D, q i
	var E, e, c, d, F, G, H, J, K, r, L, j, f, N, O, s i
	var P, Q, R, S, b i
	k = 0
	if l2 == k {
		b = k
		goto a
	}
	if l2 != 0 {
		goto f
	}
	l = 1
g:
	if l != 0 {
		b = k
		goto a
	}
	if l2 != 0 {
		goto h
	}
	g = 64
i:
	if l2 != 0 {
		goto j
	}
	h = 20
k:
	if l2 != 0 {
		goto l
	}
	n = 1
m:
	if -1 < h {
		goto n
	}
	Fn2571(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	Fn2573(m, 520696, 308, 133758)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	o = 0
	Fn2574(m, 4, 150, o, o)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	return 0
a:
	return b
f:
	t = Fn9463(m, l2, 17638484, 20)
	a = m.M
	l = base.B2i32(t == 0)
	goto g
h:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	g = w
	goto i
j:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	h = x
	goto k
l:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	n = y
	goto m
n:
	if n == 1 {
		goto o
	}
	Fn2571(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	Fn2573(m, 520696, 312, 133758)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	q = 0
	Fn2574(m, 4, 139, q, q)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		return 0
	}
b:
	return 0
o:
	e = 0
	switch g + -672 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	default:
	}
	switch g + -1094 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
	if g != 64 {
		b = e
		goto a
	}
	c = 11
	d = 9683311
c:
	F = Fn6995(m, l0, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F == 0 {
		b = e
		goto a
	}
	if h == 20 {
		goto v
	}
	H = Fn6991(m, l0, 2, h)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if H == 0 {
		b = e
		goto a
	}
v:
	if l2 != 0 {
		goto w
	}
	r = 911
x:
	if r != 911 {
		b = e
		goto a
	}
	if l2 != 0 {
		goto y
	}
	j = 64
z:
	switch j + -672 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		f = 9683424
		goto d
	default:
	}
	switch j + -1094 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	if j == 64 {
		goto e
	}
	b = e
	goto a
u:
	c = 15
	d = 9683397
	goto c
t:
	c = 15
	d = 9683382
	goto c
r:
	c = 15
	d = 9683367
	goto c
q:
	c = 15
	d = 9683352
	goto c
p:
	c = 15
	d = 9683337
	goto c
s:
	c = 15
	d = 9683322
	goto c
w:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	r = K
	goto x
e:
	if g == 64 {
		goto F
	}
	s = 0
	P = Fn6986(m, l0, s, d, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if P == 0 {
		b = s
		goto a
	}
F:
	R = Fn6996(m, l0, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	b = base.B2i32(R != 0)
	goto a
d:
	N = Fn6986(m, l0, 1, f, 28)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N == 0 {
		b = e
		goto a
	}
	goto e
E:
	f = 9683584
	goto d
D:
	f = 9683552
	goto d
C:
	f = 9683520
	goto d
B:
	f = 9683488
	goto d
A:
	f = 9683456
	goto d
y:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	j = L
	goto z
}
func Fn8286(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32) int32 {
	c := m.M
	var C, a, e, D, f, l, g, h, n, o, q, r, s, t, w, k i
	var E, F, G, H, K, L, N, O, x, P, y, Q, z, R, A, S i
	var d, T, U, V, W, X, Y, Z, aa, ab, ac, ad i
	var ae, af j
	_, _, _ = T, W, Y
	C = m.G0
	a = C - 256
	m.G0 = a
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 248, 8))) = 37
	e = *I(p.Add(c, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if e&512 != 0 {
		goto f
	}
	f = a + 248 | 1
g:
	l = i(*B(p.Add(c, base.MemoryEA(m, v(u(l5)), 0, 1))))
	if l == 0 {
		s = f
		goto h
	}
	g = l5 + 1
	h = f
	n = l
i:
	*B(p.Add(c, base.MemoryEA(m, v(u(h)), 0, 1))) = b(n)
	o = 1
	q = h + o
	r = i(*B(p.Add(c, base.MemoryEA(m, v(u(g)), 0, 1))))
	if r != 0 {
		g = g + o
		h = q
		n = r
		goto i
	}
	s = q
h:
	t = e & 74
	if t != 64 {
		goto j
	}
	k = 111
d:
	*B(p.Add(c, base.MemoryEA(m, v(u(s)), 0, 1))) = b(k)
	E = base.AtomicLoad32_8u(m, i(0), i(17640228))
	if E&1 != 0 {
		goto e
	}
	F = Fn8947(m, 17640228)
	c = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto e
	}
	H = Fn9273(m, 2147483647, 1005282, 0)
	c = m.M
	K = m.ExcPending
	if K != 0 {
		goto k
	}
	*I(p.Add(c, base.MemoryEA(m, 0, 17640224, 4))) = H
	Fn8949(m, 17640228)
	c = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
e:
	*J(p.Add(c, u(a))) = l4
	x = a + 224
	P = *I(p.Add(c, base.MemoryEA(m, 0, 17640224, 4)))
	y = Fn8261(m, x, 24, P, a+248, a)
	c = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	z = x + y
	R = *I(p.Add(c, v(u(l2))+4))
	switch R&176 + -16 {
	case 0:
		goto l
	default:
	case 16:
		d = z
		goto b
	}
c:
	d = a + 224
b:
	T = Fn8422(m, a+20, l2+28)
	c = m.M
	Fn8279(m, a+224, d, z, a+32, a+28, a+24, a+20)
	c = m.M
	U = m.ExcPending
	if U != 0 {
		goto m
	}
	Y = Fn8423(m, a+20)
	c = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(c, v(u(a))+28))
	ab = *I(p.Add(c, v(u(a))+24))
	ac = Fn8280(m, l1, a+32, aa, ab, l2, l3)
	c = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.G0 = a + 256
	return ac
f:
	D = 35
	*B(p.Add(c, v(u(a))+249)) = b(D)
	f = a + 248 | 2
	goto g
j:
	if t != 8 {
		goto n
	}
	if e&16384 != 0 {
		goto o
	}
	w = 120
p:
	k = w
	goto d
n:
	k = 117
	goto d
o:
	w = 88
	goto p
a:
	return 0
k:
	L = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Fn8950(m, 17640228)
	c = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(ae)
		m.ExcPending = 1
	}
	goto a
l:
	A = i(*B(p.Add(c, v(u(a))+224)))
	switch A + -43 {
	case 0, 2:
		goto q
	default:
	}
	if y < 2 {
		goto c
	}
	if A != 48 {
		goto c
	}
	S = i(*B(p.Add(c, v(u(a))+225)))
	if S|32 != 120 {
		goto c
	}
	d = a + 224 | 2
	goto b
q:
	d = a + 224 | 1
	goto b
m:
	V = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	W = Fn8423(m, a+20)
	c = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
	goto a
}
func Fn8745(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ak, al, s, t, d, w, x, y, z, e, f, am, A, C, D, E i
	var an, c, ao, ap, aq, ar, as, at, au, av, aw, F, g, G, J, K i
	var L, h, j, ax, N, O, P, Q, ay, az, R, S, k, T, U, V i
	var W, l, n, aA, X, Y, Z, aa, aB, aC, aD, ab, o, ac, ad, ae i
	var af, q, r, aE, ag, ah, ai, aj, aF, aG i
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))))
	if ak != 1 {
		goto c
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	s = 1
	*I(p.Add(a, v(u(l1))+20)) = al + s
	t = *I(p.Add(a, u(l1)))
	d = *I(p.Add(a, v(u(l1))+4))
	w = d + s
	x = *I(p.Add(a, v(u(l1))+8))
	if u(w) <= u(x) {
		C = t
		D = d
		E = w
		goto d
	}
	y = x << 1
	z = d + 993
	if u(z) < u(y) {
		goto e
	}
	e = z
f:
	*I(p.Add(a, v(u(l1))+8)) = e
	f = Fn9061(m, t, e)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = f
	if f == 0 {
		goto b
	}
	A = *I(p.Add(a, v(u(l1))+4))
	C = f
	D = A
	E = A + 1
d:
	*I(p.Add(a, v(u(l1))+4)) = E
	an = 40
	*B(p.Add(a, base.MemoryEA(m, v(u(C+D)), 0, 1))) = b(an)
c:
	c = *I(p.Add(a, v(u(l0))+8))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 16, 4)))
	m.T0[ap].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 2))))
	if ar&192 == 64 {
		goto g
	}
	as = *I(p.Add(a, u(c)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 20, 4)))
	m.T0[at].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
g:
	av = i(*B(p.Add(a, v(u(l0))+20)))
	if av != 1 {
		goto h
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, v(u(l1))+20)) = aw + -1
	F = *I(p.Add(a, u(l1)))
	g = *I(p.Add(a, v(u(l1))+4))
	G = g + 1
	J = *I(p.Add(a, v(u(l1))+8))
	if u(G) <= u(J) {
		O = F
		P = g
		Q = G
		goto i
	}
	K = J << 1
	L = g + 993
	if u(L) < u(K) {
		goto j
	}
	h = L
k:
	*I(p.Add(a, v(u(l1))+8)) = h
	j = Fn9061(m, F, h)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = j
	if j == 0 {
		goto b
	}
	N = *I(p.Add(a, v(u(l1))+4))
	O = j
	P = N
	Q = N + 1
i:
	*I(p.Add(a, v(u(l1))+4)) = Q
	ay = 41
	*B(p.Add(a, base.MemoryEA(m, v(u(O+P)), 0, 1))) = b(ay)
h:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	R = 1
	*I(p.Add(a, v(u(l1))+20)) = az + R
	S = *I(p.Add(a, u(l1)))
	k = *I(p.Add(a, v(u(l1))+4))
	T = k + R
	U = *I(p.Add(a, v(u(l1))+8))
	if u(T) <= u(U) {
		Y = S
		Z = k
		aa = T
		goto l
	}
	V = U << 1
	W = k + 993
	if u(W) < u(V) {
		goto m
	}
	l = W
n:
	*I(p.Add(a, v(u(l1))+8)) = l
	n = Fn9061(m, S, l)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = n
	if n == 0 {
		goto b
	}
	X = *I(p.Add(a, v(u(l1))+4))
	Y = n
	Z = X
	aa = X + 1
l:
	*I(p.Add(a, v(u(l1))+4)) = aa
	aB = 40
	*B(p.Add(a, base.MemoryEA(m, v(u(Y+Z)), 0, 1))) = b(aB)
	Fn8741(m, l0+12, l1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+20)) = aD + -1
	ab = *I(p.Add(a, u(l1)))
	o = *I(p.Add(a, v(u(l1))+4))
	ac = o + 1
	ad = *I(p.Add(a, v(u(l1))+8))
	if u(ac) <= u(ad) {
		ah = ab
		ai = o
		aj = ac
		goto o
	}
	ae = ad << 1
	af = o + 993
	if u(af) < u(ae) {
		goto p
	}
	q = af
q:
	*I(p.Add(a, v(u(l1))+8)) = q
	r = Fn9061(m, ab, q)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = r
	if r == 0 {
		goto b
	}
	ag = *I(p.Add(a, v(u(l1))+4))
	ah = r
	ai = ag
	aj = ag + 1
o:
	*I(p.Add(a, v(u(l1))+4)) = aj
	aF = 41
	*B(p.Add(a, base.MemoryEA(m, v(u(ah+ai)), 0, 1))) = b(aF)
	return
b:
	Fn9185(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	e = y
	goto f
a:
	return
j:
	h = K
	goto k
m:
	l = V
	goto n
p:
	q = ae
	goto q
}
func Fn9529(m *base.Module, l0 int32) {
	var d u
	a := m.M
	var ag, ah, E, c, ai, h, aj, ak, al, am, an, F, e, ao, ap, q i
	var r, G, f, aq, H, J, ar, as, at, au, av, aw, K, s, ax, ay i
	var az, aA, t, aB, L, N, aC, aD, w, aE, aF, j, aG, aH, x, y i
	var g, aI, aJ, z, A, aK, O, aL, aM, l, P, aN, Q, C, aO, aP i
	var R, D, aQ, aR, S, aS, aT, T, aU, V, W, aV, aW, X, aX, aY i
	var n, Y, aZ, Z, a0, aa, a1, ab, a2, a3, a4, a5, ac, a6, ad, a7 i
	var a8, a9, ba, o, bb, bc, bd, be, ae, bf, af, bg, bh, bi, bj i
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = at, aw, az, aC, aH, aQ, aR, aS, aW, aX, a1, a2, a4, a6, a7, a9
	_, _, _, _ = bc, bf, bg, bi
	ag = 0
	ah = m.G1
	E = ah + 376
	c = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	ai = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 1))) = b(ai)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = l0
	*B(p.Add(a, v(u(c))+37)) = b(ag)
l:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4)))
	if h == 0 {
		goto m
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	*I(p.Add(a, v(u(c))+64)) = aj
	ak = *I(p.Add(a, v(u(h))+4))
	al = *I(p.Add(a, u(h)))
	m.T0[al].(func(*base.Module, i))(m, ak)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	goto l
m:
	Fn9542(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	F = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(28), 4))), base.Ui32(i(2)), base.Ui32(i(1))))
	e = c + 96
	Fn9501(m, e)
	a = m.M
	ao = *I(p.Add(a, base.MemoryEA(m, 0, 17643168, 4)))
	ap = *I(p.Add(a, u(E)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 20, 4)))
	if ao == q {
		goto n
	}
	r = 0
	G = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, r, i(17643168), 4))), base.Ui32(r), base.Ui32(q)))
	if G == r {
		goto d
	}
	f = G
o:
	aq = 17643168
	H = 17691452
	J = -100
p:
	ar = *I(p.Add(a, base.MemoryEA(m, 17691452, 0, 4)))
	if ar != 0 {
		goto c
	}
	as = *I(p.Add(a, base.MemoryEA(m, 17643168, 0, 4)))
	if as != f {
		goto e
	}
	at = base.AtomicFence(m)
	au = *I(p.Add(a, k[2]))
	if au != 0 {
		goto c
	}
	av = *I(p.Add(a, k[3]))
	if av != f {
		goto e
	}
	aw = base.AtomicFence(m)
	K = J + 2
	if K != 0 {
		J = K
		goto p
	}
c:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	s = *I(p.Add(a, k[2]))
	ax = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, H, i(0), 4))), base.Ui32(s), base.Ui32(s+1)))
	if s != ax {
		goto c
	}
	ay = *I(p.Add(a, base.MemoryEA(m, 17643168, 0, 4)))
	if ay != f {
		goto f
	}
q:
	az = Fn9367(m, aq, 0, f, -1)
	a = m.M
	aA = *I(p.Add(a, k[3]))
	if aA == f {
		goto q
	}
f:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	t = *I(p.Add(a, k[2]))
	aB = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, H, i(0), 4))), base.Ui32(t), base.Ui32(t+-1)))
	if t != aB {
		goto f
	}
e:
	L = 0
	N = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, L, i(17643168), 4))), base.Ui32(L), base.Ui32(q)))
	if N != 0 {
		f = N
		goto o
	}
d:
	w = c + 28
	aE = *I(p.Add(a, v(u(c))+8))
	if aE == c {
		goto r
	}
	*I(p.Add(a, v(u(c))+20)) = 0
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if -1 < aF {
		goto g
	}
s:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	j = *I(p.Add(a, u(e)))
	aG = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(j), base.Ui32(j+2147483647)))
	if j != aG {
		goto s
	}
	if j == -2147483647 {
		goto g
	}
	aH = Fn9368(m, e, 1)
	a = m.M
g:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	if x == 0 {
		goto a
	}
	y = c + 72
	if x == y {
		goto a
	}
	g = x
t:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(g+-8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = g
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, v(u(c))+72)) = aJ
	z = g + -12
u:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	aK = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, z, i(0), 4))), base.Ui32(A), base.Ui32(i(1073741824))))
	if A != aK {
		goto u
	}
	O = 0
	*I(p.Add(a, v(u(c))+80)) = O
	if A < O {
		goto v
	}
	if aI == 0 {
		goto h
	}
v:
	aL = 0
	aM = m.G0
	l = aM - 16
	m.G0 = l
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 15, 1))) = b(aL)
	P = 1
w:
	aN = Fn9158(m, z, l+15)
	a = m.M
	if aN != 0 {
		goto i
	}
	Q = P + -1
	if Q == 0 {
		goto i
	}
	P = Q
	goto w
b:
	return
n:
	aC = 0
	aD = *I(p.Add(a, base.MemoryEA(m, 0, 17691448, 4)))
	*I(p.Add(a, k[4])) = aD + 1
	goto d
x:
	be = 0
	ae = *I(p.Add(a, base.MemoryEA(m, 0, 17691448, 4)))
	if ae == be {
		goto y
	}
	*I(p.Add(a, k[4])) = ae + -1
z:
	bj = *I(p.Add(a, v(u(c))+40))
	Fn9058(m, bj)
	a = m.M
	Fn9160(m, 0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	a5 = 0
	ac = *I(p.Add(a, base.MemoryEA(m, 0, 17691448, 4)))
	if ac == a5 {
		goto A
	}
	*I(p.Add(a, k[4])) = ac + -1
B:
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if -1 < ba {
		goto j
	}
C:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	o = *I(p.Add(a, u(e)))
	bb = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(o), base.Ui32(o+2147483647)))
	if o != bb {
		goto C
	}
	if o == -2147483647 {
		goto j
	}
	bc = Fn9368(m, e, 1)
	a = m.M
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = F
	Fn9259(m, 0)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aO = m.G1
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO+376)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 104, 4)))
	if R == 0 {
		goto D
	}
	D = R
E:
	aQ = base.AtomicFence(m)
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 72, 4))) = 1073741824
	aR = base.AtomicFence(m)
	S = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 124, 4)))
	if S != 0 {
		D = S
		goto E
	}
D:
	aS = 0
	aT = *I(p.Add(a, base.MemoryEA(m, 0, 17643460, 4)))
	T = aT + -1
	*I(p.Add(a, k[5])) = T
	if T != 0 {
		goto F
	}
	aU = 255
	*B(p.Add(a, k[6])) = b(aU)
F:
	V = *I(p.Add(a, v(u(c))+4))
	W = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4))) = W
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4))) = V
	*I(p.Add(a, v(u(c))+8)) = c
	*I(p.Add(a, v(u(c))+4)) = c
	if F != 3 {
		goto G
	}
	aV = *I(p.Add(a, v(u(c))+40))
	if aV != 0 {
		goto x
	}
G:
	aW = base.AtomicFence(m)
	X = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = X
	aX = base.AtomicFence(m)
	aY = m.G0
	n = aY - 16
	m.G0 = n
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 15, 1))) = b(X)
	Y = 1
H:
	aZ = Fn9158(m, w, n+15)
	a = m.M
	if aZ != 0 {
		goto k
	}
	Z = Y + -1
	if Z == 0 {
		goto k
	}
	Y = Z
	goto H
h:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if C == 0 {
		goto a
	}
	if C != y {
		g = C
		goto t
	}
	goto a
i:
	m.G0 = l + 16
	goto h
I:
	a0 = 0
	aa = *I(p.Add(a, base.MemoryEA(m, 0, 17691448, 4)))
	if aa == a0 {
		goto J
	}
	*I(p.Add(a, k[4])) = aa + -1
K:
	Fn9160(m, 0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = n + 16
	goto I
J:
	a1 = base.AtomicFence(m)
	ab = 0
	*I(p.Add(a, k[3])) = ab
	a2 = base.AtomicFence(m)
	a3 = *I(p.Add(a, base.MemoryEA(m, 0, 17691452, 4)))
	if a3 == ab {
		goto L
	}
	a4 = Fn9368(m, 17643168, 1)
	a = m.M
L:
	goto K
A:
	a6 = base.AtomicFence(m)
	ad = 0
	*I(p.Add(a, k[3])) = ad
	a7 = base.AtomicFence(m)
	a8 = *I(p.Add(a, base.MemoryEA(m, 0, 17691452, 4)))
	if a8 == ad {
		goto M
	}
	a9 = Fn9368(m, 17643168, 1)
	a = m.M
M:
	goto B
y:
	bf = base.AtomicFence(m)
	af = 0
	*I(p.Add(a, k[3])) = af
	bg = base.AtomicFence(m)
	bh = *I(p.Add(a, base.MemoryEA(m, 0, 17691452, 4)))
	if bh == af {
		goto N
	}
	bi = Fn9368(m, 17643168, 1)
	a = m.M
N:
	goto z
}
func Fn9663(m *base.Module) int32 {
	a := m.M
	var r, c, s, t, l, w, x, d, y, z, g, A, n, C, D, E i
	var o, F, G, H, h, K, q, e, L, N, O, f, P i
	var Q j
	_, _ = w, D
	r = m.G0
	c = r - 96
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 0
	*J(p.Add(a, v(u(c))+12)) = 0
	Fn9650(m, c+12, 100)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 0
	l = 1
	*B(p.Add(a, base.MemoryEA(m, 0, 18402628, 1))) = b(l)
	*I(p.Add(a, base.MemoryEA(m, 0, 18402632, 4))) = t
	w = Fn22949(m, c+12, l)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = 14765024
d:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if y != 0 {
		goto e
	}
	base.MemoryFill(m, c+24, i(0), i(72))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 1
	Fn9651(m, c+12, c+24)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = 0
	*I(p.Add(a, k[7])) = 4208
	*I(p.Add(a, k[8])) = 4209
	A = *I(p.Add(a, v(u(c))+12))
	n = Fn52367(m, 17697764, 17697768, A, 4200, g, g, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if n != 0 {
		goto b
	}
	D = 0
	E = *I(p.Add(a, k[9]))
	o = 1
	*I(p.Add(a, k[9])) = E + o
	F = *I(p.Add(a, k[10]))
	*I(p.Add(a, k[10])) = F + -4
	G = i(*B(p.Add(a, k[11])))
	if G != o {
		goto b
	}
	H = 1
	*B(p.Add(a, k[12])) = b(H)
b:
	h = *I(p.Add(a, v(u(c))+12))
	*J(p.Add(a, v(u(c))+12)) = 0
	K = *I(p.Add(a, v(u(c))+20))
	q = 0
	*I(p.Add(a, v(u(c))+20)) = q
	if h == q {
		goto c
	}
	Fn9018(m, h, K-h)
	a = m.M
	e = *I(p.Add(a, v(u(c))+12))
	if e == 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+16)) = e
	L = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, e, L-e)
	a = m.M
c:
	m.G0 = c + 96
	return n
a:
	O = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if f == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = f
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	Fn9018(m, f, P-f)
	a = m.M
f:
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
	return 0
e:
	Fn9651(m, c+12, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = d + 72
	goto d
}
func Fn9841(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, b, q, N, O, P, Q, R, S, r, T, U, V, W, X, s i
	var Y, Z, aa, ab, ac, ad, ae, af, ag, t, ah, ai, aj, w, ak, al i
	var d, am, an, x, ao, ap, h, aq, y, ar, j, z, e, l, as, at i
	var au, av, aw, ax, ay, az, aA, aB, aC, A, aD, aE, aF, C, aG, aH i
	var aI, D, aJ, aK, aL, aM, E, aN, aO, aP, aQ, aR, aS, aT, f, F i
	var aU, aV, n, g, G, o, aW, H, aX, J, K, aY, aZ, a0, a1, a2 i
	var a3, a4, a5, c i
	_ = aY
	L = m.G0
	b = L - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))) = 1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if q == 0 {
		goto j
	}
	N = *I(p.Add(a, v(u(l0))+116))
	O = Fn12008(m, l1, q, N, 15)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto c
	}
j:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	if R == 24 {
		goto d
	}
	S = *I(p.Add(a, v(u(l0))+116))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 84, 4)))
	V = m.T0[U].(func(*base.Module, i) i)(m, r)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto d
	}
	X = *I(p.Add(a, v(u(l0))+116))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 84, 4)))
	aa = m.T0[Z].(func(*base.Module, i) i)(m, s)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto d
	}
	ac = *I(p.Add(a, v(u(l0))+116))
	ad = *I(p.Add(a, u(l0)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 664, 4)))
	af = m.T0[ae].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	t = 1
	ah = Fn13022(m, l0+224, af, ac, 2, 7, t, t)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		c = 1
		goto b
	}
d:
	aj = *I(p.Add(a, v(u(l0))+116))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 84, 4)))
	d = m.T0[al].(func(*base.Module, i) i)(m, w)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *I(p.Add(a, v(u(l0))+116))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 4, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 84, 4)))
	h = m.T0[ap].(func(*base.Module, i) i)(m, x)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+116))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	if d != h {
		goto k
	}
	l = d
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(ar)), 88, 4))) = l
	as = *I(p.Add(a, u(y)))
	*I(p.Add(a, base.MemoryEA(m, v(u(as)), 88, 4))) = l
	at = *I(p.Add(a, u(l0)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 672, 4)))
	av = m.T0[au].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if 4 < u(av+-4) {
		goto m
	}
	ax = *I(p.Add(a, v(u(l0))+128))
	ay = *I(p.Add(a, v(u(l0))+116))
	az = Fn12049(m, ax, ay, l0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az != 0 {
		goto c
	}
m:
	aB = *I(p.Add(a, v(u(l1))+1024))
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 1022, 1))))
	if aC&2 != 0 {
		goto g
	}
	A = *I(p.Add(a, v(u(l0))+116))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	aE = Fn9818(m, l0, l1, aD, A+4, b+15)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		goto c
	}
	C = *I(p.Add(a, v(u(l0))+116))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	aH = Fn9818(m, l0, l1, aG, C, b+14)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		goto n
	}
c:
	c = 1
b:
	m.G0 = b + 16
	return c
g:
	aL = *I(p.Add(a, v(u(l0))+84))
	if aL != 1 {
		goto e
	}
	aM = *I(p.Add(a, v(u(l0))+116))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 4, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 84, 4)))
	aP = m.T0[aO].(func(*base.Module, i) i)(m, E)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 0 {
		goto e
	}
	aR = *I(p.Add(a, v(u(l0))+116))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 4, 4)))
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(aS)), 98, 1))))
	if aT != 245 {
		goto e
	}
	f = 3986
	F = 0
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1756, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 52, 4)))
	n = F
	g = -40
o:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(k[13]))), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(k[14]))), 0, 4)))
	if f < o {
		goto h
	}
	if G+o <= f {
		goto h
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 4, 4)))
	H = 2
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW+(f-o)<<(uint(H)%32)+n<<(uint(H)%32))), 0, 4)))
	K = aX
p:
	aY = Fn24115(m, l1, f, F, 1, K, 0)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
e:
	a0 = *I(p.Add(a, v(u(l1))+1024))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 4, 4)))
	if a1 == 24 {
		c = 0
		goto b
	}
	a2 = *I(p.Add(a, u(l0)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 732, 4)))
	a4 = m.T0[a3].(func(*base.Module, i) i)(m, l0)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	c = a4
	goto b
n:
	D = 0
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if aJ != 0 {
		c = D
		goto b
	}
	aK = i(*B(p.Add(a, v(u(b))+14)))
	if aK&1 != 0 {
		c = D
		goto b
	}
	goto g
a:
	return 0
k:
	j = 3
	if d == j {
		e = j
		goto f
	}
	if h == 3 {
		e = j
		goto f
	}
	switch d + -2 {
	case 0, 2:
		goto q
	default:
		e = 1
	}
f:
	l = e
	goto l
q:
	if (h+-2)&-3 != 0 {
		goto r
	}
	z = 4
s:
	e = z
	goto f
r:
	z = 1
	goto s
i:
	K = 433701
	goto p
h:
	J = g + 4
	if J != 0 {
		n = G + n
		g = J
		goto o
	}
	goto i
	goto i
}
func Fn10579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var B, b, c, C, D, d, E, F, G, H, J, K, L, N, e, f i
	var O, P, g, Q, R, S, T, U, V, W, X, h, j, Y, Z, k i
	var aa, ab, ac, ad, ae, af, ag, ah, l, n, ai, aj, o, ak, al, am i
	var an, ao, ap, aq, ar, q, r, as, at, s, au, av, aw, ax, ay, az i
	var aA, aB, t, w, aC, aD, x, aE, aF, aG, aH, aI, aJ, aK, aL, y i
	var z, aM, aN, A, aO, aP, aQ, aR, aS, aT, aU, aV i
	Fn10578(m, l0, l1, l2, l5)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	J = m.T0[H].(func(*base.Module, i, i, i, i, i) i)(m, b, C, D, E, F)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if -1 < J {
		goto c
	}
	L = *I(p.Add(a, u(l2)))
	N = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l2))) = N
	*I(p.Add(a, u(l3))) = L
	e = *I(p.Add(a, u(l5)))
	f = *I(p.Add(a, u(l2)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4)))
	U = m.T0[T].(func(*base.Module, i, i, i, i, i) i)(m, e, O, P, Q, R)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if -1 < U {
		goto c
	}
	W = *I(p.Add(a, u(l1)))
	X = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = X
	*I(p.Add(a, u(l2))) = W
	h = *I(p.Add(a, u(l5)))
	j = *I(p.Add(a, u(l1)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 112, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 4)))
	ae = m.T0[ad].(func(*base.Module, i, i, i, i, i) i)(m, h, Y, Z, aa, ab)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if -1 < ae {
		goto c
	}
	ag = *I(p.Add(a, u(l0)))
	ah = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = ah
	*I(p.Add(a, u(l1))) = ag
c:
	l = *I(p.Add(a, u(l5)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	o = *I(p.Add(a, u(l3)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 112, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 12, 4)))
	ao = m.T0[an].(func(*base.Module, i, i, i, i, i) i)(m, l, ai, aj, ak, al)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if -1 < ao {
		goto b
	}
	aq = *I(p.Add(a, u(l3)))
	ar = *I(p.Add(a, u(l4)))
	*I(p.Add(a, u(l3))) = ar
	*I(p.Add(a, u(l4))) = aq
	q = *I(p.Add(a, u(l5)))
	r = *I(p.Add(a, u(l3)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	s = *I(p.Add(a, u(l2)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 112, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 12, 4)))
	ay = m.T0[ax].(func(*base.Module, i, i, i, i, i) i)(m, q, as, at, au, av)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if -1 < ay {
		goto b
	}
	aA = *I(p.Add(a, u(l2)))
	aB = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l2))) = aB
	*I(p.Add(a, u(l3))) = aA
	t = *I(p.Add(a, u(l5)))
	w = *I(p.Add(a, u(l2)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 112, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 12, 4)))
	aI = m.T0[aH].(func(*base.Module, i, i, i, i, i) i)(m, t, aC, aD, aE, aF)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if -1 < aI {
		goto b
	}
	aK = *I(p.Add(a, u(l1)))
	aL = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = aL
	*I(p.Add(a, u(l2))) = aK
	y = *I(p.Add(a, u(l5)))
	z = *I(p.Add(a, u(l1)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 112, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 12, 4)))
	aS = m.T0[aR].(func(*base.Module, i, i, i, i, i) i)(m, y, aM, aN, aO, aP)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if -1 < aS {
		goto b
	}
	aU = *I(p.Add(a, u(l0)))
	aV = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = aV
	*I(p.Add(a, u(l1))) = aU
b:
	return
a:
	return
}
func Fn11661(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Y, Z, c, h, g, f, aa, ab, ac, t, k, w, x, ad, ae, af i
	var ag, ah, y, ai, aj, ak, al, am, an, ao, ap, aq, z, ar, as, at i
	var au, av, aw, A, e, d, C, ax, l, ay, az, aA, aB, aC, aD, D i
	var aE, aF, aG, aH, aI, aJ, n, o, aK, E, aL, F, aM, aN, aO, aP i
	var G, H, aQ, K, L, N, aR, aS, aT, O, P i
	var Q, q, aU, aV, r, R, S, T, V, aW, s, W, X j
	Y = 0
	Z = m.G0
	c = Z - 96
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(Y)
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 98, 1))))
	if 18 < u(f) {
		goto j
	}
	if i(1)<<(uint(f)%32)&414848 != 0 {
		goto k
	}
j:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 98, 1))))
	k = ab
l:
	w = k & 255
	if 18 < u(w) {
		goto e
	}
	if i(1)<<(uint(w)%32)&414848 == 0 {
		goto e
	}
	if 18 < u(f) {
		goto c
	}
	if i(1)<<(uint(f)%32)&414848 != 0 {
		goto d
	}
	if f != 11 {
		goto c
	}
a:
	O = 1
	*B(p.Add(a, v(u(l0))+106)) = b(O)
	P = O
m:
	m.G0 = c + 96
	return P
k:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 98, 1))))
	if t == 11 {
		goto a
	}
	k = t
	goto l
f:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	aw = *I(p.Add(a, v(u(c))+36))
	if av != aw {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 8))) = 0
	A = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+36)), 0, 4))) = A
	e = c + 44
	d = c + 4
	C = i(*B(p.Add(a, v(u(c))+72)))
	ax = i(*B(p.Add(a, v(u(c))+32)))
	if C == ax {
		goto n
	}
	l = -1
o:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	if ay != 2 {
		goto p
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	aA = *I(p.Add(a, v(u(e))+8))
	n = az
	o = aA
g:
	aK = *I(p.Add(a, v(u(e))+16))
	E = 60
	aL = *I(p.Add(a, v(u(e))+12))
	F = 3600
	aM = *I(p.Add(a, v(u(e))+20))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	aO = *I(p.Add(a, v(u(d))+12))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	Q = base.I64_extend_i32_s(l)
	q = 1000000
	aU = j(*U(p.Add(a, v(u(e))+24)))
	aV = j(*U(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))))
	r = (base.I64_extend_i32_s(o-n*l)*86400+base.I64_extend_i32_u(aK*E+aL*F+aM)-base.I64_extend_i32_u(aN*E+aO*F+aP)*Q)*q + (aU - aV*Q)
	R = 63
	S = r >> (uint(R) % 64)
	T = r ^ S - S
	V = base.I64_div_u_s(T, q)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8))) = V
	aW = T - V*q
	*U(p.Add(a, base.MemoryEA(m, v(u(c+84)), 0, 4))) = u(aW)
	G = base.I32_wrap_i64(j(v(r) >> (uint(R) % 64)))
	*B(p.Add(a, v(u(l1))+28)) = b(G)
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4)))
	s = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 8)))
	if C != 1 {
		goto h
	}
	if s != 0 {
		goto q
	}
	if H == 0 {
		goto h
	}
q:
	aQ = G ^ 1
	*B(p.Add(a, v(u(l1))+28)) = b(aQ)
h:
	*I(p.Add(a, v(u(l1))+24)) = H
	*I(p.Add(a, v(u(l1))+8)) = 0
	*J(p.Add(a, u(l1))) = 0
	*I(p.Add(a, v(u(l1))+32)) = 2
	W = 3600
	X = base.I64_div_s(s, W)
	*U(p.Add(a, v(u(l1))+12)) = u(X)
	K = base.I32_wrap_i64(s - X*W)
	L = 60
	N = base.I32_div_s(base.I32_extend16_s(K), L)
	*I(p.Add(a, v(u(l1))+16)) = base.I32_extend16_s(N)
	*I(p.Add(a, v(u(l1))+20)) = base.I32_extend16_s(K - N*L)
	aR = i(*B(p.Add(a, v(u(l0))+104)))
	aS = Fn11658(m, l1, aR)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	if aS == 0 {
		P = A
		goto m
	}
	goto a
i:
	am = *I(p.Add(a, u(g)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 236, 4)))
	ao = m.T0[an].(func(*base.Module, i, i) i)(m, g, c+44)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	if ao != 0 {
		goto a
	}
	aq = *I(p.Add(a, v(u(l0))+116))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 236, 4)))
	at = m.T0[as].(func(*base.Module, i, i) i)(m, z, c+4)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if at != 0 {
		goto a
	}
	goto f
d:
	ad = *I(p.Add(a, u(g)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 232, 4)))
	af = m.T0[ae].(func(*base.Module, i, i, i) i)(m, g, c+44, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if af != 0 {
		goto a
	}
	ah = *I(p.Add(a, v(u(l0))+116))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 232, 4)))
	ak = m.T0[aj].(func(*base.Module, i, i, i) i)(m, y, c+4, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	if ak == 0 {
		goto f
	}
	goto a
c:
	x = k & 255
	if 18 < u(x) {
		goto i
	}
	if i(1)<<(uint(x)%32)&414848 == 0 {
		goto i
	}
	goto d
e:
	if 18 < u(f) {
		goto c
	}
	if i(1)<<(uint(f)%32)&414848 != 0 {
		goto d
	}
	goto c
b:
	return 0
n:
	l = 1
	goto o
p:
	aB = *I(p.Add(a, u(e)))
	aC = *I(p.Add(a, v(u(e))+4))
	aD = *I(p.Add(a, v(u(e))+8))
	D = Fn65681(m, aB, aC, aD)
	a = m.M
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	if aE == 2 {
		aF = *I(p.Add(a, v(u(d))+8))
		n = aF
		o = D
		goto g
	}
	aG = *I(p.Add(a, u(d)))
	aH = *I(p.Add(a, v(u(d))+4))
	aI = *I(p.Add(a, v(u(d))+8))
	aJ = Fn65681(m, aG, aH, aI)
	a = m.M
	n = aJ
	o = D
	goto g
}
func Fn13319(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, c, g, o, q, b, r, s, t, w, x, y, z, A, C, D i
	var E, F, G, H, J, K, L, N, O, P, Q, R, S, T, U, V i
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, h, ah, ai, aj, ak i
	var al, k, am, an, l, ao, ap, aq, ar, as, at, au, av, e, aw, f i
	var ax, ay, az, d, aA, aB, aC i
	var aD, aE j
	n = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if g != 0 {
		goto d
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 280, 4)))
	b = m.T0[q].(func(*base.Module, i) i)(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 188, 4)))
	aD = m.T0[t].(func(*base.Module, i) j)(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if aD&-2305843009213693953 != 0 {
		goto b
	}
	x = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 196, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 196, 4)))
	E = m.T0[D].(func(*base.Module, i) i)(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto b
	}
	G = *I(p.Add(a, u(b)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 116, 4)))
	J = m.T0[H].(func(*base.Module, i) i)(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 1 {
		goto b
	}
	L = *I(p.Add(a, u(b)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 116, 4)))
	O = m.T0[N].(func(*base.Module, i) i)(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 15 {
		goto b
	}
	Q = *I(p.Add(a, u(b)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 116, 4)))
	S = m.T0[R].(func(*base.Module, i) i)(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 16 {
		goto b
	}
	U = *I(p.Add(a, u(b)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 116, 4)))
	W = m.T0[V].(func(*base.Module, i) i)(m, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 17 {
		goto b
	}
	Y = *I(p.Add(a, u(b)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 116, 4)))
	aa = m.T0[Z].(func(*base.Module, i) i)(m, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 19 {
		goto e
	}
b:
	ac = *I(p.Add(a, u(l0)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 188, 4)))
	aE = m.T0[ad].(func(*base.Module, i) j)(m, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if aE&-2305843009213693953 != 0 {
		goto c
	}
	af = *I(p.Add(a, v(u(c))+8))
	if af == 0 {
		goto c
	}
	ag = *I(p.Add(a, u(c)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 116, 4)))
	aj = m.T0[ai].(func(*base.Module, i) i)(m, h)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 2 {
		goto c
	}
	al = *I(p.Add(a, u(c)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 4, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 720, 4)))
	l = m.T0[an].(func(*base.Module, i, i) i)(m, k, l0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if l == 0 {
		goto c
	}
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))))
	if ap&255 == 245 {
		goto c
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 116, 4)))
	as = m.T0[ar].(func(*base.Module, i) i)(m, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 17 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = l
e:
	*I(p.Add(a, v(u(c))+12)) = l0
c:
	au = m.G1
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au+380)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	f = *I(p.Add(a, v(u(e))+4))
	if u(aw-f) < 8 {
		goto f
	}
	*I(p.Add(a, v(u(e))+4)) = f + 8
	d = f
g:
	if d == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = b
	aA = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(d))) = aA
	aB = *I(p.Add(a, v(u(c))+4))
	if aB != c {
		goto h
	}
	*I(p.Add(a, v(u(c))+4)) = d
h:
	*I(p.Add(a, u(c))) = d
	aC = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+8)) = aC + 1
d:
	return base.B2i32(g == 0)
a:
	return 0
f:
	ax = Fn52150(m, e, 8)
	a = m.M
	ay = m.ExcPending
	if ay == 0 {
		d = ax
		goto g
	}
	m.ExcPending = 0
	m.G0 = n
	Fn8954(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn13322(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, ao, c, ap, aq, w, ar, S, as, C, at, T, au, U, av, D i
	var aw, ax, ay, x, az, V, aA, E, aB, W, aC, X, aD, F, aE, aF i
	var d, aG, y, aH, Y, aI, G, aJ, Z, aK, aa, aL, K, aM, aN, aO i
	var ab, aP, g, t, aQ, aR, aS, L, ac, aT, aU, f, n, aV, aW, e i
	var aX, z, aY, ad, aZ, N, a0, ae, a1, af, a2, O, a3, a4, ag, a5 i
	var a6, a7, ah, a8, a9, ba, k i
	var o, ai, P, q, aj, Q, r, ak, R, al, A, s, am, an j
	l = 0
	switch l1 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	default:
		k = l
	}
a:
	return k
c:
	if L != 245 {
		goto i
	}
	ag = Fn9798(m, 152)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	if ag == 0 {
		k = l
		goto a
	}
	a6 = Fn13323(m, ag)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	return a6
g:
	e = Fn9798(m, 152)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	if e == 0 {
		k = l
		goto a
	}
	z = 0
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 8))) = s
	aY = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(e+aY)), 0, 8))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 4))) = 4
	ad = 15060140
	*I(p.Add(a, v(u(e))+44)) = ad
	*B(p.Add(a, v(u(e))+40)) = b(z)
	*I(p.Add(a, v(u(e))+36)) = z
	*I(p.Add(a, v(u(e))+32)) = ad
	*I(p.Add(a, v(u(e))+28)) = z
	*J(p.Add(a, v(u(e))+20)) = s
	*I(p.Add(a, u(e))) = 9948048
	aZ = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 98, 1))) = b(aZ)
	*H(p.Add(a, v(u(e))+96)) = h(z)
	*J(p.Add(a, v(u(e))+88)) = 4294967295
	*J(p.Add(a, v(u(e))+80)) = s
	N = 1
	*B(p.Add(a, v(u(e))+76)) = b(N)
	*J(p.Add(a, v(u(e))+68)) = s
	*B(p.Add(a, v(u(e))+64)) = b(N)
	*J(p.Add(a, v(u(e))+56)) = s
	a0 = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if a0&4096 != 0 {
		goto j
	}
	ae = 3
k:
	*I(p.Add(a, v(u(e))+52)) = ae
	am = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e+104)), 0, 8))) = am
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 99, 8))) = am
	a1 = m.G1
	af = *I(p.Add(a, base.MemoryEA(m, v(u(a1+384)), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 8, 4)))
	*I(p.Add(a, v(u(e))+20)) = a2
	*I(p.Add(a, v(u(af))+8)) = e
	O = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 140, 1))) = b(O)
	*I(p.Add(a, v(u(e))+136)) = O
	an = 0
	*J(p.Add(a, v(u(e))+128)) = an
	*I(p.Add(a, v(u(e))+120)) = O
	*J(p.Add(a, v(u(e))+112)) = an
	a3 = 257
	*H(p.Add(a, v(u(e))+105)) = h(a3)
	a4 = 1
	*B(p.Add(a, v(u(e))+103)) = b(a4)
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 144, 8))) = 8589934592
	*I(p.Add(a, u(e))) = 9934508
	k = e
	goto a
d:
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))))
	if 19 < u(L) {
		goto c
	}
	if i(1)<<(uint(L)%32)&949376 == 0 {
		goto c
	}
	ac = Fn9798(m, 184)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	if ac == 0 {
		k = l
		goto a
	}
	aU = i(*B(p.Add(a, v(u(l0))+98)))
	f = Fn12990(m, ac)
	a = m.M
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 140, 1))) = b(n)
	*I(p.Add(a, v(u(f))+136)) = n
	A = 0
	*J(p.Add(a, v(u(f))+128)) = A
	*I(p.Add(a, v(u(f))+120)) = n
	*J(p.Add(a, v(u(f))+112)) = A
	aV = 257
	*H(p.Add(a, v(u(f))+105)) = h(aV)
	aW = 1
	*B(p.Add(a, v(u(f))+103)) = b(aW)
	*B(p.Add(a, v(u(f))+98)) = b(aU)
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 176, 1))) = b(n)
	*J(p.Add(a, v(u(f))+168)) = A
	*B(p.Add(a, v(u(f))+160)) = b(n)
	*I(p.Add(a, v(u(f))+156)) = n
	*I(p.Add(a, v(u(f))+152)) = 15060140
	*J(p.Add(a, v(u(f))+144)) = A
	*I(p.Add(a, u(f))) = 9945336
	*I(p.Add(a, v(u(f))+88)) = n
	return f
h:
	ab = Fn9798(m, 200)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	if ab == 0 {
		k = l
		goto a
	}
	g = Fn12990(m, ab)
	a = m.M
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 140, 1))) = b(t)
	*I(p.Add(a, v(u(g))+136)) = t
	al = 0
	*J(p.Add(a, v(u(g))+128)) = al
	*I(p.Add(a, v(u(g))+120)) = t
	*J(p.Add(a, v(u(g))+112)) = al
	aQ = 257
	*H(p.Add(a, v(u(g))+105)) = h(aQ)
	aR = 1
	*B(p.Add(a, v(u(g))+103)) = b(aR)
	aS = 246
	*B(p.Add(a, v(u(g))+98)) = b(aS)
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 164, 4))) = t
	*I(p.Add(a, v(u(g))+152)) = 9
	*I(p.Add(a, u(g))) = 9944648
	*B(p.Add(a, v(u(g))+156)) = b(t)
	*J(p.Add(a, v(u(g))+144)) = 1
	*I(p.Add(a, v(u(g))+160)) = g + 164
	return g
e:
	d = Fn9798(m, 152)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	if d == 0 {
		k = l
		goto a
	}
	y = 0
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 8))) = r
	aH = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(d+aH)), 0, 8))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4))) = 4
	Y = 15060140
	*I(p.Add(a, v(u(d))+44)) = Y
	*B(p.Add(a, v(u(d))+40)) = b(y)
	*I(p.Add(a, v(u(d))+36)) = y
	*I(p.Add(a, v(u(d))+32)) = Y
	*I(p.Add(a, v(u(d))+28)) = y
	*J(p.Add(a, v(u(d))+20)) = r
	*I(p.Add(a, u(d))) = 9948048
	aI = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 98, 1))) = b(aI)
	*H(p.Add(a, v(u(d))+96)) = h(y)
	*J(p.Add(a, v(u(d))+88)) = 4294967295
	*J(p.Add(a, v(u(d))+80)) = r
	G = 1
	*B(p.Add(a, v(u(d))+76)) = b(G)
	*J(p.Add(a, v(u(d))+68)) = r
	*B(p.Add(a, v(u(d))+64)) = b(G)
	*J(p.Add(a, v(u(d))+56)) = r
	aJ = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if aJ&4096 != 0 {
		goto l
	}
	Z = 3
m:
	*I(p.Add(a, v(u(d))+52)) = Z
	ak = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+104)), 0, 8))) = ak
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 99, 8))) = ak
	aK = m.G1
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(aK+384)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 4)))
	*I(p.Add(a, v(u(d))+20)) = aL
	*I(p.Add(a, v(u(aa))+8)) = d
	K = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 140, 1))) = b(K)
	*I(p.Add(a, v(u(d))+136)) = K
	R = 0
	*J(p.Add(a, v(u(d))+128)) = R
	*I(p.Add(a, v(u(d))+120)) = K
	*J(p.Add(a, v(u(d))+112)) = R
	aM = 257
	*H(p.Add(a, v(u(d))+105)) = h(aM)
	aN = 1
	*B(p.Add(a, v(u(d))+103)) = b(aN)
	aO = 5
	*B(p.Add(a, v(u(d))+98)) = b(aO)
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 8))) = R
	*I(p.Add(a, u(d))) = 9943960
	return d
f:
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))))
	c = Fn9798(m, 152)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	if ao != 16 {
		goto n
	}
	if c == 0 {
		k = l
		goto a
	}
	aq = i(*B(p.Add(a, v(u(l0))+98)))
	w = 0
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = o
	ar = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(c+ar)), 0, 8))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	S = 15060140
	*I(p.Add(a, v(u(c))+44)) = S
	*B(p.Add(a, v(u(c))+40)) = b(w)
	*I(p.Add(a, v(u(c))+36)) = w
	*I(p.Add(a, v(u(c))+32)) = S
	*I(p.Add(a, v(u(c))+28)) = w
	*J(p.Add(a, v(u(c))+20)) = o
	*I(p.Add(a, u(c))) = 9948048
	as = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(as)
	*H(p.Add(a, v(u(c))+96)) = h(w)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = o
	C = 1
	*B(p.Add(a, v(u(c))+76)) = b(C)
	*J(p.Add(a, v(u(c))+68)) = o
	*B(p.Add(a, v(u(c))+64)) = b(C)
	*J(p.Add(a, v(u(c))+56)) = o
	at = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if at&4096 != 0 {
		goto o
	}
	T = 3
p:
	*I(p.Add(a, v(u(c))+52)) = T
	ai = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = ai
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = ai
	au = m.G1
	U = *I(p.Add(a, base.MemoryEA(m, v(u(au+384)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4)))
	*I(p.Add(a, v(u(c))+20)) = av
	*I(p.Add(a, v(u(U))+8)) = c
	D = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 1))) = b(D)
	*I(p.Add(a, v(u(c))+136)) = D
	P = 0
	*J(p.Add(a, v(u(c))+128)) = P
	*I(p.Add(a, v(u(c))+120)) = D
	*J(p.Add(a, v(u(c))+112)) = P
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = P
	aw = 257
	*H(p.Add(a, v(u(c))+105)) = h(aw)
	ax = 1
	*B(p.Add(a, v(u(c))+103)) = b(ax)
	*B(p.Add(a, v(u(c))+98)) = b(aq)
	*I(p.Add(a, u(c))) = 9933688
	return c
b:
	return 0
n:
	if c == 0 {
		k = l
		goto a
	}
	ay = i(*B(p.Add(a, v(u(l0))+98)))
	x = 0
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = q
	az = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(c+az)), 0, 8))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	V = 15060140
	*I(p.Add(a, v(u(c))+44)) = V
	*B(p.Add(a, v(u(c))+40)) = b(x)
	*I(p.Add(a, v(u(c))+36)) = x
	*I(p.Add(a, v(u(c))+32)) = V
	*I(p.Add(a, v(u(c))+28)) = x
	*J(p.Add(a, v(u(c))+20)) = q
	*I(p.Add(a, u(c))) = 9948048
	aA = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(aA)
	*H(p.Add(a, v(u(c))+96)) = h(x)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = q
	E = 1
	*B(p.Add(a, v(u(c))+76)) = b(E)
	*J(p.Add(a, v(u(c))+68)) = q
	*B(p.Add(a, v(u(c))+64)) = b(E)
	*J(p.Add(a, v(u(c))+56)) = q
	aB = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if aB&4096 != 0 {
		goto q
	}
	W = 3
r:
	*I(p.Add(a, v(u(c))+52)) = W
	aj = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = aj
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = aj
	aC = m.G1
	X = *I(p.Add(a, base.MemoryEA(m, v(u(aC+384)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4)))
	*I(p.Add(a, v(u(c))+20)) = aD
	*I(p.Add(a, v(u(X))+8)) = c
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 1))) = b(F)
	*I(p.Add(a, v(u(c))+136)) = F
	Q = 0
	*J(p.Add(a, v(u(c))+128)) = Q
	*I(p.Add(a, v(u(c))+120)) = F
	*J(p.Add(a, v(u(c))+112)) = Q
	aE = 257
	*H(p.Add(a, v(u(c))+105)) = h(aE)
	aF = 1
	*B(p.Add(a, v(u(c))+103)) = b(aF)
	*B(p.Add(a, v(u(c))+98)) = b(ay)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = Q
	*I(p.Add(a, u(c))) = 9943272
	return c
o:
	T = C
	goto p
q:
	W = E
	goto r
l:
	Z = G
	goto m
j:
	ae = N
	goto k
i:
	ah = Fn9798(m, 256)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	if ah == 0 {
		k = l
		goto a
	}
	a9 = Fn13390(m, ah, l0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	return a9
}
func Fn13373(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var K, o, c, L, d, l, t, N, A, O, e, w, q, P, C, D i
	var Q, E, h, j, R, F, x, r, S, T, G, f, y, U, n, V i
	var W, g, H, X, J, k, z, s, Y i
	K = base.B2i32(l1 == l0)
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))) = b(K)
	if l1 == l0 {
		goto a
	}
	o = l1
d:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))))
	if L != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(c))+8))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if c != l {
		goto e
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if t == 0 {
		goto b
	}
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 1))))
	if N != 0 {
		goto b
	}
	A = 1
	*B(p.Add(a, v(u(c))+12)) = b(A)
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(base.B2i32(d == l0))
	*B(p.Add(a, v(u(t))+12)) = b(A)
f:
	if d != l0 {
		o = d
		goto d
	}
a:
	return
g:
	f = *I(p.Add(a, u(c)))
	if o == f {
		goto h
	}
	g = d
	H = c
i:
	X = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))) = b(X)
	J = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))) = b(J)
	k = *I(p.Add(a, v(u(g))+4))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, v(u(g))+4)) = z
	if z == J {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4))) = g
j:
	s = *I(p.Add(a, v(u(g))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4))) = s
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if g != Y {
		goto k
	}
	*I(p.Add(a, u(s))) = k
l:
	*I(p.Add(a, v(u(g))+8)) = k
	*I(p.Add(a, u(k))) = g
	goto a
c:
	goto g
e:
	if l == 0 {
		goto c
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	if T != 0 {
		goto c
	}
	G = 1
	*B(p.Add(a, v(u(c))+12)) = b(G)
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(base.B2i32(d == l0))
	*B(p.Add(a, v(u(l))+12)) = b(G)
	goto f
b:
	O = *I(p.Add(a, u(c)))
	if o != O {
		goto m
	}
	E = c
	h = d
	j = l
n:
	R = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 1))) = b(R)
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))) = b(F)
	x = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	*I(p.Add(a, u(h))) = x
	if x == F {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4))) = h
o:
	r = *I(p.Add(a, v(u(h))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4))) = r
	S = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if h != S {
		goto p
	}
	*I(p.Add(a, u(r))) = j
q:
	*I(p.Add(a, v(u(h))+8)) = j
	*I(p.Add(a, v(u(j))+4)) = h
	return
m:
	e = *I(p.Add(a, v(u(c))+4))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = w
	if w != 0 {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = d
	C = d
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = e
t:
	*I(p.Add(a, v(u(c))+8)) = e
	*I(p.Add(a, u(e))) = c
	D = *I(p.Add(a, v(u(e))+8))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	E = e
	h = D
	j = Q
	goto n
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4))) = e
	goto t
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4))) = c
	q = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = q
	P = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if c != P {
		goto u
	}
	C = q
	goto s
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = j
	goto q
h:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	*I(p.Add(a, u(c))) = y
	if y == 0 {
		n = d
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4))) = c
	U = *I(p.Add(a, v(u(c))+8))
	n = U
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = n
	V = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if c != V {
		goto w
	}
	*I(p.Add(a, u(n))) = f
x:
	*I(p.Add(a, v(u(c))+8)) = f
	*I(p.Add(a, v(u(f))+4)) = c
	W = *I(p.Add(a, v(u(f))+8))
	g = W
	H = f
	goto i
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4))) = f
	goto x
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4))) = k
	goto l
}
func Fn13842(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, c, f, g, F, e, G, l, H, K, L, n, o, N, O, P i
	var Q, R, q, S, T, h, U, V, W, X, r, s, t, Y, Z, w i
	var aa, ab, ac, ad, ae, af, x, ag, y, ah, ai, aj, ak, al, am, an i
	var ao, ap, z, aq, k, A, ar, as, at, au, av, C, aw, D i
	var ax, ay, az j
	var aA d
	_ = ac
	E = m.G0
	c = E - 176
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 8))) = ax
	g = 0
e:
	F = *I(p.Add(a, v(u(f))+20))
	if 1 < u(F) {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c+168+g)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	if 1 < u(G+-1) {
		goto b
	}
	l = *I(p.Add(a, v(u(e))+20))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 188, 4)))
	ay = m.T0[K].(func(*base.Module, i) j)(m, l)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if ay&-2305843009213693953 != 0 {
		goto c
	}
	n = *I(p.Add(a, v(u(f))+20))
	if n != 0 {
		q = n
		goto f
	}
	o = *I(p.Add(a, v(u(e))+20))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 84, 4)))
	P = m.T0[O].(func(*base.Module, i) i)(m, o)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 2 {
		goto c
	}
	R = *I(p.Add(a, v(u(f))+20))
	q = R
f:
	if q != 1 {
		goto d
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 84, 4)))
	W = m.T0[V].(func(*base.Module, i) i)(m, h)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto d
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 98, 1))))
	if 19 < u(r) {
		goto d
	}
	if i(1)<<(uint(r)%32)&949376 == 0 {
		goto d
	}
	s = 80
	*I(p.Add(a, v(u(c))+24)) = s
	*I(p.Add(a, v(u(c))+16)) = s
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1744, 4)))
	Y = 0
	*B(p.Add(a, v(u(c))+28)) = b(Y)
	Z = *I(p.Add(a, base.MemoryEA(m, 0, 14844168, 4)))
	if t != 0 {
		goto g
	}
	w = Z
h:
	*I(p.Add(a, v(u(c))+20)) = w
	*I(p.Add(a, v(u(c))+12)) = c + 32
	aa = *I(p.Add(a, v(u(e))+20))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	ac = Fn11591(m, aa, ab, c+12, c+120)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto i
	}
	am = *I(p.Add(a, v(u(e))+20))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 106, 1))))
	ao = i(*B(p.Add(a, v(u(c))+160)))
	ap = i(*B(p.Add(a, v(u(c))+28)))
	if ap != 1 {
		goto j
	}
	z = 0
	*I(p.Add(a, v(u(c))+24)) = z
	*B(p.Add(a, v(u(c))+28)) = b(z)
	aq = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, aq)
	a = m.M
j:
	if (an|ao)&1 == 0 {
		goto b
	}
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if k != 0 {
		goto k
	}
	C = 1016807
l:
	*I(p.Add(a, u(c))) = C
	Fn52178(m, 3586, 0, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	D = 1
m:
	m.G0 = c + 176
	return D
k:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 144, 4)))
	at = m.T0[as].(func(*base.Module, i, i) i)(m, k, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	C = av
	goto l
n:
	D = 0
	goto m
b:
	A = g + 4
	if A != 8 {
		g = A
		goto e
	}
	goto n
a:
	return 0
d:
	y = *I(p.Add(a, v(u(e))+20))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 128, 4)))
	aA = m.T0[ai].(func(*base.Module, i) d)(m, y)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if base.F64_lt(aA, d(0)) != 0 {
		goto c
	}
	ak = *I(p.Add(a, v(u(e))+20))
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 106, 1))))
	if al != 0 {
		goto c
	}
	goto b
g:
	w = t
	goto h
i:
	ae = i(m.ExcTag)
	az = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if af != 1 {
		goto o
	}
	x = 0
	*I(p.Add(a, v(u(c))+24)) = x
	*B(p.Add(a, v(u(c))+28)) = b(x)
	ag = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, ag)
	a = m.M
o:
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(az)
		m.ExcPending = 1
	}
	goto a
}
func Fn15802(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, O, c, e, P, h, B, Q, R, x, j, b, y, z, S, C i
	var T, k, l, n, D, U, o, E, d, q, r, s, V, g, t, W i
	var X, Y, Z, aa, w, A, G, H, J, K, ab, ac, L, ad, ae i
	var af f
	if l1 == 1 {
		c = 2
		goto c
	}
	if l1&(l1+-1) != 0 {
		goto h
	}
	c = l1
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(e) < u(c) {
		b = c
		goto i
	}
	if u(e) <= u(c) {
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	af = *F(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	h = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(P), af)))
	if u(e) < 3 {
		goto d
	}
	if 1 < u(base.I32_popcnt(e)) {
		goto d
	}
	if u(h) < 2 {
		goto j
	}
	B = i(1) << (uint(32-base.I32_clz(h+-1)) % 32)
k:
	x = B
l:
	if u(x) < u(c) {
		goto m
	}
	j = x
n:
	if u(e) <= u(j) {
		goto b
	}
	if j == 0 {
		goto o
	}
	b = j
i:
	if 1073741824 <= u(b) {
		goto p
	}
	y = b << 2
	z = Fn52206(m, y, 1040)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if z == 0 {
		goto q
	}
	C = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = z
	if C == 0 {
		k = z
		goto r
	}
	Fn9058(m, C)
	a = m.M
	T = *I(p.Add(a, u(l0)))
	k = T
r:
	*I(p.Add(a, v(u(l0))+4)) = b
	if y == 0 {
		goto s
	}
	base.MemoryFill(m, k, i(0), y)
s:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if l == 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	D = base.I32_popcnt(b)
	if 1 < u(D) {
		goto t
	}
	o = n & (b + -1)
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(k+o<<2)), 0, 4))) = l0 + 12
	E = *I(p.Add(a, u(l)))
	if E == 0 {
		goto b
	}
	d = E
	q = l
	r = o
u:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if 1 < u(D) {
		goto v
	}
	g = s & (b + -1)
f:
	if g != r {
		goto w
	}
	w = d
	A = r
g:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if G != 0 {
		d = G
		q = w
		r = A
		goto u
	}
b:
	return
h:
	N = Fn7927(m, l1)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		c = N
		goto c
	}
a:
	return
q:
	L = Fn9036(m, 4)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = 9706628
	Fn9040(m, L, 9706744, 3542)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	K = Fn9036(m, 4)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = 9706628
	Fn9040(m, K, 9706744, 3542)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	H = *I(p.Add(a, u(l0)))
	J = 0
	*I(p.Add(a, u(l0))) = J
	if H == J {
		goto x
	}
	Fn9058(m, H)
	a = m.M
x:
	*I(p.Add(a, v(u(l0))+4)) = 0
	goto b
d:
	Q = Fn7927(m, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	x = Q
	goto l
j:
	B = h
	goto k
m:
	j = c
	goto n
t:
	if u(n) < u(b) {
		o = n
		goto e
	}
	U = base.I32_rem_u_s(n, b)
	o = U
	goto e
v:
	if u(s) < u(b) {
		g = s
		goto f
	}
	V = base.I32_rem_u_s(s, b)
	g = V
	goto f
w:
	t = k + g<<2
	W = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if W == 0 {
		*I(p.Add(a, u(t))) = q
		w = d
		A = g
		goto g
	}
	X = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = X
	Y = *I(p.Add(a, u(t)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	*I(p.Add(a, u(d))) = Z
	aa = *I(p.Add(a, u(t)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = d
	w = q
	A = r
	goto g
}
func Fn15822(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, O, c, e, P, h, B, Q, R, x, j, b, y, z, S, C i
	var T, k, l, n, D, U, o, E, d, q, r, s, V, g, t, W i
	var X, Y, Z, aa, w, A, G, H, J, K, ab, ac, L, ad, ae i
	var af f
	if l1 == 1 {
		c = 2
		goto c
	}
	if l1&(l1+-1) != 0 {
		goto h
	}
	c = l1
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(e) < u(c) {
		b = c
		goto i
	}
	if u(e) <= u(c) {
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	af = *F(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	h = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(P), af)))
	if u(e) < 3 {
		goto d
	}
	if 1 < u(base.I32_popcnt(e)) {
		goto d
	}
	if u(h) < 2 {
		goto j
	}
	B = i(1) << (uint(32-base.I32_clz(h+-1)) % 32)
k:
	x = B
l:
	if u(x) < u(c) {
		goto m
	}
	j = x
n:
	if u(e) <= u(j) {
		goto b
	}
	if j == 0 {
		goto o
	}
	b = j
i:
	if 1073741824 <= u(b) {
		goto p
	}
	y = b << 2
	z = Fn52206(m, y, 1040)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if z == 0 {
		goto q
	}
	C = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = z
	if C == 0 {
		k = z
		goto r
	}
	Fn9058(m, C)
	a = m.M
	T = *I(p.Add(a, u(l0)))
	k = T
r:
	*I(p.Add(a, v(u(l0))+4)) = b
	if y == 0 {
		goto s
	}
	base.MemoryFill(m, k, i(0), y)
s:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if l == 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	D = base.I32_popcnt(b)
	if 1 < u(D) {
		goto t
	}
	o = n & (b + -1)
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(k+o<<2)), 0, 4))) = l0 + 12
	E = *I(p.Add(a, u(l)))
	if E == 0 {
		goto b
	}
	d = E
	q = l
	r = o
u:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if 1 < u(D) {
		goto v
	}
	g = s & (b + -1)
f:
	if g != r {
		goto w
	}
	w = d
	A = r
g:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if G != 0 {
		d = G
		q = w
		r = A
		goto u
	}
b:
	return
h:
	N = Fn7927(m, l1)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		c = N
		goto c
	}
a:
	return
q:
	L = Fn9036(m, 4)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = 9706628
	Fn9040(m, L, 9706744, 3542)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	K = Fn9036(m, 4)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = 9706628
	Fn9040(m, K, 9706744, 3542)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	H = *I(p.Add(a, u(l0)))
	J = 0
	*I(p.Add(a, u(l0))) = J
	if H == J {
		goto x
	}
	Fn9058(m, H)
	a = m.M
x:
	*I(p.Add(a, v(u(l0))+4)) = 0
	goto b
d:
	Q = Fn7927(m, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	x = Q
	goto l
j:
	B = h
	goto k
m:
	j = c
	goto n
t:
	if u(n) < u(b) {
		o = n
		goto e
	}
	U = base.I32_rem_u_s(n, b)
	o = U
	goto e
v:
	if u(s) < u(b) {
		g = s
		goto f
	}
	V = base.I32_rem_u_s(s, b)
	g = V
	goto f
w:
	t = k + g<<2
	W = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if W == 0 {
		*I(p.Add(a, u(t))) = q
		w = d
		A = g
		goto g
	}
	X = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = X
	Y = *I(p.Add(a, u(t)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	*I(p.Add(a, u(d))) = Z
	aa = *I(p.Add(a, u(t)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = d
	w = q
	A = r
	goto g
}
func Fn16128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, c, f, y, z, A, o, C, D, E, F, h, G, q, H, l i
	var J, K, d, L, e, N, b, O, r, P, Q, R, T, V, W, X i
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an i
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, s, t, aA, aB i
	var aC, aD, aE, aF, aG, n, aH, aI, aJ, w, aK, g i
	var aL, aM, aN j
	x = m.G0
	c = x - 64
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4260, 4)))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6321, 1))))
	if y != 0 {
		goto e
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	A = Fn9471(m, z, l2)
	a = m.M
	if A != 0 {
		goto h
	}
	o = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 112, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 32, 4)))
	E = m.T0[D].(func(*base.Module, i, i, i) i)(m, o, l1, f+564)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto e
	}
h:
	h = 1
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 832, 1))))
	if G != h {
		goto i
	}
	q = 0
	Fn52178(m, 1820, q, q)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = h
b:
	m.G0 = c + 64
	return g
c:
	g = 1
	goto b
e:
	if l3 == 0 {
		goto d
	}
	s = 0
	t = 1
	aA = Fn15060(m, l0, 4, 9968156, s, s, t, t)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		goto d
	}
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 827, 1))))
	if aC&2 != 0 {
		goto d
	}
	Fn15659(m, c+28, f, 859569, 26)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if aE != 0 {
		goto d
	}
	*I(p.Add(a, u(c))) = 859554
	Fn52178(m, 1227, 0, c)
	a = m.M
	aF = m.ExcPending
	if aF == 0 {
		goto c
	}
a:
	return 0
i:
	l = 0
	J = Fn15060(m, l0, 4, 9968156, l, l, 1, l)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		g = h
		goto b
	}
	d = Fn9646(m, c+16, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	e = Fn9646(m, c+4, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto f
	}
	b = Fn15510(m, c+28, d, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto g
	}
	r = 1
	P = Fn15662(m, f, b, 17821784, 0, r, r)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto j
	}
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < al {
		goto k
	}
	am = *I(p.Add(a, v(u(b))+24))
	an = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, am, an&2147483647)
	a = m.M
k:
	ao = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < ao {
		goto l
	}
	ap = *I(p.Add(a, v(u(b))+12))
	aq = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, ap, aq&2147483647)
	a = m.M
l:
	ar = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < ar {
		goto m
	}
	as = *I(p.Add(a, u(b)))
	at = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, as, at&2147483647)
	a = m.M
m:
	au = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < au {
		goto n
	}
	av = *I(p.Add(a, u(e)))
	aw = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, av, aw&2147483647)
	a = m.M
n:
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < ax {
		goto o
	}
	ay = *I(p.Add(a, u(d)))
	az = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, ay, az&2147483647)
	a = m.M
o:
	if P != 0 {
		goto c
	}
	goto e
f:
	ah = i(m.ExcTag)
	aN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < ai {
		goto p
	}
	aj = *I(p.Add(a, u(d)))
	ak = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, aj, ak&2147483647)
	a = m.M
p:
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(aN)
		m.ExcPending = 1
	}
	goto a
g:
	ad = i(m.ExcTag)
	aM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < ae {
		goto q
	}
	af = *I(p.Add(a, u(e)))
	ag = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, af, ag&2147483647)
	a = m.M
q:
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(aM)
		m.ExcPending = 1
	}
	goto f
j:
	R = i(m.ExcTag)
	aL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < T {
		goto r
	}
	V = *I(p.Add(a, v(u(b))+24))
	W = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, V, W&2147483647)
	a = m.M
r:
	X = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < X {
		goto s
	}
	Y = *I(p.Add(a, v(u(b))+12))
	Z = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, Y, Z&2147483647)
	a = m.M
s:
	aa = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < aa {
		goto t
	}
	ab = *I(p.Add(a, u(b)))
	ac = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, ab, ac&2147483647)
	a = m.M
t:
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(aL)
		m.ExcPending = 1
	}
	goto g
d:
	aG = i(*B(p.Add(a, v(u(l0))+v(k[15]))))
	if aG != 0 {
		g = 0
		goto b
	}
	n = 0
	aH = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(17703604), 4)))))
	if aH != 1 {
		g = n
		goto b
	}
	aI = *I(p.Add(a, v(u(l0))+v(k[16])))
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aI)), 100, 1))))
	if aJ != 0 {
		g = n
		goto b
	}
	w = 0
	Fn52178(m, 1131, w, w)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn16464(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, q, f, l, r, c, s, t, w, x, y, z, A, n, C, D i
	var o, E, F, G i
	var g, e, d, K j
	_, _ = w, F
	k = 0
	q = m.G0
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = g
	*I(p.Add(a, v(u(l0))+8)) = k
	*H(p.Add(a, v(u(l0))+4)) = h(k)
	*I(p.Add(a, u(l0))) = l1
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 344, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 4))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+350)), 0, 8))) = g
	base.MemoryFill(m, l0+360, i(0), i(48))
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 480, 8))) = e
	*I(p.Add(a, v(u(l0))+452)) = l2
	f = 0
	*B(p.Add(a, v(u(l0))+448)) = b(f)
	*I(p.Add(a, v(u(l0))+444)) = f
	l = 15060140
	*I(p.Add(a, v(u(l0))+440)) = l
	*J(p.Add(a, v(u(l0))+432)) = e
	r = 1
	*B(p.Add(a, v(u(l0))+428)) = b(r)
	*J(p.Add(a, v(u(l0))+420)) = e
	*B(p.Add(a, v(u(l0))+416)) = b(f)
	*I(p.Add(a, v(u(l0))+412)) = f
	*I(p.Add(a, v(u(l0))+408)) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+488)), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+496)), 0, 4))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 808, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+814)), 0, 8))) = e
	base.MemoryFill(m, l0+920, i(0), i(52))
	base.MemoryFill(m, l0+824, i(0), i(72))
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+472)), 0, 4))) = c
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+464)), 0, 8))) = d
	*J(p.Add(a, v(u(l0))+456)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1016, 4))) = c
	*B(p.Add(a, v(u(l0))+980)) = b(c)
	*J(p.Add(a, v(u(l0))+972)) = 4294967295
	*J(p.Add(a, v(u(l0))+984)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+992)), 0, 8))) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+1000)), 0, 1))) = b(c)
	*J(p.Add(a, v(u(l0))+1004)) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+1012)), 0, 1))) = b(c)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1052, 4))) = c
	*J(p.Add(a, v(u(l0))+1044)) = d
	*I(p.Add(a, v(u(l0))+1040)) = l2
	*J(p.Add(a, v(u(l0))+1028)) = d
	*B(p.Add(a, v(u(l0))+1024)) = b(c)
	Fn16561(m, l0+1040, 128)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return l0
	}
	t = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = q
	w = Fn18643(m, l0+480)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 460, 4)))
	if y == 0 {
		goto b
	}
	Fn14374(m, l0+452, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	A = i(*B(p.Add(a, v(u(l0))+448)))
	if A != 1 {
		goto c
	}
	n = 0
	*I(p.Add(a, v(u(l0))+444)) = n
	*B(p.Add(a, v(u(l0))+448)) = b(n)
	C = *I(p.Add(a, v(u(l0))+432))
	Fn9058(m, C)
	a = m.M
	*J(p.Add(a, v(u(l0))+432)) = 0
c:
	D = i(*B(p.Add(a, v(u(l0))+416)))
	if D != 1 {
		goto d
	}
	o = 0
	*I(p.Add(a, v(u(l0))+412)) = o
	*B(p.Add(a, v(u(l0))+416)) = b(o)
	E = *I(p.Add(a, v(u(l0))+400))
	Fn9058(m, E)
	a = m.M
	*J(p.Add(a, v(u(l0))+400)) = 0
d:
	F = Fn13942(m, l0+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
a:
	return 0
}
func Fn17386(m *base.Module, l0 int32) int64 {
	a := m.M
	var e, r, c, h, s, k, t, w, x, l, y, z, A, C, D, E i
	var F, G, H, J, K, L, n, N, O, P, o, Q, R, S, T, V i
	var W, X, Y, f, Z, aa, ab, ac, ad, ae, g, af, ag, ah i
	var ai, aj, ak, q, al, am, d j
	_ = A
	e = 0
	r = m.G0
	c = r - 144
	m.G0 = c
	h = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 1))) = b(h)
	*B(p.Add(a, v(u(c))+116)) = b(h)
	*I(p.Add(a, v(u(c))+112)) = e
	*B(p.Add(a, v(u(c))+28)) = b(e)
	*I(p.Add(a, v(u(c))+24)) = 80
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*I(p.Add(a, v(u(c))+12)) = c + 29
	*I(p.Add(a, v(u(c))+16)) = e
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	k = Fn17311(m, s, 0, c+12, 427482, c+112)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto g
	}
	if k == 0 {
		goto h
	}
	K = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(K)
h:
	L = i(*B(p.Add(a, v(u(c))+28)))
	if L != 1 {
		goto i
	}
	n = 0
	*I(p.Add(a, v(u(c))+24)) = n
	*B(p.Add(a, v(u(c))+28)) = b(n)
	N = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, N)
	a = m.M
i:
	q = 0
	if k != 0 {
		d = q
		goto b
	}
	O = *I(p.Add(a, v(u(l0))+116))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(o)
	if o != 0 {
		d = q
		goto b
	}
	*I(p.Add(a, v(u(c))+12)) = 10839184
	Q = m.G1
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+384)), 0, 4)))
	*I(p.Add(a, v(u(c))+16)) = R
	S = i(*B(p.Add(a, v(u(c))+136)))
	if S == 1 {
		goto e
	}
	T = Fn28809(m, c+112, c+12, c+8)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if T != 0 {
		goto j
	}
	am = j(*U(p.Add(a, v(u(c))+8)))
	d = am
b:
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 1))))
	if ad != 1 {
		goto c
	}
	ae = i(*B(p.Add(a, v(u(c))+116)))
	if ae&1 != 0 {
		goto c
	}
	g = *I(p.Add(a, v(u(c))+112))
	if g == 0 {
		goto c
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	m.T0[ag].(func(*base.Module, i))(m, g)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto f
	}
c:
	m.G0 = c + 144
	return d
e:
	d = 0
	goto b
a:
	W = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 1))))
	if X != 1 {
		goto d
	}
	Y = i(*B(p.Add(a, v(u(c))+116)))
	if Y&1 != 0 {
		goto d
	}
	f = *I(p.Add(a, v(u(c))+112))
	if f == 0 {
		goto d
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	m.T0[aa].(func(*base.Module, i))(m, f)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto f
	}
d:
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
f:
	return 0
g:
	w = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if x != 1 {
		goto k
	}
	l = 0
	*I(p.Add(a, v(u(c))+24)) = l
	*B(p.Add(a, v(u(c))+28)) = b(l)
	y = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, y)
	a = m.M
k:
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(ai)
		m.ExcPending = 1
	}
	z = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	if z != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = c
	A = Fn9042(m, i(aj))
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn25232(m, 427482)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto l
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(H)
	Fn9043(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	d = 0
	goto b
l:
	E = i(m.ExcTag)
	ak = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		{
			m.ExcTag = u(E)
			m.ExcVals[0] = v(ak)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ac = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(ac)
	goto e
}
func Fn19102(m *base.Module, l0 int32) int32 {
	a := m.M
	var G, c, h, H, K, d, L, k, l, N, O, n, P, Q, R, S i
	var T, o, U, V, q, W, r, s, X, Y, Z, t, w, x, y, z i
	var f, aa, A, ab, ac, ad, ae, af, ag, ah, C, ai, aj, ak, D, al i
	var e, am, E, an, g, ao, F, ap i
	var aq, ar j
	G = m.G0
	c = G - 48
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 536, 4)))
	d = m.T0[K].(func(*base.Module, i, i) i)(m, h, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))) = b(k)
	*I(p.Add(a, v(u(c))+40)) = k
	*I(p.Add(a, v(u(c))+36)) = 15060140
	*J(p.Add(a, v(u(c))+28)) = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 144, 4)))
	n = m.T0[O].(func(*base.Module, i, i) i)(m, l, c+28)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	Q = m.G1
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+384)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8964, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 72, 4)))
	if T == 3 {
		g = 0
		goto d
	}
	o = 0
	*B(p.Add(a, v(u(c))+24)) = b(o)
	*I(p.Add(a, v(u(c))+20)) = o
	*I(p.Add(a, v(u(c))+16)) = 15060140
	*J(p.Add(a, v(u(c))+8)) = 0
	U = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 144, 4)))
	q = m.T0[V].(func(*base.Module, i, i) i)(m, d, c+8)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+28))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 106, 1))))
	if s != 0 {
		goto g
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 106, 1))))
	if X != 1 {
		goto h
	}
g:
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 41, 1))))
	if Y != 0 {
		t = s
		goto i
	}
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 106, 1))))
	t = Z
i:
	e = t ^ 1
e:
	am = i(*B(p.Add(a, v(u(c))+24)))
	if am != 1 {
		g = e
		goto d
	}
	E = 0
	*I(p.Add(a, v(u(c))+20)) = E
	*B(p.Add(a, v(u(c))+24)) = b(E)
	an = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, an)
	a = m.M
	g = e
d:
	ao = i(*B(p.Add(a, v(u(c))+44)))
	if ao != 1 {
		goto j
	}
	F = 0
	*I(p.Add(a, v(u(c))+40)) = F
	*B(p.Add(a, v(u(c))+44)) = b(F)
	ap = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, ap)
	a = m.M
j:
	m.G0 = c + 48
	return g & 1
b:
	return 0
f:
	e = i(u(ae) >> 31)
	goto e
c:
	aj = i(m.ExcTag)
	ar = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))))
	if ak != 1 {
		goto k
	}
	D = 0
	*I(p.Add(a, v(u(c))+40)) = D
	*B(p.Add(a, v(u(c))+44)) = b(D)
	al = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, al)
	a = m.M
k:
	{
		m.ExcTag = u(aj)
		m.ExcVals[0] = v(ar)
		m.ExcPending = 1
	}
	goto b
a:
	ag = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))))
	if ah != 1 {
		goto l
	}
	C = 0
	*I(p.Add(a, v(u(c))+20)) = C
	*B(p.Add(a, v(u(c))+24)) = b(C)
	ai = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, ai)
	a = m.M
	*J(p.Add(a, v(u(c))+8)) = 0
l:
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	goto c
h:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	x = *I(p.Add(a, u(q)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	z = *I(p.Add(a, u(n)))
	f = *I(p.Add(a, v(u(r))+44))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 112, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 4)))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))))
	if ab != 1 {
		goto m
	}
	ac = m.T0[A].(func(*base.Module, i, i, i, i, i) i)(m, f, z, y, x, w)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	e = base.B2i32(0 < ac)
	goto e
m:
	ae = m.T0[A].(func(*base.Module, i, i, i, i, i) i)(m, f, z, y, x, w)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn20777(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, c, d, o, f, q, r, s, t, w, x, y, z, A, C, D i
	var E, F, G, H, K, L, h, N, e, O, P, Q, g, R, T, U i
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, k, af, ag, ah, ai, aj i
	var l, ak i
	var al, am, an, ao, ap j
	_, _, _, _ = w, z, U, X
	n = m.G0
	c = n - 32
	m.G0 = c
	d = Fn9646(m, c+12, 404314)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = Fn52206(m, 20, 16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	if f == 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 9823728
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = 0
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	w = Fn9782(m, f+8, s, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto h
	}
g:
	z = Fn28845(m, l1, d, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < G {
		goto i
	}
	H = *I(p.Add(a, u(d)))
	K = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, H, K&2147483647)
	a = m.M
i:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	if L == 0 {
		goto d
	}
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(h)
	*I(p.Add(a, v(u(c))+24)) = h
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*J(p.Add(a, v(u(c))+12)) = 0
	Fn25498(m, 0, c+12, l0+44)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	e = Fn9646(m, c, 130237)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	P = *I(p.Add(a, v(u(c))+16))
	Q = *I(p.Add(a, v(u(c))+12))
	g = Fn52206(m, 20, 16)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto j
	}
	if g == 0 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 9823728
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = 0
	U = Fn9782(m, g+8, Q, P)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto l
	}
k:
	X = Fn28845(m, l1, e, g)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto e
	}
	ag = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < ag {
		goto m
	}
	ah = *I(p.Add(a, u(e)))
	ai = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, ah, ai&2147483647)
	a = m.M
m:
	aj = i(*B(p.Add(a, v(u(c))+28)))
	if aj != 1 {
		goto d
	}
	l = 0
	*I(p.Add(a, v(u(c))+24)) = l
	*B(p.Add(a, v(u(c))+28)) = b(l)
	ak = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, ak)
	a = m.M
d:
	m.G0 = c + 32
	return
a:
	return
f:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	C = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < D {
		goto n
	}
	E = *I(p.Add(a, u(d)))
	F = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, E, F&2147483647)
	a = m.M
n:
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
	goto a
h:
	y = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9058(m, f)
	a = m.M
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
	goto c
b:
	ad = i(m.ExcTag)
	ap = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if ae != 1 {
		goto o
	}
	k = 0
	*I(p.Add(a, v(u(c))+24)) = k
	*B(p.Add(a, v(u(c))+28)) = b(k)
	af = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, af)
	a = m.M
o:
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(ap)
		m.ExcPending = 1
	}
	goto a
j:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Z = i(m.ExcTag)
	ao = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aa {
		goto p
	}
	ab = *I(p.Add(a, u(e)))
	ac = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, ab, ac&2147483647)
	a = m.M
p:
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(ao)
		m.ExcPending = 1
	}
	goto b
l:
	W = i(m.ExcTag)
	an = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9058(m, g)
	a = m.M
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(an)
		m.ExcPending = 1
	}
	goto e
}
func Fn21463(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, D, c, g, h, k, l, n, E, o, F, q, G, r, s, H i
	var t, J, K, e, L, w, N, O, P, Q, R, S, T, U, x, V i
	var W, X, Y, Z, aa, ab, ac, ad, ae, y, af, ag, z, ah, f, ai i
	var A, aj, ak, C, al i
	var am j
	d = 0
	D = m.G0
	c = D - 1072
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 556, 1))) = b(d)
	g = 512
	*I(p.Add(a, v(u(c))+552)) = g
	*I(p.Add(a, v(u(c))+544)) = d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(c))+548)) = h
	*I(p.Add(a, v(u(c))+540)) = c + 557
	*B(p.Add(a, v(u(c))+24)) = b(d)
	*I(p.Add(a, v(u(c))+20)) = g
	*I(p.Add(a, v(u(c))+16)) = h
	*I(p.Add(a, v(u(c))+8)) = c + 25
	*I(p.Add(a, v(u(c))+12)) = d
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	switch k + -12 {
	case 0:
		l = 116
		goto b
	default:
		e = d
	case 4, 5:
		goto g
	}
c:
	Fn21475(m, l1, c+540, c+8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if e != 0 {
		f = 1
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 32, 4)))
	P = m.T0[O].(func(*base.Module, i) i)(m, w)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, v(u(c))+540))
	S = *I(p.Add(a, v(u(c))+544))
	T = Fn21516(m, P+68, R, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		f = 1
		goto d
	}
	x = *I(p.Add(a, v(u(l0))+20))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 32, 4)))
	X = m.T0[W].(func(*base.Module, i) i)(m, x)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *I(p.Add(a, v(u(c))+8))
	aa = *I(p.Add(a, v(u(c))+12))
	ab = Fn21516(m, X+80, Z, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	f = ab
d:
	ai = i(*B(p.Add(a, v(u(c))+24)))
	if ai != 1 {
		goto h
	}
	A = 0
	*I(p.Add(a, v(u(c))+20)) = A
	*B(p.Add(a, v(u(c))+24)) = b(A)
	aj = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, aj)
	a = m.M
h:
	ak = i(*B(p.Add(a, v(u(c))+556)))
	if ak != 1 {
		goto i
	}
	C = 0
	*I(p.Add(a, v(u(c))+552)) = C
	*B(p.Add(a, v(u(c))+556)) = b(C)
	al = *I(p.Add(a, v(u(c))+540))
	Fn9058(m, al)
	a = m.M
i:
	m.G0 = c + 1072
	return f
a:
	ad = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))))
	if ae != 1 {
		goto j
	}
	y = 0
	*I(p.Add(a, v(u(c))+20)) = y
	*B(p.Add(a, v(u(c))+24)) = b(y)
	af = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, af)
	a = m.M
j:
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 556, 1))))
	if ag != 1 {
		goto k
	}
	z = 0
	*I(p.Add(a, v(u(c))+552)) = z
	*B(p.Add(a, v(u(c))+556)) = b(z)
	ah = *I(p.Add(a, v(u(c))+540))
	Fn9058(m, ah)
	a = m.M
k:
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
	return 0
b:
	n = 64
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1+l)), 0, 4)))
	if E == n {
		e = d
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	switch F + -12 {
	case 0:
		q = 116
		goto e
	default:
		r = n
	case 4, 5:
		goto l
	}
m:
	switch k + -12 {
	case 0:
		s = 120
		goto f
	default:
		t = 0
	case 4, 5:
		goto n
	}
o:
	J = Fn21474(m, l0, r, t)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	e = J
	goto c
g:
	l = 100
	goto b
e:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(o+q)), 0, 4)))
	r = G
	goto m
l:
	q = 100
	goto e
f:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1+s)), 0, 4)))
	t = H
	goto o
n:
	s = 104
	goto f
}
func Fn21500(m *base.Module, l0 int32) int32 {
	a := m.M
	var an, c, t, ao, ap, H, aq, J, ar, K, as, at, L, au, av, N i
	var w, x, O, aw, ax, P, ay, Q, R, g, l, o, S, T, y, U i
	var q, n, az, aA, V, aB, W, aC, aD, aE, aF, aG, X, aH, Y, z i
	var Z, aa, r, ab, aI, ac, aJ, aK, A, aL, ad, aM, aN, aO, aP, aQ i
	var aR i
	var e, ae, af, h, C, D, ag, ah, ai, E, F, k, aj, ak, s d
	var f, al, am, G j
	an = m.G0
	c = an - 224
	m.G0 = c
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 32, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 52, 4)))
	H = 2
	aq = *I(p.Add(a, v(u(t))+40))
	J = aq + -1
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(ao+ap<<(uint(H)%32)+i(u(J)>>6)&67108860)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(ar+J&255<<(uint(H)%32))), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 40, 4)))
	L = m.T0[at].(func(*base.Module, i) i)(m, K)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 372, 4)))
	e = base.F64_convert_i32_u(av)
	f = base.I64_reinterpret_f64(e)
	if 4503599627370495 < f {
		goto f
	}
	if base.F64_ne(e, d(0)) != 0 {
		goto g
	}
	s = base.F64_div(d(-1), base.F64_mul(e, e))
c:
	aw = *I(p.Add(a, v(u(l0))+24))
	switch aw + -28 {
	case 0:
		g = 286153
		goto b
	default:
	case 2:
		goto h
	case 4:
		goto i
	}
	ax = *I(p.Add(a, v(u(l0))+16))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 352, 4)))
	ay = i(*B(p.Add(a, v(u(l0))+28)))
	if ay != 1 {
		goto j
	}
	if P != 0 {
		goto k
	}
	Q = 472698
l:
	g = Q
b:
	l = Fn9478(m, g)
	a = m.M
	if l == 0 {
		goto m
	}
	base.MemoryCopy(m, c+32, g, l)
m:
	o = *I(p.Add(a, v(u(l0))+32))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 36, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	if S != T {
		goto n
	}
	z = l
	Z = 0
o:
	aa = Z + z
	if u(aa) < 64 {
		A = aa
		goto p
	}
	r = z
q:
	ab = c + 32
	*I(p.Add(a, base.MemoryEA(m, v(u(ab+r)), 0, 4))) = 741223982
	aI = *I(p.Add(a, v(u(L))+372))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = aI
	ac = r + 4
	aJ = Fn9423(m, ab+ac, 60-r, 1409456, c)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	A = aJ + ac
p:
	aL = 62
	*B(p.Add(a, base.MemoryEA(m, v(u(A+(c+32)+-1)), 0, 1))) = b(aL)
	ad = *I(p.Add(a, v(u(l0))+20))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 32, 4)))
	aO = m.T0[aN].(func(*base.Module, i) i)(m, ad)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = Fn21516(m, aO+20, c+32, A)
	a = m.M
	aR = m.ExcPending
	if aR == 0 {
		m.G0 = c + 224
		return aQ
	}
a:
	return 0
e:
	s = ak
	goto c
d:
	O = x + 614242
	ae = base.F64_convert_i32_s(w + i(u(O)>>20))
	af = base.F64_mul(ae, d(0.30102999566361177))
	h = base.F64_add(base.F64_reinterpret_i64(base.I64_extend_i32_u(O&1048575+1072079006)<<32|G&4294967295), d(-1))
	C = base.F64_mul(h, base.F64_mul(h, d(0.5)))
	D = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(h, C)) & -4294967296)
	ag = d(0.4342944818781689)
	ah = base.F64_mul(D, ag)
	ai = base.F64_add(af, ah)
	E = base.F64_div(h, base.F64_add(h, d(2)))
	F = base.F64_mul(E, E)
	k = base.F64_mul(F, F)
	aj = base.F64_add(base.F64_mul(E, base.F64_add(C, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, d(0.15313837699209373)), d(0.22222198432149784))), d(0.3999999999940942))), base.F64_mul(F, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, d(0.14798198605116586)), d(0.1818357216161805))), d(0.2857142874366239))), d(0.6666666666666735)))))), base.F64_sub(base.F64_sub(h, D), C))
	ak = base.F64_add(ai, base.F64_add(base.F64_add(ah, base.F64_sub(af, ai)), base.F64_add(base.F64_mul(aj, ag), base.F64_add(base.F64_mul(ae, d(3.694239077158931e-13)), base.F64_mul(base.F64_add(aj, D), d(2.5082946711645275e-11))))))
	goto e
r:
	am = base.I64_reinterpret_f64(base.F64_mul(e, d(1.8014398509481984e+16)))
	G = am
	w = -1077
	x = base.I32_wrap_i64(j(v(am) >> 32))
	goto d
f:
	if 9218868437227405311 < v(f) {
		ak = e
		goto e
	}
	N = -1023
	al = j(v(f) >> 32)
	if al == 1072693248 {
		goto s
	}
	G = f
	w = N
	x = base.I32_wrap_i64(al)
	goto d
g:
	if -1 < f {
		goto r
	}
	s = base.F64_div(base.F64_sub(e, e), d(0))
	goto c
s:
	if base.I32_wrap_i64(f) != 0 {
		G = f
		w = N
		x = 1072693248
		goto d
	}
	s = d(0)
	goto c
i:
	g = 70901
	goto b
h:
	g = 97081
	goto b
j:
	if P != 0 {
		goto t
	}
	R = 472698
u:
	g = R
	goto b
k:
	Q = 467328
	goto l
t:
	R = 467319
	goto u
n:
	y = l
	U = 0
	q = S
v:
	n = y + U
	if 63 < u(base.I32_trunc_sat_f64_s(s)+l+1+n) {
		r = y
		goto q
	}
	az = *I(p.Add(a, v(u(o))+32))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 52, 4)))
	V = 2
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(az+aA<<(uint(V)%32)+i(u(q)>>6)&67108860)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(aB+q&255<<(uint(V)%32))), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 40, 4)))
	aE = m.T0[aD].(func(*base.Module, i) i)(m, W)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 372, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = aG
	X = Fn9423(m, c+32+n, 64-n, 1409456, c+16)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Y = q + 1
	if T != Y {
		y = n
		U = X
		q = Y
		goto v
	}
	z = n
	Z = X
	goto o
}
func Fn22174(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, O, c, e, P, h, B, Q, R, x, j, b, y, z, S, C i
	var T, k, l, n, D, U, o, E, d, q, r, s, V, g, t, W i
	var X, Y, Z, aa, w, A, G, H, J, K, ab, ac, L, ad, ae i
	var af f
	if l1 == 1 {
		c = 2
		goto c
	}
	if l1&(l1+-1) != 0 {
		goto h
	}
	c = l1
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(e) < u(c) {
		b = c
		goto i
	}
	if u(e) <= u(c) {
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	af = *F(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	h = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(P), af)))
	if u(e) < 3 {
		goto d
	}
	if 1 < u(base.I32_popcnt(e)) {
		goto d
	}
	if u(h) < 2 {
		goto j
	}
	B = i(1) << (uint(32-base.I32_clz(h+-1)) % 32)
k:
	x = B
l:
	if u(x) < u(c) {
		goto m
	}
	j = x
n:
	if u(e) <= u(j) {
		goto b
	}
	if j == 0 {
		goto o
	}
	b = j
i:
	if 1073741824 <= u(b) {
		goto p
	}
	y = b << 2
	z = Fn52206(m, y, 1040)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if z == 0 {
		goto q
	}
	C = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = z
	if C == 0 {
		k = z
		goto r
	}
	Fn9058(m, C)
	a = m.M
	T = *I(p.Add(a, u(l0)))
	k = T
r:
	*I(p.Add(a, v(u(l0))+4)) = b
	if y == 0 {
		goto s
	}
	base.MemoryFill(m, k, i(0), y)
s:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if l == 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	D = base.I32_popcnt(b)
	if 1 < u(D) {
		goto t
	}
	o = n & (b + -1)
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(k+o<<2)), 0, 4))) = l0 + 12
	E = *I(p.Add(a, u(l)))
	if E == 0 {
		goto b
	}
	d = E
	q = l
	r = o
u:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if 1 < u(D) {
		goto v
	}
	g = s & (b + -1)
f:
	if g != r {
		goto w
	}
	w = d
	A = r
g:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if G != 0 {
		d = G
		q = w
		r = A
		goto u
	}
b:
	return
h:
	N = Fn7927(m, l1)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		c = N
		goto c
	}
a:
	return
q:
	L = Fn9036(m, 4)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = 9706628
	Fn9040(m, L, 9706744, 3542)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	K = Fn9036(m, 4)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = 9706628
	Fn9040(m, K, 9706744, 3542)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	H = *I(p.Add(a, u(l0)))
	J = 0
	*I(p.Add(a, u(l0))) = J
	if H == J {
		goto x
	}
	Fn9058(m, H)
	a = m.M
x:
	*I(p.Add(a, v(u(l0))+4)) = 0
	goto b
d:
	Q = Fn7927(m, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	x = Q
	goto l
j:
	B = h
	goto k
m:
	j = c
	goto n
t:
	if u(n) < u(b) {
		o = n
		goto e
	}
	U = base.I32_rem_u_s(n, b)
	o = U
	goto e
v:
	if u(s) < u(b) {
		g = s
		goto f
	}
	V = base.I32_rem_u_s(s, b)
	g = V
	goto f
w:
	t = k + g<<2
	W = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if W == 0 {
		*I(p.Add(a, u(t))) = q
		w = d
		A = g
		goto g
	}
	X = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = X
	Y = *I(p.Add(a, u(t)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	*I(p.Add(a, u(d))) = Z
	aa = *I(p.Add(a, u(t)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = d
	w = q
	A = r
	goto g
}
func Fn22730(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, O, c, e, P, h, B, Q, R, x, j, b, y, z, S, C i
	var T, k, l, n, D, U, o, E, d, q, r, s, V, g, t, W i
	var X, Y, Z, aa, w, A, G, H, J, K, ab, ac, L, ad, ae i
	var af f
	if l1 == 1 {
		c = 2
		goto c
	}
	if l1&(l1+-1) != 0 {
		goto h
	}
	c = l1
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(e) < u(c) {
		b = c
		goto i
	}
	if u(e) <= u(c) {
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	af = *F(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	h = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(P), af)))
	if u(e) < 3 {
		goto d
	}
	if 1 < u(base.I32_popcnt(e)) {
		goto d
	}
	if u(h) < 2 {
		goto j
	}
	B = i(1) << (uint(32-base.I32_clz(h+-1)) % 32)
k:
	x = B
l:
	if u(x) < u(c) {
		goto m
	}
	j = x
n:
	if u(e) <= u(j) {
		goto b
	}
	if j == 0 {
		goto o
	}
	b = j
i:
	if 1073741824 <= u(b) {
		goto p
	}
	y = b << 2
	z = Fn52206(m, y, 1040)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if z == 0 {
		goto q
	}
	C = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = z
	if C == 0 {
		k = z
		goto r
	}
	Fn9058(m, C)
	a = m.M
	T = *I(p.Add(a, u(l0)))
	k = T
r:
	*I(p.Add(a, v(u(l0))+4)) = b
	if y == 0 {
		goto s
	}
	base.MemoryFill(m, k, i(0), y)
s:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if l == 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	D = base.I32_popcnt(b)
	if 1 < u(D) {
		goto t
	}
	o = n & (b + -1)
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(k+o<<2)), 0, 4))) = l0 + 12
	E = *I(p.Add(a, u(l)))
	if E == 0 {
		goto b
	}
	d = E
	q = l
	r = o
u:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if 1 < u(D) {
		goto v
	}
	g = s & (b + -1)
f:
	if g != r {
		goto w
	}
	w = d
	A = r
g:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if G != 0 {
		d = G
		q = w
		r = A
		goto u
	}
b:
	return
h:
	N = Fn7927(m, l1)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		c = N
		goto c
	}
a:
	return
q:
	L = Fn9036(m, 4)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = 9706628
	Fn9040(m, L, 9706744, 3542)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	K = Fn9036(m, 4)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = 9706628
	Fn9040(m, K, 9706744, 3542)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	H = *I(p.Add(a, u(l0)))
	J = 0
	*I(p.Add(a, u(l0))) = J
	if H == J {
		goto x
	}
	Fn9058(m, H)
	a = m.M
x:
	*I(p.Add(a, v(u(l0))+4)) = 0
	goto b
d:
	Q = Fn7927(m, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	x = Q
	goto l
j:
	B = h
	goto k
m:
	j = c
	goto n
t:
	if u(n) < u(b) {
		o = n
		goto e
	}
	U = base.I32_rem_u_s(n, b)
	o = U
	goto e
v:
	if u(s) < u(b) {
		g = s
		goto f
	}
	V = base.I32_rem_u_s(s, b)
	g = V
	goto f
w:
	t = k + g<<2
	W = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if W == 0 {
		*I(p.Add(a, u(t))) = q
		w = d
		A = g
		goto g
	}
	X = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = X
	Y = *I(p.Add(a, u(t)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	*I(p.Add(a, u(d))) = Z
	aa = *I(p.Add(a, u(t)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = d
	w = q
	A = r
	goto g
}
func Fn23896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var C, c, D, E, h, o, F, q, G, H, e, r, s, J, f, g i
	var t, w, x, K, L, d, N, l, O, P, Q, R, T, U, V, W i
	var y, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al i
	var am, an, ao, n, z, ap, A, aq i
	var ar, as j
	_, _, _, _ = F, H, an, ap
	C = m.G0
	c = C - 448
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 440, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 444, 4))) = l0
	if l4 != 0 {
		goto f
	}
	D = 0
	E = *I(p.Add(a, base.MemoryEA(m, 0, 17708512, 4)))
	if E == D {
		goto g
	}
	h = 18362016
	o = 0
h:
	F = Fn9546(m, h)
	a = m.M
	q = o + 1
	G = *I(p.Add(a, k[17]))
	if u(q) < u(G) {
		h = h + 56
		o = q
		goto h
	}
g:
	H = Fn9546(m, 17903192)
	a = m.M
f:
	e = 0
i:
	r = c + 32 + e
	if e == 192 {
		goto j
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+e)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(s)
	if s != 0 {
		e = e + 1
		goto i
	}
k:
	f = e + 2
	g = 0
l:
	t = c + 32 + f
	if g == 192 {
		goto m
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+g)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(t+-1)), 0, 1))) = b(w)
	x = 1
	if w != 0 {
		f = f + x
		g = g + x
		goto l
	}
n:
	L = *I(p.Add(a, base.MemoryEA(m, 0, 17902576, 4)))
	d = Fn9782(m, c+20, c+32, f)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	l = Fn23904(m, L, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto o
	}
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < U {
		goto p
	}
	V = *I(p.Add(a, u(d)))
	W = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, V, W&2147483647)
	a = m.M
p:
	if l == 0 {
		goto q
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 156, 4)))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 584, 1))))
	*I(p.Add(a, v(u(c))+16)) = c + 444
	*I(p.Add(a, v(u(c))+12)) = c + 440
	Fn23915(m, c+12, l)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto b
	}
	if X != 0 {
		goto c
	}
b:
	if l4 != 0 {
		goto d
	}
	am = 0
	an = Fn9550(m, 17903192)
	a = m.M
	ao = *I(p.Add(a, k[17]))
	if ao == am {
		goto d
	}
	n = 18362016
	z = 0
r:
	ap = Fn9550(m, n)
	a = m.M
	A = z + 1
	aq = *I(p.Add(a, k[17]))
	if u(A) < u(aq) {
		n = n + 56
		z = A
		goto r
	}
d:
	m.G0 = c + 448
	return
j:
	J = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(J)
	goto k
m:
	K = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(t+-1)), 0, 1))) = b(K)
	goto n
o:
	P = i(m.ExcTag)
	ar = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < Q {
		goto s
	}
	R = *I(p.Add(a, u(d)))
	T = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, R, T&2147483647)
	a = m.M
s:
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(ar)
		m.ExcPending = 1
	}
a:
	return
c:
	aa = *I(p.Add(a, k[18]))
	Fn23890(m, c+20, l2, l3)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = Fn23904(m, aa, c+20)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto e
	}
	Fn23915(m, c+12, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto e
	}
	aj = i(*S(p.Add(a, v(u(c))+31)))
	if -1 < aj {
		goto b
	}
	ak = *I(p.Add(a, v(u(c))+20))
	al = *I(p.Add(a, v(u(c))+28))
	Fn9018(m, ak, al&2147483647)
	a = m.M
	goto b
q:
	*I(p.Add(a, v(u(c))+16)) = c + 444
	*I(p.Add(a, v(u(c))+12)) = c + 440
	goto c
e:
	af = i(m.ExcTag)
	as = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ag = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))))
	if -1 < ag {
		goto t
	}
	ah = *I(p.Add(a, v(u(c))+20))
	ai = *I(p.Add(a, v(u(c))+28))
	Fn9018(m, ah, ai&2147483647)
	a = m.M
t:
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(as)
		m.ExcPending = 1
	}
	goto a
}
func Fn24459(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, F, d, G, H, c, K, f, L, N, O, P, Q, R, S, T i
	var s, U, V, W, X, Y, Z, aa, ab, h, ac, k, ad, ae, af, e i
	var t, ag, ah, ai, aj, g, ak, l, w, al, am, n, o, x, an, q i
	var ao, y, z, A, C, D, ap, E, aq i
	var ar j
	_ = aa
	r = 0
	F = m.G0
	d = F - 80
	m.G0 = d
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn20689(m, d+12, G, H, r, r)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = 0
	*J(p.Add(a, v(u(c))+52)) = 0
	f = 1
	*B(p.Add(a, v(u(c))+48)) = b(f)
	L = Fn24449(m, l0, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L != 0 {
		g = f
		goto c
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	P = Fn24450(m, l0, c, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if P != 0 {
		g = f
		goto c
	}
	R = *I(p.Add(a, v(u(l0))+108))
	S = Fn10068(m, R, c, l0+108)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S != 0 {
		g = f
		goto c
	}
	s = *I(p.Add(a, v(u(l0))+100))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 44, 4)))
	W = m.T0[V].(func(*base.Module, i) i)(m, s)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if W == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = 287002
	*I(p.Add(a, u(d))) = 883062
	Fn52178(m, 1221, 0, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	g = f
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 76, 4))) = c + 52
	Fn20794(m, d+76)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(c))+20))
	w = *I(p.Add(a, v(u(c))+24))
	if l == w {
		goto e
	}
	al = *I(p.Add(a, v(u(c))+16))
	am = *I(p.Add(a, v(u(c))+36))
	n = l
	o = l * 40
f:
	x = base.I32_div_u_s(n, i(25))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(al+am<<2+x<<2)), 0, 4)))
	q = an + (o - x*1000)
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(q+16)), 0, 4)))
	y = 1
	z = i(u(ao) >> (uint(y) % 32))
	*I(p.Add(a, base.MemoryEA(m, v(u(q+12)), 0, 4))) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(q+8)), 0, 4))) = z
	A = n + y
	if w != A {
		n = A
		o = o + 40
		goto f
	}
e:
	C = *I(p.Add(a, u(c)))
	D = 0
	*I(p.Add(a, u(c))) = D
	ap = *I(p.Add(a, v(u(c))+28))
	E = i(u(ap) >> 1)
	*I(p.Add(a, v(u(c))+24)) = E
	*I(p.Add(a, v(u(c))+20)) = E
	if C == D {
		goto g
	}
	Fn20692(m, c, C)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
g:
	m.G0 = d + 80
	return g
a:
	return 0
d:
	h = *I(p.Add(a, v(u(c))+8))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	k = *I(p.Add(a, v(u(h))+4))
	if u(ac-k) < 48 {
		goto h
	}
	*I(p.Add(a, v(u(h))+4)) = k + 48
	e = k
i:
	if e != 0 {
		goto j
	}
	*I(p.Add(a, v(u(l0))+80)) = 0
	g = f
	goto c
b:
	Z = i(m.ExcTag)
	ar = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	aa = Fn24451(m, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(ar)
		m.ExcPending = 1
	}
	goto a
h:
	ad = Fn52150(m, h, 48)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		e = ad
		goto i
	}
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	base.MemoryFill(m, e, i(0), i(36))
	t = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4))) = t
	*B(p.Add(a, v(u(e))+40)) = b(t)
	*I(p.Add(a, v(u(e))+36)) = 243
	*I(p.Add(a, v(u(l0))+80)) = e
	ag = *I(p.Add(a, v(u(l0))+108))
	*I(p.Add(a, u(e))) = ag
	ah = *I(p.Add(a, v(u(l0))+104))
	if ah != 1 {
		goto k
	}
	ai = 1
	*B(p.Add(a, v(u(e))+40)) = b(ai)
k:
	aj = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(e))+36)) = aj
	g = 0
	goto c
}
func Fn25274(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var r, aq, c, l, d, k, A, C, ar, D, as, at, s, au, E, av i
	var aw, ax, ay, az, aA, F, G, aB, f, aC, aD, H, n, aE, aF, aG i
	var aH, aI, K, L, N, O, aJ, P, Q, o, R, S, T, aK, U, aL i
	var V, W, X, Y, Z, aa, t, h, aM, ab, aN, g, e, aO, aP, aQ i
	var aR, aS, aT, aU, aV, aW, ac, ad, aX, w, ae, aY, af, ag, ah, aZ i
	var x, ai, a0, aj, ak, al, a1, y, am, a2, an, q, ao, a3, z i
	var ap, a4, a5 j
	_, _ = at, aD
	r = 0
	aq = m.G0
	c = aq - 752
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = r
	l = c + 16
	ap = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = ap
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ap
	d = r
	k = r
k:
	if u(k) < u(l3) {
		goto l
	}
	A = 0
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if C == A {
		D = A
		goto m
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	D = ar
m:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	at = base.B2i32(d < 0)
	if d < 0 {
		goto n
	}
	s = l
o:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	if d < 0 {
		goto p
	}
	E = d
q:
	av = Fn26705(m, l0, D, s, s+E*12)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto d
	}
	ax = Fn25272(m, l0, l4, av)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto d
	}
	az = *I(p.Add(a, v(u(c))+12))
	if -1 < az {
		goto r
	}
	aA = *I(p.Add(a, v(u(c))+16))
	Fn9058(m, aA)
	a = m.M
r:
	m.G0 = c + 752
	return ax
e:
	d = z
	k = k + 1
	goto k
f:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 52, 4)))
	if h == 0 {
		z = t
		goto e
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 200, 4)))
	if aM == 0 {
		goto s
	}
	ab = 0
	*I(p.Add(a, v(u(h))+88)) = ab
	*I(p.Add(a, v(u(h))+200)) = ab
s:
	aN = 1
	*B(p.Add(a, v(u(h))+38)) = b(aN)
	*I(p.Add(a, v(u(c))+4)) = h
	g = c + 4
	e = l4
t:
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	switch aO + -13 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	default:
	case 12:
		goto x
	case 13:
		goto y
	case 14:
		goto z
	case 15:
		goto A
	case 16, 18, 20, 23, 25, 26, 27, 28, 30, 31, 32:
		q = 96
		goto c
	case 17:
		goto B
	case 19:
		goto C
	case 22:
		goto D
	case 29:
		goto b
	}
a:
	z = t
	goto e
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = F
	t = Z
	goto f
h:
	*I(p.Add(a, v(u(c))+20)) = Y + 1
	Z = W
	aa = X
	goto g
E:
	if n == 0 {
		t = d
		goto f
	}
	O = 0
	aJ = *I(p.Add(a, v(u(c))+16))
	if d < O {
		goto F
	}
	P = l
G:
	Q = f
	o = O
H:
	R = n + o
	S = P + o
	a5 = *J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8))) = a5
	T = 8
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(S+T)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(R+T)), 0, 4))) = aK
	U = Q + -1
	if U != 0 {
		Q = U
		o = o + 12
		goto H
	}
	if -1 < d {
		goto I
	}
	aL = *I(p.Add(a, v(u(c))+16))
	Fn9058(m, aL)
	a = m.M
I:
	*I(p.Add(a, v(u(c))+24)) = f << 1
	V = -1
	*I(p.Add(a, v(u(c))+12)) = V
	*I(p.Add(a, v(u(c))+16)) = n
	W = V
	X = n + f*12
	Y = f
	goto h
i:
	aI = *I(p.Add(a, v(u(c))+16))
	if d < 0 {
		goto J
	}
	K = l
K:
	L = K + f*12
	if aB == 0 {
		goto L
	}
	W = d
	X = L
	Y = G
	goto h
d:
	aF = i(m.ExcTag)
	a4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if -1 < aG {
		goto M
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	Fn9058(m, aH)
	a = m.M
M:
	{
		m.ExcTag = u(aF)
		m.ExcVals[0] = v(a4)
		m.ExcPending = 1
	}
	return 0
l:
	if base.I32_wrap_i64(j(v(l1)>>(uint(base.I64_extend_i32_u(k))%64)))&1 != 0 {
		z = d
		goto e
	}
	F = l2 + k*88
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	aB = base.B2i32(d < 0)
	if d < 0 {
		goto N
	}
	f = d
O:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	aD = base.B2i32(-1 < d)
	if -1 < d {
		goto P
	}
	H = aC
Q:
	if f != H {
		goto i
	}
	if f < 1 {
		goto i
	}
	n = Fn52206(m, f*24, 16)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto d
	}
	goto E
n:
	s = as
	goto o
p:
	E = au
	goto q
N:
	f = G
	goto O
P:
	H = 61
	goto Q
J:
	K = aI
	goto K
L:
	N = d + 1
	*I(p.Add(a, v(u(c))+12)) = N
	Z = N
	aa = L
	goto g
F:
	P = aJ
	goto G
j:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	e = a3
	goto t
c:
	ao = e + q
	goto j
b:
	q = 100
	goto c
w:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 100, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 8, 4)))
	if al == 0 {
		goto a
	}
	a1 = *I(p.Add(a, v(u(ak))+4))
	y = a1
	am = al << 2
R:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	Fn25287(m, a2, g)
	a = m.M
	an = am + -4
	if an != 0 {
		y = y + 4
		am = an
		goto R
	}
	goto a
v:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 100, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4)))
	if ah == 0 {
		goto a
	}
	aZ = *I(p.Add(a, v(u(ag))+4))
	x = aZ
	ai = ah << 2
S:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	Fn25287(m, a0, g)
	a = m.M
	aj = ai + -4
	if aj != 0 {
		x = x + 4
		ai = aj
		goto S
	}
	goto a
u:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	if ad == 0 {
		goto a
	}
	aX = *I(p.Add(a, v(u(ac))+4))
	w = aX
	ae = ad << 2
T:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	Fn25287(m, aY, g)
	a = m.M
	af = ae + -4
	if af != 0 {
		w = w + 4
		ae = af
		goto T
	}
	goto a
D:
	ao = e + 96
	goto j
C:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4)))
	Fn25287(m, aW, g)
	a = m.M
	q = 108
	goto c
A:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4)))
	Fn25287(m, aV, g)
	a = m.M
	goto b
z:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4)))
	Fn25287(m, aU, g)
	a = m.M
	goto b
y:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4)))
	Fn25287(m, aT, g)
	a = m.M
	goto b
x:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4)))
	Fn25287(m, aS, g)
	a = m.M
	goto b
B:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 100, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if aP != aQ {
		q = 96
		goto c
	}
	aR = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 130, 1))) = b(aR)
	goto a
}
func Fn25774(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int64, l10 int64, l11 int64, l12 int64, l13 int32, l14 int64, l15 int32, l16 int32, l17 int32) int32 {
	a := m.M
	var O, P, l, n, Q, R, o, c, q, S, T, r, s, d, e, t i
	var V, w, x, y, f, W, z, A, C, D, E, F, g, X, G, K j
	var L, k, N j
	O = l13
	P = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l2
	*I(p.Add(a, u(l0))) = l1
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 8))) = 4575657221408423936
	*I(p.Add(a, v(u(l0))+20)) = 0
	*J(p.Add(a, v(u(l0))+8)) = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+16)) = l
	*I(p.Add(a, v(u(l0))+24)) = l
	n = l0 + 8
	Fn25802(m, n, 10)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		R = i(m.ExcTag)
		V = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = P
		o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
		if o == 0 {
		} else {
			c = o
			for {
				q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
				S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
				if -1 < S {
				} else {
					T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
					Fn9058(m, T)
					a = m.M
				}
				if q != 0 {
					c = q
					continue
				}
				break
				break
			}
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 0
		{
			m.ExcTag = u(R)
			m.ExcVals[0] = v(V)
			m.ExcPending = 1
		}
		return 0
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8))) = l10
	*J(p.Add(a, v(u(l0))+72)) = l9
	*I(p.Add(a, v(u(l0))+64)) = l8
	*I(p.Add(a, v(u(l0))+60)) = l7
	*I(p.Add(a, v(u(l0))+56)) = l6
	*I(p.Add(a, v(u(l0))+52)) = l5
	*I(p.Add(a, v(u(l0))+48)) = l4
	r = 0
	*H(p.Add(a, v(u(l0))+44)) = h(r)
	*I(p.Add(a, v(u(l0))+40)) = l3
	*I(p.Add(a, v(u(l0))+36)) = r
	w = l11 & j(-9223372036854775807-1)
	s = l3 + 40
	x = l11 & 9223372036854775807
	if x == 0 {
		C = w
	} else {
		y = w
		f = x
		for {
			W = j(*U(p.Add(a, base.MemoryEA(m, v(u(s+base.I32_wrap_i64(base.I64_ctz(f))<<2)), 0, 4))))
			z = j(1)<<(uint(W)%64) | y
			A = (f + -1) & f
			if A != 0 {
				y = z
				f = A
				continue
			}
			break
			break
		}
		C = z
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 8))) = C
	D = l12 & j(-9223372036854775807-1)
	E = l12 & 9223372036854775807
	if E == 0 {
		L = D
	} else {
		F = D
		g = E
		for {
			X = j(*U(p.Add(a, base.MemoryEA(m, v(u(s+base.I32_wrap_i64(base.I64_ctz(g))<<2)), 0, 4))))
			G = j(1)<<(uint(X)%64) | F
			K = (g + -1) & g
			if K != 0 {
				F = G
				g = K
				continue
			}
			break
			break
		}
		L = G
	}
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 8))) = k
	N = 2199023256064
	*J(p.Add(a, v(u(l0))+156)) = N
	d = 18399584
	*I(p.Add(a, v(u(l0))+152)) = d
	*I(p.Add(a, v(u(l0))+148)) = d
	e = 0
	*I(p.Add(a, v(u(l0))+144)) = e
	*J(p.Add(a, v(u(l0))+136)) = k
	*I(p.Add(a, v(u(l0))+128)) = l17
	*I(p.Add(a, v(u(l0))+124)) = l16
	*I(p.Add(a, v(u(l0))+120)) = l15
	*J(p.Add(a, v(u(l0))+112)) = l14
	*B(p.Add(a, v(u(l0))+104)) = b(O)
	*J(p.Add(a, v(u(l0))+96)) = L
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 8))) = N
	*I(p.Add(a, v(u(l0))+192)) = d
	*I(p.Add(a, v(u(l0))+188)) = d
	*J(p.Add(a, v(u(l0))+180)) = k
	t = 4192
	*I(p.Add(a, v(u(l0))+176)) = t
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+172)), 0, 1))) = b(e)
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+212)), 0, 1))) = b(e)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 204, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4))) = e
	*I(p.Add(a, v(u(l0))+216)) = t
	return l0
}
func Fn25811(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int64, l5 int32) int32 {
	a := m.M
	var c, h, C, e, d, k, D, b, aq, ar, as, E, l, F, G, H j
	var K, f, at, L, n, o, q, N, O, P, Q, r, R, S, T, U j
	var V, W, X j
	var Y, s, Z, t, aa, ab, w, au, ac, ad, av, aw, ae, ax, x, af i
	var ag, ah, y, ay, ai, aj, ak, az, aA, al, aB, aC, z, am, an, A i
	var aD, ao, ap, B, aE, aF, g i
	_ = aF
	c = l4 & (l2 ^ -1)
	if base.B2i32(c == 0) != 0 {
		return 0
	}
	h = -1
	if l1 == 64 {
		goto e
	}
	C = h<<(uint(base.I64_extend_i32_u(l1))%64) ^ h
f:
	e = 0
	d = -1
	k = c
g:
	D = base.I64_clz(k)
	Y = base.I32_wrap_i64(D) ^ 63
	b = j(1) << (uint(base.I64_extend_i32_u(Y)) % 64)
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Z = Y << 6
	t = s + Z
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 8)))
	if aq&l2 == 0 {
		x = s
		goto c
	}
	aa = *I(p.Add(a, v(u(t))+12))
	ab = *I(p.Add(a, v(u(t))+16))
	if aa == ab {
		x = s
		goto c
	}
	w = aa
h:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(au+ac<<4)), 8, 8)))
	if ar&l2 == 0 {
		goto i
	}
	ad = 1
	av = Fn25853(m, l5, l2, b, i(u(ac)>>(uint(ad)%32)))
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		g = ad
		goto b
	}
i:
	ae = w + 4
	if ae != ab {
		w = ae
		goto h
	}
	ax = *I(p.Add(a, v(u(l0))+4))
	x = ax
c:
	af = x + Z
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	if ag == ah {
		goto j
	}
	y = ag
k:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	aj = ay + ai<<4
	as = *J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8)))
	if as != b {
		goto d
	}
	E = *J(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 8)))
	if E&l2 != E {
		goto d
	}
	ak = 1
	az = Fn25853(m, l5, l2, b, i(u(ai)>>(uint(ak)%32)))
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az != 0 {
		g = ak
		goto b
	}
d:
	al = y + 4
	if al != ah {
		y = al
		goto k
	}
j:
	l = (b+-1)&c | (C | l2)
	if b&d != d {
		F = 0
		G = b
		goto l
	}
	if base.B2i32(d == 0) == 0 {
		goto m
	}
	F = e
	G = b & (d ^ -1)
l:
	H = l | b
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	aC = *I(p.Add(a, v(u(l0))+4))
	K = F
	f = G
n:
	z = aC + base.I32_wrap_i64(base.I64_ctz(f))<<6
	at = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 24, 8)))
	L = at | K
	am = *I(p.Add(a, u(z)))
	an = *I(p.Add(a, v(u(z))+4))
	if am == an {
		r = L
		goto o
	}
	A = am
	n = L
p:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	ao = aB + aD<<4
	o = *J(p.Add(a, base.MemoryEA(m, v(u(ao)), 8, 8)))
	q = 0
	if o&(H|n) == q {
		goto q
	}
	N = q
r:
	O = *J(p.Add(a, u(ao)))
	if O&b == O {
		goto s
	}
	P = 0
t:
	Q = P | n
	ap = A + 4
	if ap != an {
		A = ap
		n = Q
		goto p
	}
	r = Q
o:
	R = (f + -1) & f
	if base.B2i32(R == 0) == 0 {
		K = r
		f = R
		goto n
	}
	S = r
	T = H
u:
	U = S & (T ^ -1)
	B = Fn25854(m, l0, l2, l3, b, U, l, l5)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if B != 0 {
		g = B
		goto b
	}
	aF = base.B2i32(c&(0-c)&b == 0)
	if c&(0-c)&b == 0 {
		goto v
	}
	V = d
w:
	if c&(0-c)&b == 0 {
		goto x
	}
	W = e
y:
	X = k & base.I64_rotl(j(-2), D^-1)
	if X != 0 {
		e = W
		d = V
		k = X
		goto g
	}
	g = B
b:
	return g
e:
	C = h
	goto f
a:
	return 0
m:
	S = e
	T = l | b
	goto u
q:
	N = o & (q - o)
	goto r
s:
	P = N
	goto t
v:
	V = b
	goto w
x:
	W = U
	goto y
}
func Fn26063(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int64, l5 int32) int32 {
	a := m.M
	var c, h, C, e, d, k, D, b, aq, ar, as, E, l, F, G, H j
	var K, f, at, L, n, o, q, N, O, P, Q, r, R, S, T, U j
	var V, W, X j
	var Y, s, Z, t, aa, ab, w, au, ac, ad, av, aw, ae, ax, x, af i
	var ag, ah, y, ay, ai, aj, ak, az, aA, al, aB, aC, z, am, an, A i
	var aD, ao, ap, B, aE, aF, g i
	_ = aF
	c = l4 & (l2 ^ -1)
	if base.B2i32(c == 0) != 0 {
		return 0
	}
	h = -1
	if l1 == 64 {
		goto e
	}
	C = h<<(uint(base.I64_extend_i32_u(l1))%64) ^ h
f:
	e = 0
	d = -1
	k = c
g:
	D = base.I64_clz(k)
	Y = base.I32_wrap_i64(D) ^ 63
	b = j(1) << (uint(base.I64_extend_i32_u(Y)) % 64)
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Z = Y << 6
	t = s + Z
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 8)))
	if aq&l2 == 0 {
		x = s
		goto c
	}
	aa = *I(p.Add(a, v(u(t))+12))
	ab = *I(p.Add(a, v(u(t))+16))
	if aa == ab {
		x = s
		goto c
	}
	w = aa
h:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(au+ac<<4)), 8, 8)))
	if ar&l2 == 0 {
		goto i
	}
	ad = 1
	av = Fn26068(m, l5, l2, b, i(u(ac)>>(uint(ad)%32)))
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		g = ad
		goto b
	}
i:
	ae = w + 4
	if ae != ab {
		w = ae
		goto h
	}
	ax = *I(p.Add(a, v(u(l0))+4))
	x = ax
c:
	af = x + Z
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	if ag == ah {
		goto j
	}
	y = ag
k:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	aj = ay + ai<<4
	as = *J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8)))
	if as != b {
		goto d
	}
	E = *J(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 8)))
	if E&l2 != E {
		goto d
	}
	ak = 1
	az = Fn26068(m, l5, l2, b, i(u(ai)>>(uint(ak)%32)))
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az != 0 {
		g = ak
		goto b
	}
d:
	al = y + 4
	if al != ah {
		y = al
		goto k
	}
j:
	l = (b+-1)&c | (C | l2)
	if b&d != d {
		F = 0
		G = b
		goto l
	}
	if base.B2i32(d == 0) == 0 {
		goto m
	}
	F = e
	G = b & (d ^ -1)
l:
	H = l | b
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	aC = *I(p.Add(a, v(u(l0))+4))
	K = F
	f = G
n:
	z = aC + base.I32_wrap_i64(base.I64_ctz(f))<<6
	at = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 24, 8)))
	L = at | K
	am = *I(p.Add(a, u(z)))
	an = *I(p.Add(a, v(u(z))+4))
	if am == an {
		r = L
		goto o
	}
	A = am
	n = L
p:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	ao = aB + aD<<4
	o = *J(p.Add(a, base.MemoryEA(m, v(u(ao)), 8, 8)))
	q = 0
	if o&(H|n) == q {
		goto q
	}
	N = q
r:
	O = *J(p.Add(a, u(ao)))
	if O&b == O {
		goto s
	}
	P = 0
t:
	Q = P | n
	ap = A + 4
	if ap != an {
		A = ap
		n = Q
		goto p
	}
	r = Q
o:
	R = (f + -1) & f
	if base.B2i32(R == 0) == 0 {
		K = r
		f = R
		goto n
	}
	S = r
	T = H
u:
	U = S & (T ^ -1)
	B = Fn26069(m, l0, l2, l3, b, U, l, l5)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if B != 0 {
		g = B
		goto b
	}
	aF = base.B2i32(c&(0-c)&b == 0)
	if c&(0-c)&b == 0 {
		goto v
	}
	V = d
w:
	if c&(0-c)&b == 0 {
		goto x
	}
	W = e
y:
	X = k & base.I64_rotl(j(-2), D^-1)
	if X != 0 {
		e = W
		d = V
		k = X
		goto g
	}
	g = B
b:
	return g
e:
	C = h
	goto f
a:
	return 0
m:
	S = e
	T = l | b
	goto u
q:
	N = o & (q - o)
	goto r
s:
	P = N
	goto t
v:
	V = b
	goto w
x:
	W = U
	goto y
}
func Fn26232(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, c, d, b, t, w, x, Q, g, e, R, S, y, z, h, A i
	var B, T, k, l, U, V, W, C, D, X, Y, n, Z, E, F, aa i
	var o, ab, ac, ad, ae, af, G, ag, H, ah, ai, aj, ak, K, al, f i
	var q, am, an, ao, ap, aq, ar, as, L, N, at, au, r, s, av, aw i
	var ax, O i
	var ay j
	_ = ao
	P = m.G0
	c = P - 16
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1800, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 340, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	if u(x) < u(w) {
		goto e
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 4)))
	g = Q
	e = w
f:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, u(e))) = R | S
	y = 4
	z = e + y
	if u(z) <= u(x) {
		g = g + y
		e = z
		goto f
	}
e:
	h = *I(p.Add(a, v(u(l1))+56))
	A = *I(p.Add(a, v(u(l0))+56))
	*I(p.Add(a, v(u(l1))+56)) = A
	B = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 84, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	k = B + 4
	l = T
g:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 256, 4)))
	m.T0[V].(func(*base.Module, i, i))(m, l, A-h)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if C != 0 {
		k = k + 4
		l = C
		goto g
	}
	D = 1
	X = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 476, 4)))
	n = m.T0[Y].(func(*base.Module, i, i) i)(m, b, D)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	E = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 260, 4))) = E
	if n != 0 {
		goto h
	}
	F = 2
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 288, 4))) = F
	if n != 0 {
		goto j
	}
c:
	aa = *I(p.Add(a, v(u(l0))+56))
	o = Fn14704(m, b, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	switch o + -134 {
	case 0:
		goto c
	case 1, 2:
		goto k
	case 3:
		goto l
	default:
	}
	if o == 0 {
		goto m
	}
k:
	ac = *I(p.Add(a, u(b)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 48, 4)))
	m.T0[ad].(func(*base.Module, i, i, i))(m, b, o, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	f = 1
b:
	q = 0
	*I(p.Add(a, v(u(b))+260)) = q
	*I(p.Add(a, v(u(b))+288)) = q
	*I(p.Add(a, v(u(b))+220)) = q
	am = *I(p.Add(a, u(b)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 480, 4)))
	ao = m.T0[an].(func(*base.Module, i) i)(m, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	L = f
n:
	N = *I(p.Add(a, v(u(d))+84))
	at = *I(p.Add(a, v(u(l0))+56))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	r = N + 4
	s = au
o:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 256, 4)))
	m.T0[aw].(func(*base.Module, i, i))(m, s, h-at)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if O != 0 {
		r = r + 4
		s = O
		goto o
	}
	*I(p.Add(a, v(u(l1))+56)) = h
	m.G0 = c + 16
	return L
a:
	return 0
h:
	F = E
	goto i
j:
	aq = *I(p.Add(a, u(b)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 48, 4)))
	m.T0[ar].(func(*base.Module, i, i, i))(m, b, n, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	L = D
	goto n
l:
	f = 0
	goto b
d:
	K = 0
	Fn52178(m, 1737, K, K)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	f = 1
	goto b
m:
	af = *I(p.Add(a, v(u(d))+48))
	G = m.T0[af].(func(*base.Module, i, i, i) i)(m, d, c+12, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if G == 0 {
		goto p
	}
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 184, 8))) = ay
	H = *I(p.Add(a, v(u(l1))+4))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 48, 4)))
	m.T0[ai].(func(*base.Module, i, i, i))(m, H, G, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	f = 1
	goto b
p:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if ak == l2 {
		goto c
	}
	goto d
	goto d
}
func Fn26335(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, O, c, e, P, h, B, Q, R, x, j, b, y, z, S, C i
	var T, k, l, n, D, U, o, E, d, q, r, s, V, g, t, W i
	var X, Y, Z, aa, w, A, G, H, J, K, ab, ac, L, ad, ae i
	var af f
	if l1 == 1 {
		c = 2
		goto c
	}
	if l1&(l1+-1) != 0 {
		goto h
	}
	c = l1
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(e) < u(c) {
		b = c
		goto i
	}
	if u(e) <= u(c) {
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	af = *F(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	h = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(P), af)))
	if u(e) < 3 {
		goto d
	}
	if 1 < u(base.I32_popcnt(e)) {
		goto d
	}
	if u(h) < 2 {
		goto j
	}
	B = i(1) << (uint(32-base.I32_clz(h+-1)) % 32)
k:
	x = B
l:
	if u(x) < u(c) {
		goto m
	}
	j = x
n:
	if u(e) <= u(j) {
		goto b
	}
	if j == 0 {
		goto o
	}
	b = j
i:
	if 1073741824 <= u(b) {
		goto p
	}
	y = b << 2
	z = Fn52206(m, y, 1040)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if z == 0 {
		goto q
	}
	C = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = z
	if C == 0 {
		k = z
		goto r
	}
	Fn9058(m, C)
	a = m.M
	T = *I(p.Add(a, u(l0)))
	k = T
r:
	*I(p.Add(a, v(u(l0))+4)) = b
	if y == 0 {
		goto s
	}
	base.MemoryFill(m, k, i(0), y)
s:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if l == 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	D = base.I32_popcnt(b)
	if 1 < u(D) {
		goto t
	}
	o = n & (b + -1)
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(k+o<<2)), 0, 4))) = l0 + 12
	E = *I(p.Add(a, u(l)))
	if E == 0 {
		goto b
	}
	d = E
	q = l
	r = o
u:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if 1 < u(D) {
		goto v
	}
	g = s & (b + -1)
f:
	if g != r {
		goto w
	}
	w = d
	A = r
g:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if G != 0 {
		d = G
		q = w
		r = A
		goto u
	}
b:
	return
h:
	N = Fn7927(m, l1)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		c = N
		goto c
	}
a:
	return
q:
	L = Fn9036(m, 4)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = 9706628
	Fn9040(m, L, 9706744, 3542)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	K = Fn9036(m, 4)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = 9706628
	Fn9040(m, K, 9706744, 3542)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	H = *I(p.Add(a, u(l0)))
	J = 0
	*I(p.Add(a, u(l0))) = J
	if H == J {
		goto x
	}
	Fn9058(m, H)
	a = m.M
x:
	*I(p.Add(a, v(u(l0))+4)) = 0
	goto b
d:
	Q = Fn7927(m, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	x = Q
	goto l
j:
	B = h
	goto k
m:
	j = c
	goto n
t:
	if u(n) < u(b) {
		o = n
		goto e
	}
	U = base.I32_rem_u_s(n, b)
	o = U
	goto e
v:
	if u(s) < u(b) {
		g = s
		goto f
	}
	V = base.I32_rem_u_s(s, b)
	g = V
	goto f
w:
	t = k + g<<2
	W = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if W == 0 {
		*I(p.Add(a, u(t))) = q
		w = d
		A = g
		goto g
	}
	X = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = X
	Y = *I(p.Add(a, u(t)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	*I(p.Add(a, u(d))) = Z
	aa = *I(p.Add(a, u(t)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = d
	w = q
	A = r
	goto g
}
func Fn26994(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, b, c, D, E, F, o, q, G, e, H, J, g, K, L, h i
	var N, O, P, Q, R, T, U, V, W, X, Y, Z, aa, k, ab, ac i
	var l, ad, ae, r, d, s, af, t, ag, ah, w, ai, aj, x, ak, al i
	var n, am, an, ao, y, ap, aq, f, z, ar, A, B, as, at, au, av i
	var aw, ax, ay, az i
	var aA, aB, aC j
	_, _, _, _ = ar, as, av, ay
	C = m.G0
	b = C - 80
	m.G0 = b
	c = l1
h:
	if c == 0 {
		goto d
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 536, 4)))
	switch D {
	case 0:
		goto i
	case 1:
		goto c
	default:
	}
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = e
	base.MemoryFill(m, b+36, i(0), i(40))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = H
	*I(p.Add(a, v(u(e))+184)) = b + 32
	*I(p.Add(a, v(u(b))+28)) = 0
	J = *I(p.Add(a, v(u(c))+12))
	g = Fn11138(m, b+16, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(c))+16))
	h = Fn11138(m, b+4, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto e
	}
	O = Fn46957(m, e, g, h, b+28)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto j
	}
	X = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < X {
		goto k
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn9058(m, Y)
	a = m.M
k:
	Z = i(*S(p.Add(a, v(u(b))+27)))
	if -1 < Z {
		goto l
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn9058(m, aa)
	a = m.M
l:
	if O != 0 {
		goto f
	}
	k = *I(p.Add(a, v(u(b))+28))
	if k == 0 {
		goto g
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 364, 4)))
	l = m.T0[ac].(func(*base.Module, i) i)(m, k)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	r = *I(p.Add(a, u(l)))
	d = r
	s = r
m:
	if s == ae {
		goto g
	}
	af = *I(p.Add(a, v(u(c))+12))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag+-164)), 0, 4)))
	w = t + ah
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai+-48)), 0, 4)))
	x = w + aj
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 20, 4)))
	n = m.T0[al].(func(*base.Module, i) i)(m, x)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ao = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if ao < 0 {
		goto n
	}
	y = n
o:
	ap = Fn27333(m, l0, af, y)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		goto f
	}
	f = *I(p.Add(a, v(u(l))+4))
	z = d + 4
	ar = base.B2i32(d == f)
	if d == f {
		goto p
	}
	A = z
q:
	if d == f {
		goto r
	}
	B = z
s:
	d = B
	s = A
	goto m
a:
	ax = i(m.ExcTag)
	aC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ay = Fn46843(m, b+32)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto t
	}
	{
		m.ExcTag = u(ax)
		m.ExcVals[0] = v(aC)
		m.ExcPending = 1
	}
t:
	return 0
d:
	m.G0 = b + 80
	return base.B2i32(c != 0)
u:
	av = Fn46843(m, b+32)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto d
f:
	goto u
c:
	au = *I(p.Add(a, v(u(c))+4))
	c = au
	goto h
i:
	E = *I(p.Add(a, v(u(c))+172))
	if E != 0 {
		goto b
	}
	F = *I(p.Add(a, v(u(c))+156))
	if F != 0 {
		goto b
	}
	o = *I(p.Add(a, v(u(c))+100))
	if o == 0 {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if q == 0 {
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 332, 4)))
	if G != 0 {
		goto c
	}
	goto b
e:
	U = i(m.ExcTag)
	aB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < V {
		goto v
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn9058(m, W)
	a = m.M
v:
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(aB)
		m.ExcPending = 1
	}
	goto a
j:
	Q = i(m.ExcTag)
	aA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < R {
		goto w
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn9058(m, T)
	a = m.M
w:
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(aA)
		m.ExcPending = 1
	}
	goto e
g:
	as = Fn46843(m, b+32)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto c
n:
	y = an
	goto o
p:
	A = f
	goto q
r:
	B = d
	goto s
}
func Fn27125(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var af, g, z, A, C, q, D, ag, ah, ai, r, aj, E, F, d, ak i
	var G, al, s, t, K, am, an, L, ao, ap, w, aq, ar, as, N, at i
	var au, av, aw, ax, ay, O, az, aA, x, aB, aC, aD, P, j, Q, R i
	var aE, T, aF, aG, aH, aI, aJ, c, aK, e, aL, f, U, V, aM, n i
	var l, W, X, Y, aN, aO, aP, aQ, Z, y, aR, aa, o, aS, ab, ac i
	var ad, ae i
	_, _ = aH, aS
	af = m.G0
	g = af - 208
	m.G0 = g
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if z == 0 {
		goto c
	}
	A = *I(p.Add(a, v(u(l2))+4))
	C = l4 + 4
	q = A
d:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	if ag != 2 {
		goto b
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 316, 4)))
	r = m.T0[ai].(func(*base.Module, i) i)(m, l3)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if E == F {
		goto b
	}
	d = E
e:
	ak = 0
	G = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	al = *I(p.Add(a, u(D)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	t = s + 32
	if s != 0 {
		goto f
	}
	K = ak
g:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 32, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am+-48)), 0, 4)))
	L = K + an
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 20, 4)))
	w = m.T0[ap].(func(*base.Module, i) i)(m, L)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	as = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if as < 0 {
		goto h
	}
	N = w
i:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 112, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 32, 4)))
	av = m.T0[au].(func(*base.Module, i, i, i) i)(m, G, al, N)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		goto j
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax+-48)), 0, 4)))
	O = t + ay
	az = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 20, 4)))
	x = m.T0[aA].(func(*base.Module, i) i)(m, O)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if aD < 0 {
		goto k
	}
	P = x
l:
	j = 0
m:
	Q = g + j
	if j == 192 {
		goto n
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(P+j)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))) = b(R)
	if R != 0 {
		j = j + 1
		goto m
	}
o:
	T = *I(p.Add(a, k[19]))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 108, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 48, 4)))
	aH = m.T0[aG].(func(*base.Module, i, i) i)(m, T, g)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = Fn16235(m, 424, aJ, 9685386)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if c == 0 {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 416, 8))) = 0
	base.MemoryFill(m, c, i(0), i(413))
	e = c + 20
	aL = 16
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 6, 1))) = b(aL)
	f = 0
q:
	U = e + f
	if f == 192 {
		goto r
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+f)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(U+7)), 0, 1))) = b(V)
	if V != 0 {
		f = f + 1
		goto q
	}
s:
	*H(p.Add(a, v(u(e))+2)) = h(f)
	n = 0
	l = f + 8
t:
	W = e + l
	if n == 192 {
		goto u
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+n)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))) = b(X)
	Y = 1
	if X != 0 {
		n = n + Y
		l = l + Y
		goto t
	}
v:
	aO = l + -5
	*H(p.Add(a, u(e))) = h(aO)
	aP = i(*H(p.Add(a, v(u(e))+2)))
	aQ = l - aP + -8
	*H(p.Add(a, v(u(e))+4)) = h(aQ)
	*I(p.Add(a, v(u(c))+420)) = 16434
	*I(p.Add(a, v(u(c))+416)) = 515174
	Z = 0
	*I(p.Add(a, v(u(c))+16)) = Z
	*J(p.Add(a, u(c))) = 10
	y = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	*I(p.Add(a, v(u(c))+8)) = y
	if y == Z {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4))) = c + 8
w:
	*I(p.Add(a, v(u(c))+12)) = C
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4))) = c
	aR = *I(p.Add(a, u(l4)))
	*I(p.Add(a, u(l4))) = aR + 1
b:
	ad = q + 4
	if ad != A+z<<2 {
		q = ad
		goto d
	}
c:
	ae = 0
x:
	m.G0 = g + 208
	return ae
a:
	return 0
j:
	aa = d + 4
	o = *I(p.Add(a, v(u(r))+4))
	aS = base.B2i32(d == o)
	if d == o {
		goto y
	}
	ab = aa
z:
	if d == o {
		goto A
	}
	ac = aa
B:
	if ac != F {
		d = ab
		goto e
	}
	goto b
f:
	K = t
	goto g
h:
	N = ar
	goto i
k:
	P = aC
	goto l
n:
	aE = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))) = b(aE)
	goto o
p:
	ae = 1
	goto x
r:
	aM = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(U+7)), 0, 1))) = b(aM)
	goto s
u:
	aN = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))) = b(aN)
	goto v
y:
	ab = d
	goto z
A:
	ac = o
	goto B
}
func Fn27168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var an, b, K, L, N, k, l, ao, ap, O, aq, ar, as, C, d, P i
	var Q, R, n, o, at, au, S, av, aw, ax, D, c, T, U, V, q i
	var r, ay, az, W, aA, aB, aC, E, e, X, Y, Z, s, t, aD, aE i
	var aa, aF, aG, aH, F, f, ab, ac, ad, w, x, aI, aJ, ae, aK, aL i
	var aM, G, g, af, ag, ah, y, z, aN, aO, ai, aP, aQ, aR, H, h i
	var aj, ak, al, A, B, aS, aT, am, aU, aV, aW, J, j i
	an = m.G0
	b = an - 112
	m.G0 = b
	if l1 != l0 {
		goto x
	}
	d = 0
a:
	if l2 != l1 {
		goto y
	}
	c = 0
b:
	if d != 0 {
		goto z
	}
	if c == 0 {
		goto h
	}
	base.MemoryCopy(m, b, l1, i(112))
	base.MemoryCopy(m, l1, l2, i(108))
	base.MemoryCopy(m, l2, b, i(108))
	if l1 != l0 {
		goto A
	}
	e = 0
c:
	if e == 0 {
		goto h
	}
	base.MemoryCopy(m, b, l0, i(112))
	base.MemoryCopy(m, l0, l1, i(108))
	base.MemoryCopy(m, l1, b, i(108))
h:
	if l3 != l2 {
		goto B
	}
	g = 0
d:
	if g == 0 {
		goto i
	}
	base.MemoryCopy(m, b, l2, i(112))
	base.MemoryCopy(m, l2, l3, i(108))
	base.MemoryCopy(m, l3, b, i(108))
	if l2 != l1 {
		goto C
	}
	h = 0
e:
	if h == 0 {
		goto i
	}
	base.MemoryCopy(m, b, l1, i(112))
	base.MemoryCopy(m, l1, l2, i(108))
	base.MemoryCopy(m, l2, b, i(108))
	if l1 != l0 {
		goto D
	}
	j = 0
f:
	if j == 0 {
		goto i
	}
	base.MemoryCopy(m, b, l0, i(112))
	base.MemoryCopy(m, l0, l1, i(108))
	base.MemoryCopy(m, l1, b, i(108))
i:
	m.G0 = b + 112
	return
x:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	L = 1
	N = K & L
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = k ^ K
	if l&L != 0 {
		C = N
		goto j
	}
	if N == 0 {
		goto q
	}
	if l&64 == 0 {
		goto E
	}
	d = i(u(k&64) >> 6)
	goto a
j:
	d = C
	goto a
q:
	if l&128 == 0 {
		goto F
	}
	d = i(u(k&128) >> 7)
	goto a
E:
	ao = 0
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, 0, 14839972, 4)))
	if ap == O {
		d = 1
		goto a
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if aq == O {
		C = ao
		goto j
	}
	if l&65536 == 0 {
		goto q
	}
	d = i(u(k&65536) >> 16)
	goto a
F:
	if l&262144 != 0 {
		d = i(u(k&262144) >> 18)
		goto a
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	C = base.B2i32(u(ar) < u(as))
	goto j
y:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	Q = 1
	R = P & Q
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	o = n ^ P
	if o&Q != 0 {
		D = R
		goto k
	}
	if R == 0 {
		goto r
	}
	if o&64 == 0 {
		goto G
	}
	c = i(u(n&64) >> 6)
	goto b
k:
	c = D
	goto b
r:
	if o&128 == 0 {
		goto H
	}
	c = i(u(n&128) >> 7)
	goto b
G:
	at = 0
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, 0, 14839972, 4)))
	if au == S {
		c = 1
		goto b
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	if av == S {
		D = at
		goto k
	}
	if o&65536 == 0 {
		goto r
	}
	c = i(u(n&65536) >> 16)
	goto b
H:
	if o&262144 != 0 {
		c = i(u(n&262144) >> 18)
		goto b
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	D = base.B2i32(u(aw) < u(ax))
	goto k
z:
	if c == 0 {
		goto I
	}
	base.MemoryCopy(m, b, l0, i(112))
	base.MemoryCopy(m, l0, l2, i(108))
	base.MemoryCopy(m, l2, b, i(108))
	goto h
A:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	U = 1
	V = T & U
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	r = q ^ T
	if r&U != 0 {
		E = V
		goto l
	}
	if V == 0 {
		goto s
	}
	if r&64 == 0 {
		goto J
	}
	e = i(u(q&64) >> 6)
	goto c
l:
	e = E
	goto c
s:
	if r&128 == 0 {
		goto K
	}
	e = i(u(q&128) >> 7)
	goto c
J:
	ay = 0
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, 0, 14839972, 4)))
	if az == W {
		e = 1
		goto c
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if aA == W {
		E = ay
		goto l
	}
	if r&65536 == 0 {
		goto s
	}
	e = i(u(q&65536) >> 16)
	goto c
K:
	if r&262144 != 0 {
		e = i(u(q&262144) >> 18)
		goto c
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	E = base.B2i32(u(aB) < u(aC))
	goto l
I:
	base.MemoryCopy(m, b, l0, i(112))
	base.MemoryCopy(m, l0, l1, i(108))
	base.MemoryCopy(m, l1, b, i(108))
	if l2 != l1 {
		goto L
	}
	f = 0
g:
	if f == 0 {
		goto h
	}
	base.MemoryCopy(m, b, l1, i(112))
	base.MemoryCopy(m, l1, l2, i(108))
	base.MemoryCopy(m, l2, b, i(108))
	goto h
L:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	Y = 1
	Z = X & Y
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	t = s ^ X
	if t&Y != 0 {
		F = Z
		goto m
	}
	if Z == 0 {
		goto t
	}
	if t&64 == 0 {
		goto M
	}
	f = i(u(s&64) >> 6)
	goto g
m:
	f = F
	goto g
t:
	if t&128 == 0 {
		goto N
	}
	f = i(u(s&128) >> 7)
	goto g
M:
	aD = 0
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, 0, 14839972, 4)))
	if aE == aa {
		f = 1
		goto g
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	if aF == aa {
		F = aD
		goto m
	}
	if t&65536 == 0 {
		goto t
	}
	f = i(u(s&65536) >> 16)
	goto g
N:
	if t&262144 != 0 {
		f = i(u(s&262144) >> 18)
		goto g
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	F = base.B2i32(u(aG) < u(aH))
	goto m
B:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	ac = 1
	ad = ab & ac
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	x = w ^ ab
	if x&ac != 0 {
		G = ad
		goto n
	}
	if ad == 0 {
		goto u
	}
	if x&64 == 0 {
		goto O
	}
	g = i(u(w&64) >> 6)
	goto d
n:
	g = G
	goto d
u:
	if x&128 == 0 {
		goto P
	}
	g = i(u(w&128) >> 7)
	goto d
O:
	aI = 0
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 56, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, 0, 14839972, 4)))
	if aJ == ae {
		g = 1
		goto d
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 4)))
	if aK == ae {
		G = aI
		goto n
	}
	if x&65536 == 0 {
		goto u
	}
	g = i(u(w&65536) >> 16)
	goto d
P:
	if x&262144 != 0 {
		g = i(u(w&262144) >> 18)
		goto d
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 24, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	G = base.B2i32(u(aL) < u(aM))
	goto n
C:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	ag = 1
	ah = af & ag
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	z = y ^ af
	if z&ag != 0 {
		H = ah
		goto o
	}
	if ah == 0 {
		goto v
	}
	if z&64 == 0 {
		goto Q
	}
	h = i(u(y&64) >> 6)
	goto e
o:
	h = H
	goto e
v:
	if z&128 == 0 {
		goto R
	}
	h = i(u(y&128) >> 7)
	goto e
Q:
	aN = 0
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, 0, 14839972, 4)))
	if aO == ai {
		h = 1
		goto e
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	if aP == ai {
		H = aN
		goto o
	}
	if z&65536 == 0 {
		goto v
	}
	h = i(u(y&65536) >> 16)
	goto e
R:
	if z&262144 != 0 {
		h = i(u(y&262144) >> 18)
		goto e
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	H = base.B2i32(u(aQ) < u(aR))
	goto o
D:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	ak = 1
	al = aj & ak
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	B = A ^ aj
	if B&ak != 0 {
		J = al
		goto p
	}
	if al == 0 {
		goto w
	}
	if B&64 == 0 {
		goto S
	}
	j = i(u(A&64) >> 6)
	goto f
p:
	j = J
	goto f
w:
	if B&128 == 0 {
		goto T
	}
	j = i(u(A&128) >> 7)
	goto f
S:
	aS = 0
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, 0, 14839972, 4)))
	if aT == am {
		j = 1
		goto f
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if aU == am {
		J = aS
		goto p
	}
	if B&65536 == 0 {
		goto w
	}
	j = i(u(A&65536) >> 16)
	goto f
T:
	if B&262144 != 0 {
		j = i(u(A&262144) >> 18)
		goto f
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	J = base.B2i32(u(aV) < u(aW))
	goto p
}
func Fn27498(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ae, af, K, ag, ah, ai, aj, ak, t, al, L, N, O, w, c, b i
	var am, f, x, an, ao, ap, aq, ar, P, y, d, as, Q, at, z, R i
	var g, h, S, au, av, T, aw, ax, ay, A, e, j, az, U, l, aA i
	var C, D, V, W, aB, n, o, X, aC, aD, Y, aE, aF, aG, E, F i
	var aH, aI, q, r, aJ, aK, G, s, Z, H, aL, aa, aM, ab, ac, aN i
	var aO, ad i
	_, _ = am, aN
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 172, 4)))
	if ae != 0 {
		goto j
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 192, 4)))
	if af == 0 {
		goto a
	}
j:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	if ag == 5 {
		goto a
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 68, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 352, 4)))
	if ai == 0 {
		goto a
	}
	aj = *I(p.Add(a, v(u(l0))+1016))
	ak = *I(p.Add(a, v(u(l0))+1012))
	*J(p.Add(a, v(u(l0))+1012)) = 0
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 100, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 372, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 160, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 192, 4)))
	if O != 0 {
		goto k
	}
	w = l1
l:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 176, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 180, 4)))
	am = base.B2i32(u(b) <= u(c))
	if u(b) <= u(c) {
		goto m
	}
	f = c
n:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 103, 1))))
	if an != 0 {
		goto o
	}
	ao = *I(p.Add(a, u(x)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 44, 4)))
	aq = m.T0[ap].(func(*base.Module, i, i, i) i)(m, x, l0, f)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	if aq != 0 {
		goto c
	}
o:
	P = f + 8
	if u(P) < u(b) {
		f = P
		goto n
	}
m:
	*I(p.Add(a, v(u(l0))+1016)) = aj
	*I(p.Add(a, v(u(l0))+1012)) = ak
	if L == 0 {
		goto p
	}
	y = 1
	d = N
q:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if as&65 != 1 {
		D = y
		goto d
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4)))
	at = *I(p.Add(a, v(u(d))+12))
	z = Q + at*24
	R = y
	g = Q
r:
	if u(b) <= u(c) {
		e = c
		goto e
	}
	h = c
s:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 556, 4)))
	T = m.T0[av].(func(*base.Module, i) i)(m, S)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	if T == 0 {
		goto t
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 156, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if ax == ay {
		e = h
		goto e
	}
t:
	A = h + 8
	if u(A) < u(b) {
		h = A
		goto s
	}
	e = A
e:
	j = g + 24
	az = base.B2i32(e == b)
	if e == b {
		goto u
	}
	U = j
v:
	l = (az | base.B2i32(j != z)) & R
	aA = base.B2i32(j == z)
	if e == b {
		goto w
	}
	C = aA
x:
	if C == 0 {
		R = l
		g = U
		goto r
	}
	if C == 10 {
		D = l
		goto d
	}
	if j == z {
		ad = l
		goto f
	}
	D = l
d:
	V = d + 112
	if V != N+L*112 {
		y = D
		d = V
		goto q
	}
p:
	W = *I(p.Add(a, v(u(t))+48))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	if aB == 0 {
		goto a
	}
	n = W
y:
	if u(b) <= u(c) {
		F = c
		goto g
	}
	o = c
z:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 556, 4)))
	Y = m.T0[aD].(func(*base.Module, i) i)(m, X)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	if Y == 0 {
		goto A
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 156, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if aF == aG {
		F = o
		goto g
	}
A:
	E = o + 8
	if u(E) < u(b) {
		o = E
		goto z
	}
	F = E
g:
	if F == b {
		goto B
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if aH != 0 {
		n = n + 4
		goto y
	}
a:
	return 0
c:
	return 1
k:
	w = O
	goto l
b:
	return 0
f:
	return ad
u:
	U = g
	goto v
w:
	C = 10
	goto x
B:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1692, 4)))
	if aI == 0 {
		goto c
	}
	q = 0
	r = 1355
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1756, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 52, 4)))
	G = q
	s = -40
C:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(k[13]))), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(k[14]))), 0, 4)))
	if r < H {
		goto h
	}
	if Z+H <= r {
		goto h
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 4, 4)))
	aa = 2
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL+(r-H)<<(uint(aa)%32)+G<<(uint(aa)%32))), 0, 4)))
	ac = aM
D:
	aN = Fn24115(m, l0, r, q, q, ac, 0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	ad = q
	goto f
i:
	ac = 433701
	goto D
h:
	ab = s + 4
	if ab != 0 {
		G = Z + G
		s = ab
		goto C
	}
	goto i
	goto i
}
func Fn27577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) {
	a := m.M
	var c, D, E, F, d, r, G, H, e, s, J, K, f, t, L, N i
	var g, w, O, P, h, x, Q, R, l, y, S, T, n, z, U, V i
	var o, A, W, X, q, C, Y, Z, aa, ab, ac, ad, ae, af, ag, ah i
	var ai, aj, ak, al, am i
	var an j
	_, _, _, _, _, _, _, _, _ = G, J, L, O, Q, S, U, W, Y
	c = m.G0
	D = *I(p.Add(a, base.MemoryEA(m, 0, 17907340, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	m.T0[E].(func(*base.Module, i))(m, 17907340)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if l1 == 0 {
		goto c
	}
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17918960, 4)))
	if d != 0 {
		goto d
	}
	r = 9359917
e:
	G = Fn7951(m, l1, r)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))) = b(base.B2i32(d == 0))
c:
	if l2 == 0 {
		goto f
	}
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17919928, 4)))
	if e != 0 {
		goto g
	}
	s = 9359917
h:
	J = Fn7951(m, l2, s)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 1))) = b(base.B2i32(e == 0))
f:
	if l3 == 0 {
		goto i
	}
	f = *I(p.Add(a, base.MemoryEA(m, 0, 17920896, 4)))
	if f != 0 {
		goto j
	}
	t = 9359917
k:
	L = Fn7951(m, l3, t)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 1))) = b(base.B2i32(f == 0))
i:
	if l4 == 0 {
		goto l
	}
	g = *I(p.Add(a, base.MemoryEA(m, 0, 17921864, 4)))
	if g != 0 {
		goto m
	}
	w = 9359917
n:
	O = Fn7951(m, l4, w)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 12, 1))) = b(base.B2i32(g == 0))
l:
	if l5 == 0 {
		goto o
	}
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17922832, 4)))
	if h != 0 {
		goto p
	}
	x = 9359917
q:
	Q = Fn7951(m, l5, x)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 12, 1))) = b(base.B2i32(h == 0))
o:
	if l6 == 0 {
		goto r
	}
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17923800, 4)))
	if l != 0 {
		goto s
	}
	y = 9359917
t:
	S = Fn7951(m, l6, y)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 12, 1))) = b(base.B2i32(l == 0))
r:
	if l7 == 0 {
		goto u
	}
	n = *I(p.Add(a, base.MemoryEA(m, 0, 17924768, 4)))
	if n != 0 {
		goto v
	}
	z = 9359917
w:
	U = Fn7951(m, l7, z)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l7)), 12, 1))) = b(base.B2i32(n == 0))
u:
	if l8 == 0 {
		goto x
	}
	o = *I(p.Add(a, base.MemoryEA(m, 0, 17925736, 4)))
	if o != 0 {
		goto y
	}
	A = 9359917
z:
	W = Fn7951(m, l8, A)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l8)), 12, 1))) = b(base.B2i32(o == 0))
x:
	if l9 == 0 {
		goto A
	}
	q = *I(p.Add(a, base.MemoryEA(m, 0, 17926704, 4)))
	if q != 0 {
		goto B
	}
	C = 9359917
C:
	Y = Fn7951(m, l9, C)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l9)), 12, 1))) = b(base.B2i32(q == 0))
A:
	if l10 == 0 {
		goto D
	}
	af = i(*B(p.Add(a, k[20])))
	*B(p.Add(a, base.MemoryEA(m, v(u(l10)), 0, 1))) = b(af)
D:
	if l11 == 0 {
		goto E
	}
	ag = *I(p.Add(a, k[21]))
	*I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4))) = ag
E:
	ah = 0
	ai = i(*B(p.Add(a, base.MemoryEA(m, 0, 17926708, 1))))
	base.AtomicStore32_8(m, ah, i(17926724), ai)
	aj = *I(p.Add(a, k[22]))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4)))
	m.T0[ak].(func(*base.Module, i))(m, 17907340)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto F
	}
	return
b:
	return
a:
	aa = i(m.ExcTag)
	an = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ab = *I(p.Add(a, base.MemoryEA(m, 0, 17907340, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4)))
	m.T0[ac].(func(*base.Module, i))(m, 17907340)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto G
	}
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(an)
		m.ExcPending = 1
	}
	goto b
d:
	r = d
	goto e
g:
	s = e
	goto h
j:
	t = f
	goto k
m:
	w = g
	goto n
p:
	x = h
	goto q
s:
	y = l
	goto t
v:
	z = n
	goto w
y:
	A = o
	goto z
B:
	C = q
	goto C
G:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn27632(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var U, c, l, V, W, X, Y, z, Z, aa, A, ab, ac, f, ad, ae i
	var af, ag, ah, ai, n, aj, o, ak, al, q, am, C, an, D, ao, ap i
	var aq, E, ar, F, as, at, au, g, av, G, aw, r, ax, k, J, s i
	var K, ay, t, L, w, az, aA, aB, aC, aD, aE, N, aF, d i
	var aG, O, x, e, P, Q, R, y, S, T j
	U = m.G0
	c = U - 848
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if l == 0 {
		goto d
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 84, 4)))
	X = m.T0[W].(func(*base.Module, i) i)(m, l)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if X != 0 {
		goto f
	}
	z = 80
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 552, 4))) = z
	*I(p.Add(a, v(u(c))+544)) = z
	Z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 556, 1))) = b(Z)
	aa = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+548)) = aa
	*I(p.Add(a, v(u(c))+540)) = c + 560
	A = *I(p.Add(a, v(u(l2))+4))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 144, 4)))
	f = m.T0[ac].(func(*base.Module, i, i) i)(m, A, c+540)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if f != 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = 0
h:
	aE = i(*B(p.Add(a, v(u(c))+556)))
	if aE != 1 {
		goto d
	}
	N = 0
	*I(p.Add(a, v(u(c))+552)) = N
	*B(p.Add(a, v(u(c))+556)) = b(N)
	aF = *I(p.Add(a, v(u(c))+540))
	Fn9058(m, aF)
	a = m.M
d:
	d = 0
c:
	m.G0 = c + 848
	return d
f:
	F = *I(p.Add(a, v(u(l2))+4))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 132, 4)))
	O = m.T0[at].(func(*base.Module, i) j)(m, F)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	g = Fn52007(m, base.I32_wrap_i64(O), 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = g
	if g != 0 {
		goto i
	}
	x = base.I64_extend32_s(O)
	G = c + 560
	aw = m.G0
	r = aw - 16
	m.G0 = r
	if -1 < x {
		e = x
		k = G
		goto j
	}
	ax = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))) = b(ax)
	e = 0 - x
	k = c + 561
j:
	J = Fn65655(m, r+15, e)
	a = m.M
	s = k + J
	if J&1 != 0 {
		goto k
	}
	t = s
	R = e
l:
	if u(t) <= u(k) {
		goto m
	}
	L = t
	y = R
n:
	w = L + -2
	S = 100
	T = base.I64_div_u_s(y, S)
	az = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(y-T*S)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 2))) = h(az)
	if u(k) < u(w) {
		L = w
		y = T
		goto n
	}
m:
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(aA)
	m.G0 = r + 16
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = c + 560
	Fn52178(m, 1115, 0, c+16)
	a = m.M
	aB = m.ExcPending
	if aB == 0 {
		d = 1
		goto c
	}
b:
	return 0
a:
	ap = i(m.ExcTag)
	aG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 556, 1))))
	if aq != 1 {
		goto o
	}
	E = 0
	*I(p.Add(a, v(u(c))+552)) = E
	*B(p.Add(a, v(u(c))+556)) = b(E)
	ar = *I(p.Add(a, v(u(c))+540))
	Fn9058(m, ar)
	a = m.M
o:
	{
		m.ExcTag = u(ap)
		m.ExcVals[0] = v(aG)
		m.ExcPending = 1
	}
	goto b
g:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	ah = Fn25226(m, c+24, 512, ae, af, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+536)) = ah
	base.MemoryFill(m, c+652, i(0), i(196))
	n = Fn52009(m, c+24, 32, 0, c+652)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = n
	if n != 0 {
		D = n
		goto e
	}
	o = Fn22978(m, c+24)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l2))+16)) = o
	if o != 0 {
		D = o
		goto e
	}
	*I(p.Add(a, u(c))) = c + 24
	Fn52178(m, 1115, 0, c)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	q = 1
	am = i(*B(p.Add(a, v(u(c))+556)))
	if am != q {
		d = q
		goto c
	}
	C = 0
	*I(p.Add(a, v(u(c))+552)) = C
	*B(p.Add(a, v(u(c))+556)) = b(C)
	an = *I(p.Add(a, v(u(c))+540))
	Fn9058(m, an)
	a = m.M
	d = q
	goto c
e:
	Fn25228(m, l1, D, c+24, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto h
i:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	Fn25228(m, l1, g, aC, 0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	d = 0
	goto c
k:
	K = s + -1
	P = 10
	Q = base.I64_div_u_s(e, P)
	ay = base.I32_wrap_i64(e-Q*P) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))) = b(ay)
	t = K
	R = Q
	goto l
}
func Fn28682(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, O, c, e, P, h, B, Q, R, x, j, b, y, z, S, C i
	var T, k, l, n, D, U, o, E, d, q, r, s, V, g, t, W i
	var X, Y, Z, aa, w, A, G, H, J, K, ab, ac, L, ad, ae i
	var af f
	if l1 == 1 {
		c = 2
		goto c
	}
	if l1&(l1+-1) != 0 {
		goto h
	}
	c = l1
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(e) < u(c) {
		b = c
		goto i
	}
	if u(e) <= u(c) {
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	af = *F(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	h = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(P), af)))
	if u(e) < 3 {
		goto d
	}
	if 1 < u(base.I32_popcnt(e)) {
		goto d
	}
	if u(h) < 2 {
		goto j
	}
	B = i(1) << (uint(32-base.I32_clz(h+-1)) % 32)
k:
	x = B
l:
	if u(x) < u(c) {
		goto m
	}
	j = x
n:
	if u(e) <= u(j) {
		goto b
	}
	if j == 0 {
		goto o
	}
	b = j
i:
	if 1073741824 <= u(b) {
		goto p
	}
	y = b << 2
	z = Fn52206(m, y, 1040)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if z == 0 {
		goto q
	}
	C = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = z
	if C == 0 {
		k = z
		goto r
	}
	Fn9058(m, C)
	a = m.M
	T = *I(p.Add(a, u(l0)))
	k = T
r:
	*I(p.Add(a, v(u(l0))+4)) = b
	if y == 0 {
		goto s
	}
	base.MemoryFill(m, k, i(0), y)
s:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if l == 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	D = base.I32_popcnt(b)
	if 1 < u(D) {
		goto t
	}
	o = n & (b + -1)
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(k+o<<2)), 0, 4))) = l0 + 12
	E = *I(p.Add(a, u(l)))
	if E == 0 {
		goto b
	}
	d = E
	q = l
	r = o
u:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if 1 < u(D) {
		goto v
	}
	g = s & (b + -1)
f:
	if g != r {
		goto w
	}
	w = d
	A = r
g:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if G != 0 {
		d = G
		q = w
		r = A
		goto u
	}
b:
	return
h:
	N = Fn7927(m, l1)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		c = N
		goto c
	}
a:
	return
q:
	L = Fn9036(m, 4)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = 9706628
	Fn9040(m, L, 9706744, 3542)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	K = Fn9036(m, 4)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = 9706628
	Fn9040(m, K, 9706744, 3542)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	H = *I(p.Add(a, u(l0)))
	J = 0
	*I(p.Add(a, u(l0))) = J
	if H == J {
		goto x
	}
	Fn9058(m, H)
	a = m.M
x:
	*I(p.Add(a, v(u(l0))+4)) = 0
	goto b
d:
	Q = Fn7927(m, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	x = Q
	goto l
j:
	B = h
	goto k
m:
	j = c
	goto n
t:
	if u(n) < u(b) {
		o = n
		goto e
	}
	U = base.I32_rem_u_s(n, b)
	o = U
	goto e
v:
	if u(s) < u(b) {
		g = s
		goto f
	}
	V = base.I32_rem_u_s(s, b)
	g = V
	goto f
w:
	t = k + g<<2
	W = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if W == 0 {
		*I(p.Add(a, u(t))) = q
		w = d
		A = g
		goto g
	}
	X = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = X
	Y = *I(p.Add(a, u(t)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	*I(p.Add(a, u(d))) = Z
	aa = *I(p.Add(a, u(t)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = d
	w = q
	A = r
	goto g
}
func Fn28741(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, aE, aF, f, aG, aH, R, aI, z, aJ, aK, d, c, h, e, A i
	var S, T, U, k, C, aL, l, aM, aN, n, V, aO, W, aP, aQ, X i
	var D, Y, Z, aR, aS, aT, aU, aV, o, aa, ab, q, E, ac, ad, aW i
	var aX, aY, aZ, a0, ae, F, af, a1, a2, a3, a4, a5, ag, ah, a6, G i
	var ai, aj, ak, r, K, a7, s, a8, a9, t, al, ba, am, bb, bc, an i
	var L, ao, ap, bd, be, bf, bg, bh, w, aq, ar, x, N, as, at, bi i
	var bj, bk, bl, bm, au, O, P, y, av, aw, ax, bn, bo, ay, Q, bp i
	var g, bq, br, az, bs, bt, bu, aA, bv, bw, bx, aB, by, aC, bz, bA i
	var aD i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 604, 4)))
	aE = i(*B(p.Add(a, v(u(l0))+78)))
	if aE != 1 {
		goto g
	}
	if j != 0 {
		goto h
	}
	f = 0
i:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 96, 4)))
	if aG == 1 {
		goto j
	}
	aH = *I(p.Add(a, v(u(l0))+24))
	if aH == 0 {
		goto k
	}
	R = *I(p.Add(a, v(u(l0))+32))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 108, 4))) = R
	aI = *I(p.Add(a, v(u(l0))+24))
	z = R - aI
	*I(p.Add(a, v(u(f))+104)) = z
	*I(p.Add(a, v(u(f))+100)) = z
	aJ = *I(p.Add(a, v(u(l0))+4))
	aK = i(*B(p.Add(a, v(u(l0))+77)))
	*B(p.Add(a, base.MemoryEA(m, v(u(aJ+z)), 0, 1))) = b(aK)
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 112, 4))) = 0
j:
	d = f + 100
	c = f + 108
	h = f + 112
	e = f + 104
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	T = A - S
	if u(T) < 4 {
		q = A
		goto a
	}
	U = A
	k = S
	C = T
m:
	aL = *I(p.Add(a, v(u(l0))+4))
	l = aL + k
	aM = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 2))))
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 2, 1))))
	n = aM | aN<<16
	if n != 0 {
		goto n
	}
	*I(p.Add(a, u(d))) = k + 4
	F = 1
c:
	if F != 0 {
		goto d
	}
o:
	af = Fn28743(m, l0, l1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto e
	}
	*I(p.Add(a, v(u(f))+96)) = af
	if af == 0 {
		goto p
	}
	a2 = *I(p.Add(a, v(u(l0))+4))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a2+a3)), 0, 1))))
	*B(p.Add(a, v(u(l0))+77)) = b(a4)
	a5 = *I(p.Add(a, u(c)))
	*I(p.Add(a, v(u(l0))+32)) = a5
	return 1
g:
	if j != 0 {
		goto q
	}
	g = 0
r:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 96, 4)))
	if bq != 0 {
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 120, 4))) = 0
	br = *I(p.Add(a, v(u(l0))+36))
	*I(p.Add(a, v(u(g))+116)) = br
s:
	az = Fn28743(m, l0, l1)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto e
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 120, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aA = bt + bu
	*I(p.Add(a, v(u(g))+120)) = aA
	bv = *I(p.Add(a, v(u(l0))+36))
	bw = *I(p.Add(a, u(l1)))
	*I(p.Add(a, v(u(l0))+36)) = bv + bw
	*I(p.Add(a, v(u(g))+96)) = az
	bx = *I(p.Add(a, u(l1)))
	if bx != 16777215 {
		goto t
	}
	aB = 1
	*I(p.Add(a, v(u(g))+96)) = aB
	return aB
h:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	f = aF
	goto i
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 108, 4))) = 0
	*J(p.Add(a, v(u(f))+100)) = 0
	goto l
d:
	P = *I(p.Add(a, u(c)))
	*I(p.Add(a, v(u(l0))+32)) = P
	y = *I(p.Add(a, u(d)))
	*I(p.Add(a, v(u(l0))+24)) = P - y
	av = *I(p.Add(a, v(u(l0))+4))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ax = av + aw + 4
	*I(p.Add(a, v(u(l0))+16)) = ax
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if P == y {
		goto u
	}
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(av+y)), 0, 1))))
	*B(p.Add(a, v(u(l0))+77)) = b(bo)
u:
	ay = y - (aw + bn) + -4
	Q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ax+ay)), 0, 1))) = b(Q)
	*I(p.Add(a, v(u(f))+96)) = Q
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = ay
	return Q
a:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if E == 0 {
		ae = q
		goto v
	}
	ac = q - E
	if ac == 0 {
		goto w
	}
	ad = *I(p.Add(a, v(u(l0))+4))
	base.MemoryCopy(m, ad, ad+E, ac)
w:
	aW = *I(p.Add(a, u(c)))
	aX = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(c))) = aW - aX
	aY = *I(p.Add(a, u(d)))
	aZ = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(d))) = aY - aZ
	*I(p.Add(a, u(e))) = 0
	a0 = *I(p.Add(a, u(c)))
	ae = a0
v:
	*I(p.Add(a, v(u(l0))+36)) = ae
	F = 0
	goto c
x:
	q = o
	goto a
n:
	V = n + 4
	if u(C) < u(V) {
		q = U
		goto a
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if aO == 0 {
		goto y
	}
	W = C + -4
	if W == 0 {
		goto z
	}
	base.MemoryCopy(m, l, l+4, W)
z:
	aP = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = aP + n
	aQ = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(c))) = aQ + -4
A:
	if n == 16777215 {
		goto B
	}
	*I(p.Add(a, u(h))) = 0
	F = 1
	goto c
y:
	*I(p.Add(a, u(d))) = V + k
	goto A
B:
	*I(p.Add(a, u(h))) = 4
	X = *I(p.Add(a, u(c)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if D == 0 {
		o = X
		goto C
	}
	Y = X - D
	if Y == 0 {
		goto D
	}
	Z = *I(p.Add(a, v(u(l0))+4))
	base.MemoryCopy(m, Z, Z+D, Y)
D:
	aR = *I(p.Add(a, u(c)))
	aS = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(c))) = aR - aS
	aT = *I(p.Add(a, u(d)))
	aU = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(d))) = aT - aU
	*I(p.Add(a, u(e))) = 0
	aV = *I(p.Add(a, u(c)))
	o = aV
C:
	aa = *I(p.Add(a, u(d)))
	ab = o - aa
	if 3 < u(ab) {
		U = o
		k = aa
		C = ab
		goto m
	}
	goto x
e:
	return 0
p:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if ag == -1 {
		ah = 0
		*I(p.Add(a, v(u(f))+96)) = ah
		return ah
	}
	a6 = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(c))) = a6 + ag
	G = *I(p.Add(a, u(c)))
	ai = *I(p.Add(a, u(d)))
	aj = G - ai
	if u(aj) < 4 {
		x = G
		goto b
	}
	ak = G
	r = ai
	K = aj
E:
	a7 = *I(p.Add(a, v(u(l0))+4))
	s = a7 + r
	a8 = i(*H(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 2))))
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 2, 1))))
	t = a8 | a9<<16
	if t != 0 {
		goto F
	}
	*I(p.Add(a, u(d))) = r + 4
	O = 1
f:
	if O == 0 {
		goto o
	}
	goto d
b:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if N == 0 {
		au = x
		goto G
	}
	as = x - N
	if as == 0 {
		goto H
	}
	at = *I(p.Add(a, v(u(l0))+4))
	base.MemoryCopy(m, at, at+N, as)
H:
	bi = *I(p.Add(a, u(c)))
	bj = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(c))) = bi - bj
	bk = *I(p.Add(a, u(d)))
	bl = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(d))) = bk - bl
	*I(p.Add(a, u(e))) = 0
	bm = *I(p.Add(a, u(c)))
	au = bm
G:
	*I(p.Add(a, v(u(l0))+36)) = au
	O = 0
	goto f
I:
	x = w
	goto b
F:
	al = t + 4
	if u(K) < u(al) {
		x = ak
		goto b
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if ba == 0 {
		goto J
	}
	am = K + -4
	if am == 0 {
		goto K
	}
	base.MemoryCopy(m, s, s+4, am)
K:
	bb = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = bb + t
	bc = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(c))) = bc + -4
L:
	if t == 16777215 {
		goto M
	}
	*I(p.Add(a, u(h))) = 0
	O = 1
	goto f
J:
	*I(p.Add(a, u(d))) = al + r
	goto L
M:
	*I(p.Add(a, u(h))) = 4
	an = *I(p.Add(a, u(c)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if L == 0 {
		w = an
		goto N
	}
	ao = an - L
	if ao == 0 {
		goto O
	}
	ap = *I(p.Add(a, v(u(l0))+4))
	base.MemoryCopy(m, ap, ap+L, ao)
O:
	bd = *I(p.Add(a, u(c)))
	be = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(c))) = bd - be
	bf = *I(p.Add(a, u(d)))
	bg = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(d))) = bf - bg
	*I(p.Add(a, u(e))) = 0
	bh = *I(p.Add(a, u(c)))
	w = bh
N:
	aq = *I(p.Add(a, u(d)))
	ar = w - aq
	if 3 < u(ar) {
		ak = w
		r = aq
		K = ar
		goto E
	}
	goto I
q:
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	g = bp
	goto r
t:
	if az != 0 {
		aD = 1
		goto P
	}
	by = *I(p.Add(a, v(u(g))+116))
	*I(p.Add(a, v(u(l0))+36)) = by
	*I(p.Add(a, u(l1))) = aA
	aC = 0
	*I(p.Add(a, v(u(g))+96)) = aC
	bz = *I(p.Add(a, v(u(l0))+4))
	bA = *I(p.Add(a, v(u(l0))+36))
	*I(p.Add(a, v(u(l0))+16)) = bz + bA
	aD = aC
P:
	return aD
}
func Fn28744(m *base.Module, l0 int32) int32 {
	a := m.M
	var aS, c, V, aT, aU, aV, W, aW, aX, aY, aZ, D, X, a0, Y, Z i
	var a1, E, aa, d, e, F, h, G, ab, ac, ad, n, J, a2, o, a3 i
	var a4, q, ae, a5, af, a6, a7, ag, K, ah, ai, a8, a9, ba, bb, bc i
	var r, aj, ak, s, L, al, am, bd, be, bf, bg, bh, an, N, ao, ap i
	var bi, aq, ar, bj, bk, bl, bm, as, bn, at, bo, bp, bq, f, g, O i
	var j, P, au, av, aw, t, Q, br, w, bs, bt, x, ax, bu, ay, bv i
	var bw, az, R, aA, aB, bx, by, bz, bA, bB, y, aC, aD, z, S, aE i
	var aF, bC, bD, bE, bF, bG, aG, T, U, A, aH, aI, aJ, bH, bI, aK i
	var bJ, aL, bK, aM, aN, bL, aO, aP, C, bM, aQ, k, bN, aR, bO, l i
	_ = aX
	aS = m.G0
	c = aS - 32
	m.G0 = c
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 320, 4)))
	aU = m.T0[aT].(func(*base.Module, i) i)(m, V)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU != 0 {
		goto i
	}
	W = *I(p.Add(a, u(l0)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 328, 4)))
	aX = m.T0[aW].(func(*base.Module, i, i) i)(m, W, 1)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
i:
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 78, 1))))
	if aZ != 1 {
		goto j
	}
	D = 0
	X = *I(p.Add(a, v(u(l0))+24))
	if X == D {
		E = D
		aa = D
		goto k
	}
	a0 = *I(p.Add(a, v(u(l0))+4))
	Y = *I(p.Add(a, v(u(l0))+32))
	Z = Y - X
	a1 = i(*B(p.Add(a, v(u(l0))+77)))
	*B(p.Add(a, base.MemoryEA(m, v(u(a0+Z)), 0, 1))) = b(a1)
	E = Z
	aa = Y
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = E
	*I(p.Add(a, v(u(c))+20)) = E
	*I(p.Add(a, v(u(c))+16)) = aa
	*I(p.Add(a, v(u(c))+12)) = 0
	d = c + 24
	e = c + 16
	F = c + 12
	h = c + 20
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ac = G - ab
	if u(ac) < 4 {
		s = G
		goto c
	}
	ad = G
	n = ab
	J = ac
l:
	a2 = *I(p.Add(a, v(u(l0))+4))
	o = a2 + n
	a3 = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))))
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 2, 1))))
	q = a3 | a4<<16
	if q != 0 {
		goto m
	}
	*I(p.Add(a, u(d))) = n + 4
	N = 1
e:
	if N != 0 {
		goto f
	}
n:
	ao = -1
	ap = Fn28745(m, l0, c+28)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if ap == -1 {
		l = ao
		goto b
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 604, 4)))
	if aq != 0 {
		goto o
	}
	ar = 0
p:
	bj = *I(p.Add(a, v(u(l0))+4))
	bk = *I(p.Add(a, v(u(l0))+36))
	bl = Fn52173(m, ar, bj+bk, ap, c+28)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl == 0 {
		goto q
	}
	as = 1157
	*I(p.Add(a, v(u(l0))+80)) = as
	bn = 2
	*B(p.Add(a, v(u(l0))+84)) = b(bn)
	at = 0
	Fn52178(m, as, at, at)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	l = ao
b:
	m.G0 = c + 32
	return l
a:
	return 0
j:
	aL = Fn28745(m, l0, c+28)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aM = *I(p.Add(a, v(u(l0))+36))
	if aL != 16777215 {
		k = aL
		goto r
	}
	aN = 0
s:
	bL = *I(p.Add(a, v(u(l0))+36))
	aO = 16777215
	*I(p.Add(a, v(u(l0))+36)) = bL + aO
	aP = aN + aO
	C = Fn28745(m, l0, c+28)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if C == 16777215 {
		aN = aP
		goto s
	}
	if C == -1 {
		aQ = C
		goto t
	}
	aQ = C + aP
t:
	*I(p.Add(a, v(u(l0))+36)) = aM
	k = aQ
r:
	bN = *I(p.Add(a, v(u(l0))+4))
	aR = bN + aM
	*I(p.Add(a, v(u(l0))+16)) = aR
	if k == -1 {
		l = k
		goto b
	}
	bO = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aR+k)), 0, 1))) = b(bO)
	l = k
	goto b
f:
	U = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, v(u(l0))+32)) = U
	A = *I(p.Add(a, v(u(c))+24))
	*I(p.Add(a, v(u(l0))+24)) = U - A
	aH = *I(p.Add(a, v(u(l0))+4))
	aI = *I(p.Add(a, v(u(c))+20))
	aJ = aH + aI + 4
	*I(p.Add(a, v(u(l0))+16)) = aJ
	bH = *I(p.Add(a, v(u(c))+12))
	if U == A {
		goto u
	}
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(aH+A)), 0, 1))))
	*B(p.Add(a, v(u(l0))+77)) = b(bI)
u:
	aK = A - (aI + bH) + -4
	bJ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aJ+aK)), 0, 1))) = b(bJ)
	l = aK
	goto b
c:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if L == 0 {
		an = s
		goto v
	}
	al = s - L
	if al == 0 {
		goto w
	}
	am = *I(p.Add(a, v(u(l0))+4))
	base.MemoryCopy(m, am, am+L, al)
w:
	bd = *I(p.Add(a, u(e)))
	be = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(e))) = bd - be
	bf = *I(p.Add(a, u(d)))
	bg = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(d))) = bf - bg
	*I(p.Add(a, u(h))) = 0
	bh = *I(p.Add(a, u(e)))
	an = bh
v:
	*I(p.Add(a, v(u(l0))+36)) = an
	N = 0
	goto e
x:
	s = r
	goto c
m:
	ae = q + 4
	if u(J) < u(ae) {
		s = ad
		goto c
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if a5 == 0 {
		goto y
	}
	af = J + -4
	if af == 0 {
		goto z
	}
	base.MemoryCopy(m, o, o+4, af)
z:
	a6 = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = a6 + q
	a7 = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = a7 + -4
A:
	if q == 16777215 {
		goto B
	}
	*I(p.Add(a, u(F))) = 0
	N = 1
	goto e
y:
	*I(p.Add(a, u(d))) = ae + n
	goto A
B:
	*I(p.Add(a, u(F))) = 4
	ag = *I(p.Add(a, u(e)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if K == 0 {
		r = ag
		goto C
	}
	ah = ag - K
	if ah == 0 {
		goto D
	}
	ai = *I(p.Add(a, v(u(l0))+4))
	base.MemoryCopy(m, ai, ai+K, ah)
D:
	a8 = *I(p.Add(a, u(e)))
	a9 = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(e))) = a8 - a9
	ba = *I(p.Add(a, u(d)))
	bb = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(d))) = ba - bb
	*I(p.Add(a, u(h))) = 0
	bc = *I(p.Add(a, u(e)))
	r = bc
C:
	aj = *I(p.Add(a, u(d)))
	ak = r - aj
	if 3 < u(ak) {
		ad = r
		n = aj
		J = ak
		goto l
	}
	goto x
q:
	bp = *I(p.Add(a, v(u(c))+16))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	*I(p.Add(a, v(u(c))+16)) = bp + bq
	f = c + 24
	g = c + 16
	O = c + 12
	j = c + 20
	P = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	av = P - au
	if u(av) < 4 {
		z = P
		goto d
	}
	aw = P
	t = au
	Q = av
E:
	br = *I(p.Add(a, v(u(l0))+4))
	w = br + t
	bs = i(*H(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 2))))
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 2, 1))))
	x = bs | bt<<16
	if x != 0 {
		goto F
	}
	*I(p.Add(a, u(f))) = t + 4
	T = 1
g:
	if T == 0 {
		goto n
	}
	goto f
o:
	ar = aq + 52
	goto p
d:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if S == 0 {
		aG = z
		goto G
	}
	aE = z - S
	if aE == 0 {
		goto H
	}
	aF = *I(p.Add(a, v(u(l0))+4))
	base.MemoryCopy(m, aF, aF+S, aE)
H:
	bC = *I(p.Add(a, u(g)))
	bD = *I(p.Add(a, u(j)))
	*I(p.Add(a, u(g))) = bC - bD
	bE = *I(p.Add(a, u(f)))
	bF = *I(p.Add(a, u(j)))
	*I(p.Add(a, u(f))) = bE - bF
	*I(p.Add(a, u(j))) = 0
	bG = *I(p.Add(a, u(g)))
	aG = bG
G:
	*I(p.Add(a, v(u(l0))+36)) = aG
	T = 0
	goto g
h:
	z = y
	goto d
F:
	ax = x + 4
	if u(Q) < u(ax) {
		z = aw
		goto d
	}
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if bu == 0 {
		goto I
	}
	ay = Q + -4
	if ay == 0 {
		goto J
	}
	base.MemoryCopy(m, w, w+4, ay)
J:
	bv = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(f))) = bv + x
	bw = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = bw + -4
K:
	if x == 16777215 {
		goto L
	}
	*I(p.Add(a, u(O))) = 0
	T = 1
	goto g
I:
	*I(p.Add(a, u(f))) = ax + t
	goto K
L:
	*I(p.Add(a, u(O))) = 4
	az = *I(p.Add(a, u(g)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if R == 0 {
		y = az
		goto M
	}
	aA = az - R
	if aA == 0 {
		goto N
	}
	aB = *I(p.Add(a, v(u(l0))+4))
	base.MemoryCopy(m, aB, aB+R, aA)
N:
	bx = *I(p.Add(a, u(g)))
	by = *I(p.Add(a, u(j)))
	*I(p.Add(a, u(g))) = bx - by
	bz = *I(p.Add(a, u(f)))
	bA = *I(p.Add(a, u(j)))
	*I(p.Add(a, u(f))) = bz - bA
	*I(p.Add(a, u(j))) = 0
	bB = *I(p.Add(a, u(g)))
	y = bB
M:
	aC = *I(p.Add(a, u(f)))
	aD = y - aC
	if 3 < u(aD) {
		aw = y
		t = aC
		Q = aD
		goto E
	}
	goto h
	goto h
}
func Fn28819(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, A, c, C, D, e, n, f, o, E, F, q, r, G, H, J i
	var K, L, N, g, O, P, Q, R, S, h, T, U, V, s, t, W i
	var X, Y, w, Z, aa, d, x, k, y, ab, z, ac i
	var ad, ae j
	_, _ = C, H
	l = 0
	A = m.G0
	c = A - 160
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 1))) = b(l)
	*I(p.Add(a, v(u(c))+72)) = 80
	*I(p.Add(a, v(u(c))+68)) = 15060140
	*I(p.Add(a, v(u(c))+64)) = l
	*I(p.Add(a, v(u(c))+60)) = c + 77
	C = Fn28991(m, l0, c+60)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(c))+64))
	if u(e) < 251 {
		f = 1
		goto d
	}
	if u(e) < 65536 {
		f = 3
		goto d
	}
	if u(e) < 16777216 {
		goto g
	}
	n = 9
h:
	f = n
d:
	o = e + f + 1
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	if E == 2 {
		y = o
		goto i
	}
	*I(p.Add(a, v(u(c))+64)) = 0
	F = m.G1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(F+384)), 0, 4)))
	r = 1
	*B(p.Add(a, v(u(c))+48)) = b(r)
	*B(p.Add(a, v(u(c))+28)) = b(r)
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	*I(p.Add(a, v(u(c))+24)) = G
	*I(p.Add(a, v(u(c))+20)) = q
	*I(p.Add(a, v(u(c))+16)) = 10839184
	H = Fn28890(m, c+24, c+16, c+60)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto j
	}
	R = i(*B(p.Add(a, v(u(c))+48)))
	if R != 1 {
		goto b
	}
	S = i(*B(p.Add(a, v(u(c))+28)))
	if S&1 != 0 {
		goto b
	}
	h = *I(p.Add(a, v(u(c))+24))
	if h == 0 {
		goto b
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	m.T0[U].(func(*base.Module, i))(m, h)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto e
	}
b:
	s = *I(p.Add(a, v(u(c))+64))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 1504, 4)))
	if u(s) <= u(t) {
		d = s
		goto k
	}
	*I(p.Add(a, v(u(c))+4)) = t
	*I(p.Add(a, u(c))) = 367165
	Fn52178(m, 1301, 0, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aa = *I(p.Add(a, v(u(c))+64))
	d = aa
k:
	if 251 <= u(d) {
		goto l
	}
	k = 1
f:
	y = d + o + k
i:
	ab = i(*B(p.Add(a, v(u(c))+76)))
	if ab != 1 {
		goto m
	}
	z = 0
	*I(p.Add(a, v(u(c))+72)) = z
	*B(p.Add(a, v(u(c))+76)) = b(z)
	ac = *I(p.Add(a, v(u(c))+60))
	Fn9058(m, ac)
	a = m.M
m:
	m.G0 = c + 160
	return y
a:
	X = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 1))))
	if Y != 1 {
		goto n
	}
	w = 0
	*I(p.Add(a, v(u(c))+72)) = w
	*B(p.Add(a, v(u(c))+76)) = b(w)
	Z = *I(p.Add(a, v(u(c))+60))
	Fn9058(m, Z)
	a = m.M
n:
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(ae)
		m.ExcPending = 1
	}
e:
	return 0
g:
	n = 4
	goto h
j:
	K = i(m.ExcTag)
	ad = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 1))))
	if L != 1 {
		goto c
	}
	N = i(*B(p.Add(a, v(u(c))+28)))
	if N&1 != 0 {
		goto c
	}
	g = *I(p.Add(a, v(u(c))+24))
	if g == 0 {
		goto c
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	m.T0[P].(func(*base.Module, i))(m, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto e
	}
c:
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(ad)
		m.ExcPending = 1
	}
	goto a
l:
	if !(65536 <= u(d)) {
		k = 3
		goto f
	}
	if u(d) < 16777216 {
		goto o
	}
	x = 9
p:
	k = x
	goto f
o:
	x = 4
	goto p
}
func Fn30567(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var a6, c, a7, a8, a9, V, W, X, ba, bb, Y, Z, aa, bc, bd, ab i
	var ac, be, bf, ad, bg, bh, bi, z, L, ae, f, r, af, bj, N, bk i
	var bl, s, ag, bm, bn, l, bo, n, bp, ah, bq, br, bs, ai, bt, bu i
	var bv, bw, t, bx, h, aj, ak, by, bz, bA, A, O, P, g, al, am i
	var bB, an, C, bC, ao, E, ap, aq, ar, bD, as, at, au, av, bE, aw i
	var ax, bF, ay, az, aA, bG, F, bH, e, G, aB, bI, bJ, bK, o, bL i
	var bM, aC, aD, bN, aE, bO, Q, H, bP, bQ, w, aF, bR, aG, bS, bT i
	var aH, bU, aI, bV, bW, bX, bY, q, aJ, bZ, b0, b1, b2, b3, aK, b4 i
	var b5, aL, b6, b7, b8, b9, aM, ca, R, S, cb, aN, aO, cc, aP, k i
	var cd, ce, aQ, cf, T, U, cg, aR, ch, aS, ci, x, y, cj, ck, cl i
	var cm, cn, aT, K, aU, aV, co, aW, aX, aY, aZ i
	var cp, cq, cr j
	var cs, ct, a0, cu, a1, a2, cv, a3, cw, a4, cx, a5 d
	_ = bv
	a6 = m.G0
	c = a6 - 32
	m.G0 = c
	Fn34391(m, l0, l2, l3)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = Fn34392(m, l0, l1, l4)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	X = V + i(u(W)>>2)&1073741820
	ba = *I(p.Add(a, v(u(l0))+8))
	if ba != V {
		goto n
	}
	Y = 0
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = Y
	*I(p.Add(a, u(c))) = X
	Z = c + 20
	aa = *I(p.Add(a, v(u(l0))+4))
	bc = *I(p.Add(a, v(u(l0))+16))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	ab = bc + bd
	ac = aa + i(u(ab)>>2)&1073741820
	be = *I(p.Add(a, v(u(l0))+8))
	if be != aa {
		goto p
	}
	ad = 0
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4))) = ad
	*I(p.Add(a, u(Z))) = ac
	bg = *I(p.Add(a, u(c)))
	bh = *I(p.Add(a, v(u(c))+4))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	z = bg
	L = bh
	ae = 0
r:
	f = L
	r = ae
	af = L + -3968
s:
	if f != bi {
		goto t
	}
	Fn34393(m, l0, l1, l2, l3, l5)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	N = c + 24
	*I(p.Add(a, v(u(c))+20)) = N
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = 0
	Fn33105(m, l0, c+20, c)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto f
	}
	bl = *I(p.Add(a, v(u(c))+20))
	s = bl
u:
	if s != N {
		goto v
	}
	if a8 == 0 {
		goto g
	}
	ag = 8
	cp = *J(p.Add(a, base.MemoryEA(m, v(u(l5+ag)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+ag)), 0, 8))) = cp
	cq = *J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	*J(p.Add(a, u(c))) = cq
	Fn34394(m, l1, l0, 2, l2, l3, c)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto f
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	l = bn
w:
	if l == l1+4 {
		goto x
	}
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	n = bo
h:
	if n != l+24 {
		goto y
	}
	bp = Fn31077(m, l)
	a = m.M
	l = bp
	goto w
a:
	return
n:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	Y = bb + W&15*248
	goto o
p:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	ad = bf + ab&15*248
	goto q
z:
	aX = z + 4
	*I(p.Add(a, u(c))) = aX
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	*I(p.Add(a, v(u(c))+4)) = aY
	z = aX
	L = aY
	ae = K
	goto r
t:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f+40)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f+144)), 0, 4)))
	if x|y == 0 {
		goto b
	}
	if x != 1 {
		goto A
	}
	if y == 1 {
		goto b
	}
A:
	if x != 3 {
		goto B
	}
	if y == 3 {
		goto b
	}
B:
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(f+44)), 0, 4)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(f+148)), 0, 4)))
	if cj != ck {
		goto d
	}
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(f+32)), 0, 4)))
	if 0 < cl {
		goto d
	}
	if x != 2 {
		goto b
	}
	if y == 2 {
		goto d
	}
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(f+32)), 0, 4))) = -1
	cm = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f+36)), 0, 1))) = b(cm)
	K = r
i:
	aU = 248
	aV = f + aU
	*I(p.Add(a, v(u(c))+4)) = aV
	co = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	aW = af + aU
	if co != aW {
		f = aV
		r = K
		af = aW
		goto s
	}
	goto z
f:
	ch = i(m.ExcTag)
	cr = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aS = c + 20
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 4, 4)))
	Fn33492(m, aS, ci)
	a = m.M
	{
		m.ExcTag = u(ch)
		m.ExcVals[0] = v(cr)
		m.ExcPending = 1
	}
	goto a
v:
	aO = s + 28
	cc = m.G0
	aP = 32
	k = cc - aP
	m.G0 = k
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 4, 4)))
	ce = *I(p.Add(a, u(aO)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 4))) = l5
	*I(p.Add(a, v(u(k))+20)) = l4
	*I(p.Add(a, v(u(k))+16)) = l3
	*I(p.Add(a, v(u(k))+12)) = l2
	*I(p.Add(a, v(u(k))+8)) = l0
	Fn34456(m, ce, cd, k+8)
	a = m.M
	m.G0 = k + aP
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if aQ == 0 {
		goto C
	}
	cf = Fn31424(m, aQ)
	a = m.M
	aR = cf
D:
	s = aR
	goto u
g:
	bw = *I(p.Add(a, v(u(c))+20))
	t = bw
E:
	if t != N {
		goto F
	}
	if r&1 == 0 {
		goto j
	}
	bx = m.G0
	h = bx - 16
	m.G0 = h
	Fn33102(m, h+8, l0)
	a = m.M
	Fn33103(m, h, l0)
	a = m.M
	aj = *I(p.Add(a, v(u(l0))+4))
	ak = *I(p.Add(a, v(u(l0))+16))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	bz = *I(p.Add(a, v(u(h))+4))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	A = by
	O = bA
G:
	P = 0
H:
	g = O + P
	if g == bz {
		goto I
	}
	al = g + 88
	cs = *D(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8)))
	if base.F64_ne(cs, d(0)) != 0 {
		goto c
	}
	am = g + 192
	ct = *D(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8)))
	if base.F64_ne(ct, d(0)) != 0 {
		goto c
	}
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(g+100)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(g+104)), 0, 4)))
	if an == -1 {
		goto J
	}
	C = an
K:
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(g+204)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(g+208)), 0, 4)))
	if ao == -1 {
		goto L
	}
	E = ao
M:
	if C == E {
		goto c
	}
	if E|C < 0 {
		goto c
	}
	a0 = *D(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 8)))
	ap = ak + C
	aq = 2
	ar = 1073741820
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(aj+i(u(ap)>>(uint(aq)%32))&ar)), 0, 4)))
	as = 15
	at = 248
	au = bD + ap&as*at
	cu = *D(p.Add(a, base.MemoryEA(m, v(u(au)), 8, 8)))
	a1 = base.F64_sub(a0, cu)
	a2 = *D(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 8)))
	cv = *D(p.Add(a, base.MemoryEA(m, v(u(au)), 16, 8)))
	a3 = base.F64_sub(a2, cv)
	*D(p.Add(a, u(al))) = base.F64_add(base.F64_mul(a1, a1), base.F64_mul(a3, a3))
	av = ak + E
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(aj+i(u(av)>>(uint(aq)%32))&ar)), 0, 4)))
	aw = bE + av&as*at
	cw = *D(p.Add(a, base.MemoryEA(m, v(u(aw)), 8, 8)))
	a4 = base.F64_sub(a0, cw)
	cx = *D(p.Add(a, base.MemoryEA(m, v(u(aw)), 16, 8)))
	a5 = base.F64_sub(a2, cx)
	*D(p.Add(a, u(am))) = base.F64_add(base.F64_mul(a4, a4), base.F64_mul(a5, a5))
c:
	ax = 248
	*I(p.Add(a, v(u(h))+12)) = g + ax
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	ay = P + ax
	if 3968-O+bF != ay {
		P = ay
		goto H
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	*I(p.Add(a, v(u(h))+12)) = az
	A = A + 4
	O = az
	goto G
x:
	Fn33332(m, l0, l1)
	a = m.M
	Fn33333(m, l1, l0)
	a = m.M
	goto g
y:
	ah = Fn31077(m, n)
	a = m.M
	bq = *I(p.Add(a, v(u(l0))+4))
	br = *I(p.Add(a, v(u(l0))+16))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	ai = br + bs
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bq+i(u(ai)>>2)&1073741820)), 0, 4)))
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(bt+ai&15*248)), 36, 1))))
	if bu != 1 {
		n = ah
		goto h
	}
	bv = Fn31315(m, l+20, n)
	a = m.M
	n = ah
	goto h
F:
	F = t + 28
	bH = m.G0
	e = bH - 16
	m.G0 = e
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	if G == aB {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = 0
	*I(p.Add(a, v(u(e))+4)) = G
	*I(p.Add(a, u(e))) = G
	bI = base.I32_div_s(aB-G, i(20))
	*I(p.Add(a, v(u(e))+8)) = bI
	Fn33334(m, e)
	a = m.M
	bJ = *I(p.Add(a, v(u(F))+4))
	bK = *I(p.Add(a, u(F)))
	o = bK
N:
	if o == bJ {
		goto k
	}
	bL = *I(p.Add(a, v(u(l0))+4))
	bM = *I(p.Add(a, v(u(l0))+16))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aD = bM + aC
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bL+i(u(aD)>>2)&1073741820)), 0, 4)))
	aE = bN + aD&15*248
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	Q = aE + bO*104
	H = Q + 40
	bP = *I(p.Add(a, v(u(e))+4))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 0, 4)))
	if aC != bQ {
		goto l
	}
	Fn33334(m, e)
	a = m.M
l:
	w = *I(p.Add(a, v(u(e))+4))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 32, 4)))
	if aF < 1 {
		q = w
		goto e
	}
	bR = *I(p.Add(a, u(o)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if bR == aG {
		q = w
		goto e
	}
	bS = *I(p.Add(a, v(u(l0))+4))
	bT = *I(p.Add(a, v(u(l0))+16))
	aH = bT + aG
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(bS+i(u(aH)>>2)&1073741820)), 0, 4)))
	aI = bU + aH&15*248
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 32, 4)))
	if aF != bV {
		q = w
		goto e
	}
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	bX = Fn29684(m, Q+44, aI+bW*104+44)
	a = m.M
	if bX != 0 {
		goto O
	}
	bY = *I(p.Add(a, v(u(e))+4))
	q = bY
e:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 60, 4))) = aJ
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 16, 4)))
	*I(p.Add(a, v(u(H))+56)) = b0
	b1 = *I(p.Add(a, v(u(H))+16))
	b2 = *I(p.Add(a, v(u(l0))+4))
	b3 = *I(p.Add(a, v(u(l0))+16))
	aK = aJ + b3
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b2+i(u(aK)>>2)&1073741820)), 0, 4)))
	b5 = *I(p.Add(a, v(u(q))+4))
	aL = b4 + aK&15*248 + b5*104
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 56, 4)))
	if b1 != b6 {
		goto m
	}
	aZ = 64
	b7 = Fn29606(m, Q+aZ, aL+aZ)
	a = m.M
	if b7 == 0 {
		goto m
	}
	b8 = *I(p.Add(a, v(u(e))+4))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 64, 4))) = b9
m:
	o = o + 20
	goto N
j:
	aA = c + 20
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 4, 4)))
	Fn33492(m, aA, bG)
	a = m.M
	m.G0 = c + 32
	return
I:
	m.G0 = h + 16
	goto j
J:
	C = bB
	goto K
L:
	E = bC
	goto M
P:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if aM == 0 {
		goto Q
	}
	ca = Fn31424(m, aM)
	a = m.M
	aN = ca
R:
	t = aN
	goto E
k:
	m.G0 = e + 16
	goto P
O:
	Fn33334(m, e)
	a = m.M
	goto l
Q:
	R = t
S:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	if R != cb {
		R = S
		goto S
	}
	aN = S
	goto R
C:
	T = s
T:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4)))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	if T != cg {
		T = U
		goto T
	}
	aR = U
	goto D
d:
	cn = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+36)), 0, 1))))
	if cn != 0 {
		K = r
		goto i
	}
	aT = 4
	K = base.B2i32(x == aT)&base.B2i32(y == aT) | r
	goto i
}
func Fn30581(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var a6, c, a7, a8, a9, V, W, X, ba, bb, Y, Z, aa, bc, bd, ab i
	var ac, be, bf, ad, bg, bh, bi, z, L, ae, f, r, af, bj, N, bk i
	var bl, s, ag, bm, bn, l, bo, n, bp, ah, bq, br, bs, ai, bt, bu i
	var bv, bw, t, bx, h, aj, ak, by, bz, bA, A, O, P, g, al, am i
	var bB, an, C, bC, ao, E, ap, aq, ar, bD, as, at, au, av, bE, aw i
	var ax, bF, ay, az, aA, bG, F, bH, e, G, aB, bI, bJ, bK, o, bL i
	var bM, aC, aD, bN, aE, bO, Q, H, bP, bQ, w, aF, bR, aG, bS, bT i
	var aH, bU, aI, bV, bW, bX, bY, q, aJ, bZ, b0, b1, b2, b3, aK, b4 i
	var b5, aL, b6, b7, b8, b9, aM, ca, R, S, cb, aN, aO, cc, aP, k i
	var cd, ce, aQ, cf, T, U, cg, aR, ch, aS, ci, x, y, cj, ck, cl i
	var cm, cn, aT, K, aU, aV, co, aW, aX, aY, aZ i
	var cp, cq, cr j
	var cs, ct, a0, cu, a1, a2, cv, a3, cw, a4, cx, a5 d
	_ = bv
	a6 = m.G0
	c = a6 - 32
	m.G0 = c
	Fn34576(m, l0, l2, l3)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = Fn34577(m, l0, l1, l4)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	X = V + i(u(W)>>2)&1073741820
	ba = *I(p.Add(a, v(u(l0))+8))
	if ba != V {
		goto n
	}
	Y = 0
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = Y
	*I(p.Add(a, u(c))) = X
	Z = c + 20
	aa = *I(p.Add(a, v(u(l0))+4))
	bc = *I(p.Add(a, v(u(l0))+16))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	ab = bc + bd
	ac = aa + i(u(ab)>>2)&1073741820
	be = *I(p.Add(a, v(u(l0))+8))
	if be != aa {
		goto p
	}
	ad = 0
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4))) = ad
	*I(p.Add(a, u(Z))) = ac
	bg = *I(p.Add(a, u(c)))
	bh = *I(p.Add(a, v(u(c))+4))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	z = bg
	L = bh
	ae = 0
r:
	f = L
	r = ae
	af = L + -3968
s:
	if f != bi {
		goto t
	}
	Fn34578(m, l0, l1, l2, l3, l5)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	N = c + 24
	*I(p.Add(a, v(u(c))+20)) = N
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = 0
	Fn33105(m, l0, c+20, c)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto f
	}
	bl = *I(p.Add(a, v(u(c))+20))
	s = bl
u:
	if s != N {
		goto v
	}
	if a8 == 0 {
		goto g
	}
	ag = 8
	cp = *J(p.Add(a, base.MemoryEA(m, v(u(l5+ag)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+ag)), 0, 8))) = cp
	cq = *J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	*J(p.Add(a, u(c))) = cq
	Fn34579(m, l1, l0, 2, l2, l3, c)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto f
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	l = bn
w:
	if l == l1+4 {
		goto x
	}
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	n = bo
h:
	if n != l+24 {
		goto y
	}
	bp = Fn31077(m, l)
	a = m.M
	l = bp
	goto w
a:
	return
n:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	Y = bb + W&15*248
	goto o
p:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	ad = bf + ab&15*248
	goto q
z:
	aX = z + 4
	*I(p.Add(a, u(c))) = aX
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	*I(p.Add(a, v(u(c))+4)) = aY
	z = aX
	L = aY
	ae = K
	goto r
t:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f+40)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f+144)), 0, 4)))
	if x|y == 0 {
		goto b
	}
	if x != 1 {
		goto A
	}
	if y == 1 {
		goto b
	}
A:
	if x != 3 {
		goto B
	}
	if y == 3 {
		goto b
	}
B:
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(f+44)), 0, 4)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(f+148)), 0, 4)))
	if cj != ck {
		goto d
	}
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(f+32)), 0, 4)))
	if 0 < cl {
		goto d
	}
	if x != 2 {
		goto b
	}
	if y == 2 {
		goto d
	}
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(f+32)), 0, 4))) = -1
	cm = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f+36)), 0, 1))) = b(cm)
	K = r
i:
	aU = 248
	aV = f + aU
	*I(p.Add(a, v(u(c))+4)) = aV
	co = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	aW = af + aU
	if co != aW {
		f = aV
		r = K
		af = aW
		goto s
	}
	goto z
f:
	ch = i(m.ExcTag)
	cr = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aS = c + 20
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 4, 4)))
	Fn33492(m, aS, ci)
	a = m.M
	{
		m.ExcTag = u(ch)
		m.ExcVals[0] = v(cr)
		m.ExcPending = 1
	}
	goto a
v:
	aO = s + 28
	cc = m.G0
	aP = 32
	k = cc - aP
	m.G0 = k
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 4, 4)))
	ce = *I(p.Add(a, u(aO)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 4))) = l5
	*I(p.Add(a, v(u(k))+20)) = l4
	*I(p.Add(a, v(u(k))+16)) = l3
	*I(p.Add(a, v(u(k))+12)) = l2
	*I(p.Add(a, v(u(k))+8)) = l0
	Fn34604(m, ce, cd, k+8)
	a = m.M
	m.G0 = k + aP
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if aQ == 0 {
		goto C
	}
	cf = Fn31424(m, aQ)
	a = m.M
	aR = cf
D:
	s = aR
	goto u
g:
	bw = *I(p.Add(a, v(u(c))+20))
	t = bw
E:
	if t != N {
		goto F
	}
	if r&1 == 0 {
		goto j
	}
	bx = m.G0
	h = bx - 16
	m.G0 = h
	Fn33102(m, h+8, l0)
	a = m.M
	Fn33103(m, h, l0)
	a = m.M
	aj = *I(p.Add(a, v(u(l0))+4))
	ak = *I(p.Add(a, v(u(l0))+16))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	bz = *I(p.Add(a, v(u(h))+4))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	A = by
	O = bA
G:
	P = 0
H:
	g = O + P
	if g == bz {
		goto I
	}
	al = g + 88
	cs = *D(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8)))
	if base.F64_ne(cs, d(0)) != 0 {
		goto c
	}
	am = g + 192
	ct = *D(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8)))
	if base.F64_ne(ct, d(0)) != 0 {
		goto c
	}
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(g+100)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(g+104)), 0, 4)))
	if an == -1 {
		goto J
	}
	C = an
K:
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(g+204)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(g+208)), 0, 4)))
	if ao == -1 {
		goto L
	}
	E = ao
M:
	if C == E {
		goto c
	}
	if E|C < 0 {
		goto c
	}
	a0 = *D(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 8)))
	ap = ak + C
	aq = 2
	ar = 1073741820
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(aj+i(u(ap)>>(uint(aq)%32))&ar)), 0, 4)))
	as = 15
	at = 248
	au = bD + ap&as*at
	cu = *D(p.Add(a, base.MemoryEA(m, v(u(au)), 8, 8)))
	a1 = base.F64_sub(a0, cu)
	a2 = *D(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 8)))
	cv = *D(p.Add(a, base.MemoryEA(m, v(u(au)), 16, 8)))
	a3 = base.F64_sub(a2, cv)
	*D(p.Add(a, u(al))) = base.F64_add(base.F64_mul(a1, a1), base.F64_mul(a3, a3))
	av = ak + E
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(aj+i(u(av)>>(uint(aq)%32))&ar)), 0, 4)))
	aw = bE + av&as*at
	cw = *D(p.Add(a, base.MemoryEA(m, v(u(aw)), 8, 8)))
	a4 = base.F64_sub(a0, cw)
	cx = *D(p.Add(a, base.MemoryEA(m, v(u(aw)), 16, 8)))
	a5 = base.F64_sub(a2, cx)
	*D(p.Add(a, u(am))) = base.F64_add(base.F64_mul(a4, a4), base.F64_mul(a5, a5))
c:
	ax = 248
	*I(p.Add(a, v(u(h))+12)) = g + ax
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	ay = P + ax
	if 3968-O+bF != ay {
		P = ay
		goto H
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	*I(p.Add(a, v(u(h))+12)) = az
	A = A + 4
	O = az
	goto G
x:
	Fn33332(m, l0, l1)
	a = m.M
	Fn33333(m, l1, l0)
	a = m.M
	goto g
y:
	ah = Fn31077(m, n)
	a = m.M
	bq = *I(p.Add(a, v(u(l0))+4))
	br = *I(p.Add(a, v(u(l0))+16))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	ai = br + bs
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bq+i(u(ai)>>2)&1073741820)), 0, 4)))
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(bt+ai&15*248)), 36, 1))))
	if bu != 1 {
		n = ah
		goto h
	}
	bv = Fn31315(m, l+20, n)
	a = m.M
	n = ah
	goto h
F:
	F = t + 28
	bH = m.G0
	e = bH - 16
	m.G0 = e
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	if G == aB {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = 0
	*I(p.Add(a, v(u(e))+4)) = G
	*I(p.Add(a, u(e))) = G
	bI = base.I32_div_s(aB-G, i(20))
	*I(p.Add(a, v(u(e))+8)) = bI
	Fn33334(m, e)
	a = m.M
	bJ = *I(p.Add(a, v(u(F))+4))
	bK = *I(p.Add(a, u(F)))
	o = bK
N:
	if o == bJ {
		goto k
	}
	bL = *I(p.Add(a, v(u(l0))+4))
	bM = *I(p.Add(a, v(u(l0))+16))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aD = bM + aC
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bL+i(u(aD)>>2)&1073741820)), 0, 4)))
	aE = bN + aD&15*248
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	Q = aE + bO*104
	H = Q + 40
	bP = *I(p.Add(a, v(u(e))+4))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 0, 4)))
	if aC != bQ {
		goto l
	}
	Fn33334(m, e)
	a = m.M
l:
	w = *I(p.Add(a, v(u(e))+4))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 32, 4)))
	if aF < 1 {
		q = w
		goto e
	}
	bR = *I(p.Add(a, u(o)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if bR == aG {
		q = w
		goto e
	}
	bS = *I(p.Add(a, v(u(l0))+4))
	bT = *I(p.Add(a, v(u(l0))+16))
	aH = bT + aG
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(bS+i(u(aH)>>2)&1073741820)), 0, 4)))
	aI = bU + aH&15*248
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 32, 4)))
	if aF != bV {
		q = w
		goto e
	}
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	bX = Fn29684(m, Q+44, aI+bW*104+44)
	a = m.M
	if bX != 0 {
		goto O
	}
	bY = *I(p.Add(a, v(u(e))+4))
	q = bY
e:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 60, 4))) = aJ
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 16, 4)))
	*I(p.Add(a, v(u(H))+56)) = b0
	b1 = *I(p.Add(a, v(u(H))+16))
	b2 = *I(p.Add(a, v(u(l0))+4))
	b3 = *I(p.Add(a, v(u(l0))+16))
	aK = aJ + b3
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b2+i(u(aK)>>2)&1073741820)), 0, 4)))
	b5 = *I(p.Add(a, v(u(q))+4))
	aL = b4 + aK&15*248 + b5*104
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 56, 4)))
	if b1 != b6 {
		goto m
	}
	aZ = 64
	b7 = Fn29606(m, Q+aZ, aL+aZ)
	a = m.M
	if b7 == 0 {
		goto m
	}
	b8 = *I(p.Add(a, v(u(e))+4))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 64, 4))) = b9
m:
	o = o + 20
	goto N
j:
	aA = c + 20
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 4, 4)))
	Fn33492(m, aA, bG)
	a = m.M
	m.G0 = c + 32
	return
I:
	m.G0 = h + 16
	goto j
J:
	C = bB
	goto K
L:
	E = bC
	goto M
P:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if aM == 0 {
		goto Q
	}
	ca = Fn31424(m, aM)
	a = m.M
	aN = ca
R:
	t = aN
	goto E
k:
	m.G0 = e + 16
	goto P
O:
	Fn33334(m, e)
	a = m.M
	goto l
Q:
	R = t
S:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	if R != cb {
		R = S
		goto S
	}
	aN = S
	goto R
C:
	T = s
T:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4)))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	if T != cg {
		T = U
		goto T
	}
	aR = U
	goto D
d:
	cn = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+36)), 0, 1))))
	if cn != 0 {
		K = r
		goto i
	}
	aT = 4
	K = base.B2i32(x == aT)&base.B2i32(y == aT) | r
	goto i
}
func Fn30600(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var a6, c, a7, a8, a9, V, W, X, ba, bb, Y, Z, aa, bc, bd, ab i
	var ac, be, bf, ad, bg, bh, bi, z, L, ae, f, r, af, bj, N, bk i
	var bl, s, ag, bm, bn, l, bo, n, bp, ah, bq, br, bs, ai, bt, bu i
	var bv, bw, t, bx, h, aj, ak, by, bz, bA, A, O, P, g, al, am i
	var bB, an, C, bC, ao, E, ap, aq, ar, bD, as, at, au, av, bE, aw i
	var ax, bF, ay, az, aA, bG, F, bH, e, G, aB, bI, bJ, bK, o, bL i
	var bM, aC, aD, bN, aE, bO, Q, H, bP, bQ, w, aF, bR, aG, bS, bT i
	var aH, bU, aI, bV, bW, bX, bY, q, aJ, bZ, b0, b1, b2, b3, aK, b4 i
	var b5, aL, b6, b7, b8, b9, aM, ca, R, S, cb, aN, aO, cc, aP, k i
	var cd, ce, aQ, cf, T, U, cg, aR, ch, aS, ci, x, y, cj, ck, cl i
	var cm, cn, aT, K, aU, aV, co, aW, aX, aY, aZ i
	var cp, cq, cr j
	var cs, ct, a0, cu, a1, a2, cv, a3, cw, a4, cx, a5 d
	_ = bv
	a6 = m.G0
	c = a6 - 32
	m.G0 = c
	Fn33100(m, l0, l2, l3)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = Fn33101(m, l0, l1, l4)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	X = V + i(u(W)>>2)&1073741820
	ba = *I(p.Add(a, v(u(l0))+8))
	if ba != V {
		goto n
	}
	Y = 0
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = Y
	*I(p.Add(a, u(c))) = X
	Z = c + 20
	aa = *I(p.Add(a, v(u(l0))+4))
	bc = *I(p.Add(a, v(u(l0))+16))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	ab = bc + bd
	ac = aa + i(u(ab)>>2)&1073741820
	be = *I(p.Add(a, v(u(l0))+8))
	if be != aa {
		goto p
	}
	ad = 0
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4))) = ad
	*I(p.Add(a, u(Z))) = ac
	bg = *I(p.Add(a, u(c)))
	bh = *I(p.Add(a, v(u(c))+4))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	z = bg
	L = bh
	ae = 0
r:
	f = L
	r = ae
	af = L + -3968
s:
	if f != bi {
		goto t
	}
	Fn33104(m, l0, l1, l2, l3, l5)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	N = c + 24
	*I(p.Add(a, v(u(c))+20)) = N
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = 0
	Fn33105(m, l0, c+20, c)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto f
	}
	bl = *I(p.Add(a, v(u(c))+20))
	s = bl
u:
	if s != N {
		goto v
	}
	if a8 == 0 {
		goto g
	}
	ag = 8
	cp = *J(p.Add(a, base.MemoryEA(m, v(u(l5+ag)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+ag)), 0, 8))) = cp
	cq = *J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	*J(p.Add(a, u(c))) = cq
	Fn33106(m, l1, l0, 2, l2, l3, c)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto f
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	l = bn
w:
	if l == l1+4 {
		goto x
	}
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	n = bo
h:
	if n != l+24 {
		goto y
	}
	bp = Fn31077(m, l)
	a = m.M
	l = bp
	goto w
a:
	return
n:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	Y = bb + W&15*248
	goto o
p:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	ad = bf + ab&15*248
	goto q
z:
	aX = z + 4
	*I(p.Add(a, u(c))) = aX
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	*I(p.Add(a, v(u(c))+4)) = aY
	z = aX
	L = aY
	ae = K
	goto r
t:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f+40)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f+144)), 0, 4)))
	if x|y == 0 {
		goto b
	}
	if x != 1 {
		goto A
	}
	if y == 1 {
		goto b
	}
A:
	if x != 3 {
		goto B
	}
	if y == 3 {
		goto b
	}
B:
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(f+44)), 0, 4)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(f+148)), 0, 4)))
	if cj != ck {
		goto d
	}
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(f+32)), 0, 4)))
	if 0 < cl {
		goto d
	}
	if x != 2 {
		goto b
	}
	if y == 2 {
		goto d
	}
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(f+32)), 0, 4))) = -1
	cm = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f+36)), 0, 1))) = b(cm)
	K = r
i:
	aU = 248
	aV = f + aU
	*I(p.Add(a, v(u(c))+4)) = aV
	co = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	aW = af + aU
	if co != aW {
		f = aV
		r = K
		af = aW
		goto s
	}
	goto z
f:
	ch = i(m.ExcTag)
	cr = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aS = c + 20
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 4, 4)))
	Fn33492(m, aS, ci)
	a = m.M
	{
		m.ExcTag = u(ch)
		m.ExcVals[0] = v(cr)
		m.ExcPending = 1
	}
	goto a
v:
	aO = s + 28
	cc = m.G0
	aP = 32
	k = cc - aP
	m.G0 = k
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 4, 4)))
	ce = *I(p.Add(a, u(aO)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 4))) = l5
	*I(p.Add(a, v(u(k))+20)) = l4
	*I(p.Add(a, v(u(k))+16)) = l3
	*I(p.Add(a, v(u(k))+12)) = l2
	*I(p.Add(a, v(u(k))+8)) = l0
	Fn33325(m, ce, cd, k+8)
	a = m.M
	m.G0 = k + aP
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if aQ == 0 {
		goto C
	}
	cf = Fn31424(m, aQ)
	a = m.M
	aR = cf
D:
	s = aR
	goto u
g:
	bw = *I(p.Add(a, v(u(c))+20))
	t = bw
E:
	if t != N {
		goto F
	}
	if r&1 == 0 {
		goto j
	}
	bx = m.G0
	h = bx - 16
	m.G0 = h
	Fn33102(m, h+8, l0)
	a = m.M
	Fn33103(m, h, l0)
	a = m.M
	aj = *I(p.Add(a, v(u(l0))+4))
	ak = *I(p.Add(a, v(u(l0))+16))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	bz = *I(p.Add(a, v(u(h))+4))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	A = by
	O = bA
G:
	P = 0
H:
	g = O + P
	if g == bz {
		goto I
	}
	al = g + 88
	cs = *D(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8)))
	if base.F64_ne(cs, d(0)) != 0 {
		goto c
	}
	am = g + 192
	ct = *D(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8)))
	if base.F64_ne(ct, d(0)) != 0 {
		goto c
	}
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(g+100)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(g+104)), 0, 4)))
	if an == -1 {
		goto J
	}
	C = an
K:
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(g+204)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(g+208)), 0, 4)))
	if ao == -1 {
		goto L
	}
	E = ao
M:
	if C == E {
		goto c
	}
	if E|C < 0 {
		goto c
	}
	a0 = *D(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 8)))
	ap = ak + C
	aq = 2
	ar = 1073741820
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(aj+i(u(ap)>>(uint(aq)%32))&ar)), 0, 4)))
	as = 15
	at = 248
	au = bD + ap&as*at
	cu = *D(p.Add(a, base.MemoryEA(m, v(u(au)), 8, 8)))
	a1 = base.F64_sub(a0, cu)
	a2 = *D(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 8)))
	cv = *D(p.Add(a, base.MemoryEA(m, v(u(au)), 16, 8)))
	a3 = base.F64_sub(a2, cv)
	*D(p.Add(a, u(al))) = base.F64_add(base.F64_mul(a1, a1), base.F64_mul(a3, a3))
	av = ak + E
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(aj+i(u(av)>>(uint(aq)%32))&ar)), 0, 4)))
	aw = bE + av&as*at
	cw = *D(p.Add(a, base.MemoryEA(m, v(u(aw)), 8, 8)))
	a4 = base.F64_sub(a0, cw)
	cx = *D(p.Add(a, base.MemoryEA(m, v(u(aw)), 16, 8)))
	a5 = base.F64_sub(a2, cx)
	*D(p.Add(a, u(am))) = base.F64_add(base.F64_mul(a4, a4), base.F64_mul(a5, a5))
c:
	ax = 248
	*I(p.Add(a, v(u(h))+12)) = g + ax
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	ay = P + ax
	if 3968-O+bF != ay {
		P = ay
		goto H
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	*I(p.Add(a, v(u(h))+12)) = az
	A = A + 4
	O = az
	goto G
x:
	Fn33332(m, l0, l1)
	a = m.M
	Fn33333(m, l1, l0)
	a = m.M
	goto g
y:
	ah = Fn31077(m, n)
	a = m.M
	bq = *I(p.Add(a, v(u(l0))+4))
	br = *I(p.Add(a, v(u(l0))+16))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	ai = br + bs
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bq+i(u(ai)>>2)&1073741820)), 0, 4)))
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(bt+ai&15*248)), 36, 1))))
	if bu != 1 {
		n = ah
		goto h
	}
	bv = Fn31315(m, l+20, n)
	a = m.M
	n = ah
	goto h
F:
	F = t + 28
	bH = m.G0
	e = bH - 16
	m.G0 = e
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	if G == aB {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = 0
	*I(p.Add(a, v(u(e))+4)) = G
	*I(p.Add(a, u(e))) = G
	bI = base.I32_div_s(aB-G, i(20))
	*I(p.Add(a, v(u(e))+8)) = bI
	Fn33334(m, e)
	a = m.M
	bJ = *I(p.Add(a, v(u(F))+4))
	bK = *I(p.Add(a, u(F)))
	o = bK
N:
	if o == bJ {
		goto k
	}
	bL = *I(p.Add(a, v(u(l0))+4))
	bM = *I(p.Add(a, v(u(l0))+16))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aD = bM + aC
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bL+i(u(aD)>>2)&1073741820)), 0, 4)))
	aE = bN + aD&15*248
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	Q = aE + bO*104
	H = Q + 40
	bP = *I(p.Add(a, v(u(e))+4))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 0, 4)))
	if aC != bQ {
		goto l
	}
	Fn33334(m, e)
	a = m.M
l:
	w = *I(p.Add(a, v(u(e))+4))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 32, 4)))
	if aF < 1 {
		q = w
		goto e
	}
	bR = *I(p.Add(a, u(o)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if bR == aG {
		q = w
		goto e
	}
	bS = *I(p.Add(a, v(u(l0))+4))
	bT = *I(p.Add(a, v(u(l0))+16))
	aH = bT + aG
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(bS+i(u(aH)>>2)&1073741820)), 0, 4)))
	aI = bU + aH&15*248
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 32, 4)))
	if aF != bV {
		q = w
		goto e
	}
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	bX = Fn29684(m, Q+44, aI+bW*104+44)
	a = m.M
	if bX != 0 {
		goto O
	}
	bY = *I(p.Add(a, v(u(e))+4))
	q = bY
e:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 60, 4))) = aJ
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 16, 4)))
	*I(p.Add(a, v(u(H))+56)) = b0
	b1 = *I(p.Add(a, v(u(H))+16))
	b2 = *I(p.Add(a, v(u(l0))+4))
	b3 = *I(p.Add(a, v(u(l0))+16))
	aK = aJ + b3
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b2+i(u(aK)>>2)&1073741820)), 0, 4)))
	b5 = *I(p.Add(a, v(u(q))+4))
	aL = b4 + aK&15*248 + b5*104
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 56, 4)))
	if b1 != b6 {
		goto m
	}
	aZ = 64
	b7 = Fn29606(m, Q+aZ, aL+aZ)
	a = m.M
	if b7 == 0 {
		goto m
	}
	b8 = *I(p.Add(a, v(u(e))+4))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 64, 4))) = b9
m:
	o = o + 20
	goto N
j:
	aA = c + 20
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 4, 4)))
	Fn33492(m, aA, bG)
	a = m.M
	m.G0 = c + 32
	return
I:
	m.G0 = h + 16
	goto j
J:
	C = bB
	goto K
L:
	E = bC
	goto M
P:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if aM == 0 {
		goto Q
	}
	ca = Fn31424(m, aM)
	a = m.M
	aN = ca
R:
	t = aN
	goto E
k:
	m.G0 = e + 16
	goto P
O:
	Fn33334(m, e)
	a = m.M
	goto l
Q:
	R = t
S:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	if R != cb {
		R = S
		goto S
	}
	aN = S
	goto R
C:
	T = s
T:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4)))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	if T != cg {
		T = U
		goto T
	}
	aR = U
	goto D
d:
	cn = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+36)), 0, 1))))
	if cn != 0 {
		K = r
		goto i
	}
	aT = 4
	K = base.B2i32(x == aT)&base.B2i32(y == aT) | r
	goto i
}
func Fn30606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var a6, c, a7, a8, a9, V, W, X, ba, bb, Y, Z, aa, bc, bd, ab i
	var ac, be, bf, ad, bg, bh, bi, z, L, ae, f, r, af, bj, N, bk i
	var bl, s, ag, bm, bn, l, bo, n, bp, ah, bq, br, bs, ai, bt, bu i
	var bv, bw, t, bx, h, aj, ak, by, bz, bA, A, O, P, g, al, am i
	var bB, an, C, bC, ao, E, ap, aq, ar, bD, as, at, au, av, bE, aw i
	var ax, bF, ay, az, aA, bG, F, bH, e, G, aB, bI, bJ, bK, o, bL i
	var bM, aC, aD, bN, aE, bO, Q, H, bP, bQ, w, aF, bR, aG, bS, bT i
	var aH, bU, aI, bV, bW, bX, bY, q, aJ, bZ, b0, b1, b2, b3, aK, b4 i
	var b5, aL, b6, b7, b8, b9, aM, ca, R, S, cb, aN, aO, cc, aP, k i
	var cd, ce, aQ, cf, T, U, cg, aR, ch, aS, ci, x, y, cj, ck, cl i
	var cm, cn, aT, K, aU, aV, co, aW, aX, aY, aZ i
	var cp, cq, cr j
	var cs, ct, a0, cu, a1, a2, cv, a3, cw, a4, cx, a5 d
	_ = bv
	a6 = m.G0
	c = a6 - 32
	m.G0 = c
	Fn33879(m, l0, l2, l3)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = Fn33880(m, l0, l1, l4)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	X = V + i(u(W)>>2)&1073741820
	ba = *I(p.Add(a, v(u(l0))+8))
	if ba != V {
		goto n
	}
	Y = 0
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = Y
	*I(p.Add(a, u(c))) = X
	Z = c + 20
	aa = *I(p.Add(a, v(u(l0))+4))
	bc = *I(p.Add(a, v(u(l0))+16))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	ab = bc + bd
	ac = aa + i(u(ab)>>2)&1073741820
	be = *I(p.Add(a, v(u(l0))+8))
	if be != aa {
		goto p
	}
	ad = 0
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4))) = ad
	*I(p.Add(a, u(Z))) = ac
	bg = *I(p.Add(a, u(c)))
	bh = *I(p.Add(a, v(u(c))+4))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	z = bg
	L = bh
	ae = 0
r:
	f = L
	r = ae
	af = L + -3968
s:
	if f != bi {
		goto t
	}
	Fn33881(m, l0, l1, l2, l3, l5)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	N = c + 24
	*I(p.Add(a, v(u(c))+20)) = N
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = 0
	Fn33105(m, l0, c+20, c)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto f
	}
	bl = *I(p.Add(a, v(u(c))+20))
	s = bl
u:
	if s != N {
		goto v
	}
	if a8 == 0 {
		goto g
	}
	ag = 8
	cp = *J(p.Add(a, base.MemoryEA(m, v(u(l5+ag)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+ag)), 0, 8))) = cp
	cq = *J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	*J(p.Add(a, u(c))) = cq
	Fn33882(m, l1, l0, 2, l2, l3, c)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto f
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	l = bn
w:
	if l == l1+4 {
		goto x
	}
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	n = bo
h:
	if n != l+24 {
		goto y
	}
	bp = Fn31077(m, l)
	a = m.M
	l = bp
	goto w
a:
	return
n:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	Y = bb + W&15*248
	goto o
p:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	ad = bf + ab&15*248
	goto q
z:
	aX = z + 4
	*I(p.Add(a, u(c))) = aX
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	*I(p.Add(a, v(u(c))+4)) = aY
	z = aX
	L = aY
	ae = K
	goto r
t:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f+40)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f+144)), 0, 4)))
	if x|y == 0 {
		goto b
	}
	if x != 1 {
		goto A
	}
	if y == 1 {
		goto b
	}
A:
	if x != 3 {
		goto B
	}
	if y == 3 {
		goto b
	}
B:
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(f+44)), 0, 4)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(f+148)), 0, 4)))
	if cj != ck {
		goto d
	}
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(f+32)), 0, 4)))
	if 0 < cl {
		goto d
	}
	if x != 2 {
		goto b
	}
	if y == 2 {
		goto d
	}
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(f+32)), 0, 4))) = -1
	cm = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f+36)), 0, 1))) = b(cm)
	K = r
i:
	aU = 248
	aV = f + aU
	*I(p.Add(a, v(u(c))+4)) = aV
	co = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	aW = af + aU
	if co != aW {
		f = aV
		r = K
		af = aW
		goto s
	}
	goto z
f:
	ch = i(m.ExcTag)
	cr = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aS = c + 20
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 4, 4)))
	Fn33492(m, aS, ci)
	a = m.M
	{
		m.ExcTag = u(ch)
		m.ExcVals[0] = v(cr)
		m.ExcPending = 1
	}
	goto a
v:
	aO = s + 28
	cc = m.G0
	aP = 32
	k = cc - aP
	m.G0 = k
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 4, 4)))
	ce = *I(p.Add(a, u(aO)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 4))) = l5
	*I(p.Add(a, v(u(k))+20)) = l4
	*I(p.Add(a, v(u(k))+16)) = l3
	*I(p.Add(a, v(u(k))+12)) = l2
	*I(p.Add(a, v(u(k))+8)) = l0
	Fn33929(m, ce, cd, k+8)
	a = m.M
	m.G0 = k + aP
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if aQ == 0 {
		goto C
	}
	cf = Fn31424(m, aQ)
	a = m.M
	aR = cf
D:
	s = aR
	goto u
g:
	bw = *I(p.Add(a, v(u(c))+20))
	t = bw
E:
	if t != N {
		goto F
	}
	if r&1 == 0 {
		goto j
	}
	bx = m.G0
	h = bx - 16
	m.G0 = h
	Fn33102(m, h+8, l0)
	a = m.M
	Fn33103(m, h, l0)
	a = m.M
	aj = *I(p.Add(a, v(u(l0))+4))
	ak = *I(p.Add(a, v(u(l0))+16))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	bz = *I(p.Add(a, v(u(h))+4))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	A = by
	O = bA
G:
	P = 0
H:
	g = O + P
	if g == bz {
		goto I
	}
	al = g + 88
	cs = *D(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8)))
	if base.F64_ne(cs, d(0)) != 0 {
		goto c
	}
	am = g + 192
	ct = *D(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8)))
	if base.F64_ne(ct, d(0)) != 0 {
		goto c
	}
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(g+100)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(g+104)), 0, 4)))
	if an == -1 {
		goto J
	}
	C = an
K:
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(g+204)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(g+208)), 0, 4)))
	if ao == -1 {
		goto L
	}
	E = ao
M:
	if C == E {
		goto c
	}
	if E|C < 0 {
		goto c
	}
	a0 = *D(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 8)))
	ap = ak + C
	aq = 2
	ar = 1073741820
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(aj+i(u(ap)>>(uint(aq)%32))&ar)), 0, 4)))
	as = 15
	at = 248
	au = bD + ap&as*at
	cu = *D(p.Add(a, base.MemoryEA(m, v(u(au)), 8, 8)))
	a1 = base.F64_sub(a0, cu)
	a2 = *D(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 8)))
	cv = *D(p.Add(a, base.MemoryEA(m, v(u(au)), 16, 8)))
	a3 = base.F64_sub(a2, cv)
	*D(p.Add(a, u(al))) = base.F64_add(base.F64_mul(a1, a1), base.F64_mul(a3, a3))
	av = ak + E
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(aj+i(u(av)>>(uint(aq)%32))&ar)), 0, 4)))
	aw = bE + av&as*at
	cw = *D(p.Add(a, base.MemoryEA(m, v(u(aw)), 8, 8)))
	a4 = base.F64_sub(a0, cw)
	cx = *D(p.Add(a, base.MemoryEA(m, v(u(aw)), 16, 8)))
	a5 = base.F64_sub(a2, cx)
	*D(p.Add(a, u(am))) = base.F64_add(base.F64_mul(a4, a4), base.F64_mul(a5, a5))
c:
	ax = 248
	*I(p.Add(a, v(u(h))+12)) = g + ax
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	ay = P + ax
	if 3968-O+bF != ay {
		P = ay
		goto H
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	*I(p.Add(a, v(u(h))+12)) = az
	A = A + 4
	O = az
	goto G
x:
	Fn33332(m, l0, l1)
	a = m.M
	Fn33333(m, l1, l0)
	a = m.M
	goto g
y:
	ah = Fn31077(m, n)
	a = m.M
	bq = *I(p.Add(a, v(u(l0))+4))
	br = *I(p.Add(a, v(u(l0))+16))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	ai = br + bs
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bq+i(u(ai)>>2)&1073741820)), 0, 4)))
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(bt+ai&15*248)), 36, 1))))
	if bu != 1 {
		n = ah
		goto h
	}
	bv = Fn31315(m, l+20, n)
	a = m.M
	n = ah
	goto h
F:
	F = t + 28
	bH = m.G0
	e = bH - 16
	m.G0 = e
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	if G == aB {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = 0
	*I(p.Add(a, v(u(e))+4)) = G
	*I(p.Add(a, u(e))) = G
	bI = base.I32_div_s(aB-G, i(20))
	*I(p.Add(a, v(u(e))+8)) = bI
	Fn33334(m, e)
	a = m.M
	bJ = *I(p.Add(a, v(u(F))+4))
	bK = *I(p.Add(a, u(F)))
	o = bK
N:
	if o == bJ {
		goto k
	}
	bL = *I(p.Add(a, v(u(l0))+4))
	bM = *I(p.Add(a, v(u(l0))+16))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aD = bM + aC
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bL+i(u(aD)>>2)&1073741820)), 0, 4)))
	aE = bN + aD&15*248
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	Q = aE + bO*104
	H = Q + 40
	bP = *I(p.Add(a, v(u(e))+4))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 0, 4)))
	if aC != bQ {
		goto l
	}
	Fn33334(m, e)
	a = m.M
l:
	w = *I(p.Add(a, v(u(e))+4))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 32, 4)))
	if aF < 1 {
		q = w
		goto e
	}
	bR = *I(p.Add(a, u(o)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if bR == aG {
		q = w
		goto e
	}
	bS = *I(p.Add(a, v(u(l0))+4))
	bT = *I(p.Add(a, v(u(l0))+16))
	aH = bT + aG
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(bS+i(u(aH)>>2)&1073741820)), 0, 4)))
	aI = bU + aH&15*248
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 32, 4)))
	if aF != bV {
		q = w
		goto e
	}
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	bX = Fn29684(m, Q+44, aI+bW*104+44)
	a = m.M
	if bX != 0 {
		goto O
	}
	bY = *I(p.Add(a, v(u(e))+4))
	q = bY
e:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 60, 4))) = aJ
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 16, 4)))
	*I(p.Add(a, v(u(H))+56)) = b0
	b1 = *I(p.Add(a, v(u(H))+16))
	b2 = *I(p.Add(a, v(u(l0))+4))
	b3 = *I(p.Add(a, v(u(l0))+16))
	aK = aJ + b3
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b2+i(u(aK)>>2)&1073741820)), 0, 4)))
	b5 = *I(p.Add(a, v(u(q))+4))
	aL = b4 + aK&15*248 + b5*104
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 56, 4)))
	if b1 != b6 {
		goto m
	}
	aZ = 64
	b7 = Fn29606(m, Q+aZ, aL+aZ)
	a = m.M
	if b7 == 0 {
		goto m
	}
	b8 = *I(p.Add(a, v(u(e))+4))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 64, 4))) = b9
m:
	o = o + 20
	goto N
j:
	aA = c + 20
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 4, 4)))
	Fn33492(m, aA, bG)
	a = m.M
	m.G0 = c + 32
	return
I:
	m.G0 = h + 16
	goto j
J:
	C = bB
	goto K
L:
	E = bC
	goto M
P:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if aM == 0 {
		goto Q
	}
	ca = Fn31424(m, aM)
	a = m.M
	aN = ca
R:
	t = aN
	goto E
k:
	m.G0 = e + 16
	goto P
O:
	Fn33334(m, e)
	a = m.M
	goto l
Q:
	R = t
S:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	if R != cb {
		R = S
		goto S
	}
	aN = S
	goto R
C:
	T = s
T:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4)))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	if T != cg {
		T = U
		goto T
	}
	aR = U
	goto D
d:
	cn = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+36)), 0, 1))))
	if cn != 0 {
		K = r
		goto i
	}
	aT = 4
	K = base.B2i32(x == aT)&base.B2i32(y == aT) | r
	goto i
}
func Fn32725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, f, b, o, c, q, z, r, W, s, X, k, Y, Z, t, A i
	var aa, l, ab, ac, ad, g, ae, h, n, w, x, y, C, E, F, af i
	var ag, ah, G, H, ai, aj, ak, K, L, al, am, an, e, ao, ap, aq i
	var N, O, ar, P, as, at, au, av, Q, R, aw, S, ax, ay, az, aA i
	var aB, aC, aD, aE i
	var aF, aG, T, aH, aI, U, aJ, aK, aL, aM, aN d
	var aO j
	V = m.G0
	f = V - 16
	m.G0 = f
	o = l1
	q = l2
	r = l3
	b = o
	c = q
	z = r
f:
	if z&1 == 0 {
		goto g
	}
	aF = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	aG = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	if base.F64_lt(aF, aG) != 0 {
		o = c
		q = b
		r = 0
		b = o
		c = q
		z = r
		goto f
	}
g:
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))))
	if W != 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = 0
	s = 16
	X = m.G0
	k = X - s
	m.G0 = k
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(f+12)), 0, 4)))
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = base.F64_convert_i32_s(Y)
	Z = Fn29584(m, k+8, b+s)
	a = m.M
	m.G0 = k + s
	if Z == 0 {
		goto a
	}
	*I(p.Add(a, v(u(f))+8)) = 0
	t = 16
	A = 8
	aa = m.G0
	l = aa - t
	m.G0 = l
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(f+A)), 0, 4)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = base.F64_convert_i32_s(ab)
	ac = Fn29584(m, c+t, l+A)
	a = m.M
	m.G0 = l + t
	if ac == 0 {
		goto a
	}
h:
	ad = *I(p.Add(a, v(u(l0))+12))
	g = Fn30633(m, ad, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	h = g + 8
	n = b + 32
	w = 0
	T = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	aH = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	if base.F64_ge(T, aH) == w {
		x = w
		goto e
	}
	aI = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 32, 8)))
	if base.F64_le(T, aI) == 0 {
		x = w
		goto e
	}
	U = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	aJ = *D(p.Add(a, v(u(n))+16))
	aK = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 8)))
	x = base.F64_ge(U, aJ) & base.F64_le(U, aK)
e:
	if x == 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+16))
	C = *I(p.Add(a, v(u(l0))+8))
	E = *I(p.Add(a, v(u(l0))+4))
	F = *I(p.Add(a, u(l0)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	switch af {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
a:
	m.G0 = f + 16
	return 1
c:
	return 0
b:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	switch ao {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
		goto a
	}
k:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	an = Fn31840(m, C, am)
	a = m.M
	e = an
	goto b
j:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	K = aj + ak*44
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if -1 < L {
		goto o
	}
	e = K + 4
	goto b
i:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	G = ag + ah*44
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if !(-1 < H) {
		e = G + 4
		goto b
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 28, 4)))
	e = ai + H*24
	goto b
o:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 28, 4)))
	e = al + L*24
	goto b
d:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 44, 4)))
	if aD == -1 {
		goto p
	}
	aL = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	aM = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 8)))
	if base.F64_lt(aL, aM) == 0 {
		goto a
	}
p:
	aO = *J(p.Add(a, u(b)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+44)), 0, 8))) = aO
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+52)), 0, 4))) = aE
	aN = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 8))) = aN
	goto a
n:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	aA = Fn31840(m, C, az)
	a = m.M
	aB = Fn31859(m, h, e, aA, y)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto c
	}
	if aB < 0 {
		goto a
	}
	goto d
m:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Q = au + av*44
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if -1 < R {
		goto q
	}
	S = Q + 4
r:
	ax = Fn31859(m, h, e, S, y)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto c
	}
	if -1 < ax {
		goto d
	}
	goto a
l:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	N = ap + aq*44
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if -1 < O {
		goto s
	}
	P = N + 4
t:
	as = Fn31859(m, h, e, P, y)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto c
	}
	if -1 < as {
		goto d
	}
	goto a
s:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 28, 4)))
	P = ar + O*24
	goto t
q:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 28, 4)))
	S = aw + R*24
	goto r
}
func Fn33106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var W, c, X, e, E, Y, Z, aa, s, F, ab, f, k, t, ac, G i
	var ad, w, ae, x, af, ag, ah, K, ai, l, aj, ak, L, al, n, am i
	var an, y, ao, ap, N, o, aq, O, ar, as, at, d, z, au, P, av i
	var A, aw, g, ax, ay, Q, R, az, aA, aB, aC, S, q, T, aD, C i
	var D, aE, U i
	var aF, aG, r, V, aH, aI j
	_, _ = aj, ak
	W = m.G0
	c = W - 96
	m.G0 = c
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = X
f:
	if e == l0+4 {
		goto g
	}
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = aF
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(l5+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8))) = aG
	r = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = r
	*J(p.Add(a, v(u(c))+56)) = r
	*I(p.Add(a, v(u(c))+40)) = 0
	V = 0
	*J(p.Add(a, v(u(c))+32)) = V
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8))) = V
	E = 10841392
	*I(p.Add(a, v(u(c))+48)) = E
	*J(p.Add(a, v(u(c))+24)) = r
	*J(p.Add(a, v(u(c))+16)) = r
	*I(p.Add(a, v(u(c))+8)) = E
	Y = Fn33326(m, c+32, c+8, e+20, l1, l3, l4)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	if Y == 0 {
		goto d
	}
	Fn33327(m, c+32, c+8)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	s = c + 32
	F = 0
	ab = m.G0
	f = ab - 16
	m.G0 = f
	*H(p.Add(a, base.MemoryEA(m, v(u(f)), 14, 2))) = h(F)
	k = F
	t = 56
h:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	G = *I(p.Add(a, u(s)))
	ad = base.I32_div_s(ac-G, i(80))
	if u(ad) <= u(k) {
		goto i
	}
	w = G + t
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(w+-16)), 0, 4)))
	if ae != 0 {
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if 1 < u(x) {
		goto b
	}
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+14+x)), 0, 1))))
	if af != 0 {
		goto b
	}
	Fn33487(m, s, x, k)
	a = m.M
	ag = *I(p.Add(a, u(w)))
	ah = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f+14+ag)), 0, 1))) = b(ah)
b:
	k = k + 1
	t = t + 80
	goto h
d:
	aC = m.G0
	S = 16
	q = aC - S
	m.G0 = q
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4))) = c + 32
	Fn33451(m, q+12)
	a = m.M
	m.G0 = q + S
	T = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if T == 0 {
		goto j
	}
	aD = Fn31424(m, T)
	a = m.M
	U = aD
k:
	e = U
	goto f
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4))) = y
	aq = *I(p.Add(a, v(u(c))+36))
	O = *I(p.Add(a, v(u(c))+32))
	ar = base.I32_div_s(aq-O, i(80))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	d = O
	z = ar
m:
	if z == 0 {
		goto d
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 4)))
	P = au + at
	av = *I(p.Add(a, base.MemoryEA(m, v(u(as+i(u(P)>>2)&1073741820)), 0, 4)))
	A = av + P&15*248
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(d+36)), 0, 4)))
	g = A + aw*104 + 40
	if base.B2i32(l2 == 1)&base.B2i32(y == 0) == 0 {
		goto n
	}
	ax = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 68, 1))) = b(ax)
n:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(d+40)), 0, 4)))
	if ay != 1 {
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d+44)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 72, 4))) = Q
	R = *I(p.Add(a, base.MemoryEA(m, v(u(d+48)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 76, 4))) = R
	aI = *J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 80, 8))) = aI
	az = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 44, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 148, 4)))
	if az == aA {
		goto a
	}
	if l2 != 1 {
		goto o
	}
	if Q != 0 {
		goto e
	}
a:
	d = d + 80
	z = z + -1
	goto m
g:
	m.G0 = c + 96
	return
c:
	ao = i(m.ExcTag)
	aH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ap = m.G0
	N = 16
	o = ap - N
	m.G0 = o
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4))) = c + 32
	Fn33451(m, o+12)
	a = m.M
	m.G0 = o + N
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(aH)
		m.ExcPending = 1
	}
	return
p:
	K = c + 32
	ai = m.G0
	l = ai - 16
	m.G0 = l
	if l2 != 1 {
		goto q
	}
	aj = Fn33447(m, K, l+15)
	a = m.M
r:
	m.G0 = l + 16
	L = c + 32
	al = m.G0
	n = al - 16
	m.G0 = n
	if l2 != 1 {
		goto s
	}
	am = Fn33449(m, L, n+15)
	a = m.M
	y = am
t:
	m.G0 = n + 16
	goto l
i:
	m.G0 = f + 16
	goto p
q:
	ak = Fn33448(m, K, l+14)
	a = m.M
	goto r
s:
	an = Fn33450(m, L, n+14)
	a = m.M
	y = an
	goto t
e:
	aB = 0
	*B(p.Add(a, v(u(g))+68)) = b(aB)
	goto a
o:
	if l2 != 2 {
		goto a
	}
	if R == 2 {
		goto a
	}
	goto e
j:
	C = e
u:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if C != aE {
		C = D
		goto u
	}
	U = D
	goto k
}
func Fn33882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var W, c, X, e, E, Y, Z, aa, s, F, ab, f, k, t, ac, G i
	var ad, w, ae, x, af, ag, ah, K, ai, l, aj, ak, L, al, n, am i
	var an, y, ao, ap, N, o, aq, O, ar, as, at, d, z, au, P, av i
	var A, aw, g, ax, ay, Q, R, az, aA, aB, aC, S, q, T, aD, C i
	var D, aE, U i
	var aF, aG, r, V, aH, aI j
	_, _ = aj, ak
	W = m.G0
	c = W - 96
	m.G0 = c
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = X
f:
	if e == l0+4 {
		goto g
	}
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = aF
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(l5+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8))) = aG
	r = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = r
	*J(p.Add(a, v(u(c))+56)) = r
	*I(p.Add(a, v(u(c))+40)) = 0
	V = 0
	*J(p.Add(a, v(u(c))+32)) = V
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8))) = V
	E = 10841392
	*I(p.Add(a, v(u(c))+48)) = E
	*J(p.Add(a, v(u(c))+24)) = r
	*J(p.Add(a, v(u(c))+16)) = r
	*I(p.Add(a, v(u(c))+8)) = E
	Y = Fn33930(m, c+32, c+8, e+20, l1, l3, l4)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	if Y == 0 {
		goto d
	}
	Fn33327(m, c+32, c+8)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	s = c + 32
	F = 0
	ab = m.G0
	f = ab - 16
	m.G0 = f
	*H(p.Add(a, base.MemoryEA(m, v(u(f)), 14, 2))) = h(F)
	k = F
	t = 56
h:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	G = *I(p.Add(a, u(s)))
	ad = base.I32_div_s(ac-G, i(80))
	if u(ad) <= u(k) {
		goto i
	}
	w = G + t
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(w+-16)), 0, 4)))
	if ae != 0 {
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if 1 < u(x) {
		goto b
	}
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+14+x)), 0, 1))))
	if af != 0 {
		goto b
	}
	Fn33487(m, s, x, k)
	a = m.M
	ag = *I(p.Add(a, u(w)))
	ah = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f+14+ag)), 0, 1))) = b(ah)
b:
	k = k + 1
	t = t + 80
	goto h
d:
	aC = m.G0
	S = 16
	q = aC - S
	m.G0 = q
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4))) = c + 32
	Fn33451(m, q+12)
	a = m.M
	m.G0 = q + S
	T = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if T == 0 {
		goto j
	}
	aD = Fn31424(m, T)
	a = m.M
	U = aD
k:
	e = U
	goto f
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4))) = y
	aq = *I(p.Add(a, v(u(c))+36))
	O = *I(p.Add(a, v(u(c))+32))
	ar = base.I32_div_s(aq-O, i(80))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	d = O
	z = ar
m:
	if z == 0 {
		goto d
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 4)))
	P = au + at
	av = *I(p.Add(a, base.MemoryEA(m, v(u(as+i(u(P)>>2)&1073741820)), 0, 4)))
	A = av + P&15*248
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(d+36)), 0, 4)))
	g = A + aw*104 + 40
	if base.B2i32(l2 == 1)&base.B2i32(y == 0) == 0 {
		goto n
	}
	ax = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 68, 1))) = b(ax)
n:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(d+40)), 0, 4)))
	if ay != 1 {
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d+44)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 72, 4))) = Q
	R = *I(p.Add(a, base.MemoryEA(m, v(u(d+48)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 76, 4))) = R
	aI = *J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 80, 8))) = aI
	az = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 44, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 148, 4)))
	if az == aA {
		goto a
	}
	if l2 != 1 {
		goto o
	}
	if Q != 0 {
		goto e
	}
a:
	d = d + 80
	z = z + -1
	goto m
g:
	m.G0 = c + 96
	return
c:
	ao = i(m.ExcTag)
	aH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ap = m.G0
	N = 16
	o = ap - N
	m.G0 = o
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4))) = c + 32
	Fn33451(m, o+12)
	a = m.M
	m.G0 = o + N
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(aH)
		m.ExcPending = 1
	}
	return
p:
	K = c + 32
	ai = m.G0
	l = ai - 16
	m.G0 = l
	if l2 != 1 {
		goto q
	}
	aj = Fn33447(m, K, l+15)
	a = m.M
r:
	m.G0 = l + 16
	L = c + 32
	al = m.G0
	n = al - 16
	m.G0 = n
	if l2 != 1 {
		goto s
	}
	am = Fn33449(m, L, n+15)
	a = m.M
	y = am
t:
	m.G0 = n + 16
	goto l
i:
	m.G0 = f + 16
	goto p
q:
	ak = Fn33448(m, K, l+14)
	a = m.M
	goto r
s:
	an = Fn33450(m, L, n+14)
	a = m.M
	y = an
	goto t
e:
	aB = 0
	*B(p.Add(a, v(u(g))+68)) = b(aB)
	goto a
o:
	if l2 != 2 {
		goto a
	}
	if R == 2 {
		goto a
	}
	goto e
j:
	C = e
u:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if C != aE {
		C = D
		goto u
	}
	U = D
	goto k
}
func Fn34394(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var W, c, X, e, E, Y, Z, aa, s, F, ab, f, k, t, ac, G i
	var ad, w, ae, x, af, ag, ah, K, ai, l, aj, ak, L, al, n, am i
	var an, y, ao, ap, N, o, aq, O, ar, as, at, d, z, au, P, av i
	var A, aw, g, ax, ay, Q, R, az, aA, aB, aC, S, q, T, aD, C i
	var D, aE, U i
	var aF, aG, r, V, aH, aI j
	_, _ = aj, ak
	W = m.G0
	c = W - 96
	m.G0 = c
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = X
f:
	if e == l0+4 {
		goto g
	}
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = aF
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(l5+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8))) = aG
	r = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = r
	*J(p.Add(a, v(u(c))+56)) = r
	*I(p.Add(a, v(u(c))+40)) = 0
	V = 0
	*J(p.Add(a, v(u(c))+32)) = V
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8))) = V
	E = 10841392
	*I(p.Add(a, v(u(c))+48)) = E
	*J(p.Add(a, v(u(c))+24)) = r
	*J(p.Add(a, v(u(c))+16)) = r
	*I(p.Add(a, v(u(c))+8)) = E
	Y = Fn34457(m, c+32, c+8, e+20, l1, l3, l4)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	if Y == 0 {
		goto d
	}
	Fn33327(m, c+32, c+8)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	s = c + 32
	F = 0
	ab = m.G0
	f = ab - 16
	m.G0 = f
	*H(p.Add(a, base.MemoryEA(m, v(u(f)), 14, 2))) = h(F)
	k = F
	t = 56
h:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	G = *I(p.Add(a, u(s)))
	ad = base.I32_div_s(ac-G, i(80))
	if u(ad) <= u(k) {
		goto i
	}
	w = G + t
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(w+-16)), 0, 4)))
	if ae != 0 {
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if 1 < u(x) {
		goto b
	}
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+14+x)), 0, 1))))
	if af != 0 {
		goto b
	}
	Fn33487(m, s, x, k)
	a = m.M
	ag = *I(p.Add(a, u(w)))
	ah = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f+14+ag)), 0, 1))) = b(ah)
b:
	k = k + 1
	t = t + 80
	goto h
d:
	aC = m.G0
	S = 16
	q = aC - S
	m.G0 = q
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4))) = c + 32
	Fn33451(m, q+12)
	a = m.M
	m.G0 = q + S
	T = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if T == 0 {
		goto j
	}
	aD = Fn31424(m, T)
	a = m.M
	U = aD
k:
	e = U
	goto f
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4))) = y
	aq = *I(p.Add(a, v(u(c))+36))
	O = *I(p.Add(a, v(u(c))+32))
	ar = base.I32_div_s(aq-O, i(80))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	d = O
	z = ar
m:
	if z == 0 {
		goto d
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 4)))
	P = au + at
	av = *I(p.Add(a, base.MemoryEA(m, v(u(as+i(u(P)>>2)&1073741820)), 0, 4)))
	A = av + P&15*248
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(d+36)), 0, 4)))
	g = A + aw*104 + 40
	if base.B2i32(l2 == 1)&base.B2i32(y == 0) == 0 {
		goto n
	}
	ax = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 68, 1))) = b(ax)
n:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(d+40)), 0, 4)))
	if ay != 1 {
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d+44)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 72, 4))) = Q
	R = *I(p.Add(a, base.MemoryEA(m, v(u(d+48)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 76, 4))) = R
	aI = *J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 80, 8))) = aI
	az = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 44, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 148, 4)))
	if az == aA {
		goto a
	}
	if l2 != 1 {
		goto o
	}
	if Q != 0 {
		goto e
	}
a:
	d = d + 80
	z = z + -1
	goto m
g:
	m.G0 = c + 96
	return
c:
	ao = i(m.ExcTag)
	aH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ap = m.G0
	N = 16
	o = ap - N
	m.G0 = o
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4))) = c + 32
	Fn33451(m, o+12)
	a = m.M
	m.G0 = o + N
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(aH)
		m.ExcPending = 1
	}
	return
p:
	K = c + 32
	ai = m.G0
	l = ai - 16
	m.G0 = l
	if l2 != 1 {
		goto q
	}
	aj = Fn33447(m, K, l+15)
	a = m.M
r:
	m.G0 = l + 16
	L = c + 32
	al = m.G0
	n = al - 16
	m.G0 = n
	if l2 != 1 {
		goto s
	}
	am = Fn33449(m, L, n+15)
	a = m.M
	y = am
t:
	m.G0 = n + 16
	goto l
i:
	m.G0 = f + 16
	goto p
q:
	ak = Fn33448(m, K, l+14)
	a = m.M
	goto r
s:
	an = Fn33450(m, L, n+14)
	a = m.M
	y = an
	goto t
e:
	aB = 0
	*B(p.Add(a, v(u(g))+68)) = b(aB)
	goto a
o:
	if l2 != 2 {
		goto a
	}
	if R == 2 {
		goto a
	}
	goto e
j:
	C = e
u:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if C != aE {
		C = D
		goto u
	}
	U = D
	goto k
}
func Fn34579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var W, c, X, e, E, Y, Z, aa, s, F, ab, f, k, t, ac, G i
	var ad, w, ae, x, af, ag, ah, K, ai, l, aj, ak, L, al, n, am i
	var an, y, ao, ap, N, o, aq, O, ar, as, at, d, z, au, P, av i
	var A, aw, g, ax, ay, Q, R, az, aA, aB, aC, S, q, T, aD, C i
	var D, aE, U i
	var aF, aG, r, V, aH, aI j
	_, _ = aj, ak
	W = m.G0
	c = W - 96
	m.G0 = c
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = X
f:
	if e == l0+4 {
		goto g
	}
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = aF
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(l5+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8))) = aG
	r = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = r
	*J(p.Add(a, v(u(c))+56)) = r
	*I(p.Add(a, v(u(c))+40)) = 0
	V = 0
	*J(p.Add(a, v(u(c))+32)) = V
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8))) = V
	E = 10841392
	*I(p.Add(a, v(u(c))+48)) = E
	*J(p.Add(a, v(u(c))+24)) = r
	*J(p.Add(a, v(u(c))+16)) = r
	*I(p.Add(a, v(u(c))+8)) = E
	Y = Fn34605(m, c+32, c+8, e+20, l1, l3, l4)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	if Y == 0 {
		goto d
	}
	Fn33327(m, c+32, c+8)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	s = c + 32
	F = 0
	ab = m.G0
	f = ab - 16
	m.G0 = f
	*H(p.Add(a, base.MemoryEA(m, v(u(f)), 14, 2))) = h(F)
	k = F
	t = 56
h:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	G = *I(p.Add(a, u(s)))
	ad = base.I32_div_s(ac-G, i(80))
	if u(ad) <= u(k) {
		goto i
	}
	w = G + t
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(w+-16)), 0, 4)))
	if ae != 0 {
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if 1 < u(x) {
		goto b
	}
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+14+x)), 0, 1))))
	if af != 0 {
		goto b
	}
	Fn33487(m, s, x, k)
	a = m.M
	ag = *I(p.Add(a, u(w)))
	ah = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f+14+ag)), 0, 1))) = b(ah)
b:
	k = k + 1
	t = t + 80
	goto h
d:
	aC = m.G0
	S = 16
	q = aC - S
	m.G0 = q
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4))) = c + 32
	Fn33451(m, q+12)
	a = m.M
	m.G0 = q + S
	T = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if T == 0 {
		goto j
	}
	aD = Fn31424(m, T)
	a = m.M
	U = aD
k:
	e = U
	goto f
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4))) = y
	aq = *I(p.Add(a, v(u(c))+36))
	O = *I(p.Add(a, v(u(c))+32))
	ar = base.I32_div_s(aq-O, i(80))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	d = O
	z = ar
m:
	if z == 0 {
		goto d
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 4)))
	P = au + at
	av = *I(p.Add(a, base.MemoryEA(m, v(u(as+i(u(P)>>2)&1073741820)), 0, 4)))
	A = av + P&15*248
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(d+36)), 0, 4)))
	g = A + aw*104 + 40
	if base.B2i32(l2 == 1)&base.B2i32(y == 0) == 0 {
		goto n
	}
	ax = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 68, 1))) = b(ax)
n:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(d+40)), 0, 4)))
	if ay != 1 {
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d+44)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 72, 4))) = Q
	R = *I(p.Add(a, base.MemoryEA(m, v(u(d+48)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 76, 4))) = R
	aI = *J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 80, 8))) = aI
	az = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 44, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 148, 4)))
	if az == aA {
		goto a
	}
	if l2 != 1 {
		goto o
	}
	if Q != 0 {
		goto e
	}
a:
	d = d + 80
	z = z + -1
	goto m
g:
	m.G0 = c + 96
	return
c:
	ao = i(m.ExcTag)
	aH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ap = m.G0
	N = 16
	o = ap - N
	m.G0 = o
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4))) = c + 32
	Fn33451(m, o+12)
	a = m.M
	m.G0 = o + N
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(aH)
		m.ExcPending = 1
	}
	return
p:
	K = c + 32
	ai = m.G0
	l = ai - 16
	m.G0 = l
	if l2 != 1 {
		goto q
	}
	aj = Fn33447(m, K, l+15)
	a = m.M
r:
	m.G0 = l + 16
	L = c + 32
	al = m.G0
	n = al - 16
	m.G0 = n
	if l2 != 1 {
		goto s
	}
	am = Fn33449(m, L, n+15)
	a = m.M
	y = am
t:
	m.G0 = n + 16
	goto l
i:
	m.G0 = f + 16
	goto p
q:
	ak = Fn33448(m, K, l+14)
	a = m.M
	goto r
s:
	an = Fn33450(m, L, n+14)
	a = m.M
	y = an
	goto t
e:
	aB = 0
	*B(p.Add(a, v(u(g))+68)) = b(aB)
	goto a
o:
	if l2 != 2 {
		goto a
	}
	if R == 2 {
		goto a
	}
	goto e
j:
	C = e
u:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if C != aE {
		C = D
		goto u
	}
	U = D
	goto k
}
func Fn34709(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, g, b, q, c, r, y, s, Y, t, Z, l, aa, ab, w, z i
	var ac, n, ad, ae, af, h, ag, A, k, C, o, E, ah, e, ai, F i
	var x, G, H, K, aj, ak, al, L, N, am, an, ao, O, P, ap, aq i
	var ar, f, as, at, au, Q, R, av, S, aw, ax, ay, az, T, U, aA i
	var V, aB, aC, aD, aE, aF, aG, aH, aI i
	var aJ, aK, aL, aM, aN, W, aO, aP, aQ, aR, aS d
	var aT j
	X = m.G0
	g = X - 16
	m.G0 = g
	q = l1
	r = l2
	s = l3
	b = q
	c = r
	y = s
e:
	if y&1 == 0 {
		goto f
	}
	aJ = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	aK = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	if base.F64_lt(aJ, aK) != 0 {
		q = c
		r = b
		s = 0
		b = q
		c = r
		y = s
		goto e
	}
f:
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))))
	if Y != 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = 0
	t = 16
	Z = m.G0
	l = Z - t
	m.G0 = l
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(g+12)), 0, 4)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = base.F64_convert_i32_s(aa)
	ab = Fn29584(m, l+8, b+t)
	a = m.M
	m.G0 = l + t
	if ab == 0 {
		goto a
	}
	*I(p.Add(a, v(u(g))+8)) = 0
	w = 16
	z = 8
	ac = m.G0
	n = ac - w
	m.G0 = n
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(g+z)), 0, 4)))
	*D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8))) = base.F64_convert_i32_s(ad)
	ae = Fn29584(m, c+w, n+z)
	a = m.M
	m.G0 = n + w
	if ae == 0 {
		goto a
	}
g:
	af = *I(p.Add(a, v(u(l0))+12))
	h = Fn30573(m, af, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	A = 8
	k = h + A
	C = 32
	o = b + C
	E = 0
	ah = m.G0
	e = ah - C
	m.G0 = e
	aL = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = aL
	aM = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	*D(p.Add(a, v(u(e))+16)) = aM
	aN = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 32, 8)))
	*D(p.Add(a, v(u(e))+8)) = aN
	ai = Fn32949(m, e+24, e+16, e+A)
	a = m.M
	if ai == E {
		F = E
		goto h
	}
	W = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	aO = *D(p.Add(a, v(u(o))+16))
	aP = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 8)))
	F = base.F64_ge(W, aO) & base.F64_le(W, aP)
h:
	m.G0 = e + 32
	if F == 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(l0))+16))
	G = *I(p.Add(a, v(u(l0))+8))
	H = *I(p.Add(a, v(u(l0))+4))
	K = *I(p.Add(a, u(l0)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	switch aj {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
a:
	m.G0 = g + 16
	return 1
c:
	return 0
b:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	switch as {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
		goto a
	}
k:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	ar = Fn33797(m, G, aq)
	a = m.M
	f = ar
	goto b
j:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	O = an + ao*44
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if -1 < P {
		goto o
	}
	f = O + 4
	goto b
i:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	L = ak + al*44
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if !(-1 < N) {
		f = L + 4
		goto b
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 28, 4)))
	f = am + N*24
	goto b
o:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 28, 4)))
	f = ap + P*24
	goto b
d:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 44, 4)))
	if aH == -1 {
		goto p
	}
	aQ = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	aR = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 56, 8)))
	if base.F64_lt(aQ, aR) == 0 {
		goto a
	}
p:
	aT = *J(p.Add(a, u(b)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+44)), 0, 8))) = aT
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h+52)), 0, 4))) = aI
	aS = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 56, 8))) = aS
	goto a
n:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	aE = Fn33797(m, G, aD)
	a = m.M
	aF = Fn33828(m, k, f, aE, x)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto c
	}
	if aF < 0 {
		goto a
	}
	goto d
m:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	T = ay + az*44
	U = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if -1 < U {
		goto q
	}
	V = T + 4
r:
	aB = Fn33828(m, k, f, V, x)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto c
	}
	if -1 < aB {
		goto d
	}
	goto a
l:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Q = at + au*44
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if -1 < R {
		goto s
	}
	S = Q + 4
t:
	aw = Fn33828(m, k, f, S, x)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto c
	}
	if -1 < aw {
		goto d
	}
	goto a
s:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 28, 4)))
	S = av + R*24
	goto t
q:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 28, 4)))
	V = aA + U*24
	goto r
}
func Fn36836(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, n, t, w, x, y, o, z, A, B, C, c, D, E, F, G i
	var H, J, K, L, N, b, O, P, Q, R, d, S, T, U, V, W i
	var X, Y, q, Z, aa, ab, e, ac, ad, ae, af, ag, ah, ai, aj, ak i
	var al, am, an, ao, ap, aq, h, ar, as, at, au, av, aw, ax, ay, az i
	var aA, aB, k, r, s, f, aC, aD, aE, l i
	var aF, aG, aH, aI j
	g = m.G0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	switch x + -1 {
	case 0, 1, 2:
		goto i
	case 3, 4, 5:
		goto j
	case 6:
		goto k
	default:
		l = 1
	}
e:
	return l
f:
	l = 0
	goto e
b:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 4, 4)))
	m.T0[aD].(func(*base.Module, i))(m, f)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto f
l:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, u(l3))) = c
	if s == 0 {
		goto f
	}
	f = s
	goto b
k:
	aB = *I(p.Add(a, u(l2)))
	k = 0
	*I(p.Add(a, u(l2))) = k
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, u(l3))) = aB
	if r == k {
		l = k
		goto e
	}
	f = r
	goto b
j:
	b = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l2))) = 0
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 4)))
	Q = m.T0[P].(func(*base.Module, i) i)(m, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	d = Fn34764(m, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto d
	}
m:
	T = *I(p.Add(a, u(b)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 40, 4)))
	V = m.T0[U].(func(*base.Module, i) i)(m, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	if V != 0 {
		goto n
	}
	X = *I(p.Add(a, u(b)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 56, 4)))
	q = m.T0[Y].(func(*base.Module, i) i)(m, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 4)))
	e = m.T0[ab].(func(*base.Module, i) i)(m, q)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 28, 4)))
	m.T0[ae].(func(*base.Module, i, i))(m, d, e)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto g
	}
	ag = *I(p.Add(a, u(b)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 36, 4)))
	m.T0[ah].(func(*base.Module, i))(m, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto g
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 4, 4)))
	m.T0[av].(func(*base.Module, i))(m, e)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto m
i:
	o = *I(p.Add(a, u(l2)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 4)))
	B = m.T0[A].(func(*base.Module, i) i)(m, o)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto h
	}
	c = Fn34764(m, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto h
	}
	E = *I(p.Add(a, u(l2)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 28, 4)))
	m.T0[G].(func(*base.Module, i, i))(m, c, E)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto o
	}
	goto l
a:
	return 0
o:
	J = i(m.ExcTag)
	aF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	m.T0[L].(func(*base.Module, i))(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	{
		m.ExcTag = u(J)
		m.ExcVals[0] = v(aF)
		m.ExcPending = 1
	}
	goto a
h:
	goto a
d:
	ax = i(m.ExcTag)
	aI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 4, 4)))
	m.T0[az].(func(*base.Module, i))(m, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	{
		m.ExcTag = u(ax)
		m.ExcVals[0] = v(aI)
		m.ExcPending = 1
	}
	goto a
n:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, u(l3))) = d
	if h == 0 {
		f = b
		goto b
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 4, 4)))
	m.T0[as].(func(*base.Module, i))(m, h)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	f = b
	goto b
c:
	an = i(m.ExcTag)
	aH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 4, 4)))
	m.T0[ap].(func(*base.Module, i))(m, d)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(aH)
		m.ExcPending = 1
	}
	goto d
g:
	aj = i(m.ExcTag)
	aG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4)))
	m.T0[al].(func(*base.Module, i))(m, e)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	{
		m.ExcTag = u(aj)
		m.ExcVals[0] = v(aG)
		m.ExcPending = 1
	}
	goto c
	goto a
}
func Fn42433(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var a0, t, a1, a2, a3, a4, a5, X, a6, a7, a8, a9, ba, H, av, aw i
	var bb, K, aj, bc, bd, L, ak, be, N, O, bf, P, al, bg, am, ax i
	var ay, Y, Q, Z i
	var B, C, x, e, l, az, f, aA, E, aB, aC, R, aD, an, aE, aF d
	var S, b, aG, bh, aa, ab, bi, bj, bk, bl, y, bm, ac, ad, bn, bo d
	var bp, bq, z, ae, T, n, o, aH, g, aI, F, aJ, aK, U, aL, ao d
	var aM, aN, af, aO, br, bs, bt, q, r, aP, h, aQ, G, aR, aS, V d
	var aT, ap, aU, aV, ag, w, bu, bv, bw, ah, ai, bx, by, bz, bA, A d
	var bB, bC, s, c, bD, bE, bF, W, bG, aq, k, aW, aX, aY d
	var bH, ar, as, at, aZ, au j
	_, _ = a9, ba
	a0 = m.G0
	t = a0 - 32
	m.G0 = t
	B = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	C = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	a1 = base.AtomicLoad32_8u(m, i(0), i(18374608))
	if a1&1 != 0 {
		goto j
	}
	a2 = Fn8947(m, 18374608)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto e
	}
	if a2 == 0 {
		goto j
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18374600, 8))) = 4609753056924675352
	Fn8949(m, 18374608)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto e
	}
j:
	x = Fn33775(m, C, B)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto e
	}
	e = base.F64_mul(x, d(0.5))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = e
	if base.F64_gt(e, d(1)) == 0 {
		goto o
	}
	X = Fn41819(m, t+16, -20)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8))) = 412316860680
	*I(p.Add(a, v(u(t))+4)) = 571996
	*I(p.Add(a, u(t))) = 247699
	Fn41820(m, X, t)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return
o:
	ar = base.I64_reinterpret_f64(e)
	H = base.I32_wrap_i64(j(v(ar)>>32)) & 2147483647
	if u(H) < 1072693248 {
		goto q
	}
	if H+-1072693248|base.I32_wrap_i64(ar) != 0 {
		goto r
	}
	S = base.F64_add(base.F64_mul(e, d(1.5707963267948966)), d(7.52316384526264e-37))
g:
	b = base.F64_add(S, S)
	*D(p.Add(a, u(l5))) = b
	aG = d(0)
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 384, 4)))
	aw = av & -2
	if aw != 2 {
		ae = aG
		T = aG
		goto s
	}
	bb = m.G0
	K = bb - 16
	m.G0 = K
	aj = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(aj) {
		goto t
	}
	if u(aj) < 1044816030 {
		y = d(1)
		goto b
	}
	bh = Fn11982(m, b, d(0))
	a = m.M
	y = bh
b:
	m.G0 = K + 16
	bd = m.G0
	L = bd - 16
	m.G0 = L
	ak = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(ak) {
		goto u
	}
	if u(ak) < 1045430272 {
		z = b
		goto c
	}
	bm = Fn11985(m, b, d(0), 0)
	a = m.M
	z = bm
c:
	m.G0 = L + 16
	ae = y
	T = z
s:
	switch av {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	default:
		s = B
		c = C
	}
f:
	if base.F64_eq(s, s)&base.F64_eq(c, c) != 0 {
		goto z
	}
	k = base.F64_add(c, s)
a:
	aW = d(0)
	if base.F64_ne(s, aW) != 0 {
		goto A
	}
	aX = aW
B:
	if aw != 2 {
		goto C
	}
	aY = aX
D:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = aY
	m.G0 = t + 32
	return
p:
	a8 = i(m.ExcTag)
	bH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = t
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))) = 10891920
	a9 = Fn8971(m, X+8)
	a = m.M
	ba = Fn8959(m, X)
	a = m.M
	{
		m.ExcTag = u(a8)
		m.ExcVals[0] = v(bH)
		m.ExcPending = 1
	}
	goto e
q:
	if 1071644671 < u(H) {
		goto E
	}
	if u(H+-1048576) < 1044381696 {
		aF = e
		goto k
	}
	l = base.F64_mul(e, e)
	S = base.F64_add(base.F64_mul(e, base.F64_div(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1)))), e)
	goto g
r:
	S = base.F64_div(d(0), base.F64_sub(e, e))
	goto g
k:
	S = aF
	goto g
E:
	az = d(1)
	f = base.F64_mul(base.F64_sub(az, base.F64_abs(e)), d(0.5))
	aA = base.F64_div(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), az))
	E = base.F64_sqrt(f)
	if u(H) < 1072640819 {
		goto F
	}
	aB = base.F64_add(base.F64_mul(E, aA), E)
	an = base.F64_sub(d(1.5707963267948966), base.F64_add(base.F64_add(aB, aB), d(-6.123233995736766e-17)))
G:
	if ar < 0 {
		goto H
	}
	aE = an
I:
	aF = aE
	goto k
F:
	aC = d(0.7853981633974483)
	R = base.F64_reinterpret_i64(base.I64_reinterpret_f64(E) & -4294967296)
	aD = base.F64_div(base.F64_sub(f, base.F64_mul(R, R)), base.F64_add(E, R))
	an = base.F64_add(base.F64_sub(base.F64_sub(aC, base.F64_add(R, R)), base.F64_sub(base.F64_mul(base.F64_add(E, E), aA), base.F64_sub(d(6.123233995736766e-17), base.F64_add(aD, aD)))), aC)
	goto G
H:
	aE = base.F64_neg(an)
	goto I
t:
	if !(u(aj) < 2146435072) {
		y = base.F64_sub(b, b)
		goto b
	}
	bc = Fn11984(m, b, K)
	a = m.M
	aa = *D(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 8)))
	ab = *D(p.Add(a, u(K)))
	switch bc & 3 {
	default:
	case 1:
		goto J
	case 2:
		goto K
	case 3:
		goto L
	}
	bi = Fn11982(m, ab, aa)
	a = m.M
	y = bi
	goto b
L:
	bl = Fn11985(m, ab, aa, 1)
	a = m.M
	y = bl
	goto b
K:
	bk = Fn11982(m, ab, aa)
	a = m.M
	y = base.F64_neg(bk)
	goto b
J:
	bj = Fn11985(m, ab, aa, 1)
	a = m.M
	y = base.F64_neg(bj)
	goto b
u:
	if !(u(ak) < 2146435072) {
		z = base.F64_sub(b, b)
		goto c
	}
	be = Fn11984(m, b, L)
	a = m.M
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 8)))
	ad = *D(p.Add(a, u(L)))
	switch be & 3 {
	default:
	case 1:
		goto M
	case 2:
		goto N
	case 3:
		goto O
	}
	bn = Fn11985(m, ad, ac, 1)
	a = m.M
	z = bn
	goto c
O:
	bq = Fn11982(m, ad, ac)
	a = m.M
	z = base.F64_neg(bq)
	goto c
N:
	bp = Fn11985(m, ad, ac, 1)
	a = m.M
	z = base.F64_neg(bp)
	goto c
M:
	bo = Fn11982(m, ad, ac)
	a = m.M
	z = bo
	goto c
w:
	bC = *D(p.Add(a, base.MemoryEA(m, 0, 18374600, 8)))
	*D(p.Add(a, u(l5))) = base.F64_sub(b, bC)
	s = B
	c = C
	goto f
v:
	bB = *D(p.Add(a, base.MemoryEA(m, 0, 18374600, 8)))
	*D(p.Add(a, u(l5))) = base.F64_sub(bB, b)
	s = base.F64_neg(B)
	c = C
	goto f
y:
	if base.F64_le(base.F64_abs(x), d(1e-10)) == 0 {
		goto P
	}
	br = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 8)))
	w = br
Q:
	*D(p.Add(a, u(l5))) = w
	bu = *D(p.Add(a, v(u(l0))+304))
	bv = *D(p.Add(a, v(u(l0))+296))
	bf = m.G0
	P = bf - 16
	m.G0 = P
	al = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(w))>>32)) & 2147483647
	if 1072243195 < u(al) {
		goto R
	}
	if u(al) < 1045430272 {
		A = w
		goto d
	}
	bw = Fn11985(m, w, d(0), 0)
	a = m.M
	A = bw
d:
	m.G0 = P + 16
	s = base.F64_mul(x, base.F64_sub(ae, base.F64_mul(bv, A)))
	c = base.F64_mul(C, base.F64_mul(T, bu))
	goto f
x:
	if base.F64_le(base.F64_abs(x), d(1e-10)) != 0 {
		aO = d(0)
		goto S
	}
	n = base.F64_div(base.F64_mul(B, T), x)
	as = base.I64_reinterpret_f64(n)
	N = base.I32_wrap_i64(j(v(as)>>32)) & 2147483647
	if u(N) < 1072693248 {
		goto T
	}
	if N+-1072693248|base.I32_wrap_i64(as) != 0 {
		goto U
	}
	af = base.F64_add(base.F64_mul(n, d(1.5707963267948966)), d(7.52316384526264e-37))
h:
	aO = af
S:
	*D(p.Add(a, u(l5))) = aO
	s = base.F64_mul(x, ae)
	c = base.F64_mul(C, T)
	goto f
T:
	if 1071644671 < u(N) {
		goto V
	}
	if u(N+-1048576) < 1044381696 {
		aN = n
		goto l
	}
	o = base.F64_mul(n, n)
	af = base.F64_add(base.F64_mul(n, base.F64_div(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1)))), n)
	goto h
U:
	af = base.F64_div(d(0), base.F64_sub(n, n))
	goto h
l:
	af = aN
	goto h
V:
	aH = d(1)
	g = base.F64_mul(base.F64_sub(aH, base.F64_abs(n)), d(0.5))
	aI = base.F64_div(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), aH))
	F = base.F64_sqrt(g)
	if u(N) < 1072640819 {
		goto W
	}
	aJ = base.F64_add(base.F64_mul(F, aI), F)
	ao = base.F64_sub(d(1.5707963267948966), base.F64_add(base.F64_add(aJ, aJ), d(-6.123233995736766e-17)))
X:
	if as < 0 {
		goto Y
	}
	aM = ao
Z:
	aN = aM
	goto l
W:
	aK = d(0.7853981633974483)
	U = base.F64_reinterpret_i64(base.I64_reinterpret_f64(F) & -4294967296)
	aL = base.F64_div(base.F64_sub(g, base.F64_mul(U, U)), base.F64_add(F, U))
	ao = base.F64_add(base.F64_sub(base.F64_sub(aK, base.F64_add(U, U)), base.F64_sub(base.F64_mul(base.F64_add(F, F), aI), base.F64_sub(d(6.123233995736766e-17), base.F64_add(aL, aL)))), aK)
	goto X
Y:
	aM = base.F64_neg(ao)
	goto Z
P:
	bs = *D(p.Add(a, v(u(l0))+296))
	bt = *D(p.Add(a, v(u(l0))+304))
	q = base.F64_add(base.F64_mul(ae, bs), base.F64_div(base.F64_mul(base.F64_mul(B, T), bt), x))
	at = base.I64_reinterpret_f64(q)
	O = base.I32_wrap_i64(j(v(at)>>32)) & 2147483647
	if u(O) < 1072693248 {
		goto aa
	}
	if O+-1072693248|base.I32_wrap_i64(at) != 0 {
		goto ab
	}
	ag = base.F64_add(base.F64_mul(q, d(1.5707963267948966)), d(7.52316384526264e-37))
i:
	w = ag
	goto Q
aa:
	if 1071644671 < u(O) {
		goto ac
	}
	if u(O+-1048576) < 1044381696 {
		aV = q
		goto m
	}
	r = base.F64_mul(q, q)
	ag = base.F64_add(base.F64_mul(q, base.F64_div(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1)))), q)
	goto i
ab:
	ag = base.F64_div(d(0), base.F64_sub(q, q))
	goto i
m:
	ag = aV
	goto i
ac:
	aP = d(1)
	h = base.F64_mul(base.F64_sub(aP, base.F64_abs(q)), d(0.5))
	aQ = base.F64_div(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), aP))
	G = base.F64_sqrt(h)
	if u(O) < 1072640819 {
		goto ad
	}
	aR = base.F64_add(base.F64_mul(G, aQ), G)
	ap = base.F64_sub(d(1.5707963267948966), base.F64_add(base.F64_add(aR, aR), d(-6.123233995736766e-17)))
ae:
	if at < 0 {
		goto af
	}
	aU = ap
ag:
	aV = aU
	goto m
ad:
	aS = d(0.7853981633974483)
	V = base.F64_reinterpret_i64(base.I64_reinterpret_f64(G) & -4294967296)
	aT = base.F64_div(base.F64_sub(h, base.F64_mul(V, V)), base.F64_add(G, V))
	ap = base.F64_add(base.F64_sub(base.F64_sub(aS, base.F64_add(V, V)), base.F64_sub(base.F64_mul(base.F64_add(G, G), aQ), base.F64_sub(d(6.123233995736766e-17), base.F64_add(aT, aT)))), aS)
	goto ae
af:
	aU = base.F64_neg(ap)
	goto ag
R:
	if !(u(al) < 2146435072) {
		A = base.F64_sub(w, w)
		goto d
	}
	bg = Fn11984(m, w, P)
	a = m.M
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 8)))
	ai = *D(p.Add(a, u(P)))
	switch bg & 3 {
	default:
	case 1:
		goto ah
	case 2:
		goto ai
	case 3:
		goto aj
	}
	bx = Fn11985(m, ai, ah, 1)
	a = m.M
	A = bx
	goto d
aj:
	bA = Fn11982(m, ai, ah)
	a = m.M
	A = base.F64_neg(bA)
	goto d
ai:
	bz = Fn11985(m, ai, ah, 1)
	a = m.M
	A = base.F64_neg(bz)
	goto d
ah:
	by = Fn11982(m, ai, ah)
	a = m.M
	A = by
	goto d
z:
	aZ = base.I64_reinterpret_f64(s)
	am = base.I32_wrap_i64(j(v(aZ) >> 32))
	ax = base.I32_wrap_i64(aZ)
	if am+-1072693248|ax == 0 {
		bD = Fn11980(m, c)
		a = m.M
		k = bD
		goto a
	}
	ay = i(u(am)>>30) & 2
	au = base.I64_reinterpret_f64(c)
	Y = ay | base.I32_wrap_i64(j(v(au)>>63))
	Q = base.I32_wrap_i64(j(v(au)>>32)) & 2147483647
	if Q|base.I32_wrap_i64(au) != 0 {
		goto ak
	}
	switch Y {
	default:
		aq = c
	case 2:
		goto al
	case 3:
		goto am
	}
n:
	k = aq
	goto a
ak:
	Z = am & 2147483647
	if Z|ax != 0 {
		goto an
	}
	k = base.F64_copysign(d(1.5707963267948966), c)
	goto a
am:
	k = d(-3.141592653589793)
	goto a
al:
	k = d(3.141592653589793)
	goto a
an:
	if Z != 2146435072 {
		goto ao
	}
	if Q == 2146435072 {
		bE = *D(p.Add(a, base.MemoryEA(m, v(u(Y<<3)), 9826144, 8)))
		k = bE
		goto a
	}
	bG = *D(p.Add(a, base.MemoryEA(m, v(u(Y<<3)), 9826176, 8)))
	aq = bG
	goto n
ao:
	if Q == 2146435072 {
		goto ap
	}
	if u(Q) <= u(Z+67108864) {
		goto aq
	}
ap:
	k = base.F64_copysign(d(1.5707963267948966), c)
	goto a
aq:
	if ay == 0 {
		goto ar
	}
	if u(Q+67108864) < u(Z) {
		W = d(0)
		goto as
	}
ar:
	bF = Fn11980(m, base.F64_abs(base.F64_div(c, s)))
	a = m.M
	W = bF
as:
	switch Y {
	default:
		aq = W
		goto n
	case 1:
		goto at
	case 2:
		goto au
	case 3:
	}
	k = base.F64_add(base.F64_add(W, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto a
au:
	k = base.F64_sub(d(3.141592653589793), base.F64_add(W, d(-1.2246467991473532e-16)))
	goto a
at:
	k = base.F64_neg(W)
	goto a
A:
	aX = k
	goto B
C:
	aY = k
	goto D
}
func Fn43329(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, c, E, g, F, G, H, J, K, e, L, N, O, h, P, Q i
	var R, S, T, U, j, k, V, s, t, W, X, Y, Z, aa, w, ab i
	var ac, ad, x, ae, af, ag, ah, ai, aj, l, n, ak, y, z, al, am i
	var an, ao, ap, o, aq, ar, as, q, at, au, av, A, aw, r, ax, ay i
	var f i
	var az, aA d
	C = m.G0
	c = C - 16
	m.G0 = c
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if E == 3 {
		f = 0
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if g != F {
		goto g
	}
	f = 1
a:
	m.G0 = c + 16
	return f & 1
g:
	az = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = az
	aA = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = aA
	G = *I(p.Add(a, v(u(l0))+8))
	H = *I(p.Add(a, v(u(l0))+4))
	J = Fn30372(m, c, G, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	e = *I(p.Add(a, u(l0)))
	if J < 1 {
		goto h
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if 247 < u((L+-58)&255) {
		h = e
		goto i
	}
	N = 50
	*B(p.Add(a, u(e))) = b(N)
	O = *I(p.Add(a, u(l0)))
	h = O
i:
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 6, 1))))
	if 247 < u((P+-58)&255) {
		goto j
	}
	Q = 50
	*B(p.Add(a, v(u(h))+6)) = b(Q)
j:
	R = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = R | 1
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	T = *I(p.Add(a, v(u(l1))+28))
	U = base.I32_div_s(S-T, i(24))
	j = U
	k = 8
k:
	if j == 0 {
		goto c
	}
	V = *I(p.Add(a, v(u(l1))+28))
	s = V + k
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+-4)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if t == W {
		goto d
	}
	X = *I(p.Add(a, v(u(l0))+8))
	Y = *I(p.Add(a, v(u(l0))+4))
	Z = Fn30373(m, t, X, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if -1 < Z {
		goto d
	}
	w = *I(p.Add(a, u(l0)))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 2, 1))))
	if 247 < u((ab+-58)&255) {
		goto l
	}
	ac = 50
	*B(p.Add(a, v(u(w))+2)) = b(ac)
l:
	ad = *I(p.Add(a, v(u(l0))+12))
	x = ad | 2
	*I(p.Add(a, v(u(l0))+12)) = x
	r = x
e:
	if r != 3 {
		goto m
	}
	f = 0
	goto a
b:
	return 0
c:
	aw = *I(p.Add(a, v(u(l0))+12))
	r = aw
	goto e
h:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	if 247 < u((ae+-58)&255) {
		goto n
	}
	af = 50
	*B(p.Add(a, v(u(e))+2)) = b(af)
n:
	ag = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = ag | 2
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	ai = *I(p.Add(a, v(u(l1))+28))
	aj = base.I32_div_s(ah-ai, i(24))
	l = aj
	n = 8
o:
	if l == 0 {
		goto c
	}
	ak = *I(p.Add(a, v(u(l1))+28))
	y = ak + n
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y+-4)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if z == al {
		goto f
	}
	am = *I(p.Add(a, v(u(l0))+8))
	an = *I(p.Add(a, v(u(l0))+4))
	ao = Fn30373(m, z, am, an)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	if ao < 1 {
		goto f
	}
	o = *I(p.Add(a, u(l0)))
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if 247 < u((aq+-58)&255) {
		q = o
		goto p
	}
	ar = 50
	*B(p.Add(a, u(o))) = b(ar)
	as = *I(p.Add(a, u(l0)))
	q = as
p:
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 6, 1))))
	if 247 < u((at+-58)&255) {
		goto q
	}
	au = 50
	*B(p.Add(a, v(u(q))+6)) = b(au)
q:
	av = *I(p.Add(a, v(u(l0))+12))
	A = av | 1
	*I(p.Add(a, v(u(l0))+12)) = A
	r = A
	goto e
d:
	j = j + -1
	k = k + 24
	goto k
f:
	l = l + -1
	n = n + 24
	goto o
m:
	ax = *I(p.Add(a, u(l0)))
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 9, 1))))
	f = ay ^ 1
	goto a
}
func Fn43330(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, c, E, g, F, G, H, J, K, e, L, N, O, h, P, Q i
	var R, S, T, U, j, k, V, s, t, W, X, Y, Z, aa, w, ab i
	var ac, ad, x, ae, af, ag, ah, ai, aj, l, n, ak, y, z, al, am i
	var an, ao, ap, o, aq, ar, as, q, at, au, av, A, aw, r, ax, ay i
	var f i
	var az, aA d
	C = m.G0
	c = C - 16
	m.G0 = c
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if E == 3 {
		f = 0
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if g != F {
		goto g
	}
	f = 1
a:
	m.G0 = c + 16
	return f & 1
g:
	az = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = az
	aA = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = aA
	G = *I(p.Add(a, v(u(l0))+8))
	H = *I(p.Add(a, v(u(l0))+4))
	J = Fn30372(m, c, G, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	e = *I(p.Add(a, u(l0)))
	if J < 1 {
		goto h
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if 247 < u((L+-58)&255) {
		h = e
		goto i
	}
	N = 50
	*B(p.Add(a, u(e))) = b(N)
	O = *I(p.Add(a, u(l0)))
	h = O
i:
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 2, 1))))
	if 247 < u((P+-58)&255) {
		goto j
	}
	Q = 50
	*B(p.Add(a, v(u(h))+2)) = b(Q)
j:
	R = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = R | 1
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	T = *I(p.Add(a, v(u(l1))+28))
	U = base.I32_div_s(S-T, i(24))
	j = U
	k = 8
k:
	if j == 0 {
		goto c
	}
	V = *I(p.Add(a, v(u(l1))+28))
	s = V + k
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+-4)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if t == W {
		goto d
	}
	X = *I(p.Add(a, v(u(l0))+8))
	Y = *I(p.Add(a, v(u(l0))+4))
	Z = Fn30373(m, t, X, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if -1 < Z {
		goto d
	}
	w = *I(p.Add(a, u(l0)))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 6, 1))))
	if 247 < u((ab+-58)&255) {
		goto l
	}
	ac = 50
	*B(p.Add(a, v(u(w))+6)) = b(ac)
l:
	ad = *I(p.Add(a, v(u(l0))+12))
	x = ad | 2
	*I(p.Add(a, v(u(l0))+12)) = x
	r = x
e:
	if r != 3 {
		goto m
	}
	f = 0
	goto a
b:
	return 0
c:
	aw = *I(p.Add(a, v(u(l0))+12))
	r = aw
	goto e
h:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 6, 1))))
	if 247 < u((ae+-58)&255) {
		goto n
	}
	af = 50
	*B(p.Add(a, v(u(e))+6)) = b(af)
n:
	ag = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = ag | 2
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	ai = *I(p.Add(a, v(u(l1))+28))
	aj = base.I32_div_s(ah-ai, i(24))
	l = aj
	n = 8
o:
	if l == 0 {
		goto c
	}
	ak = *I(p.Add(a, v(u(l1))+28))
	y = ak + n
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y+-4)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if z == al {
		goto f
	}
	am = *I(p.Add(a, v(u(l0))+8))
	an = *I(p.Add(a, v(u(l0))+4))
	ao = Fn30373(m, z, am, an)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	if ao < 1 {
		goto f
	}
	o = *I(p.Add(a, u(l0)))
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if 247 < u((aq+-58)&255) {
		q = o
		goto p
	}
	ar = 50
	*B(p.Add(a, u(o))) = b(ar)
	as = *I(p.Add(a, u(l0)))
	q = as
p:
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 2, 1))))
	if 247 < u((at+-58)&255) {
		goto q
	}
	au = 50
	*B(p.Add(a, v(u(q))+2)) = b(au)
q:
	av = *I(p.Add(a, v(u(l0))+12))
	A = av | 1
	*I(p.Add(a, v(u(l0))+12)) = A
	r = A
	goto e
d:
	j = j + -1
	k = k + 24
	goto k
f:
	l = l + -1
	n = n + 24
	goto o
m:
	ax = *I(p.Add(a, u(l0)))
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 9, 1))))
	f = ay ^ 1
	goto a
}
func Fn43342(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, c, E, g, F, G, H, J, K, e, L, N, O, h, P, Q i
	var R, S, T, U, j, k, V, s, t, W, X, Y, Z, aa, w, ab i
	var ac, ad, x, ae, af, ag, ah, ai, aj, l, n, ak, y, z, al, am i
	var an, ao, ap, o, aq, ar, as, q, at, au, av, A, aw, r, ax, ay i
	var f i
	var az, aA d
	C = m.G0
	c = C - 16
	m.G0 = c
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if E == 3 {
		f = 0
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if g != F {
		goto g
	}
	f = 1
a:
	m.G0 = c + 16
	return f & 1
g:
	az = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = az
	aA = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = aA
	G = *I(p.Add(a, v(u(l0))+8))
	H = *I(p.Add(a, v(u(l0))+4))
	J = Fn29356(m, c, G, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	e = *I(p.Add(a, u(l0)))
	if J < 1 {
		goto h
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if 247 < u((L+-58)&255) {
		h = e
		goto i
	}
	N = 50
	*B(p.Add(a, u(e))) = b(N)
	O = *I(p.Add(a, u(l0)))
	h = O
i:
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 6, 1))))
	if 247 < u((P+-58)&255) {
		goto j
	}
	Q = 50
	*B(p.Add(a, v(u(h))+6)) = b(Q)
j:
	R = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = R | 1
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	T = *I(p.Add(a, v(u(l1))+28))
	U = base.I32_div_s(S-T, i(24))
	j = U
	k = 8
k:
	if j == 0 {
		goto c
	}
	V = *I(p.Add(a, v(u(l1))+28))
	s = V + k
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+-4)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if t == W {
		goto d
	}
	X = *I(p.Add(a, v(u(l0))+8))
	Y = *I(p.Add(a, v(u(l0))+4))
	Z = Fn29357(m, t, X, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if -1 < Z {
		goto d
	}
	w = *I(p.Add(a, u(l0)))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 2, 1))))
	if 247 < u((ab+-58)&255) {
		goto l
	}
	ac = 50
	*B(p.Add(a, v(u(w))+2)) = b(ac)
l:
	ad = *I(p.Add(a, v(u(l0))+12))
	x = ad | 2
	*I(p.Add(a, v(u(l0))+12)) = x
	r = x
e:
	if r != 3 {
		goto m
	}
	f = 0
	goto a
b:
	return 0
c:
	aw = *I(p.Add(a, v(u(l0))+12))
	r = aw
	goto e
h:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	if 247 < u((ae+-58)&255) {
		goto n
	}
	af = 50
	*B(p.Add(a, v(u(e))+2)) = b(af)
n:
	ag = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = ag | 2
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	ai = *I(p.Add(a, v(u(l1))+28))
	aj = base.I32_div_s(ah-ai, i(24))
	l = aj
	n = 8
o:
	if l == 0 {
		goto c
	}
	ak = *I(p.Add(a, v(u(l1))+28))
	y = ak + n
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y+-4)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if z == al {
		goto f
	}
	am = *I(p.Add(a, v(u(l0))+8))
	an = *I(p.Add(a, v(u(l0))+4))
	ao = Fn29357(m, z, am, an)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	if ao < 1 {
		goto f
	}
	o = *I(p.Add(a, u(l0)))
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if 247 < u((aq+-58)&255) {
		q = o
		goto p
	}
	ar = 50
	*B(p.Add(a, u(o))) = b(ar)
	as = *I(p.Add(a, u(l0)))
	q = as
p:
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 6, 1))))
	if 247 < u((at+-58)&255) {
		goto q
	}
	au = 50
	*B(p.Add(a, v(u(q))+6)) = b(au)
q:
	av = *I(p.Add(a, v(u(l0))+12))
	A = av | 1
	*I(p.Add(a, v(u(l0))+12)) = A
	r = A
	goto e
d:
	j = j + -1
	k = k + 24
	goto k
f:
	l = l + -1
	n = n + 24
	goto o
m:
	ax = *I(p.Add(a, u(l0)))
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 9, 1))))
	f = ay ^ 1
	goto a
}
func Fn43377(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, c, E, g, F, G, H, J, K, e, L, N, O, h, P, Q i
	var R, S, T, U, j, k, V, s, t, W, X, Y, Z, aa, w, ab i
	var ac, ad, x, ae, af, ag, ah, ai, aj, l, n, ak, y, z, al, am i
	var an, ao, ap, o, aq, ar, as, q, at, au, av, A, aw, r, ax, ay i
	var f i
	var az, aA d
	C = m.G0
	c = C - 16
	m.G0 = c
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if E == 3 {
		f = 0
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if g != F {
		goto g
	}
	f = 1
a:
	m.G0 = c + 16
	return f & 1
g:
	az = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = az
	aA = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = aA
	G = *I(p.Add(a, v(u(l0))+8))
	H = *I(p.Add(a, v(u(l0))+4))
	J = Fn29356(m, c, G, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	e = *I(p.Add(a, u(l0)))
	if J < 1 {
		goto h
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if 247 < u((L+-58)&255) {
		h = e
		goto i
	}
	N = 50
	*B(p.Add(a, u(e))) = b(N)
	O = *I(p.Add(a, u(l0)))
	h = O
i:
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 2, 1))))
	if 247 < u((P+-58)&255) {
		goto j
	}
	Q = 50
	*B(p.Add(a, v(u(h))+2)) = b(Q)
j:
	R = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = R | 1
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	T = *I(p.Add(a, v(u(l1))+28))
	U = base.I32_div_s(S-T, i(24))
	j = U
	k = 8
k:
	if j == 0 {
		goto c
	}
	V = *I(p.Add(a, v(u(l1))+28))
	s = V + k
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+-4)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if t == W {
		goto d
	}
	X = *I(p.Add(a, v(u(l0))+8))
	Y = *I(p.Add(a, v(u(l0))+4))
	Z = Fn29357(m, t, X, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if -1 < Z {
		goto d
	}
	w = *I(p.Add(a, u(l0)))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 6, 1))))
	if 247 < u((ab+-58)&255) {
		goto l
	}
	ac = 50
	*B(p.Add(a, v(u(w))+6)) = b(ac)
l:
	ad = *I(p.Add(a, v(u(l0))+12))
	x = ad | 2
	*I(p.Add(a, v(u(l0))+12)) = x
	r = x
e:
	if r != 3 {
		goto m
	}
	f = 0
	goto a
b:
	return 0
c:
	aw = *I(p.Add(a, v(u(l0))+12))
	r = aw
	goto e
h:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 6, 1))))
	if 247 < u((ae+-58)&255) {
		goto n
	}
	af = 50
	*B(p.Add(a, v(u(e))+6)) = b(af)
n:
	ag = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = ag | 2
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	ai = *I(p.Add(a, v(u(l1))+28))
	aj = base.I32_div_s(ah-ai, i(24))
	l = aj
	n = 8
o:
	if l == 0 {
		goto c
	}
	ak = *I(p.Add(a, v(u(l1))+28))
	y = ak + n
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y+-4)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if z == al {
		goto f
	}
	am = *I(p.Add(a, v(u(l0))+8))
	an = *I(p.Add(a, v(u(l0))+4))
	ao = Fn29357(m, z, am, an)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	if ao < 1 {
		goto f
	}
	o = *I(p.Add(a, u(l0)))
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if 247 < u((aq+-58)&255) {
		q = o
		goto p
	}
	ar = 50
	*B(p.Add(a, u(o))) = b(ar)
	as = *I(p.Add(a, u(l0)))
	q = as
p:
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 2, 1))))
	if 247 < u((at+-58)&255) {
		goto q
	}
	au = 50
	*B(p.Add(a, v(u(q))+2)) = b(au)
q:
	av = *I(p.Add(a, v(u(l0))+12))
	A = av | 1
	*I(p.Add(a, v(u(l0))+12)) = A
	r = A
	goto e
d:
	j = j + -1
	k = k + 24
	goto k
f:
	l = l + -1
	n = n + 24
	goto o
m:
	ax = *I(p.Add(a, u(l0)))
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 9, 1))))
	f = ay ^ 1
	goto a
}
func Fn43408(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, c, E, g, F, G, H, J, K, e, L, N, O, h, P, Q i
	var R, S, T, U, j, k, V, s, t, W, X, Y, Z, aa, w, ab i
	var ac, ad, x, ae, af, ag, ah, ai, aj, l, n, ak, y, z, al, am i
	var an, ao, ap, o, aq, ar, as, q, at, au, av, A, aw, r, ax, ay i
	var f i
	var az, aA d
	C = m.G0
	c = C - 16
	m.G0 = c
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if E == 3 {
		f = 0
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if g != F {
		goto g
	}
	f = 1
a:
	m.G0 = c + 16
	return f & 1
g:
	az = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = az
	aA = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = aA
	G = *I(p.Add(a, v(u(l0))+8))
	H = *I(p.Add(a, v(u(l0))+4))
	J = Fn35519(m, c, G, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	e = *I(p.Add(a, u(l0)))
	if J < 1 {
		goto h
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if 247 < u((L+-58)&255) {
		h = e
		goto i
	}
	N = 50
	*B(p.Add(a, u(e))) = b(N)
	O = *I(p.Add(a, u(l0)))
	h = O
i:
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 6, 1))))
	if 247 < u((P+-58)&255) {
		goto j
	}
	Q = 50
	*B(p.Add(a, v(u(h))+6)) = b(Q)
j:
	R = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = R | 1
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	T = *I(p.Add(a, v(u(l1))+28))
	U = base.I32_div_s(S-T, i(24))
	j = U
	k = 8
k:
	if j == 0 {
		goto c
	}
	V = *I(p.Add(a, v(u(l1))+28))
	s = V + k
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+-4)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if t == W {
		goto d
	}
	X = *I(p.Add(a, v(u(l0))+8))
	Y = *I(p.Add(a, v(u(l0))+4))
	Z = Fn30711(m, t, X, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if -1 < Z {
		goto d
	}
	w = *I(p.Add(a, u(l0)))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 2, 1))))
	if 247 < u((ab+-58)&255) {
		goto l
	}
	ac = 50
	*B(p.Add(a, v(u(w))+2)) = b(ac)
l:
	ad = *I(p.Add(a, v(u(l0))+12))
	x = ad | 2
	*I(p.Add(a, v(u(l0))+12)) = x
	r = x
e:
	if r != 3 {
		goto m
	}
	f = 0
	goto a
b:
	return 0
c:
	aw = *I(p.Add(a, v(u(l0))+12))
	r = aw
	goto e
h:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	if 247 < u((ae+-58)&255) {
		goto n
	}
	af = 50
	*B(p.Add(a, v(u(e))+2)) = b(af)
n:
	ag = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = ag | 2
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	ai = *I(p.Add(a, v(u(l1))+28))
	aj = base.I32_div_s(ah-ai, i(24))
	l = aj
	n = 8
o:
	if l == 0 {
		goto c
	}
	ak = *I(p.Add(a, v(u(l1))+28))
	y = ak + n
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y+-4)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if z == al {
		goto f
	}
	am = *I(p.Add(a, v(u(l0))+8))
	an = *I(p.Add(a, v(u(l0))+4))
	ao = Fn30711(m, z, am, an)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	if ao < 1 {
		goto f
	}
	o = *I(p.Add(a, u(l0)))
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if 247 < u((aq+-58)&255) {
		q = o
		goto p
	}
	ar = 50
	*B(p.Add(a, u(o))) = b(ar)
	as = *I(p.Add(a, u(l0)))
	q = as
p:
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 6, 1))))
	if 247 < u((at+-58)&255) {
		goto q
	}
	au = 50
	*B(p.Add(a, v(u(q))+6)) = b(au)
q:
	av = *I(p.Add(a, v(u(l0))+12))
	A = av | 1
	*I(p.Add(a, v(u(l0))+12)) = A
	r = A
	goto e
d:
	j = j + -1
	k = k + 24
	goto k
f:
	l = l + -1
	n = n + 24
	goto o
m:
	ax = *I(p.Add(a, u(l0)))
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 9, 1))))
	f = ay ^ 1
	goto a
}
func Fn43409(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, c, E, g, F, G, H, J, K, e, L, N, O, h, P, Q i
	var R, S, T, U, j, k, V, s, t, W, X, Y, Z, aa, w, ab i
	var ac, ad, x, ae, af, ag, ah, ai, aj, l, n, ak, y, z, al, am i
	var an, ao, ap, o, aq, ar, as, q, at, au, av, A, aw, r, ax, ay i
	var f i
	var az, aA d
	C = m.G0
	c = C - 16
	m.G0 = c
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if E == 3 {
		f = 0
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if g != F {
		goto g
	}
	f = 1
a:
	m.G0 = c + 16
	return f & 1
g:
	az = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = az
	aA = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = aA
	G = *I(p.Add(a, v(u(l0))+8))
	H = *I(p.Add(a, v(u(l0))+4))
	J = Fn35519(m, c, G, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	e = *I(p.Add(a, u(l0)))
	if J < 1 {
		goto h
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if 247 < u((L+-58)&255) {
		h = e
		goto i
	}
	N = 50
	*B(p.Add(a, u(e))) = b(N)
	O = *I(p.Add(a, u(l0)))
	h = O
i:
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 2, 1))))
	if 247 < u((P+-58)&255) {
		goto j
	}
	Q = 50
	*B(p.Add(a, v(u(h))+2)) = b(Q)
j:
	R = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = R | 1
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	T = *I(p.Add(a, v(u(l1))+28))
	U = base.I32_div_s(S-T, i(24))
	j = U
	k = 8
k:
	if j == 0 {
		goto c
	}
	V = *I(p.Add(a, v(u(l1))+28))
	s = V + k
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+-4)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if t == W {
		goto d
	}
	X = *I(p.Add(a, v(u(l0))+8))
	Y = *I(p.Add(a, v(u(l0))+4))
	Z = Fn30711(m, t, X, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if -1 < Z {
		goto d
	}
	w = *I(p.Add(a, u(l0)))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 6, 1))))
	if 247 < u((ab+-58)&255) {
		goto l
	}
	ac = 50
	*B(p.Add(a, v(u(w))+6)) = b(ac)
l:
	ad = *I(p.Add(a, v(u(l0))+12))
	x = ad | 2
	*I(p.Add(a, v(u(l0))+12)) = x
	r = x
e:
	if r != 3 {
		goto m
	}
	f = 0
	goto a
b:
	return 0
c:
	aw = *I(p.Add(a, v(u(l0))+12))
	r = aw
	goto e
h:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 6, 1))))
	if 247 < u((ae+-58)&255) {
		goto n
	}
	af = 50
	*B(p.Add(a, v(u(e))+6)) = b(af)
n:
	ag = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = ag | 2
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	ai = *I(p.Add(a, v(u(l1))+28))
	aj = base.I32_div_s(ah-ai, i(24))
	l = aj
	n = 8
o:
	if l == 0 {
		goto c
	}
	ak = *I(p.Add(a, v(u(l1))+28))
	y = ak + n
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y+-4)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if z == al {
		goto f
	}
	am = *I(p.Add(a, v(u(l0))+8))
	an = *I(p.Add(a, v(u(l0))+4))
	ao = Fn30711(m, z, am, an)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	if ao < 1 {
		goto f
	}
	o = *I(p.Add(a, u(l0)))
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if 247 < u((aq+-58)&255) {
		q = o
		goto p
	}
	ar = 50
	*B(p.Add(a, u(o))) = b(ar)
	as = *I(p.Add(a, u(l0)))
	q = as
p:
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 2, 1))))
	if 247 < u((at+-58)&255) {
		goto q
	}
	au = 50
	*B(p.Add(a, v(u(q))+2)) = b(au)
q:
	av = *I(p.Add(a, v(u(l0))+12))
	A = av | 1
	*I(p.Add(a, v(u(l0))+12)) = A
	r = A
	goto e
d:
	j = j + -1
	k = k + 24
	goto k
f:
	l = l + -1
	n = n + 24
	goto o
m:
	ax = *I(p.Add(a, u(l0)))
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 9, 1))))
	f = ay ^ 1
	goto a
}
func Fn43420(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, c, E, g, F, G, H, J, K, e, L, N, O, h, P, Q i
	var R, S, T, U, j, k, V, s, t, W, X, Y, Z, aa, w, ab i
	var ac, ad, x, ae, af, ag, ah, ai, aj, l, n, ak, y, z, al, am i
	var an, ao, ap, o, aq, ar, as, q, at, au, av, A, aw, r, ax, ay i
	var f i
	var az, aA d
	C = m.G0
	c = C - 16
	m.G0 = c
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if E == 3 {
		f = 0
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if g != F {
		goto g
	}
	f = 1
a:
	m.G0 = c + 16
	return f & 1
g:
	az = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = az
	aA = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = aA
	G = *I(p.Add(a, v(u(l0))+8))
	H = *I(p.Add(a, v(u(l0))+4))
	J = Fn35449(m, c, G, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	e = *I(p.Add(a, u(l0)))
	if J < 1 {
		goto h
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if 247 < u((L+-58)&255) {
		h = e
		goto i
	}
	N = 50
	*B(p.Add(a, u(e))) = b(N)
	O = *I(p.Add(a, u(l0)))
	h = O
i:
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 6, 1))))
	if 247 < u((P+-58)&255) {
		goto j
	}
	Q = 50
	*B(p.Add(a, v(u(h))+6)) = b(Q)
j:
	R = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = R | 1
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	T = *I(p.Add(a, v(u(l1))+28))
	U = base.I32_div_s(S-T, i(24))
	j = U
	k = 8
k:
	if j == 0 {
		goto c
	}
	V = *I(p.Add(a, v(u(l1))+28))
	s = V + k
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+-4)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if t == W {
		goto d
	}
	X = *I(p.Add(a, v(u(l0))+8))
	Y = *I(p.Add(a, v(u(l0))+4))
	Z = Fn30703(m, t, X, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if -1 < Z {
		goto d
	}
	w = *I(p.Add(a, u(l0)))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 2, 1))))
	if 247 < u((ab+-58)&255) {
		goto l
	}
	ac = 50
	*B(p.Add(a, v(u(w))+2)) = b(ac)
l:
	ad = *I(p.Add(a, v(u(l0))+12))
	x = ad | 2
	*I(p.Add(a, v(u(l0))+12)) = x
	r = x
e:
	if r != 3 {
		goto m
	}
	f = 0
	goto a
b:
	return 0
c:
	aw = *I(p.Add(a, v(u(l0))+12))
	r = aw
	goto e
h:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	if 247 < u((ae+-58)&255) {
		goto n
	}
	af = 50
	*B(p.Add(a, v(u(e))+2)) = b(af)
n:
	ag = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = ag | 2
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	ai = *I(p.Add(a, v(u(l1))+28))
	aj = base.I32_div_s(ah-ai, i(24))
	l = aj
	n = 8
o:
	if l == 0 {
		goto c
	}
	ak = *I(p.Add(a, v(u(l1))+28))
	y = ak + n
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y+-4)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if z == al {
		goto f
	}
	am = *I(p.Add(a, v(u(l0))+8))
	an = *I(p.Add(a, v(u(l0))+4))
	ao = Fn30703(m, z, am, an)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	if ao < 1 {
		goto f
	}
	o = *I(p.Add(a, u(l0)))
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if 247 < u((aq+-58)&255) {
		q = o
		goto p
	}
	ar = 50
	*B(p.Add(a, u(o))) = b(ar)
	as = *I(p.Add(a, u(l0)))
	q = as
p:
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 6, 1))))
	if 247 < u((at+-58)&255) {
		goto q
	}
	au = 50
	*B(p.Add(a, v(u(q))+6)) = b(au)
q:
	av = *I(p.Add(a, v(u(l0))+12))
	A = av | 1
	*I(p.Add(a, v(u(l0))+12)) = A
	r = A
	goto e
d:
	j = j + -1
	k = k + 24
	goto k
f:
	l = l + -1
	n = n + 24
	goto o
m:
	ax = *I(p.Add(a, u(l0)))
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 9, 1))))
	f = ay ^ 1
	goto a
}
func Fn43454(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, c, E, g, F, G, H, J, K, e, L, N, O, h, P, Q i
	var R, S, T, U, j, k, V, s, t, W, X, Y, Z, aa, w, ab i
	var ac, ad, x, ae, af, ag, ah, ai, aj, l, n, ak, y, z, al, am i
	var an, ao, ap, o, aq, ar, as, q, at, au, av, A, aw, r, ax, ay i
	var f i
	var az, aA d
	C = m.G0
	c = C - 16
	m.G0 = c
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if E == 3 {
		f = 0
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if g != F {
		goto g
	}
	f = 1
a:
	m.G0 = c + 16
	return f & 1
g:
	az = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = az
	aA = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = aA
	G = *I(p.Add(a, v(u(l0))+8))
	H = *I(p.Add(a, v(u(l0))+4))
	J = Fn35449(m, c, G, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	e = *I(p.Add(a, u(l0)))
	if J < 1 {
		goto h
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if 247 < u((L+-58)&255) {
		h = e
		goto i
	}
	N = 50
	*B(p.Add(a, u(e))) = b(N)
	O = *I(p.Add(a, u(l0)))
	h = O
i:
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 2, 1))))
	if 247 < u((P+-58)&255) {
		goto j
	}
	Q = 50
	*B(p.Add(a, v(u(h))+2)) = b(Q)
j:
	R = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = R | 1
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	T = *I(p.Add(a, v(u(l1))+28))
	U = base.I32_div_s(S-T, i(24))
	j = U
	k = 8
k:
	if j == 0 {
		goto c
	}
	V = *I(p.Add(a, v(u(l1))+28))
	s = V + k
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+-4)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if t == W {
		goto d
	}
	X = *I(p.Add(a, v(u(l0))+8))
	Y = *I(p.Add(a, v(u(l0))+4))
	Z = Fn30703(m, t, X, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if -1 < Z {
		goto d
	}
	w = *I(p.Add(a, u(l0)))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 6, 1))))
	if 247 < u((ab+-58)&255) {
		goto l
	}
	ac = 50
	*B(p.Add(a, v(u(w))+6)) = b(ac)
l:
	ad = *I(p.Add(a, v(u(l0))+12))
	x = ad | 2
	*I(p.Add(a, v(u(l0))+12)) = x
	r = x
e:
	if r != 3 {
		goto m
	}
	f = 0
	goto a
b:
	return 0
c:
	aw = *I(p.Add(a, v(u(l0))+12))
	r = aw
	goto e
h:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 6, 1))))
	if 247 < u((ae+-58)&255) {
		goto n
	}
	af = 50
	*B(p.Add(a, v(u(e))+6)) = b(af)
n:
	ag = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = ag | 2
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	ai = *I(p.Add(a, v(u(l1))+28))
	aj = base.I32_div_s(ah-ai, i(24))
	l = aj
	n = 8
o:
	if l == 0 {
		goto c
	}
	ak = *I(p.Add(a, v(u(l1))+28))
	y = ak + n
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y+-4)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if z == al {
		goto f
	}
	am = *I(p.Add(a, v(u(l0))+8))
	an = *I(p.Add(a, v(u(l0))+4))
	ao = Fn30703(m, z, am, an)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	if ao < 1 {
		goto f
	}
	o = *I(p.Add(a, u(l0)))
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if 247 < u((aq+-58)&255) {
		q = o
		goto p
	}
	ar = 50
	*B(p.Add(a, u(o))) = b(ar)
	as = *I(p.Add(a, u(l0)))
	q = as
p:
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 2, 1))))
	if 247 < u((at+-58)&255) {
		goto q
	}
	au = 50
	*B(p.Add(a, v(u(q))+2)) = b(au)
q:
	av = *I(p.Add(a, v(u(l0))+12))
	A = av | 1
	*I(p.Add(a, v(u(l0))+12)) = A
	r = A
	goto e
d:
	j = j + -1
	k = k + 24
	goto k
f:
	l = l + -1
	n = n + 24
	goto o
m:
	ax = *I(p.Add(a, u(l0)))
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 9, 1))))
	f = ay ^ 1
	goto a
}
func Fn43650(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var af, d, ag, ah, x, ai, q, aj, y, ak, z, al, am, o, an, ao i
	var r, A, C, ap, aq, ar, D, as, E, at, e, h, au, F, G, av i
	var aw, ax, ay, s, az, aA, H, aB, K, aC, f, l, aD, L, N, aE i
	var aF, aG, aH, aI, aJ, O, aK, aL, P, aM, aN, aO, aP, aQ, aR, aS i
	var aT, Q, g, aU, aV, aW, aX, aY, aZ, R, S, T, a0, a1, a2, U i
	var a3, a4, t, w, V, W, c, a5, a6, a7, a8, a9, X, ba, bb, Y i
	var Z, bc, bd, aa, be, bf, ab, ac, bg, n i
	var bh, bi, ad, bj, bk, bl, bm, ae, bn j
	_, _ = a9, bd
	af = m.G0
	d = af - 4048
	m.G0 = d
	ag = Fn43618(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		n = 1
		goto b
	}
	x = 0
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	if ai == 2 {
		n = x
		goto b
	}
	q = *I(p.Add(a, v(u(l1))+24))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4604, 4)))
	y = l0 + 4604
	ak = *I(p.Add(a, v(u(l0))+v(k[23])))
	if ak < 0 {
		goto g
	}
	z = y
h:
	al = *I(p.Add(a, base.MemoryEA(m, 0, 18376480, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(z+am*36)), 0, 4)))
	bh = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 544, 8)))
	if bh != -1 {
		goto i
	}
	bi = *J(p.Add(a, v(u(l0))+1440))
	Fn43740(m, l0, d+8)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	*J(p.Add(a, v(u(o))+544)) = ad
	Fn43627(m, o+280, ad)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if bi&1572864 == 0 {
		goto c
	}
	r = *I(p.Add(a, k[24]))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6216, 4)))
	C = 1
	*I(p.Add(a, v(u(l0))+v(k[25]))) = A | C
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6232, 1))))
	if ap != C {
		goto j
	}
	*I(p.Add(a, v(u(l0))+v(k[25]))) = A | 8193
j:
	aq = *I(p.Add(a, v(u(l0))+v(k[26])))
	ar = *I(p.Add(a, v(u(l0))+v(k[23])))
	if ar < 0 {
		goto k
	}
	D = l0 + 4604
l:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	E = D + as*36
	at = *I(p.Add(a, base.MemoryEA(m, v(u(E+12)), 12, 4)))
	if at != 0 {
		goto c
	}
	e = *I(p.Add(a, v(u(l0))+v(k[27])))
	h = E + 20
	au = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 1))) = b(au)
	*I(p.Add(a, v(u(h))+4)) = r
	F = e + 32
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if G == h {
		goto m
	}
	*I(p.Add(a, u(h))) = G
m:
	*I(p.Add(a, u(F))) = h
	av = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 56, 4)))
	if av != 0 {
		goto n
	}
	aw = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e+16)), 8, 1))) = b(aw)
n:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	if ax != -1 {
		goto c
	}
	*I(p.Add(a, v(u(e))+40)) = 1
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 8))) = 20
	bj = *J(p.Add(a, v(u(l0))+v(k[28])))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 52, 8))) = 7235411361152596301
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 8))) = bj
	ay = *I(p.Add(a, k[29]))
	*I(p.Add(a, v(u(e))+60)) = ay
c:
	s = *I(p.Add(a, k[24]))
	az = *I(p.Add(a, v(u(l0))+v(k[26])))
	aA = *I(p.Add(a, v(u(l0))+v(k[23])))
	if aA < 0 {
		goto o
	}
	H = l0 + 4604
p:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	K = H + aB*36
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(K+0)), 12, 4)))
	if aC != 0 {
		goto d
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5844, 4)))
	l = K + 8
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 1))) = b(aD)
	*I(p.Add(a, v(u(l))+4)) = s
	L = f + 16
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if N == l {
		goto q
	}
	*I(p.Add(a, u(l))) = N
q:
	*I(p.Add(a, u(L))) = l
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 56, 4)))
	if aE != 0 {
		goto r
	}
	aF = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f+0)), 8, 1))) = b(aF)
r:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	if aG != -1 {
		goto d
	}
	*I(p.Add(a, v(u(f))+40)) = 1
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 44, 8))) = 20
	bk = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 6184, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 52, 8))) = 7235411361152596301
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 64, 8))) = bk
	aH = *I(p.Add(a, k[29]))
	*I(p.Add(a, v(u(f))+60)) = aH
d:
	aI = *I(p.Add(a, v(u(l0))+v(k[26])))
	aJ = *I(p.Add(a, v(u(l0))+v(k[23])))
	if aJ < 0 {
		goto s
	}
	O = y
t:
	aK = *I(p.Add(a, k[24]))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 8, 4)))
	P = O + aL*36
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 16, 1))))
	aN = aM | 1
	*B(p.Add(a, v(u(P))+16)) = b(aN)
i:
	aO = *I(p.Add(a, u(l1)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 20, 4)))
	aQ = m.T0[aP].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ != 2 {
		goto u
	}
	aS = *I(p.Add(a, u(l1)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS+-12)), 0, 4)))
	bl = *J(p.Add(a, base.MemoryEA(m, v(u(l1+aT)), 3280, 8)))
	if bl != -1 {
		n = x
		goto b
	}
u:
	if q == 2 {
		goto v
	}
	Q = 16
w:
	g = o + Q
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 248, 4)))
	if aU != 0 {
		goto e
	}
	aV = *I(p.Add(a, v(u(g))+152))
	if aV != 2 {
		goto x
	}
	aW = *I(p.Add(a, v(u(g))+104))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4)))
	aY = *I(p.Add(a, v(u(g))+56))
	aZ = *I(p.Add(a, v(u(g))+84))
	ae = base.I64_extend_i32_s(aX + aY - aZ)
y:
	if ae != 0 {
		goto e
	}
	R = 5
	S = 10996804
	if q != 2 {
		t = S
		w = R
		goto f
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5844, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 204, 4)))
	if a0 != 1 {
		t = S
		w = R
		goto f
	}
	a1 = Fn28426(m, T+40, d+3760)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = a1
	U = d + 3456
	a3 = Fn9424(m, U, 184639, d)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	t = U
	w = a3
f:
	V = 0
	W = 1
	c = Fn44047(m, d+8, l0, t, w, base.B2i32(q == 2), V, W, V, W)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = Fn43607(m, g, c)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto z
	}
	bd = 11010312
	aa = *I(p.Add(a, base.MemoryEA(m, 11010312, 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = aa
	be = *I(p.Add(a, base.MemoryEA(m, v(u(aa+-12)), 0, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, 11010312, 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+be)), 0, 4))) = bf
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4)))
	if ab == 0 {
		goto A
	}
	Fn9058(m, ab)
	a = m.M
A:
	*I(p.Add(a, u(c))) = 11011844
	ac = *I(p.Add(a, v(u(c))+4))
	if ac == 0 {
		goto B
	}
	bg = i(*B(p.Add(a, v(u(c))+8)))
	if bg != 1 {
		goto C
	}
	Fn9058(m, ac)
	a = m.M
C:
	*I(p.Add(a, v(u(c))+4)) = 0
B:
	if a6 != 0 {
		n = 1
		goto b
	}
e:
	n = 0
b:
	m.G0 = d + 4048
	return n
a:
	return 0
g:
	z = aj
	goto h
k:
	D = aq
	goto l
o:
	H = az
	goto p
s:
	O = aI
	goto t
v:
	Q = 280
	goto w
x:
	bm = *J(p.Add(a, v(u(g))+64))
	ae = bm
	goto y
z:
	a8 = i(m.ExcTag)
	bn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	a9 = 11010312
	X = *I(p.Add(a, base.MemoryEA(m, 11010312, 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = X
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(X+-12)), 0, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, 11010312, 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+ba)), 0, 4))) = bb
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4)))
	if Y == 0 {
		goto D
	}
	Fn9058(m, Y)
	a = m.M
D:
	*I(p.Add(a, u(c))) = 11011844
	Z = *I(p.Add(a, v(u(c))+4))
	if Z == 0 {
		goto E
	}
	bc = i(*B(p.Add(a, v(u(c))+8)))
	if bc != 1 {
		goto F
	}
	Fn9058(m, Z)
	a = m.M
F:
	*I(p.Add(a, v(u(c))+4)) = 0
E:
	{
		m.ExcTag = u(a8)
		m.ExcVals[0] = v(bn)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn44796(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, O, c, e, P, h, B, Q, R, x, j, b, y, z, S, C i
	var T, k, l, n, D, U, o, E, d, q, r, s, V, g, t, W i
	var X, Y, Z, aa, w, A, G, H, J, K, ab, ac, L, ad, ae i
	var af f
	if l1 == 1 {
		c = 2
		goto c
	}
	if l1&(l1+-1) != 0 {
		goto h
	}
	c = l1
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(e) < u(c) {
		b = c
		goto i
	}
	if u(e) <= u(c) {
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	af = *F(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	h = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(P), af)))
	if u(e) < 3 {
		goto d
	}
	if 1 < u(base.I32_popcnt(e)) {
		goto d
	}
	if u(h) < 2 {
		goto j
	}
	B = i(1) << (uint(32-base.I32_clz(h+-1)) % 32)
k:
	x = B
l:
	if u(x) < u(c) {
		goto m
	}
	j = x
n:
	if u(e) <= u(j) {
		goto b
	}
	if j == 0 {
		goto o
	}
	b = j
i:
	if 1073741824 <= u(b) {
		goto p
	}
	y = b << 2
	z = Fn52206(m, y, 1040)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if z == 0 {
		goto q
	}
	C = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = z
	if C == 0 {
		k = z
		goto r
	}
	Fn9058(m, C)
	a = m.M
	T = *I(p.Add(a, u(l0)))
	k = T
r:
	*I(p.Add(a, v(u(l0))+4)) = b
	if y == 0 {
		goto s
	}
	base.MemoryFill(m, k, i(0), y)
s:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if l == 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	D = base.I32_popcnt(b)
	if 1 < u(D) {
		goto t
	}
	o = n & (b + -1)
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(k+o<<2)), 0, 4))) = l0 + 12
	E = *I(p.Add(a, u(l)))
	if E == 0 {
		goto b
	}
	d = E
	q = l
	r = o
u:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if 1 < u(D) {
		goto v
	}
	g = s & (b + -1)
f:
	if g != r {
		goto w
	}
	w = d
	A = r
g:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if G != 0 {
		d = G
		q = w
		r = A
		goto u
	}
b:
	return
h:
	N = Fn7927(m, l1)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		c = N
		goto c
	}
a:
	return
q:
	L = Fn9036(m, 4)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = 9706628
	Fn9040(m, L, 9706744, 3542)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	K = Fn9036(m, 4)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = 9706628
	Fn9040(m, K, 9706744, 3542)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	H = *I(p.Add(a, u(l0)))
	J = 0
	*I(p.Add(a, u(l0))) = J
	if H == J {
		goto x
	}
	Fn9058(m, H)
	a = m.M
x:
	*I(p.Add(a, v(u(l0))+4)) = 0
	goto b
d:
	Q = Fn7927(m, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	x = Q
	goto l
j:
	B = h
	goto k
m:
	j = c
	goto n
t:
	if u(n) < u(b) {
		o = n
		goto e
	}
	U = base.I32_rem_u_s(n, b)
	o = U
	goto e
v:
	if u(s) < u(b) {
		g = s
		goto f
	}
	V = base.I32_rem_u_s(s, b)
	g = V
	goto f
w:
	t = k + g<<2
	W = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if W == 0 {
		*I(p.Add(a, u(t))) = q
		w = d
		A = g
		goto g
	}
	X = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = X
	Y = *I(p.Add(a, u(t)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	*I(p.Add(a, u(d))) = Z
	aa = *I(p.Add(a, u(t)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = d
	w = q
	A = r
	goto g
}
func Fn45363(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, K, c, L, N, O, P, Q, R, T, U, V, W, X, Y, d i
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao i
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, s, t, aB, aC i
	var aD, aE, aF, aG, w, g, e, x, y, l, z, aH, n, A, aI, aJ i
	var aK, aL, C, k, f, D, E, o, F, aM, q, G, aN i
	var aO, aP, aQ j
	_, _ = aE, aJ
	r = 0
	K = m.G0
	c = K - 3184
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 3168, 4))) = r
	*J(p.Add(a, v(u(c))+3160)) = 0
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(L+N*1200)), 100, 4)))
	*I(p.Add(a, v(u(c))+3156)) = 1
	*H(p.Add(a, v(u(c))+80)) = h(r)
	*J(p.Add(a, v(u(c))+72)) = 4294967296
	P = Fn45974(m, c+72, O, 3)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto d
	}
e:
	base.MemoryFill(m, c+16, i(0), i(56))
	R = *I(p.Add(a, v(u(l1))+12))
	T = *I(p.Add(a, v(u(l1))+72))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(R+T*1200)), 100, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 48, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 3172, 4))) = V
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 3176, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 3180, 4))) = c + 3172
	aO = *J(p.Add(a, v(u(c))+3176))
	*J(p.Add(a, v(u(c))+8)) = aO
	Fn45359(m, c+16, c+8)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	Fn45360(m, c+3160, c+16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	al = i(*S(p.Add(a, v(u(c))+71)))
	if -1 < al {
		goto f
	}
	am = *I(p.Add(a, v(u(c))+60))
	an = *I(p.Add(a, v(u(c))+68))
	Fn9018(m, am, an&2147483647)
	a = m.M
f:
	ao = i(*S(p.Add(a, v(u(c))+55)))
	if -1 < ao {
		goto g
	}
	ap = *I(p.Add(a, v(u(c))+44))
	aq = *I(p.Add(a, v(u(c))+52))
	Fn9018(m, ap, aq&2147483647)
	a = m.M
g:
	ar = i(*S(p.Add(a, v(u(c))+39)))
	if -1 < ar {
		goto h
	}
	as = *I(p.Add(a, v(u(c))+28))
	at = *I(p.Add(a, v(u(c))+36))
	Fn9018(m, as, at&2147483647)
	a = m.M
h:
	au = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < au {
		goto i
	}
	av = *I(p.Add(a, v(u(c))+16))
	aw = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, av, aw&2147483647)
	a = m.M
i:
	ax = Fn45977(m, c+72)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		goto e
	}
d:
	az = Fn45976(m, c+72)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
	*J(p.Add(a, v(u(l0))+4)) = 0
	*B(p.Add(a, u(l0))) = b(az)
	s = *I(p.Add(a, v(u(c))+3160))
	t = *I(p.Add(a, v(u(c))+3164))
	aB = base.I32_div_s(t-s, i(56))
	Fn45358(m, l0+4, s, t, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aJ = Fn45976(m, c+72)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto j
	}
	*I(p.Add(a, v(u(c))+72)) = c + 3160
	C = c + 72
	k = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if f == 0 {
		goto k
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if f == D {
		q = f
		G = k
		goto l
	}
	E = D
m:
	o = E + -56
	Fn45325(m, o)
	a = m.M
	if o != f {
		E = o
		goto m
	}
	F = *I(p.Add(a, u(C)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	q = aM
	G = F
l:
	*I(p.Add(a, v(u(k))+4)) = f
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	Fn9018(m, q, aN-q)
	a = m.M
k:
	m.G0 = c + 3184
	return
a:
	aD = i(m.ExcTag)
	aQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aE = Fn45976(m, c+72)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4))) = c + 3160
	w = c + 72
	g = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if e == 0 {
		goto o
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if e == x {
		n = e
		A = g
		goto p
	}
	y = x
q:
	l = y + -56
	Fn45325(m, l)
	a = m.M
	if l != e {
		y = l
		goto q
	}
	z = *I(p.Add(a, u(w)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	n = aH
	A = z
p:
	*I(p.Add(a, v(u(g))+4)) = e
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	Fn9018(m, n, aI-n)
	a = m.M
o:
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(aQ)
		m.ExcPending = 1
	}
c:
	return
b:
	Y = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	d = c + 16
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 55, 1))))
	if -1 < Z {
		goto r
	}
	aa = *I(p.Add(a, v(u(d))+44))
	ab = *I(p.Add(a, v(u(d))+52))
	Fn9018(m, aa, ab&2147483647)
	a = m.M
r:
	ac = i(*S(p.Add(a, v(u(d))+39)))
	if -1 < ac {
		goto s
	}
	ad = *I(p.Add(a, v(u(d))+28))
	ae = *I(p.Add(a, v(u(d))+36))
	Fn9018(m, ad, ae&2147483647)
	a = m.M
s:
	af = i(*S(p.Add(a, v(u(d))+23)))
	if -1 < af {
		goto t
	}
	ag = *I(p.Add(a, v(u(d))+12))
	ah = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, ag, ah&2147483647)
	a = m.M
t:
	ai = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < ai {
		goto u
	}
	aj = *I(p.Add(a, u(d)))
	ak = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, aj, ak&2147483647)
	a = m.M
u:
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(aP)
		m.ExcPending = 1
	}
	goto a
n:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn45815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ad, d, ae, b, af, ag, l, K, ah, n, L, c, N, o, ai, aj i
	var ak, O, e, al, q, r, am, an, s, P, f, Q, t, R, w, ao i
	var x, y, ap, z, A, aq, ar, as, at, au, av, aw, ax, ay, az, S i
	var C, D, g, T, E, aA, U, aB, V, W, aC, aD, F, G, h, X i
	var H, aE, Y, aF, Z, aa, ab, aG, ac i
	var aH j
	_, _, _ = aq, at, ax
	ad = m.G0
	d = ad - 32
	m.G0 = d
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 8333, 1))))
	if ae == 0 {
		goto j
	}
	b = Fn9626(m, d+16)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = 0
	K = Fn64572(m, ag, 65536, l, l)
	a = m.M
	if K == l {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = 1
k:
	ah = *I(p.Add(a, u(b)))
	n = 0
	L = Fn64572(m, ah, 2, n, n)
	a = m.M
	if L == n {
		goto l
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = 13405
l:
	c = 35
m:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[30]))), 0, 1))))
	if N == 47 {
		goto c
	}
	if N == 92 {
		goto c
	}
	c = c + -1
	goto m
d:
	m.G0 = d + 32
	return ac
n:
	ax = Fn9629(m, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1756, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 52, 4)))
	C = 13117
	D = 0
	g = -40
o:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(k[13]))), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(k[14]))), 0, 4)))
	if C < E {
		goto e
	}
	if T+E <= C {
		goto e
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	U = 2
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA+(C-E)<<(uint(U)%32)+D<<(uint(U)%32))), 0, 4)))
	W = aB
p:
	aC = *I(p.Add(a, u(l2)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	F = 13405
	G = 0
	h = -40
q:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(k[13]))), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(k[14]))), 0, 4)))
	if F < H {
		goto f
	}
	if X+H <= F {
		goto f
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	Y = 2
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE+(F-H)<<(uint(Y)%32)+G<<(uint(Y)%32))), 0, 4)))
	aa = aF
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = aa
	ab = 1
	m.T0[aD].(func(*base.Module, i, i, i, i, i))(m, l2, ab, 13117, W, d)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	ac = ab
	goto d
j:
	av = Fn45850(m, l0, l1, l2, l3, l4, l5, 0, 1)
	a = m.M
	aw = m.ExcPending
	if aw == 0 {
		ac = av
		goto d
	}
a:
	return 0
c:
	o = 0
	if (c+-3)&-5 != 17 {
		e = o
		goto b
	}
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[31]))), 0, 1))))
	if ai != 112 {
		e = o
		goto b
	}
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[32]))), 0, 1))))
	if aj != 108 {
		e = o
		goto b
	}
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[33]))), 0, 1))))
	if ak == 95 {
		goto s
	}
	O = 0
t:
	e = O
b:
	if e == 0 {
		goto g
	}
	al = *I(p.Add(a, u(b)))
	q = 0
	r = Fn64572(m, al, 512, q, q)
	a = m.M
	if r == q {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = e
	am = Fn9478(m, e)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = am
g:
	an = *I(p.Add(a, u(b)))
	s = 0
	P = Fn64572(m, an, 128, s, s)
	a = m.M
	if P == s {
		goto u
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = 8443
u:
	f = 31
v:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[33]))), 0, 1))))
	if Q == 47 {
		goto h
	}
	if Q == 92 {
		goto h
	}
	t = -1
	R = f + t
	if R != t {
		f = R
		goto v
	}
	w = t
w:
	ao = *I(p.Add(a, u(b)))
	x = 0
	y = Fn64572(m, ao, 64, x, x)
	a = m.M
	if y == x {
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = 30 - w
	*I(p.Add(a, u(y))) = w + 519067
x:
	ap = *I(p.Add(a, u(b)))
	z = 0
	A = Fn64572(m, ap, 256, z, z)
	a = m.M
	if A == z {
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = 31
	*I(p.Add(a, u(A))) = 438420
y:
	aq = Fn9627(m, b, 13405, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto z
	}
	goto n
s:
	O = 305676
	goto t
z:
	as = i(m.ExcTag)
	aH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	at = Fn9629(m, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	{
		m.ExcTag = u(as)
		m.ExcVals[0] = v(aH)
		m.ExcPending = 1
	}
	goto a
h:
	w = f
	goto w
A:
	W = 433701
	goto p
e:
	V = g + 4
	if V != 0 {
		D = T + D
		g = V
		goto o
	}
	goto A
i:
	aa = 433701
	goto r
f:
	Z = h + 4
	if Z != 0 {
		G = X + G
		h = Z
		goto q
	}
	goto i
	goto i
}
func Fn46782(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, c, N, O, f, P, A, Q, R, T, U, V, W, b, X, Y i
	var h, C, Z, l, D, d, E, n, aa, ab, ac, F, e, ad, o, q i
	var ae, af, r, G, g, H, s, K, t, ag, w, x, ah, y, z, ai i
	var aj, ak, al, am, an, ao i
	var ap, aq j
	_, _, _ = ai, al, an
	L = m.G0
	c = L - 32
	m.G0 = c
	N = Fn48400(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	f = Fn11138(m, c+16, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	A = Fn48413(m, N, l0, f, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto h
	}
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < V {
		goto i
	}
	W = *I(p.Add(a, u(f)))
	Fn9058(m, W)
	a = m.M
i:
	if A == 0 {
		goto d
	}
	b = Fn9626(m, c+16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = 0
	C = Fn64572(m, Y, 65536, h, h)
	a = m.M
	if C == h {
		goto j
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 1
j:
	Z = *I(p.Add(a, u(b)))
	l = 0
	D = Fn64572(m, Z, 2, l, l)
	a = m.M
	if D == l {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = 14063
k:
	d = 54
l:
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[34]))), 0, 1))))
	if E == 47 {
		goto e
	}
	if E == 92 {
		goto e
	}
	d = d + -1
	goto l
h:
	R = i(m.ExcTag)
	ap = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < T {
		goto m
	}
	U = *I(p.Add(a, u(f)))
	Fn9058(m, U)
	a = m.M
m:
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(ap)
		m.ExcPending = 1
	}
a:
	return 0
c:
	goto a
d:
	m.G0 = c + 32
	return A
e:
	n = 0
	if j(1)<<(uint(base.I64_extend_i32_u(d+-3))%64)&72569914916864 == 0 {
		e = n
		goto b
	}
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[35]))), 0, 1))))
	if aa != 112 {
		e = n
		goto b
	}
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[36]))), 0, 1))))
	if ab != 108 {
		e = n
		goto b
	}
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[37]))), 0, 1))))
	if ac == 95 {
		goto n
	}
	F = 0
o:
	e = F
b:
	if e == 0 {
		goto f
	}
	ad = *I(p.Add(a, u(b)))
	o = 0
	q = Fn64572(m, ad, 512, o, o)
	a = m.M
	if q == o {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = e
	ae = Fn9478(m, e)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4))) = ae
f:
	af = *I(p.Add(a, u(b)))
	r = 0
	G = Fn64572(m, af, 128, r, r)
	a = m.M
	if G == r {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = 1130
p:
	g = 50
q:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[37]))), 0, 1))))
	if H == 47 {
		goto g
	}
	if H == 92 {
		goto g
	}
	s = -1
	K = g + s
	if K != s {
		g = K
		goto q
	}
	t = s
r:
	ag = *I(p.Add(a, u(b)))
	w = 0
	x = Fn64572(m, ag, 64, w, w)
	a = m.M
	if x == w {
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = 49 - t
	*I(p.Add(a, u(x))) = t + 508394
s:
	ah = *I(p.Add(a, u(b)))
	y = 0
	z = Fn64572(m, ah, 256, y, y)
	a = m.M
	if z == y {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))) = 7
	*I(p.Add(a, u(z))) = 248876
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = l1
	ai = Fn9627(m, b, 14063, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto u
	}
	an = Fn9629(m, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto d
n:
	F = 305676
	goto o
u:
	ak = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	al = Fn9629(m, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	goto a
g:
	t = g
	goto r
}
func Fn49203(m *base.Module) {
	a := m.M
	var B, b, C, D, E, F, G, H, K, d, L, h, N, O, l, P i
	var Q, n, R, T, o, U, V, q, W, X, r, Y, Z, s, aa, ab i
	var c, ac, e, ad, ae, af, ag, ah, f, t, w, ai, aj, x, g, y i
	var z, ak, al, A, am, an i
	var ao, ap, aq, ar j
	_, _, _, _, _, _, _, _, _, _, _, _ = C, E, H, N, P, R, U, W, Y, aa, af, am
	B = m.G0
	b = B - 128
	m.G0 = b
	base.MemoryCopy(m, b+24, i(11063396), i(44))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 124, 4))) = 11
	*I(p.Add(a, v(u(b))+120)) = b + 24
	ao = *J(p.Add(a, v(u(b))+120))
	*J(p.Add(a, v(u(b))+8)) = ao
	C = Fn46662(m, 18389672, b+8, b+23)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = Fn9255(m, 19971, 0, 1024)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 18389688, 8))) = 0
	*I(p.Add(a, k[38])) = 18389688
	H = Fn9255(m, 19972, G, 1024)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	d = Fn11138(m, b+24, 99215)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		c = b + 24
		goto a
	}
	h = d + 12
	N = Fn11138(m, h, 389467)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		c = h
		goto a
	}
	l = d + 24
	P = Fn11138(m, l, 72306)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		c = l
		goto a
	}
	n = d + 36
	R = Fn11138(m, n, 23229)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		c = n
		goto a
	}
	o = d + 48
	U = Fn11138(m, o, 426443)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		c = o
		goto a
	}
	q = d + 60
	W = Fn11138(m, q, 238331)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		c = q
		goto a
	}
	r = d + 72
	Y = Fn11138(m, r, 32827)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		c = r
		goto a
	}
	s = d + 84
	aa = Fn11138(m, s, 316027)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		c = s
		goto a
	}
	*I(p.Add(a, v(u(b))+124)) = 8
	*I(p.Add(a, v(u(b))+120)) = d
	aq = *J(p.Add(a, v(u(b))+120))
	*J(p.Add(a, u(b))) = aq
	af = Fn48750(m, 18389696, b, b+23)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	g = 96
d:
	y = b + 24 + g
	z = -1
	ak = i(*S(p.Add(a, base.MemoryEA(m, v(u(y+z)), 0, 1))))
	if z < ak {
		goto e
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(y+-12)), 0, 4)))
	Fn9058(m, al)
	a = m.M
e:
	A = g + -12
	if A != 0 {
		g = A
		goto d
	}
	am = Fn9255(m, 19973, 0, 1024)
	a = m.M
	an = m.ExcPending
	if an == 0 {
		m.G0 = b + 128
		return
	}
b:
	return
a:
	ac = i(m.ExcTag)
	ap = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if b+24 == c {
		goto f
	}
	e = c + -12
g:
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(e+11)), 0, 1))))
	if -1 < ad {
		goto h
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn9058(m, ae)
	a = m.M
h:
	if e != b+24 {
		e = e + -12
		goto g
	}
f:
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(ap)
		m.ExcPending = 1
	}
	goto b
c:
	ah = i(m.ExcTag)
	ar = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	f = 96
i:
	t = b + 24 + f
	w = -1
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(t+w)), 0, 1))))
	if w < ai {
		goto j
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(t+-12)), 0, 4)))
	Fn9058(m, aj)
	a = m.M
j:
	x = f + -12
	if x != 0 {
		f = x
		goto i
	}
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(ar)
		m.ExcPending = 1
	}
	goto b
}
func Fn52096(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int64, l5 int64) int32 {
	var ad u
	a := m.M
	var ae, af, k, ag, y, ah, ai, aj, d, ak, z, al, am, an, A, q i
	var ao, ap, aq, ar, C, as, at, D, f, e, E, au, av, aw, ax, F i
	var G, K, L, N, r, l, g, n, O, ay, az, aA, aB, P, Q, R i
	var S, o, T, V, W, aC, aD, X, s, aE, aF, aG, aH, aI, aJ, Y i
	var Z, aK, aL, aM, aa, ab, ac, t, aN, c, aO, aP, aQ, w, x, aR i
	var aS, aT, aU, aV i
	var aW, aX, aY, aZ, a0 j
	_, _, _, _, _, _, _, _ = ai, aj, am, ap, aF, aP, aS, aU
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if ae == 0 {
		goto f
	}
	aW = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))))
	if l2 != aW {
		goto c
	}
	af = *I(p.Add(a, v(u(l0))+4))
	if l3 != af {
		goto c
	}
	k = l0 + 112
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if ag&15 != 0 {
		goto g
	}
	y = 0
	ah = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, k, i(4), 4))), base.Ui32(y), base.Ui32(i(10))))
	if ah == y {
		goto h
	}
g:
	ai = Fn9547(m, k, 0)
	a = m.M
h:
	if l4 == 0 {
		goto i
	}
	aX = j(*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4))))
	aY = base.I64_div_u_s(l4*aX, j(100))
	*J(p.Add(a, v(u(l0))+16)) = aY + 1
i:
	if l5 == 0 {
		goto j
	}
	aZ = j(*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4))))
	a0 = base.I64_div_u_s(l5*aZ, j(100))
	*J(p.Add(a, v(u(l0))+24)) = a0
j:
	aj = Fn9550(m, k)
	a = m.M
f:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	return aV
c:
	d = l0 + 112
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if ak&15 != 0 {
		goto k
	}
	z = 0
	al = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(z), base.Ui32(i(10))))
	if al == z {
		goto l
	}
k:
	am = Fn9547(m, d, 0)
	a = m.M
l:
	an = i(*B(p.Add(a, v(u(l0))+1)))
	if an != 1 {
		goto m
	}
	A = l0 + 140
n:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if q != 0 {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4))) = l1
p:
	*I(p.Add(a, u(A))) = l1
q:
	ap = Fn9522(m, l1, d)
	a = m.M
	aq = *I(p.Add(a, v(u(l1))+52))
	if aq != 0 {
		goto q
	}
	ar = i(*B(p.Add(a, v(u(l0))+1)))
	if ar != 0 {
		goto n
	}
m:
	C = 1
	*B(p.Add(a, v(u(l0))+1)) = b(C)
	as = i(*B(p.Add(a, v(u(l0))+3)))
	if as != C {
		goto r
	}
	at = 1
	*B(p.Add(a, v(u(l0))+2)) = b(at)
	D = 0
	f = D
	e = D
a:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0+156+f<<2)), 0, 4)))
	if E != 0 {
		goto s
	}
	G = e
	K = e
t:
	L = f + 1
	if L != 128 {
		f = L
		e = G
		goto a
	}
	N = 0
	if K != 0 {
		f = N
		e = N
		goto a
	}
	r = 0
	l = r
	g = r
	n = r
d:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0+668+l<<2)), 0, 4)))
	if O != 0 {
		goto u
	}
	R = g
	S = g
	o = n
v:
	T = l + 1
	if T != 128 {
		l = T
		g = R
		n = o
		goto d
	}
	V = 0
	if S != 0 {
		l = V
		g = V
		n = o
		goto d
	}
	W = 0
	if o != 0 {
		f = W
		e = W
		goto a
	}
	aC = 0
	*B(p.Add(a, v(u(l0))+2)) = b(aC)
r:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if aD == 0 {
		goto w
	}
	X = l0 + 144
x:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	if s != 0 {
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4))) = l1
z:
	*I(p.Add(a, u(X))) = l1
A:
	aF = Fn9522(m, l1, d)
	a = m.M
	aG = *I(p.Add(a, v(u(l1))+52))
	if aG != 0 {
		goto A
	}
	aH = *I(p.Add(a, v(u(l0))+72))
	if aH != 0 {
		goto x
	}
w:
	aI = i(*B(p.Add(a, u(l0))))
	if aI != 1 {
		goto B
	}
	aJ = *I(p.Add(a, v(u(l0))+52))
	if aJ < 1 {
		goto C
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	if Y == 0 {
		goto D
	}
	Fn9058(m, Y)
	a = m.M
	Z = 0
	*I(p.Add(a, v(u(l0))+100)) = Z
	aK = *I(p.Add(a, v(u(l0))+96))
	Fn9058(m, aK)
	a = m.M
	*I(p.Add(a, v(u(l0))+96)) = Z
D:
	*I(p.Add(a, v(u(l0))+64)) = 0
	*I(p.Add(a, v(u(l0))+52)) = -1
C:
	*J(p.Add(a, v(u(l0))+56)) = 0
B:
	aL = Fn52095(m, l0, l2, l3, l4, l5)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	ab = aL
E:
	ac = 0
	*B(p.Add(a, v(u(l0))+1)) = b(ac)
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	if t == ac {
		goto F
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 52, 4)))
	c = aN
G:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if aO != 0 {
		goto H
	}
	aP = Fn9521(m, c, 1)
	a = m.M
I:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	*I(p.Add(a, v(u(c))+52)) = 0
	if c != t {
		c = aT
		goto G
	}
	*I(p.Add(a, v(u(l0))+140)) = 0
F:
	aU = Fn9550(m, d)
	a = m.M
	return ab
o:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 52, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4))) = ao
	*I(p.Add(a, v(u(q))+52)) = l1
	goto p
e:
	aa = 0
	*H(p.Add(a, v(u(l0))+2)) = h(aa)
	ab = aa
	goto E
s:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 12, 4)))
	aw = Fn52098(m, l0, l1, av, 3)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	if aw != 0 {
		goto e
	}
	F = e + 1
	G = F
	K = F
	goto t
b:
	return 0
u:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 12, 4)))
	aA = Fn52098(m, l0, l1, az, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	if aA != 0 {
		goto e
	}
	P = 1
	Q = g + P
	R = Q
	S = Q
	o = n + P
	goto v
y:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 52, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4))) = aE
	*I(p.Add(a, v(u(s))+52)) = l1
	goto z
H:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if aQ == 0 {
		goto J
	}
	w = c + 8
K:
	ad++
	if ad&16383 == 0 {
		base.SpinRelax()
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	aR = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, w, i(0), 4))), base.Ui32(x), base.Ui32(x+1)))
	if x != aR {
		goto K
	}
	aS = Fn9368(m, w, 1)
	a = m.M
J:
	goto I
}
func Fn52351(m *base.Module, l0 int32) {
	a := m.M
	var ak, c, D, g, E, al, F, am, an, ao, G, H, K, s, h, L i
	var N, ap, aq, ar, t, O, as, P, at, au, Q, R, l, av, w, S i
	var T, aw, ax, U, e, n, d, x, V, ay, W, X, az, Y, aA, Z i
	var o, aB, aC, f, aD, aE, aF, aa, aG, y, aH, q, r, z, ab, ac i
	var ad, ae, af, aI, aJ, aK, aL, aM, ag, A, ah, aN, ai, C, aj, aO i
	var aP i
	var aQ j
	_, _, _, _, _ = an, aq, aJ, aL, aO
	ak = m.G0
	c = ak - 576
	m.G0 = c
	D = Fn9486(m, l0, 47)
	a = m.M
	if D != 0 {
		goto j
	}
	g = l0
k:
	E = Fn9486(m, g, 46)
	a = m.M
	if E != 0 {
		F = E
		goto l
	}
	al = Fn9478(m, g)
	a = m.M
	F = g + al
l:
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	an = Fn9419(m, 1027402)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if G == 0 {
		goto b
	}
	H = G
	K = 0
	s = l0
m:
	if H&255 == 47 {
		goto n
	}
	h = K
o:
	L = s + 1
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	if N != 0 {
		H = N
		K = h
		s = L
		goto m
	}
	if h == 0 {
		goto b
	}
	if h-l0 == -1 {
		goto b
	}
	ap = *I(p.Add(a, base.MemoryEA(m, 0, 9720784, 4)))
	aq = Fn9391(m, l0, ap)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
p:
	aO = Fn9417(m, 10)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	m.G0 = c + 576
	return
j:
	g = D
	goto k
a:
	return
b:
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 1))) = b(t)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = t
	*J(p.Add(a, v(u(c))+36)) = 2199023256064
	O = 18399584
	*I(p.Add(a, v(u(c))+32)) = O
	*I(p.Add(a, v(u(c))+28)) = O
	*I(p.Add(a, v(u(c))+24)) = t
	*J(p.Add(a, v(u(c))+44)) = 0
	as = *I(p.Add(a, base.MemoryEA(m, 0, 18401536, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = as
	P = Fn52349(m, c+24)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto c
	}
	au = 0
	Q = *I(p.Add(a, k[39]))
	if P == au {
		goto q
	}
	if am != 0 {
		goto r
	}
	R = 11143716
s:
	l = P
t:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if av == 0 {
		goto d
	}
	w = R
u:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if S == 0 {
		goto v
	}
	T = *I(p.Add(a, u(l)))
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	if aw != 0 {
		e = T
		goto w
	}
	ax = 0
	U = *I(p.Add(a, base.MemoryEA(m, 0, 18401552, 4)))
	if U == ax {
		goto x
	}
	e = U
w:
	n = c + 64
	d = 0
y:
	x = n + d
	if e+510-e == d {
		goto z
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+d)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(V)
	if V != 0 {
		d = d + 1
		goto y
	}
A:
	if d == 0 {
		Z = n
		goto B
	}
	W = n + d
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(W+-1)), 0, 1))))
	if X == 0 {
		goto e
	}
	if X == 47 {
		goto e
	}
	az = 47
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(az)
	Y = W + 1
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))) = b(aA)
	Z = Y
B:
	o = Z
C:
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 1))))
	if aB != 126 {
		f = o
		goto D
	}
	aC = 46
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(aC)
	f = o + 1
D:
	aD = *I(p.Add(a, base.MemoryEA(m, 0, 18401552, 4)))
	if aD != e {
		goto E
	}
	aE = Fn9478(m, f)
	a = m.M
	aF = 32
	*B(p.Add(a, base.MemoryEA(m, v(u(f+aE+-1)), 0, 1))) = b(aF)
F:
	aJ = Fn9391(m, c+64, Q)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto c
	}
x:
	w = w + 4
	goto u
n:
	h = s
	goto o
f:
	goto p
c:
	aN = i(m.ExcTag)
	aQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if ai == 0 {
		goto G
	}
	C = ai
H:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	Fn9058(m, C)
	a = m.M
	if aj != 0 {
		C = aj
		goto H
	}
G:
	{
		m.ExcTag = u(aN)
		m.ExcVals[0] = v(aQ)
		m.ExcPending = 1
	}
	goto a
d:
	ag = *I(p.Add(a, v(u(c))+24))
	if ag == 0 {
		goto f
	}
	A = ag
I:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	Fn9058(m, A)
	a = m.M
	if ah != 0 {
		A = ah
		goto I
	}
	goto f
q:
	aL = Fn9391(m, 63328, Q)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto c
	}
	goto d
r:
	R = 11143724
	goto s
v:
	l = l + 4
	goto t
z:
	ay = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n+d)), 0, 1))) = b(ay)
	goto A
e:
	o = x
	goto C
E:
	aa = 0
	*I(p.Add(a, v(u(c))+8)) = aa
	*I(p.Add(a, v(u(c))+4)) = 1555618
	*I(p.Add(a, u(c))) = S
	aG = m.G0
	y = aG - 16
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4))) = c
	if l0 == aa {
		af = f
		goto g
	}
	aH = *I(p.Add(a, v(u(y))+12))
	q = f
	r = l0
	z = aH
h:
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(ab)
	if ab == 0 {
		goto J
	}
	ac = 1
	q = q + ac
	r = r + ac
	goto h
g:
	aI = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))) = b(aI)
	goto F
i:
	af = q
	goto g
J:
	ad = z + 4
	*I(p.Add(a, v(u(y))+12)) = ad
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if ae != 0 {
		r = ae
		z = ad
		goto h
	}
	goto i
	goto i
}
func Fn52920(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, G, b, H, j, J, k, l, K, L, n, N, O, P, Q, o i
	var R, q, r, s, S, T, t, V, W, e, X, Y, Z, aa, h, w i
	var ab, x, f, ac, y, ad, ae, z, af, ag, ah, ai, aj, A, ak, C i
	var E, al, am, F, an, ao, c i
	_ = Z
	g = 0
	G = m.G0
	b = G - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = l3
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = l2
	*I(p.Add(a, v(u(b))+16)) = l4
	if base.F64_le(l2, d(0)) != 0 {
		c = g
		goto b
	}
	if base.F64_gt(l2, d(100)) != 0 {
		c = g
		goto b
	}
	if l4 != 0 {
		c = g
		goto b
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 49, 1))))
	if J&32 == 0 {
		goto d
	}
	k = *I(p.Add(a, v(u(l0))+8))
	if k == 0 {
		goto e
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 44, 4)))
	if l != 0 {
		n = l
		goto f
	}
e:
	K = m.G1
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K+384)), 0, 4)))
	n = L
f:
	N = *I(p.Add(a, v(u(j))+20))
	*I(p.Add(a, u(b))) = N
	Fn52877(m, n, 2, 1814, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = 155
b:
	m.G0 = b + 32
	return c
d:
	P = *I(p.Add(a, v(u(l0))+4))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 444, 4)))
	o = Fn52908(m, l0, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if o != 0 {
		c = o
		goto b
	}
	q = 0
	if l5 == q {
		h = q
		goto c
	}
	r = *I(p.Add(a, v(u(l0))+8))
	if r == 0 {
		goto g
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 44, 4)))
	if s != 0 {
		t = s
		goto h
	}
g:
	S = m.G1
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S+384)), 0, 4)))
	t = T
h:
	Fn52817(m, l0, t)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, v(u(l0))+504))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 12, 4)))
	Fn58913(m, e, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 220, 4)))
	if Y < 1 {
		h = e
		goto c
	}
	Z = Fn58901(m, e)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	h = e
c:
	w = Fn58187(m, 1, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+12)) = w
	x = 208
	if w == 0 {
		c = x
		goto b
	}
	f = Fn52921(m, 0, b+12, b+20, b+24, b+16)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if f != 0 {
		goto i
	}
	y = *I(p.Add(a, v(u(b))+12))
	ad = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18426144), 4))), base.Ui32(y)))
	if u(ad) < u(y) {
		goto j
	}
	c = 128
	goto b
a:
	return 0
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = f
	z = *I(p.Add(a, v(u(l0))+504))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 100, 4)))
	ah = Fn58286(m, f, h, ag, z)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		c = x
		goto b
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	A = Fn58221(m, f+16, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if A != 10 {
		goto k
	}
	c = 0
	goto b
j:
	Fn58989(m, 165435, 340653, 306)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	C = *I(p.Add(a, v(u(l0))+8))
	if C == 0 {
		goto l
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 44, 4)))
	if E != 0 {
		F = E
		goto m
	}
l:
	al = m.G1
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al+384)), 0, 4)))
	F = am
m:
	an = Fn52799(m, A, 0, F)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	c = an
	goto b
}
func Fn54203(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var J, b, K, q, L, N, r, O, P, Q, s, R, T, h, U, t i
	var w, c, V, x, k, d, y, W, X, z, Y, Z, l, aa, ab, ac i
	var A, ad, ae, af, ag, B, g, ah, C, D, ai, aj, E, ak, e, al i
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, f, az, aA i
	var aB, aC, aD, aE, aF, aG, aH, n, aI, o, aJ, aK, F, aL, G, H i
	var aM, aN j
	_, _ = ah, aA
	J = m.G0
	b = J - 16
	m.G0 = b
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 36, 4)))
	r = m.T0[N].(func(*base.Module, i) i)(m, q)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P+-148)), 0, 4)))
	s = r + Q
	R = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 112, 4)))
	h = m.T0[T].(func(*base.Module, i) i)(m, s)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if t == w {
		goto e
	}
	c = t
f:
	V = 0
	x = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	d = k + 32
	if k != 0 {
		goto g
	}
	y = V
h:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 32, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W+-48)), 0, 4)))
	z = y + X
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 20, 4)))
	l = m.T0[Z].(func(*base.Module, i) i)(m, z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if ac < 0 {
		goto i
	}
	A = l
j:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 112, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 32, 4)))
	af = m.T0[ae].(func(*base.Module, i, i, i) i)(m, x, A, l2)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto k
	}
	B = c + 4
	g = *I(p.Add(a, v(u(h))+4))
	ah = base.B2i32(c == g)
	if c == g {
		goto l
	}
	C = B
m:
	if c == g {
		goto n
	}
	D = B
o:
	if D != w {
		c = C
		goto f
	}
e:
	n = -1
b:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 64, 4)))
	aK = *I(p.Add(a, v(u(o))+48))
	if aK&32768 != 0 {
		goto p
	}
	F = -72
q:
	aL = *I(p.Add(a, v(u(o))+52))
	G = 24
	H = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(aJ+F+i(u(aL)>>10)&1023*G+l1*G+H)), 0, 4))) = n
	m.G0 = b + H
	return
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = -1
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 276, 4)))
	E = m.T0[aj].(func(*base.Module, i) i)(m, d)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	e = Fn11138(m, b, 124234)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 40, 4)))
	ao = m.T0[an].(func(*base.Module, i, i) i)(m, E, e)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto r
	}
	at = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < at {
		goto s
	}
	au = *I(p.Add(a, u(e)))
	Fn9058(m, au)
	a = m.M
s:
	if ao == 0 {
		n = -1
		goto b
	}
	av = *I(p.Add(a, u(d)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 276, 4)))
	ax = m.T0[aw].(func(*base.Module, i) i)(m, d)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto d
	}
	f = Fn11138(m, b, 124234)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto d
	}
	aA = Fn46405(m, ax, f, b+12)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto t
	}
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < aF {
		goto u
	}
	aG = *I(p.Add(a, u(f)))
	Fn9058(m, aG)
	a = m.M
u:
	aH = *I(p.Add(a, v(u(b))+12))
	n = aH
	goto b
a:
	return
g:
	y = d
	goto h
i:
	A = ab
	goto j
l:
	C = c
	goto m
n:
	D = g
	goto o
r:
	aq = i(m.ExcTag)
	aM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ar = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < ar {
		goto v
	}
	as = *I(p.Add(a, u(e)))
	Fn9058(m, as)
	a = m.M
v:
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(aM)
		m.ExcPending = 1
	}
	goto a
c:
	goto a
t:
	aC = i(m.ExcTag)
	aN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < aD {
		goto w
	}
	aE = *I(p.Add(a, u(f)))
	Fn9058(m, aE)
	a = m.M
w:
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(aN)
		m.ExcPending = 1
	}
	goto a
d:
	goto a
p:
	F = -48
	goto q
}
func Fn54459(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, T, c, s, t, W, X, w, Y, x, y, Z, aa, ab, q, g i
	var z, A, ac, ad, ae, C, D, af, ag, ah, E, ai, aj, ak, n, al i
	var F, G, K, am, an, ao, ap, aq, ar, as, r, k, L, N, at, au i
	var av, O, P, aw, ax, ay, Q, az, aA, aB, o, aC, R, aD, S, aE i
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN i
	var l, d, aO, aP, aQ, aR, aS, e, aT, aU, aV, aW, aX, aY j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = W, Z, ac, af, at, aw, aJ, aM, aO, aP, aQ, aR, aS, aT, aU, aV
	_, _ = aW, aX
	f = 0
	T = m.G0
	c = T - 1136
	m.G0 = c
	s = c + 8
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = f
	t = c + 20
	*I(p.Add(a, u(s))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 540, 4))) = f
	*J(p.Add(a, v(u(c))+532)) = l
	*I(p.Add(a, v(u(c))+4)) = t
	W = 12
	X = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4)))))
	w = 1
	Y = X + w
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4))), u(Y))
	x = c + 552
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c+560)), 0, 4))) = f
	y = c + 564
	*I(p.Add(a, u(x))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 544, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1084, 4))) = f
	*J(p.Add(a, v(u(c))+1076)) = l
	*I(p.Add(a, v(u(c))+548)) = y
	Z = 556
	aa = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4)))))
	ab = aa + w
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4))), u(ab))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1092, 4))) = f
	*B(p.Add(a, v(u(c))+1090)) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1104, 4))) = f
f:
	q = 1
	g = 0
	d = 0
	*J(p.Add(a, v(u(c))+544)) = d
	z = c + 552
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1120, 8))) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1128, 1))) = b(q)
	*I(p.Add(a, v(u(c))+1084)) = g
	*J(p.Add(a, v(u(c))+1076)) = d
	A = c + 564
	*I(p.Add(a, v(u(c))+548)) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(c+560)), 0, 4))) = g
	*I(p.Add(a, u(z))) = A
	ac = 556
	ad = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4)))))
	ae = ad + q
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4))), u(ae))
	*J(p.Add(a, u(c))) = d
	C = c + 8
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = d
	*I(p.Add(a, v(u(c))+540)) = g
	*J(p.Add(a, v(u(c))+532)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = g
	D = c + 20
	*I(p.Add(a, v(u(c))+4)) = D
	*I(p.Add(a, u(C))) = D
	af = 12
	ag = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4)))))
	ah = ag + q
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4))), u(ah))
	*J(p.Add(a, v(u(c))+1104)) = 12231
	*J(p.Add(a, v(u(c))+1096)) = d
	*H(p.Add(a, v(u(c))+1088)) = h(g)
	*B(p.Add(a, v(u(c))+1090)) = b(g)
	*I(p.Add(a, v(u(c))+1112)) = c
	Fn57559(m, c)
	a = m.M
	E = *I(p.Add(a, v(u(c))+1100))
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(E<<2+l1)), 14862256, 1))))
	if ai != 1 {
		goto g
	}
	*I(p.Add(a, v(u(c))+1100)) = l1
g:
	if l1 != 2 {
		goto d
	}
	if E != 2 {
		goto d
	}
	aj = i(*B(p.Add(a, v(u(c))+1090)))
	if aj != 1 {
		goto h
	}
	ak = *I(p.Add(a, v(u(c))+1092))
	n = ak<<6&8128 + 18416584
	al = *I(p.Add(a, base.MemoryEA(m, 18416520, 8200, 4)))
	switch al + -1 {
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
	aO = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, n, i(0), 8))), base.Ui64(j(1))))
b:
	F = 0
	*I(p.Add(a, v(u(c))+1092)) = F
	*B(p.Add(a, v(u(c))+1090)) = b(F)
h:
	*I(p.Add(a, v(u(c))+1100)) = 2
d:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	K = G + 74
	am = *I(p.Add(a, u(l0)))
	Fn54444(m, K, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *I(p.Add(a, u(l0)))
	Fn54444(m, G+84, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = Fn53324(m, K, 1, c)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn57561(m, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if aq == 0 {
		goto f
	}
m:
	r = 1
	k = 0
	e = 0
	*J(p.Add(a, v(u(c))+544)) = e
	L = c + 552
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = e
	*J(p.Add(a, v(u(c))+1120)) = e
	*B(p.Add(a, v(u(c))+1128)) = b(r)
	*I(p.Add(a, v(u(c))+1084)) = k
	*J(p.Add(a, v(u(c))+1076)) = e
	N = c + 564
	*I(p.Add(a, v(u(c))+548)) = N
	*I(p.Add(a, base.MemoryEA(m, v(u(c+560)), 0, 4))) = k
	*I(p.Add(a, u(L))) = N
	at = 556
	au = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4)))))
	av = au + r
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4))), u(av))
	*J(p.Add(a, u(c))) = e
	O = c + 8
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = e
	*I(p.Add(a, v(u(c))+540)) = k
	*J(p.Add(a, v(u(c))+532)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = k
	P = c + 20
	*I(p.Add(a, v(u(c))+4)) = P
	*I(p.Add(a, u(O))) = P
	aw = 12
	ax = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4)))))
	ay = ax + r
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4))), u(ay))
	*J(p.Add(a, v(u(c))+1104)) = 12231
	*J(p.Add(a, v(u(c))+1096)) = e
	*H(p.Add(a, v(u(c))+1088)) = h(k)
	*B(p.Add(a, v(u(c))+1090)) = b(k)
	*I(p.Add(a, v(u(c))+1112)) = c
	Fn57559(m, c)
	a = m.M
	Q = *I(p.Add(a, v(u(c))+1100))
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q<<2+l1)), 14862256, 1))))
	if az != 1 {
		goto n
	}
	*I(p.Add(a, v(u(c))+1100)) = l1
n:
	if l1 != 2 {
		goto e
	}
	if Q != 2 {
		goto e
	}
	aA = i(*B(p.Add(a, v(u(c))+1090)))
	if aA != 1 {
		goto o
	}
	aB = *I(p.Add(a, v(u(c))+1092))
	o = aB<<6&8128 + 18416584
	aC = *I(p.Add(a, base.MemoryEA(m, 18416520, 8200, 4)))
	switch aC + -1 {
	case 0, 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	default:
	}
	aT = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, o, i(0), 8))), base.Ui64(j(1))))
c:
	R = 0
	*I(p.Add(a, v(u(c))+1092)) = R
	*B(p.Add(a, v(u(c))+1090)) = b(R)
o:
	*I(p.Add(a, v(u(c))+1100)) = 2
e:
	aD = *I(p.Add(a, v(u(l0))+184))
	S = aD + 84
	aE = *I(p.Add(a, u(l0)))
	Fn54444(m, S, aE)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = Fn53328(m, S, 1, c)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn57561(m, c)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aG == 0 {
		goto m
	}
	aJ = Fn53157(m, c)
	a = m.M
	aK = m.ExcPending
	if aK == 0 {
		m.G0 = c + 1136
		return
	}
a:
	aL = i(m.ExcTag)
	aY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aM = Fn53157(m, c)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto t
	}
	{
		m.ExcTag = u(aL)
		m.ExcVals[0] = v(aY)
		m.ExcPending = 1
	}
t:
	return
l:
	aS = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, n, i(0), 8))), base.Ui64(j(1))))
	goto b
k:
	aR = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, n, i(0), 8))), base.Ui64(j(1))))
	goto b
j:
	aQ = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, n, i(0), 8))), base.Ui64(j(1))))
	goto b
i:
	aP = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, n, i(0), 8))), base.Ui64(j(1))))
	goto b
s:
	aX = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, o, i(0), 8))), base.Ui64(j(1))))
	goto c
r:
	aW = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, o, i(0), 8))), base.Ui64(j(1))))
	goto c
q:
	aV = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, o, i(0), 8))), base.Ui64(j(1))))
	goto c
p:
	aU = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, o, i(0), 8))), base.Ui64(j(1))))
	goto c
}
func Fn54790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var G, b, H, g, K, h, L, N, O, e, P, Q, R, S, T, f i
	var l, n, o, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag i
	var ah, ai, aj i
	var c, q, r, s, t, w, x, y, d, z, A, B, C, D, E, F j
	var ak, al, am, an, ao j
	_ = ag
	G = m.G0
	b = G - 688
	m.G0 = b
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 16, 4)))
	if H == 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if g == 0 {
		goto c
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 76, 4)))
	e = K
d:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	Fn57823(m, e, 295598, P, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	c = *J(p.Add(a, u(l4)))
	q = 56
	r = 65280
	s = 40
	t = 16711680
	w = 24
	x = 4278190080
	y = 8
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 664, 8))) = c<<(uint(q)%64) | c&r<<(uint(s)%64) | (c&t<<(uint(w)%64) | c&x<<(uint(y)%64)) | (j(v(c)>>(uint(y)%64))&x | j(v(c)>>(uint(w)%64))&t | (j(v(c)>>(uint(s)%64))&r | j(v(c)>>(uint(q)%64))))
	Fn57826(m, e, 457116, b+664)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	d = *J(p.Add(a, v(u(l4))+8))
	z = 56
	A = 65280
	B = 40
	C = 16711680
	D = 24
	E = 4278190080
	F = 8
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 672, 8))) = d<<(uint(z)%64) | d&A<<(uint(B)%64) | (d&C<<(uint(D)%64) | d&E<<(uint(F)%64)) | (j(v(d)>>(uint(F)%64))&E | j(v(d)>>(uint(D)%64))&C | (j(v(d)>>(uint(B)%64))&A | j(v(d)>>(uint(z)%64))))
	Fn57826(m, e, 457177, b+672)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	ak = *J(p.Add(a, v(u(l4))+8))
	al = *J(p.Add(a, u(l4)))
	if v(ak) < v(al) {
		goto e
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 20, 4)))
	l = 24
	n = 65280
	o = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 684, 4))) = f<<(uint(l)%32) | f&n<<(uint(o)%32) | (i(u(f)>>(uint(o)%32))&n | i(u(f)>>(uint(l)%32)))
	Fn57825(m, e, 72611, b+684)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *I(p.Add(a, v(u(l4))+16))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 24, 4)))
	Fn57822(m, e, 62712, V, W, 5, 1024)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *I(p.Add(a, u(l1)))
	if Y != 0 {
		goto f
	}
	Z = Fn54700(m, l2, e, 1025494)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = Z
f:
	am = Fn7923(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *I(p.Add(a, u(l1)))
	ad = Fn54701(m, l0, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	an = Fn7923(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = 0
	ao = *J(p.Add(a, base.MemoryEA(m, 0, 18408152, 8)))
	*J(p.Add(a, k[40])) = an - am + ao
	ah = *I(p.Add(a, base.MemoryEA(m, 0, 18408160, 4)))
	*I(p.Add(a, k[41])) = ah + 1
	m.G0 = b + 688
	return ad
e:
	Fn58989(m, 457061, 505868, 4037)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn58989(m, 205204, 505868, 4016)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	h = Fn57816(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn54699(m, l2, b, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn57829(m, h, 1, 404484, b)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		e = h
		goto d
	}
a:
	return 0
}
func Fn54841(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, b, s, t, e, w, c, x, y, l, z, A, C, D, E, F i
	var G, H, J, K, L, N, O, P, Q, R, S, T, V, W, X, f i
	var Y, d, Z, aa, n, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al i
	var am, an, ao, g, ap, h, aq, ar, o, as, at, au, av, aw, ax, ay i
	var az, aA, aB, aC, aD, q i
	var aE, aF, aG, aH, aI j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = x, A, D, H, K, O, R, Z, ac, ae, ai, ak, an, aq, at, av
	_, _, _ = ay, aA, aC
	r = m.G0
	b = r - 160
	m.G0 = b
	s = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if s != 1 {
		goto e
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))))
	if t&255 == 0 {
		goto f
	}
e:
	e = Fn52838(m, b+8, 3, 12265)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 11150376
	c = e + 4
	x = Fn9639(m, c, 1497492, 14)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	z = Fn9478(m, l)
	a = m.M
	A = Fn9639(m, c, l, z)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	D = Fn9639(m, c, 1516042, 10)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = *I(p.Add(a, v(u(l1))+16))
	G = *I(p.Add(a, k[42]))
	H = Fn8119(m, c, i(u(F)>>(uint(20-G)%32)))
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	K = Fn9639(m, c, 1377881, 54)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	R = Fn59015(m, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *I(p.Add(a, v(u(l1))+56))
	V = *I(p.Add(a, v(u(l1))+8))
	aF = j(*U(p.Add(a, v(u(l1))+16)))
	aG = j(*U(p.Add(a, k[42])))
	W = Fn57612(m, T, V, 0, aF<<(uint(aG)%64), 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto g
	}
	f = Fn52838(m, b+8, 3, 12266)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 11150376
	d = f + 4
	Z = Fn9639(m, d, 1497699, 6)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	n = *I(p.Add(a, v(u(l1))+56))
	ab = Fn9478(m, n)
	a = m.M
	ac = Fn9639(m, d, n, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	ae = Fn9639(m, d, 1511109, 14)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	ag = *I(p.Add(a, v(u(l1))+16))
	ah = *I(p.Add(a, k[42]))
	ai = Fn8119(m, d, i(u(ag)>>(uint(20-ah)%32)))
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	ak = Fn9639(m, d, 1369866, 4)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	aC = Fn59015(m, f)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	q = 10
h:
	m.G0 = b + 160
	return q
f:
	Fn58989(m, 24450, 516667, 383)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	N = i(m.ExcTag)
	aE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	O = Fn59015(m, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(aE)
		m.ExcPending = 1
	}
	goto a
g:
	g = Fn52838(m, b+8, 1, 12267)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 11150416
	h = g + 4
	aq = Fn9639(m, h, 1496652, 32)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto d
	}
	o = *I(p.Add(a, v(u(l1))+56))
	as = Fn9478(m, o)
	a = m.M
	at = Fn9639(m, h, o, as)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto d
	}
	av = Fn9639(m, h, 440277, 29)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto d
	}
	aA = Fn59015(m, g)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	q = 11
	goto h
c:
	am = i(m.ExcTag)
	aH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	an = Fn59015(m, f)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	{
		m.ExcTag = u(am)
		m.ExcVals[0] = v(aH)
		m.ExcPending = 1
	}
	goto a
d:
	ax = i(m.ExcTag)
	aI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ay = Fn59015(m, g)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	{
		m.ExcTag = u(ax)
		m.ExcVals[0] = v(aI)
		m.ExcPending = 1
	}
	goto a
}
func Fn55294(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var T, c, U, x, f, V, W, y, X, Y, z, k, l, Z, n, A i
	var aa, C, ab, ac, ad, D, ae, af, ag, E, o, ah, e, q, ai, d i
	var aj, r, ak, F, s, t, G, K, L, N, O, P, al, Q, am, an i
	var R, ao, ap, w, aq, ar, as, at, au, S, g i
	var av j
	_ = ae
	T = m.G0
	c = T - 16
	m.G0 = c
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 28, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 100, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 32, 4)))
	y = W & 64
	if y == 0 {
		goto d
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 46, 1))))
	if X&192 == 0 {
		goto d
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 356, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 60, 4)))
	if z != 10 {
		g = z
		goto b
	}
d:
	k = 10
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 2))))
	if l == 0 {
		g = k
		goto b
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	n = Z + 4
	A = l
h:
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if aa == 1 {
		goto i
	}
	C = A + -1
	if C == 0 {
		g = k
		goto b
	}
	n = n + 20
	A = C
	goto h
c:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 16
	return g
i:
	if y != 0 {
		goto j
	}
	Fn58989(m, 1470953, 509275, 1678)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto k
	}
	goto c
j:
	ad = *I(p.Add(a, v(u(x))+48))
	D = i(u(ad)>>1) & 15
	if D != 0 {
		goto l
	}
	av = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = av
m:
	e = 0
	q = l
n:
	if u(q&65535) <= u(e) {
		g = k
		goto b
	}
	ai = *I(p.Add(a, v(u(l1))+8))
	d = ai + e*20
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))))
	if aj != 1 {
		S = q
		goto e
	}
	if l3 != 0 {
		goto o
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if 19 < u(r) {
		goto p
	}
	Fn58989(m, 909247, 509275, 1640)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto c
k:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	return 0
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = i(512) << (uint(D) % 32) & 130048
	ae = 0
	af = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	ag = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	E = (af | ag<<16) & 131071
	if E != 0 {
		goto q
	}
	o = 147456
r:
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 2))) = h(o)
	ah = i(u(o) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 6, 1))) = b(ah)
	goto m
q:
	o = E | 131072
	goto r
e:
	e = e + 1
	q = S
	goto n
s:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = as
	at = 0
	*B(p.Add(a, v(u(d))+4)) = b(at)
	*I(p.Add(a, u(d))) = w
	au = i(*H(p.Add(a, v(u(l1))+2)))
	S = au
	goto e
a:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if w != 0 {
		goto s
	}
	Fn58989(m, 207158, 509275, 1658)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto c
o:
	R = 0
	ao = Fn56658(m, R, f, l3, l2, c, e, c+12, R, l4, 1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	w = ao
	goto g
p:
	F = *I(p.Add(a, u(d)))
	s = F + r + -20
	t = 11179840
	G = 20
t:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if K != L {
		goto u
	}
	N = 1
	O = G + -1
	if O != 0 {
		s = s + N
		t = t + N
		G = O
		goto t
	}
	P = 0
v:
	if P != 0 {
		goto w
	}
	Fn58989(m, 1451271, 509275, 1643)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto c
w:
	Q = 0
	am = Fn56659(m, Q, f, c+12, Q, F, c, r, l4)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	w = am
	goto g
u:
	P = K - L
	goto v
}
func Fn56085(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, am, F, e, an, h, ao, f, G, j, H, k, l, J, n, o i
	var K, q, L, r, N, O, P, Q, R, ap, aq, S, s, t, T, w i
	var V, x, W, X, y, Y, ar, z, as, at, au, Z, av, A, aw, aa i
	var ab, ax, ay, az, aA, aB, aC, ac, C, ad, aD, aE, d, aF, aG, aH i
	var aI, aJ, ae, aK, aL, aM, aN, aO, aP, af, aQ, aR, D, aS, ag, aT i
	var aU, aV, ah, aW, aX, ai, aj, ak, aY, g, al, aZ, a0, a1, c, a2 i
	E = 0
	am = m.G0
	F = 16
	e = am - F
	m.G0 = e
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 564, 4)))
	h = an + 132
	ao = m.G0
	f = ao - F
	G = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	if u(j) <= u(G) {
		R = E
		goto e
	}
	H = 0
	k = G
	l = -1
h:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if J == 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = J
	n = 0
	o = f + 8
j:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if K == 0 {
		goto k
	}
	q = 0
	L = l - n
l:
	r = 1
	N = L + r
	if i(u(K)>>(uint(q)%32))&r == 0 {
		q = q + r
		L = N
		goto l
	}
	y = N
f:
	if y != -1 {
		goto m
	}
	Y = 0
	if l2 != 2 {
		c = Y
		goto c
	}
	ar = i(*B(p.Add(a, v(u(l0))+548)))
	if ar&1 == 0 {
		c = Y
		goto c
	}
m:
	z = *I(p.Add(a, v(u(l0))+504))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if as != 0 {
		goto n
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4)))
	Fn52819(m, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	Z = 0
	*B(p.Add(a, v(u(l0))+548)) = b(Z)
	av = *I(p.Add(a, v(u(l0))+504))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 12, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 280, 4)))
	aa = aw + -1
	*I(p.Add(a, v(u(A))+280)) = aa
	if aa != 0 {
		c = Z
		goto c
	}
	ab = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 284, 4))) = ab
	c = ab
c:
	m.G0 = e + 16
	return c
o:
	Fn58989(m, 1083028, 504723, 4081)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	y = -1
	goto f
e:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	aq = *I(p.Add(a, v(u(h))+8))
	S = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = ap & (aq ^ S)
	s = E
	t = R + S
p:
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+12+s)), 0, 1))))
	if T == 0 {
		goto q
	}
	w = 0
	V = t
r:
	x = 1
	W = V + x
	if i(u(T)>>(uint(w)%32))&x == 0 {
		w = w + x
		V = W
		goto r
	}
	y = W
	goto f
s:
	R = P << 5
	goto e
i:
	P = H + 1
	Q = k + 4
	if u(Q) < u(j) {
		H = P
		k = Q
		l = l + 32
		goto h
	}
	goto s
k:
	O = n + -8
	if O != -32 {
		n = O
		o = o + 1
		goto j
	}
	goto g
q:
	X = s + 1
	if X != 4 {
		s = X
		t = t + 8
		goto p
	}
	goto g
n:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 688, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 32, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	*I(p.Add(a, v(u(z))+4)) = az
	aA = Fn53020(m, l0, l1, l2)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	aC = *I(p.Add(a, v(u(l0))+572))
	if aC == 0 {
		goto t
	}
	ac = 0
	C = ac
	ad = ac
u:
	aD = *I(p.Add(a, v(u(l0))+688))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 32, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(aE+C)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 324, 4)))
	switch aF + -1 {
	case 0:
		goto v
	case 1:
		goto w
	default:
	}
a:
	ak = ad + 1
	aY = *I(p.Add(a, v(u(l0))+572))
	if u(ak) < u(aY) {
		C = C + 4
		ad = ak
		goto u
	}
t:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 704, 4)))
	al = *I(p.Add(a, v(u(l0))+700))
	aZ = *I(p.Add(a, v(u(l0))+504))
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aZ)), 16, 1))))
	if a0&1 == 0 {
		goto x
	}
	if g == 0 {
		goto d
	}
	base.MemoryFill(m, al, i(255), g)
d:
	a1 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 732, 1))) = b(a1)
	c = aA
	goto c
b:
	return 0
w:
	aR = *I(p.Add(a, v(u(l0))+504))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 12, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 448, 4)))
	if aS == 0 {
		goto a
	}
	if l2 == 2 {
		ah = D
		goto y
	}
	ag = *I(p.Add(a, v(u(D))+264))
	if ag == 0 {
		goto a
	}
	aT = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ag, i(6288), 4)))))
	if aT == 0 {
		goto a
	}
	aU = *I(p.Add(a, v(u(l0))+504))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 12, 4)))
	ah = aV
y:
	Fn58471(m, d, ah)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	aX = *I(p.Add(a, v(u(l0))+504))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 12, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 448, 4)))
	if aj == 0 {
		goto o
	}
	*I(p.Add(a, v(u(ai))+448)) = aj + -1
	goto a
v:
	aG = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if aG != 0 {
		goto a
	}
	if l2 != 0 {
		goto a
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 4, 4)))
	if aI != 49 {
		goto a
	}
	aJ = *I(p.Add(a, v(u(l0))+504))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 12, 4)))
	aK = i(*B(p.Add(a, v(u(d))+49)))
	if aK&32 == 0 {
		goto z
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 264, 4)))
	aM = *I(p.Add(a, v(u(d))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = aM
	Fn52877(m, aL, 2, 1814, e)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	c = 155
	goto c
z:
	Fn58466(m, d, ae)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	aP = *I(p.Add(a, v(u(l0))+504))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 12, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 448, 4)))
	*I(p.Add(a, v(u(af))+448)) = aQ + 1
	goto a
x:
	if g == 0 {
		goto d
	}
	base.MemoryFill(m, al, i(0), g)
	goto d
}
func Fn56887(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var W, b, x, f, X, y, z, A, Y, Z, C, n, aa, ab, ac, ad i
	var D, E, c, F, ae, af, ag, ah, ai, aj, ak, al, am, g, G, an i
	var q, k, ao, ap, aq, ar, as, r, e, at i
	var s, t, K, l, d, L, o, N, O, P, Q, R, S, T, w, au j
	var U, V j
	W = m.G0
	b = W - 48
	m.G0 = b
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if x&256 == 0 {
		goto h
	}
	f = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 22, 2))) = h(f)
	if x&240 != 32 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = l0 + 56
	X = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = i(u(X) >> 3)
	y = 0
	z = Fn56943(m, b+24, y)
	a = m.M
	A = *I(p.Add(a, v(u(l0))+48))
	if A&8192 == y {
		goto j
	}
	Y = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	n = Y + 98392
e:
	s = *J(p.Add(a, v(u(l0))+20))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	Fn52871(m, b+24, aa+16, b+47)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	t = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
	K = 0
	l = 4294967295
	d = 32
	L = j(v(s) >> (uint(d) % 64))
	o = s&l*1048577 + L ^ 1653893711
	N = j(v(o) >> (uint(d) % 64))
	O = j(v(t) >> (uint(d) % 64))
	P = o & l
	Q = t & l
	R = P * Q
	S = j(v(R)>>(uint(d)%64)) + P*O
	T = S&l + N*Q
	*J(p.Add(a, v(u(b))+8)) = K*t + K*o + N*O + j(v(S)>>(uint(d)%64)) + j(v(T)>>(uint(d)%64))
	*J(p.Add(a, u(b))) = T<<(uint(d)%64) | R&l
	ac = *I(p.Add(a, u(n)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 40, 4)))
	w = *J(p.Add(a, v(u(b))+24))
	au = *J(p.Add(a, v(u(b))+8))
	U = o - w*au
	if v(U) < v(w) {
		goto k
	}
	V = w
l:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(ad+base.I32_wrap_i64(U-V)<<2)), 0, 4)))
	if D == 0 {
		g = 0
		goto d
	}
	E = z & 65535
	c = D
m:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	if ae != base.I32_wrap_i64(s) {
		goto b
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if af != base.I32_wrap_i64(L) {
		goto b
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if u(ag) <= u(E) {
		goto b
	}
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(u(E)>>3))), 56, 1))))
	if i(1)<<(uint(z&7)%32)&ah == 0 {
		goto b
	}
	if c == l0 {
		g = c
		goto d
	}
	ai = Fn56941(m, l0, c, b+22)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	al = m.T0[ak].(func(*base.Module, i, i) i)(m, l1, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		g = c
		goto d
	}
b:
	if F != 0 {
		c = F
		goto m
	}
	g = 0
d:
	if g == l0 {
		goto n
	}
	G = g
o:
	e = G
c:
	m.G0 = b + 48
	return e
h:
	Fn58989(m, 1468530, 508227, 188)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	an = *I(p.Add(a, v(u(l0))+20))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 344, 4)))
	if q == 0 {
		e = f
		goto c
	}
	if q == l0 {
		e = f
		goto c
	}
	k = q
p:
	ao = Fn56941(m, l0, k, b+22)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto f
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	ar = m.T0[aq].(func(*base.Module, i, i) i)(m, l1, k)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto f
	}
	e = k
	goto c
j:
	Z = 0
	C = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	if A&16384 != Z {
		n = C + 98408
		goto e
	}
	n = C + 98376
	goto e
a:
	return 0
k:
	V = 0
	goto l
n:
	G = 0
	goto o
g:
	e = f
	goto c
f:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 4)))
	if r == 0 {
		e = f
		goto c
	}
	if r != l0 {
		k = r
		goto p
	}
	goto g
	goto g
}
func Fn57197(m *base.Module) {
	a := m.M
	var e, V, c, r, s, W, X, t, Y, w, x, Z, aa, ab, k, f i
	var y, z, ac, ad, ae, A, C, af, ag, ah, D, ai, E, l, aj, ak i
	var al, F, G, K, L, am, an, N, O, P, n, ao, ap, Q, o, q i
	var aq, R, ar, S, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var g, d, T, aD, aE j
	_, _, _, _, _, _, _ = W, Z, ac, af, az, aB, aD
	e = 0
	g = 0
	V = m.G0
	c = V - 1136
	m.G0 = c
	r = c + 8
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = e
	s = c + 20
	*I(p.Add(a, u(r))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 540, 4))) = e
	*J(p.Add(a, v(u(c))+532)) = g
	*I(p.Add(a, v(u(c))+4)) = s
	W = 12
	X = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4)))))
	t = 1
	Y = X + t
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4))), u(Y))
	w = c + 552
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c+560)), 0, 4))) = e
	x = c + 564
	*I(p.Add(a, u(w))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 544, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1084, 4))) = e
	*J(p.Add(a, v(u(c))+1076)) = g
	*I(p.Add(a, v(u(c))+548)) = x
	Z = 556
	aa = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4)))))
	ab = aa + t
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4))), u(ab))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1092, 4))) = e
	*B(p.Add(a, v(u(c))+1090)) = b(e)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1104, 4))) = e
	k = 1
	f = 0
	d = 0
	*J(p.Add(a, v(u(c))+544)) = d
	y = c + 552
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1120, 8))) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1128, 1))) = b(k)
	*I(p.Add(a, v(u(c))+1084)) = f
	*J(p.Add(a, v(u(c))+1076)) = d
	z = c + 564
	*I(p.Add(a, v(u(c))+548)) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(c+560)), 0, 4))) = f
	*I(p.Add(a, u(y))) = z
	ac = 556
	ad = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4)))))
	ae = ad + k
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4))), u(ae))
	*J(p.Add(a, u(c))) = d
	A = c + 8
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = d
	*I(p.Add(a, v(u(c))+540)) = f
	*J(p.Add(a, v(u(c))+532)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = f
	C = c + 20
	*I(p.Add(a, v(u(c))+4)) = C
	*I(p.Add(a, u(A))) = C
	af = 12
	ag = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4)))))
	ah = ag + k
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4))), u(ah))
	*J(p.Add(a, v(u(c))+1104)) = 12231
	*J(p.Add(a, v(u(c))+1096)) = d
	*H(p.Add(a, v(u(c))+1088)) = h(f)
	*B(p.Add(a, v(u(c))+1090)) = b(f)
	*I(p.Add(a, v(u(c))+1112)) = c
	Fn57559(m, c)
	a = m.M
	D = *I(p.Add(a, v(u(c))+1100))
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(D<<2)), 14862257, 1))))
	if ai != 1 {
		l = D
		goto d
	}
	E = 1
	*I(p.Add(a, v(u(c))+1100)) = E
	l = E
d:
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(l<<2)), 14862256, 1))))
	if aj != 1 {
		goto e
	}
	ak = 1
	*B(p.Add(a, v(u(c))+1089)) = b(ak)
	*I(p.Add(a, v(u(c))+1100)) = 0
b:
	G = *I(p.Add(a, v(u(c))+552))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 520, 4)))
	if u(K+512) < 513 {
		N = G
		O = K
		goto f
	}
	L = Fn53450(m, c+544)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 520, 4)))
	N = L
	O = an
f:
	P = N + O
	n = 0
g:
	ao = 32
	*B(p.Add(a, base.MemoryEA(m, v(u(P+n)), 0, 1))) = b(ao)
	ap = *I(p.Add(a, v(u(c))+1096))
	Q = 1
	*I(p.Add(a, v(u(c))+1096)) = ap + Q
	o = n + Q
	if o != 512 {
		n = o
		goto g
	}
	q = *I(p.Add(a, v(u(c))+552))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 520, 4)))
	R = P - q + o
	*I(p.Add(a, v(u(q))+520)) = R
	ar = *I(p.Add(a, v(u(c))+560))
	S = -16777217
	*I(p.Add(a, v(u(c))+560)) = ar - aq&S + R&S
	Fn57561(m, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	T = *J(p.Add(a, v(u(c))+1120))
	if T != 0 {
		goto h
	}
	Fn58989(m, 1083353, 510657, 235)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aB = Fn53157(m, c)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto c
	}
	m.G0 = c + 1136
	return
a:
	ay = i(m.ExcTag)
	aE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	az = Fn53157(m, c)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto c
	}
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(aE)
		m.ExcPending = 1
	}
c:
	return
h:
	av = 0
	aw = *I(p.Add(a, base.MemoryEA(m, 0, 18411836, 4)))
	aD = Fn57512(m, aw, T, av)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto j
k:
	Fn58989(m, 469392, 510657, 222)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto i
e:
	al = 1
	*B(p.Add(a, v(u(c))+1089)) = b(al)
	F = -3
	if u(F) < u(l+F) {
		goto k
	}
	goto b
	goto b
}
func Fn58006(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, b, l, n, e, o, F, d, q, G, H, r, f, s, t, w i
	var g, c, x, J, K, h, L, N, O, P, Q, R, S, T, U, V i
	var y, W, X, Y, Z, aa, ab, z, ac, ad, ae, A, af, ag, ah, ai i
	var aj, ak, al, am, an, ao, ap, aq, C, ar, as, at, au, av, D, aw i
	var k i
	var ax, ay j
	_, _, _, _, _, _, _ = N, R, U, ad, ak, an, ap
	E = m.G0
	b = E - 1344
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	if n == 0 {
		goto j
	}
	e = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 84, 4)))
	if o == e {
		f = e
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4)))
	d = F
	q = o
k:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	H = Fn9471(m, G, n)
	a = m.M
	if H == 0 {
		goto l
	}
	r = q + -1
	if r == 0 {
		f = e
		goto c
	}
	d = d + 72
	q = r
	goto k
d:
	m.G0 = b + 1344
	return k
g:
	k = 10
	goto d
j:
	Fn58989(m, 206519, 504628, 1147)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 348, 4)))
	if s == 0 {
		goto g
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 60, 4)))
	w = b + 36
	g = b + 40
	c = s
n:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	if x&64 != 0 {
		goto o
	}
	if x&1024 != 0 {
		goto h
	}
	J = *I(p.Add(a, v(u(c))+24))
	if J == -1 {
		goto h
	}
	K = *I(p.Add(a, v(u(c))+28))
	if K != -1 {
		goto p
	}
h:
	h = Fn52838(m, b+32, 2, 12771)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 11150336
	N = Fn9639(m, w, 1510366, 40)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto e
	}
	P = Fn54261(m, w, c+12)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto e
	}
	R = Fn9639(m, P, 1409169, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto e
	}
	ap = Fn59015(m, h)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	C = 39
q:
	ar = i(*B(p.Add(a, v(u(c))+32)))
	if ar&64 != 0 {
		k = C
		goto d
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 4)))
	at = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = at
	Fn52998(m, as, 1, 1817, 1107854, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn53974(m, c)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
i:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 348, 4)))
	if D == 0 {
		goto g
	}
	c = D
	goto n
c:
	goto m
l:
	f = d
	goto c
f:
	an = Fn53157(m, g)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto i
o:
	Fn58989(m, 1471015, 504628, 3526)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	y = Fn54446(m, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if y != 10 {
		C = y
		goto q
	}
	X = *I(p.Add(a, v(u(c))+12))
	Y = Fn57983(m, l2, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto i
	}
	aa = Fn58005(m, b+32, l0, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4))) = 163499
	z = Fn57989(m, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+216)) = 9359917
	if z == 10 {
		goto r
	}
	ad = Fn53157(m, g)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	k = z
	goto d
a:
	return 0
e:
	T = i(m.ExcTag)
	ax = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	U = Fn59015(m, h)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(ax)
		m.ExcPending = 1
	}
	goto a
b:
	aj = i(m.ExcTag)
	ay = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ak = Fn53157(m, g)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	{
		m.ExcTag = u(aj)
		m.ExcVals[0] = v(ay)
		m.ExcPending = 1
	}
	goto a
r:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1340, 4)))
	if A == t {
		goto f
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 4)))
	ag = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, v(u(b))+24)) = t
	*I(p.Add(a, v(u(b))+20)) = A
	*I(p.Add(a, v(u(b))+16)) = ag
	Fn52998(m, af, 1, 1817, 1107776, b+16)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	Fn53974(m, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	goto f
	goto f
}
func Fn58896(m *base.Module, l0 int32) {
	a := m.M
	var r, s, b, t, w, x, e, y, f, g, z, h, A, l, n, C i
	var D, E, F, G, H, K, d, L, N, O, P, Q, R, S, T, o i
	var c, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak i
	var al, am, an, ao, ap i
	var aq, ar, q, as, at j
	_, _, _ = Q, af, ao
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	t = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if t != 0 {
		l = r
		goto c
	}
	w = 0
	x = *I(p.Add(a, k[44]))
	e = 1
	y = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, w, i(18516780), 4))), base.Ui32(e)))
	f = base.I32_rem_u_s(y+e, x)
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 92, 4)))
	h = *I(p.Add(a, v(u(g))+88))
	if u((z-h)>>2) <= u(f) {
		goto d
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(h+f<<2)), 0, 4)))
	l = A
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 396, 4))) = l
	aq = *J(p.Add(a, v(u(l0))+48))
	if aq != 0 {
		goto b
	}
	n = l0 + 48
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 599
	*I(p.Add(a, v(u(b))+24)) = 338297
	ar = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+16)) = ar
	C = *I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4)))
	Fn52839(m, C+440, b+16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, k[43]))
	q = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, E, i(184), 8))), base.Ui64(j(1))))
	if q&255 != 0 {
		goto e
	}
	Fn58833(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = q
	G = *I(p.Add(a, k[43]))
	Fn55791(m, G+624, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = 0
	d = *I(p.Add(a, k[43]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(440), 4))), u(K))
	L = base.AtomicLoad32_8u(m, d, i(468))
	if L != 1 {
		goto f
	}
	N = 0
	base.AtomicStore32_8(m, d, i(468), N)
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 444, 4)))
	Fn57688(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = 0
	R = *I(p.Add(a, k[45]))
	*I(p.Add(a, k[45])) = R + 1
f:
	S = *I(p.Add(a, k[43]))
	T = i(*B(p.Add(a, v(u(l0))+48)))
	*I(p.Add(a, v(u(b))+28)) = 309
	*I(p.Add(a, v(u(b))+24)) = 500776
	as = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+8)) = as
	o = S + T*192
	c = o + 704
	Fn52839(m, c, b+8)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn58891(m, o+800, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto g
	}
	ai = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), u(ai))
	aj = base.AtomicLoad32_8u(m, c, i(28))
	if aj != 1 {
		goto b
	}
	ak = 0
	base.AtomicStore32_8(m, c, i(28), ak)
	al = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn57688(m, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto h
	}
	ao = 0
	ap = *I(p.Add(a, k[45]))
	*I(p.Add(a, k[45])) = ap + 1
b:
	m.G0 = b + 32
	return
d:
	Fn58894(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	Y = i(m.ExcTag)
	at = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Z = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), u(Z))
	aa = base.AtomicLoad32_8u(m, c, i(28))
	if aa != 1 {
		goto i
	}
	ab = 0
	base.AtomicStore32_8(m, c, i(28), ab)
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn57688(m, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto j
	}
	af = 0
	ag = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[45])) = ag + 1
i:
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(at)
		m.ExcPending = 1
	}
	goto a
j:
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
h:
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
}
func Fn58912(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, c, r, s, f, t, w, x, y, z, A, C, D, E, F, G i
	var H, K, L, N, O, P, Q, R, S, d, T, g, V, W, X, Y i
	var Z, aa, ab, h, ac, l, ad, ae, af, ag, ah, ai, n, aj, ak i
	var o, al, e, am, an, ao j
	_, _ = Z, am
	q = m.G0
	c = q - 16
	m.G0 = c
	Fn58913(m, l0, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	Fn52818(m, l0, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(64), 4)))))
	if f == 0 {
		goto d
	}
	if f == 1 {
		goto h
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))))
	if t&1 == 0 {
		goto d
	}
h:
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(212), 4)))))
	x = m.G1
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x+376)), 0, 4)))
	if w != y {
		n = 108
		goto e
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4))) = 349713
	z = i(*B(p.Add(a, v(u(l0))+208)))
	if z != 1 {
		goto i
	}
	Fn58989(m, 472410, 503479, 3000)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
j:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
e:
	Fn52819(m, l0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto k
	}
	m.G0 = c + 16
	return n
c:
	*I(p.Add(a, v(u(l0))+216)) = 9359917
	n = 10
	goto e
a:
	ag = i(m.ExcTag)
	ao = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn52819(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto l
	}
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(ao)
		m.ExcPending = 1
	}
	goto b
i:
	o = 0
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 384, 4)))
	if C == 0 {
		e = o
		goto f
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 388, 4)))
	if D != 0 {
		goto m
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 392, 4)))
	if E == 0 {
		e = o
		goto f
	}
m:
	al = Fn58914(m, l0, l0+384, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = al
f:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 396, 4)))
	if G == 0 {
		goto g
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 400, 4)))
	if H != 0 {
		goto n
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 404, 4)))
	if K == 0 {
		goto g
	}
n:
	am = Fn58914(m, l0, l0+396, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
g:
	N = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(64), 4)))))
	if N == 2 {
		goto o
	}
	Fn58989(m, 911309, 503479, 3012)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto j
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 599
	*I(p.Add(a, v(u(c))+8)) = 338297
	P = *I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4)))
	an = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = an
	Fn52839(m, P+440, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = 3
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(64), 4))), u(R))
	S = 0
	d = *I(p.Add(a, k[43]))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 49856, 4)))
	g = 1
	*I(p.Add(a, v(u(d))+v(k[46]))) = T + g
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(440), 4))), u(S))
	V = base.AtomicLoad32_8u(m, d, i(468))
	if V != g {
		goto p
	}
	W = 0
	base.AtomicStore32_8(m, d, i(468), W)
	X = *I(p.Add(a, v(u(d))+444))
	Fn57688(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = 0
	aa = *I(p.Add(a, k[45]))
	*I(p.Add(a, k[45])) = aa + 1
p:
	ab = *I(p.Add(a, v(u(l0))+220))
	if 1 < ab {
		goto q
	}
	h = 1
	*B(p.Add(a, v(u(l0))+68)) = b(h)
	Fn56995(m, l0, h)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
q:
	if e == 0 {
		goto c
	}
	l = *I(p.Add(a, v(u(l0))+264))
	if l == 0 {
		goto r
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 6284, 4)))
	if ad != 0 {
		goto c
	}
r:
	ae = 0
	*B(p.Add(a, v(u(l0))+237)) = b(ae)
	Fn58898(m, e, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto c
l:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn60941(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, c, A, b, C, D, E, G, H, K, L, N, O, P, n, Q i
	var R, o, q, S, r, h, T, U, V, W, X, Y, s, d, Z, aa i
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, t, ao, ap i
	var g, aq, w, ar, x, as, e i
	var y, k, at, au, av, l j
	var aw, ax f
	_ = V
	z = m.G0
	c = z - 16
	m.G0 = c
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 464, 4)))
	if A&-2 != 2 {
		e = -1
		goto c
	}
	b = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, v(u(l0))+456))
	D = Fn61150(m, b, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if -1 < D {
		goto f
	}
	G = m.G1
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G+496)), 0, 4)))
	e = H
c:
	m.G0 = c + 16
	return e
f:
	K = Fn61077(m, b, 0, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto g
	}
	N = m.G1
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N+496)), 0, 4)))
	e = O
	goto c
a:
	return 0
g:
	P = *I(p.Add(a, v(u(l0))+72))
	if P == 0 {
		n = 137
		Q = m.G1
		*I(p.Add(a, base.MemoryEA(m, v(u(Q+496)), 0, 4))) = n
		e = n
		goto c
	}
	*I(p.Add(a, v(u(l0))+68)) = c + 8
	R = *I(p.Add(a, v(u(l0))+464))
	if R != 2 {
		goto d
	}
	o = l0 + 64
	q = l0 + 96
h:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	y = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = y
	if y == -1 {
		goto d
	}
	h = r
i:
	T = Fn60942(m, l0, h, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto j
	}
	g = 128
e:
	aq = m.G1
	w = aq + 496
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = g
	x = w
k:
	*I(p.Add(a, v(u(l0))+68)) = 0
	as = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	e = as
	goto c
l:
	ar = m.G1
	x = ar + 496
	goto k
d:
	*I(p.Add(a, v(u(l0))+464)) = 3
	g = 137
	goto e
m:
	d = *I(p.Add(a, v(u(l0))+12))
	au = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	if au != k {
		goto b
	}
	aw = *F(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	if base.F32_gt(aw, f(0)) == 0 {
		goto b
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 60, 4)))
	if u(Z) < u(aa-ab) {
		goto b
	}
	ac = *I(p.Add(a, v(u(d))+52))
	if ac != 0 {
		goto b
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if ad == 0 {
		l = k
		goto n
	}
	ae = *I(p.Add(a, v(u(l0))+392))
	af = Fn52312(m, q, c+8, 0, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 8, 4)))
	if ah&2147483646 != 0 {
		goto b
	}
	av = *J(p.Add(a, v(u(c))+8))
	l = av
n:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 224, 8))) = l
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 300, 4)))
	*I(p.Add(a, v(u(b))+300)) = ai & 1025
	aj = *I(p.Add(a, v(u(b))+204))
	ak = m.T0[aj].(func(*base.Module, i, j, i) i)(m, b, l, l1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto l
	}
	am = *I(p.Add(a, v(u(b))+300))
	*I(p.Add(a, v(u(b))+300)) = am | 2
	an = i(*B(p.Add(a, v(u(l0))+460)))
	if an != 0 {
		goto o
	}
	g = 0
	goto e
j:
	V = Fn60943(m, l0, h, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn60935(m, o, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	k = *J(p.Add(a, v(u(c))+8))
	Y = *I(p.Add(a, v(u(l0))+64))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	at = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	if k == at {
		h = s
		goto i
	}
	goto m
b:
	ap = *I(p.Add(a, v(u(l0))+464))
	if ap == 2 {
		goto h
	}
	goto d
o:
	t = 0
	ax = Fn60944(m, l0, l1, t)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if base.F32_ne(ax, f(0)) != 0 {
		g = t
		goto e
	}
	goto b
	goto b
}
func Fn60975(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, b, y, z, A, C, D, E, F, G, H, K, L, k, N, O i
	var P, Q, R, S, T, f, U, l, V, W, X, Y, Z, o, aa, ab i
	var ac, ad, ae, n, af, q, ag, ah, ai i
	var g, h, aj, ak, r, al, c, s, e, t, w j
	_, _ = z, K
	x = m.G0
	b = x - 96
	m.G0 = b
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 170, 1))))
	if y&64 != 0 {
		goto h
	}
	z = Fn9419(m, 365908)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
h:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 464, 4)))
	E = Fn60877(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, u(l1)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 556, 4)))
	K = Fn52113(m, D, E, H, 3)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	k = 0
	N = *I(p.Add(a, u(l1)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 556, 4)))
	g = Fn52220(m, O, 0, 2, k)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	h = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 32, 8)))
	if g == h {
		f = k
		goto d
	}
	if v(h) <= v(g) {
		goto e
	}
	R = *I(p.Add(a, u(l1)))
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 152, 8)))
	if aj == 0 {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8))) = h
	*J(p.Add(a, v(u(b))+80)) = g
	Fn60820(m, l0, 448786, b+80)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	f = 1
d:
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 171, 1))))
	if U&32 != 0 {
		goto b
	}
	l = *I(p.Add(a, u(l1)))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 528, 1))))
	if V&4 != 0 {
		goto b
	}
	ak = *J(p.Add(a, v(u(l))+240))
	W = *I(p.Add(a, v(u(l1))+4))
	r = *J(p.Add(a, base.MemoryEA(m, v(u(W)), 32, 8)))
	if base.F64_lt(base.F64_mul(base.F64_convert_i64_u(ak), d(0.9)), base.F64_convert_i64_u(r)) == 0 {
		goto b
	}
	al = *J(p.Add(a, v(u(l))+232))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = al + -1
	Fn60823(m, l0, 470360, b+48)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 292, 4)))
	c = Fn52220(m, Y, 0, 2, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l1))+4))
	s = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 8)))
	aa = *I(p.Add(a, u(l1)))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 528, 1))))
	if ab&4 != 0 {
		goto i
	}
	e = s
j:
	if c == e {
		n = f
		goto f
	}
	*J(p.Add(a, v(u(o))+40)) = c
	if v(e) <= v(c) {
		goto g
	}
	if e == c+7 {
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = e
	*J(p.Add(a, v(u(b))+32)) = c
	Fn60820(m, l0, 448836, b+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *I(p.Add(a, v(u(l0))+168))
	*I(p.Add(a, v(u(l0))+168)) = ad | 1048576
	n = 1
f:
	af = i(*B(p.Add(a, v(u(l0))+171)))
	if af&32 != 0 {
		goto c
	}
	q = *I(p.Add(a, u(l1)))
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 528, 1))))
	if ag&4 != 0 {
		goto c
	}
	t = *J(p.Add(a, v(u(q))+224))
	ah = *I(p.Add(a, v(u(l1))+4))
	w = *J(p.Add(a, base.MemoryEA(m, v(u(ah)), 40, 8)))
	if base.F64_lt(base.F64_mul(base.F64_convert_i64_u(t), d(0.9)), base.F64_convert_i64_u(w)) == 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t + -1
	Fn60823(m, l0, 470402, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
c:
	m.G0 = b + 96
	return n
a:
	return 0
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8))) = h
	*J(p.Add(a, v(u(b))+64)) = g
	Fn60823(m, l0, 448690, b+64)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = k
	goto d
i:
	e = s + 7
	goto j
g:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = e
	*J(p.Add(a, v(u(b))+16)) = c
	Fn60823(m, l0, 448738, b+16)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	n = f
	goto f
}
func Fn60998(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, G, j, s, b, t, J, K, e, d, L, N, O, P, k, Q i
	var R, S, w, T, U, l, x, y, V, z, A, W, X, Y, Z, C i
	var aa, ab, ac, ad, n, ae, f, af, D, ag, ah, E, ai, g, aj, ak i
	var al, F, am, an, h, o, q, ao, ap, r i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 960, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 544, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if t == 255 {
		goto f
	}
	e = t + 1
g:
	d = s + 4
	if b != 0 {
		goto h
	}
	L = *I(p.Add(a, v(u(j))+300))
	if u(s) < u(L) {
		goto c
	}
	N = i(*B(p.Add(a, v(u(j))+528)))
	if N&5 == 0 {
		goto c
	}
	O = *I(p.Add(a, v(u(l0))+952))
	P = i(*H(p.Add(a, base.MemoryEA(m, v(u(O)), 10, 2))))
	k = Fn52206(m, P+1124, 16)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if k != 0 {
		goto i
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1036, 4))) = 25247
	R = Fn60996(m, l0, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	return R
f:
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 1))))
	e = J<<8 | K + 3
	goto g
b:
	return r
d:
	o = h + 12
	q = e + d
	if q == 0 {
		goto j
	}
	base.MemoryCopy(m, o, l1, q)
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = o + q
	ao = *I(p.Add(a, v(u(l0))+952))
	ap = i(*H(p.Add(a, base.MemoryEA(m, v(u(ao)), 10, 2))))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4))) = o + ap + -32
	r = 0
	goto b
h:
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 1))))
	if w == 255 {
		goto k
	}
	l = w + 1
l:
	x = *I(p.Add(a, v(u(c))+60))
	y = 1
	V = *I(p.Add(a, v(u(l0))+956))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	A = -1
	W = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 112, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 12, 4)))
	Y = m.T0[X].(func(*base.Module, i, i, i, i, i) i)(m, z, l1+y, e+A, b+13, l+A)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto m
	}
	C = *I(p.Add(a, u(b)))
	if C != 0 {
		goto n
	}
	aa = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = aa + 1
	ab = Fn61000(m, l0, x, l1+e, -1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	return ab
i:
	*I(p.Add(a, v(u(c))+68)) = k
	h = k
	goto d
a:
	return 0
k:
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 13, 1))))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 14, 1))))
	l = T<<8 | U + 3
	goto l
m:
	am = Fn61001(m, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		r = y
		goto b
	}
	h = b
	goto d
n:
	if d == 0 {
		goto o
	}
	base.MemoryCopy(m, C, l1+e, d)
o:
	ad = *I(p.Add(a, u(b)))
	n = ad + d
	*I(p.Add(a, u(b))) = n
	ae = *I(p.Add(a, v(u(b))+4))
	if u(n) < u(ae) {
		r = 0
		goto b
	}
	f = x + 1048
p:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if af != 0 {
		f = f + 1052
		goto p
	}
	D = f + -1048
	*I(p.Add(a, v(u(c))+60)) = D
	ag = *I(p.Add(a, v(u(c))+48))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	*I(p.Add(a, v(u(l0))+952)) = ah + 344
	E = b + 12 + l
	ai = base.I32_div_u_s(n-E, d)
	*I(p.Add(a, v(u(b))+8)) = ai
	g = E
q:
	aj = *I(p.Add(a, u(b)))
	if u(g) < u(aj) {
		goto r
	}
	F = 0
s:
	*I(p.Add(a, u(b))) = 0
	return F
e:
	F = 1
	goto s
r:
	ak = Fn61000(m, l0, D, g, -1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		g = g + d
		goto q
	}
	goto e
	goto e
}
func Fn61481(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, l, o, N, d, O, P, r, s, g, t, w, x, y, Q, z i
	var A, R, S, T, e, n, V, W, C, D, X, E, F, Y, G, Z i
	var aa, ab, ac, ad, ae, H, af, ag, K, ah i
	var ai, aj, L, ak, h, al, am, f, q, an, ao, ap, aq, ar j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	l = *I(p.Add(a, u(l0)))
	o = l & 1
	if o == 0 {
		am = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
		*J(p.Add(a, v(u(c))+32)) = am + 1
		f = 0
	} else {
		ai = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
		*J(p.Add(a, v(u(c))+32)) = ai + 1
		aj = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
		L = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
		*J(p.Add(a, v(u(c))+40)) = aj - L
		ak = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8)))
		h = 0 - L
		if v(ak) <= v(h) {
		} else {
			*J(p.Add(a, v(u(c))+48)) = h
		}
		al = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
		if v(h) <= v(al) {
			f = h
		} else {
			*J(p.Add(a, v(u(c))+56)) = h
			f = h
		}
	}
	if l1 != 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = 0
		N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4)))
		*I(p.Add(a, v(u(c))+68)) = N + 1
	}
	if l&2 == 0 {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		O = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
		if O != 0 {
			z = l
			A = o
		} else {
			P = 0
			r = *I(p.Add(a, base.MemoryEA(m, 0, 18701440, 4)))
			if r == P {
				x = l
				y = o
			} else {
				s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
				g = s
				for {
					q = 0
					*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = q
					*J(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 8))) = q
					*J(p.Add(a, base.MemoryEA(m, v(u(g+24)), 0, 8))) = q
					*J(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 8))) = -1
					t = g + 32
					if u(t) < u(s+r<<5) {
						g = t
						continue
					}
					break
					break
				}
				w = *I(p.Add(a, u(l0)))
				x = w
				y = w & 1
			}
			Q = 1
			*B(p.Add(a, v(u(d))+1)) = b(Q)
			z = x
			A = y
		}
		R = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
		S = *I(p.Add(a, v(u(c))+24))
		T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 20, 4)))
		e = R + T<<5
		an = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
		*J(p.Add(a, u(e))) = an + 1
		if A == 0 {
		} else {
			ao = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
			*J(p.Add(a, v(u(e))+8)) = ao + f
			ap = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
			if v(ap) <= v(f) {
			} else {
				*J(p.Add(a, v(u(e))+16)) = f
			}
			aq = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
			if v(f) <= v(aq) {
			} else {
				*J(p.Add(a, v(u(e))+24)) = f
			}
		}
		if z&4 == 0 {
		} else {
			n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
			*J(p.Add(a, base.MemoryEA(m, v(u(n)), 64, 8))) = 0
			ar = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 456, 8)))
			*J(p.Add(a, v(u(n))+16)) = ar
			V = i(*B(p.Add(a, v(u(d))+438)))
			if V != 1 {
			} else {
				W = 0
				C = *I(p.Add(a, base.MemoryEA(m, 0, 18695448, 4)))
				if C == W {
				} else {
					D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1364, 4)))
					X = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1368, 4)))
					E = 136
					base.MemoryCopy(m, X+D*E, n, E)
					F = D + 1
					if u(F) < u(C) {
						G = F
					} else {
						Y = 1
						*B(p.Add(a, v(u(d))+1360)) = b(Y)
						G = 0
					}
					*I(p.Add(a, v(u(d))+1364)) = G
				}
			}
			Z = i(*B(p.Add(a, v(u(d))+439)))
			if Z != 1 {
			} else {
				aa = 0
				ab = *I(p.Add(a, base.MemoryEA(m, 0, 18691136, 4)))
				if ab == aa {
				} else {
					ac = 0
					ad = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, ac, i(18691008), 4))), base.Ui32(i(1))))
					ae = *I(p.Add(a, k[47]))
					H = base.I32_rem_u_s(ad, ae)
					if H != 0 {
					} else {
						af = 1
						*B(p.Add(a, k[48])) = b(af)
					}
					ag = *I(p.Add(a, k[49]))
					K = 136
					base.MemoryCopy(m, ag+H*K, n, K)
				}
			}
			ah = *I(p.Add(a, v(u(d))+448))
			*I(p.Add(a, v(u(d))+448)) = ah + -136
		}
	}
	return
}
func Fn61619(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cy, c, cz, f, cA, cB, ay, ae, az, cC, w, aA, cD, cE, aB, cF i
	var g, cG, cH, aC, aD, af, cI, x, aE, cJ, cK, aF, d, ag, ah, aG i
	var aH, aI, ai, aJ, y, aK, z, h, aL, aM, aN, aO, aP, aQ, aR, aj i
	var aS, A, aT, C, l, aU, aV, aW, aX, aY, aZ, cL, a0, a1, ak, cM i
	var D, a2, cN, cO, n, cP, cQ, a3, al, a4, cR, E, a5, cS, cT, a6 i
	var cU, e, am, an, a7, a8, a9, ao, ba, F, bb, G, o, bc, bd, be i
	var bf, bg, bh, bi, ap, bj, H, bk, K, q, bl, bm, bn, bo, bp, bq i
	var cV, br, bs, aq, cW, L, bt, cX, cY, r, cZ, c0, bu, bv, ar, c1 i
	var N, bw, c2, c3, bx, O, by, as, bz, bA, bB, at, bC, bD, P, Q i
	var s, bE, bF, bG, bH, bI, bJ, c4, bK, bL, au, c5, R, bM, c6, c7 i
	var S, bN, av, bO, bP, bQ, aw, bR, bS, T, U, t, bT, bU, bV, bW i
	var bX, bY, c8, bZ, b0, ax, c9, V, b1, da i
	var W, X, b2, db, b3, b4, b5, dc, dd, de, b6, b7, df, b8, b9, dg j
	var dh, di, ca, cb, dj, Y, Z, cc, dk, cd, ce, cf, dl, dm, dn, cg j
	var ch, do, ci, cj, dp, dq, dr, ck, cl, ds, aa, ab, cm, dt, cn, co j
	var cp, du, dv, dw, cq, cr, dx, ac, cs, dy, ct, cu, cv, dz, dA, dB j
	var cw, cx, dC, ad j
	_, _ = cU, c7
	cy = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 5, 1))))
	if cy != 1 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if c == 0 {
		goto a
	}
	if l1 == 0 {
		goto j
	}
	if l2 == 0 {
		goto j
	}
	cz = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 5, 1))))
	if cz != 0 {
		goto w
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	if f == 0 {
		goto b
	}
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if cA == 0 {
		goto b
	}
	cB = *I(p.Add(a, u(f)))
	if cB == 0 {
		goto b
	}
	ay = 0
	ae = ay
	az = ay
x:
	cC = *I(p.Add(a, v(u(f))+4))
	w = cC + ae
	W = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = W
	*J(p.Add(a, base.MemoryEA(m, v(u(w+24)), 0, 8))) = W
	*J(p.Add(a, base.MemoryEA(m, v(u(w+16)), 0, 8))) = W
	*J(p.Add(a, base.MemoryEA(m, v(u(w+8)), 0, 8))) = W
	aA = az + 1
	cD = *I(p.Add(a, u(f)))
	if u(aA) < u(cD) {
		ae = ae + 32
		az = aA
		goto x
	}
b:
	cE = 1
	*B(p.Add(a, v(u(l1))+5)) = b(cE)
w:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	cF = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 5, 1))))
	if cF != 0 {
		goto y
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	if g == 0 {
		goto c
	}
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if cG == 0 {
		goto c
	}
	cH = *I(p.Add(a, u(g)))
	if cH == 0 {
		goto c
	}
	aC = 0
	aD = aC
	af = aC
z:
	cI = *I(p.Add(a, v(u(g))+4))
	x = cI + af
	X = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = X
	*J(p.Add(a, base.MemoryEA(m, v(u(x+24)), 0, 8))) = X
	*J(p.Add(a, base.MemoryEA(m, v(u(x+16)), 0, 8))) = X
	*J(p.Add(a, base.MemoryEA(m, v(u(x+8)), 0, 8))) = X
	aE = aD + 1
	cJ = *I(p.Add(a, u(g)))
	if u(aE) < u(cJ) {
		aD = aE
		af = af + 32
		goto z
	}
c:
	cK = 1
	*B(p.Add(a, v(u(l2))+5)) = b(cK)
y:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if d == 0 {
		goto d
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	b2 = 0
	ah = ag
	aG = d
A:
	db = *J(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8)))
	b3 = db + b2
	aH = aG + -1
	if aH != 0 {
		b2 = b3
		ah = ah + 32
		aG = aH
		goto A
	}
	if b3 == 0 {
		goto d
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 4, 4)))
	if aI == 0 {
		goto k
	}
	ai = *I(p.Add(a, u(aB)))
	if ai == 0 {
		goto k
	}
	if u(d) < u(ai) {
		goto B
	}
	aJ = ai
C:
	y = 0
	aK = aJ
D:
	z = ag + y
	b4 = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	b5 = *J(p.Add(a, base.MemoryEA(m, v(u(z+8)), 0, 8)))
	if b4|b5 == 0 {
		goto l
	}
	h = aI + y
	dc = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, u(h))) = dc + b4
	aL = h + 8
	dd = *J(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 8)))
	*J(p.Add(a, u(aL))) = dd + b5
	aM = 16
	aN = h + aM
	de = *J(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 8)))
	b6 = *J(p.Add(a, base.MemoryEA(m, v(u(z+aM)), 0, 8)))
	if v(de+-1) < v(b6) {
		goto E
	}
	*J(p.Add(a, u(aN))) = b6
E:
	aO = 24
	b7 = *J(p.Add(a, base.MemoryEA(m, v(u(z+aO)), 0, 8)))
	aP = h + aO
	df = *J(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 8)))
	if v(b7) <= v(df) {
		goto l
	}
	*J(p.Add(a, u(aP))) = b7
l:
	aQ = aK + -1
	if aQ != 0 {
		y = y + 32
		aK = aQ
		goto D
	}
k:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 4, 4)))
	if aR == 0 {
		goto m
	}
	aj = *I(p.Add(a, u(aF)))
	if aj == 0 {
		goto m
	}
	if u(d) < u(aj) {
		goto F
	}
	aS = aj
G:
	A = 0
	aT = aS
H:
	C = ag + A
	b8 = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	b9 = *J(p.Add(a, base.MemoryEA(m, v(u(C+8)), 0, 8)))
	if b8|b9 == 0 {
		goto n
	}
	l = aR + A
	dg = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, u(l))) = dg + b8
	aU = l + 8
	dh = *J(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 8)))
	*J(p.Add(a, u(aU))) = dh + b9
	aV = 16
	aW = l + aV
	di = *J(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 8)))
	ca = *J(p.Add(a, base.MemoryEA(m, v(u(C+aV)), 0, 8)))
	if v(di+-1) < v(ca) {
		goto I
	}
	*J(p.Add(a, u(aW))) = ca
I:
	aX = 24
	cb = *J(p.Add(a, base.MemoryEA(m, v(u(C+aX)), 0, 8)))
	aY = l + aX
	dj = *J(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 8)))
	if v(cb) <= v(dj) {
		goto n
	}
	*J(p.Add(a, u(aY))) = cb
n:
	aZ = aT + -1
	if aZ != 0 {
		A = A + 32
		aT = aZ
		goto H
	}
m:
	cL = *I(p.Add(a, u(c)))
	if cL == 0 {
		goto d
	}
	a0 = 0
	a1 = a0
	ak = a0
J:
	cM = *I(p.Add(a, v(u(c))+4))
	D = cM + ak
	Y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = Y
	*J(p.Add(a, base.MemoryEA(m, v(u(D+24)), 0, 8))) = Y
	*J(p.Add(a, base.MemoryEA(m, v(u(D+16)), 0, 8))) = Y
	*J(p.Add(a, base.MemoryEA(m, v(u(D+8)), 0, 8))) = Y
	a2 = a1 + 1
	cN = *I(p.Add(a, u(c)))
	if u(a2) < u(cN) {
		a1 = a2
		ak = ak + 32
		goto J
	}
d:
	return
a:
	return
j:
	if l1 == 0 {
		goto K
	}
	cO = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 5, 1))))
	if cO != 0 {
		goto L
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	if n == 0 {
		goto e
	}
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if cP == 0 {
		goto e
	}
	cQ = *I(p.Add(a, u(n)))
	if cQ == 0 {
		goto e
	}
	a3 = 0
	al = a3
	a4 = a3
M:
	cR = *I(p.Add(a, v(u(n))+4))
	E = cR + al
	Z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = Z
	*J(p.Add(a, base.MemoryEA(m, v(u(E+24)), 0, 8))) = Z
	*J(p.Add(a, base.MemoryEA(m, v(u(E+16)), 0, 8))) = Z
	*J(p.Add(a, base.MemoryEA(m, v(u(E+8)), 0, 8))) = Z
	a5 = a4 + 1
	cS = *I(p.Add(a, u(n)))
	if u(a5) < u(cS) {
		al = al + 32
		a4 = a5
		goto M
	}
e:
	cT = 1
	*B(p.Add(a, v(u(l1))+5)) = b(cT)
L:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	cU = 18699968
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if e == 0 {
		goto f
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	cc = 0
	an = am
	a7 = e
N:
	dk = *J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8)))
	cd = dk + cc
	a8 = a7 + -1
	if a8 != 0 {
		cc = cd
		an = an + 32
		a7 = a8
		goto N
	}
	if cd == 0 {
		goto f
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 4, 4)))
	if a9 == 0 {
		goto o
	}
	ao = *I(p.Add(a, u(a6)))
	if ao == 0 {
		goto o
	}
	if u(e) < u(ao) {
		goto O
	}
	ba = ao
P:
	F = 0
	bb = ba
Q:
	G = am + F
	ce = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	cf = *J(p.Add(a, base.MemoryEA(m, v(u(G+8)), 0, 8)))
	if ce|cf == 0 {
		goto p
	}
	o = a9 + F
	dl = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	*J(p.Add(a, u(o))) = dl + ce
	bc = o + 8
	dm = *J(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 8)))
	*J(p.Add(a, u(bc))) = dm + cf
	bd = 16
	be = o + bd
	dn = *J(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 8)))
	cg = *J(p.Add(a, base.MemoryEA(m, v(u(G+bd)), 0, 8)))
	if v(dn+-1) < v(cg) {
		goto R
	}
	*J(p.Add(a, u(be))) = cg
R:
	bf = 24
	ch = *J(p.Add(a, base.MemoryEA(m, v(u(G+bf)), 0, 8)))
	bg = o + bf
	do = *J(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 8)))
	if v(ch) <= v(do) {
		goto p
	}
	*J(p.Add(a, u(bg))) = ch
p:
	bh = bb + -1
	if bh != 0 {
		F = F + 32
		bb = bh
		goto Q
	}
o:
	bi = *I(p.Add(a, base.MemoryEA(m, 18699968, 4, 4)))
	if bi == 0 {
		goto q
	}
	ap = *I(p.Add(a, k[50]))
	if ap == 0 {
		goto q
	}
	if u(e) < u(ap) {
		goto S
	}
	bj = ap
T:
	H = 0
	bk = bj
U:
	K = am + H
	ci = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
	cj = *J(p.Add(a, base.MemoryEA(m, v(u(K+8)), 0, 8)))
	if ci|cj == 0 {
		goto r
	}
	q = bi + H
	dp = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, u(q))) = dp + ci
	bl = q + 8
	dq = *J(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 8)))
	*J(p.Add(a, u(bl))) = dq + cj
	bm = 16
	bn = q + bm
	dr = *J(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 8)))
	ck = *J(p.Add(a, base.MemoryEA(m, v(u(K+bm)), 0, 8)))
	if v(dr+-1) < v(ck) {
		goto V
	}
	*J(p.Add(a, u(bn))) = ck
V:
	bo = 24
	cl = *J(p.Add(a, base.MemoryEA(m, v(u(K+bo)), 0, 8)))
	bp = q + bo
	ds = *J(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 8)))
	if v(cl) <= v(ds) {
		goto r
	}
	*J(p.Add(a, u(bp))) = cl
r:
	bq = bk + -1
	if bq != 0 {
		H = H + 32
		bk = bq
		goto U
	}
q:
	cV = *I(p.Add(a, u(c)))
	if cV == 0 {
		goto f
	}
	br = 0
	bs = br
	aq = br
W:
	cW = *I(p.Add(a, v(u(c))+4))
	L = cW + aq
	aa = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = aa
	*J(p.Add(a, base.MemoryEA(m, v(u(L+24)), 0, 8))) = aa
	*J(p.Add(a, base.MemoryEA(m, v(u(L+16)), 0, 8))) = aa
	*J(p.Add(a, base.MemoryEA(m, v(u(L+8)), 0, 8))) = aa
	bt = bs + 1
	cX = *I(p.Add(a, u(c)))
	if u(bt) < u(cX) {
		bs = bt
		aq = aq + 32
		goto W
	}
f:
	return
B:
	aJ = d
	goto C
F:
	aS = d
	goto G
K:
	if l2 == 0 {
		goto X
	}
	cY = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 5, 1))))
	if cY != 0 {
		goto Y
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	if r == 0 {
		goto g
	}
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if cZ == 0 {
		goto g
	}
	c0 = *I(p.Add(a, u(r)))
	if c0 == 0 {
		goto g
	}
	bu = 0
	bv = bu
	ar = bu
Z:
	c1 = *I(p.Add(a, v(u(r))+4))
	N = c1 + ar
	ab = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = ab
	*J(p.Add(a, base.MemoryEA(m, v(u(N+24)), 0, 8))) = ab
	*J(p.Add(a, base.MemoryEA(m, v(u(N+16)), 0, 8))) = ab
	*J(p.Add(a, base.MemoryEA(m, v(u(N+8)), 0, 8))) = ab
	bw = bv + 1
	c2 = *I(p.Add(a, u(r)))
	if u(bw) < u(c2) {
		bv = bw
		ar = ar + 32
		goto Z
	}
g:
	c3 = 1
	*B(p.Add(a, v(u(l2))+5)) = b(c3)
Y:
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if O == 0 {
		goto h
	}
	by = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	cm = 0
	as = by
	bz = O
aa:
	dt = *J(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 8)))
	cn = dt + cm
	bA = bz + -1
	if bA != 0 {
		cm = cn
		as = as + 32
		bz = bA
		goto aa
	}
	if cn == 0 {
		goto h
	}
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 4, 4)))
	if bB == 0 {
		goto s
	}
	at = *I(p.Add(a, u(bx)))
	if at == 0 {
		goto s
	}
	if u(O) < u(at) {
		goto ab
	}
	bC = at
ac:
	bD = bC
	P = 0
ad:
	Q = by + P
	co = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8)))
	cp = *J(p.Add(a, base.MemoryEA(m, v(u(Q+8)), 0, 8)))
	if co|cp == 0 {
		goto t
	}
	s = bB + P
	du = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(a, u(s))) = du + co
	bE = s + 8
	dv = *J(p.Add(a, base.MemoryEA(m, v(u(bE)), 0, 8)))
	*J(p.Add(a, u(bE))) = dv + cp
	bF = 16
	bG = s + bF
	dw = *J(p.Add(a, base.MemoryEA(m, v(u(bG)), 0, 8)))
	cq = *J(p.Add(a, base.MemoryEA(m, v(u(Q+bF)), 0, 8)))
	if v(dw+-1) < v(cq) {
		goto ae
	}
	*J(p.Add(a, u(bG))) = cq
ae:
	bH = 24
	cr = *J(p.Add(a, base.MemoryEA(m, v(u(Q+bH)), 0, 8)))
	bI = s + bH
	dx = *J(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 8)))
	if v(cr) <= v(dx) {
		goto t
	}
	*J(p.Add(a, u(bI))) = cr
t:
	bJ = bD + -1
	if bJ != 0 {
		bD = bJ
		P = P + 32
		goto ad
	}
	c4 = *I(p.Add(a, u(c)))
	if c4 == 0 {
		goto h
	}
s:
	bK = 0
	bL = bK
	au = bK
af:
	c5 = *I(p.Add(a, v(u(c))+4))
	R = c5 + au
	ac = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8))) = ac
	*J(p.Add(a, base.MemoryEA(m, v(u(R+24)), 0, 8))) = ac
	*J(p.Add(a, base.MemoryEA(m, v(u(R+16)), 0, 8))) = ac
	*J(p.Add(a, base.MemoryEA(m, v(u(R+8)), 0, 8))) = ac
	bM = bL + 1
	c6 = *I(p.Add(a, u(c)))
	if u(bM) < u(c6) {
		bL = bM
		au = au + 32
		goto af
	}
h:
	return
O:
	ba = e
	goto P
S:
	bj = e
	goto T
X:
	c7 = 18699968
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if S == 0 {
		goto i
	}
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	cs = 0
	av = bN
	bO = S
ag:
	dy = *J(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 8)))
	ct = dy + cs
	bP = bO + -1
	if bP != 0 {
		cs = ct
		av = av + 32
		bO = bP
		goto ag
	}
	if ct == 0 {
		goto i
	}
	bQ = *I(p.Add(a, base.MemoryEA(m, 18699968, 4, 4)))
	if bQ == 0 {
		goto u
	}
	aw = *I(p.Add(a, k[50]))
	if aw == 0 {
		goto u
	}
	if u(S) < u(aw) {
		goto ah
	}
	bR = aw
ai:
	bS = bR
	T = 0
aj:
	U = bN + T
	cu = *J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8)))
	cv = *J(p.Add(a, base.MemoryEA(m, v(u(U+8)), 0, 8)))
	if cu|cv == 0 {
		goto v
	}
	t = bQ + T
	dz = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	*J(p.Add(a, u(t))) = dz + cu
	bT = t + 8
	dA = *J(p.Add(a, base.MemoryEA(m, v(u(bT)), 0, 8)))
	*J(p.Add(a, u(bT))) = dA + cv
	bU = 16
	bV = t + bU
	dB = *J(p.Add(a, base.MemoryEA(m, v(u(bV)), 0, 8)))
	cw = *J(p.Add(a, base.MemoryEA(m, v(u(U+bU)), 0, 8)))
	if v(dB+-1) < v(cw) {
		goto ak
	}
	*J(p.Add(a, u(bV))) = cw
ak:
	bW = 24
	cx = *J(p.Add(a, base.MemoryEA(m, v(u(U+bW)), 0, 8)))
	bX = t + bW
	dC = *J(p.Add(a, base.MemoryEA(m, v(u(bX)), 0, 8)))
	if v(cx) <= v(dC) {
		goto v
	}
	*J(p.Add(a, u(bX))) = cx
v:
	bY = bS + -1
	if bY != 0 {
		bS = bY
		T = T + 32
		goto aj
	}
	c8 = *I(p.Add(a, u(c)))
	if c8 == 0 {
		goto i
	}
u:
	bZ = 0
	b0 = bZ
	ax = bZ
al:
	c9 = *I(p.Add(a, v(u(c))+4))
	V = c9 + ax
	ad = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8))) = ad
	*J(p.Add(a, base.MemoryEA(m, v(u(V+24)), 0, 8))) = ad
	*J(p.Add(a, base.MemoryEA(m, v(u(V+16)), 0, 8))) = ad
	*J(p.Add(a, base.MemoryEA(m, v(u(V+8)), 0, 8))) = ad
	b1 = b0 + 1
	da = *I(p.Add(a, u(c)))
	if u(b1) < u(da) {
		b0 = b1
		ax = ax + 32
		goto al
	}
i:
	goto a
ab:
	bC = O
	goto ac
ah:
	bR = S
	goto ai
}
func Fn62176(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, A, c, C, l, D, n, E, F, o, G, H, q, d, J, e i
	var r, K, s, L, f, N, O, P, Q, t, R, S, T, w, V, W i
	var X, Y, Z, x, aa, ab, ac, ad, y, ae, g, z, af i
	var ag, ah j
	_, _, _, _, _, _ = F, N, V, X, ae, af
	h = 0
	A = m.G0
	c = A - 32
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 918442, 1))) = b(h)
	*I(p.Add(a, v(u(l0))+16)) = l1
	C = *I(p.Add(a, v(u(l0))+36))
	if C < h {
		goto e
	}
	*I(p.Add(a, v(u(l0))+36)) = 0
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 354
	*I(p.Add(a, v(u(c))+24)) = 515311
	*I(p.Add(a, v(u(c))+20)) = 17905996
	l = 17905996
	D = i(*B(p.Add(a, base.MemoryEA(m, 17905996, 0, 1))))
	if D&15 != 0 {
		goto g
	}
	n = 0
	E = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l, i(4), 4))), base.Ui32(n), base.Ui32(i(10))))
	if E == n {
		goto h
	}
g:
	F = Fn9547(m, l, 0)
	a = m.M
h:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 3752, 4)))
	if o != 0 {
		goto i
	}
	*I(p.Add(a, v(u(l0))+4)) = 0
j:
	g = 1
c:
	z = *I(p.Add(a, v(u(c))+20))
	if z == 0 {
		goto k
	}
	af = Fn9550(m, z)
	a = m.M
k:
	m.G0 = c + 32
	return g
e:
	*I(p.Add(a, v(u(l0))+44)) = 0
	goto f
a:
	ad = 1
	*B(p.Add(a, v(u(l0))+v(k[51]))) = b(ad)
	y = *I(p.Add(a, v(u(c))+16))
	if y == 0 {
		g = d
		goto c
	}
	ae = Fn9550(m, y+3128)
	a = m.M
	g = d
	goto c
l:
	Z = *I(p.Add(a, v(u(c))+12))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	if x == 0 {
		goto a
	}
	aa = *I(p.Add(a, u(c)))
	m.T0[x].(func(*base.Module, i))(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto m
	}
	goto a
b:
	W = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	X = Fn12971(m, c+20)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto d
	}
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
d:
	return 0
n:
	d = 0
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 921664, 4)))
	e = *I(p.Add(a, v(u(l0))+v(k[52])))
	if e < d {
		goto o
	}
	r = e
p:
	if u(r) <= u(l2) {
		goto a
	}
	*I(p.Add(a, v(u(c))+12)) = 11544776
	*I(p.Add(a, v(u(c))+8)) = 25794
	*I(p.Add(a, u(c))) = l0
	K = *I(p.Add(a, v(u(l0))+v(k[53])))
	if e < 0 {
		goto q
	}
	s = l0 + 921660
r:
	L = *I(p.Add(a, v(u(l0))+12))
	f = 0
	N = Fn22968(m, s+l2*408, L, c, 1, f, f, f)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto s
	}
	goto l
i:
	*I(p.Add(a, v(u(l0))+28)) = o
	G = *I(p.Add(a, base.MemoryEA(m, 0, 17901396, 4)))
	Fn20562(m, c+16, G, l0+24)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	q = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, v(u(l0))+4)) = q
	if q != 0 {
		goto n
	}
	goto j
o:
	r = J
	goto p
s:
	P = i(m.ExcTag)
	ag = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	if t == 0 {
		goto t
	}
	R = *I(p.Add(a, u(c)))
	m.T0[t].(func(*base.Module, i))(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto u
	}
t:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if w == 0 {
		goto v
	}
	V = Fn9550(m, w+3128)
	a = m.M
v:
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(ag)
		m.ExcPending = 1
	}
	goto b
q:
	s = K
	goto r
u:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn62845(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, F, d, k, c, f, G, K, L, g, N, l, e, O, P, Q i
	var R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag i
	var n, ah, ai, aj, ak, al, am, o, q, r, an, ao, ap, aq, ar, as i
	var at, au, av, aw, ax, ay, az, aA, aB, aC, s i
	var t, w, x, y, z, A, aD, aE, aF, C, D, E, aG j
	_, _, _, _, _ = X, ab, af, al, aA
	h = 0
	F = m.G0
	d = F - 16
	m.G0 = d
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(h)
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if k == h {
		goto c
	}
	c = k
	f = l3 + 4
d:
	if l4 == 0 {
		goto e
	}
	G = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	l = G
f:
	e = l & 65535
	switch e + -31 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	case 6:
		goto m
	case 7:
		goto n
	default:
	}
	if 3 <= u(e) {
		goto o
	}
	Fn63359(m, l0+24, e, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
a:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if s != 0 {
		c = s
		f = f + 4
		goto d
	}
c:
	m.G0 = d + 16
	return 0
e:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	g = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(L+i(u(g)>>3))), 0, 1))))
	if i(u(N)>>(uint(g&7)%32))&1 == 0 {
		goto a
	}
	l = g
	goto f
o:
	Fn63370(m, l0+312, e+-3, c)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	goto a
n:
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 608, 8)))
	ay = *I(p.Add(a, u(c)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 32, 4)))
	aA = m.T0[az].(func(*base.Module, i, j, i) i)(m, c, aG, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	goto a
m:
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 600, 8)))
	D = 1000000
	E = base.I64_div_u_s(C, D)
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = C - E*D
	av = *I(p.Add(a, u(c)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 144, 4)))
	m.T0[aw].(func(*base.Module, i, i))(m, c, d)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	goto a
l:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 580, 4)))
	if n == 0 {
		goto p
	}
	ah = *I(p.Add(a, v(u(l0))+576))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 584, 4)))
	aj = *I(p.Add(a, u(c)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 24, 4)))
	al = m.T0[ak].(func(*base.Module, i, i, i, i) i)(m, c, ah, n, ai)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	goto a
k:
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 568, 8)))
	ad = *I(p.Add(a, u(c)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 32, 4)))
	af = m.T0[ae].(func(*base.Module, i, j, i) i)(m, c, aF, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	goto a
j:
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 560, 8)))
	Z = *I(p.Add(a, u(c)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 32, 4)))
	ab = m.T0[aa].(func(*base.Module, i, j, i) i)(m, c, aE, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	goto a
i:
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 552, 8)))
	V = *I(p.Add(a, u(c)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 32, 4)))
	X = m.T0[W].(func(*base.Module, i, j, i) i)(m, c, aD, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	goto a
h:
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 544, 8)))
	z = 1000000
	A = base.I64_div_u_s(y, z)
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = y - A*z
	S = *I(p.Add(a, u(c)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 144, 4)))
	m.T0[T].(func(*base.Module, i, i))(m, c, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	goto a
g:
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 536, 8)))
	w = 1000000
	x = base.I64_div_u_s(t, w)
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = t - x*w
	P = *I(p.Add(a, u(c)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 144, 4)))
	m.T0[Q].(func(*base.Module, i, i))(m, c, d)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		goto a
	}
b:
	return 0
p:
	o = 0
	q = *I(p.Add(a, v(u(c))+12))
	if q == o {
		goto q
	}
	r = q + o
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	ap = an | ao
	*B(p.Add(a, u(r))) = b(ap)
r:
	goto a
q:
	aq = i(*B(p.Add(a, v(u(c))+16)))
	if aq != 1 {
		goto s
	}
	ar = 1
	*B(p.Add(a, v(u(c))+17)) = b(ar)
	as = m.G1
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as+384)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 6244, 4)))
	*I(p.Add(a, v(u(c))+20)) = au
s:
	goto r
}
func Fn63815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, g, c, d, l, n, o, e, q, h, r, s, t, w, x, y i
	var z, A, C, D, E, F, G, K, L, N, O, P, Q, R, S, T i
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj i
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, k i
	var ay, az, aA, aB, aC, aD, aE, aF j
	_, _, _, _, _, _, _, _, _, _, _, _, _ = s, x, A, F, N, R, V, ab, ag, ak, ao, as, aw
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(f)
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if g == f {
		goto c
	}
	c = g
	d = l3 + 4
d:
	if l4 == 0 {
		goto e
	}
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	h = l
f:
	switch h & 65535 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	case 6:
		goto m
	case 7:
		goto n
	case 8:
		goto o
	case 9:
		goto p
	case 10:
		goto q
	case 11:
		goto r
	case 12:
		goto s
	default:
	}
a:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if k != 0 {
		c = k
		d = d + 4
		goto d
	}
c:
	return 0
e:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(u(e)>>3))), 0, 1))))
	if i(u(q)>>(uint(e&7)%32))&1 == 0 {
		goto a
	}
	h = e
	goto f
s:
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 680, 8)))
	au = *I(p.Add(a, u(c)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 32, 4)))
	aw = m.T0[av].(func(*base.Module, i, j, i) i)(m, c, aF, 1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	goto a
r:
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 672, 8)))
	aq = *I(p.Add(a, u(c)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 32, 4)))
	as = m.T0[ar].(func(*base.Module, i, j, i) i)(m, c, aE, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	goto a
q:
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 664, 8)))
	am = *I(p.Add(a, u(c)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 32, 4)))
	ao = m.T0[an].(func(*base.Module, i, j, i) i)(m, c, aD, 1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	goto a
p:
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 656, 8)))
	ai = *I(p.Add(a, u(c)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 32, 4)))
	ak = m.T0[aj].(func(*base.Module, i, j, i) i)(m, c, aC, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	goto a
o:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 652, 4)))
	ae = *I(p.Add(a, u(c)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 24, 4)))
	ag = m.T0[af].(func(*base.Module, i, i, i, i) i)(m, c, l0+560, ad, 16044356)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	goto a
n:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 552, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 556, 4)))
	Z = *I(p.Add(a, u(c)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 24, 4)))
	ab = m.T0[aa].(func(*base.Module, i, i, i, i) i)(m, c, X, Y, 16044356)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	goto a
m:
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 544, 8)))
	T = *I(p.Add(a, u(c)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 32, 4)))
	V = m.T0[U].(func(*base.Module, i, j, i) i)(m, c, aB, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	goto a
l:
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 536, 8)))
	P = *I(p.Add(a, u(c)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 32, 4)))
	R = m.T0[Q].(func(*base.Module, i, j, i) i)(m, c, aA, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	goto a
k:
	az = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 528, 8)))
	K = *I(p.Add(a, u(c)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 32, 4)))
	N = m.T0[L].(func(*base.Module, i, j, i) i)(m, c, az, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	goto a
j:
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 520, 8)))
	D = *I(p.Add(a, u(c)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 32, 4)))
	F = m.T0[E].(func(*base.Module, i, j, i) i)(m, c, ay, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto a
i:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 516, 4)))
	A = Fn10906(m, c, l0+480, z, 16044356)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto a
h:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 476, 4)))
	x = Fn10906(m, c, l0+220, w, 16044356)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto a
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4)))
	s = Fn10906(m, c, l0+24, r, 16044356)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto a
	}
b:
	return 0
}
func Fn65279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.M
	var G, z, A, g, s, e, a, H, d, af, t, C, J, K, L, N i
	var j, ag, O, P, Q, ah, ai, R, w, x, l, S, T, y, U, aj i
	var ak, V, W, D, E, n, X, Y, Z, F, aa, ab, ac, ad, o, q i
	var r, h, f, ae i
	G = 15
	if l6&G != 0 {
		goto h
	}
	z = l6 | G
i:
	A = 0
	g = A
	s = l4
	e = l4
	a = A
j:
	if s-l4 < l5 {
		goto k
	}
	ab = s
l:
	if a != 3 {
		goto m
	}
	o = ab
	q = e
	r = 3
	h = 0
a:
	if i(1)<<(uint(a)%32)&z == 0 {
		f = g
		goto c
	}
	if u(l2) <= u(g) {
		f = g
		goto c
	}
	*B(p.Add(c, base.MemoryEA(m, v(u(l1+g)), 0, 1))) = b(h)
	f = g + 1
c:
	if h != 0 {
		g = f
		s = o
		e = q
		a = r
		goto j
	}
	if z&128 == 0 {
		goto d
	}
	if u(l2) <= u(f) {
		goto d
	}
	ae = l2 - f
	if ae == 0 {
		goto n
	}
	base.MemoryFill(m, l1+f, i(32), ae)
n:
	return l2
h:
	z = l6
	goto i
k:
	H = *I(p.Add(c, base.MemoryEA(m, v(u(a<<2+i(k[54]))), 0, 4)))
	d = s
o:
	af = i(*B(p.Add(c, base.MemoryEA(m, v(u(d)), 0, 1))))
	t = i(*B(p.Add(c, base.MemoryEA(m, v(u(H+af)), 0, 1))))
	switch t {
	case 0:
		goto p
	case 1:
		w = d
		x = t
		goto b
	case 2:
		goto q
	default:
	}
	if t != 255 {
		w = d
		x = t
		goto b
	}
	C = 0
r:
	J = C << 3
	K = *I(p.Add(c, base.MemoryEA(m, v(u(J)), 11972960, 4)))
	L = i(*B(p.Add(c, base.MemoryEA(m, v(u(K)), 0, 1))))
	if L == 0 {
		Q = d
		goto s
	}
	N = L
	j = 0
t:
	if l5 <= A-l4+d+j {
		goto e
	}
	ag = i(*B(p.Add(c, base.MemoryEA(m, v(u(d+j)), 0, 1))))
	if ag != N&255 {
		goto e
	}
	O = j + 1
	P = i(*B(p.Add(c, base.MemoryEA(m, v(u(K+1+j)), 0, 1))))
	if P != 0 {
		N = P
		j = O
		goto t
	}
	Q = d + O
s:
	ah = *I(p.Add(c, base.MemoryEA(m, v(u(J+i(k[55]))), 4, 4)))
	ai = i(*B(p.Add(c, base.MemoryEA(m, v(u(ah+a)), 0, 1))))
	w = Q + -1
	x = ai
b:
	o = w + 1
	q = e
	r = a
	h = x & 255
	goto a
u:
	ab = F
	goto l
f:
	if aa < l5 {
		d = F
		goto o
	}
	goto u
p:
	Z = d + 1
	F = Z
	aa = Z - l4
	goto f
q:
	l = d + 1
	S = l - l4
	if S < l5 {
		goto v
	}
	D = l
	E = l
g:
	if a < 3 {
		goto w
	}
	n = E
x:
	X = n - l4
	if l5 <= X {
		F = n
		aa = X
		goto f
	}
	Y = 2
	if a <= 1 {
		goto y
	}
	o = n
	q = e
	r = a
	h = Y
	goto a
z:
	w = d
	x = 255
	goto b
e:
	R = C + 1
	if R != 40 {
		C = R
		goto r
	}
	goto z
v:
	T = l4 + l5
	y = l
	U = S
A:
	aj = i(*B(p.Add(c, base.MemoryEA(m, v(u(y)), 0, 1))))
	ak = i(*B(p.Add(c, base.MemoryEA(m, v(u(H+aj)), 0, 1))))
	if ak != 2 {
		D = y
		E = l
		goto g
	}
	V = 1
	W = U + V
	if W < l5 {
		y = y + V
		U = W
		goto A
	}
	D = T
	E = T
	goto g
w:
	n = D
	goto x
y:
	o = e
	q = n
	r = 1 - a
	h = Y
	goto a
m:
	if a != 0 {
		goto B
	}
	ac = e
C:
	ad = 1
	o = ac
	q = e
	r = a + ad
	h = ad
	goto a
B:
	ac = l4
	goto C
d:
	return f
}
func Fn65502(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var U, b, k, V, W, w, X, d, E, e, x, l, Y, Z, y, aa i
	var F, n, z, ab, ac, A, ad, G, H, o, c, J, g, h, K, f i
	var L, q, r, ae, af, B, ag, N, O, P, Q, R, S, C, s, t i
	var D, T, j i
	U = m.G0
	b = U - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = 0
	k = l1 + l2
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 32, 4)))
	w = m.T0[W].(func(*base.Module, i, i, i, i) i)(m, l0, b+12, l1, k)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if w < 1 {
		N = l1
		O = w
		goto d
	}
	d = l1
	E = w
	e = 0
h:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	switch x + -43 {
	case 0:
		n = e
		goto b
	case 1:
		goto i
	case 2:
		goto j
	default:
	}
	if x == 9 {
		n = e
		goto b
	}
	if x == 32 {
		n = e
		goto b
	}
i:
	l = base.I32_div_u_s(i(-1), l3)
	Y = *I(p.Add(a, v(u(l0))+108))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 32, 4)))
	y = m.T0[Z].(func(*base.Module, i, i, i, i) i)(m, l0, b+12, d, k)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if 1 <= y {
		goto k
	}
	F = 0
	Q = y
	R = F
	S = F
	C = d
l:
	if Q == 0 {
		goto m
	}
	s = S
	t = C
	D = R
e:
	if l4 == 0 {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = t
n:
	if t != d {
		goto o
	}
	*I(p.Add(a, u(l5))) = 18
	j = 0
c:
	m.G0 = b + 16
	return j
o:
	if D == 0 {
		goto p
	}
	*I(p.Add(a, u(l5))) = 68
	j = -1
	goto c
m:
	if l4 == 0 {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = C
q:
	*I(p.Add(a, u(l5))) = 25
	j = 0
	goto c
d:
	if l4 == 0 {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = N
r:
	if O != 0 {
		goto s
	}
	P = 25
t:
	*I(p.Add(a, u(l5))) = P
	j = 0
	goto c
a:
	return 0
k:
	G = 0
	H = y
	o = G
	c = G
	J = d
u:
	g = J + H
	h = *I(p.Add(a, v(u(b))+12))
	K = h + -48
	if u(K) < 10 {
		f = K
		goto f
	}
	if 25 < u(h+-65) {
		goto v
	}
	f = h + -55
f:
	*I(p.Add(a, v(u(b))+12)) = f
	if l3 <= f {
		s = c
		t = g
		D = o
		goto e
	}
	L = 1
	if u(c) <= u(l) {
		goto w
	}
	q = L
	r = c
g:
	ae = *I(p.Add(a, v(u(l0))+108))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 32, 4)))
	B = m.T0[af].(func(*base.Module, i, i, i, i) i)(m, l0, b+12, g, k)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if B <= 0 {
		Q = B
		R = q
		S = r
		C = g
		goto l
	}
	H = B
	o = q
	c = r
	J = g
	goto u
b:
	z = d + E
	ab = *I(p.Add(a, v(u(l0))+108))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 32, 4)))
	A = m.T0[ac].(func(*base.Module, i, i, i, i) i)(m, l0, b+12, z, k)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if 0 < A {
		d = z
		E = A
		e = n
		goto h
	}
	N = z
	O = A
	goto d
j:
	n = base.B2i32(e == 0)
	goto b
v:
	if 25 < u(h+-97) {
		s = c
		t = g
		D = o
		goto e
	}
	f = h + -87
	goto f
w:
	if c != l {
		goto x
	}
	if u(l*l3^-1) < u(f) {
		q = L
		r = l
		goto g
	}
x:
	q = o
	r = f + c*l3
	goto g
s:
	P = 18
	goto t
p:
	if e != 0 {
		goto y
	}
	T = s
z:
	j = T
	goto c
y:
	T = 0 - s
	goto z
}
func Fn66268(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, F, G, H, d, e, f, K, L, N, O, g, h, ae, af, k i
	var P, Q, R, c, l, n, S, T, U, V, ag, W, ah, ai, o, q i
	var r, X, aj, ak, s, t, w, x, Y, Z, aa, y, ab, ac, ad, z i
	var A, C, al, D, am, an, ao, ap i
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB j
	E = l2 + 8
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 6, 1))))
	if F == 0 {
	} else {
		G = l2 + -16
		H = 24
		d = F * H
		for {
			e = G + l1*H + d
			f = G + d
			aq = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = aq
			K = 16
			ar = *J(p.Add(a, base.MemoryEA(m, v(u(f+K)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(e+K)), 0, 8))) = ar
			L = 8
			as = *J(p.Add(a, base.MemoryEA(m, v(u(f+L)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(e+L)), 0, 8))) = as
			N = d + -24
			if N != 0 {
				d = N
				continue
			}
			break
			break
		}
	}
	O = l1 + -1
	g = 24
	h = E + O*g
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	k = ae + af*g
	at = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = at
	P = 16
	au = *J(p.Add(a, base.MemoryEA(m, v(u(k+g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+P)), 0, 8))) = au
	Q = 8
	av = *J(p.Add(a, base.MemoryEA(m, v(u(k+P)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+Q)), 0, 8))) = av
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6, 1))))
	if O == 0 {
		W = R
	} else {
		c = E
		l = l1 * -24
		for {
			n = R*24 + l0 + 32 + l
			aw = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = aw
			S = 16
			ax = *J(p.Add(a, base.MemoryEA(m, v(u(n+S)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+S)), 0, 8))) = ax
			T = 8
			ay = *J(p.Add(a, base.MemoryEA(m, v(u(n+T)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+T)), 0, 8))) = ay
			U = 24
			V = l + U
			if V != -24 {
				c = c + U
				l = V
				continue
			}
			break
			break
		}
		ag = i(*B(p.Add(a, v(u(l0))+6)))
		W = ag
	}
	ah = *I(p.Add(a, u(l0)))
	ai = i(*B(p.Add(a, v(u(l0))+4)))
	o = 24
	q = ah + ai*o
	r = l0 + Q + (W-l1)*o
	az = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8))) = az
	X = 16
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(r+X)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q+o)), 0, 8))) = aA
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(r+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q+X)), 0, 8))) = aB
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 7, 1))))
	if aj != 0 {
	} else {
		ak = i(*B(p.Add(a, v(u(l2))+6)))
		s = ak + 1
		t = s & 255
		if t != s {
		} else {
			w = t
			x = t<<2 + l2 + 244
			Y = s
			for {
				Z = l1 + -1 + w
				aa = 255
				y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(l2+248+Z&aa<<2)), 0, 4))) = y
				*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = l2
				*B(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 1))) = b(Z)
				ab = -1
				ac = Y + ab
				if ac&aa != 0 {
					w = w + ab
					x = x + -4
					Y = ac
					continue
				}
				break
				break
			}
		}
		if l1 == 0 {
		} else {
			ad = 248
			z = l2 + ad
			A = 0
			for {
				C = A + 1
				al = i(*B(p.Add(a, v(u(l0))+6)))
				D = *I(p.Add(a, base.MemoryEA(m, v(u(l0+ad+(C-l1+al)&255<<2)), 0, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = D
				*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = l2
				*B(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 1))) = b(A)
				if l1 != C {
					z = z + 4
					A = C
					continue
				}
				break
				break
			}
		}
	}
	am = i(*B(p.Add(a, v(u(l0))+6)))
	an = am - l1
	*B(p.Add(a, v(u(l0))+6)) = b(an)
	ao = i(*B(p.Add(a, v(u(l2))+6)))
	ap = ao + l1
	*B(p.Add(a, v(u(l2))+6)) = b(ap)
	return
}
