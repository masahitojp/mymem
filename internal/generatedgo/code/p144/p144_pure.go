package p144

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p143"
	"sync/atomic"
	p "unsafe"
)

func Fn537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aH, c, t, w, n, X, aI, aJ, Y, Z, aa, aK, b, aL, d, aM i
	var ab, ac, ad, ae, aN, aO, aP, aQ, H, J, K, af, ag, ah, ai, aj i
	var ak, aR, aS, x, aT, aU, aV, aW, aX, aY, aZ, a0, a1, al, a2, a3 i
	var am, an, ao, ap, a4, a5, a6, a7, L, N, aq, O, ar, y, a8, P i
	var Q, a9, as, o, ba, bb, at, z, bc, bd, R, S, T, U, be, bf i
	var au, av, q, k, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, aw, bq i
	var br, s, bs, bt, bu, bv, bw, bx, by, A, C, V, W, D, E, F i
	var G, g, h, j, f, e, bz, bA, ax, ay, az, aA, aB, bB, aC, bC i
	var bD, bE, aD, aE, l, r, bF, aF, bG, bH, aG i
	aH = m.G0
	c = aH - 80
	m.G0 = c
	if l2 != 0 {
		goto n
	}
	t = 0
	g = t
	h = t
	j = t
	f = 3
	e = t
b:
	Fn2714(m, j)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	Fn543(m, h)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if 3 < u(f+-3) {
		goto i
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2264, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 528, 4)))
	if ay == 0 {
		goto i
	}
	az = 1
	aA = 16
	if u(g) < u(aA) {
		goto o
	}
	aB = aA
p:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 532, 4)))
	aC = m.T0[ay].(func(*base.Module, i, i, i, i, i, i) i)(m, l0, e, l1, aB, f, bB)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	switch aC + -1 {
	case 0:
		goto q
	case 1:
		goto r
	case 2, 3:
		goto s
	default:
		l = az
		r = e
	}
c:
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2172, 4)))
	if bF == 0 {
		goto t
	}
	aF = *I(p.Add(a, v(u(l0))+12))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 116, 4)))
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(bG)), 40, 1))))
	if bH&8 != 0 {
		goto d
	}
	aG = *I(p.Add(a, u(aF)))
	if aG < 772 {
		goto d
	}
	if aG == 65536 {
		goto d
	}
t:
	if 6 < u(l) {
		goto d
	}
	if i(1)<<(uint(l)%32)&88 == 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+2104)) = 1
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = r
	m.G0 = c + 80
	return l
n:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2264, 4)))
	X = *I(p.Add(a, v(u(l0))+12))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 116, 4)))
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aI)), 40, 1))))
	if aJ&8 != 0 {
		goto j
	}
	Y = *I(p.Add(a, u(X)))
	if Y < 772 {
		goto j
	}
	if Y != 65536 {
		goto u
	}
j:
	Z = 4
	aa = 0
	if u(l2) < 32 {
		V = aa
		W = Z
		goto f
	}
	aK = *I(p.Add(a, v(u(l0))+2172))
	if aK != 0 {
		V = aa
		W = Z
		goto f
	}
v:
	b = Fn538(m, n)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if b != 0 {
		goto w
	}
	ab = 0
x:
	ac = 0
	D = l2
	E = ab
	F = ac
	G = ac
g:
	g = D
	h = E
	j = F
	f = G
	e = 0
	goto b
f:
	D = l2
	E = V
	F = 0
	G = W
	goto g
u:
	if 32 <= u(l2) {
		goto v
	}
	V = 0
	W = 4
	goto f
y:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 360, 4)))
	if ad != 0 {
		goto z
	}
	ae = *I(p.Add(a, v(u(n))+356))
	if ae == 0 {
		goto A
	}
	aN = *I(p.Add(a, v(u(l0))+32))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	aP = m.T0[ae].(func(*base.Module, i, i, i, i, i, i) i)(m, aN, l1, l1+16, d, aO, 0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	L = aP
B:
	N = 0
	if N <= L {
		goto C
	}
	aq = N
D:
	g = l2
	h = b
	j = d
	f = 1
	e = aq
	goto b
w:
	d = Fn2713(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if d != 0 {
		goto y
	}
	ab = b
	goto x
a:
	return 0
e:
	g = A
	h = b
	j = d
	f = 4
	e = C
	goto b
h:
	ar = 1
	y = Fn540(m, b)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if y == 0 {
		D = l2
		E = b
		F = d
		G = ar
		goto g
	}
	P = 0
	Q = Fn2793(m, d)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if Q < 0 {
		g = l2
		h = b
		j = d
		f = ar
		e = P
		goto b
	}
	as = Q + 16
	if u(l2) <= u(as+y) {
		A = l2
		C = P
		goto e
	}
	o = l2 - y
	ba = Fn541(m, b, l1, o)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba < 1 {
		g = o
		h = b
		j = d
		f = 1
		e = P
		goto b
	}
	at = 1
	z = 0
	bc = Fn542(m, b, c, z, 64)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc < 1 {
		g = o
		h = b
		j = d
		f = at
		e = z
		goto b
	}
	R = c
	S = l1 + o
	T = y
	U = 0
E:
	if T == 0 {
		goto F
	}
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))))
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))))
	au = 1
	R = R + au
	S = S + au
	T = T + -1
	U = be ^ bf | U
	goto E
k:
	O = 5
	goto h
C:
	switch L {
	case 0:
		g = l2
		h = b
		j = d
		f = 4
		e = N
		goto b
	default:
		goto k
	case 2:
		O = 6
		goto h
	}
z:
	a4 = *I(p.Add(a, v(u(l0))+32))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	a6 = m.T0[ad].(func(*base.Module, i, i, i, i, i, i) i)(m, a4, l1, l1+16, d, a5, 0)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	L = a6
	goto B
A:
	H = 0
	J = l1
	K = n + 336
	af = 16
G:
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))))
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	if ag != ah {
		goto H
	}
	ai = 1
	aj = af + -1
	if aj != 0 {
		J = J + ai
		K = K + ai
		af = aj
		goto G
	}
	ak = H
I:
	if ak != 0 {
		A = l2
		C = H
		goto e
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 560, 4)))
	x = Fn2718(m, aR, 1004676, aS)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if x == 0 {
		goto l
	}
	aU = *I(p.Add(a, v(u(n))+352))
	aV = Fn539(m, b, aU, 32, 1044931)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV < 1 {
		goto l
	}
	aX = *I(p.Add(a, v(u(n))+352))
	aY = Fn2738(m, d, x, 0, aX+32, l1+16)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if 0 < aY {
		goto J
	}
l:
	Fn2711(m, x)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	aq = H
	goto D
H:
	ak = ag - ah
	goto I
J:
	Fn2711(m, x)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	al = *I(p.Add(a, v(u(l0))+12))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 116, 4)))
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a2)), 40, 1))))
	if a3&8 != 0 {
		goto k
	}
	am = 5
	an = *I(p.Add(a, u(al)))
	if an == 65536 {
		goto K
	}
	ao = 6
L:
	if an < 772 {
		goto M
	}
	ap = ao
N:
	O = ap
	goto h
K:
	ao = am
	goto L
M:
	ap = am
	goto N
F:
	if U&255 != 0 {
		A = o
		C = z
		goto e
	}
	av = l1 + Q + 16
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = av
	q = o - as
	k = Fn3730(m, q, 531720, 3216)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if k == 0 {
		goto O
	}
	bh = Fn2726(m, d, k, c+72, av, q)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if 0 < bh {
		goto P
	}
O:
	Fn3734(m, k, 531720, 3218)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	g = q
	h = b
	j = d
	f = at
	e = z
	goto b
P:
	bk = *I(p.Add(a, v(u(c))+72))
	bl = Fn2733(m, d, k+bk, c+68)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if 0 < bl {
		goto Q
	}
	Fn3734(m, k, 531720, 3223)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
R:
	A = q
	C = 0
	goto e
m:
	g = q
	h = b
	j = d
	f = O
	e = s
	goto b
S:
	Fn2549(m)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	D = q
	E = b
	F = d
	G = 4
	goto g
T:
	if l4 == 0 {
		goto m
	}
	if l4 == 0 {
		goto U
	}
	base.MemoryCopy(m, s+588, l3, l4)
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 584, 4))) = l4
	goto m
Q:
	*I(p.Add(a, v(u(c))+76)) = k
	bo = *I(p.Add(a, v(u(c))+72))
	bp = *I(p.Add(a, v(u(c))+68))
	aw = bo + bp
	*I(p.Add(a, v(u(c))+72)) = aw
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 560, 4)))
	s = Fn449(m, 0, c+76, aw, bq, br)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *I(p.Add(a, v(u(c))+76))
	bu = *I(p.Add(a, v(u(c))+72))
	*I(p.Add(a, v(u(c))+72)) = k - bt + bu
	Fn3734(m, k, 531720, 3232)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if s == 0 {
		goto S
	}
	bw = *I(p.Add(a, v(u(c))+72))
	if bw == 0 {
		goto T
	}
	Fn456(m, s)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto R
i:
	l = f
	r = e
	goto c
s:
	if u(f) < 5 {
		l = az
		r = e
		goto c
	}
	if aC == 3 {
		goto V
	}
	aE = 6
W:
	l = aE
	r = e
	goto c
r:
	Fn456(m, e)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if u(f+-5) < 4294967294 {
		goto X
	}
	aD = f
Y:
	l = aD
	r = 0
	goto c
q:
	Fn456(m, e)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	l = 2
	r = 0
	goto c
o:
	aB = g
	goto p
X:
	aD = 4
	goto Y
V:
	aE = 5
	goto W
}
func Fn720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var ar, b, h, as, at, au, P, av, y, aw, ax, ay, az, z, Q, R i
	var n, d, aA, A, aB, S, T, C, aC, aD, c, aE, aF, aG, aH, aI i
	var aJ, aK, D, aL, U, aM, aN, aO, aP, V, aQ, aR, aS, aT, W, aU i
	var aV, aW, o, aX, aY, aZ, X, a0, Y, a1, q, Z, aa, ab, ac, r i
	var a2, a3, a4, s, ad, E, ae, a5, t, af, ag, ah, ai, w, a6, a7 i
	var a8, x, aj, F, a9, ak, ba, bb, bc, bd, al, be, bf, bg, bh, bi i
	var bj, bk, G, bl, bm, bn, j, bo, bp, bq, H, br, bs, bt, bu, bv i
	var bw, bx, by, bz, am, bA, bB, bC, bD, bE, an, bF, ao, J, K, L i
	var N, bG, bH, ap, bI, bJ, O, bK, bL, bM, aq, bN, k, l, e, f i
	var g, bO, bP, bQ, bR i
	ar = m.G0
	b = ar - 272
	m.G0 = b
	h = Fn2821(m, l1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if 0 < h {
		goto l
	}
	Fn2571(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn2573(m, 523407, 1483, 235333)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	P = 0
	Fn863(m, l0, 80, 786691, P, P)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	k = 0
	l = -1
c:
	e = 0
	f = k
	g = l
b:
	Fn3737(m, b+144, 64)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	Fn3737(m, b+80, 64)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	Fn3229(m, e)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	Fn2608(m, f)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	m.G0 = b + 272
	return g
l:
	if l8 != 0 {
		goto m
	}
	z = 9374544
f:
	Q = z
	R = 0
n:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = -1
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 4, 4)))
	A = l0 + 1000
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if aB != 0 {
		goto o
	}
	S = l6 + 8
p:
	if R != 0 {
		goto q
	}
	T = S
r:
	if l8 != 0 {
		goto s
	}
	C = A
t:
	aC = Fn575(m, l0, l1, 0, l6+72, aA, C)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		k = 0
		l = d
		goto c
	}
	c = Fn2607(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	aF = Fn2614(m, c, l1, 0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF < 1 {
		goto g
	}
	aH = Fn2617(m, c, b+208, 0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if 0 < aH {
		goto u
	}
g:
	Fn2571(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn2573(m, 523407, 1529, 235333)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	D = 0
	Fn863(m, l0, 80, 786691, D, D)
	a = m.M
	aL = m.ExcPending
	if aL == 0 {
		e = D
		f = c
		g = d
		goto b
	}
a:
	return 0
m:
	y = 9374555
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	if aw != 2 {
		z = y
		goto f
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1880, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 748, 4)))
	if ay != 0 {
		z = y
		goto f
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 748, 4)))
	Q = y
	R = base.B2i32(az != 0)
	goto n
o:
	S = A
	goto p
q:
	T = A
	goto r
s:
	C = T
	goto t
u:
	U = 0
	aM = Fn571(m, l0, l1, C, Q, 10, b+208, h, b+144, h, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		e = U
		f = c
		g = d
		goto b
	}
	aO = Fn574(m, l0, l1, b+144, b+80, h)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		e = U
		f = c
		g = d
		goto b
	}
	V = 0
	aQ = Fn2614(m, c, l1, V)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if 0 < aQ {
		goto v
	}
	Fn2571(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn2573(m, 523407, 1547, 235333)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	W = 0
	Fn863(m, l0, 80, 786691, W, W)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	e = V
	f = c
	g = d
	goto b
v:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1840, 4)))
	if aV != 1 {
		goto h
	}
	aW = *I(p.Add(a, v(u(l0))+288))
	o = Fn1277(m, aW, 3, 0, b+12)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if 0 < o {
		goto w
	}
	Fn2571(m)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	Fn2573(m, 523407, 1563, 235333)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	X = 0
	Fn863(m, l0, 80, 332, X, X)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	k = c
	l = d
	goto c
d:
	Fn2571(m)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	Fn2573(m, 523407, 1580, 235333)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	aq = 0
	Fn863(m, l0, 80, 786691, aq, aq)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	k = c
	l = d
	goto c
h:
	bf = Fn2615(m, c, l2, l3)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf < 1 {
		goto x
	}
	bh = Fn2617(m, c, b+208, 0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if 0 < bh {
		goto y
	}
x:
	Fn2571(m)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	Fn2573(m, 523407, 1594, 235333)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	G = 0
	Fn863(m, l0, 80, 786691, G, G)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	e = G
	f = c
	g = d
	goto b
w:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	a1 = *I(p.Add(a, v(u(l0))+60))
	if a1 == 0 {
		ak = o
		goto z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = o + -1
	*I(p.Add(a, v(u(b))+16)) = Y + 1
	q = b + 16
	Z = b + 4
	aa = 0
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if u(ab) < 3 {
		E = aa
		goto i
	}
	ac = ab + -3
	r = *I(p.Add(a, u(q)))
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 1, 1))))
	a3 = i(*B(p.Add(a, u(r))))
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 2, 1))))
	s = a2<<8 | a3<<16 | a4
	if u(ac) < u(s) {
		E = aa
		goto i
	}
	*I(p.Add(a, v(u(q))+4)) = ac - s
	ad = r + 3
	*I(p.Add(a, u(q))) = ad + s
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4))) = s
	*I(p.Add(a, u(Z))) = ad
	E = 1
i:
	if E == 0 {
		goto d
	}
	ae = *I(p.Add(a, v(u(b))+20))
	if ae == 0 {
		goto d
	}
	*I(p.Add(a, v(u(b))+20)) = ae + -1
	a5 = *I(p.Add(a, v(u(b))+16))
	*I(p.Add(a, v(u(b))+16)) = a5 + 1
	t = b + 16
	af = b + 4
	ag = 0
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if u(ah) < 3 {
		F = ag
		goto j
	}
	ai = ah + -3
	w = *I(p.Add(a, u(t)))
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 1, 1))))
	a7 = i(*B(p.Add(a, u(w))))
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 2, 1))))
	x = a6<<8 | a7<<16 | a8
	if u(ai) < u(x) {
		F = ag
		goto j
	}
	*I(p.Add(a, v(u(t))+4)) = ai - x
	aj = w + 3
	*I(p.Add(a, u(t))) = aj + x
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4))) = x
	*I(p.Add(a, u(af))) = aj
	F = 1
j:
	if F == 0 {
		goto d
	}
	a9 = *I(p.Add(a, v(u(b))+20))
	ak = o - a9
z:
	ba = Fn2615(m, c, Y, ak)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if 0 < ba {
		goto h
	}
	Fn2571(m)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Fn2573(m, 523407, 1587, 235333)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	al = 0
	Fn863(m, l0, 80, 786691, al, al)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	k = c
	l = d
	goto c
y:
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 560, 4)))
	j = Fn3236(m, bm, 1005045, bn, b+80, h)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if j != 0 {
		goto A
	}
	Fn2571(m)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	Fn2573(m, 523407, 1602, 235333)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	H = 0
	Fn863(m, l0, 80, 786691, H, H)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	e = H
	f = c
	g = d
	goto b
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = h
	bs = Fn2817(m, l1)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *I(p.Add(a, u(n)))
	bv = *I(p.Add(a, v(u(n))+560))
	bw = Fn3053(m, c, 0, bs, bu, bv, j, 0)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw < 1 {
		goto e
	}
	by = Fn3060(m, c, b+208, h)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by < 1 {
		goto e
	}
	if l7 != 0 {
		goto B
	}
	am = b + 16
C:
	bA = Fn3062(m, c, am, b+4)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA < 1 {
		goto e
	}
	bC = *I(p.Add(a, v(u(b))+4))
	if bC == h {
		goto D
	}
e:
	Fn2571(m)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	Fn2573(m, 523407, 1616, 235333)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	an = 0
	Fn863(m, l0, 80, 786691, an, an)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	e = j
	f = c
	g = d
	goto b
D:
	ao = 1
	if l7 != 0 {
		e = j
		f = c
		g = ao
		goto b
	}
	J = l4
	K = b + 16
	L = h
	N = 0
E:
	if L == 0 {
		goto k
	}
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))))
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	ap = 1
	J = J + ap
	K = K + ap
	L = L + -1
	N = bG ^ bH | N
	goto E
B:
	am = l5
	goto C
k:
	if N&255 == 0 {
		e = j
		f = c
		g = ao
		goto b
	}
	Fn2571(m)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	Fn2573(m, 523407, 1626, 235333)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	O = 0
	Fn863(m, l0, 51, 253, O, O)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	e = j
	f = c
	g = O
	goto b
	goto k
}
func Fn4087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, aa, aT, ab, aU j
	var w, x, aV, aW, aX, aY, ac, ad, ae, l, y, af, ag, c, n, ah i
	var ai, aj, aZ, a0, ak, al, a1, a2, z, e, A, C, am, an, ao, ap i
	var aq, ar, Q, R, D, E, S, T, a3, o, as, at, au, av, aw, a4 i
	var a5, ax, a6, a7, ay, U, a8, a9, q, r, az, aA, F, f, G, g i
	var aB, ba, bb, V, W, H, K, bc, s, aC, aD, aE, h, bd, be, aF i
	var aG, bf, bg, X, L, N, O, bh, t, aH, aI, aJ, k, bi, bj, aK i
	var aL, Y, aM, aN, bk, P, aO, aP, aQ, d, aR, bl, bm, Z i
	aS = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8)))
	aa = aS + base.I64_extend_i32_u(l3)
	if 68719476704 < v(aa) {
		ad = -1
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 376, 4)))
	x = *I(p.Add(a, v(u(l0))+372))
	*J(p.Add(a, v(u(l0))+56)) = aa
	aV = *I(p.Add(a, v(u(l0))+368))
	if aV != 0 {
		goto g
	}
	aW = *I(p.Add(a, v(u(l0))+364))
	l = aW
h:
	y = *I(p.Add(a, v(u(l0))+12))
	af = l & 15
	if af != 0 {
		goto i
	}
	z = l3
	e = l
	A = l2
	C = l1
j:
	am = 24
	an = 65280
	ao = 8
	ap = y<<(uint(am)%32) | y&an<<(uint(ao)%32) | (i(u(y)>>(uint(ao)%32))&an | i(u(y)>>(uint(am)%32)))
	if (C|A)&3 == 0 {
		goto k
	}
	aq = l0 + 380
	ar = l0 + 16
	Q = ap
	R = z
	D = 0
	E = e
	S = A
	T = C
l:
	if R == 0 {
		Z = E
		goto b
	}
	if D != 0 {
		av = Q
		goto m
	}
	m.T0[x].(func(*base.Module, i, i, i))(m, l0, ar, w)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	o = Q + 1
	as = 24
	at = 65280
	au = 8
	*I(p.Add(a, v(u(l0))+12)) = o<<(uint(as)%32) | o&at<<(uint(au)%32) | (i(u(o)>>(uint(au)%32))&at | i(u(o)>>(uint(as)%32)))
	av = o
m:
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aq+E)), 0, 1))) = b(aw)
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar+D)), 0, 1))))
	a5 = aw ^ a4
	*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))) = b(a5)
	ax = E + 1
	if ax != 48 {
		ay = ax
		goto n
	}
	a6 = *I(p.Add(a, v(u(l0))+356))
	m.T0[a6].(func(*base.Module, i, i, i, i))(m, l0+64, l0+96, aq, 48)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ay = 0
n:
	U = 1
	Q = av
	R = R + -1
	D = (D + U) & 15
	E = ay
	S = S + U
	T = T + U
	goto l
o:
	*I(p.Add(a, v(u(l0))+368)) = 0
	aT = *J(p.Add(a, v(u(l0))+64))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 380, 8))) = aT
	ab = 0
	*J(p.Add(a, v(u(l0))+64)) = ab
	ae = l0 + 72
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+388)), 0, 8))) = aU
	*J(p.Add(a, u(ae))) = ab
	l = 16
	goto h
c:
	return ad
g:
	if l3 != 0 {
		goto o
	}
	aX = *I(p.Add(a, v(u(l0))+360))
	m.T0[aX].(func(*base.Module, i, i))(m, l0+64, l0+96)
	a = m.M
	aY = m.ExcPending
	if aY == 0 {
		ac = 0
		*I(p.Add(a, v(u(l0))+368)) = ac
		ad = ac
		goto c
	}
a:
	return 0
d:
	return 0
p:
	*I(p.Add(a, v(u(l0))+364)) = al
	goto d
i:
	ag = l0 + 380
	c = 0
	n = af
q:
	ah = l1 + c
	ai = l2 + c
	if n == 0 {
		goto r
	}
	if l3 != c {
		aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(ag+l+c)), 0, 1))) = b(aj)
		aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+16+n)), 0, 1))))
		a0 = aj ^ aZ
		*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))) = b(a0)
		ak = 1
		c = c + ak
		n = (n + ak) & 15
		goto q
	}
r:
	al = l + c
	if n != 0 {
		goto p
	}
	a1 = *I(p.Add(a, v(u(l0))+356))
	m.T0[a1].(func(*base.Module, i, i, i, i))(m, l0+64, l0+96, ag, al)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	z = l3 - c
	e = 0
	A = ai
	C = ah
	goto j
b:
	*I(p.Add(a, v(u(l0))+364)) = Z
	goto d
k:
	if e == 0 {
		q = e
		goto e
	}
	if u(z) < 16 {
		q = e
		goto e
	}
	a8 = *I(p.Add(a, v(u(l0))+356))
	m.T0[a8].(func(*base.Module, i, i, i, i))(m, l0+64, l0+96, l0+380, e)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	q = 0
e:
	r = l0 + 16
	az = l0 + 96
	aA = l0 + 64
	F = ap
	f = z
	G = A
	g = C
s:
	if u(f) < 3072 {
		goto t
	}
	aB = 3072
	ba = *I(p.Add(a, v(u(l0))+356))
	m.T0[ba].(func(*base.Module, i, i, i, i))(m, aA, az, g, aB)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	V = aB
	W = F
	H = G
	K = g
u:
	if V == 0 {
		goto v
	}
	m.T0[x].(func(*base.Module, i, i, i))(m, l0, r, w)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	s = W + 1
	aC = 24
	aD = 65280
	aE = 8
	*I(p.Add(a, v(u(l0))+12)) = s<<(uint(aC)%32) | s&aD<<(uint(aE)%32) | (i(u(s)>>(uint(aE)%32))&aD | i(u(s)>>(uint(aC)%32)))
	h = 0
w:
	if h == 16 {
		goto x
	}
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(r+h)), 0, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(K+h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H+h)), 0, 4))) = bd ^ be
	h = h + 4
	goto w
t:
	aG = f & 4080
	if aG == 0 {
		aL = F
		Y = f
		aM = G
		aN = g
		goto f
	}
	bf = *I(p.Add(a, v(u(l0))+356))
	m.T0[bf].(func(*base.Module, i, i, i, i))(m, aA, az, g, aG)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	X = F
	L = f
	N = G
	O = g
y:
	if u(L) < 16 {
		aL = X
		Y = L
		aM = N
		aN = O
		goto f
	}
	m.T0[x].(func(*base.Module, i, i, i))(m, l0, r, w)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	t = X + 1
	aH = 24
	aI = 65280
	aJ = 8
	*I(p.Add(a, v(u(l0))+12)) = t<<(uint(aH)%32) | t&aI<<(uint(aJ)%32) | (i(u(t)>>(uint(aJ)%32))&aI | i(u(t)>>(uint(aH)%32)))
	k = 0
z:
	if k == 16 {
		goto A
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(r+k)), 0, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(O+k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(N+k)), 0, 4))) = bi ^ bj
	k = k + 4
	goto z
v:
	F = W
	f = f + -3072
	G = H
	g = K
	goto s
x:
	aF = 16
	V = V + -16
	W = s
	H = H + aF
	K = K + aF
	goto u
f:
	if Y == 0 {
		Z = q
		goto b
	}
	m.T0[x].(func(*base.Module, i, i, i))(m, l0, r, w)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	P = aL + 1
	aO = 24
	aP = 65280
	aQ = 8
	*I(p.Add(a, v(u(l0))+12)) = P<<(uint(aO)%32) | P&aP<<(uint(aQ)%32) | (i(u(P)>>(uint(aQ)%32))&aP | i(u(P)>>(uint(aO)%32)))
	d = 0
B:
	if Y == d {
		goto C
	}
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(aN+d)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+q+d+380)), 0, 1))) = b(aR)
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+d+16)), 0, 1))))
	bm = aR ^ bl
	*B(p.Add(a, base.MemoryEA(m, v(u(aM+d)), 0, 1))) = b(bm)
	d = d + 1
	goto B
A:
	aK = 16
	X = t
	L = L + -16
	N = N + aK
	O = O + aK
	goto y
C:
	Z = q + d
	goto b
}
func Fn8374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var q, b, e, r, s, t, w, g, x, h, c, y, z, A, B, C i
	var D, E, F, G, H, K, L, N, O, P, Q, R, T, V, W, X i
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, k i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, l, az, n, d i
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP i
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 i
	var a6, a7, a8, a9, o, ba, bb, bc, bd, be, bf, bg, bh, f, bi, bj i
	var bk, bl, bm i
	var bn, bo, bp, bq, br, bs, bt, bu j
	q = m.G0
	b = q - 32
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l0 == 0 {
		goto c
	}
	r = 17640168
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = r
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640168), 4)))))
	if s == -1 {
		goto d
	}
	*I(p.Add(a, v(u(b))+12)) = b + 24
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = b + 12
	Fn7918(m, 17640168, b+28, 3642)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	w = *I(p.Add(a, base.MemoryEA(m, 4, 17640168, 4)))
	g = w + -1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	h = *I(p.Add(a, v(u(e))+8))
	if u((x-h)>>2) <= u(g) {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(h+g<<2)), 0, 4)))
	if c == 0 {
		goto b
	}
	if l1 == 0 {
		goto e
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 44, 4)))
	m.T0[z].(func(*base.Module, i, i))(m, b+12, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = B
	C = *I(p.Add(a, u(c)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 32, 4)))
	m.T0[D].(func(*base.Module, i, i))(m, b+12, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(l8)), 11, 1))))
	if -1 < F {
		goto f
	}
	G = *I(p.Add(a, u(l8)))
	H = *I(p.Add(a, v(u(l8))+8))
	Fn9018(m, G, H<<2)
	a = m.M
f:
	bn = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, u(l8))) = bn
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l8+8)), 0, 4))) = K
g:
	Z = *I(p.Add(a, u(c)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 4)))
	ab = m.T0[aa].(func(*base.Module, i) i)(m, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = ab
	ad = *I(p.Add(a, u(c)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 16, 4)))
	af = m.T0[ae].(func(*base.Module, i) i)(m, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = af
	ah = *I(p.Add(a, u(c)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 20, 4)))
	m.T0[ai].(func(*base.Module, i, i))(m, b+12, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = i(*S(p.Add(a, base.MemoryEA(m, v(u(l6)), 11, 1))))
	if -1 < ak {
		goto h
	}
	al = *I(p.Add(a, u(l6)))
	am = *I(p.Add(a, v(u(l6))+8))
	Fn9018(m, al, am&2147483647)
	a = m.M
h:
	bp = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, u(l6))) = bp
	k = b + 20
	an = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l6+8)), 0, 4))) = an
	ao = *I(p.Add(a, u(c)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 24, 4)))
	m.T0[ap].(func(*base.Module, i, i))(m, b+12, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = i(*S(p.Add(a, base.MemoryEA(m, v(u(l7)), 11, 1))))
	if -1 < ar {
		goto i
	}
	as = *I(p.Add(a, u(l7)))
	at = *I(p.Add(a, v(u(l7))+8))
	Fn9018(m, as, at<<2)
	a = m.M
i:
	bq = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, u(l7))) = bq
	au = *I(p.Add(a, u(k)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l7+8)), 0, 4))) = au
	f = c
j:
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 36, 4)))
	bk = m.T0[bj].(func(*base.Module, i) i)(m, f)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l9)), 0, 4))) = bk
	m.G0 = b + 32
	return
b:
	Fn8163(m)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	av = 17640160
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = av
	aw = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640160), 4)))))
	if aw == -1 {
		goto k
	}
	*I(p.Add(a, v(u(b))+12)) = b + 24
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = b + 12
	Fn7918(m, 17640160, b+28, 3642)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
k:
	ay = *I(p.Add(a, base.MemoryEA(m, 4, 17640160, 4)))
	l = ay + -1
	az = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	n = *I(p.Add(a, v(u(e))+8))
	if u((az-n)>>2) <= u(l) {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(n+l<<2)), 0, 4)))
	if d == 0 {
		goto b
	}
	if l1 == 0 {
		goto l
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 44, 4)))
	m.T0[aB].(func(*base.Module, i, i))(m, b+12, d)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = aD
	aE = *I(p.Add(a, u(d)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 32, 4)))
	m.T0[aF].(func(*base.Module, i, i))(m, b+12, d)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = i(*S(p.Add(a, base.MemoryEA(m, v(u(l8)), 11, 1))))
	if -1 < aH {
		goto m
	}
	aI = *I(p.Add(a, u(l8)))
	aJ = *I(p.Add(a, v(u(l8))+8))
	Fn9018(m, aI, aJ<<2)
	a = m.M
m:
	br = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, u(l8))) = br
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l8+8)), 0, 4))) = aK
n:
	aW = *I(p.Add(a, u(d)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 12, 4)))
	aY = m.T0[aX].(func(*base.Module, i) i)(m, d)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = aY
	a0 = *I(p.Add(a, u(d)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 16, 4)))
	a2 = m.T0[a1].(func(*base.Module, i) i)(m, d)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = a2
	a4 = *I(p.Add(a, u(d)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 20, 4)))
	m.T0[a5].(func(*base.Module, i, i))(m, b+12, d)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(l6)), 11, 1))))
	if -1 < a7 {
		goto o
	}
	a8 = *I(p.Add(a, u(l6)))
	a9 = *I(p.Add(a, v(u(l6))+8))
	Fn9018(m, a8, a9&2147483647)
	a = m.M
o:
	bt = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, u(l6))) = bt
	o = b + 20
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l6+8)), 0, 4))) = ba
	bb = *I(p.Add(a, u(d)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 24, 4)))
	m.T0[bc].(func(*base.Module, i, i))(m, b+12, d)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = i(*S(p.Add(a, base.MemoryEA(m, v(u(l7)), 11, 1))))
	if -1 < be {
		goto p
	}
	bf = *I(p.Add(a, u(l7)))
	bg = *I(p.Add(a, v(u(l7))+8))
	Fn9018(m, bf, bg<<2)
	a = m.M
p:
	bu = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, u(l7))) = bu
	bh = *I(p.Add(a, u(o)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l7+8)), 0, 4))) = bh
	f = d
	goto j
a:
	return
e:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 40, 4)))
	m.T0[N].(func(*base.Module, i, i))(m, b+12, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = P
	Q = *I(p.Add(a, u(c)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 28, 4)))
	m.T0[R].(func(*base.Module, i, i))(m, b+12, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(l8)), 11, 1))))
	if -1 < V {
		goto q
	}
	W = *I(p.Add(a, u(l8)))
	X = *I(p.Add(a, v(u(l8))+8))
	Fn9018(m, W, X<<2)
	a = m.M
q:
	bo = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, u(l8))) = bo
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l8+8)), 0, 4))) = Y
	goto g
l:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 40, 4)))
	m.T0[aM].(func(*base.Module, i, i))(m, b+12, d)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = aO
	aP = *I(p.Add(a, u(d)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 28, 4)))
	m.T0[aQ].(func(*base.Module, i, i))(m, b+12, d)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = i(*S(p.Add(a, base.MemoryEA(m, v(u(l8)), 11, 1))))
	if -1 < aS {
		goto r
	}
	aT = *I(p.Add(a, u(l8)))
	aU = *I(p.Add(a, v(u(l8))+8))
	Fn9018(m, aT, aU<<2)
	a = m.M
r:
	bs = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, u(l8))) = bs
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l8+8)), 0, 4))) = aV
	goto n
}
func Fn9061(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c9, da, db, dc, dd, ba, de, aE, df, bb, dg, bc, dh, x, h, E i
	var F, G, di, l, ab, aF, X, dj, f, bd, ay, y, d, dk, H, aG i
	var dl, dm, ac, be, bf, bg, bh, bi, K, ad, aH, ae, bj, bk, bl, bm i
	var q, bn, bo, dn, do, dp, dq, aI, aJ, b, n, af, dr, ds, dt, bp i
	var du, bq, br, dv, dw, az, ag, L, aK, dx, dy, ah, bs, bt, bu, bv i
	var bw, N, ai, aL, aj, bx, by, r, bz, bA, dz, dA, dB, dC, aM, aN i
	var A, bB, bC, bD, bE, dD, aO, bF, bG, aP, bH, bI, bJ, bK, bL, bM i
	var bN, Y, bO, bP, bQ, bR, dE, aQ, O, dF, bS, bT, bU, dG, dH, dI i
	var bV, bW, dJ, bX, bY, dK, dL, dM, ak, aA, bZ, b0, aR, dN, b1, b2 i
	var dO, b3, b4, b5, dP, b6, aB, al, am, P, aS, dQ, dR, an, b7, b8 i
	var b9, ca, cb, Q, ao, aT, ap, cc, cd, s, ce, cf, dS, dT, dU, dV i
	var aU, aV, cg, ch, dW, aW, Z, ci, dX, g, cj, aC, z, e, dY, R i
	var aX, dZ, d0, aq, ck, cl, cm, cn, co, S, ar, aY, as, cp, cq, cr i
	var cs, t, ct, cu, d1, d2, d3, d4, aZ, a0, c, o, at, d5, d6, d7 i
	var cv, d8, cw, cx, d9, ea, aD, au, T, a1, eb, ec, av, cy, cz, cA i
	var cB, cC, V, aw, a2, ax, cD, cE, w, cF, cG, ed, ee, ef, eg, a3 i
	var a4, C, cH, cI, cJ, cK, eh, a5, cL, cM, a6, cN, cO, cP, cQ, cR i
	var cS, cT, aa, cU, cV, cW, cX, ei, a7, W, ej, cY, cZ, c0, D, ek i
	var el, c1, a8, em, c2, c3, c4, a9, c5, c6, c7, c8 i
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dl, do, ds, dv, dx, dA, dJ, dP, dQ, dT, dZ, d2, d6, d9, eb, ee
	if l0 != 0 {
		goto E
	}
	c9 = Fn9056(m, l1)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto p
	}
	return c9
E:
	if u(l1) < 4294967232 {
		goto F
	}
	db = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(db+28)), 0, 4))) = 48
	return 0
p:
	return 0
F:
	dc = 0
	dd = i(*B(p.Add(a, base.MemoryEA(m, 0, 17643072, 1))))
	if dd&2 == dc {
		goto i
	}
	ba = 0
	de = i(base.AtomicRmwXchgU32(U(p.Add(a, base.AtomicEA(m, ba, i(17643076), 4))), base.Ui32(i(1))))
	if de == ba {
		goto i
	}
	aE = 1
G:
	df = *I(p.Add(a, base.MemoryEA(m, 0, 17643076, 4)))
	if df != 0 {
		goto H
	}
	bb = 0
	dg = i(base.AtomicRmwXchgU32(U(p.Add(a, base.AtomicEA(m, bb, i(17643076), 4))), base.Ui32(i(1))))
	if dg == bb {
		goto i
	}
H:
	if aE&63 != 0 {
		goto q
	}
	bc = Fn9143(m)
	a = m.M
	if bc != 0 {
		goto I
	}
q:
	aE = aE + 1
	goto G
i:
	x = l0 + -8
	if u(l1) < 11 {
		goto J
	}
	h = (l1 + 19) & -16
K:
	E = l0 + -4
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	G = F & -8
	if F&3 != 0 {
		goto L
	}
	if u(h) < 256 {
		D = 0
		goto d
	}
	if u(G) <= u(h) {
		goto M
	}
	di = *I(p.Add(a, k[0]))
	if u(G-h) <= u(di<<1) {
		D = x
		goto d
	}
M:
	D = 0
d:
	ek = 0
	el = i(*B(p.Add(a, k[1])))
	if el&2 == ek {
		goto N
	}
	c1 = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c1, i(17643076), 4))), u(c1))
N:
	if D == 0 {
		goto O
	}
	return D + 8
I:
	dh = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(dh+28)), 0, 4))) = bc
	goto q
J:
	h = 16
	goto K
L:
	l = x + G
	if u(G) < u(h) {
		goto P
	}
	ab = G - h
	if u(ab) < 16 {
		goto a
	}
	aF = 1
	*I(p.Add(a, u(E))) = h | F&aF | 2
	X = x + h
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4))) = ab | 3
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	*I(p.Add(a, v(u(l))+4)) = dj | aF
	f = X + ab
	bd = *I(p.Add(a, v(u(X))+4))
	if bd&aF != 0 {
		b = X
		n = ab
		goto b
	}
	if bd&2 == 0 {
		goto j
	}
	ay = *I(p.Add(a, u(X)))
	y = ay + ab
	d = X - ay
	dk = *I(p.Add(a, k[2]))
	if d == dk {
		goto Q
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if 255 < u(ay) {
		goto R
	}
	aG = *I(p.Add(a, v(u(d))+8))
	if H != aG {
		goto S
	}
	dl = 0
	dm = *I(p.Add(a, k[3]))
	*I(p.Add(a, k[3])) = dm & base.I32_rotl(i(-2), i(u(ay)>>3))
	b = d
	n = y
b:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if af&2 != 0 {
		goto T
	}
	dr = *I(p.Add(a, k[4]))
	if f != dr {
		goto U
	}
	ds = 0
	*I(p.Add(a, k[4])) = b
	dt = *I(p.Add(a, k[5]))
	bp = dt + n
	*I(p.Add(a, k[5])) = bp
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = bp | 1
	du = *I(p.Add(a, k[2]))
	if b != du {
		goto j
	}
	bq = 0
	*I(p.Add(a, k[6])) = bq
	*I(p.Add(a, k[2])) = bq
a:
	D = x
	goto d
P:
	dG = 0
	dH = *I(p.Add(a, k[4]))
	if l != dH {
		goto V
	}
	dI = *I(p.Add(a, k[5]))
	bV = dI + G
	if u(bV) <= u(h) {
		D = dG
		goto d
	}
	bW = 1
	*I(p.Add(a, u(E))) = h | F&bW | 2
	dJ = 0
	bX = x + h
	*I(p.Add(a, k[4])) = bX
	bY = bV - h
	*I(p.Add(a, k[5])) = bY
	*I(p.Add(a, base.MemoryEA(m, v(u(bX)), 4, 4))) = bY | bW
	goto a
j:
	goto a
k:
	if ac == 0 {
		b = d
		n = y
		goto b
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	bo = bn << 2
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 17642932, 4)))
	if d != dn {
		goto W
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(bo+i(k[7]))), 0, 4))) = q
	if q != 0 {
		goto r
	}
	do = 0
	dp = *I(p.Add(a, k[8]))
	*I(p.Add(a, k[8])) = dp & base.I32_rotl(i(-2), bn)
	b = d
	n = y
	goto b
X:
	q = 0
	goto k
S:
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4))) = aG
	*I(p.Add(a, base.MemoryEA(m, v(u(aG)), 12, 4))) = H
	b = d
	n = y
	goto b
Q:
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	bm = 3
	if bl&bm != bm {
		b = d
		n = y
		goto b
	}
	*I(p.Add(a, v(u(f))+4)) = bl & -2
	*I(p.Add(a, k[6])) = y
	*I(p.Add(a, u(f))) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = y | 1
	goto a
R:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	if H != d {
		be = *I(p.Add(a, v(u(d))+8))
		*I(p.Add(a, base.MemoryEA(m, v(u(be)), 12, 4))) = H
		*I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4))) = be
		q = H
		goto k
	}
	bf = *I(p.Add(a, v(u(d))+20))
	if bf == 0 {
		goto Y
	}
	bh = bf
	bi = d + 20
Z:
	ad = bh
	ae = bi
	K = ad
	aH = ae
s:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 20, 4)))
	if bj != 0 {
		ad = bj
		ae = K + 20
		K = ad
		aH = ae
		goto s
	}
	bk = *I(p.Add(a, v(u(K))+16))
	if bk != 0 {
		ad = bk
		ae = K + 16
		K = ad
		aH = ae
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4))) = 0
	q = K
	goto k
Y:
	bg = *I(p.Add(a, v(u(d))+16))
	if bg == 0 {
		goto X
	}
	bh = bg
	bi = d + 16
	goto Z
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 4))) = ac
	aI = *I(p.Add(a, v(u(d))+16))
	if aI == 0 {
		goto aa
	}
	*I(p.Add(a, v(u(q))+16)) = aI
	*I(p.Add(a, base.MemoryEA(m, v(u(aI)), 24, 4))) = q
aa:
	aJ = *I(p.Add(a, v(u(d))+20))
	if aJ == 0 {
		b = d
		n = y
		goto b
	}
	*I(p.Add(a, v(u(q))+20)) = aJ
	*I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 24, 4))) = q
	b = d
	n = y
	goto b
W:
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 16, 4)))
	if dq != d {
		goto ab
	}
	*I(p.Add(a, v(u(ac))+16)) = q
ac:
	if q == 0 {
		b = d
		n = y
		goto b
	}
	goto r
ab:
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 20, 4))) = q
	goto ac
t:
	if 255 < u(A) {
		goto ad
	}
	bB = A & -8
	c5 = bB + i(k[9])
	bC = bB + 17642668
	bD = *I(p.Add(a, k[3]))
	bE = i(1) << (uint(i(u(A)>>3)) % 32)
	if bD&bE != 0 {
		goto ae
	}
	*I(p.Add(a, k[3])) = i(j(bD) | j(bE))
	aO = bC
af:
	*I(p.Add(a, base.MemoryEA(m, v(u(aO)), 12, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c5)), 8, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = bC
	*I(p.Add(a, v(u(b))+8)) = aO
	goto a
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+ag)), 0, 4))) = ag
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = ag | 1
	if b != br {
		A = ag
		goto t
	}
	*I(p.Add(a, k[6])) = ag
	goto a
l:
	if ah == 0 {
		goto e
	}
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4)))
	bA = bz << 2
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 17642932, 4)))
	if f != dz {
		goto ag
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(bA+i(k[7]))), 0, 4))) = r
	if r != 0 {
		goto u
	}
	dA = 0
	dB = *I(p.Add(a, k[8]))
	*I(p.Add(a, k[8])) = dB & base.I32_rotl(i(-2), bz)
	goto e
ah:
	r = 0
	goto l
T:
	*I(p.Add(a, v(u(f))+4)) = af & -2
	*I(p.Add(a, base.MemoryEA(m, v(u(b+n)), 0, 4))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = n | 1
	A = n
	goto t
U:
	br = *I(p.Add(a, k[2]))
	if f == br {
		dv = 0
		*I(p.Add(a, k[2])) = b
		dw = *I(p.Add(a, k[6]))
		az = dw + n
		*I(p.Add(a, k[6])) = az
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = az | 1
		*I(p.Add(a, base.MemoryEA(m, v(u(b+az)), 0, 4))) = az
		goto a
	}
	ag = af&-8 + n
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if 255 < u(af) {
		goto ai
	}
	aK = *I(p.Add(a, v(u(f))+8))
	if L != aK {
		goto aj
	}
	dx = 0
	dy = *I(p.Add(a, k[3]))
	*I(p.Add(a, k[3])) = dy & base.I32_rotl(i(-2), i(u(af)>>3))
	goto e
ai:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	if L == f {
		goto ak
	}
	bs = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(bs)), 12, 4))) = L
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4))) = bs
	r = L
	goto l
aj:
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4))) = aK
	*I(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 4))) = L
	goto e
ak:
	bt = *I(p.Add(a, v(u(f))+20))
	if bt == 0 {
		goto al
	}
	bv = bt
	bw = f + 20
am:
	ai = bv
	aj = bw
	N = ai
	aL = aj
v:
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 20, 4)))
	if bx != 0 {
		ai = bx
		aj = N + 20
		N = ai
		aL = aj
		goto v
	}
	by = *I(p.Add(a, v(u(N))+16))
	if by != 0 {
		ai = by
		aj = N + 16
		N = ai
		aL = aj
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4))) = 0
	r = N
	goto l
al:
	bu = *I(p.Add(a, v(u(f))+16))
	if bu == 0 {
		goto ah
	}
	bv = bu
	bw = f + 16
	goto am
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 4))) = ah
	aM = *I(p.Add(a, v(u(f))+16))
	if aM == 0 {
		goto an
	}
	*I(p.Add(a, v(u(r))+16)) = aM
	*I(p.Add(a, base.MemoryEA(m, v(u(aM)), 24, 4))) = r
an:
	aN = *I(p.Add(a, v(u(f))+20))
	if aN == 0 {
		goto e
	}
	*I(p.Add(a, v(u(r))+20)) = aN
	*I(p.Add(a, base.MemoryEA(m, v(u(aN)), 24, 4))) = r
	goto e
ag:
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 16, 4)))
	if dC != f {
		goto ao
	}
	*I(p.Add(a, v(u(ah))+16)) = r
ap:
	if r == 0 {
		goto e
	}
	goto u
ao:
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 20, 4))) = r
	goto ap
ad:
	if 16777215 < u(A) {
		Y = 31
		goto aq
	}
	bF = 8
	bG = i(u(A) >> (uint(bF) % 32))
	aP = 16
	bH = i(u(bG+1048320)>>(uint(aP)%32)) & bF
	bI = bG << (uint(bH) % 32)
	bJ = i(u(i(j(bI)+j(i(520192))))>>(uint(aP)%32)) & 4
	bK = bI << (uint(bJ) % 32)
	bL = i(u(i(j(bK)+j(i(245760))))>>(uint(aP)%32)) & 2
	bM = i(u(bK<<(uint(bL)%32))>>15) - (bJ | bH | bL)
	bN = 1
	Y = bM<<(uint(bN)%32) | i(u(A)>>(uint(bM+21)%32))&bN + 28
aq:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = Y
	*J(p.Add(a, v(u(b))+16)) = 0
	bO = Y << 2
	c6 = bO + i(k[7])
	bP = *I(p.Add(a, k[8]))
	bQ = i(1) << (uint(Y) % 32)
	if bP&bQ != 0 {
		goto ar
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c6)), 0, 4))) = b
	*I(p.Add(a, k[8])) = i(j(bP) | j(bQ))
	*I(p.Add(a, v(u(b))+24)) = bO + 17642932
	*I(p.Add(a, v(u(b))+8)) = b
	*I(p.Add(a, v(u(b))+12)) = b
	goto a
ae:
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(c5)), 8, 4)))
	aO = dD
	goto af
ar:
	if Y == 31 {
		goto as
	}
	bR = 25 - i(u(Y)>>1)
at:
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(c6)), 0, 4)))
	aQ = A << (uint(bR) % 32)
	O = dE
au:
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	if dF&-8 == A {
		goto av
	}
	bS = O + i(u(aQ)>>29)&4
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 16, 4)))
	if bT != 0 {
		aQ = aQ << 1
		O = bT
		goto au
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(bS+16)), 0, 4))) = b
	*I(p.Add(a, v(u(b))+24)) = O
	*I(p.Add(a, v(u(b))+12)) = b
	*I(p.Add(a, v(u(b))+8)) = b
	goto a
as:
	bR = 0
	goto at
av:
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bU)), 12, 4))) = b
	*I(p.Add(a, v(u(O))+8)) = b
	*I(p.Add(a, v(u(b))+24)) = 0
	*I(p.Add(a, v(u(b))+12)) = O
	*I(p.Add(a, v(u(b))+8)) = bU
	goto j
V:
	dK = *I(p.Add(a, k[2]))
	if l != dK {
		goto aw
	}
	dL = 0
	dM = *I(p.Add(a, k[6]))
	ak = dM + G
	if u(ak) < u(h) {
		D = dL
		goto d
	}
	aA = ak - h
	if u(aA) < 16 {
		goto ax
	}
	bZ = 1
	*I(p.Add(a, u(E))) = h | F&bZ | 2
	b0 = x + h
	*I(p.Add(a, base.MemoryEA(m, v(u(b0)), 4, 4))) = aA | bZ
	aR = x + ak
	*I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4))) = aA
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 4, 4)))
	*I(p.Add(a, v(u(aR))+4)) = dN & -2
	b4 = aA
	b5 = b0
ay:
	dP = 0
	*I(p.Add(a, k[2])) = b5
	*I(p.Add(a, k[6])) = b4
	goto a
aw:
	b6 = 0
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if aB&2 != 0 {
		D = b6
		goto d
	}
	al = aB&-8 + G
	if u(al) < u(h) {
		D = b6
		goto d
	}
	am = al - h
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	if 255 < u(aB) {
		goto az
	}
	aS = *I(p.Add(a, v(u(l))+8))
	if P != aS {
		goto aA
	}
	dQ = 0
	dR = *I(p.Add(a, k[3]))
	*I(p.Add(a, k[3])) = dR & base.I32_rotl(i(-2), i(u(aB)>>3))
h:
	if 15 < u(am) {
		goto aB
	}
	cg = 1
	*I(p.Add(a, u(E))) = F&cg | al | 2
	ch = x + al
	dW = *I(p.Add(a, base.MemoryEA(m, v(u(ch)), 4, 4)))
	*I(p.Add(a, v(u(ch))+4)) = dW | cg
	goto a
ax:
	b1 = 1
	*I(p.Add(a, u(E))) = F&b1 | ak | 2
	b2 = x + ak
	dO = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 4, 4)))
	*I(p.Add(a, v(u(b2))+4)) = dO | b1
	b3 = 0
	b4 = b3
	b5 = b3
	goto ay
az:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 4)))
	if P == l {
		goto aC
	}
	b7 = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(b7)), 12, 4))) = P
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4))) = b7
	s = P
w:
	if an == 0 {
		goto h
	}
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 4)))
	cf = ce << 2
	dS = *I(p.Add(a, base.MemoryEA(m, v(u(cf)), 17642932, 4)))
	if l != dS {
		goto aD
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(cf+i(k[7]))), 0, 4))) = s
	if s != 0 {
		goto x
	}
	dT = 0
	dU = *I(p.Add(a, k[8]))
	*I(p.Add(a, k[8])) = dU & base.I32_rotl(i(-2), ce)
	goto h
aA:
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4))) = aS
	*I(p.Add(a, base.MemoryEA(m, v(u(aS)), 12, 4))) = P
	goto h
aC:
	b8 = *I(p.Add(a, v(u(l))+20))
	if b8 == 0 {
		goto aE
	}
	ca = b8
	cb = l + 20
aF:
	ao = ca
	ap = cb
	Q = ao
	aT = ap
y:
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 20, 4)))
	if cc != 0 {
		ao = cc
		ap = Q + 20
		Q = ao
		aT = ap
		goto y
	}
	cd = *I(p.Add(a, v(u(Q))+16))
	if cd != 0 {
		ao = cd
		ap = Q + 16
		Q = ao
		aT = ap
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4))) = 0
	s = Q
	goto w
aG:
	s = 0
	goto w
aE:
	b9 = *I(p.Add(a, v(u(l))+16))
	if b9 == 0 {
		goto aG
	}
	ca = b9
	cb = l + 16
	goto aF
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 4))) = an
	aU = *I(p.Add(a, v(u(l))+16))
	if aU == 0 {
		goto aH
	}
	*I(p.Add(a, v(u(s))+16)) = aU
	*I(p.Add(a, base.MemoryEA(m, v(u(aU)), 24, 4))) = s
aH:
	aV = *I(p.Add(a, v(u(l))+20))
	if aV == 0 {
		goto h
	}
	*I(p.Add(a, v(u(s))+20)) = aV
	*I(p.Add(a, base.MemoryEA(m, v(u(aV)), 24, 4))) = s
	goto h
aD:
	dV = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 16, 4)))
	if dV != l {
		goto aI
	}
	*I(p.Add(a, v(u(an))+16)) = s
aJ:
	if s == 0 {
		goto h
	}
	goto x
aI:
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 20, 4))) = s
	goto aJ
aB:
	aW = 1
	*I(p.Add(a, u(E))) = h | F&aW | 2
	Z = x + h
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4))) = am | 3
	ci = x + al
	dX = *I(p.Add(a, base.MemoryEA(m, v(u(ci)), 4, 4)))
	*I(p.Add(a, v(u(ci))+4)) = dX | aW
	g = Z + am
	cj = *I(p.Add(a, v(u(Z))+4))
	if cj&aW != 0 {
		c = Z
		o = am
		goto c
	}
	if cj&2 == 0 {
		goto m
	}
	aC = *I(p.Add(a, u(Z)))
	z = aC + am
	e = Z - aC
	dY = *I(p.Add(a, k[2]))
	if e == dY {
		goto aK
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if 255 < u(aC) {
		goto aL
	}
	aX = *I(p.Add(a, v(u(e))+8))
	if R != aX {
		goto aM
	}
	dZ = 0
	d0 = *I(p.Add(a, k[3]))
	*I(p.Add(a, k[3])) = d0 & base.I32_rotl(i(-2), i(u(aC)>>3))
	c = e
	o = z
c:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if at&2 != 0 {
		goto aN
	}
	d5 = *I(p.Add(a, k[4]))
	if g != d5 {
		goto aO
	}
	d6 = 0
	*I(p.Add(a, k[4])) = c
	d7 = *I(p.Add(a, k[5]))
	cv = d7 + o
	*I(p.Add(a, k[5])) = cv
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = cv | 1
	d8 = *I(p.Add(a, k[2]))
	if c != d8 {
		goto m
	}
	cw = 0
	*I(p.Add(a, k[6])) = cw
	*I(p.Add(a, k[2])) = cw
f:
	goto a
m:
	goto f
n:
	if aq == 0 {
		c = e
		o = z
		goto c
	}
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	cu = ct << 2
	d1 = *I(p.Add(a, base.MemoryEA(m, v(u(cu)), 17642932, 4)))
	if e != d1 {
		goto aP
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(cu+i(k[7]))), 0, 4))) = t
	if t != 0 {
		goto z
	}
	d2 = 0
	d3 = *I(p.Add(a, k[8]))
	*I(p.Add(a, k[8])) = d3 & base.I32_rotl(i(-2), ct)
	c = e
	o = z
	goto c
aQ:
	t = 0
	goto n
aM:
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4))) = aX
	*I(p.Add(a, base.MemoryEA(m, v(u(aX)), 12, 4))) = R
	c = e
	o = z
	goto c
aK:
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	cs = 3
	if cr&cs != cs {
		c = e
		o = z
		goto c
	}
	*I(p.Add(a, v(u(g))+4)) = cr & -2
	*I(p.Add(a, k[6])) = z
	*I(p.Add(a, u(g))) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = z | 1
	goto f
aL:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	if R != e {
		ck = *I(p.Add(a, v(u(e))+8))
		*I(p.Add(a, base.MemoryEA(m, v(u(ck)), 12, 4))) = R
		*I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4))) = ck
		t = R
		goto n
	}
	cl = *I(p.Add(a, v(u(e))+20))
	if cl == 0 {
		goto aR
	}
	cn = cl
	co = e + 20
aS:
	ar = cn
	as = co
	S = ar
	aY = as
A:
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 20, 4)))
	if cp != 0 {
		ar = cp
		as = S + 20
		S = ar
		aY = as
		goto A
	}
	cq = *I(p.Add(a, v(u(S))+16))
	if cq != 0 {
		ar = cq
		as = S + 16
		S = ar
		aY = as
		goto A
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 4))) = 0
	t = S
	goto n
aR:
	cm = *I(p.Add(a, v(u(e))+16))
	if cm == 0 {
		goto aQ
	}
	cn = cm
	co = e + 16
	goto aS
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4))) = aq
	aZ = *I(p.Add(a, v(u(e))+16))
	if aZ == 0 {
		goto aT
	}
	*I(p.Add(a, v(u(t))+16)) = aZ
	*I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 24, 4))) = t
aT:
	a0 = *I(p.Add(a, v(u(e))+20))
	if a0 == 0 {
		c = e
		o = z
		goto c
	}
	*I(p.Add(a, v(u(t))+20)) = a0
	*I(p.Add(a, base.MemoryEA(m, v(u(a0)), 24, 4))) = t
	c = e
	o = z
	goto c
aP:
	d4 = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 16, 4)))
	if d4 != e {
		goto aU
	}
	*I(p.Add(a, v(u(aq))+16)) = t
aV:
	if t == 0 {
		c = e
		o = z
		goto c
	}
	goto z
aU:
	*I(p.Add(a, base.MemoryEA(m, v(u(aq)), 20, 4))) = t
	goto aV
B:
	if 255 < u(C) {
		goto aW
	}
	cH = C & -8
	c7 = cH + i(k[9])
	cI = cH + 17642668
	cJ = *I(p.Add(a, k[3]))
	cK = i(1) << (uint(i(u(C)>>3)) % 32)
	if cJ&cK != 0 {
		goto aX
	}
	*I(p.Add(a, k[3])) = i(j(cJ) | j(cK))
	a5 = cI
aY:
	*I(p.Add(a, base.MemoryEA(m, v(u(a5)), 12, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c7)), 8, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = cI
	*I(p.Add(a, v(u(c))+8)) = a5
	goto f
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+au)), 0, 4))) = au
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = au | 1
	if c != cx {
		C = au
		goto B
	}
	*I(p.Add(a, k[6])) = au
	goto f
o:
	if av == 0 {
		goto g
	}
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4)))
	cG = cF << 2
	ed = *I(p.Add(a, base.MemoryEA(m, v(u(cG)), 17642932, 4)))
	if g != ed {
		goto aZ
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(cG+i(k[7]))), 0, 4))) = w
	if w != 0 {
		goto C
	}
	ee = 0
	ef = *I(p.Add(a, k[8]))
	*I(p.Add(a, k[8])) = ef & base.I32_rotl(i(-2), cF)
	goto g
a0:
	w = 0
	goto o
aN:
	*I(p.Add(a, v(u(g))+4)) = at & -2
	*I(p.Add(a, base.MemoryEA(m, v(u(c+o)), 0, 4))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = o | 1
	C = o
	goto B
aO:
	cx = *I(p.Add(a, k[2]))
	if g == cx {
		d9 = 0
		*I(p.Add(a, k[2])) = c
		ea = *I(p.Add(a, k[6]))
		aD = ea + o
		*I(p.Add(a, k[6])) = aD
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = aD | 1
		*I(p.Add(a, base.MemoryEA(m, v(u(c+aD)), 0, 4))) = aD
		goto f
	}
	au = at&-8 + o
	T = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if 255 < u(at) {
		goto a1
	}
	a1 = *I(p.Add(a, v(u(g))+8))
	if T != a1 {
		goto a2
	}
	eb = 0
	ec = *I(p.Add(a, k[3]))
	*I(p.Add(a, k[3])) = ec & base.I32_rotl(i(-2), i(u(at)>>3))
	goto g
a1:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
	if T == g {
		goto a3
	}
	cy = *I(p.Add(a, v(u(g))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(cy)), 12, 4))) = T
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4))) = cy
	w = T
	goto o
a2:
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4))) = a1
	*I(p.Add(a, base.MemoryEA(m, v(u(a1)), 12, 4))) = T
	goto g
a3:
	cz = *I(p.Add(a, v(u(g))+20))
	if cz == 0 {
		goto a4
	}
	cB = cz
	cC = g + 20
a5:
	aw = cB
	ax = cC
	V = aw
	a2 = ax
D:
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 20, 4)))
	if cD != 0 {
		aw = cD
		ax = V + 20
		V = aw
		a2 = ax
		goto D
	}
	cE = *I(p.Add(a, v(u(V))+16))
	if cE != 0 {
		aw = cE
		ax = V + 16
		V = aw
		a2 = ax
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4))) = 0
	w = V
	goto o
a4:
	cA = *I(p.Add(a, v(u(g))+16))
	if cA == 0 {
		goto a0
	}
	cB = cA
	cC = g + 16
	goto a5
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 4))) = av
	a3 = *I(p.Add(a, v(u(g))+16))
	if a3 == 0 {
		goto a6
	}
	*I(p.Add(a, v(u(w))+16)) = a3
	*I(p.Add(a, base.MemoryEA(m, v(u(a3)), 24, 4))) = w
a6:
	a4 = *I(p.Add(a, v(u(g))+20))
	if a4 == 0 {
		goto g
	}
	*I(p.Add(a, v(u(w))+20)) = a4
	*I(p.Add(a, base.MemoryEA(m, v(u(a4)), 24, 4))) = w
	goto g
aZ:
	eg = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 16, 4)))
	if eg != g {
		goto a7
	}
	*I(p.Add(a, v(u(av))+16)) = w
a8:
	if w == 0 {
		goto g
	}
	goto C
a7:
	*I(p.Add(a, base.MemoryEA(m, v(u(av)), 20, 4))) = w
	goto a8
aW:
	if 16777215 < u(C) {
		aa = 31
		goto a9
	}
	cL = 8
	cM = i(u(C) >> (uint(cL) % 32))
	a6 = 16
	cN = i(u(cM+1048320)>>(uint(a6)%32)) & cL
	cO = cM << (uint(cN) % 32)
	cP = i(u(i(j(cO)+j(i(520192))))>>(uint(a6)%32)) & 4
	cQ = cO << (uint(cP) % 32)
	cR = i(u(i(j(cQ)+j(i(245760))))>>(uint(a6)%32)) & 2
	cS = i(u(cQ<<(uint(cR)%32))>>15) - (cP | cN | cR)
	cT = 1
	aa = cS<<(uint(cT)%32) | i(u(C)>>(uint(cS+21)%32))&cT + 28
a9:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = aa
	*J(p.Add(a, v(u(c))+16)) = 0
	cU = aa << 2
	c8 = cU + i(k[7])
	cV = *I(p.Add(a, k[8]))
	cW = i(1) << (uint(aa) % 32)
	if cV&cW != 0 {
		goto ba
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c8)), 0, 4))) = c
	*I(p.Add(a, k[8])) = i(j(cV) | j(cW))
	*I(p.Add(a, v(u(c))+24)) = cU + 17642932
	*I(p.Add(a, v(u(c))+8)) = c
	*I(p.Add(a, v(u(c))+12)) = c
	goto f
aX:
	eh = *I(p.Add(a, base.MemoryEA(m, v(u(c7)), 8, 4)))
	a5 = eh
	goto aY
ba:
	if aa == 31 {
		goto bb
	}
	cX = 25 - i(u(aa)>>1)
bc:
	ei = *I(p.Add(a, base.MemoryEA(m, v(u(c8)), 0, 4)))
	a7 = C << (uint(cX) % 32)
	W = ei
bd:
	ej = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	if ej&-8 == C {
		goto be
	}
	cY = W + i(u(a7)>>29)&4
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(cY)), 16, 4)))
	if cZ != 0 {
		a7 = a7 << 1
		W = cZ
		goto bd
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(cY+16)), 0, 4))) = c
	*I(p.Add(a, v(u(c))+24)) = W
	*I(p.Add(a, v(u(c))+12)) = c
	*I(p.Add(a, v(u(c))+8)) = c
	goto f
bb:
	cX = 0
	goto bc
be:
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c0)), 12, 4))) = c
	*I(p.Add(a, v(u(W))+8)) = c
	*I(p.Add(a, v(u(c))+24)) = 0
	*I(p.Add(a, v(u(c))+12)) = W
	*I(p.Add(a, v(u(c))+8)) = c0
	goto m
O:
	a8 = Fn9056(m, l1)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto p
	}
	if a8 == 0 {
		return 0
	}
	c2 = *I(p.Add(a, u(E)))
	if c2&3 != 0 {
		goto bf
	}
	c3 = -8
bg:
	c4 = c3 + c2&-8
	if u(c4) < u(l1) {
		goto bh
	}
	a9 = l1
bi:
	if a9 == 0 {
		goto bj
	}
	base.MemoryCopy(m, a8, l0, a9)
bj:
	Fn9059(m, l0)
	a = m.M
	return a8
bf:
	c3 = -4
	goto bg
bh:
	a9 = c4
	goto bi
}
func Fn9699(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, X, b, Y, Z, H, aa, K, L, ab, ac, ad, ae, af, ag, ah i
	var g, ai, h, aj, l, N, ak, al, am, an, ao, ap, aq, q, d, ar i
	var as, r, O, at, s, P, au, t, w, av, x, Q, n, R, y, T i
	var z, aw, A, C, ax, D, E, ay, az, aA, aB, aC, o, aD, aE, aF i
	var c, aG, U, aH, aI, aJ, aK, aL, V, aM, aN, aO, aP, aQ, aR, aS i
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, e, a3, a4, a5, a6, a7 i
	var a8, W, a9, ba, bb, F, bc, bd, be, bf, bg, bh, bi, bj, bk, bl i
	var bm, bn i
	var f, bo, bp, bq, br, bs, bt, bu, bv, bw, bx j
	_, _, _, _ = ai, ay, aB, ba
	G = 0
	X = m.G0
	b = X - 80
	m.G0 = b
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = G
	*J(p.Add(a, v(u(b))+40)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4))) = G
	*J(p.Add(a, v(u(b))+24)) = f
	Y = Fn9700(m, l0, l1, b+40, b+24)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	H = 1
	if Y != 0 {
		F = H
		goto b
	}
	aa = *I(p.Add(a, v(u(b))+28))
	K = i(*S(p.Add(a, v(u(b))+35)))
	if K < 0 {
		goto f
	}
	L = K
g:
	if L != 0 {
		goto h
	}
	ab = i(*S(p.Add(a, v(u(b))+51)))
	if ab < 0 {
		goto i
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = ac
	bo = *J(p.Add(a, v(u(b))+40))
	*J(p.Add(a, u(b))) = bo
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+76)), 0, 4))) = 0
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 4))) = ag
	bp = *J(p.Add(a, u(b)))
	*J(p.Add(a, v(u(b))+56)) = bp
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 8))) = 0
k:
	c = Fn9012(m, 32)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = 0
	U = c + 8
	aH = i(*S(p.Add(a, v(u(b))+67)))
	if aH < 0 {
		goto l
	}
	bt = *J(p.Add(a, v(u(b))+56))
	*J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8))) = bt
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = aI
m:
	V = c + 20
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 79, 1))))
	if aM < 0 {
		goto n
	}
	bu = *J(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8))) = bu
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(b+76)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4))) = aN
o:
	*I(p.Add(a, v(u(c))+4)) = l2
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, u(l2))) = c
	*I(p.Add(a, u(c))) = W
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4))) = c
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	*I(p.Add(a, v(u(l2))+8)) = a9 + 1
	F = 0
b:
	bc = i(*S(p.Add(a, v(u(b))+35)))
	if -1 < bc {
		goto p
	}
	bd = *I(p.Add(a, v(u(b))+24))
	be = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, bd, be&2147483647)
	a = m.M
p:
	bf = i(*S(p.Add(a, v(u(b))+51)))
	if -1 < bf {
		goto q
	}
	bg = *I(p.Add(a, v(u(b))+40))
	bh = *I(p.Add(a, v(u(b))+48))
	Fn9018(m, bg, bh&2147483647)
	a = m.M
q:
	bi = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 79, 1))))
	if -1 < bi {
		goto r
	}
	bj = *I(p.Add(a, v(u(b))+68))
	bk = *I(p.Add(a, v(u(b))+76))
	Fn9018(m, bj, bk&2147483647)
	a = m.M
r:
	bl = i(*S(p.Add(a, v(u(b))+67)))
	if -1 < bl {
		goto s
	}
	bm = *I(p.Add(a, v(u(b))+56))
	bn = *I(p.Add(a, v(u(b))+64))
	Fn9018(m, bm, bn&2147483647)
	a = m.M
s:
	m.G0 = b + 80
	return F
t:
	ba = Fn9629(m, d)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto u
	}
	F = H
	goto b
a:
	aW = i(m.ExcTag)
	bx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aX = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < aX {
		goto v
	}
	aY = *I(p.Add(a, v(u(b))+24))
	aZ = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, aY, aZ&2147483647)
	a = m.M
v:
	a0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 51, 1))))
	if -1 < a0 {
		goto w
	}
	a1 = *I(p.Add(a, v(u(b))+40))
	a2 = *I(p.Add(a, v(u(b))+48))
	Fn9018(m, a1, a2&2147483647)
	a = m.M
w:
	e = b + 56
	a3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 23, 1))))
	if -1 < a3 {
		goto x
	}
	a4 = *I(p.Add(a, v(u(e))+12))
	a5 = *I(p.Add(a, v(u(e))+20))
	Fn9018(m, a4, a5&2147483647)
	a = m.M
x:
	a6 = i(*S(p.Add(a, v(u(e))+11)))
	if -1 < a6 {
		goto y
	}
	a7 = *I(p.Add(a, u(e)))
	a8 = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, a7, a8&2147483647)
	a = m.M
y:
	{
		m.ExcTag = u(aW)
		m.ExcVals[0] = v(bx)
		m.ExcPending = 1
	}
u:
	return 0
h:
	ah = *I(p.Add(a, v(u(b))+40))
	g = i(*S(p.Add(a, v(u(b))+51)))
	ai = base.B2i32(g < 0)
	if g < 0 {
		goto z
	}
	h = b + 40
A:
	aj = *I(p.Add(a, v(u(b))+44))
	if g < 0 {
		goto B
	}
	l = g
C:
	N = 1
	ak = Fn9479(m, h, 1410103, l)
	a = m.M
	if ak == 0 {
		q = N
		goto c
	}
	al = 0
	am = *I(p.Add(a, base.MemoryEA(m, 0, 14842680, 4)))
	an = Fn9479(m, h, am, l)
	a = m.M
	if an == al {
		q = N
		goto c
	}
	ao = 0
	ap = *I(p.Add(a, base.MemoryEA(m, 0, 14842684, 4)))
	aq = Fn9479(m, h, ap, l)
	a = m.M
	q = base.B2i32(aq == ao)
c:
	if q == 0 {
		goto D
	}
	d = Fn9626(m, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	r = 0
	O = Fn64572(m, as, 65536, r, r)
	a = m.M
	if O == r {
		goto E
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = 1
E:
	at = *I(p.Add(a, u(d)))
	s = 0
	P = Fn64572(m, at, 2, s, s)
	a = m.M
	if P == s {
		goto F
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = 13407
F:
	au = *I(p.Add(a, u(d)))
	t = 0
	w = Fn64572(m, au, 512, t, t)
	a = m.M
	if w == t {
		goto G
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4))) = 6
	*I(p.Add(a, u(w))) = 224781
G:
	av = *I(p.Add(a, u(d)))
	x = 0
	Q = Fn64572(m, av, 128, x, x)
	a = m.M
	if Q == x {
		goto H
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = 3230
H:
	n = 26
I:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[10]))), 0, 1))))
	if R == 47 {
		goto d
	}
	if R == 92 {
		goto d
	}
	y = -1
	T = n + y
	if T != y {
		n = T
		goto I
	}
	z = y
J:
	aw = *I(p.Add(a, u(d)))
	A = 0
	C = Fn64572(m, aw, 64, A, A)
	a = m.M
	if C == A {
		goto K
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = 25 - z
	*I(p.Add(a, u(C))) = z + 517038
K:
	ax = *I(p.Add(a, u(d)))
	D = 0
	E = Fn64572(m, ax, 256, D, D)
	a = m.M
	if E == D {
		goto L
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = 36
	*I(p.Add(a, u(E))) = 348835
L:
	ay = Fn9627(m, d, 13407, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto M
	}
	goto t
f:
	L = aa
	goto g
i:
	ad = *I(p.Add(a, v(u(b))+40))
	ae = *I(p.Add(a, v(u(b))+44))
	Fn7948(m, b, ad, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto j
D:
	o = Fn9701(m, b, b+40, b+24)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(o+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 4))) = aE
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(o+20)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+76)), 0, 4))) = aF
	br = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	*J(p.Add(a, v(u(b))+56)) = br
	bs = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 8))) = bs
	goto k
z:
	h = ah
	goto A
B:
	l = aj
	goto C
d:
	z = n
	goto J
M:
	aA = i(m.ExcTag)
	bq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aB = Fn9629(m, d)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	{
		m.ExcTag = u(aA)
		m.ExcVals[0] = v(bq)
		m.ExcPending = 1
	}
	goto a
e:
	aV = i(m.ExcTag)
	bw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 32)
	a = m.M
	{
		m.ExcTag = u(aV)
		m.ExcVals[0] = v(bw)
		m.ExcPending = 1
	}
	goto a
l:
	aJ = *I(p.Add(a, v(u(b))+56))
	aK = *I(p.Add(a, v(u(b))+60))
	Fn7948(m, U, aJ, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto e
	}
	goto m
n:
	aO = *I(p.Add(a, v(u(b))+68))
	aP = *I(p.Add(a, v(u(b))+72))
	Fn7948(m, V, aO, aP)
	a = m.M
	aQ = m.ExcPending
	if aQ == 0 {
		goto o
	}
	aR = i(m.ExcTag)
	bv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aS = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < aS {
		goto N
	}
	aT = *I(p.Add(a, v(u(c))+8))
	aU = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, aT, aU&2147483647)
	a = m.M
N:
	{
		m.ExcTag = u(aR)
		m.ExcVals[0] = v(bv)
		m.ExcPending = 1
	}
	goto e
}
func Fn12036(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ac, c, D, E, d, F, ad, ae, af, ag, ah, ai, aj, ak, al, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, l, az, G, H i
	var aA, f, aB, aC, aD, aE, K, o, L, N, e, aF, O, aG, aH, n i
	var aI, g, aJ, P, aK, aL, Q, aM, R, t, aN, T, aO, aP, aQ, h i
	var aR, aS, aT, w, aU, aV, aW, aX, aY, U, aZ, a0, a1, a2, a3, a4 i
	var a5, V, a6, a7, W, a8, a9, ba, x, bb, bc, bd, X, s, be, bf i
	var y, bg, bh, bi, z, q, r, bj, Y, bk, bl, bm, bn, bo, bp, Z i
	var bq, br, aa, bs, bt, bu, A, bv, bw, bx, by, bz, bA, bB, bC, bD i
	var bE, C i
	var bF, bG, bH, ab, bI, bJ, bK j
	ac = m.G0
	c = ac - 112
	m.G0 = c
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	if E == 0 {
		goto k
	}
	d = E
	F = D
p:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	bF = *J(p.Add(a, base.MemoryEA(m, v(u(ad)), 136, 8)))
	bG = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 8)))
	bH = *J(p.Add(a, v(u(d))+64))
	if bF&(bG|bH) == 0 {
		goto e
	}
	ae = *I(p.Add(a, u(d)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 376, 4)))
	ag = m.T0[af].(func(*base.Module, i) i)(m, d)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto q
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 672, 4)))
	ak = m.T0[aj].(func(*base.Module, i) i)(m, l4)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 120 {
		goto e
	}
q:
	am = *I(p.Add(a, v(u(d))+8))
	if am != 3 {
		goto f
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 132, 4)))
	if an == 0 {
		goto f
	}
	ao = *I(p.Add(a, u(d)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 320, 4)))
	aq = m.T0[ap].(func(*base.Module, i) i)(m, d)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto f
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 44, 4)))
	au = *I(p.Add(a, u(d)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 308, 4)))
	aw = m.T0[av].(func(*base.Module, i) i)(m, d)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if at != aw {
		goto e
	}
f:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = Fn12034(m, ay, d, l3, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if l != 0 {
		goto r
	}
e:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	if H == 0 {
		goto k
	}
	d = H
	F = G
	goto p
g:
	m.G0 = c + 112
	return C
k:
	C = 0
	goto g
r:
	aA = m.G1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(aA+384)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 652, 4)))
	aD = m.T0[aC].(func(*base.Module, i) i)(m, l)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if l1 == 0 {
		goto l
	}
	if aD == 0 {
		goto l
	}
	K = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 1))) = b(K)
	*B(p.Add(a, v(u(c))+84)) = b(K)
	o = 0
	*I(p.Add(a, v(u(c))+80)) = o
	*B(p.Add(a, v(u(c))+76)) = b(o)
	*I(p.Add(a, v(u(c))+72)) = o
	L = 15060140
	*I(p.Add(a, v(u(c))+68)) = L
	ab = 0
	*J(p.Add(a, v(u(c))+60)) = ab
	*B(p.Add(a, v(u(c))+56)) = b(o)
	*I(p.Add(a, v(u(c))+52)) = o
	*I(p.Add(a, v(u(c))+48)) = L
	*J(p.Add(a, v(u(c))+40)) = ab
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 156, 4)))
	e = Fn16395(m, c+8, N, f)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto m
	}
	O = 0
	aG = Fn17338(m, l1, O, 903962, c+60, c+40, c+80, O, 1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto h
	}
	n = 0
	if aG != 0 {
		z = n
		goto n
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	g = Fn10026(m, aI)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto h
	}
	if g == 0 {
		z = n
		goto n
	}
	P = Fn17405(m, N, c+80, 1, g)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		h = g
		goto b
	}
	if P != 0 {
		goto o
	}
	aL = *I(p.Add(a, v(u(f))+12))
	Q = Fn9693(m, 128, aL, 9685386)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		h = g
		goto b
	}
	if Q == 0 {
		goto o
	}
	R = 0
	t = Fn13304(m, Q, g, l4+56)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		h = R
		goto b
	}
	T = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 103, 1))) = b(T)
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 5884, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 16, 4)))
	if aP == 3 {
		goto s
	}
	Fn24138(m, f, l1, t)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		h = R
		goto b
	}
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = t
	z = T
n:
	q = 1
	r = z
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 9975824
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 1))))
	if bj != 1 {
		goto t
	}
	Y = *I(p.Add(a, v(u(e))+20))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 6944, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 4, 4)))
	*I(p.Add(a, v(u(Y))+v(k[11]))) = bl
t:
	bm = i(*S(p.Add(a, v(u(e))+19)))
	if -1 < bm {
		goto u
	}
	bn = *I(p.Add(a, v(u(e))+8))
	bo = *I(p.Add(a, v(u(e))+16))
	Fn9018(m, bn, bo&2147483647)
	a = m.M
u:
	bp = i(*B(p.Add(a, v(u(c))+56)))
	if bp != 1 {
		goto v
	}
	Z = 0
	*I(p.Add(a, v(u(c))+52)) = Z
	*B(p.Add(a, v(u(c))+56)) = b(Z)
	bq = *I(p.Add(a, v(u(c))+40))
	Fn9058(m, bq)
	a = m.M
v:
	br = i(*B(p.Add(a, v(u(c))+76)))
	if br != 1 {
		goto w
	}
	aa = 0
	*I(p.Add(a, v(u(c))+72)) = aa
	*B(p.Add(a, v(u(c))+76)) = b(aa)
	bs = *I(p.Add(a, v(u(c))+60))
	Fn9058(m, bs)
	a = m.M
w:
	bt = i(*B(p.Add(a, v(u(c))+104)))
	if bt != 1 {
		goto i
	}
	bu = i(*B(p.Add(a, v(u(c))+84)))
	if bu&1 != 0 {
		goto i
	}
	A = *I(p.Add(a, v(u(c))+80))
	if A == 0 {
		goto i
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 4, 4)))
	m.T0[bw].(func(*base.Module, i))(m, A)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
i:
	if r == 0 {
		C = q
		goto g
	}
l:
	by = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 5884, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 16, 4)))
	if bz == 3 {
		goto x
	}
	Fn24138(m, f, l0, l)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
x:
	*I(p.Add(a, u(l0))) = l
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 660, 4)))
	bD = m.T0[bC].(func(*base.Module, i, i) i)(m, l4, f)
	a = m.M
	bE = m.ExcPending
	if bE == 0 {
		C = bD
		goto g
	}
a:
	return 0
o:
	X = 1
	s = P ^ X
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 1))))
	if be != X {
		q = s
		r = n
		goto c
	}
	bf = i(*B(p.Add(a, v(u(g))+4)))
	if bf&1 != 0 {
		q = s
		r = n
		goto c
	}
	y = *I(p.Add(a, u(g)))
	if y == 0 {
		q = s
		r = n
		goto c
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 4, 4)))
	m.T0[bh].(func(*base.Module, i))(m, y)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	q = s
	r = n
	goto c
m:
	a4 = i(m.ExcTag)
	bK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 1))))
	if a5 != 1 {
		goto y
	}
	V = 0
	*I(p.Add(a, v(u(c))+52)) = V
	*B(p.Add(a, v(u(c))+56)) = b(V)
	a6 = *I(p.Add(a, v(u(c))+40))
	Fn9058(m, a6)
	a = m.M
y:
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 1))))
	if a7 != 1 {
		goto z
	}
	W = 0
	*I(p.Add(a, v(u(c))+72)) = W
	*B(p.Add(a, v(u(c))+76)) = b(W)
	a8 = *I(p.Add(a, v(u(c))+60))
	Fn9058(m, a8)
	a = m.M
z:
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 1))))
	if a9 != 1 {
		goto j
	}
	ba = i(*B(p.Add(a, v(u(c))+84)))
	if ba&1 != 0 {
		goto j
	}
	x = *I(p.Add(a, v(u(c))+80))
	if x == 0 {
		goto j
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 4, 4)))
	m.T0[bc].(func(*base.Module, i))(m, x)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
j:
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bK)
		m.ExcPending = 1
	}
	goto a
h:
	aX = i(m.ExcTag)
	bJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 9975824
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 1))))
	if aY != 1 {
		goto A
	}
	U = *I(p.Add(a, v(u(e))+20))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 6944, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 4, 4)))
	*I(p.Add(a, v(u(U))+v(k[11]))) = a0
A:
	a1 = i(*S(p.Add(a, v(u(e))+19)))
	if -1 < a1 {
		goto B
	}
	a2 = *I(p.Add(a, v(u(e))+8))
	a3 = *I(p.Add(a, v(u(e))+16))
	Fn9018(m, a2, a3&2147483647)
	a = m.M
B:
	{
		m.ExcTag = u(aX)
		m.ExcVals[0] = v(bJ)
		m.ExcPending = 1
	}
	goto m
b:
	aR = i(m.ExcTag)
	bI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if h == 0 {
		goto d
	}
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 1))))
	if aS != 1 {
		goto d
	}
	aT = i(*B(p.Add(a, v(u(h))+4)))
	if aT&1 != 0 {
		goto d
	}
	w = *I(p.Add(a, u(h)))
	if w == 0 {
		goto d
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 4, 4)))
	m.T0[aV].(func(*base.Module, i))(m, w)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
d:
	{
		m.ExcTag = u(aR)
		m.ExcVals[0] = v(bI)
		m.ExcPending = 1
	}
	goto h
	goto a
}
func Fn15153(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ai, c, g, e, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au i
	var av, aw, U, q, r, C, D, ax, ay, az, aA, aB, E, k, V, aC i
	var aD, d, F, aE, aF, aG, l, G, aH, W, aI, aJ, K, s, t, aK i
	var aL, aM, aN, aO, aP, X, Y, aQ, Z, L, aR, aS, aT, aU, aV, aW i
	var aX, w, aa, x, n, ab, N, aY, ac, aZ, O, ad, a0, P, a1, a2 i
	var a3, a4, a5, ae, y, o, af, Q, a6, ag, a7, R, ah, a8, a9, ba i
	var bb, bc, bd, be, T, bf, z, bg, A i
	var bh, f, bi, bj, bk, bl, bm j
	ai = m.G0
	c = ai - 208
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4260, 4)))
	e = Fn9646(m, c+24, 9359917)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto d
	}
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 825, 1))))
	if ak&128 != 0 {
		goto i
	}
	Fn15659(m, c+192, g, 859543, 10)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto j
	}
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 1))))
	au = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < au {
		goto k
	}
	av = *I(p.Add(a, u(e)))
	aw = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, av, aw&2147483647)
	a = m.M
k:
	U = 1
	if at&U != 0 {
		A = U
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 4))) = 0
	*J(p.Add(a, v(u(c))+192)) = 0
	q = l1
e:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 204, 4))) = C
	if C == 0 {
		goto l
	}
	D = Fn26123(m, l0, C)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if D != 0 {
		goto m
	}
	Fn15154(m, c+192, c+204)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	q = r
	goto e
d:
	return 0
c:
	m.G0 = c + 208
	return A
i:
	aq = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aq {
		goto n
	}
	ar = *I(p.Add(a, u(e)))
	as = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, ar, as&2147483647)
	a = m.M
n:
	A = 1
	goto c
j:
	am = i(m.ExcTag)
	bh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < an {
		goto o
	}
	ao = *I(p.Add(a, u(e)))
	ap = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, ao, ap&2147483647)
	a = m.M
o:
	{
		m.ExcTag = u(am)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
	goto d
f:
	if k == 0 {
		A = z
		goto c
	}
	bg = *I(p.Add(a, v(u(c))+200))
	Fn9018(m, k, bg-k)
	a = m.M
	A = z
	goto c
a:
	be = i(m.ExcTag)
	bm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 4)))
	if T == 0 {
		goto p
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 4)))
	Fn9018(m, T, bf-T)
	a = m.M
p:
	{
		m.ExcTag = u(be)
		m.ExcVals[0] = v(bm)
		m.ExcPending = 1
	}
	goto d
l:
	E = *I(p.Add(a, v(u(c))+196))
	k = *I(p.Add(a, v(u(c))+192))
	if E != k {
		goto q
	}
	z = 1
	goto f
m:
	az = Fn15656(m, g, D, D+8)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az != 0 {
		q = r
		goto e
	}
	Fn15154(m, c+192, c+204)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	q = r
	goto e
q:
	V = 0
	*B(p.Add(a, v(u(c))+188)) = b(V)
	*I(p.Add(a, v(u(c))+184)) = 1
	*I(p.Add(a, v(u(c))+180)) = l0
	aC = Fn15792(m, c+180, 0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto h
	}
	if aC == 0 {
		P = V
		goto r
	}
	d = 0
	*I(p.Add(a, v(u(c))+176)) = d
	f = 0
	*J(p.Add(a, v(u(c))+168)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c+47)), 0, 4))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+120)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8))) = f
	*H(p.Add(a, v(u(c))+52)) = h(d)
	*J(p.Add(a, v(u(c))+40)) = f
	*I(p.Add(a, v(u(c))+92)) = d
	F = 1
	*B(p.Add(a, v(u(c))+64)) = b(F)
	*B(p.Add(a, v(u(c))+54)) = b(F)
	*I(p.Add(a, v(u(c))+84)) = d
	*I(p.Add(a, v(u(c))+76)) = d
	*I(p.Add(a, v(u(c))+68)) = d
	*J(p.Add(a, v(u(c))+56)) = f
	*J(p.Add(a, v(u(c))+104)) = f
	bi = *J(p.Add(a, base.MemoryEA(m, 0, 9960232, 8)))
	*J(p.Add(a, v(u(c))+96)) = bi
	*B(p.Add(a, v(u(c))+88)) = b(d)
	*B(p.Add(a, v(u(c))+80)) = b(d)
	*I(p.Add(a, base.MemoryEA(m, v(u(c+148)), 0, 4))) = d
	*J(p.Add(a, v(u(c))+140)) = f
	*I(p.Add(a, v(u(c))+136)) = F
	*I(p.Add(a, v(u(c))+160)) = d
	*I(p.Add(a, v(u(c))+152)) = 14814388
	*I(p.Add(a, v(u(c))+156)) = c + 152
	*B(p.Add(a, v(u(c))+164)) = b(d)
	*I(p.Add(a, v(u(c))+24)) = g + 100
	*I(p.Add(a, v(u(c))+32)) = g + 564
	aE = *I(p.Add(a, v(u(g))+196))
	*I(p.Add(a, v(u(c))+28)) = aE
	aF = *I(p.Add(a, v(u(g))+820))
	*I(p.Add(a, v(u(c))+36)) = aF
	Fn15091(m, c+24, c+168)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	l = k
s:
	G = base.B2i32(l == E)
	if l == E {
		w = G
		goto g
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	W = Fn26123(m, l0, aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	if W == 0 {
		w = G
		goto g
	}
	Fn15093(m, c+12, W)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	K = *I(p.Add(a, v(u(c))+168))
	s = *I(p.Add(a, v(u(c))+172))
	if K == s {
		Z = s
		L = K
		goto t
	}
	t = K
u:
	aK = Fn15056(m, t, c+12)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto v
	}
	if aK != 0 {
		Y = t
		goto w
	}
	X = t + 40
	if X != s {
		t = X
		goto u
	}
	Y = s
w:
	aQ = *I(p.Add(a, v(u(c))+172))
	Z = aQ
	L = Y
t:
	if L == Z {
		goto x
	}
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 36, 1))))
	aS = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < aS {
		goto y
	}
	aT = *I(p.Add(a, v(u(c))+12))
	aU = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, aT, aU&2147483647)
	a = m.M
y:
	if aR&255 != 0 {
		l = l + 4
		goto s
	}
	w = G
g:
	*I(p.Add(a, v(u(c))+24)) = c + 168
	aa = c + 24
	x = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if n == 0 {
		goto z
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if n == ab {
		O = n
		ad = x
		goto A
	}
	N = ab + -40
B:
	aY = Fn15513(m, N)
	a = m.M
	if n != aY {
		N = N + -40
		goto B
	}
	ac = *I(p.Add(a, u(aa)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	O = aZ
	ad = ac
A:
	*I(p.Add(a, v(u(x))+4)) = n
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4)))
	Fn9018(m, O, a0-O)
	a = m.M
z:
	P = w
r:
	a1 = i(*B(p.Add(a, v(u(c))+188)))
	if a1 != 1 {
		z = P
		goto f
	}
	*I(p.Add(a, v(u(c))+24)) = 9969724
	a2 = *I(p.Add(a, v(u(c))+180))
	Fn15035(m, a2+776, c+24)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto C
	}
	z = P
	goto f
h:
	a9 = i(m.ExcTag)
	bl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 188, 1))))
	if ba != 1 {
		goto D
	}
	*I(p.Add(a, v(u(c))+24)) = 9969724
	bb = *I(p.Add(a, v(u(c))+180))
	Fn15035(m, bb+776, c+24)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto E
	}
D:
	{
		m.ExcTag = u(a9)
		m.ExcVals[0] = v(bl)
		m.ExcPending = 1
	}
	goto a
b:
	a5 = i(m.ExcTag)
	bk = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c + 168
	ae = c + 24
	y = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if o == 0 {
		goto F
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	if o == af {
		R = o
		ah = y
		goto G
	}
	Q = af + -40
H:
	a6 = Fn15513(m, Q)
	a = m.M
	if o != a6 {
		Q = Q + -40
		goto H
	}
	ag = *I(p.Add(a, u(ae)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	R = a7
	ah = ag
G:
	*I(p.Add(a, v(u(y))+4)) = o
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	Fn9018(m, R, a8-R)
	a = m.M
F:
	{
		m.ExcTag = u(a5)
		m.ExcVals[0] = v(bk)
		m.ExcPending = 1
	}
	goto h
x:
	aV = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < aV {
		goto I
	}
	aW = *I(p.Add(a, v(u(c))+12))
	aX = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, aW, aX&2147483647)
	a = m.M
I:
	w = 0
	goto g
v:
	aM = i(m.ExcTag)
	bj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aN = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))))
	if -1 < aN {
		goto J
	}
	aO = *I(p.Add(a, v(u(c))+12))
	aP = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, aO, aP&2147483647)
	a = m.M
J:
	{
		m.ExcTag = u(aM)
		m.ExcVals[0] = v(bj)
		m.ExcPending = 1
	}
	goto b
C:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn17348(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ai, aj, c, K, ak, al, am, an, ao, ap, aq, ar, as, at, au, av i
	var g, s, aw, ax, ay, az, aA, aB, L, aC, aD, aE, t, aF, aG, d i
	var n, aH, o, aI, w, aJ, N, x, y, aK, O, P, z, aL, Q, R i
	var aM, aN, aO, S, aP, q, T, aQ, U, f, aR, aS, aT, V, aU, aV i
	var A, aW, aX, r, aY, W, aZ, X, C, e, a0, Y, a1, a2, Z, a3 i
	var a4, a5, aa, a6, a7, a8, a9, ab, ac, ba, bb, bc, bd, be, bf, D i
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, E, bp, bq, br, bs, bt, bu i
	var bv, bw, bx, by, bz, bA, bB, ad, F, bC, ae, h, l, bD, bE, bF i
	var bG, G, bH, bI, bJ, af, H i
	var ag, ah, bK, bL, bM, bN j
	_, _, _, _, _, _, _ = aI, aU, aY, bc, bl, bt, bD
	ai = 0
	aj = m.G0
	c = aj - 592
	m.G0 = c
	K = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 584, 1))) = b(K)
	*B(p.Add(a, v(u(c))+564)) = b(K)
	*I(p.Add(a, v(u(c))+560)) = ai
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	ag = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 8))) = ag
	*J(p.Add(a, v(u(c))+44)) = ag
	al = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, v(u(c))+40)) = al
	am = *I(p.Add(a, v(u(l0))+116))
	an = Fn17311(m, am, 0, l0+940, 98645, c+560)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if an == 0 {
		goto m
	}
	ap = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(ap)
h:
	h = 0
	l = 1
c:
	bD = Fn17270(m, c+40)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = i(*B(p.Add(a, v(u(c))+584)))
	if bF != 1 {
		goto d
	}
	bG = i(*B(p.Add(a, v(u(c))+564)))
	if bG&1 != 0 {
		goto d
	}
	G = *I(p.Add(a, v(u(c))+560))
	if G == 0 {
		goto d
	}
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 4, 4)))
	m.T0[bI].(func(*base.Module, i))(m, G)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
d:
	if h == 0 {
		H = l
		goto i
	}
	af = 0
	*B(p.Add(a, v(u(l0))+106)) = b(af)
	H = af
i:
	m.G0 = c + 592
	return H & 1
j:
	ae = 0
	h = ae
	l = ae
	goto c
e:
	Fn12039(m, c+36, 0)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	h = F
	l = 1
	goto c
n:
	bB = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(bB)
	ad = 0
	*I(p.Add(a, v(u(c))+36)) = ad
	F = ad
	goto e
b:
	bk = i(m.ExcTag)
	bL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bl = Fn17270(m, c+40)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 584, 1))))
	if bn != 1 {
		goto f
	}
	bo = i(*B(p.Add(a, v(u(c))+564)))
	if bo&1 != 0 {
		goto f
	}
	E = *I(p.Add(a, v(u(c))+560))
	if E == 0 {
		goto f
	}
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 4, 4)))
	m.T0[bq].(func(*base.Module, i))(m, E)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
f:
	{
		m.ExcTag = u(bk)
		m.ExcVals[0] = v(bL)
		m.ExcPending = 1
	}
	bs = i(m.ExcTag)
	bM = j(m.ExcVals[0])
	m.ExcPending = 0
	if bs == 0 {
		goto o
	}
	m.ExcPending = 1
a:
	return 0
m:
	aq = *I(p.Add(a, v(u(l0))+116))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 106, 1))))
	if as == 1 {
		at = 1
		*B(p.Add(a, v(u(l0))+106)) = b(at)
		goto j
	}
	au = m.G1
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au+384)), 0, 4)))
	g = 1
	s = base.B2i32(2 < u(ak))
p:
	aw = *I(p.Add(a, v(u(l0))+128))
	if u(aw) <= u(g) {
		goto q
	}
	ax = *I(p.Add(a, v(u(l0))+116))
	ay = Fn17279(m, l0+220, av, ax, g, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	if ay == 0 {
		goto r
	}
	aA = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(aA)
	goto h
q:
	S = 0
	aP = *I(p.Add(a, v(u(c))+52))
	q = *I(p.Add(a, v(u(c))+44))
	if q < S {
		goto s
	}
	T = q
t:
	if T != 0 {
		goto u
	}
	aQ = 1
	*B(p.Add(a, v(u(l0))+106)) = b(aQ)
	h = S
	l = 0
	goto c
v:
	aO = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(aO)
	goto h
r:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 924, 4)))
	L = aB + g<<3
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	if aC != 1 {
		goto w
	}
	aD = *I(p.Add(a, v(u(l0))+248))
	aE = *I(p.Add(a, v(u(l0))+244))
	if aE < 0 {
		goto x
	}
	t = l0 + 248
y:
	if t != 0 {
		goto z
	}
w:
	aF = 1
	*B(p.Add(a, v(u(l0))+106)) = b(aF)
	goto j
z:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	d = t + aG*84
	n = 0
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	o = *I(p.Add(a, v(u(d))+4))
	aI = base.B2i32(o < n)
	if o < n {
		goto A
	}
	w = o
B:
	if w == 0 {
		z = n
		goto k
	}
	aJ = *I(p.Add(a, v(u(d))+8))
	if o < n {
		goto C
	}
	N = d + 8
D:
	x = N
	y = w<<2 + -4
E:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	P = base.B2i32(u(O+-2) < 4)
	if u(O+-2) < 4 {
		z = P
		goto k
	}
	if y != 0 {
		x = x + 4
		y = y + -4
		goto E
	}
	z = P
k:
	aL = *I(p.Add(a, v(u(d))+12))
	Q = *I(p.Add(a, v(u(d))+4))
	if Q < 0 {
		goto F
	}
	R = Q
G:
	aM = Fn28908(m, c+560, d, R, c+40, 1, 0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	if aM == 0 {
		g = g + 1
		s = s | z
		goto p
	}
	goto v
x:
	t = aD
	goto y
A:
	w = aH
	goto B
C:
	N = aJ
	goto D
F:
	R = aL
	goto G
u:
	U = 1
	if s&U == 0 {
		goto H
	}
	f = Fn52206(m, 24, 16)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto I
	}
	if f == 0 {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 10836944
	ah = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 8))) = ah
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 8))) = ah
	A = 0
	aW = *I(p.Add(a, k[12]))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4))) = aW
	*I(p.Add(a, v(u(c))+36)) = f
	aX = *I(p.Add(a, v(u(c))+48))
	r = *I(p.Add(a, v(u(c))+44))
	aY = base.B2i32(r < A)
	if r < A {
		goto J
	}
	W = c + 48
K:
	aZ = *I(p.Add(a, v(u(c))+52))
	if r < A {
		goto L
	}
	X = r
M:
	C = X << 5
	e = W
N:
	if C == 0 {
		goto O
	}
	a0 = *I(p.Add(a, v(u(c))+36))
	Y = e + 24
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
	if a1 != 1 {
		goto P
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aa = a2
Q:
	a6 = Fn12038(m, a0, aa)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto l
	}
	if a6 == 0 {
		C = C + -32
		e = e + 32
		goto N
	}
	bj = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(bj)
	F = 0
	goto e
s:
	T = aP
	goto t
H:
	aT = *I(p.Add(a, v(u(c))+48))
	if q < 0 {
		goto R
	}
	V = c + 48
S:
	aU = Fn28887(m, l1, V)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	h = U
	l = q
	goto c
I:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	V = aT
	goto S
J:
	W = aX
	goto K
L:
	X = aZ
	goto M
O:
	ab = *I(p.Add(a, v(u(c))+36))
	ac = 0
	*I(p.Add(a, v(u(c))+36)) = ac
	ba = 1
	*B(p.Add(a, v(u(c))+24)) = b(ba)
	*B(p.Add(a, v(u(c))+4)) = b(ac)
	*I(p.Add(a, u(c))) = ab
	if ab != 0 {
		goto T
	}
	bb = 1
	*B(p.Add(a, v(u(c))+4)) = b(bb)
T:
	bc = Fn28887(m, l1, c)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	be = i(*B(p.Add(a, v(u(c))+24)))
	if be != 1 {
		goto g
	}
	bf = i(*B(p.Add(a, v(u(c))+4)))
	if bf&1 != 0 {
		goto g
	}
	D = *I(p.Add(a, u(c)))
	if D == 0 {
		goto g
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 4, 4)))
	m.T0[bh].(func(*base.Module, i))(m, D)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
g:
	F = 1
	goto e
l:
	a8 = i(m.ExcTag)
	bK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn12039(m, c+36, 0)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	{
		m.ExcTag = u(a8)
		m.ExcVals[0] = v(bK)
		m.ExcPending = 1
	}
	goto b
P:
	Z = Fn28850(m, e)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = Z
	a4 = 1
	*B(p.Add(a, u(Y))) = b(a4)
	a5 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e+4)), 0, 1))) = b(a5)
	aa = Z
	goto Q
o:
	m.G0 = c
	bt = Fn9042(m, i(bM))
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	Fn25232(m, 98645)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto U
	}
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(bz)
	Fn9043(m)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	H = 1
	goto i
U:
	bw = i(m.ExcTag)
	bN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	bx = m.ExcPending
	if bx == 0 {
		{
			m.ExcTag = u(bw)
			m.ExcVals[0] = v(bN)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn18951(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bs, c, aw, l, bt, bu, ax, H, ay, bv, g, az, bw, aA, aB, bx i
	var aC, by, r, bz, aD, bA, bB, aE, e, s, aF, K, aG, L, N, bC i
	var O, bD, bE, h, bF, t, aH, P, aI, Q, R, bG, S, T, U, w i
	var bH, V, aJ, W, aK, X, Y, bI, Z, bJ, f, aL, k, aa, ab, aM i
	var ac, ad, bK, n, aN, bL, bM, aO, aP, aQ, bN, bO, bP, ae, bQ, bR i
	var bS, af, aR, bT, bU, bV, aS, bW, bX, bY, aT, ag, aU, aV, bZ, b0 i
	var aW, b1, ah, aX, ai, aY, aj, ak, b2, al, x i
	var b3, aZ, a0, b4, y, z, A, a1, C, a2, a3, a4 d
	var a5, b5, am, b6, a6, a7, a8, b7, a9, an, ba, bb, bc, b8, bd, ao j
	var ap, E, o, aq, be, bf, q, ar, F, G, bg, bh, as, bi, bj, bk j
	var at, bl, au, b9, bm, bn, bo, av, bp, bq, br j
	_, _ = bF, bL
	bs = m.G0
	c = bs - 64
	m.G0 = c
	aw = 1
	if l2 == 0 {
		x = aw
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = l2
	l = l0 + 72
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if bt == 0 {
		goto i
	}
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	if bu == 0 {
		goto j
	}
	ax = 0
	H = ax
	ay = ax
k:
	bv = *I(p.Add(a, v(u(l))+4))
	g = bv + H
	az = g + 36
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))))
	if bw != 1 {
		goto l
	}
	aA = 0
	*B(p.Add(a, u(az))) = b(aA)
	*I(p.Add(a, base.MemoryEA(m, v(u(g+32)), 0, 4))) = aA
	aB = g + 20
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	Fn9058(m, bx)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 8))) = 0
l:
	aC = g + 16
	by = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 1))))
	if by != 1 {
		goto m
	}
	r = 0
	*B(p.Add(a, u(aC))) = b(r)
	*I(p.Add(a, base.MemoryEA(m, v(u(g+12)), 0, 4))) = r
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn9058(m, bz)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(g+4)), 0, 4))) = r
	*I(p.Add(a, u(g))) = r
m:
	aD = ay + 1
	bA = *I(p.Add(a, v(u(l))+8))
	if u(aD) < u(bA) {
		H = H + 56
		ay = aD
		goto k
	}
j:
	*I(p.Add(a, v(u(l))+8)) = 0
i:
	*J(p.Add(a, v(u(l0))+16)) = -4616189618054758400
	b3 = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, v(u(l0))+8)) = b3
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, v(u(l0))+24)) = bB
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	e = l1 + 80
	if aE == e {
		goto n
	}
	s = aE
	a5 = 0
o:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if aF == 0 {
		goto p
	}
	K = aF
q:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if aG != 0 {
		K = aG
		goto q
	}
	O = K
r:
	b5 = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 8)))
	am = b5 + a5
	if O != e {
		s = O
		a5 = am
		goto o
	}
	if base.B2i32(am == 0) == 0 {
		goto s
	}
n:
	b6 = *J(p.Add(a, v(u(l1))+24))
	if b6 == 0 {
		goto t
	}
	aZ = d(1)
u:
	*D(p.Add(a, v(u(l0))+16)) = aZ
e:
	x = 0
b:
	m.G0 = c + 64
	return x
s:
	a6 = *J(p.Add(a, v(u(l1))+24))
	a0 = base.F64_convert_i64_u(a6 + am)
	*D(p.Add(a, v(u(l0))+16)) = base.F64_div(base.F64_convert_i64_u(a6), a0)
	bD = Fn18948(m, l, l2)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD != 0 {
		x = aw
		goto b
	}
	a7 = 0
	h = *I(p.Add(a, v(u(l1))+76))
	bF = base.B2i32(h == e)
	if h == e {
		an = a7
		goto v
	}
	t = h
	a8 = a7
w:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if aH == 0 {
		goto x
	}
	P = aH
y:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if aI != 0 {
		P = aI
		goto y
	}
	S = P
z:
	b7 = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 8)))
	a9 = b7 + a8
	if S != e {
		t = S
		a8 = a9
		goto w
	}
	an = a9
v:
	if l2 == 1 {
		F = an
		goto c
	}
	ba = 1
	bb = an << (uint(ba) % 64)
	bc = base.I64_extend_i32_u(l2 + -1)
	b8 = base.I64_div_u_s(bb, bc)
	bd = b8 + ba
	if v(bb) < v(bc) {
		F = bd
		goto c
	}
	ao = bd
	T = 0
	ap = 0
A:
	E = j(v(ao+ap) >> 1)
	if h == e {
		goto f
	}
	U = 1
	o = 0
	w = h
B:
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 8)))
	if base.B2i32(o == 0) == 0 {
		goto C
	}
	V = U
	bf = 0
D:
	if u(V) <= u(l2) {
		goto E
	}
	q = ao
	ar = E
F:
	if v(q) <= v(ar+1) {
		F = q
		goto c
	}
	if u(T) < 9 {
		ao = q
		T = T + 1
		ap = ar
		goto A
	}
	F = q
c:
	if h == e {
		goto e
	}
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 4)))
	G = 0
	f = h
	bg = G
	bh = G
	aL = bJ
	k = h + 16
	as = G
	bi = G
G:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if aa == 0 {
		goto H
	}
	ab = aa
I:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	if aM != 0 {
		ab = aM
		goto I
	}
	n = ab
J:
	aN = aL + -1
	bj = 1
	bk = as + bj
	at = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8)))
	bl = at + bh
	au = bg + base.I64_extend_i32_u(base.B2i32(at == bj))
	bL = base.B2i32(n == e)
	if n == e {
		goto d
	}
	bM = *I(p.Add(a, v(u(l0))+80))
	if u(aN) <= u(l2+(bM^-1)) {
		goto d
	}
	b9 = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 8)))
	bm = at + bi
	if v(F) < v(b9+bm) {
		goto d
	}
	bp = au
	ah = aa
	aX = k
	bq = bk
	br = bm
K:
	if ah == 0 {
		goto L
	}
	ai = ah
M:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	if aY != 0 {
		ai = aY
		goto M
	}
	al = ai
N:
	if al != e {
		f = al
		bg = bp
		bh = bl
		aL = aN
		k = aX
		as = bq
		bi = br
		goto G
	}
	goto e
p:
	L = s
O:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L != bC {
		L = N
		goto O
	}
	O = N
	goto r
t:
	aZ = d(0)
	goto u
a:
	return 0
x:
	Q = t
P:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if Q != bG {
		Q = R
		goto P
	}
	S = R
	goto z
f:
	q = E
	ar = ap
	goto F
C:
	bH = base.B2i32(v(E) < v(aq+o))
	if v(E) < v(aq+o) {
		goto Q
	}
	be = o
R:
	V = U + bH
	bf = be
	goto D
Q:
	be = 0
	goto R
E:
	aJ = *I(p.Add(a, v(u(w))+4))
	if aJ == 0 {
		goto S
	}
	W = aJ
T:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	if aK != 0 {
		W = aK
		goto T
	}
	Z = W
U:
	if Z != e {
		U = V
		o = bf + aq
		w = Z
		goto B
	}
	goto f
S:
	X = w
V:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4)))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	if X != bI {
		X = Y
		goto V
	}
	Z = Y
	goto U
H:
	ac = f
W:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	if ac != bK {
		ac = ad
		goto W
	}
	n = ad
	goto J
d:
	if base.B2i32(as == 0) == 0 {
		goto X
	}
	bo = 1
Y:
	aP = 15060140
	aQ = 0
	bN = *I(p.Add(a, v(u(l0))+32))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	ae = Fn52155(m, bN, bO, bP)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if ae == 0 {
		af = aQ
		aR = aP
		goto Z
	}
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	bS = *I(p.Add(a, v(u(k))+4))
	af = bS
	aR = bR
Z:
	bT = *I(p.Add(a, v(u(l0))+32))
	bU = *I(p.Add(a, v(u(f))+16))
	bV = *I(p.Add(a, v(u(f))+20))
	aS = Fn52155(m, bT, bU, bV)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if aS != 0 {
		goto aa
	}
	aT = aP
	ag = aQ
	aU = 1
ab:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = bo
	*D(p.Add(a, v(u(c))+48)) = base.F64_div(base.F64_convert_i64_u(bl), a0)
	aV = 0
	*B(p.Add(a, v(u(c))+44)) = b(aV)
	*I(p.Add(a, v(u(c))+40)) = ag
	*I(p.Add(a, v(u(c))+36)) = aT
	*I(p.Add(a, v(u(c))+32)) = ag
	*I(p.Add(a, v(u(c))+28)) = aS
	*B(p.Add(a, v(u(c))+24)) = b(aV)
	*I(p.Add(a, v(u(c))+20)) = af
	*I(p.Add(a, v(u(c))+16)) = aR
	*I(p.Add(a, v(u(c))+12)) = af
	*I(p.Add(a, v(u(c))+8)) = ae
	if aU != 0 {
		goto ac
	}
	bZ = Fn18949(m, l, c+8)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ == 0 {
		goto ad
	}
ac:
	x = 1
	goto b
X:
	b4 = *D(p.Add(a, v(u(l1))+8))
	y = base.F64_mul(base.F64_sqrt(base.F64_div(d(1), b4)), base.F64_convert_i64_u(au))
	bn = base.I64_reinterpret_f64(y)
	aO = base.I32_wrap_i64(j(v(bn)>>52)) & 2047
	if 1074 < u(aO) {
		a3 = y
		goto g
	}
	if 1021 < u(aO) {
		goto ae
	}
	a4 = base.F64_mul(y, d(0))
af:
	bo = bk - au + base.I64_trunc_sat_f64_u(a4)
	goto Y
g:
	a4 = a3
	goto af
ae:
	z = base.F64_abs(y)
	A = base.F64_sub(base.F64_add(base.F64_add(z, d(4.503599627370496e+15)), d(-4.503599627370496e+15)), z)
	if base.F64_gt(A, d(0.5)) == 0 {
		goto ag
	}
	C = base.F64_add(base.F64_add(z, A), d(-1))
h:
	if bn < 0 {
		goto ah
	}
	a2 = C
ai:
	a3 = a2
	goto g
ag:
	a1 = base.F64_add(z, A)
	if base.F64_le(A, d(-0.5)) == 0 {
		C = a1
		goto h
	}
	C = base.F64_add(a1, d(1))
	goto h
ah:
	a2 = base.F64_neg(C)
	goto ai
aa:
	bX = *I(p.Add(a, v(u(f))+24))
	bY = *I(p.Add(a, v(u(f))+20))
	aT = bX
	ag = bY
	aU = base.B2i32(ae == 0)
	goto ab
ad:
	if n == e {
		goto aj
	}
	aW = n + 16
ak:
	b1 = *I(p.Add(a, v(u(f))+4))
	av = 0
	bp = av
	ah = b1
	aX = aW
	bq = av
	br = av
	goto K
aj:
	aW = k
	goto ak
L:
	aj = f
al:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4)))
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	if aj != b2 {
		aj = ak
		goto al
	}
	al = ak
	goto N
}
func Fn20325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, aL, aM, aN, q, aO, V, aP, D, aQ, W, aR, X, aS, E, Y i
	var aT, aU, aV, r, aW, Z, aX, F, aY, aa, aZ, ab, a0, s, a1, a2 i
	var a3, t, a4, ac, a5, G, a6, ad, a7, ae, a8, K, a9, ba, bb, w i
	var bc, af, bd, L, be, ag, bf, ah, bg, N, ai, bh, bi, bj, x, bk i
	var aj, bl, O, bm, ak, bn, al, bo, y, bp, bq, br, z, bs, am, bt i
	var P, bu, an, bv, ao, bw, Q, bx, by, bz, A, bA, ap, bB, R, bC i
	var aq, bD, ar, bE, S, bF, bG, bH, C, bI, as, bJ, T, bK, at, bL i
	var au, bM, U, bN i
	var d, av, aw, e, ax, ay, f, az, aA, g, aB, aC, k, aD, aE, l j
	var aF, aG, n, aH, aI, o, aJ, aK j
	c = Fn9798(m, 176)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	switch l1 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	default:
	case 4:
		goto f
	case 5:
		goto g
	case 9:
		goto h
	case 12:
		goto i
	}
	if c == 0 {
		goto a
	}
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	bH = *I(p.Add(a, v(u(l0))+64))
	C = 0
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = o
	bI = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(c+bI)), 0, 8))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	as = 15060140
	*I(p.Add(a, v(u(c))+44)) = as
	*B(p.Add(a, v(u(c))+40)) = b(C)
	*I(p.Add(a, v(u(c))+36)) = C
	*I(p.Add(a, v(u(c))+32)) = as
	*I(p.Add(a, v(u(c))+28)) = C
	*J(p.Add(a, v(u(c))+20)) = o
	*I(p.Add(a, u(c))) = 9948048
	bJ = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(bJ)
	*H(p.Add(a, v(u(c))+96)) = h(C)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = o
	T = 1
	*B(p.Add(a, v(u(c))+76)) = b(T)
	*J(p.Add(a, v(u(c))+68)) = o
	*B(p.Add(a, v(u(c))+64)) = b(T)
	*J(p.Add(a, v(u(c))+56)) = o
	bK = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if bK&4096 != 0 {
		goto j
	}
	at = 3
k:
	*I(p.Add(a, v(u(c))+52)) = at
	aJ = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = aJ
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = aJ
	bL = m.G1
	au = *I(p.Add(a, base.MemoryEA(m, v(u(bL+384)), 0, 4)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 8, 4)))
	*I(p.Add(a, v(u(c))+20)) = bM
	*I(p.Add(a, v(u(au))+8)) = c
	aK = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = aK
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = aK
	U = 1
	*I(p.Add(a, v(u(c))+136)) = U
	*B(p.Add(a, v(u(c))+132)) = b(U)
	*I(p.Add(a, v(u(c))+128)) = U
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+120)) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = bH
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 4))) = l4
	*I(p.Add(a, v(u(c))+164)) = l3
	*I(p.Add(a, v(u(c))+44)) = bG
	*I(p.Add(a, u(c))) = 10187948
	*I(p.Add(a, v(u(c))+116)) = c + 120
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 111, 1))))
	*B(p.Add(a, v(u(c))+111)) = b(bN)
a:
	return c
b:
	return 0
i:
	if c == 0 {
		goto a
	}
	by = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	bz = *I(p.Add(a, v(u(l0))+64))
	A = 0
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = n
	bA = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(c+bA)), 0, 8))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	ap = 15060140
	*I(p.Add(a, v(u(c))+44)) = ap
	*B(p.Add(a, v(u(c))+40)) = b(A)
	*I(p.Add(a, v(u(c))+36)) = A
	*I(p.Add(a, v(u(c))+32)) = ap
	*I(p.Add(a, v(u(c))+28)) = A
	*J(p.Add(a, v(u(c))+20)) = n
	*I(p.Add(a, u(c))) = 9948048
	bB = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(bB)
	*H(p.Add(a, v(u(c))+96)) = h(A)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = n
	R = 1
	*B(p.Add(a, v(u(c))+76)) = b(R)
	*J(p.Add(a, v(u(c))+68)) = n
	*B(p.Add(a, v(u(c))+64)) = b(R)
	*J(p.Add(a, v(u(c))+56)) = n
	bC = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if bC&4096 != 0 {
		goto l
	}
	aq = 3
m:
	*I(p.Add(a, v(u(c))+52)) = aq
	aH = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = aH
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = aH
	bD = m.G1
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(bD+384)), 0, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 8, 4)))
	*I(p.Add(a, v(u(c))+20)) = bE
	*I(p.Add(a, v(u(ar))+8)) = c
	aI = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = aI
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = aI
	S = 1
	*I(p.Add(a, v(u(c))+136)) = S
	*B(p.Add(a, v(u(c))+132)) = b(S)
	*I(p.Add(a, v(u(c))+128)) = S
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+120)) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = bz
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 4))) = l4
	*I(p.Add(a, v(u(c))+164)) = l3
	*I(p.Add(a, v(u(c))+44)) = by
	*I(p.Add(a, u(c))) = 10187116
	*I(p.Add(a, v(u(c))+116)) = c + 120
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 111, 1))))
	*B(p.Add(a, v(u(c))+111)) = b(bF)
	return c
e:
	if c == 0 {
		goto a
	}
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	br = *I(p.Add(a, v(u(l0))+64))
	z = 0
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = l
	bs = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(c+bs)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	am = 15060140
	*I(p.Add(a, v(u(c))+44)) = am
	*B(p.Add(a, v(u(c))+40)) = b(z)
	*I(p.Add(a, v(u(c))+36)) = z
	*I(p.Add(a, v(u(c))+32)) = am
	*I(p.Add(a, v(u(c))+28)) = z
	*J(p.Add(a, v(u(c))+20)) = l
	*I(p.Add(a, u(c))) = 9948048
	bt = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(bt)
	*H(p.Add(a, v(u(c))+96)) = h(z)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = l
	P = 1
	*B(p.Add(a, v(u(c))+76)) = b(P)
	*J(p.Add(a, v(u(c))+68)) = l
	*B(p.Add(a, v(u(c))+64)) = b(P)
	*J(p.Add(a, v(u(c))+56)) = l
	bu = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if bu&4096 != 0 {
		goto n
	}
	an = 3
o:
	*I(p.Add(a, v(u(c))+52)) = an
	aF = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = aF
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = aF
	bv = m.G1
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(bv+384)), 0, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 8, 4)))
	*I(p.Add(a, v(u(c))+20)) = bw
	*I(p.Add(a, v(u(ao))+8)) = c
	aG = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = aG
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = aG
	Q = 1
	*I(p.Add(a, v(u(c))+136)) = Q
	*B(p.Add(a, v(u(c))+132)) = b(Q)
	*I(p.Add(a, v(u(c))+128)) = Q
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+120)) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = br
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 4))) = l4
	*I(p.Add(a, v(u(c))+164)) = l3
	*I(p.Add(a, v(u(c))+44)) = bq
	*I(p.Add(a, u(c))) = 10191116
	*I(p.Add(a, v(u(c))+116)) = c + 120
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 111, 1))))
	*B(p.Add(a, v(u(c))+111)) = b(bx)
	return c
g:
	if c == 0 {
		goto a
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	bj = *I(p.Add(a, v(u(l0))+64))
	x = 0
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = k
	bk = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(c+bk)), 0, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	aj = 15060140
	*I(p.Add(a, v(u(c))+44)) = aj
	*B(p.Add(a, v(u(c))+40)) = b(x)
	*I(p.Add(a, v(u(c))+36)) = x
	*I(p.Add(a, v(u(c))+32)) = aj
	*I(p.Add(a, v(u(c))+28)) = x
	*J(p.Add(a, v(u(c))+20)) = k
	*I(p.Add(a, u(c))) = 9948048
	bl = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(bl)
	*H(p.Add(a, v(u(c))+96)) = h(x)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = k
	O = 1
	*B(p.Add(a, v(u(c))+76)) = b(O)
	*J(p.Add(a, v(u(c))+68)) = k
	*B(p.Add(a, v(u(c))+64)) = b(O)
	*J(p.Add(a, v(u(c))+56)) = k
	bm = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if bm&4096 != 0 {
		goto p
	}
	ak = 3
q:
	*I(p.Add(a, v(u(c))+52)) = ak
	aD = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = aD
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = aD
	bn = m.G1
	al = *I(p.Add(a, base.MemoryEA(m, v(u(bn+384)), 0, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 8, 4)))
	*I(p.Add(a, v(u(c))+20)) = bo
	*I(p.Add(a, v(u(al))+8)) = c
	aE = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = aE
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = aE
	y = 1
	*I(p.Add(a, v(u(c))+136)) = y
	*B(p.Add(a, v(u(c))+132)) = b(y)
	*I(p.Add(a, v(u(c))+128)) = y
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+120)) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = bj
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 4))) = l4
	*I(p.Add(a, v(u(c))+164)) = l3
	*I(p.Add(a, v(u(c))+44)) = bi
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 1))) = b(y)
	*I(p.Add(a, u(c))) = 10188736
	*I(p.Add(a, v(u(c))+116)) = c + 120
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 111, 1))))
	*B(p.Add(a, v(u(c))+111)) = b(bp)
	return c
f:
	if c == 0 {
		goto a
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	bb = *I(p.Add(a, v(u(l0))+64))
	w = 0
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = g
	bc = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(c+bc)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	af = 15060140
	*I(p.Add(a, v(u(c))+44)) = af
	*B(p.Add(a, v(u(c))+40)) = b(w)
	*I(p.Add(a, v(u(c))+36)) = w
	*I(p.Add(a, v(u(c))+32)) = af
	*I(p.Add(a, v(u(c))+28)) = w
	*J(p.Add(a, v(u(c))+20)) = g
	*I(p.Add(a, u(c))) = 9948048
	bd = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(bd)
	*H(p.Add(a, v(u(c))+96)) = h(w)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = g
	L = 1
	*B(p.Add(a, v(u(c))+76)) = b(L)
	*J(p.Add(a, v(u(c))+68)) = g
	*B(p.Add(a, v(u(c))+64)) = b(L)
	*J(p.Add(a, v(u(c))+56)) = g
	be = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if be&4096 != 0 {
		goto r
	}
	ag = 3
s:
	*I(p.Add(a, v(u(c))+52)) = ag
	aB = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = aB
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = aB
	bf = m.G1
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(bf+384)), 0, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	*I(p.Add(a, v(u(c))+20)) = bg
	*I(p.Add(a, v(u(ah))+8)) = c
	aC = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = aC
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = aC
	N = 1
	*I(p.Add(a, v(u(c))+136)) = N
	*B(p.Add(a, v(u(c))+132)) = b(N)
	*I(p.Add(a, v(u(c))+128)) = N
	ai = 0
	*I(p.Add(a, v(u(c))+112)) = ai
	*I(p.Add(a, v(u(c))+120)) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = bb
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 4))) = l4
	*I(p.Add(a, v(u(c))+164)) = l3
	*I(p.Add(a, v(u(c))+44)) = ba
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 1))) = b(ai)
	*I(p.Add(a, u(c))) = 10188736
	*I(p.Add(a, v(u(c))+116)) = c + 120
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 111, 1))))
	*B(p.Add(a, v(u(c))+111)) = b(bh)
	return c
h:
	if c == 0 {
		goto a
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	a3 = *I(p.Add(a, v(u(l0))+64))
	t = 0
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = f
	a4 = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(c+a4)), 0, 8))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	ac = 15060140
	*I(p.Add(a, v(u(c))+44)) = ac
	*B(p.Add(a, v(u(c))+40)) = b(t)
	*I(p.Add(a, v(u(c))+36)) = t
	*I(p.Add(a, v(u(c))+32)) = ac
	*I(p.Add(a, v(u(c))+28)) = t
	*J(p.Add(a, v(u(c))+20)) = f
	*I(p.Add(a, u(c))) = 9948048
	a5 = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(a5)
	*H(p.Add(a, v(u(c))+96)) = h(t)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = f
	G = 1
	*B(p.Add(a, v(u(c))+76)) = b(G)
	*J(p.Add(a, v(u(c))+68)) = f
	*B(p.Add(a, v(u(c))+64)) = b(G)
	*J(p.Add(a, v(u(c))+56)) = f
	a6 = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if a6&4096 != 0 {
		goto t
	}
	ad = 3
u:
	*I(p.Add(a, v(u(c))+52)) = ad
	az = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = az
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = az
	a7 = m.G1
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(a7+384)), 0, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4)))
	*I(p.Add(a, v(u(c))+20)) = a8
	*I(p.Add(a, v(u(ae))+8)) = c
	aA = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = aA
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = aA
	K = 1
	*I(p.Add(a, v(u(c))+136)) = K
	*B(p.Add(a, v(u(c))+132)) = b(K)
	*I(p.Add(a, v(u(c))+128)) = K
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+120)) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = a3
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 4))) = l4
	*I(p.Add(a, v(u(c))+164)) = l3
	*I(p.Add(a, v(u(c))+44)) = a2
	*I(p.Add(a, u(c))) = 10190324
	*I(p.Add(a, v(u(c))+116)) = c + 120
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 111, 1))))
	*B(p.Add(a, v(u(c))+111)) = b(a9)
	return c
d:
	if c == 0 {
		goto a
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	aV = *I(p.Add(a, v(u(l0))+64))
	r = 0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = e
	aW = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aW)), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	Z = 15060140
	*I(p.Add(a, v(u(c))+44)) = Z
	*B(p.Add(a, v(u(c))+40)) = b(r)
	*I(p.Add(a, v(u(c))+36)) = r
	*I(p.Add(a, v(u(c))+32)) = Z
	*I(p.Add(a, v(u(c))+28)) = r
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	aX = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(aX)
	*H(p.Add(a, v(u(c))+96)) = h(r)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	F = 1
	*B(p.Add(a, v(u(c))+76)) = b(F)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(F)
	*J(p.Add(a, v(u(c))+56)) = e
	aY = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if aY&4096 != 0 {
		goto v
	}
	aa = 3
w:
	*I(p.Add(a, v(u(c))+52)) = aa
	ax = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = ax
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = ax
	aZ = m.G1
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aZ+384)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4)))
	*I(p.Add(a, v(u(c))+20)) = a0
	*I(p.Add(a, v(u(ab))+8)) = c
	ay = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = ay
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = ay
	s = 1
	*I(p.Add(a, v(u(c))+136)) = s
	*B(p.Add(a, v(u(c))+132)) = b(s)
	*I(p.Add(a, v(u(c))+128)) = s
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+120)) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = aV
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 4))) = l4
	*I(p.Add(a, v(u(c))+164)) = l3
	*I(p.Add(a, v(u(c))+44)) = aU
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 1))) = b(s)
	*I(p.Add(a, u(c))) = 10189532
	*I(p.Add(a, v(u(c))+116)) = c + 120
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 111, 1))))
	*B(p.Add(a, v(u(c))+111)) = b(a1)
	return c
c:
	if c == 0 {
		goto a
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	aN = *I(p.Add(a, v(u(l0))+64))
	q = 0
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = d
	aO = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aO)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	V = 15060140
	*I(p.Add(a, v(u(c))+44)) = V
	*B(p.Add(a, v(u(c))+40)) = b(q)
	*I(p.Add(a, v(u(c))+36)) = q
	*I(p.Add(a, v(u(c))+32)) = V
	*I(p.Add(a, v(u(c))+28)) = q
	*J(p.Add(a, v(u(c))+20)) = d
	*I(p.Add(a, u(c))) = 9948048
	aP = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(aP)
	*H(p.Add(a, v(u(c))+96)) = h(q)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = d
	D = 1
	*B(p.Add(a, v(u(c))+76)) = b(D)
	*J(p.Add(a, v(u(c))+68)) = d
	*B(p.Add(a, v(u(c))+64)) = b(D)
	*J(p.Add(a, v(u(c))+56)) = d
	aQ = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if aQ&4096 != 0 {
		goto x
	}
	W = 3
y:
	*I(p.Add(a, v(u(c))+52)) = W
	av = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = av
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = av
	aR = m.G1
	X = *I(p.Add(a, base.MemoryEA(m, v(u(aR+384)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4)))
	*I(p.Add(a, v(u(c))+20)) = aS
	*I(p.Add(a, v(u(X))+8)) = c
	aw = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = aw
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = aw
	E = 1
	*I(p.Add(a, v(u(c))+136)) = E
	*B(p.Add(a, v(u(c))+132)) = b(E)
	*I(p.Add(a, v(u(c))+128)) = E
	Y = 0
	*I(p.Add(a, v(u(c))+112)) = Y
	*I(p.Add(a, v(u(c))+120)) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = aN
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 4))) = l4
	*I(p.Add(a, v(u(c))+164)) = l3
	*I(p.Add(a, v(u(c))+44)) = aM
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 1))) = b(Y)
	*I(p.Add(a, u(c))) = 10189532
	*I(p.Add(a, v(u(c))+116)) = c + 120
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 111, 1))))
	*B(p.Add(a, v(u(c))+111)) = b(aT)
	return c
x:
	W = D
	goto y
v:
	aa = F
	goto w
t:
	ad = G
	goto u
r:
	ag = L
	goto s
p:
	ak = O
	goto q
n:
	an = P
	goto o
l:
	aq = R
	goto m
j:
	at = T
	goto k
}
func Fn25310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var x, S, c, L, N, T, U, V, E, W, r, O, X, l, n, Y i
	var Z, s, y, aa, ab, ac, ad, ae, d, z, af, ag, ah, ai, g, A i
	var aj, ak, al, o, q, am, an, t, C, ao, ap, aq, ar, as, e, F i
	var at, au, av, f, P, aw, G, ax, ay, az, H, aA, aB, aC, K, k i
	var aD, aE, aF, aG, h, aH, aI, aJ, aK, aL, aM, aN, aO, aP, Q i
	var aQ, D, aR, aS, aT, aU, aV, w, aW, aX, aY, R, aZ j
	_, _ = aK, aO
	x = l5
	S = m.G0
	c = S - 64
	m.G0 = c
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 304, 4)))
	if N == 0 {
		goto i
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	U = *I(p.Add(a, v(u(L))+128))
	base.MemoryCopy(m, T, U, N)
i:
	V = *I(p.Add(a, u(l1)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 356, 4)))
	if E == 0 {
		goto c
	}
	if E == 0 {
		goto c
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 236, 4)))
	base.MemoryFill(m, W, i(255), E)
c:
	r = l1 + 1776
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1776, 4)))
	if O == 0 {
		goto d
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 24, 4)))
	if X == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = 1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(c))+36)) = l1
	*I(p.Add(a, v(u(c))+40)) = c + 36
	aQ = *J(p.Add(a, v(u(c))+40))
	*J(p.Add(a, v(u(c))+16)) = aQ
	n = Fn25129(m, c+48, c+16)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		h = 0
		goto a
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	s = *I(p.Add(a, v(u(l))+4))
	y = Z - s
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 96, 1))))
	if ab != 1 {
		goto j
	}
	if u(y) < 104 {
		goto k
	}
	*I(p.Add(a, v(u(l))+4)) = s + 104
	d = s
l:
	if d == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = 9957064
	*I(p.Add(a, u(d))) = 10756024
	*I(p.Add(a, v(u(d))+4)) = l0
	D = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 8))) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(d+48)), 0, 8))) = D
	z = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d+56)), 0, 4))) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 4))) = l0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 97, 1))) = b(z)
	*B(p.Add(a, v(u(d))+96)) = b(x)
	*I(p.Add(a, v(u(d))+92)) = z
	*I(p.Add(a, v(u(d))+72)) = z
	*I(p.Add(a, v(u(d))+60)) = 9957380
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	*J(p.Add(a, v(u(d))+84)) = aR
	aS = *J(p.Add(a, u(n)))
	*J(p.Add(a, v(u(d))+76)) = aS
	af = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(d))+68)) = af
	K = d
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = 0
	k = K
b:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 8, 4)))
	aF = m.T0[aE].(func(*base.Module, i) i)(m, k)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		h = k
		goto a
	}
	if aF == 0 {
		Q = k
		goto m
	}
	aM = *I(p.Add(a, u(k)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4)))
	aO = m.T0[aN].(func(*base.Module, i) i)(m, k)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto g
	}
	Q = 0
m:
	m.G0 = c + 64
	return Q
a:
	aH = i(m.ExcTag)
	aZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if h == 0 {
		goto n
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	aK = m.T0[aJ].(func(*base.Module, i) i)(m, h)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto g
	}
n:
	{
		m.ExcTag = u(aH)
		m.ExcVals[0] = v(aZ)
		m.ExcPending = 1
	}
g:
	return 0
e:
	K = 0
	goto f
d:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1784, 4)))
	if ak != 0 {
		goto o
	}
	al = i(*B(p.Add(a, v(u(l1))+1780)))
	if al&1 == 0 {
		goto p
	}
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = 1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = l1
	*I(p.Add(a, v(u(c))+28)) = c + 36
	aV = *J(p.Add(a, v(u(c))+28))
	*J(p.Add(a, v(u(c))+8)) = aV
	q = Fn25129(m, c+48, c+8)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		h = 0
		goto a
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	t = *I(p.Add(a, v(u(o))+4))
	C = an - t
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 96, 1))))
	if ap != 1 {
		goto q
	}
	if u(C) < 112 {
		goto r
	}
	*I(p.Add(a, v(u(o))+4)) = t + 112
	e = t
s:
	if e == 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = 9957064
	*I(p.Add(a, u(e))) = 10756140
	*I(p.Add(a, v(u(e))+4)) = l0
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 4))) = l0
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 105, 1))) = b(F)
	*B(p.Add(a, v(u(e))+104)) = b(x)
	*I(p.Add(a, v(u(e))+100)) = F
	*J(p.Add(a, v(u(e))+92)) = w
	*I(p.Add(a, v(u(e))+68)) = r
	*I(p.Add(a, v(u(e))+60)) = 9957436
	*J(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(e+48)), 0, 8))) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(e+56)), 0, 4))) = F
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	*J(p.Add(a, v(u(e))+80)) = aW
	aX = *J(p.Add(a, u(q)))
	*J(p.Add(a, v(u(e))+72)) = aX
	k = e
	goto b
j:
	if u(y) < 48 {
		goto t
	}
	*I(p.Add(a, v(u(l))+4)) = s + 48
	g = s
u:
	if g == 0 {
		goto e
	}
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	A = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(n+12)), 0, 4))) = A
	aU = *J(p.Add(a, u(n)))
	*J(p.Add(a, v(u(n))+4)) = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 37, 1))) = b(A)
	*B(p.Add(a, v(u(g))+36)) = b(x)
	*I(p.Add(a, v(u(g))+32)) = A
	*J(p.Add(a, v(u(g))+24)) = aT
	*J(p.Add(a, v(u(g))+16)) = aU
	*I(p.Add(a, v(u(g))+12)) = A
	*I(p.Add(a, v(u(g))+4)) = l0
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(g))+8)) = aj
	*I(p.Add(a, u(g))) = 9957380
	K = g
	goto f
k:
	ac = Fn52150(m, l, 104)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		d = ac
		goto l
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		h = y
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ag = Fn52150(m, l, 48)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		g = ag
		goto u
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		h = y
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	k = 0
	goto b
p:
	ay = Fn25284(m, l0, l1, l2, l3, l4, l6)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		h = 0
		goto a
	}
	H = 0
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aB = Fn13925(m, l0, aA, ay, H, H)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		h = H
		goto a
	}
	k = aB
	goto b
q:
	if u(C) < 48 {
		goto v
	}
	*I(p.Add(a, v(u(o))+4)) = t + 48
	f = t
w:
	if f == 0 {
		goto h
	}
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 8)))
	R = 0
	*J(p.Add(a, v(u(q))+4)) = R
	P = q + 12
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	G = 0
	*I(p.Add(a, u(P))) = G
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 45, 1))) = b(G)
	*B(p.Add(a, v(u(f))+44)) = b(x)
	*I(p.Add(a, v(u(f))+40)) = G
	*J(p.Add(a, v(u(f))+32)) = R
	*J(p.Add(a, v(u(f))+16)) = aY
	*I(p.Add(a, v(u(f))+24)) = aw
	*I(p.Add(a, v(u(f))+4)) = l0
	*I(p.Add(a, u(f))) = 9957436
	*I(p.Add(a, v(u(f))+8)) = r
	ax = *I(p.Add(a, u(q)))
	*I(p.Add(a, v(u(f))+12)) = ax
	k = f
	goto b
r:
	aq = Fn52150(m, o, 112)
	a = m.M
	ar = m.ExcPending
	if ar == 0 {
		e = aq
		goto s
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		h = C
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	at = Fn52150(m, o, 48)
	a = m.M
	au = m.ExcPending
	if au == 0 {
		f = at
		goto w
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		h = C
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn27113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var K, aw, c, ax, k, ay, L, N, az, e, O, aA, l, aB, aC, P i
	var aD, Q, aE, aF, aG, aH, aI, R, S, r, d, T, h, U, V, aJ i
	var s, aK, aL, aM, n, W, aN, aO, aP, aQ, aR, X, aS, aT, Y, aU i
	var Z, aV, aW, aX, aY, t, aZ, aa, w, ab, ac, x, ad, f, a0, g i
	var a1, a2, ae, a3, a4, a5, a6, y, a7, af, a8, o, q, a9, ba, bb i
	var bc, ag, ah, ai, z, bd, A, be, bf, aj, ak, bg, C, bh, bi, bj i
	var D, E, F, al, am, an, ao, ap, G, aq, bk, ar, bl, bm, as, bn i
	var bo, bp, at, bq, br, bs, bt, bu, bv, bw, bx, by, bz, au, bA, bB i
	var bC, bD i
	var av, bE, bF j
	_ = bC
	K = 0
	aw = m.G0
	c = aw - 256
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(K)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 208, 4))) = K
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	k = Fn23848(m, c+16, l2, ax)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto c
	}
	L = 0
	*I(p.Add(a, v(u(c))+12)) = L
	*I(p.Add(a, v(u(c))+8)) = L
	N = 9359917
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	e = 0
	O = Fn27045(m, l0, N, N, l3, k, az, e, c+12, c+212, c+8, c+208, e, e, e, e, e, e)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if O != 0 {
		goto a
	}
	l = *I(p.Add(a, u(l1)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 364, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 120, 4)))
	if aB != aC {
		goto a
	}
	P = *I(p.Add(a, v(u(l))+320))
	if P != 0 {
		goto i
	}
	Q = 0
j:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 144, 4)))
	if Q != aE {
		goto a
	}
	aF = *I(p.Add(a, v(u(l))+332))
	if aF != 0 {
		goto a
	}
	aG = *I(p.Add(a, v(u(l))+324))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 148, 4)))
	if aG != aH {
		goto a
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	R = 0
	S = k + 112
	r = aI
k:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if d == 0 {
		goto l
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 88, 4)))
	if U != 0 {
		goto m
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 132, 4)))
	if V == 0 {
		goto n
	}
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 136, 1))))
	if aJ&1 == 0 {
		goto d
	}
n:
	if V == 0 {
		goto e
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 236, 4))) = k + 124
	Fn20794(m, c+236)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	m.G0 = c + 256
	return O
c:
	return 0
b:
	bB = i(m.ExcTag)
	bF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bC = Fn23857(m, k)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto c
	}
	{
		m.ExcTag = u(bB)
		m.ExcVals[0] = v(bF)
		m.ExcPending = 1
	}
	goto c
i:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 24, 4)))
	Q = aD
	goto j
e:
	bo = i(*B(p.Add(a, v(u(d))+100)))
	bp = *I(p.Add(a, v(u(h))+36))
	if (bo^bp)&1 != 0 {
		goto a
	}
	at = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	bq = *I(p.Add(a, v(u(d))+40))
	br = *I(p.Add(a, v(u(h))+4))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 112, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 32, 4)))
	bu = m.T0[bt].(func(*base.Module, i, i, i) i)(m, at, bq, br)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	if bu != 0 {
		goto a
	}
	bw = *I(p.Add(a, u(d)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 344, 4)))
	by = m.T0[bx].(func(*base.Module, i, i) i)(m, d, h)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	au = 1
	if by == au {
		R = au
		S = T
		r = r + 4
		goto k
	}
	goto a
o:
	C = *I(p.Add(a, v(u(c))+240))
	bh = *I(p.Add(a, v(u(c))+220))
	if C != bh {
		aq = 0
		goto p
	}
	bi = *I(p.Add(a, v(u(c))+236))
	bj = *I(p.Add(a, v(u(c))+216))
	D = 0
	if C == D {
		G = D
		goto f
	}
	E = bi
	F = bj
	al = C
q:
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	if am != an {
		goto r
	}
	ao = 1
	ap = al + -1
	if ap != 0 {
		E = E + ao
		F = F + ao
		al = ap
		goto q
	}
	G = D
f:
	aq = base.B2i32(G == 0)
p:
	bk = i(*B(p.Add(a, v(u(c))+232)))
	if bk != 1 {
		goto s
	}
	ar = 0
	*I(p.Add(a, v(u(c))+228)) = ar
	*B(p.Add(a, v(u(c))+232)) = b(ar)
	bl = *I(p.Add(a, v(u(c))+216))
	Fn9058(m, bl)
	a = m.M
s:
	bm = i(*B(p.Add(a, v(u(c))+252)))
	if bm != 1 {
		goto t
	}
	as = 0
	*I(p.Add(a, v(u(c))+248)) = as
	*B(p.Add(a, v(u(c))+252)) = b(as)
	bn = *I(p.Add(a, v(u(c))+236))
	Fn9058(m, bn)
	a = m.M
t:
	if aq == 0 {
		goto a
	}
	goto e
l:
	Z = *I(p.Add(a, v(u(l1))+4))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 424, 4)))
	aX = m.T0[aW].(func(*base.Module, i, i, i) i)(m, Z, l3, R)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	if aX != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 212, 4)))
	aZ = *I(p.Add(a, u(l1)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 372, 4)))
	if aa == 0 {
		goto u
	}
	if t == 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(c))+12))
	ab = 112
	ac = w + t*ab
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4)))
	ad = x + aa*ab
	f = x
v:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 4)))
	g = w
w:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(g+56)), 0, 4)))
	a2 = Fn9471(m, a0, a1)
	a = m.M
	if a2 == 0 {
		goto x
	}
	ae = g + 112
	if u(ae) < u(ac) {
		g = ae
		goto w
	}
	goto a
y:
	if s == 0 {
		goto a
	}
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 252, 1))) = b(n)
	*I(p.Add(a, v(u(c))+248)) = n
	W = 15060140
	*I(p.Add(a, v(u(c))+244)) = W
	av = 0
	*J(p.Add(a, v(u(c))+236)) = av
	*B(p.Add(a, v(u(c))+232)) = b(n)
	*I(p.Add(a, v(u(c))+228)) = n
	*I(p.Add(a, v(u(c))+224)) = W
	*J(p.Add(a, v(u(c))+216)) = av
	Fn28094(m, s, l0, c+236)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto g
	}
	aO = *I(p.Add(a, v(u(h))+88))
	Fn28094(m, aO, l0, c+216)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto g
	}
	goto o
d:
	*I(p.Add(a, u(c))) = 130830
	Fn52178(m, 3106, 0, c)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	goto a
m:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 132, 4)))
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 136, 1))))
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 40, 1))))
	if base.B2i32(s != 0)&(aK^1) != aL {
		goto y
	}
	goto d
g:
	aQ = i(m.ExcTag)
	bE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 232, 1))))
	if aR != 1 {
		goto z
	}
	X = 0
	*I(p.Add(a, v(u(c))+228)) = X
	*B(p.Add(a, v(u(c))+232)) = b(X)
	aS = *I(p.Add(a, v(u(c))+216))
	Fn9058(m, aS)
	a = m.M
z:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 252, 1))))
	if aT != 1 {
		goto A
	}
	Y = 0
	*I(p.Add(a, v(u(c))+248)) = Y
	*B(p.Add(a, v(u(c))+252)) = b(Y)
	aU = *I(p.Add(a, v(u(c))+236))
	Fn9058(m, aU)
	a = m.M
A:
	{
		m.ExcTag = u(aQ)
		m.ExcVals[0] = v(bE)
		m.ExcPending = 1
	}
	goto b
h:
	bg = 1
	*B(p.Add(a, u(l4))) = b(bg)
	goto a
u:
	if t != 0 {
		goto a
	}
	goto h
B:
	z = w
C:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 56, 4)))
	A = x
D:
	be = *I(p.Add(a, base.MemoryEA(m, v(u(A+56)), 0, 4)))
	bf = Fn9471(m, be, bd)
	a = m.M
	if bf == 0 {
		goto E
	}
	aj = A + 112
	if u(ad) <= u(aj) {
		goto a
	}
	A = aj
	goto D
x:
	a3 = *I(p.Add(a, v(u(f))+32))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(g+32)), 0, 4)))
	if a3 != a4 {
		goto a
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(g+4)), 0, 4)))
	a6 = *I(p.Add(a, v(u(f))+4))
	if (a5^a6)&11699 != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(f))+12))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(g+12)), 0, 4)))
	if y != a7 {
		goto a
	}
	if y == 0 {
		goto F
	}
	af = *I(p.Add(a, v(u(f))+52))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(g+52)), 0, 4)))
	o = a8 + 16
	q = af
G:
	a9 = i(*H(p.Add(a, base.MemoryEA(m, v(u(q+12)), 0, 2))))
	ba = i(*H(p.Add(a, base.MemoryEA(m, v(u(o+-4)), 0, 2))))
	if a9 != ba {
		goto a
	}
	bb = i(*H(p.Add(a, base.MemoryEA(m, v(u(q+16)), 0, 2))))
	bc = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))))
	if bb+-1 != bc {
		goto a
	}
	ag = 24
	ah = q + ag
	if u(ah) < u(af+y*24) {
		o = o + ag
		q = ah
		goto G
	}
F:
	ai = f + 112
	if u(ai) < u(ad) {
		f = ai
		goto v
	}
	goto B
E:
	ak = z + 112
	if u(ak) < u(ac) {
		z = ak
		goto C
	}
	goto h
r:
	G = am - an
	goto f
}
func Fn27358(m *base.Module, l0 int32) {
	var az u
	a := m.M
	var aA, c, aB, aC, aD, aE, l, aF, H, aG, aH, aI, aJ, aK, aL, aM i
	var aN, aO, T, V, aP, aQ, q, aR, W, aS, aT, aU, aV, aW, d, h i
	var aX, aY, K, X, aZ, a0, a1, a2, a3, a4, a5, a6, a7, y, a8, Y i
	var a9, Z, ba, bb, bc, bd, be, bf, bg, e, bh, bi, aa, z, bj, ab i
	var bk, ac, bl, bm, r, g, ad, bn, A, bo, ae, af, n, w, bp, L i
	var bq, br, C, bs, ag, bt, ah, bu, D, bv, ai, bw, aj, bx, by, bz i
	var ak, bA, al, am, an, bB, bC, s, ao, bD, bE, bF, bG, t, ap, bH i
	var bI, bJ, bK, E, o, aq, bL, N, ar, as, O, bM, at, G, bN, P i
	var bO, bP, au, x, bQ, av, Q, aw, R, bR, bS i
	var bT, bU, bV, bW, bX j
	var ax, ay f
	_, _, _, _, _, _, _, _, _, _ = aB, aR, aV, aZ, a2, a8, bj, bs, bv, bS
	aA = m.G0
	c = aA - 80
	m.G0 = c
	aB = Fn9563(m, 17906928, 0)
	a = m.M
	aC = *I(p.Add(a, base.MemoryEA(m, 0, 17906964, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = Fn9782(m, c+16, aD, aE)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	H = Fn27360(m, aC, l)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto q
	}
	aL = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aL {
		goto r
	}
	aM = *I(p.Add(a, u(l)))
	aN = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, aM, aN&2147483647)
	a = m.M
r:
	if H == 0 {
		goto d
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	T = aO + -1
	*I(p.Add(a, v(u(l0))+44)) = T
	V = 0
	aP = *I(p.Add(a, k[13]))
	aQ = m.G0
	q = aQ - 16
	m.G0 = q
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	Fn27381(m, q+4, aP, H)
	a = m.M
	W = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	*I(p.Add(a, v(u(q))+4)) = V
	if W == V {
		goto s
	}
	Fn27363(m, q+8, W)
	a = m.M
s:
	m.G0 = q + 16
	if T != 0 {
		goto t
	}
	aS = 0
	aT = *I(p.Add(a, k[13]))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 20, 4)))
	*B(p.Add(a, k[14])) = b(base.B2i32(aU != aS))
e:
	au = 17906928
u:
	az++
	if az&16383 == 0 {
		base.SpinRelax()
	}
	x = *I(p.Add(a, base.MemoryEA(m, 17906928, 0, 4)))
	bQ = *I(p.Add(a, base.MemoryEA(m, 17906928, 4, 4)))
	av = 0
	Q = x & 2147483647
	if Q == 1 {
		goto v
	}
	aw = x + -1
w:
	if Q == 2147483647 {
		goto x
	}
	R = aw
y:
	bR = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, au, i(0), 4))), base.Ui32(x), base.Ui32(R)))
	if x != bR {
		goto u
	}
	if R != 0 {
		goto d
	}
	if bQ != 0 {
		goto z
	}
	if -1 < x {
		goto d
	}
z:
	bS = Fn9368(m, au, Q)
	a = m.M
d:
	m.G0 = c + 80
	return
q:
	aH = i(m.ExcTag)
	bT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aI = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aI {
		goto A
	}
	aJ = *I(p.Add(a, u(l)))
	aK = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, aJ, aK&2147483647)
	a = m.M
A:
	{
		m.ExcTag = u(aH)
		m.ExcVals[0] = v(bT)
		m.ExcPending = 1
	}
a:
	return
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = l0
	aV = Fn9423(m, c+16, 32, 1017350, c)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	d = *I(p.Add(a, k[13]))
	h = Fn27362(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = 0
	aY = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 1))) = b(aY)
	*I(p.Add(a, v(u(c))+56)) = d + 16
	*I(p.Add(a, v(u(c))+52)) = h
	K = c + 56
	X = h + 8
	aZ = Fn9646(m, X, c+16)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4))) = l0
C:
	a5 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 1))) = b(a5)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8))) = 1
	*J(p.Add(a, v(u(c))+64)) = 4
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 19, 1))))
	a8 = base.B2i32(y < 0)
	if y < 0 {
		goto D
	}
	Y = X
E:
	a9 = *I(p.Add(a, v(u(h))+12))
	if y < 0 {
		goto F
	}
	Z = y
G:
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	m.T0[ba].(func(*base.Module, i, i, i, i, i))(m, a6, Y, Z, c+72, c+64)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	bW = *J(p.Add(a, v(u(c))+72))
	*U(p.Add(a, v(u(h))+4)) = u(bW)
	e = *I(p.Add(a, v(u(c))+52))
	*J(p.Add(a, v(u(c))+72)) = 1
	*J(p.Add(a, v(u(c))+64)) = 4
	bh = *I(p.Add(a, v(u(d))+24))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	aa = e + 8
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 19, 1))))
	bj = base.B2i32(z < 0)
	if z < 0 {
		goto H
	}
	ab = aa
I:
	bk = *I(p.Add(a, v(u(e))+12))
	if z < 0 {
		goto J
	}
	ac = z
K:
	bl = *I(p.Add(a, v(u(d))+28))
	m.T0[bl].(func(*base.Module, i, i, i, i, i))(m, bh, ab, ac, c+72, c+64)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto f
	}
	r = *I(p.Add(a, v(u(c))+72))
	*I(p.Add(a, v(u(e))+4)) = r
	g = *I(p.Add(a, v(u(d))+4))
	if g == 0 {
		goto c
	}
	ad = base.I32_popcnt(g)
	if 1 < u(ad) {
		goto L
	}
	A = (g + -1) & r
g:
	bo = *I(p.Add(a, u(d)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(bo+A<<2)), 0, 4)))
	if ae == 0 {
		goto c
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	if af == 0 {
		goto c
	}
	n = af
M:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if w == r {
		goto N
	}
	if 1 < u(ad) {
		goto O
	}
	L = w & (g + -1)
h:
	if L == A {
		goto i
	}
c:
	ax = *F(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	bA = *I(p.Add(a, v(u(d))+20))
	ay = base.F32_convert_i32_u(bA + 1)
	if g == 0 {
		goto P
	}
	if base.F32_lt(base.F32_mul(ax, base.F32_convert_i32_u(g)), ay) == 0 {
		goto Q
	}
P:
	al = g<<1 | (base.B2i32(u(g) < 3) | base.B2i32(g&(g+-1) != 0))
	am = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(ay, ax)))
	if u(am) < u(al) {
		goto R
	}
	an = am
S:
	Fn27364(m, d, an)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto f
	}
Q:
	E = *I(p.Add(a, v(u(e))+4))
	o = *I(p.Add(a, v(u(d))+4))
	aq = base.I32_popcnt(o)
	if 1 < u(aq) {
		goto T
	}
	N = (o + -1) & E
j:
	ar = *I(p.Add(a, u(d)))
	as = ar + N<<2
	O = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	if O != 0 {
		goto U
	}
	bM = *I(p.Add(a, v(u(d))+12))
	*I(p.Add(a, u(e))) = bM
	*I(p.Add(a, v(u(d))+12)) = e
	*I(p.Add(a, u(as))) = d + 12
	at = *I(p.Add(a, u(e)))
	if at == 0 {
		goto k
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 4, 4)))
	if 1 < u(aq) {
		goto V
	}
	P = G & (o + -1)
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(ar+P<<2)), 0, 4))) = e
k:
	bP = *I(p.Add(a, v(u(d))+20))
	*I(p.Add(a, v(u(d))+20)) = bP + 1
	goto e
b:
	bc = i(m.ExcTag)
	bV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = 0
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 1))))
	if bd != 1 {
		goto W
	}
	be = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 19, 1))))
	if -1 < be {
		goto m
	}
	bf = *I(p.Add(a, v(u(h))+8))
	bg = *I(p.Add(a, v(u(h))+16))
	Fn9018(m, bf, bg&2147483647)
	a = m.M
m:
	Fn9058(m, h)
	a = m.M
X:
	{
		m.ExcTag = u(bc)
		m.ExcVals[0] = v(bV)
		m.ExcPending = 1
	}
	goto a
B:
	a1 = i(m.ExcTag)
	bU = j(m.ExcVals[0])
	m.ExcPending = 0
	if a1 != 0 {
		m.ExcPending = 1
		goto b
	}
	m.G0 = c
	a2 = Fn9042(m, i(bU))
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	Fn9043(m)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	goto C
D:
	Y = a7
	goto E
F:
	Z = a9
	goto G
W:
	if h == 0 {
		goto X
	}
	goto m
Y:
	t = *I(p.Add(a, v(u(c))+52))
	ap = 0
	*I(p.Add(a, v(u(c))+52)) = ap
	if t == ap {
		goto e
	}
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 1))))
	if bH != 1 {
		goto Z
	}
	bI = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 19, 1))))
	if -1 < bI {
		goto n
	}
	bJ = *I(p.Add(a, v(u(t))+8))
	bK = *I(p.Add(a, v(u(t))+16))
	Fn9018(m, bJ, bK&2147483647)
	a = m.M
n:
	Fn9058(m, t)
	a = m.M
aa:
	goto e
f:
	bC = i(m.ExcTag)
	bX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	ao = 0
	*I(p.Add(a, v(u(c))+52)) = ao
	if s == ao {
		goto o
	}
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 1))))
	if bD != 1 {
		goto ab
	}
	bE = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 19, 1))))
	if -1 < bE {
		goto p
	}
	bF = *I(p.Add(a, v(u(s))+8))
	bG = *I(p.Add(a, v(u(s))+16))
	Fn9018(m, bF, bG&2147483647)
	a = m.M
p:
	Fn9058(m, s)
	a = m.M
o:
	{
		m.ExcTag = u(bC)
		m.ExcVals[0] = v(bX)
		m.ExcPending = 1
	}
	goto a
H:
	ab = bi
	goto I
J:
	ac = bk
	goto K
L:
	if u(r) < u(g) {
		A = r
		goto g
	}
	bn = base.I32_rem_u_s(r, g)
	A = bn
	goto g
i:
	ak = *I(p.Add(a, u(n)))
	if ak != 0 {
		n = ak
		goto M
	}
	goto c
N:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 19, 1))))
	bs = base.B2i32(C < 0)
	if C < 0 {
		goto ac
	}
	ag = n + 8
ad:
	bt = *I(p.Add(a, v(u(n))+12))
	if C < 0 {
		goto ae
	}
	ah = C
af:
	bu = *I(p.Add(a, v(u(e))+8))
	D = i(*S(p.Add(a, v(u(e))+19)))
	bv = base.B2i32(D < 0)
	if D < 0 {
		goto ag
	}
	ai = aa
ah:
	bw = *I(p.Add(a, v(u(e))+12))
	if D < 0 {
		goto ai
	}
	aj = D
aj:
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	by = m.T0[bx].(func(*base.Module, i, i, i, i, i) i)(m, bq, ag, ah, ai, aj)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto f
	}
	if by == 0 {
		goto Y
	}
	goto i
O:
	if u(w) < u(g) {
		L = w
		goto h
	}
	bp = base.I32_rem_u_s(w, g)
	L = bp
	goto h
ac:
	ag = br
	goto ad
ae:
	ah = bt
	goto af
ag:
	ai = bu
	goto ah
ai:
	aj = bw
	goto aj
R:
	an = al
	goto S
ab:
	if s == 0 {
		goto o
	}
	goto p
Z:
	if t == 0 {
		goto aa
	}
	goto n
T:
	if u(E) < u(o) {
		N = E
		goto j
	}
	bL = base.I32_rem_u_s(E, o)
	N = bL
	goto j
U:
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	*I(p.Add(a, u(e))) = bO
	*I(p.Add(a, u(O))) = e
	goto k
V:
	if u(G) < u(o) {
		P = G
		goto l
	}
	bN = base.I32_rem_u_s(G, o)
	P = bN
	goto l
v:
	aw = av
	goto w
x:
	R = av
	goto y
}
func Fn28332(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, ar, c, e, L, N, O, x, as, at, au, av, aw, ax, ay, q i
	var y, az, aA, aB, aC, l, z, r, aD, P, Q, aE, aF, aG, d, aH i
	var aI, aJ, R, S, T, U, aK, A, V, aL, C, aM, aN, n, aO, aP i
	var aQ, W, aR, aS, s, D, o, f, aT, E, X, Y, t, aU, Z, aV i
	var aW, aX, aY, aZ, aa, a0, ab, ac, a1, a2, ad, a3, ae, af, a4, a5 i
	var ag, a6, ah, ai, a7, aj, F, a8, ak, a9, ba, bb, bc, bd, be, bf i
	var bg, g, bh, bi, bj, bk, bl, bm, bn, bo, bp, al, bq, am, br, bs i
	var bt, bu, w, bv, an, bw, ao, bx, by i
	var ap, G, bz, bA, aq, bB, bC, bD j
	_, _, _, _ = aI, aW, bm, bt
	K = 0
	ap = 0
	ar = m.G0
	c = ar - 2208
	m.G0 = c
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 1432, 8)))
	bz = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
	*J(p.Add(a, v(u(l1))+1432)) = bz
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2184)), 0, 8))) = ap
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 2176, 8))) = ap
	*I(p.Add(a, v(u(c))+2172)) = -1
	*H(p.Add(a, v(u(c))+2044)) = h(K)
	e = c + 2180
	L = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if L == K {
		goto m
	}
	Fn9058(m, L)
	a = m.M
	*I(p.Add(a, u(e))) = 0
m:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if N == 0 {
		goto n
	}
	Fn9058(m, N)
	a = m.M
	*I(p.Add(a, v(u(e))+4)) = 0
n:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if O == 0 {
		goto o
	}
	Fn9058(m, O)
	a = m.M
	*I(p.Add(a, v(u(e))+8)) = 0
o:
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 8))) = 12884901889
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2204, 1))) = b(x)
	*B(p.Add(a, v(u(c))+2040)) = b(x)
	*I(p.Add(a, v(u(c))+2036)) = x
	*I(p.Add(a, v(u(c))+2032)) = 15060140
	*J(p.Add(a, v(u(c))+2024)) = 0
	if l2 == 0 {
		goto p
	}
	as = *I(p.Add(a, v(u(l0))+28))
	at = *I(p.Add(a, v(u(l0))+32))
	au = Fn28764(m, c+2024, as, at)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	if au == 0 {
		goto g
	}
q:
	*J(p.Add(a, v(u(l1))+1432)) = G
	w = 1
e:
	bv = i(*B(p.Add(a, v(u(c))+2040)))
	if bv != 1 {
		goto r
	}
	an = 0
	*I(p.Add(a, v(u(c))+2036)) = an
	*B(p.Add(a, v(u(c))+2040)) = b(an)
	bw = *I(p.Add(a, v(u(c))+2024))
	Fn9058(m, bw)
	a = m.M
r:
	ao = *I(p.Add(a, u(e)))
	if ao == 0 {
		goto s
	}
	Fn9058(m, ao)
	a = m.M
	bx = *I(p.Add(a, v(u(e))+4))
	Fn9058(m, bx)
	a = m.M
	by = *I(p.Add(a, v(u(e))+8))
	Fn9058(m, by)
	a = m.M
s:
	m.G0 = c + 2208
	return w
t:
	*I(p.Add(a, v(u(l1))+1024)) = aG
	bt = Fn25468(m, d)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto u
	}
	w = g
	goto e
b:
	bo = i(m.ExcTag)
	bD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2040, 1))))
	if bp != 1 {
		goto v
	}
	al = 0
	*I(p.Add(a, v(u(c))+2036)) = al
	*B(p.Add(a, v(u(c))+2040)) = b(al)
	bq = *I(p.Add(a, v(u(c))+2024))
	Fn9058(m, bq)
	a = m.M
v:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if am == 0 {
		goto w
	}
	Fn9058(m, am)
	a = m.M
	br = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn9058(m, br)
	a = m.M
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	Fn9058(m, bs)
	a = m.M
w:
	{
		m.ExcTag = u(bo)
		m.ExcVals[0] = v(bD)
		m.ExcPending = 1
	}
u:
	return 0
g:
	ay = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, v(u(c))+2028))
	y = *I(p.Add(a, v(u(c))+2024))
	if y != 0 {
		goto x
	}
	l = q
	z = 0
h:
	r = Fn52155(m, ay, z, l)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+4)) = r
	if r != 0 {
		goto y
	}
	P = 0
z:
	*I(p.Add(a, v(u(l0))+8)) = P
	Q = 1
	if r == 0 {
		w = Q
		goto e
	}
	aE = Fn25465(m, c+2048, l1, r, l)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	if aE == 0 {
		goto A
	}
	*J(p.Add(a, v(u(l1))+1432)) = G
	w = Q
	goto e
p:
	aw = Fn28331(m, l0, l1, c+2024)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	if aw != 0 {
		goto q
	}
	goto g
x:
	az = *I(p.Add(a, v(u(c))+2036))
	if u(az) <= u(q) {
		l = q
		z = y
		goto h
	}
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(y+q)), 0, 1))) = b(aA)
	aB = *I(p.Add(a, v(u(c))+2028))
	aC = *I(p.Add(a, v(u(c))+2024))
	l = aB
	z = aC
	goto h
y:
	P = l
	goto z
A:
	aG = *I(p.Add(a, v(u(l1))+1024))
	d = Fn25539(m, c+528)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l1))+1024)) = d
	aI = Fn25475(m, l1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	R = *I(p.Add(a, v(u(l1))+1072))
	S = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l1))+1072)) = S
	T = *I(p.Add(a, v(u(l1))+1076))
	U = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l1))+1076)) = U
	Fn61439(m, S, U)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	A = 0
	*I(p.Add(a, v(u(c))+524)) = A
	*I(p.Add(a, v(u(c))+4)) = 10831728
	*I(p.Add(a, v(u(c))+8)) = A
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6944, 4)))
	if V == A {
		goto B
	}
	*I(p.Add(a, v(u(c))+8)) = V
B:
	aL = *I(p.Add(a, v(u(l1))+v(k[15])))
	C = 0
	*I(p.Add(a, v(u(l1))+v(k[15]))) = C
	aM = *I(p.Add(a, v(u(l1))+v(k[16])))
	*I(p.Add(a, v(u(l1))+v(k[16]))) = C
	aN = *I(p.Add(a, v(u(l1))+v(k[17])))
	*I(p.Add(a, v(u(l1))+v(k[17]))) = C
	*I(p.Add(a, v(u(l1))+v(k[11]))) = c + 4
	n = Fn28337(m, l1, l0+12, l0+20, l0+80, l0+88, l0+96)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if n != 0 {
		goto C
	}
	W = 0
D:
	*I(p.Add(a, v(u(l1))+v(k[15]))) = aL
	*I(p.Add(a, v(u(l1))+v(k[17]))) = aN
	*I(p.Add(a, v(u(l1))+v(k[16]))) = aM
	*J(p.Add(a, v(u(l1))+1432)) = G
	aR = *I(p.Add(a, v(u(l1))+v(k[11])))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 4, 4)))
	*I(p.Add(a, v(u(l1))+v(k[11]))) = aS
	s = 1
	if n == 0 {
		g = s
		goto d
	}
	D = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if 29 < o {
		goto E
	}
	switch o + -1 {
	case 0, 4, 5:
		goto f
	default:
		f = D
	case 3:
		goto i
	case 6:
		goto j
	}
c:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 972, 4)))
	switch aT + -1 {
	case 0:
		goto F
	case 1:
		goto G
	default:
		E = f
	}
k:
	X = *I(p.Add(a, v(u(d))+68))
	if X == 0 {
		goto l
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 132, 4)))
	if Y == 0 {
		goto l
	}
	t = Y
H:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 436, 4)))
	if aU < 6 {
		goto I
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 624, 1))) = b(E)
I:
	Z = *I(p.Add(a, u(t)))
	if Z != 0 {
		t = Z
		goto H
	}
l:
	if W == 0 {
		goto J
	}
	aV = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 1))) = b(aV)
	*I(p.Add(a, u(c))) = c + 12
	aW = Fn9423(m, l0+177, 512, 202486, c)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	g = 0
d:
	Fn25478(m, d)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1084, 4)))
	Fn23201(m, bi)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+1076)) = T
	*I(p.Add(a, v(u(l1))+1072)) = R
	*I(p.Add(a, v(u(d))+1084)) = 0
	Fn61439(m, R, T)
	a = m.M
	bk = m.ExcPending
	if bk == 0 {
		goto t
	}
a:
	bl = i(m.ExcTag)
	bC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bm = Fn25468(m, d)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	{
		m.ExcTag = u(bl)
		m.ExcVals[0] = v(bC)
		m.ExcPending = 1
	}
	goto b
C:
	aP = Fn26114(m, l1, c+2044, n)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	W = aP
	goto D
j:
	f = 4
	goto c
i:
	f = 2
	goto c
f:
	f = 1
	goto c
E:
	switch o + -30 {
	case 0:
		goto f
	case 1:
		f = D
		goto c
	case 2:
		goto K
	default:
	}
	if u(o+-40) < 2 {
		goto f
	}
	switch o + -74 {
	case 0:
		goto j
	case 1:
		goto i
	default:
		f = D
		goto c
	}
K:
	f = 7
	goto c
F:
	E = f | 4
	goto k
G:
	E = f | 2
	goto k
J:
	if l2 != 0 {
		goto L
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1084, 4)))
	F = aY
M:
	*I(p.Add(a, v(u(d))+1084)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4))) = F
	aq = 0
	bB = *J(p.Add(a, v(u(l0))+48))
	Fn23234(m, F, aq, aq, d+1120, bB)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ak = *I(p.Add(a, v(u(l0))+172))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 20, 4)))
	bb = m.T0[ba].(func(*base.Module, i, i) i)(m, n, ak+1300)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 1424, 4))) = bb
	bd = *I(p.Add(a, v(u(l0))+172))
	be = *I(p.Add(a, v(u(l0))+56))
	bf = *I(p.Add(a, v(u(l0))+60))
	Fn23235(m, bd, be, bf)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	g = 0
	goto d
L:
	aZ = *I(p.Add(a, u(l0)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1088, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 4)))
	ac = Fn52155(m, aZ, a0, ab)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if ac == 0 {
		g = s
		goto d
	}
	a2 = *I(p.Add(a, u(l0)))
	ad = *I(p.Add(a, v(u(d))+1084))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 276, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 280, 4)))
	af = Fn52155(m, a2, a3, ae)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if af == 0 {
		g = s
		goto d
	}
	a5 = *I(p.Add(a, u(l0)))
	ag = *I(p.Add(a, v(u(d))+1084))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 284, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 288, 4)))
	ai = Fn52155(m, a5, a6, ah)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if ai == 0 {
		g = s
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4))) = ab
	*I(p.Add(a, v(u(l0))+136)) = ac
	*I(p.Add(a, v(u(l0))+40)) = ah
	*I(p.Add(a, v(u(l0))+36)) = ai
	*I(p.Add(a, v(u(l0))+32)) = ae
	*I(p.Add(a, v(u(l0))+28)) = af
	aj = *I(p.Add(a, v(u(d))+1084))
	bA = *J(p.Add(a, base.MemoryEA(m, v(u(aj)), 1276, 8)))
	*J(p.Add(a, v(u(l0))+104)) = base.I64_rotl(bA, j(32))
	F = aj
	goto M
}
func Fn30878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var L, bd, c, A, aa, be, bf, bg, bh, C, e, bi, bj, w, ab, N i
	var O, g, f, bk, bl, bm, bn, bo, bp, ac, bq, br, ad, bs, bt, ae i
	var af, bu, bv, ag, ah, ai, P, bw, aj, ak, Q, al, bx, by, bz, am i
	var bA, bB, an, ao, ap, bC, aq, bD, bE, bF, bG, bH, bI, bJ, bK, ar i
	var h, as, bL, at, au, bM, bN, bO, bP, av, k, aw, bQ, ax, ay, bR i
	var bS, bT, bU, bV, bW, bX, az, l, aA, bY, aB, aC, aD, bZ, b0, b1 i
	var b2, aE, n, aF, b3, aG, R, S, H, aH, T, E, b4, b5, y, b6 i
	var aI, b7, b8, aJ, aK, b9, ca, F, cb, cc, cd, ce, cf, cg, U, aL i
	var ch, ci, cj, ck, cl, cm, cn, co, aM, o, aN, cp, aO, aP, cq, cr i
	var cs, ct, aQ, q, aR, cu, aS, aT, cv, cw, cx, cy, cz, cA, cB, aU i
	var r, aV, cC, aW, aX, aY, cD, cE, cF, cG, aZ, s, a0, cH, a1, V i
	var K, W, X, G, cI, cJ, x, Y, cK, cL, cM, cN, a2, cO, a3, cP i
	var cQ, a4, a5, a6, a7, a8, z, a9, ba, cR, bb, bc, cS, t i
	var Z, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7 j
	var c8, c9, da, db, dc j
	var dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds d
	L = 0
	bd = m.G0
	c = bd - 208
	m.G0 = c
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 32, 4)))
	if A == L {
		t = L
		goto a
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 96, 1))))
	if be != 1 {
		goto l
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	bg = *I(p.Add(a, v(u(aa))+72))
	if bf == bg {
		goto m
	}
l:
	bh = Fn30960(m, l0)
	a = m.M
	if base.B2i32(bh == 2) == 0 {
		t = L
		goto a
	}
m:
	C = 0
	e = c + 184
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	w = l3 + 32
	ab = Fn30960(m, l0)
	a = m.M
	N = base.B2i32(ab == 2)
	O = 0
	Z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = Z
	*J(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 8))) = Z
	*J(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 8))) = Z
	g = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 208, 4)))
	f = *I(p.Add(a, v(u(w))+204))
	bk = *I(p.Add(a, v(u(w))+180))
	bl = *I(p.Add(a, v(u(w))+184))
	if bk|bl != 0 {
		goto n
	}
	bm = *I(p.Add(a, u(w)))
	if bm != 2 {
		goto o
	}
	*I(p.Add(a, u(e))) = 2
	bn = i(*B(p.Add(a, v(u(w))+169)))
	if bn != 0 {
		goto p
	}
	*I(p.Add(a, v(u(e))+4)) = 2
	bo = Fn29628(m, f, N)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = bo
	bp = Fn29628(m, g, O)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = bp
	ac = l3 + 40
	bq = Fn29294(m, bi, ac)
	a = m.M
	*B(p.Add(a, v(u(e))+8)) = b(bq)
	br = Fn29294(m, bj, ac)
	a = m.M
	ad = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 23, 1))) = b(base.B2i32(g != ad))
	*B(p.Add(a, v(u(e))+21)) = b(base.B2i32(f != ad))
	*B(p.Add(a, v(u(e))+10)) = b(br)
e:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 201, 1))))
	al = *I(p.Add(a, u(l0)))
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 96, 1))))
	if bx != 1 {
		F = 0
		goto b
	}
	by = *I(p.Add(a, v(u(l0))+4))
	bz = *I(p.Add(a, v(u(al))+72))
	if by != bz {
		F = 0
		goto b
	}
	am = 0
	bA = i(*B(p.Add(a, v(u(e))+8)))
	if bA&1 == am {
		F = am
		goto b
	}
	bB = i(*B(p.Add(a, v(u(e))+10)))
	if bB&1 != 0 {
		F = 0
		goto b
	}
	cT = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = cT
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 10841320
	cU = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = cU
	base.MemoryCopy(m, c+40, l2+24, i(144))
	an = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 4))) = an
	ao = 1
	*I(p.Add(a, v(u(c))+112)) = ao
	if Q&ao == an {
		goto q
	}
	*I(p.Add(a, v(u(c))+120)) = 1
	ap = 4
	*I(p.Add(a, v(u(c))+56)) = ap
	bC = i(*B(p.Add(a, v(u(e))+11)))
	if bC != 0 {
		goto r
	}
	aq = ap
s:
	*I(p.Add(a, v(u(c))+40)) = aq
t:
	cV = *J(p.Add(a, v(u(l3))+48))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = cV
	cW = *J(p.Add(a, base.MemoryEA(m, v(u(l3+56)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = cW
	aK = 96
	cX = *J(p.Add(a, base.MemoryEA(m, v(u(l3+aK)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8))) = cX
	cY = *J(p.Add(a, base.MemoryEA(m, v(u(l3+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aK)), 0, 8))) = cY
	cZ = *J(p.Add(a, base.MemoryEA(m, v(u(l3+120)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = cZ
	c0 = *J(p.Add(a, base.MemoryEA(m, v(u(l3+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = c0
	b9 = 0
	*B(p.Add(a, v(u(c))+116)) = b(b9)
	c1 = *J(p.Add(a, v(u(l3))+88))
	*J(p.Add(a, v(u(c))+80)) = c1
	c2 = *J(p.Add(a, v(u(l3))+112))
	*J(p.Add(a, v(u(c))+144)) = c2
	Fn30884(m, l5, c+16)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto f
	}
	F = 1
b:
	cb = Fn30960(m, l0)
	a = m.M
	if base.B2i32(cb == 2) == 0 {
		t = C
		goto a
	}
	if A == 1 {
		goto u
	}
	cc = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 21, 1))))
	if cc != 1 {
		t = C
		goto a
	}
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 1))))
	if cd&1 == 0 {
		goto g
	}
	t = C
a:
	m.G0 = c + 208
	return t
n:
	ai = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 10, 1))) = b(base.B2i32(g == ai))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(f == ai))
	P = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))) = b(base.B2i32(g == P))
	bw = base.B2i32(f == P)
	*B(p.Add(a, v(u(e))+9)) = b(bw)
	*I(p.Add(a, v(u(e))+4)) = 1
	if f == P {
		goto v
	}
	aj = 1
w:
	if ab == 2 {
		goto x
	}
	ak = 1
y:
	*I(p.Add(a, u(e))) = ak
	goto e
o:
	bu = Fn29628(m, f, N)
	a = m.M
	*I(p.Add(a, u(e))) = bu
	bv = Fn29628(m, g, O)
	a = m.M
	ag = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 10, 1))) = b(base.B2i32(g == ag))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(f == ag))
	*I(p.Add(a, v(u(e))+4)) = bv
	ah = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))) = b(base.B2i32(g == ah))
	*B(p.Add(a, v(u(e))+9)) = b(base.B2i32(f == ah))
	goto e
p:
	bs = Fn29628(m, g, O)
	a = m.M
	*I(p.Add(a, v(u(e))+4)) = bs
	bt = Fn29628(m, f, N)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = 2
	*I(p.Add(a, v(u(e))+12)) = bt
	ae = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 1))) = b(base.B2i32(f != ae))
	af = -1
	*B(p.Add(a, v(u(e))+21)) = b(base.B2i32(f != af))
	*B(p.Add(a, v(u(e))+11)) = b(base.B2i32(g != af))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(g != ae))
	goto e
v:
	aj = 3
	goto w
x:
	ak = aj
	goto y
q:
	bD = i(*B(p.Add(a, v(u(e))+11)))
	if bD != 1 {
		goto z
	}
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if bF != 0 {
		goto A
	}
	bG = *I(p.Add(a, v(u(l1))+12))
	Fn30937(m, l1, bG, l1+16)
	a = m.M
	bH = 1
	*B(p.Add(a, v(u(l1))+32)) = b(bH)
A:
	bI = *I(p.Add(a, v(u(l1))+16))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	bK = m.G0
	ar = 32
	h = bK - ar
	m.G0 = h
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8))) = 4607182418800017408
	as = h + 24
	dd = Fn29585(m, bE, bI+-24, bJ, as)
	a = m.M
	*D(p.Add(a, v(u(h))+16)) = dd
	*J(p.Add(a, v(u(h))+8)) = 0
	bL = Fn29574(m, h+16, h+8, as)
	a = m.M
	de = *D(p.Add(a, v(u(h))+16))
	m.G0 = h + ar
	if base.F64_gt(de, d(0)) != 0 {
		goto B
	}
	at = -1
C:
	if bL != 0 {
		goto D
	}
	au = at
E:
	bM = *I(p.Add(a, v(u(l1))+8))
	bN = *I(p.Add(a, v(u(l1))+12))
	bO = *I(p.Add(a, v(u(l0))+12))
	bP = m.G0
	av = 32
	k = bP - av
	m.G0 = k
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 8))) = 4607182418800017408
	aw = k + 24
	df = Fn29585(m, bM, bN, bO, aw)
	a = m.M
	*D(p.Add(a, v(u(k))+16)) = df
	*J(p.Add(a, v(u(k))+8)) = 0
	bQ = Fn29574(m, k+16, k+8, aw)
	a = m.M
	dg = *D(p.Add(a, v(u(k))+16))
	m.G0 = k + av
	if base.F64_gt(dg, d(0)) != 0 {
		goto F
	}
	ax = -1
G:
	if bQ != 0 {
		goto H
	}
	ay = ax
I:
	bR = *I(p.Add(a, v(u(l1))+8))
	bS = *I(p.Add(a, v(u(l1))+12))
	bT = i(*B(p.Add(a, v(u(l1))+32)))
	if bT != 0 {
		goto J
	}
	bU = *I(p.Add(a, v(u(l1))+12))
	Fn30937(m, l1, bU, l1+16)
	a = m.M
	bV = 1
	*B(p.Add(a, v(u(l1))+32)) = b(bV)
J:
	bW = *I(p.Add(a, v(u(l1))+16))
	bX = m.G0
	az = 32
	l = bX - az
	m.G0 = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 8))) = 4607182418800017408
	aA = l + 24
	dh = Fn29585(m, bR, bS, bW+-24, aA)
	a = m.M
	*D(p.Add(a, v(u(l))+16)) = dh
	*J(p.Add(a, v(u(l))+8)) = 0
	bY = Fn29574(m, l+16, l+8, aA)
	a = m.M
	di = *D(p.Add(a, v(u(l))+16))
	m.G0 = l + az
	if base.F64_gt(di, d(0)) != 0 {
		goto K
	}
	aB = -1
L:
	if bY != 0 {
		goto M
	}
	aC = aB
N:
	S = au
	H = ay
	aH = 3
	T = aC
O:
	E = c + 8
	if S != 0 {
		goto h
	}
	if H != T {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = 17179869188
c:
	b4 = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+56)) = b4
	b5 = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, v(u(c))+120)) = b5
	*I(p.Add(a, v(u(c))+4)) = aH
	y = c + 16
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 4))) = b6
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 40, 4)))
	b7 = base.B2i32(aI != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 100, 1))) = b(b7)
	if aI != 3 {
		goto P
	}
	*I(p.Add(a, v(u(y))+40)) = 4
P:
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 104, 4)))
	switch b8 + -2 {
	case 0:
		goto Q
	case 1:
		aJ = 4
		goto i
	default:
	}
R:
	goto t
r:
	aq = 3
	goto s
z:
	aD = 0
	bZ = *I(p.Add(a, v(u(l1))+8))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b2 = m.G0
	aE = 32
	n = b2 - aE
	m.G0 = n
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 8))) = 4607182418800017408
	aF = n + 24
	dj = Fn29585(m, bZ, b0, b1, aF)
	a = m.M
	*D(p.Add(a, v(u(n))+16)) = dj
	*J(p.Add(a, v(u(n))+8)) = 0
	b3 = Fn29574(m, n+16, n+8, aF)
	a = m.M
	dk = *D(p.Add(a, v(u(n))+16))
	m.G0 = n + aE
	if base.F64_gt(dk, d(0)) != 0 {
		goto S
	}
	aG = -1
T:
	if b3 != 0 {
		goto U
	}
	R = aG
V:
	S = R
	H = R
	aH = 4
	T = aD
	goto O
B:
	at = 1
	goto C
D:
	au = 0
	goto E
F:
	ax = 1
	goto G
H:
	ay = 0
	goto I
K:
	aB = 1
	goto L
M:
	aC = 0
	goto N
S:
	aG = 1
	goto T
U:
	R = aD
	goto V
h:
	if T*H == -1 {
		goto W
	}
	if S == -1 {
		goto X
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = 8589934593
	goto c
W:
	if H == -1 {
		goto Y
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = 8589934593
	goto c
X:
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = 4294967298
	goto c
Y:
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = 4294967298
	goto c
i:
	*I(p.Add(a, v(u(y))+104)) = aJ
	goto R
Q:
	aJ = 1
	goto i
f:
	return 0
g:
	c3 = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = c3
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 10841320
	c4 = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = c4
	base.MemoryCopy(m, c+40, l2+24, i(144))
	cg = *I(p.Add(a, u(w)))
	if u(cg) < 2 {
		goto Z
	}
	U = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 1))) = b(U)
	if Q&U != 0 {
		goto aa
	}
	aL = U
ab:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4))) = aL
ac:
	a4 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 4))) = a4
	a5 = base.B2i32(A != 1)
	if A != 1 {
		goto ad
	}
	a6 = a4
ae:
	a7 = l3 + a6
	c5 = *J(p.Add(a, base.MemoryEA(m, v(u(a7+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = c5
	a8 = 56
	c6 = *J(p.Add(a, base.MemoryEA(m, v(u(a7+a8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = c6
	z = l3 + a5*a8
	a9 = 96
	c7 = *J(p.Add(a, base.MemoryEA(m, v(u(z+a9)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8))) = c7
	c8 = *J(p.Add(a, base.MemoryEA(m, v(u(z+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+a9)), 0, 8))) = c8
	c9 = *J(p.Add(a, base.MemoryEA(m, v(u(z+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = c9
	da = *J(p.Add(a, base.MemoryEA(m, v(u(z+120)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = da
	*I(p.Add(a, v(u(c))+112)) = 2
	db = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 88, 8)))
	*J(p.Add(a, v(u(c))+80)) = db
	dc = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 112, 8)))
	*J(p.Add(a, v(u(c))+144)) = dc
	if A != 1 {
		goto af
	}
	ba = c + 195
ag:
	cR = i(*B(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 1))))
	bb = 3
	*I(p.Add(a, v(u(c))+56)) = bb
	if cR&1 != 0 {
		goto ah
	}
	bc = 4
ai:
	*I(p.Add(a, v(u(c))+40)) = bc
	Fn30884(m, l5, c+16)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto f
	}
	t = F | (a5&Q ^ 1)
	goto a
u:
	ce = i(*B(p.Add(a, v(u(e))+9)))
	if ce != 1 {
		t = C
		goto a
	}
	cf = i(*B(p.Add(a, v(u(e))+10)))
	if cf&1 != 0 {
		t = C
		goto a
	}
	goto g
Z:
	ch = i(*B(p.Add(a, v(u(e))+11)))
	if ch != 1 {
		goto aj
	}
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	cj = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if cj != 0 {
		goto ak
	}
	ck = *I(p.Add(a, v(u(l1))+12))
	Fn30937(m, l1, ck, l1+16)
	a = m.M
	cl = 1
	*B(p.Add(a, v(u(l1))+32)) = b(cl)
ak:
	cm = *I(p.Add(a, v(u(l1))+16))
	cn = *I(p.Add(a, v(u(l0))+8))
	co = m.G0
	aM = 32
	o = co - aM
	m.G0 = o
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 8))) = 4607182418800017408
	aN = o + 24
	dl = Fn29585(m, ci, cm+-24, cn, aN)
	a = m.M
	*D(p.Add(a, v(u(o))+16)) = dl
	*J(p.Add(a, v(u(o))+8)) = 0
	cp = Fn29574(m, o+16, o+8, aN)
	a = m.M
	dm = *D(p.Add(a, v(u(o))+16))
	m.G0 = o + aM
	if base.F64_gt(dm, d(0)) != 0 {
		goto al
	}
	aO = -1
am:
	if cp != 0 {
		goto an
	}
	aP = aO
ao:
	cq = *I(p.Add(a, v(u(l1))+8))
	cr = *I(p.Add(a, v(u(l1))+12))
	cs = *I(p.Add(a, v(u(l0))+8))
	ct = m.G0
	aQ = 32
	q = ct - aQ
	m.G0 = q
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 8))) = 4607182418800017408
	aR = q + 24
	dn = Fn29585(m, cq, cr, cs, aR)
	a = m.M
	*D(p.Add(a, v(u(q))+16)) = dn
	*J(p.Add(a, v(u(q))+8)) = 0
	cu = Fn29574(m, q+16, q+8, aR)
	a = m.M
	do = *D(p.Add(a, v(u(q))+16))
	m.G0 = q + aQ
	if base.F64_gt(do, d(0)) != 0 {
		goto ap
	}
	aS = -1
aq:
	if cu != 0 {
		goto ar
	}
	aT = aS
as:
	cv = *I(p.Add(a, v(u(l1))+8))
	cw = *I(p.Add(a, v(u(l1))+12))
	cx = i(*B(p.Add(a, v(u(l1))+32)))
	if cx != 0 {
		goto at
	}
	cy = *I(p.Add(a, v(u(l1))+12))
	Fn30937(m, l1, cy, l1+16)
	a = m.M
	cz = 1
	*B(p.Add(a, v(u(l1))+32)) = b(cz)
at:
	cA = *I(p.Add(a, v(u(l1))+16))
	cB = m.G0
	aU = 32
	r = cB - aU
	m.G0 = r
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 8))) = 4607182418800017408
	aV = r + 24
	dp = Fn29585(m, cv, cw, cA+-24, aV)
	a = m.M
	*D(p.Add(a, v(u(r))+16)) = dp
	*J(p.Add(a, v(u(r))+8)) = 0
	cC = Fn29574(m, r+16, r+8, aV)
	a = m.M
	dq = *D(p.Add(a, v(u(r))+16))
	m.G0 = r + aU
	if base.F64_gt(dq, d(0)) != 0 {
		goto au
	}
	aW = -1
av:
	if cC != 0 {
		goto aw
	}
	aX = aW
ax:
	K = aT
	W = aP
	X = aX
ay:
	G = c + 8
	if W != 0 {
		goto j
	}
	if K != X {
		goto j
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = 17179869188
d:
	cI = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = cI
	cJ = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4))) = cJ
	*I(p.Add(a, v(u(c))+4)) = 0
	x = c + 16
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 40, 4)))
	if u(Y+-1) < 2 {
		goto az
	}
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 104, 4)))
	if 1 < u(cK+-1) {
		goto aA
	}
az:
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	*I(p.Add(a, v(u(x))+24)) = cL
aA:
	cM = base.B2i32(Y != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 100, 1))) = b(cM)
	if Y != 3 {
		goto aB
	}
	*I(p.Add(a, v(u(x))+40)) = 4
aB:
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 104, 4)))
	switch cN + -2 {
	case 0:
		goto aC
	case 1:
		a2 = 4
		goto k
	default:
	}
aD:
	cO = *I(p.Add(a, v(u(c))+56))
	a3 = 4
	cP = *I(p.Add(a, v(u(c))+120))
	cQ = base.B2i32(cO == a3) & base.B2i32(cP == a3)
	*B(p.Add(a, v(u(c))+116)) = b(cQ)
	goto ac
aa:
	aL = 4
	goto ab
aj:
	aY = 0
	cD = *I(p.Add(a, v(u(l1))+8))
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	cF = *I(p.Add(a, v(u(l0))+8))
	cG = m.G0
	aZ = 32
	s = cG - aZ
	m.G0 = s
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 8))) = 4607182418800017408
	a0 = s + 24
	dr = Fn29585(m, cD, cE, cF, a0)
	a = m.M
	*D(p.Add(a, v(u(s))+16)) = dr
	*J(p.Add(a, v(u(s))+8)) = 0
	cH = Fn29574(m, s+16, s+8, a0)
	a = m.M
	ds = *D(p.Add(a, v(u(s))+16))
	m.G0 = s + aZ
	if base.F64_gt(ds, d(0)) != 0 {
		goto aE
	}
	a1 = -1
aF:
	if cH != 0 {
		goto aG
	}
	V = a1
aH:
	K = V
	W = V
	X = aY
	goto ay
al:
	aO = 1
	goto am
an:
	aP = 0
	goto ao
ap:
	aS = 1
	goto aq
ar:
	aT = 0
	goto as
au:
	aW = 1
	goto av
aw:
	aX = 0
	goto ax
aE:
	a1 = 1
	goto aF
aG:
	V = aY
	goto aH
j:
	if X*K == -1 {
		goto aI
	}
	if W == -1 {
		goto aJ
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = 8589934593
	goto d
aI:
	if K == -1 {
		goto aK
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = 8589934593
	goto d
aJ:
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = 4294967298
	goto d
aK:
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = 4294967298
	goto d
k:
	*I(p.Add(a, v(u(x))+104)) = a2
	goto aD
aC:
	a2 = 1
	goto k
ad:
	a6 = 24
	goto ae
af:
	ba = c + 207
	goto ag
ah:
	bc = bb
	goto ai
}
func Fn31118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var at, c, au, av, aw, ax, ay, az, L, aA, t, w, x, N, aB, y i
	var z, A, O, P, aC, aD, g, Q, e, C, R, S, T, n, D, aE i
	var aF, aG, aH, U, V, W, aI, aJ, X, aK, Y, aL, aM, Z, aN, aa i
	var E, aO, aP, aQ, aR, o, aS, aT, aU, aV, ab, aW, aX, aY, ac, f i
	var F, ad, ae, af, aZ, a0, k, a1, a2, G, ag, ah, a3, a4, a5, ai i
	var K, a6, aj, a7, ak, a8, al, a9, ba, bb, bc, bd, be, bf, bg, q i
	var am, bh, r, bi, bj, bk, bl, l, bm, bn, bo, bp, d, bq, an, br i
	var bs, bt, bu, bv, s, bw, ao, bx, ap, by, bz, aq, bA, bB, ar, bC i
	var as, bD, bE j
	_, _ = bq, bt
	at = m.G0
	c = at - 416
	m.G0 = c
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 1))))
	if au != 1 {
		goto g
	}
	av = *I(p.Add(a, v(u(l2))+80))
	aw = *I(p.Add(a, v(u(l2))+84))
	if u(av+1) < u(aw) {
		goto b
	}
g:
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 88, 1))))
	if ax != 1 {
		goto h
	}
	ay = *I(p.Add(a, v(u(l5))+80))
	az = *I(p.Add(a, v(u(l5))+84))
	if u(ay+1) < u(az) {
		goto b
	}
h:
	L = *I(p.Add(a, v(u(l2))+16))
	if -1 < L {
		goto i
	}
	t = l1 + 4
j:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 412, 4))) = w
	x = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	*I(p.Add(a, v(u(c))+408)) = x
	N = *I(p.Add(a, v(u(l5))+16))
	if -1 < N {
		goto k
	}
	y = l4 + 4
l:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	*I(p.Add(a, v(u(c))+404)) = A
	*I(p.Add(a, v(u(c))+400)) = z
	O = *I(p.Add(a, u(l5)))
	P = *I(p.Add(a, u(l2)))
	aC = *I(p.Add(a, v(u(l2))+72))
	*I(p.Add(a, v(u(c))+396)) = aC
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 4)))
	*I(p.Add(a, v(u(c))+392)) = aD
	g = 0
	*I(p.Add(a, v(u(c))+388)) = g
	*I(p.Add(a, v(u(c))+384)) = g
	*I(p.Add(a, v(u(c))+380)) = g
	Q = c + 408
	e = c + 388
	C = c + 384
	R = c + 380
	S = c + 396
	T = c + 392
	n = 24
	D = l5 + n
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	aF = *I(p.Add(a, v(u(l2))+72))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = aE + (g-aF)*n
	aG = *I(p.Add(a, u(Q)))
	aH = *I(p.Add(a, v(u(l2))+76))
	U = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = aG + (g-aH)*n + U
	V = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = V + U
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = V
m:
	W = *I(p.Add(a, u(e)))
	aI = *I(p.Add(a, u(R)))
	if W == aI {
		goto d
	}
	aJ = Fn30875(m, P, W+-24, l2+n, D, l9)
	a = m.M
	if aJ == 0 {
		goto d
	}
	X = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = X + -24
	*I(p.Add(a, u(C))) = X
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	Y = 1
	*I(p.Add(a, u(S))) = aK + Y
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	*I(p.Add(a, u(T))) = aL + Y
	goto m
b:
	m.G0 = c + 416
	return 1
i:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	t = aA + L*24
	goto j
k:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 28, 4)))
	y = aB + N*24
	goto l
n:
	Z = 1
	*B(p.Add(a, v(u(c))+376)) = b(Z)
	*I(p.Add(a, v(u(c))+372)) = w
	*I(p.Add(a, v(u(c))+368)) = x
	aN = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+364)) = aN
	Fn30981(m, c+364, Z)
	a = m.M
	aa = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+388)) = aa
	*I(p.Add(a, v(u(c))+384)) = aa + -24
	E = l2 + 24
	Fn30981(m, c+364, 1)
	a = m.M
o:
	aO = *I(p.Add(a, v(u(c))+384))
	aP = *I(p.Add(a, v(u(c))+380))
	if aO == aP {
		goto b
	}
	aQ = *I(p.Add(a, v(u(c))+388))
	aR = Fn30875(m, 0-P, aQ+-24, E, D, l9)
	a = m.M
	if aR != 0 {
		goto b
	}
	o = 0
	*B(p.Add(a, v(u(c))+360)) = b(o)
	aS = 1
	*B(p.Add(a, v(u(c))+356)) = b(aS)
	*I(p.Add(a, v(u(c))+352)) = w
	*I(p.Add(a, v(u(c))+348)) = x
	aT = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+344)) = aT
	aU = *I(p.Add(a, v(u(c))+396))
	*I(p.Add(a, v(u(c))+332)) = aU
	*I(p.Add(a, v(u(c))+328)) = l2
	aV = *I(p.Add(a, v(u(c))+384))
	ab = -24
	*I(p.Add(a, v(u(c))+340)) = aV + ab
	aW = *I(p.Add(a, v(u(c))+388))
	*I(p.Add(a, v(u(c))+336)) = aW + ab
	aX = *I(p.Add(a, v(u(l5))+72))
	*I(p.Add(a, v(u(c))+324)) = aX
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 92, 4)))
	*I(p.Add(a, v(u(c))+320)) = aY
	*I(p.Add(a, v(u(c))+316)) = o
	*I(p.Add(a, v(u(c))+312)) = o
	*I(p.Add(a, v(u(c))+308)) = o
	ac = c + 400
	f = c + 316
	F = c + 312
	ad = c + 308
	ae = c + 324
	af = c + 320
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	a0 = *I(p.Add(a, v(u(l5))+72))
	k = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = aZ + a0*k
	a1 = *I(p.Add(a, u(ac)))
	a2 = *I(p.Add(a, v(u(l5))+76))
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4))) = a1 + a2*k + k
	G = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(f))) = G + k
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = G
	ag = G
p:
	ah = *I(p.Add(a, u(f)))
	a3 = *I(p.Add(a, u(ad)))
	if ah == a3 {
		ai = ag
		goto q
	}
	a4 = Fn30875(m, O, ah, l5+k, E, l9)
	a = m.M
	if a4 != 0 {
		goto r
	}
	a5 = *I(p.Add(a, u(F)))
	ai = a5
q:
	*I(p.Add(a, u(f))) = ai
	ak = 1
	*B(p.Add(a, v(u(c))+304)) = b(ak)
	*I(p.Add(a, v(u(c))+300)) = A
	*I(p.Add(a, v(u(c))+296)) = z
	a8 = *I(p.Add(a, v(u(c))+312))
	*I(p.Add(a, v(u(c))+292)) = a8
	Fn29670(m, c+292, ak)
	a = m.M
	al = *I(p.Add(a, v(u(c))+312))
	*I(p.Add(a, v(u(c))+316)) = al
	*I(p.Add(a, v(u(c))+312)) = al + 24
	Fn29670(m, c+292, 1)
	a = m.M
s:
	a9 = *I(p.Add(a, v(u(c))+312))
	ba = *I(p.Add(a, v(u(c))+308))
	if a9 == ba {
		goto e
	}
	bb = *I(p.Add(a, v(u(c))+316))
	bc = Fn30875(m, 0-O, bb, D, E, l9)
	a = m.M
	if bc != 0 {
		goto e
	}
	if l0 != l3 {
		goto a
	}
	bd = *I(p.Add(a, v(u(l2))+12))
	be = *I(p.Add(a, v(u(l5))+12))
	if bd != be {
		goto a
	}
	bf = *I(p.Add(a, v(u(l2))+16))
	bg = *I(p.Add(a, v(u(l5))+16))
	if bf != bg {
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
		goto f
	}
u:
	if am < q {
		goto a
	}
	s = q
c:
	bw = *I(p.Add(a, v(u(c))+316))
	ao = 24
	*I(p.Add(a, v(u(c))+316)) = bw + ao
	bx = *I(p.Add(a, v(u(c))+312))
	*I(p.Add(a, v(u(c))+312)) = bx + ao
	ap = 1
	*I(p.Add(a, v(u(c))+324)) = s + ap
	Fn29670(m, c+292, ap)
	a = m.M
	by = *I(p.Add(a, v(u(c))+320))
	*I(p.Add(a, v(u(c))+320)) = by + 1
	goto s
d:
	aM = *I(p.Add(a, u(C)))
	*I(p.Add(a, u(e))) = aM
	goto n
r:
	K = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(f))) = K + 24
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	aj = 1
	*I(p.Add(a, u(ae))) = a6 + aj
	*I(p.Add(a, u(F))) = K
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	*I(p.Add(a, u(af))) = a7 + aj
	ag = K
	goto p
e:
	bz = *I(p.Add(a, v(u(c))+388))
	aq = -24
	*I(p.Add(a, v(u(c))+388)) = bz + aq
	bA = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+384)) = bA + aq
	bB = *I(p.Add(a, v(u(c))+396))
	ar = 1
	*I(p.Add(a, v(u(c))+396)) = bB + ar
	Fn30981(m, c+364, ar)
	a = m.M
	bC = *I(p.Add(a, v(u(c))+392))
	*I(p.Add(a, v(u(c))+392)) = bC + 1
	goto o
a:
	l = 0
	*B(p.Add(a, v(u(c))+288)) = b(l)
	*B(p.Add(a, v(u(c))+284)) = b(l)
	*I(p.Add(a, v(u(c))+280)) = A
	*I(p.Add(a, v(u(c))+276)) = z
	bm = *I(p.Add(a, v(u(c))+292))
	*I(p.Add(a, v(u(c))+272)) = bm
	bn = *I(p.Add(a, v(u(c))+312))
	*I(p.Add(a, v(u(c))+268)) = bn
	bo = *I(p.Add(a, v(u(c))+316))
	*I(p.Add(a, v(u(c))+264)) = bo
	bp = *I(p.Add(a, v(u(c))+324))
	*I(p.Add(a, v(u(c))+260)) = bp
	*I(p.Add(a, v(u(c))+256)) = l5
	d = c + 8
	as = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = as
	*J(p.Add(a, v(u(d))+8)) = as
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 2))) = h(l)
	*I(p.Add(a, v(u(d))+32)) = -1
	*B(p.Add(a, v(u(d))+28)) = b(l)
	*I(p.Add(a, v(u(d))+24)) = l
	*I(p.Add(a, u(d))) = 10841320
	bq = Fn31138(m, c+48)
	a = m.M
	an = -1
	*I(p.Add(a, v(u(c))+68)) = an
	*I(p.Add(a, v(u(c))+52)) = l0
	*I(p.Add(a, v(u(c))+172)) = an
	*I(p.Add(a, v(u(c))+156)) = l3
	br = *I(p.Add(a, v(u(c))+396))
	*I(p.Add(a, v(u(c))+64)) = br
	bD = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+56)) = bD
	bs = *I(p.Add(a, v(u(c))+324))
	*I(p.Add(a, v(u(c))+168)) = bs
	bE = *J(p.Add(a, v(u(l5))+12))
	*J(p.Add(a, v(u(c))+160)) = bE
	bt = Fn31124(m, c+328, c+256, d, l8, l9, l10)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto v
	}
	bv = *I(p.Add(a, v(u(c))+324))
	s = bv
	goto c
f:
	bi = *I(p.Add(a, v(u(c))+320))
	bj = *I(p.Add(a, v(u(c))+392))
	if bi == bj+1 {
		s = r
		goto c
	}
	bk = *I(p.Add(a, v(u(c))+396))
	if bk != 0 {
		goto a
	}
	bl = *I(p.Add(a, v(u(l2))+84))
	if bl+-2 <= r {
		s = r
		goto c
	}
	goto a
t:
	if l7 == 0 {
		goto a
	}
	bh = *I(p.Add(a, v(u(c))+324))
	r = bh
	goto f
v:
	return 0
}
func Fn31204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var as, c, at, au, av, aw, ax, ay, K, az, t, w, x, L, aA, y i
	var z, A, N, O, aB, aC, k, P, e, C, Q, R, S, n, D, aD i
	var aE, aF, aG, T, U, V, aH, aI, W, aJ, X, aK, aL, Y, aM, Z i
	var E, aN, aO, aP, aQ, g, aR, aS, aT, aU, o, aV, aW, aX, aa, f i
	var F, ab, ac, ad, aY, aZ, G, a0, a1, ae, af, a2, a3, ag, a4, ah i
	var a5, a6, ai, a7, aj, a8, a9, ba, bb, bc, bd, be, bf, q, ak, bg i
	var r, bh, bi, bj, bk, l, bl, bm, bn, al, bo, d, bp, am, bq, br i
	var bs, bt, bu, s, bv, an, bw, ao, bx, by, ap, bz, bA, aq, bB i
	var ar, bC, bD j
	_, _ = bp, bs
	as = m.G0
	c = as - 416
	m.G0 = c
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 1))))
	if at != 1 {
		goto h
	}
	au = *I(p.Add(a, v(u(l2))+80))
	av = *I(p.Add(a, v(u(l2))+84))
	if u(au+1) < u(av) {
		goto b
	}
h:
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 88, 1))))
	if aw != 1 {
		goto i
	}
	ax = *I(p.Add(a, v(u(l5))+80))
	ay = *I(p.Add(a, v(u(l5))+84))
	if u(ax+1) < u(ay) {
		goto b
	}
i:
	K = *I(p.Add(a, v(u(l2))+16))
	if -1 < K {
		goto j
	}
	t = l1 + 4
k:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 412, 4))) = w
	x = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	*I(p.Add(a, v(u(c))+408)) = x
	L = *I(p.Add(a, v(u(l5))+16))
	if -1 < L {
		goto l
	}
	y = l4 + 4
m:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	*I(p.Add(a, v(u(c))+404)) = z
	A = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	*I(p.Add(a, v(u(c))+400)) = A
	N = *I(p.Add(a, u(l5)))
	O = *I(p.Add(a, u(l2)))
	aB = *I(p.Add(a, v(u(l2))+72))
	*I(p.Add(a, v(u(c))+396)) = aB
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 4)))
	*I(p.Add(a, v(u(c))+392)) = aC
	k = 0
	*I(p.Add(a, v(u(c))+388)) = k
	*I(p.Add(a, v(u(c))+384)) = k
	*I(p.Add(a, v(u(c))+380)) = k
	P = c + 408
	e = c + 388
	C = c + 384
	Q = c + 380
	R = c + 396
	S = c + 392
	n = 24
	D = l5 + n
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	aE = *I(p.Add(a, v(u(l2))+72))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = aD + (k-aE)*n
	aF = *I(p.Add(a, u(P)))
	aG = *I(p.Add(a, v(u(l2))+76))
	T = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = aF + (k-aG)*n + T
	U = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = U + T
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = U
n:
	V = *I(p.Add(a, u(e)))
	aH = *I(p.Add(a, u(Q)))
	if V == aH {
		goto d
	}
	aI = Fn30875(m, O, V+-24, l2+n, D, l9)
	a = m.M
	if aI == 0 {
		goto d
	}
	W = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = W + -24
	*I(p.Add(a, u(C))) = W
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	X = 1
	*I(p.Add(a, u(R))) = aJ + X
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	*I(p.Add(a, u(S))) = aK + X
	goto n
b:
	m.G0 = c + 416
	return 1
j:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	t = az + K*24
	goto k
l:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 28, 4)))
	y = aA + L*24
	goto m
o:
	Y = 1
	*B(p.Add(a, v(u(c))+376)) = b(Y)
	*I(p.Add(a, v(u(c))+372)) = w
	*I(p.Add(a, v(u(c))+368)) = x
	aM = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+364)) = aM
	Fn30981(m, c+364, Y)
	a = m.M
	Z = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+388)) = Z
	*I(p.Add(a, v(u(c))+384)) = Z + -24
	E = l2 + 24
	Fn30981(m, c+364, 1)
	a = m.M
p:
	aN = *I(p.Add(a, v(u(c))+384))
	aO = *I(p.Add(a, v(u(c))+380))
	if aN == aO {
		goto b
	}
	aP = *I(p.Add(a, v(u(c))+388))
	aQ = Fn30875(m, 0-O, aP+-24, E, D, l9)
	a = m.M
	if aQ != 0 {
		goto b
	}
	g = 0
	*B(p.Add(a, v(u(c))+360)) = b(g)
	aR = 1
	*B(p.Add(a, v(u(c))+356)) = b(aR)
	*I(p.Add(a, v(u(c))+352)) = w
	*I(p.Add(a, v(u(c))+348)) = x
	aS = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+344)) = aS
	aT = *I(p.Add(a, v(u(c))+396))
	*I(p.Add(a, v(u(c))+332)) = aT
	*I(p.Add(a, v(u(c))+328)) = l2
	aU = *I(p.Add(a, v(u(c))+384))
	o = -24
	*I(p.Add(a, v(u(c))+340)) = aU + o
	aV = *I(p.Add(a, v(u(c))+388))
	*I(p.Add(a, v(u(c))+336)) = aV + o
	aW = *I(p.Add(a, v(u(l5))+72))
	*I(p.Add(a, v(u(c))+324)) = aW
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 92, 4)))
	*I(p.Add(a, v(u(c))+320)) = aX
	*I(p.Add(a, v(u(c))+316)) = g
	*I(p.Add(a, v(u(c))+312)) = g
	*I(p.Add(a, v(u(c))+308)) = g
	aa = c + 400
	f = c + 316
	F = c + 312
	ab = c + 308
	ac = c + 324
	ad = c + 320
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	aZ = *I(p.Add(a, v(u(l5))+72))
	G = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = aY + (g-aZ)*G
	a0 = *I(p.Add(a, u(aa)))
	a1 = *I(p.Add(a, v(u(l5))+76))
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = a0 + (g-a1)*G + o
	ae = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(f))) = ae + o
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = ae
q:
	af = *I(p.Add(a, u(f)))
	a2 = *I(p.Add(a, u(ab)))
	if af == a2 {
		goto e
	}
	a3 = Fn30875(m, N, af+-24, l5+G, E, l9)
	a = m.M
	if a3 == 0 {
		goto e
	}
	ag = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(f))) = ag + -24
	*I(p.Add(a, u(F))) = ag
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	ah = 1
	*I(p.Add(a, u(ac))) = a4 + ah
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	*I(p.Add(a, u(ad))) = a5 + ah
	goto q
d:
	aL = *I(p.Add(a, u(C)))
	*I(p.Add(a, u(e))) = aL
	goto o
r:
	ai = 1
	*B(p.Add(a, v(u(c))+304)) = b(ai)
	*I(p.Add(a, v(u(c))+300)) = z
	*I(p.Add(a, v(u(c))+296)) = A
	a7 = *I(p.Add(a, v(u(c))+312))
	*I(p.Add(a, v(u(c))+292)) = a7
	Fn30981(m, c+292, ai)
	a = m.M
	aj = *I(p.Add(a, v(u(c))+312))
	*I(p.Add(a, v(u(c))+316)) = aj
	*I(p.Add(a, v(u(c))+312)) = aj + -24
	Fn30981(m, c+292, 1)
	a = m.M
s:
	a8 = *I(p.Add(a, v(u(c))+312))
	a9 = *I(p.Add(a, v(u(c))+308))
	if a8 == a9 {
		goto f
	}
	ba = *I(p.Add(a, v(u(c))+316))
	bb = Fn30875(m, 0-N, ba+-24, D, E, l9)
	a = m.M
	if bb != 0 {
		goto f
	}
	if l0 != l3 {
		goto a
	}
	bc = *I(p.Add(a, v(u(l2))+12))
	bd = *I(p.Add(a, v(u(l5))+12))
	if bc != bd {
		goto a
	}
	be = *I(p.Add(a, v(u(l2))+16))
	bf = *I(p.Add(a, v(u(l5))+16))
	if be != bf {
		goto a
	}
	if l6 == 0 {
		goto t
	}
	q = *I(p.Add(a, v(u(c))+324))
	ak = *I(p.Add(a, v(u(c))+396))
	if l7 == 0 {
		goto u
	}
	if ak < q {
		r = q
		goto g
	}
u:
	if ak < q {
		goto a
	}
	s = q
c:
	bv = *I(p.Add(a, v(u(c))+316))
	an = -24
	*I(p.Add(a, v(u(c))+316)) = bv + an
	bw = *I(p.Add(a, v(u(c))+312))
	*I(p.Add(a, v(u(c))+312)) = bw + an
	ao = 1
	*I(p.Add(a, v(u(c))+324)) = s + ao
	Fn30981(m, c+292, ao)
	a = m.M
	bx = *I(p.Add(a, v(u(c))+320))
	*I(p.Add(a, v(u(c))+320)) = bx + 1
	goto s
e:
	a6 = *I(p.Add(a, u(F)))
	*I(p.Add(a, u(f))) = a6
	goto r
f:
	by = *I(p.Add(a, v(u(c))+388))
	ap = -24
	*I(p.Add(a, v(u(c))+388)) = by + ap
	bz = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+384)) = bz + ap
	bA = *I(p.Add(a, v(u(c))+396))
	aq = 1
	*I(p.Add(a, v(u(c))+396)) = bA + aq
	Fn30981(m, c+364, aq)
	a = m.M
	bB = *I(p.Add(a, v(u(c))+392))
	*I(p.Add(a, v(u(c))+392)) = bB + 1
	goto p
a:
	l = 0
	*B(p.Add(a, v(u(c))+288)) = b(l)
	*B(p.Add(a, v(u(c))+284)) = b(l)
	*I(p.Add(a, v(u(c))+280)) = z
	*I(p.Add(a, v(u(c))+276)) = A
	bl = *I(p.Add(a, v(u(c))+292))
	*I(p.Add(a, v(u(c))+272)) = bl
	bm = *I(p.Add(a, v(u(c))+324))
	*I(p.Add(a, v(u(c))+260)) = bm
	bn = *I(p.Add(a, v(u(c))+312))
	al = -24
	*I(p.Add(a, v(u(c))+268)) = bn + al
	bo = *I(p.Add(a, v(u(c))+316))
	*I(p.Add(a, v(u(c))+264)) = bo + al
	*I(p.Add(a, v(u(c))+256)) = l5
	d = c + 8
	ar = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = ar
	*J(p.Add(a, v(u(d))+8)) = ar
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 2))) = h(l)
	*I(p.Add(a, v(u(d))+32)) = -1
	*B(p.Add(a, v(u(d))+28)) = b(l)
	*I(p.Add(a, v(u(d))+24)) = l
	*I(p.Add(a, u(d))) = 10841320
	bp = Fn31138(m, c+48)
	a = m.M
	am = -1
	*I(p.Add(a, v(u(c))+68)) = am
	*I(p.Add(a, v(u(c))+52)) = l0
	*I(p.Add(a, v(u(c))+172)) = am
	*I(p.Add(a, v(u(c))+156)) = l3
	bq = *I(p.Add(a, v(u(c))+396))
	*I(p.Add(a, v(u(c))+64)) = bq
	bC = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+56)) = bC
	br = *I(p.Add(a, v(u(c))+324))
	*I(p.Add(a, v(u(c))+168)) = br
	bD = *J(p.Add(a, v(u(l5))+12))
	*J(p.Add(a, v(u(c))+160)) = bD
	bs = Fn31216(m, c+328, c+256, d, l8, l9, l10)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto v
	}
	bu = *I(p.Add(a, v(u(c))+324))
	s = bu
	goto c
g:
	bh = *I(p.Add(a, v(u(c))+320))
	bi = *I(p.Add(a, v(u(c))+392))
	if bh == bi+1 {
		s = r
		goto c
	}
	bj = *I(p.Add(a, v(u(c))+396))
	if bj != 0 {
		goto a
	}
	bk = *I(p.Add(a, v(u(l2))+84))
	if bk+-2 <= r {
		s = r
		goto c
	}
	goto a
t:
	if l7 == 0 {
		goto a
	}
	bg = *I(p.Add(a, v(u(c))+324))
	r = bg
	goto g
v:
	return 0
}
func Fn33092(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var as, c, at, au, av, aw, ax, ay, n, o, az, aA, E, F, aB, q i
	var r, s, G, K, aC, aD, t, L, e, w, N, O, P, g, x, aE i
	var aF, aG, aH, y, Q, R, aI, aJ, aK, S, z, aL, T, aM, U, aN i
	var V, W, A, aO, aP, aQ, aR, X, k, aS, aT, aU, aV, aW, aX, aY i
	var Y, f, C, Z, aa, ab, aZ, a0, D, a1, a2, ac, ad, ae, a3, a4 i
	var af, a5, ag, a6, a7, ah, a8, ai, a9, ba, bb, bc, bd, be, bf, bg i
	var aj, ak, bh, bi, l, bj, bk, bl, al, bm, d, bn, am, bo, bp, bq i
	var br, bs, an, bt, bu, ao, bv, bw, ap, bx, by, aq, bz i
	var bA, bB, bC, bD, ar, bE, bF j
	_, _ = bn, bq
	as = m.G0
	c = as - 400
	m.G0 = c
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 1))))
	if at != 1 {
		goto g
	}
	au = *I(p.Add(a, v(u(l2))+80))
	av = *I(p.Add(a, v(u(l2))+84))
	if u(au+1) < u(av) {
		goto b
	}
g:
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 88, 1))))
	if aw != 1 {
		goto h
	}
	ax = *I(p.Add(a, v(u(l5))+80))
	ay = *I(p.Add(a, v(u(l5))+84))
	if u(ax+1) < u(ay) {
		goto b
	}
h:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 396, 4))) = n
	o = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(c))+392)) = o
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	aA = *I(p.Add(a, v(u(l5))+12))
	E = az + aA*44
	F = *I(p.Add(a, v(u(l5))+16))
	if -1 < F {
		goto i
	}
	q = E + 4
j:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	*I(p.Add(a, v(u(c))+388)) = r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	*I(p.Add(a, v(u(c))+384)) = s
	G = *I(p.Add(a, u(l5)))
	K = *I(p.Add(a, u(l2)))
	aC = *I(p.Add(a, v(u(l2))+72))
	*I(p.Add(a, v(u(c))+380)) = aC
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 4)))
	*I(p.Add(a, v(u(c))+376)) = aD
	t = 0
	*I(p.Add(a, v(u(c))+372)) = t
	*I(p.Add(a, v(u(c))+368)) = t
	*I(p.Add(a, v(u(c))+364)) = t
	L = c + 392
	e = c + 372
	w = c + 368
	N = c + 364
	O = c + 380
	P = c + 376
	g = 24
	x = l5 + g
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	aF = *I(p.Add(a, v(u(l2))+72))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = aE + aF*g
	aG = *I(p.Add(a, u(L)))
	aH = *I(p.Add(a, v(u(l2))+76))
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = aG + aH*g + g
	y = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = y + g
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = y
	Q = y
k:
	R = *I(p.Add(a, u(e)))
	aI = *I(p.Add(a, u(N)))
	if R == aI {
		S = Q
		goto l
	}
	aJ = Fn32925(m, K, R, l2+g, x, l9)
	a = m.M
	if aJ != 0 {
		goto m
	}
	aK = *I(p.Add(a, u(w)))
	S = aK
l:
	*I(p.Add(a, u(e))) = S
	U = 1
	*B(p.Add(a, v(u(c))+360)) = b(U)
	*I(p.Add(a, v(u(c))+356)) = n
	*I(p.Add(a, v(u(c))+352)) = o
	aN = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+348)) = aN
	Fn30113(m, c+348, U)
	a = m.M
	V = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+372)) = V
	W = 24
	*I(p.Add(a, v(u(c))+368)) = V + W
	A = l2 + W
	Fn30113(m, c+348, 1)
	a = m.M
n:
	aO = *I(p.Add(a, v(u(c))+368))
	aP = *I(p.Add(a, v(u(c))+364))
	if aO == aP {
		goto b
	}
	aQ = *I(p.Add(a, v(u(c))+372))
	aR = Fn32925(m, 0-K, aQ, A, x, l9)
	a = m.M
	if aR != 0 {
		goto b
	}
	bA = *J(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+320)), 0, 8))) = bA
	X = l8 + 8
	bB = *J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+328)), 0, 8))) = bB
	k = 0
	*B(p.Add(a, v(u(c))+312)) = b(k)
	aS = 1
	*B(p.Add(a, v(u(c))+308)) = b(aS)
	*I(p.Add(a, v(u(c))+304)) = n
	*I(p.Add(a, v(u(c))+300)) = o
	aT = *I(p.Add(a, v(u(c))+348))
	*I(p.Add(a, v(u(c))+296)) = aT
	aU = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+292)) = aU
	aV = *I(p.Add(a, v(u(c))+372))
	*I(p.Add(a, v(u(c))+288)) = aV
	aW = *I(p.Add(a, v(u(c))+380))
	*I(p.Add(a, v(u(c))+284)) = aW
	*I(p.Add(a, v(u(c))+280)) = l2
	aX = *I(p.Add(a, v(u(l5))+72))
	*I(p.Add(a, v(u(c))+276)) = aX
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 92, 4)))
	*I(p.Add(a, v(u(c))+272)) = aY
	*I(p.Add(a, v(u(c))+268)) = k
	*I(p.Add(a, v(u(c))+264)) = k
	*I(p.Add(a, v(u(c))+260)) = k
	Y = c + 384
	f = c + 268
	C = c + 264
	Z = c + 260
	aa = c + 276
	ab = c + 272
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	a0 = *I(p.Add(a, v(u(l5))+72))
	D = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = aZ + (k-a0)*D
	a1 = *I(p.Add(a, u(Y)))
	a2 = *I(p.Add(a, v(u(l5))+76))
	ac = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4))) = a1 + (k-a2)*D + ac
	ad = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(f))) = ad + ac
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = ad
o:
	ae = *I(p.Add(a, u(f)))
	a3 = *I(p.Add(a, u(Z)))
	if ae == a3 {
		goto c
	}
	a4 = Fn32925(m, G, ae+-24, l5+D, A, l9)
	a = m.M
	if a4 == 0 {
		goto c
	}
	af = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(f))) = af + -24
	*I(p.Add(a, u(C))) = af
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	ag = 1
	*I(p.Add(a, u(aa))) = a5 + ag
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	*I(p.Add(a, u(ab))) = a6 + ag
	goto o
b:
	m.G0 = c + 400
	return 1
i:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 28, 4)))
	q = aB + F*24
	goto j
m:
	z = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = z + 24
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	T = 1
	*I(p.Add(a, u(O))) = aL + T
	*I(p.Add(a, u(w))) = z
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	*I(p.Add(a, u(P))) = aM + T
	Q = z
	goto k
p:
	ah = 1
	*B(p.Add(a, v(u(c))+256)) = b(ah)
	*I(p.Add(a, v(u(c))+252)) = r
	*I(p.Add(a, v(u(c))+248)) = s
	a8 = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+244)) = a8
	Fn30283(m, c+244, ah)
	a = m.M
	ai = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+268)) = ai
	*I(p.Add(a, v(u(c))+264)) = ai + -24
	Fn30283(m, c+244, 1)
	a = m.M
q:
	a9 = *I(p.Add(a, v(u(c))+264))
	ba = *I(p.Add(a, v(u(c))+260))
	if a9 == ba {
		goto d
	}
	bb = *I(p.Add(a, v(u(c))+268))
	bc = Fn32925(m, 0-G, bb+-24, x, A, l9)
	a = m.M
	if bc != 0 {
		goto d
	}
	if l0 != l3 {
		goto a
	}
	bd = *I(p.Add(a, v(u(l2))+12))
	be = *I(p.Add(a, v(u(l5))+12))
	if bd != be {
		goto a
	}
	bf = *I(p.Add(a, v(u(l2))+16))
	bg = *I(p.Add(a, v(u(l5))+16))
	if bf != bg {
		goto a
	}
	if l6 == 0 {
		goto r
	}
	aj = *I(p.Add(a, v(u(c))+276))
	ak = *I(p.Add(a, v(u(c))+380))
	if l7 == 0 {
		goto s
	}
	if ak < aj {
		goto e
	}
s:
	if ak < aj {
		goto a
	}
f:
	bs = *I(p.Add(a, v(u(c))+268))
	an = -24
	*I(p.Add(a, v(u(c))+268)) = bs + an
	bt = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+264)) = bt + an
	bu = *I(p.Add(a, v(u(c))+276))
	ao = 1
	*I(p.Add(a, v(u(c))+276)) = bu + ao
	Fn30283(m, c+244, ao)
	a = m.M
	bv = *I(p.Add(a, v(u(c))+272))
	*I(p.Add(a, v(u(c))+272)) = bv + 1
	goto q
c:
	a7 = *I(p.Add(a, u(C)))
	*I(p.Add(a, u(f))) = a7
	goto p
d:
	bw = *I(p.Add(a, v(u(c))+372))
	ap = 24
	*I(p.Add(a, v(u(c))+372)) = bw + ap
	bx = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+368)) = bx + ap
	by = *I(p.Add(a, v(u(c))+380))
	aq = 1
	*I(p.Add(a, v(u(c))+380)) = by + aq
	Fn30113(m, c+348, aq)
	a = m.M
	bz = *I(p.Add(a, v(u(c))+376))
	*I(p.Add(a, v(u(c))+376)) = bz + 1
	goto n
a:
	bC = *J(p.Add(a, u(l8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 8))) = bC
	bD = *J(p.Add(a, u(X)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+224)), 0, 8))) = bD
	l = 0
	*B(p.Add(a, v(u(c))+208)) = b(l)
	*B(p.Add(a, v(u(c))+204)) = b(l)
	*I(p.Add(a, v(u(c))+200)) = r
	*I(p.Add(a, v(u(c))+196)) = s
	bj = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+192)) = bj
	bk = *I(p.Add(a, v(u(c))+276))
	*I(p.Add(a, v(u(c))+180)) = bk
	bl = *I(p.Add(a, v(u(c))+264))
	al = -24
	*I(p.Add(a, v(u(c))+188)) = bl + al
	bm = *I(p.Add(a, v(u(c))+268))
	*I(p.Add(a, v(u(c))+184)) = bm + al
	*I(p.Add(a, v(u(c))+176)) = l5
	d = c + 8
	ar = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = ar
	*J(p.Add(a, v(u(d))+8)) = ar
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 2))) = h(l)
	*I(p.Add(a, v(u(d))+32)) = -1
	*B(p.Add(a, v(u(d))+28)) = b(l)
	*I(p.Add(a, v(u(d))+24)) = l
	*I(p.Add(a, u(d))) = 10841392
	bn = Fn32926(m, c+48)
	a = m.M
	am = -1
	*I(p.Add(a, v(u(c))+68)) = am
	*I(p.Add(a, v(u(c))+52)) = l0
	*I(p.Add(a, v(u(c))+132)) = am
	*I(p.Add(a, v(u(c))+116)) = l3
	bo = *I(p.Add(a, v(u(c))+380))
	*I(p.Add(a, v(u(c))+64)) = bo
	bE = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+56)) = bE
	bp = *I(p.Add(a, v(u(c))+276))
	*I(p.Add(a, v(u(c))+128)) = bp
	bF = *J(p.Add(a, v(u(l5))+12))
	*J(p.Add(a, v(u(c))+120)) = bF
	bq = Fn32924(m, c+280, c+176, d, l8, l9, l10)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto t
	}
	goto f
e:
	bh = *I(p.Add(a, v(u(c))+272))
	bi = *I(p.Add(a, v(u(c))+376))
	if bh == bi+1 {
		goto f
	}
	goto a
r:
	if l7 == 0 {
		goto a
	}
	goto e
t:
	return 0
}
func Fn35397(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var aC, c, K, aD, aE, aF, aG, L, aH, aI, r, s, N, aJ, t, w i
	var x, O, P, aK, aL, y, Q, d, z, R, S, T, f, A, aM, aN i
	var aO, aP, C, U, V, aQ, aR, aS, W, D, aT, X, aU, o, aV, Y i
	var Z, E, aW, aX, aY, aZ, g, a0, a1, a2, a3, a4, a5, a6, aa, e i
	var F, ab, ac, ad, a7, a8, G, a9, ba, ae, af, ag, bb, bc, ah, bd i
	var ai, be, bf, aj, bg, ak, bh, bi, bj, bk, bl, bm, bn, bo, al, am i
	var bp, bq, k, br, bs, bt, an, bu, l, bv, ao, bw, bx, by, bz, bA i
	var ap, aq, bB, ar, q, bC, as, bD, bE, at, au, av, bF, bG, aw, ax i
	var bH, bI, ay, bJ, bK, az, bL, bM, aA, bN, bO, aB, bP, n i
	var bQ, bR, bS, bT, bU j
	_, _, _ = bv, bz, bC
	aC = m.G0
	c = aC - 352
	m.G0 = c
	K = 1
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aD != K {
		goto g
	}
	aE = *I(p.Add(a, v(u(l2))+64))
	aF = *I(p.Add(a, v(u(l2))+68))
	if u(aE+1) < u(aF) {
		n = K
		goto b
	}
g:
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 72, 1))))
	if aG != 1 {
		goto h
	}
	L = 1
	aH = *I(p.Add(a, v(u(l5))+64))
	aI = *I(p.Add(a, v(u(l5))+68))
	if u(aH+L) < u(aI) {
		n = L
		goto b
	}
h:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 348, 4))) = r
	s = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(c))+344)) = s
	N = *I(p.Add(a, v(u(l5))+16))
	if -1 < N {
		goto i
	}
	t = l4 + 4
j:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	*I(p.Add(a, v(u(c))+340)) = w
	x = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	*I(p.Add(a, v(u(c))+336)) = x
	O = *I(p.Add(a, u(l5)))
	P = *I(p.Add(a, u(l2)))
	aK = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+332)) = aK
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+328)) = aL
	y = 0
	*I(p.Add(a, v(u(c))+324)) = y
	*I(p.Add(a, v(u(c))+320)) = y
	*I(p.Add(a, v(u(c))+316)) = y
	Q = c + 344
	d = c + 324
	z = c + 320
	R = c + 316
	S = c + 332
	T = c + 328
	f = 24
	A = l5 + f
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	aN = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = aM + aN*f
	aO = *I(p.Add(a, u(Q)))
	aP = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = aO + aP*f + f
	C = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = C + f
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = C
	U = C
k:
	V = *I(p.Add(a, u(d)))
	aQ = *I(p.Add(a, u(R)))
	if V == aQ {
		W = U
		goto l
	}
	aR = Fn29510(m, P, V, l2+f, A, l9)
	a = m.M
	if aR != 0 {
		goto m
	}
	aS = *I(p.Add(a, u(z)))
	W = aS
l:
	*I(p.Add(a, u(d))) = W
	o = 1
	*B(p.Add(a, v(u(c))+312)) = b(o)
	*I(p.Add(a, v(u(c))+308)) = r
	*I(p.Add(a, v(u(c))+304)) = s
	aV = *I(p.Add(a, v(u(c))+320))
	*I(p.Add(a, v(u(c))+300)) = aV
	Fn29670(m, c+300, o)
	a = m.M
	Y = *I(p.Add(a, v(u(c))+320))
	*I(p.Add(a, v(u(c))+324)) = Y
	Z = 24
	*I(p.Add(a, v(u(c))+320)) = Y + Z
	E = l2 + Z
	Fn29670(m, c+300, 1)
	a = m.M
n:
	aW = *I(p.Add(a, v(u(c))+320))
	aX = *I(p.Add(a, v(u(c))+316))
	if aW == aX {
		n = o
		goto b
	}
	aY = *I(p.Add(a, v(u(c))+324))
	aZ = Fn29510(m, 0-P, aY, E, A, l9)
	a = m.M
	if aZ != 0 {
		n = o
		goto b
	}
	g = 0
	*B(p.Add(a, v(u(c))+296)) = b(g)
	a0 = 1
	*B(p.Add(a, v(u(c))+292)) = b(a0)
	*I(p.Add(a, v(u(c))+288)) = r
	*I(p.Add(a, v(u(c))+284)) = s
	a1 = *I(p.Add(a, v(u(c))+300))
	*I(p.Add(a, v(u(c))+280)) = a1
	a2 = *I(p.Add(a, v(u(c))+320))
	*I(p.Add(a, v(u(c))+276)) = a2
	a3 = *I(p.Add(a, v(u(c))+324))
	*I(p.Add(a, v(u(c))+272)) = a3
	a4 = *I(p.Add(a, v(u(c))+332))
	*I(p.Add(a, v(u(c))+268)) = a4
	*I(p.Add(a, v(u(c))+264)) = l2
	a5 = *I(p.Add(a, v(u(l5))+56))
	*I(p.Add(a, v(u(c))+260)) = a5
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 76, 4)))
	*I(p.Add(a, v(u(c))+256)) = a6
	*I(p.Add(a, v(u(c))+252)) = g
	*I(p.Add(a, v(u(c))+248)) = g
	*I(p.Add(a, v(u(c))+244)) = g
	aa = c + 336
	e = c + 252
	F = c + 248
	ab = c + 244
	ac = c + 260
	ad = c + 256
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	a8 = *I(p.Add(a, v(u(l5))+56))
	G = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = a7 + (g-a8)*G
	a9 = *I(p.Add(a, u(aa)))
	ba = *I(p.Add(a, v(u(l5))+60))
	ae = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = a9 + (g-ba)*G + ae
	af = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = af + ae
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = af
o:
	ag = *I(p.Add(a, u(e)))
	bb = *I(p.Add(a, u(ab)))
	if ag == bb {
		goto c
	}
	bc = Fn29510(m, O, ag+-24, l5+G, E, l9)
	a = m.M
	if bc == 0 {
		goto c
	}
	ah = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = ah + -24
	*I(p.Add(a, u(F))) = ah
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	ai = 1
	*I(p.Add(a, u(ac))) = bd + ai
	be = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	*I(p.Add(a, u(ad))) = be + ai
	goto o
b:
	m.G0 = c + 352
	return n
i:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 28, 4)))
	t = aJ + N*24
	goto j
m:
	D = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = D + 24
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	X = 1
	*I(p.Add(a, u(S))) = aT + X
	*I(p.Add(a, u(z))) = D
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	*I(p.Add(a, u(T))) = aU + X
	U = D
	goto k
p:
	n = 0
	goto b
q:
	aj = 1
	*B(p.Add(a, v(u(c))+240)) = b(aj)
	*I(p.Add(a, v(u(c))+236)) = w
	*I(p.Add(a, v(u(c))+232)) = x
	bg = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+228)) = bg
	Fn30981(m, c+228, aj)
	a = m.M
	ak = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+252)) = ak
	*I(p.Add(a, v(u(c))+248)) = ak + -24
	Fn30981(m, c+228, 1)
	a = m.M
r:
	bh = *I(p.Add(a, v(u(c))+248))
	bi = *I(p.Add(a, v(u(c))+244))
	if bh == bi {
		goto d
	}
	bj = *I(p.Add(a, v(u(c))+252))
	bk = Fn29510(m, 0-O, bj+-24, A, E, l9)
	a = m.M
	if bk != 0 {
		goto d
	}
	if l0 != l3 {
		goto a
	}
	bl = *I(p.Add(a, v(u(l2))+12))
	bm = *I(p.Add(a, v(u(l5))+12))
	if bl != bm {
		goto a
	}
	bn = *I(p.Add(a, v(u(l2))+16))
	bo = *I(p.Add(a, v(u(l5))+16))
	if bn != bo {
		goto a
	}
	if l6 == 0 {
		goto s
	}
	al = *I(p.Add(a, v(u(c))+260))
	am = *I(p.Add(a, v(u(c))+332))
	if l7 == 0 {
		goto t
	}
	if am < al {
		goto e
	}
t:
	if am < al {
		goto a
	}
f:
	bI = *I(p.Add(a, v(u(c))+252))
	ay = -24
	*I(p.Add(a, v(u(c))+252)) = bI + ay
	bJ = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+248)) = bJ + ay
	bK = *I(p.Add(a, v(u(c))+260))
	az = 1
	*I(p.Add(a, v(u(c))+260)) = bK + az
	Fn30981(m, c+228, az)
	a = m.M
	bL = *I(p.Add(a, v(u(c))+256))
	*I(p.Add(a, v(u(c))+256)) = bL + 1
	goto r
c:
	bf = *I(p.Add(a, u(F)))
	*I(p.Add(a, u(e))) = bf
	goto q
d:
	bM = *I(p.Add(a, v(u(c))+324))
	aA = 24
	*I(p.Add(a, v(u(c))+324)) = bM + aA
	bN = *I(p.Add(a, v(u(c))+320))
	*I(p.Add(a, v(u(c))+320)) = bN + aA
	bO = *I(p.Add(a, v(u(c))+332))
	aB = 1
	*I(p.Add(a, v(u(c))+332)) = bO + aB
	Fn29670(m, c+300, aB)
	a = m.M
	bP = *I(p.Add(a, v(u(c))+328))
	*I(p.Add(a, v(u(c))+328)) = bP + 1
	goto n
a:
	k = 0
	*B(p.Add(a, v(u(c))+224)) = b(k)
	*B(p.Add(a, v(u(c))+220)) = b(k)
	*I(p.Add(a, v(u(c))+216)) = w
	*I(p.Add(a, v(u(c))+212)) = x
	br = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+208)) = br
	bs = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+196)) = bs
	bt = *I(p.Add(a, v(u(c))+248))
	an = -24
	*I(p.Add(a, v(u(c))+204)) = bt + an
	bu = *I(p.Add(a, v(u(c))+252))
	*I(p.Add(a, v(u(c))+200)) = bu + an
	*I(p.Add(a, v(u(c))+192)) = l5
	l = c + 32
	*H(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 2))) = h(k)
	*I(p.Add(a, v(u(l))+24)) = -1
	*B(p.Add(a, v(u(l))+20)) = b(k)
	*I(p.Add(a, v(u(l))+16)) = k
	bv = Fn29511(m, c+64)
	a = m.M
	ao = -1
	*I(p.Add(a, v(u(c))+84)) = ao
	*I(p.Add(a, v(u(c))+68)) = l0
	*I(p.Add(a, v(u(c))+148)) = ao
	*I(p.Add(a, v(u(c))+132)) = l3
	bw = *I(p.Add(a, v(u(c))+332))
	*I(p.Add(a, v(u(c))+80)) = bw
	bQ = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+72)) = bQ
	bx = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+144)) = bx
	bR = *J(p.Add(a, v(u(l5))+12))
	*J(p.Add(a, v(u(c))+136)) = bR
	by = *I(p.Add(a, base.MemoryEA(m, v(u(l10)), 20, 4)))
	bz = Fn35402(m, c+264, c+192, l, l8, l9, l10)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto u
	}
	ap = 8
	aq = c + ap
	bB = m.G0
	ar = 16
	q = bB - ar
	m.G0 = q
	Fn35353(m, q+ap, l10)
	a = m.M
	bS = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8))) = bS
	bC = Fn35354(m, aq, by)
	a = m.M
	m.G0 = q + ar
	as = *I(p.Add(a, v(u(l10))+4))
	bD = *I(p.Add(a, v(u(l10))+16))
	bE = *I(p.Add(a, v(u(l10))+20))
	at = bD + bE
	au = base.I32_div_u_s(at, i(25))
	av = as + au<<2
	bF = *I(p.Add(a, v(u(l10))+8))
	if bF != as {
		goto v
	}
	aw = 0
w:
	*I(p.Add(a, v(u(c))+4)) = aw
	*I(p.Add(a, u(c))) = av
	bT = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(c))+16)) = bT
	bU = *J(p.Add(a, u(c)))
	*J(p.Add(a, v(u(c))+24)) = bU
	ax = Fn35352(m, c+16)
	a = m.M
	if ax == 0 {
		goto x
	}
	bH = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 1))) = b(bH)
x:
	if ax != 0 {
		goto p
	}
	goto f
e:
	bp = *I(p.Add(a, v(u(c))+256))
	bq = *I(p.Add(a, v(u(c))+328))
	if bp == bq+1 {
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
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	aw = bG + (at-au*25)*160
	goto w
}
func Fn36805(m *base.Module, l0 int32) float64 {
	a := m.M
	var s, ah, c, H, ai, K, aj, ak, L, al, am, N, an, ao, O, ap i
	var P, aq, ar, as, Q, h, k, at, au, av, t, aw, ax, ay, az, aA i
	var f, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, y, aN, aO i
	var R, aP, aQ, aR, z, aS, aT, S, aU, aV, aW, T, U, aX, aY, aZ i
	var a0, a1, a2, a3, a4, a5, a6, a7, w, a8, A, a9, ba, bb, bc, bd i
	var be, bf, bg, bh, bi, bj, bk, bl, bm, e, bn, bo, bp, bq, l, br i
	var V, bs, bt, bu, C, W, bv, bw, bx, by, n, bz, X, bA, o, bB i
	var Y, bC, bD, bE, bF, bG, bH, E, Z, bI, bJ, bK, F, aa, bL, bM i
	var bN, q, bO, ab, bP, r, bQ, ac, bR i
	var ad, ae, bS, af, bT, ag, bU, bV, bW j
	var G, bX, g, x d
	_, _ = bo, bG
	s = 0
	ad = 0
	ah = m.G0
	c = ah - 96
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 1))) = b(s)
	*I(p.Add(a, v(u(c))+88)) = s
	H = 15060140
	*I(p.Add(a, v(u(c))+84)) = H
	*J(p.Add(a, v(u(c))+76)) = ad
	*B(p.Add(a, v(u(c))+72)) = b(s)
	*I(p.Add(a, v(u(c))+68)) = s
	*I(p.Add(a, v(u(c))+64)) = H
	*J(p.Add(a, v(u(c))+56)) = ad
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 144, 4)))
	L = m.T0[ak].(func(*base.Module, i, i) i)(m, K, c+76)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto d
	}
	am = *I(p.Add(a, v(u(l0))+116))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 4, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 144, 4)))
	O = m.T0[ao].(func(*base.Module, i, i) i)(m, N, c+56)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto d
	}
	if L == 0 {
		goto e
	}
	if O == 0 {
		goto e
	}
	P = *I(p.Add(a, v(u(l0))+116))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 106, 1))))
	if ar&1 != 0 {
		goto e
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(as)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(Q)
	if Q != 0 {
		x = d(0)
		goto f
	}
	h = 0
	*I(p.Add(a, v(u(c))+52)) = h
	*I(p.Add(a, v(u(c))+48)) = h
	*I(p.Add(a, v(u(c))+44)) = h
	*I(p.Add(a, v(u(c))+40)) = h
	k = Fn9012(m, 48)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		l = h
		goto g
	}
	au = m.G1
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au+384)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = t
	base.MemoryFill(m, k+4, i(0), i(40))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 44, 4))) = aw
	*I(p.Add(a, v(u(t))+184)) = k
	*I(p.Add(a, v(u(c))+36)) = k
	ax = m.G1
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax+384)), 0, 4)))
	az = *I(p.Add(a, u(l0)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 664, 4)))
	f = m.T0[aA].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		e = t
		goto a
	}
	aC = Fn36553(m, ay, f, L, c+52, c+44, 0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		e = f
		goto a
	}
	if aC != 0 {
		goto i
	}
	aE = m.G1
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE+384)), 0, 4)))
	aG = *I(p.Add(a, u(l0)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 664, 4)))
	aI = m.T0[aH].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		e = f
		goto a
	}
	aK = Fn36553(m, aF, aI, O, c+48, c+40, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		e = f
		goto a
	}
	if aK == 0 {
		goto j
	}
i:
	aM = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(aM)
	g = d(0)
b:
	bG = Fn35208(m, c+36)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto c
	}
	E = *I(p.Add(a, v(u(c))+40))
	Z = 0
	*I(p.Add(a, v(u(c))+40)) = Z
	if E == Z {
		goto k
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 4, 4)))
	m.T0[bJ].(func(*base.Module, i))(m, E)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto c
	}
k:
	F = *I(p.Add(a, v(u(c))+44))
	aa = 0
	*I(p.Add(a, v(u(c))+44)) = aa
	if F == aa {
		x = g
		goto f
	}
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 4, 4)))
	m.T0[bM].(func(*base.Module, i))(m, F)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto c
	}
	x = g
f:
	q = c + 56
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 1))))
	if bO != 1 {
		goto l
	}
	ab = 0
	*I(p.Add(a, v(u(q))+12)) = ab
	*B(p.Add(a, v(u(q))+16)) = b(ab)
	bP = *I(p.Add(a, u(q)))
	Fn9058(m, bP)
	a = m.M
	*J(p.Add(a, u(q))) = 0
l:
	r = c + 76
	bQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 1))))
	if bQ != 1 {
		goto m
	}
	ac = 0
	*I(p.Add(a, v(u(r))+12)) = ac
	*B(p.Add(a, v(u(r))+16)) = b(ac)
	bR = *I(p.Add(a, u(r)))
	Fn9058(m, bR)
	a = m.M
	*J(p.Add(a, u(r))) = 0
m:
	m.G0 = c + 96
	return x
h:
	bX = *D(p.Add(a, v(u(c))+24))
	g = bX
	goto b
n:
	switch bl {
	default:
	case 1:
		goto o
	case 2:
		goto h
	}
	bE = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(bE)
	g = G
	goto b
e:
	bD = 1
	*B(p.Add(a, v(u(l0))+106)) = b(bD)
	x = d(0)
	goto f
d:
	by = i(m.ExcTag)
	bW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	n = c + 56
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 1))))
	if bz != 1 {
		goto p
	}
	X = 0
	*I(p.Add(a, v(u(n))+12)) = X
	*B(p.Add(a, v(u(n))+16)) = b(X)
	bA = *I(p.Add(a, u(n)))
	Fn9058(m, bA)
	a = m.M
	*J(p.Add(a, u(n))) = 0
p:
	o = c + 76
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 1))))
	if bB != 1 {
		goto q
	}
	Y = 0
	*I(p.Add(a, v(u(o))+12)) = Y
	*B(p.Add(a, v(u(o))+16)) = b(Y)
	bC = *I(p.Add(a, u(o)))
	Fn9058(m, bC)
	a = m.M
	*J(p.Add(a, u(o))) = 0
q:
	{
		m.ExcTag = u(by)
		m.ExcVals[0] = v(bW)
		m.ExcPending = 1
	}
c:
	return d(0)
g:
	br = i(m.ExcTag)
	bV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	V = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = V
	if l == V {
		goto r
	}
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 4, 4)))
	m.T0[bt].(func(*base.Module, i))(m, l)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto c
	}
r:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	W = 0
	*I(p.Add(a, v(u(c))+44)) = W
	if C == W {
		goto s
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 4, 4)))
	m.T0[bw].(func(*base.Module, i))(m, C)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto c
	}
s:
	{
		m.ExcTag = u(br)
		m.ExcVals[0] = v(bV)
		m.ExcPending = 1
	}
	goto d
a:
	bn = i(m.ExcTag)
	bU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bo = Fn35208(m, c+36)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		l = e
		goto g
	}
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	{
		m.ExcTag = u(bn)
		m.ExcVals[0] = v(bU)
		m.ExcPending = 1
	}
	l = bq
	goto g
j:
	ae = 0
	y = *I(p.Add(a, v(u(c))+52))
	if y == 0 {
		af = ae
		goto t
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN+-48)), 0, 4)))
	R = y + aO
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 12, 4)))
	bS = m.T0[aQ].(func(*base.Module, i) j)(m, R)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		e = f
		goto a
	}
	af = bS
t:
	z = *I(p.Add(a, v(u(c))+48))
	if z == 0 {
		ag = ae
		goto u
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS+-48)), 0, 4)))
	S = z + aT
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 12, 4)))
	bT = m.T0[aV].(func(*base.Module, i) j)(m, S)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		e = f
		goto a
	}
	ag = bT
u:
	T = base.I32_wrap_i64(af)
	U = base.I32_wrap_i64(ag)
	if T == U {
		goto v
	}
	aX = *I(p.Add(a, u(l0)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 664, 4)))
	aZ = m.T0[aY].(func(*base.Module, i) i)(m, l0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		e = f
		goto a
	}
	*I(p.Add(a, v(u(c))+8)) = U
	*I(p.Add(a, v(u(c))+4)) = T
	*I(p.Add(a, u(c))) = aZ
	Fn52178(m, 3033, 0, c)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		e = f
		goto a
	}
	a2 = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(a2)
	g = d(0)
	goto b
v:
	a3 = *I(p.Add(a, v(u(c))+40))
	a4 = *I(p.Add(a, v(u(c))+44))
	a5 = *I(p.Add(a, v(u(c))+52))
	a6 = *I(p.Add(a, u(l0)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 664, 4)))
	w = m.T0[a7].(func(*base.Module, i) i)(m, l0)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		e = f
		goto a
	}
	A = l0 + 106
	a9 = Fn40350(m, a5, a4, a3, w, c+24, A)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		e = w
		goto a
	}
	if a9 != 0 {
		bb = i(*B(p.Add(a, v(u(l0))+105)))
		*B(p.Add(a, v(u(l0))+106)) = b(bb)
		g = d(0)
		goto b
	}
	G = d(0)
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	if bc != 0 {
		g = G
		goto b
	}
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if bd != 3 {
		goto h
	}
	be = *I(p.Add(a, v(u(l0))+116))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 8, 4)))
	bg = *I(p.Add(a, v(u(c))+52))
	bh = *I(p.Add(a, u(l0)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 664, 4)))
	bj = m.T0[bi].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		e = w
		goto a
	}
	bl = Fn36801(m, bf, bg, bj, c+24)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		e = w
		goto a
	}
	goto n
o:
	bF = 1
	*B(p.Add(a, u(A))) = b(bF)
	g = G
	goto b
}
func Fn37067(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, H, b, e, K, L, N, c, t, O, P, Q, R, S, T, U i
	var V, w, W, X, Y, Z, x, f, aa, y, g, ab, z, h, r, ac i
	var A, k, ad, B, l, ae, C, n i
	var s, E, F, af, ag, o, ah j
	var ai, aj, G d
	q = 0
	s = 0
	H = m.G0
	b = H - 192
	m.G0 = b
	e = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4))) = e
	*I(p.Add(a, v(u(b))+144)) = e
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+160)), 0, 8))) = E
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+184)), 0, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(b+112)), 0, 8))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8))) = F
	*I(p.Add(a, v(u(b))+120)) = e
	*I(p.Add(a, v(u(b))+96)) = e
	af = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(b))+152)) = af
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(a, v(u(b))+128)) = ag
	ai = *D(p.Add(a, v(u(l0))+8))
	aj = *D(p.Add(a, v(u(l0))+32))
	G = base.F64_mul(base.F64_add(ai, aj), d(0.5))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 176, 8))) = G
	*D(p.Add(a, v(u(b))+104)) = G
	*I(p.Add(a, v(u(b))+92)) = q
	*J(p.Add(a, v(u(b))+84)) = s
	*I(p.Add(a, v(u(b))+80)) = q
	*J(p.Add(a, v(u(b))+72)) = s
	*I(p.Add(a, v(u(b))+68)) = q
	*J(p.Add(a, v(u(b))+60)) = s
	Fn30841(m, b+144, b+96, l1, b+84, b+72, b+60, l5)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(b))+60))
	N = *I(p.Add(a, v(u(b))+64))
	if L == N {
		goto b
	}
	c = b + 8
	o = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = o
	*J(p.Add(a, v(u(c))+8)) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = o
	*J(p.Add(a, v(u(c))+32)) = o
	t = 10841320
	*I(p.Add(a, u(c))) = t
	*I(p.Add(a, v(u(c))+24)) = t
	Fn30813(m, c)
	a = m.M
	Fn30864(m, c, b+60, l4)
	a = m.M
	O = Fn37155(m, b+8, b+60, l2, l3, l4, l5)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto c
	}
	Q = Fn37156(m, b+8, b+60, b+84, l2, l3, l4, l5)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto c
	}
	S = Fn37156(m, b+8, b+60, b+72, l2, l3, l4, l5)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto b
	}
c:
	r = 0
d:
	ac = m.G0
	A = 16
	k = ac - A
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 60
	Fn30847(m, k+12)
	a = m.M
	m.G0 = k + A
	ad = m.G0
	B = 16
	l = ad - B
	m.G0 = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = b + 72
	Fn30847(m, l+12)
	a = m.M
	m.G0 = l + B
	ae = m.G0
	C = 16
	n = ae - C
	m.G0 = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = b + 84
	Fn30847(m, n+12)
	a = m.M
	m.G0 = n + C
	m.G0 = b + 192
	return r
a:
	Y = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Z = m.G0
	x = 16
	f = Z - x
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = b + 60
	Fn30847(m, f+12)
	a = m.M
	m.G0 = f + x
	aa = m.G0
	y = 16
	g = aa - y
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = b + 72
	Fn30847(m, g+12)
	a = m.M
	m.G0 = g + y
	ab = m.G0
	z = 16
	h = ab - z
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 84
	Fn30847(m, h+12)
	a = m.M
	m.G0 = h + z
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
	return 0
b:
	U = Fn37155(m, b+144, b+84, l2, l3, l4, l5)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	w = 0
	if U == w {
		r = w
		goto d
	}
	W = Fn37155(m, b+96, b+72, l2, l3, l4, l5)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	r = W
	goto d
}
func Fn37069(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, H, b, e, K, L, N, c, t, O, P, Q, R, S, T, U i
	var V, w, W, X, Y, Z, x, f, aa, y, g, ab, z, h, r, ac i
	var A, k, ad, B, l, ae, C, n i
	var s, E, F, af, ag, o, ah j
	var ai, aj, G d
	q = 0
	s = 0
	H = m.G0
	b = H - 192
	m.G0 = b
	e = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4))) = e
	*I(p.Add(a, v(u(b))+144)) = e
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+160)), 0, 8))) = E
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+184)), 0, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(b+112)), 0, 8))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8))) = F
	*I(p.Add(a, v(u(b))+120)) = e
	*I(p.Add(a, v(u(b))+96)) = e
	af = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(b))+152)) = af
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(a, v(u(b))+128)) = ag
	ai = *D(p.Add(a, v(u(l0))+8))
	aj = *D(p.Add(a, v(u(l0))+32))
	G = base.F64_mul(base.F64_add(ai, aj), d(0.5))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 176, 8))) = G
	*D(p.Add(a, v(u(b))+104)) = G
	*I(p.Add(a, v(u(b))+92)) = q
	*J(p.Add(a, v(u(b))+84)) = s
	*I(p.Add(a, v(u(b))+80)) = q
	*J(p.Add(a, v(u(b))+72)) = s
	*I(p.Add(a, v(u(b))+68)) = q
	*J(p.Add(a, v(u(b))+60)) = s
	Fn30841(m, b+144, b+96, l1, b+84, b+72, b+60, l5)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(b))+60))
	N = *I(p.Add(a, v(u(b))+64))
	if L == N {
		goto b
	}
	c = b + 8
	o = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = o
	*J(p.Add(a, v(u(c))+8)) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = o
	*J(p.Add(a, v(u(c))+32)) = o
	t = 10841320
	*I(p.Add(a, u(c))) = t
	*I(p.Add(a, v(u(c))+24)) = t
	Fn30813(m, c)
	a = m.M
	Fn30864(m, c, b+60, l4)
	a = m.M
	O = Fn37298(m, b+8, b+60, l2, l3, l4, l5)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto c
	}
	Q = Fn37299(m, b+8, b+60, b+84, l2, l3, l4, l5)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto c
	}
	S = Fn37299(m, b+8, b+60, b+72, l2, l3, l4, l5)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto b
	}
c:
	r = 0
d:
	ac = m.G0
	A = 16
	k = ac - A
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 60
	Fn30847(m, k+12)
	a = m.M
	m.G0 = k + A
	ad = m.G0
	B = 16
	l = ad - B
	m.G0 = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = b + 72
	Fn30847(m, l+12)
	a = m.M
	m.G0 = l + B
	ae = m.G0
	C = 16
	n = ae - C
	m.G0 = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = b + 84
	Fn30847(m, n+12)
	a = m.M
	m.G0 = n + C
	m.G0 = b + 192
	return r
a:
	Y = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Z = m.G0
	x = 16
	f = Z - x
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = b + 60
	Fn30847(m, f+12)
	a = m.M
	m.G0 = f + x
	aa = m.G0
	y = 16
	g = aa - y
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = b + 72
	Fn30847(m, g+12)
	a = m.M
	m.G0 = g + y
	ab = m.G0
	z = 16
	h = ab - z
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 84
	Fn30847(m, h+12)
	a = m.M
	m.G0 = h + z
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
	return 0
b:
	U = Fn37298(m, b+144, b+84, l2, l3, l4, l5)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	w = 0
	if U == w {
		r = w
		goto d
	}
	W = Fn37298(m, b+96, b+72, l2, l3, l4, l5)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	r = W
	goto d
}
func Fn37074(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var n, E, a, c, F, G, H, K, L, N, O, P, Q, R, S, T i
	var r, U, V, W, X, s, e, Y, t, f, Z, w, g, o, aa, x i
	var h, ab, y, k, ac, z, l i
	var q, A, B, ad, ae, af j
	var ag, ah, C d
	n = 0
	q = 0
	E = m.G0
	a = E - 192
	m.G0 = a
	c = 10841392
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 4))) = c
	*I(p.Add(b, v(u(a))+144)) = c
	A = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = A
	B = *J(p.Add(b, base.MemoryEA(m, v(u(l0+40)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+184)), 0, 8))) = B
	*J(p.Add(b, base.MemoryEA(m, v(u(a+112)), 0, 8))) = A
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = B
	*I(p.Add(b, v(u(a))+120)) = c
	*I(p.Add(b, v(u(a))+96)) = c
	ad = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+152)) = ad
	ae = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, v(u(a))+128)) = ae
	ag = *D(p.Add(b, v(u(l0))+8))
	ah = *D(p.Add(b, v(u(l0))+32))
	C = base.F64_mul(base.F64_add(ag, ah), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 176, 8))) = C
	*D(p.Add(b, v(u(a))+104)) = C
	*I(p.Add(b, v(u(a))+92)) = n
	*J(p.Add(b, v(u(a))+84)) = q
	*I(p.Add(b, v(u(a))+80)) = n
	*J(p.Add(b, v(u(a))+72)) = q
	*I(p.Add(b, v(u(a))+68)) = n
	*J(p.Add(b, v(u(a))+60)) = q
	Fn32896(m, a+144, a+96, l1, a+84, a+72, a+60, l5)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(b, v(u(a))+60))
	H = *I(p.Add(b, v(u(a))+64))
	if G == H {
		goto b
	}
	Fn33228(m, a+8, a+60, l4)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn37378(m, a+8, a+60, l2, l3, l4, l5)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto c
	}
	O = Fn37379(m, a+8, a+60, a+84, l2, l3, l4, l5)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto c
	}
	Q = Fn37379(m, a+8, a+60, a+72, l2, l3, l4, l5)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto b
	}
c:
	o = 0
d:
	aa = m.G0
	x = 16
	h = aa - x
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 60
	Fn32902(m, h+12)
	b = m.M
	m.G0 = h + x
	ab = m.G0
	y = 16
	k = ab - y
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 72
	Fn32902(m, k+12)
	b = m.M
	m.G0 = k + y
	ac = m.G0
	z = 16
	l = ac - z
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 84
	Fn32902(m, l+12)
	b = m.M
	m.G0 = l + z
	m.G0 = a + 192
	return o
a:
	W = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	X = m.G0
	s = 16
	e = X - s
	m.G0 = e
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 60
	Fn32902(m, e+12)
	b = m.M
	m.G0 = e + s
	Y = m.G0
	t = 16
	f = Y - t
	m.G0 = f
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 72
	Fn32902(m, f+12)
	b = m.M
	m.G0 = f + t
	Z = m.G0
	w = 16
	g = Z - w
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 84
	Fn32902(m, g+12)
	b = m.M
	m.G0 = g + w
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
	return 0
b:
	S = Fn37378(m, a+144, a+84, l2, l3, l4, l5)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	r = 0
	if S == r {
		o = r
		goto d
	}
	U = Fn37378(m, a+96, a+72, l2, l3, l4, l5)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	o = U
	goto d
}
func Fn37076(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var n, E, a, c, F, G, H, K, L, N, O, P, Q, R, S, T i
	var r, U, V, W, X, s, e, Y, t, f, Z, w, g, o, aa, x i
	var h, ab, y, k, ac, z, l i
	var q, A, B, ad, ae, af j
	var ag, ah, C d
	n = 0
	q = 0
	E = m.G0
	a = E - 192
	m.G0 = a
	c = 10841392
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 4))) = c
	*I(p.Add(b, v(u(a))+144)) = c
	A = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = A
	B = *J(p.Add(b, base.MemoryEA(m, v(u(l0+40)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+184)), 0, 8))) = B
	*J(p.Add(b, base.MemoryEA(m, v(u(a+112)), 0, 8))) = A
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = B
	*I(p.Add(b, v(u(a))+120)) = c
	*I(p.Add(b, v(u(a))+96)) = c
	ad = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+152)) = ad
	ae = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, v(u(a))+128)) = ae
	ag = *D(p.Add(b, v(u(l0))+8))
	ah = *D(p.Add(b, v(u(l0))+32))
	C = base.F64_mul(base.F64_add(ag, ah), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 176, 8))) = C
	*D(p.Add(b, v(u(a))+104)) = C
	*I(p.Add(b, v(u(a))+92)) = n
	*J(p.Add(b, v(u(a))+84)) = q
	*I(p.Add(b, v(u(a))+80)) = n
	*J(p.Add(b, v(u(a))+72)) = q
	*I(p.Add(b, v(u(a))+68)) = n
	*J(p.Add(b, v(u(a))+60)) = q
	Fn32896(m, a+144, a+96, l1, a+84, a+72, a+60, l5)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(b, v(u(a))+60))
	H = *I(p.Add(b, v(u(a))+64))
	if G == H {
		goto b
	}
	Fn33228(m, a+8, a+60, l4)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn37449(m, a+8, a+60, l2, l3, l4, l5)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto c
	}
	O = Fn37450(m, a+8, a+60, a+84, l2, l3, l4, l5)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto c
	}
	Q = Fn37450(m, a+8, a+60, a+72, l2, l3, l4, l5)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto b
	}
c:
	o = 0
d:
	aa = m.G0
	x = 16
	h = aa - x
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 60
	Fn32902(m, h+12)
	b = m.M
	m.G0 = h + x
	ab = m.G0
	y = 16
	k = ab - y
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 72
	Fn32902(m, k+12)
	b = m.M
	m.G0 = k + y
	ac = m.G0
	z = 16
	l = ac - z
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 84
	Fn32902(m, l+12)
	b = m.M
	m.G0 = l + z
	m.G0 = a + 192
	return o
a:
	W = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	X = m.G0
	s = 16
	e = X - s
	m.G0 = e
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 60
	Fn32902(m, e+12)
	b = m.M
	m.G0 = e + s
	Y = m.G0
	t = 16
	f = Y - t
	m.G0 = f
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 72
	Fn32902(m, f+12)
	b = m.M
	m.G0 = f + t
	Z = m.G0
	w = 16
	g = Z - w
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 84
	Fn32902(m, g+12)
	b = m.M
	m.G0 = g + w
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
	return 0
b:
	S = Fn37449(m, a+144, a+84, l2, l3, l4, l5)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	r = 0
	if S == r {
		o = r
		goto d
	}
	U = Fn37449(m, a+96, a+72, l2, l3, l4, l5)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	o = U
	goto d
}
func Fn37155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var O, b, P, Q, f, w, x, r, R, e, S, T, c, y, U, V i
	var W, X, Y, Z, aa, ab, z, ac, ad, ae, af, A, g, ag, B, h i
	var ah, C, k, ai, aj, s, ak, E, l, al, F, n, am, G, o, H i
	var an, ao, K, L, t, q, ap j
	var aq, ar, N d
	O = m.G0
	b = O - 192
	m.G0 = b
	if 99 < u(l2) {
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Q = *I(p.Add(a, u(l1)))
	if u(P-Q) < 61 {
		goto b
	}
	f = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4))) = f
	*I(p.Add(a, v(u(b))+144)) = f
	w = l0 + 16
	an = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+160)), 0, 8))) = an
	x = l0 + 40
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8))) = ao
	*I(p.Add(a, v(u(b))+120)) = f
	*I(p.Add(a, v(u(b))+96)) = f
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(b))+152)) = K
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 176, 8))) = L
	*J(p.Add(a, v(u(b))+104)) = K
	*J(p.Add(a, v(u(b))+128)) = L
	aq = *D(p.Add(a, u(w)))
	ar = *D(p.Add(a, u(x)))
	N = base.F64_mul(base.F64_add(aq, ar), d(0.5))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 184, 8))) = N
	*D(p.Add(a, v(u(b))+112)) = N
	r = 0
	*I(p.Add(a, v(u(b))+92)) = r
	t = 0
	*J(p.Add(a, v(u(b))+84)) = t
	*I(p.Add(a, v(u(b))+80)) = r
	*J(p.Add(a, v(u(b))+72)) = t
	*I(p.Add(a, v(u(b))+68)) = r
	*J(p.Add(a, v(u(b))+60)) = t
	Fn30841(m, b+144, b+96, l1, b+84, b+72, b+60, l5)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	e = l2 + 1
	S = *I(p.Add(a, v(u(b))+60))
	T = *I(p.Add(a, v(u(b))+64))
	if S == T {
		goto c
	}
	c = b + 8
	q = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = q
	*J(p.Add(a, v(u(c))+8)) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = q
	*J(p.Add(a, v(u(c))+32)) = q
	y = 10841320
	*I(p.Add(a, u(c))) = y
	*I(p.Add(a, v(u(c))+24)) = y
	Fn30813(m, c)
	a = m.M
	Fn30864(m, c, b+60, l4)
	a = m.M
	U = Fn37158(m, b+8, b+60, e, l3, l4, l5)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto d
	}
	W = Fn37159(m, b+8, b+60, b+84, e, l3, l4, l5)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto d
	}
	Y = Fn37159(m, b+8, b+60, b+72, e, l3, l4, l5)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto c
	}
d:
	s = 0
e:
	ak = m.G0
	E = 16
	l = ak - E
	m.G0 = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = b + 60
	Fn30847(m, l+12)
	a = m.M
	m.G0 = l + E
	al = m.G0
	F = 16
	n = al - F
	m.G0 = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = b + 72
	Fn30847(m, n+12)
	a = m.M
	m.G0 = n + F
	am = m.G0
	G = 16
	o = am - G
	m.G0 = o
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4))) = b + 84
	Fn30847(m, o+12)
	a = m.M
	m.G0 = o + G
	H = s
f:
	m.G0 = b + 192
	return H
b:
	ai = Fn37160(m, l1, l3)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto g
	}
	H = ai
	goto f
a:
	ae = i(m.ExcTag)
	ap = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	af = m.G0
	A = 16
	g = af - A
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = b + 60
	Fn30847(m, g+12)
	a = m.M
	m.G0 = g + A
	ag = m.G0
	B = 16
	h = ag - B
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 72
	Fn30847(m, h+12)
	a = m.M
	m.G0 = h + B
	ah = m.G0
	C = 16
	k = ah - C
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 84
	Fn30847(m, k+12)
	a = m.M
	m.G0 = k + C
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(ap)
		m.ExcPending = 1
	}
g:
	return 0
c:
	aa = Fn37158(m, b+144, b+84, e, l3, l4, l5)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	z = 0
	if aa == z {
		s = z
		goto e
	}
	ac = Fn37158(m, b+96, b+72, e, l3, l4, l5)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	s = ac
	goto e
}
func Fn37158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	if 99 < u(l2) {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, u(l1)))
	if u(b-c) < 61 {
		goto a
	}
	d = Fn37067(m, l0, l1, l2+1, l3, l4, l5)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	return d
a:
	f = Fn37160(m, l1, l3)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
b:
	return 0
}
func Fn37298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var O, b, P, Q, f, w, x, r, R, e, S, T, c, y, U, V i
	var W, X, Y, Z, aa, ab, z, ac, ad, ae, af, A, g, ag, B, h i
	var ah, C, k, ai, aj, s, ak, E, l, al, F, n, am, G, o, H i
	var an, ao, K, L, t, q, ap j
	var aq, ar, N d
	O = m.G0
	b = O - 192
	m.G0 = b
	if 99 < u(l2) {
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Q = *I(p.Add(a, u(l1)))
	if u(P-Q) < 61 {
		goto b
	}
	f = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4))) = f
	*I(p.Add(a, v(u(b))+144)) = f
	w = l0 + 16
	an = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+160)), 0, 8))) = an
	x = l0 + 40
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8))) = ao
	*I(p.Add(a, v(u(b))+120)) = f
	*I(p.Add(a, v(u(b))+96)) = f
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(b))+152)) = K
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 176, 8))) = L
	*J(p.Add(a, v(u(b))+104)) = K
	*J(p.Add(a, v(u(b))+128)) = L
	aq = *D(p.Add(a, u(w)))
	ar = *D(p.Add(a, u(x)))
	N = base.F64_mul(base.F64_add(aq, ar), d(0.5))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 184, 8))) = N
	*D(p.Add(a, v(u(b))+112)) = N
	r = 0
	*I(p.Add(a, v(u(b))+92)) = r
	t = 0
	*J(p.Add(a, v(u(b))+84)) = t
	*I(p.Add(a, v(u(b))+80)) = r
	*J(p.Add(a, v(u(b))+72)) = t
	*I(p.Add(a, v(u(b))+68)) = r
	*J(p.Add(a, v(u(b))+60)) = t
	Fn30841(m, b+144, b+96, l1, b+84, b+72, b+60, l5)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	e = l2 + 1
	S = *I(p.Add(a, v(u(b))+60))
	T = *I(p.Add(a, v(u(b))+64))
	if S == T {
		goto c
	}
	c = b + 8
	q = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = q
	*J(p.Add(a, v(u(c))+8)) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = q
	*J(p.Add(a, v(u(c))+32)) = q
	y = 10841320
	*I(p.Add(a, u(c))) = y
	*I(p.Add(a, v(u(c))+24)) = y
	Fn30813(m, c)
	a = m.M
	Fn30864(m, c, b+60, l4)
	a = m.M
	U = Fn37300(m, b+8, b+60, e, l3, l4, l5)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto d
	}
	W = Fn37301(m, b+8, b+60, b+84, e, l3, l4, l5)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto d
	}
	Y = Fn37301(m, b+8, b+60, b+72, e, l3, l4, l5)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto c
	}
d:
	s = 0
e:
	ak = m.G0
	E = 16
	l = ak - E
	m.G0 = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = b + 60
	Fn30847(m, l+12)
	a = m.M
	m.G0 = l + E
	al = m.G0
	F = 16
	n = al - F
	m.G0 = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = b + 72
	Fn30847(m, n+12)
	a = m.M
	m.G0 = n + F
	am = m.G0
	G = 16
	o = am - G
	m.G0 = o
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4))) = b + 84
	Fn30847(m, o+12)
	a = m.M
	m.G0 = o + G
	H = s
f:
	m.G0 = b + 192
	return H
b:
	ai = Fn37302(m, l1, l3)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto g
	}
	H = ai
	goto f
a:
	ae = i(m.ExcTag)
	ap = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	af = m.G0
	A = 16
	g = af - A
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = b + 60
	Fn30847(m, g+12)
	a = m.M
	m.G0 = g + A
	ag = m.G0
	B = 16
	h = ag - B
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 72
	Fn30847(m, h+12)
	a = m.M
	m.G0 = h + B
	ah = m.G0
	C = 16
	k = ah - C
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 84
	Fn30847(m, k+12)
	a = m.M
	m.G0 = k + C
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(ap)
		m.ExcPending = 1
	}
g:
	return 0
c:
	aa = Fn37300(m, b+144, b+84, e, l3, l4, l5)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	z = 0
	if aa == z {
		s = z
		goto e
	}
	ac = Fn37300(m, b+96, b+72, e, l3, l4, l5)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	s = ac
	goto e
}
func Fn37300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	if 99 < u(l2) {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, u(l1)))
	if u(b-c) < 61 {
		goto a
	}
	d = Fn37069(m, l0, l1, l2+1, l3, l4, l5)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	return d
a:
	f = Fn37302(m, l1, l3)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
b:
	return 0
}
func Fn37378(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var K, a, L, N, e, s, t, o, O, c, P, Q, R, S, T, U i
	var V, W, X, Y, Z, w, aa, ab, ac, ad, x, f, ae, y, g, af i
	var z, h, ag, ah, q, ai, A, k, aj, B, l, ak, C, n, E i
	var al, am, F, G, r, an j
	var ao, ap, H d
	K = m.G0
	a = K - 192
	m.G0 = a
	if 99 < u(l2) {
		goto b
	}
	L = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 4)))
	N = *I(p.Add(b, u(l1)))
	if u(L-N) < 61 {
		goto b
	}
	e = 10841392
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 4))) = e
	*I(p.Add(b, v(u(a))+144)) = e
	s = l0 + 16
	al = *J(p.Add(b, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = al
	t = l0 + 40
	am = *J(p.Add(b, base.MemoryEA(m, v(u(t)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = am
	*I(p.Add(b, v(u(a))+120)) = e
	*I(p.Add(b, v(u(a))+96)) = e
	F = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+152)) = F
	G = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 176, 8))) = G
	*J(p.Add(b, v(u(a))+104)) = F
	*J(p.Add(b, v(u(a))+128)) = G
	ao = *D(p.Add(b, u(s)))
	ap = *D(p.Add(b, u(t)))
	H = base.F64_mul(base.F64_add(ao, ap), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 184, 8))) = H
	*D(p.Add(b, v(u(a))+112)) = H
	o = 0
	*I(p.Add(b, v(u(a))+92)) = o
	r = 0
	*J(p.Add(b, v(u(a))+84)) = r
	*I(p.Add(b, v(u(a))+80)) = o
	*J(p.Add(b, v(u(a))+72)) = r
	*I(p.Add(b, v(u(a))+68)) = o
	*J(p.Add(b, v(u(a))+60)) = r
	Fn32896(m, a+144, a+96, l1, a+84, a+72, a+60, l5)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = l2 + 1
	P = *I(p.Add(b, v(u(a))+60))
	Q = *I(p.Add(b, v(u(a))+64))
	if P == Q {
		goto c
	}
	Fn33236(m, a+8, a+60, l4)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn37381(m, a+8, a+60, c, l3, l4, l5)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto d
	}
	U = Fn37382(m, a+8, a+60, a+84, c, l3, l4, l5)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto d
	}
	W = Fn37382(m, a+8, a+60, a+72, c, l3, l4, l5)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto c
	}
d:
	q = 0
e:
	ai = m.G0
	A = 16
	k = ai - A
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 60
	Fn32902(m, k+12)
	b = m.M
	m.G0 = k + A
	aj = m.G0
	B = 16
	l = aj - B
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 72
	Fn32902(m, l+12)
	b = m.M
	m.G0 = l + B
	ak = m.G0
	C = 16
	n = ak - C
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 84
	Fn32902(m, n+12)
	b = m.M
	m.G0 = n + C
	E = q
f:
	m.G0 = a + 192
	return E
b:
	ag = Fn37383(m, l1, l3)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto g
	}
	E = ag
	goto f
a:
	ac = i(m.ExcTag)
	an = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	ad = m.G0
	x = 16
	f = ad - x
	m.G0 = f
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 60
	Fn32902(m, f+12)
	b = m.M
	m.G0 = f + x
	ae = m.G0
	y = 16
	g = ae - y
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 72
	Fn32902(m, g+12)
	b = m.M
	m.G0 = g + y
	af = m.G0
	z = 16
	h = af - z
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 84
	Fn32902(m, h+12)
	b = m.M
	m.G0 = h + z
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(an)
		m.ExcPending = 1
	}
g:
	return 0
c:
	Y = Fn37381(m, a+144, a+84, c, l3, l4, l5)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	w = 0
	if Y == w {
		q = w
		goto e
	}
	aa = Fn37381(m, a+96, a+72, c, l3, l4, l5)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	q = aa
	goto e
}
func Fn37381(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	if 99 < u(l2) {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, u(l1)))
	if u(b-c) < 61 {
		goto a
	}
	d = Fn37074(m, l0, l1, l2+1, l3, l4, l5)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	return d
a:
	f = Fn37383(m, l1, l3)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
b:
	return 0
}
func Fn37449(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var K, a, L, N, e, s, t, o, O, c, P, Q, R, S, T, U i
	var V, W, X, Y, Z, w, aa, ab, ac, ad, x, f, ae, y, g, af i
	var z, h, ag, ah, q, ai, A, k, aj, B, l, ak, C, n, E i
	var al, am, F, G, r, an j
	var ao, ap, H d
	K = m.G0
	a = K - 192
	m.G0 = a
	if 99 < u(l2) {
		goto b
	}
	L = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 4)))
	N = *I(p.Add(b, u(l1)))
	if u(L-N) < 61 {
		goto b
	}
	e = 10841392
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 4))) = e
	*I(p.Add(b, v(u(a))+144)) = e
	s = l0 + 16
	al = *J(p.Add(b, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = al
	t = l0 + 40
	am = *J(p.Add(b, base.MemoryEA(m, v(u(t)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = am
	*I(p.Add(b, v(u(a))+120)) = e
	*I(p.Add(b, v(u(a))+96)) = e
	F = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+152)) = F
	G = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 176, 8))) = G
	*J(p.Add(b, v(u(a))+104)) = F
	*J(p.Add(b, v(u(a))+128)) = G
	ao = *D(p.Add(b, u(s)))
	ap = *D(p.Add(b, u(t)))
	H = base.F64_mul(base.F64_add(ao, ap), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 184, 8))) = H
	*D(p.Add(b, v(u(a))+112)) = H
	o = 0
	*I(p.Add(b, v(u(a))+92)) = o
	r = 0
	*J(p.Add(b, v(u(a))+84)) = r
	*I(p.Add(b, v(u(a))+80)) = o
	*J(p.Add(b, v(u(a))+72)) = r
	*I(p.Add(b, v(u(a))+68)) = o
	*J(p.Add(b, v(u(a))+60)) = r
	Fn32896(m, a+144, a+96, l1, a+84, a+72, a+60, l5)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = l2 + 1
	P = *I(p.Add(b, v(u(a))+60))
	Q = *I(p.Add(b, v(u(a))+64))
	if P == Q {
		goto c
	}
	Fn33236(m, a+8, a+60, l4)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn37451(m, a+8, a+60, c, l3, l4, l5)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto d
	}
	U = Fn37452(m, a+8, a+60, a+84, c, l3, l4, l5)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto d
	}
	W = Fn37452(m, a+8, a+60, a+72, c, l3, l4, l5)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto c
	}
d:
	q = 0
e:
	ai = m.G0
	A = 16
	k = ai - A
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 60
	Fn32902(m, k+12)
	b = m.M
	m.G0 = k + A
	aj = m.G0
	B = 16
	l = aj - B
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 72
	Fn32902(m, l+12)
	b = m.M
	m.G0 = l + B
	ak = m.G0
	C = 16
	n = ak - C
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 84
	Fn32902(m, n+12)
	b = m.M
	m.G0 = n + C
	E = q
f:
	m.G0 = a + 192
	return E
b:
	ag = Fn37453(m, l1, l3)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto g
	}
	E = ag
	goto f
a:
	ac = i(m.ExcTag)
	an = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	ad = m.G0
	x = 16
	f = ad - x
	m.G0 = f
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 60
	Fn32902(m, f+12)
	b = m.M
	m.G0 = f + x
	ae = m.G0
	y = 16
	g = ae - y
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 72
	Fn32902(m, g+12)
	b = m.M
	m.G0 = g + y
	af = m.G0
	z = 16
	h = af - z
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 84
	Fn32902(m, h+12)
	b = m.M
	m.G0 = h + z
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(an)
		m.ExcPending = 1
	}
g:
	return 0
c:
	Y = Fn37451(m, a+144, a+84, c, l3, l4, l5)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	w = 0
	if Y == w {
		q = w
		goto e
	}
	aa = Fn37451(m, a+96, a+72, c, l3, l4, l5)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	q = aa
	goto e
}
func Fn37451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	if 99 < u(l2) {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, u(l1)))
	if u(b-c) < 61 {
		goto a
	}
	d = Fn37076(m, l0, l1, l2+1, l3, l4, l5)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	return d
a:
	f = Fn37453(m, l1, l3)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
b:
	return 0
}
func Fn37593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, H, b, e, K, L, N, c, t, O, P, Q, R, S, T, U i
	var V, w, W, X, Y, Z, x, f, aa, y, g, ab, z, h, r, ac i
	var A, k, ad, B, l, ae, C, n i
	var s, E, F, af, ag, o, ah j
	var ai, aj, G d
	q = 0
	s = 0
	H = m.G0
	b = H - 192
	m.G0 = b
	e = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4))) = e
	*I(p.Add(a, v(u(b))+144)) = e
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+160)), 0, 8))) = E
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+184)), 0, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(b+112)), 0, 8))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8))) = F
	*I(p.Add(a, v(u(b))+120)) = e
	*I(p.Add(a, v(u(b))+96)) = e
	af = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(b))+152)) = af
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(a, v(u(b))+128)) = ag
	ai = *D(p.Add(a, v(u(l0))+8))
	aj = *D(p.Add(a, v(u(l0))+32))
	G = base.F64_mul(base.F64_add(ai, aj), d(0.5))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 176, 8))) = G
	*D(p.Add(a, v(u(b))+104)) = G
	*I(p.Add(a, v(u(b))+92)) = q
	*J(p.Add(a, v(u(b))+84)) = s
	*I(p.Add(a, v(u(b))+80)) = q
	*J(p.Add(a, v(u(b))+72)) = s
	*I(p.Add(a, v(u(b))+68)) = q
	*J(p.Add(a, v(u(b))+60)) = s
	Fn30841(m, b+144, b+96, l1, b+84, b+72, b+60, l5)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(b))+60))
	N = *I(p.Add(a, v(u(b))+64))
	if L == N {
		goto b
	}
	c = b + 8
	o = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = o
	*J(p.Add(a, v(u(c))+8)) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = o
	*J(p.Add(a, v(u(c))+32)) = o
	t = 10841320
	*I(p.Add(a, u(c))) = t
	*I(p.Add(a, v(u(c))+24)) = t
	Fn30813(m, c)
	a = m.M
	Fn30864(m, c, b+60, l4)
	a = m.M
	O = Fn37595(m, b+8, b+60, l2, l3, l4, l5)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto c
	}
	Q = Fn37596(m, b+8, b+60, b+84, l2, l3, l4, l5)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto c
	}
	S = Fn37596(m, b+8, b+60, b+72, l2, l3, l4, l5)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto b
	}
c:
	r = 0
d:
	ac = m.G0
	A = 16
	k = ac - A
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 60
	Fn30847(m, k+12)
	a = m.M
	m.G0 = k + A
	ad = m.G0
	B = 16
	l = ad - B
	m.G0 = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = b + 72
	Fn30847(m, l+12)
	a = m.M
	m.G0 = l + B
	ae = m.G0
	C = 16
	n = ae - C
	m.G0 = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = b + 84
	Fn30847(m, n+12)
	a = m.M
	m.G0 = n + C
	m.G0 = b + 192
	return r
a:
	Y = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Z = m.G0
	x = 16
	f = Z - x
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = b + 60
	Fn30847(m, f+12)
	a = m.M
	m.G0 = f + x
	aa = m.G0
	y = 16
	g = aa - y
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = b + 72
	Fn30847(m, g+12)
	a = m.M
	m.G0 = g + y
	ab = m.G0
	z = 16
	h = ab - z
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 84
	Fn30847(m, h+12)
	a = m.M
	m.G0 = h + z
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
	return 0
b:
	U = Fn37595(m, b+144, b+84, l2, l3, l4, l5)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	w = 0
	if U == w {
		r = w
		goto d
	}
	W = Fn37595(m, b+96, b+72, l2, l3, l4, l5)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	r = W
	goto d
}
func Fn37595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var O, b, P, Q, f, w, x, r, R, e, S, T, c, y, U, V i
	var W, X, Y, Z, aa, ab, z, ac, ad, ae, af, A, g, ag, B, h i
	var ah, C, k, ai, aj, s, ak, E, l, al, F, n, am, G, o, H i
	var an, ao, K, L, t, q, ap j
	var aq, ar, N d
	O = m.G0
	b = O - 192
	m.G0 = b
	if 99 < u(l2) {
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Q = *I(p.Add(a, u(l1)))
	if u(P-Q) < 61 {
		goto b
	}
	f = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4))) = f
	*I(p.Add(a, v(u(b))+144)) = f
	w = l0 + 16
	an = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+160)), 0, 8))) = an
	x = l0 + 40
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8))) = ao
	*I(p.Add(a, v(u(b))+120)) = f
	*I(p.Add(a, v(u(b))+96)) = f
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(b))+152)) = K
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 176, 8))) = L
	*J(p.Add(a, v(u(b))+104)) = K
	*J(p.Add(a, v(u(b))+128)) = L
	aq = *D(p.Add(a, u(w)))
	ar = *D(p.Add(a, u(x)))
	N = base.F64_mul(base.F64_add(aq, ar), d(0.5))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 184, 8))) = N
	*D(p.Add(a, v(u(b))+112)) = N
	r = 0
	*I(p.Add(a, v(u(b))+92)) = r
	t = 0
	*J(p.Add(a, v(u(b))+84)) = t
	*I(p.Add(a, v(u(b))+80)) = r
	*J(p.Add(a, v(u(b))+72)) = t
	*I(p.Add(a, v(u(b))+68)) = r
	*J(p.Add(a, v(u(b))+60)) = t
	Fn30841(m, b+144, b+96, l1, b+84, b+72, b+60, l5)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	e = l2 + 1
	S = *I(p.Add(a, v(u(b))+60))
	T = *I(p.Add(a, v(u(b))+64))
	if S == T {
		goto c
	}
	c = b + 8
	q = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = q
	*J(p.Add(a, v(u(c))+8)) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = q
	*J(p.Add(a, v(u(c))+32)) = q
	y = 10841320
	*I(p.Add(a, u(c))) = y
	*I(p.Add(a, v(u(c))+24)) = y
	Fn30813(m, c)
	a = m.M
	Fn30864(m, c, b+60, l4)
	a = m.M
	U = Fn37599(m, b+8, b+60, e, l3, l4, l5)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto d
	}
	W = Fn37600(m, b+8, b+60, b+84, e, l3, l4, l5)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto d
	}
	Y = Fn37600(m, b+8, b+60, b+72, e, l3, l4, l5)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto c
	}
d:
	s = 0
e:
	ak = m.G0
	E = 16
	l = ak - E
	m.G0 = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = b + 60
	Fn30847(m, l+12)
	a = m.M
	m.G0 = l + E
	al = m.G0
	F = 16
	n = al - F
	m.G0 = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = b + 72
	Fn30847(m, n+12)
	a = m.M
	m.G0 = n + F
	am = m.G0
	G = 16
	o = am - G
	m.G0 = o
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4))) = b + 84
	Fn30847(m, o+12)
	a = m.M
	m.G0 = o + G
	H = s
f:
	m.G0 = b + 192
	return H
b:
	ai = Fn37601(m, l1, l3)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto g
	}
	H = ai
	goto f
a:
	ae = i(m.ExcTag)
	ap = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	af = m.G0
	A = 16
	g = af - A
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = b + 60
	Fn30847(m, g+12)
	a = m.M
	m.G0 = g + A
	ag = m.G0
	B = 16
	h = ag - B
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 72
	Fn30847(m, h+12)
	a = m.M
	m.G0 = h + B
	ah = m.G0
	C = 16
	k = ah - C
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 84
	Fn30847(m, k+12)
	a = m.M
	m.G0 = k + C
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(ap)
		m.ExcPending = 1
	}
g:
	return 0
c:
	aa = Fn37599(m, b+144, b+84, e, l3, l4, l5)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	z = 0
	if aa == z {
		s = z
		goto e
	}
	ac = Fn37599(m, b+96, b+72, e, l3, l4, l5)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	s = ac
	goto e
}
func Fn37599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	if 99 < u(l2) {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, u(l1)))
	if u(b-c) < 61 {
		goto a
	}
	d = Fn37593(m, l0, l1, l2+1, l3, l4, l5)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	return d
a:
	f = Fn37601(m, l1, l3)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
b:
	return 0
}
func Fn37647(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, H, b, e, K, L, N, c, t, O, P, Q, R, S, T, U i
	var V, w, W, X, Y, Z, x, f, aa, y, g, ab, z, h, r, ac i
	var A, k, ad, B, l, ae, C, n i
	var s, E, F, af, ag, o, ah j
	var ai, aj, G d
	q = 0
	s = 0
	H = m.G0
	b = H - 192
	m.G0 = b
	e = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4))) = e
	*I(p.Add(a, v(u(b))+144)) = e
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+160)), 0, 8))) = E
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+184)), 0, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(b+112)), 0, 8))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8))) = F
	*I(p.Add(a, v(u(b))+120)) = e
	*I(p.Add(a, v(u(b))+96)) = e
	af = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(b))+152)) = af
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(a, v(u(b))+128)) = ag
	ai = *D(p.Add(a, v(u(l0))+8))
	aj = *D(p.Add(a, v(u(l0))+32))
	G = base.F64_mul(base.F64_add(ai, aj), d(0.5))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 176, 8))) = G
	*D(p.Add(a, v(u(b))+104)) = G
	*I(p.Add(a, v(u(b))+92)) = q
	*J(p.Add(a, v(u(b))+84)) = s
	*I(p.Add(a, v(u(b))+80)) = q
	*J(p.Add(a, v(u(b))+72)) = s
	*I(p.Add(a, v(u(b))+68)) = q
	*J(p.Add(a, v(u(b))+60)) = s
	Fn30841(m, b+144, b+96, l1, b+84, b+72, b+60, l5)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(b))+60))
	N = *I(p.Add(a, v(u(b))+64))
	if L == N {
		goto b
	}
	c = b + 8
	o = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = o
	*J(p.Add(a, v(u(c))+8)) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = o
	*J(p.Add(a, v(u(c))+32)) = o
	t = 10841320
	*I(p.Add(a, u(c))) = t
	*I(p.Add(a, v(u(c))+24)) = t
	Fn30813(m, c)
	a = m.M
	Fn30864(m, c, b+60, l4)
	a = m.M
	O = Fn37651(m, b+8, b+60, l2, l3, l4, l5)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto c
	}
	Q = Fn37652(m, b+8, b+60, b+84, l2, l3, l4, l5)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto c
	}
	S = Fn37652(m, b+8, b+60, b+72, l2, l3, l4, l5)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto b
	}
c:
	r = 0
d:
	ac = m.G0
	A = 16
	k = ac - A
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 60
	Fn30847(m, k+12)
	a = m.M
	m.G0 = k + A
	ad = m.G0
	B = 16
	l = ad - B
	m.G0 = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = b + 72
	Fn30847(m, l+12)
	a = m.M
	m.G0 = l + B
	ae = m.G0
	C = 16
	n = ae - C
	m.G0 = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = b + 84
	Fn30847(m, n+12)
	a = m.M
	m.G0 = n + C
	m.G0 = b + 192
	return r
a:
	Y = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Z = m.G0
	x = 16
	f = Z - x
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = b + 60
	Fn30847(m, f+12)
	a = m.M
	m.G0 = f + x
	aa = m.G0
	y = 16
	g = aa - y
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = b + 72
	Fn30847(m, g+12)
	a = m.M
	m.G0 = g + y
	ab = m.G0
	z = 16
	h = ab - z
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 84
	Fn30847(m, h+12)
	a = m.M
	m.G0 = h + z
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
	return 0
b:
	U = Fn37651(m, b+144, b+84, l2, l3, l4, l5)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	w = 0
	if U == w {
		r = w
		goto d
	}
	W = Fn37651(m, b+96, b+72, l2, l3, l4, l5)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	r = W
	goto d
}
func Fn37651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var O, b, P, Q, f, w, x, r, R, e, S, T, c, y, U, V i
	var W, X, Y, Z, aa, ab, z, ac, ad, ae, af, A, g, ag, B, h i
	var ah, C, k, ai, aj, s, ak, E, l, al, F, n, am, G, o, H i
	var an, ao, K, L, t, q, ap j
	var aq, ar, N d
	O = m.G0
	b = O - 192
	m.G0 = b
	if 99 < u(l2) {
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Q = *I(p.Add(a, u(l1)))
	if u(P-Q) < 61 {
		goto b
	}
	f = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4))) = f
	*I(p.Add(a, v(u(b))+144)) = f
	w = l0 + 16
	an = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+160)), 0, 8))) = an
	x = l0 + 40
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8))) = ao
	*I(p.Add(a, v(u(b))+120)) = f
	*I(p.Add(a, v(u(b))+96)) = f
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(b))+152)) = K
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 176, 8))) = L
	*J(p.Add(a, v(u(b))+104)) = K
	*J(p.Add(a, v(u(b))+128)) = L
	aq = *D(p.Add(a, u(w)))
	ar = *D(p.Add(a, u(x)))
	N = base.F64_mul(base.F64_add(aq, ar), d(0.5))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 184, 8))) = N
	*D(p.Add(a, v(u(b))+112)) = N
	r = 0
	*I(p.Add(a, v(u(b))+92)) = r
	t = 0
	*J(p.Add(a, v(u(b))+84)) = t
	*I(p.Add(a, v(u(b))+80)) = r
	*J(p.Add(a, v(u(b))+72)) = t
	*I(p.Add(a, v(u(b))+68)) = r
	*J(p.Add(a, v(u(b))+60)) = t
	Fn30841(m, b+144, b+96, l1, b+84, b+72, b+60, l5)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	e = l2 + 1
	S = *I(p.Add(a, v(u(b))+60))
	T = *I(p.Add(a, v(u(b))+64))
	if S == T {
		goto c
	}
	c = b + 8
	q = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = q
	*J(p.Add(a, v(u(c))+8)) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = q
	*J(p.Add(a, v(u(c))+32)) = q
	y = 10841320
	*I(p.Add(a, u(c))) = y
	*I(p.Add(a, v(u(c))+24)) = y
	Fn30813(m, c)
	a = m.M
	Fn30864(m, c, b+60, l4)
	a = m.M
	U = Fn37655(m, b+8, b+60, e, l3, l4, l5)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto d
	}
	W = Fn37656(m, b+8, b+60, b+84, e, l3, l4, l5)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto d
	}
	Y = Fn37656(m, b+8, b+60, b+72, e, l3, l4, l5)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto c
	}
d:
	s = 0
e:
	ak = m.G0
	E = 16
	l = ak - E
	m.G0 = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = b + 60
	Fn30847(m, l+12)
	a = m.M
	m.G0 = l + E
	al = m.G0
	F = 16
	n = al - F
	m.G0 = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = b + 72
	Fn30847(m, n+12)
	a = m.M
	m.G0 = n + F
	am = m.G0
	G = 16
	o = am - G
	m.G0 = o
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4))) = b + 84
	Fn30847(m, o+12)
	a = m.M
	m.G0 = o + G
	H = s
f:
	m.G0 = b + 192
	return H
b:
	ai = Fn37657(m, l1, l3)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto g
	}
	H = ai
	goto f
a:
	ae = i(m.ExcTag)
	ap = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	af = m.G0
	A = 16
	g = af - A
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = b + 60
	Fn30847(m, g+12)
	a = m.M
	m.G0 = g + A
	ag = m.G0
	B = 16
	h = ag - B
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 72
	Fn30847(m, h+12)
	a = m.M
	m.G0 = h + B
	ah = m.G0
	C = 16
	k = ah - C
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 84
	Fn30847(m, k+12)
	a = m.M
	m.G0 = k + C
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(ap)
		m.ExcPending = 1
	}
g:
	return 0
c:
	aa = Fn37655(m, b+144, b+84, e, l3, l4, l5)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	z = 0
	if aa == z {
		s = z
		goto e
	}
	ac = Fn37655(m, b+96, b+72, e, l3, l4, l5)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	s = ac
	goto e
}
func Fn37655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	if 99 < u(l2) {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, u(l1)))
	if u(b-c) < 61 {
		goto a
	}
	d = Fn37647(m, l0, l1, l2+1, l3, l4, l5)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	return d
a:
	f = Fn37657(m, l1, l3)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
b:
	return 0
}
func Fn37668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var n, E, a, c, F, G, H, K, L, N, O, P, Q, R, S, T i
	var r, U, V, W, X, s, e, Y, t, f, Z, w, g, o, aa, x i
	var h, ab, y, k, ac, z, l i
	var q, A, B, ad, ae, af j
	var ag, ah, C d
	n = 0
	q = 0
	E = m.G0
	a = E - 192
	m.G0 = a
	c = 10841392
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 4))) = c
	*I(p.Add(b, v(u(a))+144)) = c
	A = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = A
	B = *J(p.Add(b, base.MemoryEA(m, v(u(l0+40)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+184)), 0, 8))) = B
	*J(p.Add(b, base.MemoryEA(m, v(u(a+112)), 0, 8))) = A
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = B
	*I(p.Add(b, v(u(a))+120)) = c
	*I(p.Add(b, v(u(a))+96)) = c
	ad = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+152)) = ad
	ae = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, v(u(a))+128)) = ae
	ag = *D(p.Add(b, v(u(l0))+8))
	ah = *D(p.Add(b, v(u(l0))+32))
	C = base.F64_mul(base.F64_add(ag, ah), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 176, 8))) = C
	*D(p.Add(b, v(u(a))+104)) = C
	*I(p.Add(b, v(u(a))+92)) = n
	*J(p.Add(b, v(u(a))+84)) = q
	*I(p.Add(b, v(u(a))+80)) = n
	*J(p.Add(b, v(u(a))+72)) = q
	*I(p.Add(b, v(u(a))+68)) = n
	*J(p.Add(b, v(u(a))+60)) = q
	Fn32896(m, a+144, a+96, l1, a+84, a+72, a+60, l5)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(b, v(u(a))+60))
	H = *I(p.Add(b, v(u(a))+64))
	if G == H {
		goto b
	}
	Fn33228(m, a+8, a+60, l4)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn37670(m, a+8, a+60, l2, l3, l4, l5)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto c
	}
	O = Fn37671(m, a+8, a+60, a+84, l2, l3, l4, l5)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto c
	}
	Q = Fn37671(m, a+8, a+60, a+72, l2, l3, l4, l5)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto b
	}
c:
	o = 0
d:
	aa = m.G0
	x = 16
	h = aa - x
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 60
	Fn32902(m, h+12)
	b = m.M
	m.G0 = h + x
	ab = m.G0
	y = 16
	k = ab - y
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 72
	Fn32902(m, k+12)
	b = m.M
	m.G0 = k + y
	ac = m.G0
	z = 16
	l = ac - z
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 84
	Fn32902(m, l+12)
	b = m.M
	m.G0 = l + z
	m.G0 = a + 192
	return o
a:
	W = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	X = m.G0
	s = 16
	e = X - s
	m.G0 = e
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 60
	Fn32902(m, e+12)
	b = m.M
	m.G0 = e + s
	Y = m.G0
	t = 16
	f = Y - t
	m.G0 = f
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 72
	Fn32902(m, f+12)
	b = m.M
	m.G0 = f + t
	Z = m.G0
	w = 16
	g = Z - w
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 84
	Fn32902(m, g+12)
	b = m.M
	m.G0 = g + w
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
	return 0
b:
	S = Fn37670(m, a+144, a+84, l2, l3, l4, l5)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	r = 0
	if S == r {
		o = r
		goto d
	}
	U = Fn37670(m, a+96, a+72, l2, l3, l4, l5)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	o = U
	goto d
}
func Fn37670(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var K, a, L, N, e, s, t, o, O, c, P, Q, R, S, T, U i
	var V, W, X, Y, Z, w, aa, ab, ac, ad, x, f, ae, y, g, af i
	var z, h, ag, ah, q, ai, A, k, aj, B, l, ak, C, n, E i
	var al, am, F, G, r, an j
	var ao, ap, H d
	K = m.G0
	a = K - 192
	m.G0 = a
	if 99 < u(l2) {
		goto b
	}
	L = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 4)))
	N = *I(p.Add(b, u(l1)))
	if u(L-N) < 61 {
		goto b
	}
	e = 10841392
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 4))) = e
	*I(p.Add(b, v(u(a))+144)) = e
	s = l0 + 16
	al = *J(p.Add(b, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = al
	t = l0 + 40
	am = *J(p.Add(b, base.MemoryEA(m, v(u(t)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = am
	*I(p.Add(b, v(u(a))+120)) = e
	*I(p.Add(b, v(u(a))+96)) = e
	F = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+152)) = F
	G = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 176, 8))) = G
	*J(p.Add(b, v(u(a))+104)) = F
	*J(p.Add(b, v(u(a))+128)) = G
	ao = *D(p.Add(b, u(s)))
	ap = *D(p.Add(b, u(t)))
	H = base.F64_mul(base.F64_add(ao, ap), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 184, 8))) = H
	*D(p.Add(b, v(u(a))+112)) = H
	o = 0
	*I(p.Add(b, v(u(a))+92)) = o
	r = 0
	*J(p.Add(b, v(u(a))+84)) = r
	*I(p.Add(b, v(u(a))+80)) = o
	*J(p.Add(b, v(u(a))+72)) = r
	*I(p.Add(b, v(u(a))+68)) = o
	*J(p.Add(b, v(u(a))+60)) = r
	Fn32896(m, a+144, a+96, l1, a+84, a+72, a+60, l5)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = l2 + 1
	P = *I(p.Add(b, v(u(a))+60))
	Q = *I(p.Add(b, v(u(a))+64))
	if P == Q {
		goto c
	}
	Fn33236(m, a+8, a+60, l4)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn37674(m, a+8, a+60, c, l3, l4, l5)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto d
	}
	U = Fn37675(m, a+8, a+60, a+84, c, l3, l4, l5)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto d
	}
	W = Fn37675(m, a+8, a+60, a+72, c, l3, l4, l5)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto c
	}
d:
	q = 0
e:
	ai = m.G0
	A = 16
	k = ai - A
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 60
	Fn32902(m, k+12)
	b = m.M
	m.G0 = k + A
	aj = m.G0
	B = 16
	l = aj - B
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 72
	Fn32902(m, l+12)
	b = m.M
	m.G0 = l + B
	ak = m.G0
	C = 16
	n = ak - C
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 84
	Fn32902(m, n+12)
	b = m.M
	m.G0 = n + C
	E = q
f:
	m.G0 = a + 192
	return E
b:
	ag = Fn37676(m, l1, l3)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto g
	}
	E = ag
	goto f
a:
	ac = i(m.ExcTag)
	an = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	ad = m.G0
	x = 16
	f = ad - x
	m.G0 = f
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 60
	Fn32902(m, f+12)
	b = m.M
	m.G0 = f + x
	ae = m.G0
	y = 16
	g = ae - y
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 72
	Fn32902(m, g+12)
	b = m.M
	m.G0 = g + y
	af = m.G0
	z = 16
	h = af - z
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 84
	Fn32902(m, h+12)
	b = m.M
	m.G0 = h + z
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(an)
		m.ExcPending = 1
	}
g:
	return 0
c:
	Y = Fn37674(m, a+144, a+84, c, l3, l4, l5)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	w = 0
	if Y == w {
		q = w
		goto e
	}
	aa = Fn37674(m, a+96, a+72, c, l3, l4, l5)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	q = aa
	goto e
}
func Fn37674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	if 99 < u(l2) {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, u(l1)))
	if u(b-c) < 61 {
		goto a
	}
	d = Fn37668(m, l0, l1, l2+1, l3, l4, l5)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	return d
a:
	f = Fn37676(m, l1, l3)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
b:
	return 0
}
func Fn37721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var n, E, a, c, F, G, H, K, L, N, O, P, Q, R, S, T i
	var r, U, V, W, X, s, e, Y, t, f, Z, w, g, o, aa, x i
	var h, ab, y, k, ac, z, l i
	var q, A, B, ad, ae, af j
	var ag, ah, C d
	n = 0
	q = 0
	E = m.G0
	a = E - 192
	m.G0 = a
	c = 10841392
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 4))) = c
	*I(p.Add(b, v(u(a))+144)) = c
	A = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = A
	B = *J(p.Add(b, base.MemoryEA(m, v(u(l0+40)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+184)), 0, 8))) = B
	*J(p.Add(b, base.MemoryEA(m, v(u(a+112)), 0, 8))) = A
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = B
	*I(p.Add(b, v(u(a))+120)) = c
	*I(p.Add(b, v(u(a))+96)) = c
	ad = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+152)) = ad
	ae = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, v(u(a))+128)) = ae
	ag = *D(p.Add(b, v(u(l0))+8))
	ah = *D(p.Add(b, v(u(l0))+32))
	C = base.F64_mul(base.F64_add(ag, ah), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 176, 8))) = C
	*D(p.Add(b, v(u(a))+104)) = C
	*I(p.Add(b, v(u(a))+92)) = n
	*J(p.Add(b, v(u(a))+84)) = q
	*I(p.Add(b, v(u(a))+80)) = n
	*J(p.Add(b, v(u(a))+72)) = q
	*I(p.Add(b, v(u(a))+68)) = n
	*J(p.Add(b, v(u(a))+60)) = q
	Fn32896(m, a+144, a+96, l1, a+84, a+72, a+60, l5)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(b, v(u(a))+60))
	H = *I(p.Add(b, v(u(a))+64))
	if G == H {
		goto b
	}
	Fn33228(m, a+8, a+60, l4)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn37725(m, a+8, a+60, l2, l3, l4, l5)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto c
	}
	O = Fn37726(m, a+8, a+60, a+84, l2, l3, l4, l5)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto c
	}
	Q = Fn37726(m, a+8, a+60, a+72, l2, l3, l4, l5)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto b
	}
c:
	o = 0
d:
	aa = m.G0
	x = 16
	h = aa - x
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 60
	Fn32902(m, h+12)
	b = m.M
	m.G0 = h + x
	ab = m.G0
	y = 16
	k = ab - y
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 72
	Fn32902(m, k+12)
	b = m.M
	m.G0 = k + y
	ac = m.G0
	z = 16
	l = ac - z
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 84
	Fn32902(m, l+12)
	b = m.M
	m.G0 = l + z
	m.G0 = a + 192
	return o
a:
	W = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	X = m.G0
	s = 16
	e = X - s
	m.G0 = e
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 60
	Fn32902(m, e+12)
	b = m.M
	m.G0 = e + s
	Y = m.G0
	t = 16
	f = Y - t
	m.G0 = f
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 72
	Fn32902(m, f+12)
	b = m.M
	m.G0 = f + t
	Z = m.G0
	w = 16
	g = Z - w
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 84
	Fn32902(m, g+12)
	b = m.M
	m.G0 = g + w
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
	return 0
b:
	S = Fn37725(m, a+144, a+84, l2, l3, l4, l5)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	r = 0
	if S == r {
		o = r
		goto d
	}
	U = Fn37725(m, a+96, a+72, l2, l3, l4, l5)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	o = U
	goto d
}
func Fn37725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var K, a, L, N, e, s, t, o, O, c, P, Q, R, S, T, U i
	var V, W, X, Y, Z, w, aa, ab, ac, ad, x, f, ae, y, g, af i
	var z, h, ag, ah, q, ai, A, k, aj, B, l, ak, C, n, E i
	var al, am, F, G, r, an j
	var ao, ap, H d
	K = m.G0
	a = K - 192
	m.G0 = a
	if 99 < u(l2) {
		goto b
	}
	L = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 4)))
	N = *I(p.Add(b, u(l1)))
	if u(L-N) < 61 {
		goto b
	}
	e = 10841392
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 4))) = e
	*I(p.Add(b, v(u(a))+144)) = e
	s = l0 + 16
	al = *J(p.Add(b, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = al
	t = l0 + 40
	am = *J(p.Add(b, base.MemoryEA(m, v(u(t)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = am
	*I(p.Add(b, v(u(a))+120)) = e
	*I(p.Add(b, v(u(a))+96)) = e
	F = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+152)) = F
	G = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 176, 8))) = G
	*J(p.Add(b, v(u(a))+104)) = F
	*J(p.Add(b, v(u(a))+128)) = G
	ao = *D(p.Add(b, u(s)))
	ap = *D(p.Add(b, u(t)))
	H = base.F64_mul(base.F64_add(ao, ap), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 184, 8))) = H
	*D(p.Add(b, v(u(a))+112)) = H
	o = 0
	*I(p.Add(b, v(u(a))+92)) = o
	r = 0
	*J(p.Add(b, v(u(a))+84)) = r
	*I(p.Add(b, v(u(a))+80)) = o
	*J(p.Add(b, v(u(a))+72)) = r
	*I(p.Add(b, v(u(a))+68)) = o
	*J(p.Add(b, v(u(a))+60)) = r
	Fn32896(m, a+144, a+96, l1, a+84, a+72, a+60, l5)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = l2 + 1
	P = *I(p.Add(b, v(u(a))+60))
	Q = *I(p.Add(b, v(u(a))+64))
	if P == Q {
		goto c
	}
	Fn33236(m, a+8, a+60, l4)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn37729(m, a+8, a+60, c, l3, l4, l5)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto d
	}
	U = Fn37730(m, a+8, a+60, a+84, c, l3, l4, l5)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto d
	}
	W = Fn37730(m, a+8, a+60, a+72, c, l3, l4, l5)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto c
	}
d:
	q = 0
e:
	ai = m.G0
	A = 16
	k = ai - A
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 60
	Fn32902(m, k+12)
	b = m.M
	m.G0 = k + A
	aj = m.G0
	B = 16
	l = aj - B
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 72
	Fn32902(m, l+12)
	b = m.M
	m.G0 = l + B
	ak = m.G0
	C = 16
	n = ak - C
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 84
	Fn32902(m, n+12)
	b = m.M
	m.G0 = n + C
	E = q
f:
	m.G0 = a + 192
	return E
b:
	ag = Fn37731(m, l1, l3)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto g
	}
	E = ag
	goto f
a:
	ac = i(m.ExcTag)
	an = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	ad = m.G0
	x = 16
	f = ad - x
	m.G0 = f
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 60
	Fn32902(m, f+12)
	b = m.M
	m.G0 = f + x
	ae = m.G0
	y = 16
	g = ae - y
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 72
	Fn32902(m, g+12)
	b = m.M
	m.G0 = g + y
	af = m.G0
	z = 16
	h = af - z
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 84
	Fn32902(m, h+12)
	b = m.M
	m.G0 = h + z
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(an)
		m.ExcPending = 1
	}
g:
	return 0
c:
	Y = Fn37729(m, a+144, a+84, c, l3, l4, l5)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	w = 0
	if Y == w {
		q = w
		goto e
	}
	aa = Fn37729(m, a+96, a+72, c, l3, l4, l5)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	q = aa
	goto e
}
func Fn37729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	if 99 < u(l2) {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, u(l1)))
	if u(b-c) < 61 {
		goto a
	}
	d = Fn37721(m, l0, l1, l2+1, l3, l4, l5)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	return d
a:
	f = Fn37731(m, l1, l3)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
b:
	return 0
}
func Fn38676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var at, c, F, au, av, aw, ax, G, ay, az, n, o, aA, aB, H, K i
	var aC, q, r, s, L, N, aD, aE, t, O, d, w, P, Q, R, f i
	var x, aF, aG, aH, aI, y, S, T, aJ, aK, aL, U, z, aM, V, aN i
	var l, aO, W, X, A, aP, aQ, aR, aS, g, aT, aU, aV, aW, aX, aY i
	var aZ, Y, e, C, Z, aa, ab, a0, a1, D, a2, a3, ac, ad, ae, a4 i
	var a5, af, a6, ag, a7, a8, ah, a9, ai, ba, bb, bc, bd, be, bf, bg i
	var bh, aj, ak, bi, bj, E, bk, bl, bm, al, bn, am, an, bo, bp, bq i
	var br, bs, bt, bu, bv, bw, h, bx, by, bz, bA, bB, ao, bC, bD, bE i
	var bF, bG, bH, bI, bJ, bK, bL, ap, bM, bN, aq, bO, bP, ar, bQ, bR i
	var as, bS, k i
	var bT, bU j
	_ = bs
	at = m.G0
	c = at - 336
	m.G0 = c
	F = 1
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if au != F {
		goto h
	}
	av = *I(p.Add(a, v(u(l2))+64))
	aw = *I(p.Add(a, v(u(l2))+68))
	if u(av+1) < u(aw) {
		k = F
		goto b
	}
h:
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 72, 1))))
	if ax != 1 {
		goto i
	}
	G = 1
	ay = *I(p.Add(a, v(u(l5))+64))
	az = *I(p.Add(a, v(u(l5))+68))
	if u(ay+G) < u(az) {
		k = G
		goto b
	}
i:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 332, 4))) = n
	o = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(c))+328)) = o
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	aB = *I(p.Add(a, v(u(l5))+12))
	H = aA + aB*44
	K = *I(p.Add(a, v(u(l5))+16))
	if -1 < K {
		goto j
	}
	q = H + 4
k:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	*I(p.Add(a, v(u(c))+324)) = r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	*I(p.Add(a, v(u(c))+320)) = s
	L = *I(p.Add(a, u(l5)))
	N = *I(p.Add(a, u(l2)))
	aD = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+316)) = aD
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+312)) = aE
	t = 0
	*I(p.Add(a, v(u(c))+308)) = t
	*I(p.Add(a, v(u(c))+304)) = t
	*I(p.Add(a, v(u(c))+300)) = t
	O = c + 328
	d = c + 308
	w = c + 304
	P = c + 300
	Q = c + 316
	R = c + 312
	f = 24
	x = l5 + f
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	aG = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = aF + aG*f
	aH = *I(p.Add(a, u(O)))
	aI = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = aH + aI*f + f
	y = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = y + f
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = y
	S = y
l:
	T = *I(p.Add(a, u(d)))
	aJ = *I(p.Add(a, u(P)))
	if T == aJ {
		U = S
		goto m
	}
	aK = Fn29510(m, N, T, l2+f, x, l9)
	a = m.M
	if aK != 0 {
		goto n
	}
	aL = *I(p.Add(a, u(w)))
	U = aL
m:
	*I(p.Add(a, u(d))) = U
	l = 1
	*B(p.Add(a, v(u(c))+296)) = b(l)
	*I(p.Add(a, v(u(c))+292)) = n
	*I(p.Add(a, v(u(c))+288)) = o
	aO = *I(p.Add(a, v(u(c))+304))
	*I(p.Add(a, v(u(c))+284)) = aO
	Fn29670(m, c+284, l)
	a = m.M
	W = *I(p.Add(a, v(u(c))+304))
	*I(p.Add(a, v(u(c))+308)) = W
	X = 24
	*I(p.Add(a, v(u(c))+304)) = W + X
	A = l2 + X
	Fn29670(m, c+284, 1)
	a = m.M
o:
	aP = *I(p.Add(a, v(u(c))+304))
	aQ = *I(p.Add(a, v(u(c))+300))
	if aP == aQ {
		k = l
		goto b
	}
	aR = *I(p.Add(a, v(u(c))+308))
	aS = Fn29510(m, 0-N, aR, A, x, l9)
	a = m.M
	if aS != 0 {
		k = l
		goto b
	}
	g = 0
	*B(p.Add(a, v(u(c))+280)) = b(g)
	aT = 1
	*B(p.Add(a, v(u(c))+276)) = b(aT)
	*I(p.Add(a, v(u(c))+272)) = n
	*I(p.Add(a, v(u(c))+268)) = o
	aU = *I(p.Add(a, v(u(c))+284))
	*I(p.Add(a, v(u(c))+264)) = aU
	aV = *I(p.Add(a, v(u(c))+304))
	*I(p.Add(a, v(u(c))+260)) = aV
	aW = *I(p.Add(a, v(u(c))+308))
	*I(p.Add(a, v(u(c))+256)) = aW
	aX = *I(p.Add(a, v(u(c))+316))
	*I(p.Add(a, v(u(c))+252)) = aX
	*I(p.Add(a, v(u(c))+248)) = l2
	aY = *I(p.Add(a, v(u(l5))+56))
	*I(p.Add(a, v(u(c))+244)) = aY
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 76, 4)))
	*I(p.Add(a, v(u(c))+240)) = aZ
	*I(p.Add(a, v(u(c))+236)) = g
	*I(p.Add(a, v(u(c))+232)) = g
	*I(p.Add(a, v(u(c))+228)) = g
	Y = c + 320
	e = c + 236
	C = c + 232
	Z = c + 228
	aa = c + 244
	ab = c + 240
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	a1 = *I(p.Add(a, v(u(l5))+56))
	D = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = a0 + (g-a1)*D
	a2 = *I(p.Add(a, u(Y)))
	a3 = *I(p.Add(a, v(u(l5))+60))
	ac = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4))) = a2 + (g-a3)*D + ac
	ad = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = ad + ac
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = ad
p:
	ae = *I(p.Add(a, u(e)))
	a4 = *I(p.Add(a, u(Z)))
	if ae == a4 {
		goto d
	}
	a5 = Fn29510(m, L, ae+-24, l5+D, A, l9)
	a = m.M
	if a5 == 0 {
		goto d
	}
	af = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = af + -24
	*I(p.Add(a, u(C))) = af
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	ag = 1
	*I(p.Add(a, u(aa))) = a6 + ag
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	*I(p.Add(a, u(ab))) = a7 + ag
	goto p
b:
	m.G0 = c + 336
	return k
j:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 28, 4)))
	q = aC + K*24
	goto k
n:
	z = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = z + 24
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	V = 1
	*I(p.Add(a, u(Q))) = aM + V
	*I(p.Add(a, u(w))) = z
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	*I(p.Add(a, u(R))) = aN + V
	S = z
	goto l
q:
	k = 0
	goto b
r:
	ah = 1
	*B(p.Add(a, v(u(c))+224)) = b(ah)
	*I(p.Add(a, v(u(c))+220)) = r
	*I(p.Add(a, v(u(c))+216)) = s
	a9 = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+212)) = a9
	Fn30981(m, c+212, ah)
	a = m.M
	ai = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+236)) = ai
	*I(p.Add(a, v(u(c))+232)) = ai + -24
	Fn30981(m, c+212, 1)
	a = m.M
s:
	ba = *I(p.Add(a, v(u(c))+232))
	bb = *I(p.Add(a, v(u(c))+228))
	if ba == bb {
		goto e
	}
	bc = *I(p.Add(a, v(u(c))+236))
	bd = Fn29510(m, 0-L, bc+-24, x, A, l9)
	a = m.M
	if bd != 0 {
		goto e
	}
	if l0 != l3 {
		goto a
	}
	be = *I(p.Add(a, v(u(l2))+12))
	bf = *I(p.Add(a, v(u(l5))+12))
	if be != bf {
		goto a
	}
	bg = *I(p.Add(a, v(u(l2))+16))
	bh = *I(p.Add(a, v(u(l5))+16))
	if bg != bh {
		goto a
	}
	if l6 == 0 {
		goto t
	}
	aj = *I(p.Add(a, v(u(c))+244))
	ak = *I(p.Add(a, v(u(c))+316))
	if l7 == 0 {
		goto u
	}
	if ak < aj {
		goto f
	}
u:
	if ak < aj {
		goto a
	}
g:
	bL = *I(p.Add(a, v(u(c))+236))
	ap = -24
	*I(p.Add(a, v(u(c))+236)) = bL + ap
	bM = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+232)) = bM + ap
	bN = *I(p.Add(a, v(u(c))+244))
	aq = 1
	*I(p.Add(a, v(u(c))+244)) = bN + aq
	Fn30981(m, c+212, aq)
	a = m.M
	bO = *I(p.Add(a, v(u(c))+240))
	*I(p.Add(a, v(u(c))+240)) = bO + 1
	goto s
d:
	a8 = *I(p.Add(a, u(C)))
	*I(p.Add(a, u(e))) = a8
	goto r
e:
	bP = *I(p.Add(a, v(u(c))+308))
	ar = 24
	*I(p.Add(a, v(u(c))+308)) = bP + ar
	bQ = *I(p.Add(a, v(u(c))+304))
	*I(p.Add(a, v(u(c))+304)) = bQ + ar
	bR = *I(p.Add(a, v(u(c))+316))
	as = 1
	*I(p.Add(a, v(u(c))+316)) = bR + as
	Fn29670(m, c+284, as)
	a = m.M
	bS = *I(p.Add(a, v(u(c))+312))
	*I(p.Add(a, v(u(c))+312)) = bS + 1
	goto o
a:
	E = 0
	*B(p.Add(a, v(u(c))+208)) = b(E)
	*B(p.Add(a, v(u(c))+204)) = b(E)
	*I(p.Add(a, v(u(c))+200)) = r
	*I(p.Add(a, v(u(c))+196)) = s
	bk = *I(p.Add(a, v(u(c))+212))
	*I(p.Add(a, v(u(c))+192)) = bk
	bl = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+180)) = bl
	bm = *I(p.Add(a, v(u(c))+232))
	al = -24
	*I(p.Add(a, v(u(c))+188)) = bm + al
	bn = *I(p.Add(a, v(u(c))+236))
	*I(p.Add(a, v(u(c))+184)) = bn + al
	*I(p.Add(a, v(u(c))+176)) = l5
	am = Fn29490(m, c+8)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 160, 4))) = E
	an = -1
	*I(p.Add(a, v(u(c))+60)) = an
	*I(p.Add(a, v(u(c))+44)) = l0
	*I(p.Add(a, v(u(c))+124)) = an
	*I(p.Add(a, v(u(c))+108)) = l3
	bo = *I(p.Add(a, v(u(c))+316))
	*I(p.Add(a, v(u(c))+56)) = bo
	bT = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+48)) = bT
	bp = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+120)) = bp
	bU = *J(p.Add(a, v(u(l5))+12))
	*J(p.Add(a, v(u(c))+112)) = bU
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(l10)), 4, 4)))
	br = *I(p.Add(a, u(l10)))
	bs = Fn38682(m, c+248, c+176, am, l8, l9, l10)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto v
	}
	bu = *I(p.Add(a, v(u(l10))+4))
	*I(p.Add(a, v(u(c))+4)) = bu
	bv = *I(p.Add(a, u(l10)))
	*I(p.Add(a, u(c))) = bv + (bq - br)
	bw = *I(p.Add(a, u(c)))
	h = bw
w:
	bx = *I(p.Add(a, v(u(c))+4))
	if h == bx {
		goto x
	}
	by = *I(p.Add(a, base.MemoryEA(m, v(u(h+32)), 0, 4)))
	switch by + -1 {
	case 0, 2:
		goto y
	case 1:
		goto z
	case 3:
		goto A
	default:
	}
c:
	h = h + 168
	goto w
f:
	bi = *I(p.Add(a, v(u(c))+240))
	bj = *I(p.Add(a, v(u(c))+312))
	if bi == bj+1 {
		goto g
	}
	goto a
t:
	if l7 == 0 {
		goto a
	}
	goto f
v:
	return 0
B:
	if bK != 0 {
		goto q
	}
	goto g
x:
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4)))
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(bJ)), 9, 1))))
	goto B
y:
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(h+88)), 0, 4)))
	if bH != 0 {
		goto c
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4)))
	Fn37979(m, bI)
	a = m.M
	goto c
A:
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4)))
	Fn38103(m, bF)
	a = m.M
	bG = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l11)), 8, 1))) = b(bG)
	goto c
z:
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(l11)), 4, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 4, 4)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(h+104)), 0, 4)))
	ao = bA + bB*44
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 32, 4)))
	bD = *I(p.Add(a, v(u(ao))+28))
	if bC != bD {
		goto c
	}
	bE = *I(p.Add(a, u(l11)))
	Fn37903(m, bE)
	a = m.M
	goto c
}
func Fn41198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var L, bd, c, A, aa, be, bf, bg, bh, C, e, bi, bj, w, ab, N i
	var O, g, f, bk, bl, bm, bn, bo, bp, ac, bq, br, ad, bs, bt, ae i
	var af, bu, bv, ag, ah, ai, P, bw, aj, ak, Q, al, bx, by, bz, am i
	var bA, bB, an, ao, ap, bC, aq, bD, bE, bF, bG, bH, bI, bJ, bK, ar i
	var h, as, bL, at, au, bM, bN, bO, bP, av, k, aw, bQ, ax, ay, bR i
	var bS, bT, bU, bV, bW, bX, az, l, aA, bY, aB, aC, aD, bZ, b0, b1 i
	var b2, aE, n, aF, b3, aG, R, S, H, aH, T, E, b4, b5, y, b6 i
	var aI, b7, b8, aJ, aK, b9, ca, F, cb, cc, cd, ce, cf, cg, U, aL i
	var ch, ci, cj, ck, cl, cm, cn, co, aM, o, aN, cp, aO, aP, cq, cr i
	var cs, ct, aQ, q, aR, cu, aS, aT, cv, cw, cx, cy, cz, cA, cB, aU i
	var r, aV, cC, aW, aX, aY, cD, cE, cF, cG, aZ, s, a0, cH, a1, V i
	var K, W, X, G, cI, cJ, x, Y, cK, cL, cM, cN, a2, cO, a3, cP i
	var cQ, a4, a5, a6, a7, a8, z, a9, ba, cR, bb, bc, cS, t i
	var Z, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7 j
	var c8, c9, da, db, dc j
	var dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds d
	L = 0
	bd = m.G0
	c = bd - 208
	m.G0 = c
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 32, 4)))
	if A == L {
		t = L
		goto a
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 96, 1))))
	if be != 1 {
		goto l
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	bg = *I(p.Add(a, v(u(aa))+72))
	if bf == bg {
		goto m
	}
l:
	bh = Fn30960(m, l0)
	a = m.M
	if base.B2i32(bh == 2) == 0 {
		t = L
		goto a
	}
m:
	C = 0
	e = c + 184
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	w = l3 + 32
	ab = Fn30960(m, l0)
	a = m.M
	N = base.B2i32(ab == 2)
	O = 0
	Z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = Z
	*J(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 8))) = Z
	*J(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 8))) = Z
	g = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 208, 4)))
	f = *I(p.Add(a, v(u(w))+204))
	bk = *I(p.Add(a, v(u(w))+180))
	bl = *I(p.Add(a, v(u(w))+184))
	if bk|bl != 0 {
		goto n
	}
	bm = *I(p.Add(a, u(w)))
	if bm != 2 {
		goto o
	}
	*I(p.Add(a, u(e))) = 2
	bn = i(*B(p.Add(a, v(u(w))+169)))
	if bn != 0 {
		goto p
	}
	*I(p.Add(a, v(u(e))+4)) = 2
	bo = Fn29628(m, f, N)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = bo
	bp = Fn29628(m, g, O)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = bp
	ac = l3 + 40
	bq = Fn29294(m, bi, ac)
	a = m.M
	*B(p.Add(a, v(u(e))+8)) = b(bq)
	br = Fn29294(m, bj, ac)
	a = m.M
	ad = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 23, 1))) = b(base.B2i32(g != ad))
	*B(p.Add(a, v(u(e))+21)) = b(base.B2i32(f != ad))
	*B(p.Add(a, v(u(e))+10)) = b(br)
e:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 201, 1))))
	al = *I(p.Add(a, u(l0)))
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 96, 1))))
	if bx != 1 {
		F = 0
		goto b
	}
	by = *I(p.Add(a, v(u(l0))+4))
	bz = *I(p.Add(a, v(u(al))+72))
	if by != bz {
		F = 0
		goto b
	}
	am = 0
	bA = i(*B(p.Add(a, v(u(e))+8)))
	if bA&1 == am {
		F = am
		goto b
	}
	bB = i(*B(p.Add(a, v(u(e))+10)))
	if bB&1 != 0 {
		F = 0
		goto b
	}
	cT = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = cT
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 10841320
	cU = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = cU
	base.MemoryCopy(m, c+40, l2+24, i(144))
	an = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 4))) = an
	ao = 1
	*I(p.Add(a, v(u(c))+112)) = ao
	if Q&ao == an {
		goto q
	}
	*I(p.Add(a, v(u(c))+120)) = 1
	ap = 4
	*I(p.Add(a, v(u(c))+56)) = ap
	bC = i(*B(p.Add(a, v(u(e))+11)))
	if bC != 0 {
		goto r
	}
	aq = ap
s:
	*I(p.Add(a, v(u(c))+40)) = aq
t:
	cV = *J(p.Add(a, v(u(l3))+48))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = cV
	cW = *J(p.Add(a, base.MemoryEA(m, v(u(l3+56)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = cW
	aK = 96
	cX = *J(p.Add(a, base.MemoryEA(m, v(u(l3+aK)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8))) = cX
	cY = *J(p.Add(a, base.MemoryEA(m, v(u(l3+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aK)), 0, 8))) = cY
	cZ = *J(p.Add(a, base.MemoryEA(m, v(u(l3+120)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = cZ
	c0 = *J(p.Add(a, base.MemoryEA(m, v(u(l3+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = c0
	b9 = 0
	*B(p.Add(a, v(u(c))+116)) = b(b9)
	c1 = *J(p.Add(a, v(u(l3))+88))
	*J(p.Add(a, v(u(c))+80)) = c1
	c2 = *J(p.Add(a, v(u(l3))+112))
	*J(p.Add(a, v(u(c))+144)) = c2
	Fn41203(m, l4, c+16)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto f
	}
	F = 1
b:
	cb = Fn30960(m, l0)
	a = m.M
	if base.B2i32(cb == 2) == 0 {
		t = C
		goto a
	}
	if A == 1 {
		goto u
	}
	cc = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 21, 1))))
	if cc != 1 {
		t = C
		goto a
	}
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 1))))
	if cd&1 == 0 {
		goto g
	}
	t = C
a:
	m.G0 = c + 208
	return t
n:
	ai = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 10, 1))) = b(base.B2i32(g == ai))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(f == ai))
	P = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))) = b(base.B2i32(g == P))
	bw = base.B2i32(f == P)
	*B(p.Add(a, v(u(e))+9)) = b(bw)
	*I(p.Add(a, v(u(e))+4)) = 1
	if f == P {
		goto v
	}
	aj = 1
w:
	if ab == 2 {
		goto x
	}
	ak = 1
y:
	*I(p.Add(a, u(e))) = ak
	goto e
o:
	bu = Fn29628(m, f, N)
	a = m.M
	*I(p.Add(a, u(e))) = bu
	bv = Fn29628(m, g, O)
	a = m.M
	ag = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 10, 1))) = b(base.B2i32(g == ag))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(f == ag))
	*I(p.Add(a, v(u(e))+4)) = bv
	ah = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))) = b(base.B2i32(g == ah))
	*B(p.Add(a, v(u(e))+9)) = b(base.B2i32(f == ah))
	goto e
p:
	bs = Fn29628(m, g, O)
	a = m.M
	*I(p.Add(a, v(u(e))+4)) = bs
	bt = Fn29628(m, f, N)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = 2
	*I(p.Add(a, v(u(e))+12)) = bt
	ae = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 1))) = b(base.B2i32(f != ae))
	af = -1
	*B(p.Add(a, v(u(e))+21)) = b(base.B2i32(f != af))
	*B(p.Add(a, v(u(e))+11)) = b(base.B2i32(g != af))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(g != ae))
	goto e
v:
	aj = 3
	goto w
x:
	ak = aj
	goto y
q:
	bD = i(*B(p.Add(a, v(u(e))+11)))
	if bD != 1 {
		goto z
	}
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if bF != 0 {
		goto A
	}
	bG = *I(p.Add(a, v(u(l1))+12))
	Fn31171(m, l1, bG, l1+16)
	a = m.M
	bH = 1
	*B(p.Add(a, v(u(l1))+32)) = b(bH)
A:
	bI = *I(p.Add(a, v(u(l1))+16))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	bK = m.G0
	ar = 32
	h = bK - ar
	m.G0 = h
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8))) = 4607182418800017408
	as = h + 24
	dd = Fn29585(m, bE, bI, bJ, as)
	a = m.M
	*D(p.Add(a, v(u(h))+16)) = dd
	*J(p.Add(a, v(u(h))+8)) = 0
	bL = Fn29574(m, h+16, h+8, as)
	a = m.M
	de = *D(p.Add(a, v(u(h))+16))
	m.G0 = h + ar
	if base.F64_gt(de, d(0)) != 0 {
		goto B
	}
	at = -1
C:
	if bL != 0 {
		goto D
	}
	au = at
E:
	bM = *I(p.Add(a, v(u(l1))+8))
	bN = *I(p.Add(a, v(u(l1))+12))
	bO = *I(p.Add(a, v(u(l0))+12))
	bP = m.G0
	av = 32
	k = bP - av
	m.G0 = k
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 8))) = 4607182418800017408
	aw = k + 24
	df = Fn29585(m, bM, bN, bO, aw)
	a = m.M
	*D(p.Add(a, v(u(k))+16)) = df
	*J(p.Add(a, v(u(k))+8)) = 0
	bQ = Fn29574(m, k+16, k+8, aw)
	a = m.M
	dg = *D(p.Add(a, v(u(k))+16))
	m.G0 = k + av
	if base.F64_gt(dg, d(0)) != 0 {
		goto F
	}
	ax = -1
G:
	if bQ != 0 {
		goto H
	}
	ay = ax
I:
	bR = *I(p.Add(a, v(u(l1))+8))
	bS = *I(p.Add(a, v(u(l1))+12))
	bT = i(*B(p.Add(a, v(u(l1))+32)))
	if bT != 0 {
		goto J
	}
	bU = *I(p.Add(a, v(u(l1))+12))
	Fn31171(m, l1, bU, l1+16)
	a = m.M
	bV = 1
	*B(p.Add(a, v(u(l1))+32)) = b(bV)
J:
	bW = *I(p.Add(a, v(u(l1))+16))
	bX = m.G0
	az = 32
	l = bX - az
	m.G0 = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 8))) = 4607182418800017408
	aA = l + 24
	dh = Fn29585(m, bR, bS, bW, aA)
	a = m.M
	*D(p.Add(a, v(u(l))+16)) = dh
	*J(p.Add(a, v(u(l))+8)) = 0
	bY = Fn29574(m, l+16, l+8, aA)
	a = m.M
	di = *D(p.Add(a, v(u(l))+16))
	m.G0 = l + az
	if base.F64_gt(di, d(0)) != 0 {
		goto K
	}
	aB = -1
L:
	if bY != 0 {
		goto M
	}
	aC = aB
N:
	S = au
	H = ay
	aH = 3
	T = aC
O:
	E = c + 8
	if S != 0 {
		goto h
	}
	if H != T {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = 17179869188
c:
	b4 = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+56)) = b4
	b5 = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, v(u(c))+120)) = b5
	*I(p.Add(a, v(u(c))+4)) = aH
	y = c + 16
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 4))) = b6
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 40, 4)))
	b7 = base.B2i32(aI != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 100, 1))) = b(b7)
	if aI != 3 {
		goto P
	}
	*I(p.Add(a, v(u(y))+40)) = 4
P:
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 104, 4)))
	switch b8 + -2 {
	case 0:
		goto Q
	case 1:
		aJ = 4
		goto i
	default:
	}
R:
	goto t
r:
	aq = 3
	goto s
z:
	aD = 0
	bZ = *I(p.Add(a, v(u(l1))+8))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b2 = m.G0
	aE = 32
	n = b2 - aE
	m.G0 = n
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 8))) = 4607182418800017408
	aF = n + 24
	dj = Fn29585(m, bZ, b0, b1, aF)
	a = m.M
	*D(p.Add(a, v(u(n))+16)) = dj
	*J(p.Add(a, v(u(n))+8)) = 0
	b3 = Fn29574(m, n+16, n+8, aF)
	a = m.M
	dk = *D(p.Add(a, v(u(n))+16))
	m.G0 = n + aE
	if base.F64_gt(dk, d(0)) != 0 {
		goto S
	}
	aG = -1
T:
	if b3 != 0 {
		goto U
	}
	R = aG
V:
	S = R
	H = R
	aH = 4
	T = aD
	goto O
B:
	at = 1
	goto C
D:
	au = 0
	goto E
F:
	ax = 1
	goto G
H:
	ay = 0
	goto I
K:
	aB = 1
	goto L
M:
	aC = 0
	goto N
S:
	aG = 1
	goto T
U:
	R = aD
	goto V
h:
	if T*H == -1 {
		goto W
	}
	if S == -1 {
		goto X
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = 8589934593
	goto c
W:
	if H == -1 {
		goto Y
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = 8589934593
	goto c
X:
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = 4294967298
	goto c
Y:
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = 4294967298
	goto c
i:
	*I(p.Add(a, v(u(y))+104)) = aJ
	goto R
Q:
	aJ = 1
	goto i
f:
	return 0
g:
	c3 = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = c3
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 10841320
	c4 = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = c4
	base.MemoryCopy(m, c+40, l2+24, i(144))
	cg = *I(p.Add(a, u(w)))
	if u(cg) < 2 {
		goto Z
	}
	U = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 1))) = b(U)
	if Q&U != 0 {
		goto aa
	}
	aL = U
ab:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4))) = aL
ac:
	a4 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 4))) = a4
	a5 = base.B2i32(A != 1)
	if A != 1 {
		goto ad
	}
	a6 = a4
ae:
	a7 = l3 + a6
	c5 = *J(p.Add(a, base.MemoryEA(m, v(u(a7+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = c5
	a8 = 56
	c6 = *J(p.Add(a, base.MemoryEA(m, v(u(a7+a8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = c6
	z = l3 + a5*a8
	a9 = 96
	c7 = *J(p.Add(a, base.MemoryEA(m, v(u(z+a9)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8))) = c7
	c8 = *J(p.Add(a, base.MemoryEA(m, v(u(z+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+a9)), 0, 8))) = c8
	c9 = *J(p.Add(a, base.MemoryEA(m, v(u(z+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = c9
	da = *J(p.Add(a, base.MemoryEA(m, v(u(z+120)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = da
	*I(p.Add(a, v(u(c))+112)) = 2
	db = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 88, 8)))
	*J(p.Add(a, v(u(c))+80)) = db
	dc = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 112, 8)))
	*J(p.Add(a, v(u(c))+144)) = dc
	if A != 1 {
		goto af
	}
	ba = c + 195
ag:
	cR = i(*B(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 1))))
	bb = 3
	*I(p.Add(a, v(u(c))+56)) = bb
	if cR&1 != 0 {
		goto ah
	}
	bc = 4
ai:
	*I(p.Add(a, v(u(c))+40)) = bc
	Fn41203(m, l4, c+16)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto f
	}
	t = F | (a5&Q ^ 1)
	goto a
u:
	ce = i(*B(p.Add(a, v(u(e))+9)))
	if ce != 1 {
		t = C
		goto a
	}
	cf = i(*B(p.Add(a, v(u(e))+10)))
	if cf&1 != 0 {
		t = C
		goto a
	}
	goto g
Z:
	ch = i(*B(p.Add(a, v(u(e))+11)))
	if ch != 1 {
		goto aj
	}
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	cj = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if cj != 0 {
		goto ak
	}
	ck = *I(p.Add(a, v(u(l1))+12))
	Fn31171(m, l1, ck, l1+16)
	a = m.M
	cl = 1
	*B(p.Add(a, v(u(l1))+32)) = b(cl)
ak:
	cm = *I(p.Add(a, v(u(l1))+16))
	cn = *I(p.Add(a, v(u(l0))+8))
	co = m.G0
	aM = 32
	o = co - aM
	m.G0 = o
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 8))) = 4607182418800017408
	aN = o + 24
	dl = Fn29585(m, ci, cm, cn, aN)
	a = m.M
	*D(p.Add(a, v(u(o))+16)) = dl
	*J(p.Add(a, v(u(o))+8)) = 0
	cp = Fn29574(m, o+16, o+8, aN)
	a = m.M
	dm = *D(p.Add(a, v(u(o))+16))
	m.G0 = o + aM
	if base.F64_gt(dm, d(0)) != 0 {
		goto al
	}
	aO = -1
am:
	if cp != 0 {
		goto an
	}
	aP = aO
ao:
	cq = *I(p.Add(a, v(u(l1))+8))
	cr = *I(p.Add(a, v(u(l1))+12))
	cs = *I(p.Add(a, v(u(l0))+8))
	ct = m.G0
	aQ = 32
	q = ct - aQ
	m.G0 = q
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 8))) = 4607182418800017408
	aR = q + 24
	dn = Fn29585(m, cq, cr, cs, aR)
	a = m.M
	*D(p.Add(a, v(u(q))+16)) = dn
	*J(p.Add(a, v(u(q))+8)) = 0
	cu = Fn29574(m, q+16, q+8, aR)
	a = m.M
	do = *D(p.Add(a, v(u(q))+16))
	m.G0 = q + aQ
	if base.F64_gt(do, d(0)) != 0 {
		goto ap
	}
	aS = -1
aq:
	if cu != 0 {
		goto ar
	}
	aT = aS
as:
	cv = *I(p.Add(a, v(u(l1))+8))
	cw = *I(p.Add(a, v(u(l1))+12))
	cx = i(*B(p.Add(a, v(u(l1))+32)))
	if cx != 0 {
		goto at
	}
	cy = *I(p.Add(a, v(u(l1))+12))
	Fn31171(m, l1, cy, l1+16)
	a = m.M
	cz = 1
	*B(p.Add(a, v(u(l1))+32)) = b(cz)
at:
	cA = *I(p.Add(a, v(u(l1))+16))
	cB = m.G0
	aU = 32
	r = cB - aU
	m.G0 = r
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 8))) = 4607182418800017408
	aV = r + 24
	dp = Fn29585(m, cv, cw, cA, aV)
	a = m.M
	*D(p.Add(a, v(u(r))+16)) = dp
	*J(p.Add(a, v(u(r))+8)) = 0
	cC = Fn29574(m, r+16, r+8, aV)
	a = m.M
	dq = *D(p.Add(a, v(u(r))+16))
	m.G0 = r + aU
	if base.F64_gt(dq, d(0)) != 0 {
		goto au
	}
	aW = -1
av:
	if cC != 0 {
		goto aw
	}
	aX = aW
ax:
	K = aT
	W = aP
	X = aX
ay:
	G = c + 8
	if W != 0 {
		goto j
	}
	if K != X {
		goto j
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = 17179869188
d:
	cI = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = cI
	cJ = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4))) = cJ
	*I(p.Add(a, v(u(c))+4)) = 0
	x = c + 16
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 40, 4)))
	if u(Y+-1) < 2 {
		goto az
	}
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 104, 4)))
	if 1 < u(cK+-1) {
		goto aA
	}
az:
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	*I(p.Add(a, v(u(x))+24)) = cL
aA:
	cM = base.B2i32(Y != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 100, 1))) = b(cM)
	if Y != 3 {
		goto aB
	}
	*I(p.Add(a, v(u(x))+40)) = 4
aB:
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 104, 4)))
	switch cN + -2 {
	case 0:
		goto aC
	case 1:
		a2 = 4
		goto k
	default:
	}
aD:
	cO = *I(p.Add(a, v(u(c))+56))
	a3 = 4
	cP = *I(p.Add(a, v(u(c))+120))
	cQ = base.B2i32(cO == a3) & base.B2i32(cP == a3)
	*B(p.Add(a, v(u(c))+116)) = b(cQ)
	goto ac
aa:
	aL = 4
	goto ab
aj:
	aY = 0
	cD = *I(p.Add(a, v(u(l1))+8))
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	cF = *I(p.Add(a, v(u(l0))+8))
	cG = m.G0
	aZ = 32
	s = cG - aZ
	m.G0 = s
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 8))) = 4607182418800017408
	a0 = s + 24
	dr = Fn29585(m, cD, cE, cF, a0)
	a = m.M
	*D(p.Add(a, v(u(s))+16)) = dr
	*J(p.Add(a, v(u(s))+8)) = 0
	cH = Fn29574(m, s+16, s+8, a0)
	a = m.M
	ds = *D(p.Add(a, v(u(s))+16))
	m.G0 = s + aZ
	if base.F64_gt(ds, d(0)) != 0 {
		goto aE
	}
	a1 = -1
aF:
	if cH != 0 {
		goto aG
	}
	V = a1
aH:
	K = V
	W = V
	X = aY
	goto ay
al:
	aO = 1
	goto am
an:
	aP = 0
	goto ao
ap:
	aS = 1
	goto aq
ar:
	aT = 0
	goto as
au:
	aW = 1
	goto av
aw:
	aX = 0
	goto ax
aE:
	a1 = 1
	goto aF
aG:
	V = aY
	goto aH
j:
	if X*K == -1 {
		goto aI
	}
	if W == -1 {
		goto aJ
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = 8589934593
	goto d
aI:
	if K == -1 {
		goto aK
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = 8589934593
	goto d
aJ:
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = 4294967298
	goto d
aK:
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = 4294967298
	goto d
k:
	*I(p.Add(a, v(u(x))+104)) = a2
	goto aD
aC:
	a2 = 1
	goto k
ad:
	a6 = 24
	goto ae
af:
	ba = c + 207
	goto ag
ah:
	bc = bb
	goto ai
}
func Fn41679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, H, b, e, K, L, N, c, t, O, P, Q, R, S, T, U i
	var V, w, W, X, Y, Z, x, f, aa, y, g, ab, z, h, r, ac i
	var A, k, ad, B, l, ae, C, n i
	var s, E, F, af, ag, o, ah j
	var ai, aj, G d
	q = 0
	s = 0
	H = m.G0
	b = H - 192
	m.G0 = b
	e = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4))) = e
	*I(p.Add(a, v(u(b))+144)) = e
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+160)), 0, 8))) = E
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+184)), 0, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(b+112)), 0, 8))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8))) = F
	*I(p.Add(a, v(u(b))+120)) = e
	*I(p.Add(a, v(u(b))+96)) = e
	af = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(b))+152)) = af
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(a, v(u(b))+128)) = ag
	ai = *D(p.Add(a, v(u(l0))+8))
	aj = *D(p.Add(a, v(u(l0))+32))
	G = base.F64_mul(base.F64_add(ai, aj), d(0.5))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 176, 8))) = G
	*D(p.Add(a, v(u(b))+104)) = G
	*I(p.Add(a, v(u(b))+92)) = q
	*J(p.Add(a, v(u(b))+84)) = s
	*I(p.Add(a, v(u(b))+80)) = q
	*J(p.Add(a, v(u(b))+72)) = s
	*I(p.Add(a, v(u(b))+68)) = q
	*J(p.Add(a, v(u(b))+60)) = s
	Fn30841(m, b+144, b+96, l1, b+84, b+72, b+60, l5)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(b))+60))
	N = *I(p.Add(a, v(u(b))+64))
	if L == N {
		goto b
	}
	c = b + 8
	o = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = o
	*J(p.Add(a, v(u(c))+8)) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = o
	*J(p.Add(a, v(u(c))+32)) = o
	t = 10841320
	*I(p.Add(a, u(c))) = t
	*I(p.Add(a, v(u(c))+24)) = t
	Fn30813(m, c)
	a = m.M
	Fn30864(m, c, b+60, l4)
	a = m.M
	O = Fn41681(m, b+8, b+60, l2, l3, l4, l5)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto c
	}
	Q = Fn41682(m, b+8, b+60, b+84, l2, l3, l4, l5)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto c
	}
	S = Fn41682(m, b+8, b+60, b+72, l2, l3, l4, l5)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto b
	}
c:
	r = 0
d:
	ac = m.G0
	A = 16
	k = ac - A
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 60
	Fn30847(m, k+12)
	a = m.M
	m.G0 = k + A
	ad = m.G0
	B = 16
	l = ad - B
	m.G0 = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = b + 72
	Fn30847(m, l+12)
	a = m.M
	m.G0 = l + B
	ae = m.G0
	C = 16
	n = ae - C
	m.G0 = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = b + 84
	Fn30847(m, n+12)
	a = m.M
	m.G0 = n + C
	m.G0 = b + 192
	return r
a:
	Y = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Z = m.G0
	x = 16
	f = Z - x
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = b + 60
	Fn30847(m, f+12)
	a = m.M
	m.G0 = f + x
	aa = m.G0
	y = 16
	g = aa - y
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = b + 72
	Fn30847(m, g+12)
	a = m.M
	m.G0 = g + y
	ab = m.G0
	z = 16
	h = ab - z
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 84
	Fn30847(m, h+12)
	a = m.M
	m.G0 = h + z
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
	return 0
b:
	U = Fn41681(m, b+144, b+84, l2, l3, l4, l5)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	w = 0
	if U == w {
		r = w
		goto d
	}
	W = Fn41681(m, b+96, b+72, l2, l3, l4, l5)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	r = W
	goto d
}
func Fn41681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var O, b, P, Q, f, w, x, r, R, e, S, T, c, y, U, V i
	var W, X, Y, Z, aa, ab, z, ac, ad, ae, af, A, g, ag, B, h i
	var ah, C, k, ai, aj, s, ak, E, l, al, F, n, am, G, o, H i
	var an, ao, K, L, t, q, ap j
	var aq, ar, N d
	O = m.G0
	b = O - 192
	m.G0 = b
	if 99 < u(l2) {
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Q = *I(p.Add(a, u(l1)))
	if u(P-Q) < 61 {
		goto b
	}
	f = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4))) = f
	*I(p.Add(a, v(u(b))+144)) = f
	w = l0 + 16
	an = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+160)), 0, 8))) = an
	x = l0 + 40
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8))) = ao
	*I(p.Add(a, v(u(b))+120)) = f
	*I(p.Add(a, v(u(b))+96)) = f
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(b))+152)) = K
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 176, 8))) = L
	*J(p.Add(a, v(u(b))+104)) = K
	*J(p.Add(a, v(u(b))+128)) = L
	aq = *D(p.Add(a, u(w)))
	ar = *D(p.Add(a, u(x)))
	N = base.F64_mul(base.F64_add(aq, ar), d(0.5))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 184, 8))) = N
	*D(p.Add(a, v(u(b))+112)) = N
	r = 0
	*I(p.Add(a, v(u(b))+92)) = r
	t = 0
	*J(p.Add(a, v(u(b))+84)) = t
	*I(p.Add(a, v(u(b))+80)) = r
	*J(p.Add(a, v(u(b))+72)) = t
	*I(p.Add(a, v(u(b))+68)) = r
	*J(p.Add(a, v(u(b))+60)) = t
	Fn30841(m, b+144, b+96, l1, b+84, b+72, b+60, l5)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	e = l2 + 1
	S = *I(p.Add(a, v(u(b))+60))
	T = *I(p.Add(a, v(u(b))+64))
	if S == T {
		goto c
	}
	c = b + 8
	q = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = q
	*J(p.Add(a, v(u(c))+8)) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = q
	*J(p.Add(a, v(u(c))+32)) = q
	y = 10841320
	*I(p.Add(a, u(c))) = y
	*I(p.Add(a, v(u(c))+24)) = y
	Fn30813(m, c)
	a = m.M
	Fn30864(m, c, b+60, l4)
	a = m.M
	U = Fn41684(m, b+8, b+60, e, l3, l4, l5)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto d
	}
	W = Fn41685(m, b+8, b+60, b+84, e, l3, l4, l5)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto d
	}
	Y = Fn41685(m, b+8, b+60, b+72, e, l3, l4, l5)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto c
	}
d:
	s = 0
e:
	ak = m.G0
	E = 16
	l = ak - E
	m.G0 = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = b + 60
	Fn30847(m, l+12)
	a = m.M
	m.G0 = l + E
	al = m.G0
	F = 16
	n = al - F
	m.G0 = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = b + 72
	Fn30847(m, n+12)
	a = m.M
	m.G0 = n + F
	am = m.G0
	G = 16
	o = am - G
	m.G0 = o
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4))) = b + 84
	Fn30847(m, o+12)
	a = m.M
	m.G0 = o + G
	H = s
f:
	m.G0 = b + 192
	return H
b:
	ai = Fn41686(m, l1, l3)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto g
	}
	H = ai
	goto f
a:
	ae = i(m.ExcTag)
	ap = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	af = m.G0
	A = 16
	g = af - A
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = b + 60
	Fn30847(m, g+12)
	a = m.M
	m.G0 = g + A
	ag = m.G0
	B = 16
	h = ag - B
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 72
	Fn30847(m, h+12)
	a = m.M
	m.G0 = h + B
	ah = m.G0
	C = 16
	k = ah - C
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 84
	Fn30847(m, k+12)
	a = m.M
	m.G0 = k + C
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(ap)
		m.ExcPending = 1
	}
g:
	return 0
c:
	aa = Fn41684(m, b+144, b+84, e, l3, l4, l5)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	z = 0
	if aa == z {
		s = z
		goto e
	}
	ac = Fn41684(m, b+96, b+72, e, l3, l4, l5)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	s = ac
	goto e
}
func Fn41684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	if 99 < u(l2) {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, u(l1)))
	if u(b-c) < 61 {
		goto a
	}
	d = Fn41679(m, l0, l1, l2+1, l3, l4, l5)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	return d
a:
	f = Fn41686(m, l1, l3)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
b:
	return 0
}
func Fn41768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var n, E, a, c, F, G, H, K, L, N, O, P, Q, R, S, T i
	var r, U, V, W, X, s, e, Y, t, f, Z, w, g, o, aa, x i
	var h, ab, y, k, ac, z, l i
	var q, A, B, ad, ae, af j
	var ag, ah, C d
	n = 0
	q = 0
	E = m.G0
	a = E - 192
	m.G0 = a
	c = 10841392
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 4))) = c
	*I(p.Add(b, v(u(a))+144)) = c
	A = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = A
	B = *J(p.Add(b, base.MemoryEA(m, v(u(l0+40)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+184)), 0, 8))) = B
	*J(p.Add(b, base.MemoryEA(m, v(u(a+112)), 0, 8))) = A
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = B
	*I(p.Add(b, v(u(a))+120)) = c
	*I(p.Add(b, v(u(a))+96)) = c
	ad = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+152)) = ad
	ae = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, v(u(a))+128)) = ae
	ag = *D(p.Add(b, v(u(l0))+8))
	ah = *D(p.Add(b, v(u(l0))+32))
	C = base.F64_mul(base.F64_add(ag, ah), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 176, 8))) = C
	*D(p.Add(b, v(u(a))+104)) = C
	*I(p.Add(b, v(u(a))+92)) = n
	*J(p.Add(b, v(u(a))+84)) = q
	*I(p.Add(b, v(u(a))+80)) = n
	*J(p.Add(b, v(u(a))+72)) = q
	*I(p.Add(b, v(u(a))+68)) = n
	*J(p.Add(b, v(u(a))+60)) = q
	Fn32896(m, a+144, a+96, l1, a+84, a+72, a+60, l5)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(b, v(u(a))+60))
	H = *I(p.Add(b, v(u(a))+64))
	if G == H {
		goto b
	}
	Fn33228(m, a+8, a+60, l4)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn41770(m, a+8, a+60, l2, l3, l4, l5)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto c
	}
	O = Fn41771(m, a+8, a+60, a+84, l2, l3, l4, l5)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto c
	}
	Q = Fn41771(m, a+8, a+60, a+72, l2, l3, l4, l5)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto b
	}
c:
	o = 0
d:
	aa = m.G0
	x = 16
	h = aa - x
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 60
	Fn32902(m, h+12)
	b = m.M
	m.G0 = h + x
	ab = m.G0
	y = 16
	k = ab - y
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 72
	Fn32902(m, k+12)
	b = m.M
	m.G0 = k + y
	ac = m.G0
	z = 16
	l = ac - z
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 84
	Fn32902(m, l+12)
	b = m.M
	m.G0 = l + z
	m.G0 = a + 192
	return o
a:
	W = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	X = m.G0
	s = 16
	e = X - s
	m.G0 = e
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 60
	Fn32902(m, e+12)
	b = m.M
	m.G0 = e + s
	Y = m.G0
	t = 16
	f = Y - t
	m.G0 = f
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 72
	Fn32902(m, f+12)
	b = m.M
	m.G0 = f + t
	Z = m.G0
	w = 16
	g = Z - w
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 84
	Fn32902(m, g+12)
	b = m.M
	m.G0 = g + w
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
	return 0
b:
	S = Fn41770(m, a+144, a+84, l2, l3, l4, l5)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	r = 0
	if S == r {
		o = r
		goto d
	}
	U = Fn41770(m, a+96, a+72, l2, l3, l4, l5)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	o = U
	goto d
}
func Fn41770(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var K, a, L, N, e, s, t, o, O, c, P, Q, R, S, T, U i
	var V, W, X, Y, Z, w, aa, ab, ac, ad, x, f, ae, y, g, af i
	var z, h, ag, ah, q, ai, A, k, aj, B, l, ak, C, n, E i
	var al, am, F, G, r, an j
	var ao, ap, H d
	K = m.G0
	a = K - 192
	m.G0 = a
	if 99 < u(l2) {
		goto b
	}
	L = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 4)))
	N = *I(p.Add(b, u(l1)))
	if u(L-N) < 61 {
		goto b
	}
	e = 10841392
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 4))) = e
	*I(p.Add(b, v(u(a))+144)) = e
	s = l0 + 16
	al = *J(p.Add(b, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = al
	t = l0 + 40
	am = *J(p.Add(b, base.MemoryEA(m, v(u(t)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = am
	*I(p.Add(b, v(u(a))+120)) = e
	*I(p.Add(b, v(u(a))+96)) = e
	F = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+152)) = F
	G = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 176, 8))) = G
	*J(p.Add(b, v(u(a))+104)) = F
	*J(p.Add(b, v(u(a))+128)) = G
	ao = *D(p.Add(b, u(s)))
	ap = *D(p.Add(b, u(t)))
	H = base.F64_mul(base.F64_add(ao, ap), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 184, 8))) = H
	*D(p.Add(b, v(u(a))+112)) = H
	o = 0
	*I(p.Add(b, v(u(a))+92)) = o
	r = 0
	*J(p.Add(b, v(u(a))+84)) = r
	*I(p.Add(b, v(u(a))+80)) = o
	*J(p.Add(b, v(u(a))+72)) = r
	*I(p.Add(b, v(u(a))+68)) = o
	*J(p.Add(b, v(u(a))+60)) = r
	Fn32896(m, a+144, a+96, l1, a+84, a+72, a+60, l5)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = l2 + 1
	P = *I(p.Add(b, v(u(a))+60))
	Q = *I(p.Add(b, v(u(a))+64))
	if P == Q {
		goto c
	}
	Fn33236(m, a+8, a+60, l4)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn41773(m, a+8, a+60, c, l3, l4, l5)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto d
	}
	U = Fn41774(m, a+8, a+60, a+84, c, l3, l4, l5)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto d
	}
	W = Fn41774(m, a+8, a+60, a+72, c, l3, l4, l5)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto c
	}
d:
	q = 0
e:
	ai = m.G0
	A = 16
	k = ai - A
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 60
	Fn32902(m, k+12)
	b = m.M
	m.G0 = k + A
	aj = m.G0
	B = 16
	l = aj - B
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 72
	Fn32902(m, l+12)
	b = m.M
	m.G0 = l + B
	ak = m.G0
	C = 16
	n = ak - C
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 84
	Fn32902(m, n+12)
	b = m.M
	m.G0 = n + C
	E = q
f:
	m.G0 = a + 192
	return E
b:
	ag = Fn41775(m, l1, l3)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto g
	}
	E = ag
	goto f
a:
	ac = i(m.ExcTag)
	an = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	ad = m.G0
	x = 16
	f = ad - x
	m.G0 = f
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 60
	Fn32902(m, f+12)
	b = m.M
	m.G0 = f + x
	ae = m.G0
	y = 16
	g = ae - y
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 72
	Fn32902(m, g+12)
	b = m.M
	m.G0 = g + y
	af = m.G0
	z = 16
	h = af - z
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 84
	Fn32902(m, h+12)
	b = m.M
	m.G0 = h + z
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(an)
		m.ExcPending = 1
	}
g:
	return 0
c:
	Y = Fn41773(m, a+144, a+84, c, l3, l4, l5)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	w = 0
	if Y == w {
		q = w
		goto e
	}
	aa = Fn41773(m, a+96, a+72, c, l3, l4, l5)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	q = aa
	goto e
}
func Fn41773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	if 99 < u(l2) {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, u(l1)))
	if u(b-c) < 61 {
		goto a
	}
	d = Fn41768(m, l0, l1, l2+1, l3, l4, l5)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	return d
a:
	f = Fn41775(m, l1, l3)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
b:
	return 0
}
func Fn42929(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ap, g, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD i
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT i
	var aU, aV, aW, aX, aY, aZ, a0, a1, x, a2, q, G, a3, a4, y, a5 i
	var a6, a7, a8, a9 i
	var R, l, H, r, S, ba, bb, bc, K, z, n, o, L, bd, be, T d
	var N, s, bf, U, O, P, V, W, X, c, Y, Z, aa, ab, f, ac d
	var e, ad, ae, af, b, Q, A, ag, ah, t, ai, bg, w, bh, B, C d
	var bi, bj, bk, bl, h, aj, ak, bm, al, am, bn, bo, an, ao, E d
	var F, bp j
	_, _, _, _ = a0, a4, a8, a9
	ap = m.G0
	g = ap - 32
	m.G0 = g
	aq = base.AtomicLoad32_8u(m, i(0), i(18376176))
	if aq&1 != 0 {
		goto e
	}
	ar = Fn8947(m, 18376176)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18376168, 8))) = 4609753056924675352
	Fn8949(m, 18376176)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
e:
	au = base.AtomicLoad32_8u(m, i(0), i(18376192))
	if au&1 != 0 {
		goto f
	}
	av = Fn8947(m, 18376192)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18376184, 8))) = 4614256656552045848
	Fn8949(m, 18376192)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
f:
	ay = base.AtomicLoad32_8u(m, i(0), i(18376208))
	if ay&1 != 0 {
		goto g
	}
	az = Fn8947(m, 18376208)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18376200, 8))) = 4621745711392638430
	Fn8949(m, 18376208)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
g:
	aC = base.AtomicLoad32_8u(m, i(0), i(18376224))
	if aC&1 != 0 {
		goto h
	}
	aD = Fn8947(m, 18376224)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18376216, 8))) = 4599676419421066581
	Fn8949(m, 18376224)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
h:
	aG = base.AtomicLoad32_8u(m, i(0), i(18376240))
	if aG&1 != 0 {
		goto i
	}
	aH = Fn8947(m, 18376240)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18376232, 8))) = 4618760256179416344
	Fn8949(m, 18376240)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
i:
	aK = base.AtomicLoad32_8u(m, i(0), i(18376256))
	if aK&1 != 0 {
		goto j
	}
	aL = Fn8947(m, 18376256)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		goto j
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18376248, 8))) = 4590002020221529960
	Fn8949(m, 18376256)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
j:
	aO = base.AtomicLoad32_8u(m, i(0), i(18376272))
	if aO&1 != 0 {
		goto k
	}
	aP = Fn8947(m, 18376272)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18376264, 8))) = 4616402176928740198
	Fn8949(m, 18376272)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
k:
	aS = base.AtomicLoad32_8u(m, i(0), i(18376288))
	if aS&1 != 0 {
		goto l
	}
	aT = Fn8947(m, 18376288)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		goto l
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18376280, 8))) = 4626249311020008926
	Fn8949(m, 18376288)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
l:
	aW = base.AtomicLoad32_8u(m, i(0), i(18376304))
	if aW&1 != 0 {
		goto m
	}
	aX = Fn8947(m, 18376304)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		goto m
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18376296, 8))) = 4617242111765267934
	Fn8949(m, 18376304)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
m:
	R = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	l = base.F64_mul(R, R)
	H = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	r = base.F64_abs(H)
	if base.F64_lt(r, d(1e-10)) == 0 {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = 0
	S = *D(p.Add(a, u(l2)))
	if base.F64_le(base.F64_abs(S), d(1e-10)) != 0 {
		E = d(0)
		goto d
	}
	a0 = 0
	ba = *D(p.Add(a, base.MemoryEA(m, 0, 18376200, 8)))
	bb = *D(p.Add(a, base.MemoryEA(m, 0, 18376280, 8)))
	bc = *D(p.Add(a, base.MemoryEA(m, 0, 18376296, 8)))
	E = base.F64_div(base.F64_mul(base.F64_add(base.F64_sub(l, ba), base.F64_sqrt(base.F64_add(base.F64_mul(l, l), base.F64_mul(bb, base.F64_add(l, bc))))), d(0.5)), S)
d:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = E
	m.G0 = g + 32
	return
a:
	return
p:
	y = Fn41819(m, g+16, -20)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = 412316860577
	*I(p.Add(a, v(u(g))+4)) = 579635
	*I(p.Add(a, u(g))) = 245512
	Fn41820(m, y, g)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	a1 = 0
	K = *D(p.Add(a, base.MemoryEA(m, 0, 18376200, 8)))
	z = base.F64_mul(H, H)
	n = base.F64_add(l, z)
	o = *D(p.Add(a, k[18]))
	L = base.F64_mul(base.F64_mul(r, base.F64_neg(o)), base.F64_add(n, K))
	bd = *D(p.Add(a, base.MemoryEA(m, 0, 18376232, 8)))
	be = *D(p.Add(a, k[19]))
	T = base.F64_mul(n, n)
	N = base.F64_add(base.F64_mul(bd, base.F64_add(base.F64_mul(r, n), base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(r, be)), z)))), T)
	s = base.F64_div(base.F64_add(base.F64_mul(K, base.F64_add(base.F64_mul(z, d(-3)), n)), L), N)
	bf = *D(p.Add(a, base.MemoryEA(m, 0, 18376248, 8)))
	U = base.F64_mul(r, o)
	O = *D(p.Add(a, k[20]))
	P = base.F64_mul(O, s)
	V = base.F64_sub(base.F64_div(L, N), base.F64_mul(P, s))
	W = base.F64_sqrt(base.F64_mul(V, base.F64_neg(O)))
	X = base.F64_add(W, W)
	c = base.F64_div(base.F64_mul(base.F64_add(base.F64_mul(base.F64_mul(s, base.F64_mul(s, bf)), s), base.F64_div(base.F64_sub(base.F64_mul(U, U), base.F64_mul(P, L)), N)), d(3)), base.F64_mul(V, X))
	Y = base.F64_abs(c)
	if base.F64_le(base.F64_add(Y, d(-1e-10)), d(1)) == a1 {
		goto p
	}
	if base.F64_gt(Y, d(1)) == 0 {
		goto r
	}
	Z = d(0)
	if base.F64_gt(c, Z) != 0 {
		goto s
	}
	aa = o
t:
	ai = aa
u:
	bg = *D(p.Add(a, base.MemoryEA(m, 0, 18376264, 8)))
	w = base.F64_add(base.F64_mul(ai, O), bg)
	a2 = m.G0
	q = a2 - 16
	m.G0 = q
	G = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(w))>>32)) & 2147483647
	if 1072243195 < u(G) {
		goto v
	}
	if u(G) < 1044816030 {
		h = d(1)
		goto b
	}
	bh = Fn11982(m, w, d(0))
	a = m.M
	h = bh
b:
	m.G0 = q + 16
	aj = base.F64_mul(o, base.F64_sub(base.F64_mul(X, h), P))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = aj
	ak = d(0)
	bm = *D(p.Add(a, u(l3)))
	if base.F64_lt(bm, ak) == 0 {
		goto w
	}
	*D(p.Add(a, u(l5))) = base.F64_neg(aj)
w:
	al = *D(p.Add(a, u(l2)))
	if base.F64_le(base.F64_abs(al), d(1e-10)) != 0 {
		E = ak
		goto d
	}
	am = d(0)
	a4 = 0
	bn = *D(p.Add(a, base.MemoryEA(m, 0, 18376280, 8)))
	bo = *D(p.Add(a, base.MemoryEA(m, 0, 18376296, 8)))
	an = base.F64_add(base.F64_mul(bn, base.F64_add(base.F64_sub(l, z), bo)), T)
	if base.F64_le(an, am) != 0 {
		goto x
	}
	ao = base.F64_sqrt(an)
y:
	E = base.F64_div(base.F64_mul(base.F64_add(base.F64_sub(n, K), ao), d(0.5)), al)
	goto d
r:
	F = base.I64_reinterpret_f64(c)
	x = base.I32_wrap_i64(j(v(F)>>32)) & 2147483647
	if u(x) < 1072693248 {
		goto z
	}
	if x+-1072693248|base.I32_wrap_i64(F) != 0 {
		goto A
	}
	if -1 < F {
		goto B
	}
	ab = d(3.141592653589793)
C:
	t = ab
c:
	ai = t
	goto u
s:
	aa = Z
	goto t
z:
	if 1071644671 < u(x) {
		goto D
	}
	if u(x) < 1012924417 {
		ah = d(1.5707963267948966)
		goto n
	}
	f = base.F64_mul(c, c)
	t = base.F64_add(base.F64_sub(base.F64_sub(d(6.123233995736766e-17), base.F64_mul(c, base.F64_div(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1))))), c), d(1.5707963267948966))
	goto c
A:
	t = base.F64_div(d(0), base.F64_sub(c, c))
	goto c
B:
	ab = d(0)
	goto C
n:
	t = ah
	goto c
D:
	if !(-1 < F) {
		ac = d(1)
		e = base.F64_mul(base.F64_add(c, ac), d(0.5))
		ad = base.F64_sqrt(e)
		ae = base.F64_sub(d(1.5707963267948966), base.F64_add(ad, base.F64_add(base.F64_mul(ad, base.F64_div(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), ac))), d(-6.123233995736766e-17))))
		t = base.F64_add(ae, ae)
		goto c
	}
	af = d(1)
	b = base.F64_mul(base.F64_sub(af, c), d(0.5))
	Q = base.F64_sqrt(b)
	A = base.F64_reinterpret_i64(base.I64_reinterpret_f64(Q) & -4294967296)
	ag = base.F64_add(base.F64_add(base.F64_mul(base.F64_div(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), af)), Q), base.F64_div(base.F64_sub(b, base.F64_mul(A, A)), base.F64_add(Q, A))), A)
	ah = base.F64_add(ag, ag)
	goto n
v:
	if !(u(G) < 2146435072) {
		h = base.F64_sub(w, w)
		goto b
	}
	a3 = Fn11984(m, w, q)
	a = m.M
	B = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	C = *D(p.Add(a, u(q)))
	switch a3 & 3 {
	default:
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto G
	}
	bi = Fn11982(m, C, B)
	a = m.M
	h = bi
	goto b
G:
	bl = Fn11985(m, C, B, 1)
	a = m.M
	h = bl
	goto b
F:
	bk = Fn11982(m, C, B)
	a = m.M
	h = base.F64_neg(bk)
	goto b
E:
	bj = Fn11985(m, C, B, 1)
	a = m.M
	h = base.F64_neg(bj)
	goto b
x:
	ao = am
	goto y
q:
	a7 = i(m.ExcTag)
	bp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = 10891920
	a8 = Fn8971(m, y+8)
	a = m.M
	a9 = Fn8959(m, y)
	a = m.M
	{
		m.ExcTag = u(a7)
		m.ExcVals[0] = v(bp)
		m.ExcPending = 1
	}
	goto a
}
func Fn43710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, b, r, ay, ac, az, aA, aB, g, h, aC, ad, aD, aE, s, aF i
	var aG, aH, c, aI, aJ, t, ae, aK, w, af, aL, x, ag, l, ah, y i
	var ai, z, aM, A, C, aN, D, E, aO, aP, aQ, aR, aS, aT, aU, aV i
	var aW, aX, aY, d, aZ, a0, F, aj, a1, G, ak, a2, H, al, n, am i
	var K, an, L, a3, N, O, a4, P, Q, a5, a6, a7, a8, a9, ao, f i
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, R, bn, bo i
	var bp, bq, e, br, bs, S, ap, bt, T, aq, bu, V, ar, o, as, W i
	var at, au, av, X, bv, Y, Z, bw, aw, aa, bx, ab, by, bz, bA, bB i
	var bC, bD, bE, bF, bG, bH, bI, bJ, q, bK i
	var bL, bM, bN, bO j
	_, _, _, _, _, _, _, _, _, _, _, _, _ = aA, aD, aO, aR, a5, a8, bh, bz, bC, bE, bG, bI, bK
	ax = m.G0
	b = ax - 32
	m.G0 = b
	if l3 == 0 {
		goto e
	}
	r = l0 + 844
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if ay&15 != 0 {
		goto k
	}
	ac = 0
	az = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, r, i(4), 4))), base.Ui32(ac), base.Ui32(i(10))))
	if az == ac {
		goto e
	}
k:
	aA = Fn9547(m, r, 0)
	a = m.M
e:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1104, 4)))
	if aB != 0 {
		goto f
	}
	g = l0 + 1264
	if l1 != 0 {
		goto l
	}
	h = l2
m:
	aC = *I(p.Add(a, base.MemoryEA(m, 0, 14770628, 4)))
	if l1 != 0 {
		goto n
	}
	ad = 6
o:
	aD = Fn52070(m, g, h, aC, 36199, ad)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	s = l0 + 1960
	aF = *I(p.Add(a, k[21]))
	aG = Fn52070(m, s, h, aF, 427240, 70)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		goto p
	}
	c = Fn9626(m, b+16)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	t = 0
	ae = Fn64572(m, aJ, 65536, t, t)
	a = m.M
	if ae == t {
		goto q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8))) = 1
q:
	aK = *I(p.Add(a, u(c)))
	w = 0
	af = Fn64572(m, aK, 2, w, w)
	a = m.M
	if af == w {
		goto r
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8))) = 10832
r:
	aL = *I(p.Add(a, u(c)))
	x = 0
	ag = Fn64572(m, aL, 128, x, x)
	a = m.M
	if ag == x {
		goto s
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8))) = 5971
s:
	l = 26
t:
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[22]))), 0, 1))))
	if ah == 47 {
		goto g
	}
	if ah == 92 {
		goto g
	}
	y = -1
	ai = l + y
	if ai != y {
		l = ai
		goto t
	}
	z = y
u:
	aM = *I(p.Add(a, u(c)))
	A = 0
	C = Fn64572(m, aM, 64, A, A)
	a = m.M
	if C == A {
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = 25 - z
	*I(p.Add(a, u(C))) = z + 513228
v:
	aN = *I(p.Add(a, u(c)))
	D = 0
	E = Fn64572(m, aN, 256, D, D)
	a = m.M
	if E == D {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = 30
	*I(p.Add(a, u(E))) = 404419
w:
	aO = Fn9627(m, c, 10832, 0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto x
	}
	bI = Fn9629(m, c)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
h:
	q = 1
b:
	if l3 == 0 {
		goto y
	}
	bK = Fn9550(m, l0+844)
	a = m.M
y:
	m.G0 = b + 32
	return q
f:
	q = 0
	goto b
l:
	h = l1
	goto m
n:
	ad = 4
	goto o
a:
	return 0
p:
	aT = Fn9211(m, g, 0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		goto c
	}
	aV = Fn9211(m, s, 0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV != 0 {
		goto c
	}
	aX = Fn52219(m, s, g, 16)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		goto c
	}
	d = Fn9626(m, b+16)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	F = 0
	aj = Fn64572(m, a0, 65536, F, F)
	a = m.M
	if aj == F {
		goto z
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8))) = 1
z:
	a1 = *I(p.Add(a, u(d)))
	G = 0
	ak = Fn64572(m, a1, 2, G, G)
	a = m.M
	if ak == G {
		goto A
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8))) = 10838
A:
	a2 = *I(p.Add(a, u(d)))
	H = 0
	al = Fn64572(m, a2, 128, H, H)
	a = m.M
	if al == H {
		goto B
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8))) = 4064
B:
	n = 26
C:
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[22]))), 0, 1))))
	if am == 47 {
		goto i
	}
	if am == 92 {
		goto i
	}
	K = -1
	an = n + K
	if an != K {
		n = an
		goto C
	}
	L = K
D:
	a3 = *I(p.Add(a, u(d)))
	N = 0
	O = Fn64572(m, a3, 64, N, N)
	a = m.M
	if O == N {
		goto E
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4))) = 25 - L
	*I(p.Add(a, u(O))) = L + 513228
E:
	a4 = *I(p.Add(a, u(d)))
	P = 0
	Q = Fn64572(m, a4, 256, P, P)
	a = m.M
	if Q == P {
		goto F
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4))) = 15
	*I(p.Add(a, u(Q))) = 408314
F:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 408299
	a5 = Fn9627(m, d, 10838, b)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto G
	}
	bG = Fn9629(m, d)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto h
g:
	z = l
	goto u
x:
	aQ = i(m.ExcTag)
	bL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aR = Fn9629(m, c)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	{
		m.ExcTag = u(aQ)
		m.ExcVals[0] = v(bL)
		m.ExcPending = 1
	}
	goto a
c:
	ao = 1
	f = Fn52214(m, g, 335548416, 16)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if f < 0 {
		q = ao
		goto b
	}
	bb = Fn52238(m, f, 16)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb != 0 {
		goto H
	}
	bN = Fn52220(m, f, 0, 2, 0)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *I(p.Add(a, v(u(l0))+840))
	bf = Fn52077(m, l0+1080, f, 4096, 1, bN, 0, 48, be)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf == 0 {
		goto I
	}
H:
	bh = Fn52215(m, f, 0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	q = ao
	goto b
i:
	L = n
	goto D
G:
	a7 = i(m.ExcTag)
	bM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a8 = Fn9629(m, d)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	{
		m.ExcTag = u(a7)
		m.ExcVals[0] = v(bM)
		m.ExcPending = 1
	}
	goto a
I:
	bj = Fn43711(m, l0, h)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj != 0 {
		goto d
	}
	bl = Fn43675(m, l0, 0)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl != 0 {
		goto d
	}
	R = 0
	bn = Fn43681(m, l0, R, R, R)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn != 0 {
		goto d
	}
	bp = Fn43682(m, l0)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp == 0 {
		goto f
	}
d:
	e = Fn9626(m, b+16)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	S = 0
	ap = Fn64572(m, bs, 65536, S, S)
	a = m.M
	if ap == S {
		goto J
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8))) = 1
J:
	bt = *I(p.Add(a, u(e)))
	T = 0
	aq = Fn64572(m, bt, 2, T, T)
	a = m.M
	if aq == T {
		goto K
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8))) = 10817
K:
	bu = *I(p.Add(a, u(e)))
	V = 0
	ar = Fn64572(m, bu, 128, V, V)
	a = m.M
	if ar == V {
		goto L
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8))) = 4100
L:
	o = 26
M:
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[22]))), 0, 1))))
	if as == 47 {
		goto j
	}
	if as == 92 {
		goto j
	}
	W = -1
	at = o + W
	if at != W {
		o = at
		goto M
	}
	au = W
N:
	av = au + 513228
	X = 0
	bv = *I(p.Add(a, u(e)))
	Y = Fn64572(m, bv, 64, X, X)
	a = m.M
	if Y == X {
		goto O
	}
	if av != 0 {
		goto P
	}
	Z = 9359917
Q:
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = Z
	bw = Fn9478(m, Z)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4))) = bw
O:
	aw = 408314
	aa = 0
	bx = *I(p.Add(a, u(e)))
	ab = Fn64572(m, bx, 256, aa, aa)
	a = m.M
	if ab == aa {
		goto R
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = aw
	by = Fn9478(m, aw)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4))) = by
R:
	bz = Fn9627(m, e, 10817, 0)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto S
	}
	bE = Fn9629(m, e)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto h
j:
	au = o
	goto N
S:
	bB = i(m.ExcTag)
	bO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bC = Fn9629(m, e)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	{
		m.ExcTag = u(bB)
		m.ExcVals[0] = v(bO)
		m.ExcPending = 1
	}
	goto a
P:
	Z = av
	goto Q
}
func Fn44198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, au, f, K, s, av, aw, ax, ay, az, t, aA, aB, L, aC, aD i
	var aE, aF, aG, w, N, O, aH, P, Q, aI, R, aJ, aK, aL, c, x i
	var aM, aN, aO, S, aP, aQ, T, U, aR, aS, k, aT, aU, y, V, aV i
	var W, z, X, Y, l, Z, A, aW, aa, ab, aX, aY, ac, ad, d, ae i
	var af, ag, aZ, a0, n, a1, a2, C, ah, a3, ai, D, aj, ak, o, al i
	var E, F, a4, am, a5, an, q, a6, a7, ao, a8, a9, ap, ba, bb, bc i
	var bd, G, aq, be, bf, bg, r, bh, bi, bj, bk, bl, ar, bm, as, at i
	var H, bn, bo, bp, g, bq i
	var e, br, bs, bt j
	_ = bj
	h = 0
	au = m.G0
	f = au - 16
	m.G0 = f
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = K
	s = -12
	av = *I(p.Add(a, base.MemoryEA(m, v(u(K+s)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+av)), 0, 4))) = aw
	ax = *I(p.Add(a, u(l0)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax+s)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4))) = h
	*I(p.Add(a, v(u(l0))+32)) = h
	*I(p.Add(a, v(u(l0))+12)) = h
	az = 1
	*B(p.Add(a, v(u(l0))+8)) = b(az)
	*I(p.Add(a, v(u(l0))+4)) = h
	*I(p.Add(a, u(l0))) = 11011844
	t = l0 + ay
	*I(p.Add(a, v(u(l0))+44)) = t + 88
	*I(p.Add(a, v(u(l0))+40)) = t + 40
	aA = *I(p.Add(a, base.MemoryEA(m, 0, 17709724, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 60, 4)))
	*I(p.Add(a, v(u(l0))+16)) = aA & aB
	L = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = L
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(L+s)), 0, 4)))
	aD = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+aC)), 0, 4))) = aD
	base.MemoryFill(m, l0+132, i(0), i(40))
	aE = *I(p.Add(a, base.MemoryEA(m, 0, 17901524, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = aE
	aF = Fn44194(m, l0+172, f+12)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto d
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 304, 8))) = e
	w = 0
	*I(p.Add(a, v(u(l0))+296)) = w
	*J(p.Add(a, v(u(l0))+204)) = e
	*J(p.Add(a, v(u(l0))+268)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 316, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+212)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+220)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+228)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+276)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+284)), 0, 8))) = e
	*I(p.Add(a, v(u(l0))+312)) = l0 + 296
	N = l0 + 304
	*I(p.Add(a, v(u(l0))+300)) = N
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+324)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+332)), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+340)), 0, 4))) = w
	O = *I(p.Add(a, v(u(l0))+40))
	if O == w {
		goto g
	}
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 42, 1))))
	if aH != 1 {
		goto g
	}
	P = l0 + 300
	Q = Fn9012(m, 80)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	R = 0
	aJ = Fn43999(m, Q, R, R)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto j
	}
	c = l0 + 140
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 324, 4)))
	*I(p.Add(a, v(u(l0))+324)) = aJ
	if x == 0 {
		goto k
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 4, 4)))
	m.T0[aN].(func(*base.Module, i))(m, x)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto e
	}
k:
	S = l0 + 236
	aP = *I(p.Add(a, u(l0)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP+-12)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0+aQ)), 108, 4)))
	if u(T) < 129 {
		goto l
	}
	U = 0
m:
	aR = Fn52159(m, c, U, T)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR != 0 {
		goto n
	}
	k = *I(p.Add(a, v(u(l0))+140))
	aT = *I(p.Add(a, u(l0)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT+-12)), 0, 4)))
	y = l0 + aU
	V = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 120, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 124, 4)))
	if V == aV {
		goto o
	}
	W = *I(p.Add(a, v(u(y))+112))
	if W == 0 {
		goto p
	}
	base.MemoryCopy(m, k, V, W)
p:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	X = 7
	Y = z + X
	l = i(-2) << (uint(Y&X) % 32)
	Z = *I(p.Add(a, u(c)))
	if z != 0 {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = Z
r:
	*I(p.Add(a, v(u(c))+8)) = 0
	*B(p.Add(a, v(u(c))+11)) = b(l)
f:
	aW = *I(p.Add(a, u(c)))
	ab = aW
s:
	*I(p.Add(a, v(u(l0))+204)) = ab
	aX = *I(p.Add(a, u(l0)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX+-12)), 0, 4)))
	ac = l0 + aY
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 92, 4)))
	if ad == 39 {
		goto t
	}
	if ad != 31 {
		goto b
	}
t:
	d = l0 + 204
	ae = l0 + 252
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 108, 4)))
	if u(af) < 129 {
		goto u
	}
	ag = 0
v:
	aZ = Fn52159(m, d, ag, af)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ != 0 {
		goto w
	}
	n = *I(p.Add(a, v(u(l0))+204))
	a1 = *I(p.Add(a, u(l0)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1+-12)), 0, 4)))
	C = l0 + a2
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 132, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 136, 4)))
	if ah == a3 {
		goto x
	}
	ai = *I(p.Add(a, v(u(C))+112))
	if ai == 0 {
		goto y
	}
	base.MemoryCopy(m, n, ah, ai)
y:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	aj = 7
	ak = D + aj
	o = i(-2) << (uint(ak&aj) % 32)
	al = *I(p.Add(a, u(d)))
	if D != 0 {
		goto z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = al
A:
	*I(p.Add(a, v(u(d))+8)) = 0
	*B(p.Add(a, v(u(d))+11)) = b(o)
b:
	F = l0 + 328
	a4 = *I(p.Add(a, u(l0)))
	am = a4 + -12
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	an = l0 + a5
	q = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 144, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 148, 4)))
	if q == a6 {
		goto B
	}
	*I(p.Add(a, v(u(l0))+280)) = q
	*I(p.Add(a, v(u(l0))+268)) = q
	a7 = *I(p.Add(a, u(am)))
	ao = l0 + a7
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 148, 4)))
	a9 = *I(p.Add(a, v(u(ao))+144))
	ap = q + (a8 - a9) + -1
	*I(p.Add(a, v(u(l0))+276)) = ap
	*I(p.Add(a, v(u(l0))+272)) = ap
B:
	ba = *I(p.Add(a, v(u(l0))+144))
	bb = Fn52159(m, F, 0, ba)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb == 0 {
		goto C
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = 0
C:
	H = 0
	bn = *I(p.Add(a, v(u(l0))+268))
	if bn == H {
		g = H
		goto c
	}
	bo = *I(p.Add(a, v(u(l0))+140))
	if bo == 0 {
		g = H
		goto c
	}
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	g = base.B2i32(bp != 0)
c:
	bq = *I(p.Add(a, v(u(l0))+40))
	*B(p.Add(a, base.MemoryEA(m, v(u(bq)), 42, 1))) = b(g)
g:
	m.G0 = f + 16
	return l0
w:
	at = 0
	*I(p.Add(a, v(u(l0))+204)) = at
	g = at
	goto c
n:
	as = 0
	*I(p.Add(a, v(u(l0))+140)) = as
	g = as
	goto c
d:
	bl = i(m.ExcTag)
	bt = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11011844
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if ar == 0 {
		goto D
	}
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if bm != 1 {
		goto E
	}
	Fn9058(m, ar)
	a = m.M
E:
	*I(p.Add(a, v(u(l0))+4)) = 0
D:
	{
		m.ExcTag = u(bl)
		m.ExcVals[0] = v(bt)
		m.ExcPending = 1
	}
e:
	return 0
a:
	bd = i(m.ExcTag)
	bs = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 324, 4)))
	aq = 0
	*I(p.Add(a, v(u(l0))+324)) = aq
	if G == aq {
		goto F
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 4, 4)))
	m.T0[bf].(func(*base.Module, i))(m, G)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto e
	}
F:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if r == 0 {
		goto G
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	Fn44195(m, P, bh)
	a = m.M
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	Fn44195(m, P, bi)
	a = m.M
	Fn9018(m, r, 20)
	a = m.M
G:
	bj = Fn44196(m, aF)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto d
	}
	{
		m.ExcTag = u(bd)
		m.ExcVals[0] = v(bs)
		m.ExcPending = 1
	}
	goto d
j:
	aL = i(m.ExcTag)
	br = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	Fn9018(m, Q, 80)
	a = m.M
	{
		m.ExcTag = u(aL)
		m.ExcVals[0] = v(br)
		m.ExcPending = 1
	}
	goto a
l:
	U = S
	goto m
o:
	if k == S {
		goto h
	}
	if k == 0 {
		goto h
	}
	Fn9058(m, k)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 0
h:
	aa = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = aa
	ab = aa
	goto s
q:
	A = 3
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = Z + i(u(z+31)>>(uint(A)%32))&536870908 + -4
	switch i(u(Y)>>(uint(A)%32)) & A {
	default:
		goto r
	case 1:
		goto H
	case 2:
		goto I
	case 3:
	}
	*I(p.Add(a, v(u(c))+8)) = -16777216
	*B(p.Add(a, v(u(c))+10)) = b(l)
	goto f
I:
	*I(p.Add(a, v(u(c))+8)) = -256
	*B(p.Add(a, v(u(c))+9)) = b(l)
	goto f
H:
	*I(p.Add(a, v(u(c))+8)) = -1
	*B(p.Add(a, v(u(c))+8)) = b(l)
	goto f
u:
	ag = ae
	goto v
x:
	if n == ae {
		goto i
	}
	if n == 0 {
		goto i
	}
	Fn9058(m, n)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 0
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 0
	goto b
z:
	E = 3
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = al + i(u(D+31)>>(uint(E)%32))&536870908 + -4
	switch i(u(ak)>>(uint(E)%32)) & E {
	default:
		goto A
	case 1:
		goto J
	case 2:
		goto K
	case 3:
	}
	*I(p.Add(a, v(u(d))+8)) = -16777216
	*B(p.Add(a, v(u(d))+10)) = b(o)
	goto b
K:
	*I(p.Add(a, v(u(d))+8)) = -256
	*B(p.Add(a, v(u(d))+9)) = b(o)
	goto b
J:
	*I(p.Add(a, v(u(d))+8)) = -1
	*B(p.Add(a, v(u(d))+8)) = b(o)
	goto b
	goto e
}
func Fn45045(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var ab, aM, c, aN, aO, aP, aQ, aR, aS, aT, t, aU, ac, aV, ad, aW i
	var w, aX, D, aY, ae, d, af, aZ, ag, a0, a1, ah, a2, a3, l, E i
	var ai, aj, x, a4, ak, al, F, a5, e, a6, a7, G, am, a8, H, an i
	var f, ao, K, a9, ba, bb, ap, n, bc, L, N, bd, be, O, aq, y i
	var ar, P, as, Q, bf, R, T, bg, V, W, bh, bi, bj, bk, at, au i
	var bl, bm, bn, bo, bp, bq, br, bs, bt, av, aw, bu, bv, bw, bx, by i
	var bz, bA, o, X, ax, ay, z, bB, az, aA, bC, Y, bD, bE, bF, bG i
	var q, Z, aB, aC, A, bH, aD, aE, r, bI, aF, C, aa, bJ, bK, bL i
	var bM, bN, g, aG, bO, aH, aI, bP, bQ, s, h, aJ, bR, aK, aL i
	var bS, bT, bU, bV, bW, bX, bY, bZ, b0 j
	_, _, _, _, _, _ = aU, aX, bl, bo, bx, bP
	ab = 0
	aM = m.G0
	c = aM - 1328
	m.G0 = c
	*B(p.Add(a, base.MemoryEA32(m, u(c), 1325, 1326))) = b(ab)
	*I(p.Add(a, v(u(c))+1292)) = ab
	*J(p.Add(a, v(u(c))+1284)) = 0
	*I(p.Add(a, v(u(c))+1296)) = c + 1292
	aN = *I(p.Add(a, base.MemoryEA32(m, u(l0), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA32(m, u(aN), 8, 12)))
	m.T0[aO].(func(*base.Module, i, i))(m, l0, l1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *I(p.Add(a, base.MemoryEA32(m, u(l1), 1024, 1028)))
	Fn25558(m, aQ, c+1268)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn24066(m, l1, l7, 2)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *I(p.Add(a, base.MemoryEA32(m, u(l2), 0, 4)))
	t = i(*S(p.Add(a, base.MemoryEA32(m, u(l2), 11, 12))))
	aU = base.B2i32(t < 0)
	if t < 0 {
		goto i
	}
	ac = l2
j:
	aV = *I(p.Add(a, v(u(l2))+4))
	if t < 0 {
		goto k
	}
	ad = t
l:
	aW = *I(p.Add(a, base.MemoryEA32(m, u(l3), 0, 4)))
	w = i(*S(p.Add(a, base.MemoryEA32(m, u(l3), 11, 12))))
	aX = base.B2i32(w < 0)
	if w < 0 {
		goto m
	}
	D = l3
n:
	aY = *I(p.Add(a, v(u(l3))+4))
	if w < 0 {
		goto o
	}
	ae = w
p:
	d = Fn15140(m, c+64, ac, ad, D, ae, D, l5)
	a = m.M
	af = 1
	*I(p.Add(a, base.MemoryEA32(m, u(d), 572, 576))) = af
	aZ = *I(p.Add(a, base.MemoryEA32(m, u(l0), 4, 8)))
	bS = j(*U(p.Add(a, v(u(d))+436)))
	*I(p.Add(a, v(u(d))+544)) = af
	*J(p.Add(a, v(u(d))+436)) = bS
	ag = *I(p.Add(a, v(u(d))+4))
	*I(p.Add(a, v(u(d))+4)) = 0
	*I(p.Add(a, v(u(c))+48)) = 10282684
	a0 = Fn23974(m, l1, d, aZ, c+48)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto q
	}
	*I(p.Add(a, v(u(d))+4)) = ag
	*I(p.Add(a, v(u(d))+100)) = 0
r:
	Fn23920(m, l1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Fn24071(m, l1, l7)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(l1))+1024))
	E = c + 1268
	ai = 0
	aj = *I(p.Add(a, base.MemoryEA32(m, u(l), 20, 24)))
	*I(p.Add(a, v(u(l))+20)) = ai
	x = l + 20
	if aj == ai {
		goto s
	}
	Fn15162(m, x, aj)
	a = m.M
s:
	bT = *J(p.Add(a, base.MemoryEA32(m, u(E), 0, 8)))
	*J(p.Add(a, base.MemoryEA32(m, u(l+4), 0, 8))) = bT
	bU = *J(p.Add(a, base.MemoryEA32(m, u(c+1276), 0, 8)))
	*J(p.Add(a, base.MemoryEA32(m, u(l+12), 0, 8))) = bU
	a4 = *I(p.Add(a, base.MemoryEA32(m, u(E), 16, 20)))
	ak = 0
	*I(p.Add(a, v(u(E))+16)) = ak
	al = *I(p.Add(a, base.MemoryEA32(m, u(x), 0, 4)))
	*I(p.Add(a, u(x))) = a4
	if al == ak {
		goto t
	}
	Fn15162(m, x, al)
	a = m.M
t:
	base.MemoryCopy(m, l+24, c+1288, i(38))
	F = 1
	a5 = i(*B(p.Add(a, base.MemoryEA32(m, u(l1), 6048, 6049))))
	if a5 != F {
		goto u
	}
	e = Fn9626(m, c+48)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *I(p.Add(a, base.MemoryEA32(m, u(e), 0, 4)))
	G = 0
	am = Fn64572(m, a7, 65536, G, G)
	a = m.M
	if am == G {
		goto v
	}
	*J(p.Add(a, base.MemoryEA32(m, u(am), 0, 8))) = 2
v:
	a8 = *I(p.Add(a, u(e)))
	H = 0
	an = Fn64572(m, a8, 2, H, H)
	a = m.M
	if an == H {
		goto w
	}
	*J(p.Add(a, base.MemoryEA32(m, u(an), 0, 8))) = 10015
w:
	f = 20
x:
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[23]))), 0, 1))))
	if ao == 47 {
		goto d
	}
	if ao == 92 {
		goto d
	}
	f = f + -1
	goto x
b:
	h = *I(p.Add(a, v(u(c))+1284))
	aJ = 0
	*I(p.Add(a, v(u(c))+1284)) = aJ
	if h == aJ {
		goto e
	}
	if h == 0 {
		goto e
	}
	bR = *I(p.Add(a, base.MemoryEA32(m, u(h), 12, 16)))
	Fn15338(m, h, bR)
	a = m.M
	aK = *I(p.Add(a, u(h)))
	aL = 0
	*I(p.Add(a, u(h))) = aL
	if aK == aL {
		goto y
	}
	Fn9058(m, aK)
	a = m.M
y:
	Fn9018(m, h, 28)
	a = m.M
e:
	m.G0 = c + 1328
	return s
z:
	bP = Fn9629(m, e)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto A
	}
	s = F
	goto b
a:
	bN = i(m.ExcTag)
	b0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA32(m, u(c), 1284, 1288)))
	aG = 0
	*I(p.Add(a, v(u(c))+1284)) = aG
	if g == aG {
		goto f
	}
	if g == 0 {
		goto f
	}
	bO = *I(p.Add(a, base.MemoryEA32(m, u(g), 12, 16)))
	Fn15338(m, g, bO)
	a = m.M
	aH = *I(p.Add(a, u(g)))
	aI = 0
	*I(p.Add(a, u(g))) = aI
	if aH == aI {
		goto B
	}
	Fn9058(m, aH)
	a = m.M
B:
	Fn9018(m, g, 28)
	a = m.M
f:
	{
		m.ExcTag = u(bN)
		m.ExcVals[0] = v(b0)
		m.ExcPending = 1
	}
A:
	return 0
i:
	ac = aT
	goto j
k:
	ad = aV
	goto l
m:
	D = aW
	goto n
o:
	ae = aY
	goto p
C:
	bv = *I(p.Add(a, base.MemoryEA32(m, u(ah), 0, 4)))
	bw = *I(p.Add(a, base.MemoryEA32(m, u(bv), 364, 368)))
	if u(l4) <= u(bw) {
		goto D
	}
	bx = Fn14683(m, l1, 0)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	Fn23920(m, l1)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	Fn24071(m, l1, l7)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l1))+1024))
	X = c + 1268
	ax = 0
	ay = *I(p.Add(a, base.MemoryEA32(m, u(o), 20, 24)))
	*I(p.Add(a, v(u(o))+20)) = ax
	z = o + 20
	if ay == ax {
		goto E
	}
	Fn15162(m, z, ay)
	a = m.M
E:
	bW = *J(p.Add(a, base.MemoryEA32(m, u(X), 0, 8)))
	*J(p.Add(a, base.MemoryEA32(m, u(o+4), 0, 8))) = bW
	bX = *J(p.Add(a, base.MemoryEA32(m, u(c+1276), 0, 8)))
	*J(p.Add(a, base.MemoryEA32(m, u(o+12), 0, 8))) = bX
	bB = *I(p.Add(a, base.MemoryEA32(m, u(X), 16, 20)))
	az = 0
	*I(p.Add(a, v(u(X))+16)) = az
	aA = *I(p.Add(a, base.MemoryEA32(m, u(z), 0, 4)))
	*I(p.Add(a, u(z))) = bB
	if aA == az {
		goto F
	}
	Fn15162(m, z, aA)
	a = m.M
F:
	base.MemoryCopy(m, o+24, c+1288, i(38))
	bC = *I(p.Add(a, v(u(d))+100))
	Y = *I(p.Add(a, base.MemoryEA32(m, u(bC), 0, 4)))
	bD = *I(p.Add(a, base.MemoryEA32(m, u(Y), 196, 200)))
	bE = *I(p.Add(a, base.MemoryEA32(m, u(Y), 204, 208)))
	bF = *I(p.Add(a, base.MemoryEA32(m, u(Y), 364, 368)))
	*I(p.Add(a, v(u(c))+44)) = bF
	*I(p.Add(a, v(u(c))+40)) = l4
	*I(p.Add(a, v(u(c))+36)) = bE
	*I(p.Add(a, v(u(c))+32)) = bD
	Fn52178(m, 1805, 0, c+32)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	s = 1
	goto b
q:
	*I(p.Add(a, v(u(d))+4)) = ag
	ah = *I(p.Add(a, v(u(d))+100))
	if ah != 0 {
		goto C
	}
	goto r
u:
	bq = *I(p.Add(a, u(l2)))
	br = i(*S(p.Add(a, v(u(l2))+11)))
	bs = *I(p.Add(a, u(l3)))
	bt = i(*S(p.Add(a, v(u(l3))+11)))
	if bt < 0 {
		goto G
	}
	av = l3
H:
	*I(p.Add(a, v(u(c))+20)) = av
	if br < 0 {
		goto I
	}
	aw = l2
J:
	*I(p.Add(a, v(u(c))+16)) = aw
	Fn52178(m, 1146, 0, c+16)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	s = F
	goto b
d:
	K = 0
	if f != 0 {
		n = K
		goto c
	}
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[24]))), 0, 1))))
	if a9 != 112 {
		n = K
		goto c
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[25]))), 0, 1))))
	if ba != 108 {
		n = K
		goto c
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[26]))), 0, 1))))
	if bb == 95 {
		goto K
	}
	ap = 0
L:
	n = ap
c:
	if n == 0 {
		goto g
	}
	bc = *I(p.Add(a, u(e)))
	L = 0
	N = Fn64572(m, bc, 512, L, L)
	a = m.M
	if N == L {
		goto g
	}
	*I(p.Add(a, base.MemoryEA32(m, u(N), 0, 4))) = n
	bd = Fn9478(m, n)
	a = m.M
	*I(p.Add(a, base.MemoryEA32(m, u(N), 4, 8))) = bd
g:
	be = *I(p.Add(a, u(e)))
	O = 0
	aq = Fn64572(m, be, 128, O, O)
	a = m.M
	if aq == O {
		goto M
	}
	*J(p.Add(a, base.MemoryEA32(m, u(aq), 0, 8))) = 88
M:
	y = 36
N:
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+i(k[27]))), 0, 1))))
	if ar == 47 {
		goto h
	}
	if ar == 92 {
		goto h
	}
	P = -1
	as = y + P
	if as != P {
		y = as
		goto N
	}
	Q = P
O:
	bf = *I(p.Add(a, u(e)))
	R = 0
	T = Fn64572(m, bf, 64, R, R)
	a = m.M
	if T == R {
		goto P
	}
	*I(p.Add(a, base.MemoryEA32(m, u(T), 4, 8))) = 35 - Q
	*I(p.Add(a, u(T))) = Q + 506198
P:
	bg = *I(p.Add(a, u(e)))
	V = 0
	W = Fn64572(m, bg, 256, V, V)
	a = m.M
	if W == V {
		goto Q
	}
	*I(p.Add(a, base.MemoryEA32(m, u(W), 4, 8))) = 10
	*I(p.Add(a, u(W))) = 414347
Q:
	bh = *I(p.Add(a, u(l2)))
	bi = i(*S(p.Add(a, v(u(l2))+11)))
	bj = *I(p.Add(a, u(l3)))
	bk = i(*S(p.Add(a, v(u(l3))+11)))
	if bk < 0 {
		goto R
	}
	at = l3
S:
	*I(p.Add(a, v(u(c))+4)) = at
	if bi < 0 {
		goto T
	}
	au = l2
U:
	*I(p.Add(a, u(c))) = au
	bl = Fn9627(m, e, 10015, c)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto V
	}
	goto z
K:
	ap = 305676
	goto L
V:
	bn = i(m.ExcTag)
	bV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bo = Fn9629(m, e)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	{
		m.ExcTag = u(bn)
		m.ExcVals[0] = v(bV)
		m.ExcPending = 1
	}
	goto a
h:
	Q = y
	goto O
R:
	at = bj
	goto S
T:
	au = bh
	goto U
G:
	av = bs
	goto H
I:
	aw = bq
	goto J
D:
	q = *I(p.Add(a, v(u(l1))+1024))
	Z = c + 1268
	aB = 0
	aC = *I(p.Add(a, base.MemoryEA32(m, u(q), 20, 24)))
	*I(p.Add(a, v(u(q))+20)) = aB
	A = q + 20
	if aC == aB {
		goto W
	}
	Fn15162(m, A, aC)
	a = m.M
W:
	bY = *J(p.Add(a, base.MemoryEA32(m, u(Z), 0, 8)))
	*J(p.Add(a, base.MemoryEA32(m, u(q+4), 0, 8))) = bY
	bZ = *J(p.Add(a, base.MemoryEA32(m, u(c+1276), 0, 8)))
	*J(p.Add(a, base.MemoryEA32(m, u(q+12), 0, 8))) = bZ
	bH = *I(p.Add(a, base.MemoryEA32(m, u(Z), 16, 20)))
	aD = 0
	*I(p.Add(a, v(u(Z))+16)) = aD
	aE = *I(p.Add(a, base.MemoryEA32(m, u(A), 0, 4)))
	*I(p.Add(a, u(A))) = bH
	if aE == aD {
		goto X
	}
	Fn15162(m, A, aE)
	a = m.M
X:
	base.MemoryCopy(m, q+24, c+1288, i(38))
	r = *I(p.Add(a, v(u(d))+100))
	*I(p.Add(a, base.MemoryEA32(m, u(l6), 0, 4))) = r
	bI = *I(p.Add(a, base.MemoryEA32(m, u(r), 0, 4)))
	aF = bI + 172
	*I(p.Add(a, base.MemoryEA32(m, u(r), 344, 348))) = aF
	*I(p.Add(a, v(u(r))+340)) = aF
	C = 0
	aa = *I(p.Add(a, v(u(r))+4))
	if aa == C {
		s = C
		goto b
	}
	bJ = i(*B(p.Add(a, base.MemoryEA32(m, u(r), 1706, 1707))))
	if bJ&1 == 0 {
		s = C
		goto b
	}
	bK = *I(p.Add(a, base.MemoryEA32(m, u(aa), 0, 4)))
	bL = *I(p.Add(a, base.MemoryEA32(m, u(bK), 152, 156)))
	m.T0[bL].(func(*base.Module, i))(m, aa)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	s = C
	goto b
}
func Fn46776(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var af, c, h, ag, ah, ai, aj, ak, al, am, an, L, ao, r, y, ap i
	var aq, ar, as, at, N, l, O, au, av, aw, P, Q, s, ax, ay, az i
	var n, z, aA, aB, aC, A, o, aD, aE, aF, aG, aH, aI, t, C, aJ i
	var R, aK, aL, T, aM, D, U, w, V, aN, W, q, X, aO, Y, aP i
	var Z, e, aQ, aR, aS, aT, f, aU, aV, aW, aa, aX, aY, aZ, a0, a1 i
	var a2, a3, ab, a4, a5, a6, a7, g, a8, a9, ba, E, bb, bc, bd, be i
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, F, ac, bo, bp, bq, br, bs i
	var G, bt, bu, bv, bw, d, bx, by, bz, x, H, ad, bA, bB, bC, bD i
	var bE, K i
	var bF, ae, bG, bH, bI, bJ, bK, bL j
	_ = aw
	af = m.G0
	c = af - 48
	m.G0 = c
	h = Fn11138(m, c, 1084777)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	ah = Fn46667(m, l0, h)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto m
	}
	am = i(*S(p.Add(a, base.MemoryEA32(m, u(h), 11, 12))))
	if -1 < am {
		goto n
	}
	an = *I(p.Add(a, u(h)))
	Fn9058(m, an)
	a = m.M
n:
	if ah != 0 {
		K = 1
		goto h
	}
	ae = 0
	*J(p.Add(a, base.MemoryEA32(m, u(c+12), 0, 8))) = ae
	L = 0
	*B(p.Add(a, base.MemoryEA32(m, u(c+20), 0, 1))) = b(L)
	*J(p.Add(a, base.MemoryEA32(m, u(c), 4, 12))) = ae
	*I(p.Add(a, u(c))) = l0
	ao = m.G1
	r = ao + 492
	if l1 != 0 {
		l = L
		goto d
	}
	y = 0
	ap = i(*B(p.Add(a, base.MemoryEA32(m, 0, 17818900, 17818901))))
	if ap != 0 {
		l = y
		goto d
	}
	aq = *I(p.Add(a, base.MemoryEA32(m, 0, 18385916, 18385920)))
	if aq != 80300 {
		l = y
		goto d
	}
	ar = *I(p.Add(a, base.MemoryEA32(m, 0, 18385920, 18385924)))
	if ar != 80413 {
		l = y
		goto d
	}
	as = 0
	at = *I(p.Add(a, base.MemoryEA32(m, 0, 18385924, 18385928)))
	if at == 3 {
		goto o
	}
	N = as
p:
	l = N
d:
	O = *I(p.Add(a, base.MemoryEA32(m, u(r), 0, 4)))
	*I(p.Add(a, u(r))) = l
	au = 0
	av = *I(p.Add(a, base.MemoryEA32(m, 0, 18385924, 18385928)))
	if av != 3 {
		s = 1
		goto e
	}
	aw = 0
	P = *I(p.Add(a, k[28]))
	Q = i(*B(p.Add(a, k[29])))
	if Q != 0 {
		goto q
	}
	if u(P) < 80300 {
		goto r
	}
q:
	if Q != 0 {
		s = 1
		goto e
	}
	if u(P+-90000) < 4294957597 {
		s = 1
		goto e
	}
r:
	s = 0
e:
	ax = Fn46585(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto c
	}
	az = *I(p.Add(a, base.MemoryEA32(m, u(ax), 0, 4)))
	n = az
	z = au
s:
	aA = Fn46585(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto c
	}
	if z&1 != 0 {
		goto t
	}
	aC = *I(p.Add(a, base.MemoryEA32(m, u(aA), 4, 8)))
	if n != aC {
		goto u
	}
t:
	A = 1
	if z&A != 0 {
		x = A
		goto i
	}
	o = Fn11138(m, c+36, 1076244)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = Fn46667(m, l0, o)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto v
	}
	bx = i(*S(p.Add(a, base.MemoryEA32(m, u(o), 11, 12))))
	if -1 < bx {
		goto w
	}
	by = *I(p.Add(a, u(o)))
	Fn9058(m, by)
	a = m.M
w:
	if aE != 0 {
		x = A
		goto i
	}
	bz = 0
	*I(p.Add(a, k[30])) = 4
	x = bz
i:
	*I(p.Add(a, u(r))) = O
	H = *I(p.Add(a, base.MemoryEA32(m, u(c), 16, 20)))
	ad = 0
	*I(p.Add(a, v(u(c))+16)) = ad
	if H == ad {
		goto x
	}
	bA = *I(p.Add(a, base.MemoryEA32(m, u(H), 0, 4)))
	bB = *I(p.Add(a, base.MemoryEA32(m, u(bA), 64, 68)))
	m.T0[bB].(func(*base.Module, i))(m, H)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto c
	}
x:
	bD = i(*S(p.Add(a, v(u(c))+15)))
	if -1 < bD {
		K = x
		goto h
	}
	bE = *I(p.Add(a, v(u(c))+4))
	Fn9058(m, bE)
	a = m.M
	K = x
h:
	m.G0 = c + 48
	return K
m:
	aj = i(m.ExcTag)
	bF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ak = i(*S(p.Add(a, base.MemoryEA32(m, u(h), 11, 12))))
	if -1 < ak {
		goto y
	}
	al = *I(p.Add(a, u(h)))
	Fn9058(m, al)
	a = m.M
y:
	{
		m.ExcTag = u(aj)
		m.ExcVals[0] = v(bF)
		m.ExcPending = 1
	}
c:
	return 0
o:
	N = c
	goto p
b:
	n = n + 4
	z = d
	goto s
z:
	bv = i(*S(p.Add(a, v(u(c))+47)))
	if -1 < bv {
		d = ab
		goto b
	}
	bw = *I(p.Add(a, u(f)))
	Fn9058(m, bw)
	a = m.M
	d = ab
	goto b
j:
	bt = i(*S(p.Add(a, base.MemoryEA32(m, u(c), 47, 48))))
	if -1 < bt {
		d = G
		goto b
	}
	bu = *I(p.Add(a, base.MemoryEA32(m, u(g), 0, 4)))
	Fn9058(m, bu)
	a = m.M
	d = G
	goto b
a:
	bn = i(m.ExcTag)
	bL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA32(m, u(r), 0, 4))) = O
	F = *I(p.Add(a, base.MemoryEA32(m, u(c), 16, 20)))
	ac = 0
	*I(p.Add(a, v(u(c))+16)) = ac
	if F == ac {
		goto A
	}
	bo = *I(p.Add(a, base.MemoryEA32(m, u(F), 0, 4)))
	bp = *I(p.Add(a, base.MemoryEA32(m, u(bo), 64, 68)))
	m.T0[bp].(func(*base.Module, i))(m, F)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto c
	}
A:
	br = i(*S(p.Add(a, v(u(c))+15)))
	if -1 < br {
		goto B
	}
	bs = *I(p.Add(a, v(u(c))+4))
	Fn9058(m, bs)
	a = m.M
B:
	{
		m.ExcTag = u(bn)
		m.ExcVals[0] = v(bL)
		m.ExcPending = 1
	}
	goto c
u:
	t = 0
	C = *I(p.Add(a, base.MemoryEA32(m, u(n), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA32(m, u(C), 28, 32)))
	if 3 < u(aJ+-1) {
		d = t
		goto b
	}
	if l1 == 0 {
		Z = C
		goto C
	}
	R = *I(p.Add(a, v(u(C))+24))
	aK = *I(p.Add(a, base.MemoryEA32(m, u(R), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA32(m, u(aK), 0, 4)))
	T = m.T0[aL].(func(*base.Module, i) i)(m, R)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	D = l1 + 4
	U = *I(p.Add(a, base.MemoryEA32(m, u(l1), 4, 8)))
	if U == 0 {
		goto k
	}
	w = U
	V = D
D:
	aN = Fn25398(m, w+16, T)
	a = m.M
	W = base.I32_extend8_s(aN)
	if W < 0 {
		goto E
	}
	q = w
F:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(u(W)>>29)&4)), 0, 4)))
	if X != 0 {
		w = X
		V = q
		goto D
	}
	if q == D {
		goto k
	}
	aO = Fn25398(m, T, q+16)
	a = m.M
	if -1 < base.I32_extend8_s(aO) {
		Y = q
		goto G
	}
k:
	Y = D
G:
	if Y == l1+4 {
		d = t
		goto b
	}
	aP = *I(p.Add(a, u(n)))
	Z = aP
C:
	e = *I(p.Add(a, base.MemoryEA32(m, u(Z), 24, 28)))
	if s == 0 {
		goto H
	}
	aQ = *I(p.Add(a, base.MemoryEA32(m, u(e), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA32(m, u(aQ), 16, 20)))
	aS = m.T0[aR].(func(*base.Module, i) i)(m, e)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != 0 {
		d = t
		goto b
	}
	f = Fn11138(m, c+36, 9359917)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *I(p.Add(a, u(e)))
	aW = *I(p.Add(a, base.MemoryEA32(m, u(aV), 8, 12)))
	aa = m.T0[aW].(func(*base.Module, i) i)(m, e)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto f
	}
	aY = *I(p.Add(a, base.MemoryEA32(m, u(aa), 0, 4)))
	aZ = *I(p.Add(a, base.MemoryEA32(m, u(aY), 20, 24)))
	m.T0[aZ].(func(*base.Module, i, i))(m, c+24, aa)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto f
	}
	a1 = i(*S(p.Add(a, base.MemoryEA32(m, u(c), 47, 48))))
	if -1 < a1 {
		goto I
	}
	a2 = *I(p.Add(a, base.MemoryEA32(m, u(f), 0, 4)))
	Fn9058(m, a2)
	a = m.M
I:
	bH = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, base.MemoryEA32(m, u(f), 0, 8))) = bH
	a3 = *I(p.Add(a, base.MemoryEA32(m, u(c+32), 0, 4)))
	*I(p.Add(a, base.MemoryEA32(m, u(f+8), 0, 4))) = a3
	ab = Fn46667(m, l0, f)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto f
	}
	goto z
v:
	aG = i(m.ExcTag)
	bG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aH = i(*S(p.Add(a, base.MemoryEA32(m, u(o), 11, 12))))
	if -1 < aH {
		goto J
	}
	aI = *I(p.Add(a, u(o)))
	Fn9058(m, aI)
	a = m.M
J:
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(bG)
		m.ExcPending = 1
	}
	goto a
E:
	q = V
	goto F
H:
	if e == 0 {
		d = t
		goto b
	}
	g = Fn11138(m, c+36, 9359917)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *I(p.Add(a, base.MemoryEA32(m, u(e), 0, 4)))
	ba = *I(p.Add(a, base.MemoryEA32(m, u(a9), 20, 24)))
	E = m.T0[ba].(func(*base.Module, i) i)(m, e)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto g
	}
	if E != 0 {
		goto K
	}
	G = 0
	goto j
f:
	a5 = i(m.ExcTag)
	bI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a6 = i(*S(p.Add(a, base.MemoryEA32(m, u(c), 47, 48))))
	if -1 < a6 {
		goto L
	}
	a7 = *I(p.Add(a, base.MemoryEA32(m, u(f), 0, 4)))
	Fn9058(m, a7)
	a = m.M
L:
	{
		m.ExcTag = u(a5)
		m.ExcVals[0] = v(bI)
		m.ExcPending = 1
	}
	goto a
l:
	G = bi
	goto j
g:
	bk = i(m.ExcTag)
	bK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bl = i(*S(p.Add(a, base.MemoryEA32(m, u(c), 47, 48))))
	if -1 < bl {
		goto M
	}
	bm = *I(p.Add(a, base.MemoryEA32(m, u(g), 0, 4)))
	Fn9058(m, bm)
	a = m.M
M:
	{
		m.ExcTag = u(bk)
		m.ExcVals[0] = v(bK)
		m.ExcPending = 1
	}
	goto a
K:
	bc = *I(p.Add(a, base.MemoryEA32(m, u(E), 0, 4)))
	bd = *I(p.Add(a, base.MemoryEA32(m, u(bc), 20, 24)))
	m.T0[bd].(func(*base.Module, i, i))(m, c+24, E)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto g
	}
	bf = i(*S(p.Add(a, base.MemoryEA32(m, u(c), 47, 48))))
	if -1 < bf {
		goto N
	}
	bg = *I(p.Add(a, base.MemoryEA32(m, u(g), 0, 4)))
	Fn9058(m, bg)
	a = m.M
N:
	bJ = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, base.MemoryEA32(m, u(g), 0, 8))) = bJ
	bh = *I(p.Add(a, base.MemoryEA32(m, u(c+32), 0, 4)))
	*I(p.Add(a, base.MemoryEA32(m, u(g+8), 0, 4))) = bh
	bi = Fn46667(m, l0, g)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto g
	}
	goto l
	goto l
}
func Fn51959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ae, c, af, ag, ah, ai, aj, ak, al, am, an, ao, q, D, ap i
	var s, x, e, aq, o, ar, d, as, y, at, E, au, z, av, F, aw i
	var G, ax, K, L, ay, az, N, aA, aB, O, aC, aD, aE, aF, aG, P i
	var aH, l, Q, aI, aJ, aK, R, aL, aM, aN, aO, aP, aQ, aR, S, aS i
	var n, f, aT, T, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 i
	var a6, r, a7, a8, a9, ba, bb, bc, bd, A, be, V, bf, bg, bh, W i
	var bi, X, bj, bk, bl, Y, bm, Z, bn, bo, bp, bq, br, g i
	var aa, w, bs, t, ab, bt, ac, ad j
	_, _, _, _ = ay, aF, aJ, aQ
	C = 0
	aa = 0
	ae = m.G0
	c = ae - 96
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4))) = C
	*I(p.Add(a, v(u(c))+64)) = C
	*I(p.Add(a, v(u(c))+60)) = l1
	*I(p.Add(a, v(u(c))+56)) = l0
	*J(p.Add(a, v(u(c))+80)) = aa
	*J(p.Add(a, v(u(c))+72)) = aa
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(c))+68)) = af
	ag = Fn51970(m, c+56, 11138468, 11138476)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto b
	}
	ai = Fn51970(m, c+56, 11138484, 11138492)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto b
	}
	ak = Fn51970(m, c+56, 11138500, 11138508)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto b
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1908, 4)))
	if am != 16005200 {
		goto g
	}
	an = Fn51970(m, c+56, 11138516, 11138524)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		goto e
	}
b:
	g = 0
c:
	m.G0 = c + 96
	return g
a:
	return 0
e:
	aZ = Fn51970(m, c+56, 11138532, 11138540)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ != 0 {
		goto b
	}
	a1 = Fn51970(m, c+56, 11138548, 11138556)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 != 0 {
		goto b
	}
	a3 = Fn51970(m, c+56, 11138564, 11138572)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 != 0 {
		goto b
	}
	a5 = Fn51972(m, c+56, 14840796, 11138460)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 != 0 {
		g = 0
		goto c
	}
	r = 0
	*I(p.Add(a, v(u(c))+40)) = r
	*I(p.Add(a, v(u(c))+16)) = r
	*I(p.Add(a, v(u(c))+8)) = l0
	ad = 0
	*J(p.Add(a, v(u(c))+32)) = ad
	*J(p.Add(a, v(u(c))+24)) = ad
	*I(p.Add(a, v(u(c))+12)) = l1
	a7 = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(c))+20)) = a7
	a8 = Fn51969(m, c+8)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 != 0 {
		g = r
		goto c
	}
	ba = Fn51976(m, c+56, 11138460)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = ba
	bc = Fn24365(m, c+20, c+92)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc != 0 {
		g = r
		goto c
	}
	if l2 == 0 {
		goto h
	}
	A = Fn51973(m, c+8, 11138476, l2)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if A == 0 {
		g = r
		goto c
	}
	V = *I(p.Add(a, v(u(c))+36))
	if V == 0 {
		Z = A
		goto f
	}
	bf = *I(p.Add(a, v(u(c))+12))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 12, 4)))
	bh = *I(p.Add(a, v(u(c))+8))
	W = Fn24362(m, bg, bh, V, A)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+36)) = W
	if W != 0 {
		goto d
	}
	g = r
	goto c
g:
	q = *I(p.Add(a, v(u(l1))+12))
	D = Fn9693(m, 212, q, 9685386)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if D == 0 {
		goto b
	}
	s = 0
	x = 970926
	e = Fn12992(m, D, l0)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 144, 8))) = 0
	*I(p.Add(a, v(u(e))+140)) = x
	*I(p.Add(a, v(u(e))+136)) = s
	*I(p.Add(a, v(u(e))+132)) = s
	*B(p.Add(a, v(u(e))+124)) = b(s)
	*I(p.Add(a, v(u(e))+120)) = x
	*I(p.Add(a, v(u(e))+116)) = s
	*I(p.Add(a, v(u(e))+112)) = s
	*I(p.Add(a, u(e))) = 9927408
	aq = Fn9478(m, x)
	a = m.M
	*I(p.Add(a, v(u(e))+60)) = aq
	*I(p.Add(a, v(u(e))+56)) = x
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 152, 8))) = w
	*I(p.Add(a, u(e))) = 9921212
	o = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 208, 2))) = h(o)
	*I(p.Add(a, v(u(e))+204)) = o
	*B(p.Add(a, v(u(e))+200)) = b(o)
	*I(p.Add(a, v(u(e))+196)) = o
	ar = 65535
	*H(p.Add(a, v(u(e))+192)) = h(ar)
	*I(p.Add(a, v(u(e))+188)) = o
	*B(p.Add(a, v(u(e))+184)) = b(o)
	*I(p.Add(a, v(u(e))+180)) = o
	*J(p.Add(a, v(u(e))+172)) = -1
	*I(p.Add(a, v(u(e))+48)) = 2
	*J(p.Add(a, base.MemoryEA(m, v(u(e+160)), 0, 8))) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(e+168)), 0, 4))) = o
	*H(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 2))) = h(o)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = w
	*J(p.Add(a, v(u(c))+8)) = w
	*I(p.Add(a, v(u(c))+36)) = q
	d = Fn9693(m, 128, q, 9685386)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if d == 0 {
		g = s
		goto c
	}
	y = 0
	bs = j(*U(p.Add(a, base.MemoryEA(m, 0, 16044476, 4))))
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 8))) = t
	at = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(d+at)), 0, 8))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4))) = 4
	E = 15060140
	*I(p.Add(a, v(u(d))+44)) = E
	*B(p.Add(a, v(u(d))+40)) = b(y)
	*I(p.Add(a, v(u(d))+36)) = y
	*I(p.Add(a, v(u(d))+32)) = E
	*I(p.Add(a, v(u(d))+28)) = y
	*J(p.Add(a, v(u(d))+20)) = t
	*I(p.Add(a, u(d))) = 9948048
	au = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 98, 1))) = b(au)
	*H(p.Add(a, v(u(d))+96)) = h(y)
	*J(p.Add(a, v(u(d))+88)) = 4294967295
	*J(p.Add(a, v(u(d))+80)) = t
	z = 1
	*B(p.Add(a, v(u(d))+76)) = b(z)
	*J(p.Add(a, v(u(d))+68)) = t
	*B(p.Add(a, v(u(d))+64)) = b(z)
	*J(p.Add(a, v(u(d))+56)) = t
	av = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if av&4096 != 0 {
		goto i
	}
	F = 3
j:
	*I(p.Add(a, v(u(d))+52)) = F
	ab = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+104)), 0, 8))) = ab
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 99, 8))) = ab
	aw = m.G1
	G = *I(p.Add(a, base.MemoryEA(m, v(u(aw+384)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	*I(p.Add(a, v(u(d))+20)) = ax
	*I(p.Add(a, v(u(G))+8)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 120, 8))) = bs
	*J(p.Add(a, v(u(d))+48)) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	*J(p.Add(a, v(u(d))+112)) = 0
	K = 1
	*B(p.Add(a, v(u(d))+107)) = b(K)
	L = 8
	*B(p.Add(a, v(u(d))+98)) = b(L)
	*B(p.Add(a, v(u(d))+103)) = b(K)
	*I(p.Add(a, v(u(d))+80)) = 10
	*I(p.Add(a, u(d))) = 9928940
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = d
	ay = Fn12335(m, c+L, c+92)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	N = Fn9693(m, 128, q, 9685386)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if N == 0 {
		goto b
	}
	aB = 0
	O = 3
	aC = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	aD = Fn11994(m, N, 162848, O, aC, 4, O)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+52)) = aD
	aF = Fn12335(m, c+8, c+52)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	P = Fn9693(m, 128, q, 9685386)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if P == 0 {
		g = aB
		goto c
	}
	bt = j(*U(p.Add(a, k[31])))
	l = Fn12990(m, P)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 120, 8))) = bt
	*J(p.Add(a, v(u(l))+48)) = 4294967301
	*I(p.Add(a, v(u(l))+44)) = 15078284
	*J(p.Add(a, v(u(l))+112)) = 0
	Q = 1
	*B(p.Add(a, v(u(l))+107)) = b(Q)
	aI = 8
	*B(p.Add(a, v(u(l))+98)) = b(aI)
	*B(p.Add(a, v(u(l))+103)) = b(Q)
	*I(p.Add(a, v(u(l))+80)) = 10
	*I(p.Add(a, u(l))) = 9928940
	*I(p.Add(a, v(u(c))+48)) = l
	aJ = Fn12335(m, c+8, c+48)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	R = Fn9693(m, 128, q, 9685386)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if R == 0 {
		goto b
	}
	aM = 0
	aN = *I(p.Add(a, k[32]))
	aO = Fn11994(m, R, 9359917, aM, aN, 4, 3)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+44)) = aO
	aQ = Fn12335(m, c+8, c+44)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	S = Fn9693(m, 212, q, 9685386)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	n = 0
	f = Fn13127(m, S, l0, n, n, 780104)
	a = m.M
	ac = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 152, 8))) = ac
	*I(p.Add(a, u(f))) = 9921212
	*H(p.Add(a, base.MemoryEA(m, v(u(f)), 208, 2))) = h(n)
	*I(p.Add(a, v(u(f))+204)) = n
	*B(p.Add(a, v(u(f))+200)) = b(n)
	*I(p.Add(a, v(u(f))+196)) = n
	aT = 65535
	*H(p.Add(a, v(u(f))+192)) = h(aT)
	*I(p.Add(a, v(u(f))+188)) = n
	*B(p.Add(a, v(u(f))+184)) = b(n)
	*I(p.Add(a, v(u(f))+180)) = n
	*J(p.Add(a, v(u(f))+172)) = -1
	*I(p.Add(a, v(u(f))+48)) = 2
	*J(p.Add(a, base.MemoryEA(m, v(u(f+160)), 0, 8))) = ac
	*I(p.Add(a, base.MemoryEA(m, v(u(f+168)), 0, 4))) = n
	T = Fn9693(m, 240, q, 9685386)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if T == 0 {
		goto b
	}
	aV = Fn24339(m, T, l0, c+8, e, f)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = Fn51971(m, c+56, aV, 11138524)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != 0 {
		g = 0
		goto c
	}
	goto e
i:
	F = z
	goto j
d:
	bn = Fn51975(m, c+8, 11138476)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn != 0 {
		g = r
		goto c
	}
	bp = Fn51977(m, c+8)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *I(p.Add(a, v(u(l1))+1024))
	*I(p.Add(a, base.MemoryEA(m, v(u(br)), 4, 4))) = 26
	g = bp
	goto c
f:
	*I(p.Add(a, v(u(c))+36)) = Z
	goto d
h:
	if l3 == 0 {
		goto d
	}
	X = *I(p.Add(a, v(u(c))+36))
	if X == 0 {
		Z = l3
		goto f
	}
	bj = *I(p.Add(a, v(u(c))+12))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 12, 4)))
	bl = *I(p.Add(a, v(u(c))+8))
	Y = Fn24362(m, bk, bl, X, l3)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+36)) = Y
	if Y != 0 {
		goto d
	}
	g = r
	goto c
}
func Fn51961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ac, c, x, y, z, ad, ae, af, ag, ah, A, n, ai, C, aj, ak i
	var al, am, f, D, an, ao, ap, aq, ar, as, at, au, av, aw, ax, E i
	var ay, az, aA, aB, aC, aD, F, G, o, aE, aF, g, aG, q, aH, H i
	var aI, K, L, N, aJ, O, P, Q, aK, aL, aM, r, aN, aO, R, aP i
	var aQ, aR, aS, aT, aU, aV, aW, e, aX, T, aY, aZ, a0, a1, a2, a3 i
	var U, a4, a5, a6, a7, a8, a9, s, ba, V, bb, bc, bd, t, be, W i
	var h, bf, X, bg, bh, bi, w, bj, k, bk, bl, bm, Y, bn, bo, bp i
	var bq, br, bs, bt, bu, bv, Z, d, bw, bx, l i
	var aa, ab, by j
	_, _, _, _, _, _, _, _ = aj, ap, ar, au, aw, az, aB, aG
	ac = m.G0
	c = ac - 112
	m.G0 = c
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 68, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 228, 4)))
	if z != 0 {
		A = z
		goto j
	}
	ad = Fn25541(m, x, y+228, c+108)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	if ad != 0 {
		l = 0
		goto d
	}
	af = *I(p.Add(a, v(u(l1))+1024))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 68, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 228, 4)))
	A = ah
j:
	n = 0
	if l2 == n {
		C = n
		goto k
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	C = ai
k:
	aj = Fn51982(m, A, C)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	al = *I(p.Add(a, v(u(l1))+1024))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 68, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 228, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4))) = f
	D = Fn9478(m, f)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4))) = D
	an = Fn28110(m, c+100, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	if an != 0 {
		l = n
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+88)) = 0
	if l4 == 0 {
		goto l
	}
	ap = Fn12956(m, c+88, 407065, 4)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
g:
	aD = *I(p.Add(a, v(u(c))+92))
	F = i(*S(p.Add(a, v(u(c))+99)))
	if F < 0 {
		goto m
	}
	G = F
n:
	o = Fn13858(m, l1+4, G+1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *I(p.Add(a, v(u(c))+92))
	g = i(*S(p.Add(a, v(u(c))+99)))
	aG = base.B2i32(g < 0)
	if g < 0 {
		goto o
	}
	q = g
p:
	if q == 0 {
		goto q
	}
	aH = *I(p.Add(a, v(u(c))+88))
	if g < 0 {
		goto r
	}
	H = c + 88
s:
	base.MemoryCopy(m, o, H, q)
q:
	aI = *I(p.Add(a, v(u(c))+92))
	K = i(*S(p.Add(a, v(u(c))+99)))
	if K < 0 {
		goto t
	}
	L = K
u:
	N = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o+L)), 0, 1))) = b(N)
	*I(p.Add(a, v(u(c))+80)) = o
	aJ = *I(p.Add(a, v(u(c))+92))
	O = i(*S(p.Add(a, v(u(c))+99)))
	if O < N {
		goto v
	}
	P = O
w:
	*I(p.Add(a, v(u(c))+84)) = P
	Q = 0
	*I(p.Add(a, v(u(c))+76)) = Q
	*I(p.Add(a, v(u(c))+52)) = Q
	*I(p.Add(a, v(u(c))+44)) = l0
	aa = 0
	*J(p.Add(a, v(u(c))+68)) = aa
	*J(p.Add(a, v(u(c))+60)) = aa
	*I(p.Add(a, v(u(c))+48)) = l1
	aK = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(c))+56)) = aK
	aL = Fn51970(m, c+44, 11138620, 11138628)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	r = 0
	if aL != 0 {
		d = r
		goto b
	}
	aN = Fn51970(m, c+44, 11138612, c+80)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		d = r
		goto b
	}
	if l4 == 0 {
		goto x
	}
	R = 0
	aP = Fn51962(m, c+44, R)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		goto e
	}
	d = R
b:
	bw = i(*S(p.Add(a, v(u(c))+99)))
	if -1 < bw {
		l = d
		goto d
	}
	bx = *I(p.Add(a, v(u(c))+88))
	Fn9058(m, bx)
	a = m.M
	l = d
d:
	m.G0 = c + 112
	return l
c:
	return 0
y:
	bv = *I(p.Add(a, v(u(l1))+1024))
	if l4 != 0 {
		goto z
	}
	Z = 12
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(bv)), 4, 4))) = Z
	d = bq
	goto b
a:
	bs = i(m.ExcTag)
	by = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bt = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 1))))
	if -1 < bt {
		goto B
	}
	bu = *I(p.Add(a, v(u(c))+88))
	Fn9058(m, bu)
	a = m.M
B:
	{
		m.ExcTag = u(bs)
		m.ExcVals[0] = v(by)
		m.ExcPending = 1
	}
	goto c
l:
	ar = Fn12956(m, c+88, 545145, 10)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = Fn9478(m, f)
	a = m.M
	au = Fn12956(m, c+88, f, at)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if l2 == 0 {
		goto g
	}
	aw = Fn12956(m, c+88, 1476966, 2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ay = Fn9478(m, E)
	a = m.M
	az = Fn12956(m, c+88, E, ay)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = Fn12956(m, c+88, 1475708, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto g
m:
	G = aD
	goto n
o:
	q = aF
	goto p
r:
	H = aH
	goto s
t:
	L = aI
	goto u
v:
	P = aJ
	goto w
e:
	aV = Fn51972(m, c+44, 14840796, 11138604)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV != 0 {
		d = 0
		goto b
	}
	e = 0
	*I(p.Add(a, v(u(c))+40)) = e
	*I(p.Add(a, v(u(c))+16)) = e
	*I(p.Add(a, v(u(c))+8)) = l0
	ab = 0
	*J(p.Add(a, v(u(c))+32)) = ab
	*J(p.Add(a, v(u(c))+24)) = ab
	*I(p.Add(a, v(u(c))+12)) = l1
	aX = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(c))+20)) = aX
	T = c + 80
	aY = Fn51970(m, c+8, T, T)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY != 0 {
		d = e
		goto b
	}
	if l4 == 0 {
		goto C
	}
	a0 = Fn51962(m, c+8, 1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto f
	}
	d = e
	goto b
x:
	aR = *I(p.Add(a, v(u(l1))+1024))
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(aR)), 1028, 1))))
	if aS != 1 {
		goto e
	}
	aT = Fn51970(m, c+44, 11138636, 11138644)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		d = r
		goto b
	}
	goto e
f:
	a6 = Fn51976(m, c+44, 11138604)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = a6
	a8 = Fn24365(m, c+20, c)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 != 0 {
		d = e
		goto b
	}
	*I(p.Add(a, v(u(c))+4)) = D
	*I(p.Add(a, u(c))) = f
	s = Fn51974(m, c+8, 11138628, c)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	V = *I(p.Add(a, v(u(c))+36))
	if V != 0 {
		goto D
	}
	*I(p.Add(a, v(u(c))+36)) = s
	W = s
E:
	if l2 == 0 {
		k = W
		goto h
	}
	h = Fn51973(m, c+8, c+80, l2)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if h == 0 {
		d = e
		goto b
	}
	X = *I(p.Add(a, v(u(c))+36))
	if X != 0 {
		goto F
	}
	*I(p.Add(a, v(u(c))+36)) = h
	k = h
h:
	if l3 == 0 {
		goto i
	}
	if k != 0 {
		goto G
	}
	*I(p.Add(a, v(u(c))+36)) = l3
i:
	bo = Fn51975(m, c+8, c+80)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo != 0 {
		d = e
		goto b
	}
	bq = Fn51977(m, c+8)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto y
C:
	a2 = *I(p.Add(a, v(u(l1))+1024))
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a2)), 1028, 1))))
	if a3 != 1 {
		goto f
	}
	U = 11138644
	a4 = Fn51970(m, c+8, U, U)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 != 0 {
		d = e
		goto b
	}
	goto f
D:
	bb = *I(p.Add(a, v(u(c))+12))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 12, 4)))
	bd = *I(p.Add(a, v(u(c))+8))
	t = Fn24362(m, bc, bd, V, s)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+36)) = t
	if t == 0 {
		d = e
		goto b
	}
	W = t
	goto E
F:
	bg = *I(p.Add(a, v(u(c))+12))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 12, 4)))
	bi = *I(p.Add(a, v(u(c))+8))
	w = Fn24362(m, bh, bi, X, h)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+36)) = w
	if w == 0 {
		d = e
		goto b
	}
	k = w
	goto h
G:
	bk = *I(p.Add(a, v(u(c))+12))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 12, 4)))
	bm = *I(p.Add(a, v(u(c))+8))
	Y = Fn24362(m, bl, bm, k, l3)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+36)) = Y
	if Y == 0 {
		d = e
		goto b
	}
	goto i
z:
	Z = 28
	goto A
}
func Fn52424(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aX, b, aY, D, aZ, h, a0, E, af, l, e, F, ag, a1, r, ah i
	var ai, s, a2, t, aj, ak, w, a3, x, al, am, an, y, a4, ao, f i
	var c, d, a5, G, R, a6, ap, aq, ar, T, U, H, n, o, K, as i
	var a7, at, q, V, W, au, av, aw, ax, ay, az, aA, aB, X, a8, a9 i
	var z, ba, g, aC, bb, L, bc, aD, aE, A, C, bd, Y, N, O, aF i
	var be, Z, aa, bf, ab, aG, bg, aH, bh, aI, bi, aJ, aK, k, bj, bk i
	var P, bl, aL, bm, aM, ac, bn, bo, bp, bq, br, bs, aN, bt, aO, bu i
	var bv, aP, bw, bx, by, bz, bA, bB, bC, bD, Q, bE, bF, bG, bH, aQ i
	var aR, bI, bJ, bK, bL, bM, bN, bO, aS, bP, aT, bQ, bR, bS, bT, bU i
	var aU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, aV, b4, b5, b6, b7, b8 i
	var b9, ca, cb, aW, cc, cd, ce, cf, cg, ad, ch, ci, cj, ae i
	var ck, cl, cm, cn, co, cp j
	_, _, _, _, _, _ = aZ, bl, bS, bX, b6, ce
	aX = m.G0
	b = aX - 80
	m.G0 = b
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	aZ = base.B2i32(D < 0)
	if D < 0 {
		goto q
	}
	h = l0
r:
	a0 = *I(p.Add(a, v(u(l0))+4))
	if D < 0 {
		goto s
	}
	E = D
t:
	if E < 3 {
		goto e
	}
	af = h + E
	l = E
	e = h
u:
	F = l + -2
	ag = 0
	if e&3 == ag {
		goto i
	}
	if F == 0 {
		goto i
	}
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if a1 != 58 {
		goto v
	}
	n = e
	o = F
c:
	K = n
	as = o
w:
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	if a7 != 58 {
		goto x
	}
	q = K
y:
	if q == 0 {
		goto e
	}
	V = q
	W = 1089459
	au = 3
z:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	if av != aw {
		goto A
	}
	ax = 1
	ay = au + -1
	if ay != 0 {
		V = V + ax
		W = W + ax
		au = ay
		goto z
	}
	az = 0
B:
	if az == 0 {
		goto C
	}
	aA = q + 1
	aB = af - aA
	if 3 <= aB {
		l = aB
		e = aA
		goto u
	}
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = h
	Fn52425(m, 3527, 0, b)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	ae = 1
j:
	m.G0 = b + 80
	return ae
q:
	h = aY
	goto r
D:
	Fn41861(m, b+68, h, h+X, X)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	z = Fn12247(m, l2, b+68)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if g == 0 {
		goto f
	}
	aC = base.I32_popcnt(g)
	if 1 < u(aC) {
		goto E
	}
	L = (g + -1) & z
k:
	bc = *I(p.Add(a, u(l2)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(bc+L<<2)), 0, 4)))
	if aD == 0 {
		goto f
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	if aE == 0 {
		goto f
	}
	A = aE
F:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if C == z {
		goto G
	}
	if 1 < u(aC) {
		goto H
	}
	Y = C & (g + -1)
l:
	if Y == L {
		goto m
	}
f:
	k = Fn9646(m, b+48, 545200)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto d
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4)))
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 79, 1))))
	bl = base.B2i32(P < 0)
	if P < 0 {
		goto I
	}
	aL = b + 68
J:
	bm = *I(p.Add(a, v(u(b))+72))
	if P < 0 {
		goto K
	}
	aM = P
L:
	ac = Fn7953(m, k, aL, aM)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto M
	}
	aN = ac + 8
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4))) = bt
	cl = *J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8)))
	*J(p.Add(a, v(u(b))+24)) = cl
	*J(p.Add(a, u(ac))) = 0
	aO = 0
	*I(p.Add(a, u(aN))) = aO
	*I(p.Add(a, v(u(b))+64)) = 11144196
	bu = *I(p.Add(a, v(u(b))+24))
	bv = i(*S(p.Add(a, v(u(b))+35)))
	if bv < aO {
		goto N
	}
	aP = b + 24
O:
	bw = Fn52512(m, aP, b+60)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto d
	}
	if bw == 0 {
		goto P
	}
	*I(p.Add(a, v(u(b))+60)) = 0
P:
	by = i(*S(p.Add(a, v(u(b))+35)))
	if -1 < by {
		goto Q
	}
	bz = *I(p.Add(a, v(u(b))+24))
	bA = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, bz, bA&2147483647)
	a = m.M
Q:
	bB = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < bB {
		goto R
	}
	bC = *I(p.Add(a, u(k)))
	bD = *I(p.Add(a, v(u(k))+8))
	Fn9018(m, bC, bD&2147483647)
	a = m.M
R:
	Q = *I(p.Add(a, v(u(b))+60))
	if Q != 0 {
		goto S
	}
	bE = *I(p.Add(a, u(l0)))
	bF = i(*S(p.Add(a, v(u(l0))+11)))
	bG = *I(p.Add(a, v(u(b))+68))
	bH = i(*S(p.Add(a, v(u(b))+79)))
	if bH < 0 {
		goto T
	}
	aQ = b + 68
U:
	*I(p.Add(a, v(u(b))+16)) = aQ
	if bF < 0 {
		goto V
	}
	aR = l0
W:
	*I(p.Add(a, v(u(b))+20)) = aR
	Fn52425(m, 3528, 0, b+16)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto g
	}
n:
	aW = *I(p.Add(a, v(u(b))+60))
	if aW == 0 {
		goto X
	}
	cc = *I(p.Add(a, v(u(b))+64))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(cc)), 8, 4)))
	ce = m.T0[cd].(func(*base.Module, i) i)(m, aW)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto Y
	}
X:
	if Q != 0 {
		goto o
	}
	ad = 1
Z:
	ch = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 79, 1))))
	if -1 < ch {
		ae = ad
		goto j
	}
	ci = *I(p.Add(a, v(u(b))+68))
	cj = *I(p.Add(a, v(u(b))+76))
	Fn9018(m, ci, cj&2147483647)
	a = m.M
	ae = ad
	goto j
s:
	E = a0
	goto t
C:
	if q == af {
		goto e
	}
	X = q - h
	if X != -1 {
		goto D
	}
	goto e
h:
	q = 0
	goto y
a:
	if f == 0 {
		goto h
	}
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if a5 == 58 {
		U = c
		H = d
		goto p
	}
	if u(d) < 4 {
		U = c
		H = d
		goto p
	}
	G = c
	R = d
aa:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	ap = a6 ^ 976894522
	aq = -2139062144
	if (16843008-ap|ap)&aq != aq {
		n = G
		o = R
		goto c
	}
	ar = G + 4
	T = R + -4
	if 3 < u(T) {
		G = ar
		R = T
		goto aa
	}
	U = ar
	H = T
p:
	if H == 0 {
		goto h
	}
	n = U
	o = H
	goto c
i:
	f = base.B2i32(F != ag)
	c = e
	d = F
	goto a
v:
	r = l + -3
	ah = 0
	ai = base.B2i32(r != ah)
	s = e + 1
	if s&3 == ah {
		f = ai
		c = s
		d = r
		goto a
	}
	if r == 0 {
		f = ai
		c = s
		d = r
		goto a
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if a2 == 58 {
		n = s
		o = r
		goto c
	}
	t = l + -4
	aj = 0
	ak = base.B2i32(t != aj)
	w = e + 2
	if w&3 == aj {
		f = ak
		c = w
		d = t
		goto a
	}
	if t == 0 {
		f = ak
		c = w
		d = t
		goto a
	}
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if a3 == 58 {
		n = w
		o = t
		goto c
	}
	x = l + -5
	al = 0
	am = base.B2i32(x != al)
	an = 3
	y = e + an
	if y&an == al {
		f = am
		c = y
		d = x
		goto a
	}
	if x == 0 {
		f = am
		c = y
		d = x
		goto a
	}
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if a4 == 58 {
		n = y
		o = x
		goto c
	}
	ao = l + -6
	f = base.B2i32(ao != 0)
	c = e + 4
	d = ao
	goto a
x:
	at = as + -1
	if at != 0 {
		K = K + 1
		as = at
		goto w
	}
	goto h
A:
	az = av - aw
	goto B
b:
	return 0
o:
	ad = 0
	goto Z
ab:
	aV = *I(p.Add(a, v(u(b))+36))
	if aV == 0 {
		goto ac
	}
	b4 = *I(p.Add(a, v(u(b))+40))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 8, 4)))
	b6 = m.T0[b5].(func(*base.Module, i) i)(m, aV)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto ad
	}
ac:
	b9 = i(*S(p.Add(a, v(u(b))+35)))
	if -1 < b9 {
		goto n
	}
	ca = *I(p.Add(a, v(u(b))+24))
	cb = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, ca, cb&2147483647)
	a = m.M
	goto n
d:
	b0 = i(m.ExcTag)
	cp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	b1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 79, 1))))
	if -1 < b1 {
		goto ae
	}
	b2 = *I(p.Add(a, v(u(b))+68))
	b3 = *I(p.Add(a, v(u(b))+76))
	Fn9018(m, b2, b3&2147483647)
	a = m.M
ae:
	{
		m.ExcTag = u(b0)
		m.ExcVals[0] = v(cp)
		m.ExcPending = 1
	}
	goto b
af:
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = bs
	goto o
E:
	if u(z) < u(g) {
		L = z
		goto k
	}
	bb = base.I32_rem_u_s(z, g)
	L = bb
	goto k
m:
	aK = *I(p.Add(a, u(A)))
	if aK != 0 {
		A = aK
		goto F
	}
	goto f
G:
	N = A + 8
	O = b + 68
	aF = 0
	be = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(N)), 11, 1))))
	if Z < aF {
		goto ag
	}
	aa = Z
ah:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(O)), 11, 1))))
	if ab < 0 {
		goto ai
	}
	aG = ab
aj:
	if aa != aG {
		aJ = aF
		goto ak
	}
	bg = *I(p.Add(a, u(N)))
	if Z < 0 {
		goto al
	}
	aH = N
am:
	bh = *I(p.Add(a, u(O)))
	if ab < 0 {
		goto an
	}
	aI = O
ao:
	bi = Fn9463(m, aH, aI, aa)
	a = m.M
	aJ = base.B2i32(bi == 0)
ak:
	if aJ != 0 {
		goto af
	}
	goto m
H:
	if u(C) < u(g) {
		Y = C
		goto l
	}
	bd = base.I32_rem_u_s(C, g)
	Y = bd
	goto l
ag:
	aa = be
	goto ah
ai:
	aG = bf
	goto aj
al:
	aH = bg
	goto am
an:
	aI = bh
	goto ao
M:
	bo = i(m.ExcTag)
	ck = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bp = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < bp {
		goto ap
	}
	bq = *I(p.Add(a, u(k)))
	br = *I(p.Add(a, v(u(k))+8))
	Fn9018(m, bq, br&2147483647)
	a = m.M
ap:
	{
		m.ExcTag = u(bo)
		m.ExcVals[0] = v(ck)
		m.ExcPending = 1
	}
	goto d
I:
	aL = bk
	goto J
K:
	aM = bm
	goto L
N:
	aP = bu
	goto O
g:
	bU = i(m.ExcTag)
	co = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4)))
	if aU == 0 {
		goto aq
	}
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 8, 4)))
	bX = m.T0[bW].(func(*base.Module, i) i)(m, aU)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto ar
	}
aq:
	{
		m.ExcTag = u(bU)
		m.ExcVals[0] = v(co)
		m.ExcPending = 1
	}
	goto d
S:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = Q
	bJ = i(*S(p.Add(a, v(u(b))+79)))
	if bJ < 0 {
		goto as
	}
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(b+76)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4))) = bK
	cm = *J(p.Add(a, v(u(b))+68))
	*J(p.Add(a, v(u(b))+24)) = cm
	aS = Q
at:
	*I(p.Add(a, v(u(b))+36)) = aS
	bP = *I(p.Add(a, v(u(b))+64))
	*I(p.Add(a, v(u(b))+40)) = bP
	*I(p.Add(a, v(u(b))+60)) = 0
	aT = b + 24
	Fn52458(m, b+48, l2, aT, aT)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto au
	}
	goto ab
T:
	aQ = bG
	goto U
V:
	aR = bE
	goto W
as:
	bL = *I(p.Add(a, v(u(b))+68))
	bM = *I(p.Add(a, v(u(b))+72))
	Fn7948(m, b+24, bL, bM)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto g
	}
	bO = *I(p.Add(a, v(u(b))+60))
	aS = bO
	goto at
au:
	bR = i(m.ExcTag)
	cn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bS = Fn52459(m, b+24)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto g
	}
	{
		m.ExcTag = u(bR)
		m.ExcVals[0] = v(cn)
		m.ExcPending = 1
	}
	goto g
ar:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn54745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, at, c, d, au, E, q, av, aw, ax, ay, az, F, G, g, e i
	var r, aA, s, aB, K, aC, L, aD, t, aE, N, w, O, aF, P, Q i
	var R, aG, x, S, aH, aI, aJ, l, aK, T, V, aL, y, W, aM, X i
	var aN, Y, Z, aO, aa, aP, ab, ac, aQ, ad, z, aR, aS, aT, aU, aV i
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, ae, af, a5, a6, a7, a8, a9 i
	var f, ba, ag, bb, ah, bc, bd, ai, be, bf, bg, bh, bi, bj, bk, bl i
	var bm, n, bn, aj, ak, bo, A, al, bp, am, bq, an, ao, br, bs, ap i
	var bt, bu, o, aq, bv, C, ar, bw i
	var as, bx, by j
	_, _, _, _, _, _ = aB, aS, aV, aY, a2, bi
	D = 0
	at = m.G0
	c = at - 4640
	m.G0 = c
	d = Fn59055(m, D, 1024, D)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	E = d + 16
	as = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = as
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = as
	q = d + 24
	av = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = av
	*I(p.Add(a, u(E))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = d
	aw = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q, i(0), 4)))))
	ax = aw + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, q, i(0), 4))), u(ax))
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 3932, 4))) = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 3956, 4))) = l1
	bx = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, v(u(c))+3936)) = bx
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, v(u(c))+3928)) = ay
	az = 0
	F = *I(p.Add(a, base.MemoryEA(m, 0, 14854016, 4)))
	if F == az {
		goto c
	}
	G = c + 3972
	g = F
	e = c
	r = 14854020
f:
	*I(p.Add(a, v(u(c))+3952)) = g
	Fn54699(m, c+3928, e, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18408164, 4)))
	aB = base.B2i32(g == s)
	if g == s {
		goto g
	}
	K = Fn54746(m, e, l1, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4636, 4))) = K
	L = 255
	Fn59046(m, K, d, 457196, 6, 512, 8, 1, -1, L, L)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
h:
	x = 0
	S = Fn58110(m, c+4636, x, x, l0, x)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if S != 10 {
		ad = S
		goto i
	}
	aI = *I(p.Add(a, v(u(c))+v(k[33])))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 36, 4)))
	l = Fn59045(m, e, 957101, aJ, 3, 1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4)))
	V = (T + 1) & 1023
	*I(p.Add(a, v(u(l))+40)) = V | T&-1024
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 60, 4)))
	y = aL + V*12
	W = y + -4
	aM = i(*H(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 2))))
	X = y + -2
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	Y = 16
	Z = (aM | aN<<(uint(Y)%32)) & 12578816
	*H(p.Add(a, u(W))) = h(Z)
	aO = i(u(Z|4194304) >> (uint(Y) % 32))
	*B(p.Add(a, u(X))) = b(aO)
	if g == s {
		goto j
	}
	aa = 457196
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(y+-8)), 0, 4))) = aa
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 4)))
	ab = 0
	ac = Fn58112(m, l, l0, ab, ab)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+232)) = aP
	if ac == 10 {
		goto l
	}
	ad = ac
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 4))) = ad
	*I(p.Add(a, v(u(c))+v(k[33]))) = 0
	z = Fn52838(m, c+3968, 2, 12290)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = 11150336
	aS = Fn9639(m, G, 1524029, 34)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto d
	}
	aU = Fn9478(m, e)
	a = m.M
	aV = Fn9639(m, G, e, aU)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto d
	}
	a2 = Fn59015(m, z)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
l:
	a4 = *I(p.Add(a, v(u(c))+v(k[33])))
	if a4 == 0 {
		goto m
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if ae == 0 {
		goto c
	}
	g = ae
	e = e + 654
	r = r + 4
	goto f
a:
	return 0
b:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	Fn59059(m, d)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if aq == 0 {
		goto n
	}
	C = aq
o:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	Fn59057(m, d, C)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if ar != 0 {
		C = ar
		goto o
	}
n:
	m.G0 = c + 4640
	return o
c:
	af = Fn57816(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = 0
	a7 = *I(p.Add(a, base.MemoryEA(m, 0, 18408164, 4)))
	*I(p.Add(a, v(u(c))+3952)) = a7
	Fn54699(m, c+3928, c+3968, a6)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn57829(m, af, 1, 414543, c+3968)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	f = Fn58867(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ag = Fn54700(m, c+3928, af, 9236556)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ah = Fn54701(m, f, ag)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Fn57887(m, ag)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	ai = 10
	if ah == ai {
		goto p
	}
	Fn58913(m, f, 1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Fn58777(m, f, 0)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4636, 4))) = f
	Fn58874(m, f)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Fn58876(m, c+4636)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	o = ah
	goto b
m:
	o = 11
	goto b
q:
	Fn58989(m, 863113, 514785, 135)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn58989(m, 863113, 514785, 135)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	t = Fn54746(m, e, l1, 2)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4636, 4))) = t
	N = *I(p.Add(a, k[34]))
	if 32768 <= u(N) {
		goto q
	}
	w = 1
	O = 255
	Fn59046(m, t, d, 30181, w, N<<16|w, 50, w, -1, O, O)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	P = *I(p.Add(a, k[34]))
	if 32768 <= u(P) {
		goto r
	}
	Q = 1
	R = 255
	Fn59046(m, t, d, 372189, Q, P<<16|257, 200, Q, -1, R, R)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto h
j:
	aa = 30181
	goto k
d:
	aX = i(m.ExcTag)
	by = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aY = Fn59015(m, z)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	{
		m.ExcTag = u(aX)
		m.ExcVals[0] = v(by)
		m.ExcPending = 1
	}
	goto a
p:
	bi = Fn54703(m, f)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4636, 4))) = f
	Fn58874(m, f)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	Fn58876(m, c+4636)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if l3 != 0 {
		o = ai
		goto b
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	n = Fn59045(m, l2, 762230, bm, 2, 1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	ak = (aj + 1) & 1023
	*I(p.Add(a, v(u(n))+40)) = ak | aj&-1024
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 60, 4)))
	A = bo + ak*12
	al = A + -4
	bp = i(*H(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 2))))
	am = A + -2
	bq = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 1))))
	an = 16
	ao = (bp | bq<<(uint(an)%32)) & 12578816
	*H(p.Add(a, u(al))) = h(ao)
	br = i(u(ao|4194304) >> (uint(an) % 32))
	*B(p.Add(a, u(am))) = b(br)
	*I(p.Add(a, base.MemoryEA(m, v(u(A+-8)), 0, 4))) = 967292
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 4)))
	ap = 0
	bt = Fn58112(m, n, l0, ap, ap)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+232)) = bs
	o = bt
	goto b
}
func Fn54908(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, b, c, H, J, K, L, N, O, P, Q, R, T, U, y, V i
	var d, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, e, ah, f, ai i
	var aj, ak, al, am, an, ao, ap, aq, g, ar, as, at, au, av, aw, ax i
	var ay, az, h, aA, aB, aC, aD, aE, aF, aG, aH, k, aI, aJ, aK, aL i
	var aM, aN, aO, aP, z, s, r, t, w, A, B, aQ, C, x, aR, l i
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, D, a2, a3, n, a4, a5 i
	var a6, a7, a8, a9, ba, bb, bc, bd, be, bf, E, bg, o, bh, bi, bj i
	var bk, bl, bm, q, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by i
	var F i
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, bI j
	_, _, _, _, _, _, _ = ak, at, aB, aJ, aT, bi, bo
	G = m.G0
	b = G - 16
	m.G0 = b
	c = Fn11138(m, b+4, 11157328)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 88, 4)))
	m.T0[K].(func(*base.Module, i, i))(m, l1, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto f
	}
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < Q {
		goto g
	}
	R = *I(p.Add(a, u(c)))
	Fn9058(m, R)
	a = m.M
g:
	T = *I(p.Add(a, u(l1)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T+-48)), 0, 4)))
	y = l1 + U
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	d = Fn11138(m, b+4, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 24, 4)))
	m.T0[Y].(func(*base.Module, i, i))(m, y, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto h
	}
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < ad {
		goto i
	}
	ae = *I(p.Add(a, u(d)))
	Fn9058(m, ae)
	a = m.M
i:
	af = *I(p.Add(a, u(l1)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 76, 4)))
	e = m.T0[ag].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	f = Fn11138(m, b+4, 459957)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	aj = *I(p.Add(a, u(l2)))
	ak = Fn46345(m, e, f, aj)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto j
	}
	ap = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < ap {
		goto k
	}
	aq = *I(p.Add(a, u(f)))
	Fn9058(m, aq)
	a = m.M
k:
	g = Fn11138(m, b+4, 140802)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	at = Fn46345(m, e, g, as)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto l
	}
	ay = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < ay {
		goto m
	}
	az = *I(p.Add(a, u(g)))
	Fn9058(m, az)
	a = m.M
m:
	h = Fn11138(m, b+4, 283266)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = Fn46345(m, e, h, 80413)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto n
	}
	aG = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < aG {
		goto o
	}
	aH = *I(p.Add(a, u(h)))
	Fn9058(m, aH)
	a = m.M
o:
	k = Fn11138(m, b+4, 283403)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = Fn46345(m, e, k, 1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto p
	}
	aO = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aO {
		goto q
	}
	aP = *I(p.Add(a, u(k)))
	Fn9058(m, aP)
	a = m.M
q:
	z = *I(p.Add(a, u(l2)))
	if u(z+50800016) < 50800000 {
		goto r
	}
	s = 0
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	if r == s {
		x = s
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	w = *I(p.Add(a, u(r)))
	if t != w {
		goto s
	}
	C = 0
t:
	if C == 0 {
		x = s
		goto d
	}
r:
	x = 3
d:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(x<<2)), 11157344, 4)))
	l = Fn11138(m, b+4, 375309)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = Fn27220(m, e, l, aR)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto u
	}
	aY = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aY {
		goto v
	}
	aZ = *I(p.Add(a, u(l)))
	Fn9058(m, aZ)
	a = m.M
v:
	a0 = *I(p.Add(a, u(l1)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 100, 4)))
	D = m.T0[a1].(func(*base.Module, i) i)(m, l1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto e
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	n = Fn11138(m, b+4, a3)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto e
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 20, 4)))
	m.T0[a6].(func(*base.Module, i, i))(m, D, n)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto w
	}
	bb = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < bb {
		goto x
	}
	bc = *I(p.Add(a, u(n)))
	Fn9058(m, bc)
	a = m.M
x:
	bd = *I(p.Add(a, v(u(l2))+8))
	be = *I(p.Add(a, u(l1)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 64, 4)))
	E = m.T0[bf].(func(*base.Module, i) i)(m, l1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bd&8192 != 0 {
		goto y
	}
	o = Fn11138(m, b+4, 263085)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = Fn27220(m, E, o, 862720)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto z
	}
	bv = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < bv {
		goto b
	}
	bw = *I(p.Add(a, u(o)))
	Fn9058(m, bw)
	a = m.M
b:
	bx = Fn46987(m, l0, l1)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	m.G0 = b + 16
	if bx != 0 {
		goto A
	}
	F = 0
B:
	return F
f:
	N = i(m.ExcTag)
	bz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < O {
		goto C
	}
	P = *I(p.Add(a, u(c)))
	Fn9058(m, P)
	a = m.M
C:
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(bz)
		m.ExcPending = 1
	}
a:
	return 0
h:
	aa = i(m.ExcTag)
	bA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < ab {
		goto D
	}
	ac = *I(p.Add(a, u(d)))
	Fn9058(m, ac)
	a = m.M
D:
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(bA)
		m.ExcPending = 1
	}
	goto a
j:
	am = i(m.ExcTag)
	bB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < an {
		goto E
	}
	ao = *I(p.Add(a, u(f)))
	Fn9058(m, ao)
	a = m.M
E:
	{
		m.ExcTag = u(am)
		m.ExcVals[0] = v(bB)
		m.ExcPending = 1
	}
	goto a
c:
	goto a
l:
	av = i(m.ExcTag)
	bC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aw = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aw {
		goto F
	}
	ax = *I(p.Add(a, u(g)))
	Fn9058(m, ax)
	a = m.M
F:
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(bC)
		m.ExcPending = 1
	}
	goto a
n:
	aD = i(m.ExcTag)
	bD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aE = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < aE {
		goto G
	}
	aF = *I(p.Add(a, u(h)))
	Fn9058(m, aF)
	a = m.M
G:
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(bD)
		m.ExcPending = 1
	}
	goto a
p:
	aL = i(m.ExcTag)
	bE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aM {
		goto H
	}
	aN = *I(p.Add(a, u(k)))
	Fn9058(m, aN)
	a = m.M
H:
	{
		m.ExcTag = u(aL)
		m.ExcVals[0] = v(bE)
		m.ExcPending = 1
	}
	goto a
s:
	A = Fn9494(m, w, z, (t-w)>>2)
	a = m.M
	if A != 0 {
		goto I
	}
	B = t
J:
	aQ = *I(p.Add(a, v(u(r))+4))
	C = base.B2i32(B != aQ)
	goto t
I:
	B = A
	goto J
u:
	aV = i(m.ExcTag)
	bF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aW = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aW {
		goto K
	}
	aX = *I(p.Add(a, u(l)))
	Fn9058(m, aX)
	a = m.M
K:
	{
		m.ExcTag = u(aV)
		m.ExcVals[0] = v(bF)
		m.ExcPending = 1
	}
	goto a
w:
	a8 = i(m.ExcTag)
	bG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < a9 {
		goto L
	}
	ba = *I(p.Add(a, u(n)))
	Fn9058(m, ba)
	a = m.M
L:
	{
		m.ExcTag = u(a8)
		m.ExcVals[0] = v(bG)
		m.ExcPending = 1
	}
	goto a
e:
	goto a
y:
	q = Fn11138(m, b+4, 263085)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = Fn27220(m, E, q, 758812)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto M
	}
	bt = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < bt {
		goto b
	}
	bu = *I(p.Add(a, u(q)))
	Fn9058(m, bu)
	a = m.M
	goto b
z:
	bk = i(m.ExcTag)
	bH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bl = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < bl {
		goto N
	}
	bm = *I(p.Add(a, u(o)))
	Fn9058(m, bm)
	a = m.M
N:
	{
		m.ExcTag = u(bk)
		m.ExcVals[0] = v(bH)
		m.ExcPending = 1
	}
	goto a
M:
	bq = i(m.ExcTag)
	bI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	br = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < br {
		goto O
	}
	bs = *I(p.Add(a, u(q)))
	Fn9058(m, bs)
	a = m.M
O:
	{
		m.ExcTag = u(bq)
		m.ExcVals[0] = v(bI)
		m.ExcPending = 1
	}
	goto a
A:
	F = 168
	goto B
}
func Fn55617(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var A, C, h, D, c, E, F, G, H, K, L, N, O, P, Q, R i
	var T, o, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, f, ag i
	var l, ah, ai, aj, d, ak, q, al, am, an, r, ao, ap, aq, e, ar i
	var s, as, at, au, t, av, aw, ax, ay, w, az, aA, aB, aC, x, aD i
	var aE, aF, g, aG, aH, aI, y, aJ, aK, aL, aM, aN, aO, aP, aQ, aR i
	var aS, aT, n, aU, aV, aW, aX, aY, aZ, a0, a1 i
	var z, a2, a3, a4, a5 j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = E, G, K, N, P, R, U, W, Y, aa, ac, ae, aL, aU
	A = l3
	C = l4
	h = 0
	D = m.G0
	c = D - 80
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = l1
	*B(p.Add(a, v(u(c))+71)) = b(A)
	*B(p.Add(a, v(u(c))+70)) = b(C)
	*I(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 4))) = h
	z = 0
	*J(p.Add(a, v(u(c))+56)) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 4))) = h
	*J(p.Add(a, v(u(c))+40)) = z
	switch l1 + -1 {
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
	default:
	}
	if l1 != 0 {
		f = h
		goto c
	}
m:
	f = 266161
c:
	*I(p.Add(a, v(u(c))+36)) = 0
	ag = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ag+384)), 0, 4)))
	if l == 0 {
		goto n
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4320, 4)))
	*I(p.Add(a, v(u(l))+v(k[35]))) = f
	*I(p.Add(a, v(u(c))+36)) = ah
n:
	ai = 0
	*B(p.Add(a, v(u(c))+35)) = b(ai)
	aj = *I(p.Add(a, v(u(c))+76))
	if aj != 2 {
		goto o
	}
	*I(p.Add(a, v(u(c))+28)) = 11164096
	*I(p.Add(a, v(u(c))+24)) = 23471
	d = Fn9012(m, 24)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = c + 70
	*I(p.Add(a, v(u(d))+16)) = c + 56
	*I(p.Add(a, v(u(d))+12)) = c + 71
	*I(p.Add(a, v(u(d))+8)) = c + 72
	*I(p.Add(a, u(d))) = c + 76
	*I(p.Add(a, v(u(c))+16)) = d
	q = Fn55003(m, 100, 7200, 300, c+16, l0+20, c+35)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto p
	}
	aC = *I(p.Add(a, v(u(c))+28))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 4, 4)))
	if x == 0 {
		g = q
		goto d
	}
	aD = *I(p.Add(a, v(u(c))+16))
	m.T0[x].(func(*base.Module, i))(m, aD)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto q
	}
	g = q
d:
	if g != 0 {
		n = g
		goto e
	}
	aG = i(*B(p.Add(a, v(u(c))+35)))
	if aG&1 == 0 {
		n = g
		goto e
	}
	aH = *I(p.Add(a, v(u(c))+40))
	aI = i(*S(p.Add(a, v(u(c))+51)))
	if aI < 0 {
		goto r
	}
	y = c + 40
s:
	*I(p.Add(a, u(c))) = y
	Fn52178(m, 1815, 0, c)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	n = 1815
e:
	aU = Fn55507(m, c+36)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto t
	}
	aW = i(*S(p.Add(a, v(u(c))+51)))
	if -1 < aW {
		goto u
	}
	aX = *I(p.Add(a, v(u(c))+40))
	aY = *I(p.Add(a, v(u(c))+48))
	Fn9018(m, aX, aY&2147483647)
	a = m.M
u:
	aZ = i(*S(p.Add(a, v(u(c))+67)))
	if -1 < aZ {
		goto v
	}
	a0 = *I(p.Add(a, v(u(c))+56))
	a1 = *I(p.Add(a, v(u(c))+64))
	Fn9018(m, a0, a1&2147483647)
	a = m.M
v:
	m.G0 = c + 80
	return n
a:
	aN = i(m.ExcTag)
	a5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aO = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 51, 1))))
	if -1 < aO {
		goto w
	}
	aP = *I(p.Add(a, v(u(c))+40))
	aQ = *I(p.Add(a, v(u(c))+48))
	Fn9018(m, aP, aQ&2147483647)
	a = m.M
w:
	aR = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 67, 1))))
	if -1 < aR {
		goto x
	}
	aS = *I(p.Add(a, v(u(c))+56))
	aT = *I(p.Add(a, v(u(c))+64))
	Fn9018(m, aS, aT&2147483647)
	a = m.M
x:
	{
		m.ExcTag = u(aN)
		m.ExcVals[0] = v(a5)
		m.ExcPending = 1
	}
t:
	return 0
l:
	ac = Fn7950(m, c+56, 276138, 36)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn7950(m, c+40, 58083, 43)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	f = 276053
	goto c
f:
	f = 151723
	goto c
k:
	Y = Fn7950(m, c+56, 411528, 49)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = Fn7950(m, c+40, 58522, 44)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto f
j:
	o = 56
	U = Fn7950(m, c+o, 87875, o)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn7950(m, c+40, 58315, 60)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto f
i:
	P = Fn7950(m, c+56, 276084, 53)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn7950(m, c+40, 58022, 60)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = 266082
	goto c
h:
	K = Fn7950(m, c+56, 333305, 41)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn7950(m, c+40, 58657, 38)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	f = 375281
	goto c
g:
	E = Fn7950(m, c+56, 266122, 38)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn7950(m, c+40, 57930, 45)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto m
b:
	aK = i(m.ExcTag)
	a4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aL = Fn55507(m, c+36)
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
o:
	*I(p.Add(a, v(u(c))+28)) = 11164096
	*I(p.Add(a, v(u(c))+24)) = 23471
	e = Fn9012(m, 24)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4))) = c + 70
	*I(p.Add(a, v(u(e))+16)) = c + 56
	*I(p.Add(a, v(u(e))+12)) = c + 71
	*I(p.Add(a, v(u(e))+8)) = c + 72
	*I(p.Add(a, u(e))) = c + 76
	*I(p.Add(a, v(u(c))+16)) = e
	s = Fn55003(m, 100, 1800, 5, c+16, l0+20, c+35)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto y
	}
	ay = *I(p.Add(a, v(u(c))+28))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 4, 4)))
	if w == 0 {
		g = s
		goto d
	}
	az = *I(p.Add(a, v(u(c))+16))
	m.T0[w].(func(*base.Module, i))(m, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto z
	}
	g = s
	goto d
p:
	am = i(m.ExcTag)
	a2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	an = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 4, 4)))
	if r == 0 {
		goto A
	}
	ao = *I(p.Add(a, v(u(c))+16))
	m.T0[r].(func(*base.Module, i))(m, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto B
	}
A:
	{
		m.ExcTag = u(am)
		m.ExcVals[0] = v(a2)
		m.ExcPending = 1
	}
	goto b
B:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	at = i(m.ExcTag)
	a3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	au = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 4, 4)))
	if t == 0 {
		goto C
	}
	av = *I(p.Add(a, v(u(c))+16))
	m.T0[t].(func(*base.Module, i))(m, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto D
	}
C:
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(a3)
		m.ExcPending = 1
	}
	goto b
D:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	y = aH
	goto s
}
func Fn55657(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, ak, c, al, am, an, ao, ap, aq, ar, h, L, l, y, z, N i
	var O, as, P, at, A, C, au, e, av, aw, D, ax, ay, az, aA, aB i
	var aC, aD, aE, aF, aG, aH, aI, Q, aJ, aK, R, aL, aM, aN, aO, aP i
	var aQ, aR, E, f, aS, T, aT, n, F, G, V, W, aU, aV, aW, aX i
	var g, X, aY, Y, aZ, Z, aa, ab, a0, H, d, a1, a2, o, a3, ac i
	var a4, ad, a5, a6, a7, a8, a9, q, ba, ae, bb, af, bc, bd, be, bf i
	var bg, bh, bi, r, bj, ag, bk, ah, bl, bm, bn, bo, bp, bq, br, bs i
	var bt, s, bu, bv, t, bw, ai, bx, aj, by, bz, bA, bB, bC, bD, bE i
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU i
	var bV, bW, w, bX, bY, bZ, x i
	var b0, b1, b2, b3, b4, b5 j
	_, _, _, _, _, _, _, _, _, _, _, _, _ = aV, a3, a5, a7, ba, bc, be, bj, bl, bw, by, bB, bP
	K = 0
	ak = m.G0
	c = ak - 224
	m.G0 = c
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	am = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(0), 4)))))
	if u(am+-5) < 2 {
		x = K
		goto d
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if an != 2 {
		x = K
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 208, 8))) = 0
	Fn55634(m, l1, c+208)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 176, 4)))
	aq = *I(p.Add(a, u(l0)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	if u(h+50800016) < 50800000 {
		A = h
		C = 1
		goto e
	}
	L = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	if l == L {
		A = h
		C = L
		goto e
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	z = *I(p.Add(a, u(l)))
	if y != z {
		goto i
	}
	P = 0
j:
	at = *I(p.Add(a, v(u(l1))+56))
	A = at
	C = P
e:
	*I(p.Add(a, v(u(c))+192)) = 0
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 4)))
	e = Fn9646(m, c+16, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto c
	}
	aw = *I(p.Add(a, v(u(l1))+60))
	D = Fn55651(m, ar, base.B2i32(ap == 0), C, base.B2i32(A == -16), aw, e, c+192)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto k
	}
	if D != 0 {
		goto l
	}
	aC = *I(p.Add(a, v(u(c))+192))
	*I(p.Add(a, v(u(l1))+4)) = aC
l:
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aD {
		goto m
	}
	aE = *I(p.Add(a, u(e)))
	aF = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, aE, aF&2147483647)
	a = m.M
m:
	if D != 0 {
		w = D
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+192)) = 0
	Fn55634(m, l1, c+192)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	aH = *I(p.Add(a, v(u(c))+208))
	aI = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 219, 1))))
	if aI < 0 {
		goto n
	}
	Q = c + 208
o:
	aJ = *I(p.Add(a, v(u(c))+192))
	aK = i(*S(p.Add(a, v(u(c))+203)))
	if aK < 0 {
		goto p
	}
	R = c + 192
q:
	aL = Fn57603(m, Q, R)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	if aL != 0 {
		H = 0
		goto r
	}
	aN = i(*S(p.Add(a, v(u(c))+203)))
	aO = *I(p.Add(a, v(u(c))+192))
	aP = i(*S(p.Add(a, v(u(c))+219)))
	aQ = *I(p.Add(a, v(u(c))+208))
	aR = m.G4
	E = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	f = c + 16
	aS = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(aS)
	T = E + -120
	if 89 < u(T) {
		goto s
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(T<<2)), 11141184, 4)))
	n = f
	F = aT
	G = 127
t:
	if G == 0 {
		goto u
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(V)
	W = 1
	if V != 0 {
		n = n + W
		F = F + W
		G = G + -1
		goto t
	}
g:
	aW = i(*B(p.Add(a, u(f))))
	if aW == 0 {
		goto v
	}
	aX = Fn9471(m, f, 276951)
	a = m.M
	if aX != 0 {
		goto h
	}
v:
	g = 0
w:
	X = f + g
	if 127 == g {
		goto x
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[36]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))) = b(aY)
	Y = g + 1
	if Y != 14 {
		g = Y
		goto w
	}
h:
	*I(p.Add(a, v(u(c))+12)) = f
	*I(p.Add(a, v(u(c))+8)) = E
	if aN < 0 {
		goto y
	}
	Z = c + 192
z:
	*I(p.Add(a, v(u(c))+4)) = Z
	if aP < 0 {
		goto A
	}
	aa = c + 208
B:
	*I(p.Add(a, u(c))) = aa
	ab = 1025
	Fn52178(m, ab, 0, c)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	H = ab
r:
	d = Fn9646(m, c+180, 1549634)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	a2 = *I(p.Add(a, v(u(c))+208))
	o = i(*S(p.Add(a, v(u(c))+219)))
	a3 = base.B2i32(o < 0)
	if o < 0 {
		goto C
	}
	ac = c + 208
D:
	a4 = *I(p.Add(a, v(u(c))+212))
	if o < 0 {
		goto E
	}
	ad = o
F:
	a5 = Fn7953(m, d, ac, ad)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = Fn7953(m, d, 1516141, 4)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *I(p.Add(a, v(u(c))+192))
	q = i(*S(p.Add(a, v(u(c))+203)))
	ba = base.B2i32(q < 0)
	if q < 0 {
		goto G
	}
	ae = c + 192
H:
	bb = *I(p.Add(a, v(u(c))+196))
	if q < 0 {
		goto I
	}
	af = q
J:
	bc = Fn7953(m, d, ae, af)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = Fn7953(m, d, 1548150, 11)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *I(p.Add(a, v(u(l1))+56))
	Fn7985(m, c+16, bg)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *I(p.Add(a, v(u(c))+16))
	r = i(*S(p.Add(a, v(u(c))+27)))
	bj = base.B2i32(r < 0)
	if r < 0 {
		goto K
	}
	ag = c + 16
L:
	bk = *I(p.Add(a, v(u(c))+20))
	if r < 0 {
		goto M
	}
	ah = r
N:
	bl = Fn7953(m, d, ag, ah)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto O
	}
	br = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < br {
		goto P
	}
	bs = *I(p.Add(a, v(u(c))+16))
	bt = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, bs, bt&2147483647)
	a = m.M
P:
	s = Fn52838(m, c+16, 3, 13793)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = 11150376
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	bw = base.B2i32(t < 0)
	if t < 0 {
		goto Q
	}
	ai = d
R:
	bx = *I(p.Add(a, v(u(d))+4))
	if t < 0 {
		goto S
	}
	aj = t
T:
	by = Fn9639(m, s+4, ai, aj)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto U
	}
	bP = Fn59015(m, s)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto V
	}
	bR = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < bR {
		goto W
	}
	bS = *I(p.Add(a, u(d)))
	bT = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, bS, bT&2147483647)
	a = m.M
W:
	bU = i(*S(p.Add(a, v(u(c))+203)))
	if -1 < bU {
		w = H
		goto f
	}
	bV = *I(p.Add(a, v(u(c))+192))
	bW = *I(p.Add(a, v(u(c))+200))
	Fn9018(m, bV, bW&2147483647)
	a = m.M
	w = H
f:
	bX = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 219, 1))))
	if -1 < bX {
		x = w
		goto d
	}
	bY = *I(p.Add(a, v(u(c))+208))
	bZ = *I(p.Add(a, v(u(c))+216))
	Fn9018(m, bY, bZ&2147483647)
	a = m.M
	x = w
d:
	m.G0 = c + 224
	return x
c:
	bL = i(m.ExcTag)
	b5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bM = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 219, 1))))
	if -1 < bM {
		goto X
	}
	bN = *I(p.Add(a, v(u(c))+208))
	bO = *I(p.Add(a, v(u(c))+216))
	Fn9018(m, bN, bO&2147483647)
	a = m.M
X:
	{
		m.ExcTag = u(bL)
		m.ExcVals[0] = v(b5)
		m.ExcPending = 1
	}
V:
	return 0
i:
	N = Fn9494(m, z, h, (y-z)>>2)
	a = m.M
	if N != 0 {
		goto Y
	}
	O = y
Z:
	as = *I(p.Add(a, v(u(l))+4))
	P = base.B2i32(O != as)
	goto j
Y:
	O = N
	goto Z
k:
	ay = i(m.ExcTag)
	b0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < az {
		goto aa
	}
	aA = *I(p.Add(a, u(e)))
	aB = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, aA, aB&2147483647)
	a = m.M
aa:
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(b0)
		m.ExcPending = 1
	}
	goto c
b:
	bH = i(m.ExcTag)
	b4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bI = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 203, 1))))
	if -1 < bI {
		goto ab
	}
	bJ = *I(p.Add(a, v(u(c))+192))
	bK = *I(p.Add(a, v(u(c))+200))
	Fn9018(m, bJ, bK&2147483647)
	a = m.M
ab:
	{
		m.ExcTag = u(bH)
		m.ExcVals[0] = v(b4)
		m.ExcPending = 1
	}
	goto c
n:
	Q = aH
	goto o
p:
	R = aJ
	goto q
s:
	aV = Fn9475(m, E, f, 128)
	a = m.M
	goto g
u:
	aU = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(aU)
	goto g
x:
	aZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))) = b(aZ)
	goto h
y:
	Z = aO
	goto z
A:
	aa = aQ
	goto B
a:
	bD = i(m.ExcTag)
	b3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bE = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < bE {
		goto ac
	}
	bF = *I(p.Add(a, u(d)))
	bG = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, bF, bG&2147483647)
	a = m.M
ac:
	{
		m.ExcTag = u(bD)
		m.ExcVals[0] = v(b3)
		m.ExcPending = 1
	}
	goto b
C:
	ac = a2
	goto D
E:
	ad = a4
	goto F
G:
	ae = a9
	goto H
I:
	af = bb
	goto J
O:
	bn = i(m.ExcTag)
	b1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bo = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < bo {
		goto ad
	}
	bp = *I(p.Add(a, v(u(c))+16))
	bq = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, bp, bq&2147483647)
	a = m.M
ad:
	{
		m.ExcTag = u(bn)
		m.ExcVals[0] = v(b1)
		m.ExcPending = 1
	}
	goto a
K:
	ag = bi
	goto L
M:
	ah = bk
	goto N
U:
	bA = i(m.ExcTag)
	b2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bB = Fn59015(m, s)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	{
		m.ExcTag = u(bA)
		m.ExcVals[0] = v(b2)
		m.ExcPending = 1
	}
	goto a
Q:
	ai = bv
	goto R
S:
	aj = bx
	goto T
}
func Fn55772(m *base.Module, l0 int32) int32 {
	a := m.M
	var aJ, aK, ac, ad, g, f, aL, aM, aN, aO, aP, h, ae, aQ, n, af i
	var ag, aR, aS, ah, ai, aj, k, ak, o, al, c, aT, am, q, aU, aV i
	var aW, r, an, s, aX, aY, t, w, d, ao, aZ, a0, a1, x, a2, ap i
	var e, a3, a4, y, aq, z, a5, a6, A, C, b, a7, ar, a8, a9, ba i
	var bb, bc, bd, be, bf, as, D, at, au, av, E, bg, bh, F, G, aw i
	var bi, l, ax, bj, ay, bk, bl, bm, bn, az, bo, aA, K, bp, bq, br i
	var bs, L, aB, bt, N, O, bu, bv, P, Q, aC, R, aD, bw, S, T i
	var bx, by, V, W, aE, X, aF, bz, Y, Z, bA, bB, aa, ab, aG, aH i
	var aI, bC, bD, bE, bF, bG, bH, bI, bJ j
	_ = bq
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	aK = Fn9478(m, aJ)
	a = m.M
	ac = aK + 417
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	if ad == 0 {
		o = ac
		goto j
	}
	g = ac
	f = ad
k:
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 33, 1))))
	if aL&28 != 0 {
		k = g
		goto b
	}
	aM = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 46, 2))))
	if aM&288 != 0 {
		k = g
		goto b
	}
	aN = *I(p.Add(a, v(u(f))+12))
	aO = Fn9478(m, aN)
	a = m.M
	aP = *I(p.Add(a, v(u(f))+36))
	h = i(u(aP)>>13) & 1023
	ae = g + aO + h*12 + 553
	if h == 0 {
		aj = ae
		goto l
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 60, 4)))
	n = aQ + 4
	af = ae
	ag = h
m:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aS = Fn9478(m, aR)
	a = m.M
	ah = af + aS + 1
	ai = ag + -1
	if ai != 0 {
		n = n + 12
		af = ah
		ag = ai
		goto m
	}
	aj = ah
l:
	k = aj + h*24
b:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 348, 4)))
	if ak != 0 {
		g = k
		f = ak
		goto k
	}
	o = k
j:
	if o != 0 {
		goto n
	}
	al = 64
o:
	c = Fn59055(m, 0, al, 0)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if c == 0 {
		goto p
	}
	am = c + 16
	aI = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8))) = aI
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = aI
	q = c + 24
	aU = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = aU
	*I(p.Add(a, u(am))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = c
	aV = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q, i(0), 4)))))
	aW = aV + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, q, i(0), 4))), u(aW))
p:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 40, 4)))
	bC = j(*U(p.Add(a, v(u(r))+28)))
	if v(base.I64_extend_i32_u(an)+416) <= v(bC) {
		t = r
		w = an
		goto c
	}
	s = Fn59052(m, c, 416)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if s != 0 {
		goto q
	}
	d = 0
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = c
	bD = *J(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, v(u(d))+8)) = bD
	ao = *I(p.Add(a, v(u(l0))+20))
	aZ = Fn9478(m, ao)
	a = m.M
	a0 = Fn59051(m, c, ao, aZ+1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	x = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 208, 4))) = x
	*I(p.Add(a, v(u(d))+20)) = a0
	a2 = 2
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(204), 4))), u(a2))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+108)), 0, 4))) = x
	*J(p.Add(a, v(u(d))+100)) = 0
	ap = *I(p.Add(a, v(u(l0))+100))
	if ap == x {
		goto s
	}
	e = ap
t:
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 33, 1))))
	if a3&28 != 0 {
		goto d
	}
	a4 = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 46, 2))))
	if a4&288 != 0 {
		goto d
	}
	y = *I(p.Add(a, v(u(c))+20))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 40, 4)))
	bE = j(*U(p.Add(a, v(u(y))+28)))
	if v(base.I64_extend_i32_u(aq)+552) <= v(bE) {
		A = y
		C = aq
		goto e
	}
	z = Fn59052(m, c, 552)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if z != 0 {
		goto u
	}
	b = 0
v:
	bF = *J(p.Add(a, u(e)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = bF
	a7 = *I(p.Add(a, v(u(e))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = a7
	ar = *I(p.Add(a, v(u(e))+12))
	a8 = Fn9478(m, ar)
	a = m.M
	a9 = Fn59051(m, c, ar, a8+1)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+20)) = d
	*I(p.Add(a, v(u(b))+12)) = a9
	bb = *I(p.Add(a, v(u(d))+20))
	*I(p.Add(a, v(u(b))+16)) = bb
	bc = *I(p.Add(a, v(u(e))+32))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	*I(p.Add(a, v(u(b))+44)) = bd & -31457281
	be = *I(p.Add(a, v(u(b))+32))
	*I(p.Add(a, v(u(b))+32)) = be&-65473 | bc&65472
	bf = *I(p.Add(a, v(u(b))+36))
	as = *I(p.Add(a, v(u(e))+36))
	*I(p.Add(a, v(u(b))+36)) = bf&-8380417 | as&8380416
	D = *I(p.Add(a, v(u(c))+20))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 40, 4)))
	au = i(u(as)>>13) & 1023 * 12
	av = (au + 7) & 32760
	bG = j(*U(p.Add(a, v(u(D))+28)))
	if v(base.I64_extend_i32_u(at)+base.I64_extend_i32_u(av)) <= v(bG) {
		F = D
		G = at
		goto f
	}
	E = Fn59052(m, c, au)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if E != 0 {
		goto w
	}
	aw = 0
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = aw
	bi = i(*H(p.Add(a, v(u(b))+37)))
	if bi&32736 == 0 {
		goto y
	}
	l = 4
	ax = 0
z:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 60, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(bj+l)), 0, 4)))
	bk = Fn9478(m, ay)
	a = m.M
	bl = Fn59051(m, c, ay, bk+1)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *I(p.Add(a, v(u(b))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(bn+l)), 0, 4))) = bl
	az = ax + 1
	bo = *I(p.Add(a, v(u(b))+36))
	if u(az) < u(i(u(bo)>>13)&1023) {
		l = l + 12
		ax = az
		goto z
	}
y:
	aA = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 348, 4))) = aA
	K = *I(p.Add(a, v(u(d))+104))
	*I(p.Add(a, v(u(b))+344)) = K
	if K == aA {
		goto A
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 348, 4))) = b
A:
	*I(p.Add(a, v(u(d))+104)) = b
	bp = *I(p.Add(a, v(u(d))+100))
	if bp != 0 {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d+100)), 0, 4))) = b
B:
	bq = 108
	br = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(108), 4)))))
	bs = br + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(108), 4))), u(bs))
	L = *I(p.Add(a, v(u(c))+20))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 40, 4)))
	bt = *I(p.Add(a, v(u(b))+36))
	N = i(u(bt)>>10) & 8184
	bH = j(*U(p.Add(a, v(u(L))+28)))
	if v(base.I64_extend_i32_u(aB)+base.I64_extend_i32_u(N)) <= v(bH) {
		P = L
		Q = aB
		goto g
	}
	O = Fn59052(m, c, N)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if O != 0 {
		goto C
	}
	aC = 0
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 360, 4))) = aC
	R = *I(p.Add(a, v(u(c))+20))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 40, 4)))
	bw = *I(p.Add(a, v(u(b))+36))
	S = i(u(bw)>>10) & 8184
	bI = j(*U(p.Add(a, v(u(R))+28)))
	if v(base.I64_extend_i32_u(aD)+base.I64_extend_i32_u(S)) <= v(bI) {
		V = R
		W = aD
		goto h
	}
	T = Fn59052(m, c, S)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if T != 0 {
		goto E
	}
	aE = 0
F:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 364, 4))) = aE
	X = *I(p.Add(a, v(u(c))+20))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 40, 4)))
	bz = *I(p.Add(a, v(u(b))+36))
	Y = i(u(bz)>>10) & 8184
	bJ = j(*U(p.Add(a, v(u(X))+28)))
	if v(base.I64_extend_i32_u(aF)+base.I64_extend_i32_u(Y)) <= v(bJ) {
		aa = X
		ab = aF
		goto i
	}
	Z = Fn59052(m, c, Y)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if Z != 0 {
		goto G
	}
	aG = 0
H:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 368, 4))) = aG
d:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 348, 4)))
	if aH != 0 {
		e = aH
		goto t
	}
s:
	return d
n:
	al = o
	goto o
a:
	return 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4))) = w + 416
	d = t + w
	goto r
q:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 4)))
	t = s
	w = aY
	goto c
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 40, 4))) = C + 552
	b = A + C
	goto v
u:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 40, 4)))
	A = z
	C = a6
	goto e
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 40, 4))) = G + av
	aw = F + G
	goto x
w:
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 40, 4)))
	F = E
	G = bh
	goto f
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 40, 4))) = Q + N
	aC = P + Q
	goto D
C:
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 40, 4)))
	P = O
	Q = bv
	goto g
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 40, 4))) = W + S
	aE = V + W
	goto F
E:
	by = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 40, 4)))
	V = T
	W = by
	goto h
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 40, 4))) = ab + Y
	aG = aa + ab
	goto H
G:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 40, 4)))
	aa = Z
	ab = bB
	goto i
}
func Fn57009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var ag, ah, c, C, ai, aj, D, ak, al, E, w, o, F, am, an, ao i
	var G, ap, g, aq, d, ar, H, as, K, L, N, O, at, au, av, aw i
	var ax, ay, az, aA, P, aB, aC, aD, aE, aF, aG, aH, aI, n, aJ, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, Q, x, aX, f i
	var R, aY, s, aZ, a0, a1, a2, a3, S, a4, a5, a6, T, a7, a8, a9 i
	var ba, bb, bc, bd, be, bf, bg, bh, bi, h, q, bj, bk, bl, bm, bn i
	var bo, bp, bq, br, bs, bt, bu, bv, bw, bx, e i
	var y, z, V, r, l, W, t, X, Y, Z, aa, ab, ac, ad, A, by j
	var ae, af, bz, bA, bB, bC j
	_, _, _, _, _, _, _ = ay, aB, aH, aO, aV, bd, bw
	ag = 0
	ah = m.G0
	c = ah - 128
	m.G0 = c
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	C = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 98376, 4)))
	Fn52871(m, c+72, ai+16, c+63)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	D = c + 32
	z = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8)))
	V = 0
	r = 4294967295
	l = 32
	W = j(v(y) >> (uint(l) % 64))
	t = y&r*1048577 + W ^ 1653893711
	X = j(v(t) >> (uint(l) % 64))
	Y = j(v(z) >> (uint(l) % 64))
	Z = t & r
	aa = z & r
	ab = Z * aa
	ac = j(v(ab)>>(uint(l)%64)) + Z*Y
	ad = ac&r + X*aa
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 8))) = V*z + V*t + X*Y + j(v(ac)>>(uint(l)%64)) + j(v(ad)>>(uint(l)%64))
	*J(p.Add(a, u(D))) = ad<<(uint(l)%64) | ab&r
	ak = *I(p.Add(a, v(u(C))+v(k[37])))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 40, 4)))
	A = *J(p.Add(a, v(u(c))+72))
	by = *J(p.Add(a, v(u(c))+40))
	ae = t - A*by
	if v(ae) < v(A) {
		goto k
	}
	af = A
l:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(al+base.I32_wrap_i64(ae-af)<<2)), 0, 4)))
	if E == 0 {
		goto m
	}
	w = ag
	o = E
n:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	if am != base.I32_wrap_i64(y) {
		goto e
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 4)))
	if an != base.I32_wrap_i64(W) {
		goto e
	}
	if w == 0 {
		g = o
		goto f
	}
	*I(p.Add(a, v(u(c))+68)) = 1686
	*I(p.Add(a, v(u(c))+64)) = 512797
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 44, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 48, 4)))
	bz = *J(p.Add(a, v(u(c))+64))
	*J(p.Add(a, v(u(c))+24)) = bz
	Fn52839(m, G, c+24)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	n = G
g:
	aJ = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4))), u(aJ))
	aK = base.AtomicLoad32_8u(m, n, i(28))
	if aK != 1 {
		goto h
	}
	aL = 0
	base.AtomicStore32_8(m, n, i(28), aL)
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	Fn57688(m, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = 0
	aP = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[38])) = aP + 1
h:
	if l2&-304 != 0 {
		goto o
	}
	Q = l2 | 1024
p:
	if l4 == 1 {
		goto q
	}
	x = Q
r:
	aX = *I(p.Add(a, v(u(l6))+44))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 48, 4)))
	R = Fn57007(m, x, l3, l4, f)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if R == 0 {
		goto s
	}
	s = 10
	if x == l2 {
		e = s
		goto b
	}
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 49, 1))))
	if aZ&4 == 0 {
		e = s
		goto b
	}
	a0 = Fn57007(m, l2|512, l3, l4, f)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 != 0 {
		e = s
		goto b
	}
	Fn56964(m, l2|544, l3, l4, l5, f, 0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	e = s
b:
	m.G0 = c + 128
	return e
a:
	return 0
c:
	e = 9
	goto b
t:
	q = Fn56903(m, c+72, l5, l3, l4, l2)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4))) = 1679
	*I(p.Add(a, v(u(c))+120)) = 512797
	bC = *J(p.Add(a, v(u(c))+120))
	*J(p.Add(a, u(c))) = bC
	Fn52839(m, h, c)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	bm = *I(p.Add(a, v(u(q))+8))
	bn = *I(p.Add(a, v(u(q))+12))
	bo = Fn56949(m, h, bl, bm, q+24, bn)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	Fn56950(m, q, bo)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4))), u(br))
	bs = base.AtomicLoad32_8u(m, h, i(28))
	if bs != 1 {
		goto c
	}
	bt = 0
	base.AtomicStore32_8(m, h, i(28), bt)
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	Fn57688(m, bu)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = 0
	bx = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[38])) = bx + 1
	goto c
d:
	e = 10
	goto b
i:
	if l0 == 0 {
		goto t
	}
	goto d
m:
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 44, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 48, 4)))
	h = bi
	goto i
k:
	af = 0
	goto l
j:
	aQ = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), u(aQ))
	aR = base.AtomicLoad32_8u(m, d, i(28))
	if aR != 1 {
		goto u
	}
	aS = 0
	base.AtomicStore32_8(m, d, i(28), aS)
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn57688(m, aT)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = 0
	aW = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[38])) = aW + 1
u:
	if u(l4) < u(K) {
		e = 10
		goto b
	}
	goto h
v:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 44, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 48, 4)))
	if g == 0 {
		h = d
		goto i
	}
	*I(p.Add(a, v(u(c))+68)) = 1686
	*I(p.Add(a, v(u(c))+64)) = 512797
	bA = *J(p.Add(a, v(u(c))+64))
	*J(p.Add(a, v(u(c))+16)) = bA
	Fn52839(m, d, c+16)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if H != d {
		n = d
		goto g
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 4)))
	if as != l2|32 {
		n = d
		goto g
	}
	K = *I(p.Add(a, v(u(g))+28))
	if l0 != 0 {
		goto j
	}
	if u(K) <= u(l4) {
		goto j
	}
	L = i(1) << (uint(l4&7) % 32)
	N = g + i(u(l4)>>3)
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 56, 1))))
	if L&O == 0 {
		goto w
	}
	at = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), u(at))
	au = base.AtomicLoad32_8u(m, d, i(28))
	if au != 1 {
		goto d
	}
	av = 0
	base.AtomicStore32_8(m, d, i(28), av)
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn57688(m, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = 0
	az = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[38])) = az + 1
	goto d
f:
	if F != 0 {
		w = g
		o = F
		goto n
	}
	goto v
e:
	g = w
	goto f
w:
	aA = i(j(O) | j(L))
	*B(p.Add(a, base.MemoryEA(m, v(u(N+56)), 0, 1))) = b(aA)
	P = 1
	aB = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, H, i(192), 4))), base.Ui32(P)))
	aC = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), u(aC))
	aD = base.AtomicLoad32_8u(m, d, i(28))
	if aD != P {
		goto c
	}
	aE = 0
	base.AtomicStore32_8(m, d, i(28), aE)
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn57688(m, aF)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = 0
	aI = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[38])) = aI + 1
	goto c
s:
	Fn57005(m, c+120, l2, l3, l4, f)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4)))
	if S == 0 {
		goto x
	}
	switch l1 {
	case 0:
		goto y
	case 1:
		e = 21
		goto b
	case 2:
		goto z
	default:
	}
x:
	if l0 == 0 {
		goto A
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 1))))
	if bf&1 == 0 {
		goto d
	}
A:
	Fn56964(m, l2|32, l3, l4, l5, f, 0)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto c
o:
	Q = l2
	goto p
q:
	x = l2
	goto r
y:
	a4 = Fn56895(m, c+72, l6, l5, l3, l4, l2)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+68)) = 1837
	*I(p.Add(a, v(u(c))+64)) = 512797
	bB = *J(p.Add(a, v(u(c))+64))
	*J(p.Add(a, v(u(c))+8)) = bB
	Fn52839(m, f, c+8)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	T = Fn56954(m, a4, S, 0)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), u(a8))
	a9 = base.AtomicLoad32_8u(m, f, i(28))
	if a9 != 1 {
		e = T
		goto b
	}
	ba = 0
	base.AtomicStore32_8(m, f, i(28), ba)
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	Fn57688(m, bb)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = 0
	be = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[38])) = be + 1
	e = T
	goto b
z:
	e = 22
	goto b
}
func Fn57259(m *base.Module, l0 int32) int32 {
	a := m.M
	var W, b, d, X, Y, Z, aa, ab, w, x, e, g, y, ac, h, z i
	var A, C, ad, c, k, D, E, ae, af, ag, ah, ai, aj, ak, al, am i
	var an, l, ao, F, ap, aq, G, ar, as, at, au, av, aw, ax, ay, az i
	var aA, aB, f, n, aC, aD, aE, aF, aG, H, K, o, L, q, r, aH i
	var N, aI, aJ, O, aK, aL, aM, aN, P, aO, aP, aQ, s, aR, Q, aS i
	var aT, aU, aV, R, aW, aX, aY, T, aZ, a0, a1, U, a2, a3, a4, a5 i
	var V, a6, a7, a8, a9, ba, bb, bc, bd, be, t, bf, bg, bh i
	var bi, bj, bk, bl, bm, bn j
	_, _, _ = aw, aC, a9
	W = m.G0
	b = W - 672
	m.G0 = b
	d = Fn9646(m, b+52, 1060150)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = 11177816
	*I(p.Add(a, v(u(b))+44)) = 23933
	*I(p.Add(a, v(u(b))+40)) = d
	*I(p.Add(a, v(u(b))+36)) = l0
	*I(p.Add(a, v(u(b))+32)) = 11177892
	*I(p.Add(a, v(u(b))+28)) = 23934
	*I(p.Add(a, v(u(b))+20)) = l0
	Y = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if Y != 1 {
		goto j
	}
	Fn58989(m, 427958, 507661, 679)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return 0
d:
	bf = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < bf {
		goto k
	}
	bg = *I(p.Add(a, u(d)))
	bh = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, bg, bh&2147483647)
	a = m.M
k:
	m.G0 = b + 672
	return t
a:
	bb = i(m.ExcTag)
	bn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bc = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < bc {
		goto l
	}
	bd = *I(p.Add(a, u(d)))
	be = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, bd, be&2147483647)
	a = m.M
l:
	{
		m.ExcTag = u(bb)
		m.ExcVals[0] = v(bn)
		m.ExcPending = 1
	}
	goto e
g:
	aR = *I(p.Add(a, v(u(b))+32))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 4, 4)))
	if Q == 0 {
		goto m
	}
	aS = *I(p.Add(a, v(u(b))+20))
	m.T0[Q].(func(*base.Module, i))(m, aS)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto n
	}
m:
	aV = *I(p.Add(a, v(u(b))+48))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 4, 4)))
	if R == 0 {
		goto o
	}
	aW = *I(p.Add(a, v(u(b))+36))
	m.T0[R].(func(*base.Module, i))(m, aW)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto p
	}
o:
	if s != 10 {
		t = s
		goto d
	}
	*I(p.Add(a, v(u(b))+16)) = 11177968
	*I(p.Add(a, v(u(b))+12)) = 23935
	*I(p.Add(a, v(u(b))+8)) = d
	*I(p.Add(a, v(u(b))+4)) = l0
	T = Fn57258(m, l0, b+4)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto q
	}
	a5 = *I(p.Add(a, v(u(b))+16))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 4, 4)))
	if V == 0 {
		goto r
	}
	a6 = *I(p.Add(a, v(u(b))+4))
	m.T0[V].(func(*base.Module, i))(m, a6)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto s
	}
r:
	if T != 10 {
		t = T
		goto d
	}
	a9 = Fn9696(m, l0+2612, d)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	t = 10
	goto d
b:
	aI = i(m.ExcTag)
	bl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 4, 4)))
	if O == 0 {
		goto t
	}
	aK = *I(p.Add(a, v(u(b))+20))
	m.T0[O].(func(*base.Module, i))(m, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto u
	}
t:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 4, 4)))
	if P == 0 {
		goto v
	}
	aO = *I(p.Add(a, v(u(b))+36))
	m.T0[P].(func(*base.Module, i))(m, aO)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto w
	}
v:
	{
		m.ExcTag = u(aI)
		m.ExcVals[0] = v(bl)
		m.ExcPending = 1
	}
	goto a
j:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1660, 4)))
	if aa != 0 {
		goto x
	}
	Fn58989(m, 1464681, 507661, 1773)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	goto f
x:
	w = l0 + 1656
	x = *I(p.Add(a, v(u(l0))+1656))
	if x != 0 {
		goto y
	}
	e = w
z:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ac = base.B2i32(e == y)
	if e == y {
		e = g
		goto z
	}
	A = g
	C = ac
A:
	ad = *I(p.Add(a, v(u(l0))+1652))
	c = ad
	k = C
B:
	if c != w {
		goto C
	}
	s = 10
	goto g
y:
	h = x
D:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if z != 0 {
		h = z
		goto D
	}
	A = h
	C = 0
	goto A
C:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 28, 4)))
	if D != E {
		goto E
	}
	H = k
F:
	K = *I(p.Add(a, v(u(c))+4))
	if K == 0 {
		goto G
	}
	o = K
H:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if L != 0 {
		o = L
		goto H
	}
	N = o
I:
	c = N
	k = H
	goto B
E:
	if u(D) < u(E) {
		goto J
	}
	Fn58989(m, 455689, 507661, 1782)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	goto f
J:
	bi = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8)))
	Fn57238(m, b+120, l0, bi)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	ag = i(*B(p.Add(a, v(u(c))+33)))
	if ag != 1 {
		goto K
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 148, 4)))
	*I(p.Add(a, v(u(b))+148)) = ah | 8
K:
	ai = *I(p.Add(a, v(u(c))+28))
	aj = *I(p.Add(a, v(u(b))+44))
	m.T0[aj].(func(*base.Module, i, i, i))(m, b+36, ai, b+120)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	al = *I(p.Add(a, v(u(c))+24))
	am = *I(p.Add(a, v(u(c))+28))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4)))
	l = Fn57273(m, b+64, al, am, 2, an, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	F = 0
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 1))))
	if ap == 1 {
		goto L
	}
	f = 65
	n = F
h:
	aC = Fn57280(m, l)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	aE = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 147, 1))))
	if -1 < aE {
		goto M
	}
	aF = *I(p.Add(a, v(u(b))+136))
	aG = *I(p.Add(a, v(u(b))+144))
	Fn9018(m, aF, aG&2147483647)
	a = m.M
M:
	if n == 0 {
		s = f
		goto g
	}
	H = f
	goto F
N:
	f = k
	n = 1
	goto h
c:
	ay = i(m.ExcTag)
	bk = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 147, 1))))
	if -1 < az {
		goto O
	}
	aA = *I(p.Add(a, v(u(b))+136))
	aB = *I(p.Add(a, v(u(b))+144))
	Fn9018(m, aA, aB&2147483647)
	a = m.M
O:
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(bk)
		m.ExcPending = 1
	}
	goto b
L:
	Fn57285(m, b+120, b+160)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto i
	}
	G = Fn57283(m, l, 0, 512, b+160)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto i
	}
	if G != 10 {
		f = G
		n = F
		goto h
	}
	as = *I(p.Add(a, v(u(c))+28))
	at = *I(p.Add(a, v(u(b))+28))
	m.T0[at].(func(*base.Module, i, i, i))(m, b+20, as, b+120)
	a = m.M
	au = m.ExcPending
	if au == 0 {
		goto N
	}
i:
	av = i(m.ExcTag)
	bj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aw = Fn57280(m, l)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto c
	}
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(bj)
		m.ExcPending = 1
	}
	goto c
G:
	q = c
P:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if base.B2i32(q == aH) == 0 {
		q = r
		goto P
	}
	N = r
	goto I
u:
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
w:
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
p:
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
	a0 = i(m.ExcTag)
	bm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 4, 4)))
	if U == 0 {
		goto Q
	}
	a2 = *I(p.Add(a, v(u(b))+4))
	m.T0[U].(func(*base.Module, i))(m, a2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto R
	}
Q:
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(bm)
		m.ExcPending = 1
	}
	goto a
R:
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
s:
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
}
func Fn60937(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, aG, ac, ad, ae, H, af, ag, c, aH, n, aI, aJ, aK, aL, aM i
	var aN, s, aO, K, aP, aQ, e, L, ah, N, ai, aj, ak, aR, O, aS i
	var aT, aU, o, aV, aW, al, aX, aY, aZ, a0, t, am, a1, a2, q, an i
	var P, ao, a3, a4, Q, a5, a6, w, R, ap, x, a7, a8, h, aq, y i
	var S, r, ar, T, as, a9, ba, U, bb, bc, k, at, V, z, bd, be i
	var au, av, A, W, C, bf, X, bg, bh, g, aw, bi, Y, ax, Z, ay i
	var az, bj, bk, bl, bm, aA, E, G, aB, aC, aD, bn i
	var bo d
	var aE f
	var aa, aF, ab j
	l = l2
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 1))))
	if aG != 0 {
		goto d
	}
	ac = 11538072
e:
	ad = *I(p.Add(a, v(u(l3))+8))
	ae = -5
	if ae < ad {
		goto f
	}
	H = ae
g:
	af = 5
	if H < af {
		goto h
	}
	ag = af
i:
	bo = *D(p.Add(a, base.MemoryEA(m, v(u(ac+ag<<3)), 0, 8)))
	aE = base.F32_demote_f64(bo)
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aH = *I(p.Add(a, u(l3)))
	switch aH + -1 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto c
	default:
	}
a:
	return 0
d:
	ac = 11537976
	goto e
f:
	H = ad
	goto g
h:
	ag = H
	goto i
l:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 44, 4)))
	if E == 0 {
		goto m
	}
	G = E
n:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	if aB != 0 {
		G = aB
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = G
	*I(p.Add(a, v(u(G))+4)) = E
m:
	aC = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 24, 4))) = aC
	aD = *I(p.Add(a, u(aA)))
	if aD == aC {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = aD
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 0
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, v(u(c))+12)) = bn + -1
	goto a
k:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 32, 4)))
	X = *I(p.Add(a, v(u(C))+28))
	if u(bf-X) < 64 {
		goto o
	}
	*I(p.Add(a, v(u(C))+28)) = X + 64
	g = X
p:
	aw = 0
	bi = *I(p.Add(a, v(u(l3))+4))
	if aw < bi {
		goto q
	}
	Y = aw
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = Y
	ax = *I(p.Add(a, v(u(l3))+4))
	if -1 < ax {
		goto s
	}
	*I(p.Add(a, v(u(g))+4)) = Y | 4
s:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	aF = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = aF
	*J(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 8))) = aF
	*F(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4))) = aE
	ab = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 8))) = ab
	*J(p.Add(a, v(u(g))+24)) = ab
	*J(p.Add(a, v(u(g))+40)) = ab
	*I(p.Add(a, u(g))) = Z
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 24, 4)))
	if ay == 0 {
		goto t
	}
	az = *I(p.Add(a, u(c)))
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 460, 1))))
	bk = bj | 2
	*B(p.Add(a, v(u(az))+460)) = b(bk)
t:
	if ax < 1 {
		goto u
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 56, 4)))
	*I(p.Add(a, v(u(Z))+56)) = bl + 1
u:
	*I(p.Add(a, v(u(c))+4)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = ay
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, v(u(c))+12)) = bm + 1
	goto a
c:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if a2 == 0 {
		goto a
	}
	q = *I(p.Add(a, u(c)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 32, 4)))
	P = *I(p.Add(a, v(u(q))+28))
	if u(an-P) < 16 {
		goto v
	}
	ao = P + 16
	*I(p.Add(a, v(u(q))+28)) = ao
	w = ao
	R = q
	ap = an
	x = P
w:
	if u(ap-w) < 16 {
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 28, 4))) = w + 16
	h = w
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = l
	*I(p.Add(a, u(x))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4))) = x
	aq = *I(p.Add(a, v(u(c))+4))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 40, 4)))
	if y == 0 {
		goto z
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if S == 0 {
		goto A
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4))) = h
A:
	*I(p.Add(a, u(h))) = S
	*I(p.Add(a, u(y))) = h
B:
	*I(p.Add(a, v(u(aq))+40)) = h
	*I(p.Add(a, v(u(h))+4)) = y
	r = *I(p.Add(a, u(c)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 32, 4)))
	T = *I(p.Add(a, v(u(r))+28))
	if u(ar-T) < 16 {
		goto C
	}
	as = T + 16
	*I(p.Add(a, v(u(r))+28)) = as
	k = T
	at = ar
	V = r
	z = as
D:
	if u(at-z) < 16 {
		goto E
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 28, 4))) = z + 16
	au = z
F:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4))) = au
	av = *I(p.Add(a, v(u(c))+4))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 44, 4)))
	if A == 0 {
		goto G
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if W == 0 {
		goto H
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4))) = k
H:
	*I(p.Add(a, u(k))) = W
	*I(p.Add(a, u(A))) = k
I:
	*I(p.Add(a, v(u(av))+44)) = k
	*I(p.Add(a, v(u(k))+4)) = A
	goto a
j:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 13, 1))))
	if aI != 0 {
		s = 1176
		goto J
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 88, 4)))
	aL = *I(p.Add(a, v(u(n))+4))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 544, 4)))
	s = (aK*(l+1) + aN + 75) & -8
J:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 32, 4)))
	K = *I(p.Add(a, v(u(n))+28))
	if u(aO-K) < u(s) {
		goto K
	}
	*I(p.Add(a, v(u(n))+28)) = K + s
	e = K
L:
	L = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 1))) = b(L)
	*I(p.Add(a, v(u(e))+4)) = L
	ah = 1
	*I(p.Add(a, v(u(e))+52)) = l + ah
	N = *I(p.Add(a, v(u(l3))+4))
	if N <= L {
		goto M
	}
	ai = 3
	aj = 2
N:
	*I(p.Add(a, v(u(e))+4)) = aj
	ak = ai
O:
	aR = i(*B(p.Add(a, v(u(l3))+13)))
	if aR == 0 {
		goto P
	}
	*I(p.Add(a, v(u(e))+4)) = ak
P:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	aa = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8))) = aa
	*J(p.Add(a, v(u(e))+8)) = aa
	*F(p.Add(a, v(u(e))+44)) = aE
	*J(p.Add(a, v(u(e))+24)) = aa
	*I(p.Add(a, u(e))) = O
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, v(u(e))+48)) = aS + i(u(N)>>31)
	if l == 0 {
		goto Q
	}
	base.MemoryCopy(m, e+58, l1, l)
Q:
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 57, 1))) = b(l)
	aT = *I(p.Add(a, v(u(l3))+4))
	if aT < 1 {
		goto R
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 56, 4)))
	*I(p.Add(a, v(u(O))+56)) = aU + 1
R:
	o = *I(p.Add(a, u(c)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	*I(p.Add(a, v(u(o))+20)) = e
	*I(p.Add(a, v(u(e))+40)) = aV
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 76, 4)))
	al = 1
	*I(p.Add(a, v(u(o))+76)) = aW + al
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 460, 1))))
	aY = i(*B(p.Add(a, v(u(l3))+13)))
	aZ = aX | aY&al
	*B(p.Add(a, v(u(o))+460)) = b(aZ)
	a0 = *I(p.Add(a, v(u(c))+4))
	t = a0
S:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if am == 0 {
		goto T
	}
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 1))))
	if a1&2 != 0 {
		t = am
		goto S
	}
T:
	*I(p.Add(a, v(u(e))+32)) = t
	goto c
K:
	aP = Fn52150(m, n+24, s)
	a = m.M
	aQ = m.ExcPending
	if aQ == 0 {
		e = aP
		goto L
	}
b:
	return 0
M:
	if -1 < N {
		ak = ah
		goto O
	}
	ai = 5
	aj = 4
	goto N
v:
	a3 = Fn52150(m, q+24, 16)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	Q = *I(p.Add(a, u(c)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 32, 4)))
	a6 = *I(p.Add(a, v(u(Q))+28))
	w = a6
	R = Q
	ap = a5
	x = a3
	goto w
x:
	a7 = Fn52150(m, R+24, 16)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	h = a7
	goto y
z:
	*I(p.Add(a, u(h))) = 0
	goto B
C:
	a9 = Fn52150(m, r+24, 16)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	U = *I(p.Add(a, u(c)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 32, 4)))
	bc = *I(p.Add(a, v(u(U))+28))
	k = a9
	at = bb
	V = U
	z = bc
	goto D
E:
	bd = Fn52150(m, V+24, 16)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	au = bd
	goto F
G:
	*I(p.Add(a, u(k))) = 0
	goto I
o:
	bg = Fn52150(m, C+24, 64)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	g = bg
	goto p
q:
	Y = 2
	goto r
}
func Fn65614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var x, a, h, k, y, l, z, A, C, n, D, c, d, e, o, E i
	var q, r, s, f, g, F, t, G, H i
	var w j
	_ = G
	x = m.G0
	a = x - 2192
	m.G0 = a
	base.MemoryFill(m, a+1760, i(0), i(120))
	w = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a+1689)), 0, 8))) = w
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 1684, 8))) = w
	base.MemoryFill(m, a+1884, i(0), i(292))
	h = a + 2020
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 2156, 4))) = h
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 2160, 4))) = h
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 2188, 4))) = 28655
	*I(p.Add(b, v(u(a))+2184)) = 28656
	*I(p.Add(b, v(u(a))+2180)) = 28657
	*I(p.Add(b, v(u(a))+2152)) = 128
	*I(p.Add(b, v(u(a))+1880)) = l0
	*I(p.Add(b, v(u(a))+2176)) = a + 16
	k = Fn65664(m, a+1884, l1, l2)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = *I(p.Add(b, v(u(a))+2148))
	if l == 0 {
		goto d
	}
	z = *I(p.Add(b, base.MemoryEA(m, 0, 16063700, 4)))
	m.T0[z].(func(*base.Module, i))(m, l)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+2148)) = 0
d:
	C = *I(p.Add(b, v(u(a))+1684))
	Fn9058(m, C)
	b = m.M
	if k == 0 {
		goto b
	}
	n = a + 1892
	D = Fn9478(m, n)
	b = m.M
	if 191 < u(D+32) {
		goto b
	}
	c = *I(p.Add(b, v(u(a))+2164))
	d = *I(p.Add(b, v(u(a))+2168))
	if u(d) <= u(c) {
		s = 1
		goto e
	}
	e = c
	o = 0
f:
	E = i(*B(p.Add(b, base.MemoryEA(m, v(u(e)), 0, 1))))
	q = o + base.B2i32(E == 10)
	r = e + 1
	if r != d {
		e = r
		o = q
		goto f
	}
	s = q + 1
e:
	f = d
g:
	if u(c) < u(f) {
		goto h
	}
	t = c
i:
	*I(p.Add(b, v(u(a))+8)) = n
	*I(p.Add(b, u(a))) = s
	*I(p.Add(b, v(u(a))+4)) = d - t
	G = Fn9424(m, l3+4, 196573, a)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.G0 = a + 2192
	return base.B2i32(k != 0)
a:
	return 0
c:
	t = g
	goto i
h:
	g = f + -1
	F = i(*B(p.Add(b, base.MemoryEA(m, v(u(g)), 0, 1))))
	if F != 10 {
		f = g
		goto g
	}
	goto c
	goto c
}
func Fn66001(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var cn, q, P, r, a6, D, am, a7, E, a8, Q, an, R, a9, co, cp i
	var ba, cq, cr, bb, ao, F, bc, o, bd, be, T, bf, bg, cs, U, ct i
	var V, bh, bi, bj, bk, bl, bm, bn, bo, cu, bp, bq, c, ap, l, W i
	var br, aq, bs, ar, bt, bu, as, bv, n, bw, bx, cv, by, G, bz, at i
	var bA, au, X, cw, bB, bC, av, bD, bE, Y, cx, bF, bG, bH, bI, k i
	var bJ, aw, ax, ay, az, Z, aA, cy, bK, bL, aB, aC, bM, aa, cz, bN i
	var bO, H, aD, bP, aE, aF, ab, K, bQ, aG, aH, bR, aI, d, bS, bT i
	var aJ, aK, bU, aL, aM, aN, bV, aO, aP, aQ, bW, aR, s, bX, bY, t i
	var bZ, ac, L, cA, N, cB, e, cC, f, w, b0, x, aS, cD, b1, ad i
	var aT, b2, cE, b3, ae, aU, cF, b4, b5, aV, aW, cG, b6, aX, aY, cH i
	var b7, y, b8, b9, ca, cI, O, g, h, cb, z, aZ, cJ, cc, af, a0 i
	var cK, cd, ag, a1, cL, ce, cf, a2, a3, cM, cg, a4, a5, cN, ch, A i
	var ci, cj, ck, ah i
	var C, ai, cl, aj, ak, cm, al j
	cn = m.G0
	q = cn - 16
	m.G0 = q
	if u(l4) < 2124 {
		ah = -1
		goto d
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	r = l3 + 624
	base.MemoryFill(m, r, i(0), i(112))
	a6 = -44
	if 12 < u(P&255) {
		ah = a6
		goto d
	}
	D = l3 + 992
	am = -72
	if l2 == 0 {
		c = am
		goto a
	}
	a7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	E = a7 & 255
	if -1 < a7 {
		goto h
	}
	a8 = i(u(E+-126) >> 1)
	if u(l2) <= u(a8) {
		c = am
		goto a
	}
	Q = E + -127
	if 256 <= u(Q) {
		c = -20
		goto a
	}
	if Q == 0 {
		goto i
	}
	an = 0
	R = l1 + 1
j:
	a9 = D + an
	co = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))))
	cp = i(u(co) >> 4)
	*B(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 1))) = b(cp)
	ba = 1
	cq = i(*B(p.Add(a, u(R))))
	cr = cq & 15
	*B(p.Add(a, base.MemoryEA(m, v(u(a9+ba)), 0, 1))) = b(cr)
	bb = an + 2
	if u(bb) < u(Q) {
		an = bb
		R = R + ba
		goto j
	}
	F = Q
	bc = a8
k:
	base.MemoryFill(m, r, i(0), i(52))
	o = -20
	if F == 0 {
		c = o
		goto a
	}
	bd = F
	be = 0
	T = D
l:
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	if 12 < u(bf) {
		c = o
		goto a
	}
	bg = r + bf<<2
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 4)))
	U = 1
	*I(p.Add(a, u(bg))) = cs + U
	ct = i(*B(p.Add(a, u(T))))
	V = U<<(uint(ct)%32)>>(uint(U)%32) + be
	bh = bd + -1
	if bh != 0 {
		bd = bh
		be = V
		T = T + U
		goto l
	}
	if V == 0 {
		c = o
		goto a
	}
	bi = base.I32_clz(V)
	if 11 < u(bi^28) {
		c = o
		goto a
	}
	bj = 32 - bi
	*I(p.Add(a, base.MemoryEA(m, v(u(q+12)), 0, 4))) = bj
	bk = i(1)<<(uint(bj)%32) - V
	bl = base.I32_clz(bk)
	if i(base.Ui32(i(-2147483648))>>(uint(bl)%32)) != bk {
		c = o
		goto a
	}
	bm = 32 - bl
	*B(p.Add(a, base.MemoryEA(m, v(u(D+F)), 0, 1))) = b(bm)
	bn = 2
	bo = r + bm<<(uint(bn)%32)
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 4)))
	*I(p.Add(a, u(bo))) = cu + 1
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if u(bp) < u(bn) {
		c = o
		goto a
	}
	if bp&1 != 0 {
		c = o
		goto a
	}
	bq = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(q+8)), 0, 4))) = F + bq
	c = bc + bq
a:
	ap = c
m:
	if 4294967176 < u(ap) {
		goto n
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	W = P & 255
	if u(W) < u(l) {
		ah = a6
		goto d
	}
	br = l0 + 4
	aq = l3 + 680
	bs = l3 + 676
	ar = l + 1
	bt = 0
	bu = bt
	as = l<<2 + l3 + 688
	bv = bt
o:
	n = bv + 1
	bw = bu + 52
	bx = as + -4
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(as+-64)), 0, 4)))
	if cv == 0 {
		bu = bw
		as = bx
		bv = n
		goto o
	}
	by = l - n
	G = by + 1
	bz = 2
	at = by + bz
	if u(at) < u(bz) {
		av = 0
		goto p
	}
	bA = G
	au = 0
	X = l3 + 684
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))) = au
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(X+-56)), 0, 4)))
	bB = cw + au
	bC = bA + -1
	if bC != 0 {
		bA = bC
		au = bB
		X = X + 4
		goto q
	}
	av = bB
p:
	if P&255 == 12 {
		goto r
	}
	bD = W
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4))) = av
	*I(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 4))) = av
	bE = *I(p.Add(a, v(u(q))+8))
	if bE == 0 {
		goto t
	}
	Y = 0
u:
	cx = i(*B(p.Add(a, base.MemoryEA(m, v(u(D+Y)), 0, 1))))
	bF = aq + cx<<2
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l3+736+bG)), 0, 1))) = b(Y)
	bH = 1
	*I(p.Add(a, u(bF))) = bG + bH
	bI = Y + bH
	if bE != bI {
		Y = bI
		goto u
	}
t:
	if u(l) < 12 {
		goto v
	}
	k = W
w:
	bJ = 0
	*I(p.Add(a, u(aq))) = bJ
	if u(at) < 2 {
		goto x
	}
	ax = 0 - l
	az = bJ
	aA = l3 + 628
	aw = ax
	ay = az
	Z = aA
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(Z+-624)), 0, 4))) = ay
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	bK = aw + 1
	if 1-n != bK {
		ax = bK
		az = i(j(cy<<(uint(k+aw)%32)) + j(ay))
		aA = Z + 4
		aw = ax
		ay = az
		Z = aA
		goto y
	}
x:
	bL = k - n + 1
	if u(bL) <= u(n) {
		goto z
	}
	aB = n
	aC = bw
A:
	if u(at) < 2 {
		goto B
	}
	bM = G
	aa = l3 + 4
C:
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa+aC)), 0, 4))) = i(u(cz) >> (uint(aB) % 32))
	bN = bM + -1
	if bN != 0 {
		bM = bN
		aa = aa + 4
		goto C
	}
B:
	bO = aB + 1
	if bL != bO {
		aB = bO
		aC = aC + 52
		goto A
	}
z:
	if G < 1 {
		goto D
	}
	H = l3 + 736
	aD = 1
	bP = l<<(uint(aD)%32) | aD
	aE = bP
	aF = l * 52
	ab = bP - k
	K = aD
E:
	bQ = 2
	aG = K << (uint(bQ) % 32)
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(bs+aG)), 0, 4)))
	bR = K + 1
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(bs+bR<<(uint(bQ)%32))), 0, 4)))
	d = ar - K
	bS = k - d
	if u(bS) < u(n) {
		goto F
	}
	if aH == aI {
		goto f
	}
	bT = 1
	if bT < ab {
		goto G
	}
	aJ = bT
H:
	aK = d + (ar - k)
	bU = 1
	if bU < aK {
		goto I
	}
	aL = bU
J:
	aM = 2
	aN = i(1) << (uint(bS) % 32)
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(l3+aG)), 0, 4)))
	aO = aH
	aP = bV
	aQ = l0 + bV<<(uint(aM)%32)
K:
	bW = 2
	aR = br + aP<<(uint(bW)%32)
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(H+aO)), 0, 1))))
	if aK < bW {
		goto e
	}
	C = base.I64_extend_i32_u(d<<16+16777216|s) * 4294967297
	switch i(j(aN) + j(i(-2))) {
	case 0:
		goto g
	default:
	case 2:
		goto L
	}
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(l3+d*52+aL<<(uint(aM)%32))), 0, 4)))
	if bX < 1 {
		goto e
	}
	bY = 0
	t = aQ
M:
	*J(p.Add(a, base.MemoryEA(m, v(u(t+28)), 0, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(t+20)), 0, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(t+12)), 0, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(t+4)), 0, 8))) = C
	bZ = bY + 8
	if bZ < bX {
		bY = bZ
		t = t + 32
		goto M
	}
e:
	if G < aL {
		goto N
	}
	ac = 0 - aJ
	L = l3 + aJ<<2
O:
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(L+aF)), 0, 4)))
	N = aR + cA<<2
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(L+676)), 0, 4)))
	e = H + cB
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(L+680)), 0, 4)))
	f = H + cC
	w = aE + ac
	b0 = k - w
	switch i(j(i(1)<<(uint(b0)%32)) + j(i(-1))) {
	case 0:
		goto P
	case 1:
		goto Q
	default:
	case 3:
		goto R
	case 7:
		goto S
	}
	if e == f {
		goto c
	}
	aX = N
	aY = e
T:
	cH = i(*B(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 1))))
	aj = base.I64_extend_i32_u(cH<<8|s|(33554432+w<<16)) * 4294967297
	b7 = i(j(aX) + j(i(4)<<(uint(b0&31)%32)))
	y = aX
U:
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = aj
	*J(p.Add(a, base.MemoryEA(m, v(u(y+24)), 0, 8))) = aj
	*J(p.Add(a, base.MemoryEA(m, v(u(y+16)), 0, 8))) = aj
	*J(p.Add(a, base.MemoryEA(m, v(u(y+8)), 0, 8))) = aj
	b8 = y + 32
	if b8 != b7 {
		y = b8
		goto U
	}
	b9 = aY + 1
	if b9 != f {
		aX = b7
		aY = b9
		goto T
	}
c:
	if ar+ac != n {
		ac = ac + -1
		L = L + 4
		goto O
	}
N:
	ca = aO + 1
	if ca != aI {
		aO = ca
		aP = i(j(aP) + j(aN))
		aQ = aQ + aN<<(uint(aM)%32)
		goto K
	}
f:
	ck = -1
	if G != K {
		aE = aE + ck
		aF = aF + -52
		ab = ab + ck
		K = bR
		goto E
	}
D:
	*I(p.Add(a, u(l0))) = k<<16 | P&-16777216 | W | 256
n:
	ah = ap
d:
	m.G0 = q + 16
	return ah
h:
	if u(l2) <= u(E) {
		c = am
		goto a
	}
	ao = Fn65800(m, D, 255, l1+1, E, 6, l3+1248, 876, 0)
	a = m.M
	if 4294967176 < u(ao) {
		c = ao
		goto a
	}
	F = ao
	bc = E
	goto k
i:
	base.MemoryFill(m, r, i(0), i(52))
	ap = -20
	goto m
r:
	bD = 11
	goto s
v:
	k = bD
	goto w
F:
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(l3+aG)), 0, 4)))
	O = br + cI<<2
	g = H + aH
	h = H + aI
	cb = k - d
	switch i(j(i(1)<<(uint(cb)%32)) + j(i(-1))) {
	case 0:
		goto V
	case 1:
		goto W
	default:
	case 3:
		goto X
	case 7:
		goto Y
	}
	if g == h {
		goto b
	}
	a4 = O
	a5 = g
Z:
	cN = i(*B(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 1))))
	al = base.I64_extend_i32_u(cN|(16777216+d<<16)) * 4294967297
	ch = i(j(a4) + j(i(4)<<(uint(cb&31)%32)))
	A = a4
aa:
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = al
	*J(p.Add(a, base.MemoryEA(m, v(u(A+24)), 0, 8))) = al
	*J(p.Add(a, base.MemoryEA(m, v(u(A+16)), 0, 8))) = al
	*J(p.Add(a, base.MemoryEA(m, v(u(A+8)), 0, 8))) = al
	ci = A + 32
	if ci != ch {
		A = ci
		goto aa
	}
	cj = a5 + 1
	if cj != h {
		a4 = ch
		a5 = cj
		goto Z
	}
b:
	goto f
G:
	aJ = ab
	goto H
I:
	aL = aK
	goto J
g:
	*J(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 8))) = C
	goto e
L:
	*J(p.Add(a, base.MemoryEA(m, v(u(aR)), 8, 8))) = C
	goto g
P:
	if e == f {
		goto c
	}
	aV = N
	aW = e
ab:
	cG = i(*B(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4))) = cG<<8 | s | (33554432 + w<<16)
	b6 = aW + 1
	if b6 != f {
		aV = aV + 4
		aW = b6
		goto ab
	}
	goto c
Q:
	if e == f {
		goto c
	}
	ae = N
	aU = e
ac:
	cF = i(*B(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 1))))
	b4 = cF<<8 | s | (33554432 + w<<16)
	*I(p.Add(a, base.MemoryEA(m, v(u(ae+4)), 0, 4))) = b4
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4))) = b4
	b5 = aU + 1
	if b5 != f {
		ae = ae + 8
		aU = b5
		goto ac
	}
	goto c
R:
	if e == f {
		goto c
	}
	ad = N
	aT = e
ad:
	b2 = 8
	cE = i(*B(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 1))))
	cl = base.I64_extend_i32_u(cE<<(uint(b2)%32)|s|(33554432+w<<16)) * 4294967297
	*J(p.Add(a, base.MemoryEA(m, v(u(ad+b2)), 0, 8))) = cl
	*J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8))) = cl
	b3 = aT + 1
	if b3 != f {
		ad = ad + 16
		aT = b3
		goto ad
	}
	goto c
S:
	if e == f {
		goto c
	}
	x = N
	aS = e
ae:
	cD = i(*B(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 1))))
	ai = base.I64_extend_i32_u(cD<<8|s|(33554432+w<<16)) * 4294967297
	*J(p.Add(a, base.MemoryEA(m, v(u(x+24)), 0, 8))) = ai
	*J(p.Add(a, base.MemoryEA(m, v(u(x+16)), 0, 8))) = ai
	*J(p.Add(a, base.MemoryEA(m, v(u(x+8)), 0, 8))) = ai
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = ai
	b1 = aS + 1
	if b1 != f {
		x = x + 32
		aS = b1
		goto ae
	}
	goto c
V:
	if g == h {
		goto b
	}
	a2 = O
	a3 = g
af:
	cM = i(*B(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4))) = cM | (16777216 + d<<16)
	cg = a3 + 1
	if cg != h {
		a2 = a2 + 4
		a3 = cg
		goto af
	}
	goto b
W:
	if g == h {
		goto b
	}
	ag = O
	a1 = g
ag:
	cL = i(*B(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 1))))
	ce = cL | (16777216 + d<<16)
	*I(p.Add(a, base.MemoryEA(m, v(u(ag+4)), 0, 4))) = ce
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4))) = ce
	cf = a1 + 1
	if cf != h {
		ag = ag + 8
		a1 = cf
		goto ag
	}
	goto b
X:
	if g == h {
		goto b
	}
	af = O
	a0 = g
ah:
	cK = i(*B(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 1))))
	cm = base.I64_extend_i32_u(cK|(16777216+d<<16)) * 4294967297
	*J(p.Add(a, base.MemoryEA(m, v(u(af+8)), 0, 8))) = cm
	*J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8))) = cm
	cd = a0 + 1
	if cd != h {
		af = af + 16
		a0 = cd
		goto ah
	}
	goto b
Y:
	if g == h {
		goto b
	}
	z = O
	aZ = g
ai:
	cJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 1))))
	ak = base.I64_extend_i32_u(cJ|(16777216+d<<16)) * 4294967297
	*J(p.Add(a, base.MemoryEA(m, v(u(z+24)), 0, 8))) = ak
	*J(p.Add(a, base.MemoryEA(m, v(u(z+16)), 0, 8))) = ak
	*J(p.Add(a, base.MemoryEA(m, v(u(z+8)), 0, 8))) = ak
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = ak
	cc = aZ + 1
	if cc != h {
		z = z + 32
		aZ = cc
		goto ai
	}
	goto b
	goto b
}
