package p161

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p160"
	"sync/atomic"
	p "unsafe"
)

func Fn640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) int32 {
	a := m.M
	var o, K, b, L, N, O, q, P, r, Q, R, S, s, T, U, t i
	var V, W, X, Y, Z, aa, c, ab, ac, ad, ae, af, ag, ah, ai, aj i
	var ak, w, al, am, e, an, x, y, ao, ap, aq, ar, as, at, z, au i
	var av, A, f, aw, ax, ay, az, aA, aB, aC, aD, g, aE, aF, aG, aH i
	var B, aI, aJ, aK, aL, aM, C, aN, aO, D, aP, aQ, aR, aS, E, aT i
	var aU, F, aV, aW, aX, h, j, aY, k, aZ, G, l, a0, a1, a2, H i
	var a3, J, n, d i
	o = -2
	if l1 != 3 {
		d = o
		goto b
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	b = Fn2713(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2476, 4))) = b
	if b != 0 {
		goto i
	}
	Fn2571(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn2573(m, 527710, 37, 374520)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	q = 0
	Fn654(m, l0, 80, 524294, q, q)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return -2
b:
	return d
a:
	return 0
i:
	r = Fn2607(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2488, 4))) = r
	if r != 0 {
		goto j
	}
	Fn2571(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn2573(m, 527710, 45, 374520)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	s = 0
	Fn654(m, l0, 80, 786691, s, s)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	return -2
j:
	if l8 != 0 {
		goto k
	}
	t = 0
l:
	if t&2097152 != 0 {
		goto f
	}
	if l10 != 855 {
		goto m
	}
	V = *I(p.Add(a, u(l0)))
	W = *I(p.Add(a, v(u(l0))+4))
	X = Fn3236(m, V, 1005045, W, l6, l7)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	c = X
n:
	if c == 0 {
		goto o
	}
	ab = *I(p.Add(a, v(u(l0))+2488))
	ac = Fn2817(m, l11)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *I(p.Add(a, u(l0)))
	af = *I(p.Add(a, v(u(l0))+4))
	ag = Fn3053(m, ab, 0, ac, ae, af, c, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if 0 < ag {
		goto p
	}
o:
	Fn3229(m, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn2571(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn2573(m, 527710, 82, 374520)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	w = 0
	Fn2574(m, 20, 786691, w, w)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	return -2
f:
	e = base.B2i32(K == 1)
	if l8 != 0 {
		goto q
	}
	x = 0
r:
	if x != 6 {
		goto s
	}
	y = 0
	ao = Fn2723(m, b, l8, y, l2, y, e)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto t
	}
	aq = Fn2721(m, b, 18, l5, l4)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if 0 < aq {
		goto d
	}
t:
	Fn2571(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn2573(m, 527710, 93, 374520)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	z = 0
	Fn2574(m, 20, 786691, z, z)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	return -2
k:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l8)), 16, 4)))
	t = U
	goto l
m:
	Z = Fn3292(m, l10, 0, l6, l7)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	c = Z
	goto n
p:
	Fn3229(m, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto f
d:
	if l8 != 0 {
		goto u
	}
	D = 0
v:
	if l7 == 0 {
		goto e
	}
	if D&2097152 == 0 {
		goto e
	}
	aP = Fn2721(m, b, 23, l7, l6)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if 0 < aP {
		goto e
	}
	Fn2571(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn2573(m, 527710, 123, 374520)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	E = 0
	Fn2574(m, 20, 786691, E, E)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	return -2
s:
	if l8 != 0 {
		goto w
	}
	A = 0
x:
	if A != 7 {
		goto y
	}
	f = 0
	aw = Fn2723(m, b, l8, f, f, f, e)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto c
	}
	ay = Fn2721(m, b, 9, 12, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay < 1 {
		goto c
	}
	aA = Fn2721(m, b, 17, l9, 0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA < 1 {
		goto c
	}
	aC = Fn2721(m, b, 18, l5, l4)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC < 1 {
		goto c
	}
	g = 0
	aE = Fn2723(m, b, g, g, l2, g, e)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		goto d
	}
c:
	Fn2571(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn2573(m, 527710, 108, 374520)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	B = 0
	Fn2574(m, 20, 786691, B, B)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	return -2
q:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l8)), 16, 4)))
	x = an & 983047
	goto r
y:
	aJ = Fn2723(m, b, l8, 0, l2, l4, e)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn2573(m, 527710, 113, 374520)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	C = 0
	Fn2574(m, 20, 786691, C, C)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	return -2
w:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l8)), 16, 4)))
	A = av & 983047
	goto x
u:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l8)), 16, 4)))
	D = aO
	goto v
e:
	if b != 0 {
		goto z
	}
	F = 0
A:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 68, 4)))
	if aV == 0 {
		goto B
	}
	aW = Fn655(m, l0, b, l8, l11)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		d = o
		goto b
	}
B:
	h = 1
	j = *I(p.Add(a, v(u(l0))+12))
	if u(j+-770) < 2 {
		goto g
	}
	switch j + -65277 {
	case 0, 2:
		goto g
	case 1:
		d = h
		goto b
	default:
	}
	if j != 256 {
		d = h
		goto b
	}
g:
	if b != 0 {
		goto C
	}
	k = 0
D:
	if k != 0 {
		goto E
	}
	G = 0
F:
	switch G + -2 {
	case 0:
		goto G
	default:
	case 4, 5:
		n = 8
		goto h
	}
	n = 0
h:
	*I(p.Add(a, v(u(l0))+2484)) = n
	d = h
	goto b
z:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	F = aU
	goto A
G:
	l = Fn2793(m, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if -1 < l {
		goto H
	}
	Fn2571(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn2573(m, 527710, 145, 374520)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	H = 0
	Fn654(m, l0, 80, 274, H, H)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	return -2
C:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	k = aY
	goto D
E:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	G = aZ & 983047
	goto F
H:
	if u(l) < 2 {
		goto I
	}
	J = l
J:
	n = J
	goto h
I:
	J = 0
	goto J
}
func Fn1668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var az, b, aA, aB, aC, aD, aE, z, aF, A, h, aG, T, U, V, s i
	var e, C, D, W, aH, E, aI, aJ, aK, X, Y, aL, aM, aN, c, t i
	var aO, aP, aQ, Z, aa, aR, aS, ab, aT, k, aU, f, aV, aW, aX, aY i
	var ac, aZ, a0, a1, a2, a3, a4, a5, ad, l, a6, a7, F, G, ae, H i
	var a8, a9, ba, bb, af, J, bc, bd, be, n, bf, bg, K, ag, ah, L i
	var d, N, bh, ai, bi, bj, O, aj, g, o, q, w, P, bk, ak, bl i
	var bm, x, al, am, bn, bo, an, ao, ap, bp, bq, br, bs, bt, aq, ar i
	var as, r, at, bu, au, bv, Q, av, aw, ax, R, S, bw, bx, ay, by i
	var y i
	_ = aH
	az = m.G0
	b = az - 192
	m.G0 = b
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	if aA&4 != 0 {
		goto g
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if aB&4 != 0 {
		goto g
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	if aC&4 == 0 {
		goto p
	}
g:
	Fn2571(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn2573(m, 524431, 183, 251368)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	z = 0
	Fn2574(m, 3, 786689, z, z)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	y = z
d:
	m.G0 = b + 192
	return y
p:
	A = *I(p.Add(a, v(u(l2))+4))
	h = A + -1
	aG = i(*B(p.Add(a, v(u(l2))+16)))
	if aG&4 == 0 {
		goto q
	}
	T = *I(p.Add(a, v(u(l2))+8))
	U = 0
	if U < T {
		goto r
	}
	V = U
s:
	s = 0
	e = s
	C = s
	D = s
	W = s
t:
	if V == e {
		goto u
	}
	aH = base.B2i32(h == e)
	if h == e {
		goto v
	}
	E = W
w:
	aI = *I(p.Add(a, u(l2)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI+C)), 0, 4)))
	aK = Fn1357(m, aJ)
	a = m.M
	if h == e {
		goto x
	}
	X = 0
y:
	e = e + 1
	C = C + 4
	D = (E^-1)&32 + D + X
	W = E
	goto t
a:
	return 0
z:
	ab = b + 12
	base.MemoryFill(m, ab, i(0), i(52))
	Fn1364(m, ab)
	a = m.M
	Fn1364(m, b+32)
	a = m.M
	Fn1421(m, l4)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	k = Fn1423(m, l4)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	f = Fn1423(m, l4)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = f
	if f == 0 {
		goto b
	}
	aW = *I(p.Add(a, v(u(l3))+12))
	if aW == 0 {
		goto A
	}
	aX = Fn1369(m, k, l3)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		goto b
	}
	ac = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = ac
	aZ = Fn1661(m, b+12, k, l4)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if 1 <= aZ {
		goto h
	}
	r = ac
c:
	if l4 == 0 {
		goto i
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 36, 4)))
	if at == 0 {
		goto B
	}
	*I(p.Add(a, v(u(l4))+36)) = at + -1
C:
	Fn1660(m, b+12)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	y = r
	goto d
e:
	if c != 0 {
		goto z
	}
	t = 1
	aO = *I(p.Add(a, v(u(l3))+4))
	if aO != t {
		goto D
	}
	aP = *I(p.Add(a, u(l3)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	if aQ == t {
		Z = t
		goto E
	}
D:
	Z = 0
E:
	if Z == 0 {
		goto F
	}
	aa = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = aa
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = aa
	y = t
	goto d
q:
	if A != 0 {
		goto G
	}
	c = 0
	goto e
r:
	V = T
	goto s
u:
	if A != 0 {
		goto H
	}
	Y = 0
I:
	c = Y
	goto e
v:
	E = -1
	goto w
x:
	X = aK
	goto y
H:
	Y = D
	goto I
G:
	aL = *I(p.Add(a, u(l2)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL+h<<2)), 0, 4)))
	aN = Fn1357(m, aM)
	a = m.M
	c = aN + h<<5
	goto e
F:
	aR = Fn1373(m, l0, 1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	y = aR
	goto d
b:
	r = 0
	goto c
h:
	a3 = Fn1440(m, f, l1, l3, l4)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 == 0 {
		goto b
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if base.B2i32(a5 == 0) == 0 {
		goto J
	}
	ad = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = ad
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = ad
K:
	r = 1
	goto c
A:
	a1 = Fn1661(m, b+12, l3, l4)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 < 1 {
		goto b
	}
	goto h
J:
	if c <= 671 {
		goto L
	}
	l = 6
f:
	a6 = Fn1662(m, k, f, f, b+12, l4)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 == 0 {
		goto b
	}
	F = b + 64
	G = 1
M:
	if i(u(G)>>(uint(l+-1)%32)) != 0 {
		af = l
		goto j
	}
	ae = F + 4
	H = Fn1423(m, l4)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4))) = H
	if H == 0 {
		goto b
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	ba = Fn1662(m, H, a9, k, b+12, l4)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba != 0 {
		F = ae
		G = G + 1
		goto M
	}
	goto b
j:
	if l0 == l2 {
		goto N
	}
	n = l2
O:
	bf = Fn1373(m, l0, 1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf == 0 {
		r = 0
		goto c
	}
	K = c + -1
	ag = 0
P:
	ah = ag & 1
	L = K + -1
	d = K
Q:
	N = 0
	if d < N {
		O = N
		goto k
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	ai = i(u(d) >> 5)
	if bh <= ai {
		O = N
		goto k
	}
	bi = *I(p.Add(a, u(n)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi+ai<<2)), 0, 4)))
	O = i(u(bj)>>(uint(d)%32)) & 1
k:
	if O == 0 {
		goto R
	}
	aj = 1
	g = L
	o = 0
	q = aj
	w = aj
S:
	if af == q {
		goto l
	}
	if g < 0 {
		goto l
	}
	P = 0
	if g < P {
		x = P
		goto m
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	ak = i(u(g) >> 5)
	if bk <= ak {
		x = P
		goto m
	}
	bl = *I(p.Add(a, u(n)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl+ak<<2)), 0, 4)))
	x = i(u(bm)>>(uint(g)%32)) & 1
m:
	if x != 0 {
		goto T
	}
	al = w
U:
	if x != 0 {
		goto V
	}
	am = o
W:
	g = g + -1
	o = am
	q = q + 1
	w = al
	goto S
L:
	if !(c <= 239) {
		l = 5
		goto f
	}
	if !(c <= 79) {
		l = 4
		goto f
	}
	if c < 24 {
		af = 1
		goto j
	}
	l = 3
	goto f
N:
	J = Fn1423(m, l4)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if J == 0 {
		goto b
	}
	bd = Fn1369(m, J, l2)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == 0 {
		goto b
	}
	n = J
	goto O
l:
	if ah == 0 {
		goto n
	}
	ao = o + 2
X:
	ap = ao + -1
	if ap == 0 {
		goto n
	}
	bp = Fn1662(m, l0, l0, l0, b+12, l4)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp == 0 {
		goto b
	}
	ao = ap
	goto X
R:
	if ah == 0 {
		goto Y
	}
	bn = Fn1662(m, l0, l0, l0, b+12, l4)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn == 0 {
		goto b
	}
Y:
	an = -1
	if d != 0 {
		L = L + an
		d = d + an
		goto Q
	}
	goto K
T:
	al = i(j(w<<(uint(q-o)%32)) | j(i(1)))
	goto U
V:
	am = q
	goto W
n:
	br = *I(p.Add(a, base.MemoryEA(m, v(u(b+64+w<<1&-4)), 0, 4)))
	bs = Fn1662(m, l0, l0, br, b+12, l4)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs == 0 {
		goto b
	}
	aq = 1
	ar = -1
	as = d + (o ^ ar)
	if ar < as {
		K = as
		ag = aq
		goto P
	}
	r = aq
	goto c
i:
	goto C
B:
	bu = *I(p.Add(a, v(u(l4))+24))
	au = bu + -1
	*I(p.Add(a, v(u(l4))+24)) = au
	bv = *I(p.Add(a, v(u(l4))+20))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(bv+au<<2)), 0, 4)))
	av = *I(p.Add(a, v(u(l4))+32))
	if u(av) <= u(Q) {
		goto o
	}
	aw = *I(p.Add(a, v(u(l4))+12))
	ax = Q - av
	*I(p.Add(a, v(u(l4))+12)) = aw + ax
	R = ax
	S = (aw + -1) & 15
Z:
	if R == 0 {
		goto o
	}
	if S != 0 {
		goto aa
	}
	bw = *I(p.Add(a, v(u(l4))+4))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 320, 4)))
	*I(p.Add(a, v(u(l4))+4)) = bx
	ay = 15
ab:
	R = R + 1
	S = ay
	goto Z
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 40, 4))) = 0
	*I(p.Add(a, v(u(l4))+32)) = Q
	goto i
aa:
	ay = S + -1
	goto ab
}
func Fn2111(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var al, o, N, d, am, R, A, an, s, ao, ap, O, aq, ar, as, at i
	var S, au, av, T, J, aw, ax, r, ay, az, aA, U, b, aB, c, aC i
	var e, aD, V, K, aE, aF, W, X, Y, P, f, aG, Q, aH, Z, q i
	var aI, aJ, aK, aL, aM, aN, aO, aP, aa, t, aQ, ab, ac, L, aR, aS i
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, ad, ae, af, a5 i
	var a6, a7, a8, a9, ba, ag, bb, bc, B, ah, ai, aj, w, x, y, z i
	var g, h, j, k, l, n, bd, be, ak, bf, C, D, E, F, G, H i
	var bg, bh, bi, bj, bk, bl i
	al = m.G0
	o = al - 64
	m.G0 = o
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 60, 4))) = 0
	if l1 != 0 {
		goto i
	}
	R = 786690
j:
	A = 0
	g = R
	h = A
	j = A
	k = A
	l = A
	n = A
b:
	Fn2571(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Fn2573(m, 524975, 214, 75884)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ak = 0
	Fn2574(m, 16, g, ak, ak)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	C = 0
	D = h
	E = j
	F = k
	G = l
	H = n
e:
	Fn1363(m, G)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Fn1363(m, E)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	Fn1363(m, F)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *I(p.Add(a, v(u(o))+60))
	Fn3736(m, bj, H, 524975, 218)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	Fn1420(m, D)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	m.G0 = o + 64
	return C
k:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if an == 0 {
		goto l
	}
	s = 524320
	ao = Fn1280(m, l0, l2, 128)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		B = s
		goto d
	}
	O = *I(p.Add(a, v(u(l1))+16))
	if O == 0 {
		B = s
		goto d
	}
	aq = Fn4140(m, O)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*I(p.Add(a, v(u(o))+48)) = aq
	as = Fn1302(m, l0, 197188, o+48)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as < 1 {
		B = s
		goto d
	}
	S = 0
	au = Fn1302(m, l0, 9359890, S)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au < 1 {
		ah = s
		ai = S
		goto g
	}
	T = Fn2707(m, O)
	a = m.M
	if T != 0 {
		goto m
	}
	J = 0
	C = 1
	D = d
	E = J
	F = J
	G = J
	H = J
	goto e
i:
	N = 524291
	d = Fn1417(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if d != 0 {
		goto k
	}
	R = N
	goto j
a:
	return 0
c:
	g = w
	h = d
	j = x
	k = y
	l = z
	n = 0
	goto b
g:
	aj = 0
	w = ah
	x = ai
	y = aj
	z = aj
	goto c
d:
	ah = B
	ai = 0
	goto g
l:
	aA = *I(p.Add(a, u(l1)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 4, 4)))
	b = Fn1365(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if b == 0 {
		B = N
		goto d
	}
	c = Fn1365(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if c != 0 {
		goto n
	}
	V = 0
o:
	w = N
	x = V
	y = 0
	z = b
	goto c
m:
	aw = Fn1280(m, l0, l2, 128)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		B = s
		goto d
	}
	*I(p.Add(a, v(u(o))+32)) = T
	r = 0
	ay = Fn1302(m, l0, 1562807, o+32)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay < 1 {
		g = s
		h = d
		j = r
		k = r
		l = r
		n = r
		goto b
	}
	C = 1
	D = d
	E = r
	F = r
	G = r
	H = r
	goto e
p:
	K = 524304
	aE = Fn2057(m, l1, b, c, e, d)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		w = K
		x = c
		y = e
		z = b
		goto c
	}
	W = *I(p.Add(a, v(u(l1))+4))
	if W == 0 {
		w = K
		x = c
		y = e
		z = b
		goto c
	}
	X = *I(p.Add(a, v(u(l1))+8))
	Y = *I(p.Add(a, v(u(l1))+12))
	if X == 0 {
		w = K
		x = c
		y = e
		z = b
		goto c
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	f = Fn2093(m, l1, W, P, o+60, d)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if f == 0 {
		w = K
		x = c
		y = e
		z = b
		goto c
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	if Q != 0 {
		goto q
	}
	Z = 0
r:
	q = 524320
	aI = Fn1280(m, l0, l2, 128)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		g = q
		h = d
		j = c
		k = e
		l = b
		n = f
		goto b
	}
	aK = Fn4140(m, U)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*I(p.Add(a, v(u(o))+16)) = aK
	aM = Fn1302(m, l0, 1562282, o+16)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM < 1 {
		g = q
		h = d
		j = c
		k = e
		l = b
		n = f
		goto b
	}
	if U != 407 {
		goto s
	}
	aO = *I(p.Add(a, u(l1)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 4, 4)))
	if aP != 407 {
		L = 0
		goto f
	}
	aa = 0
	t = aa
t:
	if t == 24 {
		L = aa
		goto f
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l1+44+t)), 0, 4)))
	if aQ == 0 {
		goto u
	}
	t = t + 4
	goto t
n:
	e = Fn1365(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if e != 0 {
		goto p
	}
	V = c
	goto o
q:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	Z = aH
	goto r
h:
	a1 = Fn1601(m, l0, 1555501, c, 0, l2)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == 0 {
		g = q
		h = d
		j = c
		k = e
		l = b
		n = f
		goto b
	}
	a3 = Fn1601(m, l0, 1555495, e, 0, l2)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 == 0 {
		g = q
		h = d
		j = c
		k = e
		l = b
		n = f
		goto b
	}
	ad = *I(p.Add(a, v(u(o))+60))
	if ad == 0 {
		goto v
	}
	if P == 4 {
		goto w
	}
	ae = 1028601
x:
	if P == 2 {
		goto y
	}
	af = ae
z:
	a5 = Fn2112(m, l0, af, ad, f, l2)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 == 0 {
		g = q
		h = d
		j = c
		k = e
		l = b
		n = f
		goto b
	}
v:
	a7 = Fn1601(m, l0, 1539890, X, 0, l2)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == 0 {
		g = q
		h = d
		j = c
		k = e
		l = b
		n = f
		goto b
	}
	if Y == 0 {
		goto A
	}
	a9 = Fn1601(m, l0, 1539159, Y, 0, l2)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 == 0 {
		g = q
		h = d
		j = c
		k = e
		l = b
		n = f
		goto b
	}
A:
	ag = 1
	if Q == 0 {
		C = ag
		D = d
		E = c
		F = e
		G = b
		H = f
		goto e
	}
	bb = Fn2112(m, l0, 1028177, Q, Z, l2)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb != 0 {
		C = ag
		D = d
		E = c
		F = e
		G = b
		H = f
		goto e
	}
	g = q
	h = d
	j = c
	k = e
	l = b
	n = f
	goto b
s:
	aZ = Fn1601(m, l0, 1027771, b, 0, l2)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		g = q
		h = d
		j = c
		k = e
		l = b
		n = f
		goto b
	}
	goto h
B:
	if L == 0 {
		g = q
		h = d
		j = c
		k = e
		l = b
		n = f
		goto b
	}
	aR = Fn1280(m, l0, l2, 128)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		g = q
		h = d
		j = c
		k = e
		l = b
		n = f
		goto b
	}
	aT = Fn4140(m, L)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*I(p.Add(a, u(o))) = aT
	aV = Fn1302(m, l0, 1562266, o)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV < 1 {
		g = q
		h = d
		j = c
		k = e
		l = b
		n = f
		goto b
	}
	aX = Fn1601(m, l0, 1027641, b, 0, l2)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != 0 {
		goto h
	}
	g = q
	h = d
	j = c
	k = e
	l = b
	n = f
	goto b
f:
	goto B
u:
	if t == 8 {
		goto C
	}
	ab = 0
D:
	if t == 16 {
		goto E
	}
	ac = ab
F:
	L = ac
	goto f
C:
	ab = 682
	goto D
E:
	ac = 683
	goto F
w:
	ae = 1028621
	goto x
y:
	af = 1028647
	goto z
}
func Fn2196(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bU, b, c, au, I, K, q, L, r, av, l, N, O, s, P, Q i
	var R, S, T, aw, ax, U, ay, az, aA, aB, aC, aD, aE, aF, aG, aH i
	var aI, aJ, aK i
	var t, n, w, x, V, aL, W, X, Y, Z, aa, ab, y, ac, z, ad j
	var o, A, ae, aM, af, d, aN, aO, B, aP, aQ, aR, aS, aT, ag, aU j
	var ah, e, aV, aW, C, aX, aY, aZ, a0, a1, ai, a2, aj, f, a3, a4 j
	var D, a5, a6, a7, a8, a9, bV, ba, bb, bW, bc, bd, bX, be, bf, bg j
	var bh, ak, bi, E, bj, bk, al, bl, am, g, bm, bn, F, bo, bp, bq j
	var br, bs, an, bt, ao, h, bu, bv, G, bw, bx, by, bz, bA, ap, bB j
	var aq, k, bC, bD, H, bE, bF, bG, bH, bI, bY, bJ, bK, bZ, bL, bM j
	var b0, bN, bO, b1, b2, bP, b3, bQ, ar, b4, as, bR, b5, at, b6, bS j
	var bT, b7 j
	bU = m.G0
	b = bU - 192
	m.G0 = b
	c = 0
	for {
		if c != 32 {
			aI = l1 + c
			aJ = 32
			b1 = *J(p.Add(a, base.MemoryEA(m, v(u(aI+aJ)), 0, 8)))
			b2 = *J(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(b+160+c)), 0, 8))) = b1 + b2
			aK = l2 + c
			bP = *J(p.Add(a, base.MemoryEA(m, v(u(aK+aJ)), 0, 8)))
			b3 = *J(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 8)))
			bQ = bP + b3
			*J(p.Add(a, base.MemoryEA(m, v(u(b+128+c)), 0, 8))) = bQ
			*J(p.Add(a, base.MemoryEA(m, v(u(b+96+c)), 0, 8))) = bQ + bP
			c = c + 8
			continue
		}
		break
		break
	}
	au = 0
	t = 0
	I = l1 + 40
	K = b + 160 | 8
	q = au
	L = 3
	n = t
	w = t
	x = t
	V = t
	r = au
	for {
		if r == 4 {
			break
		}
		av = q + 8
		aL = 0
		l = 0
		W = n
		X = w
		Y = x
		Z = V
		aa = aL
		N = b + 128
		O = l2
		ab = aL
		for {
			if av != l {
				aB = b + 64
				aC = O + q
				al = *J(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 8)))
				bl = 0
				aD = l1 + l
				am = *J(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 8)))
				g = 32
				bm = j(v(am) >> (uint(g) % 64))
				bn = j(v(al) >> (uint(g) % 64))
				F = 4294967295
				bo = am & F
				bp = al & F
				bq = bo * bp
				br = j(v(bq)>>(uint(g)%64)) + bo*bn
				bs = br&F + bm*bp
				*J(p.Add(a, base.MemoryEA(m, v(u(aB)), 8, 8))) = bl*al + bl*am + bm*bn + j(v(br)>>(uint(g)%64)) + j(v(bs)>>(uint(g)%64))
				*J(p.Add(a, u(aB))) = bs<<(uint(g)%64) | bq&F
				aE = b + 48
				an = *J(p.Add(a, base.MemoryEA(m, v(u(N+q)), 0, 8)))
				bt = 0
				ao = *J(p.Add(a, base.MemoryEA(m, v(u(b+160+l)), 0, 8)))
				h = 32
				bu = j(v(ao) >> (uint(h) % 64))
				bv = j(v(an) >> (uint(h) % 64))
				G = 4294967295
				bw = ao & G
				bx = an & G
				by = bw * bx
				bz = j(v(by)>>(uint(h)%64)) + bw*bv
				bA = bz&G + bu*bx
				*J(p.Add(a, base.MemoryEA(m, v(u(aE)), 8, 8))) = bt*an + bt*ao + bu*bv + j(v(bz)>>(uint(h)%64)) + j(v(bA)>>(uint(h)%64))
				*J(p.Add(a, u(aE))) = bA<<(uint(h)%64) | by&G
				aF = b + 80
				aG = 32
				ap = *J(p.Add(a, base.MemoryEA(m, v(u(aC+aG)), 0, 8)))
				bB = 0
				aq = *J(p.Add(a, base.MemoryEA(m, v(u(aD+aG)), 0, 8)))
				k = 32
				bC = j(v(aq) >> (uint(k) % 64))
				bD = j(v(ap) >> (uint(k) % 64))
				H = 4294967295
				bE = aq & H
				bF = ap & H
				bG = bE * bF
				bH = j(v(bG)>>(uint(k)%64)) + bE*bD
				bI = bH&H + bC*bF
				*J(p.Add(a, base.MemoryEA(m, v(u(aF)), 8, 8))) = bB*ap + bB*aq + bC*bD + j(v(bH)>>(uint(k)%64)) + j(v(bI)>>(uint(k)%64))
				*J(p.Add(a, u(aF))) = bI<<(uint(k)%64) | bG&H
				bY = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8)))
				bJ = *J(p.Add(a, v(u(b))+48))
				bK = bJ + W
				bZ = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8)))
				bL = *J(p.Add(a, v(u(b))+64))
				bM = bL + aa
				b0 = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8)))
				bN = *J(p.Add(a, v(u(b))+80))
				bO = bN + Y
				aH = -8
				l = l + 8
				W = bK
				X = bY + X + base.I64_extend_i32_u(base.B2i32(v(bK) < v(bJ)))
				Y = bO
				Z = b0 + Z + base.I64_extend_i32_u(base.B2i32(v(bO) < v(bN)))
				aa = bM
				N = N + aH
				O = O + aH
				ab = bZ + ab + base.I64_extend_i32_u(base.B2i32(v(bM) < v(bL)))
				continue
			}
			break
			break
		}
		s = I
		P = b + 152
		y = W
		ac = X
		z = Y
		ad = Z
		o = aa
		Q = L
		R = b + 120
		A = ab
		S = K
		T = l2 + 56
		for {
			if Q == 0 {
				break
			}
			aw = b + 32
			ae = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8)))
			aM = 0
			af = *J(p.Add(a, base.MemoryEA(m, v(u(s+-32)), 0, 8)))
			d = 32
			aN = j(v(af) >> (uint(d) % 64))
			aO = j(v(ae) >> (uint(d) % 64))
			B = 4294967295
			aP = af & B
			aQ = ae & B
			aR = aP * aQ
			aS = j(v(aR)>>(uint(d)%64)) + aP*aO
			aT = aS&B + aN*aQ
			*J(p.Add(a, base.MemoryEA(m, v(u(aw)), 8, 8))) = aM*ae + aM*af + aN*aO + j(v(aS)>>(uint(d)%64)) + j(v(aT)>>(uint(d)%64))
			*J(p.Add(a, u(aw))) = aT<<(uint(d)%64) | aR&B
			ax = b + 16
			ag = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8)))
			aU = 0
			ah = *J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8)))
			e = 32
			aV = j(v(ah) >> (uint(e) % 64))
			aW = j(v(ag) >> (uint(e) % 64))
			C = 4294967295
			aX = ah & C
			aY = ag & C
			aZ = aX * aY
			a0 = j(v(aZ)>>(uint(e)%64)) + aX*aW
			a1 = a0&C + aV*aY
			*J(p.Add(a, base.MemoryEA(m, v(u(ax)), 8, 8))) = aU*ag + aU*ah + aV*aW + j(v(a0)>>(uint(e)%64)) + j(v(a1)>>(uint(e)%64))
			*J(p.Add(a, u(ax))) = a1<<(uint(e)%64) | aZ&C
			ai = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
			a2 = 0
			aj = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
			f = 32
			a3 = j(v(aj) >> (uint(f) % 64))
			a4 = j(v(ai) >> (uint(f) % 64))
			D = 4294967295
			a5 = aj & D
			a6 = ai & D
			a7 = a5 * a6
			a8 = j(v(a7)>>(uint(f)%64)) + a5*a4
			a9 = a8&D + a3*a6
			*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = a2*ai + a2*aj + a3*a4 + j(v(a8)>>(uint(f)%64)) + j(v(a9)>>(uint(f)%64))
			*J(p.Add(a, u(b))) = a9<<(uint(f)%64) | a7&D
			bV = *J(p.Add(a, v(u(b))+8))
			ba = *J(p.Add(a, u(b)))
			bb = ba + z
			bW = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
			bc = *J(p.Add(a, v(u(b))+16))
			bd = bc + y
			bX = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
			be = *J(p.Add(a, v(u(b))+32))
			bf = be + o
			U = -8
			ay = 8
			s = s + ay
			P = P + U
			y = bd
			ac = bW + ac + base.I64_extend_i32_u(base.B2i32(v(bd) < v(bc)))
			z = bb
			ad = bV + ad + base.I64_extend_i32_u(base.B2i32(v(bb) < v(ba)))
			o = bf
			Q = Q + -1
			R = R + U
			A = bX + A + base.I64_extend_i32_u(base.B2i32(v(bf) < v(be)))
			S = S + ay
			T = T + U
			continue
			break
		}
		az = l0 + r<<3
		bg = y - o
		bh = 72057594037927935
		*J(p.Add(a, base.MemoryEA(m, v(u(az)), 32, 8))) = bg & bh
		ak = z + o
		*J(p.Add(a, u(az))) = ak & bh
		bi = ac - A - base.I64_extend_i32_u(base.B2i32(v(y) < v(o)))
		E = 56
		bj = 8
		bk = ad + A + base.I64_extend_i32_u(base.B2i32(v(ak) < v(z)))
		aA = 8
		I = I + aA
		K = K + aA
		q = av
		L = L + -1
		n = j(v(bg)>>(uint(E)%64)) | bi<<(uint(bj)%64)
		w = j(v(bi) >> (uint(E) % 64))
		x = j(v(ak)>>(uint(E)%64)) | bk<<(uint(bj)%64)
		V = j(v(bk) >> (uint(E) % 64))
		r = r + 1
		continue
		break
	}
	ar = x + n
	b4 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	as = ar + b4
	bR = 72057594037927935
	*J(p.Add(a, v(u(l0))+32)) = as & bR
	b5 = *J(p.Add(a, u(l0)))
	at = n + b5
	*J(p.Add(a, u(l0))) = at & bR
	b6 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	bS = 56
	bT = 8
	*J(p.Add(a, v(u(l0))+40)) = b6 + (j(v(as)>>(uint(bS)%64)) | (V+w+base.I64_extend_i32_u(base.B2i32(v(ar) < v(x)))+base.I64_extend_i32_u(base.B2i32(v(as) < v(ar))))<<(uint(bT)%64))
	b7 = *J(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, v(u(l0))+8)) = b7 + (j(v(at)>>(uint(bS)%64)) | (w+base.I64_extend_i32_u(base.B2i32(v(at) < v(n))))<<(uint(bT)%64))
	m.G0 = b + 192
	return
}
func Fn2351(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ae, b, af, ag, y, ah, ai, d, aj, ak, al, z, am, an, ao, S i
	var ap, aq, T, ar, A, U, V, B, W, C, e, r, D, as, at, au i
	var s, av, E, aw, X, ax, F, t, G, Y, H, ay, K, g, l, L i
	var az, aA, aB, n, aC, Z, h, N, aD, aE, aF, c, aG, aH, aI, aJ i
	var aK, aL, aM, k, aN, aO, O, P, aP, aQ, aR, w, aS, aT, aU, aV i
	var o, aW, aX, aY, x, q, aa, aZ, ab, a0, a1, a2, a3, a4, f, a5 i
	var a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, Q i
	var ac, bl, bm, R i
	var ad j
	ae = m.G0
	b = ae - 80
	m.G0 = b
	if l0 != 0 {
		goto m
	}
	Fn2571(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn2573(m, 531158, 589, 539981)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	y = 0
	Fn2574(m, 60, 786690, y, y)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	R = y
i:
	m.G0 = b + 80
	return R
m:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if ai == 0 {
		goto j
	}
	d = Fn4780(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if d != 0 {
		goto n
	}
	Fn2571(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn2573(m, 531158, 609, 539981)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	z = 0
	Fn2574(m, 60, 524303, z, z)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		R = z
		goto i
	}
a:
	return 0
j:
	R = 1
	goto i
n:
	Fn2380(m, l1, 721, d)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if d != 0 {
		goto o
	}
	S = -1
p:
	if l2 != 0 {
		goto q
	}
	ap = Fn4367(m, l1, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto k
	}
q:
	T = *I(p.Add(a, v(u(l0))+12))
	if T != 0 {
		goto r
	}
	A = -1
s:
	U = 0
	if U < A {
		goto t
	}
	V = U
u:
	B = *I(p.Add(a, v(u(l0))+12))
	W = 722
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 16, 4)))
	if C == W {
		goto v
	}
	*I(p.Add(a, v(u(B))+8)) = 0
v:
	*I(p.Add(a, v(u(B))+16)) = W
	e = 0
w:
	r = *I(p.Add(a, v(u(l0))+12))
	if V == e {
		goto x
	}
	D = 0
	if r == D {
		s = D
		goto d
	}
	if e < 0 {
		s = D
		goto d
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if as <= e {
		s = 0
		goto d
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at+e<<2)), 0, 4)))
	s = au
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 20, 4))) = e
	e = e + 1
	goto w
o:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	S = ao
	goto p
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 0
	*J(p.Add(a, v(u(b))+4)) = 0
	*I(p.Add(a, u(b))) = l0
	X = *I(p.Add(a, v(u(l0))+12))
	if X != 0 {
		goto y
	}
	F = -1
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = F
	t = F
	G = 0
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = t
	Y = t
	H = 0
B:
	*I(p.Add(a, v(u(b))+12)) = H
	if 1 < u(H) {
		goto C
	}
	ay = *I(p.Add(a, v(u(b))+16))
	K = Y
	g = ay
D:
	if u(K) <= u(g) {
		goto E
	}
	l = 0
	L = *I(p.Add(a, v(u(l0))+12))
	if L == l {
		n = l
		goto e
	}
	if g < 0 {
		n = l
		goto e
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if az <= g {
		n = 0
		goto e
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA+g<<2)), 0, 4)))
	n = aB
e:
	if n == 0 {
		Z = l
		goto F
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	Z = aC
F:
	*I(p.Add(a, v(u(b))+8)) = 0
	*I(p.Add(a, v(u(b))+4)) = Z
	h = l
G:
	if h == S {
		goto H
	}
	N = 0
	if d == N {
		c = N
		goto f
	}
	if h < 0 {
		c = N
		goto f
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if aD <= h {
		c = 0
		goto f
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE+h<<2)), 0, 4)))
	c = aF
f:
	aG = Fn2373(m, c)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = Fn3953(m, aG)
	a = m.M
	aJ = *I(p.Add(a, v(u(b))+4))
	aK = Fn2379(m, c, aJ, b+8)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		goto b
	}
	aM = *I(p.Add(a, v(u(b))+16))
	k = aM
I:
	aN = *I(p.Add(a, v(u(b))+28))
	if u(aN) <= u(k) {
		goto J
	}
	aO = *I(p.Add(a, u(b)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 12, 4)))
	P = 0
	if O == P {
		w = P
		goto g
	}
	if k < 0 {
		w = P
		goto g
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if aP <= k {
		w = 0
		goto g
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ+k<<2)), 0, 4)))
	w = aR
g:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 12, 4)))
	if aS != aU {
		k = k + 1
		goto I
	}
b:
	h = h + 1
	goto G
r:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	A = ar
	goto s
t:
	V = A
	goto u
x:
	Fn4800(m, r)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(l0))+12))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 4)))
	if aw == C {
		goto K
	}
	*I(p.Add(a, v(u(E))+8)) = 0
K:
	*I(p.Add(a, v(u(E))+16)) = C
	goto k
y:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	F = ax
	goto z
E:
	bm = *I(p.Add(a, v(u(b))+12))
	Y = K
	H = bm + 1
	goto B
C:
	Q = *I(p.Add(a, v(u(b))+28))
	*I(p.Add(a, v(u(b))+20)) = Q
	ac = *I(p.Add(a, v(u(b))+24))
	*I(p.Add(a, v(u(b))+16)) = ac
	if Q == ac {
		goto L
	}
	if u(G) < 10 {
		t = Q
		G = G + 1
		goto A
	}
L:
	Fn4796(m, d, 723)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto j
c:
	Fn2346(m, f)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
H:
	bj = *I(p.Add(a, v(u(b))+20))
	K = bj
	g = g + 1
	goto D
J:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	o = m.T0[aV].(func(*base.Module, i) i)(m, aI)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	if aX == 0 {
		goto h
	}
	aY = *I(p.Add(a, u(b)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 4, 4)))
	if x == 0 {
		goto h
	}
	q = b + 32
	aa = 0
	if x == aa {
		ab = aa
		goto M
	}
	aZ = Fn9478(m, x)
	a = m.M
	ab = aZ
M:
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4))) = -1
	*I(p.Add(a, v(u(q))+12)) = ab
	*I(p.Add(a, v(u(q))+8)) = x
	*I(p.Add(a, v(u(q))+4)) = 4
	*I(p.Add(a, u(q))) = 384686
	*I(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 4))) = 0
	ad = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 8))) = ad
	*J(p.Add(a, base.MemoryEA(m, v(u(b+52)), 0, 8))) = ad
	a0 = *I(p.Add(a, v(u(c))+40))
	a1 = m.T0[a0].(func(*base.Module, i, i) i)(m, o, b+32)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 != 0 {
		goto h
	}
	a3 = *I(p.Add(a, v(u(c))+28))
	m.T0[a3].(func(*base.Module, i))(m, o)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto b
h:
	f = Fn2345(m, c, o)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if f != 0 {
		goto N
	}
	a6 = *I(p.Add(a, v(u(c))+28))
	m.T0[a6].(func(*base.Module, i))(m, o)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
N:
	a8 = *I(p.Add(a, v(u(b))+12))
	switch a8 {
	case 0:
		goto O
	case 1:
		goto P
	default:
	}
l:
	bf = *I(p.Add(a, u(b)))
	bg = Fn2350(m, bf, f)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg == 0 {
		goto c
	}
	bi = *I(p.Add(a, v(u(b))+28))
	*I(p.Add(a, v(u(b))+28)) = bi + 1
	goto b
P:
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	bd = Fn2379(m, c, bc, f+16)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd != 0 {
		goto c
	}
	goto l
O:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	ba = Fn2379(m, c, a9, f+16)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba != 0 {
		goto l
	}
	goto c
	goto c
}
func Fn2748(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, b, E, F, G, x, H, y, z, J, K, L, A, N, O, w i
	var e, c, o, f, g, d, P, Q, R, S, T, U, V, W, X, Y i
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao i
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, h i
	var j, k, l, n, s, t, aE, aF, aG, aH, aI, aJ, aK, q, r, aL i
	var aM, B, aN, aO, C i
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	b = Fn2747(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if b != 0 {
		goto h
	}
	Fn2571(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	Fn2573(m, 530709, 1896, 300372)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	x = 0
	Fn2574(m, 6, 524294, x, x)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	return 0
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 0
	y = 786691
	z = 1904
	J = Fn2768(m, l2, l0, 824, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J == 0 {
		q = y
		r = z
		goto c
	}
	L = *I(p.Add(a, u(b)))
	if L == -1 {
		q = y
		r = z
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = l0
	A = Fn3507(m, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = A
	if A == 0 {
		goto d
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = O
	w = 0
	e = w
	c = w
	o = D
	f = w
	g = w
	d = w
i:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	switch P {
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
	case 8:
		goto r
	case 9:
		goto s
	case 10:
		goto t
	case 11:
		goto u
	case 12:
		goto v
	case 13:
		goto w
	case 14:
		goto x
	case 15:
		goto y
	case 16:
		goto z
	case 17:
		goto A
	case 18:
		goto B
	case 19:
		goto C
	case 20:
		goto D
	default:
		h = e
		j = c
		k = f
		l = g
		n = d
	}
a:
	e = h
	c = j
	o = o + 8
	f = k
	g = l
	d = n
	goto i
b:
	return 0
g:
	return C
d:
	Fn2711(m, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	C = 0
	goto g
c:
	Fn2571(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	Fn2573(m, 530709, r, 300372)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	B = 0
	Fn2574(m, 6, q, B, B)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	goto d
j:
	s = 193
	t = 2042
	switch f + e + g {
	case 0:
		goto E
	default:
		q = s
		r = t
		goto c
	case 3, 4:
		goto e
	}
x:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
	if aC != 0 {
		h = e
		j = c
		k = f
		l = g
		n = d
		goto a
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+144)) = aD
	h = e
	j = c
	k = f
	l = g
	n = d
	goto a
w:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 140, 4)))
	if aA != 0 {
		h = e
		j = c
		k = f
		l = g
		n = d
		goto a
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+140)) = aB
	h = e
	j = c
	k = f
	l = g
	n = d
	goto a
v:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 4)))
	if ay != 0 {
		h = e
		j = c
		k = f
		l = g
		n = d
		goto a
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+136)) = az
	h = e
	j = c
	k = f
	l = g
	n = d
	goto a
u:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 132, 4)))
	if aw != 0 {
		h = e
		j = c
		k = f
		l = g
		n = d
		goto a
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+132)) = ax
	h = e
	j = c
	k = f
	l = g
	n = d
	goto a
t:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 4)))
	if au != 0 {
		h = e
		j = c
		k = f
		l = g
		n = d
		goto a
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+128)) = av
	h = e
	j = c
	k = f
	l = g
	n = d
	goto a
s:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 124, 4)))
	if as != 0 {
		h = e
		j = c
		k = f
		l = g
		n = d
		goto a
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+124)) = at
	h = e
	j = c
	k = f
	l = g
	n = d
	goto a
r:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 120, 4)))
	if aq != 0 {
		h = e
		j = c
		k = f
		l = g
		n = d
		goto a
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+120)) = ar
	h = e
	j = c
	k = f
	l = g
	n = d
	goto a
q:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 116, 4)))
	if ao != 0 {
		h = e
		j = c
		k = f
		l = g
		n = d
		goto a
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+116)) = ap
	h = e
	j = c
	k = f
	l = g
	n = d + 1
	goto a
B:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 4)))
	if am != 0 {
		h = e
		j = c
		k = f
		l = g
		n = d
		goto a
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+112)) = an
	h = e
	j = c + 1
	k = f
	l = g
	n = d
	goto a
A:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	if ak != 0 {
		h = e
		j = c
		k = f
		l = g
		n = d
		goto a
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+108)) = al
	h = e
	j = c + 1
	k = f
	l = g
	n = d
	goto a
z:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4)))
	if ai != 0 {
		h = e
		j = c
		k = f
		l = g
		n = d
		goto a
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+104)) = aj
	h = e
	j = c + 1
	k = f
	l = g
	n = d
	goto a
y:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4)))
	if ag != 0 {
		h = e
		j = c
		k = f
		l = g
		n = d
		goto a
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+100)) = ah
	h = e
	j = c + 1
	k = f
	l = g
	n = d
	goto a
p:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4)))
	if ae != 0 {
		h = e
		j = c
		k = f
		l = g
		n = d
		goto a
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+96)) = af
	h = e
	j = c
	k = f
	l = g
	n = d
	goto a
o:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4)))
	if ac != 0 {
		h = e
		j = c
		k = f
		l = g
		n = d
		goto a
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+92)) = ad
	h = e + 1
	j = c
	k = f
	l = g
	n = d
	goto a
n:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4)))
	if aa != 0 {
		h = e
		j = c
		k = f
		l = g
		n = d
		goto a
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+88)) = ab
	h = e + 1
	j = c
	k = f
	l = g
	n = d
	goto a
D:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 152, 4)))
	if Y != 0 {
		h = e
		j = c
		k = f
		l = g
		n = d
		goto a
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+152)) = Z
	h = e
	j = c
	k = f
	l = 1
	n = d
	goto a
C:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 148, 4)))
	if W != 0 {
		h = e
		j = c
		k = f
		l = g
		n = d
		goto a
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+148)) = X
	h = e
	j = c
	k = 1
	l = g
	n = d
	goto a
m:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 84, 4)))
	if U != 0 {
		h = e
		j = c
		k = f
		l = g
		n = d
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+84)) = V
	h = e
	j = c
	k = f
	l = 1
	n = d
	goto a
l:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 4)))
	if S != 0 {
		h = e
		j = c
		k = f
		l = g
		n = d
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+80)) = T
	h = e
	j = c
	k = 1
	l = g
	n = d
	goto a
k:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4)))
	if Q != 0 {
		h = e
		j = c
		k = f
		l = g
		n = d
		goto a
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+76)) = R
	h = e
	j = c
	k = f
	l = g
	n = d + 1
	goto a
e:
	if c == 0 {
		goto F
	}
	if c < 3 {
		q = s
		r = t
		goto c
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	if aF == 0 {
		q = s
		r = t
		goto c
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 4)))
	if aG == 0 {
		q = s
		r = t
		goto c
	}
	if d == 2 {
		goto f
	}
	q = s
	r = t
	goto c
E:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4)))
	if aE != 0 {
		goto e
	}
	if c == 0 {
		q = s
		r = t
		goto c
	}
	goto e
f:
	if l2 == 0 {
		goto G
	}
	aH = Fn3937(m, l2)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	if aH == 0 {
		goto d
	}
G:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4))) = l2
	aJ = Fn2802(m, b)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	if aJ != 0 {
		C = b
		goto g
	}
	q = 225
	r = 2051
	goto c
F:
	if d != 2 {
		q = s
		r = t
		goto c
	}
	goto f
	goto f
}
func Fn4665(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var U, aE, q, C, aF, b, aG, aH, k, aI, l, aJ, r, D, s, aK i
	var V, W, X, t, o, E, F, Y, aL, G, aM, aN, aO, Z, aa, aP i
	var aQ, aR, H, c, d, aS, h, aT, aU, aV, aW, aX, aY, ab, aZ, a0 i
	var a1, K, a2, a3, a4, a5, a6, a7, ac, a8, ad, a9, ba, bb, bc, bd i
	var L, ae, af, N, be, bf, bg, ag, bh, bi, ah, bj, bk, bl, ai, bm i
	var O, bn, bo, bp, aj, ak, al, bq, br, bs, bt, bu, bv, bw, bx, by i
	var bz, n, bA, bB, bC, am, bD, w, bE, bF, an, bG, bH, bI, bJ, bK i
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, ao, P, x, bW, y i
	var ap, aq, z, ar, as, bX, at, bY, au, A, Q, av, aw, bZ, ax, e i
	var f, g, ay, b0, az, b1, R, aA, aB, aC, S, T, b2, b3, aD, b4 i
	var b5 i
	var b6, b7 j
	_ = aL
	U = 0
	aE = m.G0
	q = aE - 16
	m.G0 = q
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4))) = U
	C = -1
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	b = Fn1416(m, aF)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if b != 0 {
		goto o
	}
	e = U
	f = C
	g = 0
b:
	if b == 0 {
		goto g
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if ay == 0 {
		goto p
	}
	*I(p.Add(a, v(u(b))+36)) = ay + -1
q:
	Fn1420(m, b)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	Fn3736(m, g, e, 526095, 434)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	m.G0 = q + 16
	return f
o:
	Fn1421(m, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	k = Fn1423(m, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	l = Fn1423(m, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	s = D + -1
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 1))))
	if aK&4 == 0 {
		goto r
	}
	V = *I(p.Add(a, v(u(r))+8))
	W = 0
	if W < V {
		goto s
	}
	X = W
t:
	t = 0
	o = t
	E = t
	F = t
	Y = t
u:
	if X == o {
		goto v
	}
	aL = base.B2i32(s == o)
	if s == o {
		goto w
	}
	G = Y
x:
	aM = *I(p.Add(a, u(r)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM+E)), 0, 4)))
	aO = Fn1357(m, aN)
	a = m.M
	if s == o {
		goto y
	}
	Z = 0
z:
	o = o + 1
	E = E + 4
	F = (G^-1)&32 + F + Z
	Y = G
	goto u
a:
	return 0
e:
	c = base.I32_div_s(H+7, i(8))
	d = Fn3730(m, c, 526095, 334)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if l == 0 {
		e = c
		f = C
		g = d
		goto b
	}
	if d == 0 {
		e = c
		f = C
		g = d
		goto b
	}
	h = -1
	switch l4 + h {
	case 0:
		goto A
	default:
	case 2:
		goto B
	case 4:
		goto C
	}
	Fn2571(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Fn2573(m, 526095, 349, 70342)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ab = 0
	Fn2574(m, 4, 118, ab, ab)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	e = c
	f = h
	g = d
	goto b
r:
	if D != 0 {
		goto D
	}
	H = 0
	goto e
s:
	X = V
	goto t
v:
	if D != 0 {
		goto E
	}
	aa = 0
F:
	H = aa
	goto e
w:
	G = -1
	goto x
y:
	Z = aO
	goto z
E:
	aa = F
	goto F
D:
	aP = *I(p.Add(a, u(r)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP+s<<2)), 0, 4)))
	aR = Fn1357(m, aQ)
	a = m.M
	H = aR + s<<5
	goto e
f:
	if K < 1 {
		e = c
		f = h
		g = d
		goto b
	}
	a2 = Fn1374(m, d, c, k)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		e = c
		f = h
		g = d
		goto b
	}
	a4 = *I(p.Add(a, v(u(l3))+20))
	a5 = Fn1388(m, k, a4)
	a = m.M
	if a5 < 0 {
		goto G
	}
	Fn2571(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Fn2573(m, 526095, 360, 70342)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ac = 0
	Fn2574(m, 4, 132, ac, ac)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	e = c
	f = h
	g = d
	goto b
A:
	a0 = Fn4673(m, d, c, l1, l0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	K = a0
	goto f
B:
	aV = Fn4660(m, d, c, l1, l0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	K = aV
	goto f
C:
	aT = Fn4736(m, d, c, l1, l0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	K = aT
	goto f
G:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 92, 4)))
	if ad&2 == 0 {
		L = ad
		goto H
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 116, 4)))
	ba = *I(p.Add(a, v(u(l3))+20))
	bb = Fn1466(m, l3+96, a9, ba, b)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb == 0 {
		e = c
		f = h
		g = d
		goto b
	}
	bd = *I(p.Add(a, v(u(l3))+92))
	L = bd
H:
	ae = 0
	af = L & 128
	if af != 0 {
		aj = ae
		ak = L
		al = ae
		goto h
	}
	N = Fn4666(m, l3, q+12, b)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if N != 0 {
		goto I
	}
	Fn2571(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	Fn2573(m, 526095, 372, 70342)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ag = 0
	Fn2574(m, 4, 786691, ag, ag)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	e = c
	f = h
	g = d
	goto b
h:
	if ak&32 != 0 {
		goto i
	}
	bq = *I(p.Add(a, v(u(l3))+8))
	if bq == 1 {
		goto i
	}
	br = *I(p.Add(a, v(u(l3))+32))
	if br == 0 {
		goto c
	}
	bs = *I(p.Add(a, v(u(l3))+36))
	if bs == 0 {
		goto c
	}
	bt = *I(p.Add(a, v(u(l3))+40))
	if bt == 0 {
		goto c
	}
	bu = *I(p.Add(a, v(u(l3))+44))
	if bu == 0 {
		goto c
	}
	bv = *I(p.Add(a, v(u(l3))+48))
	if bv == 0 {
		goto c
	}
i:
	bw = *I(p.Add(a, v(u(l3))+12))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 20, 4)))
	by = m.T0[bx].(func(*base.Module, i, i, i, i) i)(m, l, k, l3, b)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by != 0 {
		goto j
	}
	e = c
	f = h
	g = d
	goto b
I:
	bi = *I(p.Add(a, v(u(q))+12))
	if bi != 0 {
		O = 0
		goto k
	}
	ah = Fn1423(m, b)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if ah != 0 {
		O = ah
		goto k
	}
	Fn2571(m)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	Fn2573(m, 526095, 379, 70342)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	ai = 0
	Fn2574(m, 4, 524291, ai, ai)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	e = c
	f = h
	g = d
	goto b
k:
	bn = Fn4667(m, N, k, O, b)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn == 0 {
		e = c
		f = h
		g = d
		goto b
	}
	bp = *I(p.Add(a, v(u(l3))+92))
	aj = N
	ak = bp
	al = O
	goto h
j:
	if af != 0 {
		goto J
	}
	bR = Fn4668(m, aj, l, al, b)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR == 0 {
		e = c
		f = h
		g = d
		goto b
	}
J:
	if l4 != 5 {
		aw = l
		goto K
	}
	bT = *I(p.Add(a, v(u(l3))+20))
	bU = Fn1439(m, k, bT, l)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if bU == 0 {
		e = c
		f = h
		g = d
		goto b
	}
	if l == 0 {
		goto L
	}
	if k != 0 {
		goto M
	}
L:
	if l != 0 {
		goto N
	}
	ao = base.B2i32(k != 0)
O:
	Q = ao
l:
	if 0 < Q {
		goto P
	}
	av = l
Q:
	aw = av
K:
	if 0 <= c {
		goto R
	}
	ax = -1
S:
	e = c
	f = ax
	g = d
	goto b
c:
	n = Fn1365(m)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if n != 0 {
		goto T
	}
	Fn2571(m)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	Fn2573(m, 526095, 392, 70342)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	am = 0
	Fn2574(m, 4, 524291, am, am)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	e = c
	f = h
	g = d
	goto b
T:
	w = *I(p.Add(a, v(u(l3))+28))
	if w != 0 {
		goto U
	}
	Fn2571(m)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	Fn2573(m, 526095, 396, 70342)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	an = 0
	Fn2574(m, 4, 179, an, an)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	Fn1363(m, n)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	e = c
	f = h
	g = d
	goto b
U:
	b6 = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = b6
	b7 = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8))) = b7
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4)))
	*I(p.Add(a, v(u(n))+16)) = 4 | bI&1 | bJ&-4 | 2
	bK = *I(p.Add(a, v(u(l3))+20))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 96, 4)))
	bM = *I(p.Add(a, v(u(l3))+12))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 24, 4)))
	bO = m.T0[bN].(func(*base.Module, i, i, i, i, i, i) i)(m, l, k, n, bK, b, bL)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	Fn1363(m, n)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bO == 0 {
		e = c
		f = h
		g = d
		goto b
	}
	goto j
M:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	if P != 0 {
		goto V
	}
	x = 1
W:
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	if P != bW {
		A = x
		goto d
	}
	y = *I(p.Add(a, v(u(l))+4))
	ap = *I(p.Add(a, v(u(k))+4))
	if ap < y {
		A = x
		goto d
	}
	if P != 0 {
		goto X
	}
	aq = -1
Y:
	if y < ap {
		goto m
	}
	z = y<<2 + -4
	ar = y + 1
Z:
	as = ar + -1
	if 1 <= as {
		goto aa
	}
	Q = 0
	goto l
N:
	ao = -1
	goto O
V:
	x = -1
	goto W
d:
	Q = A
	goto l
X:
	aq = 1
	goto Y
m:
	A = aq
	goto d
aa:
	bX = *I(p.Add(a, u(l)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(bX+z)), 0, 4)))
	bY = *I(p.Add(a, u(k)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(bY+z)), 0, 4)))
	if u(au) < u(at) {
		A = x
		goto d
	}
	if u(au) <= u(at) {
		z = z + -4
		ar = as
		goto Z
	}
	goto m
P:
	av = k
	goto Q
R:
	bZ = Fn1378(m, aw, l2, c, 0, 1)
	a = m.M
	ax = bZ
	goto S
g:
	goto q
p:
	b0 = *I(p.Add(a, v(u(b))+24))
	az = b0 + -1
	*I(p.Add(a, v(u(b))+24)) = az
	b1 = *I(p.Add(a, v(u(b))+20))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b1+az<<2)), 0, 4)))
	aA = *I(p.Add(a, v(u(b))+32))
	if u(aA) <= u(R) {
		goto n
	}
	aB = *I(p.Add(a, v(u(b))+12))
	aC = R - aA
	*I(p.Add(a, v(u(b))+12)) = aB + aC
	S = aC
	T = (aB + -1) & 15
ab:
	if S == 0 {
		goto n
	}
	if T != 0 {
		goto ac
	}
	b2 = *I(p.Add(a, v(u(b))+4))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 320, 4)))
	*I(p.Add(a, v(u(b))+4)) = b3
	aD = 15
ad:
	S = S + 1
	T = aD
	goto ab
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = 0
	*I(p.Add(a, v(u(b))+32)) = R
	goto g
ac:
	aD = T + -1
	goto ad
}
func Fn4721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var n, ag, e, ah, ai, aj, ak, al, L, am, k, b, an, f, ao, ap i
	var aq, o, ar, as, at, q, au, r, s, N, O, P, Q, R, S, av i
	var aw, t, ax, ay, az, aA, aB, w, aC, x, y, T, U, V, W, X i
	var Y, aD, aE, z, aF, Z, g, aG, aH, A, aI, C, h, aJ, aK, D i
	var aL, E, F, G, aa, ab, ac, ad, ae, H, aM, aN, K, aO, l, c i
	var d, aP, aQ, aR, af i
	var aS, aT j
	n = 0
	ag = m.G0
	e = ag - 16
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = n
	*I(p.Add(a, v(u(e))+8)) = n
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 20, 4)))
	ai = Fn1358(m, ah)
	a = m.M
	aj = base.I32_div_s(ai+7, i(8))
	if l6 == aj {
		goto m
	}
	Fn2571(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn2573(m, 525281, 353, 26437)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	L = 0
	Fn2574(m, 4, 119, L, L)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	af = n
n:
	m.G0 = e + 16
	return af
m:
	k = 0
	b = Fn3730(m, l6, 525281, 358)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if b == 0 {
		l = k
		goto d
	}
	f = Fn4594(m, l6, l5, b, l7, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if f < 1 {
		l = k
		goto d
	}
	if l0 != 114 {
		goto o
	}
	if f == 36 {
		goto p
	}
	Fn2571(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn2573(m, 525281, 376, 26437)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	o = 0
	Fn2574(m, 4, 104, o, o)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	c = o
	d = 0
b:
	aP = *I(p.Add(a, v(u(e))+8))
	Fn3736(m, aP, c, 525281, 455)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Fn3736(m, b, l6, 525281, 456)
	a = m.M
	aR = m.ExcPending
	if aR == 0 {
		af = d
		goto n
	}
a:
	return 0
d:
	c = 0
	d = l
	goto b
e:
	l = 1
	goto d
o:
	if l0 != 95 {
		goto f
	}
	if f != 18 {
		goto f
	}
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if ay != 4 {
		goto f
	}
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	if az != 16 {
		goto f
	}
	if l3 == 0 {
		goto q
	}
	aS = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = aS
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(b+10)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 8))) = aT
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = 16
	goto e
p:
	if l3 != 0 {
		base.MemoryCopy(m, l3, b, i(36))
		*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = 36
		goto e
	}
	if l2 == 36 {
		goto r
	}
	Fn2571(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn2573(m, 525281, 385, 26437)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	q = 0
	Fn2574(m, 4, 131, q, q)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	c = q
	d = 0
	goto b
r:
	r = b
	s = l1
	N = 36
s:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if O != P {
		goto t
	}
	Q = 1
	R = N + -1
	if R != 0 {
		r = r + Q
		s = s + Q
		N = R
		goto s
	}
	S = 0
u:
	if S == 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn2573(m, 525281, 390, 26437)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	t = 0
	Fn2574(m, 4, 104, t, t)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	c = t
	d = 0
	goto b
t:
	S = O - P
	goto u
f:
	if l3 == 0 {
		C = l1
		h = l2
		goto g
	}
	switch l0 + -1094 {
	case 0, 2:
		goto h
	case 1, 3:
		goto i
	case 4:
		goto j
	case 5:
		goto k
	default:
	}
	switch l0 + -672 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto h
	default:
	}
	Z = 16
	if l0 == 4 {
		g = Z
		goto c
	}
	if l0 == 257 {
		g = Z
		goto c
	}
	if l0 != 64 {
		l = k
		goto d
	}
	g = 20
c:
	if u(g) <= u(f) {
		goto v
	}
	Fn2571(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn2573(m, 525281, 429, 26437)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	A = 0
	Fn2574(m, 4, 143, A, A)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	c = A
	d = 0
	goto b
q:
	if l2 == 16 {
		goto w
	}
	Fn2571(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn2573(m, 525281, 405, 26437)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	w = 0
	Fn2574(m, 4, 131, w, w)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	c = w
	d = 0
	goto b
w:
	x = l1
	y = b + 2
	T = 16
x:
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if U != V {
		goto y
	}
	W = 1
	X = T + -1
	if X != 0 {
		x = x + W
		y = y + W
		T = X
		goto x
	}
	Y = 0
z:
	if Y == 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn2573(m, 525281, 410, 26437)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	z = 0
	Fn2574(m, 4, 104, z, z)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	c = z
	d = 0
	goto b
y:
	Y = U - V
	goto z
g:
	aJ = Fn4720(m, e+8, e+12, l0, C, h)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	D = *I(p.Add(a, v(u(e))+12))
	if aJ == 0 {
		c = D
		d = k
		goto b
	}
	if D != f {
		goto A
	}
	aL = *I(p.Add(a, v(u(e))+8))
	E = 0
	if f == E {
		H = E
		goto l
	}
	F = aL
	G = b
	aa = f
B:
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	if ab != ac {
		goto C
	}
	ad = 1
	ae = aa + -1
	if ae != 0 {
		F = F + ad
		G = G + ad
		aa = ae
		goto B
	}
	H = E
l:
	if H == 0 {
		goto D
	}
A:
	Fn2571(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn2573(m, 525281, 441, 26437)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	K = 0
	Fn2574(m, 4, 104, K, K)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	c = D
	d = K
	goto b
k:
	g = 64
	goto c
j:
	g = 48
	goto c
i:
	g = 32
	goto c
h:
	g = 28
	goto c
v:
	C = b + f - g
	h = g
	goto g
D:
	if l3 == 0 {
		goto E
	}
	if h == 0 {
		goto F
	}
	base.MemoryCopy(m, l3, C, h)
F:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = h
E:
	c = f
	d = 1
	goto b
C:
	H = ab - ac
	goto l
}
func Fn5611(m *base.Module, l0 int32) int32 {
	a := m.M
	var aw, q, ax, ay, U, az, V, j, aA, W, X, f, A, Y, aB, Z i
	var C, D, aC, aD, aE, d, aF, r, aG, aH, aI, aJ, aK, aL, E, aM i
	var aN, F, aa, c, aO, aP, aQ, G, aR, aS, ab, aT, aU, aV, J, aW i
	var g, K, ac, aX, ad, L, k, aY, aZ, l, s, ae, a0, af, t, n i
	var ag, a1, ah, ai, a2, o, w, h, x, a3, aj, a4, ak, al, am, an i
	var N, ao, a5, ap, O, aq, ar, as, at, a6, au, P, a7, Q, a8, a9 i
	var ba, bb, bc, bd, be, bf, bg, R, bh, bi, bj, T, bk, e, y, z i
	var bl, bm, av i
	_ = a9
	aw = m.G0
	q = aw - 16
	m.G0 = q
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn3734(m, ax, 529626, 319)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+12)) = 0
	U = *I(p.Add(a, u(l0)))
	if U != 0 {
		goto h
	}
	V = -1
i:
	if V != 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = 0
	av = 1
k:
	m.G0 = q + 16
	return av
a:
	return 0
j:
	j = Fn4780(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if j == 0 {
		goto l
	}
	W = 0
	X = W
	f = W
	A = -1
m:
	Y = *I(p.Add(a, u(l0)))
	if Y != 0 {
		goto n
	}
	Z = -1
o:
	if Z <= f {
		goto p
	}
	C = *I(p.Add(a, u(l0)))
	D = 0
	if C == D {
		d = D
		goto c
	}
	if f < 0 {
		d = D
		goto c
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if aC <= f {
		d = 0
		goto c
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD+f<<2)), 0, 4)))
	d = aE
c:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if aF == A {
		F = X
		aa = A
		goto e
	}
	r = Fn4780(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if r == 0 {
		goto f
	}
	aH = Fn4792(m, j, r)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		goto q
	}
	Fn4778(m, r)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn2571(m)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn2573(m, 529626, 339, 262161)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	E = 0
	Fn2574(m, 11, 524303, E, E)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	e = E
b:
	y = 0
	z = e
d:
	Fn5598(m, z)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Fn4796(m, j, 1669)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	av = y
	goto k
h:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	V = az
	goto i
f:
	e = 0
	goto b
l:
	Fn2571(m)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	Fn2573(m, 529626, 328, 262161)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	T = 0
	Fn2574(m, 11, 524303, T, T)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	e = T
	goto b
r:
	Fn2571(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	Fn2573(m, 529626, 357, 262161)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	R = 0
	Fn2574(m, 11, 524303, R, R)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	y = R
	z = c
	goto d
g:
	bd = Fn4792(m, F, c)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd != 0 {
		X = F
		f = f + 1
		A = aa
		goto m
	}
	goto r
s:
	bb = Fn1067(m, g, K)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb == 0 {
		e = c
		goto b
	}
	goto g
p:
	au = 0
	P = Fn5616(m, j, au)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if P < 0 {
		e = au
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = P
	Q = Fn3730(m, P, 529626, 369)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4))) = Q
	if Q == 0 {
		goto f
	}
	*I(p.Add(a, v(u(l0))+12)) = Q
	a9 = Fn5616(m, j, q+12)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	y = 1
	z = 0
	goto d
n:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	Z = aB
	goto o
e:
	c = Fn5597(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if c != 0 {
		goto t
	}
	Fn2571(m)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Fn2573(m, 529626, 346, 262161)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	G = 0
	Fn2574(m, 11, 524301, G, G)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	e = G
	goto b
q:
	aN = *I(p.Add(a, v(u(d))+8))
	F = r
	aa = aN
	goto e
t:
	aS = *I(p.Add(a, u(d)))
	ab = Fn4166(m, aS)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = ab
	if ab != 0 {
		goto u
	}
	Fn2571(m)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Fn2573(m, 529626, 351, 262161)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	J = 0
	Fn2574(m, 11, 524296, J, J)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	y = J
	z = c
	goto d
u:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	K = *I(p.Add(a, v(u(d))+4))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	if 30 < u(ac) {
		ad = 0
		goto v
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(ac<<2)), 9375856, 4)))
	ad = aX
v:
	if ad&10582 == 0 {
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = 12
	L = g + 8
	k = Fn4280(m, L, K)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*I(p.Add(a, u(g))) = k
	if k == -1 {
		e = c
		goto b
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	l = aZ
	s = k
w:
	if s < 1 {
		t = k >> 31 & k
		goto x
	}
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if 127 < u(ae) {
		af = 0
		goto y
	}
	a0 = i(*H(p.Add(a, base.MemoryEA(m, v(u(ae<<1)), 9500240, 2))))
	af = base.B2i32(8&a0 != 0)
y:
	if af != 0 {
		goto z
	}
	t = s
x:
	n = t
A:
	if n < 1 {
		ai = t >> 31 & t
		goto B
	}
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+n+-1)), 0, 1))))
	if 127 < u(ag) {
		ah = 0
		goto C
	}
	a1 = i(*H(p.Add(a, base.MemoryEA(m, v(u(ag<<1)), 9500240, 2))))
	ah = base.B2i32(8&a1 != 0)
C:
	if ah != 0 {
		goto D
	}
	ai = n
B:
	a2 = *I(p.Add(a, u(L)))
	o = l
	w = 0
	h = a2
E:
	if ai <= w {
		goto F
	}
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if -1 < x {
		goto G
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(x)
H:
	ar = 1
	as = o + ar
	at = w + ar
I:
	o = as
	w = at
	h = h + 1
	goto E
z:
	l = l + 1
	s = s + -1
	goto w
D:
	n = n + -1
	goto A
F:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	*I(p.Add(a, u(g))) = h - a6
	goto g
G:
	if 127 < u(x) {
		aj = 0
		goto J
	}
	a3 = i(*H(p.Add(a, base.MemoryEA(m, v(u(x<<1)), 9500240, 2))))
	aj = base.B2i32(8&a3 != 0)
J:
	if aj == 0 {
		goto K
	}
	a4 = 32
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(a4)
	ak = o
	al = w
L:
	am = 1
	an = al + am
	N = ak + am
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	if 127 < u(ao) {
		ap = 0
		goto M
	}
	a5 = i(*H(p.Add(a, base.MemoryEA(m, v(u(ao<<1)), 9500240, 2))))
	ap = base.B2i32(8&a5 != 0)
M:
	if ap != 0 {
		ak = N
		al = an
		goto L
	}
	as = N
	at = an
	goto I
K:
	O = i(*B(p.Add(a, u(o))))
	if u(O+-65) < 26 {
		goto N
	}
	aq = O
O:
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(aq)
	goto H
N:
	aq = O ^ 32
	goto O
}
func Fn7910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, C, d, am, an, ao, ap, D, e, aq, bk, ar, as, at, au i
	var E, F, av, G, H, I, aw, ax, K, f, ay, bl, az, aA, aB, aC i
	var aD, L, z, bm, aE, aF, aG, aH, N, O, aI, P, Q, R, aJ, aK i
	var S, g, aL, bn, aM, aN, aO, aP, T, aQ, aR, k, U, V, aS, aT i
	var aU, aV, A, aW, aX, bo, aY, aZ, c, W, B, a0, a1, a2, X, Y i
	var a3, Z, aa, ab, a4, a5, a6 i
	var bp, l, n, a7, ac, ad, a8, ae, bq, o, q, a9, af, r, ba, h j
	var s, bb, ag, bc, ah, br, t, w, bd, ai, be, bs, x, y, bf, bg j
	var bt, bh, aj, bi, ak, bj j
	_, _, _, _, _ = bk, bl, bm, bn, bo
	if l0 == l1 {
		a6 = l2
		goto d
	}
	al = l1 - l0
	b = al >> 3
	if b < 2 {
		goto e
	}
	C = i(u(b+-2) >> 1)
	d = C
f:
	if u(C) < u(d) {
		goto c
	}
	am = 3
	an = l0 + d<<(uint(am)%32)
	ao = 1
	ap = d << (uint(ao) % 32)
	D = ap | ao
	e = l0 + D<<(uint(am)%32)
	aq = ap + 2
	if aq < b {
		goto g
	}
	bp = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	at = e
	au = D
	ac = bp
h:
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8)))
	if v(ac) < v(ad) {
		goto c
	}
	F = at
	G = an
	I = au
	ae = ac
	E = F
	av = G
	H = I
	a8 = ae
i:
	*J(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 8))) = a8
	if C < H {
		goto j
	}
	aw = 1
	ax = H << (uint(aw) % 32)
	K = ax | aw
	f = l0 + K<<3
	ay = ax + 2
	if ay < b {
		goto k
	}
	bq = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	aB = f
	aC = K
	af = bq
l:
	if v(ad) <= v(af) {
		F = aB
		G = E
		I = aC
		ae = af
		E = F
		av = G
		H = I
		a8 = ae
		goto i
	}
j:
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = ad
c:
	if 0 < d {
		d = d + -1
		goto f
	}
e:
	if l1 == l2 {
		aQ = l1
		goto m
	}
	aD = l0 + 16
	L = l0 + 8
	z = l1
n:
	r = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	ba = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	if v(ba) <= v(r) {
		goto a
	}
	*J(p.Add(a, u(z))) = ba
	*J(p.Add(a, u(l0))) = r
	if b < 2 {
		goto a
	}
	h = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
	if al != 16 {
		goto o
	}
	aG = L
	aH = 1
	ag = h
p:
	if v(ag) < v(r) {
		goto a
	}
	O = aG
	P = l0
	R = aH
	ah = ag
	N = O
	aI = P
	Q = R
	bc = ah
q:
	*J(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 8))) = bc
	if i(u(b+-2)>>1) < Q {
		goto r
	}
	aJ = 1
	aK = Q << (uint(aJ) % 32)
	S = aK | aJ
	g = l0 + S<<3
	aL = aK + 2
	if aL < b {
		goto s
	}
	br = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	aO = g
	aP = S
	ai = br
t:
	if v(r) <= v(ai) {
		O = aO
		P = N
		R = aP
		ah = ai
		N = O
		aI = P
		Q = R
		bc = ah
		goto q
	}
r:
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = r
a:
	T = z + 8
	if T != l2 {
		z = T
		goto n
	}
	aQ = T
m:
	if b < 2 {
		goto u
	}
	aR = l1
	k = b
v:
	be = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	U = l0
	V = 0
w:
	aS = 1
	aT = V << (uint(aS) % 32)
	aU = aT | aS
	aV = U + V<<3
	A = aV + 8
	aW = aT + 2
	if aW < k {
		goto x
	}
	bs = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	c = A
	W = aU
	bg = bs
y:
	*J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8))) = bg
	if W <= i(u(k+-2)>>1) {
		U = c
		V = W
		goto w
	}
	B = aR + -8
	if c != B {
		goto z
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = be
b:
	if 2 < k {
		aR = B
		k = k + -1
		goto v
	}
u:
	a6 = aQ
d:
	return a6
g:
	l = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	n = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	bk = base.B2i32(v(l) < v(n))
	if v(l) < v(n) {
		goto A
	}
	ar = e
B:
	if v(l) < v(n) {
		goto C
	}
	as = D
D:
	if v(n) < v(l) {
		goto E
	}
	a7 = n
F:
	at = ar
	au = as
	ac = a7
	goto h
A:
	ar = e + 8
	goto B
C:
	as = aq
	goto D
E:
	a7 = l
	goto F
k:
	o = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	q = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	bl = base.B2i32(v(o) < v(q))
	if v(o) < v(q) {
		goto G
	}
	az = f
H:
	if v(o) < v(q) {
		goto I
	}
	aA = K
J:
	if v(q) < v(o) {
		goto K
	}
	a9 = q
L:
	aB = az
	aC = aA
	af = a9
	goto l
G:
	az = f + 8
	goto H
I:
	aA = ay
	goto J
K:
	a9 = o
	goto L
o:
	s = *J(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 8)))
	bm = base.B2i32(v(h) < v(s))
	if v(h) < v(s) {
		goto M
	}
	aE = 1
N:
	if v(h) < v(s) {
		goto O
	}
	aF = L
P:
	if v(s) < v(h) {
		goto Q
	}
	bb = s
R:
	aG = aF
	aH = aE
	ag = bb
	goto p
M:
	aE = 2
	goto N
O:
	aF = aD
	goto P
Q:
	bb = h
	goto R
s:
	t = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	w = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	bn = base.B2i32(v(t) < v(w))
	if v(t) < v(w) {
		goto S
	}
	aM = g
T:
	if v(t) < v(w) {
		goto U
	}
	aN = S
V:
	if v(w) < v(t) {
		goto W
	}
	bd = w
X:
	aO = aM
	aP = aN
	ai = bd
	goto t
S:
	aM = g + 8
	goto T
U:
	aN = aL
	goto V
W:
	bd = t
	goto X
x:
	x = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	aX = aV + 16
	y = *J(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 8)))
	bo = base.B2i32(v(x) < v(y))
	if v(x) < v(y) {
		goto Y
	}
	aY = aU
Z:
	if v(x) < v(y) {
		goto aa
	}
	aZ = A
ab:
	if v(y) < v(x) {
		goto ac
	}
	bf = y
ad:
	c = aZ
	W = aY
	bg = bf
	goto y
Y:
	aY = aW
	goto Z
aa:
	aZ = aX
	goto ab
ac:
	bf = x
	goto ad
z:
	bt = *J(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = bt
	*J(p.Add(a, u(B))) = be
	a0 = (c - l0 + 8) >> 3
	if a0 < 2 {
		goto b
	}
	a1 = i(u(a0+-2) >> 1)
	a2 = l0 + a1<<3
	bh = *J(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 8)))
	aj = *J(p.Add(a, u(c)))
	if v(aj) <= v(bh) {
		goto b
	}
	Y = a2
	Z = c
	ab = a1
	ak = bh
	X = Y
	a3 = Z
	aa = ab
	bi = ak
ae:
	*J(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 8))) = bi
	if aa == 0 {
		goto af
	}
	a4 = i(u(aa+-1) >> 1)
	a5 = l0 + a4<<3
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 8)))
	if v(bj) < v(aj) {
		Y = a5
		Z = X
		ab = a4
		ak = bj
		X = Y
		a3 = Z
		aa = ab
		bi = ak
		goto ae
	}
af:
	*J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8))) = aj
	goto b
}
func Fn8758(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aT, aU, K, L, h, N, O, P, Q, k, l, aV, R, S, T, U i
	var aW, n, V, d, W, X, Y, Z, o, q, aX, aY, aa, ab, aZ, ac i
	var e, a0, ad, ae, af, ag, ah, r, s, a1, ai, aj, ak, al, a2, a3 i
	var a4, am, t, an, ao, ap, aq, w, x, a5, ar, as, at, au, a6, a7 i
	var c, a8, av, aw, ax, ay, az, aA, y, z, a9, ba, aB, aC, bb, aD i
	var aE, f, aF, aG, aH, aI, A, C, bc, bd, aJ, aK, be, bf, aL, aM i
	var g, aN, aO, aP, aQ, D, E, bg, bh, aR, aS, bi, bj i
	var F, G, H j
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(aT) < 4 {
		goto e
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	K = 1
	*I(p.Add(a, v(u(l1))+20)) = aU + K
	L = *I(p.Add(a, u(l1)))
	h = *I(p.Add(a, v(u(l1))+4))
	N = h + K
	O = *I(p.Add(a, v(u(l1))+8))
	if u(N) <= u(O) {
		S = L
		T = h
		U = N
		goto f
	}
	P = O << 1
	Q = h + 993
	if u(Q) < u(P) {
		goto g
	}
	k = Q
h:
	*I(p.Add(a, v(u(l1))+8)) = k
	l = Fn9061(m, L, k)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = l
	if l == 0 {
		goto b
	}
	R = *I(p.Add(a, v(u(l1))+4))
	S = l
	T = R
	U = R + 1
f:
	*I(p.Add(a, v(u(l1))+4)) = U
	aW = 40
	*B(p.Add(a, base.MemoryEA(m, v(u(S+T)), 0, 1))) = b(aW)
	n = *I(p.Add(a, v(u(l1))+4))
	F = *J(p.Add(a, v(u(l0))+8))
	if v(F) < 4294967296 {
		e = n
		goto i
	}
	V = *I(p.Add(a, u(l1)))
	d = base.I32_wrap_i64(j(v(F) >> 32))
	W = n + d
	X = *I(p.Add(a, v(u(l1))+8))
	if u(W) <= u(X) {
		aa = n
		ab = V
		goto j
	}
	Y = X << 1
	Z = W + 992
	if u(Z) < u(Y) {
		goto k
	}
	o = Z
l:
	*I(p.Add(a, v(u(l1))+8)) = o
	q = Fn9061(m, V, o)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = q
	if q == 0 {
		goto b
	}
	aY = *I(p.Add(a, v(u(l1))+4))
	aa = aY
	ab = q
j:
	if d == 0 {
		goto m
	}
	base.MemoryCopy(m, ab+aa, base.I32_wrap_i64(F), d)
m:
	aZ = *I(p.Add(a, v(u(l1))+4))
	ac = aZ + d
	*I(p.Add(a, v(u(l1))+4)) = ac
	e = ac
i:
	a0 = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+20)) = a0 + -1
	ad = *I(p.Add(a, u(l1)))
	ae = e + 1
	af = *I(p.Add(a, v(u(l1))+8))
	if u(ae) <= u(af) {
		aj = e
		ak = ad
		al = ae
		goto n
	}
	ag = af << 1
	ah = e + 993
	if u(ah) < u(ag) {
		goto o
	}
	r = ah
p:
	*I(p.Add(a, v(u(l1))+8)) = r
	s = Fn9061(m, ad, r)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = s
	if s == 0 {
		goto b
	}
	ai = *I(p.Add(a, v(u(l1))+4))
	aj = ai
	ak = s
	al = ai + 1
n:
	*I(p.Add(a, v(u(l1))+4)) = al
	a2 = 41
	*B(p.Add(a, base.MemoryEA(m, v(u(ak+aj)), 0, 1))) = b(a2)
e:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 1))))
	if a4 != 110 {
		goto q
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	an = t + 1
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(an) <= u(ao) {
		as = am
		at = t
		au = an
		goto r
	}
	ap = ao << 1
	aq = t + 993
	if u(aq) < u(ap) {
		goto s
	}
	w = aq
t:
	*I(p.Add(a, v(u(l1))+8)) = w
	x = Fn9061(m, am, w)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = x
	if x == 0 {
		goto b
	}
	ar = *I(p.Add(a, v(u(l1))+4))
	as = x
	at = ar
	au = ar + 1
r:
	*I(p.Add(a, v(u(l1))+4)) = au
	a6 = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(as+at)), 0, 1))) = b(a6)
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = a7 + -1
	if c == 0 {
		goto c
	}
	a8 = *I(p.Add(a, v(u(l0))+16))
	av = *I(p.Add(a, u(l1)))
	aw = *I(p.Add(a, v(u(l1))+4))
	ax = aw + c
	ay = *I(p.Add(a, v(u(l1))+8))
	if u(ax) <= u(ay) {
		aB = av
		aC = aw
		goto u
	}
	az = ay << 1
	aA = ax + 992
	if u(aA) < u(az) {
		goto v
	}
	y = aA
w:
	*I(p.Add(a, v(u(l1))+8)) = y
	z = Fn9061(m, av, y)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = z
	if z == 0 {
		goto b
	}
	ba = *I(p.Add(a, v(u(l1))+4))
	aB = z
	aC = ba
u:
	if c == 0 {
		goto x
	}
	base.MemoryCopy(m, aB+aC, a8+1, c)
x:
	bb = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = bb + c
c:
	bf = *I(p.Add(a, v(u(l0))+12))
	if 3 < u(bf) {
		goto d
	}
	H = *J(p.Add(a, v(u(l0))+8))
	if v(H) < 4294967296 {
		goto d
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = base.I32_wrap_i64(j(v(H) >> 32))
	aN = aM + g
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(aN) <= u(aO) {
		aR = aL
		aS = aM
		goto y
	}
	aP = aO << 1
	aQ = aN + 992
	if u(aQ) < u(aP) {
		goto z
	}
	D = aQ
A:
	*I(p.Add(a, v(u(l1))+8)) = D
	E = Fn9061(m, aL, D)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = E
	if E == 0 {
		goto b
	}
	bh = *I(p.Add(a, v(u(l1))+4))
	aR = E
	aS = bh
y:
	if g == 0 {
		goto B
	}
	base.MemoryCopy(m, aR+aS, base.I32_wrap_i64(H), g)
B:
	bi = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = bi + g
d:
	return
b:
	Fn9185(m)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	k = P
	goto h
a:
	return
k:
	o = Y
	goto l
o:
	r = ag
	goto p
q:
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	if v(G) < 4294967296 {
		goto c
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	f = base.I32_wrap_i64(j(v(G) >> 32))
	aF = aE + f
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(aF) <= u(aG) {
		aJ = aD
		aK = aE
		goto C
	}
	aH = aG << 1
	aI = aF + 992
	if u(aI) < u(aH) {
		goto D
	}
	A = aI
E:
	*I(p.Add(a, v(u(l1))+8)) = A
	C = Fn9061(m, aD, A)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = C
	if C == 0 {
		goto b
	}
	bd = *I(p.Add(a, v(u(l1))+4))
	aJ = C
	aK = bd
C:
	if f == 0 {
		goto F
	}
	base.MemoryCopy(m, aJ+aK, base.I32_wrap_i64(G), f)
F:
	be = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = be + f
	goto c
s:
	w = ap
	goto t
v:
	y = az
	goto w
D:
	A = aH
	goto E
z:
	D = aP
	goto A
}
func Fn12199(m *base.Module, l0 int32) int64 {
	a := m.M
	var aT, c, aU, ak, f, aV, y, al, aW, aX, aY, aZ, a0, a1, a2, a3 i
	var a4, z, a5, am, T, a6, A, an, a7, a8, a9, ba, bb, bc, bd, be i
	var bf, C, bg, bh, bi, bj, bk, bl, bm, bn, bo, ao, bp, bq, br, bs i
	var bt, bu, bv, D, ap, bw, aq, bx, by, bz, bA, bB, bC, ar, bD, E i
	var as, bE, at, bF, bG, F, bH, bI, bJ, bK, bL, G, au, bM, av, bN i
	var bO, q, bP, bQ, bR, bS, bT, bU, bV, H, K, bW, bX, bY, aw, ax i
	var ay, r, s, az, aA, V, bZ, k, b0, L, g, W, X, b1, l, b2 i
	var N, Y, h, Z, n, aB, b3, aa, o, aC, b4, O, ab, b5, aD, aE i
	var t, aF, w, aG, P, Q, R, x, b6, aH, aI, b7, ac, aJ, b8, aK i
	var aL, aM, b9, ca, aN, cb, cc, cd, ce, cf, cg, ch, S, aO, ci, aP i
	var cj, ck, cl, cm, cn, co, aQ, cp i
	var ad, ae, aR, cq, cr, af, ag, cs, aS, ah, ai, aj, e j
	var ct, cu d
	aT = m.G0
	c = aT - 112
	m.G0 = c
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 4)))
	switch aU {
	case 0:
		goto m
	default:
	case 2:
		goto n
	case 4:
		goto o
	}
	ca = *I(p.Add(a, v(u(l0))+116))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 0, 4)))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(cb)), 128, 4)))
	ct = m.T0[cc].(func(*base.Module, i) d)(m, aN)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto b
	}
	ai = 0
	ce = *I(p.Add(a, v(u(l0))+116))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 0, 4)))
	cg = i(*B(p.Add(a, base.MemoryEA(m, v(u(cf)), 106, 1))))
	if cg != 0 {
		e = ai
		goto a
	}
	ch = *I(p.Add(a, v(u(l0))+128))
	if u(ch) < 2 {
		e = ai
		goto a
	}
	S = 4
	aO = 1
	aj = 1
p:
	ci = *I(p.Add(a, v(u(l0))+116))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(ci+S)), 0, 4)))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(cj)), 128, 4)))
	cu = m.T0[ck].(func(*base.Module, i) d)(m, aP)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto b
	}
	if base.F64_ne(ct, cu) != 0 {
		goto d
	}
	cm = *I(p.Add(a, v(u(l0))+116))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(cm+S)), 0, 4)))
	co = i(*B(p.Add(a, base.MemoryEA(m, v(u(cn)), 106, 1))))
	if co == 1 {
		goto d
	}
	e = aj
a:
	m.G0 = c + 112
	return e
o:
	E = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = E
	as = 9
	*I(p.Add(a, v(u(c))+64)) = as
	*B(p.Add(a, v(u(c))+68)) = b(E)
	aS = 1
	*J(p.Add(a, v(u(c))+56)) = aS
	*I(p.Add(a, v(u(c))+72)) = c + 76
	*I(p.Add(a, v(u(c))+20)) = E
	*I(p.Add(a, v(u(c))+16)) = c + 20
	*I(p.Add(a, v(u(c))+8)) = as
	*B(p.Add(a, v(u(c))+12)) = b(E)
	*J(p.Add(a, u(c))) = aS
	bE = *I(p.Add(a, v(u(l0))+116))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 0, 4)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 152, 4)))
	F = m.T0[bG].(func(*base.Module, i, i) i)(m, at, c)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto b
	}
	bI = *I(p.Add(a, v(u(l0))+116))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 4)))
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(bJ)), 106, 1))))
	if bK != 0 {
		e = 0
		goto a
	}
	bL = *I(p.Add(a, v(u(l0))+128))
	if u(bL) < 2 {
		goto q
	}
	G = 4
	au = 1
	ah = 1
r:
	bM = *I(p.Add(a, v(u(l0))+116))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(bM+G)), 0, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 152, 4)))
	q = m.T0[bO].(func(*base.Module, i, i) i)(m, av, c+56)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto b
	}
	bQ = *I(p.Add(a, v(u(l0))+116))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bQ+G)), 0, 4)))
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(bR)), 106, 1))))
	if bS != 0 {
		goto e
	}
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 1))))
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 12, 1))))
	if bT != bU {
		goto e
	}
	bV = *I(p.Add(a, v(u(F))+4))
	H = 8
	K = 9
	bW = base.I32_div_s(bV+H, K)
	bX = *I(p.Add(a, v(u(q))+4))
	bY = base.I32_div_s(bX+H, K)
	aw = *I(p.Add(a, u(F)))
	ax = base.I32_div_s(aw+H, K)
	ay = 2
	r = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	az = *I(p.Add(a, u(q)))
	aA = base.I32_div_s(az+H, K)
	V = s + aA<<(uint(ay)%32)
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if bZ != 0 {
		g = s
		W = aA
		goto s
	}
	if az < 1 {
		L = s
		goto f
	}
	k = s + 4
t:
	if u(V) <= u(k) {
		L = k
		goto f
	}
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if b0 == 0 {
		k = k + 4
		goto t
	}
	L = k
f:
	g = L
	W = (V - L) >> 2
s:
	X = r + ax<<(uint(ay)%32)
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if b1 != 0 {
		Y = ax
		h = r
		goto u
	}
	if aw < 1 {
		N = r
		goto g
	}
	l = r + 4
v:
	if u(X) <= u(l) {
		N = l
		goto g
	}
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if b2 == 0 {
		l = l + 4
		goto v
	}
	N = l
g:
	Y = (X - N) >> 2
	h = N
u:
	if Y <= W {
		goto w
	}
	ac = 1
h:
	aJ = ac
x:
	b8 = i(*B(p.Add(a, v(u(q))+12)))
	if b8 == aJ {
		goto y
	}
	aK = -1
z:
	aL = aK
A:
	if aL == 0 {
		e = ah
		goto a
	}
e:
	aM = au + 1
	b9 = *I(p.Add(a, v(u(l0))+128))
	if u(aM) < u(b9) {
		G = G + 4
		au = aM
		ah = ah + 1
		goto r
	}
q:
	e = 0
	goto a
n:
	bo = *I(p.Add(a, v(u(l0))+116))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 132, 4)))
	cr = m.T0[bq].(func(*base.Module, i) j)(m, ao)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	af = 0
	bs = *I(p.Add(a, v(u(l0))+116))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 0, 4)))
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(bt)), 106, 1))))
	if bu != 0 {
		e = af
		goto a
	}
	bv = *I(p.Add(a, v(u(l0))+128))
	if u(bv) < 2 {
		e = af
		goto a
	}
	D = 4
	ap = 1
	ag = 1
B:
	bw = *I(p.Add(a, v(u(l0))+116))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(bw+D)), 0, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 132, 4)))
	cs = m.T0[by].(func(*base.Module, i) j)(m, aq)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	if cr != cs {
		goto i
	}
	bA = *I(p.Add(a, v(u(l0))+116))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(bA+D)), 0, 4)))
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(bB)), 106, 1))))
	if bC == 1 {
		goto i
	}
	e = ag
	goto a
m:
	ak = l0 + 160
	f = *I(p.Add(a, v(u(l0))+44))
	aV = *I(p.Add(a, v(u(l0))+116))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 44, 4)))
	if f == al {
		goto C
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 16, 4)))
	aY = Fn9471(m, aW, aX)
	a = m.M
	if aY != 0 {
		goto D
	}
C:
	aZ = *I(p.Add(a, u(y)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 144, 4)))
	a1 = m.T0[a0].(func(*base.Module, i, i) i)(m, y, ak)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	z = a1
E:
	ad = 0
	if z == 0 {
		e = ad
		goto a
	}
	a5 = *I(p.Add(a, v(u(l0))+128))
	if u(a5) < 2 {
		e = ad
		goto a
	}
	am = l0 + 180
	T = 4
	ae = 1
F:
	a6 = *I(p.Add(a, v(u(l0))+116))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(a6+T)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 44, 4)))
	if f == an {
		goto G
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 16, 4)))
	a9 = Fn9471(m, a7, a8)
	a = m.M
	if a9 != 0 {
		goto H
	}
G:
	ba = *I(p.Add(a, u(A)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 144, 4)))
	bc = m.T0[bb].(func(*base.Module, i, i) i)(m, A, am)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	C = bc
I:
	if C == 0 {
		goto j
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 112, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 12, 4)))
	bm = m.T0[bl].(func(*base.Module, i, i, i, i, i) i)(m, f, bg, bh, bi, bj)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	if bm != 0 {
		goto j
	}
	e = ae
	goto a
D:
	a3 = Fn11996(m, f, y, ak)
	a = m.M
	a4 = m.ExcPending
	if a4 == 0 {
		z = a3
		goto E
	}
b:
	return 0
H:
	be = Fn11996(m, f, A, am)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	C = be
	goto I
j:
	aR = ae + 1
	cq = j(*U(p.Add(a, v(u(l0))+128)))
	if v(aR) < v(cq) {
		T = T + 4
		ae = aR
		goto F
	}
	e = ad
	goto a
i:
	ar = ap + 1
	bD = *I(p.Add(a, v(u(l0))+128))
	if u(ar) < u(bD) {
		D = D + 4
		ap = ar
		ag = ag + 1
		goto B
	}
	e = af
	goto a
w:
	if Y != W {
		goto k
	}
	Z = bY<<2 + -4
J:
	n = V + Z
	aB = base.B2i32(u(n) < u(g))
	if u(n) < u(g) {
		goto K
	}
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if b3 == 0 {
		Z = Z + -4
		goto J
	}
K:
	aa = bW<<2 + -4
L:
	o = X + aa
	aC = base.B2i32(u(o) < u(h))
	if u(o) < u(h) {
		goto M
	}
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if b4 == 0 {
		aa = aa + -4
		goto L
	}
M:
	if u(g) <= u(n) {
		goto N
	}
	P = g
	Q = h
	R = aB
	x = aC
c:
	if R != 0 {
		goto O
	}
	if x != 0 {
		goto k
	}
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	aH = P
	aI = b6
P:
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	ac = base.B2i32(b7 < aI)
	goto h
k:
	aJ = 0
	goto x
O:
	if x != 0 {
		goto Q
	}
	ac = 1
	goto h
N:
	if u(o) < u(h) {
		P = g
		Q = h
		R = aB
		x = aC
		goto c
	}
	O = g
	ab = h
R:
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	if b5 != aD {
		aH = O
		aI = aD
		goto P
	}
	aE = 4
	t = ab + aE
	aF = base.B2i32(u(o) < u(t))
	w = O + aE
	aG = base.B2i32(u(n) < u(w))
	if u(n) < u(w) {
		P = w
		Q = t
		R = aG
		x = aF
		goto c
	}
	if u(t) <= u(o) {
		O = w
		ab = t
		goto R
	}
	P = w
	Q = t
	R = aG
	x = aF
	goto c
Q:
	aL = 0
	goto A
y:
	aK = 1
	goto z
l:
	e = ai
	goto a
d:
	aQ = aO + 1
	cp = *I(p.Add(a, v(u(l0))+128))
	if u(aQ) < u(cp) {
		S = S + 4
		aO = aQ
		aj = aj + 1
		goto p
	}
	goto l
	goto l
}
func Fn15189(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var O, c, P, g, Q, R, T, U, V, W, X, Y, Z, aa, ab, ac i
	var ad, ae, af, ag, y, l, ah, r, s, z, o, A, ai, C, n, D i
	var aj, t, ak, al, am, an, E, d, ao, ap, aq, ar, as, at, au, av i
	var F, aw, ax, ay, G, az, aA, q, aB, aC, e, aD, H, aE, aF, aG i
	var aH, aI, aJ, aK, aL, aM, aN, aO, w, aP, aQ, aR, aS, aT, K, aU i
	var aV, aW, aX, L, aY, N, aZ, a0, a1, f, a2, a3, a4, a5, a6, h i
	var a7, a8, a9, ba, x i
	var bb, bc, bd, be, bf j
	_ = ad
	O = m.G0
	c = O - 96
	m.G0 = c
	P = i(*B(p.Add(a, base.MemoryEA(m, 0, 17822428, 1))))
	if P != 1 {
		x = 2147483647
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4260, 4)))
	Q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 1))) = b(Q)
	*I(p.Add(a, v(u(c))+88)) = 1
	*I(p.Add(a, v(u(c))+84)) = l0
	R = Fn15792(m, c+84, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if R == 0 {
		h = -2147483648
		goto b
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 840, 4)))
	V = *I(p.Add(a, v(u(g))+836))
	if U == V {
		goto d
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if W != 0 {
		goto d
	}
	*I(p.Add(a, v(u(c))+56)) = l2
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	Y = Fn9478(m, l2)
	a = m.M
	*I(p.Add(a, v(u(c))+48)) = l3
	*I(p.Add(a, v(u(c))+60)) = Y
	Z = Fn9478(m, l3)
	a = m.M
	*I(p.Add(a, v(u(c))+52)) = Z
	bb = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, v(u(c))+8)) = bb
	bc = *J(p.Add(a, v(u(c))+48))
	*J(p.Add(a, u(c))) = bc
	Fn15654(m, c+64, g, c+8, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *I(p.Add(a, v(u(c))+64))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+32)) = 0
	ac = Fn9478(m, l4)
	a = m.M
	ad = Fn7953(m, c+32, l4, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto e
	}
	af = *I(p.Add(a, v(u(c))+32))
	ag = i(*S(p.Add(a, v(u(c))+43)))
	if ag < 0 {
		goto h
	}
	y = c + 32
i:
	l = Fn9646(m, c+20, y)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto e
	}
	r = c + 72
	s = c + 76
	z = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if z == 0 {
		goto f
	}
	o = z
	A = s
j:
	ai = Fn15126(m, o+16, l)
	a = m.M
	C = base.I32_extend8_s(ai)
	if C < 0 {
		goto k
	}
	n = o
l:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(u(C)>>29)&4)), 0, 4)))
	if D != 0 {
		o = D
		A = n
		goto j
	}
	if n == s {
		goto f
	}
	aj = Fn15126(m, l, n+16)
	a = m.M
	if -1 < base.I32_extend8_s(aj) {
		t = n
		goto m
	}
f:
	t = s
m:
	aV = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aV {
		goto n
	}
	aW = *I(p.Add(a, u(l)))
	aX = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, aW, aX&2147483647)
	a = m.M
n:
	L = ab | X
	if t == c+76 {
		N = L
		goto o
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 28, 4)))
	N = aY | L
o:
	aZ = i(*S(p.Add(a, v(u(c))+43)))
	if -1 < aZ {
		goto p
	}
	a0 = *I(p.Add(a, v(u(c))+32))
	a1 = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, a0, a1&2147483647)
	a = m.M
p:
	f = *I(p.Add(a, v(u(c))+76))
	if f == 0 {
		goto q
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn15122(m, r, a2)
	a = m.M
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	Fn15122(m, r, a3)
	a = m.M
	a4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 27, 1))))
	if -1 < a4 {
		goto r
	}
	a5 = *I(p.Add(a, v(u(f))+16))
	a6 = *I(p.Add(a, v(u(f))+24))
	Fn9018(m, a5, a6&2147483647)
	a = m.M
r:
	Fn9018(m, f, 32)
	a = m.M
q:
	h = N
b:
	a7 = i(*B(p.Add(a, v(u(c))+92)))
	if a7 != 1 {
		x = h
		goto c
	}
	*I(p.Add(a, v(u(c))+64)) = 9969724
	a8 = *I(p.Add(a, v(u(c))+84))
	Fn15035(m, a8+776, c+64)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto s
	}
	x = h
c:
	m.G0 = c + 96
	return x
t:
	if H != 0 {
		goto u
	}
	w = 0
v:
	aP = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aP {
		goto w
	}
	aQ = *I(p.Add(a, u(e)))
	aR = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, aQ, aR&2147483647)
	a = m.M
w:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 36, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	K = aS | aT
	if w == 0 {
		h = K
		goto b
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	h = aU | K
	goto b
a:
	aJ = i(m.ExcTag)
	bf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 1))))
	if aK != 1 {
		goto x
	}
	*I(p.Add(a, v(u(c))+32)) = 9969724
	aL = *I(p.Add(a, v(u(c))+84))
	Fn15035(m, aL+776, c+32)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto y
	}
x:
	{
		m.ExcTag = u(aJ)
		m.ExcVals[0] = v(bf)
		m.ExcPending = 1
	}
g:
	return 0
d:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	au = *I(p.Add(a, k[0]))
	if at != au {
		goto z
	}
	av = *I(p.Add(a, u(l1)))
	q = av
A:
	if q != 0 {
		goto B
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	h = aB
	goto b
e:
	ak = i(m.ExcTag)
	bd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < al {
		goto C
	}
	am = *I(p.Add(a, v(u(c))+32))
	an = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, am, an&2147483647)
	a = m.M
C:
	E = c + 72
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	if d == 0 {
		goto D
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn15122(m, E, ao)
	a = m.M
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn15122(m, E, ap)
	a = m.M
	aq = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 27, 1))))
	if -1 < aq {
		goto E
	}
	ar = *I(p.Add(a, v(u(d))+16))
	as = *I(p.Add(a, v(u(d))+24))
	Fn9018(m, ar, as&2147483647)
	a = m.M
E:
	Fn9018(m, d, 32)
	a = m.M
D:
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(bd)
		m.ExcPending = 1
	}
	goto a
h:
	y = af
	goto i
k:
	n = A
	goto l
z:
	F = 0
	aw = *I(p.Add(a, k[1]))
	ax = *I(p.Add(a, v(u(g))+20))
	ay = *I(p.Add(a, v(u(g))+40))
	G = Fn15137(m, aw, ax, ay, l2, g+100, l3, F, F)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = G
	aA = *I(p.Add(a, k[0]))
	*I(p.Add(a, v(u(l1))+4)) = aA
	q = G
	goto A
B:
	aC = Fn9478(m, l4)
	a = m.M
	e = Fn9782(m, c+64, l4, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	H = Fn15161(m, q+60, e)
	a = m.M
	aE = m.ExcPending
	if aE == 0 {
		goto t
	}
	aF = i(m.ExcTag)
	be = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aG = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aG {
		goto F
	}
	aH = *I(p.Add(a, u(e)))
	aI = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, aH, aI&2147483647)
	a = m.M
F:
	{
		m.ExcTag = u(aF)
		m.ExcVals[0] = v(be)
		m.ExcPending = 1
	}
	goto a
y:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 20, 4)))
	w = aO
	goto v
s:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn17264(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, b, g, F, G, H, h, k, K, L, N, O, P, Q, R, T i
	var U, V, W, X, Y, l, Z, aa, ab, ac, e, n, ad, ae, af, f i
	var o, ag, q, ah, ai, aj, ak, al, am, an, ao, ap, r, aq, ar, as i
	var at, au, av, s, aw, ax, ay, az, aA, aB, aC, aD, t, aE, aF, w i
	var x, aG, aH, c, aI, aJ, aK, aL, aM, aN, y, aO, aP, aQ, z, aR i
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, A i
	var a7, a8, a9 i
	var ba, C, d, bb, bc, D, bd, be, bf, bg j
	_, _, _, _, _, _, _ = G, O, R, al, ao, aX, a0
	E = m.G0
	b = E - 32
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if g == 0 {
		goto d
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if F != 1 {
		goto d
	}
	G = Fn20670(m, l2, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
d:
	ba = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
	if ba == 0 {
		goto e
	}
	h = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = h
	C = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = C
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if k == h {
		goto f
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if K == 0 {
		goto f
	}
	Fn20658(m, b+16, l1, 0, 112032, 128)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
f:
	d = C
n:
	bb = *J(p.Add(a, v(u(l0))+48))
	if j(v(bb)>>(uint(d)%64))&1 == 0 {
		goto g
	}
	N = i(*B(p.Add(a, v(u(b))+16)))
	if N&1 == 0 {
		goto g
	}
	O = Fn20667(m, b+16, 0, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto o
	}
g:
	D = d + 1
	if D != 61 {
		d = D
		goto n
	}
	U = i(*B(p.Add(a, v(u(b))+16)))
	if U&1 == 0 {
		goto e
	}
	V = *I(p.Add(a, v(u(b))+20))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	X = i(*B(p.Add(a, v(u(b))+18)))
	Y = i(*B(p.Add(a, v(u(b))+17)))
	if Y != 0 {
		goto p
	}
	l = 2
q:
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 10214465, 1))))
	Fn20663(m, V, W, X, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto r
	}
e:
	ac = *I(p.Add(a, v(u(l0))+36))
	if ac == 0 {
		goto h
	}
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if n == e {
		goto i
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if ad == 0 {
		goto i
	}
	Fn20658(m, b+16, l1, 0, 131001, 128)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *I(p.Add(a, v(u(l0))+36))
	if af == 0 {
		goto s
	}
i:
	f = e
	o = 0
t:
	ag = *I(p.Add(a, v(u(l0))+32))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(ag+f)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 184, 4)))
	aj = m.T0[ai].(func(*base.Module, i) i)(m, q)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto j
	}
	al = Fn17265(m, b+16, aj)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto j
	}
	r = o + 1
	aq = *I(p.Add(a, v(u(l0))+36))
	if u(r) < u(aq) {
		f = f + 4
		o = r
		goto t
	}
s:
	ar = i(*B(p.Add(a, v(u(b))+16)))
	if ar&1 == 0 {
		goto h
	}
	as = *I(p.Add(a, v(u(b))+20))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	au = i(*B(p.Add(a, v(u(b))+18)))
	av = i(*B(p.Add(a, v(u(b))+17)))
	if av != 0 {
		goto u
	}
	s = 2
v:
	aw = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 10214465, 1))))
	Fn20663(m, as, at, au, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto w
	}
h:
	az = *I(p.Add(a, v(u(l0))+12))
	if az == 0 {
		goto b
	}
	be = *J(p.Add(a, v(u(l0))+16))
	if be != -1 {
		goto b
	}
	aA = *I(p.Add(a, v(u(l0))+4))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 156, 4)))
	if aB == 0 {
		goto b
	}
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if aC != 1 {
		goto b
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	t = 0
	Fn20661(m, aD, 129452, 369366, 4, t, t)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
b:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if aF == 0 {
		goto k
	}
	w = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = 0
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if x == w {
		goto l
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if aG == 0 {
		goto l
	}
	Fn20658(m, b+16, l1, 0, 152438, 128)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
l:
	c = 0
x:
	aI = *I(p.Add(a, v(u(l0))+72))
	if u(c) < u(aI) {
		goto y
	}
	aJ = i(*B(p.Add(a, v(u(b))+16)))
	if aJ&1 == 0 {
		goto k
	}
	aK = *I(p.Add(a, v(u(b))+20))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	aM = i(*B(p.Add(a, v(u(b))+18)))
	aN = i(*B(p.Add(a, v(u(b))+17)))
	if aN != 0 {
		goto z
	}
	y = 2
A:
	aO = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 10214465, 1))))
	Fn20663(m, aK, aL, aM, aO)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto B
	}
k:
	m.G0 = b + 32
	return
a:
	return
o:
	Q = i(m.ExcTag)
	bc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	R = Fn10058(m, b+16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(bc)
		m.ExcPending = 1
	}
	goto a
r:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	l = 3
	goto q
j:
	an = i(m.ExcTag)
	bd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ao = Fn10058(m, b+16)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(bd)
		m.ExcPending = 1
	}
	goto a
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
u:
	s = 3
	goto v
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = 0
	*J(p.Add(a, u(b))) = 0
	z = *I(p.Add(a, u(l1)))
	if z == 0 {
		goto m
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if aR == 0 {
		goto m
	}
	Fn20658(m, b, l1, 1, 0, 128)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto c
	}
m:
	aT = *I(p.Add(a, v(u(l0))+68))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT+c<<2)), 0, 4)))
	Fn17264(m, aU, l1, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto C
	}
	a2 = i(*B(p.Add(a, u(b))))
	if a2&1 == 0 {
		goto D
	}
	a3 = *I(p.Add(a, v(u(b))+4))
	a4 = *I(p.Add(a, v(u(b))+8))
	a5 = i(*B(p.Add(a, v(u(b))+2)))
	a6 = i(*B(p.Add(a, v(u(b))+1)))
	if a6 != 0 {
		goto E
	}
	A = 2
F:
	a7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 10214465, 1))))
	Fn20663(m, a3, a4, a5, a7)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto G
	}
D:
	c = c + 1
	goto x
B:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	y = 3
	goto A
c:
	aZ = i(m.ExcTag)
	bg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a0 = Fn10058(m, b+16)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	{
		m.ExcTag = u(aZ)
		m.ExcVals[0] = v(bg)
		m.ExcPending = 1
	}
	goto a
C:
	aW = i(m.ExcTag)
	bf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aX = Fn10058(m, b)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto c
	}
	{
		m.ExcTag = u(aW)
		m.ExcVals[0] = v(bf)
		m.ExcPending = 1
	}
	goto c
G:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	A = 3
	goto F
}
func Fn18220(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var az, d, aA, Y, aB, aC, G, aD, c, aE, aF, Z, H, J, aG, aa i
	var K, ab, aH, aI, aJ, aK, ac, ad, h, L, j, aL, aM, ae, aN, af i
	var N, l, ag, ah, aO, O, w, aP, ai, aj, ak, n, g, P, aQ, al i
	var aR, aS, am, aT, Q, aU, aV, an, aW, aX, aY, ao, aZ, R, S, T i
	var ap, a0, a1, aq, a2, x, o, e, q, f, ar, as, a3, a4, a5, U i
	var y, r, z, V, A, a6, a7, at, a8, s, C, t, a9, ba, au, bb i
	var W, bc, bd, av, be, D, E, X, aw, bf, ax, bg, bh, bi, ay, bj i
	var F i
	az = m.G0
	d = az - 16
	m.G0 = d
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 144, 4)))
	G = m.T0[aC].(func(*base.Module, i, i) i)(m, Y, l1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+44))
	aE = *I(p.Add(a, v(u(l0))+116))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(aF)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(Z)
	if Z != 0 {
		F = 0
		goto b
	}
	H = l0 + 160
	J = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4)))
	aa = aG << 2
	if u(aa) < u(J) {
		goto k
	}
	K = aa
l:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4)))
	if u(K) < u(ab) {
		ac = J
		ad = ab
		goto m
	}
	aH = Fn28750(m, H, K)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		F = l1
		goto b
	}
	aJ = *I(p.Add(a, v(u(G))+4))
	aK = *I(p.Add(a, v(u(l0))+172))
	ac = aJ
	ad = aK
m:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	L = *I(p.Add(a, u(G)))
	j = L + ac
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 32, 4)))
	ae = m.T0[aM].(func(*base.Module, i, i, i, i) i)(m, c, d+12, L, j)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if ae < 1 {
		goto c
	}
	af = h + ad
	N = ae
	l = L
n:
	if N != 1 {
		goto f
	}
	ag = *I(p.Add(a, v(u(c))+36))
	if ag == 0 {
		goto f
	}
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag+ah)), 1, 1))))
	if aO&3 == 0 {
		goto o
	}
	O = base.I32_extend8_s(ah)
	if u(O+-97) < 26 {
		goto p
	}
	w = O
q:
	if u(w+-91) < 4294967270 {
		ai = 48
		goto r
	}
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+i(k[2]))), 0, 1))))
	ai = aP
r:
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(w)
	aj = 1
	S = l + aj
	T = h + aj
	ap = ai
s:
	a0 = *I(p.Add(a, v(u(c))+108))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 32, 4)))
	aq = m.T0[a1].(func(*base.Module, i, i, i, i) i)(m, c, d+12, S, j)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if aq < 1 {
		X = T
		aw = 1
		goto t
	}
	x = aq
	o = S
	e = T
	q = ap
	f = 1
g:
	if x != 1 {
		goto h
	}
	ar = *I(p.Add(a, v(u(c))+36))
	if ar == 0 {
		goto h
	}
	as = o + 1
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar+a3)), 1, 1))))
	if a4&3 != 0 {
		goto u
	}
	W = as
v:
	bc = *I(p.Add(a, v(u(c))+108))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 32, 4)))
	av = m.T0[bd].(func(*base.Module, i, i, i, i) i)(m, c, d+12, W, j)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if 1 <= av {
		x = av
		o = W
		goto g
	}
	D = e
	E = f
i:
	if 3 < u(E) {
		ay = D
		goto w
	}
	X = D
	aw = E
t:
	bf = *I(p.Add(a, v(u(c))+84))
	ax = bf * (4 - aw)
	bg = *I(p.Add(a, v(u(c))+108))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 72, 4)))
	m.T0[bh].(func(*base.Module, i, i, i, i))(m, c, X, ax, 48)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	ay = X + ax
w:
	bj = *I(p.Add(a, v(u(l0))+160))
	*I(p.Add(a, v(u(l0))+164)) = ay - bj
	F = H
b:
	m.G0 = d + 16
	return F
a:
	return 0
k:
	K = J
	goto l
c:
	aX = *I(p.Add(a, v(u(l0))+44))
	aY = i(*B(p.Add(a, v(u(l0))+40)))
	if aY != 1 {
		goto x
	}
	ao = 0
	*I(p.Add(a, v(u(l0))+36)) = ao
	*B(p.Add(a, v(u(l0))+40)) = b(ao)
	aZ = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, aZ)
	a = m.M
x:
	R = 0
	*B(p.Add(a, v(u(l0))+40)) = b(R)
	*I(p.Add(a, v(u(l0))+36)) = R
	*I(p.Add(a, v(u(l0))+28)) = R
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = aX
	F = l0 + 24
	goto b
j:
	aU = *I(p.Add(a, v(u(c))+108))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 32, 4)))
	an = m.T0[aV].(func(*base.Module, i, i, i, i) i)(m, c, d+12, Q, j)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if 1 <= an {
		N = an
		l = Q
		goto n
	}
	goto c
o:
	Q = l + 1
	goto j
f:
	ak = l + N
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if 191 < n {
		goto y
	}
	if 25 < u(n&-33+-65) {
		Q = ak
		goto j
	}
y:
	if u(n+-97) < 26 {
		goto z
	}
	g = n
A:
	*I(p.Add(a, v(u(d))+12)) = g
	if u(g+-97) < 26 {
		goto B
	}
	P = g
C:
	if u(P+-91) < 4294967270 {
		al = 48
		goto D
	}
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(P+i(k[2]))), 0, 1))))
	al = aQ
D:
	aR = *I(p.Add(a, v(u(c))+108))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 36, 4)))
	am = m.T0[aS].(func(*base.Module, i, i, i, i) i)(m, c, g, h, af)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if am <= 0 {
		goto c
	}
	S = ak
	T = h + am
	ap = al
	goto s
p:
	w = O + -32
	goto q
z:
	g = n + -32
	goto A
B:
	P = g + -32
	goto C
d:
	if u(r+-97) < 26 {
		goto E
	}
	V = r
F:
	if u(V+-91) < 4294967270 {
		s = e
		C = q
		t = f
		goto e
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(V+i(k[2]))), 0, 1))))
	if A == 48 {
		s = e
		C = q
		t = f
		goto e
	}
	if A == q&255 {
		s = e
		C = q
		t = f
		goto e
	}
	a6 = *I(p.Add(a, v(u(c))+108))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 36, 4)))
	at = m.T0[a7].(func(*base.Module, i, i, i, i) i)(m, c, base.I32_extend8_s(A), e, af)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if at < 1 {
		D = e
		E = f
		goto i
	}
	s = e + at
	C = A
	t = f + 1
e:
	a9 = *I(p.Add(a, v(u(c))+108))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 32, 4)))
	au = m.T0[ba].(func(*base.Module, i, i, i, i) i)(m, c, d+12, z, j)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if 0 < au {
		x = au
		o = z
		e = s
		q = C
		f = t
		goto g
	}
	D = s
	E = t
	goto i
h:
	U = o + x
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if 191 < y {
		r = y
		z = U
		goto d
	}
	if 25 < u(y&-33+-65) {
		W = U
		goto v
	}
	r = y
	z = U
	goto d
u:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	r = a5
	z = as
	goto d
E:
	V = r + -32
	goto F
}
func Fn19351(m *base.Module, l0 int32) int32 {
	a := m.M
	var ar, g, o, l, w, x, as, at, y, z, au, av, aw, ax, ay, az i
	var A, aA, aB, C, aC, aD, aE, aF, c, D, aG, q, E, F, G, aH i
	var aI, aJ, aK, d, h, H, r, K, aL, L, N, aM, O, aN, aO, P i
	var aP, aQ, aR, Q, R, S, aS, aT, T, U, V, aU, W, aV, aW, e i
	var k, X, s, Y, aX, Z, aa, aY, aZ, a0, a1, a2, a3, a4, ab, ac i
	var ad, a5, a6, ae, af, ag, a7, ah, a8, a9, ba, bb, bc, bd, t, ai i
	var be, f i
	var aj, n, ak, al, bf, am, an, ao, bg, ap, aq j
	ar = m.G0
	g = ar - 16
	m.G0 = g
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if l == -1 {
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 556, 4)))
	x = w + l<<3
	as = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if as == 0 {
		goto c
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 560, 4)))
	if at == l {
		goto c
	}
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	y = base.I32_wrap_i64(aj)
	if y == 0 {
		goto d
	}
	z = base.I32_wrap_i64(j(v(aj)>>30)) & -4
	if z == 0 {
		goto d
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	base.MemoryCopy(m, au, y, z)
d:
	*I(p.Add(a, v(u(o))+560)) = l
c:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 34, 1))))
	if av != 1 {
		goto n
	}
	aw = Fn19352(m, l0, 1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	f = aw
b:
	m.G0 = g + 16
	return f
n:
	ay = i(*B(p.Add(a, v(u(l0))+32)))
	if ay != 1 {
		goto e
	}
	az = i(*B(p.Add(a, v(u(l0))+33)))
	A = Fn19352(m, l0, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if A != -1 {
		f = A
		goto b
	}
e:
	aB = i(*B(p.Add(a, v(u(l0))+33)))
	if aB != 1 {
		goto o
	}
	C = 1
	aC = *I(p.Add(a, v(u(l0))+4))
	aD = *I(p.Add(a, v(u(l0))+16))
	aE = Fn19353(m, aC, aD, -1, -1, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		f = C
		goto b
	}
	c = *I(p.Add(a, v(u(l0))+16))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4)))
	if D == 0 {
		goto p
	}
	aG = *I(p.Add(a, v(u(c))+128))
	q = aG + 8
	E = D << 4
q:
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = -1
	F = E + -16
	if F != 0 {
		q = q + 16
		E = F
		goto q
	}
p:
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 256, 8))) = n
	*J(p.Add(a, v(u(c))+152)) = -1
	ak = 1
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 336, 8))) = ak
	*J(p.Add(a, v(u(c))+328)) = n
	*J(p.Add(a, v(u(c))+320)) = ak
	G = 0
	*B(p.Add(a, v(u(c))+288)) = b(G)
	*J(p.Add(a, v(u(c))+216)) = n
	*J(p.Add(a, v(u(c))+192)) = n
	aH = *I(p.Add(a, v(u(l0))+4))
	aI = *I(p.Add(a, v(u(l0))+12))
	aJ = Fn19354(m, aH, aI, G)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		f = C
		goto b
	}
	t = 0
r:
	*B(p.Add(a, v(u(l0))+33)) = b(t)
	ai = Fn19352(m, l0, t&1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	switch ai {
	case 0, 1:
		f = ai
		goto b
	default:
		goto e
	}
a:
	return 0
o:
	d = *I(p.Add(a, v(u(l0))+20))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 560, 4)))
	H = *I(p.Add(a, v(u(d))+556))
	r = *I(p.Add(a, v(u(l0))+24))
	K = H + r<<3
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if aL == 0 {
		goto f
	}
	if h == r {
		goto f
	}
	al = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
	L = base.I32_wrap_i64(al)
	if L == 0 {
		goto g
	}
	N = base.I32_wrap_i64(j(v(al)>>30)) & -4
	if N == 0 {
		goto g
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	base.MemoryCopy(m, aM, L, N)
g:
	*I(p.Add(a, v(u(d))+560)) = r
f:
	O = *I(p.Add(a, v(u(l0))+8))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 12, 4)))
	P = m.T0[aO].(func(*base.Module, i) i)(m, O)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto s
	}
	aT = *I(p.Add(a, v(u(d))+560))
	if aT == h {
		goto t
	}
	T = *I(p.Add(a, v(u(d))+556))
	an = *J(p.Add(a, base.MemoryEA(m, v(u(T+h<<3)), 0, 8)))
	U = base.I32_wrap_i64(an)
	if U == 0 {
		goto h
	}
	V = base.I32_wrap_i64(j(v(an)>>30)) & -4
	if V == 0 {
		goto h
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	base.MemoryCopy(m, aU, U, V)
h:
	*I(p.Add(a, v(u(d))+560)) = h
t:
	switch P + 1 {
	case 0:
		goto u
	default:
	case 2:
		f = P
		goto b
	}
	e = *I(p.Add(a, v(u(l0))+20))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 560, 4)))
	X = *I(p.Add(a, v(u(e))+556))
	s = *I(p.Add(a, v(u(l0))+24))
	Y = X + s<<3
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	if aX == 0 {
		goto i
	}
	if k == s {
		goto i
	}
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8)))
	Z = base.I32_wrap_i64(ao)
	if Z == 0 {
		goto j
	}
	aa = base.I32_wrap_i64(j(v(ao)>>30)) & -4
	if aa == 0 {
		goto j
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	base.MemoryCopy(m, aY, Z, aa)
j:
	*I(p.Add(a, v(u(e))+560)) = s
i:
	aZ = *I(p.Add(a, v(u(l0))+12))
	a0 = *I(p.Add(a, v(u(l0))+4))
	a1 = Fn25240(m, aZ, a0, 5)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto v
	}
	a6 = *I(p.Add(a, v(u(e))+560))
	if a6 == k {
		goto w
	}
	ae = *I(p.Add(a, v(u(e))+556))
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(ae+k<<3)), 0, 8)))
	af = base.I32_wrap_i64(aq)
	if af == 0 {
		goto k
	}
	ag = base.I32_wrap_i64(j(v(aq)>>30)) & -4
	if ag == 0 {
		goto k
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	base.MemoryCopy(m, a7, af, ag)
k:
	*I(p.Add(a, v(u(e))+560)) = k
w:
	ah = 1
	if a1 != 0 {
		f = ah
		goto b
	}
	a8 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 15, 1))) = b(a8)
	a9 = *I(p.Add(a, v(u(l0))+4))
	ba = *I(p.Add(a, v(u(l0))+12))
	bb = Fn19354(m, a9, ba, g+15)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb != 0 {
		f = ah
		goto b
	}
	bd = i(*B(p.Add(a, v(u(g))+15)))
	t = bd
	goto r
s:
	aQ = i(m.ExcTag)
	bf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 560, 4)))
	if aR == h {
		goto x
	}
	Q = *I(p.Add(a, v(u(d))+556))
	am = *J(p.Add(a, base.MemoryEA(m, v(u(Q+h<<3)), 0, 8)))
	R = base.I32_wrap_i64(am)
	if R == 0 {
		goto l
	}
	S = base.I32_wrap_i64(j(v(am)>>30)) & -4
	if S == 0 {
		goto l
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	base.MemoryCopy(m, aS, R, S)
l:
	*I(p.Add(a, v(u(d))+560)) = h
x:
	{
		m.ExcTag = u(aQ)
		m.ExcVals[0] = v(bf)
		m.ExcPending = 1
	}
	goto a
u:
	W = 1
	*B(p.Add(a, v(u(l0))+34)) = b(W)
	aV = Fn19352(m, l0, W)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	f = aV
	goto b
v:
	a3 = i(m.ExcTag)
	bg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 560, 4)))
	if a4 == k {
		goto y
	}
	ab = *I(p.Add(a, v(u(e))+556))
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(ab+k<<3)), 0, 8)))
	ac = base.I32_wrap_i64(ap)
	if ac == 0 {
		goto m
	}
	ad = base.I32_wrap_i64(j(v(ap)>>30)) & -4
	if ad == 0 {
		goto m
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	base.MemoryCopy(m, a5, ac, ad)
m:
	*I(p.Add(a, v(u(e))+560)) = k
y:
	{
		m.ExcTag = u(a3)
		m.ExcVals[0] = v(bg)
		m.ExcPending = 1
	}
	goto a
}
func Fn21419(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, c, t, w, g, R, T, V, W, x, y, X, Y, z, Z, aa i
	var ab, ac, ad, o, ae, af, ag, ah, ai, d, aj, A, ak, C, al, am i
	var an, ao, ap, aq, D, ar, as, q, at, au, h, av, aw, ax, ay, E i
	var az, aA, aB, l, r, n, F, s, aC, G, aD, H, K, aE, L, aF i
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, e, aU i
	var aV, aW, aX, aY, aZ, a0, a1, f, a2, N, a3, a4, O, a5, a6, a7 i
	var a8 i
	var a9, ba, P j
	_, _, _, _, _, _ = aO, aS, aV, aW, a4, a5
	Q = m.G0
	c = Q - 64
	m.G0 = c
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1072, 4)))
	if t != 0 {
		goto i
	}
	w = 9359917
j:
	g = Fn9646(m, c+52, w)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto k
	}
	T = Fn15645(m, l1+3384, 2147482623, g)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto d
	}
	if T != 2147482623 {
		goto e
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4208, 4)))
	x = 2147482623
	if W&x != x {
		goto e
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4260, 4)))
	X = Fn9471(m, l1+3484, y+100)
	a = m.M
	if X != 0 {
		goto e
	}
	Y = 0
	z = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 112, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 32, 4)))
	ab = m.T0[aa].(func(*base.Module, i, i, i) i)(m, z, l1+3948, y+564)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto d
	}
	if ab == 0 {
		o = Y
		goto l
	}
e:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4260, 4)))
	o = ad + 100
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 0
	*I(p.Add(a, v(u(c))+40)) = 10230912
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	*I(p.Add(a, v(u(c))+44)) = ae
	af = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(6288), 4)))))
	if af != 0 {
		goto m
	}
	ag = 0
	ah = *I(p.Add(a, base.MemoryEA(m, 0, 17901396, 4)))
	Fn20562(m, c+36, ah, c+40)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		e = ag
		goto a
	}
	d = *I(p.Add(a, v(u(c))+36))
	if d != 0 {
		goto n
	}
m:
	aj = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, u(c))) = aj
	A = 0
	Fn52178(m, 1094, A, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		e = A
		goto a
	}
o:
	*I(p.Add(a, v(u(c))+40)) = 10230912
	O = *I(p.Add(a, v(u(c))+48))
	if O == 0 {
		goto p
	}
	a5 = Fn9550(m, O+3268)
	a = m.M
p:
	a6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < a6 {
		goto q
	}
	a7 = *I(p.Add(a, u(g)))
	a8 = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, a7, a8&2147483647)
	a = m.M
q:
	m.G0 = c + 64
	return 0
b:
	a4 = Fn9550(m, d+3128)
	a = m.M
	goto o
f:
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 6056, 8))) = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 72, 4)))
	if u(a2+-3) < 2 {
		goto b
	}
	P = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 608, 8))) = P
	N = 0
	*I(p.Add(a, v(u(f))+588)) = N
	*B(p.Add(a, v(u(f))+76)) = b(N)
	*I(p.Add(a, v(u(f))+72)) = 1
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 628, 4)))
	*I(p.Add(a, v(u(f))+624)) = a3
	*J(p.Add(a, base.MemoryEA(m, v(u(f+616)), 0, 8))) = P
	goto b
d:
	aY = i(m.ExcTag)
	ba = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aZ {
		goto r
	}
	a0 = *I(p.Add(a, u(g)))
	a1 = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, a0, a1&2147483647)
	a = m.M
r:
	{
		m.ExcTag = u(aY)
		m.ExcVals[0] = v(ba)
		m.ExcPending = 1
	}
k:
	return 0
i:
	w = t
	goto j
a:
	aU = i(m.ExcTag)
	a9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if e == 0 {
		goto s
	}
	aV = Fn9550(m, e+3128)
	a = m.M
s:
	aW = Fn21420(m, c+40)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto d
	}
	{
		m.ExcTag = u(aU)
		m.ExcVals[0] = v(a9)
		m.ExcPending = 1
	}
	goto d
n:
	C = Fn24176(m, d)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		e = d
		goto a
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 84, 4)))
	ao = m.T0[an].(func(*base.Module, i) i)(m, C)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		e = d
		goto a
	}
	if ao == 0 {
		goto f
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 6224, 4)))
	if aq != 0 {
		goto f
	}
	D = *I(p.Add(a, v(u(d))+v(k[3])))
	if D == 160 {
		goto f
	}
	ar = i(*B(p.Add(a, v(u(d))+v(k[4]))))
	if ar != 0 {
		goto c
	}
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(D<<2)), 17905329, 1))))
	if as&16 == 0 {
		goto c
	}
	q = *I(p.Add(a, v(u(d))+v(k[5])))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 1168, 4)))
	if at != 0 {
		goto c
	}
	au = *I(p.Add(a, v(u(q))+1084))
	if au != 0 {
		goto c
	}
	h = *I(p.Add(a, v(u(q))+932))
	if h == 0 {
		goto t
	}
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 9, 1))))
	if av != 1 {
		goto c
	}
t:
	if o == 0 {
		goto g
	}
	aw = *I(p.Add(a, v(u(d))+v(k[6])))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	ay = Fn9471(m, ax, o)
	a = m.M
	if ay == 0 {
		goto g
	}
	E = *I(p.Add(a, v(u(l1))+v(k[6])))
	az = *I(p.Add(a, v(u(l1))+1756))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 52, 4)))
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6322, 1))))
	if aB != 0 {
		goto u
	}
	l = 1002
v:
	r = 0
	n = -40
w:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(k[7]))), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(k[8]))), 0, 4)))
	if l < s {
		goto h
	}
	if F+s <= l {
		goto h
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 4, 4)))
	G = 2
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC+(l-s)<<(uint(G)%32)+r<<(uint(G)%32))), 0, 4)))
	K = aD
x:
	*I(p.Add(a, v(u(c))+24)) = K
	*I(p.Add(a, v(u(c))+20)) = E + 564
	*I(p.Add(a, v(u(c))+16)) = E + 100
	Fn52178(m, 1045, 0, c+16)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		e = d
		goto a
	}
	goto b
g:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 24, 4)))
	aI = m.T0[aH].(func(*base.Module, i) i)(m, h)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		e = d
		goto a
	}
	if aI == 0 {
		goto y
	}
	aK = *I(p.Add(a, v(u(d))+v(k[9])))
	aL = *I(p.Add(a, v(u(d))+v(k[5])))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 64, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 12, 4)))
	aO = Fn21407(m, l1, d, aK, aN)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		e = d
		goto a
	}
	goto b
c:
	L = 0
	Fn52178(m, 3012, L, L)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		e = d
		goto a
	}
	goto b
u:
	l = 1003
	goto v
z:
	K = 433701
	goto x
h:
	H = n + 4
	if H != 0 {
		r = F + r
		n = H
		goto w
	}
	goto z
y:
	aQ = *I(p.Add(a, v(u(d))+v(k[5])))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 64, 4)))
	aS = Fn21416(m, l1, d, aR)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		e = d
		goto a
	}
	goto b
	goto b
}
func Fn21933(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ac, c, ad, ae, af, n, ag, ah, ai, aj, y, ak, al, am, an, z i
	var ao, ap, aq, A, ar, as, at, au, av, aw, C, ax, ay, o, q, e i
	var D, r, az, E, aA, F, G, aB, aC, aD, aE, aF, H, aG, aH, aI i
	var aJ, K, aK, aL, aM, aN, aO, aP, aQ, aR, L, aS, aT, s, t, f i
	var N, w, aU, O, aV, P, Q, aW, aX, aY, aZ, a0, R, a1, S, g i
	var a2, T, U, h, a3, x, a4, a5, a6, d, V, a7, W, X, a8, a9 i
	var ba, bb, Y, bc, bd, Z, be, l i
	var aa, bf, ab, bg, bh j
	_, _, _, _, _, _ = ar, at, av, aK, aO, aQ
	ac = m.G0
	c = ac - 496
	m.G0 = c
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if ad == 0 {
		goto d
	}
	aa = *J(p.Add(a, v(u(l0))+28))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8))) = aa
	*J(p.Add(a, v(u(c))+32)) = aa
	Fn22977(m, c+88, c+32)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+76)) = 9916788
	*I(p.Add(a, v(u(c))+72)) = 12058
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	n = 0
	ag = Fn22968(m, c+88, af, c+64, 1, n, n, n)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto i
	}
	an = *I(p.Add(a, v(u(c))+76))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 4, 4)))
	if z == 0 {
		goto j
	}
	ao = *I(p.Add(a, v(u(c))+64))
	m.T0[z].(func(*base.Module, i))(m, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto k
	}
j:
	if ag == 0 {
		goto l
	}
	A = 0
	*B(p.Add(a, v(u(c))+60)) = b(A)
	*I(p.Add(a, v(u(c))+56)) = A
	*I(p.Add(a, v(u(c))+52)) = 15060140
	*J(p.Add(a, v(u(c))+44)) = 0
	ar = Fn28764(m, c+44, 1498852, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	ab = *J(p.Add(a, v(u(l0))+28))
	at = Fn28764(m, c+44, base.I32_wrap_i64(ab), base.I32_wrap_i64(j(v(ab)>>32)))
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	av = Fn28764(m, c+44, 1498852, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	C = *I(p.Add(a, v(u(l1))+4))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 1756, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 52, 4)))
	o = 3128
	q = 0
	e = -40
m:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[7]))), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[8]))), 0, 4)))
	if o < r {
		goto f
	}
	if D+r <= o {
		goto f
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 4, 4)))
	E = 2
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az+(o-r)<<(uint(E)%32)+q<<(uint(E)%32))), 0, 4)))
	G = aA
n:
	aB = Fn11009(m, c+44)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+4)) = 832673
	*I(p.Add(a, u(c))) = aB
	Fn25222(m, C, 1, 3128, G, c)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	bd = i(*B(p.Add(a, v(u(c))+60)))
	if bd != 1 {
		goto d
	}
	Z = 0
	*I(p.Add(a, v(u(c))+56)) = Z
	*B(p.Add(a, v(u(c))+60)) = b(Z)
	be = *I(p.Add(a, v(u(c))+44))
	Fn9058(m, be)
	a = m.M
d:
	l = 0
e:
	m.G0 = c + 496
	return l
a:
	return 0
i:
	ai = i(m.ExcTag)
	bf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	if y == 0 {
		goto o
	}
	ak = *I(p.Add(a, v(u(c))+64))
	m.T0[y].(func(*base.Module, i))(m, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto p
	}
o:
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(bf)
		m.ExcPending = 1
	}
	goto a
p:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4)))
	if aH != 0 {
		goto q
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aI)), 29, 1))))
	if aJ&128 != 0 {
		goto r
	}
q:
	K = 0
	*B(p.Add(a, v(u(c))+60)) = b(K)
	*I(p.Add(a, v(u(c))+56)) = K
	*I(p.Add(a, v(u(c))+52)) = 15060140
	*J(p.Add(a, v(u(c))+44)) = 0
	aK = Fn28764(m, c+44, 1498852, 1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto c
	}
	aM = *I(p.Add(a, v(u(l0))+28))
	aN = *I(p.Add(a, v(u(l0))+32))
	aO = Fn28764(m, c+44, aM, aN)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto c
	}
	aQ = Fn28764(m, c+44, 1498852, 1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto c
	}
	L = *I(p.Add(a, v(u(l1))+4))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 1756, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 52, 4)))
	s = 3637
	t = 0
	f = -40
s:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[7]))), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[8]))), 0, 4)))
	if s < w {
		goto g
	}
	if N+w <= s {
		goto g
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 4, 4)))
	O = 2
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU+(s-w)<<(uint(O)%32)+t<<(uint(O)%32))), 0, 4)))
	Q = aV
t:
	aW = Fn11009(m, c+44)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+16)) = aW
	Fn25222(m, L, 1, 3637, Q, c+16)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto c
	}
	bb = i(*B(p.Add(a, v(u(c))+60)))
	if bb != 1 {
		goto d
	}
	Y = 0
	*I(p.Add(a, v(u(c))+56)) = Y
	*B(p.Add(a, v(u(c))+60)) = b(Y)
	bc = *I(p.Add(a, v(u(c))+44))
	Fn9058(m, bc)
	a = m.M
	goto d
b:
	aE = i(m.ExcTag)
	bg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 1))))
	if aF != 1 {
		goto u
	}
	H = 0
	*I(p.Add(a, v(u(c))+56)) = H
	*B(p.Add(a, v(u(c))+60)) = b(H)
	aG = *I(p.Add(a, v(u(c))+44))
	Fn9058(m, aG)
	a = m.M
u:
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(bg)
		m.ExcPending = 1
	}
	goto a
v:
	G = 433701
	goto n
f:
	F = e + 4
	if F != 0 {
		q = D + q
		e = F
		goto m
	}
	goto v
r:
	S = 1
	g = Fn21925(m, l1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if g == 0 {
		l = S
		goto e
	}
	T = *I(p.Add(a, v(u(l1))+4))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 60, 4)))
	if U != 0 {
		W = U
		X = T
		goto h
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	x = *I(p.Add(a, v(u(h))+4))
	if u(a3-x) < 16 {
		goto w
	}
	*I(p.Add(a, v(u(h))+4)) = x + 16
	d = x
x:
	if d != 0 {
		goto y
	}
	*I(p.Add(a, v(u(g))+60)) = 0
	l = S
	goto e
c:
	aZ = i(m.ExcTag)
	bh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 1))))
	if a0 != 1 {
		goto z
	}
	R = 0
	*I(p.Add(a, v(u(c))+56)) = R
	*B(p.Add(a, v(u(c))+60)) = b(R)
	a1 = *I(p.Add(a, v(u(c))+44))
	Fn9058(m, a1)
	a = m.M
z:
	{
		m.ExcTag = u(aZ)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
	goto a
A:
	Q = 433701
	goto t
g:
	P = f + 4
	if P != 0 {
		t = N + t
		f = P
		goto s
	}
	goto A
h:
	a8 = *I(p.Add(a, v(u(l0))+36))
	a9 = Fn20618(m, W, X, c+88, a8)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	l = a9
	goto e
w:
	a4 = Fn52150(m, h, 16)
	a = m.M
	a5 = m.ExcPending
	if a5 == 0 {
		d = a4
		goto x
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
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 0
	*J(p.Add(a, v(u(d))+4)) = 0
	*I(p.Add(a, v(u(g))+60)) = d
	V = *I(p.Add(a, v(u(l1))+4))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 12, 4)))
	*I(p.Add(a, u(d))) = a7
	W = d
	X = V
	goto h
}
func Fn22034(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var X, f, b, Y, Z, n, aa, o, q, h, ab, ac, r, ad, s, t i
	var ae, w, af, x, ag, ah, d, ai, aj, ak, y, z, al, A, am, an i
	var c, ao, ap, aq, ar, as, at, B, C, au, av, aw, ax, D, ay, az i
	var aA, aB, E, F, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN i
	var aO, aP, G, k, H, aQ, aR, aS, aT, K, L, N, e, O, l, aU i
	var aV, aW, aX, aY, aZ, P, Q, a0, a1, a2, a3, a4, a5, R, S, a6 i
	var a7, a8, a9, ba, bb, T, U, bc, g, V i
	var bd, W j
	_, _ = az, aS
	X = m.G0
	f = X - 32
	m.G0 = f
	b = l0
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l1
	Y = *I(p.Add(a, u(b)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	n = m.T0[Z].(func(*base.Module, i) i)(m, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if n == 1 {
		goto g
	}
	if 2 < u(n+-2) {
		g = b
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if o == q {
		g = b
		goto b
	}
	h = o
h:
	ab = *I(p.Add(a, v(u(b))+32))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	r = 2
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ab+ac<<(uint(r)%32)+i(u(h)>>6)&67108860)), 0, 4)))
	s = ad + h&255<<(uint(r)%32)
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	w = Fn22034(m, t, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4))) = ae
	*I(p.Add(a, u(s))) = w
	x = h + 1
	if q != x {
		h = x
		goto h
	}
	g = b
b:
	m.G0 = f + 32
	return g
i:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 4)))
	if aw != 0 {
		goto c
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 352, 4)))
	if ax != 0 {
		goto c
	}
	D = 140
	bd = *J(p.Add(a, base.MemoryEA(m, v(u(d+D)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+D)), 0, 8))) = bd
	V = 148
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(d+V)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+V)), 0, 4))) = ay
	az = Fn22035(m, c, d)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *I(p.Add(a, v(u(d))+64))
	if aB == 14814388 {
		goto j
	}
	E = *I(p.Add(a, v(u(d))+68))
	F = *I(p.Add(a, v(u(c))+64))
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = F
	if F != 14814388 {
		goto k
	}
	*I(p.Add(a, v(u(c))+68)) = E
k:
	aC = *I(p.Add(a, v(u(d))+64))
	*I(p.Add(a, v(u(c))+64)) = aC
	aD = *I(p.Add(a, v(u(c))+72))
	aE = *I(p.Add(a, v(u(d))+72))
	*I(p.Add(a, v(u(c))+72)) = aD + aE
j:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 404, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 404, 4)))
	*I(p.Add(a, v(u(c))+404)) = aF + aG
	aH = *I(p.Add(a, v(u(c))+400))
	aI = *I(p.Add(a, v(u(d))+400))
	*I(p.Add(a, v(u(c))+400)) = aH + aI
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 424, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 424, 4)))
	*I(p.Add(a, v(u(c))+424)) = aJ + aK
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 428, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 428, 4)))
	*I(p.Add(a, v(u(c))+428)) = aL + aM
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 432, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 432, 4)))
	*I(p.Add(a, v(u(c))+432)) = aN + aO
	aP = *I(p.Add(a, v(u(d))+140))
	if aP == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4))) = c + 256
	G = *I(p.Add(a, v(u(d))+144))
	if G == 0 {
		goto d
	}
	k = G
l:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	W = 4294967648
	*J(p.Add(a, v(u(f))+20)) = W
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 300, 4)))
	*J(p.Add(a, v(u(f))+8)) = W
	aS = m.T0[aR].(func(*base.Module, i, i, i, i) i)(m, H, f+8, 2, f+28)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	K = *I(p.Add(a, u(k)))
	if K != 0 {
		k = K
		goto l
	}
d:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 528, 4)))
	if L == 0 {
		goto m
	}
	N = c + 528
	e = L
n:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	*I(p.Add(a, u(e))) = l
	aU = *I(p.Add(a, v(u(d))+236))
	if l == 0 {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4))) = e
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 528, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = N
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = c
	Fn25484(m, e, aU)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 256, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aX)), 20, 4))) = c
	if O != 0 {
		e = O
		goto n
	}
m:
	aY = *I(p.Add(a, v(u(b))+32))
	aZ = *I(p.Add(a, v(u(b))+52))
	P = 2
	Q = *I(p.Add(a, v(u(b))+36))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aY+aZ<<(uint(P)%32)+i(u(Q)>>6)&67108860)), 0, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0+Q&255<<(uint(P)%32))), 0, 4)))
	a2 = Fn22034(m, a1, l1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	g = a2
	goto b
g:
	ag = *I(p.Add(a, u(b)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 40, 4)))
	d = m.T0[ah].(func(*base.Module, i) i)(m, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	y = 2
	z = *I(p.Add(a, v(u(b))+36))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(aj+ak<<(uint(y)%32)+i(u(z)>>6)&67108860)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(al+z&255<<(uint(y)%32))), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 40, 4)))
	c = m.T0[an].(func(*base.Module, i) i)(m, A)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 140, 4)))
	if ap != 0 {
		goto e
	}
	aq = Fn22035(m, c, d)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto e
	}
	as = *I(p.Add(a, v(u(b))+32))
	at = *I(p.Add(a, v(u(b))+52))
	B = 2
	C = *I(p.Add(a, v(u(b))+36))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(as+at<<(uint(B)%32)+i(u(C)>>6)&67108860)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au+C&255<<(uint(B)%32))), 0, 4)))
	b = av
	goto f
a:
	return 0
e:
	goto i
c:
	a4 = *I(p.Add(a, v(u(b))+32))
	a5 = *I(p.Add(a, v(u(b))+52))
	R = 2
	S = *I(p.Add(a, v(u(b))+36))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a4+a5<<(uint(R)%32)+i(u(S)>>6)&67108860)), 0, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6+S&255<<(uint(R)%32))), 0, 4)))
	a8 = Fn22034(m, a7, b)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *I(p.Add(a, v(u(b))+32))
	bb = *I(p.Add(a, v(u(b))+52))
	T = 2
	U = *I(p.Add(a, v(u(b))+36))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(ba+bb<<(uint(T)%32)+i(u(U)>>6)&67108860)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bc+U&255<<(uint(T)%32))), 0, 4))) = a8
	g = b
	goto b
}
func Fn22040(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, c, d, A, C, e, D, E, F, f, G, H, K, L, N, O i
	var g, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, h i
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as i
	var k, at, l, au, av, aw, ax, ay, az, aA, aB, aC, n, aD, aE, aF i
	var aG, aH, o, aI, aJ, q, r, aK, aL, aM, aN, aO, aP, aQ, s, aR i
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, t, w, a5 i
	var a6, a7, x, a8, a9, y, ba i
	var bb, bc, bd j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = A, E, H, O, V, X, Z, ab, ae, ao, ar, az, aB, aI, aM, aQ
	_, _, _, _ = aX, aZ, a1, a3
	z = m.G0
	c = z - 288
	m.G0 = c
	if l1 < 1 {
		goto g
	}
	d = l1
h:
	A = Fn9639(m, l2, 1555544, 2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	e = d + -1
	if e != 0 {
		d = e
		goto h
	}
g:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 300, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = D
	*I(p.Add(a, u(c))) = l0
	E = Fn9423(m, c+16, 256, 1515657, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	f = c + 16
	G = Fn9478(m, f)
	a = m.M
	H = Fn9639(m, l2, f, G)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+-12)), 0, 4)))
	O = Fn8422(m, c+284, l2+N+28)
	a = m.M
	g = Fn8427(m, c+284, 17640416)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 28, 4)))
	S = m.T0[R].(func(*base.Module, i, i) i)(m, g, 10)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	X = Fn8423(m, c+284)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Z = Fn8135(m, l2, S)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	ab = Fn8097(m, l2)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))) = b(h)
	*I(p.Add(a, v(u(c))+28)) = h
	*I(p.Add(a, v(u(c))+24)) = 15060140
	*J(p.Add(a, v(u(c))+16)) = 0
	ad = *I(p.Add(a, v(u(l0))+140))
	if ad == 0 {
		goto i
	}
	ae = Fn28764(m, c+16, 1510181, 9)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = m.G1
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag+384)), 0, 4)))
	ai = *I(p.Add(a, u(l0)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 40, 4)))
	ak = m.T0[aj].(func(*base.Module, i) i)(m, l0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 144, 4)))
	Fn22032(m, ah, c+16, am, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = Fn28764(m, c+16, 1555618, 1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
i:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 352, 4)))
	if aq == 0 {
		goto d
	}
	ar = Fn28764(m, c+16, 1511911, 7)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(l0))+352))
	at = m.G1
	l = at + 384
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 220, 4)))
	m.T0[aw].(func(*base.Module, i, i, i, i))(m, k, au, c+16, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 356, 4)))
	if ay == 0 {
		goto d
	}
	az = Fn9813(m, c+16, 44)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = Fn28764(m, c+16, 1512208, 8)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+356))
	aD = *I(p.Add(a, u(l)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 220, 4)))
	m.T0[aF].(func(*base.Module, i, i, i, i))(m, n, aD, c+16, 0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
d:
	aH = *I(p.Add(a, v(u(c))+20))
	if aH == 0 {
		goto j
	}
	if l1 < 1 {
		goto k
	}
	o = 0
l:
	aI = Fn9639(m, l2, 1555544, 2)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	q = o + 1
	if q != l1 {
		o = q
		goto l
	}
k:
	r = Fn11009(m, c+16)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = Fn9478(m, r)
	a = m.M
	aM = Fn9639(m, l2, r, aL)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *I(p.Add(a, u(l2)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO+-12)), 0, 4)))
	aQ = Fn8422(m, c+284, l2+aP+28)
	a = m.M
	s = Fn8427(m, c+284, 17640416)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto e
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 28, 4)))
	aU = m.T0[aT].(func(*base.Module, i, i) i)(m, s, 10)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto e
	}
	aZ = Fn8423(m, c+284)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = Fn8135(m, l2, aU)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = Fn8097(m, l2)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
j:
	t = *I(p.Add(a, v(u(l0))+300))
	if t == 0 {
		goto f
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 616, 4)))
	if w == 0 {
		goto f
	}
	Fn22041(m, l1, w, l2)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
f:
	a9 = i(*B(p.Add(a, v(u(c))+32)))
	if a9 != 1 {
		goto m
	}
	y = 0
	*I(p.Add(a, v(u(c))+28)) = y
	*B(p.Add(a, v(u(c))+32)) = b(y)
	ba = *I(p.Add(a, v(u(c))+16))
	Fn9058(m, ba)
	a = m.M
m:
	m.G0 = c + 288
	return
b:
	return
c:
	U = i(m.ExcTag)
	bb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	V = Fn8423(m, c+284)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(bb)
		m.ExcPending = 1
	}
	goto b
a:
	a6 = i(m.ExcTag)
	bd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))))
	if a7 != 1 {
		goto n
	}
	x = 0
	*I(p.Add(a, v(u(c))+28)) = x
	*B(p.Add(a, v(u(c))+32)) = b(x)
	a8 = *I(p.Add(a, v(u(c))+16))
	Fn9058(m, a8)
	a = m.M
n:
	{
		m.ExcTag = u(a6)
		m.ExcVals[0] = v(bd)
		m.ExcPending = 1
	}
	goto b
e:
	aW = i(m.ExcTag)
	bc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aX = Fn8423(m, c+284)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	{
		m.ExcTag = u(aW)
		m.ExcVals[0] = v(bc)
		m.ExcPending = 1
	}
	goto a
}
func Fn23086(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32, l16 int64, l17 int32) int32 {
	a := m.M
	var b8, c, aG, R, aH, S, aI, T, r, U, V, W, b9, ca, aJ, aK i
	var aL, A, C, cb, cc, cd, ce, cf, cg, aM, D, aN, X, aO, aP, aQ i
	var Y, aR, ch, ci, aS, E, aT, Z, aU, aV, aW, aa, aX, aY, s, ab i
	var ac, ad, ae, af, ag, cj, ck, ah, aZ, ai, aj, t, F, G, ak, a0 i
	var K, L, a1, a2, a3, a4, a5, a6, l, cl, a7, w, x, cm, cn, a8 i
	var co, cp, a9, cq, cr, ba, cs, ct, bb, cu, n, o, bc, bd, be, bf i
	var bg, y, z, cv, al, cw, am, cx, an, cy, ao, cz, ap, bh, bi, q i
	var bj, bk, bl, bm, bn, cA, aq, bo, cB, bp, bq, cC, ar, br, cD, bs i
	var bt, cE, as, bu, cF, bv, bw, cG, at, bx, cH, by, bz, cI, bA, au i
	var cJ, bB, bC, av, N, aw, d, bD, ax, cK, g, e, cL, f, bE, cM i
	var cN, bF, cO, cP, bG, cQ, cR, bH, cS, cT, bI, cU, cV, bJ, cW, cX i
	var bK, bL, cY, cZ, bM, bN, ay, bO, az, aA, aB, bP, aC, c0, c1, bQ i
	var bR, bS, bT, c2, c3, bU, O, bV, aD, bW, bX, bY, aE, bZ, c4, c5 i
	var b0, aF, P, b1, b2, b3, Q, c6, b4, c7, c8, c9, da, db, dc, dd i
	var de, df, dg, dh, di, b5, dj, dk, dl, b6, dm, dn, do, dp, dq, dr i
	var ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH i
	var dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX i
	var dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, b7 i
	var ed j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ch, c2, da, dd, df, dh, dk, dn, dq, ds, du, dw, dy, dB, dD, dF
	_, _, _, _, _, _, _, _, _, _, _, _ = dI, dL, dN, dR, dT, dW, d1, d3, d5, d7, d9, eb
	b8 = m.G0
	c = b8 - 112
	m.G0 = c
	ed = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1432, 8)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l13)), 24, 4)))
	if aG == 0 {
		goto d
	}
	R = *I(p.Add(a, v(u(l13))+20))
	aH = 868297
	S = 0
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))))
	if aI == S {
		A = aH
		C = S
		goto b
	}
	T = R + 1
	r = aH
	U = aI
k:
	V = U & 255
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if W != 0 {
		goto l
	}
	A = r
	C = V
b:
	cb = Fn9245(m, C)
	a = m.M
	cc = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	cd = Fn9245(m, cc)
	a = m.M
	if cb-cd == 0 {
		goto d
	}
	ce = 0
	cf = i(*B(p.Add(a, base.MemoryEA(m, 0, 1499115, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 34, 1))) = b(cf)
	cg = i(*H(p.Add(a, k[10])))
	*H(p.Add(a, v(u(c))+32)) = h(cg)
	aM = c + 32
	D = Fn9478(m, aM)
	a = m.M
	if D != 0 {
		goto m
	}
	aR = 1
n:
	if aR == 0 {
		aF = aG
		P = 2
		goto e
	}
	*I(p.Add(a, v(u(c))+16)) = R
	ch = Fn9423(m, c+32, 67, 1499059, c+16)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aS = c + 32
	E = Fn9478(m, aS)
	a = m.M
	if E != 0 {
		goto o
	}
	aX = 1
p:
	if aX == 0 {
		goto q
	}
	aY = 20
	if aY < l12 {
		goto r
	}
	s = aY
s:
	ab = 0
t:
	if l11 != 0 {
		goto u
	}
	bT = 0
v:
	*I(p.Add(a, u(c))) = bT
	c2 = Fn9423(m, c+32, 67, 1499054, c)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	bU = c + 32
	O = Fn9478(m, bU)
	a = m.M
	if O != 0 {
		goto w
	}
	bZ = 1
x:
	if bZ != 0 {
		ab = ab + 1
		goto t
	}
	c4 = Fn9478(m, c+32)
	a = m.M
	c5 = *I(p.Add(a, v(u(l13))+24))
	aF = c5
	P = c4
e:
	b2 = P<<1 + aF + 15
	b3 = ce
	Q = P
y:
	c6 = *I(p.Add(a, v(u(l13))+4))
	b4 = l4 + l6 + l8 + l10 + l12 + b2 + c6 + 464
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if u(b4) < u(c7) {
		goto z
	}
	c8 = Fn28750(m, l1, b4)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if c8 != 0 {
		b7 = 0
		goto A
	}
z:
	*J(p.Add(a, v(u(l0))+1432)) = l16
	da = Fn28764(m, l1, 1534354, 7)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	Fn26877(m, l0, l1, l14, l15)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if l2 != 1 {
		goto B
	}
	dd = Fn28764(m, l1, 1531767, 9)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
C:
	if l17 == 0 {
		goto D
	}
	dh = Fn28764(m, l1, 1529816, 14)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
D:
	if l4 == 0 {
		goto E
	}
	b5 = 0
	Fn26823(m, l0, l1, l3, l4, b5, b5)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	dk = Fn9813(m, l1, 46)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
E:
	b6 = 0
	Fn26823(m, l0, l1, l5, l6, b6, b6)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	dn = Fn9813(m, l1, 40)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	dp = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	dq = Fn28767(m, l1, l7, l8, dp)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	ds = Fn9813(m, l1, 41)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	if l2 != 1 {
		goto F
	}
	du = Fn28764(m, l1, 1529884, 9)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	dw = Fn28764(m, l1, l9, l10)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
F:
	dy = Fn9813(m, l1, 10)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	dA = *I(p.Add(a, v(u(l13))+16))
	switch dA + -2 {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	default:
	}
c:
	dH = i(*B(p.Add(a, v(u(l13))+12)))
	if dH != 1 {
		goto J
	}
	dI = Fn28764(m, l1, 1861076, 18)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
J:
	dK = *I(p.Add(a, v(u(l13))+8))
	if dK != 1 {
		goto K
	}
	dL = Fn28764(m, l1, 1574068, 25)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
K:
	if b3 != 0 {
		goto L
	}
	dN = Fn28764(m, l1, 1535009, 13)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	dP = *I(p.Add(a, v(u(l13))+20))
	dQ = *I(p.Add(a, v(u(l13))+24))
	dR = Fn28764(m, l1, dP, dQ)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	dT = Fn9813(m, l1, 10)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
L:
	dV = *I(p.Add(a, v(u(l13))+4))
	if dV == 0 {
		goto M
	}
	dW = Fn28764(m, l1, 1529685, 12)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	dY = *I(p.Add(a, u(l13)))
	dZ = *I(p.Add(a, v(u(l13))+4))
	Fn28103(m, l1, dY, dZ)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	d1 = Fn9813(m, l1, 10)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
M:
	if Q == 0 {
		goto N
	}
	d3 = Fn28764(m, l1, 1529940, 3)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	d5 = Fn28764(m, l1, c+32, Q)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	d7 = Fn28764(m, l1, l11, l12)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	d9 = Fn28764(m, l1, c+32, Q)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
f:
	*J(p.Add(a, v(u(l0))+1432)) = ed
	b7 = 1
A:
	m.G0 = c + 112
	return b7
d:
	b1 = 0
	b2 = b1
	b3 = 1
	Q = b1
	goto y
O:
	A = aK
	C = S
	goto b
l:
	if U&255 == W {
		goto P
	}
	b9 = Fn9245(m, V)
	a = m.M
	ca = Fn9245(m, W)
	a = m.M
	if b9 != ca {
		A = r
		C = V
		goto b
	}
P:
	aJ = 1
	aK = r + aJ
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	if aL != 0 {
		T = T + aJ
		r = aK
		U = aL
		goto k
	}
	goto O
m:
	aN = 0
	if l12-D < aN {
		Y = aN
		goto g
	}
	X = l11
Q:
	aO = Fn9481(m, X, aM, D)
	a = m.M
	aP = base.B2i32(aO == 0)
	if aO == 0 {
		Y = aP
		goto g
	}
	aQ = X + 1
	if u(aQ) <= u(l11+l12-D) {
		X = aQ
		goto Q
	}
	Y = aP
g:
	aR = Y
	goto n
a:
	return 0
q:
	b0 = *I(p.Add(a, v(u(l13))+24))
	aF = b0
	P = b0 + 2
	goto e
o:
	aT = 0
	if l12-E < aT {
		aa = aT
		goto h
	}
	Z = l11
R:
	aU = Fn9481(m, Z, aS, E)
	a = m.M
	aV = base.B2i32(aU == 0)
	if aU == 0 {
		aa = aV
		goto h
	}
	aW = Z + 1
	if u(aW) <= u(l11+l12-E) {
		Z = aW
		goto R
	}
	aa = aV
h:
	aX = aa
	goto p
r:
	s = l12
	goto s
u:
	ac = ab ^ -1
	if u(s) < 23 {
		av = l11
		N = s
		aw = ac
		goto S
	}
	if l11&3 != 0 {
		goto T
	}
	t = l11
	F = ac
	G = s
i:
	ak = base.I32_div_u_s(G, i(20))
	a0 = ak + -1
	if a0 != 0 {
		goto U
	}
	K = 0
	q = t
	bj = F
	bk = K
	bl = K
	bm = K
	bn = K
V:
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aq = cA ^ bj
	bo = 4
W:
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(aq&255<<2)), 14736624, 4)))
	bp = cB ^ i(u(aq)>>8)
	bq = bo + -1
	if bq != 0 {
		aq = bp
		bo = bq
		goto W
	}
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	ar = bl ^ cC ^ bp
	br = 4
X:
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(ar&255<<2)), 14736624, 4)))
	bs = cD ^ i(u(ar)>>8)
	bt = br + -1
	if bt != 0 {
		ar = bs
		br = bt
		goto X
	}
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	as = bk ^ cE ^ bs
	bu = 4
Y:
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(as&255<<2)), 14736624, 4)))
	bv = cF ^ i(u(as)>>8)
	bw = bu + -1
	if bw != 0 {
		as = bv
		bu = bw
		goto Y
	}
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	at = bm ^ cG ^ bv
	bx = 4
Z:
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(at&255<<2)), 14736624, 4)))
	by = cH ^ i(u(at)>>8)
	bz = bx + -1
	if bz != 0 {
		at = by
		bx = bz
		goto Z
	}
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	bA = 4
	au = bn ^ cI ^ by
aa:
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(au&255<<2)), 14736624, 4)))
	bB = cJ ^ i(u(au)>>8)
	bC = bA + -1
	if bC != 0 {
		bA = bC
		au = bB
		goto aa
	}
	av = q + 20
	N = ak*-20 + G
	aw = bB
S:
	if u(N) < 8 {
		bO = av
		az = N
		aA = aw
		goto ab
	}
	d = av
	bD = N
	ax = aw
ac:
	cK = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	g = 255
	e = 2
	cL = *I(p.Add(a, base.MemoryEA(m, v(u((cK^ax)&g<<(uint(e)%32))), 14736624, 4)))
	f = 8
	bE = cL ^ i(u(ax)>>(uint(f)%32))
	cM = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+1)), 0, 1))))
	cN = *I(p.Add(a, base.MemoryEA(m, v(u((cM^bE)&g<<(uint(e)%32))), 14736624, 4)))
	bF = i(u(bE)>>(uint(f)%32)) ^ cN
	cO = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+e)), 0, 1))))
	cP = *I(p.Add(a, base.MemoryEA(m, v(u((cO^bF)&g<<(uint(e)%32))), 14736624, 4)))
	bG = i(u(bF)>>(uint(f)%32)) ^ cP
	cQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+3)), 0, 1))))
	cR = *I(p.Add(a, base.MemoryEA(m, v(u((cQ^bG)&g<<(uint(e)%32))), 14736624, 4)))
	bH = i(u(bG)>>(uint(f)%32)) ^ cR
	cS = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 1))))
	cT = *I(p.Add(a, base.MemoryEA(m, v(u((cS^bH)&g<<(uint(e)%32))), 14736624, 4)))
	bI = i(u(bH)>>(uint(f)%32)) ^ cT
	cU = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+5)), 0, 1))))
	cV = *I(p.Add(a, base.MemoryEA(m, v(u((cU^bI)&g<<(uint(e)%32))), 14736624, 4)))
	bJ = i(u(bI)>>(uint(f)%32)) ^ cV
	cW = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+6)), 0, 1))))
	cX = *I(p.Add(a, base.MemoryEA(m, v(u((cW^bJ)&g<<(uint(e)%32))), 14736624, 4)))
	bK = i(u(bJ)>>(uint(f)%32)) ^ cX
	bL = 7
	cY = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+bL)), 0, 1))))
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u((cY^bK)&g<<(uint(e)%32))), 14736624, 4)))
	bM = i(u(bK)>>(uint(f)%32)) ^ cZ
	bN = d + f
	ay = bD + -8
	if u(bL) < u(ay) {
		d = bN
		bD = ay
		ax = bM
		goto ac
	}
	bO = bN
	az = ay
	aA = bM
ab:
	if az == 0 {
		bS = aA
		goto ad
	}
	aB = bO
	bP = az
	aC = aA
ae:
	c0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 1))))
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u((c0^aC)&255<<2)), 14736624, 4)))
	bQ = c1 ^ i(u(aC)>>8)
	bR = bP + -1
	if bR != 0 {
		aB = aB + 1
		bP = bR
		aC = bQ
		goto ae
	}
	bS = bQ
ad:
	bT = bS ^ -1
	goto v
T:
	ad = l11 + 1
	ae = l11
	af = s
	ag = ac
af:
	cj = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 1))))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u((cj^ag)&255<<2)), 14736624, 4)))
	ah = ck ^ i(u(ag)>>8)
	aZ = 1
	ai = ae + aZ
	aj = af + -1
	if af == aZ {
		t = ai
		F = ah
		G = aj
		goto i
	}
	if ad&3 != 0 {
		ad = ad + 1
		ae = ai
		af = aj
		ag = ah
		goto af
	}
	t = ai
	F = ah
	G = aj
	goto i
U:
	L = 0
	a1 = F
	a2 = L
	a3 = a0
	a4 = L
	a5 = L
	a6 = L
	l = t
ag:
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	a7 = cl ^ a6
	w = 255
	x = 2
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(a7&w<<(uint(x)%32))), 14737648, 4)))
	cn = *I(p.Add(a, v(u(l))+12))
	a8 = cn ^ a5
	co = *I(p.Add(a, base.MemoryEA(m, v(u(a8&w<<(uint(x)%32))), 14737648, 4)))
	cp = *I(p.Add(a, v(u(l))+8))
	a9 = cp ^ a2
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(a9&w<<(uint(x)%32))), 14737648, 4)))
	cr = *I(p.Add(a, v(u(l))+4))
	ba = cr ^ a4
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(ba&w<<(uint(x)%32))), 14737648, 4)))
	ct = *I(p.Add(a, u(l)))
	bb = ct ^ a1
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(bb&w<<(uint(x)%32))), 14737648, 4)))
	n = 0
	o = 8
	bc = cu
	bd = cq
	be = cs
	bf = co
	bg = cm
ah:
	y = 255
	z = 2
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(u(a7)>>(uint(o)%32))&y<<(uint(z)%32)+i(k[11]))), 0, 4)))
	al = cv ^ bg
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(u(a8)>>(uint(o)%32))&y<<(uint(z)%32)+i(k[11]))), 0, 4)))
	am = cw ^ bf
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(u(a9)>>(uint(o)%32))&y<<(uint(z)%32)+i(k[11]))), 0, 4)))
	an = cx ^ bd
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(u(ba)>>(uint(o)%32))&y<<(uint(z)%32)+i(k[11]))), 0, 4)))
	ao = cy ^ be
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(u(bb)>>(uint(o)%32))&y<<(uint(z)%32)+i(k[11]))), 0, 4)))
	ap = cz ^ bc
	bh = n + 1024
	if bh != 3072 {
		n = bh
		o = o + 8
		bc = ap
		bd = an
		be = ao
		bf = am
		bg = al
		goto ah
	}
	bi = a3 + -1
	if bi != 0 {
		a1 = ap
		a2 = an
		a3 = bi
		a4 = ao
		a5 = am
		a6 = al
		l = l + 20
		goto ag
	}
	q = t + ak*20 + -20
	bj = ap
	bk = an
	bl = ao
	bm = am
	bn = al
	goto V
w:
	bV = 0
	if l12-O < bV {
		aE = bV
		goto j
	}
	aD = l11
ai:
	bW = Fn9481(m, aD, bU, O)
	a = m.M
	bX = base.B2i32(bW == 0)
	if bW == 0 {
		aE = bX
		goto j
	}
	bY = aD + 1
	if u(bY) <= u(l11+l12-O) {
		aD = bY
		goto ai
	}
	aE = bX
j:
	bZ = aE
	goto x
B:
	df = Fn28764(m, l1, 1534395, 10)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto C
I:
	dF = Fn28764(m, l1, 1861130, 22)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto c
H:
	dD = Fn28764(m, l1, 1861153, 19)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto c
G:
	dB = Fn28764(m, l1, 1574111, 11)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto c
N:
	eb = Fn28764(m, l1, l11, l12)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn25617(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, E, ai, F, G, aj, h, H, ak, J, al, n, am, an, ao, ap i
	var o, c, K, aq, ar, L, as, N, at, O, au, P, av, q, aw, ax i
	var ay, az, r, aA, s, t, aB, aC, Q, aD, R, w, x, S, aE, T i
	var aF, y, aG, aH, aI, aJ, d, aK, aL, e, U, z, aM, V, aN, W i
	var aO, X, aP, aQ, aR, Y, aS, j, Z, g, aa, aT, ab, aU, A, aV i
	var aW, aX, aY, k, aZ, ac, ad, ae, a0, af, C, D, a1, ag, a2, ah i
	var f i
	_ = aK
	l = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 261, 1))) = b(l)
	E = i(*B(p.Add(a, v(u(l0))+68)))
	*B(p.Add(a, v(u(l0))+68)) = b(l)
	ai = *I(p.Add(a, v(u(l0))+24))
	*B(p.Add(a, v(u(l0))+69)) = b(base.B2i32(ai != l))
	F = i(*B(p.Add(a, v(u(l0))+70)))
	G = E ^ 1 | F
	if E != 0 {
		f = G
		goto a
	}
	if F&1 != 0 {
		f = G
		goto a
	}
	aj = *I(p.Add(a, v(u(l0))+36))
	if aj == 0 {
		goto f
	}
	h = l0 + 72
c:
	H = *I(p.Add(a, v(u(l0))+64))
	ak = *I(p.Add(a, v(u(l0))+60))
	if H == ak {
		goto j
	}
	J = H + -4
	*I(p.Add(a, v(u(l0))+64)) = J
	al = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	o = al
k:
	if o == -2147483648 {
		goto g
	}
	c = o
l:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 108, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 8, 4)))
	L = m.T0[ar].(func(*base.Module, i, i) i)(m, K, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	if L != 0 {
		w = L
		goto m
	}
	N = *I(p.Add(a, v(u(l0))+272))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 92, 4)))
	if at != 2 {
		e = c
		goto d
	}
	O = *I(p.Add(a, v(u(l0))+64))
	au = *I(p.Add(a, v(u(l0))+60))
	if O == au {
		goto n
	}
	P = O + -4
	*I(p.Add(a, v(u(l0))+64)) = P
	av = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	r = av
o:
	if r == -2147483648 {
		e = c
		goto d
	}
	aA = *I(p.Add(a, v(u(l0))+272))
	s = aA
	t = r
p:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 108, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 8, 4)))
	Q = m.T0[aC].(func(*base.Module, i, i) i)(m, s, t&255|c<<8&65280)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	if Q == 0 {
		e = c
		goto d
	}
	R = *I(p.Add(a, v(u(l0))+64))
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = t
	*I(p.Add(a, v(u(l0))+64)) = R + 4
	w = Q
m:
	if u(w) < 2 {
		e = c
		goto d
	}
	x = 2
q:
	S = *I(p.Add(a, v(u(l0))+64))
	aE = *I(p.Add(a, v(u(l0))+60))
	if S == aE {
		goto r
	}
	T = S + -4
	*I(p.Add(a, v(u(l0))+64)) = T
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	d = aF
h:
	aK = base.B2i32(d == -2147483648)
	if d == -2147483648 {
		goto s
	}
	if u(x) < u(w) {
		x = x + 1
		goto q
	}
s:
	aL = *I(p.Add(a, v(u(l0))+56))
	if d == aL {
		goto c
	}
	if d == -2147483648 {
		goto g
	}
	e = d
d:
	U = *I(p.Add(a, v(u(l0))+56))
	z = base.B2i32(e == U)
	if e != U {
		goto t
	}
	aM = 1
	*B(p.Add(a, v(u(l0))+261)) = b(aM)
	V = *I(p.Add(a, v(u(l0))+64))
	aN = *I(p.Add(a, v(u(l0))+60))
	if V == aN {
		goto u
	}
	W = V + -4
	*I(p.Add(a, v(u(l0))+64)) = W
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	Y = aO
v:
	if Y != -2147483648 {
		goto c
	}
	f = z
a:
	return f & 1
f:
	f = 0
	goto a
g:
	ah = 1
	*B(p.Add(a, v(u(l0))+70)) = b(ah)
	f = ah
	goto a
j:
	n = *I(p.Add(a, v(u(l0))+88))
	am = *I(p.Add(a, v(u(l0))+92))
	if n != am {
		*I(p.Add(a, v(u(l0))+88)) = n + 1
		an = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
		c = an
		goto l
	}
	ao = Fn52090(m, h)
	a = m.M
	ap = m.ExcPending
	if ap == 0 {
		o = ao
		goto k
	}
b:
	return 0
n:
	q = *I(p.Add(a, v(u(l0))+88))
	aw = *I(p.Add(a, v(u(l0))+92))
	if q != aw {
		*I(p.Add(a, v(u(l0))+88)) = q + 1
		ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
		s = N
		t = ax
		goto p
	}
	ay = Fn52090(m, h)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	r = ay
	goto o
r:
	y = *I(p.Add(a, v(u(l0))+88))
	aG = *I(p.Add(a, v(u(l0))+92))
	if y != aG {
		*I(p.Add(a, v(u(l0))+88)) = y + 1
		aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
		d = aH
		goto h
	}
	aI = Fn52090(m, h)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	d = aI
	goto h
t:
	aS = *I(p.Add(a, v(u(l0))+48))
	if e != aS {
		goto e
	}
	j = *I(p.Add(a, v(u(l0))+36))
	if u(j) < 2 {
		goto w
	}
	Z = *I(p.Add(a, v(u(l0))+20))
	g = 1
x:
	aa = *I(p.Add(a, v(u(l0))+64))
	aT = *I(p.Add(a, v(u(l0))+60))
	if aa == aT {
		goto y
	}
	ab = aa + -4
	*I(p.Add(a, v(u(l0))+64)) = ab
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	k = aU
i:
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z+g)), 0, 1))))
	if k != aZ {
		goto z
	}
	ac = g + 1
	if j == ac {
		goto f
	}
	g = ac
	goto x
u:
	X = *I(p.Add(a, v(u(l0))+88))
	aP = *I(p.Add(a, v(u(l0))+92))
	if X != aP {
		*I(p.Add(a, v(u(l0))+88)) = X + 1
		goto c
	}
	aQ = Fn52090(m, h)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	Y = aQ
	goto v
e:
	a2 = 1
	*B(p.Add(a, v(u(l0))+261)) = b(a2)
	goto c
z:
	if j == g {
		f = z
		goto a
	}
	ae = *I(p.Add(a, v(u(l0))+64))
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4))) = k
	*I(p.Add(a, v(u(l0))+64)) = ae + 4
	if u(g) < 2 {
		goto e
	}
	a0 = *I(p.Add(a, v(u(l0))+64))
	af = g
	C = a0
A:
	D = af + -1
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D+Z)), 0, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = a1
	ag = C + 4
	*I(p.Add(a, v(u(l0))+64)) = ag
	if 1 < u(D) {
		af = D
		C = ag
		goto A
	}
	goto e
w:
	if j == 1 {
		f = z
		goto a
	}
	ad = *I(p.Add(a, v(u(l0))+64))
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4))) = 0
	*I(p.Add(a, v(u(l0))+64)) = ad + 4
	goto e
y:
	A = *I(p.Add(a, v(u(l0))+88))
	aV = *I(p.Add(a, v(u(l0))+92))
	if A != aV {
		*I(p.Add(a, v(u(l0))+88)) = A + 1
		aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
		k = aW
		goto i
	}
	aX = Fn52090(m, h)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	k = aX
	goto i
}
func Fn27024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ae, b, af, ag, A, B, C, f, D, c, ah, ai, E, aj, ak, F i
	var al, am, an, ao, ap, G, aq, ar, H, as, at, au, av, aw, ax, K i
	var ay, az, L, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, N, o i
	var O, q, r, aL, s, aM, aN, aO, aP, aQ, g, aR, h, aS, aT, aU i
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, P, Q, a5, a6, t, a7 i
	var R, T, d, U, V, e, a8, a9, w, ba, bb, bc, W, bd, be, bf i
	var bg, X, bh, bi, x, bj, bk, bl, Y, bm, bn, bo, bp, bq, br, y i
	var bs, bt, bu, Z, bv, bw, z, bx, by, bz, aa, bA, bB, ab, l, bC i
	var ac, ad, n i
	var bD, bE, bF, bG j
	_ = bC
	ae = m.G0
	b = ae - 48
	m.G0 = b
	if l3 == 0 {
		goto g
	}
	af = Fn27081(m, l0, l1, l2)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto d
	}
g:
	if l4 == 0 {
		goto h
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	B = l4 + 4
	if A == B {
		goto b
	}
	C = b + 28
	f = A
i:
	D = 16
	c = Fn27002(m, b+D, f+D)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	bD = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = bD
	ai = 0
	E = *I(p.Add(a, base.MemoryEA(m, 0, 17710968, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ak = i(*S(p.Add(a, v(u(b))+27)))
	if ak < ai {
		goto j
	}
	F = c
k:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 112, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 32, 4)))
	an = m.T0[am].(func(*base.Module, i, i, i) i)(m, E, F, l1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto e
	}
	if an != 0 {
		goto l
	}
	ap = 0
	G = *I(p.Add(a, k[12]))
	aq = *I(p.Add(a, v(u(b))+28))
	ar = i(*S(p.Add(a, v(u(b))+39)))
	if ar < ap {
		goto m
	}
	H = C
n:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 112, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 32, 4)))
	au = m.T0[at].(func(*base.Module, i, i, i) i)(m, G, H, l2)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto e
	}
	if au == 0 {
		goto o
	}
l:
	aw = *I(p.Add(a, u(c)))
	ax = i(*S(p.Add(a, v(u(b))+27)))
	if ax < 0 {
		goto p
	}
	K = c
q:
	ay = *I(p.Add(a, v(u(b))+28))
	az = i(*S(p.Add(a, v(u(b))+39)))
	if az < 0 {
		goto r
	}
	L = C
s:
	aA = Fn27081(m, l0, K, L)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto e
	}
	if aA != 0 {
		goto t
	}
o:
	aH = i(*S(p.Add(a, v(u(b))+39)))
	if -1 < aH {
		goto u
	}
	aI = *I(p.Add(a, v(u(b))+28))
	Fn9058(m, aI)
	a = m.M
u:
	aJ = i(*S(p.Add(a, v(u(b))+27)))
	if -1 < aJ {
		goto v
	}
	aK = *I(p.Add(a, u(c)))
	Fn9058(m, aK)
	a = m.M
v:
	N = *I(p.Add(a, v(u(f))+4))
	if N == 0 {
		goto w
	}
	o = N
x:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if O != 0 {
		o = O
		goto x
	}
	s = o
y:
	if s == B {
		goto b
	}
	f = s
	goto i
c:
	m.G0 = b + 48
	return n
d:
	n = 1
	goto c
a:
	return 0
b:
	n = 0
	goto c
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	g = Fn11138(m, b+16, l1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	h = Fn11138(m, b, l2)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto f
	}
	aT = Fn46957(m, aQ, g, h, b+12)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto z
	}
	a1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < a1 {
		goto A
	}
	a2 = *I(p.Add(a, u(h)))
	Fn9058(m, a2)
	a = m.M
A:
	a3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < a3 {
		goto B
	}
	a4 = *I(p.Add(a, u(g)))
	Fn9058(m, a4)
	a = m.M
B:
	P = 1
	if aT != 0 {
		n = P
		goto c
	}
	Q = *I(p.Add(a, v(u(b))+12))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 316, 4)))
	t = m.T0[a6].(func(*base.Module, i) i)(m, Q)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if R == T {
		goto b
	}
	d = R
C:
	U = *I(p.Add(a, base.MemoryEA(m, 0, 17710968, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	e = V + 32
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 32, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 84, 4)))
	w = m.T0[a9].(func(*base.Module, i) i)(m, e)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	bc = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if bc < 0 {
		goto D
	}
	W = w
E:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 112, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 32, 4)))
	bf = m.T0[be].(func(*base.Module, i, i, i) i)(m, U, W, l1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf != 0 {
		goto F
	}
	X = *I(p.Add(a, k[12]))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 92, 4)))
	x = m.T0[bi].(func(*base.Module, i) i)(m, e)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	bl = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if bl < 0 {
		goto G
	}
	Y = x
H:
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 112, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 32, 4)))
	bo = m.T0[bn].(func(*base.Module, i, i, i) i)(m, X, Y, l2)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo == 0 {
		goto I
	}
F:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 84, 4)))
	y = m.T0[br].(func(*base.Module, i) i)(m, e)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	bu = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if bu < 0 {
		goto J
	}
	Z = y
K:
	bv = *I(p.Add(a, u(e)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 92, 4)))
	z = m.T0[bw].(func(*base.Module, i) i)(m, e)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	bz = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if bz < 0 {
		goto L
	}
	aa = z
M:
	bA = Fn27081(m, l0, Z, aa)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA != 0 {
		n = P
		goto c
	}
I:
	ab = d + 4
	l = *I(p.Add(a, v(u(t))+4))
	bC = base.B2i32(d == l)
	if d == l {
		goto N
	}
	ac = ab
O:
	if d == l {
		goto P
	}
	ad = ab
Q:
	if ad != T {
		d = ac
		goto C
	}
	goto b
t:
	aM = i(*S(p.Add(a, v(u(b))+39)))
	if -1 < aM {
		goto R
	}
	aN = *I(p.Add(a, v(u(b))+28))
	Fn9058(m, aN)
	a = m.M
R:
	aO = i(*S(p.Add(a, v(u(b))+27)))
	if -1 < aO {
		goto d
	}
	aP = *I(p.Add(a, u(c)))
	Fn9058(m, aP)
	a = m.M
	goto d
e:
	aC = i(m.ExcTag)
	bE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))))
	if -1 < aD {
		goto S
	}
	aE = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, aE)
	a = m.M
S:
	aF = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < aF {
		goto T
	}
	aG = *I(p.Add(a, u(c)))
	Fn9058(m, aG)
	a = m.M
T:
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(bE)
		m.ExcPending = 1
	}
	goto a
j:
	F = aj
	goto k
m:
	H = aq
	goto n
p:
	K = aw
	goto q
r:
	L = ay
	goto s
w:
	q = f
U:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if q != aL {
		q = r
		goto U
	}
	s = r
	goto y
f:
	aY = i(m.ExcTag)
	bG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aZ {
		goto V
	}
	a0 = *I(p.Add(a, u(g)))
	Fn9058(m, a0)
	a = m.M
V:
	{
		m.ExcTag = u(aY)
		m.ExcVals[0] = v(bG)
		m.ExcPending = 1
	}
	goto a
z:
	aV = i(m.ExcTag)
	bF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aW = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < aW {
		goto W
	}
	aX = *I(p.Add(a, u(h)))
	Fn9058(m, aX)
	a = m.M
W:
	{
		m.ExcTag = u(aV)
		m.ExcVals[0] = v(bF)
		m.ExcPending = 1
	}
	goto f
D:
	W = bb
	goto E
G:
	Y = bk
	goto H
J:
	Z = bt
	goto K
L:
	aa = by
	goto M
N:
	ac = d
	goto O
P:
	ad = l
	goto Q
}
func Fn27237(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, C, c, D, E, F, G, H, K, n, g, L, N, O, P, Q i
	var h, R, T, U, e, V, W, X, r, s, Y, Z, t, aa, d, o i
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, w, an, ao, ap i
	var aq, x, y, z, ar, as, at, au, av, aw, ax, ay, A, az, aA, aB i
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, f, aM, aN, aO, aP, l i
	var aQ, aR i
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 j
	_, _, _, _, _, _ = ar, at, aH, aK, aO, aQ
	q = 0
	C = m.G0
	c = C - 224
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 220, 4))) = q
	*B(p.Add(a, v(u(c))+216)) = b(q)
	*I(p.Add(a, v(u(c))+212)) = l1
	D = Fn15245(m, l1, 268435456)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	if D != 0 {
		l = 1
		goto d
	}
	*I(p.Add(a, v(u(c))+208)) = 0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	G = *I(p.Add(a, v(u(l0))+20))
	H = Fn27201(m, l1, F+80, G, 952906, c+208)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	n = 1
	if H != 0 {
		l = n
		goto d
	}
	g = *I(p.Add(a, v(u(c))+208))
	*I(p.Add(a, v(u(c))+220)) = g
	L = *I(p.Add(a, v(u(l0))+20))
	N = Fn27198(m, 10, L, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	if N != 0 {
		l = n
		goto d
	}
	aS = *J(p.Add(a, v(u(l0))+20))
	*J(p.Add(a, v(u(c))+200)) = aS
	aT = *J(p.Add(a, v(u(c))+200))
	*J(p.Add(a, v(u(c))+16)) = aT
	P = Fn27202(m, l1, c+16)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	if P != 0 {
		l = n
		goto d
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1028, 4)))
	*I(p.Add(a, v(u(c))+152)) = h
	base.MemoryFill(m, c+156, i(0), i(40))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 184, 4)))
	*I(p.Add(a, v(u(c))+196)) = R
	*I(p.Add(a, v(u(h))+184)) = c + 152
	T = *I(p.Add(a, v(u(l0))+20))
	U = *I(p.Add(a, v(u(l0))+24))
	e = Fn18321(m, c+140, T, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto f
	}
	*I(p.Add(a, v(u(c))+136)) = 0
	W = Fn46967(m, h, e, c+136)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	r = 1
	if W != 0 {
		f = r
		goto b
	}
	s = *I(p.Add(a, v(u(c))+136))
	if s != 0 {
		goto h
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if Z < 0 {
		goto i
	}
	t = e
j:
	*I(p.Add(a, u(c))) = t
	Fn52178(m, 3510, 0, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	f = r
b:
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aM {
		goto k
	}
	aN = *I(p.Add(a, u(e)))
	Fn9058(m, aN)
	a = m.M
k:
	aO = Fn46843(m, c+152)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto e
	}
	l = f
d:
	aQ = Fn27209(m, c+212)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto e
	}
	m.G0 = c + 224
	return l
l:
	*B(p.Add(a, v(u(l1))+v(k[13]))) = b(x)
	*B(p.Add(a, v(u(l1))+v(k[14]))) = b(z)
	f = 1
	goto b
c:
	aJ = i(m.ExcTag)
	a4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aK = Fn27209(m, c+212)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto e
	}
	{
		m.ExcTag = u(aJ)
		m.ExcVals[0] = v(a4)
		m.ExcPending = 1
	}
e:
	return 0
f:
	aG = i(m.ExcTag)
	a3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aH = Fn46843(m, c+152)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto c
	}
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(a3)
		m.ExcPending = 1
	}
	goto c
a:
	aD = i(m.ExcTag)
	a2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aE = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aE {
		goto m
	}
	aF = *I(p.Add(a, u(e)))
	Fn9058(m, aF)
	a = m.M
m:
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(a2)
		m.ExcPending = 1
	}
	goto f
h:
	d = *I(p.Add(a, v(u(l0))+36))
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8)))
	aV = *J(p.Add(a, v(u(d))+16))
	aW = *J(p.Add(a, v(u(d))+8))
	aX = *J(p.Add(a, u(d)))
	o = 0
	*B(p.Add(a, v(u(c))+88)) = b(o)
	*I(p.Add(a, v(u(c))+52)) = o
	*J(p.Add(a, v(u(c))+44)) = 4294967295
	*J(p.Add(a, v(u(c))+36)) = 42949672960
	*B(p.Add(a, v(u(c))+96)) = b(o)
	ab = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(c))+32)) = ab
	*J(p.Add(a, v(u(c))+56)) = aX
	*J(p.Add(a, v(u(c))+64)) = aW
	*J(p.Add(a, v(u(c))+72)) = aV
	*J(p.Add(a, v(u(c))+80)) = aU
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 8)))
	*J(p.Add(a, v(u(c))+104)) = aY
	aZ = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 8)))
	*J(p.Add(a, v(u(c))+112)) = aZ
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 4)))
	*I(p.Add(a, v(u(c))+120)) = ac
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 68, 1))))
	*B(p.Add(a, v(u(c))+124)) = b(ad)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 4)))
	*I(p.Add(a, v(u(c))+128)) = ae
	af = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 4)))
	*I(p.Add(a, v(u(c))+132)) = af
	ag = i(*B(p.Add(a, v(u(d))+40)))
	if ag != 1 {
		goto n
	}
	a0 = *J(p.Add(a, v(u(d))+32))
	ah = 1
	*B(p.Add(a, v(u(c))+96)) = b(ah)
	*J(p.Add(a, v(u(c))+88)) = a0
n:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 120, 4)))
	aj = m.T0[ai].(func(*base.Module, i, i, i, i, i) i)(m, g, l1, c+32, s, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = Fn27207(m, aj, 952110, c+32)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		goto o
	}
	w = 1
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 193, 1))))
	if an&16 != 0 {
		f = w
		goto b
	}
	ao = *I(p.Add(a, v(u(c))+136))
	ap = Fn46984(m, h, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		f = w
		goto b
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6896, 1))))
	y = 1
	*B(p.Add(a, v(u(l1))+v(k[13]))) = b(y)
	z = i(*B(p.Add(a, v(u(l1))+v(k[14]))))
	*B(p.Add(a, v(u(l1))+v(k[14]))) = b(y)
	ar = Fn28316(m, l1, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto g
	}
	at = Fn28312(m, l1, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto g
	}
	goto l
i:
	t = Y
	goto j
o:
	aw = *I(p.Add(a, v(u(c))+136))
	ax = Fn46984(m, h, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	A = 1
	if ax != 0 {
		f = A
		goto b
	}
	az = Fn27205(m, l1, g)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az != 0 {
		f = A
		goto b
	}
	*I(p.Add(a, v(u(c))+28)) = c + 212
	aB = Fn27238(m, l1, g, c+28)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	f = aB
	goto b
g:
	av = i(m.ExcTag)
	a1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6896, 1))) = b(x)
	*B(p.Add(a, v(u(l1))+v(k[14]))) = b(z)
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(a1)
		m.ExcPending = 1
	}
	goto a
}
func Fn28171(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aI, c, g, Y, Z, aa, C, D, e, ab, o, q, r, s, aJ, E i
	var F, G, ac, aK, H, ad, ae, af, ag, aL, t, ah, h, K, ai, L i
	var aj, N, aM, aN, aO, aP, ak, al, am, aQ, O, P, an, ao, ap, aq i
	var w, aR, aS, aT, aU, aV, Q, R, ar, as, at, k, l, n, au, av i
	var S, T, U, aW, aX, aY, aZ, a0, a1, aw i
	var a2, a3, ax, a4, f, d, V, a5, a6, a7, a8, a9, ba, x, y, z j
	var bb, bc, bd, be, bf, A, ay, az, bg, aA, aB, W, aC, aD, bh, aE j
	var X, aF, aG, bi, aH, bj j
	aI = m.G0
	c = aI - 128
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 264, 8)))
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 1392, 8)))
	if a3&524288 == 0 {
		goto l
	}
	ax = -1
m:
	a4 = *J(p.Add(a, v(u(g))+256))
	f = ax & a4
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 152, 8))) = f
	*J(p.Add(a, v(u(l2))+144)) = f
	*J(p.Add(a, v(u(l2))+136)) = f
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if Y != 0 {
		goto n
	}
	aH = f
o:
	bj = *J(p.Add(a, v(u(l2))+104))
	*J(p.Add(a, v(u(l2))+104)) = bj & aH
	aw = 0
p:
	m.G0 = c + 128
	return aw
l:
	ax = a2
	goto m
c:
	aw = 1
	goto p
n:
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 8))) = d
	*J(p.Add(a, v(u(c))+96)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = d
	*J(p.Add(a, v(u(c))+72)) = d
	*J(p.Add(a, v(u(c))+64)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = d
	*J(p.Add(a, v(u(c))+40)) = d
	*J(p.Add(a, v(u(c))+32)) = d
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	if aa != 0 {
		goto q
	}
	C = 0
	V = 0
	x = V
	S = C
	y = V
	z = V
	T = C
	U = C
r:
	if x != 0 {
		goto d
	}
	if z != 0 {
		goto d
	}
	if y == 0 {
		goto e
	}
d:
	bb = *J(p.Add(a, v(u(c))+104))
	if (base.B2i32(bb != 0)|S)&1 != 0 {
		goto f
	}
	bc = *J(p.Add(a, v(u(c))+72))
	if (base.B2i32(bc != 0)|T)&1 != 0 {
		goto f
	}
	bd = *J(p.Add(a, v(u(c))+40))
	if (base.B2i32(bd != 0)|U)&1 == 0 {
		goto s
	}
f:
	*I(p.Add(a, v(u(c))+4)) = 762503
	*I(p.Add(a, u(c))) = 762480
	Fn52178(m, 1221, 0, c)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto g
	}
	goto c
q:
	D = 0
	e = aa
	ab = Z
	o = D
	q = D
	r = D
t:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if s != 1 {
		goto h
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if aJ != 0 {
		goto h
	}
	E = i(*B(p.Add(a, v(u(e))+4)))
	if E&1 == 0 {
		F = o
		goto u
	}
	*J(p.Add(a, v(u(c))+104)) = 0
	F = 1
u:
	if E&4 == 0 {
		G = q
		goto v
	}
	*J(p.Add(a, v(u(c))+72)) = 0
	G = 1
v:
	if E&2 == 0 {
		k = F
		l = G
		n = r
		goto a
	}
	*J(p.Add(a, v(u(c))+40)) = 0
	k = F
	l = G
	n = 1
a:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 4, 4)))
	if av != 0 {
		e = av
		ab = au
		o = k
		q = l
		r = n
		goto t
	}
	a8 = *J(p.Add(a, v(u(c))+48))
	a9 = *J(p.Add(a, v(u(c))+80))
	ba = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8)))
	x = ba
	S = k
	y = a8
	z = a9
	T = l
	U = n
	goto r
h:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	aK = *I(p.Add(a, v(u(g))+60))
	if aK == 0 {
		goto i
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(g+52)), 8, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	if ae != 0 {
		goto w
	}
	af = 0
	ao = af
	ap = af
x:
	if ao != 0 {
		goto y
	}
	aq = 0
z:
	w = aq
A:
	if w == 0 {
		goto i
	}
	aR = *I(p.Add(a, v(u(g))+120))
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(aR+w*112+-20)), 0, 1))))
	if aS != 0 {
		goto j
	}
	aT = i(*B(p.Add(a, v(u(l1))+1394)))
	if aT&8 != 0 {
		goto j
	}
i:
	aU = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(c))+20)) = aU
	*I(p.Add(a, v(u(c))+16)) = ac
	Fn52178(m, 1176, 0, c+16)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto g
	}
	goto c
j:
	Q = w + -1
	R = i(*B(p.Add(a, v(u(e))+4)))
	if R&1 == 0 {
		goto B
	}
	ar = c + 96 + s<<3
	a5 = *J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8)))
	*J(p.Add(a, u(ar))) = a5 | j(1)<<(uint(base.I64_extend_i32_u(Q))%64)
B:
	if R&4 == 0 {
		goto C
	}
	as = c + 64 + s<<3
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 8)))
	*J(p.Add(a, u(as))) = a6 | j(1)<<(uint(base.I64_extend_i32_u(Q))%64)
C:
	if R&2 == 0 {
		k = o
		l = q
		n = r
		goto a
	}
	at = c + 32 + s<<3
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 8)))
	*J(p.Add(a, u(at))) = a7 | j(1)<<(uint(base.I64_extend_i32_u(Q))%64)
	k = o
	l = q
	n = r
	goto a
w:
	ag = 0
	aL = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	t = ae
	ah = ag
	h = 1
	K = ag
D:
	if H == 0 {
		am = t
		goto E
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 44, 4)))
	L = t
	aj = H
	N = ac
F:
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai+aM)), 0, 1))))
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai+aO)), 0, 1))))
	if aN != aP {
		O = ah
		P = K
		goto G
	}
	ak = 1
	al = aj + -1
	if al != 0 {
		L = L + ak
		aj = al
		N = N + ak
		goto F
	}
	am = t + H
E:
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 1))))
	if aQ == 0 {
		w = h
		goto A
	}
	O = h
	P = K + 1
G:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(ad+h<<2)), 0, 4)))
	if an != 0 {
		t = an
		ah = O
		h = h + 1
		K = P
		goto D
	}
	ao = base.B2i32(P == 1)
	ap = O
	goto x
y:
	aq = ap
	goto z
g:
	return 0
k:
	if S&1 != 0 {
		goto H
	}
	ay = -1
I:
	if A != 0 {
		goto J
	}
	az = ay
K:
	bg = *J(p.Add(a, v(u(c))+96))
	aA = -1
	aB = az & (bg ^ aA) & f
	*J(p.Add(a, v(u(l2))+136)) = aB
	W = *J(p.Add(a, v(u(c))+72))
	if T&1 != 0 {
		goto L
	}
	aC = aA
M:
	if W != 0 {
		goto N
	}
	aD = aC
O:
	bh = *J(p.Add(a, v(u(c))+64))
	aE = -1
	*J(p.Add(a, v(u(l2))+152)) = aD & (bh ^ aE) & f
	X = *J(p.Add(a, v(u(c))+40))
	if U&1 != 0 {
		goto P
	}
	aF = aE
Q:
	if X != 0 {
		goto R
	}
	aG = aF
S:
	bi = *J(p.Add(a, v(u(c))+32))
	*J(p.Add(a, v(u(l2))+144)) = aG & (bi ^ -1) & f
	aH = aB
	goto o
b:
	a1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1692, 1))) = b(a1)
	bf = *J(p.Add(a, v(u(c))+104))
	A = bf | x
	goto k
e:
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1694, 1))))
	if aZ != 0 {
		goto b
	}
	a0 = i(*B(p.Add(a, v(u(l2))+1693)))
	if a0 != 0 {
		goto b
	}
	be = *J(p.Add(a, v(u(c))+104))
	A = be
	goto k
s:
	if z == 0 {
		goto T
	}
	aX = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1693, 1))) = b(aX)
	*J(p.Add(a, v(u(c))+72)) = z
T:
	if y == 0 {
		goto U
	}
	aY = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1694, 1))) = b(aY)
	*J(p.Add(a, v(u(c))+40)) = y
U:
	if x != 0 {
		goto b
	}
	goto e
H:
	ay = A
	goto I
J:
	az = A
	goto K
L:
	aC = W
	goto M
N:
	aD = W
	goto O
P:
	aF = X
	goto Q
R:
	aG = X
	goto S
}
func Fn28291(m *base.Module, l0 int32) int32 {
	a := m.M
	var al, am, b, U, c, an, ao, l, V, ap, n, W, aq, o, X, f i
	var Y, q, Z, r, ar, s, t, as, w, x, at, au, av, aw, ax, ay i
	var az, aa, aA, aB, d, aC, aD, y, ab, aE, z, ac, aF, A, ad, g i
	var ae, C, af, D, aG, E, F, aH, G, H, aI, aJ, aK, aL, aM, aN i
	var aO, e, aP, aQ, K, ag, aR, L, ah, aS, N, ai, h, aj, O, ak i
	var P, aT, Q, R, aU, S, T, aV, aW, aX, aY, aZ, a0, a1 i
	var a2, a3, a4 j
	_, _, _, _, _, _, _, _, _ = at, aw, ay, aI, aL, aN, aV, aY, a0
	al = 0
	am = m.G0
	b = am - 16
	m.G0 = b
	U = *I(p.Add(a, base.MemoryEA(m, 0, 17708532, 4)))
	if U == al {
		goto e
	}
	c = Fn9626(m, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = 0
	V = Fn64572(m, ao, 65536, l, l)
	a = m.M
	if V == l {
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8))) = 3
f:
	ap = *I(p.Add(a, u(c)))
	n = 0
	W = Fn64572(m, ap, 2, n, n)
	a = m.M
	if W == n {
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8))) = 10526
g:
	aq = *I(p.Add(a, u(c)))
	o = 0
	X = Fn64572(m, aq, 128, o, o)
	a = m.M
	if X == o {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8))) = 743
h:
	f = 26
i:
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[15]))), 0, 1))))
	if Y == 47 {
		goto b
	}
	if Y == 92 {
		goto b
	}
	q = -1
	Z = f + q
	if Z != q {
		f = Z
		goto i
	}
	r = q
j:
	ar = *I(p.Add(a, u(c)))
	s = 0
	t = Fn64572(m, ar, 64, s, s)
	a = m.M
	if t == s {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = 25 - r
	*I(p.Add(a, u(t))) = r + 513255
k:
	as = *I(p.Add(a, u(c)))
	w = 0
	x = Fn64572(m, as, 256, w, w)
	a = m.M
	if x == w {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = 23
	*I(p.Add(a, u(x))) = 225120
l:
	at = Fn9627(m, c, 10526, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto m
	}
	ay = Fn9629(m, c)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aa = 0
	aA = Fn28434(m, aa, aa)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		goto n
	}
	d = Fn9626(m, b)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	y = 0
	ab = Fn64572(m, aD, 65536, y, y)
	a = m.M
	if ab == y {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8))) = 1
o:
	aE = *I(p.Add(a, u(d)))
	z = 0
	ac = Fn64572(m, aE, 2, z, z)
	a = m.M
	if ac == z {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8))) = 10527
p:
	aF = *I(p.Add(a, u(d)))
	A = 0
	ad = Fn64572(m, aF, 128, A, A)
	a = m.M
	if ad == A {
		goto q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8))) = 744
q:
	g = 26
r:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[15]))), 0, 1))))
	if ae == 47 {
		goto c
	}
	if ae == 92 {
		goto c
	}
	C = -1
	af = g + C
	if af != C {
		g = af
		goto r
	}
	D = C
s:
	aG = *I(p.Add(a, u(d)))
	E = 0
	F = Fn64572(m, aG, 64, E, E)
	a = m.M
	if F == E {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = 25 - D
	*I(p.Add(a, u(F))) = D + 513255
t:
	aH = *I(p.Add(a, u(d)))
	G = 0
	H = Fn64572(m, aH, 256, G, G)
	a = m.M
	if H == G {
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4))) = 23
	*I(p.Add(a, u(H))) = 225120
u:
	aI = Fn9627(m, d, 10527, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto v
	}
	aN = Fn9629(m, d)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
n:
	e = Fn9626(m, b)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	K = 0
	ag = Fn64572(m, aQ, 65536, K, K)
	a = m.M
	if ag == K {
		goto w
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8))) = 3
w:
	aR = *I(p.Add(a, u(e)))
	L = 0
	ah = Fn64572(m, aR, 2, L, L)
	a = m.M
	if ah == L {
		goto x
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8))) = 10528
x:
	aS = *I(p.Add(a, u(e)))
	N = 0
	ai = Fn64572(m, aS, 128, N, N)
	a = m.M
	if ai == N {
		goto y
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8))) = 745
y:
	h = 26
z:
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[15]))), 0, 1))))
	if aj == 47 {
		goto d
	}
	if aj == 92 {
		goto d
	}
	O = -1
	ak = h + O
	if ak != O {
		h = ak
		goto z
	}
	P = O
A:
	aT = *I(p.Add(a, u(e)))
	Q = 0
	R = Fn64572(m, aT, 64, Q, Q)
	a = m.M
	if R == Q {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4))) = 25 - P
	*I(p.Add(a, u(R))) = P + 513255
B:
	aU = *I(p.Add(a, u(e)))
	S = 0
	T = Fn64572(m, aU, 256, S, S)
	a = m.M
	if T == S {
		goto C
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4))) = 23
	*I(p.Add(a, u(T))) = 225120
C:
	aV = Fn9627(m, e, 10528, 0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto D
	}
	a0 = Fn9629(m, e)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
e:
	m.G0 = b + 16
	return base.B2i32(U != 0)
a:
	return 0
b:
	r = f
	goto j
m:
	av = i(m.ExcTag)
	a2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aw = Fn9629(m, c)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(a2)
		m.ExcPending = 1
	}
	goto a
c:
	D = g
	goto s
v:
	aK = i(m.ExcTag)
	a3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aL = Fn9629(m, d)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	{
		m.ExcTag = u(aK)
		m.ExcVals[0] = v(a3)
		m.ExcPending = 1
	}
	goto a
d:
	P = h
	goto A
D:
	aX = i(m.ExcTag)
	a4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aY = Fn9629(m, e)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	{
		m.ExcTag = u(aX)
		m.ExcVals[0] = v(a4)
		m.ExcPending = 1
	}
	goto a
}
func Fn28777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var ae, b, af, ag, ah, j, y, z, k, L, e, A, ai, aj, ak, r i
	var al, am, B, s, f, g, C, t, l, N, an, n, ao, ap, c, aq i
	var D, O, ar, E, P, Q, as, at, au, av, aw, R, S, ax, T, ay i
	var az, d, o, U, q, aA, aB, aC, V, aD, W, w, F, G, aE, X i
	var aF, aG, Y, H, aH, Z, aa, ab, ac, J, K, x, ad, aI, h i
	ae = m.G0
	b = ae - 16
	m.G0 = b
	if l0 == 15060140 {
		goto d
	}
	if l3 == 15060140 {
		goto d
	}
	if l0 == l3 {
		goto d
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	ah = Fn9471(m, af, ag)
	a = m.M
	if ah != 0 {
		goto l
	}
d:
	if l6 == 0 {
		goto m
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	if u(j) <= u(l2) {
		goto n
	}
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(l9)), 0, 4))) = l4
	y = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 4))) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4))) = y
	h = y
b:
	m.G0 = b + 16
	return h
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4))) = x
	ad = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 4))) = ad
	if e == ad {
		h = c
		goto b
	}
	aI = *I(p.Add(a, v(u(l0))+84))
	h = aI + c
	goto b
g:
	x = D
	goto c
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l9)), 0, 4))) = K
	h = J - l1
	goto b
f:
	J = o
	K = d
	goto e
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4))) = l4
	*I(p.Add(a, base.MemoryEA(m, v(u(l9)), 0, 4))) = l4
	ac = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 4))) = ac
	h = ac
	goto b
l:
	R = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4))) = R
	*I(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 4))) = R
	if l6 != 0 {
		goto p
	}
	J = l1
	K = l4
	goto e
n:
	if l0 != 15060140 {
		goto q
	}
	if u(l2) < u(l6) {
		goto r
	}
	z = l6
s:
	if u(l5) < u(z) {
		goto t
	}
	k = z
u:
	if k == 0 {
		goto v
	}
	base.MemoryCopy(m, l1, l4, k)
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(l9)), 0, 4))) = l4 + k
	L = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4))) = L
	*I(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 4))) = L
	h = k
	goto b
q:
	e = base.I32_rem_u_s(l5, j)
	if l3 != 15060140 {
		B = l1
		s = l2
		f = l4
		g = l5
		C = l6
		t = j
		goto h
	}
	if e == 0 {
		B = l1
		s = l2
		f = l4
		g = l5
		C = l6
		t = j
		goto h
	}
	A = j - e
	if A == 0 {
		goto w
	}
	base.MemoryFill(m, l1, i(0), A)
w:
	if e == 0 {
		goto x
	}
	base.MemoryCopy(m, l1+A, l4, e)
x:
	ai = *I(p.Add(a, v(u(l0))+84))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 20, 4)))
	r = m.T0[ak].(func(*base.Module, i, i, i, i, i) i)(m, l0, l1, l1+ai, 1, b+12)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *I(p.Add(a, v(u(l0))+84))
	if r != am {
		goto o
	}
	B = l1 + r
	s = l2 - r
	f = l4 + e
	g = l5 - e
	C = l6 + -1
	t = r
h:
	if u(s) < u(g) {
		goto y
	}
	l = g
z:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	if u(N) < 2 {
		n = l
		goto i
	}
	if N != t {
		n = l
		goto i
	}
	an = base.I32_rem_u_s(l, t)
	n = l - an
i:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 20, 4)))
	c = m.T0[ap].(func(*base.Module, i, i, i, i, i) i)(m, l0, f, f+n, C, b+12)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if c == 0 {
		goto j
	}
	if c == 0 {
		goto j
	}
	base.MemoryCopy(m, B, f, c)
j:
	D = f + c
	*I(p.Add(a, base.MemoryEA(m, v(u(l9)), 0, 4))) = D
	O = 0
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if ar == O {
		x = O
		goto c
	}
	E = *I(p.Add(a, v(u(l0))+88))
	if u(E) < 2 {
		goto g
	}
	if u(c) <= u(n-E) {
		goto g
	}
	P = E + c
	if u(g) < u(P) {
		goto A
	}
	Q = P
B:
	as = *I(p.Add(a, v(u(l0))+108))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 20, 4)))
	au = m.T0[at].(func(*base.Module, i, i, i, i, i) i)(m, l0, D, f+Q, 1, b+12)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if u(n) <= u(au+c) {
		x = 0
		goto c
	}
	aw = *I(p.Add(a, u(l9)))
	x = aw
	goto c
r:
	z = l2
	goto s
t:
	k = l5
	goto u
a:
	return 0
y:
	l = s
	goto z
A:
	Q = g
	goto B
p:
	S = l1 + l2
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 36, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 108, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 32, 4)))
	d = l4
	o = l1
	U = l6
C:
	q = m.T0[az].(func(*base.Module, i, i, i, i) i)(m, l3, b+8, d, l4+l5)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if q < 1 {
		goto D
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	w = d + q
	F = aB
k:
	G = m.T0[T].(func(*base.Module, i, i, i, i) i)(m, l0, F, o, S)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if 0 < G {
		Z = G
		goto E
	}
	X = G
F:
	if X != 0 {
		goto f
	}
	aF = *I(p.Add(a, v(u(b))+8))
	if aF == 63 {
		goto f
	}
	aG = *I(p.Add(a, u(l8)))
	if aG != 0 {
		goto G
	}
	*I(p.Add(a, u(l8))) = d
G:
	Y = 63
	*I(p.Add(a, v(u(b))+8)) = Y
	H = m.T0[T].(func(*base.Module, i, i, i, i) i)(m, l0, Y, o, S)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if H < 1 {
		X = H
		goto F
	}
	Z = H
E:
	aa = o + Z
	ab = U + -1
	if ab != 0 {
		d = w
		o = aa
		U = ab
		goto C
	}
	J = aa
	K = w
	goto e
D:
	if q != 0 {
		goto H
	}
	aC = *I(p.Add(a, u(l7)))
	if aC != 0 {
		goto I
	}
	*I(p.Add(a, u(l7))) = d
I:
	V = 63
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = V
	w = d + 1
	F = V
	goto k
H:
	if u(q) < 4294967196 {
		goto f
	}
	aD = *I(p.Add(a, u(l8)))
	if aD != 0 {
		goto J
	}
	*I(p.Add(a, u(l8))) = d
J:
	W = 63
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = W
	w = d - q
	F = W
	goto k
}
func Fn29016(m *base.Module, l0 int32) int32 {
	var ac u
	a := m.M
	var ad, c, D, ae, E, af, ag, ah, ai, aj, ak, al, F, l, am, an i
	var ao, ap, G, aq, H, ar, as, K, at, L, au, d, av, aw, n, N i
	var ax, o, O, e, P, q, ay, az, aA, Q, f, aB, r, s, aC, aD i
	var t, R, h, T, w, V, x, aE, y, z, aF, A, C, aG, aH, aI i
	var aJ, aK, aL, aM, aN, aO, g, aP, W, X, aQ, Y, aR, aS, aT, aU i
	var aV, aW, Z, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 i
	var aa, a8, a9, ab, ba j
	_, _, _, _, _, _, _, _, _ = ag, ak, an, ao, at, aH, aK, aS, aY
	ad = m.G0
	c = ad - 48
	m.G0 = c
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	D = 18367060
	ae = i(*B(p.Add(a, base.MemoryEA(m, 18367060, 0, 1))))
	if ae&15 != 0 {
		goto h
	}
	E = 0
	af = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, D, i(4), 4))), base.Ui32(E), base.Ui32(i(10))))
	if af == E {
		goto i
	}
h:
	ag = Fn9547(m, D, 0)
	a = m.M
i:
	ah = 1
	*B(p.Add(a, base.MemoryEA(m, 0, 18367148, 1))) = b(ah)
	ai = 18367088
	aj = *I(p.Add(a, base.MemoryEA(m, 18367088, 0, 4)))
	if aj != 0 {
		goto j
	}
	ak = Fn9521(m, ai, 1)
	a = m.M
k:
	ao = Fn9550(m, 18367060)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = 1
	*U(p.Add(a, v(u(c))+40)) = u(aa)
	ap = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17704340), 4)))))
	if ap != 0 {
		goto b
	}
l:
	G = -1
	aq = Fn9072(m, c+40, 1, G)
	a = m.M
	if G < aq {
		goto m
	}
	H = m.G4
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if ar == 27 {
		goto b
	}
	as = 0
	K = 1
	at = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, as, i(18367140), 4))), base.Ui32(K)))
	L = *I(p.Add(a, k[16]))
	*I(p.Add(a, k[16])) = L + K
	if L != 0 {
		goto b
	}
	au = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17704340), 4)))))
	if au != 0 {
		goto b
	}
	d = Fn9626(m, c+24)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	n = 0
	N = Fn64572(m, aw, 65536, n, n)
	a = m.M
	if N == n {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = 1
n:
	ax = *I(p.Add(a, u(d)))
	o = 0
	O = Fn64572(m, ax, 2, o, o)
	a = m.M
	if O == o {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = 10282
o:
	e = 0
p:
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[17]))), 0, 1))))
	if P == 47 {
		goto d
	}
	if P == 92 {
		goto d
	}
	e = e + -1
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	a4 = i(m.ExcTag)
	ba = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 19, 1))))
	if -1 < a5 {
		goto r
	}
	a6 = *I(p.Add(a, v(u(l0))+8))
	a7 = *I(p.Add(a, v(u(l0))+16))
	Fn9018(m, a6, a7&2147483647)
	a = m.M
r:
	Fn9018(m, l0, 20)
	a = m.M
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(ba)
		m.ExcPending = 1
	}
	return 0
j:
	al = *I(p.Add(a, base.MemoryEA(m, 18367088, 12, 4)))
	if al == 0 {
		goto s
	}
	F = 18367096
t:
	ac++
	if ac&16383 == 0 {
		base.SpinRelax()
	}
	l = *I(p.Add(a, base.MemoryEA(m, 18367096, 0, 4)))
	am = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, F, i(0), 4))), base.Ui32(l), base.Ui32(l+1)))
	if l != am {
		goto t
	}
	an = Fn9368(m, F, 1)
	a = m.M
s:
	goto k
b:
	a0 = *I(p.Add(a, k[18]))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 92, 4)))
	m.T0[a1].(func(*base.Module))(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Fn52239(m, 0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto q
u:
	aY = Fn9629(m, d)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
m:
	aM = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17704340), 4)))))
	if aM != 0 {
		goto b
	}
	*J(p.Add(a, v(u(c))+16)) = aa
	a9 = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, v(u(c))+8)) = a9
	aN = Fn29017(m, c+8, c+24)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		goto e
	}
	g = Fn9013(m, 32, 9685386)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	ab = *J(p.Add(a, v(u(c))+24))
	if g != 0 {
		goto v
	}
	W = base.I32_wrap_i64(ab)
	X = Fn9147(m, W, 3)
	a = m.M
	if X != 0 {
		goto w
	}
x:
	Y = Fn9118(m, W)
	a = m.M
	if Y != 0 {
		goto y
	}
z:
	aS = 0
	aT = *I(p.Add(a, k[19]))
	*I(p.Add(a, k[19])) = aT + 1
	goto b
d:
	q = 0
	if e != -23 {
		f = q
		goto c
	}
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[20]))), 0, 1))))
	if ay != 112 {
		f = q
		goto c
	}
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[21]))), 0, 1))))
	if az != 108 {
		f = q
		goto c
	}
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[22]))), 0, 1))))
	if aA == 95 {
		goto A
	}
	Q = 0
B:
	f = Q
c:
	if f == 0 {
		goto f
	}
	aB = *I(p.Add(a, u(d)))
	r = 0
	s = Fn64572(m, aB, 512, r, r)
	a = m.M
	if s == r {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = f
	aC = Fn9478(m, f)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4))) = aC
f:
	aD = *I(p.Add(a, u(d)))
	t = 0
	R = Fn64572(m, aD, 128, t, t)
	a = m.M
	if R == t {
		goto C
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8))) = 1097
C:
	h = 50
D:
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[23]))), 0, 1))))
	if T == 47 {
		goto g
	}
	if T == 92 {
		goto g
	}
	w = -1
	V = h + w
	if V != w {
		h = V
		goto D
	}
	x = w
E:
	aE = *I(p.Add(a, u(d)))
	y = 0
	z = Fn64572(m, aE, 64, y, y)
	a = m.M
	if z == y {
		goto F
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))) = 49 - x
	*I(p.Add(a, u(z))) = x + 510710
F:
	aF = *I(p.Add(a, u(d)))
	A = 0
	C = Fn64572(m, aF, 256, A, A)
	a = m.M
	if C == A {
		goto G
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = 19
	*I(p.Add(a, u(C))) = 93579
G:
	aG = *I(p.Add(a, u(H)))
	*I(p.Add(a, u(c))) = aG
	aH = Fn9627(m, d, 10282, c)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto H
	}
	goto u
A:
	Q = 305676
	goto B
H:
	aJ = i(m.ExcTag)
	a8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aK = Fn9629(m, d)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	{
		m.ExcTag = u(aJ)
		m.ExcVals[0] = v(a8)
		m.ExcPending = 1
	}
	goto a
g:
	x = h
	goto E
e:
	Z = 0
	aX = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, Z, i(17704340), 4)))))
	if aX == Z {
		goto l
	}
	goto b
v:
	aU = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 1))) = b(aU)
	*J(p.Add(a, v(u(g))+16)) = ab
	*I(p.Add(a, u(g))) = 10839616
	*J(p.Add(a, v(u(g))+8)) = 0
	aV = *I(p.Add(a, k[24]))
	Fn16275(m, aV, g)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto e
w:
	aQ = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aQ+28)), 0, 4))) = X
	goto x
y:
	aR = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aR+28)), 0, 4))) = Y
	goto z
}
func Fn29055(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, c, Z, aa, o, ab, r, ac, ad, ae, af, ag, ah, ai, y, z i
	var aj, D, ak, al, am, an, ao, E, ap, aq, ar, as, A, at, s, au i
	var av, aw, ax, ay, az, aA, F, G, K, C, aB, aC, aD, aE, aF, d i
	var aG, L, w, aH, aI, aJ, N, O, aK, aL, e, aM, aN, aO, aP, P i
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, Q, R, aZ, q, a0, a1, a2 i
	var a3, f, a4, a5, a6, g, a7, a8, a9, ba, t, x, bb, bc, bd, be i
	var bf, l i
	var S, T, U, V, W, X, n, bg, bh, bi, bj, bk, bl, bm, bn, bo j
	var bp j
	_, _, _, _ = a0, a2, a5, bb
	Y = m.G0
	c = Y - 112
	m.G0 = c
	Z = Fn29066(m, l1, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		g = 0
		goto b
	}
	o = 1
	if Z != 0 {
		l = o
		goto c
	}
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 1))))
	if ab != 0 {
		l = o
		goto c
	}
	r = 0
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	ad = Fn15060(m, l0, 67108864, ac, r, r, r, r)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		g = r
		goto b
	}
	if ad != 0 {
		l = o
		goto c
	}
	af = *I(p.Add(a, v(u(l1))+28))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	ah = Fn23147(m, l0, 8, af, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		g = r
		goto b
	}
	if ah != 0 {
		l = o
		goto c
	}
	y = l1 + 28
	z = l1 + 36
	if l2 == 0 {
		goto g
	}
	aj = 0
	D = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	S = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	T = 32
	U = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 112, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 12, 4)))
	am = m.T0[al].(func(*base.Module, i, i, i, i, i) i)(m, D, base.I32_wrap_i64(S), base.I32_wrap_i64(j(v(S)>>(uint(T)%64))), base.I32_wrap_i64(U), base.I32_wrap_i64(j(v(U)>>(uint(T)%64))))
	a = m.M
	an = m.ExcPending
	if an != 0 {
		g = aj
		goto b
	}
	if am != 0 {
		goto h
	}
	ao = 0
	E = *I(p.Add(a, k[25]))
	V = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	W = 32
	X = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 112, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 12, 4)))
	ar = m.T0[aq].(func(*base.Module, i, i, i, i, i) i)(m, E, base.I32_wrap_i64(V), base.I32_wrap_i64(j(v(V)>>(uint(W)%64))), base.I32_wrap_i64(X), base.I32_wrap_i64(j(v(X)>>(uint(W)%64))))
	a = m.M
	as = m.ExcPending
	if as != 0 {
		g = ao
		goto b
	}
	if ar != 0 {
		goto h
	}
	A = 0
	Fn52178(m, 1551, A, A)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		g = A
		goto b
	}
	l = o
c:
	m.G0 = c + 112
	return l
e:
	bb = Fn46843(m, c+64)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto f
	}
	*I(p.Add(a, v(u(l0))+1640)) = K
	if F != 2 {
		goto i
	}
	*I(p.Add(a, v(u(l0))+v(k[26]))) = 2
i:
	if t == 0 {
		l = x
		goto c
	}
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 4, 4)))
	m.T0[be].(func(*base.Module, i))(m, t)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto f
	}
	l = x
	goto c
b:
	a7 = i(m.ExcTag)
	bp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if g == 0 {
		goto j
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 4, 4)))
	m.T0[a9].(func(*base.Module, i))(m, g)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto f
	}
j:
	{
		m.ExcTag = u(a7)
		m.ExcVals[0] = v(bp)
		m.ExcPending = 1
	}
f:
	return 0
g:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5180, 4)))
	G = 1
	*I(p.Add(a, v(u(l0))+v(k[26]))) = G
	K = *I(p.Add(a, v(u(l0))+1640))
	*I(p.Add(a, v(u(l0))+1640)) = G
	C = *I(p.Add(a, v(u(l0))+1028))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = C
	base.MemoryFill(m, c+68, i(0), i(40))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = aB
	*I(p.Add(a, v(u(C))+184)) = c + 64
	aC = Fn29068(m, l0, l1, l2, l3)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		f = 0
		goto a
	}
	if aC != 0 {
		q = 0
		goto d
	}
	aE = 0
	aF = *I(p.Add(a, base.MemoryEA(m, 0, 18367208, 4)))
	if aF == 2 {
		e = aE
		goto k
	}
	d = Fn9012(m, 152)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		f = 0
		goto a
	}
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8))) = n
	*J(p.Add(a, v(u(d))+16)) = 1099511628032
	L = 18399584
	*I(p.Add(a, v(u(d))+12)) = L
	*I(p.Add(a, v(u(d))+8)) = L
	w = 0
	*I(p.Add(a, v(u(d))+4)) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 68, 4))) = w
	*I(p.Add(a, v(u(d))+36)) = 4192
	*J(p.Add(a, v(u(d))+44)) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 8))) = n
	*J(p.Add(a, v(u(d))+72)) = 4294967297
	*I(p.Add(a, u(d))) = 10839732
	*B(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 1))) = b(w)
	aH = *I(p.Add(a, k[27]))
	*I(p.Add(a, v(u(d))+40)) = aH
	*J(p.Add(a, base.MemoryEA(m, v(u(d+52)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(d+96)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(d+104)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(d+112)), 0, 8))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 4))) = w
	*B(p.Add(a, v(u(d))+140)) = b(w)
	*J(p.Add(a, v(u(d))+128)) = n
	aI = 1
	*B(p.Add(a, v(u(d))+122)) = b(aI)
	aJ = 257
	*H(p.Add(a, v(u(d))+120)) = h(aJ)
	if l2 != 0 {
		goto l
	}
	N = y
m:
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
	*J(p.Add(a, v(u(c))+56)) = bg
	if l3 != 0 {
		goto n
	}
	O = z
o:
	bh = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8)))
	*J(p.Add(a, v(u(c))+48)) = bh
	bi = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, v(u(c))+24)) = bi
	bj = *J(p.Add(a, v(u(c))+48))
	*J(p.Add(a, v(u(c))+16)) = bj
	aK = Fn29071(m, l0, c+24, c+16, d)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		f = d
		goto a
	}
	if aK != 0 {
		q = d
		goto d
	}
	e = d
k:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	Fn43759(m, l0, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		f = e
		goto a
	}
	if l2 == 0 {
		goto p
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	Fn43759(m, l0, aO)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		f = e
		goto a
	}
p:
	P = 1
	aQ = *I(p.Add(a, v(u(l0))+1032))
	aR = *I(p.Add(a, v(u(l0))+1036))
	aS = Fn26993(m, l0, P, aQ, aR, P)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		f = e
		goto a
	}
	if aS != 0 {
		q = e
		goto d
	}
	aU = Fn28316(m, l0, 0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		f = e
		goto a
	}
	if aU != 0 {
		q = e
		goto d
	}
	aW = Fn28312(m, l0, 0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		f = e
		goto a
	}
	if aW != 0 {
		q = e
		goto d
	}
	aY = 0
	Q = *I(p.Add(a, k[28]))
	if Q != 0 {
		goto q
	}
	t = e
	x = aY
	goto e
h:
	s = 0
	au = *I(p.Add(a, u(l2)))
	av = Fn15060(m, l0, 67108864, au, s, s, s, s)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		g = s
		goto b
	}
	if av != 0 {
		l = o
		goto c
	}
	ax = *I(p.Add(a, u(l2)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	az = Fn23147(m, l0, 8, ax, ay)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		g = s
		goto b
	}
	if az != 0 {
		l = o
		goto c
	}
	goto g
r:
	t = q
	x = 1
	goto e
a:
	a4 = i(m.ExcTag)
	bo = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a5 = Fn46843(m, c+64)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		g = f
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1640, 4))) = K
	if F != 2 {
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5180, 4))) = 2
s:
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bo)
		m.ExcPending = 1
	}
	g = f
	goto b
d:
	a0 = Fn28317(m, l0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		f = q
		goto a
	}
	a2 = Fn28314(m, l0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		f = q
		goto a
	}
	goto r
l:
	N = l2
	goto m
n:
	O = l3
	goto o
q:
	if e == 0 {
		R = 0
		t = R
		x = R
		goto e
	}
	bk = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, v(u(c))+40)) = bk
	bl = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, v(u(c))+32)) = bl
	bm = *J(p.Add(a, v(u(c))+40))
	*J(p.Add(a, v(u(c))+8)) = bm
	bn = *J(p.Add(a, v(u(c))+32))
	*J(p.Add(a, u(c))) = bn
	Fn29106(m, Q, l0, c+8, c, e)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		f = e
		goto a
	}
	t = 0
	x = 0
	goto e
}
func Fn30048(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bF, b, ay, bG, az, bH, bI, a4, aA, bJ, bK, F, aB, bL, bM, G i
	var aC, bN, bO, H, aD, bP, bQ, I, aE, bR, bS, K, aF, bT, bU, L i
	var aG, bV, W, bW, N, aH, bX, bY, a5, aI, bZ, b0, a6, aJ, b1, aK i
	var b2, aL, b3, b4, a7, aM, b5, b6, a8, aN, b7, aO, a9, ba, X, O i
	var Y, b8, P, aP, b9, ca, bb, aQ, cb, aR, bc, bd, Z, Q, aa, cc i
	var R, aS, cd, be, bf i
	var ab, ac, bg, bh, aT, bi, aU j
	var bj, ce, cf, cg, o, ch, ad, ae, ci, cj, ck, cl, h, cm, af, ag d
	var cn, co, cp, cq, q, r, cr, ah, ai, cs, ct, cu, cv, y, s, cw d
	var aj, ak, cx, cy, cz, cA, x, cB, al, am, cC, cD, cE, cF, k, cG d
	var an, ao, cH, cI, cJ, cK, c, aV, e, bk, w, bl, t, bm, bn, bo d
	var l, aW, ap, bp, bq, f, cL, aq, ar, cM, cN, cO, cP, z, br, bs d
	var bt, bu, bv, cQ, bw, aX, cR, bx, cS, aY, cT, S, cU, cV, cW, T d
	var cX, aZ, g, C, cY, as, at, cZ, c0, c1, c2, A, a0, a1, a2, c3 d
	var U, c4, c5, c6, V, c7, a3, n, E, c8, au, av, c9, da, db, dc d
	var B, by, dd, bz, aw, bA, de, bB, bC, bD, bE, ax d
	bF = m.G0
	b = bF - 64
	m.G0 = b
	ab = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = ab
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = ab
	ay = 16
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+ay)), 0, 8))) = ab
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = ab
	bG = m.G0
	az = bG - ay
	m.G0 = az
	bH = Fn29441(m, l1, l3, az+15)
	a = m.M
	m.G0 = az + ay
	if bH == 0 {
		goto u
	}
	bI = m.G0
	a4 = 16
	aA = bI - a4
	m.G0 = aA
	bJ = Fn29441(m, l2, l4, aA+15)
	a = m.M
	m.G0 = aA + a4
	if bJ != 0 {
		goto l
	}
u:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = 0
	*J(p.Add(a, v(u(b))+48)) = 4607182418800017408
	bj = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	ce = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 8)))
	cf = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	cg = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	bK = m.G0
	F = bK - 16
	m.G0 = F
	aB = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(o))>>32)) & 2147483647
	if 1072243195 < u(aB) {
		goto v
	}
	if u(aB) < 1045430272 {
		h = o
		goto c
	}
	ch = Fn11985(m, o, d(0), 0)
	a = m.M
	h = ch
c:
	m.G0 = F + 16
	*D(p.Add(a, v(u(b))+40)) = h
	bM = m.G0
	G = bM - 16
	m.G0 = G
	aC = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(o))>>32)) & 2147483647
	if 1072243195 < u(aC) {
		goto w
	}
	if u(aC) < 1044816030 {
		q = d(1)
		goto d
	}
	cm = Fn11982(m, o, d(0))
	a = m.M
	q = cm
d:
	m.G0 = G + 16
	*D(p.Add(a, v(u(b))+32)) = q
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	bO = m.G0
	H = bO - 16
	m.G0 = H
	aD = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(r))>>32)) & 2147483647
	if 1072243195 < u(aD) {
		goto x
	}
	if u(aD) < 1044816030 {
		y = d(1)
		goto e
	}
	cr = Fn11982(m, r, d(0))
	a = m.M
	y = cr
e:
	m.G0 = H + 16
	*D(p.Add(a, v(u(b))+24)) = y
	s = base.F64_sub(cf, cg)
	bQ = m.G0
	I = bQ - 16
	m.G0 = I
	aE = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(s))>>32)) & 2147483647
	if 1072243195 < u(aE) {
		goto y
	}
	if u(aE) < 1044816030 {
		x = d(1)
		goto f
	}
	cw = Fn11982(m, s, d(0))
	a = m.M
	x = cw
f:
	m.G0 = I + 16
	bS = m.G0
	K = bS - 16
	m.G0 = K
	aF = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(r))>>32)) & 2147483647
	if 1072243195 < u(aF) {
		goto z
	}
	if u(aF) < 1045430272 {
		k = r
		goto g
	}
	cB = Fn11985(m, r, d(0), 0)
	a = m.M
	k = cB
g:
	m.G0 = K + 16
	bU = m.G0
	L = bU - 16
	m.G0 = L
	aG = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(s))>>32)) & 2147483647
	if 1072243195 < u(aG) {
		goto A
	}
	if u(aG) < 1045430272 {
		c = s
		goto h
	}
	cG = Fn11985(m, s, d(0), 0)
	a = m.M
	c = cG
h:
	m.G0 = L + 16
	aV = base.F64_add(base.F64_mul(h, k), base.F64_mul(x, base.F64_mul(q, y)))
	if base.F64_lt(aV, d(-1)) != 0 {
		e = d(-1)
		goto p
	}
	if base.F64_gt(aV, d(1)) == 0 {
		e = aV
		goto p
	}
	e = d(1)
p:
	ac = base.I64_reinterpret_f64(e)
	W = base.I32_wrap_i64(j(v(ac)>>32)) & 2147483647
	if u(W) < 1072693248 {
		goto B
	}
	if W+-1072693248|base.I32_wrap_i64(ac) != 0 {
		goto C
	}
	if -1 < ac {
		goto D
	}
	bk = d(3.141592653589793)
E:
	f = bk
m:
	bW = m.G0
	N = bW - 16
	m.G0 = N
	aH = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(aH) {
		goto F
	}
	if u(aH) < 1045430272 {
		z = f
		goto i
	}
	cL = Fn11985(m, f, d(0), 0)
	a = m.M
	z = cL
i:
	m.G0 = N + 16
	*D(p.Add(a, v(u(b))+16)) = z
	br = d(1)
	*D(p.Add(a, v(u(b))+8)) = base.F64_sub(br, e)
	*D(p.Add(a, u(b))) = base.F64_add(e, br)
	bs = base.F64_mul(z, d(3))
	bt = base.F64_add(h, k)
	bu = base.F64_sub(h, k)
	bv = d(0)
	bY = m.G0
	a5 = 16
	aI = bY - a5
	m.G0 = aI
	bZ = Fn29441(m, b+8, b+56, aI+15)
	a = m.M
	m.G0 = aI + a5
	if bZ != 0 {
		bw = bv
		goto G
	}
	cQ = *D(p.Add(a, v(u(b))+8))
	bw = base.F64_div(base.F64_add(f, bs), cQ)
G:
	aX = base.F64_div(base.F64_sub(bj, ce), bj)
	b0 = m.G0
	a6 = 16
	aJ = b0 - a6
	m.G0 = aJ
	b1 = Fn29441(m, b, b+56, aJ+15)
	a = m.M
	m.G0 = aJ + a6
	if b1 != 0 {
		bx = bv
		goto H
	}
	cR = *D(p.Add(a, u(b)))
	bx = base.F64_div(base.F64_sub(f, bs), cR)
H:
	cS = *D(p.Add(a, u(l5)))
	*D(p.Add(a, u(l0))) = base.F64_mul(cS, base.F64_add(f, base.F64_mul(base.F64_mul(aX, d(-0.25)), base.F64_add(base.F64_mul(bw, base.F64_mul(bu, bu)), base.F64_mul(base.F64_mul(bt, bt), bx)))))
	aK = 16
	b2 = m.G0
	aL = b2 - aK
	m.G0 = aL
	b3 = Fn29441(m, b+aK, b+56, aL+15)
	a = m.M
	m.G0 = aL + aK
	if b3 == 0 {
		goto I
	}
	if base.F64_ge(e, d(0)) == 0 {
		goto J
	}
	bg = 0
	*J(p.Add(a, v(u(l0))+8)) = bg
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = bg
l:
	m.G0 = b + 64
	return
v:
	if !(u(aB) < 2146435072) {
		h = base.F64_sub(o, o)
		goto c
	}
	bL = Fn11984(m, o, F)
	a = m.M
	ad = *D(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8)))
	ae = *D(p.Add(a, u(F)))
	switch bL & 3 {
	default:
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		goto M
	}
	ci = Fn11985(m, ae, ad, 1)
	a = m.M
	h = ci
	goto c
M:
	cl = Fn11982(m, ae, ad)
	a = m.M
	h = base.F64_neg(cl)
	goto c
L:
	ck = Fn11985(m, ae, ad, 1)
	a = m.M
	h = base.F64_neg(ck)
	goto c
K:
	cj = Fn11982(m, ae, ad)
	a = m.M
	h = cj
	goto c
w:
	if !(u(aC) < 2146435072) {
		q = base.F64_sub(o, o)
		goto d
	}
	bN = Fn11984(m, o, G)
	a = m.M
	af = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 8)))
	ag = *D(p.Add(a, u(G)))
	switch bN & 3 {
	default:
	case 1:
		goto N
	case 2:
		goto O
	case 3:
		goto P
	}
	cn = Fn11982(m, ag, af)
	a = m.M
	q = cn
	goto d
P:
	cq = Fn11985(m, ag, af, 1)
	a = m.M
	q = cq
	goto d
O:
	cp = Fn11982(m, ag, af)
	a = m.M
	q = base.F64_neg(cp)
	goto d
N:
	co = Fn11985(m, ag, af, 1)
	a = m.M
	q = base.F64_neg(co)
	goto d
x:
	if !(u(aD) < 2146435072) {
		y = base.F64_sub(r, r)
		goto e
	}
	bP = Fn11984(m, r, H)
	a = m.M
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 8)))
	ai = *D(p.Add(a, u(H)))
	switch bP & 3 {
	default:
	case 1:
		goto Q
	case 2:
		goto R
	case 3:
		goto S
	}
	cs = Fn11982(m, ai, ah)
	a = m.M
	y = cs
	goto e
S:
	cv = Fn11985(m, ai, ah, 1)
	a = m.M
	y = cv
	goto e
R:
	cu = Fn11982(m, ai, ah)
	a = m.M
	y = base.F64_neg(cu)
	goto e
Q:
	ct = Fn11985(m, ai, ah, 1)
	a = m.M
	y = base.F64_neg(ct)
	goto e
y:
	if !(u(aE) < 2146435072) {
		x = base.F64_sub(s, s)
		goto f
	}
	bR = Fn11984(m, s, I)
	a = m.M
	aj = *D(p.Add(a, base.MemoryEA(m, v(u(I)), 8, 8)))
	ak = *D(p.Add(a, u(I)))
	switch bR & 3 {
	default:
	case 1:
		goto T
	case 2:
		goto U
	case 3:
		goto V
	}
	cx = Fn11982(m, ak, aj)
	a = m.M
	x = cx
	goto f
V:
	cA = Fn11985(m, ak, aj, 1)
	a = m.M
	x = cA
	goto f
U:
	cz = Fn11982(m, ak, aj)
	a = m.M
	x = base.F64_neg(cz)
	goto f
T:
	cy = Fn11985(m, ak, aj, 1)
	a = m.M
	x = base.F64_neg(cy)
	goto f
z:
	if !(u(aF) < 2146435072) {
		k = base.F64_sub(r, r)
		goto g
	}
	bT = Fn11984(m, r, K)
	a = m.M
	al = *D(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 8)))
	am = *D(p.Add(a, u(K)))
	switch bT & 3 {
	default:
	case 1:
		goto W
	case 2:
		goto X
	case 3:
		goto Y
	}
	cC = Fn11985(m, am, al, 1)
	a = m.M
	k = cC
	goto g
Y:
	cF = Fn11982(m, am, al)
	a = m.M
	k = base.F64_neg(cF)
	goto g
X:
	cE = Fn11985(m, am, al, 1)
	a = m.M
	k = base.F64_neg(cE)
	goto g
W:
	cD = Fn11982(m, am, al)
	a = m.M
	k = cD
	goto g
A:
	if !(u(aG) < 2146435072) {
		c = base.F64_sub(s, s)
		goto h
	}
	bV = Fn11984(m, s, L)
	a = m.M
	an = *D(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 8)))
	ao = *D(p.Add(a, u(L)))
	switch bV & 3 {
	default:
	case 1:
		goto Z
	case 2:
		goto aa
	case 3:
		goto ab
	}
	cH = Fn11985(m, ao, an, 1)
	a = m.M
	c = cH
	goto h
ab:
	cK = Fn11982(m, ao, an)
	a = m.M
	c = base.F64_neg(cK)
	goto h
aa:
	cJ = Fn11985(m, ao, an, 1)
	a = m.M
	c = base.F64_neg(cJ)
	goto h
Z:
	cI = Fn11982(m, ao, an)
	a = m.M
	c = cI
	goto h
B:
	if 1071644671 < u(W) {
		goto ac
	}
	if u(W) < 1012924417 {
		bq = d(1.5707963267948966)
		goto q
	}
	w = base.F64_mul(e, e)
	f = base.F64_add(base.F64_sub(base.F64_sub(d(6.123233995736766e-17), base.F64_mul(e, base.F64_div(base.F64_mul(w, base.F64_add(base.F64_mul(w, base.F64_add(base.F64_mul(w, base.F64_add(base.F64_mul(w, base.F64_add(base.F64_mul(w, base.F64_add(base.F64_mul(w, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(w, base.F64_add(base.F64_mul(w, base.F64_add(base.F64_mul(w, base.F64_add(base.F64_mul(w, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1))))), e), d(1.5707963267948966))
	goto m
C:
	f = base.F64_div(d(0), base.F64_sub(e, e))
	goto m
D:
	bk = d(0)
	goto E
q:
	f = bq
	goto m
ac:
	if !(-1 < ac) {
		bl = d(1)
		t = base.F64_mul(base.F64_add(e, bl), d(0.5))
		bm = base.F64_sqrt(t)
		bn = base.F64_sub(d(1.5707963267948966), base.F64_add(bm, base.F64_add(base.F64_mul(bm, base.F64_div(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), bl))), d(-6.123233995736766e-17))))
		f = base.F64_add(bn, bn)
		goto m
	}
	bo = d(1)
	l = base.F64_mul(base.F64_sub(bo, e), d(0.5))
	aW = base.F64_sqrt(l)
	ap = base.F64_reinterpret_i64(base.I64_reinterpret_f64(aW) & -4294967296)
	bp = base.F64_add(base.F64_add(base.F64_mul(base.F64_div(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), bo)), aW), base.F64_div(base.F64_sub(l, base.F64_mul(ap, ap)), base.F64_add(aW, ap))), ap)
	bq = base.F64_add(bp, bp)
	goto q
F:
	if !(u(aH) < 2146435072) {
		z = base.F64_sub(f, f)
		goto i
	}
	bX = Fn11984(m, f, N)
	a = m.M
	aq = *D(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 8)))
	ar = *D(p.Add(a, u(N)))
	switch bX & 3 {
	default:
	case 1:
		goto ad
	case 2:
		goto ae
	case 3:
		goto af
	}
	cM = Fn11985(m, ar, aq, 1)
	a = m.M
	z = cM
	goto i
af:
	cP = Fn11982(m, ar, aq)
	a = m.M
	z = base.F64_neg(cP)
	goto i
ae:
	cO = Fn11985(m, ar, aq, 1)
	a = m.M
	z = base.F64_neg(cO)
	goto i
ad:
	cN = Fn11982(m, ar, aq)
	a = m.M
	z = cN
	goto i
I:
	*J(p.Add(a, v(u(b))+8)) = 0
	b6 = m.G0
	a8 = 16
	aN = b6 - a8
	m.G0 = aN
	b7 = Fn29441(m, b+24, b+56, aN+15)
	a = m.M
	m.G0 = aN + a8
	if b7 == 0 {
		goto ag
	}
	aY = d(0)
	if base.F64_lt(k, aY) != 0 {
		goto ah
	}
	a0 = d(0)
	a1 = aY
r:
	ca = m.G0
	bb = 16
	aQ = ca - bb
	m.G0 = aQ
	cb = Fn29441(m, b+32, b+56, aQ+15)
	a = m.M
	m.G0 = aQ + bb
	if cb != 0 {
		by = d(0)
		goto ai
	}
	a2 = *D(p.Add(a, v(u(b))+24))
	c3 = *D(p.Add(a, v(u(b))+32))
	U = base.F64_sub(base.F64_mul(a2, base.F64_div(h, c3)), base.F64_mul(k, x))
	if base.F64_eq(U, U)&base.F64_eq(c, c) != 0 {
		goto aj
	}
	n = base.F64_add(c, U)
a:
	E = base.F64_add(n, n)
	cc = m.G0
	R = cc - 16
	m.G0 = R
	aS = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(E))>>32)) & 2147483647
	if 1072243195 < u(aS) {
		goto ak
	}
	if u(aS) < 1045430272 {
		B = E
		goto j
	}
	c8 = Fn11985(m, E, d(0), 0)
	a = m.M
	B = c8
j:
	m.G0 = R + 16
	by = base.F64_mul(base.F64_mul(base.F64_mul(aX, d(0.5)), base.F64_mul(a2, a2)), B)
ai:
	dd = *D(p.Add(a, v(u(b))+16))
	bz = base.F64_sub(base.F64_mul(by, base.F64_div(f, dd)), a1)
	*D(p.Add(a, u(b))) = bz
	*D(p.Add(a, v(u(l0))+8)) = base.F64_sub(a0, bz)
	be = 8
	bf = l0 + be
	aw = *D(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 8)))
	bA = *D(p.Add(a, u(b)))
	de = *D(p.Add(a, base.MemoryEA(m, v(u(b+be)), 0, 8)))
	if base.F64_ge(de, d(0)) == 0 {
		goto al
	}
	if base.F64_ge(bA, d(0)) == 0 {
		goto am
	}
	bB = d(0)
	if base.F64_lt(aw, bB) != 0 {
		ax = bB
		goto n
	}
o:
	goto l
J:
	b4 = m.G0
	a7 = 16
	aM = b4 - a7
	m.G0 = aM
	b5 = Fn29441(m, b+40, b+48, aM+15)
	a = m.M
	m.G0 = aM + a7
	if b5 == 0 {
		*J(p.Add(a, v(u(l0))+16)) = 4614256656552045848
		*J(p.Add(a, v(u(l0))+8)) = 0
		goto l
	}
	*J(p.Add(a, v(u(l0))+16)) = 0
	*J(p.Add(a, v(u(l0))+8)) = 4614256656552045848
	goto l
ag:
	cT = *D(p.Add(a, v(u(b))+24))
	S = base.F64_sub(base.F64_mul(q, base.F64_div(k, cT)), base.F64_mul(h, x))
	if base.F64_eq(S, S)&base.F64_eq(c, c) != 0 {
		goto an
	}
	g = base.F64_add(c, S)
b:
	*D(p.Add(a, v(u(b))+8)) = g
	C = base.F64_add(g, g)
	b8 = m.G0
	P = b8 - 16
	m.G0 = P
	aP = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(C))>>32)) & 2147483647
	if 1072243195 < u(aP) {
		goto ao
	}
	if u(aP) < 1045430272 {
		A = C
		goto k
	}
	cY = Fn11985(m, C, d(0), 0)
	a = m.M
	A = cY
k:
	m.G0 = P + 16
	a0 = g
	a1 = base.F64_mul(base.F64_mul(base.F64_mul(aX, d(0.5)), base.F64_mul(q, q)), A)
	goto r
ah:
	*J(p.Add(a, v(u(b))+8)) = 4614256656552045848
	a0 = d(3.141592653589793)
	a1 = aY
	goto r
an:
	bh = base.I64_reinterpret_f64(S)
	aO = base.I32_wrap_i64(j(v(bh) >> 32))
	a9 = base.I32_wrap_i64(bh)
	if aO+-1072693248|a9 == 0 {
		cU = Fn11980(m, c)
		a = m.M
		g = cU
		goto b
	}
	ba = i(u(aO)>>30) & 2
	aT = base.I64_reinterpret_f64(c)
	X = ba | base.I32_wrap_i64(j(v(aT)>>63))
	O = base.I32_wrap_i64(j(v(aT)>>32)) & 2147483647
	if O|base.I32_wrap_i64(aT) != 0 {
		goto ap
	}
	switch X {
	default:
		aZ = c
	case 2:
		goto aq
	case 3:
		goto ar
	}
s:
	g = aZ
	goto b
ap:
	Y = aO & 2147483647
	if Y|a9 != 0 {
		goto as
	}
	g = base.F64_copysign(d(1.5707963267948966), c)
	goto b
ar:
	g = d(-3.141592653589793)
	goto b
aq:
	g = d(3.141592653589793)
	goto b
as:
	if Y != 2146435072 {
		goto at
	}
	if O == 2146435072 {
		cV = *D(p.Add(a, base.MemoryEA(m, v(u(X<<3)), 9826144, 8)))
		g = cV
		goto b
	}
	cX = *D(p.Add(a, base.MemoryEA(m, v(u(X<<3)), 9826176, 8)))
	aZ = cX
	goto s
at:
	if O == 2146435072 {
		goto au
	}
	if u(O) <= u(Y+67108864) {
		goto av
	}
au:
	g = base.F64_copysign(d(1.5707963267948966), c)
	goto b
av:
	if ba == 0 {
		goto aw
	}
	if u(O+67108864) < u(Y) {
		T = d(0)
		goto ax
	}
aw:
	cW = Fn11980(m, base.F64_abs(base.F64_div(c, S)))
	a = m.M
	T = cW
ax:
	switch X {
	default:
		aZ = T
		goto s
	case 1:
		goto ay
	case 2:
		goto az
	case 3:
	}
	g = base.F64_add(base.F64_add(T, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto b
az:
	g = base.F64_sub(d(3.141592653589793), base.F64_add(T, d(-1.2246467991473532e-16)))
	goto b
ay:
	g = base.F64_neg(T)
	goto b
ao:
	if !(u(aP) < 2146435072) {
		A = base.F64_sub(C, C)
		goto k
	}
	b9 = Fn11984(m, C, P)
	a = m.M
	as = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 8)))
	at = *D(p.Add(a, u(P)))
	switch b9 & 3 {
	default:
	case 1:
		goto aA
	case 2:
		goto aB
	case 3:
		goto aC
	}
	cZ = Fn11985(m, at, as, 1)
	a = m.M
	A = cZ
	goto k
aC:
	c2 = Fn11982(m, at, as)
	a = m.M
	A = base.F64_neg(c2)
	goto k
aB:
	c1 = Fn11985(m, at, as, 1)
	a = m.M
	A = base.F64_neg(c1)
	goto k
aA:
	c0 = Fn11982(m, at, as)
	a = m.M
	A = c0
	goto k
aj:
	bi = base.I64_reinterpret_f64(U)
	aR = base.I32_wrap_i64(j(v(bi) >> 32))
	bc = base.I32_wrap_i64(bi)
	if aR+-1072693248|bc == 0 {
		c4 = Fn11980(m, c)
		a = m.M
		n = c4
		goto a
	}
	bd = i(u(aR)>>30) & 2
	aU = base.I64_reinterpret_f64(c)
	Z = bd | base.I32_wrap_i64(j(v(aU)>>63))
	Q = base.I32_wrap_i64(j(v(aU)>>32)) & 2147483647
	if Q|base.I32_wrap_i64(aU) != 0 {
		goto aD
	}
	switch Z {
	default:
		a3 = c
	case 2:
		goto aE
	case 3:
		goto aF
	}
t:
	n = a3
	goto a
aD:
	aa = aR & 2147483647
	if aa|bc != 0 {
		goto aG
	}
	n = base.F64_copysign(d(1.5707963267948966), c)
	goto a
aF:
	n = d(-3.141592653589793)
	goto a
aE:
	n = d(3.141592653589793)
	goto a
aG:
	if aa != 2146435072 {
		goto aH
	}
	if Q == 2146435072 {
		c5 = *D(p.Add(a, base.MemoryEA(m, v(u(Z<<3)), 9826144, 8)))
		n = c5
		goto a
	}
	c7 = *D(p.Add(a, base.MemoryEA(m, v(u(Z<<3)), 9826176, 8)))
	a3 = c7
	goto t
aH:
	if Q == 2146435072 {
		goto aI
	}
	if u(Q) <= u(aa+67108864) {
		goto aJ
	}
aI:
	n = base.F64_copysign(d(1.5707963267948966), c)
	goto a
aJ:
	if bd == 0 {
		goto aK
	}
	if u(Q+67108864) < u(aa) {
		V = d(0)
		goto aL
	}
aK:
	c6 = Fn11980(m, base.F64_abs(base.F64_div(c, U)))
	a = m.M
	V = c6
aL:
	switch Z {
	default:
		a3 = V
		goto t
	case 1:
		goto aM
	case 2:
		goto aN
	case 3:
	}
	n = base.F64_add(base.F64_add(V, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto a
aN:
	n = base.F64_sub(d(3.141592653589793), base.F64_add(V, d(-1.2246467991473532e-16)))
	goto a
aM:
	n = base.F64_neg(V)
	goto a
ak:
	if !(u(aS) < 2146435072) {
		B = base.F64_sub(E, E)
		goto j
	}
	cd = Fn11984(m, E, R)
	a = m.M
	au = *D(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 8)))
	av = *D(p.Add(a, u(R)))
	switch cd & 3 {
	default:
	case 1:
		goto aO
	case 2:
		goto aP
	case 3:
		goto aQ
	}
	c9 = Fn11985(m, av, au, 1)
	a = m.M
	B = c9
	goto j
aQ:
	dc = Fn11982(m, av, au)
	a = m.M
	B = base.F64_neg(dc)
	goto j
aP:
	db = Fn11985(m, av, au, 1)
	a = m.M
	B = base.F64_neg(db)
	goto j
aO:
	da = Fn11982(m, av, au)
	a = m.M
	B = da
	goto j
n:
	*D(p.Add(a, u(bf))) = ax
	goto o
al:
	if base.F64_le(bA, d(0)) == 0 {
		goto aR
	}
	bD = d(0)
	if base.F64_gt(aw, bD) != 0 {
		ax = bD
		goto n
	}
	goto o
am:
	bC = d(3.141592653589793)
	if base.F64_gt(aw, bC) != 0 {
		ax = bC
		goto n
	}
	goto o
aR:
	bE = d(-3.141592653589793)
	if base.F64_lt(aw, bE) == 0 {
		goto o
	}
	ax = bE
	goto n
}
func Fn41043(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aC, c, Q, e, f, aD, k, R, s, aE, E, t, aF, aG, aH, aI i
	var aJ, aK, aL, aM, aN, aO, aP, aQ, S, aR, aS, T, w, U, aT, F i
	var V, W, X, aU, Y, Z, aa, ab, ac, x, y, G, ad, ae, aV, af i
	var l, aW, K, ag, o, z, aX, aY, aZ, a0, L, ah, ai, aj, a1, ak i
	var al, N, A, am, an, a2, ao, n, a3, O, ap, q, C, a4, r, a5 i
	var aq, g, a6, ar, a7, a8, as i
	var at, au, av, P, aw, a9, ax, ay, az, aA, ba, bb, bc, bd, be, bf d
	var bg, bh d
	var bi, bj, bk, bl, aB, bm, bn j
	_, _ = a6, a7
	aC = m.G0
	c = aC - 336
	m.G0 = c
	Q = 24
	e = l1 + Q
	f = l2 + Q
	aD = m.G0
	k = aD - 16
	m.G0 = k
	at = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = at
	au = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8)))
	av = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*D(p.Add(a, u(k))) = av
	if base.F64_lt(base.F64_sub(au, at), d(6.283185307179586)) == 0 {
		goto b
	}
	P = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 8)))
	aw = base.F64_sub(P, av)
	if base.F64_lt(aw, d(6.283185307179586)) == 0 {
		goto b
	}
	a9 = Fn29993(m, k+8, k)
	a = m.M
	ax = *D(p.Add(a, v(u(k))+8))
	ay = base.F64_add(a9, ax)
	if base.F64_gt(ay, au) == 0 {
		goto b
	}
	az = base.F64_add(aw, base.F64_add(ay, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(az, P)), d(3.141592653589793)) != 0 {
		goto e
	}
	aA = az
f:
	if base.F64_lt(aA, ax) != 0 {
		s = 1
		goto c
	}
b:
	R = 1
	ba = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	bb = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_lt(ba, bb) != 0 {
		s = R
		goto c
	}
	bc = *D(p.Add(a, v(u(e))+16))
	bd = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8)))
	if base.F64_gt(bc, bd) != 0 {
		s = R
		goto c
	}
	s = 0
c:
	m.G0 = k + 16
	if s != 0 {
		goto a
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	E = *I(p.Add(a, v(u(l0))+20))
	t = *I(p.Add(a, v(u(l0))+16))
	aF = *I(p.Add(a, v(u(l0))+12))
	aG = *I(p.Add(a, v(u(l0))+8))
	aH = *I(p.Add(a, v(u(l0))+4))
	aI = *I(p.Add(a, u(l0)))
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 1))))
	if aJ != 1 {
		goto g
	}
	aK = *I(p.Add(a, v(u(l1))+80))
	aL = *I(p.Add(a, v(u(l1))+84))
	if u(aK+1) < u(aL) {
		goto a
	}
g:
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 1))))
	if aM != 1 {
		goto h
	}
	aN = *I(p.Add(a, v(u(l2))+80))
	aO = *I(p.Add(a, v(u(l2))+84))
	if u(aN+1) < u(aO) {
		goto a
	}
h:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 4, 4)))
	aQ = *I(p.Add(a, v(u(l2))+12))
	S = aP + aQ*44
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 4, 4)))
	aS = *I(p.Add(a, v(u(l1))+12))
	T = aR + aS*20
	w = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	U = *I(p.Add(a, v(u(l2))+16))
	if -1 < U {
		goto i
	}
	F = S + 4
j:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4)))
	W = *I(p.Add(a, v(u(l1))+72))
	X = 24
	aU = *I(p.Add(a, v(u(l1))+76))
	Y = aU * X
	Z = w + Y
	aa = *I(p.Add(a, u(l2)))
	ab = *I(p.Add(a, u(l1)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	x = *I(p.Add(a, v(u(F))+4))
	y = W * X
	G = W
k:
	if Y != y {
		goto l
	}
	K = Z
m:
	ag = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 332, 1))) = b(ag)
	*I(p.Add(a, v(u(c))+328)) = V
	*I(p.Add(a, v(u(c))+324)) = w
	*I(p.Add(a, v(u(c))+320)) = K
	Fn30113(m, c+320, ag)
	a = m.M
	Fn30113(m, c+320, 1)
	a = m.M
	o = K
	z = G
n:
	if o == Z {
		goto a
	}
	aX = Fn32925(m, 0-ab, o, e, f, E)
	a = m.M
	if aX != 0 {
		goto a
	}
	aY = 0
	*B(p.Add(a, v(u(c))+288)) = b(aY)
	aZ = 1
	*B(p.Add(a, v(u(c))+284)) = b(aZ)
	*I(p.Add(a, v(u(c))+280)) = V
	*I(p.Add(a, v(u(c))+276)) = w
	a0 = *I(p.Add(a, v(u(c))+320))
	*I(p.Add(a, v(u(c))+272)) = a0
	L = 24
	ah = o + L
	*I(p.Add(a, v(u(c))+268)) = ah
	*I(p.Add(a, v(u(c))+264)) = o
	*I(p.Add(a, v(u(c))+260)) = z
	*I(p.Add(a, v(u(c))+256)) = l1
	bi = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+296)), 0, 8))) = bi
	ai = t + 8
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+304)), 0, 8))) = bj
	aj = *I(p.Add(a, v(u(l2))+72))
	a1 = *I(p.Add(a, v(u(l2))+76))
	ak = a1 * L
	al = x + ak
	N = aj
	A = aj * L
o:
	if ak != A {
		goto p
	}
	O = al
q:
	ap = 1
	*B(p.Add(a, v(u(c))+252)) = b(ap)
	*I(p.Add(a, v(u(c))+248)) = ac
	*I(p.Add(a, v(u(c))+244)) = x
	*I(p.Add(a, v(u(c))+240)) = O
	Fn30113(m, c+240, ap)
	a = m.M
	q = O
	C = N
r:
	Fn30113(m, c+240, 1)
	a = m.M
	if q == al {
		goto d
	}
	a4 = Fn32925(m, 0-aa, q, f, e, E)
	a = m.M
	if a4 != 0 {
		goto d
	}
	r = 0
	*B(p.Add(a, v(u(c))+208)) = b(r)
	*B(p.Add(a, v(u(c))+204)) = b(r)
	*I(p.Add(a, v(u(c))+200)) = ac
	*I(p.Add(a, v(u(c))+196)) = x
	a5 = *I(p.Add(a, v(u(c))+240))
	*I(p.Add(a, v(u(c))+192)) = a5
	aq = q + 24
	*I(p.Add(a, v(u(c))+188)) = aq
	*I(p.Add(a, v(u(c))+184)) = q
	*I(p.Add(a, v(u(c))+180)) = C
	*I(p.Add(a, v(u(c))+176)) = l2
	bk = *J(p.Add(a, u(t)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 8))) = bk
	bl = *J(p.Add(a, u(ai)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+224)), 0, 8))) = bl
	g = c + 8
	aB = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8))) = aB
	*J(p.Add(a, v(u(g))+8)) = aB
	*H(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 2))) = h(r)
	*I(p.Add(a, v(u(g))+32)) = -1
	*B(p.Add(a, v(u(g))+28)) = b(r)
	*I(p.Add(a, v(u(g))+24)) = r
	*I(p.Add(a, u(g))) = 10841392
	a6 = Fn32926(m, c+48)
	a = m.M
	ar = -1
	*I(p.Add(a, v(u(c))+68)) = ar
	*I(p.Add(a, v(u(c))+64)) = z
	*I(p.Add(a, v(u(c))+52)) = aI
	*I(p.Add(a, v(u(c))+132)) = ar
	*I(p.Add(a, v(u(c))+128)) = C
	*I(p.Add(a, v(u(c))+116)) = aG
	bm = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+56)) = bm
	bn = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+120)) = bn
	a7 = Fn41403(m, c+256, c+176, g, t, E, aE)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto s
	}
	q = aq
	C = C + 1
	goto r
a:
	m.G0 = c + 336
	return
e:
	aA = P
	goto f
i:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 28, 4)))
	F = aT + U*24
	goto j
l:
	ad = w + y
	ae = ad + 24
	aV = m.G0
	af = 32
	l = aV - af
	m.G0 = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4))) = 10841392
	be = *D(p.Add(a, base.MemoryEA(m, v(u(ae)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 8))) = be
	bf = *D(p.Add(a, v(u(ae))+8))
	*D(p.Add(a, v(u(l))+16)) = bf
	aW = Fn32948(m, ab, l+8, e, f)
	a = m.M
	m.G0 = l + af
	if aW == 0 {
		K = ad
		goto m
	}
	y = y + 24
	G = G + 1
	goto k
p:
	am = x + A
	an = am + 24
	a2 = m.G0
	ao = 32
	n = a2 - ao
	m.G0 = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4))) = 10841392
	bg = *D(p.Add(a, base.MemoryEA(m, v(u(an)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 8))) = bg
	bh = *D(p.Add(a, v(u(an))+8))
	*D(p.Add(a, v(u(n))+16)) = bh
	a3 = Fn32948(m, aa, n+8, f, e)
	a = m.M
	m.G0 = n + ao
	if a3 == 0 {
		O = am
		goto q
	}
	N = N + 1
	A = A + 24
	goto o
d:
	as = 1
	Fn30113(m, c+320, as)
	a = m.M
	o = ah
	z = z + as
	goto n
s:
	return
}
func Fn42000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bV, aj, bW, bl, bX, N, aM, bY, aN, bm, bn, ak, O, al, bZ, P i
	var aO, b0, G, Q, bo, b1, R, aP, b2, b3, S, aQ, b4, aR, bp, bq i
	var am, T, an, aS, b5, U, aT, b6, b7, V, aU, b8, b9, W, aV, ca i
	var cb, X, aW, cc, aX, br, bs, ao, Y, ap, aY, bt, bu, aq, Z, ar i
	var cd, ce, aZ, bv, bw, as, aa, at i
	var cf, cg, a0, ch, au, J, K, ci, cj, ck, cl, av, bx, cm, l, cn d
	var H, co, cp, cq, ab, cr, a1, b, cs, aw, ax, ct, cu, cv, cw, B d
	var ay, by, c, C, s, a2, t, bz, bA, cx, cy, bB, bC, a3, g, cz d
	var az, aA, cA, cB, cC, cD, x, a4, bD, a5, E, a6, cE, cF, aB, aC d
	var cG, cH, cI, cJ, e, cK, cL, cM, ac, cN, a7, k, bE, f, cO, aD d
	var aE, cP, cQ, cR, cS, h, ad, cT, aF, aG, cU, cV, cW, cX, n, cY d
	var aH, aI, cZ, c0, c1, c2, w, a8, bF, bG, bH, a9, y, bI, c3, aJ d
	var aK, c4, c5, c6, c7, F, bJ, ae, c8, c9, da, af, db, ba, o, z d
	var bK, ag, dc, dd, de, ah, df, bb, q, bL, bc, aL, bM, bd, dg, bN d
	var dh, di, A, bO, L, dj, dk, dl, ai, dm, be, r, bf d
	var bP, bg, bQ, bR, bh, bS, bi, bT, bj, bU, bk j
	bV = m.G0
	aj = bV - 16
	m.G0 = aj
	cf = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	cg = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	a0 = Fn33775(m, cf, cg)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto p
	}
	if base.F64_lt(a0, d(1e-10)) == 0 {
		goto x
	}
	ch = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = ch
	bf = d(0)
q:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = bf
	m.G0 = aj + 16
	return
x:
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 376, 4)))
	if bl&-2 != 2 {
		goto y
	}
	au = *D(p.Add(a, v(u(l0))+368))
	J = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	K = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 8)))
	bX = m.G0
	N = bX - 16
	m.G0 = N
	aM = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(K))>>32)) & 2147483647
	if 1072243195 < u(aM) {
		goto z
	}
	if u(aM) < 1044381696 {
		av = K
		goto n
	}
	ci = Fn11988(m, K, d(0), 0)
	a = m.M
	av = ci
n:
	m.G0 = N + 16
	bx = base.F64_mul(au, au)
	cm = *D(p.Add(a, u(l2)))
	l = base.F64_mul(J, cm)
	cn = *D(p.Add(a, u(l3)))
	H = base.F64_mul(J, cn)
	if base.F64_eq(H, H)&base.F64_eq(l, l) != 0 {
		goto A
	}
	b = base.F64_add(l, H)
a:
	bZ = m.G0
	P = bZ - 16
	m.G0 = P
	aO = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(aO) {
		goto B
	}
	if u(aO) < 1045430272 {
		B = b
		goto f
	}
	cs = Fn11985(m, b, d(0), 0)
	a = m.M
	B = cs
f:
	m.G0 = P + 16
	ay = base.F64_div(base.F64_sub(J, au), J)
	by = base.F64_sub(d(1), ay)
	c = base.F64_mul(av, by)
	bQ = base.I64_reinterpret_f64(c)
	G = base.I32_wrap_i64(j(v(bQ)>>32)) & 2147483647
	if u(G) < 1141899264 {
		goto C
	}
	if base.F64_ne(c, c) != 0 {
		a3 = c
		goto o
	}
	g = base.F64_copysign(d(1.5707963267948966), c)
r:
	b1 = m.G0
	R = b1 - 16
	m.G0 = R
	aP = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if 1072243195 < u(aP) {
		goto D
	}
	if u(aP) < 1044816030 {
		x = d(1)
		goto g
	}
	cz = Fn11982(m, g, d(0))
	a = m.M
	x = cz
g:
	m.G0 = R + 16
	a4 = base.F64_mul(B, x)
	bD = base.F64_mul(a4, a4)
	a5 = base.F64_sub(d(1), bD)
	E = base.F64_div(base.F64_mul(base.F64_sub(base.F64_mul(J, J), bx), a5), bx)
	a6 = base.F64_mul(base.F64_mul(E, d(0.0009765625)), base.F64_add(base.F64_mul(E, base.F64_add(base.F64_mul(E, base.F64_add(base.F64_mul(E, d(-47)), d(74))), d(-128))), d(256)))
	cE = *D(p.Add(a, v(u(l1))+64))
	b3 = m.G0
	S = b3 - 16
	m.G0 = S
	aQ = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(aQ) {
		goto E
	}
	if u(aQ) < 1044816030 {
		e = d(1)
		goto h
	}
	cF = Fn11982(m, b, d(0))
	a = m.M
	e = cF
h:
	m.G0 = S + 16
	if base.F64_eq(e, e)&base.F64_eq(c, c) != 0 {
		goto F
	}
	k = base.F64_add(c, e)
b:
	bE = base.F64_div(base.F64_sqrt(base.F64_add(base.F64_mul(l, l), base.F64_mul(H, H))), base.F64_mul(au, base.F64_add(base.F64_mul(base.F64_mul(E, d(6.103515625e-05)), base.F64_add(base.F64_mul(E, base.F64_add(base.F64_mul(E, base.F64_add(base.F64_mul(E, d(-175)), d(320))), d(-768))), d(4096))), d(1))))
	aS = 0
	f = bE
G:
	b5 = m.G0
	U = b5 - 16
	m.G0 = U
	aT = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(aT) {
		goto H
	}
	if u(aT) < 1045430272 {
		h = f
		goto i
	}
	cO = Fn11985(m, f, d(0), 0)
	a = m.M
	h = cO
i:
	m.G0 = U + 16
	ad = base.F64_add(base.F64_add(k, k), f)
	b7 = m.G0
	V = b7 - 16
	m.G0 = V
	aU = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(ad))>>32)) & 2147483647
	if 1072243195 < u(aU) {
		goto I
	}
	if u(aU) < 1044816030 {
		n = d(1)
		goto j
	}
	cT = Fn11982(m, ad, d(0))
	a = m.M
	n = cT
j:
	m.G0 = V + 16
	b9 = m.G0
	W = b9 - 16
	m.G0 = W
	aV = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(aV) {
		goto J
	}
	if u(aV) < 1044816030 {
		w = d(1)
		goto k
	}
	cY = Fn11982(m, f, d(0))
	a = m.M
	w = cY
k:
	m.G0 = W + 16
	a8 = base.F64_mul(n, n)
	bF = base.F64_add(base.F64_add(a8, a8), d(-1))
	bG = d(4)
	bH = d(-3)
	a9 = base.F64_add(bE, base.F64_mul(base.F64_mul(a6, h), base.F64_add(n, base.F64_mul(base.F64_mul(a6, d(0.25)), base.F64_sub(base.F64_mul(w, bF), base.F64_mul(base.F64_mul(base.F64_mul(base.F64_div(a6, d(6)), n), base.F64_add(base.F64_mul(base.F64_mul(h, h), bG), bH)), base.F64_add(base.F64_mul(a8, bG), bH)))))))
	if base.F64_gt(base.F64_abs(base.F64_sub(f, a9)), d(1e-12)) == 0 {
		goto K
	}
	if u(aS) < 999 {
		aS = aS + 1
		f = a9
		goto G
	}
K:
	y = base.F64_mul(B, h)
	bI = base.F64_mul(x, w)
	cb = m.G0
	X = cb - 16
	m.G0 = X
	aW = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if 1072243195 < u(aW) {
		goto L
	}
	if u(aW) < 1045430272 {
		F = g
		goto l
	}
	c3 = Fn11985(m, g, d(0), 0)
	a = m.M
	F = c3
l:
	m.G0 = X + 16
	bJ = base.F64_mul(F, h)
	ae = base.F64_sub(bI, base.F64_mul(bJ, e))
	if base.F64_eq(ae, ae)&base.F64_eq(y, y) != 0 {
		goto M
	}
	o = base.F64_add(y, ae)
c:
	z = base.F64_add(base.F64_mul(F, w), base.F64_mul(e, base.F64_mul(x, h)))
	bK = base.F64_sub(bJ, base.F64_mul(bI, e))
	ag = base.F64_mul(by, base.F64_sqrt(base.F64_add(bD, base.F64_mul(bK, bK))))
	if base.F64_eq(ag, ag)&base.F64_eq(z, z) != 0 {
		goto N
	}
	q = base.F64_add(z, ag)
d:
	bL = d(4)
	bc = base.F64_mul(base.F64_mul(base.F64_mul(ay, d(0.0625)), a5), base.F64_add(base.F64_mul(ay, base.F64_add(base.F64_mul(a5, d(-3)), bL)), bL))
	aL = base.F64_add(cE, base.F64_sub(o, base.F64_mul(base.F64_mul(base.F64_mul(ay, base.F64_sub(d(1), bc)), a4), base.F64_add(base.F64_mul(base.F64_mul(bc, h), base.F64_add(base.F64_mul(base.F64_mul(bc, w), bF), n)), a9))))
	if base.F64_gt(aL, d(3.141592653589793)) == 0 {
		goto O
	}
	bM = d(-6.283185307179586)
P:
	bd = base.F64_add(aL, bM)
Q:
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = q
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = bd
	dg = *D(p.Add(a, v(u(l1))+64))
	bf = base.F64_sub(bd, dg)
	goto q
p:
	return
y:
	if bl != 0 {
		goto R
	}
	bN = base.F64_neg(a0)
S:
	dh = *D(p.Add(a, v(u(l0))+360))
	*D(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 8))) = base.F64_add(bN, dh)
	di = Fn42001(m, aj+8, l1+24, l0+312)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto p
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = di
	A = *D(p.Add(a, u(l2)))
	bO = *D(p.Add(a, u(l3)))
	ce = *I(p.Add(a, v(u(l0))+376))
	if ce != 0 {
		goto T
	}
	L = base.F64_neg(bO)
U:
	if base.F64_eq(L, L)&base.F64_eq(A, A) != 0 {
		goto V
	}
	r = base.F64_add(A, L)
e:
	bf = r
	goto q
z:
	if !(u(aM) < 2146435072) {
		av = base.F64_sub(K, K)
		goto n
	}
	bY = Fn11984(m, K, N)
	a = m.M
	cj = *D(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
	ck = *D(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 8)))
	cl = Fn11988(m, cj, ck, bY&1)
	a = m.M
	av = cl
	goto n
A:
	bP = base.I64_reinterpret_f64(H)
	aN = base.I32_wrap_i64(j(v(bP) >> 32))
	bm = base.I32_wrap_i64(bP)
	if aN+-1072693248|bm == 0 {
		co = Fn11980(m, l)
		a = m.M
		b = co
		goto a
	}
	bn = i(u(aN)>>30) & 2
	bg = base.I64_reinterpret_f64(l)
	ak = bn | base.I32_wrap_i64(j(v(bg)>>63))
	O = base.I32_wrap_i64(j(v(bg)>>32)) & 2147483647
	if O|base.I32_wrap_i64(bg) != 0 {
		goto W
	}
	switch ak {
	default:
		a1 = l
	case 2:
		goto X
	case 3:
		goto Y
	}
s:
	b = a1
	goto a
W:
	al = aN & 2147483647
	if al|bm != 0 {
		goto Z
	}
	b = base.F64_copysign(d(1.5707963267948966), l)
	goto a
Y:
	b = d(-3.141592653589793)
	goto a
X:
	b = d(3.141592653589793)
	goto a
Z:
	if al != 2146435072 {
		goto aa
	}
	if O == 2146435072 {
		cp = *D(p.Add(a, base.MemoryEA(m, v(u(ak<<3)), 9826144, 8)))
		b = cp
		goto a
	}
	cr = *D(p.Add(a, base.MemoryEA(m, v(u(ak<<3)), 9826176, 8)))
	a1 = cr
	goto s
aa:
	if O == 2146435072 {
		goto ab
	}
	if u(O) <= u(al+67108864) {
		goto ac
	}
ab:
	b = base.F64_copysign(d(1.5707963267948966), l)
	goto a
ac:
	if bn == 0 {
		goto ad
	}
	if u(O+67108864) < u(al) {
		ab = d(0)
		goto ae
	}
ad:
	cq = Fn11980(m, base.F64_abs(base.F64_div(l, H)))
	a = m.M
	ab = cq
ae:
	switch ak {
	default:
		a1 = ab
		goto s
	case 1:
		goto af
	case 2:
		goto ag
	case 3:
	}
	b = base.F64_add(base.F64_add(ab, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto a
ag:
	b = base.F64_sub(d(3.141592653589793), base.F64_add(ab, d(-1.2246467991473532e-16)))
	goto a
af:
	b = base.F64_neg(ab)
	goto a
B:
	if !(u(aO) < 2146435072) {
		B = base.F64_sub(b, b)
		goto f
	}
	b0 = Fn11984(m, b, P)
	a = m.M
	aw = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 8)))
	ax = *D(p.Add(a, u(P)))
	switch b0 & 3 {
	default:
	case 1:
		goto ah
	case 2:
		goto ai
	case 3:
		goto aj
	}
	ct = Fn11985(m, ax, aw, 1)
	a = m.M
	B = ct
	goto f
aj:
	cw = Fn11982(m, ax, aw)
	a = m.M
	B = base.F64_neg(cw)
	goto f
ai:
	cv = Fn11985(m, ax, aw, 1)
	a = m.M
	B = base.F64_neg(cv)
	goto f
ah:
	cu = Fn11982(m, ax, aw)
	a = m.M
	B = cu
	goto f
o:
	g = a3
	goto r
C:
	if 1071382527 < u(G) {
		goto ak
	}
	if 1044381696 <= u(G) {
		s = c
		Q = -1
		goto m
	}
	a3 = c
	goto o
m:
	a2 = base.F64_mul(s, s)
	t = base.F64_mul(a2, a2)
	bz = base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	bA = base.F64_mul(a2, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(G) {
		goto al
	}
	g = base.F64_sub(s, base.F64_mul(s, base.F64_add(bz, bA)))
	goto r
ak:
	C = base.F64_abs(c)
	if 1072889855 < u(G) {
		goto am
	}
	if 1072037887 < u(G) {
		goto an
	}
	s = base.F64_div(base.F64_add(base.F64_add(C, C), d(-1)), base.F64_add(C, d(2)))
	Q = 0
	goto m
am:
	if 1073971199 < u(G) {
		goto ao
	}
	s = base.F64_div(base.F64_add(C, d(-1.5)), base.F64_add(base.F64_mul(C, d(1.5)), d(1)))
	Q = 2
	goto m
an:
	s = base.F64_div(base.F64_add(C, d(-1)), base.F64_add(C, d(1)))
	Q = 1
	goto m
ao:
	s = base.F64_div(d(-1), C)
	Q = 3
	goto m
al:
	bo = Q << 3
	cx = *D(p.Add(a, base.MemoryEA(m, v(u(bo)), 9826080, 8)))
	cy = *D(p.Add(a, base.MemoryEA(m, v(u(bo)), 9826112, 8)))
	bB = base.F64_sub(cx, base.F64_sub(base.F64_sub(base.F64_mul(s, base.F64_add(bz, bA)), cy), s))
	if bQ < 0 {
		goto ap
	}
	bC = bB
aq:
	a3 = bC
	goto o
ap:
	bC = base.F64_neg(bB)
	goto aq
D:
	if !(u(aP) < 2146435072) {
		x = base.F64_sub(g, g)
		goto g
	}
	b2 = Fn11984(m, g, R)
	a = m.M
	az = *D(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 8)))
	aA = *D(p.Add(a, u(R)))
	switch b2 & 3 {
	default:
	case 1:
		goto ar
	case 2:
		goto as
	case 3:
		goto at
	}
	cA = Fn11982(m, aA, az)
	a = m.M
	x = cA
	goto g
at:
	cD = Fn11985(m, aA, az, 1)
	a = m.M
	x = cD
	goto g
as:
	cC = Fn11982(m, aA, az)
	a = m.M
	x = base.F64_neg(cC)
	goto g
ar:
	cB = Fn11985(m, aA, az, 1)
	a = m.M
	x = base.F64_neg(cB)
	goto g
E:
	if !(u(aQ) < 2146435072) {
		e = base.F64_sub(b, b)
		goto h
	}
	b4 = Fn11984(m, b, S)
	a = m.M
	aB = *D(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 8)))
	aC = *D(p.Add(a, u(S)))
	switch b4 & 3 {
	default:
	case 1:
		goto au
	case 2:
		goto av
	case 3:
		goto aw
	}
	cG = Fn11982(m, aC, aB)
	a = m.M
	e = cG
	goto h
aw:
	cJ = Fn11985(m, aC, aB, 1)
	a = m.M
	e = cJ
	goto h
av:
	cI = Fn11982(m, aC, aB)
	a = m.M
	e = base.F64_neg(cI)
	goto h
au:
	cH = Fn11985(m, aC, aB, 1)
	a = m.M
	e = base.F64_neg(cH)
	goto h
F:
	bR = base.I64_reinterpret_f64(e)
	aR = base.I32_wrap_i64(j(v(bR) >> 32))
	bp = base.I32_wrap_i64(bR)
	if aR+-1072693248|bp == 0 {
		cK = Fn11980(m, c)
		a = m.M
		k = cK
		goto b
	}
	bq = i(u(aR)>>30) & 2
	bh = base.I64_reinterpret_f64(c)
	am = bq | base.I32_wrap_i64(j(v(bh)>>63))
	T = base.I32_wrap_i64(j(v(bh)>>32)) & 2147483647
	if T|base.I32_wrap_i64(bh) != 0 {
		goto ax
	}
	switch am {
	default:
		a7 = c
	case 2:
		goto ay
	case 3:
		goto az
	}
t:
	k = a7
	goto b
ax:
	an = aR & 2147483647
	if an|bp != 0 {
		goto aA
	}
	k = base.F64_copysign(d(1.5707963267948966), c)
	goto b
az:
	k = d(-3.141592653589793)
	goto b
ay:
	k = d(3.141592653589793)
	goto b
aA:
	if an != 2146435072 {
		goto aB
	}
	if T == 2146435072 {
		cL = *D(p.Add(a, base.MemoryEA(m, v(u(am<<3)), 9826144, 8)))
		k = cL
		goto b
	}
	cN = *D(p.Add(a, base.MemoryEA(m, v(u(am<<3)), 9826176, 8)))
	a7 = cN
	goto t
aB:
	if T == 2146435072 {
		goto aC
	}
	if u(T) <= u(an+67108864) {
		goto aD
	}
aC:
	k = base.F64_copysign(d(1.5707963267948966), c)
	goto b
aD:
	if bq == 0 {
		goto aE
	}
	if u(T+67108864) < u(an) {
		ac = d(0)
		goto aF
	}
aE:
	cM = Fn11980(m, base.F64_abs(base.F64_div(c, e)))
	a = m.M
	ac = cM
aF:
	switch am {
	default:
		a7 = ac
		goto t
	case 1:
		goto aG
	case 2:
		goto aH
	case 3:
	}
	k = base.F64_add(base.F64_add(ac, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto b
aH:
	k = base.F64_sub(d(3.141592653589793), base.F64_add(ac, d(-1.2246467991473532e-16)))
	goto b
aG:
	k = base.F64_neg(ac)
	goto b
H:
	if !(u(aT) < 2146435072) {
		h = base.F64_sub(f, f)
		goto i
	}
	b6 = Fn11984(m, f, U)
	a = m.M
	aD = *D(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 8)))
	aE = *D(p.Add(a, u(U)))
	switch b6 & 3 {
	default:
	case 1:
		goto aI
	case 2:
		goto aJ
	case 3:
		goto aK
	}
	cP = Fn11985(m, aE, aD, 1)
	a = m.M
	h = cP
	goto i
aK:
	cS = Fn11982(m, aE, aD)
	a = m.M
	h = base.F64_neg(cS)
	goto i
aJ:
	cR = Fn11985(m, aE, aD, 1)
	a = m.M
	h = base.F64_neg(cR)
	goto i
aI:
	cQ = Fn11982(m, aE, aD)
	a = m.M
	h = cQ
	goto i
I:
	if !(u(aU) < 2146435072) {
		n = base.F64_sub(ad, ad)
		goto j
	}
	b8 = Fn11984(m, ad, V)
	a = m.M
	aF = *D(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 8)))
	aG = *D(p.Add(a, u(V)))
	switch b8 & 3 {
	default:
	case 1:
		goto aL
	case 2:
		goto aM
	case 3:
		goto aN
	}
	cU = Fn11982(m, aG, aF)
	a = m.M
	n = cU
	goto j
aN:
	cX = Fn11985(m, aG, aF, 1)
	a = m.M
	n = cX
	goto j
aM:
	cW = Fn11982(m, aG, aF)
	a = m.M
	n = base.F64_neg(cW)
	goto j
aL:
	cV = Fn11985(m, aG, aF, 1)
	a = m.M
	n = base.F64_neg(cV)
	goto j
J:
	if !(u(aV) < 2146435072) {
		w = base.F64_sub(f, f)
		goto k
	}
	ca = Fn11984(m, f, W)
	a = m.M
	aH = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 8)))
	aI = *D(p.Add(a, u(W)))
	switch ca & 3 {
	default:
	case 1:
		goto aO
	case 2:
		goto aP
	case 3:
		goto aQ
	}
	cZ = Fn11982(m, aI, aH)
	a = m.M
	w = cZ
	goto k
aQ:
	c2 = Fn11985(m, aI, aH, 1)
	a = m.M
	w = c2
	goto k
aP:
	c1 = Fn11982(m, aI, aH)
	a = m.M
	w = base.F64_neg(c1)
	goto k
aO:
	c0 = Fn11985(m, aI, aH, 1)
	a = m.M
	w = base.F64_neg(c0)
	goto k
L:
	if !(u(aW) < 2146435072) {
		F = base.F64_sub(g, g)
		goto l
	}
	cc = Fn11984(m, g, X)
	a = m.M
	aJ = *D(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 8)))
	aK = *D(p.Add(a, u(X)))
	switch cc & 3 {
	default:
	case 1:
		goto aR
	case 2:
		goto aS
	case 3:
		goto aT
	}
	c4 = Fn11985(m, aK, aJ, 1)
	a = m.M
	F = c4
	goto l
aT:
	c7 = Fn11982(m, aK, aJ)
	a = m.M
	F = base.F64_neg(c7)
	goto l
aS:
	c6 = Fn11985(m, aK, aJ, 1)
	a = m.M
	F = base.F64_neg(c6)
	goto l
aR:
	c5 = Fn11982(m, aK, aJ)
	a = m.M
	F = c5
	goto l
M:
	bS = base.I64_reinterpret_f64(ae)
	aX = base.I32_wrap_i64(j(v(bS) >> 32))
	br = base.I32_wrap_i64(bS)
	if aX+-1072693248|br == 0 {
		c8 = Fn11980(m, y)
		a = m.M
		o = c8
		goto c
	}
	bs = i(u(aX)>>30) & 2
	bi = base.I64_reinterpret_f64(y)
	ao = bs | base.I32_wrap_i64(j(v(bi)>>63))
	Y = base.I32_wrap_i64(j(v(bi)>>32)) & 2147483647
	if Y|base.I32_wrap_i64(bi) != 0 {
		goto aU
	}
	switch ao {
	default:
		ba = y
	case 2:
		goto aV
	case 3:
		goto aW
	}
u:
	o = ba
	goto c
aU:
	ap = aX & 2147483647
	if ap|br != 0 {
		goto aX
	}
	o = base.F64_copysign(d(1.5707963267948966), y)
	goto c
aW:
	o = d(-3.141592653589793)
	goto c
aV:
	o = d(3.141592653589793)
	goto c
aX:
	if ap != 2146435072 {
		goto aY
	}
	if Y == 2146435072 {
		c9 = *D(p.Add(a, base.MemoryEA(m, v(u(ao<<3)), 9826144, 8)))
		o = c9
		goto c
	}
	db = *D(p.Add(a, base.MemoryEA(m, v(u(ao<<3)), 9826176, 8)))
	ba = db
	goto u
aY:
	if Y == 2146435072 {
		goto aZ
	}
	if u(Y) <= u(ap+67108864) {
		goto a0
	}
aZ:
	o = base.F64_copysign(d(1.5707963267948966), y)
	goto c
a0:
	if bs == 0 {
		goto a1
	}
	if u(Y+67108864) < u(ap) {
		af = d(0)
		goto a2
	}
a1:
	da = Fn11980(m, base.F64_abs(base.F64_div(y, ae)))
	a = m.M
	af = da
a2:
	switch ao {
	default:
		ba = af
		goto u
	case 1:
		goto a3
	case 2:
		goto a4
	case 3:
	}
	o = base.F64_add(base.F64_add(af, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto c
a4:
	o = base.F64_sub(d(3.141592653589793), base.F64_add(af, d(-1.2246467991473532e-16)))
	goto c
a3:
	o = base.F64_neg(af)
	goto c
N:
	bT = base.I64_reinterpret_f64(ag)
	aY = base.I32_wrap_i64(j(v(bT) >> 32))
	bt = base.I32_wrap_i64(bT)
	if aY+-1072693248|bt == 0 {
		dc = Fn11980(m, z)
		a = m.M
		q = dc
		goto d
	}
	bu = i(u(aY)>>30) & 2
	bj = base.I64_reinterpret_f64(z)
	aq = bu | base.I32_wrap_i64(j(v(bj)>>63))
	Z = base.I32_wrap_i64(j(v(bj)>>32)) & 2147483647
	if Z|base.I32_wrap_i64(bj) != 0 {
		goto a5
	}
	switch aq {
	default:
		bb = z
	case 2:
		goto a6
	case 3:
		goto a7
	}
v:
	q = bb
	goto d
a5:
	ar = aY & 2147483647
	if ar|bt != 0 {
		goto a8
	}
	q = base.F64_copysign(d(1.5707963267948966), z)
	goto d
a7:
	q = d(-3.141592653589793)
	goto d
a6:
	q = d(3.141592653589793)
	goto d
a8:
	if ar != 2146435072 {
		goto a9
	}
	if Z == 2146435072 {
		dd = *D(p.Add(a, base.MemoryEA(m, v(u(aq<<3)), 9826144, 8)))
		q = dd
		goto d
	}
	df = *D(p.Add(a, base.MemoryEA(m, v(u(aq<<3)), 9826176, 8)))
	bb = df
	goto v
a9:
	if Z == 2146435072 {
		goto ba
	}
	if u(Z) <= u(ar+67108864) {
		goto bb
	}
ba:
	q = base.F64_copysign(d(1.5707963267948966), z)
	goto d
bb:
	if bu == 0 {
		goto bc
	}
	if u(Z+67108864) < u(ar) {
		ah = d(0)
		goto bd
	}
bc:
	de = Fn11980(m, base.F64_abs(base.F64_div(z, ag)))
	a = m.M
	ah = de
bd:
	switch aq {
	default:
		bb = ah
		goto v
	case 1:
		goto be
	case 2:
		goto bf
	case 3:
	}
	q = base.F64_add(base.F64_add(ah, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto d
bf:
	q = base.F64_sub(d(3.141592653589793), base.F64_add(ah, d(-1.2246467991473532e-16)))
	goto d
be:
	q = base.F64_neg(ah)
	goto d
O:
	if base.F64_le(aL, d(-3.141592653589793)) == 0 {
		bd = aL
		goto Q
	}
	bM = d(6.283185307179586)
	goto P
R:
	bN = a0
	goto S
T:
	L = bO
	goto U
V:
	bU = base.I64_reinterpret_f64(L)
	aZ = base.I32_wrap_i64(j(v(bU) >> 32))
	bv = base.I32_wrap_i64(bU)
	if aZ+-1072693248|bv == 0 {
		dj = Fn11980(m, A)
		a = m.M
		r = dj
		goto e
	}
	bw = i(u(aZ)>>30) & 2
	bk = base.I64_reinterpret_f64(A)
	as = bw | base.I32_wrap_i64(j(v(bk)>>63))
	aa = base.I32_wrap_i64(j(v(bk)>>32)) & 2147483647
	if aa|base.I32_wrap_i64(bk) != 0 {
		goto bg
	}
	switch as {
	default:
		be = A
	case 2:
		goto bh
	case 3:
		goto bi
	}
w:
	r = be
	goto e
bg:
	at = aZ & 2147483647
	if at|bv != 0 {
		goto bj
	}
	r = base.F64_copysign(d(1.5707963267948966), A)
	goto e
bi:
	r = d(-3.141592653589793)
	goto e
bh:
	r = d(3.141592653589793)
	goto e
bj:
	if at != 2146435072 {
		goto bk
	}
	if aa == 2146435072 {
		dk = *D(p.Add(a, base.MemoryEA(m, v(u(as<<3)), 9826144, 8)))
		r = dk
		goto e
	}
	dm = *D(p.Add(a, base.MemoryEA(m, v(u(as<<3)), 9826176, 8)))
	be = dm
	goto w
bk:
	if aa == 2146435072 {
		goto bl
	}
	if u(aa) <= u(at+67108864) {
		goto bm
	}
bl:
	r = base.F64_copysign(d(1.5707963267948966), A)
	goto e
bm:
	if bw == 0 {
		goto bn
	}
	if u(aa+67108864) < u(at) {
		ai = d(0)
		goto bo
	}
bn:
	dl = Fn11980(m, base.F64_abs(base.F64_div(A, L)))
	a = m.M
	ai = dl
bo:
	switch as {
	default:
		be = ai
		goto w
	case 1:
		goto bp
	case 2:
		goto bq
	case 3:
	}
	r = base.F64_add(base.F64_add(ai, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto e
bq:
	r = base.F64_sub(d(3.141592653589793), base.F64_add(ai, d(-1.2246467991473532e-16)))
	goto e
bp:
	r = base.F64_neg(ai)
	goto e
}
func Fn43704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var W, c, g, X, o, Y, Z, aa, d, q, r, ab, s, ac, t, ad i
	var ae, af, ag, w, ah, ai, aj, ak, x, al, am, an, ao, ap, y, aq i
	var z, ar, as, at, A, C, au, av, aw, ax, D, ay, az, aA, aB, E i
	var F, aC, aD, aE, aF, G, aG, aH, aI, aJ, K, aK, aL, aM, k, aN i
	var L, aO, aP, f, l, N, aQ, aR, aS, aT, aU, O, P, aV, n, aW i
	var Q, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, R, S, a8, T i
	var a9 i
	var e, ba, bb, bc, bd, be j
	_, _, _, _, _, _, _, _, _, _, _ = Z, al, an, ao, aA, aP, aU, aY, a0, a7, a9
	W = m.G0
	c = W - 240
	m.G0 = c
	if l2 == 0 {
		goto d
	}
	g = l0 + 4
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if X&15 != 0 {
		goto l
	}
	o = 0
	Y = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(o), base.Ui32(i(10))))
	if Y == o {
		goto d
	}
l:
	Z = Fn9547(m, g, 0)
	a = m.M
d:
	aa = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(3336), 4)))))
	if aa != 0 {
		goto m
	}
	if l1&4 == 0 {
		goto c
	}
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = d
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = d
	*H(p.Add(a, v(u(c))+88)) = h(d)
	*I(p.Add(a, v(u(c))+72)) = d
	*I(p.Add(a, v(u(c))+64)) = 3
	*J(p.Add(a, v(u(c))+48)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 4))) = d
	*I(p.Add(a, v(u(c))+136)) = d
	*J(p.Add(a, v(u(c))+128)) = e
	*I(p.Add(a, v(u(c))+116)) = d
	q = 1
	*B(p.Add(a, v(u(c))+112)) = b(q)
	*I(p.Add(a, v(u(c))+108)) = d
	*I(p.Add(a, v(u(c))+148)) = c + 96
	*I(p.Add(a, v(u(c))+144)) = c + 48
	*I(p.Add(a, v(u(c))+8)) = 11011024
	*I(p.Add(a, v(u(c))+104)) = 11011056
	*B(p.Add(a, v(u(c))+90)) = b(q)
	r = *I(p.Add(a, base.MemoryEA(m, 0, 17711180, 4)))
	*I(p.Add(a, v(u(c))+120)) = r
	*I(p.Add(a, v(u(c))+68)) = r
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 3240, 1))))
	if ab != 0 {
		goto n
	}
	s = 17711176
o:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	*I(p.Add(a, v(u(c))+96)) = ac
	t = *I(p.Add(a, v(u(l0))+744))
	ba = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	*J(p.Add(a, v(u(c))+80)) = ba
	ad = Fn43616(m, c+104, t)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto e
	}
	if ad != 0 {
		goto f
	}
	bb = *J(p.Add(a, v(u(l0))+1072))
	af = *I(p.Add(a, v(u(c))+144))
	bc = j(*U(p.Add(a, base.MemoryEA(m, v(u(af)), 24, 4))))
	*J(p.Add(a, v(u(l0))+1072)) = bb + bc
	ag = *I(p.Add(a, v(u(l0))+744))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 20, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 20, 4)))
	aj = m.T0[ai].(func(*base.Module, i) i)(m, w)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto e
	}
	if aj != 0 {
		goto f
	}
	x = l0 + 956
	al = Fn9546(m, x)
	a = m.M
	am = *I(p.Add(a, v(u(l0))+744))
	bd = *J(p.Add(a, base.MemoryEA(m, v(u(am)), 8, 8)))
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(1064), 8))), v(bd))
	an = Fn9514(m, l0+1012)
	a = m.M
	ao = Fn9550(m, x)
	a = m.M
f:
	*I(p.Add(a, v(u(c))+104)) = 11011844
	z = *I(p.Add(a, v(u(c))+108))
	if z == 0 {
		goto c
	}
	ar = i(*B(p.Add(a, v(u(c))+112)))
	if ar&1 == 0 {
		goto c
	}
	Fn9058(m, z)
	a = m.M
c:
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 3240, 1))))
	if as != 0 {
		goto g
	}
	at = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))) = b(at)
	A = *I(p.Add(a, v(u(l0))+744))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 20, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 16, 4)))
	aw = m.T0[av].(func(*base.Module, i, j) i)(m, C, 21)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto g
	}
	D = *I(p.Add(a, v(u(A))+20))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	aA = m.T0[az].(func(*base.Module, i, i, j) i)(m, D, c+8, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
g:
	E = *I(p.Add(a, v(u(l0))+744))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 20, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 20, 4)))
	aE = m.T0[aD].(func(*base.Module, i) i)(m, F)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		K = 0
		goto p
	}
	G = *I(p.Add(a, v(u(E))+20))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 24, 4)))
	aI = m.T0[aH].(func(*base.Module, i) i)(m, G)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	K = aI ^ 1
p:
	if K != 0 {
		goto h
	}
	aK = i(*B(p.Add(a, v(u(l0))+741)))
	if aK&1 != 0 {
		goto h
	}
	Fn43645(m, l0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
h:
	aM = i(*B(p.Add(a, v(u(l0))+3240)))
	if aM != 0 {
		goto i
	}
	k = l0 + 928
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if aN&15 != 0 {
		goto q
	}
	L = 0
	aO = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, k, i(4), 4))), base.Ui32(L), base.Ui32(i(10))))
	if aO == L {
		goto i
	}
q:
	aP = Fn9547(m, k, 0)
	a = m.M
i:
	f = *I(p.Add(a, v(u(l0))+744))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	N = 0
	*I(p.Add(a, v(u(f))+20)) = N
	if l == N {
		goto r
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 8, 4)))
	m.T0[aR].(func(*base.Module, i))(m, l)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
r:
	*I(p.Add(a, v(u(f))+16)) = 0
	*J(p.Add(a, v(u(f))+8)) = 0
	aT = i(*B(p.Add(a, v(u(l0))+3240)))
	if aT != 0 {
		goto s
	}
	aU = Fn9550(m, l0+928)
	a = m.M
s:
	O = 2
	if l1&O != 0 {
		goto t
	}
	P = 1
u:
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(3336), 4))), u(P))
	aV = *I(p.Add(a, v(u(l0))+32))
	Fn9058(m, aV)
	a = m.M
	*I(p.Add(a, v(u(l0))+32)) = 0
m:
	if l3 == 0 {
		goto j
	}
	n = l0 + 844
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if aW&15 != 0 {
		goto v
	}
	Q = 0
	aX = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, n, i(4), 4))), base.Ui32(Q), base.Ui32(i(10))))
	if aX == Q {
		goto j
	}
v:
	aY = Fn9547(m, n, 0)
	a = m.M
j:
	if l1&1 == 0 {
		goto b
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1104, 4)))
	if aZ == 0 {
		goto b
	}
	a0 = Fn52094(m, l0+1080)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1212, 4)))
	a3 = Fn52215(m, a2, 0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if -1 < a3 {
		goto b
	}
	a5 = i(*B(p.Add(a, v(u(l0))+741)))
	if a5&1 != 0 {
		goto b
	}
	Fn43645(m, l0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
b:
	if l3 == 0 {
		goto w
	}
	a7 = Fn9550(m, l0+844)
	a = m.M
w:
	R = 2
	if l1&R != 0 {
		goto x
	}
	S = 1
y:
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(3336), 4))), u(S))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	Fn9058(m, a8)
	a = m.M
	T = 0
	*I(p.Add(a, v(u(l0))+32)) = T
	if l2 == T {
		goto z
	}
	a9 = Fn9550(m, l0+4)
	a = m.M
z:
	m.G0 = c + 240
	return
n:
	s = l0 + 3244
	goto o
e:
	ap = i(m.ExcTag)
	be = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4))) = 11011844
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	if y == 0 {
		goto k
	}
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 1))))
	if aq&1 == 0 {
		goto k
	}
	Fn9058(m, y)
	a = m.M
k:
	{
		m.ExcTag = u(ap)
		m.ExcVals[0] = v(be)
		m.ExcPending = 1
	}
a:
	return
t:
	P = O
	goto u
x:
	S = R
	goto y
}
func Fn43747(m *base.Module, l0 int32) {
	a := m.M
	var aI, c, aJ, e, aK, T, t, w, f, V, x, aL, W, aM, X, Y i
	var y, z, g, Z, A, aN, aa, aO, ab, ac, aP, aQ, aR, aS, h, aT i
	var aU, ad, ae, C, aV, l, af, aW, aX, aY, aZ, a0, a1, ag, ah, D i
	var a2, n, ai, a3, a4, a5, d, a6, a7, E, aj, a8, F, ak, a9, G i
	var al, o, am, H, an, K, ba, L, N, bb, O, P, bc, bd, be, bf i
	var bg, bh, bi, ao, Q, bj, q, ap, bk, bl, bm, bn, bo, bp, r, R i
	var bq, s, aq, br, bs, ar i
	var bt, as, at, au, bu, bv, bw, bx, av, by, aw, ax, ay, bz, bA, bB j
	var bC, az, S, bD, bE, bF, bG, aA, aB, aC, bH, bI, bJ, bK, aD, bL j
	var bM, aE, aF, aG, bN, bO, bP, bQ, aH, bR j
	_, _, _, _, _ = aT, bc, be, bh, bn
	aI = m.G0
	c = aI - 1072
	m.G0 = c
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5184, 4)))
	e = 0
g:
	if i(u(aJ)>>(uint(e)%32))&1 == 0 {
		goto b
	}
	aK = *I(p.Add(a, v(u(l0))+1756))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 52, 4)))
	t = 1592
	w = 0
	f = -40
h:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[7]))), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[8]))), 0, 4)))
	if t < x {
		goto d
	}
	if V+x <= t {
		goto d
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	W = 2
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL+(t-x)<<(uint(W)%32)+w<<(uint(W)%32))), 0, 4)))
	Y = aM
i:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e<<2)), 10757824, 4)))
	z = 0
	g = -40
j:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(k[7]))), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(k[8]))), 0, 4)))
	if y < A {
		goto e
	}
	if Z+A <= y {
		goto e
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	aa = 2
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN+(y-A)<<(uint(aa)%32)+z<<(uint(aa)%32))), 0, 4)))
	ac = aO
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = ac
	Fn25222(m, l0, 0, 1592, Y, c+16)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, 0, 14770852, 4)))
	if u(aQ) < 2 {
		goto b
	}
	aR = 0
	aS = i(*B(p.Add(a, base.MemoryEA(m, 0, 17709700, 1))))
	if aS&1 == aR {
		goto b
	}
	h = *I(p.Add(a, v(u(l0))+1032))
	if e != 0 {
		goto l
	}
	aT = 0
	aU = *I(p.Add(a, base.MemoryEA(m, 0, 18376484, 4)))
	ad = aU + 1
	*I(p.Add(a, k[29])) = ad
	bt = *J(p.Add(a, base.MemoryEA(m, 0, 18376488, 8)))
	if bt != 0 {
		goto m
	}
	ae = 0
	C = c + 1056
	aV = m.G0
	l = aV - 16
	m.G0 = l
	af = Fn9115(m, ae, 1, l+8)
	a = m.M
	if af == ae {
		goto n
	}
	aW = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aW+28)), 0, 4))) = af
o:
	m.G0 = l + 16
	aX = 0
	bv = j(*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1064, 4))))
	bw = base.I64_div_u_s(bv, j(100))
	bx = *J(p.Add(a, v(u(c))+1056))
	av = 10000000
	by = base.I64_div_u_s(bw+bx*av, av)
	*J(p.Add(a, k[30])) = by
	Fn43773(m, aX, c+32, h)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
b:
	ar = e + 1
	if ar != 26 {
		e = ar
		goto g
	}
	m.G0 = c + 1072
	return
p:
	Y = 433701
	goto i
d:
	X = f + 4
	if X != 0 {
		w = V + w
		f = X
		goto h
	}
	goto p
q:
	ac = 433701
	goto k
e:
	ab = g + 4
	if ab != 0 {
		z = Z + z
		g = ab
		goto j
	}
	goto q
a:
	return
c:
	bs = 0
	*I(p.Add(a, k[29])) = bs
	goto b
r:
	bn = Fn9629(m, d)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Fn43773(m, 0, c+32, h)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bM = *J(p.Add(a, k[30]))
	if v(S-bM) < 51 {
		goto c
	}
	r = 0
	*I(p.Add(a, k[29])) = r
	*B(p.Add(a, k[31])) = b(r)
	R = c + 1056
	bq = m.G0
	s = bq - 16
	m.G0 = s
	aq = Fn9115(m, r, 1, s+8)
	a = m.M
	if aq == r {
		goto s
	}
	br = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(br+28)), 0, 4))) = aq
t:
	m.G0 = s + 16
	bO = j(*I(p.Add(a, v(u(c))+1064)))
	bP = base.I64_div_u_s(bO, j(100))
	bQ = *J(p.Add(a, v(u(c))+1056))
	aH = 10000000
	bR = base.I64_div_u_s(bP+bQ*aH, aH)
	*J(p.Add(a, k[30])) = bR
	goto c
l:
	Fn43773(m, e, c+32, h)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto b
m:
	aZ = i(*B(p.Add(a, base.MemoryEA(m, 0, 18376496, 1))))
	if aZ != 0 {
		ag = ad
		goto u
	}
	Fn43773(m, 0, c+32, h)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *I(p.Add(a, k[29]))
	ag = a1
u:
	if ag < 50 {
		goto b
	}
	ah = 0
	D = c + 1056
	a2 = m.G0
	n = a2 - 16
	m.G0 = n
	ai = Fn9115(m, ah, 1, n+8)
	a = m.M
	if ai == ah {
		goto v
	}
	a3 = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(a3+28)), 0, 4))) = ai
w:
	m.G0 = n + 16
	bA = j(*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1064, 4))))
	bB = base.I64_div_u_s(bA, j(100))
	bC = *J(p.Add(a, v(u(c))+1056))
	az = 10000000
	S = base.I64_div_u_s(bB+bC*az, az)
	a4 = i(*B(p.Add(a, k[31])))
	if a4 != 0 {
		goto x
	}
	bD = *J(p.Add(a, k[30]))
	if 50 < v(S-bD) {
		goto y
	}
	a5 = 1
	*B(p.Add(a, k[31])) = b(a5)
	goto c
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 4))) = 0
	as = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	at = 1000000000
	au = base.I64_div_u_s(as, at)
	*J(p.Add(a, u(C))) = au
	bu = as - au*at
	*U(p.Add(a, v(u(C))+8)) = u(bu)
	goto o
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4))) = 0
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	ax = 1000000000
	ay = base.I64_div_u_s(aw, ax)
	*J(p.Add(a, u(D))) = ay
	bz = aw - ay*ax
	*U(p.Add(a, v(u(D))+8)) = u(bz)
	goto w
y:
	ao = 0
	Q = c + 1056
	bj = m.G0
	q = bj - 16
	m.G0 = q
	ap = Fn9115(m, ao, 1, q+8)
	a = m.M
	if ap == ao {
		goto z
	}
	bk = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(bk+28)), 0, 4))) = ap
A:
	m.G0 = q + 16
	bl = 0
	bI = j(*I(p.Add(a, v(u(c))+1064)))
	bJ = base.I64_div_u_s(bI, j(100))
	bK = *J(p.Add(a, v(u(c))+1056))
	aD = 10000000
	bL = base.I64_div_u_s(bJ+bK*aD, aD)
	*J(p.Add(a, k[30])) = bL
	*I(p.Add(a, k[29])) = bl
	goto c
x:
	d = Fn9626(m, c+1056)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	E = 0
	aj = Fn64572(m, a7, 65536, E, E)
	a = m.M
	if aj == E {
		goto B
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8))) = 3
B:
	a8 = *I(p.Add(a, u(d)))
	F = 0
	ak = Fn64572(m, a8, 2, F, F)
	a = m.M
	if ak == F {
		goto C
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8))) = 10864
C:
	a9 = *I(p.Add(a, u(d)))
	G = 0
	al = Fn64572(m, a9, 128, G, G)
	a = m.M
	if al == G {
		goto D
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8))) = 11530
D:
	o = 26
E:
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[32]))), 0, 1))))
	if am == 47 {
		goto f
	}
	if am == 92 {
		goto f
	}
	H = -1
	an = o + H
	if an != H {
		o = an
		goto E
	}
	K = H
F:
	ba = *I(p.Add(a, u(d)))
	L = 0
	N = Fn64572(m, ba, 64, L, L)
	a = m.M
	if N == L {
		goto G
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4))) = 25 - K
	*I(p.Add(a, u(N))) = K + 513228
G:
	bb = *I(p.Add(a, u(d)))
	O = 0
	P = Fn64572(m, bb, 256, O, O)
	a = m.M
	if P == O {
		goto H
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4))) = 24
	*I(p.Add(a, u(P))) = 56922
H:
	bc = 0
	bd = *I(p.Add(a, k[29]))
	bE = *J(p.Add(a, k[30]))
	bF = S - bE
	*U(p.Add(a, v(u(c))+4)) = u(bF)
	*I(p.Add(a, u(c))) = bd
	be = Fn9627(m, d, 10864, c)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto I
	}
	goto r
f:
	K = o
	goto F
I:
	bg = i(m.ExcTag)
	bG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bh = Fn9629(m, d)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	{
		m.ExcTag = u(bg)
		m.ExcVals[0] = v(bG)
		m.ExcPending = 1
	}
	goto a
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4))) = 0
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	aB = 1000000000
	aC = base.I64_div_u_s(aA, aB)
	*J(p.Add(a, u(Q))) = aC
	bH = aA - aC*aB
	*U(p.Add(a, v(u(Q))+8)) = u(bH)
	goto A
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4))) = 0
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	aF = 1000000000
	aG = base.I64_div_u_s(aE, aF)
	*J(p.Add(a, u(R))) = aG
	bN = aE - aG*aF
	*U(p.Add(a, v(u(R))+8)) = u(bN)
	goto t
}
func Fn44140(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b7, c, aR, b8, b9, ca, f, cb, cc, o, s, cd, am, ce, aS, cf i
	var cg, ch, ci, cj, an, ck, cl, cm, R, cn, co, T, cp, aT, cq, ao i
	var cr, F, aU, U, aV, cs, ap, aW, aq, ct, cu, ar, cv, as, aX, at i
	var V, aY, e, cw, au, cx, G, aZ, a0, a1, t, a2, W, a3, X, av i
	var cy, aw, w, cz, cA, ax, ay, K, a4, az, x, g, Y, Z, y, L i
	var a5, z, a6, cB, a7, a8, cC, a9, ba, bb, cD, cE, bc, bd, aa, be i
	var bf, bg, A, bh, cF, bi, cG, bj, aA, ab, bk, N, aB, aC, ac, bl i
	var bm, bn, bo, cH, aD, aE, aF, ad, bp, aG, aH, aI, ae, bq, br, bs i
	var bt, bu, aJ, bv, q, cI, cJ, bw, bx, by, cK, cL, bz, bA, af, bB i
	var bC, bD, O, cM, bE, cN, cO, ag, bF, bG, bH, cP, cQ, bI, cR, cS i
	var cT, cU, bJ, cV, bK, cW, P, cX, bL, cY, aK, cZ, c0, bM, c1, aL i
	var c2, n, ah, aM, bN, bO, bP, bQ, c3, bR, c4, c5, ai, bS, aj, c6 i
	var c7, bT, c8, c9, aN, bU, da, bV, db, dc, dd, bW, de, df, aO, dg i
	var Q, ak, aP, bX, bY, bZ, b0, dh, di, dj, b1, dk, C, l, dl, dm i
	var dn, do, dp, dq, r i
	var dr d
	var al, E, b2, b3, b4, aQ, b5, b6, ds j
	_, _, _, _, _ = cf, cP, cR, db, dp
	b7 = m.G0
	c = b7 - 1152
	m.G0 = c
	aR = c + 112
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	b9 = *I(p.Add(a, v(u(l0))+92))
	ca = *I(p.Add(a, v(u(l0))+96))
	f = Fn44141(m, b8, aR, b9, ca)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aR+f)), 0, 1))) = b(cc)
	o = f + 2
	s = 1
	cd = i(*B(p.Add(a, v(u(l0))+116)))
	if cd != s {
		goto p
	}
	am = Fn52206(m, f+7, 16)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if am == 0 {
		r = s
		goto b
	}
	aS = am + o
	cf = 0
	cg = *I(p.Add(a, base.MemoryEA(m, 0, 878768, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4))) = cg
	ch = i(*B(p.Add(a, base.MemoryEA(m, 0, 878772, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aS+4)), 0, 1))) = b(ch)
	C = f + 6
	l = am
c:
	dl = 64
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(dl)
	if f == 0 {
		goto q
	}
	base.MemoryCopy(m, l+1, c+112, f)
q:
	dm = 61
	*B(p.Add(a, base.MemoryEA(m, v(u(l+f+1)), 0, 1))) = b(dm)
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	do = *I(p.Add(a, base.MemoryEA(m, v(u(dn)), 48, 4)))
	dp = m.T0[do].(func(*base.Module, i, i, i, i) i)(m, l1, l, C, 15060140)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	Fn9058(m, l)
	a = m.M
	r = 0
b:
	m.G0 = c + 1152
	return r
a:
	return 0
p:
	ci = *I(p.Add(a, v(u(l0))+108))
	switch ci {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	default:
		r = s
		goto b
	case 4:
		goto u
	}
v:
	di = *I(p.Add(a, v(u(c))+96))
	dj = i(*B(p.Add(a, v(u(c))+108)))
	if dj != 1 {
		goto w
	}
	b1 = 0
	*I(p.Add(a, v(u(c))+104)) = b1
	*B(p.Add(a, v(u(c))+108)) = b(b1)
	dk = *I(p.Add(a, v(u(c))+92))
	Fn9058(m, dk)
	a = m.M
w:
	C = di + o
	l = ar
	goto c
r:
	bK = 1
	cW = *I(p.Add(a, v(u(l0))+104))
	P = Fn52206(m, f+cW<<(uint(bK)%32)+82, 16)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	if P == 0 {
		r = bK
		goto b
	}
	bL = P + o
	cY = *I(p.Add(a, v(u(l0))+112))
	aK = Fn52007(m, cY, 0)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if aK != 0 {
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(bL)), 0, 4))) = 4144959
	C = f + 5
	l = P
	goto c
u:
	ar = Fn52206(m, f+86, 16)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if ar == 0 {
		r = s
		goto b
	}
	as = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 1))) = b(as)
	aX = 84
	*I(p.Add(a, v(u(c))+104)) = aX
	*I(p.Add(a, v(u(c))+100)) = 15060140
	*I(p.Add(a, v(u(c))+96)) = aX
	*I(p.Add(a, v(u(c))+92)) = ar + o
	*I(p.Add(a, v(u(c))+56)) = as
	*I(p.Add(a, v(u(c))+52)) = c + 56
	*I(p.Add(a, v(u(c))+44)) = 9
	*B(p.Add(a, v(u(c))+48)) = b(as)
	*J(p.Add(a, v(u(c))+36)) = 1
	at = *I(p.Add(a, v(u(l0))+100))
	V = 2
	aY = at + V
	e = c + 36
	cw = i(*S(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 1))))
	au = i(*S(p.Add(a, base.MemoryEA(m, v(u(at)), 1, 1))))
	cx = m.G0
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	aZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 1))))
	a0 = cw - au
	a1 = 9
	t = base.I32_div_s(a0, a1)
	a2 = -9
	W = t*a2 + a0
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(W<<(uint(V)%32)+i(k[33]))), 0, 4)))
	X = base.I32_div_s(au, a1)
	av = X*a2 + au
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(av<<(uint(V)%32)+i(k[33]))), 0, 4)))
	aw = a3 + (t+X)<<(uint(V)%32) + cy
	w = cx - (aw+15)&-16
	if aw == 0 {
		goto y
	}
	base.MemoryCopy(m, w, aY, aw)
y:
	cz = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	cA = cz ^ 128
	*B(p.Add(a, u(w))) = b(cA)
	ax = 0
	ay = t + base.B2i32(ax < W)
	K = *I(p.Add(a, v(u(e))+8))
	if X+base.B2i32(ax < av)+ay <= K {
		x = W
		g = w
		Y = t
		Z = X
		y = av
		L = ax
		goto g
	}
	if K < ay {
		goto z
	}
	x = W
	g = w
	Y = t
	Z = K - ay
	y = 0
	L = 1
g:
	a5 = -1
	z = aZ>>7 ^ a5
	a6 = 9
	*I(p.Add(a, v(u(e))+4)) = Z*a6 + y
	*I(p.Add(a, u(e))) = Y*a6 + x
	cB = i(u((aZ^a5)&128) >> 7)
	*B(p.Add(a, v(u(e))+12)) = b(cB)
	if x == 0 {
		bj = g
		goto h
	}
	a7 = x << 2
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7+i(k[33]))), 0, 4)))
	switch a8 + -1 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	default:
		A = 0
	}
d:
	bh = A ^ z
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = bh
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(a7+i(k[34]))), 0, 4)))
	if u(cF) <= u(bh) {
		goto i
	}
	bi = g + a8
	if A == z {
		goto E
	}
	aA = G + 4
	ab = bi
F:
	bk = Y << 2
	if bk == 0 {
		aF = aA
		ad = ab
		goto G
	}
	N = aA
	aB = ab
H:
	aC = 8
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	bl = 24
	bm = 65280
	bn = ac<<(uint(bl)%32) | ac&bm<<(uint(aC)%32) | (i(u(ac)>>(uint(aC)%32))&bm | i(u(ac)>>(uint(bl)%32)))
	bo = bn ^ z
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = bo
	if 999999999 < u(bo) {
		ag = aC
		goto e
	}
	if u(G) < u(N) {
		goto I
	}
	if bn == z {
		goto J
	}
I:
	aD = N + 4
K:
	aE = aB + 4
	if u(aE) < u(ab+bk) {
		N = aD
		aB = aE
		goto H
	}
	aF = aD
	ad = aE
G:
	bp = Z << 2
	if bp == 0 {
		bv = aF
		q = ad
		goto L
	}
	aG = aF
	aH = ad
M:
	aI = 8
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	bq = 24
	br = 65280
	bs = ae<<(uint(bq)%32) | ae&br<<(uint(aI)%32) | (i(u(ae)>>(uint(aI)%32))&br | i(u(ae)>>(uint(bq)%32))) ^ z
	*I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4))) = bs
	if 999999999 < u(bs) {
		ag = aI
		goto e
	}
	bt = 4
	bu = aG + bt
	aJ = aH + bt
	if u(aJ) < u(ad+bp) {
		aG = bu
		aH = aJ
		goto M
	}
	bv = bu
	q = aJ
L:
	if y == 0 {
		goto N
	}
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(y<<2+i(k[33]))), 0, 4)))
	switch cI + -1 {
	case 0:
		goto O
	case 1:
		goto P
	case 2:
		goto Q
	case 3:
		goto R
	default:
		O = 0
	}
f:
	cM = *I(p.Add(a, base.MemoryEA(m, v(u((9-y)<<2+i(k[35]))), 0, 4)))
	bE = (O ^ z) * cM
	*I(p.Add(a, base.MemoryEA(m, v(u(bv)), 0, 4))) = bE
	if 999999999 < u(bE) {
		goto i
	}
N:
	cN = *I(p.Add(a, u(e)))
	if cN == 0 {
		goto S
	}
	bH = L
T:
	cP = Fn28811(m, c+36, 30, bH)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto j
	}
	bI = 0
	cR = Fn28812(m, 30, c+36, bI, bI, c+92)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto j
	}
	goto v
t:
	R = Fn52206(m, f+24, 16)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if R == 0 {
		r = s
		goto b
	}
	co = *I(p.Add(a, v(u(l0))+100))
	al = *J(p.Add(a, base.MemoryEA(m, v(u(co)), 0, 8)))
	T = R + o
	cp = i(*B(p.Add(a, v(u(l0))+117)))
	if cp&1 != 0 {
		goto U
	}
	aT = -10
V:
	cq = m.G0
	ao = cq - 16
	m.G0 = ao
	if -1 < al {
		E = al
		F = T
		goto k
	}
	if -1 < aT {
		E = al
		F = T
		goto k
	}
	cr = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))) = b(cr)
	E = 0 - al
	F = T + 1
k:
	aU = Fn65655(m, ao+15, E)
	a = m.M
	U = F + aU
	if aU&1 != 0 {
		goto W
	}
	ap = U
	b4 = E
X:
	if u(ap) <= u(F) {
		goto Y
	}
	aW = ap
	aQ = b4
Z:
	aq = aW + -2
	b5 = 100
	b6 = base.I64_div_u_s(aQ, b5)
	ct = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(aQ-b6*b5)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 2))) = h(ct)
	if u(F) < u(aq) {
		aW = aq
		aQ = b6
		goto Z
	}
Y:
	cu = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))) = b(cu)
	m.G0 = ao + 16
	C = U - R
	l = R
	goto c
s:
	cj = *I(p.Add(a, v(u(l0))+100))
	dr = *D(p.Add(a, base.MemoryEA(m, v(u(cj)), 0, 8)))
	an = Fn52206(m, f+37, 16)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if an == 0 {
		r = s
		goto b
	}
	cl = Fn65639(m, dr, 1, 34, an+o, 0)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	C = cl + o
	l = an
	goto c
U:
	aT = 10
	goto V
W:
	aV = U + -1
	b2 = 10
	b3 = base.I64_div_u_s(E, b2)
	cs = base.I32_wrap_i64(E-b3*b2) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 1))) = b(cs)
	ap = aV
	b4 = b3
	goto X
j:
	cT = i(m.ExcTag)
	ds = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cU = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 1))))
	if cU != 1 {
		goto aa
	}
	bJ = 0
	*I(p.Add(a, v(u(c))+104)) = bJ
	*B(p.Add(a, v(u(c))+108)) = b(bJ)
	cV = *I(p.Add(a, v(u(c))+92))
	Fn9058(m, cV)
	a = m.M
aa:
	{
		m.ExcTag = u(cT)
		m.ExcVals[0] = v(ds)
		m.ExcPending = 1
	}
	goto a
z:
	a4 = 2
	az = 0
	x = az
	g = w + a3 + (t-K)<<(uint(a4)%32)
	Y = K
	Z = az
	y = az
	L = a4
	goto g
l:
	bH = bG
	goto T
e:
	bF = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = bF
	*B(p.Add(a, v(u(e))+12)) = b(bF)
	*J(p.Add(a, u(e))) = 1
	bG = ag
	goto l
i:
	ag = 8
	goto e
h:
	aA = G
	ab = bj
	goto F
D:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	be = 24
	bf = 65280
	bg = 8
	A = aa<<(uint(be)%32) | aa&bf<<(uint(bg)%32) | (i(u(aa)>>(uint(bg)%32))&bf | i(u(aa)>>(uint(be)%32)))
	goto d
C:
	bb = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	cD = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))))
	cE = i(*B(p.Add(a, v(u(g))+1)))
	bc = bb&255<<16 | cD | cE<<8
	if bb < 0 {
		goto ab
	}
	bd = bc
ac:
	A = bd
	goto d
B:
	a9 = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	ba = 8
	A = base.I32_extend16_s(a9<<(uint(ba)%32) | i(u(a9)>>(uint(ba)%32)))
	goto d
A:
	cC = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	A = cC
	goto d
ab:
	bd = bc | -16777216
	goto ac
E:
	cG = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = cG - x
	bj = bi
	goto h
J:
	cH = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = cH + -9
	aD = N
	goto K
R:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	bB = 24
	bC = 65280
	bD = 8
	O = af<<(uint(bB)%32) | af&bC<<(uint(bD)%32) | (i(u(af)>>(uint(bD)%32))&bC | i(u(af)>>(uint(bB)%32)))
	goto f
Q:
	by = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	cK = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 2, 1))))
	cL = i(*B(p.Add(a, v(u(q))+1)))
	bz = by&255<<16 | cK | cL<<8
	if by < 0 {
		goto ad
	}
	bA = bz
ae:
	O = bA
	goto f
P:
	bw = i(*H(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 2))))
	bx = 8
	O = base.I32_extend16_s(bw<<(uint(bx)%32) | i(u(bw)>>(uint(bx)%32)))
	goto f
O:
	cJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	O = cJ
	goto f
ad:
	bA = bz | -16777216
	goto ae
S:
	cO = *I(p.Add(a, v(u(e))+4))
	if cO != 0 {
		bG = L
		goto l
	}
	ag = L
	goto e
x:
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = 0
	*I(p.Add(a, v(u(c))+20)) = 1555618
	*I(p.Add(a, v(u(c))+16)) = c0
	bM = 16
	c1 = m.G0
	aL = c1 - bM
	*I(p.Add(a, base.MemoryEA(m, v(u(aL)), 12, 4))) = c + bM
	c2 = *I(p.Add(a, v(u(aL))+12))
	n = bL
	ah = 545311
	aM = c2
m:
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(bN)
	if bN == 0 {
		goto af
	}
	bO = 1
	n = n + bO
	ah = ah + bO
	goto m
ag:
	bR = *I(p.Add(a, v(u(l0))+104))
	if bR == 0 {
		goto ah
	}
	c4 = *I(p.Add(a, v(u(l0))+100))
	c5 = 30768
	*H(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 2))) = h(c5)
	ai = n + 2
	bS = bR
	aj = c4
ai:
	c6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 1))))
	c7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(c6)>>4))), 10108264, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))) = b(c7)
	bT = 1
	c8 = i(*B(p.Add(a, u(aj))))
	c9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c8&15+i(k[36]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai+bT)), 0, 1))) = b(c9)
	aN = ai + 2
	bU = bS + -1
	if bU != 0 {
		ai = aN
		bS = bU
		aj = aj + bT
		goto ai
	}
	da = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 1))) = b(da)
	bW = aN
aj:
	de = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 20, 4)))
	*I(p.Add(a, v(u(c))+4)) = 0
	*I(p.Add(a, u(c))) = de
	df = m.G0
	aO = df - 16
	*I(p.Add(a, base.MemoryEA(m, v(u(aO)), 12, 4))) = c
	dg = *I(p.Add(a, v(u(aO))+12))
	Q = bW
	ak = 1534288
	aP = dg
n:
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))) = b(bX)
	if bX == 0 {
		goto ak
	}
	bY = 1
	Q = Q + bY
	ak = ak + bY
	goto n
al:
	c3 = 0
	*B(p.Add(a, u(n))) = b(c3)
	goto ag
af:
	bP = aM + 4
	*I(p.Add(a, v(u(aL))+12)) = bP
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4)))
	if bQ != 0 {
		ah = bQ
		aM = bP
		goto m
	}
	goto al
ah:
	bV = n + 2
	db = 0
	dc = i(*B(p.Add(a, base.MemoryEA(m, 0, 1500432, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(bV)), 0, 1))) = b(dc)
	dd = i(*H(p.Add(a, k[37])))
	*H(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 2))) = h(dd)
	bW = bV
	goto aj
am:
	C = Q - P
	l = P
	goto c
o:
	dh = 0
	*B(p.Add(a, u(Q))) = b(dh)
	goto am
ak:
	bZ = aP + 4
	*I(p.Add(a, v(u(aO))+12)) = bZ
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	if b0 != 0 {
		ak = b0
		aP = bZ
		goto n
	}
	goto o
	goto o
}
func Fn44328(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int64, l5 int32, l6 int64, l7 int64, l8 int32, l9 int32) int32 {
	a := m.M
	var l, d, n, P, o, Q, q, R, r, s, t, w, T, x, f, U i
	var y, g, e, z, V, A, W, X, Y, Z, C, aa, ab, ac, ad, ae i
	var af, ag, ah, D, ai, aj, ak, al, am, E, an, F, G, ao, ap, K i
	var L, N i
	var c, aq, ar, O, as, at, au, av, aw, ax, ay, az, aA, aB j
	_, _, _ = W, Y, ab
	l = l5
	d = 0
	n = m.G0
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = c
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 2))) = h(d)
	*J(p.Add(a, v(u(l0))+72)) = c
	*I(p.Add(a, v(u(l0))+64)) = d
	*I(p.Add(a, v(u(l0))+56)) = 33
	*J(p.Add(a, v(u(l0))+40)) = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 1))) = b(d)
	*J(p.Add(a, v(u(l0))+84)) = 1095216660480
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 8))) = c
	*J(p.Add(a, v(u(l0))+136)) = l7
	*J(p.Add(a, v(u(l0))+128)) = l6
	*B(p.Add(a, v(u(l0))+122)) = b(d)
	*B(p.Add(a, v(u(l0))+121)) = b(l)
	P = 1
	*B(p.Add(a, v(u(l0))+120)) = b(P)
	*J(p.Add(a, v(u(l0))+112)) = l4
	*J(p.Add(a, v(u(l0))+104)) = l3
	*I(p.Add(a, v(u(l0))+92)) = 10996780
	*I(p.Add(a, u(l0))) = 10996760
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 4))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+48)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+184)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 8))) = c
	o = Fn9646(m, l0+192, 9359917)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 8))) = 0
	*I(p.Add(a, v(u(l0))+208)) = l9
	*I(p.Add(a, v(u(l0))+204)) = l8
	q = l0 + 40
	if l == 0 {
		goto d
	}
	R = i(*B(p.Add(a, v(u(l0))+120)))
	*B(p.Add(a, v(u(l0))+122)) = b(R)
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 288, 4))) = l1
	*I(p.Add(a, v(u(l0))+268)) = l0 + 88
	*I(p.Add(a, v(u(l0))+264)) = q
	*J(p.Add(a, v(u(l0))+252)) = 1
	r = 0
	*I(p.Add(a, v(u(l0))+236)) = r
	s = 1
	*B(p.Add(a, v(u(l0))+232)) = b(s)
	*I(p.Add(a, v(u(l0))+228)) = r
	*I(p.Add(a, v(u(l0))+224)) = 11011844
	*I(p.Add(a, v(u(l0))+92)) = 11011736
	*I(p.Add(a, u(l0))) = 11011684
	if l2 != 0 {
		goto e
	}
	t = s
f:
	*I(p.Add(a, v(u(l0))+248)) = t
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4512, 4)))
	*I(p.Add(a, v(u(l0))+240)) = w
	*I(p.Add(a, v(u(l0))+60)) = w
	T = *I(p.Add(a, v(u(l1))+1792))
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4528, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = aq
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(l1+i(k[38]))), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+48)), 0, 8))) = ar
	O = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 424, 8))) = O
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+432)), 0, 8))) = O
	*I(p.Add(a, u(l0))) = 11011684
	if T == 2 {
		goto g
	}
	x = 0
h:
	*H(p.Add(a, v(u(l0))+80)) = h(x)
	*J(p.Add(a, v(u(l0))+72)) = 0
	*I(p.Add(a, v(u(l0))+92)) = 11011736
	*I(p.Add(a, v(u(l0))+224)) = 11011752
	f = Fn9646(m, l0+440, 9359917)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	y = l0 + 176
	g = l0 + 424
	e = *I(p.Add(a, v(u(l0))+288))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 6544, 4)))
	if z < 1 {
		goto i
	}
	*I(p.Add(a, v(u(l0))+368)) = z
	*I(p.Add(a, v(u(l0))+360)) = 1
	as = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 6552, 8)))
	*J(p.Add(a, v(u(l0))+376)) = as
	V = 0
	*B(p.Add(a, v(u(l0))+384)) = b(V)
	at = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 6560, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = at
	A = l0 + 432
	au = *J(p.Add(a, base.MemoryEA(m, v(u(e+i(k[39]))), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = au
	W = Fn9696(m, f, e+6576)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	av = *J(p.Add(a, u(g)))
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = av
	aw = *J(p.Add(a, u(A)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+184)), 0, 8))) = aw
	Y = Fn9696(m, o, f)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
j:
	am = *I(p.Add(a, v(u(l0))+368))
	*I(p.Add(a, v(u(l0))+160)) = am
	aB = *J(p.Add(a, v(u(l0))+376))
	*J(p.Add(a, v(u(l0))+168)) = aB
	E = *I(p.Add(a, v(u(l0))+288))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 6580, 4)))
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 6587, 1))))
	G = *I(p.Add(a, v(u(l0))+264))
	ao = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 42, 1))) = b(ao)
	ap = *I(p.Add(a, v(u(l0))+360))
	if ap == 2 {
		goto k
	}
	K = 33
l:
	if F < 0 {
		goto m
	}
	L = F
n:
	if L != 0 {
		goto o
	}
	N = K
p:
	*I(p.Add(a, v(u(G))+16)) = N
	return l0
b:
	return 0
e:
	t = 2
	goto f
g:
	x = 128
	goto h
c:
	ah = i(m.ExcTag)
	aA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = n
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4))) = 11011844
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4)))
	if D == 0 {
		goto q
	}
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 1))))
	if ai != 1 {
		goto r
	}
	Fn9058(m, D)
	a = m.M
r:
	*I(p.Add(a, v(u(l0))+228)) = 0
q:
	*I(p.Add(a, v(u(l0))+92)) = 10996780
	*I(p.Add(a, u(l0))) = 10996760
	aj = i(*S(p.Add(a, v(u(l0))+203)))
	if -1 < aj {
		goto s
	}
	ak = *I(p.Add(a, v(u(l0))+192))
	al = *I(p.Add(a, v(u(l0))+200))
	Fn9018(m, ak, al&2147483647)
	a = m.M
s:
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(aA)
		m.ExcPending = 1
	}
	goto b
a:
	ad = i(m.ExcTag)
	az = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = n
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 451, 1))))
	if -1 < ae {
		goto t
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	ag = *I(p.Add(a, v(u(l0))+448))
	Fn9018(m, af, ag&2147483647)
	a = m.M
t:
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(az)
		m.ExcPending = 1
	}
	goto c
i:
	C = 0
	*B(p.Add(a, v(u(l0))+384)) = b(C)
	*I(p.Add(a, v(u(l0))+360)) = 2
	*J(p.Add(a, v(u(l0))+376)) = 0
	*I(p.Add(a, v(u(l0))+368)) = C
	Fn65744(m, g)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = ax
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(l0+432)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+184)), 0, 8))) = ay
	ab = Fn9696(m, o, f)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto j
k:
	K = 34
	goto l
m:
	L = an
	goto n
o:
	N = 42
	goto p
}
func Fn46023(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, e, ac, q, ad, ae, z, A, C, D, r, s, E, F, G, H i
	var K, L, af, g, N, n, ag, c, o, ah, ai, aj, t, w, ak, al i
	var O, am, P, an, f, h, ao, ap, aq, ar, x, Q, as, at, R, au i
	var T, av, y, U, d, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG i
	var aH, aI, aJ, V, aK, aL, aM, aN, W, aO, aP, aQ, aR, X, l i
	var aS, Y, aT, Z, aU, aa, aV j
	ab = m.G0
	e = ab - 32
	m.G0 = e
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if ac == 8 {
		goto n
	}
	base.MemoryCopy(m, l2, i(1142480), i(62))
a:
	l = 1
d:
	m.G0 = e + 32
	return l
n:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if ad != 0 {
		base.MemoryCopy(m, l2, i(1278261), i(51))
		goto a
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if ae != 0 {
		goto f
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if A == 0 {
		goto f
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	if D == 16 {
		goto o
	}
	if D != 0 {
		goto g
	}
f:
	base.MemoryCopy(m, l2, i(1274097), i(51))
	goto a
p:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	if af != 0 {
		goto h
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	if g == 0 {
		goto h
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	if N != 0 {
		goto q
	}
h:
	base.MemoryCopy(m, l2, i(1278921), i(51))
	goto a
g:
	base.MemoryCopy(m, l2, i(1221021), i(52))
	goto a
o:
	r = A
	s = 279815
	E = 16
r:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if F != G {
		goto s
	}
	H = 1
	K = E + -1
	if K != 0 {
		r = r + H
		s = s + H
		E = K
		goto r
	}
	L = 0
t:
	if L == 0 {
		goto p
	}
	goto g
s:
	L = F - G
	goto t
q:
	n = 0
	ag = m.G0
	c = ag - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = g
	*I(p.Add(a, v(u(c))+8)) = n
	o = 1
	switch N + -32 {
	case 0:
		goto u
	default:
		f = o
	case 4:
		goto i
	case 6:
		goto v
	}
b:
	m.G0 = c + 16
	if f != 0 {
		base.MemoryCopy(m, l2, i(1278972), i(57))
		goto a
	}
	h = *I(p.Add(a, v(u(l1))+4))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	if ao != 0 {
		goto w
	}
	ap = *I(p.Add(a, v(u(l1))+12))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 12, 4)))
	if aq != 0 {
		goto x
	}
w:
	base.MemoryCopy(m, l2, i(1277161), i(47))
	goto a
j:
	f = 0
	goto b
i:
	t = 1
	w = -16
y:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(k[40]))), 0, 4)))
	al = Fn65746(m, ak, c+12, n)
	a = m.M
	if al != 0 {
		f = t
		goto b
	}
	O = *I(p.Add(a, v(u(c))+12))
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	if am != 45 {
		f = t
		goto b
	}
	*I(p.Add(a, v(u(c))+12)) = O + 1
	P = w + 4
	if P != 0 {
		w = P
		goto y
	}
	an = Fn65746(m, 6, c+12, n)
	a = m.M
	if an != 0 {
		f = t
		goto b
	}
	goto j
v:
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if ai != 123 {
		f = o
		goto b
	}
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 37, 1))))
	if aj != 125 {
		f = o
		goto b
	}
	*I(p.Add(a, v(u(c))+12)) = g + 1
	goto i
u:
	ah = Fn65746(m, 16, c+12, n)
	a = m.M
	if ah == 0 {
		goto j
	}
	f = o
	goto b
x:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	if ar != 2 {
		goto k
	}
	x = *I(p.Add(a, v(u(l1))+8))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4)))
	if Q == 0 {
		goto k
	}
	aS = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8)))
	Y = -65536
	if v(Y) < v(aS+Y) {
		goto z
	}
k:
	base.MemoryCopy(m, l2, i(1371159), i(70))
	goto a
z:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	if as != 0 {
		base.MemoryCopy(m, l2, i(1302481), i(75))
		goto a
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4)))
	if at != 2 {
		goto l
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 4)))
	if R == 0 {
		goto l
	}
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8)))
	Z = -101
	if v(Z) < v(aT+Z) {
		goto A
	}
l:
	base.MemoryCopy(m, l2, i(1374196), i(78))
	goto a
A:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 4)))
	if au != 2 {
		goto m
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 28, 4)))
	if T == 0 {
		goto m
	}
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8)))
	aa = -101
	if v(aa) < v(aU+aa) {
		goto B
	}
m:
	base.MemoryCopy(m, l2, i(1374274), i(80))
	goto a
B:
	av = m.G1
	y = *I(p.Add(a, base.MemoryEA(m, v(u(av+384)), 0, 4)))
	if y == 0 {
		base.MemoryCopy(m, l2, i(1185512), i(90))
		goto a
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4260, 4)))
	d = Fn9646(m, e+20, 9359917)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto c
	}
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 825, 1))))
	if ax&128 != 0 {
		goto C
	}
	Fn15659(m, e+18, U, 859448, 23)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto D
	}
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 18, 1))))
	aH = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < aH {
		goto E
	}
	aI = *I(p.Add(a, u(d)))
	aJ = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, aI, aJ&2147483647)
	a = m.M
E:
	V = 1
	if aG&V != 0 {
		goto e
	}
	*I(p.Add(a, u(e))) = 859439
	Fn52178(m, 1227, 0, e)
	a = m.M
	aK = m.ExcPending
	if aK == 0 {
		l = V
		goto d
	}
c:
	return 0
e:
	aL = *I(p.Add(a, v(u(y))+64))
	if aL == 0 {
		goto F
	}
	base.MemoryCopy(m, l2, i(1162721), i(73))
	goto a
C:
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < aD {
		goto e
	}
	aE = *I(p.Add(a, u(d)))
	aF = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, aE, aF&2147483647)
	a = m.M
	goto e
D:
	az = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	aA = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < aA {
		goto G
	}
	aB = *I(p.Add(a, u(d)))
	aC = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, aB, aC&2147483647)
	a = m.M
G:
	{
		m.ExcTag = u(az)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
	goto c
F:
	aM = Fn23824(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto c
	}
	if aM != 0 {
		base.MemoryCopy(m, l2, i(1193392), i(75))
		goto a
	}
	W = 1
	aO = Fn46041(m, l0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto c
	}
	if aO != 0 {
		l = W
		goto d
	}
	aQ = Fn46042(m, l1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto c
	}
	if aQ != 0 {
		l = W
		goto d
	}
	X = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(X)
	l = X
	goto d
}
func Fn46697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var N, ap, c, d, aq, ar, as, t, at, au, av, e, aw, ax, ay, az i
	var O, aA, f, aB, P, aC, Q, aD, aE, w, R, r, aF, aG, T, s i
	var aH, V, aI, g, aJ, W, aK, X, aL, aM, x, Y, Z, aa, aN, k i
	var aO, ab, aP, ac, aQ, aR, y, ad, ae, aS, af, aT, l, aU, ag, aV i
	var ah, aW, aX, z, ai, aj, q, aY, aZ, A, a0, a1, n, a2, a3, a4 i
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, ak, bi, bj i
	var bk, bl, bm, bn, bo, bp, bq, br, C, bs i
	var al, D, am, E, an, F, ao, G, bt, o, bu, bv, bw, K, bx, L j
	_ = at
	N = 0
	ap = m.G0
	c = ap - 304
	m.G0 = c
	d = Fn17578(m, c+240, N, 1024, N)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	as = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if as < 0 {
		goto f
	}
	t = l1
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = t
	*I(p.Add(a, v(u(c))+8)) = t
	at = Fn24843(m, d, c+8)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 4)))
	switch av {
	case 0:
		goto h
	case 1:
		e = 1090467
		goto a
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
	}
	e = 1182752
a:
	*I(p.Add(a, v(u(c))+4)) = e
	*I(p.Add(a, u(c))) = 1469166
	Fn52178(m, 3069, 0, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
y:
	C = 1
d:
	bs = *I(p.Add(a, v(u(d))+28))
	if bs == 0 {
		goto z
	}
	L = 0
	*J(p.Add(a, u(d))) = L
	*J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8))) = L
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = L
z:
	Fn17598(m, d)
	a = m.M
	Fn17563(m, d+32)
	a = m.M
	m.G0 = c + 304
	return C
c:
	return 0
f:
	t = ar
	goto g
A:
	if base.B2i32(l5 == 0)|A != 0 {
		goto B
	}
	bf = i(*S(p.Add(a, base.MemoryEA(m, v(u(l5)), 11, 1))))
	if -1 < bf {
		goto C
	}
	bg = *I(p.Add(a, u(l5)))
	Fn9058(m, bg)
	a = m.M
C:
	bx = *J(p.Add(a, base.MemoryEA(m, v(u(c+212)), 0, 8)))
	*J(p.Add(a, u(l5))) = bx
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(c+220)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l5+8)), 0, 4))) = bh
	ak = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 223, 1))) = b(ak)
	*B(p.Add(a, v(u(c))+212)) = b(ak)
e:
	bk = *I(p.Add(a, v(u(c))+124))
	if -1 < bk {
		goto D
	}
	bl = *I(p.Add(a, v(u(c))+128))
	Fn9058(m, bl)
	a = m.M
D:
	bm = *I(p.Add(a, v(u(c))+52))
	if -1 < bm {
		goto E
	}
	bn = *I(p.Add(a, v(u(c))+56))
	Fn9058(m, bn)
	a = m.M
E:
	bo = *I(p.Add(a, v(u(c))+12))
	if -1 < bo {
		goto F
	}
	bp = *I(p.Add(a, v(u(c))+16))
	Fn9058(m, bp)
	a = m.M
F:
	bq = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < bq {
		C = A
		goto d
	}
	br = *I(p.Add(a, u(s)))
	Fn9058(m, br)
	a = m.M
	C = A
	goto d
b:
	bd = i(m.ExcTag)
	bw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	be = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	if be == 0 {
		goto G
	}
	K = 0
	*J(p.Add(a, u(d))) = K
	*J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8))) = K
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = K
G:
	Fn17598(m, d)
	a = m.M
	Fn17563(m, d+32)
	a = m.M
	{
		m.ExcTag = u(bd)
		m.ExcVals[0] = v(bw)
		m.ExcPending = 1
	}
	goto c
h:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	ay = m.T0[ax].(func(*base.Module, i, i) i)(m, l4, d)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	if ay != 0 {
		goto y
	}
	O = 389276
	aA = m.G0
	f = aA - 32
	m.G0 = f
	aB = Fn9478(m, O)
	a = m.M
	P = f + 16
	al = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = al
	*I(p.Add(a, u(P))) = O
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = al
	aC = 1029
	*H(p.Add(a, base.MemoryEA(m, v(u(f)), 22, 2))) = h(aC)
	*J(p.Add(a, u(f))) = base.I64_extend_i32_u(aB)
	Fn17639(m, f+28, d, f)
	a = m.M
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4)))
	aD = *I(p.Add(a, v(u(d))+16))
	aE = *I(p.Add(a, u(d)))
	if Q == aD+aE*48 {
		goto H
	}
	r = Q + 24
I:
	m.G0 = f + 32
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	aG = i(*H(p.Add(a, base.MemoryEA(m, v(u(r)), 22, 2))))
	if aG&4096 != 0 {
		goto J
	}
	T = aF
K:
	s = Fn11138(m, c+228, T)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	V = 97900
	aI = m.G0
	g = aI - 32
	m.G0 = g
	aJ = Fn9478(m, V)
	a = m.M
	W = g + 16
	am = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8))) = am
	*I(p.Add(a, u(W))) = V
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = am
	aK = 1029
	*H(p.Add(a, base.MemoryEA(m, v(u(g)), 22, 2))) = h(aK)
	*J(p.Add(a, u(g))) = base.I64_extend_i32_u(aJ)
	Fn17639(m, g+28, d, g)
	a = m.M
	X = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4)))
	aL = *I(p.Add(a, v(u(d))+16))
	aM = *I(p.Add(a, u(d)))
	if X == aL+aM*48 {
		goto L
	}
	Z = X + 24
M:
	m.G0 = g + 32
	aa = 283417
	aN = m.G0
	k = aN - 32
	m.G0 = k
	aO = Fn9478(m, aa)
	a = m.M
	ab = k + 16
	an = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8))) = an
	*I(p.Add(a, u(ab))) = aa
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = an
	aP = 1029
	*H(p.Add(a, base.MemoryEA(m, v(u(k)), 22, 2))) = h(aP)
	*J(p.Add(a, u(k))) = base.I64_extend_i32_u(aO)
	Fn17639(m, k+28, d, k)
	a = m.M
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 4)))
	aQ = *I(p.Add(a, v(u(d))+16))
	aR = *I(p.Add(a, u(d)))
	if ac == aQ+aR*48 {
		goto N
	}
	ae = ac + 24
O:
	m.G0 = k + 32
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	af = 283377
	aT = m.G0
	l = aT - 32
	m.G0 = l
	aU = Fn9478(m, af)
	a = m.M
	ag = l + 16
	ao = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8))) = ao
	*I(p.Add(a, u(ag))) = af
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = ao
	aV = 1029
	*H(p.Add(a, base.MemoryEA(m, v(u(l)), 22, 2))) = h(aV)
	*J(p.Add(a, u(l))) = base.I64_extend_i32_u(aU)
	Fn17639(m, l+28, d, l)
	a = m.M
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 4)))
	aW = *I(p.Add(a, v(u(d))+16))
	aX = *I(p.Add(a, u(d)))
	if ah == aW+aX*48 {
		goto P
	}
	aj = ah + 24
Q:
	m.G0 = l + 32
	bt = j(*U(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))))
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = q
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 4))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 4))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(c+220)), 0, 4))) = q
	*J(p.Add(a, v(u(c))+8)) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 212, 8))) = o
	*B(p.Add(a, v(u(c))+208)) = b(q)
	*J(p.Add(a, v(u(c))+200)) = bt
	*I(p.Add(a, v(u(c))+196)) = aS
	*I(p.Add(a, v(u(c))+192)) = l0
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 424, 4)))
	A = m.T0[aZ].(func(*base.Module, i, i, i) i)(m, l3, c+8, Z)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto R
	}
	goto A
x:
	e = 1182569
	goto a
w:
	e = 1182661
	goto a
v:
	e = 1193202
	goto a
u:
	e = 1193172
	goto a
t:
	e = 1283635
	goto a
s:
	e = 1251504
	goto a
r:
	e = 1251460
	goto a
q:
	e = 1251424
	goto a
p:
	e = 1310455
	goto a
o:
	e = 1251532
	goto a
n:
	e = 1124916
	goto a
m:
	e = 1193758
	goto a
l:
	e = 1193805
	goto a
k:
	e = 1193724
	goto a
j:
	e = 1261865
	goto a
i:
	e = 1155746
	goto a
H:
	w = m.G1
	R = w + 400
	D = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8))) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(w+416)), 0, 8))) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(w+408)), 0, 8))) = D
	r = R
	goto I
J:
	T = r
	goto K
S:
	ba = i(m.ExcTag)
	bv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bb = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < bb {
		goto T
	}
	bc = *I(p.Add(a, u(s)))
	Fn9058(m, bc)
	a = m.M
T:
	{
		m.ExcTag = u(ba)
		m.ExcVals[0] = v(bv)
		m.ExcPending = 1
	}
	goto b
L:
	x = m.G1
	Y = x + 400
	E = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(x+416)), 0, 8))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(x+408)), 0, 8))) = E
	Z = Y
	goto M
N:
	y = m.G1
	ad = y + 400
	F = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(y+416)), 0, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(y+408)), 0, 8))) = F
	ae = ad
	goto O
P:
	z = m.G1
	ai = z + 400
	G = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8))) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(z+416)), 0, 8))) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(z+408)), 0, 8))) = G
	aj = ai
	goto Q
R:
	a1 = i(m.ExcTag)
	bu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	n = c + 8
	a2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 215, 1))))
	if -1 < a2 {
		goto U
	}
	a3 = *I(p.Add(a, v(u(n))+204))
	Fn9058(m, a3)
	a = m.M
U:
	a4 = *I(p.Add(a, v(u(n))+116))
	if -1 < a4 {
		goto V
	}
	a5 = *I(p.Add(a, v(u(n))+120))
	Fn9058(m, a5)
	a = m.M
V:
	a6 = *I(p.Add(a, v(u(n))+44))
	if -1 < a6 {
		goto W
	}
	a7 = *I(p.Add(a, v(u(n))+48))
	Fn9058(m, a7)
	a = m.M
W:
	a8 = *I(p.Add(a, v(u(n))+4))
	if -1 < a8 {
		goto X
	}
	a9 = *I(p.Add(a, v(u(n))+8))
	Fn9058(m, a9)
	a = m.M
X:
	{
		m.ExcTag = u(a1)
		m.ExcVals[0] = v(bu)
		m.ExcPending = 1
	}
	goto S
B:
	bi = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 223, 1))))
	if -1 < bi {
		goto e
	}
	bj = *I(p.Add(a, v(u(c))+212))
	Fn9058(m, bj)
	a = m.M
	goto e
}
func Fn46830(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var W, c, X, f, Y, z, Z, aa, ab, A, ac, ad, ae, af, ag, C i
	var ah, ai, aj, D, ak, al, E, am, q, F, l, G, an, H, h, K i
	var ao, r, ap, L, aq, ar, as, at, k, au, d, av, aw, n, ax, N i
	var ay, O, s, az, P, aA, aB, aC, e, aD, aE, o, aF, Q, aG, R i
	var t, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, T, aU i
	var aV, aW, aX, aY, aZ, a0, a1, a2, g, a3, w, a4, a5, a6, a7, a8 i
	var a9, ba, bb, bc, bd, be, bf, x, U, bg, V, bh, bi, bj, bk, bl i
	var bm, bn, y, bo, bp i
	var bq, br, bs, bt, bu, bv, bw, bx, by j
	_, _, _, _ = ax, aF, be, bo
	W = m.G0
	c = W - 128
	m.G0 = c
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	f = Fn46828(m, c+80, X, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	z = Fn46598(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa+-60)), 0, 4)))
	A = z + ab
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	ae = m.T0[ad].(func(*base.Module, i) i)(m, A)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn47144(m, f, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	C = Fn46598(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai+-60)), 0, 4)))
	D = C + aj
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	E = m.T0[al].(func(*base.Module, i) i)(m, D)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	q = f + 16
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f+12)), 4, 4)))
	if F == 0 {
		goto d
	}
	l = F
	G = q
j:
	an = Fn25398(m, l+16, E)
	a = m.M
	H = base.I32_extend8_s(an)
	if H < 0 {
		goto k
	}
	h = l
l:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(u(H)>>29)&4)), 0, 4)))
	if K != 0 {
		l = K
		G = h
		goto j
	}
	if h == q {
		goto d
	}
	ao = Fn25398(m, E, h+16)
	a = m.M
	if -1 < base.I32_extend8_s(ao) {
		r = h
		goto m
	}
d:
	r = q
m:
	if r != f+16 {
		goto n
	}
	L = 0
o:
	aq = Fn47146(m, f)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		y = 1
		goto e
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = Fn18321(m, c+36, as, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	d = Fn11138(m, c+24, 1015363)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto f
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	ax = base.B2i32(n < 0)
	if n < 0 {
		goto p
	}
	N = d
q:
	ay = *I(p.Add(a, v(u(d))+4))
	if n < 0 {
		goto r
	}
	O = n
s:
	s = Fn12956(m, k, N, O)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto g
	}
	P = s + 8
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = aA
	bq = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = bq
	*J(p.Add(a, u(s))) = 0
	*I(p.Add(a, u(P))) = 0
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn18321(m, c+12, aB, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto h
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	aF = base.B2i32(o < 0)
	if o < 0 {
		goto t
	}
	Q = e
u:
	aG = *I(p.Add(a, v(u(e))+4))
	if o < 0 {
		goto v
	}
	R = o
w:
	t = Fn12956(m, c+48, Q, R)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto x
	}
	bv = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	*J(p.Add(a, u(t))) = 0
	T = t + 8
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	*I(p.Add(a, u(T))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = aU
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = bv
	aV = i(*S(p.Add(a, v(u(e))+11)))
	if -1 < aV {
		goto y
	}
	aW = *I(p.Add(a, u(e)))
	Fn9058(m, aW)
	a = m.M
y:
	aX = i(*S(p.Add(a, v(u(c))+59)))
	if -1 < aX {
		goto z
	}
	aY = *I(p.Add(a, v(u(c))+48))
	Fn9058(m, aY)
	a = m.M
z:
	aZ = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < aZ {
		goto A
	}
	a0 = *I(p.Add(a, u(d)))
	Fn9058(m, a0)
	a = m.M
A:
	a1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < a1 {
		goto B
	}
	a2 = *I(p.Add(a, u(k)))
	Fn9058(m, a2)
	a = m.M
B:
	g = Fn48575(m, c+64)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+48)) = 0
	w = Fn48002(m, L, g, c+48)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto C
	}
	x = *I(p.Add(a, v(u(c))+48))
	if w != 0 {
		goto D
	}
	U = 0
	*I(p.Add(a, v(u(c))+48)) = U
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(base.B2i32(bg != U))
i:
	bh = Fn47998(m, x)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	Fn9018(m, bh, 12)
	a = m.M
E:
	if g == 0 {
		goto F
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 12, 4)))
	m.T0[bk].(func(*base.Module, i))(m, g)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
F:
	bm = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 75, 1))))
	if -1 < bm {
		y = w
		goto e
	}
	bn = *I(p.Add(a, v(u(c))+64))
	Fn9058(m, bn)
	a = m.M
	y = w
e:
	bo = Fn46829(m, f)
	a = m.M
	bp = m.ExcPending
	if bp == 0 {
		m.G0 = c + 128
		return y
	}
b:
	return 0
a:
	bd = i(m.ExcTag)
	by = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	be = Fn46829(m, f)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	{
		m.ExcTag = u(bd)
		m.ExcVals[0] = v(by)
		m.ExcPending = 1
	}
	goto b
k:
	h = G
	goto l
n:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 28, 4)))
	L = ap
	goto o
f:
	aR = i(m.ExcTag)
	bu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aS = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aS {
		goto G
	}
	aT = *I(p.Add(a, u(k)))
	Fn9058(m, aT)
	a = m.M
G:
	{
		m.ExcTag = u(aR)
		m.ExcVals[0] = v(bu)
		m.ExcPending = 1
	}
	goto a
g:
	aO = i(m.ExcTag)
	bt = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aP = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < aP {
		goto H
	}
	aQ = *I(p.Add(a, u(d)))
	Fn9058(m, aQ)
	a = m.M
H:
	{
		m.ExcTag = u(aO)
		m.ExcVals[0] = v(bt)
		m.ExcPending = 1
	}
	goto f
p:
	N = aw
	goto q
r:
	O = ay
	goto s
h:
	aL = i(m.ExcTag)
	bs = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))))
	if -1 < aM {
		goto I
	}
	aN = *I(p.Add(a, v(u(c))+48))
	Fn9058(m, aN)
	a = m.M
I:
	{
		m.ExcTag = u(aL)
		m.ExcVals[0] = v(bs)
		m.ExcPending = 1
	}
	goto g
x:
	aI = i(m.ExcTag)
	br = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aJ {
		goto J
	}
	aK = *I(p.Add(a, u(e)))
	Fn9058(m, aK)
	a = m.M
J:
	{
		m.ExcTag = u(aI)
		m.ExcVals[0] = v(br)
		m.ExcPending = 1
	}
	goto h
t:
	Q = aE
	goto u
v:
	R = aG
	goto w
c:
	ba = i(m.ExcTag)
	bx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bb = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 75, 1))))
	if -1 < bb {
		goto K
	}
	bc = *I(p.Add(a, v(u(c))+64))
	Fn9058(m, bc)
	a = m.M
K:
	{
		m.ExcTag = u(ba)
		m.ExcVals[0] = v(bx)
		m.ExcPending = 1
	}
	goto a
C:
	a5 = i(m.ExcTag)
	bw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn46049(m, c+48, 0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto c
	}
	if g == 0 {
		goto L
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 12, 4)))
	m.T0[a8].(func(*base.Module, i))(m, g)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
L:
	{
		m.ExcTag = u(a5)
		m.ExcVals[0] = v(bw)
		m.ExcPending = 1
	}
	goto c
D:
	V = 0
	*I(p.Add(a, v(u(c))+48)) = V
	if x == V {
		goto E
	}
	goto i
	goto i
}
func Fn51280(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var G, b, H, K, L, N, O, P, Q, R, S, T, V, W, X, Y i
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, k, l, c, n, aj, ak i
	var al, o, f, am, q, r, an, ao, ap, aq, ar, as, at, au, s, t i
	var d, w, av, aw, ax, x, g, ay, y, z, az, aA, aB, aC, aD, aE i
	var aF, aG, A, B, e, C, aH, aI, aJ, D, h, aK, E, F, aL, aM i
	var aN, aO, aP, aQ, aR, aS, aT i
	var aU, aV, aW, aX, aY, aZ j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = H, af, ah, am, ao, ar, at, ay, aA, aD, aF, aK, aM, aS
	G = m.G0
	b = G - 16
	m.G0 = b
	H = Fn46689(m, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn48763(m, l0, l1, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn48766(m, l2, l0+128, 456059, 13)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn48764(m, l2, l0+136, 396023, 6)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn48765(m, l2, l0+160, 455635, 35)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn48764(m, l2, l0+148, 81146, 7)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn48767(m, l2, l0+164, 537621, 15)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn48764(m, l2, l0+196, 373102, 16)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn48764(m, l2, l0+208, 373007, 26)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aU = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = aU
	Fn48766(m, l2, b+8, 99182, 10)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aV = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4))))
	*J(p.Add(a, v(u(b))+8)) = aV
	Fn48766(m, l2, b+8, 389354, 14)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn48764(m, l2, l0+232, 282024, 20)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn48764(m, l2, l0+244, 1031830, 25)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aW = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 256, 4))))
	*J(p.Add(a, v(u(b))+8)) = aW
	Fn48766(m, l2, b+8, 350472, 20)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aX = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4))))
	*J(p.Add(a, v(u(b))+8)) = aX
	Fn48766(m, l2, b+8, 389351, 17)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn48764(m, l2, l0+264, 282021, 23)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn48764(m, l2, l0+276, 1031797, 28)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aY = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 288, 4))))
	*J(p.Add(a, v(u(b))+8)) = aY
	Fn48766(m, l2, b+8, 350350, 23)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn46690(m, l2, 5)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn46691(m, l2, 141830, 7)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = Fn48769(m, l2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 292, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 4)))
	if k == l {
		goto b
	}
	c = k
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 32, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 180, 4)))
	m.T0[ak].(func(*base.Module, i, i, i))(m, n+32, l1, l2)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	o = c + 4
	f = *I(p.Add(a, v(u(l0))+296))
	am = base.B2i32(c == f)
	if c == f {
		goto d
	}
	q = o
e:
	if c == f {
		goto f
	}
	r = o
g:
	if r != l {
		c = q
		goto c
	}
b:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	*I(p.Add(a, v(u(l2))+16)) = an + -8
	ao = Fn48770(m, l2)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn46690(m, l2, 5)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = Fn46691(m, l2, 100835, 12)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = Fn48769(m, l2)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 316, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 320, 4)))
	if s == t {
		goto h
	}
	d = s
i:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 32, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 112, 4)))
	m.T0[aw].(func(*base.Module, i, i, i))(m, w+32, l1, l2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	x = d + 4
	g = *I(p.Add(a, v(u(l0))+320))
	ay = base.B2i32(d == g)
	if d == g {
		goto j
	}
	y = x
k:
	if d == g {
		goto l
	}
	z = x
m:
	if z != t {
		d = y
		goto i
	}
h:
	az = *I(p.Add(a, v(u(l2))+16))
	*I(p.Add(a, v(u(l2))+16)) = az + -8
	aA = Fn48770(m, l2)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn46690(m, l2, 5)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = Fn46691(m, l2, 107068, 17)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = Fn48769(m, l2)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 412, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 416, 4)))
	if A == B {
		goto n
	}
	e = A
o:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 32, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 84, 4)))
	m.T0[aI].(func(*base.Module, i, i, i))(m, C+32, l1, l2)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	D = e + 4
	h = *I(p.Add(a, v(u(l0))+416))
	aK = base.B2i32(e == h)
	if e == h {
		goto p
	}
	E = D
q:
	if e == h {
		goto r
	}
	F = D
s:
	if F != B {
		e = E
		goto o
	}
n:
	aL = *I(p.Add(a, v(u(l2))+16))
	*I(p.Add(a, v(u(l2))+16)) = aL + -8
	aM = Fn48770(m, l2)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn50131(m, l1, l2, l0+352, 125809, 10)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Fn48766(m, l2, l0+440, 455581, 12)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aZ = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 448, 8)))
	Fn49853(m, l1, l2, aZ, 358378, 14)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *I(p.Add(a, v(u(l2))+16))
	*I(p.Add(a, v(u(l2))+16)) = aR + -8
	aS = Fn48911(m, l2)
	a = m.M
	aT = m.ExcPending
	if aT == 0 {
		m.G0 = b + 16
		return
	}
a:
	return
d:
	q = c
	goto e
f:
	r = f
	goto g
j:
	y = d
	goto k
l:
	z = g
	goto m
p:
	E = e
	goto q
r:
	F = h
	goto s
}
func Fn52141(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, aJ, c, aK, aL, aM, V, aN, W, aO, aP, G, aQ, aR, H, K i
	var x, d, y, X, Y, Z, n, aa, ab, aS, ac, z, aT, o, aU, A i
	var ad, aV, e, aW, aX, ae, C, aY, af, ag, ah, D, ai, aZ, aj, ak i
	var a0, al, am, an, ao, ap, g, a1, q, a2, L, a3, aq, N, ar, a4 i
	var as, a5, at, au, av, f, a6, a7, h, a8, r, a9, O, ba, aw, P i
	var ax, bb, ay, bc, az, bd, be, Q, R, aA, bf, k, bg, s, bh, S i
	var bi, aB, T, aC, bj, aD, bk, aE, aF, bl, E, aG, aH, t, bm, bn i
	var bo, bp, aI, F, bq, br i
	var w, bs, bt, bu, U, bv, bw, bx, by j
	_, _, _, _ = aX, a2, a9, bh
	l = 0
	aJ = m.G0
	c = aJ - 720
	m.G0 = c
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+172)), 0, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 8))) = w
	aK = *I(p.Add(a, base.MemoryEA(m, 0, 18399616, 4)))
	*I(p.Add(a, v(u(c))+160)) = aK
	*I(p.Add(a, v(u(c))+156)) = l
	aL = *I(p.Add(a, v(u(c))+156))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = aL
	*I(p.Add(a, v(u(c))+152)) = l
	aM = *I(p.Add(a, v(u(c))+152))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = aM
	V = c + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8))) = w
	*I(p.Add(a, v(u(c))+148)) = l
	aN = *I(p.Add(a, v(u(c))+148))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = aN
	W = c + 8
	*J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8))) = w
	bs = *J(p.Add(a, u(V)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = bs
	bt = *J(p.Add(a, u(W)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 8))) = bt
	*J(p.Add(a, u(c))) = w
	bu = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 8))) = bu
	*I(p.Add(a, v(u(c))+144)) = l
	aO = *I(p.Add(a, v(u(c))+144))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = aO
	if l1 == l {
		goto g
	}
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if aP != 0 {
		H = l1
		goto c
	}
g:
	G = Fn9252(m, 824005)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto d
	}
	if G == 0 {
		goto h
	}
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	if aR != 0 {
		H = G
		goto c
	}
h:
	H = 249594
c:
	K = c + 168
	x = H
	d = 0
i:
	y = 0
j:
	X = y + 1
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+y)), 0, 1))))
	if Y == 58 {
		goto k
	}
	if Y != 0 {
		y = X
		goto j
	}
k:
	Z = x + X
	n = 0
l:
	aa = c + 208 + n
	if y == n {
		goto m
	}
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+n)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))) = b(ab)
	if ab != 0 {
		n = n + 1
		goto l
	}
n:
	ac = c + 208
	z = Fn52135(m, ac, ac)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		t = d
		goto a
	}
	o = Fn52206(m, z+1, 16)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		t = d
		goto a
	}
	if o == 0 {
		goto e
	}
	if z == 0 {
		goto o
	}
	base.MemoryCopy(m, o, c+208, z)
o:
	A = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o+z)), 0, 1))) = b(A)
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4)))
	aV = base.B2i32(d < A)
	if d < A {
		goto p
	}
	e = d
q:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 4)))
	aX = base.B2i32(-1 < d)
	if -1 < d {
		goto r
	}
	ae = aW
s:
	if e != ae {
		goto f
	}
	if e < 1 {
		goto f
	}
	C = Fn52206(m, e<<3, 16)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		t = d
		goto a
	}
	if C == 0 {
		goto e
	}
	af = 0
	ag = *I(p.Add(a, v(u(c))+168))
	if d < af {
		goto t
	}
	ah = K
u:
	D = af
	ai = e
v:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(ah+D)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(C+D)), 0, 4))) = aZ
	aj = ai + -1
	if aj != 0 {
		D = D + 4
		ai = aj
		goto v
	}
	if -1 < d {
		goto w
	}
	Fn9058(m, ag)
	a = m.M
w:
	*I(p.Add(a, v(u(c))+176)) = e << 1
	ak = -1
	*I(p.Add(a, v(u(c))+164)) = ak
	*I(p.Add(a, v(u(c))+168)) = C
	an = C + e<<2
	ao = ak
	ap = e
x:
	*I(p.Add(a, v(u(c))+172)) = ap + 1
	av = an
	f = ao
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4))) = o
	a6 = Fn52202(m, o, c, 8)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		t = f
		goto a
	}
	if a6 != 0 {
		goto z
	}
	h = c + 160
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	r = *I(p.Add(a, v(u(h))+4))
	a9 = base.B2i32(r < 0)
	if r < 0 {
		goto A
	}
	O = r
B:
	if O == 0 {
		az = r
		goto C
	}
	ba = *I(p.Add(a, v(u(h))+8))
	if r < 0 {
		goto D
	}
	aw = c + 168
E:
	P = aw
	ax = O << 2
F:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	Fn9058(m, bb)
	a = m.M
	ay = ax + -4
	if ay != 0 {
		P = P + 4
		ax = ay
		goto F
	}
	bc = *I(p.Add(a, v(u(h))+4))
	az = bc
C:
	if az < 0 {
		goto G
	}
	*I(p.Add(a, v(u(h))+4)) = 0
H:
	F = 1
b:
	bq = *I(p.Add(a, v(u(c))+164))
	if -1 < bq {
		goto I
	}
	br = *I(p.Add(a, v(u(c))+168))
	Fn9058(m, br)
	a = m.M
I:
	m.G0 = c + 720
	return F
d:
	return 0
J:
	if R == 0 {
		goto K
	}
	bo = *I(p.Add(a, u(l0)))
	bp = *I(p.Add(a, v(u(c))+168))
	if f < 0 {
		goto L
	}
	aI = K
M:
	base.MemoryCopy(m, bo, aI, R)
K:
	*I(p.Add(a, v(u(l0))+4)) = 0
	*I(p.Add(a, v(u(l0))+8)) = Q + -1
	F = aF
	goto b
a:
	bm = i(m.ExcTag)
	by = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if -1 < t {
		goto N
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 4)))
	Fn9058(m, bn)
	a = m.M
N:
	{
		m.ExcTag = u(bm)
		m.ExcVals[0] = v(by)
		m.ExcPending = 1
	}
	goto d
O:
	be = *I(p.Add(a, v(u(c))+172))
	if f < 0 {
		goto P
	}
	Q = f
Q:
	R = Q << 2
	aA = Fn52206(m, R, 16)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		t = f
		goto a
	}
	*I(p.Add(a, u(l0))) = aA
	if aA != 0 {
		goto R
	}
	k = c + 160
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	s = *I(p.Add(a, v(u(k))+4))
	bh = base.B2i32(s < 0)
	if s < 0 {
		goto S
	}
	S = s
T:
	if S == 0 {
		aE = s
		goto U
	}
	bi = *I(p.Add(a, v(u(k))+8))
	if s < 0 {
		goto V
	}
	aB = c + 168
W:
	T = aB
	aC = S << 2
X:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	Fn9058(m, bj)
	a = m.M
	aD = aC + -4
	if aD != 0 {
		T = T + 4
		aC = aD
		goto X
	}
	bk = *I(p.Add(a, v(u(k))+4))
	aE = bk
U:
	if aE < 0 {
		goto Y
	}
	*I(p.Add(a, v(u(k))+4)) = 0
Z:
	F = 1
	goto b
m:
	aS = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))) = b(aS)
	goto n
aa:
	au = d + 1
	*I(p.Add(a, v(u(c))+164)) = au
	av = am
	f = au
	goto y
e:
	g = c + 160
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	q = *I(p.Add(a, v(u(g))+4))
	a2 = base.B2i32(q < 0)
	if q < 0 {
		goto ab
	}
	L = q
ac:
	if L == 0 {
		at = q
		goto ad
	}
	a3 = *I(p.Add(a, v(u(g))+8))
	if q < 0 {
		goto ae
	}
	aq = c + 168
af:
	N = aq
	ar = L << 2
ag:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	Fn9058(m, a4)
	a = m.M
	as = ar + -4
	if as != 0 {
		N = N + 4
		ar = as
		goto ag
	}
	a5 = *I(p.Add(a, v(u(g))+4))
	at = a5
ad:
	if at < 0 {
		goto ah
	}
	*I(p.Add(a, v(u(g))+4)) = 0
ai:
	F = 1
	goto b
f:
	a0 = *I(p.Add(a, v(u(c))+168))
	if d < A {
		goto aj
	}
	al = K
ak:
	am = al + e<<2
	if aV == 0 {
		goto aa
	}
	an = am
	ao = d
	ap = ad
	goto x
p:
	e = ad
	goto q
r:
	ae = 10
	goto s
t:
	ah = ag
	goto u
aj:
	al = a0
	goto ak
ab:
	L = a1
	goto ac
ae:
	aq = a3
	goto af
ah:
	*I(p.Add(a, v(u(g))+12)) = 0
	goto ai
z:
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z+-1)), 0, 1))))
	if bd != 0 {
		x = Z
		d = f
		goto i
	}
	goto O
A:
	O = a8
	goto B
D:
	aw = ba
	goto E
G:
	*I(p.Add(a, v(u(h))+12)) = 0
	goto H
P:
	Q = be
	goto Q
R:
	aF = 0
	*I(p.Add(a, v(u(l0))+36)) = aF
	bl = m.G0
	E = bl - 32
	aG = E + 16
	U = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 8))) = U
	aH = E + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 8))) = U
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 8))) = U
	bv = *J(p.Add(a, v(u(E))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = bv
	bw = *J(p.Add(a, u(aG)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 8))) = bw
	bx = *J(p.Add(a, u(aH)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = bx
	goto J
S:
	S = bg
	goto T
V:
	aB = bi
	goto W
Y:
	*I(p.Add(a, v(u(k))+12)) = 0
	goto Z
L:
	aI = bp
	goto M
}
func Fn54197(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aF, b, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, V, aQ, q, aR i
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, W, a1, a2, a3, a4, r, a5 i
	var a6, a7, a8, a9, ba, bb, bc, bd, X, be, bf, y, bg, bh, Y, bi i
	var bj, H, bk, bl, Z, e, c, aa, d, ab, f, bm, bn, bo, bp, bq i
	var br, ac, bs, bt, J, bu, bv, bw, g, ad, ae, K, h, L, s, af i
	var ag, ah, ai, z, A, aj, ak, bx, al, am, N, k, O, t, an, ao i
	var ap, aq, C, D, ar, as, by, at, au, P, l, Q, w, av, aw, ax i
	var ay, E, F, az, aA, bz, bA, bB, x, bC, bD, bE, bF, R, bG, bH i
	var bI, bJ, bK, T, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW i
	var bX, aB, bY, bZ, b0, b1, b2, b3, U, n, o, G, aC, b4, aD, aE i
	var b5, b6, b7, b8 j
	_, _ = a6, b4
	aF = m.G0
	b = aF - 32
	m.G0 = b
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 232, 4)))
	aI = m.T0[aH].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		y = 0
		goto c
	}
	aK = *I(p.Add(a, u(l0)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 132, 4)))
	aM = m.T0[aL].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 0 {
		y = 0
		goto c
	}
	aO = *I(p.Add(a, u(l0)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 192, 4)))
	V = m.T0[aP].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto h
	}
	q = Fn11138(m, b+20, 307376)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto h
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 40, 4)))
	aU = m.T0[aT].(func(*base.Module, i, i) i)(m, V, q)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto l
	}
	aZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < aZ {
		goto m
	}
	a0 = *I(p.Add(a, u(q)))
	Fn9058(m, a0)
	a = m.M
m:
	W = 0
	if aU == W {
		y = W
		goto c
	}
	a1 = *I(p.Add(a, u(l0)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 192, 4)))
	a3 = m.T0[a2].(func(*base.Module, i) i)(m, l0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto i
	}
	r = Fn11138(m, b+20, 307376)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto i
	}
	a6 = Fn46405(m, a3, r, b+8)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto n
	}
	bb = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < bb {
		goto o
	}
	bc = *I(p.Add(a, u(r)))
	Fn9058(m, bc)
	a = m.M
o:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	if bd&32768 != 0 {
		goto p
	}
	X = 65533
q:
	be = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	y = (X+i(u(be)>>20)&1023)&65535 - bf
c:
	bg = *I(p.Add(a, u(l0)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg+-148)), 0, 4)))
	Y = l0 + bh
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 112, 4)))
	H = m.T0[bj].(func(*base.Module, i) i)(m, Y)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	Z = *I(p.Add(a, u(H)))
	e = Z
	c = y
	aa = Z
	d = 0
r:
	if aa == bl {
		goto s
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = ab + 32
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 32, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 200, 4)))
	bo = m.T0[bn].(func(*base.Module, i) i)(m, f)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo != 0 {
		n = c
		o = d
		goto b
	}
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq+-48)), 0, 4)))
	ac = f + br
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 20, 4)))
	J = m.T0[bt].(func(*base.Module, i) i)(m, ac)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	bw = i(*S(p.Add(a, base.MemoryEA(m, v(u(J)), 11, 1))))
	if bw < 0 {
		goto t
	}
	g = J
u:
	ad = 964703
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if ae != 0 {
		goto v
	}
	aj = ad
	ak = 0
w:
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 1))))
	if ak-bx == 0 {
		n = c
		o = d
		goto b
	}
	al = 964560
	am = i(*B(p.Add(a, u(g))))
	if am != 0 {
		goto x
	}
	ar = al
	as = 0
y:
	by = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))))
	if as-by == 0 {
		n = c
		o = d
		goto b
	}
	at = 810724
	au = i(*B(p.Add(a, u(g))))
	if au != 0 {
		goto z
	}
	az = at
	aA = 0
A:
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))))
	if aA-bz == 0 {
		n = c
		o = d
		goto b
	}
	bA = *I(p.Add(a, u(f)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 276, 4)))
	x = m.T0[bB].(func(*base.Module, i) i)(m, f)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = Fn54099(m, f)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD != 0 {
		n = c
		o = d
		goto b
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4)))
	R = Fn11138(m, b+20, 307979)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 40, 4)))
	bJ = m.T0[bI].(func(*base.Module, i, i) i)(m, x, R)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto d
	}
	if bJ != 0 {
		aB = 0
		goto B
	}
	T = Fn11138(m, b+8, 84561)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto d
	}
	bM = *I(p.Add(a, u(x)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 40, 4)))
	bO = m.T0[bN].(func(*base.Module, i, i) i)(m, x, T)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto C
	}
	bW = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if -1 < bW {
		goto D
	}
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	Fn9058(m, bX)
	a = m.M
D:
	aB = bO ^ 1
B:
	bY = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	if -1 < bY {
		goto E
	}
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	Fn9058(m, bZ)
	a = m.M
E:
	if aB != 0 {
		U = c
		goto j
	}
	if c == 0 {
		goto k
	}
	b0 = Fn54098(m, f)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if b0 != 0 {
		goto k
	}
	U = c + -1
j:
	n = U
	o = d + 1
b:
	G = *I(p.Add(a, v(u(H))+4))
	aC = e + 4
	b4 = base.B2i32(e == G)
	if e == G {
		goto F
	}
	aD = aC
G:
	if e == G {
		goto H
	}
	aE = aC
I:
	e = aE
	c = n
	aa = aD
	d = o
	goto r
a:
	return
l:
	aW = i(m.ExcTag)
	b5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aX = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < aX {
		goto J
	}
	aY = *I(p.Add(a, u(q)))
	Fn9058(m, aY)
	a = m.M
J:
	{
		m.ExcTag = u(aW)
		m.ExcVals[0] = v(b5)
		m.ExcPending = 1
	}
	goto a
h:
	goto a
n:
	a8 = i(m.ExcTag)
	b6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < a9 {
		goto K
	}
	ba = *I(p.Add(a, u(r)))
	Fn9058(m, ba)
	a = m.M
K:
	{
		m.ExcTag = u(a8)
		m.ExcVals[0] = v(b6)
		m.ExcPending = 1
	}
	goto a
i:
	goto a
p:
	X = 65534
	goto q
s:
	m.G0 = b + 32
	return
t:
	g = bv
	goto u
v:
	K = g + 1
	h = ad
	L = 8
	s = ae
L:
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if s&255 != af {
		z = h
		A = s
		goto e
	}
	if af == 0 {
		z = h
		A = s
		goto e
	}
	if L == 0 {
		z = h
		A = s
		goto e
	}
	ag = 1
	ah = h + ag
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	if ai != 0 {
		K = K + ag
		h = ah
		L = L + -1
		s = ai
		goto L
	}
	z = ah
	A = 0
e:
	aj = z
	ak = A & 255
	goto w
x:
	N = g + 1
	k = al
	O = 8
	t = am
M:
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if t&255 != an {
		C = k
		D = t
		goto f
	}
	if an == 0 {
		C = k
		D = t
		goto f
	}
	if O == 0 {
		C = k
		D = t
		goto f
	}
	ao = 1
	ap = k + ao
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	if aq != 0 {
		N = N + ao
		k = ap
		O = O + -1
		t = aq
		goto M
	}
	C = ap
	D = 0
f:
	ar = C
	as = D & 255
	goto y
z:
	P = g + 1
	l = at
	Q = 10
	w = au
N:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if w&255 != av {
		E = l
		F = w
		goto g
	}
	if av == 0 {
		E = l
		F = w
		goto g
	}
	if Q == 0 {
		E = l
		F = w
		goto g
	}
	aw = 1
	ax = l + aw
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	if ay != 0 {
		P = P + aw
		l = ax
		Q = Q + -1
		w = ay
		goto N
	}
	E = ax
	F = 0
g:
	az = E
	aA = F & 255
	goto A
d:
	bT = i(m.ExcTag)
	b8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bU = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	if -1 < bU {
		goto O
	}
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	Fn9058(m, bV)
	a = m.M
O:
	{
		m.ExcTag = u(bT)
		m.ExcVals[0] = v(b8)
		m.ExcPending = 1
	}
	goto a
C:
	bQ = i(m.ExcTag)
	b7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bR = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if -1 < bR {
		goto P
	}
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	Fn9058(m, bS)
	a = m.M
P:
	{
		m.ExcTag = u(bQ)
		m.ExcVals[0] = v(b7)
		m.ExcPending = 1
	}
	goto d
k:
	b2 = *I(p.Add(a, v(u(l1))+16))
	Fn54156(m, x, bF+d*24, b2)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	U = c
	goto j
F:
	aD = G
	goto G
H:
	aE = e
	goto I
}
func Fn54342(m *base.Module, l0 int32) {
	var D u
	a := m.M
	var aR, b, aS, aT, aU, aV, l, E, aW, V, aX, aY, aZ, d, W, s i
	var F, a0, a1, a2, a3, a4, o, X, a5, Y, a6, a7, Z, a8, aa, t i
	var G, c, K, a9, ba, bb, bc, bd, be, bf, ab, w, L, bg, bh, bi i
	var bj, bk, bl, ac, x, ad, bm, bn, ae, af, bo, y, N, ag, bp, ah i
	var ai, z, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD i
	var aj, bE, bF, bG, O, ak, q, f, A, al, am, an, ao, ap, aq, ar j
	var P, bH, as, at, au, av, Q, aw, r, g, e, ax, ay, az, aA, aB j
	var aC, aD, R, bI, aE, aF, aG, S, aH, n, aI, aJ, C, aK, aL, aM j
	var aN, aO, T, bJ, aP, aQ j
	_, _, _, _, _, _, _, _, _, _ = aT, aZ, a4, a9, bd, bf, bi, bv, by, bC
	aR = m.G0
	b = aR - 112
	m.G0 = b
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aS == 0 {
		goto c
	}
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8)))
	aT = 0
	aU = *I(p.Add(a, base.MemoryEA(m, 0, 18406540, 4)))
	bE = j(*U(p.Add(a, v(u(l0))+4)))
	aV = *I(p.Add(a, v(u(l0))+8))
	bF = j(*U(p.Add(a, base.MemoryEA(m, 0, 18514296, 4))))
	bG = base.I64_rem_u_s(bE*1048577+base.I64_extend_i32_u(i(u(aV)>>6))^1653893711, bF)
	l = aU + base.I32_wrap_i64(bG)*9120
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 252, 4)))
	Fn52871(m, b+88, E+16, b+111)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	V = b + 64
	O = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 8)))
	ak = 0
	q = 4294967295
	f = 32
	A = aj&q*1048577 + j(v(aj)>>(uint(f)%64)) ^ 1653893711
	al = j(v(A) >> (uint(f) % 64))
	am = j(v(O) >> (uint(f) % 64))
	an = A & q
	ao = O & q
	ap = an * ao
	aq = j(v(ap)>>(uint(f)%64)) + an*am
	ar = aq&q + al*ao
	*J(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 8))) = ak*O + ak*A + al*am + j(v(aq)>>(uint(f)%64)) + j(v(ar)>>(uint(f)%64))
	*J(p.Add(a, u(V))) = ar<<(uint(f)%64) | ap&q
	P = *J(p.Add(a, v(u(b))+88))
	bH = *J(p.Add(a, v(u(b))+72))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 44, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 48, 4)))
	aZ = base.AtomicFence(m)
	as = A - P*bH
	if v(as) < v(P) {
		goto d
	}
	at = P
e:
	d = aY + (aX+-1)&base.I32_wrap_i64(as-at)*72
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	if W < 1 {
		goto f
	}
	s = W
g:
	D++
	if D&16383 == 0 {
		base.SpinRelax()
	}
	F = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(s), base.Ui32(s+-1)))
	if F == s {
		goto h
	}
	if 0 < F {
		s = F
		goto g
	}
f:
	au = base.I64_extend_i32_u(i(504970)) | 313532612608
	*J(p.Add(a, v(u(b))+56)) = au
	*J(p.Add(a, v(u(b))+88)) = au
	Fn58609(m, d, 0, b+56)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
i:
	av = *J(p.Add(a, v(u(l0))+4))
	o = *I(p.Add(a, v(u(l))+252))
	X = o + 16
	Fn52871(m, b+88, X, b+111)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Y = b + 32
	Q = *J(p.Add(a, v(u(b))+96))
	aw = 0
	r = 4294967295
	g = 32
	e = av&r*1048577 + j(v(av)>>(uint(g)%64)) ^ 1653893711
	ax = j(v(e) >> (uint(g) % 64))
	ay = j(v(Q) >> (uint(g) % 64))
	az = e & r
	aA = Q & r
	aB = az * aA
	aC = j(v(aB)>>(uint(g)%64)) + az*ay
	aD = aC&r + ax*aA
	*J(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 8))) = aw*Q + aw*e + ax*ay + j(v(aC)>>(uint(g)%64)) + j(v(aD)>>(uint(g)%64))
	*J(p.Add(a, u(Y))) = aD<<(uint(g)%64) | aB&r
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 48, 4)))
	a7 = *I(p.Add(a, v(u(o))+44))
	R = *J(p.Add(a, v(u(b))+88))
	bI = *J(p.Add(a, v(u(b))+40))
	aE = e - R*bI
	if v(aE) < v(R) {
		goto j
	}
	aF = R
k:
	Z = a6 + (a7+-1)&base.I32_wrap_i64(aE-aF)*72
	if Z != d {
		goto l
	}
	x = d
m:
	ad = *I(p.Add(a, u(l0)))
	bm = *I(p.Add(a, v(u(l))+228))
	bn = *I(p.Add(a, v(u(l))+224))
	if u(bm) < u(bn) {
		goto n
	}
	ae = 224
o:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l+ae)), 0, 4)))
	if af != 0 {
		goto p
	}
	ai = 0
q:
	if ai == 0 {
		goto b
	}
	z = *I(p.Add(a, u(l0)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	br = *I(p.Add(a, v(u(l0))+4))
	if bq != br {
		goto b
	}
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	bt = *I(p.Add(a, v(u(l0))+8))
	if bs != bt {
		goto b
	}
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 21, 1))))
	if bu != 5 {
		goto b
	}
	bv = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, z, i(16), 4))), base.Ui32(i(1))))
r:
	bw = m.G1
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw+376)), 0, 4)))
	by = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, x, i(20), 4))), base.Ui32(bx)))
	bz = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, x, i(0), 4))), base.Ui32(i(1))))
	if bz|268435456 != -1 {
		goto c
	}
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 28, 4)))
	Fn57688(m, bA)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = 0
	bD = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[41])) = bD + 1
c:
	m.G0 = b + 112
	return
a:
	return
h:
	a1 = 73
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 50, 2))) = h(a1)
	*I(p.Add(a, v(u(d))+40)) = 504970
	a2 = m.G1
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2+376)), 0, 4)))
	a4 = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, d, i(20), 4))), base.Ui32(a3)))
	goto i
d:
	at = 0
	goto e
l:
	aG = base.I64_extend_i32_u(i(501319)) | 597000454144
	a8 = m.G1
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(a8+376)), 0, 4)))
	G = d
	K = Z
	t = G
	c = K
s:
	a9 = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, t, i(20), 4))), base.Ui32(aa)))
	ba = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, t, i(0), 4))), base.Ui32(i(1))))
	if ba|268435456 != -1 {
		goto t
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 28, 4)))
	Fn57688(m, bb)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = 0
	be = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[41])) = be + 1
t:
	bf = base.AtomicFence(m)
	ab = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if ab < 1 {
		goto u
	}
	w = ab
v:
	D++
	if D&16383 == 0 {
		base.SpinRelax()
	}
	L = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(w), base.Ui32(w+-1)))
	if L == w {
		goto w
	}
	if 0 < L {
		w = L
		goto v
	}
u:
	*J(p.Add(a, v(u(b))+24)) = aG
	*J(p.Add(a, v(u(b))+88)) = aG
	Fn58609(m, c, 0, b+24)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
x:
	Fn52871(m, b+88, X, b+111)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	S = *J(p.Add(a, v(u(b))+96))
	aH = 0
	n = 32
	aI = j(v(e) >> (uint(n) % 64))
	aJ = j(v(S) >> (uint(n) % 64))
	C = 4294967295
	aK = e & C
	aL = S & C
	aM = aK * aL
	aN = j(v(aM)>>(uint(n)%64)) + aK*aJ
	aO = aN&C + aI*aL
	*J(p.Add(a, v(u(b))+8)) = aH*S + aH*e + aI*aJ + j(v(aN)>>(uint(n)%64)) + j(v(aO)>>(uint(n)%64))
	*J(p.Add(a, u(b))) = aO<<(uint(n)%64) | aM&C
	bk = *I(p.Add(a, v(u(o))+48))
	bl = *I(p.Add(a, v(u(o))+44))
	T = *J(p.Add(a, v(u(b))+88))
	bJ = *J(p.Add(a, v(u(b))+8))
	aP = e - T*bJ
	if v(aP) < v(T) {
		goto y
	}
	aQ = T
z:
	ac = bk + (bl+-1)&base.I32_wrap_i64(aP-aQ)*72
	if ac != c {
		G = c
		K = ac
		t = G
		c = K
		goto s
	}
	x = c
	goto m
j:
	aF = 0
	goto k
w:
	bh = 139
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 50, 2))) = h(bh)
	*I(p.Add(a, v(u(c))+40)) = 501319
	bi = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, c, i(20), 4))), base.Ui32(aa)))
	goto x
y:
	aQ = 0
	goto z
b:
	*I(p.Add(a, u(l0))) = 0
	goto r
p:
	bo = *I(p.Add(a, v(u(l))+232))
	y = bo
	N = af + -1
A:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(y+8)), 0, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	ah = base.B2i32(u(ag) <= u(ad)) & base.B2i32(u(ad) < u(ag+bp*264))
	if ah != 0 {
		goto B
	}
	if N != 0 {
		y = y + 12
		N = N + -1
		goto A
	}
B:
	ai = ah
	goto q
n:
	ae = 228
	goto o
}
func Fn54736(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) {
	a := m.M
	var aJ, h, s, t, w, S, x, y, T, aK j
	var U, V, z, W, aL, aM, X, Y, A, Z, aa, ab, ac, ad, ae, af i
	var ag, ah, aN, n, o, aO, ai, q, aj, ak, e, C, aP, al, aQ, c i
	var k, D, l, am, an, aR, E, ao, F, ap, aS, aq, ar, as, G, aT i
	var at, aU, au, av, f, H, aV, aW, aw, K, g, ax, ay, aX, az, L i
	var aA, N, aB, aY, aC, O, aD, aZ, aE, aF, aG, a0, P, a1, r, aH i
	var Q, a2, R, aI, a3, a4, a5, a6 i
	aJ = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	h = l2 - aJ
	if v(h) < 128 {
		z = 1
		goto e
	}
	U = 1
	s = h
f:
	V = U + 1
	if 16383 < v(s) {
		U = V
		s = j(v(s) >> 7)
		goto f
	}
	z = V
e:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	if W == 0 {
		ah = z
		goto g
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	aM = *I(p.Add(a, v(u(l3))+4))
	X = 0
	Y = z
	A = X
	Z = X
h:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(aM+A*aL)), 0, 4)))
	ab = aa - Z
	if u(ab) < 128 {
		ae = 1
		goto i
	}
	t = base.I64_extend_i32_u(ab)
	ac = 1
j:
	ad = ac + 1
	if 16383 < v(t) {
		t = j(v(t) >> 7)
		ac = ad
		goto j
	}
	ae = ad
i:
	af = ae + Y
	ag = A + 1
	if ag != W {
		Y = af
		A = ag
		Z = aa
		goto h
	}
	ah = af
g:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	n = *I(p.Add(a, v(u(l1))+24))
	o = ah + 1
	if u(aN-n) < u(o) {
		goto k
	}
	aO = *I(p.Add(a, v(u(l1))+16))
	c = aO + n
	k = 0
c:
	D = 9
	w = 63
l:
	if j(v(h)>>(uint(w)%64)) != 0 {
		l = D
		goto m
	}
	S = w + -7
	if S != 0 {
		D = D + -1
		w = S
		goto l
	}
	l = 0
m:
	am = l * 7
	an = base.I32_wrap_i64(j(v(h) >> (uint(base.I64_extend_i32_u(am)) % 64)))
	aR = an & 127
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(aR)
	if l == 0 {
		as = an
		G = c
		goto n
	}
	E = am + -7
	ao = c
o:
	F = ao + 1
	ap = base.I32_wrap_i64(j(v(h) >> (uint(base.I64_extend_i32_u(E)) % 64)))
	aS = ap & 127
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))) = b(aS)
	aq = -7
	ar = E + aq
	if ar != aq {
		E = ar
		ao = F
		goto o
	}
	as = ap
	G = F
n:
	aT = as | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))) = b(aT)
	if G-c != l {
		goto p
	}
	at = c + l
	aU = *I(p.Add(a, v(u(l3))+8))
	if aU == 0 {
		P = at
		goto q
	}
	au = 0
	av = au
	f = at + 1
	H = au
r:
	aV = *I(p.Add(a, v(u(l3))+4))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(aV+aW*H)), 0, 4)))
	x = base.I64_extend_i32_u(aw - av)
	y = 63
	K = 9
s:
	if j(v(x)>>(uint(y)%64)) != 0 {
		g = K
		goto t
	}
	T = y + -7
	if T != 0 {
		y = T
		K = K + -1
		goto s
	}
	g = 0
t:
	ax = g * 7
	ay = base.I32_wrap_i64(j(v(x) >> (uint(base.I64_extend_i32_u(ax)) % 64)))
	aX = ay & 127
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(aX)
	if g == 0 {
		O = f
		aD = ay
		goto u
	}
	az = g
	L = ax + -7
	aA = f
v:
	N = aA + 1
	aB = base.I32_wrap_i64(j(v(x) >> (uint(base.I64_extend_i32_u(L)) % 64)))
	aY = aB & 127
	*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))) = b(aY)
	aC = az + -1
	if aC != 0 {
		az = aC
		L = L + -7
		aA = N
		goto v
	}
	O = N
	aD = aB
u:
	aZ = aD | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))) = b(aZ)
	if O-f != g {
		goto w
	}
	aE = f + g
	aF = 1
	aG = H + aF
	a0 = *I(p.Add(a, v(u(l3))+8))
	if u(aG) < u(a0) {
		av = aw
		f = aE + aF
		H = aG
		goto r
	}
	P = aE
q:
	a1 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(P+1)), 0, 1))) = b(a1)
	if o != P-c+2 {
		goto x
	}
	r = *I(p.Add(a, v(u(l1))+24))
	if k == 0 {
		aI = r
		goto y
	}
	if r != 0 {
		goto z
	}
	R = 0
d:
	*I(p.Add(a, v(u(l1))+16)) = k
	aI = R
y:
	*I(p.Add(a, v(u(l1))+24)) = aI + o
	aK = *J(p.Add(a, u(l1)))
	if aK != 0 {
		goto A
	}
	*J(p.Add(a, u(l1))) = l2
A:
	*J(p.Add(a, v(u(l1))+8)) = l2
	a3 = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+20)) = a3 + 1
	return
k:
	ai = 16
	q = n + o
	if u(q) < u(ai) {
		e = ai
		goto b
	}
	aj = 32
	if u(q) < u(aj) {
		e = aj
		goto b
	}
	ak = 48
	if u(q) < u(ak) {
		e = ak
		goto b
	}
	e = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_convert_i32_u(q), d(1.2)))
b:
	C = Fn9055(m, e)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+28)) = e
	al = C + n
	if l0 == 0 {
		c = al
		k = C
		goto c
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 252, 4)))
	*I(p.Add(a, v(u(l0))+252)) = aQ + e
	c = al
	k = C
	goto c
a:
	return
x:
	Fn58989(m, 1415210, 505868, 1178)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn58989(m, 1077099, 501671, 86)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn58989(m, 1077099, 501671, 86)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aH = *I(p.Add(a, v(u(l1))+16))
	if r == 0 {
		goto B
	}
	base.MemoryCopy(m, k, aH, r)
B:
	Fn9058(m, aH)
	a = m.M
	Q = *I(p.Add(a, v(u(l1))+24))
	if l0 == 0 {
		R = Q
		goto d
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 252, 4)))
	*I(p.Add(a, v(u(l0))+252)) = a2 - Q
	R = Q
	goto d
}
func Fn54791(m *base.Module, l0 int32) int64 {
	a := m.M
	var g, aa, c, w, x, ab, ac, y, ad, z, A, ae, af, ag, ah, q i
	var d, s, l, C, D, ai, aj, ak, E, F, al, am, an, n, ao, ap i
	var G, aq, K, ar, t, as, at, au, av, r, L, aw, ax, ay, az, aA i
	var N, O, aB, o, aC, aD, aE, aF, aG, aH i
	var k, P, e, aI, aJ, aK, f, Q, R, S, T, V, W, X, Y, aL j
	var Z j
	_, _, _, _, _, _, _ = ab, ae, ai, al, ay, aE, aG
	g = 0
	k = 0
	aa = m.G0
	c = aa - 1744
	m.G0 = c
	w = c + 616
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c+624)), 0, 4))) = g
	x = c + 628
	*I(p.Add(a, u(w))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 608, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1148, 4))) = g
	*J(p.Add(a, v(u(c))+1140)) = k
	*I(p.Add(a, v(u(c))+612)) = x
	ab = 620
	ac = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(620), 4)))))
	y = 1
	ad = ac + y
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(620), 4))), u(ad))
	z = c + 1160
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c+1168)), 0, 4))) = g
	A = c + 1172
	*I(p.Add(a, u(z))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1152, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1692, 4))) = g
	*J(p.Add(a, v(u(c))+1684)) = k
	*I(p.Add(a, v(u(c))+1156)) = A
	ae = 1164
	af = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(1164), 4)))))
	ag = af + y
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(1164), 4))), u(ag))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1700, 4))) = g
	*B(p.Add(a, v(u(c))+1698)) = b(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1712, 4))) = g
	base.MemoryFill(m, c+448, i(0), i(63))
	P = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+520)), 0, 8))) = P
	*J(p.Add(a, v(u(c))+512)) = P
	ah = 1
	*B(p.Add(a, v(u(c))+528)) = b(ah)
	base.MemoryFill(m, c+544, i(0), i(56))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if q == 0 {
		Z = k
		goto f
	}
	d = c + 608
	s = 1
	l = 0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = e
	C = c + 1160
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(s)
	*I(p.Add(a, v(u(d))+1084)) = l
	*J(p.Add(a, v(u(d))+1076)) = e
	D = c + 1172
	*I(p.Add(a, v(u(d))+548)) = D
	*I(p.Add(a, base.MemoryEA(m, v(u(c+1168)), 0, 4))) = l
	*I(p.Add(a, u(C))) = D
	ai = 556
	aj = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	ak = aj + s
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(ak))
	*J(p.Add(a, u(d))) = e
	E = c + 616
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = e
	*I(p.Add(a, v(u(d))+540)) = l
	*J(p.Add(a, v(u(d))+532)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+624)), 0, 4))) = l
	F = c + 628
	*I(p.Add(a, v(u(d))+4)) = F
	*I(p.Add(a, u(E))) = F
	al = 12
	am = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	an = am + s
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(an))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = e
	*H(p.Add(a, v(u(d))+1088)) = h(l)
	*B(p.Add(a, v(u(d))+1090)) = b(l)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	*I(p.Add(a, v(u(c))+580)) = 3
	n = 0
	*I(p.Add(a, v(u(c))+588)) = n
	*B(p.Add(a, v(u(c))+540)) = b(n)
	*J(p.Add(a, v(u(c))+532)) = 4294967296
	*I(p.Add(a, v(u(c))+544)) = n
	*J(p.Add(a, v(u(c))+596)) = 0
	*I(p.Add(a, v(u(c))+524)) = n
	*I(p.Add(a, v(u(c))+556)) = n
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 4)))
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 49, 1))))
	if ap&128 == n {
		goto g
	}
	*I(p.Add(a, v(u(c))+52)) = 565
	*I(p.Add(a, v(u(c))+48)) = 338747
	aI = *J(p.Add(a, v(u(c))+48))
	*J(p.Add(a, v(u(c))+24)) = aI
	G = 0
	Fn54362(m, G, q, c+448, G, c+24, c+608)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
h:
	t = 0
	*I(p.Add(a, v(u(c))+584)) = t
	*B(p.Add(a, v(u(c))+540)) = b(t)
	*I(p.Add(a, v(u(c))+576)) = 3
	as = *I(p.Add(a, v(u(c))+464))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 184, 4)))
	au = i(*H(p.Add(a, base.MemoryEA(m, v(u(at)), 54, 2))))
	if au == t {
		goto c
	}
	*I(p.Add(a, v(u(c))+48)) = 100
	*I(p.Add(a, v(u(c))+44)) = 0
i:
	av = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	r = *I(p.Add(a, v(u(c))+456))
	L = (av + -1) & r
	switch L + -99 {
	case 0, 2:
		goto d
	case 1:
		goto b
	default:
	}
	switch L + -112 {
	case 0, 4:
		goto d
	default:
	}
b:
	if r == 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+40)) = 3867
	*I(p.Add(a, v(u(c))+36)) = 505868
	aK = *J(p.Add(a, v(u(c))+36))
	*J(p.Add(a, v(u(c))+8)) = aK
	ay = Fn59087(m, r, q, c+48, -1, c+8, c+44)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	f = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	Q = 56
	R = 65280
	S = 40
	T = 16711680
	V = 24
	W = 4278190080
	X = 8
	Y = f<<(uint(Q)%64) | f&R<<(uint(S)%64) | (f&T<<(uint(V)%64) | f&W<<(uint(X)%64)) | (j(v(f)>>(uint(X)%64))&W | j(v(f)>>(uint(V)%64))&T | (j(v(f)>>(uint(S)%64))&R | j(v(f)>>(uint(Q)%64))))
j:
	aA = *I(p.Add(a, v(u(c))+588))
	Fn9058(m, aA)
	a = m.M
	N = 0
	*I(p.Add(a, v(u(c))+588)) = N
	O = *I(p.Add(a, v(u(c))+524))
	if O == N {
		goto k
	}
	Fn54401(m, O, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+524)) = 0
k:
	o = 0
	*I(p.Add(a, v(u(c))+544)) = o
	*I(p.Add(a, v(u(c))+464)) = o
	*I(p.Add(a, v(u(c))+456)) = o
	*B(p.Add(a, v(u(c))+540)) = b(o)
	*I(p.Add(a, v(u(c))+584)) = o
	*I(p.Add(a, v(u(c))+576)) = o
	*I(p.Add(a, v(u(c))+536)) = 8
	Fn57561(m, c+608)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Z = Y
f:
	aG = Fn53157(m, c+608)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto e
	}
	m.G0 = c + 1744
	return Z
a:
	aD = i(m.ExcTag)
	aL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aE = Fn53157(m, c+608)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto e
	}
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(aL)
		m.ExcPending = 1
	}
e:
	return 0
g:
	*I(p.Add(a, v(u(c))+52)) = 568
	*I(p.Add(a, v(u(c))+48)) = 338747
	aJ = *J(p.Add(a, v(u(c))+48))
	*J(p.Add(a, v(u(c))+16)) = aJ
	K = 0
	Fn54360(m, K, q, 1, c+448, K, c+16, c+608)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto h
c:
	Y = 0
	goto j
d:
	aw = Fn54338(m, c+448, c+608)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto i
	}
	goto b
	goto b
}
func Fn54991(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var aD, b, n, d, f, h, x, W, y, X, aE, Y, aF, z, aG, A i
	var aH, Z, B, e, o, aI, C, aJ, q, aa, ab, aK, ac, ad, ae, af i
	var aL, ag, ah, ai, aj, D, aM, aN, E, g, aO, ak, al, aP, am, F i
	var an, ao, ap, aQ, aq, ar, aR, aS, k, as, at, aT, aU, au, av, aV i
	var aW, aX, r, aY, c, G, aZ, H, K, L, aw, ax, a0, N, O, l i
	var s, ay, az, a1, t, a2, P, aA i
	var aB, Q, R, S, aC, T, a3, a4, U, w, a5, a6, a7, a8, a9, ba j
	var bb, V, bc, bd, be, bf j
	_ = a0
	aD = m.G0
	b = aD - 48
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	if n != 0 {
		goto f
	}
	P = 0
a:
	m.G0 = b + 48
	return P
f:
	d = *I(p.Add(a, v(u(l0))+60))
	f = *I(p.Add(a, v(u(l0))+72))
	h = d + i(u(f)>>5)&134217724
	x = *I(p.Add(a, v(u(l0))+64))
	if x != d {
		goto g
	}
	aB = 0
	z = d + i(u(f+n)>>5)&134217724
	Q = aB
	R = aB
h:
	S = Q | base.I64_extend_i32_u(h)
	aC = j(v(Q) >> 32)
	if R == aC {
		w = S
		goto b
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	A = 5
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Z = (base.I32_wrap_i64(R)-aG)>>(uint(A)%32) + (z-h)<<(uint(A)%32) - (base.I32_wrap_i64(aC)-aH)>>(uint(A)%32)
	if Z == 0 {
		w = S
		goto b
	}
	B = Z
	T = S
i:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = T
	e = b + 16
	o = i(u(B) >> 1)
	if o == 0 {
		goto j
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	C = *I(p.Add(a, u(e)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	q = (aI-aJ)>>5 + o
	if q < 1 {
		goto k
	}
	aa = 5
	ab = C + i(u(q)>>(uint(aa)%32))&134217724
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	ag = aK + q&127<<(uint(aa)%32)
	ah = ab
l:
	*I(p.Add(a, v(u(e))+4)) = ag
	*I(p.Add(a, u(e))) = ah
j:
	ai = *I(p.Add(a, v(u(b))+20))
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 8)))
	if v(a3) < v(l1) {
		goto m
	}
	E = o
	U = T
n:
	if E != 0 {
		B = E
		T = U
		goto i
	}
	w = U
b:
	g = base.I32_wrap_i64(j(v(w) >> 32))
	aO = base.B2i32(x == d)
	if aO == 0 {
		goto o
	}
	am = 0
p:
	if am == g {
		goto c
	}
	a5 = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	if a5 != l1 {
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = a6
	an = 16
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(F+an)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+an)), 0, 8))) = a7
	ao = 8
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(F+ao)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+ao)), 0, 8))) = a8
d:
	P = 1
	goto a
g:
	W = f + n
	y = 5
	X = d + i(u(W)>>(uint(y)%32))&134217724
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	Y = 127
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	z = X
	Q = base.I64_extend_i32_u(aF+f&Y<<(uint(y)%32)) << 32
	R = base.I64_extend_i32_u(aE + W&Y<<(uint(y)%32))
	goto h
k:
	ac = 127
	ad = ac - q
	ae = 5
	af = C - i(u(ad)>>(uint(ae)%32))&134217724
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	ag = aL + (ad^-1)&ac<<(uint(ae)%32)
	ah = af
	goto l
m:
	aj = ai + 32
	*I(p.Add(a, v(u(b))+20)) = aj
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if aj-aM != 4096 {
		goto q
	}
	*I(p.Add(a, u(e))) = D + 4
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	*I(p.Add(a, v(u(b))+20)) = aN
q:
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	E = B + (o ^ -1)
	U = a4
	goto n
o:
	ak = f + n
	al = 5
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(u(ak)>>(uint(al)%32))&134217724)), 0, 4)))
	am = aP + ak&127<<(uint(al)%32)
	goto p
c:
	ap = 0
	if x == d {
		aq = ap
		goto r
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aq = aQ + f&127<<5
r:
	if aq == g {
		P = ap
		goto a
	}
	ar = base.I32_wrap_i64(w)
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	if aR != g {
		k = g
		goto s
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(ar+-4)), 0, 4)))
	k = aS + 4096
s:
	aA = 24
	a9 = *J(p.Add(a, base.MemoryEA(m, v(u(k+-24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+aA)), 0, 8))) = a9
	ba = *J(p.Add(a, base.MemoryEA(m, v(u(k+-32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = ba
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 8))) = 0
	as = *I(p.Add(a, base.MemoryEA(m, v(u(k+-16)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(k+-12)), 0, 4)))
	aT = base.I32_div_s(at-as, aA)
	Fn53178(m, b+32, as, at, aT)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto e
	}
	*I(p.Add(a, v(u(b))+12)) = 0
	*J(p.Add(a, v(u(b))+4)) = 0
	au = *I(p.Add(a, v(u(b))+32))
	av = *I(p.Add(a, v(u(b))+36))
	aV = base.I32_div_s(av-au, i(24))
	Fn53178(m, b+4, au, av, aV)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto t
	}
	c = *I(p.Add(a, v(u(b))+4))
	G = *I(p.Add(a, v(u(b))+8))
	if G == c {
		l = c
		goto u
	}
	aZ = base.I32_div_s(G-c, i(24))
	H = c
	K = aZ
v:
	L = i(u(K) >> 1)
	aw = 24
	ax = H + L*aw
	V = *J(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 8)))
	a0 = base.B2i32(v(V) < v(l1))
	if v(V) < v(l1) {
		goto w
	}
	N = H
x:
	if v(V) < v(l1) {
		goto y
	}
	O = L
z:
	if O != 0 {
		H = N
		K = O
		goto v
	}
	l = N
u:
	if l == G {
		goto A
	}
	bc = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	if bc == l1 {
		s = l
		goto B
	}
A:
	s = l + -24
B:
	bd = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = bd
	ay = 16
	be = *J(p.Add(a, base.MemoryEA(m, v(u(s+ay)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+ay)), 0, 8))) = be
	az = 8
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(s+az)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+az)), 0, 8))) = bf
	if c == 0 {
		goto C
	}
	*I(p.Add(a, v(u(b))+8)) = c
	a1 = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, c, a1-c)
	a = m.M
C:
	t = *I(p.Add(a, v(u(b))+32))
	if t == 0 {
		goto d
	}
	*I(p.Add(a, v(u(b))+36)) = t
	a2 = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, t, a2-t)
	a = m.M
	goto d
e:
	return 0
t:
	aX = i(m.ExcTag)
	bb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	if r == 0 {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = r
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	Fn9018(m, r, aY-r)
	a = m.M
D:
	{
		m.ExcTag = u(aX)
		m.ExcVals[0] = v(bb)
		m.ExcPending = 1
	}
	goto e
w:
	N = ax + aw
	goto x
y:
	O = K + (L ^ -1)
	goto z
}
func Fn56185(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aF, e, d, P, o, Q, aG, q, r, aH, aI, s, t, R, S, w i
	var T, aJ, V, W, x, aK, aL, y, z, X, Y, Z, aa, A, g, ab i
	var aM, aN, ac, ad, ae, k, C, af, ag, aO, aP, aQ, aR, aS, aT, ah i
	var aU, ai, aj, ak, c, l, D, aV, aW, aX, al, aY, aZ, a0, a1, am i
	var a2, an, a3, a4, a5, ao, a6, a7, a8, a9, ba, bb, bc, bd, be, bf i
	var bg, ap, aq, E, F, n, bh, bi, bj, bk, bl, bm, ar, bn, as, at i
	var au, bo, bp, bq, f, br, av, bs, bt, bu, aw, bv, bw, ax, bx, ay i
	var by, bz, bA, bB, G, J, bC, K, bD, L, N, bE, az, O, bF, aA i
	var aB, bG, aC, aD, bH, bI, aE i
	var bJ, bK j
	aF = m.G0
	e = aF - 16
	m.G0 = e
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 60, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 20, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	aG = *I(p.Add(a, v(u(l0))+56))
	q = aG * 40
	bJ = j(*U(p.Add(a, v(u(o))+28)))
	if v(base.I64_extend_i32_u(Q)+base.I64_extend_i32_u(q)) <= v(bJ) {
		s = o
		t = Q
		goto c
	}
	r = Fn59052(m, P, q)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if r != 0 {
		goto h
	}
	R = 0
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 152, 4))) = R
	S = *I(p.Add(a, v(u(d))+60))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 20, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	aJ = *I(p.Add(a, v(u(l0))+56))
	V = aJ << 2
	W = (V + 7) & -8
	bK = j(*U(p.Add(a, v(u(w))+28)))
	if v(base.I64_extend_i32_u(T)+base.I64_extend_i32_u(W)) <= v(bK) {
		y = w
		z = T
		goto d
	}
	x = Fn59052(m, S, V)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if x != 0 {
		goto j
	}
	X = 0
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 156, 4))) = X
	Y = *I(p.Add(a, v(u(l0))+4))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 4)))
	if Z == 0 {
		goto l
	}
	aa = *I(p.Add(a, v(u(Y))+4))
	A = aa
	g = 0
m:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	if aM != 1 {
		aC = g
		goto n
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	if ac != 0 {
		goto o
	}
	ad = 0
	c = ad
	l = ad
e:
	D = Fn52863(m, e+12, c)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 376, 4)))
	al = m.T0[aX].(func(*base.Module, i) i)(m, c)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4)))
	if aZ == 0 {
		goto b
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 1))))
	if a0 != 0 {
		goto b
	}
	a1 = *I(p.Add(a, u(c)))
	if al != 0 {
		goto p
	}
	am = 108
q:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1+am)), 0, 4)))
	an = m.T0[a2].(func(*base.Module, i) i)(m, c)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *I(p.Add(a, u(c)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 168, 4)))
	ao = m.T0[a5].(func(*base.Module, i) i)(m, c)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *I(p.Add(a, v(u(c))+12))
	a8 = *I(p.Add(a, u(c)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 152, 4)))
	ba = m.T0[a9].(func(*base.Module, i) i)(m, c)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if u(D) < 6 {
		goto f
	}
	if u(D+-12) <= 1 {
		goto f
	}
	aq = 0
r:
	if a7 != 0 {
		goto s
	}
	E = ao | 256
t:
	if ba != 0 {
		goto u
	}
	F = E
v:
	if bc != 0 {
		goto w
	}
	n = F
x:
	bh = *I(p.Add(a, u(c)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 168, 4)))
	bj = m.T0[bi].(func(*base.Module, i) i)(m, c)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if al|base.B2i32(bj != 15) != 0 {
		at = n
		au = an
		goto y
	}
	bl = *I(p.Add(a, u(c)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 380, 4)))
	ar = m.T0[bm].(func(*base.Module, i) i)(m, c)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if ar == 2 {
		goto z
	}
	as = n
A:
	at = as
	au = an - ar
y:
	bo = Fn54297(m, at, aq)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *I(p.Add(a, v(u(d))+152))
	f = g * 40
	*I(p.Add(a, base.MemoryEA(m, v(u(bq+f)), 4, 4))) = bo
	br = *I(p.Add(a, v(u(d))+152))
	av = br + f
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 4, 4)))
	*I(p.Add(a, v(u(av))+4)) = bs | 8192
	bt = *I(p.Add(a, v(u(d))+152))
	*B(p.Add(a, base.MemoryEA(m, v(u(bt+f)), 8, 1))) = b(D)
	bu = *I(p.Add(a, v(u(d))+152))
	aw = bu + f
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 8, 4)))
	*I(p.Add(a, v(u(aw))+8)) = bv&-16776961 | au<<8&16776960
	bw = *I(p.Add(a, v(u(d))+152))
	ax = bw + f
	bx = i(*H(p.Add(a, base.MemoryEA(m, v(u(ax)), 12, 2))))
	ay = 1023
	by = bx&64512 | l&ay
	*H(p.Add(a, v(u(ax))+12)) = h(by)
	bz = *I(p.Add(a, v(u(d))+156))
	bA = *I(p.Add(a, v(u(c))+40))
	*I(p.Add(a, base.MemoryEA(m, v(u(bz+g<<2)), 0, 4))) = bA
	bB = *I(p.Add(a, v(u(d))+152))
	G = *I(p.Add(a, v(u(d))+68))
	J = 0
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 56, 4)))
	K = i(u(bC)>>20) & ay
	if K == J {
		O = J
		goto g
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 68, 4)))
	L = 0
	N = bD + 12
B:
	bE = i(*H(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 2))))
	if l == bE&1023 {
		O = L
		goto g
	}
	az = L + 1
	if K != az {
		L = az
		N = N + 40
		goto B
	}
	aB = 0
C:
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bB+f)), 32, 4))) = bG
	aC = g + 1
n:
	aD = A + 4
	if aD != aa+Z<<2 {
		A = aD
		g = aC
		goto m
	}
l:
	aE = 0
D:
	m.G0 = e + 16
	return aE
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 4))) = t + q
	R = s + t
	goto i
h:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 40, 4)))
	s = r
	t = aI
	goto c
a:
	return 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 40, 4))) = z + W
	X = y + z
	goto k
j:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 40, 4)))
	y = x
	z = aL
	goto d
b:
	bH = *I(p.Add(a, v(u(c))+40))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = bH
	Fn52178(m, 1167, 0, e)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aE = 1
	goto D
o:
	ae = 0
	k = ae
	C = ae
	af = ac
E:
	ag = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 40, 4)))
	aP = *I(p.Add(a, u(ab)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 112, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 32, 4)))
	aS = m.T0[aR].(func(*base.Module, i, i, i) i)(m, ag, aO, aP)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	ah = *I(p.Add(a, v(u(l1))+48))
	if aS != 0 {
		goto F
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(ah+k)), 0, 4)))
	c = aU
	l = C
	goto e
G:
	c = 0
	l = ai
	goto e
F:
	ai = C + 1
	aj = 4
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(ah+k+aj)), 0, 4)))
	if ak != 0 {
		k = k + aj
		C = ai
		af = ak
		goto E
	}
	goto G
p:
	am = 164
	goto q
f:
	bd = *I(p.Add(a, u(c)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 308, 4)))
	bf = m.T0[be].(func(*base.Module, i) i)(m, c)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 4)))
	if 32767 < u(ap) {
		goto b
	}
	aq = ap
	goto r
s:
	E = ao
	goto t
u:
	F = E | 1024
	goto v
w:
	n = F | 512
	goto x
z:
	as = n | 4096
	goto A
g:
	if O == K {
		aA = J
		goto H
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 68, 4)))
	aA = bF + O*40
H:
	aB = aA
	goto C
}
func Fn56230(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, c, aa, ab, ac, ad, d, ae, af, ag, ah, ai, aj, ak, al, am i
	var n, an, ao, ap, aq, ar, as, y, at, f, au, av, aw, z, ax, ay i
	var az, aA, aB, aC, r, aD, aE, aF, aG, aH, aI, A, aJ, aK, s, aL i
	var C, D, e, E, t, aM, aN, aO, aP, aQ, aR, F, aS, g, aT, aU i
	var aV, G, aW, aX, aY, aZ, H, o, a0, K, L, a1, a2, h, N, O i
	var P, a3, Q, a4, a5, a6, R, a7, a8, a9, T, ba, l, w, bb, bc i
	var W, bd, be, q, bf, bg, bh, bi, bj, bk, bl, x i
	var bm, bn, bo, bp, bq, X, Y, br, bs j
	_, _, _, _, _ = ah, a0, ba, bj, bs
	Z = m.G0
	c = Z - 560
	m.G0 = c
	aa = Fn56225(m, l0, l3, 1, c+32)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		x = 207
		goto c
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 36, 4)))
	d = m.T0[ad].(func(*base.Module, i) i)(m, l2)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = 0
	af = m.G1
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af+384)), 0, 4)))
	ah = Fn46376(m, ag, d, c+24)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 132, 4)))
	al = m.T0[ak].(func(*base.Module, i) i)(m, d)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		P = 0
		goto h
	}
	n = 0
	an = *I(p.Add(a, u(d)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 132, 4)))
	ap = m.T0[ao].(func(*base.Module, i) i)(m, d)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		r = n
		goto d
	}
	ar = *I(p.Add(a, u(d)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 192, 4)))
	y = m.T0[as].(func(*base.Module, i) i)(m, d)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto e
	}
	f = Fn11138(m, c+548, 307376)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto e
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 40, 4)))
	z = m.T0[aw].(func(*base.Module, i, i) i)(m, y, f)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto i
	}
	aB = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < aB {
		r = z
		goto d
	}
	aC = *I(p.Add(a, u(f)))
	Fn9058(m, aC)
	a = m.M
	r = z
d:
	aD = *I(p.Add(a, u(d)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 132, 4)))
	aF = m.T0[aE].(func(*base.Module, i) i)(m, d)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		h = n
		goto b
	}
	aH = *I(p.Add(a, u(d)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH+-148)), 0, 4)))
	A = d + aI
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 112, 4)))
	s = m.T0[aK].(func(*base.Module, i) i)(m, A)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if C == D {
		h = n
		goto b
	}
	e = C
j:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	t = E + 32
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 32, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 200, 4)))
	aO = m.T0[aN].(func(*base.Module, i) i)(m, t)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 0 {
		goto k
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 276, 4)))
	F = m.T0[aR].(func(*base.Module, i) i)(m, t)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto f
	}
	g = Fn11138(m, c+548, 124234)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto f
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 40, 4)))
	G = m.T0[aV].(func(*base.Module, i, i) i)(m, F, g)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto l
	}
	a1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < a1 {
		h = G
		goto b
	}
	a2 = *I(p.Add(a, u(g)))
	Fn9058(m, a2)
	a = m.M
	h = G
b:
	if h != 0 {
		goto m
	}
	N = 0
n:
	if r != 0 {
		goto o
	}
	O = N
p:
	P = O
h:
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	bo = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	bp = *J(p.Add(a, v(u(c))+24))
	Q = Fn56226(m, P, c+32, l3, l1, l0+48, a3, bo, bp)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if Q != 0 {
		x = Q
		goto c
	}
	*I(p.Add(a, v(u(c))+20)) = 9325
	*I(p.Add(a, v(u(c))+16)) = 508076
	bq = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, v(u(c))+8)) = bq
	a5 = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	Fn52839(m, a5, c+8)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	R = Fn56231(m, c+32)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+24)) = R
	a8 = 0
	a9 = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427020, 1))))
	if a9&16 == a8 {
		goto g
	}
	T = 0
	ba = 18427480
	X = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, T, i(18427480), 8)))))
	Y = X + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, T, i(18427480), 8))), v(Y))
	br = *J(p.Add(a, base.MemoryEA(m, 0, 18427488, 8)))
	if X < br {
		goto g
	}
	*J(p.Add(a, k[42])) = Y
g:
	bs = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, R, i(336), 8))), base.Ui64(j(1))))
	l = *I(p.Add(a, v(u(l0))+24))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 60, 4)))
	if w&2097152 == 0 {
		goto q
	}
	if w&1048576 != 0 {
		W = w
		goto r
	}
	Fn53923(m, l)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *I(p.Add(a, v(u(l))+60))
	W = bc
r:
	bd = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 413, 1))) = b(bd)
	*I(p.Add(a, v(u(l))+60)) = W & -2097153
q:
	be = 0
	q = *I(p.Add(a, k[43]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, q, i(0), 4))), u(be))
	bf = base.AtomicLoad32_8u(m, q, i(28))
	if bf != 1 {
		goto s
	}
	bg = 0
	base.AtomicStore32_8(m, q, i(28), bg)
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	Fn57688(m, bh)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = 0
	bk = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[41])) = bk + 1
s:
	bl = *I(p.Add(a, v(u(l0))+24))
	x = base.B2i32(bl == 0)
c:
	m.G0 = c + 560
	return x
a:
	return 0
i:
	ay = i(m.ExcTag)
	bm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < az {
		goto t
	}
	aA = *I(p.Add(a, u(f)))
	Fn9058(m, aA)
	a = m.M
t:
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(bm)
		m.ExcPending = 1
	}
	goto a
e:
	goto a
k:
	H = e + 4
	o = *I(p.Add(a, v(u(s))+4))
	a0 = base.B2i32(e == o)
	if e == o {
		goto u
	}
	K = H
v:
	if e == o {
		goto w
	}
	L = H
x:
	if L != D {
		e = K
		goto j
	}
	h = n
	goto b
l:
	aX = i(m.ExcTag)
	bn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aY = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aY {
		goto y
	}
	aZ = *I(p.Add(a, u(g)))
	Fn9058(m, aZ)
	a = m.M
y:
	{
		m.ExcTag = u(aX)
		m.ExcVals[0] = v(bn)
		m.ExcPending = 1
	}
	goto a
f:
	goto a
u:
	K = e
	goto v
w:
	L = o
	goto x
m:
	N = d
	goto n
o:
	O = d
	goto p
}
func Fn56494(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var T u
	a := m.M
	var y, V, b, z, W, X, A, Y, C, Z, aa, D, E, ab, o, ac i
	var ad, F, G, ae, af, ag, ah, ai, e, aj, K, g, q, ak, al, am i
	var an, ao, l, d, ap, r, aq, ar, as, at, au, av, aw, ax, ay, L i
	var az, s, aA, aB, aC, aD, aE, aF, aG, aH, f, aI, N, aJ, aK, aL i
	var O, aM, aN, aO, t, w, P, n, aP, aQ, aR, Q, aS, aT, aU, aV i
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, R, a7, x, a8, a9 i
	var ba, bb, bc, bd, be, bf, c i
	var S, bg j
	_, _, _, _, _, _, _, _, _, _, _, _, _ = aa, ab, ac, ad, ai, aj, ao, as, aC, aQ, aT, a4, ba
	y = 0
	V = m.G0
	b = V - 1776
	m.G0 = b
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 700, 4))) = y
	W = Fn15245(m, l0, 256)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		c = y
		goto b
	}
	A = 17820852
	Y = i(*B(p.Add(a, base.MemoryEA(m, 17820852, 0, 1))))
	if Y&15 != 0 {
		goto d
	}
	C = 0
	Z = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, A, i(4), 4))), base.Ui32(C), base.Ui32(i(10))))
	if Z == C {
		goto e
	}
d:
	aa = Fn9547(m, A, 0)
	a = m.M
e:
	D = 0
	E = *I(p.Add(a, base.MemoryEA(m, 0, 18408208, 4)))
	if E != 0 {
		goto f
	}
	ab = Fn9550(m, 17820852)
	a = m.M
	c = D
b:
	m.G0 = b + 1776
	return c
a:
	return 0
f:
	o = b + 32
	ac = Fn9465(m, o, E)
	a = m.M
	ad = Fn9550(m, 17820852)
	a = m.M
	F = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 48, 4)))
	G = *I(p.Add(a, k[25]))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 112, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 32, 4)))
	ag = m.T0[af].(func(*base.Module, i, i, i) i)(m, G, o, 84561)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		c = D
		goto b
	}
	ai = 0
	e = *I(p.Add(a, k[44]))
	aj = base.AtomicFence(m)
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4)))))
	if K < 1 {
		goto g
	}
	g = K
h:
	T++
	if T&16383 == 0 {
		base.SpinRelax()
	}
	q = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(g), base.Ui32(g+-1)))
	if q == g {
		goto i
	}
	if 0 < q {
		g = q
		goto h
	}
g:
	S = base.I64_extend_i32_u(i(507062)) | 14426795147264
	*J(p.Add(a, v(u(b))+8)) = S
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 704, 8))) = S
	Fn58609(m, e, 0, b+8)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
j:
	l = 0
	d = Fn54127(m, l0, b+700, o, l, l, l)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if d != 0 {
		goto k
	}
	r = *I(p.Add(a, k[44]))
	aq = m.G1
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq+376)), 0, 4)))
	as = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, r, i(20), 4))), base.Ui32(ar)))
	at = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, r, i(0), 4))), base.Ui32(i(1))))
	if at|268435456 != -1 {
		c = l
		goto b
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 28, 4)))
	Fn57688(m, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = 0
	ax = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[41])) = ax + 1
	c = aw
	goto b
i:
	al = 3359
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 50, 2))) = h(al)
	*I(p.Add(a, v(u(e))+40)) = 507062
	am = m.G1
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am+376)), 0, 4)))
	ao = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, e, i(20), 4))), base.Ui32(an)))
	goto j
k:
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 49, 1))))
	if ay&4 != 0 {
		goto l
	}
	L = 0
	Fn54131(m, d, l0, b+700, L)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	s = *I(p.Add(a, k[44]))
	aA = m.G1
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA+376)), 0, 4)))
	aC = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, s, i(20), 4))), base.Ui32(aB)))
	aD = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, s, i(0), 4))), base.Ui32(i(1))))
	if aD|268435456 != -1 {
		c = L
		goto b
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 28, 4)))
	Fn57688(m, aE)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = 0
	aH = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[41])) = aH + 1
	c = aG
	goto b
l:
	f = Fn58867(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 216, 4))) = 941309
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 1740, 4))) = 1
	N = 0
	aJ = *I(p.Add(a, k[45]))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 1760, 4))) = aJ
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 1764, 4))) = d
	bg = *J(p.Add(a, v(u(d))+8))
	*J(p.Add(a, v(u(b))+1744)) = bg
	aK = *I(p.Add(a, v(u(d))+20))
	*I(p.Add(a, v(u(b))+1736)) = aK
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 320, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 52, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	if aM == N {
		t = N
		goto m
	}
	aN = *I(p.Add(a, v(u(O))+4))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	t = aO
m:
	w = -20
n:
	P = w + 4
	if P == 0 {
		goto o
	}
	*I(p.Add(a, v(u(b))+24)) = 1024
	n = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(k[46]))), 0, 4)))
	*I(p.Add(a, v(u(b))+20)) = b + 704
	if t == 0 {
		goto p
	}
	aP = Fn9471(m, n, 72543)
	a = m.M
	if aP == 0 {
		goto q
	}
p:
	aQ = Fn54820(m, f, b+1736, n, b+20)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
r:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	aW = Fn56519(m, aV, n)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW != 0 {
		goto c
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	aZ = *I(p.Add(a, v(u(b))+20))
	a0 = Fn56519(m, aY, aZ)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 != 0 {
		goto c
	}
	a2 = Fn26892(m, l0, z)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		w = P
		goto n
	}
c:
	c = 1
	goto b
o:
	a4 = Fn54703(m, f)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Fn58879(m, f)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	R = 0
	Fn54131(m, d, l0, b+700, R)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	x = *I(p.Add(a, k[44]))
	a8 = m.G1
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8+376)), 0, 4)))
	ba = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, x, i(20), 4))), base.Ui32(a9)))
	bb = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, x, i(0), 4))), base.Ui32(i(1))))
	if bb|268435456 != -1 {
		c = R
		goto b
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 28, 4)))
	Fn57688(m, bc)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = 0
	bf = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[41])) = bf + 1
	c = be
	goto b
q:
	Q = Fn54822(m, n, t)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = Fn54820(m, f, b+1736, Q, b+20)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Fn9058(m, Q)
	a = m.M
	goto r
}
func Fn56697(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aA, b, f, aB, c, P, aC, e, aD, aE, aF, aG, aH, aI, g, x i
	var aJ, aK, Q, y, aL, aM, R, h, S, aN, aO, aP, aQ, aR, aS, T i
	var aT, aU, z, aV, d, aW, U, V, W, X, aX, aY, Y, Z, aa, ab i
	var aZ, a0, a1, a2, a3, a4, a5, a6, ac, a7, ad, A, a8, a9, ae, o i
	var C, ba, bb, af, D, bc, bd, ag, be, bf, bg, bh, E, ah, ai, aj i
	var F, bi, bj, bk, q, ak, l, bl, bm, bn, bo, bp, G, al, r, H i
	var am, bq, an, ao, s, ap, br, bs, bt, bu, t, aq, ar, as, bv, bw i
	var at, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, au, bI, av, K i
	var bJ, bK, aw, w, L, bL, bM, ax, N, bN, bO, n, bP, bQ, bR, ay i
	var bS, az, bT, bU, O, bV, bW i
	var bX j
	aA = m.G0
	b = aA - 48
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = f
	aB = *I(p.Add(a, u(l0)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 184, 4)))
	*I(p.Add(a, v(u(b))+36)) = c
	P = c + 45
	*I(p.Add(a, v(u(b))+40)) = P
	aC = *I(p.Add(a, u(l0)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 184, 4)))
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 46, 1))))
	aE = i(*B(p.Add(a, v(u(e))+45)))
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 47, 1))))
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 1))))
	if aD|aE|aF|aG != 0 {
		goto g
	}
	h = 0
h:
	*I(p.Add(a, v(u(b))+32)) = f
	*I(p.Add(a, v(u(b))+24)) = c
	S = 65535
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 46, 1))))
	aO = i(*B(p.Add(a, v(u(c))+45)))
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 47, 1))))
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 1))))
	if aN|aO|aP|aQ == 0 {
		O = S
		goto c
	}
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 49, 1))))
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 50, 1))))
	T = c + aR<<8 + aS
	*I(p.Add(a, v(u(b))+28)) = T
	aT = *I(p.Add(a, base.MemoryEA(m, 0, 18514668, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	z = T
i:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = aV
	bX = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+8)) = bX
	*I(p.Add(a, v(u(b))+20)) = f
	d = *I(p.Add(a, v(u(b))+12))
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))))
	U = aW << 8
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 5, 1))))
	W = U | V
	if W != h {
		goto j
	}
	X = W + -8
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 20, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 48, 4)))
	Y = i(u(aY)>>1) & 15
	if Y != 0 {
		goto k
	}
	Z = aT & 131071
l:
	aa = c + Z
	ab = aa + -10
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))))
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa+-9)), 0, 1))))
	if d+U+V != ab-(aZ<<9|a0<<1) {
		goto m
	}
	if h == l1+10 {
		goto d
	}
n:
	if u(l1+11) <= u(X) {
		goto o
	}
j:
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 2, 1))))
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 3, 1))))
	E = bg<<8 | bh
	ah = c + E
	if E != 0 {
		goto p
	}
	ai = 0
q:
	*I(p.Add(a, v(u(b))+28)) = ai
	if E != 0 {
		z = ah
		goto i
	}
	O = S
c:
	m.G0 = b + 48
	return O
g:
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 49, 1))))
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 50, 1))))
	g = e + aH<<8 + aI
	x = 0
r:
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 1))))
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 5, 1))))
	Q = aJ<<8 | aK
	if u(x) < u(Q) {
		goto s
	}
	y = x
t:
	aL = i(*B(p.Add(a, v(u(g))+2)))
	aM = i(*B(p.Add(a, v(u(g))+3)))
	R = aL<<8 | aM
	if R != 0 {
		g = e + R
		x = y
		goto r
	}
	h = y
	goto h
s:
	y = Q
	goto t
u:
	Fn58989(m, 294681, 339401, 1729)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn58989(m, 1009191, 339401, 1720)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bP = *I(p.Add(a, v(u(b))+12))
	bQ = *I(p.Add(a, v(u(b))+20))
	Fn57541(m, bP+6, n, 2, bQ)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	ay = *I(p.Add(a, v(u(b))+12))
	bS = *I(p.Add(a, v(u(b))+8))
	if ay != 0 {
		goto w
	}
	az = 0
x:
	Fn56702(m, l0, n, az)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	Fn56678(m, l2, l0)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	O = n
	goto c
o:
	aj = l1 + 8
	F = h - aj
	if u(F) <= 7 {
		goto v
	}
	Fn57541(m, d+4, aj, 2, f)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *I(p.Add(a, u(l0)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 184, 4)))
	q = d + l1
	ak = q + 12
	l = *I(p.Add(a, v(u(l0))+4))
	Fn57541(m, ak, F, 2, l)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Fn57541(m, ak, F, 2, l)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	Fn57541(m, q+14, 65535, 2, l)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = i(*B(p.Add(a, v(u(d))+3)))
	bp = i(*B(p.Add(a, v(u(d))+2)))
	G = *I(p.Add(a, v(u(b))+8))
	al = 2
	r = q + 8
	H = r - bk
	am = *I(p.Add(a, v(u(b))+16))
	Fn57541(m, d+al, H, al, am)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	an = bo | bp<<8
	ao = G + an
	if an != 0 {
		goto y
	}
	s = 0
z:
	if s != 0 {
		goto A
	}
	ap = 0
B:
	Fn57541(m, q+10, ap, 2, l)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if s != 0 {
		goto C
	}
	Fn57541(m, c+51, H, 2, f)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
D:
	Fn57541(m, r, d-G, 2, l)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(c))+45))
	aq = 24
	ar = 65280
	as = 8
	Fn57541(m, P, t<<(uint(aq)%32)|t&ar<<(uint(as)%32)|(i(u(t)>>(uint(as)%32))&ar|i(u(t)>>(uint(aq)%32)))+1, 4, f)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 1))))
	at = 8
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 5, 1))))
	by = i(*B(p.Add(a, v(u(d))+4)))
	bz = i(*B(p.Add(a, v(u(d))+5)))
	if bw<<(uint(at)%32)|bx+(by<<(uint(at)%32)|bz) != h {
		goto u
	}
	Fn56700(m, b+36, b+8)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	Fn56701(m, l0, b+8)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = 0
	bD = *I(p.Add(a, u(l0)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 184, 4)))
	bF = *I(p.Add(a, v(u(l0))+8))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 20, 4)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 48, 4)))
	au = i(u(bH)>>1) & 15
	bI = *I(p.Add(a, k[47]))
	if au != 0 {
		goto E
	}
	av = bI & 131071
F:
	K = bE + av
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(K+-10)), 0, 1))))
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(K+-9)), 0, 1))))
	aw = bJ<<8 | bK
	if aw == 0 {
		goto e
	}
	w = K + -12
	L = bC
G:
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+1)), 0, 1))))
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if bL|bM != 0 {
		goto H
	}
	N = L
I:
	if N != 65535 {
		n = N
		goto b
	}
	bN = Fn56699(m, l0)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	n = bN
	goto b
d:
	a1 = 0
	a2 = *I(p.Add(a, u(l0)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 184, 4)))
	a4 = *I(p.Add(a, v(u(l0))+8))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 20, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 48, 4)))
	ac = i(u(a6)>>1) & 15
	a7 = *I(p.Add(a, k[47]))
	if ac != 0 {
		goto J
	}
	ad = a7 & 131071
K:
	A = a3 + ad
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(A+-10)), 0, 1))))
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(A+-9)), 0, 1))))
	ae = a8<<8 | a9
	if ae == 0 {
		goto f
	}
	o = A + -12
	C = a1
L:
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+1)), 0, 1))))
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if ba|bb != 0 {
		goto M
	}
	D = C
N:
	if D != 65535 {
		ag = D
		goto O
	}
	bc = Fn56699(m, l0)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	ag = bc
O:
	Fn56700(m, b+36, b+24)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Fn56701(m, l0, b+8)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	n = ag
	goto b
m:
	if X != l1 {
		goto n
	}
	goto d
k:
	Z = i(512) << (uint(Y) % 32) & 130048
	goto l
f:
	D = 65535
	goto N
J:
	ad = i(512) << (uint(ac) % 32) & 130048
	goto K
M:
	af = C + 1
	if ae != af {
		o = o + -2
		C = af
		goto L
	}
	goto f
a:
	return 0
p:
	ai = ah
	goto q
y:
	s = ao
	goto z
A:
	ap = s - G
	goto B
C:
	Fn57541(m, ao, H, 2, am)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto D
e:
	N = 65535
	goto I
E:
	av = i(512) << (uint(au) % 32) & 130048
	goto F
H:
	ax = L + 1
	if aw != ax {
		w = w + -2
		L = ax
		goto G
	}
	goto e
w:
	az = ay - bS
	goto x
}
func Fn56799(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, aD, d, c, K, Y, Z, aE, aF, aG, aa, ab, aH, aI, aJ, ac i
	var L, aK, N, aL, aM, aN, ad, aO, aP, O, P, t, w, aQ, aR, ae i
	var x, y, af, ag, ah, ai, aS, aj, ak, Q, z, R, aT, aU, A, C i
	var D, aV, S, T, aW, r, al, am, an, g, aX, ao, ap, aq, ar, as i
	var aY, V, W, X, at, aZ, E, au, av, aw, a0, a1, F, a2, a3, k i
	var l, n, o, q, a4, a5, a6, a7, a8, a9, ax, G, ba, bb, bc, bd i
	var ay, be, bf, bg, az, bh, s, aA, bi, aB, bj, bk, bl, bm, bn, bo i
	var aC, bp, bq, br, bs, bt, bu, bv, bw i
	var e, bx, by j
	_, _, _ = aE, aH, aT
	f = 0
	aD = m.G0
	d = aD - 48
	m.G0 = d
	c = l0 + 8
	K = 1
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 544, 8))) = e
	Y = l0 + 560
	*J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1120, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1128, 1))) = b(K)
	*I(p.Add(a, v(u(c))+1084)) = f
	*J(p.Add(a, v(u(c))+1076)) = e
	Z = l0 + 572
	*I(p.Add(a, v(u(c))+548)) = Z
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+568)), 0, 4))) = f
	*I(p.Add(a, u(Y))) = Z
	aE = 556
	aF = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4)))))
	aG = aF + K
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4))), u(aG))
	*J(p.Add(a, u(c))) = e
	aa = l0 + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8))) = e
	*I(p.Add(a, v(u(c))+540)) = f
	*J(p.Add(a, v(u(c))+532)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 4))) = f
	ab = l0 + 28
	*I(p.Add(a, v(u(c))+4)) = ab
	*I(p.Add(a, u(aa))) = ab
	aH = 12
	aI = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4)))))
	aJ = aI + K
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4))), u(aJ))
	*J(p.Add(a, v(u(c))+1104)) = 12231
	*J(p.Add(a, v(u(c))+1096)) = e
	*H(p.Add(a, v(u(c))+1088)) = h(f)
	*B(p.Add(a, v(u(c))+1090)) = b(f)
	*I(p.Add(a, v(u(c))+1112)) = c
	Fn57559(m, c)
	a = m.M
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1108, 4)))
	L = *I(p.Add(a, u(l0)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 1100, 4)))
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac<<2+N)), 14862256, 1))))
	if aL != 1 {
		goto f
	}
	*I(p.Add(a, v(u(l0))+1108)) = N
f:
	if N != 2 {
		O = L
		goto c
	}
	if ac != 2 {
		O = L
		goto c
	}
	aM = i(*B(p.Add(a, v(u(c))+1090)))
	if aM != 1 {
		goto d
	}
	aN = *I(p.Add(a, v(u(c))+1092))
	Fn57557(m, 18416520, aN)
	a = m.M
	ad = 0
	*I(p.Add(a, v(u(c))+1092)) = ad
	*B(p.Add(a, v(u(c))+1090)) = b(ad)
	aO = *I(p.Add(a, v(u(c))+1100))
	if aO != 2 {
		goto d
	}
	*I(p.Add(a, v(u(c))+1100)) = 0
d:
	*I(p.Add(a, v(u(l0))+1108)) = 2
	aP = *I(p.Add(a, u(l0)))
	O = aP
c:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 36, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	aQ = 0
	aR = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	ae = (aQ - aR) & P
	x = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 34, 4)))
	af = 24
	ag = 65280
	ah = 8
	ai = y<<(uint(af)%32) | y&ag<<(uint(ah)%32) | (i(u(y)>>(uint(ah)%32))&ag | i(u(y)>>(uint(af)%32)))
	Fn53413(m, d+28, ai, d+39)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aj = 24
	ak = 65280
	Q = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = x<<(uint(aj)%32) | x&ak<<(uint(Q)%32) | (i(u(x)>>(uint(Q)%32))&ak | i(u(x)>>(uint(aj)%32)))
	*I(p.Add(a, v(u(d))+20)) = ai
	z = 44
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4))) = z
	*I(p.Add(a, v(u(d))+40)) = 512329
	bx = *J(p.Add(a, v(u(d))+40))
	*J(p.Add(a, v(u(d))+8)) = bx
	R = 0
	aT = Fn53750(m, d+20, d+28, 2, R, R, d+Q, c, R)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	A = 24
	C = 65280
	D = 8
	*I(p.Add(a, v(u(d))+32)) = w<<(uint(A)%32) | w&C<<(uint(D)%32) | (i(u(w)>>(uint(D)%32))&C | i(u(w)>>(uint(A)%32)))
	*I(p.Add(a, v(u(d))+28)) = t<<(uint(A)%32) | t&C<<(uint(D)%32) | (i(u(t)>>(uint(D)%32))&C | i(u(t)>>(uint(A)%32)))
	aV = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(d))+44)) = 74
	*I(p.Add(a, v(u(d))+40)) = 512329
	by = *J(p.Add(a, v(u(d))+40))
	*J(p.Add(a, u(d))) = by
	S = 0
	T = Fn53750(m, d+28, aV+48, 2, S, S, d, c, S)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 184, 4)))
	al = i(*H(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 2))))
	am = 8
	an = al<<(uint(am)%32) | i(u(al)>>(uint(am)%32))
	g = *I(p.Add(a, u(l0)))
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 54, 1))))
	if aX&2 == 0 {
		goto g
	}
	ao = 15
	ap = 13
	aq = 12
	ar = 14
	as = an & 65535
	if u(as+-11) < 2 {
		k = ar
		l = g
		n = ao
		o = ap
		q = aq
		goto b
	}
	if as == 19 {
		k = ar
		l = g
		n = ao
		o = ap
		q = aq
		goto b
	}
	Fn58989(m, 0, 339597, 82)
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
h:
	Fn58989(m, 0, 339597, 107)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+n)), 0, 1))))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+k)), 0, 1))))
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+o)), 0, 1))))
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+q)), 0, 1))))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	Fn54452(m, a8, T, -1, c)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ax = a4 | (a6<<16 | a7<<24 | a5<<8)
	G = *I(p.Add(a, u(l0)))
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 54, 1))))
	if ba&2 == 0 {
		goto e
	}
	bb = *I(p.Add(a, v(u(G))+20))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 64, 4)))
	if bc == 0 {
		goto e
	}
	bd = *I(p.Add(a, v(u(G))+36))
	ay = 4
	Fn57541(m, bd+ay, ax, ay, 0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *I(p.Add(a, u(l0)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 36, 4)))
	az = 0
	Fn57541(m, bg+16, az, 4, az)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	s = *I(p.Add(a, u(l0)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 20, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 64, 4)))
	if bi != 0 {
		goto i
	}
	aB = 0
j:
	bj = *I(p.Add(a, v(u(s))+12))
	bk = *I(p.Add(a, v(u(s))+8))
	bl = *I(p.Add(a, v(u(s))+16))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 4)))
	Fn57764(m, aB, bj, bk, bl, bm, c)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
k:
	bt = *I(p.Add(a, u(l0)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 8, 4)))
	Fn56666(m, bu, T, 1, c)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	m.G0 = d + 48
	return 10
g:
	V = 45
	W = 43
	X = 42
	at = an & 65535
	if at == 10 {
		k = z
		l = g
		n = V
		o = W
		q = X
		goto b
	}
	if at == 18 {
		k = z
		l = g
		n = V
		o = W
		q = X
		goto b
	}
	aZ = *I(p.Add(a, v(u(g))+36))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 4)))
	au = 24
	av = 65280
	aw = 8
	a0 = Fn53409(m, E<<(uint(au)%32)|E&av<<(uint(aw)%32)|(i(u(E)>>(uint(aw)%32))&av|i(u(E)>>(uint(au)%32))))
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0&32 != 0 {
		goto h
	}
	F = *I(p.Add(a, u(l0)))
	a2 = i(*H(p.Add(a, base.MemoryEA(m, v(u(F)), 52, 2))))
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(F+54)), 0, 1))))
	if (a2|a3<<16)&131072 == 0 {
		k = z
		l = F
		n = V
		o = W
		q = X
		goto b
	}
	k = 14
	l = F
	n = 15
	o = 13
	q = 12
	goto b
e:
	bo = *I(p.Add(a, v(u(G))+36))
	aC = 4
	Fn57541(m, bo+aC, ax, aC, c)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *I(p.Add(a, u(l0)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 36, 4)))
	Fn57541(m, br+16, 0, 4, c)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto k
i:
	aB = aA + 64
	goto j
}
func Fn57305(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var X, c, Y, Z, aa, t, n, ab, ac, ad, ae, w, x, af, ag, ah i
	var ai, aj, y, z, ak, al, am, e, an, f, A, C, D, ao, ap, o i
	var g, E, q, F, G, H, aq, K, r, L, ar, as, s, N, at, au i
	var av, aw, ax, ay, az, O, aA, aB, aC, aD, aE, aF, d, P, Q, aG i
	var R, T, aH, aI, aJ, aK, aL, aM, h, aN, aO, aP, aQ, aR, aS, aT i
	var aU, U, aV, V, aW, aX, aY, aZ, W, a0, a1, a2, a3, a4, a5, l i
	var a6, a7, a8 i
	var a9, ba, bb, bc j
	_, _, _, _, _, _, _ = ag, au, aG, aH, aO, aT, a0
	X = m.G0
	c = X - 8560
	m.G0 = c
	if v(l2) <= 2047 {
		goto i
	}
	Fn57274(m, c+340, l0, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto j
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 340, 4)))
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 351, 1))))
	if aa < 0 {
		goto k
	}
	t = c + 340
l:
	n = Fn57598(m, t, 180, 102, 0, c+339)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = i(*B(p.Add(a, v(u(c))+339)))
	if ac != 0 {
		goto m
	}
	ad = *I(p.Add(a, v(u(c))+340))
	ae = i(*S(p.Add(a, v(u(c))+351)))
	if ae < 0 {
		goto n
	}
	w = c + 340
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 368, 4))) = w
	x = Fn52841(m, c+184, 1, 12886, c+368)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = 11150416
	ag = Fn59015(m, x)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		h = 0
		goto b
	}
	l = 11
c:
	a6 = i(*S(p.Add(a, v(u(c))+351)))
	if -1 < a6 {
		goto p
	}
	a7 = *I(p.Add(a, v(u(c))+340))
	a8 = *I(p.Add(a, v(u(c))+348))
	Fn9018(m, a7, a8&2147483647)
	a = m.M
p:
	m.G0 = c + 8560
	return l
a:
	a2 = i(m.ExcTag)
	bc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 351, 1))))
	if -1 < a3 {
		goto q
	}
	a4 = *I(p.Add(a, v(u(c))+340))
	a5 = *I(p.Add(a, v(u(c))+348))
	Fn9018(m, a4, a5&2147483647)
	a = m.M
q:
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(bc)
		m.ExcPending = 1
	}
d:
	return 0
r:
	aY = *I(p.Add(a, v(u(c))+340))
	aZ = i(*S(p.Add(a, v(u(c))+351)))
	if aZ < 0 {
		goto s
	}
	W = c + 340
t:
	a0 = Fn57602(m, W)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	l = U
	goto c
e:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 363, 1))))
	if -1 < aQ {
		goto v
	}
	aR = *I(p.Add(a, v(u(c))+352))
	aS = *I(p.Add(a, v(u(c))+360))
	Fn9018(m, aR, aS&2147483647)
	a = m.M
v:
	*I(p.Add(a, v(u(c))+32)) = 11150416
	aT = Fn59015(m, c+32)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	U = 11
	aV = i(*B(p.Add(a, base.MemoryEA(m, 0, 18424816, 1))))
	if aV != 1 {
		l = U
		goto c
	}
	V = Fn57604(m, n)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*B(p.Add(a, v(u(c))+339)) = b(V)
	if V != 0 {
		goto r
	}
	Fn58989(m, 93291, 510431, 1021)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto e
b:
	aN = i(m.ExcTag)
	bb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aO = Fn15421(m, h)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	{
		m.ExcTag = u(aN)
		m.ExcVals[0] = v(bb)
		m.ExcPending = 1
	}
	goto a
f:
	aG = base.B2i32(base.I32_extend8_s(d) < 0)
	if base.I32_extend8_s(d) < 0 {
		goto w
	}
	R = c + 352
x:
	if base.I32_extend8_s(d) < 0 {
		goto y
	}
	T = d & 255
z:
	aH = Fn9639(m, e, R, T)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto A
	}
	goto u
B:
	aD = *I(p.Add(a, v(u(c))+356))
	aE = *I(p.Add(a, v(u(c))+352))
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 363, 1))))
	d = aF
	P = aD
	Q = aE
	goto f
i:
	Fn58989(m, 907435, 510431, 998)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	goto d
k:
	t = Z
	goto l
m:
	ai = *I(p.Add(a, v(u(c))+340))
	aj = i(*S(p.Add(a, v(u(c))+351)))
	if aj < 0 {
		goto C
	}
	y = c + 340
D:
	z = Fn57612(m, y, n, 0, l2, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*B(p.Add(a, v(u(c))+339)) = b(z)
	if z != 0 {
		goto E
	}
	*I(p.Add(a, v(u(c))+32)) = 11200428
	al = *I(p.Add(a, v(u(c))+340))
	am = i(*S(p.Add(a, v(u(c))+351)))
	e = Fn15420(m, c+36)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+176)) = 4294980184
	f = 12888
	A = 0
	C = *I(p.Add(a, base.MemoryEA(m, 0, 17708184, 4)))
	if C == A {
		goto g
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 52, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	if ao == 0 {
		goto g
	}
	ap = Fn11504(m, D, f)
	a = m.M
	r = ap
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = 366202
	if am < 0 {
		goto F
	}
	L = c + 340
G:
	*I(p.Add(a, u(c))) = L
	*J(p.Add(a, v(u(c))+8)) = j(v(l2) >> 20)
	ar = Fn9423(m, c+368, 8192, r, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		h = e
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+360)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 352, 8))) = 0
	if u(ar+-1) <= 8190 {
		goto H
	}
	s = 0
	d = s
	P = s
	Q = s
	goto f
n:
	w = ad
	goto o
C:
	y = ai
	goto D
E:
	O = Fn57604(m, n)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*B(p.Add(a, v(u(c))+339)) = b(O)
	if O != 0 {
		l = 10
		goto c
	}
	Fn58989(m, 93291, 510431, 1029)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto e
g:
	o = A
	g = -40
I:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(k[7]))), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(k[8]))), 0, 4)))
	if f < q {
		goto J
	}
	if f < E+q {
		goto K
	}
J:
	F = g + 4
	if F != 0 {
		o = E + o
		g = F
		goto I
	}
	r = 0
	goto h
K:
	G = 0
	H = o + f - q
	if H < G {
		K = G
		goto L
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(H*24+i(k[48]))), 0, 4)))
	K = aq
L:
	r = K
	goto h
F:
	L = al
	goto G
H:
	N = c + 368
	at = Fn9478(m, N)
	a = m.M
	au = Fn7953(m, c+352, N, at)
	a = m.M
	av = m.ExcPending
	if av == 0 {
		goto B
	}
	aw = i(m.ExcTag)
	a9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 363, 1))))
	if -1 < ax {
		goto M
	}
	ay = *I(p.Add(a, v(u(c))+352))
	az = *I(p.Add(a, v(u(c))+360))
	Fn9018(m, ay, az&2147483647)
	a = m.M
M:
	{
		m.ExcTag = u(aw)
		m.ExcVals[0] = v(a9)
		m.ExcPending = 1
	}
	h = e
	goto b
A:
	aJ = i(m.ExcTag)
	ba = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aK = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 363, 1))))
	if -1 < aK {
		goto N
	}
	aL = *I(p.Add(a, v(u(c))+352))
	aM = *I(p.Add(a, v(u(c))+360))
	Fn9018(m, aL, aM&2147483647)
	a = m.M
N:
	{
		m.ExcTag = u(aJ)
		m.ExcVals[0] = v(ba)
		m.ExcPending = 1
	}
	h = e
	goto b
w:
	R = Q
	goto x
y:
	T = P
	goto z
s:
	W = aY
	goto t
}
func Fn57928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var t, P, Q, ar, R, w, as, at, n, x, S, f, b, y, au, av i
	var aw, T, U, ax, V, ay, W, az, aA, z, A, C, D, E, F, aB i
	var o, aC, X, aD, Y, aE, Z, c, aF, G, q, aa, ab, ac, aG, aH i
	var ad, aI, aJ, J, ae, aK, aL, af, d, g, aM, ag, aN, ah, aO, ai i
	var e, aP, K, r, aj, ak, al, aQ, aR, am, aS, aT, L, an, aU, aV i
	var ao, N, s, h, j, ap, aW, aq, k, l, O i
	t = 0
	P = *I(p.Add(a, base.MemoryEA32(m, u(l3), 4, 8)))
	Q = *I(p.Add(a, base.MemoryEA32(m, u(l2), 4, 8)))
	ar = *I(p.Add(a, base.MemoryEA32(m, u(l2), 8, 12)))
	*I(p.Add(a, base.MemoryEA32(m, u(l7), 0, 4))) = t
	if l8 == t {
		goto g
	}
	R = -1
	if R < ar {
		goto h
	}
	w = -5
i:
	as = i(*B(p.Add(a, base.MemoryEA32(m, u(l0+w), 0, 1))))
	if as&16 != 0 {
		O = R
		goto d
	}
	at = i(*B(p.Add(a, base.MemoryEA32(m, u(l1+w), 0, 1))))
	if at&16 != 0 {
		O = 1
		goto d
	}
g:
	if u(Q) < u(P) {
		goto j
	}
	n = P
k:
	if n == 0 {
		k = 0
		l = t
		goto b
	}
	x = 8
	S = 12
	f = x
	b = 0
l:
	y = *I(p.Add(a, base.MemoryEA32(m, u(l4), 32, 36)))
	if y&64 == 0 {
		goto m
	}
	au = *I(p.Add(a, base.MemoryEA32(m, u(l4), 36, 40)))
	U = i(u(au) >> 13)
n:
	if b != U&1023 {
		goto o
	}
	k = 0
	l = b
b:
	*I(p.Add(a, u(l7))) = l
	O = k
d:
	return O
h:
	w = -6
	goto i
j:
	n = Q
	goto k
p:
	k = 0
	l = n
	goto b
m:
	av = *I(p.Add(a, base.MemoryEA32(m, u(l4), 40, 44)))
	aw = i(*B(p.Add(a, base.MemoryEA32(m, u(l4), 47, 48))))
	if aw&4 != 0 {
		goto q
	}
	T = 10
r:
	U = i(u(av) >> (uint(T) % 32))
	goto n
q:
	T = 20
	goto r
o:
	if y&512 == 0 {
		goto s
	}
	z = 0
	A = 4
	C = 1
t:
	if b != 0 {
		D = z
		E = A
		F = C
		goto e
	}
	D = z | i(u(y)>>1)&2048
	E = A
	F = C
e:
	aB = *I(p.Add(a, base.MemoryEA32(m, u(l4), 44, 48)))
	o = aB & 67108864
	if o == 0 {
		c = b
		goto u
	}
	aC = *I(p.Add(a, base.MemoryEA32(m, u(l4), 60, 64)))
	X = aC + f
	aD = *I(p.Add(a, base.MemoryEA32(m, u(X+-8), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA32(m, u(aD), 16, 20)))
	aE = i(*H(p.Add(a, base.MemoryEA32(m, u(X), 0, 2))))
	if aE&4095 != 0 {
		goto v
	}
	Z = Y & 32767
w:
	c = Z
u:
	if c != 0 {
		goto x
	}
	G = 0
y:
	q = *I(p.Add(a, base.MemoryEA32(m, u(l2+S+c<<2), 0, 4)))
	if 0 <= q {
		goto z
	}
	af = -1
A:
	d = af
	g = l0 + G
c:
	if o == 0 {
		e = b
		goto B
	}
	aM = *I(p.Add(a, base.MemoryEA32(m, u(l4), 60, 64)))
	ag = aM + f
	aN = *I(p.Add(a, base.MemoryEA32(m, u(ag+-8), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA32(m, u(aN), 16, 20)))
	aO = i(*H(p.Add(a, base.MemoryEA32(m, u(ag), 0, 2))))
	if aO&4095 != 0 {
		goto C
	}
	ai = ah & 32767
D:
	e = ai
B:
	if e != 0 {
		goto E
	}
	K = 0
F:
	r = *I(p.Add(a, base.MemoryEA32(m, u(l3+S+e<<2), 0, 4)))
	if 0 <= r {
		goto G
	}
	ao = -1
H:
	N = l1 + K
	s = ao
I:
	if l6 == 0 {
		goto f
	}
	if d != -1 {
		goto f
	}
	if s != -1 {
		h = s
		j = N
		goto a
	}
	k = -1
	l = b
	goto b
s:
	if l5 == 0 {
		goto J
	}
	if b == 1 {
		D = 0
		E = 7
		F = 1
		goto e
	}
J:
	ax = *I(p.Add(a, base.MemoryEA32(m, u(l4), 60, 64)))
	V = ax + f
	ay = i(*B(p.Add(a, base.MemoryEA32(m, u(V), 2, 3))))
	W = *I(p.Add(a, base.MemoryEA32(m, u(V+-8), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA32(m, u(W), 4, 8)))
	aA = i(*B(p.Add(a, base.MemoryEA32(m, u(W), 8, 9))))
	z = az
	A = aA
	C = i(u(ay&64) >> 6)
	goto t
v:
	Z = i(u(Y) >> 16)
	goto w
x:
	aF = *I(p.Add(a, base.MemoryEA32(m, u(l2+x+c<<2), 0, 4)))
	G = aF & 268435455
	goto y
z:
	if q&536870912 != 0 {
		goto K
	}
	aa = 0
	if q&268435456 != 0 {
		d = aa
		g = aa
		goto c
	}
	ab = 0
	ac = q&268435455 - G
	switch ac + 5 {
	case 0:
		d = ab
		g = ab
		goto c
	default:
		af = ac
		goto A
	case 3:
	}
K:
	if o == 0 {
		ad = c
		goto L
	}
	aG = *I(p.Add(a, base.MemoryEA32(m, u(l4), 64, 68)))
	aH = i(*H(p.Add(a, base.MemoryEA32(m, u(aG+c<<1), 0, 2))))
	ad = aH
L:
	aI = *I(p.Add(a, base.MemoryEA32(m, u(l4), 60, 64)))
	aJ = *I(p.Add(a, base.MemoryEA32(m, u(aI+ad*12), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA32(m, u(aJ), 0, 4)))
	if J == 0 {
		ae = 0
		d = ae
		g = ae
		goto c
	}
	aK = *I(p.Add(a, base.MemoryEA32(m, u(J), 4, 8)))
	aL = *I(p.Add(a, base.MemoryEA32(m, u(J), 8, 12)))
	d = aL
	g = aK
	goto c
C:
	ai = i(u(ah) >> 16)
	goto D
E:
	aP = *I(p.Add(a, base.MemoryEA32(m, u(l3+x+e<<2), 0, 4)))
	K = aP & 268435455
	goto F
a:
	ap = Fn57921(m, E, D, F, g, d, j, h)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto M
	}
	if ap != 0 {
		k = ap
		l = b
		goto b
	}
	aq = b + 1
	if n != aq {
		f = f + 12
		b = aq
		goto l
	}
	goto p
G:
	if r&536870912 != 0 {
		goto N
	}
	aj = 0
	if r&268435456 != 0 {
		h = aj
		j = aj
		goto a
	}
	ak = 0
	al = r&268435455 - K
	switch al + 5 {
	case 0:
		h = ak
		j = ak
		goto a
	default:
		ao = al
		goto H
	case 3:
	}
N:
	if o == 0 {
		am = e
		goto O
	}
	aQ = *I(p.Add(a, base.MemoryEA32(m, u(l4), 64, 68)))
	aR = i(*H(p.Add(a, base.MemoryEA32(m, u(aQ+e<<1), 0, 2))))
	am = aR
O:
	aS = *I(p.Add(a, base.MemoryEA32(m, u(l4), 60, 64)))
	aT = *I(p.Add(a, base.MemoryEA32(m, u(aS+am*12), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA32(m, u(aT), 0, 4)))
	if L == 0 {
		an = 0
		h = an
		j = an
		goto a
	}
	aU = *I(p.Add(a, base.MemoryEA32(m, u(L), 4, 8)))
	aV = *I(p.Add(a, base.MemoryEA32(m, u(L), 8, 12)))
	N = aU
	s = aV
	goto I
f:
	h = s
	j = N
	goto a
M:
	return 0
}
func Fn57985(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, ao, b, t, G, ap, g, K, aq, ar, L, c, as, N, at, O i
	var au, P, av, Q, aw, ax, ay, R, az, aA, aB, aC, d, e, l, w i
	var S, n, o, q, aD, aE, aF, aG, aH, aI, aJ, r, aK, T, x, aL i
	var U, y, aM, z, aN, A, V, aO, aP, W, aQ, aR, aS, X, Y, aT i
	var aU, Z, C, aa, D, E, aV, aW, ab, ac, aX, aY, aZ, ad, ae, a0 i
	var a1, af, ag, ah, ai, aj, a2, a3, ak, al, a4, F, am, an, a5, f i
	var a6, a7 j
	s = 0
	ao = m.G0
	b = ao - 144
	m.G0 = b
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	if G == s {
		c = s
		goto c
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	g = ap
	K = G
f:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 4)))
	ar = Fn9471(m, aq, t)
	a = m.M
	if ar == 0 {
		goto g
	}
	L = K + -1
	if L == 0 {
		c = s
		goto c
	}
	g = g + 72
	K = L
	goto f
b:
	m.G0 = b + 144
	return f
h:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	O = i(u(at)>>10) & 1023
	if N == O {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4))) = N
	*I(p.Add(a, v(u(b))+96)) = O
	Fn52998(m, l1, 2, 1808, 49401, b+96)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	f = 11
	goto b
j:
	if c != 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = t
	Fn52998(m, l1, 2, 1808, 1283254, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	f = 11
	goto b
c:
	goto j
g:
	c = g
	goto c
a:
	return 0
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = l2
	P = *I(p.Add(a, v(u(c))+36))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 4)))
	Q = av & 1023
	if P == Q {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4))) = P
	*I(p.Add(a, v(u(b))+84)) = Q
	*I(p.Add(a, v(u(b))+80)) = t
	Fn52998(m, l1, 2, 1808, 49080, b+80)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	f = 11
	goto b
k:
	ax = i(*H(p.Add(a, v(u(l2))+41)))
	if ax&4092 == 0 {
		f = 10
		goto b
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	R = 8
	az = *I(p.Add(a, v(u(c))+44))
	aA = 0
	aB = i(*H(p.Add(a, base.MemoryEA(m, 0, 354107, 2))))
	a6 = *J(p.Add(a, k[49]))
	aC = *I(p.Add(a, k[50]))
	a7 = *J(p.Add(a, k[51]))
	d = ay + R
	e = az + R
	l = 10
	w = aA
l:
	S = -4
	n = d + S
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e+S)), 0, 4)))
	aD = Fn9471(m, o, q)
	a = m.M
	if aD == 0 {
		r = l
		goto d
	}
	aE = i(*B(p.Add(a, v(u(l2))+33)))
	if aE&64 == 0 {
		goto e
	}
	aF = Fn9471(m, o, 295086)
	a = m.M
	if aF != 0 {
		goto m
	}
	aG = Fn9471(m, q, 295088)
	a = m.M
	if aG == 0 {
		r = l
		goto d
	}
m:
	aH = Fn9471(m, o, 295088)
	a = m.M
	if aH != 0 {
		goto e
	}
	aI = Fn9471(m, q, 295086)
	a = m.M
	if aI == 0 {
		r = l
		goto d
	}
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4))) = w
	*I(p.Add(a, v(u(b))+68)) = q
	*I(p.Add(a, v(u(b))+64)) = o
	Fn52998(m, l1, 2, 1808, 48940, b+64)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	r = 11
d:
	aK = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	T = 2
	x = d + T
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	U = 16
	y = aK | aL<<(uint(U)%32)
	aM = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
	z = e + T
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	A = aM | aN<<(uint(U)%32)
	V = y ^ A
	if V&4095 == 0 {
		C = V
		aa = r
		D = y
		E = A
		goto n
	}
	aO = *I(p.Add(a, v(u(l2))+12))
	aP = *I(p.Add(a, u(n)))
	W = 4095
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = A & W
	*I(p.Add(a, v(u(b))+56)) = y & W
	*I(p.Add(a, v(u(b))+52)) = aP
	*I(p.Add(a, v(u(b))+48)) = aO
	Fn52998(m, l1, 2, 1808, 49260, b+48)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = i(*H(p.Add(a, u(d))))
	aS = i(*B(p.Add(a, u(x))))
	X = 16
	Y = aR | aS<<(uint(X)%32)
	aT = i(*H(p.Add(a, u(e))))
	aU = i(*B(p.Add(a, u(z))))
	Z = aT | aU<<(uint(X)%32)
	C = Y ^ Z
	aa = 11
	D = Y
	E = Z
n:
	if C&4190208 == 0 {
		ag = C
		ah = aa
		ai = D
		aj = E
		goto o
	}
	aV = *I(p.Add(a, v(u(l2))+12))
	aW = *I(p.Add(a, u(n)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = aW
	*I(p.Add(a, v(u(b))+32)) = aV
	ab = 12
	ac = 1023
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = i(u(E)>>(uint(ab)%32)) & ac
	*I(p.Add(a, v(u(b))+40)) = i(u(D)>>(uint(ab)%32)) & ac
	Fn52998(m, l1, 2, 1808, 49331, b+32)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = i(*H(p.Add(a, u(d))))
	aZ = i(*B(p.Add(a, u(x))))
	ad = 16
	ae = aY | aZ<<(uint(ad)%32)
	a0 = i(*H(p.Add(a, u(e))))
	a1 = i(*B(p.Add(a, u(z))))
	af = a0 | a1<<(uint(ad)%32)
	ag = ae ^ af
	ah = 11
	ai = ae
	aj = af
o:
	*H(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 2))) = h(aB)
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 8))) = a6
	*I(p.Add(a, v(u(b))+119)) = aC
	*J(p.Add(a, v(u(b))+112)) = a7
	if ag&4194304 == 0 {
		F = ah
		goto p
	}
	a2 = *I(p.Add(a, v(u(l2))+12))
	a3 = *I(p.Add(a, u(n)))
	*I(p.Add(a, v(u(b))+20)) = a3
	*I(p.Add(a, v(u(b))+16)) = a2
	if aj&4194304 != 0 {
		goto q
	}
	ak = b + 112
r:
	*I(p.Add(a, v(u(b))+28)) = ak
	if ai&4194304 != 0 {
		goto s
	}
	al = b + 112
t:
	*I(p.Add(a, v(u(b))+24)) = al
	Fn52998(m, l1, 2, 1808, 178082, b+16)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	F = 120
p:
	am = 12
	an = w + 1
	a5 = *I(p.Add(a, v(u(l2))+40))
	if u(an) < u(i(u(a5)>>10)&1023) {
		d = d + am
		e = e + am
		l = F
		w = an
		goto l
	}
	f = F
	goto b
q:
	ak = b + 128
	goto r
s:
	al = b + 128
	goto t
}
func Fn58886(m *base.Module, l0 int32) {
	a := m.M
	var ak, b, O, e, c, al, am, an, P, Q, l, r, d, ao, s, ap i
	var aq, ar, as, at, au, av, n, aw, ax, ay, az, aA, aB, R, aC, S i
	var aD, t, T, aE, V, aF, W, X, Y, aG, aH, aI, aJ, f, Z, g i
	var o, aa, w, x, ab, ac, h, aK, aL, y, q, ad, aM, z, A, aN i
	var ae, aO, af, C, ag, D, E, aP, F, ah, G, ai, H, K, aQ, L i
	var aR, aS i
	var N, aT, aU, aV, aj j
	_, _, _ = aA, aH, aJ
	ak = m.G0
	b = ak - 192
	m.G0 = b
	O = *I(p.Add(a, base.MemoryEA(m, 0, 18516756, 4)))
	if O == 18516760 {
		goto e
	}
	e = O
f:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 208, 1))))
	if al != 1 {
		goto b
	}
	if l0 != 0 {
		goto g
	}
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 236, 1))))
	if am != 1 {
		goto b
	}
g:
	an = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(64), 4)))))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	Q = e + 24
	if P == Q {
		goto b
	}
	l = P
h:
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8)))
	r = 0
	d = Fn54112(m, N, r, r, r, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 180, 4))) = d
	if d == 0 {
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	if s&1048832 == 0 {
		goto i
	}
	*I(p.Add(a, v(u(b))+176)) = 800
	*I(p.Add(a, v(u(b))+172)) = 503479
	aT = *J(p.Add(a, v(u(b))+172))
	*J(p.Add(a, v(u(b))+8)) = aT
	ap = *I(p.Add(a, k[43]))
	Fn52839(m, ap, b+8)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *I(p.Add(a, v(u(b))+180))
	Fn53890(m, ar, 1, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *I(p.Add(a, v(u(b))+180))
	Fn53918(m, at, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = 0
	n = *I(p.Add(a, k[43]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4))), u(av))
	aw = base.AtomicLoad32_8u(m, n, i(28))
	if aw != 1 {
		goto c
	}
	ax = 0
	base.AtomicStore32_8(m, n, i(28), ax)
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	Fn57688(m, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = 0
	aB = *I(p.Add(a, k[41]))
	*I(p.Add(a, k[41])) = aB + 1
c:
	af = *I(p.Add(a, v(u(l))+4))
	if af == 0 {
		goto j
	}
	C = af
k:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if ag != 0 {
		C = ag
		goto k
	}
	F = C
l:
	if F != Q {
		l = F
		goto h
	}
b:
	ah = *I(p.Add(a, v(u(e))+4))
	if ah == 0 {
		goto m
	}
	G = ah
n:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if ai != 0 {
		G = ai
		goto n
	}
	L = G
o:
	if L != 18516760 {
		e = L
		goto f
	}
e:
	m.G0 = b + 192
	return
p:
	Fn9770(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn58887(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
i:
	if an != 3 {
		goto r
	}
	aU = *J(p.Add(a, v(u(d))+8))
	if 18446744069414584319 < v(aU) {
		t = d
		T = s
		goto s
	}
	R = b + 180
	Fn58754(m, b+184, c+476, R, R)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	S = *I(p.Add(a, v(u(b))+180))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 48, 4)))
	t = S
	T = aD
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 48, 4))) = T | 262144
	V = t
t:
	Fn56990(m, V, c)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	W = *I(p.Add(a, v(u(b))+180))
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 8)))
	*U(p.Add(a, base.MemoryEA(m, v(u(b)), 184, 4))) = u(aV)
	X = 20
	Y = Fn58791(m, b+X, 3, 14019, b+184, W+X)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = 11150376
	aH = Fn59015(m, Y)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
u:
	aN = *I(p.Add(a, v(u(b))+180))
	ae = 0
	Fn53890(m, aN, ae, ae)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto c
v:
	aj = *J(p.Add(a, v(u(c))+48))
	aJ = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18516788, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, 0, 18516792, 4)))
	if u(Z) <= u(f) {
		goto w
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = N
	*J(p.Add(a, u(f))) = aj
	A = f + 16
d:
	*I(p.Add(a, k[52])) = A
	goto u
r:
	*I(p.Add(a, v(u(d))+48)) = s | 262144
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 236, 1))))
	if aE != 1 {
		goto v
	}
	V = d
	goto t
w:
	g = *I(p.Add(a, k[53]))
	o = f - g
	aa = o >> 4
	w = aa + 1
	if 268435456 <= u(w) {
		goto q
	}
	x = Z - g
	ab = x >> 3
	if u(w) < u(ab) {
		goto x
	}
	ac = w
y:
	if u(x) < 2147483632 {
		goto z
	}
	h = 268435455
A:
	if h != 0 {
		goto B
	}
	y = 0
C:
	q = y + o
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8))) = N
	*J(p.Add(a, u(q))) = aj
	ad = q - aa<<4
	if o == 0 {
		goto D
	}
	base.MemoryCopy(m, ad, g, o)
D:
	aM = 0
	*I(p.Add(a, k[54])) = y + h<<4
	z = q + 16
	*I(p.Add(a, k[52])) = z
	*I(p.Add(a, k[53])) = ad
	if g == aM {
		A = z
		goto d
	}
	Fn9018(m, g, x)
	a = m.M
	A = z
	goto d
B:
	if 268435456 <= u(h) {
		goto p
	}
	aK = Fn9012(m, h<<4)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	y = aK
	goto C
x:
	ac = ab
	goto y
z:
	h = ac
	goto A
j:
	D = l
E:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if D != aP {
		D = E
		goto E
	}
	F = E
	goto l
m:
	H = e
F:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if H != aQ {
		H = K
		goto F
	}
	L = K
	goto o
}
func Fn59339(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var T, b, F, U, V, G, W, o, X, t, q, Y, w, r, Z, x i
	var aa, J, d, ab, K, y, z, ac, L, ad, s, l, N, A, O, ae i
	var af, c, f, P, B, ag, Q, ah, ai, aj, R, ak, C, al, e, g i
	var k, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA i
	var aB, aC, aD, aE, aF, aG, aH, aI, S, aJ, D, E, n, aK, aL, aM i
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, a3, a4, a5, a6, a7 j
	_, _, _, _, _, _, _, _, _, _ = ao, at, ax, aA, aD, aF, aH, aN, aQ, aT
	T = m.G0
	b = T - 112
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11206372
	F = Fn60621(m, l0+4, 24359, 24357, 1, l2)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = 11206404
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if 0 < V {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4))) = 0
	G = 0
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 196, 4)))
	o = Fn60464(m, G, 207467, W, G, b+100)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto e
	}
	*I(p.Add(a, v(u(b))+96)) = o
	t = *I(p.Add(a, v(u(b))+100))
	if 0 < t {
		goto o
	}
	if t != -127 {
		goto p
	}
o:
	*I(p.Add(a, u(l2))) = t
k:
	if o == 0 {
		goto j
	}
	Fn60451(m, o, 1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto q
	}
j:
	m.G0 = b + 112
	return l0
a:
	return 0
f:
	if q == 0 {
		goto k
	}
	Fn60451(m, q, 1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto r
	}
	goto k
g:
	if r == 0 {
		goto f
	}
	Fn60451(m, r, 1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto s
	}
	goto f
e:
	aS = i(m.ExcTag)
	a7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aT = Fn60622(m, F)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	{
		m.ExcTag = u(aS)
		m.ExcVals[0] = v(a7)
		m.ExcPending = 1
	}
	goto a
p:
	q = Fn60466(m, o, 125409, 0, b+100)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto h
	}
	*I(p.Add(a, v(u(b))+92)) = q
	w = *I(p.Add(a, v(u(b))+100))
	if 0 < w {
		goto t
	}
	if w != -127 {
		goto u
	}
t:
	*I(p.Add(a, u(l2))) = w
	goto f
h:
	aP = i(m.ExcTag)
	a6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aQ = Fn59340(m, b+96)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto e
	}
	{
		m.ExcTag = u(aP)
		m.ExcVals[0] = v(a6)
		m.ExcPending = 1
	}
	goto e
u:
	r = Fn60466(m, q, 322667, 0, b+100)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	*I(p.Add(a, v(u(b))+88)) = r
	x = *I(p.Add(a, v(u(b))+100))
	if 0 < x {
		goto v
	}
	if x != -127 {
		goto w
	}
v:
	*I(p.Add(a, u(l2))) = x
	goto g
b:
	aM = i(m.ExcTag)
	a5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aN = Fn59340(m, b+92)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto h
	}
	{
		m.ExcTag = u(aM)
		m.ExcVals[0] = v(a5)
		m.ExcPending = 1
	}
	goto h
w:
	aa = *I(p.Add(a, u(l2)))
	*I(p.Add(a, v(u(b))+100)) = aa
	J = 0
x:
	*I(p.Add(a, v(u(b))+84)) = 0
	d = Fn60461(m, r, J, b+100)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	*I(p.Add(a, v(u(b))+84)) = d
	K = base.B2i32(d == 0)
	y = *I(p.Add(a, u(l2)))
	z = *I(p.Add(a, v(u(b))+100))
	if d == 0 {
		D = K
		E = y
		n = z
		goto l
	}
	if 0 < z {
		D = K
		E = y
		n = z
		goto l
	}
	ac = 2
	*H(p.Add(a, v(u(b))+24)) = h(ac)
	*I(p.Add(a, v(u(b))+20)) = 11515044
	L = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = L
	if 0 < y {
		k = L
		goto m
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	s = ad + 20
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 4)))
	N = b + 108
	if l&-268435456 != 1610612736 {
		goto y
	}
	A = l & 268435455
	O = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 28, 4)))
	if O <= A {
		goto z
	}
	ae = *I(p.Add(a, v(u(s))+24))
	c = ae + A<<1
A:
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
	if f&64512 == 56320 {
		goto B
	}
	if f == 0 {
		Q = c
		goto C
	}
	P = c
D:
	B = P + 2
	ag = i(*H(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 2))))
	if ag != 0 {
		P = B
		goto D
	}
	Q = B
C:
	e = c
	g = (Q - c) >> 1
d:
	if N == 0 {
		goto E
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = g
E:
	if e != 0 {
		k = e
		goto m
	}
	*I(p.Add(a, u(l2))) = 17
	k = 0
m:
	*I(p.Add(a, v(u(b))+16)) = k
	am = *I(p.Add(a, u(l2)))
	if 0 < am {
		goto F
	}
	*I(p.Add(a, v(u(b))+104)) = k
	an = *I(p.Add(a, v(u(b))+108))
	ao = Fn60346(m, b+20, 1, b+104, an)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto G
	}
	*I(p.Add(a, v(u(b))+8)) = k
H:
	av = *I(p.Add(a, u(l0)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 12, 4)))
	ax = m.T0[aw].(func(*base.Module, i, i, i) i)(m, l0, b+20, l2)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto I
	}
	aH = Fn60353(m, b+20)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	S = *I(p.Add(a, v(u(b))+100))
	if S < 1 {
		J = d
		goto x
	}
	aJ = *I(p.Add(a, u(l2)))
	D = 0
	E = aJ
	n = S
l:
	if n < 1 {
		goto i
	}
	if n == 8 {
		goto i
	}
	if 0 < E {
		goto i
	}
	*I(p.Add(a, u(l2))) = n
i:
	if D != 0 {
		goto g
	}
	Fn60451(m, d, 1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto J
	}
	goto g
c:
	aC = i(m.ExcTag)
	a4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aD = Fn59340(m, b+84)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	aF = Fn59340(m, b+88)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(a4)
		m.ExcPending = 1
	}
	goto b
n:
	as = i(m.ExcTag)
	a2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	at = Fn60353(m, b+20)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto c
	}
	{
		m.ExcTag = u(as)
		m.ExcVals[0] = v(a2)
		m.ExcPending = 1
	}
	goto c
y:
	R = 0
	if 268435455 < u(l) {
		e = R
		g = R
		goto d
	}
	if l != 0 {
		goto K
	}
	C = 11533088
L:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	e = C + 4
	g = al
	goto d
z:
	af = *I(p.Add(a, v(u(s))+8))
	c = af + (A-O)<<1
	goto A
B:
	if !(57326 < u(f)) {
		e = c + 2
		g = f & 1023
		goto d
	}
	if !(57342 < u(f)) {
		ah = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 2))))
		e = c + 4
		g = f<<16 | ah + 537985024
		goto d
	}
	ai = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 2))))
	aj = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 2))))
	e = c + 6
	g = ai<<16 | aj
	goto d
K:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	C = ak + l<<2
	goto L
F:
	Fn60339(m, b+20)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto n
	}
	goto H
G:
	aq = i(m.ExcTag)
	a1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = k
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(a1)
		m.ExcPending = 1
	}
	goto n
I:
	az = i(m.ExcTag)
	a3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aA = Fn60353(m, b+20)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto c
	}
	{
		m.ExcTag = u(az)
		m.ExcVals[0] = v(a3)
		m.ExcPending = 1
	}
	goto c
J:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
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
	aW = m.ExcPending
	if aW != 0 {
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
	aY = m.ExcPending
	if aY != 0 {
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
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn59683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ak, br, Y, Z, al, am, o, bs, bt, an, bu, ao, F, aa, bv, bw i
	var ap, bx, G, aq, ar, as, by, at, ab, bz, au, q, av, aw, ax, k i
	var ay, az, c, r, e, bA, bB, aA, aB, aC, d, f, bC, aD, bD, bE i
	var aE, bF, bG, s, aF, bH, bI, bJ, aG, bK, aH, aI, aJ, aK, bL, t i
	var J, aL, l, ac, bM, bN, bO, bP, P, ad, bQ, g, bR, aM, bS, bT i
	var aN, bU, bV, w, aO, bW, bX, bY, aP, bZ, aQ, aR, aS, aT, b0, x i
	var aU, aV, K, aW, aX, aY, aZ, j, b1, a0, b2, b3, a1, b4, b5, y i
	var a2, b6, b7, b8, a3, b9, a4, a5, a6, a7, ca, z, L, Q, a8, a9 i
	var ba, ae, af, D, N, R, bb, bc, cb, cc, cd, bd, be, ag, ce, cf i
	var ah, cg, bf, ai, bg, aj, bh, ch, bi, ci, cj, bj, bk, ck, cl, E i
	var n, S, A, cm, cn, bl, bm, T, co, cp, cq, cr, O, U, V, cs i
	var ct, bn, cu, cv, C, bo, cw, cx, cy, W, bp, bq, X i
	_, _, _ = bs, bM, cw
	ak = l0 + 8
	if l2 != 0 {
		goto u
	}
	br = i(*H(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 2))))
	Y = 0
v:
	Z = Y + 2
	al = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1+Y)), 0, 2))))
	if al == 0 {
		goto w
	}
	if u(al) < u(br&65535) {
		Y = Z
		goto v
	}
w:
	am = l1 + Z
	o = am + -2
	if l3 == 0 {
		goto q
	}
	if Z == 2 {
		goto q
	}
	bs = Fn59639(m, l3, l1, o, l4)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto d
	}
q:
	an = 0
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if an < bu {
		goto r
	}
	if u(o) <= u(l1) {
		ar = l1
		as = an
		goto x
	}
	ao = am + -4
	F = i(*H(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 2))))
	aa = 0
	bv = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 2))))
	if F < bv {
		G = aa
		goto f
	}
	if 65535 < u(F) {
		goto y
	}
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(bw+i(u(F)>>8))), 0, 1))))
	if ap == 0 {
		G = aa
		goto f
	}
	if i(1)<<(uint(i(u(F)>>5)&7)%32)&ap == 0 {
		G = aa
		goto f
	}
y:
	bx = Fn59646(m, l0, F)
	a = m.M
	G = bx
f:
	if 1 < u(G) {
		goto z
	}
	aq = o
A:
	ar = aq
	as = G
x:
	by = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))))
	if by == 0 {
		goto r
	}
	at = o
B:
	ab = at + 2
	bz = i(*H(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 2))))
	if bz != 0 {
		at = ab
		goto B
	}
	au = ar
	q = ab
	av = l0 + 8
	aw = o
	ax = as
C:
	k = aw
	ay = ax
	az = au
D:
	c = k
	r = ay
E:
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
	bA = i(*H(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 2))))
	if u(bA) <= u(e) {
		goto F
	}
	l = c + 2
	ac = e ^ -1
s:
	if l != q {
		c = l
		r = ac
		goto E
	}
	if l3 == 0 {
		P = l
		goto g
	}
	if q == k {
		P = l
		goto g
	}
	bM = Fn59639(m, l3, k, l, l4)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto d
	}
	P = l
g:
	return P
r:
	return o
e:
	return X
u:
	if l1 == l2 {
		X = l1
		goto e
	}
	au = l1
	q = l2
	av = ak
	aw = l1
	ax = 0
	goto C
d:
	return 0
z:
	aq = ao
	goto A
G:
	X = W
	goto e
h:
	if u(d) < 65536 {
		goto H
	}
	N = 2
I:
	R = c + N<<1
	if u(i(u(J)>>8)) < u(ae&255) {
		goto J
	}
	if J&254 != 0 {
		goto K
	}
	bb = R
L:
	if l3 == 0 {
		goto M
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 4)))
	if N <= bc {
		bd = bc
		goto N
	}
	cb = Fn59632(m, l3, N, l4)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto d
	}
	if cb == 0 {
		X = R
		goto e
	}
	cd = *I(p.Add(a, v(u(l3))+20))
	bd = cd
N:
	*I(p.Add(a, v(u(l3))+20)) = bd - N
	if 65535 < u(d) {
		goto O
	}
	be = *I(p.Add(a, v(u(l3))+16))
	*H(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 2))) = h(d)
	ah = be + 2
P:
	*I(p.Add(a, v(u(l3))+16)) = ah
	*I(p.Add(a, v(u(l3))+12)) = ah
	cg = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 24, 1))) = b(cg)
M:
	W = R
	bp = J
	bq = bb
Q:
	if W != q {
		k = W
		ay = bp
		az = bq
		goto D
	}
	goto G
t:
	if -1 < r {
		goto R
	}
	ad = r ^ -1
	bQ = i(*H(p.Add(a, v(u(l0))+4)))
	if u(ad) < u(bQ) {
		ae = 0
		af = c
		D = c
		goto h
	}
	g = Fn59630(m, l0, ad)
	a = m.M
	bR = i(*H(p.Add(a, v(u(l0))+22)))
	if u(g) < u(bR) {
		w = g
		goto i
	}
	if u(g) < 64512 {
		goto S
	}
	aM = i(u(g) >> 1)
	x = aM<<8 | aM&255
a:
	aU = x & 65535
	if 1 < u(aU) {
		goto T
	}
	aV = 0
U:
	a9 = aU
	ba = c + aV
V:
	ae = a9
	af = c
	D = ba
	goto h
W:
	if c != k {
		goto X
	}
	ae = r
	af = k
	D = az
	goto h
F:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(bB+i(u(e)>>8))), 0, 1))))
	if aA == 0 {
		goto Y
	}
	if i(1)<<(uint(i(u(e)>>5)&7)%32)&aA != 0 {
		goto Z
	}
Y:
	l = c + 2
	ac = 0
	goto s
Z:
	if e&64512 != 55296 {
		d = e
		goto j
	}
	aB = c + 2
	if aB == q {
		d = e
		goto j
	}
	aC = i(*H(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 2))))
	if aC&64512 != 56320 {
		d = e
		goto j
	}
	d = e<<10 + aC + -56613888
j:
	f = Fn59630(m, l0, d)
	a = m.M
	bC = i(*H(p.Add(a, v(u(l0))+22)))
	if u(f) < u(bC) {
		s = f
		goto k
	}
	if u(f) < 64512 {
		goto aa
	}
	aD = i(u(f) >> 1)
	t = aD<<8 | aD&255
b:
	J = t & 65535
	if 255 < u(J) {
		goto W
	}
	if u(d) < 65536 {
		goto ab
	}
	aL = 4
ac:
	l = c + aL
	ac = J
	goto s
ad:
	t = i(u(aE) >> 1)
	goto b
k:
	aF = 0
	bH = i(*H(p.Add(a, v(u(l0))+10)))
	if u(s) <= u(bH) {
		t = aF
		goto b
	}
	bI = i(*H(p.Add(a, v(u(l0))+12)))
	if s == bI|1 {
		t = aF
		goto b
	}
	bJ = *I(p.Add(a, v(u(l0))+36))
	aG = i(*H(p.Add(a, v(u(l0))+26)))
	bK = i(*H(p.Add(a, v(u(l0))+22)))
	if u(s) < u(aG) {
		goto ae
	}
	aH = s - aG + bK
af:
	aI = bJ + aH&65534
	aJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 2))))
	aK = i(u(aJ) >> 8)
	if aJ&128 == 0 {
		t = aK
		goto b
	}
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(aI+-1)), 0, 1))))
	t = bL<<8 | aK
	goto b
aa:
	bD = i(*H(p.Add(a, v(u(l0))+30)))
	if u(bD) <= u(f) {
		t = 0
		goto b
	}
	bE = i(*H(p.Add(a, v(u(l0))+26)))
	if u(bE) <= u(f) {
		s = f
		goto k
	}
	aE = f & 6
	if u(aE) < 3 {
		goto ad
	}
	bF = i(*H(p.Add(a, v(u(l0))+24)))
	bG = Fn59635(m, l0, d+i(u(f)>>3)-bF)
	a = m.M
	s = bG
	goto k
ae:
	aH = s
	goto af
ab:
	aL = 2
	goto ac
X:
	if l3 == 0 {
		goto t
	}
	bO = Fn59639(m, l3, k, c, l4)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto d
	}
	if bO != 0 {
		goto t
	}
	P = c
	goto g
R:
	K = c + -2
	if u(K) <= u(k) {
		L = r
		Q = K
		goto l
	}
	aW = i(*H(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 2))))
	if aW&64512 != 56320 {
		L = r
		Q = K
		goto l
	}
	aX = c + -4
	aY = i(*H(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 2))))
	if aY&64512 != 55296 {
		L = r
		Q = K
		goto l
	}
	aZ = aW + aY<<10 + -56613888
	j = Fn59630(m, l0, aZ)
	a = m.M
	b1 = i(*H(p.Add(a, v(u(l0))+22)))
	if u(j) < u(b1) {
		y = j
		goto m
	}
	if u(j) < 64512 {
		goto ag
	}
	a0 = i(u(j) >> 1)
	z = a0<<8 | a0&255
c:
	L = z & 65535
	Q = aX
l:
	if 1 < u(L) {
		goto ah
	}
	a8 = c
ai:
	a9 = L
	ba = a8
	goto V
aj:
	x = i(u(aN) >> 1)
	goto a
i:
	aO = 0
	bW = i(*H(p.Add(a, v(u(l0))+10)))
	if u(w) <= u(bW) {
		x = aO
		goto a
	}
	bX = i(*H(p.Add(a, v(u(l0))+12)))
	if w == bX|1 {
		x = aO
		goto a
	}
	bY = *I(p.Add(a, v(u(l0))+36))
	aP = i(*H(p.Add(a, v(u(l0))+26)))
	bZ = i(*H(p.Add(a, v(u(l0))+22)))
	if u(w) < u(aP) {
		goto ak
	}
	aQ = w - aP + bZ
al:
	aR = bY + aQ&65534
	aS = i(*H(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 2))))
	aT = i(u(aS) >> 8)
	if aS&128 == 0 {
		x = aT
		goto a
	}
	b0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aR+-1)), 0, 1))))
	x = b0<<8 | aT
	goto a
S:
	bS = i(*H(p.Add(a, v(u(l0))+30)))
	if u(bS) <= u(g) {
		x = 0
		goto a
	}
	bT = i(*H(p.Add(a, v(u(l0))+26)))
	if u(bT) <= u(g) {
		w = g
		goto i
	}
	aN = g & 6
	if u(aN) < 3 {
		goto aj
	}
	bU = i(*H(p.Add(a, v(u(l0))+24)))
	bV = Fn59635(m, l0, ad+i(u(g)>>3)-bU)
	a = m.M
	w = bV
	goto i
ak:
	aQ = w
	goto al
T:
	aV = -2
	goto U
am:
	z = i(u(a1) >> 1)
	goto c
m:
	a2 = 0
	b6 = i(*H(p.Add(a, v(u(l0))+10)))
	if u(y) <= u(b6) {
		z = a2
		goto c
	}
	b7 = i(*H(p.Add(a, v(u(l0))+12)))
	if y == b7|1 {
		z = a2
		goto c
	}
	b8 = *I(p.Add(a, v(u(l0))+36))
	a3 = i(*H(p.Add(a, v(u(l0))+26)))
	b9 = i(*H(p.Add(a, v(u(l0))+22)))
	if u(y) < u(a3) {
		goto an
	}
	a4 = y - a3 + b9
ao:
	a5 = b8 + a4&65534
	a6 = i(*H(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 2))))
	a7 = i(u(a6) >> 8)
	if a6&128 == 0 {
		z = a7
		goto c
	}
	ca = i(*B(p.Add(a, base.MemoryEA(m, v(u(a5+-1)), 0, 1))))
	z = ca<<8 | a7
	goto c
ag:
	b2 = i(*H(p.Add(a, v(u(l0))+30)))
	if u(b2) <= u(j) {
		z = 0
		goto c
	}
	b3 = i(*H(p.Add(a, v(u(l0))+26)))
	if u(b3) <= u(j) {
		y = j
		goto m
	}
	a1 = j & 6
	if u(a1) < 3 {
		goto am
	}
	b4 = i(*H(p.Add(a, v(u(l0))+24)))
	b5 = Fn59635(m, l0, aZ+i(u(j)>>3)-b4)
	a = m.M
	y = b5
	goto m
an:
	a4 = y
	goto ao
ah:
	a8 = Q
	goto ai
H:
	N = 1
	goto I
J:
	if l3 != 0 {
		goto ap
	}
	return D
K:
	bb = D
	goto L
O:
	ag = *I(p.Add(a, v(u(l3))+16))
	ce = d&1023 | 56320
	*H(p.Add(a, base.MemoryEA(m, v(u(ag)), 2, 2))) = h(ce)
	cf = i(u(d)>>10) + -10304
	*H(p.Add(a, u(ag))) = h(cf)
	ah = ag + 4
	goto P
ap:
	bf = 1
	ai = (af - D) >> (uint(bf) % 32)
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	aj = *I(p.Add(a, v(u(l3))+8))
	if (bg-aj)>>(uint(bf)%32) <= ai {
		goto aq
	}
	bh = bg - ai<<1
	*I(p.Add(a, v(u(l3))+16)) = bh
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 4)))
	*I(p.Add(a, v(u(l3))+20)) = ch + ai
	bk = bh
ar:
	*I(p.Add(a, v(u(l3))+12)) = bk
	ck = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 24, 1))) = b(ck)
	cl = i(*H(p.Add(a, v(u(l0))+8)))
	E = *I(p.Add(a, v(u(l0))+32))
	n = R
as:
	if u(q) <= u(n) {
		C = n
		goto n
	}
	S = n + 2
	A = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 2))))
	if A&63488 == 55296 {
		goto at
	}
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	cn = i(*H(p.Add(a, base.MemoryEA(m, v(u(cm+i(u(A)>>5)&2046)), 0, 2))))
	O = S
	U = A
	V = A&63 + cn
o:
	if u(U) < u(cl) {
		C = n
		goto n
	}
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	ct = i(*H(p.Add(a, base.MemoryEA(m, v(u(cs+V<<1)), 0, 2))))
	bn = ct & 65535
	cu = Fn59657(m, l0, bn)
	a = m.M
	if cu != 0 {
		C = n
		goto n
	}
	cv = Fn59666(m, l0, bn)
	a = m.M
	if cv == 0 {
		n = O
		goto as
	}
	C = O
n:
	bo = 0
	cw = Fn59654(m, l0, D, C, bo, bo, l3, l4)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto d
	}
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if 1 <= cy {
		X = C
		goto e
	}
	W = C
	bp = 0
	bq = C
	goto Q
aq:
	*I(p.Add(a, v(u(l3))+16)) = aj
	bi = *I(p.Add(a, v(u(l3))+4))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 12, 4)))
	cj = i(*H(p.Add(a, v(u(bi))+4)))
	if cj&2 != 0 {
		goto au
	}
	bj = ci
av:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 4))) = bj
	bk = aj
	goto ar
au:
	bj = 29
	goto av
at:
	if A&1024 != 0 {
		goto p
	}
	if S == q {
		goto p
	}
	bl = i(*H(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 2))))
	if bl&64512 != 56320 {
		goto p
	}
	bm = n + 4
	T = A<<10 + bl + -56613888
	co = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 4)))
	if T < co {
		goto aw
	}
	cp = *I(p.Add(a, v(u(E))+12))
	O = bm
	U = T
	V = cp + -2
	goto o
p:
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	O = S
	U = A
	V = cr + -1
	goto o
aw:
	cq = Fn60021(m, E, T)
	a = m.M
	O = bm
	U = T
	V = cq
	goto o
}
func Fn59886(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ab, A, ac, ad, ae, d, e, af, ag, ah, C, D, ai, aj, ak, al i
	var am, an, ao, ap, aq, c, b, f, l, E, F, ar, G, as, at, J i
	var au, av, aw, K, L, ax, N, ay, az, n, aA, O, aB, aC, o, P i
	var Q, q, aD, R, r, S, U, s, g, V, t, w, aE, aF, aG, W i
	var X, x, h, Y, Z, y, aH, z, aa, aI, aJ, aK i
	if 55295 < u(l0) {
		goto e
	}
	ab = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>4)&268435454)), 11302144, 2))))
	d = ab<<2 + l0&31
c:
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(d<<1)), 11302144, 2))))
	if e&8 != 0 {
		goto f
	}
	if u(e) < 128 {
		goto b
	}
	if e&3 == 0 {
		goto b
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	m.T0[ag].(func(*base.Module, i, i))(m, af, l0+base.I32_extend16_s(e)>>7)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	return
e:
	if 65535 < u(l0) {
		goto g
	}
	if u(l0) < 56320 {
		goto h
	}
	A = 0
i:
	ac = i(*H(p.Add(a, base.MemoryEA(m, v(u(A+i(u(l0)>>4)&268435454)), 11302144, 2))))
	d = ac<<2 + l0&31
	goto c
g:
	if u(l0) <= 1114111 {
		goto j
	}
	d = 3596
	goto c
h:
	A = 640
	goto i
j:
	if !(u(l0) <= 919551) {
		d = 13368
		goto c
	}
	ad = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>10)&4194302)), 11306304, 2))))
	ae = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>4)&126+ad<<1)), 11302144, 2))))
	d = ae<<2 + l0&31
	goto c
b:
	return
f:
	C = i(u(e)>>3) & 8190
	D = i(*T(p.Add(a, base.MemoryEA(m, v(u(C)), 11298048, 2))))
	if -1 < D {
		goto k
	}
	if l0 == 304 {
		goto l
	}
	if l0 != 73 {
		goto d
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	m.T0[aj].(func(*base.Module, i, i))(m, ai, 105)
	a = m.M
	ak = m.ExcPending
	if ak == 0 {
		return
	}
a:
	return
d:
	c = C + 11298050
	b = D & 65535
	f = b & 256
	l = 0
m:
	E = i(1) << (uint(l) % 32)
	if E&b == 0 {
		goto n
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(j(E)+j(i(-1)))&b+i(k[55]))), 0, 1))))
	if f != 0 {
		goto o
	}
	ar = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+F<<1)), 0, 2))))
	J = ar
p:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	m.T0[av].(func(*base.Module, i, i))(m, au, J)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
n:
	K = l + 1
	if K != 4 {
		l = K
		goto m
	}
	if b&16 == 0 {
		goto q
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(b&15)), 11296144, 1))))
	if f != 0 {
		goto r
	}
	ax = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+L<<1)), 0, 2))))
	n = ax
s:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b&1024 != 0 {
		goto t
	}
	O = n
u:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	m.T0[aB].(func(*base.Module, i, i))(m, aA, O+l0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
q:
	o = 0
	if b&64 == o {
		R = o
		r = o
		goto v
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(b&63)), 11296144, 1))))
	Q = 2
	if f != 0 {
		goto w
	}
	q = c + P<<1
x:
	aD = i(*H(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 2))))
	R = q + 2
	r = aD & 15
v:
	if b&128 == 0 {
		x = R
		goto y
	}
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(b&127)), 11296144, 1))))
	U = 2
	if f != 0 {
		goto z
	}
	s = c + S<<1
A:
	g = i(*H(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 2))))
	V = 15
	t = s + g&V<<1 + 2
	w = i(u(g)>>4) & V
	if w == 0 {
		W = t
		goto B
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	m.T0[aF].(func(*base.Module, i, i, i))(m, aE, t, w)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	W = t + w<<1
B:
	X = 30
	x = W + i(u(g)>>7)&X + i(u(g)>>11)&X
y:
	if r == 0 {
		goto b
	}
	h = 0
C:
	Y = 1
	Z = h + Y
	y = i(*H(p.Add(a, base.MemoryEA(m, v(u(x+h<<(uint(Y)%32))), 0, 2))))
	if y&64512 == 55296 {
		goto D
	}
	z = Z
	aa = y
E:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	m.T0[aJ].(func(*base.Module, i, i))(m, aI, aa)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if z < r {
		h = z
		goto C
	}
	goto b
k:
	if l0 == 305 {
		goto b
	}
	if l0 != 105 {
		goto d
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	m.T0[ap].(func(*base.Module, i, i))(m, ao, 73)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	return
l:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	m.T0[am].(func(*base.Module, i, i, i))(m, al, 11296400, 2)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	return
o:
	G = c + F<<2
	as = i(*H(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 2))))
	at = i(*H(p.Add(a, base.MemoryEA(m, v(u(G)), 2, 2))))
	J = as<<16 | at
	goto p
r:
	N = c + L<<2
	ay = i(*H(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 2))))
	az = i(*H(p.Add(a, base.MemoryEA(m, v(u(N)), 2, 2))))
	n = ay<<16 | az
	goto s
t:
	O = 0 - n
	goto u
w:
	q = c + P<<(uint(Q)%32) + Q
	goto x
z:
	s = c + S<<(uint(U)%32) + U
	goto A
D:
	aH = i(*H(p.Add(a, base.MemoryEA(m, v(u(x+Z<<1)), 0, 2))))
	z = h + 2
	aa = y<<10 + aH + -56613888
	goto E
}
func Fn61496(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aj, d, ak, c, A, al, am, an, ao, r, C, ap, aq, D, E, g i
	var F, ar, G, H, as, K, at, l, L, au, e, N, av, O, aw, ax i
	var P, Q, ay, R, S, az, T, aA, aB, aC, aD, aE, aF, V, aG, aH i
	var W, aI, X, aJ, s, aK, n, Y, aL, aM, Z, aN, o, aa, aO, aP i
	var aQ, aR, ab, f i
	var t, ac, ad, ae, aS, aT, aU, q, aV, aW, aX, h, aY, aZ, a0, w j
	var a1, a2, x, af, ag, ah, a3, a4, a5, y, a6, z, ai j
	aj = m.G0
	d = aj - 16
	m.G0 = d
	ak = m.G1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(ak+544)), 0, 4)))
	if c == 0 {
		goto c
	}
	A = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 2208, 4))) = A
	*I(p.Add(a, v(u(c))+2204)) = l0
	al = i(*B(p.Add(a, base.MemoryEA(m, 0, 18691392, 1))))
	if al != 1 {
		f = A
		goto a
	}
	am = 0
	an = i(*B(p.Add(a, base.MemoryEA(m, 0, 18691456, 1))))
	if an != 1 {
		goto g
	}
	ao = i(*B(p.Add(a, v(u(c))+436)))
	if ao != 1 {
		f = am
		goto a
	}
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 3296, 4)))
	if r != 0 {
		goto h
	}
	x = 0
i:
	if l0 == 0 {
		goto c
	}
	X = 0
	aJ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, X, i(18701404), 4)))))
	if u(aJ) < u(l0) {
		f = X
		goto a
	}
	s = 0
	aK = *I(p.Add(a, base.MemoryEA(m, 0, 18701340, 4)))
	n = aK + l0<<8
	Y = n + -256
	if Y == s {
		f = s
		goto a
	}
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+-252)), 0, 1))))
	if aL != 1 {
		f = s
		goto a
	}
	*I(p.Add(a, v(u(c))+3296)) = Y
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+-251)), 0, 1))))
	if aM != 1 {
		y = 0
		goto d
	}
	if x != 0 {
		y = x
		goto d
	}
	Z = 0
	aN = m.G0
	o = aN - 16
	m.G0 = o
	aa = Fn9115(m, Z, 1, o+8)
	a = m.M
	if aa == Z {
		goto j
	}
	aO = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aO+28)), 0, 4))) = aa
k:
	m.G0 = o + 16
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	a5 = j(*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))))
	y = a4*1000000000 + a5
d:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 3312, 8))) = 0
	*J(p.Add(a, v(u(c))+3304)) = y
	aP = i(*B(p.Add(a, k[56])))
	if aP != 1 {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 3324, 4))) = l2
	*I(p.Add(a, v(u(c))+3320)) = l1
	*J(p.Add(a, v(u(c))+3264)) = 0
	*I(p.Add(a, v(u(c))+568)) = 3
	a6 = *J(p.Add(a, v(u(c))+504))
	*J(p.Add(a, v(u(c))+3248)) = a6
	z = *J(p.Add(a, v(u(c))+456))
	*J(p.Add(a, v(u(c))+3256)) = z
	*J(p.Add(a, v(u(c))+552)) = z
	*J(p.Add(a, v(u(c))+456)) = z + 1
l:
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+-248)), 0, 1))))
	if aQ&8 != 0 {
		goto m
	}
	aR = *I(p.Add(a, v(u(c))+2208))
	f = aR
a:
	m.G0 = d + 16
	return f
c:
	f = 0
	goto a
h:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 3348, 4)))
	ap = i(*B(p.Add(a, v(u(c))+2)))
	if ap != 0 {
		goto n
	}
	aq = 0
	D = *I(p.Add(a, base.MemoryEA(m, 0, 18701444, 4)))
	if D == aq {
		goto o
	}
	E = *I(p.Add(a, v(u(c))+12))
	g = E
p:
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(g+24)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 8))) = -1
	F = g + 32
	if u(F) < u(E+D<<5) {
		g = F
		goto p
	}
o:
	ar = 1
	*B(p.Add(a, v(u(c))+2)) = b(ar)
n:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4)))
	H = *I(p.Add(a, v(u(c))+12))
	as = i(*B(p.Add(a, v(u(r))+5)))
	if as != 1 {
		goto q
	}
	K = 0
	at = m.G0
	l = at - 16
	m.G0 = l
	L = Fn9115(m, K, 1, l+8)
	a = m.M
	if L == K {
		goto r
	}
	au = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(au+28)), 0, 4))) = L
s:
	m.G0 = l + 16
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	aU = j(*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))))
	q = aT*1000000000 + aU
	*J(p.Add(a, v(u(c))+3312)) = q
	e = H + G<<5
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, u(e))) = aV + 1
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	aX = *J(p.Add(a, v(u(c))+3304))
	h = q - aX
	*J(p.Add(a, v(u(e))+8)) = aW + h
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	if v(aY) <= v(h) {
		goto t
	}
	*J(p.Add(a, v(u(e))+16)) = h
t:
	aZ = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	if v(h) <= v(aZ) {
		w = q
		goto e
	}
	*J(p.Add(a, v(u(e))+24)) = h
	w = q
e:
	av = i(*B(p.Add(a, k[56])))
	if av != 1 {
		goto b
	}
	O = c + 3248
	a1 = *J(p.Add(a, v(u(c))+456))
	*J(p.Add(a, v(u(c))+3264)) = a1
	aw = i(*B(p.Add(a, v(u(c))+440)))
	if aw != 1 {
		goto f
	}
	ax = 0
	P = *I(p.Add(a, base.MemoryEA(m, 0, 18695424, 4)))
	if P == ax {
		goto f
	}
	Q = *I(p.Add(a, v(u(c))+1376))
	ay = *I(p.Add(a, v(u(c))+1380))
	R = 96
	base.MemoryCopy(m, ay+Q*R, O, R)
	S = Q + 1
	if u(S) < u(P) {
		T = S
		goto u
	}
	az = 1
	*B(p.Add(a, v(u(c))+1372)) = b(az)
	T = 0
u:
	*I(p.Add(a, v(u(c))+1376)) = T
f:
	aA = i(*B(p.Add(a, v(u(c))+441)))
	if aA != 1 {
		goto b
	}
	aB = 0
	aC = *I(p.Add(a, k[57]))
	if aC == aB {
		goto b
	}
	aD = 0
	aE = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, aD, i(18689600), 4))), base.Ui32(i(1))))
	aF = *I(p.Add(a, k[57]))
	V = base.I32_rem_u_s(aE, aF)
	if V != 0 {
		goto v
	}
	aG = 1
	*B(p.Add(a, k[58])) = b(aG)
v:
	aH = *I(p.Add(a, k[59]))
	W = 96
	base.MemoryCopy(m, aH+V*W, O, W)
b:
	*I(p.Add(a, v(u(c))+3296)) = 0
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 8)))
	*J(p.Add(a, v(u(c))+552)) = a2
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 24, 4)))
	*I(p.Add(a, v(u(c))+568)) = aI
	x = w
	goto i
q:
	N = H + G<<5
	a0 = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
	*J(p.Add(a, u(N))) = a0 + 1
	w = 0
	goto e
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 0
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	ad = 1000000000
	ae = base.I64_div_u_s(ac, ad)
	*J(p.Add(a, u(d))) = ae
	aS = ac - ae*ad
	*U(p.Add(a, v(u(d))+8)) = u(aS)
	goto s
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 0
	af = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	ag = 1000000000
	ah = base.I64_div_u_s(af, ag)
	*J(p.Add(a, u(d))) = ah
	a3 = af - ah*ag
	*U(p.Add(a, v(u(d))+8)) = u(a3)
	goto k
m:
	ai = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 3328, 8))) = ai
	ab = c + 3328
	*I(p.Add(a, v(u(c))+2208)) = ab
	*J(p.Add(a, base.MemoryEA(m, v(u(c+3336)), 0, 8))) = ai
	f = ab
	goto a
}
func Fn64772(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var V, b, c, W, X, Y, d, Z, aa, ab, ac, h, ad, E, ae, F i
	var af, ag, ah, l, ai, G, aj, H, ak, al, e, am, an, o, K, ao i
	var q, L, f, N, r, ap, aq, ar, O, g, as, s, t, at, au, w i
	var P, n, Q, x, R, y, av, z, A, aw, C, D, ax, ay, az, T i
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP i
	var aQ, aR, aS, aT, aU, aV, aW, aX, U, aY, aZ, a0, a1, a2, a3, a4 i
	var a5, a6 i
	var a7, a8, a9, ba j
	_, _, _, _, _, _, _, _, _ = ad, ai, ak, aA, aH, aO, aT, a3, a5
	V = m.G0
	b = V - 192
	m.G0 = b
	c = Fn15420(m, b+48)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = Fn9782(m, b+36, X, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto d
	}
	aa = Fn9639(m, c, 1540926, 22)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	ad = base.B2i32(h < 0)
	if h < 0 {
		goto i
	}
	E = l1
j:
	ae = *I(p.Add(a, v(u(l1))+4))
	if h < 0 {
		goto k
	}
	F = h
l:
	af = Fn9639(m, aa, E, F)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	ai = base.B2i32(l < 0)
	if l < 0 {
		goto m
	}
	G = d
n:
	aj = *I(p.Add(a, v(u(d))+4))
	if l < 0 {
		goto o
	}
	H = l
p:
	ak = Fn9639(m, af, G, H)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	e = Fn9626(m, b+20)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	o = 0
	K = Fn64572(m, an, 65536, o, o)
	a = m.M
	if K == o {
		goto q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = 3
q:
	ao = *I(p.Add(a, u(e)))
	q = 0
	L = Fn64572(m, ao, 2, q, q)
	a = m.M
	if L == q {
		goto r
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = 13966
r:
	f = 58
s:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[60]))), 0, 1))))
	if N == 47 {
		goto e
	}
	if N == 92 {
		goto e
	}
	f = f + -1
	goto s
a:
	return
t:
	aQ = i(*S(p.Add(a, v(u(b))+19)))
	if -1 < aQ {
		goto u
	}
	aR = *I(p.Add(a, v(u(b))+8))
	aS = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, aR, aS&2147483647)
	a = m.M
u:
	aT = Fn9629(m, e)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < aV {
		goto v
	}
	aW = *I(p.Add(a, u(d)))
	aX = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, aW, aX&2147483647)
	a = m.M
v:
	U = *I(p.Add(a, base.MemoryEA(m, 0, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = U
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(U+-12)), 0, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, 12, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+aY)), 0, 4))) = aZ
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 9686584
	a0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 47, 1))))
	if -1 < a0 {
		goto w
	}
	a1 = *I(p.Add(a, v(u(c))+36))
	a2 = *I(p.Add(a, v(u(c))+44))
	Fn9018(m, a1, a2&2147483647)
	a = m.M
w:
	*I(p.Add(a, v(u(c))+4)) = 9686480
	a3 = Fn8423(m, c+8)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = Fn8075(m, c+56)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	m.G0 = b + 192
	return
d:
	aN = i(m.ExcTag)
	ba = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aO = Fn15421(m, c)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	{
		m.ExcTag = u(aN)
		m.ExcVals[0] = v(ba)
		m.ExcPending = 1
	}
	goto a
b:
	aJ = i(m.ExcTag)
	a9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aK = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < aK {
		goto x
	}
	aL = *I(p.Add(a, u(d)))
	aM = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, aL, aM&2147483647)
	a = m.M
x:
	{
		m.ExcTag = u(aJ)
		m.ExcVals[0] = v(a9)
		m.ExcPending = 1
	}
	goto d
i:
	E = ac
	goto j
k:
	F = ae
	goto l
m:
	G = ah
	goto n
o:
	H = aj
	goto p
e:
	r = 0
	if j(1)<<(uint(base.I64_extend_i32_u(f+-3))%64)&70368748896256 == 0 {
		g = r
		goto c
	}
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[61]))), 0, 1))))
	if ap != 112 {
		g = r
		goto c
	}
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[62]))), 0, 1))))
	if aq != 108 {
		g = r
		goto c
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[63]))), 0, 1))))
	if ar == 95 {
		goto y
	}
	O = 0
z:
	g = O
c:
	if g == 0 {
		goto f
	}
	as = *I(p.Add(a, u(e)))
	s = 0
	t = Fn64572(m, as, 512, s, s)
	a = m.M
	if t == s {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = g
	at = Fn9478(m, g)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = at
f:
	au = *I(p.Add(a, u(e)))
	w = 0
	P = Fn64572(m, au, 128, w, w)
	a = m.M
	if P == w {
		goto A
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = 53
A:
	n = 54
B:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[63]))), 0, 1))))
	if Q == 47 {
		goto g
	}
	if Q == 92 {
		goto g
	}
	x = -1
	R = n + x
	if R != x {
		n = R
		goto B
	}
	y = x
C:
	av = *I(p.Add(a, u(e)))
	z = 0
	A = Fn64572(m, av, 64, z, z)
	a = m.M
	if A == z {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = 53 - y
	*I(p.Add(a, u(A))) = y + 516555
D:
	aw = *I(p.Add(a, u(e)))
	C = 0
	D = Fn64572(m, aw, 256, C, C)
	a = m.M
	if D == C {
		goto E
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4))) = 20
	*I(p.Add(a, u(D))) = 210819
E:
	Fn15195(m, b+8, c+4, b+191)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto h
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if az < 0 {
		goto F
	}
	T = b + 8
G:
	*I(p.Add(a, u(b))) = T
	aA = Fn9627(m, e, 13966, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto H
	}
	goto t
y:
	O = 305676
	goto z
h:
	aG = i(m.ExcTag)
	a8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aH = Fn9629(m, e)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(a8)
		m.ExcPending = 1
	}
	goto b
g:
	y = n
	goto C
F:
	T = ay
	goto G
H:
	aC = i(m.ExcTag)
	a7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if -1 < aD {
		goto I
	}
	aE = *I(p.Add(a, v(u(b))+8))
	aF = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, aE, aF&2147483647)
	a = m.M
I:
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(a7)
		m.ExcPending = 1
	}
	goto h
}
func Fn65353(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.M
	var aH, d, y, z, ai, J, aI, K, b, c, f, aJ, aK, L, aL, e i
	var w, aM, aN, N, aO, aj, aP, aQ, aR, ak, aS, al, aT, aU, aV, am i
	var aW, aX, aY, aZ, an, a0, ao, a1, a2, a3, ap, a4, a5, aq, ar, O i
	var a6, a7, a8, as, a9, ba, x, o, bb, bc, P, q, Q, R, bd, S i
	var T, U, at, au, V, be, A, W, bf, X, Y, bg, Z, aa, ab, av i
	var aw, ac, bh, C, ad, bi, bj, ax, n, bk, bl, bm, ay, bn, az, bo i
	var bp, bq, aA, br, aB, r, s, j, k, t, bs, bt, aC, bu, aD, bv i
	var bw, bx, aE, by, ae, D, E, af, aF, g, h, aG, ag, ah, bz, l i
	var bA, bB, bC, bD, bE, bF, bG, bH, F, bI, G i
	_, _, _ = be, bh, bI
	aH = m.G0
	d = aH - 16
	m.G0 = d
	y = l8 + l6
	z = l7 + l6
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	if u(l6) < u(ai) {
		g = l8
		h = l7
		goto b
	}
	J = l1 + l2
	aI = base.I32_div_u_s(l6, ai)
	K = l1
	b = l8
	c = l7
	f = aI
k:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 32, 4)))
	L = m.T0[aK].(func(*base.Module, i, i, i, i) i)(m, l0, d+12, K, J)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if 0 < L {
		goto l
	}
	if L == 0 {
		goto h
	}
	g = b
	h = c
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l9)), 0, 4))) = h - l7
	*I(p.Add(a, base.MemoryEA(m, v(u(l10)), 0, 4))) = g - l8
	ag = g
	ah = h
m:
	bz = *I(p.Add(a, v(u(l0))+84))
	l = base.I32_rem_u_s(l6, bz)
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 72, 4)))
	m.T0[bC].(func(*base.Module, i, i, i, i))(m, l0, ah, z-(ah+l), bA)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *I(p.Add(a, v(u(l0))+100))
	bF = *I(p.Add(a, v(u(l0))+108))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 72, 4)))
	m.T0[bG].(func(*base.Module, i, i, i, i))(m, l0, ag, y-(ag+l), bE)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	F = 0
	if l == F {
		G = F
		goto e
	}
	bI = base.B2i32(l == 0)
	if l == 0 {
		goto n
	}
	base.MemoryFill(m, z-l, i(0), l)
n:
	if l == 0 {
		G = F
		goto e
	}
	base.MemoryFill(m, y-l, i(0), l)
	G = F
e:
	m.G0 = d + 16
	return G
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4))) = l6
	ag = b
	ah = c
	goto m
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l10)), 0, 4))) = l6
	aG = l9
	goto i
o:
	g = D
	h = E
	goto b
g:
	aF = af + -1
	if aF != 0 {
		K = ae
		b = D
		c = E
		f = aF
		goto k
	}
	goto o
p:
	if w != l4 {
		goto q
	}
	aX = *I(p.Add(a, v(u(l0))+96))
	aY = *I(p.Add(a, v(u(l0))+108))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 36, 4)))
	an = m.T0[aZ].(func(*base.Module, i, i, i, i) i)(m, l0, aX, c, z)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if an < 1 {
		g = b
		h = c
		goto b
	}
	ao = c + an
	a1 = *I(p.Add(a, v(u(l0))+100))
	a2 = *I(p.Add(a, v(u(l0))+108))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 36, 4)))
	ap = m.T0[a3].(func(*base.Module, i, i, i, i) i)(m, l0, a1, b, y)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if ap < 1 {
		g = b
		h = ao
		goto b
	}
	ae = e
	D = b + ap
	E = ao
	af = f
	goto g
j:
	aP = *I(p.Add(a, v(u(d))+12))
	aQ = *I(p.Add(a, v(u(l0))+108))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 36, 4)))
	ak = m.T0[aR].(func(*base.Module, i, i, i, i) i)(m, l0, aP, c, z)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if ak < 1 {
		g = b
		h = c
		goto b
	}
	al = c + ak
	aT = *I(p.Add(a, v(u(d))+12))
	aU = *I(p.Add(a, v(u(l0))+108))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 36, 4)))
	am = m.T0[aV].(func(*base.Module, i, i, i, i) i)(m, l0, aT, b, y)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if am < 1 {
		g = b
		h = al
		goto b
	}
	ae = aj
	D = b + am
	E = al
	af = f
	goto g
r:
	aj = e + N
	goto j
h:
	G = 1
	goto e
l:
	e = K + L
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if w != l3 {
		goto p
	}
	aM = *I(p.Add(a, v(u(l0))+108))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 32, 4)))
	N = m.T0[aN].(func(*base.Module, i, i, i, i) i)(m, l0, d+12, e, J)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if 0 < N {
		goto r
	}
	if N != 0 {
		aj = e
		goto j
	}
	goto h
a:
	return 0
q:
	if w != l5 {
		goto s
	}
	a5 = *I(p.Add(a, v(u(l0))+12))
	if a5&16 != 0 {
		goto t
	}
	aq = l6
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(l9)), 0, 4))) = aq
	aG = l10
	goto i
s:
	ar = *I(p.Add(a, v(u(l0))+52))
	if ar == 0 {
		r = e
		s = w
		j = b
		k = c
		t = f
		goto c
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 32, 4)))
	if O == 0 {
		r = e
		s = w
		j = b
		k = c
		t = f
		goto c
	}
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(O+w&4095)), 0, 1))))
	if a6&1 == 0 {
		r = e
		s = w
		j = b
		k = c
		t = f
		goto c
	}
	a7 = *I(p.Add(a, v(u(l0))+108))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 32, 4)))
	as = m.T0[a8].(func(*base.Module, i, i, i, i) i)(m, l0, d+8, e, J)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if 0 < as {
		goto v
	}
	ba = *I(p.Add(a, v(u(d))+12))
	r = e
	s = ba
	j = b
	k = c
	t = f
c:
	bs = *I(p.Add(a, v(u(l0))+108))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 36, 4)))
	aC = m.T0[bt].(func(*base.Module, i, i, i, i) i)(m, l0, s, k, z)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if aC < 1 {
		g = j
		h = k
		goto b
	}
	aD = k + aC
	bv = *I(p.Add(a, v(u(d))+12))
	bw = *I(p.Add(a, v(u(l0))+108))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 36, 4)))
	aE = m.T0[bx].(func(*base.Module, i, i, i, i) i)(m, l0, bv, j, y)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if aE <= 0 {
		g = j
		h = aD
		goto b
	}
	ae = r
	D = j + aE
	E = aD
	af = t
	goto g
t:
	aq = c - l7
	goto u
v:
	x = *I(p.Add(a, v(u(d))+8))
	if x == l4 {
		goto f
	}
	if x == l5 {
		goto f
	}
	o = *I(p.Add(a, v(u(d))+12))
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(O+x&4095)), 0, 1))))
	if bb&2 == 0 {
		r = e
		s = o
		j = b
		k = c
		t = f
		goto c
	}
	bc = *I(p.Add(a, v(u(l0))+52))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 28, 4)))
	q = 0
	if P == q {
		n = q
		goto d
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	if Q == R {
		n = q
		goto d
	}
	bd = base.I32_div_s(R-Q, i(84))
	S = bd
	T = Q
w:
	U = i(u(S) >> 1)
	at = 84
	au = T + U*at
	V = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	be = base.B2i32(u(V) < u(o))
	if u(V) < u(o) {
		goto x
	}
	A = T
y:
	if u(V) < u(o) {
		goto z
	}
	W = U
A:
	if W != 0 {
		S = W
		T = A
		goto w
	}
	if A == R {
		n = q
		goto d
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if bf != o {
		n = q
		goto d
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	if X == Y {
		n = q
		goto d
	}
	bg = base.I32_div_s(Y-X, i(84))
	Z = X
	aa = bg
B:
	ab = i(u(aa) >> 1)
	av = 84
	aw = Z + ab*av
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	bh = base.B2i32(u(ac) < u(x))
	if u(ac) < u(x) {
		goto C
	}
	C = Z
D:
	if u(ac) < u(x) {
		goto E
	}
	ad = ab
F:
	if ad != 0 {
		Z = C
		aa = ad
		goto B
	}
	if C == Y {
		n = q
		goto d
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if bi != x {
		n = q
		goto d
	}
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 78, 1))))
	if bj != 0 {
		goto G
	}
	ax = 0
H:
	n = ax
d:
	if n == 0 {
		r = e
		s = o
		j = b
		k = c
		t = f
		goto c
	}
	bk = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 2))))
	if bk == 0 {
		r = e
		s = o
		j = b
		k = c
		t = f
		goto c
	}
	if f == 1 {
		goto f
	}
	bl = *I(p.Add(a, v(u(l0))+108))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 36, 4)))
	ay = m.T0[bm].(func(*base.Module, i, i, i, i) i)(m, l0, o, c, z)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if ay < 1 {
		g = b
		h = c
		goto b
	}
	az = c + ay
	bo = *I(p.Add(a, v(u(d))+12))
	bp = *I(p.Add(a, v(u(l0))+108))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 36, 4)))
	aA = m.T0[bq].(func(*base.Module, i, i, i, i) i)(m, l0, bo, b, y)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if aA < 1 {
		g = b
		h = az
		goto b
	}
	aB = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(d))+12)) = aB
	r = e + as
	s = aB
	j = b + aA
	k = az
	t = f + -1
	goto c
x:
	A = au + at
	goto y
z:
	W = S + (U ^ -1)
	goto A
C:
	C = aw + av
	goto D
E:
	ad = aa + (ab ^ -1)
	goto F
G:
	ax = C + 28
	goto H
}
func Fn65757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var bb, c, af, F, bc, bd, be, bf, bg, G, ag, ah, d, bh, ai, t i
	var bi, bj, bk, f, b, bl, H, K, aj, ak, bm, al, bn, am, an, ao i
	var ap, L, aq, n, o, h, ar, as, N, at, O, P, au, Q, av, aw i
	var ax, R, ay, bo, az, aA, aB, S, e, j, k, T, aC, aD, U, V i
	var aE, aF, bp, bq, aG, aH, aI, aJ, q, br, aK, aL, W, w, aM, X i
	var Y, x, aN, aO, y, aP, aQ, bs, bt, aR, aS, aT, aU, Z, aa, aV i
	var aW, bu, bv, aX, aY, aZ, ab, z, a0, ac, r, A, a1, g, C, D i
	var s, a2, a3, l, a4, bw, ad, bx, by, bz, bA, a5, a6, a7, a8, a9 i
	var E, ba, ae i
	_ = br
	bb = m.G0
	c = bb - 32
	m.G0 = c
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 64, 4)))
	switch bd + -1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	if af == 1 {
		goto m
	}
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 255
	be = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1028, 4)))
	base.MemoryCopy(m, l2, l1, i(1032))
	G = be
	ag = l1 + 1028
n:
	ah = 0
	d = bc - F
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	if bh == 2 {
		goto o
	}
	ai = 63
p:
	if u(d) <= u(ai) {
		s = ah
		goto a
	}
	t = c + 8
	if l5&3 == 0 {
		goto q
	}
	f = -1
d:
	if 4294967176 < u(f) {
		ab = f
		goto e
	}
	if f != d {
		goto r
	}
	s = 1
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 132, 4))) = 0
s:
	a2 = *I(p.Add(a, v(u(l0))+4))
	a3 = *I(p.Add(a, u(l0)))
	if a2 != a3 {
		goto t
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 4572, 8))) = 0
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4580, 4))) = l
	a5 = l
	a6 = l
	a7 = l
	a8 = l
	a9 = l
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 288, 4))) = a9
	*I(p.Add(a, v(u(l4))+144)) = a7
	*I(p.Add(a, v(u(l4))+140)) = a6
	*I(p.Add(a, v(u(l4))+136)) = a8
	E = a5
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 284, 4))) = E
	if u(E) < 4294967177 {
		goto w
	}
	ba = E
x:
	ae = ba
f:
	m.G0 = c + 32
	return ae
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 1028, 4))) = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 132, 4))) = g
	if 4294967176 < u(g) {
		ae = g
		goto f
	}
	goto s
b:
	base.MemoryCopy(m, l2, l1, i(1032))
	s = D
	goto a
m:
	bf = *I(p.Add(a, v(u(l3))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 255
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1028, 4)))
	base.MemoryCopy(m, l2, l1, i(1032))
	if bf == 0 {
		goto z
	}
	s = 0
	goto a
l:
	D = 0
	goto b
z:
	G = bg
	ag = l1 + 1028
	goto n
o:
	ai = 6
	goto p
c:
	if u(g+C) < u(d) {
		goto y
	}
	D = 0
	goto b
g:
	if u(d) <= u(ac) {
		g = r
		C = A
		goto c
	}
	a1 = 3
	if u(d) <= u(r+12) {
		D = a1
		goto b
	}
	if u(ac) <= u(r+A) {
		D = a1
		goto b
	}
	g = r
	C = A
	goto c
A:
	z = 0
	a0 = Fn65786(m, l4+4, 128, l2, b, x, o, n)
	a = m.M
	if L == z {
		g = a0
		C = z
		goto c
	}
	ac = z
	r = a0
	A = z
	goto g
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 132, 4))) = ab
	ae = ab
	goto f
q:
	if !(4096 <= u(l6)) {
		f = -66
		goto d
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if !(254 < u(bi)) {
		bj = Fn65810(m, l5, t, F, d, 1, l5)
		a = m.M
		f = bj
		goto d
	}
	*I(p.Add(a, u(t))) = 255
	bk = Fn65809(m, l5, t, F, d, l5, l6)
	a = m.M
	f = bk
	goto d
r:
	if u(f) <= u(i(u(d)>>7)+4) {
		s = ah
		goto a
	}
	b = *I(p.Add(a, v(u(c))+8))
	if G != 1 {
		L = G
		goto B
	}
	bl = i(*B(p.Add(a, v(u(l1))+1)))
	if u(bl) < u(b) {
		ap = 0
		goto C
	}
	H = l1 + 4
	K = l5
	aj = 0
	ak = b + 1
D:
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	al = 0
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	am = aj | base.B2i32(bm != al)&base.B2i32(bn == al)
	an = 4
	ao = ak + -1
	if ao != 0 {
		H = H + an
		K = K + an
		aj = am
		ak = ao
		goto D
	}
	ap = base.B2i32(am == 0)
C:
	L = ap
B:
	if 7 < u(af) {
		goto E
	}
	aq = 0
F:
	n = l6 + -1024
	o = l5 + 1024
	base.MemoryFill(m, l2, i(0), i(1028))
	h = 11
	if aq&2 != 0 {
		goto G
	}
	ar = 32 - base.I32_clz(d)
	as = 33 - base.I32_clz(b)
	if u(ar) < u(as) {
		goto H
	}
	N = as
I:
	at = 30 - base.I32_clz(d+-1)
	if u(at) < u(h) {
		goto J
	}
	O = h
K:
	if u(O) < u(N) {
		goto L
	}
	P = O
M:
	au = 5
	if u(au) < u(P) {
		goto N
	}
	Q = au
O:
	av = 12
	if u(Q) < u(av) {
		goto P
	}
	aw = av
Q:
	Y = aw
h:
	x = Fn65788(m, l2, l5, b, Y, o, n)
	a = m.M
	if 4294967176 < u(x) {
		ab = x
		goto e
	}
	aN = 0
	if b < aN {
		goto A
	}
	aO = 0
	y = aN
	aP = -1
R:
	aQ = 4
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+y+aQ)), 0, 1))))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(l5+y)), 0, 4)))
	aR = bs*bt + aO
	aS = aP + 1
	if b != aS {
		aO = aR
		y = y + aQ
		aP = aS
		goto R
	}
	aT = i(u(aR) >> 3)
	aU = Fn65786(m, l4+4, 128, l2, b, x, o, n)
	a = m.M
	if L == 0 {
		g = aU
		C = aT
		goto c
	}
	Z = l5
	aa = l1 + 4
	aV = b + 1
	aW = 0
S:
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	aX = bu*bv + aW
	aY = 4
	aZ = aV + -1
	if aZ != 0 {
		Z = Z + aY
		aa = aa + aY
		aV = aZ
		aW = aX
		goto S
	}
	ac = i(u(aX) >> 3)
	r = aU
	A = aT
	goto g
E:
	aq = 2
	goto F
G:
	if b != -1 {
		goto T
	}
	aB = 0
U:
	S = 32 - base.I32_clz(aB)
	if u(S) <= u(h) {
		goto V
	}
	Y = h
	goto h
H:
	N = ar
	goto I
J:
	O = at
	goto K
L:
	P = N
	goto M
N:
	Q = P
	goto O
P:
	aw = Q
	goto Q
T:
	ax = 0
	R = l5
	ay = b + 1
W:
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	az = ax + base.B2i32(bo != 0)
	aA = ay + -1
	if aA != 0 {
		ax = az
		R = R + 4
		ay = aA
		goto W
	}
	aB = az
	goto U
V:
	e = -2
	j = S
	k = h
X:
	T = Fn65788(m, l2, l5, b, j, o, n)
	a = m.M
	if 4294967176 < u(T) {
		W = e
		w = k
		goto i
	}
	if u(j) <= u(S) {
		goto Y
	}
	if u(T) < u(j) {
		X = k
		goto j
	}
Y:
	aC = Fn65786(m, l5+1772, l6+-1772, l2, b, T, o, n)
	a = m.M
	if 4294967176 < u(aC) {
		W = e
		w = k
		goto i
	}
	aD = 0
	if b < aD {
		aJ = aD
		goto Z
	}
	U = l5
	V = l2 + 4
	aE = 0
	aF = b + 1
aa:
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	aG = bp*bq + aE
	aH = 4
	aI = aF + -1
	if aI != 0 {
		U = U + aH
		V = V + aH
		aE = aG
		aF = aI
		goto aa
	}
	aJ = i(u(aG) >> 3)
Z:
	q = aJ + aC
	if u(e+1) < u(q) {
		X = k
		goto j
	}
	br = base.B2i32(u(q) < u(e))
	if u(q) < u(e) {
		goto ab
	}
	aK = k
ac:
	if u(q) < u(e) {
		goto ad
	}
	aL = e
ae:
	W = aL
	w = aK
i:
	aM = j + 1
	if u(aM) <= u(h) {
		e = W
		j = aM
		k = w
		goto X
	}
	X = w
j:
	Y = X
	goto h
ab:
	aK = j
	goto ac
ad:
	aL = q
	goto ae
t:
	a4 = 1032
	bw = *I(p.Add(a, v(u(l3))+28))
	Fn65758(m, c+8, l0, (a2-a3)>>3, l1+a4, l2+a4, l4+148, l4+281, bw, l5, l5+212, l6+-212)
	a = m.M
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	if 4294967176 < u(ad) {
		E = ad
		goto v
	}
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	by = *I(p.Add(a, v(u(c))+16))
	bz = *I(p.Add(a, v(u(c))+12))
	bA = *I(p.Add(a, v(u(c))+8))
	a5 = ad
	a6 = bz
	a7 = by
	a8 = bA
	a9 = bx
	goto u
w:
	ba = 0
	goto x
}
func Fn65765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var bB, d, an, bC, ao, N, ap, bD, bE, aq, ar, as, at, au, av, aw i
	var t, ax, O, bF, ay, P, w, Q, az, bG, aA, bH, aB, bI, bJ, R i
	var aC, aD, A, aE, S, aF, bK, bL, aG, aH, aI, bM, aJ, T, aK, bN i
	var bO, aL, aM, aN, bP, aO, aP, aQ, U, bQ, bR, aR, bS, bT, bU, l i
	var bV, bW, aS, bX, n, V, aT, aU, aV, W, C, aW, aX, aY, aZ, a0 i
	var x, o, bY, bZ, a1, X, q, b0, b1, a2, Y, a3, Z, a4, D, b2 i
	var a5, a6, aa, a7, r, b3, E, b4, c, a8, ab, ac, a9, b5, ad, b6 i
	var b7, b8, ba, bb, b9, bc, ca, cb, cc, cd, e, y, bd, ae, af, F i
	var s, be, bf, bg, bh, z, bi, bj, ce, bk, G, f, bl, cf, cg, ag i
	var bm, ah, ch, bn, bo, ai, aj, bp, bq, br, bs, bt, bu, bv, ak, bw i
	var al, K, ci, cj, bx, ck, cl, cm, cn, by, co, cp, bz, cq, L, bA i
	var cr, am, g i
	var cs, ct, cu, cv, cw, cx, cy, cz j
	bB = m.G0
	d = bB - 16
	m.G0 = d
	an = 8
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(l2+an)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+an)), 0, 4))) = bC
	cs = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = cs
	if l9 == 0 {
		goto b
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	N = *I(p.Add(a, u(l1)))
	ap = (ao - N) >> 3
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	if bD != 1 {
		aq = ap
		goto o
	}
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	aq = bE
o:
	if ao == N {
		goto b
	}
	ar = 8
	as = l3 + ar
	at = 4
	au = l3 + at
	av = l2 + ar
	aw = l2 + at
	t = N
	ax = ap
	O = aq
p:
	bF = i(*H(p.Add(a, base.MemoryEA(m, v(u(t+4)), 0, 2))))
	ay = 0
	P = base.B2i32(bF == ay) & base.B2i32(O != ay)
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	Q = w + -1
	if 2 < u(Q) {
		A = w
		goto q
	}
	az = Q + P
	if az != 3 {
		goto r
	}
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	aA = -1
	bH = *I(p.Add(a, u(l2)))
	R = bG + aA
	aC = bH + aA
s:
	if aC == R {
		aE = w
		goto c
	}
	aD = R + 3
	*I(p.Add(a, u(t))) = aD
	A = aD
q:
	if u(A) < 4 {
		aE = A
		goto c
	}
	ct = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 8))) = ct
	aJ = A + -3
t:
	*I(p.Add(a, u(l2))) = aJ
u:
	if u(w) < 4 {
		goto v
	}
	cu = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 8))) = cu
	aO = w + -3
w:
	*I(p.Add(a, u(l3))) = aO
x:
	aP = -1
	aQ = ax + aP
	if aQ != 0 {
		t = t + 8
		ax = aQ
		O = O + aP
		goto p
	}
b:
	U = -70
	if u(l5) < 3 {
		g = U
		goto a
	}
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2152, 4)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2156, 4)))
	aR = l4 + 3
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2384, 4)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2388, 4)))
	bU = *I(p.Add(a, v(u(l0))+8))
	l = Fn65769(m, l1, bQ, bR, l0+192, aR, l5+-3, l7, bS, bT, bU)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto y
	}
	if u(l) <= 4294967176 {
		goto z
	}
	g = l
a:
	m.G0 = d + 16
	return g
c:
	S = aE - (P ^ 1)
	switch S {
	case 0:
		goto u
	default:
	case 3:
		goto A
	}
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(l2+S<<2)), 0, 4)))
	bL = *I(p.Add(a, u(l2)))
	aG = bK
	aH = bL
B:
	if S == 1 {
		goto C
	}
	aI = aw
D:
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4))) = aH
	*I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4))) = bM
	aJ = aG
	goto t
r:
	aB = az << 2
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(l3+aB)), 0, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(l2+aB)), 0, 4)))
	R = bI
	aC = bJ
	goto s
A:
	aF = *I(p.Add(a, u(l2)))
	aG = aF + -1
	aH = aF
	goto B
C:
	aI = av
	goto D
v:
	T = Q + P
	switch T {
	case 0:
		goto x
	default:
	case 3:
		goto E
	}
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(l3+T<<2)), 0, 4)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	aL = bN
	aM = bO
F:
	if T == 1 {
		goto G
	}
	aN = au
H:
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4))) = aM
	*I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4))) = bP
	aO = aL
	goto w
E:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	aL = aK + -1
	aM = aK
	goto F
G:
	aN = as
	goto H
z:
	if 24 < u(l) {
		r = l
		goto d
	}
	bW = *I(p.Add(a, v(u(l0))+756))
	if bW != 0 {
		r = l
		goto d
	}
	aS = 1
	if l7 == aS {
		goto e
	}
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 1))))
	n = l7 & 15
	if n == 0 {
		goto I
	}
	V = l6 + n
	aT = l6 + 1
	if u(n) < 5 {
		x = l6
		o = aT
		goto f
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 1, 4)))
	if aU != aV {
		goto J
	}
	W = 0
K:
	C = l6 + W
	aW = C + 5
	if u(V+-3) <= u(aW) {
		goto L
	}
	aX = 4
	aY = W + aX
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(C+aX)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4)))
	if aZ == a0 {
		W = aY
		goto K
	}
	Y = i(u(base.I32_ctz(a0^aZ))>>3) + aY
g:
	if Y != n+-1 {
		aa = 0
		goto h
	}
I:
	if u(l7) < 16 {
		goto e
	}
	a3 = n
	Z = l6 + n
M:
	a4 = 0
	D = a4
N:
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(Z+D)), 0, 4)))
	if b2 != bX*16843009 {
		aa = a4
		goto h
	}
	if base.B2i32(11 < u(D)) == 0 {
		D = D + 4
		goto N
	}
	a5 = 16
	a6 = a3 + a5
	if a6 != l7 {
		a3 = a6
		Z = Z + a5
		goto M
	}
e:
	aa = 1
h:
	if aa != 0 {
		goto O
	}
	a7 = l
P:
	r = a7
d:
	b3 = *I(p.Add(a, v(u(l0))+740))
	if b3 == 0 {
		goto Q
	}
	E = l0 + 740
	b4 = m.G0
	c = b4 - 16
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	ab = *I(p.Add(a, u(l1)))
	ac = (a8 - ab) >> 3
	a9 = ac + 1
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	ad = *I(p.Add(a, v(u(E))+8))
	if u(b5-ad) < u(a9) {
		al = -70
		goto R
	}
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	b8 = *I(p.Add(a, v(u(E))+4))
	ba = b8 + ad<<4
	bb = 8
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(d+bb)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+bb)), 0, 4))) = b9
	cv = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = cv
	bc = 0
	if a8 == ab {
		bv = bc
		goto S
	}
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	cc = *I(p.Add(a, v(u(c))+4))
	cd = *I(p.Add(a, u(c)))
	e = ba
	y = ab
	bd = 0
	ae = ca
	af = cb
	F = cc
	s = cd
	be = ac
T:
	bf = e + 12
	*I(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 4))) = 0
	bg = 4
	bh = e + bg
	z = i(*H(p.Add(a, base.MemoryEA(m, v(u(y+bg)), 0, 2))))
	*I(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 4))) = z
	bi = e + 8
	bj = i(*H(p.Add(a, base.MemoryEA(m, v(u(y+6)), 0, 2))))
	*I(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 4))) = bj + 3
	if ae != 0 {
		goto i
	}
	ce = *I(p.Add(a, v(u(l1))+36))
	switch ce + -1 {
	case 0:
		goto U
	case 1:
		goto V
	default:
		G = z
	}
j:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	bl = f + -1
	if 2 < u(bl) {
		goto W
	}
	*I(p.Add(a, u(bf))) = f
	if G == 0 {
		goto X
	}
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(c+bl<<2)), 0, 4)))
	ag = cf
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = ag
Y:
	ah = f - base.B2i32(z != 0)
	switch ah {
	case 0:
		bp = af
		bq = F
		br = s
		goto Z
	default:
	case 3:
		goto aa
	}
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(c+ah<<2)), 0, 4)))
	bn = ch
ab:
	if ah == 1 {
		goto ac
	}
	bo = F
ad:
	ai = bo
	aj = bn
ae:
	*I(p.Add(a, v(u(c))+4)) = s
	*I(p.Add(a, v(u(c))+8)) = ai
	*I(p.Add(a, u(c))) = aj
	bp = ai
	bq = s
	br = aj
Z:
	bs = -1
	bt = G + bd
	bu = be + bs
	if bu != 0 {
		e = e + 16
		y = y + 8
		bd = bt
		ae = ae + bs
		af = bp
		F = bq
		s = br
		be = bu
		goto T
	}
	bv = bt
S:
	*I(p.Add(a, v(u(E))+8)) = a9 + ad
	ak = ba + ac<<4
	bw = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 8, 4))) = bw
	*I(p.Add(a, v(u(ak))+4)) = b7 - (bv + b6)
	*I(p.Add(a, u(ak))) = bw
	al = bc
R:
	if 4294967176 < u(al) {
		g = al
		goto a
	}
	cw = *J(p.Add(a, v(u(l0))+2152))
	*J(p.Add(a, v(u(l0))+2152)) = base.I64_rotl(cw, j(32))
	g = 0
	goto a
y:
	return 0
J:
	Y = i(u(base.I32_ctz(aV^aU)) >> 3)
	goto g
f:
	if u(V+-1) <= u(o) {
		X = x
		q = o
		goto l
	}
	bY = i(*H(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 2))))
	bZ = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))))
	if bY != bZ {
		X = x
		q = o
		goto l
	}
	a1 = 2
	X = x + a1
	q = o + a1
l:
	if u(V) <= u(q) {
		a2 = q
		goto af
	}
	b0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	b1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	a2 = q + base.B2i32(b0 == b1)
af:
	Y = a2 - aT
	goto g
L:
	x = C + 4
	o = C + 5
	goto f
O:
	a7 = aS
	goto P
Q:
	switch r {
	case 0:
		goto ag
	case 1:
		goto ah
	default:
	}
	cz = *J(p.Add(a, v(u(l0))+2152))
	*J(p.Add(a, v(u(l0))+2152)) = base.I64_rotl(cz, j(32))
	cp = i(u(r) >> 13)
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 2, 1))) = b(cp)
	bz = 3
	cq = r<<(uint(bz)%32) | l8 | 4
	*H(p.Add(a, u(l4))) = h(cq)
	L = r + bz
m:
	bA = *I(p.Add(a, v(u(l0))+2152))
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 4572, 4)))
	if cr != 2 {
		am = L
		goto n
	}
	*I(p.Add(a, v(u(bA))+v(k[64]))) = 1
	am = L
n:
	g = am
	goto a
i:
	G = z
	goto j
V:
	*I(p.Add(a, u(bi))) = bj + 65539
	goto i
U:
	bk = z | 65536
	*I(p.Add(a, u(bh))) = bk
	G = bk
	goto j
W:
	bm = f + -3
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = bm
	if u(f) <= 3 {
		goto Y
	}
	ai = F
	aj = bm
	goto ae
X:
	if f == 3 {
		ag = s + -1
		goto k
	}
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(c+f<<2)), 0, 4)))
	ag = cg
	goto k
aa:
	bn = s + -1
	goto ab
ac:
	bo = af
	goto ad
ah:
	if l5 == 3 {
		g = U
		goto a
	}
	cl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 3, 1))) = b(cl)
	cm = i(u(l7) >> 13)
	*B(p.Add(a, v(u(l4))+2)) = b(cm)
	cn = l8 | l7<<3 | 2
	*H(p.Add(a, u(l4))) = h(cn)
	by = 8
	co = *I(p.Add(a, base.MemoryEA(m, v(u(d+by)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2+by)), 0, 4))) = co
	cy = *J(p.Add(a, u(d)))
	*J(p.Add(a, u(l2))) = cy
	L = 4
	goto m
ag:
	K = l7 + 3
	if u(l5) < u(K) {
		g = U
		goto a
	}
	ci = i(u(l7) >> 13)
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 2, 1))) = b(ci)
	cj = l8 | l7<<3
	*H(p.Add(a, u(l4))) = h(cj)
	if l7 == 0 {
		goto ai
	}
	base.MemoryCopy(m, aR, l6, l7)
ai:
	if 4294967176 < u(K) {
		am = K
		goto n
	}
	cx = *J(p.Add(a, u(d)))
	*J(p.Add(a, u(l2))) = cx
	bx = 8
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(d+bx)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2+bx)), 0, 4))) = ck
	L = K
	goto m
}
func Fn66171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int64) int32 {
	a := m.M
	var a2, b, z, a3, a4, a5, l, X, Y, a6, c, Z, a7, aa, n, ab i
	var a8, a9, ba, bb, ac, bc, bd, g, ad, ae, af, ag, o, A, ah, ai i
	var C, aj, ak, al, q, be, am, an, D, E, ao, bf, ap, aq, F, bg i
	var bh, bi, bj, h, ar, bk, bl, bm, bn, G, bo, as, at, bp, d, bq i
	var br, bs, r, bt, s, bu, au, bv, av, bw, bx, aw, ax, by, bz, ay i
	var K, az, L, t, aA, N, aB, aC, aD, aE, aF, aG, O, P, Q, aH i
	var k, bA, e, bB, bC, w, bD, aI, bE, aJ, bF, bG, aK, aL, bH, bI i
	var R, aM, aN, aO, aP, x, aQ, T, aR, aS, aT, aU, aV, aW, aX, V i
	var bJ, y, aY, aZ, bK, W, a0, a1, bL, f i
	var bM, bN, bO, bP j
	_, _, _, _, _ = a9, be, bl, bu, bD
	a2 = m.G0
	b = a2 - 48
	m.G0 = b
	z = base.I32_wrap_i64(l3)
	if z&7 == 2 {
		goto j
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 32, 4)))
	a4 = m.T0[a3].(func(*base.Module, i, i, i, j, i, j) i)(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	f = a4
b:
	m.G0 = b + 48
	return f
j:
	l = l4 + base.I32_wrap_i64(j(v(l3)>>32))
	X = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 10, 2))))
	if X&448 == 256 {
		goto k
	}
	y = l1
d:
	aY = i(*H(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 2))))
	if aY == 0 {
		f = y
		goto b
	}
	aZ = l0 + aY
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 4)))
	*I(p.Add(a, u(aZ))) = bK | base.I32_wrap_i64(l5)
	f = y
	goto b
a:
	return 0
e:
	a0 = i(*H(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 2))))
	if a0 == 0 {
		f = W
		goto b
	}
	a1 = l0 + a0
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4)))
	*I(p.Add(a, u(a1))) = bL | base.I32_wrap_i64(l5)
	f = W
	goto b
k:
	Y = X & 1536
	a6 = *I(p.Add(a, u(l)))
	c = l0 + a6
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if Z == 0 {
		goto c
	}
	a7 = m.G1
	aa = a7 + 576
	bM = *J(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 8)))
	bN = *J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8)))
	if bM != bN {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 16, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if ab != a8 {
		ac = ab
		goto l
	}
	a9 = Fn66307(m, c, 1)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *I(p.Add(a, v(u(c))+4))
	ac = bb
l:
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 4)))
	if bd != ac {
		goto c
	}
	g = l1
m:
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	ae = ad & 255
	if ad < 0 {
		goto n
	}
	ap = g + 1
	aq = ae
o:
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(12), 4)))))
	if F == 0 {
		goto p
	}
	bg = F + -12
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, n, i(12), 4))), u(bg))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	h = bh + F
q:
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(h+8)), 0, 4))) = 0
	ar = *I(p.Add(a, v(u(c))+4))
	bk = *I(p.Add(a, v(u(c))+8))
	if ar != bk {
		G = ar
		goto r
	}
	bl = Fn66307(m, c, 1)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *I(p.Add(a, v(u(c))+4))
	G = bn
r:
	bo = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(bo+G<<2+4)), 0, 4))) = h
	as = 1
	*I(p.Add(a, v(u(c))+4)) = G + as
	at = *I(p.Add(a, v(u(c))+12))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	*I(p.Add(a, u(at))) = bp + as
	d = Fn66132(m, l2, ap, aq, h)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	br = *I(p.Add(a, v(u(c))+4))
	bs = *I(p.Add(a, v(u(c))+12))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(br<<2+bs)), 0, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	bu = base.B2i32(s < 0)
	if s < 0 {
		goto s
	}
	au = s
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = au
	bv = *I(p.Add(a, u(r)))
	if s < 0 {
		goto u
	}
	av = r
v:
	*I(p.Add(a, v(u(b))+28)) = av
	bO = *J(p.Add(a, v(u(b))+28))
	*J(p.Add(a, v(u(b))+8)) = bO
	bw = Fn66170(m, b+8, l4, l, Y)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw != 0 {
		goto w
	}
f:
	aw = i(*H(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 2))))
	if aw == 0 {
		goto x
	}
	ax = l0 + aw
	by = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	*I(p.Add(a, u(ax))) = by | base.I32_wrap_i64(l5)
x:
	f = 0
	goto b
c:
	aH = l1
y:
	k = Fn66172(m, c, 0)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	e = Fn66299(m, k, aH, l2)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if e == 0 {
		goto z
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	bD = base.B2i32(w < 0)
	if w < 0 {
		goto A
	}
	aI = w
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = aI
	bE = *I(p.Add(a, u(k)))
	if w < 0 {
		goto C
	}
	aJ = k
D:
	*I(p.Add(a, v(u(b))+20)) = aJ
	bP = *J(p.Add(a, v(u(b))+20))
	*J(p.Add(a, u(b))) = bP
	bF = Fn66170(m, b, l4, l, Y)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF != 0 {
		goto E
	}
z:
	aK = i(*H(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 2))))
	if aK == 0 {
		goto F
	}
	aL = l0 + aK
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	*I(p.Add(a, u(aL))) = bH | base.I32_wrap_i64(l5)
F:
	f = 0
	goto b
w:
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if u(bz) <= u(d) {
		W = d
		goto e
	}
	ay = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	K = ay & 255
	if ay < 0 {
		goto G
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = K
	P = d + 1
	Q = K
g:
	if Q == z {
		g = P
		goto m
	}
	y = d
	goto d
n:
	af = b + 40
	ag = ae
	o = g + 2
	A = 7
H:
	ah = -1
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(o+ah)), 0, 1))))
	C = i(j((ai&255+ah)<<(uint(A)%32)) + j(ag))
	if 0 <= ai {
		D = C
		E = o
		goto h
	}
	aj = A + 7
	if aj != 28 {
		ag = C
		o = o + 1
		A = aj
		goto H
	}
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 1))))
	if u(ak) <= 7 {
		goto I
	}
	al = 0
	D = al
	E = al
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4))) = D
	*I(p.Add(a, u(af))) = E
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if ao == 0 {
		goto f
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	ap = ao
	aq = bf
	goto o
I:
	q = C + ak<<28 + -268435456
	be = base.B2i32(2147483631 < u(q))
	if 2147483631 < u(q) {
		goto J
	}
	am = q
K:
	if 2147483631 < u(q) {
		goto L
	}
	an = g + 5
M:
	D = am
	E = an
	goto h
J:
	am = 0
	goto K
L:
	an = 0
	goto M
p:
	bi = Fn66119(m, n)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	h = bi
	goto q
s:
	au = bt
	goto t
u:
	av = bv
	goto v
G:
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	L = K + az&255<<7 + -128
	if -1 < az {
		goto N
	}
	t = d + 3
	aA = L
	N = 14
O:
	aB = -1
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(t+aB)), 0, 1))))
	aD = i(j((aC&255+aB)<<(uint(N)%32)) + j(aA))
	if 0 <= aC {
		aG = t
		O = aD
		goto P
	}
	aE = N + 7
	if aE != 35 {
		t = t + 1
		aA = aD
		N = aE
		goto O
	}
	aF = 0
	aG = aF
	O = aF
P:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = O
	P = aG
	Q = O
	goto g
N:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = L
	P = d + 2
	Q = L
	goto g
Q:
	y = e
	goto d
E:
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if u(bI) <= u(e) {
		W = e
		goto e
	}
	R = b + 36
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	aN = aM & 255
	if aM < 0 {
		goto R
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = aN
	V = e + 1
i:
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if bJ == z {
		aH = V
		goto y
	}
	goto Q
A:
	aI = bC
	goto B
C:
	aJ = bE
	goto D
R:
	aO = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	aP = aN + aO&255<<7 + -128
	if -1 < aO {
		goto S
	}
	x = e + 3
	aQ = aP
	T = 14
T:
	aR = -1
	aS = i(*S(p.Add(a, base.MemoryEA(m, v(u(x+aR)), 0, 1))))
	aT = i(j((aS&255+aR)<<(uint(T)%32)) + j(aQ))
	if 0 <= aS {
		aW = x
		aX = aT
		goto U
	}
	aU = T + 7
	if aU != 35 {
		x = x + 1
		aQ = aT
		T = aU
		goto T
	}
	aV = 0
	aW = aV
	aX = aV
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = aX
	V = aW
	goto i
S:
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = aP
	V = e + 2
	goto i
}
func Fn66300(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, D, h, c, l, g, n, o, E, F, q, G, r, H, s, K i
	var t, L, w, b, N, O, P, f, d, Q, R i
	var x, y, z, k, A, B, C, T, U j
	_ = Q
	e = 0
	D = m.G0
	h = D - 16
	m.G0 = h
	c = base.I32_wrap_i64(j(v(l0) >> 3))
	if c == e {
		d = e
		goto b
	}
	x = l0 & 7
	if 5 < v(x) {
		d = e
		goto b
	}
	switch base.I32_wrap_i64(x) {
	default:
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	}
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	y = base.I64_extend_i32_u(l) & 255
	if -1 < l {
		C = y
		o = l2
		goto d
	}
	z = y
	g = l2 + 1
	k = 7
j:
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	A = (base.I64_extend_i32_u(n)&255+-1)<<(uint(k)%64) + z
	if 0 <= n {
		C = A
		o = g
		goto d
	}
	B = k + 7
	if B != 70 {
		z = A
		g = g + 1
		k = B
		goto j
	}
	d = 0
b:
	m.G0 = h + 16
	return d
k:
	Q = Fn66345(m, s)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d = f
	goto b
i:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	Fn66306(m, l1, c, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = l2 + 4
	goto c
h:
	s = Fn66334(m, h+8, 337817, 1335, 3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	t = 293559
	L = m.G0
	w = 16
	b = L - w
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = t
	N = Fn9478(m, t)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = N
	U = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = U
	Fn66331(m, s, b)
	a = m.M
	m.G0 = b + w
	goto k
g:
	r = Fn66304(m, l1, c, l2, l3)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if r != 0 {
		f = r
		goto c
	}
	d = e
	goto b
f:
	q = Fn66303(m, l1, c, l2, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if q != 0 {
		f = q
		goto c
	}
	d = e
	goto b
e:
	T = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	Fn66302(m, l1, c, T)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = l2 + 8
	goto c
d:
	Fn66301(m, l1, c, C)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		f = o + 1
		goto c
	}
a:
	return 0
	goto a
}
func Fn66304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, b, d, q, Q, R, t, T, U, V, W, e, w, x, y, z i
	var A, B, r, g, C, D, E, F, c, f, G, X, h, Y, k, Z i
	var aa, s, ab, ac, l i
	var H, n, J, K, L, o, N, O j
	P = m.G0
	b = P - 16
	m.G0 = b
	d = l1 << 3
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if q == 0 {
		goto e
	}
	H = base.I64_extend_i32_u(d | 3)
	if 128 <= u(d) {
		goto f
	}
	K = H
g:
	Fn7959(m, q, base.I32_wrap_i64(K))
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
e:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 68, 4)))
	*I(p.Add(a, v(u(l3))+68)) = t + -1
	if 1 <= t {
		goto h
	}
	l = 0
b:
	m.G0 = b + 16
	return l
f:
	n = H
i:
	Fn7959(m, q, base.I32_wrap_i64(n)|-128)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	J = j(v(n) >> 7)
	if 16383 < v(n) {
		n = J
		goto i
	}
	K = J
	goto g
a:
	return 0
h:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 72, 4)))
	*I(p.Add(a, v(u(l3))+72)) = T + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l2
j:
	U = *I(p.Add(a, v(u(l3))+72))
	V = Fn66137(m, l3, b+12, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(b))+12))
	if V == 0 {
		goto k
	}
	h = e
d:
	Y = *I(p.Add(a, v(u(l3))+60))
	k = 0
	*I(p.Add(a, v(u(l3))+60)) = k
	Z = *I(p.Add(a, v(u(l3))+72))
	*I(p.Add(a, v(u(l3))+72)) = Z + -1
	aa = *I(p.Add(a, v(u(l3))+68))
	*I(p.Add(a, v(u(l3))+68)) = aa + 1
	if h == k {
		l = k
		goto b
	}
	if Y != d|3 {
		l = k
		goto b
	}
	s = *I(p.Add(a, u(l0)))
	if s == 0 {
		goto l
	}
	L = base.I64_extend_i32_u(d | 4)
	if 128 <= u(d) {
		goto m
	}
	O = L
n:
	Fn7959(m, s, base.I32_wrap_i64(O))
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
l:
	l = h
	goto b
o:
	h = 0
	goto d
k:
	w = e + 1
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	y = x & 255
	if -1 < x {
		c = y
		f = w
		goto c
	}
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	A = y + z&255<<7 + -128
	if -1 < z {
		goto p
	}
	B = A
	r = 14
	g = e + 3
q:
	C = -1
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(g+C)), 0, 1))))
	E = i(j((D&255+C)<<(uint(r)%32)) + j(B))
	if 0 <= D {
		c = E
		f = g
		goto c
	}
	F = r + 7
	if F != 35 {
		B = E
		r = F
		g = g + 1
		goto q
	}
r:
	goto o
c:
	*I(p.Add(a, v(u(b))+12)) = f
	if c == 0 {
		goto s
	}
	if c&7 != 4 {
		goto t
	}
s:
	*I(p.Add(a, v(u(l3))+60)) = c + -1
	h = f
	goto d
p:
	c = A
	f = e + 2
	goto c
t:
	G = Fn66300(m, base.I64_extend_i32_u(c), l0, f, l3)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+12)) = G
	if G != 0 {
		goto j
	}
	goto r
m:
	o = L
u:
	Fn7959(m, s, base.I32_wrap_i64(o)|-128)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	N = j(v(o) >> 7)
	if 16383 < v(o) {
		o = N
		goto u
	}
	O = N
	goto n
}
