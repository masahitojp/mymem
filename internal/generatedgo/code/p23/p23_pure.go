package p23

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p22"
	"sync/atomic"
	p "unsafe"
)

func Fn1304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var aW, f, aX, ad, ae, af, N, c, b, h, n, l, e, g, r, x i
	var ag, ah, k, aY, aZ, ai, a0, a1, aj, a2, ak, R, a3, al, a4, am i
	var a5, an, a6, ao, a7, a8, ap, a9, ba, bb, aq, ar, bc, as, bd, be i
	var s, bf, at, bg, au, bh, av, aw, bi, bj, bk, ax, y, bl, bm, ay i
	var az, z, aA, aB, bn, bo, aC, aD, bp, bq, aE, aF, br, bs, aG, aH i
	var bt, bu, bv, bw, bx, by, V, bz, o, W, aI, A, aJ, X, Y, O i
	var bA, aK, aL, aM, aN, aO, C, aP, aQ, aR, E, P, Q, Z, F, aS i
	var bB, bC, bD, bE, bF, aa, ab, bG, bH, aT, bI, bJ, bK, bL, bM, bN i
	var aU, bO, ac, aV, bP, bQ, bR, G, w, q, t, bS i
	var bT, bU, bV, bW, bX, K, bY, bZ, b0, b1, b2, L, b3 j
	var b4, b5, b6 d
	_ = by
	aW = m.G0
	f = aW - 16
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = 0
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))))
	ad = l6
	ae = l5 + 1
	af = aX
q:
	N = 0
	c = ad
	b = ae
	h = af
	n = N
	l = -1
	e = N
	g = N
	r = N
a:
	if e == 7 {
		goto r
	}
	x = base.I32_extend8_s(h)
	ag = 7
	ah = 0
	k = h & 255
	if k == ah {
		h = ah
		e = ag
		goto a
	}
	if l1 != 0 {
		goto s
	}
	aY = *I(p.Add(a, v(u(f))+12))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if u(aZ) <= u(aY) {
		e = ag
		goto a
	}
s:
	switch e {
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
	case 5:
		goto y
	case 6:
		goto z
	default:
		goto a
	}
d:
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	ad = t
	ae = q + 1
	af = bS
	goto q
e:
	q = b
	t = w
	goto d
f:
	m.G0 = f + 16
	return G
c:
	G = 0
	goto f
i:
	w = c + 4
	goto e
j:
	w = c + 4
	goto e
r:
	if l1 != 0 {
		goto k
	}
	aU = *I(p.Add(a, v(u(f))+12))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ac = bO + -1
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = base.B2i32(u(ac) < u(aU))
	if u(aU) <= u(ac) {
		goto k
	}
	*I(p.Add(a, v(u(f))+12)) = ac
k:
	aV = 0
	bP = Fn1305(m, l0, l1, f+12, l2, aV)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	if bP == 0 {
		G = aV
		goto f
	}
	bR = *I(p.Add(a, v(u(f))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = bR + -1
	G = 1
	goto f
z:
	switch k + -88 {
	case 0:
		goto A
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 16, 18, 19, 20, 21, 25, 26, 28, 30:
		q = b
		t = c
		goto d
	case 11:
		goto B
	case 12, 17:
		goto C
	case 13:
		aE = g
		goto l
	case 14:
		goto D
	case 15:
		aG = g
		goto m
	case 22:
		goto E
	case 23, 29, 32:
		ay = g
		goto n
	case 24:
		goto F
	case 27:
		goto G
	case 31:
		goto H
	default:
	}
	switch k + -69 {
	case 0:
		goto I
	case 1:
		q = b
		t = c
		goto d
	case 2:
		goto J
	default:
	}
	if k == 37 {
		goto K
	}
	w = c
	goto e
y:
	s = 6
	switch k + -104 {
	case 0:
		goto L
	case 1, 3, 5, 6, 7, 8:
		e = s
		goto a
	case 2, 9:
		goto M
	case 4:
		goto N
	default:
	}
	if k == 76 {
		goto O
	}
	if k != 122 {
		e = s
		goto a
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	b = b + 1
	h = bf
	e = s
	r = 5
	goto a
x:
	if base.B2i32(u(x+-48) < 10) == 0 {
		goto P
	}
	aq = 0
	if aq < l {
		goto Q
	}
	ar = aq
R:
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	b = b + 1
	h = bc
	l = x + ar*10 + -48
	e = 4
	goto a
w:
	if k != 46 {
		e = 5
		goto a
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	b = b + 1
	h = bb
	e = 4
	goto a
v:
	if base.B2i32(u(x+-48) < 10) == 0 {
		goto S
	}
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	b = b + 1
	h = a8
	n = x + n*10 + -48
	e = 2
	goto a
u:
	ak = 2
	switch k + -43 {
	case 0:
		goto T
	case 1, 3, 4:
		e = ak
		goto a
	case 2:
		goto U
	case 5:
		goto V
	default:
	}
	switch k + -32 {
	case 0:
		goto W
	default:
		e = ak
		goto a
	case 3:
		goto X
	}
t:
	if k == 37 {
		aj = 1
		goto Y
	}
	ai = 0
	a0 = Fn1305(m, l0, l1, f+12, l2, x)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	if a0 == 0 {
		G = ai
		goto f
	}
	aj = ai
Y:
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	b = b + 1
	h = a2
	e = aj
	goto a
b:
	return 0
V:
	ao = 1
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	b = b + ao
	h = a7
	e = ao
	g = g | 16
	goto a
X:
	an = 1
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	b = b + an
	h = a6
	e = an
	g = g | 8
	goto a
W:
	am = 1
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	b = b + am
	h = a5
	e = am
	g = g | 4
	goto a
T:
	al = 1
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	b = b + al
	h = a4
	e = al
	g = g | 2
	goto a
U:
	R = 1
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	b = b + R
	h = a3
	e = R
	g = g | R
	goto a
S:
	ap = 3
	if k != 42 {
		e = ap
		goto a
	}
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	c = c + 4
	b = b + 1
	h = a9
	n = ba
	e = ap
	goto a
P:
	as = 5
	if k != 42 {
		e = as
		goto a
	}
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	c = c + 4
	b = b + 1
	h = bd
	l = be
	e = as
	goto a
Q:
	ar = l
	goto R
O:
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	b = b + 1
	h = bk
	e = s
	r = 3
	goto a
M:
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	b = b + 1
	h = bj
	e = s
	r = 4
	goto a
N:
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	bh = base.B2i32(au == 108)
	if au == 108 {
		goto Z
	}
	av = 2
aa:
	aw = b + bh
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 1))))
	b = aw + 1
	h = bi
	e = s
	r = av
	goto a
L:
	at = 1
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	b = b + at
	h = bg
	e = s
	r = at
	goto a
Z:
	av = 4
	goto aa
H:
	q = b + 1
	t = c
	goto d
K:
	bM = Fn1305(m, l0, l1, f+12, l2, 37)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto b
	}
	if bM == 0 {
		goto c
	}
	q = b
	t = c
	goto d
E:
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	bL = *I(p.Add(a, v(u(f))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(bK)), 0, 4))) = bL
	goto i
F:
	b3 = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))))
	bI = Fn1306(m, l0, l1, f+12, l2, b3, 16, n, l, g|8)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto b
	}
	if bI == 0 {
		goto c
	}
	goto i
G:
	by = base.B2i32(-1 < l)
	if -1 < l {
		goto ab
	}
	V = 2147483647
ac:
	if -1 < l {
		o = V
		goto o
	}
	if l1 != 0 {
		o = V
		goto o
	}
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	o = bz
o:
	W = 0
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if aI != 0 {
		goto ad
	}
	A = 1017876
ae:
	aJ = -1
	if aJ < o {
		goto af
	}
	X = aJ
ag:
	Y = X
	O = A
ah:
	if Y == 0 {
		aK = A + X
		goto ai
	}
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	if bA != 0 {
		goto aj
	}
	aK = O
ai:
	aL = aK - A
	aM = n - aL
	aN = 0
	if aN < aM {
		goto ak
	}
	aO = aN
al:
	if n < 0 {
		goto am
	}
	C = aO
an:
	if g&1 != 0 {
		goto ao
	}
	aP = C
ap:
	aQ = 2147483647
	if o < C^aQ {
		goto aq
	}
	aR = aQ
ar:
	if o < 0 {
		goto as
	}
	E = aR
at:
	P = aP
	Q = W
au:
	Z = base.B2i32(E < 0)
	if P < 1 {
		goto av
	}
	if Z|base.B2i32(Q < E) != 0 {
		goto aw
	}
av:
	F = 0
ax:
	aS = Q + F
	if aL == F {
		goto p
	}
	if Z|base.B2i32(aS < E) == 0 {
		goto p
	}
	bB = i(*S(p.Add(a, base.MemoryEA(m, v(u(A+F)), 0, 1))))
	bC = Fn1305(m, l0, l1, f+12, l2, bB)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto b
	}
	if bC == 0 {
		goto c
	}
	F = F + 1
	goto ax
B:
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	bw = Fn1305(m, l0, l1, f+12, l2, bv)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	if bw == 0 {
		goto c
	}
	goto i
m:
	aH = (c + 7) & -8
	b6 = *D(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 8)))
	bt = Fn1307(m, l0, l1, f+12, l2, b6, n, l, aG, 2)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto b
	}
	if bt == 0 {
		goto c
	}
	w = aH + 8
	goto e
J:
	aG = g | 32
	goto m
l:
	aF = (c + 7) & -8
	b5 = *D(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 8)))
	br = Fn1307(m, l0, l1, f+12, l2, b5, n, l, aE, 1)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	if br == 0 {
		goto c
	}
	w = aF + 8
	goto e
I:
	aE = g | 32
	goto l
D:
	aC = 0
	aD = (c + 7) & -8
	b4 = *D(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 8)))
	bp = Fn1307(m, l0, l1, f+12, l2, b4, n, l, g, aC)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	if bp == 0 {
		G = aC
		goto f
	}
	w = aD + 8
	goto e
n:
	switch r + -1 {
	case 0:
		goto ay
	case 1:
		goto az
	default:
	case 3:
		goto aA
	case 4:
		goto aB
	}
	b2 = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))))
	z = c + 4
	L = b2
g:
	if k == 117 {
		goto aC
	}
	aA = 16
aD:
	if k == 111 {
		goto aE
	}
	aB = aA
aF:
	bn = Fn1306(m, l0, l1, f+12, l2, L, aB, n, l, ay|64)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	if bn == 0 {
		goto c
	}
	q = b
	t = z
	goto d
A:
	ay = g | 32
	goto n
C:
	switch r + -1 {
	case 0:
		goto aG
	case 1:
		goto aH
	default:
	case 3:
		goto aI
	case 4:
		goto aJ
	}
	bX = j(*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))))
	y = c + 4
	K = bX
h:
	bl = Fn1306(m, l0, l1, f+12, l2, K, 10, n, l, g)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	if bl != 0 {
		q = b
		t = y
		goto d
	}
	goto c
aJ:
	bW = j(*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))))
	y = c + 4
	K = bW
	goto h
aI:
	ax = (c + 7) & -8
	bV = *J(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 8)))
	y = ax + 8
	K = bV
	goto h
aH:
	bU = j(*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))))
	y = c + 4
	K = bU
	goto h
aG:
	bT = j(*T(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
	y = c + 4
	K = bT
	goto h
aB:
	b1 = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))))
	z = c + 4
	L = b1
	goto g
aA:
	az = (c + 7) & -8
	b0 = *J(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 8)))
	z = az + 8
	L = b0
	goto g
az:
	bZ = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))))
	z = c + 4
	L = bZ
	goto g
ay:
	bY = j(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
	z = c + 4
	L = bY
	goto g
aC:
	aA = 10
	goto aD
aE:
	aB = 8
	goto aF
ab:
	V = l
	goto ac
ad:
	A = aI
	goto ae
af:
	X = o
	goto ag
aj:
	Y = Y + -1
	O = O + 1
	goto ah
ak:
	aO = aM
	goto al
am:
	C = W
	goto an
ao:
	aP = W - C
	goto ap
aq:
	aR = C + o
	goto ar
as:
	E = o
	goto at
p:
	aa = P
	ab = aS
aK:
	if -1 < aa {
		goto j
	}
	if Z|base.B2i32(ab < E) == 0 {
		goto j
	}
	bG = Fn1305(m, l0, l1, f+12, l2, 32)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto b
	}
	if bG == 0 {
		goto c
	}
	aT = 1
	aa = aa + aT
	ab = ab + aT
	goto aK
aw:
	bE = Fn1305(m, l0, l1, f+12, l2, 32)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	if bE == 0 {
		goto c
	}
	P = P + -1
	Q = Q + 1
	goto au
}
func Fn1305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var t, d, w, e, k, h, l, j, x, g, n, o, y, z, f, A i
	var q, C, r, s, c i
	t = l4
	d = 0
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if l1|w == d {
		c = d
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if u(k) < u(e) {
		c = d
		goto a
	}
	if l1 == 0 {
		f = e
		goto b
	}
	if e != k {
		f = e
		goto b
	}
	if 2147482623 < u(e) {
		c = d
		goto a
	}
	h = e + 1024
	*I(p.Add(a, u(l3))) = h
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if l != 0 {
		goto e
	}
	j = Fn3730(m, h, 522404, 851)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	*I(p.Add(a, u(l1))) = j
	if j == 0 {
		c = d
		goto a
	}
	g = *I(p.Add(a, u(l2)))
	if g == 0 {
		goto d
	}
	n = *I(p.Add(a, u(l0)))
	if n == 0 {
		c = d
		goto a
	}
	if g == 0 {
		goto d
	}
	base.MemoryCopy(m, j, n, g)
d:
	*I(p.Add(a, u(l0))) = 0
	f = g
b:
	A = *I(p.Add(a, u(l3)))
	if u(A) <= u(f) {
		c = 1
		goto a
	}
	q = *I(p.Add(a, u(l0)))
	if q != 0 {
		r = q
		goto f
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = C
f:
	s = 1
	*I(p.Add(a, u(l2))) = f + s
	*B(p.Add(a, base.MemoryEA(m, v(u(r+f)), 0, 1))) = b(t)
	c = s
a:
	return c
e:
	o = Fn3733(m, l, h, 522404, 862)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	if o == 0 {
		c = d
		goto a
	}
	*I(p.Add(a, u(l1))) = o
	z = *I(p.Add(a, u(l2)))
	f = z
	goto b
c:
	return 0
}
func Fn1306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var s, aa, d, D, e, g, h, E, f, ab, t, c, w, F, G, H i
	var x, ac, I, J, k, K, y, l, L, N, n, O, z, P, Q, ad i
	var ae, af, ag, A, R, ah, ai, T, aj, ak, U, o, V, W, X, al i
	var am, an, ao, ap, Y i
	var q, C, r, Z j
	s = 0
	aa = m.G0
	d = aa - 32
	m.G0 = d
	if l8&64 == s {
		goto d
	}
	q = l4
	e = 1
	g = 0
c:
	if s < l7 {
		goto e
	}
	h = 0
f:
	if l8&32 != 0 {
		goto g
	}
	E = 358457
h:
	C = base.I64_extend_i32_u(l5)
	r = q
	f = s
i:
	Z = base.I64_div_u_s(r, C)
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(E+base.I32_wrap_i64(r-Z*C))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d+f)), 0, 1))) = b(ab)
	t = f + 1
	if v(r) < v(C) {
		goto j
	}
	if u(f) < 25 {
		r = Z
		f = t
		goto i
	}
j:
	if t == 26 {
		goto k
	}
	c = t
l:
	w = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d+c)), 0, 1))) = b(w)
	if u(c) < u(h) {
		goto m
	}
	F = c
n:
	if l5 == 8 {
		goto o
	}
	G = 9359917
p:
	if l5 == 16 {
		goto q
	}
	H = G
r:
	if l8&8 != 0 {
		goto s
	}
	x = 9359917
t:
	ac = Fn9478(m, x)
	a = m.M
	I = l6 - (e ^ 1) - (F + ac)
	J = 0
	if J < I {
		goto u
	}
	k = J
v:
	K = l8 & 16
	if K != 0 {
		goto w
	}
	y = k
x:
	if l8&1 != 0 {
		goto y
	}
	l = y
z:
	L = h - c
	N = 0
	if N < L {
		goto A
	}
	n = N
B:
	if u(k) < u(n) {
		goto C
	}
	O = k
D:
	if K != 0 {
		goto E
	}
	z = n
F:
	P = l + 1
G:
	Q = P + -1
	if Q < 1 {
		goto H
	}
	ad = Fn1305(m, l0, l1, l2, l3, 32)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		P = Q
		goto G
	}
b:
	Y = 0
I:
	m.G0 = d + 32
	return Y
d:
	if !(-1 < l4) {
		q = 0 - l4
		e = 0
		g = 45
		goto c
	}
	if l8&2 != 0 {
		q = l4
		e = 0
		g = 43
		goto c
	}
	D = l8 & 4
	q = l4
	e = base.B2i32(D == 0)
	g = D << 3
	goto c
e:
	h = l7
	goto f
g:
	E = 905700
	goto h
k:
	c = f + 0
	goto l
m:
	F = h
	goto n
o:
	G = 1089314
	goto p
q:
	H = 40081
	goto r
s:
	x = H
	goto t
u:
	k = I
	goto v
w:
	y = w
	goto x
y:
	l = w - y
	goto z
A:
	n = L
	goto B
C:
	O = n
	goto D
E:
	z = O
	goto F
H:
	if e != 0 {
		goto J
	}
	af = Fn1305(m, l0, l1, l2, l3, g)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto b
	}
J:
	A = x
K:
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	if R == 0 {
		goto L
	}
	ah = Fn1305(m, l0, l1, l2, l3, R)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		A = A + 1
		goto K
	}
	goto b
a:
	return 0
L:
	if z == 0 {
		goto M
	}
	T = z + 1
N:
	aj = Fn1305(m, l0, l1, l2, l3, 48)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		goto b
	}
	U = T + -1
	if 1 < U {
		T = U
		goto N
	}
M:
	o = c
O:
	if 0 < o {
		goto P
	}
	V = l>>31&l + -1
Q:
	W = 1
	X = V + W
	if X == 0 {
		Y = W
		goto I
	}
	al = Fn1305(m, l0, l1, l2, l3, 32)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		V = X
		goto Q
	}
	goto b
P:
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(d+-1+o)), 0, 1))))
	ao = Fn1305(m, l0, l1, l2, l3, an)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		o = o + -1
		goto O
	}
	goto b
	goto b
}
func Fn1307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var a6, c, am, y, g, an, T, U, ao, V, h, ap, W, X, Y, aq i
	var Z, ar, aa, z, o, A, as, k, at, au, ab, ac, av, ad, aw, ae i
	var a7, C, q, af, ax, a8, ag, D, a9, ay, az, aA, aB, l, aC, ah i
	var r, E, aD, aE, aF, ba, F, s, aG, aH, G, t, ai, aI, bb, aj i
	var bc, H, I, aJ, aK, aL, ak, n, bd, be, aM, aN, aO, aP, bf, bg i
	var bh, w, J, aQ, aR, aS, aT, aU, bi, bj, bk, bl, K, bm, bn, bo i
	var aV, bp, bq, L, br, bs, bt, aW, aX, bu, bv, N, bw, bx, by, bz i
	var bA, bB, O, bC, bD, bE, aY, aZ, a0, bF, bG, a1, bH, bI, f i
	var j, e, al, P, Q, a2, a3, R, x, a4, a5 d
	_ = bH
	a6 = m.G0
	c = a6 - 96
	m.G0 = c
	am = base.F64_lt(l4, d(0))
	if am == 0 {
		goto q
	}
	y = 45
i:
	if am != 0 {
		goto r
	}
	j = l4
s:
	if base.F64_gt(j, d(0)) == 0 {
		goto t
	}
	if base.F64_eq(base.F64_mul(j, d(0.5)), j) != 0 {
		goto u
	}
t:
	if base.F64_eq(j, j) != 0 {
		e = j
		goto v
	}
u:
	e = d(0)
v:
	if l6 < 0 {
		goto w
	}
	g = l6
x:
	an = base.F64_eq(e, d(0))
	if an != 0 {
		goto j
	}
	if l8 != 2 {
		goto j
	}
	T = 1
	if base.F64_lt(e, d(0.0001)) != 0 {
		h = T
		goto d
	}
	if g != 0 {
		goto y
	}
	if base.F64_ge(e, d(10)) != 0 {
		h = T
		goto d
	}
y:
	if g == 0 {
		goto k
	}
	U = g
	al = d(1)
z:
	if U == 0 {
		goto A
	}
	U = U + -1
	al = base.F64_mul(al, d(10))
	goto z
q:
	if l7&2 != 0 {
		y = 43
		goto i
	}
	y = l7 << 3 & 32
	goto i
r:
	j = base.F64_neg(l4)
	goto s
w:
	g = 6
	goto x
b:
	m.G0 = c + 96
	return f
e:
	a1 = 0
	bH = Fn1305(m, l0, l1, l2, l3, a1)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	f = a1
	goto b
l:
	if base.F64_ge(R, d(4.294967296e+09)) != 0 {
		goto e
	}
	if an != 0 {
		goto B
	}
	as = y
C:
	if base.F64_ne(l4, d(0)) != 0 {
		goto D
	}
	k = y
E:
	at = base.I32_trunc_sat_f64_u(R)
	au = 9
	if o < au {
		goto F
	}
	ab = au
G:
	ac = ab
	x = d(1)
H:
	if ac == 0 {
		goto I
	}
	ac = ac + -1
	x = base.F64_mul(x, d(10))
	goto H
d:
	ap = 0
	if base.F64_ne(e, d(0)) != 0 {
		goto J
	}
	Y = ap
	a2 = e
K:
	if l8 != 2 {
		aa = g
		goto f
	}
	aq = 1
	if u(aq) < u(g) {
		goto L
	}
	Z = aq
M:
	if h != 0 {
		goto N
	}
	ar = Z + (Y ^ -1)
	if 0 <= ar {
		aa = ar
		goto f
	}
	goto e
j:
	ao = 0
	if l8 == 2 {
		goto O
	}
	V = l8
P:
	if l8 == 0 {
		z = ao
		R = e
		o = g
		A = V
		goto l
	}
	h = V
	goto d
k:
	h = 0
	goto d
A:
	if base.F64_ge(e, al) != 0 {
		h = T
		goto d
	}
	goto k
O:
	V = ao
	goto P
J:
	W = ap
	P = e
Q:
	if base.F64_lt(P, d(1)) != 0 {
		goto R
	}
	X = W
	Q = P
S:
	if base.F64_gt(Q, d(10)) == 0 {
		Y = X
		a2 = Q
		goto K
	}
	X = X + 1
	Q = base.F64_div(Q, d(10))
	goto S
R:
	W = W + -1
	P = base.F64_mul(P, d(10))
	goto Q
f:
	if h == 1 {
		goto T
	}
	a3 = e
U:
	z = Y
	R = a3
	o = aa
	A = h
	goto l
L:
	Z = g
	goto M
N:
	aa = Z + -1
	goto f
T:
	a3 = a2
	goto U
B:
	as = 63
	goto C
D:
	k = as
	goto E
F:
	ab = o
	goto G
I:
	a4 = base.F64_mul(base.F64_sub(R, base.F64_convert_i32_u(at)), x)
	av = base.I32_trunc_sat_f64_s(a4)
	a5 = d(0.5)
	ad = base.F64_ge(base.F64_sub(a4, base.F64_convert_i32_s(av)), a5) + av
	aw = base.I32_trunc_sat_f64_s(x)
	ae = base.F64_ge(base.F64_sub(x, base.F64_convert_i32_s(aw)), a5) + aw
	a7 = base.B2i32(u(ae) <= u(ad))
	C = a7 + at
	q = 0
V:
	af = 10
	ax = base.I32_div_u_s(C, af)
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(C-ax*af)), 1029312, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+64+q)), 0, 1))) = b(a8)
	ag = q + 1
	if u(C) < u(af) {
		goto W
	}
	if u(q) < 19 {
		C = ax
		q = ag
		goto V
	}
W:
	if ag == 20 {
		goto X
	}
	D = ag
Y:
	a9 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+64+D)), 0, 1))) = b(a9)
	ay = 1
	if o < ay {
		goto Z
	}
	az = ay
aa:
	if u(ae) <= u(ad) {
		goto ab
	}
	aA = 0
ac:
	aB = ad - aA
	l = ab
ad:
	aC = 0
	if aC < l {
		goto ae
	}
	ah = aC
af:
	r = 0
	E = aB
ag:
	if ah != r {
		goto ah
	}
	F = ah
	s = l
ai:
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+32+F)), 0, 1))) = b(aG)
	if A != 1 {
		H = aG
		goto m
	}
	aH = z >> 31
	G = 0
	t = z ^ aH - aH
aj:
	ai = 10
	aI = base.I32_div_u_s(t, ai)
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(t-aI*ai)), 1029312, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+G)), 0, 1))) = b(bb)
	aj = G + 1
	if u(t) < u(ai) {
		goto ak
	}
	if u(G) < 19 {
		G = aj
		t = aI
		goto aj
	}
ak:
	if 9 < u(t) {
		goto e
	}
	if aj != 1 {
		H = aj
		goto m
	}
	bc = 48
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(bc)
	H = 2
m:
	I = 0
	if A == 1 {
		goto al
	}
	aJ = I
am:
	aK = l5 - base.B2i32(k != I) - (D + s) - base.B2i32(I < s) + aJ
	aL = 0
	if aL < aK {
		goto an
	}
	ak = aL
ao:
	if l7&1 != 0 {
		goto ap
	}
	n = ak
aq:
	if l7&16 == 0 {
		w = n
		J = k
		goto n
	}
	if n < 1 {
		w = n
		J = k
		goto n
	}
	if k == 0 {
		aM = n
		goto ar
	}
	bd = Fn1305(m, l0, l1, l2, l3, k)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == 0 {
		goto c
	}
	aM = n + -1
ar:
	aN = aM + 1
as:
	aO = aN + -1
	if 1 <= aO {
		goto at
	}
	aP = 0
	w = aP
	J = aP
n:
	aQ = s - F
	aR = 0
	if aR < aQ {
		goto au
	}
	aS = aR
av:
	aT = w + 1
aw:
	aU = aT + -1
	if aU < 1 {
		goto ax
	}
	bi = Fn1305(m, l0, l1, l2, l3, 32)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 0 {
		goto c
	}
	aT = aU
	goto aw
X:
	D = q + 0
	goto Y
Z:
	az = o
	goto aa
ab:
	aA = ae
	goto ac
c:
	f = 0
	goto b
ae:
	ah = l
	goto af
g:
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(aF)), 1029312, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+32+r)), 0, 1))) = b(bh)
	r = r + 1
	E = aE
	goto ag
ah:
	aD = 10
	aE = base.I32_div_u_s(E, aD)
	aF = E - aE*aD
	if l8 != 2 {
		goto g
	}
	if r != 0 {
		goto g
	}
	if aF != 0 {
		goto g
	}
	ba = base.I32_div_u_s(E, i(10))
	if 1 < l {
		aB = ba
		l = l + -1
		goto ad
	}
	F = 0
	s = az + -1
	goto ai
al:
	aJ = -2 - H
	goto am
an:
	ak = aK
	goto ao
ap:
	n = I - ak
	goto aq
a:
	return 0
at:
	bf = Fn1305(m, l0, l1, l2, l3, 48)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf == 0 {
		goto c
	}
	aN = aO
	goto as
au:
	aS = aQ
	goto av
ax:
	if J == 0 {
		goto ay
	}
	bk = Fn1305(m, l0, l1, l2, l3, J)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk == 0 {
		goto c
	}
ay:
	K = D
az:
	if K < 1 {
		goto aA
	}
	bm = i(*S(p.Add(a, base.MemoryEA(m, v(u(c+63+K)), 0, 1))))
	bn = Fn1305(m, l0, l1, l2, l3, bm)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn == 0 {
		goto c
	}
	K = K + -1
	goto az
aA:
	if l7&8 != 0 {
		goto aB
	}
	if s <= 0 {
		goto o
	}
aB:
	aV = 0
	bp = Fn1305(m, l0, l1, l2, l3, 46)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp == 0 {
		f = aV
		goto b
	}
	L = F
aC:
	if L < 1 {
		goto o
	}
	br = i(*S(p.Add(a, base.MemoryEA(m, v(u(c+31+L)), 0, 1))))
	bs = Fn1305(m, l0, l1, l2, l3, br)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs != 0 {
		L = L + -1
		goto aC
	}
	f = aV
	goto b
o:
	aW = aS + 1
aD:
	aX = aW + -1
	if aX < 1 {
		goto aE
	}
	bu = Fn1305(m, l0, l1, l2, l3, 48)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu == 0 {
		goto c
	}
	aW = aX
	goto aD
aE:
	if A != 1 {
		goto p
	}
	N = 0
	bw = Fn1305(m, l0, l1, l2, l3, l7&32^101)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw == 0 {
		f = N
		goto b
	}
	if -1 < z {
		goto aF
	}
	by = Fn1305(m, l0, l1, l2, l3, 45)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by != 0 {
		goto h
	}
	f = N
	goto b
p:
	aY = w>>31&w + -1
aG:
	aZ = 1
	a0 = aY + aZ
	if a0 == 0 {
		f = aZ
		goto b
	}
	bF = Fn1305(m, l0, l1, l2, l3, 32)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF != 0 {
		aY = a0
		goto aG
	}
	goto c
h:
	O = H
aH:
	if O < 1 {
		goto p
	}
	bC = i(*S(p.Add(a, base.MemoryEA(m, v(u(c+-1+O)), 0, 1))))
	bD = Fn1305(m, l0, l1, l2, l3, bC)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD != 0 {
		O = O + -1
		goto aH
	}
	f = N
	goto b
aF:
	bA = Fn1305(m, l0, l1, l2, l3, 43)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA == 0 {
		f = N
		goto b
	}
	goto h
	goto h
}
func Fn1309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var h, a, j, k, d, l, c, e, f, g i
	h = m.G0
	a = h - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4))) = l1
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l0
	j = Fn1304(m, a+12, 0, a+8, a+4, a, l2, l3)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	d = *I(p.Add(b, v(u(a))+4))
	l = *I(p.Add(b, u(a)))
	m.G0 = a + 16
	c = -1
	if c < d {
		e = d
	} else {
		e = c
	}
	if l != 0 {
		f = c
	} else {
		f = e
	}
	if j != 0 {
		g = f
	} else {
		g = -1
	}
	return g
}
func Fn2425(m *base.Module, l0 int32) int32 {
	var a, b, c, d, e, f, g, h, j, k, l, n, o, q, r, s i
	var t, u i
	_, _, _, _, _, _, _, _, _ = a, c, e, g, j, l, o, r, t
	a = Fn2486(m, l0)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = Fn2497(m, l0)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = Fn2527(m, l0)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn2503(m, l0)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = Fn2491(m, l0)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn2509(m, l0)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn2521(m, l0)
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn2515(m, l0)
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn2478(m, l0)
	u = m.ExcPending
	if u == 0 {
		return 1
	}
a:
	return 0
}
func Fn2426(m *base.Module) int32 {
	b := m.M
	var c, d, a, e, f, g, h, j i
	_ = f
	c = Fn2456(m)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	a = c
b:
	if a == 0 {
		goto c
	}
	e = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 76, 1))))
	if e&8 != 0 {
		goto d
	}
	f = Fn2425(m, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
d:
	h = Fn2457(m, a)
	b = m.M
	j = m.ExcPending
	if j == 0 {
		a = h
		goto b
	}
a:
	return 0
c:
	return 1
}
func Fn2428(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, f, g, h, n, o, q, j, b, r, e, s, t, c, w, x i
	var y, z, k, A, d i
	_ = o
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	f = l + -1
	*I(p.Add(a, v(u(l0))+84)) = f
	g = 1
	if f != 0 {
		c = g
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+52))
	if h == 0 {
		c = g
		goto a
	}
	if l1 == 0 {
		j = h
		goto e
	}
	n = *I(p.Add(a, base.MemoryEA(m, 0, 17636768, 4)))
	o = Fn9562(m, n)
	a = m.M
	q = *I(p.Add(a, v(u(l0))+52))
	j = q
e:
	b = m.T0[j].(func(*base.Module, i) i)(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if l1 == 0 {
		goto f
	}
	e = 0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 17636768, 4)))
	t = Fn9564(m, s)
	a = m.M
	if base.B2i32(t == e) == 0 {
		d = e
		goto c
	}
	if b != 0 {
		c = b
		goto a
	}
	d = e
c:
	return d
d:
	d = 0
	goto c
a:
	w = Fn2434(m, l0, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w != 0 {
		d = c
		goto c
	}
	Fn2571(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	Fn2573(m, 522873, 79, 333207)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	k = 0
	Fn2574(m, 38, 106, k, k)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		goto d
	}
b:
	return 0
f:
	if b == 0 {
		goto d
	}
	c = b
	goto a
}
func Fn2434(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, h, j, l, f, n, o, q, r, s, t, g, b, c, w i
	var x, y, z, A, B, C i
	_, _, _ = h, n, A
	if l0 == 0 {
		goto c
	}
	d = 1
	e = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l0, i(80), 4))), base.Ui32(d)))
	if e != d {
		goto d
	}
	h = base.AtomicFence(m)
e:
	Fn2520(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2483(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if f == 0 {
		goto f
	}
	n = m.T0[f].(func(*base.Module, i) i)(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
f:
	if l0 == 0 {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	if q == 0 {
		goto b
	}
	if l1 == 0 {
		goto g
	}
	r = 0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 17636768, 4)))
	t = Fn4027(m, s)
	a = m.M
	if t == r {
		goto b
	}
g:
	g = 0
	*I(p.Add(a, v(u(l0))+112)) = g
	b = *I(p.Add(a, v(u(l0))+104))
	c = *I(p.Add(a, v(u(l0))+108))
	if c == g {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4))) = b
h:
	if b == 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = c
i:
	w = *I(p.Add(a, base.MemoryEA(m, 0, 17636776, 4)))
	if w != l0 {
		goto j
	}
	x = *I(p.Add(a, v(u(l0))+108))
	*I(p.Add(a, k[0])) = x
j:
	y = *I(p.Add(a, base.MemoryEA(m, 0, 17636780, 4)))
	if y != l0 {
		goto k
	}
	*I(p.Add(a, k[1])) = b
k:
	if l1 == 0 {
		goto b
	}
	z = *I(p.Add(a, k[2]))
	A = Fn4028(m, z)
	a = m.M
b:
	Fn3576(m, 10, l0, l0+88)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn3734(m, l0, 531486, 100)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	return 1
d:
	if 1 < e {
		goto c
	}
	goto e
a:
	return 0
}
func Fn2435(m *base.Module, l0 int32) int32 {
	var a, b i
	_ = a
	a = Fn2434(m, l0, 1)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return 1
}
func Fn2436(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, c, g, h, j, k, l, n, b i
	d = 0
	e = Fn2437(m, 1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		b = d
		goto b
	}
	c = Fn2438(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c == 0 {
		b = d
		goto b
	}
	h = 0
	j = *I(p.Add(a, base.MemoryEA(m, 0, 17636764, 4)))
	k = Fn4785(m, j, c, h)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		b = 1
		goto b
	}
	Fn3734(m, c, 531486, 148)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	b = 0
b:
	return b
a:
	return 0
}
func Fn2437(m *base.Module, l0 int32) int32 {
	b := m.M
	var e, c, d, f, a i
	e = *I(p.Add(b, base.MemoryEA(m, 0, 17636764, 4)))
	if e != 0 {
		a = 1
		goto a
	}
	c = 0
	if l0 == c {
		a = c
		goto a
	}
	d = Fn4780(m)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	*I(p.Add(b, k[3])) = d
	a = base.B2i32(d != 0)
a:
	return a
b:
	return 0
}
func Fn2438(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c i
	a = Fn3730(m, 4, 531486, 132)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	if a == 0 {
	} else {
		*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = l0
	}
	return a
}
func Fn2456(m *base.Module) int32 {
	a := m.M
	var f, g, h, j, l, c, n, d, o, q, r, b, s, t, u, e i
	_, _ = s, u
	f = Fn4030(m, 17636756, 755)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17636760, 4)))
	if h != 0 {
		goto c
	}
b:
	Fn2571(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 522091, 235, 58891)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 38, 524303, c, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
c:
	d = 0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 17636768, 4)))
	q = Fn9564(m, o)
	a = m.M
	if base.B2i32(q == d) == 0 {
		e = d
		goto d
	}
	r = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 17636784, 4)))
	if b == r {
		goto e
	}
	s = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(80), 4))), base.Ui32(i(1))))
e:
	t = *I(p.Add(a, k[2]))
	u = Fn9562(m, t)
	a = m.M
	e = b
d:
	return e
a:
	return 0
}
func Fn2457(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, c, h, d, j, l, b, n, o, q, r, s, e i
	_, _, _ = n, q, r
	if l0 != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn2573(m, 522091, 288, 56505)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 38, 786690, c, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 0
b:
	d = 0
	j = *I(p.Add(a, base.MemoryEA(m, 0, 17636768, 4)))
	l = Fn9564(m, j)
	a = m.M
	if base.B2i32(l == d) == 0 {
		e = d
		goto c
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	if b == 0 {
		goto d
	}
	n = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(80), 4))), base.Ui32(i(1))))
d:
	o = *I(p.Add(a, k[2]))
	q = Fn9562(m, o)
	a = m.M
	r = Fn2435(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = b
c:
	return e
a:
	return 0
}
func Fn2464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, D, e, E, F, G, H, J, K, L, N, O, r, f, j, P i
	var Q, s, R, l, b, S, T, t, U, V, W, X, Y, Z, aa, ab i
	var ac, ad, ae, d, g, w, x, y, z, h, n, af, ag, ah, ai, aj i
	var ak, A, al, am, an, ao, o, ap, B, aq, ar, c, as, at, C i
	_, _, _, _ = X, ah, aq, at
	q = 0
	D = m.G0
	e = D - 16
	m.G0 = e
	E = *I(p.Add(a, base.MemoryEA(m, 0, 17636768, 4)))
	F = Fn9564(m, E)
	a = m.M
	if base.B2i32(F == q) == 0 {
		C = q
		goto f
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	H = Fn2465(m, l0, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H == 0 {
		c = 0
		goto b
	}
	if G != 0 {
		goto c
	}
	K = Fn2436(m, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto c
	}
	N = *I(p.Add(a, u(l0)))
	Fn3453(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	r = 0
	*I(p.Add(a, u(l0))) = r
	c = r
b:
	as = *I(p.Add(a, k[2]))
	at = Fn9562(m, as)
	a = m.M
	C = c
f:
	m.G0 = e + 16
	return C
a:
	return 0
c:
	f = l3
	j = l4
g:
	if j == 0 {
		c = 1
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = P
	Q = *I(p.Add(a, u(l0)))
	s = Fn3458(m, Q, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if s != 0 {
		d = s
		goto d
	}
	l = 0
	b = Fn3730(m, 16, 529743, 106)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if b == 0 {
		c = l
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 1
	T = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(b))) = T
	t = Fn4780(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+4)) = t
	if t != 0 {
		goto h
	}
	Fn3734(m, b, 529743, 113)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	c = l
	goto b
d:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if g != 0 {
		goto i
	}
j:
	ai = *I(p.Add(a, v(u(d))+4))
	aj = Fn4792(m, ai, l2)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto k
	}
	c = 0
	goto b
h:
	*I(p.Add(a, v(u(b))+8)) = 0
	W = *I(p.Add(a, u(l0)))
	X = Fn3455(m, W, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *I(p.Add(a, u(l0)))
	aa = Fn3458(m, Z, e)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == b {
		d = b
		goto d
	}
	ac = *I(p.Add(a, v(u(b))+4))
	Fn4778(m, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn3734(m, b, 529743, 120)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	c = l
	goto b
i:
	w = 0
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if w < x {
		goto l
	}
	y = w
m:
	z = 0
	h = z
	n = z
n:
	if y == h {
		goto o
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af+n)), 0, 4)))
	if ag != l2 {
		goto p
	}
	ah = Fn4787(m, g, h)
	a = m.M
o:
	goto j
l:
	y = x
	goto m
p:
	h = h + 1
	n = n + 4
	goto n
k:
	A = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = A
	if l5 == A {
		goto e
	}
	al = Fn2427(m, l2)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		goto q
	}
	Fn2571(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn2573(m, 529743, 135, 225982)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	o = 0
	Fn2574(m, 38, 109, o, o)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	c = o
	goto b
e:
	f = f + 4
	j = j + -1
	goto g
q:
	B = *I(p.Add(a, v(u(d))+8))
	if B == 0 {
		goto r
	}
	aq = Fn2428(m, B, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
r:
	*I(p.Add(a, v(u(d))+12)) = 1
	*I(p.Add(a, v(u(d))+8)) = l2
	goto e
}
func Fn2465(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, d, a, f, c i
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if e != 0 {
		c = 1
		goto a
	}
	d = 0
	if l1 == d {
		c = d
		goto a
	}
	a = Fn3451(m, 758, 759)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if a == 0 {
		goto c
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4))) = 763
	*I(p.Add(b, v(u(a))+20)) = 762
	*I(p.Add(b, v(u(a))+12)) = 760
	*I(p.Add(b, v(u(a))+16)) = 761
c:
	if a == 0 {
		c = d
		goto a
	}
	*I(p.Add(b, u(l0))) = a
	c = 1
a:
	return c
b:
	return 0
}
func Fn2478(m *base.Module, l0 int32) int32 {
	b := m.M
	var g, a, d, e, f, h, j, k, l, c i
	g = m.G0
	a = g - 16
	m.G0 = a
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if d != 0 {
		goto b
	}
	c = 1
a:
	m.G0 = a + 16
	return c
b:
	e = 0
	f = m.T0[d].(func(*base.Module, i, i, i, i) i)(m, l0, e, a+12, e)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	if f < 1 {
		c = 1
		goto a
	}
	j = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4)))
	k = Fn2464(m, 17636796, 767, l0, j, f, 0)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		c = k
		goto a
	}
c:
	return 0
}
func Fn2486(m *base.Module, l0 int32) int32 {
	b := m.M
	var g, a, d, e, f, h, j, k, l, c i
	g = m.G0
	a = g - 16
	m.G0 = a
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if d != 0 {
		goto b
	}
	c = 1
a:
	m.G0 = a + 16
	return c
b:
	e = 0
	f = m.T0[d].(func(*base.Module, i, i, i, i) i)(m, l0, e, a+12, e)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	if f < 1 {
		c = 1
		goto a
	}
	j = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4)))
	k = Fn2464(m, 17636800, 769, l0, j, f, 0)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		c = k
		goto a
	}
c:
	return 0
}
func Fn2491(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if b != 0 {
		c = Fn2464(m, 17636804, 770, l0, 9475184, 1, 0)
		a = m.M
		d = m.ExcPending
		if d != 0 {
			return 0
		}
		return c
	}
	return 1
}
func Fn2497(m *base.Module, l0 int32) int32 {
	b := m.M
	var g, a, d, e, f, h, j, k, l, c i
	g = m.G0
	a = g - 16
	m.G0 = a
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if d != 0 {
		goto b
	}
	c = 1
a:
	m.G0 = a + 16
	return c
b:
	e = 0
	f = m.T0[d].(func(*base.Module, i, i, i, i) i)(m, l0, e, a+12, e)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	if f < 1 {
		c = 1
		goto a
	}
	j = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4)))
	k = Fn2464(m, 17636808, 771, l0, j, f, 0)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		c = k
		goto a
	}
c:
	return 0
}
func Fn2503(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b != 0 {
		c = Fn2464(m, 17636812, 772, l0, 9475188, 1, 0)
		a = m.M
		d = m.ExcPending
		if d != 0 {
			return 0
		}
		return c
	}
	return 1
}
func Fn2509(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if b != 0 {
		c = Fn2464(m, 17636816, 773, l0, 9475192, 1, 0)
		a = m.M
		d = m.ExcPending
		if d != 0 {
			return 0
		}
		return c
	}
	return 1
}
func Fn2515(m *base.Module, l0 int32) int32 {
	b := m.M
	var g, a, d, e, f, h, j, k, l, c i
	g = m.G0
	a = g - 16
	m.G0 = a
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if d != 0 {
		goto b
	}
	c = 1
a:
	m.G0 = a + 16
	return c
b:
	e = 0
	f = m.T0[d].(func(*base.Module, i, i, i, i) i)(m, l0, e, a+12, e)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	if f < 1 {
		c = 1
		goto a
	}
	j = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4)))
	k = Fn2464(m, 17636820, 774, l0, j, f, 0)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		c = k
		goto a
	}
c:
	return 0
}
func Fn2521(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if b != 0 {
		c = Fn2464(m, 17636824, 775, l0, 9475196, 1, 0)
		a = m.M
		d = m.ExcPending
		if d != 0 {
			return 0
		}
		return c
	}
	return 1
}
func Fn2527(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b != 0 {
		c = Fn2464(m, 17636828, 776, l0, 9475200, 1, 0)
		a = m.M
		d = m.ExcPending
		if d != 0 {
			return 0
		}
		return c
	}
	return 1
}
func Fn2550(m *base.Module) int32 {
	a := m.M
	var e, f, l, n, o, c, q, r, s, t, w, g, x, y, d, z i
	var A, B, h, C, D, E, F, G, H, J, K, L, j, b i
	_, _, _ = B, J, K
	e = 0
	f = m.G4
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	n = Fn3692(m, 262144, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		b = e
		goto b
	}
	c = 0
	q = Fn4030(m, 17637120, 784)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		b = c
		goto b
	}
	s = 0
	t = *I(p.Add(a, base.MemoryEA(m, 0, 17637124, 4)))
	if t == s {
		b = c
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, 17636836, 0, 4)))
	g = Fn9536(m, w)
	a = m.M
	switch g + 1 {
	case 0:
		b = c
		goto b
	case 1:
		goto c
	default:
		j = g
	}
d:
	*I(p.Add(a, u(f))) = l
	b = j
b:
	return b
a:
	return 0
c:
	x = *I(p.Add(a, k[4]))
	y = Fn9568(m, x, -1)
	a = m.M
	if base.B2i32(y == 0) == 0 {
		b = c
		goto b
	}
	d = Fn2581(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if d == 0 {
		A = *I(p.Add(a, k[4]))
		B = Fn9568(m, A, 0)
		a = m.M
		return 0
	}
	h = 0
	C = Fn3725(m, h, h, 785)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto e
	}
	E = *I(p.Add(a, k[4]))
	F = Fn9568(m, E, d)
	a = m.M
	if F == 0 {
		goto f
	}
e:
	Fn2533(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, k[4]))
	J = Fn9568(m, H, 0)
	a = m.M
	return 0
f:
	K = Fn3692(m, 2, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	j = d
	goto d
}
func Fn2571(m *base.Module) {
	a := m.M
	var d, n, o, e, q, r, f, j, s, k, t, g, l, c, h, w i
	var x, y, z i
	d = Fn2550(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 576, 4)))
	e = base.I32_rem_s(o+1, i(16))
	*I(p.Add(a, v(u(d))+576)) = e
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 580, 4)))
	if e != q {
		goto c
	}
	r = base.I32_rem_s(base.I32_extend8_s(e+1), i(16))
	*I(p.Add(a, v(u(d))+580)) = r
c:
	f = d + e<<2
	j = f + 192
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 320, 1))))
	if s&1 == 0 {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if k == 0 {
		goto e
	}
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(t)
	l = 1
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(f+320)), 0, 4))) = l
e:
	c = d + e<<2
	h = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 448, 4))) = -1
	w = *I(p.Add(a, v(u(c))+384))
	Fn3734(m, w, 339693, 92)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+384)) = 0
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 512, 4)))
	Fn3734(m, y, 339693, 94)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+512)) = 0
b:
	return
a:
	return
d:
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = g
	*I(p.Add(a, v(u(f))+256)) = g
	l = g
	goto f
}
func Fn2573(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, n, f, g, o, q, h, r, s, j, c, t, w, d, x, y i
	var k, z, A, l, e, C, D i
	_, _ = w, D
	b = Fn2550(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 576, 4)))
	g = b + f<<2
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 384, 4)))
	Fn3734(m, o, 339693, 56)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = g + 384
	if l0 == 0 {
		goto d
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if r != 0 {
		goto e
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 0
c:
	d = b + f<<2
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 448, 4))) = l1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 512, 4)))
	Fn3734(m, x, 339693, 66)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = d + 512
	if l2 == 0 {
		goto f
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if z != 0 {
		goto g
	}
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = 0
	return
b:
	return
a:
	return
e:
	s = Fn9478(m, l0)
	a = m.M
	j = 0
	c = Fn3730(m, s+1, j, j)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = c
	if c == 0 {
		goto c
	}
	w = Fn9465(m, c, l0)
	a = m.M
	goto c
g:
	A = Fn9478(m, l2)
	a = m.M
	l = 0
	e = Fn3730(m, A+1, l, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = e
	if e == 0 {
		goto b
	}
	D = Fn9465(m, e, l2)
	a = m.M
	goto b
	goto b
}
func Fn2574(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var c, a, d i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l3
	Fn2575(m, l0, l1, l2, l3)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn2575(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, R, g, h, S, e, j, k, y, l, T, z, A, n, d, C i
	var U, D, o, V, q, E, r, W, X, F, s, G, H, J, K, Y i
	var f, L, Z, N, aa, t, O, w, P, x, ab, ac, ad, Q i
	c = Fn2550(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	if l2 != 0 {
		goto c
	}
	g = 0
	H = g
	J = g
	K = g
d:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 576, 4)))
	f = c + Y<<2
	L = f + 192
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 320, 1))))
	if Z&1 == 0 {
		goto e
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if N == 0 {
		goto f
	}
	aa = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))) = b(aa)
	O = 1
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(f+320)), 0, 4))) = O
f:
	w = *I(p.Add(a, v(u(c))+576))
	if l0 != 2 {
		goto h
	}
	P = l1 | -2147483648
i:
	x = c + w<<2
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 128, 4))) = P
	if l2 == 0 {
		goto b
	}
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 320, 1))))
	if ab&1 == 0 {
		goto j
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(c+w<<2)), 192, 4)))
	Fn3734(m, ac, 339693, 79)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(x+320)), 0, 4))) = H
	Q = c + w<<2
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 256, 4))) = J
	*I(p.Add(a, v(u(Q))+192)) = K
b:
	return
a:
	return
c:
	h = 0
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 576, 4)))
	e = c + S<<2
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 320, 4))) = h
	j = *I(p.Add(a, v(u(e))+192))
	*I(p.Add(a, v(u(e))+192)) = h
	k = *I(p.Add(a, v(u(e))+256))
	if 1023 < u(k) {
		n = k
		d = j
		goto k
	}
	y = 1024
	l = Fn3733(m, j, y, 523741, 84)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if l != 0 {
		goto l
	}
	z = k
m:
	if l != 0 {
		goto n
	}
	A = j
o:
	n = z
	d = A
k:
	if d == 0 {
		q = h
		goto p
	}
	C = Fn1309(m, d, n, l2, l3)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	D = 0
	if D < C {
		goto q
	}
	o = D
r:
	V = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d+o)), 0, 1))) = b(V)
	q = o
p:
	E = q + 1
	r = Fn3733(m, d, E, 523741, 103)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if r == 0 {
		F = n
		s = d
		goto s
	}
	X = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(r+q)), 0, 1))) = b(X)
	F = E
	s = r
s:
	if s != 0 {
		goto t
	}
	G = 0
u:
	H = G
	J = F
	K = s
	goto d
l:
	z = y
	goto m
n:
	A = l
	goto o
q:
	o = C
	goto r
t:
	G = 3
	goto u
e:
	t = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = t
	*I(p.Add(a, v(u(f))+256)) = t
	O = t
	goto g
h:
	P = l0<<23&2139095040 | l1&8388607
	goto i
}
func Fn2581(m *base.Module) int32 {
	var a, b, c i
	a = 0
	b = Fn3731(m, 584, a, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn3451(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, c, g, d, e, h, j i
	b = Fn3731(m, 60, 527741, 67)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	c = Fn3731(m, 64, 527741, 69)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = c
	if c == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = 256
	*J(p.Add(a, v(u(b))+40)) = 2199023255560
	*J(p.Add(a, v(u(b))+28)) = 68719476744
	if l0 != 0 {
		goto d
	}
	d = 1031
e:
	*I(p.Add(a, v(u(b))+8)) = d
	if l1 != 0 {
		goto f
	}
	e = 1032
g:
	*I(p.Add(a, v(u(b))+4)) = e
	return b
b:
	return 0
a:
	return 0
c:
	Fn3734(m, 0, 527741, 81)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn3734(m, b, 527741, 82)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
d:
	d = l0
	goto e
f:
	e = l1
	goto g
}
func Fn3455(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, d, F, G, o, H, b, h, q, r, J, j, K, L, s, k i
	var N, t, w, O, x, y, z, A, B, e, f, l, P, Q, R, S i
	var C, T, n, c, U, V, D, W, X, Y, g i
	E = m.G0
	d = E - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))) = 0
	F = *I(p.Add(a, v(u(l0))+44))
	G = *I(p.Add(a, v(u(l0))+52))
	o = *I(p.Add(a, v(u(l0))+28))
	H = base.I32_div_u_s(G<<8, o)
	if u(H) < u(F) {
		goto c
	}
	b = *I(p.Add(a, v(u(l0))+32))
	h = *I(p.Add(a, v(u(l0))+36))
	q = h + 1
	r = *I(p.Add(a, v(u(l0))+40))
	if u(q) < u(r) {
		t = o
		w = q
		goto d
	}
	J = *I(p.Add(a, u(l0)))
	j = Fn3733(m, J, b<<3, 527741, 265)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if j != 0 {
		goto e
	}
	L = *I(p.Add(a, v(u(l0))+56))
	*I(p.Add(a, v(u(l0))+56)) = L + 1
	g = 0
b:
	m.G0 = d + 16
	return g
c:
	C = Fn3456(m, l0, l1, d+12)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if n != 0 {
		goto f
	}
	c = Fn3730(m, 12, 527741, 130)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if c != 0 {
		goto g
	}
	V = *I(p.Add(a, v(u(l0))+56))
	*I(p.Add(a, v(u(l0))+56)) = V + 1
	g = 0
	goto b
d:
	*I(p.Add(a, v(u(l0))+36)) = w
	*I(p.Add(a, v(u(l0))+28)) = t + 1
	O = *I(p.Add(a, u(l0)))
	x = 2
	y = O + h<<(uint(x)%32)
	z = y + r<<(uint(x)%32)
	A = 0
	B = y
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = A
	e = B
i:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if f == 0 {
		goto c
	}
	l = f + 4
	P = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	Q = base.I32_rem_u_s(P, b)
	if Q == h {
		e = l
		goto i
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, u(e))) = R
	S = *I(p.Add(a, u(z)))
	*I(p.Add(a, u(l))) = S
	A = f
	B = e
	goto h
e:
	*I(p.Add(a, u(l0))) = j
	s = 0
	k = b << 2
	if k == s {
		goto j
	}
	base.MemoryFill(m, j+k, i(0), k)
j:
	*I(p.Add(a, v(u(l0))+32)) = b << 1
	*I(p.Add(a, v(u(l0))+40)) = b
	N = *I(p.Add(a, v(u(l0))+28))
	t = N
	w = s
	goto d
a:
	return 0
f:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, u(n))) = l1
	g = Y
	goto b
g:
	D = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = D
	*I(p.Add(a, u(c))) = l1
	W = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = W
	*I(p.Add(a, u(C))) = c
	X = *I(p.Add(a, v(u(l0))+52))
	*I(p.Add(a, v(u(l0))+52)) = X + 1
	g = D
	goto b
}
func Fn3568(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, e, h, b, d, j, k, c i
	if u(l1) < 18 {
		goto d
	}
	Fn2571(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn2573(m, 531843, 37, 318941)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 15, 524550, e, e)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 0
d:
	b = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if d == b {
		c = b
		goto b
	}
	if l2 == 0 {
		goto e
	}
	j = Fn9558(m, d)
	a = m.M
	if j == 0 {
		goto c
	}
	c = b
b:
	return c
a:
	return 0
c:
	c = l0 + l1<<2 + 4
	goto b
e:
	k = Fn9564(m, d)
	a = m.M
	if base.B2i32(k == 0) == 0 {
		c = b
		goto b
	}
	goto c
	goto c
}
func Fn3576(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, f, F, k, G, l, H, w, x, K, b, y, L, n, c, g i
	var o, q, N, O, P, h, d, Q, R, S, z, A, j, r, e, T i
	var B, C, s, D, U, V, W, t, X, Y, Z, aa, ab, ac, ad, ae i
	_ = R
	E = m.G0
	f = E - 80
	m.G0 = f
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	k = Fn3500(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	l = Fn3568(m, k, l0, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	w = 0
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if x != 0 {
		goto h
	}
	b = -1
i:
	if b < 1 {
		d = w
		goto d
	}
	if u(b) < 10 {
		n = f
		goto j
	}
	y = Fn3730(m, b<<3, 531843, 388)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if y == 0 {
		d = w
		goto d
	}
	n = y
j:
	c = 0
	g = n
k:
	if b != c {
		goto l
	}
	d = n
d:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	R = Fn9562(m, Q)
	a = m.M
	if d == 0 {
		goto e
	}
	Fn9451(m, d, b, 8, 1051)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	z = 0
	if z < b {
		goto m
	}
	A = z
n:
	j = d
	r = A
o:
	if r == 0 {
		goto e
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if e == 0 {
		goto f
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if T == 0 {
		goto f
	}
	B = j + 4
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	s = 0
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if D == s {
		t = s
		goto g
	}
	U = Fn4797(m, D)
	a = m.M
	if U <= C {
		t = s
		goto g
	}
	V = *I(p.Add(a, v(u(l2))+4))
	W = Fn4798(m, V, C)
	a = m.M
	t = W
g:
	X = *I(p.Add(a, u(B)))
	Y = *I(p.Add(a, u(e)))
	Z = *I(p.Add(a, v(u(e))+4))
	aa = *I(p.Add(a, v(u(e))+16))
	m.T0[aa].(func(*base.Module, i, i, i, i, i, i))(m, l1, t, l2, X, Y, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
f:
	j = j + 8
	r = r + -1
	goto o
b:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	Fn4778(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		*J(p.Add(a, u(l2))) = 0
		m.G0 = f + 80
		return
	}
a:
	return
h:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	b = K
	goto i
l:
	o = *I(p.Add(a, u(l)))
	q = 0
	if o == q {
		h = q
		goto c
	}
	if c < 0 {
		h = q
		goto c
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if N <= c {
		h = 0
		goto c
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+c<<2)), 0, 4)))
	h = P
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(g+4)), 0, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = h
	c = c + 1
	g = g + 8
	goto k
e:
	if d == f {
		goto b
	}
	Fn3734(m, d, 531843, 411)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
m:
	A = b
	goto n
}
func Fn3692(m *base.Module, l0 int64, l1 int32) int32 {
	a := m.M
	var f, H, c, K, L, N, e, O, g, P, Q, R, S, h, T, U i
	var W, l, X, Y, Z, aa, ab, ac, ad, ae, n, af, ag, ah, ai, o i
	var aj, ak, al, am, q, an, ao, ap, aq, r, ar, as, at, au, s, av i
	var aw, ax, ay, t, az, aA, aB, aC, w, aD, aE, aF, aG, x, aH, aI i
	var aJ, aK, y, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, z, aW i
	var aX, aY, aZ, a0, a1, a2, a3, a4, A, C, a5, a6, a7, a8, D, a9 i
	var ba, bb, bc, E, bd, be, bf, bg, F, bh, bi, bj, bk, G, bl, bm i
	var bn, bo, bp, bq, br, bs, b i
	var bt, bu, d, bv j
	_, _, _, _ = a4, bp, br, bs
	f = 0
	H = m.G0
	c = H - 16
	m.G0 = c
	K = i(*B(p.Add(a, base.MemoryEA(m, 0, 17638220, 1))))
	if K == f {
		goto f
	}
	if l0&262144 != 0 {
		b = f
		goto a
	}
	Fn2571(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	Fn2573(m, 522898, 513, 253181)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	e = 0
	Fn2574(m, 15, 786693, e, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	b = e
a:
	m.G0 = c + 16
	return b
f:
	bt = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, i(17638248), i(0), 8)))))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = bt
	bu = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	if bu&l0 == l0 {
		b = 1
		goto a
	}
	g = 0
	P = Fn4030(m, 17638256, 1093)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if P == 0 {
		b = g
		goto a
	}
	R = 0
	S = *I(p.Add(a, base.MemoryEA(m, 0, 17638260, 4)))
	if S == R {
		b = g
		goto a
	}
	if l0&262144 != 0 {
		b = 1
		goto a
	}
	if l0&524288 == 0 {
		goto g
	}
	h = 0
	T = Fn4030(m, 17638264, 1094)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if T == 0 {
		b = h
		goto a
	}
	W = *I(p.Add(a, base.MemoryEA(m, 0, 17638268, 4)))
	if W != 0 {
		goto d
	}
	b = h
	goto a
b:
	return 0
d:
	ab = Fn4030(m, 17638272, 1096)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if ab == 0 {
		goto c
	}
	ad = 0
	ae = i(*B(p.Add(a, base.MemoryEA(m, 0, 17638276, 1))))
	if ae&1 == ad {
		goto c
	}
	if l0&1 == 0 {
		goto h
	}
	n = 0
	af = Fn4030(m, 17638280, 1097)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if af == 0 {
		b = n
		goto a
	}
	ah = 0
	ai = *I(p.Add(a, base.MemoryEA(m, 0, 17638284, 4)))
	if ai == ah {
		b = n
		goto a
	}
h:
	if l0&2 == 0 {
		goto i
	}
	o = 0
	aj = Fn4030(m, 17638280, 1098)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	if aj == 0 {
		b = o
		goto a
	}
	al = 0
	am = *I(p.Add(a, base.MemoryEA(m, 0, 17638284, 4)))
	if am == al {
		b = o
		goto a
	}
i:
	if l0&1048576 == 0 {
		goto j
	}
	q = 0
	an = Fn4030(m, 17638288, 1099)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if an == 0 {
		b = q
		goto a
	}
	ap = 0
	aq = i(*B(p.Add(a, base.MemoryEA(m, 0, 17638292, 1))))
	if aq&1 == ap {
		b = q
		goto a
	}
j:
	if l0&2097152 == 0 {
		goto k
	}
	r = 0
	ar = Fn4030(m, 17638288, 1100)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	if ar == 0 {
		b = r
		goto a
	}
	at = 0
	au = i(*B(p.Add(a, base.MemoryEA(m, 0, 17638292, 1))))
	if au&1 == at {
		b = r
		goto a
	}
k:
	if l0&16 == 0 {
		goto l
	}
	s = 0
	av = Fn4030(m, 17638296, 1101)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	if av == 0 {
		b = s
		goto a
	}
	ax = 0
	ay = i(*B(p.Add(a, base.MemoryEA(m, 0, 17638300, 1))))
	if ay&1 == ax {
		b = s
		goto a
	}
l:
	if l0&4 == 0 {
		goto m
	}
	t = 0
	az = Fn4030(m, 17638296, 1102)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if az == 0 {
		b = t
		goto a
	}
	aB = 0
	aC = i(*B(p.Add(a, base.MemoryEA(m, 0, 17638300, 1))))
	if aC&1 == aB {
		b = t
		goto a
	}
m:
	if l0&32 == 0 {
		goto n
	}
	w = 0
	aD = Fn4030(m, 17638304, 1103)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	if aD == 0 {
		b = w
		goto a
	}
	aF = 0
	aG = i(*B(p.Add(a, base.MemoryEA(m, 0, 17638308, 1))))
	if aG&1 == aF {
		b = w
		goto a
	}
n:
	if l0&8 == 0 {
		goto o
	}
	x = 0
	aH = Fn4030(m, 17638304, 1104)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	if aH == 0 {
		b = x
		goto a
	}
	aJ = 0
	aK = i(*B(p.Add(a, base.MemoryEA(m, 0, 17638308, 1))))
	if aK&1 == aJ {
		b = x
		goto a
	}
o:
	if l0&131072 != 0 {
	}
	if l0&128 == 0 {
		goto p
	}
	y = 0
	aL = Fn4030(m, 17638312, 1105)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	if aL == 0 {
		b = y
		goto a
	}
	aN = 0
	aO = *I(p.Add(a, base.MemoryEA(m, 0, 17638316, 4)))
	if aO == aN {
		b = y
		goto a
	}
p:
	if l0&64 == 0 {
		d = l0
		goto e
	}
	aP = *I(p.Add(a, base.MemoryEA(m, 17638236, 0, 4)))
	aQ = Fn9536(m, aP)
	a = m.M
	if aQ == 0 {
		goto q
	}
	d = l0 & -262209
e:
	if l0&256 == 0 {
		goto r
	}
	C = 0
	a5 = Fn4030(m, 17638324, 1108)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	if a5 == 0 {
		b = C
		goto a
	}
	a7 = 0
	a8 = *I(p.Add(a, base.MemoryEA(m, 0, 17638328, 4)))
	if a8 == a7 {
		b = C
		goto a
	}
r:
	if l0&2048 == 0 {
		goto s
	}
	D = 0
	a9 = Fn4030(m, 17638332, 1109)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	if a9 == 0 {
		b = D
		goto a
	}
	bb = 0
	bc = i(*B(p.Add(a, base.MemoryEA(m, 0, 17638336, 1))))
	if bc&1 == bb {
		b = D
		goto a
	}
s:
	if l0&512 == 0 {
		goto t
	}
	E = 0
	bd = Fn4030(m, 17638340, 1110)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	if bd == 0 {
		b = E
		goto a
	}
	bf = 0
	bg = i(*B(p.Add(a, base.MemoryEA(m, 0, 17638344, 1))))
	if bg&1 == bf {
		b = E
		goto a
	}
t:
	if l0&1024 == 0 {
		goto u
	}
	F = 0
	bh = Fn4030(m, 17638348, 1111)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	if bh == 0 {
		b = F
		goto a
	}
	bj = 0
	bk = i(*B(p.Add(a, base.MemoryEA(m, 0, 17638352, 1))))
	if bk&1 == bj {
		b = F
		goto a
	}
u:
	if l0&16384 == 0 {
		goto v
	}
	G = 0
	bl = Fn4030(m, 17638356, 1112)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	if bl == 0 {
		b = G
		goto a
	}
	bn = 0
	bo = i(*B(p.Add(a, base.MemoryEA(m, 0, 17638360, 1))))
	if bo&1 == bn {
		b = G
		goto a
	}
v:
	if l0&65024 == 0 {
		goto w
	}
	bp = Fn2426(m)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
w:
	br = 0
	bs = *I(p.Add(a, k[5]))
	bv = j(base.AtomicRmwOrU64(V(p.Add(a, base.AtomicEA(m, i(17638248), i(0), 8))), base.Ui64(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = bv | d
	b = 1
	goto a
g:
	l = 0
	X = Fn4030(m, 17638264, 1095)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if X == 0 {
		b = l
		goto a
	}
	Z = 0
	aa = *I(p.Add(a, base.MemoryEA(m, 0, 17638268, 4)))
	if aa == Z {
		b = l
		goto a
	}
	goto d
c:
	b = 0
	goto a
q:
	aR = *I(p.Add(a, k[6]))
	aS = Fn9568(m, aR, -1)
	a = m.M
	if base.B2i32(aS == 0) == 0 {
		goto c
	}
	if l1 != 0 {
		goto x
	}
	aT = Fn4030(m, 17638312, 1106)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	if aT == 0 {
		b = 0
		goto a
	}
	aV = *I(p.Add(a, base.MemoryEA(m, 0, 17638316, 4)))
	A = aV
y:
	if A < 1 {
		b = 0
		goto a
	}
	d = l0
	goto e
x:
	z = 0
	aW = *I(p.Add(a, k[7]))
	aX = Fn9564(m, aW)
	a = m.M
	if base.B2i32(aX == z) == 0 {
		b = z
		goto a
	}
	aY = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 17638320, 4))) = l1
	aZ = Fn4030(m, 17638312, 1107)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	a1 = 0
	*I(p.Add(a, k[8])) = a1
	a2 = *I(p.Add(a, k[9]))
	a3 = *I(p.Add(a, k[7]))
	a4 = Fn9562(m, a3)
	a = m.M
	if aZ == 0 {
		b = aY
		goto a
	}
	A = a2
	goto y
}
func Fn3723(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, b, g, h, j, l, d, n, o, q, r, s, t, w, x i
	var y, z, A, B, C, e i
	_, _, _ = x, z, C
	f = *I(p.Add(a, base.MemoryEA(m, 14759148, 0, 4)))
	c = Fn9536(m, f)
	a = m.M
	if l0 == 0 {
		goto d
	}
	if c != 0 {
		e = c
		goto b
	}
	b = Fn3731(m, 4, 530600, 101)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b == 0 {
		e = 0
		goto b
	}
	h = *I(p.Add(a, k[10]))
	j = Fn9568(m, h, b)
	a = m.M
	if j == 0 {
		goto e
	}
	Fn3734(m, b, 530600, 105)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
b:
	return e
d:
	if l1 != 0 {
		e = c
		goto b
	}
	B = *I(p.Add(a, k[10]))
	C = Fn9568(m, B, 0)
	a = m.M
	e = c
	goto b
a:
	return 0
e:
	d = Fn3719(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	q = Fn9564(m, o)
	a = m.M
	if base.B2i32(q == 0) == 0 {
		goto c
	}
	r = *I(p.Add(a, u(d)))
	s = Fn4792(m, r, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(d))+4))
	x = Fn9562(m, w)
	a = m.M
	if s != 0 {
		return b
	}
c:
	y = *I(p.Add(a, k[10]))
	z = Fn9568(m, y, 0)
	a = m.M
	Fn3734(m, b, 530600, 112)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return 0
}
func Fn3725(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, f, b, g, h, e i
	c = 0
	d = Fn3723(m, 1, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if d == 0 {
		e = c
		goto b
	}
	b = Fn3730(m, 16, 530600, 426)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b == 0 {
		e = c
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = h
	*I(p.Add(a, v(u(b))+4)) = l1
	*I(p.Add(a, v(u(b))+8)) = l2
	*I(p.Add(a, u(b))) = l0
	*I(p.Add(a, u(d))) = b
	e = 1
b:
	return e
a:
	return 0
}
func Fn3730(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, e, f, n, o, q, r, s, d, g, t, h, u, j, v, c i
	l = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 14759152, 4)))
	if e == 1117 {
		goto c
	}
	f = m.T0[e].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l0 == 0 {
		c = f
		goto b
	}
	d = f
d:
	if d != 0 {
		c = d
		goto b
	}
	if l1 != 0 {
		goto e
	}
	g = 0
	if l2 == g {
		c = g
		goto b
	}
e:
	Fn2571(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = 0
	Fn2573(m, l1, l2, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 15, 786688, j, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = h
b:
	return c
c:
	if l0 == 0 {
		c = l
		goto b
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, 0, 17638384, 1))))
	if o != 0 {
		goto f
	}
	q = 1
	*B(p.Add(a, k[11])) = b(q)
f:
	r = Fn9055(m, l0)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		d = r
		goto d
	}
a:
	return 0
}
func Fn3731(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn3730(m, l0, l1, l2)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	if a == 0 {
	} else {
		if l0 == 0 {
		} else {
			base.MemoryFill(m, a, i(0), l0)
		}
	}
	return a
}
func Fn3733(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j i
	b = *I(p.Add(a, base.MemoryEA(m, 0, 14759156, 4)))
	if b == 1118 {
		goto b
	}
	c = m.T0[b].(func(*base.Module, i, i, i, i) i)(m, l0, l1, l2, l3)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	return c
b:
	if l0 != 0 {
		goto c
	}
	e = Fn3730(m, l1, l2, l3)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return e
	}
a:
	return 0
c:
	if l1 != 0 {
		goto d
	}
	Fn3734(m, l0, l2, l3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return 0
d:
	h = Fn9061(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return h
}
func Fn4780(m *base.Module) int32 {
	var a, b, c i
	a = 0
	b = Fn4781(m, a, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn4781(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c, d, e, f i
	a = Fn3731(m, 20, 526813, 229)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4))) = l0
	if l1 < 1 {
		goto b
	}
	d = Fn4782(m, a, l1, 1)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d != 0 {
		goto b
	}
	Fn4778(m, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
c:
	return 0
b:
	return a
a:
	return 0
}
func Fn4782(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, X, Y, x, Z, y, z, c, A, B, aa, o, b, ab, C, D i
	var E, F, q, d, h, e, j, f, r, G, k, H, J, K, L, g i
	var N, ac, s, O, l, P, Q, R, S, n, T, U, t, V, ad, ae i
	var af, W, ag i
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if l1 <= 1073741823-w {
		goto f
	}
	Fn2571(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn2573(m, 526813, 185, 367838)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	x = 0
	Fn2574(m, 15, 114, x, x)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	return 0
f:
	y = w + l1
	z = 4
	if z < y {
		goto g
	}
	c = z
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if A != 0 {
		goto i
	}
	B = Fn3731(m, c<<2, 526813, 200)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = B
	if B == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = c
c:
	return 1
a:
	return 0
g:
	c = y
	goto h
d:
	return 0
b:
	Fn2571(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn2573(m, 526813, 211, 367838)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	W = 0
	Fn2574(m, 15, 114, W, W)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	return 0
i:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if l2 != 0 {
		goto j
	}
	if c <= o {
		goto c
	}
	b = o
k:
	if b < c {
		goto l
	}
	t = b
m:
	V = Fn3733(m, A, t<<2, 526813, 218)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if V == 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+12)) = t
	*I(p.Add(a, v(u(l0))+4)) = V
	goto c
j:
	if c == o {
		goto c
	}
	t = c
	goto m
l:
	if 1073741822 < b {
		goto b
	}
	if u(b+-268435456) < 3758096384 {
		goto n
	}
	ab = base.I32_div_s(b<<3, i(5))
	n = ab
e:
	T = 1073741823
	if n < T {
		goto o
	}
	U = T
p:
	b = U
	goto k
n:
	C = b >> 31
	D = b ^ C - C
	E = 5
	F = base.I32_div_u_s(D, E)
	q = 0
	d = q - F
	h = -8
	e = F*E - D
	j = q
	f = q
q:
	if h&1 == 0 {
		g = j
		N = f
		goto r
	}
	r = j + d
	G = base.B2i32(d < 0) ^ base.B2i32(r < j)
	if G != 0 {
		goto s
	}
	k = r
t:
	H = -5 - e
	if H < f {
		goto u
	}
	J = k + -1
	if k <= J {
		goto b
	}
	K = J
	L = f - H
v:
	if G != 0 {
		goto b
	}
	g = K
	N = L
r:
	ac = base.I32_div_s(h, i(2))
	if u(h+1) < 3 {
		goto w
	}
	s = d + d
	O = base.B2i32(d < 0) ^ base.B2i32(s < d)
	if O != 0 {
		goto x
	}
	l = s
y:
	P = -5 - e
	if P < e {
		goto z
	}
	Q = l + -1
	if l <= Q {
		goto b
	}
	R = Q
	S = e - P
A:
	if O == 0 {
		d = R
		h = ac
		e = S
		j = g
		f = N
		goto q
	}
	goto b
w:
	if b < 0 {
		n = g
		goto e
	}
	if g == -2147483648 {
		goto b
	}
	n = 0 - g
	goto e
s:
	k = r>>31 ^ -2147483648
	goto t
u:
	K = k
	L = e + f
	goto v
x:
	l = s>>31 ^ -2147483648
	goto y
z:
	R = l
	S = e << 1
	goto A
o:
	U = n
	goto p
}
func Fn4785(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, c, s, t, w, x, d, y, e, z, A, f, b, g, h i
	var j, k, B, C, l, n, o i
	if l0 != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn2573(m, 526813, 262, 68291)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 15, 786690, c, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return 0
b:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if t != 1073741823 {
		goto c
	}
	Fn2571(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn2573(m, 526813, 266, 68291)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 15, 114, d, d)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		return 0
	}
a:
	return 0
c:
	e = 0
	z = Fn4782(m, l0, 1, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		o = e
		goto d
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, u(l0)))
	if l2 < 0 {
		goto e
	}
	if l2 < b {
		goto f
	}
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(f+b<<2)), 0, 4))) = l1
	l = b
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 0
	n = l + 1
	*I(p.Add(a, u(l0))) = n
	o = n
d:
	return o
f:
	g = 2
	h = l2 << (uint(g) % 32)
	j = (b - l2) << (uint(g) % 32)
	if j == 0 {
		goto h
	}
	k = f + h
	base.MemoryCopy(m, k+4, k, j)
h:
	B = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(B+h)), 0, 4))) = l1
	C = *I(p.Add(a, u(l0)))
	l = C
	goto g
}
func Fn4792(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d i
	if l0 != 0 {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		c = Fn4785(m, l0, l1, b)
		a = m.M
		d = m.ExcPending
		if d != 0 {
			return 0
		}
		return c
	}
	return 0
}
func Fn25606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c9, hz, c, da, hA, hB, q, hC, hD, aR, hE, bL, hF, db, aS, dc i
	var bM, dd, de, hG, hH, aT, hI, df, hJ, dg, hK, dh, hL, G, hM, di i
	var dj, d, hN, aU, hO, aV, hP, bN, hQ, dk, aW, hR, bO, hS, hT, hU i
	var dl, dm, aX, dn, hV, do, dp, dq, bP, am, hW, hX, hY, hZ, h0, h1 i
	var h2, h3, h4, h5, h6, h7, h8, h9, r, ia, ib, ic, id, ie, K, ig i
	var ih, aY, aB, dr, ii, ds, ij, ik, il, im, in, io, ip, iq, ir, is i
	var it, iu, dt, iv, iw, ix, iy, iz, aC, iA, iB, iC, iD, iE, iF, iG i
	var du, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, dv, iS, iT, bQ i
	var iU, iV, iW, n, iX, iY, dw, dx, iZ, i0, i1, i2, i3, i4, i5, i6 i
	var i7, aD, i8, dy, i9, ja, dz, jb, jc, dA, jd, je, dB, jf, jg, ap i
	var jh, aq, ji, jj, jk, jl, jm, aZ, jn, a0, jo, a1, bR, L, N, dC i
	var jp, aE, dD, dE, aF, jq, aG, dF, dG, aH, jr, aI, dH, dI, dJ, aJ i
	var js, dK, al, z, A, jt, a2, bS, ju, dL, dM, dN, bT, bU, a3, ar i
	var as, a4, dO, jv, dP, aK, jw, dQ, dR, bV, dS, o, jx, dT, aL, jy i
	var bW, jz, dU, bX, bY, dV, dW, dX, dY, dZ, d0, jA, jB, jC, jD, bZ i
	var jE, jF, jG, jH, jI, s, jJ, jK, a5, jL, d1, jM, d2, jN, jO, jP i
	var jQ, a6, jR, d3, jS, d4, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2 i
	var j3, j4, j5, j6, j7, j8, j9, ka, d5, kb, kc, kd, ke, kf, kg, kh i
	var ki, kj, kk, kl, km, kn, ko, b0, b1, d6, kp, kq, kr, d7, ks, kt i
	var b2, b3, d8, ku, kv, kw, d9, kx, ky, kz, kA, kB, kC, ea, eb, aM i
	var kD, kE, ec, an, kF, kG, kH, t, kI, kJ, kK, kL, a7, kM, ed, kN i
	var ee, kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX, kY, kZ, k0, ef, eg i
	var k1, eh, O, k2, ei, k3, k4, k5, k6, k7, k8, ej, k9, P, la, ek i
	var lb, el, lc, ld, b4, em, en, le, w, lf, lg, lh, eo, li, lj, lk i
	var ll, lm, ln, lo, lp, lq, ep, lr, Q, ls, eq, lt, er, lu, lv, b5 i
	var es, a8, lw, lx, et, ly, lz, eu, lA, ev, R, lB, ew, lC, lD, lE i
	var lF, lG, y, lH, lI, lJ, ex, lK, lL, lM, lN, lO, lP, lQ, lR, lS i
	var ey, lT, T, lU, ez, lV, eA, lW, lX, b6, eB, eC, lY, a9, lZ, l4 i
	var l5, eD, l6, l7, l8, l9, ma, mb, mc, md, me, eE, mf, V, mg, eF i
	var mh, eG, mi, mj, b7, eH, ba, mk, ml, eI, mm, mn, eJ, mo, eK, W i
	var mp, eL, mq, mr, ms, mt, mu, bb, mv, mw, mx, eM, my, mz, mA, mB i
	var mC, mD, mE, mF, mG, eN, mH, X, mI, eO, mJ, eP, mK, mL, b8, eQ i
	var eR, mM, bc, mN, mO, mP, eS, mQ, mR, mS, mT, mU, mV, mW, mX, mY i
	var eT, mZ, Y, m0, eU, m1, eV, m2, m3, b9, eW, bd, m4, m5, eX, m6 i
	var m7, eY, m8, eZ, Z, m9, e0, na, nb, nc, nd, ne, be, nf, ng, nh i
	var e1, ni, nj, nk, nl, nm, nn, no, np, nq, e2, nr, aa, ns, e3, nt i
	var e4, nu, nv, ca, e5, e6, nw, e7, nx, ab, ny, e8, nz, e9, nA, nB i
	var cb, fa, fb, bf, nC, nD, nE, fc, nF, nG, nH, nI, nJ, nK, nL, nM i
	var nN, nO, nP, nQ, nR, fd, nS, ac, nT, fe, nU, ff, nV, nW, cc, fg i
	var fh, nX, fi, nY, ad, nZ, fj, n0, fk, n1, n2, cd, fl, ce, n3, fm i
	var n4, ae, n5, fn, n6, fo, n7, n8, cf, fp, bg, n9, oa, fq, l, ob i
	var oc, at, od, bh, bi, oe, of, og, fr, oh, oi, oj, ok, ol, om, on i
	var oo, op, oq, bj, fs, ft, cg, au, ch, ci, bk, cj, or, os, fu, fv i
	var fw, fx, bl, bm, ot, ou, ov, ow, fy, ck, cl, ox, fz, bn, oy, oz i
	var oA, fA, oB, oC, oD, oE, oF, oG, bo, oH, fB, oI, fC, oJ, oK, oL i
	var oM, oN, oO, oP, oQ, oR, oS, oT, oU, bp, oV, oW, oX, fD, oY, oZ i
	var o0, o1, o2, o3, o4, o5, o6, o7, o8, o9, pa, pb, pc, fE, pd, pe i
	var pf, pg, ph, pi, pj, pk, pl, pm, pn, po, pp, pq, pr, ps, pt, fF i
	var pu, fG, af, pv, fH, pw, px, py, pz, fI, pA, ag, pB, fJ, pC, fK i
	var pD, pE, cm, fL, fM, pF, fN, pG, ah, pH, fO, pI, fP, pJ, pK, cn i
	var fQ, fR, fS, fT, pL, ai, pM, fU, pN, fV, pO, pP, co, fW, bq, pQ i
	var pR, fX, f, pS, cp, pT, pU, pV, pW, aN, fY, fZ, f0, cq, av, cr i
	var cs, br, ct, pX, pY, f1, f2, f3, f4, bs, bt, pZ, p0, p1, f5, f6 i
	var cu, aw, cv, cw, bu, cx, p2, p3, f7, f8, f9, ga, bv, bw, p4, p5 i
	var p6, p7, p8, cy, p9, qa, aO, gb, gc, cz, ax, cA, cB, bx, cC, qb i
	var qc, gd, ge, gf, gg, by, bz, qd, qe, qf, gh, gi, cD, ay, cE, cF i
	var bA, cG, qg, qh, gj, gk, gl, gm, bB, bC, qi, qj, qk, bD, ql, qm i
	var qn, gn, qo, qp, qq, qr, qs, qt, bE, qu, gp, qv, gq, qw, qx, qy i
	var qz, qA, qB, qC, qD, qE, qF, gr, qG, aj, qH, gs, qI, gt, qJ, qK i
	var cH, gu, gv, qL, gw, qM, ak, qN, gx, qO, gy, qP, qQ, cI, gz, gA i
	var qR, qS, bF, qT, qU, qV, gB, qW, qX, qY, qZ, q0, q1, q2, q3, q4 i
	var q5, q6, bG, q7, q8, q9, gC, ra, rb, rc, rd, re, rf, rg, rh, ri i
	var rj, rk, rl, rm, rn, ro, rp, rq, rr, rs, rt, ru, rv, rw, rx, az i
	var ry, rz, rA, rB, rC, rD, gD, rE, rF, rG, rH, rI, rJ, rK, rL, rM i
	var rN, rO, rP, rQ, rR, rS, rT, rU, rV, rW, rX, rY, rZ, r0, r1, r2 i
	var r3, r4, r5, r6, r7, r8, r9, sa, sb, sc, sd, se, sf, sg, sh, si i
	var sj, sk, sl, gE, sm, sn, so, sp, sq, sr, ss, st, su, sv, sw, sx i
	var sy, gF, sz, sA, sB, sC, sD, sE, sF, sG, sH, sI, sJ, sK, sL, sM i
	var gG, sN, sO, sP, sQ, sR, sS, sT, sU, sV, sW, sX, sY, sZ, bH, s0 i
	var s1, s2, gH, s3, gI, s4, s5, s6, s7, s8, s9, ta, gJ, tb, tc, td i
	var gK, te, tf, aP, gL, gM, cJ, gN, bI, gO, gP, gQ, tg, cK, gR, th i
	var aQ, bJ, cL, gS, gT, gU, gV, gW, ti, tj, tk, gX, tl, tm, tn, to i
	var tp, tq, gY, tr, ts, tt, gZ, g0, cM, g1, tu, tv, tw, tx, ty, tz i
	var tA, tB, g2, tC, tD, e, tE, g3, tF, g4, g, tG, g5, tH, tI, C i
	var tJ, tK, tL, tM, tN, tO, tP, tQ, tR, tS, tT, tU, tV, tW, tX, g6 i
	var tY, tZ, D, t0, t1, t2, t3, t4, t5, t6, t7, t8, t9, ua, ub, uc i
	var ud, ue, uf, ug, uh, ui, uj, uk, ul, um, un, uo, up, uq, ur, us i
	var ut, uu, uv, uw, ux, uy, uz, uA, uB, uC, uD, uE, uF, uG, uH, g7 i
	var bK, uI, g8, uJ, uK, uL, uM, uN, uO, uP, uQ, uR, uS, uT, uU, g9 i
	var uV, uW, E, uX, uY, uZ, u0, u1, u2, u3, u4, u5, u6, u7, u8, u9 i
	var va, vb, ha, vc, vd, F, ve, vf, vg, vh, vi, vj, vk, vl, vm, vn i
	var vo, vp, vq, vr, vs, vt, vu, vv, vw, vx, vy, vz, vA, vB, vC, vD i
	var vE, vF, vG, vH, vI, vJ, vK, vL, vM, vN, vO, vP, vQ, vR, vS, vT i
	var vU, hb, cN, vV, vW, vX, vY, vZ, v0, v1, v2, v3, v4, v5, v6, v7 i
	var hc, v8, v9, wa, wb, wc, wd, we, wf, wg, wh, wi, wj, wk, wl, wm i
	var wn, wo, wp, wq, wr, ws, wt, wu, wv, ww, x, wx, wy, wz, wA, wB i
	var wC, wD, wE, wF, wG, wH, wI, wJ, wK, ao, wL, wM, wN, wO, wP, wQ i
	var wR, wS, wT, wU, wV, wW, wX, wY, wZ, w0, w1, w2, w3, w4, w5, w6 i
	var w7, aA, w8, w9, xa, xb, xc, xd, xe, xf, xg, xh, xi, xj, xk, xl i
	var xm, xn, xo, cO, xp, xq, xr i
	var cP, xs, cQ, xt, xu, xv, xw, xx, xy, xz, xA, xB, xC, xD, xE, xF j
	var xG, xH, xI, xJ, xK, xL, xM, xN, hd, he, cR, xO, hf, cS, hg, xP j
	var hh, cT, xQ, hi, cU, hj, xR, hk, cV, xS, hl, cW, hm, xT, hn, cX j
	var ho, cY, hp, xU, hq, cZ, hr, c0, xV, hs, c1, xW, xX, xY, xZ, x0 j
	var x1, x2, x3, ht, hu, c2, hv, c3, hw, c4, x4, x5, hx, c5, hy, c6 j
	var c7, x6, x7, x8, x9, ya, yb, yc, yd, ye, yf, yg, yh, yi, yj, yk j
	var yl, ym, yn, yo, yp, yq, yr, ys, yt, yu, yv, yw, yx, yy, yz, yA j
	var yB, yC, yD, yE, yF, c8 j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hE, hI, hP, ij, iB, iN, iP, iX, i9, jb, jd, jf, jn, jy, jC, jL
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = jR, jV, jX, j1, kg, ki, kx, kB, kM, kO, kS, k7, ll, lp, ly, lN
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lR, l9, md, mm, mB, mF, mT, mX, m6, nl, np, nM, nQ, od, ok, oo
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = oH, oL, oP, oZ, o3, o9, pj, pp, qu, qw, qA, q1, q5, rb, rf, rq
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = rw, rJ, rS, rY, r4, sa, sg, sr, st, sF, sH, sT, sV, tl, tn, tv
	_, _, _ = uI, we, wA
	c9 = 0
	hz = m.G0
	c = hz - 1040
	m.G0 = c
	da = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	hA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 204, 4)))
	hB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	q = Fn9782(m, c+868, hA, hB)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto X
	}
	hD = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	aR = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	hE = base.B2i32(aR < 0)
	if aR < 0 {
		goto ax
	}
	bL = aR
ay:
	if bL == 0 {
		goto az
	}
	hF = *I(p.Add(a, u(q)))
	if aR < 0 {
		goto aA
	}
	db = q
aB:
	aS = db
	dc = bL
aC:
	bM = i(*S(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 1))))
	if u(bM+-65) < 26 {
		goto aD
	}
	dd = bM
aE:
	*B(p.Add(a, u(aS))) = b(dd)
	de = dc + -1
	if de != 0 {
		aS = aS + 1
		dc = de
		goto aC
	}
az:
	hG = *I(p.Add(a, v(u(l0))+208))
	if hG == 0 {
		dh = 0
		goto aF
	}
	hH = *I(p.Add(a, v(u(q))+4))
	aT = i(*S(p.Add(a, v(u(q))+11)))
	hI = base.B2i32(aT < 0)
	if aT < 0 {
		goto aG
	}
	df = aT
aH:
	if df != 4 {
		goto Y
	}
	hJ = *I(p.Add(a, u(q)))
	if aT < 0 {
		goto aI
	}
	dg = q
aJ:
	hK = *I(p.Add(a, base.MemoryEA(m, v(u(dg)), 0, 4)))
	if hK != 1685353338 {
		goto Y
	}
	dh = 1
aF:
	hL = *I(p.Add(a, v(u(l0))+44))
	G = Fn9646(m, c+856, hL)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto v
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c+756)), 0, 8))) = 4294967296
	cP = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 748, 8))) = cP
	di = 0
	*B(p.Add(a, v(u(c))+744)) = b(di)
	*J(p.Add(a, v(u(c))+720)) = cP
	*J(p.Add(a, v(u(c))+725)) = cP
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 764, 1))) = b(di)
	dj = 0
	d = Fn17578(m, c+768, dj, 1024, dj)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto Z
	}
	if u(da+-1) < 2 {
		goto aK
	}
	aU = 0
aL:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 832, 4))) = aU
	hO = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	aV = i(*S(p.Add(a, base.MemoryEA(m, v(u(G)), 11, 1))))
	hP = base.B2i32(aV < 0)
	if aV < 0 {
		goto aM
	}
	bN = aV
aN:
	if bN == 0 {
		bP = -1
		goto aa
	}
	hQ = *I(p.Add(a, u(G)))
	if aV < 0 {
		goto aO
	}
	dk = G
aP:
	aW = 0
aQ:
	hR = 9359895
	bO = i(*S(p.Add(a, base.MemoryEA(m, v(u(dk+aW)), 0, 1))))
	hS = i(*B(p.Add(a, base.MemoryEA(m, 9359895, 0, 1))))
	if hS != bO&255 {
		goto aR
	}
	dl = hR
	dm = 4
aS:
	aX = dl
	dn = dm
aT:
	hV = i(*B(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 1))))
	if hV != bO&255 {
		goto aU
	}
	dp = aX
aV:
	if dp == 0 {
		bP = aW
		goto aa
	}
	dq = aW + 1
	if bN != dq {
		aW = dq
		goto aQ
	}
	bP = -1
aa:
	am = Fn7955(m, c+836, G, bP, -1, c+192)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto aW
	}
	iR = *I(p.Add(a, v(u(l0))+68))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 848, 4))) = iR
	dv = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+712)), 0, 4))) = dv
	*J(p.Add(a, v(u(c))+704)) = 0
	iS = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	iT = i(*S(p.Add(a, v(u(c))+847)))
	if iT < dv {
		goto aX
	}
	bQ = am
aY:
	*I(p.Add(a, v(u(c))+196)) = bQ
	*I(p.Add(a, v(u(c))+192)) = bQ
	iU = Fn24843(m, d, c+192)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto c
	}
	iW = *I(p.Add(a, base.MemoryEA(m, v(u(iU)), 56, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+888)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 880, 8))) = 0
	switch iW {
	case 0:
		goto aZ
	case 1:
		n = 1090467
		goto d
	case 2:
		goto a0
	case 3:
		goto a1
	case 4:
		goto a2
	case 5:
		goto a3
	case 6:
		goto a4
	case 7:
		goto a5
	case 8:
		goto a6
	case 9:
		goto a7
	case 10:
		goto a8
	case 11:
		goto a9
	case 12:
		goto ba
	case 13:
		goto bb
	case 14:
		goto bc
	case 15:
		goto bd
	case 16:
		goto be
	case 17:
		goto bf
	default:
	}
	n = 1182752
d:
	iX = Fn7951(m, c+880, n)
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
aZ:
	dw = c + 748
	dx = c + 732
	iZ = *I(p.Add(a, v(u(c))+824))
	if iZ != 0 {
		goto bg
	}
	i0 = 0
	i1 = *I(p.Add(a, base.MemoryEA(m, 0, 34557, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1031, 4))) = i1
	xx = *J(p.Add(a, k[12]))
	*J(p.Add(a, v(u(c))+1024)) = xx
	i2 = *I(p.Add(a, k[13]))
	*I(p.Add(a, v(u(c))+1015)) = i2
	xy = *J(p.Add(a, k[14]))
	*J(p.Add(a, v(u(c))+1008)) = xy
	xz = *J(p.Add(a, base.MemoryEA(m, 0, 10807327, 8)))
	*J(p.Add(a, v(u(c))+991)) = xz
	xA = *J(p.Add(a, k[15]))
	*J(p.Add(a, v(u(c))+984)) = xA
	xB = *J(p.Add(a, k[16]))
	*J(p.Add(a, v(u(c))+976)) = xB
	i3 = *I(p.Add(a, base.MemoryEA(m, 0, 10807359, 4)))
	*I(p.Add(a, v(u(c))+959)) = i3
	xC = *J(p.Add(a, k[17]))
	*J(p.Add(a, v(u(c))+952)) = xC
	xD = *J(p.Add(a, k[18]))
	*J(p.Add(a, v(u(c))+944)) = xD
	i4 = i(*H(p.Add(a, k[19])))
	*H(p.Add(a, base.MemoryEA(m, v(u(c+936)), 0, 2))) = h(i4)
	xE = *J(p.Add(a, k[20]))
	*J(p.Add(a, v(u(c))+928)) = xE
	i5 = base.AtomicLoad32_8u(m, i0, i(17904660))
	if i5&1 != 0 {
		goto ab
	}
	i6 = Fn8947(m, 17904660)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto m
	}
	if i6 == 0 {
		goto ab
	}
	aD = Fn9646(m, c+192, c+1024)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		ap = c + 192
		goto n
	}
	dy = aD + 12
	i9 = Fn9646(m, dy, c+1008)
	a = m.M
	ja = m.ExcPending
	if ja != 0 {
		ap = dy
		goto n
	}
	dz = aD + 24
	jb = Fn9646(m, dz, c+976)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		ap = dz
		goto n
	}
	dA = aD + 36
	jd = Fn9646(m, dA, c+944)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		ap = dA
		goto n
	}
	dB = aD + 48
	jf = Fn9646(m, dB, c+928)
	a = m.M
	jg = m.ExcPending
	if jg != 0 {
		ap = dB
		goto n
	}
	*I(p.Add(a, v(u(c))+924)) = 5
	*I(p.Add(a, v(u(c))+920)) = aD
	xJ = *J(p.Add(a, v(u(c))+920))
	*J(p.Add(a, v(u(c))+56)) = xJ
	Fn25608(m, c+56)
	a = m.M
	kn = m.ExcPending
	if kn != 0 {
		goto bh
	}
	b2 = 60
bi:
	b3 = c + 192 + b2
	d8 = -1
	ku = i(*S(p.Add(a, base.MemoryEA(m, v(u(b3+d8)), 0, 1))))
	if d8 < ku {
		goto bj
	}
	kv = *I(p.Add(a, base.MemoryEA(m, v(u(b3+-12)), 0, 4)))
	kw = *I(p.Add(a, base.MemoryEA(m, v(u(b3+-4)), 0, 4)))
	Fn9018(m, kv, kw&2147483647)
	a = m.M
bj:
	d9 = b2 + -12
	if d9 != 0 {
		b2 = d9
		goto bi
	}
	kx = Fn9255(m, 14862, 0, 1024)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	Fn8949(m, 17904660)
	a = m.M
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
ab:
	kA = i(*H(p.Add(a, v(u(c))+790)))
	if kA == 3 {
		goto bk
	}
	kB = Fn7950(m, c+704, 1501977, 47)
	a = m.M
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
b:
	bH = 0
H:
	s0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 891, 1))))
	if -1 < s0 {
		goto bl
	}
	s1 = *I(p.Add(a, v(u(c))+880))
	s2 = *I(p.Add(a, v(u(c))+888))
	Fn9018(m, s1, s2&2147483647)
	a = m.M
bl:
	gH = i(*S(p.Add(a, v(u(c))+715)))
	if bH != 0 {
		goto bm
	}
	s3 = *I(p.Add(a, v(u(c))+704))
	if gH < 0 {
		goto bn
	}
	gI = c + 704
bo:
	*I(p.Add(a, v(u(c))+48)) = gI
	Fn52178(m, 6130, 0, c+48)
	a = m.M
	s4 = m.ExcPending
	if s4 != 0 {
		goto c
	}
	w5 = i(*S(p.Add(a, v(u(c))+715)))
	if -1 < w5 {
		goto bp
	}
	w6 = *I(p.Add(a, v(u(c))+704))
	w7 = *I(p.Add(a, v(u(c))+712))
	Fn9018(m, w6, w7&2147483647)
	a = m.M
bp:
	aA = 0
w:
	w8 = i(*S(p.Add(a, v(u(c))+847)))
	if -1 < w8 {
		goto bq
	}
	w9 = *I(p.Add(a, u(am)))
	xa = *I(p.Add(a, v(u(c))+844))
	Fn9018(m, w9, xa&2147483647)
	a = m.M
bq:
	xb = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	if xb == 0 {
		goto br
	}
	c8 = 0
	*J(p.Add(a, u(d))) = c8
	*J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8))) = c8
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = c8
br:
	Fn17598(m, d)
	a = m.M
	Fn17563(m, d+32)
	a = m.M
	xc = i(*S(p.Add(a, v(u(c))+759)))
	if -1 < xc {
		goto bs
	}
	xd = *I(p.Add(a, v(u(c))+748))
	xe = *I(p.Add(a, v(u(c))+756))
	Fn9018(m, xd, xe&2147483647)
	a = m.M
bs:
	xf = i(*B(p.Add(a, v(u(c))+744)))
	if xf != 1 {
		goto ac
	}
	xg = i(*S(p.Add(a, v(u(c))+743)))
	if -1 < xg {
		goto ac
	}
	xh = *I(p.Add(a, v(u(c))+732))
	xi = *I(p.Add(a, v(u(c))+740))
	Fn9018(m, xh, xi&2147483647)
	a = m.M
ac:
	xj = i(*S(p.Add(a, v(u(c))+731)))
	if -1 < xj {
		goto bt
	}
	xk = *I(p.Add(a, v(u(c))+720))
	xl = *I(p.Add(a, v(u(c))+728))
	Fn9018(m, xk, xl&2147483647)
	a = m.M
bt:
	xm = i(*S(p.Add(a, v(u(G))+11)))
	if -1 < xm {
		cO = aA
		goto ad
	}
	xn = *I(p.Add(a, u(G)))
	xo = *I(p.Add(a, v(u(G))+8))
	Fn9018(m, xn, xo&2147483647)
	a = m.M
	cO = aA
ad:
	xp = i(*S(p.Add(a, v(u(q))+11)))
	if -1 < xp {
		goto bu
	}
	xq = *I(p.Add(a, u(q)))
	xr = *I(p.Add(a, v(u(q))+8))
	Fn9018(m, xq, xr&2147483647)
	a = m.M
bu:
	m.G0 = c + 1040
	return cO
X:
	return 0
ax:
	bL = hD
	goto ay
aA:
	db = hF
	goto aB
aD:
	dd = bM | 32
	goto aE
bv:
	wT = i(*S(p.Add(a, v(u(F))+11)))
	if -1 < wT {
		goto bw
	}
	wU = *I(p.Add(a, u(F)))
	wV = *I(p.Add(a, v(u(F))+8))
	Fn9018(m, wU, wV&2147483647)
	a = m.M
bw:
	wW = i(*S(p.Add(a, v(u(E))+11)))
	if -1 < wW {
		goto bx
	}
	wX = *I(p.Add(a, u(E)))
	wY = *I(p.Add(a, v(u(E))+8))
	Fn9018(m, wX, wY&2147483647)
	a = m.M
bx:
	wZ = i(*S(p.Add(a, v(u(D))+11)))
	if -1 < wZ {
		goto by
	}
	w0 = *I(p.Add(a, u(D)))
	w1 = *I(p.Add(a, v(u(D))+8))
	Fn9018(m, w0, w1&2147483647)
	a = m.M
by:
	w2 = i(*S(p.Add(a, v(u(C))+11)))
	if -1 < w2 {
		aA = hc
		goto w
	}
	w3 = *I(p.Add(a, u(C)))
	w4 = *I(p.Add(a, v(u(C))+8))
	Fn9018(m, w3, w4&2147483647)
	a = m.M
	aA = hc
	goto w
v:
	wP = i(m.ExcTag)
	yF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	wQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < wQ {
		goto bz
	}
	wR = *I(p.Add(a, u(q)))
	wS = *I(p.Add(a, v(u(q))+8))
	Fn9018(m, wR, wS&2147483647)
	a = m.M
bz:
	{
		m.ExcTag = u(wP)
		m.ExcVals[0] = v(yF)
		m.ExcPending = 1
	}
	goto X
o:
	wL = i(m.ExcTag)
	yE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	wM = i(*S(p.Add(a, base.MemoryEA(m, v(u(ao)), 11, 1))))
	if -1 < wM {
		goto bA
	}
	wN = *I(p.Add(a, u(ao)))
	wO = *I(p.Add(a, v(u(ao))+8))
	Fn9018(m, wN, wO&2147483647)
	a = m.M
bA:
	{
		m.ExcTag = u(wL)
		m.ExcVals[0] = v(yE)
		m.ExcPending = 1
	}
	goto v
Y:
	r = Fn15194(m, c+192)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto v
	}
	ib = Fn9639(m, r+8, 1541261, 31)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		aC = c9
		goto p
	}
	id = *I(p.Add(a, v(u(l0))+204))
	ie = *I(p.Add(a, v(u(l0))+208))
	K = Fn9782(m, c+720, id, ie)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		aC = c9
		goto p
	}
	ih = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	aY = i(*S(p.Add(a, base.MemoryEA(m, v(u(K)), 11, 1))))
	aB = base.B2i32(aY < 0)
	if aY < 0 {
		goto bB
	}
	dr = K
bC:
	ii = *I(p.Add(a, v(u(K))+4))
	if aY < 0 {
		goto bD
	}
	ds = aY
bE:
	ij = Fn9639(m, ib, dr, ds)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto bF
	}
	ip = i(*S(p.Add(a, v(u(K))+11)))
	if -1 < ip {
		goto bG
	}
	iq = *I(p.Add(a, u(K)))
	ir = *I(p.Add(a, v(u(K))+8))
	Fn9018(m, iq, ir&2147483647)
	a = m.M
bG:
	Fn15195(m, c+720, r+12, c+976)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		aC = aB
		goto p
	}
	it = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 720, 4)))
	iu = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 731, 1))))
	*I(p.Add(a, v(u(c))+64)) = 301625
	if iu < 0 {
		goto bH
	}
	dt = c + 720
bI:
	*I(p.Add(a, v(u(c))+68)) = dt
	Fn52178(m, 1221, 0, c+64)
	a = m.M
	iv = m.ExcPending
	if iv != 0 {
		goto bJ
	}
	iD = i(*S(p.Add(a, v(u(c))+731)))
	if -1 < iD {
		goto bK
	}
	iE = *I(p.Add(a, v(u(c))+720))
	iF = *I(p.Add(a, v(u(c))+728))
	Fn9018(m, iE, iF&2147483647)
	a = m.M
bK:
	iG = 0
	du = *I(p.Add(a, base.MemoryEA(m, 0, 9687200, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = du
	iH = *I(p.Add(a, base.MemoryEA(m, v(u(du+-12)), 0, 4)))
	iI = *I(p.Add(a, base.MemoryEA(m, 32, 9687200, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(r+iH)), 0, 4))) = iI
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4))) = 9686584
	iJ = *I(p.Add(a, base.MemoryEA(m, 36, 9687200, 4)))
	*I(p.Add(a, v(u(r))+8)) = iJ
	iK = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 55, 1))))
	if -1 < iK {
		goto bL
	}
	iL = *I(p.Add(a, v(u(r))+44))
	iM = *I(p.Add(a, v(u(r))+52))
	Fn9018(m, iL, iM&2147483647)
	a = m.M
bL:
	*I(p.Add(a, v(u(r))+12)) = 9686480
	iN = Fn8423(m, r+16)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		ao = aB
		goto o
	}
	iP = Fn8075(m, r+64)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		ao = aB
		goto o
	}
	cO = iG
	goto ad
aG:
	df = hH
	goto aH
aI:
	dg = hJ
	goto aJ
Z:
	hZ = i(m.ExcTag)
	xt = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	h0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 759, 1))))
	if -1 < h0 {
		goto bM
	}
	h1 = *I(p.Add(a, v(u(c))+748))
	h2 = *I(p.Add(a, v(u(c))+756))
	Fn9018(m, h1, h2&2147483647)
	a = m.M
bM:
	h3 = i(*B(p.Add(a, v(u(c))+744)))
	if h3 != 1 {
		goto ae
	}
	h4 = i(*S(p.Add(a, v(u(c))+743)))
	if -1 < h4 {
		goto ae
	}
	h5 = *I(p.Add(a, v(u(c))+732))
	h6 = *I(p.Add(a, v(u(c))+740))
	Fn9018(m, h5, h6&2147483647)
	a = m.M
ae:
	h7 = i(*S(p.Add(a, v(u(c))+731)))
	if -1 < h7 {
		goto bN
	}
	h8 = *I(p.Add(a, v(u(c))+720))
	h9 = *I(p.Add(a, v(u(c))+728))
	Fn9018(m, h8, h9&2147483647)
	a = m.M
bN:
	{
		m.ExcTag = u(hZ)
		m.ExcVals[0] = v(xt)
		m.ExcPending = 1
	}
	ao = G
	goto o
aK:
	aU = da
	goto aL
aM:
	bN = hO
	goto aN
aO:
	dk = hQ
	goto aP
bO:
	dp = 0
	goto aV
bP:
	hU = i(*B(p.Add(a, base.MemoryEA(m, 9359896, 0, 1))))
	if hU != bO&255 {
	}
	dl = hT
	dm = 3
	goto aS
aR:
	hT = 9359896
	goto bP
aU:
	do = dn + -1
	if do != 0 {
		aX = aX + 1
		dn = do
		goto aT
	}
	goto bO
aW:
	hX = i(m.ExcTag)
	xs = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	hY = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	if hY == 0 {
		goto bQ
	}
	cQ = 0
	*J(p.Add(a, u(d))) = cQ
	*J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8))) = cQ
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = cQ
bQ:
	Fn17598(m, d)
	a = m.M
	Fn17563(m, d+32)
	a = m.M
	{
		m.ExcTag = u(hX)
		m.ExcVals[0] = v(xs)
		m.ExcPending = 1
	}
	goto Z
p:
	iA = i(m.ExcTag)
	xw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	iB = Fn15197(m, r)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		ao = aC
		goto o
	}
	{
		m.ExcTag = u(iA)
		m.ExcVals[0] = v(xw)
		m.ExcPending = 1
	}
	goto v
bF:
	il = i(m.ExcTag)
	xu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	im = i(*S(p.Add(a, base.MemoryEA(m, v(u(K)), 11, 1))))
	if -1 < im {
		goto bR
	}
	in = *I(p.Add(a, u(K)))
	io = *I(p.Add(a, v(u(K))+8))
	Fn9018(m, in, io&2147483647)
	a = m.M
bR:
	{
		m.ExcTag = u(il)
		m.ExcVals[0] = v(xu)
		m.ExcPending = 1
	}
	aC = aB
	goto p
bB:
	dr = ih
	goto bC
bD:
	ds = ii
	goto bE
bH:
	dt = it
	goto bI
bJ:
	iw = i(m.ExcTag)
	xv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ix = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 731, 1))))
	if -1 < ix {
		goto bS
	}
	iy = *I(p.Add(a, v(u(c))+720))
	iz = *I(p.Add(a, v(u(c))+728))
	Fn9018(m, iy, iz&2147483647)
	a = m.M
bS:
	{
		m.ExcTag = u(iw)
		m.ExcVals[0] = v(xv)
		m.ExcPending = 1
	}
	aC = aB
	goto p
aX:
	bQ = iS
	goto aY
f:
	ww = i(m.ExcTag)
	yD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	x = c + 720
	wx = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 127, 1))))
	if -1 < wx {
		goto bT
	}
	wy = *I(p.Add(a, v(u(x))+116))
	wz = *I(p.Add(a, v(u(x))+124))
	Fn9018(m, wy, wz&2147483647)
	a = m.M
bT:
	wA = Fn17583(m, c+768)
	a = m.M
	wB = i(*S(p.Add(a, v(u(x))+39)))
	if -1 < wB {
		goto bU
	}
	wC = *I(p.Add(a, v(u(x))+28))
	wD = *I(p.Add(a, v(u(x))+36))
	Fn9018(m, wC, wD&2147483647)
	a = m.M
bU:
	wE = i(*B(p.Add(a, v(u(x))+24)))
	if wE != 1 {
		goto af
	}
	wF = i(*S(p.Add(a, v(u(x))+23)))
	if -1 < wF {
		goto af
	}
	wG = *I(p.Add(a, v(u(x))+12))
	wH = *I(p.Add(a, v(u(x))+20))
	Fn9018(m, wG, wH&2147483647)
	a = m.M
af:
	wI = i(*S(p.Add(a, v(u(x))+11)))
	if -1 < wI {
		goto bV
	}
	wJ = *I(p.Add(a, u(x)))
	wK = *I(p.Add(a, v(u(x))+8))
	Fn9018(m, wJ, wK&2147483647)
	a = m.M
bV:
	{
		m.ExcTag = u(ww)
		m.ExcVals[0] = v(yD)
		m.ExcPending = 1
	}
	ao = G
	goto o
bm:
	if -1 < gH {
		goto bW
	}
	s9 = *I(p.Add(a, v(u(c))+704))
	ta = *I(p.Add(a, v(u(c))+712))
	Fn9018(m, s9, ta&2147483647)
	a = m.M
bW:
	if aU != 0 {
		goto I
	}
	gJ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1072, 4)))
	tb = *I(p.Add(a, v(u(l1))+1024))
	tc = *I(p.Add(a, base.MemoryEA(m, v(u(tb)), 8, 4)))
	td = *I(p.Add(a, base.MemoryEA(m, v(u(tc)), 12, 4)))
	gK = 0
	te = *I(p.Add(a, v(u(c))+720))
	tf = i(*S(p.Add(a, v(u(c))+731)))
	if tf < gK {
		goto bX
	}
	aP = c + 720
bY:
	gL = i(*B(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 1))))
	if gL == 0 {
		goto ag
	}
	gM = gL
	cJ = aP
	gN = gK
bZ:
	if gM&255 == 47 {
		goto b0
	}
	bI = gN
b1:
	gO = cJ + 1
	gP = i(*B(p.Add(a, base.MemoryEA(m, v(u(gO)), 0, 1))))
	if gP != 0 {
		gM = gP
		cJ = gO
		gN = bI
		goto bZ
	}
	if bI == 0 {
		goto ag
	}
	if bI-aP != -1 {
		goto b2
	}
ag:
	if gJ != 0 {
		goto b3
	}
	gQ = td
b4:
	*I(p.Add(a, v(u(c))+32)) = gQ
	*I(p.Add(a, v(u(c))+36)) = 0
	tg = m.G0
	cK = tg - 16
	*I(p.Add(a, base.MemoryEA(m, v(u(cK)), 12, 4))) = c + 32
	gR = c + 703
	th = *I(p.Add(a, v(u(cK))+12))
	aQ = c + 192
	bJ = 17820240
	cL = th
ah:
	if aQ != gR {
		goto b5
	}
	gW = gR
b6:
	ti = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(gW)), 0, 1))) = b(ti)
	tj = *I(p.Add(a, v(u(c))+720))
	tk = i(*S(p.Add(a, v(u(c))+731)))
	if tk < 0 {
		goto b7
	}
	gX = c + 720
b8:
	tl = Fn52070(m, c+192, gX, c+192, 9359917, 132)
	a = m.M
	tm = m.ExcPending
	if tm != 0 {
		goto f
	}
b9:
	tp = Fn9750(m, c+192)
	a = m.M
	tq = m.ExcPending
	if tq != 0 {
		goto f
	}
	if tp != 0 {
		goto ca
	}
	*I(p.Add(a, v(u(c))+16)) = 43414
	gY = 0
	Fn52178(m, 1290, gY, c+16)
	a = m.M
	tr = m.ExcPending
	if tr != 0 {
		goto f
	}
	aA = gY
	goto w
c:
	s5 = i(m.ExcTag)
	yk = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	s6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 715, 1))))
	if -1 < s6 {
		goto cb
	}
	s7 = *I(p.Add(a, v(u(c))+704))
	s8 = *I(p.Add(a, v(u(c))+712))
	Fn9018(m, s7, s8&2147483647)
	a = m.M
cb:
	{
		m.ExcTag = u(s5)
		m.ExcVals[0] = v(yk)
		m.ExcPending = 1
	}
	goto f
cc:
	sJ = i(*S(p.Add(a, v(u(c))+715)))
	if -1 < sJ {
		goto cd
	}
	sK = *I(p.Add(a, v(u(c))+704))
	sL = *I(p.Add(a, v(u(c))+712))
	Fn9018(m, sK, sL&2147483647)
	a = m.M
cd:
	sM = *I(p.Add(a, base.MemoryEA(m, v(u(c+904)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+712)), 0, 4))) = sM
	yj = *J(p.Add(a, v(u(c))+896))
	*J(p.Add(a, v(u(c))+704)) = yj
	gG = *I(p.Add(a, k[21]))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = gG
	sN = *I(p.Add(a, base.MemoryEA(m, v(u(gG+-12)), 0, 4)))
	sO = *I(p.Add(a, base.MemoryEA(m, 32, 9687200, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t+sN)), 0, 4))) = sO
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4))) = 9686584
	sP = *I(p.Add(a, base.MemoryEA(m, 36, 9687200, 4)))
	*I(p.Add(a, v(u(t))+8)) = sP
	sQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 55, 1))))
	if -1 < sQ {
		goto ce
	}
	sR = *I(p.Add(a, v(u(t))+44))
	sS = *I(p.Add(a, v(u(t))+52))
	Fn9018(m, sR, sS&2147483647)
	a = m.M
ce:
	*I(p.Add(a, v(u(t))+12)) = 9686480
	sT = Fn8423(m, t+16)
	a = m.M
	sU = m.ExcPending
	if sU != 0 {
		goto c
	}
	sV = Fn8075(m, t+64)
	a = m.M
	sW = m.ExcPending
	if sW != 0 {
		goto c
	}
	sX = i(*S(p.Add(a, v(u(c))+919)))
	if -1 < sX {
		goto b
	}
	sY = *I(p.Add(a, u(an)))
	sZ = *I(p.Add(a, v(u(c))+916))
	Fn9018(m, sY, sZ&2147483647)
	a = m.M
	goto b
cf:
	sv = i(*S(p.Add(a, v(u(c))+715)))
	if -1 < sv {
		goto cg
	}
	sw = *I(p.Add(a, v(u(c))+704))
	sx = *I(p.Add(a, v(u(c))+712))
	Fn9018(m, sw, sx&2147483647)
	a = m.M
cg:
	sy = *I(p.Add(a, base.MemoryEA(m, v(u(c+916)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+712)), 0, 4))) = sy
	yi = *J(p.Add(a, v(u(c))+908))
	*J(p.Add(a, v(u(c))+704)) = yi
	gF = *I(p.Add(a, k[21]))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = gF
	sz = *I(p.Add(a, base.MemoryEA(m, v(u(gF+-12)), 0, 4)))
	sA = *I(p.Add(a, base.MemoryEA(m, 32, 9687200, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w+sz)), 0, 4))) = sA
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4))) = 9686584
	sB = *I(p.Add(a, base.MemoryEA(m, 36, 9687200, 4)))
	*I(p.Add(a, v(u(w))+8)) = sB
	sC = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 55, 1))))
	if -1 < sC {
		goto ch
	}
	sD = *I(p.Add(a, v(u(w))+44))
	sE = *I(p.Add(a, v(u(w))+52))
	Fn9018(m, sD, sE&2147483647)
	a = m.M
ch:
	*I(p.Add(a, v(u(w))+12)) = 9686480
	sF = Fn8423(m, w+16)
	a = m.M
	sG = m.ExcPending
	if sG != 0 {
		goto c
	}
	sH = Fn8075(m, w+64)
	a = m.M
	sI = m.ExcPending
	if sI != 0 {
		goto c
	}
	goto b
ci:
	si = i(*S(p.Add(a, v(u(c))+715)))
	if -1 < si {
		goto cj
	}
	sj = *I(p.Add(a, v(u(c))+704))
	sk = *I(p.Add(a, v(u(c))+712))
	Fn9018(m, sj, sk&2147483647)
	a = m.M
cj:
	sl = *I(p.Add(a, base.MemoryEA(m, v(u(c+916)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+712)), 0, 4))) = sl
	yh = *J(p.Add(a, v(u(c))+908))
	*J(p.Add(a, v(u(c))+704)) = yh
	gE = *I(p.Add(a, k[22]))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = gE
	sm = *I(p.Add(a, base.MemoryEA(m, v(u(gE+-12)), 0, 4)))
	sn = *I(p.Add(a, base.MemoryEA(m, 12, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y+sm)), 0, 4))) = sn
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = 9686584
	so = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 47, 1))))
	if -1 < so {
		goto ck
	}
	sp = *I(p.Add(a, v(u(y))+36))
	sq = *I(p.Add(a, v(u(y))+44))
	Fn9018(m, sp, sq&2147483647)
	a = m.M
ck:
	*I(p.Add(a, v(u(y))+4)) = 9686480
	sr = Fn8423(m, y+8)
	a = m.M
	ss = m.ExcPending
	if ss != 0 {
		goto c
	}
	st = Fn8075(m, y+56)
	a = m.M
	su = m.ExcPending
	if su != 0 {
		goto c
	}
	goto b
cl:
	sc = i(*S(p.Add(a, v(u(c))+715)))
	if -1 < sc {
		goto cm
	}
	sd = *I(p.Add(a, v(u(c))+704))
	se = *I(p.Add(a, v(u(c))+712))
	Fn9018(m, sd, se&2147483647)
	a = m.M
cm:
	sf = *I(p.Add(a, base.MemoryEA(m, v(u(c+916)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+712)), 0, 4))) = sf
	yg = *J(p.Add(a, v(u(c))+908))
	*J(p.Add(a, v(u(c))+704)) = yg
	sg = Fn15197(m, a9)
	a = m.M
	sh = m.ExcPending
	if sh != 0 {
		goto c
	}
	goto b
cn:
	r6 = i(*S(p.Add(a, v(u(c))+715)))
	if -1 < r6 {
		goto co
	}
	r7 = *I(p.Add(a, v(u(c))+704))
	r8 = *I(p.Add(a, v(u(c))+712))
	Fn9018(m, r7, r8&2147483647)
	a = m.M
co:
	r9 = *I(p.Add(a, base.MemoryEA(m, v(u(c+916)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+712)), 0, 4))) = r9
	yf = *J(p.Add(a, v(u(c))+908))
	*J(p.Add(a, v(u(c))+704)) = yf
	sa = Fn15421(m, bb)
	a = m.M
	sb = m.ExcPending
	if sb != 0 {
		goto c
	}
	goto b
cp:
	r0 = i(*S(p.Add(a, v(u(c))+715)))
	if -1 < r0 {
		goto cq
	}
	r1 = *I(p.Add(a, v(u(c))+704))
	r2 = *I(p.Add(a, v(u(c))+712))
	Fn9018(m, r1, r2&2147483647)
	a = m.M
cq:
	r3 = *I(p.Add(a, base.MemoryEA(m, v(u(c+916)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+712)), 0, 4))) = r3
	ye = *J(p.Add(a, v(u(c))+908))
	*J(p.Add(a, v(u(c))+704)) = ye
	r4 = Fn15197(m, bc)
	a = m.M
	r5 = m.ExcPending
	if r5 != 0 {
		goto c
	}
	goto b
cr:
	rU = i(*S(p.Add(a, v(u(c))+715)))
	if -1 < rU {
		goto cs
	}
	rV = *I(p.Add(a, v(u(c))+704))
	rW = *I(p.Add(a, v(u(c))+712))
	Fn9018(m, rV, rW&2147483647)
	a = m.M
cs:
	rX = *I(p.Add(a, base.MemoryEA(m, v(u(c+916)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+712)), 0, 4))) = rX
	yd = *J(p.Add(a, v(u(c))+908))
	*J(p.Add(a, v(u(c))+704)) = yd
	rY = Fn15421(m, be)
	a = m.M
	rZ = m.ExcPending
	if rZ != 0 {
		goto c
	}
	goto b
ct:
	rO = i(*S(p.Add(a, v(u(c))+715)))
	if -1 < rO {
		goto cu
	}
	rP = *I(p.Add(a, v(u(c))+704))
	rQ = *I(p.Add(a, v(u(c))+712))
	Fn9018(m, rP, rQ&2147483647)
	a = m.M
cu:
	rR = *I(p.Add(a, base.MemoryEA(m, v(u(c+916)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+712)), 0, 4))) = rR
	yc = *J(p.Add(a, v(u(c))+908))
	*J(p.Add(a, v(u(c))+704)) = yc
	rS = Fn15421(m, bf)
	a = m.M
	rT = m.ExcPending
	if rT != 0 {
		goto c
	}
	goto b
cv:
	rF = i(*S(p.Add(a, v(u(c))+715)))
	if -1 < rF {
		goto cw
	}
	rG = *I(p.Add(a, v(u(c))+704))
	rH = *I(p.Add(a, v(u(c))+712))
	Fn9018(m, rG, rH&2147483647)
	a = m.M
cw:
	rI = *I(p.Add(a, base.MemoryEA(m, v(u(c+904)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+712)), 0, 4))) = rI
	yb = *J(p.Add(a, v(u(c))+896))
	*J(p.Add(a, v(u(c))+704)) = yb
	rJ = Fn15421(m, bD)
	a = m.M
	rK = m.ExcPending
	if rK != 0 {
		goto c
	}
	rL = i(*S(p.Add(a, v(u(f))+11)))
	if -1 < rL {
		goto b
	}
	rM = *I(p.Add(a, u(f)))
	rN = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, rM, rN&2147483647)
	a = m.M
	goto b
i:
	rB = i(*S(p.Add(a, v(u(c))+715)))
	if -1 < rB {
		goto cx
	}
	*I(p.Add(a, v(u(c))+708)) = 0
	rC = *I(p.Add(a, v(u(c))+704))
	gD = rC
cy:
	rE = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(gD)), 0, 1))) = b(rE)
	bH = 1
	goto H
j:
	*B(p.Add(a, v(u(c))+764)) = b(az)
	ry = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < ry {
		goto i
	}
	rz = *I(p.Add(a, u(f)))
	rA = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, rz, rA&2147483647)
	a = m.M
	goto i
cz:
	rs = i(*S(p.Add(a, v(u(c))+715)))
	if -1 < rs {
		goto cA
	}
	rt = *I(p.Add(a, v(u(c))+704))
	ru = *I(p.Add(a, v(u(c))+712))
	Fn9018(m, rt, ru&2147483647)
	a = m.M
cA:
	rv = *I(p.Add(a, base.MemoryEA(m, v(u(c+916)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+712)), 0, 4))) = rv
	ya = *J(p.Add(a, v(u(c))+908))
	*J(p.Add(a, v(u(c))+704)) = ya
	rw = Fn15421(m, bF)
	a = m.M
	rx = m.ExcPending
	if rx != 0 {
		goto c
	}
	goto b
cB:
	rm = i(*S(p.Add(a, v(u(c))+715)))
	if -1 < rm {
		goto cC
	}
	rn = *I(p.Add(a, v(u(c))+704))
	ro = *I(p.Add(a, v(u(c))+712))
	Fn9018(m, rn, ro&2147483647)
	a = m.M
cC:
	rp = *I(p.Add(a, base.MemoryEA(m, v(u(c+916)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+712)), 0, 4))) = rp
	x9 = *J(p.Add(a, v(u(c))+908))
	*J(p.Add(a, v(u(c))+704)) = x9
	rq = Fn15197(m, bG)
	a = m.M
	rr = m.ExcPending
	if rr != 0 {
		goto c
	}
	goto b
cD:
	rl = 0
	*B(p.Add(a, v(u(c))+764)) = b(rl)
	goto i
a:
	rh = i(m.ExcTag)
	x8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ri = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 891, 1))))
	if -1 < ri {
		goto cE
	}
	rj = *I(p.Add(a, v(u(c))+880))
	rk = *I(p.Add(a, v(u(c))+888))
	Fn9018(m, rj, rk&2147483647)
	a = m.M
cE:
	{
		m.ExcTag = u(rh)
		m.ExcVals[0] = v(x8)
		m.ExcPending = 1
	}
	goto c
bf:
	n = 1182569
	goto d
be:
	n = 1182661
	goto d
bd:
	n = 1193202
	goto d
bc:
	n = 1193172
	goto d
bb:
	n = 1283635
	goto d
ba:
	n = 1251504
	goto d
a9:
	n = 1251460
	goto d
a8:
	n = 1251424
	goto d
a7:
	n = 1310455
	goto d
a6:
	n = 1251532
	goto d
a5:
	n = 1124916
	goto d
a4:
	n = 1193758
	goto d
a3:
	n = 1193805
	goto d
a2:
	n = 1193724
	goto d
a1:
	n = 1261865
	goto d
a0:
	n = 1155746
	goto d
m:
	ks = i(m.ExcTag)
	xL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn8950(m, 17904660)
	a = m.M
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	{
		m.ExcTag = u(ks)
		m.ExcVals[0] = v(xL)
		m.ExcPending = 1
	}
	goto a
bg:
	jl = *I(p.Add(a, v(u(c))+832))
	if jl != 1 {
		goto J
	}
	jm = *I(p.Add(a, u(am)))
	aZ = i(*S(p.Add(a, v(u(c))+847)))
	jn = base.B2i32(aZ < 0)
	if aZ < 0 {
		goto cF
	}
	a0 = am
cG:
	jo = *I(p.Add(a, v(u(c))+840))
	if aZ < 0 {
		goto cH
	}
	a1 = aZ
cI:
	bR = a0 + a1
	if a1 < 1 {
		goto ai
	}
	L = a1
	N = a0
cJ:
	dC = 0
	if N&3 == dC {
		goto aj
	}
	if L == 0 {
		goto aj
	}
	jp = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	if jp != 58 {
		goto cK
	}
	ar = N
	as = L
q:
	a4 = ar
	dO = as
cL:
	jv = i(*B(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 1))))
	if jv != 58 {
		goto cM
	}
	aK = a4
cN:
	if aK == 0 {
		goto ai
	}
	jw = i(*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 1))))
	if jw == 58 {
		bV = aK
		goto cO
	}
	dQ = aK + 1
	dR = bR - dQ
	if 0 < dR {
		L = dR
		N = dQ
		goto cJ
	}
ai:
	bV = bR
cO:
	if bV == bR {
		goto cP
	}
	dS = bV - a0
cQ:
	o = Fn7955(m, c+976, am, 0, dS, c+192)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	dT = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aL = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	jy = base.B2i32(aL < 0)
	if aL < 0 {
		goto cR
	}
	bW = o
cS:
	jz = *I(p.Add(a, v(u(o))+4))
	if aL < 0 {
		goto cT
	}
	dU = aL
cU:
	switch dU + -4 {
	case 0:
		goto cV
	case 1:
		goto cW
	default:
	}
ak:
	s = Fn15420(m, c+192)
	a = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto K
	}
	jK = *I(p.Add(a, v(u(o))+4))
	a5 = i(*S(p.Add(a, v(u(o))+11)))
	jL = base.B2i32(a5 < 0)
	if a5 < 0 {
		goto cX
	}
	d1 = a5
cY:
	if d1 == 0 {
		goto al
	}
	jM = *I(p.Add(a, u(o)))
	if a5 < 0 {
		goto cZ
	}
	d2 = o
c0:
	jN = i(*B(p.Add(a, base.MemoryEA(m, v(u(d2)), 0, 1))))
	if jN != 123 {
		goto al
	}
	jO = Fn9639(m, s, 1476803, 25)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto r
	}
	jQ = *I(p.Add(a, v(u(c))+880))
	a6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 891, 1))))
	jR = base.B2i32(a6 < 0)
	if a6 < 0 {
		goto c1
	}
	d3 = c + 880
c2:
	jS = *I(p.Add(a, v(u(c))+884))
	if a6 < 0 {
		goto c3
	}
	d4 = a6
c4:
	jT = Fn9639(m, jO, d3, d4)
	a = m.M
	jU = m.ExcPending
	if jU != 0 {
		goto r
	}
	jV = Fn9639(m, jT, 1514931, 5)
	a = m.M
	jW = m.ExcPending
	if jW != 0 {
		goto r
	}
al:
	jX = Fn9639(m, s, 867622, 27)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto r
	}
	Fn15195(m, c+944, s+4, c+908)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto r
	}
	j7 = i(*S(p.Add(a, v(u(c))+715)))
	if -1 < j7 {
		goto c5
	}
	j8 = *I(p.Add(a, v(u(c))+704))
	j9 = *I(p.Add(a, v(u(c))+712))
	Fn9018(m, j8, j9&2147483647)
	a = m.M
c5:
	ka = *I(p.Add(a, base.MemoryEA(m, v(u(c+952)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+712)), 0, 4))) = ka
	xI = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 944, 8)))
	*J(p.Add(a, v(u(c))+704)) = xI
	d5 = *I(p.Add(a, base.MemoryEA(m, 0, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = d5
	kb = *I(p.Add(a, base.MemoryEA(m, v(u(d5+-12)), 0, 4)))
	kc = *I(p.Add(a, base.MemoryEA(m, 12, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(s+kb)), 0, 4))) = kc
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4))) = 9686584
	kd = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 47, 1))))
	if -1 < kd {
		goto c6
	}
	ke = *I(p.Add(a, v(u(s))+36))
	kf = *I(p.Add(a, v(u(s))+44))
	Fn9018(m, ke, kf&2147483647)
	a = m.M
c6:
	*I(p.Add(a, v(u(s))+4)) = 9686480
	kg = Fn8423(m, s+8)
	a = m.M
	kh = m.ExcPending
	if kh != 0 {
		goto m
	}
	ki = Fn8075(m, s+56)
	a = m.M
	kj = m.ExcPending
	if kj != 0 {
		goto m
	}
	kk = i(*S(p.Add(a, v(u(o))+11)))
	if -1 < kk {
		goto b
	}
	kl = *I(p.Add(a, u(o)))
	km = *I(p.Add(a, v(u(o))+8))
	Fn9018(m, kl, km&2147483647)
	a = m.M
	goto b
n:
	jh = i(m.ExcTag)
	xF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if c+192 == ap {
		goto c7
	}
	aq = ap + -12
c8:
	ji = i(*S(p.Add(a, base.MemoryEA(m, v(u(aq+11)), 0, 1))))
	if -1 < ji {
		goto c9
	}
	jj = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	jk = *I(p.Add(a, base.MemoryEA(m, v(u(aq+8)), 0, 4)))
	Fn9018(m, jj, jk&2147483647)
	a = m.M
c9:
	if aq != c+192 {
		aq = aq + -12
		goto c8
	}
c7:
	{
		m.ExcTag = u(jh)
		m.ExcVals[0] = v(xF)
		m.ExcPending = 1
	}
	goto m
J:
	jC = Fn9696(m, c+720, am)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	bZ = 1
	jE = i(*B(p.Add(a, v(u(c))+744)))
	if jE != bZ {
		bH = bZ
		goto H
	}
	jF = i(*S(p.Add(a, v(u(c))+743)))
	if -1 < jF {
		goto da
	}
	jG = *I(p.Add(a, v(u(c))+732))
	jH = *I(p.Add(a, v(u(c))+740))
	Fn9018(m, jG, jH&2147483647)
	a = m.M
da:
	jI = 0
	*B(p.Add(a, v(u(c))+744)) = b(jI)
	bH = bZ
	goto H
cF:
	a0 = jm
	goto cG
cH:
	a1 = jo
	goto cI
L:
	aK = 0
	goto cN
h:
	if al == 0 {
		goto L
	}
	jt = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if jt == 58 {
		bU = z
		a3 = A
		goto am
	}
	if u(A) < 4 {
		bU = z
		a3 = A
		goto am
	}
	a2 = z
	bS = A
db:
	ju = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4)))
	dL = ju ^ 976894522
	dM = -2139062144
	if (16843008-dL|dL)&dM != dM {
		ar = a2
		as = bS
		goto q
	}
	dN = a2 + 4
	bT = bS + -4
	if 3 < u(bT) {
		a2 = dN
		bS = bT
		goto db
	}
	bU = dN
	a3 = bT
am:
	if a3 == 0 {
		goto L
	}
	ar = bU
	as = a3
	goto q
aj:
	al = base.B2i32(L != dC)
	z = N
	A = L
	goto h
cK:
	aE = L + -1
	dD = 0
	dE = base.B2i32(aE != dD)
	aF = N + 1
	if aF&3 == dD {
		al = dE
		z = aF
		A = aE
		goto h
	}
	if aE == 0 {
		al = dE
		z = aF
		A = aE
		goto h
	}
	jq = i(*B(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 1))))
	if jq == 58 {
		ar = aF
		as = aE
		goto q
	}
	aG = L + -2
	dF = 0
	dG = base.B2i32(aG != dF)
	aH = N + 2
	if aH&3 == dF {
		al = dG
		z = aH
		A = aG
		goto h
	}
	if aG == 0 {
		al = dG
		z = aH
		A = aG
		goto h
	}
	jr = i(*B(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 1))))
	if jr == 58 {
		ar = aH
		as = aG
		goto q
	}
	aI = L + -3
	dH = 0
	dI = base.B2i32(aI != dH)
	dJ = 3
	aJ = N + dJ
	if aJ&dJ == dH {
		al = dI
		z = aJ
		A = aI
		goto h
	}
	if aI == 0 {
		al = dI
		z = aJ
		A = aI
		goto h
	}
	js = i(*B(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 1))))
	if js == 58 {
		ar = aJ
		as = aI
		goto q
	}
	dK = L + -4
	al = base.B2i32(dK != 0)
	z = N + 4
	A = dK
	goto h
cM:
	dP = dO + -1
	if dP != 0 {
		a4 = a4 + 1
		dO = dP
		goto cL
	}
	goto L
cP:
	dS = -1
	goto cQ
cR:
	bW = dT
	goto cS
an:
	if -1 < aL {
		goto J
	}
	jB = *I(p.Add(a, v(u(o))+8))
	Fn9018(m, dT, jB&2147483647)
	a = m.M
	goto J
cV:
	jA = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 0, 4)))
	if jA != 1886680168 {
		goto ak
	}
	goto an
cW:
	bX = bW
	bY = 123088
	dV = 5
dc:
	dW = i(*B(p.Add(a, base.MemoryEA(m, v(u(bX)), 0, 1))))
	dX = i(*B(p.Add(a, base.MemoryEA(m, v(u(bY)), 0, 1))))
	if dW != dX {
		goto dd
	}
	dY = 1
	dZ = dV + -1
	if dZ != 0 {
		bX = bX + dY
		bY = bY + dY
		dV = dZ
		goto dc
	}
	d0 = 0
de:
	if d0 == 0 {
		goto an
	}
	goto ak
cT:
	dU = jz
	goto cU
dd:
	d0 = dW - dX
	goto de
K:
	j3 = i(m.ExcTag)
	xH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	j4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < j4 {
		goto df
	}
	j5 = *I(p.Add(a, u(o)))
	j6 = *I(p.Add(a, v(u(o))+8))
	Fn9018(m, j5, j6&2147483647)
	a = m.M
df:
	{
		m.ExcTag = u(j3)
		m.ExcVals[0] = v(xH)
		m.ExcPending = 1
	}
	goto a
r:
	j0 = i(m.ExcTag)
	xG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	j1 = Fn15421(m, s)
	a = m.M
	j2 = m.ExcPending
	if j2 != 0 {
		goto K
	}
	{
		m.ExcTag = u(j0)
		m.ExcVals[0] = v(xG)
		m.ExcPending = 1
	}
	goto K
cX:
	d1 = jK
	goto cY
cZ:
	d2 = jM
	goto c0
c1:
	d3 = jQ
	goto c2
c3:
	d4 = jS
	goto c4
bh:
	ko = i(m.ExcTag)
	xK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b0 = 60
dg:
	b1 = c + 192 + b0
	d6 = -1
	kp = i(*S(p.Add(a, base.MemoryEA(m, v(u(b1+d6)), 0, 1))))
	if d6 < kp {
		goto dh
	}
	kq = *I(p.Add(a, base.MemoryEA(m, v(u(b1+-12)), 0, 4)))
	kr = *I(p.Add(a, base.MemoryEA(m, v(u(b1+-4)), 0, 4)))
	Fn9018(m, kq, kr&2147483647)
	a = m.M
dh:
	d7 = b0 + -12
	if d7 != 0 {
		b0 = d7
		goto dg
	}
	{
		m.ExcTag = u(ko)
		m.ExcVals[0] = v(xK)
		m.ExcPending = 1
	}
	goto m
bk:
	ea = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if ea == 0 {
		goto ao
	}
	eb = *I(p.Add(a, v(u(c))+784))
	aM = eb
di:
	kD = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 16, 4)))
	kE = i(*H(p.Add(a, base.MemoryEA(m, v(u(aM)), 22, 2))))
	if kE&4096 != 0 {
		goto dj
	}
	ec = kD
dk:
	an = Fn9646(m, c+908, ec)
	a = m.M
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	kG = Fn25610(m, 17904640, an)
	a = m.M
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	if kG != 0 {
		goto dl
	}
	t = Fn15194(m, c+192)
	a = m.M
	kI = m.ExcPending
	if kI != 0 {
		goto M
	}
	kJ = Fn9639(m, t+8, 1537005, 22)
	a = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto N
	}
	kL = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	a7 = i(*S(p.Add(a, v(u(c))+919)))
	kM = base.B2i32(a7 < 0)
	if a7 < 0 {
		goto dm
	}
	ed = an
dn:
	kN = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 4, 4)))
	if a7 < 0 {
		goto do
	}
	ee = a7
dp:
	kO = Fn9639(m, kJ, ed, ee)
	a = m.M
	kP = m.ExcPending
	if kP != 0 {
		goto N
	}
	Fn15195(m, c+896, t+12, c+1039)
	a = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto N
	}
	goto cc
ao:
	eg = c + 1024
	k1 = m.G0
	eh = 32
	O = k1 - eh
	m.G0 = O
	k2 = Fn9478(m, eg)
	a = m.M
	ei = O + 24
	hd = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(ei)), 0, 8))) = hd
	*I(p.Add(a, u(ei))) = eg
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 8))) = hd
	k3 = 1029
	*H(p.Add(a, base.MemoryEA(m, v(u(O)), 30, 2))) = h(k3)
	*J(p.Add(a, v(u(O))+8)) = base.I64_extend_i32_u(k2)
	Fn17639(m, O+4, d, O+8)
	a = m.M
	k4 = *I(p.Add(a, v(u(O))+4))
	m.G0 = O + eh
	k5 = *I(p.Add(a, v(u(c))+784))
	k6 = *I(p.Add(a, u(d)))
	if k4 != k5+k6*48 {
		goto dq
	}
	k7 = Fn7950(m, c+704, 1502025, 45)
	a = m.M
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	goto b
dj:
	ec = aM
	goto dk
dl:
	kY = i(*S(p.Add(a, v(u(c))+919)))
	if -1 < kY {
		goto dr
	}
	kZ = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	k0 = *I(p.Add(a, v(u(c))+916))
	Fn9018(m, kZ, k0&2147483647)
	a = m.M
dr:
	ef = aM + 48
	if ef != eb+ea*48 {
		aM = ef
		goto di
	}
	goto ao
M:
	kU = i(m.ExcTag)
	xN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	kV = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 919, 1))))
	if -1 < kV {
		goto ds
	}
	kW = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	kX = *I(p.Add(a, v(u(c))+916))
	Fn9018(m, kW, kX&2147483647)
	a = m.M
ds:
	{
		m.ExcTag = u(kU)
		m.ExcVals[0] = v(xN)
		m.ExcPending = 1
	}
	goto a
N:
	kR = i(m.ExcTag)
	xM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	kS = Fn15197(m, t)
	a = m.M
	kT = m.ExcPending
	if kT != 0 {
		goto M
	}
	{
		m.ExcTag = u(kR)
		m.ExcVals[0] = v(xM)
		m.ExcPending = 1
	}
	goto M
dm:
	ed = kL
	goto dn
do:
	ee = kN
	goto dp
dq:
	ej = c + 1024
	k9 = m.G0
	P = k9 - 32
	m.G0 = P
	la = Fn9478(m, ej)
	a = m.M
	ek = P + 16
	he = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(ek)), 0, 8))) = he
	*I(p.Add(a, u(ek))) = ej
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 8))) = he
	lb = 1029
	*H(p.Add(a, base.MemoryEA(m, v(u(P)), 22, 2))) = h(lb)
	*J(p.Add(a, u(P))) = base.I64_extend_i32_u(la)
	Fn17639(m, P+28, d, P)
	a = m.M
	el = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 28, 4)))
	lc = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	ld = *I(p.Add(a, u(d)))
	if el == lc+ld*48 {
		goto dt
	}
	en = el + 24
du:
	m.G0 = P + 32
	le = i(*B(p.Add(a, base.MemoryEA(m, v(u(en)), 23, 1))))
	if le&4 != 0 {
		goto dv
	}
	w = Fn15194(m, c+192)
	a = m.M
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	lg = Fn9639(m, w+8, 1510162, 17)
	a = m.M
	lh = m.ExcPending
	if lh != 0 {
		goto x
	}
	eo = c + 1024
	li = Fn9478(m, eo)
	a = m.M
	lj = Fn9639(m, lg, eo, li)
	a = m.M
	lk = m.ExcPending
	if lk != 0 {
		goto x
	}
	ll = Fn9639(m, lj, 349148, 17)
	a = m.M
	lm = m.ExcPending
	if lm != 0 {
		goto x
	}
	Fn15195(m, c+908, w+12, c+896)
	a = m.M
	ln = m.ExcPending
	if ln != 0 {
		goto x
	}
	goto cf
dt:
	b4 = m.G1
	em = b4 + 400
	cR = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(em)), 0, 8))) = cR
	*J(p.Add(a, base.MemoryEA(m, v(u(b4+416)), 0, 8))) = cR
	*J(p.Add(a, base.MemoryEA(m, v(u(b4+408)), 0, 8))) = cR
	en = em
	goto du
dv:
	ep = c + 1024
	lr = m.G0
	Q = lr - 32
	m.G0 = Q
	ls = Fn9478(m, ep)
	a = m.M
	eq = Q + 16
	hf = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(eq)), 0, 8))) = hf
	*I(p.Add(a, u(eq))) = ep
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 8))) = hf
	lt = 1029
	*H(p.Add(a, base.MemoryEA(m, v(u(Q)), 22, 2))) = h(lt)
	*J(p.Add(a, u(Q))) = base.I64_extend_i32_u(ls)
	Fn17639(m, Q+28, d, Q)
	a = m.M
	er = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 28, 4)))
	lu = *I(p.Add(a, v(u(d))+16))
	lv = *I(p.Add(a, u(d)))
	if er == lu+lv*48 {
		goto dw
	}
	a8 = er + 24
dx:
	m.G0 = Q + 32
	lw = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 16, 4)))
	lx = i(*H(p.Add(a, base.MemoryEA(m, v(u(a8)), 22, 2))))
	if lx&4096 != 0 {
		goto dy
	}
	et = lw
dz:
	ly = Fn7951(m, c+720, et)
	a = m.M
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	eu = c + 1008
	lA = m.G0
	ev = 32
	R = lA - ev
	m.G0 = R
	lB = Fn9478(m, eu)
	a = m.M
	ew = R + 24
	hg = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(ew)), 0, 8))) = hg
	*I(p.Add(a, u(ew))) = eu
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 16, 8))) = hg
	lC = 1029
	*H(p.Add(a, base.MemoryEA(m, v(u(R)), 30, 2))) = h(lC)
	*J(p.Add(a, v(u(R))+8)) = base.I64_extend_i32_u(lB)
	Fn17639(m, R+4, d, R+8)
	a = m.M
	lD = *I(p.Add(a, v(u(R))+4))
	m.G0 = R + ev
	lE = *I(p.Add(a, v(u(c))+784))
	lF = *I(p.Add(a, u(d)))
	if lD == lE+lF*48 {
		goto ap
	}
	lG = *I(p.Add(a, v(u(c))+848))
	if lG != 0 {
		goto dA
	}
	y = Fn15420(m, c+192)
	a = m.M
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	lI = Fn9639(m, y, 1510123, 15)
	a = m.M
	lJ = m.ExcPending
	if lJ != 0 {
		goto y
	}
	ex = c + 1008
	lK = Fn9478(m, ex)
	a = m.M
	lL = Fn9639(m, lI, ex, lK)
	a = m.M
	lM = m.ExcPending
	if lM != 0 {
		goto y
	}
	lN = Fn9639(m, lL, 381326, 21)
	a = m.M
	lO = m.ExcPending
	if lO != 0 {
		goto y
	}
	Fn15195(m, c+908, y+4, c+896)
	a = m.M
	lP = m.ExcPending
	if lP != 0 {
		goto y
	}
	goto ci
x:
	lo = i(m.ExcTag)
	xO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	lp = Fn15197(m, w)
	a = m.M
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	{
		m.ExcTag = u(lo)
		m.ExcVals[0] = v(xO)
		m.ExcPending = 1
	}
	goto a
dw:
	b5 = m.G1
	es = b5 + 400
	cS = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(es)), 0, 8))) = cS
	*J(p.Add(a, base.MemoryEA(m, v(u(b5+416)), 0, 8))) = cS
	*J(p.Add(a, base.MemoryEA(m, v(u(b5+408)), 0, 8))) = cS
	a8 = es
	goto dx
dy:
	et = a8
	goto dz
ap:
	eJ = c + 976
	mo = m.G0
	eK = 32
	W = mo - eK
	m.G0 = W
	mp = Fn9478(m, eJ)
	a = m.M
	eL = W + 24
	hj = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(eL)), 0, 8))) = hj
	*I(p.Add(a, u(eL))) = eJ
	*J(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 8))) = hj
	mq = 1029
	*H(p.Add(a, base.MemoryEA(m, v(u(W)), 30, 2))) = h(mq)
	*J(p.Add(a, v(u(W))+8)) = base.I64_extend_i32_u(mp)
	Fn17639(m, W+4, d, W+8)
	a = m.M
	mr = *I(p.Add(a, v(u(W))+4))
	m.G0 = W + eK
	ms = *I(p.Add(a, v(u(c))+784))
	mt = *I(p.Add(a, u(d)))
	if mr == ms+mt*48 {
		goto aq
	}
	mu = *I(p.Add(a, v(u(c))+848))
	if mu != 0 {
		goto dB
	}
	bb = Fn15420(m, c+192)
	a = m.M
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	mw = Fn9639(m, bb, 1510123, 15)
	a = m.M
	mx = m.ExcPending
	if mx != 0 {
		goto z
	}
	eM = c + 976
	my = Fn9478(m, eM)
	a = m.M
	mz = Fn9639(m, mw, eM, my)
	a = m.M
	mA = m.ExcPending
	if mA != 0 {
		goto z
	}
	mB = Fn9639(m, mz, 381326, 21)
	a = m.M
	mC = m.ExcPending
	if mC != 0 {
		goto z
	}
	Fn15195(m, c+908, bb+4, c+896)
	a = m.M
	mD = m.ExcPending
	if mD != 0 {
		goto z
	}
	goto cn
dA:
	ey = c + 1008
	lT = m.G0
	T = lT - 32
	m.G0 = T
	lU = Fn9478(m, ey)
	a = m.M
	ez = T + 16
	hh = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(ez)), 0, 8))) = hh
	*I(p.Add(a, u(ez))) = ey
	*J(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 8))) = hh
	lV = 1029
	*H(p.Add(a, base.MemoryEA(m, v(u(T)), 22, 2))) = h(lV)
	*J(p.Add(a, u(T))) = base.I64_extend_i32_u(lU)
	Fn17639(m, T+28, d, T)
	a = m.M
	eA = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 28, 4)))
	lW = *I(p.Add(a, v(u(d))+16))
	lX = *I(p.Add(a, u(d)))
	if eA == lW+lX*48 {
		goto dC
	}
	eC = eA + 24
dD:
	m.G0 = T + 32
	lY = i(*B(p.Add(a, base.MemoryEA(m, v(u(eC)), 23, 1))))
	if lY&4 != 0 {
		goto dE
	}
	a9 = Fn15194(m, c+192)
	a = m.M
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	l4 = Fn9639(m, a9+8, 1510162, 17)
	a = m.M
	l5 = m.ExcPending
	if l5 != 0 {
		goto A
	}
	eD = c + 1008
	l6 = Fn9478(m, eD)
	a = m.M
	l7 = Fn9639(m, l4, eD, l6)
	a = m.M
	l8 = m.ExcPending
	if l8 != 0 {
		goto A
	}
	l9 = Fn9639(m, l7, 349148, 17)
	a = m.M
	ma = m.ExcPending
	if ma != 0 {
		goto A
	}
	Fn15195(m, c+908, a9+12, c+896)
	a = m.M
	mb = m.ExcPending
	if mb != 0 {
		goto A
	}
	goto cl
y:
	lQ = i(m.ExcTag)
	xP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	lR = Fn15421(m, y)
	a = m.M
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	{
		m.ExcTag = u(lQ)
		m.ExcVals[0] = v(xP)
		m.ExcPending = 1
	}
	goto a
dC:
	b6 = m.G1
	eB = b6 + 400
	cT = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(eB)), 0, 8))) = cT
	*J(p.Add(a, base.MemoryEA(m, v(u(b6+416)), 0, 8))) = cT
	*J(p.Add(a, base.MemoryEA(m, v(u(b6+408)), 0, 8))) = cT
	eC = eB
	goto dD
dE:
	eE = c + 1008
	mf = m.G0
	V = mf - 32
	m.G0 = V
	mg = Fn9478(m, eE)
	a = m.M
	eF = V + 16
	hi = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(eF)), 0, 8))) = hi
	*I(p.Add(a, u(eF))) = eE
	*J(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 8))) = hi
	mh = 1029
	*H(p.Add(a, base.MemoryEA(m, v(u(V)), 22, 2))) = h(mh)
	*J(p.Add(a, u(V))) = base.I64_extend_i32_u(mg)
	Fn17639(m, V+28, d, V)
	a = m.M
	eG = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 28, 4)))
	mi = *I(p.Add(a, v(u(d))+16))
	mj = *I(p.Add(a, u(d)))
	if eG == mi+mj*48 {
		goto dF
	}
	ba = eG + 24
dG:
	m.G0 = V + 32
	mk = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 16, 4)))
	ml = i(*H(p.Add(a, base.MemoryEA(m, v(u(ba)), 22, 2))))
	if ml&4096 != 0 {
		goto dH
	}
	eI = mk
dI:
	*I(p.Add(a, v(u(c))+192)) = eI
	mm = Fn25612(m, dx, c+192)
	a = m.M
	mn = m.ExcPending
	if mn != 0 {
		goto a
	}
	goto ap
A:
	mc = i(m.ExcTag)
	xQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	md = Fn15197(m, a9)
	a = m.M
	me = m.ExcPending
	if me != 0 {
		goto a
	}
	{
		m.ExcTag = u(mc)
		m.ExcVals[0] = v(xQ)
		m.ExcPending = 1
	}
	goto a
dF:
	b7 = m.G1
	eH = b7 + 400
	cU = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(eH)), 0, 8))) = cU
	*J(p.Add(a, base.MemoryEA(m, v(u(b7+416)), 0, 8))) = cU
	*J(p.Add(a, base.MemoryEA(m, v(u(b7+408)), 0, 8))) = cU
	ba = eH
	goto dG
dH:
	eI = ba
	goto dI
aq:
	eY = c + 944
	m8 = m.G0
	eZ = 32
	Z = m8 - eZ
	m.G0 = Z
	m9 = Fn9478(m, eY)
	a = m.M
	e0 = Z + 24
	hm = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e0)), 0, 8))) = hm
	*I(p.Add(a, u(e0))) = eY
	*J(p.Add(a, base.MemoryEA(m, v(u(Z)), 16, 8))) = hm
	na = 1029
	*H(p.Add(a, base.MemoryEA(m, v(u(Z)), 30, 2))) = h(na)
	*J(p.Add(a, v(u(Z))+8)) = base.I64_extend_i32_u(m9)
	Fn17639(m, Z+4, d, Z+8)
	a = m.M
	nb = *I(p.Add(a, v(u(Z))+4))
	m.G0 = Z + eZ
	nc = *I(p.Add(a, v(u(c))+784))
	nd = *I(p.Add(a, u(d)))
	if nb == nc+nd*48 {
		goto B
	}
	ne = *I(p.Add(a, v(u(c))+848))
	if ne != 0 {
		goto dJ
	}
	be = Fn15420(m, c+192)
	a = m.M
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	ng = Fn9639(m, be, 1510123, 15)
	a = m.M
	nh = m.ExcPending
	if nh != 0 {
		goto C
	}
	e1 = c + 944
	ni = Fn9478(m, e1)
	a = m.M
	nj = Fn9639(m, ng, e1, ni)
	a = m.M
	nk = m.ExcPending
	if nk != 0 {
		goto C
	}
	nl = Fn9639(m, nj, 381326, 21)
	a = m.M
	nm = m.ExcPending
	if nm != 0 {
		goto C
	}
	Fn15195(m, c+908, be+4, c+896)
	a = m.M
	nn = m.ExcPending
	if nn != 0 {
		goto C
	}
	goto cr
dB:
	eN = c + 976
	mH = m.G0
	X = mH - 32
	m.G0 = X
	mI = Fn9478(m, eN)
	a = m.M
	eO = X + 16
	hk = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(eO)), 0, 8))) = hk
	*I(p.Add(a, u(eO))) = eN
	*J(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 8))) = hk
	mJ = 1029
	*H(p.Add(a, base.MemoryEA(m, v(u(X)), 22, 2))) = h(mJ)
	*J(p.Add(a, u(X))) = base.I64_extend_i32_u(mI)
	Fn17639(m, X+28, d, X)
	a = m.M
	eP = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 28, 4)))
	mK = *I(p.Add(a, v(u(d))+16))
	mL = *I(p.Add(a, u(d)))
	if eP == mK+mL*48 {
		goto dK
	}
	eR = eP + 24
dL:
	m.G0 = X + 32
	mM = i(*B(p.Add(a, base.MemoryEA(m, v(u(eR)), 23, 1))))
	if mM&4 != 0 {
		goto dM
	}
	bc = Fn15194(m, c+192)
	a = m.M
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	mO = Fn9639(m, bc+8, 1510162, 17)
	a = m.M
	mP = m.ExcPending
	if mP != 0 {
		goto D
	}
	eS = c + 976
	mQ = Fn9478(m, eS)
	a = m.M
	mR = Fn9639(m, mO, eS, mQ)
	a = m.M
	mS = m.ExcPending
	if mS != 0 {
		goto D
	}
	mT = Fn9639(m, mR, 349148, 17)
	a = m.M
	mU = m.ExcPending
	if mU != 0 {
		goto D
	}
	Fn15195(m, c+908, bc+12, c+896)
	a = m.M
	mV = m.ExcPending
	if mV != 0 {
		goto D
	}
	goto cp
z:
	mE = i(m.ExcTag)
	xR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	mF = Fn15421(m, bb)
	a = m.M
	mG = m.ExcPending
	if mG != 0 {
		goto a
	}
	{
		m.ExcTag = u(mE)
		m.ExcVals[0] = v(xR)
		m.ExcPending = 1
	}
	goto a
dK:
	b8 = m.G1
	eQ = b8 + 400
	cV = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(eQ)), 0, 8))) = cV
	*J(p.Add(a, base.MemoryEA(m, v(u(b8+416)), 0, 8))) = cV
	*J(p.Add(a, base.MemoryEA(m, v(u(b8+408)), 0, 8))) = cV
	eR = eQ
	goto dL
dM:
	eT = c + 976
	mZ = m.G0
	Y = mZ - 32
	m.G0 = Y
	m0 = Fn9478(m, eT)
	a = m.M
	eU = Y + 16
	hl = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(eU)), 0, 8))) = hl
	*I(p.Add(a, u(eU))) = eT
	*J(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 8))) = hl
	m1 = 1029
	*H(p.Add(a, base.MemoryEA(m, v(u(Y)), 22, 2))) = h(m1)
	*J(p.Add(a, u(Y))) = base.I64_extend_i32_u(m0)
	Fn17639(m, Y+28, d, Y)
	a = m.M
	eV = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 28, 4)))
	m2 = *I(p.Add(a, v(u(d))+16))
	m3 = *I(p.Add(a, u(d)))
	if eV == m2+m3*48 {
		goto dN
	}
	bd = eV + 24
dO:
	m.G0 = Y + 32
	m4 = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 16, 4)))
	m5 = i(*H(p.Add(a, base.MemoryEA(m, v(u(bd)), 22, 2))))
	if m5&4096 != 0 {
		goto dP
	}
	eX = m4
dQ:
	m6 = Fn7951(m, dw, eX)
	a = m.M
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	goto aq
D:
	mW = i(m.ExcTag)
	xS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	mX = Fn15197(m, bc)
	a = m.M
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	{
		m.ExcTag = u(mW)
		m.ExcVals[0] = v(xS)
		m.ExcPending = 1
	}
	goto a
dN:
	b9 = m.G1
	eW = b9 + 400
	cW = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(eW)), 0, 8))) = cW
	*J(p.Add(a, base.MemoryEA(m, v(u(b9+416)), 0, 8))) = cW
	*J(p.Add(a, base.MemoryEA(m, v(u(b9+408)), 0, 8))) = cW
	bd = eW
	goto dO
dP:
	eX = bd
	goto dQ
B:
	fF = c + 928
	pu = m.G0
	fG = 32
	af = pu - fG
	m.G0 = af
	pv = Fn9478(m, fF)
	a = m.M
	fH = af + 24
	ht = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(fH)), 0, 8))) = ht
	*I(p.Add(a, u(fH))) = fF
	*J(p.Add(a, base.MemoryEA(m, v(u(af)), 16, 8))) = ht
	pw = 1029
	*H(p.Add(a, base.MemoryEA(m, v(u(af)), 30, 2))) = h(pw)
	*J(p.Add(a, v(u(af))+8)) = base.I64_extend_i32_u(pv)
	Fn17639(m, af+4, d, af+8)
	a = m.M
	px = *I(p.Add(a, v(u(af))+4))
	m.G0 = af + fG
	py = *I(p.Add(a, v(u(c))+784))
	pz = *I(p.Add(a, u(d)))
	if px == py+pz*48 {
		goto cD
	}
	fI = c + 928
	pA = m.G0
	ag = pA - 32
	m.G0 = ag
	pB = Fn9478(m, fI)
	a = m.M
	fJ = ag + 16
	hu = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(fJ)), 0, 8))) = hu
	*I(p.Add(a, u(fJ))) = fI
	*J(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 8))) = hu
	pC = 1029
	*H(p.Add(a, base.MemoryEA(m, v(u(ag)), 22, 2))) = h(pC)
	*J(p.Add(a, u(ag))) = base.I64_extend_i32_u(pB)
	Fn17639(m, ag+28, d, ag)
	a = m.M
	fK = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 28, 4)))
	pD = *I(p.Add(a, v(u(d))+16))
	pE = *I(p.Add(a, u(d)))
	if fK == pD+pE*48 {
		goto dR
	}
	fM = fK + 24
dS:
	m.G0 = ag + 32
	pF = i(*H(p.Add(a, base.MemoryEA(m, v(u(fM)), 22, 2))))
	fN = c + 928
	pG = m.G0
	ah = pG - 32
	m.G0 = ah
	pH = Fn9478(m, fN)
	a = m.M
	fO = ah + 16
	hv = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(fO)), 0, 8))) = hv
	*I(p.Add(a, u(fO))) = fN
	*J(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 8))) = hv
	pI = 1029
	*H(p.Add(a, base.MemoryEA(m, v(u(ah)), 22, 2))) = h(pI)
	*J(p.Add(a, u(ah))) = base.I64_extend_i32_u(pH)
	Fn17639(m, ah+28, d, ah)
	a = m.M
	fP = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 28, 4)))
	pJ = *I(p.Add(a, v(u(d))+16))
	pK = *I(p.Add(a, u(d)))
	if fP == pJ+pK*48 {
		goto dT
	}
	fR = fP + 24
dU:
	m.G0 = ah + 32
	fS = i(*H(p.Add(a, base.MemoryEA(m, v(u(fR)), 22, 2))))
	if pF&8 == 0 {
		goto dV
	}
	*B(p.Add(a, v(u(c))+764)) = b(base.B2i32(fS&65535 == 10))
	goto i
dJ:
	e2 = c + 944
	nr = m.G0
	aa = nr - 32
	m.G0 = aa
	ns = Fn9478(m, e2)
	a = m.M
	e3 = aa + 16
	hn = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e3)), 0, 8))) = hn
	*I(p.Add(a, u(e3))) = e2
	*J(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 8))) = hn
	nt = 1029
	*H(p.Add(a, base.MemoryEA(m, v(u(aa)), 22, 2))) = h(nt)
	*J(p.Add(a, u(aa))) = base.I64_extend_i32_u(ns)
	Fn17639(m, aa+28, d, aa)
	a = m.M
	e4 = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 28, 4)))
	nu = *I(p.Add(a, v(u(d))+16))
	nv = *I(p.Add(a, u(d)))
	if e4 == nu+nv*48 {
		goto dW
	}
	e6 = e4 + 24
dX:
	m.G0 = aa + 32
	nw = i(*B(p.Add(a, base.MemoryEA(m, v(u(e6)), 22, 1))))
	if nw&128 == 0 {
		goto ar
	}
	e7 = c + 944
	nx = m.G0
	ab = nx - 32
	m.G0 = ab
	ny = Fn9478(m, e7)
	a = m.M
	e8 = ab + 16
	ho = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e8)), 0, 8))) = ho
	*I(p.Add(a, u(e8))) = e7
	*J(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 8))) = ho
	nz = 1029
	*H(p.Add(a, base.MemoryEA(m, v(u(ab)), 22, 2))) = h(nz)
	*J(p.Add(a, u(ab))) = base.I64_extend_i32_u(ny)
	Fn17639(m, ab+28, d, ab)
	a = m.M
	e9 = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 28, 4)))
	nA = *I(p.Add(a, v(u(d))+16))
	nB = *I(p.Add(a, u(d)))
	if e9 == nA+nB*48 {
		goto dY
	}
	fb = e9 + 24
dZ:
	m.G0 = ab + 32
	hp = *J(p.Add(a, base.MemoryEA(m, v(u(fb)), 0, 8)))
	if -1 < hp {
		goto ar
	}
	bf = Fn15420(m, c+192)
	a = m.M
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	nD = Fn9639(m, bf, 1510162, 17)
	a = m.M
	nE = m.ExcPending
	if nE != 0 {
		goto k
	}
	fc = c + 944
	nF = Fn9478(m, fc)
	a = m.M
	nG = Fn9639(m, nD, fc, nF)
	a = m.M
	nH = m.ExcPending
	if nH != 0 {
		goto k
	}
	nI = Fn9639(m, nG, 1476939, 22)
	a = m.M
	nJ = m.ExcPending
	if nJ != 0 {
		goto k
	}
	nK = Fn8125(m, nI, hp)
	a = m.M
	nL = m.ExcPending
	if nL != 0 {
		goto k
	}
	nM = Fn9639(m, nK, 1475708, 1)
	a = m.M
	nN = m.ExcPending
	if nN != 0 {
		goto k
	}
	Fn15195(m, c+908, bf+4, c+896)
	a = m.M
	nO = m.ExcPending
	if nO != 0 {
		goto k
	}
	goto ct
C:
	no = i(m.ExcTag)
	xT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	np = Fn15421(m, be)
	a = m.M
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	{
		m.ExcTag = u(no)
		m.ExcVals[0] = v(xT)
		m.ExcPending = 1
	}
	goto a
dW:
	ca = m.G1
	e5 = ca + 400
	cX = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e5)), 0, 8))) = cX
	*J(p.Add(a, base.MemoryEA(m, v(u(ca+416)), 0, 8))) = cX
	*J(p.Add(a, base.MemoryEA(m, v(u(ca+408)), 0, 8))) = cX
	e6 = e5
	goto dX
ar:
	fd = c + 944
	nS = m.G0
	ac = nS - 32
	m.G0 = ac
	nT = Fn9478(m, fd)
	a = m.M
	fe = ac + 16
	hq = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(fe)), 0, 8))) = hq
	*I(p.Add(a, u(fe))) = fd
	*J(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 8))) = hq
	nU = 1029
	*H(p.Add(a, base.MemoryEA(m, v(u(ac)), 22, 2))) = h(nU)
	*J(p.Add(a, u(ac))) = base.I64_extend_i32_u(nT)
	Fn17639(m, ac+28, d, ac)
	a = m.M
	ff = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 28, 4)))
	nV = *I(p.Add(a, v(u(d))+16))
	nW = *I(p.Add(a, u(d)))
	if ff == nV+nW*48 {
		goto d0
	}
	fh = ff + 24
d1:
	m.G0 = ac + 32
	nX = i(*H(p.Add(a, base.MemoryEA(m, v(u(fh)), 22, 2))))
	fi = c + 944
	nY = m.G0
	ad = nY - 32
	m.G0 = ad
	nZ = Fn9478(m, fi)
	a = m.M
	fj = ad + 16
	hr = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(fj)), 0, 8))) = hr
	*I(p.Add(a, u(fj))) = fi
	*J(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 8))) = hr
	n0 = 1029
	*H(p.Add(a, base.MemoryEA(m, v(u(ad)), 22, 2))) = h(n0)
	*J(p.Add(a, u(ad))) = base.I64_extend_i32_u(nZ)
	Fn17639(m, ad+28, d, ad)
	a = m.M
	fk = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 28, 4)))
	n1 = *I(p.Add(a, v(u(d))+16))
	n2 = *I(p.Add(a, u(d)))
	if fk == n1+n2*48 {
		goto d2
	}
	ce = fk + 24
d3:
	m.G0 = ad + 32
	if nX&256 == 0 {
		goto d4
	}
	xV = *J(p.Add(a, base.MemoryEA(m, v(u(ce)), 0, 8)))
	*U(p.Add(a, v(u(c))+760)) = u(xV)
	goto B
dY:
	cb = m.G1
	fa = cb + 400
	cY = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(fa)), 0, 8))) = cY
	*J(p.Add(a, base.MemoryEA(m, v(u(cb+416)), 0, 8))) = cY
	*J(p.Add(a, base.MemoryEA(m, v(u(cb+408)), 0, 8))) = cY
	fb = fa
	goto dZ
k:
	nP = i(m.ExcTag)
	xU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	nQ = Fn15421(m, bf)
	a = m.M
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	{
		m.ExcTag = u(nP)
		m.ExcVals[0] = v(xU)
		m.ExcPending = 1
	}
	goto a
d0:
	cc = m.G1
	fg = cc + 400
	cZ = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(fg)), 0, 8))) = cZ
	*J(p.Add(a, base.MemoryEA(m, v(u(cc+416)), 0, 8))) = cZ
	*J(p.Add(a, base.MemoryEA(m, v(u(cc+408)), 0, 8))) = cZ
	fh = fg
	goto d1
d2:
	cd = m.G1
	fl = cd + 400
	c0 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(fl)), 0, 8))) = c0
	*J(p.Add(a, base.MemoryEA(m, v(u(cd+416)), 0, 8))) = c0
	*J(p.Add(a, base.MemoryEA(m, v(u(cd+408)), 0, 8))) = c0
	ce = fl
	goto d3
d4:
	n3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ce)), 23, 1))))
	if n3&4 == 0 {
		goto d5
	}
	fm = c + 944
	n4 = m.G0
	ae = n4 - 32
	m.G0 = ae
	n5 = Fn9478(m, fm)
	a = m.M
	fn = ae + 16
	hs = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(fn)), 0, 8))) = hs
	*I(p.Add(a, u(fn))) = fm
	*J(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 8))) = hs
	n6 = 1029
	*H(p.Add(a, base.MemoryEA(m, v(u(ae)), 22, 2))) = h(n6)
	*J(p.Add(a, u(ae))) = base.I64_extend_i32_u(n5)
	Fn17639(m, ae+28, d, ae)
	a = m.M
	fo = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 28, 4)))
	n7 = *I(p.Add(a, v(u(d))+16))
	n8 = *I(p.Add(a, u(d)))
	if fo == n7+n8*48 {
		goto d6
	}
	bg = fo + 24
d7:
	m.G0 = ae + 32
	n9 = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 16, 4)))
	oa = i(*H(p.Add(a, base.MemoryEA(m, v(u(bg)), 22, 2))))
	if oa&4096 != 0 {
		goto d8
	}
	fq = n9
d9:
	l = Fn9646(m, c+908, fq)
	a = m.M
	ob = m.ExcPending
	if ob != 0 {
		goto a
	}
	oc = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	at = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	od = base.B2i32(at < 0)
	if at < 0 {
		goto ea
	}
	bh = at
eb:
	if bh == 7 {
		goto ec
	}
	if bh != 0 {
		goto ed
	}
	bi = Fn15420(m, c+192)
	a = m.M
	oe = m.ExcPending
	if oe != 0 {
		goto l
	}
	of = Fn9639(m, bi, 1510162, 17)
	a = m.M
	og = m.ExcPending
	if og != 0 {
		goto E
	}
	fr = c + 944
	oh = Fn9478(m, fr)
	a = m.M
	oi = Fn9639(m, of, fr, oh)
	a = m.M
	oj = m.ExcPending
	if oj != 0 {
		goto E
	}
	ok = Fn9639(m, oi, 11817, 16)
	a = m.M
	ol = m.ExcPending
	if ol != 0 {
		goto E
	}
	Fn15195(m, c+896, bi+4, c+1039)
	a = m.M
	om = m.ExcPending
	if om != 0 {
		goto E
	}
	pl = i(*S(p.Add(a, v(u(c))+715)))
	if -1 < pl {
		goto ee
	}
	pm = *I(p.Add(a, v(u(c))+704))
	pn = *I(p.Add(a, v(u(c))+712))
	Fn9018(m, pm, pn&2147483647)
	a = m.M
ee:
	po = *I(p.Add(a, base.MemoryEA(m, v(u(c+904)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+712)), 0, 4))) = po
	x3 = *J(p.Add(a, v(u(c))+896))
	*J(p.Add(a, v(u(c))+704)) = x3
	pp = Fn15421(m, bi)
	a = m.M
	pq = m.ExcPending
	if pq != 0 {
		goto a
	}
ef:
	pr = i(*S(p.Add(a, v(u(l))+11)))
	if -1 < pr {
		goto b
	}
	ps = *I(p.Add(a, u(l)))
	pt = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, ps, pt&2147483647)
	a = m.M
	goto b
eg:
	pf = i(*S(p.Add(a, v(u(c))+715)))
	if -1 < pf {
		goto eh
	}
	pg = *I(p.Add(a, v(u(c))+704))
	ph = *I(p.Add(a, v(u(c))+712))
	Fn9018(m, pg, ph&2147483647)
	a = m.M
eh:
	pi = *I(p.Add(a, base.MemoryEA(m, v(u(c+904)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+712)), 0, 4))) = pi
	x2 = *J(p.Add(a, v(u(c))+896))
	*J(p.Add(a, v(u(c))+704)) = x2
	pj = Fn15421(m, bn)
	a = m.M
	pk = m.ExcPending
	if pk != 0 {
		goto a
	}
	goto ef
as:
	if -1 < base.I32_extend8_s(fE) {
		goto B
	}
	pd = *I(p.Add(a, u(l)))
	pe = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, pd, pe&2147483647)
	a = m.M
	goto B
ei:
	x1 = Fn9458(m, ck, 0, 10)
	a = m.M
	pb = m.ExcPending
	if pb != 0 {
		goto a
	}
	*U(p.Add(a, v(u(c))+760)) = u(x1)
	pc = i(*B(p.Add(a, v(u(l))+11)))
	fE = pc
	goto as
d5:
	bp = Fn15420(m, c+192)
	a = m.M
	oV = m.ExcPending
	if oV != 0 {
		goto a
	}
	oW = Fn9639(m, bp, 1510139, 22)
	a = m.M
	oX = m.ExcPending
	if oX != 0 {
		goto O
	}
	fD = c + 944
	oY = Fn9478(m, fD)
	a = m.M
	oZ = Fn9639(m, oW, fD, oY)
	a = m.M
	o0 = m.ExcPending
	if o0 != 0 {
		goto O
	}
	Fn15195(m, c+908, bp+4, c+896)
	a = m.M
	o1 = m.ExcPending
	if o1 != 0 {
		goto O
	}
	o5 = i(*S(p.Add(a, v(u(c))+715)))
	if -1 < o5 {
		goto ej
	}
	o6 = *I(p.Add(a, v(u(c))+704))
	o7 = *I(p.Add(a, v(u(c))+712))
	Fn9018(m, o6, o7&2147483647)
	a = m.M
ej:
	o8 = *I(p.Add(a, base.MemoryEA(m, v(u(c+916)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+712)), 0, 4))) = o8
	x0 = *J(p.Add(a, v(u(c))+908))
	*J(p.Add(a, v(u(c))+704)) = x0
	o9 = Fn15421(m, bp)
	a = m.M
	pa = m.ExcPending
	if pa != 0 {
		goto a
	}
	goto b
d6:
	cf = m.G1
	fp = cf + 400
	c1 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(fp)), 0, 8))) = c1
	*J(p.Add(a, base.MemoryEA(m, v(u(cf+416)), 0, 8))) = c1
	*J(p.Add(a, base.MemoryEA(m, v(u(cf+408)), 0, 8))) = c1
	bg = fp
	goto d7
d8:
	fq = bg
	goto d9
l:
	oR = i(m.ExcTag)
	xY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	oS = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < oS {
		goto ek
	}
	oT = *I(p.Add(a, u(l)))
	oU = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, oT, oU&2147483647)
	a = m.M
ek:
	{
		m.ExcTag = u(oR)
		m.ExcVals[0] = v(xY)
		m.ExcPending = 1
	}
	goto a
at:
	cl = 0
el:
	ox = i(*B(p.Add(a, base.MemoryEA(m, v(u(ck+cl)), 0, 1))))
	if 10 <= u((ox+-48)&255) {
		goto em
	}
	fz = cl + 1
	if bh == fz {
		goto ei
	}
	cl = fz
	goto el
ed:
	ow = *I(p.Add(a, u(l)))
	if at < 0 {
		goto en
	}
	fy = l
eo:
	ck = fy
	goto at
ec:
	oq = *I(p.Add(a, u(l)))
	if at < 0 {
		goto ep
	}
	bj = l
eq:
	fs = 84561
	ft = i(*B(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 1))))
	if ft == 0 {
		fx = fs
		goto er
	}
	cg = bj + 1
	au = fs
	ch = 6
	ci = ft
es:
	bk = ci & 255
	cj = i(*B(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 1))))
	if cj == 0 {
		bl = au
		bm = bk
		goto P
	}
	if ch == 0 {
		bl = au
		bm = bk
		goto P
	}
	if ci&255 == cj {
		goto et
	}
	or = Fn9245(m, bk)
	a = m.M
	os = Fn9245(m, cj)
	a = m.M
	if or != os {
		bl = au
		bm = bk
		goto P
	}
et:
	fu = 1
	fv = au + fu
	fw = i(*B(p.Add(a, base.MemoryEA(m, v(u(cg)), 0, 1))))
	if fw != 0 {
		cg = cg + fu
		au = fv
		ch = ch + -1
		ci = fw
		goto es
	}
	fx = fv
er:
	bl = fx
	bm = 0
P:
	ot = Fn9245(m, bm)
	a = m.M
	ou = i(*B(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 1))))
	ov = Fn9245(m, ou)
	a = m.M
	if ot-ov != 0 {
		ck = bj
		goto at
	}
	*I(p.Add(a, v(u(c))+760)) = 1
	fE = at
	goto as
ea:
	bh = oc
	goto eb
E:
	on = i(m.ExcTag)
	xW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	oo = Fn15421(m, bi)
	a = m.M
	op = m.ExcPending
	if op != 0 {
		goto l
	}
	{
		m.ExcTag = u(on)
		m.ExcVals[0] = v(xW)
		m.ExcPending = 1
	}
	goto l
ep:
	bj = oq
	goto eq
en:
	fy = ow
	goto eo
em:
	bn = Fn15420(m, c+192)
	a = m.M
	oy = m.ExcPending
	if oy != 0 {
		goto l
	}
	oz = Fn9639(m, bn, 1510162, 17)
	a = m.M
	oA = m.ExcPending
	if oA != 0 {
		goto s
	}
	fA = c + 944
	oB = Fn9478(m, fA)
	a = m.M
	oC = Fn9639(m, oz, fA, oB)
	a = m.M
	oD = m.ExcPending
	if oD != 0 {
		goto s
	}
	oE = Fn9639(m, oC, 1476762, 13)
	a = m.M
	oF = m.ExcPending
	if oF != 0 {
		goto s
	}
	oG = *I(p.Add(a, u(l)))
	bo = i(*S(p.Add(a, v(u(l))+11)))
	oH = base.B2i32(bo < 0)
	if bo < 0 {
		goto eu
	}
	fB = l
ev:
	oI = *I(p.Add(a, v(u(l))+4))
	if bo < 0 {
		goto ew
	}
	fC = bo
ex:
	oJ = Fn9639(m, oE, fB, fC)
	a = m.M
	oK = m.ExcPending
	if oK != 0 {
		goto s
	}
	oL = Fn9639(m, oJ, 1475708, 1)
	a = m.M
	oM = m.ExcPending
	if oM != 0 {
		goto s
	}
	Fn15195(m, c+896, bn+4, c+1039)
	a = m.M
	oN = m.ExcPending
	if oN == 0 {
		goto eg
	}
s:
	oO = i(m.ExcTag)
	xX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	oP = Fn15421(m, bn)
	a = m.M
	oQ = m.ExcPending
	if oQ != 0 {
		goto l
	}
	{
		m.ExcTag = u(oO)
		m.ExcVals[0] = v(xX)
		m.ExcPending = 1
	}
	goto l
eu:
	fB = oG
	goto ev
ew:
	fC = oI
	goto ex
O:
	o2 = i(m.ExcTag)
	xZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	o3 = Fn15421(m, bp)
	a = m.M
	o4 = m.ExcPending
	if o4 != 0 {
		goto a
	}
	{
		m.ExcTag = u(o2)
		m.ExcVals[0] = v(xZ)
		m.ExcPending = 1
	}
	goto a
dR:
	cm = m.G1
	fL = cm + 400
	c2 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(fL)), 0, 8))) = c2
	*J(p.Add(a, base.MemoryEA(m, v(u(cm+416)), 0, 8))) = c2
	*J(p.Add(a, base.MemoryEA(m, v(u(cm+408)), 0, 8))) = c2
	fM = fL
	goto dS
dT:
	cn = m.G1
	fQ = cn + 400
	c3 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(fQ)), 0, 8))) = c3
	*J(p.Add(a, base.MemoryEA(m, v(u(cn+416)), 0, 8))) = c3
	*J(p.Add(a, base.MemoryEA(m, v(u(cn+408)), 0, 8))) = c3
	fR = fQ
	goto dU
dV:
	if fS&1024 == 0 {
		goto ey
	}
	fT = c + 928
	pL = m.G0
	ai = pL - 32
	m.G0 = ai
	pM = Fn9478(m, fT)
	a = m.M
	fU = ai + 16
	hw = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(fU)), 0, 8))) = hw
	*I(p.Add(a, u(fU))) = fT
	*J(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 8))) = hw
	pN = 1029
	*H(p.Add(a, base.MemoryEA(m, v(u(ai)), 22, 2))) = h(pN)
	*J(p.Add(a, u(ai))) = base.I64_extend_i32_u(pM)
	Fn17639(m, ai+28, d, ai)
	a = m.M
	fV = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 28, 4)))
	pO = *I(p.Add(a, v(u(d))+16))
	pP = *I(p.Add(a, u(d)))
	if fV == pO+pP*48 {
		goto ez
	}
	bq = fV + 24
eA:
	m.G0 = ai + 32
	pQ = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 16, 4)))
	pR = i(*H(p.Add(a, base.MemoryEA(m, v(u(bq)), 22, 2))))
	if pR&4096 != 0 {
		goto eB
	}
	fX = pQ
eC:
	f = Fn9646(m, c+908, fX)
	a = m.M
	pS = m.ExcPending
	if pS != 0 {
		goto a
	}
	cp = 1
	pT = Fn18153(m, f, 1077466)
	a = m.M
	pU = m.ExcPending
	if pU != 0 {
		goto a
	}
	if pT != 0 {
		az = cp
		goto j
	}
	pV = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	pW = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if pW < 0 {
		goto eD
	}
	aN = f
eE:
	fY = 286652
	fZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 1))))
	if fZ == 0 {
		f4 = fY
		goto eF
	}
	f0 = 1
	cq = aN + f0
	av = fY
	cr = f0
	cs = fZ
eG:
	br = cs & 255
	ct = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 1))))
	if ct == 0 {
		bs = av
		bt = br
		goto Q
	}
	if cr == 0 {
		bs = av
		bt = br
		goto Q
	}
	if cs&255 == ct {
		goto eH
	}
	pX = Fn9245(m, br)
	a = m.M
	pY = Fn9245(m, ct)
	a = m.M
	if pX != pY {
		bs = av
		bt = br
		goto Q
	}
eH:
	f1 = 1
	f2 = av + f1
	f3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(cq)), 0, 1))))
	if f3 != 0 {
		cq = cq + f1
		av = f2
		cr = cr + -1
		cs = f3
		goto eG
	}
	f4 = f2
eF:
	bs = f4
	bt = 0
Q:
	pZ = Fn9245(m, bt)
	a = m.M
	p0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bs)), 0, 1))))
	p1 = Fn9245(m, p0)
	a = m.M
	if pZ-p1 == 0 {
		az = cp
		goto j
	}
	f5 = 369366
	f6 = i(*B(p.Add(a, u(aN))))
	if f6 == 0 {
		ga = f5
		goto eI
	}
	cu = aN + 1
	aw = f5
	cv = 3
	cw = f6
eJ:
	bu = cw & 255
	cx = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 1))))
	if cx == 0 {
		bv = aw
		bw = bu
		goto R
	}
	if cv == 0 {
		bv = aw
		bw = bu
		goto R
	}
	if cw&255 == cx {
		goto eK
	}
	p2 = Fn9245(m, bu)
	a = m.M
	p3 = Fn9245(m, cx)
	a = m.M
	if p2 != p3 {
		bv = aw
		bw = bu
		goto R
	}
eK:
	f7 = 1
	f8 = aw + f7
	f9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(cu)), 0, 1))))
	if f9 != 0 {
		cu = cu + f7
		aw = f8
		cv = cv + -1
		cw = f9
		goto eJ
	}
	ga = f8
eI:
	bv = ga
	bw = 0
R:
	p4 = Fn9245(m, bw)
	a = m.M
	p5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bv)), 0, 1))))
	p6 = Fn9245(m, p5)
	a = m.M
	if p4-p6 == 0 {
		az = cp
		goto j
	}
	p7 = Fn18153(m, f, 1089314)
	a = m.M
	p8 = m.ExcPending
	if p8 != 0 {
		goto a
	}
	if p7 != 0 {
		az = 0
		goto j
	}
	cy = 0
	p9 = *I(p.Add(a, u(f)))
	qa = i(*S(p.Add(a, v(u(f))+11)))
	if qa < cy {
		goto eL
	}
	aO = f
eM:
	gb = 358247
	gc = i(*B(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 1))))
	if gc == 0 {
		gg = gb
		goto eN
	}
	cz = aO + 1
	ax = gb
	cA = 2
	cB = gc
eO:
	bx = cB & 255
	cC = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 1))))
	if cC == 0 {
		by = ax
		bz = bx
		goto S
	}
	if cA == 0 {
		by = ax
		bz = bx
		goto S
	}
	if cB&255 == cC {
		goto eP
	}
	qb = Fn9245(m, bx)
	a = m.M
	qc = Fn9245(m, cC)
	a = m.M
	if qb != qc {
		by = ax
		bz = bx
		goto S
	}
eP:
	gd = 1
	ge = ax + gd
	gf = i(*B(p.Add(a, base.MemoryEA(m, v(u(cz)), 0, 1))))
	if gf != 0 {
		cz = cz + gd
		ax = ge
		cA = cA + -1
		cB = gf
		goto eO
	}
	gg = ge
eN:
	by = gg
	bz = 0
S:
	qd = Fn9245(m, bz)
	a = m.M
	qe = i(*B(p.Add(a, base.MemoryEA(m, v(u(by)), 0, 1))))
	qf = Fn9245(m, qe)
	a = m.M
	if qd-qf == 0 {
		az = cy
		goto j
	}
	gh = 383293
	gi = i(*B(p.Add(a, u(aO))))
	if gi == 0 {
		gm = gh
		goto eQ
	}
	cD = aO + 1
	ay = gh
	cE = 4
	cF = gi
eR:
	bA = cF & 255
	cG = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 1))))
	if cG == 0 {
		bB = ay
		bC = bA
		goto T
	}
	if cE == 0 {
		bB = ay
		bC = bA
		goto T
	}
	if cF&255 == cG {
		goto eS
	}
	qg = Fn9245(m, bA)
	a = m.M
	qh = Fn9245(m, cG)
	a = m.M
	if qg != qh {
		bB = ay
		bC = bA
		goto T
	}
eS:
	gj = 1
	gk = ay + gj
	gl = i(*B(p.Add(a, base.MemoryEA(m, v(u(cD)), 0, 1))))
	if gl != 0 {
		cD = cD + gj
		ay = gk
		cE = cE + -1
		cF = gl
		goto eR
	}
	gm = gk
eQ:
	bB = gm
	bC = 0
T:
	qi = Fn9245(m, bC)
	a = m.M
	qj = i(*B(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 1))))
	qk = Fn9245(m, qj)
	a = m.M
	if qi-qk == 0 {
		az = cy
		goto j
	}
	bD = Fn15420(m, c+192)
	a = m.M
	ql = m.ExcPending
	if ql != 0 {
		goto U
	}
	qm = Fn9639(m, bD, 1527971, 12)
	a = m.M
	qn = m.ExcPending
	if qn != 0 {
		goto t
	}
	gn = c + 928
	qo = Fn9478(m, gn)
	a = m.M
	qp = Fn9639(m, qm, gn, qo)
	a = m.M
	qq = m.ExcPending
	if qq != 0 {
		goto t
	}
	qr = Fn9639(m, qp, 1543382, 8)
	a = m.M
	qs = m.ExcPending
	if qs != 0 {
		goto t
	}
	qt = *I(p.Add(a, u(f)))
	bE = i(*S(p.Add(a, v(u(f))+11)))
	qu = base.B2i32(bE < 0)
	if bE < 0 {
		goto eT
	}
	gp = f
eU:
	qv = *I(p.Add(a, v(u(f))+4))
	if bE < 0 {
		goto eV
	}
	gq = bE
eW:
	qw = Fn9639(m, qr, gp, gq)
	a = m.M
	qx = m.ExcPending
	if qx != 0 {
		goto t
	}
	Fn15195(m, c+896, bD+4, c+1039)
	a = m.M
	qy = m.ExcPending
	if qy != 0 {
		goto t
	}
	goto cv
ey:
	gr = c + 928
	qG = m.G0
	aj = qG - 32
	m.G0 = aj
	qH = Fn9478(m, gr)
	a = m.M
	gs = aj + 16
	hx = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(gs)), 0, 8))) = hx
	*I(p.Add(a, u(gs))) = gr
	*J(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 8))) = hx
	qI = 1029
	*H(p.Add(a, base.MemoryEA(m, v(u(aj)), 22, 2))) = h(qI)
	*J(p.Add(a, u(aj))) = base.I64_extend_i32_u(qH)
	Fn17639(m, aj+28, d, aj)
	a = m.M
	gt = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 28, 4)))
	qJ = *I(p.Add(a, v(u(d))+16))
	qK = *I(p.Add(a, u(d)))
	if gt == qJ+qK*48 {
		goto eX
	}
	gv = gt + 24
eY:
	m.G0 = aj + 32
	qL = i(*B(p.Add(a, base.MemoryEA(m, v(u(gv)), 23, 1))))
	if qL&1 == 0 {
		goto eZ
	}
	gw = c + 928
	qM = m.G0
	ak = qM - 32
	m.G0 = ak
	qN = Fn9478(m, gw)
	a = m.M
	gx = ak + 16
	hy = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(gx)), 0, 8))) = hy
	*I(p.Add(a, u(gx))) = gw
	*J(p.Add(a, base.MemoryEA(m, v(u(ak)), 8, 8))) = hy
	qO = 1029
	*H(p.Add(a, base.MemoryEA(m, v(u(ak)), 22, 2))) = h(qO)
	*J(p.Add(a, u(ak))) = base.I64_extend_i32_u(qN)
	Fn17639(m, ak+28, d, ak)
	a = m.M
	gy = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 28, 4)))
	qP = *I(p.Add(a, v(u(d))+16))
	qQ = *I(p.Add(a, u(d)))
	if gy == qP+qQ*48 {
		goto e0
	}
	gA = gy + 24
e1:
	m.G0 = ak + 32
	c7 = *J(p.Add(a, base.MemoryEA(m, v(u(gA)), 0, 8)))
	if 1 < v(c7) {
		goto e2
	}
	switch base.I32_wrap_i64(c7) {
	default:
	case 1:
		goto e3
	}
	qR = 0
	*B(p.Add(a, v(u(c))+764)) = b(qR)
	goto i
ez:
	co = m.G1
	fW = co + 400
	c4 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(fW)), 0, 8))) = c4
	*J(p.Add(a, base.MemoryEA(m, v(u(co+416)), 0, 8))) = c4
	*J(p.Add(a, base.MemoryEA(m, v(u(co+408)), 0, 8))) = c4
	bq = fW
	goto eA
eB:
	fX = bq
	goto eC
eD:
	aN = pV
	goto eE
eL:
	aO = p9
	goto eM
U:
	qC = i(m.ExcTag)
	x5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	qD = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < qD {
		goto e4
	}
	qE = *I(p.Add(a, u(f)))
	qF = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, qE, qF&2147483647)
	a = m.M
e4:
	{
		m.ExcTag = u(qC)
		m.ExcVals[0] = v(x5)
		m.ExcPending = 1
	}
	goto a
t:
	qz = i(m.ExcTag)
	x4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	qA = Fn15421(m, bD)
	a = m.M
	qB = m.ExcPending
	if qB != 0 {
		goto U
	}
	{
		m.ExcTag = u(qz)
		m.ExcVals[0] = v(x4)
		m.ExcPending = 1
	}
	goto U
eT:
	gp = qt
	goto eU
eV:
	gq = qv
	goto eW
eX:
	cH = m.G1
	gu = cH + 400
	c5 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(gu)), 0, 8))) = c5
	*J(p.Add(a, base.MemoryEA(m, v(u(cH+416)), 0, 8))) = c5
	*J(p.Add(a, base.MemoryEA(m, v(u(cH+408)), 0, 8))) = c5
	gv = gu
	goto eY
eZ:
	bG = Fn15194(m, c+192)
	a = m.M
	q7 = m.ExcPending
	if q7 != 0 {
		goto a
	}
	q8 = Fn9639(m, bG+8, 1510139, 22)
	a = m.M
	q9 = m.ExcPending
	if q9 != 0 {
		goto V
	}
	gC = c + 928
	ra = Fn9478(m, gC)
	a = m.M
	rb = Fn9639(m, q8, gC, ra)
	a = m.M
	rc = m.ExcPending
	if rc != 0 {
		goto V
	}
	Fn15195(m, c+908, bG+12, c+896)
	a = m.M
	rd = m.ExcPending
	if rd != 0 {
		goto V
	}
	goto cB
e0:
	cI = m.G1
	gz = cI + 400
	c6 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(gz)), 0, 8))) = c6
	*J(p.Add(a, base.MemoryEA(m, v(u(cI+416)), 0, 8))) = c6
	*J(p.Add(a, base.MemoryEA(m, v(u(cI+408)), 0, 8))) = c6
	gA = gz
	goto e1
e2:
	bF = Fn15420(m, c+192)
	a = m.M
	qT = m.ExcPending
	if qT != 0 {
		goto a
	}
	qU = Fn9639(m, bF, 1527971, 12)
	a = m.M
	qV = m.ExcPending
	if qV != 0 {
		goto u
	}
	gB = c + 928
	qW = Fn9478(m, gB)
	a = m.M
	qX = Fn9639(m, qU, gB, qW)
	a = m.M
	qY = m.ExcPending
	if qY != 0 {
		goto u
	}
	qZ = Fn9639(m, qX, 1543382, 8)
	a = m.M
	q0 = m.ExcPending
	if q0 != 0 {
		goto u
	}
	q1 = Fn8127(m, qZ, c7)
	a = m.M
	q2 = m.ExcPending
	if q2 != 0 {
		goto u
	}
	Fn15195(m, c+908, bF+4, c+896)
	a = m.M
	q3 = m.ExcPending
	if q3 != 0 {
		goto u
	}
	goto cz
e3:
	qS = 1
	*B(p.Add(a, v(u(c))+764)) = b(qS)
	goto i
u:
	q4 = i(m.ExcTag)
	x6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	q5 = Fn15421(m, bF)
	a = m.M
	q6 = m.ExcPending
	if q6 != 0 {
		goto a
	}
	{
		m.ExcTag = u(q4)
		m.ExcVals[0] = v(x6)
		m.ExcPending = 1
	}
	goto a
V:
	re = i(m.ExcTag)
	x7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	rf = Fn15197(m, bG)
	a = m.M
	rg = m.ExcPending
	if rg != 0 {
		goto a
	}
	{
		m.ExcTag = u(re)
		m.ExcVals[0] = v(x7)
		m.ExcPending = 1
	}
	goto a
cx:
	rD = 0
	*B(p.Add(a, v(u(c))+715)) = b(rD)
	gD = c + 704
	goto cy
bn:
	gI = s3
	goto bo
I:
	tx = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 896, 4))) = tx
	ty = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	tz = *I(p.Add(a, base.MemoryEA(m, v(u(ty)), 0, 4)))
	tA = m.T0[tz].(func(*base.Module, i, i) i)(m, 225229, c+896)
	a = m.M
	tB = m.ExcPending
	if tB != 0 {
		goto f
	}
	if tA == 0 {
		goto e5
	}
	g2 = 0
	*I(p.Add(a, u(c))) = 488364
	Fn52178(m, 1235, g2, c)
	a = m.M
	tC = m.ExcPending
	if tC != 0 {
		goto f
	}
	aA = g2
	goto w
b2:
	tn = Fn52070(m, c+192, aP, 17820240, 9359917, 164)
	a = m.M
	to = m.ExcPending
	if to != 0 {
		goto f
	}
	goto b9
bX:
	aP = te
	goto bY
b0:
	bI = cJ
	goto b1
b3:
	gQ = gJ
	goto b4
e6:
	gW = aQ
	goto b6
b5:
	gS = i(*B(p.Add(a, base.MemoryEA(m, v(u(bJ)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 1))) = b(gS)
	if gS != 0 {
		gT = 1
		aQ = aQ + gT
		bJ = bJ + gT
		goto ah
	}
	gU = cL + 4
	*I(p.Add(a, v(u(cK))+12)) = gU
	gV = *I(p.Add(a, base.MemoryEA(m, v(u(cL)), 0, 4)))
	if gV != 0 {
		bJ = gV
		cL = gU
		goto ah
	}
	goto e6
b7:
	gX = tj
	goto b8
ca:
	ts = *I(p.Add(a, v(u(c))+720))
	tt = i(*S(p.Add(a, v(u(c))+731)))
	if tt < 0 {
		goto e7
	}
	gZ = c + 720
e8:
	g0 = *I(p.Add(a, base.MemoryEA(m, 0, 18399632, 4)))
	cM = gZ
e9:
	g1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(cM)), 0, 1))))
	if g1 == 126 {
		goto fa
	}
	if g1 != 47 {
		goto W
	}
	goto I
e7:
	gZ = ts
	goto e8
W:
	tv = Fn7951(m, c+720, c+192)
	a = m.M
	tw = m.ExcPending
	if tw != 0 {
		goto f
	}
	goto I
fa:
	tu = i(*B(p.Add(a, base.MemoryEA(m, v(u(cM)), 1, 1))))
	if tu != 47 {
		goto W
	}
	if g0 != 0 {
		cM = g0
		goto e9
	}
	goto W
e5:
	tD = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6208, 4)))
	e = *I(p.Add(a, v(u(c))+896))
	tE = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	g3 = *I(p.Add(a, v(u(l0))+56))
	if g3 != 0 {
		g4 = g3
		goto fb
	}
	tF = *I(p.Add(a, v(u(l1))+1748))
	g4 = tF
fb:
	g = m.T0[tE].(func(*base.Module, i, i, i, i, i) i)(m, l1, tD, l2, aU, g4)
	a = m.M
	tG = m.ExcPending
	if tG != 0 {
		goto f
	}
	g5 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	tH = *I(p.Add(a, base.MemoryEA(m, v(u(g5)), 196, 4)))
	tI = *I(p.Add(a, base.MemoryEA(m, v(u(g5)), 200, 4)))
	C = Fn9782(m, c+192, tH, tI)
	a = m.M
	tJ = m.ExcPending
	if tJ != 0 {
		goto f
	}
	tK = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	tL = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 11, 1))))
	if tL < 0 {
		goto fc
	}
	tM = *I(p.Add(a, base.MemoryEA(m, v(u(C+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 4))) = tM
	yl = *J(p.Add(a, u(C)))
	*J(p.Add(a, v(u(c))+176)) = yl
fd:
	m.T0[tK].(func(*base.Module, i, i, i))(m, g, 0, c+176)
	a = m.M
	tQ = m.ExcPending
	if tQ != 0 {
		goto fe
	}
	tV = i(*S(p.Add(a, v(u(c))+187)))
	if -1 < tV {
		goto ff
	}
	tW = *I(p.Add(a, v(u(c))+176))
	tX = *I(p.Add(a, v(u(c))+184))
	Fn9018(m, tW, tX&2147483647)
	a = m.M
ff:
	g6 = *I(p.Add(a, u(l2)))
	tY = *I(p.Add(a, base.MemoryEA(m, v(u(g6)), 204, 4)))
	tZ = *I(p.Add(a, base.MemoryEA(m, v(u(g6)), 208, 4)))
	D = Fn9782(m, c+976, tY, tZ)
	a = m.M
	t0 = m.ExcPending
	if t0 != 0 {
		goto F
	}
	t1 = *I(p.Add(a, v(u(e))+4))
	t2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(D)), 11, 1))))
	if t2 < 0 {
		goto fg
	}
	t3 = *I(p.Add(a, base.MemoryEA(m, v(u(D+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 4))) = t3
	yn = *J(p.Add(a, u(D)))
	*J(p.Add(a, v(u(c))+160)) = yn
fh:
	m.T0[t1].(func(*base.Module, i, i, i))(m, g, 1, c+160)
	a = m.M
	t7 = m.ExcPending
	if t7 != 0 {
		goto fi
	}
	uc = i(*S(p.Add(a, v(u(c))+171)))
	if -1 < uc {
		goto fj
	}
	ud = *I(p.Add(a, v(u(c))+160))
	ue = *I(p.Add(a, v(u(c))+168))
	Fn9018(m, ud, ue&2147483647)
	a = m.M
fj:
	uf = *I(p.Add(a, v(u(e))+4))
	ug = i(*S(p.Add(a, v(u(c))+731)))
	if ug < 0 {
		goto fk
	}
	uh = *I(p.Add(a, base.MemoryEA(m, v(u(c+728)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 4))) = uh
	yp = *J(p.Add(a, v(u(c))+720))
	*J(p.Add(a, v(u(c))+144)) = yp
fl:
	m.T0[uf].(func(*base.Module, i, i, i))(m, g, 2, c+144)
	a = m.M
	ul = m.ExcPending
	if ul != 0 {
		goto fm
	}
	uq = i(*S(p.Add(a, v(u(c))+155)))
	if -1 < uq {
		goto fn
	}
	ur = *I(p.Add(a, v(u(c))+144))
	us = *I(p.Add(a, v(u(c))+152))
	Fn9018(m, ur, us&2147483647)
	a = m.M
fn:
	ut = i(*B(p.Add(a, v(u(c))+744)))
	if ut != 1 {
		goto au
	}
	uu = *I(p.Add(a, v(u(e))+4))
	uv = i(*S(p.Add(a, v(u(c))+743)))
	if uv < 0 {
		goto fo
	}
	uw = *I(p.Add(a, base.MemoryEA(m, v(u(c+740)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 4))) = uw
	yr = *J(p.Add(a, base.MemoryEA(m, v(u(dx)), 0, 8)))
	*J(p.Add(a, v(u(c))+128)) = yr
fp:
	m.T0[uu].(func(*base.Module, i, i, i))(m, g, 3, c+128)
	a = m.M
	uA = m.ExcPending
	if uA != 0 {
		goto fq
	}
	uF = i(*S(p.Add(a, v(u(c))+139)))
	if -1 < uF {
		goto au
	}
	uG = *I(p.Add(a, v(u(c))+128))
	uH = *I(p.Add(a, v(u(c))+136))
	Fn9018(m, uG, uH&2147483647)
	a = m.M
au:
	g7 = *I(p.Add(a, v(u(c))+752))
	bK = i(*S(p.Add(a, v(u(c))+759)))
	uI = base.B2i32(bK < 0)
	if bK < 0 {
		goto fr
	}
	g8 = bK
fs:
	if g8 == 0 {
		goto av
	}
	uJ = *I(p.Add(a, v(u(e))+4))
	if bK < 0 {
		goto ft
	}
	uK = *I(p.Add(a, base.MemoryEA(m, v(u(c+756)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+120)), 0, 4))) = uK
	yt = *J(p.Add(a, base.MemoryEA(m, v(u(dw)), 0, 8)))
	*J(p.Add(a, v(u(c))+112)) = yt
fu:
	m.T0[uJ].(func(*base.Module, i, i, i))(m, g, 6, c+112)
	a = m.M
	uN = m.ExcPending
	if uN != 0 {
		goto fv
	}
	uS = i(*S(p.Add(a, v(u(c))+123)))
	if -1 < uS {
		goto av
	}
	uT = *I(p.Add(a, v(u(c))+112))
	uU = *I(p.Add(a, v(u(c))+120))
	Fn9018(m, uT, uU&2147483647)
	a = m.M
av:
	g9 = *I(p.Add(a, v(u(l0))+16))
	uV = *I(p.Add(a, base.MemoryEA(m, v(u(g9)), 0, 4)))
	uW = *I(p.Add(a, base.MemoryEA(m, v(u(g9)), 4, 4)))
	E = Fn9782(m, c+944, uV, uW)
	a = m.M
	uX = m.ExcPending
	if uX != 0 {
		goto g
	}
	uY = *I(p.Add(a, v(u(e))+4))
	uZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 11, 1))))
	if uZ < 0 {
		goto fw
	}
	u0 = *I(p.Add(a, base.MemoryEA(m, v(u(E+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 4))) = u0
	yv = *J(p.Add(a, u(E)))
	*J(p.Add(a, v(u(c))+96)) = yv
fx:
	m.T0[uY].(func(*base.Module, i, i, i))(m, g, 4, c+96)
	a = m.M
	u4 = m.ExcPending
	if u4 != 0 {
		goto fy
	}
	u9 = i(*S(p.Add(a, v(u(c))+107)))
	if -1 < u9 {
		goto fz
	}
	va = *I(p.Add(a, v(u(c))+96))
	vb = *I(p.Add(a, v(u(c))+104))
	Fn9018(m, va, vb&2147483647)
	a = m.M
fz:
	ha = *I(p.Add(a, v(u(l0))+32))
	vc = *I(p.Add(a, base.MemoryEA(m, v(u(ha)), 0, 4)))
	vd = *I(p.Add(a, base.MemoryEA(m, v(u(ha)), 4, 4)))
	F = Fn9782(m, c+908, vc, vd)
	a = m.M
	ve = m.ExcPending
	if ve != 0 {
		goto G
	}
	vf = *I(p.Add(a, v(u(e))+4))
	vg = i(*S(p.Add(a, base.MemoryEA(m, v(u(F)), 11, 1))))
	if vg < 0 {
		goto fA
	}
	vh = *I(p.Add(a, base.MemoryEA(m, v(u(F+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4))) = vh
	yx = *J(p.Add(a, u(F)))
	*J(p.Add(a, v(u(c))+80)) = yx
fB:
	m.T0[vf].(func(*base.Module, i, i, i))(m, g, 5, c+80)
	a = m.M
	vl = m.ExcPending
	if vl != 0 {
		goto fC
	}
	vq = i(*S(p.Add(a, v(u(c))+91)))
	if -1 < vq {
		goto fD
	}
	vr = *I(p.Add(a, v(u(c))+80))
	vs = *I(p.Add(a, v(u(c))+88))
	Fn9018(m, vr, vs&2147483647)
	a = m.M
fD:
	vt = i(*B(p.Add(a, v(u(l0))+72)))
	vu = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	m.T0[vu].(func(*base.Module, i, i, i))(m, g, 0, vt)
	a = m.M
	vv = m.ExcPending
	if vv != 0 {
		goto e
	}
	vw = i(*B(p.Add(a, v(u(l0))+28)))
	vx = *I(p.Add(a, v(u(e))+16))
	m.T0[vx].(func(*base.Module, i, i, i))(m, g, 1, vw)
	a = m.M
	vy = m.ExcPending
	if vy != 0 {
		goto e
	}
	vz = i(*B(p.Add(a, v(u(c))+764)))
	vA = *I(p.Add(a, v(u(e))+16))
	m.T0[vA].(func(*base.Module, i, i, i))(m, g, 2, vz)
	a = m.M
	vB = m.ExcPending
	if vB != 0 {
		goto e
	}
	vC = *I(p.Add(a, v(u(l0))+76))
	vD = *I(p.Add(a, v(u(e))+12))
	m.T0[vD].(func(*base.Module, i, i, i))(m, g, 3, vC)
	a = m.M
	vE = m.ExcPending
	if vE != 0 {
		goto e
	}
	vF = *I(p.Add(a, v(u(l0))+68))
	vG = *I(p.Add(a, v(u(e))+12))
	m.T0[vG].(func(*base.Module, i, i, i))(m, g, 0, vF)
	a = m.M
	vH = m.ExcPending
	if vH != 0 {
		goto e
	}
	vI = *I(p.Add(a, v(u(c))+760))
	vJ = *I(p.Add(a, v(u(e))+12))
	m.T0[vJ].(func(*base.Module, i, i, i))(m, g, 5, vI)
	a = m.M
	vK = m.ExcPending
	if vK != 0 {
		goto e
	}
	vL = *I(p.Add(a, v(u(l0))+52))
	vM = *I(p.Add(a, v(u(e))+12))
	m.T0[vM].(func(*base.Module, i, i, i))(m, g, 1, vL)
	a = m.M
	vN = m.ExcPending
	if vN != 0 {
		goto e
	}
	vO = *I(p.Add(a, u(l2)))
	vP = *I(p.Add(a, base.MemoryEA(m, v(u(vO)), 364, 4)))
	vQ = *I(p.Add(a, v(u(e))+12))
	m.T0[vQ].(func(*base.Module, i, i, i))(m, g, 2, vP)
	a = m.M
	vR = m.ExcPending
	if vR != 0 {
		goto e
	}
	vS = *I(p.Add(a, v(u(l0))+80))
	vT = *I(p.Add(a, v(u(e))+12))
	m.T0[vT].(func(*base.Module, i, i, i))(m, g, 4, vS)
	a = m.M
	vU = m.ExcPending
	if vU != 0 {
		goto e
	}
	hb = *I(p.Add(a, v(u(l0))+24))
	cN = *I(p.Add(a, v(u(l0))+20))
	if cN == 17901792 {
		goto aw
	}
	vV = *I(p.Add(a, base.MemoryEA(m, v(u(cN)), 4, 4)))
	if vV == 0 {
		goto aw
	}
	vW = *I(p.Add(a, u(cN)))
	vX = i(*B(p.Add(a, base.MemoryEA(m, v(u(vW)), 0, 1))))
	vY = *I(p.Add(a, v(u(e))+8))
	m.T0[vY].(func(*base.Module, i, i, i))(m, g, 0, vX)
	a = m.M
	vZ = m.ExcPending
	if vZ != 0 {
		goto e
	}
aw:
	v0 = *I(p.Add(a, base.MemoryEA(m, v(u(hb)), 4, 4)))
	if v0 == 0 {
		goto fE
	}
	v1 = *I(p.Add(a, u(hb)))
	v2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(v1)), 0, 1))))
	v3 = *I(p.Add(a, v(u(e))+8))
	m.T0[v3].(func(*base.Module, i, i, i))(m, g, 1, v2)
	a = m.M
	v4 = m.ExcPending
	if v4 != 0 {
		goto e
	}
fE:
	v5 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	m.T0[v5].(func(*base.Module, i, i))(m, g, dh)
	a = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		goto e
	}
	v7 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	hc = m.T0[v7].(func(*base.Module, i, i) i)(m, g, l3)
	a = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		goto e
	}
	v9 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	m.T0[v9].(func(*base.Module, i, i))(m, l1, g)
	a = m.M
	wa = m.ExcPending
	if wa != 0 {
		goto e
	}
	wb = *I(p.Add(a, v(u(c))+896))
	wc = *I(p.Add(a, k[23]))
	wd = *I(p.Add(a, base.MemoryEA(m, v(u(wc)), 8, 4)))
	we = m.T0[wd].(func(*base.Module, i) i)(m, wb)
	a = m.M
	wf = m.ExcPending
	if wf != 0 {
		goto e
	}
	goto bv
F:
	ws = i(m.ExcTag)
	yC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	wt = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 11, 1))))
	if -1 < wt {
		goto fF
	}
	wu = *I(p.Add(a, u(C)))
	wv = *I(p.Add(a, v(u(C))+8))
	Fn9018(m, wu, wv&2147483647)
	a = m.M
fF:
	{
		m.ExcTag = u(ws)
		m.ExcVals[0] = v(yC)
		m.ExcPending = 1
	}
	goto f
fc:
	tN = *I(p.Add(a, u(C)))
	tO = *I(p.Add(a, v(u(C))+4))
	Fn7948(m, c+176, tN, tO)
	a = m.M
	tP = m.ExcPending
	if tP != 0 {
		goto F
	}
	goto fd
fe:
	tR = i(m.ExcTag)
	ym = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	tS = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 187, 1))))
	if -1 < tS {
		goto fG
	}
	tT = *I(p.Add(a, v(u(c))+176))
	tU = *I(p.Add(a, v(u(c))+184))
	Fn9018(m, tT, tU&2147483647)
	a = m.M
fG:
	{
		m.ExcTag = u(tR)
		m.ExcVals[0] = v(ym)
		m.ExcPending = 1
	}
	goto F
g:
	wo = i(m.ExcTag)
	yB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	wp = i(*S(p.Add(a, base.MemoryEA(m, v(u(D)), 11, 1))))
	if -1 < wp {
		goto fH
	}
	wq = *I(p.Add(a, u(D)))
	wr = *I(p.Add(a, v(u(D))+8))
	Fn9018(m, wq, wr&2147483647)
	a = m.M
fH:
	{
		m.ExcTag = u(wo)
		m.ExcVals[0] = v(yB)
		m.ExcPending = 1
	}
	goto F
fg:
	t4 = *I(p.Add(a, u(D)))
	t5 = *I(p.Add(a, v(u(D))+4))
	Fn7948(m, c+160, t4, t5)
	a = m.M
	t6 = m.ExcPending
	if t6 != 0 {
		goto g
	}
	goto fh
fi:
	t8 = i(m.ExcTag)
	yo = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	t9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 171, 1))))
	if -1 < t9 {
		goto fI
	}
	ua = *I(p.Add(a, v(u(c))+160))
	ub = *I(p.Add(a, v(u(c))+168))
	Fn9018(m, ua, ub&2147483647)
	a = m.M
fI:
	{
		m.ExcTag = u(t8)
		m.ExcVals[0] = v(yo)
		m.ExcPending = 1
	}
	goto g
fk:
	ui = *I(p.Add(a, v(u(c))+720))
	uj = *I(p.Add(a, v(u(c))+724))
	Fn7948(m, c+144, ui, uj)
	a = m.M
	uk = m.ExcPending
	if uk != 0 {
		goto g
	}
	goto fl
fm:
	um = i(m.ExcTag)
	yq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	un = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 155, 1))))
	if -1 < un {
		goto fJ
	}
	uo = *I(p.Add(a, v(u(c))+144))
	up = *I(p.Add(a, v(u(c))+152))
	Fn9018(m, uo, up&2147483647)
	a = m.M
fJ:
	{
		m.ExcTag = u(um)
		m.ExcVals[0] = v(yq)
		m.ExcPending = 1
	}
	goto g
fo:
	ux = *I(p.Add(a, v(u(c))+732))
	uy = *I(p.Add(a, v(u(c))+736))
	Fn7948(m, c+128, ux, uy)
	a = m.M
	uz = m.ExcPending
	if uz != 0 {
		goto g
	}
	goto fp
fq:
	uB = i(m.ExcTag)
	ys = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	uC = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 139, 1))))
	if -1 < uC {
		goto fK
	}
	uD = *I(p.Add(a, v(u(c))+128))
	uE = *I(p.Add(a, v(u(c))+136))
	Fn9018(m, uD, uE&2147483647)
	a = m.M
fK:
	{
		m.ExcTag = u(uB)
		m.ExcVals[0] = v(ys)
		m.ExcPending = 1
	}
	goto g
fr:
	g8 = g7
	goto fs
ft:
	uL = *I(p.Add(a, v(u(c))+748))
	Fn7948(m, c+112, uL, g7)
	a = m.M
	uM = m.ExcPending
	if uM != 0 {
		goto g
	}
	goto fu
fv:
	uO = i(m.ExcTag)
	yu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	uP = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 123, 1))))
	if -1 < uP {
		goto fL
	}
	uQ = *I(p.Add(a, v(u(c))+112))
	uR = *I(p.Add(a, v(u(c))+120))
	Fn9018(m, uQ, uR&2147483647)
	a = m.M
fL:
	{
		m.ExcTag = u(uO)
		m.ExcVals[0] = v(yu)
		m.ExcPending = 1
	}
	goto g
G:
	wk = i(m.ExcTag)
	yA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	wl = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 11, 1))))
	if -1 < wl {
		goto fM
	}
	wm = *I(p.Add(a, u(E)))
	wn = *I(p.Add(a, v(u(E))+8))
	Fn9018(m, wm, wn&2147483647)
	a = m.M
fM:
	{
		m.ExcTag = u(wk)
		m.ExcVals[0] = v(yA)
		m.ExcPending = 1
	}
	goto g
fw:
	u1 = *I(p.Add(a, u(E)))
	u2 = *I(p.Add(a, v(u(E))+4))
	Fn7948(m, c+96, u1, u2)
	a = m.M
	u3 = m.ExcPending
	if u3 != 0 {
		goto G
	}
	goto fx
fy:
	u5 = i(m.ExcTag)
	yw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	u6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 107, 1))))
	if -1 < u6 {
		goto fN
	}
	u7 = *I(p.Add(a, v(u(c))+96))
	u8 = *I(p.Add(a, v(u(c))+104))
	Fn9018(m, u7, u8&2147483647)
	a = m.M
fN:
	{
		m.ExcTag = u(u5)
		m.ExcVals[0] = v(yw)
		m.ExcPending = 1
	}
	goto G
e:
	wg = i(m.ExcTag)
	yz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	wh = i(*S(p.Add(a, base.MemoryEA(m, v(u(F)), 11, 1))))
	if -1 < wh {
		goto fO
	}
	wi = *I(p.Add(a, u(F)))
	wj = *I(p.Add(a, v(u(F))+8))
	Fn9018(m, wi, wj&2147483647)
	a = m.M
fO:
	{
		m.ExcTag = u(wg)
		m.ExcVals[0] = v(yz)
		m.ExcPending = 1
	}
	goto G
fA:
	vi = *I(p.Add(a, u(F)))
	vj = *I(p.Add(a, v(u(F))+4))
	Fn7948(m, c+80, vi, vj)
	a = m.M
	vk = m.ExcPending
	if vk != 0 {
		goto e
	}
	goto fB
fC:
	vm = i(m.ExcTag)
	yy = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	vn = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 91, 1))))
	if -1 < vn {
		goto fP
	}
	vo = *I(p.Add(a, v(u(c))+80))
	vp = *I(p.Add(a, v(u(c))+88))
	Fn9018(m, vo, vp&2147483647)
	a = m.M
fP:
	{
		m.ExcTag = u(vm)
		m.ExcVals[0] = v(yy)
		m.ExcPending = 1
	}
	goto e
}
func Fn52688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hT, Q, e, hU, cr, hV, hW, O, E, hX, cs, hY, aE, aq, ct, hZ i
	var aF, ah, h0, cu, h1, aG, cv, cw, aH, cx, h2, aI, cy, ar, cz, cA i
	var cB, h3, cC, cD, cE, ai, r, f, c, W, S, q, d, cF, aJ, ab i
	var aj, as, at, t, w, x, y, z, A, C, D, F, L, N, P, R i
	var T, V, X, Y, Z, ac, ae, ag, ak, au, h4, g, h5, cG, h6, cH i
	var h7, cI, cJ, cK, aK, av, cL, cM, cN, cO, cP, h8, aL, cQ, h9, cR i
	var ia, ib, ic, cS, aM, aw, cT, aN, ax, cU, cV, id, cW, cX, ie, cY i
	var cZ, c0, aO, ay, c1, al, aP, az, c2, aQ, c3, c4, ig, c5, c6, c7 i
	var am, c8, c9, da, db, aA, aR, dc, ih, ii, ij, ik, il, dd, de, df i
	var aS, aT, dg, dh, G, K, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 i
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, di, im, in, io, dj i
	var dk, dl, dm, ip, dn, do, iq, dp, dq, ir, dr, s, ds, dt, du, dv i
	var dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL i
	var dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1 i
	var d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh i
	var ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex i
	var ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN i
	var eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3 i
	var e4, e5, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs i
	var bt, bu, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj i
	var fk, fl, fm, fn, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG i
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, fo, bQ, bR, bS, bT, bU, bV i
	var bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb i
	var cc, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD i
	var fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT i
	var fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9 i
	var ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq i
	var gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG i
	var gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW i
	var gX, gY, gZ, g0, g1, g2, g3, an, aB, cd, ce, cf, ao, g4, g5, g6 i
	var g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm i
	var hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, is, hx, U, hy, aC, ap i
	var hz, cg, ch, it, hA, k, l, n, hB, hC i
	var ad, aa, hD, ci, cj, o, af, iu, hE, hF, hG, iv, iw, ix, hH, hI j
	var iy, ck, hJ, iz, hK, iA, cl, iB, iC, cm, cn, hL, hM, hN, hO, aD j
	var co, hP, hQ, cp, hR, cq, hS j
	_, _ = hX, ih
	hT = m.G0
	Q = hT - 16
	m.G0 = Q
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4))) = l1
	e = Fn52576(m, l0, Q+12, l2)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto F
	}
	cr = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 136, 4))) = cr
	*I(p.Add(a, u(e))) = 11147688
	ad = 0
	*J(p.Add(a, v(u(e))+92)) = ad
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 142, 8))) = ad
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 180, 8))) = ad
	*I(p.Add(a, v(u(e))+168)) = 65537
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 3288, 4))) = -65536
	*J(p.Add(a, v(u(e))+3280)) = -1
	hV = 254
	*B(p.Add(a, v(u(e))+204)) = b(hV)
	*J(p.Add(a, base.MemoryEA(m, v(u(e+100)), 0, 8))) = ad
	*J(p.Add(a, base.MemoryEA(m, v(u(e+108)), 0, 8))) = ad
	*J(p.Add(a, base.MemoryEA(m, v(u(e+116)), 0, 8))) = ad
	*B(p.Add(a, base.MemoryEA(m, v(u(e+150)), 0, 1))) = b(cr)
	*J(p.Add(a, base.MemoryEA(m, v(u(e+188)), 0, 8))) = ad
	*J(p.Add(a, base.MemoryEA(m, v(u(e+196)), 0, 8))) = ad
	hW = i(*B(p.Add(a, v(u(e))+82)))
	if hW != 1 {
		hB = e
		hC = Q
		goto G
	}
	aa = *J(p.Add(a, v(u(e))+24))
	O = *I(p.Add(a, v(u(e))+12))
	E = *I(p.Add(a, v(u(e))+8))
	hX = base.B2i32(u(O) < u(E))
	if u(O) < u(E) {
		goto H
	}
	cs = base.I32_wrap_i64(aa) - O + E
I:
	hY = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 160, 4)))
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(hY+l3+-1)), 0, 1))))
	aq = cs - aE
	*I(p.Add(a, v(u(e))+124)) = aq
	if u(O) < u(E) {
		goto J
	}
	if 3 < v(aa-base.I64_extend_i32_s(O-E)) {
		goto K
	}
J:
	ct = 0
	*I(p.Add(a, v(u(e))+128)) = ct
	*I(p.Add(a, v(u(e))+32)) = 163899
	k = e
	l = ct
	n = Q
a:
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 82, 1))) = b(l)
	hB = k
	hC = n
G:
	m.G0 = hC + 16
	return hB
F:
	return 0
H:
	cs = 0
	goto I
K:
	hZ = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	aF = O + 4
	*I(p.Add(a, v(u(e))+12)) = aF
	*I(p.Add(a, v(u(e))+128)) = hZ
	ah = 0
	h0 = *I(p.Add(a, v(u(e))+32))
	if h0 != 0 {
		k = e
		l = ah
		n = Q
		goto a
	}
	if u(aF) < u(E) {
		goto L
	}
	if 3 < v(aa-base.I64_extend_i32_s(aF-E)) {
		goto M
	}
L:
	cu = 0
	*I(p.Add(a, v(u(e))+132)) = cu
	*I(p.Add(a, v(u(e))+32)) = 163899
	k = e
	l = cu
	n = Q
	goto a
M:
	h1 = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	*I(p.Add(a, v(u(e))+132)) = h1
	aG = O + 8
	*I(p.Add(a, v(u(e))+12)) = aG
	if u(aG) < u(E) {
		goto N
	}
	if aa != base.I64_extend_i32_s(aG-E) {
		goto O
	}
N:
	cv = 0
	*I(p.Add(a, v(u(e))+136)) = cv
	*I(p.Add(a, v(u(e))+32)) = 163899
	k = e
	l = cv
	n = Q
	goto a
O:
	cw = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 1))))
	*I(p.Add(a, v(u(e))+136)) = cw
	aH = O + 9
	*I(p.Add(a, v(u(e))+12)) = aH
	if u(aH) < u(E) {
		goto P
	}
	if 1 < v(aa-base.I64_extend_i32_s(aH-E)) {
		goto Q
	}
P:
	cx = 0
	*H(p.Add(a, v(u(e))+140)) = h(cx)
	*I(p.Add(a, v(u(e))+32)) = 163899
	k = e
	l = cx
	n = Q
	goto a
Q:
	h2 = i(*H(p.Add(a, base.MemoryEA(m, v(u(O)), 9, 2))))
	*H(p.Add(a, v(u(e))+140)) = h(h2)
	aI = O + 11
	*I(p.Add(a, v(u(e))+12)) = aI
	if u(aE) < 12 {
		goto R
	}
	if u(aI) < u(E) {
		goto S
	}
	if 1 < v(aa-base.I64_extend_i32_s(aI-E)) {
		goto T
	}
S:
	cy = 0
	*H(p.Add(a, v(u(e))+142)) = h(cy)
	*I(p.Add(a, v(u(e))+32)) = 163899
	k = e
	l = cy
	n = Q
	goto a
U:
	h3 = i(*B(p.Add(a, v(u(l2))+157)))
	cC = h3 + aE
	if v(base.I64_extend_i32_u(cC)) < v(aa) {
		goto V
	}
	cD = 163862
	*I(p.Add(a, v(u(e))+32)) = cD
	ai = cz
	r = cD
W:
	*I(p.Add(a, v(u(e))+124)) = aq - ar
	hD = base.I64_extend_i32_s(ai - E)
	if u(ai) < u(E) {
		goto X
	}
	ci = hD
Y:
	cj = ci + base.I64_extend_i32_u(ar)
	if v(cj) <= v(ci) {
		hx = ai
		U = e
		hy = r
		aC = ah
		ap = Q
		cp = aa
		hz = E
		cg = cw
		hR = hD
		goto h
	}
	f = ai
	c = e
	W = r
	S = ah
	q = Q
	o = aa
	d = E
	cF = r
	aJ = r
	af = cj
	ab = e + 8
	aj = e + 172
	as = e + 205
	at = base.I32_wrap_i64(cj)
	t = r
	w = r
	x = r
	y = r
	z = r
	A = r
	C = r
	D = r
	F = r
	L = r
	N = r
	P = r
	R = r
	T = r
	V = r
	X = r
	Y = r
	Z = r
	ac = r
	ae = r
	ag = r
	ak = r
	au = r
Z:
	if u(f) < u(d) {
		goto aa
	}
	if o != base.I64_extend_i32_s(f-d) {
		goto ab
	}
aa:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = 163899
	k = c
	l = S
	n = q
	goto a
R:
	*I(p.Add(a, v(u(e))+32)) = 99548
	k = e
	l = ah
	n = Q
	goto a
T:
	ar = i(*H(p.Add(a, base.MemoryEA(m, v(u(O)), 11, 2))))
	*H(p.Add(a, v(u(e))+142)) = h(ar)
	cz = O + 13
	*I(p.Add(a, v(u(e))+12)) = cz
	cA = 3959
	if u(aq) < u(cA) {
		goto ac
	}
	cB = cA
ad:
	if u(ar) <= u(cB) {
		goto U
	}
	*I(p.Add(a, v(u(e))+32)) = 78383
	k = e
	l = ah
	n = Q
	goto a
ac:
	cB = aq
	goto ad
V:
	cE = E + cC
	*I(p.Add(a, v(u(e))+12)) = cE
	ai = cE
	r = 0
	goto W
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 96, 4))) = hx
	cq = hR + base.I64_extend_i32_u(cg+1)
	if v(cq) < v(cp) {
		goto ae
	}
	*I(p.Add(a, v(u(U))+32)) = 163862
	k = U
	l = aC
	n = ap
	goto a
X:
	ci = aa
	goto Y
af:
	is = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 136, 4)))
	hx = an
	U = aB
	hy = cd
	aC = ce
	ap = cf
	cp = aD
	hz = ao
	cg = is
	hR = hP
	goto h
ab:
	h4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	g = f + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = g
	if cF != 0 {
		goto b
	}
	switch h4 {
	case 0:
		goto ag
	case 1:
		goto ah
	case 2:
		goto ai
	case 3:
		goto aj
	case 4:
		goto ak
	case 5:
		goto al
	case 6:
		goto am
	case 7:
		goto an
	case 8:
		goto ao
	case 9:
		goto ap
	default:
	case 11:
		goto aq
	case 12:
		goto ar
	case 13:
		goto as
	case 16:
		goto at
	case 17:
		goto au
	case 18:
		goto av
	case 19:
		goto aw
	case 20:
		goto ax
	}
	if v(af) < v(o) {
		goto ay
	}
	s = 163862
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = s
	an = g
	aB = c
	cd = s
	ce = S
	cf = q
	aD = o
	ao = d
	g4 = s
	g5 = s
	co = af
	g6 = ab
	g7 = aj
	g8 = as
	g9 = at
	ha = s
	hb = s
	hc = s
	hd = s
	he = s
	hf = s
	hg = s
	hh = s
	hi = s
	hj = s
	hk = s
	hl = s
	hm = s
	hn = s
	ho = s
	hp = s
	hq = s
	hr = s
	hs = s
	ht = s
	hu = s
	hv = s
	hw = s
az:
	hP = base.I64_extend_i32_s(an - ao)
	if u(an) < u(ao) {
		goto aA
	}
	hQ = hP
aB:
	if v(hQ) < v(co) {
		f = an
		c = aB
		W = cd
		S = ce
		q = cf
		o = aD
		d = ao
		cF = g4
		aJ = g5
		af = co
		ab = g6
		aj = g7
		as = g8
		at = g9
		t = ha
		w = hb
		x = hc
		y = hd
		z = he
		A = hf
		C = hg
		D = hh
		F = hi
		L = hj
		N = hk
		P = hl
		R = hm
		T = hn
		V = ho
		X = hp
		Y = hq
		Z = hr
		ac = hs
		ae = ht
		ag = hu
		ak = hv
		au = hw
		goto Z
	}
	goto af
i:
	an = gD
	aB = c
	cd = gE
	ce = S
	cf = q
	aD = hO
	ao = gF
	g4 = 0
	g5 = gG
	co = af
	g6 = ab
	g7 = aj
	g8 = as
	g9 = at
	ha = gH
	hb = gI
	hc = gJ
	hd = gK
	he = gL
	hf = gM
	hg = gN
	hh = gO
	hi = gP
	hj = gQ
	hk = gR
	hl = gS
	hm = gT
	hn = gU
	ho = gV
	hp = gW
	hq = gX
	hr = gY
	hs = gZ
	ht = g0
	hu = g1
	hv = g2
	hw = g3
	goto az
j:
	gD = gc
	gE = gd
	hO = hN
	gF = ge
	gG = 0
	gH = gf
	gI = gg
	gJ = gh
	gK = gi
	gL = gj
	gM = gk
	gN = gl
	gO = gm
	gP = gn
	gQ = gp
	gR = gq
	gS = gr
	gT = gs
	gU = gt
	gV = gu
	gW = gv
	gX = gw
	gY = gx
	gZ = gy
	g0 = gz
	g1 = gA
	g2 = gB
	g3 = gC
	goto i
k:
	gc = fN
	gd = fO
	hN = hM
	ge = fP
	gf = fQ
	gg = fR
	gh = fS
	gi = fT
	gj = fU
	gk = fV
	gl = fW
	gm = fX
	gn = fY
	gp = fZ
	gq = f0
	gr = f1
	gs = f2
	gt = f3
	gu = f4
	gv = f5
	gw = f6
	gx = f7
	gy = f8
	gz = f9
	gA = ga
	gB = gb
	gC = 0
	goto j
l:
	fN = fp
	fO = fq
	hM = hL
	fP = fr
	fQ = fs
	fR = ft
	fS = fu
	fT = fv
	fU = fw
	fV = fx
	fW = fy
	fX = fz
	fY = fA
	fZ = fB
	f0 = fC
	f1 = fD
	f2 = fE
	f3 = fF
	f4 = fG
	f5 = fH
	f6 = fI
	f7 = fJ
	f8 = fK
	f9 = fL
	ga = fM
	gb = 0
	goto k
d:
	fp = bQ
	fq = bR
	hL = cn
	fr = bS
	fs = bT
	ft = bU
	fu = bV
	fv = bW
	fw = bX
	fx = bY
	fy = bZ
	fz = b0
	fA = b1
	fB = b2
	fC = b3
	fD = b4
	fE = b5
	fF = b6
	fG = b7
	fH = b8
	fI = b9
	fJ = ca
	fK = cb
	fL = cc
	fM = 0
	goto l
e:
	fo = 0
	bQ = bv
	bR = bw
	cn = cm
	bS = bx
	bT = by
	bU = bz
	bV = bA
	bW = bB
	bX = bC
	bY = bD
	bZ = bE
	b0 = bF
	b1 = bG
	b2 = bH
	b3 = bI
	b4 = bJ
	b5 = bK
	b6 = bL
	b7 = bM
	b8 = bN
	b9 = bO
	ca = bP
	cb = fo
	cc = fo
	goto d
m:
	fn = 0
	bv = e6
	bw = W
	cm = o
	bx = d
	by = e7
	bz = e8
	bA = e9
	bB = fa
	bC = fb
	bD = fc
	bE = fd
	bF = fe
	bG = ff
	bH = fg
	bI = fh
	bJ = fi
	bK = fj
	bL = fk
	bM = fl
	bN = fm
	bO = fn
	bP = fn
	goto e
f:
	e6 = bf
	e7 = bg
	e8 = bh
	e9 = bi
	fa = bj
	fb = bk
	fc = bl
	fd = bm
	fe = bn
	ff = bo
	fg = bp
	fh = bq
	fi = br
	fj = bs
	fk = bt
	fl = bu
	fm = 0
	goto m
n:
	e5 = 0
	bf = eR
	bg = eS
	bh = eT
	bi = eU
	bj = eV
	bk = eW
	bl = eX
	bm = eY
	bn = eZ
	bo = e0
	bp = e1
	bq = e2
	br = e3
	bs = e4
	bt = e5
	bu = e5
	goto f
o:
	eR = eE
	eS = eF
	eT = eG
	eU = eH
	eV = eI
	eW = eJ
	eX = eK
	eY = eL
	eZ = eM
	e0 = eN
	e1 = eO
	e2 = eP
	e3 = eQ
	e4 = 0
	goto n
p:
	eE = es
	eF = et
	eG = eu
	eH = ev
	eI = ew
	eJ = ex
	eK = ey
	eL = ez
	eM = eA
	eN = eB
	eO = eC
	eP = eD
	eQ = 0
	goto o
q:
	es = eh
	et = ei
	eu = ej
	ev = ek
	ew = el
	ex = em
	ey = en
	ez = eo
	eA = ep
	eB = eq
	eC = er
	eD = 0
	goto p
r:
	eh = d7
	ei = d8
	ej = d9
	ek = ea
	el = eb
	em = ec
	en = ed
	eo = ee
	ep = ef
	eq = eg
	er = 0
	goto q
s:
	d7 = dY
	d8 = dZ
	d9 = d0
	ea = d1
	eb = d2
	ec = d3
	ed = d4
	ee = d5
	ef = d6
	eg = 0
	goto r
t:
	dY = dQ
	dZ = dR
	d0 = dS
	d1 = dT
	d2 = dU
	d3 = dV
	d4 = dW
	d5 = dX
	d6 = 0
	goto s
u:
	dQ = dJ
	dR = dK
	dS = dL
	dT = dM
	dU = dN
	dV = dO
	dW = dP
	dX = 0
	goto t
v:
	dI = 0
	dJ = dD
	dK = dE
	dL = dF
	dM = dG
	dN = dH
	dO = dI
	dP = dI
	goto u
w:
	dD = dz
	dE = dA
	dF = dB
	dG = dC
	dH = 0
	goto v
c:
	k = c
	l = 0
	n = q
	goto a
x:
	dy = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 204, 1))) = b(dy)
	*I(p.Add(a, v(u(c))+32)) = 163899
	k = c
	l = dy
	n = q
	goto a
y:
	dx = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4))) = dx
	*I(p.Add(a, v(u(c))+32)) = 163899
	k = c
	l = dx
	n = q
	goto a
aC:
	*I(p.Add(a, v(u(c))+32)) = 163862
	k = c
	l = S
	n = q
	goto a
z:
	dw = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4))) = dw
	*I(p.Add(a, v(u(c))+32)) = 163899
	k = c
	l = dw
	n = q
	goto a
A:
	dv = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4))) = dv
	*I(p.Add(a, v(u(c))+32)) = 163899
	k = c
	l = dv
	n = q
	goto a
B:
	du = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 4))) = du
	*I(p.Add(a, v(u(c))+32)) = 163899
	k = c
	l = du
	n = q
	goto a
C:
	dt = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4))) = dt
	*I(p.Add(a, v(u(c))+32)) = 163899
	k = c
	l = dt
	n = q
	goto a
b:
	k = c
	l = base.B2i32(W == 0)
	n = q
	goto a
ax:
	if u(g) < u(d) {
		goto aD
	}
	if o != base.I64_extend_i32_s(g-d) {
		goto aE
	}
aD:
	dq = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3291, 1))) = b(dq)
	*I(p.Add(a, v(u(c))+32)) = 163899
	k = c
	l = dq
	n = q
	goto a
aw:
	if u(g) < u(d) {
		goto aF
	}
	if o != base.I64_extend_i32_s(g-d) {
		goto aG
	}
aF:
	do = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3290, 1))) = b(do)
	*I(p.Add(a, v(u(c))+32)) = 163899
	k = c
	l = do
	n = q
	goto a
av:
	if u(g) < u(d) {
		goto aH
	}
	if 1 < v(o-base.I64_extend_i32_s(g-d)) {
		goto aI
	}
aH:
	dm = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 3288, 2))) = h(dm)
	*I(p.Add(a, v(u(c))+32)) = 163899
	k = c
	l = dm
	n = q
	goto a
au:
	if u(g) < u(d) {
		goto aJ
	}
	if 7 < v(o-base.I64_extend_i32_s(g-d)) {
		goto aK
	}
aJ:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 3280, 8))) = 0
	*I(p.Add(a, v(u(c))+32)) = 163899
	k = c
	l = S
	n = q
	goto a
at:
	if u(g) < u(d) {
		goto aL
	}
	if o != base.I64_extend_i32_s(g-d) {
		goto aM
	}
aL:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = 163899
	k = c
	l = S
	n = q
	goto a
ar:
	if u(g) < u(d) {
		goto x
	}
	if o == base.I64_extend_i32_s(g-d) {
		goto x
	}
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 204, 1))) = b(aQ)
	c3 = f + 2
	*I(p.Add(a, v(u(c))+12)) = c3
	if ac != 0 {
		goto b
	}
	c4 = aQ & 255
	if u(c4) < 17 {
		goto aN
	}
	ig = 254
	*B(p.Add(a, v(u(c))+204)) = b(ig)
	bv = c3
	bw = W
	cm = o
	bx = d
	by = t
	bz = w
	bA = x
	bB = y
	bC = z
	bD = A
	bE = C
	bF = D
	bG = F
	bH = L
	bI = N
	bJ = P
	bK = R
	bL = T
	bM = V
	bN = X
	bO = Y
	bP = Z
	goto e
aq:
	if u(g) < u(d) {
		goto z
	}
	if o == base.I64_extend_i32_s(g-d) {
		goto z
	}
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4))) = aO
	ay = f + 2
	*I(p.Add(a, v(u(c))+12)) = ay
	if Z != 0 {
		goto b
	}
	if aO != 0 {
		goto aO
	}
	*I(p.Add(a, v(u(c))+108)) = 9359917
	al = ay
aP:
	if u(al) < u(d) {
		goto y
	}
	if o == base.I64_extend_i32_s(al-d) {
		goto y
	}
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4))) = aP
	az = al + 1
	*I(p.Add(a, v(u(c))+12)) = az
	if Y != 0 {
		goto b
	}
	if aP != 0 {
		goto aQ
	}
	*I(p.Add(a, v(u(c))+116)) = 9359917
	e6 = az
	e7 = t
	e8 = w
	e9 = x
	fa = y
	fb = z
	fc = A
	fd = C
	fe = D
	ff = F
	fg = L
	fh = N
	fi = P
	fj = R
	fk = T
	fl = V
	fm = X
	goto m
as:
	if u(g) < u(d) {
		goto aR
	}
	if 2 < v(o-base.I64_extend_i32_s(g-d)) {
		goto aS
	}
aR:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = 0
	*I(p.Add(a, v(u(c))+32)) = 163899
	k = c
	l = S
	n = q
	goto a
ap:
	if u(g) < u(d) {
		goto aT
	}
	if 7 < v(o-base.I64_extend_i32_s(g-d)) {
		goto aU
	}
aT:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 8))) = 0
	*I(p.Add(a, v(u(c))+32)) = 163899
	k = c
	l = S
	n = q
	goto a
ao:
	if u(g) < u(d) {
		goto aV
	}
	if 1 < v(o-base.I64_extend_i32_s(g-d)) {
		goto aW
	}
aV:
	cX = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 190, 2))) = h(cX)
	*I(p.Add(a, v(u(c))+32)) = 163899
	k = c
	l = cX
	n = q
	goto a
an:
	if u(g) < u(d) {
		goto aX
	}
	if 1 < v(o-base.I64_extend_i32_s(g-d)) {
		goto aY
	}
aX:
	cV = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 188, 2))) = h(cV)
	*I(p.Add(a, v(u(c))+32)) = 163899
	k = c
	l = cV
	n = q
	goto a
ai:
	if u(g) < u(d) {
		goto A
	}
	if o == base.I64_extend_i32_s(g-d) {
		goto A
	}
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4))) = aN
	ax = f + 2
	*I(p.Add(a, v(u(c))+12)) = ax
	if N != 0 {
		goto b
	}
	if aN == 0 {
		eh = ax
		ei = t
		ej = w
		ek = x
		el = y
		em = z
		en = A
		eo = C
		ep = D
		eq = F
		er = L
		goto q
	}
	*I(p.Add(a, v(u(c))+100)) = ax
	hG = base.I64_extend_i32_s(ax-d) + base.I64_extend_i32_u(aN+1)
	if v(hG) < v(o) {
		goto aZ
	}
	*I(p.Add(a, v(u(c))+32)) = 163862
	goto c
al:
	if u(g) < u(d) {
		goto B
	}
	if o == base.I64_extend_i32_s(g-d) {
		goto B
	}
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 4))) = aM
	aw = f + 2
	*I(p.Add(a, v(u(c))+12)) = aw
	if F != 0 {
		goto b
	}
	if aM == 0 {
		dY = aw
		dZ = t
		d0 = w
		d1 = x
		d2 = y
		d3 = z
		d4 = A
		d5 = C
		d6 = D
		goto s
	}
	*I(p.Add(a, v(u(c))+104)) = aw
	hF = base.I64_extend_i32_s(aw-d) + base.I64_extend_i32_u(aM)
	if v(hF) < v(o) {
		goto a0
	}
	*I(p.Add(a, v(u(c))+32)) = 163862
	goto c
ak:
	ia = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 150, 1))) = b(ia)
	if u(g) < u(d) {
		goto a1
	}
	if 5 < v(o-base.I64_extend_i32_s(g-d)) {
		goto a2
	}
a1:
	*I(p.Add(a, v(u(c))+32)) = 163899
	k = c
	l = S
	n = q
	goto a
aj:
	if u(g) < u(d) {
		goto a3
	}
	if 1 < v(o-base.I64_extend_i32_s(g-d)) {
		goto a4
	}
a3:
	cP = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 2))) = h(cP)
	*I(p.Add(a, v(u(c))+32)) = 163899
	k = c
	l = cP
	n = q
	goto a
D:
	dz = cM
	dA = cN
	dB = cO
	dC = 0
	goto w
am:
	if u(g) < u(d) {
		goto C
	}
	if o == base.I64_extend_i32_s(g-d) {
		goto C
	}
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4))) = aK
	av = f + 2
	*I(p.Add(a, v(u(c))+12)) = av
	if y != 0 {
		goto b
	}
	if aK == 0 {
		dz = av
		dA = t
		dB = w
		dC = x
		goto w
	}
	*I(p.Add(a, v(u(c))+100)) = av
	hE = base.I64_extend_i32_s(av-d) + base.I64_extend_i32_u(aK)
	if v(hE) < v(o) {
		goto a5
	}
	*I(p.Add(a, v(u(c))+32)) = 163862
	goto c
E:
	cM = cJ
	cN = cK
	cO = 0
	goto D
ah:
	h7 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 149, 1))) = b(h7)
	if u(g) < u(d) {
		goto a6
	}
	if 7 < v(o-base.I64_extend_i32_s(g-d)) {
		goto a7
	}
a6:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 8))) = 0
	*I(p.Add(a, v(u(c))+32)) = 163899
	k = c
	l = S
	n = q
	goto a
ag:
	h5 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 148, 1))) = b(h5)
	if u(g) < u(d) {
		goto a8
	}
	if 3 < v(o-base.I64_extend_i32_s(g-d)) {
		goto a9
	}
a8:
	cG = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 4))) = cG
	*I(p.Add(a, v(u(c))+32)) = 163899
	k = c
	l = cG
	n = q
	goto a
a9:
	h6 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 4))) = h6
	cH = f + 5
	*I(p.Add(a, v(u(c))+12)) = cH
	if t != 0 {
		goto b
	}
	cJ = cH
	cK = 0
	goto E
a7:
	iu = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 8))) = iu
	cI = f + 9
	*I(p.Add(a, v(u(c))+12)) = cI
	if w != 0 {
		goto b
	}
	cJ = cI
	cK = t
	goto E
a5:
	cL = d + base.I32_wrap_i64(hE)
	*I(p.Add(a, v(u(c))+12)) = cL
	if x != 0 {
		goto b
	}
	cM = cL
	cN = t
	cO = w
	goto D
a4:
	h8 = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 2))) = h(h8)
	aL = f + 3
	*I(p.Add(a, v(u(c))+12)) = aL
	if A != 0 {
		goto b
	}
	if u(aL) < u(d) {
		goto ba
	}
	if 1 < v(o-base.I64_extend_i32_s(aL-d)) {
		goto bb
	}
ba:
	cQ = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 170, 2))) = h(cQ)
	*I(p.Add(a, v(u(c))+32)) = 163899
	k = c
	l = cQ
	n = q
	goto a
bb:
	h9 = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 3, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 170, 2))) = h(h9)
	cR = f + 5
	*I(p.Add(a, v(u(c))+12)) = cR
	if z != 0 {
		goto b
	}
	dD = cR
	dE = t
	dF = w
	dG = x
	dH = y
	goto v
a2:
	ib = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))) = ib
	ic = i(*H(p.Add(a, base.MemoryEA(m, v(u(f+5)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(aj+4)), 0, 2))) = h(ic)
	cS = f + 7
	*I(p.Add(a, v(u(c))+12)) = cS
	if C != 0 {
		goto b
	}
	dJ = cS
	dK = t
	dL = w
	dM = x
	dN = y
	dO = z
	dP = A
	goto u
a0:
	cT = d + base.I32_wrap_i64(hF)
	*I(p.Add(a, v(u(c))+12)) = cT
	if D != 0 {
		goto b
	}
	dQ = cT
	dR = t
	dS = w
	dT = x
	dU = y
	dV = z
	dW = A
	dX = C
	goto t
aZ:
	cU = d + base.I32_wrap_i64(hG)
	*I(p.Add(a, v(u(c))+12)) = cU
	if L != 0 {
		goto b
	}
	d7 = cU
	d8 = t
	d9 = w
	ea = x
	eb = y
	ec = z
	ed = A
	ee = C
	ef = D
	eg = F
	goto r
aY:
	id = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 188, 2))) = h(id)
	cW = f + 3
	*I(p.Add(a, v(u(c))+12)) = cW
	if P != 0 {
		goto b
	}
	es = cW
	et = t
	eu = w
	ev = x
	ew = y
	ex = z
	ey = A
	ez = C
	eA = D
	eB = F
	eC = L
	eD = N
	goto p
aW:
	ie = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 190, 2))) = h(ie)
	cY = f + 3
	*I(p.Add(a, v(u(c))+12)) = cY
	if R != 0 {
		goto b
	}
	eE = cY
	eF = t
	eG = w
	eH = x
	eI = y
	eJ = z
	eK = A
	eL = C
	eM = D
	eN = F
	eO = L
	eP = N
	eQ = P
	goto o
aU:
	iv = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 8))) = iv
	cZ = f + 9
	*I(p.Add(a, v(u(c))+12)) = cZ
	if T != 0 {
		goto b
	}
	eR = cZ
	eS = t
	eT = w
	eU = x
	eV = y
	eW = z
	eX = A
	eY = C
	eZ = D
	e0 = F
	e1 = L
	e2 = N
	e3 = P
	e4 = R
	goto n
aS:
	iw = j(*B(p.Add(a, base.MemoryEA(m, v(u(f+3)), 0, 1))))
	ix = j(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 2))))
	c0 = f + 4
	*I(p.Add(a, v(u(c))+12)) = c0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = ix | iw<<16
	if V != 0 {
		goto b
	}
	bf = c0
	bg = t
	bh = w
	bi = x
	bj = y
	bk = z
	bl = A
	bm = C
	bn = D
	bo = F
	bp = L
	bq = N
	br = P
	bs = R
	bt = T
	bu = 0
	goto f
aO:
	*I(p.Add(a, v(u(c))+108)) = ay
	hH = base.I64_extend_i32_s(ay-d) + base.I64_extend_i32_u(aO)
	if v(o) <= v(hH) {
		goto aC
	}
	c1 = d + base.I32_wrap_i64(hH)
	*I(p.Add(a, v(u(c))+12)) = c1
	al = c1
	goto aP
aQ:
	*I(p.Add(a, v(u(c))+116)) = az
	hI = base.I64_extend_i32_s(az-d) + base.I64_extend_i32_u(aP)
	if !(v(hI) < v(o)) {
		*I(p.Add(a, v(u(c))+32)) = 163862
		k = c
		l = S
		n = q
		goto a
	}
	c2 = d + base.I32_wrap_i64(hI)
	*I(p.Add(a, v(u(c))+12)) = c2
	if X != 0 {
		goto b
	}
	bf = c2
	bg = t
	bh = w
	bi = x
	bj = y
	bk = z
	bl = A
	bm = C
	bn = D
	bo = F
	bp = L
	bq = N
	br = P
	bs = R
	bt = T
	bu = V
	goto f
aN:
	if c4 == 0 {
		goto bc
	}
	iy = *J(p.Add(a, v(u(c))+24))
	c5 = *I(p.Add(a, v(u(c))+12))
	c6 = *I(p.Add(a, v(u(c))+8))
	if u(c5) < u(c6) {
		goto bd
	}
	ck = base.I64_extend_i32_s(c5 - c6)
be:
	if v(af) <= v(ck) {
		aU = W
		aV = 0
		aW = aQ
		aX = t
		aY = w
		aZ = x
		a0 = y
		a1 = z
		a2 = A
		a3 = C
		a4 = D
		a5 = F
		a6 = L
		a7 = N
		a8 = P
		a9 = R
		ba = T
		bb = V
		bc = X
		bd = Y
		be = Z
		goto g
	}
	c7 = 0
	am = as
	hJ = ck
	c8 = c7
	c9 = c7
bf:
	da = base.I32_wrap_i64(af - hJ)
	db = 192
	if u(da) < u(db) {
		goto bg
	}
	aA = db
bh:
	iz = *J(p.Add(a, base.MemoryEA(m, v(u(ab)), 16, 8)))
	aR = *I(p.Add(a, v(u(ab))+4))
	dc = *I(p.Add(a, u(ab)))
	if u(aR) < u(dc) {
		goto bi
	}
	hK = iz - base.I64_extend_i32_s(aR-dc)
bj:
	if v(base.I64_extend_i32_u(aA)) <= v(hK) {
		goto bk
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 24, 4))) = 163899
bl:
	il = *I(p.Add(a, v(u(c))+32))
	if il != 0 {
		goto c
	}
	dd = 1
	de = c9 + dd
	df = 0
	aS = c8 + dd
	aT = i(*B(p.Add(a, v(u(c))+204)))
	if u(aT) <= u(aS) {
		goto bm
	}
	iA = *J(p.Add(a, v(u(c))+24))
	dg = *I(p.Add(a, v(u(c))+12))
	dh = *I(p.Add(a, v(u(c))+8))
	if u(dg) < u(dh) {
		goto bn
	}
	cl = base.I64_extend_i32_s(dg - dh)
bo:
	if v(af) <= v(cl) {
		goto bp
	}
	am = am + 192
	hJ = cl
	c8 = aS
	c9 = de
	goto bf
g:
	di = 255
	if aV&di != aW&di {
		goto bq
	}
	im = *I(p.Add(a, v(u(c))+8))
	iB = *J(p.Add(a, v(u(c))+24))
	in = *I(p.Add(a, v(u(c))+12))
	bv = in
	bw = aU
	cm = iB
	bx = im
	by = aX
	bz = aY
	bA = aZ
	bB = a0
	bC = a1
	bD = a2
	bE = a3
	bF = a4
	bG = a5
	bH = a6
	bI = a7
	bJ = a8
	bK = a9
	bL = ba
	bM = bb
	bN = bc
	bO = bd
	bP = be
	goto e
bc:
	*I(p.Add(a, v(u(c))+32)) = 147324
	k = c
	l = S
	n = q
	goto a
bd:
	ck = iy
	goto be
bp:
	K = 0
	aU = df
	aV = aS
	aW = aT
	aX = K
	aY = K
	aZ = K
	a0 = K
	a1 = K
	a2 = K
	a3 = K
	a4 = K
	a5 = K
	a6 = K
	a7 = K
	a8 = K
	a9 = K
	ba = K
	bb = K
	bc = K
	bd = K
	be = K
	goto g
bm:
	G = 0
	aU = df
	aV = de
	aW = aT
	aX = G
	aY = G
	aZ = G
	a0 = G
	a1 = G
	a2 = G
	a3 = G
	a4 = G
	a5 = G
	a6 = G
	a7 = G
	a8 = G
	a9 = G
	ba = G
	bb = G
	bc = G
	bd = G
	be = G
	goto g
bg:
	aA = da
	goto bh
bk:
	if aA == 0 {
		goto br
	}
	ih = Fn9482(m, am, aR, aA)
	a = m.M
br:
	ii = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(am+191)), 0, 1))) = b(ii)
	ij = *I(p.Add(a, v(u(ab))+4))
	ik = Fn9478(m, am)
	a = m.M
	*I(p.Add(a, v(u(ab))+4)) = ij + ik + 1
	goto bl
bi:
	hK = 0
	goto bj
bn:
	cl = iA
	goto bo
bq:
	*I(p.Add(a, v(u(c))+32)) = 803002
	goto c
aM:
	io = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
	dj = f + 2
	*I(p.Add(a, v(u(c))+12)) = dj
	if ae != 0 {
		goto b
	}
	if io&255 != 0 {
		goto bs
	}
	dk = 1
bt:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 4))) = dk
	bQ = dj
	bR = W
	cn = o
	bS = d
	bT = t
	bU = w
	bV = x
	bW = y
	bX = z
	bY = A
	bZ = C
	b0 = D
	b1 = F
	b2 = L
	b3 = N
	b4 = P
	b5 = R
	b6 = T
	b7 = V
	b8 = X
	b9 = Y
	ca = Z
	cb = ac
	cc = 0
	goto d
bs:
	dk = 2
	goto bt
aK:
	iC = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 3280, 8))) = iC
	dl = f + 9
	*I(p.Add(a, v(u(c))+12)) = dl
	if ag != 0 {
		goto b
	}
	bQ = dl
	bR = W
	cn = o
	bS = d
	bT = t
	bU = w
	bV = x
	bW = y
	bX = z
	bY = A
	bZ = C
	b0 = D
	b1 = F
	b2 = L
	b3 = N
	b4 = P
	b5 = R
	b6 = T
	b7 = V
	b8 = X
	b9 = Y
	ca = Z
	cb = ac
	cc = ae
	goto d
aI:
	ip = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 3288, 2))) = h(ip)
	dn = f + 3
	*I(p.Add(a, v(u(c))+12)) = dn
	if ak != 0 {
		goto b
	}
	fp = dn
	fq = W
	hL = o
	fr = d
	fs = t
	ft = w
	fu = x
	fv = y
	fw = z
	fx = A
	fy = C
	fz = D
	fA = F
	fB = L
	fC = N
	fD = P
	fE = R
	fF = T
	fG = V
	fH = X
	fI = Y
	fJ = Z
	fK = ac
	fL = ae
	fM = ag
	goto l
aG:
	iq = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3290, 1))) = b(iq)
	dp = f + 2
	*I(p.Add(a, v(u(c))+12)) = dp
	if au != 0 {
		goto b
	}
	fN = dp
	fO = W
	hM = o
	fP = d
	fQ = t
	fR = w
	fS = x
	fT = y
	fU = z
	fV = A
	fW = C
	fX = D
	fY = F
	fZ = L
	f0 = N
	f1 = P
	f2 = R
	f3 = T
	f4 = V
	f5 = X
	f6 = Y
	f7 = Z
	f8 = ac
	f9 = ae
	ga = ag
	gb = ak
	goto k
aE:
	ir = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3291, 1))) = b(ir)
	dr = f + 2
	*I(p.Add(a, v(u(c))+12)) = dr
	if aJ != 0 {
		goto b
	}
	gc = dr
	gd = W
	hN = o
	ge = d
	gf = t
	gg = w
	gh = x
	gi = y
	gj = z
	gk = A
	gl = C
	gm = D
	gn = F
	gp = L
	gq = N
	gr = P
	gs = R
	gt = T
	gu = V
	gv = X
	gw = Y
	gx = Z
	gy = ac
	gz = ae
	gA = ag
	gB = ak
	gC = au
	goto j
ay:
	ds = d + at
	*I(p.Add(a, v(u(c))+12)) = ds
	gD = ds
	gE = W
	hO = o
	gF = d
	gG = aJ
	gH = t
	gI = w
	gJ = x
	gK = y
	gL = z
	gM = A
	gN = C
	gO = D
	gP = F
	gQ = L
	gR = N
	gS = P
	gT = R
	gU = T
	gV = V
	gW = X
	gX = Y
	gY = Z
	gZ = ac
	g0 = ae
	g1 = ag
	g2 = ak
	g3 = au
	goto i
aA:
	hQ = aD
	goto aB
ae:
	ch = hz + base.I32_wrap_i64(cq)
	*I(p.Add(a, v(u(U))+12)) = ch
	if hy != 0 {
		k = U
		l = aC
		n = ap
		goto a
	}
	it = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 124, 4)))
	hA = it + (cg ^ -1)
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 144, 4))) = hA
	hS = cp - base.I64_extend32_s(cq)
	if hS != base.I64_extend_i32_u(hA) {
		*I(p.Add(a, v(u(U))+32)) = 330197
		k = U
		l = aC
		n = ap
		goto a
	}
	*I(p.Add(a, v(u(U))+92)) = ch
	*I(p.Add(a, v(u(U))+12)) = ch + base.I32_wrap_i64(hS)
	k = U
	l = 1
	n = ap
	goto a
}
func Fn53059(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ec, c, w, ed, ee, bL, cF, ef, bM, cG, eg, bN, bO, eh, bP, cH i
	var bj, cI, bQ, cJ, bR, ei, bS, bT, ej, bU, bV, ek, el, em, en, eo i
	var ep, eq, cK, er, bW, es, et, eu, ev, ew, ex, cL, cM, ey, bk, ez i
	var bl, eA, bm, eB, cN, D, cO, cP, bX, eC, eD, bn, eE, bY, eF, eG i
	var bZ, eH, bo, eI, cQ, eJ, cR, eK, eL, eM, eN, eO, eP, eQ, eR, eS i
	var eT, eU, cS, eV, bp, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, bq i
	var e6, e7, e8, e9, fa, fb, fc, fd, cT, fe, ff, fg, fh, s, fi, fj i
	var fk, fl, fm, br, cU, n, bs, fn, fo, V, fp, bt, cV, bu, fq, fr i
	var fs, e, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, y, fF i
	var fG, cW, cX, b0, W, o, b1, b2, cY, fH, cZ, c0, c1, b3, c2, c3 i
	var c4, c5, c6, c7, c8, fI, c9, da, fJ, db, dc, dd, b4, de, df, dg i
	var dh, di, dj, fK, fL, fM, fN, X, z, fO, fP, fQ, fR, fS, fT, fU i
	var fV, dk, dl, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8 i
	var f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, dm, gn i
	var gp, gq, gr, gs, gt, gu, gv, gw, gx, E, gy, bv, gz, b5, gA, gB i
	var gC, F, gD, gE, gF, gG, gH, gI, gJ, dn, gK, gL, gM, do, dp, b6 i
	var gN, Y, gO, gP, bw, dq, dr, ds, b7, dt, du, dv, b8, dw, gQ, b9 i
	var gR, gS, bx, ca, dx, gT, cb, by, gU, gV, dy, dz, gW, gX, gY, gZ i
	var bz, g0, cc, g1, g2, g3, G, g4, g5, g6, g7, g8, g9, ha, hb, hc i
	var cd, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, dA, hn, ho, hp, hq i
	var bA, dB, dC, hr, hs, bB, dD, dE, ht, hu, A, dF, dG, dH, dI, dJ i
	var hv, hw, bC, dK, dL, hx, hy, C, dM, dN, dO, dP, dQ, hz, hA, hB i
	var hC, ce, dR, bD, dS, cf, hD, Z, hE, dT, hF, cg, hG, hH, K, ch i
	var hI, hJ, bE, dU, ci, dV, dW, dX, hK, hL, cj, hM, dY, bF, ck, hN i
	var aa, hO, dZ, hP, cl, hQ, hR, L, hS, ab, hT, hU, hV, hW, hX, hY i
	var t, hZ, ac, h0, h1, h2, h3, h4, h5, h6, h7, h8, ad, h9, ae, ia i
	var ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, in, io, af, ip, ag i
	var iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, ah, iE i
	var ai, iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, aj i
	var iT, ak, iU, iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7 i
	var q, i8, i9, ja, jb, jc, jd, je, jf, r, jg, jh, ji, jj, jk, jl i
	var jm, jn, al, jo, jp, jq, jr, js, jt, g, ju, am, jv, jw, jx, jy i
	var jz, jA, jB, jC, jD, an, jE, jF, jG, d0, ao, jH, jI, jJ, jK, jL i
	var jM, jN, jO, jP, jQ, jR, jS, jT, jU, ap, jV, jW, jX, d1, aq, jY i
	var jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, ka, kb, ar, kc, as i
	var kd, ke, kf, kg, kh, ki, kj, kk, kl, km, kn, ko, kp, kq, at, kr i
	var au, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD, kE, kF, av i
	var kG, aw, kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS, kT, kU i
	var ax, kV, ay, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7, k8 i
	var k9, az, la, aA, lb, lc, ld, le, lf, lg, lh, li, lj, lk, ll, lm i
	var ln, lo, aB, lp, lq, lr, ls, lt, lu, f, lv, aC, lw, lx, ly, lz i
	var lA, lB, lC, lD, lE, aD, lF, lG, lH, d2, aE, lI, lJ, lK, lL, lM i
	var lN, lO, lP, lQ, lR, lS, lT, lU, lV, aF, lW, lX, lY, d3, aG, lZ i
	var l4, l5, l6, l7, l8, l9, ma, mb, mc, md, me, mf, mg, aH, mh, aI i
	var mi, mj, mk, ml, mm, mn, mo, mp, mq, mr, ms, mt, mu, mv, aJ, mw i
	var aK, mx, my, mz, mA, mB, mC, mD, mE, mF, mG, mH, mI, mJ, mK, aL i
	var mL, aM, mM, mN, mO, mP, mQ, mR, mS, mT, mU, mV, mW, mX, mY, mZ i
	var aN, m0, aO, m1, m2, m3, m4, m5, m6, m7, m8, m9, na, nb, nc, nd i
	var ne, aP, nf, aQ, ng, nh, ni, nj, nk, nl, nm, nn, no, np, nq, nr i
	var ns, nt, aR, nu, aS, nv, nw, nx, ny, nz, nA, nB, nC, nD, nE, nF i
	var nG, nH, nI, aT, nJ, aU, nK, nL, nM, nN, nO, nP, nQ, nR, nS, nT i
	var nU, nV, nW, nX, aV, nY, nZ, n0, n1, n2, n3, d, n4, aW, n5, n6 i
	var n7, n8, n9, oa, ob, oc, od, aX, oe, aY, of, og, oh, oi, oj, ok i
	var ol, om, on, oo, op, oq, or, os, aZ, ot, a0, ou, ov, ow, ox, oy i
	var oz, oA, oB, oC, oD, oE, oF, oG, oH, a1, oI, a2, oJ, oK, oL, oM i
	var oN, oO, oP, oQ, oR, oS, oT, oU, oV, oW, a3, oX, a4, oY, oZ, o0 i
	var o1, o2, o3, o4, o5, o6, o7, o8, o9, pa, pb, a5, pc, a6, pd, pe i
	var pf, pg, ph, pi, pj, pk, pl, pm, pn, po, pp, pq, a7, pr, a8, ps i
	var pt, pu, pv, pw, px, py, pz, pA, pB, pC, pD, pE, pF, a9, pG, ba i
	var pH, pI, pJ, pK, pL, pM, pN, pO, pP, pQ, pR, pS, pT, pU, bb, pV i
	var bc, pW, pX, pY, pZ, p0, p1, p2, p3, p4, p5, p6, p7, p8, p9, bd i
	var qa, be, qb, qc, qd, qe, qf, qg, qh, qi, qj, qk, ql, qm, qn, qo i
	var bf, qp, bg, qq, qr, qs, qt, qu, qv, qw, qx, qy, qz, qA, qB, qC i
	var qD, bh, qE, bi, qF, qG, qH, qI, qJ, qK, qL, qM, qN, qO, qP, qQ i
	var qR, qS, qT, bG, qU, cm, qV, qW, qX, N, qY, qZ, q0, q1, bH, q2 i
	var cn, q3, q4, q5, O, q6, q7, q8, q9, bI, ra, co, rb, rc, rd, P i
	var re, rf, rg, rh, bJ, ri, cp, rj, rk, rl, Q, rm, rn, ro, x, rp i
	var rq, cq, d4, rr, cr, d5, rs, cs, ct, rt, cu, d6, bK, d7, cv, d8 i
	var cw, ru, cx, cy, rv, cz, cA, rw, rx, ry, rz, rA, rB, rC, rD, rE i
	var rF, rG, rH, rI, rJ, rK, rL, rM, rN, rO, rP, rQ, rR, rS, rT, cB i
	var d9, rU, ea, rV, rW, rX, rY, rZ, r0, r1, r2, r3, r4, r5, r6, r7 i
	var r8, r9, sa, sb, sc, sd, eb i
	var se, sf, sg, sh, l, si, sj, sk, cC, sl, sm, sn, cD, so, sp, sq j
	var R, sr, ss, st, su, sv, sw, cE, sx, sy, sz, T, sA, sB, sC, sD j
	var sE, sF, sG, sH, sI, sJ, sK, sL, sM, sN, sO, sP, sQ, sR, sS, sT j
	var sU, sV, sW, sX, sY, sZ, s0, s1, s2, s3, s4, s5, s6, s7, s8, s9 j
	var ta, tb, tc, td, te, tf, tg, th, ti, tj, tk, tl, tm, tn, to, tp j
	var tq, tr, ts, tt, tu, tv, tw, tx, ty, tz, tA, tB, tC, tD, tE, tF j
	var tG, tH, tI, tJ, tK, tL, tM, tN, tO j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ek, en, ep, et, eA, eC, eF, eI, eK, eM, eP, eS, eX, e0, e2, e4
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e7, fa, fc, fi, fn, fq, ft, fw, fC, f5, f8, ga, ge, gh, gt, gM
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gP, g7, hh, hK, jd, jl, rw, rz, rG, rN, rP, rY, r0, r9, sb
	ec = m.G0
	c = ec - 1776
	m.G0 = c
	w = Fn9626(m, c+640)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	ee = *I(p.Add(a, base.MemoryEA32(m, u(w), 0, 4)))
	bL = 0
	cF = Fn64572(m, ee, 65536, bL, bL)
	a = m.M
	if cF == bL {
		goto al
	}
	*J(p.Add(a, base.MemoryEA32(m, u(cF), 0, 8))) = 0
al:
	ef = *I(p.Add(a, u(w)))
	bM = 0
	cG = Fn64572(m, ef, 2, bM, bM)
	a = m.M
	if cG == bM {
		goto am
	}
	*J(p.Add(a, base.MemoryEA32(m, u(cG), 0, 8))) = 13576
am:
	eg = *I(p.Add(a, u(w)))
	bN = 0
	bO = Fn64572(m, eg, 512, bN, bN)
	a = m.M
	if bO == bN {
		goto an
	}
	*I(p.Add(a, base.MemoryEA32(m, u(bO), 4, 8))) = 6
	*I(p.Add(a, u(bO))) = 11149128
an:
	eh = *I(p.Add(a, u(w)))
	bP = 0
	cH = Fn64572(m, eh, 128, bP, bP)
	a = m.M
	if cH == bP {
		goto ao
	}
	*J(p.Add(a, base.MemoryEA32(m, u(cH), 0, 8))) = 13168
ao:
	bj = 50
ap:
	cI = i(*B(p.Add(a, base.MemoryEA(m, v(u(bj+i(k[24]))), 0, 1))))
	if cI == 47 {
		goto o
	}
	if cI == 92 {
		goto o
	}
	bQ = -1
	cJ = bj + bQ
	if cJ != bQ {
		bj = cJ
		goto ap
	}
	bR = bQ
aq:
	ei = *I(p.Add(a, u(w)))
	bS = 0
	bT = Fn64572(m, ei, 64, bS, bS)
	a = m.M
	if bT == bS {
		goto ar
	}
	*I(p.Add(a, base.MemoryEA32(m, u(bT), 4, 8))) = 49 - bR
	*I(p.Add(a, u(bT))) = bR + 518333
ar:
	ej = *I(p.Add(a, u(w)))
	bU = 0
	bV = Fn64572(m, ej, 256, bU, bU)
	a = m.M
	if bV == bU {
		goto as
	}
	*I(p.Add(a, base.MemoryEA32(m, u(bV), 4, 8))) = 23
	*I(p.Add(a, u(bV))) = 85486
as:
	ek = Fn9627(m, w, 13576, 0)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto at
	}
	ep = Fn9629(m, w)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	cK = *I(p.Add(a, base.MemoryEA32(m, 0, 14853848, 14853852)))
	if 5 < u(cK) {
		goto p
	}
	if i(1)<<(uint(cK)%32)&46 == 0 {
		goto p
	}
	er = 0
	bW = *I(p.Add(a, base.MemoryEA32(m, 0, 18404984, 18404988)))
	if bW == er {
		goto q
	}
	es = i(*B(p.Add(a, base.MemoryEA32(m, u(bW), 0, 1))))
	if es == 0 {
		goto q
	}
	et = Fn7951(m, 14853828, bW)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	ev = 0
	ew = *I(p.Add(a, k[25]))
	ex = i(*S(p.Add(a, k[26])))
	if ex < ev {
		goto au
	}
	cL = 14853828
av:
	cM = i(*B(p.Add(a, base.MemoryEA32(m, u(cL), 0, 1))))
	if cM == 35 {
		goto i
	}
	if cM == 46 {
		goto i
	}
	ey = 14853828
	bk = 0
	ez = *I(p.Add(a, base.MemoryEA32(m, 14853828, 4, 8)))
	bl = i(*S(p.Add(a, base.MemoryEA32(m, 14853828, 11, 12))))
	eA = base.B2i32(bl < bk)
	if bl < bk {
		goto aw
	}
	bm = bl
ax:
	if bm != 0 {
		goto ay
	}
	bX = 3
r:
	if bX == 0 {
		goto i
	}
	eC = Fn7949(m, 14853828, 0, 1499234, 1)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
i:
	bn = Fn52838(m, c+640, 3, 13567)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA32(m, u(bn), 0, 4))) = 11150376
	bY = bn + 4
	eF = Fn9639(m, bY, 1520021, 6)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto j
	}
	bZ = 0
	eH = *I(p.Add(a, k[25]))
	bo = i(*S(p.Add(a, k[26])))
	eI = base.B2i32(bo < bZ)
	if bo < bZ {
		goto az
	}
	cQ = 14853828
aA:
	eJ = *I(p.Add(a, k[27]))
	if bo < bZ {
		goto aB
	}
	cR = bo
aC:
	eK = Fn9639(m, bY, cQ, cR)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto j
	}
	eM = Fn9639(m, bY, 15655, 25)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto j
	}
	e4 = Fn59015(m, bn)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
aD:
	bq = Fn52838(m, c+640, 3, 13546)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA32(m, u(bq), 0, 4))) = 11150376
	e7 = Fn9639(m, bq+4, 481634, 20)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto aE
	}
	fc = Fn59015(m, bq)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
aF:
	cT = base.B2i32(l0 == 0)
	fe = Fn54842(m, 18408256, cT, 5242880)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	if fe != 10 {
		goto g
	}
	fg = Fn58549(m, cT)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	if fg != 10 {
		goto g
	}
	s = *I(p.Add(a, k[28]))
	if l0 != 0 {
		goto aG
	}
	fi = 0
	fj = *I(p.Add(a, k[29]))
	fk = *I(p.Add(a, base.MemoryEA32(m, 0, 18405612, 18405616)))
	fl = Fn53470(m, -2, fj, s, fk, 7, 4)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto aH
	}
	if fl != 10 {
		goto g
	}
	br = c + 648
	l = 0
	*J(p.Add(a, base.MemoryEA32(m, u(br), 0, 8))) = l
	cU = c + 656
	n = 0
	*I(p.Add(a, base.MemoryEA32(m, u(cU), 0, 4))) = n
	bs = c + 660
	*I(p.Add(a, u(br))) = bs
	*J(p.Add(a, base.MemoryEA32(m, u(c), 640, 648))) = l
	*I(p.Add(a, base.MemoryEA32(m, u(c), 1180, 1184))) = n
	*J(p.Add(a, v(u(c))+1172)) = l
	*I(p.Add(a, v(u(c))+644)) = bs
	fn = 652
	fo = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(652), 4)))))
	V = 1
	fp = fo + V
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(652), 4))), u(fp))
	bt = c + 1192
	*J(p.Add(a, base.MemoryEA32(m, u(bt), 0, 8))) = l
	cV = c + 1200
	*I(p.Add(a, base.MemoryEA32(m, u(cV), 0, 4))) = n
	bu = c + 1204
	*I(p.Add(a, u(bt))) = bu
	*J(p.Add(a, base.MemoryEA32(m, u(c), 1184, 1192))) = l
	*I(p.Add(a, base.MemoryEA32(m, u(c), 1724, 1728))) = n
	*J(p.Add(a, v(u(c))+1716)) = l
	*I(p.Add(a, v(u(c))+1188)) = bu
	fq = 1196
	fr = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(1196), 4)))))
	fs = fr + V
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(1196), 4))), u(fs))
	*I(p.Add(a, base.MemoryEA32(m, u(c), 1732, 1736))) = n
	*B(p.Add(a, v(u(c))+1730)) = b(n)
	*I(p.Add(a, base.MemoryEA32(m, u(c), 1744, 1748))) = n
	e = c + 640
	*J(p.Add(a, base.MemoryEA32(m, u(e), 544, 552))) = l
	*J(p.Add(a, u(bt))) = l
	*J(p.Add(a, base.MemoryEA32(m, u(e), 1120, 1128))) = l
	*B(p.Add(a, base.MemoryEA32(m, u(e), 1128, 1129))) = b(V)
	*I(p.Add(a, v(u(e))+1084)) = n
	*J(p.Add(a, v(u(e))+1076)) = l
	*I(p.Add(a, v(u(e))+548)) = bu
	*I(p.Add(a, u(cV))) = n
	*I(p.Add(a, u(bt))) = bu
	ft = 556
	fu = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(556), 4)))))
	fv = fu + V
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(556), 4))), u(fv))
	*J(p.Add(a, u(e))) = l
	*J(p.Add(a, u(br))) = l
	*I(p.Add(a, v(u(e))+540)) = n
	*J(p.Add(a, v(u(e))+532)) = l
	*I(p.Add(a, u(cU))) = n
	*I(p.Add(a, v(u(e))+4)) = bs
	*I(p.Add(a, u(br))) = bs
	fw = 12
	fx = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4)))))
	fy = fx + V
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4))), u(fy))
	*J(p.Add(a, v(u(e))+1104)) = 12231
	*J(p.Add(a, v(u(e))+1096)) = l
	*H(p.Add(a, v(u(e))+1088)) = h(n)
	*B(p.Add(a, v(u(e))+1090)) = b(n)
	*I(p.Add(a, v(u(e))+1112)) = e
	Fn57559(m, e)
	a = m.M
	fz = Fn53285(m, -2, 7, c+640)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto h
	}
	Fn57561(m, c+640)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto h
	}
	if fz != 0 {
		goto aI
	}
	fC = Fn53157(m, c+640)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto h
	}
g:
	Fn53096(m)
	a = m.M
	sd = m.ExcPending
	if sd != 0 {
		goto a
	}
	eb = 1
aJ:
	m.G0 = c + 1776
	return eb
a:
	return 0
o:
	bR = bj
	goto aq
at:
	em = i(m.ExcTag)
	se = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	en = Fn9629(m, w)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	{
		m.ExcTag = u(em)
		m.ExcVals[0] = v(se)
		m.ExcPending = 1
	}
	goto a
p:
	bp = Fn52838(m, c+640, 3, 13547)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA32(m, u(bp), 0, 4))) = 11150376
	eX = Fn9639(m, bp+4, 481071, 21)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto aK
	}
	e2 = Fn59015(m, bp)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	goto aF
q:
	eR = i(*S(p.Add(a, k[26])))
	if -1 < eR {
		goto aL
	}
	eS = 0
	*I(p.Add(a, k[27])) = 1
	eT = *I(p.Add(a, k[25]))
	cS = eT
aM:
	eV = 46
	*H(p.Add(a, base.MemoryEA32(m, u(cS), 0, 2))) = h(eV)
	goto aD
au:
	cL = ew
	goto av
ay:
	eB = *I(p.Add(a, k[25]))
	if bl < bk {
		goto aN
	}
	cN = ey
aO:
	D = bk
aP:
	cO = i(*B(p.Add(a, base.MemoryEA32(m, u(cN+D), 0, 1))))
	if cO == 47 {
		goto s
	}
	if cO == 92 {
		goto s
	}
	cP = D + 1
	if bm != cP {
		D = cP
		goto aP
	}
t:
	bX = 2
	goto r
aw:
	bm = ez
	goto ax
aN:
	cN = eB
	goto aO
s:
	if bm == D {
		goto t
	}
	if D == -1 {
		goto t
	}
	bX = base.B2i32(D != 0)
	goto r
j:
	eO = i(m.ExcTag)
	sf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	eP = Fn59015(m, bn)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	{
		m.ExcTag = u(eO)
		m.ExcVals[0] = v(sf)
		m.ExcPending = 1
	}
	goto a
az:
	cQ = eH
	goto aA
aB:
	cR = eJ
	goto aC
aL:
	eU = 1
	*B(p.Add(a, k[26])) = b(eU)
	cS = 14853828
	goto aM
aK:
	eZ = i(m.ExcTag)
	sg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	e0 = Fn59015(m, bp)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	{
		m.ExcTag = u(eZ)
		m.ExcVals[0] = v(sg)
		m.ExcPending = 1
	}
	goto a
aE:
	e9 = i(m.ExcTag)
	sh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	fa = Fn59015(m, bq)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	{
		m.ExcTag = u(e9)
		m.ExcVals[0] = v(sh)
		m.ExcPending = 1
	}
	goto a
k:
	*J(p.Add(a, base.MemoryEA32(m, u(c), 104, 112))) = 4295047709
	gc = 0
	*I(p.Add(a, v(u(c))+96)) = gc
	gd = *I(p.Add(a, k[30]))
	*I(p.Add(a, v(u(c))+100)) = gd
	ge = Fn9423(m, 18404992, 85, 313780, c+96)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+80)) = -2
	*J(p.Add(a, v(u(c))+88)) = 4295047709
	gg = *I(p.Add(a, k[30]))
	*I(p.Add(a, v(u(c))+84)) = gg
	gh = Fn9423(m, 18405088, 85, 313780, c+80)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	gj = base.AtomicLoad32_8u(m, i(0), i(18405208))
	if gj&1 != 0 {
		goto u
	}
	gk = Fn8947(m, 18405208)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	if gk == 0 {
		goto u
	}
	gm = 0
	*I(p.Add(a, k[31])) = 11149128
	dm = 9359917
	*I(p.Add(a, k[32])) = dm
	*I(p.Add(a, k[33])) = 18405088
	*I(p.Add(a, k[34])) = dm
	*I(p.Add(a, k[35])) = 18405196
	*I(p.Add(a, k[36])) = 14814388
	gn = *I(p.Add(a, k[29]))
	*I(p.Add(a, k[37])) = gn
	*I(p.Add(a, k[38])) = gm
	Fn8949(m, 18405208)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
u:
	gq = base.AtomicLoad32_8u(m, i(0), i(18405220))
	if gq&1 != 0 {
		goto v
	}
	gr = Fn8947(m, 18405220)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	if gr == 0 {
		goto v
	}
	gt = 0
	*I(p.Add(a, k[39])) = 9359917
	gu = *I(p.Add(a, k[28]))
	*I(p.Add(a, k[40])) = gu
	Fn8949(m, 18405220)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
v:
	Fn53158(m, 18405176, 18405212)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	gx = m.G1
	E = gx + 380
	gy = *I(p.Add(a, base.MemoryEA32(m, u(E), 0, 4)))
	bv = *I(p.Add(a, base.MemoryEA32(m, u(gy), 0, 4)))
	gz = *I(p.Add(a, base.MemoryEA32(m, u(bv), 8, 12)))
	b5 = *I(p.Add(a, v(u(bv))+4))
	if u(gz-b5) < 8 {
		goto aQ
	}
	*I(p.Add(a, v(u(bv))+4)) = b5 + 8
	F = b5
aR:
	if F != 0 {
		goto aS
	}
	gD = *I(p.Add(a, base.MemoryEA32(m, u(l3), 4, 8)))
	*I(p.Add(a, base.MemoryEA32(m, u(gD), 0, 4))) = 0
aT:
	gG = base.AtomicLoad32_8u(m, i(0), i(18405256))
	if gG&1 != 0 {
		goto w
	}
	gH = Fn8947(m, 18405256)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	if gH == 0 {
		goto w
	}
	gJ = 0
	*I(p.Add(a, k[41])) = 11149128
	dn = 9359917
	*I(p.Add(a, k[42])) = dn
	*I(p.Add(a, k[43])) = 18404992
	*I(p.Add(a, k[44])) = dn
	*I(p.Add(a, k[45])) = 18405244
	*I(p.Add(a, k[46])) = 14814388
	gK = *I(p.Add(a, k[47]))
	*I(p.Add(a, k[48])) = gK
	*I(p.Add(a, k[49])) = gJ
	Fn8949(m, 18405256)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
w:
	gM = 0
	do = *I(p.Add(a, base.MemoryEA32(m, 0, 18408260, 18408264)))
	dp = *I(p.Add(a, base.MemoryEA32(m, 0, 18408264, 18408268)))
	if do == dp {
		goto aU
	}
	b6 = do
aV:
	gN = *I(p.Add(a, base.MemoryEA32(m, u(b6), 0, 4)))
	Y = Fn9055(m, 8)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	if Y == 0 {
		goto aW
	}
	*I(p.Add(a, base.MemoryEA32(m, u(Y), 4, 8))) = 9359917
	*I(p.Add(a, u(Y))) = gN
	gP = 0
	bw = *I(p.Add(a, k[50]))
	dq = *I(p.Add(a, k[51]))
	if u(dq) <= u(bw) {
		goto aX
	}
	*I(p.Add(a, base.MemoryEA32(m, u(bw), 0, 4))) = Y
	by = bw + 4
x:
	*I(p.Add(a, k[50])) = by
	gU = *I(p.Add(a, base.MemoryEA32(m, u(by+-4), 0, 4)))
	Fn53158(m, 18405224, gU)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	dy = b6 + 224
	if dy != dp {
		b6 = dy
		goto aV
	}
aU:
	gZ = *I(p.Add(a, u(E)))
	bz = *I(p.Add(a, base.MemoryEA32(m, u(gZ), 0, 4)))
	g0 = *I(p.Add(a, base.MemoryEA32(m, u(bz), 8, 12)))
	cc = *I(p.Add(a, v(u(bz))+4))
	if u(g0-cc) < 8 {
		goto aY
	}
	*I(p.Add(a, v(u(bz))+4)) = cc + 8
	G = cc
aZ:
	if G != 0 {
		goto a0
	}
	g4 = *I(p.Add(a, v(u(l3))+4))
	*I(p.Add(a, base.MemoryEA32(m, u(g4), 0, 4))) = 0
a1:
	g7 = 0
	g8 = *I(p.Add(a, k[52]))
	g9 = Fn53668(m, g8, 1)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	*I(p.Add(a, k[52])) = g9
	hb = *I(p.Add(a, k[53]))
	Fn56590(m, hb)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	cd = Fn9055(m, 56)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	if cd == 0 {
		goto a2
	}
	he = Fn53161(m, cd, 200)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a3
	}
	hp = 0
	*I(p.Add(a, k[54])) = he
	*I(p.Add(a, k[55])) = hp
	hq = m.G0
	bA = hq - 32
	dB = bA + 16
	cC = 0
	*J(p.Add(a, base.MemoryEA32(m, u(dB), 0, 8))) = cC
	dC = bA + 24
	*J(p.Add(a, base.MemoryEA32(m, u(dC), 0, 8))) = cC
	*J(p.Add(a, base.MemoryEA32(m, u(bA), 8, 16))) = cC
	sl = *J(p.Add(a, v(u(bA))+8))
	*J(p.Add(a, base.MemoryEA32(m, 18404932, 0, 8))) = sl
	sm = *J(p.Add(a, u(dB)))
	*J(p.Add(a, base.MemoryEA32(m, 18404940, 0, 8))) = sm
	sn = *J(p.Add(a, u(dC)))
	*J(p.Add(a, base.MemoryEA32(m, 18404948, 0, 8))) = sn
	hr = 0
	*I(p.Add(a, k[56])) = hr
	hs = m.G0
	bB = hs - 32
	dD = bB + 16
	cD = 0
	*J(p.Add(a, base.MemoryEA32(m, u(dD), 0, 8))) = cD
	dE = bB + 24
	*J(p.Add(a, base.MemoryEA32(m, u(dE), 0, 8))) = cD
	*J(p.Add(a, base.MemoryEA32(m, u(bB), 8, 16))) = cD
	so = *J(p.Add(a, v(u(bB))+8))
	*J(p.Add(a, base.MemoryEA32(m, 18404848, 0, 8))) = so
	sp = *J(p.Add(a, u(dD)))
	*J(p.Add(a, base.MemoryEA32(m, 18404856, 0, 8))) = sp
	sq = *J(p.Add(a, u(dE)))
	*J(p.Add(a, base.MemoryEA32(m, 18404864, 0, 8))) = sq
	ht = 0
	*I(p.Add(a, k[57])) = ht
	hu = m.G0
	A = hu - 48
	dF = A + 8
	R = 0
	*J(p.Add(a, base.MemoryEA32(m, u(dF), 0, 8))) = R
	dG = A + 16
	*J(p.Add(a, base.MemoryEA32(m, u(dG), 0, 8))) = R
	dH = A + 24
	*J(p.Add(a, base.MemoryEA32(m, u(dH), 0, 8))) = R
	dI = A + 32
	*J(p.Add(a, base.MemoryEA32(m, u(dI), 0, 8))) = R
	dJ = A + 40
	*J(p.Add(a, base.MemoryEA32(m, u(dJ), 0, 8))) = R
	*J(p.Add(a, base.MemoryEA32(m, u(A), 0, 8))) = R
	sr = *J(p.Add(a, u(A)))
	*J(p.Add(a, base.MemoryEA32(m, 18404880, 0, 8))) = sr
	ss = *J(p.Add(a, u(dF)))
	*J(p.Add(a, base.MemoryEA32(m, 18404888, 0, 8))) = ss
	st = *J(p.Add(a, u(dG)))
	*J(p.Add(a, base.MemoryEA32(m, 18404896, 0, 8))) = st
	su = *J(p.Add(a, u(dH)))
	*J(p.Add(a, base.MemoryEA32(m, 18404904, 0, 8))) = su
	sv = *J(p.Add(a, u(dI)))
	*J(p.Add(a, base.MemoryEA32(m, 18404912, 0, 8))) = sv
	sw = *J(p.Add(a, u(dJ)))
	*J(p.Add(a, base.MemoryEA32(m, 18404920, 0, 8))) = sw
	hv = 0
	*I(p.Add(a, k[58])) = hv
	hw = m.G0
	bC = hw - 32
	dK = bC + 16
	cE = 0
	*J(p.Add(a, base.MemoryEA32(m, u(dK), 0, 8))) = cE
	dL = bC + 24
	*J(p.Add(a, base.MemoryEA32(m, u(dL), 0, 8))) = cE
	*J(p.Add(a, base.MemoryEA32(m, u(bC), 8, 16))) = cE
	sx = *J(p.Add(a, v(u(bC))+8))
	*J(p.Add(a, base.MemoryEA32(m, 18405616, 0, 8))) = sx
	sy = *J(p.Add(a, u(dK)))
	*J(p.Add(a, base.MemoryEA32(m, 18405624, 0, 8))) = sy
	sz = *J(p.Add(a, u(dL)))
	*J(p.Add(a, base.MemoryEA32(m, 18405632, 0, 8))) = sz
	hx = 0
	*I(p.Add(a, k[59])) = hx
	hy = m.G0
	C = hy - 48
	dM = C + 8
	T = 0
	*J(p.Add(a, base.MemoryEA32(m, u(dM), 0, 8))) = T
	dN = C + 16
	*J(p.Add(a, base.MemoryEA32(m, u(dN), 0, 8))) = T
	dO = C + 24
	*J(p.Add(a, base.MemoryEA32(m, u(dO), 0, 8))) = T
	dP = C + 32
	*J(p.Add(a, base.MemoryEA32(m, u(dP), 0, 8))) = T
	dQ = C + 40
	*J(p.Add(a, base.MemoryEA32(m, u(dQ), 0, 8))) = T
	*J(p.Add(a, base.MemoryEA32(m, u(C), 0, 8))) = T
	sA = *J(p.Add(a, u(C)))
	*J(p.Add(a, base.MemoryEA32(m, 18405644, 0, 8))) = sA
	sB = *J(p.Add(a, u(dM)))
	*J(p.Add(a, base.MemoryEA32(m, 18405652, 0, 8))) = sB
	sC = *J(p.Add(a, u(dN)))
	*J(p.Add(a, base.MemoryEA32(m, 18405660, 0, 8))) = sC
	sD = *J(p.Add(a, u(dO)))
	*J(p.Add(a, base.MemoryEA32(m, 18405668, 0, 8))) = sD
	sE = *J(p.Add(a, u(dP)))
	*J(p.Add(a, base.MemoryEA32(m, 18405676, 0, 8))) = sE
	sF = *J(p.Add(a, u(dQ)))
	*J(p.Add(a, base.MemoryEA32(m, 18405684, 0, 8))) = sF
	hz = Fn57687(m, 0)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	hB = 0
	hC = 1
	*B(p.Add(a, k[60])) = b(hC)
	*I(p.Add(a, k[61])) = hz
	ce = *I(p.Add(a, k[62]))
	if ce == hB {
		goto y
	}
	dR = 1409887
	bD = c + 640
	if ce != 0 {
		cf = ce
		goto z
	}
	dS = *I(p.Add(a, base.MemoryEA32(m, u(bD), 0, 4)))
	if dS != 0 {
		cf = dS
		goto z
	}
	K = 0
l:
	*I(p.Add(a, base.MemoryEA32(m, u(c), 452, 456))) = K
	if K == 0 {
		goto y
	}
	ch = K
a4:
	hI = Fn53162(m, c+136, ch)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	if hI == 0 {
		goto a5
	}
	bE = 50
a6:
	dU = i(*B(p.Add(a, base.MemoryEA(m, v(u(bE+i(k[24]))), 0, 1))))
	if dU == 47 {
		goto A
	}
	if dU == 92 {
		goto A
	}
	ci = -1
	dV = bE + ci
	if dV != ci {
		bE = dV
		goto a6
	}
	dW = ci
a7:
	dX = 64
	*I(p.Add(a, base.MemoryEA32(m, u(c+dX), 0, 4))) = ch
	*J(p.Add(a, base.MemoryEA32(m, u(c+56), 0, 8))) = 11056
	*I(p.Add(a, base.MemoryEA32(m, u(c+48), 0, 4))) = 1048576
	*I(p.Add(a, base.MemoryEA32(m, u(c+44), 0, 4))) = dW + 518333
	*I(p.Add(a, base.MemoryEA32(m, u(c+40), 0, 4))) = dX
	*J(p.Add(a, base.MemoryEA32(m, u(c+32), 0, 8))) = 21773
	*I(p.Add(a, base.MemoryEA32(m, u(c+24), 0, 4))) = 128
	*I(p.Add(a, base.MemoryEA32(m, u(c+20), 0, 4))) = 11149128
	*I(p.Add(a, base.MemoryEA32(m, u(c+16), 0, 4))) = 512
	*J(p.Add(a, v(u(c))+8)) = 2
	*I(p.Add(a, u(c))) = 65536
	hK = Fn16056(m, 1, c)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
a8:
	dY = 1409887
	bF = c + 640
	ck = *I(p.Add(a, base.MemoryEA32(m, u(bF), 0, 4)))
	if ck != 0 {
		goto a9
	}
	L = 0
m:
	*I(p.Add(a, v(u(c))+452)) = L
	if L != 0 {
		ch = L
		goto a4
	}
y:
	Fn58489(m)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	ab = Fn49958(m)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	hU = *I(p.Add(a, base.MemoryEA32(m, u(ab), 0, 4)))
	hV = *I(p.Add(a, base.MemoryEA32(m, u(hU), 40, 44)))
	m.T0[hV].(func(*base.Module, i, i))(m, ab, 1)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	hX = *I(p.Add(a, u(ab)))
	hY = *I(p.Add(a, base.MemoryEA32(m, u(hX), 4, 8)))
	t = m.T0[hY].(func(*base.Module, i) i)(m, ab)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto B
	}
	ac = Fn11138(m, c+640, 536869)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto B
	}
	h1 = *I(p.Add(a, base.MemoryEA32(m, u(t), 0, 4)))
	h2 = *I(p.Add(a, base.MemoryEA32(m, u(h1), 8, 12)))
	m.T0[h2].(func(*base.Module, i, i))(m, t, ac)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto ba
	}
	h7 = i(*S(p.Add(a, base.MemoryEA32(m, u(ac), 11, 12))))
	if -1 < h7 {
		goto bb
	}
	h8 = *I(p.Add(a, u(ac)))
	Fn9058(m, h8)
	a = m.M
bb:
	ad = Fn11138(m, c+640, 456402)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	ae = Fn11138(m, c+628, 872451)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto C
	}
	ib = *I(p.Add(a, u(t)))
	ic = *I(p.Add(a, base.MemoryEA32(m, u(ib), 12, 16)))
	m.T0[ic].(func(*base.Module, i, i, i, i))(m, t, 0, ad, ae)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto bc
	}
	il = i(*S(p.Add(a, base.MemoryEA32(m, u(ae), 11, 12))))
	if -1 < il {
		goto bd
	}
	im = *I(p.Add(a, u(ae)))
	Fn9058(m, im)
	a = m.M
bd:
	in = i(*S(p.Add(a, base.MemoryEA32(m, u(ad), 11, 12))))
	if -1 < in {
		goto be
	}
	io = *I(p.Add(a, u(ad)))
	Fn9058(m, io)
	a = m.M
be:
	af = Fn11138(m, c+640, 284586)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	ag = Fn11138(m, c+616, 871819)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto D
	}
	ir = *I(p.Add(a, u(t)))
	is = *I(p.Add(a, base.MemoryEA32(m, u(ir), 12, 16)))
	m.T0[is].(func(*base.Module, i, i, i, i))(m, t, 1, af, ag)
	a = m.M
	it = m.ExcPending
	if it != 0 {
		goto bf
	}
	iA = i(*S(p.Add(a, base.MemoryEA32(m, u(ag), 11, 12))))
	if -1 < iA {
		goto bg
	}
	iB = *I(p.Add(a, u(ag)))
	Fn9058(m, iB)
	a = m.M
bg:
	iC = i(*S(p.Add(a, base.MemoryEA32(m, u(af), 11, 12))))
	if -1 < iC {
		goto bh
	}
	iD = *I(p.Add(a, u(af)))
	Fn9058(m, iD)
	a = m.M
bh:
	ah = Fn11138(m, c+640, 537026)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	ai = Fn11138(m, c+604, 873055)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto E
	}
	iG = *I(p.Add(a, u(t)))
	iH = *I(p.Add(a, base.MemoryEA32(m, u(iG), 12, 16)))
	m.T0[iH].(func(*base.Module, i, i, i, i))(m, t, 2, ah, ai)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto bi
	}
	iP = i(*S(p.Add(a, base.MemoryEA32(m, u(ai), 11, 12))))
	if -1 < iP {
		goto bj
	}
	iQ = *I(p.Add(a, u(ai)))
	Fn9058(m, iQ)
	a = m.M
bj:
	iR = i(*S(p.Add(a, base.MemoryEA32(m, u(ah), 11, 12))))
	if -1 < iR {
		goto bk
	}
	iS = *I(p.Add(a, u(ah)))
	Fn9058(m, iS)
	a = m.M
bk:
	aj = Fn11138(m, c+640, 316032)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	ak = Fn11138(m, c+452, 1437480)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto F
	}
	iV = *I(p.Add(a, u(t)))
	iW = *I(p.Add(a, base.MemoryEA32(m, u(iV), 16, 20)))
	m.T0[iW].(func(*base.Module, i, i, i, i))(m, t, 0, aj, ak)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto bl
	}
	i4 = i(*S(p.Add(a, base.MemoryEA32(m, u(ak), 11, 12))))
	if -1 < i4 {
		goto bm
	}
	i5 = *I(p.Add(a, u(ak)))
	Fn9058(m, i5)
	a = m.M
bm:
	i6 = i(*S(p.Add(a, base.MemoryEA32(m, u(aj), 11, 12))))
	if -1 < i6 {
		goto bn
	}
	i7 = *I(p.Add(a, u(aj)))
	Fn9058(m, i7)
	a = m.M
bn:
	q = Fn15420(m, c+640)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	i9 = Fn9639(m, q, 1476063, 22)
	a = m.M
	ja = m.ExcPending
	if ja != 0 {
		goto d
	}
	jb = Fn8123(m, i9, 64)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto d
	}
	jd = Fn9639(m, jb, 876299, 10)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto d
	}
	Fn15195(m, c+592, q+4, c+452)
	a = m.M
	jf = m.ExcPending
	if jf != 0 {
		goto d
	}
	r = Fn15420(m, c+452)
	a = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto n
	}
	jh = Fn9639(m, r, 1476086, 19)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto e
	}
	jj = Fn8123(m, jh, 199)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto e
	}
	jl = Fn9639(m, jj, 876299, 10)
	a = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto e
	}
	Fn15195(m, c+440, r+4, c+136)
	a = m.M
	jn = m.ExcPending
	if jn != 0 {
		goto e
	}
	al = Fn49958(m)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto b
	}
	jp = *I(p.Add(a, base.MemoryEA32(m, u(al), 0, 4)))
	jq = *I(p.Add(a, base.MemoryEA32(m, u(jp), 40, 44)))
	m.T0[jq].(func(*base.Module, i, i))(m, al, 0)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto b
	}
	js = *I(p.Add(a, u(al)))
	jt = *I(p.Add(a, base.MemoryEA32(m, u(js), 4, 8)))
	g = m.T0[jt].(func(*base.Module, i) i)(m, al)
	a = m.M
	ju = m.ExcPending
	if ju != 0 {
		goto b
	}
	am = Fn11138(m, c+136, 114317)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto b
	}
	jw = *I(p.Add(a, base.MemoryEA32(m, u(g), 0, 4)))
	jx = *I(p.Add(a, base.MemoryEA32(m, u(jw), 8, 12)))
	m.T0[jx].(func(*base.Module, i, i))(m, g, am)
	a = m.M
	jy = m.ExcPending
	if jy != 0 {
		goto bo
	}
	jC = i(*S(p.Add(a, base.MemoryEA32(m, u(am), 11, 12))))
	if -1 < jC {
		goto bp
	}
	jD = *I(p.Add(a, u(am)))
	Fn9058(m, jD)
	a = m.M
bp:
	an = Fn11138(m, c+136, 404334)
	a = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto b
	}
	jF = *I(p.Add(a, base.MemoryEA32(m, u(c), 592, 596)))
	jG = i(*S(p.Add(a, base.MemoryEA32(m, u(c), 603, 604))))
	if jG < 0 {
		goto bq
	}
	d0 = c + 592
br:
	ao = Fn11138(m, c+428, d0)
	a = m.M
	jH = m.ExcPending
	if jH != 0 {
		goto G
	}
	jI = *I(p.Add(a, u(g)))
	jJ = *I(p.Add(a, base.MemoryEA32(m, u(jI), 12, 16)))
	m.T0[jJ].(func(*base.Module, i, i, i, i))(m, g, 0, an, ao)
	a = m.M
	jK = m.ExcPending
	if jK != 0 {
		goto bs
	}
	jR = i(*S(p.Add(a, base.MemoryEA32(m, u(ao), 11, 12))))
	if -1 < jR {
		goto bt
	}
	jS = *I(p.Add(a, u(ao)))
	Fn9058(m, jS)
	a = m.M
bt:
	jT = i(*S(p.Add(a, base.MemoryEA32(m, u(an), 11, 12))))
	if -1 < jT {
		goto bu
	}
	jU = *I(p.Add(a, u(an)))
	Fn9058(m, jU)
	a = m.M
bu:
	ap = Fn11138(m, c+136, 404565)
	a = m.M
	jV = m.ExcPending
	if jV != 0 {
		goto b
	}
	jW = *I(p.Add(a, v(u(c))+440))
	jX = i(*S(p.Add(a, v(u(c))+451)))
	if jX < 0 {
		goto bv
	}
	d1 = c + 440
bw:
	aq = Fn11138(m, c+416, d1)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto H
	}
	jZ = *I(p.Add(a, u(g)))
	j0 = *I(p.Add(a, base.MemoryEA32(m, u(jZ), 12, 16)))
	m.T0[j0].(func(*base.Module, i, i, i, i))(m, g, 1, ap, aq)
	a = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		goto bx
	}
	j8 = i(*S(p.Add(a, base.MemoryEA32(m, u(aq), 11, 12))))
	if -1 < j8 {
		goto by
	}
	j9 = *I(p.Add(a, u(aq)))
	Fn9058(m, j9)
	a = m.M
by:
	ka = i(*S(p.Add(a, base.MemoryEA32(m, u(ap), 11, 12))))
	if -1 < ka {
		goto bz
	}
	kb = *I(p.Add(a, u(ap)))
	Fn9058(m, kb)
	a = m.M
bz:
	ar = Fn11138(m, c+136, 376756)
	a = m.M
	kc = m.ExcPending
	if kc != 0 {
		goto b
	}
	as = Fn11138(m, c+404, 836332)
	a = m.M
	kd = m.ExcPending
	if kd != 0 {
		goto I
	}
	ke = *I(p.Add(a, u(g)))
	kf = *I(p.Add(a, base.MemoryEA32(m, u(ke), 12, 16)))
	m.T0[kf].(func(*base.Module, i, i, i, i))(m, g, 2, ar, as)
	a = m.M
	kg = m.ExcPending
	if kg != 0 {
		goto bA
	}
	kn = i(*S(p.Add(a, base.MemoryEA32(m, u(as), 11, 12))))
	if -1 < kn {
		goto bB
	}
	ko = *I(p.Add(a, u(as)))
	Fn9058(m, ko)
	a = m.M
bB:
	kp = i(*S(p.Add(a, base.MemoryEA32(m, u(ar), 11, 12))))
	if -1 < kp {
		goto bC
	}
	kq = *I(p.Add(a, u(ar)))
	Fn9058(m, kq)
	a = m.M
bC:
	at = Fn11138(m, c+136, 101609)
	a = m.M
	kr = m.ExcPending
	if kr != 0 {
		goto b
	}
	au = Fn11138(m, c+392, 871737)
	a = m.M
	ks = m.ExcPending
	if ks != 0 {
		goto J
	}
	kt = *I(p.Add(a, u(g)))
	ku = *I(p.Add(a, base.MemoryEA32(m, u(kt), 12, 16)))
	m.T0[ku].(func(*base.Module, i, i, i, i))(m, g, 3, at, au)
	a = m.M
	kv = m.ExcPending
	if kv != 0 {
		goto bD
	}
	kC = i(*S(p.Add(a, base.MemoryEA32(m, u(au), 11, 12))))
	if -1 < kC {
		goto bE
	}
	kD = *I(p.Add(a, u(au)))
	Fn9058(m, kD)
	a = m.M
bE:
	kE = i(*S(p.Add(a, base.MemoryEA32(m, u(at), 11, 12))))
	if -1 < kE {
		goto bF
	}
	kF = *I(p.Add(a, u(at)))
	Fn9058(m, kF)
	a = m.M
bF:
	av = Fn11138(m, c+136, 359772)
	a = m.M
	kG = m.ExcPending
	if kG != 0 {
		goto b
	}
	aw = Fn11138(m, c+380, 871852)
	a = m.M
	kH = m.ExcPending
	if kH != 0 {
		goto K
	}
	kI = *I(p.Add(a, u(g)))
	kJ = *I(p.Add(a, base.MemoryEA32(m, u(kI), 12, 16)))
	m.T0[kJ].(func(*base.Module, i, i, i, i))(m, g, 4, av, aw)
	a = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto bG
	}
	kR = i(*S(p.Add(a, base.MemoryEA32(m, u(aw), 11, 12))))
	if -1 < kR {
		goto bH
	}
	kS = *I(p.Add(a, u(aw)))
	Fn9058(m, kS)
	a = m.M
bH:
	kT = i(*S(p.Add(a, base.MemoryEA32(m, u(av), 11, 12))))
	if -1 < kT {
		goto bI
	}
	kU = *I(p.Add(a, u(av)))
	Fn9058(m, kU)
	a = m.M
bI:
	ax = Fn11138(m, c+136, 141045)
	a = m.M
	kV = m.ExcPending
	if kV != 0 {
		goto b
	}
	ay = Fn11138(m, c+368, 871769)
	a = m.M
	kW = m.ExcPending
	if kW != 0 {
		goto L
	}
	kX = *I(p.Add(a, u(g)))
	kY = *I(p.Add(a, base.MemoryEA32(m, u(kX), 12, 16)))
	m.T0[kY].(func(*base.Module, i, i, i, i))(m, g, 5, ax, ay)
	a = m.M
	kZ = m.ExcPending
	if kZ != 0 {
		goto bJ
	}
	k6 = i(*S(p.Add(a, base.MemoryEA32(m, u(ay), 11, 12))))
	if -1 < k6 {
		goto bK
	}
	k7 = *I(p.Add(a, u(ay)))
	Fn9058(m, k7)
	a = m.M
bK:
	k8 = i(*S(p.Add(a, base.MemoryEA32(m, u(ax), 11, 12))))
	if -1 < k8 {
		goto bL
	}
	k9 = *I(p.Add(a, u(ax)))
	Fn9058(m, k9)
	a = m.M
bL:
	az = Fn11138(m, c+136, 316032)
	a = m.M
	la = m.ExcPending
	if la != 0 {
		goto b
	}
	aA = Fn11138(m, c+356, 1432508)
	a = m.M
	lb = m.ExcPending
	if lb != 0 {
		goto M
	}
	lc = *I(p.Add(a, u(g)))
	ld = *I(p.Add(a, base.MemoryEA32(m, u(lc), 16, 20)))
	m.T0[ld].(func(*base.Module, i, i, i, i))(m, g, 0, az, aA)
	a = m.M
	le = m.ExcPending
	if le != 0 {
		goto bM
	}
	ll = i(*S(p.Add(a, base.MemoryEA32(m, u(aA), 11, 12))))
	if -1 < ll {
		goto bN
	}
	lm = *I(p.Add(a, u(aA)))
	Fn9058(m, lm)
	a = m.M
bN:
	ln = i(*S(p.Add(a, base.MemoryEA32(m, u(az), 11, 12))))
	if -1 < ln {
		goto bO
	}
	lo = *I(p.Add(a, u(az)))
	Fn9058(m, lo)
	a = m.M
bO:
	aB = Fn49958(m)
	a = m.M
	lp = m.ExcPending
	if lp != 0 {
		goto b
	}
	lq = *I(p.Add(a, base.MemoryEA32(m, u(aB), 0, 4)))
	lr = *I(p.Add(a, base.MemoryEA32(m, u(lq), 40, 44)))
	m.T0[lr].(func(*base.Module, i, i))(m, aB, 0)
	a = m.M
	ls = m.ExcPending
	if ls != 0 {
		goto b
	}
	lt = *I(p.Add(a, u(aB)))
	lu = *I(p.Add(a, base.MemoryEA32(m, u(lt), 4, 8)))
	f = m.T0[lu].(func(*base.Module, i) i)(m, aB)
	a = m.M
	lv = m.ExcPending
	if lv != 0 {
		goto b
	}
	aC = Fn11138(m, c+136, 114181)
	a = m.M
	lw = m.ExcPending
	if lw != 0 {
		goto b
	}
	lx = *I(p.Add(a, base.MemoryEA32(m, u(f), 0, 4)))
	ly = *I(p.Add(a, base.MemoryEA32(m, u(lx), 8, 12)))
	m.T0[ly].(func(*base.Module, i, i))(m, f, aC)
	a = m.M
	lz = m.ExcPending
	if lz != 0 {
		goto bP
	}
	lD = i(*S(p.Add(a, base.MemoryEA32(m, u(aC), 11, 12))))
	if -1 < lD {
		goto bQ
	}
	lE = *I(p.Add(a, u(aC)))
	Fn9058(m, lE)
	a = m.M
bQ:
	aD = Fn11138(m, c+136, 404334)
	a = m.M
	lF = m.ExcPending
	if lF != 0 {
		goto b
	}
	lG = *I(p.Add(a, v(u(c))+592))
	lH = i(*S(p.Add(a, v(u(c))+603)))
	if lH < 0 {
		goto bR
	}
	d2 = c + 592
bS:
	aE = Fn11138(m, c+344, d2)
	a = m.M
	lI = m.ExcPending
	if lI != 0 {
		goto N
	}
	lJ = *I(p.Add(a, u(f)))
	lK = *I(p.Add(a, base.MemoryEA32(m, u(lJ), 12, 16)))
	m.T0[lK].(func(*base.Module, i, i, i, i))(m, f, 0, aD, aE)
	a = m.M
	lL = m.ExcPending
	if lL != 0 {
		goto bT
	}
	lS = i(*S(p.Add(a, base.MemoryEA32(m, u(aE), 11, 12))))
	if -1 < lS {
		goto bU
	}
	lT = *I(p.Add(a, u(aE)))
	Fn9058(m, lT)
	a = m.M
bU:
	lU = i(*S(p.Add(a, base.MemoryEA32(m, u(aD), 11, 12))))
	if -1 < lU {
		goto bV
	}
	lV = *I(p.Add(a, u(aD)))
	Fn9058(m, lV)
	a = m.M
bV:
	aF = Fn11138(m, c+136, 404565)
	a = m.M
	lW = m.ExcPending
	if lW != 0 {
		goto b
	}
	lX = *I(p.Add(a, v(u(c))+440))
	lY = i(*S(p.Add(a, v(u(c))+451)))
	if lY < 0 {
		goto bW
	}
	d3 = c + 440
bX:
	aG = Fn11138(m, c+332, d3)
	a = m.M
	lZ = m.ExcPending
	if lZ != 0 {
		goto O
	}
	l4 = *I(p.Add(a, u(f)))
	l5 = *I(p.Add(a, base.MemoryEA32(m, u(l4), 12, 16)))
	m.T0[l5].(func(*base.Module, i, i, i, i))(m, f, 1, aF, aG)
	a = m.M
	l6 = m.ExcPending
	if l6 != 0 {
		goto bY
	}
	md = i(*S(p.Add(a, base.MemoryEA32(m, u(aG), 11, 12))))
	if -1 < md {
		goto bZ
	}
	me = *I(p.Add(a, u(aG)))
	Fn9058(m, me)
	a = m.M
bZ:
	mf = i(*S(p.Add(a, base.MemoryEA32(m, u(aF), 11, 12))))
	if -1 < mf {
		goto b0
	}
	mg = *I(p.Add(a, u(aF)))
	Fn9058(m, mg)
	a = m.M
b0:
	aH = Fn11138(m, c+136, 399420)
	a = m.M
	mh = m.ExcPending
	if mh != 0 {
		goto b
	}
	aI = Fn11138(m, c+320, 873197)
	a = m.M
	mi = m.ExcPending
	if mi != 0 {
		goto P
	}
	mj = *I(p.Add(a, u(f)))
	mk = *I(p.Add(a, base.MemoryEA32(m, u(mj), 12, 16)))
	m.T0[mk].(func(*base.Module, i, i, i, i))(m, f, 2, aH, aI)
	a = m.M
	ml = m.ExcPending
	if ml != 0 {
		goto b1
	}
	ms = i(*S(p.Add(a, base.MemoryEA32(m, u(aI), 11, 12))))
	if -1 < ms {
		goto b2
	}
	mt = *I(p.Add(a, u(aI)))
	Fn9058(m, mt)
	a = m.M
b2:
	mu = i(*S(p.Add(a, base.MemoryEA32(m, u(aH), 11, 12))))
	if -1 < mu {
		goto b3
	}
	mv = *I(p.Add(a, u(aH)))
	Fn9058(m, mv)
	a = m.M
b3:
	aJ = Fn11138(m, c+136, 376756)
	a = m.M
	mw = m.ExcPending
	if mw != 0 {
		goto b
	}
	aK = Fn11138(m, c+308, 836245)
	a = m.M
	mx = m.ExcPending
	if mx != 0 {
		goto Q
	}
	my = *I(p.Add(a, u(f)))
	mz = *I(p.Add(a, base.MemoryEA32(m, u(my), 12, 16)))
	m.T0[mz].(func(*base.Module, i, i, i, i))(m, f, 3, aJ, aK)
	a = m.M
	mA = m.ExcPending
	if mA != 0 {
		goto b4
	}
	mH = i(*S(p.Add(a, base.MemoryEA32(m, u(aK), 11, 12))))
	if -1 < mH {
		goto b5
	}
	mI = *I(p.Add(a, u(aK)))
	Fn9058(m, mI)
	a = m.M
b5:
	mJ = i(*S(p.Add(a, base.MemoryEA32(m, u(aJ), 11, 12))))
	if -1 < mJ {
		goto b6
	}
	mK = *I(p.Add(a, u(aJ)))
	Fn9058(m, mK)
	a = m.M
b6:
	aL = Fn11138(m, c+136, 403370)
	a = m.M
	mL = m.ExcPending
	if mL != 0 {
		goto b
	}
	aM = Fn11138(m, c+296, 873229)
	a = m.M
	mM = m.ExcPending
	if mM != 0 {
		goto R
	}
	mN = *I(p.Add(a, u(f)))
	mO = *I(p.Add(a, base.MemoryEA32(m, u(mN), 12, 16)))
	m.T0[mO].(func(*base.Module, i, i, i, i))(m, f, 4, aL, aM)
	a = m.M
	mP = m.ExcPending
	if mP != 0 {
		goto b7
	}
	mW = i(*S(p.Add(a, base.MemoryEA32(m, u(aM), 11, 12))))
	if -1 < mW {
		goto b8
	}
	mX = *I(p.Add(a, u(aM)))
	Fn9058(m, mX)
	a = m.M
b8:
	mY = i(*S(p.Add(a, base.MemoryEA32(m, u(aL), 11, 12))))
	if -1 < mY {
		goto b9
	}
	mZ = *I(p.Add(a, u(aL)))
	Fn9058(m, mZ)
	a = m.M
b9:
	aN = Fn11138(m, c+136, 369742)
	a = m.M
	m0 = m.ExcPending
	if m0 != 0 {
		goto b
	}
	aO = Fn11138(m, c+284, 871898)
	a = m.M
	m1 = m.ExcPending
	if m1 != 0 {
		goto S
	}
	m2 = *I(p.Add(a, u(f)))
	m3 = *I(p.Add(a, base.MemoryEA32(m, u(m2), 12, 16)))
	m.T0[m3].(func(*base.Module, i, i, i, i))(m, f, 5, aN, aO)
	a = m.M
	m4 = m.ExcPending
	if m4 != 0 {
		goto ca
	}
	nb = i(*S(p.Add(a, base.MemoryEA32(m, u(aO), 11, 12))))
	if -1 < nb {
		goto cb
	}
	nc = *I(p.Add(a, u(aO)))
	Fn9058(m, nc)
	a = m.M
cb:
	nd = i(*S(p.Add(a, base.MemoryEA32(m, u(aN), 11, 12))))
	if -1 < nd {
		goto cc
	}
	ne = *I(p.Add(a, u(aN)))
	Fn9058(m, ne)
	a = m.M
cc:
	aP = Fn11138(m, c+136, 362294)
	a = m.M
	nf = m.ExcPending
	if nf != 0 {
		goto b
	}
	aQ = Fn11138(m, c+272, 983796)
	a = m.M
	ng = m.ExcPending
	if ng != 0 {
		goto T
	}
	nh = *I(p.Add(a, u(f)))
	ni = *I(p.Add(a, base.MemoryEA32(m, u(nh), 12, 16)))
	m.T0[ni].(func(*base.Module, i, i, i, i))(m, f, 6, aP, aQ)
	a = m.M
	nj = m.ExcPending
	if nj != 0 {
		goto cd
	}
	nq = i(*S(p.Add(a, base.MemoryEA32(m, u(aQ), 11, 12))))
	if -1 < nq {
		goto ce
	}
	nr = *I(p.Add(a, u(aQ)))
	Fn9058(m, nr)
	a = m.M
ce:
	ns = i(*S(p.Add(a, base.MemoryEA32(m, u(aP), 11, 12))))
	if -1 < ns {
		goto cf
	}
	nt = *I(p.Add(a, u(aP)))
	Fn9058(m, nt)
	a = m.M
cf:
	aR = Fn11138(m, c+136, 263953)
	a = m.M
	nu = m.ExcPending
	if nu != 0 {
		goto b
	}
	aS = Fn11138(m, c+260, 873358)
	a = m.M
	nv = m.ExcPending
	if nv != 0 {
		goto U
	}
	nw = *I(p.Add(a, u(f)))
	nx = *I(p.Add(a, base.MemoryEA32(m, u(nw), 12, 16)))
	m.T0[nx].(func(*base.Module, i, i, i, i))(m, f, 7, aR, aS)
	a = m.M
	ny = m.ExcPending
	if ny != 0 {
		goto cg
	}
	nF = i(*S(p.Add(a, base.MemoryEA32(m, u(aS), 11, 12))))
	if -1 < nF {
		goto ch
	}
	nG = *I(p.Add(a, u(aS)))
	Fn9058(m, nG)
	a = m.M
ch:
	nH = i(*S(p.Add(a, base.MemoryEA32(m, u(aR), 11, 12))))
	if -1 < nH {
		goto ci
	}
	nI = *I(p.Add(a, u(aR)))
	Fn9058(m, nI)
	a = m.M
ci:
	aT = Fn11138(m, c+136, 316032)
	a = m.M
	nJ = m.ExcPending
	if nJ != 0 {
		goto b
	}
	aU = Fn11138(m, c+356, 1431800)
	a = m.M
	nK = m.ExcPending
	if nK != 0 {
		goto V
	}
	nL = *I(p.Add(a, u(f)))
	nM = *I(p.Add(a, base.MemoryEA32(m, u(nL), 16, 20)))
	m.T0[nM].(func(*base.Module, i, i, i, i))(m, f, 0, aT, aU)
	a = m.M
	nN = m.ExcPending
	if nN != 0 {
		goto cj
	}
	nU = i(*S(p.Add(a, base.MemoryEA32(m, u(aU), 11, 12))))
	if -1 < nU {
		goto ck
	}
	nV = *I(p.Add(a, u(aU)))
	Fn9058(m, nV)
	a = m.M
ck:
	nW = i(*S(p.Add(a, base.MemoryEA32(m, u(aT), 11, 12))))
	if -1 < nW {
		goto cl
	}
	nX = *I(p.Add(a, u(aT)))
	Fn9058(m, nX)
	a = m.M
cl:
	aV = Fn49958(m)
	a = m.M
	nY = m.ExcPending
	if nY != 0 {
		goto b
	}
	nZ = *I(p.Add(a, base.MemoryEA32(m, u(aV), 0, 4)))
	n0 = *I(p.Add(a, base.MemoryEA32(m, u(nZ), 40, 44)))
	m.T0[n0].(func(*base.Module, i, i))(m, aV, 1)
	a = m.M
	n1 = m.ExcPending
	if n1 != 0 {
		goto b
	}
	n2 = *I(p.Add(a, u(aV)))
	n3 = *I(p.Add(a, base.MemoryEA32(m, u(n2), 4, 8)))
	d = m.T0[n3].(func(*base.Module, i) i)(m, aV)
	a = m.M
	n4 = m.ExcPending
	if n4 != 0 {
		goto b
	}
	aW = Fn11138(m, c+136, 342509)
	a = m.M
	n5 = m.ExcPending
	if n5 != 0 {
		goto b
	}
	n6 = *I(p.Add(a, base.MemoryEA32(m, u(d), 0, 4)))
	n7 = *I(p.Add(a, base.MemoryEA32(m, u(n6), 8, 12)))
	m.T0[n7].(func(*base.Module, i, i))(m, d, aW)
	a = m.M
	n8 = m.ExcPending
	if n8 != 0 {
		goto cm
	}
	oc = i(*S(p.Add(a, base.MemoryEA32(m, u(aW), 11, 12))))
	if -1 < oc {
		goto cn
	}
	od = *I(p.Add(a, u(aW)))
	Fn9058(m, od)
	a = m.M
cn:
	aX = Fn11138(m, c+136, 459957)
	a = m.M
	oe = m.ExcPending
	if oe != 0 {
		goto b
	}
	aY = Fn11138(m, c+248, 778036)
	a = m.M
	of = m.ExcPending
	if of != 0 {
		goto W
	}
	og = *I(p.Add(a, u(d)))
	oh = *I(p.Add(a, base.MemoryEA32(m, u(og), 12, 16)))
	m.T0[oh].(func(*base.Module, i, i, i, i))(m, d, 0, aX, aY)
	a = m.M
	oi = m.ExcPending
	if oi != 0 {
		goto co
	}
	op = i(*S(p.Add(a, base.MemoryEA32(m, u(aY), 11, 12))))
	if -1 < op {
		goto cp
	}
	oq = *I(p.Add(a, u(aY)))
	Fn9058(m, oq)
	a = m.M
cp:
	or = i(*S(p.Add(a, base.MemoryEA32(m, u(aX), 11, 12))))
	if -1 < or {
		goto cq
	}
	os = *I(p.Add(a, u(aX)))
	Fn9058(m, os)
	a = m.M
cq:
	aZ = Fn11138(m, c+136, 457019)
	a = m.M
	ot = m.ExcPending
	if ot != 0 {
		goto b
	}
	a0 = Fn11138(m, c+236, 872524)
	a = m.M
	ou = m.ExcPending
	if ou != 0 {
		goto X
	}
	ov = *I(p.Add(a, u(d)))
	ow = *I(p.Add(a, base.MemoryEA32(m, u(ov), 12, 16)))
	m.T0[ow].(func(*base.Module, i, i, i, i))(m, d, 1, aZ, a0)
	a = m.M
	ox = m.ExcPending
	if ox != 0 {
		goto cr
	}
	oE = i(*S(p.Add(a, base.MemoryEA32(m, u(a0), 11, 12))))
	if -1 < oE {
		goto cs
	}
	oF = *I(p.Add(a, u(a0)))
	Fn9058(m, oF)
	a = m.M
cs:
	oG = i(*S(p.Add(a, base.MemoryEA32(m, u(aZ), 11, 12))))
	if -1 < oG {
		goto ct
	}
	oH = *I(p.Add(a, u(aZ)))
	Fn9058(m, oH)
	a = m.M
ct:
	a1 = Fn11138(m, c+136, 392301)
	a = m.M
	oI = m.ExcPending
	if oI != 0 {
		goto b
	}
	a2 = Fn11138(m, c+224, 872807)
	a = m.M
	oJ = m.ExcPending
	if oJ != 0 {
		goto Y
	}
	oK = *I(p.Add(a, u(d)))
	oL = *I(p.Add(a, base.MemoryEA32(m, u(oK), 12, 16)))
	m.T0[oL].(func(*base.Module, i, i, i, i))(m, d, 2, a1, a2)
	a = m.M
	oM = m.ExcPending
	if oM != 0 {
		goto cu
	}
	oT = i(*S(p.Add(a, base.MemoryEA32(m, u(a2), 11, 12))))
	if -1 < oT {
		goto cv
	}
	oU = *I(p.Add(a, u(a2)))
	Fn9058(m, oU)
	a = m.M
cv:
	oV = i(*S(p.Add(a, base.MemoryEA32(m, u(a1), 11, 12))))
	if -1 < oV {
		goto cw
	}
	oW = *I(p.Add(a, u(a1)))
	Fn9058(m, oW)
	a = m.M
cw:
	a3 = Fn11138(m, c+136, 456897)
	a = m.M
	oX = m.ExcPending
	if oX != 0 {
		goto b
	}
	a4 = Fn11138(m, c+212, 984218)
	a = m.M
	oY = m.ExcPending
	if oY != 0 {
		goto Z
	}
	oZ = *I(p.Add(a, u(d)))
	o0 = *I(p.Add(a, base.MemoryEA32(m, u(oZ), 12, 16)))
	m.T0[o0].(func(*base.Module, i, i, i, i))(m, d, 3, a3, a4)
	a = m.M
	o1 = m.ExcPending
	if o1 != 0 {
		goto cx
	}
	o8 = i(*S(p.Add(a, base.MemoryEA32(m, u(a4), 11, 12))))
	if -1 < o8 {
		goto cy
	}
	o9 = *I(p.Add(a, u(a4)))
	Fn9058(m, o9)
	a = m.M
cy:
	pa = i(*S(p.Add(a, base.MemoryEA32(m, u(a3), 11, 12))))
	if -1 < pa {
		goto cz
	}
	pb = *I(p.Add(a, u(a3)))
	Fn9058(m, pb)
	a = m.M
cz:
	a5 = Fn11138(m, c+136, 254619)
	a = m.M
	pc = m.ExcPending
	if pc != 0 {
		goto b
	}
	a6 = Fn11138(m, c+200, 984082)
	a = m.M
	pd = m.ExcPending
	if pd != 0 {
		goto aa
	}
	pe = *I(p.Add(a, u(d)))
	pf = *I(p.Add(a, base.MemoryEA32(m, u(pe), 12, 16)))
	m.T0[pf].(func(*base.Module, i, i, i, i))(m, d, 4, a5, a6)
	a = m.M
	pg = m.ExcPending
	if pg != 0 {
		goto cA
	}
	pn = i(*S(p.Add(a, base.MemoryEA32(m, u(a6), 11, 12))))
	if -1 < pn {
		goto cB
	}
	po = *I(p.Add(a, u(a6)))
	Fn9058(m, po)
	a = m.M
cB:
	pp = i(*S(p.Add(a, base.MemoryEA32(m, u(a5), 11, 12))))
	if -1 < pp {
		goto cC
	}
	pq = *I(p.Add(a, u(a5)))
	Fn9058(m, pq)
	a = m.M
cC:
	a7 = Fn11138(m, c+136, 454108)
	a = m.M
	pr = m.ExcPending
	if pr != 0 {
		goto b
	}
	a8 = Fn11138(m, c+188, 983850)
	a = m.M
	ps = m.ExcPending
	if ps != 0 {
		goto ab
	}
	pt = *I(p.Add(a, u(d)))
	pu = *I(p.Add(a, base.MemoryEA32(m, u(pt), 12, 16)))
	m.T0[pu].(func(*base.Module, i, i, i, i))(m, d, 5, a7, a8)
	a = m.M
	pv = m.ExcPending
	if pv != 0 {
		goto cD
	}
	pC = i(*S(p.Add(a, base.MemoryEA32(m, u(a8), 11, 12))))
	if -1 < pC {
		goto cE
	}
	pD = *I(p.Add(a, u(a8)))
	Fn9058(m, pD)
	a = m.M
cE:
	pE = i(*S(p.Add(a, base.MemoryEA32(m, u(a7), 11, 12))))
	if -1 < pE {
		goto cF
	}
	pF = *I(p.Add(a, u(a7)))
	Fn9058(m, pF)
	a = m.M
cF:
	a9 = Fn11138(m, c+136, 456402)
	a = m.M
	pG = m.ExcPending
	if pG != 0 {
		goto b
	}
	ba = Fn11138(m, c+176, 984027)
	a = m.M
	pH = m.ExcPending
	if pH != 0 {
		goto ac
	}
	pI = *I(p.Add(a, u(d)))
	pJ = *I(p.Add(a, base.MemoryEA32(m, u(pI), 12, 16)))
	m.T0[pJ].(func(*base.Module, i, i, i, i))(m, d, 6, a9, ba)
	a = m.M
	pK = m.ExcPending
	if pK != 0 {
		goto cG
	}
	pR = i(*S(p.Add(a, base.MemoryEA32(m, u(ba), 11, 12))))
	if -1 < pR {
		goto cH
	}
	pS = *I(p.Add(a, u(ba)))
	Fn9058(m, pS)
	a = m.M
cH:
	pT = i(*S(p.Add(a, base.MemoryEA32(m, u(a9), 11, 12))))
	if -1 < pT {
		goto cI
	}
	pU = *I(p.Add(a, u(a9)))
	Fn9058(m, pU)
	a = m.M
cI:
	bb = Fn11138(m, c+136, 332065)
	a = m.M
	pV = m.ExcPending
	if pV != 0 {
		goto b
	}
	bc = Fn11138(m, c+164, 860566)
	a = m.M
	pW = m.ExcPending
	if pW != 0 {
		goto ad
	}
	pX = *I(p.Add(a, u(d)))
	pY = *I(p.Add(a, base.MemoryEA32(m, u(pX), 12, 16)))
	m.T0[pY].(func(*base.Module, i, i, i, i))(m, d, 7, bb, bc)
	a = m.M
	pZ = m.ExcPending
	if pZ != 0 {
		goto cJ
	}
	p6 = i(*S(p.Add(a, base.MemoryEA32(m, u(bc), 11, 12))))
	if -1 < p6 {
		goto cK
	}
	p7 = *I(p.Add(a, u(bc)))
	Fn9058(m, p7)
	a = m.M
cK:
	p8 = i(*S(p.Add(a, base.MemoryEA32(m, u(bb), 11, 12))))
	if -1 < p8 {
		goto cL
	}
	p9 = *I(p.Add(a, u(bb)))
	Fn9058(m, p9)
	a = m.M
cL:
	bd = Fn11138(m, c+136, 332051)
	a = m.M
	qa = m.ExcPending
	if qa != 0 {
		goto b
	}
	be = Fn11138(m, c+152, 860519)
	a = m.M
	qb = m.ExcPending
	if qb != 0 {
		goto ae
	}
	qc = *I(p.Add(a, u(d)))
	qd = *I(p.Add(a, base.MemoryEA32(m, u(qc), 12, 16)))
	m.T0[qd].(func(*base.Module, i, i, i, i))(m, d, 8, bd, be)
	a = m.M
	qe = m.ExcPending
	if qe != 0 {
		goto cM
	}
	ql = i(*S(p.Add(a, base.MemoryEA32(m, u(be), 11, 12))))
	if -1 < ql {
		goto cN
	}
	qm = *I(p.Add(a, u(be)))
	Fn9058(m, qm)
	a = m.M
cN:
	qn = i(*S(p.Add(a, base.MemoryEA32(m, u(bd), 11, 12))))
	if -1 < qn {
		goto cO
	}
	qo = *I(p.Add(a, u(bd)))
	Fn9058(m, qo)
	a = m.M
cO:
	bf = Fn11138(m, c+136, 316032)
	a = m.M
	qp = m.ExcPending
	if qp != 0 {
		goto b
	}
	bg = Fn11138(m, c+356, 1439473)
	a = m.M
	qq = m.ExcPending
	if qq != 0 {
		goto af
	}
	qr = *I(p.Add(a, u(d)))
	qs = *I(p.Add(a, base.MemoryEA32(m, u(qr), 16, 20)))
	m.T0[qs].(func(*base.Module, i, i, i, i))(m, d, 0, bf, bg)
	a = m.M
	qt = m.ExcPending
	if qt != 0 {
		goto cP
	}
	qA = i(*S(p.Add(a, base.MemoryEA32(m, u(bg), 11, 12))))
	if -1 < qA {
		goto cQ
	}
	qB = *I(p.Add(a, u(bg)))
	Fn9058(m, qB)
	a = m.M
cQ:
	qC = i(*S(p.Add(a, base.MemoryEA32(m, u(bf), 11, 12))))
	if -1 < qC {
		goto cR
	}
	qD = *I(p.Add(a, u(bf)))
	Fn9058(m, qD)
	a = m.M
cR:
	bh = Fn11138(m, c+136, 456993)
	a = m.M
	qE = m.ExcPending
	if qE != 0 {
		goto b
	}
	bi = Fn11138(m, c+356, 1437718)
	a = m.M
	qF = m.ExcPending
	if qF != 0 {
		goto ag
	}
	qG = *I(p.Add(a, u(d)))
	qH = *I(p.Add(a, base.MemoryEA32(m, u(qG), 16, 20)))
	m.T0[qH].(func(*base.Module, i, i, i, i))(m, d, 1, bh, bi)
	a = m.M
	qI = m.ExcPending
	if qI != 0 {
		goto cS
	}
	qP = i(*S(p.Add(a, base.MemoryEA32(m, u(bi), 11, 12))))
	if -1 < qP {
		goto cT
	}
	qQ = *I(p.Add(a, u(bi)))
	Fn9058(m, qQ)
	a = m.M
cT:
	qR = i(*S(p.Add(a, base.MemoryEA32(m, u(bh), 11, 12))))
	if -1 < qR {
		goto cU
	}
	qS = *I(p.Add(a, u(bh)))
	Fn9058(m, qS)
	a = m.M
cU:
	qT = *I(p.Add(a, u(E)))
	bG = *I(p.Add(a, base.MemoryEA32(m, u(qT), 0, 4)))
	qU = *I(p.Add(a, base.MemoryEA32(m, u(bG), 8, 12)))
	cm = *I(p.Add(a, v(u(bG))+4))
	if u(qU-cm) < 8 {
		goto cV
	}
	*I(p.Add(a, v(u(bG))+4)) = cm + 8
	N = cm
cW:
	if N != 0 {
		goto cX
	}
	qY = *I(p.Add(a, base.MemoryEA32(m, u(l2), 4, 8)))
	*I(p.Add(a, base.MemoryEA32(m, u(qY), 0, 4))) = 0
cY:
	q1 = *I(p.Add(a, u(E)))
	bH = *I(p.Add(a, base.MemoryEA32(m, u(q1), 0, 4)))
	q2 = *I(p.Add(a, base.MemoryEA32(m, u(bH), 8, 12)))
	cn = *I(p.Add(a, v(u(bH))+4))
	if u(q2-cn) < 8 {
		goto cZ
	}
	*I(p.Add(a, v(u(bH))+4)) = cn + 8
	O = cn
c0:
	if O != 0 {
		goto c1
	}
	q6 = *I(p.Add(a, v(u(l2))+4))
	*I(p.Add(a, base.MemoryEA32(m, u(q6), 0, 4))) = 0
c2:
	q9 = *I(p.Add(a, u(E)))
	bI = *I(p.Add(a, base.MemoryEA32(m, u(q9), 0, 4)))
	ra = *I(p.Add(a, base.MemoryEA32(m, u(bI), 8, 12)))
	co = *I(p.Add(a, v(u(bI))+4))
	if u(ra-co) < 8 {
		goto c3
	}
	*I(p.Add(a, v(u(bI))+4)) = co + 8
	P = co
c4:
	if P != 0 {
		goto c5
	}
	re = *I(p.Add(a, v(u(l2))+4))
	*I(p.Add(a, base.MemoryEA32(m, u(re), 0, 4))) = 0
c6:
	rh = *I(p.Add(a, u(E)))
	bJ = *I(p.Add(a, base.MemoryEA32(m, u(rh), 0, 4)))
	ri = *I(p.Add(a, base.MemoryEA32(m, u(bJ), 8, 12)))
	cp = *I(p.Add(a, v(u(bJ))+4))
	if u(ri-cp) < 8 {
		goto c7
	}
	*I(p.Add(a, v(u(bJ))+4)) = cp + 8
	Q = cp
c8:
	if Q != 0 {
		goto c9
	}
	rm = *I(p.Add(a, v(u(l2))+4))
	*I(p.Add(a, base.MemoryEA32(m, u(rm), 0, 4))) = 0
da:
	x = Fn9626(m, c+136)
	a = m.M
	rp = m.ExcPending
	if rp != 0 {
		goto b
	}
	rq = *I(p.Add(a, base.MemoryEA32(m, u(x), 0, 4)))
	cq = 0
	d4 = Fn64572(m, rq, 65536, cq, cq)
	a = m.M
	if d4 == cq {
		goto db
	}
	*J(p.Add(a, base.MemoryEA32(m, u(d4), 0, 8))) = 0
db:
	rr = *I(p.Add(a, u(x)))
	cr = 0
	d5 = Fn64572(m, rr, 2, cr, cr)
	a = m.M
	if d5 == cr {
		goto dc
	}
	*J(p.Add(a, base.MemoryEA32(m, u(d5), 0, 8))) = 13577
dc:
	rs = *I(p.Add(a, u(x)))
	cs = 0
	ct = Fn64572(m, rs, 512, cs, cs)
	a = m.M
	if ct == cs {
		goto dd
	}
	*I(p.Add(a, base.MemoryEA32(m, u(ct), 4, 8))) = 6
	*I(p.Add(a, u(ct))) = 11149128
dd:
	rt = *I(p.Add(a, u(x)))
	cu = 0
	d6 = Fn64572(m, rt, 128, cu, cu)
	a = m.M
	if d6 == cu {
		goto de
	}
	*J(p.Add(a, base.MemoryEA32(m, u(d6), 0, 8))) = 13305
de:
	bK = 50
df:
	d7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bK+i(k[24]))), 0, 1))))
	if d7 == 47 {
		goto ah
	}
	if d7 == 92 {
		goto ah
	}
	cv = -1
	d8 = bK + cv
	if d8 != cv {
		bK = d8
		goto df
	}
	cw = cv
dg:
	ru = *I(p.Add(a, u(x)))
	cx = 0
	cy = Fn64572(m, ru, 64, cx, cx)
	a = m.M
	if cy == cx {
		goto dh
	}
	*I(p.Add(a, base.MemoryEA32(m, u(cy), 4, 8))) = 49 - cw
	*I(p.Add(a, u(cy))) = cw + 518333
dh:
	rv = *I(p.Add(a, u(x)))
	cz = 0
	cA = Fn64572(m, rv, 256, cz, cz)
	a = m.M
	if cA == cz {
		goto di
	}
	*I(p.Add(a, base.MemoryEA32(m, u(cA), 4, 8))) = 23
	*I(p.Add(a, u(cA))) = 85486
di:
	rw = Fn9627(m, x, 13577, 0)
	a = m.M
	rx = m.ExcPending
	if rx != 0 {
		goto dj
	}
	rP = Fn9629(m, x)
	a = m.M
	rQ = m.ExcPending
	if rQ != 0 {
		goto a
	}
	rR = i(*S(p.Add(a, v(u(c))+451)))
	if -1 < rR {
		goto dk
	}
	rS = *I(p.Add(a, v(u(c))+440))
	rT = *I(p.Add(a, v(u(c))+448))
	Fn9018(m, rS, rT&2147483647)
	a = m.M
dk:
	cB = *I(p.Add(a, k[22]))
	*I(p.Add(a, base.MemoryEA32(m, u(r), 0, 4))) = cB
	d9 = cB + -12
	rU = *I(p.Add(a, base.MemoryEA32(m, u(d9), 0, 4)))
	ea = *I(p.Add(a, base.MemoryEA32(m, 12, 9687504, 9687508)))
	*I(p.Add(a, base.MemoryEA32(m, u(r+rU), 0, 4))) = ea
	*I(p.Add(a, base.MemoryEA32(m, u(r), 4, 8))) = 9686584
	rV = i(*S(p.Add(a, base.MemoryEA32(m, u(r), 47, 48))))
	if -1 < rV {
		goto dl
	}
	rW = *I(p.Add(a, v(u(r))+36))
	rX = *I(p.Add(a, v(u(r))+44))
	Fn9018(m, rW, rX&2147483647)
	a = m.M
dl:
	*I(p.Add(a, v(u(r))+4)) = 9686480
	rY = Fn8423(m, r+8)
	a = m.M
	rZ = m.ExcPending
	if rZ != 0 {
		goto a
	}
	r0 = Fn8075(m, r+56)
	a = m.M
	r1 = m.ExcPending
	if r1 != 0 {
		goto a
	}
	r2 = i(*S(p.Add(a, v(u(c))+603)))
	if -1 < r2 {
		goto dm
	}
	r3 = *I(p.Add(a, v(u(c))+592))
	r4 = *I(p.Add(a, v(u(c))+600))
	Fn9018(m, r3, r4&2147483647)
	a = m.M
dm:
	*I(p.Add(a, base.MemoryEA32(m, u(q), 0, 4))) = cB
	r5 = *I(p.Add(a, u(d9)))
	*I(p.Add(a, base.MemoryEA32(m, u(q+r5), 0, 4))) = ea
	*I(p.Add(a, base.MemoryEA32(m, u(q), 4, 8))) = 9686584
	r6 = i(*S(p.Add(a, base.MemoryEA32(m, u(q), 47, 48))))
	if -1 < r6 {
		goto dn
	}
	r7 = *I(p.Add(a, v(u(q))+36))
	r8 = *I(p.Add(a, v(u(q))+44))
	Fn9018(m, r7, r8&2147483647)
	a = m.M
dn:
	*I(p.Add(a, v(u(q))+4)) = 9686480
	r9 = Fn8423(m, q+8)
	a = m.M
	sa = m.ExcPending
	if sa != 0 {
		goto a
	}
	sb = Fn8075(m, q+56)
	a = m.M
	sc = m.ExcPending
	if sc != 0 {
		goto a
	}
	eb = 0
	goto aJ
do:
	ga = Fn53157(m, c+640)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	goto k
h:
	f7 = i(m.ExcTag)
	si = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	f8 = Fn53157(m, c+640)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	{
		m.ExcTag = u(f7)
		m.ExcVals[0] = v(si)
		m.ExcPending = 1
	}
	goto a
aI:
	f5 = Fn54497(m, -2, 0)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto h
	}
	goto do
aG:
	fE = *I(p.Add(a, base.MemoryEA32(m, 0, 18405920, 18405924)))
	y = Fn53429(m, fE, -2, 1)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto dp
	}
	if y == 0 {
		goto dq
	}
	fG = *I(p.Add(a, base.MemoryEA32(m, u(y), 76, 80)))
	cW = *I(p.Add(a, base.MemoryEA32(m, u(fG), 4, 8)))
	cX = i(*S(p.Add(a, base.MemoryEA32(m, u(s), 0, 1))))
	b0 = cX & 255
	if b0 != 0 {
		goto dr
	}
	z = cW
c:
	if z == 0 {
		goto ai
	}
	fO = *I(p.Add(a, k[30]))
	fP = *I(p.Add(a, base.MemoryEA32(m, u(y), 112, 116)))
	if (fO^fP)&-8193 != 0 {
		goto ai
	}
	fQ = *I(p.Add(a, v(u(y))+88))
	if fQ != 0 {
		goto aj
	}
	fR = *I(p.Add(a, v(u(y))+20))
	fS = Fn53406(m, fR)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	fU = *I(p.Add(a, v(u(y))+88))
	if fS == fU {
		goto aj
	}
	Fn58989(m, 363129, 339549, 2084)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	goto a
ak:
	*I(p.Add(a, base.MemoryEA32(m, u(c), 120, 124))) = 9359917
	*I(p.Add(a, v(u(c))+116)) = 0
	*I(p.Add(a, v(u(c))+112)) = s
	Fn52178(m, 1016, 0, c+112)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	goto g
ai:
	Fn53430(m, y)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	goto ak
aj:
	Fn53430(m, y)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	goto k
dq:
	dk = 1
	dl = 0
	fW = *I(p.Add(a, k[29]))
	fX = Fn53472(m, dk, 4, -2, dl, fW, s, dk, dl)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	if fX != 10 {
		goto ak
	}
	fZ = Fn53406(m, -2)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	if fZ != -1 {
		goto k
	}
	Fn58989(m, 983234, 518332, 5756)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dp:
	goto a
dr:
	W = 0
	o = Fn9469(m, cW, cX)
	a = m.M
	if o == W {
		X = W
		goto f
	}
	b1 = i(*B(p.Add(a, base.MemoryEA32(m, u(s), 1, 2))))
	if b1 != 0 {
		goto ds
	}
	z = o
	goto c
f:
	z = X
	goto c
ds:
	b2 = i(*B(p.Add(a, base.MemoryEA32(m, u(o), 1, 2))))
	if b2 == 0 {
		X = W
		goto f
	}
	cY = i(*B(p.Add(a, base.MemoryEA32(m, u(s), 2, 3))))
	if cY != 0 {
		goto dt
	}
	fH = i(*B(p.Add(a, u(o))))
	cZ = 8
	c0 = fH<<(uint(cZ)%32) | b2
	c1 = b0<<(uint(cZ)%32) | b1
	if c0 != c1 {
		goto du
	}
	z = o
	goto c
dt:
	c8 = i(*B(p.Add(a, base.MemoryEA32(m, u(o), 2, 3))))
	if c8 == 0 {
		X = W
		goto f
	}
	fI = i(*B(p.Add(a, base.MemoryEA32(m, u(s), 3, 4))))
	if fI != 0 {
		goto dv
	}
	c9 = 8
	da = 16
	fJ = i(*B(p.Add(a, u(o))))
	db = 24
	dc = c8<<(uint(c9)%32) | b2<<(uint(da)%32) | fJ<<(uint(db)%32)
	dd = b1<<(uint(da)%32) | b0<<(uint(db)%32) | cY<<(uint(c9)%32)
	if dc != dd {
		goto dw
	}
	z = o
	goto c
du:
	b3 = o
	c2 = c0
dx:
	c3 = b3 + 1
	c4 = i(*B(p.Add(a, base.MemoryEA32(m, u(b3+2), 0, 1))))
	c5 = c4 & 255
	if c5 == 0 {
		goto dy
	}
	c6 = c2<<8&65280 | c5
	if c6 != c1 {
		b3 = c3
		c2 = c6
		goto dx
	}
dy:
	if c4&255 != 0 {
		goto dz
	}
	c7 = 0
dA:
	z = c7
	goto c
dz:
	c7 = c3
	goto dA
dv:
	fK = i(*B(p.Add(a, base.MemoryEA32(m, u(o), 3, 4))))
	if fK == 0 {
		X = W
		goto f
	}
	fL = i(*B(p.Add(a, base.MemoryEA32(m, u(s), 4, 5))))
	if fL != 0 {
		goto dB
	}
	fM = Fn9490(m, o, s)
	a = m.M
	z = fM
	goto c
dw:
	b4 = o
	de = dc
dC:
	df = b4 + 1
	dg = i(*B(p.Add(a, base.MemoryEA32(m, u(b4+3), 0, 1))))
	dh = dg & 255
	if dh == 0 {
		goto dD
	}
	di = (de | dh) << 8
	if di != dd {
		b4 = df
		de = di
		goto dC
	}
dD:
	if dg&255 != 0 {
		goto dE
	}
	dj = 0
dF:
	z = dj
	goto c
dE:
	dj = df
	goto dF
dB:
	fN = Fn9491(m, o, s)
	a = m.M
	X = fN
	goto f
aQ:
	gA = Fn52150(m, bv, 8)
	a = m.M
	gB = m.ExcPending
	if gB == 0 {
		F = gA
		goto aR
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	*I(p.Add(a, base.MemoryEA32(m, u(F), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA32(m, u(F), 4, 8))) = 18405176
	gE = *I(p.Add(a, base.MemoryEA32(m, u(l3), 4, 8)))
	*I(p.Add(a, v(u(l3))+4)) = F
	*I(p.Add(a, base.MemoryEA32(m, u(gE), 0, 4))) = F
	gF = *I(p.Add(a, base.MemoryEA32(m, u(l3), 8, 12)))
	*I(p.Add(a, v(u(l3))+8)) = gF + 1
	goto aT
dG:
	Fn53160(m)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	dz = Fn9036(m, 4)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA32(m, u(dz), 0, 4))) = 9706628
	Fn9040(m, dz, 9706744, 3542)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	dr = *I(p.Add(a, k[63]))
	ds = bw - dr
	b7 = ds>>2 + 1
	if 1073741824 <= u(b7) {
		goto dG
	}
	dt = dq - dr
	du = dt >> 1
	if u(b7) < u(du) {
		goto dH
	}
	dv = b7
dI:
	if u(dt) < 2147483644 {
		goto dJ
	}
	b8 = 1073741823
dK:
	dw = Fn53159(m, b8)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	b9 = dw + ds
	*I(p.Add(a, base.MemoryEA32(m, u(b9), 0, 4))) = Y
	gR = 0
	gS = *I(p.Add(a, k[50]))
	bx = *I(p.Add(a, k[63]))
	ca = gS - bx
	dx = b9 - ca
	if ca == gR {
		goto dL
	}
	base.MemoryCopy(m, dx, bx, ca)
dL:
	gT = 0
	cb = b9 + 4
	*I(p.Add(a, k[50])) = cb
	*I(p.Add(a, k[63])) = dx
	*I(p.Add(a, k[51])) = dw + b8<<2
	if bx == gT {
		by = cb
		goto x
	}
	Fn9058(m, bx)
	a = m.M
	by = cb
	goto x
dH:
	dv = du
	goto dI
dJ:
	b8 = dv
	goto dK
aY:
	g1 = Fn52150(m, bz, 8)
	a = m.M
	g2 = m.ExcPending
	if g2 == 0 {
		G = g1
		goto aZ
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	*I(p.Add(a, base.MemoryEA32(m, u(G), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA32(m, u(G), 4, 8))) = 18405224
	g5 = *I(p.Add(a, v(u(l3))+4))
	*I(p.Add(a, v(u(l3))+4)) = G
	*I(p.Add(a, base.MemoryEA32(m, u(g5), 0, 4))) = G
	g6 = *I(p.Add(a, base.MemoryEA32(m, u(l3), 8, 12)))
	*I(p.Add(a, v(u(l3))+8)) = g6 + 1
	goto a1
a2:
	dA = Fn9036(m, 4)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA32(m, u(dA), 0, 4))) = 9706628
	Fn9040(m, dA, 9706744, 3542)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	hg = i(m.ExcTag)
	sj = j(m.ExcVals[0])
	m.ExcPending = 0
	if hg != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = c
	hh = Fn9042(m, i(sj))
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	Fn9058(m, cd)
	a = m.M
	Fn9045(m)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto dM
	}
	base.Wasm_trap_unreachable()
	for {
	}
dM:
	hk = i(m.ExcTag)
	sk = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	hl = m.ExcPending
	if hl == 0 {
		{
			m.ExcTag = u(hk)
			m.ExcVals[0] = v(sk)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	hD = Fn9488(m, cf, dR)
	a = m.M
	Z = cf + hD
	hE = i(*B(p.Add(a, base.MemoryEA32(m, u(Z), 0, 1))))
	if hE == 0 {
		dT = 0
		*I(p.Add(a, base.MemoryEA32(m, u(bD), 0, 4))) = dT
		K = dT
		goto l
	}
	hF = Fn9473(m, Z, dR)
	a = m.M
	cg = Z + hF
	hG = i(*B(p.Add(a, base.MemoryEA32(m, u(cg), 0, 1))))
	if hG != 0 {
		hH = 0
		*B(p.Add(a, u(cg))) = b(hH)
		*I(p.Add(a, base.MemoryEA32(m, u(bD), 0, 4))) = cg + 1
		K = Z
		goto l
	}
	*I(p.Add(a, base.MemoryEA32(m, u(bD), 0, 4))) = 0
	K = Z
	goto l
a5:
	cj = 0
	Fn53163(m, cj, cj, c+452, 1, cj)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	goto a8
A:
	dW = bE
	goto a7
a9:
	hN = Fn9488(m, ck, dY)
	a = m.M
	aa = ck + hN
	hO = i(*B(p.Add(a, base.MemoryEA32(m, u(aa), 0, 1))))
	if hO == 0 {
		dZ = 0
		*I(p.Add(a, u(bF))) = dZ
		L = dZ
		goto m
	}
	hP = Fn9473(m, aa, dY)
	a = m.M
	cl = aa + hP
	hQ = i(*B(p.Add(a, base.MemoryEA32(m, u(cl), 0, 1))))
	if hQ != 0 {
		hR = 0
		*B(p.Add(a, u(cl))) = b(hR)
		*I(p.Add(a, u(bF))) = cl + 1
		L = aa
		goto m
	}
	*I(p.Add(a, u(bF))) = 0
	L = aa
	goto m
ba:
	h4 = i(m.ExcTag)
	sG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	h5 = i(*S(p.Add(a, base.MemoryEA32(m, u(ac), 11, 12))))
	if -1 < h5 {
		goto dN
	}
	h6 = *I(p.Add(a, u(ac)))
	Fn9058(m, h6)
	a = m.M
dN:
	{
		m.ExcTag = u(h4)
		m.ExcVals[0] = v(sG)
		m.ExcPending = 1
	}
	goto a
B:
	goto a
C:
	ii = i(m.ExcTag)
	sI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ij = i(*S(p.Add(a, base.MemoryEA32(m, u(ad), 11, 12))))
	if -1 < ij {
		goto dO
	}
	ik = *I(p.Add(a, u(ad)))
	Fn9058(m, ik)
	a = m.M
dO:
	{
		m.ExcTag = u(ii)
		m.ExcVals[0] = v(sI)
		m.ExcPending = 1
	}
	goto a
bc:
	ie = i(m.ExcTag)
	sH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ig = i(*S(p.Add(a, base.MemoryEA32(m, u(ae), 11, 12))))
	if -1 < ig {
		goto dP
	}
	ih = *I(p.Add(a, u(ae)))
	Fn9058(m, ih)
	a = m.M
dP:
	{
		m.ExcTag = u(ie)
		m.ExcVals[0] = v(sH)
		m.ExcPending = 1
	}
	goto C
D:
	ix = i(m.ExcTag)
	sK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	iy = i(*S(p.Add(a, base.MemoryEA32(m, u(af), 11, 12))))
	if -1 < iy {
		goto dQ
	}
	iz = *I(p.Add(a, u(af)))
	Fn9058(m, iz)
	a = m.M
dQ:
	{
		m.ExcTag = u(ix)
		m.ExcVals[0] = v(sK)
		m.ExcPending = 1
	}
	goto a
bf:
	iu = i(m.ExcTag)
	sJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	iv = i(*S(p.Add(a, base.MemoryEA32(m, u(ag), 11, 12))))
	if -1 < iv {
		goto dR
	}
	iw = *I(p.Add(a, u(ag)))
	Fn9058(m, iw)
	a = m.M
dR:
	{
		m.ExcTag = u(iu)
		m.ExcVals[0] = v(sJ)
		m.ExcPending = 1
	}
	goto D
E:
	iM = i(m.ExcTag)
	sM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	iN = i(*S(p.Add(a, base.MemoryEA32(m, u(ah), 11, 12))))
	if -1 < iN {
		goto dS
	}
	iO = *I(p.Add(a, u(ah)))
	Fn9058(m, iO)
	a = m.M
dS:
	{
		m.ExcTag = u(iM)
		m.ExcVals[0] = v(sM)
		m.ExcPending = 1
	}
	goto a
bi:
	iJ = i(m.ExcTag)
	sL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	iK = i(*S(p.Add(a, base.MemoryEA32(m, u(ai), 11, 12))))
	if -1 < iK {
		goto dT
	}
	iL = *I(p.Add(a, u(ai)))
	Fn9058(m, iL)
	a = m.M
dT:
	{
		m.ExcTag = u(iJ)
		m.ExcVals[0] = v(sL)
		m.ExcPending = 1
	}
	goto E
F:
	i1 = i(m.ExcTag)
	sO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	i2 = i(*S(p.Add(a, base.MemoryEA32(m, u(aj), 11, 12))))
	if -1 < i2 {
		goto dU
	}
	i3 = *I(p.Add(a, u(aj)))
	Fn9058(m, i3)
	a = m.M
dU:
	{
		m.ExcTag = u(i1)
		m.ExcVals[0] = v(sO)
		m.ExcPending = 1
	}
	goto a
bl:
	iY = i(m.ExcTag)
	sN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	iZ = i(*S(p.Add(a, base.MemoryEA32(m, u(ak), 11, 12))))
	if -1 < iZ {
		goto dV
	}
	i0 = *I(p.Add(a, u(ak)))
	Fn9058(m, i0)
	a = m.M
dV:
	{
		m.ExcTag = u(iY)
		m.ExcVals[0] = v(sN)
		m.ExcPending = 1
	}
	goto F
d:
	rM = i(m.ExcTag)
	tO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	rN = Fn15421(m, q)
	a = m.M
	rO = m.ExcPending
	if rO != 0 {
		goto a
	}
	{
		m.ExcTag = u(rM)
		m.ExcVals[0] = v(tO)
		m.ExcPending = 1
	}
	goto a
n:
	rI = i(m.ExcTag)
	tN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	rJ = i(*S(p.Add(a, base.MemoryEA32(m, u(c), 603, 604))))
	if -1 < rJ {
		goto dW
	}
	rK = *I(p.Add(a, v(u(c))+592))
	rL = *I(p.Add(a, v(u(c))+600))
	Fn9018(m, rK, rL&2147483647)
	a = m.M
dW:
	{
		m.ExcTag = u(rI)
		m.ExcVals[0] = v(tN)
		m.ExcPending = 1
	}
	goto d
e:
	rF = i(m.ExcTag)
	tM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	rG = Fn15421(m, r)
	a = m.M
	rH = m.ExcPending
	if rH != 0 {
		goto n
	}
	{
		m.ExcTag = u(rF)
		m.ExcVals[0] = v(tM)
		m.ExcPending = 1
	}
	goto n
b:
	rB = i(m.ExcTag)
	tL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	rC = i(*S(p.Add(a, base.MemoryEA32(m, u(c), 451, 452))))
	if -1 < rC {
		goto dX
	}
	rD = *I(p.Add(a, v(u(c))+440))
	rE = *I(p.Add(a, v(u(c))+448))
	Fn9018(m, rD, rE&2147483647)
	a = m.M
dX:
	{
		m.ExcTag = u(rB)
		m.ExcVals[0] = v(tL)
		m.ExcPending = 1
	}
	goto e
bo:
	jz = i(m.ExcTag)
	sP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	jA = i(*S(p.Add(a, base.MemoryEA32(m, u(am), 11, 12))))
	if -1 < jA {
		goto dY
	}
	jB = *I(p.Add(a, u(am)))
	Fn9058(m, jB)
	a = m.M
dY:
	{
		m.ExcTag = u(jz)
		m.ExcVals[0] = v(sP)
		m.ExcPending = 1
	}
	goto b
G:
	jO = i(m.ExcTag)
	sR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	jP = i(*S(p.Add(a, base.MemoryEA32(m, u(an), 11, 12))))
	if -1 < jP {
		goto dZ
	}
	jQ = *I(p.Add(a, u(an)))
	Fn9058(m, jQ)
	a = m.M
dZ:
	{
		m.ExcTag = u(jO)
		m.ExcVals[0] = v(sR)
		m.ExcPending = 1
	}
	goto b
bq:
	d0 = jF
	goto br
bs:
	jL = i(m.ExcTag)
	sQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	jM = i(*S(p.Add(a, base.MemoryEA32(m, u(ao), 11, 12))))
	if -1 < jM {
		goto d0
	}
	jN = *I(p.Add(a, u(ao)))
	Fn9058(m, jN)
	a = m.M
d0:
	{
		m.ExcTag = u(jL)
		m.ExcVals[0] = v(sQ)
		m.ExcPending = 1
	}
	goto G
H:
	j5 = i(m.ExcTag)
	sT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	j6 = i(*S(p.Add(a, base.MemoryEA32(m, u(ap), 11, 12))))
	if -1 < j6 {
		goto d1
	}
	j7 = *I(p.Add(a, u(ap)))
	Fn9058(m, j7)
	a = m.M
d1:
	{
		m.ExcTag = u(j5)
		m.ExcVals[0] = v(sT)
		m.ExcPending = 1
	}
	goto b
bv:
	d1 = jW
	goto bw
bx:
	j2 = i(m.ExcTag)
	sS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	j3 = i(*S(p.Add(a, base.MemoryEA32(m, u(aq), 11, 12))))
	if -1 < j3 {
		goto d2
	}
	j4 = *I(p.Add(a, u(aq)))
	Fn9058(m, j4)
	a = m.M
d2:
	{
		m.ExcTag = u(j2)
		m.ExcVals[0] = v(sS)
		m.ExcPending = 1
	}
	goto H
I:
	kk = i(m.ExcTag)
	sV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	kl = i(*S(p.Add(a, base.MemoryEA32(m, u(ar), 11, 12))))
	if -1 < kl {
		goto d3
	}
	km = *I(p.Add(a, u(ar)))
	Fn9058(m, km)
	a = m.M
d3:
	{
		m.ExcTag = u(kk)
		m.ExcVals[0] = v(sV)
		m.ExcPending = 1
	}
	goto b
bA:
	kh = i(m.ExcTag)
	sU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ki = i(*S(p.Add(a, base.MemoryEA32(m, u(as), 11, 12))))
	if -1 < ki {
		goto d4
	}
	kj = *I(p.Add(a, u(as)))
	Fn9058(m, kj)
	a = m.M
d4:
	{
		m.ExcTag = u(kh)
		m.ExcVals[0] = v(sU)
		m.ExcPending = 1
	}
	goto I
J:
	kz = i(m.ExcTag)
	sX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	kA = i(*S(p.Add(a, base.MemoryEA32(m, u(at), 11, 12))))
	if -1 < kA {
		goto d5
	}
	kB = *I(p.Add(a, u(at)))
	Fn9058(m, kB)
	a = m.M
d5:
	{
		m.ExcTag = u(kz)
		m.ExcVals[0] = v(sX)
		m.ExcPending = 1
	}
	goto b
bD:
	kw = i(m.ExcTag)
	sW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	kx = i(*S(p.Add(a, base.MemoryEA32(m, u(au), 11, 12))))
	if -1 < kx {
		goto d6
	}
	ky = *I(p.Add(a, u(au)))
	Fn9058(m, ky)
	a = m.M
d6:
	{
		m.ExcTag = u(kw)
		m.ExcVals[0] = v(sW)
		m.ExcPending = 1
	}
	goto J
K:
	kO = i(m.ExcTag)
	sZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	kP = i(*S(p.Add(a, base.MemoryEA32(m, u(av), 11, 12))))
	if -1 < kP {
		goto d7
	}
	kQ = *I(p.Add(a, u(av)))
	Fn9058(m, kQ)
	a = m.M
d7:
	{
		m.ExcTag = u(kO)
		m.ExcVals[0] = v(sZ)
		m.ExcPending = 1
	}
	goto b
bG:
	kL = i(m.ExcTag)
	sY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	kM = i(*S(p.Add(a, base.MemoryEA32(m, u(aw), 11, 12))))
	if -1 < kM {
		goto d8
	}
	kN = *I(p.Add(a, u(aw)))
	Fn9058(m, kN)
	a = m.M
d8:
	{
		m.ExcTag = u(kL)
		m.ExcVals[0] = v(sY)
		m.ExcPending = 1
	}
	goto K
L:
	k3 = i(m.ExcTag)
	s1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	k4 = i(*S(p.Add(a, base.MemoryEA32(m, u(ax), 11, 12))))
	if -1 < k4 {
		goto d9
	}
	k5 = *I(p.Add(a, u(ax)))
	Fn9058(m, k5)
	a = m.M
d9:
	{
		m.ExcTag = u(k3)
		m.ExcVals[0] = v(s1)
		m.ExcPending = 1
	}
	goto b
bJ:
	k0 = i(m.ExcTag)
	s0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	k1 = i(*S(p.Add(a, base.MemoryEA32(m, u(ay), 11, 12))))
	if -1 < k1 {
		goto ea
	}
	k2 = *I(p.Add(a, u(ay)))
	Fn9058(m, k2)
	a = m.M
ea:
	{
		m.ExcTag = u(k0)
		m.ExcVals[0] = v(s0)
		m.ExcPending = 1
	}
	goto L
M:
	li = i(m.ExcTag)
	s3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	lj = i(*S(p.Add(a, base.MemoryEA32(m, u(az), 11, 12))))
	if -1 < lj {
		goto eb
	}
	lk = *I(p.Add(a, u(az)))
	Fn9058(m, lk)
	a = m.M
eb:
	{
		m.ExcTag = u(li)
		m.ExcVals[0] = v(s3)
		m.ExcPending = 1
	}
	goto b
bM:
	lf = i(m.ExcTag)
	s2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	lg = i(*S(p.Add(a, base.MemoryEA32(m, u(aA), 11, 12))))
	if -1 < lg {
		goto ec
	}
	lh = *I(p.Add(a, u(aA)))
	Fn9058(m, lh)
	a = m.M
ec:
	{
		m.ExcTag = u(lf)
		m.ExcVals[0] = v(s2)
		m.ExcPending = 1
	}
	goto M
bP:
	lA = i(m.ExcTag)
	s4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	lB = i(*S(p.Add(a, base.MemoryEA32(m, u(aC), 11, 12))))
	if -1 < lB {
		goto ed
	}
	lC = *I(p.Add(a, u(aC)))
	Fn9058(m, lC)
	a = m.M
ed:
	{
		m.ExcTag = u(lA)
		m.ExcVals[0] = v(s4)
		m.ExcPending = 1
	}
	goto b
N:
	lP = i(m.ExcTag)
	s6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	lQ = i(*S(p.Add(a, base.MemoryEA32(m, u(aD), 11, 12))))
	if -1 < lQ {
		goto ee
	}
	lR = *I(p.Add(a, u(aD)))
	Fn9058(m, lR)
	a = m.M
ee:
	{
		m.ExcTag = u(lP)
		m.ExcVals[0] = v(s6)
		m.ExcPending = 1
	}
	goto b
bR:
	d2 = lG
	goto bS
bT:
	lM = i(m.ExcTag)
	s5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	lN = i(*S(p.Add(a, base.MemoryEA32(m, u(aE), 11, 12))))
	if -1 < lN {
		goto ef
	}
	lO = *I(p.Add(a, u(aE)))
	Fn9058(m, lO)
	a = m.M
ef:
	{
		m.ExcTag = u(lM)
		m.ExcVals[0] = v(s5)
		m.ExcPending = 1
	}
	goto N
O:
	ma = i(m.ExcTag)
	s8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	mb = i(*S(p.Add(a, base.MemoryEA32(m, u(aF), 11, 12))))
	if -1 < mb {
		goto eg
	}
	mc = *I(p.Add(a, u(aF)))
	Fn9058(m, mc)
	a = m.M
eg:
	{
		m.ExcTag = u(ma)
		m.ExcVals[0] = v(s8)
		m.ExcPending = 1
	}
	goto b
bW:
	d3 = lX
	goto bX
bY:
	l7 = i(m.ExcTag)
	s7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	l8 = i(*S(p.Add(a, base.MemoryEA32(m, u(aG), 11, 12))))
	if -1 < l8 {
		goto eh
	}
	l9 = *I(p.Add(a, u(aG)))
	Fn9058(m, l9)
	a = m.M
eh:
	{
		m.ExcTag = u(l7)
		m.ExcVals[0] = v(s7)
		m.ExcPending = 1
	}
	goto O
P:
	mp = i(m.ExcTag)
	ta = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	mq = i(*S(p.Add(a, base.MemoryEA32(m, u(aH), 11, 12))))
	if -1 < mq {
		goto ei
	}
	mr = *I(p.Add(a, u(aH)))
	Fn9058(m, mr)
	a = m.M
ei:
	{
		m.ExcTag = u(mp)
		m.ExcVals[0] = v(ta)
		m.ExcPending = 1
	}
	goto b
b1:
	mm = i(m.ExcTag)
	s9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	mn = i(*S(p.Add(a, base.MemoryEA32(m, u(aI), 11, 12))))
	if -1 < mn {
		goto ej
	}
	mo = *I(p.Add(a, u(aI)))
	Fn9058(m, mo)
	a = m.M
ej:
	{
		m.ExcTag = u(mm)
		m.ExcVals[0] = v(s9)
		m.ExcPending = 1
	}
	goto P
Q:
	mE = i(m.ExcTag)
	tc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	mF = i(*S(p.Add(a, base.MemoryEA32(m, u(aJ), 11, 12))))
	if -1 < mF {
		goto ek
	}
	mG = *I(p.Add(a, u(aJ)))
	Fn9058(m, mG)
	a = m.M
ek:
	{
		m.ExcTag = u(mE)
		m.ExcVals[0] = v(tc)
		m.ExcPending = 1
	}
	goto b
b4:
	mB = i(m.ExcTag)
	tb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	mC = i(*S(p.Add(a, base.MemoryEA32(m, u(aK), 11, 12))))
	if -1 < mC {
		goto el
	}
	mD = *I(p.Add(a, u(aK)))
	Fn9058(m, mD)
	a = m.M
el:
	{
		m.ExcTag = u(mB)
		m.ExcVals[0] = v(tb)
		m.ExcPending = 1
	}
	goto Q
R:
	mT = i(m.ExcTag)
	te = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	mU = i(*S(p.Add(a, base.MemoryEA32(m, u(aL), 11, 12))))
	if -1 < mU {
		goto em
	}
	mV = *I(p.Add(a, u(aL)))
	Fn9058(m, mV)
	a = m.M
em:
	{
		m.ExcTag = u(mT)
		m.ExcVals[0] = v(te)
		m.ExcPending = 1
	}
	goto b
b7:
	mQ = i(m.ExcTag)
	td = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	mR = i(*S(p.Add(a, base.MemoryEA32(m, u(aM), 11, 12))))
	if -1 < mR {
		goto en
	}
	mS = *I(p.Add(a, u(aM)))
	Fn9058(m, mS)
	a = m.M
en:
	{
		m.ExcTag = u(mQ)
		m.ExcVals[0] = v(td)
		m.ExcPending = 1
	}
	goto R
S:
	m8 = i(m.ExcTag)
	tg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	m9 = i(*S(p.Add(a, base.MemoryEA32(m, u(aN), 11, 12))))
	if -1 < m9 {
		goto eo
	}
	na = *I(p.Add(a, u(aN)))
	Fn9058(m, na)
	a = m.M
eo:
	{
		m.ExcTag = u(m8)
		m.ExcVals[0] = v(tg)
		m.ExcPending = 1
	}
	goto b
ca:
	m5 = i(m.ExcTag)
	tf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	m6 = i(*S(p.Add(a, base.MemoryEA32(m, u(aO), 11, 12))))
	if -1 < m6 {
		goto ep
	}
	m7 = *I(p.Add(a, u(aO)))
	Fn9058(m, m7)
	a = m.M
ep:
	{
		m.ExcTag = u(m5)
		m.ExcVals[0] = v(tf)
		m.ExcPending = 1
	}
	goto S
T:
	nn = i(m.ExcTag)
	ti = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	no = i(*S(p.Add(a, base.MemoryEA32(m, u(aP), 11, 12))))
	if -1 < no {
		goto eq
	}
	np = *I(p.Add(a, u(aP)))
	Fn9058(m, np)
	a = m.M
eq:
	{
		m.ExcTag = u(nn)
		m.ExcVals[0] = v(ti)
		m.ExcPending = 1
	}
	goto b
cd:
	nk = i(m.ExcTag)
	th = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	nl = i(*S(p.Add(a, base.MemoryEA32(m, u(aQ), 11, 12))))
	if -1 < nl {
		goto er
	}
	nm = *I(p.Add(a, u(aQ)))
	Fn9058(m, nm)
	a = m.M
er:
	{
		m.ExcTag = u(nk)
		m.ExcVals[0] = v(th)
		m.ExcPending = 1
	}
	goto T
U:
	nC = i(m.ExcTag)
	tk = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	nD = i(*S(p.Add(a, base.MemoryEA32(m, u(aR), 11, 12))))
	if -1 < nD {
		goto es
	}
	nE = *I(p.Add(a, u(aR)))
	Fn9058(m, nE)
	a = m.M
es:
	{
		m.ExcTag = u(nC)
		m.ExcVals[0] = v(tk)
		m.ExcPending = 1
	}
	goto b
cg:
	nz = i(m.ExcTag)
	tj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	nA = i(*S(p.Add(a, base.MemoryEA32(m, u(aS), 11, 12))))
	if -1 < nA {
		goto et
	}
	nB = *I(p.Add(a, u(aS)))
	Fn9058(m, nB)
	a = m.M
et:
	{
		m.ExcTag = u(nz)
		m.ExcVals[0] = v(tj)
		m.ExcPending = 1
	}
	goto U
V:
	nR = i(m.ExcTag)
	tm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	nS = i(*S(p.Add(a, base.MemoryEA32(m, u(aT), 11, 12))))
	if -1 < nS {
		goto eu
	}
	nT = *I(p.Add(a, u(aT)))
	Fn9058(m, nT)
	a = m.M
eu:
	{
		m.ExcTag = u(nR)
		m.ExcVals[0] = v(tm)
		m.ExcPending = 1
	}
	goto b
cj:
	nO = i(m.ExcTag)
	tl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	nP = i(*S(p.Add(a, base.MemoryEA32(m, u(aU), 11, 12))))
	if -1 < nP {
		goto ev
	}
	nQ = *I(p.Add(a, u(aU)))
	Fn9058(m, nQ)
	a = m.M
ev:
	{
		m.ExcTag = u(nO)
		m.ExcVals[0] = v(tl)
		m.ExcPending = 1
	}
	goto V
cm:
	n9 = i(m.ExcTag)
	tn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	oa = i(*S(p.Add(a, base.MemoryEA32(m, u(aW), 11, 12))))
	if -1 < oa {
		goto ew
	}
	ob = *I(p.Add(a, u(aW)))
	Fn9058(m, ob)
	a = m.M
ew:
	{
		m.ExcTag = u(n9)
		m.ExcVals[0] = v(tn)
		m.ExcPending = 1
	}
	goto b
W:
	om = i(m.ExcTag)
	tp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	on = i(*S(p.Add(a, base.MemoryEA32(m, u(aX), 11, 12))))
	if -1 < on {
		goto ex
	}
	oo = *I(p.Add(a, u(aX)))
	Fn9058(m, oo)
	a = m.M
ex:
	{
		m.ExcTag = u(om)
		m.ExcVals[0] = v(tp)
		m.ExcPending = 1
	}
	goto b
co:
	oj = i(m.ExcTag)
	to = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ok = i(*S(p.Add(a, base.MemoryEA32(m, u(aY), 11, 12))))
	if -1 < ok {
		goto ey
	}
	ol = *I(p.Add(a, u(aY)))
	Fn9058(m, ol)
	a = m.M
ey:
	{
		m.ExcTag = u(oj)
		m.ExcVals[0] = v(to)
		m.ExcPending = 1
	}
	goto W
X:
	oB = i(m.ExcTag)
	tr = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	oC = i(*S(p.Add(a, base.MemoryEA32(m, u(aZ), 11, 12))))
	if -1 < oC {
		goto ez
	}
	oD = *I(p.Add(a, u(aZ)))
	Fn9058(m, oD)
	a = m.M
ez:
	{
		m.ExcTag = u(oB)
		m.ExcVals[0] = v(tr)
		m.ExcPending = 1
	}
	goto b
cr:
	oy = i(m.ExcTag)
	tq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	oz = i(*S(p.Add(a, base.MemoryEA32(m, u(a0), 11, 12))))
	if -1 < oz {
		goto eA
	}
	oA = *I(p.Add(a, u(a0)))
	Fn9058(m, oA)
	a = m.M
eA:
	{
		m.ExcTag = u(oy)
		m.ExcVals[0] = v(tq)
		m.ExcPending = 1
	}
	goto X
Y:
	oQ = i(m.ExcTag)
	tt = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	oR = i(*S(p.Add(a, base.MemoryEA32(m, u(a1), 11, 12))))
	if -1 < oR {
		goto eB
	}
	oS = *I(p.Add(a, u(a1)))
	Fn9058(m, oS)
	a = m.M
eB:
	{
		m.ExcTag = u(oQ)
		m.ExcVals[0] = v(tt)
		m.ExcPending = 1
	}
	goto b
cu:
	oN = i(m.ExcTag)
	ts = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	oO = i(*S(p.Add(a, base.MemoryEA32(m, u(a2), 11, 12))))
	if -1 < oO {
		goto eC
	}
	oP = *I(p.Add(a, u(a2)))
	Fn9058(m, oP)
	a = m.M
eC:
	{
		m.ExcTag = u(oN)
		m.ExcVals[0] = v(ts)
		m.ExcPending = 1
	}
	goto Y
Z:
	o5 = i(m.ExcTag)
	tv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	o6 = i(*S(p.Add(a, base.MemoryEA32(m, u(a3), 11, 12))))
	if -1 < o6 {
		goto eD
	}
	o7 = *I(p.Add(a, u(a3)))
	Fn9058(m, o7)
	a = m.M
eD:
	{
		m.ExcTag = u(o5)
		m.ExcVals[0] = v(tv)
		m.ExcPending = 1
	}
	goto b
cx:
	o2 = i(m.ExcTag)
	tu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	o3 = i(*S(p.Add(a, base.MemoryEA32(m, u(a4), 11, 12))))
	if -1 < o3 {
		goto eE
	}
	o4 = *I(p.Add(a, u(a4)))
	Fn9058(m, o4)
	a = m.M
eE:
	{
		m.ExcTag = u(o2)
		m.ExcVals[0] = v(tu)
		m.ExcPending = 1
	}
	goto Z
aa:
	pk = i(m.ExcTag)
	tx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	pl = i(*S(p.Add(a, base.MemoryEA32(m, u(a5), 11, 12))))
	if -1 < pl {
		goto eF
	}
	pm = *I(p.Add(a, u(a5)))
	Fn9058(m, pm)
	a = m.M
eF:
	{
		m.ExcTag = u(pk)
		m.ExcVals[0] = v(tx)
		m.ExcPending = 1
	}
	goto b
cA:
	ph = i(m.ExcTag)
	tw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	pi = i(*S(p.Add(a, base.MemoryEA32(m, u(a6), 11, 12))))
	if -1 < pi {
		goto eG
	}
	pj = *I(p.Add(a, u(a6)))
	Fn9058(m, pj)
	a = m.M
eG:
	{
		m.ExcTag = u(ph)
		m.ExcVals[0] = v(tw)
		m.ExcPending = 1
	}
	goto aa
ab:
	pz = i(m.ExcTag)
	tz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	pA = i(*S(p.Add(a, base.MemoryEA32(m, u(a7), 11, 12))))
	if -1 < pA {
		goto eH
	}
	pB = *I(p.Add(a, u(a7)))
	Fn9058(m, pB)
	a = m.M
eH:
	{
		m.ExcTag = u(pz)
		m.ExcVals[0] = v(tz)
		m.ExcPending = 1
	}
	goto b
cD:
	pw = i(m.ExcTag)
	ty = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	px = i(*S(p.Add(a, base.MemoryEA32(m, u(a8), 11, 12))))
	if -1 < px {
		goto eI
	}
	py = *I(p.Add(a, u(a8)))
	Fn9058(m, py)
	a = m.M
eI:
	{
		m.ExcTag = u(pw)
		m.ExcVals[0] = v(ty)
		m.ExcPending = 1
	}
	goto ab
ac:
	pO = i(m.ExcTag)
	tB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	pP = i(*S(p.Add(a, base.MemoryEA32(m, u(a9), 11, 12))))
	if -1 < pP {
		goto eJ
	}
	pQ = *I(p.Add(a, u(a9)))
	Fn9058(m, pQ)
	a = m.M
eJ:
	{
		m.ExcTag = u(pO)
		m.ExcVals[0] = v(tB)
		m.ExcPending = 1
	}
	goto b
cG:
	pL = i(m.ExcTag)
	tA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	pM = i(*S(p.Add(a, base.MemoryEA32(m, u(ba), 11, 12))))
	if -1 < pM {
		goto eK
	}
	pN = *I(p.Add(a, u(ba)))
	Fn9058(m, pN)
	a = m.M
eK:
	{
		m.ExcTag = u(pL)
		m.ExcVals[0] = v(tA)
		m.ExcPending = 1
	}
	goto ac
ad:
	p3 = i(m.ExcTag)
	tD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	p4 = i(*S(p.Add(a, base.MemoryEA32(m, u(bb), 11, 12))))
	if -1 < p4 {
		goto eL
	}
	p5 = *I(p.Add(a, u(bb)))
	Fn9058(m, p5)
	a = m.M
eL:
	{
		m.ExcTag = u(p3)
		m.ExcVals[0] = v(tD)
		m.ExcPending = 1
	}
	goto b
cJ:
	p0 = i(m.ExcTag)
	tC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	p1 = i(*S(p.Add(a, base.MemoryEA32(m, u(bc), 11, 12))))
	if -1 < p1 {
		goto eM
	}
	p2 = *I(p.Add(a, u(bc)))
	Fn9058(m, p2)
	a = m.M
eM:
	{
		m.ExcTag = u(p0)
		m.ExcVals[0] = v(tC)
		m.ExcPending = 1
	}
	goto ad
ae:
	qi = i(m.ExcTag)
	tF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	qj = i(*S(p.Add(a, base.MemoryEA32(m, u(bd), 11, 12))))
	if -1 < qj {
		goto eN
	}
	qk = *I(p.Add(a, u(bd)))
	Fn9058(m, qk)
	a = m.M
eN:
	{
		m.ExcTag = u(qi)
		m.ExcVals[0] = v(tF)
		m.ExcPending = 1
	}
	goto b
cM:
	qf = i(m.ExcTag)
	tE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	qg = i(*S(p.Add(a, base.MemoryEA32(m, u(be), 11, 12))))
	if -1 < qg {
		goto eO
	}
	qh = *I(p.Add(a, u(be)))
	Fn9058(m, qh)
	a = m.M
eO:
	{
		m.ExcTag = u(qf)
		m.ExcVals[0] = v(tE)
		m.ExcPending = 1
	}
	goto ae
af:
	qx = i(m.ExcTag)
	tH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	qy = i(*S(p.Add(a, base.MemoryEA32(m, u(bf), 11, 12))))
	if -1 < qy {
		goto eP
	}
	qz = *I(p.Add(a, u(bf)))
	Fn9058(m, qz)
	a = m.M
eP:
	{
		m.ExcTag = u(qx)
		m.ExcVals[0] = v(tH)
		m.ExcPending = 1
	}
	goto b
cP:
	qu = i(m.ExcTag)
	tG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	qv = i(*S(p.Add(a, base.MemoryEA32(m, u(bg), 11, 12))))
	if -1 < qv {
		goto eQ
	}
	qw = *I(p.Add(a, u(bg)))
	Fn9058(m, qw)
	a = m.M
eQ:
	{
		m.ExcTag = u(qu)
		m.ExcVals[0] = v(tG)
		m.ExcPending = 1
	}
	goto af
ag:
	qM = i(m.ExcTag)
	tJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	qN = i(*S(p.Add(a, base.MemoryEA32(m, u(bh), 11, 12))))
	if -1 < qN {
		goto eR
	}
	qO = *I(p.Add(a, u(bh)))
	Fn9058(m, qO)
	a = m.M
eR:
	{
		m.ExcTag = u(qM)
		m.ExcVals[0] = v(tJ)
		m.ExcPending = 1
	}
	goto b
cS:
	qJ = i(m.ExcTag)
	tI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	qK = i(*S(p.Add(a, base.MemoryEA32(m, u(bi), 11, 12))))
	if -1 < qK {
		goto eS
	}
	qL = *I(p.Add(a, u(bi)))
	Fn9058(m, qL)
	a = m.M
eS:
	{
		m.ExcTag = u(qJ)
		m.ExcVals[0] = v(tI)
		m.ExcPending = 1
	}
	goto ag
cV:
	qV = Fn52150(m, bG, 8)
	a = m.M
	qW = m.ExcPending
	if qW == 0 {
		N = qV
		goto cW
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	qX = m.ExcPending
	if qX != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
cX:
	*I(p.Add(a, base.MemoryEA32(m, u(N), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA32(m, u(N), 4, 8))) = ab
	qZ = *I(p.Add(a, base.MemoryEA32(m, u(l2), 4, 8)))
	*I(p.Add(a, v(u(l2))+4)) = N
	*I(p.Add(a, base.MemoryEA32(m, u(qZ), 0, 4))) = N
	q0 = *I(p.Add(a, base.MemoryEA32(m, u(l2), 8, 12)))
	*I(p.Add(a, v(u(l2))+8)) = q0 + 1
	goto cY
cZ:
	q3 = Fn52150(m, bH, 8)
	a = m.M
	q4 = m.ExcPending
	if q4 == 0 {
		O = q3
		goto c0
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	q5 = m.ExcPending
	if q5 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c1:
	*I(p.Add(a, base.MemoryEA32(m, u(O), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA32(m, u(O), 4, 8))) = al
	q7 = *I(p.Add(a, v(u(l2))+4))
	*I(p.Add(a, v(u(l2))+4)) = O
	*I(p.Add(a, base.MemoryEA32(m, u(q7), 0, 4))) = O
	q8 = *I(p.Add(a, base.MemoryEA32(m, u(l2), 8, 12)))
	*I(p.Add(a, v(u(l2))+8)) = q8 + 1
	goto c2
c3:
	rb = Fn52150(m, bI, 8)
	a = m.M
	rc = m.ExcPending
	if rc == 0 {
		P = rb
		goto c4
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	rd = m.ExcPending
	if rd != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c5:
	*I(p.Add(a, base.MemoryEA32(m, u(P), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA32(m, u(P), 4, 8))) = aB
	rf = *I(p.Add(a, v(u(l2))+4))
	*I(p.Add(a, v(u(l2))+4)) = P
	*I(p.Add(a, base.MemoryEA32(m, u(rf), 0, 4))) = P
	rg = *I(p.Add(a, base.MemoryEA32(m, u(l2), 8, 12)))
	*I(p.Add(a, v(u(l2))+8)) = rg + 1
	goto c6
c7:
	rj = Fn52150(m, bJ, 8)
	a = m.M
	rk = m.ExcPending
	if rk == 0 {
		Q = rj
		goto c8
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	rl = m.ExcPending
	if rl != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c9:
	*I(p.Add(a, base.MemoryEA32(m, u(Q), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA32(m, u(Q), 4, 8))) = aV
	rn = *I(p.Add(a, v(u(l2))+4))
	*I(p.Add(a, v(u(l2))+4)) = Q
	*I(p.Add(a, base.MemoryEA32(m, u(rn), 0, 4))) = Q
	ro = *I(p.Add(a, base.MemoryEA32(m, u(l2), 8, 12)))
	*I(p.Add(a, v(u(l2))+8)) = ro + 1
	goto da
ah:
	cw = bK
	goto dg
dj:
	ry = i(m.ExcTag)
	tK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	rz = Fn9629(m, x)
	a = m.M
	rA = m.ExcPending
	if rA != 0 {
		goto b
	}
	{
		m.ExcTag = u(ry)
		m.ExcVals[0] = v(tK)
		m.ExcPending = 1
	}
	goto b
}
func Fn60263(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, k, q, r, B, l, s, C, d, t, D, E, o, F, w, e i
	var G, J, K, L, x, f, y, g, h, z, n, b, N, O, P, Q i
	var R, S, T, U, V, c i
	var W j
	_, _, _ = K, S, U
	A = m.G0
	k = A - 320
	m.G0 = k
	if l2 < 1 {
		goto g
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if q == 0 {
		d = l2
		goto d
	}
	r = 1
	B = Fn60307(m, q, l1, l1+l2<<(uint(r)%32), l3)
	a = m.M
	c = (B - l1) >> (uint(r) % 32)
b:
	m.G0 = k + 320
	return c
e:
	c = 0
	goto b
d:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if t == 0 {
		goto h
	}
	D = Fn60329(m, t, l1, d, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = D
	goto b
g:
	if -1 < l2 {
		goto e
	}
	l = 0
i:
	s = l + 2
	C = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1+l)), 0, 2))))
	if C != 0 {
		l = s
		goto i
	}
	if s == 2 {
		goto e
	}
	d = l >> 1
	goto d
h:
	o = *I(p.Add(a, v(u(l0))+44))
	if o == 0 {
		goto f
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if F == 0 {
		goto f
	}
	if l3 != 0 {
		goto j
	}
	w = 41
k:
	e = Fn60325(m, k, l0, o, w)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 180, 4)))
	if J != 0 {
		goto l
	}
	K = Fn60328(m, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
f:
	x = 0
	f = x
m:
	y = 1
	g = f + y
	h = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1+f<<(uint(y)%32))), 0, 2))))
	if h&64512 != 55296 {
		n = h
		b = g
		goto c
	}
	if g == d {
		n = h
		b = g
		goto c
	}
	z = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1+g<<1)), 0, 2))))
	if z&64512 != 56320 {
		n = h
		b = g
		goto c
	}
	n = h<<10 + z + -56613888
	b = f + 2
c:
	N = Fn60258(m, l0, n)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if base.B2i32(l3 != x) != N {
		c = f
		goto b
	}
	if d <= b {
		c = b
		goto b
	}
	f = b
	goto m
a:
	return 0
l:
	P = Fn60329(m, e, l1, d, l3)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto n
	}
	U = Fn60328(m, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	c = P
	goto b
j:
	w = 42
	goto k
n:
	R = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = k
	S = Fn60328(m, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
	goto a
}
func Fn60295(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, t, w, x, d, y, k, z, e, A, C, f, D, E, F, G i
	var H, J, K, L, N, O, P, c, Q, R, l, n, g, h, o, S i
	var q, r, T, U, V, W, X, Y, Z, aa i
	var ab j
	_, _ = H, Y
	s = m.G0
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if t|w != 0 {
		goto b
	}
	x = i(*B(p.Add(a, v(u(l0))+20)))
	if x&1 != 0 {
		goto b
	}
	d = Fn60287(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	if k == 0 {
		goto c
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if z == 0 {
		goto c
	}
	e = Fn60392(m, 320)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	C = *I(p.Add(a, v(u(d))+44))
	f = Fn60325(m, e, d, C, 63)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+48)) = f
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 180, 4)))
	if L != 0 {
		goto b
	}
	N = Fn60328(m, f)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn60393(m, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+48)) = 0
f:
	c = Fn60392(m, 856)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	R = *I(p.Add(a, v(u(d))+8))
	l = *I(p.Add(a, v(u(d))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 852, 4))) = l
	*I(p.Add(a, v(u(c))+848)) = R
	*I(p.Add(a, u(c))) = 11514932
	base.MemoryFill(m, c+4, i(0), i(256))
	base.MemoryFill(m, c+264, i(0), i(512))
	n = Fn60300(m, c, 2048, 0, l+-1)
	a = m.M
	*I(p.Add(a, v(u(c))+776)) = n
	g = 4096
	h = c + 780
	o = n
h:
	S = *I(p.Add(a, v(u(c))+852))
	q = Fn60300(m, c, g, o, S+-1)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = q
	r = g + 4096
	if r != 69632 {
		g = r
		h = h + 4
		o = q
		goto h
	}
	T = *I(p.Add(a, v(u(c))+852))
	*I(p.Add(a, v(u(c))+844)) = T + -1
	U = *I(p.Add(a, v(u(c))+836))
	V = *I(p.Add(a, v(u(c))+840))
	W = Fn60300(m, c, 65533, U, V)
	a = m.M
	X = W & 1
	*B(p.Add(a, v(u(c))+260)) = b(X)
	Fn60301(m, c)
	a = m.M
	Fn60302(m, c)
	a = m.M
	*I(p.Add(a, v(u(l0))+24)) = c
	return l0
b:
	return l0
d:
	*I(p.Add(a, v(u(l0))+48)) = 0
	H = Fn60243(m, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = 1
	*B(p.Add(a, v(u(l0))+20)) = b(K)
	return l0
c:
	G = *I(p.Add(a, v(u(l0))+48))
	if G != 0 {
		goto b
	}
	goto f
a:
	return 0
e:
	E = i(m.ExcTag)
	ab = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = s
	Fn60393(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(ab)
		m.ExcPending = 1
	}
	goto a
g:
	*I(p.Add(a, v(u(l0))+24)) = 0
	Y = Fn60243(m, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = 1
	*B(p.Add(a, v(u(l0))+20)) = b(aa)
	goto b
}
func Fn60296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, g, q, r, z, h, s, A, k, t, B, C, o, D, w, e i
	var E, F, G, J, b, l, f, x, c, n, K, L, N, O, P, Q i
	var R, S, T, d i
	var U j
	_, _, _ = G, Q, S
	y = m.G0
	g = y - 320
	m.G0 = g
	if l2 < 1 {
		goto g
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if q == 0 {
		k = l2
		goto d
	}
	r = 1
	z = Fn60308(m, q, l1, l1+l2<<(uint(r)%32), l3)
	a = m.M
	d = (z - l1) >> (uint(r) % 32)
b:
	m.G0 = g + 320
	return d
e:
	d = 0
	goto b
d:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if t == 0 {
		goto h
	}
	B = Fn60332(m, t, l1, k, l3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = B
	goto b
g:
	if -1 < l2 {
		goto e
	}
	h = 0
i:
	s = h + 2
	A = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1+h)), 0, 2))))
	if A != 0 {
		h = s
		goto i
	}
	if s == 2 {
		goto e
	}
	k = h >> 1
	goto d
h:
	o = *I(p.Add(a, v(u(l0))+44))
	if o == 0 {
		goto f
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if D == 0 {
		goto f
	}
	if l3 != 0 {
		goto j
	}
	w = 25
k:
	e = Fn60325(m, g, l0, o, w)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 180, 4)))
	if F != 0 {
		goto l
	}
	G = Fn60328(m, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
f:
	b = k
m:
	l = b + -1
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1+l<<1)), 0, 2))))
	if b < 2 {
		c = l
		n = f
		goto c
	}
	if f&64512 != 56320 {
		c = l
		n = f
		goto c
	}
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1+-4+b<<1)), 0, 2))))
	if x&64512 != 55296 {
		c = l
		n = f
		goto c
	}
	c = b + -2
	n = f + x<<10 + -56613888
c:
	K = Fn60258(m, l0, n)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if base.B2i32(l3 != 0) != K {
		d = b
		goto b
	}
	if c <= 0 {
		d = c
		goto b
	}
	b = c
	goto m
a:
	return 0
l:
	N = Fn60332(m, e, l1, k, l3)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto n
	}
	S = Fn60328(m, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	d = N
	goto b
j:
	w = 26
	goto k
n:
	P = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	Q = Fn60328(m, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
	goto a
}
func Fn60297(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, l, t, Q, w, x, c, y, R, T, s, U, z, h, V, W i
	var X, Y, A, k, b, e, n, C, Z, D, E, aa, F, o, ab, G i
	var H, J, K, L, q, N, ac, O, f, g, r, ad, ae, af, ag, ah i
	var ai, aj, ak, al, d i
	var am j
	_, _, _ = X, ai, ak
	P = m.G0
	l = P - 320
	m.G0 = l
	if l2 < 1 {
		goto h
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if t == 0 {
		c = l2
		goto f
	}
	Q = Fn60309(m, t, l1, l2, l3)
	a = m.M
	d = Q - l1
b:
	m.G0 = l + 320
	return d
f:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if y == 0 {
		goto i
	}
	R = Fn60333(m, y, l1, c, l3)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	d = R
	goto b
h:
	w = 0
	if -1 < l2 {
		d = w
		goto b
	}
	x = Fn9478(m, l1)
	a = m.M
	if x == 0 {
		d = w
		goto b
	}
	c = x
	goto f
i:
	s = *I(p.Add(a, v(u(l0))+44))
	if s == 0 {
		goto g
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if U == 0 {
		goto g
	}
	if l3 != 0 {
		goto j
	}
	z = 37
k:
	h = Fn60325(m, l, l0, s, z)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 184, 4)))
	if W != 0 {
		goto l
	}
	X = Fn60328(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
g:
	A = 0
	k = A
m:
	b = k + 1
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1+k)), 0, 1))))
	n = e & 255
	if -1 < e {
		g = b
		r = n
		goto d
	}
	if b == c {
		goto e
	}
	if u(e) < 4294967264 {
		goto n
	}
	if 4294967279 < u(e) {
		goto o
	}
	C = n & 15
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 1081431, 1))))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+b)), 0, 1))))
	if i(u(Z)>>(uint(i(u(D)>>5))%32))&1 == 0 {
		f = b
		goto c
	}
	H = b
	J = D & 63
	K = C
p:
	L = H + 1
	if L == c {
		goto e
	}
	q = L
	N = K<<6 | J&255
q:
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+q)), 0, 1))))
	O = (ac ^ -128) & 255
	if 63 < u(O) {
		f = q
		goto c
	}
	g = q + 1
	r = N<<6 | O
d:
	ad = Fn60258(m, l0, r)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if base.B2i32(l3 != A) != ad {
		d = k
		goto b
	}
	if g < c {
		k = g
		goto m
	}
	d = g
	goto b
a:
	return 0
l:
	af = Fn60333(m, h, l1, c, l3)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto r
	}
	ak = Fn60328(m, h)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	d = af
	goto b
j:
	z = 38
	goto k
e:
	g = c
	r = 65533
	goto d
c:
	g = f
	r = 65533
	goto d
n:
	if u(e) < 4294967234 {
		f = b
		goto c
	}
	q = b
	N = n & 31
	goto q
o:
	if 4294967284 < u(e) {
		f = b
		goto c
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+b)), 0, 1))))
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(i(u(E)>>4))), 11514868, 1))))
	F = n + -240
	if i(u(aa)>>(uint(F)%32))&1 == 0 {
		f = b
		goto c
	}
	o = k + 2
	if o == c {
		goto e
	}
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+o)), 0, 1))))
	G = ab ^ -128
	if 63 < u(G&255) {
		f = o
		goto c
	}
	H = o
	J = G
	K = E&63 | F<<6
	goto p
r:
	ah = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = l
	ai = Fn60328(m, h)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
	goto a
}
func Fn60298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, e, c, au, f, O, P, w, s, Q, x, n, R, av, T, U i
	var E, o, V, aw, W, X, F, G, q, d, ax, ay, Y, Z, az, aA i
	var aB, aa, aC, aD, aE, ab, ac, ad, g, ae, af, y, ag, aF, aG, H i
	var aH, ah, t, aI, aJ, aK, aL, J, ai, aj, h, K, r, z, A, b i
	var ak, al, am, aM, an, C, k, ao, aN, aO, ap, aq, aP, ar, L, D i
	var as, aQ, aR, N, aS, aT, aU, aV, aW, aX, aY, l i
	var aZ j
	_, _, _ = aK, aV, aX
	at = m.G0
	e = at - 336
	m.G0 = e
	if l2 < 1 {
		goto m
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if c == 0 {
		y = l2
		goto h
	}
	au = m.G0
	f = au - 16
	m.G0 = f
	O = l1 + -2
	P = c + 4
	w = base.B2i32(l3 != 0)
	s = l2
n:
	Q = s + -1
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = Q
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1+Q)), 0, 1))))
	if 0 <= x {
		goto o
	}
	G = x
	q = s
i:
	d = Fn60612(m, l1, 0, f+12, G&255, -3)
	a = m.M
	if 2047 < d {
		goto p
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(c+264+d&63<<2)), 0, 4)))
	if (w^i(u(ax)>>(uint(d>>6)%32)))&1 == 0 {
		goto e
	}
	g = q
c:
	m.G0 = f + 16
	l = g
d:
	m.G0 = e + 336
	return l
h:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if ag == 0 {
		goto q
	}
	aF = Fn60335(m, ag, l1, y, l3)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	l = aF
	goto d
m:
	ae = 0
	if -1 < l2 {
		l = ae
		goto d
	}
	af = Fn9478(m, l1)
	a = m.M
	if af == 0 {
		l = ae
		goto d
	}
	y = af
	goto h
j:
	g = 0
	goto c
k:
	g = ad
	goto c
o:
	if l3 == 0 {
		goto r
	}
	n = s
	R = x
s:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(P+R&255)), 0, 1))))
	if av == 0 {
		ad = n
		goto k
	}
	if n == 1 {
		goto j
	}
	*I(p.Add(a, v(u(f))+12)) = n + -2
	T = -1
	U = n + T
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(O+n)), 0, 1))))
	if T < E {
		n = U
		R = E
		goto s
	}
	G = E
	q = U
	goto i
r:
	o = s
	V = x
t:
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(P+V&255)), 0, 1))))
	if aw != 0 {
		ad = o
		goto k
	}
	if o == 1 {
		goto j
	}
	*I(p.Add(a, v(u(f))+12)) = o + -2
	W = -1
	X = o + W
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(O+o)), 0, 1))))
	if W < F {
		o = X
		V = F
		goto t
	}
	G = F
	q = X
	goto i
e:
	ab = 0
	ac = *I(p.Add(a, v(u(f))+12))
	if ab < ac {
		s = ac
		goto n
	}
	g = ab
	goto c
p:
	if 65535 < u(d) {
		goto u
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(c+520+i(u(d)>>4)&252)), 0, 4)))
	Y = i(u(d) >> 12)
	Z = i(u(ay)>>(uint(Y)%32)) & 65537
	if 1 < u(Z) {
		goto v
	}
	if Z == w {
		goto e
	}
	g = q
	goto c
v:
	aa = c + 776 + Y<<2
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aa+4)), 0, 4)))
	aE = Fn60300(m, c, d, aC, aD)
	a = m.M
	if (w^aE)&1 != 0 {
		g = q
		goto c
	}
	goto e
u:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 840, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 844, 4)))
	aB = Fn60300(m, c, d, az, aA)
	a = m.M
	if (w^aB)&1 == 0 {
		goto e
	}
	g = q
	goto c
q:
	H = *I(p.Add(a, v(u(l0))+44))
	if H == 0 {
		goto l
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	if aH == 0 {
		goto l
	}
	if l3 != 0 {
		goto w
	}
	ah = 21
x:
	t = Fn60325(m, e+12, l0, H, ah)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 184, 4)))
	if aJ != 0 {
		goto y
	}
	aK = Fn60328(m, t)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
l:
	J = y
z:
	ai = -1
	aj = J + ai
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 332, 4))) = aj
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+aj)), 0, 1))))
	if ai < base.I32_extend8_s(h) {
		as = h
		goto A
	}
	K = 0
	r = e + 332
	if h&192 != 128 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if z <= K {
		goto a
	}
	A = z + -1
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+A)), 0, 1))))
	if 50 < u((b+62)&255) {
		goto B
	}
	if 223 < u(b) {
		goto C
	}
	*I(p.Add(a, u(r))) = A
	D = b<<6 | h&63 + -12288
f:
	as = D
A:
	aQ = Fn60258(m, l0, as)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	if base.B2i32(l3 != 0) != aQ {
		l = J
		goto d
	}
	N = *I(p.Add(a, v(u(e))+332))
	if N <= 0 {
		l = N
		goto d
	}
	J = N
	goto z
b:
	return 0
y:
	aS = Fn60335(m, t, l1, y, l3)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto D
	}
	aX = Fn60328(m, t)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	l = aS
	goto d
w:
	ah = 22
	goto x
g:
	D = L
	goto f
E:
	L = 65533
	goto g
a:
	goto E
B:
	if A <= K {
		goto a
	}
	if -65 < base.I32_extend8_s(b) {
		goto a
	}
	an = h & 63
	C = z + -2
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+C)), 0, 1))))
	if 20 < u((k+32)&255) {
		goto F
	}
	if 239 < u(k) {
		goto G
	}
	ao = k & 15
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 1081431, 1))))
	if i(u(aN)>>(uint(i(u(b)>>5))%32))&1 == 0 {
		goto a
	}
	*I(p.Add(a, u(r))) = C
	L = ao<<12 | b<<6&4032 | an
	goto g
C:
	if 239 < u(b) {
		goto H
	}
	ak = 5
	al = i(u(h)>>(uint(ak)%32)) & ak
	am = b&15 + 1081431
I:
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 1))))
	if i(u(aM)>>(uint(al)%32))&1 == 0 {
		goto a
	}
	*I(p.Add(a, u(r))) = A
	D = 65533
	goto f
H:
	al = b & 7
	am = i(u(h)>>4)&11 + 11534732
	goto I
F:
	if C <= K {
		goto a
	}
	if -65 < base.I32_extend8_s(k) {
		goto a
	}
	ap = z + -3
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+ap)), 0, 1))))
	if 4 < u((aq+16)&255) {
		goto a
	}
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(k)>>4))), 11534732, 1))))
	ar = aq & 7
	if i(u(aP)>>(uint(ar)%32))&1 == 0 {
		goto a
	}
	*I(p.Add(a, u(r))) = ap
	L = b<<6&4032 | an | (ar<<18 | k<<12&258048)
	goto g
G:
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(b)>>4))), 11534732, 1))))
	if i(u(aO)>>(uint(k&7)%32))&1 == 0 {
		goto a
	}
	*I(p.Add(a, u(r))) = C
	D = 65533
	goto f
D:
	aU = i(m.ExcTag)
	aZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	aV = Fn60328(m, t)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	{
		m.ExcTag = u(aU)
		m.ExcVals[0] = v(aZ)
		m.ExcPending = 1
	}
	goto b
}
func Fn60325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dB, gT, l, dC, gU, af, gV, dD, bq, br, aT, dE, gW, F, dF, aU i
	var bs, dG, dH, gX, gY, gZ, aV, dI, cd, g0, K, g1, L, dJ, g2, g3 i
	var g4, aW, N, dK, bt, g5, dL, dM, E, dN, ce, f, W, ag, bu, dO i
	var g6, g7, dP, dQ, dR, g8, g9, ha, dS, ah, dT, t, dU, bv, dV, dW i
	var hb, hc, hd, dX, dY, he, hf, dZ, cf, cg, hg, hh, hi, hj, d0, d1 i
	var aX, aY, d2, ch, d3, X, d4, ci, ay, o, bw, d5, O, hk, hl, d6 i
	var d7, hm, hn, ho, d8, cj, ck, cl, hp, cm, hq, hr, hs, d9, cn, co i
	var cp, cq, bx, by, ea, eb, cr, bz, cs, bA, c, ac, P, ht, hu, ec i
	var ed, hv, hw, hx, ee, ai, ef, w, eg, bB, eh, hy, hz, ei, ej, hA i
	var hB, hC, ct, cu, hD, hE, hF, hG, ek, el, em, aZ, az, en, eo, ep i
	var aA, aB, aC, bC, a0, cv, bD, hH, eq, cw, cx, cy, aj, ak, er, es i
	var cz, a1, et, bE, hI, eu, cA, cB, cC, ev, aD, aE, a2, hJ, ew, hK i
	var ex, a3, hL, ey, ez, eA, bF, hM, a4, hN, hO, hP, eB, hQ, eC, hR i
	var cD, a5, eD, hS, eE, hT, hU, hV, hW, hX, bG, hY, eF, bH, eG, eH i
	var eI, eJ, eK, a6, a7, bI, bJ, cE, cF, eL, n, U, eM, eN, hZ, h0 i
	var h1, a8, eO, cG, h2, k, h3, q, cH, h4, h5, eP, eQ, h6, h7, eR i
	var eS, eT, eU, h8, eV, eW, h9, ia, cI, G, a9, eX, bK, ib, bL, eY i
	var eZ, x, e0, cJ, g, Y, al, bM, e1, ic, id, e2, e3, e4, ie, ig i
	var ih, e5, am, e6, y, e7, bN, e8, e9, ii, ij, ik, fa, fb, il, im i
	var fc, cK, cL, in, io, ip, iq, fd, fe, ba, bb, ff, fg, fh, Z, fi i
	var cM, aF, r, bO, fj, Q, ir, is, fk, fl, it, iu, iv, fm, cN, cO i
	var cP, iw, cQ, ix, iy, iz, fn, cR, cS, cT, cU, bP, bQ, fo, fp, cV i
	var bR, cW, bS, d, ad, R, iA, iB, fq, fr, iC, iD, iE, fs, an, ft i
	var z, fu, bT, fv, iF, iG, fw, fx, iH, iI, iJ, cX, cY, iK, iL, iM i
	var iN, fy, fz, fA, bc, aG, fB, fC, fD, aH, aI, aJ, bU, bd, cZ, bV i
	var iO, fE, c0, c1, c2, ao, ap, fF, fG, c3, be, fH, bW, iP, fI, c4 i
	var c5, c6, fJ, aK, aL, bf, iQ, fK, iR, fL, aq, iS, fM, iT, iU, ar i
	var fN, fO, fP, iV, fQ, fR, iW, iX, fS, fT, fU, fV, fW, fX, fY, bg i
	var bh, fZ, bX, iY, f0, bi, f1, bY, iZ, i0, i1, c7, V, bj, f2, bZ i
	var i2, b0, f3, f4, A, f5, c8, h, aa, as, b1, f6, i3, i4, f7, f8 i
	var f9, i5, i6, i7, ga, at, gb, C, gc, b2, gd, ge, i8, i9, ja, gf i
	var gg, jb, jc, gh, c9, da, jd, je, jf, jg, gi, gj, bk, bl, gk, gl i
	var gm, ab, gn, db, aM, s, b3, gp, S, jh, ji, gq, gr, jj, jk, jl i
	var gs, dc, dd, de, jm, df, jn, jo, jp, gt, dg, dh, di, dj, b4, b5 i
	var gu, gv, dk, b6, dl, b7, e, ae, T, jq, jr, gw, gx, js, jt, ju i
	var gy, au, gz, D, gA, b8, gB, jv, jw, gC, gD, jx, jy, jz, dm, dn i
	var jA, jB, jC, jD, gE, gF, gG, bm, aN, gH, gI, gJ, aO, aP, aQ, b9 i
	var bn, do, ca, jE, gK, dp, dq, dr, av, aw, gL, gM, ds, bo, gN, cb i
	var jF, gO, dt, du, dv, gP, aR, aS, bp, jG, gQ, jH, gR, ax, jI, gS i
	var jJ, jK, dw, jL, dx, jM, dy, jN, jO, cc, jP, jQ, jR, jS, jT, jU i
	var jV i
	var dz, dA, jW j
	_, _, _ = hO, jR, jU
	dB = 0
	gT = m.G0
	l = gT - 16
	m.G0 = l
	dz = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 8))) = dz
	*B(p.Add(a, v(u(l0))+24)) = b(dB)
	*J(p.Add(a, v(u(l0))+16)) = 4294967321
	*I(p.Add(a, v(u(l0))+12)) = l0 + 56
	*I(p.Add(a, v(u(l0))+8)) = 11514844
	*I(p.Add(a, v(u(l0))+4)) = 11514704
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+36)), 0, 8))) = dz
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+44)), 0, 8))) = dz
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+52)), 0, 8))) = 4785074604081152
	dC = Fn60234(m, l0+4, dB, 1114111)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto u
	}
	dA = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 8))) = dA
	*I(p.Add(a, v(u(l0))+160)) = l2
	*I(p.Add(a, v(u(l0))+156)) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+172)), 0, 8))) = dA
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+180)), 0, 8))) = dA
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 1))) = b(base.B2i32(l3 == 63))
	af = Fn60278(m, dC, l1)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	dD = l3 & 1
	if dD == 0 {
		goto aF
	}
	*I(p.Add(a, v(u(l0))+156)) = af
aF:
	bq = l0 + 164
	br = l3 & 2
	aT = l3 & 4
	dE = l3 & 8
	gW = *I(p.Add(a, v(u(l0))+160))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(gW)), 4, 4)))
	dF = 0
	aU = dF
	bs = dF
aG:
	if F <= aU {
		goto aH
	}
	dG = 0
	dH = *I(p.Add(a, v(u(l0))+160))
	gX = *I(p.Add(a, base.MemoryEA(m, v(u(dH)), 4, 4)))
	if gX <= aU {
		aV = dG
		goto aI
	}
	gY = *I(p.Add(a, base.MemoryEA(m, v(u(dH)), 12, 4)))
	gZ = *I(p.Add(a, base.MemoryEA(m, v(u(gY+aU<<2)), 0, 4)))
	aV = gZ
aI:
	dI = i(*H(p.Add(a, base.MemoryEA(m, v(u(aV)), 4, 2))))
	cd = base.I32_extend16_s(dI)
	if dI&17 != 0 {
		K = dG
		goto F
	}
	if cd&2 == 0 {
		goto aJ
	}
	K = aV + 6
F:
	g1 = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 8, 4)))
	if cd < 0 {
		goto aK
	}
	L = cd >> 5
aL:
	if L == 0 {
		a4 = bs
		goto n
	}
	dJ = Fn60263(m, af, K, L, 1)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	g3 = base.B2i32(L <= dJ)
	if dE == 0 {
		goto G
	}
	g4 = *I(p.Add(a, v(u(l0))+180))
	if L <= g4 {
		goto G
	}
	*I(p.Add(a, v(u(l0))+180)) = L
G:
	if L <= dJ {
		goto aM
	}
	aW = 1
aN:
	if aT == 0 {
		a4 = aW
		goto n
	}
	if base.B2i32(br == 0)&g3 != 0 {
		a4 = aW
		goto n
	}
	N = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = N
	*I(p.Add(a, v(u(l))+8)) = N
	dK = l + 8
	bt = l + 12
	g5 = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 4)))
	if g5 <= N {
		goto aO
	}
H:
	hL = *I(p.Add(a, v(u(l0))+176))
	ey = *I(p.Add(a, v(u(l))+8))
	ez = *I(p.Add(a, v(u(l))+12))
	if ez == 15 {
		goto aP
	}
	eA = 0
aQ:
	if ez < 1 {
		goto aR
	}
	bF = eA
aS:
	*I(p.Add(a, v(u(l0))+176)) = hL + bF
	hM = *I(p.Add(a, v(u(l0))+184))
	if bF <= hM {
		a4 = aW
		goto n
	}
	*I(p.Add(a, v(u(l0))+184)) = bF
	a4 = aW
n:
	aU = aU + 1
	bs = a4
	goto aG
u:
	return 0
v:
	m.G0 = l + 16
	return l0
I:
	*J(p.Add(a, v(u(l0))+180)) = 0
	goto v
a:
	jT = i(m.ExcTag)
	jW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = l
	jU = Fn60245(m, dC)
	a = m.M
	jV = m.ExcPending
	if jV != 0 {
		goto u
	}
	{
		m.ExcTag = u(jT)
		m.ExcVals[0] = v(jW)
		m.ExcPending = 1
	}
	goto u
aH:
	if bs&255 == 0 {
		goto I
	}
	hN = i(*B(p.Add(a, v(u(l0))+188)))
	if hN == 0 {
		goto J
	}
	hO = Fn60295(m, af)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	eB = i(*B(p.Add(a, v(u(l0))+188)))
	if eB == 0 {
		goto J
	}
	hQ = *I(p.Add(a, v(u(l0))+176))
	cD = eB
	a5 = hQ + F<<3
K:
	if 128 < a5 {
		goto aT
	}
	eD = l0 + 192
	*I(p.Add(a, v(u(l0))+164)) = eD
	eF = cD
	bH = eD
aU:
	if eF&255 == 0 {
		goto aV
	}
	eG = bH + F<<2
	*I(p.Add(a, v(u(l0))+168)) = eG
	eH = eG + F
	eI = eH + F
	eJ = eI + F
	*I(p.Add(a, v(u(l0))+172)) = eJ + F
	a7 = eJ
	bI = eH
	bJ = eI
aW:
	cE = l3 & 16
	cF = l3 & 32
	eL = 0
	n = eL
	U = eL
aX:
	if F <= n {
		goto aY
	}
	eM = 0
	eN = *I(p.Add(a, v(u(l0))+160))
	hZ = *I(p.Add(a, base.MemoryEA(m, v(u(eN)), 4, 4)))
	if hZ <= n {
		a8 = eM
		goto aZ
	}
	h0 = *I(p.Add(a, base.MemoryEA(m, v(u(eN)), 12, 4)))
	h1 = *I(p.Add(a, base.MemoryEA(m, v(u(h0+n<<2)), 0, 4)))
	a8 = h1
aZ:
	eO = i(*H(p.Add(a, base.MemoryEA(m, v(u(a8)), 4, 2))))
	cG = base.I32_extend16_s(eO)
	if eO&17 != 0 {
		k = eM
		goto L
	}
	if cG&2 == 0 {
		goto a0
	}
	k = a8 + 6
L:
	h3 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 8, 4)))
	if cG < 0 {
		goto a1
	}
	q = cG >> 5
a2:
	cH = Fn60263(m, af, k, q, 1)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	if q <= cH {
		goto M
	}
	if q < 1 {
		goto M
	}
	if dE == 0 {
		goto N
	}
	if br == 0 {
		goto a3
	}
	if cF == 0 {
		goto a4
	}
	h5 = *I(p.Add(a, v(u(l0))+168))
	eP = 254
	if cH < eP {
		goto a5
	}
	eQ = eP
a6:
	*B(p.Add(a, base.MemoryEA(m, v(u(h5+n)), 0, 1))) = b(eQ)
a4:
	if cE == 0 {
		goto N
	}
	h6 = Fn60296(m, af, k, q, 1)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	eR = q - h6
	eS = 254
	if eR < eS {
		goto a7
	}
	eT = eS
a8:
	eV = eT
	eW = bI
a9:
	*B(p.Add(a, base.MemoryEA(m, v(u(eW+n)), 0, 1))) = b(eV)
N:
	if aT == 0 {
		bg = U
		goto O
	}
	h9 = *I(p.Add(a, v(u(l0))+176))
	ia = *I(p.Add(a, v(u(l0))+172))
	cI = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = cI
	*I(p.Add(a, v(u(l))+8)) = cI
	G = ia + U
	a9 = h9 - U
	eX = l + 8
	bK = l + 12
	ib = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 0, 4)))
	if ib <= cI {
		goto ba
	}
P:
	iS = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 0, 4)))
	fM = 0
	iT = *I(p.Add(a, v(u(l))+8))
	iU = *I(p.Add(a, v(u(l))+12))
	if fM < iU {
		goto bb
	}
	ar = iT
bc:
	*I(p.Add(a, base.MemoryEA(m, v(u(iS+n<<2)), 0, 4))) = ar
	fN = ar + U
	if ar != 0 {
		goto bd
	}
	fO = 255
	*B(p.Add(a, base.MemoryEA(m, v(u(a7+n)), 0, 1))) = b(fO)
	fW = fO
be:
	fX = fW
	fY = bJ
bf:
	*B(p.Add(a, base.MemoryEA(m, v(u(fY+n)), 0, 1))) = b(fX)
	bg = fN
O:
	if dD == 0 {
		cc = bg
		goto w
	}
	if cF == 0 {
		goto bg
	}
	bh = i(*H(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 2))))
	if q == 1 {
		bX = bh
		goto x
	}
	if bh&64512 != 55296 {
		bX = bh
		goto x
	}
	fZ = i(*H(p.Add(a, base.MemoryEA(m, v(u(k)), 2, 2))))
	if fZ&64512 != 56320 {
		bX = bh
		goto x
	}
	bX = bh<<10 + fZ + -56613888
x:
	Fn60326(m, l0, bX)
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
bg:
	if cE == 0 {
		cc = bg
		goto w
	}
	f0 = k + q<<1
	bi = i(*H(p.Add(a, base.MemoryEA(m, v(u(f0+-2)), 0, 2))))
	if u(q) < 2 {
		bY = bi
		goto y
	}
	if bi&64512 != 56320 {
		bY = bi
		goto y
	}
	f1 = i(*H(p.Add(a, base.MemoryEA(m, v(u(f0+-4)), 0, 2))))
	if f1&64512 != 55296 {
		bY = bi
		goto y
	}
	bY = bi + f1<<10 + -56613888
y:
	Fn60326(m, l0, bY)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	cc = bg
w:
	n = n + 1
	U = cc
	goto aX
aJ:
	g0 = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 16, 4)))
	K = g0
	goto F
aK:
	L = g1
	goto aL
aM:
	aW = bs
	goto aN
aO:
	dL = 1
	if L < -1 {
		a3 = dL
		goto g
	}
	dM = 0
	if base.B2i32(K == dM)&base.B2i32(L != dM) != 0 {
		a3 = dL
		goto g
	}
	E = 0
	if L != -1 {
		goto bh
	}
	dN = i(*H(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 2))))
	if dN != 0 {
		goto bi
	}
	aD = N
	aE = 0
h:
	a2 = aD - N + aE
	if dK == 0 {
		goto bj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(dK)), 0, 4))) = a2
bj:
	if a2 < 0 {
		goto Q
	}
	hJ = *I(p.Add(a, u(bt)))
	if 0 < hJ {
		goto Q
	}
	if N <= a2 {
		goto bk
	}
	ew = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(N+a2)), 0, 1))) = b(ew)
	hK = *I(p.Add(a, u(bt)))
	if hK == -124 {
		a3 = ew
		goto g
	}
bl:
	goto H
g:
	*I(p.Add(a, u(bt))) = a3
	goto bl
i:
	a3 = 10
	goto g
d:
	er = i(*H(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 2))))
	if er == 0 {
		aD = f
		aE = ak
		goto h
	}
	es = er
	cz = aj
	a1 = ak
bm:
	et = cz + 2
	bE = es & 65535
	if 127 < u(bE) {
		goto bn
	}
	cA = a1 + 1
R:
	cB = et
	cC = cA
bo:
	ev = i(*H(p.Add(a, base.MemoryEA(m, v(u(cB)), 0, 2))))
	if ev != 0 {
		es = ev
		cz = cB
		a1 = cC
		goto bm
	}
	aD = f
	aE = cC
	goto h
bh:
	ch = 0
	d3 = base.I32_div_s(ch, i(3))
	if K != 0 {
		goto bp
	}
	X = ch
bq:
	d4 = (X - K) >> 1
	if d3 < d4 {
		goto br
	}
	ci = d4
bs:
	if 3 <= ci {
		goto bt
	}
	bz = K
	cs = N
bu:
	if u(X) <= u(bz) {
		en = bz
		eo = cs
		goto bv
	}
	bA = bz
	c = cs
bw:
	ac = bA + 2
	P = i(*H(p.Add(a, base.MemoryEA(m, v(u(bA)), 0, 2))))
	if 127 < u(P) {
		goto bx
	}
	if u(E) <= u(c) {
		ep = ac
		goto S
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(P)
	em = ac
by:
	aZ = c + 1
	az = em
z:
	if u(az) < u(X) {
		bA = az
		c = aZ
		goto bw
	}
	en = az
	eo = aZ
bv:
	aA = eo
	aB = en
	aC = ch
o:
	if u(X) <= u(aB) {
		aD = aA
		aE = aC
		goto h
	}
	bC = aB
	a0 = aC
bz:
	cv = bC + 2
	bD = i(*H(p.Add(a, base.MemoryEA(m, v(u(bC)), 0, 2))))
	if 127 < u(bD) {
		goto bA
	}
	cw = a0 + 1
T:
	cx = cv
	cy = cw
bB:
	if u(cx) < u(X) {
		bC = cx
		a0 = cy
		goto bz
	}
	aD = aA
	aE = cy
	goto h
bi:
	ce = K
	f = N
	W = dN
bC:
	ag = ce + 2
	bu = W & 65535
	if 127 < u(bu) {
		goto bD
	}
	if u(f) < u(E) {
		goto bE
	}
	aj = ag
	ak = 1
	goto d
bF:
	aD = aX
	aE = 0
	goto h
p:
	d2 = i(*H(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 2))))
	if d2 != 0 {
		ce = aY
		f = aX
		W = d2
		goto bC
	}
	goto bF
U:
	aX = f + 1
	aY = d1
	goto p
bD:
	if 2047 < u(bu) {
		goto bG
	}
	dO = 2
	if E-f < dO {
		aj = ag
		ak = dO
		goto d
	}
	g6 = W&63 | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))) = b(g6)
	g7 = i(u(W)>>6) | 192
	*B(p.Add(a, u(f))) = b(g7)
	d0 = ag
bH:
	aX = f + 2
	aY = d0
	goto p
bE:
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(W)
	d1 = ag
	goto U
bG:
	if 63487 < u((W+8192)&65535) {
		goto bI
	}
	dP = 3
	if E-f < dP {
		aj = ag
		ak = dP
		goto d
	}
	dQ = 63
	dR = 128
	g8 = W&dQ | dR
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))) = b(g8)
	g9 = i(u(W)>>6)&dQ | dR
	*B(p.Add(a, v(u(f))+1)) = b(g9)
	ha = i(u(W&61440)>>12) | 224
	*B(p.Add(a, u(f))) = b(ha)
	dX = ag
bJ:
	aX = f + 3
	aY = dX
	goto p
bK:
	cf = 63
	cg = 128
	hg = t&cf | cg
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 3, 1))) = b(hg)
	hh = i(u(t)>>18) | 240
	*B(p.Add(a, u(f))) = b(hh)
	hi = i(u(t)>>6)&cf | cg
	*B(p.Add(a, v(u(f))+2)) = b(hi)
	hj = i(u(t)>>12)&cf | cg
	*B(p.Add(a, v(u(f))+1)) = b(hj)
	aX = f + 4
	aY = ah
	goto p
bL:
	dZ = 1
	if E-f < dZ {
		aj = ah
		ak = dZ
		goto d
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(t)
	d1 = ah
	goto U
bM:
	dY = 2
	if E-f < dY {
		aj = ah
		ak = dY
		goto d
	}
	he = t&63 | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))) = b(he)
	hf = i(u(t)>>6) | 192
	*B(p.Add(a, u(f))) = b(hf)
	d0 = ah
	goto bH
bI:
	if bu&1024 != 0 {
		goto V
	}
	dS = i(*H(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 2))))
	if dS&64512 != 56320 {
		goto V
	}
	ah = ce + 4
	dT = bu<<10 + dS
	t = dT + -56613888
	if u(t) < 128 {
		goto bL
	}
	if u(t) < 2048 {
		goto bM
	}
	if 55296 <= u(t) {
		goto bN
	}
	bv = 3
W:
	if E-f < bv {
		aj = ah
		ak = bv
		goto d
	}
	if 65535 < u(t) {
		goto bK
	}
	dV = 63
	dW = 128
	hb = t&dV | dW
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))) = b(hb)
	hc = i(u(t)>>12) | 224
	*B(p.Add(a, u(f))) = b(hc)
	hd = i(u(t)>>6)&dV | dW
	*B(p.Add(a, v(u(f))+1)) = b(hd)
	dX = ah
	goto bJ
V:
	goto i
bN:
	if !(4293910528 <= u(dT+-57728000)) {
		bv = 0
		goto W
	}
	if u(t) < 65536 {
		goto bO
	}
	dU = 4
bP:
	bv = dU
	goto W
bO:
	dU = 3
	goto bP
bt:
	ay = K
	o = N
	bw = ci
X:
	d5 = ay + 2
	O = i(*H(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 2))))
	if 127 < u(O) {
		goto bQ
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(O)
	cn = o + 1
Y:
	co = d5
	cp = cn
	cq = bw
bR:
	if 1 < cq {
		ay = co
		o = cp
		bw = cq + -1
		goto X
	}
	bx = co
	by = cp
bS:
	ea = base.I32_div_s(E-by, i(3))
	eb = (X - bx) >> 1
	if ea < eb {
		goto bT
	}
	cr = eb
bU:
	if 3 <= cr {
		ay = bx
		o = by
		bw = cr
		goto X
	}
	bz = bx
	cs = by
	goto bu
bp:
	X = K + L<<1
	goto bq
br:
	ci = d3
	goto bs
bQ:
	if !(2047 < u(O)) {
		hk = O&63 | 128
		*B(p.Add(a, base.MemoryEA(m, v(u(o)), 1, 1))) = b(hk)
		hl = i(u(O)>>6) | 192
		*B(p.Add(a, u(o))) = b(hl)
		cn = o + 2
		goto Y
	}
	if !(63487 < u((O+8192)&65535)) {
		d6 = 63
		d7 = 128
		hm = O&d6 | d7
		*B(p.Add(a, base.MemoryEA(m, v(u(o)), 2, 1))) = b(hm)
		hn = i(u(O)>>12) | 224
		*B(p.Add(a, u(o))) = b(hn)
		ho = i(u(O)>>6)&d6 | d7
		*B(p.Add(a, v(u(o))+1)) = b(ho)
		cn = o + 3
		goto Y
	}
	d8 = bw + -1
	if d8 == 0 {
		bx = ay
		by = o
		goto bS
	}
	if O&1024 != 0 {
		goto bV
	}
	cj = i(*H(p.Add(a, base.MemoryEA(m, v(u(d5)), 0, 2))))
	if cj&64512 == 56320 {
		ck = 63
		cl = 128
		hp = cj&ck | cl
		*B(p.Add(a, base.MemoryEA(m, v(u(o)), 3, 1))) = b(hp)
		cm = O<<10 + cj + -56613888
		hq = i(u(cm)>>18) | 240
		*B(p.Add(a, u(o))) = b(hq)
		hr = i(u(cm)>>6)&ck | cl
		*B(p.Add(a, v(u(o))+2)) = b(hr)
		hs = i(u(cm)>>12)&ck | cl
		*B(p.Add(a, v(u(o))+1)) = b(hs)
		d9 = 4
		co = ay + d9
		cp = o + d9
		cq = d8
		goto bR
	}
bV:
	goto i
bT:
	cr = ea
	goto bU
S:
	aA = c
	aB = ep
	aC = 1
	goto o
bx:
	if 2047 < u(P) {
		goto bW
	}
	if E-c < 2 {
		eh = ac
		goto Z
	}
	ht = P&63 | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(ht)
	hu = i(u(P)>>6) | 192
	*B(p.Add(a, u(c))) = b(hu)
	el = ac
bX:
	aZ = c + 2
	az = el
	goto z
aa:
	aZ = c + 3
	az = ek
	goto z
bY:
	if 65535 < u(w) {
		goto bZ
	}
	ei = 63
	ej = 128
	hA = w&ei | ej
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))) = b(hA)
	hB = i(u(w)>>12) | 224
	*B(p.Add(a, u(c))) = b(hB)
	hC = i(u(w)>>6)&ei | ej
	*B(p.Add(a, v(u(c))+1)) = b(hC)
	ek = ai
	goto aa
b0:
	hy = w&63 | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(hy)
	hz = i(u(w)>>6) | 192
	*B(p.Add(a, u(c))) = b(hz)
	el = ai
	goto bX
b1:
	if E-c < 1 {
		ep = ai
		goto S
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(w)
	em = ai
	goto by
Z:
	aA = c
	aB = eh
	aC = 2
	goto o
bW:
	if 63487 < u((P+8192)&65535) {
		goto b2
	}
	if 3 <= E-c {
		goto b3
	}
	aA = c
	aB = ac
	aC = 3
	goto o
b2:
	if P&1024 != 0 {
		goto A
	}
	if u(X) <= u(ac) {
		goto A
	}
	ee = i(*H(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 2))))
	if ee&64512 != 56320 {
		goto A
	}
	ai = bA + 4
	ef = P<<10 + ee
	w = ef + -56613888
	if u(w) < 128 {
		goto b1
	}
	if u(w) < 2048 {
		goto b4
	}
	if 55296 <= u(w) {
		goto b5
	}
	bB = 3
ab:
	if bB <= E-c {
		goto bY
	}
	aA = c
	aB = ai
	aC = bB
	goto o
b3:
	ec = 63
	ed = 128
	hv = P&ec | ed
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))) = b(hv)
	hw = i(u(P)>>12) | 224
	*B(p.Add(a, u(c))) = b(hw)
	hx = i(u(P)>>6)&ec | ed
	*B(p.Add(a, v(u(c))+1)) = b(hx)
	ek = ac
	goto aa
A:
	goto i
b4:
	if 2 <= E-c {
		goto b0
	}
	eh = ai
	goto Z
b5:
	if !(4293910528 <= u(ef+-57728000)) {
		bB = 0
		goto ab
	}
	if u(w) < 65536 {
		goto b6
	}
	eg = 4
b7:
	bB = eg
	goto ab
b6:
	eg = 3
	goto b7
bZ:
	ct = 63
	cu = 128
	hD = w&ct | cu
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(hD)
	hE = i(u(w)>>18) | 240
	*B(p.Add(a, u(c))) = b(hE)
	hF = i(u(w)>>6)&ct | cu
	*B(p.Add(a, v(u(c))+2)) = b(hF)
	hG = i(u(w)>>12)&ct | cu
	*B(p.Add(a, v(u(c))+1)) = b(hG)
	aZ = c + 4
	az = ai
	goto z
bA:
	if !(2047 < u(bD)) {
		cw = a0 + 2
		goto T
	}
	if bD&63488 != 55296 {
		cw = a0 + 3
		goto T
	}
	if bD&1024 != 0 {
		goto ac
	}
	if u(X) <= u(cv) {
		goto ac
	}
	hH = i(*H(p.Add(a, base.MemoryEA(m, v(u(cv)), 0, 2))))
	if hH&64512 == 56320 {
		eq = 4
		cx = bC + eq
		cy = a0 + eq
		goto bB
	}
ac:
	goto i
bn:
	if !(2047 < u(bE)) {
		cA = a1 + 2
		goto R
	}
	if bE&63488 != 55296 {
		cA = a1 + 3
		goto R
	}
	if bE&1024 != 0 {
		goto b8
	}
	hI = i(*H(p.Add(a, base.MemoryEA(m, v(u(et)), 0, 2))))
	if hI&64512 == 56320 {
		eu = 4
		cB = cz + eu
		cC = a1 + eu
		goto bo
	}
b8:
	goto i
Q:
	goto H
bk:
	if a2 == N {
		goto b9
	}
	ex = 15
ca:
	a3 = ex
	goto g
b9:
	ex = -124
	goto ca
aP:
	eA = ey
	goto aQ
aR:
	bF = ey
	goto aS
J:
	eC = 0
	if aT == 0 {
		cD = eC
		a5 = F
		goto K
	}
	hR = *I(p.Add(a, v(u(l0))+176))
	cD = eC
	a5 = hR + F*5
	goto K
aT:
	hS = 0
	eE = *I(p.Add(a, base.MemoryEA(m, 0, 18525556, 4)))
	if eE == hS {
		goto cb
	}
	hT = *I(p.Add(a, base.MemoryEA(m, 0, 18525560, 4)))
	hU = m.T0[eE].(func(*base.Module, i, i) i)(m, hT, a5)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	bG = hU
cc:
	*I(p.Add(a, base.MemoryEA(m, v(u(bq)), 0, 4))) = bG
	if bG == 0 {
		goto I
	}
	hY = i(*B(p.Add(a, v(u(l0))+188)))
	eF = hY
	bH = bG
	goto aU
cb:
	hW = Fn9055(m, a5)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	bG = hW
	goto cc
aV:
	if aT == 0 {
		a6 = bH
		goto cd
	}
	eK = bH + F<<2
	*I(p.Add(a, v(u(l0))+172)) = eK + F
	a6 = eK
cd:
	*I(p.Add(a, v(u(l0))+168)) = a6
	a7 = a6
	bI = a6
	bJ = a6
	goto aW
aY:
	jP = i(*B(p.Add(a, v(u(l0))+188)))
	if jP == 0 {
		goto v
	}
	jQ = *I(p.Add(a, v(u(l0))+156))
	jR = Fn60295(m, jQ)
	a = m.M
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	goto v
a0:
	h2 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 16, 4)))
	k = h2
	goto L
a1:
	q = h3
	goto a2
M:
	if aT == 0 {
		dx = U
		goto ad
	}
	if br == 0 {
		goto ce
	}
	i0 = *I(p.Add(a, v(u(l0))+172))
	i1 = *I(p.Add(a, v(u(l0))+176))
	c7 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = c7
	*I(p.Add(a, v(u(l))+8)) = c7
	V = i0 + U
	bj = i1 - U
	f2 = l + 8
	bZ = l + 12
	i2 = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 0, 4)))
	if i2 <= c7 {
		goto cf
	}
ae:
	jI = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 0, 4)))
	gS = 0
	jJ = *I(p.Add(a, v(u(l))+8))
	jK = *I(p.Add(a, v(u(l))+12))
	if gS < jK {
		goto cg
	}
	dw = jJ
ch:
	*I(p.Add(a, base.MemoryEA(m, v(u(jI+n<<2)), 0, 4))) = dw
	dx = dw + U
ad:
	jM = i(*B(p.Add(a, v(u(l0))+188)))
	if jM == 0 {
		goto ci
	}
	dy = 255
	*B(p.Add(a, base.MemoryEA(m, v(u(a7+n)), 0, 1))) = b(dy)
	*B(p.Add(a, base.MemoryEA(m, v(u(bJ+n)), 0, 1))) = b(dy)
	*B(p.Add(a, base.MemoryEA(m, v(u(bI+n)), 0, 1))) = b(dy)
ci:
	jN = *I(p.Add(a, v(u(l0))+168))
	jO = 255
	*B(p.Add(a, base.MemoryEA(m, v(u(jN+n)), 0, 1))) = b(jO)
	cc = dx
	goto w
a3:
	eU = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(bI+n)), 0, 1))) = b(eU)
	h8 = *I(p.Add(a, v(u(l0))+168))
	eV = eU
	eW = h8
	goto a9
a5:
	eQ = cH
	goto a6
a7:
	eT = eR
	goto a8
ba:
	bL = 1
	if a9 < 0 {
		aq = bL
		goto b
	}
	if q < -1 {
		aq = bL
		goto b
	}
	eY = 0
	if base.B2i32(k == eY)&base.B2i32(q != eY) != 0 {
		aq = bL
		goto b
	}
	eZ = 0
	if base.B2i32(G == eZ)&base.B2i32(a9 != eZ) != 0 {
		aq = bL
		goto b
	}
	if G != 0 {
		goto cj
	}
	x = 0
ck:
	if q != -1 {
		goto cl
	}
	e0 = i(*H(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 2))))
	if e0 != 0 {
		goto cm
	}
	aK = G
	aL = 0
j:
	bf = aK - G + aL
	if eX == 0 {
		goto cn
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(eX)), 0, 4))) = bf
cn:
	if bf < 0 {
		goto af
	}
	iQ = *I(p.Add(a, u(bK)))
	if 0 < iQ {
		goto af
	}
	if a9 <= bf {
		goto co
	}
	fK = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(G+bf)), 0, 1))) = b(fK)
	iR = *I(p.Add(a, u(bK)))
	if iR == -124 {
		aq = fK
		goto b
	}
cp:
	goto P
b:
	*I(p.Add(a, u(bK))) = aq
	goto cp
cj:
	x = G + a9
	goto ck
k:
	aq = 10
	goto b
e:
	fF = i(*H(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 2))))
	if fF == 0 {
		aK = g
		aL = ap
		goto j
	}
	fG = fF
	c3 = ao
	be = ap
cq:
	fH = c3 + 2
	bW = fG & 65535
	if 127 < u(bW) {
		goto cr
	}
	c4 = be + 1
ag:
	c5 = fH
	c6 = c4
cs:
	fJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(c5)), 0, 2))))
	if fJ != 0 {
		fG = fJ
		c3 = c5
		be = c6
		goto cq
	}
	aK = g
	aL = c6
	goto j
cl:
	fg = 0
	fh = base.I32_div_s(x-G, i(3))
	if k != 0 {
		goto ct
	}
	Z = fg
cu:
	fi = (Z - k) >> 1
	if fh < fi {
		goto cv
	}
	cM = fi
cw:
	if 3 <= cM {
		goto cx
	}
	bR = k
	cW = G
cy:
	if u(Z) <= u(bR) {
		fB = bR
		fC = cW
		goto cz
	}
	bS = bR
	d = cW
cA:
	ad = bS + 2
	R = i(*H(p.Add(a, base.MemoryEA(m, v(u(bS)), 0, 2))))
	if 127 < u(R) {
		goto cB
	}
	if u(x) <= u(d) {
		fD = ad
		goto ah
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(R)
	fA = ad
cC:
	bc = d + 1
	aG = fA
B:
	if u(aG) < u(Z) {
		bS = aG
		d = bc
		goto cA
	}
	fB = aG
	fC = bc
cz:
	aH = fC
	aI = fB
	aJ = fg
q:
	if u(Z) <= u(aI) {
		aK = aH
		aL = aJ
		goto j
	}
	bU = aI
	bd = aJ
cD:
	cZ = bU + 2
	bV = i(*H(p.Add(a, base.MemoryEA(m, v(u(bU)), 0, 2))))
	if 127 < u(bV) {
		goto cE
	}
	c0 = bd + 1
ai:
	c1 = cZ
	c2 = c0
cF:
	if u(c1) < u(Z) {
		bU = c1
		bd = c2
		goto cD
	}
	aK = aH
	aL = c2
	goto j
cm:
	cJ = k
	g = G
	Y = e0
cG:
	al = cJ + 2
	bM = Y & 65535
	if 127 < u(bM) {
		goto cH
	}
	if u(g) < u(x) {
		goto cI
	}
	ao = al
	ap = 1
	goto e
cJ:
	aK = ba
	aL = 0
	goto j
r:
	ff = i(*H(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 2))))
	if ff != 0 {
		cJ = bb
		g = ba
		Y = ff
		goto cG
	}
	goto cJ
aj:
	ba = g + 1
	bb = fe
	goto r
cH:
	if 2047 < u(bM) {
		goto cK
	}
	e1 = 2
	if x-g < e1 {
		ao = al
		ap = e1
		goto e
	}
	ic = Y&63 | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))) = b(ic)
	id = i(u(Y)>>6) | 192
	*B(p.Add(a, u(g))) = b(id)
	fd = al
cL:
	ba = g + 2
	bb = fd
	goto r
cI:
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(Y)
	fe = al
	goto aj
cK:
	if 63487 < u((Y+8192)&65535) {
		goto cM
	}
	e2 = 3
	if x-g < e2 {
		ao = al
		ap = e2
		goto e
	}
	e3 = 63
	e4 = 128
	ie = Y&e3 | e4
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))) = b(ie)
	ig = i(u(Y)>>6)&e3 | e4
	*B(p.Add(a, v(u(g))+1)) = b(ig)
	ih = i(u(Y&61440)>>12) | 224
	*B(p.Add(a, u(g))) = b(ih)
	fa = al
cN:
	ba = g + 3
	bb = fa
	goto r
cO:
	cK = 63
	cL = 128
	in = y&cK | cL
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 3, 1))) = b(in)
	io = i(u(y)>>18) | 240
	*B(p.Add(a, u(g))) = b(io)
	ip = i(u(y)>>6)&cK | cL
	*B(p.Add(a, v(u(g))+2)) = b(ip)
	iq = i(u(y)>>12)&cK | cL
	*B(p.Add(a, v(u(g))+1)) = b(iq)
	ba = g + 4
	bb = am
	goto r
cP:
	fc = 1
	if x-g < fc {
		ao = am
		ap = fc
		goto e
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(y)
	fe = am
	goto aj
cQ:
	fb = 2
	if x-g < fb {
		ao = am
		ap = fb
		goto e
	}
	il = y&63 | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))) = b(il)
	im = i(u(y)>>6) | 192
	*B(p.Add(a, u(g))) = b(im)
	fd = am
	goto cL
cM:
	if bM&1024 != 0 {
		goto ak
	}
	e5 = i(*H(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 2))))
	if e5&64512 != 56320 {
		goto ak
	}
	am = cJ + 4
	e6 = bM<<10 + e5
	y = e6 + -56613888
	if u(y) < 128 {
		goto cP
	}
	if u(y) < 2048 {
		goto cQ
	}
	if 55296 <= u(y) {
		goto cR
	}
	bN = 3
al:
	if x-g < bN {
		ao = am
		ap = bN
		goto e
	}
	if 65535 < u(y) {
		goto cO
	}
	e8 = 63
	e9 = 128
	ii = y&e8 | e9
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))) = b(ii)
	ij = i(u(y)>>12) | 224
	*B(p.Add(a, u(g))) = b(ij)
	ik = i(u(y)>>6)&e8 | e9
	*B(p.Add(a, v(u(g))+1)) = b(ik)
	fa = am
	goto cN
ak:
	goto k
cR:
	if !(4293910528 <= u(e6+-57728000)) {
		bN = 0
		goto al
	}
	if u(y) < 65536 {
		goto cS
	}
	e7 = 4
cT:
	bN = e7
	goto al
cS:
	e7 = 3
	goto cT
cx:
	aF = k
	r = G
	bO = cM
am:
	fj = aF + 2
	Q = i(*H(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 2))))
	if 127 < u(Q) {
		goto cU
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(Q)
	cR = r + 1
an:
	cS = fj
	cT = cR
	cU = bO
cV:
	if 1 < cU {
		aF = cS
		r = cT
		bO = cU + -1
		goto am
	}
	bP = cS
	bQ = cT
cW:
	fo = base.I32_div_s(x-bQ, i(3))
	fp = (Z - bP) >> 1
	if fo < fp {
		goto cX
	}
	cV = fp
cY:
	if 3 <= cV {
		aF = bP
		r = bQ
		bO = cV
		goto am
	}
	bR = bP
	cW = bQ
	goto cy
ct:
	Z = k + q<<1
	goto cu
cv:
	cM = fh
	goto cw
cU:
	if !(2047 < u(Q)) {
		ir = Q&63 | 128
		*B(p.Add(a, base.MemoryEA(m, v(u(r)), 1, 1))) = b(ir)
		is = i(u(Q)>>6) | 192
		*B(p.Add(a, u(r))) = b(is)
		cR = r + 2
		goto an
	}
	if !(63487 < u((Q+8192)&65535)) {
		fk = 63
		fl = 128
		it = Q&fk | fl
		*B(p.Add(a, base.MemoryEA(m, v(u(r)), 2, 1))) = b(it)
		iu = i(u(Q)>>12) | 224
		*B(p.Add(a, u(r))) = b(iu)
		iv = i(u(Q)>>6)&fk | fl
		*B(p.Add(a, v(u(r))+1)) = b(iv)
		cR = r + 3
		goto an
	}
	fm = bO + -1
	if fm == 0 {
		bP = aF
		bQ = r
		goto cW
	}
	if Q&1024 != 0 {
		goto cZ
	}
	cN = i(*H(p.Add(a, base.MemoryEA(m, v(u(fj)), 0, 2))))
	if cN&64512 == 56320 {
		cO = 63
		cP = 128
		iw = cN&cO | cP
		*B(p.Add(a, base.MemoryEA(m, v(u(r)), 3, 1))) = b(iw)
		cQ = Q<<10 + cN + -56613888
		ix = i(u(cQ)>>18) | 240
		*B(p.Add(a, u(r))) = b(ix)
		iy = i(u(cQ)>>6)&cO | cP
		*B(p.Add(a, v(u(r))+2)) = b(iy)
		iz = i(u(cQ)>>12)&cO | cP
		*B(p.Add(a, v(u(r))+1)) = b(iz)
		fn = 4
		cS = aF + fn
		cT = r + fn
		cU = fm
		goto cV
	}
cZ:
	goto k
cX:
	cV = fo
	goto cY
ah:
	aH = d
	aI = fD
	aJ = 1
	goto q
cB:
	if 2047 < u(R) {
		goto c0
	}
	if x-d < 2 {
		fv = ad
		goto ao
	}
	iA = R&63 | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))) = b(iA)
	iB = i(u(R)>>6) | 192
	*B(p.Add(a, u(d))) = b(iB)
	fz = ad
c1:
	bc = d + 2
	aG = fz
	goto B
ap:
	bc = d + 3
	aG = fy
	goto B
c2:
	if 65535 < u(z) {
		goto c3
	}
	fw = 63
	fx = 128
	iH = z&fw | fx
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(iH)
	iI = i(u(z)>>12) | 224
	*B(p.Add(a, u(d))) = b(iI)
	iJ = i(u(z)>>6)&fw | fx
	*B(p.Add(a, v(u(d))+1)) = b(iJ)
	fy = an
	goto ap
c4:
	iF = z&63 | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))) = b(iF)
	iG = i(u(z)>>6) | 192
	*B(p.Add(a, u(d))) = b(iG)
	fz = an
	goto c1
c5:
	if x-d < 1 {
		fD = an
		goto ah
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(z)
	fA = an
	goto cC
ao:
	aH = d
	aI = fv
	aJ = 2
	goto q
c0:
	if 63487 < u((R+8192)&65535) {
		goto c6
	}
	if 3 <= x-d {
		goto c7
	}
	aH = d
	aI = ad
	aJ = 3
	goto q
c6:
	if R&1024 != 0 {
		goto C
	}
	if u(Z) <= u(ad) {
		goto C
	}
	fs = i(*H(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 2))))
	if fs&64512 != 56320 {
		goto C
	}
	an = bS + 4
	ft = R<<10 + fs
	z = ft + -56613888
	if u(z) < 128 {
		goto c5
	}
	if u(z) < 2048 {
		goto c8
	}
	if 55296 <= u(z) {
		goto c9
	}
	bT = 3
aq:
	if bT <= x-d {
		goto c2
	}
	aH = d
	aI = an
	aJ = bT
	goto q
c7:
	fq = 63
	fr = 128
	iC = R&fq | fr
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(iC)
	iD = i(u(R)>>12) | 224
	*B(p.Add(a, u(d))) = b(iD)
	iE = i(u(R)>>6)&fq | fr
	*B(p.Add(a, v(u(d))+1)) = b(iE)
	fy = ad
	goto ap
C:
	goto k
c8:
	if 2 <= x-d {
		goto c4
	}
	fv = an
	goto ao
c9:
	if !(4293910528 <= u(ft+-57728000)) {
		bT = 0
		goto aq
	}
	if u(z) < 65536 {
		goto da
	}
	fu = 4
db:
	bT = fu
	goto aq
da:
	fu = 3
	goto db
c3:
	cX = 63
	cY = 128
	iK = z&cX | cY
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))) = b(iK)
	iL = i(u(z)>>18) | 240
	*B(p.Add(a, u(d))) = b(iL)
	iM = i(u(z)>>6)&cX | cY
	*B(p.Add(a, v(u(d))+2)) = b(iM)
	iN = i(u(z)>>12)&cX | cY
	*B(p.Add(a, v(u(d))+1)) = b(iN)
	bc = d + 4
	aG = an
	goto B
cE:
	if !(2047 < u(bV)) {
		c0 = bd + 2
		goto ai
	}
	if bV&63488 != 55296 {
		c0 = bd + 3
		goto ai
	}
	if bV&1024 != 0 {
		goto ar
	}
	if u(Z) <= u(cZ) {
		goto ar
	}
	iO = i(*H(p.Add(a, base.MemoryEA(m, v(u(cZ)), 0, 2))))
	if iO&64512 == 56320 {
		fE = 4
		c1 = bU + fE
		c2 = bd + fE
		goto cF
	}
ar:
	goto k
cr:
	if !(2047 < u(bW)) {
		c4 = be + 2
		goto ag
	}
	if bW&63488 != 55296 {
		c4 = be + 3
		goto ag
	}
	if bW&1024 != 0 {
		goto dc
	}
	iP = i(*H(p.Add(a, base.MemoryEA(m, v(u(fH)), 0, 2))))
	if iP&64512 == 56320 {
		fI = 4
		c5 = c3 + fI
		c6 = be + fI
		goto cs
	}
dc:
	goto k
af:
	goto P
co:
	if bf == a9 {
		goto dd
	}
	fL = 15
de:
	aq = fL
	goto b
dd:
	fL = -124
	goto de
bb:
	ar = fM
	goto bc
bd:
	if br == 0 {
		goto df
	}
	if cF == 0 {
		goto dg
	}
	fP = Fn60297(m, af, G, ar, 1)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	fQ = 254
	if fP < fQ {
		goto dh
	}
	fR = fQ
di:
	*B(p.Add(a, base.MemoryEA(m, v(u(bJ+n)), 0, 1))) = b(fR)
dg:
	if cE == 0 {
		bg = fN
		goto O
	}
	iW = Fn60298(m, af, G, ar, 1)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	fS = ar - iW
	fT = 254
	if fS < fT {
		goto dj
	}
	fU = fT
dk:
	fX = fU
	fY = a7
	goto bf
df:
	fV = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(a7+n)), 0, 1))) = b(fV)
	fW = fV
	goto be
dh:
	fR = fP
	goto di
dj:
	fU = fS
	goto dk
ce:
	jL = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(jL+n<<2)), 0, 4))) = 0
	dx = U
	goto ad
cf:
	b0 = 1
	if bj < 0 {
		ax = b0
		goto c
	}
	if q < -1 {
		ax = b0
		goto c
	}
	f3 = 0
	if base.B2i32(k == f3)&base.B2i32(q != f3) != 0 {
		ax = b0
		goto c
	}
	f4 = 0
	if base.B2i32(V == f4)&base.B2i32(bj != f4) != 0 {
		ax = b0
		goto c
	}
	if V != 0 {
		goto dl
	}
	A = 0
dm:
	if q != -1 {
		goto dn
	}
	f5 = i(*H(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 2))))
	if f5 != 0 {
		goto do
	}
	aR = V
	aS = 0
l:
	bp = aR - V + aS
	if f2 == 0 {
		goto dp
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f2)), 0, 4))) = bp
dp:
	if bp < 0 {
		goto as
	}
	jG = *I(p.Add(a, u(bZ)))
	if 0 < jG {
		goto as
	}
	if bj <= bp {
		goto dq
	}
	gQ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(V+bp)), 0, 1))) = b(gQ)
	jH = *I(p.Add(a, u(bZ)))
	if jH == -124 {
		ax = gQ
		goto c
	}
dr:
	goto ae
c:
	*I(p.Add(a, u(bZ))) = ax
	goto dr
dl:
	A = V + bj
	goto dm
m:
	ax = 10
	goto c
f:
	gL = i(*H(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 2))))
	if gL == 0 {
		aR = h
		aS = aw
		goto l
	}
	gM = gL
	ds = av
	bo = aw
ds:
	gN = ds + 2
	cb = gM & 65535
	if 127 < u(cb) {
		goto dt
	}
	dt = bo + 1
at:
	du = gN
	dv = dt
du:
	gP = i(*H(p.Add(a, base.MemoryEA(m, v(u(du)), 0, 2))))
	if gP != 0 {
		gM = gP
		ds = du
		bo = dv
		goto ds
	}
	aR = h
	aS = dv
	goto l
dn:
	gl = 0
	gm = base.I32_div_s(A-V, i(3))
	if k != 0 {
		goto dv
	}
	ab = gl
dw:
	gn = (ab - k) >> 1
	if gm < gn {
		goto dx
	}
	db = gn
dy:
	if 3 <= db {
		goto dz
	}
	b6 = k
	dl = V
dA:
	if u(ab) <= u(b6) {
		gH = b6
		gI = dl
		goto dB
	}
	b7 = b6
	e = dl
dC:
	ae = b7 + 2
	T = i(*H(p.Add(a, base.MemoryEA(m, v(u(b7)), 0, 2))))
	if 127 < u(T) {
		goto dD
	}
	if u(A) <= u(e) {
		gJ = ae
		goto au
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(T)
	gG = ae
dE:
	bm = e + 1
	aN = gG
D:
	if u(aN) < u(ab) {
		b7 = aN
		e = bm
		goto dC
	}
	gH = aN
	gI = bm
dB:
	aO = gI
	aP = gH
	aQ = gl
s:
	if u(ab) <= u(aP) {
		aR = aO
		aS = aQ
		goto l
	}
	b9 = aP
	bn = aQ
dF:
	do = b9 + 2
	ca = i(*H(p.Add(a, base.MemoryEA(m, v(u(b9)), 0, 2))))
	if 127 < u(ca) {
		goto dG
	}
	dp = bn + 1
av:
	dq = do
	dr = dp
dH:
	if u(dq) < u(ab) {
		b9 = dq
		bn = dr
		goto dF
	}
	aR = aO
	aS = dr
	goto l
do:
	c8 = k
	h = V
	aa = f5
dI:
	as = c8 + 2
	b1 = aa & 65535
	if 127 < u(b1) {
		goto dJ
	}
	if u(h) < u(A) {
		goto dK
	}
	av = as
	aw = 1
	goto f
dL:
	aR = bk
	aS = 0
	goto l
t:
	gk = i(*H(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 2))))
	if gk != 0 {
		c8 = bl
		h = bk
		aa = gk
		goto dI
	}
	goto dL
aw:
	bk = h + 1
	bl = gj
	goto t
dJ:
	if 2047 < u(b1) {
		goto dM
	}
	f6 = 2
	if A-h < f6 {
		av = as
		aw = f6
		goto f
	}
	i3 = aa&63 | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 1, 1))) = b(i3)
	i4 = i(u(aa)>>6) | 192
	*B(p.Add(a, u(h))) = b(i4)
	gi = as
dN:
	bk = h + 2
	bl = gi
	goto t
dK:
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(aa)
	gj = as
	goto aw
dM:
	if 63487 < u((aa+8192)&65535) {
		goto dO
	}
	f7 = 3
	if A-h < f7 {
		av = as
		aw = f7
		goto f
	}
	f8 = 63
	f9 = 128
	i5 = aa&f8 | f9
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 2, 1))) = b(i5)
	i6 = i(u(aa)>>6)&f8 | f9
	*B(p.Add(a, v(u(h))+1)) = b(i6)
	i7 = i(u(aa&61440)>>12) | 224
	*B(p.Add(a, u(h))) = b(i7)
	gf = as
dP:
	bk = h + 3
	bl = gf
	goto t
dQ:
	c9 = 63
	da = 128
	jd = C&c9 | da
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 3, 1))) = b(jd)
	je = i(u(C)>>18) | 240
	*B(p.Add(a, u(h))) = b(je)
	jf = i(u(C)>>6)&c9 | da
	*B(p.Add(a, v(u(h))+2)) = b(jf)
	jg = i(u(C)>>12)&c9 | da
	*B(p.Add(a, v(u(h))+1)) = b(jg)
	bk = h + 4
	bl = at
	goto t
dR:
	gh = 1
	if A-h < gh {
		av = at
		aw = gh
		goto f
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(C)
	gj = at
	goto aw
dS:
	gg = 2
	if A-h < gg {
		av = at
		aw = gg
		goto f
	}
	jb = C&63 | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 1, 1))) = b(jb)
	jc = i(u(C)>>6) | 192
	*B(p.Add(a, u(h))) = b(jc)
	gi = at
	goto dN
dO:
	if b1&1024 != 0 {
		goto ax
	}
	ga = i(*H(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 2))))
	if ga&64512 != 56320 {
		goto ax
	}
	at = c8 + 4
	gb = b1<<10 + ga
	C = gb + -56613888
	if u(C) < 128 {
		goto dR
	}
	if u(C) < 2048 {
		goto dS
	}
	if 55296 <= u(C) {
		goto dT
	}
	b2 = 3
ay:
	if A-h < b2 {
		av = at
		aw = b2
		goto f
	}
	if 65535 < u(C) {
		goto dQ
	}
	gd = 63
	ge = 128
	i8 = C&gd | ge
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 2, 1))) = b(i8)
	i9 = i(u(C)>>12) | 224
	*B(p.Add(a, u(h))) = b(i9)
	ja = i(u(C)>>6)&gd | ge
	*B(p.Add(a, v(u(h))+1)) = b(ja)
	gf = at
	goto dP
ax:
	goto m
dT:
	if !(4293910528 <= u(gb+-57728000)) {
		b2 = 0
		goto ay
	}
	if u(C) < 65536 {
		goto dU
	}
	gc = 4
dV:
	b2 = gc
	goto ay
dU:
	gc = 3
	goto dV
dz:
	aM = k
	s = V
	b3 = db
az:
	gp = aM + 2
	S = i(*H(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 2))))
	if 127 < u(S) {
		goto dW
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(S)
	dg = s + 1
aA:
	dh = gp
	di = dg
	dj = b3
dX:
	if 1 < dj {
		aM = dh
		s = di
		b3 = dj + -1
		goto az
	}
	b4 = dh
	b5 = di
dY:
	gu = base.I32_div_s(A-b5, i(3))
	gv = (ab - b4) >> 1
	if gu < gv {
		goto dZ
	}
	dk = gv
d0:
	if 3 <= dk {
		aM = b4
		s = b5
		b3 = dk
		goto az
	}
	b6 = b4
	dl = b5
	goto dA
dv:
	ab = k + q<<1
	goto dw
dx:
	db = gm
	goto dy
dW:
	if !(2047 < u(S)) {
		jh = S&63 | 128
		*B(p.Add(a, base.MemoryEA(m, v(u(s)), 1, 1))) = b(jh)
		ji = i(u(S)>>6) | 192
		*B(p.Add(a, u(s))) = b(ji)
		dg = s + 2
		goto aA
	}
	if !(63487 < u((S+8192)&65535)) {
		gq = 63
		gr = 128
		jj = S&gq | gr
		*B(p.Add(a, base.MemoryEA(m, v(u(s)), 2, 1))) = b(jj)
		jk = i(u(S)>>12) | 224
		*B(p.Add(a, u(s))) = b(jk)
		jl = i(u(S)>>6)&gq | gr
		*B(p.Add(a, v(u(s))+1)) = b(jl)
		dg = s + 3
		goto aA
	}
	gs = b3 + -1
	if gs == 0 {
		b4 = aM
		b5 = s
		goto dY
	}
	if S&1024 != 0 {
		goto d1
	}
	dc = i(*H(p.Add(a, base.MemoryEA(m, v(u(gp)), 0, 2))))
	if dc&64512 == 56320 {
		dd = 63
		de = 128
		jm = dc&dd | de
		*B(p.Add(a, base.MemoryEA(m, v(u(s)), 3, 1))) = b(jm)
		df = S<<10 + dc + -56613888
		jn = i(u(df)>>18) | 240
		*B(p.Add(a, u(s))) = b(jn)
		jo = i(u(df)>>6)&dd | de
		*B(p.Add(a, v(u(s))+2)) = b(jo)
		jp = i(u(df)>>12)&dd | de
		*B(p.Add(a, v(u(s))+1)) = b(jp)
		gt = 4
		dh = aM + gt
		di = s + gt
		dj = gs
		goto dX
	}
d1:
	goto m
dZ:
	dk = gu
	goto d0
au:
	aO = e
	aP = gJ
	aQ = 1
	goto s
dD:
	if 2047 < u(T) {
		goto d2
	}
	if A-e < 2 {
		gB = ae
		goto aB
	}
	jq = T&63 | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))) = b(jq)
	jr = i(u(T)>>6) | 192
	*B(p.Add(a, u(e))) = b(jr)
	gF = ae
d3:
	bm = e + 2
	aN = gF
	goto D
aC:
	bm = e + 3
	aN = gE
	goto D
d4:
	if 65535 < u(D) {
		goto d5
	}
	gC = 63
	gD = 128
	jx = D&gC | gD
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))) = b(jx)
	jy = i(u(D)>>12) | 224
	*B(p.Add(a, u(e))) = b(jy)
	jz = i(u(D)>>6)&gC | gD
	*B(p.Add(a, v(u(e))+1)) = b(jz)
	gE = au
	goto aC
d6:
	jv = D&63 | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))) = b(jv)
	jw = i(u(D)>>6) | 192
	*B(p.Add(a, u(e))) = b(jw)
	gF = au
	goto d3
d7:
	if A-e < 1 {
		gJ = au
		goto au
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(D)
	gG = au
	goto dE
aB:
	aO = e
	aP = gB
	aQ = 2
	goto s
d2:
	if 63487 < u((T+8192)&65535) {
		goto d8
	}
	if 3 <= A-e {
		goto d9
	}
	aO = e
	aP = ae
	aQ = 3
	goto s
d8:
	if T&1024 != 0 {
		goto E
	}
	if u(ab) <= u(ae) {
		goto E
	}
	gy = i(*H(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 2))))
	if gy&64512 != 56320 {
		goto E
	}
	au = b7 + 4
	gz = T<<10 + gy
	D = gz + -56613888
	if u(D) < 128 {
		goto d7
	}
	if u(D) < 2048 {
		goto ea
	}
	if 55296 <= u(D) {
		goto eb
	}
	b8 = 3
aD:
	if b8 <= A-e {
		goto d4
	}
	aO = e
	aP = au
	aQ = b8
	goto s
d9:
	gw = 63
	gx = 128
	js = T&gw | gx
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))) = b(js)
	jt = i(u(T)>>12) | 224
	*B(p.Add(a, u(e))) = b(jt)
	ju = i(u(T)>>6)&gw | gx
	*B(p.Add(a, v(u(e))+1)) = b(ju)
	gE = ae
	goto aC
E:
	goto m
ea:
	if 2 <= A-e {
		goto d6
	}
	gB = au
	goto aB
eb:
	if !(4293910528 <= u(gz+-57728000)) {
		b8 = 0
		goto aD
	}
	if u(D) < 65536 {
		goto ec
	}
	gA = 4
ed:
	b8 = gA
	goto aD
ec:
	gA = 3
	goto ed
d5:
	dm = 63
	dn = 128
	jA = D&dm | dn
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))) = b(jA)
	jB = i(u(D)>>18) | 240
	*B(p.Add(a, u(e))) = b(jB)
	jC = i(u(D)>>6)&dm | dn
	*B(p.Add(a, v(u(e))+2)) = b(jC)
	jD = i(u(D)>>12)&dm | dn
	*B(p.Add(a, v(u(e))+1)) = b(jD)
	bm = e + 4
	aN = au
	goto D
dG:
	if !(2047 < u(ca)) {
		dp = bn + 2
		goto av
	}
	if ca&63488 != 55296 {
		dp = bn + 3
		goto av
	}
	if ca&1024 != 0 {
		goto aE
	}
	if u(ab) <= u(do) {
		goto aE
	}
	jE = i(*H(p.Add(a, base.MemoryEA(m, v(u(do)), 0, 2))))
	if jE&64512 == 56320 {
		gK = 4
		dq = b9 + gK
		dr = bn + gK
		goto dH
	}
aE:
	goto m
dt:
	if !(2047 < u(cb)) {
		dt = bo + 2
		goto at
	}
	if cb&63488 != 55296 {
		dt = bo + 3
		goto at
	}
	if cb&1024 != 0 {
		goto ee
	}
	jF = i(*H(p.Add(a, base.MemoryEA(m, v(u(gN)), 0, 2))))
	if jF&64512 == 56320 {
		gO = 4
		du = ds + gO
		dv = bo + gO
		goto du
	}
ee:
	goto m
as:
	goto ae
dq:
	if bp == bj {
		goto ef
	}
	gR = 15
eg:
	ax = gR
	goto c
ef:
	gR = -124
	goto eg
cg:
	dw = gS
	goto ch
}
func Fn60329(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bJ, d, aT, bK, aU, U, ao, bL, ap, bM, C, x, aq, ar, aV, bN i
	var bO, bP, bQ, as, bR, bS, V, bT, bU, W, aW, at, bV, au, bW, D i
	var av, aw, aX, bX, bY, aY, aZ, bZ, b0, a0, b1, b2, a1, a2, a3, X i
	var b3, ax, E, a4, b4, a5, b5, b6, b7, b8, b9, Y, ca, cb, Z, ay i
	var cc, cd, aa, az, F, c, h, e, aA, ce, ab, cf, y, a6, G, cg i
	var aB, a7, a8, ch, ci, cj, K, a9, aC, ck, L, cl, g, ac, cm, cn i
	var ba, N, aD, bb, O, ad, co, cp, bc, bd, be, bf, cq, aE, ae, aF i
	var aG, bg, cr, cs, bh, bi, ct, cu, bj, cv, cw, bk, cx, bl, cy, bm i
	var cz, aH, q, f, P, cA, cB, Q, bn, aI, cC, aJ, cD, r, bo, aK i
	var af, bp, R, s, cE, aL, ag, aM, aN, bq, cF, cG, br, bs, cH, cI i
	var bt, cJ, cK, t, w, bu, bv, ah, bw, bx, by, aO, z, cL, aP, bz i
	var cM, cN, cO, cP, S, cQ, cR, bA, bB, bC, bD, bE, cS, cT, cU, ai i
	var bF, bG, aQ, T, aR, bH, aj, cV, cW, cX, cY, cZ, c0, c1, aS, ak i
	var al, am, A, c2, c3, c4, l, an, c5, bI, c6, c7, c8, n, o i
	var c9 j
	_, _ = cE, c3
	bJ = m.G0
	d = bJ - 32
	m.G0 = d
	if l3 != 0 {
		goto A
	}
	aT = l0 + 4
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 4, 4)))
	U = l2
	ao = 0
B:
	bL = *I(p.Add(a, v(u(l0))+156))
	ap = Fn60263(m, bL, l1+ao<<1, U, 0)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if U == ap {
		n = l2
		o = d
		goto b
	}
	C = ap + ao
	x = l1 + C<<1
	aq = i(*H(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 2))))
	ar = U - ap
	if ar < 2 {
		goto i
	}
	if aq&64512 != 55296 {
		goto i
	}
	aV = i(*H(p.Add(a, base.MemoryEA(m, v(u(x)), 2, 2))))
	if aV&64512 != 56320 {
		goto i
	}
	bN = Fn60258(m, aT, aq<<10+aV+-56613888)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN != 0 {
		goto c
	}
	as = -2
C:
	if aU < 1 {
		goto D
	}
	bR = *I(p.Add(a, v(u(l0))+160))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	V = 0
E:
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(bS+V)), 0, 1))))
	if bT == 255 {
		goto g
	}
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 12, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(bU+V<<2)), 0, 4)))
	aW = i(*H(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 2))))
	at = base.I32_extend16_s(aW)
	if aW&17 != 0 {
		au = 0
		goto r
	}
	if at&2 == 0 {
		goto F
	}
	au = W + 6
r:
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 4)))
	if at < 0 {
		goto G
	}
	D = at >> 5
H:
	if ar < D {
		goto g
	}
	av = au
	aw = x
	aX = D + 1
I:
	bX = i(*H(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 2))))
	bY = i(*H(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 2))))
	if bX != bY {
		goto g
	}
	aY = 2
	aZ = aX + -1
	if 1 < aZ {
		av = av + aY
		aw = aw + aY
		aX = aZ
		goto I
	}
	if C < 1 {
		goto s
	}
	bZ = i(*H(p.Add(a, base.MemoryEA(m, v(u(x+-2)), 0, 2))))
	if bZ&64512 != 55296 {
		goto s
	}
	b0 = i(*H(p.Add(a, u(x))))
	if b0&64512 == 56320 {
		goto g
	}
s:
	if l2-C <= D {
		goto c
	}
	a0 = x + D<<1
	b1 = i(*H(p.Add(a, base.MemoryEA(m, v(u(a0+-2)), 0, 2))))
	if b1&64512 != 55296 {
		goto c
	}
	b2 = i(*H(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 2))))
	if b2&64512 != 56320 {
		goto c
	}
g:
	a1 = V + 1
	if a1 != aU {
		V = a1
		goto E
	}
D:
	a2 = as + ar
	if a2 != 0 {
		U = a2
		ao = C - as
		goto B
	}
	n = l2
	o = d
b:
	m.G0 = o + 32
	return n
c:
	n = C
	o = d
	goto b
A:
	a3 = l0 + 4
	X = Fn60263(m, a3, l1, l2, 1)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if l2 == X {
		n = l2
		o = d
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 0
	*J(p.Add(a, v(u(d))+4)) = 0
	ax = d + 16
	*I(p.Add(a, u(d))) = ax
	if l3 != 1 {
		goto t
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 4)))
	if 16 < E {
		goto J
	}
	a4 = 16
	*I(p.Add(a, v(u(d))+4)) = a4
	Z = a4
	ay = ax
u:
	if Z == 0 {
		goto t
	}
	base.MemoryFill(m, ay, i(0), Z)
t:
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(cc)), 4, 4)))
	aa = l0
	az = l1
	F = l2
	c = d
	h = X
	e = l2 - X
	aA = a3
	ce = ax
	ab = cd
	cf = base.B2i32(l3 == 1)
	y = X
K:
	if cf != 0 {
		goto L
	}
	if 1 <= ab {
		goto M
	}
	a6 = 0
	bv = a6
	ah = a6
N:
	if ah != 0 {
		goto O
	}
	if bv == 0 {
		goto j
	}
O:
	bw = 0
	bx = e - ah
	if bx == bw {
		l = F
		goto d
	}
	ak = ah
	al = bx
	am = bw
k:
	h = ak + h
	e = al
	y = am
	goto K
a:
	return 0
i:
	bP = Fn60258(m, aT, aq)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bP != 0 {
		goto c
	}
	as = -1
	goto C
F:
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 4)))
	au = bV
	goto r
G:
	D = bW
	goto H
d:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if an == ce {
		n = l
		o = c
		goto b
	}
	if an == 11206224 {
		n = l
		o = c
		goto b
	}
	c5 = 0
	bI = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if bI == c5 {
		goto P
	}
	c6 = *I(p.Add(a, k[64]))
	m.T0[bI].(func(*base.Module, i, i))(m, c6, an)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto Q
	}
	n = l
	o = c
	goto b
e:
	c2 = i(m.ExcTag)
	c9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = A
	c3 = Fn60331(m, A)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	{
		m.ExcTag = u(c2)
		m.ExcVals[0] = v(c9)
		m.ExcPending = 1
	}
	goto a
J:
	b4 = 0
	a5 = *I(p.Add(a, base.MemoryEA(m, 0, 18525556, 4)))
	if a5 == b4 {
		goto R
	}
	b5 = *I(p.Add(a, base.MemoryEA(m, 0, 18525560, 4)))
	b6 = m.T0[a5].(func(*base.Module, i, i) i)(m, b5, E)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		A = d
		goto e
	}
	Y = b6
S:
	if Y != 0 {
		goto T
	}
	ca = *I(p.Add(a, u(d)))
	cb = *I(p.Add(a, v(u(d))+4))
	Z = cb
	ay = ca
	goto u
R:
	b8 = Fn9055(m, E)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		A = d
		goto e
	}
	Y = b8
	goto S
T:
	*I(p.Add(a, v(u(d))+4)) = E
	*I(p.Add(a, u(d))) = Y
	Z = E
	ay = Y
	goto u
j:
	by = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if y != 0 {
		goto U
	}
	if h != 0 {
		goto V
	}
U:
	if by != 0 {
		goto l
	}
	l = h
	goto d
M:
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 168, 4)))
	bm = *I(p.Add(a, v(u(aa))+160))
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 4, 4)))
	aH = 0
	q = aH
	f = aH
	P = aH
W:
	if cz <= P {
		Q = 0
		goto X
	}
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 12, 4)))
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(cA+P<<2)), 0, 4)))
	Q = cB
X:
	bn = i(*H(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 2))))
	aI = base.I32_extend16_s(bn)
	if bn&17 != 0 {
		aJ = 0
		goto v
	}
	if aI&2 == 0 {
		goto Y
	}
	aJ = Q + 6
v:
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	if aI < 0 {
		goto Z
	}
	r = aI >> 5
aa:
	if r == 0 {
		t = q
		w = f
		goto f
	}
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(cy+P)), 0, 1))))
	if 253 < u(bo) {
		goto ab
	}
	aK = bo
ac:
	if aK < y {
		goto ad
	}
	af = y
ae:
	bp = r - af
	if e < bp {
		t = q
		w = f
		goto f
	}
	if af < f {
		t = q
		w = f
		goto f
	}
	R = bp
	s = af
af:
	cE = base.B2i32(f < s)
	if f < s {
		goto ag
	}
	if R <= q {
		goto m
	}
ag:
	aL = h - s
	ag = az + aL<<1
	aM = ag
	aN = aJ
	bq = r + 1
ah:
	cF = i(*H(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 2))))
	cG = i(*H(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 2))))
	if cF != cG {
		goto m
	}
	br = 2
	bs = bq + -1
	if 1 < bs {
		aM = aM + br
		aN = aN + br
		bq = bs
		goto ah
	}
	if aL < 1 {
		goto w
	}
	cH = i(*H(p.Add(a, base.MemoryEA(m, v(u(ag+-2)), 0, 2))))
	if cH&64512 != 55296 {
		goto w
	}
	cI = i(*H(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 2))))
	if cI&64512 == 56320 {
		goto m
	}
w:
	if F-aL <= r {
		goto n
	}
	bt = ag + r<<1
	cJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(bt+-2)), 0, 2))))
	if cJ&64512 != 55296 {
		goto n
	}
	cK = i(*H(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 2))))
	if cK&64512 != 56320 {
		goto n
	}
m:
	if e <= R {
		t = q
		w = f
		goto f
	}
	if f < s {
		R = R + 1
		s = s + -1
		goto af
	}
	t = q
	w = f
f:
	bu = P + 1
	if bu != ab {
		q = t
		f = w
		P = bu
		goto W
	}
	bv = base.B2i32(w != 0)
	ah = t
	goto N
L:
	if ab < 1 {
		goto j
	}
	G = 0
ai:
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 168, 4)))
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(cg+G)), 0, 1))))
	if aB == 255 {
		goto o
	}
	a7 = 0
	a8 = *I(p.Add(a, v(u(aa))+160))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 4, 4)))
	if ch <= G {
		K = a7
		goto aj
	}
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 12, 4)))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(ci+G<<2)), 0, 4)))
	K = cj
aj:
	a9 = i(*H(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 2))))
	aC = base.I32_extend16_s(a9)
	if a9&17 != 0 {
		L = a7
		goto x
	}
	if aC&2 == 0 {
		goto ak
	}
	L = K + 6
x:
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	if aC < 0 {
		goto al
	}
	g = aC >> 5
am:
	if aB != 254 {
		N = aB
		goto p
	}
	ac = g + -1
	if g < 2 {
		N = ac
		goto p
	}
	cm = i(*H(p.Add(a, base.MemoryEA(m, v(u(L+ac<<1)), 0, 2))))
	if cm&-1024&65535 != 56320 {
		N = ac
		goto p
	}
	cn = i(*H(p.Add(a, base.MemoryEA(m, v(u(L+g<<1+-4)), 0, 2))))
	if cn&64512 == 55296 {
		goto an
	}
	ba = ac
ao:
	N = ba
p:
	if N < y {
		goto ap
	}
	aD = y
aq:
	bb = g - aD
	if e < bb {
		goto o
	}
	O = bb
	ad = aD
ar:
	co = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	bc = cp + O
	bd = *I(p.Add(a, v(u(c))+4))
	if bc < bd {
		goto as
	}
	be = bd
at:
	bf = co + (bc - be)
	cq = i(*B(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 1))))
	if cq != 0 {
		goto h
	}
	aE = h - ad
	ae = az + aE<<1
	aF = ae
	aG = L
	bg = g + 1
au:
	cr = i(*H(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 2))))
	cs = i(*H(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 2))))
	if cr != cs {
		goto h
	}
	bh = 2
	bi = bg + -1
	if 1 < bi {
		aF = aF + bh
		aG = aG + bh
		bg = bi
		goto au
	}
	if aE < 1 {
		goto y
	}
	ct = i(*H(p.Add(a, base.MemoryEA(m, v(u(ae+-2)), 0, 2))))
	if ct&64512 != 55296 {
		goto y
	}
	cu = i(*H(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 2))))
	if cu&64512 == 56320 {
		goto h
	}
y:
	if F-aE <= g {
		goto z
	}
	bj = ae + g<<1
	cv = i(*H(p.Add(a, base.MemoryEA(m, v(u(bj+-2)), 0, 2))))
	if cv&64512 != 55296 {
		goto z
	}
	cw = i(*H(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 2))))
	if cw&64512 == 56320 {
		goto h
	}
z:
	if O == e {
		l = F
		goto d
	}
	bk = 1
	*B(p.Add(a, u(bf))) = b(bk)
	cx = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+8)) = cx + bk
h:
	if ad == 0 {
		goto o
	}
	if O != e {
		O = O + 1
		ad = ad + -1
		goto ar
	}
o:
	bl = G + 1
	if bl != ab {
		G = bl
		goto ai
	}
	goto j
ak:
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 4)))
	L = ck
	goto x
al:
	g = cl
	goto am
an:
	ba = g + -2
	goto ao
ap:
	aD = N
	goto aq
as:
	be = 0
	goto at
Y:
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 16, 4)))
	aJ = cC
	goto v
Z:
	r = cD
	goto aa
ab:
	aK = r
	goto ac
ad:
	af = aK
	goto ae
n:
	t = R
	w = s
	goto f
l:
	ai = *I(p.Add(a, u(c)))
	bF = *I(p.Add(a, v(u(c))+4))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	aQ = bG
av:
	T = aQ + 1
	if T < bF {
		goto aw
	}
	aR = -1
ax:
	bH = 1
	aj = aR + bH
	cV = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai+aR+bH)), 0, 1))))
	if cV == 0 {
		aR = aj
		goto ax
	}
	cW = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ai+aj)), 0, 1))) = b(cW)
	*I(p.Add(a, v(u(c))+12)) = aj
	cX = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+8)) = cX + -1
	aS = bF - bG + aj
ay:
	ak = aS
	al = e - aS
	am = 0
	goto k
V:
	aO = az + h<<1
	if by != 0 {
		goto az
	}
	z = Fn60263(m, aA, aO, e, 1)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		A = c
		goto e
	}
	if e == z {
		goto aA
	}
	if z != 0 {
		goto aB
	}
aA:
	l = z + h
	goto d
az:
	aP = i(*H(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 2))))
	if e < 2 {
		goto q
	}
	if aP&64512 != 55296 {
		goto q
	}
	bz = i(*H(p.Add(a, base.MemoryEA(m, v(u(aO)), 2, 2))))
	if bz&64512 != 56320 {
		goto q
	}
	cM = Fn60258(m, aA, aP<<10+bz+-56613888)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		A = c
		goto e
	}
	if cM == 0 {
		goto l
	}
	S = 2
aC:
	if e == S {
		l = F
		goto d
	}
	cQ = *I(p.Add(a, u(c)))
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	bA = cR + S
	bB = *I(p.Add(a, v(u(c))+4))
	if bA < bB {
		goto aD
	}
	bC = bB
aE:
	bD = bA - bC
	bE = cQ + bD
	cS = i(*B(p.Add(a, base.MemoryEA(m, v(u(bE)), 0, 1))))
	if cS == 0 {
		goto aF
	}
	cT = 0
	*B(p.Add(a, u(bE))) = b(cT)
	cU = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+8)) = cU + -1
aF:
	*I(p.Add(a, v(u(c))+12)) = bD
	ak = S
	al = e - S
	am = 0
	goto k
aB:
	ak = z
	al = e - z
	am = z
	goto k
q:
	cO = Fn60258(m, aA, aP)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		A = c
		goto e
	}
	if cO == 0 {
		goto l
	}
	S = 1
	goto aC
aD:
	bC = 0
	goto aE
aG:
	cZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ai+T)), 0, 1))) = b(cZ)
	c0 = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, v(u(c))+12)) = T
	c1 = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+8)) = c1 + -1
	aS = T - c0
	goto ay
aw:
	cY = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai+aQ+1)), 0, 1))))
	if cY == 0 {
		aQ = T
		goto av
	}
	goto aG
P:
	Fn9058(m, an)
	a = m.M
	n = l
	o = c
	goto b
Q:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn60332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bH, c, aH, bI, aI, aJ, aK, bJ, l, bK, ac, aL, ad, aM, bL, bM i
	var bN, bO, aN, bP, bQ, R, bR, bS, S, aO, ae, bT, af, bU, z, aP i
	var ag, ah, ai, aj, aQ, bV, bW, aR, aS, bX, bY, bZ, b0, aT, aU, T i
	var ak, b1, al, A, aV, b2, aW, b3, b4, b5, b6, b7, U, b8, b9, V i
	var am, ca, cb, C, cc, aX, aY, f, d, aZ, D, an, a0, a1, cd, ce i
	var cf, E, a2, ao, cg, F, ch, n, a3, ci, cj, a4, ap, aq, ar, a5 i
	var t, as, a6, ck, a7, a8, a9, ba, cl, at, W, au, av, bb, cm, cn i
	var bc, bd, co, cp, be, cq, cr, bf, cs, bg, bh, ct, aw, G, e, o i
	var cu, cv, K, bi, ax, cw, ay, cx, q, bj, az, X, bk, w, x, cy i
	var aA, Y, aB, aC, bl, cz, cA, bm, bn, cB, cC, bo, cD, cE, r, s i
	var bp, bq, aD, br, bs, bt, L, cF, bu, bv, aE, bw, cG, cH, cI, cJ i
	var Z, cK, cL, bx, by, bz, bA, bB, cM, cN, cO, aa, bC, bD, aF, N i
	var aG, bE, ab, cP, cQ, cR, cS, cT, cU, cV, bF, cW, cX, cY, O, cZ i
	var y, P, Q, c0, bG, c1, c2, c3, g, h i
	var c4 j
	_, _ = cy, cX
	bH = m.G0
	c = bH - 32
	m.G0 = c
	if l3 != 0 {
		goto A
	}
	aH = l0 + 4
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 4, 4)))
	aJ = 0
	aK = l2
B:
	bJ = *I(p.Add(a, v(u(l0))+156))
	l = Fn60296(m, bJ, l1, aK, 0)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if l == 0 {
		g = c
		h = aJ
		goto b
	}
	ac = l1 + l<<1
	aL = ac + -2
	ad = i(*H(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 2))))
	if l < 2 {
		goto k
	}
	if ad&64512 != 56320 {
		goto k
	}
	aM = i(*H(p.Add(a, base.MemoryEA(m, v(u(ac+-4)), 0, 2))))
	if aM&64512 != 55296 {
		goto k
	}
	bL = Fn60258(m, aH, ad+aM<<10+-56613888)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL != 0 {
		goto c
	}
	aN = -2
C:
	if aI < 1 {
		goto D
	}
	bP = *I(p.Add(a, v(u(l0))+160))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	R = 0
E:
	bR = i(*B(p.Add(a, base.MemoryEA(m, v(u(bQ+R)), 0, 1))))
	if bR == 255 {
		goto g
	}
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 12, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(bS+R<<2)), 0, 4)))
	aO = i(*H(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 2))))
	ae = base.I32_extend16_s(aO)
	if aO&17 != 0 {
		af = 0
		goto q
	}
	if ae&2 == 0 {
		goto F
	}
	af = S + 6
q:
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	if ae < 0 {
		goto G
	}
	z = ae >> 5
H:
	if l < z {
		goto g
	}
	aP = 1
	ag = l - z
	ah = l1 + ag<<(uint(aP)%32)
	ai = af
	aj = ah
	aQ = z + aP
I:
	bV = i(*H(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 2))))
	bW = i(*H(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 2))))
	if bV != bW {
		goto g
	}
	aR = 2
	aS = aQ + -1
	if 1 < aS {
		ai = ai + aR
		aj = aj + aR
		aQ = aS
		goto I
	}
	if ag < 1 {
		goto r
	}
	bX = i(*H(p.Add(a, base.MemoryEA(m, v(u(ah+-2)), 0, 2))))
	if bX&64512 != 55296 {
		goto r
	}
	bY = i(*H(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 2))))
	if bY&64512 == 56320 {
		goto g
	}
r:
	if l2-ag <= z {
		goto c
	}
	bZ = i(*H(p.Add(a, u(aL))))
	if bZ&64512 != 55296 {
		goto c
	}
	b0 = i(*H(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 2))))
	if b0&64512 != 56320 {
		goto c
	}
g:
	aT = R + 1
	if aT != aI {
		R = aT
		goto E
	}
D:
	aU = aN + l
	if aU != 0 {
		aK = aU
		goto B
	}
	g = c
	h = aJ
b:
	m.G0 = g + 32
	return h
c:
	g = c
	h = l
	goto b
A:
	T = l0 + 4
	ak = Fn60296(m, T, l1, l2, 1)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if ak != 0 {
		goto J
	}
	g = c
	h = 0
	goto b
a:
	return 0
k:
	bN = Fn60258(m, aH, ad)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN != 0 {
		goto c
	}
	aN = -1
	goto C
F:
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 16, 4)))
	af = bT
	goto q
G:
	z = bU
	goto H
J:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 0
	*J(p.Add(a, v(u(c))+4)) = 0
	al = c + 16
	*I(p.Add(a, u(c))) = al
	if l3 != 1 {
		goto s
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 4)))
	if 16 < A {
		goto K
	}
	aV = 16
	*I(p.Add(a, v(u(c))+4)) = aV
	V = aV
	am = al
t:
	if V == 0 {
		goto s
	}
	base.MemoryFill(m, am, i(0), V)
s:
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	cb = *I(p.Add(a, v(u(l0))+160))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(cb)), 4, 4)))
	cc = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 1))))
	if cc != 0 {
		goto L
	}
	aX = 0
M:
	aY = ca + aX
	f = l2 - ak
	d = ak
h:
	if l3 == 1 {
		goto N
	}
	if 1 <= C {
		goto O
	}
	aZ = 0
	bq = aZ
	aD = aZ
P:
	if aD != 0 {
		goto Q
	}
	if bq == 0 {
		goto l
	}
Q:
	br = 0
	bs = d - aD
	if bs != 0 {
		f = br
		d = bs
		goto h
	}
	O = br
i:
	cZ = *I(p.Add(a, u(c)))
	y = c
	P = O
	Q = cZ
R:
	if Q == al {
		g = y
		h = P
		goto b
	}
	if Q == 11206224 {
		g = y
		h = P
		goto b
	}
	c0 = 0
	bG = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if bG == c0 {
		goto S
	}
	c1 = *I(p.Add(a, k[64]))
	m.T0[bG].(func(*base.Module, i, i))(m, c1, Q)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto T
	}
	g = y
	h = P
	goto b
d:
	cW = i(m.ExcTag)
	c4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cX = Fn60331(m, c)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	{
		m.ExcTag = u(cW)
		m.ExcVals[0] = v(c4)
		m.ExcPending = 1
	}
	goto a
K:
	b2 = 0
	aW = *I(p.Add(a, base.MemoryEA(m, 0, 18525556, 4)))
	if aW == b2 {
		goto U
	}
	b3 = *I(p.Add(a, base.MemoryEA(m, 0, 18525560, 4)))
	b4 = m.T0[aW].(func(*base.Module, i, i) i)(m, b3, A)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto d
	}
	U = b4
V:
	if U != 0 {
		goto W
	}
	b8 = *I(p.Add(a, u(c)))
	b9 = *I(p.Add(a, v(u(c))+4))
	V = b9
	am = b8
	goto t
U:
	b6 = Fn9055(m, A)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto d
	}
	U = b6
	goto V
W:
	*I(p.Add(a, v(u(c))+4)) = A
	*I(p.Add(a, u(c))) = U
	V = A
	am = U
	goto t
L:
	aX = C
	goto M
l:
	bt = *I(p.Add(a, v(u(c))+8))
	if f != 0 {
		goto X
	}
	if d != l2 {
		goto Y
	}
X:
	if bt != 0 {
		goto m
	}
	O = d
	goto i
O:
	bh = *I(p.Add(a, v(u(l0))+160))
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 4, 4)))
	aw = 0
	G = aw
	e = aw
	o = aw
Z:
	if ct <= G {
		K = 0
		goto aa
	}
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 12, 4)))
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(cu+G<<2)), 0, 4)))
	K = cv
aa:
	bi = i(*H(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 2))))
	ax = base.I32_extend16_s(bi)
	if bi&17 != 0 {
		ay = 0
		goto u
	}
	if ax&2 == 0 {
		goto ab
	}
	ay = K + 6
u:
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	if ax < 0 {
		goto ac
	}
	q = ax >> 5
ad:
	if q == 0 {
		r = e
		s = o
		goto e
	}
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(aY+G)), 0, 1))))
	if 253 < u(bj) {
		goto ae
	}
	az = bj
af:
	if az < f {
		goto ag
	}
	X = f
ah:
	bk = q - X
	if d < bk {
		r = e
		s = o
		goto e
	}
	if X < e {
		r = e
		s = o
		goto e
	}
	w = bk
	x = X
ai:
	cy = base.B2i32(e < x)
	if e < x {
		goto aj
	}
	if w <= o {
		goto n
	}
aj:
	aA = d - w
	Y = l1 + aA<<1
	aB = Y
	aC = ay
	bl = q + 1
ak:
	cz = i(*H(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 2))))
	cA = i(*H(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 2))))
	if cz != cA {
		goto n
	}
	bm = 2
	bn = bl + -1
	if 1 < bn {
		aB = aB + bm
		aC = aC + bm
		bl = bn
		goto ak
	}
	if aA < 1 {
		goto v
	}
	cB = i(*H(p.Add(a, base.MemoryEA(m, v(u(Y+-2)), 0, 2))))
	if cB&64512 != 55296 {
		goto v
	}
	cC = i(*H(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 2))))
	if cC&64512 == 56320 {
		goto n
	}
v:
	if l2-aA <= q {
		goto o
	}
	bo = Y + q<<1
	cD = i(*H(p.Add(a, base.MemoryEA(m, v(u(bo+-2)), 0, 2))))
	if cD&64512 != 55296 {
		goto o
	}
	cE = i(*H(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 2))))
	if cE&64512 != 56320 {
		goto o
	}
n:
	if d <= w {
		r = e
		s = o
		goto e
	}
	if e < x {
		w = w + 1
		x = x + -1
		goto ai
	}
	r = e
	s = o
e:
	bp = G + 1
	if bp != C {
		G = bp
		e = r
		o = s
		goto Z
	}
	bq = base.B2i32(r != 0)
	aD = s
	goto P
N:
	if C < 1 {
		goto l
	}
	D = 0
al:
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(aY+D)), 0, 1))))
	if an == 255 {
		goto j
	}
	a0 = 0
	a1 = *I(p.Add(a, v(u(l0))+160))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 4, 4)))
	if cd <= D {
		E = a0
		goto am
	}
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 12, 4)))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(ce+D<<2)), 0, 4)))
	E = cf
am:
	a2 = i(*H(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 2))))
	ao = base.I32_extend16_s(a2)
	if a2&17 != 0 {
		F = a0
		goto w
	}
	if ao&2 == 0 {
		goto an
	}
	F = E + 6
w:
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	if ao < 0 {
		goto ao
	}
	n = ao >> 5
ap:
	if an != 254 {
		aq = an
		goto aq
	}
	a3 = -1
	if n == 1 {
		ap = a3
		goto x
	}
	ci = i(*H(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 2))))
	if ci&-1024&65535 != 55296 {
		ap = a3
		goto x
	}
	cj = i(*H(p.Add(a, base.MemoryEA(m, v(u(F)), 2, 2))))
	if cj&64512 == 56320 {
		goto ar
	}
	a4 = -1
as:
	ap = a4
x:
	aq = ap + n
aq:
	if aq < f {
		goto at
	}
	ar = f
au:
	a5 = n - ar
	if d < a5 {
		goto j
	}
	t = a5
	as = ar
av:
	a6 = *I(p.Add(a, u(c)))
	ck = *I(p.Add(a, v(u(c))+12))
	a7 = ck + t
	a8 = *I(p.Add(a, v(u(c))+4))
	if a7 < a8 {
		goto aw
	}
	a9 = a8
ax:
	ba = a6 + (a7 - a9)
	cl = i(*B(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 1))))
	if cl != 0 {
		goto f
	}
	at = d - t
	W = l1 + at<<1
	au = W
	av = F
	bb = n + 1
ay:
	cm = i(*H(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 2))))
	cn = i(*H(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 2))))
	if cm != cn {
		goto f
	}
	bc = 2
	bd = bb + -1
	if 1 < bd {
		au = au + bc
		av = av + bc
		bb = bd
		goto ay
	}
	if at < 1 {
		goto y
	}
	co = i(*H(p.Add(a, base.MemoryEA(m, v(u(W+-2)), 0, 2))))
	if co&64512 != 55296 {
		goto y
	}
	cp = i(*H(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 2))))
	if cp&64512 == 56320 {
		goto f
	}
y:
	if l2-at <= n {
		goto z
	}
	be = W + n<<1
	cq = i(*H(p.Add(a, base.MemoryEA(m, v(u(be+-2)), 0, 2))))
	if cq&64512 != 55296 {
		goto z
	}
	cr = i(*H(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 2))))
	if cr&64512 == 56320 {
		goto f
	}
z:
	if d != t {
		goto az
	}
	y = c
	P = 0
	Q = a6
	goto R
j:
	bg = D + 1
	if bg != C {
		D = bg
		goto al
	}
	goto l
an:
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 4)))
	F = cg
	goto w
ao:
	n = ch
	goto ap
ar:
	a4 = -2
	goto as
at:
	ar = aq
	goto au
f:
	if as == 0 {
		goto j
	}
	if d != t {
		t = t + 1
		as = as + -1
		goto av
	}
	goto j
aw:
	a9 = 0
	goto ax
az:
	bf = 1
	*B(p.Add(a, u(ba))) = b(bf)
	cs = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+8)) = cs + bf
	goto f
ab:
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 4)))
	ay = cw
	goto u
ac:
	q = cx
	goto ad
ae:
	az = q
	goto af
ag:
	X = az
	goto ah
o:
	r = x
	s = w
	goto e
m:
	aa = *I(p.Add(a, u(c)))
	bC = *I(p.Add(a, v(u(c))+4))
	bD = *I(p.Add(a, v(u(c))+12))
	aF = bD
aA:
	N = aF + 1
	if N < bC {
		goto aB
	}
	aG = -1
aC:
	bE = 1
	ab = aG + bE
	cP = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa+aG+bE)), 0, 1))))
	if cP == 0 {
		aG = ab
		goto aC
	}
	cQ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aa+ab)), 0, 1))) = b(cQ)
	*I(p.Add(a, v(u(c))+12)) = ab
	cR = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+8)) = cR + -1
	bF = bC - bD + ab
aD:
	f = 0
	d = d - bF
	goto h
Y:
	if bt != 0 {
		goto aE
	}
	L = Fn60296(m, T, l1, d, 1)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto d
	}
	if L == 0 {
		O = L
		goto i
	}
	bu = d - L
	if bu != 0 {
		f = bu
		d = L
		goto h
	}
	O = L
	goto i
aE:
	bv = l1 + d<<1
	aE = i(*H(p.Add(a, base.MemoryEA(m, v(u(bv+-2)), 0, 2))))
	if d < 2 {
		goto p
	}
	if aE&64512 != 56320 {
		goto p
	}
	bw = i(*H(p.Add(a, base.MemoryEA(m, v(u(bv+-4)), 0, 2))))
	if bw&64512 != 55296 {
		goto p
	}
	cG = Fn60258(m, T, aE+bw<<10+-56613888)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto d
	}
	if cG == 0 {
		goto m
	}
	Z = 2
aF:
	if d != Z {
		goto aG
	}
	O = 0
	goto i
p:
	cI = Fn60258(m, T, aE)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto d
	}
	if cI == 0 {
		goto m
	}
	Z = 1
	goto aF
aG:
	cK = *I(p.Add(a, u(c)))
	cL = *I(p.Add(a, v(u(c))+12))
	bx = cL + Z
	by = *I(p.Add(a, v(u(c))+4))
	if bx < by {
		goto aH
	}
	bz = by
aI:
	bA = bx - bz
	bB = cK + bA
	cM = i(*B(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 1))))
	if cM == 0 {
		goto aJ
	}
	cN = 0
	*B(p.Add(a, u(bB))) = b(cN)
	cO = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+8)) = cO + -1
aJ:
	*I(p.Add(a, v(u(c))+12)) = bA
	f = 0
	d = d - Z
	goto h
aH:
	bz = 0
	goto aI
aK:
	cT = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aa+N)), 0, 1))) = b(cT)
	cU = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, v(u(c))+12)) = N
	cV = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+8)) = cV + -1
	bF = N - cU
	goto aD
aB:
	cS = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa+aF+1)), 0, 1))))
	if cS == 0 {
		aF = N
		goto aA
	}
	goto aK
S:
	Fn9058(m, Q)
	a = m.M
	g = y
	h = P
	goto b
T:
	m.ExcPending = 0
	m.G0 = y
	Fn8954(m)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn60333(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bW, d, bX, bY, aq, bZ, a6, Z, ar, b0, as, b1, at, a7, au, av i
	var b2, b3, b4, aw, aa, ab, b5, a8, ax, ay, a9, b6, b7, az, ba, bb i
	var bc, bd, ac, b8, aA, L, be, b9, bf, ca, cb, cc, cd, ce, ad, cf i
	var cg, ae, aB, ch, ci, bg, cj, bh, z, n, A, N, c, h, E, r i
	var e, F, O, G, bi, bj, o, af, ck, s, aC, f, cl, aD, aE, ag i
	var t, bk, bl, cm, aF, H, bm, bn, cn, bo, bp, co, ah, g, ai, aG i
	var bq, P, Q, cp, cq, cr, br, bs, bt, bu, cs, aH, aI, bv, ct, cu i
	var aJ, bw, bx, cv, by, bz, cw, aK, C, aj, q, ak, R, bA, aL, al i
	var bB, D, T, cx, aM, aN, bC, cy, cz, aO, bD, U, V, aP, bE, aQ i
	var bF, am, bG, bH, bI, bJ, bK, K, cA, W, cB, cC, cD, bL, bM, bN i
	var bO, bP, cE, cF, cG, an, bQ, bR, aR, X, aS, bS, ao, cH, cI, cJ i
	var cK, cL, cM, cN, aT, bT, bU, aU, aV, aW, aX, aY, aZ, a0, a1, a2 i
	var a3, a4, a5, Y, cO, cP, cQ, w, l, ap, cR, bV, cS, cT, cU, x i
	var y i
	var cV j
	_ = cP
	bW = m.G0
	d = bW - 32
	m.G0 = d
	if l3 != 0 {
		goto u
	}
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	bY = *I(p.Add(a, v(u(l0))+160))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 4, 4)))
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 1))))
	if bZ != 0 {
		goto v
	}
	a6 = 0
w:
	Z = l2
	ar = 0
x:
	b0 = *I(p.Add(a, v(u(l0))+156))
	as = Fn60297(m, b0, l1+ar, Z, 0)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto c
	}
	if Z == as {
		x = l2
		y = d
		goto b
	}
	at = as + ar
	a7 = l1 + at
	au = Z - as
	av = Fn60334(m, l0+4, a7, au)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto c
	}
	if 0 < av {
		goto m
	}
	if aq < 1 {
		goto n
	}
	b3 = *I(p.Add(a, v(u(l0))+164))
	b4 = *I(p.Add(a, v(u(l0))+172))
	aw = b4
	aa = 0
y:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(b3+aa<<2)), 0, 4)))
	if ab == 0 {
		goto e
	}
	if au < ab {
		goto e
	}
	b5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bX+a6+aa)), 0, 1))))
	a8 = 255
	if b5&a8 == a8 {
		goto e
	}
	ax = a7
	ay = aw
	a9 = ab + 1
z:
	b6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 1))))
	b7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 1))))
	if b6 != b7 {
		goto e
	}
	az = 1
	ba = a9 + -1
	if ba <= az {
		goto m
	}
	ax = ax + az
	ay = ay + az
	a9 = ba
	goto z
b:
	m.G0 = y + 32
	return x
m:
	x = at
	y = d
	goto b
u:
	bd = l0 + 4
	ac = Fn60297(m, bd, l1, l2, 1)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto c
	}
	if l2 == ac {
		x = l2
		y = d
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 0
	*J(p.Add(a, v(u(d))+4)) = 0
	aA = d + 16
	*I(p.Add(a, u(d))) = aA
	if l3 != 1 {
		goto o
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	if 16 < L {
		goto A
	}
	be = 16
	*I(p.Add(a, v(u(d))+4)) = be
	ae = be
	aB = aA
p:
	if ae == 0 {
		goto o
	}
	base.MemoryFill(m, aB, i(0), ae)
o:
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	ci = *I(p.Add(a, v(u(l0))+160))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(ci)), 4, 4)))
	cj = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 1))))
	if cj != 0 {
		goto B
	}
	bh = 0
C:
	z = l0
	n = l1
	A = l2
	N = l3
	c = d
	h = ac
	E = ac
	r = bg
	e = l2 - ac
	F = bd
	O = aA
	G = ch + bh
D:
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 172, 4)))
	if N == 1 {
		goto E
	}
	bj = 1
	if bj <= r {
		goto F
	}
	am = 0
	bG = bj
G:
	if am != 0 {
		goto H
	}
	if bG != 0 {
		goto i
	}
H:
	bH = 0
	bI = e - am
	if bI == bH {
		w = A
		l = c
		goto d
	}
	aU = z
	aV = n
	aW = A
	aX = N
	aY = c
	aZ = am
	a0 = bH
	a1 = r
	a2 = bI
	a3 = F
	a4 = O
	a5 = G
q:
	z = aU
	n = aV
	A = aW
	N = aX
	c = aY
	h = aZ + h
	E = a0
	r = a1
	e = a2
	F = a3
	O = a4
	G = a5
	goto D
v:
	a6 = aq << 1
	goto w
c:
	return 0
n:
	bc = av + au
	if bc != 0 {
		Z = bc
		ar = at - av
		goto x
	}
	x = l2
	y = d
	goto b
e:
	bb = aa + 1
	if bb != aq {
		aw = aw + ab
		aa = bb
		goto y
	}
	goto n
d:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if ap == O {
		x = w
		y = l
		goto b
	}
	if ap == 11206224 {
		x = w
		y = l
		goto b
	}
	cR = 0
	bV = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if bV == cR {
		goto I
	}
	cS = *I(p.Add(a, k[64]))
	m.T0[bV].(func(*base.Module, i, i))(m, cS, ap)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto J
	}
	x = w
	y = l
	goto b
f:
	cO = i(m.ExcTag)
	cV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = Y
	cP = Fn60331(m, Y)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto c
	}
	{
		m.ExcTag = u(cO)
		m.ExcVals[0] = v(cV)
		m.ExcPending = 1
	}
	goto c
A:
	b9 = 0
	bf = *I(p.Add(a, base.MemoryEA(m, 0, 18525556, 4)))
	if bf == b9 {
		goto K
	}
	ca = *I(p.Add(a, base.MemoryEA(m, 0, 18525560, 4)))
	cb = m.T0[bf].(func(*base.Module, i, i) i)(m, ca, L)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		Y = d
		goto f
	}
	ad = cb
L:
	if ad != 0 {
		goto M
	}
	cf = *I(p.Add(a, u(d)))
	cg = *I(p.Add(a, v(u(d))+4))
	ae = cg
	aB = cf
	goto p
K:
	cd = Fn9055(m, L)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		Y = d
		goto f
	}
	ad = cd
	goto L
M:
	*I(p.Add(a, v(u(d))+4)) = L
	*I(p.Add(a, u(d))) = ad
	ae = L
	aB = ad
	goto p
B:
	bh = bg << 1
	goto C
i:
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if E != 0 {
		goto N
	}
	if h != 0 {
		goto O
	}
N:
	if bJ != 0 {
		goto r
	}
	w = h
	l = c
	goto d
F:
	cw = *I(p.Add(a, v(u(z))+164))
	aK = 0
	C = aK
	aj = bi
	q = aK
	ak = aK
P:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(cw+ak<<2)), 0, 4)))
	if R == 0 {
		aP = C
		bE = aj
		aQ = q
		goto Q
	}
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(G+ak)), 0, 1))))
	if 253 < u(bA) {
		goto R
	}
	aL = bA
S:
	if aL < E {
		goto T
	}
	al = E
U:
	bB = R - al
	if e < bB {
		U = C
		V = q
		goto g
	}
	if al < q {
		U = C
		V = q
		goto g
	}
	D = al
	T = bB
V:
	cx = i(*S(p.Add(a, base.MemoryEA(m, v(u(n+(h-D))), 0, 1))))
	if cx < -64 {
		goto j
	}
	if q < D {
		goto W
	}
	if T <= C {
		goto j
	}
W:
	aM = n + h - D
	aN = aj
	bC = R + 1
X:
	cy = i(*B(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 1))))
	cz = i(*B(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 1))))
	if cy != cz {
		goto j
	}
	aO = 1
	bD = bC + -1
	if aO < bD {
		aM = aM + aO
		aN = aN + aO
		bC = bD
		goto X
	}
	U = T
	V = D
g:
	aP = U
	bE = aj + R
	aQ = V
Q:
	bF = ak + 1
	if bF != r {
		C = aP
		aj = bE
		q = aQ
		ak = bF
		goto P
	}
	am = aP
	bG = base.B2i32(aQ == 0)
	goto G
E:
	if r < 1 {
		goto i
	}
	o = bi
	af = 0
Y:
	ck = *I(p.Add(a, v(u(z))+164))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(ck+af<<2)), 0, 4)))
	if s == 0 {
		by = o
		goto Z
	}
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(G+af)), 0, 1))))
	if aC == 255 {
		goto k
	}
	if aC != 254 {
		ai = aC
		goto s
	}
	f = s + -1
	cl = i(*S(p.Add(a, base.MemoryEA(m, v(u(o+f)), 0, 1))))
	if -65 < cl {
		ai = f
		goto s
	}
	aD = 0
	if f <= aD {
		g = f
		goto a
	}
	aE = i(*S(p.Add(a, base.MemoryEA(m, v(u(o+f)), 0, 1))))
	if -65 < aE {
		g = f
		goto a
	}
	ag = s + -2
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+ag)), 0, 1))))
	if 50 < u((t+62)&255) {
		goto aa
	}
	if u(t) < 224 {
		ah = ag
		goto h
	}
	if 239 < u(t) {
		goto ab
	}
	bk = i(u(aE&224) >> 5)
	bl = t&15 + 1081431
ac:
	cm = i(*B(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 1))))
	if i(u(cm)>>(uint(bk)%32))&1 != 0 {
		ah = ag
		goto h
	}
	g = f
a:
	ai = g
s:
	if ai < E {
		goto ad
	}
	aG = E
ae:
	bq = s - aG
	if e < bq {
		goto k
	}
	P = aG
	Q = bq
af:
	cp = i(*S(p.Add(a, base.MemoryEA(m, v(u(n+(h-P))), 0, 1))))
	if cp < -64 {
		goto l
	}
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	br = cr + Q
	bs = *I(p.Add(a, v(u(c))+4))
	if br < bs {
		goto ag
	}
	bt = bs
ah:
	bu = cq + (br - bt)
	cs = i(*B(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 1))))
	if cs != 0 {
		goto l
	}
	aH = n + h - P
	aI = o
	bv = s + 1
ai:
	ct = i(*B(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 1))))
	cu = i(*B(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 1))))
	if ct != cu {
		goto l
	}
	aJ = 1
	bw = bv + -1
	if aJ < bw {
		aH = aH + aJ
		aI = aI + aJ
		bv = bw
		goto ai
	}
	if Q == e {
		w = A
		l = c
		goto d
	}
	bx = 1
	*B(p.Add(a, u(bu))) = b(bx)
	cv = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+8)) = cv + bx
l:
	if P == 0 {
		goto k
	}
	if Q != e {
		P = P + -1
		Q = Q + 1
		goto af
	}
k:
	by = o + s
Z:
	bz = af + 1
	if bz != r {
		o = by
		af = bz
		goto Y
	}
	goto i
h:
	g = ah
	goto a
aa:
	if ag <= aD {
		g = f
		goto a
	}
	if -65 < base.I32_extend8_s(t) {
		g = f
		goto a
	}
	aF = s + -3
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+aF)), 0, 1))))
	if 20 < u((H+32)&255) {
		goto aj
	}
	if 239 < u(H) {
		goto ak
	}
	bo = i(u(t) >> 5)
	bp = H&15 + 1081431
al:
	co = i(*B(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 1))))
	if i(u(co)>>(uint(bo)%32))&1 == 0 {
		g = f
		goto a
	}
	ah = aF
	goto h
ab:
	bk = t & 7
	bl = i(u(aE&240)>>4) + 11534732
	goto ac
ak:
	bo = H & 7
	bp = i(u(t)>>4) + 11534732
	goto al
aj:
	if aF <= aD {
		g = f
		goto a
	}
	if -65 < base.I32_extend8_s(H) {
		g = f
		goto a
	}
	bm = s + -4
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+bm)), 0, 1))))
	if 4 < u((bn+16)&255) {
		g = f
		goto a
	}
	cn = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(H)>>4))), 11534732, 1))))
	if i(u(cn)>>(uint(bn&7)%32))&1 != 0 {
		ah = bm
		goto h
	}
	g = f
	goto a
ad:
	aG = ai
	goto ae
ag:
	bt = 0
	goto ah
R:
	aL = R
	goto S
T:
	al = aL
	goto U
am:
	U = C
	V = q
	goto g
j:
	if e <= T {
		U = C
		V = q
		goto g
	}
	if q < D {
		D = D + -1
		T = T + 1
		goto V
	}
	goto am
t:
	aU = z
	aV = n
	aW = A
	aX = N
	aY = c
	aZ = bT
	a0 = 0
	a1 = r
	a2 = bU
	a3 = F
	a4 = O
	a5 = G
	goto q
r:
	an = *I(p.Add(a, u(c)))
	bQ = *I(p.Add(a, v(u(c))+4))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	aR = bR
an:
	X = aR + 1
	if X < bQ {
		goto ao
	}
	aS = -1
ap:
	bS = 1
	ao = aS + bS
	cH = i(*B(p.Add(a, base.MemoryEA(m, v(u(an+aS+bS)), 0, 1))))
	if cH == 0 {
		aS = ao
		goto ap
	}
	cI = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(an+ao)), 0, 1))) = b(cI)
	*I(p.Add(a, v(u(c))+12)) = ao
	cJ = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+8)) = cJ + -1
	aT = bQ - bR + ao
aq:
	bT = aT
	bU = e - aT
	goto t
O:
	bK = n + h
	if bJ != 0 {
		goto ar
	}
	K = Fn60297(m, F, bK, e, 1)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		Y = c
		goto f
	}
	if e == K {
		goto as
	}
	if K != 0 {
		goto at
	}
as:
	w = K + h
	l = c
	goto d
ar:
	W = Fn60334(m, F, bK, e)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		Y = c
		goto f
	}
	if W < 1 {
		goto r
	}
	if e == W {
		w = A
		l = c
		goto d
	}
	cC = *I(p.Add(a, u(c)))
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	bL = cD + W
	bM = *I(p.Add(a, v(u(c))+4))
	if bL < bM {
		goto au
	}
	bN = bM
av:
	bO = bL - bN
	bP = cC + bO
	cE = i(*B(p.Add(a, base.MemoryEA(m, v(u(bP)), 0, 1))))
	if cE == 0 {
		goto aw
	}
	cF = 0
	*B(p.Add(a, u(bP))) = b(cF)
	cG = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+8)) = cG + -1
aw:
	*I(p.Add(a, v(u(c))+12)) = bO
	bT = W
	bU = e - W
	goto t
at:
	aU = z
	aV = n
	aW = A
	aX = N
	aY = c
	aZ = K
	a0 = K
	a1 = r
	a2 = e - K
	a3 = F
	a4 = O
	a5 = G
	goto q
au:
	bN = 0
	goto av
ax:
	cL = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(an+X)), 0, 1))) = b(cL)
	cM = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, v(u(c))+12)) = X
	cN = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+8)) = cN + -1
	aT = X - cM
	goto aq
ao:
	cK = i(*B(p.Add(a, base.MemoryEA(m, v(u(an+aR+1)), 0, 1))))
	if cK == 0 {
		aR = X
		goto an
	}
	goto ax
I:
	Fn9058(m, ap)
	a = m.M
	x = w
	y = l
	goto b
J:
	m.ExcPending = 0
	m.G0 = l
	Fn8954(m)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn60335(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cl, e, a5, ax, cm, cn, ay, co, a6, a7, cp, x, cq, a8, a9, E i
	var cr, cs, az, F, ad, ae, f, ba, bb, bc, ct, bd, af, y, be, cu i
	var cv, bf, bg, cw, bh, aA, ag, cx, bi, cy, cz, aB, bj, cA, cB, aC i
	var ah, P, cC, bk, aD, bl, aE, cD, cE, aF, bm, bn, bo, bp, aG, cF i
	var aH, Q, bq, cG, br, cH, cI, cJ, cK, cL, ai, cM, cN, aI, aj, cO i
	var cP, bs, cQ, bt, aJ, n, cR, c, o, bu, ak, d, aK, G, cS, bv i
	var bw, q, al, cT, r, aL, am, R, bx, by, cU, cV, bz, bA, cW, bB i
	var cX, cY, bC, g, aM, aN, bD, aO, z, cZ, bE, c0, bF, bG, bH, bI i
	var c1, aP, bJ, aQ, c2, c3, aR, bK, bL, c4, bM, bN, c5, aS, A, an i
	var s, ao, T, bO, aT, ap, bP, U, C, c6, aU, bQ, aV, c7, c8, aW i
	var bR, V, W, aX, bS, aY, bT, bU, aZ, bV, bW, bX, X, c9, bY, bZ i
	var b0, H, da, db, a0, K, aq, ar, h, b1, b2, b3, dc, b4, as, D i
	var b5, dd, de, b6, b7, df, b8, a1, at, dg, dh, di, b9, a2, au, dj i
	var dk, ca, cb, cc, cd, ce, dl, dm, dn, l, av, cf, cg, a3, Y, a4 i
	var ch, aw, do, dp, dq, dr, ds, dt, du, ci, L, dv, dw, dx, N, Z i
	var aa, dy, O, ab, ac, cj, dz, ck, dA, dB, dC, t, w i
	var dD j
	_ = dw
	cl = m.G0
	e = cl - 48
	m.G0 = e
	if l3 != 0 {
		goto z
	}
	a5 = l0 + 4
	ax = 0
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	cn = *I(p.Add(a, v(u(l0))+160))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(cn)), 4, 4)))
	co = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 1))))
	if co != 0 {
		goto A
	}
	a6 = ax
B:
	a7 = l2
C:
	cp = *I(p.Add(a, v(u(l0))+156))
	x = Fn60298(m, cp, l1, a7, 0)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto d
	}
	if x == 0 {
		t = e
		w = ax
		goto e
	}
	a8 = x + -1
	a9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1+a8)), 0, 1))))
	E = a9 & 255
	if a9 < 0 {
		goto D
	}
	cr = Fn60258(m, a5, E)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto d
	}
	if cr != 0 {
		goto t
	}
	bj = -1
E:
	if ay < 1 {
		goto u
	}
	cA = *I(p.Add(a, v(u(l0))+164))
	cB = *I(p.Add(a, v(u(l0))+172))
	aC = cB
	ah = 0
F:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(cA+ah<<2)), 0, 4)))
	if P == 0 {
		goto g
	}
	if x < P {
		goto g
	}
	cC = i(*B(p.Add(a, base.MemoryEA(m, v(u(cm+a6+ah)), 0, 1))))
	bk = 255
	if cC&bk == bk {
		goto g
	}
	aD = l1 + x - P
	bl = P + 1
	aE = aC
G:
	cD = i(*B(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 1))))
	cE = i(*B(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 1))))
	if cD != cE {
		goto g
	}
	aF = 1
	bm = bl + -1
	if aF < bm {
		aD = aD + aF
		bl = bm
		aE = aE + aF
		goto G
	}
t:
	t = e
	w = x
e:
	m.G0 = t + 48
	return w
z:
	bp = l0 + 4
	aG = Fn60298(m, bp, l1, l2, 1)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto d
	}
	if aG != 0 {
		goto H
	}
	t = e
	w = 0
	goto e
A:
	a6 = ay * 3
	goto B
d:
	return 0
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = a8
	az = 0
	F = e + 12
	if E&192 != 128 {
		goto a
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if ad <= az {
		goto a
	}
	ae = ad + -1
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+ae)), 0, 1))))
	if 50 < u((f+62)&255) {
		goto I
	}
	if 223 < u(f) {
		goto J
	}
	*I(p.Add(a, u(F))) = ae
	ag = f<<6 | E&63 + -12288
m:
	cx = *I(p.Add(a, v(u(e))+12))
	bi = x - cx
	cy = Fn60258(m, a5, ag)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto d
	}
	if cy != 0 {
		goto K
	}
	aB = 0 - bi
L:
	if 0 < aB {
		goto t
	}
	bj = aB
	goto E
n:
	ag = aA
	goto m
M:
	aA = 65533
	goto n
a:
	goto M
I:
	if ae <= az {
		goto a
	}
	if -65 < base.I32_extend8_s(f) {
		goto a
	}
	bd = E & 63
	af = ad + -2
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+af)), 0, 1))))
	if 20 < u((y+32)&255) {
		goto N
	}
	if 239 < u(y) {
		goto O
	}
	be = y & 15
	cu = i(*B(p.Add(a, base.MemoryEA(m, v(u(be)), 1081431, 1))))
	if i(u(cu)>>(uint(i(u(f)>>5))%32))&1 == 0 {
		goto a
	}
	*I(p.Add(a, u(F))) = af
	aA = be<<12 | f<<6&4032 | bd
	goto n
J:
	if 239 < u(f) {
		goto P
	}
	ba = 5
	bb = i(u(E)>>(uint(ba)%32)) & ba
	bc = f&15 + 1081431
Q:
	ct = i(*B(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 1))))
	if i(u(ct)>>(uint(bb)%32))&1 == 0 {
		goto a
	}
	*I(p.Add(a, u(F))) = ae
	ag = 65533
	goto m
P:
	bb = f & 7
	bc = i(u(E)>>4)&11 + 11534732
	goto Q
N:
	if af <= az {
		goto a
	}
	if -65 < base.I32_extend8_s(y) {
		goto a
	}
	bf = ad + -3
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+bf)), 0, 1))))
	if 4 < u((bg+16)&255) {
		goto a
	}
	cw = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(y)>>4))), 11534732, 1))))
	bh = bg & 7
	if i(u(cw)>>(uint(bh)%32))&1 == 0 {
		goto a
	}
	*I(p.Add(a, u(F))) = bf
	aA = f<<6&4032 | bd | (bh<<18 | y<<12&258048)
	goto n
O:
	cv = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(f)>>4))), 11534732, 1))))
	if i(u(cv)>>(uint(y&7)%32))&1 == 0 {
		goto a
	}
	*I(p.Add(a, u(F))) = af
	ag = 65533
	goto m
K:
	aB = bi
	goto L
u:
	bo = bj + x
	if bo != 0 {
		a7 = bo
		goto C
	}
	t = e
	w = ax
	goto e
g:
	bn = ah + 1
	if bn != ay {
		aC = aC + P
		ah = bn
		goto F
	}
	goto u
H:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4))) = 0
	*J(p.Add(a, v(u(e))+16)) = 0
	aH = e + 28
	*I(p.Add(a, v(u(e))+12)) = aH
	if l3 != 1 {
		goto v
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	if 16 < Q {
		goto R
	}
	bq = 16
	*I(p.Add(a, v(u(e))+16)) = bq
	aI = aH
	aj = bq
w:
	if aj == 0 {
		goto v
	}
	base.MemoryFill(m, aI, i(0), aj)
v:
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	cP = *I(p.Add(a, v(u(l0))+160))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(cP)), 4, 4)))
	cQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 1))))
	if cQ != 0 {
		goto S
	}
	bt = 0
T:
	aJ = l0
	n = l1
	cR = l2
	c = e
	o = l2 - aG
	bu = cO + bt
	ak = bs
	d = aG
	aK = bp
	G = aH
	cS = base.B2i32(l3 == 1)
h:
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 172, 4)))
	if cS != 0 {
		goto U
	}
	bw = 1
	if bw <= ak {
		goto V
	}
	bU = bw
	aZ = 0
W:
	if aZ != 0 {
		goto X
	}
	if bU != 0 {
		goto o
	}
X:
	bV = 0
	bW = d - aZ
	if bW != 0 {
		o = bV
		d = bW
		goto h
	}
	N = c
	Z = bV
	aa = G
i:
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	O = N
	ab = dy
	ac = Z
	cj = aa
Y:
	if ab == cj {
		t = O
		w = ac
		goto e
	}
	if ab == 11206224 {
		t = O
		w = ac
		goto e
	}
	dz = 0
	ck = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if ck == dz {
		goto Z
	}
	dA = *I(p.Add(a, k[64]))
	m.T0[ck].(func(*base.Module, i, i))(m, dA, ab)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto aa
	}
	t = O
	w = ac
	goto e
f:
	dv = i(m.ExcTag)
	dD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = L
	dw = Fn60331(m, L+12)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto d
	}
	{
		m.ExcTag = u(dv)
		m.ExcVals[0] = v(dD)
		m.ExcPending = 1
	}
	goto d
R:
	cG = 0
	br = *I(p.Add(a, base.MemoryEA(m, 0, 18525556, 4)))
	if br == cG {
		goto ab
	}
	cH = *I(p.Add(a, base.MemoryEA(m, 0, 18525560, 4)))
	cI = m.T0[br].(func(*base.Module, i, i) i)(m, cH, Q)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		L = e
		goto f
	}
	ai = cI
ac:
	if ai != 0 {
		goto ad
	}
	cM = *I(p.Add(a, v(u(e))+12))
	cN = *I(p.Add(a, v(u(e))+16))
	aI = cM
	aj = cN
	goto w
ab:
	cK = Fn9055(m, Q)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		L = e
		goto f
	}
	ai = cK
	goto ac
ad:
	*I(p.Add(a, v(u(e))+16)) = Q
	*I(p.Add(a, v(u(e))+12)) = ai
	aI = ai
	aj = Q
	goto w
S:
	bt = bs * 3
	goto T
o:
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	if o != 0 {
		goto ae
	}
	if d != cR {
		goto af
	}
ae:
	if bX != 0 {
		goto p
	}
	N = c
	Z = d
	aa = G
	goto i
V:
	c5 = *I(p.Add(a, v(u(aJ))+164))
	aS = 0
	A = aS
	an = bv
	s = aS
	ao = aS
ag:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c5+ao<<2)), 0, 4)))
	if T == 0 {
		aX = A
		bS = an
		aY = s
		goto ah
	}
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(bu+ao)), 0, 1))))
	if 253 < u(bO) {
		goto ai
	}
	aT = bO
aj:
	if aT < o {
		goto ak
	}
	ap = o
al:
	bP = T - ap
	if d < bP {
		V = A
		W = s
		goto j
	}
	if ap < s {
		V = A
		W = s
		goto j
	}
	U = ap
	C = bP
am:
	c6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(n+(d-C))), 0, 1))))
	if c6 < -64 {
		goto q
	}
	if s < U {
		goto an
	}
	if C <= A {
		goto q
	}
an:
	aU = n + d - C
	bQ = T + 1
	aV = an
ao:
	c7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 1))))
	c8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 1))))
	if c7 != c8 {
		goto q
	}
	aW = 1
	bR = bQ + -1
	if aW < bR {
		aU = aU + aW
		bQ = bR
		aV = aV + aW
		goto ao
	}
	V = C
	W = U
j:
	aX = V
	bS = an + T
	aY = W
ah:
	bT = ao + 1
	if bT != ak {
		A = aX
		an = bS
		s = aY
		ao = bT
		goto ag
	}
	bU = base.B2i32(aY == 0)
	aZ = aX
	goto W
U:
	if ak < 1 {
		goto o
	}
	q = bv
	al = 0
ap:
	cT = *I(p.Add(a, v(u(aJ))+164))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(cT+al<<2)), 0, 4)))
	if r == 0 {
		bM = q
		goto x
	}
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(bu+al)), 0, 1))))
	if aL == 255 {
		goto k
	}
	if aL != 254 {
		aM = aL
		goto aq
	}
	am = -1
	if r == 1 {
		g = am
		goto c
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if u((R+11)&255) < 205 {
		g = am
		goto c
	}
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 1, 1))))
	by = base.I32_extend8_s(bx)
	if R&240 != 224 {
		goto ar
	}
	cU = i(*B(p.Add(a, base.MemoryEA(m, v(u(R&15)), 1081431, 1))))
	if i(u(cU)>>(uint(i(u(by&224)>>5))%32))&1 == 0 {
		g = am
		goto c
	}
	if r != 2 {
		goto as
	}
	g = -2
c:
	aM = g + r
aq:
	if aM < o {
		goto at
	}
	aN = o
au:
	bD = r - aN
	if d < bD {
		goto k
	}
	aO = aN
	z = bD
av:
	cZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(n+(d-z))), 0, 1))))
	if cZ < -64 {
		goto l
	}
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	bF = c0 + z
	bG = *I(p.Add(a, v(u(c))+16))
	if bF < bG {
		goto aw
	}
	bH = bG
ax:
	bI = bE + (bF - bH)
	c1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 1))))
	if c1 != 0 {
		goto l
	}
	aP = n + d - z
	bJ = r + 1
	aQ = q
ay:
	c2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 1))))
	c3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 1))))
	if c2 != c3 {
		goto l
	}
	aR = 1
	bK = bJ + -1
	if aR < bK {
		aP = aP + aR
		bJ = bK
		aQ = aQ + aR
		goto ay
	}
	if d != z {
		goto az
	}
	O = c
	ab = bE
	ac = 0
	cj = G
	goto Y
x:
	bN = al + 1
	if bN != ak {
		q = bM
		al = bN
		goto ap
	}
	goto o
k:
	bM = q + r
	goto x
ar:
	if 223 < u(R) {
		goto aA
	}
	if by < -64 {
		goto aB
	}
	bA = -1
aC:
	g = bA
	goto c
as:
	cV = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 2, 1))))
	if cV < -64 {
		goto aD
	}
	bz = -2
aE:
	g = bz
	goto c
aD:
	bz = -3
	goto aE
aA:
	cW = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(bx)>>4))), 11515016, 1))))
	if i(u(cW)>>(uint(R&7)%32))&1 == 0 {
		g = am
		goto c
	}
	bB = -2
	if r == 2 {
		g = bB
		goto c
	}
	cX = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 2, 1))))
	if -65 < cX {
		g = bB
		goto c
	}
	if r != 3 {
		goto aF
	}
	g = -3
	goto c
aB:
	bA = -2
	goto aC
aF:
	cY = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 3, 1))))
	if cY < -64 {
		goto aG
	}
	bC = -3
aH:
	g = bC
	goto c
aG:
	bC = -4
	goto aH
at:
	aN = aM
	goto au
l:
	if aO == 0 {
		goto k
	}
	if d != z {
		aO = aO + -1
		z = z + 1
		goto av
	}
	goto k
aw:
	bH = 0
	goto ax
az:
	bL = 1
	*B(p.Add(a, u(bI))) = b(bL)
	c4 = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(c))+20)) = c4 + bL
	goto l
ai:
	aT = T
	goto aj
ak:
	ap = aT
	goto al
aI:
	V = A
	W = s
	goto j
q:
	if d <= C {
		V = A
		W = s
		goto j
	}
	if s < U {
		U = U + -1
		C = C + 1
		goto am
	}
	goto aI
p:
	l = c + 12
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	a3 = cg
aJ:
	Y = a3 + 1
	if Y < cf {
		goto aK
	}
	a4 = -1
aL:
	ch = 1
	aw = a4 + ch
	do = i(*B(p.Add(a, base.MemoryEA(m, v(u(av+a4+ch)), 0, 1))))
	if do == 0 {
		a4 = aw
		goto aL
	}
	dp = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(av+aw)), 0, 1))) = b(dp)
	*I(p.Add(a, v(u(l))+12)) = aw
	dq = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, v(u(l))+8)) = dq + -1
	ci = cf - cg + aw
aM:
	o = 0
	d = d - ci
	goto h
af:
	if bX != 0 {
		goto aN
	}
	X = Fn60298(m, aK, n, d, 1)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		L = c
		goto f
	}
	if X == 0 {
		N = c
		Z = X
		aa = G
		goto i
	}
	bY = d - X
	if bY != 0 {
		o = bY
		d = X
		goto h
	}
	N = c
	Z = X
	aa = G
	goto i
aN:
	bZ = d + -1
	b0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(n+bZ)), 0, 1))))
	H = b0 & 255
	if b0 < 0 {
		goto aO
	}
	da = Fn60258(m, aK, H)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		L = c
		goto f
	}
	if da != 0 {
		au = 1
		goto y
	}
	goto p
y:
	if d != au {
		goto aP
	}
	N = c
	Z = 0
	aa = G
	goto i
aO:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = bZ
	a0 = 0
	K = c + 44
	if H&192 != 128 {
		goto b
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if aq <= a0 {
		goto b
	}
	ar = aq + -1
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+ar)), 0, 1))))
	if 50 < u((h+62)&255) {
		goto aQ
	}
	if 223 < u(h) {
		goto aR
	}
	*I(p.Add(a, u(K))) = ar
	at = h<<6 | H&63 + -12288
r:
	dg = *I(p.Add(a, v(u(c))+44))
	dh = Fn60258(m, aK, at)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		L = c
		goto f
	}
	b9 = d - dg
	if dh != 0 {
		goto aS
	}
	a2 = 0 - b9
aT:
	if a2 < 1 {
		goto p
	}
	au = a2
	goto y
s:
	at = a1
	goto r
aU:
	a1 = 65533
	goto s
b:
	goto aU
aQ:
	if ar <= a0 {
		goto b
	}
	if -65 < base.I32_extend8_s(h) {
		goto b
	}
	b4 = H & 63
	as = aq + -2
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+as)), 0, 1))))
	if 20 < u((D+32)&255) {
		goto aV
	}
	if 239 < u(D) {
		goto aW
	}
	b5 = D & 15
	dd = i(*B(p.Add(a, base.MemoryEA(m, v(u(b5)), 1081431, 1))))
	if i(u(dd)>>(uint(i(u(h)>>5))%32))&1 == 0 {
		goto b
	}
	*I(p.Add(a, u(K))) = as
	a1 = b5<<12 | h<<6&4032 | b4
	goto s
aR:
	if 239 < u(h) {
		goto aX
	}
	b1 = 5
	b2 = i(u(H)>>(uint(b1)%32)) & b1
	b3 = h&15 + 1081431
aY:
	dc = i(*B(p.Add(a, base.MemoryEA(m, v(u(b3)), 0, 1))))
	if i(u(dc)>>(uint(b2)%32))&1 == 0 {
		goto b
	}
	*I(p.Add(a, u(K))) = ar
	at = 65533
	goto r
aX:
	b2 = h & 7
	b3 = i(u(H)>>4)&11 + 11534732
	goto aY
aV:
	if as <= a0 {
		goto b
	}
	if -65 < base.I32_extend8_s(D) {
		goto b
	}
	b6 = aq + -3
	b7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+b6)), 0, 1))))
	if 4 < u((b7+16)&255) {
		goto b
	}
	df = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(D)>>4))), 11534732, 1))))
	b8 = b7 & 7
	if i(u(df)>>(uint(b8)%32))&1 == 0 {
		goto b
	}
	*I(p.Add(a, u(K))) = b6
	a1 = h<<6&4032 | b4 | (b8<<18 | D<<12&258048)
	goto s
aW:
	de = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(h)>>4))), 11534732, 1))))
	if i(u(de)>>(uint(D&7)%32))&1 == 0 {
		goto b
	}
	*I(p.Add(a, u(K))) = as
	at = 65533
	goto r
aS:
	a2 = b9
	goto aT
aP:
	dj = *I(p.Add(a, v(u(c))+12))
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	ca = dk + au
	cb = *I(p.Add(a, v(u(c))+16))
	if ca < cb {
		goto aZ
	}
	cc = cb
a0:
	cd = ca - cc
	ce = dj + cd
	dl = i(*B(p.Add(a, base.MemoryEA(m, v(u(ce)), 0, 1))))
	if dl == 0 {
		goto a1
	}
	dm = 0
	*B(p.Add(a, u(ce))) = b(dm)
	dn = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(c))+20)) = dn + -1
a1:
	*I(p.Add(a, v(u(c))+24)) = cd
	o = 0
	d = d - au
	goto h
aZ:
	cc = 0
	goto a0
a2:
	ds = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(av+Y)), 0, 1))) = b(ds)
	dt = *I(p.Add(a, v(u(l))+12))
	*I(p.Add(a, v(u(l))+12)) = Y
	du = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, v(u(l))+8)) = du + -1
	ci = Y - dt
	goto aM
aK:
	dr = i(*B(p.Add(a, base.MemoryEA(m, v(u(av+a3+1)), 0, 1))))
	if dr == 0 {
		a3 = Y
		goto aJ
	}
	goto a2
Z:
	Fn9058(m, ab)
	a = m.M
	t = O
	w = ac
	goto e
aa:
	m.ExcPending = 0
	m.G0 = O
	Fn8954(m)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn65991(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var pd, c, hu, pe, hv, bj, eC, pf, ak, pg, hw, bk, hx, hy, hz, ph i
	var hA, hB, hC, ds, n, dt, w, pi, hD, du, eD, pj, pk, eE, hE, hF i
	var hG, eF, eG, pl, eH, dv, dw, bl, dx, pm, pn, po, hH, pp, pq, pr i
	var hI, eI, bm, bn, eJ, cC, ps, hJ, hK, hL, pt, cD, pu, cE, pv, eK i
	var cF, dy, pw, px, hM, hN, py, pz, pA, hO, pB, pC, pD, s, cG, hP i
	var hQ, pE, pF, eL, hR, hS, hT, eM, eN, dz, eO, hU, pG, eP, pH, hV i
	var pI, pJ, pK, y, dA, hW, hX, pL, pM, eQ, hY, hZ, h0, eR, eS, h1 i
	var h2, h3, pN, h4, pO, pP, cH, bo, pQ, pR, eT, pS, aT, bp, aC, eU i
	var h5, pT, pU, eV, eW, cI, eX, cJ, dB, aD, eY, h6, pV, eZ, pW, au i
	var e0, pX, h7, pY, e1, h8, e2, h9, dC, ia, pZ, W, e3, ib, e4, e5 i
	var dD, ic, p0, p1, p2, av, e6, p3, id, p4, e7, ie, e8, ig, dE, ih i
	var p5, X, e9, fa, fb, dF, ii, p6, p7, p8, aw, fc, p9, ij, qa, fd i
	var ik, fe, il, dG, im, qb, Y, x, bq, in, br, aE, ff, io, ip, iq i
	var fg, ir, is, fh, fi, it, qc, iu, iv, iw, ix, iy, fj, fk, fl, iz i
	var qd, fm, fn, iA, iB, fo, iC, iD, dH, bs, qe, qf, fp, iE, qg, iF i
	var iG, l, iH, fq, T, U, f, qh, V, iI, iJ, fr, fs, qi, iK, qj i
	var iL, iM, dI, ft, N, iN, iO, qk, iP, aU, ql, qm, bt, qn, iQ, qo i
	var fu, iR, fv, iS, qp, iT, O, iU, qq, iV, aV, qr, qs, bu, qt, iW i
	var qu, fw, iX, fx, iY, qv, iZ, P, i0, qw, i1, aW, qx, qy, bv, qz i
	var i2, qA, fy, i3, fz, i4, qB, qC, qD, qE, qF, t, bw, qG, qH, qI i
	var qJ, qK, qL, qM, Z, r, bx, cK, by, fA, dJ, fB, fC, fD, i5, fE i
	var dK, dL, dM, dN, dO, i6, i7, i8, qN, qO, qP, fF, cL, i9, bz, ax i
	var ja, jb, aX, jc, jd, fG, je, jf, fH, jg, fI, jh, cM, dP, cN, ji i
	var dQ, jj, jk, fJ, jl, jm, fK, jn, fL, jo, jp, jq, dR, fM, jr, js i
	var jt, ju, fN, aY, aZ, a0, a1, bA, al, cO, cP, dS, jv, ay, jw, jx i
	var jy, fO, jz, jA, fP, jB, fQ, jC, a2, aa, a3, jD, jE, aF, jF, jG i
	var fR, jH, jI, fS, jJ, fT, jK, aG, ab, cQ, jL, qQ, jM, jN, cR, qR i
	var aH, cS, jO, jP, fU, jQ, jR, fV, jS, fW, jT, bB, am, dT, az, qS i
	var cT, jU, jV, fX, jW, jX, fY, jY, fZ, jZ, cU, cV, cW, cX, cY, cZ i
	var j0, j1, qT, dU, j2, j3, j4, d, bC, bD, qU, qV, f0, dV, dW, qW i
	var qX, dX, dY, qY, qZ, dZ, j5, j6, j7, q0, q1, q2, f1, c0, j8, a4 i
	var f2, j9, ka, a5, bE, q3, kb, kc, kd, f3, ke, f4, kf, kg, kh, c1 i
	var d0, ki, kj, aI, q4, d1, bF, q5, kk, kl, q6, f5, km, f6, kn, ko i
	var q7, c2, bG, kp, kq, kr, f7, q8, ks, kt, q9, f8, ra, ku, kv, kw i
	var kx, f9, ky, rb, ga, rc, c3, d2, kz, rd, aA, gb, bH, re, kA, kB i
	var rf, gc, kC, gd, kD, kE, rg, a6, kF, rh, aJ, ge, kG, a7, ri, kH i
	var gf, rj, gg, kI, gh, kJ, gi, rk, an, d3, d4, kK, kL, kM, rl, rm i
	var aK, kN, rn, kO, gj, kP, gk, kQ, gl, kR, gm, kS, d5, aB, d6, a8 i
	var ro, rp, kT, rq, gn, kU, gp, kV, rr, rs, z, Q, a9, d7, gq, aL i
	var gr, kW, gs, gt, rt, kX, kY, kZ, k0, gu, bI, bJ, k1, k2, k3, k4 i
	var gv, k5, gw, gx, ru, k6, k7, k8, ba, R, bK, c4, ao, gy, rv, k9 i
	var c5, c6, la, lb, gz, bb, gA, lc, ld, d8, le, lf, lg, lh, li, lj i
	var lk, d9, aM, bL, bM, ll, lm, ln, lo, ea, lp, lq, lr, ls, A, ac i
	var bN, lt, bO, bP, lu, lv, lw, rw, rx, ry, rz, lx, rA, ly, rB, rC i
	var eb, lz, lA, gB, gC, gD, gE, lB, lC, bQ, bR, lD, lE, lF, ad, lG i
	var c7, ap, gF, rD, lH, lI, c8, c9, lJ, ec, lK, gG, bc, lL, ed, lM i
	var lN, lO, lP, lQ, lR, lS, ee, lT, aN, bS, lU, lV, bT, bU, lW, lX i
	var lY, lZ, ef, l6, l7, l8, l9, C, ae, bV, ma, bW, bX, mb, mc, md i
	var rE, rF, rG, rH, me, rI, mf, rJ, rK, eg, mg, mh, gH, gI, gJ, gK i
	var mi, mj, bY, bZ, mk, ml, mm, b0, da, db, mn, dc, aq, gL, rL, mo i
	var dd, de, mp, mq, gM, bd, gN, mr, ms, eh, mt, mu, mv, mw, mx, my i
	var mz, ei, aO, b1, mA, mB, b2, b3, mC, mD, mE, mF, ej, mG, mH, mI i
	var mJ, af, D, b4, mK, b5, b6, mL, mM, mN, rM, rN, rO, rP, mO, rQ i
	var mP, rR, rS, ek, mQ, mR, gO, gP, gQ, gR, mS, mT, b7, b8, mU, mV i
	var mW, o, gS, gT, gU, mX, gV, mY, gW, rT, rU, rV, mZ, m0, m1, m2 i
	var e, gX, b9, E, rW, F, be, el, gY, aP, gZ, m3, g0, g1, rX, m4 i
	var m5, m6, m7, g2, ca, cb, m8, m9, na, nb, g3, nc, g4, g5, rY, nd i
	var ne, nf, S, bf, cc, df, ar, ng, g6, rZ, nh, dg, dh, ni, nj, g7 i
	var bg, g8, nk, nl, em, nm, nn, no, np, nq, nr, ns, en, aQ, cd, ce i
	var nt, nu, nv, nw, eo, nx, ny, nz, nA, G, ag, cf, nB, cg, ch, nC i
	var nD, nE, r0, r1, r2, r3, nF, r4, nG, r5, r6, ep, nH, nI, g9, ha i
	var hb, hc, nJ, nK, ci, cj, nL, nM, nN, ah, nO, di, as, hd, r7, nP i
	var nQ, dj, dk, nR, eq, nS, he, bh, nT, er, nU, nV, nW, nX, nY, nZ i
	var n0, es, n1, aR, ck, n2, n3, cl, cm, n4, n5, n6, n7, et, n8, n9 i
	var oa, ob, K, ai, cn, oc, co, cp, od, oe, of, r8, r9, sa, sb, og i
	var sc, oh, sd, se, eu, oi, oj, hf, hg, hh, hi, ok, ol, cq, cr, om i
	var on, oo, cs, dl, op, dm, at, hj, sf, oq, dn, do, or, os, hk, bi i
	var hl, ot, ou, ev, ov, ow, ox, oy, oz, oA, oB, ew, aS, ct, oC, oD i
	var cu, cv, oE, oF, oG, oH, ex, oI, oJ, oK, oL, L, aj, cw, oM, cx i
	var cy, oN, oO, oP, sg, sh, si, sj, oQ, sk, oR, sl, sm, ey, oS, oT i
	var hm, hn, ho, hp, oU, oV, cz, cA, oW, oX, oY, q, hq, hr, oZ, o0 i
	var o1, sn, so, sp, ez, cB, o2, hs, eA, o3, ht, dp, o4, eB, o5, g i
	var o6, o7, o8, o9, pa, pb, dq, dr, pc i
	var sq, sr, ss, st, su, sv, sw, sx, sy, sz, sA, sB, sC, sD, sE, sF j
	var sG, sH, sI, sJ, sK, sL, sM, sN, sO, sP, sQ, sR, sS, sT, sU, sV j
	var sW, sX, sY, sZ, s0, s1, s2, s3, s4, s5, s6, s7, s8, s9, ta, tb j
	var tc, td, te, tf, tg, th, ti, tj, tk, tl, tm, tn, to, tp, tq, tr j
	var ts, tt, tu, tv, tw, tx, ty, tz, tA, tB, tC, tD, tE, tF, tG, tH j
	var tI, tJ, tK, tL, tM, tN, tO, tP, tQ, tR, tS, tT, tU, tV, tW, tX j
	var tY, tZ, t0, t1, t2, t3, t4, t5, t6, t7, t8, t9, ua, ub, uc, ud j
	var ue, uf, ug, uh, ui, uj, uk, ul, um, un, uo, up, uq, ur, us, ut j
	var uu, uv, uw, ux, uy, uz, uA, uB, uC, uD, uE, uF, uG, uH, uI, uJ j
	var uK, uL, uM, uN, uO, uP, uQ, uR, uS j
	pd = m.G0
	c = pd - 272
	m.G0 = c
	hu = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 30100, 4)))
	if hu != 0 {
		goto aJ
	}
	hv = 131072
aK:
	if u(hv) < u(l4) {
		goto l
	}
	if u(l4) < 2 {
		goto d
	}
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))))
	eC = bj & 3
	if hu != 0 {
		goto aL
	}
	ak = 131072
aM:
	switch eC {
	default:
	case 1:
		goto aN
	case 2:
		goto L
	case 3:
		goto aO
	}
	hO = 2
	switch i(u(bj)>>(uint(hO)%32))&3 + -1 {
	case 0:
		goto aP
	default:
	case 2:
		goto aQ
	}
	s = i(u(bj) >> 3)
	cG = 1
M:
	hP = -70
	if l1 != 0 {
		goto aR
	}
	if s != 0 {
		g = hP
		goto a
	}
aR:
	if u(ak) < u(s) {
		goto d
	}
	if u(l2) < u(s) {
		g = hP
		goto a
	}
	if u(ak) < u(l2) {
		goto aS
	}
	hQ = l2
aT:
	pE = *I(p.Add(a, v(u(l0))+v(k[65])))
	if pE != 0 {
		goto aU
	}
	eL = 131072
aV:
	if l5 != 0 {
		goto N
	}
	if u(l2) <= u(s+eL+64) {
		goto N
	}
	hR = l1 + eL + 32
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 30204, 4))) = hR
	eM = hR + s
	eN = 1
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 30212, 4))) = eN
	*I(p.Add(a, v(u(l0))+v(k[66]))) = eM
	dz = cG + s
	if u(dz+32) <= u(l4) {
		goto aW
	}
	if u(l4) < u(dz) {
		goto d
	}
	eO = l3 + cG
	hU = *I(p.Add(a, v(u(l0))+v(k[67])))
	pG = *I(p.Add(a, v(u(l0))+v(k[68])))
	if pG != 2 {
		goto aX
	}
	eP = s + -65536
	if eP == 0 {
		goto aY
	}
	base.MemoryCopy(m, hU, eO, eP)
aY:
	base.MemoryCopy(m, l0+30216, eP+eO, i(65536))
P:
	*I(p.Add(a, v(u(l0))+v(k[69]))) = s
	pH = *I(p.Add(a, v(u(l0))+v(k[67])))
	*I(p.Add(a, v(u(l0))+v(k[70]))) = pH
	cH = dz
u:
	bo = l4 - cH
	pQ = *I(p.Add(a, v(u(l0))+v(k[65])))
	if pQ != 0 {
		goto aZ
	}
	eT = 131072
a0:
	if bo == 0 {
		goto l
	}
	pS = *I(p.Add(a, v(u(l0))+v(k[71])))
	aT = l3 + l4
	bp = *I(p.Add(a, v(u(l0))+v(k[72])))
	aC = l3 + cH
	eU = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 1))))
	h5 = base.I32_extend8_s(eU)
	if h5 <= -1 {
		goto a1
	}
	eV = eU
	eW = aC + 1
a2:
	if eV != 0 {
		cI = eV
		eX = eW
		goto Q
	}
	if eW != aT {
		g = -20
		goto a
	}
	x = 0
	bq = bo
a3:
	if 4294967176 < u(bq) {
		g = bq
		goto a
	}
	in = 0
	if base.B2i32(l1 != in)&base.B2i32(l2 != in) != 0 {
		goto a4
	}
	if 0 < x {
		goto k
	}
a4:
	br = bo - bq
	aE = aC + bq
	if u(l2) < u(eT) {
		goto a5
	}
	ff = eT
a6:
	io = 0
	if io < ff {
		goto a7
	}
	ip = io
a8:
	iq = l1 + ip - pS
	if 67108860 < u(iq) {
		goto a9
	}
	fg = 0
	if bp != 0 {
		dH = bp
		bs = fg
		goto v
	}
	if u(iq) < 16777217 {
		dH = bp
		bs = fg
		goto v
	}
	if x < 9 {
		dH = bp
		bs = fg
		goto v
	}
	ir = *I(p.Add(a, v(u(l0))+8))
	is = *I(p.Add(a, base.MemoryEA(m, v(u(ir)), 4, 4)))
	fh = ir + 10
	fi = 1
	it = 0
ba:
	qc = i(*B(p.Add(a, base.MemoryEA(m, v(u(fh)), 0, 1))))
	iu = it + base.B2i32(22 < u(qc))
	if i(u(fi)>>(uint(is)%32)) == 0 {
		fh = fh + 8
		fi = fi + 1
		it = iu
		goto ba
	}
	iC = iu << (uint(8-is) % 32)
	iD = 0
bb:
	dH = base.B2i32(19 < u(iC))
	bs = iD
v:
	*I(p.Add(a, v(u(l0))+v(k[72]))) = 0
	if dH != 0 {
		fp = bs
		goto R
	}
	qe = *I(p.Add(a, v(u(l0))+v(k[68])))
	if qe != 2 {
		goto bc
	}
	qf = Fn65993(m, l0, l1, l2, aE, br, x, bs)
	a = m.M
	g = qf
a:
	m.G0 = c + 272
	return g
aJ:
	pe = *I(p.Add(a, v(u(l0))+v(k[73])))
	hv = pe
	goto aK
l:
	g = -72
	goto a
d:
	g = -20
	goto a
aL:
	pf = *I(p.Add(a, v(u(l0))+v(k[73])))
	ak = pf
	goto aM
aN:
	switch i(u(bj)>>2)&3 + -1 {
	case 0:
		goto bd
	default:
	case 2:
		goto be
	}
	y = i(u(bj) >> 3)
	dA = 1
S:
	hW = -70
	if l1 != 0 {
		goto bf
	}
	if y != 0 {
		g = hW
		goto a
	}
bf:
	if u(ak) < u(y) {
		goto d
	}
	if u(l2) < u(y) {
		g = hW
		goto a
	}
	if u(ak) < u(l2) {
		goto bg
	}
	hX = l2
bh:
	pL = *I(p.Add(a, v(u(l0))+v(k[65])))
	if pL != 0 {
		goto bi
	}
	eQ = 131072
bj:
	if l5 != 0 {
		goto T
	}
	if u(l2) <= u(y+eQ+64) {
		goto T
	}
	hY = l1 + eQ + 32
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 30204, 4))) = hY
	eR = hY + y
	eS = 1
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 30212, 4))) = eS
	*I(p.Add(a, v(u(l0))+v(k[66]))) = eR
	h1 = l3 + dA
	h2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(h1)), 0, 1))))
	h3 = *I(p.Add(a, v(u(l0))+v(k[67])))
	pN = *I(p.Add(a, v(u(l0))+v(k[68])))
	if pN != 2 {
		goto bk
	}
	h4 = y + -65536
	if h4 == 0 {
		goto bl
	}
	base.MemoryFill(m, h3, h2, h4)
bl:
	pO = i(*B(p.Add(a, u(h1))))
	base.MemoryFill(m, l0+30216, pO, i(65536))
V:
	*I(p.Add(a, v(u(l0))+v(k[69]))) = y
	pP = *I(p.Add(a, v(u(l0))+v(k[67])))
	*I(p.Add(a, v(u(l0))+v(k[70]))) = pP
	cH = dA + 1
	goto u
L:
	if u(l4) < 5 {
		goto d
	}
	hw = 3
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	hx = i(u(bj)>>2) & hw
	switch hx + -2 {
	case 0:
		goto bm
	case 1:
		goto bn
	default:
	}
	hy = 1023
	ds = hw
	n = i(u(bk)>>4) & hy
	dt = base.B2i32(hx != 0)
	w = i(u(bk)>>14) & hy
bo:
	pi = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 30132, 4)))
	hD = -70
	if l1 != 0 {
		goto bp
	}
	if n != 0 {
		g = hD
		goto a
	}
bp:
	if u(ak) < u(n) {
		goto d
	}
	if dt&base.B2i32(u(n) < 6) == 0 {
		goto bq
	}
	g = -24
	goto a
aO:
	pg = *I(p.Add(a, v(u(l0))+v(k[74])))
	if pg != 0 {
		goto L
	}
	g = -30
	goto a
W:
	ds = hA
	n = hB
	dt = 1
	w = hC
	goto bo
bn:
	ph = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 1))))
	hA = 5
	hB = i(u(bk)>>4) & 262143
	hC = ph<<10 | i(u(bk)>>22)
	goto W
bm:
	hz = 4
	hA = hz
	hB = i(u(bk)>>(uint(hz)%32)) & 16383
	hC = i(u(bk) >> 18)
	goto W
bq:
	du = ds + w
	if u(l4) < u(du) {
		goto d
	}
	if u(ak) < u(l2) {
		goto br
	}
	eD = l2
bs:
	if u(eD) < u(n) {
		g = hD
		goto a
	}
	pj = *I(p.Add(a, v(u(l0))+v(k[65])))
	if pj != 0 {
		goto bt
	}
	eE = 131072
bu:
	if l5 != 0 {
		goto X
	}
	if u(l2) <= u(n+eE+64) {
		goto X
	}
	hE = l1 + eE + 32
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 30204, 4))) = hE
	eF = hE + n
	eG = 1
Y:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 30212, 4))) = eG
	*I(p.Add(a, v(u(l0))+v(k[66]))) = eF
	pl = *I(p.Add(a, v(u(l0))+v(k[72])))
	if pl == 0 {
		goto Z
	}
	if u(n) < 769 {
		goto Z
	}
	eH = 0
bv:
	if u(eH) < 16324 {
		eH = eH + 64
		goto bv
	}
Z:
	if pi != 0 {
		goto bw
	}
	dv = 0
bx:
	if eC != 3 {
		goto by
	}
	dw = l3 + ds
	bl = *I(p.Add(a, v(u(l0))+12))
	dx = *I(p.Add(a, v(u(l0))+v(k[67])))
	if dt != 0 {
		goto bz
	}
	pm = i(*B(p.Add(a, base.MemoryEA(m, v(u(bl)), 1, 1))))
	if pm == 0 {
		goto bA
	}
	pn = Fn66003(m, dx, n, dw, w, bl)
	a = m.M
	hH = pn
bB:
	dy = hH
w:
	pw = *I(p.Add(a, v(u(l0))+v(k[68])))
	if pw != 2 {
		goto bC
	}
	px = *I(p.Add(a, v(u(l0))+v(k[66])))
	base.MemoryCopy(m, l0+30216, px+-65536, i(65536))
	hM = n + -65536
	if hM == 0 {
		goto bD
	}
	hN = *I(p.Add(a, v(u(l0))+v(k[67])))
	base.MemoryCopy(m, hN+65504, hN, hM)
bD:
	py = *I(p.Add(a, v(u(l0))+v(k[67])))
	*I(p.Add(a, v(u(l0))+v(k[67]))) = py + 65504
	pz = *I(p.Add(a, v(u(l0))+v(k[66])))
	*I(p.Add(a, v(u(l0))+v(k[66]))) = pz + -32
bC:
	if 4294967176 < u(dy) {
		goto d
	}
	*I(p.Add(a, v(u(l0))+v(k[69]))) = n
	*I(p.Add(a, v(u(l0))+v(k[74]))) = 1
	pA = *I(p.Add(a, v(u(l0))+v(k[67])))
	*I(p.Add(a, v(u(l0))+v(k[70]))) = pA
	if eC != 2 {
		goto bE
	}
	*I(p.Add(a, v(u(l0))+12)) = l0 + 10280
bE:
	if u(du) <= 4294967176 {
		cH = du
		goto u
	}
	g = du
	goto a
br:
	eD = ak
	goto bs
bt:
	pk = *I(p.Add(a, v(u(l0))+v(k[73])))
	eE = pk
	goto bu
X:
	if !(65536 < u(n)) {
		hF = l0 + 30216
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 30204, 4))) = hF
		eF = hF + n
		eG = 0
		goto Y
	}
	hG = l1 + eD
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 30204, 4))) = hG - n
	eF = hG
	eG = 2
	goto Y
bw:
	dv = 16
	goto bx
by:
	eI = l0 + 27308
	bm = l3 + ds
	bn = l0 + 10280
	eJ = *I(p.Add(a, v(u(l0))+v(k[67])))
	if dt != 0 {
		goto bF
	}
	cC = Fn66000(m, bn, bm, w, eI, 2560, dv)
	a = m.M
	if u(cC) <= 4294967176 {
		goto bG
	}
	hK = cC
bH:
	dy = hK
	goto w
bz:
	pp = i(*B(p.Add(a, base.MemoryEA(m, v(u(bl)), 1, 1))))
	if pp == 0 {
		goto bI
	}
	pq = Fn66009(m, dx, n, dw, w, bl)
	a = m.M
	hI = pq
bJ:
	dy = hI
	goto w
bA:
	po = Fn66006(m, dx, n, dw, w, bl)
	a = m.M
	hH = po
	goto bB
bI:
	pr = Fn66010(m, dx, n, dw, w, bl)
	a = m.M
	hI = pr
	goto bJ
bF:
	hL = 2560
	if n != 0 {
		goto bK
	}
	cF = -70
m:
	dy = cF
	goto w
bG:
	if u(w) <= u(cC) {
		hJ = -72
		goto bL
	}
	ps = Fn66006(m, eJ, n, bm+cC, w-cC, bn)
	a = m.M
	hJ = ps
bL:
	hK = hJ
	goto bH
bK:
	if w == 0 {
		cF = -20
		goto m
	}
	pt = Fn66004(m, n, w)
	a = m.M
	if pt == 0 {
		goto bM
	}
	cD = Fn66001(m, bn, bm, w, eI, hL, dv)
	a = m.M
	if 4294967176 < u(cD) {
		eK = cD
		goto x
	}
	if !(u(w) <= u(cD)) {
		pu = Fn66009(m, eJ, n, bm+cD, w-cD, bn)
		a = m.M
		cF = pu
		goto m
	}
bN:
	cF = -72
	goto m
x:
	cF = eK
	goto m
bM:
	cE = Fn66000(m, bn, bm, w, eI, hL, dv)
	a = m.M
	if 4294967176 < u(cE) {
		eK = cE
		goto x
	}
	if u(w) <= u(cE) {
		goto bN
	}
	pv = Fn66010(m, eJ, n, bm+cE, w-cE, bn)
	a = m.M
	eK = pv
	goto x
aQ:
	if l4 == 2 {
		goto d
	}
	pC = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 2, 1))))
	pD = i(*H(p.Add(a, u(l3))))
	s = i(u(pC<<16|pD) >> 4)
	cG = 3
	goto M
aP:
	pB = i(*H(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 2))))
	s = i(u(pB) >> 4)
	cG = hO
	goto M
aS:
	hQ = ak
	goto aT
aU:
	pF = *I(p.Add(a, v(u(l0))+v(k[73])))
	eL = pF
	goto aV
N:
	if !(65536 < u(s)) {
		hS = l0 + 30216
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 30204, 4))) = hS
		eM = hS + s
		eN = 0
		goto O
	}
	hT = l1 + hQ - s + 65504
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 30204, 4))) = hT
	eM = hT + s + -65536
	eN = 2
	goto O
aW:
	*I(p.Add(a, v(u(l0))+v(k[68]))) = 0
	*I(p.Add(a, v(u(l0))+v(k[69]))) = s
	hV = l3 + cG
	*I(p.Add(a, v(u(l0))+v(k[70]))) = hV
	*I(p.Add(a, v(u(l0))+v(k[66]))) = hV + s
	cH = dz
	goto u
aX:
	if s == 0 {
		goto P
	}
	base.MemoryCopy(m, hU, eO, s)
	goto P
be:
	if u(l4) < 4 {
		goto d
	}
	pJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 2, 1))))
	pK = i(*H(p.Add(a, u(l3))))
	y = i(u(pJ<<16|pK) >> 4)
	dA = 3
	goto S
bd:
	if l4 == 2 {
		goto d
	}
	pI = i(*H(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 2))))
	y = i(u(pI) >> 4)
	dA = 2
	goto S
bg:
	hX = ak
	goto bh
bi:
	pM = *I(p.Add(a, v(u(l0))+v(k[73])))
	eQ = pM
	goto bj
T:
	if !(65536 < u(y)) {
		hZ = l0 + 30216
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 30204, 4))) = hZ
		eR = hZ + y
		eS = 0
		goto U
	}
	h0 = l1 + hX - y + 65504
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 30204, 4))) = h0
	eR = h0 + y + -65536
	eS = 2
	goto U
bk:
	if y == 0 {
		goto V
	}
	base.MemoryFill(m, h3, h2, y)
	goto V
aZ:
	pR = *I(p.Add(a, v(u(l0))+v(k[73])))
	eT = pR
	goto a0
Q:
	cJ = eX + 1
	if u(aT) < u(cJ) {
		g = -72
		goto a
	}
	dB = i(*B(p.Add(a, base.MemoryEA(m, v(u(eX)), 0, 1))))
	if dB&3 != 0 {
		goto d
	}
	aD = l0 + 16
	eY = 35
	h6 = aT - cJ
	pV = *I(p.Add(a, v(u(l0))+v(k[75])))
	eZ = l0 + 27308
	pW = m.G0
	au = pW - 128
	m.G0 = au
	*I(p.Add(a, base.MemoryEA(m, v(u(au)), 124, 4))) = eY
	switch i(u(dB) >> 6) {
	default:
	case 1:
		goto bO
	case 2:
		goto bP
	case 3:
		goto bQ
	}
	*I(p.Add(a, u(l0))) = 14731408
	W = 0
e:
	m.G0 = au + 128
	if 4294967176 < u(W) {
		goto d
	}
	dq = l0 + i(k[76])
	e3 = l0 + 4120
	ib = 8
	e4 = l0 + ib
	e5 = 31
	dD = cJ + W
	ic = aT - dD
	p0 = *I(p.Add(a, v(u(l0))+v(k[75])))
	p1 = *I(p.Add(a, v(u(l0))+v(k[72])))
	p2 = m.G0
	av = p2 - 128
	m.G0 = av
	*I(p.Add(a, base.MemoryEA(m, v(u(av)), 124, 4))) = e5
	switch i(u(dB)>>4) & 3 {
	default:
	case 1:
		goto bR
	case 2:
		goto bS
	case 3:
		goto bT
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e4)), 0, 4))) = 14732096
	X = 0
f:
	m.G0 = av + 128
	if 4294967176 < u(X) {
		goto d
	}
	dr = l0 + i(k[77])
	e9 = l0 + 6176
	fa = l0 + 4
	fb = 52
	dF = dD + X
	ii = aT - dF
	p6 = *I(p.Add(a, v(u(l0))+v(k[75])))
	p7 = *I(p.Add(a, v(u(l0))+v(k[72])))
	p8 = m.G0
	aw = p8 - 128
	m.G0 = aw
	*I(p.Add(a, base.MemoryEA(m, v(u(aw)), 124, 4))) = fb
	switch i(u(dB)>>2) & 3 {
	default:
	case 1:
		goto bU
	case 2:
		goto bV
	case 3:
		goto bW
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(fa)), 0, 4))) = 14732656
	Y = 0
g:
	m.G0 = aw + 128
	if 4294967176 < u(Y) {
		g = -20
		goto a
	}
	x = cI
	bq = dF + Y - aC
	goto a3
a1:
	if h5 != -1 {
		goto bX
	}
	if u(bo) < 3 {
		goto l
	}
	pT = i(*H(p.Add(a, base.MemoryEA(m, v(u(aC)), 1, 2))))
	cI = pT + 32512
	eX = aC + 3
	goto Q
bX:
	if bo == 1 {
		goto l
	}
	pU = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 1, 1))))
	eV = eU<<8 | pU + -32768
	eW = aC + 2
	goto a2
aa:
	W = -20
	goto e
bP:
	h9 = -20
	dC = Fn65798(m, au, au+124, au+120, cJ, h6, eY)
	a = m.M
	if 4294967176 < u(dC) {
		W = h9
		goto e
	}
	ia = *I(p.Add(a, v(u(au))+120))
	if 9 < u(ia) {
		W = h9
		goto e
	}
	pZ = *I(p.Add(a, v(u(au))+124))
	Fn65989(m, aD, au, pZ, 14731216, 14731360, ia, eZ, dC, dC)
	a = m.M
	*I(p.Add(a, u(l0))) = aD
	W = dC
	goto e
bQ:
	if pV == 0 {
		goto aa
	}
	e1 = 0
	if bp == e1 {
		W = e1
		goto e
	}
	if u(cI) < 25 {
		W = e1
		goto e
	}
	h8 = 0
	e2 = h8
bY:
	if u(e2) < 4096 {
		e2 = e2 + 64
		goto bY
	}
	W = h8
	goto e
bO:
	if h6 == 0 {
		W = -72
		goto e
	}
	e0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(cJ)), 0, 1))))
	if u(eY) < u(e0) {
		goto aa
	}
	pX = i(*B(p.Add(a, base.MemoryEA(m, v(u(e0+i(k[78]))), 0, 1))))
	h7 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aD)), 11, 1))) = b(h7)
	*B(p.Add(a, v(u(aD))+10)) = b(pX)
	*H(p.Add(a, v(u(aD))+8)) = h(h7)
	*I(p.Add(a, u(l0))) = aD
	pY = *I(p.Add(a, base.MemoryEA(m, v(u(e0<<2+i(k[79]))), 0, 4)))
	*J(p.Add(a, u(aD))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(aD)), 12, 4))) = pY
	W = 1
	goto e
ab:
	X = -20
	goto f
bS:
	ig = -20
	dE = Fn65798(m, av, av+124, av+120, dD, ic, e5)
	a = m.M
	if 4294967176 < u(dE) {
		X = ig
		goto f
	}
	ih = *I(p.Add(a, v(u(av))+120))
	if u(ib) < u(ih) {
		X = ig
		goto f
	}
	p5 = *I(p.Add(a, v(u(av))+124))
	Fn65989(m, e3, av, p5, 14731936, 14732064, ih, eZ, dE, dE)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e4)), 0, 4))) = e3
	X = dE
	goto f
bT:
	if p0 == 0 {
		goto ab
	}
	e7 = 0
	if p1 == e7 {
		X = e7
		goto f
	}
	if u(cI) < 25 {
		X = e7
		goto f
	}
	ie = 0
	e8 = ie
bZ:
	if u(e8) < 2048 {
		e8 = e8 + 64
		goto bZ
	}
	X = ie
	goto f
bR:
	if ic == 0 {
		X = -72
		goto f
	}
	e6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(dD)), 0, 1))))
	if u(e5) < u(e6) {
		goto ab
	}
	p3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e6+i(k[80]))), 0, 1))))
	id = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(dq)), 11, 1))) = b(id)
	*B(p.Add(a, v(u(dq))+10)) = b(p3)
	*H(p.Add(a, v(u(dq))+8)) = h(id)
	*I(p.Add(a, base.MemoryEA(m, v(u(e4)), 0, 4))) = e3
	p4 = *I(p.Add(a, base.MemoryEA(m, v(u(e6<<2+i(k[81]))), 0, 4)))
	*J(p.Add(a, u(dq))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(dq)), 12, 4))) = p4
	X = 1
	goto f
ac:
	Y = -20
	goto g
bV:
	il = -20
	dG = Fn65798(m, aw, aw+124, aw+120, dF, ii, fb)
	a = m.M
	if 4294967176 < u(dG) {
		Y = il
		goto g
	}
	im = *I(p.Add(a, v(u(aw))+120))
	if 9 < u(im) {
		Y = il
		goto g
	}
	qb = *I(p.Add(a, v(u(aw))+124))
	Fn65989(m, e9, aw, qb, 14732368, 14732592, im, eZ, dG, dG)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(fa)), 0, 4))) = e9
	Y = dG
	goto g
bW:
	if p6 == 0 {
		goto ac
	}
	fd = 0
	if p7 == fd {
		Y = fd
		goto g
	}
	if u(cI) < 25 {
		Y = fd
		goto g
	}
	ik = 0
	fe = ik
b0:
	if u(fe) < 4096 {
		fe = fe + 64
		goto b0
	}
	Y = ik
	goto g
bU:
	if ii == 0 {
		Y = -72
		goto g
	}
	fc = i(*B(p.Add(a, base.MemoryEA(m, v(u(dF)), 0, 1))))
	if u(fb) < u(fc) {
		goto ac
	}
	p9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(fc+i(k[82]))), 0, 1))))
	ij = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(dr)), 11, 1))) = b(ij)
	*B(p.Add(a, v(u(dr))+10)) = b(p9)
	*H(p.Add(a, v(u(dr))+8)) = h(ij)
	*I(p.Add(a, base.MemoryEA(m, v(u(fa)), 0, 4))) = e9
	qa = *I(p.Add(a, base.MemoryEA(m, v(u(fc<<2+i(k[83]))), 0, 4)))
	*J(p.Add(a, u(dr))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(dr)), 12, 4))) = qa
	Y = 1
	goto g
k:
	g = -70
	goto a
ad:
	if o2 != 2 {
		ht = ez
		dp = cB
		o4 = hs
		goto b1
	}
	eA = hs - ez
	if u(l-cB) < u(eA) {
		goto k
	}
	if cB != 0 {
		goto b2
	}
	o3 = 0
b3:
	ht = l0 + 30216
	dp = o3
	o4 = l0 + 95752
b1:
	eB = o4 - ht
	if u(l-dp) < u(eB) {
		goto k
	}
	if dp != 0 {
		goto b4
	}
	o5 = 0
b5:
	g = o5 - l1
	goto a
ae:
	if dU < x {
		goto b6
	}
	gV = l1
	mY = dU
	gW = fq
b7:
	rT = *I(p.Add(a, v(u(c))+112))
	rU = *I(p.Add(a, v(u(c))+116))
	if rT != rU {
		g = V
		goto a
	}
	rV = *I(p.Add(a, v(u(c))+108))
	if rV != 32 {
		g = V
		goto a
	}
	mZ = mY - dI
	if x <= mZ {
		o0 = gV
		o1 = gW
		goto af
	}
	m0 = l0 + 95752
	m1 = l0 + 30216
	m2 = l + -32
	e = gV
	gX = mZ
	b9 = gW
b8:
	E = c + 160 + gX&7*12
	rW = *I(p.Add(a, v(u(l0))+v(k[68])))
	if rW != 2 {
		goto b9
	}
	F = *I(p.Add(a, v(u(c))+268))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	el = F + be
	gY = *I(p.Add(a, v(u(l0))+v(k[66])))
	if u(el) <= u(gY) {
		goto ca
	}
	if gY == F {
		S = e
		bf = be
		goto cb
	}
	aP = gY - F
	if u(l-e) < u(aP) {
		goto k
	}
	gZ = e + aP
	if aP < 8 {
		goto cc
	}
	m3 = e - F
	if m3 < -7 {
		goto cd
	}
cc:
	if aP < 1 {
		goto ag
	}
	g0 = e
	g1 = F
ce:
	rX = i(*B(p.Add(a, base.MemoryEA(m, v(u(g1)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(g0)), 0, 1))) = b(rX)
	m4 = 1
	m5 = g0 + m4
	if u(m5) < u(gZ) {
		g0 = m5
		g1 = g1 + m4
		goto ce
	}
ag:
	nf = be - aP
	*I(p.Add(a, u(E))) = nf
	S = e + aP
	bf = nf
cb:
	*I(p.Add(a, v(u(l0))+v(k[68]))) = 0
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	*I(p.Add(a, v(u(c))+268)) = m1
	if 65536 < bf {
		goto ah
	}
	df = *I(p.Add(a, v(u(E))+4))
	ar = df + bf
	if u(m2) < u(S+ar) {
		goto ah
	}
	if u(ar+32) <= u(l-S) {
		goto cf
	}
ah:
	ng = 8
	g6 = c + ng
	rZ = *I(p.Add(a, base.MemoryEA(m, v(u(E+ng)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = rZ
	tL = *J(p.Add(a, u(E)))
	*J(p.Add(a, v(u(c))+8)) = tL
	nh = c + 268
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(g6)), 4, 4)))
	dh = *I(p.Add(a, u(g6)))
	ni = dg + dh
	if u(l-S) < u(ni) {
		en = -70
		goto y
	}
	nj = -20
	g7 = *I(p.Add(a, base.MemoryEA(m, v(u(nh)), 0, 4)))
	if u(m0-g7) < u(dh) {
		en = nj
		goto y
	}
	bg = S + dh
	g8 = *I(p.Add(a, base.MemoryEA(m, v(u(g6)), 8, 4)))
	nk = bg - g8
	nl = l + -32
	Fn65999(m, S, nl, g7, dh, 0)
	a = m.M
	*I(p.Add(a, u(nh))) = g7 + dh
	if u(bg-f) < u(g8) {
		goto cg
	}
	nq = dg
	nr = bg
	ns = nk
ch:
	Fn65999(m, nr, nl, ns, nq, 1)
	a = m.M
ai:
	en = ni
y:
	ah = en
h:
	if u(ah) < 4294967177 {
		goto ci
	}
	g = ah
	goto a
bc:
	qT = Fn65995(m, l0, l1, l2, aE, br, x, bs)
	a = m.M
	g = qT
	goto a
R:
	iE = *I(p.Add(a, v(u(l0))+v(k[68])))
	if iE != 1 {
		goto cj
	}
	qg = *I(p.Add(a, v(u(l0))+v(k[67])))
	l = qg
ck:
	iH = *I(p.Add(a, v(u(l0))+v(k[70])))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 268, 4))) = iH
	fq = *I(p.Add(a, v(u(l0))+v(k[66])))
	if x != 0 {
		goto cl
	}
	ez = iH
	cB = l1
	o2 = iE
	hs = fq
	goto ad
a9:
	if x != 0 {
		goto cm
	}
	iv = 0
	iB = iv
	fo = iv
cn:
	if bp == 0 {
		iC = iB
		iD = fo
		goto bb
	}
	*I(p.Add(a, v(u(l0))+v(k[72]))) = 0
	fp = fo
	goto R
a5:
	ff = l2
	goto a6
a7:
	ip = ff
	goto a8
cm:
	iw = *I(p.Add(a, v(u(l0))+8))
	ix = *I(p.Add(a, base.MemoryEA(m, v(u(iw)), 4, 4)))
	iy = 0
	fj = iy
	fk = iw + 10
	fl = 1
	iz = iy
co:
	qd = i(*B(p.Add(a, base.MemoryEA(m, v(u(fk)), 0, 1))))
	fm = qd & 255
	if u(fm) < u(fj) {
		goto cp
	}
	fn = fm
cq:
	iA = iz + base.B2i32(22 < u(fm))
	if i(u(fl)>>(uint(ix)%32)) == 0 {
		fj = fn
		fk = fk + 8
		fl = fl + 1
		iz = iA
		goto co
	}
	iB = iA << (uint(8-ix) % 32)
	fo = base.B2i32(25 < u(fn))
	goto cn
cp:
	fn = fj
	goto cq
cj:
	iF = 0
	if iF < l2 {
		goto cr
	}
	iG = iF
cs:
	l = l1 + iG
	goto ck
cr:
	iG = l2
	goto cs
cl:
	T = *I(p.Add(a, v(u(l0))+v(k[84])))
	U = *I(p.Add(a, v(u(l0))+v(k[71])))
	f = *I(p.Add(a, v(u(l0))+v(k[85])))
	*I(p.Add(a, v(u(l0))+v(k[75]))) = 1
	qh = *I(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[86]))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+156)), 0, 4))) = qh
	pc = l0 + i(k[87])
	sq = *J(p.Add(a, base.MemoryEA(m, v(u(pc)), 0, 8)))
	*J(p.Add(a, v(u(c))+148)) = sq
	V = -20
	if bo == bq {
		g = V
		goto a
	}
	*I(p.Add(a, v(u(c))+116)) = aE
	iI = 4
	*I(p.Add(a, v(u(c))+120)) = aE + iI
	if u(br) < u(iI) {
		goto ct
	}
	iJ = aT + -4
	*I(p.Add(a, v(u(c))+112)) = iJ
	fr = *I(p.Add(a, base.MemoryEA(m, v(u(iJ)), 0, 4)))
	*I(p.Add(a, v(u(c))+104)) = fr
	if u(fr) < 16777216 {
		g = V
		goto a
	}
	*I(p.Add(a, v(u(c))+108)) = 8 - (base.I32_clz(i(u(fr)>>24)) ^ 31)
	if !(u(br) <= 4294967176) {
		g = V
		goto a
	}
cu:
	iM = 8
	if x < iM {
		goto cv
	}
	dI = iM
cw:
	ft = c + 148
	N = c + 104
	iN = c + 124
	iO = *I(p.Add(a, u(l0)))
	qk = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	iP = *I(p.Add(a, base.MemoryEA(m, v(u(iO)), 4, 4)))
	aU = qk + iP
	*I(p.Add(a, v(u(N))+4)) = aU
	ql = *I(p.Add(a, u(N)))
	qm = *I(p.Add(a, base.MemoryEA(m, v(u(iP<<2)), 14733184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(iN)), 0, 4))) = i(u(ql)>>(uint(0-aU)%32)) & qm
	if u(aU) < 33 {
		goto cx
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4))) = 14733312
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(iN)), 4, 4))) = iO + 8
	iT = c + 132
	O = c + 104
	iU = *I(p.Add(a, v(u(l0))+8))
	qq = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	iV = *I(p.Add(a, base.MemoryEA(m, v(u(iU)), 4, 4)))
	aV = qq + iV
	*I(p.Add(a, v(u(O))+4)) = aV
	qr = *I(p.Add(a, u(O)))
	qs = *I(p.Add(a, base.MemoryEA(m, v(u(iV<<2)), 14733184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(iT)), 0, 4))) = i(u(qr)>>(uint(0-aV)%32)) & qs
	if u(aV) < 33 {
		goto cy
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4))) = 14733312
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(iT)), 4, 4))) = iU + 8
	iZ = c + 140
	P = c + 104
	i0 = *I(p.Add(a, v(u(l0))+4))
	qw = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	i1 = *I(p.Add(a, base.MemoryEA(m, v(u(i0)), 4, 4)))
	aW = qw + i1
	*I(p.Add(a, v(u(P))+4)) = aW
	qx = *I(p.Add(a, u(P)))
	qy = *I(p.Add(a, base.MemoryEA(m, v(u(i1<<2)), 14733184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(iZ)), 0, 4))) = i(u(qx)>>(uint(0-aW)%32)) & qy
	if u(aW) < 33 {
		goto cz
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4))) = 14733312
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(iZ)), 4, 4))) = i0 + 8
	if 1 <= x {
		goto cA
	}
	dU = 0
	goto ae
ct:
	*I(p.Add(a, v(u(c))+112)) = aE
	fs = i(*B(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 1))))
	*I(p.Add(a, v(u(c))+104)) = fs
	switch br + -2 {
	case 0:
		iK = fs
		goto aj
	case 1:
		goto cB
	default:
	}
cC:
	iL = i(*B(p.Add(a, base.MemoryEA(m, v(u(aT+-1)), 0, 1))))
	if iL == 0 {
		g = V
		goto a
	}
	*I(p.Add(a, v(u(c))+108)) = base.I32_clz(iL) - br<<3 + 9
	goto cu
aj:
	qj = i(*B(p.Add(a, base.MemoryEA(m, v(u(aE)), 1, 1))))
	*I(p.Add(a, v(u(c))+104)) = qj<<8 + iK
	goto cC
cB:
	qi = i(*B(p.Add(a, base.MemoryEA(m, v(u(aE)), 2, 1))))
	iK = qi<<16 | fs
	goto aj
cv:
	dI = x
	goto cw
cx:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	qn = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 16, 4)))
	if !(u(bt) < u(qn)) {
		*I(p.Add(a, v(u(N))+4)) = aU & 7
		iQ = bt - i(u(aU)>>3)
		*I(p.Add(a, v(u(N))+8)) = iQ
		qo = *I(p.Add(a, base.MemoryEA(m, v(u(iQ)), 0, 4)))
		*I(p.Add(a, u(N))) = qo
		goto z
	}
	fu = *I(p.Add(a, v(u(N))+12))
	if bt == fu {
		goto z
	}
	iR = i(u(aU) >> 3)
	if u(bt-iR) < u(fu) {
		goto cD
	}
	fv = iR
cE:
	*I(p.Add(a, v(u(N))+4)) = aU - fv<<3
	iS = bt - fv
	*I(p.Add(a, v(u(N))+8)) = iS
	qp = *I(p.Add(a, base.MemoryEA(m, v(u(iS)), 0, 4)))
	*I(p.Add(a, u(N))) = qp
	goto z
cD:
	fv = bt - fu
	goto cE
cy:
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	qt = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 4)))
	if !(u(bu) < u(qt)) {
		*I(p.Add(a, v(u(O))+4)) = aV & 7
		iW = bu - i(u(aV)>>3)
		*I(p.Add(a, v(u(O))+8)) = iW
		qu = *I(p.Add(a, base.MemoryEA(m, v(u(iW)), 0, 4)))
		*I(p.Add(a, u(O))) = qu
		goto A
	}
	fw = *I(p.Add(a, v(u(O))+12))
	if bu == fw {
		goto A
	}
	iX = i(u(aV) >> 3)
	if u(bu-iX) < u(fw) {
		goto cF
	}
	fx = iX
cG:
	*I(p.Add(a, v(u(O))+4)) = aV - fx<<3
	iY = bu - fx
	*I(p.Add(a, v(u(O))+8)) = iY
	qv = *I(p.Add(a, base.MemoryEA(m, v(u(iY)), 0, 4)))
	*I(p.Add(a, u(O))) = qv
	goto A
cF:
	fx = bu - fw
	goto cG
cz:
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	qz = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 16, 4)))
	if !(u(bv) < u(qz)) {
		*I(p.Add(a, v(u(P))+4)) = aW & 7
		i2 = bv - i(u(aW)>>3)
		*I(p.Add(a, v(u(P))+8)) = i2
		qA = *I(p.Add(a, base.MemoryEA(m, v(u(i2)), 0, 4)))
		*I(p.Add(a, u(P))) = qA
		goto B
	}
	fy = *I(p.Add(a, v(u(P))+12))
	if bv == fy {
		goto B
	}
	i3 = i(u(aW) >> 3)
	if u(bv-i3) < u(fy) {
		goto cH
	}
	fz = i3
cI:
	*I(p.Add(a, v(u(P))+4)) = aW - fz<<3
	i4 = bv - fz
	*I(p.Add(a, v(u(P))+8)) = i4
	qB = *I(p.Add(a, base.MemoryEA(m, v(u(i4)), 0, 4)))
	*I(p.Add(a, u(P))) = qB
	goto B
cH:
	fz = bv - fy
	goto cI
cA:
	qC = *I(p.Add(a, v(u(c))+112))
	qD = *I(p.Add(a, v(u(c))+152))
	qE = *I(p.Add(a, v(u(c))+148))
	qF = *I(p.Add(a, v(u(c))+108))
	t = *I(p.Add(a, v(u(c))+116))
	bw = *I(p.Add(a, v(u(c))+120))
	qG = *I(p.Add(a, v(u(c))+136))
	qH = *I(p.Add(a, v(u(c))+144))
	qI = *I(p.Add(a, v(u(c))+128))
	qJ = *I(p.Add(a, v(u(c))+124))
	qK = *I(p.Add(a, v(u(c))+140))
	qL = *I(p.Add(a, v(u(c))+132))
	qM = *I(p.Add(a, v(u(c))+104))
	Z = qM
	r = qC
	bx = qF
	cK = c + 160
	by = qE
	fA = x + -1
	dJ = qD
	fB = qJ
	fC = qK
	fD = qL
	i5 = dI
cJ:
	fE = 3
	dK = qI + fB<<(uint(fE)%32)
	dL = i(*B(p.Add(a, base.MemoryEA(m, v(u(dK)), 2, 1))))
	dM = qH + fC<<(uint(fE)%32)
	dN = i(*B(p.Add(a, base.MemoryEA(m, v(u(dM)), 2, 1))))
	dO = qG + fD<<(uint(fE)%32)
	i6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(dO)), 3, 1))))
	i7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(dM)), 3, 1))))
	i8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(dK)), 3, 1))))
	qN = i(*H(p.Add(a, u(dO))))
	qO = i(*H(p.Add(a, u(dM))))
	qP = i(*H(p.Add(a, u(dK))))
	fF = *I(p.Add(a, base.MemoryEA(m, v(u(dO)), 4, 4)))
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(dK)), 4, 4)))
	i9 = *I(p.Add(a, base.MemoryEA(m, v(u(dM)), 4, 4)))
	bz = i(*B(p.Add(a, v(u(dO))+2)))
	if u(bz) < 2 {
		goto cK
	}
	ax = bx + bz
	ja = Z << (uint(bx) % 32)
	if fp == 0 {
		goto ak
	}
	if u(bz) < 25 {
		goto ak
	}
	jb = 5
	aX = ax + -5
	if u(aX) < 33 {
		goto cL
	}
	jc = 14733312
	*I(p.Add(a, v(u(c))+112)) = jc
	cM = Z
	dP = jc
	cN = aX
C:
	ji = cN + 5
	*I(p.Add(a, v(u(c))+108)) = ji
	aY = cM
	aZ = dP
	a0 = ji
	a1 = i(u(ja)>>(uint(jb-bz)%32))<<(uint(jb)%32) + fF + i(u(cM<<(uint(cN)%32))>>27)
j:
	*I(p.Add(a, v(u(c))+156)) = dJ
	bA = aY
	al = aZ
	cO = a0
	cP = a1
	dS = by
al:
	*I(p.Add(a, v(u(c))+148)) = cP
	*I(p.Add(a, v(u(c))+152)) = dS
	if dN != 0 {
		goto cM
	}
	ay = cO
	jw = i9
cN:
	if u(dN+dL) < 20 {
		a2 = bA
		aa = al
		a3 = ay
		goto n
	}
	if u(ay) < 33 {
		goto cO
	}
	jx = 14733312
	*I(p.Add(a, v(u(c))+112)) = jx
	a2 = bA
	aa = jx
	a3 = ay
n:
	if dL != 0 {
		goto cP
	}
	jE = cL
	aF = a3
cQ:
	if u(aF) < 33 {
		goto cR
	}
	jF = 14733312
	*I(p.Add(a, v(u(c))+112)) = jF
	aG = a2
	ab = jF
	cQ = aF
D:
	if fA == 0 {
		cU = aG
		cV = ab
		cW = cQ
		cX = fB
		cY = fC
		cZ = fD
		goto o
	}
	jL = 2
	qQ = *I(p.Add(a, base.MemoryEA(m, v(u(i8<<(uint(jL)%32))), 14733184, 4)))
	jM = 0
	jN = cQ + i8
	cR = qQ&i(u(aG)>>(uint(jM-jN)%32)) + qP
	*I(p.Add(a, v(u(c))+124)) = cR
	qR = *I(p.Add(a, base.MemoryEA(m, v(u(i7<<(uint(jL)%32))), 14733184, 4)))
	aH = jN + i7
	cS = qR&i(u(aG)>>(uint(jM-aH)%32)) + qO
	*I(p.Add(a, v(u(c))+140)) = cS
	if u(aH) < 33 {
		goto cS
	}
	jO = 14733312
	*I(p.Add(a, v(u(c))+112)) = jO
	bB = aG
	am = jO
	dT = aH
E:
	az = dT + i6
	*I(p.Add(a, v(u(c))+108)) = az
	qS = *I(p.Add(a, base.MemoryEA(m, v(u(i6<<2)), 14733184, 4)))
	cT = i(u(bB)>>(uint(0-az)%32))&qS + qN
	*I(p.Add(a, v(u(c))+132)) = cT
	if u(az) < 33 {
		goto cT
	}
	jU = 14733312
	*I(p.Add(a, v(u(c))+112)) = jU
	cU = bB
	cV = jU
	cW = az
	cX = cR
	cY = cS
	cZ = cT
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(cK)), 0, 4))) = jE
	*I(p.Add(a, base.MemoryEA(m, v(u(cK+8)), 0, 4))) = cP
	*I(p.Add(a, base.MemoryEA(m, v(u(cK+4)), 0, 4))) = jw
	j0 = -1
	j1 = i5 + j0
	if j1 != 0 {
		Z = cU
		r = cV
		bx = cW
		cK = cK + 12
		by = cP
		fA = fA + j0
		dJ = dS
		fB = cX
		fC = cY
		fD = cZ
		i5 = j1
		goto cJ
	}
	dU = dI
	goto ae
cK:
	if bz != 0 {
		goto cU
	}
	if cL != 0 {
		goto cV
	}
	jp = dJ
cW:
	if cL != 0 {
		goto cX
	}
	jq = by
cY:
	bA = Z
	al = r
	cO = bx
	cP = jp
	dS = jq
	goto al
ak:
	dQ = i(u(ja)>>(uint(0-bz)%32)) + fF
	*I(p.Add(a, v(u(c))+108)) = ax
	if u(ax) < 33 {
		goto cZ
	}
	jj = 14733312
	*I(p.Add(a, v(u(c))+112)) = jj
	aY = Z
	aZ = jj
	a0 = ax
	a1 = dQ
	goto j
cL:
	if !(u(r) < u(bw)) {
		jd = aX & 7
		*I(p.Add(a, v(u(c))+108)) = jd
		fG = r - i(u(aX)>>3)
		*I(p.Add(a, v(u(c))+112)) = fG
		je = *I(p.Add(a, base.MemoryEA(m, v(u(fG)), 0, 4)))
		*I(p.Add(a, v(u(c))+104)) = je
		cM = je
		dP = fG
		cN = jd
		goto C
	}
	if r == t {
		cM = Z
		dP = r
		cN = aX
		goto C
	}
	jf = i(u(aX) >> 3)
	if u(r-jf) < u(t) {
		goto c0
	}
	fH = jf
c1:
	jg = aX - fH<<3
	*I(p.Add(a, v(u(c))+108)) = jg
	fI = r - fH
	*I(p.Add(a, v(u(c))+112)) = fI
	jh = *I(p.Add(a, base.MemoryEA(m, v(u(fI)), 0, 4)))
	*I(p.Add(a, v(u(c))+104)) = jh
	cM = jh
	dP = fI
	cN = jg
	goto C
c0:
	fH = r - t
	goto c1
cZ:
	if !(u(r) < u(bw)) {
		jk = ax & 7
		*I(p.Add(a, v(u(c))+108)) = jk
		fJ = r - i(u(ax)>>3)
		*I(p.Add(a, v(u(c))+112)) = fJ
		jl = *I(p.Add(a, base.MemoryEA(m, v(u(fJ)), 0, 4)))
		*I(p.Add(a, v(u(c))+104)) = jl
		aY = jl
		aZ = fJ
		a0 = jk
		a1 = dQ
		goto j
	}
	if r == t {
		aY = Z
		aZ = r
		a0 = ax
		a1 = dQ
		goto j
	}
	jm = i(u(ax) >> 3)
	if u(r-jm) < u(t) {
		goto c2
	}
	fK = jm
c3:
	jn = ax - fK<<3
	*I(p.Add(a, v(u(c))+108)) = jn
	fL = r - fK
	*I(p.Add(a, v(u(c))+112)) = fL
	jo = *I(p.Add(a, base.MemoryEA(m, v(u(fL)), 0, 4)))
	*I(p.Add(a, v(u(c))+104)) = jo
	aY = jo
	aZ = fL
	a0 = jn
	a1 = dQ
	goto j
c2:
	fK = r - t
	goto c3
cU:
	dR = bx + 1
	*I(p.Add(a, v(u(c))+108)) = dR
	fM = fF + i(u(Z<<(uint(bx)%32))>>31) + base.B2i32(cL == 0)
	if fM != 3 {
		goto c4
	}
	jr = -1
	js = by + jr
	if js != 0 {
		goto c5
	}
	jt = jr
c6:
	aY = Z
	aZ = r
	a0 = dR
	a1 = jt
	goto j
cV:
	jp = by
	goto cW
cX:
	jq = dJ
	goto cY
c4:
	ju = *I(p.Add(a, base.MemoryEA(m, v(u(ft+fM<<2)), 0, 4)))
	if ju != 0 {
		goto c7
	}
	fN = -1
c8:
	if fM == 1 {
		bA = Z
		al = r
		cO = dR
		cP = fN
		dS = by
		goto al
	}
	aY = Z
	aZ = r
	a0 = dR
	a1 = fN
	goto j
c5:
	jt = js
	goto c6
c7:
	fN = ju
	goto c8
cM:
	jv = cO + dN
	*I(p.Add(a, v(u(c))+108)) = jv
	ay = jv
	jw = i(u(bA<<(uint(cO)%32))>>(uint(0-dN)%32)) + i9
	goto cN
cO:
	if !(u(al) < u(bw)) {
		jy = ay & 7
		*I(p.Add(a, v(u(c))+108)) = jy
		fO = al - i(u(ay)>>3)
		*I(p.Add(a, v(u(c))+112)) = fO
		jz = *I(p.Add(a, base.MemoryEA(m, v(u(fO)), 0, 4)))
		*I(p.Add(a, v(u(c))+104)) = jz
		a2 = jz
		aa = fO
		a3 = jy
		goto n
	}
	if al == t {
		a2 = bA
		aa = al
		a3 = ay
		goto n
	}
	jA = i(u(ay) >> 3)
	if u(al-jA) < u(t) {
		goto c9
	}
	fP = jA
da:
	jB = ay - fP<<3
	*I(p.Add(a, v(u(c))+108)) = jB
	fQ = al - fP
	*I(p.Add(a, v(u(c))+112)) = fQ
	jC = *I(p.Add(a, base.MemoryEA(m, v(u(fQ)), 0, 4)))
	*I(p.Add(a, v(u(c))+104)) = jC
	a2 = jC
	aa = fQ
	a3 = jB
	goto n
c9:
	fP = al - t
	goto da
cP:
	jD = a3 + dL
	*I(p.Add(a, v(u(c))+108)) = jD
	jE = i(u(a2<<(uint(a3)%32))>>(uint(0-dL)%32)) + cL
	aF = jD
	goto cQ
cR:
	if !(u(aa) < u(bw)) {
		jG = aF & 7
		*I(p.Add(a, v(u(c))+108)) = jG
		fR = aa - i(u(aF)>>3)
		*I(p.Add(a, v(u(c))+112)) = fR
		jH = *I(p.Add(a, base.MemoryEA(m, v(u(fR)), 0, 4)))
		*I(p.Add(a, v(u(c))+104)) = jH
		aG = jH
		ab = fR
		cQ = jG
		goto D
	}
	if aa == t {
		aG = a2
		ab = aa
		cQ = aF
		goto D
	}
	jI = i(u(aF) >> 3)
	if u(aa-jI) < u(t) {
		goto db
	}
	fS = jI
dc:
	jJ = aF - fS<<3
	*I(p.Add(a, v(u(c))+108)) = jJ
	fT = aa - fS
	*I(p.Add(a, v(u(c))+112)) = fT
	jK = *I(p.Add(a, base.MemoryEA(m, v(u(fT)), 0, 4)))
	*I(p.Add(a, v(u(c))+104)) = jK
	aG = jK
	ab = fT
	cQ = jJ
	goto D
db:
	fS = aa - t
	goto dc
cS:
	if !(u(ab) < u(bw)) {
		jP = aH & 7
		*I(p.Add(a, v(u(c))+108)) = jP
		fU = ab - i(u(aH)>>3)
		*I(p.Add(a, v(u(c))+112)) = fU
		jQ = *I(p.Add(a, base.MemoryEA(m, v(u(fU)), 0, 4)))
		*I(p.Add(a, v(u(c))+104)) = jQ
		bB = jQ
		am = fU
		dT = jP
		goto E
	}
	if ab == t {
		bB = aG
		am = ab
		dT = aH
		goto E
	}
	jR = i(u(aH) >> 3)
	if u(ab-jR) < u(t) {
		goto dd
	}
	fV = jR
de:
	jS = aH - fV<<3
	*I(p.Add(a, v(u(c))+108)) = jS
	fW = ab - fV
	*I(p.Add(a, v(u(c))+112)) = fW
	jT = *I(p.Add(a, base.MemoryEA(m, v(u(fW)), 0, 4)))
	*I(p.Add(a, v(u(c))+104)) = jT
	bB = jT
	am = fW
	dT = jS
	goto E
dd:
	fV = ab - t
	goto de
cT:
	if !(u(am) < u(bw)) {
		jV = az & 7
		*I(p.Add(a, v(u(c))+108)) = jV
		fX = am - i(u(az)>>3)
		*I(p.Add(a, v(u(c))+112)) = fX
		jW = *I(p.Add(a, base.MemoryEA(m, v(u(fX)), 0, 4)))
		*I(p.Add(a, v(u(c))+104)) = jW
		cU = jW
		cV = fX
		cW = jV
		cX = cR
		cY = cS
		cZ = cT
		goto o
	}
	if am == t {
		cU = bB
		cV = am
		cW = az
		cX = cR
		cY = cS
		cZ = cT
		goto o
	}
	jX = i(u(az) >> 3)
	if u(am-jX) < u(t) {
		goto df
	}
	fY = jX
dg:
	jY = az - fY<<3
	*I(p.Add(a, v(u(c))+108)) = jY
	fZ = am - fY
	*I(p.Add(a, v(u(c))+112)) = fZ
	jZ = *I(p.Add(a, base.MemoryEA(m, v(u(fZ)), 0, 4)))
	*I(p.Add(a, v(u(c))+104)) = jZ
	cU = jZ
	cV = fZ
	cW = jY
	cX = cR
	cY = cS
	cZ = cT
	goto o
df:
	fY = am - t
	goto dg
b6:
	j2 = l0 + 95752
	j3 = l0 + 30216
	j4 = l + -32
	d = l1
	bC = dU
	bD = fq
dh:
	qU = *I(p.Add(a, v(u(c))+128))
	qV = *I(p.Add(a, v(u(c))+124))
	f0 = 3
	dV = qU + qV<<(uint(f0)%32)
	dW = i(*B(p.Add(a, base.MemoryEA(m, v(u(dV)), 2, 1))))
	qW = *I(p.Add(a, v(u(c))+144))
	qX = *I(p.Add(a, v(u(c))+140))
	dX = qW + qX<<(uint(f0)%32)
	dY = i(*B(p.Add(a, base.MemoryEA(m, v(u(dX)), 2, 1))))
	qY = *I(p.Add(a, v(u(c))+136))
	qZ = *I(p.Add(a, v(u(c))+132))
	dZ = qY + qZ<<(uint(f0)%32)
	j5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(dZ)), 3, 1))))
	j6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(dX)), 3, 1))))
	j7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(dV)), 3, 1))))
	q0 = i(*H(p.Add(a, u(dZ))))
	q1 = i(*H(p.Add(a, u(dX))))
	q2 = i(*H(p.Add(a, u(dV))))
	f1 = *I(p.Add(a, base.MemoryEA(m, v(u(dZ)), 4, 4)))
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(dV)), 4, 4)))
	j8 = *I(p.Add(a, base.MemoryEA(m, v(u(dX)), 4, 4)))
	a4 = i(*B(p.Add(a, v(u(dZ))+2)))
	if u(a4) < 2 {
		goto di
	}
	if fp == 0 {
		goto am
	}
	if u(a4) < 25 {
		goto am
	}
	f2 = *I(p.Add(a, v(u(c))+104))
	j9 = *I(p.Add(a, v(u(c))+108))
	ka = 5
	a5 = a4 + j9 + -5
	if u(a5) < 33 {
		goto dj
	}
	*I(p.Add(a, v(u(c))+112)) = 14733312
	c1 = a5
	d0 = f2
F:
	ki = c1 + 5
	*I(p.Add(a, v(u(c))+108)) = ki
	c2 = ki
	bG = i(u(f2<<(uint(j9)%32))>>(uint(ka-a4)%32))<<(uint(ka)%32) + f1 + i(u(d0<<(uint(c1)%32))>>27)
p:
	sr = *J(p.Add(a, v(u(c))+148))
	*I(p.Add(a, v(u(c))+148)) = bG
	*J(p.Add(a, v(u(c))+152)) = sr
	c3 = c2
	d2 = bG
an:
	if dY != 0 {
		goto dk
	}
	aA = c3
	gb = j8
dl:
	if u(dY+dW) < 20 {
		a6 = aA
		goto q
	}
	if u(aA) < 33 {
		goto dm
	}
	*I(p.Add(a, v(u(c))+112)) = 14733312
	a6 = aA
q:
	if dW != 0 {
		goto dn
	}
	aJ = a6
	ge = c0
do:
	if u(aJ) < 33 {
		goto dp
	}
	kG = 14733312
	*I(p.Add(a, v(u(c))+112)) = kG
	an = kG
	d3 = aJ
G:
	if bC == x+-1 {
		goto r
	}
	d4 = *I(p.Add(a, v(u(c))+104))
	kK = 0
	kL = d3 + j7
	kM = 2
	rl = *I(p.Add(a, base.MemoryEA(m, v(u(j7<<(uint(kM)%32))), 14733184, 4)))
	*I(p.Add(a, v(u(c))+124)) = i(u(d4)>>(uint(kK-kL)%32))&rl + q2
	rm = *I(p.Add(a, base.MemoryEA(m, v(u(j6<<(uint(kM)%32))), 14733184, 4)))
	aK = kL + j6
	*I(p.Add(a, v(u(c))+140)) = rm&i(u(d4)>>(uint(kK-aK)%32)) + q1
	if u(aK) < 33 {
		goto dq
	}
	kN = 14733312
	*I(p.Add(a, v(u(c))+112)) = kN
	d5 = d4
	aB = kN
	d6 = aK
H:
	a8 = d6 + j5
	*I(p.Add(a, v(u(c))+108)) = a8
	ro = *I(p.Add(a, base.MemoryEA(m, v(u(j5<<2)), 14733184, 4)))
	*I(p.Add(a, v(u(c))+132)) = i(u(d5)>>(uint(0-a8)%32))&ro + q0
	if u(a8) < 33 {
		goto dr
	}
	*I(p.Add(a, v(u(c))+112)) = 14733312
r:
	rs = *I(p.Add(a, v(u(l0))+v(k[68])))
	if rs != 2 {
		goto ds
	}
	z = *I(p.Add(a, v(u(c))+268))
	Q = c + 160 + bC&7*12
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	d7 = z + a9
	gq = *I(p.Add(a, v(u(l0))+v(k[66])))
	if u(d7) <= u(gq) {
		goto dt
	}
	if gq == z {
		ba = a9
		R = d
		goto du
	}
	aL = gq - z
	if u(l-d) < u(aL) {
		goto k
	}
	gr = d + aL
	if aL < 8 {
		goto dv
	}
	kW = d - z
	if kW < -7 {
		goto dw
	}
dv:
	if aL < 1 {
		goto ao
	}
	gs = d
	gt = z
dx:
	rt = i(*B(p.Add(a, base.MemoryEA(m, v(u(gt)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(gs)), 0, 1))) = b(rt)
	kX = 1
	kY = gs + kX
	if u(kY) < u(gr) {
		gs = kY
		gt = gt + kX
		goto dx
	}
ao:
	k8 = a9 - aL
	*I(p.Add(a, u(Q))) = k8
	ba = k8
	R = d + aL
du:
	*I(p.Add(a, v(u(l0))+v(k[68]))) = 0
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	*I(p.Add(a, v(u(c))+268)) = j3
	if 65536 < ba {
		goto ap
	}
	c4 = *I(p.Add(a, v(u(Q))+4))
	ao = c4 + ba
	if u(j4) < u(R+ao) {
		goto ap
	}
	if u(ao+32) <= u(l-R) {
		goto dy
	}
ap:
	gy = c + 56
	rv = *I(p.Add(a, base.MemoryEA(m, v(u(Q+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 4))) = rv
	sy = *J(p.Add(a, u(Q)))
	*J(p.Add(a, v(u(c))+56)) = sy
	k9 = c + 268
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(gy)), 4, 4)))
	c6 = *I(p.Add(a, u(gy)))
	la = c5 + c6
	if u(l-R) < u(la) {
		d9 = -70
		goto I
	}
	lb = -20
	gz = *I(p.Add(a, base.MemoryEA(m, v(u(k9)), 0, 4)))
	if u(j2-gz) < u(c6) {
		d9 = lb
		goto I
	}
	bb = R + c6
	gA = *I(p.Add(a, base.MemoryEA(m, v(u(gy)), 8, 4)))
	lc = bb - gA
	ld = l + -32
	Fn65999(m, R, ld, gz, c6, 0)
	a = m.M
	*I(p.Add(a, u(k9))) = gz + c6
	if u(bb-f) < u(gA) {
		goto dz
	}
	li = c5
	lj = bb
	lk = lc
dA:
	Fn65999(m, lj, ld, lk, li, 1)
	a = m.M
aq:
	d9 = la
I:
	ad = d9
i:
	if u(ad) <= 4294967176 {
		goto dB
	}
	g = ad
	goto a
dC:
	gV = gT
	mY = x
	gW = gU
	goto b7
di:
	if a4 != 0 {
		goto dD
	}
	kp = *I(p.Add(a, v(u(c))+152))
	kq = *I(p.Add(a, v(u(c))+148))
	if c0 != 0 {
		goto dE
	}
	kr = kq
dF:
	*I(p.Add(a, v(u(c))+152)) = kr
	if c0 != 0 {
		goto dG
	}
	f7 = kp
dH:
	*I(p.Add(a, v(u(c))+148)) = f7
	q8 = *I(p.Add(a, v(u(c))+108))
	c3 = q8
	d2 = f7
	goto an
am:
	kj = *I(p.Add(a, v(u(c))+108))
	aI = kj + a4
	*I(p.Add(a, v(u(c))+108)) = aI
	q4 = *I(p.Add(a, v(u(c))+104))
	d1 = i(u(q4<<(uint(kj)%32))>>(uint(0-a4)%32)) + f1
	if u(aI) < 33 {
		goto dI
	}
	*I(p.Add(a, v(u(c))+112)) = 14733312
	c2 = aI
	bG = d1
	goto p
dj:
	bE = *I(p.Add(a, v(u(c))+112))
	q3 = *I(p.Add(a, v(u(c))+120))
	if !(u(bE) < u(q3)) {
		kb = a5 & 7
		*I(p.Add(a, v(u(c))+108)) = kb
		kc = bE - i(u(a5)>>3)
		*I(p.Add(a, v(u(c))+112)) = kc
		kd = *I(p.Add(a, base.MemoryEA(m, v(u(kc)), 0, 4)))
		*I(p.Add(a, v(u(c))+104)) = kd
		c1 = kb
		d0 = kd
		goto F
	}
	f3 = *I(p.Add(a, v(u(c))+116))
	if bE == f3 {
		c1 = a5
		d0 = f2
		goto F
	}
	ke = i(u(a5) >> 3)
	if u(bE-ke) < u(f3) {
		goto dJ
	}
	f4 = ke
dK:
	kf = a5 - f4<<3
	*I(p.Add(a, v(u(c))+108)) = kf
	kg = bE - f4
	*I(p.Add(a, v(u(c))+112)) = kg
	kh = *I(p.Add(a, base.MemoryEA(m, v(u(kg)), 0, 4)))
	*I(p.Add(a, v(u(c))+104)) = kh
	c1 = kf
	d0 = kh
	goto F
dJ:
	f4 = bE - f3
	goto dK
dI:
	bF = *I(p.Add(a, v(u(c))+112))
	q5 = *I(p.Add(a, v(u(c))+120))
	if !(u(bF) < u(q5)) {
		kk = aI & 7
		*I(p.Add(a, v(u(c))+108)) = kk
		kl = bF - i(u(aI)>>3)
		*I(p.Add(a, v(u(c))+112)) = kl
		q6 = *I(p.Add(a, base.MemoryEA(m, v(u(kl)), 0, 4)))
		*I(p.Add(a, v(u(c))+104)) = q6
		c2 = kk
		bG = d1
		goto p
	}
	f5 = *I(p.Add(a, v(u(c))+116))
	if bF == f5 {
		c2 = aI
		bG = d1
		goto p
	}
	km = i(u(aI) >> 3)
	if u(bF-km) < u(f5) {
		goto dL
	}
	f6 = km
dM:
	kn = aI - f6<<3
	*I(p.Add(a, v(u(c))+108)) = kn
	ko = bF - f6
	*I(p.Add(a, v(u(c))+112)) = ko
	q7 = *I(p.Add(a, base.MemoryEA(m, v(u(ko)), 0, 4)))
	*I(p.Add(a, v(u(c))+104)) = q7
	c2 = kn
	bG = d1
	goto p
dL:
	f6 = bF - f5
	goto dM
dD:
	ks = *I(p.Add(a, v(u(c))+108))
	kt = ks + 1
	*I(p.Add(a, v(u(c))+108)) = kt
	q9 = *I(p.Add(a, v(u(c))+104))
	f8 = f1 + base.B2i32(c0 == 0) + i(u(q9<<(uint(ks)%32))>>31)
	if f8 != 3 {
		goto dN
	}
	ra = *I(p.Add(a, v(u(c))+148))
	ku = -1
	kv = ra + ku
	if kv != 0 {
		goto dO
	}
	kw = ku
dP:
	ky = kw
dQ:
	rb = *I(p.Add(a, v(u(c))+152))
	*I(p.Add(a, v(u(c))+156)) = rb
	ga = ky
dR:
	rc = *I(p.Add(a, v(u(c))+148))
	*I(p.Add(a, v(u(c))+152)) = rc
	*I(p.Add(a, v(u(c))+148)) = ga
	c3 = kt
	d2 = ga
	goto an
dE:
	kr = kp
	goto dF
dG:
	f7 = kq
	goto dH
dN:
	kx = *I(p.Add(a, base.MemoryEA(m, v(u(ft+f8<<2)), 0, 4)))
	if kx != 0 {
		goto dS
	}
	f9 = -1
dT:
	if f8 == 1 {
		ga = f9
		goto dR
	}
	ky = f9
	goto dQ
dO:
	kw = kv
	goto dP
dS:
	f9 = kx
	goto dT
dk:
	kz = c3 + dY
	*I(p.Add(a, v(u(c))+108)) = kz
	rd = *I(p.Add(a, v(u(c))+104))
	aA = kz
	gb = i(u(rd<<(uint(c3)%32))>>(uint(0-dY)%32)) + j8
	goto dl
dm:
	bH = *I(p.Add(a, v(u(c))+112))
	re = *I(p.Add(a, v(u(c))+120))
	if !(u(bH) < u(re)) {
		kA = aA & 7
		*I(p.Add(a, v(u(c))+108)) = kA
		kB = bH - i(u(aA)>>3)
		*I(p.Add(a, v(u(c))+112)) = kB
		rf = *I(p.Add(a, base.MemoryEA(m, v(u(kB)), 0, 4)))
		*I(p.Add(a, v(u(c))+104)) = rf
		a6 = kA
		goto q
	}
	gc = *I(p.Add(a, v(u(c))+116))
	if bH == gc {
		a6 = aA
		goto q
	}
	kC = i(u(aA) >> 3)
	if u(bH-kC) < u(gc) {
		goto dU
	}
	gd = kC
dV:
	kD = aA - gd<<3
	*I(p.Add(a, v(u(c))+108)) = kD
	kE = bH - gd
	*I(p.Add(a, v(u(c))+112)) = kE
	rg = *I(p.Add(a, base.MemoryEA(m, v(u(kE)), 0, 4)))
	*I(p.Add(a, v(u(c))+104)) = rg
	a6 = kD
	goto q
dU:
	gd = bH - gc
	goto dV
dn:
	kF = a6 + dW
	*I(p.Add(a, v(u(c))+108)) = kF
	rh = *I(p.Add(a, v(u(c))+104))
	aJ = kF
	ge = i(u(rh<<(uint(a6)%32))>>(uint(0-dW)%32)) + c0
	goto do
dp:
	a7 = *I(p.Add(a, v(u(c))+112))
	ri = *I(p.Add(a, v(u(c))+120))
	if !(u(a7) < u(ri)) {
		kH = aJ & 7
		*I(p.Add(a, v(u(c))+108)) = kH
		gf = a7 - i(u(aJ)>>3)
		*I(p.Add(a, v(u(c))+112)) = gf
		rj = *I(p.Add(a, base.MemoryEA(m, v(u(gf)), 0, 4)))
		*I(p.Add(a, v(u(c))+104)) = rj
		an = gf
		d3 = kH
		goto G
	}
	gg = *I(p.Add(a, v(u(c))+116))
	if a7 == gg {
		an = a7
		d3 = aJ
		goto G
	}
	kI = i(u(aJ) >> 3)
	if u(a7-kI) < u(gg) {
		goto dW
	}
	gh = kI
dX:
	kJ = aJ - gh<<3
	*I(p.Add(a, v(u(c))+108)) = kJ
	gi = a7 - gh
	*I(p.Add(a, v(u(c))+112)) = gi
	rk = *I(p.Add(a, base.MemoryEA(m, v(u(gi)), 0, 4)))
	*I(p.Add(a, v(u(c))+104)) = rk
	an = gi
	d3 = kJ
	goto G
dW:
	gh = a7 - gg
	goto dX
dq:
	rn = *I(p.Add(a, v(u(c))+120))
	if !(u(an) < u(rn)) {
		kO = aK & 7
		*I(p.Add(a, v(u(c))+108)) = kO
		gj = an - i(u(aK)>>3)
		*I(p.Add(a, v(u(c))+112)) = gj
		kP = *I(p.Add(a, base.MemoryEA(m, v(u(gj)), 0, 4)))
		*I(p.Add(a, v(u(c))+104)) = kP
		d5 = kP
		aB = gj
		d6 = kO
		goto H
	}
	gk = *I(p.Add(a, v(u(c))+116))
	if an == gk {
		d5 = d4
		aB = an
		d6 = aK
		goto H
	}
	kQ = i(u(aK) >> 3)
	if u(an-kQ) < u(gk) {
		goto dY
	}
	gl = kQ
dZ:
	kR = aK - gl<<3
	*I(p.Add(a, v(u(c))+108)) = kR
	gm = an - gl
	*I(p.Add(a, v(u(c))+112)) = gm
	kS = *I(p.Add(a, base.MemoryEA(m, v(u(gm)), 0, 4)))
	*I(p.Add(a, v(u(c))+104)) = kS
	d5 = kS
	aB = gm
	d6 = kR
	goto H
dY:
	gl = an - gk
	goto dZ
dr:
	rp = *I(p.Add(a, v(u(c))+120))
	if !(u(aB) < u(rp)) {
		*I(p.Add(a, v(u(c))+108)) = a8 & 7
		kT = aB - i(u(a8)>>3)
		*I(p.Add(a, v(u(c))+112)) = kT
		rq = *I(p.Add(a, base.MemoryEA(m, v(u(kT)), 0, 4)))
		*I(p.Add(a, v(u(c))+104)) = rq
		goto r
	}
	gn = *I(p.Add(a, v(u(c))+116))
	if aB == gn {
		goto r
	}
	kU = i(u(a8) >> 3)
	if u(aB-kU) < u(gn) {
		goto d0
	}
	gp = kU
d1:
	*I(p.Add(a, v(u(c))+108)) = a8 - gp<<3
	kV = aB - gp
	*I(p.Add(a, v(u(c))+112)) = kV
	rr = *I(p.Add(a, base.MemoryEA(m, v(u(kV)), 0, 4)))
	*I(p.Add(a, v(u(c))+104)) = rr
	goto r
d0:
	gp = aB - gn
	goto d1
ar:
	mX = bC + 1
	if mX != x {
		d = gT
		bC = mX
		bD = gU
		goto dh
	}
	goto dC
b:
	if u(o) <= 4294967176 {
		goto d2
	}
	g = o
	goto a
ds:
	b0 = *I(p.Add(a, v(u(c))+268))
	da = c + 160 + bC&7*12
	db = *I(p.Add(a, base.MemoryEA(m, v(u(da)), 0, 4)))
	mn = b0 + db
	if u(bD) < u(mn) {
		goto as
	}
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(da)), 4, 4)))
	aq = dc + db
	if u(j4) < u(d+aq) {
		goto as
	}
	if u(aq+32) <= u(l-d) {
		goto d3
	}
as:
	gL = c + 88
	rL = *I(p.Add(a, base.MemoryEA(m, v(u(da+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 4))) = rL
	ti = *J(p.Add(a, base.MemoryEA(m, v(u(da)), 0, 8)))
	*J(p.Add(a, v(u(c))+88)) = ti
	mo = c + 268
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(gL)), 4, 4)))
	de = *I(p.Add(a, u(gL)))
	mp = dd + de
	if u(l-d) < u(mp) {
		ei = -70
		goto J
	}
	mq = -20
	gM = *I(p.Add(a, base.MemoryEA(m, v(u(mo)), 0, 4)))
	if u(bD-gM) < u(de) {
		ei = mq
		goto J
	}
	bd = d + de
	gN = *I(p.Add(a, base.MemoryEA(m, v(u(gL)), 8, 4)))
	mr = bd - gN
	ms = l + -32
	Fn65999(m, d, ms, gM, de, 0)
	a = m.M
	*I(p.Add(a, u(mo))) = gM + de
	if u(bd-f) < u(gN) {
		goto d4
	}
	mx = dd
	my = bd
	mz = mr
d5:
	Fn65999(m, my, ms, mz, mx, 1)
	a = m.M
at:
	ei = mp
J:
	o = ei
	goto b
dt:
	lG = d7 + -32
	if u(bD) < u(d7) {
		goto au
	}
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	ap = c7 + a9
	if u(lG) < u(d+ap) {
		goto au
	}
	if u(ap+32) <= u(l-d) {
		goto d6
	}
au:
	gF = c + 72
	rD = *I(p.Add(a, base.MemoryEA(m, v(u(Q+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 4))) = rD
	sV = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8)))
	*J(p.Add(a, v(u(c))+72)) = sV
	lH = c + 268
	lI = -70
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(gF)), 4, 4)))
	c9 = *I(p.Add(a, u(gF)))
	lJ = c8 + c9
	if u(l-d) < u(lJ) {
		ee = lI
		goto s
	}
	ec = *I(p.Add(a, base.MemoryEA(m, v(u(lH)), 0, 4)))
	if u(c9) <= u(bD-ec) {
		goto d7
	}
	lT = -20
d8:
	o = lT
	goto b
dw:
	if u(aL) < 32 {
		goto av
	}
	if 4294967279 < u(kW) {
		goto av
	}
	ss = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	kZ = 8
	st = *J(p.Add(a, base.MemoryEA(m, v(u(z+kZ)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+kZ)), 0, 8))) = st
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = ss
	k0 = -32
	gu = aL + k0
	if u(gu) < 17 {
		goto d9
	}
	bI = d + 16
	bJ = z + 32
ea:
	su = *J(p.Add(a, base.MemoryEA(m, v(u(bJ+-16)), 0, 8)))
	k1 = 8
	sv = *J(p.Add(a, base.MemoryEA(m, v(u(bJ+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bI+k1)), 0, 8))) = sv
	*J(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 8))) = su
	sw = *J(p.Add(a, base.MemoryEA(m, v(u(bJ)), 0, 8)))
	sx = *J(p.Add(a, base.MemoryEA(m, v(u(bJ+k1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bI+24)), 0, 8))) = sx
	*J(p.Add(a, base.MemoryEA(m, v(u(bI+16)), 0, 8))) = sw
	k2 = 32
	k3 = bI + k2
	if u(k3) < u(d+gu) {
		bI = k3
		bJ = bJ + k2
		goto ea
	}
d9:
	k4 = z + gu
	gv = gr + k0
eb:
	k5 = gr - gv
	gw = k4
	gx = gv
ec:
	ru = i(*B(p.Add(a, base.MemoryEA(m, v(u(gw)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(gx)), 0, 1))) = b(ru)
	k6 = 1
	k7 = k5 + -1
	if k7 != 0 {
		k5 = k7
		gw = gw + k6
		gx = gx + k6
		goto ec
	}
	goto ao
av:
	k4 = z
	gv = d
	goto eb
dy:
	aM = R + ba
	sz = *J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[88]))), 0, 8)))
	sA = *J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[89]))), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(R+8)), 0, 8))) = sA
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8))) = sz
	if u(ba) < 17 {
		goto aw
	}
	sB = *J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[90]))), 0, 8)))
	sC = *J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[91]))), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(R+24)), 0, 8))) = sC
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 16, 8))) = sB
	if ba+-16 < 17 {
		goto aw
	}
	bL = R + 32
	bM = l0 + 30264
ed:
	sD = *J(p.Add(a, base.MemoryEA(m, v(u(bM+-16)), 0, 8)))
	ll = 8
	sE = *J(p.Add(a, base.MemoryEA(m, v(u(bM+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bL+ll)), 0, 8))) = sE
	*J(p.Add(a, base.MemoryEA(m, v(u(bL)), 0, 8))) = sD
	sF = *J(p.Add(a, base.MemoryEA(m, v(u(bM)), 0, 8)))
	sG = *J(p.Add(a, base.MemoryEA(m, v(u(bM+ll)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bL+24)), 0, 8))) = sG
	*J(p.Add(a, base.MemoryEA(m, v(u(bL+16)), 0, 8))) = sF
	lm = 32
	ln = bL + lm
	if u(ln) < u(aM) {
		bL = ln
		bM = bM + lm
		goto ed
	}
aw:
	lo = aM - bK
	*I(p.Add(a, v(u(c))+268)) = j3 + ba
	if u(aM-f) < u(bK) {
		goto ee
	}
	A = aM
	ac = lo
	bN = c4
ef:
	if u(bK) < 16 {
		goto eg
	}
	sH = *J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8)))
	lt = 8
	sI = *J(p.Add(a, base.MemoryEA(m, v(u(ac+lt)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A+lt)), 0, 8))) = sI
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = sH
	if bN < 17 {
		ad = ao
		goto i
	}
	bO = A + 16
	bP = ac + 32
eh:
	sJ = *J(p.Add(a, base.MemoryEA(m, v(u(bP+-16)), 0, 8)))
	lu = 8
	sK = *J(p.Add(a, base.MemoryEA(m, v(u(bP+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bO+lu)), 0, 8))) = sK
	*J(p.Add(a, base.MemoryEA(m, v(u(bO)), 0, 8))) = sJ
	sL = *J(p.Add(a, base.MemoryEA(m, v(u(bP)), 0, 8)))
	sM = *J(p.Add(a, base.MemoryEA(m, v(u(bP+lu)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bO+24)), 0, 8))) = sM
	*J(p.Add(a, base.MemoryEA(m, v(u(bO+16)), 0, 8))) = sL
	lv = 32
	lw = bO + lv
	if u(lw) < u(A+bN) {
		bO = lw
		bP = bP + lv
		goto eh
	}
	ad = ao
	goto i
dz:
	if u(bb-U) < u(gA) {
		d9 = lb
		goto I
	}
	d8 = lc - f
	le = T + d8
	lf = d8 + c5
	if 0 < lf {
		goto ei
	}
	if c5 == 0 {
		goto aq
	}
	base.MemoryCopy(m, bb, le, c5)
	goto aq
ei:
	lg = 0
	lh = lg - d8
	if lh == lg {
		goto ej
	}
	base.MemoryCopy(m, bb, le, lh)
ej:
	li = lf
	lj = bb - d8
	lk = f
	goto dA
ee:
	if u(aM-U) < u(bK) {
		g = V
		goto a
	}
	ea = lo - f
	lp = T + ea
	lq = ea + c4
	if 0 < lq {
		goto ek
	}
	if c4 == 0 {
		ad = ao
		goto i
	}
	base.MemoryCopy(m, aM, lp, c4)
	ad = ao
	goto i
ek:
	lr = 0
	ls = lr - ea
	if ls == lr {
		goto el
	}
	base.MemoryCopy(m, aM, lp, ls)
el:
	A = aM - ea
	ac = f
	bN = lq
	goto ef
eg:
	if 7 < u(bK) {
		goto em
	}
	rw = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(rw)
	rx = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 1, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 1, 1))) = b(rx)
	ry = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 2, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 2, 1))) = b(ry)
	rz = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 3, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 3, 1))) = b(rz)
	lx = bK << 2
	rA = *I(p.Add(a, base.MemoryEA(m, v(u(lx)), 14733328, 4)))
	ly = ac + rA
	rB = *I(p.Add(a, base.MemoryEA(m, v(u(ly)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = rB
	rC = *I(p.Add(a, base.MemoryEA(m, v(u(lx)), 14733360, 4)))
	eb = ly - rC
en:
	if u(bN) < 9 {
		ad = ao
		goto i
	}
	lz = A + bN
	lA = 8
	gB = A + lA
	gC = eb + lA
	if 15 < gB-gC {
		goto eo
	}
	gD = gB
	gE = gC
ep:
	sO = *J(p.Add(a, base.MemoryEA(m, v(u(gE)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(gD)), 0, 8))) = sO
	lB = 8
	lC = gD + lB
	if u(lC) < u(lz) {
		gD = lC
		gE = gE + lB
		goto ep
	}
	ad = ao
	goto i
em:
	sN = *J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = sN
	eb = ac
	goto en
eo:
	sP = *J(p.Add(a, base.MemoryEA(m, v(u(gC)), 0, 8)))
	o6 = 16
	sQ = *J(p.Add(a, base.MemoryEA(m, v(u(eb+o6)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A+o6)), 0, 8))) = sQ
	*J(p.Add(a, base.MemoryEA(m, v(u(gB)), 0, 8))) = sP
	if bN < 25 {
		ad = ao
		goto i
	}
	bQ = A + 24
	bR = eb + 40
eq:
	sR = *J(p.Add(a, base.MemoryEA(m, v(u(bR+-16)), 0, 8)))
	lD = 8
	sS = *J(p.Add(a, base.MemoryEA(m, v(u(bR+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bQ+lD)), 0, 8))) = sS
	*J(p.Add(a, base.MemoryEA(m, v(u(bQ)), 0, 8))) = sR
	sT = *J(p.Add(a, base.MemoryEA(m, v(u(bR)), 0, 8)))
	sU = *J(p.Add(a, base.MemoryEA(m, v(u(bR+lD)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bQ+24)), 0, 8))) = sU
	*J(p.Add(a, base.MemoryEA(m, v(u(bQ+16)), 0, 8))) = sT
	lE = 32
	lF = bQ + lE
	if u(lF) < u(lz) {
		bQ = lF
		bR = bR + lE
		goto eq
	}
	ad = ao
	goto i
dB:
	*I(p.Add(a, v(u(Q))+8)) = d2
	*I(p.Add(a, v(u(Q))+4)) = gb
	*I(p.Add(a, u(Q))) = ge
	gT = R + ad
	gU = j2
	goto ar
d6:
	aN = d + a9
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	sW = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	lU = 8
	sX = *J(p.Add(a, base.MemoryEA(m, v(u(z+lU)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+lU)), 0, 8))) = sX
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = sW
	if u(a9) < 17 {
		goto ax
	}
	sY = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 8)))
	lV = 24
	sZ = *J(p.Add(a, base.MemoryEA(m, v(u(z+lV)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+lV)), 0, 8))) = sZ
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = sY
	if a9+-16 < 17 {
		goto ax
	}
	bT = d + 32
	bU = z + 48
er:
	s0 = *J(p.Add(a, base.MemoryEA(m, v(u(bU+-16)), 0, 8)))
	lW = 8
	s1 = *J(p.Add(a, base.MemoryEA(m, v(u(bU+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bT+lW)), 0, 8))) = s1
	*J(p.Add(a, base.MemoryEA(m, v(u(bT)), 0, 8))) = s0
	s2 = *J(p.Add(a, base.MemoryEA(m, v(u(bU)), 0, 8)))
	s3 = *J(p.Add(a, base.MemoryEA(m, v(u(bU+lW)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bT+24)), 0, 8))) = s3
	*J(p.Add(a, base.MemoryEA(m, v(u(bT+16)), 0, 8))) = s2
	lX = 32
	lY = bT + lX
	if u(lY) < u(aN) {
		bT = lY
		bU = bU + lX
		goto er
	}
ax:
	lZ = aN - bS
	*I(p.Add(a, v(u(c))+268)) = d7
	if u(aN-f) < u(bS) {
		goto es
	}
	C = aN
	ae = lZ
	bV = c7
et:
	if u(bS) < 16 {
		goto eu
	}
	s4 = *J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8)))
	ma = 8
	s5 = *J(p.Add(a, base.MemoryEA(m, v(u(ae+ma)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(C+ma)), 0, 8))) = s5
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = s4
	if bV < 17 {
		o = ap
		goto b
	}
	bW = C + 16
	bX = ae + 32
ev:
	s6 = *J(p.Add(a, base.MemoryEA(m, v(u(bX+-16)), 0, 8)))
	mb = 8
	s7 = *J(p.Add(a, base.MemoryEA(m, v(u(bX+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bW+mb)), 0, 8))) = s7
	*J(p.Add(a, base.MemoryEA(m, v(u(bW)), 0, 8))) = s6
	s8 = *J(p.Add(a, base.MemoryEA(m, v(u(bX)), 0, 8)))
	s9 = *J(p.Add(a, base.MemoryEA(m, v(u(bX+mb)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bW+24)), 0, 8))) = s9
	*J(p.Add(a, base.MemoryEA(m, v(u(bW+16)), 0, 8))) = s8
	mc = 32
	md = bW + mc
	if u(md) < u(C+bV) {
		bW = md
		bX = bX + mc
		goto ev
	}
	o = ap
	goto b
s:
	lT = ee
	goto d8
d7:
	lK = ec + c9
	gG = *I(p.Add(a, base.MemoryEA(m, v(u(gF)), 8, 4)))
	if u(d) <= u(ec) {
		goto ew
	}
	if u(d) < u(lK) {
		ee = lI
		goto s
	}
ew:
	bc = d + c9
	lL = bc - gG
	Fn65996(m, d, ec, c9)
	a = m.M
	*I(p.Add(a, u(lH))) = lK
	if u(bc-f) < u(gG) {
		goto ex
	}
	lQ = c8
	lR = lL
	lS = bc
ey:
	Fn65999(m, lS, lG, lR, lQ, 1)
	a = m.M
ay:
	ee = lJ
	goto s
ex:
	if u(bc-U) < u(gG) {
		ee = -20
		goto s
	}
	ed = lL - f
	lM = T + ed
	lN = ed + c8
	if 0 < lN {
		goto ez
	}
	if c8 == 0 {
		goto ay
	}
	base.MemoryCopy(m, bc, lM, c8)
	goto ay
ez:
	lO = 0
	lP = lO - ed
	if lP == lO {
		goto eA
	}
	base.MemoryCopy(m, bc, lM, lP)
eA:
	lQ = lN
	lR = f
	lS = bc - ed
	goto ey
es:
	if u(aN-U) < u(bS) {
		g = V
		goto a
	}
	ef = lZ - f
	l6 = T + ef
	l7 = ef + c7
	if 0 < l7 {
		goto eB
	}
	if c7 == 0 {
		o = ap
		goto b
	}
	base.MemoryCopy(m, aN, l6, c7)
	o = ap
	goto b
eB:
	l8 = 0
	l9 = l8 - ef
	if l9 == l8 {
		goto eC
	}
	base.MemoryCopy(m, aN, l6, l9)
eC:
	C = aN - ef
	ae = f
	bV = l7
	goto et
eu:
	if 7 < u(bS) {
		goto eD
	}
	rE = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(rE)
	rF = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 1, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 1, 1))) = b(rF)
	rG = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 2, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 2, 1))) = b(rG)
	rH = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 3, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 3, 1))) = b(rH)
	me = bS << 2
	rI = *I(p.Add(a, base.MemoryEA(m, v(u(me)), 14733328, 4)))
	mf = ae + rI
	rJ = *I(p.Add(a, base.MemoryEA(m, v(u(mf)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = rJ
	rK = *I(p.Add(a, base.MemoryEA(m, v(u(me)), 14733360, 4)))
	eg = mf - rK
eE:
	if u(bV) < 9 {
		o = ap
		goto b
	}
	mg = C + bV
	mh = 8
	gH = C + mh
	gI = eg + mh
	if 15 < gH-gI {
		goto eF
	}
	gJ = gH
	gK = gI
eG:
	tb = *J(p.Add(a, base.MemoryEA(m, v(u(gK)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(gJ)), 0, 8))) = tb
	mi = 8
	mj = gJ + mi
	if u(mj) < u(mg) {
		gJ = mj
		gK = gK + mi
		goto eG
	}
	o = ap
	goto b
eD:
	ta = *J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = ta
	eg = ae
	goto eE
eF:
	tc = *J(p.Add(a, base.MemoryEA(m, v(u(gI)), 0, 8)))
	o7 = 16
	td = *J(p.Add(a, base.MemoryEA(m, v(u(eg+o7)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(C+o7)), 0, 8))) = td
	*J(p.Add(a, base.MemoryEA(m, v(u(gH)), 0, 8))) = tc
	if bV < 25 {
		o = ap
		goto b
	}
	bY = C + 24
	bZ = eg + 40
eH:
	te = *J(p.Add(a, base.MemoryEA(m, v(u(bZ+-16)), 0, 8)))
	mk = 8
	tf = *J(p.Add(a, base.MemoryEA(m, v(u(bZ+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bY+mk)), 0, 8))) = tf
	*J(p.Add(a, base.MemoryEA(m, v(u(bY)), 0, 8))) = te
	tg = *J(p.Add(a, base.MemoryEA(m, v(u(bZ)), 0, 8)))
	th = *J(p.Add(a, base.MemoryEA(m, v(u(bZ+mk)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bY+24)), 0, 8))) = th
	*J(p.Add(a, base.MemoryEA(m, v(u(bY+16)), 0, 8))) = tg
	ml = 32
	mm = bY + ml
	if u(mm) < u(mg) {
		bY = mm
		bZ = bZ + ml
		goto eH
	}
	o = ap
	goto b
d3:
	aO = d + db
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(da)), 8, 4)))
	tj = *J(p.Add(a, base.MemoryEA(m, v(u(b0)), 0, 8)))
	mA = 8
	tk = *J(p.Add(a, base.MemoryEA(m, v(u(b0+mA)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+mA)), 0, 8))) = tk
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = tj
	if u(db) < 17 {
		goto az
	}
	tl = *J(p.Add(a, base.MemoryEA(m, v(u(b0)), 16, 8)))
	mB = 24
	tm = *J(p.Add(a, base.MemoryEA(m, v(u(b0+mB)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+mB)), 0, 8))) = tm
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = tl
	if db+-16 < 17 {
		goto az
	}
	b2 = d + 32
	b3 = b0 + 48
eI:
	tn = *J(p.Add(a, base.MemoryEA(m, v(u(b3+-16)), 0, 8)))
	mC = 8
	to = *J(p.Add(a, base.MemoryEA(m, v(u(b3+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b2+mC)), 0, 8))) = to
	*J(p.Add(a, base.MemoryEA(m, v(u(b2)), 0, 8))) = tn
	tp = *J(p.Add(a, base.MemoryEA(m, v(u(b3)), 0, 8)))
	tq = *J(p.Add(a, base.MemoryEA(m, v(u(b3+mC)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b2+24)), 0, 8))) = tq
	*J(p.Add(a, base.MemoryEA(m, v(u(b2+16)), 0, 8))) = tp
	mD = 32
	mE = b2 + mD
	if u(mE) < u(aO) {
		b2 = mE
		b3 = b3 + mD
		goto eI
	}
az:
	mF = aO - b1
	*I(p.Add(a, v(u(c))+268)) = mn
	if u(aO-f) < u(b1) {
		goto eJ
	}
	af = mF
	D = aO
	b4 = dc
eK:
	if u(b1) < 16 {
		goto eL
	}
	tr = *J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8)))
	mK = 8
	ts = *J(p.Add(a, base.MemoryEA(m, v(u(af+mK)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(D+mK)), 0, 8))) = ts
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = tr
	if b4 < 17 {
		o = aq
		goto b
	}
	b5 = D + 16
	b6 = af + 32
eM:
	tt = *J(p.Add(a, base.MemoryEA(m, v(u(b6+-16)), 0, 8)))
	mL = 8
	tu = *J(p.Add(a, base.MemoryEA(m, v(u(b6+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b5+mL)), 0, 8))) = tu
	*J(p.Add(a, base.MemoryEA(m, v(u(b5)), 0, 8))) = tt
	tv = *J(p.Add(a, base.MemoryEA(m, v(u(b6)), 0, 8)))
	tw = *J(p.Add(a, base.MemoryEA(m, v(u(b6+mL)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b5+24)), 0, 8))) = tw
	*J(p.Add(a, base.MemoryEA(m, v(u(b5+16)), 0, 8))) = tv
	mM = 32
	mN = b5 + mM
	if u(mN) < u(D+b4) {
		b5 = mN
		b6 = b6 + mM
		goto eM
	}
	o = aq
	goto b
d4:
	if u(bd-U) < u(gN) {
		ei = mq
		goto J
	}
	eh = mr - f
	mt = T + eh
	mu = eh + dd
	if 0 < mu {
		goto eN
	}
	if dd == 0 {
		goto at
	}
	base.MemoryCopy(m, bd, mt, dd)
	goto at
eN:
	mv = 0
	mw = mv - eh
	if mw == mv {
		goto eO
	}
	base.MemoryCopy(m, bd, mt, mw)
eO:
	mx = mu
	my = bd - eh
	mz = f
	goto d5
eJ:
	if u(aO-U) < u(b1) {
		g = V
		goto a
	}
	ej = mF - f
	mG = T + ej
	mH = ej + dc
	if 0 < mH {
		goto eP
	}
	if dc == 0 {
		o = aq
		goto b
	}
	base.MemoryCopy(m, aO, mG, dc)
	o = aq
	goto b
eP:
	mI = 0
	mJ = mI - ej
	if mJ == mI {
		goto eQ
	}
	base.MemoryCopy(m, aO, mG, mJ)
eQ:
	af = f
	D = aO - ej
	b4 = mH
	goto eK
eL:
	if 7 < u(b1) {
		goto eR
	}
	rM = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))) = b(rM)
	rN = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 1, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 1, 1))) = b(rN)
	rO = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 2, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 2, 1))) = b(rO)
	rP = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 3, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 3, 1))) = b(rP)
	mO = b1 << 2
	rQ = *I(p.Add(a, base.MemoryEA(m, v(u(mO)), 14733328, 4)))
	mP = af + rQ
	rR = *I(p.Add(a, base.MemoryEA(m, v(u(mP)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4))) = rR
	rS = *I(p.Add(a, base.MemoryEA(m, v(u(mO)), 14733360, 4)))
	ek = mP - rS
eS:
	if u(b4) < 9 {
		o = aq
		goto b
	}
	mQ = D + b4
	mR = 8
	gO = D + mR
	gP = ek + mR
	if 15 < gO-gP {
		goto eT
	}
	gQ = gO
	gR = gP
eU:
	ty = *J(p.Add(a, base.MemoryEA(m, v(u(gR)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(gQ)), 0, 8))) = ty
	mS = 8
	mT = gQ + mS
	if u(mT) < u(mQ) {
		gQ = mT
		gR = gR + mS
		goto eU
	}
	o = aq
	goto b
eR:
	tx = *J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = tx
	ek = af
	goto eS
eT:
	tz = *J(p.Add(a, base.MemoryEA(m, v(u(gP)), 0, 8)))
	o8 = 16
	tA = *J(p.Add(a, base.MemoryEA(m, v(u(ek+o8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(D+o8)), 0, 8))) = tA
	*J(p.Add(a, base.MemoryEA(m, v(u(gO)), 0, 8))) = tz
	if b4 < 25 {
		o = aq
		goto b
	}
	b7 = D + 24
	b8 = ek + 40
eV:
	tB = *J(p.Add(a, base.MemoryEA(m, v(u(b8+-16)), 0, 8)))
	mU = 8
	tC = *J(p.Add(a, base.MemoryEA(m, v(u(b8+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b7+mU)), 0, 8))) = tC
	*J(p.Add(a, base.MemoryEA(m, v(u(b7)), 0, 8))) = tB
	tD = *J(p.Add(a, base.MemoryEA(m, v(u(b8)), 0, 8)))
	tE = *J(p.Add(a, base.MemoryEA(m, v(u(b8+mU)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b7+24)), 0, 8))) = tE
	*J(p.Add(a, base.MemoryEA(m, v(u(b7+16)), 0, 8))) = tD
	mV = 32
	mW = b7 + mV
	if u(mW) < u(mQ) {
		b7 = mW
		b8 = b8 + mV
		goto eV
	}
	o = aq
	goto b
d2:
	gS = c + 160 + bC&7*12
	*I(p.Add(a, base.MemoryEA(m, v(u(gS)), 8, 4))) = d2
	*I(p.Add(a, v(u(gS))+4)) = gb
	*I(p.Add(a, u(gS))) = ge
	gT = d + o
	gU = bD
	goto ar
af:
	uS = *J(p.Add(a, base.MemoryEA(m, v(u(ft)), 0, 8)))
	*J(p.Add(a, u(pc))) = uS
	sn = *I(p.Add(a, base.MemoryEA(m, v(u(c+156)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[86]))), 0, 4))) = sn
	so = *I(p.Add(a, v(u(l0))+v(k[68])))
	sp = *I(p.Add(a, v(u(c))+268))
	ez = sp
	cB = o0
	o2 = so
	hs = o1
	goto ad
eW:
	o0 = hq
	o1 = hr
	goto af
aA:
	oZ = gX + 1
	if oZ != x {
		e = hq
		gX = oZ
		b9 = hr
		goto b8
	}
	goto eW
c:
	if u(q) <= 4294967176 {
		goto eX
	}
	g = q
	goto a
b9:
	cs = *I(p.Add(a, v(u(c))+268))
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	op = cs + dl
	if u(b9) < u(op) {
		goto aB
	}
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	at = dm + dl
	if u(m2) < u(e+at) {
		goto aB
	}
	if u(at+32) <= u(l-e) {
		goto eY
	}
aB:
	hj = c + 40
	sf = *I(p.Add(a, base.MemoryEA(m, v(u(E+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 4))) = sf
	uv = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	*J(p.Add(a, v(u(c))+40)) = uv
	oq = c + 268
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(hj)), 4, 4)))
	do = *I(p.Add(a, u(hj)))
	or = dn + do
	if u(l-e) < u(or) {
		ew = -70
		goto K
	}
	os = -20
	hk = *I(p.Add(a, base.MemoryEA(m, v(u(oq)), 0, 4)))
	if u(b9-hk) < u(do) {
		ew = os
		goto K
	}
	bi = e + do
	hl = *I(p.Add(a, base.MemoryEA(m, v(u(hj)), 8, 4)))
	ot = bi - hl
	ou = l + -32
	Fn65999(m, e, ou, hk, do, 0)
	a = m.M
	*I(p.Add(a, u(oq))) = hk + do
	if u(bi-f) < u(hl) {
		goto eZ
	}
	oz = dn
	oA = bi
	oB = ot
e0:
	Fn65999(m, oA, ou, oB, oz, 1)
	a = m.M
aC:
	ew = or
K:
	q = ew
	goto c
ca:
	nO = el + -32
	if u(b9) < u(el) {
		goto aD
	}
	di = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	as = di + be
	if u(nO) < u(e+as) {
		goto aD
	}
	if u(as+32) <= u(l-e) {
		goto e1
	}
aD:
	hd = c + 24
	r7 = *I(p.Add(a, base.MemoryEA(m, v(u(E+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = r7
	t8 = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	*J(p.Add(a, v(u(c))+24)) = t8
	nP = c + 268
	nQ = -70
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(hd)), 4, 4)))
	dk = *I(p.Add(a, u(hd)))
	nR = dj + dk
	if u(l-e) < u(nR) {
		es = nQ
		goto t
	}
	eq = *I(p.Add(a, base.MemoryEA(m, v(u(nP)), 0, 4)))
	if u(dk) <= u(b9-eq) {
		goto e2
	}
	n1 = -20
e3:
	q = n1
	goto c
cd:
	if u(aP) < 32 {
		goto aE
	}
	if 4294967279 < u(m3) {
		goto aE
	}
	tF = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	m6 = 8
	tG = *J(p.Add(a, base.MemoryEA(m, v(u(F+m6)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+m6)), 0, 8))) = tG
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = tF
	m7 = -32
	g2 = aP + m7
	if u(g2) < 17 {
		goto e4
	}
	ca = e + 16
	cb = F + 32
e5:
	tH = *J(p.Add(a, base.MemoryEA(m, v(u(cb+-16)), 0, 8)))
	m8 = 8
	tI = *J(p.Add(a, base.MemoryEA(m, v(u(cb+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ca+m8)), 0, 8))) = tI
	*J(p.Add(a, base.MemoryEA(m, v(u(ca)), 0, 8))) = tH
	tJ = *J(p.Add(a, base.MemoryEA(m, v(u(cb)), 0, 8)))
	tK = *J(p.Add(a, base.MemoryEA(m, v(u(cb+m8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ca+24)), 0, 8))) = tK
	*J(p.Add(a, base.MemoryEA(m, v(u(ca+16)), 0, 8))) = tJ
	m9 = 32
	na = ca + m9
	if u(na) < u(e+g2) {
		ca = na
		cb = cb + m9
		goto e5
	}
e4:
	nb = F + g2
	g3 = gZ + m7
e6:
	nc = gZ - g3
	g4 = nb
	g5 = g3
e7:
	rY = i(*B(p.Add(a, base.MemoryEA(m, v(u(g4)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(g5)), 0, 1))) = b(rY)
	nd = 1
	ne = nc + -1
	if ne != 0 {
		nc = ne
		g4 = g4 + nd
		g5 = g5 + nd
		goto e7
	}
	goto ag
aE:
	nb = F
	g3 = e
	goto e6
cf:
	aQ = S + bf
	tM = *J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[88]))), 0, 8)))
	tN = *J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[89]))), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(S+8)), 0, 8))) = tN
	*J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8))) = tM
	if u(bf) < 17 {
		goto aF
	}
	tO = *J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[90]))), 0, 8)))
	tP = *J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[91]))), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(S+24)), 0, 8))) = tP
	*J(p.Add(a, base.MemoryEA(m, v(u(S)), 16, 8))) = tO
	if bf+-16 < 17 {
		goto aF
	}
	cd = S + 32
	ce = l0 + 30264
e8:
	tQ = *J(p.Add(a, base.MemoryEA(m, v(u(ce+-16)), 0, 8)))
	nt = 8
	tR = *J(p.Add(a, base.MemoryEA(m, v(u(ce+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cd+nt)), 0, 8))) = tR
	*J(p.Add(a, base.MemoryEA(m, v(u(cd)), 0, 8))) = tQ
	tS = *J(p.Add(a, base.MemoryEA(m, v(u(ce)), 0, 8)))
	tT = *J(p.Add(a, base.MemoryEA(m, v(u(ce+nt)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cd+24)), 0, 8))) = tT
	*J(p.Add(a, base.MemoryEA(m, v(u(cd+16)), 0, 8))) = tS
	nu = 32
	nv = cd + nu
	if u(nv) < u(aQ) {
		cd = nv
		ce = ce + nu
		goto e8
	}
aF:
	nw = aQ - cc
	*I(p.Add(a, v(u(c))+268)) = m1 + bf
	if u(aQ-f) < u(cc) {
		goto e9
	}
	G = aQ
	ag = nw
	cf = df
fa:
	if u(cc) < 16 {
		goto fb
	}
	tU = *J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8)))
	nB = 8
	tV = *J(p.Add(a, base.MemoryEA(m, v(u(ag+nB)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(G+nB)), 0, 8))) = tV
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = tU
	if cf < 17 {
		ah = ar
		goto h
	}
	cg = G + 16
	ch = ag + 32
fc:
	tW = *J(p.Add(a, base.MemoryEA(m, v(u(ch+-16)), 0, 8)))
	nC = 8
	tX = *J(p.Add(a, base.MemoryEA(m, v(u(ch+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cg+nC)), 0, 8))) = tX
	*J(p.Add(a, base.MemoryEA(m, v(u(cg)), 0, 8))) = tW
	tY = *J(p.Add(a, base.MemoryEA(m, v(u(ch)), 0, 8)))
	tZ = *J(p.Add(a, base.MemoryEA(m, v(u(ch+nC)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cg+24)), 0, 8))) = tZ
	*J(p.Add(a, base.MemoryEA(m, v(u(cg+16)), 0, 8))) = tY
	nD = 32
	nE = cg + nD
	if u(nE) < u(G+cf) {
		cg = nE
		ch = ch + nD
		goto fc
	}
	ah = ar
	goto h
cg:
	if u(bg-U) < u(g8) {
		en = nj
		goto y
	}
	em = nk - f
	nm = T + em
	nn = em + dg
	if 0 < nn {
		goto fd
	}
	if dg == 0 {
		goto ai
	}
	base.MemoryCopy(m, bg, nm, dg)
	goto ai
fd:
	no = 0
	np = no - em
	if np == no {
		goto fe
	}
	base.MemoryCopy(m, bg, nm, np)
fe:
	nq = nn
	nr = bg - em
	ns = f
	goto ch
e9:
	if u(aQ-U) < u(cc) {
		g = V
		goto a
	}
	eo = nw - f
	nx = T + eo
	ny = eo + df
	if 0 < ny {
		goto ff
	}
	if df == 0 {
		ah = ar
		goto h
	}
	base.MemoryCopy(m, aQ, nx, df)
	ah = ar
	goto h
ff:
	nz = 0
	nA = nz - eo
	if nA == nz {
		goto fg
	}
	base.MemoryCopy(m, aQ, nx, nA)
fg:
	G = aQ - eo
	ag = f
	cf = ny
	goto fa
fb:
	if 7 < u(cc) {
		goto fh
	}
	r0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))) = b(r0)
	r1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 1, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 1, 1))) = b(r1)
	r2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 2, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 2, 1))) = b(r2)
	r3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 3, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 3, 1))) = b(r3)
	nF = cc << 2
	r4 = *I(p.Add(a, base.MemoryEA(m, v(u(nF)), 14733328, 4)))
	nG = ag + r4
	r5 = *I(p.Add(a, base.MemoryEA(m, v(u(nG)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = r5
	r6 = *I(p.Add(a, base.MemoryEA(m, v(u(nF)), 14733360, 4)))
	ep = nG - r6
fi:
	if u(cf) < 9 {
		ah = ar
		goto h
	}
	nH = G + cf
	nI = 8
	g9 = G + nI
	ha = ep + nI
	if 15 < g9-ha {
		goto fj
	}
	hb = g9
	hc = ha
fk:
	t1 = *J(p.Add(a, base.MemoryEA(m, v(u(hc)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(hb)), 0, 8))) = t1
	nJ = 8
	nK = hb + nJ
	if u(nK) < u(nH) {
		hb = nK
		hc = hc + nJ
		goto fk
	}
	ah = ar
	goto h
fh:
	t0 = *J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = t0
	ep = ag
	goto fi
fj:
	t2 = *J(p.Add(a, base.MemoryEA(m, v(u(ha)), 0, 8)))
	o9 = 16
	t3 = *J(p.Add(a, base.MemoryEA(m, v(u(ep+o9)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(G+o9)), 0, 8))) = t3
	*J(p.Add(a, base.MemoryEA(m, v(u(g9)), 0, 8))) = t2
	if cf < 25 {
		ah = ar
		goto h
	}
	ci = G + 24
	cj = ep + 40
fl:
	t4 = *J(p.Add(a, base.MemoryEA(m, v(u(cj+-16)), 0, 8)))
	nL = 8
	t5 = *J(p.Add(a, base.MemoryEA(m, v(u(cj+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ci+nL)), 0, 8))) = t5
	*J(p.Add(a, base.MemoryEA(m, v(u(ci)), 0, 8))) = t4
	t6 = *J(p.Add(a, base.MemoryEA(m, v(u(cj)), 0, 8)))
	t7 = *J(p.Add(a, base.MemoryEA(m, v(u(cj+nL)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ci+24)), 0, 8))) = t7
	*J(p.Add(a, base.MemoryEA(m, v(u(ci+16)), 0, 8))) = t6
	nM = 32
	nN = ci + nM
	if u(nN) < u(nH) {
		ci = nN
		cj = cj + nM
		goto fl
	}
	ah = ar
	goto h
ci:
	hq = S + ah
	hr = m0
	goto aA
e1:
	aR = e + be
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	t9 = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	n2 = 8
	ua = *J(p.Add(a, base.MemoryEA(m, v(u(F+n2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+n2)), 0, 8))) = ua
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = t9
	if u(be) < 17 {
		goto aG
	}
	ub = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 8)))
	n3 = 24
	uc = *J(p.Add(a, base.MemoryEA(m, v(u(F+n3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+n3)), 0, 8))) = uc
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = ub
	if be+-16 < 17 {
		goto aG
	}
	cl = e + 32
	cm = F + 48
fm:
	ud = *J(p.Add(a, base.MemoryEA(m, v(u(cm+-16)), 0, 8)))
	n4 = 8
	ue = *J(p.Add(a, base.MemoryEA(m, v(u(cm+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cl+n4)), 0, 8))) = ue
	*J(p.Add(a, base.MemoryEA(m, v(u(cl)), 0, 8))) = ud
	uf = *J(p.Add(a, base.MemoryEA(m, v(u(cm)), 0, 8)))
	ug = *J(p.Add(a, base.MemoryEA(m, v(u(cm+n4)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cl+24)), 0, 8))) = ug
	*J(p.Add(a, base.MemoryEA(m, v(u(cl+16)), 0, 8))) = uf
	n5 = 32
	n6 = cl + n5
	if u(n6) < u(aR) {
		cl = n6
		cm = cm + n5
		goto fm
	}
aG:
	n7 = aR - ck
	*I(p.Add(a, v(u(c))+268)) = el
	if u(aR-f) < u(ck) {
		goto fn
	}
	K = aR
	ai = n7
	cn = di
fo:
	if u(ck) < 16 {
		goto fp
	}
	uh = *J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8)))
	oc = 8
	ui = *J(p.Add(a, base.MemoryEA(m, v(u(ai+oc)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(K+oc)), 0, 8))) = ui
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = uh
	if cn < 17 {
		q = as
		goto c
	}
	co = K + 16
	cp = ai + 32
fq:
	uj = *J(p.Add(a, base.MemoryEA(m, v(u(cp+-16)), 0, 8)))
	od = 8
	uk = *J(p.Add(a, base.MemoryEA(m, v(u(cp+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(co+od)), 0, 8))) = uk
	*J(p.Add(a, base.MemoryEA(m, v(u(co)), 0, 8))) = uj
	ul = *J(p.Add(a, base.MemoryEA(m, v(u(cp)), 0, 8)))
	um = *J(p.Add(a, base.MemoryEA(m, v(u(cp+od)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(co+24)), 0, 8))) = um
	*J(p.Add(a, base.MemoryEA(m, v(u(co+16)), 0, 8))) = ul
	oe = 32
	of = co + oe
	if u(of) < u(K+cn) {
		co = of
		cp = cp + oe
		goto fq
	}
	q = as
	goto c
t:
	n1 = es
	goto e3
e2:
	nS = eq + dk
	he = *I(p.Add(a, base.MemoryEA(m, v(u(hd)), 8, 4)))
	if u(e) <= u(eq) {
		goto fr
	}
	if u(e) < u(nS) {
		es = nQ
		goto t
	}
fr:
	bh = e + dk
	nT = bh - he
	Fn65996(m, e, eq, dk)
	a = m.M
	*I(p.Add(a, u(nP))) = nS
	if u(bh-f) < u(he) {
		goto fs
	}
	nY = dj
	nZ = nT
	n0 = bh
ft:
	Fn65999(m, n0, nO, nZ, nY, 1)
	a = m.M
aH:
	es = nR
	goto t
fs:
	if u(bh-U) < u(he) {
		es = -20
		goto t
	}
	er = nT - f
	nU = T + er
	nV = er + dj
	if 0 < nV {
		goto fu
	}
	if dj == 0 {
		goto aH
	}
	base.MemoryCopy(m, bh, nU, dj)
	goto aH
fu:
	nW = 0
	nX = nW - er
	if nX == nW {
		goto fv
	}
	base.MemoryCopy(m, bh, nU, nX)
fv:
	nY = nV
	nZ = f
	n0 = bh - er
	goto ft
fn:
	if u(aR-U) < u(ck) {
		g = V
		goto a
	}
	et = n7 - f
	n8 = T + et
	n9 = et + di
	if 0 < n9 {
		goto fw
	}
	if di == 0 {
		q = as
		goto c
	}
	base.MemoryCopy(m, aR, n8, di)
	q = as
	goto c
fw:
	oa = 0
	ob = oa - et
	if ob == oa {
		goto fx
	}
	base.MemoryCopy(m, aR, n8, ob)
fx:
	K = aR - et
	ai = f
	cn = n9
	goto fo
fp:
	if 7 < u(ck) {
		goto fy
	}
	r8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))) = b(r8)
	r9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 1, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 1, 1))) = b(r9)
	sa = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 2, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 2, 1))) = b(sa)
	sb = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 3, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 3, 1))) = b(sb)
	og = ck << 2
	sc = *I(p.Add(a, base.MemoryEA(m, v(u(og)), 14733328, 4)))
	oh = ai + sc
	sd = *I(p.Add(a, base.MemoryEA(m, v(u(oh)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = sd
	se = *I(p.Add(a, base.MemoryEA(m, v(u(og)), 14733360, 4)))
	eu = oh - se
fz:
	if u(cn) < 9 {
		q = as
		goto c
	}
	oi = K + cn
	oj = 8
	hf = K + oj
	hg = eu + oj
	if 15 < hf-hg {
		goto fA
	}
	hh = hf
	hi = hg
fB:
	uo = *J(p.Add(a, base.MemoryEA(m, v(u(hi)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(hh)), 0, 8))) = uo
	ok = 8
	ol = hh + ok
	if u(ol) < u(oi) {
		hh = ol
		hi = hi + ok
		goto fB
	}
	q = as
	goto c
fy:
	un = *J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = un
	eu = ai
	goto fz
fA:
	up = *J(p.Add(a, base.MemoryEA(m, v(u(hg)), 0, 8)))
	pa = 16
	uq = *J(p.Add(a, base.MemoryEA(m, v(u(eu+pa)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(K+pa)), 0, 8))) = uq
	*J(p.Add(a, base.MemoryEA(m, v(u(hf)), 0, 8))) = up
	if cn < 25 {
		q = as
		goto c
	}
	cq = K + 24
	cr = eu + 40
fC:
	ur = *J(p.Add(a, base.MemoryEA(m, v(u(cr+-16)), 0, 8)))
	om = 8
	us = *J(p.Add(a, base.MemoryEA(m, v(u(cr+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cq+om)), 0, 8))) = us
	*J(p.Add(a, base.MemoryEA(m, v(u(cq)), 0, 8))) = ur
	ut = *J(p.Add(a, base.MemoryEA(m, v(u(cr)), 0, 8)))
	uu = *J(p.Add(a, base.MemoryEA(m, v(u(cr+om)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cq+24)), 0, 8))) = uu
	*J(p.Add(a, base.MemoryEA(m, v(u(cq+16)), 0, 8))) = ut
	on = 32
	oo = cq + on
	if u(oo) < u(oi) {
		cq = oo
		cr = cr + on
		goto fC
	}
	q = as
	goto c
eY:
	aS = e + dl
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	uw = *J(p.Add(a, base.MemoryEA(m, v(u(cs)), 0, 8)))
	oC = 8
	ux = *J(p.Add(a, base.MemoryEA(m, v(u(cs+oC)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+oC)), 0, 8))) = ux
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = uw
	if u(dl) < 17 {
		goto aI
	}
	uy = *J(p.Add(a, base.MemoryEA(m, v(u(cs)), 16, 8)))
	oD = 24
	uz = *J(p.Add(a, base.MemoryEA(m, v(u(cs+oD)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+oD)), 0, 8))) = uz
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = uy
	if dl+-16 < 17 {
		goto aI
	}
	cu = e + 32
	cv = cs + 48
fD:
	uA = *J(p.Add(a, base.MemoryEA(m, v(u(cv+-16)), 0, 8)))
	oE = 8
	uB = *J(p.Add(a, base.MemoryEA(m, v(u(cv+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cu+oE)), 0, 8))) = uB
	*J(p.Add(a, base.MemoryEA(m, v(u(cu)), 0, 8))) = uA
	uC = *J(p.Add(a, base.MemoryEA(m, v(u(cv)), 0, 8)))
	uD = *J(p.Add(a, base.MemoryEA(m, v(u(cv+oE)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cu+24)), 0, 8))) = uD
	*J(p.Add(a, base.MemoryEA(m, v(u(cu+16)), 0, 8))) = uC
	oF = 32
	oG = cu + oF
	if u(oG) < u(aS) {
		cu = oG
		cv = cv + oF
		goto fD
	}
aI:
	oH = aS - ct
	*I(p.Add(a, v(u(c))+268)) = op
	if u(aS-f) < u(ct) {
		goto fE
	}
	L = aS
	aj = oH
	cw = dm
fF:
	if u(ct) < 16 {
		goto fG
	}
	uE = *J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8)))
	oM = 8
	uF = *J(p.Add(a, base.MemoryEA(m, v(u(aj+oM)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(L+oM)), 0, 8))) = uF
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = uE
	if cw < 17 {
		q = at
		goto c
	}
	cx = L + 16
	cy = aj + 32
fH:
	uG = *J(p.Add(a, base.MemoryEA(m, v(u(cy+-16)), 0, 8)))
	oN = 8
	uH = *J(p.Add(a, base.MemoryEA(m, v(u(cy+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cx+oN)), 0, 8))) = uH
	*J(p.Add(a, base.MemoryEA(m, v(u(cx)), 0, 8))) = uG
	uI = *J(p.Add(a, base.MemoryEA(m, v(u(cy)), 0, 8)))
	uJ = *J(p.Add(a, base.MemoryEA(m, v(u(cy+oN)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cx+24)), 0, 8))) = uJ
	*J(p.Add(a, base.MemoryEA(m, v(u(cx+16)), 0, 8))) = uI
	oO = 32
	oP = cx + oO
	if u(oP) < u(L+cw) {
		cx = oP
		cy = cy + oO
		goto fH
	}
	q = at
	goto c
eZ:
	if u(bi-U) < u(hl) {
		ew = os
		goto K
	}
	ev = ot - f
	ov = T + ev
	ow = ev + dn
	if 0 < ow {
		goto fI
	}
	if dn == 0 {
		goto aC
	}
	base.MemoryCopy(m, bi, ov, dn)
	goto aC
fI:
	ox = 0
	oy = ox - ev
	if oy == ox {
		goto fJ
	}
	base.MemoryCopy(m, bi, ov, oy)
fJ:
	oz = ow
	oA = bi - ev
	oB = f
	goto e0
fE:
	if u(aS-U) < u(ct) {
		g = V
		goto a
	}
	ex = oH - f
	oI = T + ex
	oJ = ex + dm
	if 0 < oJ {
		goto fK
	}
	if dm == 0 {
		q = at
		goto c
	}
	base.MemoryCopy(m, aS, oI, dm)
	q = at
	goto c
fK:
	oK = 0
	oL = oK - ex
	if oL == oK {
		goto fL
	}
	base.MemoryCopy(m, aS, oI, oL)
fL:
	L = aS - ex
	aj = f
	cw = oJ
	goto fF
fG:
	if 7 < u(ct) {
		goto fM
	}
	sg = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))) = b(sg)
	sh = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 1, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(L)), 1, 1))) = b(sh)
	si = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 2, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(L)), 2, 1))) = b(si)
	sj = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 3, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(L)), 3, 1))) = b(sj)
	oQ = ct << 2
	sk = *I(p.Add(a, base.MemoryEA(m, v(u(oQ)), 14733328, 4)))
	oR = aj + sk
	sl = *I(p.Add(a, base.MemoryEA(m, v(u(oR)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4))) = sl
	sm = *I(p.Add(a, base.MemoryEA(m, v(u(oQ)), 14733360, 4)))
	ey = oR - sm
fN:
	if u(cw) < 9 {
		q = at
		goto c
	}
	oS = L + cw
	oT = 8
	hm = L + oT
	hn = ey + oT
	if 15 < hm-hn {
		goto fO
	}
	ho = hm
	hp = hn
fP:
	uL = *J(p.Add(a, base.MemoryEA(m, v(u(hp)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ho)), 0, 8))) = uL
	oU = 8
	oV = ho + oU
	if u(oV) < u(oS) {
		ho = oV
		hp = hp + oU
		goto fP
	}
	q = at
	goto c
fM:
	uK = *J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = uK
	ey = aj
	goto fN
fO:
	uM = *J(p.Add(a, base.MemoryEA(m, v(u(hn)), 0, 8)))
	pb = 16
	uN = *J(p.Add(a, base.MemoryEA(m, v(u(ey+pb)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(L+pb)), 0, 8))) = uN
	*J(p.Add(a, base.MemoryEA(m, v(u(hm)), 0, 8))) = uM
	if cw < 25 {
		q = at
		goto c
	}
	cz = L + 24
	cA = ey + 40
fQ:
	uO = *J(p.Add(a, base.MemoryEA(m, v(u(cA+-16)), 0, 8)))
	oW = 8
	uP = *J(p.Add(a, base.MemoryEA(m, v(u(cA+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cz+oW)), 0, 8))) = uP
	*J(p.Add(a, base.MemoryEA(m, v(u(cz)), 0, 8))) = uO
	uQ = *J(p.Add(a, base.MemoryEA(m, v(u(cA)), 0, 8)))
	uR = *J(p.Add(a, base.MemoryEA(m, v(u(cA+oW)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cz+24)), 0, 8))) = uR
	*J(p.Add(a, base.MemoryEA(m, v(u(cz+16)), 0, 8))) = uQ
	oX = 32
	oY = cz + oX
	if u(oY) < u(oS) {
		cz = oY
		cA = cA + oX
		goto fQ
	}
	q = at
	goto c
eX:
	hq = e + q
	hr = b9
	goto aA
b2:
	if eA == 0 {
		goto fR
	}
	base.MemoryCopy(m, cB, ez, eA)
fR:
	o3 = cB + eA
	goto b3
b4:
	if eB == 0 {
		goto fS
	}
	base.MemoryCopy(m, dp, ht, eB)
fS:
	o5 = dp + eB
	goto b5
}
