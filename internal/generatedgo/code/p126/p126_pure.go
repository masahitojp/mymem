package p126

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p125"
	"sync/atomic"
	p "unsafe"
)

func Fn152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, Y, Z, x, aa, n, ab, ac, ad, y, ae, af, ag, ah, ai, aj i
	var z, ak, al, am, an, A, ao, ap, aq, ar, as, B, at, C, D, f i
	var E, F, g, G, H, h, K, L, k, N, au, av, aw, ax, ay, az i
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP i
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 i
	var a6, a7, O, o, a8, a9, ba, P, bb, Q, bc, bd, be, bf, R, bg i
	var S, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv i
	var bw, bx, by, bz, b, l, bA, bB, bC, bD, T, U, q, r, V, W i
	var X, s, t, bE, w, bF, bG, c, d i
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW j
	var bX, bY, bZ, b0 j
	e = 0
	switch l1 + -82 {
	case 0:
		goto i
	case 1:
		goto j
	case 2, 3, 4, 5, 8, 11, 12, 13, 14, 17, 18, 21, 26, 27, 28, 29, 30, 31, 32, 37, 38, 39, 40, 41, 42, 43, 44, 48, 49, 50, 51, 52, 53, 54:
		d = e
		goto c
	case 6:
		goto k
	case 7:
		goto l
	case 9:
		goto m
	case 10:
		goto n
	case 15:
		goto o
	case 16:
		goto p
	case 19:
		goto q
	case 20:
		goto r
	case 22:
		goto s
	case 23:
		goto t
	case 24:
		goto u
	case 25:
		goto v
	case 33:
		goto w
	case 34:
		goto x
	case 35:
		goto y
	case 36:
		goto z
	case 45:
		goto A
	case 46:
		goto B
	case 47:
		goto C
	case 55:
		goto D
	case 56:
		goto E
	case 57:
		goto F
	default:
	}
	switch l1 + -54 {
	case 0:
		goto G
	case 1, 2, 3, 6, 7, 8, 9:
		d = e
		goto c
	case 4, 5:
		goto H
	case 10:
		goto I
	case 11:
		goto J
	default:
	}
	switch l1 + -3 {
	case 0:
		goto K
	case 1:
		goto L
	case 2:
		d = e
		goto c
	case 3:
		goto M
	default:
	}
	if l1 != 14 {
		d = e
		goto c
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	if O != 0 {
		Q = O
		goto e
	}
	o = Fn4780(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+168)) = o
	if o != 0 {
		Q = o
		goto e
	}
	Fn2571(m)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Fn2573(m, 531707, 4541, 304895)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	P = 0
	Fn2574(m, 20, 524303, P, P)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	return 0
b:
	return 1
c:
	return d
y:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4)))
	l = 0
	if b == l {
		c = l
		goto d
	}
	switch l2 + -1 {
	case 0:
		goto N
	case 1:
		goto O
	default:
		c = l
	}
d:
	d = c
	goto c
x:
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4)))
	by = Fn192(m, bx, l3)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	return by
w:
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = bw
	goto b
l:
	if l2 == 0 {
		goto P
	}
	bq = Fn191(m, 0, l0, l3)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	return bq
k:
	if l2 == 0 {
		goto Q
	}
	bm = Fn189(m, 0, l0, l3)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	return bm
j:
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	Fn4942(m, bk)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+168)) = 0
	goto b
i:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	if l2 != 0 {
		goto f
	}
	if S != 0 {
		goto f
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = bj
	goto b
E:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6+60)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = a7
	return 1
D:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4+64)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = a5
	return 1
v:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4)))
	a2 = Fn216(m, a1, l3, 1, l2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	return a2
u:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4)))
	aZ = Fn216(m, aY, l3, 0, l2)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	return aZ
t:
	aW = Fn215(m, 0, l0, l2)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	return aW
s:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4)))
	aU = Fn150(m, aT, l3, l2)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	return aU
r:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4)))
	aR = Fn548(m, l0, aQ, l3, 1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	return aR
q:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4)))
	aO = Fn552(m, aN, l3, l2, 1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	return aO
p:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4)))
	aL = Fn548(m, l0, aK, l3, 0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	return aL
o:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4)))
	aI = Fn552(m, aH, l3, l2, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	return aI
F:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 204, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 844, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 848, 4)))
	aF = Fn503(m, aB, aC, aD, aE, l2, l3)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	return aF
n:
	az = Fn509(m, l0, l0+392, l0+388, l0+400, l0+396, l0+408, l0+404, l3)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	return az
m:
	ax = Fn508(m, l0+392, l0+388, l0+400, l0+396, l0+408, l0+404, l3, l2)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	return ax
B:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 364, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = aw
	goto b
C:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 368, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = av
	goto b
I:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 368, 4))) = l3
	goto b
J:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 372, 4))) = l2
	goto b
A:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 372, 4)))
	return au
H:
	if l3 != 0 {
		goto R
	}
	return 80
G:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 332, 4))) = l3
	goto b
L:
	if l3 != 0 {
		goto S
	}
	Fn2571(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn2573(m, 531707, 4381, 304895)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	A = 0
	Fn2574(m, 20, 786690, A, A)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	return 0
z:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(al)), 12, 4))) = l2
	goto b
M:
	Fn2571(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn2573(m, 531707, 4371, 304895)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	z = 0
	Fn2574(m, 20, 786689, z, z)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	return 0
K:
	if l3 != 0 {
		goto T
	}
	Fn2571(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn2573(m, 531707, 4356, 304895)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	x = 0
	Fn2574(m, 20, 786690, x, x)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	return 0
T:
	n = Fn599(m, l3)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if n != 0 {
		goto U
	}
	Fn2571(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn2573(m, 531707, 4361, 304895)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	y = 0
	Fn2574(m, 20, 524293, y, y)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		return 0
	}
a:
	return 0
U:
	af = Fn380(m, l0, n)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto b
	}
	Fn3229(m, n)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	return 0
S:
	ap = Fn600(m, l0+392, l0+388, l0+400, l0+396, l0+408, l0+404, l3)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	return ap
R:
	if l2 == 80 {
		goto V
	}
	Fn2571(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn2573(m, 531707, 4403, 304895)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	B = 0
	Fn2574(m, 20, 325, B, B)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	return 0
V:
	C = l0 + 336
	if l1 == 59 {
		bH = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = bH
		D = 8
		bI = *J(p.Add(a, base.MemoryEA(m, v(u(l3+D)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+344)), 0, 8))) = bI
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 352, 4)))
		E = 24
		bJ = *J(p.Add(a, base.MemoryEA(m, v(u(l3+E)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(f+D)), 0, 8))) = bJ
		bK = *J(p.Add(a, base.MemoryEA(m, v(u(l3+32)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 8))) = bK
		F = 40
		bL = *J(p.Add(a, base.MemoryEA(m, v(u(l3+F)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(f+E)), 0, 8))) = bL
		bM = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = bM
		g = *I(p.Add(a, v(u(l0))+352))
		bN = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 48, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 8))) = bN
		G = 56
		bO = *J(p.Add(a, base.MemoryEA(m, v(u(l3+G)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(g+F)), 0, 8))) = bO
		bP = *J(p.Add(a, base.MemoryEA(m, v(u(l3+64)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(g+48)), 0, 8))) = bP
		bQ = *J(p.Add(a, base.MemoryEA(m, v(u(l3+72)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(g+G)), 0, 8))) = bQ
		goto b
	}
	bR = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = bR
	H = 8
	bS = *J(p.Add(a, base.MemoryEA(m, v(u(l0+344)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3+H)), 0, 8))) = bS
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 352, 4)))
	bT = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8))) = bT
	K = 24
	bU = *J(p.Add(a, base.MemoryEA(m, v(u(h+H)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3+K)), 0, 8))) = bU
	bV = *J(p.Add(a, base.MemoryEA(m, v(u(h+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3+32)), 0, 8))) = bV
	L = 40
	bW = *J(p.Add(a, base.MemoryEA(m, v(u(h+K)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3+L)), 0, 8))) = bW
	k = *I(p.Add(a, v(u(l0))+352))
	bX = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 48, 8))) = bX
	N = 56
	bY = *J(p.Add(a, base.MemoryEA(m, v(u(k+L)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3+N)), 0, 8))) = bY
	bZ = *J(p.Add(a, base.MemoryEA(m, v(u(k+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3+64)), 0, 8))) = bZ
	b0 = *J(p.Add(a, base.MemoryEA(m, v(u(k+N)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3+72)), 0, 8))) = b0
	goto b
e:
	bc = Fn4792(m, Q, l3)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Fn2573(m, 531707, 4546, 304895)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	R = 0
	Fn2574(m, 20, 524303, R, R)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	return 0
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = S
	goto b
Q:
	bo = Fn188(m, 0, l0, l3)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	return bo
P:
	bs = Fn190(m, 0, l0, l3)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	return bs
g:
	V = 0
	W = q - r
	if u(q) < u(W) {
		goto W
	}
	X = W
X:
	s = X
	t = r * 20
Y:
	if s == 0 {
		c = V
		goto d
	}
	bE = *I(p.Add(a, v(u(b))+20))
	w = bE + t
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if bF == 0 {
		goto h
	}
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(w+4)), 0, 4)))
	if bG == 0 {
		goto h
	}
	*I(p.Add(a, u(b))) = w
	c = 1
	goto d
O:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	bD = base.I32_div_s(bB-bC, i(20))
	T = bD + 1
	U = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if u(U) <= u(T) {
		c = l
		goto d
	}
	q = U
	r = T
	goto g
N:
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	q = bA
	r = 0
	goto g
W:
	X = V
	goto X
h:
	s = s + -1
	t = t + 20
	goto Y
}
func Fn512(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bB, f, Q, bC, bD, R, bE, e, c, l, az, t, w, aA, aB, T i
	var aC, bF, x, U, bG, aD, aE, aF, V, aG, W, aH, aI, y, aJ, bH i
	var aK, X, aL, z, Y, Z, aM, bI, bJ, bK, bL, aN, aO, bM, aP, aa i
	var aQ, ab, n, aR, bN, A, ac, ad, aS, bO, bP, bQ, bR, aT, aU, bS i
	var aV, ae, o, bT, q, bU, af, bV, bW, ag, aW, aX, bX, bY, bZ, b0 i
	var b1, b2, aY, b3, b4, aZ, b5, b6, a0, b7, b8, a1, b9, ca, a2, C i
	var r, ah, cb, cc, cd, D, ai, ce, aj, cf, a3, a4, cg, a5, ch, ci i
	var E, ak, cj, al, ck, a6, a7, cl, a8, cm, a9, F, ba, cn, G, am i
	var co, an, cp, bb, bc, cq, bd, be, g, bf, cr, bg, ao, bh, cs, ct i
	var s, j, ap, cu, bi, cv, bj, K, aq, cw, bk, ar, as, L, at, cx i
	var bl, bm, au, bn, bo, cy, bp, cz, bq, N, av, cA, br, cB, bs, O i
	var aw, cC, bt, bu, ax, bv, cD, P, cE, cF, bw, cG, ay, bx, cH, by i
	var bz, bA, d i
	bB = m.G0
	f = bB - 64
	m.G0 = f
	if l1 < 1 {
		goto d
	}
	if l0 == 0 {
		goto d
	}
	if l2 == 0 {
		goto d
	}
	Q = 0
	e = l0
	c = l1
	l = Q
	az = 1
	t = Q
	w = Q
e:
	aA = 1
s:
	if aA&1 == 0 {
		goto i
	}
	if c < 1 {
		goto i
	}
	aB = 9370888
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	aC = 6
	bF = i(*B(p.Add(a, base.MemoryEA(m, 9370888, 0, 1))))
	if bF == T&255 {
		aG = aB
		W = aC
		goto t
	}
	x = aB
	U = aC
u:
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	aD = bG ^ T&255*16843009
	aE = -2139062144
	if (16843008-aD|aD)&aE != aE {
		aH = x
		aI = U
		goto v
	}
	aF = x + 4
	V = U + -4
	if 3 < u(V) {
		x = aF
		U = V
		goto u
	}
	aG = aF
	W = V
t:
	if W == 0 {
		goto j
	}
	aH = aG
	aI = W
v:
	y = aH
	aJ = aI
w:
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if bH != T&255 {
		goto x
	}
	X = y
y:
	if X != 0 {
		aQ = X
		goto k
	}
	aL = 1002598
	z = aL
	Y = e
	Z = 1
z:
	aM = 0
	if Z == aM {
		aa = aM
		goto f
	}
	bI = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	bJ = Fn3556(m, bI)
	a = m.M
	bK = i(*S(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
	bL = Fn3556(m, bK)
	a = m.M
	aN = bJ - bL
	if aN != 0 {
		aa = aN
		goto f
	}
	aO = 0
	bM = i(*B(p.Add(a, u(z))))
	if bM == aO {
		aa = aO
		goto f
	}
	aP = 1
	z = z + aP
	Y = Y + aP
	Z = Z + -1
	goto z
a:
	m.G0 = f + 64
	return d
d:
	Fn2571(m)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto c
	}
	Fn2573(m, 531720, 1313, 535435)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto c
	}
	R = 0
	Fn2574(m, 20, 414, R, R)
	a = m.M
	bE = m.ExcPending
	if bE == 0 {
		d = R
		goto a
	}
c:
	return 0
A:
	d = -1
	goto a
b:
	goto A
B:
	if t != 0 {
		goto b
	}
	bA = 1
	e = e + bA
	c = c + -1
	t = bA
	goto e
C:
	if w != 0 {
		goto b
	}
	bz = 1
	e = e + bz
	c = c + -1
	w = bz
	goto e
D:
	if az&1 == 0 {
		goto b
	}
	by = 1
	e = e + by
	c = c + -1
	l = by
	az = 0
	goto e
g:
	d = 0
	goto a
l:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	b3 = *I(p.Add(a, v(u(l2))+4))
	if aY != b3 {
		goto E
	}
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	aZ = Fn3733(m, b4, aY<<1+64, 531720, 1422)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto c
	}
	if aZ == 0 {
		goto g
	}
	*I(p.Add(a, v(u(l2))+12)) = aZ
	b6 = *I(p.Add(a, v(u(l2))+4))
	*I(p.Add(a, v(u(l2))+4)) = b6 + 32
E:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4)))
	b7 = *I(p.Add(a, v(u(l2))+28))
	if a0 != b7 {
		goto F
	}
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 36, 4)))
	a1 = Fn3733(m, b8, a0<<1+64, 531720, 1433)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto c
	}
	if a1 == 0 {
		goto g
	}
	*I(p.Add(a, v(u(l2))+36)) = a1
	ca = *I(p.Add(a, v(u(l2))+28))
	*I(p.Add(a, v(u(l2))+28)) = ca + 32
F:
	if 63 < c {
		goto b
	}
	if c == 0 {
		goto G
	}
	base.MemoryCopy(m, f, e, c)
G:
	a2 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f+c)), 0, 1))) = b(a2)
	C = *I(p.Add(a, u(l2)))
	r = 16
	ah = a2
H:
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 848, 4)))
	if u(cb) <= u(ah) {
		goto m
	}
	cc = *I(p.Add(a, v(u(C))+844))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(cc+r+-16)), 0, 4)))
	D = cd
	ai = f
I:
	ce = i(*S(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	aj = Fn3556(m, ce)
	a = m.M
	cf = i(*S(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))))
	a3 = Fn3556(m, cf)
	a = m.M
	if aj != a3 {
		a5 = a3
		goto J
	}
	a4 = 1
	cg = i(*B(p.Add(a, u(D))))
	if cg != 0 {
		D = D + a4
		ai = ai + a4
		goto I
	}
	a5 = aj
J:
	if aj-a5 == 0 {
		goto n
	}
	ch = *I(p.Add(a, v(u(C))+844))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(ch+r+-12)), 0, 4)))
	E = ci
	ak = f
K:
	cj = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	al = Fn3556(m, cj)
	a = m.M
	ck = i(*S(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 1))))
	a6 = Fn3556(m, ck)
	a = m.M
	if al != a6 {
		a8 = a6
		goto L
	}
	a7 = 1
	cl = i(*B(p.Add(a, u(E))))
	if cl != 0 {
		E = E + a7
		ak = ak + a7
		goto K
	}
	a8 = al
L:
	if al-a8 == 0 {
		goto n
	}
	r = r + 40
	ah = ah + 1
	goto H
i:
	if c == 0 {
		goto b
	}
	goto l
k:
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 1))))
	switch ab + -42 {
	case 0:
		goto B
	case 1, 2, 4:
		goto M
	case 3:
		goto C
	case 5:
		goto b
	default:
	}
	if ab == 58 {
		goto b
	}
	if ab == 63 {
		goto D
	}
M:
	n = -16
N:
	if n != 0 {
		goto O
	}
	aA = 0
	goto s
j:
	X = 0
	goto y
x:
	aK = aJ + -1
	if aK != 0 {
		y = y + 1
		aJ = aK
		goto w
	}
	goto j
P:
	if aa != 0 {
		goto l
	}
	aQ = aL
	goto k
f:
	goto P
O:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(k[0]))), 0, 4)))
	bN = Fn9478(m, aR)
	a = m.M
	if c != bN {
		goto o
	}
	A = aR
	ac = e
	ad = c
Q:
	aS = 0
	if ad == aS {
		ae = aS
		goto h
	}
	bO = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	bP = Fn3556(m, bO)
	a = m.M
	bQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))))
	bR = Fn3556(m, bQ)
	a = m.M
	aT = bP - bR
	if aT != 0 {
		ae = aT
		goto h
	}
	aU = 0
	bS = i(*B(p.Add(a, u(A))))
	if bS == aU {
		ae = aU
		goto h
	}
	aV = 1
	A = A + aV
	ac = ac + aV
	ad = ad + -1
	goto Q
o:
	n = n + 8
	goto N
R:
	if ae != 0 {
		goto o
	}
	if l|w != 0 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(k[1]))), 0, 4)))
	bT = Fn9478(m, o)
	a = m.M
	q = Fn3730(m, bT+2, 531720, 1376)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto c
	}
	if q == 0 {
		goto g
	}
	af = 0
	if t == af {
		ag = af
		goto p
	}
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if bV == 42 {
		ag = af
		goto p
	}
	bW = 42
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(bW)
	ag = 1
p:
	aW = q + ag
	aX = Fn9478(m, o)
	a = m.M
	if aX == 0 {
		goto S
	}
	base.MemoryCopy(m, aW, o, aX)
S:
	bX = Fn9478(m, o)
	a = m.M
	bY = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aW+bX)), 0, 1))) = b(bY)
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 4)))
	*J(p.Add(a, v(u(l2))+40)) = 4294967297
	b0 = Fn1588(m, q, 47, 1, 126, l2)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l2))+44)) = bZ
	*I(p.Add(a, v(u(l2))+40)) = 0
	Fn3734(m, q, 531720, 1401)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto c
	}
	d = b0
	goto a
h:
	goto R
q:
	bf = *I(p.Add(a, u(l2)))
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 848, 4)))
	bg = cr + 1
	ao = 16
T:
	bh = bg + -1
	if bh == 0 {
		d = l
		goto a
	}
	cs = *I(p.Add(a, v(u(bf))+844))
	ct = i(*H(p.Add(a, base.MemoryEA(m, v(u(cs+ao)), 0, 2))))
	if ct != g {
		bg = bh
		ao = ao + 40
		goto T
	}
	s = *I(p.Add(a, v(u(l2))+8))
	if w == 0 {
		goto U
	}
	j = 0
	ap = 2
V:
	if s == j {
		d = 1
		goto a
	}
	cu = *I(p.Add(a, v(u(l2))+12))
	bi = cu + ap
	cv = i(*H(p.Add(a, base.MemoryEA(m, v(u(bi+-2)), 0, 2))))
	if cv != g {
		goto W
	}
	bj = s + -1
	K = bi
	aq = j
X:
	if u(bj) <= u(aq) {
		goto Y
	}
	cw = i(*H(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(K+-2)), 0, 2))) = h(cw)
	K = K + 2
	aq = aq + 1
	goto X
m:
	F = -64
Z:
	ba = F + 8
	if ba == 0 {
		d = l
		goto a
	}
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(F+i(k[2]))), 0, 4)))
	G = f
	am = cn
aa:
	co = i(*S(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	an = Fn3556(m, co)
	a = m.M
	cp = i(*S(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 1))))
	bb = Fn3556(m, cp)
	a = m.M
	if an != bb {
		bd = bb
		goto ab
	}
	bc = 1
	cq = i(*B(p.Add(a, u(G))))
	if cq != 0 {
		G = G + bc
		am = am + bc
		goto aa
	}
	bd = an
ab:
	if an-bd != 0 {
		F = ba
		goto Z
	}
	be = i(*H(p.Add(a, base.MemoryEA(m, v(u(F+i(k[3]))), 0, 2))))
	if be == 0 {
		d = l
		goto a
	}
	g = be
	goto q
ac:
	cm = *I(p.Add(a, v(u(C))+844))
	a9 = i(*H(p.Add(a, base.MemoryEA(m, v(u(cm+r)), 0, 2))))
	if a9 != 0 {
		g = a9
		goto q
	}
	goto m
n:
	goto ac
ad:
	P = 1
	*I(p.Add(a, v(u(l2))+8)) = s + P
	*H(p.Add(a, base.MemoryEA(m, v(u(bt+s<<(uint(P)%32))), 0, 2))) = h(g)
	cE = *I(p.Add(a, v(u(l2))+24))
	cF = *I(p.Add(a, v(u(l2))+20))
	bw = cE + cF<<2
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 0, 4)))
	*I(p.Add(a, u(bw))) = cG + P
	if t == 0 {
		d = P
		goto a
	}
	ay = 1
	bx = *I(p.Add(a, v(u(l2))+32))
	*I(p.Add(a, v(u(l2))+32)) = bx + ay
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 36, 4)))
	*H(p.Add(a, base.MemoryEA(m, v(u(cH+bx<<(uint(ay)%32))), 0, 2))) = h(g)
	d = ay
	goto a
r:
	d = 1
	goto a
U:
	bt = *I(p.Add(a, v(u(l2))+12))
	bu = s + 1
	ax = bt
ae:
	bv = bu + -1
	if bv == 0 {
		goto ad
	}
	cD = i(*H(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 2))))
	if cD != g {
		bu = bv
		ax = ax + 2
		goto ae
	}
	goto r
W:
	j = j + 1
	ap = ap + 2
	goto V
Y:
	*I(p.Add(a, v(u(l2))+8)) = bj
	bk = *I(p.Add(a, v(u(l2))+20))
	ar = 0
	as = ar
	L = ar
	at = ar
af:
	if bk != L {
		goto ag
	}
	bn = as
	bo = bk
ah:
	if u(j) < u(bn) {
		goto ai
	}
	cy = *I(p.Add(a, v(u(l2))+24))
	bp = cy + bo<<2
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 4)))
	*I(p.Add(a, u(bp))) = cz + -1
ai:
	bq = *I(p.Add(a, v(u(l2))+32))
	N = 0
	av = 2
aj:
	if bq == N {
		d = 1
		goto a
	}
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 36, 4)))
	br = cA + av
	cB = i(*H(p.Add(a, base.MemoryEA(m, v(u(br+-2)), 0, 2))))
	if cB != g {
		goto ak
	}
	bs = bq + -1
	O = br
	aw = N
al:
	if u(bs) <= u(aw) {
		goto am
	}
	cC = i(*H(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(O+-2)), 0, 2))) = h(cC)
	O = O + 2
	aw = aw + 1
	goto al
an:
	as = au
	L = L + 1
	at = at + 4
	goto af
ag:
	cx = *I(p.Add(a, v(u(l2))+24))
	bl = cx + at
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 4)))
	au = bm + as
	if u(au) <= u(j) {
		goto an
	}
	*I(p.Add(a, u(bl))) = bm + -1
	bn = au
	bo = L
	goto ah
ak:
	N = N + 1
	av = av + 2
	goto aj
am:
	*I(p.Add(a, v(u(l2))+32)) = bs
	goto r
}
func Fn7911(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, bK, bL, bM, bN, bO, bP, ax, aa, ab, ay, az, l, bQ, bR, bS j
	var bT, aA, aB, A, aC, aD, n, bU, bV, bW, bX, aE, aF, C, N, O j
	var bY, bZ, aG, P, Q, f, d, aH, aI, aJ, aK, aL, aM, aN, o, b0 j
	var b1, b2, b3, aO, ac, ad, aP, aQ, ae, aR, b4, aS, aT, af, D, ag j
	var aU, aV, aW, aX, aY, q, b5, b6, b7, b8, aZ, ah, ai, a0, a1, aj j
	var a2, b9, a3, a4, g, R, S, ca, cb, a5, T, U, h, k, ak, a6 j
	var a7, cc, cd, al, a8, a9, ba, ce, cf, cg j
	var r, bb, am, e, bc, an, s, ch, V, ao, bd, W, X, t, w, be i
	var bf, bg, ap, bh, E, bi, F, bj, bk, bl, bm, bn, bo, bp, bq, br i
	var bs, bt, Y, bu, G, bv, x, bw, bx, aq, by, ar, H, K, bz, y i
	var bA, bB, as, bC, bD, bE, ci, bF, bG, cj, bH, at, z, bI, au, L i
	var av, bJ, aw, Z i
	_, _ = ci, cj
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	bK = *J(p.Add(a, base.MemoryEA(m, v(u(l2+-8)), 0, 8)))
	if v(c) < v(bK) {
		goto i
	}
	r = l1 + 8
j:
	if u(l2) <= u(r) {
		e = r
		goto d
	}
	bL = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	if v(bL) <= v(c) {
		r = r + 8
		goto j
	}
	e = r
d:
	if u(l2) <= u(e) {
		s = l2
		goto k
	}
	bc = l2
l:
	an = bc + -8
	bN = *J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8)))
	if v(c) < v(bN) {
		bc = an
		goto l
	}
	s = an
k:
	ch = base.B2i32(u(s) <= u(e))
	if u(s) <= u(e) {
		V = e
		goto m
	}
	bO = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	bP = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(a, u(e))) = bP
	*J(p.Add(a, u(s))) = bO
	V = e + 8
m:
	ao = s + -8
	bd = ao - V
	if bd < 1009 {
		goto n
	}
	ax = 0
	W = V
	aa = ax
	X = ao
	ab = ax
o:
	if aa != 0 {
		A = aa
		goto p
	}
	ay = 0
	t = W
	az = ay
	l = ay
q:
	bQ = *J(p.Add(a, base.MemoryEA(m, v(u(t+24)), 0, 8)))
	bR = *J(p.Add(a, base.MemoryEA(m, v(u(t+16)), 0, 8)))
	bS = *J(p.Add(a, base.MemoryEA(m, v(u(t+8)), 0, 8)))
	bT = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	aA = base.I64_extend_i32_u(base.B2i32(v(c) <= v(bQ)))<<(uint(l+3)%64) | (base.I64_extend_i32_u(base.B2i32(v(c) <= v(bR)))<<(uint(l+2)%64) | (base.I64_extend_i32_u(base.B2i32(v(c) <= v(bS)))<<(uint(l+1)%64) | (base.I64_extend_i32_u(base.B2i32(v(c) <= v(bT)))<<(uint(l)%64) | az)))
	aB = l + 4
	if aB != 64 {
		t = t + 32
		az = aA
		l = aB
		goto q
	}
	A = aA
p:
	if ab != 0 {
		C = ab
		goto r
	}
	aC = 0
	w = X
	aD = aC
	n = aC
s:
	bU = *J(p.Add(a, base.MemoryEA(m, v(u(w+-24)), 0, 8)))
	bV = *J(p.Add(a, base.MemoryEA(m, v(u(w+-16)), 0, 8)))
	bW = *J(p.Add(a, base.MemoryEA(m, v(u(w+-8)), 0, 8)))
	bX = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	aE = base.I64_extend_i32_u(base.B2i32(v(bU) < v(c)))<<(uint(n+3)%64) | (base.I64_extend_i32_u(base.B2i32(v(bV) < v(c)))<<(uint(n+2)%64) | (base.I64_extend_i32_u(base.B2i32(v(bW) < v(c)))<<(uint(n+1)%64) | (base.I64_extend_i32_u(base.B2i32(v(bX) < v(c)))<<(uint(n)%64) | aD)))
	aF = n + 4
	if aF != 64 {
		w = w + -32
		aD = aE
		n = aF
		goto s
	}
	C = aE
r:
	if A == 0 {
		f = A
		d = C
		goto a
	}
	if C == 0 {
		f = A
		d = C
		goto a
	}
	N = A
	O = C
t:
	be = 3
	bf = W + base.I32_wrap_i64(base.I64_ctz(N))<<(uint(be)%32)
	bY = *J(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 8)))
	bg = X - base.I32_wrap_i64(base.I64_ctz(O))<<(uint(be)%32)
	bZ = *J(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 8)))
	*J(p.Add(a, u(bf))) = bZ
	*J(p.Add(a, u(bg))) = bY
	aG = -1
	P = (N + aG) & N
	Q = (O + aG) & O
	if Q == 0 {
		f = P
		d = Q
		goto a
	}
	if P != 0 {
		N = P
		O = Q
		goto t
	}
	f = P
	d = Q
a:
	ap = base.B2i32(d == 0)
	if d == 0 {
		goto u
	}
	bh = 0
v:
	E = X + bh
	if f == 0 {
		goto w
	}
	bi = 0
x:
	F = W + bi
	bj = E - F
	if 1008 < bj {
		W = F
		aa = f
		X = E
		ab = d
		goto o
	}
	bk = bj >> 3
	if f|d == 0 {
		bn = bk
		bo = ap
		bp = F
		bq = E
		aH = d
		goto e
	}
	bl = bk + -63
	bm = 64
	if f == 0 {
		bt = ap
		Y = F
		bu = E
		aI = d
		G = bl
		bv = bm
		goto f
	}
	by = ap
	ar = F
	D = f
	H = E
	ag = d
	K = bl
	bz = bm
y:
	if by == 0 {
		g = ag
		goto b
	}
	if K < 1 {
		g = ag
		goto b
	}
	aU = base.I64_extend_i32_u(K)
	aV = aU & 3
	if 4 <= u(K) {
		goto z
	}
	aW = 0
	bB = H
	ai = aW
	a0 = aW
A:
	if aV == 0 {
		g = ai
		goto b
	}
	as = bB
	a1 = ai
	aj = a0
	a2 = aV
B:
	b9 = *J(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 8)))
	a3 = base.I64_extend_i32_u(base.B2i32(v(b9) < v(c)))<<(uint(aj)%64) | a1
	a4 = a2 + -1
	if a4 != 0 {
		as = as + -8
		a1 = a3
		aj = aj + 1
		a2 = a4
		goto B
	}
	g = a3
b:
	if D == 0 {
		h = D
		k = g
		goto c
	}
	if g == 0 {
		h = D
		k = g
		goto c
	}
	R = D
	S = g
C:
	bC = 3
	bD = ar + base.I32_wrap_i64(base.I64_ctz(R))<<(uint(bC)%32)
	ca = *J(p.Add(a, base.MemoryEA(m, v(u(bD)), 0, 8)))
	bE = H - base.I32_wrap_i64(base.I64_ctz(S))<<(uint(bC)%32)
	cb = *J(p.Add(a, base.MemoryEA(m, v(u(bE)), 0, 8)))
	*J(p.Add(a, u(bD))) = cb
	*J(p.Add(a, u(bE))) = ca
	a5 = -1
	T = (R + a5) & R
	U = (S + a5) & S
	if U == 0 {
		h = T
		k = U
		goto c
	}
	if T != 0 {
		R = T
		S = U
		goto C
	}
	h = T
	k = U
c:
	ci = base.B2i32(k == 0)
	if k == 0 {
		goto D
	}
	bF = 0
E:
	bG = H - bF<<3
	cj = base.B2i32(h == 0)
	if h == 0 {
		goto F
	}
	bH = 0
G:
	at = ar + bH<<3
	if h == 0 {
		goto H
	}
	z = bG
	ak = h
I:
	a6 = -1
	bI = base.I32_wrap_i64(base.I64_clz(ak)) ^ 63
	a7 = ak & (a6<<(uint(base.I64_extend_i32_u(bI))%64) ^ a6)
	au = at + bI<<3
	if z == au {
		goto J
	}
	cc = *J(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 8)))
	cd = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, u(au))) = cd
	*J(p.Add(a, u(z))) = cc
J:
	if base.B2i32(a7 == 0) == 0 {
		z = z + -8
		ak = a7
		goto I
	}
	aw = z + 0
g:
	Z = aw + -8
	if l1 == Z {
		goto K
	}
	cg = *J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8)))
	*J(p.Add(a, u(l1))) = cg
K:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = Z
	*J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8))) = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(ch)
	return
i:
	bb = l1
L:
	am = bb + 8
	bM = *J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8)))
	if v(bM) <= v(c) {
		bb = am
		goto L
	}
	e = am
	goto d
f:
	if 1 <= G {
		goto M
	}
	af = 0
h:
	by = bt
	ar = Y
	D = af
	H = bu
	ag = aI
	K = bv
	bz = G
	goto y
e:
	br = bn + 1
	bs = base.I32_div_s(br, i(2))
	bt = bo
	Y = bp
	bu = bq
	aI = aH
	G = bs
	bv = br - bs
	goto f
n:
	bn = bd >> 3
	bo = 1
	bp = V
	bq = ao
	aH = 0
	goto e
u:
	bh = -512
	goto v
w:
	bi = 512
	goto x
M:
	aJ = base.I64_extend_i32_u(G)
	aK = aJ & 3
	if 4 <= u(G) {
		goto N
	}
	aL = 0
	bx = Y
	ad = aL
	aP = aL
O:
	if aK == 0 {
		af = ad
		goto h
	}
	aq = bx
	aQ = ad
	ae = aP
	aR = aK
P:
	b4 = *J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8)))
	aS = base.I64_extend_i32_u(base.B2i32(v(c) <= v(b4)))<<(uint(ae)%64) | aQ
	aT = aR + -1
	if aT != 0 {
		aq = aq + 8
		aQ = aS
		ae = ae + 1
		aR = aT
		goto P
	}
	af = aS
	goto h
N:
	aM = 0
	x = Y
	aN = aM
	o = aM
Q:
	b0 = *J(p.Add(a, base.MemoryEA(m, v(u(x+24)), 0, 8)))
	b1 = *J(p.Add(a, base.MemoryEA(m, v(u(x+16)), 0, 8)))
	b2 = *J(p.Add(a, base.MemoryEA(m, v(u(x+8)), 0, 8)))
	b3 = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	aO = base.I64_extend_i32_u(base.B2i32(v(c) <= v(b0)))<<(uint(o+3)%64) | (base.I64_extend_i32_u(base.B2i32(v(c) <= v(b1)))<<(uint(o+2)%64) | (base.I64_extend_i32_u(base.B2i32(v(c) <= v(b2)))<<(uint(o+1)%64) | (base.I64_extend_i32_u(base.B2i32(v(c) <= v(b3)))<<(uint(o)%64) | aN)))
	bw = x + 32
	ac = o + 4
	if ac != aJ&2147483644 {
		x = bw
		aN = aO
		o = ac
		goto Q
	}
	bx = bw
	ad = aO
	aP = ac
	goto O
z:
	aX = 0
	y = H
	aY = aX
	q = aX
R:
	b5 = *J(p.Add(a, base.MemoryEA(m, v(u(y+-24)), 0, 8)))
	b6 = *J(p.Add(a, base.MemoryEA(m, v(u(y+-16)), 0, 8)))
	b7 = *J(p.Add(a, base.MemoryEA(m, v(u(y+-8)), 0, 8)))
	b8 = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	aZ = base.I64_extend_i32_u(base.B2i32(v(b5) < v(c)))<<(uint(q+3)%64) | (base.I64_extend_i32_u(base.B2i32(v(b6) < v(c)))<<(uint(q+2)%64) | (base.I64_extend_i32_u(base.B2i32(v(b7) < v(c)))<<(uint(q+1)%64) | (base.I64_extend_i32_u(base.B2i32(v(b8) < v(c)))<<(uint(q)%64) | aY)))
	bA = y + -32
	ah = q + 4
	if ah != aU&2147483644 {
		y = bA
		aY = aZ
		q = ah
		goto R
	}
	bB = bA
	ai = aZ
	a0 = ah
	goto A
D:
	bF = K
	goto E
F:
	bH = bz
	goto G
H:
	if k == 0 {
		aw = at
		goto g
	}
	L = at
	al = k
S:
	a8 = -1
	a9 = base.I64_clz(al)
	ba = al & (a8<<(uint(a9^63)%64) ^ a8)
	av = bG + -504 + base.I32_wrap_i64(a9)<<3
	if L == av {
		goto T
	}
	ce = *J(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 8)))
	cf = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
	*J(p.Add(a, u(av))) = cf
	*J(p.Add(a, u(L))) = ce
T:
	bJ = L + 8
	if base.B2i32(ba == 0) == 0 {
		L = bJ
		al = ba
		goto S
	}
	aw = bJ
	goto g
}
func Fn8230(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aP, c, am, aQ, an, aR, aS, aT, ao, aU, ap, T, aV, aW, aX, aY i
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, V, l, g, r, s, a9 i
	var ba, bb, bc, aq, bd, be, ar, d, C, W, bf, bg, bh, bi, as, bj i
	var bk, X, n, bl, Y, y, bm, bn, Z, bo, bp, at, bq, br, au, D i
	var bs, H, bt, aa, bu, bv, bw, bx, av, by, bz, bA, ab, e, h, aw i
	var bB, bC, bD, bE, bF, bG, ac, ax, bH, bI, K, t, ay, bJ, az, L i
	var bK, aA, N, bL, aB, O, bM, E, o, q, bN, P, ad, bO, aC, aD i
	var aE, ae, af, Q, z, A, R, aF, bP, aG, ag, aH, ah, bQ, bR, ai i
	var aI, aJ, bS, bT, bU, bV, bW, f, w, x, F, bX, aj, ak, bY, bZ i
	var b0, b1, aK, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce i
	var aL, cf, cg, aM, ch, ci, cj, ck, aN, cl, cm, aO, al, G, cn, co i
	var cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA i
	var cB, cC, cD j
	_, _, _, _, _, _, _, _, _, _ = aQ, aY, a1, a3, a5, bm, bs, bu, bV, bY
	aP = m.G0
	c = aP - 64
	m.G0 = c
	am = 28
	aQ = Fn8422(m, c+am, l3+am)
	a = m.M
	an = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = 17640416
	aR = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640416), 4)))))
	if aR == -1 {
		goto s
	}
	*I(p.Add(a, v(u(c))+32)) = c + 60
	*I(p.Add(a, v(u(c))+16)) = c + 32
	Fn7918(m, 17640416, c+16, 3642)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto e
	}
s:
	aT = *I(p.Add(a, base.MemoryEA(m, 4, 17640416, 4)))
	ao = aT + -1
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 12, 4)))
	ap = *I(p.Add(a, v(u(an))+8))
	if u((aU-ap)>>2) <= u(ao) {
		goto t
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(ap+ao<<2)), 0, 4)))
	if T != 0 {
		goto u
	}
t:
	Fn8163(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	a3 = Fn8423(m, c+28)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+16)) = 0
	a5 = Fn7960(m, c+16, 10, 0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *I(p.Add(a, v(u(c))+16))
	a8 = i(*S(p.Add(a, v(u(c))+27)))
	if a8 < 0 {
		goto w
	}
	V = c + 16
x:
	l = l1
	g = l2
	r = V
	s = V
k:
	if l != 0 {
		goto y
	}
	d = 0
	C = 1
l:
	if g != 0 {
		goto z
	}
	W = 0
	if C == W {
		n = W
		goto g
	}
	f = W
	w = r
	x = s
b:
	F = w - x
	bX = *I(p.Add(a, v(u(c))+20))
	aj = i(*S(p.Add(a, v(u(c))+27)))
	if aj < 0 {
		goto A
	}
	ak = aj
B:
	if u(F) <= u(ak) {
		goto C
	}
	bY = Fn7960(m, c+16, F-ak, 0)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
D:
	b3 = i(*S(p.Add(a, v(u(c))+27)))
	b4 = *I(p.Add(a, v(u(c))+16))
	b5 = base.AtomicLoad32_8u(m, i(0), i(17640228))
	if b5&1 != 0 {
		goto m
	}
	b6 = Fn8947(m, 17640228)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if b6 == 0 {
		goto m
	}
	b8 = Fn9273(m, 2147483647, 1005282, 0)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto E
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 17640224, 4))) = b8
	Fn8949(m, 17640228)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
m:
	cd = 0
	ce = *I(p.Add(a, base.MemoryEA(m, 0, 17640224, 4)))
	*I(p.Add(a, u(c))) = l5
	if b3 < cd {
		goto F
	}
	aL = c + 16
G:
	cf = Fn8231(m, aL, ce, 253055, c)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	aM = 1
	if cf == aM {
		goto H
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = 4
H:
	if d != 0 {
		goto I
	}
	al = 0
	G = aM
n:
	if f != 0 {
		goto J
	}
	if G != 0 {
		goto h
	}
i:
	cy = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < cy {
		goto K
	}
	cz = *I(p.Add(a, v(u(c))+16))
	cA = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, cz, cA&2147483647)
	a = m.M
K:
	m.G0 = c + 64
	return al
e:
	a0 = i(m.ExcTag)
	cB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a1 = Fn8423(m, c+28)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto f
	}
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(cB)
		m.ExcPending = 1
	}
f:
	return 0
u:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 32, 4)))
	aY = m.T0[aX].(func(*base.Module, i, i, i, i) i)(m, T, 9688016, 9688042, c+32)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto e
	}
	goto v
h:
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, u(l4))) = cx | 2
	goto i
o:
	if G^base.B2i32(cr == -1) != 0 {
		goto i
	}
	goto h
a:
	ct = i(m.ExcTag)
	cD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cu = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < cu {
		goto L
	}
	cv = *I(p.Add(a, v(u(c))+16))
	cw = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, cv, cw&2147483647)
	a = m.M
L:
	{
		m.ExcTag = u(ct)
		m.ExcVals[0] = v(cD)
		m.ExcPending = 1
	}
	goto f
w:
	V = a7
	goto x
y:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	if a9 != ba {
		d = l
		C = 0
		goto l
	}
	bb = *I(p.Add(a, u(l)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 36, 4)))
	aq = m.T0[bc].(func(*base.Module, i) i)(m, l)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = base.B2i32(aq == -1)
	if aq == -1 {
		goto M
	}
	ar = l
N:
	d = ar
	C = be
	goto l
M:
	ar = 0
	goto N
g:
	bl = *I(p.Add(a, v(u(c))+20))
	Y = i(*S(p.Add(a, v(u(c))+27)))
	if Y < 0 {
		goto O
	}
	y = Y
P:
	if r != s+y {
		e = r
		h = s
		goto Q
	}
	if y < 1 {
		goto R
	}
	bm = Fn7960(m, c+16, y, 0)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
S:
	br = *I(p.Add(a, v(u(c))+24))
	au = br&2147483647 + -1
	D = i(*S(p.Add(a, v(u(c))+27)))
	bs = base.B2i32(D < 0)
	if D < 0 {
		goto T
	}
	H = 10
U:
	bt = *I(p.Add(a, v(u(c))+20))
	if D < 0 {
		goto V
	}
	aa = D
W:
	if u(H) <= u(aa) {
		goto X
	}
	bu = Fn7960(m, c+16, H-aa, 0)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
Y:
	bz = *I(p.Add(a, v(u(c))+16))
	bA = i(*S(p.Add(a, v(u(c))+27)))
	if bA < 0 {
		goto Z
	}
	ab = c + 16
aa:
	e = ab + y
	h = ab
Q:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if aw != bB {
		goto ab
	}
	bC = *I(p.Add(a, u(d)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 36, 4)))
	bE = m.T0[bD].(func(*base.Module, i) i)(m, d)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	ac = bE
ac:
	if e != h {
		goto p
	}
	ax = ac & 255
	bH = i(*B(p.Add(a, v(u(c))+56)))
	if ax != bH {
		goto ad
	}
	ai = 43
q:
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(ai)
	aI = e + 1
	aJ = *I(p.Add(a, v(u(d))+12))
	bS = *I(p.Add(a, v(u(d))+16))
	if aJ != bS {
		goto ae
	}
	bT = *I(p.Add(a, u(d)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 40, 4)))
	bV = m.T0[bU].(func(*base.Module, i) i)(m, d)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	l = d
	g = n
	r = aI
	s = h
	goto k
z:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if bf == bg {
		goto af
	}
	if C == 0 {
		f = g
		w = r
		x = s
		goto b
	}
	n = g
	goto g
af:
	bh = *I(p.Add(a, u(g)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 36, 4)))
	as = m.T0[bi].(func(*base.Module, i) i)(m, g)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = base.B2i32(as == -1)
	if as == -1 {
		goto ag
	}
	X = g
ah:
	if C == bk {
		f = X
		w = r
		x = s
		goto b
	}
	n = X
	goto g
ag:
	X = 0
	goto ah
O:
	y = bl
	goto P
R:
	Z = y << 1
	if -1 < Y {
		goto ai
	}
	*I(p.Add(a, v(u(c))+20)) = Z
	bo = *I(p.Add(a, v(u(c))+16))
	at = bo
aj:
	bq = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(at+Z)), 0, 1))) = b(bq)
	goto S
ai:
	bp = Z & 126
	*B(p.Add(a, v(u(c))+27)) = b(bp)
	at = c + 16
	goto aj
X:
	if -1 < D {
		goto ak
	}
	*I(p.Add(a, v(u(c))+20)) = au
	bw = *I(p.Add(a, v(u(c))+16))
	av = bw
al:
	by = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(av+H)), 0, 1))) = b(by)
	goto Y
T:
	H = au
	goto U
V:
	aa = bt
	goto W
ak:
	bx = 10
	*B(p.Add(a, v(u(c))+27)) = b(bx)
	av = c + 16
	goto al
Z:
	ab = bz
	goto aa
ab:
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 1))))
	ac = bG
	goto ac
p:
	K = c + 32
	t = base.I32_extend8_s(ac)
	ay = 26
	if K&3 == 0 {
		goto am
	}
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	if bJ != t&255 {
		goto an
	}
	z = K
	A = ay
c:
	R = z
	aF = A
ao:
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))))
	if bP != t&255 {
		goto ap
	}
	ag = R
aq:
	if ag != 0 {
		goto ar
	}
	aH = c + 58
as:
	ah = aH - (c + 32)
	if 23 < ah {
		f = n
		w = e
		x = h
		goto b
	}
	if ah < 22 {
		goto at
	}
	if e == h {
		f = n
		w = e
		x = h
		goto b
	}
	if 2 < e-h {
		f = n
		w = e
		x = h
		goto b
	}
	bQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+-1)), 0, 1))))
	if bQ != 48 {
		f = n
		w = e
		x = h
		goto b
	}
at:
	bR = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah+i(k[4]))), 0, 1))))
	ai = bR
	goto q
ad:
	bI = i(*B(p.Add(a, v(u(c))+57)))
	if ax != bI {
		goto p
	}
	ai = 45
	goto q
j:
	ag = 0
	goto aq
d:
	if E == 0 {
		goto j
	}
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if bN == t&255 {
		af = o
		Q = q
		goto r
	}
	if u(q) < 4 {
		af = o
		Q = q
		goto r
	}
	P = o
	ad = q
au:
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	aC = bO ^ t&255*16843009
	aD = -2139062144
	if (16843008-aC|aC)&aD != aD {
		z = P
		A = ad
		goto c
	}
	aE = P + 4
	ae = ad + -4
	if 3 < u(ae) {
		P = aE
		ad = ae
		goto au
	}
	af = aE
	Q = ae
r:
	if Q == 0 {
		goto j
	}
	z = af
	A = Q
	goto c
am:
	E = 1
	o = K
	q = ay
	goto d
an:
	az = 25
	L = c + 33
	if L&3 == 0 {
		E = 1
		o = L
		q = az
		goto d
	}
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	if bK == t&255 {
		z = L
		A = az
		goto c
	}
	aA = 24
	N = c + 34
	if N&3 == 0 {
		E = 1
		o = N
		q = aA
		goto d
	}
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	if bL == t&255 {
		z = N
		A = aA
		goto c
	}
	aB = 23
	O = c + 35
	if O&3 == 0 {
		E = 1
		o = O
		q = aB
		goto d
	}
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	if bM == t&255 {
		z = O
		A = aB
		goto c
	}
	E = 1
	o = c + 36
	q = 22
	goto d
ap:
	aG = aF + -1
	if aG != 0 {
		R = R + 1
		aF = aG
		goto ao
	}
	goto j
ar:
	aH = ag
	goto as
ae:
	*I(p.Add(a, v(u(d))+12)) = aJ + 1
	l = d
	g = n
	r = aI
	s = h
	goto k
C:
	if -1 < aj {
		goto av
	}
	*I(p.Add(a, v(u(c))+20)) = F
	b0 = *I(p.Add(a, v(u(c))+16))
	aK = b0
aw:
	b2 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aK+F)), 0, 1))) = b(b2)
	goto D
A:
	ak = bX
	goto B
av:
	b1 = F & 127
	*B(p.Add(a, v(u(c))+27)) = b(b1)
	aK = c + 16
	goto aw
E:
	ca = i(m.ExcTag)
	cC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn8950(m, 17640228)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	{
		m.ExcTag = u(ca)
		m.ExcVals[0] = v(cC)
		m.ExcPending = 1
	}
	goto a
F:
	aL = b4
	goto G
I:
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if ch != ci {
		al = d
		G = 0
		goto n
	}
	cj = *I(p.Add(a, u(d)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(cj)), 36, 4)))
	aN = m.T0[ck].(func(*base.Module, i) i)(m, d)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = base.B2i32(aN == -1)
	if aN == -1 {
		goto ax
	}
	aO = d
ay:
	al = aO
	G = cm
	goto n
ax:
	aO = 0
	goto ay
J:
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	co = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	if cn == co {
		goto az
	}
	if G == 0 {
		goto h
	}
	goto i
az:
	cp = *I(p.Add(a, u(f)))
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(cp)), 36, 4)))
	cr = m.T0[cq].(func(*base.Module, i) i)(m, f)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto o
	goto o
}
func Fn13901(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aH, c, e, k, ad, ae, aI, aJ, D, aK, aL, aM, af, E, aN, U i
	var aO, aP, aQ, f, aR, aS, F, ag, ah, G, aT, aU, ai, aV, aW, aX i
	var aY, V, aZ, aj, a0, a1, a2, a3, ak, o, K, a4, W, a5, a6, a7 i
	var d, L, a8, a9, ba, bb, bc, bd, al, am, be, N, an, ao, O, bf i
	var bg, ap, bh, g, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt i
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD, aq, t, q, w, ar, P i
	var X, as, bE, bF, at, r, au, x, y, bG, bH, av, Y, aw, Z, bI i
	var bJ, z, A, Q, R, ax, l, bK, s, bL, ay, S, bM, bN, aa, C i
	var az, T, bO, bP, aA, aB, bQ, aC, bR, bS, aD, aE, aF, aG, ab i
	var ac, bT, bU, n, bV, bW, bX, bY j
	_, _, _, _ = aX, a2, bC, bK
	aH = m.G0
	c = aH - 64
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 300, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 224, 4)))
	if l4 != 0 {
		o = k
		goto b
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	if ad == ae {
		o = k
		goto b
	}
	aI = *I(p.Add(a, u(k)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	D = ad
h:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aI+aJ<<2+i(u(D)>>6)&67108860)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK+D&255<<2)), 0, 4)))
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(aL)), 111, 1))))
	if aM&16 != 0 {
		goto i
	}
	af = D + 1
	if ae != af {
		D = af
		goto h
	}
	o = k
b:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	W = *I(p.Add(a, v(u(K))+4))
	if u(a4-W) < 104 {
		goto j
	}
	*I(p.Add(a, v(u(K))+4)) = W + 104
	d = W
k:
	if d == 0 {
		goto l
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8))) = -1
	L = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 1))) = b(L)
	*I(p.Add(a, v(u(d))+68)) = L
	a8 = 1
	*B(p.Add(a, v(u(d))+64)) = b(a8)
	a9 = m.G1
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9+380)), 0, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 4)))
	n = 0
	*J(p.Add(a, v(u(d))+4)) = n
	*I(p.Add(a, u(d))) = bb
	*J(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(d+20)), 0, 8))) = n
	*J(p.Add(a, v(u(d))+40)) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(d+48)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(d+56)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 76, 8))) = n
	bc = 256
	*H(p.Add(a, base.MemoryEA(m, v(u(d+84)), 0, 2))) = h(bc)
	*I(p.Add(a, base.MemoryEA(m, v(u(d+89)), 0, 4))) = L
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 86, 4))) = L
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = d
	Fn26736(m, l1, d, o, l4, l4)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	al = 0
	bV = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 552, 8)))
	am = Fn27307(m, l0, d, o, al, al, l4, bV, -1, 1016634)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if l4 == 0 {
		goto m
	}
	N = *I(p.Add(a, v(u(e))+224))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	if an == ao {
		goto c
	}
	O = an
n:
	bf = *I(p.Add(a, u(N)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 20, 4)))
	ap = 2
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bf+bg<<(uint(ap)%32)+i(u(O)>>6)&67108860)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(bh+O&255<<(uint(ap)%32))), 0, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 116, 4)))
	bk = m.T0[bj].(func(*base.Module, i) i)(m, g)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk != 3 {
		goto d
	}
	bm = *I(p.Add(a, u(g)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 280, 4)))
	bo = m.T0[bn].(func(*base.Module, i) i)(m, g)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = i(*B(p.Add(a, base.MemoryEA(m, v(u(bo)), 108, 1))))
	if bq != 0 {
		goto d
	}
	br = *I(p.Add(a, u(g)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 260, 4)))
	bt = m.T0[bs].(func(*base.Module, i) i)(m, g)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt == 0 {
		goto d
	}
	bv = *I(p.Add(a, v(u(d))+20))
	bw = *I(p.Add(a, u(g)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 260, 4)))
	by = m.T0[bx].(func(*base.Module, i) i)(m, g)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = 0
	*I(p.Add(a, v(u(c))+28)) = by
	*I(p.Add(a, v(u(c))+24)) = g
	bA = Fn27303(m, g)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = bA
	bC = Fn13908(m, bv, c+24)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
d:
	aq = O + 1
	if ao != aq {
		O = aq
		goto n
	}
c:
	ax = *I(p.Add(a, v(u(e))+40))
	l = *I(p.Add(a, v(u(e))+32))
	bK = base.B2i32(l < 0)
	if l < 0 {
		goto o
	}
	s = l
p:
	bL = *I(p.Add(a, v(u(e))+44))
	if -1 < l {
		goto q
	}
	ay = bL
r:
	if s != ay {
		goto f
	}
	if s < 1 {
		goto f
	}
	S = Fn52206(m, s<<4, 16)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if S == 0 {
		goto s
	}
	bN = *I(p.Add(a, v(u(e))+40))
	aa = *I(p.Add(a, v(u(e))+32))
	if aa < 0 {
		goto t
	}
	C = aa
u:
	if C == 0 {
		aC = aa
		goto v
	}
	az = C
	T = 0
w:
	bO = *I(p.Add(a, v(u(e))+36))
	bP = *I(p.Add(a, v(u(e))+32))
	if bP < 0 {
		goto x
	}
	aA = e + 36
y:
	bY = *J(p.Add(a, base.MemoryEA(m, v(u(aA+T)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(S+T)), 0, 8))) = bY
	aB = az + -1
	if aB != 0 {
		az = aB
		T = T + 8
		goto w
	}
	bQ = *I(p.Add(a, v(u(e))+32))
	aC = bQ
v:
	if -1 < aC {
		goto z
	}
	bR = *I(p.Add(a, v(u(e))+36))
	Fn9058(m, bR)
	a = m.M
z:
	*I(p.Add(a, v(u(e))+44)) = s << 1
	*I(p.Add(a, v(u(e))+36)) = S
	*I(p.Add(a, v(u(e))+32)) = -1
	aF = S + C<<3
	aG = C
A:
	*I(p.Add(a, v(u(e))+40)) = aG + 1
	ab = aF
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4))) = d
	*I(p.Add(a, u(ab))) = am
s:
	m.G0 = c + 64
	return am
i:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	U = *I(p.Add(a, v(u(E))+4))
	if u(aN-U) < 32 {
		goto C
	}
	*I(p.Add(a, v(u(E))+4)) = U + 32
	f = U
D:
	if f == 0 {
		goto E
	}
	aR = *I(p.Add(a, v(u(l0))+12))
	aS = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 2))) = h(aS)
	ac = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 8))) = ac
	*J(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 8))) = ac
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = ac
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4))) = aR
E:
	F = *I(p.Add(a, v(u(e))+224))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	if ag == ah {
		o = f
		goto b
	}
	G = ag
F:
	aT = *I(p.Add(a, u(F)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 20, 4)))
	ai = 2
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aT+aU<<(uint(ai)%32)+i(u(G)>>6)&67108860)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV+G&255<<(uint(ai)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = aW
	aX = Fn12335(m, f, c+40)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	V = *I(p.Add(a, v(u(c))+40))
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 111, 1))))
	if aZ&16 == 0 {
		goto G
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = c + 48
	aj = 0
	*I(p.Add(a, v(u(c))+28)) = aj
	*I(p.Add(a, v(u(c))+24)) = 7827
	*I(p.Add(a, v(u(c))+56)) = aj
	*I(p.Add(a, v(u(c))+52)) = 7828
	a0 = *I(p.Add(a, u(V)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 308, 4)))
	bT = *J(p.Add(a, v(u(c))+52))
	*J(p.Add(a, v(u(c))+8)) = bT
	bU = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+16)) = bU
	a2 = m.T0[a1].(func(*base.Module, i, i, i, i, i) i)(m, V, c+16, c+60, c+8, c+47)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
G:
	ak = G + 1
	if ah != ak {
		G = ak
		goto F
	}
	o = f
	goto b
C:
	aO = Fn52150(m, E, 32)
	a = m.M
	aP = m.ExcPending
	if aP == 0 {
		f = aO
		goto D
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
j:
	a5 = Fn52150(m, K, 104)
	a = m.M
	a6 = m.ExcPending
	if a6 == 0 {
		d = a5
		goto k
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	t = *I(p.Add(a, v(u(d))+20))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	ar = w << 4
	P = q + ar
	if w == 0 {
		r = q
		goto g
	}
	X = 0
H:
	as = q + X
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(bE)), 111, 1))))
	if bF&16 != 0 {
		r = as
		goto g
	}
	at = X + 16
	if ar != at {
		X = at
		goto H
	}
	z = q
	A = P
	Q = w
	R = t
e:
	if A == z+Q<<4 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4))) = (A - z) >> 4
	goto c
g:
	if r == P {
		z = q
		A = r
		Q = w
		R = t
		goto e
	}
	au = r + 16
	if au == P {
		z = q
		A = r
		Q = w
		R = t
		goto e
	}
	x = r
	y = au
I:
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(bG)), 111, 1))))
	if bH&16 != 0 {
		Y = x
		goto J
	}
	bW = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = bW
	av = 8
	bX = *J(p.Add(a, base.MemoryEA(m, v(u(y+av)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x+av)), 0, 8))) = bX
	Y = x + 16
J:
	aw = y + 16
	if aw != P {
		x = Y
		y = aw
		goto I
	}
	Z = *I(p.Add(a, v(u(d))+20))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 4)))
	bJ = *I(p.Add(a, v(u(Z))+4))
	z = bJ
	A = Y
	Q = bI
	R = Z
	goto e
f:
	bS = *I(p.Add(a, v(u(e))+36))
	if l < 0 {
		goto K
	}
	aD = e + 36
L:
	aE = aD + s<<3
	if l < 0 {
		aF = aE
		aG = ax
		goto A
	}
	*I(p.Add(a, v(u(e))+32)) = l + 1
	ab = aE
	goto B
o:
	s = ax
	goto p
q:
	ay = 1
	goto r
t:
	C = bN
	goto u
x:
	aA = bO
	goto y
K:
	aD = bS
	goto L
}
func Fn14581(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var dR, b, dS, Q, dT, dU, bA, dV, dW, bB, dX, dY, dZ, d0, R, aC i
	var d1, bC, bD, d2, d3, bE, d4, bF, bG, aD, d5, d6, d7, d8, d9, ea i
	var bH, eb, f, aE, ec, ed, C, S, D, ee, aF, ef, T, g, bI, bJ i
	var bK, bL, eg, eh, ei, bM, ej, ek, V, el, em, aG, aH, bN, aI, en i
	var aJ, bO, bP, eo, aK, aL, bQ, bR, bS, ep, W, c, X, bT, eq, aM i
	var bU, Y, aN, aO, er, bV, Z, aa, bW, es, et, bX, aP, eu, aQ, bY i
	var bZ, aR, aS, aT, h, ab, b0, b1, ev, ac, ad, b2, b3, b4, ew, aU i
	var k, ex, b5, b6, b7, b8, ey, ez, b9, eA, E, ca, F, cb, eB, aV i
	var eC, eD, cc, cd, l, n, ce, cf, cg, aW, aX, ch, eE, eF, eG, eH i
	var eI, ci, ae, cj, eJ, eK, eL, eM, eN, ck, G, cl, cm, eO, cn, eP i
	var aY, H, co, cp, cq, eQ, cr, aZ, cs, ct, o, q, cu, cv, cw, a0 i
	var a1, cx, eR, eS, eT, eU, eV, cy, af, cz, eW, eX, eY, eZ, e0, cA i
	var K, cB, cC, e1, cD, e2, e3, e4, r, s, ag, cE, a2, t, e5, e6 i
	var e7, e8, cF, ah, cG, e9, fa, w, ai, aj, cH, cI, cJ, cK, fb, fc i
	var fd, cL, fe, ff, ak, fg, fh, a3, cM, a4, fi, cN, cO, cP, fj, a5 i
	var a6, cQ, cR, cS, fk, al, d, am, cT, fl, a7, cU, an, a8, a9, fm i
	var cV, ao, ap, cW, fn, fo, cX, ba, fp, bb, cY, cZ, bc, bd, be, x i
	var aq, c0, c1, fq, ar, as, c2, c3, c4, fr, bf, y, c5, c6, fs, ft i
	var fu, at, fv, c7, fw, c8, fx, c9, fy, fz, da, db, fA, dc, dd, bg i
	var fB, fC, fD, fE, fF, fG, fH, bh, de, bi, df, dg, dh, di, dj, dk i
	var dl, dm, dn, do, dp, fI, bj, bk, dq, dr, ds, fJ, au, e, av, dt i
	var fK, bl, du, aw, bm, bn, fL, dv, ax, ay, dw, fM, fN, dx, bo, fO i
	var bp, dy, dz, bq, br, bs, z, az, dA, dB, fP, aA, aB, dC, dD, dE i
	var fQ, bt, A, fR, fS, bu, L, bv i
	var fT, dF, fU, dG, N, bw, bx, dH, O, fV, dI, fW, fX, fY, dJ, P j
	var fZ, by, dK, dL, dM, dN, dO, dP, f0, dQ, bz, f1 j
	_, _, _, _, _ = d1, d5, d8, fB, fE
	dR = m.G0
	b = dR - 64
	m.G0 = b
	fT = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 2272, 8)))
	*J(p.Add(a, v(u(l0))+2272)) = fT + 1
	dS = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 4, 4)))
	dT = base.I32_div_u_s(dS, Q)
	dU = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 48, 4)))
	bA = *I(p.Add(a, v(u(l1))+4))
	dV = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	if dV != 0 {
		bB = bA
		goto y
	}
	dW = *I(p.Add(a, v(u(l1))+8))
	bB = bA - dW
y:
	dX = *I(p.Add(a, u(l3)))
	dY = *I(p.Add(a, base.MemoryEA(m, v(u(dU)), 0, 4)))
	dZ = *I(p.Add(a, v(u(l3))+28))
	dF = *J(p.Add(a, v(u(l1))+24))
	d0 = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	R = 0
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 172, 4)))
	d1 = base.B2i32(R < aC)
	if R < aC {
		goto z
	}
	bC = R
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = bC
	if R < aC {
		goto B
	}
	bD = bB
C:
	*I(p.Add(a, v(u(b))+48)) = bD
	d2 = 0
	d3 = *I(p.Add(a, base.MemoryEA(m, 0, 17901508, 4)))
	*I(p.Add(a, v(u(b))+36)) = d3
	*I(p.Add(a, v(u(b))+32)) = d2
	*J(p.Add(a, v(u(b))+24)) = 0
	fU = *J(p.Add(a, v(u(b))+48))
	*J(p.Add(a, v(u(b))+16)) = fU
	bE = b + 24
	Fn14595(m, bE, Q)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto D
	}
	bH = *I(p.Add(a, u(l6)))
	eb = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	f = bH
	aE = d0
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = f
	if f != bH+Q*56 {
		goto F
	}
	ec = *I(p.Add(a, v(u(b))+24))
	ed = *I(p.Add(a, v(u(b))+28))
	C = ec
	S = ed
	D = 0
	N = dF
f:
	if u(S-C) < 5 {
		goto G
	}
	ee = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(6288), 4)))))
	if ee != 0 {
		goto g
	}
	aF = D
	bw = N
H:
	ef = *I(p.Add(a, v(u(b))+24))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(ef)), 0, 4)))
	*I(p.Add(a, v(u(b))+60)) = T
	g = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	bI = b + 12
	bJ = b + 8
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 172, 4)))
	bL = i(*B(p.Add(a, v(u(l1))+168)))
	if bL != 0 {
		goto i
	}
	if 0 < bK {
		goto i
	}
	eg = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 4))) = eg
	eh = *I(p.Add(a, v(u(l1))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 0, 4))) = eh
I:
	aH = *I(p.Add(a, v(u(b))+12))
	bN = *I(p.Add(a, v(u(b))+8))
	aI = aH - bN
	en = i(*B(p.Add(a, v(u(l1))+33)))
	if en != 1 {
		b5 = T
		b6 = aF
		goto J
	}
	aJ = *I(p.Add(a, v(u(l1))+36))
	if aF&1 == 0 {
		goto K
	}
	bO = b + 48
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 0, 4)))
	if bP == 0 {
		goto L
	}
	eo = Fn9463(m, g, aJ, bP)
	a = m.M
	k = base.B2i32(0 < eo)
b:
	if k == 0 {
		E = T
		ca = g
		F = 1
		O = bw
		goto M
	}
K:
	if aI == 0 {
		goto N
	}
	base.MemoryCopy(m, aJ, g, aI)
N:
	ex = *I(p.Add(a, v(u(b))+60))
	b5 = ex
	b6 = 1
J:
	if l7 != 0 {
		goto O
	}
	b7 = aI
P:
	if l7 != 0 {
		goto Q
	}
	b8 = bN
R:
	ey = Fn14597(m, l3, l2, b5, b7, b8)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	if ey != 0 {
		goto g
	}
	dH = bw + -1
	if dH == 0 {
		goto j
	}
	b9 = *I(p.Add(a, v(u(b))+60))
	eA = *I(p.Add(a, base.MemoryEA(m, v(u(b9)), 0, 4)))
	E = b9
	ca = eA
	F = b6
	O = dH
M:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = ca + aH
	fV = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 40, 8)))
	dI = fV + -1
	*J(p.Add(a, v(u(E))+40)) = dI
	if dI != 0 {
		goto S
	}
	cb = Fn14598(m, l2, E, l1)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	switch cb + 1 {
	case 0:
		L = cb
		goto c
	case 1:
		goto T
	default:
	}
S:
	aV = b + 16
	eC = *I(p.Add(a, v(u(b))+28))
	eD = *I(p.Add(a, v(u(b))+24))
	cc = (eC - eD) >> 2
	cd = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 8, 4)))
	n = cd
	ce = cd
U:
	cf = 1
	cg = n << (uint(cf) % 32)
	aW = cg + 2
	aX = cg | cf
	if u(cc) <= u(aX) {
		ae = ce
		goto V
	}
	ch = 2
	eE = *I(p.Add(a, base.MemoryEA(m, v(u(l+n<<(uint(ch)%32))), 0, 4)))
	eF = *I(p.Add(a, base.MemoryEA(m, v(u(eE)), 0, 4)))
	eG = *I(p.Add(a, base.MemoryEA(m, v(u(l+aX<<(uint(ch)%32))), 0, 4)))
	eH = *I(p.Add(a, base.MemoryEA(m, v(u(eG)), 0, 4)))
	eI = Fn14596(m, aV, eF, eH)
	a = m.M
	if eI != 0 {
		goto W
	}
	ci = n
X:
	ae = ci
V:
	if u(cc) <= u(aW) {
		G = ae
		goto Y
	}
	cj = 2
	eJ = *I(p.Add(a, base.MemoryEA(m, v(u(l+ae<<(uint(cj)%32))), 0, 4)))
	eK = *I(p.Add(a, base.MemoryEA(m, v(u(eJ)), 0, 4)))
	eL = *I(p.Add(a, base.MemoryEA(m, v(u(l+aW<<(uint(cj)%32))), 0, 4)))
	eM = *I(p.Add(a, base.MemoryEA(m, v(u(eL)), 0, 4)))
	eN = Fn14596(m, aV, eK, eM)
	a = m.M
	if eN != 0 {
		goto Z
	}
	ck = ae
aa:
	G = ck
Y:
	if G == n {
		goto ab
	}
	cl = 2
	cm = l + n<<(uint(cl)%32)
	eO = *I(p.Add(a, base.MemoryEA(m, v(u(cm)), 0, 4)))
	cn = l + G<<(uint(cl)%32)
	eP = *I(p.Add(a, base.MemoryEA(m, v(u(cn)), 0, 4)))
	*I(p.Add(a, u(cm))) = eP
	*I(p.Add(a, u(cn))) = eO
	n = G
	ce = G
	goto U
z:
	bC = l1
	goto A
B:
	bD = 0
	goto C
c:
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if bv == 0 {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = bv
	Fn9058(m, bv)
	a = m.M
ac:
	m.G0 = b + 64
	return L
g:
	L = 1
	goto c
a:
	fS = i(m.ExcTag)
	f1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if bu == 0 {
		goto ad
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = bu
	Fn9058(m, bu)
	a = m.M
ad:
	{
		m.ExcTag = u(fS)
		m.ExcVals[0] = v(f1)
		m.ExcPending = 1
	}
	return 0
D:
	bF = i(m.ExcTag)
	dG = j(m.ExcVals[0])
	m.ExcPending = 0
	if bF != 0 {
		m.ExcPending = 1
		goto a
	}
	bG = i(dG)
	m.G0 = b
	aD = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(aD)), 4, 4))) = 9957208
	*I(p.Add(a, u(aD))) = 0
	d5 = Fn9026(m, bG)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	d7 = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 8, 4)))
	if d7 != 1 {
		goto ae
	}
	d8 = Fn9042(m, bG)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	L = 1
	goto c
ae:
	{
		m.ExcTag = u(bF)
		m.ExcVals[0] = v(dG)
		m.ExcPending = 1
	}
	goto a
F:
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 8))) = base.I64_extend_i32_u(dT)
	*I(p.Add(a, v(u(f))+16)) = aE
	fx = base.I32_div_u_s(eb, Q)
	c9 = aE + fx
	*I(p.Add(a, v(u(f))+20)) = c9
	fy = Fn14598(m, l2, f, l1)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	da = -1
	if fy == da {
		L = da
		goto c
	}
	db = *I(p.Add(a, v(u(b))+60))
	f0 = *J(p.Add(a, base.MemoryEA(m, v(u(db)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(db)), 48, 8))) = f0
	Fn14600(m, bE, b+60)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto af
	}
	fH = *I(p.Add(a, v(u(b))+28))
	bh = *I(p.Add(a, v(u(b))+24))
	de = (fH-bh)>>2 + -1
	if de == 0 {
		goto h
	}
	bi = de
ag:
	df = b + 16
	dg = 2
	dh = bh + bi<<(uint(dg)%32)
	di = *I(p.Add(a, base.MemoryEA(m, v(u(dh)), 0, 4)))
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(di)), 0, 4)))
	dk = bi + -1
	dl = i(u(dk) >> 1)
	dm = bh + dl<<(uint(dg)%32)
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(dm)), 0, 4)))
	do = *I(p.Add(a, base.MemoryEA(m, v(u(dn)), 0, 4)))
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(df)), 0, 4)))
	if dp == 0 {
		goto ah
	}
	fI = Fn9463(m, dj, do, dp)
	a = m.M
	A = base.B2i32(0 < fI)
d:
	if A != 0 {
		goto h
	}
	*I(p.Add(a, u(dm))) = di
	*I(p.Add(a, u(dh))) = dn
	if 1 < u(dk) {
		bi = dl
		goto ag
	}
h:
	fR = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4)))
	f = fR + 56
	aE = c9
	goto E
k:
	dN = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 8))) = base.I64_extend_i32_s(dY + dX - dZ)
	dO = dF - dM
	if v(dN) < v(dO) {
		goto ai
	}
	dP = dO
aj:
	*J(p.Add(a, base.MemoryEA(m, v(u(l5)), 32, 8))) = dP
	L = c8
	goto c
j:
	c8 = 0
	dM = 0
	goto k
G:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 16, 4))) = cG
	fY = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(ah)), 48, 8))) = fY
	e9 = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	*I(p.Add(a, v(u(ah))+20)) = cG + e9
	*I(p.Add(a, v(u(b))+60)) = ah
	dJ = N
ak:
	fa = *I(p.Add(a, v(u(b))+60))
	w = fa
	ai = 0
	P = dJ
al:
	fZ = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 8)))
	if v(fZ) <= v(base.I64_extend_i32_u(ai)) {
		goto am
	}
	aj = *I(p.Add(a, u(w)))
	cH = b + 12
	cI = b + 8
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 172, 4)))
	cK = i(*B(p.Add(a, v(u(l1))+168)))
	if cK != 0 {
		goto l
	}
	if 0 < cJ {
		goto l
	}
	fb = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(cH)), 0, 4))) = fb
	fc = *I(p.Add(a, v(u(l1))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(cI)), 0, 4))) = fc
an:
	cM = *I(p.Add(a, v(u(b))+8))
	a4 = *I(p.Add(a, v(u(b))+12))
	if ai != 0 {
		goto m
	}
	fi = i(*B(p.Add(a, v(u(l1))+33)))
	if fi&D&1 == 0 {
		goto m
	}
	cN = b + 48
	cO = *I(p.Add(a, v(u(l1))+36))
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(cN)), 0, 4)))
	if cP == 0 {
		goto ao
	}
	fj = Fn9463(m, aj, cO, cP)
	a = m.M
	y = base.B2i32(0 < fj)
e:
	if y == 0 {
		at = w
		dL = P
		goto ap
	}
m:
	if l7 != 0 {
		goto aq
	}
	c5 = a4 - cM
ar:
	if l7 != 0 {
		goto as
	}
	c6 = cM
at:
	fs = Fn14597(m, l3, l2, w, c5, c6)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	if fs != 0 {
		goto g
	}
	dK = P + -1
	if dK == 0 {
		goto j
	}
	fu = *I(p.Add(a, v(u(b))+60))
	at = fu
	dL = dK
ap:
	fv = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	*I(p.Add(a, u(at))) = fv + a4
	w = at
	ai = ai + 1
	P = dL
	goto al
T:
	aY = *I(p.Add(a, v(u(b))+28))
	H = *I(p.Add(a, v(u(b))+24))
	co = (aY-H)>>2 + -1
	if co != 0 {
		goto au
	}
	cp = aY + -4
	*I(p.Add(a, v(u(b))+28)) = cp
	r = H
	s = cp
av:
	if r == s {
		C = r
		S = s
		D = F
		N = O
		goto f
	}
	ag = *I(p.Add(a, v(u(b))+60))
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 16, 4)))
	a2 = r
aw:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4)))
	e5 = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4)))
	if e5 != cE {
		goto ax
	}
	e6 = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 20, 4)))
	*I(p.Add(a, v(u(t))+20)) = e6
ay:
	fW = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 48, 8)))
	fX = *J(p.Add(a, base.MemoryEA(m, v(u(ag)), 48, 8)))
	*J(p.Add(a, v(u(t))+48)) = fW + fX
	C = r
	S = s
	D = F
	N = O
	goto f
i:
	if bK < 1 {
		goto az
	}
	ei = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	V = ei
n:
	if bL == 0 {
		goto aA
	}
	el = *I(p.Add(a, base.MemoryEA(m, v(u(g+V)), 0, 4)))
	aG = el + 4
aB:
	*I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 0, 4))) = aG
	*I(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 4))) = aG + V
	goto I
az:
	bM = *I(p.Add(a, v(u(l1))+4))
	ej = *I(p.Add(a, v(u(l1))+48))
	if ej != 0 {
		V = bM
		goto n
	}
	ek = *I(p.Add(a, v(u(l1))+8))
	V = bM - ek
	goto n
aA:
	em = *I(p.Add(a, v(u(l1))+16))
	aG = em
	goto aB
L:
	aK = 0
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 4, 4)))
	if aL == aK {
		aU = aK
		goto o
	}
	bQ = 4
	bR = g + bQ
	bS = aJ + bQ
	ep = i(*B(p.Add(a, base.MemoryEA(m, v(u(aL)), 32, 1))))
	bx = *J(p.Add(a, base.MemoryEA(m, v(u(aL)), 40, 8)))
	if v(bx) < 4294967296 {
		b3 = bR
		b4 = bS
		goto aC
	}
	W = bR
	c = base.I32_wrap_i64(bx) + 16
	X = bS
	bT = base.I32_wrap_i64(j(v(bx)>>32)) * 20
aD:
	eq = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+2)), 0, 1))))
	if eq != 1 {
		Z = W
		aa = X
		goto p
	}
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	if aM != bU {
		goto aE
	}
	Y = 1
	aN = W + Y
	aO = X + Y
	if u(Y) < u((aM+Y)&255) {
		Z = aN
		aa = aO
		goto p
	}
	er = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+1)), 0, 1))))
	if er != 0 {
		ac = aN
		ad = aO
		goto q
	}
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(c+-12)), 0, 4)))
	ac = aN + bV
	ad = aO + bV
q:
	b2 = bT + -20
	if b2 != 0 {
		W = ac
		c = c + 20
		X = ad
		bT = b2
		goto aD
	}
	b3 = ac
	b4 = ad
aC:
	if ep&1 == 0 {
		aU = aK
		goto o
	}
	ew = Fn9463(m, b4, b3, 8)
	a = m.M
	aU = i(u(ew) >> 31)
o:
	k = aU
	goto b
aF:
	ac = aS + h
	ad = aT + h
	goto q
aE:
	k = base.B2i32(u(aM) < u(bU))
	goto b
p:
	bW = 1
	es = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+bW)), 0, 1))))
	if es != bW {
		goto aG
	}
	et = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	bX = -4
	aP = et + bX
	eu = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	aQ = eu + bX
	if u(aP) < u(aQ) {
		goto aH
	}
	bY = aQ
aI:
	bZ = 4
	aS = Z + bZ
	aT = aa + bZ
	h = aQ
	ab = aP
	b0 = bY
aJ:
	b1 = Fn9463(m, aT, aS, b0)
	a = m.M
	if b1 == 0 {
		goto aK
	}
	k = i(u(b1) >> 31)
	goto b
aG:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(c+-12)), 0, 4)))
	aS = Z
	aT = aa
	h = aR
	ab = aR
	b0 = aR
	goto aJ
aH:
	bY = aP
	goto aI
aK:
	if h == ab {
		goto aF
	}
	ev = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if ev == 1 {
		k = base.B2i32(u(ab) < u(h))
		goto b
	}
	k = base.B2i32(u(h) < u(ab))
	goto b
O:
	b7 = 0
	goto P
Q:
	b8 = aH
	goto R
ab:
	aF = F
	bw = O
	goto H
W:
	ci = aX
	goto X
Z:
	ck = aW
	goto aa
au:
	cq = 2
	eQ = *I(p.Add(a, base.MemoryEA(m, v(u(H+co<<(uint(cq)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = eQ
	cr = aY + -4
	*I(p.Add(a, v(u(b))+28)) = cr
	aZ = b + 16
	cs = (cr - H) >> (uint(cq) % 32)
	ct = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 8, 4)))
	q = ct
	cu = ct
aL:
	cv = 1
	cw = q << (uint(cv) % 32)
	a0 = cw + 2
	a1 = cw | cv
	if u(cs) <= u(a1) {
		af = cu
		goto aM
	}
	cx = 2
	eR = *I(p.Add(a, base.MemoryEA(m, v(u(o+q<<(uint(cx)%32))), 0, 4)))
	eS = *I(p.Add(a, base.MemoryEA(m, v(u(eR)), 0, 4)))
	eT = *I(p.Add(a, base.MemoryEA(m, v(u(o+a1<<(uint(cx)%32))), 0, 4)))
	eU = *I(p.Add(a, base.MemoryEA(m, v(u(eT)), 0, 4)))
	eV = Fn14596(m, aZ, eS, eU)
	a = m.M
	if eV != 0 {
		goto aN
	}
	cy = q
aO:
	af = cy
aM:
	if u(cs) <= u(a0) {
		K = af
		goto aP
	}
	cz = 2
	eW = *I(p.Add(a, base.MemoryEA(m, v(u(o+af<<(uint(cz)%32))), 0, 4)))
	eX = *I(p.Add(a, base.MemoryEA(m, v(u(eW)), 0, 4)))
	eY = *I(p.Add(a, base.MemoryEA(m, v(u(o+a0<<(uint(cz)%32))), 0, 4)))
	eZ = *I(p.Add(a, base.MemoryEA(m, v(u(eY)), 0, 4)))
	e0 = Fn14596(m, aZ, eX, eZ)
	a = m.M
	if e0 != 0 {
		goto aQ
	}
	cA = af
aR:
	K = cA
aP:
	if K != q {
		cB = 2
		cC = o + q<<(uint(cB)%32)
		e1 = *I(p.Add(a, base.MemoryEA(m, v(u(cC)), 0, 4)))
		cD = o + K<<(uint(cB)%32)
		e2 = *I(p.Add(a, base.MemoryEA(m, v(u(cD)), 0, 4)))
		*I(p.Add(a, u(cC))) = e2
		*I(p.Add(a, u(cD))) = e1
		q = K
		cu = K
		goto aL
	}
	e3 = *I(p.Add(a, v(u(b))+28))
	e4 = *I(p.Add(a, v(u(b))+24))
	r = e4
	s = e3
	goto av
aN:
	cy = a1
	goto aO
aQ:
	cA = a0
	goto aR
aS:
	*I(p.Add(a, v(u(t))+16)) = cE
	goto ay
ax:
	e7 = *I(p.Add(a, v(u(t))+16))
	e8 = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 20, 4)))
	if e7 == e8 {
		goto aS
	}
	cF = a2 + 4
	if cF == s {
		C = r
		S = s
		D = F
		N = O
		goto f
	}
	a2 = cF
	goto aw
am:
	c7 = Fn14598(m, l2, w, l1)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	if u(c7+-1) < 4294967294 {
		dJ = P
		goto ak
	}
	c8 = c7
	dM = P
	goto k
l:
	if cJ < 1 {
		goto aT
	}
	fd = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	ak = fd
r:
	if cK == 0 {
		goto aU
	}
	fg = *I(p.Add(a, base.MemoryEA(m, v(u(aj+ak)), 0, 4)))
	a3 = fg + 4
aV:
	*I(p.Add(a, base.MemoryEA(m, v(u(cI)), 0, 4))) = a3
	*I(p.Add(a, base.MemoryEA(m, v(u(cH)), 0, 4))) = a3 + ak
	goto an
aT:
	cL = *I(p.Add(a, v(u(l1))+4))
	fe = *I(p.Add(a, v(u(l1))+48))
	if fe != 0 {
		ak = cL
		goto r
	}
	ff = *I(p.Add(a, v(u(l1))+8))
	ak = cL - ff
	goto r
aU:
	fh = *I(p.Add(a, v(u(l1))+16))
	a3 = fh
	goto aV
ao:
	a5 = 0
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(cN)), 4, 4)))
	if a6 == a5 {
		bf = a5
		goto s
	}
	cQ = 4
	cR = aj + cQ
	cS = cO + cQ
	fk = i(*B(p.Add(a, base.MemoryEA(m, v(u(a6)), 32, 1))))
	by = *J(p.Add(a, base.MemoryEA(m, v(u(a6)), 40, 8)))
	if v(by) < 4294967296 {
		c3 = cR
		c4 = cS
		goto aW
	}
	al = cR
	d = base.I32_wrap_i64(by) + 16
	am = cS
	cT = base.I32_wrap_i64(j(v(by)>>32)) * 20
aX:
	fl = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+2)), 0, 1))))
	if fl != 1 {
		ao = al
		ap = am
		goto t
	}
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 1))))
	cU = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	if a7 != cU {
		goto aY
	}
	an = 1
	a8 = al + an
	a9 = am + an
	if u(an) < u((a7+an)&255) {
		ao = a8
		ap = a9
		goto t
	}
	fm = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+1)), 0, 1))))
	if fm != 0 {
		ar = a8
		as = a9
		goto u
	}
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(d+-12)), 0, 4)))
	ar = a8 + cV
	as = a9 + cV
u:
	c2 = cT + -20
	if c2 != 0 {
		al = ar
		d = d + 20
		am = as
		cT = c2
		goto aX
	}
	c3 = ar
	c4 = as
aW:
	if fk&1 == 0 {
		bf = a5
		goto s
	}
	fr = Fn9463(m, c4, c3, 8)
	a = m.M
	bf = i(u(fr) >> 31)
s:
	y = bf
	goto e
aZ:
	ar = bd + x
	as = be + x
	goto u
aY:
	y = base.B2i32(u(a7) < u(cU))
	goto e
t:
	cW = 1
	fn = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+cW)), 0, 1))))
	if fn != cW {
		goto a0
	}
	fo = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	cX = -4
	ba = fo + cX
	fp = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	bb = fp + cX
	if u(ba) < u(bb) {
		goto a1
	}
	cY = bb
a2:
	cZ = 4
	bd = ao + cZ
	be = ap + cZ
	x = bb
	aq = ba
	c0 = cY
a3:
	c1 = Fn9463(m, be, bd, c0)
	a = m.M
	if c1 == 0 {
		goto a4
	}
	y = i(u(c1) >> 31)
	goto e
a0:
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(d+-12)), 0, 4)))
	bd = ao
	be = ap
	x = bc
	aq = bc
	c0 = bc
	goto a3
a1:
	cY = ba
	goto a2
a4:
	if x == aq {
		goto aZ
	}
	fq = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if fq == 1 {
		y = base.B2i32(u(aq) < u(x))
		goto e
	}
	y = base.B2i32(u(x) < u(aq))
	goto e
aq:
	c5 = 0
	goto ar
as:
	c6 = a4
	goto at
ai:
	dP = dN
	goto aj
af:
	dc = i(m.ExcTag)
	dQ = j(m.ExcVals[0])
	m.ExcPending = 0
	if dc != 0 {
		m.ExcPending = 1
		goto a
	}
	dd = i(dQ)
	m.G0 = b
	bg = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(bg)), 4, 4))) = 9957208
	*I(p.Add(a, u(bg))) = 1
	fB = Fn9026(m, dd)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	fD = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 8, 4)))
	if fD != 1 {
		goto a5
	}
	fE = Fn9042(m, dd)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	goto h
a5:
	{
		m.ExcTag = u(dc)
		m.ExcVals[0] = v(dQ)
		m.ExcPending = 1
	}
	goto a
ah:
	bj = 0
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(df)), 4, 4)))
	if bk == bj {
		bt = bj
		goto v
	}
	dq = 4
	dr = dj + dq
	ds = do + dq
	fJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(bk)), 32, 1))))
	bz = *J(p.Add(a, base.MemoryEA(m, v(u(bk)), 40, 8)))
	if v(bz) < 4294967296 {
		dD = dr
		dE = ds
		goto a6
	}
	au = dr
	e = base.I32_wrap_i64(bz) + 16
	av = ds
	dt = base.I32_wrap_i64(j(v(bz)>>32)) * 20
a7:
	fK = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+2)), 0, 1))))
	if fK != 1 {
		ax = au
		ay = av
		goto w
	}
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 1))))
	du = i(*B(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 1))))
	if bl != du {
		goto a8
	}
	aw = 1
	bm = au + aw
	bn = av + aw
	if u(aw) < u((bl+aw)&255) {
		ax = bm
		ay = bn
		goto w
	}
	fL = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+1)), 0, 1))))
	if fL != 0 {
		aA = bm
		aB = bn
		goto x
	}
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(e+-12)), 0, 4)))
	aA = bm + dv
	aB = bn + dv
x:
	dC = dt + -20
	if dC != 0 {
		au = aA
		e = e + 20
		av = aB
		dt = dC
		goto a7
	}
	dD = aA
	dE = aB
a6:
	if fJ&1 == 0 {
		bt = bj
		goto v
	}
	fQ = Fn9463(m, dE, dD, 8)
	a = m.M
	bt = i(u(fQ) >> 31)
v:
	A = bt
	goto d
a9:
	aA = br + z
	aB = bs + z
	goto x
a8:
	A = base.B2i32(u(bl) < u(du))
	goto d
w:
	dw = 1
	fM = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+dw)), 0, 1))))
	if fM != dw {
		goto ba
	}
	fN = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	dx = -4
	bo = fN + dx
	fO = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	bp = fO + dx
	if u(bo) < u(bp) {
		goto bb
	}
	dy = bp
bc:
	dz = 4
	br = ax + dz
	bs = ay + dz
	z = bp
	az = bo
	dA = dy
bd:
	dB = Fn9463(m, bs, br, dA)
	a = m.M
	if dB == 0 {
		goto be
	}
	A = i(u(dB) >> 31)
	goto d
ba:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(e+-12)), 0, 4)))
	br = ax
	bs = ay
	z = bq
	az = bq
	dA = bq
	goto bd
bb:
	dy = bo
	goto bc
be:
	if z == az {
		goto a9
	}
	fP = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if fP == 1 {
		A = base.B2i32(u(az) < u(z))
		goto d
	}
	A = base.B2i32(u(z) < u(az))
	goto d
}
func Fn17703(m *base.Module, l0 int32) int32 {
	a := m.M
	var aK, bZ, b, b0, b1, b2, aL, b3, k, b4, aM, P, b5, b6, Q, R i
	var b7, b8, b9, c, ca, cb, l, n, S, aN, aO, T, aP, aQ, U, aR i
	var o, V, W, cc, aS, aT, aU, X, Y, cd, Z, aV, aW, ce, q, r i
	var aa, aX, aY, ab, aZ, a0, ac, a1, s, ad, ae, cf, a2, a3, a4, af i
	var ag, cg, ah, a5, a6, ch, t, w, ai, a7, a8, aj, a9, ba, ak, bb i
	var x, al, am, ci, bc, bd, be, an, ao, cj, ap, bf, bg, d, ck, y i
	var z, bh, bi, bj, bk, aq, bl, A, ar, as, cl, bm, bn, bo, at, au i
	var cm, bp, bq, e, cn, C, D, br, bs, bt, bu, av, bv, E, aw, ax i
	var co, bw, bx, by, ay, az, cp, bz, bA, f, cq, F, G, bB, bC, bD i
	var bE, aA, bF, J, aB, aC, cr, bG, bH, bI, aD, aE, cs, bJ, bK, g i
	var ct, cu, bL, bM, K, L, bN, bO, bP, bQ, aF, bR, N, aG, aH, cv i
	var bS, bT, bU, aI, aJ, cw, bV, bW, h, bX, bY, O i
	var cx j
	aK = 0
	bZ = m.G0
	b = bZ - 80
	m.G0 = b
	b0 = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 22, 2))))
	if b0 != 3 {
		O = aK
		goto c
	}
	b1 = Fn17937(m)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto d
	}
	aL = *I(p.Add(a, v(u(l0))+16))
	b3 = *I(p.Add(a, u(l0)))
	if b3 == 0 {
		Q = aL
		goto e
	}
	k = aL
B:
	b4 = Fn17640(m, b1, k)
	a = m.M
	if b4 != 0 {
		Q = k
		goto e
	}
	aM = 48
	P = k + aM
	b5 = *I(p.Add(a, v(u(l0))+16))
	b6 = *I(p.Add(a, u(l0)))
	if P != b5+b6*aM {
		k = P
		goto B
	}
	Q = P
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+44)), 0, 4))) = Q
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	b7 = *I(p.Add(a, v(u(l0))+16))
	b8 = *I(p.Add(a, u(l0)))
	if R == b7+b8*48 {
		O = aK
		goto c
	}
	b9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 47, 1))))
	if b9&4 == 0 {
		O = -1
		goto c
	}
	c = Fn17655(m, b+44, R+24, 0)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto d
	}
	base.MemoryFill(m, b+8, i(0), i(36))
	Fn17649(m, b+8, 10040288, 39)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	n = *I(p.Add(a, v(u(b))+12))
	if l != n {
		goto C
	}
	S = b + 8
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	if aN == 0 {
		goto D
	}
	Fn9058(m, aN)
	a = m.M
	*I(p.Add(a, v(u(S))+8)) = 0
D:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 32, 4)))
	if aO == 0 {
		goto f
	}
	Fn9018(m, aO, 1)
	a = m.M
f:
	h = 4
b:
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if bX == 0 {
		goto E
	}
	Fn9058(m, bX)
	a = m.M
	*I(p.Add(a, v(u(c))+8)) = 0
E:
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	if bY == 0 {
		goto F
	}
	Fn9018(m, bY, 1)
	a = m.M
F:
	O = h
c:
	m.G0 = b + 80
	return O
d:
	return 0
G:
	K = *I(p.Add(a, v(u(c))+4))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if K != L {
		goto H
	}
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if bN == 0 {
		goto I
	}
	Fn9058(m, bN)
	a = m.M
	*I(p.Add(a, v(u(g))+8)) = 0
I:
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	if bO == 0 {
		goto g
	}
	Fn9018(m, bO, 1)
	a = m.M
g:
	h = 9
	goto b
a:
	cu = i(m.ExcTag)
	cx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if bL == 0 {
		goto J
	}
	Fn9058(m, bL)
	a = m.M
	*I(p.Add(a, v(u(c))+8)) = 0
J:
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	if bM == 0 {
		goto K
	}
	Fn9018(m, bM, 1)
	a = m.M
K:
	{
		m.ExcTag = u(cu)
		m.ExcVals[0] = v(cx)
		m.ExcPending = 1
	}
	goto d
h:
	base.MemoryFill(m, b+8, i(0), i(36))
	Fn17649(m, b+8, 10040336, 39)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	q = *I(p.Add(a, v(u(c))+4))
	r = *I(p.Add(a, v(u(b))+12))
	if q != r {
		goto L
	}
	aa = b + 8
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 4)))
	if aX == 0 {
		goto M
	}
	Fn9058(m, aX)
	a = m.M
	*I(p.Add(a, v(u(aa))+8)) = 0
M:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 32, 4)))
	if aY == 0 {
		goto i
	}
	Fn9018(m, aY, 1)
	a = m.M
i:
	h = 5
	goto b
C:
	if n == 0 {
		goto N
	}
	if l != 0 {
		goto O
	}
N:
	T = b + 8
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4)))
	if aP == 0 {
		goto P
	}
	Fn9058(m, aP)
	a = m.M
	*I(p.Add(a, v(u(T))+8)) = 0
P:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 32, 4)))
	if aQ == 0 {
		goto Q
	}
	Fn9018(m, aQ, 1)
	a = m.M
Q:
	goto h
O:
	U = 0
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if aR == U {
		X = n
		Y = U
		goto j
	}
	o = n
	V = aR
	W = l + 1
R:
	cc = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if V&255 == cc {
		goto S
	}
	X = o
	Y = V
j:
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	Z = b + 8
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 4)))
	if aV == 0 {
		goto T
	}
	Fn9058(m, aV)
	a = m.M
	*I(p.Add(a, v(u(Z))+8)) = 0
T:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 32, 4)))
	if aW == 0 {
		goto U
	}
	Fn9018(m, aW, 1)
	a = m.M
U:
	if cd != Y&255 {
		goto h
	}
	goto f
V:
	X = aT
	Y = U
	goto j
S:
	aS = 1
	aT = o + aS
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	if aU != 0 {
		o = aT
		V = aU
		W = W + aS
		goto R
	}
	goto V
k:
	base.MemoryFill(m, b+8, i(0), i(36))
	Fn17649(m, b+8, 10040384, 39)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(c))+4))
	w = *I(p.Add(a, v(u(b))+12))
	if t != w {
		goto W
	}
	ai = b + 8
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	if a7 == 0 {
		goto X
	}
	Fn9058(m, a7)
	a = m.M
	*I(p.Add(a, v(u(ai))+8)) = 0
X:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 32, 4)))
	if a8 == 0 {
		goto l
	}
	Fn9018(m, a8, 1)
	a = m.M
l:
	h = 6
	goto b
L:
	if r == 0 {
		goto Y
	}
	if q != 0 {
		goto Z
	}
Y:
	ab = b + 8
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4)))
	if aZ == 0 {
		goto aa
	}
	Fn9058(m, aZ)
	a = m.M
	*I(p.Add(a, v(u(ab))+8)) = 0
aa:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 32, 4)))
	if a0 == 0 {
		goto ab
	}
	Fn9018(m, a0, 1)
	a = m.M
ab:
	goto k
Z:
	ac = 0
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if a1 == ac {
		af = r
		ag = ac
		goto m
	}
	s = r
	ad = a1
	ae = q + 1
ac:
	cf = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if ad&255 == cf {
		goto ad
	}
	af = s
	ag = ad
m:
	cg = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))))
	ah = b + 8
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	if a5 == 0 {
		goto ae
	}
	Fn9058(m, a5)
	a = m.M
	*I(p.Add(a, v(u(ah))+8)) = 0
ae:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 32, 4)))
	if a6 == 0 {
		goto af
	}
	Fn9018(m, a6, 1)
	a = m.M
af:
	if cg != ag&255 {
		goto k
	}
	goto i
ag:
	af = a3
	ag = ac
	goto m
ad:
	a2 = 1
	a3 = s + a2
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 1))))
	if a4 != 0 {
		s = a3
		ad = a4
		ae = ae + a2
		goto ac
	}
	goto ag
n:
	d = Fn17938(m, b+8, 10040432, 0)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(c))+4))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if y != z {
		goto ah
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if bh == 0 {
		goto ai
	}
	Fn9058(m, bh)
	a = m.M
	*I(p.Add(a, v(u(d))+8)) = 0
ai:
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	if bi == 0 {
		goto o
	}
	Fn9018(m, bi, 1)
	a = m.M
o:
	h = 7
	goto b
W:
	if w == 0 {
		goto aj
	}
	if t != 0 {
		goto ak
	}
aj:
	aj = b + 8
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4)))
	if a9 == 0 {
		goto al
	}
	Fn9058(m, a9)
	a = m.M
	*I(p.Add(a, v(u(aj))+8)) = 0
al:
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 32, 4)))
	if ba == 0 {
		goto am
	}
	Fn9018(m, ba, 1)
	a = m.M
am:
	goto n
ak:
	ak = 0
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if bb == ak {
		an = w
		ao = ak
		goto p
	}
	x = w
	al = bb
	am = t + 1
an:
	ci = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if al&255 == ci {
		goto ao
	}
	an = x
	ao = al
p:
	cj = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 1))))
	ap = b + 8
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 8, 4)))
	if bf == 0 {
		goto ap
	}
	Fn9058(m, bf)
	a = m.M
	*I(p.Add(a, v(u(ap))+8)) = 0
ap:
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 32, 4)))
	if bg == 0 {
		goto aq
	}
	Fn9018(m, bg, 1)
	a = m.M
aq:
	if cj != ao&255 {
		goto n
	}
	goto l
ar:
	an = bd
	ao = ak
	goto p
ao:
	bc = 1
	bd = x + bc
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 1))))
	if be != 0 {
		x = bd
		al = be
		am = am + bc
		goto an
	}
	goto ar
q:
	e = Fn17938(m, b+8, 10040240, 0)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	C = *I(p.Add(a, v(u(c))+4))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if C != D {
		goto as
	}
	br = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if br == 0 {
		goto at
	}
	Fn9058(m, br)
	a = m.M
	*I(p.Add(a, v(u(e))+8)) = 0
at:
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	if bs == 0 {
		goto r
	}
	Fn9018(m, bs, 1)
	a = m.M
r:
	h = 3
	goto b
ah:
	if z == 0 {
		goto au
	}
	if y != 0 {
		goto av
	}
au:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if bj == 0 {
		goto aw
	}
	Fn9058(m, bj)
	a = m.M
	*I(p.Add(a, v(u(d))+8)) = 0
aw:
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	if bk == 0 {
		goto ax
	}
	Fn9018(m, bk, 1)
	a = m.M
ax:
	goto q
av:
	aq = 0
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if bl == aq {
		at = z
		au = aq
		goto s
	}
	A = z
	ar = bl
	as = y + 1
ay:
	cl = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	if ar&255 == cl {
		goto az
	}
	at = A
	au = ar
s:
	cm = i(*B(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 1))))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if bp == 0 {
		goto aA
	}
	Fn9058(m, bp)
	a = m.M
	*I(p.Add(a, v(u(d))+8)) = 0
aA:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	if bq == 0 {
		goto aB
	}
	Fn9018(m, bq, 1)
	a = m.M
aB:
	if cm != au&255 {
		goto q
	}
	goto o
aC:
	at = bn
	au = aq
	goto s
az:
	bm = 1
	bn = A + bm
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 1))))
	if bo != 0 {
		A = bn
		ar = bo
		as = as + bm
		goto ay
	}
	goto aC
t:
	f = Fn17938(m, b+8, 10040480, 0)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	F = *I(p.Add(a, v(u(c))+4))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if F != G {
		goto aD
	}
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if bB == 0 {
		goto aE
	}
	Fn9058(m, bB)
	a = m.M
	*I(p.Add(a, v(u(f))+8)) = 0
aE:
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	if bC == 0 {
		goto u
	}
	Fn9018(m, bC, 1)
	a = m.M
u:
	h = 8
	goto b
as:
	if D == 0 {
		goto aF
	}
	if C != 0 {
		goto aG
	}
aF:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if bt == 0 {
		goto aH
	}
	Fn9058(m, bt)
	a = m.M
	*I(p.Add(a, v(u(e))+8)) = 0
aH:
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	if bu == 0 {
		goto aI
	}
	Fn9018(m, bu, 1)
	a = m.M
aI:
	goto t
aG:
	av = 0
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if bv == av {
		ay = D
		az = av
		goto v
	}
	E = D
	aw = bv
	ax = C + 1
aJ:
	co = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if aw&255 == co {
		goto aK
	}
	ay = E
	az = aw
v:
	cp = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 1))))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if bz == 0 {
		goto aL
	}
	Fn9058(m, bz)
	a = m.M
	*I(p.Add(a, v(u(e))+8)) = 0
aL:
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	if bA == 0 {
		goto aM
	}
	Fn9018(m, bA, 1)
	a = m.M
aM:
	if cp != az&255 {
		goto t
	}
	goto r
aN:
	ay = bx
	az = av
	goto v
aK:
	bw = 1
	bx = E + bw
	by = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 1))))
	if by != 0 {
		E = bx
		aw = by
		ax = ax + bw
		goto aJ
	}
	goto aN
w:
	g = Fn17938(m, b+8, 10040528, 0)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto G
aD:
	if G == 0 {
		goto aO
	}
	if F != 0 {
		goto aP
	}
aO:
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if bD == 0 {
		goto aQ
	}
	Fn9058(m, bD)
	a = m.M
	*I(p.Add(a, v(u(f))+8)) = 0
aQ:
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	if bE == 0 {
		goto aR
	}
	Fn9018(m, bE, 1)
	a = m.M
aR:
	goto w
aP:
	aA = 0
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	if bF == aA {
		aD = G
		aE = aA
		goto x
	}
	J = G
	aB = bF
	aC = F + 1
aS:
	cr = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))))
	if aB&255 == cr {
		goto aT
	}
	aD = J
	aE = aB
x:
	cs = i(*B(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 1))))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if bJ == 0 {
		goto aU
	}
	Fn9058(m, bJ)
	a = m.M
	*I(p.Add(a, v(u(f))+8)) = 0
aU:
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	if bK == 0 {
		goto aV
	}
	Fn9018(m, bK, 1)
	a = m.M
aV:
	if cs != aE&255 {
		goto w
	}
	goto u
aW:
	aD = bH
	aE = aA
	goto x
aT:
	bG = 1
	bH = J + bG
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 1))))
	if bI != 0 {
		J = bH
		aB = bI
		aC = aC + bG
		goto aS
	}
	goto aW
H:
	if L == 0 {
		goto aX
	}
	if K != 0 {
		goto aY
	}
aX:
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if bP == 0 {
		goto aZ
	}
	Fn9058(m, bP)
	a = m.M
	*I(p.Add(a, v(u(g))+8)) = 0
aZ:
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	if bQ == 0 {
		goto y
	}
	Fn9018(m, bQ, 1)
	a = m.M
y:
	h = -1
	goto b
aY:
	aF = 0
	bR = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	if bR == aF {
		aI = L
		aJ = aF
		goto z
	}
	N = L
	aG = bR
	aH = K + 1
a0:
	cv = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	if aG&255 == cv {
		goto a1
	}
	aI = N
	aJ = aG
z:
	cw = i(*B(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 1))))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if bV == 0 {
		goto a2
	}
	Fn9058(m, bV)
	a = m.M
	*I(p.Add(a, v(u(g))+8)) = 0
a2:
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	if bW == 0 {
		goto a3
	}
	Fn9018(m, bW, 1)
	a = m.M
a3:
	if cw == aJ&255 {
		goto g
	}
	goto y
A:
	aI = bT
	aJ = aF
	goto z
a1:
	bS = 1
	bT = N + bS
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 1))))
	if bU != 0 {
		N = bT
		aG = bU
		aH = aH + bS
		goto a0
	}
	goto A
	goto A
}
func Fn18585(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var L, N, au, av, aw, ax, h, n, ay, az, aA j
	var aB, b, B, aC, aD, aE, g, aF, O, P, Q, o, aG, R, C, aH i
	var aI, c, aJ, T, aK, aL, U, aM, aN, aO, aP, aQ, d, aR, aS, V i
	var aT, aU, aV, aW, aX, aY, aZ, a0, W, a1, a2, a3, a4, a5, a6, f i
	var a7, a8, a9, ba, q, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl i
	var X, bm, Y, l, D, bn, E, Z, aa, ab, bo, r, bp, ac, bq, ad i
	var s, br, t, bs, w, bt, ae, bu, af, F, bv, bw, ag, bx, by, bz i
	var bA, bB, ah, bC, bD, bE, bF, bG, ai, bH, bI, bJ, bK, bL, G, bM i
	var bN, bO, H, bP, aj, ak, bQ, al, am, bR, bS, bT, an, bU, ao, bV i
	var bW, bX, bY, ap, bZ, b0, aq, b1, b2, b3, b4, b5, b6, b7, b8, b9 i
	var ar, ca, cb, cc, e, cd, ce, cf, cg, ch, ci, K, as, x, cj, ck i
	var y, cl, cm, at, z, cn, co, A, cp i
	_, _, _, _, _, _, _, _, _, _ = aX, a5, bn, bp, bt, bz, bB, bJ, b8, ch
	L = 0
	aB = m.G0
	b = aB - 128
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 116, 4))) = 0
	*J(p.Add(a, v(u(b))+108)) = L
	B = b + 100
	*I(p.Add(a, v(u(b))+96)) = B
	*J(p.Add(a, v(u(b))+100)) = L
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	aD = Fn46838(m, aC, l1, l2, b+108)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto e
	}
	if aD != 0 {
		K = 1
		goto f
	}
	g = 0
n:
	aF = *I(p.Add(a, v(u(b))+112))
	O = *I(p.Add(a, v(u(b))+108))
	P = (aF - O) >> 3
	Q = base.B2i32(u(g) < u(P))
	if u(P) <= u(g) {
		K = Q
		goto f
	}
	o = *I(p.Add(a, v(u(l0))+1028))
	*I(p.Add(a, v(u(b))+48)) = o
	base.MemoryFill(m, b+52, i(0), i(40))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 184, 4)))
	*I(p.Add(a, v(u(b))+92)) = aG
	*I(p.Add(a, v(u(o))+184)) = b + 48
	R = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4))) = R
	N = 0
	*J(p.Add(a, v(u(b))+32)) = N
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = R
	*J(p.Add(a, v(u(b))+16)) = N
	C = g << 3
	au = *J(p.Add(a, base.MemoryEA(m, v(u(O+C)), 0, 8)))
	aH = Fn46992(m, o, au, b+120)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		q = 0
		goto g
	}
	if aH != 0 {
		goto o
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 120, 4)))
	if c != 0 {
		goto p
	}
	e = 6
b:
	cd = i(*S(p.Add(a, v(u(b))+27)))
	if -1 < cd {
		goto q
	}
	ce = *I(p.Add(a, v(u(b))+16))
	Fn9058(m, ce)
	a = m.M
q:
	cf = i(*S(p.Add(a, v(u(b))+43)))
	if -1 < cf {
		goto r
	}
	cg = *I(p.Add(a, v(u(b))+32))
	Fn9058(m, cg)
	a = m.M
r:
	ch = Fn46843(m, b+48)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto e
	}
	if e == 6 {
		goto s
	}
	if e != 0 {
		K = Q
		goto f
	}
s:
	g = g + 1
	goto n
e:
	cm = i(m.ExcTag)
	aA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	at = b + 96
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4)))
	if z == 0 {
		goto t
	}
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	Fn18597(m, at, cn)
	a = m.M
	co = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	Fn18597(m, at, co)
	a = m.M
	Fn9018(m, z, 24)
	a = m.M
t:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	if A == 0 {
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 4))) = A
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 116, 4)))
	Fn9018(m, A, cp-A)
	a = m.M
u:
	{
		m.ExcTag = u(cm)
		m.ExcVals[0] = v(aA)
		m.ExcPending = 1
	}
d:
	return 0
f:
	as = b + 96
	x = *I(p.Add(a, v(u(b))+100))
	if x == 0 {
		goto v
	}
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	Fn18597(m, as, cj)
	a = m.M
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	Fn18597(m, as, ck)
	a = m.M
	Fn9018(m, x, 24)
	a = m.M
v:
	y = *I(p.Add(a, v(u(b))+108))
	if y == 0 {
		goto w
	}
	*I(p.Add(a, v(u(b))+112)) = y
	cl = *I(p.Add(a, v(u(b))+116))
	Fn9018(m, y, cl-y)
	a = m.M
w:
	m.G0 = b + 128
	return K
h:
	ca = *I(p.Add(a, u(c)))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 8, 4)))
	m.T0[cb].(func(*base.Module, i))(m, c)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto d
	}
	e = ar
	goto b
i:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	e = 0
	goto b
x:
	if b1 != 0 {
		e = t
		goto b
	}
	goto j
a:
	b3 = i(m.ExcTag)
	az = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	b4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < b4 {
		goto y
	}
	b5 = *I(p.Add(a, v(u(b))+16))
	Fn9058(m, b5)
	a = m.M
y:
	b6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	if -1 < b6 {
		goto z
	}
	b7 = *I(p.Add(a, v(u(b))+32))
	Fn9058(m, b7)
	a = m.M
z:
	b8 = Fn46843(m, b+48)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto e
	}
	{
		m.ExcTag = u(b3)
		m.ExcVals[0] = v(az)
		m.ExcPending = 1
	}
	goto e
A:
	bf = *I(p.Add(a, u(d)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 8, 4)))
	m.T0[bg].(func(*base.Module, i))(m, d)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto k
	}
	bi = *I(p.Add(a, u(c)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 8, 4)))
	m.T0[bj].(func(*base.Module, i))(m, c)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto k
	}
	bl = *I(p.Add(a, v(u(b))+112))
	X = *I(p.Add(a, v(u(b))+108))
	if u(g) < u((bl-X)>>3) {
		goto B
	}
	Fn18594(m)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto i
o:
	e = 1
	goto b
g:
	bb = i(m.ExcTag)
	ax = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if q == 0 {
		goto C
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 8, 4)))
	m.T0[bd].(func(*base.Module, i))(m, q)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto d
	}
C:
	{
		m.ExcTag = u(bb)
		m.ExcVals[0] = v(ax)
		m.ExcPending = 1
	}
	goto a
p:
	aJ = *I(p.Add(a, v(u(l0))+1028))
	T = 0
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK+-148)), 0, 4)))
	U = c + aL
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 48, 4)))
	av = m.T0[aN].(func(*base.Module, i) j)(m, U)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		f = T
		goto c
	}
	aP = Fn46902(m, aJ, av, b+120)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		f = T
		goto c
	}
	if aP == 0 {
		goto D
	}
	ar = 1
	goto h
c:
	a7 = i(m.ExcTag)
	aw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if f == 0 {
		goto E
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 8, 4)))
	m.T0[a9].(func(*base.Module, i))(m, f)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto d
	}
E:
	{
		m.ExcTag = u(a7)
		m.ExcVals[0] = v(aw)
		m.ExcPending = 1
	}
	q = c
	goto g
D:
	d = *I(p.Add(a, v(u(b))+120))
	if d == 0 {
		ar = 6
		goto h
	}
	aR = *I(p.Add(a, u(c)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR+-48)), 0, 4)))
	V = c + aS
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 20, 4)))
	aV = m.T0[aU].(func(*base.Module, i) i)(m, V)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		f = d
		goto c
	}
	aX = Fn12400(m, b+32, aV)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		f = d
		goto c
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ+-48)), 0, 4)))
	W = d + a0
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 20, 4)))
	a3 = m.T0[a2].(func(*base.Module, i) i)(m, W)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		f = d
		goto c
	}
	a5 = Fn12400(m, b+16, a3)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		f = d
		goto c
	}
	goto A
k:
	goto d
B:
	Y = *I(p.Add(a, v(u(b))+100))
	if Y == 0 {
		goto l
	}
	h = *J(p.Add(a, base.MemoryEA(m, v(u(X+C)), 0, 8)))
	l = Y
	D = B
F:
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8)))
	bn = base.B2i32(v(n) < v(h))
	if v(n) < v(h) {
		goto G
	}
	E = l
H:
	if v(n) < v(h) {
		goto I
	}
	Z = 0
J:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l+Z)), 0, 4)))
	if aa != 0 {
		l = aa
		D = E
		goto F
	}
	if E == B {
		goto l
	}
	if v(n) < v(h) {
		goto K
	}
	ab = l
L:
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(ab)), 16, 8)))
	if v(ay) <= v(h) {
		goto j
	}
l:
	bo = *I(p.Add(a, v(u(b))+16))
	r = i(*S(p.Add(a, v(u(b))+27)))
	bp = base.B2i32(r < 0)
	if r < 0 {
		goto M
	}
	ac = b + 16
N:
	bq = *I(p.Add(a, v(u(b))+20))
	if r < 0 {
		goto O
	}
	ad = r
P:
	s = Fn52155(m, l3, ac, ad)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	t = 1
	if s == 0 {
		e = t
		goto b
	}
	bs = *I(p.Add(a, v(u(b))+32))
	w = i(*S(p.Add(a, v(u(b))+43)))
	bt = base.B2i32(w < 0)
	if w < 0 {
		goto Q
	}
	ae = b + 32
R:
	bu = *I(p.Add(a, v(u(b))+36))
	if w < 0 {
		goto S
	}
	af = w
T:
	F = Fn52155(m, l3, ae, af)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if F == 0 {
		e = t
		goto b
	}
	bw = *I(p.Add(a, base.MemoryEA(m, 0, 17820812, 4)))
	if bw != 2 {
		goto m
	}
	ag = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 108, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 48, 4)))
	bz = m.T0[by].(func(*base.Module, i, i) i)(m, ag, s)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = 0
	ah = *I(p.Add(a, k[5]))
	bC = *I(p.Add(a, k[6]))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 112, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 32, 4)))
	bF = m.T0[bE].(func(*base.Module, i, i, i) i)(m, ah, bC, s)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF == 0 {
		goto m
	}
	ai = *I(p.Add(a, k[5]))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 108, 4)))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 48, 4)))
	bJ = m.T0[bI].(func(*base.Module, i, i) i)(m, ai, F)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
m:
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	G = *I(p.Add(a, v(u(l3))+4))
	if u(bL-G) < 1200 {
		goto U
	}
	*I(p.Add(a, v(u(l3))+4)) = G + 1200
	H = G
V:
	if H == 0 {
		e = t
		goto b
	}
	bP = *I(p.Add(a, v(u(b))+20))
	aj = i(*S(p.Add(a, v(u(b))+27)))
	if aj < 0 {
		goto W
	}
	ak = aj
X:
	bQ = *I(p.Add(a, v(u(b))+36))
	al = i(*S(p.Add(a, v(u(b))+43)))
	if al < 0 {
		goto Y
	}
	am = al
Z:
	bR = Fn18595(m, H, s, ak, F, am)
	a = m.M
	*I(p.Add(a, v(u(b))+12)) = bR
	Fn15138(m, l4, b+12)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = *I(p.Add(a, v(u(b))+112))
	an = *I(p.Add(a, v(u(b))+108))
	if u(g) < u((bT-an)>>3) {
		goto aa
	}
	Fn18594(m)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto i
G:
	E = D
	goto H
I:
	Z = 4
	goto J
K:
	ab = D
	goto L
M:
	ac = bo
	goto N
O:
	ad = bq
	goto P
Q:
	ae = bs
	goto R
S:
	af = bu
	goto T
U:
	bM = Fn52150(m, l3, 1200)
	a = m.M
	bN = m.ExcPending
	if bN == 0 {
		H = bM
		goto V
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	ak = bP
	goto X
Y:
	am = bQ
	goto Z
aa:
	ao = an + C
	Fn18596(m, b+120, b+96, ao, ao)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = *I(p.Add(a, v(u(l0))+1028))
	bX = *I(p.Add(a, v(u(b))+16))
	bY = i(*S(p.Add(a, v(u(b))+27)))
	if bY < 0 {
		goto ab
	}
	ap = b + 16
ac:
	bZ = *I(p.Add(a, v(u(b))+32))
	b0 = i(*S(p.Add(a, v(u(b))+43)))
	if b0 < 0 {
		goto ad
	}
	aq = b + 32
ae:
	b1 = Fn46837(m, bW, ap, aq, b+108)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto x
ab:
	ap = bX
	goto ac
ad:
	aq = bZ
	goto ae
	goto d
}
func Fn18960(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aq, c, q, ar, as, r, at, z, F, s, G, H, t, K, A, au i
	var C, av, e, aw, ax, ay, o, az, aA, aB, aC, aD, aE, aF, aG, aH i
	var aI, aJ, L, aK, aL, aM, aN, aO, N, O, P, E, Q, h, aP, aQ i
	var aR, aS, aT, aU, R, aV, k, aW, aX, aY, aZ, a0, a1, l, a2, a3 i
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, T, w, U, x, V, bd, be i
	var n, bf, bg, bh, bi, bj, bk, bl, bm, bn, W, bo, bp, bq, br, bs i
	var bt, bu, bv, bw, X, bx, y, Y, by, bz, bA, bB, bC, bD, bE, bF i
	var bG, bH, Z, bI, bJ, bK, bL, aa, bM, bN, ab, bO, f, bP, ac, bQ i
	var bR, ad, bS, ae, bT, af, ag, bU, ah, bV, bW, bX, bY, bZ, g i
	var b0, b1, ai, aj, ak, b2, b3, b4, b5, b6 j
	var al, b7, b8, am, an, b9, ca, ao, ap d
	aq = m.G0
	c = aq - 96
	m.G0 = c
	q = 1
	ar = Fn18721(m, l0, l1, l2)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		g = q
		goto c
	}
	r = Fn9646(m, c, 113420)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	z = l1 + 12
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 4, 4)))
	if F == 0 {
		goto f
	}
	s = F
	G = z
i:
	H = Fn28863(m, s, s+16, r)
	a = m.M
	if H != 0 {
		goto j
	}
	t = s
k:
	if H != 0 {
		goto l
	}
	K = 0
m:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(s+K)), 0, 4)))
	if A != 0 {
		s = A
		G = t
		goto i
	}
	if t == z {
		goto f
	}
	au = Fn28863(m, A, r, t+16)
	a = m.M
	if au == 0 {
		C = t
		goto n
	}
f:
	C = z
n:
	if C != l1+12 {
		goto o
	}
	e = 0
p:
	aw = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < aw {
		goto q
	}
	ax = *I(p.Add(a, u(r)))
	ay = *I(p.Add(a, v(u(r))+8))
	Fn9018(m, ax, ay&2147483647)
	a = m.M
q:
	if e != 0 {
		goto r
	}
	o = Fn9646(m, c, 113420)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn18711(m, l2, o)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto s
	}
	bX = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < bX {
		g = q
		goto c
	}
	bY = *I(p.Add(a, u(o)))
	bZ = *I(p.Add(a, v(u(o))+8))
	Fn9018(m, bY, bZ&2147483647)
	a = m.M
	g = q
c:
	m.G0 = c + 96
	return g
a:
	return 0
j:
	t = G
	goto k
l:
	K = 4
	goto m
o:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 28, 4)))
	e = av
	goto p
r:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 8, 4)))
	aH = m.T0[aG].(func(*base.Module, i) i)(m, e)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 7 {
		goto t
	}
	Fn18714(m, l2, e, 16)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	g = q
	goto c
s:
	aB = i(m.ExcTag)
	b0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aC {
		goto u
	}
	aD = *I(p.Add(a, u(o)))
	aE = *I(p.Add(a, v(u(o))+8))
	Fn9018(m, aD, aE&2147483647)
	a = m.M
u:
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(b0)
		m.ExcPending = 1
	}
	goto a
t:
	L = l0 + 72
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	aL = *I(p.Add(a, v(u(e))+8))
	aM = Fn18948(m, L, (aK-aL)>>2)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 0 {
		g = q
		goto c
	}
	aO = *I(p.Add(a, v(u(e))+12))
	N = *I(p.Add(a, v(u(e))+8))
	if aO == N {
		goto g
	}
	O = 0
	P = N
	E = O
	Q = O
v:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(P+E)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 8, 4)))
	aR = m.T0[aQ].(func(*base.Module, i) i)(m, h)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 7 {
		goto w
	}
	Fn18714(m, l2, h, 16)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
e:
	g = 1
	goto c
g:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if ag != 0 {
		goto x
	}
	Fn18709(m, l2, 36)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	g = q
	goto c
w:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	R = *I(p.Add(a, v(u(h))+8))
	if 15 < u(aU-R) {
		goto y
	}
	Fn18714(m, l2, h, 18)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto e
y:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 8, 4)))
	aY = m.T0[aX].(func(*base.Module, i) i)(m, k)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 4 {
		goto z
	}
	Fn18714(m, l2, k, 16)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto e
z:
	a1 = *I(p.Add(a, v(u(h))+8))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 12, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 8, 4)))
	a4 = m.T0[a3].(func(*base.Module, i) i)(m, l)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 != 3 {
		goto A
	}
	b1 = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	aj = b1
B:
	T = *I(p.Add(a, v(u(h))+8))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 1))) = b(x)
	*I(p.Add(a, v(u(c))+88)) = x
	V = 15060140
	*I(p.Add(a, v(u(c))+84)) = V
	ak = 0
	*J(p.Add(a, v(u(c))+76)) = ak
	*B(p.Add(a, v(u(c))+72)) = b(x)
	*I(p.Add(a, v(u(c))+68)) = x
	*I(p.Add(a, v(u(c))+64)) = V
	*J(p.Add(a, v(u(c))+56)) = ak
	bd = Fn18723(m, l0, U, c+76, l2)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	n = 1
	if bd != 0 {
		f = n
		goto d
	}
	bf = Fn18723(m, l0, w, c+56, l2)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	if bf != 0 {
		f = n
		goto d
	}
	al = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	if base.F64_lt(al, d(0)) != 0 {
		goto C
	}
	if base.F64_gt(al, d(1)) == 0 {
		goto D
	}
C:
	Fn18714(m, l2, k, 25)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	f = n
d:
	bP = i(*B(p.Add(a, v(u(c))+72)))
	if bP != 1 {
		goto E
	}
	ac = 0
	*I(p.Add(a, v(u(c))+68)) = ac
	*B(p.Add(a, v(u(c))+72)) = b(ac)
	bQ = *I(p.Add(a, v(u(c))+56))
	Fn9058(m, bQ)
	a = m.M
E:
	bR = i(*B(p.Add(a, v(u(c))+92)))
	if bR != 1 {
		goto F
	}
	ad = 0
	*I(p.Add(a, v(u(c))+88)) = ad
	*B(p.Add(a, v(u(c))+92)) = b(ad)
	bS = *I(p.Add(a, v(u(c))+76))
	Fn9058(m, bS)
	a = m.M
F:
	if f != 0 {
		goto e
	}
	ae = Q + 1
	bT = *I(p.Add(a, v(u(e))+12))
	af = *I(p.Add(a, v(u(e))+8))
	if u((bT-af)>>2) <= u(ae) {
		goto g
	}
	P = af
	E = E + 4
	Q = ae
	goto v
A:
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 1))))
	if a6 != 0 {
		goto h
	}
	a7 = *I(p.Add(a, u(l)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 8, 4)))
	a9 = m.T0[a8].(func(*base.Module, i) i)(m, l)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 != 2 {
		goto h
	}
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	if 0 < ai {
		aj = ai
		goto B
	}
	Fn18714(m, l2, l, 26)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto e
h:
	Fn18714(m, l2, l, 16)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto e
b:
	bK = i(m.ExcTag)
	b6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 1))))
	if bL != 1 {
		goto G
	}
	aa = 0
	*I(p.Add(a, v(u(c))+68)) = aa
	*B(p.Add(a, v(u(c))+72)) = b(aa)
	bM = *I(p.Add(a, v(u(c))+56))
	Fn9058(m, bM)
	a = m.M
G:
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 1))))
	if bN != 1 {
		goto H
	}
	ab = 0
	*I(p.Add(a, v(u(c))+88)) = ab
	*B(p.Add(a, v(u(c))+92)) = b(ab)
	bO = *I(p.Add(a, v(u(c))+76))
	Fn9058(m, bO)
	a = m.M
H:
	{
		m.ExcTag = u(bK)
		m.ExcVals[0] = v(b6)
		m.ExcPending = 1
	}
	goto a
D:
	bi = Fn18690(m, l2, c+76)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	if bi == 0 {
		goto I
	}
	Fn18714(m, l2, U, 28)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	f = n
	goto d
I:
	bl = Fn18690(m, l2, c+56)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	if bl == 0 {
		goto J
	}
	Fn18714(m, l2, w, 28)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	f = n
	goto d
J:
	W = *I(p.Add(a, v(u(c))+84))
	bo = *I(p.Add(a, v(u(c))+76))
	bp = *I(p.Add(a, v(u(c))+80))
	bq = *I(p.Add(a, v(u(c))+56))
	br = *I(p.Add(a, v(u(c))+60))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 112, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 12, 4)))
	bu = m.T0[bt].(func(*base.Module, i, i, i, i, i) i)(m, W, bo, bp, bq, br)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	if -1 < bu {
		goto K
	}
	Fn18714(m, l2, w, 31)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	f = n
	goto d
K:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if X != 0 {
		goto L
	}
	b7 = *D(p.Add(a, v(u(k))+8))
	an = b7
M:
	*J(p.Add(a, v(u(c))+48)) = aj
	*D(p.Add(a, v(u(c))+40)) = an
	Z = 0
	*B(p.Add(a, v(u(c))+36)) = b(Z)
	b2 = *J(p.Add(a, v(u(c))+84))
	*J(p.Add(a, v(u(c))+28)) = b2
	b3 = *J(p.Add(a, v(u(c))+76))
	*J(p.Add(a, v(u(c))+20)) = b3
	*B(p.Add(a, v(u(c))+16)) = b(Z)
	b4 = *J(p.Add(a, v(u(c))+64))
	*J(p.Add(a, v(u(c))+8)) = b4
	b5 = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, u(c))) = b5
	bI = Fn18949(m, L, c)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto b
	}
	f = bI
	goto d
L:
	bx = *I(p.Add(a, v(u(l0))+76))
	y = bx + X*56
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(y+-28)), 0, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(y+-36)), 0, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(y+-32)), 0, 4)))
	bA = *I(p.Add(a, v(u(c))+56))
	bB = *I(p.Add(a, v(u(c))+60))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 112, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 12, 4)))
	bE = m.T0[bD].(func(*base.Module, i, i, i, i, i) i)(m, Y, by, bz, bA, bB)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	if bE < 0 {
		goto N
	}
	Fn18714(m, l2, w, 30)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	f = n
	goto d
N:
	b8 = *D(p.Add(a, base.MemoryEA(m, v(u(y+-16)), 0, 8)))
	am = *D(p.Add(a, v(u(k))+8))
	if base.F64_ge(b8, am) == 0 {
		an = am
		goto M
	}
	Fn18714(m, l2, k, 32)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto b
	}
	f = n
	goto d
x:
	ah = 1
	bV = *I(p.Add(a, v(u(l0))+76))
	b9 = *D(p.Add(a, base.MemoryEA(m, v(u(bV+ag*56+-16)), 0, 8)))
	ca = *D(p.Add(a, v(u(l0))+16))
	ao = base.F64_add(base.F64_promote_f32(base.F32_demote_f64(base.F64_add(b9, ca))), d(-1))
	ap = d(0)
	if base.F64_gt(ao, ap)|base.F64_lt(ao, ap) != ah {
		g = 0
		goto c
	}
	Fn18709(m, l2, 34)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	g = ah
	goto c
}
func Fn19018(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bZ, c, t, b0, b1, G, b2, at, aR, H, aS, aT, K, aU, au, b3 i
	var av, b4, e, b5, b6, b7, n, b8, b9, ca, cb, cc, cd, ce, cf, cg i
	var ch, ci, aV, cj, ck, cl, cm, cn, aW, aX, aY, aZ, a0, a1, a2, aw i
	var a3, h, co, cp, cq, cr, cs, ct, a4, cu, k, cv, cw, cx, cy, cz i
	var cA, l, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, a5, X, a6 i
	var Y, a7, cM, cN, cO, cP, cQ, cR, ax, cS, cT, cU, cV, cW, cX, cY i
	var cZ, c0, c1, c2, a8, a9, Z, ay, c3, aa, ab, c4, c5, c6, ba, bb i
	var bc, L, N, bd, be, az, c7, w, c8, ac, o, aA, aB, c9, x, da i
	var ad, aC, q, aD, y, bf, db, aE, z, bg, dc, ae, aF, dd, bh, bi i
	var O, bj, P, bk, af, ag, ah, Q, de, bl, bm, df, aG, bn, dg, bo i
	var bp, dh, bq, di, aH, br, bs, ai, aI, dj, aj, ak, dk, dl, dm, bt i
	var bu, bv, R, T, bw, bx, aJ, dn, A, do, al, r, aK, aL, dp, C i
	var dq, am, aM, s, aN, E, by, dr, aO, F, bz, ds, an, aP, dt, bA i
	var bB, U, bC, V, bD, ao, ap, aq, W, du, bE, bF, dv, aQ, bG, dw i
	var bH, bI, dx, dy, f, bJ, dz, ar, dA, bK, dB, as, bL, dC, bM, dD i
	var dE, bN, dF, bO, bP, dG, bQ, dH, dI, dJ, dK, dL, g i
	var dM, dN, bR, bS, bT, dO, dP, dQ, dR, dS, dT, dU, dV j
	var bU, dW, dX, bV, bW, dY, dZ, bX, bY d
	bZ = m.G0
	c = bZ - 352
	m.G0 = c
	t = 1
	b0 = Fn18721(m, l0, l1, l2)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if b0 != 0 {
		g = t
		goto c
	}
	G = Fn9646(m, c+112, 113420)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	at = l1 + 12
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 4, 4)))
	if aR == 0 {
		goto g
	}
	H = aR
	aS = at
t:
	aT = Fn28863(m, H, H+16, G)
	a = m.M
	if aT != 0 {
		goto u
	}
	K = H
v:
	if aT != 0 {
		goto w
	}
	aU = 0
x:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(H+aU)), 0, 4)))
	if au != 0 {
		H = au
		aS = K
		goto t
	}
	if K == at {
		goto g
	}
	b3 = Fn28863(m, au, G, K+16)
	a = m.M
	if b3 == 0 {
		av = K
		goto y
	}
g:
	av = at
y:
	if av != l1+12 {
		goto z
	}
	e = 0
A:
	b5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(G)), 11, 1))))
	if -1 < b5 {
		goto B
	}
	b6 = *I(p.Add(a, u(G)))
	b7 = *I(p.Add(a, v(u(G))+8))
	Fn9018(m, b6, b7&2147483647)
	a = m.M
B:
	if e != 0 {
		goto C
	}
	n = Fn9646(m, c+112, 113420)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	Fn18711(m, l2, n)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto D
	}
	dJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < dJ {
		g = t
		goto c
	}
	dK = *I(p.Add(a, u(n)))
	dL = *I(p.Add(a, v(u(n))+8))
	Fn9018(m, dK, dL&2147483647)
	a = m.M
	g = t
c:
	m.G0 = c + 352
	return g
a:
	return 0
u:
	K = aS
	goto v
w:
	aU = 4
	goto x
z:
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 28, 4)))
	e = b4
	goto A
C:
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 8, 4)))
	cg = m.T0[cf].(func(*base.Module, i) i)(m, e)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if cg == 7 {
		goto E
	}
	Fn18714(m, l2, e, 16)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	g = t
	goto c
D:
	ca = i(m.ExcTag)
	dM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cb = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < cb {
		goto F
	}
	cc = *I(p.Add(a, u(n)))
	cd = *I(p.Add(a, v(u(n))+8))
	Fn9018(m, cc, cd&2147483647)
	a = m.M
F:
	{
		m.ExcTag = u(ca)
		m.ExcVals[0] = v(dM)
		m.ExcPending = 1
	}
	goto a
E:
	aV = l0 + 72
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	ck = *I(p.Add(a, v(u(e))+8))
	cl = Fn19007(m, aV, (cj-ck)>>2)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if cl != 0 {
		g = t
		goto c
	}
	cn = *I(p.Add(a, v(u(e))+12))
	aW = *I(p.Add(a, v(u(e))+8))
	if cn == aW {
		goto h
	}
	aX = c + 20
	aY = c + 76
	aZ = c + 260
	a0 = c + 316
	a1 = 0
	a2 = aW
	aw = a1
	a3 = a1
G:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(a2+aw)), 0, 4)))
	co = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 8, 4)))
	cq = m.T0[cp].(func(*base.Module, i) i)(m, h)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if cq == 7 {
		goto H
	}
	Fn18714(m, l2, h, 16)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
b:
	g = 1
	goto c
h:
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if bP != 0 {
		goto I
	}
	Fn18709(m, l2, 36)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	g = t
	goto c
H:
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	a4 = *I(p.Add(a, v(u(h))+8))
	if 15 < u(ct-a4) {
		goto J
	}
	Fn18714(m, l2, h, 18)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto b
J:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 8, 4)))
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(cv)), 8, 4)))
	cx = m.T0[cw].(func(*base.Module, i) i)(m, k)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if cx == 4 {
		goto K
	}
	Fn18714(m, l2, k, 16)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto b
K:
	cA = *I(p.Add(a, v(u(h))+8))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(cA)), 12, 4)))
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(cB)), 8, 4)))
	cD = m.T0[cC].(func(*base.Module, i) i)(m, l)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if cD != 3 {
		goto L
	}
	dN = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	bS = dN
M:
	a5 = *I(p.Add(a, v(u(h))+8))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 4, 4)))
	Y = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 316, 4))) = Y
	*I(p.Add(a, v(u(c))+312)) = a0
	a7 = 9
	*I(p.Add(a, v(u(c))+304)) = a7
	*B(p.Add(a, v(u(c))+308)) = b(Y)
	bT = 1
	*J(p.Add(a, v(u(c))+296)) = bT
	*I(p.Add(a, v(u(c))+260)) = Y
	*I(p.Add(a, v(u(c))+256)) = aZ
	*I(p.Add(a, v(u(c))+248)) = a7
	*B(p.Add(a, v(u(c))+252)) = b(Y)
	*J(p.Add(a, v(u(c))+240)) = bT
	cM = Fn18727(m, l0, a6, c+296, l2)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if cM != 0 {
		goto b
	}
	cO = Fn18727(m, l0, X, c+240, l2)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if cO != 0 {
		goto b
	}
	bU = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	if base.F64_lt(bU, d(0)) != 0 {
		goto N
	}
	if base.F64_gt(bU, d(1)) == 0 {
		goto O
	}
N:
	Fn18714(m, l2, k, 25)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto b
L:
	cF = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 1))))
	if cF != 0 {
		goto i
	}
	cG = *I(p.Add(a, u(l)))
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(cG)), 8, 4)))
	cI = m.T0[cH].(func(*base.Module, i) i)(m, l)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if cI != 2 {
		goto i
	}
	bR = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	if 0 < bR {
		bS = bR
		goto M
	}
	Fn18714(m, l2, l, 26)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto b
i:
	Fn18714(m, l2, l, 16)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto b
O:
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if cR == 0 {
		goto d
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if ax == 0 {
		goto d
	}
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(cS)), 40, 4)))
	cU = m.T0[cT].(func(*base.Module, i, i) i)(m, ax, c+296)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if cU != 0 {
		goto P
	}
	cW = *I(p.Add(a, u(l2)))
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(cW)), 8964, 4)))
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(cX)), 72, 4)))
	if cY != 3 {
		goto d
	}
P:
	Fn18714(m, l2, a6, 28)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto b
d:
	c0 = Fn18694(m, l2, c+240)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if c0 == 0 {
		goto Q
	}
	Fn18714(m, l2, X, 28)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto b
Q:
	a8 = i(*B(p.Add(a, v(u(c))+308)))
	a9 = i(*B(p.Add(a, v(u(c))+252)))
	if a8 != a9 {
		goto R
	}
	Z = c + 296
	ay = c + 240
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 4, 4)))
	aa = 8
	ab = 9
	c4 = base.I32_div_s(c3+aa, ab)
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	c6 = base.I32_div_s(c5+aa, ab)
	ba = *I(p.Add(a, u(ay)))
	bb = base.I32_div_s(ba+aa, ab)
	bc = 2
	L = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 16, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 16, 4)))
	bd = *I(p.Add(a, u(Z)))
	be = base.I32_div_s(bd+aa, ab)
	az = N + be<<(uint(bc)%32)
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if c7 != 0 {
		o = N
		aA = be
		goto S
	}
	if bd < 1 {
		ac = N
		goto j
	}
	w = N + 4
T:
	if u(az) <= u(w) {
		ac = w
		goto j
	}
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if c8 == 0 {
		w = w + 4
		goto T
	}
	ac = w
j:
	o = ac
	aA = (az - ac) >> 2
S:
	aB = L + bb<<(uint(bc)%32)
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if c9 != 0 {
		aC = bb
		q = L
		goto U
	}
	if ba < 1 {
		ad = L
		goto k
	}
	x = L + 4
V:
	if u(aB) <= u(x) {
		ad = x
		goto k
	}
	da = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if da == 0 {
		x = x + 4
		goto V
	}
	ad = x
k:
	aC = (aB - ad) >> 2
	q = ad
U:
	if aC <= aA {
		goto W
	}
	aG = 1
l:
	bn = aG
X:
	dg = i(*B(p.Add(a, v(u(Z))+12)))
	if dg == bn {
		goto Y
	}
	bo = -1
Z:
	bp = bo
aa:
	if bp < 0 {
		goto m
	}
ab:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if bq != 0 {
		goto ac
	}
	dW = *D(p.Add(a, v(u(k))+8))
	bW = dW
ad:
	dO = *J(p.Add(a, base.MemoryEA(m, v(u(c+248)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = dO
	dP = *J(p.Add(a, v(u(c))+240))
	*J(p.Add(a, v(u(c))+56)) = dP
	base.MemoryCopy(m, aY, aZ, i(36))
	dQ = *J(p.Add(a, base.MemoryEA(m, v(u(c+304)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = dQ
	*I(p.Add(a, v(u(c))+72)) = aY
	dR = *J(p.Add(a, v(u(c))+296))
	*J(p.Add(a, u(c))) = dR
	base.MemoryCopy(m, aX, a0, i(36))
	*I(p.Add(a, v(u(c))+16)) = aX
	f = c + 112
	bJ = c + 56
	dS = *J(p.Add(a, base.MemoryEA(m, v(u(bJ)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = dS
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 4))) = dz
	dT = *J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+120)), 0, 8))) = dT
	ar = 20
ae:
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(bJ+ar)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+ar)), 0, 4))) = dA
	bK = ar + 4
	if bK != 56 {
		ar = bK
		goto ae
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4))) = c + 132
	dU = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 8))) = dU
	dV = *J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = dV
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 4))) = dB
	as = 20
af:
	bL = 56
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(c+as)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+as+bL)), 0, 4))) = dC
	bM = as + 4
	if bM != bL {
		as = bM
		goto af
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 120, 8))) = bS
	*D(p.Add(a, v(u(f))+112)) = bW
	*I(p.Add(a, v(u(f))+72)) = c + 188
	dD = Fn19008(m, aV, f)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	if dD != 0 {
		goto b
	}
	bN = a3 + 1
	dF = *I(p.Add(a, v(u(e))+12))
	bO = *I(p.Add(a, v(u(e))+8))
	if u((dF-bO)>>2) <= u(bN) {
		goto h
	}
	a2 = bO
	aw = aw + 4
	a3 = bN
	goto G
m:
	Fn18714(m, l2, X, 31)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto b
R:
	if u(a8) <= u(a9) {
		goto ab
	}
	goto m
W:
	if aC != aA {
		goto n
	}
	aD = c6<<2 + -4
ag:
	y = az + aD
	bf = base.B2i32(u(y) < u(o))
	if u(y) < u(o) {
		goto ah
	}
	db = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if db == 0 {
		aD = aD + -4
		goto ag
	}
ah:
	aE = c4<<2 + -4
ai:
	z = aB + aE
	bg = base.B2i32(u(z) < u(q))
	if u(z) < u(q) {
		goto aj
	}
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if dc == 0 {
		aE = aE + -4
		goto ai
	}
aj:
	if u(o) <= u(y) {
		goto ak
	}
	af = o
	ag = q
	ah = bf
	Q = bg
e:
	if ah != 0 {
		goto al
	}
	if Q != 0 {
		goto n
	}
	de = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	bl = af
	bm = de
am:
	df = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 4)))
	aG = base.B2i32(df < bm)
	goto l
n:
	bn = 0
	goto X
al:
	if Q != 0 {
		goto an
	}
	aG = 1
	goto l
ak:
	if u(z) < u(q) {
		af = o
		ag = q
		ah = bf
		Q = bg
		goto e
	}
	ae = o
	aF = q
ao:
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	if dd != bh {
		bl = ae
		bm = bh
		goto am
	}
	bi = 4
	O = aF + bi
	bj = base.B2i32(u(z) < u(O))
	P = ae + bi
	bk = base.B2i32(u(y) < u(P))
	if u(y) < u(P) {
		af = P
		ag = O
		ah = bk
		Q = bj
		goto e
	}
	if u(O) <= u(z) {
		ae = P
		aF = O
		goto ao
	}
	af = P
	ag = O
	ah = bk
	Q = bj
	goto e
an:
	bp = 0
	goto aa
Y:
	bo = 1
	goto Z
ac:
	di = *I(p.Add(a, v(u(l0))+76))
	aH = di + bq<<7
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(aH+-60)), 0, 1))))
	bs = i(*B(p.Add(a, v(u(c))+252)))
	if br != bs {
		goto ap
	}
	ai = aH + -72
	aI = c + 240
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 4, 4)))
	aj = 8
	ak = 9
	dk = base.I32_div_s(dj+aj, ak)
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 4, 4)))
	dm = base.I32_div_s(dl+aj, ak)
	bt = *I(p.Add(a, u(aI)))
	bu = base.I32_div_s(bt+aj, ak)
	bv = 2
	R = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 16, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 16, 4)))
	bw = *I(p.Add(a, u(ai)))
	bx = base.I32_div_s(bw+aj, ak)
	aJ = T + bx<<(uint(bv)%32)
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	if dn != 0 {
		r = T
		aK = bx
		goto aq
	}
	if bw < 1 {
		al = T
		goto o
	}
	A = T + 4
ar:
	if u(aJ) <= u(A) {
		al = A
		goto o
	}
	do = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if do == 0 {
		A = A + 4
		goto ar
	}
	al = A
o:
	r = al
	aK = (aJ - al) >> 2
aq:
	aL = R + bu<<(uint(bv)%32)
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if dp != 0 {
		aM = bu
		s = R
		goto as
	}
	if bt < 1 {
		am = R
		goto p
	}
	C = R + 4
at:
	if u(aL) <= u(C) {
		am = C
		goto p
	}
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if dq == 0 {
		C = C + 4
		goto at
	}
	am = C
p:
	aM = (aL - am) >> 2
	s = am
as:
	if aM <= aK {
		goto au
	}
	aQ = 1
q:
	bG = aQ
av:
	dw = i(*B(p.Add(a, v(u(ai))+12)))
	if dw == bG {
		goto aw
	}
	bH = -1
ax:
	bI = bH
ay:
	if 0 <= bI {
		goto r
	}
az:
	dX = *D(p.Add(a, base.MemoryEA(m, v(u(aH+-16)), 0, 8)))
	bV = *D(p.Add(a, v(u(k))+8))
	if base.F64_ge(dX, bV) == 0 {
		bW = bV
		goto ad
	}
	Fn18714(m, l2, k, 32)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto b
r:
	Fn18714(m, l2, X, 30)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto b
ap:
	if u(bs) < u(br) {
		goto az
	}
	goto r
au:
	if aM != aK {
		goto s
	}
	aN = dm<<2 + -4
aA:
	E = aJ + aN
	by = base.B2i32(u(E) < u(r))
	if u(E) < u(r) {
		goto aB
	}
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if dr == 0 {
		aN = aN + -4
		goto aA
	}
aB:
	aO = dk<<2 + -4
aC:
	F = aL + aO
	bz = base.B2i32(u(F) < u(s))
	if u(F) < u(s) {
		goto aD
	}
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if ds == 0 {
		aO = aO + -4
		goto aC
	}
aD:
	if u(r) <= u(E) {
		goto aE
	}
	ao = r
	ap = s
	aq = by
	W = bz
f:
	if aq != 0 {
		goto aF
	}
	if W != 0 {
		goto s
	}
	du = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	bE = ao
	bF = du
aG:
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 0, 4)))
	aQ = base.B2i32(dv < bF)
	goto q
s:
	bG = 0
	goto av
aF:
	if W != 0 {
		goto aH
	}
	aQ = 1
	goto q
aE:
	if u(F) < u(s) {
		ao = r
		ap = s
		aq = by
		W = bz
		goto f
	}
	an = r
	aP = s
aI:
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	if dt != bA {
		bE = an
		bF = bA
		goto aG
	}
	bB = 4
	U = aP + bB
	bC = base.B2i32(u(F) < u(U))
	V = an + bB
	bD = base.B2i32(u(E) < u(V))
	if u(E) < u(V) {
		ao = V
		ap = U
		aq = bD
		W = bC
		goto f
	}
	if u(U) <= u(F) {
		an = V
		aP = U
		goto aI
	}
	ao = V
	ap = U
	aq = bD
	W = bC
	goto f
aH:
	bI = 0
	goto ay
aw:
	bH = 1
	goto ax
I:
	bQ = 1
	dH = *I(p.Add(a, v(u(l0))+76))
	dY = *D(p.Add(a, base.MemoryEA(m, v(u(dH+bP<<7+-16)), 0, 8)))
	dZ = *D(p.Add(a, v(u(l0))+16))
	bX = base.F64_add(base.F64_promote_f32(base.F32_demote_f64(base.F64_add(dY, dZ))), d(-1))
	bY = d(0)
	if base.F64_gt(bX, bY)|base.F64_lt(bX, bY) != bQ {
		g = 0
		goto c
	}
	Fn18709(m, l2, 34)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	g = bQ
	goto c
}
func Fn22755(m *base.Module, l0 int32) int32 {
	a := m.M
	var aA, c, g, aB, aC, aD, o, aE, T, aF, aG, aH, aI, A, e, aJ i
	var aK, aL, W, aM, X, aN, aO, aP, aQ, Y, C, aR, aS, aT, aU, Z i
	var aa, ab, D, ac, aV, ad, aW, q, aX, aY, E, aZ, a0, a1, a2, F i
	var d, a3, a4, r, s, a5, ae, a6, a7, a8, af, ag, a9, ba, bb, bc i
	var bd, ah, be, bf, bg, f, G, ai, bh, bi, aj, bj, ak, t, bk, al i
	var H, bl, bm, am, bn, an, w, bo, bp, bq, br, ao, bs, bt, x, ap i
	var aq, bu, bv, h, bw, bx, by, bz, bA, bB, bC, bD, l, bE, bF, ar i
	var as, K, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, at, bQ, bR, bS i
	var bT, bU, bV, L, y, N, bW, bX, bY, bZ, n, O, b0, b1, b2, b3 i
	var P, b4, au, b5, Q, b6, b7, b8, b9, av, ca, R, cb, cc, aw, z i
	var cd, ax, ce, cf, cg, ch, ay i
	var ci, cj, ck, az, cl, cm, cn, co, cp, cq, cr j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aG, aH, aP, a7, a8, a9, bb, bh, bl, bM, bS, bU, b6, cf, cg
	aA = m.G0
	c = aA - 800
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4584, 4)))
	if aB != 0 {
		goto p
	}
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 9228, 1))))
	if aC != 1 {
		goto q
	}
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 473031
	Fn52178(m, 6120, 0, c)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	ay = 1
r:
	m.G0 = c + 800
	return ay
q:
	ci = *J(p.Add(a, v(u(g))+v(k[7])))
	cj = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, i(0), i(14770832), 8))), base.Ui64(j(1))))
	o = g + 3128
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if aE&15 != 0 {
		goto s
	}
	T = 0
	aF = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, o, i(4), 4))), base.Ui32(T), base.Ui32(i(10))))
	if aF == T {
		goto t
	}
s:
	aG = Fn9547(m, o, 0)
	a = m.M
t:
	*J(p.Add(a, v(u(g))+v(k[7]))) = cj + 1
	aH = Fn9550(m, o)
	a = m.M
	Fn22742(m, l0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	A = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 1))) = b(A)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = 0
	e = *I(p.Add(a, v(u(l0))+76))
	ck = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*I(p.Add(a, v(u(e))+8)) = A
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	*I(p.Add(a, v(u(e))+20)) = A
	*I(p.Add(a, v(u(c))+60)) = 9761244
	*J(p.Add(a, v(u(c))+64)) = ck
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = aJ
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 5884, 4)))
	*I(p.Add(a, v(u(e))+v(k[8]))) = c + 60
	az = *J(p.Add(a, v(u(e))+v(k[9])))
	*I(p.Add(a, v(u(e))+v(k[9]))) = e + 5872
	aL = *I(p.Add(a, v(u(e))+v(k[10])))
	*I(p.Add(a, v(u(e))+v(k[10]))) = e + 5876
	*J(p.Add(a, v(u(c))+52)) = az
	W = Fn22743(m, c+136, e, 1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	if X != 0 {
		goto u
	}
	*I(p.Add(a, v(u(c))+24)) = 913888
	*I(p.Add(a, v(u(c))+20)) = 308417
	*I(p.Add(a, v(u(c))+16)) = 4
	Fn52178(m, 1243, 0, c+16)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
v:
	Q = 1
i:
	b6 = Fn22744(m, W)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = *I(p.Add(a, v(u(l0))+76))
	Fn24135(m, b8)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	av = *I(p.Add(a, v(u(l0))+76))
	*J(p.Add(a, base.MemoryEA(m, v(u(av)), 5876, 8))) = az
	*I(p.Add(a, v(u(av))+v(k[10]))) = aL
	ca = *I(p.Add(a, v(u(l0))+80))
	*I(p.Add(a, v(u(l0))+84)) = ca
	R = *I(p.Add(a, v(u(l0))+76))
	cb = *I(p.Add(a, v(u(c))+76))
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 20, 4))) = cb
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 5884, 4))) = aK
	cr = *J(p.Add(a, v(u(c))+64))
	*J(p.Add(a, v(u(R))+8)) = cr
	*I(p.Add(a, v(u(c))+48)) = c + 52
	*I(p.Add(a, v(u(c))+52)) = c + 48
	Fn22745(m, l0)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	aw = *I(p.Add(a, v(u(l0))+76))
	z = aw + 3128
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if cd&15 != 0 {
		goto w
	}
	ax = 0
	ce = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, z, i(4), 4))), base.Ui32(ax), base.Ui32(i(10))))
	if ce == ax {
		goto x
	}
w:
	cf = Fn9547(m, z, 0)
	a = m.M
x:
	*J(p.Add(a, base.MemoryEA(m, v(u(aw)), 6184, 8))) = ci
	cg = Fn9550(m, z)
	a = m.M
	Fn22746(m, l0)
	a = m.M
	ch = m.ExcPending
	if ch == 0 {
		ay = Q
		goto r
	}
a:
	return 0
j:
	y = *I(p.Add(a, v(u(l0))+76))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 9076, 4))) = aX
	N = *I(p.Add(a, v(u(y))+v(k[11])))
	if N == 0 {
		n = y
		goto k
	}
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 20, 4)))
	bX = *I(p.Add(a, base.MemoryEA(m, 0, 17708196, 4)))
	if u(bW) <= u(bX) {
		n = y
		goto k
	}
	Fn23191(m, N)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = *I(p.Add(a, v(u(l0))+76))
	n = bZ
k:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 6348, 4)))
	if O == 0 {
		P = n
		goto l
	}
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 20, 4)))
	b1 = *I(p.Add(a, base.MemoryEA(m, 0, 17708196, 4)))
	if u(b0) <= u(b1) {
		P = n
		goto l
	}
	Fn23191(m, O)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = *I(p.Add(a, v(u(l0))+76))
	P = b3
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 6268, 4))) = aY
	b4 = i(*B(p.Add(a, v(u(c))+132)))
	if b4 != 1 {
		Q = L
		goto i
	}
	au = 0
	*I(p.Add(a, v(u(c))+128)) = au
	*B(p.Add(a, v(u(c))+132)) = b(au)
	b5 = *I(p.Add(a, v(u(c))+116))
	Fn9058(m, b5)
	a = m.M
	Q = L
	goto i
m:
	bU = Fn22751(m, c+80)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	L = bE
	goto j
b:
	bR = i(m.ExcTag)
	cq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bS = Fn22744(m, W)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	{
		m.ExcTag = u(bR)
		m.ExcVals[0] = v(cq)
		m.ExcPending = 1
	}
	goto a
u:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 20, 4)))
	if aO != 4 {
		goto y
	}
	aP = Fn22750(m, l0, 0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
y:
	Y = *I(p.Add(a, v(u(l0))+76))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 9012, 4)))
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 1))))
	if aR != 1 {
		goto z
	}
	aS = *I(p.Add(a, u(C)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 24, 4)))
	cl = *J(p.Add(a, base.MemoryEA(m, 0, 10807888, 8)))
	*J(p.Add(a, v(u(c))+40)) = cl
	m.T0[aT].(func(*base.Module, i, i, i))(m, C, Y, c+40)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
z:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4)))
	aa = *I(p.Add(a, v(u(l0))+220))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 36, 4)))
	if ab == 0 {
		goto A
	}
	D = Z + 4
	ac = ab
B:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if aV == 243 {
		goto C
	}
	ad = ac + -1
	if ad != 0 {
		D = D + 28
		ac = ad
		goto B
	}
A:
	q = *I(p.Add(a, v(u(l0))+76))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 9076, 4)))
	*I(p.Add(a, v(u(q))+v(k[12]))) = 1
	aY = *I(p.Add(a, v(u(q))+v(k[13])))
	E = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 1))) = b(E)
	*I(p.Add(a, v(u(c))+128)) = E
	*J(p.Add(a, v(u(c))+116)) = 0
	aZ = *I(p.Add(a, base.MemoryEA(m, 0, 14844168, 4)))
	*I(p.Add(a, v(u(c))+124)) = aZ
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 1))))
	a1 = Fn26456(m, aa, q, c+116, a0, Z, 1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto d
	}
	if a1 != 0 {
		L = E
		goto j
	}
	F = 0
	*B(p.Add(a, v(u(c))+112)) = b(F)
	*B(p.Add(a, v(u(c))+108)) = b(F)
	*I(p.Add(a, v(u(c))+104)) = F
	*I(p.Add(a, v(u(c))+100)) = 15060140
	*J(p.Add(a, v(u(c))+92)) = 0
	d = *I(p.Add(a, v(u(l0))+76))
	*I(p.Add(a, v(u(c))+80)) = d
	cm = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 1032, 8)))
	*J(p.Add(a, v(u(c))+84)) = cm
	a3 = *I(p.Add(a, v(u(l0))+8))
	a4 = *I(p.Add(a, v(u(l0))+4))
	r = i(*S(p.Add(a, v(u(l0))+15)))
	s = d + 3156
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if a5&15 != 0 {
		goto D
	}
	ae = 0
	a6 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, s, i(4), 4))), base.Ui32(ae), base.Ui32(i(10))))
	if a6 == ae {
		goto E
	}
D:
	a7 = Fn9547(m, s, 0)
	a = m.M
E:
	a8 = base.B2i32(r < 0)
	if r < 0 {
		goto F
	}
	af = r
G:
	*I(p.Add(a, v(u(d))+1036)) = af
	if r < 0 {
		goto H
	}
	ag = l0 + 4
I:
	*I(p.Add(a, v(u(d))+1032)) = ag
	a9 = Fn9550(m, s)
	a = m.M
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1160, 4)))
	if ba == 0 {
		goto J
	}
	bb = Fn28758(m, c+92, d+1156)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto f
	}
J:
	Fn22752(m, d)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto f
	}
	ah = 0
	Fn26621(m, d, ah, ah)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto f
	}
	bf = base.AtomicLoad32_8u(m, d, i(1060))
	*B(p.Add(a, v(u(c))+112)) = b(bf)
	bg = m.G1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(bg+544)), 0, 4)))
	G = *I(p.Add(a, v(u(d))+1160))
	if G == 0 {
		goto K
	}
	if f == 0 {
		goto g
	}
	ai = *I(p.Add(a, v(u(d))+1156))
	bh = 2200
	bi = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(2200), 4)))))
	aj = bi & -4
	bj = aj | 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(2200), 4))), u(bj))
	ak = 1024
	if u(G) < u(ak) {
		goto L
	}
	t = ak
M:
	if ai == 0 {
		goto n
	}
	if t == 0 {
		goto n
	}
	base.MemoryCopy(m, f+2212, ai, t)
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 3236, 4))) = t
	bk = aj + 6
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(2200), 4))), u(bk))
g:
	bp = 1
	base.AtomicStore32_8(m, d, i(1060), bp)
	bt = *I(p.Add(a, v(u(l0))+76))
	x = 0
	ap = *I(p.Add(a, v(u(l0))+220))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 560, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 1168, 4)))
	if bu != 0 {
		l = x
		goto e
	}
	bv = i(*B(p.Add(a, v(u(l0))+88)))
	if bv != 0 {
		l = x
		goto e
	}
	h = *I(p.Add(a, v(u(aq))+932))
	if h == 0 {
		l = x
		goto e
	}
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 20, 4)))
	by = m.T0[bx].(func(*base.Module, i) i)(m, h)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto c
	}
	if by != 2 {
		l = x
		goto e
	}
	bA = *I(p.Add(a, u(h)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 52, 4)))
	bC = m.T0[bB].(func(*base.Module, i) i)(m, h)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto c
	}
	l = bC
e:
	bE = Fn26457(m, ap, bt, c+116, l)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto c
	}
	ar = 0
	*B(p.Add(a, v(u(l0))+272)) = b(ar)
	as = *I(p.Add(a, v(u(l0))+220))
	if as == ar {
		goto o
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 28, 4)))
	if K == 0 {
		goto o
	}
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 0, 4)))
	bI = m.T0[bH].(func(*base.Module, i) i)(m, K)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto c
	}
	if bI != 0 {
		goto m
	}
o:
	Fn22740(m, l0)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto c
	}
	goto m
C:
	*I(p.Add(a, v(u(c))+32)) = 372832
	Fn52178(m, 1210, 0, c+32)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	goto v
d:
	bO = i(m.ExcTag)
	cp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 1))))
	if bP != 1 {
		goto N
	}
	at = 0
	*I(p.Add(a, v(u(c))+128)) = at
	*B(p.Add(a, v(u(c))+132)) = b(at)
	bQ = *I(p.Add(a, v(u(c))+116))
	Fn9058(m, bQ)
	a = m.M
N:
	{
		m.ExcTag = u(bO)
		m.ExcVals[0] = v(cp)
		m.ExcPending = 1
	}
	goto b
f:
	bq = i(m.ExcTag)
	cn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 1))))
	if br != 1 {
		goto O
	}
	ao = 0
	*I(p.Add(a, v(u(c))+104)) = ao
	*B(p.Add(a, v(u(c))+108)) = b(ao)
	bs = *I(p.Add(a, v(u(c))+92))
	Fn9058(m, bs)
	a = m.M
	*J(p.Add(a, v(u(c))+92)) = 0
O:
	{
		m.ExcTag = u(bq)
		m.ExcVals[0] = v(cn)
		m.ExcPending = 1
	}
	goto d
F:
	af = a3
	goto G
H:
	ag = a4
	goto I
K:
	if f == 0 {
		goto g
	}
	al = *I(p.Add(a, v(u(d))+1032))
	H = *I(p.Add(a, v(u(d))+1036))
	bl = 2200
	bm = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(2200), 4)))))
	am = bm & -4
	bn = am | 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(2200), 4))), u(bn))
	an = 1024
	if u(H) < u(an) {
		goto P
	}
	w = an
Q:
	if al == 0 {
		goto h
	}
	if H == 0 {
		goto h
	}
	if w == 0 {
		goto h
	}
	base.MemoryCopy(m, f+2212, al, w)
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 3236, 4))) = w
	bo = am + 6
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(2200), 4))), u(bo))
	goto g
L:
	t = G
	goto M
P:
	w = H
	goto Q
c:
	bL = i(m.ExcTag)
	co = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bM = Fn22751(m, c+80)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto d
	}
	{
		m.ExcTag = u(bL)
		m.ExcVals[0] = v(co)
		m.ExcPending = 1
	}
	goto d
}
func Fn25113(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ag, c, G, H, f, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar i
	var K, as, at, au, g, av, aw, n, L, ax, N, ay, s, az, aA, aB i
	var aC, aD, aE, O, aF, aG, aH, o, aI, h, aJ, aK, aL, aM, aN, aO i
	var aP, aQ, P, t, aR, aS, aT, aU, aV, Q, R, aW, aX, T, aY, aZ i
	var a0, a1, a2, w, x, y, a3, a4, a5, q, V, W, z, X, a6, a7 i
	var a8, Y, a9, ba, bb, bc, bd, Z, be, bf, bg, bh, bi, bj, bk, bl i
	var bm, bn, bo, bp, A, bq, br, bs, bt, bu, aa, ab, bv, bw, bx, by i
	var ac, bz, C, bA, bB, l, ad, bC, bD, bE, bF, e, bG, D, bH, d i
	var bI, bJ, r, bK, bL, bM i
	var bN, bO, ae, E, bP, bQ, F, bR, af, bS, bT j
	_, _, _ = bm, bI, bL
	ag = m.G0
	c = ag - 128
	m.G0 = c
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6224, 4)))
	if G == 512 {
		goto f
	}
	if G == 1024 {
		goto f
	}
	H = *I(p.Add(a, base.MemoryEA(m, 0, 18385280, 4)))
	f = Fn11138(m, c+52, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 4, 4)))
	ak = m.T0[aj].(func(*base.Module, i, i) i)(m, H, f)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto l
	}
	ap = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < ap {
		goto m
	}
	aq = *I(p.Add(a, u(f)))
	Fn9058(m, aq)
	a = m.M
m:
	if ak == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = l1
	Fn52178(m, 3552, 0, c)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto c
	}
	r = 1
g:
	m.G0 = c + 128
	return r
a:
	bK = i(m.ExcTag)
	bT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bL = Fn46843(m, c+52)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto c
	}
	{
		m.ExcTag = u(bK)
		m.ExcVals[0] = v(bT)
		m.ExcPending = 1
	}
c:
	return 0
f:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 4)))
	if K == 0 {
		goto e
	}
	as = 0
	at = i(*B(p.Add(a, base.MemoryEA(m, 0, 17818752, 1))))
	if at&1 == as {
		goto e
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	g = Fn18321(m, c+52, K, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto c
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if n < 0 {
		goto n
	}
	L = n
o:
	switch L {
	case 0:
		s = 0
		goto i
	case 1:
		goto p
	default:
	}
	s = 1
i:
	if -1 < n {
		goto q
	}
	az = *I(p.Add(a, u(g)))
	Fn9058(m, az)
	a = m.M
q:
	aA = i(*B(p.Add(a, v(u(l0))+1944)))
	if aA == s {
		goto e
	}
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6321, 1))))
	if aB != 0 {
		goto e
	}
	aC = *I(p.Add(a, v(u(l0))+v(k[14])))
	Fn15659(m, c+52, aC, 859316, 22)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto c
	}
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 1))))
	if aE != 0 {
		goto e
	}
	O = 0
	Fn52178(m, 3827, O, O)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto c
	}
	r = 1
	goto g
l:
	am = i(m.ExcTag)
	bN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < an {
		goto r
	}
	ao = *I(p.Add(a, u(f)))
	Fn9058(m, ao)
	a = m.M
r:
	{
		m.ExcTag = u(am)
		m.ExcVals[0] = v(bN)
		m.ExcPending = 1
	}
	goto c
e:
	aG = Fn23145(m, l0, l1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto c
	}
	if aG != 0 {
		r = 1
		goto g
	}
	o = *I(p.Add(a, v(u(l0))+1028))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = o
	base.MemoryFill(m, c+56, i(0), i(40))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4))) = aI
	*I(p.Add(a, v(u(o))+184)) = c + 52
	*I(p.Add(a, v(u(c))+48)) = 0
	h = Fn11138(m, c+100, l1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = Fn46903(m, o, h, c+48)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto s
	}
	aP = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < aP {
		goto t
	}
	aQ = *I(p.Add(a, u(h)))
	Fn9058(m, aQ)
	a = m.M
t:
	P = 1
	if aK != 0 {
		d = P
		goto b
	}
	t = *I(p.Add(a, v(u(c))+48))
	if t != 0 {
		goto u
	}
	*I(p.Add(a, v(u(c))+16)) = l1
	Fn52178(m, 3503, 0, c+16)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	d = P
b:
	bI = Fn46843(m, c+52)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	r = d
	goto g
p:
	ax = *I(p.Add(a, u(g)))
	if n < 0 {
		goto v
	}
	N = g
w:
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	s = base.B2i32(ay&223 != 78)
	goto i
n:
	L = aw
	goto o
v:
	N = ax
	goto w
s:
	aM = i(m.ExcTag)
	bO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aN = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < aN {
		goto x
	}
	aO = *I(p.Add(a, u(h)))
	Fn9058(m, aO)
	a = m.M
x:
	{
		m.ExcTag = u(aM)
		m.ExcVals[0] = v(bO)
		m.ExcPending = 1
	}
	goto a
u:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 80, 4)))
	aU = m.T0[aT].(func(*base.Module, i) i)(m, t)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Q = *I(p.Add(a, v(u(l0))+v(k[15])))
	R = base.I32_rotl(Q+-512, i(23))
	if 7 < u(R) {
		goto y
	}
	if i(1)<<(uint(R)%32)&139 != 0 {
		goto d
	}
y:
	if Q == 8192 {
		goto d
	}
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6321, 1))))
	if aW != 0 {
		goto d
	}
	aX = i(*B(p.Add(a, v(u(l0))+v(k[16]))))
	T = 1
	if aU&(aX^T) != T {
		goto d
	}
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 112, 8)))
	if ae&17179869184 == 0 {
		goto z
	}
	if ae&-17179869185 == 0 {
		goto d
	}
	aY = i(*B(p.Add(a, v(u(l2))+8)))
	if aY != 1 {
		goto d
	}
z:
	*I(p.Add(a, v(u(c))+32)) = l1
	Fn52178(m, 3989, 0, c+32)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	d = 1
	goto b
d:
	*I(p.Add(a, v(u(c))+44)) = 0
	a0 = *I(p.Add(a, v(u(c))+48))
	a1 = Fn25114(m, l0, a0, l1, c+44)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	w = 1
	if a1 != 0 {
		d = w
		goto b
	}
	x = *I(p.Add(a, v(u(c))+44))
	y = 0
	a3 = *I(p.Add(a, v(u(l0))+1500))
	a4 = Fn23949(m, l0, x, y, a3, y, y)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 != 0 {
		d = w
		goto b
	}
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 112, 8)))
	if E&512 == 0 {
		F = E
		goto A
	}
	q = *I(p.Add(a, v(u(l2))+4))
	if q != 0 {
		goto B
	}
	V = 1744
C:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0+V)), 0, 4)))
	*I(p.Add(a, v(u(l2))+4)) = W
	z = W
j:
	X = *I(p.Add(a, v(u(c))+48))
	bP = j(*U(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 68, 4)))
	m.T0[a7].(func(*base.Module, i, j))(m, X, bP)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	bQ = *J(p.Add(a, v(u(l2))+112))
	F = bQ
A:
	if F&1073741824 == 0 {
		af = F
		goto D
	}
	Y = *I(p.Add(a, v(u(c))+48))
	a9 = Fn25112(m, l2+44)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 76, 4)))
	m.T0[bc].(func(*base.Module, i, i))(m, Y, a9)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	bR = *J(p.Add(a, v(u(l2))+112))
	af = bR
D:
	if af&17179869184 == 0 {
		goto E
	}
	Z = *I(p.Add(a, v(u(c))+48))
	be = i(*B(p.Add(a, v(u(l2))+8)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 84, 4)))
	m.T0[bg].(func(*base.Module, i, i))(m, Z, be)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
E:
	bi = *I(p.Add(a, v(u(l0))+1028))
	bj = *I(p.Add(a, v(u(c))+48))
	bk = Fn46913(m, bi, bj)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk != 0 {
		d = w
		goto b
	}
	bS = *J(p.Add(a, v(u(l0))+1032))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4))) = 9359917
	*I(p.Add(a, v(u(c))+112)) = l1
	*J(p.Add(a, v(u(c))+104)) = bS
	*I(p.Add(a, v(u(c))+100)) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4))) = 0
	*I(p.Add(a, v(u(c))+120)) = 8483
	bm = Fn26360(m, l0, c+120, 1, 8, c+100)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = Fn25111(m, l0, l1, 1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	A = 1
	if bo != 0 {
		d = A
		goto b
	}
	bq = Fn28316(m, l0, 0)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq != 0 {
		d = A
		goto b
	}
	bs = Fn28312(m, l0, 0)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs != 0 {
		d = A
		goto b
	}
	bu = i(*B(p.Add(a, v(u(l2))+113)))
	if bu&2 == 0 {
		goto h
	}
	aa = *I(p.Add(a, v(u(l0))+1072))
	if aa == 0 {
		goto h
	}
	ab = *I(p.Add(a, base.MemoryEA(m, 0, 17710968, 4)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 112, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 32, 4)))
	bx = m.T0[bw].(func(*base.Module, i, i, i) i)(m, ab, aa, l1)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bx != 0 {
		goto h
	}
	ac = *I(p.Add(a, v(u(l2))+4))
	if ac != 0 {
		C = ac
		goto F
	}
	bz = *I(p.Add(a, v(u(l0))+1744))
	C = bz
F:
	*I(p.Add(a, v(u(l0))+1748)) = C
	*I(p.Add(a, v(u(l0))+v(k[17]))) = C
h:
	bA = i(*B(p.Add(a, v(u(l2))+116)))
	if bA&4 == 0 {
		goto k
	}
	Fn25363(m, l0, x)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	l = x
G:
	if l == 0 {
		goto k
	}
	ad = 0
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	Fn23896(m, l0, ad, bC, bD, ad)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = *I(p.Add(a, v(u(l))+4))
	l = bF
	goto G
B:
	if E&268435456 != 0 {
		z = q
		goto j
	}
	if q != 16005200 {
		z = q
		goto j
	}
	V = 1908
	goto C
k:
	*J(p.Add(a, v(u(l0))+v(k[18]))) = 1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 4)))
	if u(bG+-3) < 2 {
		d = 0
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 616, 8))) = 0
	*J(p.Add(a, v(u(e))+608)) = 1
	D = 0
	*I(p.Add(a, v(u(e))+588)) = D
	*B(p.Add(a, v(u(e))+76)) = b(D)
	*I(p.Add(a, v(u(e))+72)) = 1
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 628, 4)))
	*I(p.Add(a, v(u(e))+624)) = bH
	d = D
	goto b
}
func Fn25726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int64, l9 int32) int32 {
	a := m.M
	var r, h, aM, f, l, V, aN, c, aO, aP, aQ, aR, aS, aT, aU, W i
	var X, w, Y, aV, aW, aX, Z, aY, aZ, a0, aa, ab, n, ac, a1, a2 i
	var a3, a4, ad, a5, a6, a7, ae, a8, a9, ba, bb, af, bc, bd, be, ag i
	var o, ah, A, ai, aj, bf, bg, bh, ak, C, al, x, bi, bj, bk, bl i
	var bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB i
	var bC, bD, bE, bF, bG, s, e, bH, bI, bJ, bK, am, an, bL, ao, D i
	var E, bM, bN, F, G, y, ap, H, bO, aq, bP, ar, as, bQ, bR, bS i
	var bT, bU, bV, at, bW, bX, bY, bZ, b0, au, b1, K, av, b2, aw, b3 i
	var b4, b5, b6, b7, t, ax, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch i
	var ci, cj, L, ck, g, ay, cl, N, cm, q, cn, az, z, aA, co, cp i
	var aB, aC, cq, O, cr, cs, ct, cu, aD, cv, cw, cx, cy, cz, aE, cA i
	var aF, aG, cB, P, Q, aH, d i
	var aI, cC, cD, aJ, aK, cE, cF, cG, cH, R, cI, cJ, T, cK, aL, cL j
	r = l5
	h = 0
	aM = m.G0
	f = aM - 48
	m.G0 = f
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 152, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 100, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 1708, 4)))
	if aN == h {
		d = h
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 156, 4)))
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1069, 1))))
	if aO != 0 {
		goto d
	}
	aP = *I(p.Add(a, v(u(l))+432))
	if aP != 1 {
		goto d
	}
	aQ = i(*B(p.Add(a, v(u(V))+1706)))
	if aQ != 0 {
		goto d
	}
	aR = Fn28176(m, l, l0, c, l6, l7, f+16)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		goto k
	}
	d = 1
b:
	m.G0 = f + 48
	return d
d:
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 101, 1))))
	if aU&64 == 0 {
		goto l
	}
	if l7 == 0 {
		d = h
		goto b
	}
	W = 0
	X = l7
	w = l6
	aI = 0
m:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 188, 4)))
	cC = m.T0[aW].(func(*base.Module, i) j)(m, Y)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Z = *I(p.Add(a, u(w)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 188, 4)))
	cD = m.T0[aZ].(func(*base.Module, i) j)(m, Z)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	aJ = *J(p.Add(a, v(u(l))+48))
	aa = base.B2i32(cD&(aJ|j(-9223372036854775807-1)) == 0) | W
	aK = cC | aI
	ab = X + -1
	if ab != 0 {
		W = aa
		X = ab
		w = w + 4
		aI = aK
		goto m
	}
	n = 0
	if aa&1 == n {
		d = n
		goto b
	}
	if aJ&l8 != 0 {
		goto n
	}
	if r == 0 {
		d = n
		goto b
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 116, 4)))
	a3 = m.T0[a2].(func(*base.Module, i) i)(m, ac)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 != 9 {
		d = n
		goto b
	}
	ad = 1
	a5 = *I(p.Add(a, v(u(l))+100))
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a5)), 1688, 1))))
	if a6 != ad {
		d = n
		goto b
	}
	a7 = *I(p.Add(a, v(u(c))+12))
	if a7 == 0 {
		t = ad
		goto c
	}
	d = n
	goto b
k:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))))
	if aT != 1 {
		d = h
		goto b
	}
	goto d
a:
	return 0
c:
	ax = 0
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 672, 4)))
	ca = m.T0[b9].(func(*base.Module, i) i)(m, l3)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if ca == 2 {
		L = ax
		goto e
	}
	cc = *I(p.Add(a, u(l3)))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(cc)), 672, 4)))
	ce = m.T0[cd].(func(*base.Module, i) i)(m, l3)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce == 11 {
		L = ax
		goto e
	}
	cg = *I(p.Add(a, u(l3)))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(cg)), 672, 4)))
	ci = m.T0[ch].(func(*base.Module, i) i)(m, l3)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	L = base.B2i32(ci != 12)
e:
	ck = *I(p.Add(a, u(l6)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ay = -1
	cl = *I(p.Add(a, v(u(l4))+152))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(cl)), 524, 4)))
	if N == 0 {
		goto f
	}
	cm = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 60, 1))))
	if cm != 1 {
		goto f
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 520, 4)))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 136, 4)))
	az = *I(p.Add(a, v(u(q))+132))
	if cn == az {
		P = ay
		Q = g
		goto g
	}
	z = 0
	aA = az
o:
	co = *I(p.Add(a, v(u(q))+128))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 148, 4)))
	aB = 2
	aC = aA + z
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(co+cp<<(uint(aB)%32)+i(u(aC)>>6)&67108860)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(cq+aC&255<<(uint(aB)%32))), 0, 4)))
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(cr)), 116, 4)))
	ct = m.T0[cs].(func(*base.Module, i) i)(m, O)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if ct != 1 {
		goto p
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 156, 4)))
	cv = *I(p.Add(a, v(u(l4))+156))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(cw)), 100, 4)))
	cy = m.T0[cx].(func(*base.Module, i, i) i)(m, aD, cv)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if cy != 0 {
		aG = z
		goto q
	}
p:
	aE = z + 1
	cA = *I(p.Add(a, v(u(q))+136))
	aF = *I(p.Add(a, v(u(q))+132))
	if u(aE) < u(cA-aF) {
		z = aE
		aA = aF
		goto o
	}
	aG = -1
q:
	cB = *I(p.Add(a, u(l1)))
	P = aG
	Q = cB
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4))) = P
	aH = 0
	*I(p.Add(a, v(u(g))+20)) = aH
	*B(p.Add(a, v(u(g))+17)) = b(L)
	*B(p.Add(a, v(u(g))+16)) = b(r)
	*I(p.Add(a, v(u(g))+12)) = t
	*I(p.Add(a, v(u(g))+8)) = l2
	*I(p.Add(a, v(u(g))+4)) = ck
	*I(p.Add(a, u(g))) = l4
	*I(p.Add(a, u(l1))) = Q + 28
	d = aH
	goto b
n:
	cE = *J(p.Add(a, v(u(c))+56))
	ag = *I(p.Add(a, v(u(l))+100))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 1708, 4)))
	cF = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 96, 8)))
	*J(p.Add(a, v(u(o))+96)) = cF | aK
	ah = *I(p.Add(a, u(o)))
	cG = *J(p.Add(a, base.MemoryEA(m, v(u(ah)), 128, 8)))
	cH = *J(p.Add(a, v(u(ag))+136))
	R = cE & cH
	*J(p.Add(a, v(u(ah))+128)) = cG | R
	A = l6
	ai = l7
r:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 188, 4)))
	cI = m.T0[bg].(func(*base.Module, i) j)(m, aj)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if base.B2i32(cI&-2305843009213693953 == 0) == 0 {
		goto s
	}
	ak = ai + -1
	if ak == 0 {
		goto t
	}
	A = A + 4
	ai = ak
	goto r
l:
	if r == 0 {
		d = h
		goto b
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 116, 4)))
	ba = m.T0[a9].(func(*base.Module, i) i)(m, ae)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba != 9 {
		d = h
		goto b
	}
	af = 1
	bc = *I(p.Add(a, v(u(l))+100))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(bc)), 1688, 1))))
	if bd != af {
		d = h
		goto b
	}
	be = *I(p.Add(a, v(u(c))+12))
	if be != 0 {
		d = h
		goto b
	}
	t = af
	goto c
h:
	x = 0
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 672, 4)))
	bk = m.T0[bj].(func(*base.Module, i) i)(m, l3)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	bn = Fn22558(m, l3, c, x, bk, bm)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn == 0 {
		goto u
	}
	bp = *I(p.Add(a, u(c)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 92, 4)))
	br = m.T0[bq].(func(*base.Module, i) i)(m, c)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br != 0 {
		t = x
		goto c
	}
	bt = *I(p.Add(a, u(c)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 320, 4)))
	bv = m.T0[bu].(func(*base.Module, i) i)(m, c)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv == 0 {
		t = x
		goto c
	}
	bx = *I(p.Add(a, u(c)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 308, 4)))
	bz = m.T0[by].(func(*base.Module, i) i)(m, c)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *I(p.Add(a, u(l3)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 292, 4)))
	bD = m.T0[bC].(func(*base.Module, i) i)(m, l3)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bz == bD {
		t = x
		goto c
	}
u:
	bF = *I(p.Add(a, u(o)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 4, 4)))
	e = Fn16395(m, f+16, c, s)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 1024, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 1168, 4)))
	if bJ != 0 {
		goto v
	}
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 1442, 1))))
	if bK&1 == 0 {
		goto i
	}
v:
	am = *I(p.Add(a, v(u(c))+24))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 372, 4)))
	if bL == 0 {
		goto i
	}
	ao = an
	D = 56
	T = 0
	E = am
w:
	if j(v(R)>>(uint(T)%64))&1 == 0 {
		K = ao
		av = E
		goto x
	}
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 1756, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 52, 4)))
	F = 1739
	G = 0
	y = -40
y:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(y+i(k[19]))), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(y+i(k[20]))), 0, 4)))
	if F < H {
		goto j
	}
	if ap+H <= F {
		goto j
	}
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 4, 4)))
	aq = 2
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(bO+(F-H)<<(uint(aq)%32)+G<<(uint(aq)%32))), 0, 4)))
	as = bP
z:
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 160, 4)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bQ+D)), 0, 4)))
	bS = *I(p.Add(a, v(u(c))+40))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = bS
	*I(p.Add(a, v(u(f))+4)) = bR
	*I(p.Add(a, u(f))) = 358431
	Fn25222(m, s, 1, 1739, as, f)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto A
	}
	au = *I(p.Add(a, v(u(c))+24))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	K = b1
	av = au
x:
	aL = T + 1
	cL = j(*U(p.Add(a, base.MemoryEA(m, v(u(K)), 372, 4))))
	if v(aL) < v(cL) {
		ao = K
		D = D + 112
		T = aL
		E = av
		goto w
	}
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 9975824
	b2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 1))))
	if b2 != 1 {
		goto B
	}
	aw = *I(p.Add(a, v(u(e))+20))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 6944, 4)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 4, 4)))
	*I(p.Add(a, v(u(aw))+v(k[21]))) = b4
B:
	b5 = i(*S(p.Add(a, v(u(e))+19)))
	if -1 < b5 {
		goto C
	}
	b6 = *I(p.Add(a, v(u(e))+8))
	b7 = *I(p.Add(a, v(u(e))+16))
	Fn9018(m, b6, b7&2147483647)
	a = m.M
C:
	d = 0
	goto b
t:
	cJ = *J(p.Add(a, v(u(o))+32))
	*J(p.Add(a, v(u(o))+32)) = cJ | R
	if r == 0 {
		d = n
		goto b
	}
	goto h
s:
	if r != 0 {
		goto h
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l9)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(C+-4)), 0, 4))) = l7
	*I(p.Add(a, base.MemoryEA(m, v(u(C+-8)), 0, 4))) = l6
	al = C + -12
	*I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4))) = c
	*I(p.Add(a, u(l9))) = al
	d = n
	goto b
D:
	as = 433701
	goto z
j:
	ar = y + 4
	if ar != 0 {
		G = ap + G
		y = ar
		goto y
	}
	goto D
A:
	bU = i(m.ExcTag)
	cK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 9975824
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 1))))
	if bV != 1 {
		goto E
	}
	at = *I(p.Add(a, v(u(e))+20))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 6944, 4)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 4, 4)))
	*I(p.Add(a, v(u(at))+v(k[21]))) = bX
E:
	bY = i(*S(p.Add(a, v(u(e))+19)))
	if -1 < bY {
		goto F
	}
	bZ = *I(p.Add(a, v(u(e))+8))
	b0 = *I(p.Add(a, v(u(e))+16))
	Fn9018(m, bZ, b0&2147483647)
	a = m.M
F:
	{
		m.ExcTag = u(bU)
		m.ExcVals[0] = v(cK)
		m.ExcPending = 1
	}
	goto a
f:
	P = ay
	Q = g
	goto g
}
func Fn26624(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var av, c, aw, b, L, N, O, P, q, ax, Q, ay, az, aA, aB, R i
	var T, U, V, aC, aD, aE, W, d, aF, r, g, s, t, w, h, e i
	var aG, f, aH, k, l, x, y, z, A, X, Y, Z, aa, ab, n, aI i
	var aJ, ac, ad, C, D, E, F, ae, af, ag, ah, ai, o, aj, G, J i
	var ak, al, am, an, aK, aL, aM, aN, aO, K, aP, aQ, aR, aS, aT, aU i
	var aV, aW, aX, aY, ao, ap, aZ, a0, a1, a2, a3, a4, a5, aq, a6, a7 i
	var a8, a9, ba, bb, bc, bd, ar, be, bf, bg, bh, bi, bj, bk, bl, as i
	var bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB i
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR i
	var bS, bT, at, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6 i
	var b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm i
	var cn, co, cp, cq, au, cr, cs, ct, cu, cv, cw, cx i
	var cy j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aD, aK, aQ, a0, a4, a7, a9, bc, bf, bh, bk, bn, bp, br, bt, bv
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = by, bC, bG, bK, bO, bS, bU, bW, bZ, b1, b5, b7, cg, ci, ck, co
	_, _ = cr, ct
	av = m.G0
	c = av - 16
	m.G0 = c
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 1024, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 332, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	if N == 0 {
		goto m
	}
	O = L
	P = N
	q = 0
n:
	ax = *I(p.Add(a, v(u(l0))+4))
	Q = Fn26123(m, ax, P)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if Q == 0 {
		R = q
		goto o
	}
	az = *I(p.Add(a, u(l0)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 16, 4)))
	m.T0[aA].(func(*base.Module, i, i, i, i))(m, l0, Q, q&1, l1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	R = 1
o:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	if U != 0 {
		O = T
		P = U
		q = R
		goto n
	}
m:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 368, 4)))
	if V == 0 {
		goto e
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4)))
	if aC == 0 {
		goto e
	}
	aD = Fn28764(m, l1, 1534464, 14)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	W = *I(p.Add(a, v(u(b))+368))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 4)))
	if u(aF) < 2 {
		goto b
	}
	if d == 0 {
		goto b
	}
	if d == 14814388 {
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if r == 0 {
		goto b
	}
	if r == 14814388 {
		goto b
	}
	s = r
	w = d
	g = s
	t = w
p:
	h = g
q:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if u(k) < u(l) {
		goto r
	}
	x = l
s:
	y = 0
	if x == y {
		n = y
		goto i
	}
	z = aG
	A = aH
	X = x
t:
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	if Y != Z {
		goto u
	}
	aa = 1
	ab = X + -1
	if ab != 0 {
		z = z + aa
		A = A + aa
		X = ab
		goto t
	}
	n = y
i:
	if n != 0 {
		aj = n
		goto v
	}
	if l != k {
		goto w
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if u(ac) < u(ad) {
		goto x
	}
	C = ad
y:
	D = 0
	if C == D {
		o = D
		goto j
	}
	E = aI
	F = aJ
	ae = C
z:
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	if af != ag {
		goto A
	}
	ah = 1
	ai = ae + -1
	if ai != 0 {
		E = E + ah
		F = F + ah
		ae = ai
		goto z
	}
	o = D
j:
	if o == 0 {
		goto f
	}
	aj = o
v:
	if 0 < aj {
		goto k
	}
f:
	G = *I(p.Add(a, u(h)))
	if G == 0 {
		goto B
	}
	if G != 14814388 {
		h = G
		goto q
	}
B:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if J == 0 {
		goto b
	}
	if J != 14814388 {
		s = J
		w = g
		g = s
		t = w
		goto p
	}
b:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if ak == 0 {
		goto e
	}
	al = ak
	am = 0
	an = d
C:
	if am&1 == 0 {
		goto D
	}
	aK = Fn9813(m, l1, 44)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
D:
	Fn15093(m, c+4, al)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	aO = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))))
	if aO < 0 {
		goto E
	}
	K = c + 4
F:
	aP = Fn9478(m, K)
	a = m.M
	aQ = Fn28764(m, l1, K, aP)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto G
	}
	aW = i(*S(p.Add(a, v(u(c))+15)))
	if -1 < aW {
		goto H
	}
	aX = *I(p.Add(a, v(u(c))+4))
	aY = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, aX, aY&2147483647)
	a = m.M
H:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 4, 4)))
	if ap != 0 {
		al = ap
		am = 1
		an = ao
		goto C
	}
e:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 968, 4)))
	if aZ == -1 {
		goto c
	}
	a0 = Fn28764(m, l1, 922193, 8)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *I(p.Add(a, v(u(b))+968))
	switch a2 {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	case 3:
		goto L
	default:
	}
c:
	bx = *I(p.Add(a, v(u(b))+900))
	if bx == 0 {
		goto M
	}
	by = Fn28764(m, l1, 887247, 5)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *I(p.Add(a, v(u(b))+884))
	bB = *I(p.Add(a, v(u(b))+900))
	bC = Fn26625(m, l1, 0, 810614, 21, bA, bB&1)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *I(p.Add(a, v(u(b))+888))
	bF = *I(p.Add(a, v(u(b))+900))
	bG = Fn26625(m, l1, 0, 810592, 21, bE, bF&2)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *I(p.Add(a, v(u(b))+892))
	bJ = *I(p.Add(a, v(u(b))+900))
	bK = Fn26625(m, l1, 0, 810566, 25, bI, bJ&4)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *I(p.Add(a, v(u(b))+896))
	bN = *I(p.Add(a, v(u(b))+900))
	bO = Fn26625(m, l1, 0, 798581, 21, bM, bN&8)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
M:
	bQ = i(*B(p.Add(a, v(u(b))+156)))
	if bQ != 1 {
		goto d
	}
	bR = i(*B(p.Add(a, v(u(b))+157)))
	if bR != 1 {
		goto N
	}
	bS = Fn28764(m, l1, 922202, 16)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
d:
	b3 = i(*B(p.Add(a, v(u(b))+162)))
	if b3 != 1 {
		goto l
	}
	b4 = i(*B(p.Add(a, v(u(b))+163)))
	if b4 != 1 {
		goto O
	}
	b5 = Fn28764(m, l1, 885767, 13)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
l:
	b9 = *I(p.Add(a, u(l0)))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(b9)), 20, 4)))
	m.T0[ca].(func(*base.Module, i, i, i))(m, l0, b, l1)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = *I(p.Add(a, u(l0)))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(cc)), 24, 4)))
	m.T0[cd].(func(*base.Module, i, i, i))(m, l0, b, l1)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = *I(p.Add(a, v(u(b))+196))
	switch cf + -1 {
	case 0:
		goto P
	case 1:
		goto Q
	case 2:
		goto R
	default:
	}
g:
	cm = i(*B(p.Add(a, v(u(b))+184)))
	if cm != 1 {
		goto S
	}
	cn = *I(p.Add(a, v(u(b))+180))
	co = Fn26625(m, l1, 0, 792497, 22, cn, 1)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
S:
	cq = i(*B(p.Add(a, v(u(b))+192)))
	if cq != 1 {
		goto h
	}
	au = *I(p.Add(a, v(u(b))+188))
	if au < 0 {
		goto T
	}
	cr = Fn26625(m, l1, 0, 927394, 19, au, 1)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
h:
	cv = *I(p.Add(a, u(l0)))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(cv)), 28, 4)))
	m.T0[cw].(func(*base.Module, i, i, i))(m, l0, b, l1)
	a = m.M
	cx = m.ExcPending
	if cx == 0 {
		m.G0 = c + 16
		return
	}
a:
	return
k:
	*I(p.Add(a, v(u(t))+4)) = f
	*I(p.Add(a, v(u(h))+4)) = e
	goto f
w:
	if u(l) <= u(k) {
		goto f
	}
	goto k
r:
	x = k
	goto s
u:
	n = Y - Z
	goto i
x:
	C = ac
	goto y
A:
	o = af - ag
	goto j
E:
	K = aN
	goto F
G:
	aS = i(m.ExcTag)
	cy = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aT = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))))
	if -1 < aT {
		goto U
	}
	aU = *I(p.Add(a, v(u(c))+4))
	aV = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, aU, aV&2147483647)
	a = m.M
U:
	{
		m.ExcTag = u(aS)
		m.ExcVals[0] = v(cy)
		m.ExcPending = 1
	}
	goto a
I:
	bv = Fn28764(m, l1, 925419, 5)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto c
J:
	bt = Fn28764(m, l1, 867568, 4)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto c
K:
	br = Fn28764(m, l1, 1031037, 5)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto c
L:
	a3 = *I(p.Add(a, v(u(b))+116))
	if a3 == 0 {
		goto V
	}
	a4 = Fn28764(m, l1, 1498070, 10)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	aq = *I(p.Add(a, v(u(b))+116))
	a6 = Fn9478(m, aq)
	a = m.M
	a7 = Fn28764(m, l1, aq, a6)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = Fn28764(m, l1, 1498852, 1)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
V:
	bb = *I(p.Add(a, v(u(b))+120))
	if bb == 0 {
		goto W
	}
	bc = Fn28764(m, l1, 1498081, 9)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	ar = *I(p.Add(a, v(u(b))+120))
	be = Fn9478(m, ar)
	a = m.M
	bf = Fn28764(m, l1, ar, be)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = Fn28764(m, l1, 1498852, 1)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
W:
	bj = *I(p.Add(a, v(u(b))+124))
	if bj == 0 {
		goto c
	}
	bk = Fn28764(m, l1, 1498115, 9)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	as = *I(p.Add(a, v(u(b))+124))
	bm = Fn9478(m, as)
	a = m.M
	bn = Fn28764(m, l1, as, bm)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = Fn28764(m, l1, 1498852, 1)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto c
N:
	at = i(*H(p.Add(a, v(u(b))+160)))
	if at == 0 {
		goto X
	}
	bU = Fn26625(m, l1, 0, 882180, 25, at, 1)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = Fn28764(m, l1, 758770, 4)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto d
X:
	bY = i(*B(p.Add(a, v(u(b))+158)))
	if bY != 1 {
		goto Y
	}
	bZ = Fn28764(m, l1, 780703, 24)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto d
Y:
	b1 = Fn28764(m, l1, 825844, 22)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto d
O:
	b7 = Fn28764(m, l1, 885589, 15)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto l
R:
	ck = Fn28764(m, l1, 882717, 34)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto g
P:
	ci = Fn28764(m, l1, 780534, 33)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto g
Q:
	cg = Fn28764(m, l1, 776722, 25)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto g
T:
	ct = Fn28764(m, l1, 998952, 29)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn26948(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var au, o, c, B, av, aw, ax, N, O, e, P, ay, az, f, aA, Q i
	var r, R, aB, aC, aD, S, T, U, s, V, aE, aF, aG, W, l, g i
	var n, C, aH, aI, aJ, t, X, aK, aL, aM, Y, aN, aO, aP, Z, w i
	var aQ, aR, aS, aa, d, h, ab, ac, aT, ad, ae, af, x, aU, aV, ag i
	var ah, ai, y, aj, aW, aX, ak, al, am, an, ao, D, k, E, F, G i
	var H, K, L, aY, aZ, a0, z, q, ap, a1, a2, A, a3, aq, ar, as i
	var at, b i
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj j
	var bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz j
	var bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP j
	var bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5 j
	au = m.G0
	o = au - 256
	m.G0 = o
	c = 1
	switch (l1 - l0) >> 4 {
	case 0, 1:
		b = c
		goto a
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
	d = l0 + 16
	h = l0 + 32
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	ac = *I(p.Add(a, u(l0)))
	aT = Fn9471(m, ab, ac)
	a = m.M
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	ae = Fn9471(m, ad, ab)
	a = m.M
	if aT < 0 {
		goto i
	}
	if -1 < ae {
		goto b
	}
	bI = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	bJ = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, u(h))) = bJ
	*J(p.Add(a, u(d))) = bI
	af = l0 + 40
	bK = *J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8)))
	x = l0 + 24
	bL = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, u(af))) = bL
	*J(p.Add(a, u(x))) = bK
	aU = *I(p.Add(a, u(d)))
	aV = Fn9471(m, aU, ac)
	a = m.M
	if -1 < aV {
		goto b
	}
	bM = *J(p.Add(a, u(d)))
	bN = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(d))) = bN
	*J(p.Add(a, u(l0))) = bM
	bO = *J(p.Add(a, u(x)))
	ag = l0 + 8
	bP = *J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8)))
	*J(p.Add(a, u(x))) = bP
	*J(p.Add(a, u(ag))) = bO
b:
	al = l0 + 48
	if al == l1 {
		b = c
		goto a
	}
	am = o + 8
	an = 0
	D = h
	E = al
	G = an
	K = an
	ao = D
	k = E
	F = G
	H = K
j:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	aZ = Fn9471(m, L, aY)
	a = m.M
	if -1 < aZ {
		ar = H
		goto c
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(k+12)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4))) = a0
	b2 = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = b2
	z = F
k:
	q = l0 + z
	b3 = *J(p.Add(a, base.MemoryEA(m, v(u(q+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q+56)), 0, 8))) = b3
	b4 = *J(p.Add(a, base.MemoryEA(m, v(u(q+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q+48)), 0, 8))) = b4
	if z != -32 {
		goto l
	}
	A = l0
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = L
	b5 = *J(p.Add(a, u(o)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 8))) = b5
	a3 = *I(p.Add(a, u(am)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A+12)), 0, 4))) = a3
	aq = H + 1
	if aq != 8 {
		ar = aq
		goto c
	}
	b = base.B2i32(k+16 == l1)
a:
	m.G0 = o + 256
	return b
h:
	l = l0 + 16
	g = l0 + 32
	n = l0 + 48
	Fn26947(m, l0, l, g, n)
	a = m.M
	C = l1 + -16
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	aJ = Fn9471(m, aH, aI)
	a = m.M
	if -1 < aJ {
		b = c
		goto a
	}
	bs = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	bt = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	*J(p.Add(a, u(n))) = bt
	t = l0 + 56
	bu = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	X = l1 + -8
	bv = *J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8)))
	*J(p.Add(a, u(t))) = bv
	*J(p.Add(a, u(C))) = bs
	*J(p.Add(a, u(X))) = bu
	aK = *I(p.Add(a, u(n)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aM = Fn9471(m, aK, aL)
	a = m.M
	if -1 < aM {
		b = c
		goto a
	}
	bw = *J(p.Add(a, u(n)))
	bx = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, u(n))) = bx
	*J(p.Add(a, u(g))) = bw
	by = *J(p.Add(a, u(t)))
	Y = l0 + 40
	bz = *J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8)))
	*J(p.Add(a, u(t))) = bz
	*J(p.Add(a, u(Y))) = by
	aN = *I(p.Add(a, u(g)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aP = Fn9471(m, aN, aO)
	a = m.M
	if -1 < aP {
		b = c
		goto a
	}
	bA = *J(p.Add(a, u(g)))
	bB = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, u(g))) = bB
	*J(p.Add(a, u(l))) = bA
	Z = l0 + 40
	bC = *J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8)))
	w = l0 + 24
	bD = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, u(Z))) = bD
	*J(p.Add(a, u(w))) = bC
	aQ = *I(p.Add(a, v(u(l0))+16))
	aR = *I(p.Add(a, u(l0)))
	aS = Fn9471(m, aQ, aR)
	a = m.M
	if -1 < aS {
		b = c
		goto a
	}
	bE = *J(p.Add(a, u(l)))
	bF = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l))) = bF
	*J(p.Add(a, u(l0))) = bE
	bG = *J(p.Add(a, u(w)))
	aa = l0 + 8
	bH = *J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8)))
	*J(p.Add(a, u(w))) = bH
	*J(p.Add(a, u(aa))) = bG
	b = c
	goto a
g:
	Fn26947(m, l0, l0+16, l0+32, l1+-16)
	a = m.M
	b = c
	goto a
f:
	e = l0 + 16
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	ay = *I(p.Add(a, u(l0)))
	az = Fn9471(m, P, ay)
	a = m.M
	f = l1 + -16
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Q = Fn9471(m, aA, P)
	a = m.M
	if az < 0 {
		goto n
	}
	if -1 < Q {
		b = c
		goto a
	}
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	a9 = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, u(e))) = a9
	r = l0 + 24
	ba = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	R = l1 + -8
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8)))
	*J(p.Add(a, u(r))) = bb
	*J(p.Add(a, u(f))) = a8
	*J(p.Add(a, u(R))) = ba
	aB = *I(p.Add(a, v(u(l0))+16))
	aC = *I(p.Add(a, u(l0)))
	aD = Fn9471(m, aB, aC)
	a = m.M
	if -1 < aD {
		b = c
		goto a
	}
	bc = *J(p.Add(a, u(e)))
	bd = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(e))) = bd
	*J(p.Add(a, u(l0))) = bc
	be = *J(p.Add(a, u(r)))
	S = l0 + 8
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8)))
	*J(p.Add(a, u(r))) = bf
	*J(p.Add(a, u(S))) = be
	b = c
	goto a
e:
	B = l1 + -16
	av = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ax = Fn9471(m, av, aw)
	a = m.M
	if -1 < ax {
		b = c
		goto a
	}
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	a5 = *J(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8)))
	*J(p.Add(a, u(l0))) = a5
	N = l0 + 8
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
	O = l1 + -8
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8)))
	*J(p.Add(a, u(N))) = a7
	*J(p.Add(a, u(B))) = a4
	*J(p.Add(a, u(O))) = a6
	b = c
	goto a
n:
	if !(-1 < Q) {
		bg = *J(p.Add(a, u(l0)))
		bh = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
		*J(p.Add(a, u(l0))) = bh
		T = l0 + 8
		bi = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8)))
		U = l1 + -8
		bj = *J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8)))
		*J(p.Add(a, u(T))) = bj
		*J(p.Add(a, u(f))) = bg
		*J(p.Add(a, u(U))) = bi
		b = c
		goto a
	}
	bk = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	bl = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(e))) = bl
	*J(p.Add(a, u(l0))) = bk
	s = l0 + 24
	bm = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	V = l0 + 8
	bn = *J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8)))
	*J(p.Add(a, u(s))) = bn
	*J(p.Add(a, u(V))) = bm
	aE = *I(p.Add(a, u(f)))
	aF = *I(p.Add(a, v(u(l0))+16))
	aG = Fn9471(m, aE, aF)
	a = m.M
	if -1 < aG {
		b = c
		goto a
	}
	bo = *J(p.Add(a, u(e)))
	bp = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, u(e))) = bp
	bq = *J(p.Add(a, u(s)))
	W = l1 + -8
	br = *J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8)))
	*J(p.Add(a, u(s))) = br
	*J(p.Add(a, u(f))) = bo
	*J(p.Add(a, u(W))) = bq
	b = c
	goto a
i:
	if !(-1 < ae) {
		bQ = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
		bR = *J(p.Add(a, u(l0)))
		*J(p.Add(a, u(h))) = bR
		*J(p.Add(a, u(l0))) = bQ
		ah = l0 + 40
		bS = *J(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8)))
		ai = l0 + 8
		bT = *J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8)))
		*J(p.Add(a, u(ah))) = bT
		*J(p.Add(a, u(ai))) = bS
		goto b
	}
	bU = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	bV = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(d))) = bV
	*J(p.Add(a, u(l0))) = bU
	y = l0 + 24
	bW = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	aj = l0 + 8
	bX = *J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8)))
	*J(p.Add(a, u(y))) = bX
	*J(p.Add(a, u(aj))) = bW
	aW = *I(p.Add(a, v(u(l0))+16))
	aX = Fn9471(m, ad, aW)
	a = m.M
	if -1 < aX {
		goto b
	}
	bY = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	bZ = *J(p.Add(a, u(d)))
	*J(p.Add(a, u(h))) = bZ
	*J(p.Add(a, u(d))) = bY
	ak = l0 + 40
	b0 = *J(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8)))
	b1 = *J(p.Add(a, u(y)))
	*J(p.Add(a, u(ak))) = b1
	*J(p.Add(a, u(y))) = b0
	goto b
o:
	b = 1
	goto a
c:
	as = 16
	at = k + as
	if at != l1 {
		D = k
		E = at
		G = F + as
		K = ar
		ao = D
		k = E
		F = G
		H = K
		goto j
	}
	goto o
d:
	A = l0 + ap + 48
	goto m
l:
	ap = z + -16
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(q+16)), 0, 4)))
	a2 = Fn9471(m, L, a1)
	a = m.M
	if a2 < 0 {
		z = ap
		goto k
	}
	goto d
	goto d
}
func Fn28927(m *base.Module, l0 int32, l1 int64) int64 {
	a := m.M
	var bh, c, bi, bj, aj, bk, bl, bm, bn, q, ak, bo, bp, al, r, am i
	var bq, br, an, s, ao, bs, bt, ap, t, aq, bu, bv, ar, bw, w, as i
	var at, n, x, au, av, aw, ax, bx, ay, y, z, az, f, by, h, A i
	var l, bz, bA, o, bB, aA, bC, aB, aC, aD, bD, bE, aE, bF, aF, bG i
	var C, aG, aH, bH, bI, bJ, bK, E, bL, bM, bN, F, aI, aJ, aK, aL i
	var G, aM, H, K, bO, L, bP, bQ, aN, bR, aO, aP, bS, aQ, aR, bT i
	var g, bU, bV, bW, bX, bY, bZ, b0, b1, aS, b2, b3, aT, N, aU, b4 i
	var b5, b6, b7, aV, aW, b8, O, b9, ca, cb, cc, cd, P, ce, cf, cg i
	var Q, aX, ch, ci, R, cj, ck, cl, aY, cm, cn, T, co, cp, cq i
	var aZ, a0 d
	var V, cr, a1, a2, W, cs, a3, a4, X, ct, a5, Y, cu, a6, Z, cv j
	var a7, a8, aa, cw, cx, cy, ab, cz, a9, ac, cA, cB, ad, cC, k, cD j
	var cE, ba, bb, bc, ae, af, cF, bd, be, bf, bg, ag, cG, cH, ah, cI j
	var ai, e j
	_, _ = bm, bC
	bh = m.G0
	c = bh - 80
	m.G0 = c
	bi = Fn28892(m, l0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	switch bi {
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
	case 5, 13:
		goto l
	case 6:
		goto m
	case 7:
		goto n
	case 8:
		goto o
	case 9, 10, 11, 12:
		goto p
	default:
		e = l1
	}
a:
	m.G0 = c + 80
	return e
q:
	cm = i(*B(p.Add(a, v(u(c))+48)))
	if cm != 1 {
		e = k
		goto a
	}
	cn = i(*B(p.Add(a, v(u(c))+28)))
	if cn&1 != 0 {
		e = k
		goto a
	}
	T = *I(p.Add(a, v(u(c))+24))
	if T == 0 {
		e = k
		goto a
	}
	co = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 4, 4)))
	m.T0[cp].(func(*base.Module, i))(m, T)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto b
	}
	e = k
	goto a
n:
	bg = j(v(l1)>>24) + l1<<8 + 6
	aW = Fn28893(m, l0)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto b
	}
	if aW == 0 {
		e = bg
		goto a
	}
	ag = bg
	O = 0
r:
	Fn28896(m, c+16, l0, O)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto b
	}
	cG = Fn28927(m, c+16, ag)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto s
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8))) = cG
	ah = ag
	Q = 0
t:
	cI = j(*B(p.Add(a, base.MemoryEA(m, v(u(c+72+Q)), 0, 1))))
	ai = j(v(ah)>>24) + ah<<8 + cI
	aX = Q + 1
	if aX != 8 {
		ah = ai
		Q = aX
		goto t
	}
	ch = i(*B(p.Add(a, v(u(c))+40)))
	if ch != 1 {
		goto c
	}
	ci = i(*B(p.Add(a, v(u(c))+20)))
	if ci&1 != 0 {
		goto c
	}
	R = *I(p.Add(a, v(u(c))+16))
	if R == 0 {
		goto c
	}
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(cj)), 4, 4)))
	m.T0[ck].(func(*base.Module, i))(m, R)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto b
	}
c:
	aY = O + 1
	if aY != aW {
		ag = ai
		O = aY
		goto r
	}
	e = ai
	goto a
o:
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	if b4 != 1 {
		goto u
	}
	b5 = *I(p.Add(a, u(l0)))
	b6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b5)), 8, 1))))
	aV = b6
v:
	be = 8
	if aV&1 != 0 {
		goto w
	}
	bf = 7
x:
	e = j(v(l1)>>24) + l1<<(uint(be)%64) + bf
	goto a
p:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	if bT != 1 {
		aT = aR
		goto y
	}
	g = aR + 8
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	switch bU {
	case 0:
		goto z
	case 1, 3:
		goto A
	case 2:
		goto B
	default:
		bc = 0
	}
C:
	ae = bc
f:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = ae
	aT = c + 16
y:
	af = l1
	N = 0
D:
	cF = j(*B(p.Add(a, base.MemoryEA(m, v(u(aT+N)), 0, 1))))
	bd = j(v(af)>>24) + af<<8 + cF
	aU = N + 1
	if aU != 8 {
		af = bd
		N = aU
		goto D
	}
	e = bd
	goto a
m:
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4))) = n
	*B(p.Add(a, v(u(c))+56)) = b(n)
	x = 1
	*B(p.Add(a, v(u(c))+48)) = b(x)
	*B(p.Add(a, v(u(c))+28)) = b(x)
	*I(p.Add(a, v(u(c))+24)) = n
	*J(p.Add(a, v(u(c))+16)) = 0
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	if au != x {
		goto E
	}
	*I(p.Add(a, v(u(c))+60)) = 0
	av = *I(p.Add(a, u(l0)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 8, 4)))
	*I(p.Add(a, v(u(c))+68)) = aw
	ay = aw
	y = av + 12
	z = 0
F:
	a8 = j(v(l1)>>24) + l1<<8 + 5
	if au != 0 {
		goto G
	}
	az = base.B2i32(z != 0)
H:
	if az != 1 {
		e = a8
		goto a
	}
	aa = a8
I:
	f = c + 16
	by = m.G0
	h = by - 48
	m.G0 = h
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 44, 4)))
	if A != 0 {
		goto J
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 52, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 27, 1))))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 4)))
	aA = 1
	*B(p.Add(a, v(u(f))+12)) = b(aA)
	*I(p.Add(a, v(u(f))+8)) = bB
	bC = base.B2i32(o < 0)
	if o < 0 {
		goto K
	}
	aB = o
L:
	*I(p.Add(a, v(u(f))+4)) = aB
	if o < 0 {
		goto M
	}
	aC = l + 16
N:
	*I(p.Add(a, u(f))) = aC
	aE = aA
O:
	bF = 1
	*B(p.Add(a, v(u(f))+40)) = b(bF)
	*B(p.Add(a, v(u(f))+32)) = b(aE)
	m.G0 = h + 48
	aF = *I(p.Add(a, v(u(c))+20))
	if aF == 0 {
		ac = aa
		goto P
	}
	bG = *I(p.Add(a, v(u(c))+16))
	ab = aa
	C = bG
	aG = aF
Q:
	cz = j(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	a9 = j(v(ab)>>24) + ab<<8 + cz
	aH = aG + -1
	if aH != 0 {
		ab = a9
		C = C + 1
		aG = aH
		goto Q
	}
	ac = a9
P:
	cA = Fn28927(m, c+24, ac)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto R
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8))) = cA
	ad = ac
	F = 0
S:
	cC = j(*B(p.Add(a, base.MemoryEA(m, v(u(c+72+F)), 0, 1))))
	k = j(v(ad)>>24) + ad<<8 + cC
	aI = F + 1
	if aI != 8 {
		ad = k
		F = aI
		goto S
	}
	aJ = *I(p.Add(a, v(u(c))+60))
	if aJ != 0 {
		goto T
	}
	aK = *I(p.Add(a, v(u(c))+68))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 4, 4)))
	if aL == 0 {
		goto U
	}
	G = aL
V:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if aM != 0 {
		G = aM
		goto V
	}
	L = G
W:
	*I(p.Add(a, v(u(c))+68)) = L
	bP = *I(p.Add(a, v(u(c))+64))
	aO = L
	aP = bP
X:
	bS = 0
	*B(p.Add(a, v(u(c))+56)) = b(bS)
	if aJ != 0 {
		goto Y
	}
	aQ = base.B2i32(aO != y)
Z:
	if aQ == 0 {
		goto q
	}
	aa = k
	goto I
l:
	bu = Fn28897(m, l0)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	ar = Fn28898(m, l0)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	if ar == 0 {
		e = l1
		goto a
	}
	Z = l1
	w = bu
	as = ar
aa:
	cv = j(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	a7 = j(v(Z)>>24) + Z<<8 + cv
	at = as + -1
	if at != 0 {
		Z = a7
		w = w + 1
		as = at
		goto aa
	}
	e = a7
	goto a
k:
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	if bt != 0 {
		goto ab
	}
	ap = l0
ac:
	a0 = *D(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8)))
	if base.F64_ne(a0, d(0)) != 0 {
		goto ad
	}
	e = l1<<8 + j(v(l1)>>24)
	goto a
j:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	if br != 0 {
		goto ae
	}
	an = l0
af:
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8)))
	if a4 != 0 {
		goto ag
	}
	e = l1<<8 + j(v(l1)>>24)
	goto a
i:
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	if bp != 0 {
		goto ah
	}
	al = l0
ai:
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8)))
	if a2 != 0 {
		goto aj
	}
	e = l1<<8 + j(v(l1)>>24)
	goto a
h:
	aj = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = aj
	*I(p.Add(a, v(u(c))+24)) = 9
	*B(p.Add(a, v(u(c))+28)) = b(aj)
	*J(p.Add(a, v(u(c))+16)) = 1
	*I(p.Add(a, v(u(c))+32)) = c + 36
	bk = Fn28900(m, l0, c+16)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	if bk != 0 {
		e = l1
		goto a
	}
	bm = Fn52025(m, c+16, c+8)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	aZ = *D(p.Add(a, v(u(c))+8))
	if base.F64_ne(aZ, d(0)) != 0 {
		goto ak
	}
	e = l1<<8 + j(v(l1)>>24)
	goto a
g:
	e = l1<<8 + j(v(l1)>>24)
	goto a
b:
	return 0
ak:
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8))) = aZ
	V = l1
	q = 0
al:
	cr = j(*B(p.Add(a, base.MemoryEA(m, v(u(c+72+q)), 0, 1))))
	a1 = j(v(V)>>24) + V<<8 + cr
	ak = q + 1
	if ak != 8 {
		V = a1
		q = ak
		goto al
	}
	e = a1
	goto a
aj:
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = base.F64_convert_i64_s(a2)
	W = l1
	r = 0
am:
	cs = j(*B(p.Add(a, base.MemoryEA(m, v(u(c+16+r)), 0, 1))))
	a3 = j(v(W)>>24) + W<<8 + cs
	am = r + 1
	if am != 8 {
		W = a3
		r = am
		goto am
	}
	e = a3
	goto a
ah:
	al = bo + 8
	goto ai
ag:
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = base.F64_convert_i64_u(a4)
	X = l1
	s = 0
an:
	ct = j(*B(p.Add(a, base.MemoryEA(m, v(u(c+16+s)), 0, 1))))
	a5 = j(v(X)>>24) + X<<8 + ct
	ao = s + 1
	if ao != 8 {
		X = a5
		s = ao
		goto an
	}
	e = a5
	goto a
ae:
	an = bq + 8
	goto af
ad:
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = a0
	Y = l1
	t = 0
ao:
	cu = j(*B(p.Add(a, base.MemoryEA(m, v(u(c+16+t)), 0, 1))))
	a6 = j(v(Y)>>24) + Y<<8 + cu
	aq = t + 1
	if aq != 8 {
		Y = a6
		t = aq
		goto ao
	}
	e = a6
	goto a
ab:
	ap = bs + 8
	goto ac
E:
	ax = 0
	*I(p.Add(a, v(u(c))+64)) = ax
	*I(p.Add(a, v(u(c))+60)) = l0
	bx = *I(p.Add(a, v(u(l0))+8))
	ay = n
	y = ax
	z = bx
	goto F
G:
	az = base.B2i32(ay != y)
	goto H
J:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 4)))
	Fn28797(m, h+24, A, aD)
	a = m.M
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 36, 4)))
	*I(p.Add(a, v(u(f))+4)) = bD
	bE = *I(p.Add(a, v(u(h))+24))
	*I(p.Add(a, u(f))) = bE
	Fn28794(m, h, A, aD)
	a = m.M
	cw = *J(p.Add(a, base.MemoryEA(m, v(u(h+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = cw
	cx = *J(p.Add(a, base.MemoryEA(m, v(u(h+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = cx
	cy = *J(p.Add(a, u(h)))
	*J(p.Add(a, v(u(f))+8)) = cy
	aE = 0
	goto O
K:
	aB = bA
	goto L
M:
	aC = bz
	goto N
R:
	bI = i(m.ExcTag)
	cB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 1))))
	if bJ != 1 {
		goto d
	}
	bK = i(*B(p.Add(a, v(u(c))+28)))
	if bK&1 != 0 {
		goto d
	}
	E = *I(p.Add(a, v(u(c))+24))
	if E == 0 {
		goto d
	}
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 4, 4)))
	m.T0[bM].(func(*base.Module, i))(m, E)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto b
	}
d:
	{
		m.ExcTag = u(bI)
		m.ExcVals[0] = v(cB)
		m.ExcPending = 1
	}
	goto b
T:
	bQ = *I(p.Add(a, v(u(c))+64))
	aN = bQ + 1
	*I(p.Add(a, v(u(c))+64)) = aN
	bR = *I(p.Add(a, v(u(c))+68))
	aO = bR
	aP = aN
	goto X
U:
	H = aK
ap:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if H != bO {
		H = K
		goto ap
	}
	L = K
	goto W
Y:
	aQ = base.B2i32(aP != z)
	goto Z
B:
	bY = *I(p.Add(a, v(u(g))+20))
	bZ = *I(p.Add(a, v(u(g))+16))
	b0 = *I(p.Add(a, v(u(g))+8))
	b1 = *I(p.Add(a, v(u(g))+4))
	if b1 != 0 {
		goto aq
	}
	aS = b0 * 24
ar:
	b2 = *I(p.Add(a, v(u(g))+12))
	cE = j(*U(p.Add(a, v(u(g))+24)))
	ba = base.I64_extend_i32_s(bY|bZ<<6|(aS+b2)<<12)<<24 + cE
	b3 = i(*B(p.Add(a, v(u(g))+28)))
	if b3 != 0 {
		goto as
	}
	bb = ba
at:
	bc = bb
	goto C
A:
	cD = Fn65699(m, g)
	a = m.M
	ae = cD
	goto f
z:
	bV = *I(p.Add(a, u(g)))
	bW = *I(p.Add(a, v(u(g))+4))
	bX = *I(p.Add(a, v(u(g))+8))
	ae = base.I64_extend_i32_u((bV*13+bW)<<5|bX) << 41
	goto f
aq:
	aS = 0
	goto ar
as:
	bb = 0 - ba
	goto at
u:
	b7 = i(*B(p.Add(a, v(u(l0))+20)))
	aV = base.B2i32(b7 == 7)
	goto v
w:
	bf = be
	goto x
s:
	cb = i(m.ExcTag)
	cH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cc = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))))
	if cc != 1 {
		goto e
	}
	cd = i(*B(p.Add(a, v(u(c))+20)))
	if cd&1 != 0 {
		goto e
	}
	P = *I(p.Add(a, v(u(c))+16))
	if P == 0 {
		goto e
	}
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 4, 4)))
	m.T0[cf].(func(*base.Module, i))(m, P)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto b
	}
e:
	{
		m.ExcTag = u(cb)
		m.ExcVals[0] = v(cH)
		m.ExcPending = 1
	}
	goto b
}
func Fn36701(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, a1, c, a2, R, a3, a4, a5, a6, a7, a8, T, U, a9, ba, e i
	var bb, bc, bd, be, bf, bg, V, bh, W, bi, X, bj, w, f, bk, D i
	var bl, bm, Y, bn, Z, bo, aa, ab, E, bp, bq, ac, br, bs, bt, bu i
	var ad, bv, F, bw, bx, by, bz, bA, bB, bC, ae, af, ag, ah, ai, G i
	var aj, ak, bD, bE, al, am, H, bF, K, bG, an, bH, bI, bJ, bK, bL i
	var bM, ao, ap, aq, bN, bO, bP, bQ, bR, bS, ar, bT, as, at, au, bU i
	var d, g, h, L, bV, bW, x, bX, bY, bZ, b0, av, b1, b2, b3, b4 i
	var b5, b6, b7, b8, b9, ca, aw, ax, ay, cb, az, cc, aA, cd, ce, cf i
	var cg, ch, ci, aB, aC, cj, aD, ck, aE, N, O, aF, cl, P, Q, cm i
	var aG, cn, aH, co, cp, k, cq, aI, cr, y, z, A, C, aJ, cs, aK i
	var aL, aM, aN, l, ct, aO, cu, aP, aQ, cv, cw, cx, cy, cz, cA, cB i
	var cC, cD, aR, cE, aS, aT, aU, cF, cG, n, cH, aV, cI, cJ, o, cK i
	var aW, cL, aX, q, r, cM, aY, cN, aZ, s, cO, a0, cP i
	var cQ, cR, cS, cT, cU, cV j
	_, _, _ = a9, bB, bD
	t = 0
	a1 = m.G0
	c = a1 - 192
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 188, 1))) = b(t)
	*I(p.Add(a, v(u(c))+184)) = t
	*I(p.Add(a, v(u(c))+180)) = 15060140
	*J(p.Add(a, v(u(c))+172)) = 0
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 144, 4)))
	a5 = m.T0[a4].(func(*base.Module, i, i) i)(m, R, c+172)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto f
	}
	a7 = *I(p.Add(a, v(u(l0))+116))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4)))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(a8)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(T)
	if T != 0 {
		aZ = t
		goto l
	}
	U = 0
	*B(p.Add(a, v(u(c))+132)) = b(U)
	*I(p.Add(a, v(u(c))+128)) = U
	*I(p.Add(a, v(u(c))+124)) = 15060140
	*J(p.Add(a, v(u(c))+116)) = 0
	a9 = Fn28758(m, c+116, a5)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	e = Fn36690(m, c+136, c+116)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if e != 0 {
		goto m
	}
	bc = *I(p.Add(a, u(l0)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 664, 4)))
	be = m.T0[bd].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = be
	Fn52178(m, 3037, 0, c)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	V = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(V)
	if V != 0 {
		W = 0
		goto n
	}
	bh = Fn9923(m, l0)
	a = m.M
	W = bh
n:
	q = W
c:
	r = c + 116
	cM = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 1))))
	if cM != 1 {
		goto o
	}
	aY = 0
	*I(p.Add(a, v(u(r))+12)) = aY
	*B(p.Add(a, v(u(r))+16)) = b(aY)
	cN = *I(p.Add(a, u(r)))
	Fn9058(m, cN)
	a = m.M
	*J(p.Add(a, u(r))) = 0
o:
	aZ = q
l:
	s = c + 172
	cO = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 1))))
	if cO != 1 {
		goto p
	}
	a0 = 0
	*I(p.Add(a, v(u(s))+12)) = a0
	*B(p.Add(a, v(u(s))+16)) = b(a0)
	cP = *I(p.Add(a, u(s)))
	Fn9058(m, cP)
	a = m.M
	*J(p.Add(a, u(s))) = 0
p:
	m.G0 = c + 192
	return aZ
q:
	*B(p.Add(a, v(u(l0))+106)) = b(aU)
	if aU != 0 {
		goto r
	}
	aX = l1
s:
	q = aX
	goto c
f:
	cJ = i(m.ExcTag)
	cV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	o = c + 172
	cK = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 1))))
	if cK != 1 {
		goto t
	}
	aW = 0
	*I(p.Add(a, v(u(o))+12)) = aW
	*B(p.Add(a, v(u(o))+16)) = b(aW)
	cL = *I(p.Add(a, u(o)))
	Fn9058(m, cL)
	a = m.M
	*J(p.Add(a, u(o))) = 0
t:
	{
		m.ExcTag = u(cJ)
		m.ExcVals[0] = v(cV)
		m.ExcPending = 1
	}
	return 0
a:
	cG = i(m.ExcTag)
	cU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	n = c + 116
	cH = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 1))))
	if cH != 1 {
		goto u
	}
	aV = 0
	*I(p.Add(a, v(u(n))+12)) = aV
	*B(p.Add(a, v(u(n))+16)) = b(aV)
	cI = *I(p.Add(a, u(n)))
	Fn9058(m, cI)
	a = m.M
	*J(p.Add(a, u(n))) = 0
u:
	{
		m.ExcTag = u(cG)
		m.ExcVals[0] = v(cU)
		m.ExcPending = 1
	}
	goto f
m:
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	if bi != 0 {
		goto v
	}
	X = 0
	al = t
	am = X
	H = X
w:
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if bF != 2 {
		aP = 0
		aQ = 1
		goto x
	}
	K = 0
	*B(p.Add(a, v(u(c))+108)) = b(K)
	*I(p.Add(a, v(u(c))+104)) = K
	*I(p.Add(a, v(u(c))+100)) = 15060140
	*J(p.Add(a, v(u(c))+92)) = 0
	bG = *I(p.Add(a, v(u(l0))+116))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 4, 4)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 148, 4)))
	bJ = m.T0[bI].(func(*base.Module, i, i) i)(m, an, c+92)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto g
	}
	bL = *I(p.Add(a, v(u(l0))+116))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 4, 4)))
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(bM)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(ao)
	if ao == 0 {
		goto y
	}
	ap = 0
	aK = ap
	aL = ap
	aM = 1
	aN = K
z:
	l = c + 92
	ct = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 1))))
	if ct != 1 {
		goto A
	}
	aO = 0
	*I(p.Add(a, v(u(l))+12)) = aO
	*B(p.Add(a, v(u(l))+16)) = b(aO)
	cu = *I(p.Add(a, u(l)))
	Fn9058(m, cu)
	a = m.M
	*J(p.Add(a, u(l))) = 0
A:
	if aN == 0 {
		q = aK
		goto c
	}
	aP = aL
	aQ = aM
x:
	if H&(H&(am&aQ)|aP) != 1 {
		goto h
	}
	cv = *I(p.Add(a, u(e)))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(cv)), 96, 4)))
	cx = m.T0[cw].(func(*base.Module, i) i)(m, e)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if cx == 0 {
		goto h
	}
	cz = *I(p.Add(a, u(l0)))
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(cz)), 664, 4)))
	cB = m.T0[cA].(func(*base.Module, i) i)(m, l0)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+16)) = cB
	Fn52178(m, 3037, 0, c+16)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	aR = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(aR)
	if aR != 0 {
		aS = 0
		goto B
	}
	cE = Fn9923(m, l0)
	a = m.M
	aS = cE
B:
	q = aS
	goto c
v:
	bj = m.G1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(bj+384)), 0, 4)))
	f = Fn9012(m, 48)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = D
	base.MemoryFill(m, f+4, i(0), i(40))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 44, 4))) = bl
	*I(p.Add(a, v(u(D))+184)) = f
	*I(p.Add(a, v(u(c))+92)) = f
	*I(p.Add(a, v(u(c))+80)) = w
	*I(p.Add(a, v(u(c))+112)) = 0
	bm = *I(p.Add(a, v(u(e))+24))
	Y = Fn43026(m, c+80, bm, c+112)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto d
	}
	if Y == 0 {
		goto C
	}
	Z = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(Z)
	if Z != 0 {
		aa = 0
		goto D
	}
	bo = Fn9923(m, l0)
	a = m.M
	aa = bo
D:
	ab = 0
	G = aa
	aj = ab
	ak = ab
E:
	bD = Fn35208(m, c+92)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if Y != 0 {
		q = G
		goto c
	}
	al = G
	am = aj
	H = ak
	goto w
i:
	G = ag
	aj = ah
	ak = ai
	goto E
j:
	af = 0
	ag = ae
	ah = af
	ai = af
	goto i
F:
	ag = F
	ah = by
	ai = 1
	goto i
d:
	bA = i(m.ExcTag)
	cQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bB = Fn35208(m, c+92)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	{
		m.ExcTag = u(bA)
		m.ExcVals[0] = v(cQ)
		m.ExcPending = 1
	}
	goto a
C:
	E = *I(p.Add(a, v(u(c))+112))
	if E != 0 {
		goto G
	}
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 1756, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 52, 4)))
	ac = Fn11504(m, bq, 3565)
	a = m.M
	br = *I(p.Add(a, v(u(e))+24))
	*I(p.Add(a, v(u(c))+64)) = br
	Fn25222(m, w, 1, 3565, ac, c+64)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto d
	}
	ae = ac
	goto j
G:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 108, 4)))
	ad = m.T0[bu].(func(*base.Module, i) i)(m, E)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto d
	}
	if ad == 0 {
		ae = ad
		goto j
	}
	F = *I(p.Add(a, v(u(c))+112))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 112, 4)))
	by = m.T0[bx].(func(*base.Module, i) i)(m, F)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto d
	}
	goto F
e:
	aJ = c + 80
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 4, 4)))
	Fn15228(m, aJ, cs)
	a = m.M
	aK = y
	aL = z
	aM = A
	aN = C
	goto z
g:
	cp = i(m.ExcTag)
	cS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	k = c + 92
	cq = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 1))))
	if cq != 1 {
		goto H
	}
	aI = 0
	*I(p.Add(a, v(u(k))+12)) = aI
	*B(p.Add(a, v(u(k))+16)) = b(aI)
	cr = *I(p.Add(a, u(k)))
	Fn9058(m, cr)
	a = m.M
	*J(p.Add(a, u(k))) = 0
H:
	{
		m.ExcTag = u(cp)
		m.ExcVals[0] = v(cS)
		m.ExcPending = 1
	}
	goto a
y:
	*J(p.Add(a, v(u(c))+84)) = 0
	aq = c + 84
	*I(p.Add(a, v(u(c))+80)) = aq
	bN = *I(p.Add(a, u(l0)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 664, 4)))
	bP = m.T0[bO].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	bR = Fn43548(m, bJ, c+80, bP)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto b
	}
	if bR == 0 {
		goto I
	}
	ar = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(ar)
	if ar != 0 {
		as = 0
		goto J
	}
	bT = Fn9923(m, l0)
	a = m.M
	as = bT
J:
	at = 0
	y = as
	z = at
	A = 1
	C = at
	goto e
b:
	cn = i(m.ExcTag)
	cR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aH = c + 80
	co = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 4, 4)))
	Fn15228(m, aH, co)
	a = m.M
	{
		m.ExcTag = u(cn)
		m.ExcVals[0] = v(cR)
		m.ExcPending = 1
	}
	goto g
I:
	au = 1
	bU = *I(p.Add(a, v(u(c))+80))
	d = bU
	g = 0
	h = au
K:
	if d == aq {
		y = al
		z = g
		A = h
		C = au
		goto e
	}
	L = d + 16
	bV = Fn18153(m, L, 234918)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto b
	}
	if bV == 0 {
		goto L
	}
	x = d + 28
	bX = Fn18153(m, x, 344966)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto b
	}
	if bX == 0 {
		goto M
	}
	N = 1
	O = 0
k:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if aF == 0 {
		goto N
	}
	cl = Fn31424(m, aF)
	a = m.M
	aG = cl
O:
	d = aG
	g = N
	h = O
	goto K
L:
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	ce = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 27, 1))))
	cf = *I(p.Add(a, u(l0)))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(cf)), 664, 4)))
	ch = m.T0[cg].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+52)) = ch
	aB = 0
	if ce < aB {
		goto P
	}
	aC = L
Q:
	*I(p.Add(a, v(u(c))+48)) = aC
	Fn52178(m, 3558, 0, c+48)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto b
	}
	aD = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(aD)
	if aD != 0 {
		aE = 0
		goto R
	}
	ck = Fn9923(m, l0)
	a = m.M
	aE = ck
R:
	y = aE
	z = g
	A = h
	C = aB
	goto e
M:
	bZ = Fn18153(m, x, 100123)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto b
	}
	if bZ != 0 {
		av = 0
		N = av
		O = av
		goto k
	}
	b1 = Fn18153(m, x, 474559)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto b
	}
	if b1 != 0 {
		N = g
		O = h
		goto k
	}
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	b4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 27, 1))))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	b6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 39, 1))))
	b7 = *I(p.Add(a, u(l0)))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 664, 4)))
	b9 = m.T0[b8].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+40)) = b9
	aw = 0
	if b4 < aw {
		goto S
	}
	ax = L
T:
	*I(p.Add(a, v(u(c))+36)) = ax
	if b6 < 0 {
		goto U
	}
	ay = x
V:
	*I(p.Add(a, v(u(c))+32)) = ay
	Fn52178(m, 3559, 0, c+32)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto b
	}
	az = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(az)
	if az != 0 {
		aA = 0
		goto W
	}
	cc = Fn9923(m, l0)
	a = m.M
	aA = cc
W:
	y = aA
	z = g
	A = h
	C = aw
	goto e
S:
	ax = b3
	goto T
U:
	ay = b5
	goto V
P:
	aC = cd
	goto Q
N:
	P = d
X:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if P != cm {
		P = Q
		goto X
	}
	aG = Q
	goto O
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = 15078284
	*I(p.Add(a, v(u(l1))+4)) = 0
	aT = *I(p.Add(a, v(u(e))+8))
	*I(p.Add(a, v(u(c))+92)) = aT
	cT = *J(p.Add(a, v(u(e))+16))
	*I(p.Add(a, v(u(c))+96)) = aT + base.I32_wrap_i64(j(v(cT)>>9))&1073741823
	aU = Fn23608(m, e, l1, c+92)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto q
r:
	aX = 0
	goto s
}
func Fn37648(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bF, c, l, ak, n, o, A, bG, bH, al, am, bI, bJ, an, C, bK i
	var ao, bL, ap, aq, T, U, bM, ar, V, W, as, at, bN, bO, au, q i
	var X, av, aw, ax, bP, bQ, E, bR, bS, Y, ay, az, bT, bU, bV, aA i
	var Z, bW, aB, bX, L, N, aC, aa, ab, bY, bZ, b0, b1, b2, b3, b4 i
	var b5, aD, r, ac, aE, aF, aG, b6, b7, F, b8, b9, ad, aH, aI, ca i
	var cb, cc, aJ, ae, cd, aK, ce, aL, O, aM, P, af, cf, cg, ch, ci i
	var cj, ck, aN, cl, G, cm, aO, k, cn, aP, co, cp, aQ, K, cq, cr i
	var aR, Q, cs, aS, aT, ct, cu, aU, aV, aW, cv, cw, aX, aY, ag, R i
	var ah, f, cx, cy, aZ, a0, e, a1, cz, cA, cB, cC, cD, cE, cF, a2 i
	var cG, a3, a4, cH, s, cI, cJ, a5, cK, a6, S, cL, cM, cN, cO, cP i
	var cQ, cR, cS, ai, g, cT, cU, cV, cW, cX, cY, cZ, aj, c0, c1, c2 i
	var c3, c4, c5, c6, c7, a7, a8, a9, c8, t, c9, da, ba, db, bb, bc i
	var dc, bd, be, dd, w, de, df, bf, bg, dg, bh, bi, dh, x, di, dj i
	var bj, dk, bk, bl, bm, dl, y, dm, dn, bn, do, bo, dp, dq, bp, bq i
	var dr, br, ds, bs, dt, bt, du, dv, bu, bv, bw, bx, dw, by, dx, bz i
	var z i
	var dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN d
	var dO, dP d
	var bA, dQ, dR, dS, bB, bC, bD, dT, bE j
	_, _ = cn, cs
	bF = m.G0
	c = bF - 336
	m.G0 = c
	l = 1
	ak = 24
	n = l1 + ak
	o = l2 + ak
	dy = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 32, 8)))
	dz = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	if base.F64_lt(dy, dz) != 0 {
		A = l
		goto d
	}
	dA = *D(p.Add(a, v(u(n))+8))
	dB = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 32, 8)))
	if base.F64_gt(dA, dB) != 0 {
		A = l
		goto d
	}
	dC = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 8)))
	dD = *D(p.Add(a, v(u(o))+16))
	if base.F64_lt(dC, dD) != 0 {
		A = l
		goto d
	}
	dE = *D(p.Add(a, v(u(n))+16))
	dF = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 8)))
	if base.F64_gt(dE, dF) != 0 {
		A = l
		goto d
	}
	A = 0
d:
	if A != 0 {
		z = l
		goto b
	}
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 1))))
	if bG&1 != 0 {
		z = l
		goto b
	}
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 1))))
	if bH&1 != 0 {
		z = l
		goto b
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	am = *I(p.Add(a, v(u(l0))+12))
	bI = *I(p.Add(a, v(u(l0))+4))
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	an = *I(p.Add(a, v(u(l0))+20))
	C = *I(p.Add(a, v(u(l0))+8))
	bK = *I(p.Add(a, u(l0)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 4, 4)))
	bL = *I(p.Add(a, v(u(l1))+12))
	ap = 20
	aq = ao + bL*ap
	T = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 332, 4))) = T
	U = *I(p.Add(a, v(u(aq))+4))
	*I(p.Add(a, v(u(c))+328)) = U
	bM = *I(p.Add(a, v(u(l2))+12))
	ar = ao + bM*ap
	V = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 8, 4)))
	*I(p.Add(a, v(u(c))+324)) = V
	W = *I(p.Add(a, v(u(ar))+4))
	*I(p.Add(a, v(u(c))+320)) = W
	as = *I(p.Add(a, u(l2)))
	at = *I(p.Add(a, u(l1)))
	bN = *I(p.Add(a, v(u(l1))+72))
	*I(p.Add(a, v(u(c))+316)) = bN
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 92, 4)))
	*I(p.Add(a, v(u(c))+312)) = bO
	au = c + 328
	q = c + 308
	X = c + 304
	av = c + 300
	aw = c + 316
	ax = c + 312
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	bQ = *I(p.Add(a, v(u(l1))+72))
	E = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = bP + bQ*E
	bR = *I(p.Add(a, u(au)))
	bS = *I(p.Add(a, v(u(l1))+76))
	*I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4))) = bR + bS*E + E
	Y = *I(p.Add(a, u(q)))
	*I(p.Add(a, u(q))) = Y + E
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))) = Y
	ay = Y
k:
	az = *I(p.Add(a, u(q)))
	bT = *I(p.Add(a, u(av)))
	if az == bT {
		aA = ay
		goto l
	}
	bU = Fn30875(m, at, az, l1+E, o, C)
	a = m.M
	if bU != 0 {
		goto m
	}
	bV = *I(p.Add(a, u(X)))
	aA = bV
l:
	*I(p.Add(a, u(q))) = aA
	L = 1
	*B(p.Add(a, v(u(c))+296)) = b(L)
	*I(p.Add(a, v(u(c))+292)) = T
	*I(p.Add(a, v(u(c))+288)) = U
	N = *I(p.Add(a, v(u(c))+304))
	*I(p.Add(a, v(u(c))+284)) = N
	Fn29670(m, c+284, L)
	a = m.M
	*I(p.Add(a, v(u(c))+308)) = N
	aC = N + 24
	*I(p.Add(a, v(u(c))+304)) = aC
	Fn29670(m, c+284, 1)
	a = m.M
	aa = N
	ab = aC
n:
	bY = *I(p.Add(a, v(u(c))+300))
	if ab == bY {
		z = L
		goto b
	}
	bZ = Fn30875(m, 0-at, aa, n, o, C)
	a = m.M
	if bZ != 0 {
		z = L
		goto b
	}
	b0 = 0
	*B(p.Add(a, v(u(c))+280)) = b(b0)
	b1 = 1
	*B(p.Add(a, v(u(c))+276)) = b(b1)
	*I(p.Add(a, v(u(c))+272)) = T
	*I(p.Add(a, v(u(c))+268)) = U
	b2 = *I(p.Add(a, v(u(c))+284))
	*I(p.Add(a, v(u(c))+264)) = b2
	*I(p.Add(a, v(u(c))+260)) = ab
	*I(p.Add(a, v(u(c))+256)) = aa
	b3 = *I(p.Add(a, v(u(c))+316))
	*I(p.Add(a, v(u(c))+252)) = b3
	*I(p.Add(a, v(u(c))+248)) = l1
	b4 = *I(p.Add(a, v(u(l2))+72))
	*I(p.Add(a, v(u(c))+244)) = b4
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 4)))
	*I(p.Add(a, v(u(c))+240)) = b5
	aD = c + 320
	r = c + 236
	ac = c + 232
	aE = c + 228
	aF = c + 244
	aG = c + 240
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	b7 = *I(p.Add(a, v(u(l2))+72))
	F = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = b6 + b7*F
	b8 = *I(p.Add(a, u(aD)))
	b9 = *I(p.Add(a, v(u(l2))+76))
	*I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4))) = b8 + b9*F + F
	ad = *I(p.Add(a, u(r)))
	*I(p.Add(a, u(r))) = ad + F
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4))) = ad
	aH = ad
o:
	aI = *I(p.Add(a, u(r)))
	ca = *I(p.Add(a, u(aE)))
	if aI == ca {
		aJ = aH
		goto p
	}
	cb = Fn30875(m, as, aI, l2+F, n, C)
	a = m.M
	if cb != 0 {
		goto q
	}
	cc = *I(p.Add(a, u(ac)))
	aJ = cc
p:
	*I(p.Add(a, u(r))) = aJ
	aL = 1
	*B(p.Add(a, v(u(c))+224)) = b(aL)
	*I(p.Add(a, v(u(c))+220)) = V
	*I(p.Add(a, v(u(c))+216)) = W
	O = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+212)) = O
	Fn29670(m, c+212, aL)
	a = m.M
	*I(p.Add(a, v(u(c))+236)) = O
	aM = O + 24
	*I(p.Add(a, v(u(c))+232)) = aM
	Fn29670(m, c+212, 1)
	a = m.M
	P = O
	af = aM
r:
	cf = *I(p.Add(a, v(u(c))+228))
	if af == cf {
		goto g
	}
	cg = Fn30875(m, 0-as, P, o, n, C)
	a = m.M
	if cg != 0 {
		goto g
	}
	ch = *I(p.Add(a, v(u(l1))+12))
	ci = *I(p.Add(a, v(u(l2))+12))
	if ch != ci {
		goto f
	}
	cj = *I(p.Add(a, v(u(l1))+16))
	ck = *I(p.Add(a, v(u(l2))+16))
	if cj != ck {
		goto f
	}
	if bJ&1 == 0 {
		goto f
	}
	aN = *I(p.Add(a, v(u(c))+240))
	cl = *I(p.Add(a, v(u(c))+312))
	if aN == cl+1 {
		bu = P
		bv = aN
		goto h
	}
f:
	G = 0
	*B(p.Add(a, v(u(c))+208)) = b(G)
	*B(p.Add(a, v(u(c))+204)) = b(G)
	*I(p.Add(a, v(u(c))+200)) = V
	*I(p.Add(a, v(u(c))+196)) = W
	cm = *I(p.Add(a, v(u(c))+212))
	*I(p.Add(a, v(u(c))+192)) = cm
	*I(p.Add(a, v(u(c))+188)) = af
	*I(p.Add(a, v(u(c))+184)) = P
	aO = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+180)) = aO
	*I(p.Add(a, v(u(c))+176)) = l2
	k = c + 24
	bA = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8))) = bA
	*J(p.Add(a, v(u(k))+8)) = bA
	*H(p.Add(a, base.MemoryEA(m, v(u(k)), 36, 2))) = h(G)
	*I(p.Add(a, v(u(k))+32)) = -1
	*B(p.Add(a, v(u(k))+28)) = b(G)
	*I(p.Add(a, v(u(k))+24)) = G
	*I(p.Add(a, u(k))) = 10841320
	cn = Fn31732(m, c+64)
	a = m.M
	aP = -1
	*I(p.Add(a, v(u(c))+84)) = aP
	*I(p.Add(a, v(u(c))+68)) = an
	*I(p.Add(a, v(u(c))+140)) = aP
	*I(p.Add(a, v(u(c))+136)) = aO
	*I(p.Add(a, v(u(c))+124)) = an
	co = *I(p.Add(a, v(u(c))+316))
	*I(p.Add(a, v(u(c))+80)) = co
	dQ = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+72)) = dQ
	dR = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+128)) = dR
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 20, 4)))
	aQ = c + 16
	K = Fn37598(m, c+248, c+176, k, bI, C, am)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto e
	}
	cr = m.G0
	aR = 16
	Q = cr - aR
	m.G0 = Q
	Fn31705(m, Q+8, K)
	a = m.M
	dS = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 8))) = dS
	cs = Fn31744(m, aQ, cp)
	a = m.M
	m.G0 = Q + aR
	aS = c + 8
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 4)))
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 20, 4)))
	aU = ct + cu
	aV = base.I32_div_u_s(aU, i(26))
	aW = aT + aV<<2
	cv = *I(p.Add(a, v(u(K))+8))
	if cv != aT {
		goto s
	}
	aX = 0
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(aS)), 4, 4))) = aX
	*I(p.Add(a, u(aS))) = aW
	bB = *J(p.Add(a, v(u(c))+16))
	bC = 32
	bD = j(v(bB) >> (uint(bC) % 64))
	dT = *J(p.Add(a, v(u(c))+8))
	bE = j(v(dT) >> (uint(bC) % 64))
	aY = base.I32_wrap_i64(bE)
	ag = base.I32_wrap_i64(bD)
	R = base.I32_wrap_i64(bB)
u:
	ah = 0
v:
	f = ag + ah
	if f == aY {
		goto a
	}
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 4, 4)))
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(cx)), 0, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(cy)), 4, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(f+48)), 0, 4)))
	e = aZ + a0*20
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(f+104)), 0, 4)))
	if a0 != a1 {
		goto w
	}
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 4)))
	if cz != 0 {
		goto a
	}
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(cA)), 44, 4)))
	cC = m.T0[cB].(func(*base.Module, i) i)(m, e)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto e
	}
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(f+56)), 0, 4)))
	if cE != 0 {
		goto a
	}
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(f+112)), 0, 4)))
	if cF != cC+-2 {
		goto a
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	a3 = cG + -24
	a4 = 0
	cH = m.G0
	s = cH - 16
	m.G0 = s
	dG = *D(p.Add(a, base.MemoryEA(m, v(u(a2)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8))) = dG
	dH = *D(p.Add(a, base.MemoryEA(m, v(u(a3)), 8, 8)))
	*D(p.Add(a, u(s))) = dH
	cI = Fn29370(m, s+8, s)
	a = m.M
	if cI == a4 {
		a5 = a4
		goto x
	}
	cJ = Fn29440(m, a2, a3)
	a = m.M
	a5 = cJ
x:
	m.G0 = s + 16
	if a5 == 0 {
		goto a
	}
	cK = m.G0
	a6 = 16
	S = cK - a6
	m.G0 = S
	*J(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 8))) = 0
	cL = Fn29370(m, f+64, S+8)
	a = m.M
	m.G0 = S + a6
	if cL == 0 {
		goto a
	}
c:
	do = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	bo = ah + 152
	if 3952-ag+do != bo {
		ah = bo
		goto v
	}
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	ag = dp
	R = R + 4
	goto u
b:
	m.G0 = c + 336
	return z
m:
	Z = *I(p.Add(a, u(q)))
	*I(p.Add(a, u(q))) = Z + 24
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	aB = 1
	*I(p.Add(a, u(aw))) = bW + aB
	*I(p.Add(a, u(X))) = Z
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	*I(p.Add(a, u(ax))) = bX + aB
	ay = Z
	goto k
y:
	z = 0
	goto b
q:
	ae = *I(p.Add(a, u(r)))
	*I(p.Add(a, u(r))) = ae + 24
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	aK = 1
	*I(p.Add(a, u(aF))) = cd + aK
	*I(p.Add(a, u(ac))) = ae
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	*I(p.Add(a, u(aG))) = ce + aK
	aH = ae
	goto o
h:
	bw = 24
	bx = bu + bw
	*I(p.Add(a, v(u(c))+236)) = bx
	dw = *I(p.Add(a, v(u(c))+232))
	by = dw + bw
	*I(p.Add(a, v(u(c))+232)) = by
	dx = *I(p.Add(a, v(u(c))+244))
	bz = 1
	*I(p.Add(a, v(u(c))+244)) = dx + bz
	Fn29670(m, c+212, bz)
	a = m.M
	*I(p.Add(a, v(u(c))+240)) = bv + 1
	P = bx
	af = by
	goto r
a:
	bt = base.B2i32(f != aY) & base.B2i32(bD != bE)
	*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))) = b(bt)
	if bt != 0 {
		goto y
	}
	du = *I(p.Add(a, v(u(c))+240))
	dv = *I(p.Add(a, v(u(c))+236))
	bu = dv
	bv = du
	goto h
g:
	dq = *I(p.Add(a, v(u(c))+308))
	bp = 24
	bq = dq + bp
	*I(p.Add(a, v(u(c))+308)) = bq
	dr = *I(p.Add(a, v(u(c))+304))
	br = dr + bp
	*I(p.Add(a, v(u(c))+304)) = br
	ds = *I(p.Add(a, v(u(c))+316))
	bs = 1
	*I(p.Add(a, v(u(c))+316)) = ds + bs
	Fn29670(m, c+284, bs)
	a = m.M
	dt = *I(p.Add(a, v(u(c))+312))
	*I(p.Add(a, v(u(c))+312)) = dt + 1
	aa = bq
	ab = br
	goto n
e:
	return 0
s:
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4)))
	aX = cw + (aU-aV*26)*152
	goto t
w:
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	cO = Fn29294(m, cM, cN+-24)
	a = m.M
	if cO == 0 {
		goto z
	}
	ai = 0
i:
	if ai == 0 {
		goto a
	}
	g = aZ + a1*20
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	cV = Fn29294(m, cT, cU+-24)
	a = m.M
	if cV == 0 {
		goto A
	}
	aj = 0
j:
	if aj == 0 {
		goto a
	}
	c0 = *I(p.Add(a, u(e)))
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(c0)), 44, 4)))
	c2 = m.T0[c1].(func(*base.Module, i) i)(m, e)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto e
	}
	if c2 != 2 {
		goto c
	}
	c4 = *I(p.Add(a, u(g)))
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(c4)), 44, 4)))
	c6 = m.T0[c5].(func(*base.Module, i) i)(m, g)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto e
	}
	if c6 != 2 {
		goto c
	}
	a7 = *I(p.Add(a, v(u(e))+4))
	a8 = *I(p.Add(a, v(u(g))+4))
	a9 = 0
	c8 = m.G0
	t = c8 - 16
	m.G0 = t
	dI = *D(p.Add(a, base.MemoryEA(m, v(u(a7)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8))) = dI
	dJ = *D(p.Add(a, base.MemoryEA(m, v(u(a8)), 8, 8)))
	*D(p.Add(a, u(t))) = dJ
	c9 = Fn29370(m, t+8, t)
	a = m.M
	if c9 == a9 {
		ba = a9
		goto B
	}
	da = Fn29440(m, a7, a8)
	a = m.M
	ba = da
B:
	m.G0 = t + 16
	if ba == 0 {
		goto C
	}
	db = *I(p.Add(a, v(u(e))+8))
	bb = -24
	bc = db + bb
	dc = *I(p.Add(a, v(u(g))+8))
	bd = dc + bb
	be = 0
	dd = m.G0
	w = dd - 16
	m.G0 = w
	dK = *D(p.Add(a, base.MemoryEA(m, v(u(bc)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8))) = dK
	dL = *D(p.Add(a, base.MemoryEA(m, v(u(bd)), 8, 8)))
	*D(p.Add(a, u(w))) = dL
	de = Fn29370(m, w+8, w)
	a = m.M
	if de == be {
		bf = be
		goto D
	}
	df = Fn29440(m, bc, bd)
	a = m.M
	bf = df
D:
	m.G0 = w + 16
	if bf == 0 {
		goto c
	}
	goto a
z:
	cP = *I(p.Add(a, v(u(e))+4))
	cQ = Fn29294(m, f, cP)
	a = m.M
	if cQ != 0 {
		ai = 1
		goto i
	}
	cR = *I(p.Add(a, v(u(e))+8))
	cS = Fn29294(m, f, cR+-24)
	a = m.M
	ai = cS
	goto i
A:
	cW = *I(p.Add(a, v(u(g))+4))
	cX = Fn29294(m, f, cW)
	a = m.M
	if cX != 0 {
		aj = 1
		goto j
	}
	cY = *I(p.Add(a, v(u(g))+8))
	cZ = Fn29294(m, f, cY+-24)
	a = m.M
	aj = cZ
	goto j
C:
	bg = *I(p.Add(a, v(u(e))+4))
	dg = *I(p.Add(a, v(u(g))+8))
	bh = dg + -24
	bi = 0
	dh = m.G0
	x = dh - 16
	m.G0 = x
	dM = *D(p.Add(a, base.MemoryEA(m, v(u(bg)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8))) = dM
	dN = *D(p.Add(a, base.MemoryEA(m, v(u(bh)), 8, 8)))
	*D(p.Add(a, u(x))) = dN
	di = Fn29370(m, x+8, x)
	a = m.M
	if di == bi {
		bj = bi
		goto E
	}
	dj = Fn29440(m, bg, bh)
	a = m.M
	bj = dj
E:
	m.G0 = x + 16
	if bj == 0 {
		goto c
	}
	dk = *I(p.Add(a, v(u(e))+8))
	bk = dk + -24
	bl = *I(p.Add(a, v(u(g))+4))
	bm = 0
	dl = m.G0
	y = dl - 16
	m.G0 = y
	dO = *D(p.Add(a, base.MemoryEA(m, v(u(bk)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8))) = dO
	dP = *D(p.Add(a, base.MemoryEA(m, v(u(bl)), 8, 8)))
	*D(p.Add(a, u(y))) = dP
	dm = Fn29370(m, y+8, y)
	a = m.M
	if dm == bm {
		bn = bm
		goto F
	}
	dn = Fn29440(m, bk, bl)
	a = m.M
	bn = dn
F:
	m.G0 = y + 16
	if bn != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn39096(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a6, c, af, f, g, a7, k, ag, y, ah, e, r, s, z, a8, a9 i
	var ai, ba, bb, bc, bd, be, aj, bf, bg, ak, bh, U, V, W, bi, bj i
	var al, am, bk, X, Y, Z, an, ao, bl, bm, t, ap, l, aa, aq, ar i
	var as, bn, bo, ab, bp, bq, at, au, av, br, bs, aw, bt, ax, bu, bv i
	var A, bw, ay, bx, by, bz, bA, o, bB, bC, bD, bE, C, bF, az, bG i
	var bH, aA, n, ac, aB, aC, aD, bI, bJ, ad, bK, bL, aE, aF, bM, bN i
	var aG, bO, aH, bP, bQ, aI, bR, aJ, bS, bT, bU, bV, w, bW, bX, bY i
	var aK, bZ, b0, aL, b1, b2, b3, b4, b5, b6, b7, b8, x, b9, E, ca i
	var cb, cc, cd, ce, F, cf, cg, ch, ci, cj, G, ck, aM, cl, cm, cn i
	var K, co, cp, aN, cq, cr, cs, L, ct, aO, cu, cv, cw, N, cx, cy i
	var aP, cz, cA, cB, cC, O, cD, cE, cF, cG, cH, P, cI, cJ, cK, cL i
	var cM, Q, cN, aQ, cO, cP, cQ, R, cR, cS, aR, cT, cU, cV, S, cW i
	var aS, cX, cY, cZ, T, c0, c1, aT, c2, c3, c4, c5, c6, c7, aU, c8 i
	var c9, aV, da, db, aW, dc, dd, aX, de, q i
	var aY, aZ, a0, ae, a1, df, a2, a3, a4, a5, dg, dh, di, dj d
	var dk, dl, dm, dn, do, dp j
	_, _ = b0, b5
	a6 = m.G0
	c = a6 - 368
	m.G0 = c
	af = 24
	f = l1 + af
	g = l2 + af
	a7 = m.G0
	k = a7 - 16
	m.G0 = k
	aY = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = aY
	aZ = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	a0 = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*D(p.Add(a, u(k))) = a0
	if base.F64_lt(base.F64_sub(aZ, aY), d(6.283185307179586)) == 0 {
		goto d
	}
	ae = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	a1 = base.F64_sub(ae, a0)
	if base.F64_lt(a1, d(6.283185307179586)) == 0 {
		goto d
	}
	df = Fn29993(m, k+8, k)
	a = m.M
	a2 = *D(p.Add(a, v(u(k))+8))
	a3 = base.F64_add(df, a2)
	if base.F64_gt(a3, aZ) == 0 {
		goto d
	}
	a4 = base.F64_add(a1, base.F64_add(a3, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(a4, ae)), d(3.141592653589793)) != 0 {
		goto m
	}
	a5 = a4
n:
	if base.F64_lt(a5, a2) != 0 {
		y = 1
		goto e
	}
d:
	ag = 1
	dg = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	dh = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	if base.F64_lt(dg, dh) != 0 {
		y = ag
		goto e
	}
	di = *D(p.Add(a, v(u(f))+8))
	dj = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8)))
	if base.F64_gt(di, dj) != 0 {
		y = ag
		goto e
	}
	y = 0
e:
	m.G0 = k + 16
	if y != 0 {
		q = 1
		goto a
	}
	ah = 1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	r = *I(p.Add(a, v(u(l0))+24))
	s = *I(p.Add(a, v(u(l0))+20))
	z = *I(p.Add(a, v(u(l0))+16))
	a8 = *I(p.Add(a, v(u(l0))+12))
	a9 = *I(p.Add(a, v(u(l0))+8))
	ai = *I(p.Add(a, v(u(l0))+4))
	ba = *I(p.Add(a, u(l0)))
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if bb != ah {
		goto o
	}
	bc = *I(p.Add(a, v(u(l1))+64))
	bd = *I(p.Add(a, v(u(l1))+68))
	if u(bc+1) < u(bd) {
		q = ah
		goto a
	}
o:
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if be != 1 {
		goto p
	}
	aj = 1
	bf = *I(p.Add(a, v(u(l2))+64))
	bg = *I(p.Add(a, v(u(l2))+68))
	if u(bf+aj) < u(bg) {
		q = aj
		goto a
	}
p:
	ak = *I(p.Add(a, v(u(l1))+16))
	if -1 < ak {
		goto q
	}
	U = ai + 4
r:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 364, 4))) = V
	W = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4)))
	*I(p.Add(a, v(u(c))+360)) = W
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 4, 4)))
	bj = *I(p.Add(a, v(u(l2))+12))
	al = bi + bj*44
	am = *I(p.Add(a, v(u(l2))+16))
	if -1 < am {
		goto s
	}
	X = al + 4
t:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	*I(p.Add(a, v(u(c))+356)) = Y
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4)))
	*I(p.Add(a, v(u(c))+352)) = Z
	an = *I(p.Add(a, u(l2)))
	ao = *I(p.Add(a, u(l1)))
	bl = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+348)) = bl
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+344)) = bm
	t = 0
	*I(p.Add(a, v(u(c))+340)) = t
	*I(p.Add(a, v(u(c))+336)) = t
	*I(p.Add(a, v(u(c))+332)) = t
	ap = c + 360
	l = c + 340
	aa = c + 336
	aq = c + 332
	ar = c + 348
	as = c + 344
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	bo = *I(p.Add(a, v(u(l1))+56))
	ab = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = bn + (t-bo)*ab
	bp = *I(p.Add(a, u(ap)))
	bq = *I(p.Add(a, v(u(l1))+60))
	at = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4))) = bp + (t-bq)*ab + at
	au = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = au + at
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = au
u:
	av = *I(p.Add(a, u(l)))
	br = *I(p.Add(a, u(aq)))
	if av == br {
		goto f
	}
	bs = Fn29994(m, ao, av+-24, l1+ab, g, s)
	a = m.M
	if bs == 0 {
		goto f
	}
	aw = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = aw + -24
	*I(p.Add(a, u(aa))) = aw
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	ax = 1
	*I(p.Add(a, u(ar))) = bt + ax
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	*I(p.Add(a, u(as))) = bu + ax
	goto u
a:
	m.G0 = c + 368
	return q
m:
	a5 = ae
	goto n
q:
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 28, 4)))
	U = bh + ak*24
	goto r
s:
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 28, 4)))
	X = bk + am*24
	goto t
v:
	A = 1
	*B(p.Add(a, v(u(c))+328)) = b(A)
	*I(p.Add(a, v(u(c))+324)) = V
	*I(p.Add(a, v(u(c))+320)) = W
	bw = *I(p.Add(a, v(u(c))+336))
	*I(p.Add(a, v(u(c))+316)) = bw
	Fn30283(m, c+316, A)
	a = m.M
	ay = *I(p.Add(a, v(u(c))+336))
	*I(p.Add(a, v(u(c))+340)) = ay
	*I(p.Add(a, v(u(c))+336)) = ay + -24
	Fn30283(m, c+316, 1)
	a = m.M
w:
	bx = *I(p.Add(a, v(u(c))+336))
	by = *I(p.Add(a, v(u(c))+332))
	if bx == by {
		q = A
		goto a
	}
	bz = *I(p.Add(a, v(u(c))+340))
	bA = Fn29994(m, 0-ao, bz+-24, f, g, s)
	a = m.M
	if bA != 0 {
		q = A
		goto a
	}
	o = 0
	*B(p.Add(a, v(u(c))+280)) = b(o)
	bB = 1
	*B(p.Add(a, v(u(c))+276)) = b(bB)
	*I(p.Add(a, v(u(c))+272)) = V
	*I(p.Add(a, v(u(c))+268)) = W
	bC = *I(p.Add(a, v(u(c))+316))
	*I(p.Add(a, v(u(c))+264)) = bC
	bD = *I(p.Add(a, v(u(c))+348))
	*I(p.Add(a, v(u(c))+252)) = bD
	*I(p.Add(a, v(u(c))+248)) = l1
	bE = *I(p.Add(a, v(u(c))+336))
	C = -24
	*I(p.Add(a, v(u(c))+260)) = bE + C
	bF = *I(p.Add(a, v(u(c))+340))
	*I(p.Add(a, v(u(c))+256)) = bF + C
	dk = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+288)), 0, 8))) = dk
	az = z + 8
	dl = *J(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+296)), 0, 8))) = dl
	bG = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+244)) = bG
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+240)) = bH
	*I(p.Add(a, v(u(c))+236)) = o
	*I(p.Add(a, v(u(c))+232)) = o
	*I(p.Add(a, v(u(c))+228)) = o
	aA = c + 352
	n = c + 236
	ac = c + 232
	aB = c + 228
	aC = c + 244
	aD = c + 240
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	bJ = *I(p.Add(a, v(u(l2))+56))
	ad = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = bI + (o-bJ)*ad
	bK = *I(p.Add(a, u(aA)))
	bL = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4))) = bK + (o-bL)*ad + C
	aE = *I(p.Add(a, u(n)))
	*I(p.Add(a, u(n))) = aE + C
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4))) = aE
x:
	aF = *I(p.Add(a, u(n)))
	bM = *I(p.Add(a, u(aB)))
	if aF == bM {
		goto g
	}
	bN = Fn29994(m, an, aF+-24, l2+ad, f, s)
	a = m.M
	if bN == 0 {
		goto g
	}
	aG = *I(p.Add(a, u(n)))
	*I(p.Add(a, u(n))) = aG + -24
	*I(p.Add(a, u(ac))) = aG
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	aH = 1
	*I(p.Add(a, u(aC))) = bO + aH
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	*I(p.Add(a, u(aD))) = bP + aH
	goto x
f:
	bv = *I(p.Add(a, u(aa)))
	*I(p.Add(a, u(l))) = bv
	goto v
y:
	q = 0
	goto a
z:
	aI = 1
	*B(p.Add(a, v(u(c))+224)) = b(aI)
	*I(p.Add(a, v(u(c))+220)) = Y
	*I(p.Add(a, v(u(c))+216)) = Z
	bR = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+212)) = bR
	Fn30283(m, c+212, aI)
	a = m.M
	aJ = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+236)) = aJ
	*I(p.Add(a, v(u(c))+232)) = aJ + -24
	Fn30283(m, c+212, 1)
	a = m.M
A:
	bS = *I(p.Add(a, v(u(c))+232))
	bT = *I(p.Add(a, v(u(c))+228))
	if bS == bT {
		goto h
	}
	bU = *I(p.Add(a, v(u(c))+236))
	bV = Fn29994(m, 0-an, bU+-24, g, f, s)
	a = m.M
	if bV != 0 {
		goto h
	}
	w = 0
	*B(p.Add(a, v(u(c))+176)) = b(w)
	*B(p.Add(a, v(u(c))+172)) = b(w)
	*I(p.Add(a, v(u(c))+168)) = Y
	*I(p.Add(a, v(u(c))+164)) = Z
	bW = *I(p.Add(a, v(u(c))+212))
	*I(p.Add(a, v(u(c))+160)) = bW
	bX = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+148)) = bX
	bY = *I(p.Add(a, v(u(c))+232))
	aK = -24
	*I(p.Add(a, v(u(c))+156)) = bY + aK
	bZ = *I(p.Add(a, v(u(c))+236))
	*I(p.Add(a, v(u(c))+152)) = bZ + aK
	*I(p.Add(a, v(u(c))+144)) = l2
	dm = *J(p.Add(a, u(z)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = dm
	dn = *J(p.Add(a, u(az)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 8))) = dn
	*H(p.Add(a, v(u(c))+28)) = h(w)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(w)
	*I(p.Add(a, v(u(c))+16)) = w
	b0 = Fn30236(m, c+32)
	a = m.M
	aL = -1
	*I(p.Add(a, v(u(c))+52)) = aL
	*I(p.Add(a, v(u(c))+36)) = ba
	*I(p.Add(a, v(u(c))+108)) = aL
	*I(p.Add(a, v(u(c))+92)) = a9
	b1 = *I(p.Add(a, v(u(c))+348))
	*I(p.Add(a, v(u(c))+48)) = b1
	do = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = do
	b2 = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+104)) = b2
	dp = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+96)) = dp
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	b4 = *I(p.Add(a, u(r)))
	b5 = Fn30234(m, c+248, c+144, c, z, s, r)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto B
	}
	b7 = *I(p.Add(a, u(r)))
	b8 = *I(p.Add(a, v(u(r))+4))
	x = b7 + (b3 - b4)
C:
	if x == b8 {
		goto D
	}
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(x+32)), 0, 4)))
	switch b9 + -1 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	default:
	}
b:
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(x+88)), 0, 4)))
	switch cC + -1 {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	case 3:
		goto L
	default:
	}
c:
	x = x + 144
	goto C
g:
	bQ = *I(p.Add(a, u(ac)))
	*I(p.Add(a, u(n))) = bQ
	goto z
h:
	db = *I(p.Add(a, v(u(c))+340))
	aW = -24
	*I(p.Add(a, v(u(c))+340)) = db + aW
	dc = *I(p.Add(a, v(u(c))+336))
	*I(p.Add(a, v(u(c))+336)) = dc + aW
	dd = *I(p.Add(a, v(u(c))+348))
	aX = 1
	*I(p.Add(a, v(u(c))+348)) = dd + aX
	Fn30283(m, c+316, aX)
	a = m.M
	de = *I(p.Add(a, v(u(c))+344))
	*I(p.Add(a, v(u(c))+344)) = de + 1
	goto w
B:
	return 0
D:
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	c6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c5)), 9, 1))))
	if c6 != 0 {
		goto y
	}
	c7 = *I(p.Add(a, v(u(c))+236))
	aU = -24
	*I(p.Add(a, v(u(c))+236)) = c7 + aU
	c8 = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+232)) = c8 + aU
	c9 = *I(p.Add(a, v(u(c))+244))
	aV = 1
	*I(p.Add(a, v(u(c))+244)) = c9 + aV
	Fn30283(m, c+212, aV)
	a = m.M
	da = *I(p.Add(a, v(u(c))+240))
	*I(p.Add(a, v(u(c))+240)) = da + 1
	goto A
G:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 12, 4)))
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(ct)), 4, 1))))
	if aO == 70 {
		goto M
	}
	if aO != 48 {
		goto N
	}
M:
	cu = 1
	*B(p.Add(a, v(u(L))+9)) = b(cu)
O:
	N = *I(p.Add(a, u(e)))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	cy = i(*B(p.Add(a, base.MemoryEA(m, v(u(cx)), 2, 1))))
	aP = cy + -48
	if 22 < u(aP) {
		goto i
	}
	if i(1)<<(uint(aP)%32)&4194307 == 0 {
		goto i
	}
	cz = 1
	*B(p.Add(a, v(u(N))+9)) = b(cz)
P:
	goto b
H:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(ck)), 4, 1))))
	if aM == 70 {
		goto Q
	}
	if aM != 48 {
		goto R
	}
Q:
	cl = 1
	*B(p.Add(a, v(u(G))+9)) = b(cl)
S:
	K = *I(p.Add(a, u(e)))
	co = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 12, 4)))
	cp = i(*B(p.Add(a, base.MemoryEA(m, v(u(co)), 0, 1))))
	aN = cp + -48
	if 22 < u(aN) {
		goto j
	}
	if i(1)<<(uint(aN)%32)&4194307 == 0 {
		goto j
	}
	cq = 1
	*B(p.Add(a, v(u(K))+9)) = b(cq)
T:
	goto b
F:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 12, 4)))
	cg = i(*B(p.Add(a, base.MemoryEA(m, v(u(cf)), 4, 1))))
	if cg != 70 {
		goto U
	}
	ch = 1
	*B(p.Add(a, v(u(F))+9)) = b(ch)
V:
	goto b
E:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	cb = i(*B(p.Add(a, base.MemoryEA(m, v(u(ca)), 4, 1))))
	if cb != 70 {
		goto W
	}
	cc = 1
	*B(p.Add(a, v(u(E))+9)) = b(cc)
X:
	goto b
W:
	cd = i(*B(p.Add(a, v(u(E))+4)))
	if 245 < u((cd+-58)&255) {
		goto Y
	}
	ce = 48
	*B(p.Add(a, v(u(E))+4)) = b(ce)
Y:
	goto X
U:
	ci = i(*B(p.Add(a, v(u(F))+4)))
	if 245 < u((ci+-58)&255) {
		goto Z
	}
	cj = 48
	*B(p.Add(a, v(u(F))+4)) = b(cj)
Z:
	goto V
R:
	cm = i(*B(p.Add(a, v(u(G))+4)))
	if 246 < u((cm+-58)&255) {
		goto aa
	}
	cn = 49
	*B(p.Add(a, v(u(G))+4)) = b(cn)
aa:
	goto S
j:
	cr = i(*B(p.Add(a, u(K))))
	if 247 < u((cr+-58)&255) {
		goto ab
	}
	cs = 50
	*B(p.Add(a, u(K))) = b(cs)
ab:
	goto T
N:
	cv = i(*B(p.Add(a, v(u(L))+4)))
	if 246 < u((cv+-58)&255) {
		goto ac
	}
	cw = 49
	*B(p.Add(a, v(u(L))+4)) = b(cw)
ac:
	goto O
i:
	cA = i(*B(p.Add(a, v(u(N))+2)))
	if 247 < u((cA+-58)&255) {
		goto ad
	}
	cB = 50
	*B(p.Add(a, v(u(N))+2)) = b(cB)
ad:
	goto P
K:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4)))
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(cW)), 4, 1))))
	if aS == 70 {
		goto ae
	}
	if aS != 48 {
		goto af
	}
ae:
	cX = 1
	*B(p.Add(a, v(u(S))+9)) = b(cX)
ag:
	T = *I(p.Add(a, u(e)))
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	c1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c0)), 6, 1))))
	aT = c1 + -48
	if 22 < u(aT) {
		goto k
	}
	if i(1)<<(uint(aT)%32)&4194307 == 0 {
		goto k
	}
	c2 = 1
	*B(p.Add(a, v(u(T))+9)) = b(c2)
ah:
	goto c
L:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4)))
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(cN)), 4, 1))))
	if aQ == 70 {
		goto ai
	}
	if aQ != 48 {
		goto aj
	}
ai:
	cO = 1
	*B(p.Add(a, v(u(Q))+9)) = b(cO)
ak:
	R = *I(p.Add(a, u(e)))
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4)))
	cS = i(*B(p.Add(a, base.MemoryEA(m, v(u(cR)), 0, 1))))
	aR = cS + -48
	if 22 < u(aR) {
		goto l
	}
	if i(1)<<(uint(aR)%32)&4194307 == 0 {
		goto l
	}
	cT = 1
	*B(p.Add(a, v(u(R))+9)) = b(cT)
al:
	goto c
J:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 12, 4)))
	cJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(cI)), 4, 1))))
	if cJ != 70 {
		goto am
	}
	cK = 1
	*B(p.Add(a, v(u(P))+9)) = b(cK)
an:
	goto c
I:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4)))
	cE = i(*B(p.Add(a, base.MemoryEA(m, v(u(cD)), 4, 1))))
	if cE != 70 {
		goto ao
	}
	cF = 1
	*B(p.Add(a, v(u(O))+9)) = b(cF)
ap:
	goto c
ao:
	cG = i(*B(p.Add(a, v(u(O))+4)))
	if 245 < u((cG+-58)&255) {
		goto aq
	}
	cH = 48
	*B(p.Add(a, v(u(O))+4)) = b(cH)
aq:
	goto ap
am:
	cL = i(*B(p.Add(a, v(u(P))+4)))
	if 245 < u((cL+-58)&255) {
		goto ar
	}
	cM = 48
	*B(p.Add(a, v(u(P))+4)) = b(cM)
ar:
	goto an
aj:
	cP = i(*B(p.Add(a, v(u(Q))+4)))
	if 246 < u((cP+-58)&255) {
		goto as
	}
	cQ = 49
	*B(p.Add(a, v(u(Q))+4)) = b(cQ)
as:
	goto ak
l:
	cU = i(*B(p.Add(a, u(R))))
	if 247 < u((cU+-58)&255) {
		goto at
	}
	cV = 50
	*B(p.Add(a, u(R))) = b(cV)
at:
	goto al
af:
	cY = i(*B(p.Add(a, v(u(S))+4)))
	if 246 < u((cY+-58)&255) {
		goto au
	}
	cZ = 49
	*B(p.Add(a, v(u(S))+4)) = b(cZ)
au:
	goto ag
k:
	c3 = i(*B(p.Add(a, v(u(T))+6)))
	if 247 < u((c3+-58)&255) {
		goto av
	}
	c4 = 50
	*B(p.Add(a, v(u(T))+6)) = b(c4)
av:
	goto ah
}
func Fn45274(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var ar, w, dP, dQ, dR, dS j
	var dT, c, dU, e, dV, as, bz, bA, bB, bC, ad, at, bD, au, bE, bF i
	var dW, d, dX, N, dY, av, dZ, d0, bG, bH, d1, d2, d3, d4, d5, d6 i
	var d7, d8, d9, ea, eb, ec, bI, bJ, bK, bL, bM, ae, aw, bN, ax, bO i
	var bP, O, ed, bQ, bR, ay, ee, ef, az, bS, eg, f, eh, aA, ei, bT i
	var ej, P, aB, aC, aD, aE, aF, ek, el, aG, bU, aH, aI, Q, af, ag i
	var aJ, bV, ah, ai, bW, bX, bY, bZ, b0, b1, A, em, b2, R, T, en i
	var eo, b3, ep, eq, b4, er, es, b5, et, eu, b6, ev, C, D, b7, b8 i
	var b9, ca, cb, V, W, ew, aK, ex, aL, ey, aM, ez, aN, eA, aO, cc i
	var cd, E, ce, cf, cg, ch, ci, eB, aP, cj, eC, ck, cl, eD, aQ, cm i
	var eE, cn, co, eF, aR, cp, eG, cq, cr, eH, aS, cs, eI, ct, cu, eJ i
	var cv, aT, eK, cw, cx, aU, aj, aV, l, cy, aW, eL, x, q, eM, r i
	var cz, eN, eO, cA, eP, eQ, cB, eR, eS, cC, eT, eU, cD, eV, eW, cE i
	var eX, eY, cF, cG, eZ, e0, cH, cI, aX, cJ, aY, aZ, a0, cK, a1, e1 i
	var e2, cL, cM, cN, cO, e3, e4, e5, cP, e6, e7, e8, a2, e9, a3, fa i
	var fb, g, fc, fd, fe, ff, fg, fh, fi, fj, fk, cQ, fl, cR, a4, fm i
	var fn, ak, a5, a6, a7, a8, a9, fo, fp, ba, cS, bb, bc, X, al, am i
	var bd, cT, an, ao, cU, cV, cW, cX, cY, cZ, F, fq, c0, Y, Z, fr i
	var fs, c1, ft, fu, c2, fv, fw, c3, fx, fy, c4, fz, G, K, c5, c6 i
	var c7, c8, c9, aa, ab, fA, be, fB, bf, fC, bg, fD, bh, fE, bi, da i
	var db, L, dc, dd, de, df, dg, fF, bj, dh, fG, di, dj, fH, bk, dk i
	var fI, dl, dm, fJ, bl, dn, fK, do, dp, fL, bm, dq, fM, dr, ds, fN i
	var dt, bn, fO, du, dv, bo, ap, bp, n, dw, bq, fP, y, s, fQ, t i
	var dx, fR, fS, dy, fT, fU, dz, fV, fW, dA, fX, fY, dB, fZ, f0, dC i
	var f1, f2, dD, dE, f3, f4, dF, dG, br, dH, bs, bt, bu, dI, bv, f5 i
	var f6, dJ, dK, dL, dM, f7, f8, f9, dN, ga, gb, gc, bw, gd, z, o i
	var ge, gf, gg, gh, gi, gj, gk, bx, gl, gm, gn, gp, dO, gq, gr, aq i
	var gs, gt, gu, by, gv, gw, gx, gy, gz, gA, ac i
	_, _, _ = d7, fa, gq
	ar = l1
	dT = m.G0
	c = dT - 176
	m.G0 = c
	dU = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2328, 1))))
	if dU&2 == 0 {
		goto l
	}
	e = Fn9012(m, 8)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 11144684
	as = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = as
	bz = l0 + 32
	bA = i(*B(p.Add(a, v(u(l0))+32)))
	if bA == as {
		au = as
		goto m
	}
	bB = 0
	bC = bA
	ad = l0 + 33
n:
	if bC&255 == 47 {
		goto o
	}
	at = bB
p:
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))))
	if bD != 0 {
		bB = at
		bC = bD
		ad = ad + 1
		goto n
	}
	au = at
m:
	if au != 0 {
		goto q
	}
	bE = 0
r:
	bF = bz + bE
	dW = Fn9478(m, bF)
	a = m.M
	d = Fn9782(m, c+164, bF, dW)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto s
	}
	N = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 4))) = N
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(c+148)), 0, 8))) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(c+156)), 0, 4))) = N
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = w
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 2))) = h(N)
	*J(p.Add(a, v(u(c))+120)) = w
	*I(p.Add(a, v(u(c))+112)) = N
	*I(p.Add(a, v(u(c))+104)) = 41
	*J(p.Add(a, v(u(c))+88)) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 8))) = 1095216660480
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 8))) = w
	*I(p.Add(a, v(u(c))+48)) = 11010248
	dY = *I(p.Add(a, v(u(l0))+584))
	if dY == 1 {
		goto t
	}
	av = N
u:
	dZ = Fn45270(m, l0, av|1089)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		z = e
		o = d
		goto a
	}
	if dZ != 0 {
		by = 1
		goto d
	}
	bG = *I(p.Add(a, v(u(l0))+4))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 4, 4)))
	d1 = *I(p.Add(a, u(bG)))
	d2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if d2 < 0 {
		goto v
	}
	d3 = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = d3
	dP = *J(p.Add(a, u(d)))
	*J(p.Add(a, v(u(c))+32)) = dP
w:
	d7 = Fn9696(m, c+140, c+32)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto x
	}
	g = d1 + bH
	fc = i(*S(p.Add(a, v(u(c))+43)))
	if -1 < fc {
		goto y
	}
	fd = *I(p.Add(a, v(u(c))+32))
	fe = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, fd, fe&2147483647)
	a = m.M
y:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 8))) = ar
	ff = *I(p.Add(a, u(e)))
	fg = *I(p.Add(a, base.MemoryEA(m, v(u(ff)), 4, 4)))
	m.T0[fg].(func(*base.Module, i, i, i, i, i))(m, c+24, e, c+48, g+19, 1070)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		z = e
		o = d
		goto a
	}
	fi = i(*B(p.Add(a, v(u(c))+28)))
	if fi != 0 {
		goto e
	}
	fj = *I(p.Add(a, v(u(c))+24))
	fk = 41
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 1))) = b(fk)
	cQ = 0
	*I(p.Add(a, u(g))) = cQ
	fl = *I(p.Add(a, base.MemoryEA(m, 0, 17711180, 4)))
	*H(p.Add(a, base.MemoryEA(m, v(u(g)), 17, 2))) = h(cQ)
	*U(p.Add(a, v(u(g))+13)) = u(ar)
	cR = fj + av
	a4 = cR + 19
	*I(p.Add(a, v(u(g))+9)) = a4
	*I(p.Add(a, v(u(g))+5)) = fl
	fm = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(fm)), 4, 4))) = a4 + bH
	fn = *I(p.Add(a, v(u(l0))+584))
	if fn != 1 {
		goto z
	}
	ak = cR + 15
	if g != 0 {
		goto A
	}
	dM = 0
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(g+a4+-4)), 0, 4))) = dM
z:
	f7 = Fn45271(m, l0)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		z = e
		o = d
		goto a
	}
	if f7 != 0 {
		goto e
	}
	f9 = *I(p.Add(a, u(l0)))
	dN = Fn24176(m, f9)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		z = e
		o = d
		goto a
	}
	gb = *I(p.Add(a, base.MemoryEA(m, v(u(dN)), 0, 4)))
	gc = *I(p.Add(a, base.MemoryEA(m, v(u(gb)), 148, 4)))
	bw = m.T0[gc].(func(*base.Module, i) i)(m, dN)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		z = e
		o = d
		goto a
	}
	if bw == 0 {
		aq = bw
		goto f
	}
	*I(p.Add(a, v(u(c))+20)) = 1465894
	*I(p.Add(a, v(u(c))+16)) = 511
	dO = l0 + 1272
	gq = Fn9423(m, dO, 512, 172435, c+16)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+1788)) = 1105
	*I(p.Add(a, v(u(l0))+1784)) = dO
	aq = bw
f:
	*I(p.Add(a, v(u(c))+48)) = 11010248
	gs = i(*S(p.Add(a, v(u(c))+151)))
	if -1 < gs {
		by = aq
		goto d
	}
	gt = *I(p.Add(a, v(u(c))+140))
	gu = *I(p.Add(a, v(u(c))+148))
	Fn9018(m, gt, gu&2147483647)
	a = m.M
	by = aq
d:
	gv = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < gv {
		goto C
	}
	gw = *I(p.Add(a, u(d)))
	gx = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, gw, gx&2147483647)
	a = m.M
C:
	gy = *I(p.Add(a, u(e)))
	gz = *I(p.Add(a, base.MemoryEA(m, v(u(gy)), 12, 4)))
	m.T0[gz].(func(*base.Module, i))(m, e)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto b
	}
	ac = by
c:
	m.G0 = c + 176
	return ac
e:
	aq = 1
	goto f
g:
	gl = i(m.ExcTag)
	dS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	gm = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 4)))
	gn = *I(p.Add(a, base.MemoryEA(m, v(u(gm)), 12, 4)))
	m.T0[gn].(func(*base.Module, i))(m, bx)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto b
	}
	{
		m.ExcTag = u(gl)
		m.ExcVals[0] = v(dS)
		m.ExcPending = 1
	}
b:
	return 0
a:
	ge = i(m.ExcTag)
	dR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 11010248
	gf = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 151, 1))))
	if -1 < gf {
		goto D
	}
	gg = *I(p.Add(a, v(u(c))+140))
	gh = *I(p.Add(a, v(u(c))+148))
	Fn9018(m, gg, gh&2147483647)
	a = m.M
D:
	gi = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < gi {
		goto E
	}
	gj = *I(p.Add(a, u(o)))
	gk = *I(p.Add(a, v(u(o))+8))
	Fn9018(m, gj, gk&2147483647)
	a = m.M
E:
	{
		m.ExcTag = u(ge)
		m.ExcVals[0] = v(dR)
		m.ExcPending = 1
	}
	bx = z
	goto g
l:
	bI = l0 + 32
	bJ = 0
	bK = i(*B(p.Add(a, v(u(l0))+32)))
	if bK == bJ {
		ax = bJ
		goto F
	}
	bL = 0
	bM = bK
	ae = l0 + 33
G:
	if bM&255 == 47 {
		goto H
	}
	aw = bL
I:
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 1))))
	if bN != 0 {
		bL = aw
		bM = bN
		ae = ae + 1
		goto G
	}
	ax = aw
F:
	if ax != 0 {
		goto J
	}
	bO = 0
K:
	bP = bI + bO
	O = Fn9478(m, bP)
	a = m.M
	ed = *I(p.Add(a, v(u(l0))+584))
	if ed == 1 {
		goto L
	}
	bQ = 0
M:
	bR = O + bQ
	ay = bR + 19
	ee = Fn45270(m, l0, ay)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto b
	}
	if ee != 0 {
		ac = 1
		goto c
	}
	az = *I(p.Add(a, v(u(l0))+4))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 4, 4)))
	*I(p.Add(a, v(u(az))+4)) = bS + ay
	eg = *I(p.Add(a, u(az)))
	f = bS + eg
	eh = 27
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 1))) = b(eh)
	aA = 0
	*I(p.Add(a, u(f))) = aA
	ei = *I(p.Add(a, base.MemoryEA(m, 0, 17711180, 4)))
	*H(p.Add(a, base.MemoryEA(m, v(u(f)), 17, 2))) = h(aA)
	*U(p.Add(a, v(u(f))+13)) = u(ar)
	*I(p.Add(a, v(u(f))+9)) = ay
	*I(p.Add(a, v(u(f))+5)) = ei
	if O == aA {
		goto h
	}
	if O == 0 {
		goto h
	}
	base.MemoryCopy(m, f+19, bP, O)
h:
	bT = 1
	ej = *I(p.Add(a, v(u(l0))+584))
	if ej != bT {
		goto N
	}
	P = bR + 15
	if f != 0 {
		goto O
	}
	cO = 0
P:
	*I(p.Add(a, base.MemoryEA(m, v(u(P+f)), 0, 4))) = cO
N:
	e3 = Fn45271(m, l0)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto b
	}
	if e3 != 0 {
		ac = bT
		goto c
	}
	e5 = *I(p.Add(a, u(l0)))
	cP = Fn24176(m, e5)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto i
	}
	e7 = *I(p.Add(a, base.MemoryEA(m, v(u(cP)), 0, 4)))
	e8 = *I(p.Add(a, base.MemoryEA(m, v(u(e7)), 148, 4)))
	a2 = m.T0[e8].(func(*base.Module, i) i)(m, cP)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto i
	}
	if a2 == 0 {
		ac = a2
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 1465894
	*I(p.Add(a, u(c))) = 511
	a3 = l0 + 1272
	fa = Fn9423(m, a3, 512, 172435, c)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		z = O
		o = a3
		goto a
	}
	*I(p.Add(a, v(u(l0))+1788)) = 1105
	*I(p.Add(a, v(u(l0))+1784)) = a3
	ac = a2
	goto c
o:
	at = ad + -1
	goto p
q:
	bE = au - bz + 1
	goto r
s:
	bx = e
	goto g
t:
	av = 4
	goto u
v:
	d4 = *I(p.Add(a, u(d)))
	d5 = *I(p.Add(a, v(u(d))+4))
	Fn7948(m, c+32, d4, d5)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		z = e
		o = d
		goto a
	}
	goto w
x:
	d9 = i(m.ExcTag)
	dQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ea = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < ea {
		goto Q
	}
	eb = *I(p.Add(a, v(u(c))+32))
	ec = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, eb, ec&2147483647)
	a = m.M
Q:
	{
		m.ExcTag = u(d9)
		m.ExcVals[0] = v(dQ)
		m.ExcPending = 1
	}
	z = e
	o = d
	goto a
H:
	aw = ae + -1
	goto I
J:
	bO = ax - bI + 1
	goto K
L:
	bQ = 4
	goto M
O:
	aB = -1
	if u(P) < 23 {
		aU = f
		aj = P
		aV = aB
		goto R
	}
	if f&3 != 0 {
		goto S
	}
	Q = f
	af = aB
	ag = P
j:
	aJ = base.I32_div_u_s(ag, i(20))
	bV = aJ + -1
	if bV != 0 {
		goto T
	}
	ah = 0
	E = Q
	ce = af
	cf = ah
	cg = ah
	ch = ah
	ci = ah
U:
	eB = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	aP = eB ^ ce
	cj = 4
V:
	eC = *I(p.Add(a, base.MemoryEA(m, v(u(aP&255<<2)), 14736624, 4)))
	ck = eC ^ i(u(aP)>>8)
	cl = cj + -1
	if cl != 0 {
		aP = ck
		cj = cl
		goto V
	}
	eD = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	aQ = cg ^ eD ^ ck
	cm = 4
W:
	eE = *I(p.Add(a, base.MemoryEA(m, v(u(aQ&255<<2)), 14736624, 4)))
	cn = eE ^ i(u(aQ)>>8)
	co = cm + -1
	if co != 0 {
		aQ = cn
		cm = co
		goto W
	}
	eF = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	aR = cf ^ eF ^ cn
	cp = 4
X:
	eG = *I(p.Add(a, base.MemoryEA(m, v(u(aR&255<<2)), 14736624, 4)))
	cq = eG ^ i(u(aR)>>8)
	cr = cp + -1
	if cr != 0 {
		aR = cq
		cp = cr
		goto X
	}
	eH = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	aS = ch ^ eH ^ cq
	cs = 4
Y:
	eI = *I(p.Add(a, base.MemoryEA(m, v(u(aS&255<<2)), 14736624, 4)))
	ct = eI ^ i(u(aS)>>8)
	cu = cs + -1
	if cu != 0 {
		aS = ct
		cs = cu
		goto Y
	}
	eJ = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 4)))
	cv = 4
	aT = ci ^ eJ ^ ct
Z:
	eK = *I(p.Add(a, base.MemoryEA(m, v(u(aT&255<<2)), 14736624, 4)))
	cw = eK ^ i(u(aT)>>8)
	cx = cv + -1
	if cx != 0 {
		cv = cx
		aT = cw
		goto Z
	}
	aU = E + 20
	aj = aJ*-20 + ag
	aV = cw
R:
	if u(aj) < 8 {
		cJ = aU
		aY = aj
		aZ = aV
		goto aa
	}
	l = aU
	cy = aj
	aW = aV
ab:
	eL = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	x = 255
	q = 2
	eM = *I(p.Add(a, base.MemoryEA(m, v(u((eL^aW)&x<<(uint(q)%32))), 14736624, 4)))
	r = 8
	cz = eM ^ i(u(aW)>>(uint(r)%32))
	eN = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+1)), 0, 1))))
	eO = *I(p.Add(a, base.MemoryEA(m, v(u((eN^cz)&x<<(uint(q)%32))), 14736624, 4)))
	cA = i(u(cz)>>(uint(r)%32)) ^ eO
	eP = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+q)), 0, 1))))
	eQ = *I(p.Add(a, base.MemoryEA(m, v(u((eP^cA)&x<<(uint(q)%32))), 14736624, 4)))
	cB = i(u(cA)>>(uint(r)%32)) ^ eQ
	eR = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+3)), 0, 1))))
	eS = *I(p.Add(a, base.MemoryEA(m, v(u((eR^cB)&x<<(uint(q)%32))), 14736624, 4)))
	cC = i(u(cB)>>(uint(r)%32)) ^ eS
	eT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+4)), 0, 1))))
	eU = *I(p.Add(a, base.MemoryEA(m, v(u((eT^cC)&x<<(uint(q)%32))), 14736624, 4)))
	cD = i(u(cC)>>(uint(r)%32)) ^ eU
	eV = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+5)), 0, 1))))
	eW = *I(p.Add(a, base.MemoryEA(m, v(u((eV^cD)&x<<(uint(q)%32))), 14736624, 4)))
	cE = i(u(cD)>>(uint(r)%32)) ^ eW
	eX = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+6)), 0, 1))))
	eY = *I(p.Add(a, base.MemoryEA(m, v(u((eX^cE)&x<<(uint(q)%32))), 14736624, 4)))
	cF = i(u(cE)>>(uint(r)%32)) ^ eY
	cG = 7
	eZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+cG)), 0, 1))))
	e0 = *I(p.Add(a, base.MemoryEA(m, v(u((eZ^cF)&x<<(uint(q)%32))), 14736624, 4)))
	cH = i(u(cF)>>(uint(r)%32)) ^ e0
	cI = l + r
	aX = cy + -8
	if u(cG) < u(aX) {
		l = cI
		cy = aX
		aW = cH
		goto ab
	}
	cJ = cI
	aY = aX
	aZ = cH
aa:
	if aY == 0 {
		cN = aZ
		goto ac
	}
	a0 = cJ
	cK = aY
	a1 = aZ
ad:
	e1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 1))))
	e2 = *I(p.Add(a, base.MemoryEA(m, v(u((e1^a1)&255<<2)), 14736624, 4)))
	cL = e2 ^ i(u(a1)>>8)
	cM = cK + -1
	if cM != 0 {
		a0 = a0 + 1
		cK = cM
		a1 = cL
		goto ad
	}
	cN = cL
ac:
	cO = cN ^ -1
	goto P
S:
	aC = f + 1
	aD = f
	aE = P
	aF = aB
ae:
	ek = i(*B(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 1))))
	el = *I(p.Add(a, base.MemoryEA(m, v(u((ek^aF)&255<<2)), 14736624, 4)))
	aG = el ^ i(u(aF)>>8)
	bU = 1
	aH = aD + bU
	aI = aE + -1
	if aE == bU {
		Q = aH
		af = aG
		ag = aI
		goto j
	}
	if aC&3 != 0 {
		aC = aC + 1
		aD = aH
		aE = aI
		aF = aG
		goto ae
	}
	Q = aH
	af = aG
	ag = aI
	goto j
T:
	ai = 0
	bW = af
	bX = ai
	bY = bV
	bZ = ai
	b0 = ai
	b1 = ai
	A = Q
af:
	em = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 4)))
	b2 = em ^ b1
	R = 255
	T = 2
	en = *I(p.Add(a, base.MemoryEA(m, v(u(b2&R<<(uint(T)%32))), 14737648, 4)))
	eo = *I(p.Add(a, v(u(A))+12))
	b3 = eo ^ b0
	ep = *I(p.Add(a, base.MemoryEA(m, v(u(b3&R<<(uint(T)%32))), 14737648, 4)))
	eq = *I(p.Add(a, v(u(A))+8))
	b4 = eq ^ bX
	er = *I(p.Add(a, base.MemoryEA(m, v(u(b4&R<<(uint(T)%32))), 14737648, 4)))
	es = *I(p.Add(a, v(u(A))+4))
	b5 = es ^ bZ
	et = *I(p.Add(a, base.MemoryEA(m, v(u(b5&R<<(uint(T)%32))), 14737648, 4)))
	eu = *I(p.Add(a, u(A)))
	b6 = eu ^ bW
	ev = *I(p.Add(a, base.MemoryEA(m, v(u(b6&R<<(uint(T)%32))), 14737648, 4)))
	C = 0
	D = 8
	b7 = ev
	b8 = er
	b9 = et
	ca = ep
	cb = en
ag:
	V = 255
	W = 2
	ew = *I(p.Add(a, base.MemoryEA(m, v(u(C+i(u(b2)>>(uint(D)%32))&V<<(uint(W)%32)+i(k[22]))), 0, 4)))
	aK = ew ^ cb
	ex = *I(p.Add(a, base.MemoryEA(m, v(u(C+i(u(b3)>>(uint(D)%32))&V<<(uint(W)%32)+i(k[22]))), 0, 4)))
	aL = ex ^ ca
	ey = *I(p.Add(a, base.MemoryEA(m, v(u(C+i(u(b4)>>(uint(D)%32))&V<<(uint(W)%32)+i(k[22]))), 0, 4)))
	aM = ey ^ b8
	ez = *I(p.Add(a, base.MemoryEA(m, v(u(C+i(u(b5)>>(uint(D)%32))&V<<(uint(W)%32)+i(k[22]))), 0, 4)))
	aN = ez ^ b9
	eA = *I(p.Add(a, base.MemoryEA(m, v(u(C+i(u(b6)>>(uint(D)%32))&V<<(uint(W)%32)+i(k[22]))), 0, 4)))
	aO = eA ^ b7
	cc = C + 1024
	if cc != 3072 {
		C = cc
		D = D + 8
		b7 = aO
		b8 = aM
		b9 = aN
		ca = aL
		cb = aK
		goto ag
	}
	cd = bY + -1
	if cd != 0 {
		bW = aO
		bX = aM
		bY = cd
		bZ = aN
		b0 = aL
		b1 = aK
		A = A + 20
		goto af
	}
	E = Q + aJ*20 + -20
	ce = aO
	cf = aM
	cg = aN
	ch = aL
	ci = aK
	goto U
i:
	goto b
A:
	a5 = -1
	if u(ak) < 23 {
		bo = g
		ap = ak
		bp = a5
		goto ah
	}
	if g&3 != 0 {
		goto ai
	}
	X = g
	al = a5
	am = ak
k:
	bd = base.I32_div_u_s(am, i(20))
	cT = bd + -1
	if cT != 0 {
		goto aj
	}
	an = 0
	L = X
	dc = al
	dd = an
	de = an
	df = an
	dg = an
ak:
	fF = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	bj = fF ^ dc
	dh = 4
al:
	fG = *I(p.Add(a, base.MemoryEA(m, v(u(bj&255<<2)), 14736624, 4)))
	di = fG ^ i(u(bj)>>8)
	dj = dh + -1
	if dj != 0 {
		bj = di
		dh = dj
		goto al
	}
	fH = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	bk = de ^ fH ^ di
	dk = 4
am:
	fI = *I(p.Add(a, base.MemoryEA(m, v(u(bk&255<<2)), 14736624, 4)))
	dl = fI ^ i(u(bk)>>8)
	dm = dk + -1
	if dm != 0 {
		bk = dl
		dk = dm
		goto am
	}
	fJ = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	bl = dd ^ fJ ^ dl
	dn = 4
an:
	fK = *I(p.Add(a, base.MemoryEA(m, v(u(bl&255<<2)), 14736624, 4)))
	do = fK ^ i(u(bl)>>8)
	dp = dn + -1
	if dp != 0 {
		bl = do
		dn = dp
		goto an
	}
	fL = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 12, 4)))
	bm = df ^ fL ^ do
	dq = 4
ao:
	fM = *I(p.Add(a, base.MemoryEA(m, v(u(bm&255<<2)), 14736624, 4)))
	dr = fM ^ i(u(bm)>>8)
	ds = dq + -1
	if ds != 0 {
		bm = dr
		dq = ds
		goto ao
	}
	fN = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 16, 4)))
	dt = 4
	bn = dg ^ fN ^ dr
ap:
	fO = *I(p.Add(a, base.MemoryEA(m, v(u(bn&255<<2)), 14736624, 4)))
	du = fO ^ i(u(bn)>>8)
	dv = dt + -1
	if dv != 0 {
		dt = dv
		bn = du
		goto ap
	}
	bo = L + 20
	ap = bd*-20 + am
	bp = du
ah:
	if u(ap) < 8 {
		dH = bo
		bs = ap
		bt = bp
		goto aq
	}
	n = bo
	dw = ap
	bq = bp
ar:
	fP = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	y = 255
	s = 2
	fQ = *I(p.Add(a, base.MemoryEA(m, v(u((fP^bq)&y<<(uint(s)%32))), 14736624, 4)))
	t = 8
	dx = fQ ^ i(u(bq)>>(uint(t)%32))
	fR = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+1)), 0, 1))))
	fS = *I(p.Add(a, base.MemoryEA(m, v(u((fR^dx)&y<<(uint(s)%32))), 14736624, 4)))
	dy = i(u(dx)>>(uint(t)%32)) ^ fS
	fT = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+s)), 0, 1))))
	fU = *I(p.Add(a, base.MemoryEA(m, v(u((fT^dy)&y<<(uint(s)%32))), 14736624, 4)))
	dz = i(u(dy)>>(uint(t)%32)) ^ fU
	fV = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+3)), 0, 1))))
	fW = *I(p.Add(a, base.MemoryEA(m, v(u((fV^dz)&y<<(uint(s)%32))), 14736624, 4)))
	dA = i(u(dz)>>(uint(t)%32)) ^ fW
	fX = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+4)), 0, 1))))
	fY = *I(p.Add(a, base.MemoryEA(m, v(u((fX^dA)&y<<(uint(s)%32))), 14736624, 4)))
	dB = i(u(dA)>>(uint(t)%32)) ^ fY
	fZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+5)), 0, 1))))
	f0 = *I(p.Add(a, base.MemoryEA(m, v(u((fZ^dB)&y<<(uint(s)%32))), 14736624, 4)))
	dC = i(u(dB)>>(uint(t)%32)) ^ f0
	f1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+6)), 0, 1))))
	f2 = *I(p.Add(a, base.MemoryEA(m, v(u((f1^dC)&y<<(uint(s)%32))), 14736624, 4)))
	dD = i(u(dC)>>(uint(t)%32)) ^ f2
	dE = 7
	f3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+dE)), 0, 1))))
	f4 = *I(p.Add(a, base.MemoryEA(m, v(u((f3^dD)&y<<(uint(s)%32))), 14736624, 4)))
	dF = i(u(dD)>>(uint(t)%32)) ^ f4
	dG = n + t
	br = dw + -8
	if u(dE) < u(br) {
		n = dG
		dw = br
		bq = dF
		goto ar
	}
	dH = dG
	bs = br
	bt = dF
aq:
	if bs == 0 {
		dL = bt
		goto as
	}
	bu = dH
	dI = bs
	bv = bt
at:
	f5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 1))))
	f6 = *I(p.Add(a, base.MemoryEA(m, v(u((f5^bv)&255<<2)), 14736624, 4)))
	dJ = f6 ^ i(u(bv)>>8)
	dK = dI + -1
	if dK != 0 {
		bu = bu + 1
		dI = dK
		bv = dJ
		goto at
	}
	dL = dJ
as:
	dM = dL ^ -1
	goto B
ai:
	a6 = g + 1
	a7 = g
	a8 = ak
	a9 = a5
au:
	fo = i(*B(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 1))))
	fp = *I(p.Add(a, base.MemoryEA(m, v(u((fo^a9)&255<<2)), 14736624, 4)))
	ba = fp ^ i(u(a9)>>8)
	cS = 1
	bb = a7 + cS
	bc = a8 + -1
	if a8 == cS {
		X = bb
		al = ba
		am = bc
		goto k
	}
	if a6&3 != 0 {
		a6 = a6 + 1
		a7 = bb
		a8 = bc
		a9 = ba
		goto au
	}
	X = bb
	al = ba
	am = bc
	goto k
aj:
	ao = 0
	cU = al
	cV = ao
	cW = cT
	cX = ao
	cY = ao
	cZ = ao
	F = X
av:
	fq = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 4)))
	c0 = fq ^ cZ
	Y = 255
	Z = 2
	fr = *I(p.Add(a, base.MemoryEA(m, v(u(c0&Y<<(uint(Z)%32))), 14737648, 4)))
	fs = *I(p.Add(a, v(u(F))+12))
	c1 = fs ^ cY
	ft = *I(p.Add(a, base.MemoryEA(m, v(u(c1&Y<<(uint(Z)%32))), 14737648, 4)))
	fu = *I(p.Add(a, v(u(F))+8))
	c2 = fu ^ cV
	fv = *I(p.Add(a, base.MemoryEA(m, v(u(c2&Y<<(uint(Z)%32))), 14737648, 4)))
	fw = *I(p.Add(a, v(u(F))+4))
	c3 = fw ^ cX
	fx = *I(p.Add(a, base.MemoryEA(m, v(u(c3&Y<<(uint(Z)%32))), 14737648, 4)))
	fy = *I(p.Add(a, u(F)))
	c4 = fy ^ cU
	fz = *I(p.Add(a, base.MemoryEA(m, v(u(c4&Y<<(uint(Z)%32))), 14737648, 4)))
	G = 0
	K = 8
	c5 = fz
	c6 = fv
	c7 = fx
	c8 = ft
	c9 = fr
aw:
	aa = 255
	ab = 2
	fA = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(c0)>>(uint(K)%32))&aa<<(uint(ab)%32)+i(k[22]))), 0, 4)))
	be = fA ^ c9
	fB = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(c1)>>(uint(K)%32))&aa<<(uint(ab)%32)+i(k[22]))), 0, 4)))
	bf = fB ^ c8
	fC = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(c2)>>(uint(K)%32))&aa<<(uint(ab)%32)+i(k[22]))), 0, 4)))
	bg = fC ^ c6
	fD = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(c3)>>(uint(K)%32))&aa<<(uint(ab)%32)+i(k[22]))), 0, 4)))
	bh = fD ^ c7
	fE = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(c4)>>(uint(K)%32))&aa<<(uint(ab)%32)+i(k[22]))), 0, 4)))
	bi = fE ^ c5
	da = G + 1024
	if da != 3072 {
		G = da
		K = K + 8
		c5 = bi
		c6 = bg
		c7 = bh
		c8 = bf
		c9 = be
		goto aw
	}
	db = cW + -1
	if db != 0 {
		cU = bi
		cV = bg
		cW = db
		cX = bh
		cY = bf
		cZ = be
		F = F + 20
		goto av
	}
	L = X + bd*20 + -20
	dc = bi
	dd = bg
	de = bh
	df = bf
	dg = be
	goto ak
}
func Fn45767(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, aJ, c, aK, aL, aM, s, aN, aO, aP, aQ, aR, aS, aT, ag, ah i
	var ai, aU, aV, aj, aW, d, aX, aY, y, ak, aZ, z, al, l, am, A i
	var a0, a1, a2, an, o, a3, C, D, a4, a5, E, ao, t, ap, F, aq i
	var G, a6, H, K, a7, L, N, a8, a9, ba, bb, bc, e, bd, be, O i
	var ar, bf, P, as, n, at, Q, bg, bh, bi, au, q, bj, R, S, bk i
	var bl, T, av, w, aw, U, ax, W, bm, X, Y, bn, Z, aa, bo, bp i
	var bq, br, bs, bt, bu, bv, bw, bx, ay, az, by, bz, bA, bB, bC, bD i
	var aA, bE, bF, bG, bH, bI, aB, bJ, aC, aD, bK, bL, aE, bM, f i
	var r, g, h, ab, aF, aG, bN, bO, bP, bQ, bR, x, ac, aH, aI, ad j
	var ae, bS, bT j
	_, _, _, _, _, _ = a8, bb, bo, br, bt, bv
	af = 0
	aJ = m.G0
	c = aJ - 48
	m.G0 = c
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1492, 4)))
	aL = Fn45826(m, aK, l1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != 0 {
		f = af
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8560, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	aO = *I(p.Add(a, v(u(s))+4))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 328, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 20, 4)))
	aS = m.T0[aR].(func(*base.Module, i) i)(m, l2)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	ag = aS + -33
	if 9 < u(ag) {
		goto g
	}
	if i(1)<<(uint(ag)%32)&515 == 0 {
		goto g
	}
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l2+-112)), 0, 8)))
	*J(p.Add(a, v(u(l0))+40)) = g
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l2+-120)), 0, 8)))
	*J(p.Add(a, v(u(l0))+32)) = h
	if aO < 0 {
		goto r
	}
	ah = s + 8
s:
	ai = ah + aP*136
	*J(p.Add(a, base.MemoryEA(m, v(u(ai)), 120, 8))) = g
	*J(p.Add(a, v(u(ai))+112)) = h
	aU = i(*B(p.Add(a, v(u(l0))+8)))
	if aU == 0 {
		goto t
	}
	aj = l0 + 8
	aF = g
	aG = h
u:
	aW = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 1))) = b(aW)
	x = aF
	ac = aG
h:
	bx = i(*B(p.Add(a, v(u(l0))+9)))
	if bx != 0 {
		goto c
	}
	if x == 0 {
		goto c
	}
	aH = 0
	ay = base.B2i32(ac == aH) | base.B2i32(r == aH) | base.B2i32(r+1 < x)
	*B(p.Add(a, v(u(l0))+10)) = b(ay)
	if ay != 0 {
		goto i
	}
	aI = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(16), 8)))))
	ad = *J(p.Add(a, v(u(l0))+32))
	if ad == 0 {
		goto d
	}
	if aI == 0 {
		goto v
	}
	if ad <= aI {
		goto d
	}
v:
	az = *I(p.Add(a, v(u(l1))+v(k[23])))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 328, 4)))
	bz = *I(p.Add(a, v(u(az))+152))
	if by == bz {
		goto d
	}
	bA = Fn45766(m, l0, l1, ad)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA == 0 {
		goto d
	}
	bC = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 14168, 1))) = b(bC)
	f = -1
b:
	m.G0 = c + 48
	return f
a:
	return 0
w:
	aB = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12972, 4))) = aB
	ae = 0
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(16), 8))), v(ae))
	bJ = *I(p.Add(a, v(u(l1))+v(k[23])))
	*J(p.Add(a, base.MemoryEA(m, v(u(bJ)), 288, 8))) = ae
	aC = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = aC
	*I(p.Add(a, v(u(l0))+12)) = aB
	*B(p.Add(a, v(u(l0))+9)) = b(aC)
	bS = *J(p.Add(a, v(u(l0))+40))
	bT = *J(p.Add(a, v(u(l0))+32))
	if bS|bT != ae {
		f = aA
		goto b
	}
	aD = 0
	bK = *I(p.Add(a, v(u(l1))+v(k[24])))
	bL = *I(p.Add(a, v(u(l1))+v(k[25])))
	if bL < aD {
		goto x
	}
	aE = l1 + 8272
y:
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	*I(p.Add(a, v(u(l1))+v(k[26]))) = bM
	f = aD
	goto b
d:
	bI = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = bI + 1
	f = af
	goto b
i:
	aA = 0
	bE = *I(p.Add(a, u(l0)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 16, 4)))
	bG = m.T0[bF].(func(*base.Module, i, i, i) i)(m, l0, l1, aA)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG != -1 {
		goto w
	}
	f = 1756
	goto b
c:
	bD = 1
	*B(p.Add(a, v(u(l0))+10)) = b(bD)
	goto i
t:
	if g != 0 {
		goto z
	}
	if base.B2i32(h == 0) == 0 {
		goto j
	}
	goto c
g:
	ab = 0
	*J(p.Add(a, v(u(l0))+32)) = ab
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8))) = ab
	aV = i(*B(p.Add(a, v(u(l0))+8)))
	if aV != 1 {
		goto c
	}
	aj = l0 + 8
	aF = ab
	aG = 0
	goto u
r:
	ah = aN
	goto s
A:
	bv = Fn9629(m, d)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	f = 1755
	goto b
k:
	if r == 0 {
		x = g
		ac = h
		goto h
	}
	if r < g {
		x = g
		ac = h
		goto h
	}
	e = Fn9626(m, c+32)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	O = 0
	ar = Fn64572(m, be, 65536, O, O)
	a = m.M
	if ar == O {
		goto B
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8))) = 1
B:
	bf = *I(p.Add(a, u(e)))
	P = 0
	as = Fn64572(m, bf, 2, P, P)
	a = m.M
	if as == P {
		goto C
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 8))) = 10411
C:
	n = 19
D:
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[27]))), 0, 1))))
	if at == 47 {
		goto l
	}
	if at == 92 {
		goto l
	}
	n = n + -1
	goto D
j:
	d = Fn9626(m, c+32)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	y = 0
	ak = Fn64572(m, aY, 65536, y, y)
	a = m.M
	if ak == y {
		goto E
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8))) = 1
E:
	aZ = *I(p.Add(a, u(d)))
	z = 0
	al = Fn64572(m, aZ, 2, z, z)
	a = m.M
	if al == z {
		goto F
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8))) = 10410
F:
	l = 19
G:
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[27]))), 0, 1))))
	if am == 47 {
		goto m
	}
	if am == 92 {
		goto m
	}
	l = l + -1
	goto G
z:
	if h == 0 {
		goto k
	}
	if h < g {
		goto k
	}
	goto j
m:
	A = 0
	if l != 0 {
		o = A
		goto e
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[28]))), 0, 1))))
	if a0 != 112 {
		o = A
		goto e
	}
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[29]))), 0, 1))))
	if a1 != 108 {
		o = A
		goto e
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[30]))), 0, 1))))
	if a2 == 95 {
		goto H
	}
	an = 0
I:
	o = an
e:
	if o == 0 {
		goto n
	}
	a3 = *I(p.Add(a, u(d)))
	C = 0
	D = Fn64572(m, a3, 512, C, C)
	a = m.M
	if D == C {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = o
	a4 = Fn9478(m, o)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4))) = a4
n:
	a5 = *I(p.Add(a, u(d)))
	E = 0
	ao = Fn64572(m, a5, 128, E, E)
	a = m.M
	if ao == E {
		goto J
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8))) = 624
J:
	t = 35
K:
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+i(k[31]))), 0, 1))))
	if ap == 47 {
		goto o
	}
	if ap == 92 {
		goto o
	}
	F = -1
	aq = t + F
	if aq != F {
		t = aq
		goto K
	}
	G = F
L:
	a6 = *I(p.Add(a, u(d)))
	H = 0
	K = Fn64572(m, a6, 64, H, H)
	a = m.M
	if K == H {
		goto M
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = 34 - G
	*I(p.Add(a, u(K))) = G + 516155
M:
	a7 = *I(p.Add(a, u(d)))
	L = 0
	N = Fn64572(m, a7, 256, L, L)
	a = m.M
	if N == L {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4))) = 19
	*I(p.Add(a, u(N))) = 77706
N:
	bN = *J(p.Add(a, v(u(l0))+40))
	bO = *J(p.Add(a, v(u(l0))+32))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = bO
	*J(p.Add(a, u(c))) = bN
	a8 = Fn9627(m, d, 10410, c)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto O
	}
	goto A
H:
	an = 305676
	goto I
O:
	ba = i(m.ExcTag)
	bP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bb = Fn9629(m, d)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	{
		m.ExcTag = u(ba)
		m.ExcVals[0] = v(bP)
		m.ExcPending = 1
	}
	goto a
o:
	G = t
	goto L
l:
	Q = 0
	if n != 0 {
		q = Q
		goto f
	}
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[28]))), 0, 1))))
	if bg != 112 {
		q = Q
		goto f
	}
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[29]))), 0, 1))))
	if bh != 108 {
		q = Q
		goto f
	}
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[30]))), 0, 1))))
	if bi == 95 {
		goto P
	}
	au = 0
Q:
	q = au
f:
	if q == 0 {
		goto p
	}
	bj = *I(p.Add(a, u(e)))
	R = 0
	S = Fn64572(m, bj, 512, R, R)
	a = m.M
	if S == R {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4))) = q
	bk = Fn9478(m, q)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4))) = bk
p:
	bl = *I(p.Add(a, u(e)))
	T = 0
	av = Fn64572(m, bl, 128, T, T)
	a = m.M
	if av == T {
		goto R
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 8))) = 631
R:
	w = 35
S:
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+i(k[31]))), 0, 1))))
	if aw == 47 {
		goto q
	}
	if aw == 92 {
		goto q
	}
	U = -1
	ax = w + U
	if ax != U {
		w = ax
		goto S
	}
	W = U
T:
	bm = *I(p.Add(a, u(e)))
	X = 0
	Y = Fn64572(m, bm, 64, X, X)
	a = m.M
	if Y == X {
		goto U
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4))) = 34 - W
	*I(p.Add(a, u(Y))) = W + 516155
U:
	bn = *I(p.Add(a, u(e)))
	Z = 0
	aa = Fn64572(m, bn, 256, Z, Z)
	a = m.M
	if aa == Z {
		goto V
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4))) = 19
	*I(p.Add(a, u(aa))) = 77706
V:
	bQ = *J(p.Add(a, v(u(l0))+40))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = r
	*J(p.Add(a, v(u(c))+16)) = bQ
	bo = Fn9627(m, e, 10411, c+16)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto W
	}
	bt = Fn9629(m, e)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	f = 1755
	goto b
P:
	au = 305676
	goto Q
W:
	bq = i(m.ExcTag)
	bR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	br = Fn9629(m, e)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	{
		m.ExcTag = u(bq)
		m.ExcVals[0] = v(bR)
		m.ExcPending = 1
	}
	goto a
q:
	W = w
	goto T
x:
	aE = bK
	goto y
}
func Fn45844(m *base.Module, l0 int32) int32 {
	var E u
	a := m.M
	var bt, c, d, ae, af, bu, n, bv, bw, r, bx, ag, by, bz, bA, bB i
	var bC, ah, s, bD, bE, f, ai, aj, F, ak, al, bF, bG, G, am, an i
	var t, bH, bI, bJ, bK, bL, K, bM, bN, bO, bP, bQ, ao, bR, bS, bT i
	var bU, bV, bW, bX, L, N, w, ap, O, bY, aq, bZ, ar, as, b0, b1 i
	var b2, at, b3, b4, b5, g, b6, au, b7, b8, av, b9, ca, cb, aw, P i
	var cc, cd, ce, ax, ay, Q, cf, x, az, cg, aA, aB, R, ch, y, aC i
	var ci, aD, aE, S, cj, z, aF, ck, cl, cm, cn, co, cp, cq, cr, T i
	var l, cs, o, aG, ct, cu, aH, cv, cw, A, aI, aJ, cx, cy, aK, aL i
	var cz, aM, cA, cB, aN, V, cC, cD, cE, cF, aO, aP, aQ, cG, cH, aR i
	var aS, cI, aT, cJ, cK, aU, cL, W, cM, aV, cN, cO, cP, cQ, cR, cS i
	var q, cT, cU, cV, cW, aW, cX, cY, aX, X, cZ, C, aY, c0, c1, c2 i
	var c3, aZ, Y, c4, c5, c6, a0, a1, c7, c8, c9, da, a2, a3, db, dc i
	var dd, a4, Z, de, df, dg, dh, di, dj, dk, aa, D, e i
	var dl, a5, a6, a7, a8, a9, dm, dn, do, dp, ab, ba, bb, bc, bd, be j
	var dq, dr, ds, dt, ac, bf, bg, bh, bi, bj, du, dv, dw, dx, ad, bk j
	var bl, bm, bn, dy, bo, bp, dz, bq, br, bs, dA j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bz, bA, bD, b8, ca, cd, ce, co, cw, cz, cI, cL, cO, cP, cQ, cY
	_, _, _ = c2, c5, c6
	bt = m.G0
	c = bt - 576
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 14904, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, 0, 17901396, 4)))
	af = Fn9012(m, 9272)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	n = Fn24075(m, af, 1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 556, 4))) = n
	r = l0 + 1224
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if bx&15 != 0 {
		goto j
	}
	ag = 0
	by = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, r, i(4), 4))), base.Ui32(ag), base.Ui32(i(10))))
	if by == ag {
		goto k
	}
j:
	bz = Fn9547(m, r, 0)
	a = m.M
k:
	*I(p.Add(a, v(u(l0))+1492)) = n
	bA = Fn9550(m, r)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 3380, 4))) = c + 556
	bB = m.G1
	bC = *I(p.Add(a, v(u(l0))+1492))
	ah = bB + 544
	s = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, bC, i(6932), 4))), u(s))
	if s == 0 {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 3756, 4))) = n
	*I(p.Add(a, v(u(s))+3752)) = n
l:
	bD = Fn45814(m, n, 2)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(c))+556))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 1620, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 4))) = aj
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 16, 4))) = aj
	*I(p.Add(a, v(u(f))+1184)) = l0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 5844, 4)))
	ak = *I(p.Add(a, v(u(f))+1628))
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 232, 4))) = ak
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 236, 4))) = ak
	al = d + 1516
	bF = Fn9471(m, al, 230721)
	a = m.M
	if bF != 0 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 6884, 4))) = 2
	G = 1
b:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1712, 4)))
	*I(p.Add(a, v(u(l0))+1712)) = am
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 176, 1))))
	*B(p.Add(a, v(u(l0))+v(k[32]))) = b(an)
	if an != 1 {
		goto n
	}
	t = Fn9012(m, 136)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	a5 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 8))) = a5
	*I(p.Add(a, v(u(l0))+v(k[33]))) = t
	bI = *I(p.Add(a, base.MemoryEA(m, 0, 18380740, 4)))
	*I(p.Add(a, u(t))) = bI
	*J(p.Add(a, base.MemoryEA(m, v(u(t+12)), 0, 8))) = a5
n:
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 14220, 4)))
	*I(p.Add(a, v(u(f))+v(k[34]))) = bJ
	bK = i(*B(p.Add(a, v(u(d))+v(k[35]))))
	*B(p.Add(a, v(u(f))+1952)) = b(bK)
	bL = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 14224, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(F)), 364, 2))) = h(bL)
	K = *I(p.Add(a, v(u(d))+v(k[36])))
	if K == 1 {
		goto o
	}
	*B(p.Add(a, v(u(f))+1932)) = b(base.B2i32(K == 2))
o:
	bM = 0
	*B(p.Add(a, v(u(f))+1933)) = b(bM)
	*I(p.Add(a, v(u(l0))+v(k[36]))) = K
	if G != 0 {
		goto c
	}
	bN = *I(p.Add(a, v(u(d))+v(k[36])))
	if bN != 4 {
		goto c
	}
	bO = 1
	*B(p.Add(a, v(u(f))+1933)) = b(bO)
c:
	bP = 0
	*B(p.Add(a, v(u(f))+2016)) = b(bP)
	Fn20544(m, ae, f)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	ao = *I(p.Add(a, v(u(l0))+1508))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 112, 4)))
	bT = m.T0[bS].(func(*base.Module, i) i)(m, ao)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT == 0 {
		goto p
	}
	bV = *I(p.Add(a, v(u(c))+556))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 1756, 4)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 52, 4)))
	L = 13117
	N = 0
	w = -40
q:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(k[19]))), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(k[20]))), 0, 4)))
	if L < O {
		goto d
	}
	if ap+O <= L {
		goto d
	}
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(bX)), 4, 4)))
	aq = 2
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(bY+(L-O)<<(uint(aq)%32)+N<<(uint(aq)%32))), 0, 4)))
	as = bZ
r:
	b0 = *I(p.Add(a, u(d)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 0, 4)))
	*I(p.Add(a, u(c))) = 1237022
	m.T0[b1].(func(*base.Module, i, i, i, i, i))(m, d, 1, 13117, as, c)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
s:
	a0 = *I(p.Add(a, v(u(c))+556))
	if a0 == 0 {
		goto e
	}
	a1 = Fn24124(m, a0)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 12, 4)))
	Fn28731(m, c8+5216)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	da = *I(p.Add(a, v(u(a1))+12))
	a2 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(da)), 5216, 4))) = a2
	a3 = *I(p.Add(a, v(u(c))+556))
	*I(p.Add(a, base.MemoryEA(m, v(u(a3)), 6224, 4))) = a2
	Fn24123(m, a3)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = *I(p.Add(a, v(u(c))+556))
	Fn20548(m, ae, dc)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	a4 = *I(p.Add(a, u(ah)))
	if a4 == 0 {
		goto t
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(a4)), 3752, 8))) = 0
t:
	Z = *I(p.Add(a, v(u(c))+556))
	if Z == 0 {
		goto e
	}
	de = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	df = *I(p.Add(a, base.MemoryEA(m, v(u(de)), 4, 4)))
	m.T0[df].(func(*base.Module, i))(m, Z)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
e:
	dh = *I(p.Add(a, k[37]))
	di = *I(p.Add(a, base.MemoryEA(m, v(u(dh)), 92, 4)))
	m.T0[di].(func(*base.Module))(m)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	Fn52239(m, 0)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bw = i(m.ExcTag)
	dl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, af, 9272)
	a = m.M
	{
		m.ExcTag = u(bw)
		m.ExcVals[0] = v(dl)
		m.ExcPending = 1
	}
a:
	return 0
m:
	bG = Fn9471(m, al, 20821)
	a = m.M
	if bG == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(f)), 6884, 4))) = 3
		G = 1
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 6884, 4))) = 1
	G = 0
	goto b
p:
	at = *I(p.Add(a, v(u(d))+v(k[38])))
	if at == 0 {
		goto u
	}
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 36, 4)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 14932, 4)))
	b5 = *I(p.Add(a, v(u(l0))+1492))
	*I(p.Add(a, base.MemoryEA(m, v(u(b3+b4*56)), 4, 4))) = b5 + 776
u:
	aa = l0 + i(k[39])
	g = l0 + 14824
	b6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))))
	if b6&15 != 0 {
		goto v
	}
	au = 0
	b7 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(au), base.Ui32(i(10))))
	if b7 == au {
		goto w
	}
v:
	b8 = Fn9547(m, g, 0)
	a = m.M
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16080, 4))) = 1
	D = l0 + i(k[40])
	av = l0 + 14852
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if b9 != 0 {
		goto x
	}
	ca = Fn9521(m, av, 1)
	a = m.M
y:
	ce = Fn9550(m, g)
	a = m.M
	a6 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[41]))), 0, 8))) = a6
	*J(p.Add(a, v(u(l0))+v(k[42]))) = a6
	ax = 0
	ay = 16
	Q = c + ay
	cf = m.G0
	x = cf - ay
	m.G0 = x
	az = Fn9115(m, ax, 1, x+8)
	a = m.M
	if az == ax {
		goto z
	}
	cg = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(cg+28)), 0, 4))) = az
A:
	m.G0 = x + 16
	dn = j(*I(p.Add(a, v(u(c))+24)))
	do = base.I64_div_u_s(dn, j(100))
	dp = *J(p.Add(a, v(u(c))+16))
	ab = 10000000
	ba = do + dp*ab
	bb = base.I64_div_u_s(ba, ab)
	*J(p.Add(a, v(u(l0))+v(k[43]))) = bb
	*I(p.Add(a, v(u(l0))+v(k[44]))) = base.I32_wrap_i64(ba-bb*ab) * 100
	aA = 0
	aB = 16
	R = c + aB
	ch = m.G0
	y = ch - aB
	m.G0 = y
	aC = Fn9115(m, aA, 1, y+8)
	a = m.M
	if aC == aA {
		goto B
	}
	ci = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(ci+28)), 0, 4))) = aC
C:
	m.G0 = y + 16
	dr = j(*I(p.Add(a, v(u(c))+24)))
	ds = base.I64_div_u_s(dr, j(100))
	dt = *J(p.Add(a, v(u(c))+16))
	ac = 10000000
	bf = ds + dt*ac
	bg = base.I64_div_u_s(bf, ac)
	*J(p.Add(a, v(u(l0))+v(k[45]))) = bg
	*I(p.Add(a, v(u(l0))+v(k[46]))) = base.I32_wrap_i64(bf-bg*ac) * 100
	aD = 0
	aE = 16
	S = c + aE
	cj = m.G0
	z = cj - aE
	m.G0 = z
	aF = Fn9115(m, aD, 1, z+8)
	a = m.M
	if aF == aD {
		goto D
	}
	ck = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(ck+28)), 0, 4))) = aF
E:
	m.G0 = z + 16
	dv = j(*I(p.Add(a, v(u(c))+24)))
	dw = base.I64_div_u_s(dv, j(100))
	dx = *J(p.Add(a, v(u(c))+16))
	ad = 10000000
	bk = dw + dx*ad
	bl = base.I64_div_u_s(bk, ad)
	*J(p.Add(a, v(u(l0))+v(k[47]))) = bl
	*I(p.Add(a, v(u(l0))+v(k[48]))) = base.I32_wrap_i64(bk-bl*ad) * 100
	cl = Fn45679(m, d)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if cl != 0 {
		goto f
	}
	cn = *I(p.Add(a, v(u(l0))+1492))
	co = Fn45680(m, d, cn)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
f:
	cq = Fn45743(m, l0, d)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if cq == 0 {
		goto f
	}
	T = *I(p.Add(a, v(u(c))+556))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8964, 4)))
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 72, 4)))
	if cs != 3 {
		goto F
	}
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 600, 4))) = o
	*I(p.Add(a, v(u(l))+588)) = o
	*B(p.Add(a, v(u(l))+76)) = b(o)
	*H(p.Add(a, v(u(l))+68)) = h(o)
	bm = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 608, 8))) = bm
	*I(p.Add(a, v(u(l))+72)) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l+616)), 0, 8))) = bm
	*I(p.Add(a, base.MemoryEA(m, v(u(l+624)), 0, 4))) = o
F:
	aG = 0
	*B(p.Add(a, v(u(T))+v(k[49]))) = b(aG)
	Fn45648(m, l0, T, 1)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = i(*B(p.Add(a, u(aa))))
	if cu&15 != 0 {
		goto G
	}
	aH = 0
	cv = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(aH), base.Ui32(i(10))))
	if cv == aH {
		goto H
	}
G:
	cw = Fn9547(m, g, 0)
	a = m.M
H:
	e = l0 + i(k[50])
	A = l0 + 14248
	aI = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, A, i(556), 4)))))
	if aI == 0 {
		goto g
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 552, 4)))
	*I(p.Add(a, v(u(e))+552)) = aJ + 1
	cx = *I(p.Add(a, v(u(e))+8))
	cy = *I(p.Add(a, v(u(e))+4))
	if cy < 0 {
		goto I
	}
	aK = l0 + 14256
J:
	aL = 536
	base.MemoryCopy(m, c+16, aK+aJ*aL, aL)
	cz = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, A, i(556), 4))), base.Ui32(i(1))))
	aM = *I(p.Add(a, v(u(e))+552))
	cA = *I(p.Add(a, v(u(e))+544))
	if aM != cA {
		goto g
	}
	*I(p.Add(a, v(u(e))+552)) = 0
	cB = *I(p.Add(a, v(u(e))+548))
	*I(p.Add(a, v(u(e))+548)) = cB - aM
g:
	if base.B2i32(aI != 0) == 0 {
		aU = aG
		bp = 0
		goto K
	}
	aN = 0
	bn = 0
L:
	V = *I(p.Add(a, v(u(c))+16))
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 40, 4)))
	dy = j(*U(p.Add(a, base.MemoryEA(m, v(u(cC)), 24, 4))))
	cD = *I(p.Add(a, u(V)))
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(cD)), 40, 4)))
	m.T0[cE].(func(*base.Module, i))(m, V)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	aO = aN + 1
	bo = bn + dy
	aP = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, A, i(556), 4)))))
	if aP == 0 {
		goto h
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 552, 4)))
	*I(p.Add(a, v(u(e))+552)) = aQ + 1
	cG = *I(p.Add(a, v(u(e))+8))
	cH = *I(p.Add(a, v(u(e))+4))
	if cH < 0 {
		goto M
	}
	aR = l0 + 14256
N:
	aS = 536
	base.MemoryCopy(m, c+16, aR+aQ*aS, aS)
	cI = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, A, i(556), 4))), base.Ui32(i(1))))
	aT = *I(p.Add(a, v(u(e))+552))
	cJ = *I(p.Add(a, v(u(e))+544))
	if aT != cJ {
		goto h
	}
	*I(p.Add(a, v(u(e))+552)) = 0
	cK = *I(p.Add(a, v(u(e))+548))
	*I(p.Add(a, v(u(e))+548)) = cK - aT
h:
	if aP != 0 {
		aN = aO
		bn = bo
		goto L
	}
	aU = aO
	bp = bo
K:
	cL = Fn9550(m, g)
	a = m.M
	W = d + 8420
	cM = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[51]))), 0, 1))))
	if cM&15 != 0 {
		goto O
	}
	aV = 0
	cN = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, W, i(4), 4))), base.Ui32(aV), base.Ui32(i(10))))
	if cN == aV {
		goto P
	}
O:
	cO = Fn9547(m, W, 0)
	a = m.M
P:
	cP = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, d, i(8416), 4))), base.Ui32(aU)))
	dz = *J(p.Add(a, v(u(d))+v(k[52])))
	*J(p.Add(a, v(u(d))+v(k[52]))) = dz - bp
	cQ = Fn9550(m, W)
	a = m.M
	cR = *I(p.Add(a, v(u(c))+556))
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(cR)), 1184, 4)))
	if cS == 0 {
		goto Q
	}
	q = *I(p.Add(a, v(u(l0))+v(k[33])))
	if q == 0 {
		goto R
	}
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if -1 < cT {
		goto S
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4))) = 0
	cU = *I(p.Add(a, v(u(q))+8))
	Fn9058(m, cU)
	a = m.M
S:
	Fn9018(m, q, 136)
	a = m.M
R:
	cV = *I(p.Add(a, v(u(c))+556))
	*I(p.Add(a, base.MemoryEA(m, v(u(cV)), 1184, 4))) = 0
Q:
	cW = i(*B(p.Add(a, u(aa))))
	if cW&15 != 0 {
		goto T
	}
	aW = 0
	cX = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(aW), base.Ui32(i(10))))
	if cX == aW {
		goto U
	}
T:
	cY = Fn9547(m, g, 0)
	a = m.M
U:
	aX = 0
	X = c + 560
	cZ = m.G0
	C = cZ - 16
	m.G0 = C
	aY = Fn9115(m, aX, 1, C+8)
	a = m.M
	if aY == aX {
		goto V
	}
	c0 = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(c0+28)), 0, 4))) = aY
W:
	m.G0 = C + 16
	*I(p.Add(a, v(u(l0))+v(k[53]))) = 0
	c1 = *I(p.Add(a, u(D)))
	if c1 != 0 {
		goto X
	}
	c2 = Fn9521(m, av, 1)
	a = m.M
Y:
	c6 = Fn9550(m, g)
	a = m.M
	goto s
Z:
	as = 433701
	goto r
d:
	ar = w + 4
	if ar != 0 {
		N = ap + N
		w = ar
		goto q
	}
	goto Z
x:
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4)))
	if cb == 0 {
		goto aa
	}
	aw = l0 + 14860
ab:
	E++
	if E&16383 == 0 {
		base.SpinRelax()
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[54]))), 0, 4)))
	cc = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, aw, i(0), 4))), base.Ui32(P), base.Ui32(P+1)))
	if P != cc {
		goto ab
	}
	cd = Fn9368(m, aw, 1)
	a = m.M
aa:
	goto y
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4))) = 0
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	a8 = 1000000000
	a9 = base.I64_div_u_s(a7, a8)
	*J(p.Add(a, u(Q))) = a9
	dm = a7 - a9*a8
	*U(p.Add(a, v(u(Q))+8)) = u(dm)
	goto A
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4))) = 0
	bc = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	bd = 1000000000
	be = base.I64_div_u_s(bc, bd)
	*J(p.Add(a, u(R))) = be
	dq = bc - be*bd
	*U(p.Add(a, v(u(R))+8)) = u(dq)
	goto C
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4))) = 0
	bh = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	bi = 1000000000
	bj = base.I64_div_u_s(bh, bi)
	*J(p.Add(a, u(S))) = bj
	du = bh - bj*bi
	*U(p.Add(a, v(u(S))+8)) = u(du)
	goto E
I:
	aK = cx
	goto J
M:
	aR = cG
	goto N
V:
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 12, 4))) = 0
	bq = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 8)))
	br = 1000000000
	bs = base.I64_div_u_s(bq, br)
	*J(p.Add(a, u(X))) = bs
	dA = bq - bs*br
	*U(p.Add(a, v(u(X))+8)) = u(dA)
	goto W
X:
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4)))
	if c3 == 0 {
		goto ac
	}
	aZ = l0 + 14860
ad:
	E++
	if E&16383 == 0 {
		base.SpinRelax()
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[54]))), 0, 4)))
	c4 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, aZ, i(0), 4))), base.Ui32(Y), base.Ui32(Y+1)))
	if Y != c4 {
		goto ad
	}
	c5 = Fn9368(m, aZ, 1)
	a = m.M
ac:
	goto Y
}
func Fn52967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.M
	var am, an, ao, c, ap, aq, ar, as, at, au, av, aw, ax, ay, az, F i
	var aA, G, aB, H, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, g i
	var aN, K, h, L, aO, aP, z, N, aQ, O, aR, aS, aT, aU, aV, aW i
	var aX, aY, aZ, A, a0, a1, a2, a3, a4, a5, a6, e, a7, a8, a9, ba i
	var bb, bc, bd, be, bf, bg, bh, bi, bj, P, bk, bl, bm, bn, bo, bp i
	var bq, br, bs, bt, bu, bv, bw, bx, by, r, bz, Q, bA, C, bB, bC i
	var l, bD, bE, bF, bG, bH, R, bI, bJ, T, n, bK, bL, V, W, o i
	var bM, bN, X, bO, bP, s, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ i
	var t, b0, b1, b2, b3, b4, b5, Y, Z, w, b6, b7, b8, b9, aa, ca i
	var d i
	var cb, cc, ab, cd, q, ce, cf, x, D, ac, f, ad, ae, y, af, ag j
	var ah, ai, aj, E, cg, ak, al j
	_, _, _, _, _, _, _ = bp, bs, bv, bx, bB, bU, b6
	am = l5
	an = l7
	ao = m.G0
	c = ao - 1392
	m.G0 = c
	base.MemoryFill(m, c+800, i(0), i(512))
	base.MemoryFill(m, c+288, i(0), i(512))
	base.MemoryFill(m, c+96, i(0), i(192))
	ap = i(*B(p.Add(a, base.MemoryEA(m, 0, 18459577, 1))))
	if ap != 1 {
		goto l
	}
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 156, 1))))
	if aq&8 == 0 {
		d = 187
		goto c
	}
l:
	ar = Fn52812(m, l0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 156, 1))))
	if at&1 != 0 {
		goto m
	}
	Fn58918(m, ar, 1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = l0
	av = Fn52798(m, l0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 93, 1))) = b(ax)
	*B(p.Add(a, v(u(c))+92)) = b(an)
	*I(p.Add(a, v(u(c))+88)) = l9
	*I(p.Add(a, v(u(c))+84)) = l8
	*B(p.Add(a, v(u(c))+76)) = b(am)
	*I(p.Add(a, v(u(c))+56)) = l3
	*I(p.Add(a, v(u(c))+52)) = l2
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	*I(p.Add(a, v(u(c))+48)) = az
	*I(p.Add(a, v(u(c))+68)) = c + 96
	*I(p.Add(a, v(u(c))+64)) = c + 288
	*I(p.Add(a, v(u(c))+60)) = c + 800
	F = Fn52953(m, c+44)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if F != 0 {
		d = F
		goto c
	}
	G = Fn52956(m, c+44, l1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if G != 0 {
		d = G
		goto c
	}
	H = Fn52957(m, c+44, l4, l10)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if H != 0 {
		l = H
		goto h
	}
	if l4 == 0 {
		goto i
	}
	aD = i(*B(p.Add(a, v(u(c))+88)))
	if aD&1 != 0 {
		goto i
	}
	aE = *I(p.Add(a, v(u(c))+52))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 172, 4)))
	if aF == 0 {
		goto n
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 196, 4)))
	aI = m.T0[aH].(func(*base.Module, i) i)(m, l4)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *I(p.Add(a, v(u(c))+56))
	cb = *J(p.Add(a, base.MemoryEA(m, v(u(aK)), 96, 8)))
	Fn54136(m, aI, cb)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
n:
	aM = *I(p.Add(a, v(u(c))+44))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1344, 4))) = g
	base.MemoryFill(m, c+1348, i(0), i(40))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1388, 4))) = aN
	*I(p.Add(a, v(u(g))+184)) = c + 1344
	K = *I(p.Add(a, v(u(c))+72))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 36, 4)))
	if h == 0 {
		goto j
	}
	L = 0
	if u(h+51200015) < 399999 {
		z = L
		goto k
	}
	aO = *I(p.Add(a, k[55]))
	if h == aO {
		z = L
		goto k
	}
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 48, 1))))
	z = base.B2i32(aP&128 == 0)
k:
	*J(p.Add(a, v(u(c))+1336)) = -1
	switch h + 2 {
	case 0:
		q = 1
		goto e
	default:
	case 2:
		goto j
	}
	if z == 0 {
		goto o
	}
	N = Fn53405(m, h)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	O = *I(p.Add(a, v(u(c))+72))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 36, 4)))
	aS = *I(p.Add(a, v(u(O))+20))
	aT = Fn54173(m, g, aR, aS, N, 0, c+1336)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	Fn9058(m, N)
	a = m.M
	if aT != 0 {
		goto d
	}
	cc = *J(p.Add(a, v(u(c))+1336))
	q = cc
e:
	P = *I(p.Add(a, v(u(c))+72))
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 40, 8))) = q
	Fn54164(m, l4, P)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	bl = *I(p.Add(a, v(u(c))+72))
	Fn54159(m, q, l4, bl)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	bn = i(*B(p.Add(a, v(u(c))+88)))
	if bn&12 == 0 {
		goto p
	}
	bo = *I(p.Add(a, v(u(c))+72))
	bp = Fn54749(m, bo)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	br = *I(p.Add(a, v(u(c))+72))
	bs = Fn54750(m, br)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
p:
	bx = Fn46843(m, c+1344)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
i:
	r = Fn52964(m, c+44)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if l6 == 0 {
		d = r
		goto c
	}
	Q = *I(p.Add(a, v(u(c))+88))
	if Q&129 == 1 {
		d = r
		goto c
	}
	if Q&128 != 0 {
		d = r
		goto c
	}
	Fn52949(m, c+44)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	d = r
c:
	m.G0 = c + 1392
	return d
a:
	return 0
h:
	bD = *I(p.Add(a, v(u(c))+88))
	if bD&129 != 1 {
		goto q
	}
	*I(p.Add(a, v(u(c))+40)) = 14434
	*I(p.Add(a, v(u(c))+36)) = 518332
	cf = *J(p.Add(a, v(u(c))+36))
	*J(p.Add(a, v(u(c))+24)) = cf
	bE = *I(p.Add(a, k[56]))
	Fn52839(m, bE, c+24)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	x = Fn52870(m, c+800)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *I(p.Add(a, k[56]))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 40, 4)))
	Fn52871(m, c+1344, R+16, c+1316)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	D = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1352, 8)))
	ac = 0
	f = 32
	ad = j(v(x) >> (uint(f) % 64))
	ae = j(v(D) >> (uint(f) % 64))
	y = 4294967295
	af = x & y
	ag = D & y
	ah = af * ag
	ai = j(v(ah)>>(uint(f)%64)) + af*ae
	aj = ai&y + ad*ag
	*J(p.Add(a, v(u(c))+8)) = ac*D + ac*x + ad*ae + j(v(ai)>>(uint(f)%64)) + j(v(aj)>>(uint(f)%64))
	*J(p.Add(a, u(c))) = aj<<(uint(f)%64) | ah&y
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 40, 4)))
	E = *J(p.Add(a, v(u(c))+1344))
	cg = *J(p.Add(a, v(u(c))+8))
	ak = x - E*cg
	if v(ak) < v(E) {
		goto r
	}
	al = E
s:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(bJ+base.I32_wrap_i64(ak-al)<<2)), 0, 4)))
	if T == 0 {
		goto f
	}
	n = T
t:
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	bL = Fn9471(m, bK, c+800)
	a = m.M
	if bL == 0 {
		goto u
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 88, 4)))
	if V != 0 {
		n = V
		goto t
	}
f:
	bP = 0
	s = *I(p.Add(a, k[56]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, s, i(0), 4))), u(bP))
	bQ = base.AtomicLoad32_8u(m, s, i(28))
	if bQ != 1 {
		d = l
		goto c
	}
	bR = 0
	base.AtomicStore32_8(m, s, i(28), bR)
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	Fn57688(m, bS)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = 0
	bV = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[57])) = bV + 1
	d = l
	goto c
g:
	bB = Fn46843(m, c+1344)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	l = C
	goto h
d:
	C = 168
	goto g
b:
	bu = i(m.ExcTag)
	ce = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bv = Fn46843(m, c+1344)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	{
		m.ExcTag = u(bu)
		m.ExcVals[0] = v(ce)
		m.ExcPending = 1
	}
	goto a
v:
	if a8 == 0 {
		goto w
	}
	bd = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < bd {
		goto d
	}
	be = *I(p.Add(a, u(e)))
	Fn9058(m, be)
	a = m.M
	goto d
j:
	q = 2
	goto e
o:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 148, 4)))
	ab = m.T0[aW].(func(*base.Module, i) j)(m, l4)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+1332)) = 0
	aY = Fn46975(m, g, ab, c+1332)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	if aY != 0 {
		C = 168
		goto g
	}
	A = *I(p.Add(a, v(u(c))+1332))
	if A != 0 {
		goto x
	}
	a0 = *I(p.Add(a, v(u(c))+72))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 20, 4)))
	*I(p.Add(a, v(u(c))+32)) = a1
	Fn52178(m, 1812, 0, c+32)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	C = 197
	goto g
x:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 72, 4)))
	a5 = m.T0[a4].(func(*base.Module, i) i)(m, A)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	e = Fn11138(m, c+1316, 459957)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	a8 = Fn46405(m, a5, e, c+1328)
	a = m.M
	a9 = m.ExcPending
	if a9 == 0 {
		goto v
	}
	ba = i(m.ExcTag)
	cd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bb = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < bb {
		goto y
	}
	bc = *I(p.Add(a, u(e)))
	Fn9058(m, bc)
	a = m.M
y:
	{
		m.ExcTag = u(ba)
		m.ExcVals[0] = v(cd)
		m.ExcPending = 1
	}
	goto b
w:
	bf = *I(p.Add(a, v(u(c))+72))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 36, 4)))
	bh = *I(p.Add(a, v(u(c))+1328))
	bi = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < bi {
		goto z
	}
	bj = *I(p.Add(a, u(e)))
	Fn9058(m, bj)
	a = m.M
z:
	if bh != bg {
		goto d
	}
	q = ab
	goto e
q:
	bW = Fn52798(m, l0)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 0, 4)))
	bZ = *I(p.Add(a, v(u(c))+60))
	t = Fn52869(m, bY, bZ)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if t == 0 {
		d = l
		goto c
	}
	b1 = Fn52798(m, l0)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(b1)), 0, 4)))
	b4 = *I(p.Add(a, v(u(c))+60))
	Fn52962(m, b3, b4)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 100, 4)))
	if Y == 0 {
		goto A
	}
	Z = t + 100
	w = Y
B:
	b6 = Fn58607(m, w+472)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	Fn52968(m, Z, w)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	Fn54284(m, w)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	if aa != 0 {
		w = aa
		goto B
	}
A:
	Fn59042(m, t)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	d = l
	goto c
r:
	al = 0
	goto s
u:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 100, 4)))
	if W == 0 {
		goto C
	}
	o = W
D:
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 28, 4)))
	*I(p.Add(a, v(u(o))+28)) = -1
	Fn54084(m, o, bM)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 348, 4)))
	if X != 0 {
		o = X
		goto D
	}
C:
	Fn53918(m, n, 0)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn53321(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aT, b, aU, aV, aW, e, aX, W, l, X, G, H, Y, Z, aa, n i
	var ab, aY, ac, aZ, a0, a1, o, a2, ad, a3, a4, a5, a6, a7, a8, a9 i
	var ba, bb, q, ae, af, ag, K, bc, ah, L, r, ai, aj, ak, bd, be i
	var g, bf, bg, bh, bi, bj, bk, bl, bm, s, bn, al, bo, bp, h, bq i
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, t, am, an i
	var ao, N, O, ap, P, aq, bE, ar, as, at, au, av, aw, bF, bG, Q i
	var ax, ay, az, bH, aA, aB, aC, aD, aE, aF, aG, w, bI, bJ, bK, bL i
	var bM, x, aH, R, bN, aI, S, T, aJ, U, aK, bO, aL, aM, aN, V i
	var aO, aP, bP, bQ, bR, bS, bT, bU, bV, bW, f, bX, aQ, bY, bZ, b0 i
	var b1, b2, b3, b4 i
	var b5, c, y, z, A, C, D, E, F, aR, d, aS, b6 j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aZ, a3, a7, ba, bf, bi, bl, bo, br, bt, bv, bx, bz, bC, bT, bV
	_, _, _ = bZ, b1, b3
	aT = m.G0
	b = aT - 160
	m.G0 = b
	if l3 == 0 {
		goto e
	}
	Fn53841(m, l1, l2)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
e:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	e = Fn53310(m, aV, aW, l2, l4)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	W = *I(p.Add(a, v(u(l1))+4))
	l = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if u(l) < 32769 {
		goto f
	}
	X = 4194304
g:
	if u(l) < 16385 {
		goto h
	}
	G = X
i:
	H = base.I32_div_u_s(G, l)
	Y = base.I32_rem_u_s(W, H)
	Z = Y << 1 & 6
	aa = i(1) << (uint(Z) % 32)
	n = e + 24
	ab = i(u(Y) >> 2)
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+ab)), 0, 1))))
	if aa&aY == 0 {
		goto j
	}
	ac = *I(p.Add(a, k[58]))
	aZ = Fn9391(m, 1539040, ac)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn59095(m, ac, e, 40)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	o = Fn52838(m, b, 1, 12246)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 11150416
	ad = o + 4
	a3 = Fn9639(m, ad, 1525829, 30)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto c
	}
	a5 = Fn59032(m, ad, l1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto c
	}
	a7 = Fn9639(m, a5, 1505783, 164)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto c
	}
	bV = Fn59015(m, o)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
k:
	f = Fn52838(m, b, 1, 12247)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 156, 4))) = 3433
	*I(p.Add(a, v(u(f))+152)) = 509650
	*I(p.Add(a, u(f))) = 11200404
	aQ = *I(p.Add(a, k[59]))
	bY = Fn9478(m, aQ)
	a = m.M
	bZ = Fn9639(m, f+4, aQ, bY)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto l
	}
	b3 = Fn59017(m, f)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
j:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	ae = 24
	af = 65280
	ag = 8
	K = q<<(uint(ae)%32) | q&af<<(uint(ag)%32) | (i(u(q)>>(uint(ag)%32))&af | i(u(q)>>(uint(ae)%32)))
	if u(K+-2) < 2 {
		goto m
	}
	if 2 <= u(K) {
		goto n
	}
	Fn58989(m, 0, 509650, 3460)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	X = 2097152
	goto g
h:
	G = 1048576
	goto i
c:
	a9 = i(m.ExcTag)
	b5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ba = Fn59015(m, o)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	{
		m.ExcTag = u(a9)
		m.ExcVals[0] = v(b5)
		m.ExcPending = 1
	}
	goto a
o:
	bT = Fn59015(m, s)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto k
p:
	Fn58989(m, 1084202, 509650, 3490)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = b + 160
	return
n:
	c = *J(p.Add(a, u(e)))
	y = 56
	z = 65280
	A = 40
	C = 16711680
	D = 24
	E = 4278190080
	F = 8
	aR = c<<(uint(y)%64) | c&z<<(uint(A)%64) | (c&C<<(uint(D)%64) | c&E<<(uint(F)%64)) | (j(v(c)>>(uint(F)%64))&E | j(v(c)>>(uint(D)%64))&C | (j(v(c)>>(uint(A)%64))&z | j(v(c)>>(uint(y)%64))))
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	aS = d<<(uint(y)%64) | d&z<<(uint(A)%64) | (d&C<<(uint(D)%64) | d&E<<(uint(F)%64)) | (j(v(d)>>(uint(F)%64))&E | j(v(d)>>(uint(D)%64))&C | (j(v(d)>>(uint(A)%64))&z | j(v(d)>>(uint(y)%64))))
	if aR == aS {
		goto q
	}
	g = *I(p.Add(a, k[58]))
	bf = Fn9391(m, 1539040, g)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Fn59095(m, g, e, 40)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = Fn9391(m, 1545601, g)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	Fn59095(m, g, l0, 40)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = Fn9415(m, 10, g)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	s = Fn52838(m, b, 1, 12248)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = 11150416
	al = s + 4
	bo = Fn9639(m, al, 1525829, 30)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	h = Fn59032(m, al, l1)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	br = Fn9639(m, h, 1511803, 35)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	bt = Fn8127(m, h, aR)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto b
	}
	bv = Fn9639(m, h, 1511778, 24)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	bx = Fn8127(m, h, aS)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto b
	}
	bz = Fn9639(m, h, 1409169, 1)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	goto o
m:
	ah = l0 + 60
r:
	L = ah + 4
	r = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	ai = 24
	aj = 65280
	ak = 8
	if r<<(uint(ai)%32)|r&aj<<(uint(ak)%32)|(i(u(r)>>(uint(ak)%32))&aj|i(u(r)>>(uint(ai)%32))) != W {
		ah = L
		goto r
	}
	Fn57541(m, L, -1, 4, l4)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Fn53307(m, l1, l2, l4)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto d
q:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	am = 8
	an = 65280
	ao = 24
	if u(G) < u(l) {
		au = 0
		goto s
	}
	N = 0
	O = N
	ap = N
	P = N
t:
	aq = 2
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(u(P)>>(uint(aq)%32)))), 0, 1))))
	ar = 1
	as = i(u(bE^-1)>>(uint(O&6)%32))&ar + ap
	at = P + ar
	if u(at) < u(H) {
		O = O + aq
		ap = as
		P = at
		goto t
	}
	au = as
s:
	av = t<<(uint(ao)%32) | t&an<<(uint(am)%32) | (i(u(t)>>(uint(am)%32))&an | i(u(t)>>(uint(ao)%32)))
	if H != au {
		goto u
	}
	aw = e + 8
	Fn54504(m, l0+44, aw, l4)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	Fn54500(m, l0+28, aw, l4)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	Q = *I(p.Add(a, k[60]))
	if u(Q) < 32769 {
		goto v
	}
	ax = 4194304
w:
	if u(Q) < 16385 {
		goto x
	}
	ay = ax
y:
	az = base.I32_div_u_s(ay, Q)
	bH = *I(p.Add(a, v(u(l1))+4))
	aA = base.I32_rem_u_s(bH, az)
	aB = 1
	aC = aA << (uint(aB) % 32) & 6
	aD = az + -1
	aE = aC
	aF = aB << (uint(aC) % 32)
	aG = i(u(aA) >> 2)
z:
	w = n + aG
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	Fn57541(m, w, aF|bI, 1, l4)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = i(*B(p.Add(a, u(w))))
	Fn57541(m, w, i(j(i(2)<<(uint(aE)%32))|j(bK)), 1, l4)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = 0
	x = *I(p.Add(a, k[60]))
	if u(x) < 32769 {
		goto A
	}
	aH = 4194304
B:
	if u(x) < 16385 {
		goto C
	}
	R = aH
D:
	bN = base.I32_div_u_s(R, x)
	aI = aD + av
	if u(R) < u(x) {
		V = bM
		goto E
	}
	S = 0
	T = S
	aJ = S
	U = S
F:
	aK = 2
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(u(U)>>(uint(aK)%32)))), 0, 1))))
	aL = 1
	aM = i(u(bO^-1)>>(uint(T&6)%32))&aL + aJ
	aN = U + aL
	if u(aN) < u(bN) {
		T = T + aK
		aJ = aM
		U = aN
		goto F
	}
	V = aM
E:
	aO = base.B2i32(K == 5) & base.B2i32(V == 2)
	if aO != 0 {
		goto G
	}
	aP = aI
H:
	if V == 0 {
		goto I
	}
	if aO == 0 {
		goto J
	}
I:
	Fn54504(m, l0+28, e+8, l4)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	Fn53322(m, l1, l2, l4)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
J:
	Fn57541(m, l0+8, aP, 4, l4)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto d
b:
	bB = i(m.ExcTag)
	b6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bC = Fn59015(m, s)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	{
		m.ExcTag = u(bB)
		m.ExcVals[0] = v(b6)
		m.ExcPending = 1
	}
	goto a
u:
	if av == 0 {
		goto p
	}
	aD = -1
	aE = Z
	aF = aa
	aG = ab
	goto z
v:
	ax = 2097152
	goto w
x:
	ay = 1048576
	goto y
A:
	aH = 2097152
	goto B
C:
	R = 1048576
	goto D
G:
	aP = aI + -2
	goto H
l:
	m.ExcPending = 0
	m.G0 = b
	b1 = Fn59017(m, f)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn53831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var bK u
	a := m.M
	var L, bL, c, bM, e, o, as, A, at, bN, N, O, P, Q, bO, au i
	var av, bP, bQ, aw, bR, ax, R, bS, ay, bT, S, T, bU, az, bV, bW i
	var bX, bY, w, aA, C, W, aB, bZ, b0, b1, b2, X, b3, b4, Y, Z i
	var aC, b5, b6, b7, aD, b8, b9, aE, D, aF, aG, g, aa, d, ca, cb i
	var cc, cd, ce, cf, cg, ab, ch, ci, cj, ck, cl, aH, cm, aI, cn, co i
	var cp, cq, cr, cs, ct, cu, ac, cv, cw, cx, cy, cz, cA, cB, cC, aJ i
	var cD, x, cE, f, cF, cG, q i
	var cH, ad, aK, cI, cJ, ae, aL, cK, aM, aN, aO, af, aP, cL, aQ, aR j
	var aS, ag, cM, ah, E, cN, l, cO, cP, aT, ai, aU, cQ, aV, aW, aX j
	var aj, aY, cR, aZ, a0, ak, a1, y, F, r, a2, a3, a4, a5, a6, a7 j
	var a8, al, cS, a9, ba, cT, cU, bb, am, bc, cV, bd, be, bf, an, bg j
	var cW, bh, bi, ao, bj, z, G, s, bk, bl, bm, bn, bo, bp, bq, ap j
	var cX, br, bs, aq, bt, t, bu, bv, K, bw, bx, by, bz, bA, ar, cY j
	var bB, bC, cZ, c0, n, bD, bE, bF, bG, bH, bI, bJ, c1, c2, c3, c4 j
	var c5, c6, c7, c8 j
	_, _, _, _, _, _, _, _, _, _, _, _ = bV, bY, b2, b5, cz, cF, c2, c4, c5, c6, c7, c8
	L = 0
	bL = m.G0
	c = bL - 80
	m.G0 = c
	bM = base.AtomicLoad32_8u(m, L, i(14853744))
	if bM != 1 {
		q = L
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 32, 4))) = 2
	e = *I(p.Add(a, u(l3)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 352, 4)))
	cH = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, o, i(24), 8)))))
	if cH == 0 {
		q = L
		goto c
	}
	ad = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, o, i(32), 8)))))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 56, 8))) = ad
	as = 0
	A = base.I32_wrap_i64(ad)
	at = base.I32_wrap_i64(j(v(ad) >> 32))
	bN = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 2))))
	if u(bN) < u((base.B2i32(A != as)+at)&65535) {
		q = as
		goto c
	}
	aK = 0
	cI = *J(p.Add(a, u(e)))
	cJ = j(*U(p.Add(a, v(u(e))+24)))
	N = 14870720
	ae = aK
	aL = aK
m:
	cK = *J(p.Add(a, base.MemoryEA(m, v(u(N+base.I32_wrap_i64(j(v(cJ)>>(uint(ae)%64)))&255<<6)), 0, 8)))
	aM = cK ^ aL
	aN = ae + 8
	if aN != 64 {
		N = N + 8
		ae = aN
		aL = aM
		goto m
	}
	aO = 0
	O = 14870720
	af = aO
	aP = aO
n:
	cL = *J(p.Add(a, base.MemoryEA(m, v(u(O+base.I32_wrap_i64(j(v(aM^cI)>>(uint(af)%64)))&255<<6)), 0, 8)))
	aQ = cL ^ aP
	aR = af + 8
	if aR != 64 {
		O = O + 8
		af = aR
		aP = aQ
		goto n
	}
	aS = base.I64_extend_i32_u(base.I32_wrap_i64(aQ))
	P = at & 65535
	if P == 0 {
		E = aS
		goto o
	}
	Q = 0
	ag = aS
p:
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	au = bO + Q
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au+8)), 0, 4)))
	if av == -1 {
		ah = ag
		goto q
	}
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	cM = Fn53832(m, bP, av, ag)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto d
	}
	ah = cM
q:
	aw = Q + 20
	if P*20 != aw {
		Q = aw
		ag = ah
		goto p
	}
	E = ah
o:
	if A == 0 {
		l = E
		goto h
	}
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	ax = bR + P*20
	R = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 8, 4)))
	if R == -1 {
		l = E
		goto h
	}
	bS = *I(p.Add(a, u(ax)))
	if u(R) < u(A) {
		goto r
	}
	ay = A
s:
	cN = Fn53832(m, bS, ay, E)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto d
	}
	l = cN
h:
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 64, 8))) = l
	if l4 != 0 {
		goto t
	}
	cO = *J(p.Add(a, u(e)))
	cP = j(*U(p.Add(a, v(u(e))+24)))
	aT = 0
	ai = aT
	S = 14870720
	aU = aT
u:
	cQ = *J(p.Add(a, base.MemoryEA(m, v(u(S+base.I32_wrap_i64(j(v(cP)>>(uint(ai)%64)))&255<<6)), 0, 8)))
	aV = cQ ^ aU
	aW = ai + 8
	if aW != 64 {
		ai = aW
		S = S + 8
		aU = aV
		goto u
	}
	aX = 0
	aj = aX
	T = 14870720
	aY = aX
v:
	cR = *J(p.Add(a, base.MemoryEA(m, v(u(T+base.I32_wrap_i64(j(v(aV^cO)>>(uint(aj)%64)))&255<<6)), 0, 8)))
	aZ = cR ^ aY
	a0 = aj + 8
	if a0 != 64 {
		aj = a0
		T = T + 8
		aY = aZ
		goto v
	}
	bU = 0
	az = c + 32
	ak = *J(p.Add(a, base.MemoryEA(m, 0, 18406616, 8)))
	a1 = 0
	y = 4294967295
	F = aZ & y
	r = 32
	a2 = j(v(F) >> (uint(r) % 64))
	a3 = j(v(ak) >> (uint(r) % 64))
	a4 = F & y
	a5 = ak & y
	a6 = a4 * a5
	a7 = j(v(a6)>>(uint(r)%64)) + a4*a3
	a8 = a7&y + a2*a5
	*J(p.Add(a, base.MemoryEA(m, v(u(az)), 8, 8))) = a1*ak + a1*F + a2*a3 + j(v(a7)>>(uint(r)%64)) + j(v(a8)>>(uint(r)%64))
	*J(p.Add(a, u(az))) = a8<<(uint(r)%64) | a6&y
	bV = 0
	al = *J(p.Add(a, k[61]))
	cS = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	bW = *I(p.Add(a, base.MemoryEA(m, 0, 18406624, 4)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 0, 4)))
	bY = base.AtomicFence(m)
	a9 = F - al*cS
	if v(a9) < v(al) {
		goto w
	}
	ba = al
x:
	w = bX + base.I32_wrap_i64(a9-ba)*192
	aA = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, w, i(0), 4)))))
	if aA < 1 {
		q = bU
		goto c
	}
	C = aA
y:
	bK++
	if bK&16383 == 0 {
		base.SpinRelax()
	}
	W = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, w, i(0), 4))), base.Ui32(C), base.Ui32(C+-1)))
	if W == C {
		goto z
	}
	aB = 0
	if aB < W {
		C = W
		goto y
	}
	q = aB
c:
	m.G0 = c + 80
	return q
f:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
r:
	ay = R
	goto s
b:
	cF = Fn53838(m, c+48)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto d
	}
	q = f
	goto c
i:
	cT = *J(p.Add(a, u(e)))
	cU = j(*U(p.Add(a, v(u(e))+24)))
	bb = 0
	am = bb
	Y = 14870720
	bc = bb
A:
	cV = *J(p.Add(a, base.MemoryEA(m, v(u(Y+base.I32_wrap_i64(j(v(cU)>>(uint(am)%64)))&255<<6)), 0, 8)))
	bd = cV ^ bc
	be = am + 8
	if be != 64 {
		am = be
		Y = Y + 8
		bc = bd
		goto A
	}
	bf = 0
	an = bf
	Z = 14870720
	bg = bf
B:
	cW = *J(p.Add(a, base.MemoryEA(m, v(u(Z+base.I32_wrap_i64(j(v(bd^cT)>>(uint(an)%64)))&255<<6)), 0, 8)))
	bh = cW ^ bg
	bi = an + 8
	if bi != 64 {
		an = bi
		Z = Z + 8
		bg = bh
		goto B
	}
	aC = c + 16
	ao = *J(p.Add(a, base.MemoryEA(m, 0, 18406616, 8)))
	bj = 0
	z = 4294967295
	G = bh & z
	s = 32
	bk = j(v(G) >> (uint(s) % 64))
	bl = j(v(ao) >> (uint(s) % 64))
	bm = G & z
	bn = ao & z
	bo = bm * bn
	bp = j(v(bo)>>(uint(s)%64)) + bm*bl
	bq = bp&z + bk*bn
	*J(p.Add(a, base.MemoryEA(m, v(u(aC)), 8, 8))) = bj*ao + bj*G + bk*bl + j(v(bp)>>(uint(s)%64)) + j(v(bq)>>(uint(s)%64))
	*J(p.Add(a, u(aC))) = bq<<(uint(s)%64) | bo&z
	b5 = 0
	b6 = *I(p.Add(a, base.MemoryEA(m, 0, 18406624, 4)))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 0, 4)))
	ap = *J(p.Add(a, k[61]))
	cX = *J(p.Add(a, v(u(c))+24))
	br = G - ap*cX
	if v(br) < v(ap) {
		goto C
	}
	bs = ap
D:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(b7+base.I32_wrap_i64(br-bs)*192)), 128, 4)))
	Fn52871(m, c+56, aD+16, c+79)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8)))
	bt = 0
	t = 32
	bu = j(v(l) >> (uint(t) % 64))
	bv = j(v(aq) >> (uint(t) % 64))
	K = 4294967295
	bw = l & K
	bx = aq & K
	by = bw * bx
	bz = j(v(by)>>(uint(t)%64)) + bw*bv
	bA = bz&K + bu*bx
	*J(p.Add(a, v(u(c))+8)) = bt*aq + bt*l + bu*bv + j(v(bz)>>(uint(t)%64)) + j(v(bA)>>(uint(t)%64))
	*J(p.Add(a, u(c))) = bA<<(uint(t)%64) | by&K
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 40, 4)))
	ar = *J(p.Add(a, v(u(c))+56))
	cY = *J(p.Add(a, v(u(c))+8))
	bB = l - ar*cY
	if v(bB) < v(ar) {
		goto E
	}
	bC = ar
F:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(b9+base.I32_wrap_i64(bB-bC)<<2)), 0, 4)))
	if aE == 0 {
		goto G
	}
	D = aE
H:
	cZ = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8)))
	if cZ == l {
		goto I
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4)))
	if aF != 0 {
		D = aF
		goto H
	}
G:
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 1))) = b(aG)
	*I(p.Add(a, v(u(l3))+32)) = 3
	f = aG
	goto b
t:
	b4 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 1))) = b(b4)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = e
	goto i
w:
	ba = 0
	goto x
z:
	bZ = 861
	*H(p.Add(a, base.MemoryEA(m, v(u(w)), 50, 2))) = h(bZ)
	*I(p.Add(a, v(u(w))+40)) = 518928
	b0 = m.G1
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(b0+376)), 0, 4)))
	b2 = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, w, i(20), 4))), base.Ui32(b1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = e
	X = 0
	*B(p.Add(a, v(u(c))+48)) = b(X)
	b3 = base.AtomicLoad32_8u(m, X, i(14853744))
	if b3 != 0 {
		goto i
	}
	f = X
	goto b
g:
	cB = *I(p.Add(a, k[62]))
	cC = i(*B(p.Add(a, v(u(d))+23)))
	aJ = cB + cC*9120 + 448
	cD = *I(p.Add(a, v(u(d))+4))
	x = aJ + cD&63<<6 + 56
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 4096, 4)))
	switch cE + -1 {
	case 0, 1:
		goto J
	case 2:
		goto K
	case 3:
		goto L
	case 4:
		goto M
	default:
	}
	c4 = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, x, i(0), 8))), base.Ui64(j(1))))
e:
	f = ac
	goto b
a:
	cy = i(m.ExcTag)
	c3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cz = Fn53838(m, c+48)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto d
	}
	{
		m.ExcTag = u(cy)
		m.ExcVals[0] = v(c3)
		m.ExcPending = 1
	}
	goto d
C:
	bs = 0
	goto D
I:
	*I(p.Add(a, v(u(l3))+32)) = 3
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 1))) = b(g)
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4)))
	if aa == g {
		f = g
		goto b
	}
	d = Fn53747(m, aa)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if l4 != 0 {
		goto N
	}
	cb = Fn53757(m, l2, d, 51, 518928, 903, l5)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if cb == 0 {
		f = g
		goto b
	}
	Fn53833(m, c+48)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 21, 1))))
	if ce == 5 {
		goto j
	}
	Fn53834(m, d, l2, l5)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	f = g
	goto b
E:
	bC = 0
	goto F
j:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 4)))
	if ab != 0 {
		goto O
	}
	Fn58989(m, 206898, 340107, 1259)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto f
N:
	cg = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 21, 1))))
	if cg != 5 {
		f = g
		goto b
	}
	goto j
O:
	ci = *I(p.Add(a, u(d)))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 20, 4)))
	if ci == cj {
		goto P
	}
	Fn58989(m, 457346, 340107, 1260)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto f
P:
	cl = base.AtomicLoad32_8u(m, ab, i(32))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 4)))
	cm = *I(p.Add(a, v(u(d))+80))
	aI = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, cm, i(24), 4)))))
	if aH != aI {
		goto k
	}
	if cl == 0 {
		goto k
	}
	Fn58989(m, 467585, 340107, 1267)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto f
k:
	if aH == aI {
		goto Q
	}
	if l4 != 0 {
		f = g
		goto b
	}
	Fn53834(m, d, l2, l5)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	f = g
	goto b
Q:
	*I(p.Add(a, v(u(l3))+16)) = d
	*I(p.Add(a, v(u(l3))+8)) = aa
	*I(p.Add(a, u(l3))) = e
	cp = *I(p.Add(a, v(u(e))+24))
	cq = *I(p.Add(a, u(d)))
	if cp != cq {
		goto l
	}
	c0 = *J(p.Add(a, u(e)))
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 184, 4)))
	n = *J(p.Add(a, base.MemoryEA(m, v(u(cr)), 66, 8)))
	bD = 56
	bE = 65280
	bF = 40
	bG = 16711680
	bH = 24
	bI = 4278190080
	bJ = 8
	if c0 != n<<(uint(bD)%64)|n&bE<<(uint(bF)%64)|(n&bG<<(uint(bH)%64)|n&bI<<(uint(bJ)%64))|(j(v(n)>>(uint(bJ)%64))&bI|j(v(n)>>(uint(bH)%64))&bG|(j(v(n)>>(uint(bF)%64))&bE|j(v(n)>>(uint(bD)%64)))) {
		goto l
	}
	cs = Fn53836(m, l3, base.B2i32(l4 != 0), l0, l1)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if cs != 0 {
		goto R
	}
l:
	if l4 != 0 {
		f = g
		goto b
	}
	Fn53834(m, d, l2, l5)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	f = g
	goto b
R:
	c1 = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, o, i(24), 8)))))
	if 104 < v(c1) {
		goto S
	}
	c2 = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, o, i(24), 8))), base.Ui64(j(1))))
S:
	ac = 1
	*I(p.Add(a, v(u(l3))+32)) = ac
	*B(p.Add(a, v(u(o))+16)) = b(ac)
	if l4 != 0 {
		goto g
	}
	cv = Fn53837(m, d)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if cv == 0 {
		goto g
	}
	Fn53738(m, d)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto g
M:
	c8 = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, x, i(0), 8))), base.Ui64(j(1))))
	goto e
L:
	c7 = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, x, i(0), 8))), base.Ui64(j(1))))
	goto e
K:
	c6 = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, x, i(0), 8))), base.Ui64(j(1))))
	goto e
J:
	c5 = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, x, i(0), 8))), base.Ui64(j(1))))
	goto e
}
func Fn54143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var br, b, bs, ag, bt, bu, ah, bv, bw, F, bx, by, ai, aj, e, ak i
	var c, bz, bA, bB, bC, bD, bE, al, bF, bG, G, bH, bI, bJ, f, am i
	var an, H, k, K, o, ao, ap, aq, ar, s, t, as, at, bK, au, av i
	var L, l, N, q, aw, ax, ay, az, w, x, aA, aB, bL, aC, aD, O i
	var n, P, r, aE, aF, aG, aH, y, z, aI, aJ, bM, bN, bO, aK, bP i
	var bQ, Q, bR, bS, bT, aL, bU, bV, bW, aM, bX, bY, R, bZ, b0, b1 i
	var aN, b2, b3, b4, b5, aO, b6, b7, T, b8, b9, ca, aP, cb, cc, cd i
	var ce, cf, cg, aQ, ch, ci, U, cj, aR, aS, aT, g, ck, aU, V, aV i
	var aW, cl, cm, aX, cn, co, W, cp, cq, cr, aY, cs, ct, cu, cv, aZ i
	var A, cw, a0, a1, cx, cy, a2, cz, cA, X, cB, cC, cD, cE, cF, a3 i
	var cG, cH, Y, cI, a4, a5, a6, h, cJ, a7, Z, a8, a9, cK, cL, ba i
	var cM, cN, aa, cO, cP, cQ, bb, cR, cS, cT, cU, bc, C, cV, bd, be i
	var cW, d, cX, cY, bf, cZ, c0, c1, c2, c3, c4, c5, bg, c6, c7, c8 i
	var c9, da, db, dc, bh, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn i
	var do, dp, dq, dr, ds, dt, du, bi, dv, dw, ab, dx, dy, dz, bj, dA i
	var bk, dB, dC, D, bl, bm, ac, dD, ad, dE, bn, ae, dF, dG, dH, dI i
	var dJ, af, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX i
	var dY, dZ, E, bo, d0, bp, bq i
	var d1, d2 j
	_, _, _, _, _ = cw, cV, dn, dM, d0
	br = m.G0
	b = br - 32
	m.G0 = b
	if l3 != 0 {
		goto k
	}
	ag = 1
l:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt+-148)), 0, 4)))
	ah = l2 + bu
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 112, 4)))
	F = m.T0[bw].(func(*base.Module, i) i)(m, ah)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	by = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	ai = *I(p.Add(a, u(F)))
	aj = ai
	e = ai
m:
	if aj == by {
		goto n
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	c = ak + 32
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 32, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 256, 4)))
	bB = m.T0[bA].(func(*base.Module, i) i)(m, c)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	if bB != 2 {
		goto d
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bD+-48)), 0, 4)))
	al = c + bE
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 20, 4)))
	G = m.T0[bG].(func(*base.Module, i) i)(m, al)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto b
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	bJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(G)), 11, 1))))
	if bJ < 0 {
		goto o
	}
	f = G
p:
	am = 964703
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if an != 0 {
		goto q
	}
	as = am
	at = 0
r:
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 1))))
	if at-bK == 0 {
		goto d
	}
	au = 964560
	av = i(*B(p.Add(a, u(f))))
	if av != 0 {
		goto s
	}
	aA = au
	aB = 0
t:
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))))
	if aB-bL == 0 {
		goto d
	}
	aC = 810724
	aD = i(*B(p.Add(a, u(f))))
	if aD != 0 {
		goto u
	}
	aI = aC
	aJ = 0
v:
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 1))))
	if aJ-bM == 0 {
		goto d
	}
	bN = *I(p.Add(a, u(c)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(bN+-48)), 0, 4)))
	aK = c + bO
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 20, 4)))
	Q = m.T0[bQ].(func(*base.Module, i) i)(m, aK)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto b
	}
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	bT = i(*S(p.Add(a, base.MemoryEA(m, v(u(Q)), 11, 1))))
	if bT < 0 {
		goto w
	}
	aL = Q
x:
	bU = Fn9471(m, aL, 967292)
	a = m.M
	if bU != 0 {
		goto e
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = 0
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(bV+-48)), 0, 4)))
	aM = c + bW
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4)))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(bX)), 20, 4)))
	R = m.T0[bY].(func(*base.Module, i) i)(m, aM)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	b1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(R)), 11, 1))))
	if b1 < 0 {
		goto y
	}
	aN = R
z:
	b2 = Fn54142(m, l0, aN)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 != 0 {
		goto c
	}
	b4 = *I(p.Add(a, u(c)))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(b4+-48)), 0, 4)))
	aO = c + b5
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 20, 4)))
	T = m.T0[b7].(func(*base.Module, i) i)(m, aO)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	ca = i(*S(p.Add(a, base.MemoryEA(m, v(u(T)), 11, 1))))
	if ca < 0 {
		goto A
	}
	aP = T
B:
	cb = Fn54141(m, l0, aP, b+16)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if cb == 0 {
		goto C
	}
	cd = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	ce = *I(p.Add(a, v(u(b))+16))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(cf+-148)), 0, 4)))
	aQ = l1 + cg
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(ch)), 112, 4)))
	U = m.T0[ci].(func(*base.Module, i) i)(m, aQ)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	if aR == aS {
		goto f
	}
	if cd < 0 {
		goto D
	}
	aT = b + 16
E:
	g = aR
F:
	ck = 0
	aU = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aV = V + 32
	if V != 0 {
		goto G
	}
	aW = ck
H:
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 32, 4)))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(cl+-48)), 0, 4)))
	aX = aW + cm
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 4)))
	co = *I(p.Add(a, base.MemoryEA(m, v(u(cn)), 20, 4)))
	W = m.T0[co].(func(*base.Module, i) i)(m, aX)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	cr = i(*S(p.Add(a, base.MemoryEA(m, v(u(W)), 11, 1))))
	if cr < 0 {
		goto I
	}
	aY = W
J:
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 112, 4)))
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(cs)), 32, 4)))
	cu = m.T0[ct].(func(*base.Module, i, i, i) i)(m, aU, aY, aT)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if cu == 0 {
		d = aV
		goto j
	}
	aZ = g + 4
	A = *I(p.Add(a, v(u(U))+4))
	cw = base.B2i32(g == A)
	if g == A {
		goto K
	}
	a0 = aZ
L:
	if g == A {
		goto M
	}
	a1 = aZ
N:
	if a1 != aS {
		g = a0
		goto F
	}
f:
	Fn58989(m, 307368, 517148, 1802)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
O:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 128, 4)))
	ag = base.B2i32(bs != 0)
	goto l
b:
	return
e:
	E = *I(p.Add(a, v(u(F))+4))
	bo = e + 4
	d0 = base.B2i32(e == E)
	if e == E {
		goto P
	}
	bp = bo
Q:
	if e == E {
		goto R
	}
	bq = bo
S:
	aj = bp
	e = bq
	goto m
c:
	dX = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < dX {
		goto e
	}
	dY = *I(p.Add(a, v(u(b))+16))
	dZ = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, dY, dZ&2147483647)
	a = m.M
	goto e
T:
	dV = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < dV {
		goto c
	}
	dW = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	Fn9058(m, dW)
	a = m.M
	goto c
n:
	m.G0 = b + 32
	return
o:
	f = bI
	goto p
q:
	H = f + 1
	k = am
	K = 8
	o = an
U:
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if o&255 != ao {
		s = k
		t = o
		goto g
	}
	if ao == 0 {
		s = k
		t = o
		goto g
	}
	if K == 0 {
		s = k
		t = o
		goto g
	}
	ap = 1
	aq = k + ap
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	if ar != 0 {
		H = H + ap
		k = aq
		K = K + -1
		o = ar
		goto U
	}
	s = aq
	t = 0
g:
	as = s
	at = t & 255
	goto r
s:
	L = f + 1
	l = au
	N = 8
	q = av
V:
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if q&255 != aw {
		w = l
		x = q
		goto h
	}
	if aw == 0 {
		w = l
		x = q
		goto h
	}
	if N == 0 {
		w = l
		x = q
		goto h
	}
	ax = 1
	ay = l + ax
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	if az != 0 {
		L = L + ax
		l = ay
		N = N + -1
		q = az
		goto V
	}
	w = ay
	x = 0
h:
	aA = w
	aB = x & 255
	goto t
u:
	O = f + 1
	n = aC
	P = 10
	r = aD
W:
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if r&255 != aE {
		y = n
		z = r
		goto i
	}
	if aE == 0 {
		y = n
		z = r
		goto i
	}
	if P == 0 {
		y = n
		z = r
		goto i
	}
	aF = 1
	aG = n + aF
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	if aH != 0 {
		O = O + aF
		n = aG
		P = P + -1
		r = aH
		goto W
	}
	y = aG
	z = 0
i:
	aI = y
	aJ = z & 255
	goto v
w:
	aL = bS
	goto x
a:
	dR = i(m.ExcTag)
	d2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	dS = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < dS {
		goto X
	}
	dT = *I(p.Add(a, v(u(b))+16))
	dU = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, dT, dU&2147483647)
	a = m.M
X:
	{
		m.ExcTag = u(dR)
		m.ExcVals[0] = v(d2)
		m.ExcPending = 1
	}
	goto b
y:
	aN = b0
	goto z
A:
	aP = b9
	goto B
j:
	cX = *I(p.Add(a, u(c)))
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(cX)), 276, 4)))
	bf = m.T0[cY].(func(*base.Module, i) i)(m, c)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 4)))
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(c0)), 28, 4)))
	c2 = m.T0[c1].(func(*base.Module, i) i)(m, bf)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if c2 != 0 {
		goto Y
	}
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(c4)), 280, 4)))
	bg = m.T0[c5].(func(*base.Module, i) i)(m, d)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 4)))
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(c7)), 28, 4)))
	c9 = m.T0[c8].(func(*base.Module, i) i)(m, bg)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if c9 != 0 {
		goto Z
	}
	db = *I(p.Add(a, u(d)))
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(db)), 280, 4)))
	bh = m.T0[dc].(func(*base.Module, i) i)(m, d)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	de = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 4)))
	df = *I(p.Add(a, base.MemoryEA(m, v(u(de)), 32, 4)))
	m.T0[df].(func(*base.Module, i))(m, bh)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
Z:
	dh = *I(p.Add(a, u(c)))
	di = *I(p.Add(a, base.MemoryEA(m, v(u(dh)), 276, 4)))
	dj = m.T0[di].(func(*base.Module, i) i)(m, c)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = *I(p.Add(a, u(d)))
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(dl)), 284, 4)))
	dn = m.T0[dm].(func(*base.Module, i, i) i)(m, d, dj)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
Y:
	if l3 == 0 {
		goto c
	}
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(dp)), 200, 4)))
	dr = m.T0[dq].(func(*base.Module, i) i)(m, d)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if ag|dr != 0 {
		goto c
	}
	dt = *I(p.Add(a, u(c)))
	du = *I(p.Add(a, base.MemoryEA(m, v(u(dt+-48)), 0, 4)))
	bi = c + du
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 4)))
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(dv)), 20, 4)))
	ab = m.T0[dw].(func(*base.Module, i) i)(m, bi)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	dz = i(*S(p.Add(a, base.MemoryEA(m, v(u(ab)), 11, 1))))
	if dz < 0 {
		goto aa
	}
	bj = ab
ab:
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 52, 4)))
	bk = dA & 1023
	if bk != 0 {
		goto ac
	}
	ae = 0
ad:
	if ae != 0 {
		goto ae
	}
	Fn58989(m, 206040, 517148, 1816)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto O
C:
	cx = *I(p.Add(a, u(c)))
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(cx+-48)), 0, 4)))
	a2 = c + cy
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4)))
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(cz)), 20, 4)))
	X = m.T0[cA].(func(*base.Module, i) i)(m, a2)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = i(*S(p.Add(a, base.MemoryEA(m, v(u(X)), 11, 1))))
	cD = *I(p.Add(a, u(X)))
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(cE+-148)), 0, 4)))
	a3 = l1 + cF
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(cG)), 112, 4)))
	Y = m.T0[cH].(func(*base.Module, i) i)(m, a3)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	if a4 == a5 {
		goto f
	}
	if cC < 0 {
		goto af
	}
	a6 = X
ag:
	h = a4
ah:
	cJ = 0
	a7 = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	a8 = Z + 32
	if Z != 0 {
		goto ai
	}
	a9 = cJ
aj:
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 32, 4)))
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(cK+-48)), 0, 4)))
	ba = a9 + cL
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 4)))
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(cM)), 20, 4)))
	aa = m.T0[cN].(func(*base.Module, i) i)(m, ba)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	cQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(aa)), 11, 1))))
	if cQ < 0 {
		goto ak
	}
	bb = aa
al:
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 112, 4)))
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(cR)), 32, 4)))
	cT = m.T0[cS].(func(*base.Module, i, i, i) i)(m, a7, bb, a6)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if cT == 0 {
		d = a8
		goto j
	}
	bc = h + 4
	C = *I(p.Add(a, v(u(Y))+4))
	cV = base.B2i32(h == C)
	if h == C {
		goto am
	}
	bd = bc
an:
	if h == C {
		goto ao
	}
	be = bc
ap:
	if be != a5 {
		h = bd
		goto ah
	}
	goto f
D:
	aT = ce
	goto E
G:
	aW = aV
	goto H
I:
	aY = cq
	goto J
K:
	a0 = g
	goto L
M:
	a1 = A
	goto N
af:
	a6 = cD
	goto ag
ai:
	a9 = a8
	goto aj
ak:
	bb = cP
	goto al
am:
	bd = h
	goto an
ao:
	be = C
	goto ap
aa:
	bj = dy
	goto ab
ac:
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 64, 4)))
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 76, 4)))
	D = dC
	bl = bk
	bm = 0
	ac = dB
aq:
	dD = Fn9471(m, D, bj)
	a = m.M
	if dD != 0 {
		goto ar
	}
	ad = ac
as:
	dE = Fn9478(m, D)
	a = m.M
	bn = bl + -1
	if bn != 0 {
		D = D + dE + 1
		bl = bn
		bm = ad
		ac = ac + 24
		goto aq
	}
	ae = ad
	goto ad
ar:
	ad = bm
	goto as
ae:
	dG = *I(p.Add(a, u(d)))
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(dG)), 280, 4)))
	dI = m.T0[dH].(func(*base.Module, i) i)(m, d)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	af = Fn11138(m, b+4, 124234)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 16, 4)))
	dM = Fn46345(m, dI, af, dL)
	a = m.M
	dN = m.ExcPending
	if dN == 0 {
		goto T
	}
	dO = i(m.ExcTag)
	d1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	dP = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < dP {
		goto at
	}
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	Fn9058(m, dQ)
	a = m.M
at:
	{
		m.ExcTag = u(dO)
		m.ExcVals[0] = v(d1)
		m.ExcPending = 1
	}
	goto a
P:
	bp = E
	goto Q
R:
	bq = e
	goto S
}
func Fn54172(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var Q, b, R, T, c, U, V, W, d, X, E, Y, Z, aa, ab, ac i
	var ad, ae, af, ag, ah, F, ai, aj, y, ak, al, am, G, an, ao, e i
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, f, aA, g, aB, aC i
	var aD, aE, aF, aG, aH, aI, h, aJ, aK, aL, aM, aN, aO, aP, aQ, k i
	var aR, aS, aT, aU, aV, aW, aX, aY, l, aZ, a0, a1, a2, a3, a4, a5 i
	var a6, H, w, z, A, K, L, a7, N, B, n, a8, O, a9, ba, bb i
	var bc, bd, be, bf, bg, bh, bi, x, bj, o, bk, bl, bm, bn, bo, bp i
	var bq, br, bs, bt, bu, bv, bw, q, bx, by, bz, bA, bB, bC, bD, bE i
	var bF, bG, C, bH, r, bI, bJ, bK, bL, bM, bN, s, bO, bP, bQ, bR i
	var bS, bT, bU, bV, bW, bX, t, bY, bZ, b0, b1, b2, b3, b4, b5, b6 i
	var b7, b8, b9, P, ca, cb, cc, cd, ce, cf, cg, D, ch, ci, cj i
	var ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy j
	_, _, _, _, _, _, _, _, _ = aC, aK, aS, a0, ba, by, bJ, bP, bZ
	Q = m.G0
	b = Q - 16
	m.G0 = b
	R = Fn53374(m, l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	c = Fn46438(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if l1 == 0 {
		goto d
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V+-48)), 0, 4)))
	d = Fn11138(m, b+4, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	E = c + W
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 24, 4)))
	m.T0[Z].(func(*base.Module, i, i))(m, E, d)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto g
	}
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < ae {
		goto d
	}
	af = *I(p.Add(a, u(d)))
	Fn9058(m, af)
	a = m.M
d:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag+-48)), 0, 4)))
	F = c + ah
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 20, 4)))
	y = m.T0[aj].(func(*base.Module, i) i)(m, F)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if am < 0 {
		goto h
	}
	G = y
i:
	an = Fn54125(m, G, 0, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		D = 1
		goto e
	}
	e = Fn11138(m, b+4, 11153792)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *I(p.Add(a, u(c)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 88, 4)))
	m.T0[ar].(func(*base.Module, i, i))(m, c, e)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto j
	}
	aw = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aw {
		goto k
	}
	ax = *I(p.Add(a, u(e)))
	Fn9058(m, ax)
	a = m.M
k:
	ay = *I(p.Add(a, u(c)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 76, 4)))
	f = m.T0[az].(func(*base.Module, i) i)(m, c)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	g = Fn11138(m, b+4, 459957)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = Fn46345(m, f, g, l2)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto l
	}
	aH = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aH {
		goto m
	}
	aI = *I(p.Add(a, u(g)))
	Fn9058(m, aI)
	a = m.M
m:
	h = Fn11138(m, b+4, 140802)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = Fn46345(m, f, h, l3)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto n
	}
	aP = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < aP {
		goto o
	}
	aQ = *I(p.Add(a, u(h)))
	Fn9058(m, aQ)
	a = m.M
o:
	k = Fn11138(m, b+4, 283266)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = Fn46345(m, f, k, 80413)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto p
	}
	aX = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aX {
		goto q
	}
	aY = *I(p.Add(a, u(k)))
	Fn9058(m, aY)
	a = m.M
q:
	l = Fn11138(m, b+4, 283403)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = Fn46345(m, f, l, 1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto r
	}
	a5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < a5 {
		goto s
	}
	a6 = *I(p.Add(a, u(l)))
	Fn9058(m, a6)
	a = m.M
s:
	if u(l2+50800016) < 50800000 {
		B = 1
		goto f
	}
	H = 0
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	if w == H {
		B = H
		goto f
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	A = *I(p.Add(a, u(w)))
	if z != A {
		goto t
	}
	N = 0
u:
	B = N
f:
	n = Fn11138(m, b+4, 375309)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if B != 0 {
		goto v
	}
	O = l5
w:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(O<<2)), 11153744, 4)))
	ba = Fn27220(m, f, n, a9)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto x
	}
	bf = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < bf {
		goto y
	}
	bg = *I(p.Add(a, u(n)))
	Fn9058(m, bg)
	a = m.M
y:
	bh = *I(p.Add(a, u(c)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 100, 4)))
	x = m.T0[bi].(func(*base.Module, i) i)(m, c)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	o = Fn11138(m, b+4, l4)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 20, 4)))
	m.T0[bm].(func(*base.Module, i, i))(m, x, o)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto z
	}
	br = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < br {
		goto A
	}
	bs = *I(p.Add(a, u(o)))
	Fn9058(m, bs)
	a = m.M
A:
	bt = *I(p.Add(a, u(x)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 28, 4)))
	bv = m.T0[bu].(func(*base.Module, i) i)(m, x)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	q = Fn11138(m, b+4, 459957)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = Fn46345(m, bv, q, l2)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto B
	}
	bD = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < bD {
		goto C
	}
	bE = *I(p.Add(a, u(q)))
	Fn9058(m, bE)
	a = m.M
C:
	bF = *I(p.Add(a, u(c)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 64, 4)))
	C = m.T0[bG].(func(*base.Module, i) i)(m, c)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if l3&8192 != 0 {
		goto D
	}
	r = Fn11138(m, b+4, 263085)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = Fn27220(m, C, r, 862720)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto E
	}
	bW = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < bW {
		goto c
	}
	bX = *I(p.Add(a, u(r)))
	Fn9058(m, bX)
	a = m.M
c:
	t = Fn11138(m, b+4, 11153776)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	cv = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 96, 8)))
	bZ = Fn27204(m, C, t, cv)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto F
	}
	b4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < b4 {
		goto G
	}
	b5 = *I(p.Add(a, u(t)))
	Fn9058(m, b5)
	a = m.M
G:
	b6 = Fn46987(m, l0, c)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if b6 != 0 {
		D = 1
		goto e
	}
	b8 = *I(p.Add(a, u(c)))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(b8+-48)), 0, 4)))
	P = c + b9
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 12, 4)))
	cx = m.T0[cb].(func(*base.Module, i) j)(m, P)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 8))) = cx
	D = 0
e:
	ch = *I(p.Add(a, u(c)))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(ch)), 8, 4)))
	m.T0[ci].(func(*base.Module, i))(m, c)
	a = m.M
	cj = m.ExcPending
	if cj == 0 {
		m.G0 = b + 16
		return D
	}
b:
	return 0
a:
	cd = i(m.ExcTag)
	cy = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 8, 4)))
	m.T0[cf].(func(*base.Module, i))(m, c)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto b
	}
	{
		m.ExcTag = u(cd)
		m.ExcVals[0] = v(cy)
		m.ExcPending = 1
	}
	goto b
g:
	ab = i(m.ExcTag)
	ck = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < ac {
		goto H
	}
	ad = *I(p.Add(a, u(d)))
	Fn9058(m, ad)
	a = m.M
H:
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(ck)
		m.ExcPending = 1
	}
	goto a
h:
	G = al
	goto i
j:
	at = i(m.ExcTag)
	cl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	au = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < au {
		goto I
	}
	av = *I(p.Add(a, u(e)))
	Fn9058(m, av)
	a = m.M
I:
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(cl)
		m.ExcPending = 1
	}
	goto a
l:
	aE = i(m.ExcTag)
	cm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aF {
		goto J
	}
	aG = *I(p.Add(a, u(g)))
	Fn9058(m, aG)
	a = m.M
J:
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(cm)
		m.ExcPending = 1
	}
	goto a
n:
	aM = i(m.ExcTag)
	cn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aN = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < aN {
		goto K
	}
	aO = *I(p.Add(a, u(h)))
	Fn9058(m, aO)
	a = m.M
K:
	{
		m.ExcTag = u(aM)
		m.ExcVals[0] = v(cn)
		m.ExcPending = 1
	}
	goto a
p:
	aU = i(m.ExcTag)
	co = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aV = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aV {
		goto L
	}
	aW = *I(p.Add(a, u(k)))
	Fn9058(m, aW)
	a = m.M
L:
	{
		m.ExcTag = u(aU)
		m.ExcVals[0] = v(co)
		m.ExcPending = 1
	}
	goto a
r:
	a2 = i(m.ExcTag)
	cp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < a3 {
		goto M
	}
	a4 = *I(p.Add(a, u(l)))
	Fn9058(m, a4)
	a = m.M
M:
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(cp)
		m.ExcPending = 1
	}
	goto a
t:
	K = Fn9494(m, A, l2, (z-A)>>2)
	a = m.M
	if K != 0 {
		goto N
	}
	L = z
O:
	a7 = *I(p.Add(a, v(u(w))+4))
	N = base.B2i32(L != a7)
	goto u
N:
	L = K
	goto O
x:
	bc = i(m.ExcTag)
	cq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bd = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < bd {
		goto P
	}
	be = *I(p.Add(a, u(n)))
	Fn9058(m, be)
	a = m.M
P:
	{
		m.ExcTag = u(bc)
		m.ExcVals[0] = v(cq)
		m.ExcPending = 1
	}
	goto a
v:
	O = 3
	goto w
z:
	bo = i(m.ExcTag)
	cr = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bp = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < bp {
		goto Q
	}
	bq = *I(p.Add(a, u(o)))
	Fn9058(m, bq)
	a = m.M
Q:
	{
		m.ExcTag = u(bo)
		m.ExcVals[0] = v(cr)
		m.ExcPending = 1
	}
	goto a
B:
	bA = i(m.ExcTag)
	cs = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bB = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < bB {
		goto R
	}
	bC = *I(p.Add(a, u(q)))
	Fn9058(m, bC)
	a = m.M
R:
	{
		m.ExcTag = u(bA)
		m.ExcVals[0] = v(cs)
		m.ExcPending = 1
	}
	goto a
D:
	s = Fn11138(m, b+4, 263085)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = Fn27220(m, C, s, 758812)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto S
	}
	bU = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < bU {
		goto c
	}
	bV = *I(p.Add(a, u(s)))
	Fn9058(m, bV)
	a = m.M
	goto c
E:
	bL = i(m.ExcTag)
	ct = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bM = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < bM {
		goto T
	}
	bN = *I(p.Add(a, u(r)))
	Fn9058(m, bN)
	a = m.M
T:
	{
		m.ExcTag = u(bL)
		m.ExcVals[0] = v(ct)
		m.ExcPending = 1
	}
	goto a
S:
	bR = i(m.ExcTag)
	cu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bS = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < bS {
		goto U
	}
	bT = *I(p.Add(a, u(s)))
	Fn9058(m, bT)
	a = m.M
U:
	{
		m.ExcTag = u(bR)
		m.ExcVals[0] = v(cu)
		m.ExcPending = 1
	}
	goto a
F:
	b1 = i(m.ExcTag)
	cw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	b2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < b2 {
		goto V
	}
	b3 = *I(p.Add(a, u(t)))
	Fn9058(m, b3)
	a = m.M
V:
	{
		m.ExcTag = u(b1)
		m.ExcVals[0] = v(cw)
		m.ExcPending = 1
	}
	goto a
}
func Fn54222(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, O, b, P, c, Q, R, T, U, V, W, X, Y, Z, q, d i
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, e, f, ak, al, am, r i
	var g, an, ao, ap, aq, ar, as, at, au, s, av, aw, t, ax, ay, w i
	var az, aA, aB, x, aC, aD, y, aE, aF, z, aG, aH, aI, A, aJ, aK i
	var C, h, aL, aM, aN, D, k, aO, aP, aQ, aR, aS, aT, aU, aV, aW i
	var aX, aY, aZ, a0, E, a1, a2, F, a3, a4, G, a5, a6, a7, H, a8 i
	var a9, ba, n, bb, bc, K, bd, be, bf, bg, bh, bi, bj, bk, bl, bm i
	var bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC i
	var bD, l, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR i
	var bS, bT i
	var L, bU, N, bV, bW, bX, bY, bZ, b0, b1, b2, b3 j
	_, _, _, _ = bm, bo, bE, bG
	o = 0
	L = 0
	O = m.G0
	b = O - 160
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b+152)), 0, 4))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 8))) = L
	*I(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 4))) = o
	*J(p.Add(a, v(u(b))+128)) = L
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = Fn9646(m, b+40, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto e
	}
	Fn54115(m, c, b+144, b+128)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto h
	}
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < X {
		goto i
	}
	Y = *I(p.Add(a, u(c)))
	Z = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, Y, Z&2147483647)
	a = m.M
i:
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b+120)), 0, 4))) = q
	N = 0
	*J(p.Add(a, v(u(b))+112)) = N
	*I(p.Add(a, base.MemoryEA(m, v(u(b+104)), 0, 4))) = q
	*J(p.Add(a, v(u(b))+96)) = N
	d = Fn9646(m, b+40, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	Fn54115(m, d, b+112, b+96)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto j
	}
	ag = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < ag {
		goto k
	}
	ah = *I(p.Add(a, u(d)))
	ai = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, ah, ai&2147483647)
	a = m.M
k:
	aj = m.G1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(aj+384)), 0, 4)))
	*I(p.Add(a, v(u(b))+92)) = 0
	*I(p.Add(a, v(u(b))+88)) = e
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1028, 4)))
	*I(p.Add(a, v(u(b))+40)) = f
	base.MemoryFill(m, b+44, i(0), i(40))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 184, 4)))
	*I(p.Add(a, v(u(b))+84)) = ak
	*I(p.Add(a, v(u(f))+184)) = b + 40
	*I(p.Add(a, v(u(b))+36)) = 0
	al = *I(p.Add(a, v(u(b))+144))
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 155, 1))))
	if am < 0 {
		goto l
	}
	r = b + 144
m:
	g = Fn11138(m, b+24, r)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = Fn46840(m, f, g, b+36)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto n
	}
	at = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < at {
		goto o
	}
	au = *I(p.Add(a, u(g)))
	Fn9058(m, au)
	a = m.M
o:
	if ao != 0 {
		l = 0
		goto c
	}
	s = 0
	av = *I(p.Add(a, v(u(b))+112))
	aw = i(*S(p.Add(a, v(u(b))+123)))
	if aw < s {
		goto p
	}
	t = b + 112
q:
	ax = *I(p.Add(a, v(u(b))+96))
	ay = i(*S(p.Add(a, v(u(b))+107)))
	if ay < 0 {
		goto r
	}
	w = b + 96
s:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1500, 4)))
	aA = Fn46534(m, e, 4, t, w, 0, az, 1, b+20)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		l = s
		goto c
	}
	x = 0
	aC = *I(p.Add(a, v(u(b))+144))
	aD = i(*S(p.Add(a, v(u(b))+155)))
	if aD < x {
		goto t
	}
	y = b + 144
u:
	aE = *I(p.Add(a, v(u(b))+128))
	aF = i(*S(p.Add(a, v(u(b))+139)))
	if aF < 0 {
		goto v
	}
	z = b + 128
w:
	aG = *I(p.Add(a, v(u(e))+1500))
	aH = Fn46534(m, e, 4, y, z, 0, aG, 1, b+16)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		l = x
		goto c
	}
	A = 0
	*I(p.Add(a, v(u(b))+12)) = A
	aJ = *I(p.Add(a, v(u(b))+112))
	aK = i(*S(p.Add(a, v(u(b))+123)))
	if aK < A {
		goto x
	}
	C = b + 112
y:
	h = Fn11138(m, b+24, C)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *I(p.Add(a, v(u(b))+96))
	aN = i(*S(p.Add(a, v(u(b))+107)))
	if aN < 0 {
		goto z
	}
	D = b + 96
A:
	k = Fn11138(m, b, D)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto f
	}
	aP = Fn46958(m, f, h, k, b+12)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto B
	}
	aX = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aX {
		goto C
	}
	aY = *I(p.Add(a, u(k)))
	Fn9058(m, aY)
	a = m.M
C:
	aZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < aZ {
		goto D
	}
	a0 = *I(p.Add(a, u(h)))
	Fn9058(m, a0)
	a = m.M
D:
	if aP != 0 {
		l = 0
		goto c
	}
	E = *I(p.Add(a, v(u(b))+12))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1+-148)), 0, 4)))
	F = *I(p.Add(a, v(u(b))+36))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3+-48)), 0, 4)))
	G = F + a4
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 12, 4)))
	bZ = m.T0[a6].(func(*base.Module, i) j)(m, G)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	H = E + a2
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 52, 4)))
	m.T0[a9].(func(*base.Module, i, j))(m, H, bZ)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if n == 0 {
		goto d
	}
	if u(n+51200015) < 399999 {
		goto d
	}
	bb = *I(p.Add(a, base.MemoryEA(m, 0, 18408332, 4)))
	if n == bb {
		goto d
	}
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	if bc&128 != 0 {
		goto d
	}
	K = Fn53405(m, n)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	b0 = *J(p.Add(a, v(u(l0))+40))
	be = *I(p.Add(a, v(u(l0))+20))
	bf = Fn54135(m, b0, 0, be, K)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf == 10 {
		goto E
	}
	Fn58989(m, 0, 517148, 6826)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bE = Fn46843(m, b+40)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto g
	}
	bG = Fn46335(m, b+88)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto g
	}
	bI = i(*S(p.Add(a, v(u(b))+107)))
	if -1 < bI {
		goto F
	}
	bJ = *I(p.Add(a, v(u(b))+96))
	bK = *I(p.Add(a, v(u(b))+104))
	Fn9018(m, bJ, bK&2147483647)
	a = m.M
F:
	bL = i(*S(p.Add(a, v(u(b))+123)))
	if -1 < bL {
		goto G
	}
	bM = *I(p.Add(a, v(u(b))+112))
	bN = *I(p.Add(a, v(u(b))+120))
	Fn9018(m, bM, bN&2147483647)
	a = m.M
G:
	bO = i(*S(p.Add(a, v(u(b))+139)))
	if -1 < bO {
		goto H
	}
	bP = *I(p.Add(a, v(u(b))+128))
	bQ = *I(p.Add(a, v(u(b))+136))
	Fn9018(m, bP, bQ&2147483647)
	a = m.M
H:
	bR = i(*S(p.Add(a, v(u(b))+155)))
	if -1 < bR {
		goto I
	}
	bS = *I(p.Add(a, v(u(b))+144))
	bT = *I(p.Add(a, v(u(b))+152))
	Fn9018(m, bS, bT&2147483647)
	a = m.M
I:
	m.G0 = b + 160
	return l
J:
	l = bj ^ 1
	goto c
e:
	bx = i(m.ExcTag)
	b3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	by = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 139, 1))))
	if -1 < by {
		goto K
	}
	bz = *I(p.Add(a, v(u(b))+128))
	bA = *I(p.Add(a, v(u(b))+136))
	Fn9018(m, bz, bA&2147483647)
	a = m.M
K:
	bB = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 155, 1))))
	if -1 < bB {
		goto L
	}
	bC = *I(p.Add(a, v(u(b))+144))
	bD = *I(p.Add(a, v(u(b))+152))
	Fn9018(m, bC, bD&2147483647)
	a = m.M
L:
	{
		m.ExcTag = u(bx)
		m.ExcVals[0] = v(b3)
		m.ExcPending = 1
	}
g:
	return 0
h:
	T = i(m.ExcTag)
	bU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < U {
		goto M
	}
	V = *I(p.Add(a, u(c)))
	W = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, V, W&2147483647)
	a = m.M
M:
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(bU)
		m.ExcPending = 1
	}
	goto e
b:
	bq = i(m.ExcTag)
	b2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	br = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 107, 1))))
	if -1 < br {
		goto N
	}
	bs = *I(p.Add(a, v(u(b))+96))
	bt = *I(p.Add(a, v(u(b))+104))
	Fn9018(m, bs, bt&2147483647)
	a = m.M
N:
	bu = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 123, 1))))
	if -1 < bu {
		goto O
	}
	bv = *I(p.Add(a, v(u(b))+112))
	bw = *I(p.Add(a, v(u(b))+120))
	Fn9018(m, bv, bw&2147483647)
	a = m.M
O:
	{
		m.ExcTag = u(bq)
		m.ExcVals[0] = v(b2)
		m.ExcPending = 1
	}
	goto e
j:
	ac = i(m.ExcTag)
	bV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < ad {
		goto P
	}
	ae = *I(p.Add(a, u(d)))
	af = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, ae, af&2147483647)
	a = m.M
P:
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(bV)
		m.ExcPending = 1
	}
	goto b
a:
	bl = i(m.ExcTag)
	b1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bm = Fn46843(m, b+40)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	bo = Fn46335(m, b+88)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	{
		m.ExcTag = u(bl)
		m.ExcVals[0] = v(b1)
		m.ExcPending = 1
	}
	goto b
l:
	r = al
	goto m
n:
	aq = i(m.ExcTag)
	bW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ar = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < ar {
		goto Q
	}
	as = *I(p.Add(a, u(g)))
	Fn9058(m, as)
	a = m.M
Q:
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(bW)
		m.ExcPending = 1
	}
	goto a
p:
	t = av
	goto q
r:
	w = ax
	goto s
t:
	y = aC
	goto u
v:
	z = aE
	goto w
x:
	C = aJ
	goto y
f:
	aU = i(m.ExcTag)
	bY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aV = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < aV {
		goto R
	}
	aW = *I(p.Add(a, u(h)))
	Fn9058(m, aW)
	a = m.M
R:
	{
		m.ExcTag = u(aU)
		m.ExcVals[0] = v(bY)
		m.ExcPending = 1
	}
	goto a
z:
	D = aM
	goto A
B:
	aR = i(m.ExcTag)
	bX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aS = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aS {
		goto S
	}
	aT = *I(p.Add(a, u(k)))
	Fn9058(m, aT)
	a = m.M
S:
	{
		m.ExcTag = u(aR)
		m.ExcVals[0] = v(bX)
		m.ExcPending = 1
	}
	goto f
d:
	bi = *I(p.Add(a, v(u(b))+12))
	bj = Fn46964(m, f, bi)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto J
E:
	Fn9058(m, K)
	a = m.M
	goto d
}
func Fn54463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var X, bb, d, e, c, C, bc, bd, be, o, bf, bg, bh, bi, bj, bk i
	var bl, bm, g, bn, bo, q, bp, h, bq, br, Y, bs, bt, Z, bu, l i
	var D, w, r, E, bv, bw, F, aa, ab, ac, ad, ae, G, af, bx, ag i
	var ah, ai, aj, x, K, by, bz, ak, bA, al, am, bB, y, an, ao, ap i
	var aq, L, bC, ar, as, at, au, z, N, bD, bE, av, bF, aw, ax, ay i
	var az, bG, bH, aA, aB, bI, bJ, bK, aC, bL, bM, bN, bO, bP, bQ, bR i
	var bS, bT, aD, aE, bU, bV, bW, aF, bX, bY, bZ, aG, O, b0, aH, aI i
	var aJ, aK, aL, P, aM, aN, b1, b2, b3, b4, Q, A, b5, R, b6, aO i
	var aP, b7, b8, aQ, b9, aR, ca, cb, cc, T, aS, U, s, cd, n, ce i
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu i
	var cv, cw, aT, cx, cy, t, cz, cA, aU, cB, cC, cD, aV, cE, aW, cF i
	var cG, cH, W, cI, cJ, aX, cK, aY, cL, cM, aZ, cN, cO, cP, cQ, cR i
	var cS, cT, cU, cV, cW, cX i
	var a0, a1, cY, f, a2, a3, a4, a5, a6, a7, a8, cZ, c0, c1, a9, ba j
	var c2 j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bs, bI, b6, ce, cg, ci, ck, cm, co, cq, cs, cv, cN, cR, cV
	X = l1
	bb = m.G0
	d = bb - 320
	m.G0 = d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 184, 4)))
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 42, 1))))
	bc = base.B2i32(C < 0)
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 4)))
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(bd)), 48, 1))))
	if bc != be&1 {
		goto n
	}
	o = *I(p.Add(a, v(u(e))+64))
	bf = i(*B(p.Add(a, v(u(c))+40)))
	bg = i(*B(p.Add(a, v(u(c))+41)))
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 46, 1))))
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 47, 1))))
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 54, 1))))
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 55, 1))))
	bl = *I(p.Add(a, base.MemoryEA(m, 0, 18406540, 4)))
	bm = i(*B(p.Add(a, v(u(e))+23)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 1100, 4)))
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(g<<2)), 14862257, 1))))
	if bn != 1 {
		goto o
	}
	*I(p.Add(a, v(u(l4))+1100)) = 1
o:
	bo = *I(p.Add(a, k[60]))
	q = Fn53701(m, bl+bm*9120)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 184, 4)))
	bq = 0
	br = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427051, 1))))
	if br&2 == bq {
		goto i
	}
	Y = 0
	bs = 18451000
	a0 = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, Y, i(18451000), 8)))))
	a1 = a0 + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, Y, i(18451000), 8))), v(a1))
	cY = *J(p.Add(a, base.MemoryEA(m, 0, 18451008, 8)))
	if a0 < cY {
		goto i
	}
	*J(p.Add(a, k[63])) = a1
i:
	bt = 0
	Z = *I(p.Add(a, k[60]))
	if Z == bt {
		goto p
	}
	base.MemoryCopy(m, h, c, Z)
p:
	if l0 != 0 {
		goto q
	}
	Fn53830(m, e, 0)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
q:
	l = *I(p.Add(a, v(u(l2))+4))
	D = 0
	w = *I(p.Add(a, k[60]))
	r = D - w
	E = r & l
	bv = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 42, 1))))
	if bv < D {
		goto r
	}
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+-6)), 0, 1))))
	if bw&15 != 0 {
		ag = l
		ah = D
		goto s
	}
	F = l
	aa = 0
t:
	ab = i(*H(p.Add(a, base.MemoryEA(m, v(u(F+-2)), 0, 2))))
	ac = 8
	ad = (ab<<(uint(ac)%32) | i(u(ab)>>(uint(ac)%32))) & 65535
	ae = F&r + ad
	if ad != 0 {
		goto u
	}
	G = 0
v:
	af = aa + -1
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae+-6)), 0, 1))))
	if bx&15 == 0 {
		F = G
		aa = af
		goto t
	}
	ag = G
	ah = af
s:
	ai = w + E + -10
	aj = ah
	x = ai
	K = ai
w:
	by = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+1)), 0, 1))))
	ak = K&r + by<<8 + bz
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak+-6)), 0, 1))))
	al = aj + bA&15
	am = -2
	if ag != ak {
		aj = al
		x = x + am
		K = K + am
		goto w
	}
	ay = al
x:
	az = ay + -1
	bG = *I(p.Add(a, v(u(l3))+20))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 48, 4)))
	aA = i(*H(p.Add(a, v(u(c))+24)))
	aB = 8
	bI = Fn57721(m, e, l4, bH&1, (aA<<(uint(aB)%32)|i(u(aA)>>(uint(aB)%32)))&65535)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 42, 1))))
	if bK < 0 {
		goto y
	}
	aC = 101
z:
	Fn57724(m, e, q, h+aC, l3, l4)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 32, 4)))
	if bM&576 == 64 {
		goto c
	}
	bN = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 2))))
	if bN != 0 {
		goto c
	}
	bO = *I(p.Add(a, v(u(l3))+20))
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(bO)), 49, 1))))
	if bP&1 != 0 {
		goto c
	}
	bQ = *I(p.Add(a, v(u(e))+184))
	f = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 56, 8)))
	a2 = 56
	a3 = 65280
	a4 = 40
	a5 = 16711680
	a6 = 24
	a7 = 4278190080
	a8 = 8
	Fn57542(m, bQ+56, f<<(uint(a2)%64)|f&a3<<(uint(a4)%64)|(f&a5<<(uint(a6)%64)|f&a7<<(uint(a8)%64))|(j(v(f)>>(uint(a8)%64))&a7|j(v(f)>>(uint(a6)%64))&a5|(j(v(f)>>(uint(a4)%64))&a3|j(v(f)>>(uint(a2)%64)))), l4)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
c:
	bS = 0
	bT = i(*B(p.Add(a, k[64])))
	aD = base.B2i32(o != bS) & bT
	if aD != 1 {
		goto A
	}
	aE = *I(p.Add(a, v(u(l4))+1100))
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(aE<<2+g)), 14862256, 1))))
	if bU != 1 {
		goto B
	}
	*I(p.Add(a, v(u(l4))+1100)) = g
B:
	if g != 2 {
		goto d
	}
	if aE != 2 {
		goto d
	}
	bV = i(*B(p.Add(a, v(u(l4))+1090)))
	if bV != 1 {
		goto j
	}
	bW = *I(p.Add(a, v(u(l4))+1092))
	Fn57557(m, 18416520, bW)
	a = m.M
	aF = 0
	*I(p.Add(a, v(u(l4))+1092)) = aF
	*B(p.Add(a, v(u(l4))+1090)) = b(aF)
	bX = *I(p.Add(a, v(u(l4))+1100))
	if bX != 2 {
		goto j
	}
	*I(p.Add(a, v(u(l4))+1100)) = 0
j:
	*I(p.Add(a, v(u(l4))+1100)) = 2
d:
	bY = Fn57753(m, e+64, c, l3, X, l4)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if bY != 0 {
		goto k
	}
	cZ = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 38, 8)))
	*J(p.Add(a, v(u(c))+38)) = cZ
	aG = 46
	c0 = *J(p.Add(a, base.MemoryEA(m, v(u(h+aG)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aG)), 0, 8))) = c0
	O = 0
	b0 = *I(p.Add(a, k[60]))
	aH = b0 + -102
	if aH == O {
		t = O
		goto e
	}
	aI = 94
	base.MemoryCopy(m, c+aI, h+aI, aH)
	t = O
e:
	cz = i(*B(p.Add(a, v(u(q))+21)))
	if cz == 5 {
		goto C
	}
	Fn53643(m, q)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	aU = *I(p.Add(a, v(u(l4))+1100))
	cB = i(*B(p.Add(a, base.MemoryEA(m, v(u(aU<<2+g)), 14862256, 1))))
	if cB != 1 {
		goto D
	}
	*I(p.Add(a, v(u(l4))+1100)) = g
D:
	if g != 2 {
		goto l
	}
	if aU != 2 {
		goto l
	}
	cC = i(*B(p.Add(a, v(u(l4))+1090)))
	if cC != 1 {
		goto m
	}
	cD = *I(p.Add(a, v(u(l4))+1092))
	Fn57557(m, 18416520, cD)
	a = m.M
	aV = 0
	*I(p.Add(a, v(u(l4))+1092)) = aV
	*B(p.Add(a, v(u(l4))+1090)) = b(aV)
	cE = *I(p.Add(a, v(u(l4))+1100))
	if cE != 2 {
		goto m
	}
	*I(p.Add(a, v(u(l4))+1100)) = 0
m:
	*I(p.Add(a, v(u(l4))+1100)) = 2
l:
	if t == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 164, 4))) = 0
	if aD != 0 {
		goto g
	}
	if o != 0 {
		goto E
	}
	aW = 72
F:
	cF = Fn57547(m, l4, c, l3, aW, base.B2i32(o != 0), d+164)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if o == 0 {
		goto g
	}
	if cF == 0 {
		goto g
	}
	cH = *I(p.Add(a, v(u(d))+164))
	*B(p.Add(a, base.MemoryEA(m, v(u(cH)), 0, 1))) = b(X)
	W = *I(p.Add(a, v(u(l4))+552))
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 520, 4)))
	cJ = *I(p.Add(a, v(u(d))+164))
	aX = cJ - W + 1
	*I(p.Add(a, v(u(W))+520)) = aX
	cK = *I(p.Add(a, v(u(l4))+560))
	aY = -16777217
	*I(p.Add(a, v(u(l4))+560)) = cK - cI&aY + aX&aY
g:
	cL = 0
	cM = i(*B(p.Add(a, k[65])))
	if cM&4 == cL {
		goto f
	}
	aZ = 0
	cN = 18451096
	a9 = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, aZ, i(18451096), 8)))))
	ba = a9 + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, aZ, i(18451096), 8))), v(ba))
	c2 = *J(p.Add(a, base.MemoryEA(m, 0, 18451104, 8)))
	if a9 < c2 {
		goto f
	}
	*J(p.Add(a, k[66])) = ba
f:
	m.G0 = d + 320
	return t
G:
	cR = Fn59015(m, s)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	cT = Fn54442(m, d+12, 15117)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	cV = Fn59015(m, cT)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	Fn58989(m, 0, 507366, 1299)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn58989(m, 946559, 501420, 692)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn54441(m, e, l3)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	Fn58989(m, 0, 338796, 159)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
r:
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+-5)), 0, 1))))
	if bB&15 != 0 {
		ar = l
		as = 0
		goto H
	}
	y = l
	an = 0
I:
	ao = an + -1
	ap = i(*H(p.Add(a, base.MemoryEA(m, v(u(y+-2)), 0, 2))))
	aq = 8
	L = y&r + (w+-1)&(y+(ap<<(uint(aq)%32)|i(u(ap)>>(uint(aq)%32)))&65535)
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(L+-5)), 0, 1))))
	if bC&15 == 0 {
		y = L
		an = ao
		goto I
	}
	ar = L
	as = ao
H:
	at = w + E + -10
	au = as
	z = at
	N = at
J:
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+1)), 0, 1))))
	av = N&r + bD<<8 + bE
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(av+-5)), 0, 1))))
	aw = au + bF&15
	ax = -2
	if ar != av {
		au = aw
		z = z + ax
		N = N + ax
		goto J
	}
	ay = aw
	goto x
u:
	G = ae
	goto v
y:
	aC = 99
	goto z
k:
	if C < 0 {
		goto K
	}
	aJ = -137
L:
	aK = bo + aJ
	if C < 0 {
		goto M
	}
	aL = -125
N:
	P = bf<<8 | bg + aL - (bh<<8 | bi)
	aM = aK - (i(u(bk<<1|bj<<9+5)>>2) + P)
	if l0 != 0 {
		goto h
	}
	aN = *I(p.Add(a, v(u(l3))+20))
	b1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aN)), 49, 1))))
	if b1&128 != 0 {
		goto h
	}
	b2 = *I(p.Add(a, k[56]))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 84, 4)))
	if aN == b3 {
		goto h
	}
	Fn56963(m, e, q)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
h:
	if u(aK) < u(aM) {
		goto O
	}
	Q = aM
P:
	A = 0
	b5 = *I(p.Add(a, k[60]))
	R = i(*S(p.Add(a, v(u(c))+42)))
	b6 = base.B2i32(R < A)
	if R < A {
		goto Q
	}
	aO = -137
R:
	aP = b5 + aO
	b7 = i(*B(p.Add(a, v(u(c))+55)))
	b8 = i(*B(p.Add(a, v(u(c))+54)))
	if R < A {
		goto S
	}
	aQ = -125
T:
	b9 = i(*B(p.Add(a, v(u(c))+40)))
	aR = 8
	ca = i(*B(p.Add(a, v(u(c))+41)))
	cb = i(*B(p.Add(a, v(u(c))+46)))
	cc = i(*B(p.Add(a, v(u(c))+47)))
	T = aQ + (b9<<(uint(aR)%32) | ca) - (cb<<(uint(aR)%32) | cc)
	aS = aP - (i(u(b7<<1|b8<<9+5)>>2) + T)
	if u(aP) < u(aS) {
		goto U
	}
	U = aS
V:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 316, 4))) = U
	if P != T {
		goto W
	}
	if Q == U {
		goto X
	}
W:
	s = Fn52838(m, d+164, 1, 11855)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = 11150416
	n = s + 4
	ce = Fn9639(m, n, 1520939, 19)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto b
	}
	cg = Fn8123(m, n, P)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto b
	}
	ci = Fn9639(m, n, 1520923, 15)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto b
	}
	ck = Fn8123(m, n, T)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto b
	}
	cm = Fn9639(m, n, 1520635, 24)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto b
	}
	co = Fn8123(m, n, Q)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto b
	}
	cq = Fn9639(m, n, 1520616, 18)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto b
	}
	cs = Fn54464(m, s, d+316)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto b
	}
	goto G
A:
	if o == 0 {
		goto k
	}
	goto d
K:
	aJ = -132
	goto L
M:
	aL = -120
	goto N
O:
	Q = 0
	goto P
Q:
	aO = -132
	goto R
S:
	aQ = -120
	goto T
U:
	U = A
	goto V
X:
	aT = 1
	if az == 0 {
		t = aT
		goto e
	}
	cx = Fn57731(m, c, az)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l2))+4)) = cx
	t = aT
	goto e
b:
	cu = i(m.ExcTag)
	c1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	cv = Fn59015(m, s)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	{
		m.ExcTag = u(cu)
		m.ExcVals[0] = v(c1)
		m.ExcPending = 1
	}
	goto a
E:
	aW = 73
	goto F
}
func Fn55383(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var aW, c, C, aX, aY, aZ, a0, aa, ab, f, ac, a1, a2, ad, a3, ae i
	var af, a4, a5, a6, a7, ag, a8, a9, D, G, ba, bb, E, bc, O, bd i
	var be, ah, bf, P, Q, w, ai, aj, bg, bh, bi, ak, al, bj, bk, bl i
	var am, bm, bn, bo, an, bp, bq, br, bs, ao, bt, bu, R, x, ap, aq i
	var bv, bw, bx, ar, as, by, bz, bA, bB, at, bC, au, bD, bE, S, y i
	var av, aw, bF, bG, bH, ax, ay, bI, bJ, bK, bL, az, bM, bN, bO, aA i
	var bP, bQ, bR, T, bS, aB, bT, aC, K, bU, bV, aD, bW, z, bX, bY i
	var aE, bZ, aF, W, aG, b0, q, b1, L, X, aH, r, b2, aI, b3, d i
	var b4, aJ, b5, b6, b7, s, b8, N, Y, aK, t, b9, aL, ca, e, cb i
	var aM, cc, cd, ce, cf, aN, cg, ch i
	var F, A, aO, ci, Z, cj, ck, g, l, n, o, aP, aQ, aR, aS, aT j
	var aU, aV j
	_, _, _, _, _, _, _, _, _ = a1, a4, bg, bj, bv, by, bF, bI, cg
	aW = m.G0
	c = aW - 2192
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 2188, 4))) = 0
	base.MemoryFill(m, c+2096, i(0), i(63))
	F = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2168)), 0, 8))) = F
	*J(p.Add(a, v(u(c))+2160)) = F
	C = 0
	*I(p.Add(a, v(u(c))+2180)) = C
	aX = 1
	*B(p.Add(a, v(u(c))+2176)) = b(aX)
	*I(p.Add(a, v(u(c))+2092)) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1164)), 0, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1169)), 0, 8))) = F
	*B(p.Add(a, v(u(c))+1184)) = b(C)
	*I(p.Add(a, v(u(c))+1180)) = C
	*J(p.Add(a, v(u(c))+1156)) = F
	*I(p.Add(a, v(u(c))+1140)) = C
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aY)), 33, 1))))
	if aZ&16 != 0 {
		goto m
	}
	Fn58989(m, 1411711, 516019, 96)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cg = Fn53157(m, c)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto f
	}
	m.G0 = c + 2192
	return aN
a:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aa = 8
	ab = c + aa
	A = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8))) = A
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = f
	ac = c + 20
	*I(p.Add(a, u(ab))) = ac
	*J(p.Add(a, u(c))) = A
	*I(p.Add(a, v(u(c))+540)) = f
	*J(p.Add(a, v(u(c))+532)) = A
	*I(p.Add(a, v(u(c))+4)) = ac
	a1 = 12
	a2 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4)))))
	ad = 1
	a3 = a2 + ad
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4))), u(a3))
	ae = c + 552
	*J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8))) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(c+560)), 0, 4))) = f
	af = c + 564
	*I(p.Add(a, u(ae))) = af
	*J(p.Add(a, v(u(c))+544)) = A
	*I(p.Add(a, v(u(c))+1084)) = f
	*J(p.Add(a, v(u(c))+1076)) = A
	*I(p.Add(a, v(u(c))+548)) = af
	a4 = 556
	a5 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4)))))
	a6 = a5 + ad
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4))), u(a6))
	*I(p.Add(a, v(u(c))+1092)) = f
	*B(p.Add(a, v(u(c))+1090)) = b(f)
	*I(p.Add(a, v(u(c))+1104)) = f
	a7 = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(c))+2096)) = a7
	ag = l0 + aa
	a8 = *I(p.Add(a, u(l0)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 4)))
	D = a9
	G = f
n:
	ba = *I(p.Add(a, u(l0)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 4, 4)))
	if D != bb {
		goto o
	}
	W = 10
g:
	aG = *I(p.Add(a, u(l0)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aG)), 4, 4))) = b0
	q = *I(p.Add(a, v(u(l0))+8))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 44, 4)))
	L = q + b1
	X = 0
	aH = *I(p.Add(a, v(u(q))+20))
	if aH == X {
		d = X
		goto h
	}
	r = aH
p:
	if u(L) < u(r) {
		goto i
	}
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 40, 4)))
	if u(r+b2) < u(L) {
		goto i
	}
	d = r
h:
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	if L == d+b4 {
		goto b
	}
	aJ = L - d
	*I(p.Add(a, v(u(d))+40)) = aJ
	if q == d {
		goto b
	}
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	if aJ != b5 {
		goto b
	}
	Fn59057(m, q, d)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
b:
	Fn59059(m, q)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+4))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 44, 4)))
	N = s + b8
	Y = 0
	aK = *I(p.Add(a, v(u(s))+20))
	if aK == Y {
		e = Y
		goto j
	}
	t = aK
q:
	if u(N) < u(t) {
		goto k
	}
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	if u(t+b9) < u(N) {
		goto k
	}
	e = t
j:
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	if N == e+cb {
		goto c
	}
	aM = N - e
	*I(p.Add(a, v(u(e))+40)) = aM
	if s == e {
		goto c
	}
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	if aM != cc {
		goto c
	}
	Fn59057(m, s, e)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
c:
	Fn59059(m, s)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aN = W
	goto e
r:
	W = aF
	goto g
o:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	bc = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if bc != 0 {
		P = G
		goto l
	}
	O = *I(p.Add(a, k[67]))
	aO = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, O, i(64), 8)))))
	if -1 < aO {
		Z = aO
		goto s
	}
	ci = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, O, i(72), 8)))))
	Z = ci
s:
	cj = base.I64_div_u_s(Z, j(496))
	ck = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, O, i(2752), 8)))))
	if (base.B2i32(v(Z+cj<<4+12) <= v(ck))|G)&1 != 0 {
		P = G
		goto l
	}
	Fn55378(m, l0, D)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	ah = m.T0[be].(func(*base.Module, i) i)(m, l2)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if ah != 10 {
		aN = ah
		goto e
	}
	P = 1
l:
	Q = 1
	w = 0
	g = 0
	*J(p.Add(a, v(u(c))+544)) = g
	ai = c + 552
	*J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8))) = g
	*J(p.Add(a, v(u(c))+1120)) = g
	*B(p.Add(a, v(u(c))+1128)) = b(Q)
	*I(p.Add(a, v(u(c))+1084)) = w
	*J(p.Add(a, v(u(c))+1076)) = g
	aj = c + 564
	*I(p.Add(a, v(u(c))+548)) = aj
	*I(p.Add(a, base.MemoryEA(m, v(u(c+560)), 0, 4))) = w
	*I(p.Add(a, u(ai))) = aj
	bg = 556
	bh = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4)))))
	bi = bh + Q
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4))), u(bi))
	*J(p.Add(a, u(c))) = g
	ak = c + 8
	*J(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8))) = g
	*I(p.Add(a, v(u(c))+540)) = w
	*J(p.Add(a, v(u(c))+532)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = w
	al = c + 20
	*I(p.Add(a, v(u(c))+4)) = al
	*I(p.Add(a, u(ak))) = al
	bj = 12
	bk = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4)))))
	bl = bk + Q
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4))), u(bl))
	*J(p.Add(a, v(u(c))+1104)) = 12231
	*J(p.Add(a, v(u(c))+1096)) = g
	*H(p.Add(a, v(u(c))+1088)) = h(w)
	*B(p.Add(a, v(u(c))+1090)) = b(w)
	*I(p.Add(a, v(u(c))+1112)) = c
	Fn57559(m, c)
	a = m.M
	am = 0
	bm = *I(p.Add(a, v(u(l0))+12))
	Fn54413(m, c+1144, am, c+2096, bm, am)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+2172)) = c + 1144
	bo = *I(p.Add(a, v(u(l0))+12))
	an = 0
	Fn54348(m, bo, an, E, 12, 2, c+2096, an, 516019, 135, c)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = i(*B(p.Add(a, v(u(c))+2067)))
	if bq != 1 {
		goto t
	}
	Fn57561(m, c)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	Fn54401(m, c+1144, 1)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	ao = 0
	bt = *I(p.Add(a, v(u(l0))+12))
	Fn54413(m, c+1144, ao, c+2096, bt, ao)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+2172)) = c + 1144
	R = 1
	x = 0
	l = 0
	*J(p.Add(a, v(u(c))+544)) = l
	ap = c + 552
	*J(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8))) = l
	*J(p.Add(a, v(u(c))+1120)) = l
	*B(p.Add(a, v(u(c))+1128)) = b(R)
	*I(p.Add(a, v(u(c))+1084)) = x
	*J(p.Add(a, v(u(c))+1076)) = l
	aq = c + 564
	*I(p.Add(a, v(u(c))+548)) = aq
	*I(p.Add(a, base.MemoryEA(m, v(u(c+560)), 0, 4))) = x
	*I(p.Add(a, u(ap))) = aq
	bv = 556
	bw = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4)))))
	bx = bw + R
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4))), u(bx))
	*J(p.Add(a, u(c))) = l
	ar = c + 8
	*J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8))) = l
	*I(p.Add(a, v(u(c))+540)) = x
	*J(p.Add(a, v(u(c))+532)) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = x
	as = c + 20
	*I(p.Add(a, v(u(c))+4)) = as
	*I(p.Add(a, u(ar))) = as
	by = 12
	bz = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4)))))
	bA = bz + R
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4))), u(bA))
	*J(p.Add(a, v(u(c))+1104)) = 12231
	*J(p.Add(a, v(u(c))+1096)) = l
	*H(p.Add(a, v(u(c))+1088)) = h(x)
	*B(p.Add(a, v(u(c))+1090)) = b(x)
	*I(p.Add(a, v(u(c))+1112)) = c
	Fn57559(m, c)
	a = m.M
	bB = *I(p.Add(a, v(u(l0))+12))
	at = 0
	Fn54348(m, bB, at, E, 12, 33, c+2096, at, 516019, 152, c)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
t:
	au = Fn54364(m, 23, c+2096, c+2092, ag, E, c+2188, c+1140, 0, c)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if au != 1000 {
		T = au
		goto u
	}
	Fn57561(m, c)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	S = 1
	y = 0
	n = 0
	*J(p.Add(a, v(u(c))+544)) = n
	av = c + 552
	*J(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 8))) = n
	*J(p.Add(a, v(u(c))+1120)) = n
	*B(p.Add(a, v(u(c))+1128)) = b(S)
	*I(p.Add(a, v(u(c))+1084)) = y
	*J(p.Add(a, v(u(c))+1076)) = n
	aw = c + 564
	*I(p.Add(a, v(u(c))+548)) = aw
	*I(p.Add(a, base.MemoryEA(m, v(u(c+560)), 0, 4))) = y
	*I(p.Add(a, u(av))) = aw
	bF = 556
	bG = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4)))))
	bH = bG + S
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4))), u(bH))
	*J(p.Add(a, u(c))) = n
	ax = c + 8
	*J(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 8))) = n
	*I(p.Add(a, v(u(c))+540)) = y
	*J(p.Add(a, v(u(c))+532)) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = y
	ay = c + 20
	*I(p.Add(a, v(u(c))+4)) = ay
	*I(p.Add(a, u(ax))) = ay
	bI = 12
	bJ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4)))))
	bK = bJ + S
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4))), u(bK))
	*J(p.Add(a, v(u(c))+1104)) = 12231
	*J(p.Add(a, v(u(c))+1096)) = n
	*H(p.Add(a, v(u(c))+1088)) = h(y)
	*B(p.Add(a, v(u(c))+1090)) = b(y)
	*I(p.Add(a, v(u(c))+1112)) = c
	Fn57559(m, c)
	a = m.M
	Fn54401(m, c+1144, 1)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	az = 0
	bM = *I(p.Add(a, v(u(l0))+12))
	Fn54413(m, c+1144, az, c+2096, bM, az)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+2172)) = c + 1144
	bO = *I(p.Add(a, v(u(l0))+12))
	aA = 0
	Fn54348(m, bO, aA, E, 12, 33, c+2096, aA, 516019, 173, c)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = Fn54370(m, 23, c+2096, c+2092, ag, E, c+2188, c+1140, 0, c)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	T = bQ
u:
	if T != 10 {
		z = T
		goto d
	}
	bS = i(*B(p.Add(a, v(u(c))+2067)))
	if bS != 1 {
		goto v
	}
	aB = Fn54431(m, c+2096, c)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if aB != 10 {
		z = aB
		goto d
	}
v:
	aC = 10
	K = *I(p.Add(a, v(u(c))+2112))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 184, 4)))
	o = *J(p.Add(a, base.MemoryEA(m, v(u(bU)), 56, 8)))
	aP = 56
	aQ = 65280
	aR = 40
	aS = 16711680
	aT = 24
	aU = 4278190080
	aV = 8
	if v(l1) <= v(o<<(uint(aP)%64)|o&aQ<<(uint(aR)%64)|(o&aS<<(uint(aT)%64)|o&aU<<(uint(aV)%64))|(j(v(o)>>(uint(aV)%64))&aU|j(v(o)>>(uint(aT)%64))&aS|(j(v(o)>>(uint(aR)%64))&aQ|j(v(o)>>(uint(aP)%64))))) {
		z = aC
		goto d
	}
	bV = *I(p.Add(a, v(u(K))+64))
	if bV != 0 {
		goto w
	}
	aD = 0
x:
	Fn57718(m, K, aD, l1, c)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	z = aC
d:
	Fn57561(m, c)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	Fn54401(m, c+1144, 1)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if z == 10 {
		goto y
	}
	Fn55204(m, aE, z)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	W = z
	goto g
w:
	aD = K + 64
	goto x
y:
	aF = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, aE, i(0), 4)))))
	if aF == 10 {
		D = D + 4
		G = P
		goto n
	}
	goto r
z:
	d = X
	goto h
i:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	Fn59057(m, q, r)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if aI != 0 {
		r = aI
		goto p
	}
	goto z
A:
	e = Y
	goto j
k:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	Fn59057(m, s, t)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if aL != 0 {
		t = aL
		goto q
	}
	goto A
f:
	return 0
}
func Fn56956(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, b, y, z, e, A, B, C, D, E, F, G, H, K, L, N i
	var O, P, Q, R, c, S, f, d, T, W, X, Y, Z, aa, ab, ac i
	var h, ad, ae, l, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq i
	var ar, as, at, au, n, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF i
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV i
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb i
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, o, q, g i
	var r, s, t i
	var bp, bq, br, bs, bt, bu, bv, w, bw, bx, by, bz, bA, bB, bC, bD j
	var bE j
	_, _, _, _, _, _, _, _, _, _ = F, ab, ak, as, aA, aJ, aV, aX, a5, bg
	x = m.G0
	b = x - 176
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4))) = 1974
	*I(p.Add(a, v(u(b))+84)) = 512797
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4))) = l0
	bp = *J(p.Add(a, v(u(b))+84))
	*J(p.Add(a, v(u(b))+48)) = bp
	Fn52839(m, l0, b+48)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	bq = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
	*J(p.Add(a, v(u(b))+72)) = bq
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(112), 4)))))
	e = *I(p.Add(a, v(u(b))+92))
	A = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), u(A))
	B = base.AtomicLoad32_8u(m, e, i(28))
	if B != 1 {
		goto j
	}
	C = 0
	base.AtomicStore32_8(m, e, i(28), C)
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn57688(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 0
	G = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[57])) = G + 1
j:
	if z == 0 {
		goto c
	}
	br = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, e, i(464), 8)))))
	*I(p.Add(a, v(u(b))+64)) = l1
	*I(p.Add(a, v(u(b))+68)) = b + 72
	*I(p.Add(a, v(u(b))+60)) = b + 92
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 8))) = br
	*I(p.Add(a, v(u(b))+96)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4))) = e
	H = m.G1
k:
	K = *I(p.Add(a, v(u(b))+144))
	L = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, K, i(116), 4)))))
	if L == 0 {
		goto f
	}
	N = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	*I(p.Add(a, v(u(b))+120)) = 1090
	*I(p.Add(a, v(u(b))+116)) = 337767
	bs = *J(p.Add(a, v(u(b))+116))
	*J(p.Add(a, v(u(b))+40)) = bs
	O = Fn56865(m, N+64, b+40)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(H+516)), 0, 4))) = O
	*I(p.Add(a, v(u(b))+140)) = 1093
	*I(p.Add(a, v(u(b))+136)) = 337767
	Q = *I(p.Add(a, v(u(b))+144))
	bt = *J(p.Add(a, v(u(b))+136))
	*J(p.Add(a, v(u(b))+32)) = bt
	Fn52839(m, Q, b+32)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	c = *I(p.Add(a, v(u(b))+144))
	bu = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, c, i(464), 8)))))
	bv = *J(p.Add(a, v(u(b))+104))
	if bu != bv {
		goto l
	}
	S = *I(p.Add(a, v(u(b))+144))
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, S, i(116), 4)))))
	*I(p.Add(a, v(u(b))+132)) = f
	if f == 0 {
		goto e
	}
	*I(p.Add(a, v(u(b))+128)) = b + 60
	*I(p.Add(a, v(u(b))+124)) = b + 132
	*I(p.Add(a, v(u(b))+120)) = b + 96
	*I(p.Add(a, v(u(b))+116)) = b + 144
	d = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 4)))
	if T&240 != 32 {
		goto m
	}
	w = *J(p.Add(a, v(u(f))+20))
	W = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), u(W))
	X = base.AtomicLoad32_8u(m, d, i(28))
	if X != 1 {
		goto n
	}
	Y = 0
	base.AtomicStore32_8(m, d, i(28), Y)
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn57688(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	ab = 0
	ac = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[57])) = ac + 1
n:
	h = *I(p.Add(a, k[68]))
	ad = Fn56934(m, h+98376, w&4294967295*1048577+j(v(w)>>32)^1653893711)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 172, 4))) = 1045
	*I(p.Add(a, v(u(b))+168)) = 337767
	l = h + ad&511*96 + 72
	*I(p.Add(a, v(u(b))+164)) = l
	bw = *J(p.Add(a, v(u(b))+168))
	*J(p.Add(a, v(u(b))+8)) = bw
	Fn52839(m, l, b+8)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	*I(p.Add(a, v(u(b))+160)) = 1046
	*I(p.Add(a, v(u(b))+156)) = 337767
	bx = *J(p.Add(a, v(u(b))+156))
	*J(p.Add(a, u(b))) = bx
	Fn52839(m, d, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto g
	}
	ah = Fn56957(m, b+116)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto g
	}
	aX = Fn56864(m, b+164)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if ah != 0 {
		goto e
	}
o:
	aZ = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), u(aZ))
	a0 = base.AtomicLoad32_8u(m, c, i(28))
	if a0 != 1 {
		goto h
	}
	a1 = 0
	base.AtomicStore32_8(m, c, i(28), a1)
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn57688(m, a2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto p
	}
q:
	a5 = 0
	a6 = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[57])) = a6 + 1
h:
	a7 = *I(p.Add(a, k[68]))
	Fn56866(m, a7+64)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto r
	}
c:
	m.G0 = b + 176
	return
a:
	return
f:
	bl = *I(p.Add(a, v(u(b))+144))
	bm = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, bl, i(112), 4)))))
	if bm == 0 {
		goto c
	}
	bn = 0
	bo = *I(p.Add(a, base.MemoryEA(m, 0, 14887104, 4)))
	o = bo * 10
	if o == bn {
		goto c
	}
	q = 0
	g = q
	r = q
s:
	s = r + g
	t = g + 1
	if o != t {
		g = t
		r = s
		goto s
	}
	if s != 0 {
		goto k
	}
	goto c
e:
	ba = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), u(ba))
	bb = base.AtomicLoad32_8u(m, c, i(28))
	if bb != 1 {
		goto t
	}
	bc = 0
	base.AtomicStore32_8(m, c, i(28), bc)
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn57688(m, bd)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto u
	}
	bg = 0
	bh = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[57])) = bh + 1
t:
	bi = *I(p.Add(a, k[68]))
	Fn56866(m, bi+64)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto v
	}
	goto f
w:
	aV = Fn56864(m, b+164)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if ax == 0 {
		goto o
	}
	goto e
l:
	aP = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), u(aP))
	aQ = base.AtomicLoad32_8u(m, c, i(28))
	if aQ != 1 {
		goto h
	}
	aR = 0
	base.AtomicStore32_8(m, c, i(28), aR)
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn57688(m, aS)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto x
	}
	goto q
d:
	aL = i(m.ExcTag)
	bE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aM = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	Fn56866(m, aM+64)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto y
	}
	{
		m.ExcTag = u(aL)
		m.ExcVals[0] = v(bE)
		m.ExcPending = 1
	}
	goto a
b:
	aC = i(m.ExcTag)
	bD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aD = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), u(aD))
	aE = base.AtomicLoad32_8u(m, c, i(28))
	if aE != 1 {
		goto z
	}
	aF = 0
	base.AtomicStore32_8(m, c, i(28), aF)
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn57688(m, aG)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto A
	}
	aJ = 0
	aK = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[57])) = aK + 1
z:
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(bD)
		m.ExcPending = 1
	}
	goto d
m:
	am = *I(p.Add(a, v(u(f))+20))
	bz = *J(p.Add(a, base.MemoryEA(m, v(u(am)), 8, 8)))
	an = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), u(an))
	ao = base.AtomicLoad32_8u(m, d, i(28))
	if ao != 1 {
		goto B
	}
	ap = 0
	base.AtomicStore32_8(m, d, i(28), ap)
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn57688(m, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	as = 0
	at = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[57])) = at + 1
B:
	au = *I(p.Add(a, k[68]))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 172, 4))) = 1054
	*I(p.Add(a, v(u(b))+168)) = 337767
	n = au + base.I32_wrap_i64(bz)&511*96 + 49224
	*I(p.Add(a, v(u(b))+164)) = n
	bA = *J(p.Add(a, v(u(b))+168))
	*J(p.Add(a, v(u(b))+24)) = bA
	Fn52839(m, n, b+24)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	*I(p.Add(a, v(u(b))+152)) = 1055
	*I(p.Add(a, v(u(b))+148)) = 337767
	bB = *J(p.Add(a, v(u(b))+148))
	*J(p.Add(a, v(u(b))+16)) = bB
	Fn52839(m, d, b+16)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto i
	}
	ax = Fn56957(m, b+116)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto i
	}
	goto w
g:
	aj = i(m.ExcTag)
	by = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ak = Fn56864(m, b+164)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	{
		m.ExcTag = u(aj)
		m.ExcVals[0] = v(by)
		m.ExcPending = 1
	}
	goto b
i:
	az = i(m.ExcTag)
	bC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aA = Fn56864(m, b+164)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	{
		m.ExcTag = u(az)
		m.ExcVals[0] = v(bC)
		m.ExcPending = 1
	}
	goto b
A:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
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
x:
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
	a4 = m.ExcPending
	if a4 != 0 {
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
	a9 = m.ExcPending
	if a9 != 0 {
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
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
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
}
func Fn57029(m *base.Module, l0 int32) int32 {
	a := m.M
	var K, c, L, d, N, O, P, Q, R, f, e, S, T, W, X, Y i
	var Z, aa, ab, q, ac, ad, r, ae, af, ag, ah, ai, aj, ak, al, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, s, ax, ay, az, aA, aB i
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR i
	var aS, aT, t, aU, w, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 i
	var a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, x, bi, y, z i
	var l, A, C, D, bj, bk, h, bl, bm, bn, bo, bp, bq, E, br, bs i
	var n, bt, bu, bv, o i
	var g, bw, bx, by, F, bz, bA, G, bB, bC, bD, bE, bF, bG, H, bH j
	var bI, bJ, bK, bL j
	_, _, _, _, _, _, _, _, _, _, _ = aa, am, au, aF, aO, aZ, a1, a4, bc, bj, br
	K = m.G0
	c = K - 96
	m.G0 = c
	L = m.G1
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	d = *I(p.Add(a, u(l0)))
o:
	N = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(116), 4)))))
	if N == 0 {
		goto j
	}
	O = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = 1090
	*I(p.Add(a, v(u(c))+88)) = 337767
	bw = *J(p.Add(a, v(u(c))+88))
	*J(p.Add(a, v(u(c))+48)) = bw
	P = Fn56865(m, O+64, c+48)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L+516)), 0, 4))) = P
	*I(p.Add(a, v(u(c))+64)) = 1093
	*I(p.Add(a, v(u(c))+60)) = 337767
	bx = *J(p.Add(a, v(u(c))+60))
	*J(p.Add(a, v(u(c))+40)) = bx
	Fn52839(m, d, c+40)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	by = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, d, i(464), 8)))))
	if by != g {
		goto p
	}
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(116), 4)))))
	if f == 0 {
		goto d
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 4)))
	if S&240 != 32 {
		goto q
	}
	F = *J(p.Add(a, v(u(f))+20))
	T = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), u(T))
	W = base.AtomicLoad32_8u(m, e, i(28))
	if W != 1 {
		goto r
	}
	X = 0
	base.AtomicStore32_8(m, e, i(28), X)
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn57688(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	aa = 0
	ab = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[57])) = ab + 1
r:
	q = *I(p.Add(a, k[68]))
	ac = Fn56934(m, q+98376, F&4294967295*1048577+j(v(F)>>32)^1653893711)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+92)) = 1045
	*I(p.Add(a, v(u(c))+88)) = 337767
	r = q + ac&511*96 + 72
	*I(p.Add(a, v(u(c))+84)) = r
	bz = *J(p.Add(a, v(u(c))+88))
	*J(p.Add(a, v(u(c))+16)) = bz
	Fn52839(m, r, c+16)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+80)) = 1046
	*I(p.Add(a, v(u(c))+76)) = 337767
	bA = *J(p.Add(a, v(u(c))+76))
	*J(p.Add(a, v(u(c))+8)) = bA
	Fn52839(m, e, c+8)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto e
	}
	G = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, d, i(464), 8)))))
	if G != g {
		goto k
	}
	ag = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(116), 4)))))
	if f != ag {
		goto s
	}
	bB = *J(p.Add(a, v(u(l0))+8))
	bC = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, d, i(464), 8)))))
	if bB == bC {
		goto t
	}
	Fn58989(m, 1471843, 512797, 5962)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto e
	}
u:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = c + 96
	return o
g:
	bt = *I(p.Add(a, k[68]))
	Fn56866(m, bt+64)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto v
	}
	o = n
	goto f
l:
	br = 0
	bs = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[57])) = bs + 1
	n = E
	goto g
h:
	bl = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), u(bl))
	bm = base.AtomicLoad32_8u(m, d, i(28))
	if bm != 1 {
		n = h
		goto g
	}
	bn = 0
	base.AtomicStore32_8(m, d, i(28), bn)
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn57688(m, bo)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto w
	}
	E = h
	goto l
k:
	bj = Fn56864(m, c+84)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	h = base.B2i32(G == g)
	goto h
x:
	o = 0
	goto f
j:
	bh = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(112), 4)))))
	if bh == 0 {
		goto y
	}
	x = 0
	bi = *I(p.Add(a, base.MemoryEA(m, 0, 14887104, 4)))
	y = bi * 10
	if y == x {
		o = x
		goto f
	}
	z = 0
	l = z
	A = z
z:
	C = A + l
	D = l + 1
	if y != D {
		l = D
		A = C
		goto z
	}
	if C != 0 {
		goto o
	}
y:
	goto x
a:
	return 0
d:
	a6 = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), u(a6))
	a7 = base.AtomicLoad32_8u(m, d, i(28))
	if a7 != 1 {
		goto A
	}
	a8 = 0
	base.AtomicStore32_8(m, d, i(28), a8)
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn57688(m, a9)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto B
	}
	bc = 0
	bd = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[57])) = bd + 1
A:
	be = *I(p.Add(a, k[68]))
	Fn56866(m, be+64)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto C
	}
	goto j
m:
	h = 0
	goto h
s:
	a3 = *I(p.Add(a, v(u(f))+48))
	a4 = Fn56864(m, c+84)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a3&240 == 32 {
		goto d
	}
	goto m
n:
	a1 = Fn56864(m, c+84)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	h = base.B2i32(H == g)
	goto h
D:
	aY = *I(p.Add(a, v(u(f))+48))
	aZ = Fn56864(m, c+84)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aY&240 != 32 {
		goto m
	}
	goto d
p:
	t = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), u(t))
	aU = base.AtomicLoad32_8u(m, d, i(28))
	if aU != 1 {
		n = t
		goto g
	}
	w = 0
	base.AtomicStore32_8(m, d, i(28), w)
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn57688(m, aV)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto E
	}
	E = w
	goto l
c:
	aQ = i(m.ExcTag)
	bL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aR = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	Fn56866(m, aR+64)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto F
	}
	{
		m.ExcTag = u(aQ)
		m.ExcVals[0] = v(bL)
		m.ExcPending = 1
	}
	goto a
b:
	aH = i(m.ExcTag)
	bK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aI = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), u(aI))
	aJ = base.AtomicLoad32_8u(m, d, i(28))
	if aJ != 1 {
		goto G
	}
	aK = 0
	base.AtomicStore32_8(m, d, i(28), aK)
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn57688(m, aL)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto H
	}
	aO = 0
	aP = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[57])) = aP + 1
G:
	{
		m.ExcTag = u(aH)
		m.ExcVals[0] = v(bK)
		m.ExcPending = 1
	}
	goto c
q:
	ao = *I(p.Add(a, v(u(f))+20))
	bE = *J(p.Add(a, base.MemoryEA(m, v(u(ao)), 8, 8)))
	ap = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), u(ap))
	aq = base.AtomicLoad32_8u(m, e, i(28))
	if aq != 1 {
		goto I
	}
	ar = 0
	base.AtomicStore32_8(m, e, i(28), ar)
	as = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn57688(m, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	au = 0
	av = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[57])) = av + 1
I:
	aw = *I(p.Add(a, k[68]))
	*I(p.Add(a, v(u(c))+92)) = 1054
	*I(p.Add(a, v(u(c))+88)) = 337767
	s = aw + base.I32_wrap_i64(bE)&511*96 + 49224
	*I(p.Add(a, v(u(c))+84)) = s
	bF = *J(p.Add(a, v(u(c))+88))
	*J(p.Add(a, v(u(c))+32)) = bF
	Fn52839(m, s, c+32)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+72)) = 1055
	*I(p.Add(a, v(u(c))+68)) = 337767
	bG = *J(p.Add(a, v(u(c))+68))
	*J(p.Add(a, v(u(c))+24)) = bG
	Fn52839(m, e, c+24)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto i
	}
	H = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, d, i(464), 8)))))
	if H != g {
		goto n
	}
	az = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(116), 4)))))
	if f != az {
		goto D
	}
	bH = *J(p.Add(a, v(u(l0))+8))
	bI = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, d, i(464), 8)))))
	if bH == bI {
		goto J
	}
	Fn58989(m, 1471843, 512797, 5962)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto i
	}
	goto u
e:
	al = i(m.ExcTag)
	bD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	am = Fn56864(m, c+84)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(bD)
		m.ExcPending = 1
	}
	goto b
t:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	if -1 < ai {
		goto K
	}
	aj = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 124, 1))) = b(aj)
K:
	Fn57021(m, d)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto e
	}
	goto k
i:
	aE = i(m.ExcTag)
	bJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aF = Fn56864(m, c+84)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(bJ)
		m.ExcPending = 1
	}
	goto b
J:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	if -1 < aB {
		goto L
	}
	aC = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 124, 1))) = b(aC)
L:
	Fn57021(m, d)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto i
	}
	goto n
H:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn57528(m *base.Module, l0 int32) {
	a := m.M
	var ah, b, y, f, ai, aj, ak, z, al, am, an, ao, ap, aq, ar, as i
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI i
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, A, c, n i
	var h, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, B, a7, a8, a9 i
	var ba, C, bb, E, F, bc, bd, be, bf, bg, bh, bi, l, bj, bk, bl i
	var G, bm, bn, bo, o, H, bp, K, bq, L, br, bs i
	var bt, q, bu, bv, bw, bx, by, g, bz, bA, N, O, P, bB, Q, bC j
	var r, R, S, T, e, s, W, bD, X, bE, Y, bF, bG, Z, t, aa j
	var ab, ac, w, bH, ad, ae, bI, af, ag, bJ, bK, x, bL j
	var bM d
	_, _, _, _, _, _, _, _, _, _, _ = as, aA, aM, aQ, a5, bh, bj, bk, bp, bq, br
	ah = m.G0
	b = ah - 80
	m.G0 = b
	if l0 == 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = 2512
	*I(p.Add(a, v(u(b))+56)) = 514185
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	bt = *J(p.Add(a, v(u(b))+56))
	*J(p.Add(a, v(u(b))+32)) = bt
	f = l0 + 984
	Fn52839(m, f, b+32)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	q = 0
j:
	aj = base.AtomicLoad32_8u(m, l0, i(2560))
	if aj != 1 {
		goto d
	}
	ak = 0
	z = *I(p.Add(a, base.MemoryEA(m, 0, 18514420, 4)))
	if z == ak {
		goto k
	}
	al = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, z, i(0), 4)))))
	if al&-2 == 2 {
		goto d
	}
k:
	bu = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(576), 8)))))
	bv = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(896), 8)))))
	if v(bu) <= v(bv) {
		goto l
	}
	Fn57517(m, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
l:
	bw = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(576), 8)))))
	bx = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(896), 8)))))
	if bw != bx {
		goto m
	}
	an = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(984), 4))), u(an))
	ao = base.AtomicLoad32_8u(m, l0, i(1012))
	if ao != 1 {
		goto n
	}
	ap = 0
	base.AtomicStore32_8(m, l0, i(1012), ap)
	aq = *I(p.Add(a, v(u(l0))+988))
	Fn57688(m, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = 0
	at = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[57])) = at + 1
n:
	m.G0 = b + 80
	return
i:
	Fn58989(m, 205644, 514185, 2505)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	o = *I(p.Add(a, k[69]))
	if h != 0 {
		goto o
	}
	if o&16777216 == 0 {
		goto c
	}
	H = 0
	bp = 18447832
	ad = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, H, i(18447832), 8)))))
	ae = ad + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, H, i(18447832), 8))), v(ae))
	bI = *J(p.Add(a, k[70]))
	if ad < bI {
		goto c
	}
	*J(p.Add(a, k[70])) = ae
c:
	q = q + 1
	goto j
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4))) = 2556
	*I(p.Add(a, v(u(b))+64)) = 514185
	bH = *J(p.Add(a, v(u(b))+64))
	*J(p.Add(a, u(b))) = bH
	Fn52839(m, f, b)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto b
q:
	Fn58989(m, 1467204, 514185, 2599)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn58989(m, 1471507, 514185, 2626)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	au = base.AtomicLoad32_8u(m, l0, i(320))
	if au != 1 {
		goto r
	}
	av = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(984), 4))), u(av))
	aw = base.AtomicLoad32_8u(m, l0, i(1012))
	if aw != 1 {
		goto s
	}
	ax = 0
	base.AtomicStore32_8(m, l0, i(1012), ax)
	ay = *I(p.Add(a, v(u(l0))+988))
	Fn57688(m, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = 0
	aB = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[57])) = aB + 1
s:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2564, 4)))
	Fn57679(m, aC, 0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+52)) = 2530
	*I(p.Add(a, v(u(b))+48)) = 514185
	by = *J(p.Add(a, v(u(b))+48))
	*J(p.Add(a, v(u(b))+24)) = by
	Fn52839(m, f, b+24)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
r:
	aF = *I(p.Add(a, base.MemoryEA(m, 0, 14870648, 4)))
	if aF == 1 {
		goto e
	}
	g = Fn7923(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bz = *J(p.Add(a, v(u(l0))+968))
	if g < bz {
		goto t
	}
	bA = *J(p.Add(a, v(u(l0))+960))
	N = bA
u:
	O = g - N
	P = base.I64_div_s(O, j(1000000))
	if O <= -1000000 {
		goto q
	}
	bB = j(*U(p.Add(a, k[71])))
	Q = bB * 1000
	if Q <= P {
		goto e
	}
	aH = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(984), 4))), u(aH))
	aI = base.AtomicLoad32_8u(m, l0, i(1012))
	if aI != 1 {
		goto v
	}
	aJ = 0
	base.AtomicStore32_8(m, l0, i(1012), aJ)
	aK = *I(p.Add(a, v(u(l0))+988))
	Fn57688(m, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = 0
	aN = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[57])) = aN + 1
v:
	aO = base.AtomicLoad32_8u(m, l0, i(2560))
	if aO != 0 {
		goto w
	}
	aP = *I(p.Add(a, v(u(l0))+1024))
	aQ = Fn57683(m, aP, (Q-P)*1000, 0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
w:
	*I(p.Add(a, v(u(b))+44)) = 2613
	*I(p.Add(a, v(u(b))+40)) = 514185
	bC = *J(p.Add(a, v(u(b))+40))
	*J(p.Add(a, v(u(b))+16)) = bC
	Fn52839(m, f, b+16)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
e:
	r = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(768), 8)))))
	aT = 0
	bM = *D(p.Add(a, base.MemoryEA(m, 0, 18469280, 8)))
	aU = *I(p.Add(a, base.MemoryEA(m, 0, 18469316, 4)))
	aV = base.B2i32(r < 1000)
	A = (base.F64_lt(bM, base.F64_convert_i32_u(aU)) ^ -1) & aV
	if A != 0 {
		goto x
	}
	R = 0
y:
	if r < 1000 {
		goto z
	}
	S = 1000
A:
	if A != 0 {
		goto B
	}
	T = S
C:
	c = 4
	e = R
	n = aT
	s = T
	h = 0
f:
	W = 0
	if e != W {
		X = W
		goto D
	}
	bD = Fn57690(m, y)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	X = bD
D:
	if n&1 == 0 {
		goto E
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = 2537
	*I(p.Add(a, v(u(b))+72)) = 514185
	bE = *J(p.Add(a, v(u(b))+72))
	*J(p.Add(a, v(u(b))+8)) = bE
	Fn52839(m, f, b+8)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
E:
	Fn57519(m, 332854)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	Y = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(896), 8)))))
	bF = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(576), 8)))))
	if v(bF) < v(Y) {
		goto F
	}
	bG = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(576), 8)))))
	if v(bG) <= v(Y) {
		goto G
	}
	Fn57517(m, l0)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if q&1023 != 0 {
		goto b
	}
	a0 = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(984), 4))), u(a0))
	a1 = base.AtomicLoad32_8u(m, l0, i(1012))
	if a1 != 1 {
		goto H
	}
	a2 = 0
	base.AtomicStore32_8(m, l0, i(1012), a2)
	a3 = *I(p.Add(a, v(u(l0))+988))
	Fn57688(m, a3)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = 0
	a6 = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[57])) = a6 + 1
H:
	B = Fn9143(m)
	a = m.M
	if B != 0 {
		goto I
	}
J:
	goto p
t:
	*J(p.Add(a, v(u(l0))+968)) = g
	*J(p.Add(a, v(u(l0))+960)) = g
	N = g
	goto u
x:
	R = 250000
	goto y
z:
	S = r
	goto A
B:
	T = 10
	goto C
G:
	a9 = base.AtomicLoad32_8u(m, l0, i(2560))
	if a9 != 1 {
		goto K
	}
	ba = 0
	C = *I(p.Add(a, base.MemoryEA(m, 0, 18514420, 4)))
	if C == ba {
		goto b
	}
	bb = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, C, i(0), 4)))))
	if bb&-2 != 2 {
		goto b
	}
K:
	E = base.AtomicLoad32_8u(m, l0, i(320))
	F = base.B2i32(e != 0) | E
	if F != 0 {
		goto L
	}
	bc = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(984), 4))), u(bc))
	bd = base.AtomicLoad32_8u(m, l0, i(1012))
	if bd != 1 {
		goto g
	}
	be = 0
	base.AtomicStore32_8(m, l0, i(1012), be)
	bf = *I(p.Add(a, v(u(l0))+988))
	Fn57688(m, bf)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = 0
	bi = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[57])) = bi + 1
g:
	Z = 1
	if Z < s {
		goto M
	}
	t = Z
N:
	aa = t << 1
	ab = 100000
	if v(aa) < v(ab) {
		goto O
	}
	ac = ab
P:
	l = h + 1
	bj = base.B2i32(l == c)
	if l == c {
		goto Q
	}
	w = t
R:
	bk = Fn57683(m, y, w, X)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if l == c {
		goto S
	}
	G = c
T:
	c = G
	e = 0
	n = F ^ 1
	s = w
	h = l
	goto f
F:
	Fn58989(m, 1471712, 514185, 2545)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	a7 = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(a7+28)), 0, 4))) = B
	goto J
L:
	if E != 0 {
		goto b
	}
	if e == 0 {
		goto g
	}
	e = e + -1
	n = 0
	goto f
M:
	t = s
	goto N
O:
	ac = aa
	goto P
Q:
	w = ac
	goto R
S:
	G = c + 4
	goto T
o:
	if o&33554432 == 0 {
		goto h
	}
	K = 0
	bq = 18447928
	af = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, K, i(18447928), 8)))))
	ag = af + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, K, i(18447928), 8))), v(ag))
	bJ = *J(p.Add(a, k[72]))
	if af < bJ {
		goto h
	}
	*J(p.Add(a, k[72])) = ag
h:
	if o&67108864 == 0 {
		goto c
	}
	L = 0
	br = 18448024
	bK = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, L, i(18448024), 8)))))
	x = bK + base.I64_extend_i32_u(h)
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, L, i(18448024), 8))), v(x))
	bL = *J(p.Add(a, k[73]))
	if x <= bL {
		goto c
	}
	*J(p.Add(a, k[73])) = x
	goto c
}
func Fn57937(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var k, aq, F, X, bt, c, bu, Y, ar, as, bv, bw, Z, bx, by, at i
	var au, aa, bz, bA, av, aw, ax, ay, ab, r, G, y, bB, bC, J, bD i
	var az, aA, aB, aC, aD, aE, aF, bE, ac, bF, bG, aG, aH, s, t, z i
	var bH, bI, bJ, bK, bL, aI, bM, bN, aJ, aK, aL, ad, K, bO, bP, l i
	var n, o, q, aM, ae, aN, bQ, bR, bS, aO, aP, bT, aQ, L, N, af i
	var aR, ag, bU, bV, bW, O, bX, aS, aT, aU, aV, aW, bY, P, Q, R i
	var bZ, aX, ah, aY, b0, b1, b2, b3, S, ai, b4, aZ, b5, a0, b6, b7 i
	var T, aj, b8, a1, a2, a3, b9, D, ca, cb, a4, cc, E, cd, ce, cf i
	var j, cg, ch, f, a5, ci, cj, ck, cl, cm, a6, a7, cn, d, co, cp i
	var cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, w, cE i
	var ak, al, cF, cG, a8, A, g, a9, ba, e, cH, cI, cJ, cK, cL, cM i
	var cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, x, cX, bb, bc, cY, bd i
	var cZ, c0, c1, am, be, c2, an, bf, bg, U, bh, ao, bi, c3, c4, bj i
	var bk, bl, bm, c5, c6, C, c7, c8, c9, ap, V, da, db, dc, W, bn i
	var dd, bo, de, df, bp, bq, dg, br, bs, dh i
	_ = c6
	k = l3
	aq = l6
	F = l7
	X = 0
	bt = m.G0
	c = bt - 48
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))) = b(aq)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = l1
	*B(p.Add(a, v(u(c))+42)) = b(F)
	if l4 == X {
		Y = X
		goto m
	}
	bu = i(*H(p.Add(a, base.MemoryEA(m, v(u(l4)), 12, 2))))
	Y = bu
m:
	if k == 0 {
		r = X
		goto n
	}
	ar = c + 42
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))))
	if u(as) < 65 {
		goto o
	}
	bv = 0
	*B(p.Add(a, u(ar))) = b(bv)
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	ab = bw
g:
	r = ab
n:
	if aq == 0 {
		goto p
	}
	G = -1
	y = l0 + G
	*I(p.Add(a, v(u(c))+36)) = y
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(bB)), 48, 1))))
	if bC&1 != 0 {
		aG = y
		goto q
	}
	J = 0
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if bD&64 == J {
		l = G
		n = r
		o = y
		q = J
		goto a
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	if az&67108864 == 0 {
		goto r
	}
	if u(F) < 65 {
		goto s
	}
	aA = -1
t:
	aC = aA
u:
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	aE = aD & 176
	if u(F) < 65 {
		goto v
	}
	aF = aE
w:
	bE = aF | aD&15
	*B(p.Add(a, u(y))) = b(bE)
	ac = y + aC
	*I(p.Add(a, v(u(c))+36)) = ac
	bF = *I(p.Add(a, v(u(l1))+20))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 48, 4)))
	if bG&1 == 0 {
		l = G
		n = r
		o = ac
		q = J
		goto a
	}
	aG = ac
q:
	aH = 0
	*B(p.Add(a, v(u(c))+43)) = b(aH)
	l = G
	n = r
	o = aG
	q = aH
a:
	*I(p.Add(a, v(u(c))+32)) = l0
	aM = 0
	*I(p.Add(a, v(u(c))+28)) = aM
	if k == aM {
		goto h
	}
	ae = i(u(n+7) >> 3)
	aN = o - ae
	*I(p.Add(a, v(u(c))+28)) = aN
	if ae == 0 {
		goto h
	}
	base.MemoryFill(m, aN+1, i(0), ae)
h:
	*I(p.Add(a, v(u(c))+24)) = 1
	bQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	*I(p.Add(a, v(u(c))+20)) = c + 32
	*I(p.Add(a, v(u(c))+16)) = c + 28
	*I(p.Add(a, v(u(c))+12)) = c + 43
	*I(p.Add(a, v(u(c))+8)) = c + 44
	*I(p.Add(a, v(u(c))+4)) = c + 36
	*I(p.Add(a, u(c))) = c + 24
	if bQ&64 == 0 {
		goto i
	}
	bR = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 47, 1))))
	if bR&6 == 0 {
		goto i
	}
	if k == 0 {
		goto d
	}
	bS = *I(p.Add(a, v(u(l1))+40))
	aO = i(u(bS)>>20) & 1023
	if aO == 0 {
		goto d
	}
	aP = 0
	bT = i(*B(p.Add(a, v(u(c))+42)))
	aQ = bT & 255
	L = 1
	N = aP
	af = aP
x:
	aR = L + -1
	ag = *I(p.Add(a, v(u(c))+44))
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 47, 1))))
	if bU&4 == 0 {
		O = aR
		goto y
	}
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 64, 4)))
	bW = i(*H(p.Add(a, base.MemoryEA(m, v(u(bV+af)), 0, 2))))
	O = bW
y:
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 60, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(bX+O*12)), 0, 4)))
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(aS)), 20, 1))))
	if u(aT) <= u(aQ) {
		goto z
	}
	if u((aT+-1)&255) < 254 {
		P = N
		goto j
	}
z:
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(aS)), 21, 1))))
	if u(aQ) < u(aU) {
		goto A
	}
	aV = 1
	if u(aV) < u((aU+aV)&255) {
		P = N
		goto j
	}
A:
	aW = l2 + O*20
	if O == l {
		ah = aW
		goto k
	}
	Fn57938(m, c, aW, aR)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto e
	}
	P = N + 1
j:
	if u(aO) <= u(L) {
		goto d
	}
	if u(P) < u(k) {
		L = L + 1
		N = P
		af = af + 2
		goto x
	}
d:
	if Y == 0 {
		goto B
	}
	b3 = *I(p.Add(a, v(u(c))+32))
	*I(p.Add(a, v(u(c))+24)) = b3 + 2
	S = 0
	ai = 32
C:
	b4 = *I(p.Add(a, v(u(c))+44))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 20, 4)))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 68, 4)))
	a0 = b5 + ai
	b6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a0+-19)), 0, 1))))
	if b6&4 != 0 {
		goto D
	}
	b7 = i(*B(p.Add(a, v(u(aZ))+48)))
	if b7&1 != 0 {
		goto f
	}
D:
	T = S + 1023
	aj = *I(p.Add(a, v(u(c))+24))
	if 15360 < u(S) {
		goto E
	}
	a1 = 1
	a2 = 2
	a3 = i(u(T)>>8) | -128
F:
	*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 1))) = b(a3)
	*B(p.Add(a, base.MemoryEA(m, v(u(aj+a1)), 0, 1))) = b(T)
	b9 = *I(p.Add(a, v(u(c))+24))
	D = b9 + a2
	*I(p.Add(a, v(u(c))+24)) = D
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	cb = i(*H(p.Add(a, v(u(l4))+2)))
	a4 = 20
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
	E = ca + cb*a4 + cc*a4
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 13, 1))))
	if cd&64 == 0 {
		goto G
	}
	ce = *I(p.Add(a, v(u(E))+8))
	*I(p.Add(a, v(u(c))+4)) = ce
	cf = *I(p.Add(a, u(E)))
	*I(p.Add(a, u(c))) = cf
	j = c + 24
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	ch = 255
	*B(p.Add(a, base.MemoryEA(m, v(u(cg)), 0, 1))) = b(ch)
	f = *I(p.Add(a, u(j)))
	a5 = f + 1
	*I(p.Add(a, u(j))) = a5
	ci = *I(p.Add(a, v(u(c))+4))
	switch ci + 3 {
	case 0:
		goto H
	default:
	case 2:
		goto I
	}
	a7 = f + 3
	*I(p.Add(a, u(j))) = a7
	cn = *I(p.Add(a, u(c)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(cn)), 12, 4)))
	if 127 < u(d) {
		goto J
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 1))) = b(d)
	w = 1
b:
	cE = *I(p.Add(a, u(j)))
	ak = cE + w
	*I(p.Add(a, u(j))) = ak
	al = *I(p.Add(a, u(c)))
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 12, 4)))
	if cF != 0 {
		goto K
	}
	U = 0
	bh = al
	ao = ak
L:
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 20, 4)))
	if bi == 0 {
		bk = ao
		goto M
	}
	if U == 0 {
		goto N
	}
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 4)))
	base.MemoryCopy(m, ao, c3, U)
N:
	c4 = *I(p.Add(a, u(j)))
	bj = c4 + U
	*I(p.Add(a, u(j))) = bj
	bk = bj
M:
	bl = bk - a5
	bm = 8
	c5 = bl<<(uint(bm)%32) | i(u(bl&65280)>>(uint(bm)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 2))) = h(c5)
	c6 = *I(p.Add(a, u(j)))
f:
	bp = S + 1
	if Y != bp {
		S = bp
		ai = ai + 40
		goto C
	}
	bq = *I(p.Add(a, v(u(c))+32))
	dg = *I(p.Add(a, v(u(c))+24))
	br = dg - bq
	bs = 8
	dh = br<<(uint(bs)%32) | i(u(br&65280)>>(uint(bs)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(bq)), 0, 2))) = h(dh)
B:
	m.G0 = c + 48
	return q
o:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	if Z&67108864 != 0 {
		bx = *I(p.Add(a, base.MemoryEA(m, v(u(l1+as<<2)), 76, 4)))
		ab = bx
		goto g
	}
	if Z&33554432 == 0 {
		goto O
	}
	by = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	at = 0
	au = k
	aa = by
P:
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 4, 4)))
	av = -1
	aw = i(u(bA^av)>>8)&1 + at
	ax = au + av
	if ax != 0 {
		at = aw
		au = ax
		aa = aa + 12
		goto P
	}
	ay = aw
Q:
	ab = ay
	goto g
O:
	ay = Z & 1023
	goto Q
p:
	s = l0 + -6
	*I(p.Add(a, v(u(c))+36)) = s
	t = 0
	z = -1
	if l5 == t {
		goto R
	}
	switch l5 + -1 {
	case 0:
		goto S
	case 1, 2:
		l = z
		n = r
		o = s
		q = t
		goto a
	default:
	}
	Fn58989(m, 0, 518078, 835)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if az&33554432 != 0 {
		goto T
	}
	l = -1
	n = r
	o = y
	q = J
	goto a
s:
	aA = -2
	goto t
T:
	if u(F) < 65 {
		goto U
	}
	aB = -1
V:
	aC = aB
	goto u
U:
	aB = -2
	goto V
v:
	aF = aE | 64
	goto w
W:
	l = ad
	n = K & 1023
	o = s
	q = t
	goto a
S:
	ad = k + -1
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	if K&33554432 == 0 {
		goto X
	}
	l = ad
	n = i(u(K)>>10) & 1023
	o = s
	q = t
	goto a
R:
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if bH&64 == 0 {
		l = z
		n = r
		o = s
		q = t
		goto a
	}
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 47, 1))))
	if bI&6 == 0 {
		l = z
		n = r
		o = s
		q = t
		goto a
	}
	bJ = *I(p.Add(a, v(u(l1))+40))
	if !(u(k) < u(i(u(bJ)>>10)&1023)) {
		bK = *I(p.Add(a, v(u(l1))+20))
		bL = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 128, 4)))
		*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(bL)
		aI = l0 + -7
		*I(p.Add(a, v(u(c))+36)) = aI
		l = z
		n = r
		o = aI
		q = 1
		goto a
	}
	bM = Fn54281(m, l1, k)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto e
	}
	if bM == 0 {
		l = z
		n = r
		o = s
		q = t
		goto a
	}
	if 127 < u(k) {
		goto Y
	}
	aJ = k
	aK = -1
Z:
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(aJ)
	aL = s + aK
	*I(p.Add(a, v(u(c))+36)) = aL
	l = z
	n = r
	o = aL
	q = 2
	goto a
e:
	return 0
Y:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+-7)), 0, 1))) = b(k)
	aJ = i(u(k)>>8) | -128
	aK = -2
	goto Z
X:
	if K&67108864 == 0 {
		goto W
	}
	bO = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 2))))
	l = ad
	n = bO
	o = s
	q = t
	goto a
k:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	if aY == 0 {
		goto aa
	}
	b0 = *I(p.Add(a, v(u(c))+32))
	b1 = *I(p.Add(a, u(ah)))
	base.MemoryCopy(m, b0, b1, aY)
aa:
	b2 = *I(p.Add(a, v(u(c))+32))
	*I(p.Add(a, v(u(c))+32)) = b2 + 4
	goto d
i:
	if k == 0 {
		goto d
	}
	Q = 0
	R = l2
ab:
	if l == Q {
		ah = R
		goto k
	}
	Fn57938(m, c, R, Q)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto e
	}
	aX = Q + 1
	if k != aX {
		Q = aX
		R = R + 20
		goto ab
	}
	goto d
E:
	b8 = i(u(T) >> 8)
	*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 1, 1))) = b(b8)
	a1 = 2
	a2 = 3
	a3 = i(u(T)>>16) | -64
	goto F
G:
	C = *I(p.Add(a, v(u(E))+8))
	if C == -1 {
		goto ac
	}
	c7 = *I(p.Add(a, v(u(c))+44))
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(c7)), 20, 4)))
	c9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c8)), 48, 1))))
	if c9&32 != 0 {
		goto ad
	}
	ap = 767
ae:
	if u(ap) < u(C) {
		V = ap
		goto af
	}
	if u(C) <= 127 {
		goto ag
	}
	V = C
af:
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 1, 1))) = b(V)
	da = i(u(V)>>8) | 128
	*B(p.Add(a, u(D))) = b(da)
	W = V
	bn = 2
ah:
	dd = *I(p.Add(a, v(u(c))+24))
	bo = dd + bn
	*I(p.Add(a, v(u(c))+24)) = bo
	if W == 0 {
		goto ai
	}
	de = *I(p.Add(a, u(E)))
	base.MemoryCopy(m, bo, de, W)
ai:
	df = *I(p.Add(a, v(u(c))+24))
	*I(p.Add(a, v(u(c))+24)) = df + W
	goto f
l:
	*I(p.Add(a, u(j))) = a6
	goto f
H:
	cl = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 2))) = h(cl)
	cm = *I(p.Add(a, u(j)))
	a6 = cm + 2
	goto l
I:
	cj = 256
	*H(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 2))) = h(cj)
	ck = *I(p.Add(a, u(j)))
	a6 = ck + 2
	goto l
J:
	if !(16383 < u(d)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 1))) = b(d)
		co = i(u(d)>>8) | 128
		*B(p.Add(a, v(u(f))+3)) = b(co)
		w = 2
		goto b
	}
	if !(2097151 < u(d)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(f)), 5, 1))) = b(d)
		cp = i(u(d) >> 8)
		*B(p.Add(a, v(u(f))+4)) = b(cp)
		cq = i(u(d)>>16) | 192
		*B(p.Add(a, v(u(f))+3)) = b(cq)
		w = 3
		goto b
	}
	if !(268435455 < u(d)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(f)), 6, 1))) = b(d)
		cr = i(u(d) >> 8)
		*B(p.Add(a, v(u(f))+5)) = b(cr)
		cs = i(u(d) >> 16)
		*B(p.Add(a, v(u(f))+4)) = b(cs)
		ct = i(u(d)>>24) | 224
		*B(p.Add(a, v(u(f))+3)) = b(ct)
		w = 4
		goto b
	}
	if !(u(d) < 4294966272) {
		*B(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 1))) = b(d)
		cu = i(u(d)>>8) & 251
		*B(p.Add(a, v(u(f))+3)) = b(cu)
		w = 2
		goto b
	}
	if !(u(d) < 4294836224) {
		*B(p.Add(a, base.MemoryEA(m, v(u(f)), 5, 1))) = b(d)
		cv = i(u(d) >> 8)
		*B(p.Add(a, v(u(f))+4)) = b(cv)
		cw = i(u(d)>>16) & 253
		*B(p.Add(a, v(u(f))+3)) = b(cw)
		w = 3
		goto b
	}
	if !(u(d) < 4278190080) {
		*B(p.Add(a, base.MemoryEA(m, v(u(f)), 6, 1))) = b(d)
		cx = 254
		*B(p.Add(a, v(u(f))+3)) = b(cx)
		cy = i(u(d) >> 8)
		*B(p.Add(a, v(u(f))+5)) = b(cy)
		cz = i(u(d) >> 16)
		*B(p.Add(a, v(u(f))+4)) = b(cz)
		w = 4
		goto b
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 7, 1))) = b(d)
	cA = 240
	*B(p.Add(a, v(u(f))+3)) = b(cA)
	cB = i(u(d) >> 8)
	*B(p.Add(a, v(u(f))+6)) = b(cB)
	cC = i(u(d) >> 16)
	*B(p.Add(a, v(u(f))+5)) = b(cC)
	cD = i(u(d) >> 24)
	*B(p.Add(a, v(u(f))+4)) = b(cD)
	w = 5
	goto b
K:
	cG = *I(p.Add(a, v(u(al))+4))
	a8 = 0
	A = a8
	g = ak
	a9 = cG
	ba = a8
aj:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(a9+A)), 0, 4)))
	if 127 < u(e) {
		goto ak
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(e)
	x = 1
c:
	cX = *I(p.Add(a, u(j)))
	bb = cX + x
	*I(p.Add(a, u(j))) = bb
	bc = *I(p.Add(a, u(c)))
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 4, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(cY+A)), 0, 4)))
	if bd == 0 {
		goto al
	}
	cZ = *I(p.Add(a, u(bc)))
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(cZ+A)), 0, 4)))
	base.MemoryCopy(m, bb, c0, bd)
al:
	c1 = *I(p.Add(a, u(j)))
	am = *I(p.Add(a, u(c)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 4, 4)))
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(be+A)), 0, 4)))
	an = c1 + c2
	*I(p.Add(a, u(j))) = an
	bf = ba + 1
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 12, 4)))
	if u(bf) < u(bg) {
		A = A + 4
		g = an
		a9 = be
		ba = bf
		goto aj
	}
	U = i(u(bg+7) >> 3)
	bh = am
	ao = an
	goto L
ak:
	if !(16383 < u(e)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))) = b(e)
		cH = i(u(e)>>8) | 128
		*B(p.Add(a, u(g))) = b(cH)
		x = 2
		goto c
	}
	if !(2097151 < u(e)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))) = b(e)
		cI = i(u(e) >> 8)
		*B(p.Add(a, v(u(g))+1)) = b(cI)
		cJ = i(u(e)>>16) | 192
		*B(p.Add(a, u(g))) = b(cJ)
		x = 3
		goto c
	}
	if !(268435455 < u(e)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(g)), 3, 1))) = b(e)
		cK = i(u(e) >> 8)
		*B(p.Add(a, v(u(g))+2)) = b(cK)
		cL = i(u(e) >> 16)
		*B(p.Add(a, v(u(g))+1)) = b(cL)
		cM = i(u(e)>>24) | 224
		*B(p.Add(a, u(g))) = b(cM)
		x = 4
		goto c
	}
	if !(u(e) < 4294966272) {
		*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))) = b(e)
		cN = i(u(e)>>8) & 251
		*B(p.Add(a, u(g))) = b(cN)
		x = 2
		goto c
	}
	if !(u(e) < 4294836224) {
		*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))) = b(e)
		cO = i(u(e) >> 8)
		*B(p.Add(a, v(u(g))+1)) = b(cO)
		cP = i(u(e)>>16) & 253
		*B(p.Add(a, u(g))) = b(cP)
		x = 3
		goto c
	}
	if !(u(e) < 4278190080) {
		*B(p.Add(a, base.MemoryEA(m, v(u(g)), 3, 1))) = b(e)
		cQ = 254
		*B(p.Add(a, u(g))) = b(cQ)
		cR = i(u(e) >> 8)
		*B(p.Add(a, v(u(g))+2)) = b(cR)
		cS = i(u(e) >> 16)
		*B(p.Add(a, v(u(g))+1)) = b(cS)
		x = 4
		goto c
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 1))) = b(e)
	cT = 240
	*B(p.Add(a, u(g))) = b(cT)
	cU = i(u(e) >> 8)
	*B(p.Add(a, v(u(g))+3)) = b(cU)
	cV = i(u(e) >> 16)
	*B(p.Add(a, v(u(g))+2)) = b(cV)
	cW = i(u(e) >> 24)
	*B(p.Add(a, v(u(g))+1)) = b(cW)
	x = 5
	goto c
ag:
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))) = b(C)
	W = C
	bn = 1
	goto ah
ac:
	db = 65531
	*H(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 2))) = h(db)
	dc = *I(p.Add(a, v(u(c))+24))
	*I(p.Add(a, v(u(c))+24)) = dc + 2
	goto f
ad:
	ap = 3072
	goto ae
}
func Fn61309(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bX, c, bY, bZ, y, b0, b1, aD, b2, X, b3, b4, b5, aE, b6, aF i
	var aG, aH, aI, aJ, aK, Y, Z, aL, aM, aa, z, b7, aN, b8, aO, A i
	var aP, b9, ca, aQ, C, aR, cb, aS, cc, aT, n, aU, D, f, g, E i
	var r, h, aV, ab, aW, cd, aX, ce, cf, aY, ac, ad, aZ, a0, a1, a2 i
	var a3, a4, cg, ch, a5, a6, a7, ae, a8, a9, af, F, ag, G, ah, ai i
	var ba, ci, bb, cj, bc, bd, aj, be, bf, bg, ck, ak, bh, al, bi, cl i
	var H, K, bj, bk, am, bl, an, cm, L, N, bm, bn, bo, bp, cn, bq i
	var s, br, bs, co, cp, cq, bt, bu, cr, cs, o, ct, cu, cv, cw, bv i
	var cx, bw, cy, bx, l, cz, ao, ap, aq, cA, e, O, ar, q, P, t i
	var by, bz, bA, bB, Q, as, cB, cC, cD, bC, at, cE, cF, cG, R, au i
	var bD, cH, cI, cJ, bE, bF, bG, cK, d, cL, bH, cM, cN, cO, cP, cQ i
	var cR, S, bI, bJ, bK, cS, bL, cT, cU, w, cV, T, av, cW, aw, ax i
	var ay, cX, az, V, bM, cY, bN, cZ, aA, bO, c0, c1, c2, c3, bP, c4 i
	var c5, bQ, bR, c6, c7, bS, bT, bU i
	var bV, x, bW, aB, c8, c9, da, db, dc, W, aC, dd, de, df j
	_, _, _, _, _, _, _, _, _, _ = cg, cp, cr, cN, cP, cU, cW, c2, c4, c6
	bX = m.G0
	c = bX - 1728
	m.G0 = c
	base.MemoryFill(m, c+8, i(0), i(184))
	bY = Fn52070(m, c+704, l0, 9359917, 892623, 260)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	y = Fn52214(m, bY, 67108864, 0)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if -1 < y {
		goto j
	}
	b1 = m.G1
	aD = b1 + 496
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	bS = aD
	bT = b2
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(bS)), 0, 4))) = bT
	bU = 0
l:
	m.G0 = c + 1728
	return bU
j:
	X = 0
	b3 = Fn52077(m, c+8, y, 16384, 1, 0, X, 20, X)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if b3 == 0 {
		goto m
	}
	b5 = m.G1
	aE = b5 + 496
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	bQ = aE
	bR = b6
n:
	c6 = Fn52215(m, y, 0)
	a = m.M
	c7 = m.ExcPending
	if c7 == 0 {
		bS = bQ
		bT = bR
		goto k
	}
a:
	return 0
m:
	aF = c + 191
	aG = c + 704
	aH = 0
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if aI == aH {
		aa = aH
		goto o
	}
	aJ = 0
	aK = aI
	Y = l0
p:
	if aK&255 == 47 {
		goto q
	}
	Z = aJ
r:
	aL = Y + 1
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 1))))
	if aM != 0 {
		aJ = Z
		aK = aM
		Y = aL
		goto p
	}
	aa = Z
o:
	if aa != 0 {
		goto s
	}
	z = 0
t:
	b7 = Fn52068(m, aG, l0, l0+z)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4))) = b7 - aG
	aN = Fn52073(m, c+8, c+192, 511)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if aN == 0 {
		aS = X
		goto u
	}
	aO = aN
	A = 0
v:
	aP = aF + aO
	b9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 1))))
	if b9 != 10 {
		goto w
	}
	ca = 0
	*B(p.Add(a, u(aP))) = b(ca)
w:
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 1))))
	if aQ == 0 {
		C = A
		goto e
	}
	if aQ == 35 {
		C = A
		goto e
	}
	C = A + 1
e:
	aR = Fn52073(m, c+8, c+192, 511)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if aR != 0 {
		aO = aR
		A = C
		goto v
	}
	aS = C
u:
	bV = 0
	Fn52072(m, c+8, bV)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	aT = l2 & 32
	n = 0
	aU = c + 192
	D = aU | 15
	f = n
	g = aS
	x = bV
	E = n
	r = n
	h = 2
	aV = n
	ab = n
b:
	aW = Fn52073(m, c+8, c+192, 511)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if aW == 0 {
		goto x
	}
	aX = aF + aW
	ce = i(*B(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 1))))
	if ce != 10 {
		goto y
	}
	cf = 0
	*B(p.Add(a, u(aX))) = b(cf)
y:
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 1))))
	if aY == 0 {
		goto b
	}
	if aY != 35 {
		goto z
	}
	ac = aU | 1
	ad = 1020149
	aZ = 14
A:
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))))
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))))
	if a0 != a1 {
		goto B
	}
	a2 = 1
	a3 = aZ + -1
	if a3 != 0 {
		ac = ac + a2
		ad = ad + a2
		aZ = a3
		goto A
	}
	a4 = 0
C:
	if a4 != 0 {
		goto b
	}
	cg = 14890532
	ch = *I(p.Add(a, base.MemoryEA(m, 14890532, 0, 4)))
	if ch != 0 {
		goto D
	}
	N = 0
f:
	bm = 0
	if bm < N {
		goto E
	}
	bn = bm
F:
	aV = bn
	goto b
q:
	Z = Y
	goto r
s:
	z = aa - l0 + 1
	goto t
g:
	cY = m.G1
	bN = cY + 496
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 0, 4)))
	if bM != 3 {
		goto G
	}
	if V == 0 {
		goto H
	}
	aA = V<<4 + -16
	bO = V
I:
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(c0+aA)), 0, 4)))
	c2 = Fn61015(m, c1, 0)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	bP = bO + -1
	if bP != 0 {
		aA = aA + -16
		bO = bP
		goto I
	}
H:
	Fn9058(m, az)
	a = m.M
G:
	c4 = Fn52094(m, c+8)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	bQ = bN
	bR = cZ
	goto n
h:
	az = 0
	V = g
	bM = h
	goto g
c:
	cX = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(cX+496)), 0, 4))) = 143
	az = aw
	V = ax
	bM = ay
	goto g
x:
	if ab&1 != 0 {
		aw = f
		ax = g
		ay = h
		goto c
	}
	if f != 0 {
		d = f
		goto J
	}
	bG = Fn52206(m, 144, 48)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if bG == 0 {
		goto h
	}
	d = bG
J:
	W = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 8))) = W
	*I(p.Add(a, v(u(d))+60)) = r
	*I(p.Add(a, v(u(d))+44)) = aV
	cL = 1
	*B(p.Add(a, v(u(d))+64)) = b(cL)
	*J(p.Add(a, base.MemoryEA(m, v(u(d+88)), 0, 8))) = W
	*J(p.Add(a, base.MemoryEA(m, v(u(d+96)), 0, 8))) = W
	*J(p.Add(a, base.MemoryEA(m, v(u(d+104)), 0, 8))) = W
	bH = *I(p.Add(a, u(d)))
	*I(p.Add(a, v(u(d))+12)) = bH
	cM = *I(p.Add(a, v(u(d))+52))
	*I(p.Add(a, v(u(d))+52)) = cM & -32773
	*I(p.Add(a, v(u(d))+8)) = bH + g<<4
	cN = Fn52215(m, y, 0)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	cP = Fn52094(m, c+8)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 140, 4))) = 0
	cR = m.G0
	S = cR - 32
	bI = S + 16
	aC = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 8))) = aC
	bJ = S + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(bJ)), 0, 8))) = aC
	*J(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 8))) = aC
	dd = *J(p.Add(a, v(u(S))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+116)), 0, 8))) = dd
	de = *J(p.Add(a, u(bI)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+124)), 0, 8))) = de
	df = *J(p.Add(a, u(bJ)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+132)), 0, 8))) = df
	*I(p.Add(a, v(u(d))+76)) = d
	bK = 18400816
	cS = i(*B(p.Add(a, base.MemoryEA(m, 18400816, 0, 1))))
	if cS&15 != 0 {
		goto K
	}
	bL = 0
	cT = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, bK, i(4), 4))), base.Ui32(bL), base.Ui32(i(10))))
	if cT == bL {
		goto L
	}
K:
	cU = Fn9547(m, bK, 0)
	a = m.M
L:
	w = d + 68
	cV = 0
	T = *I(p.Add(a, base.MemoryEA(m, 0, 18527744, 4)))
	if T == cV {
		goto M
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	if av == 0 {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(av)), 4, 4))) = w
N:
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = av
	*I(p.Add(a, u(T))) = w
O:
	*I(p.Add(a, k[74])) = w
	*I(p.Add(a, v(u(d))+72)) = T
	cW = Fn9550(m, 18400816)
	a = m.M
	bU = d
	goto l
z:
	bo = 47
	bp = Fn9470(m, c+192, bo)
	a = m.M
	cn = i(*B(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 1))))
	if cn == bo {
		goto P
	}
	bq = 0
Q:
	if bq != 0 {
		goto R
	}
	s = 0
S:
	br = c + 704 + z + s
	if z+s == 1023 {
		goto T
	}
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+192+s)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(br)), 0, 1))) = b(bs)
	if bs != 0 {
		s = s + 1
		goto S
	}
U:
	cp = Fn52135(m, c+192, c+704)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
V:
	o = Fn61086(m, c+192, 0, l1, base.B2i32(l2 != n))
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if o != 0 {
		goto W
	}
	if aT == 0 {
		aw = f
		ax = g
		ay = h
		goto c
	}
	Fn61252(m, c+192)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	ab = 1
	goto b
B:
	a4 = a0 - a1
	goto C
D:
	a5 = *I(p.Add(a, base.MemoryEA(m, 14890532, 8, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 4)))
	if a6 != 0 {
		goto X
	}
	a7 = 0
	am = a7
	bl = a7
Y:
	an = 0
	if am == an {
		L = an
		goto d
	}
	cm = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	if cm == 0 {
		L = an
		goto d
	}
	if am != 1 {
		L = -1
		goto d
	}
	L = bl + 1
d:
	N = L
	goto f
X:
	ae = 0
	a8 = *I(p.Add(a, base.MemoryEA(m, 44, 15078284, 4)))
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	af = a6
	F = ae
	ag = ae
	G = ae
Z:
	if a9&255 != 0 {
		goto aa
	}
	bf = D
	bg = af
ab:
	ck = i(*B(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 1))))
	ak = bf
	bh = ck
ac:
	if bh&255 != 0 {
		goto ad
	}
	al = ak
ae:
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	if bi == 32 {
		goto af
	}
	if bi == 0 {
		goto ag
	}
	H = F
	K = ag
i:
	bj = G + 1
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(a5+bj<<2)), 0, 4)))
	if bk != 0 {
		af = bk
		F = H
		ag = K
		G = bj
		goto Z
	}
	am = H
	bl = K
	goto Y
aa:
	ah = D
	ai = af
	ba = a9
ah:
	ci = i(*B(p.Add(a, base.MemoryEA(m, v(u(a8+ba&255)), 0, 1))))
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))))
	cj = i(*B(p.Add(a, base.MemoryEA(m, v(u(a8+bb)), 0, 1))))
	if ci != cj {
		ak = ah
		bh = bb
		goto ac
	}
	bc = 1
	bd = ai + bc
	aj = ah + bc
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 1))))
	if be != 0 {
		ah = aj
		ai = bd
		ba = be
		goto ah
	}
	bf = aj
	bg = bd
	goto ab
ad:
	cl = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 1))))
	if cl != 0 {
		H = F
		K = ag
		goto i
	}
	H = F + 1
	K = G
	goto i
af:
	al = al + 1
	goto ae
ag:
	N = G + 1
	goto f
E:
	bn = N
	goto F
R:
	bt = c + 192
	bu = 9359917
	cr = Fn52070(m, bt, bt, bu, bu, 0)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto V
P:
	bq = bp
	goto Q
T:
	co = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(br)), 0, 1))) = b(co)
	goto U
W:
	if f == 0 {
		goto ai
	}
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 4)))
	cw = *I(p.Add(a, u(f)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 268, 4)))
	e = f
	O = bv
	ar = g
	q = E
	P = r
	t = h
	by = cw
	bz = cv
	bA = cx
aj:
	bB = by + ar<<4
	*J(p.Add(a, base.MemoryEA(m, v(u(bB)), 8, 8))) = x
	*I(p.Add(a, u(bB))) = o
	Q = ar + 1
	as = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	bW = *J(p.Add(a, base.MemoryEA(m, v(u(as)), 40, 8)))
	aB = bW + x
	if bz == bA {
		goto ak
	}
	if aT == 0 {
		aw = e
		ax = Q
		ay = t
		goto c
	}
	Fn61252(m, c+192)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	f = e
	g = Q
	x = aB
	E = q
	r = P
	h = t
	ab = 1
	goto b
ai:
	bw = g << 4
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(cy)), 336, 4)))
	l = Fn52206(m, bw+bx<<2+144, 48)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if l == 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 48, 4))) = g
	ao = l + 144
	*I(p.Add(a, u(l))) = ao
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 112, 4))) = ao + bw
	ap = *I(p.Add(a, u(o)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 268, 4)))
	*I(p.Add(a, v(u(l))+56)) = aq
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 304, 4)))
	e = l
	O = ap
	ar = 0
	q = bx
	P = cA
	t = 3
	by = ao
	bz = aq
	bA = aq
	goto aj
ak:
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 52, 4)))
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 528, 4)))
	*I(p.Add(a, v(u(e))+52)) = cC | cD
	c8 = *J(p.Add(a, v(u(e))+16))
	c9 = *J(p.Add(a, u(as)))
	*J(p.Add(a, v(u(e))+16)) = c8 + c9
	da = *J(p.Add(a, v(u(e))+24))
	db = *J(p.Add(a, v(u(as))+8))
	*J(p.Add(a, v(u(e))+24)) = da + db
	dc = *J(p.Add(a, v(u(e))+32))
	*J(p.Add(a, v(u(e))+32)) = dc + bW
	bC = *I(p.Add(a, v(u(O))+304))
	if u(P) < u(bC) {
		goto al
	}
	at = bC
am:
	if q == 0 {
		f = e
		g = Q
		x = aB
		E = q
		r = at
		h = t
		goto b
	}
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 4)))
	cF = *I(p.Add(a, v(u(e))+48))
	cG = *I(p.Add(a, v(u(O))+120))
	R = cE
	au = cG
	bD = q
an:
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	cJ = base.I32_div_u_s(cI, cF)
	*I(p.Add(a, u(R))) = cH + cJ
	bE = 4
	bF = bD + -1
	if bF != 0 {
		R = R + bE
		au = au + bE
		bD = bF
		goto an
	}
	f = e
	g = Q
	x = aB
	E = q
	r = at
	h = t
	goto b
al:
	at = P
	goto am
M:
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = 0
	goto O
}
func Fn61822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	var F u
	a := m.M
	var a0, ai, a1, aj, t, G, y j
	var ak, a2, f, a3, a4, a5, al, o, K, am, L, N, O, an, a6, g i
	var a7, P, a8, Q, ao, ap, R, S, aq, a9, T, z, ar, ba, as, bb i
	var W, at, au, bc, X, w, av, aw, bd, ax, be, bf, ay, n, bg, q i
	var A, bh, bi, az, bj, bk, bl, bm, bn, aA, bo, bp, aB, aC, bq, br i
	var bs, bt, bu, aD, bv, l, bw, Y, bx, Z, aE, aF, aa, ab, aG, by i
	var ac, C, aH, bz, aI, bA, ad, aJ, bB, aK, c, e, bC, bD, bE, aL i
	var aM, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT i
	var bU, aN, aO, aP, aQ, aR, aS, aT, aU, d, aV, bV, ae, r, af, bW i
	var x, ag, bX, aW, bY, bZ, ah, s, D, b0, b1, b2, b3, b4, b5, b6 i
	var aX, b7, b8, b9, ca, cb, aY, aZ, cc, cd, ce, cf, cg, E i
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a4, bf, bh, bi, bj, bk, bm, bu, bv, bD, bG, bM, bY, b0, b1, b2
	_, _, _, _ = b3, b5, b9, cc
	a0 = l3
	ak = 0
	a2 = m.G0
	f = a2 - 32
	m.G0 = f
	a3 = base.AtomicLoad32_8u(m, ak, i(18574845))
	if a3 != 1 {
		goto n
	}
	a4 = 0
	a5 = *I(p.Add(a, base.MemoryEA(m, 0, 18574840, 4)))
	*I(p.Add(a, k[75])) = a5 + 1
	E = ak
b:
	m.G0 = f + 32
	return E
n:
	al = 0
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, al, i(18574916), 4)))))
	if o == al {
		goto e
	}
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574852), 4)))))
	am = K + o
	if u(K) < u(am) {
		N = K
		O = am
		goto o
	}
	L = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, L, i(18574852), 4))), u(L))
	N = L
	O = o
o:
	if u(O) <= u(N) {
		goto e
	}
	an = N
p:
	a6 = base.I32_rem_u_s(an, o)
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, a6<<2, i(18574988), 4)))))
	if g == 0 {
		goto q
	}
	a7 = base.AtomicLoad32_8u(m, g, i(0))
	if a7 != 0 {
		goto f
	}
	P = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(72), 4)))))
	a8 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(68), 4)))))
	Q = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(i(1))))
	ao = Q + P
	if u(Q) < u(ao) {
		R = Q
		S = ao
		goto r
	}
	ap = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), u(ap))
	R = ap
	S = P
r:
	if u(S) <= u(R) {
		goto g
	}
	aq = R
s:
	F++
	if F&8191 == 0 {
		base.SpinRelax()
	}
	a9 = base.I32_rem_u_s(aq, P)
	T = a8 + a9*3904
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, T, i(464), 4)))))
	if z&3 != 0 {
		goto h
	}
	ar = z | 1
	ba = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, T, i(464), 4))), base.Ui32(z), base.Ui32(ar)))
	if ba != z {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f+28)), 0, 4))) = ar
	W = T
t:
	if W != 0 {
		aK = g
		c = W
		goto i
	}
q:
	at = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574852), 4))), base.Ui32(i(1))))
	if u(at) < u(O) {
		an = at
		goto p
	}
e:
	au = 0
	bc = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, au, i(18574980), 4)))))
	if u(bc) <= u(o) {
		goto j
	}
	X = o
	w = o<<2 + 18574988
u:
	av = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, w, i(0), 4)))))
	if av != 0 {
		l = av
		goto v
	}
	aw = 18576016
	bd = i(*B(p.Add(a, base.MemoryEA(m, 18576016, 0, 1))))
	if bd&15 != 0 {
		goto w
	}
	ax = 0
	be = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, aw, i(4), 4))), base.Ui32(ax), base.Ui32(i(10))))
	if be == ax {
		goto x
	}
w:
	bf = Fn9547(m, aw, 0)
	a = m.M
x:
	ay = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, w, i(0), 4)))))
	if ay != 0 {
		aD = ay
		goto y
	}
	n = Fn9012(m, 144)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	base.MemoryFill(m, n, i(0), i(144))
	q = 0
	A = 1
	base.AtomicStore32_8(m, q, i(18666816), A)
	bh = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, q, i(18666820), 4))), base.Ui32(A)))
	bi = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, q, i(18666840), 4))), base.Ui32(A)))
	az = 144
	bj = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, q, i(18666828), 4))), base.Ui32(az)))
	bk = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, q, i(18666848), 4))), base.Ui32(az)))
	bl = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, q, i(18666836), 4))), base.Ui32(A)))
	if bl != 0 {
		goto z
	}
	bm = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18666836), 4))), base.Ui32(i(1))))
z:
	bn = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18666844), 4))), base.Ui32(i(144))))
	if 143 < u(bn) {
		goto A
	}
	aA = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, aA, i(18666844), 4))), u(aA))
A:
	bo = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574980), 4)))))
	if u(X+1) < u(bo) {
		aB = 256
		goto B
	}
	bp = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574984), 4)))))
	aB = bp
B:
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, n, i(72), 4))), u(aB))
	aC = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18576012), 4)))))
	bq = Fn61639(m, aC, n)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq != 0 {
		goto C
	}
	bs = 18574840
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, n, i(76), 4))), u(bs))
	bt = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, w, i(0), 4))), u(n))
	bu = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, bt, i(18574916), 4))), base.Ui32(i(1))))
	aD = n
y:
	bv = Fn9550(m, 18576016)
	a = m.M
	l = aD
v:
	bw = base.AtomicLoad32_8u(m, l, i(0))
	if bw != 0 {
		goto k
	}
	Y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(72), 4)))))
	bx = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(68), 4)))))
	Z = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l, i(4), 4))), base.Ui32(i(1))))
	aE = Z + Y
	if u(Z) < u(aE) {
		aa = Z
		ab = aE
		goto D
	}
	aF = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(4), 4))), u(aF))
	aa = aF
	ab = Y
D:
	if u(ab) <= u(aa) {
		goto c
	}
	aG = aa
E:
	F++
	if F&8191 == 0 {
		base.SpinRelax()
	}
	by = base.I32_rem_u_s(aG, Y)
	ac = bx + by*3904
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ac, i(464), 4)))))
	if C&3 != 0 {
		goto l
	}
	aH = C | 1
	bz = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, ac, i(464), 4))), base.Ui32(C), base.Ui32(aH)))
	if bz != C {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f+28)), 0, 4))) = aH
	ad = ac
F:
	if ad != 0 {
		aK = l
		c = ad
		goto i
	}
	aJ = X + 1
	bB = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574980), 4)))))
	if u(bB) <= u(aJ) {
		goto j
	}
	X = aJ
	w = w + 4
	goto u
m:
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 3844, 8))) = y
	ce = 0
	*B(p.Add(a, v(u(c))+2179)) = b(ce)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+3852)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(c+3860)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(c+3868)), 0, 8))) = y
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4)))
	cg = cf&-4 + 6
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(464), 4))), u(cg))
	E = c
	goto b
G:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4))) = l0 + 177
	aZ = 16
	cc = Fn9423(m, c+2164, aZ, 202486, f+aZ)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto m
j:
	ca = 0
	cb = *I(p.Add(a, base.MemoryEA(m, 0, 18574840, 4)))
	aY = 1
	*I(p.Add(a, k[75])) = cb + aY
	base.AtomicStore32_8(m, ca, i(18574845), aY)
	E = au
	goto b
C:
	Fn61640(m, aC, n)
	a = m.M
	ah = 144
	Fn9018(m, n, ah)
	a = m.M
	s = 0
	D = 1
	base.AtomicStore32_8(m, s, i(18666816), D)
	b0 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, s, i(18666824), 4))), base.Ui32(D)))
	b1 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, s, i(18666836), 4))), base.Ui32(D)))
	b2 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, s, i(18666832), 4))), base.Ui32(ah)))
	b3 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, s, i(18666844), 4))), base.Ui32(ah)))
	b4 = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, s, i(18666840), 4))), base.Ui32(D)))
	if b4 != 0 {
		goto H
	}
	b5 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18666840), 4))), base.Ui32(i(1))))
H:
	b6 = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18666848), 4))), base.Ui32(i(144))))
	if 143 < u(b6) {
		goto I
	}
	aX = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, aX, i(18666848), 4))), u(aX))
I:
	b7 = 0
	b8 = *I(p.Add(a, base.MemoryEA(m, 0, 18574840, 4)))
	*I(p.Add(a, k[75])) = b8 + 1
	b9 = Fn9550(m, 18576016)
	a = m.M
	E = b7
	goto b
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 432, 4))) = aK
	e = 0
	ai = 1
	a1 = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, e, i(18695200), 8))), base.Ui64(ai)))
	aj = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 528, 8))) = aj
	*U(p.Add(a, v(u(c))+520)) = u(a0)
	*J(p.Add(a, v(u(c))+512)) = aj
	*J(p.Add(a, v(u(c))+504)) = a1
	*J(p.Add(a, v(u(c))+456)) = ai
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 540, 1))) = b(base.B2i32(bC&64 == e))
	bD = 2200
	bE = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(2200), 4)))))
	aL = -4
	aM = 6
	bF = bE&aL + aM
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(2200), 4))), u(bF))
	bG = 1408
	bH = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(1408), 4)))))
	bI = bH&aL + aM
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(1408), 4))), u(bI))
	bJ = i(*B(p.Add(a, v(u(l0))+4)))
	*B(p.Add(a, v(u(c))+436)) = b(bJ)
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 1))))
	*B(p.Add(a, v(u(c))+437)) = b(bK)
	bL = i(*B(p.Add(a, v(u(c))+437)))
	if bL != 1 {
		aN = e
		aO = e
		aP = e
		aQ = e
		aR = e
		aS = e
		aT = e
		aU = e
		goto J
	}
	bM = 0
	bN = i(*B(p.Add(a, base.MemoryEA(m, 0, 18690752, 1))))
	bO = i(*B(p.Add(a, k[76])))
	bP = i(*B(p.Add(a, k[77])))
	bQ = i(*B(p.Add(a, k[78])))
	bR = i(*B(p.Add(a, k[79])))
	bS = i(*B(p.Add(a, k[80])))
	bT = i(*B(p.Add(a, base.MemoryEA(m, 0, 18691328, 1))))
	bU = i(*B(p.Add(a, k[81])))
	aN = bU
	aO = bT
	aP = bS
	aQ = bR
	aR = bQ
	aS = bP
	aT = bO
	aU = bN
J:
	*B(p.Add(a, v(u(c))+445)) = b(aU)
	*B(p.Add(a, v(u(c))+444)) = b(aT)
	*B(p.Add(a, v(u(c))+443)) = b(aS)
	*B(p.Add(a, v(u(c))+442)) = b(aR)
	*B(p.Add(a, v(u(c))+441)) = b(aQ)
	*B(p.Add(a, v(u(c))+440)) = b(aP)
	*B(p.Add(a, v(u(c))+439)) = b(aO)
	*B(p.Add(a, v(u(c))+438)) = b(aN)
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1400, 4))) = d
	*B(p.Add(a, v(u(c))+1396)) = b(d)
	*I(p.Add(a, v(u(c))+1388)) = d
	*B(p.Add(a, v(u(c))+1384)) = b(d)
	*I(p.Add(a, v(u(c))+1376)) = d
	*B(p.Add(a, v(u(c))+1372)) = b(d)
	*I(p.Add(a, v(u(c))+1364)) = d
	*B(p.Add(a, v(u(c))+1360)) = b(d)
	*I(p.Add(a, v(u(c))+448)) = c + 680
	*I(p.Add(a, v(u(c))+536)) = l0
	*I(p.Add(a, u(c))) = d
	*H(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 2))) = h(d)
	*B(p.Add(a, v(u(c))+32)) = b(d)
	base.MemoryFill(m, c+40, i(0), i(392))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 3832, 8))) = 0
	aV = *I(p.Add(a, v(u(c))+3828))
	if aV == 0 {
		goto d
	}
	bV = 0
	ae = *I(p.Add(a, base.MemoryEA(m, 0, 18695420, 4)))
	if ae == bV {
		goto d
	}
	if ae == 0 {
		goto d
	}
	base.MemoryFill(m, aV, i(0), ae)
d:
	r = 0
	*B(p.Add(a, v(u(c))+3240)) = b(r)
	*I(p.Add(a, v(u(c))+3236)) = r
	*I(p.Add(a, v(u(c))+2160)) = r
	*I(p.Add(a, v(u(c))+1964)) = r
	*I(p.Add(a, v(u(c))+1768)) = r
	*I(p.Add(a, v(u(c))+1508)) = r
	base.MemoryFill(m, c+468, i(0), i(36))
	af = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+2196)), 0, 4))) = af
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2188)), 0, 8))) = t
	*J(p.Add(a, v(u(c))+2180)) = t
	*J(p.Add(a, v(u(c))+2204)) = t
	*B(p.Add(a, base.MemoryEA(m, v(u(c+2212)), 0, 1))) = b(af)
	*J(p.Add(a, v(u(c))+3752)) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(c+3760)), 0, 8))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(c+3768)), 0, 4))) = af
	Fn61824(m, c)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	x = 0
	*I(p.Add(a, v(u(c))+3824)) = x
	*I(p.Add(a, v(u(c))+3772)) = x
	G = 0
	*J(p.Add(a, v(u(c))+3360)) = G
	*I(p.Add(a, v(u(c))+3344)) = x
	*I(p.Add(a, v(u(c))+3296)) = x
	*J(p.Add(a, v(u(c))+3280)) = G
	*J(p.Add(a, v(u(c))+552)) = G
	ag = *I(p.Add(a, v(u(l0))+8))
	if ag&1 == x {
		goto K
	}
	*I(p.Add(a, v(u(l0))+172)) = c
K:
	if ag&2049 != 0 {
		goto G
	}
	if ag&1024 == 0 {
		aW = l1
		goto L
	}
	bX = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(196), 4))), base.Ui32(i(1))))
	aW = bX
L:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = aW
	bY = Fn9423(m, c+2164, 15, l0+177, f)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto m
f:
	W = 0
	goto t
g:
	bb = 1
	base.AtomicStore32_8(m, g, i(0), bb)
	goto f
h:
	as = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(i(1))))
	if u(as) < u(S) {
		aq = as
		goto s
	}
	goto g
a:
	return 0
k:
	ad = 0
	goto F
c:
	bA = 1
	base.AtomicStore32_8(m, l, i(0), bA)
	goto k
l:
	aI = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l, i(4), 4))), base.Ui32(i(1))))
	if u(aI) < u(ab) {
		aG = aI
		goto E
	}
	goto c
	goto c
}
func Fn65902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var cC, o, a8, a9, q, f, k, ba, c, ap, Z, cD, bb, aa, cE, aq i
	var bc, bd, aG, be, bf, d, ar, r, e, as, ab, aH, bg, cF, bh, bi i
	var cG, cH, bj, aI, cI, l, ac, aJ, bk, at, bl, bm, bn, A, bo, bp i
	var bq, br, bs, ad, C, cJ, cK, bt, aK, D, cL, cM, bu, s, au, bv i
	var bw, bx, by, bz, E, bA, bB, bC, bD, bE, ae, F, cN, cO, bF, aL i
	var G, cP, cQ, bG, aM, bH, cR, cS, cT, K, bI, af, bJ, av, cU, aN i
	var aO, L, aw, aP, cV, cW, bK, aQ, aR, ax, ay, t, az, aS, w, x i
	var bL, ag, cX, bM, N, O, bN, bO, bP, bQ, bR, bS, P, Q, bT, bU i
	var bV, aT, bW, aU, aV, cY, bX, bY, cZ, aW, c0, y, bZ, c1, b0, aA i
	var c2, g, aX, b1, aY, aB, aZ, R, a0, aC, ah, a1, b2, c3, b3, c4 i
	var c5, b4, a2, c6, b5, n, ai, a3, b6, aD, b7, b8, b9, S, ca, cb i
	var cc, cd, ce, aj, T, c7, c8, cf, a4, U, c9, da, cg, z, aE, ch i
	var ci, cj, ck, cl, V, cm, cn, co, cp, cq, ak, W, db, dc, cr, a5 i
	var X, dd, de, cs, a6, a7, ct, cu, df, Y, cv, dg, cw, dh, cx, aF i
	var al, am, an, ao, cy, cz, cA, cB i
	var di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx j
	_, _, _ = cH, cU, c5
	cC = m.G0
	o = cC - 16
	m.G0 = o
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	a9 = *I(p.Add(a, u(l2)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4))) = 0
	q = *I(p.Add(a, v(u(l0))+4))
	f = *I(p.Add(a, v(u(l0))+12))
	k = q + f
	ba = l3 + base.B2i32(l3 == k)
	c = l3 + l4
	ap = c + -8
	if u(ap) <= u(ba) {
		cy = l3
		cz = a8
		cA = a9
		goto t
	}
	Z = *I(p.Add(a, v(u(l0))+8))
	cD = *I(p.Add(a, v(u(l0))+16))
	bb = Z + f
	aa = c + -32
	cE = *I(p.Add(a, v(u(l0))+184))
	aq = i(1) << (uint(cE) % 32)
	bc = *I(p.Add(a, v(u(l0))+200))
	bd = 4
	if u(bd) < u(bc) {
		goto u
	}
	aG = bd
v:
	be = 6
	if u(aG) < u(be) {
		goto w
	}
	bf = be
x:
	d = l3
	ar = a8
	r = a9
	e = ba
y:
	as = e - q + 1
	ab = as - r
	if 4294967292 < u(ab-f) {
		goto b
	}
	aH = *I(p.Add(a, v(u(l0))+16))
	if u(aq) < u(as-aH) {
		goto z
	}
	bg = aH
A:
	cF = *I(p.Add(a, v(u(l0))+24))
	if cF != 0 {
		goto B
	}
	bh = bg
C:
	if u(as-bh) < u(r) {
		goto b
	}
	bi = e + 1
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 4)))
	cH = base.B2i32(u(ab) < u(f))
	if u(ab) < u(f) {
		goto D
	}
	bj = q
E:
	aI = bj + ab
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if cG != cI {
		goto b
	}
	l = e + 5
	ac = aI + 4
	if u(ab) < u(f) {
		goto F
	}
	aJ = c
G:
	bk = l + (aJ - ac)
	if u(bk) < u(c) {
		goto H
	}
	at = c
I:
	bl = at + -3
	if u(bl) <= u(l) {
		ad = ac
		C = l
		goto e
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if bm != bn {
		goto J
	}
	A = 0
K:
	bo = e + 9 + A
	if u(bl) <= u(bo) {
		goto L
	}
	bp = A + 4
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(aI+8+A)), 0, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 4)))
	if bq == br {
		A = bp
		goto K
	}
	s = i(u(base.I32_ctz(br^bq))>>3) + bp
f:
	if ac+s != aJ {
		bH = s
		goto M
	}
	au = l + s
	bv = c + -3
	if u(au) < u(bv) {
		goto N
	}
	ae = k
	F = au
O:
	if u(c+-1) <= u(F) {
		aL = ae
		G = F
		goto g
	}
	cN = i(*H(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 2))))
	cO = i(*H(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 2))))
	if cN != cO {
		aL = ae
		G = F
		goto g
	}
	bF = 2
	aL = ae + bF
	G = F + bF
g:
	if u(c) <= u(G) {
		bG = G
		goto P
	}
	cP = i(*B(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 1))))
	cQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	bG = G + base.B2i32(cP == cQ)
P:
	aM = bG - au
h:
	bH = aM + s
M:
	ax = ar
	ay = r
	t = bi
	az = bH + 4
	aS = 1
i:
	w = t - d
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if u(aa) < u(t) {
		goto Q
	}
	di = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	bL = 8
	dj = *J(p.Add(a, base.MemoryEA(m, v(u(d+bL)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x+bL)), 0, 8))) = dj
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = di
	ag = *I(p.Add(a, v(u(l1))+12))
	if 16 < u(w) {
		goto R
	}
	*I(p.Add(a, v(u(l1))+12)) = ag + w
	cX = *I(p.Add(a, v(u(l1))+4))
	y = cX
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = aS
	*H(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 2))) = h(w)
	bZ = az + -3
	if u(bZ) < 65536 {
		goto S
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4))) = 2
	c1 = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = (y - c1) >> 3
S:
	*H(p.Add(a, base.MemoryEA(m, v(u(y)), 6, 2))) = h(bZ)
	b0 = y + 8
	*I(p.Add(a, v(u(l1))+4)) = b0
	aA = t + az
	c2 = *I(p.Add(a, v(u(l0))+220))
	if c2 == 0 {
		goto T
	}
	*I(p.Add(a, v(u(l0))+220)) = 0
T:
	if u(aA) <= u(ap) {
		goto U
	}
	al = aA
	am = ax
	an = ay
	ao = aA
c:
	if u(ao) < u(ap) {
		d = al
		ar = am
		r = an
		e = ao
		goto y
	}
	cy = al
	cz = am
	cA = an
t:
	*I(p.Add(a, v(u(l2))+4)) = cz
	*I(p.Add(a, u(l2))) = cA
	m.G0 = o + 16
	return c - cy
u:
	aG = bc
	goto v
w:
	bf = aG
	goto x
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4))) = 999999999
	switch bf + -4 {
	default:
	case 1:
		goto V
	case 2:
		goto W
	}
	cR = Fn65903(m, l0, e, c, o+12)
	a = m.M
	K = cR
k:
	if 3 < u(K) {
		goto X
	}
	bI = e - d
	*I(p.Add(a, v(u(l0))+220)) = base.B2i32(2303 < u(bI))
	al = d
	am = ar
	an = r
	ao = e + i(u(bI)>>8) + 1
	goto c
z:
	bg = as - aq
	goto A
B:
	bh = aH
	goto C
D:
	bj = Z
	goto E
F:
	aJ = bb
	goto G
J:
	s = i(u(base.I32_ctz(bn^bm)) >> 3)
	goto f
e:
	if u(at+-1) <= u(C) {
		aK = ad
		D = C
		goto l
	}
	cJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 2))))
	cK = i(*H(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 2))))
	if cJ != cK {
		aK = ad
		D = C
		goto l
	}
	bt = 2
	aK = ad + bt
	D = C + bt
l:
	if u(at) <= u(D) {
		bu = D
		goto Y
	}
	cL = i(*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 1))))
	cM = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	bu = D + base.B2i32(cL == cM)
Y:
	s = bu - l
	goto f
H:
	at = bk
	goto I
L:
	bs = 4
	ad = ac + A + bs
	C = l + A + bs
	goto e
Z:
	aM = i(u(base.I32_ctz(bx^bw)) >> 3)
	goto h
N:
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	if bw != bx {
		goto Z
	}
	by = 4
	bz = l + s
	E = 0
aa:
	bA = bz + by + E
	if u(bv) <= u(bA) {
		goto ab
	}
	bB = E + 4
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(k+by+E)), 0, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 0, 4)))
	if bC == bD {
		E = bB
		goto aa
	}
	aM = i(u(base.I32_ctz(bD^bC))>>3) + bB
	goto h
ab:
	bE = 4
	ae = k + E + bE
	F = bz + E + bE
	goto O
W:
	cT = Fn65905(m, l0, e, c, o+12)
	a = m.M
	K = cT
	goto k
V:
	cS = Fn65904(m, l0, e, c, o+12)
	a = m.M
	K = cS
	goto k
X:
	af = *I(p.Add(a, v(u(o))+12))
	if !(4 <= u(af)) {
		ax = ar
		ay = r
		t = e
		az = K
		aS = af
		goto i
	}
	if u(e) <= u(d) {
		goto m
	}
	bJ = e - (af + q)
	av = bJ + 3
	cU = base.B2i32(u(av) < u(f))
	if u(av) < u(f) {
		goto ac
	}
	aN = q
ad:
	if u(av) < u(f) {
		goto ae
	}
	aO = k
af:
	if u(aN+av) <= u(aO) {
		goto m
	}
	L = e + -1
	aw = aN + bJ + 2
	aP = K
ag:
	cV = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	cW = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 1))))
	if cV != cW {
		goto ah
	}
	bK = aP + 1
	if u(L) <= u(d) {
		goto ai
	}
	if u(aO) < u(aw) {
		L = L + -1
		aw = aw + -1
		aP = bK
		goto ag
	}
ai:
	aQ = L + 0
	aR = bK
n:
	ax = r
	ay = af + -3
	t = aQ
	az = aR
	aS = af
	goto i
m:
	aQ = e
	aR = K
	goto n
ac:
	aN = Z
	goto ad
ae:
	aO = Z + cD
	goto af
ah:
	aQ = L + 1
	aR = aP
	goto n
a:
	cZ = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l1))+12)) = cZ + w
	aW = *I(p.Add(a, v(u(l1))+4))
	if u(w) < 65536 {
		y = aW
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4))) = 1
	c0 = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = (aW - c0) >> 3
	y = aW
	goto j
Q:
	if u(aa) < u(d) {
		aT = d
		bW = x
		goto aj
	}
	dq = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	bQ = 8
	dr = *J(p.Add(a, base.MemoryEA(m, v(u(d+bQ)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x+bQ)), 0, 8))) = dr
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = dq
	bR = aa - d
	bS = x + bR
	if bR < 17 {
		goto ak
	}
	P = x + 16
	Q = d + 32
al:
	ds = *J(p.Add(a, base.MemoryEA(m, v(u(Q+-16)), 0, 8)))
	bT = 8
	dt = *J(p.Add(a, base.MemoryEA(m, v(u(Q+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(P+bT)), 0, 8))) = dt
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = ds
	du = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8)))
	dv = *J(p.Add(a, base.MemoryEA(m, v(u(Q+bT)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(P+24)), 0, 8))) = dv
	*J(p.Add(a, base.MemoryEA(m, v(u(P+16)), 0, 8))) = du
	bU = 32
	bV = P + bU
	if u(bV) < u(bS) {
		P = bV
		Q = Q + bU
		goto al
	}
ak:
	aT = aa
	bW = bS
aj:
	if u(t) <= u(aT) {
		goto a
	}
	aU = aT
	aV = bW
am:
	cY = i(*B(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 1))) = b(cY)
	bX = 1
	bY = aU + bX
	if bY != t {
		aU = bY
		aV = aV + bX
		goto am
	}
	goto a
R:
	dk = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8)))
	bM = 24
	dl = *J(p.Add(a, base.MemoryEA(m, v(u(d+bM)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ag+bM)), 0, 8))) = dl
	*J(p.Add(a, base.MemoryEA(m, v(u(ag)), 16, 8))) = dk
	if w < 33 {
		goto a
	}
	N = ag + 32
	O = d + 48
an:
	dm = *J(p.Add(a, base.MemoryEA(m, v(u(O+-16)), 0, 8)))
	bN = 8
	dn = *J(p.Add(a, base.MemoryEA(m, v(u(O+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(N+bN)), 0, 8))) = dn
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = dm
	do = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8)))
	dp = *J(p.Add(a, base.MemoryEA(m, v(u(O+bN)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(N+24)), 0, 8))) = dp
	*J(p.Add(a, base.MemoryEA(m, v(u(N+16)), 0, 8))) = do
	bO = 32
	bP = N + bO
	if u(bP) < u(ag+w) {
		N = bP
		O = O + bO
		goto an
	}
	goto a
U:
	aX = aA
	aY = b0
	aZ = ay
	a0 = ax
	g = aX
	b1 = aY
	aB = aZ
	R = a0
ao:
	aC = g - q
	ah = aC - R
	if 4294967292 < u(ah-f) {
		goto d
	}
	a1 = *I(p.Add(a, v(u(l0))+16))
	if u(aq) < u(aC-a1) {
		goto ap
	}
	b2 = a1
aq:
	c3 = *I(p.Add(a, v(u(l0))+24))
	if c3 != 0 {
		goto ar
	}
	b3 = b2
as:
	if u(aC-b3) < u(R) {
		goto d
	}
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	c5 = base.B2i32(u(ah) < u(f))
	if u(ah) < u(f) {
		goto at
	}
	b4 = q
au:
	a2 = b4 + ah
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4)))
	if c4 != c6 {
		goto d
	}
	b5 = 4
	n = g + b5
	ai = a2 + b5
	if u(ah) < u(f) {
		goto av
	}
	a3 = c
aw:
	b6 = n + (a3 - ai)
	if u(b6) < u(c) {
		goto ax
	}
	aD = c
ay:
	b7 = aD + -3
	if u(b7) <= u(n) {
		aj = ai
		T = n
		goto o
	}
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if b8 != b9 {
		goto az
	}
	cB = 8
	S = 0
aA:
	ca = g + cB + S
	if u(b7) <= u(ca) {
		goto aB
	}
	cb = S + 4
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(a2+cB+S)), 0, 4)))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 0, 4)))
	if cc == cd {
		S = cb
		goto aA
	}
	z = i(u(base.I32_ctz(cd^cc))>>3) + cb
p:
	if ai+z != a3 {
		a7 = z
		goto aC
	}
	aE = n + z
	ch = c + -3
	if u(aE) < u(ch) {
		goto aD
	}
	ak = k
	W = aE
aE:
	if u(c+-1) <= u(W) {
		a5 = ak
		X = W
		goto q
	}
	db = i(*H(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 2))))
	dc = i(*H(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 2))))
	if db != dc {
		a5 = ak
		X = W
		goto q
	}
	cr = 2
	a5 = ak + cr
	X = W + cr
q:
	if u(c) <= u(X) {
		cs = X
		goto aF
	}
	dd = i(*B(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 1))))
	de = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	cs = X + base.B2i32(dd == de)
aF:
	a6 = cs - aE
r:
	a7 = a6 + z
aC:
	if u(aa) < u(g) {
		Y = b1
		goto aG
	}
	dw = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	ct = *I(p.Add(a, v(u(l1))+12))
	cu = 8
	dx = *J(p.Add(a, base.MemoryEA(m, v(u(g+cu)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ct+cu)), 0, 8))) = dx
	*J(p.Add(a, base.MemoryEA(m, v(u(ct)), 0, 8))) = dw
	df = *I(p.Add(a, v(u(l1))+4))
	Y = df
aG:
	cv = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = cv
	dg = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 2))) = h(dg)
	cw = a7 + cv
	if u(cw) < 65536 {
		goto aH
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4))) = 2
	dh = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = (Y - dh) >> 3
aH:
	*H(p.Add(a, base.MemoryEA(m, v(u(Y)), 6, 2))) = h(cw)
	cx = Y + 8
	*I(p.Add(a, v(u(l1))+4)) = cx
	aF = g + a7 + 4
	if u(aF) <= u(ap) {
		aX = aF
		aY = cx
		aZ = R
		a0 = aB
		g = aX
		b1 = aY
		aB = aZ
		R = a0
		goto ao
	}
	al = aF
	am = aB
	an = R
	ao = aF
	goto c
d:
	al = g
	am = R
	an = aB
	ao = g
	goto c
ap:
	b2 = aC - aq
	goto aq
ar:
	b3 = a1
	goto as
at:
	b4 = Z
	goto au
av:
	a3 = bb
	goto aw
az:
	z = i(u(base.I32_ctz(b9^b8)) >> 3)
	goto p
o:
	if u(aD+-1) <= u(T) {
		a4 = aj
		U = T
		goto s
	}
	c7 = i(*H(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 2))))
	c8 = i(*H(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 2))))
	if c7 != c8 {
		a4 = aj
		U = T
		goto s
	}
	cf = 2
	a4 = aj + cf
	U = T + cf
s:
	if u(aD) <= u(U) {
		cg = U
		goto aI
	}
	c9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 1))))
	da = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	cg = U + base.B2i32(c9 == da)
aI:
	z = cg - n
	goto p
ax:
	aD = b6
	goto ay
aB:
	ce = 4
	aj = ai + S + ce
	T = n + S + ce
	goto o
aJ:
	a6 = i(u(base.I32_ctz(cj^ci)) >> 3)
	goto r
aD:
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	if ci != cj {
		goto aJ
	}
	ck = 4
	cl = n + z
	V = 0
aK:
	cm = cl + ck + V
	if u(ch) <= u(cm) {
		goto aL
	}
	cn = V + 4
	co = *I(p.Add(a, base.MemoryEA(m, v(u(k+ck+V)), 0, 4)))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(cm)), 0, 4)))
	if co == cp {
		V = cn
		goto aK
	}
	a6 = i(u(base.I32_ctz(cp^co))>>3) + cn
	goto r
aL:
	cq = 4
	ak = k + V + cq
	W = cl + V + cq
	goto aE
}
func Fn65907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b5, P, e, c, b6, aB, ac, aC, b7, ad, aD, aE, aF, aG, ae, Q i
	var R, b8, S, x, T, aH, aI, aJ, b9, ca, aK, af, aL, aM, aN, ag i
	var aO, aP, cb, cc, ah, ai, k, aQ, aR, aS, aT, aU, aV, aj, cd, ce i
	var U, aW, cf, aX, V, ak, al, cg, ch, y, aY, aZ, ci, cj, a0, am i
	var a1, a2, a3, an, a4, a5, a6, ck, cl, cm, z, a7, a8, W, cn, a9 i
	var X, A, ao, co, ba, bb, bc, bd, be, bf, bg, bh, bi, ap, C, bj i
	var bk, bl, aq, Y, D, bm, bn, ar, bo, bp, bq, br, d, bs, f, as i
	var E, at, cp, cq, bt, bu, Z, bv, au, bw, bx, by, av, cr, cs, F i
	var bz, aa, bA, bB, bC, l, bD, bE, bF, bG, bH, G, n, ct, cu, bI i
	var aw, o, cv, cw, bJ, g, ab, bK, bL, bM, bN, bO, q, bP, bQ, bR i
	var bS, bT, K, r, cx, cy, bU, ax, s, cz, cA, bV, ay, bW, L, t i
	var cB, cC, bX, az, w, cD, cE, bY, h, N, bZ, aA, b0 i
	var b1, b2, b3, O, b4 j
	b5 = m.G0
	P = b5 - 256
	m.G0 = P
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = l1 - e
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	aB = i(1) << (uint(b6) % 32)
	ac = *I(p.Add(a, v(u(l0))+16))
	if u(aB) < u(c-ac) {
		goto l
	}
	aC = ac
m:
	b7 = *I(p.Add(a, v(u(l0))+24))
	ad = *I(p.Add(a, v(u(l0))+12))
	aD = *I(p.Add(a, v(u(l0))+8))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	aF = 4
	if u(aE) < u(aF) {
		goto n
	}
	aG = aF
o:
	b1 = *J(p.Add(a, v(u(l0))+80))
	ae = *I(p.Add(a, v(u(l0))+36))
	Q = *I(p.Add(a, v(u(l0))+40))
	R = *I(p.Add(a, v(u(l0))+92))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	if b8 != 0 {
		goto p
	}
	S = l0 + 44
	x = *I(p.Add(a, v(u(l0))+28))
	if 385 <= u(c-x) {
		goto q
	}
	V = x
	ak = Q
	al = R
d:
	if u(c) <= u(V) {
		goto r
	}
	cg = *I(p.Add(a, v(u(l0))+4))
	ch = *I(p.Add(a, v(u(l0))+36))
	y = V
s:
	aY = S + y&7<<2
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 4)))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(cg+8+y)), 0, 4)))
	cj = *I(p.Add(a, v(u(l0))+80))
	*I(p.Add(a, u(aY))) = i(u(ci*-1640531535^cj) >> (uint(24-ch) % 32))
	a0 = i(u(aZ)>>4) & 268435440
	am = ak + a0
	a1 = 15
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 1))))
	if a2&a1 == 1 {
		goto t
	}
	a3 = 0
u:
	an = a3 + (a2+-1)&15
	*B(p.Add(a, u(am))) = b(an)
	*B(p.Add(a, base.MemoryEA(m, v(u(am+an)), 0, 1))) = b(aZ)
	a4 = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(al+a0<<(uint(a4)%32)+an<<(uint(a4)%32))), 0, 4))) = y
	a5 = y + 1
	if u(a5) < u(c) {
		y = a5
		goto s
	}
r:
	*I(p.Add(a, v(u(l0))+28)) = c
	a6 = S + c&7<<2
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 4)))
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(e+c)), 8, 4)))
	*I(p.Add(a, u(a6))) = i(u(cl*-1640531535^base.I32_wrap_i64(b1)) >> (uint(24-ae) % 32))
	z = ck
v:
	if b7 != 0 {
		goto w
	}
	a7 = aC
x:
	a8 = aD + ad
	W = e + ad
	cn = *I(p.Add(a, v(u(l0))+88))
	*I(p.Add(a, v(u(l0))+88)) = cn + z
	a9 = i(u(z)>>4) & 268435440
	X = Q + a9
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	ao = 20
	b2 = 0
y:
	co = *I(p.Add(a, base.MemoryEA(m, v(u(X+ao+-8)), 0, 4)))
	ba = co ^ z&255*16843009
	bb = -2139062144
	b3 = b2<<4 | base.I64_extend_i32_u(i(u((ba|bb+-16843009|ba)&bb*2113665)>>28))
	bc = ao + -4
	if 7 < u(bc) {
		ao = bc
		b2 = b3
		goto y
	}
	bd = R + a9<<2
	be = base.I32_wrap_i64(b3)
	bf = 65535
	if be&bf == bf {
		D = 0
		goto a
	}
	bg = be ^ -1
	bh = 15
	bi = 0
	O = base.I64_extend_i32_u(i(j(i(u(bg&65535)>>(uint(A&bh)%32)))|j(bg<<(uint((bi-A)&bh)%32)))) & 65535
	ap = i(1) << (uint(aG) % 32)
	C = bi
z:
	if O == 0 {
		goto A
	}
	bj = base.I32_ctz(base.I32_wrap_i64(O))
B:
	bk = (bj + A) & 15
	if bk == 0 {
		aq = ap
		Y = C
		goto C
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bd+bk<<2)), 0, 4)))
	if u(bl) < u(a7) {
		D = C
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(P+C<<2)), 0, 4))) = bl
	aq = ap + -1
	Y = C + 1
C:
	b4 = (O + -1) & O
	if b4 == 0 {
		D = Y
		goto a
	}
	if aq != 0 {
		O = b4
		ap = aq
		C = Y
		goto z
	}
	D = Y
a:
	bm = 15
	if A&bm == 1 {
		goto D
	}
	bn = 0
E:
	ar = bn + (A+-1)&15
	*B(p.Add(a, u(X))) = b(ar)
	*B(p.Add(a, base.MemoryEA(m, v(u(X+ar)), 0, 1))) = b(z)
	bo = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(l0))+28)) = bo + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(bd+ar<<2)), 0, 4))) = bo
	if D != 0 {
		goto F
	}
	aA = 3
e:
	m.G0 = P + 256
	return aA
l:
	aC = c - aB
	goto m
n:
	aG = aE
	goto o
p:
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, v(u(l0))+28)) = c
	z = i(u(cm*-1640531535^base.I32_wrap_i64(b1)) >> (uint(24-ae) % 32))
	goto v
q:
	if 4294967199 < u(x) {
		ah = Q
		ai = R
		goto G
	}
	T = 0
H:
	aH = x + T
	aI = S + aH&7<<2
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(e+8+x+T)), 0, 4)))
	ca = *I(p.Add(a, v(u(l0))+80))
	*I(p.Add(a, u(aI))) = i(u(b9*-1640531535^ca) >> (uint(24-ae) % 32))
	aK = i(u(aJ)>>4) & 268435440
	af = Q + aK
	aL = 15
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))))
	if aM&aL == 1 {
		goto I
	}
	aN = 0
J:
	ag = aN + (aM+-1)&15
	*B(p.Add(a, u(af))) = b(ag)
	*B(p.Add(a, base.MemoryEA(m, v(u(af+ag)), 0, 1))) = b(aJ)
	aO = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(R+aK<<(uint(aO)%32)+ag<<(uint(aO)%32))), 0, 4))) = aH
	aP = T + 1
	if aP != 96 {
		T = aP
		goto H
	}
	cb = *I(p.Add(a, v(u(l0))+40))
	cc = *I(p.Add(a, v(u(l0))+92))
	ah = cb
	ai = cc
G:
	k = c + -32
	aQ = 1
	aR = l1 + aQ
	aS = e + k
	aT = aR - aS + aQ
	aU = 8
	if u(aT) < u(aU) {
		goto K
	}
	aV = aU
L:
	if u(aR) < u(aS) {
		goto M
	}
	aj = aV
N:
	if u(k+aj) <= u(k) {
		V = k
		ak = ah
		al = ai
		goto d
	}
	cd = *I(p.Add(a, v(u(l0))+36))
	ce = *I(p.Add(a, v(u(l0))+80))
	U = k
	aW = aj
O:
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(e+U)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(S+U&7<<2)), 0, 4))) = i(u(cf*-1640531535^ce) >> (uint(24-cd) % 32))
	aX = aW + -1
	if aX != 0 {
		U = U + 1
		aW = aX
		goto O
	}
	V = k
	ak = ah
	al = ai
	goto d
I:
	aN = aL
	goto J
K:
	aV = aT
	goto L
M:
	aj = 0
	goto N
t:
	a3 = a1
	goto u
w:
	a7 = ac
	goto x
A:
	bj = 0
	goto B
D:
	bn = bm
	goto E
F:
	bp = -3
	bq = 4
	br = 3
	d = l1 + bq
	bs = l2 + bp
	f = br
	as = 0
P:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(P+as<<2)), 0, 4)))
	if u(E) < u(ad) {
		goto Q
	}
	at = e + E
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(at+f+-3)), 0, 4)))
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(l1+bp+f)), 0, 4)))
	if cp != cq {
		N = f
		goto b
	}
	if u(l1) < u(bs) {
		goto R
	}
	L = at
	t = l1
S:
	if u(l2+-1) <= u(t) {
		az = L
		w = t
		goto f
	}
	cB = i(*H(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 2))))
	cC = i(*H(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 2))))
	if cB != cC {
		az = L
		w = t
		goto f
	}
	bX = 2
	az = L + bX
	w = t + bX
f:
	if u(l2) <= u(w) {
		bY = w
		goto T
	}
	cD = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))))
	cE = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	bY = w + base.B2i32(cD == cE)
T:
	h = bY - l1
c:
	if u(h) <= u(f) {
		N = f
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c + br - E
	if l1+h == l2 {
		aA = h
		goto e
	}
	N = h
b:
	bZ = as + 1
	if bZ != D {
		f = N
		as = bZ
		goto P
	}
	aA = N
	goto e
U:
	h = i(u(base.I32_ctz(bu^bt)) >> 3)
	goto c
Q:
	av = aD + E
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if cr != cs {
		N = f
		goto b
	}
	F = av + 4
	bz = d + (a8 - F)
	if u(bz) < u(l2) {
		goto V
	}
	aa = l2
W:
	bA = aa + -3
	if u(bA) <= u(d) {
		G = F
		n = d
		goto g
	}
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if bB != bC {
		goto X
	}
	b0 = 8
	l = 0
Y:
	bD = l1 + b0 + l
	if u(bA) <= u(bD) {
		goto Z
	}
	bE = l + 4
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(av+b0+l)), 0, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 0, 4)))
	if bF == bG {
		l = bE
		goto Y
	}
	g = i(u(base.I32_ctz(bG^bF))>>3) + bE
h:
	if F+g != a8 {
		bW = g
		goto aa
	}
	ab = d + g
	bK = l2 + -3
	if u(ab) < u(bK) {
		goto ab
	}
	K = W
	r = ab
ac:
	if u(l2+-1) <= u(r) {
		ax = K
		s = r
		goto i
	}
	cx = i(*H(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 2))))
	cy = i(*H(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 2))))
	if cx != cy {
		ax = K
		s = r
		goto i
	}
	bU = 2
	ax = K + bU
	s = r + bU
i:
	if u(l2) <= u(s) {
		bV = s
		goto ad
	}
	cz = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 1))))
	cA = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	bV = s + base.B2i32(cz == cA)
ad:
	ay = bV - ab
j:
	bW = ay + g
aa:
	h = bW + 4
	goto c
R:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if bt != bu {
		goto U
	}
	Z = 0
ae:
	bv = e + bq + E + Z
	au = d + Z
	if u(bs) <= u(au) {
		L = bv
		t = au
		goto S
	}
	bw = Z + 4
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 0, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	if bx == by {
		Z = bw
		goto ae
	}
	h = i(u(base.I32_ctz(by^bx))>>3) + bw
	goto c
X:
	g = i(u(base.I32_ctz(bC^bB)) >> 3)
	goto h
g:
	if u(aa+-1) <= u(n) {
		aw = G
		o = n
		goto k
	}
	ct = i(*H(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 2))))
	cu = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 2))))
	if ct != cu {
		aw = G
		o = n
		goto k
	}
	bI = 2
	aw = G + bI
	o = n + bI
k:
	if u(aa) <= u(o) {
		bJ = o
		goto af
	}
	cv = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 1))))
	cw = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	bJ = o + base.B2i32(cv == cw)
af:
	g = bJ - d
	goto h
V:
	aa = bz
	goto W
Z:
	bH = 4
	G = F + l + bH
	n = d + l + bH
	goto g
ag:
	ay = i(u(base.I32_ctz(bM^bL)) >> 3)
	goto j
ab:
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	if bL != bM {
		goto ag
	}
	bN = 4
	bO = d + g
	q = 0
ah:
	bP = bO + bN + q
	if u(bK) <= u(bP) {
		goto ai
	}
	bQ = q + 4
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(W+bN+q)), 0, 4)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 0, 4)))
	if bR == bS {
		q = bQ
		goto ah
	}
	ay = i(u(base.I32_ctz(bS^bR))>>3) + bQ
	goto j
ai:
	bT = 4
	K = W + q + bT
	r = bO + q + bT
	goto ac
}
func Fn65912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b4, O, e, c, b5, aD, ad, aE, b6, ae, aF, aG, aH, aI, af, P i
	var Q, b7, R, x, S, aJ, aK, aL, aM, aN, ag, aO, aP, aQ, ah, aR i
	var aS, b8, b9, ai, aj, k, aT, aU, aV, aW, aX, aY, ak, ca, T, aZ i
	var a0, V, al, am, cb, cc, y, a1, a2, a3, a4, an, a5, a6, a7, ao i
	var a8, a9, ba, cd, z, bb, bc, W, ce, bd, X, Y, ap, cf, be, bf i
	var bg, bh, aq, A, bi, bj, bk, bl, ar, Z, C, bm, bn, as, bo, bp i
	var bq, br, d, bs, f, at, D, au, cg, ch, bt, bu, aa, bv, av, bw i
	var bx, by, aw, ci, cj, E, bz, ab, bA, bB, bC, l, bD, bE, bF, bG i
	var bH, F, n, ck, cl, bI, ax, o, cm, cn, bJ, g, ac, bK, bL, bM i
	var bN, bO, q, bP, bQ, bR, bS, bT, G, r, co, cp, bU, ay, s, cq i
	var cr, bV, az, bW, K, t, cs, ct, bX, aA, w, cu, cv, bY, h, L i
	var bZ, aB, b0 i
	var b1, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, b2, aC, N j
	var b3 j
	b4 = m.G0
	O = b4 - 256
	m.G0 = O
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = l1 - e
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	aD = i(1) << (uint(b5) % 32)
	ad = *I(p.Add(a, v(u(l0))+16))
	if u(aD) < u(c-ad) {
		goto l
	}
	aE = ad
m:
	b6 = *I(p.Add(a, v(u(l0))+24))
	ae = *I(p.Add(a, v(u(l0))+12))
	aF = *I(p.Add(a, v(u(l0))+8))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	aH = 6
	if u(aG) < u(aH) {
		goto n
	}
	aI = aH
o:
	b1 = *J(p.Add(a, v(u(l0))+80))
	af = *I(p.Add(a, v(u(l0))+36))
	P = *I(p.Add(a, v(u(l0))+40))
	Q = *I(p.Add(a, v(u(l0))+92))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	if b7 != 0 {
		goto p
	}
	R = l0 + 44
	x = *I(p.Add(a, v(u(l0))+28))
	if 385 <= u(c-x) {
		goto q
	}
	V = x
	al = P
	am = Q
d:
	if u(c) <= u(V) {
		goto r
	}
	cb = *I(p.Add(a, v(u(l0))+4))
	cc = *I(p.Add(a, v(u(l0))+36))
	y = V
s:
	a1 = 2
	a2 = R + y&7<<(uint(a1)%32)
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4)))
	cC = *J(p.Add(a, base.MemoryEA(m, v(u(cb+8+y)), 0, 8)))
	cD = *J(p.Add(a, v(u(l0))+80))
	cE = j(v(cC*-3523014627271114752^cD) >> (uint(base.I64_extend_i32_u(56-cc)) % 64))
	*U(p.Add(a, u(a2))) = u(cE)
	a4 = i(u(a3)>>(uint(a1)%32)) & 1073741760
	an = al + a4
	a5 = 63
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 1))))
	if a6&a5 == 1 {
		goto t
	}
	a7 = 0
u:
	ao = a7 + (a6+-1)&63
	*B(p.Add(a, u(an))) = b(ao)
	*B(p.Add(a, base.MemoryEA(m, v(u(an+ao)), 0, 1))) = b(a3)
	a8 = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(am+a4<<(uint(a8)%32)+ao<<(uint(a8)%32))), 0, 4))) = y
	a9 = y + 1
	if u(a9) < u(c) {
		y = a9
		goto s
	}
r:
	*I(p.Add(a, v(u(l0))+28)) = c
	ba = R + c&7<<2
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 4)))
	cF = *J(p.Add(a, base.MemoryEA(m, v(u(e+c)), 8, 8)))
	cG = j(v(cF*-3523014627271114752^b1) >> (uint(base.I64_extend_i32_u(56-af)) % 64))
	*U(p.Add(a, u(ba))) = u(cG)
	z = cd
v:
	if b6 != 0 {
		goto w
	}
	bb = aE
x:
	bc = aF + ae
	W = e + ae
	ce = *I(p.Add(a, v(u(l0))+88))
	*I(p.Add(a, v(u(l0))+88)) = ce + z
	bd = i(u(z)>>2) & 1073741760
	X = P + bd
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	ap = 68
	b2 = 0
y:
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(X+ap+-8)), 0, 4)))
	be = cf ^ z&255*16843009
	bf = -2139062144
	aC = b2<<4 | base.I64_extend_i32_u(i(u((be|bf+-16843009|be)&bf*2113665)>>28))
	bg = ap + -4
	if 7 < u(bg) {
		ap = bg
		b2 = aC
		goto y
	}
	bh = Q + bd<<2
	if aC == -1 {
		C = 0
		goto a
	}
	aq = i(1) << (uint(aI) % 32)
	N = base.I64_rotr(aC^-1, base.I64_extend_i32_u(Y))
	A = 0
z:
	bi = base.I32_wrap_i64(N)
	if bi != 0 {
		goto A
	}
	bj = base.I32_ctz(base.I32_wrap_i64(j(v(N)>>32))) ^ 32
B:
	bk = (bj + Y) & 63
	if bk == 0 {
		ar = aq
		Z = A
		goto C
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bh+bk<<2)), 0, 4)))
	if u(bl) < u(bb) {
		C = A
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(O+A<<2)), 0, 4))) = bl
	ar = aq + -1
	Z = A + 1
C:
	b3 = (N + -1) & N
	if b3 == 0 {
		C = Z
		goto a
	}
	if ar != 0 {
		aq = ar
		N = b3
		A = Z
		goto z
	}
	C = Z
a:
	bm = 63
	if Y&bm == 1 {
		goto D
	}
	bn = 0
E:
	as = bn + (Y+-1)&63
	*B(p.Add(a, u(X))) = b(as)
	*B(p.Add(a, base.MemoryEA(m, v(u(X+as)), 0, 1))) = b(z)
	bo = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(l0))+28)) = bo + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(bh+as<<2)), 0, 4))) = bo
	if C != 0 {
		goto F
	}
	aB = 3
e:
	m.G0 = O + 256
	return aB
l:
	aE = c - aD
	goto m
n:
	aI = aG
	goto o
p:
	*I(p.Add(a, v(u(l0))+28)) = c
	cH = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	z = base.I32_wrap_i64(j(v(cH*-3523014627271114752^b1) >> (uint(base.I64_extend_i32_u(56-af)) % 64)))
	goto v
q:
	if 4294967199 < u(x) {
		ai = P
		aj = Q
		goto G
	}
	S = 0
H:
	aJ = x + S
	aK = 2
	aL = R + aJ&7<<(uint(aK)%32)
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	cw = *J(p.Add(a, base.MemoryEA(m, v(u(e+8+x+S)), 0, 8)))
	cx = *J(p.Add(a, v(u(l0))+80))
	cy = j(v(cw*-3523014627271114752^cx) >> (uint(base.I64_extend_i32_u(56-af)) % 64))
	*U(p.Add(a, u(aL))) = u(cy)
	aN = i(u(aM)>>(uint(aK)%32)) & 1073741760
	ag = P + aN
	aO = 63
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))))
	if aP&aO == 1 {
		goto I
	}
	aQ = 0
J:
	ah = aQ + (aP+-1)&63
	*B(p.Add(a, u(ag))) = b(ah)
	*B(p.Add(a, base.MemoryEA(m, v(u(ag+ah)), 0, 1))) = b(aM)
	aR = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(Q+aN<<(uint(aR)%32)+ah<<(uint(aR)%32))), 0, 4))) = aJ
	aS = S + 1
	if aS != 96 {
		S = aS
		goto H
	}
	b8 = *I(p.Add(a, v(u(l0))+40))
	b9 = *I(p.Add(a, v(u(l0))+92))
	ai = b8
	aj = b9
G:
	k = c + -32
	aT = 1
	aU = l1 + aT
	aV = e + k
	aW = aU - aV + aT
	aX = 8
	if u(aW) < u(aX) {
		goto K
	}
	aY = aX
L:
	if u(aU) < u(aV) {
		goto M
	}
	ak = aY
N:
	if u(k+ak) <= u(k) {
		V = k
		al = ai
		am = aj
		goto d
	}
	ca = *I(p.Add(a, v(u(l0))+36))
	cz = *J(p.Add(a, v(u(l0))+80))
	T = k
	aZ = ak
O:
	cA = *J(p.Add(a, base.MemoryEA(m, v(u(e+T)), 0, 8)))
	cB = j(v(cA*-3523014627271114752^cz) >> (uint(base.I64_extend_i32_u(56-ca)) % 64))
	*U(p.Add(a, base.MemoryEA(m, v(u(R+T&7<<2)), 0, 4))) = u(cB)
	a0 = aZ + -1
	if a0 != 0 {
		T = T + 1
		aZ = a0
		goto O
	}
	V = k
	al = ai
	am = aj
	goto d
I:
	aQ = aO
	goto J
K:
	aY = aW
	goto L
M:
	ak = 0
	goto N
t:
	a7 = a5
	goto u
w:
	bb = ad
	goto x
A:
	bj = base.I32_ctz(bi)
	goto B
D:
	bn = bm
	goto E
F:
	bp = -3
	bq = 4
	br = 3
	d = l1 + bq
	bs = l2 + bp
	f = br
	at = 0
P:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(O+at<<2)), 0, 4)))
	if u(D) < u(ae) {
		goto Q
	}
	au = e + D
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(au+f+-3)), 0, 4)))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(l1+bp+f)), 0, 4)))
	if cg != ch {
		L = f
		goto b
	}
	if u(l1) < u(bs) {
		goto R
	}
	K = au
	t = l1
S:
	if u(l2+-1) <= u(t) {
		aA = K
		w = t
		goto f
	}
	cs = i(*H(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 2))))
	ct = i(*H(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 2))))
	if cs != ct {
		aA = K
		w = t
		goto f
	}
	bX = 2
	aA = K + bX
	w = t + bX
f:
	if u(l2) <= u(w) {
		bY = w
		goto T
	}
	cu = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))))
	cv = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	bY = w + base.B2i32(cu == cv)
T:
	h = bY - l1
c:
	if u(h) <= u(f) {
		L = f
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c + br - D
	if l1+h == l2 {
		aB = h
		goto e
	}
	L = h
b:
	bZ = at + 1
	if bZ != C {
		f = L
		at = bZ
		goto P
	}
	aB = L
	goto e
U:
	h = i(u(base.I32_ctz(bu^bt)) >> 3)
	goto c
Q:
	aw = aF + D
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if ci != cj {
		L = f
		goto b
	}
	E = aw + 4
	bz = d + (bc - E)
	if u(bz) < u(l2) {
		goto V
	}
	ab = l2
W:
	bA = ab + -3
	if u(bA) <= u(d) {
		F = E
		n = d
		goto g
	}
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if bB != bC {
		goto X
	}
	b0 = 8
	l = 0
Y:
	bD = l1 + b0 + l
	if u(bA) <= u(bD) {
		goto Z
	}
	bE = l + 4
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(aw+b0+l)), 0, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 0, 4)))
	if bF == bG {
		l = bE
		goto Y
	}
	g = i(u(base.I32_ctz(bG^bF))>>3) + bE
h:
	if E+g != bc {
		bW = g
		goto aa
	}
	ac = d + g
	bK = l2 + -3
	if u(ac) < u(bK) {
		goto ab
	}
	G = W
	r = ac
ac:
	if u(l2+-1) <= u(r) {
		ay = G
		s = r
		goto i
	}
	co = i(*H(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 2))))
	cp = i(*H(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 2))))
	if co != cp {
		ay = G
		s = r
		goto i
	}
	bU = 2
	ay = G + bU
	s = r + bU
i:
	if u(l2) <= u(s) {
		bV = s
		goto ad
	}
	cq = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 1))))
	cr = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	bV = s + base.B2i32(cq == cr)
ad:
	az = bV - ac
j:
	bW = az + g
aa:
	h = bW + 4
	goto c
R:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if bt != bu {
		goto U
	}
	aa = 0
ae:
	bv = e + bq + D + aa
	av = d + aa
	if u(bs) <= u(av) {
		K = bv
		t = av
		goto S
	}
	bw = aa + 4
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 0, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	if bx == by {
		aa = bw
		goto ae
	}
	h = i(u(base.I32_ctz(by^bx))>>3) + bw
	goto c
X:
	g = i(u(base.I32_ctz(bC^bB)) >> 3)
	goto h
g:
	if u(ab+-1) <= u(n) {
		ax = F
		o = n
		goto k
	}
	ck = i(*H(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 2))))
	cl = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 2))))
	if ck != cl {
		ax = F
		o = n
		goto k
	}
	bI = 2
	ax = F + bI
	o = n + bI
k:
	if u(ab) <= u(o) {
		bJ = o
		goto af
	}
	cm = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 1))))
	cn = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	bJ = o + base.B2i32(cm == cn)
af:
	g = bJ - d
	goto h
V:
	ab = bz
	goto W
Z:
	bH = 4
	F = E + l + bH
	n = d + l + bH
	goto g
ag:
	az = i(u(base.I32_ctz(bM^bL)) >> 3)
	goto j
ab:
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if bL != bM {
		goto ag
	}
	bN = 4
	bO = d + g
	q = 0
ah:
	bP = bO + bN + q
	if u(bK) <= u(bP) {
		goto ai
	}
	bQ = q + 4
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(W+bN+q)), 0, 4)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 0, 4)))
	if bR == bS {
		q = bQ
		goto ah
	}
	az = i(u(base.I32_ctz(bS^bR))>>3) + bQ
	goto j
ai:
	bT = 4
	G = W + q + bT
	r = bO + q + bT
	goto ac
}
func Fn65915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b4, O, e, c, b5, aD, ad, aE, b6, ae, aF, aG, aH, aI, af, P i
	var Q, b7, R, x, S, aJ, aK, aL, aM, aN, ag, aO, aP, aQ, ah, aR i
	var aS, b8, b9, ai, aj, k, aT, aU, aV, aW, aX, aY, ak, ca, T, aZ i
	var a0, V, al, am, cb, cc, y, a1, a2, a3, a4, an, a5, a6, a7, ao i
	var a8, a9, ba, cd, z, bb, bc, W, ce, bd, X, Y, ap, cf, be, bf i
	var bg, bh, aq, A, bi, bj, bk, bl, ar, Z, C, bm, bn, as, bo, bp i
	var bq, br, d, bs, f, at, D, au, cg, ch, bt, bu, aa, bv, av, bw i
	var bx, by, aw, ci, cj, E, bz, ab, bA, bB, bC, l, bD, bE, bF, bG i
	var bH, F, n, ck, cl, bI, ax, o, cm, cn, bJ, g, ac, bK, bL, bM i
	var bN, bO, q, bP, bQ, bR, bS, bT, G, r, co, cp, bU, ay, s, cq i
	var cr, bV, az, bW, K, t, cs, ct, bX, aA, w, cu, cv, bY, h, L i
	var bZ, aB, b0 i
	var b1, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, b2, aC, N j
	var b3 j
	b4 = m.G0
	O = b4 - 256
	m.G0 = O
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = l1 - e
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	aD = i(1) << (uint(b5) % 32)
	ad = *I(p.Add(a, v(u(l0))+16))
	if u(aD) < u(c-ad) {
		goto l
	}
	aE = ad
m:
	b6 = *I(p.Add(a, v(u(l0))+24))
	ae = *I(p.Add(a, v(u(l0))+12))
	aF = *I(p.Add(a, v(u(l0))+8))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	aH = 6
	if u(aG) < u(aH) {
		goto n
	}
	aI = aH
o:
	b1 = *J(p.Add(a, v(u(l0))+80))
	af = *I(p.Add(a, v(u(l0))+36))
	P = *I(p.Add(a, v(u(l0))+40))
	Q = *I(p.Add(a, v(u(l0))+92))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	if b7 != 0 {
		goto p
	}
	R = l0 + 44
	x = *I(p.Add(a, v(u(l0))+28))
	if 385 <= u(c-x) {
		goto q
	}
	V = x
	al = P
	am = Q
d:
	if u(c) <= u(V) {
		goto r
	}
	cb = *I(p.Add(a, v(u(l0))+4))
	cc = *I(p.Add(a, v(u(l0))+36))
	y = V
s:
	a1 = 2
	a2 = R + y&7<<(uint(a1)%32)
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4)))
	cC = *J(p.Add(a, base.MemoryEA(m, v(u(cb+8+y)), 0, 8)))
	cD = *J(p.Add(a, v(u(l0))+80))
	cE = j(v(cC*-3523014627193847808^cD) >> (uint(base.I64_extend_i32_u(56-cc)) % 64))
	*U(p.Add(a, u(a2))) = u(cE)
	a4 = i(u(a3)>>(uint(a1)%32)) & 1073741760
	an = al + a4
	a5 = 63
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 1))))
	if a6&a5 == 1 {
		goto t
	}
	a7 = 0
u:
	ao = a7 + (a6+-1)&63
	*B(p.Add(a, u(an))) = b(ao)
	*B(p.Add(a, base.MemoryEA(m, v(u(an+ao)), 0, 1))) = b(a3)
	a8 = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(am+a4<<(uint(a8)%32)+ao<<(uint(a8)%32))), 0, 4))) = y
	a9 = y + 1
	if u(a9) < u(c) {
		y = a9
		goto s
	}
r:
	*I(p.Add(a, v(u(l0))+28)) = c
	ba = R + c&7<<2
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 4)))
	cF = *J(p.Add(a, base.MemoryEA(m, v(u(e+c)), 8, 8)))
	cG = j(v(cF*-3523014627193847808^b1) >> (uint(base.I64_extend_i32_u(56-af)) % 64))
	*U(p.Add(a, u(ba))) = u(cG)
	z = cd
v:
	if b6 != 0 {
		goto w
	}
	bb = aE
x:
	bc = aF + ae
	W = e + ae
	ce = *I(p.Add(a, v(u(l0))+88))
	*I(p.Add(a, v(u(l0))+88)) = ce + z
	bd = i(u(z)>>2) & 1073741760
	X = P + bd
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	ap = 68
	b2 = 0
y:
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(X+ap+-8)), 0, 4)))
	be = cf ^ z&255*16843009
	bf = -2139062144
	aC = b2<<4 | base.I64_extend_i32_u(i(u((be|bf+-16843009|be)&bf*2113665)>>28))
	bg = ap + -4
	if 7 < u(bg) {
		ap = bg
		b2 = aC
		goto y
	}
	bh = Q + bd<<2
	if aC == -1 {
		C = 0
		goto a
	}
	aq = i(1) << (uint(aI) % 32)
	N = base.I64_rotr(aC^-1, base.I64_extend_i32_u(Y))
	A = 0
z:
	bi = base.I32_wrap_i64(N)
	if bi != 0 {
		goto A
	}
	bj = base.I32_ctz(base.I32_wrap_i64(j(v(N)>>32))) ^ 32
B:
	bk = (bj + Y) & 63
	if bk == 0 {
		ar = aq
		Z = A
		goto C
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bh+bk<<2)), 0, 4)))
	if u(bl) < u(bb) {
		C = A
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(O+A<<2)), 0, 4))) = bl
	ar = aq + -1
	Z = A + 1
C:
	b3 = (N + -1) & N
	if b3 == 0 {
		C = Z
		goto a
	}
	if ar != 0 {
		aq = ar
		N = b3
		A = Z
		goto z
	}
	C = Z
a:
	bm = 63
	if Y&bm == 1 {
		goto D
	}
	bn = 0
E:
	as = bn + (Y+-1)&63
	*B(p.Add(a, u(X))) = b(as)
	*B(p.Add(a, base.MemoryEA(m, v(u(X+as)), 0, 1))) = b(z)
	bo = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(l0))+28)) = bo + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(bh+as<<2)), 0, 4))) = bo
	if C != 0 {
		goto F
	}
	aB = 3
e:
	m.G0 = O + 256
	return aB
l:
	aE = c - aD
	goto m
n:
	aI = aG
	goto o
p:
	*I(p.Add(a, v(u(l0))+28)) = c
	cH = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	z = base.I32_wrap_i64(j(v(cH*-3523014627193847808^b1) >> (uint(base.I64_extend_i32_u(56-af)) % 64)))
	goto v
q:
	if 4294967199 < u(x) {
		ai = P
		aj = Q
		goto G
	}
	S = 0
H:
	aJ = x + S
	aK = 2
	aL = R + aJ&7<<(uint(aK)%32)
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	cw = *J(p.Add(a, base.MemoryEA(m, v(u(e+8+x+S)), 0, 8)))
	cx = *J(p.Add(a, v(u(l0))+80))
	cy = j(v(cw*-3523014627193847808^cx) >> (uint(base.I64_extend_i32_u(56-af)) % 64))
	*U(p.Add(a, u(aL))) = u(cy)
	aN = i(u(aM)>>(uint(aK)%32)) & 1073741760
	ag = P + aN
	aO = 63
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))))
	if aP&aO == 1 {
		goto I
	}
	aQ = 0
J:
	ah = aQ + (aP+-1)&63
	*B(p.Add(a, u(ag))) = b(ah)
	*B(p.Add(a, base.MemoryEA(m, v(u(ag+ah)), 0, 1))) = b(aM)
	aR = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(Q+aN<<(uint(aR)%32)+ah<<(uint(aR)%32))), 0, 4))) = aJ
	aS = S + 1
	if aS != 96 {
		S = aS
		goto H
	}
	b8 = *I(p.Add(a, v(u(l0))+40))
	b9 = *I(p.Add(a, v(u(l0))+92))
	ai = b8
	aj = b9
G:
	k = c + -32
	aT = 1
	aU = l1 + aT
	aV = e + k
	aW = aU - aV + aT
	aX = 8
	if u(aW) < u(aX) {
		goto K
	}
	aY = aX
L:
	if u(aU) < u(aV) {
		goto M
	}
	ak = aY
N:
	if u(k+ak) <= u(k) {
		V = k
		al = ai
		am = aj
		goto d
	}
	ca = *I(p.Add(a, v(u(l0))+36))
	cz = *J(p.Add(a, v(u(l0))+80))
	T = k
	aZ = ak
O:
	cA = *J(p.Add(a, base.MemoryEA(m, v(u(e+T)), 0, 8)))
	cB = j(v(cA*-3523014627193847808^cz) >> (uint(base.I64_extend_i32_u(56-ca)) % 64))
	*U(p.Add(a, base.MemoryEA(m, v(u(R+T&7<<2)), 0, 4))) = u(cB)
	a0 = aZ + -1
	if a0 != 0 {
		T = T + 1
		aZ = a0
		goto O
	}
	V = k
	al = ai
	am = aj
	goto d
I:
	aQ = aO
	goto J
K:
	aY = aW
	goto L
M:
	ak = 0
	goto N
t:
	a7 = a5
	goto u
w:
	bb = ad
	goto x
A:
	bj = base.I32_ctz(bi)
	goto B
D:
	bn = bm
	goto E
F:
	bp = -3
	bq = 4
	br = 3
	d = l1 + bq
	bs = l2 + bp
	f = br
	at = 0
P:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(O+at<<2)), 0, 4)))
	if u(D) < u(ae) {
		goto Q
	}
	au = e + D
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(au+f+-3)), 0, 4)))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(l1+bp+f)), 0, 4)))
	if cg != ch {
		L = f
		goto b
	}
	if u(l1) < u(bs) {
		goto R
	}
	K = au
	t = l1
S:
	if u(l2+-1) <= u(t) {
		aA = K
		w = t
		goto f
	}
	cs = i(*H(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 2))))
	ct = i(*H(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 2))))
	if cs != ct {
		aA = K
		w = t
		goto f
	}
	bX = 2
	aA = K + bX
	w = t + bX
f:
	if u(l2) <= u(w) {
		bY = w
		goto T
	}
	cu = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))))
	cv = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	bY = w + base.B2i32(cu == cv)
T:
	h = bY - l1
c:
	if u(h) <= u(f) {
		L = f
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c + br - D
	if l1+h == l2 {
		aB = h
		goto e
	}
	L = h
b:
	bZ = at + 1
	if bZ != C {
		f = L
		at = bZ
		goto P
	}
	aB = L
	goto e
U:
	h = i(u(base.I32_ctz(bu^bt)) >> 3)
	goto c
Q:
	aw = aF + D
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if ci != cj {
		L = f
		goto b
	}
	E = aw + 4
	bz = d + (bc - E)
	if u(bz) < u(l2) {
		goto V
	}
	ab = l2
W:
	bA = ab + -3
	if u(bA) <= u(d) {
		F = E
		n = d
		goto g
	}
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if bB != bC {
		goto X
	}
	b0 = 8
	l = 0
Y:
	bD = l1 + b0 + l
	if u(bA) <= u(bD) {
		goto Z
	}
	bE = l + 4
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(aw+b0+l)), 0, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 0, 4)))
	if bF == bG {
		l = bE
		goto Y
	}
	g = i(u(base.I32_ctz(bG^bF))>>3) + bE
h:
	if E+g != bc {
		bW = g
		goto aa
	}
	ac = d + g
	bK = l2 + -3
	if u(ac) < u(bK) {
		goto ab
	}
	G = W
	r = ac
ac:
	if u(l2+-1) <= u(r) {
		ay = G
		s = r
		goto i
	}
	co = i(*H(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 2))))
	cp = i(*H(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 2))))
	if co != cp {
		ay = G
		s = r
		goto i
	}
	bU = 2
	ay = G + bU
	s = r + bU
i:
	if u(l2) <= u(s) {
		bV = s
		goto ad
	}
	cq = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 1))))
	cr = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	bV = s + base.B2i32(cq == cr)
ad:
	az = bV - ac
j:
	bW = az + g
aa:
	h = bW + 4
	goto c
R:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if bt != bu {
		goto U
	}
	aa = 0
ae:
	bv = e + bq + D + aa
	av = d + aa
	if u(bs) <= u(av) {
		K = bv
		t = av
		goto S
	}
	bw = aa + 4
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 0, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	if bx == by {
		aa = bw
		goto ae
	}
	h = i(u(base.I32_ctz(by^bx))>>3) + bw
	goto c
X:
	g = i(u(base.I32_ctz(bC^bB)) >> 3)
	goto h
g:
	if u(ab+-1) <= u(n) {
		ax = F
		o = n
		goto k
	}
	ck = i(*H(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 2))))
	cl = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 2))))
	if ck != cl {
		ax = F
		o = n
		goto k
	}
	bI = 2
	ax = F + bI
	o = n + bI
k:
	if u(ab) <= u(o) {
		bJ = o
		goto af
	}
	cm = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 1))))
	cn = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	bJ = o + base.B2i32(cm == cn)
af:
	g = bJ - d
	goto h
V:
	ab = bz
	goto W
Z:
	bH = 4
	F = E + l + bH
	n = d + l + bH
	goto g
ag:
	az = i(u(base.I32_ctz(bM^bL)) >> 3)
	goto j
ab:
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if bL != bM {
		goto ag
	}
	bN = 4
	bO = d + g
	q = 0
ah:
	bP = bO + bN + q
	if u(bK) <= u(bP) {
		goto ai
	}
	bQ = q + 4
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(W+bN+q)), 0, 4)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 0, 4)))
	if bR == bS {
		q = bQ
		goto ah
	}
	az = i(u(base.I32_ctz(bS^bR))>>3) + bQ
	goto j
ai:
	bT = 4
	G = W + q + bT
	r = bO + q + bT
	goto ac
}
func Fn66526(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ab, bU, bV, bW, ac, aw, ad, ax, bX, bY, bZ, ay, az, Q, b0, ae i
	var aA, b1, aB, b2, aC, b3, b4, R, aD, aE, aF, af, b5, aG, b6, g i
	var l, aH, aI, c, b7, b8, b9, ca, cb, cc, aJ, cd, ce, cf, aK, cg i
	var ag, ah, ch, aL, ci, n, o, aM, aN, d, cj, ck, cl, cm, cn, co i
	var aO, cp, cq, cr, aP, S, ai, cs, ct, T, aQ, cu, cv, cw, cx, cy i
	var cz, aR, aS, U, aT, cA, cB, aU, aj, cC, aV, ak, cD, aW, aX, aY i
	var V, aZ, a0, w, a1, cE, cF, cG, cH, W, x, a2, D, E, X, a3 i
	var cI, cJ, cK, cL, cM, cN, N, y, a4, a5, cO, z, cP, a6, a7, cQ i
	var cR, a8, a9, cS, cT, ba, bb, cU, cV, bc, bd, cW, cX, be, bf, cY i
	var cZ, bg, bh, c0, c1, bi, bj, c2, c3, A, bk, O, c4, c5, C, G i
	var J, bl, bm, Y, K, c6, c7, c8, bn, L, c9, P, al, bo, Z, da i
	var db, bp, dc, bq, am, br, dd, de, bs, df, bt, dg, bu, dh, di, an i
	var bv, bw, dj, bx, dk, ao, dl, ap, dm, by, dn, do, dp, F, aq, dq i
	var dr, bz, ds, dt, du, dv, dw, dx, bA, bB, dy, ar, bC, bD, as, at i
	var dz, bE, dA, q, r, bF, bG, e, dB, dC, dD, dE, dF, dG, bH, dH i
	var dI, dJ, dK, dL, dM, bI, bJ, aa, dN, bK, bL, dO, bM, dP, bN, dQ i
	var dR, dS, dT, bO, au, dU, bP, dV, dW, s, t, bQ, bR, f, dX, dY i
	var dZ, d0, d1, d2, bS, d3, d4, d5, d6, d7, bT, d8, d9, av i
	ab = l0 + 148
d:
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	if u(bU) < 262 {
		goto n
	}
	bV = *I(p.Add(a, v(u(l0))+112))
	bW = *I(p.Add(a, v(u(l0))+96))
	aP = bV
	S = bW
o:
	ai = 2
	cs = *I(p.Add(a, v(u(l0))+64))
	ct = *I(p.Add(a, v(u(l0))+52))
	T = *I(p.Add(a, v(u(l0))+108))
	aQ = 1
	cu = *I(p.Add(a, v(u(l0))+68))
	cv = *I(p.Add(a, v(u(l0))+72))
	cw = *I(p.Add(a, v(u(l0))+88))
	cx = *I(p.Add(a, v(u(l0))+56))
	cy = i(*B(p.Add(a, base.MemoryEA(m, v(u(cx+T+ai)), 0, 1))))
	cz = *I(p.Add(a, v(u(l0))+84))
	aR = i(j(cv<<(uint(cw)%32))^j(cy)) & cz
	aS = cu + aR<<(uint(aQ)%32)
	U = i(*H(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(cs+ct&T<<(uint(aQ)%32))), 0, 2))) = h(U)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4))) = S
	*I(p.Add(a, v(u(l0))+100)) = aP
	*I(p.Add(a, v(u(l0))+96)) = ai
	*I(p.Add(a, v(u(l0))+72)) = aR
	*H(p.Add(a, u(aS))) = h(T)
	if U == 0 {
		P = S
		al = ai
		goto f
	}
	aT = 2
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if u(cA) <= u(S) {
		L = aT
		goto c
	}
	cB = *I(p.Add(a, v(u(l0))+44))
	if u(cB+-262) < u(T-U) {
		L = aT
		goto c
	}
	aU = *I(p.Add(a, v(u(l0))+124))
	aj = *I(p.Add(a, v(u(l0))+120))
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	if u(aj) < u(cC) {
		goto p
	}
	aV = i(u(aU) >> 2)
q:
	ak = *I(p.Add(a, v(u(l0))+108))
	cD = *I(p.Add(a, v(u(l0))+44))
	aW = ak - cD + 262
	if u(ak) < u(aW) {
		goto r
	}
	aX = aW
s:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	V = *I(p.Add(a, v(u(l0))+116))
	if u(aY) < u(V) {
		goto t
	}
	aZ = V
u:
	a0 = *I(p.Add(a, v(u(l0))+56))
	w = a0 + ak
	a1 = w + aj
	cE = i(*B(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 1))))
	cF = i(*B(p.Add(a, base.MemoryEA(m, v(u(a1+-1)), 0, 1))))
	cG = *I(p.Add(a, v(u(l0))+52))
	cH = *I(p.Add(a, v(u(l0))+64))
	W = U
	x = aj
	a2 = aV
	D = cE
	E = cF
v:
	X = a0 + W
	a3 = X + x
	cI = i(*B(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 1))))
	if cI != D&255 {
		C = x
		G = D
		J = E
		goto b
	}
	cJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(a3+-1)), 0, 1))))
	if cJ != E&255 {
		C = x
		G = D
		J = E
		goto b
	}
	cK = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	cL = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if cK != cL {
		C = x
		G = D
		J = E
		goto b
	}
	cM = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 1, 1))))
	cN = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 1, 1))))
	if cM != cN {
		C = x
		G = D
		J = E
		goto b
	}
	N = 0
w:
	y = w + N
	a4 = 3
	a5 = y + a4
	cO = i(*B(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 1))))
	z = X + N
	cP = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+a4)), 0, 1))))
	if cO != cP {
		A = a5
		goto a
	}
	a6 = 4
	a7 = y + a6
	cQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 1))))
	cR = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+a6)), 0, 1))))
	if cQ != cR {
		A = a7
		goto a
	}
	a8 = 5
	a9 = y + a8
	cS = i(*B(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 1))))
	cT = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+a8)), 0, 1))))
	if cS != cT {
		A = a9
		goto a
	}
	ba = 6
	bb = y + ba
	cU = i(*B(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 1))))
	cV = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+ba)), 0, 1))))
	if cU != cV {
		A = bb
		goto a
	}
	bc = 7
	bd = y + bc
	cW = i(*B(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 1))))
	cX = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+bc)), 0, 1))))
	if cW != cX {
		A = bd
		goto a
	}
	be = 8
	bf = y + be
	cY = i(*B(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 1))))
	cZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+be)), 0, 1))))
	if cY != cZ {
		A = bf
		goto a
	}
	bg = 9
	bh = y + bg
	c0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 1))))
	c1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+bg)), 0, 1))))
	if c0 != c1 {
		A = bh
		goto a
	}
	bi = N + 8
	bj = 10
	c2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+bj)), 0, 1))))
	c3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+bj)), 0, 1))))
	if c2 != c3 {
		goto x
	}
	if u(N+2) < 250 {
		N = bi
		goto w
	}
x:
	A = w + bi + 2
a:
	bk = A - (w + 258)
	O = bk + 258
	if O <= x {
		C = x
		G = D
		J = E
		goto b
	}
	*I(p.Add(a, v(u(l0))+112)) = W
	if O < aZ {
		goto y
	}
	Y = O
g:
	if u(Y) < u(V) {
		goto z
	}
	K = V
A:
	*I(p.Add(a, v(u(l0))+96)) = K
	if 5 < u(K) {
		L = K
		goto c
	}
	c6 = *I(p.Add(a, v(u(l0))+136))
	if c6 == 1 {
		goto B
	}
	if K != 3 {
		L = K
		goto c
	}
	c7 = *I(p.Add(a, v(u(l0))+108))
	c8 = *I(p.Add(a, v(u(l0))+112))
	if u(c7-c8) < 4097 {
		L = 3
		goto c
	}
B:
	bn = 2
	*I(p.Add(a, v(u(l0))+96)) = bn
	L = bn
c:
	c9 = *I(p.Add(a, v(u(l0))+120))
	P = c9
	al = L
f:
	if u(P) < 3 {
		goto h
	}
	if u(P) < u(al) {
		goto h
	}
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5792, 4)))
	Z = 1
	*I(p.Add(a, v(u(l0))+v(k[82]))) = bo + Z
	da = *I(p.Add(a, v(u(l0))+116))
	db = *I(p.Add(a, v(u(l0))+v(k[83])))
	bp = *I(p.Add(a, v(u(l0))+108))
	dc = *I(p.Add(a, v(u(l0))+100))
	bq = -1
	am = bp + (dc ^ bq)
	*B(p.Add(a, base.MemoryEA(m, v(u(bo+db)), 0, 1))) = b(am)
	br = *I(p.Add(a, v(u(l0))+v(k[82])))
	*I(p.Add(a, v(u(l0))+v(k[82]))) = br + Z
	dd = *I(p.Add(a, v(u(l0))+v(k[83])))
	de = i(u(am) >> 8)
	*B(p.Add(a, base.MemoryEA(m, v(u(br+dd)), 0, 1))) = b(de)
	bs = *I(p.Add(a, v(u(l0))+v(k[82])))
	*I(p.Add(a, v(u(l0))+v(k[82]))) = bs + Z
	df = *I(p.Add(a, v(u(l0))+v(k[83])))
	bt = P + -3
	*B(p.Add(a, base.MemoryEA(m, v(u(bs+df)), 0, 1))) = b(bt)
	dg = i(*B(p.Add(a, base.MemoryEA(m, v(u(bt&255)), 14744864, 1))))
	bu = dg<<2 + ab + 1028
	dh = i(*H(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 2))))
	di = dh + Z
	*H(p.Add(a, u(bu))) = h(di)
	an = (am + bq) & 65535
	bv = 256
	if u(an) < u(bv) {
		goto C
	}
	bw = i(u(an)>>7) + bv
D:
	dj = i(*B(p.Add(a, base.MemoryEA(m, v(u(bw+i(k[84]))), 0, 1))))
	bx = l0 + 2440 + dj<<2
	dk = i(*H(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 2))))
	ao = 1
	dl = dk + ao
	*H(p.Add(a, u(bx))) = h(dl)
	ap = *I(p.Add(a, v(u(l0))+120))
	*I(p.Add(a, v(u(l0))+120)) = ap + -2
	dm = *I(p.Add(a, v(u(l0))+116))
	*I(p.Add(a, v(u(l0))+116)) = dm - ap + ao
	by = -3
	dn = *I(p.Add(a, v(u(l0))+108))
	do = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5796, 4)))
	dp = *I(p.Add(a, v(u(l0))+v(k[82])))
	F = dn + ao
	aq = ap + by
E:
	*I(p.Add(a, v(u(l0))+108)) = F
	if u(bp+da+by) < u(F) {
		goto F
	}
	dq = *I(p.Add(a, v(u(l0))+64))
	dr = *I(p.Add(a, v(u(l0))+52))
	bz = 1
	ds = *I(p.Add(a, v(u(l0))+68))
	dt = *I(p.Add(a, v(u(l0))+72))
	du = *I(p.Add(a, v(u(l0))+88))
	dv = *I(p.Add(a, v(u(l0))+56))
	dw = i(*B(p.Add(a, base.MemoryEA(m, v(u(dv+F+2)), 0, 1))))
	dx = *I(p.Add(a, v(u(l0))+84))
	bA = i(j(dt<<(uint(du)%32))^j(dw)) & dx
	bB = ds + bA<<(uint(bz)%32)
	dy = i(*H(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(dq+dr&F<<(uint(bz)%32))), 0, 2))) = h(dy)
	*I(p.Add(a, v(u(l0))+72)) = bA
	*H(p.Add(a, u(bB))) = h(F)
F:
	*I(p.Add(a, v(u(l0))+120)) = aq
	ar = F + 1
	bC = -1
	bD = aq + bC
	if bD != bC {
		F = ar
		aq = bD
		goto E
	}
	*I(p.Add(a, v(u(l0))+108)) = ar
	*I(p.Add(a, v(u(l0))+96)) = 2
	*I(p.Add(a, v(u(l0))+104)) = 0
	if dp != do {
		goto d
	}
	as = 0
	at = *I(p.Add(a, v(u(l0))+92))
	if at < as {
		bE = as
		goto G
	}
	dz = *I(p.Add(a, v(u(l0))+56))
	bE = dz + at
G:
	Fn66541(m, l0, bE, ar-at, 0)
	a = m.M
	dA = *I(p.Add(a, v(u(l0))+108))
	*I(p.Add(a, v(u(l0))+92)) = dA
	q = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 28, 4)))
	Fn66539(m, r)
	a = m.M
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4)))
	bG = *I(p.Add(a, v(u(q))+16))
	if u(bF) < u(bG) {
		goto H
	}
	e = bG
I:
	if e == 0 {
		goto i
	}
	if e == 0 {
		goto J
	}
	dB = *I(p.Add(a, v(u(q))+12))
	dC = *I(p.Add(a, v(u(r))+16))
	base.MemoryCopy(m, dB, dC, e)
J:
	dD = *I(p.Add(a, v(u(q))+12))
	*I(p.Add(a, v(u(q))+12)) = dD + e
	dE = *I(p.Add(a, v(u(r))+16))
	*I(p.Add(a, v(u(r))+16)) = dE + e
	dF = *I(p.Add(a, v(u(q))+20))
	*I(p.Add(a, v(u(q))+20)) = dF + e
	dG = *I(p.Add(a, v(u(q))+16))
	*I(p.Add(a, v(u(q))+16)) = dG - e
	bH = *I(p.Add(a, v(u(r))+20))
	*I(p.Add(a, v(u(r))+20)) = bH - e
	if bH != e {
		goto i
	}
	dH = *I(p.Add(a, v(u(r))+8))
	*I(p.Add(a, v(u(r))+16)) = dH
i:
	dI = *I(p.Add(a, u(l0)))
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(dI)), 16, 4)))
	if dJ != 0 {
		goto d
	}
	av = as
j:
	return av
k:
	return 0
n:
	Fn66516(m, l0)
	a = m.M
	ac = *I(p.Add(a, v(u(l0))+116))
	if l1 != 0 {
		goto K
	}
	if u(ac) < 262 {
		goto k
	}
K:
	if ac == 0 {
		goto L
	}
	aw = *I(p.Add(a, v(u(l0))+112))
	ad = *I(p.Add(a, v(u(l0))+96))
	if 2 < u(ac) {
		aP = aw
		S = ad
		goto o
	}
	*I(p.Add(a, v(u(l0))+100)) = aw
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4))) = ad
	ax = 2
	*I(p.Add(a, v(u(l0))+96)) = ax
	P = ad
	al = ax
	goto f
L:
	bX = *I(p.Add(a, v(u(l0))+104))
	if bX == 0 {
		goto M
	}
	bY = *I(p.Add(a, v(u(l0))+56))
	bZ = *I(p.Add(a, v(u(l0))+108))
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(bY+bZ+-1)), 0, 1))))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5792, 4)))
	Q = 1
	*I(p.Add(a, v(u(l0))+v(k[82]))) = az + Q
	b0 = *I(p.Add(a, v(u(l0))+v(k[83])))
	ae = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(az+b0)), 0, 1))) = b(ae)
	aA = *I(p.Add(a, v(u(l0))+v(k[82])))
	*I(p.Add(a, v(u(l0))+v(k[82]))) = aA + Q
	b1 = *I(p.Add(a, v(u(l0))+v(k[83])))
	*B(p.Add(a, base.MemoryEA(m, v(u(aA+b1)), 0, 1))) = b(ae)
	aB = *I(p.Add(a, v(u(l0))+v(k[82])))
	*I(p.Add(a, v(u(l0))+v(k[82]))) = aB + Q
	b2 = *I(p.Add(a, v(u(l0))+v(k[83])))
	*B(p.Add(a, base.MemoryEA(m, v(u(aB+b2)), 0, 1))) = b(ay)
	*I(p.Add(a, v(u(l0))+104)) = ae
	aC = ab + ay<<2
	b3 = i(*H(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 2))))
	b4 = b3 + Q
	*H(p.Add(a, u(aC))) = h(b4)
M:
	R = *I(p.Add(a, v(u(l0))+108))
	aD = 2
	if u(R) < u(aD) {
		goto N
	}
	aE = aD
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5812, 4))) = aE
	if l1 != 4 {
		goto P
	}
	aF = 0
	af = *I(p.Add(a, v(u(l0))+92))
	if af < aF {
		aG = aF
		goto Q
	}
	b5 = *I(p.Add(a, v(u(l0))+56))
	aG = b5 + af
Q:
	Fn66541(m, l0, aG, R-af, 1)
	a = m.M
	b6 = *I(p.Add(a, v(u(l0))+108))
	*I(p.Add(a, v(u(l0))+92)) = b6
	g = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4)))
	Fn66539(m, l)
	a = m.M
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	aI = *I(p.Add(a, v(u(g))+16))
	if u(aH) < u(aI) {
		goto R
	}
	c = aI
S:
	if c == 0 {
		goto l
	}
	if c == 0 {
		goto T
	}
	b7 = *I(p.Add(a, v(u(g))+12))
	b8 = *I(p.Add(a, v(u(l))+16))
	base.MemoryCopy(m, b7, b8, c)
T:
	b9 = *I(p.Add(a, v(u(g))+12))
	*I(p.Add(a, v(u(g))+12)) = b9 + c
	ca = *I(p.Add(a, v(u(l))+16))
	*I(p.Add(a, v(u(l))+16)) = ca + c
	cb = *I(p.Add(a, v(u(g))+20))
	*I(p.Add(a, v(u(g))+20)) = cb + c
	cc = *I(p.Add(a, v(u(g))+16))
	*I(p.Add(a, v(u(g))+16)) = cc - c
	aJ = *I(p.Add(a, v(u(l))+20))
	*I(p.Add(a, v(u(l))+20)) = aJ - c
	if aJ != c {
		goto l
	}
	cd = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, v(u(l))+16)) = cd
l:
	ce = *I(p.Add(a, u(l0)))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 16, 4)))
	if cf != 0 {
		goto U
	}
	aK = 2
V:
	return aK
N:
	aE = R
	goto O
P:
	cg = *I(p.Add(a, v(u(l0))+v(k[82])))
	if cg == 0 {
		goto W
	}
	ag = 0
	ah = *I(p.Add(a, v(u(l0))+92))
	if ah < ag {
		aL = ag
		goto X
	}
	ch = *I(p.Add(a, v(u(l0))+56))
	aL = ch + ah
X:
	Fn66541(m, l0, aL, R-ah, 0)
	a = m.M
	ci = *I(p.Add(a, v(u(l0))+108))
	*I(p.Add(a, v(u(l0))+92)) = ci
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 28, 4)))
	Fn66539(m, o)
	a = m.M
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	aN = *I(p.Add(a, v(u(n))+16))
	if u(aM) < u(aN) {
		goto Y
	}
	d = aN
Z:
	if d == 0 {
		goto m
	}
	if d == 0 {
		goto aa
	}
	cj = *I(p.Add(a, v(u(n))+12))
	ck = *I(p.Add(a, v(u(o))+16))
	base.MemoryCopy(m, cj, ck, d)
aa:
	cl = *I(p.Add(a, v(u(n))+12))
	*I(p.Add(a, v(u(n))+12)) = cl + d
	cm = *I(p.Add(a, v(u(o))+16))
	*I(p.Add(a, v(u(o))+16)) = cm + d
	cn = *I(p.Add(a, v(u(n))+20))
	*I(p.Add(a, v(u(n))+20)) = cn + d
	co = *I(p.Add(a, v(u(n))+16))
	*I(p.Add(a, v(u(n))+16)) = co - d
	aO = *I(p.Add(a, v(u(o))+20))
	*I(p.Add(a, v(u(o))+20)) = aO - d
	if aO != d {
		goto m
	}
	cp = *I(p.Add(a, v(u(o))+8))
	*I(p.Add(a, v(u(o))+16)) = cp
m:
	cq = *I(p.Add(a, u(l0)))
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(cq)), 16, 4)))
	if cr == 0 {
		av = ag
		goto j
	}
W:
	av = 1
	goto j
R:
	c = aH
	goto S
U:
	aK = 3
	goto V
Y:
	d = aM
	goto Z
p:
	aV = aU
	goto q
r:
	aX = 0
	goto s
t:
	aZ = aY
	goto u
ab:
	Y = C
	goto g
b:
	bl = i(*H(p.Add(a, base.MemoryEA(m, v(u(cH+W&cG<<1)), 0, 2))))
	if u(bl) <= u(aX) {
		Y = C
		goto g
	}
	bm = a2 + -1
	if bm != 0 {
		W = bl
		x = C
		a2 = bm
		D = G
		E = J
		goto v
	}
	goto ab
y:
	c4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+O)), 0, 1))))
	c5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+257+bk)), 0, 1))))
	C = O
	G = c4
	J = c5
	goto b
z:
	K = Y
	goto A
h:
	dK = *I(p.Add(a, v(u(l0))+104))
	if dK == 0 {
		goto ac
	}
	dL = *I(p.Add(a, v(u(l0))+56))
	dM = *I(p.Add(a, v(u(l0))+108))
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(dL+dM+-1)), 0, 1))))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5792, 4)))
	aa = 1
	*I(p.Add(a, v(u(l0))+v(k[82]))) = bJ + aa
	dN = *I(p.Add(a, v(u(l0))+v(k[83])))
	bK = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(bJ+dN)), 0, 1))) = b(bK)
	bL = *I(p.Add(a, v(u(l0))+v(k[82])))
	*I(p.Add(a, v(u(l0))+v(k[82]))) = bL + aa
	dO = *I(p.Add(a, v(u(l0))+v(k[83])))
	*B(p.Add(a, base.MemoryEA(m, v(u(bL+dO)), 0, 1))) = b(bK)
	bM = *I(p.Add(a, v(u(l0))+v(k[82])))
	*I(p.Add(a, v(u(l0))+v(k[82]))) = bM + aa
	dP = *I(p.Add(a, v(u(l0))+v(k[83])))
	*B(p.Add(a, base.MemoryEA(m, v(u(bM+dP)), 0, 1))) = b(bI)
	bN = ab + bI<<2
	dQ = i(*H(p.Add(a, base.MemoryEA(m, v(u(bN)), 0, 2))))
	dR = dQ + aa
	*H(p.Add(a, u(bN))) = h(dR)
	dS = *I(p.Add(a, v(u(l0))+v(k[82])))
	dT = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5796, 4)))
	if dS != dT {
		goto e
	}
	bO = 0
	au = *I(p.Add(a, v(u(l0))+92))
	if au < bO {
		bP = bO
		goto ad
	}
	dU = *I(p.Add(a, v(u(l0))+56))
	bP = dU + au
ad:
	dV = *I(p.Add(a, v(u(l0))+108))
	Fn66541(m, l0, bP, dV-au, 0)
	a = m.M
	dW = *I(p.Add(a, v(u(l0))+108))
	*I(p.Add(a, v(u(l0))+92)) = dW
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 28, 4)))
	Fn66539(m, t)
	a = m.M
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4)))
	bR = *I(p.Add(a, v(u(s))+16))
	if u(bQ) < u(bR) {
		goto ae
	}
	f = bR
af:
	if f == 0 {
		goto e
	}
	if f == 0 {
		goto ag
	}
	dX = *I(p.Add(a, v(u(s))+12))
	dY = *I(p.Add(a, v(u(t))+16))
	base.MemoryCopy(m, dX, dY, f)
ag:
	dZ = *I(p.Add(a, v(u(s))+12))
	*I(p.Add(a, v(u(s))+12)) = dZ + f
	d0 = *I(p.Add(a, v(u(t))+16))
	*I(p.Add(a, v(u(t))+16)) = d0 + f
	d1 = *I(p.Add(a, v(u(s))+20))
	*I(p.Add(a, v(u(s))+20)) = d1 + f
	d2 = *I(p.Add(a, v(u(s))+16))
	*I(p.Add(a, v(u(s))+16)) = d2 - f
	bS = *I(p.Add(a, v(u(t))+20))
	*I(p.Add(a, v(u(t))+20)) = bS - f
	if bS != f {
		goto e
	}
	d3 = *I(p.Add(a, v(u(t))+8))
	*I(p.Add(a, v(u(t))+16)) = d3
e:
	d4 = *I(p.Add(a, v(u(l0))+108))
	*I(p.Add(a, v(u(l0))+108)) = d4 + 1
	d5 = *I(p.Add(a, v(u(l0))+116))
	*I(p.Add(a, v(u(l0))+116)) = d5 + -1
	d6 = *I(p.Add(a, u(l0)))
	d7 = *I(p.Add(a, base.MemoryEA(m, v(u(d6)), 16, 4)))
	if d7 != 0 {
		goto d
	}
	goto k
C:
	bw = an
	goto D
H:
	e = bF
	goto I
ac:
	bT = 1
	*I(p.Add(a, v(u(l0))+104)) = bT
	d8 = *I(p.Add(a, v(u(l0))+108))
	*I(p.Add(a, v(u(l0))+108)) = d8 + bT
	d9 = *I(p.Add(a, v(u(l0))+116))
	*I(p.Add(a, v(u(l0))+116)) = d9 + -1
	goto d
ae:
	f = bQ
	goto af
}
