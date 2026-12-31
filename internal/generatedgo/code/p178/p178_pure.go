package p178

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p177"
	"math"
	"sync/atomic"
	p "unsafe"
)

func Fn549(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, ax, c, ay, V, W, l, z, X, Y, Z, az, j, aa, ab, A i
	var C, n, aA, aB, ac, aC, ad, o, D, aD, E, aE, ae, af, aF, ag i
	var q, F, aG, G, aH, ah, ai, aI, aj, aJ, aK, ak, aL, aM, f, aN i
	var al, r, J, aO, K, aP, am, an, aQ, ao, s, L, aR, N, aS, ap i
	var aq, aT, ar, as, aU, aV, aW, O, P, Q, g, aX, aY, aZ, R, T i
	var a0, t, a1, a2, a3, w, x, y, at, au, a4, U, av, aw, a5, a6 i
	var d i
	e = 0
	ax = m.G0
	c = ax - 64
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = e
	*I(p.Add(a, v(u(c))+8)) = e
	if l0 == e {
		d = e
		goto a
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if ay == 52 {
		d = e
		goto a
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	W = base.B2i32(V == 63)
	l = l1 - W
	if 39 < l {
		d = e
		goto a
	}
	if l == 0 {
		goto g
	}
	base.MemoryCopy(m, c+16, l0+base.B2i32(V == 63), l)
g:
	z = 0
	X = c + 16
	*B(p.Add(a, base.MemoryEA(m, v(u(X+l)), 0, 1))) = b(z)
	Y = 43
	Z = Fn9470(m, X, Y)
	a = m.M
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))))
	if az == Y {
		goto h
	}
	j = z
i:
	if j != 0 {
		goto j
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	if aa == 0 {
		goto k
	}
	ab = 0
	A = aa
	C = ab
	n = ab
l:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 828, 4)))
	if u(aA) <= u(C) {
		goto b
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 836, 4)))
	ac = aB + n
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac+4)), 0, 4)))
	if ad == 0 {
		goto m
	}
	o = c + 16
	D = ad
n:
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	E = Fn3556(m, aD)
	a = m.M
	aE = i(*S(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	ae = Fn3556(m, aE)
	a = m.M
	if E != ae {
		ag = ae
		goto o
	}
	af = 1
	aF = i(*B(p.Add(a, u(o))))
	if aF != 0 {
		o = o + af
		D = D + af
		goto n
	}
	ag = E
o:
	if E-ag == 0 {
		goto p
	}
m:
	q = c + 16
	F = aC
q:
	aG = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	G = Fn3556(m, aG)
	a = m.M
	aH = i(*S(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	ah = Fn3556(m, aH)
	a = m.M
	if G != ah {
		aj = ah
		goto r
	}
	ai = 1
	aI = i(*B(p.Add(a, u(q))))
	if aI != 0 {
		q = q + ai
		F = F + ai
		goto q
	}
	aj = G
r:
	if G-aj != 0 {
		goto s
	}
p:
	aJ = *I(p.Add(a, v(u(l2))+108))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 836, 4)))
	ak = aK + n
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(ak+36)), 0, 4)))
	if aL != 0 {
		w = ak
		goto c
	}
t:
	d = 1
a:
	m.G0 = c + 64
	return d
b:
	d = W
	goto a
c:
	x = 1
	y = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l2))) = y + x
	at = l2 + 4
	au = at + y<<(uint(x)%32)
	a4 = i(*H(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 2))) = h(a4)
	U = at
	av = -1
u:
	aw = av + 1
	if y == aw {
		d = x
		goto a
	}
	a5 = i(*H(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 2))))
	a6 = i(*H(p.Add(a, u(au))))
	if a5 != a6 {
		U = U + 2
		av = aw
		goto u
	}
	*I(p.Add(a, u(l2))) = y
	d = x
	goto a
v:
	w = g + 9370976
	goto c
d:
	w = f + 9370976
	goto c
j:
	as = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))) = b(as)
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 1, 1))))
	if aU == as {
		d = z
		goto a
	}
	Fn551(m, c+12, c+8, c+16)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto e
	}
	Fn551(m, c+12, c+8, j+1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto e
	}
	O = *I(p.Add(a, v(u(c))+12))
	if O == 0 {
		goto b
	}
	P = *I(p.Add(a, v(u(c))+8))
	if P == 0 {
		goto b
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	if Q != 0 {
		goto w
	}
	g = 0
x:
	if g == 1560 {
		goto b
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(k[0]))), 0, 4)))
	if aX != P {
		goto y
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(k[1]))), 0, 4)))
	if aY == O {
		goto v
	}
y:
	g = g + 60
	goto x
h:
	j = Z
	goto i
k:
	f = 0
z:
	if f == 1560 {
		goto b
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[2]))), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[3]))), 0, 4)))
	if al == 0 {
		goto A
	}
	r = c + 16
	J = al
B:
	aO = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	K = Fn3556(m, aO)
	a = m.M
	aP = i(*S(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))))
	am = Fn3556(m, aP)
	a = m.M
	if K != am {
		ao = am
		goto C
	}
	an = 1
	aQ = i(*B(p.Add(a, u(r))))
	if aQ != 0 {
		r = r + an
		J = J + an
		goto B
	}
	ao = K
C:
	if K-ao == 0 {
		goto d
	}
A:
	s = c + 16
	L = aN
D:
	aR = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	N = Fn3556(m, aR)
	a = m.M
	aS = i(*S(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	ap = Fn3556(m, aS)
	a = m.M
	if N != ap {
		ar = ap
		goto E
	}
	aq = 1
	aT = i(*B(p.Add(a, u(s))))
	if aT != 0 {
		s = s + aq
		L = L + aq
		goto D
	}
	ar = N
E:
	if N-ar == 0 {
		goto d
	}
	f = f + 60
	goto z
s:
	aM = *I(p.Add(a, v(u(l2))+108))
	A = aM
	C = C + 1
	n = n + 60
	goto l
e:
	return 0
w:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 828, 4)))
	R = aZ
	T = 0
F:
	if R == 0 {
		goto b
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 836, 4)))
	t = a0 + T
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(t+12)), 0, 4)))
	if a1 != P {
		goto f
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(t+20)), 0, 4)))
	if a2 != O {
		goto f
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(t+36)), 0, 4)))
	if a3 == 0 {
		goto t
	}
	w = t
	goto c
f:
	R = R + -1
	T = T + 60
	goto F
}
func Fn673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32, l16 int32, l17 int32) int32 {
	a := m.M
	var b, l, h, c, g, n, o, q, r, s, t, w, x, y, z, A i
	var C, D, E, F, G, H, J, K, d, L, N, O, P, Q, R, S i
	var T, V, W, X, Y, Z, j, e, f, aa, ab, k, ac, ad i
	b = Fn3731(m, 2688, 525115, 1267)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	h = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l17)), 0, 4))) = h
	if b == h {
		j = -2
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 2500, 4))) = 16384
	if l13 == 0 {
		goto h
	}
	c = l13
j:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == 0 {
		goto h
	}
	n = Fn9471(m, g, 298929)
	a = m.M
	if n != 0 {
		goto k
	}
	o = Fn3822(m, c, b+2584)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		goto c
	}
	e = 1286
	f = 316
b:
	Fn2571(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn2573(m, 525115, e, 216053)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 20, f, k, k)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
f:
	Fn675(m, b)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		return -2
	}
a:
	return 0
g:
	return j
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 2612, 4))) = l7
	*I(p.Add(a, v(u(b))+24)) = l5
	*I(p.Add(a, v(u(b))+20)) = l4
	*I(p.Add(a, v(u(b))+16)) = l3
	*I(p.Add(a, v(u(b))+12)) = l2
	*I(p.Add(a, v(u(b))+4)) = l1
	*I(p.Add(a, u(b))) = l0
	*I(p.Add(a, v(u(b))+2460)) = -1
	*I(p.Add(a, v(u(b))+28)) = l8
	*I(p.Add(a, v(u(b))+2440)) = 240
	if l5 != 0 {
		goto l
	}
	*I(p.Add(a, v(u(b))+2608)) = 1
l:
	G = Fn674(m, b, l11)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto f
	}
	if l10 == 0 {
		goto m
	}
	J = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l10, i(52), 4))), base.Ui32(i(1))))
	if base.B2i32(0 < J) == 0 {
		goto f
	}
m:
	*I(p.Add(a, v(u(b))+36)) = l10
	if l12 == 0 {
		goto n
	}
	K = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l12, i(52), 4))), base.Ui32(i(1))))
	if base.B2i32(0 < K) == 0 {
		goto f
	}
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 2660, 4))) = l16
	*I(p.Add(a, v(u(b))+44)) = l12
	if l15 == 0 {
		goto i
	}
	d = l15
o:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	switch L {
	case 0:
		goto i
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	default:
	}
d:
	d = d + 8
	goto o
c:
	c = c + 20
	goto j
k:
	r = Fn9471(m, g, 294765)
	a = m.M
	if r != 0 {
		goto t
	}
	s = Fn3829(m, c, b+2500)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto c
	}
	e = 1293
	f = 316
	goto b
t:
	w = Fn9471(m, g, 537060)
	a = m.M
	if w != 0 {
		goto u
	}
	x = Fn3830(m, c, b+2504)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto c
	}
	e = 1300
	f = 316
	goto b
u:
	z = Fn9471(m, g, 519880)
	a = m.M
	if z != 0 {
		goto v
	}
	A = Fn3822(m, c, b+2588)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if A != 0 {
		goto c
	}
	e = 1307
	f = 316
	goto b
v:
	D = Fn9471(m, g, 427269)
	a = m.M
	if D != 0 {
		e = 1318
		f = 323
		goto b
	}
	E = Fn3822(m, c, b+2592)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto c
	}
	e = 1314
	f = 316
	goto b
i:
	R = Fn672(m, b, l14)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto w
	}
	e = 1374
	f = 316
	goto b
s:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 2676, 4))) = Q
	goto d
r:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 2672, 4))) = P
	goto d
q:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 2668, 4))) = O
	goto d
p:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 2664, 4))) = N
	goto d
w:
	T = i(*B(p.Add(a, v(u(b))+49)))
	if T&8 != 0 {
		goto e
	}
	V = *I(p.Add(a, v(u(b))+12))
	if 769 < V {
		goto e
	}
	W = Fn2786(m, l6, 878768)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto e
	}
	Y = Fn2786(m, l6, 1051074)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto e
	}
	*I(p.Add(a, v(u(b))+2472)) = 1
e:
	*I(p.Add(a, u(l17))) = b
	j = 1
	goto g
}
func Fn932(m *base.Module, l0 int32) int32 {
	a := m.M
	var as, d, x, at, au, y, av, aw, ax, ay, z, az, aA, k, aB, aC i
	var aD, A, h, aE, aF, aG, C, D, E, F, G, H, aH, aI, aJ, l i
	var f, aK, aL, aM, K, L, N, O, P, Q, R, aN, aO, aP, aQ, S i
	var aR, aS, aT, T, V, W, e, c, g, aU, X, t, aV, aW, aX, n i
	var aY, aZ, a0, Y, o, a1, a2, a3, Z, aa, ab, ac, ad, ae, q, a4 i
	var a5, a6, af, ag, ah, ai, aj, ak, a7, a8, al, a9, ba, am, bb, bc i
	var bd, an, be, bf, bg, ao, ap, aq, bh, w, bi, bj, bk, bl, ar, b i
	var r, s j
	_, _, _ = ba, bb, bi
	as = m.G0
	d = as - 16
	m.G0 = d
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	at = Fn136(m, l0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		goto k
	}
	b = 0
b:
	m.G0 = d + 16
	return b
k:
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 2028, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+2049)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+2044)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+2036)), 0, 8))) = r
	y = 0
	av = Fn933(m, l0, d+12, d+8, y)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto l
	}
	Fn2571(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn2573(m, 531317, 155, 420519)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	z = 0
	Fn863(m, l0, 70, 191, z, z)
	a = m.M
	az = m.ExcPending
	if az == 0 {
		b = y
		goto b
	}
a:
	return 0
l:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 752, 4)))
	if aA != 0 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	aB = *I(p.Add(a, v(u(l0))+12))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 116, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 40, 4)))
	A = aD & 8
	if A != 0 {
		goto m
	}
	h = 770
n:
	if k == h {
		G = 0
		goto f
	}
	aE = *I(p.Add(a, v(u(l0))+12))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 116, 4)))
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(aF)), 40, 1))))
	if aG&8 != 0 {
		goto o
	}
	if k < h {
		goto p
	}
	C = 1
q:
	H = C
r:
	if 0 < H {
		goto s
	}
	Fn2571(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn2573(m, 531317, 168, 420519)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn863(m, l0, 40, 297, 122093, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	b = 0
	goto b
c:
	aS = *I(p.Add(a, v(u(l0))+60))
	if aS == 0 {
		goto t
	}
	if l0 == 0 {
		goto d
	}
	aT = *I(p.Add(a, u(l0)))
	if aT != 0 {
		goto d
	}
	T = *I(p.Add(a, v(u(l0))+984))
	if T != 0 {
		e = T
		goto g
	}
	V = *I(p.Add(a, v(u(l0))+4))
	if V == 0 {
		goto d
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4)))
	if W != 0 {
		e = W
		goto g
	}
d:
	e = 0
g:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	g = 0
u:
	if e != 0 {
		goto v
	}
	X = -1
w:
	if X <= g {
		goto x
	}
	t = 0
	if e == t {
		n = t
		goto e
	}
	if g < 0 {
		n = t
		goto e
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if aV <= g {
		n = 0
		goto e
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW+g<<2)), 0, 4)))
	n = aX
e:
	aY = *I(p.Add(a, v(u(l0))+12))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 116, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 40, 4)))
	Y = n + a0&8
	o = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 32, 4)))
	if c == o {
		ad = 0
		goto h
	}
	a1 = *I(p.Add(a, v(u(l0))+12))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 116, 4)))
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a2)), 40, 1))))
	if a3&8 != 0 {
		goto y
	}
	if c < o {
		goto z
	}
	Z = 1
A:
	ae = Z
B:
	if ae < 0 {
		goto C
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 36, 4)))
	if c == q {
		aj = 0
		goto i
	}
	a4 = *I(p.Add(a, v(u(l0))+12))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 116, 4)))
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a5)), 40, 1))))
	if a6&8 != 0 {
		goto D
	}
	if c < q {
		goto E
	}
	af = 1
F:
	ak = af
G:
	if ak < 1 {
		goto H
	}
C:
	g = g + 1
	goto u
s:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if A != 0 {
		goto I
	}
	f = 771
J:
	if l == f {
		P = 0
		goto j
	}
	aK = *I(p.Add(a, v(u(l0))+12))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 116, 4)))
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(aL)), 40, 1))))
	if aM&8 != 0 {
		goto K
	}
	if l < f {
		goto L
	}
	K = 1
M:
	Q = K
N:
	if -1 < Q {
		goto c
	}
	R = 0
	aN = Fn269(m, l0, 123, f, R)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Fn2573(m, 531317, 185, 420519)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	S = 0
	Fn863(m, l0, 40, 786691, S, S)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	b = R
	goto b
m:
	h = 65279
	goto n
f:
	H = G
	goto r
o:
	if k == 256 {
		goto O
	}
	D = k
P:
	if h == 256 {
		goto Q
	}
	E = h
R:
	if E < D {
		goto S
	}
	F = 1
T:
	G = F
	goto f
p:
	C = -1
	goto q
O:
	D = 65280
	goto P
Q:
	E = 65280
	goto R
S:
	F = -1
	goto T
I:
	f = 65277
	goto J
j:
	Q = P
	goto N
K:
	if l == 256 {
		goto U
	}
	L = l
V:
	if f == 256 {
		goto W
	}
	N = f
X:
	if N < L {
		goto Y
	}
	O = 1
Z:
	P = O
	goto j
L:
	K = -1
	goto M
U:
	L = 65280
	goto V
W:
	N = 65280
	goto X
Y:
	O = -1
	goto Z
t:
	bf = *I(p.Add(a, v(u(l0))+460))
	if bf != 0 {
		goto aa
	}
	ap = 68
ab:
	aq = 1
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2264, 4)))
	w = 0
	bi = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, bh+ap, i(0), 4))), base.Ui32(aq)))
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+280)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+272)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+264)), 0, 8))) = s
	*J(p.Add(a, v(u(l0))+256)) = s
	*I(p.Add(a, v(u(l0))+936)) = w
	*I(p.Add(a, v(u(l0))+640)) = w
	bj = *I(p.Add(a, v(u(l0))+12))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 116, 4)))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(bk)), 40, 1))))
	if bl&8 == w {
		b = aq
		goto b
	}
	ar = 1
	*I(p.Add(a, v(u(l0))+144)) = ar
	b = ar
	goto b
x:
	Fn2571(m)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Fn2573(m, 531317, 216, 420519)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	an = 0
	Fn863(m, l0, 40, 181, 284300, an)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	b = an
	goto b
H:
	a7 = *I(p.Add(a, v(u(l0))+460))
	if a7 == 0 {
		goto ac
	}
	a8 = *I(p.Add(a, v(u(l0))+592))
	if a8 != 0 {
		goto ad
	}
ac:
	al = 1
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2264, 4)))
	ba = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, a9, i(80), 4))), base.Ui32(al)))
	b = al
	goto b
v:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	X = aU
	goto w
h:
	ae = ad
	goto B
y:
	if c == 256 {
		goto ae
	}
	aa = c
af:
	if o == 256 {
		goto ag
	}
	ab = o
ah:
	if ab < aa {
		goto ai
	}
	ac = 1
aj:
	ad = ac
	goto h
z:
	Z = -1
	goto A
ae:
	aa = 65280
	goto af
ag:
	ab = 65280
	goto ah
ai:
	ac = -1
	goto aj
i:
	ak = aj
	goto G
D:
	if c == 256 {
		goto ak
	}
	ag = c
al:
	if q == 256 {
		goto am
	}
	ah = q
an:
	if ah < ag {
		goto ao
	}
	ai = 1
ap:
	aj = ai
	goto i
E:
	af = -1
	goto F
ak:
	ag = 65280
	goto al
am:
	ah = 65280
	goto an
ao:
	ai = -1
	goto ap
ad:
	am = 1
	bb = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, x, i(84), 4))), base.Ui32(am)))
	*I(p.Add(a, v(u(l0))+684)) = 0
	b = am
	goto b
aa:
	bg = *I(p.Add(a, v(u(l0))+592))
	if bg != 0 {
		goto aq
	}
	ao = 68
ar:
	ap = ao
	goto ab
aq:
	ao = 72
	goto ar
}
func Fn1573(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, b, R, e, S, f, T, E, t, U, V, W, l, w, x, F i
	var X, G, Y, H, c, Z, J, K, g, h, j, n, aa, L, y, ab i
	var ac, ad, d, k, s, ae, af, ag, ah, ai, aj, ak, al, am, an, ao i
	var ap, aq, ar, as, at, au, o, q, r, av, aw, ax, ay, az, N, aA i
	var aB, aC, aD, aE, aF, aG, z, aH, aI, aJ, O, aK, P, aL, A, aM i
	var aN, aO, C, aP, D i
	Q = m.G0
	b = Q - 32
	m.G0 = b
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = Fn1530(m, l1, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if e == 0 {
		goto i
	}
	f = 0
j:
	if e != 0 {
		goto k
	}
	E = -1
l:
	if E <= f {
		D = 1
		goto d
	}
	t = 0
	if e == t {
		l = t
		goto e
	}
	if f < 0 {
		l = t
		goto e
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if U <= f {
		l = 0
		goto e
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V+f<<2)), 0, 4)))
	l = W
e:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	x = *I(p.Add(a, v(u(l))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 0
	F = Fn4143(m, x)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if F != 0 {
		H = F
		goto m
	}
	G = Fn4144(m, x)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if G == 0 {
		goto h
	}
	H = G
m:
	c = Fn5303(m, w)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if c == 0 {
		goto h
	}
	J = -1
	K = 0
	g = K
	h = J
	j = J
	n = K
n:
	if c != 0 {
		goto o
	}
	L = -1
p:
	if L <= g {
		goto q
	}
	y = 0
	if c == y {
		d = y
		goto f
	}
	if g < 0 {
		d = y
		goto f
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if ab <= g {
		d = 0
		goto f
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac+g<<2)), 0, 4)))
	d = ad
f:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if k == 0 {
		goto b
	}
	s = *I(p.Add(a, v(u(d))+4))
	ae = Fn9471(m, s, 287893)
	a = m.M
	if ae != 0 {
		goto r
	}
	af = Fn9460(m, k, b+28, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))))
	if ai != 0 {
		goto b
	}
	o = af
	q = j
	r = n
c:
	g = g + 1
	h = o
	j = q
	n = r
	goto n
d:
	m.G0 = b + 32
	return D
g:
	Fn4796(m, A, 459)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn2571(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn2573(m, 526535, 35, 85953)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	C = 0
	Fn2574(m, 13, 219, C, C)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	D = C
	goto d
b:
	Fn2571(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn2573(m, 526535, 102, 376496)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	O = *I(p.Add(a, v(u(d))+8))
	aK = *I(p.Add(a, v(u(d))+4))
	*I(p.Add(a, v(u(b))+16)) = aK
	if O != 0 {
		goto s
	}
	P = w
t:
	*I(p.Add(a, v(u(b))+20)) = P
	Fn2574(m, 13, 218, 173487, b+16)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	A = c
	goto g
i:
	Fn2571(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn2573(m, 526535, 29, 85953)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	z = 0
	Fn2574(m, 13, 172, z, z)
	a = m.M
	aH = m.ExcPending
	if aH == 0 {
		D = z
		goto d
	}
a:
	return 0
u:
	Fn2571(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn2573(m, 526535, 107, 376496)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+4)) = w
	*I(p.Add(a, u(b))) = x
	Fn2574(m, 13, 218, 173452, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	A = 0
	goto g
k:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	E = T
	goto l
h:
	goto u
q:
	av = *I(p.Add(a, v(u(b))+24))
	aw = Fn1568(m, H, h, j, av, n)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto v
	}
	Fn2571(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn2573(m, 526535, 113, 376496)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	N = 0
	Fn2574(m, 13, 524301, N, N)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	A = c
	goto g
o:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	L = aa
	goto p
r:
	aj = Fn9471(m, s, 39218)
	a = m.M
	if aj != 0 {
		goto w
	}
	ak = Fn9460(m, k, b+28, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 1))))
	if an != 0 {
		goto b
	}
	o = h
	q = ak
	r = n
	goto c
w:
	ao = Fn9471(m, s, 315415)
	a = m.M
	if ao != 0 {
		goto x
	}
	ap = Fn1560(m, k, b+24)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto b
	}
	ar = *I(p.Add(a, v(u(b))+24))
	if ar != 0 {
		o = h
		q = j
		r = n
		goto c
	}
	goto b
x:
	as = Fn9471(m, s, 140802)
	a = m.M
	if as != 0 {
		goto b
	}
	at = Fn9471(m, k, 315393)
	a = m.M
	if at == 0 {
		o = h
		q = j
		r = 2
		goto c
	}
	au = Fn9471(m, k, 393115)
	a = m.M
	if au != 0 {
		goto b
	}
	o = h
	q = j
	r = 1
	goto c
v:
	Fn4796(m, c, 459)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	f = f + 1
	goto j
s:
	P = O
	goto t
}
func Fn3811(m *base.Module, l0 int32) int32 {
	a := m.M
	var U, f, V, W, q, X, F, Y, G, H, Z, aa, r, K, ab, ac i
	var ad, s, ae, n, l, af, ag, L, ah, t, N, w, g, x, h, y i
	var z, A, ai, aj, ak, c, al, C, d, D, e, O, P, Q, E, am i
	var an, ao, R, ap, aq, ar, S, k, as, at, o i
	var T, au, av j
	_, _ = am, an
	U = m.G0
	f = U - 32
	m.G0 = f
	if l0 != 0 {
		goto f
	}
	Fn2571(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn2573(m, 530304, 459, 303827)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	q = 0
	Fn2574(m, 15, 786690, q, q)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	o = q
c:
	m.G0 = f + 32
	return o
f:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if F != 0 {
		goto g
	}
	G = -1
h:
	H = i(u(G*20+27) >> 3)
	Z = *I(p.Add(a, u(l0)))
	aa = *I(p.Add(a, v(u(l0))+4))
	r = aa << 3
	if r != 0 {
		goto i
	}
	n = 0
j:
	l = Fn3730(m, (Z+H)<<3, 530304, 475)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if l != 0 {
		goto k
	}
	Fn3741(m, n, 530304, 477)
	a = m.M
	ag = m.ExcPending
	if ag == 0 {
		o = 0
		goto c
	}
a:
	return 0
g:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	G = Y
	goto h
i:
	K = Fn3739(m, r, 530304, 469)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if K != 0 {
		n = K
		goto j
	}
	Fn2571(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn2573(m, 530304, 471, 303827)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	s = 0
	Fn2574(m, 15, 111, s, s)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	o = s
	goto c
k:
	L = *I(p.Add(a, v(u(l0))+8))
	if L != 0 {
		goto l
	}
	t = -1
m:
	N = 0
	if N < t {
		goto n
	}
	w = N
o:
	g = l
	x = l + H<<3
	h = 0
	y = n
p:
	if w == h {
		goto q
	}
	z = *I(p.Add(a, v(u(l0))+8))
	A = 0
	if z == A {
		c = A
		goto d
	}
	if h < 0 {
		c = A
		goto d
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if ai <= h {
		c = 0
		goto d
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj+h<<2)), 0, 4)))
	c = ak
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 4))) = -1
	al = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = al
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+4)), 0, 4))) = C
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+12)), 0, 4))) = d
	D = *I(p.Add(a, v(u(c))+8))
	if D != 0 {
		goto r
	}
	e = x
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 4))) = e
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if D != 0 {
		goto t
	}
	P = O
u:
	if D != 0 {
		goto v
	}
	Q = 0
w:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	if E == 0 {
		goto x
	}
	if C != 2 {
		goto y
	}
	am = Fn1382(m, E, e, d)
	a = m.M
b:
	g = g + 20
	x = x + P<<3
	h = h + 1
	y = y + Q<<3
	goto p
l:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	t = ah
	goto m
n:
	w = t
	goto o
q:
	T = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f+12)), 0, 8))) = T
	*I(p.Add(a, base.MemoryEA(m, v(u(f+28)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f+20)), 0, 8))) = T
	S = 20
	k = l + w*S
	au = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = au
	as = *I(p.Add(a, base.MemoryEA(m, v(u(f+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k+16)), 0, 4))) = as
	av = *J(p.Add(a, base.MemoryEA(m, v(u(f+S)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 8))) = av
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = r
	*J(p.Add(a, u(k))) = 545460846592
	*I(p.Add(a, v(u(k))+8)) = n
	*J(p.Add(a, u(l0))) = 0
	Fn3800(m, l0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	o = l
	goto c
r:
	e = y
	goto s
t:
	P = 0
	goto u
v:
	Q = O
	goto w
x:
	switch C + -4 {
	case 0, 1:
		goto z
	case 2, 3:
		goto A
	default:
	}
	if u(d) < 9 {
		goto B
	}
	if d == 0 {
		goto b
	}
	base.MemoryFill(m, e, i(0), d)
	goto b
y:
	an = Fn1383(m, E, e, d)
	a = m.M
	goto b
z:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if R == 0 {
		goto C
	}
	if d == 0 {
		goto e
	}
	base.MemoryCopy(m, e, R, d)
e:
	ap = *I(p.Add(a, v(u(c))+4))
	if ap != 4 {
		goto b
	}
	aq = *I(p.Add(a, v(u(c))+12))
	ar = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e+aq)), 0, 1))) = b(ar)
	goto b
A:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = ao
	goto b
C:
	if d == 0 {
		goto e
	}
	base.MemoryFill(m, e, i(0), d)
	goto e
B:
	if d == 0 {
		goto b
	}
	if d == 0 {
		goto b
	}
	base.MemoryCopy(m, e, c+32, d)
	goto b
}
func Fn4154(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, b, c, K, s, L, N, O, t, P, Q, w, R, S, x, T i
	var U, V, W, X, y, Y, Z, d, aa, e, h, n, z, f, ab, g i
	var ac, ad, ae, af, ag, ah, o, q, r, A, ai, aj, ak, al, B, C i
	var am, an, ao, ap, D, aq, ar, E, as, at, au, l, av, aw, ax, F i
	var G j
	_, _, _, _ = ae, ak, ao, au
	H = m.G0
	b = H - 32
	m.G0 = b
	G = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = G
	*J(p.Add(a, v(u(b))+16)) = G
	c = Fn4166(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	s = Fn3730(m, 8, 523176, 270)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+28)) = s
	if s == 0 {
		goto b
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if N == 0 {
		goto d
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if O == 0 {
		goto d
	}
	t = Fn3730(m, 8, 523176, 273)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+16)) = t
	if t == 0 {
		goto b
	}
d:
	Q = *I(p.Add(a, u(c)))
	if Q == 0 {
		goto h
	}
	w = Fn3730(m, 8, 523176, 275)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+20)) = w
	if w == 0 {
		goto b
	}
h:
	S = *I(p.Add(a, v(u(c))+4))
	if S == 0 {
		goto i
	}
	x = Fn3730(m, 8, 523176, 277)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+24)) = x
	if x == 0 {
		goto b
	}
i:
	U = Fn4153(m, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto j
	}
	Fn2571(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn2573(m, 523176, 281, 97869)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	y = 0
	Fn2574(m, 8, 786704, y, y)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	l = 0
k:
	if l == 16 {
		goto l
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(b+16+l)), 0, 4)))
	Fn3734(m, av, 523176, 322)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	l = l + 4
	goto k
e:
	m.G0 = b + 32
	return F
c:
	F = 0
	goto e
a:
	return 0
j:
	Z = *I(p.Add(a, base.MemoryEA(m, 0, 17638420, 4)))
	if Z != 0 {
		goto f
	}
	d = Fn3451(m, 1208, 1209)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if d == 0 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = 1213
	*I(p.Add(a, v(u(d))+20)) = 1212
	*I(p.Add(a, v(u(d))+12)) = 1210
	*I(p.Add(a, v(u(d))+16)) = 1211
m:
	*I(p.Add(a, k[4])) = d
	if d != 0 {
		goto f
	}
	D = 287
n:
	Fn2571(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn2573(m, 523176, D, 97869)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	E = 0
	Fn2574(m, 8, 524303, E, E)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if l1 == 0 {
		goto o
	}
	at = *I(p.Add(a, base.MemoryEA(m, 0, 17638424, 4)))
	au = Fn4028(m, at)
	a = m.M
o:
	goto b
f:
	e = 0
	h = b + -4
	n = b + 12
p:
	if e == 4 {
		goto q
	}
	z = n + 4
	f = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if f == 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = c
	*I(p.Add(a, u(f))) = e
	ab = *I(p.Add(a, k[4]))
	g = Fn3458(m, ab, f)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h+4)), 0, 4))) = g
	if g == 0 {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = -1
r:
	ad = *I(p.Add(a, k[4]))
	ae = Fn3455(m, ad, f)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *I(p.Add(a, k[4]))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 56, 4)))
	if ah == 0 {
		goto g
	}
	if g == 0 {
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = e
s:
	o = e
	q = h
	r = n
t:
	if 1 <= o {
		goto u
	}
	D = 308
	goto n
q:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	*I(p.Add(a, v(u(c))+20)) = am & -14
	if l1 == 0 {
		goto v
	}
	an = *I(p.Add(a, base.MemoryEA(m, 0, 17638424, 4)))
	ao = Fn4028(m, an)
	a = m.M
v:
	ap = *I(p.Add(a, v(u(c))+8))
	F = ap
	goto e
g:
	e = e + 1
	h = h + 4
	n = z
	goto p
u:
	A = o + -1
	ai = *I(p.Add(a, k[4]))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	ak = Fn3457(m, ai, aj)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if B == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4))) = A
w:
	C = -4
	o = A
	q = q + C
	r = r + C
	goto t
l:
	Fn1109(m, c)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var aH, c, z, aI, q, aJ, d, aK, r, aL, s, aM, t, aN, e, aO i
	var j, aP, aQ, aR, A, l, aS, aa, ab, ac, w, f, C, D, ad, aT i
	var E, aU, aV, aW, ae, af, aX, aY, aZ, F, a0, G, n, a1, ag, ah i
	var ai, x, g, H, J, aj, a2, K, a3, a4, a5, ak, al, a6, a7, a8 i
	var L, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn i
	var bo, bp, bq, br, bs, bt, bu, bv, am, an, ao, ap, N, O, bw, bx i
	var by, bz, bA, bB, bC, bD, aq, ar, as, P, o, bE, at, au, av, y i
	var h, Q, R, aw, bF, S, bG, bH, bI, ax, ay, bJ, bK, bL, T, U i
	var bM, bN, bO, bP, bQ, bR, bS, bT, az, bU, V, aA, bV, bW, W, bX i
	var bY, bZ, b0, b1, b, b2, aB, b3, aC, b4, X, aD, aE, aF, Y, Z i
	var b5, b6, aG i
	_, _, _, _, _, _ = aR, aT, a2, bF, bM, b0
	Fn1421(m, l7)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	c = 0
	z = Fn1423(m, l7)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	q = Fn1423(m, l7)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	d = Fn1423(m, l7)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	r = Fn1423(m, l7)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	s = Fn1423(m, l7)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	t = Fn1423(m, l7)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	e = Fn1423(m, l7)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if e == 0 {
		b = c
		goto b
	}
	j = l5 >> 1
	if l2 == 0 {
		goto m
	}
	aP = Fn1369(m, l1, l2)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 0 {
		goto g
	}
	b = c
b:
	Fn1371(m, t)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if l7 == 0 {
		goto h
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 36, 4)))
	if aB == 0 {
		goto n
	}
	*I(p.Add(a, v(u(l7))+36)) = aB + -1
o:
	return b
a:
	return 0
g:
	bf = Fn1473(m, e, l3)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf == 0 {
		b = c
		goto b
	}
	bh = Fn1452(m, r, e, l4, l7)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh == 0 {
		b = c
		goto b
	}
	bj = Fn1452(m, d, l4, e, l7)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj == 0 {
		b = c
		goto b
	}
	bl = Fn1471(m, d, d, l4, l7)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl == 0 {
		b = c
		goto b
	}
	bn = Fn1471(m, r, r, e, l7)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn == 0 {
		b = c
		goto b
	}
	bp = Fn1439(m, d, d, r)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp == 0 {
		b = c
		goto b
	}
	br = Fn1471(m, s, e, l4, l7)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br == 0 {
		b = c
		goto b
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if base.B2i32(bt != 0) == 0 {
		goto p
	}
	bu = Fn1436(m, d, d, s)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu == 0 {
		b = c
		goto b
	}
p:
	if 2047 < l5 {
		goto q
	}
	am = 0
r:
	if 3071 < l5 {
		goto s
	}
	an = am
t:
	ao = j * 20
	if l2 != 0 {
		goto u
	}
	ap = 0
v:
	N = ap
i:
	switch N {
	case 0:
		goto w
	default:
	}
	bA = Fn1444(m, l0, d, l1, s, l7)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA == 0 {
		goto c
	}
	bC = Fn1436(m, l0, l0, l1)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC == 0 {
		goto c
	}
	aq = 1
	if aq < ao {
		goto x
	}
	ar = aq
y:
	as = ar
z:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = P + -1
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if bE&4 == 0 {
		goto A
	}
	at = *I(p.Add(a, v(u(l0))+8))
	au = 0
	if au < at {
		goto B
	}
	av = au
C:
	y = 0
	h = y
	Q = y
	R = y
	aw = y
D:
	if av == h {
		goto E
	}
	bF = base.B2i32(o == h)
	if o == h {
		goto F
	}
	S = aw
G:
	bG = *I(p.Add(a, u(l0)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG+Q)), 0, 4)))
	bI = Fn1357(m, bH)
	a = m.M
	if o == h {
		goto H
	}
	ax = 0
I:
	h = h + 1
	Q = Q + 4
	R = (S^-1)&32 + R + ax
	aw = S
	goto D
m:
	aR = 9588768
	A = *I(p.Add(a, base.MemoryEA(m, 9588768, 4, 4)))
	l = A + -1
	aS = i(*B(p.Add(a, base.MemoryEA(m, 9588768, 16, 1))))
	if aS&4 == 0 {
		goto J
	}
	aa = *I(p.Add(a, k[5]))
	ab = 0
	if ab < aa {
		goto K
	}
	ac = ab
L:
	w = 0
	f = w
	C = w
	D = w
	ad = w
M:
	if ac == f {
		goto N
	}
	aT = base.B2i32(l == f)
	if l == f {
		goto O
	}
	E = ad
P:
	aU = *I(p.Add(a, k[6]))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU+C)), 0, 4)))
	aW = Fn1357(m, aV)
	a = m.M
	if l == f {
		goto Q
	}
	ae = 0
R:
	f = f + 1
	C = C + 4
	D = (E^-1)&32 + D + ae
	ad = E
	goto M
d:
	if j < F {
		b = c
		goto b
	}
	a0 = 9588768
	G = *I(p.Add(a, k[7]))
	n = G + -1
	a1 = i(*B(p.Add(a, k[8])))
	if a1&4 == 0 {
		goto S
	}
	ag = *I(p.Add(a, k[5]))
	ah = 0
	if ah < ag {
		goto T
	}
	ai = ah
U:
	x = 0
	g = x
	H = x
	J = x
	aj = x
V:
	if ai == g {
		goto W
	}
	a2 = base.B2i32(n == g)
	if n == g {
		goto X
	}
	K = aj
Y:
	a3 = *I(p.Add(a, k[6]))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3+H)), 0, 4)))
	a5 = Fn1357(m, a4)
	a = m.M
	if n == g {
		goto Z
	}
	ak = 0
aa:
	g = g + 1
	H = H + 4
	J = (K^-1)&32 + J + ak
	aj = K
	goto V
J:
	if A != 0 {
		goto ab
	}
	F = 0
	goto d
K:
	ac = aa
	goto L
N:
	if A != 0 {
		goto ac
	}
	af = 0
ad:
	F = af
	goto d
O:
	E = -1
	goto P
Q:
	ae = aW
	goto R
ac:
	af = D
	goto ad
ab:
	aX = *I(p.Add(a, k[6]))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX+l<<2)), 0, 4)))
	aZ = Fn1357(m, aY)
	a = m.M
	F = aZ + l<<5
	goto d
e:
	a9 = Fn1475(m, z, a0, j-L)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 == 0 {
		b = c
		goto b
	}
	bb = Fn1475(m, q, 9391864, j)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb == 0 {
		b = c
		goto b
	}
	bd = Fn1439(m, q, q, z)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == 0 {
		b = c
		goto b
	}
	goto g
S:
	if G != 0 {
		goto ae
	}
	L = 0
	goto e
T:
	ai = ag
	goto U
W:
	if G != 0 {
		goto af
	}
	al = 0
ag:
	L = al
	goto e
X:
	K = -1
	goto Y
Z:
	ak = a5
	goto aa
af:
	al = J
	goto ag
ae:
	a6 = *I(p.Add(a, k[6]))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6+n<<2)), 0, 4)))
	a8 = Fn1357(m, a7)
	a = m.M
	L = a8 + n<<5
	goto e
q:
	am = 5
	goto r
s:
	an = 4
	goto t
u:
	ap = 1
	goto v
c:
	b = 0
	goto b
ah:
	b0 = Fn1683(m, l8, 3, 0)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b = 1
	goto b
w:
	O = 0
	bw = Fn1679(m, l1, q, O, l7)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw == 0 {
		b = O
		goto b
	}
	by = Fn1436(m, l1, l1, z)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by == 0 {
		b = O
		goto b
	}
	N = 1
	goto i
x:
	ar = ao
	goto y
ai:
	N = 0
	goto i
j:
	return 0
aj:
	if V == 7 {
		goto ah
	}
	goto j
ak:
	U = 0
	bM = Fn1683(m, l8, U, 2)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = Fn1369(m, t, l0)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO == 0 {
		b = U
		goto b
	}
	bQ = Fn1486(m, t, 1)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ == 0 {
		b = U
		goto b
	}
	bS = Fn1453(m, t, l6, l7)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if bS == 0 {
		goto k
	}
	az = Fn1689(m, l0, an, l7, l8)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if 0 < az {
		goto al
	}
	V = i(u(az)>>30) & 2
am:
	switch V {
	case 0:
		goto k
	case 1:
		goto j
	case 2:
		b = 0
		goto b
	default:
	}
	goto aj
f:
	if T <= j {
		goto ak
	}
	if l2 == 0 {
		goto ai
	}
	goto c
A:
	if P != 0 {
		goto an
	}
	T = 0
	goto f
B:
	av = at
	goto C
E:
	if P != 0 {
		goto ao
	}
	ay = 0
ap:
	T = ay
	goto f
F:
	S = -1
	goto G
H:
	ax = bI
	goto I
ao:
	ay = R
	goto ap
an:
	bJ = *I(p.Add(a, u(l0)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(bJ+o<<2)), 0, 4)))
	bL = Fn1357(m, bK)
	a = m.M
	T = bL + o<<5
	goto f
k:
	aA = as + -1
	if aA != 0 {
		goto aq
	}
	Fn2571(m)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	Fn2573(m, 532027, 391, 397569)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	W = 0
	Fn2574(m, 3, 121, W, W)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	b = W
	goto b
al:
	V = 7
	goto am
aq:
	bY = Fn1436(m, l0, l0, s)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if bY != 0 {
		as = aA
		goto z
	}
	b = 0
	goto b
h:
	goto o
n:
	b3 = *I(p.Add(a, v(u(l7))+24))
	aC = b3 + -1
	*I(p.Add(a, v(u(l7))+24)) = aC
	b4 = *I(p.Add(a, v(u(l7))+20))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(b4+aC<<2)), 0, 4)))
	aD = *I(p.Add(a, v(u(l7))+32))
	if u(aD) <= u(X) {
		goto l
	}
	aE = *I(p.Add(a, v(u(l7))+12))
	aF = X - aD
	*I(p.Add(a, v(u(l7))+12)) = aE + aF
	Y = aF
	Z = (aE + -1) & 15
ar:
	if Y == 0 {
		goto l
	}
	if Z != 0 {
		goto as
	}
	b5 = *I(p.Add(a, v(u(l7))+4))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(b5)), 320, 4)))
	*I(p.Add(a, v(u(l7))+4)) = b6
	aG = 15
at:
	Y = Y + 1
	Z = aG
	goto ar
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(l7)), 40, 4))) = 0
	*I(p.Add(a, v(u(l7))+32)) = X
	goto h
as:
	aG = Z + -1
	goto at
}
func Fn6041(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, Z, c, aa, ab, x, ac, ad, f, y, ae, af, ag, O, ah, ai i
	var aj, ak, al, am, an, g, z, h, ao, ap, P, aq, ar, as, at, au i
	var av, aw, ax, Q, R, A, e, ay, az, aA, aB, aC, aD, aE, aF, k i
	var C, l, aG, aH, S, n, D, o, aI, aJ, T, U, E, q, aK, r i
	var F, s, aL, aM, V, aN, aO, aP, aQ, W, aR, aS, aT, aU, aV, aW i
	var G, H, K, L, aX, aY, X, Y, N, aZ, a0, a1, a2, a3, d, t i
	var a4, a5 j
	_, _, _, _, _, _, _ = am, as, aw, aA, aE, aP, aT
	w = 0
	Z = m.G0
	c = Z - 48
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = w
	if u(l5) <= u(l3) {
		goto g
	}
	Fn2571(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn2573(m, 524716, 138, 232526)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	x = 0
	Fn2574(m, 57, 106, x, x)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	t = x
c:
	m.G0 = c + 48
	return t
g:
	if l5&-1073741817 != 0 {
		t = w
		goto c
	}
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 1))))
	if ad&2 == 0 {
		goto h
	}
	f = l5 + 16
	if l1 == 0 {
		goto d
	}
	y = l1 + 8
	if l5 == 0 {
		goto i
	}
	base.MemoryCopy(m, y, l4, l5)
i:
	ae = Fn4739(m, l4, l5, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto j
	}
	d = 0
b:
	if d < 1 {
		t = w
		goto c
	}
	*I(p.Add(a, u(l2))) = d
	t = 1
	goto c
a:
	return 0
h:
	if u(l5) < 24 {
		d = -1
		goto b
	}
	if l1 != 0 {
		goto k
	}
	d = l5 + -16
	goto b
d:
	d = f
	goto b
j:
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+l5)), 8, 8))) = a4
	Fn3737(m, c, 20)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	O = 0
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	ai = Fn4483(m, ah, l0+32, 8, O)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai < 1 {
		d = O
		goto b
	}
	a5 = *J(p.Add(a, v(u(l0))+32))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = a5
	ak = *I(p.Add(a, v(u(l0))+112))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4)))
	am = m.T0[al].(func(*base.Module, i, i, i, i) i)(m, l0, y, y, l5+8)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	g = l1
	z = i(u(f) >> 1)
	h = f + l1 + -1
l:
	if z != 0 {
		ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
		ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
		*B(p.Add(a, u(h))) = b(ap)
		*B(p.Add(a, u(g))) = b(ao)
		P = -1
		g = g + 1
		z = z + P
		h = h + P
		goto l
	}
	*J(p.Add(a, v(u(l0))+32)) = 369832251558649162
	aq = *I(p.Add(a, v(u(l0))+112))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4)))
	as = m.T0[ar].(func(*base.Module, i, i, i, i) i)(m, l0, l1, l1, f)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto d
k:
	*J(p.Add(a, v(u(l0))+32)) = 369832251558649162
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 4, 4)))
	aw = m.T0[av].(func(*base.Module, i, i, i, i) i)(m, l0, c+40, l4, 8)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Q = l0 + 32
	if l1 != l4 {
		A = l4
		goto m
	}
	R = l5 + -8
	if R == 0 {
		goto n
	}
	base.MemoryCopy(m, l1, l1+8, R)
n:
	A = l4 + -8
m:
	e = l5 + -16
	ay = *I(p.Add(a, v(u(l0))+112))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 4, 4)))
	aA = m.T0[az].(func(*base.Module, i, i, i, i) i)(m, l0, l1, A+8, e)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *I(p.Add(a, v(u(l0))+112))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 4, 4)))
	aE = m.T0[aD].(func(*base.Module, i, i, i, i) i)(m, l0, c+32, A+l5+-8, 8)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	k = c + 40
	C = 4
	l = c + 47
o:
	if C != 0 {
		aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
		aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
		*B(p.Add(a, u(l))) = b(aH)
		*B(p.Add(a, u(k))) = b(aG)
		S = -1
		k = k + 1
		C = C + S
		l = l + S
		goto o
	}
	n = l1
	D = i(u(e) >> 1)
	o = e + l1 + -1
p:
	if D != 0 {
		aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
		aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
		*B(p.Add(a, u(o))) = b(aJ)
		*B(p.Add(a, u(n))) = b(aI)
		T = -1
		n = n + 1
		D = D + T
		o = o + T
		goto p
	}
	U = c + 32
	if U == 0 {
		goto q
	}
	E = U
	q = 8
r:
	if q == 0 {
		goto e
	}
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+31+q)), 0, 1))) = b(aK)
	E = E + 1
	q = q + -1
	goto r
s:
	aN = *I(p.Add(a, v(u(l0))+112))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 4, 4)))
	aP = m.T0[aO].(func(*base.Module, i, i, i, i) i)(m, l0, l1, l1, e)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	W = c + 40
	aR = *I(p.Add(a, v(u(l0))+112))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 4, 4)))
	aT = m.T0[aS].(func(*base.Module, i, i, i, i) i)(m, l0, W, W, 8)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = Fn4739(m, l1, e, c)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		N = -1
		goto f
	}
	G = c
	H = c + 40
	K = 8
	L = 0
t:
	if K == 0 {
		goto u
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	X = 1
	G = G + X
	H = H + X
	K = K + -1
	L = aX ^ aY | L
	goto t
e:
	goto s
q:
	r = Q
	F = 4
	s = l0 + 39
v:
	if F == 0 {
		goto e
	}
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	*B(p.Add(a, u(s))) = b(aM)
	*B(p.Add(a, u(r))) = b(aL)
	V = -1
	r = r + 1
	F = F + V
	s = s + V
	goto v
f:
	Fn3737(m, c+40, 8)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn3737(m, c, 20)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn3737(m, c+32, 8)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn3737(m, Q, 16)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if N != -1 {
		d = N
		goto b
	}
	Fn3737(m, l1, e)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	d = -1
	goto b
u:
	if L&255 != 0 {
		goto w
	}
	Y = e
x:
	N = Y
	goto f
w:
	Y = -1
	goto x
}
func Fn9853(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ar, A, k, e, as, N, s, at, O, au, C, av, P, aw, Q, ax i
	var t, ay, R, az, c, aA, S, w, aB, T, aC, D, aD, U, aE, V i
	var aF, E, W, X, Y, aG, aH, f, aI, Z, x, aJ, aa, aK, F, aL i
	var ab, aM, ac, aN, G, aO, ad, aP, aQ, d, aR, ae, y, aS, af, aT i
	var K, aU, ag, aV, ah, aW, L, aX, aY, ai, aZ, l, z, a0, a1, a2 i
	var a3, a4, a5, g i
	var n, aj, ak, o, al, am, q, an, ao, r, ap, aq j
	ar = m.G1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(ar+384)), 0, 4)))
	k = 1
	switch l1 + -5 {
	case 0:
		goto d
	default:
		g = k
	case 5:
		goto e
	case 6:
		goto f
	case 7:
		goto g
	}
a:
	return g
c:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 44, 4)))
	a1 = m.T0[a0].(func(*base.Module, i, i, i) i)(m, l, A, l0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	if a1 != 0 {
		g = k
		goto a
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 5884, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 16, 4)))
	if a4 == 3 {
		goto h
	}
	Fn24138(m, A, l0, l)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
h:
	*I(p.Add(a, u(l0))) = l
	g = 0
	goto a
d:
	d = Fn9798(m, 160)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	if d == 0 {
		g = k
		goto a
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	y = 0
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 8))) = r
	aS = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(d+aS)), 0, 8))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4))) = 4
	af = 15060140
	*I(p.Add(a, v(u(d))+44)) = af
	*B(p.Add(a, v(u(d))+40)) = b(y)
	*I(p.Add(a, v(u(d))+36)) = y
	*I(p.Add(a, v(u(d))+32)) = af
	*I(p.Add(a, v(u(d))+28)) = y
	*J(p.Add(a, v(u(d))+20)) = r
	*I(p.Add(a, u(d))) = 9948048
	aT = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 98, 1))) = b(aT)
	*H(p.Add(a, v(u(d))+96)) = h(y)
	*J(p.Add(a, v(u(d))+88)) = 4294967295
	*J(p.Add(a, v(u(d))+80)) = r
	K = 1
	*B(p.Add(a, v(u(d))+76)) = b(K)
	*J(p.Add(a, v(u(d))+68)) = r
	*B(p.Add(a, v(u(d))+64)) = b(K)
	*J(p.Add(a, v(u(d))+56)) = r
	aU = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if aU&4096 != 0 {
		goto i
	}
	ag = 3
j:
	*I(p.Add(a, v(u(d))+52)) = ag
	ap = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+104)), 0, 8))) = ap
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 99, 8))) = ap
	aV = m.G1
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(aV+384)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	*I(p.Add(a, v(u(d))+20)) = aW
	*I(p.Add(a, v(u(ah))+8)) = d
	aq = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 8))) = aq
	*J(p.Add(a, base.MemoryEA(m, v(u(d+152)), 0, 8))) = aq
	L = 1
	*I(p.Add(a, v(u(d))+136)) = L
	*B(p.Add(a, v(u(d))+132)) = b(L)
	*I(p.Add(a, v(u(d))+128)) = L
	*I(p.Add(a, v(u(d))+112)) = 0
	*I(p.Add(a, v(u(d))+120)) = ae
	aX = 31
	*B(p.Add(a, v(u(d))+104)) = b(aX)
	aY = 5
	*B(p.Add(a, v(u(d))+98)) = b(aY)
	ai = 9913568
	*I(p.Add(a, u(d))) = ai
	*I(p.Add(a, v(u(d))+80)) = 23
	*J(p.Add(a, v(u(d))+48)) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	*I(p.Add(a, v(u(d))+116)) = d + 120
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 111, 1))))
	*B(p.Add(a, v(u(d))+111)) = b(aZ)
	l = d
	z = ai
	goto c
f:
	f = Fn9798(m, 168)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	if f == 0 {
		g = k
		goto a
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	x = 0
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 8))) = q
	aJ = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(f+aJ)), 0, 8))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 4))) = 4
	aa = 15060140
	*I(p.Add(a, v(u(f))+44)) = aa
	*B(p.Add(a, v(u(f))+40)) = b(x)
	*I(p.Add(a, v(u(f))+36)) = x
	*I(p.Add(a, v(u(f))+32)) = aa
	*I(p.Add(a, v(u(f))+28)) = x
	*J(p.Add(a, v(u(f))+20)) = q
	*I(p.Add(a, u(f))) = 9948048
	aK = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 98, 1))) = b(aK)
	*H(p.Add(a, v(u(f))+96)) = h(x)
	*J(p.Add(a, v(u(f))+88)) = 4294967295
	*J(p.Add(a, v(u(f))+80)) = q
	F = 1
	*B(p.Add(a, v(u(f))+76)) = b(F)
	*J(p.Add(a, v(u(f))+68)) = q
	*B(p.Add(a, v(u(f))+64)) = b(F)
	*J(p.Add(a, v(u(f))+56)) = q
	aL = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if aL&4096 != 0 {
		goto k
	}
	ab = 3
l:
	*I(p.Add(a, v(u(f))+52)) = ab
	an = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f+104)), 0, 8))) = an
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 99, 8))) = an
	aM = m.G1
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(aM+384)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	*I(p.Add(a, v(u(f))+20)) = aN
	*I(p.Add(a, v(u(ac))+8)) = f
	ao = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 144, 8))) = ao
	*J(p.Add(a, base.MemoryEA(m, v(u(f+152)), 0, 8))) = ao
	G = 1
	*I(p.Add(a, v(u(f))+136)) = G
	*B(p.Add(a, v(u(f))+132)) = b(G)
	*I(p.Add(a, v(u(f))+128)) = G
	*I(p.Add(a, v(u(f))+112)) = 0
	*I(p.Add(a, v(u(f))+120)) = Z
	aO = 11
	*B(p.Add(a, v(u(f))+98)) = b(aO)
	ad = 9822124
	*I(p.Add(a, u(f))) = ad
	aP = 257
	*H(p.Add(a, base.MemoryEA(m, v(u(f)), 160, 2))) = h(aP)
	*I(p.Add(a, v(u(f))+116)) = f + 120
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 111, 1))))
	*B(p.Add(a, v(u(f))+111)) = b(aQ)
	l = f
	z = ad
	goto c
e:
	c = Fn9798(m, 168)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if c == 0 {
		g = k
		goto a
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	w = 0
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = o
	aB = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aB)), 0, 8))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	T = 15060140
	*I(p.Add(a, v(u(c))+44)) = T
	*B(p.Add(a, v(u(c))+40)) = b(w)
	*I(p.Add(a, v(u(c))+36)) = w
	*I(p.Add(a, v(u(c))+32)) = T
	*I(p.Add(a, v(u(c))+28)) = w
	*J(p.Add(a, v(u(c))+20)) = o
	*I(p.Add(a, u(c))) = 9948048
	aC = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(aC)
	*H(p.Add(a, v(u(c))+96)) = h(w)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = o
	D = 1
	*B(p.Add(a, v(u(c))+76)) = b(D)
	*J(p.Add(a, v(u(c))+68)) = o
	*B(p.Add(a, v(u(c))+64)) = b(D)
	*J(p.Add(a, v(u(c))+56)) = o
	aD = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if aD&4096 != 0 {
		goto m
	}
	U = 3
n:
	*I(p.Add(a, v(u(c))+52)) = U
	al = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = al
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = al
	aE = m.G1
	V = *I(p.Add(a, base.MemoryEA(m, v(u(aE+384)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4)))
	*I(p.Add(a, v(u(c))+20)) = aF
	*I(p.Add(a, v(u(V))+8)) = c
	am = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = am
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = am
	E = 1
	*I(p.Add(a, v(u(c))+136)) = E
	*B(p.Add(a, v(u(c))+132)) = b(E)
	*I(p.Add(a, v(u(c))+128)) = E
	W = 0
	*I(p.Add(a, v(u(c))+112)) = W
	*I(p.Add(a, v(u(c))+120)) = S
	X = 10
	*B(p.Add(a, v(u(c))+98)) = b(X)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+80)) = X
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(W)
	Y = 9821384
	*I(p.Add(a, u(c))) = Y
	aG = 256
	*H(p.Add(a, v(u(c))+104)) = h(aG)
	*I(p.Add(a, v(u(c))+116)) = c + 120
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 111, 1))))
	*B(p.Add(a, v(u(c))+111)) = b(aH)
	l = c
	z = Y
	goto c
g:
	e = Fn9798(m, 168)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	if e == 0 {
		g = k
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	s = 0
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 8))) = n
	at = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(e+at)), 0, 8))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 4))) = 4
	O = 15060140
	*I(p.Add(a, v(u(e))+44)) = O
	*B(p.Add(a, v(u(e))+40)) = b(s)
	*I(p.Add(a, v(u(e))+36)) = s
	*I(p.Add(a, v(u(e))+32)) = O
	*I(p.Add(a, v(u(e))+28)) = s
	*J(p.Add(a, v(u(e))+20)) = n
	*I(p.Add(a, u(e))) = 9948048
	au = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 98, 1))) = b(au)
	*H(p.Add(a, v(u(e))+96)) = h(s)
	*J(p.Add(a, v(u(e))+88)) = 4294967295
	*J(p.Add(a, v(u(e))+80)) = n
	C = 1
	*B(p.Add(a, v(u(e))+76)) = b(C)
	*J(p.Add(a, v(u(e))+68)) = n
	*B(p.Add(a, v(u(e))+64)) = b(C)
	*J(p.Add(a, v(u(e))+56)) = n
	av = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if av&4096 != 0 {
		goto o
	}
	P = 3
p:
	*I(p.Add(a, v(u(e))+52)) = P
	aj = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e+104)), 0, 8))) = aj
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 99, 8))) = aj
	aw = m.G1
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(aw+384)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	*I(p.Add(a, v(u(e))+20)) = ax
	*I(p.Add(a, v(u(Q))+8)) = e
	ak = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 144, 8))) = ak
	*J(p.Add(a, base.MemoryEA(m, v(u(e+152)), 0, 8))) = ak
	t = 1
	*I(p.Add(a, v(u(e))+136)) = t
	*B(p.Add(a, v(u(e))+132)) = b(t)
	*I(p.Add(a, v(u(e))+128)) = t
	*I(p.Add(a, v(u(e))+112)) = 0
	*I(p.Add(a, v(u(e))+120)) = N
	ay = 12
	*B(p.Add(a, v(u(e))+98)) = b(ay)
	R = 9820644
	*I(p.Add(a, u(e))) = R
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 160, 2))) = h(t)
	*I(p.Add(a, v(u(e))+116)) = e + 120
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 111, 1))))
	*B(p.Add(a, v(u(e))+111)) = b(az)
	l = e
	z = R
	goto c
b:
	return 0
o:
	P = C
	goto p
m:
	U = D
	goto n
k:
	ab = F
	goto l
i:
	ag = K
	goto j
}
func Fn12008(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, c, C, Y, Z, n, aa, ab, ac, g, ad, o, h, ae, af, ag i
	var q, k, d, r, D, E, ah, ai, aj, ak, F, al, am, an, ao, l i
	var ap, aq, ar, as, at, au, av, aw, ax, ay, s, az, aA, aB, G, aC i
	var H, aD, aE, K, L, N, aF, aG, O, t, P, w, aH, aI, Q, x i
	var R, S, aJ, T, aK, U, aL, aM, aN, e, y, V, z, A, aO, aP i
	var aQ, aR, aS, aT, aU, aV, aW, W, f i
	var aX j
	X = m.G0
	c = X - 32
	m.G0 = c
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 532, 4)))
	n = m.T0[Z].(func(*base.Module, i) i)(m, C)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if 1 < u(n) {
		goto e
	}
	if l1 == 0 {
		goto f
	}
	x = l2
	R = l1
g:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 98, 1))))
	if aJ != 243 {
		e = S
		goto h
	}
	T = R + -1
	if T != 0 {
		x = x + 4
		R = T
		goto g
	}
f:
	aK = *I(p.Add(a, u(l2)))
	U = 0
	aL = Fn9863(m, aK, l0, l3, U, U)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != 0 {
		goto c
	}
	aN = *I(p.Add(a, u(l2)))
	e = aN
h:
	y = 0
	if l1 == y {
		f = y
		goto b
	}
	V = l1
	z = l2
i:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 98, 1))))
	if aO != 243 {
		goto j
	}
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(e+44)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 8))) = aX
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(e+52)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4))) = aP
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 98, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = aQ
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 107, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aR)
	aS = *I(p.Add(a, v(u(e))+80))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = aS
	aT = *I(p.Add(a, u(A)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 56, 4)))
	aV = m.T0[aU].(func(*base.Module, i, i, i) i)(m, A, l0, c+8)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV != 0 {
		goto c
	}
j:
	W = V + -1
	if W != 0 {
		V = W
		z = z + 4
		goto i
	}
	f = y
b:
	m.G0 = c + 32
	return f
c:
	f = 1
	goto b
e:
	ab = m.G1
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab+380)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	o = *I(p.Add(a, v(u(g))+4))
	if 1073741823 < u(l1) {
		goto k
	}
	h = (l1<<2 + 7) & -8
l:
	if u(ad-o) < u(h) {
		goto m
	}
	*I(p.Add(a, v(u(g))+4)) = o + h
	q = o
n:
	k = 0
o:
	if l1 == 0 {
		goto d
	}
	d = l2
	r = q
	D = l1
p:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 532, 4)))
	aj = m.T0[ai].(func(*base.Module, i) i)(m, E)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == n {
		goto q
	}
	f = 0
	goto b
a:
	return 0
m:
	ae = Fn52150(m, g, h)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto r
	}
	q = ae
	goto n
k:
	h = 0
	goto l
r:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	t = 0
	if l1 == t {
		f = t
		goto b
	}
	P = l1
	w = l2
t:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	aI = 6
	*B(p.Add(a, base.MemoryEA(m, v(u(aH)), 98, 1))) = b(aI)
	Q = P + -1
	if Q != 0 {
		P = Q
		w = w + 4
		goto t
	}
	f = t
	goto b
d:
	aF = Fn12008(m, l0, l1, q, l3)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		goto c
	}
	O = k + 1
	if O != n {
		k = O
		goto o
	}
	goto s
q:
	F = *I(p.Add(a, u(d)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 116, 4)))
	an = m.T0[am].(func(*base.Module, i) i)(m, F)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	l = *I(p.Add(a, u(d)))
	if an != 16 {
		goto u
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 536, 4)))
	ar = m.T0[aq].(func(*base.Module, i, i) i)(m, l, k)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	K = ar
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = K
w:
	L = 4
	N = D + -1
	if N != 0 {
		d = d + L
		r = r + L
		D = N
		goto p
	}
	goto d
u:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 116, 4)))
	av = m.T0[au].(func(*base.Module, i) i)(m, l)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 15 {
		goto w
	}
	ax = *I(p.Add(a, u(d)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 120, 4)))
	s = Fn27391(m, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 20, 4)))
	G = 2
	aC = *I(p.Add(a, v(u(s))+4))
	H = aC + k
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aA+aB<<(uint(G)%32)+i(u(H)>>6)&67108860)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD+H&255<<(uint(G)%32))), 0, 4)))
	K = aE
	goto v
}
func Fn12389(m *base.Module, l0 int32) int64 {
	a := m.M
	var z, c, A, n, o, C, q, D, E, f, F, r, G, s, K, L i
	var g, N, O, P, Q, R, S, d, k, T, U, V, W, X, Y, t i
	var Z, aa, ab, w, ac, ad, x, ae, af, y, ag i
	var ah, ai, e, aj, ak, al, l j
	_, _ = P, R
	z = m.G0
	c = z - 208
	m.G0 = c
	A = m.G1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(A+384)), 0, 4)))
	o = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 204, 1))) = b(o)
	*I(p.Add(a, v(u(c))+200)) = o
	*I(p.Add(a, v(u(c))+196)) = 15060140
	*J(p.Add(a, v(u(c))+188)) = 0
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 144, 4)))
	f = m.T0[E].(func(*base.Module, i, i) i)(m, q, c+188)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	r = 0
	*B(p.Add(a, v(u(c))+184)) = b(r)
	*I(p.Add(a, v(u(c))+180)) = r
	*I(p.Add(a, v(u(c))+176)) = 15060140
	*J(p.Add(a, v(u(c))+168)) = 0
	G = *I(p.Add(a, v(u(l0))+116))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 144, 4)))
	g = m.T0[L].(func(*base.Module, i, i) i)(m, s, c+168)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if f == 0 {
		goto e
	}
	if g != 0 {
		goto f
	}
e:
	O = 1
	*B(p.Add(a, v(u(l0))+106)) = b(O)
	l = 0
c:
	ad = i(*B(p.Add(a, v(u(c))+184)))
	if ad != 1 {
		goto g
	}
	x = 0
	*I(p.Add(a, v(u(c))+180)) = x
	*B(p.Add(a, v(u(c))+184)) = b(x)
	ae = *I(p.Add(a, v(u(c))+168))
	Fn9058(m, ae)
	a = m.M
g:
	af = i(*B(p.Add(a, v(u(c))+204)))
	if af != 1 {
		goto h
	}
	y = 0
	*I(p.Add(a, v(u(c))+200)) = y
	*B(p.Add(a, v(u(c))+204)) = b(y)
	ag = *I(p.Add(a, v(u(c))+188))
	Fn9058(m, ag)
	a = m.M
h:
	m.G0 = c + 208
	return l
d:
	l = base.I64_extend_i32_u(V)
	goto c
b:
	aa = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 204, 1))))
	if ab != 1 {
		goto i
	}
	w = 0
	*I(p.Add(a, v(u(c))+200)) = w
	*B(p.Add(a, v(u(c))+204)) = b(w)
	ac = *I(p.Add(a, v(u(c))+188))
	Fn9058(m, ac)
	a = m.M
i:
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
	return 0
a:
	X = i(m.ExcTag)
	ak = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 1))))
	if Y != 1 {
		goto j
	}
	t = 0
	*I(p.Add(a, v(u(c))+180)) = t
	*B(p.Add(a, v(u(c))+184)) = b(t)
	Z = *I(p.Add(a, v(u(c))+168))
	Fn9058(m, Z)
	a = m.M
	*J(p.Add(a, v(u(c))+168)) = 0
j:
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(ak)
		m.ExcPending = 1
	}
	goto b
f:
	P = Fn11009(m, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn11009(m, f)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, v(u(c))+160)) = ah
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, v(u(c))+152)) = ai
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = e
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+31)), 0, 4))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = e
	*H(p.Add(a, v(u(c))+36)) = h(d)
	*J(p.Add(a, v(u(c))+8)) = e
	*I(p.Add(a, v(u(c))+76)) = d
	k = 1
	*B(p.Add(a, v(u(c))+48)) = b(k)
	*B(p.Add(a, v(u(c))+38)) = b(k)
	*I(p.Add(a, v(u(c))+68)) = d
	*I(p.Add(a, v(u(c))+60)) = d
	*I(p.Add(a, v(u(c))+52)) = d
	*J(p.Add(a, v(u(c))+40)) = e
	aj = *J(p.Add(a, base.MemoryEA(m, 0, 9912664, 8)))
	*J(p.Add(a, v(u(c))+80)) = aj
	*B(p.Add(a, v(u(c))+72)) = b(d)
	*B(p.Add(a, v(u(c))+64)) = b(d)
	*J(p.Add(a, v(u(c))+88)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+132)), 0, 4))) = d
	*J(p.Add(a, v(u(c))+124)) = e
	*I(p.Add(a, v(u(c))+120)) = k
	*I(p.Add(a, v(u(c))+144)) = d
	*I(p.Add(a, v(u(c))+136)) = 14814388
	*I(p.Add(a, v(u(c))+140)) = c + 136
	*B(p.Add(a, v(u(c))+148)) = b(d)
	T = Fn28190(m, c+8, n, c+160, c+152)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		l = e
		goto c
	}
	V = Fn16129(m, n, c+8)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn13255(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, c, R, o, S, e, T, U, q, r, V, W, X, Y, Z, x i
	var aa, ab, ac, ad, y, ae, af, ag, ah, z, ai, aj, ak, al, am, an i
	var A, ao, ap, g, aq, ar, C, as, d, D, at, s, au, E, av, aw i
	var ax, ay, az, F, aA, aB, G, aC, aD, aE, K, aF, aG, k, aH, aI i
	var aJ, aK, t, L, aL, aM, aN, aO, w, l, N, O, n, aP, P, aQ i
	var f i
	var aR j
	Q = m.G0
	c = Q - 800
	m.G0 = c
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 1))))
	if R != 0 {
		f = l0
		goto a
	}
	o = Fn13253(m, l0, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+188)) = o
	if o == 0 {
		f = l0
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 176, 4)))
	if e == 0 {
		f = l0
		goto a
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 105, 1))))
	if T != 1 {
		goto j
	}
	U = i(*B(p.Add(a, v(u(l0))+105)))
	if U&1 == 0 {
		f = l0
		goto a
	}
j:
	q = *I(p.Add(a, v(u(l0))+88))
	r = *I(p.Add(a, v(u(l0))+156))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 100, 1))))
	if V&64 == 0 {
		k = q
		goto e
	}
	if q != 0 {
		k = q
		goto e
	}
	W = *I(p.Add(a, u(r)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 168, 4)))
	Y = m.T0[X].(func(*base.Module, i) i)(m, r)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if 9 < Y {
		goto k
	}
	x = *I(p.Add(a, v(u(l0))+156))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 168, 4)))
	ac = m.T0[ab].(func(*base.Module, i) i)(m, x)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if ac != 7 {
		goto f
	}
k:
	y = *I(p.Add(a, v(u(l0))+156))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 168, 4)))
	ag = m.T0[af].(func(*base.Module, i) i)(m, y)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if ag == 13 {
		goto f
	}
	z = *I(p.Add(a, v(u(l0))+156))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 168, 4)))
	ak = m.T0[aj].(func(*base.Module, i) i)(m, z)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	if ak != 246 {
		goto l
	}
f:
	am = *I(p.Add(a, v(u(l0))+156))
	an = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(an)
	A = 766
	*I(p.Add(a, v(u(c))+24)) = A
	*I(p.Add(a, v(u(c))+20)) = 15078284
	*I(p.Add(a, v(u(c))+16)) = A
	*I(p.Add(a, v(u(c))+12)) = c + 32
	ao = *I(p.Add(a, u(e)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 144, 4)))
	g = m.T0[ap].(func(*base.Module, i, i) i)(m, e, c+12)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 106, 1))))
	if ar != 1 {
		goto m
	}
	C = Fn9798(m, 120)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto c
	}
	if C == 0 {
		goto g
	}
	d = Fn12990(m, C)
	a = m.M
	D = 6
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 98, 1))) = b(D)
	*I(p.Add(a, u(d))) = 9949400
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 8))) = 0
	*I(p.Add(a, v(u(d))+48)) = D
	*I(p.Add(a, v(u(d))+44)) = 15060140
	at = 257
	*H(p.Add(a, v(u(d))+105)) = h(at)
	*I(p.Add(a, v(u(d))+80)) = 0
	s = 1
	*B(p.Add(a, v(u(d))+103)) = b(s)
	*B(p.Add(a, v(u(d))+64)) = b(s)
	*J(p.Add(a, v(u(d))+56)) = base.I64_extend_i32_u(i(878768)) | 17179869184
	au = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if au&4096 != 0 {
		goto n
	}
	E = 3
o:
	*I(p.Add(a, v(u(d))+52)) = E
	n = d
h:
	aP = i(*B(p.Add(a, v(u(c))+28)))
	if aP != 1 {
		f = n
		goto a
	}
	P = 0
	*I(p.Add(a, v(u(c))+24)) = P
	*B(p.Add(a, v(u(c))+28)) = b(P)
	aQ = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, aQ)
	a = m.M
	f = n
a:
	m.G0 = c + 800
	return f
b:
	return 0
g:
	n = 0
	goto h
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 48, 4))) = 5
	n = G
	goto h
e:
	if k != -1 {
		t = k
		goto q
	}
	aH = *I(p.Add(a, u(l0)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 84, 4)))
	aJ = m.T0[aI].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	t = aJ
q:
	L = *I(p.Add(a, v(u(e))+88))
	if L != -1 {
		w = L
		goto r
	}
	aL = *I(p.Add(a, u(e)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 84, 4)))
	aN = m.T0[aM].(func(*base.Module, i) i)(m, e)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	w = aN
r:
	if t == w {
		goto d
	}
	l = i(*B(p.Add(a, v(u(l0))+98)))
	if 18 < u(l) {
		goto i
	}
	if i(1)<<(uint(l)%32)&414848 == 0 {
		goto i
	}
	N = i(*B(p.Add(a, v(u(e))+98)))
	if 18 < u(N) {
		goto s
	}
	if i(1)<<(uint(N)%32)&414848 != 0 {
		goto d
	}
s:
	if w == 0 {
		goto d
	}
	f = l0
	goto a
l:
	aG = *I(p.Add(a, v(u(l0))+88))
	k = aG
	goto e
c:
	aD = i(m.ExcTag)
	aR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if aE != 1 {
		goto t
	}
	K = 0
	*I(p.Add(a, v(u(c))+24)) = K
	*B(p.Add(a, v(u(c))+28)) = b(K)
	aF = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, aF)
	a = m.M
t:
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(aR)
		m.ExcPending = 1
	}
	goto b
m:
	Fn10624(m, am, g)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto c
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	ay = Fn28306(m, aw, ax)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto c
	}
	F = Fn9798(m, 128)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto c
	}
	if F == 0 {
		goto g
	}
	aB = *I(p.Add(a, v(u(g))+4))
	G = Fn11994(m, F, ay, aB, 15078284, 4, 3)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto c
	}
	goto p
n:
	E = s
	goto o
d:
	f = e
	goto a
i:
	O = i(*B(p.Add(a, v(u(e))+98)))
	if 18 < u(O) {
		f = l0
		goto a
	}
	if i(1)<<(uint(O)%32)&414848 == 0 {
		f = l0
		goto a
	}
	if 14 < u(l) {
		goto u
	}
	if i(1)<<(uint(l)%32)&21632 != 0 {
		goto d
	}
u:
	if t != 0 {
		f = l0
		goto a
	}
	goto d
	goto d
}
func Fn15152(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, b, o, d, c, F, G, w, H, q, K, n, L, N, f, O i
	var P, x, Q, R, T, U, V, g, W, X, Y, Z, aa, ab, ac, ad i
	var ae, af, ag, y, z, ah, ai, r, h, aj, ak, al, am, an, ao, ap i
	var aq, A, ar, as, at, s, au, av, aw, B, ax, ay, az, aA, aB, t i
	var C, aC, aD, aE, aF, aG, D, l, aH, aI, aJ, aK, aL, e i
	var aM, aN, aO, aP, aQ j
	E = m.G0
	b = E - 64
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	d = *I(p.Add(a, v(u(l2))+12))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4260, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	w = c + 100
	H = Fn9478(m, d)
	a = m.M
	q = Fn15651(m, l0, c, F, G, w, d, H, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+v(k[9])))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 840, 4)))
	N = *I(p.Add(a, v(u(n))+836))
	if L == N {
		goto d
	}
	f = Fn9646(m, b+44, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, v(u(n))+824))
	x = Fn15645(m, n, P, f)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto e
	}
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < az {
		goto f
	}
	aA = *I(p.Add(a, u(f)))
	aB = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, aA, aB&2147483647)
	a = m.M
f:
	t = 1
	if x&l1 == l1 {
		e = t
		goto b
	}
	C = x | q
	if C&l1 == l1 {
		e = t
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = o
	aC = *I(p.Add(a, v(u(l0))+v(k[9])))
	aD = Fn9478(m, o)
	a = m.M
	*I(p.Add(a, v(u(b))+28)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = aD
	aE = Fn9478(m, d)
	a = m.M
	*I(p.Add(a, v(u(b))+32)) = aE
	aP = *J(p.Add(a, v(u(b))+36))
	*J(p.Add(a, v(u(b))+16)) = aP
	aQ = *J(p.Add(a, v(u(b))+28))
	*J(p.Add(a, v(u(b))+8)) = aQ
	Fn15654(m, b+44, aC, b+16, b+8)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	D = b + 52
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	if l == 0 {
		goto g
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Fn15122(m, D, aH)
	a = m.M
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	Fn15122(m, D, aI)
	a = m.M
	aJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 27, 1))))
	if -1 < aJ {
		goto h
	}
	aK = *I(p.Add(a, v(u(l))+16))
	aL = *I(p.Add(a, v(u(l))+24))
	Fn9018(m, aK, aL&2147483647)
	a = m.M
h:
	Fn9018(m, l, 32)
	a = m.M
g:
	if (aG|C)&l1 == l1 {
		e = t
		goto b
	}
i:
	e = 0
b:
	m.G0 = b + 64
	return e
a:
	return 0
d:
	g = Fn9646(m, b+44, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 824, 4)))
	Y = Fn15645(m, c, X, g)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto j
	}
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < ae {
		goto k
	}
	af = *I(p.Add(a, u(g)))
	ag = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, af, ag&2147483647)
	a = m.M
k:
	y = 1
	if Y&l1 == l1 {
		e = y
		goto b
	}
	z = *I(p.Add(a, v(u(l0))+1072))
	if z == 0 {
		r = q
		goto c
	}
	ah = Fn9471(m, d, z)
	a = m.M
	if ah != 0 {
		r = q
		goto c
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 828, 4)))
	r = ai
c:
	h = Fn9646(m, b+44, d)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *I(p.Add(a, v(u(c))+824))
	al = Fn15645(m, c, ak, h)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto l
	}
	A = al | r
	ar = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < ar {
		goto m
	}
	as = *I(p.Add(a, u(h)))
	at = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, as, at&2147483647)
	a = m.M
m:
	if A&l1 == l1 {
		e = y
		goto b
	}
	s = 0
	au = *I(p.Add(a, base.MemoryEA(m, 0, 17822424, 4)))
	av = *I(p.Add(a, v(u(c))+20))
	aw = *I(p.Add(a, v(u(c))+40))
	B = Fn15137(m, au, av, aw, d, w, o, s, s)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if B == 0 {
		e = s
		goto b
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 36, 4)))
	if (ay|A)&l1 != l1 {
		goto i
	}
	e = 1
	goto b
e:
	R = i(m.ExcTag)
	aM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < T {
		goto n
	}
	U = *I(p.Add(a, u(f)))
	V = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, U, V&2147483647)
	a = m.M
n:
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(aM)
		m.ExcPending = 1
	}
	goto a
j:
	aa = i(m.ExcTag)
	aN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < ab {
		goto o
	}
	ac = *I(p.Add(a, u(g)))
	ad = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, ac, ad&2147483647)
	a = m.M
o:
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(aN)
		m.ExcPending = 1
	}
	goto a
l:
	an = i(m.ExcTag)
	aO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ao = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < ao {
		goto p
	}
	ap = *I(p.Add(a, u(h)))
	aq = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, ap, aq&2147483647)
	a = m.M
p:
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(aO)
		m.ExcPending = 1
	}
	goto a
}
func Fn15243(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, ad, c, ae, w, af, ag, H, ah, ai, aj, ak, J, K, L, f i
	var d, e, N, x, O, y, al, am, P, an, ao, ap, aq, z, ar, Q i
	var as, A, at, n, o, C, R, T, U, V, au, W, X, D, g, q i
	var h, l, av, aw, ax, ay, r, az, Y, aA, Z, E, aB, s, aC, t i
	var aD, aa, aE, ab, aF, aG, ac, aH, aI, aJ, aK, aL, F, aM, aN, aO i
	var aP i
	var aQ j
	_, _ = az, aD
	G = 0
	ad = m.G0
	c = ad - 400
	m.G0 = c
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	w = 1
	af = Fn15060(m, l0, w, 9968156, G, G, w, w)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4260, 4)))
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 564, 1))))
	ai = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(ai)
	*I(p.Add(a, v(u(c))+24)) = 1
	*I(p.Add(a, v(u(c))+20)) = l0
	aj = Fn15792(m, c+20, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	if aj == 0 {
		goto f
	}
	J = 0
	K = *I(p.Add(a, base.MemoryEA(m, 0, 17822424, 4)))
	if K == J {
		F = J
		goto d
	}
	if ah != 0 {
		goto i
	}
	L = 1499037
j:
	f = K + 12
a:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if d == 0 {
		F = 0
		goto d
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if N != 0 {
		goto k
	}
	x = 9359917
l:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	if O != 0 {
		goto m
	}
	y = 9359917
n:
	if af == 0 {
		goto o
	}
	al = *I(p.Add(a, v(u(l0))+v(k[9])))
	am = Fn9471(m, al+100, y)
	a = m.M
	if am != 0 {
		f = d
		goto a
	}
	P = *I(p.Add(a, k[10]))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 112, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 32, 4)))
	ap = m.T0[ao].(func(*base.Module, i, i, i) i)(m, P, L, x)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	if ap != 0 {
		f = d
		goto a
	}
o:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 4)))
	if z == 0 {
		f = d
		goto a
	}
	ar = *I(p.Add(a, v(u(e))+36))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = 0
	Q = 1498852
	*I(p.Add(a, v(u(c))+12)) = Q
	*I(p.Add(a, v(u(c))+8)) = x
	*I(p.Add(a, v(u(c))+4)) = 1493821
	*I(p.Add(a, u(c))) = y
	as = m.G0
	A = as - 16
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4))) = c
	at = *I(p.Add(a, v(u(A))+12))
	n = c + 32
	o = Q
	C = at
g:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(R)
	if R == 0 {
		goto p
	}
	T = 1
	n = n + T
	o = o + T
	goto g
b:
	return 0
d:
	aM = i(*B(p.Add(a, v(u(c))+28)))
	if aM != 1 {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 396, 4))) = 9969724
	aN = *I(p.Add(a, v(u(c))+20))
	Fn15035(m, aN+776, c+396)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto r
	}
q:
	m.G0 = c + 400
	return F
f:
	F = 1
	goto d
c:
	aH = i(m.ExcTag)
	aQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if aI != 1 {
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 396, 4))) = 9969724
	aJ = *I(p.Add(a, v(u(c))+20))
	Fn15035(m, aJ+776, c+396)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto t
	}
s:
	{
		m.ExcTag = u(aH)
		m.ExcVals[0] = v(aQ)
		m.ExcPending = 1
	}
	goto b
i:
	L = H + 564
	goto j
k:
	x = N
	goto l
m:
	y = O
	goto n
u:
	if ar&1024 != 0 {
		goto v
	}
	W = 838778
w:
	X = z & -1025
	if X == 0 {
		f = d
		goto a
	}
	D = 0
	g = 1
x:
	if 140524607 < u(g) {
		f = d
		goto a
	}
	if g&X == 0 {
		goto h
	}
	q = e + 72
e:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if h == 0 {
		goto h
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if g&z == 0 {
		q = h
		goto e
	}
	if av&g == 0 {
		q = h
		goto e
	}
	aw = *I(p.Add(a, v(u(e))+24))
	ax = *I(p.Add(a, v(u(e))+32))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 15, 1))))
	az = base.B2i32(r < 0)
	if r < 0 {
		goto y
	}
	Y = l + 4
z:
	aA = *I(p.Add(a, v(u(l))+8))
	if r < 0 {
		goto A
	}
	Z = r
B:
	E = 0
	aB = *I(p.Add(a, base.MemoryEA(m, 0, 17823956, 4)))
	s = aB + D*12
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	aD = base.B2i32(t < E)
	if t < E {
		goto C
	}
	aa = s
D:
	aE = *I(p.Add(a, v(u(s))+4))
	if t < E {
		goto E
	}
	ab = t
F:
	aF = Fn15240(m, l0, ae, c+32, aw, ax, Y, Z, aa, ab, W)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto c
	}
	if aF == 0 {
		q = h
		goto e
	}
	goto f
G:
	au = 0
	*B(p.Add(a, u(n))) = b(au)
	goto u
p:
	U = C + 4
	*I(p.Add(a, v(u(A))+12)) = U
	V = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if V != 0 {
		o = V
		C = U
		goto g
	}
	goto G
v:
	W = 801962
	goto w
h:
	ac = 1
	D = D + ac
	g = g << (uint(ac) % 32)
	goto x
y:
	Y = ay
	goto z
A:
	Z = aA
	goto B
C:
	aa = aC
	goto D
E:
	ab = aE
	goto F
t:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn16159(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var W, b, h, X, d, t, Y, w, x, y, Z, z, aa, A, B, ab i
	var ac, ad, ae, af, ag, k, C, c, ah, e, ai, aj, D, l, ak, E i
	var F, G, H, n, al, K, am, L, N, O, P, an, ao, f, ap, q i
	var aq, Q, o, g, ar, as, at, au, av, aw, ax, ay, r, R, az, aA i
	var aB, aC, s, S, aD, aE, aF, aG, T, aH, U, aI, aJ, aK, aL, aM i
	var V, aN, aO j
	_, _, _, _, _ = aj, ap, aw, aB, aF
	W = m.G0
	b = W - 80
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = 0
	h = b + 16
	V = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = V
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = V
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = X
c:
	if d == 0 {
		goto g
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 28, 4)))
	if x != 0 {
		goto h
	}
	y = 9359917
i:
	Z = Fn9471(m, Y, y)
	a = m.M
	if Z != 0 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	A = *I(p.Add(a, v(u(w))+4))
	if A != 0 {
		goto j
	}
	B = 9359917
k:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 112, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 32, 4)))
	ad = m.T0[ac].(func(*base.Module, i, i, i) i)(m, z, aa, B)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto d
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4))) = 1
	ag = *I(p.Add(a, v(u(d))+20))
	k = 0
	*I(p.Add(a, v(u(d))+20)) = k
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	c = *I(p.Add(a, v(u(b))+12))
	ah = base.B2i32(c < k)
	if c < k {
		goto l
	}
	e = c
m:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	aj = base.B2i32(-1 < c)
	if -1 < c {
		goto n
	}
	D = ai
o:
	if e != D {
		goto e
	}
	if e < 1 {
		goto e
	}
	l = Fn52206(m, e<<3, 16)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if l == 0 {
		T = c
		goto f
	}
	E = 0
	F = *I(p.Add(a, v(u(b))+16))
	if c < E {
		goto p
	}
	G = h
q:
	H = e
	n = E
r:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(G+n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l+n)), 0, 4))) = al
	K = H + -1
	if K != 0 {
		H = K
		n = n + 4
		goto r
	}
	if -1 < c {
		goto s
	}
	Fn9058(m, F)
	a = m.M
s:
	*I(p.Add(a, v(u(b))+24)) = e << 1
	*I(p.Add(a, v(u(b))+12)) = -1
	*I(p.Add(a, v(u(b))+16)) = l
	O = l + e<<2
	P = e
t:
	*I(p.Add(a, v(u(b))+20)) = P + 1
	U = O
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4))) = ag
	aI = Fn16162(m, l0, d)
	a = m.M
	aJ = m.ExcPending
	if aJ == 0 {
		d = aI
		goto c
	}
a:
	aK = i(m.ExcTag)
	aO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if -1 < aL {
		goto v
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	Fn9058(m, aM)
	a = m.M
v:
	{
		m.ExcTag = u(aK)
		m.ExcVals[0] = v(aO)
		m.ExcPending = 1
	}
b:
	return 0
f:
	if -1 < T {
		goto w
	}
	aH = *I(p.Add(a, v(u(b))+16))
	Fn9058(m, aH)
	a = m.M
w:
	m.G0 = b + 80
	return base.B2i32(d != 0)
x:
	*I(p.Add(a, v(u(b))+12)) = c + 1
	U = N
	goto u
g:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	f = *I(p.Add(a, v(u(b))+12))
	ap = base.B2i32(f < 0)
	if f < 0 {
		goto y
	}
	q = h
z:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if f < 0 {
		goto A
	}
	Q = f
B:
	o = q
C:
	if o == q+Q<<2 {
		T = f
		goto f
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
	at = *I(p.Add(a, u(l2)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	Fn15773(m, g, ar, as, at, au, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+4)) = g
	aw = Fn15165(m, l0, g+44, b+4)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto D
	}
	s = *I(p.Add(a, v(u(b))+4))
	S = 0
	*I(p.Add(a, v(u(b))+4)) = S
	if s == S {
		goto E
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	aF = m.T0[aE].(func(*base.Module, i) i)(m, s)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
E:
	o = o + 4
	goto C
d:
	an = *I(p.Add(a, u(d)))
	d = an
	goto c
h:
	y = x
	goto i
j:
	B = A
	goto k
e:
	am = *I(p.Add(a, v(u(b))+16))
	if c < k {
		goto F
	}
	L = h
G:
	N = L + e<<2
	if ah == 0 {
		goto x
	}
	O = N
	P = C
	goto t
l:
	e = C
	goto m
n:
	D = 16
	goto o
p:
	G = F
	goto q
F:
	L = am
	goto G
y:
	q = ao
	goto z
A:
	Q = aq
	goto B
D:
	ay = i(m.ExcTag)
	aN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	R = 0
	*I(p.Add(a, v(u(b))+4)) = R
	if r == R {
		goto H
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	aB = m.T0[aA].(func(*base.Module, i) i)(m, r)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
H:
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(aN)
		m.ExcPending = 1
	}
	goto a
	goto b
}
func Fn16446(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ak, al, am, an, w, ao, ap, aq, ar, e, o, f, x, q, y, as i
	var at, au, av, z, aw, ax, ay, az, aA, A, aB, aC, aD, aE, C, aF i
	var aG, aH, aI, D, aJ, aK, aL, b, c, g, E, r, F, aM, aN, aO i
	var aP, G, aQ, aR, aS, aT, aU, H, aV, aW, aX, aY, J, aZ, a0, a1 i
	var a2, K, a3, a4, a5, L, a6, a7, a8, N, a9, ba, bb, bc, bd, O i
	var P, be, bf, bg, bh, bi, Q, bj, bk, bl, bm, h, j, k, R, s i
	var S, bn, bo, bp, bq, T, br, bs, bt, bu, bv, U, bw, bx, by, bz i
	var V, bA, bB, bC, bD, W, bE, bF, bG, bH, aa, l, ab, ac, ad, t i
	var ae, bI, af, X, bJ, bK, bL, bM, ag, bN, ah, n, ai, bO, bP, Y i
	var bQ, bR, bS, aj, bT, Z, bU, d i
	switch (l1 - l0) >> 2 {
	case 0, 1:
		d = 1
		goto e
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto w
	case 5:
		goto x
	default:
	}
	h = l0 + 4
	j = l0 + 8
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if k == 0 {
		goto b
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	S = 0
y:
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+S)), 0, 1))))
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(R+S)), 0, 1))))
	if bn != bo {
		goto z
	}
	bp = S + 1
	if k == bp {
		goto g
	}
	S = bp
	goto y
e:
	return d
a:
	d = 1
	goto e
x:
	Fn16445(m, l0, l0+4, l0+8, l0+12, l1+-4, l2)
	a = m.M
	goto a
w:
	b = l0 + 4
	c = l0 + 8
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if g == 0 {
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	F = 0
A:
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+F)), 0, 1))))
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(E+F)), 0, 1))))
	if aM != aN {
		goto B
	}
	aO = F + 1
	if g == aO {
		goto h
	}
	F = aO
	goto A
v:
	e = l0 + 4
	o = l1 + -4
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if f == 0 {
		goto d
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	y = 0
C:
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+y)), 0, 1))))
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+y)), 0, 1))))
	if as != at {
		goto D
	}
	au = y + 1
	if f == au {
		goto i
	}
	y = au
	goto C
u:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if ak == 0 {
		goto a
	}
	al = l1 + -4
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	w = 0
E:
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(am+w)), 0, 1))))
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(an+w)), 0, 1))))
	if ao != ap {
		goto F
	}
	aq = 1
	ar = w + aq
	if ak == ar {
		d = aq
		goto e
	}
	w = ar
	goto E
F:
	if u(ap) <= u(ao) {
		goto a
	}
	*I(p.Add(a, u(l0))) = am
	*I(p.Add(a, u(al))) = an
	goto a
j:
	goto a
d:
	goto j
G:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	C = 0
H:
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(aE+C)), 0, 1))))
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+C)), 0, 1))))
	if aF != aG {
		goto I
	}
	aH = C + 1
	if f == aH {
		goto k
	}
	C = aH
	goto H
i:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	z = 0
J:
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(av+z)), 0, 1))))
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+z)), 0, 1))))
	if aw != ax {
		goto K
	}
	ay = z + 1
	if f == ay {
		goto d
	}
	z = ay
	goto J
D:
	if u(as) < u(at) {
		goto G
	}
	goto i
K:
	if u(ax) <= u(aw) {
		goto d
	}
	*I(p.Add(a, u(e))) = av
	*I(p.Add(a, u(o))) = q
	az = *I(p.Add(a, u(l0)))
	aA = *I(p.Add(a, u(e)))
	A = 0
L:
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA+A)), 0, 1))))
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(az+A)), 0, 1))))
	if aB != aC {
		goto M
	}
	aD = A + 1
	if f == aD {
		goto d
	}
	A = aD
	goto L
M:
	if u(aC) <= u(aB) {
		goto d
	}
	*I(p.Add(a, u(l0))) = aA
	*I(p.Add(a, u(e))) = az
	goto j
l:
	*I(p.Add(a, u(o))) = x
	goto d
k:
	*I(p.Add(a, u(l0))) = q
	*I(p.Add(a, u(e))) = x
	aI = *I(p.Add(a, u(o)))
	D = 0
N:
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aI+D)), 0, 1))))
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+D)), 0, 1))))
	if aJ != aK {
		goto O
	}
	aL = D + 1
	if f == aL {
		goto d
	}
	D = aL
	goto N
I:
	if u(aG) <= u(aF) {
		goto k
	}
	*I(p.Add(a, u(l0))) = aE
	goto l
O:
	if u(aK) <= u(aJ) {
		goto d
	}
	*I(p.Add(a, u(e))) = aI
	goto l
m:
	L = *I(p.Add(a, u(l2)))
	if L == 0 {
		goto a
	}
	a6 = l1 + -4
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	N = 0
P:
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a7+N)), 0, 1))))
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(a8+N)), 0, 1))))
	if a9 != ba {
		goto Q
	}
	bb = 1
	bc = N + bb
	if L == bc {
		d = bb
		goto e
	}
	N = bc
	goto P
c:
	goto m
R:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	J = 0
S:
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aY+J)), 0, 1))))
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+J)), 0, 1))))
	if aZ != a0 {
		goto T
	}
	a1 = J + 1
	if g == a1 {
		goto n
	}
	J = a1
	goto S
h:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	G = 0
U:
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aP+G)), 0, 1))))
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+G)), 0, 1))))
	if aQ != aR {
		goto V
	}
	aS = G + 1
	if g == aS {
		goto c
	}
	G = aS
	goto U
B:
	if u(aM) < u(aN) {
		goto R
	}
	goto h
V:
	if u(aR) <= u(aQ) {
		goto c
	}
	*I(p.Add(a, u(b))) = aP
	*I(p.Add(a, u(c))) = r
	aT = *I(p.Add(a, u(l0)))
	aU = *I(p.Add(a, u(b)))
	H = 0
W:
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(aU+H)), 0, 1))))
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(aT+H)), 0, 1))))
	if aV != aW {
		goto X
	}
	aX = H + 1
	if g == aX {
		goto c
	}
	H = aX
	goto W
X:
	if u(aW) <= u(aV) {
		goto c
	}
	*I(p.Add(a, u(l0))) = aU
	*I(p.Add(a, u(b))) = aT
	goto m
o:
	*I(p.Add(a, u(c))) = E
	goto c
n:
	*I(p.Add(a, u(l0))) = r
	*I(p.Add(a, u(b))) = E
	a2 = *I(p.Add(a, u(c)))
	K = 0
Y:
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a2+K)), 0, 1))))
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(E+K)), 0, 1))))
	if a3 != a4 {
		goto Z
	}
	a5 = K + 1
	if g == a5 {
		goto c
	}
	K = a5
	goto Y
T:
	if u(a0) <= u(aZ) {
		goto n
	}
	*I(p.Add(a, u(l0))) = aY
	goto o
Z:
	if u(a4) <= u(a3) {
		goto c
	}
	*I(p.Add(a, u(b))) = a2
	goto o
Q:
	if u(ba) <= u(a9) {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = a7
	*I(p.Add(a, u(a6))) = a8
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	O = *I(p.Add(a, u(c)))
	P = 0
aa:
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(O+P)), 0, 1))))
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(bd+P)), 0, 1))))
	if be != bf {
		goto ab
	}
	bg = 1
	bh = P + bg
	if L == bh {
		d = bg
		goto e
	}
	P = bh
	goto aa
ab:
	if u(bf) <= u(be) {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = bd
	*I(p.Add(a, v(u(l0))+4)) = O
	bi = *I(p.Add(a, u(l0)))
	Q = 0
ac:
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(O+Q)), 0, 1))))
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(bi+Q)), 0, 1))))
	if bj != bk {
		goto ad
	}
	bl = 1
	bm = Q + bl
	if L == bm {
		d = bl
		goto e
	}
	Q = bm
	goto ac
ad:
	if u(bk) <= u(bj) {
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = bi
	*I(p.Add(a, u(l0))) = O
	goto a
p:
	bH = l0 + 12
	if bH == l1 {
		d = 1
		goto e
	}
	aa = *I(p.Add(a, u(l2)))
	ab = bH
	ad = j
	ae = 0
	l = ab
	ac = ad
	t = ae
ae:
	if aa == 0 {
		Z = t
		goto f
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	X = 0
af:
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(af+X)), 0, 1))))
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(bI+X)), 0, 1))))
	if bJ != bK {
		goto ag
	}
	bL = X + 1
	if aa == bL {
		Z = t
		goto f
	}
	X = bL
	goto af
b:
	goto p
ah:
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	V = 0
ai:
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(bz+V)), 0, 1))))
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+V)), 0, 1))))
	if bA != bB {
		goto aj
	}
	bC = V + 1
	if k == bC {
		goto q
	}
	V = bC
	goto ai
g:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	T = 0
ak:
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(bq+T)), 0, 1))))
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+T)), 0, 1))))
	if br != bs {
		goto al
	}
	bt = T + 1
	if k == bt {
		goto b
	}
	T = bt
	goto ak
z:
	if u(bn) < u(bo) {
		goto ah
	}
	goto g
al:
	if u(bs) <= u(br) {
		goto b
	}
	*I(p.Add(a, u(h))) = bq
	*I(p.Add(a, u(j))) = s
	bu = *I(p.Add(a, u(l0)))
	bv = *I(p.Add(a, u(h)))
	U = 0
am:
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(bv+U)), 0, 1))))
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(bu+U)), 0, 1))))
	if bw != bx {
		goto an
	}
	by = U + 1
	if k == by {
		goto b
	}
	U = by
	goto am
an:
	if u(bx) <= u(bw) {
		goto b
	}
	*I(p.Add(a, u(l0))) = bv
	*I(p.Add(a, u(h))) = bu
	goto p
r:
	*I(p.Add(a, u(j))) = R
	goto b
q:
	*I(p.Add(a, u(l0))) = s
	*I(p.Add(a, u(h))) = R
	bD = *I(p.Add(a, u(j)))
	W = 0
ao:
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(bD+W)), 0, 1))))
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(R+W)), 0, 1))))
	if bE != bF {
		goto ap
	}
	bG = W + 1
	if k == bG {
		goto b
	}
	W = bG
	goto ao
aj:
	if u(bB) <= u(bA) {
		goto q
	}
	*I(p.Add(a, u(l0))) = bz
	goto r
ap:
	if u(bF) <= u(bE) {
		goto b
	}
	*I(p.Add(a, u(h))) = bD
	goto r
f:
	bU = l + 4
	if bU != l1 {
		ab = bU
		ad = l
		ae = Z
		l = ab
		ac = ad
		t = ae
		goto ae
	}
	goto a
ag:
	if u(bK) <= u(bJ) {
		Z = t
		goto f
	}
	ag = l
	ah = bI
	ai = ac
	bM = ag
	bN = ah
	n = ai
aq:
	*I(p.Add(a, base.MemoryEA(m, v(u(bM)), 0, 4))) = bN
	if n != l0 {
		goto ar
	}
	aj = l0
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))) = af
	bT = t + 1
	if bT != 8 {
		Z = bT
		goto f
	}
	return base.B2i32(l+4 == l1)
t:
	aj = n
	goto s
ar:
	bO = n + -4
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 0, 4)))
	Y = 0
as:
	bQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(af+Y)), 0, 1))))
	bR = i(*B(p.Add(a, base.MemoryEA(m, v(u(bP+Y)), 0, 1))))
	if bQ != bR {
		goto at
	}
	bS = Y + 1
	if aa != bS {
		Y = bS
		goto as
	}
	aj = n
	goto s
at:
	if u(bQ) < u(bR) {
		ag = n
		ah = bP
		ai = bO
		bM = ag
		bN = ah
		n = ai
		goto aq
	}
	goto t
	goto t
}
func Fn17997(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var P, b, s, c, Q, t, R, S, T, U, V, W, d, X, Y, w i
	var e, Z, aa, x, y, ab, ac, ad, z, f, ae, A, B, af, ag, ah i
	var ai, aj, ak, al, am, C, g, an, D, ao, ap, aq, ar, as, at, h i
	var au, av, E, aw, F, ax, G, ay, az, l, aA, aB, H, K, aC, L i
	var N, n, o, O, q, aD, r, aE, aF, aG, aH j
	_, _, _, _, _, _, _ = S, U, aj, al, ao, ar, ay
	P = m.G0
	b = P - 128
	m.G0 = b
	N = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+96)), 0, 8))) = N
	*J(p.Add(a, base.MemoryEA(m, v(u(b+104)), 0, 8))) = 1099511627776
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8))) = N
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	c = *I(p.Add(a, v(u(l0))+60))
	if s != c {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 4))) = 0
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = n
	*J(p.Add(a, v(u(b))+56)) = n
g:
	if l2 == 0 {
		goto b
	}
	t = *I(p.Add(a, v(u(b))+72))
	if t == 0 {
		goto b
	}
	O = 0
	*J(p.Add(a, v(u(b))+44)) = O
	R = *I(p.Add(a, v(u(b))+68))
	*I(p.Add(a, v(u(b))+36)) = R
	*I(p.Add(a, v(u(b))+32)) = 0
	*J(p.Add(a, v(u(b))+24)) = O
	*I(p.Add(a, v(u(b))+40)) = t + -1
h:
	U = Fn17593(m, b+24, b+88)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto i
	}
	e = b + 24
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if Z == 0 {
		goto j
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	Fn9058(m, aa)
	a = m.M
j:
	x = *I(p.Add(a, v(u(e))+4))
	if x == 0 {
		goto k
	}
	Fn9018(m, x, 1)
	a = m.M
k:
	y = Fn17594(m, b+88)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4)))
	z = *I(p.Add(a, v(u(l0))+20))
	if z != 0 {
		A = z
		goto l
	}
	f = Fn9012(m, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = f
	*I(p.Add(a, v(u(l0))+24)) = f
	A = f
l:
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = r
	*J(p.Add(a, v(u(b))+24)) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 120, 8))) = base.I64_extend_i32_u(ad - ac)
	if y != 0 {
		goto m
	}
	B = 10036784
n:
	*I(p.Add(a, v(u(b))+112)) = B
	Fn17600(m, b+24, b+112, A)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = base.AtomicLoad32_8u(m, i(0), i(17825904))
	if ag&1 != 0 {
		goto c
	}
	ah = Fn8947(m, 17825904)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		goto c
	}
	aj = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17825896, 8))) = 11
	*I(p.Add(a, k[11])) = 10041698
	Fn8949(m, 17825904)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
c:
	al = 0
	am = *I(p.Add(a, base.MemoryEA(m, 0, 17825888, 4)))
	*I(p.Add(a, v(u(b))+8)) = am
	aE = *J(p.Add(a, base.MemoryEA(m, 0, 17825896, 8)))
	*J(p.Add(a, v(u(b))+16)) = aE
	C = *I(p.Add(a, v(u(l0))+20))
	if C != 0 {
		D = C
		goto o
	}
	g = Fn9012(m, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+20)) = g
	*I(p.Add(a, v(u(l0))+24)) = g
	D = g
o:
	ao = Fn17708(m, l1, b+8, b+24, D)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto d
	}
	ay = Fn17561(m, b+24)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto p
	}
	l = b + 56
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	if aA == 0 {
		goto q
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	Fn9058(m, aB)
	a = m.M
q:
	H = *I(p.Add(a, v(u(l))+4))
	if H == 0 {
		goto r
	}
	Fn9018(m, H, 1)
	a = m.M
r:
	K = b + 88
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	Fn9058(m, aC)
	a = m.M
	L = *I(p.Add(a, v(u(K))+4))
	if L == 0 {
		goto s
	}
	Fn9018(m, L, 1)
	a = m.M
s:
	m.G0 = b + 128
	return
e:
	aw = i(m.ExcTag)
	aH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	F = b + 88
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	Fn9058(m, ax)
	a = m.M
	G = *I(p.Add(a, v(u(F))+4))
	if G == 0 {
		goto t
	}
	Fn9018(m, G, 1)
	a = m.M
t:
	{
		m.ExcTag = u(aw)
		m.ExcVals[0] = v(aH)
		m.ExcPending = 1
	}
p:
	return
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 4))) = 0
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = o
	*J(p.Add(a, v(u(b))+56)) = o
	Fn17595(m, b+56, c, s-c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto e
	}
	goto g
a:
	at = i(m.ExcTag)
	aG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	h = b + 56
	au = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	if au == 0 {
		goto u
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	Fn9058(m, av)
	a = m.M
u:
	E = *I(p.Add(a, v(u(h))+4))
	if E == 0 {
		goto v
	}
	Fn9018(m, E, 1)
	a = m.M
v:
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(aG)
		m.ExcPending = 1
	}
	goto e
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = 0
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = q
	*J(p.Add(a, v(u(b))+24)) = q
	S = Fn17592(m, b+24, b+56)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto h
i:
	W = i(m.ExcTag)
	aD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	d = b + 24
	X = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if X == 0 {
		goto w
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	Fn9058(m, Y)
	a = m.M
w:
	w = *I(p.Add(a, v(u(d))+4))
	if w == 0 {
		goto x
	}
	Fn9018(m, w, 1)
	a = m.M
x:
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(aD)
		m.ExcPending = 1
	}
	goto a
m:
	B = y
	goto n
d:
	aq = i(m.ExcTag)
	aF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ar = Fn17561(m, b+24)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(aF)
		m.ExcPending = 1
	}
	goto a
}
func Fn17998(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, R, T, e, f, g, U, h, V, W, X j
	var Y, b, Z, d, aa, w, c, ab, ac, x, ad, ae, l, y, n, af i
	var z, ag, ah, ai, A, aj, ak, al, am, an, ao, ap, o, aq, ar, B i
	var q, as, at, C, D, au, av, aw, E, r, ax, F, G, ay, az, aA i
	var aB, aC, aD, aE, aF, K, s, aG, L, aH, aI, aJ, aK, aL, aM, N i
	var aN, O, aO, aP, P, aQ, Q i
	_, _, _, _, _, _, _, _ = ah, al, an, aC, aE, aH, aK, aO
	t = 0
	Y = m.G0
	b = Y - 96
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8))) = 1099511627776
	*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = t
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(Z+-96)), 0, 4)))
	R = j(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 29, 1))))
	T = *J(p.Add(a, v(u(d))+8))
	aa = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 30, 2))))
	w = aa & 4096
	if w != 0 {
		goto e
	}
	e = T
f:
	if e == 0 {
		goto b
	}
	c = base.I32_wrap_i64(e)
	if c < 1 {
		l = d
		y = w
		n = 0
		goto g
	}
	Fn17613(m, b+56, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *I(p.Add(a, v(u(l0))+40))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(ac+-96)), 0, 4)))
	ad = i(*H(p.Add(a, base.MemoryEA(m, v(u(x)), 30, 2))))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4)))
	l = x
	y = ad & 4096
	n = ae
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4))) = n + c
	if c == 0 {
		goto b
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 4)))
	if y != 0 {
		goto h
	}
	z = af
i:
	base.MemoryCopy(m, n, z, c)
b:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	if ag == 0 {
		goto j
	}
	ah = Fn17593(m, l2, b+56)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
k:
	D = Fn17594(m, b+56)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4)))
	E = *I(p.Add(a, v(u(l0))+20))
	if E != 0 {
		F = E
		goto l
	}
	r = Fn9012(m, 1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = r
	*I(p.Add(a, v(u(l0))+24)) = r
	F = r
l:
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = h
	*J(p.Add(a, v(u(b))+24)) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8))) = base.I64_extend_i32_u(aw - av)
	if D != 0 {
		goto m
	}
	G = 10036784
n:
	*I(p.Add(a, v(u(b))+80)) = G
	Fn17600(m, b+24, b+80, F)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = base.AtomicLoad32_8u(m, i(0), i(17825928))
	if az&1 != 0 {
		goto c
	}
	aA = Fn8947(m, 17825928)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		goto c
	}
	aC = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17825920, 8))) = 9
	*I(p.Add(a, k[12])) = 10041710
	Fn8949(m, 17825928)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
c:
	aE = 0
	aF = *I(p.Add(a, base.MemoryEA(m, 0, 17825912, 4)))
	*I(p.Add(a, v(u(b))+8)) = aF
	V = *J(p.Add(a, base.MemoryEA(m, 0, 17825920, 8)))
	*J(p.Add(a, v(u(b))+16)) = V
	K = *I(p.Add(a, v(u(l0))+20))
	if K != 0 {
		L = K
		goto o
	}
	s = Fn9012(m, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+20)) = s
	*I(p.Add(a, v(u(l0))+24)) = s
	L = s
o:
	aH = Fn17708(m, l1, b+8, b+24, L)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto d
	}
	aO = Fn17561(m, b+24)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto p
	}
	P = b + 56
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	Fn9058(m, aQ)
	a = m.M
	Q = *I(p.Add(a, v(u(P))+4))
	if Q == 0 {
		goto q
	}
	Fn9018(m, Q, 1)
	a = m.M
q:
	m.G0 = b + 96
	return
a:
	aM = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	N = b + 56
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	Fn9058(m, aN)
	a = m.M
	O = *I(p.Add(a, v(u(N))+4))
	if O == 0 {
		goto r
	}
	Fn9018(m, O, 1)
	a = m.M
r:
	{
		m.ExcTag = u(aM)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
p:
	return
e:
	e = 21 - R
	goto f
h:
	z = l + 8
	goto i
j:
	A = *I(p.Add(a, v(u(l0))+40))
	aj = *I(p.Add(a, v(u(l0))+36))
	if A != aj {
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = 0
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = f
	*J(p.Add(a, v(u(b))+24)) = f
t:
	an = Fn17593(m, b+24, b+56)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto u
	}
	q = b + 24
	as = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	if as == 0 {
		goto v
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	Fn9058(m, at)
	a = m.M
v:
	C = *I(p.Add(a, v(u(q))+4))
	if C == 0 {
		goto w
	}
	Fn9018(m, C, 1)
	a = m.M
w:
	goto k
s:
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = 0
	*J(p.Add(a, v(u(b))+24)) = g
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(A+-96)), 0, 4)))
	al = Fn17592(m, b+24, ak+76)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto t
u:
	ap = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	o = b + 24
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	if aq == 0 {
		goto x
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	Fn9058(m, ar)
	a = m.M
x:
	B = *I(p.Add(a, v(u(o))+4))
	if B == 0 {
		goto y
	}
	Fn9018(m, B, 1)
	a = m.M
y:
	{
		m.ExcTag = u(ap)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
	goto a
m:
	G = D
	goto n
d:
	aJ = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aK = Fn17561(m, b+24)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	{
		m.ExcTag = u(aJ)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
	goto a
}
func Fn18120(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, d, o, q, r, c, s, t, w, x, y, z, A, C, D i
	var E, F, G, H, J, e, f, K, L, N, O, P, Q, g, h, R i
	var T, U, V, j, W, X, Y, Z, aa, ab, k, l, ac, ad, ae, af i
	var ag, ah i
	n = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = b + 1
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	o = base.I32_extend8_s(d)
	if !(o < n) {
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = d
		return 1
	}
	q = 255
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 10036800, 1))))
	c = i(u(q)>>(uint(r)%32)) & d
	if u((o+112)&q) < 48 {
		goto a
	}
	s = c
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = s
	switch r + -2 {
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
	default:
		ah = n
	case 8:
		goto h
	case 9:
		goto i
	}
j:
	return ah
a:
	s = 0
	goto b
i:
	*I(p.Add(a, u(l0))) = b + 2
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	*I(p.Add(a, u(l0))) = b + 3
	k = 6
	l = 63
	ac = c<<(uint(k)%32) | ab&l
	*I(p.Add(a, u(l1))) = ac
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	*I(p.Add(a, u(l0))) = b + 4
	ae = ac<<(uint(k)%32) | ad&l
	*I(p.Add(a, u(l1))) = ae
	af = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	*I(p.Add(a, u(l1))) = ae<<(uint(k)%32) | af&l
	ag = -64
	ah = base.B2i32(ad < ag) & base.B2i32(af < ag) & base.B2i32(u((ab+112)&255) < 48)
	goto j
h:
	*I(p.Add(a, u(l0))) = b + 2
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	*I(p.Add(a, u(l0))) = b + 3
	X = 6
	Y = 63
	Z = c<<(uint(X)%32) | W&Y
	*I(p.Add(a, u(l1))) = Z
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	*I(p.Add(a, u(l1))) = Z<<(uint(X)%32) | aa&Y
	return base.B2i32(W&224 == 160) & base.B2i32(aa < -64)
g:
	*I(p.Add(a, u(l0))) = b + 2
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	*I(p.Add(a, u(l0))) = b + 3
	g = 6
	h = 63
	R = c<<(uint(g)%32) | Q&h
	*I(p.Add(a, u(l1))) = R
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	*I(p.Add(a, u(l0))) = b + 4
	U = R<<(uint(g)%32) | T&h
	*I(p.Add(a, u(l1))) = U
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	*I(p.Add(a, u(l1))) = U<<(uint(g)%32) | V&h
	j = -64
	return base.B2i32(Q < j) & base.B2i32(T < j) & base.B2i32(V < j)
f:
	*I(p.Add(a, u(l0))) = b + 2
	J = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	*I(p.Add(a, u(l0))) = b + 3
	e = 6
	f = 63
	K = c<<(uint(e)%32) | J&f
	*I(p.Add(a, u(l1))) = K
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	*I(p.Add(a, u(l0))) = b + 4
	N = K<<(uint(e)%32) | L&f
	*I(p.Add(a, u(l1))) = N
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	*I(p.Add(a, u(l1))) = N<<(uint(e)%32) | O&f
	P = -64
	return base.B2i32(J < -112) & base.B2i32(L < P) & base.B2i32(O < P)
e:
	*I(p.Add(a, u(l0))) = b + 2
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	*I(p.Add(a, u(l0))) = b + 3
	E = 6
	F = 63
	G = c<<(uint(E)%32) | D&F
	*I(p.Add(a, u(l1))) = G
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	*I(p.Add(a, u(l1))) = G<<(uint(E)%32) | H&F
	return base.B2i32(D < -96) & base.B2i32(H < -64)
d:
	*I(p.Add(a, u(l0))) = b + 2
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	*I(p.Add(a, u(l0))) = b + 3
	x = 6
	y = 63
	z = c<<(uint(x)%32) | w&y
	*I(p.Add(a, u(l1))) = z
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	*I(p.Add(a, u(l1))) = z<<(uint(x)%32) | A&y
	C = -64
	return base.B2i32(w < C) & base.B2i32(A < C)
c:
	*I(p.Add(a, u(l0))) = b + 2
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	*I(p.Add(a, u(l1))) = c<<6 | t&63
	return base.B2i32(t < -64)
}
func Fn18837(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, b, y, z, A, B, h, C, n, l, g, E, o, e, F, G i
	var c, H, K, L, N, O, P, Q, R, T, U, V, W, X, Y, Z i
	var aa, ab, ac, ad, ae, q, f, af, ag, ah, ai, aj, ak, al, am, an i
	var ao, ap, aq, ar, as, at, au, av, aw, r, ax, s i
	var t, w, ay, az, aA, aB j
	var aC d
	x = m.G0
	b = x - 64
	m.G0 = b
	y = Fn18717(m, l0, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		s = 1
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = 10836944
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = t
	A = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = A
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	h = b + 20
	C = *I(p.Add(a, v(u(l0))+76))
	n = b + 44
	l = B << 4
	g = C
h:
	if l == 0 {
		goto i
	}
	*I(p.Add(a, v(u(b))+12)) = 10836944
	w = 0
	*J(p.Add(a, v(u(b))+16)) = w
	*J(p.Add(a, v(u(b))+24)) = w
	E = *I(p.Add(a, k[13]))
	*I(p.Add(a, v(u(b))+32)) = E
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	o = 16
	e = Fn52206(m, o, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto j
	}
	if e == 0 {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = ay
	*I(p.Add(a, u(e))) = 9823668
	*I(p.Add(a, v(u(e))+4)) = 0
k:
	ab = Fn28843(m, b+12, 0, e)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	if ab != 0 {
		goto d
	}
	ad = *I(p.Add(a, v(u(b))+20))
	ae = *I(p.Add(a, v(u(b))+24))
	aC = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	q = 16
	f = Fn52206(m, q, q)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto l
	}
	if f == 0 {
		goto m
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = aC
	*I(p.Add(a, u(f))) = 10035608
	*I(p.Add(a, v(u(f))+4)) = 0
m:
	ah = Fn28843(m, b+12, (ae-ad)>>2, f)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	if ah != 0 {
		goto d
	}
	aj = *I(p.Add(a, v(u(b))+44))
	ak = *I(p.Add(a, v(u(b))+48))
	al = *I(p.Add(a, v(u(b))+12))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 24, 4)))
	an = m.T0[am].(func(*base.Module, i) i)(m, b+12)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	ap = Fn28843(m, b+36, (ak-aj)>>2, an)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = h
	Fn12948(m, b+60)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if ap == 0 {
		l = l + -16
		g = g + 16
		goto h
	}
e:
	r = 1
n:
	*I(p.Add(a, v(u(b))+12)) = n
	Fn12948(m, b+12)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	s = r
g:
	m.G0 = b + 64
	return s
a:
	return 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = h
	Fn12948(m, b+60)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto e
b:
	at = i(m.ExcTag)
	aB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = n
	Fn12948(m, b+60)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(aB)
		m.ExcPending = 1
	}
	goto a
i:
	c = Fn9646(m, b+12, 113420)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	K = *I(p.Add(a, v(u(b))+36))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 24, 4)))
	N = m.T0[L].(func(*base.Module, i) i)(m, b+36)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto f
	}
	P = Fn28845(m, l1, c, N)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto f
	}
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < W {
		goto o
	}
	X = *I(p.Add(a, u(c)))
	Y = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, X, Y&2147483647)
	a = m.M
o:
	if P != 0 {
		goto e
	}
	Z = Fn18722(m, l0, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	r = Z
	goto n
j:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	R = i(m.ExcTag)
	az = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < T {
		goto p
	}
	U = *I(p.Add(a, u(c)))
	V = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, U, V&2147483647)
	a = m.M
p:
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(az)
		m.ExcPending = 1
	}
	goto b
c:
	ar = i(m.ExcTag)
	aA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = h
	Fn12948(m, b+60)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	{
		m.ExcTag = u(ar)
		m.ExcVals[0] = v(aA)
		m.ExcPending = 1
	}
	goto b
l:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn18851(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, b, y, z, A, B, h, C, n, l, g, E, o, e, F, G i
	var c, H, K, L, N, O, P, Q, R, T, U, V, W, X, Y, Z i
	var aa, ab, ac, ad, ae, q, f, af, ag, ah, ai, aj, ak, al, am, an i
	var ao, ap, aq, ar, as, at, au, av, aw, r, ax, s i
	var t, w, ay, az, aA, aB j
	var aC d
	x = m.G0
	b = x - 64
	m.G0 = b
	y = Fn18717(m, l0, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		s = 1
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = 10836944
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = t
	A = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = A
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	h = b + 20
	C = *I(p.Add(a, v(u(l0))+76))
	n = b + 44
	l = B << 4
	g = C
h:
	if l == 0 {
		goto i
	}
	*I(p.Add(a, v(u(b))+12)) = 10836944
	w = 0
	*J(p.Add(a, v(u(b))+16)) = w
	*J(p.Add(a, v(u(b))+24)) = w
	E = *I(p.Add(a, k[13]))
	*I(p.Add(a, v(u(b))+32)) = E
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	o = 16
	e = Fn52206(m, o, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto j
	}
	if e == 0 {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = ay
	*I(p.Add(a, u(e))) = 9971128
	*I(p.Add(a, v(u(e))+4)) = 0
k:
	ab = Fn28843(m, b+12, 0, e)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	if ab != 0 {
		goto d
	}
	ad = *I(p.Add(a, v(u(b))+20))
	ae = *I(p.Add(a, v(u(b))+24))
	aC = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	q = 16
	f = Fn52206(m, q, q)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto l
	}
	if f == 0 {
		goto m
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = aC
	*I(p.Add(a, u(f))) = 10035608
	*I(p.Add(a, v(u(f))+4)) = 0
m:
	ah = Fn28843(m, b+12, (ae-ad)>>2, f)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	if ah != 0 {
		goto d
	}
	aj = *I(p.Add(a, v(u(b))+44))
	ak = *I(p.Add(a, v(u(b))+48))
	al = *I(p.Add(a, v(u(b))+12))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 24, 4)))
	an = m.T0[am].(func(*base.Module, i) i)(m, b+12)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	ap = Fn28843(m, b+36, (ak-aj)>>2, an)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = h
	Fn12948(m, b+60)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if ap == 0 {
		l = l + -16
		g = g + 16
		goto h
	}
e:
	r = 1
n:
	*I(p.Add(a, v(u(b))+12)) = n
	Fn12948(m, b+12)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	s = r
g:
	m.G0 = b + 64
	return s
a:
	return 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = h
	Fn12948(m, b+60)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto e
b:
	at = i(m.ExcTag)
	aB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = n
	Fn12948(m, b+60)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(aB)
		m.ExcPending = 1
	}
	goto a
i:
	c = Fn9646(m, b+12, 113420)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	K = *I(p.Add(a, v(u(b))+36))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 24, 4)))
	N = m.T0[L].(func(*base.Module, i) i)(m, b+36)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto f
	}
	P = Fn28845(m, l1, c, N)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto f
	}
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < W {
		goto o
	}
	X = *I(p.Add(a, u(c)))
	Y = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, X, Y&2147483647)
	a = m.M
o:
	if P != 0 {
		goto e
	}
	Z = Fn18722(m, l0, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	r = Z
	goto n
j:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	R = i(m.ExcTag)
	az = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < T {
		goto p
	}
	U = *I(p.Add(a, u(c)))
	V = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, U, V&2147483647)
	a = m.M
p:
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(az)
		m.ExcPending = 1
	}
	goto b
c:
	ar = i(m.ExcTag)
	aA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = h
	Fn12948(m, b+60)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	{
		m.ExcTag = u(ar)
		m.ExcVals[0] = v(aA)
		m.ExcPending = 1
	}
	goto b
l:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn20314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aB, G, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP i
	var aQ, aR, aS, aT, aU, W, X, Y, Z, aa, aV, y, aW, aX, aY, x i
	var aZ, a0, a1, a2, a3, a4, a5, ab, a6, d, a7, o, ac, L, ad, ae i
	var a8, c, a9, q, af, N, ag, ah, ai, ba, e, bb, r, aj, O, ak i
	var al, bc, f, bd, s, am, P, an, ao, be, g, bf, t, ap, Q, aq i
	var ar, bg, k, bh, w, as, R, at, n, S, T, au, bi, bj, V, l i
	var av, aw, bk, bl, bm, ax, bn, ay, K i
	var z, A, C, D, E, F, az, bo, aA j
	aB = m.G0
	G = aB - 16
	m.G0 = G
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 116, 4)))
	aE = m.T0[aD].(func(*base.Module, i) i)(m, l3)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 22 {
		goto d
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 116, 4)))
	aI = m.T0[aH].(func(*base.Module, i) i)(m, l4)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 22 {
		goto d
	}
	aK = Fn20316(m, l1, l3, l4)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	K = aK
c:
	m.G0 = G + 16
	return K
d:
	aM = *I(p.Add(a, u(l3)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 116, 4)))
	aO = m.T0[aN].(func(*base.Module, i) i)(m, l3)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 22 {
		goto e
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 116, 4)))
	aS = m.T0[aR].(func(*base.Module, i) i)(m, l4)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != 22 {
		goto e
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = W
	X = aU - W
	Y = 32
	if u(X) < u(Y) {
		goto f
	}
	Z = Y
g:
	*I(p.Add(a, u(G))) = Z
	aa = 0
	Fn52179(m, 1105, 1485013, aa, G)
	a = m.M
	aV = m.ExcPending
	if aV == 0 {
		K = aa
		goto c
	}
a:
	return 0
e:
	y = 0
	aW = Fn9798(m, 128)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	x = Fn11994(m, aW, 9359917, 0, aY, 4, 3)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 112, 8))) = j(-9223372036854775807 - 1)
	a0 = *I(p.Add(a, u(l3)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 116, 4)))
	a2 = m.T0[a1].(func(*base.Module, i) i)(m, l3)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 != 22 {
		goto h
	}
	a4 = Fn20316(m, l1, x, l4)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	S = a4
	T = l3
i:
	au = Fn9798(m, 168)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if au != 0 {
		goto j
	}
	K = 0
	goto c
f:
	Z = X
	goto g
h:
	switch l1 + -60 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	default:
	}
	switch l1 + -74 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	if l1 != 33 {
		n = y
		goto b
	}
	ab = Fn9798(m, 296)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if ab == 0 {
		n = y
		goto b
	}
	d = Fn10571(m, ab, x, l3)
	a = m.M
	a7 = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 98, 1))) = b(a7)
	o = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 1))) = b(o)
	*B(p.Add(a, v(u(d))+104)) = b(o)
	*J(p.Add(a, v(u(d))+48)) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	ac = 1
	*I(p.Add(a, v(u(d))+80)) = ac
	*I(p.Add(a, u(d))) = 9758276
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 176, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 200, 8))) = z
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 288, 1))) = b(o)
	*I(p.Add(a, v(u(d))+284)) = -1
	*J(p.Add(a, v(u(d))+276)) = z
	*B(p.Add(a, v(u(d))+272)) = b(o)
	*I(p.Add(a, v(u(d))+268)) = o
	L = 15060140
	*I(p.Add(a, v(u(d))+264)) = L
	*J(p.Add(a, v(u(d))+256)) = z
	*B(p.Add(a, v(u(d))+252)) = b(o)
	*I(p.Add(a, v(u(d))+248)) = o
	*I(p.Add(a, v(u(d))+244)) = L
	*J(p.Add(a, v(u(d))+236)) = z
	*J(p.Add(a, v(u(d))+228)) = 12884901889
	*I(p.Add(a, v(u(d))+224)) = L
	*I(p.Add(a, v(u(d))+220)) = o
	*B(p.Add(a, v(u(d))+216)) = b(ac)
	ad = *I(p.Add(a, v(u(d))+116))
	*I(p.Add(a, v(u(d))+168)) = ad
	*J(p.Add(a, base.MemoryEA(m, v(u(d+184)), 0, 8))) = z
	*H(p.Add(a, base.MemoryEA(m, v(u(d+192)), 0, 2))) = h(o)
	*J(p.Add(a, base.MemoryEA(m, v(u(d+208)), 0, 8))) = z
	*I(p.Add(a, v(u(d))+172)) = ad + 4
	*I(p.Add(a, u(d))) = 9742324
	*I(p.Add(a, v(u(d))+136)) = 0
	n = d
b:
	S = n
	T = l4
	goto i
k:
	ar = Fn9798(m, 296)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if ar == 0 {
		n = y
		goto b
	}
	k = Fn10571(m, ar, x, l3)
	a = m.M
	bh = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 98, 1))) = b(bh)
	w = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 160, 1))) = b(w)
	*B(p.Add(a, v(u(k))+104)) = b(w)
	*J(p.Add(a, v(u(k))+48)) = 4294967301
	*I(p.Add(a, v(u(k))+44)) = 15078284
	as = 1
	*I(p.Add(a, v(u(k))+80)) = as
	*I(p.Add(a, u(k))) = 9758276
	F = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 176, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 200, 8))) = F
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 288, 1))) = b(w)
	*I(p.Add(a, v(u(k))+284)) = -1
	*J(p.Add(a, v(u(k))+276)) = F
	*B(p.Add(a, v(u(k))+272)) = b(w)
	*I(p.Add(a, v(u(k))+268)) = w
	R = 15060140
	*I(p.Add(a, v(u(k))+264)) = R
	*J(p.Add(a, v(u(k))+256)) = F
	*B(p.Add(a, v(u(k))+252)) = b(w)
	*I(p.Add(a, v(u(k))+248)) = w
	*I(p.Add(a, v(u(k))+244)) = R
	*J(p.Add(a, v(u(k))+236)) = F
	*J(p.Add(a, v(u(k))+228)) = 12884901889
	*I(p.Add(a, v(u(k))+224)) = R
	*I(p.Add(a, v(u(k))+220)) = w
	*B(p.Add(a, v(u(k))+216)) = b(as)
	at = *I(p.Add(a, v(u(k))+116))
	*I(p.Add(a, v(u(k))+168)) = at
	*J(p.Add(a, base.MemoryEA(m, v(u(k+184)), 0, 8))) = F
	*H(p.Add(a, base.MemoryEA(m, v(u(k+192)), 0, 2))) = h(w)
	*J(p.Add(a, base.MemoryEA(m, v(u(k+208)), 0, 8))) = F
	*I(p.Add(a, v(u(k))+172)) = at + 4
	*I(p.Add(a, u(k))) = 9739208
	*I(p.Add(a, v(u(k))+136)) = 0
	n = k
	goto b
m:
	ao = Fn9798(m, 296)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if ao == 0 {
		n = y
		goto b
	}
	g = Fn10571(m, ao, x, l3)
	a = m.M
	bf = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 98, 1))) = b(bf)
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 160, 1))) = b(t)
	*B(p.Add(a, v(u(g))+104)) = b(t)
	*J(p.Add(a, v(u(g))+48)) = 4294967301
	*I(p.Add(a, v(u(g))+44)) = 15078284
	ap = 1
	*I(p.Add(a, v(u(g))+80)) = ap
	*I(p.Add(a, u(g))) = 9758276
	E = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 176, 8))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 200, 8))) = E
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 288, 1))) = b(t)
	*I(p.Add(a, v(u(g))+284)) = -1
	*J(p.Add(a, v(u(g))+276)) = E
	*B(p.Add(a, v(u(g))+272)) = b(t)
	*I(p.Add(a, v(u(g))+268)) = t
	Q = 15060140
	*I(p.Add(a, v(u(g))+264)) = Q
	*J(p.Add(a, v(u(g))+256)) = E
	*B(p.Add(a, v(u(g))+252)) = b(t)
	*I(p.Add(a, v(u(g))+248)) = t
	*I(p.Add(a, v(u(g))+244)) = Q
	*J(p.Add(a, v(u(g))+236)) = E
	*J(p.Add(a, v(u(g))+228)) = 12884901889
	*I(p.Add(a, v(u(g))+224)) = Q
	*I(p.Add(a, v(u(g))+220)) = t
	*B(p.Add(a, v(u(g))+216)) = b(ap)
	aq = *I(p.Add(a, v(u(g))+116))
	*I(p.Add(a, v(u(g))+168)) = aq
	*J(p.Add(a, base.MemoryEA(m, v(u(g+184)), 0, 8))) = E
	*H(p.Add(a, base.MemoryEA(m, v(u(g+192)), 0, 2))) = h(t)
	*J(p.Add(a, base.MemoryEA(m, v(u(g+208)), 0, 8))) = E
	*I(p.Add(a, v(u(g))+172)) = aq + 4
	*I(p.Add(a, u(g))) = 9741544
	*I(p.Add(a, v(u(g))+136)) = 0
	n = g
	goto b
n:
	al = Fn9798(m, 296)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if al == 0 {
		n = y
		goto b
	}
	f = Fn10571(m, al, x, l3)
	a = m.M
	bd = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 98, 1))) = b(bd)
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 160, 1))) = b(s)
	*B(p.Add(a, v(u(f))+104)) = b(s)
	*J(p.Add(a, v(u(f))+48)) = 4294967301
	*I(p.Add(a, v(u(f))+44)) = 15078284
	am = 1
	*I(p.Add(a, v(u(f))+80)) = am
	*I(p.Add(a, u(f))) = 9758276
	D = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 176, 8))) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 200, 8))) = D
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 288, 1))) = b(s)
	*I(p.Add(a, v(u(f))+284)) = -1
	*J(p.Add(a, v(u(f))+276)) = D
	*B(p.Add(a, v(u(f))+272)) = b(s)
	*I(p.Add(a, v(u(f))+268)) = s
	P = 15060140
	*I(p.Add(a, v(u(f))+264)) = P
	*J(p.Add(a, v(u(f))+256)) = D
	*B(p.Add(a, v(u(f))+252)) = b(s)
	*I(p.Add(a, v(u(f))+248)) = s
	*I(p.Add(a, v(u(f))+244)) = P
	*J(p.Add(a, v(u(f))+236)) = D
	*J(p.Add(a, v(u(f))+228)) = 12884901889
	*I(p.Add(a, v(u(f))+224)) = P
	*I(p.Add(a, v(u(f))+220)) = s
	*B(p.Add(a, v(u(f))+216)) = b(am)
	an = *I(p.Add(a, v(u(f))+116))
	*I(p.Add(a, v(u(f))+168)) = an
	*J(p.Add(a, base.MemoryEA(m, v(u(f+184)), 0, 8))) = D
	*H(p.Add(a, base.MemoryEA(m, v(u(f+192)), 0, 2))) = h(s)
	*J(p.Add(a, base.MemoryEA(m, v(u(f+208)), 0, 8))) = D
	*I(p.Add(a, v(u(f))+172)) = an + 4
	*I(p.Add(a, u(f))) = 9738428
	*I(p.Add(a, v(u(f))+136)) = 0
	n = f
	goto b
o:
	ai = Fn9798(m, 296)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if ai == 0 {
		n = y
		goto b
	}
	e = Fn10571(m, ai, x, l3)
	a = m.M
	bb = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 98, 1))) = b(bb)
	r = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 160, 1))) = b(r)
	*B(p.Add(a, v(u(e))+104)) = b(r)
	*J(p.Add(a, v(u(e))+48)) = 4294967301
	*I(p.Add(a, v(u(e))+44)) = 15078284
	aj = 1
	*I(p.Add(a, v(u(e))+80)) = aj
	*I(p.Add(a, u(e))) = 9758276
	C = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 176, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 200, 8))) = C
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 288, 1))) = b(r)
	*I(p.Add(a, v(u(e))+284)) = -1
	*J(p.Add(a, v(u(e))+276)) = C
	*B(p.Add(a, v(u(e))+272)) = b(r)
	*I(p.Add(a, v(u(e))+268)) = r
	O = 15060140
	*I(p.Add(a, v(u(e))+264)) = O
	*J(p.Add(a, v(u(e))+256)) = C
	*B(p.Add(a, v(u(e))+252)) = b(r)
	*I(p.Add(a, v(u(e))+248)) = r
	*I(p.Add(a, v(u(e))+244)) = O
	*J(p.Add(a, v(u(e))+236)) = C
	*J(p.Add(a, v(u(e))+228)) = 12884901889
	*I(p.Add(a, v(u(e))+224)) = O
	*I(p.Add(a, v(u(e))+220)) = r
	*B(p.Add(a, v(u(e))+216)) = b(aj)
	ak = *I(p.Add(a, v(u(e))+116))
	*I(p.Add(a, v(u(e))+168)) = ak
	*J(p.Add(a, base.MemoryEA(m, v(u(e+184)), 0, 8))) = C
	*H(p.Add(a, base.MemoryEA(m, v(u(e+192)), 0, 2))) = h(r)
	*J(p.Add(a, base.MemoryEA(m, v(u(e+208)), 0, 8))) = C
	*I(p.Add(a, v(u(e))+172)) = ak + 4
	*I(p.Add(a, u(e))) = 9739988
	*I(p.Add(a, v(u(e))+136)) = 0
	n = e
	goto b
l:
	ae = Fn9798(m, 296)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if ae == 0 {
		n = y
		goto b
	}
	c = Fn10571(m, ae, x, l3)
	a = m.M
	a9 = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(a9)
	q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(q)
	*B(p.Add(a, v(u(c))+104)) = b(q)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	af = 1
	*I(p.Add(a, v(u(c))+80)) = af
	*I(p.Add(a, u(c))) = 9758276
	A = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 8))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 8))) = A
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 1))) = b(q)
	*I(p.Add(a, v(u(c))+284)) = -1
	*J(p.Add(a, v(u(c))+276)) = A
	*B(p.Add(a, v(u(c))+272)) = b(q)
	*I(p.Add(a, v(u(c))+268)) = q
	N = 15060140
	*I(p.Add(a, v(u(c))+264)) = N
	*J(p.Add(a, v(u(c))+256)) = A
	*B(p.Add(a, v(u(c))+252)) = b(q)
	*I(p.Add(a, v(u(c))+248)) = q
	*I(p.Add(a, v(u(c))+244)) = N
	*J(p.Add(a, v(u(c))+236)) = A
	*J(p.Add(a, v(u(c))+228)) = 12884901889
	*I(p.Add(a, v(u(c))+224)) = N
	*I(p.Add(a, v(u(c))+220)) = q
	*B(p.Add(a, v(u(c))+216)) = b(af)
	ag = *I(p.Add(a, v(u(c))+116))
	*I(p.Add(a, v(u(c))+168)) = ag
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = A
	*H(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 2))) = h(q)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = A
	*I(p.Add(a, v(u(c))+172)) = ag + 4
	ah = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 292, 4))) = ah
	*I(p.Add(a, v(u(c))+136)) = ah
	*I(p.Add(a, u(c))) = 9757524
	n = c
	goto b
j:
	bj = *I(p.Add(a, v(u(l0))+64))
	V = 0
	az = 0
	l = Fn12990(m, au)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 144, 8))) = az
	*B(p.Add(a, v(u(l))+111)) = b(V)
	*J(p.Add(a, base.MemoryEA(m, v(u(l+152)), 0, 8))) = az
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 111, 1))))
	*B(p.Add(a, v(u(l))+111)) = b(av)
	aw = 1
	*I(p.Add(a, v(u(l))+136)) = aw
	*B(p.Add(a, v(u(l))+132)) = b(aw)
	*I(p.Add(a, v(u(l))+128)) = 2
	*I(p.Add(a, v(u(l))+112)) = V
	*I(p.Add(a, v(u(l))+124)) = S
	*I(p.Add(a, v(u(l))+120)) = T
	bk = 8
	*B(p.Add(a, v(u(l))+98)) = b(bk)
	*I(p.Add(a, u(l))) = 9918340
	*B(p.Add(a, v(u(l))+104)) = b(V)
	*J(p.Add(a, v(u(l))+48)) = 4294967301
	*I(p.Add(a, v(u(l))+44)) = 15078284
	*I(p.Add(a, v(u(l))+116)) = l + 120
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 111, 1))))
	bm = av | bl
	*B(p.Add(a, v(u(l))+111)) = b(bm)
	bo = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	aA = bo * 21
	if base.I32_wrap_i64(j(v(aA)>>32)) != 0 {
		goto p
	}
	ax = base.I32_wrap_i64(aA)
q:
	*I(p.Add(a, v(u(l))+80)) = ax
	bn = 8
	*B(p.Add(a, v(u(l))+98)) = b(bn)
	ay = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 160, 1))) = b(ay)
	*B(p.Add(a, v(u(l))+104)) = b(ay)
	*J(p.Add(a, v(u(l))+48)) = 4294967301
	*I(p.Add(a, v(u(l))+44)) = 15078284
	*I(p.Add(a, v(u(l))+80)) = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 164, 4))) = bj
	*I(p.Add(a, u(l))) = 10198996
	K = l
	goto c
p:
	ax = -1
	goto q
}
func Fn20555(m *base.Module, l0 int32) {
	a := m.M
	var V, b, d, g, W, D, X, Y, h, Z, E, F, c, aa, ab, n i
	var G, ac, o, H, e, K, q, ad, ae, af, L, f, ag, r, s, ah i
	var ai, t, N, l, O, w, P, x, aj, y, z, ak, A, C, al, Q i
	var R, am, S, an, ao, ap, aq, ar, T, as, at, au, av, aw, ax, ay i
	var az, aA j
	_, _, _, _, _, _, _ = Y, an, aq, as, at, av, ax
	V = m.G0
	b = V - 48
	m.G0 = b
	d = 0
f:
	if 8 <= u(d) {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = 280
	*I(p.Add(a, v(u(b))+40)) = 509096
	g = l0 + 6408 + d*28
	*I(p.Add(a, v(u(b))+36)) = g
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if W&15 != 0 {
		goto h
	}
	D = 0
	X = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(D), base.Ui32(i(10))))
	if X == D {
		goto i
	}
h:
	Y = Fn9547(m, g, 0)
	a = m.M
i:
	h = l0 + d*248
j:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	E = *I(p.Add(a, v(u(h))+4))
	if E < 0 {
		goto k
	}
	F = E
l:
	if F == 0 {
		goto m
	}
	c = Fn9626(m, b+20)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = 0
	G = Fn64572(m, ab, 65536, n, n)
	a = m.M
	if G == n {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = 3
n:
	ac = *I(p.Add(a, u(c)))
	o = 0
	H = Fn64572(m, ac, 2, o, o)
	a = m.M
	if H == o {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = 14072
o:
	e = 0
p:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[14]))), 0, 1))))
	if K == 47 {
		goto c
	}
	if K == 92 {
		goto c
	}
	e = e + -1
	goto p
a:
	aw = i(m.ExcTag)
	aA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ax = Fn12971(m, b+36)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto q
	}
	{
		m.ExcTag = u(aw)
		m.ExcVals[0] = v(aA)
		m.ExcPending = 1
	}
q:
	return
g:
	m.G0 = b + 48
	return
r:
	at = Fn9629(m, c)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = Fn9520(m, l0+5992+d*52, g, 0)
	a = m.M
	goto j
m:
	T = *I(p.Add(a, v(u(b))+36))
	if T == 0 {
		goto s
	}
	as = Fn9550(m, T)
	a = m.M
s:
	d = d + 1
	goto f
k:
	F = Z
	goto l
c:
	q = 0
	if e != -5 {
		f = q
		goto b
	}
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[15]))), 0, 1))))
	if ad != 112 {
		f = q
		goto b
	}
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[16]))), 0, 1))))
	if ae != 108 {
		f = q
		goto b
	}
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[17]))), 0, 1))))
	if af == 95 {
		goto t
	}
	L = 0
u:
	f = L
b:
	if f == 0 {
		goto d
	}
	ag = *I(p.Add(a, u(c)))
	r = 0
	s = Fn64572(m, ag, 512, r, r)
	a = m.M
	if s == r {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = f
	ah = Fn9478(m, f)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4))) = ah
d:
	ai = *I(p.Add(a, u(c)))
	t = 0
	N = Fn64572(m, ai, 128, t, t)
	a = m.M
	if N == t {
		goto v
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = 283
v:
	l = 38
w:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[18]))), 0, 1))))
	if O == 47 {
		goto e
	}
	if O == 92 {
		goto e
	}
	w = -1
	P = l + w
	if P != w {
		l = P
		goto w
	}
	x = w
x:
	aj = *I(p.Add(a, u(c)))
	y = 0
	z = Fn64572(m, aj, 64, y, y)
	a = m.M
	if z == y {
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))) = 37 - x
	*I(p.Add(a, u(z))) = x + 509097
y:
	ak = *I(p.Add(a, u(c)))
	A = 0
	C = Fn64572(m, ak, 256, A, A)
	a = m.M
	if C == A {
		goto z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = 16
	*I(p.Add(a, u(C))) = 459968
z:
	al = *I(p.Add(a, v(u(h))+12))
	Q = *I(p.Add(a, v(u(h))+4))
	R = 0
	am = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, R, i(17901392), 4)))))
	*I(p.Add(a, v(u(b))+8)) = am
	if Q < R {
		goto A
	}
	S = Q
B:
	*I(p.Add(a, v(u(b))+4)) = S
	*I(p.Add(a, u(b))) = d
	an = Fn9627(m, c, 14072, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto C
	}
	goto r
t:
	L = 305676
	goto u
C:
	ap = i(m.ExcTag)
	az = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aq = Fn9629(m, c)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	{
		m.ExcTag = u(ap)
		m.ExcVals[0] = v(az)
		m.ExcPending = 1
	}
	goto a
e:
	x = l
	goto x
A:
	S = al
	goto B
}
func Fn20854(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, V, e, o, W, b, X, q, B, Y, Z, aa, ab, ac, ad, ae i
	var r, C, h, D, f, E, af, F, G, c, s, ag, ah, H, K, ai i
	var k, aj, ak, al, t, am, an, l, ao, w, ap, aq, ar, d, n, x i
	var L, as, at, y, z, N, au, A, av, O, P, Q, R, S, aw, T i
	var ax, ay, az, aA i
	var aB, U, aC j
	_ = az
	g = 0
	V = m.G0
	e = V - 64
	m.G0 = e
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 524, 4))) = l0 + 240
	*I(p.Add(a, v(u(o))+4)) = 3
	W = *I(p.Add(a, v(u(o))+76))
	b = Fn20689(m, e+4, l1, W, g, g)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	q = l0 + 24
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = q
	B = *I(p.Add(a, v(u(l1))+1024))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = B + 528
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 524, 4)))
	*I(p.Add(a, v(u(b))+48)) = Y
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 4)))
	ad = Fn20855(m, b, Z, aa, ab, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		n = g
		goto c
	}
	r = *I(p.Add(a, v(u(l0))+220))
	if r == 0 {
		goto d
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	D = 0
	if h < 129 {
		c = D
		s = D
		goto e
	}
	f = h
g:
	E = Fn9013(m, f<<2, 9685386)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if E == 0 {
		goto h
	}
	c = E
	s = f
e:
	Fn20856(m, C, C+h<<2, h, c, s)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto i
	}
	if c != 0 {
		Fn9058(m, c)
		a = m.M
	}
	H = *I(p.Add(a, v(u(l0))+220))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	k = K
j:
	if k == K+ai<<2 {
		goto d
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	ak = Fn20765(m, aj, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		k = k + 4
		goto j
	}
	n = 0
c:
	x = *I(p.Add(a, v(u(b))+20))
	L = *I(p.Add(a, v(u(b))+24))
	if x == L {
		goto k
	}
	as = *I(p.Add(a, v(u(b))+16))
	at = *I(p.Add(a, v(u(b))+36))
	y = x * 40
	z = x
l:
	N = base.I32_div_u_s(z, i(25))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(as+at<<2+N<<2)), 0, 4)))
	A = au + (y - N*1000)
	av = *I(p.Add(a, base.MemoryEA(m, v(u(A+16)), 0, 4)))
	O = 1
	P = i(u(av) >> (uint(O) % 32))
	*I(p.Add(a, base.MemoryEA(m, v(u(A+12)), 0, 4))) = P
	*I(p.Add(a, base.MemoryEA(m, v(u(A+8)), 0, 4))) = P
	Q = z + O
	if L != Q {
		y = y + 40
		z = Q
		goto l
	}
k:
	R = *I(p.Add(a, u(b)))
	S = 0
	*I(p.Add(a, u(b))) = S
	aw = *I(p.Add(a, v(u(b))+28))
	T = i(u(aw) >> 1)
	*I(p.Add(a, v(u(b))+24)) = T
	*I(p.Add(a, v(u(b))+20)) = T
	if R == S {
		goto m
	}
	Fn20692(m, b, R)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
m:
	m.G0 = e + 64
	return n
b:
	return 0
a:
	ay = i(m.ExcTag)
	aC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	az = Fn20728(m, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(aC)
		m.ExcPending = 1
	}
	goto b
d:
	t = *I(p.Add(a, v(u(b))+48))
	U = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 112, 8)))
	if U&4096 == 0 {
		goto f
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 144, 4)))
	if am != 0 {
		goto f
	}
	*J(p.Add(a, v(u(t))+112)) = U & -4097
f:
	an = *I(p.Add(a, v(u(l1))+1024))
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 1048, 4))) = q
	l = *I(p.Add(a, v(u(l1))+12))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	w = *I(p.Add(a, v(u(l))+4))
	if u(ao-w) < 24 {
		goto n
	}
	*I(p.Add(a, v(u(l))+4)) = w + 24
	d = w
o:
	if d == 0 {
		n = g
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = q
	*I(p.Add(a, v(u(d))+12)) = 0
	*J(p.Add(a, v(u(d))+4)) = 281474976710656
	*I(p.Add(a, u(d))) = 10281200
	n = d
	goto c
p:
	c = 0
	s = G
	goto e
h:
	F = 1
	G = i(u(f) >> (uint(F) % 32))
	if u(F) < u(f) {
		f = G
		goto g
	}
	goto p
i:
	ah = i(m.ExcTag)
	aB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	if c != 0 {
		Fn9058(m, c)
		a = m.M
	}
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(aB)
		m.ExcPending = 1
	}
	goto a
n:
	ap = Fn52150(m, l, 24)
	a = m.M
	aq = m.ExcPending
	if aq == 0 {
		d = ap
		goto o
	}
	m.ExcPending = 0
	m.G0 = e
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
func Fn20904(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, c, t, E, F, G, o, f, H, w, K, x, e, L, N, O i
	var y, P, Q, k, R, S, T, U, z, V, W, X, Y, A, Z, aa i
	var ab, q, l, ac, r, ad, ae, af, d, ag, C, ah, ai, aj, ak, n i
	var al, s, am, an, ao, g, ap, aq, ar, h i
	var as, at, au j
	D = m.G0
	c = D - 448
	m.G0 = c
	t = 1
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	F = Fn16390(m, E, 20000, c+40)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		h = t
		goto b
	}
	o = *I(p.Add(a, v(u(l1))+4))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 1024, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	w = Fn9693(m, 128, H, 9685386)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if w == 0 {
		h = t
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	e = Fn12990(m, w)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8))) = 4294967301
	*I(p.Add(a, v(u(e))+44)) = 15078284
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 8))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 120, 8))) = base.I64_extend_i32_s(x)
	*I(p.Add(a, u(e))) = 9948728
	L = 8
	*B(p.Add(a, v(u(e))+98)) = b(L)
	*I(p.Add(a, v(u(e))+80)) = 11
	if x < 0 {
		goto d
	}
	N = i(*B(p.Add(a, v(u(e))+107)))
	if N&1 != 0 {
		goto d
	}
	*I(p.Add(a, v(u(e))+80)) = 12
d:
	O = 1
	*B(p.Add(a, v(u(e))+103)) = b(O)
	y = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = y
	P = Fn9478(m, y)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = P
	as = *J(p.Add(a, v(u(c))+32))
	*J(p.Add(a, v(u(c))+8)) = as
	Fn22977(m, c+40, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+28)) = 9916788
	*I(p.Add(a, v(u(c))+24)) = 12058
	k = 0
	R = Fn22968(m, c+40, o, c+16, k, k, k, k)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto e
	}
	Y = *I(p.Add(a, v(u(c))+28))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	if A == 0 {
		goto f
	}
	Z = *I(p.Add(a, v(u(c))+16))
	m.T0[A].(func(*base.Module, i))(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto g
	}
f:
	q = 1
	if R != 0 {
		h = q
		goto b
	}
	l = *I(p.Add(a, v(u(o))+12))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	r = *I(p.Add(a, v(u(l))+4))
	if u(ac-r) < 432 {
		goto h
	}
	*I(p.Add(a, v(u(l))+4)) = r + 432
	d = r
i:
	if d == 0 {
		h = q
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = e
	*I(p.Add(a, u(d))) = 10274300
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 980, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = ag
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = C
	au = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 8))) = au
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+36)), 0, 4))) = ah
	switch C {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	default:
	}
c:
	aj = m.G1
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj+380)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	s = *I(p.Add(a, v(u(n))+4))
	if u(al-s) < 8 {
		goto n
	}
	*I(p.Add(a, v(u(n))+4)) = s + 8
	g = s
o:
	if g != 0 {
		goto p
	}
	ap = *I(p.Add(a, v(u(f))+412))
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4))) = 0
	h = q
b:
	m.G0 = c + 448
	return h
a:
	return 0
e:
	T = i(m.ExcTag)
	at = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	if z == 0 {
		goto q
	}
	V = *I(p.Add(a, v(u(c))+16))
	m.T0[z].(func(*base.Module, i))(m, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto r
	}
q:
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(at)
		m.ExcPending = 1
	}
	goto a
r:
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
g:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ad = Fn52150(m, l, 432)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		d = ad
		goto i
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	base.MemoryCopy(m, d+40, c+56, i(392))
	goto c
l:
	base.MemoryCopy(m, d+40, c+56, i(200))
	goto c
k:
	base.MemoryCopy(m, d+40, c+56, i(228))
	goto c
j:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = ai
	goto c
n:
	am = Fn52150(m, n, 8)
	a = m.M
	an = m.ExcPending
	if an == 0 {
		g = am
		goto o
	}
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
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = d
	aq = *I(p.Add(a, v(u(f))+412))
	*I(p.Add(a, v(u(f))+412)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4))) = g
	ar = *I(p.Add(a, v(u(f))+416))
	*I(p.Add(a, v(u(f))+416)) = ar + 1
	h = 0
	goto b
}
func Fn21356(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, b, w, N, g, O, P, Q, R, T, U, V, W, h, x, X i
	var Y, Z, f, aa, k, y, l, n, ab, z, ac, ad, o, A, q, r i
	var ae, C, af, ag, d, ah, ai, aj, ak, s, t, D, E, al, am, F i
	var an, ao, ap, aq, ar, as, at, au, av, c, aw, ax, ay, az, aA, aB i
	var aC, aD, aE, aF, aG, aH, aI, G, aJ, e i
	var K, aK, aL j
	L = m.G0
	b = L - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l0
	w = 1
	if l0 == 0 {
		e = w
		goto b
	}
	if l1 == 0 {
		e = w
		goto b
	}
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1702, 1))))
	if N != 1 {
		goto d
	}
	g = *I(p.Add(a, u(l1)))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 479, 1))))
	if O != 0 {
		goto d
	}
	P = *I(p.Add(a, v(u(g))+332))
	if P != 0 {
		goto d
	}
	Q = Fn21374(m, b+28, 404565, g+204)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	T = Fn21375(m, b+28, 168172, l1+232)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	h = Q | T
f:
	x = *I(p.Add(a, u(l1)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 200, 4)))
	if X == 0 {
		f = h
		goto g
	}
	Y = Fn21374(m, b+28, 404931, x+196)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	f = h | Y
g:
	aa = *I(p.Add(a, v(u(l1))+220))
	if aa == 0 {
		e = f
		goto b
	}
	k = *I(p.Add(a, v(u(l1))+340))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	if u(l) <= u(y) {
		goto h
	}
	n = y
i:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if ab != 0 {
		goto e
	}
	z = n + 4
	if u(z) < u(l) {
		n = z
		goto i
	}
h:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	ad = *I(p.Add(a, v(u(k))+8))
	if ac&(ad^-1) != 0 {
		goto e
	}
	o = *I(p.Add(a, v(u(l1))+344))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	if u(q) <= u(A) {
		goto j
	}
	r = A
k:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if ae != 0 {
		goto e
	}
	C = r + 4
	if u(C) < u(q) {
		r = C
		goto k
	}
j:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	ag = *I(p.Add(a, v(u(o))+8))
	if af&(ag^-1) == 0 {
		e = f
		goto b
	}
e:
	d = Fn52206(m, 24, 16)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto l
	}
	if d != 0 {
		goto m
	}
	*I(p.Add(a, v(u(b))+24)) = 0
n:
	G = 1
o:
	Fn12039(m, b+24, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	e = G
b:
	m.G0 = b + 32
	return e
d:
	V = Fn21375(m, b+28, 404565, l1+232)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		h = V
		goto f
	}
a:
	return 0
l:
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
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10836944
	K = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 8))) = K
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 8))) = K
	aj = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = aj
	*I(p.Add(a, v(u(b))+24)) = d
	ak = *I(p.Add(a, v(u(l1))+48))
	s = ak
p:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if t == 0 {
		goto q
	}
	D = i(*H(p.Add(a, base.MemoryEA(m, v(u(t)), 104, 2))))
	E = i(1) << (uint(D&7) % 32)
	al = *I(p.Add(a, v(u(l1))+340))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	F = i(u(D) >> 3)
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(am+F)), 0, 1))))
	if E&an != 0 {
		goto r
	}
	ao = *I(p.Add(a, v(u(l1))+344))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap+F)), 0, 1))))
	if E&aq == 0 {
		goto s
	}
r:
	ar = *I(p.Add(a, v(u(l1))+44))
	as = Fn11142(m, ar, t)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto c
	}
	*I(p.Add(a, v(u(b))+12)) = as
	au = Fn21376(m, b+24, b+12)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto c
	}
	if au != 0 {
		goto n
	}
s:
	s = s + 4
	goto p
t:
	aG = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < aG {
		goto u
	}
	aH = *I(p.Add(a, u(c)))
	aI = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aH, aI&2147483647)
	a = m.M
u:
	G = f | ay
	goto o
c:
	aE = i(m.ExcTag)
	aL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn12039(m, b+24, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(aL)
		m.ExcPending = 1
	}
	goto a
q:
	c = Fn9646(m, b+12, 130349)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto c
	}
	ax = *I(p.Add(a, v(u(b))+24))
	*I(p.Add(a, v(u(b))+24)) = 0
	ay = Fn28845(m, l0, c, ax)
	a = m.M
	az = m.ExcPending
	if az == 0 {
		goto t
	}
	aA = i(m.ExcTag)
	aK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aB = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < aB {
		goto v
	}
	aC = *I(p.Add(a, u(c)))
	aD = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aC, aD&2147483647)
	a = m.M
v:
	{
		m.ExcTag = u(aA)
		m.ExcVals[0] = v(aK)
		m.ExcPending = 1
	}
	goto c
}
func Fn24920(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var P, b, s, c, Q, t, R, S, T, U, V, W, d, X, Y, w i
	var e, Z, aa, x, y, ab, ac, ad, z, f, ae, A, B, af, ag, ah i
	var ai, aj, ak, al, am, C, g, an, D, ao, ap, aq, ar, as, at, h i
	var au, av, E, aw, F, ax, G, ay, az, l, aA, aB, H, K, aC, L i
	var N, n, o, O, q, aD, r, aE, aF, aG, aH j
	_, _, _, _, _, _, _ = S, U, aj, al, ao, ar, ay
	P = m.G0
	b = P - 128
	m.G0 = b
	N = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+96)), 0, 8))) = N
	*J(p.Add(a, base.MemoryEA(m, v(u(b+104)), 0, 8))) = 1099511627776
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8))) = N
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	c = *I(p.Add(a, v(u(l0))+60))
	if s != c {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 4))) = 0
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = n
	*J(p.Add(a, v(u(b))+56)) = n
g:
	if l2 == 0 {
		goto b
	}
	t = *I(p.Add(a, v(u(b))+72))
	if t == 0 {
		goto b
	}
	O = 0
	*J(p.Add(a, v(u(b))+44)) = O
	R = *I(p.Add(a, v(u(b))+68))
	*I(p.Add(a, v(u(b))+36)) = R
	*I(p.Add(a, v(u(b))+32)) = 0
	*J(p.Add(a, v(u(b))+24)) = O
	*I(p.Add(a, v(u(b))+40)) = t + -1
h:
	U = Fn17593(m, b+24, b+88)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto i
	}
	e = b + 24
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if Z == 0 {
		goto j
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	Fn9058(m, aa)
	a = m.M
j:
	x = *I(p.Add(a, v(u(e))+4))
	if x == 0 {
		goto k
	}
	Fn9018(m, x, 1)
	a = m.M
k:
	y = Fn17594(m, b+88)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4)))
	z = *I(p.Add(a, v(u(l0))+20))
	if z != 0 {
		A = z
		goto l
	}
	f = Fn9012(m, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = f
	*I(p.Add(a, v(u(l0))+24)) = f
	A = f
l:
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = r
	*J(p.Add(a, v(u(b))+24)) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 120, 8))) = base.I64_extend_i32_u(ad - ac)
	if y != 0 {
		goto m
	}
	B = 10036784
n:
	*I(p.Add(a, v(u(b))+112)) = B
	Fn17600(m, b+24, b+112, A)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = base.AtomicLoad32_8u(m, i(0), i(17903424))
	if ag&1 != 0 {
		goto c
	}
	ah = Fn8947(m, 17903424)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		goto c
	}
	aj = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17903416, 8))) = 11
	*I(p.Add(a, k[19])) = 10738666
	Fn8949(m, 17903424)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
c:
	al = 0
	am = *I(p.Add(a, base.MemoryEA(m, 0, 17903408, 4)))
	*I(p.Add(a, v(u(b))+8)) = am
	aE = *J(p.Add(a, base.MemoryEA(m, 0, 17903416, 8)))
	*J(p.Add(a, v(u(b))+16)) = aE
	C = *I(p.Add(a, v(u(l0))+20))
	if C != 0 {
		D = C
		goto o
	}
	g = Fn9012(m, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+20)) = g
	*I(p.Add(a, v(u(l0))+24)) = g
	D = g
o:
	ao = Fn17708(m, l1, b+8, b+24, D)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto d
	}
	ay = Fn17561(m, b+24)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto p
	}
	l = b + 56
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	if aA == 0 {
		goto q
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	Fn9058(m, aB)
	a = m.M
q:
	H = *I(p.Add(a, v(u(l))+4))
	if H == 0 {
		goto r
	}
	Fn9018(m, H, 1)
	a = m.M
r:
	K = b + 88
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	Fn9058(m, aC)
	a = m.M
	L = *I(p.Add(a, v(u(K))+4))
	if L == 0 {
		goto s
	}
	Fn9018(m, L, 1)
	a = m.M
s:
	m.G0 = b + 128
	return
e:
	aw = i(m.ExcTag)
	aH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	F = b + 88
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	Fn9058(m, ax)
	a = m.M
	G = *I(p.Add(a, v(u(F))+4))
	if G == 0 {
		goto t
	}
	Fn9018(m, G, 1)
	a = m.M
t:
	{
		m.ExcTag = u(aw)
		m.ExcVals[0] = v(aH)
		m.ExcPending = 1
	}
p:
	return
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 4))) = 0
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = o
	*J(p.Add(a, v(u(b))+56)) = o
	Fn17595(m, b+56, c, s-c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto e
	}
	goto g
a:
	at = i(m.ExcTag)
	aG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	h = b + 56
	au = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	if au == 0 {
		goto u
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	Fn9058(m, av)
	a = m.M
u:
	E = *I(p.Add(a, v(u(h))+4))
	if E == 0 {
		goto v
	}
	Fn9018(m, E, 1)
	a = m.M
v:
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(aG)
		m.ExcPending = 1
	}
	goto e
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = 0
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = q
	*J(p.Add(a, v(u(b))+24)) = q
	S = Fn17592(m, b+24, b+56)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto h
i:
	W = i(m.ExcTag)
	aD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	d = b + 24
	X = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if X == 0 {
		goto w
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	Fn9058(m, Y)
	a = m.M
w:
	w = *I(p.Add(a, v(u(d))+4))
	if w == 0 {
		goto x
	}
	Fn9018(m, w, 1)
	a = m.M
x:
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(aD)
		m.ExcPending = 1
	}
	goto a
m:
	B = y
	goto n
d:
	aq = i(m.ExcTag)
	aF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ar = Fn17561(m, b+24)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(aF)
		m.ExcPending = 1
	}
	goto a
}
func Fn24921(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, R, T, e, f, g, U, h, V, W, X j
	var Y, b, Z, d, aa, w, c, ab, ac, x, ad, ae, l, y, n, af i
	var z, ag, ah, ai, A, aj, ak, al, am, an, ao, ap, o, aq, ar, B i
	var q, as, at, C, D, au, av, aw, E, r, ax, F, G, ay, az, aA i
	var aB, aC, aD, aE, aF, K, s, aG, L, aH, aI, aJ, aK, aL, aM, N i
	var aN, O, aO, aP, P, aQ, Q i
	_, _, _, _, _, _, _, _ = ah, al, an, aC, aE, aH, aK, aO
	t = 0
	Y = m.G0
	b = Y - 96
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8))) = 1099511627776
	*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = t
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(Z+-96)), 0, 4)))
	R = j(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 29, 1))))
	T = *J(p.Add(a, v(u(d))+8))
	aa = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 30, 2))))
	w = aa & 4096
	if w != 0 {
		goto e
	}
	e = T
f:
	if e == 0 {
		goto b
	}
	c = base.I32_wrap_i64(e)
	if c < 1 {
		l = d
		y = w
		n = 0
		goto g
	}
	Fn17613(m, b+56, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *I(p.Add(a, v(u(l0))+40))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(ac+-96)), 0, 4)))
	ad = i(*H(p.Add(a, base.MemoryEA(m, v(u(x)), 30, 2))))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4)))
	l = x
	y = ad & 4096
	n = ae
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4))) = n + c
	if c == 0 {
		goto b
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 4)))
	if y != 0 {
		goto h
	}
	z = af
i:
	base.MemoryCopy(m, n, z, c)
b:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	if ag == 0 {
		goto j
	}
	ah = Fn17593(m, l2, b+56)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
k:
	D = Fn17594(m, b+56)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4)))
	E = *I(p.Add(a, v(u(l0))+20))
	if E != 0 {
		F = E
		goto l
	}
	r = Fn9012(m, 1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = r
	*I(p.Add(a, v(u(l0))+24)) = r
	F = r
l:
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = h
	*J(p.Add(a, v(u(b))+24)) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8))) = base.I64_extend_i32_u(aw - av)
	if D != 0 {
		goto m
	}
	G = 10036784
n:
	*I(p.Add(a, v(u(b))+80)) = G
	Fn17600(m, b+24, b+80, F)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = base.AtomicLoad32_8u(m, i(0), i(17903448))
	if az&1 != 0 {
		goto c
	}
	aA = Fn8947(m, 17903448)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		goto c
	}
	aC = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17903440, 8))) = 9
	*I(p.Add(a, k[20])) = 10738678
	Fn8949(m, 17903448)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
c:
	aE = 0
	aF = *I(p.Add(a, base.MemoryEA(m, 0, 17903432, 4)))
	*I(p.Add(a, v(u(b))+8)) = aF
	V = *J(p.Add(a, base.MemoryEA(m, 0, 17903440, 8)))
	*J(p.Add(a, v(u(b))+16)) = V
	K = *I(p.Add(a, v(u(l0))+20))
	if K != 0 {
		L = K
		goto o
	}
	s = Fn9012(m, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+20)) = s
	*I(p.Add(a, v(u(l0))+24)) = s
	L = s
o:
	aH = Fn17708(m, l1, b+8, b+24, L)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto d
	}
	aO = Fn17561(m, b+24)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto p
	}
	P = b + 56
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	Fn9058(m, aQ)
	a = m.M
	Q = *I(p.Add(a, v(u(P))+4))
	if Q == 0 {
		goto q
	}
	Fn9018(m, Q, 1)
	a = m.M
q:
	m.G0 = b + 96
	return
a:
	aM = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	N = b + 56
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	Fn9058(m, aN)
	a = m.M
	O = *I(p.Add(a, v(u(N))+4))
	if O == 0 {
		goto r
	}
	Fn9018(m, O, 1)
	a = m.M
r:
	{
		m.ExcTag = u(aM)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
p:
	return
e:
	e = 21 - R
	goto f
h:
	z = l + 8
	goto i
j:
	A = *I(p.Add(a, v(u(l0))+40))
	aj = *I(p.Add(a, v(u(l0))+36))
	if A != aj {
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = 0
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = f
	*J(p.Add(a, v(u(b))+24)) = f
t:
	an = Fn17593(m, b+24, b+56)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto u
	}
	q = b + 24
	as = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	if as == 0 {
		goto v
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	Fn9058(m, at)
	a = m.M
v:
	C = *I(p.Add(a, v(u(q))+4))
	if C == 0 {
		goto w
	}
	Fn9018(m, C, 1)
	a = m.M
w:
	goto k
s:
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = 0
	*J(p.Add(a, v(u(b))+24)) = g
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(A+-96)), 0, 4)))
	al = Fn17592(m, b+24, ak+76)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto t
u:
	ap = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	o = b + 24
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	if aq == 0 {
		goto x
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	Fn9058(m, ar)
	a = m.M
x:
	B = *I(p.Add(a, v(u(o))+4))
	if B == 0 {
		goto y
	}
	Fn9018(m, B, 1)
	a = m.M
y:
	{
		m.ExcTag = u(ap)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
	goto a
m:
	G = D
	goto n
d:
	aJ = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aK = Fn17561(m, b+24)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	{
		m.ExcTag = u(aJ)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
	goto a
}
func Fn25288(m *base.Module, l0 int32) {
	a := m.M
	var D, e, o, P, Q, E, R, k, S, q, T, U, V, c, W, f i
	var X, Y, F, G, Z, aa, ab, ac, l, ad, r, ae, K, L, af, ag i
	var n, ah, s, ai, aj, ak, d, g, al, am, an, ao, ap, aq, ar, as i
	var at, au, av, t, aw, ax i
	var w, x, N, y, z, A, O, C j
	D = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	o = Fn25273(m, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 120, 4)))
	if E != 0 {
		goto d
	}
	l = o
e:
	ad = *I(p.Add(a, v(u(l0))+12))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 4, 4)))
	if r == 0 {
		goto b
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 432, 4)))
	if ae != 1 {
		goto b
	}
	K = *I(p.Add(a, v(u(l0))+4))
	L = *I(p.Add(a, v(u(r))+120))
	if L == 0 {
		goto f
	}
	af = *I(p.Add(a, u(e)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 12, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	s = *I(p.Add(a, v(u(n))+4))
	if u(ah-s) < 136 {
		goto g
	}
	*I(p.Add(a, v(u(n))+4)) = s + 136
	d = s
h:
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))) = b(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 4))) = g
	z = -4436860832214679552
	*J(p.Add(a, v(u(d))+88)) = z
	A = 0
	*J(p.Add(a, v(u(d))+80)) = A
	*J(p.Add(a, v(u(d))+72)) = z
	*J(p.Add(a, v(u(d))+64)) = z
	O = -4616189618054758400
	*J(p.Add(a, v(u(d))+56)) = O
	*I(p.Add(a, v(u(d))+48)) = g
	*J(p.Add(a, v(u(d))+40)) = A
	C = 1
	*J(p.Add(a, v(u(d))+32)) = C
	*J(p.Add(a, v(u(d))+24)) = C
	*J(p.Add(a, v(u(d))+16)) = O
	*J(p.Add(a, v(u(d))+4)) = A
	al = 255
	*B(p.Add(a, v(u(d))+3)) = b(al)
	*I(p.Add(a, v(u(d))+104)) = g
	*H(p.Add(a, base.MemoryEA(m, v(u(d+108)), 0, 2))) = h(g)
	am = i(*B(p.Add(a, v(u(d))+2)))
	an = am & 252
	*B(p.Add(a, v(u(d))+2)) = b(an)
	*I(p.Add(a, v(u(d))+96)) = ag
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 120, 8))) = C
	*I(p.Add(a, v(u(d))+100)) = L
	*I(p.Add(a, v(u(d))+104)) = l
	ao = 23
	*B(p.Add(a, u(d))) = b(ao)
	t = d
c:
	aw = Fn25282(m, l0, t)
	a = m.M
	ax = m.ExcPending
	if ax == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 616, 4))) = aw
		return
	}
a:
	return
d:
	R = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	q = *I(p.Add(a, v(u(k))+4))
	if u(S-q) < 136 {
		goto i
	}
	*I(p.Add(a, v(u(k))+4)) = q + 136
	c = q
j:
	if c != 0 {
		goto k
	}
	W = i(*B(p.Add(a, base.MemoryEA(m, 0, 2, 1))))
	G = W & -3
l:
	Z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 1))) = b(Z)
	*I(p.Add(a, v(u(c))+100)) = E
	*I(p.Add(a, v(u(c))+96)) = o
	aa = 29
	*B(p.Add(a, u(c))) = b(aa)
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 2, 1))))
	ac = ab&2 | G
	*B(p.Add(a, v(u(c))+2)) = b(ac)
	l = c
	goto e
i:
	T = Fn52150(m, k, 136)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		c = T
		goto j
	}
	m.ExcPending = 0
	m.G0 = D
	Fn8954(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4))) = f
	w = -4436860832214679552
	*J(p.Add(a, v(u(c))+88)) = w
	x = 0
	*J(p.Add(a, v(u(c))+80)) = x
	*J(p.Add(a, v(u(c))+72)) = w
	*J(p.Add(a, v(u(c))+64)) = w
	N = -4616189618054758400
	*J(p.Add(a, v(u(c))+56)) = N
	*I(p.Add(a, v(u(c))+48)) = f
	*J(p.Add(a, v(u(c))+40)) = x
	y = 1
	*J(p.Add(a, v(u(c))+32)) = y
	*J(p.Add(a, v(u(c))+24)) = y
	*J(p.Add(a, v(u(c))+16)) = N
	*J(p.Add(a, v(u(c))+4)) = x
	X = 255
	*B(p.Add(a, v(u(c))+3)) = b(X)
	*I(p.Add(a, v(u(c))+104)) = f
	*H(p.Add(a, base.MemoryEA(m, v(u(c+108)), 0, 2))) = h(f)
	Y = i(*B(p.Add(a, v(u(c))+2)))
	F = Y & -4
	*B(p.Add(a, v(u(c))+2)) = b(F)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = y
	G = F
	goto l
b:
	t = l
	goto c
f:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	aq = *I(p.Add(a, u(e)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 8, 4)))
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 1))))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 4)))
	au = Fn25262(m, K, ap, ar, as, at, 0, l)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	t = au
	goto c
g:
	ai = Fn52150(m, n, 136)
	a = m.M
	aj = m.ExcPending
	if aj == 0 {
		d = ai
		goto h
	}
	m.ExcPending = 0
	m.G0 = D
	Fn8954(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn25482(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var z, L, A, N, g, O, n, P, Q, R, d, o, S, T, U, V i
	var W, k, X, q, Y, Z, aa, c, r, f, C, D, ab, s, t, ac i
	var ad, ae, E, F, af, G, w, K, x i
	var y, e, l j
	z = m.G0
	if l2 == 0 {
		goto b
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 468, 4)))
	if L < 63 {
		goto b
	}
	A = 0
	Fn52178(m, 1473, A, A)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	return 0
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	n = *I(p.Add(a, v(u(g))+4))
	if u(O-n) < 152 {
		goto e
	}
	*I(p.Add(a, v(u(g))+4)) = n + 152
	d = n
f:
	o = 0
	if d == o {
		x = o
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 60, 4))) = 0
	base.MemoryFill(m, d, i(0), i(57))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 8))) = -1
	S = m.G1
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S+384)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+64)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(d+72)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(d+80)), 0, 8))) = y
	V = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(d+88)), 0, 2))) = h(V)
	*I(p.Add(a, v(u(d))+92)) = U
	base.MemoryFill(m, d+104, i(0), i(33))
	if 18 < u(l5) {
		goto d
	}
	if i(base.Ui32(i(505977))>>(uint(l5)%32))&1 == 0 {
		goto d
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l5<<2)), 10758016, 4)))
	*I(p.Add(a, v(u(d))+20)) = W
d:
	k = *I(p.Add(a, v(u(l1))+12))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	q = *I(p.Add(a, v(u(k))+4))
	if u(X-q) < 600 {
		goto g
	}
	*I(p.Add(a, v(u(k))+4)) = q + 600
	c = q
h:
	if c == 0 {
		x = o
		goto c
	}
	r = *I(p.Add(a, v(u(l1))+12))
	f = 0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 8))) = e
	*I(p.Add(a, u(c))) = 10265196
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4))) = f
	*I(p.Add(a, v(u(c))+60)) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4))) = f
	C = 14814388
	*I(p.Add(a, v(u(c))+64)) = C
	*I(p.Add(a, v(u(c))+80)) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+9)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+44)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+50)), 0, 8))) = e
	D = c + 80
	*I(p.Add(a, v(u(c))+76)) = D
	*I(p.Add(a, v(u(c))+68)) = c + 64
	*I(p.Add(a, v(u(c))+84)) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(c+100)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+108)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+114)), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 292, 4))) = f
	*I(p.Add(a, v(u(c))+284)) = f
	*I(p.Add(a, v(u(c))+276)) = f
	*I(p.Add(a, v(u(c))+164)) = c + 160
	*I(p.Add(a, v(u(c))+160)) = f
	*J(p.Add(a, v(u(c))+152)) = e
	*I(p.Add(a, v(u(c))+148)) = c + 144
	*J(p.Add(a, v(u(c))+140)) = e
	*I(p.Add(a, v(u(c))+136)) = c + 132
	*J(p.Add(a, v(u(c))+128)) = e
	*I(p.Add(a, v(u(c))+124)) = r
	*J(p.Add(a, v(u(c))+168)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 4))) = f
	*J(p.Add(a, v(u(c))+200)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 4))) = f
	base.MemoryFill(m, c+224, i(0), i(44))
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 300, 8))) = l
	*I(p.Add(a, v(u(c))+296)) = c + 256
	*J(p.Add(a, base.MemoryEA(m, v(u(c+308)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c+316)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c+322)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 336, 4))) = c + 304
	*I(p.Add(a, v(u(c))+332)) = r
	base.MemoryFill(m, c+340, i(0), i(136))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 490, 8))) = 0
	ab = 256
	*H(p.Add(a, v(u(c))+488)) = h(ab)
	s = 0
	*I(p.Add(a, v(u(c))+484)) = s
	*B(p.Add(a, v(u(c))+480)) = b(s)
	*I(p.Add(a, v(u(c))+476)) = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c+498)), 0, 4))) = s
	base.MemoryFill(m, c+504, i(0), i(64))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 584, 8))) = 0
	*I(p.Add(a, v(u(c))+576)) = 0
	*I(p.Add(a, v(u(c))+572)) = l4
	*I(p.Add(a, v(u(c))+568)) = l3
	*J(p.Add(a, base.MemoryEA(m, v(u(c+591)), 0, 8))) = 4294967296
	if l2 == 0 {
		goto i
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 528, 4)))
	*I(p.Add(a, u(d))) = t
	if t == 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = d
j:
	*I(p.Add(a, v(u(l2))+528)) = d
	*I(p.Add(a, v(u(d))+4)) = l2 + 528
	*I(p.Add(a, v(u(d))+8)) = l2
	Fn25484(m, d, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
i:
	*I(p.Add(a, v(u(c))+524)) = d
	ad = *I(p.Add(a, v(u(d))+12))
	*I(p.Add(a, v(u(c))+520)) = ad
	*I(p.Add(a, v(u(d))+12)) = c
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1016, 4)))
	E = ae + 1
	*I(p.Add(a, v(u(l0))+1016)) = E
	*I(p.Add(a, v(u(c))+372)) = E
	F = *I(p.Add(a, v(u(d))+8))
	if F != 0 {
		goto k
	}
	G = 0
l:
	*I(p.Add(a, v(u(c))+236)) = l0
	*I(p.Add(a, v(u(c))+468)) = G
	w = *I(p.Add(a, v(u(l0))+72))
	*I(p.Add(a, v(u(c))+532)) = w
	K = l0 + 72
	if w == 0 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 536, 4))) = c + 532
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = c
	*I(p.Add(a, v(u(c))+536)) = K
	*I(p.Add(a, v(u(d))+16)) = c
	x = d
c:
	return x
a:
	return 0
e:
	P = Fn52150(m, g, 152)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		d = P
		goto f
	}
	m.ExcPending = 0
	m.G0 = z
	Fn8954(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Y = Fn52150(m, k, 600)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		c = Y
		goto h
	}
	m.ExcPending = 0
	m.G0 = z
	Fn8954(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 468, 4)))
	G = af + 1
	goto l
}
func Fn25821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var ag, c, ah, E, ai, r, aj, s, d, e, f, q, ak, F, al, am i
	var an, t, ao, G, w, ap, aq, ar, as, x, at, H, l, K, au, L i
	var y, av, aw, N, ax, O, ay, P, Q, z, A, az, aA, R, aB, aC i
	var aD, aE, aF, S, aG, T, C, o, D, U, V, W, X, Y, aH, aI i
	var aJ, aK, aL, aM, Z, n, aa, ab, aN, ac, aO, aP, aQ, aR, g, h i
	var k, ad, aS, ae i
	var af, aT j
	_ = aD
	ag = m.G0
	c = ag - 48
	m.G0 = c
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	if ah != 0 {
		goto g
	}
	ae = -1
h:
	m.G0 = c + 48
	return ae
g:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l8)), 4, 4)))
	ai = *I(p.Add(a, u(l8)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	af = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	s = 0
	d = -1
	e = s
	f = s
	q = s
i:
	ak = *I(p.Add(a, v(u(l3))+4))
	F = ak + q*24
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 17, 1))))
	if al != 0 {
		g = d
		h = e
		k = f
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = af
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	an = *I(p.Add(a, u(F)))
	t = an * 40
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(am+t)), 32, 4)))
	*J(p.Add(a, v(u(c))+16)) = af
	G = 0
	w = Fn26021(m, l1, ao, c+16)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	aq = base.B2i32(l6 == -1)
	if l6 == -1 {
		l = G
		goto c
	}
	ar = Fn25818(m, l1, w, l6)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	if ar == 0 {
		g = d
		h = e
		k = f
		goto a
	}
	if l7 == -1 {
		l = G
		goto c
	}
	x = Fn25818(m, l1, w, l7)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if x != 0 {
		l = x
		goto c
	}
	H = 1
	if (e^H)&H == 0 {
		goto e
	}
	l = x
c:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 512, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 516, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	if K == L {
		goto j
	}
	y = K
k:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(av)), 312, 1))) = b(aw)
	N = *I(p.Add(a, u(y)))
	if N != L {
		y = N
		goto k
	}
j:
	ax = *I(p.Add(a, v(u(l1))+36))
	O = ax + t
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	Q = 0
	*B(p.Add(a, v(u(c))+31)) = b(Q)
	if P == Q {
		goto l
	}
	z = P<<3 + -8
	A = ay
m:
	az = *I(p.Add(a, v(u(l1))+8))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(az+aA*12)), 0, 4)))
	*I(p.Add(a, v(u(c))+24)) = c + 31
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = 0
	*I(p.Add(a, v(u(c))+40)) = 14887
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 300, 4)))
	aT = *J(p.Add(a, v(u(c))+40))
	*J(p.Add(a, v(u(c))+8)) = aT
	aD = m.T0[aC].(func(*base.Module, i, i, i, i) i)(m, R, c+8, 1, c+24)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	aF = i(*B(p.Add(a, v(u(c))+31)))
	S = aq & aF
	if S != 0 {
		goto n
	}
	if z != 0 {
		z = z + -8
		A = A + 8
		goto m
	}
n:
	if S != 0 {
		g = d
		h = e
		k = f
		goto a
	}
l:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 520, 4)))
	if aG == 0 {
		g = d
		h = e
		k = f
		goto a
	}
	T = 0
	C = 1
	o = T
	D = T
o:
	U = C
	V = l0 + 512
p:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	X = U + -1
	if X != 0 {
		U = X
		V = W
		goto p
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 312, 1))))
	if aH != 0 {
		goto f
	}
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj+o)), 0, 1))))
	if aI != 0 {
		goto f
	}
	aJ = *I(p.Add(a, v(u(Y))+308))
	aK = Fn25818(m, l1, w, aJ)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	if aK != 0 {
		goto q
	}
f:
	aM = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(r+o)), 0, 1))) = b(aM)
	n = D
r:
	aa = 1
	ab = o + aa
	aN = *I(p.Add(a, v(u(l0))+520))
	if u(ab) < u(aN) {
		C = C + aa
		o = ab
		D = n
		goto o
	}
	if n == 0 {
		g = d
		h = e
		k = f
		goto a
	}
	if d == -1 {
		goto d
	}
	if e&(l^1) != 0 {
		goto e
	}
	if l&(e^1) != 0 {
		goto d
	}
	if n < f {
		g = d
		h = e
		k = f
		goto a
	}
	if f < n {
		goto d
	}
	ac = *I(p.Add(a, v(u(l1))+36))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(ac+t)), 4, 4)))
	aP = *I(p.Add(a, v(u(l3))+4))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP+d*24)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(ac+aQ*40)), 4, 4)))
	if u(aR) <= u(aO) {
		g = d
		h = e
		k = f
		goto a
	}
d:
	if E == 0 {
		goto s
	}
	base.MemoryCopy(m, ai, r, E)
s:
	g = q
	h = l
	k = n
a:
	ad = q + 1
	aS = *I(p.Add(a, v(u(l3))+8))
	if u(ad) < u(aS) {
		d = g
		e = h
		f = k
		q = ad
		goto i
	}
	ae = g
	goto h
b:
	return 0
e:
	g = d
	h = 1
	k = f
	goto a
q:
	Z = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(r+o)), 0, 1))) = b(Z)
	n = D + Z
	goto r
}
func Fn25958(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, b, K, f, L, g, h, k, l, N, n, O, P, o, Q, q i
	var R, S, r, T, s, U, V, t, w, x, W, y, X, Y, z, Z i
	var A, aa, ab, ac, ad, B, ae, d, C, af, D, E, ag, e, F, ah i
	var G i
	var c, ai, aj, ak, al, am j
	_, _ = ac, ad
	H = m.G0
	b = H - 176
	m.G0 = b
	base.MemoryCopy(m, b, l0, i(40))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	f = *I(p.Add(a, v(u(l0))+40))
	c = 0
	*J(p.Add(a, v(u(l0))+40)) = c
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	g = *I(p.Add(a, v(u(l0))+56))
	*J(p.Add(a, v(u(l0))+56)) = c
	h = l0 + 48
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, u(h))) = c
	k = l0 + 64
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, u(k))) = c
	*I(p.Add(a, v(u(l0))+40)) = f
	*I(p.Add(a, v(u(l0))+56)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = K
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = ai
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = L
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = aj
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4))) = l
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	*J(p.Add(a, v(u(l0))+72)) = c
	*I(p.Add(a, v(u(l0))+72)) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = N
	n = l0 + 80
	O = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 4))) = O
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 84, 4))) = P
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4))) = o
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	*J(p.Add(a, v(u(l0))+88)) = c
	*I(p.Add(a, v(u(l0))+88)) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4))) = Q
	q = l0 + 96
	R = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4))) = R
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4))) = S
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4))) = r
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	*J(p.Add(a, v(u(l0))+104)) = c
	*I(p.Add(a, v(u(l0))+104)) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = T
	s = l0 + 112
	U = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 4))) = U
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 116, 4))) = V
	t = 136
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(l0+t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+t)), 0, 8))) = ak
	w = 128
	al = *J(p.Add(a, base.MemoryEA(m, v(u(l0+w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+w)), 0, 8))) = al
	am = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 120, 8))) = am
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4))) = x
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	*J(p.Add(a, v(u(l0))+144)) = c
	*I(p.Add(a, v(u(l0))+144)) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 148, 4))) = W
	y = l0 + 152
	X = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 152, 4))) = X
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4))) = Y
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 4))) = z
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	*J(p.Add(a, v(u(l0))+160)) = c
	*I(p.Add(a, v(u(l0))+160)) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4))) = Z
	A = l0 + 168
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4))) = aa
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 172, 4))) = ab
	ac = Fn25959(m, l0, l1)
	a = m.M
	ad = Fn25959(m, l1, b)
	a = m.M
	B = *I(p.Add(a, v(u(b))+112))
	if B == 0 {
	} else {
		ae = *I(p.Add(a, v(u(b))+108))
		d = ae + 8
		C = B
		for {
			af = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			if af == 0 {
			} else {
				*I(p.Add(a, u(d))) = 0
			}
			D = C + -1
			if D != 0 {
				d = d + 32
				C = D
				continue
			}
			break
			break
		}
	}
	E = *I(p.Add(a, v(u(b))+96))
	if E == 0 {
	} else {
		ag = *I(p.Add(a, v(u(b))+92))
		e = ag + 8
		F = E
		for {
			ah = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			if ah == 0 {
			} else {
				*I(p.Add(a, u(e))) = 0
			}
			G = F + -1
			if G != 0 {
				e = e + 32
				F = G
				continue
			}
			break
			break
		}
	}
	m.G0 = b + 176
	return
}
func Fn28182(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, e, T, t, w, d, c, n, U, V, W, x, X, Y, Z, aa i
	var ab, ac, ad, ae, af, f, g, ag, y, ah, ai, z, aj, ak, al, am i
	var an, ao, ap, A, aq, ar, C, o, as, D, E, F, h, at, au, av i
	var aw, ax, ay, az, aA, aB, aC, q, r, l, G, s, aD, K, aE, L i
	var N, aF, aG, aH, aI, aJ, aK, aL, aM, O, P, aN, aO, aP, aQ, Q i
	var aR, aS, R i
	var aT, aU, aV j
	S = m.G0
	e = S - 16
	m.G0 = e
	T = m.G1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if w == 0 {
		goto f
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(T+384)), 0, 4)))
	c = w
	n = t + 4
m:
	if l2 == 0 {
		goto n
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4)))
	if U == 0 {
		goto a
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 1))))
	if V&1 != 0 {
		goto a
	}
n:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(W+i(u(x)>>3))), 0, 1))))
	if i(u(X)>>(uint(x&7)%32))&1 == 0 {
		goto a
	}
	Y = i(*B(p.Add(a, v(u(c))+100)))
	if Y&16 != 0 {
		goto o
	}
	Z = *I(p.Add(a, u(c)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 376, 4)))
	ab = m.T0[aa].(func(*base.Module, i) i)(m, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	if ab == 0 {
		goto d
	}
o:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4)))
	if ad == 0 {
		goto d
	}
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 1))))
	if ae&1 != 0 {
		goto d
	}
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 1))))
	if af != 1 {
		goto p
	}
	f = c + 180
	g = c + 160
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))))
	if ag != 1 {
		goto q
	}
	y = 0
	*I(p.Add(a, v(u(f))+12)) = y
	*B(p.Add(a, v(u(f))+16)) = b(y)
	ah = *I(p.Add(a, u(f)))
	Fn9058(m, ah)
	a = m.M
	*J(p.Add(a, u(f))) = 0
q:
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*J(p.Add(a, v(u(f))+8)) = aT
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 1))))
	*B(p.Add(a, v(u(f))+16)) = b(ai)
	aU = *J(p.Add(a, u(g)))
	*J(p.Add(a, u(f))) = aU
	z = 0
	*I(p.Add(a, v(u(g))+12)) = z
	*B(p.Add(a, v(u(g))+16)) = b(z)
	*J(p.Add(a, u(g))) = 0
	aj = 0
	*B(p.Add(a, v(u(c))+200)) = b(aj)
p:
	ak = 1
	*B(p.Add(a, v(u(c))+200)) = b(ak)
d:
	al = *I(p.Add(a, u(c)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 168, 4)))
	an = m.T0[am].(func(*base.Module, i) i)(m, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	if an != 7 {
		goto b
	}
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1768, 1))))
	if ap != 0 {
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 6224, 4)))
	if A == 2 {
		goto g
	}
	if A == 64 {
		goto g
	}
	aq = *I(p.Add(a, v(u(d))+1180))
	if aq == 0 {
		goto b
	}
	ar = i(*B(p.Add(a, v(u(d))+1784)))
	if ar&1 == 0 {
		goto b
	}
g:
	C = *I(p.Add(a, v(u(d))+1024))
	if C != 0 {
		goto r
	}
b:
	o = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))) = b(o)
	*I(p.Add(a, v(u(e))+4)) = 10830716
	*I(p.Add(a, v(u(e))+8)) = o
	h = o
h:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	av = Fn13080(m, au, c, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto e
	}
	ax = i(*B(p.Add(a, v(u(e))+12)))
	if ax != 1 {
		goto s
	}
	ay = *I(p.Add(a, u(c)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 148, 4)))
	m.T0[az].(func(*base.Module, i))(m, c)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto e
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1756, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 52, 4)))
	q = 1048
	r = 0
	l = -40
t:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(k[21]))), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(k[22]))), 0, 4)))
	if q < s {
		goto i
	}
	if G+s <= q {
		goto i
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 4, 4)))
	K = 2
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD+(q-s)<<(uint(K)%32)+r<<(uint(K)%32))), 0, 4)))
	N = aE
u:
	aF = *I(p.Add(a, v(u(c))+40))
	*I(p.Add(a, u(e))) = aF
	Fn25222(m, d, 1, 1048, N, e)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto e
	}
j:
	if l3 == 0 {
		goto v
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	O = i(*H(p.Add(a, v(u(c))+104)))
	P = aM + i(u(O)>>3)
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	aO = i(j(aN) | j(i(1)<<(uint(O&7)%32)))
	*B(p.Add(a, u(P))) = b(aO)
v:
	if h == 0 {
		goto a
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 6944, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 4, 4)))
	*I(p.Add(a, v(u(d))+v(k[23]))) = aQ
a:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if Q == 0 {
		goto f
	}
	c = Q
	n = n + 4
	goto m
k:
	m.G0 = e + 16
	return R
f:
	R = 0
	goto k
w:
	if h == 0 {
		goto x
	}
	aR = *I(p.Add(a, v(u(d))+v(k[23])))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 4, 4)))
	*I(p.Add(a, v(u(d))+v(k[23]))) = aS
x:
	R = 1
	goto k
c:
	return 0
r:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 52, 4)))
	D = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))) = b(D)
	*I(p.Add(a, v(u(e))+4)) = 10830716
	*I(p.Add(a, v(u(e))+8)) = D
	E = as & 67108864
	if E == 0 {
		h = i(u(E) >> 26)
		goto h
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 6944, 4)))
	if F == 0 {
		goto y
	}
	*I(p.Add(a, v(u(e))+8)) = F
y:
	*I(p.Add(a, v(u(d))+v(k[23]))) = e + 4
	h = 1
	goto h
s:
	if av == 0 {
		goto j
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8964, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 72, 4)))
	if aL == 3 {
		goto w
	}
	goto j
e:
	aH = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	if h == 0 {
		goto z
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 6944, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 4, 4)))
	*I(p.Add(a, v(u(d))+v(k[23]))) = aJ
z:
	{
		m.ExcTag = u(aH)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
	goto c
l:
	N = 433701
	goto u
i:
	L = l + 4
	if L != 0 {
		r = G + r
		l = L
		goto t
	}
	goto l
	goto l
}
func Fn28619(m *base.Module, l0 int32) int32 {
	a := m.M
	var O, c, q, P, Q, R, S, t, T, U, w, x, y, r, e, z i
	var V, W, X, Y, A, Z, aa, C, ab, D, ac, g, E, ad, ae, af i
	var h, F, j, G, ag, l, ah, s, ai, aj, ak, al, am, an, H, ao i
	var ap, aq, n, J, ar, d, K, f, L, N, as, at, au, av, aw, ax i
	var o i
	_, _ = at, au
	O = m.G0
	c = O - 592
	m.G0 = c
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 780, 4)))
	if q != 0 {
		goto g
	}
	P = *I(p.Add(a, base.MemoryEA(m, 0, 18366156, 4)))
	Q = Fn52209(m, P, 1050896, 16)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	h = Q
h:
	*I(p.Add(a, v(u(l0))+780)) = h
	if h == 0 {
		goto d
	}
	F = h
i:
	j = *I(p.Add(a, base.MemoryEA(m, 0, 18390044, 4)))
	base.MemoryFill(m, c+80, i(0), i(196))
	G = Fn52009(m, F, 32, 16, c+80)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+644)) = G
	if G != 0 {
		goto j
	}
	*I(p.Add(a, k[24])) = j
k:
	H = *I(p.Add(a, v(u(l0))+776))
	if H == 0 {
		goto l
	}
	ao = *I(p.Add(a, v(u(l0))+780))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = ao
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = H
	ap = *I(p.Add(a, k[25]))
	Fn28603(m, l0, 2019, 1081172, ap, c+16)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
d:
	o = 1
b:
	m.G0 = c + 592
	return o
g:
	S = Fn9471(m, q, 253162)
	a = m.M
	if S != 0 {
		F = q
		goto i
	}
	t = 0
	T = Fn9274(m, t, 9359917)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto m
	}
	g = 1050896
c:
	E = *I(p.Add(a, v(u(l0))+780))
	if E == 0 {
		goto n
	}
	Fn9058(m, E)
	a = m.M
n:
	ad = *I(p.Add(a, base.MemoryEA(m, 0, 18366156, 4)))
	ae = Fn52209(m, ad, g, 16)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		h = ae
		goto h
	}
a:
	return 0
m:
	w = *I(p.Add(a, base.MemoryEA(m, 0, 17643488, 4)))
	if w != 0 {
		y = w
		goto o
	}
	x = 17643464
	*I(p.Add(a, k[26])) = x
	y = x
o:
	r = Fn9267(m, 14, y)
	a = m.M
	if r == 0 {
		g = t
		goto c
	}
	e = 10836104
	z = 1045579
p:
	V = *I(p.Add(a, base.MemoryEA(m, 112, 15078284, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 32, 4)))
	X = m.T0[W].(func(*base.Module, i, i, i) i)(m, 15078284, z, r)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto q
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e+-4)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if u(Z) < 2 {
		g = A
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = A
	Fn52179(m, 1105, 83082, 0, c+48)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
r:
	D = 1050896
	*I(p.Add(a, v(u(c))+32)) = D
	Fn52179(m, 1105, 1397548, 0, c+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	g = D
	goto c
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = r
	Fn52179(m, 1105, 1397792, 0, c+64)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto r
q:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e+4)), 0, 4)))
	if C != 0 {
		e = e + 12
		z = C
		goto p
	}
	goto s
j:
	base.MemoryFill(m, c+80, i(0), i(196))
	l = Fn52008(m, 326505, 16, c+80)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+644))
	if l == 0 {
		goto t
	}
	if s == l {
		goto e
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	ak = Fn9471(m, ai, aj)
	a = m.M
	if ak == 0 {
		goto e
	}
	al = 0
	*I(p.Add(a, k[24])) = j
	o = al
	goto b
t:
	an = 0
	*I(p.Add(a, k[24])) = j
	if s != 0 {
		o = an
		goto b
	}
	goto k
e:
	am = 0
	*I(p.Add(a, k[24])) = j
	*I(p.Add(a, v(u(l0))+644)) = l
	o = am
	goto b
l:
	n = c + 80
	J = 0
	ar = m.G0
	d = ar - 16
	m.G0 = d
	K = *I(p.Add(a, k[24]))
	if K == J {
		goto u
	}
	f = J
v:
	L = n + f
	if f == 511 {
		goto w
	}
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(K+f)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))) = b(N)
	if N != 0 {
		f = f + 1
		goto v
	}
f:
	au = Fn52068(m, n, n, 0)
	a = m.M
	m.G0 = d + 16
	av = *I(p.Add(a, v(u(l0))+780))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = av
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = c + 80
	aw = *I(p.Add(a, k[25]))
	Fn28603(m, l0, 2019, 1081172, aw, c)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto d
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = 0
	*I(p.Add(a, v(u(d))+4)) = 1089362
	*I(p.Add(a, u(d))) = 1089853
	at = Fn52296(m, n, 388203, d)
	a = m.M
	goto f
w:
	as = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))) = b(as)
	goto f
}
func Fn28908(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var x, K, ai, c, aj, ak, y, L, al, am, l, z, h, n, an, ao i
	var A, o, N, O, ap, C, P, aq, ar, Q, q, as, at, R, au, av i
	var aw, D, ax, ay, az, aA, r, aB, E, aC, S, T, F, f, U, V i
	var aD, aE, d, aF, W, s, G, aG, X, aH, aI, aJ, aK, aL, aM, aN i
	var aO, e, H, aP, aQ, Y, Z, t, aa, ab, aR, aS, aT, aU, k, ac i
	var aV, aW, ad, aX, ae, af, aY, aZ, ag, a0, a1, a2, a3, a4, a5, a6 i
	var a7, a8, g, a9, ba, w i
	var ah, bb, bc j
	_, _, _ = aB, aQ, aW
	x = l4
	K = l5
	ai = m.G0
	c = ai - 80
	m.G0 = c
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	ak = *I(p.Add(a, v(u(l1))+4))
	if ak < 0 {
		goto i
	}
	y = l1 + 8
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = y
	L = y + l2<<2
	*I(p.Add(a, v(u(c))+72)) = L
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	if al != 0 {
		goto k
	}
	am = m.G0
	l = am - 16
	m.G0 = l
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c+76)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4)))
	if z == h {
		o = z
		goto f
	}
	n = z
l:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	if ao == 5 {
		o = n
		goto f
	}
	A = n + 4
	if A != h {
		n = A
		goto l
	}
	o = A
f:
	if o != h {
		goto m
	}
	q = 0
c:
	m.G0 = l + 16
	if q == 0 {
		goto n
	}
	as = i(*B(p.Add(a, v(u(l0))+24)))
	if as != 1 {
		goto o
	}
k:
	at = *I(p.Add(a, u(l0)))
	D = at
p:
	if D != 0 {
		goto q
	}
	w = 1
d:
	m.G0 = c + 80
	return w
i:
	y = aj
	goto j
b:
	a9 = *I(p.Add(a, v(u(c))+4))
	if -1 < a9 {
		w = g
		goto d
	}
	ba = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, ba)
	a = m.M
	w = g
	goto d
n:
	a6 = 0
	*B(p.Add(a, v(u(c))+10)) = b(a6)
	*B(p.Add(a, v(u(c))+9)) = b(K)
	*B(p.Add(a, v(u(c))+8)) = b(x)
	*I(p.Add(a, v(u(c))+4)) = l3
	*I(p.Add(a, u(c))) = L
	a7 = Fn28910(m, l0, c+76, c)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	w = a7
	goto d
o:
	R = Fn28850(m, l0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = 1
	*B(p.Add(a, v(u(l0))+24)) = b(av)
	*I(p.Add(a, u(l0))) = R
	aw = 0
	*B(p.Add(a, v(u(l0))+4)) = b(aw)
	D = R
	goto p
m:
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 15, 1))) = b(x)
	N = 0
	O = o + 4
	if O == h {
		q = N
		goto c
	}
	ap = i(*B(p.Add(a, v(u(l))+15)))
	C = O
r:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if aq == 5 {
		goto g
	}
	if ap&1 == 0 {
		goto s
	}
	ar = Fn28989(m, P)
	a = m.M
	if ar != 0 {
		goto g
	}
s:
	Q = C + 4
	if Q != h {
		C = Q
		goto r
	}
	q = N
	goto c
g:
	q = 1
	goto c
a:
	return 0
q:
	ah = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 8))) = ah
	*J(p.Add(a, v(u(c))+4)) = ah
	ax = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, u(c))) = ax
	ay = Fn28904(m, D, l1, l2, c, x, K)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto e
	}
	if ay != 0 {
		g = 1
		goto b
	}
	aA = *I(p.Add(a, v(u(c))+8))
	r = *I(p.Add(a, v(u(c))+4))
	aB = base.B2i32(r < 0)
	if r < 0 {
		goto t
	}
	E = c + 8
u:
	aC = *I(p.Add(a, v(u(c))+12))
	if r < 0 {
		goto v
	}
	S = r
w:
	T = E + S<<2
	F = l3 + 8
	f = E
h:
	U = base.B2i32(f != T)
	if f == T {
		g = U
		goto b
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 24, 4)))
	d = m.T0[aE].(func(*base.Module, i) i)(m, V)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto e
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	s = *I(p.Add(a, v(u(l3))+4))
	if s < 0 {
		goto x
	}
	G = s
y:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	if -1 < s {
		goto z
	}
	X = aG
A:
	if G != X {
		e = s
		H = W
		goto B
	}
	aH = Fn28909(m, l3, G<<1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto C
	}
	if aH != 0 {
		goto D
	}
	aN = *I(p.Add(a, v(u(l3))+12))
	aO = *I(p.Add(a, v(u(l3))+4))
	e = aO
	H = aN
B:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	aQ = base.B2i32(e < 0)
	if e < 0 {
		goto E
	}
	Y = F
F:
	if e < 0 {
		goto G
	}
	Z = e
H:
	t = Y + Z<<5
	if e < 0 {
		goto I
	}
	aa = e + 1
	*I(p.Add(a, v(u(l3))+4)) = aa
	ab = aa
J:
	aR = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 1))) = b(aR)
	aS = 0
	*B(p.Add(a, v(u(t))+4)) = b(aS)
	*I(p.Add(a, u(t))) = d
	if d != 0 {
		k = ab
		goto K
	}
	aT = 1
	*B(p.Add(a, v(u(t))+4)) = b(aT)
	aU = *I(p.Add(a, v(u(l3))+4))
	k = aU
K:
	ac = f + 4
	aV = *I(p.Add(a, v(u(l3))+8))
	aW = base.B2i32(k < 0)
	if k < 0 {
		goto L
	}
	ad = F
M:
	aX = *I(p.Add(a, v(u(l3))+12))
	if k < 0 {
		goto N
	}
	ae = k
O:
	af = ad + ae<<5
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(af+-8)), 0, 1))))
	if aY != 1 {
		f = ac
		goto h
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(af+-32)), 0, 4)))
	if aZ != 0 {
		f = ac
		goto h
	}
	g = U
	goto b
e:
	a3 = i(m.ExcTag)
	bc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if -1 < a4 {
		goto P
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	Fn9058(m, a5)
	a = m.M
P:
	{
		m.ExcTag = u(a3)
		m.ExcVals[0] = v(bc)
		m.ExcPending = 1
	}
	goto a
t:
	E = aA
	goto u
v:
	S = aC
	goto w
D:
	ag = 1
	if d == 0 {
		g = ag
		goto b
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 4, 4)))
	m.T0[a1].(func(*base.Module, i))(m, d)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	g = ag
	goto b
x:
	G = W
	goto y
z:
	X = 16
	goto A
C:
	aJ = i(m.ExcTag)
	bb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if d == 0 {
		goto Q
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 4, 4)))
	m.T0[aL].(func(*base.Module, i))(m, d)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
Q:
	{
		m.ExcTag = u(aJ)
		m.ExcVals[0] = v(bb)
		m.ExcPending = 1
	}
	goto e
E:
	Y = aP
	goto F
G:
	Z = H
	goto H
I:
	*I(p.Add(a, v(u(l3))+12)) = H + 1
	ab = e
	goto J
L:
	ad = aV
	goto M
N:
	ae = aX
	goto O
	goto a
}
func Fn28919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int64 {
	a := m.M
	var db, c, dc, dd, de, df, dg, dh, di, bf, dj, dk, bg, O, dl, dm i
	var dn, bh, P, X, do, bi, Q, Y, ao, Z, ap, bj, r, R, E, l i
	var bk, bl, bm, aq, bn, bo, bp, dp, ar, aa, bq, as, ab, at, ac, dq i
	var br, au, av, ad, aw, ax, ae, dr, bs, bt, ay, s, w, bu, az, bv i
	var aA, aB, bw, ds, bx, F, af, ag, aC, by, dt, aD, bz, aE, du, bA i
	var aF, dv, bB, H, bC, bD, aG, bE, bF, dw, bG, dx, dy, dz, dA, dB i
	var dC, dD, dE, dF, bH, bI, dG, dH, dI, aH, e, x, bJ, dJ, bK, bL i
	var G, aI, o, g, dK, bM, dL, bN, y, f, bO, S, dM, h, bP, aJ i
	var n, bQ, bR, aK, bS, aL, bT, aM, dN, dO, bU, bV, bW, bX, bY, dP i
	var z, bZ, t, b0, aN, b1, aO, dQ, b2, b3, b4, dR, b5, T, b6, dS i
	var aP, aQ, dT, A, b7, aR, b8, b9, ca, cb, cc, cd, ce, aS, K, ah i
	var dU, cf, cg, ch, dV, aT, ci, cj, ck, cl, V, dW, aU, ai, aV, cm i
	var aW, aX, dX, aY, cn, co, cp, cq, cr, cs, ct, W, L, cu, cv, dY i
	var dZ, cw, cx, aj, ak, cy, d0, cz, cA, aZ, cB, cC, cD, cE, cF, cG i
	var a0, cH, d1, cI, a1, cJ, N, cK, cL, cM, a2, cN, a3, cO, a4, d2 i
	var d3, a5, a6, cP, cQ, a7, cR, d4, cS, a8, cT, cU, d5, d6, d7, d8 i
	var d9, ea, cV, eb, ec, ed, ee, ef, eg i
	var eh, ei, ej, cW, cX, cY, cZ, a9, c0, c1, c2, C, al, c3, ek, ba j
	var c4, bb, bc, c5, c6, am, c7, c8, an, c9, el, bd, da, q j
	var be d
	_, _, _, _, _ = dG, dM, dU, dV, d5
	db = m.G0
	c = db - 128
	m.G0 = c
	if l2 == 0 {
		goto F
	}
	dc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(dc)
F:
	if l3 == 0 {
		goto G
	}
	dd = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(dd)
G:
	de = Fn28892(m, l0)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto b
	}
	switch de + -1 {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto K
	case 4:
		goto L
	default:
	case 7:
		goto M
	}
	ee = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	m.T0[ee].(func(*base.Module, i, i, i))(m, l1, 830398, 3156)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto b
	}
	da = 0
	if l2 == 0 {
		q = da
		goto a
	}
	eg = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(eg)
	q = da
a:
	m.G0 = c + 128
	return q
N:
	q = base.I64_trunc_sat_f64_s(base.F64_nearest(be))
	goto a
K:
	d9 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ea = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	if ea != 0 {
		goto O
	}
	cV = l0
P:
	be = *D(p.Add(a, base.MemoryEA(m, v(u(cV)), 0, 8)))
	if base.F64_le(be, d(-9.223372036854776e+18)) == 0 {
		goto Q
	}
	bd = j(-9223372036854775807 - 1)
R:
	eb = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	m.T0[eb].(func(*base.Module, i, i, i))(m, l1, 830398, 3155)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto b
	}
	if l2 == 0 {
		q = bd
		goto a
	}
	ed = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(ed)
	q = bd
	goto a
H:
	bI = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = bI
	*I(p.Add(a, v(u(c))+24)) = c + 28
	*I(p.Add(a, v(u(c))+16)) = 9
	*B(p.Add(a, v(u(c))+20)) = b(bI)
	*J(p.Add(a, v(u(c))+8)) = 1
	dG = Fn28900(m, l0, c+8)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto b
	}
	dI = i(*B(p.Add(a, v(u(c))+20)))
	aH = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = aH
	e = c + 72
	*I(p.Add(a, v(u(c))+88)) = c + 92
	*I(p.Add(a, v(u(c))+80)) = 9
	*B(p.Add(a, v(u(c))+84)) = b(aH)
	*J(p.Add(a, v(u(c))+72)) = 1
	x = c + 8
	bJ = base.I32_div_s(i(1), i(9))
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	bK = 8
	bL = 9
	G = base.I32_div_s(dJ+bK, bL)
	aI = *I(p.Add(a, u(x)))
	o = base.I32_div_s(aI+bK, bL)
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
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
		y = 0
	}
g:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	bO = g - o
	S = o + bJ
	dM = base.B2i32(g < S)
	if g < S {
		goto W
	}
	h = aH
X:
	if -1 < h+aI {
		goto Y
	}
	bP = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = bP
	*B(p.Add(a, v(u(e))+12)) = b(bP)
	*J(p.Add(a, u(e))) = 1
j:
	if dI != 0 {
		goto Z
	}
	ak = c + 72
	cy = c + 64
	d0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 12, 1))))
	if d0 != 0 {
		bb = 0
		goto k
	}
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 16, 4)))
	cA = *I(p.Add(a, u(ak)))
	if 1 <= cA {
		goto aa
	}
	cE = cz
	c4 = 0
ab:
	*J(p.Add(a, base.MemoryEA(m, v(u(cy)), 0, 8))) = c4
	cF = 0
	cG = *I(p.Add(a, v(u(ak))+4))
	if cG < 1 {
		a1 = cF
		goto l
	}
	a0 = cE
	cH = cG + 9
ac:
	d1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
	if d1 == 0 {
		goto ad
	}
	cJ = 1
ae:
	cU = cJ
af:
	d5 = Fn28811(m, c+8, 30, cU)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto b
	}
	if l3 == 0 {
		goto ag
	}
	d7 = i(*B(p.Add(a, v(u(c))+20)))
	d8 = d7 ^ 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(d8)
ag:
	el = *J(p.Add(a, v(u(c))+64))
	q = el
	goto a
M:
	if l3 == 0 {
		goto ah
	}
	dB = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(dB)
ah:
	dC = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	if dC != 1 {
		goto ai
	}
	dD = *I(p.Add(a, u(l0)))
	dE = i(*B(p.Add(a, base.MemoryEA(m, v(u(dD)), 8, 1))))
	bH = dE
aj:
	q = base.I64_extend_i32_u(bH) & 1
	goto a
L:
	O = Fn28897(m, l0)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto b
	}
	dm = Fn28898(m, l0)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto b
	}
	bh = O + dm
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4))) = bh
	P = c + 72
	X = c + 8
	do = m.G0
	bi = do - 16
	if P != 0 {
		goto ak
	}
	Q = O
al:
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	if Y == 9 {
		goto q
	}
	if Y == 32 {
		goto q
	}
	if Y == 0 {
		goto am
	}
	r = bi + 12
	R = Q
	E = Y
	l = Q + 65535
an:
	if E != 45 {
		goto ao
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))) = -1
	bk = R + 1
	if bk == l {
		H = r
		goto c
	}
	aq = bk
	bn = 8
	bo = 368547758
	bp = 92233720
ap:
	dp = i(*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 1))))
	ar = dp
	aa = aq
	bq = bn
	as = bo
	ab = bp
aq:
	if ar&255 != 48 {
		goto ar
	}
	at = aa
as:
	ac = at + 1
	if ac != l {
		goto at
	}
	aG = 0
	bE = l
au:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = bE
	if E == 45 {
		goto av
	}
	c2 = base.I64_extend_i32_u(aG)
aw:
	C = c2
d:
	bF = *I(p.Add(a, v(u(c))+8))
	if 0 < bF {
		goto ax
	}
	dw = *I(p.Add(a, v(u(c))+72))
	if dw == bh {
		goto r
	}
ax:
	if bF == 34 {
		goto ay
	}
	bG = 3156
az:
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	m.T0[dx].(func(*base.Module, i, i, i))(m, l1, 830398, bG)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto b
	}
	if l2 == 0 {
		goto r
	}
	dz = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(dz)
r:
	if l3 == 0 {
		q = C
		goto a
	}
	dA = *I(p.Add(a, v(u(c))+8))
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(base.B2i32(dA == 0))
	q = C
	goto a
I:
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	dk = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	if dk != 0 {
		goto aA
	}
	bg = l0
aB:
	ei = *J(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 8)))
	q = ei
	goto a
J:
	if l3 == 0 {
		goto aC
	}
	dg = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(dg)
aC:
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	di = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	if di != 0 {
		goto aD
	}
	bf = l0
aE:
	eh = *J(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 8)))
	q = eh
	goto a
b:
	return 0
aD:
	bf = dh + 8
	goto aE
aA:
	bg = dj + 8
	goto aB
s:
	aG = bC
	bE = bD
	goto au
e:
	*I(p.Add(a, u(X))) = 34
	if E == 45 {
		goto aF
	}
	c1 = -1
aG:
	C = c1
	goto d
t:
	C = c0
	goto d
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = O
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))) = 33
	c0 = 0
	goto t
ak:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if O == ao {
		H = P
		goto c
	}
	Z = O
aH:
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))))
	if ap == 32 {
		goto aI
	}
	if ap != 9 {
		r = P
		R = Z
		E = ap
		l = ao
		goto an
	}
aI:
	bj = Z + 1
	if bj != ao {
		Z = bj
		goto aH
	}
	H = P
	goto c
am:
	H = bi + 12
	goto c
q:
	Q = Q + 1
	goto al
ao:
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))) = 0
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))))
	if bl != 43 {
		ar = bl
		aa = R
		bq = 15
		as = 737095516
		ab = 184467440
		goto aq
	}
	bm = R + 1
	if bm == l {
		H = r
		goto c
	}
	aq = bm
	bn = 15
	bo = 737095516
	bp = 184467440
	goto ap
u:
	if u(l) < u(av) {
		goto aJ
	}
	aw = av
aK:
	if ad == aw {
		s = au
		w = ad
		goto aL
	}
	ax = au
	ae = ad
aM:
	dr = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 1))))
	bs = (dr + -48) & 255
	if 9 < u(bs) {
		bC = ax
		bD = ae
		goto s
	}
	bt = ax*10 + bs
	ay = ae + 1
	if ay != aw {
		ax = bt
		ae = ay
		goto aM
	}
	s = bt
	w = ay
aL:
	if w == l {
		bC = s
		bD = w
		goto s
	}
	bu = w + 9
	if u(l) < u(bu) {
		goto aN
	}
	az = bu
aO:
	bv = 0
	aA = bv
	aB = bv
aP:
	bw = w + aA
	ds = i(*B(p.Add(a, base.MemoryEA(m, v(u(bw)), 0, 1))))
	bx = (ds + -48) & 255
	if 9 < u(bx) {
		aC = bw
		by = aB
		goto aQ
	}
	F = aB*10 + bx
	af = aA + 1
	ag = w + af
	if ag != az {
		aA = af
		aB = F
		goto aP
	}
	if az != l {
		goto aR
	}
	if af == 9 {
		goto v
	}
	aC = ag
	by = F
aQ:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = aC
	ej = j(*U(p.Add(a, base.MemoryEA(m, v(u((aC-w)<<2)), 14720672, 4))))
	cW = ej*base.I64_extend_i32_u(s) + base.I64_extend_i32_u(by)
	if E == 45 {
		goto aS
	}
	cX = cW
aT:
	C = cX
	goto d
ar:
	br = ar + -48
	if 9 < u(br&255) {
		H = r
		goto c
	}
	au = br & 255
	av = aa + 9
	ad = aa + 1
	goto u
aU:
	au = 0
	av = at + 10
	ad = ac
	goto u
at:
	dq = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))))
	if dq == 48 {
		at = ac
		goto as
	}
	goto aU
aJ:
	aw = l
	goto aK
aN:
	az = l
	goto aO
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = aE
	a9 = base.I64_extend_i32_u(F)*10 + base.I64_extend_i32_u(s)*10000000000 + base.I64_extend_i32_u(aD)&255
	if E != 45 {
		c0 = a9
		goto t
	}
	if 9223372036854775808 < v(a9) {
		goto e
	}
	C = 0 - a9
	goto d
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = ag
	cY = base.I64_extend_i32_u(s)*1000000000 + base.I64_extend_i32_u(F)
	if E == 45 {
		goto aV
	}
	cZ = cY
aW:
	C = cZ
	goto d
aR:
	dt = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))))
	aD = dt + -48
	if 9 < u(aD&255) {
		goto v
	}
	bz = w + af
	aE = bz + 1
	if aE == l {
		goto w
	}
	du = i(*B(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 1))))
	bA = du + -48
	if 9 < u(bA&255) {
		goto w
	}
	aF = bz + 2
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = aF
	if aF == l {
		goto aX
	}
	dv = i(*B(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 1))))
	if u((dv+-48)&255) < 10 {
		goto e
	}
	if u(s) <= u(ab) {
		goto x
	}
	goto e
aS:
	cX = 0 - cW
	goto aT
x:
	bB = bA + aD*10
	if s != ab {
		goto y
	}
	if u(as) < u(F) {
		goto e
	}
	if F != as {
		goto y
	}
	if u(bq) < u(bB&255) {
		goto e
	}
y:
	C = base.I64_extend_i32_u(F)*100 + base.I64_extend_i32_u(s)*100000000000 + base.I64_extend_i32_u(bB)&255
	goto d
aX:
	if u(ab) < u(s) {
		goto e
	}
	goto x
aV:
	cZ = 0 - cY
	goto aW
aF:
	c1 = j(-9223372036854775807 - 1)
	goto aG
av:
	c2 = base.I64_extend_i32_s(0 - aG)
	goto aw
ay:
	bG = 3155
	goto az
ai:
	dF = i(*B(p.Add(a, v(u(l0))+20)))
	bH = base.B2i32(dF == 7)
	goto aj
S:
	y = 10
	goto g
V:
	dL = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 1))))
	if dL != 0 {
		goto aY
	}
	bN = 10
aZ:
	y = bN
	goto g
U:
	dK = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 1))))
	if dK != 0 {
		goto a0
	}
	bM = 0
a1:
	y = bM
	goto g
T:
	y = 5
	goto g
a0:
	bM = 10
	goto a1
aY:
	bN = 0
	goto aZ
Y:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4)))
	if g < S {
		goto a2
	}
	n = bJ
a3:
	if e == x {
		bV = aJ
		goto a4
	}
	if n < G {
		goto a5
	}
	bQ = n
a6:
	bR = 2
	aK = bQ<<(uint(bR)%32) + o<<(uint(bR)%32)
	if aK < 1 {
		goto a7
	}
	bS = aK + aJ
	aL = aK + f + -4
a8:
	bT = -4
	aM = bS + bT
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4))) = dN
	if u(aJ) < u(aM) {
		bS = aM
		aL = aL + bT
		goto a8
	}
a7:
	dO = i(*B(p.Add(a, v(u(x))+12)))
	*B(p.Add(a, v(u(e))+12)) = b(dO)
	if g < o {
		goto a9
	}
	bU = o
ba:
	*I(p.Add(a, u(e))) = bU * 9
	bV = f
a4:
	if n <= G {
		goto bb
	}
	if g < S {
		goto bc
	}
	bW = S
bd:
	bX = (bW - (o + G)) << 2
	if bX == 0 {
		aj = h
		goto m
	}
	bY = 2
	base.MemoryFill(m, f+o<<(uint(bY)%32)+G<<(uint(bY)%32), i(0), bX)
	aj = h
m:
	*I(p.Add(a, v(u(e))+4)) = aj
	goto j
W:
	h = bO * 9
	goto X
a2:
	n = bO
	goto a3
a5:
	bQ = G
	goto a6
a9:
	bU = g
	goto ba
bb:
	dP = *I(p.Add(a, v(u(x))+4))
	if dP <= h {
		aj = h
		goto m
	}
	z = n + o
	bZ = z<<2 + -4
	t = f + bZ
	b0 = n * 9
	if h != b0 {
		goto be
	}
	aN = bV + bZ
	if y == 5 {
		goto bf
	}
	if y != 0 {
		goto h
	}
	b1 = G - n
	if b1 < 1 {
		goto h
	}
	aO = aN + b1<<2
bg:
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	if dQ != 0 {
		goto n
	}
	b2 = aO + -4
	if u(b2) <= u(aN) {
		goto h
	}
	aO = b2
	goto bg
bc:
	bW = g
	goto bd
i:
	if G <= n {
		goto o
	}
	if u(aI+16) < 17 {
		goto bh
	}
	b7 = z
bi:
	if h != 0 {
		goto bj
	}
	aR = b7
bk:
	if g <= aR {
		goto o
	}
	b8 = 2
	b9 = aR << (uint(b8) % 32)
	ca = f + b9
	cb = ca + 4
	cc = g<<(uint(b8)%32) + f
	if u(cc) < u(cb) {
		goto bl
	}
	cd = cc
bm:
	ce = (f^-1-b9+cd)&-4 + 4
	if ce == 0 {
		goto o
	}
	base.MemoryFill(m, ca, i(0), ce)
o:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if 999999999 < aS {
		goto bn
	}
	if aS != 0 {
		W = A
		L = h
		goto f
	}
	aW = A
bo:
	if aW == f {
		goto bp
	}
	aX = aW + -4
	dX = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 4)))
	if dX != 0 {
		W = aX
		L = h
		goto f
	}
	aW = aX
	goto bo
bq:
	dT = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	*I(p.Add(a, u(t))) = dT + 1
	A = t
	goto i
n:
	if 1 <= z {
		goto bq
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = 1000000000
	A = t + 4
	goto i
be:
	dR = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u((b0+(h^-1))<<2+i(k[27]))), 0, 4)))
	T = base.I32_div_s(dR, b5)
	b6 = 10
	dS = base.I32_div_s(T, b6)
	aP = T - dS*b6
	if y < aP {
		goto br
	}
	if y != 5 {
		aQ = T
		goto z
	}
	if aP != 5 {
		aQ = T
		goto z
	}
br:
	aQ = T + 10
z:
	*I(p.Add(a, u(t))) = (aQ - aP) * b5
	A = t
	goto i
h:
	if n != 0-o {
		A = t
		goto i
	}
	b4 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = b4
	*B(p.Add(a, v(u(e))+12)) = b(b4)
	*J(p.Add(a, u(e))) = 1
	goto j
bf:
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 4, 4)))
	if 599999999 < b3 {
		goto n
	}
	if 99999999 < u(b3+-500000000) {
		goto h
	}
	goto n
bh:
	b7 = 1
	goto bi
bj:
	aR = z
	goto bk
bl:
	cd = cb
	goto bm
f:
	cu = *I(p.Add(a, u(e)))
	cv = base.I32_rem_s(cu, i(9))
	if cv == 0 {
		goto A
	}
	dY = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	dZ = *I(p.Add(a, base.MemoryEA(m, v(u(cv<<2+i(k[27]))), 0, 4)))
	if dY < dZ {
		goto A
	}
	*I(p.Add(a, u(e))) = cu + 1
A:
	cw = 0
	if cw < L {
		goto bs
	}
	cx = cw
bt:
	aj = cx
	goto m
bn:
	*I(p.Add(a, u(A))) = aS + -1000000000
	K = A + -4
bu:
	if u(K) < u(f) {
		goto bv
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	dU = base.B2i32(999999998 < ah)
	if 999999998 < ah {
		goto bw
	}
	cf = 1
bx:
	*I(p.Add(a, u(K))) = cf + ah
	if 999999998 < ah {
		K = K + -4
		goto bu
	}
	W = K + 0
	L = h
	goto f
bv:
	cg = o << 2
	ch = n + -1
	dV = base.B2i32(z < g)
	if z < g {
		goto by
	}
	aT = ch
bz:
	ci = 0
	if ci < aT {
		goto bA
	}
	cj = ci
bB:
	ck = cj << 2
	cl = f + cg + ck
	if 1 <= ck+cg {
		goto bC
	}
	ai = cl
bD:
	if z < g {
		goto bE
	}
	aV = ch * 9
bF:
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4))) = 1
	cm = *I(p.Add(a, u(e)))
	if cm < g*9 {
		goto bG
	}
	W = ai
	L = aV
	goto f
bw:
	cf = -999999999
	goto bx
by:
	aT = n
	goto bz
bA:
	cj = aT
	goto bB
bC:
	V = cl
bH:
	if u(f+g<<2) <= u(V) {
		goto bI
	}
	dW = *I(p.Add(a, base.MemoryEA(m, v(u(V+-4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4))) = dW
bI:
	aU = V + -4
	if u(f) < u(aU) {
		V = aU
		goto bH
	}
	ai = aU
	goto bD
bE:
	aV = h
	goto bF
bG:
	*I(p.Add(a, u(e))) = cm + 1
	W = ai
	L = aV
	goto f
bp:
	aY = 0
	*B(p.Add(a, v(u(e))+12)) = b(aY)
	*I(p.Add(a, u(e))) = 1
	if aY < h {
		goto bJ
	}
	cn = aY
bK:
	*I(p.Add(a, v(u(e))+4)) = cn
	if n < 0 {
		goto B
	}
	co = 2
	cp = z << (uint(co) % 32)
	cq = o << (uint(co) % 32)
	cr = cp - cq
	if u(f-cq+cp) < u(cr) {
		goto bL
	}
	cs = cr
bM:
	ct = cs + 4
	if ct == 0 {
		goto B
	}
	base.MemoryFill(m, f, i(0), ct)
B:
	goto j
bJ:
	cn = h
	goto bK
bL:
	cs = 0
	goto bM
bs:
	cx = L
	goto bt
Z:
	N = c + 72
	cK = c + 64
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 16, 4)))
	cM = *I(p.Add(a, u(N)))
	if cM < 1 {
		goto bN
	}
	a2 = cL
	cN = cM + 9
	bc = 0
bO:
	if bc < -9223372036 {
		goto C
	}
	c5 = bc * 1000000000
	c6 = j(*I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4))))
	if c5 < c6|j(-9223372036854775807-1) {
		goto C
	}
	am = c5 - c6
	a3 = a2 + 4
	cO = cN + -9
	if 9 < cO {
		a2 = a3
		cN = cO
		bc = am
		goto bO
	}
	a4 = i(*B(p.Add(a, v(u(N))+12)))
	if a4 != 0 {
		a5 = a3
		a6 = a4
		an = am
		goto D
	}
	if am == j(-9223372036854775807-1) {
		c8 = 9223372036854775807
		goto E
	}
	a5 = a3
	a6 = a4
	an = am
D:
	if a6&1 != 0 {
		goto bP
	}
	c9 = 0 - an
bQ:
	*J(p.Add(a, base.MemoryEA(m, v(u(cK)), 0, 8))) = c9
	cP = 0
	cQ = *I(p.Add(a, v(u(N))+4))
	if cQ < 1 {
		a8 = cP
		goto p
	}
	a7 = a5
	cR = cQ + 9
bR:
	d4 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4)))
	if d4 == 0 {
		goto bS
	}
	cT = 1
bT:
	cU = cT
	goto af
l:
	cJ = a1
	goto ae
k:
	*J(p.Add(a, base.MemoryEA(m, v(u(cy)), 0, 8))) = bb
	a1 = 2
	goto l
aa:
	aZ = cz
	cB = cA + 9
	al = 0
bU:
	c3 = -1
	if 18446744073 < v(al) {
		bb = c3
		goto k
	}
	ek = j(*I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 4))))
	ba = al*1000000000 + ek
	if v(ba) < v(al) {
		bb = c3
		goto k
	}
	cC = aZ + 4
	cD = cB + -9
	if 9 < cD {
		aZ = cC
		cB = cD
		al = ba
		goto bU
	}
	cE = cC
	c4 = ba
	goto ab
ad:
	cI = cH + -9
	if 9 < cI {
		a0 = a0 + 4
		cH = cI
		goto ac
	}
	a1 = cF
	goto l
p:
	cT = a8
	goto bT
bN:
	d3 = i(*B(p.Add(a, v(u(N))+12)))
	a5 = cL
	a6 = d3
	an = 0
	goto D
E:
	*J(p.Add(a, base.MemoryEA(m, v(u(cK)), 0, 8))) = c8
	a8 = 2
	goto p
C:
	d2 = i(*B(p.Add(a, v(u(N))+12)))
	if d2 != 0 {
		goto bV
	}
	c7 = 9223372036854775807
bW:
	c8 = c7
	goto E
bV:
	c7 = j(-9223372036854775807 - 1)
	goto bW
bP:
	c9 = an
	goto bQ
bX:
	a8 = cP
	goto p
bS:
	cS = cR + -9
	if 9 < cS {
		a7 = a7 + 4
		cR = cS
		goto bR
	}
	goto bX
Q:
	if base.F64_ge(be, d(9.223372036854775e+18)) == 0 {
		goto N
	}
	bd = 9223372036854775807
	goto R
O:
	cV = d9 + 8
	goto P
}
func Fn30942(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 float64, l5 float64, l6 float64) {
	a := m.M
	var ao, y, F, ap, bh, G, bi, aq, ar, I, as, bj, K, bk, at, z d
	var au, L, av, bl, N, bm, aw, ax, O, ay, bn, P, bo, az, A, Q d
	var R, B, S, T, C, U, V, E, W, X, aA, Y, aB, bp, Z, bq d
	var aC, aD, aa, aE, br, ab, bs, aF, aG, ac, aH, bt, ad, bu, aI, aJ d
	var ae, aK, bv, af, bw, aL, aM, ag, aN, bx, ah, by, aO, aP, ai, aQ d
	var bz, aj, bA, aR d
	var bB, b, k, l, n, ak, aS, aT, bC, bD, aU, aV, c, al, aW, aX i
	var bE, bF, aY, aZ, e, am, a0, a1, bG, bH, a2, a3, t, an, a4, a5 i
	var bI, bJ, a6, a7, w, o, q, f, r, bK, x, bL, a8, bM, s, g i
	var a9, ba, bb, bc, bN i
	var bd, be, bf, bg j
	ao = d(0)
	bB = m.G0
	b = bB - 128
	m.G0 = b
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 8))) = l6
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 8))) = l5
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8))) = l4
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 120, 8))) = l3
	y = base.F64_sub(l6, l5)
	*D(p.Add(a, v(u(b))+80)) = y
	*D(p.Add(a, v(u(b))+72)) = base.F64_sub(l3, l5)
	k = b + 72
	F = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	if base.F64_lt(F, ao) == 0 {
		G = F
		goto l
	}
	ap = base.F64_neg(F)
	*D(p.Add(a, v(u(k))+8)) = ap
	bh = *D(p.Add(a, u(k)))
	*D(p.Add(a, u(k))) = base.F64_neg(bh)
	G = ap
l:
	if base.F64_eq(G, d(0)) != 0 {
		aq = ao
		goto m
	}
	bi = *D(p.Add(a, u(k)))
	aq = base.F64_div(base.F64_mul(bi, d(1e+06)), G)
m:
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8))) = aq
	*D(p.Add(a, v(u(b))+56)) = y
	*D(p.Add(a, v(u(b))+48)) = base.F64_sub(l4, l5)
	l = b + 48
	ar = d(0)
	I = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	if base.F64_lt(I, ar) == 0 {
		K = I
		goto n
	}
	as = base.F64_neg(I)
	*D(p.Add(a, v(u(l))+8)) = as
	bj = *D(p.Add(a, u(l)))
	*D(p.Add(a, u(l))) = base.F64_neg(bj)
	K = as
n:
	if base.F64_eq(K, d(0)) != 0 {
		at = ar
		goto o
	}
	bk = *D(p.Add(a, u(l)))
	at = base.F64_div(base.F64_mul(bk, d(1e+06)), K)
o:
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8))) = at
	z = base.F64_sub(l4, l3)
	*D(p.Add(a, v(u(b))+32)) = z
	*D(p.Add(a, v(u(b))+24)) = base.F64_sub(l5, l3)
	n = b + 24
	au = d(0)
	L = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	if base.F64_lt(L, au) == 0 {
		N = L
		goto p
	}
	av = base.F64_neg(L)
	*D(p.Add(a, v(u(n))+8)) = av
	bl = *D(p.Add(a, u(n)))
	*D(p.Add(a, u(n))) = base.F64_neg(bl)
	N = av
p:
	if base.F64_eq(N, d(0)) != 0 {
		aw = au
		goto q
	}
	bm = *D(p.Add(a, u(n)))
	aw = base.F64_div(base.F64_mul(bm, d(1e+06)), N)
q:
	*D(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 8))) = aw
	*D(p.Add(a, v(u(b))+8)) = z
	*D(p.Add(a, u(b))) = base.F64_sub(l6, l3)
	ax = d(0)
	O = *D(p.Add(a, v(u(b))+8))
	if base.F64_lt(O, ax) == 0 {
		P = O
		goto r
	}
	ay = base.F64_neg(O)
	*D(p.Add(a, v(u(b))+8)) = ay
	bn = *D(p.Add(a, u(b)))
	*D(p.Add(a, u(b))) = base.F64_neg(bn)
	P = ay
r:
	if base.F64_eq(P, d(0)) != 0 {
		az = ax
		goto s
	}
	bo = *D(p.Add(a, u(b)))
	az = base.F64_div(base.F64_mul(bo, d(1e+06)), P)
s:
	*D(p.Add(a, v(u(b))+16)) = az
	ak = b + 120
	aS = b + 104
	aT = b + 96
	bC = Fn29370(m, ak, aS)
	a = m.M
	if bC == 0 {
		goto t
	}
	c = 1
a:
	al = b + 112
	aW = b + 104
	aX = b + 96
	bE = Fn29370(m, al, aW)
	a = m.M
	if bE == 0 {
		goto u
	}
	e = 1
b:
	am = b + 104
	a0 = b + 120
	a1 = b + 112
	bG = Fn29370(m, am, a0)
	a = m.M
	if bG == 0 {
		goto v
	}
	t = 1
c:
	an = b + 96
	a4 = b + 120
	a5 = b + 112
	bI = Fn29370(m, an, a4)
	a = m.M
	if bI == 0 {
		goto w
	}
	w = 1
d:
	switch c + -1 {
	case 0:
		goto x
	default:
	case 2:
		goto y
	}
z:
	switch e + -1 {
	case 0:
		goto A
	default:
	case 2:
		goto B
	}
	if 0 < c {
		goto C
	}
	if e < 1 {
		goto D
	}
C:
	if c < 4 {
		goto e
	}
	if e < 4 {
		goto e
	}
D:
	bK = m.G0
	x = bK - 224
	m.G0 = x
	bL = Fn30940(m, x+56)
	a = m.M
	base.MemoryFill(m, x+16, i(0), i(40))
	a8 = Fn30939(m, l0, bL)
	a = m.M
	bM = 100
	*H(p.Add(a, base.MemoryEA(m, v(u(a8)), 168, 2))) = h(bM)
	base.MemoryCopy(m, a8+170, x+14, i(42))
	m.G0 = x + 224
E:
	m.G0 = b + 128
	return
t:
	bD = Fn29370(m, ak, aT)
	a = m.M
	if bD != 0 {
		c = 3
		goto a
	}
	A = *D(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8)))
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 8)))
	R = *D(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 8)))
	if base.F64_lt(Q, R) == 0 {
		goto F
	}
	if base.F64_lt(A, Q) != 0 {
		goto f
	}
	if base.F64_gt(A, R) != 0 {
		goto G
	}
	aU = 2
H:
	c = aU
	goto a
f:
	c = 0
	goto a
F:
	if base.F64_gt(A, Q) != 0 {
		goto f
	}
	if base.F64_lt(A, R) != 0 {
		goto I
	}
	aV = 2
J:
	c = aV
	goto a
G:
	aU = 4
	goto H
I:
	aV = 4
	goto J
u:
	bF = Fn29370(m, al, aX)
	a = m.M
	if bF != 0 {
		e = 3
		goto b
	}
	B = *D(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8)))
	S = *D(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 8)))
	T = *D(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 8)))
	if base.F64_lt(S, T) == 0 {
		goto K
	}
	if base.F64_lt(B, S) != 0 {
		goto g
	}
	if base.F64_gt(B, T) != 0 {
		goto L
	}
	aY = 2
M:
	e = aY
	goto b
g:
	e = 0
	goto b
K:
	if base.F64_gt(B, S) != 0 {
		goto g
	}
	if base.F64_lt(B, T) != 0 {
		goto N
	}
	aZ = 2
O:
	e = aZ
	goto b
L:
	aY = 4
	goto M
N:
	aZ = 4
	goto O
v:
	bH = Fn29370(m, am, a1)
	a = m.M
	if bH != 0 {
		t = 3
		goto c
	}
	C = *D(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8)))
	U = *D(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 8)))
	V = *D(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 8)))
	if base.F64_lt(U, V) == 0 {
		goto P
	}
	if base.F64_lt(C, U) != 0 {
		goto h
	}
	if base.F64_gt(C, V) != 0 {
		goto Q
	}
	a2 = 2
R:
	t = a2
	goto c
h:
	t = 0
	goto c
P:
	if base.F64_gt(C, U) != 0 {
		goto h
	}
	if base.F64_lt(C, V) != 0 {
		goto S
	}
	a3 = 2
T:
	t = a3
	goto c
Q:
	a2 = 4
	goto R
S:
	a3 = 4
	goto T
w:
	bJ = Fn29370(m, an, a5)
	a = m.M
	if bJ != 0 {
		w = 3
		goto d
	}
	E = *D(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8)))
	W = *D(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 8)))
	X = *D(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 8)))
	if base.F64_lt(W, X) == 0 {
		goto U
	}
	if base.F64_lt(E, W) != 0 {
		goto i
	}
	if base.F64_gt(E, X) != 0 {
		goto V
	}
	a6 = 2
W:
	w = a6
	goto d
i:
	w = 0
	goto d
U:
	if base.F64_gt(E, W) != 0 {
		goto i
	}
	if base.F64_lt(E, X) != 0 {
		goto X
	}
	a7 = 2
Y:
	w = a7
	goto d
V:
	a6 = 4
	goto W
X:
	a7 = 4
	goto Y
j:
	aG = d(0)
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(ac, aG) == 0 {
		ad = ac
		goto Z
	}
	aH = base.F64_neg(ac)
	*D(p.Add(a, v(u(f))+8)) = aH
	bt = *D(p.Add(a, u(f)))
	*D(p.Add(a, u(f))) = base.F64_neg(bt)
	ad = aH
Z:
	if base.F64_eq(ad, d(0)) != 0 {
		aI = aG
		goto aa
	}
	bu = *D(p.Add(a, u(f)))
	aI = base.F64_div(base.F64_mul(bu, d(1e+06)), ad)
aa:
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = aI
	goto z
y:
	bd = 4607182418800017408
	*J(p.Add(a, v(u(b))+80)) = bd
	*J(p.Add(a, v(u(b))+72)) = bd
	q = b + 72
	aD = d(0)
	aa = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	if base.F64_lt(aa, aD) == 0 {
		ab = aa
		goto ab
	}
	aE = base.F64_neg(aa)
	*D(p.Add(a, v(u(q))+8)) = aE
	br = *D(p.Add(a, u(q)))
	*D(p.Add(a, u(q))) = base.F64_neg(br)
	ab = aE
ab:
	if base.F64_eq(ab, d(0)) != 0 {
		aF = aD
		goto ac
	}
	bs = *D(p.Add(a, u(q)))
	aF = base.F64_div(base.F64_mul(bs, d(1e+06)), ab)
ac:
	*D(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 8))) = aF
	*J(p.Add(a, v(u(b))+8)) = 4607182418800017408
	*J(p.Add(a, u(b))) = 0
	f = b
	goto j
x:
	*J(p.Add(a, v(u(b))+80)) = 4607182418800017408
	*J(p.Add(a, v(u(b))+72)) = 0
	o = b + 72
	aA = d(0)
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	if base.F64_lt(Y, aA) == 0 {
		Z = Y
		goto ad
	}
	aB = base.F64_neg(Y)
	*D(p.Add(a, v(u(o))+8)) = aB
	bp = *D(p.Add(a, u(o)))
	*D(p.Add(a, u(o))) = base.F64_neg(bp)
	Z = aB
ad:
	if base.F64_eq(Z, d(0)) != 0 {
		aC = aA
		goto ae
	}
	bq = *D(p.Add(a, u(o)))
	aC = base.F64_div(base.F64_mul(bq, d(1e+06)), Z)
ae:
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 8))) = aC
	*J(p.Add(a, v(u(b))+32)) = 4607182418800017408
	*J(p.Add(a, v(u(b))+24)) = 0
	f = b + 24
	goto j
e:
	if base.F64_lt(z, d(0)) != 0 {
		goto af
	}
	a9 = 0
ag:
	if base.F64_gt(z, d(0)) != 0 {
		goto ah
	}
	ba = a9
ai:
	if base.F64_lt(y, d(0)) != 0 {
		goto aj
	}
	bb = 0
ak:
	if base.F64_gt(y, d(0)) != 0 {
		goto al
	}
	bc = bb
am:
	Fn30946(m, l0, l1, l2, base.B2i32(ba != bc), c, e, t, w, b+72, b+48, b+24, b)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto an
	}
	goto E
k:
	aP = d(0)
	ai = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	if base.F64_lt(ai, aP) == 0 {
		aj = ai
		goto ao
	}
	aQ = base.F64_neg(ai)
	*D(p.Add(a, v(u(g))+8)) = aQ
	bz = *D(p.Add(a, u(g)))
	*D(p.Add(a, u(g))) = base.F64_neg(bz)
	aj = aQ
ao:
	if base.F64_eq(aj, d(0)) != 0 {
		aR = aP
		goto ap
	}
	bA = *D(p.Add(a, u(g)))
	aR = base.F64_div(base.F64_mul(bA, d(1e+06)), aj)
ap:
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8))) = aR
	goto e
A:
	*J(p.Add(a, v(u(b))+56)) = 4607182418800017408
	*J(p.Add(a, v(u(b))+48)) = 0
	s = b + 48
	aM = d(0)
	ag = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	if base.F64_lt(ag, aM) == 0 {
		ah = ag
		goto aq
	}
	aN = base.F64_neg(ag)
	*D(p.Add(a, v(u(s))+8)) = aN
	bx = *D(p.Add(a, u(s)))
	*D(p.Add(a, u(s))) = base.F64_neg(bx)
	ah = aN
aq:
	if base.F64_eq(ah, d(0)) != 0 {
		aO = aM
		goto ar
	}
	by = *D(p.Add(a, u(s)))
	aO = base.F64_div(base.F64_mul(by, d(1e+06)), ah)
ar:
	*D(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 8))) = aO
	bg = 4607182418800017408
	*J(p.Add(a, v(u(b))+32)) = bg
	*J(p.Add(a, v(u(b))+24)) = bg
	g = b + 24
	goto k
B:
	be = 4607182418800017408
	*J(p.Add(a, v(u(b))+56)) = be
	*J(p.Add(a, v(u(b))+48)) = be
	r = b + 48
	aJ = d(0)
	ae = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	if base.F64_lt(ae, aJ) == 0 {
		af = ae
		goto as
	}
	aK = base.F64_neg(ae)
	*D(p.Add(a, v(u(r))+8)) = aK
	bv = *D(p.Add(a, u(r)))
	*D(p.Add(a, u(r))) = base.F64_neg(bv)
	af = aK
as:
	if base.F64_eq(af, d(0)) != 0 {
		aL = aJ
		goto at
	}
	bw = *D(p.Add(a, u(r)))
	aL = base.F64_div(base.F64_mul(bw, d(1e+06)), af)
at:
	*D(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 8))) = aL
	bf = 4607182418800017408
	*J(p.Add(a, v(u(b))+8)) = bf
	*J(p.Add(a, u(b))) = bf
	g = b
	goto k
af:
	a9 = -1
	goto ag
ah:
	ba = 1
	goto ai
aj:
	bb = -1
	goto ak
al:
	bc = 1
	goto am
an:
	return
}
func Fn35143(m *base.Module, l0 int32, l1 float64, l2 float64, l3 int32) {
	a := m.M
	var k, b, l, n, o, q, r, s, f, t, w, d, x, y, z, A i
	var B, c, C, E, F, G, H, K, L, N, O, P, Q, R, S, T i
	var U, V, W, g, X, Y, Z, h, aa, ab, ac, ad, ae i
	var e, af j
	_, _ = A, ad
	k = m.G0
	b = k - 96
	m.G0 = b
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8))) = l2
	*D(p.Add(a, v(u(b))+80)) = l1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	switch o {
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
	case 5:
		goto k
	case 6:
		goto l
	case 7:
		goto m
	default:
	}
c:
	m.G0 = b + 96
	return
n:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ac = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ad = Fn35156(m, b+68)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
b:
	return
o:
	h = Fn9036(m, 4)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 9706668
	Fn9040(m, h, 9706680, 3542)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto n
g:
	Fn35160(m, l0, l3)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	goto c
f:
	g = Fn9036(m, 4)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 9706668
	Fn9040(m, g, 9706680, 3542)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn35159(m, l0, l3, b+80)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	goto c
k:
	Fn35158(m, l0, l3, b+80)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	goto c
j:
	Fn35157(m, l0, l3)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	goto c
m:
	*I(p.Add(a, v(u(b))+76)) = 0
	*J(p.Add(a, v(u(b))+68)) = 0
	e = 9221120237041090560
	*J(p.Add(a, v(u(b))+32)) = e
	*J(p.Add(a, v(u(b))+24)) = e
	*I(p.Add(a, v(u(b))+8)) = 10841468
	*J(p.Add(a, v(u(b))+56)) = e
	*J(p.Add(a, v(u(b))+48)) = e
	f = 10841392
	*I(p.Add(a, v(u(b))+16)) = f
	*I(p.Add(a, v(u(b))+40)) = f
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	w = *I(p.Add(a, v(u(l0))+4))
	d = w
p:
	if d != t {
		goto q
	}
	x = *I(p.Add(a, v(u(b))+68))
	y = *I(p.Add(a, v(u(b))+72))
	if x == y {
		goto r
	}
	Fn35155(m, b+68, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
r:
	A = Fn35156(m, b+68)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto c
i:
	Fn35154(m, l0, l3, b+80)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto c
h:
	Fn35153(m, l0, l3, b+80)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto c
q:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	switch F {
	case 0:
		goto o
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto v
	case 5:
		goto w
	case 6:
		goto x
	case 7:
		goto y
	default:
	}
d:
	R = Fn35138(m, b+8)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto z
	}
	Fn35161(m, b+68, b+8)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
z:
	d = d + 4
	goto p
s:
	Fn35160(m, c, b+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto d
x:
	Fn35159(m, c, b+8, b+80)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto d
w:
	Fn35158(m, c, b+8, b+80)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto d
v:
	Fn35157(m, c, b+8)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto d
y:
	Fn35143(m, c, l1, l2, b+8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto d
u:
	Fn35154(m, c, b+8, b+80)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto d
t:
	Fn35153(m, c, b+8, b+80)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto d
e:
	goto b
	goto b
}
func Fn35218(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) float64 {
	a := m.M
	var l, b, n, o, q, r, f, c, s, t, w, x, y, z, A, B i
	var C, E, F, G, H, J, g, K, L, N, O, P, Q, R, S, T i
	var U, V, W, h, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai i
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay d
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, e, k d
	var aL j
	_ = ag
	l = m.G0
	b = l - 128
	m.G0 = b
	if l0 == 0 {
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 104, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto e
	}
d:
	f = 10841228
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4))) = f
	c = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4))) = c
	aj = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, v(u(b))+96)) = aj
	ak = *D(p.Add(a, u(l1)))
	*D(p.Add(a, v(u(b))+88)) = ak
	al = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 120, 8))) = al
	am = *D(p.Add(a, v(u(l1))+8))
	*D(p.Add(a, v(u(b))+112)) = am
	*I(p.Add(a, v(u(b))+16)) = f
	*I(p.Add(a, v(u(b))+24)) = c
	*I(p.Add(a, v(u(b))+48)) = c
	an = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*D(p.Add(a, v(u(b))+40)) = an
	ao = *D(p.Add(a, u(l2)))
	*D(p.Add(a, v(u(b))+32)) = ao
	ap = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	*D(p.Add(a, v(u(b))+64)) = ap
	aq = *D(p.Add(a, v(u(l2))+8))
	*D(p.Add(a, v(u(b))+56)) = aq
	Fn35146(m, b+72, b+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	ar = Fn35219(m, b+72)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = ar
b:
	m.G0 = b + 128
	if base.I64_reinterpret_f64(e)&9223372036854775807 < 9218868437227405312 {
		goto f
	}
	k = d(1.7976931348623157e+308)
g:
	return k
a:
	af = i(m.ExcTag)
	aL = j(m.ExcVals[0])
	m.ExcPending = 0
	if af == 0 {
		goto h
	}
	m.ExcPending = 1
c:
	return d(0)
e:
	as = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	w = *I(p.Add(a, u(l0)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 148, 4)))
	at = m.T0[x].(func(*base.Module, i, d) d)(m, l0, as)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	au = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 148, 4)))
	av = m.T0[A].(func(*base.Module, i, d) d)(m, l0, au)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	aw = *D(p.Add(a, v(u(l1))+8))
	C = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 148, 4)))
	ax = m.T0[E].(func(*base.Module, i, d) d)(m, l0, aw)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	ay = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	G = *I(p.Add(a, u(l0)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 148, 4)))
	az = m.T0[H].(func(*base.Module, i, d) d)(m, l0, ay)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 8))) = av
	*D(p.Add(a, v(u(b))+88)) = at
	*I(p.Add(a, v(u(b))+72)) = 10841468
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 120, 8))) = az
	*D(p.Add(a, v(u(b))+112)) = ax
	g = 10841392
	*I(p.Add(a, v(u(b))+80)) = g
	*I(p.Add(a, v(u(b))+104)) = g
	aA = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	K = *I(p.Add(a, u(l0)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 148, 4)))
	aB = m.T0[L].(func(*base.Module, i, d) d)(m, l0, aA)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	aC = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	O = *I(p.Add(a, u(l0)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 148, 4)))
	aD = m.T0[P].(func(*base.Module, i, d) d)(m, l0, aC)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aE = *D(p.Add(a, v(u(l2))+8))
	R = *I(p.Add(a, u(l0)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 148, 4)))
	aF = m.T0[S].(func(*base.Module, i, d) d)(m, l0, aE)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aG = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	U = *I(p.Add(a, u(l0)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 148, 4)))
	aH = m.T0[V].(func(*base.Module, i, d) d)(m, l0, aG)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*D(p.Add(a, v(u(b))+40)) = aD
	*D(p.Add(a, v(u(b))+32)) = aB
	*I(p.Add(a, v(u(b))+16)) = 10841468
	*D(p.Add(a, v(u(b))+64)) = aH
	*D(p.Add(a, v(u(b))+56)) = aF
	h = 10841392
	*I(p.Add(a, v(u(b))+24)) = h
	*I(p.Add(a, v(u(b))+48)) = h
	X = *I(p.Add(a, u(l0)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 116, 4)))
	aI = m.T0[Y].(func(*base.Module, i) d)(m, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, u(l0)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 120, 4)))
	aJ = m.T0[ab].(func(*base.Module, i) d)(m, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*D(p.Add(a, v(u(b))+8)) = aJ
	*D(p.Add(a, u(b))) = aI
	Fn35217(m, b+72, b+16)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aK = Fn35220(m, b+72, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	e = aK
	goto b
h:
	m.G0 = b
	ag = Fn9042(m, i(aL))
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	Fn9043(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	e = d(0)
	goto b
f:
	k = e
	goto g
}
func Fn40076(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var A, b, g, B, k, e, l, r, f, C, s, E, n, F, G, H i
	var K, t, h, w, x, y, o, z, L, N, O, q, P, Q, R i
	var c, S, T, U, V, W, X, Y, Z, aa, ab, ac j
	var ad d
	_, _ = N, P
	A = m.G0
	b = A - 144
	m.G0 = b
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 8))) = c
	*J(p.Add(a, v(u(b))+88)) = c
	g = 10841320
	*I(p.Add(a, v(u(b))+80)) = g
	*J(p.Add(a, v(u(b))+72)) = c
	*J(p.Add(a, v(u(b))+64)) = c
	*I(p.Add(a, v(u(b))+56)) = g
	*J(p.Add(a, v(u(b))+48)) = c
	*J(p.Add(a, v(u(b))+40)) = c
	*I(p.Add(a, v(u(b))+32)) = g
	*J(p.Add(a, v(u(b))+24)) = c
	*J(p.Add(a, v(u(b))+16)) = c
	*I(p.Add(a, v(u(b))+8)) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 8))) = c
	*J(p.Add(a, v(u(b))+128)) = c
	*I(p.Add(a, v(u(b))+120)) = g
	*I(p.Add(a, v(u(b))+116)) = 0
	*J(p.Add(a, v(u(b))+108)) = 0
	Fn37562(m, b+108, 2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = 2
	e = l1
	l = 1
c:
	r = e
d:
	f = r + 24
	if f != l2 {
		goto e
	}
	q = k
f:
	P = Fn29799(m, b+108)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if q != 0 {
		goto g
	}
	Fn40047(m, l0, l2+-48, l2+-24, b+32, b+8, l1+24, b+80, b+56, l3, l4)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
g:
	m.G0 = b + 144
	return q
a:
	L = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	N = Fn29799(m, b+108)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
b:
	return 0
h:
	n = l & 1
	if n != 0 {
		goto i
	}
	F = *I(p.Add(a, v(u(b))+108))
	G = *I(p.Add(a, v(u(b))+112))
	Fn40047(m, l0, b+120, e, b+32, b+8, f, F, G+-24, l3, l4)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
i:
	ad = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	Fn40035(m, l0, e, f, b+108, n, base.F64_eq(ad, d(0)))
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	S = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+128)), 0, 8))) = S
	t = 16
	T = *J(p.Add(a, base.MemoryEA(m, v(u(e+t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8))) = T
	h = *I(p.Add(a, v(u(b))+108))
	U = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = U
	V = *J(p.Add(a, base.MemoryEA(m, v(u(h+t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = V
	w = *I(p.Add(a, v(u(b))+112))
	x = w + -16
	W = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = W
	y = w + -8
	X = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = X
	o = 0
	if n == o {
		k = o
		e = f
		l = o
		goto c
	}
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(h+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 8))) = Y
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(h+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+96)), 0, 8))) = Z
	aa = *J(p.Add(a, u(x)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = aa
	ab = *J(p.Add(a, u(y)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8))) = ab
	z = 0
	k = z
	e = f
	l = z
	goto c
e:
	Fn29814(m, b+108)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	s = Fn40028(m, e, f, l3, b+108)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	switch s + -1 {
	case 0:
		q = s
		goto f
	case 1:
		r = f
		goto d
	default:
	}
	goto h
}
func Fn40080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var A, b, g, B, k, e, l, r, f, C, s, E, n, F, G, H i
	var K, t, h, w, x, y, o, z, L, N, O, q, P, Q, R i
	var c, S, T, U, V, W, X, Y, Z, aa, ab, ac j
	var ad d
	_, _ = N, P
	A = m.G0
	b = A - 144
	m.G0 = b
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 8))) = c
	*J(p.Add(a, v(u(b))+88)) = c
	g = 10841320
	*I(p.Add(a, v(u(b))+80)) = g
	*J(p.Add(a, v(u(b))+72)) = c
	*J(p.Add(a, v(u(b))+64)) = c
	*I(p.Add(a, v(u(b))+56)) = g
	*J(p.Add(a, v(u(b))+48)) = c
	*J(p.Add(a, v(u(b))+40)) = c
	*I(p.Add(a, v(u(b))+32)) = g
	*J(p.Add(a, v(u(b))+24)) = c
	*J(p.Add(a, v(u(b))+16)) = c
	*I(p.Add(a, v(u(b))+8)) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 8))) = c
	*J(p.Add(a, v(u(b))+128)) = c
	*I(p.Add(a, v(u(b))+120)) = g
	*I(p.Add(a, v(u(b))+116)) = 0
	*J(p.Add(a, v(u(b))+108)) = 0
	Fn37562(m, b+108, 2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = 2
	e = l1
	l = 1
c:
	r = e
d:
	f = r + 24
	if f != l2 {
		goto e
	}
	q = k
f:
	P = Fn29799(m, b+108)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if q != 0 {
		goto g
	}
	Fn40054(m, l0, l2+-48, l2+-24, b+32, b+8, l1+24, b+80, b+56, l3, l4)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
g:
	m.G0 = b + 144
	return q
a:
	L = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	N = Fn29799(m, b+108)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
b:
	return 0
h:
	n = l & 1
	if n != 0 {
		goto i
	}
	F = *I(p.Add(a, v(u(b))+108))
	G = *I(p.Add(a, v(u(b))+112))
	Fn40054(m, l0, b+120, e, b+32, b+8, f, F, G+-24, l3, l4)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
i:
	ad = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	Fn40035(m, l0, e, f, b+108, n, base.F64_eq(ad, d(0)))
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	S = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+128)), 0, 8))) = S
	t = 16
	T = *J(p.Add(a, base.MemoryEA(m, v(u(e+t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8))) = T
	h = *I(p.Add(a, v(u(b))+108))
	U = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = U
	V = *J(p.Add(a, base.MemoryEA(m, v(u(h+t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = V
	w = *I(p.Add(a, v(u(b))+112))
	x = w + -16
	W = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = W
	y = w + -8
	X = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = X
	o = 0
	if n == o {
		k = o
		e = f
		l = o
		goto c
	}
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(h+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 8))) = Y
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(h+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+96)), 0, 8))) = Z
	aa = *J(p.Add(a, u(x)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = aa
	ab = *J(p.Add(a, u(y)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8))) = ab
	z = 0
	k = z
	e = f
	l = z
	goto c
e:
	Fn29814(m, b+108)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	s = Fn40028(m, e, f, l3, b+108)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	switch s + -1 {
	case 0:
		q = s
		goto f
	case 1:
		r = f
		goto d
	default:
	}
	goto h
}
func Fn40518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 float64, l5 float64, l6 float64) {
	a := m.M
	var as, y, K, at, bp, L, bq, au, av, N, aw, br, O, bs, ax, z d
	var ay, P, az, bt, Q, bu, aA, aB, R, aC, bv, S, bw, aD, A, T d
	var U, C, V, W, E, X, Y, F, Z, aa, aE, ab, aF, bx, ac, by d
	var aG, aH, ad, aI, bz, ae, bA, aJ, aK, af, aL, bB, ag, bC, aM, aN d
	var ah, aO, bD, ai, bE, aP, aQ, aj, aR, bF, ak, bG, aS, aT, al, aU d
	var bH, am, bI, aV d
	var bJ, c, l, n, o, an, aW, aX, bK, bL, aY, aZ, e, ao, a0, a1 i
	var bM, bN, a2, a3, f, ap, a4, a5, bO, bP, a6, a7, w, aq, a8, a9 i
	var bQ, bR, ba, bb, x, q, r, g, s, bc, bd, ar, h, be, bS, bf i
	var t, k, bg, bh, bi, bj, bT i
	var bk, bl, bm, G, H, bn, bo j
	as = d(0)
	bJ = m.G0
	c = bJ - 128
	m.G0 = c
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8))) = l6
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 8))) = l5
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = l4
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = l3
	y = base.F64_sub(l6, l5)
	*D(p.Add(a, v(u(c))+80)) = y
	*D(p.Add(a, v(u(c))+72)) = base.F64_sub(l3, l5)
	l = c + 72
	K = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	if base.F64_lt(K, as) == 0 {
		L = K
		goto l
	}
	at = base.F64_neg(K)
	*D(p.Add(a, v(u(l))+8)) = at
	bp = *D(p.Add(a, u(l)))
	*D(p.Add(a, u(l))) = base.F64_neg(bp)
	L = at
l:
	if base.F64_eq(L, d(0)) != 0 {
		au = as
		goto m
	}
	bq = *D(p.Add(a, u(l)))
	au = base.F64_div(base.F64_mul(bq, d(1e+06)), L)
m:
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8))) = au
	*D(p.Add(a, v(u(c))+56)) = y
	*D(p.Add(a, v(u(c))+48)) = base.F64_sub(l4, l5)
	n = c + 48
	av = d(0)
	N = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	if base.F64_lt(N, av) == 0 {
		O = N
		goto n
	}
	aw = base.F64_neg(N)
	*D(p.Add(a, v(u(n))+8)) = aw
	br = *D(p.Add(a, u(n)))
	*D(p.Add(a, u(n))) = base.F64_neg(br)
	O = aw
n:
	if base.F64_eq(O, d(0)) != 0 {
		ax = av
		goto o
	}
	bs = *D(p.Add(a, u(n)))
	ax = base.F64_div(base.F64_mul(bs, d(1e+06)), O)
o:
	*D(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 8))) = ax
	z = base.F64_sub(l4, l3)
	*D(p.Add(a, v(u(c))+32)) = z
	*D(p.Add(a, v(u(c))+24)) = base.F64_sub(l5, l3)
	o = c + 24
	ay = d(0)
	P = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	if base.F64_lt(P, ay) == 0 {
		Q = P
		goto p
	}
	az = base.F64_neg(P)
	*D(p.Add(a, v(u(o))+8)) = az
	bt = *D(p.Add(a, u(o)))
	*D(p.Add(a, u(o))) = base.F64_neg(bt)
	Q = az
p:
	if base.F64_eq(Q, d(0)) != 0 {
		aA = ay
		goto q
	}
	bu = *D(p.Add(a, u(o)))
	aA = base.F64_div(base.F64_mul(bu, d(1e+06)), Q)
q:
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 8))) = aA
	*D(p.Add(a, v(u(c))+8)) = z
	*D(p.Add(a, u(c))) = base.F64_sub(l6, l3)
	aB = d(0)
	R = *D(p.Add(a, v(u(c))+8))
	if base.F64_lt(R, aB) == 0 {
		S = R
		goto r
	}
	aC = base.F64_neg(R)
	*D(p.Add(a, v(u(c))+8)) = aC
	bv = *D(p.Add(a, u(c)))
	*D(p.Add(a, u(c))) = base.F64_neg(bv)
	S = aC
r:
	if base.F64_eq(S, d(0)) != 0 {
		aD = aB
		goto s
	}
	bw = *D(p.Add(a, u(c)))
	aD = base.F64_div(base.F64_mul(bw, d(1e+06)), S)
s:
	*D(p.Add(a, v(u(c))+16)) = aD
	an = c + 120
	aW = c + 104
	aX = c + 96
	bK = Fn29370(m, an, aW)
	a = m.M
	if bK == 0 {
		goto t
	}
	e = 1
a:
	ao = c + 112
	a0 = c + 104
	a1 = c + 96
	bM = Fn29370(m, ao, a0)
	a = m.M
	if bM == 0 {
		goto u
	}
	f = 1
b:
	ap = c + 104
	a4 = c + 120
	a5 = c + 112
	bO = Fn29370(m, ap, a4)
	a = m.M
	if bO == 0 {
		goto v
	}
	w = 1
c:
	aq = c + 96
	a8 = c + 120
	a9 = c + 112
	bQ = Fn29370(m, aq, a8)
	a = m.M
	if bQ == 0 {
		goto w
	}
	x = 1
d:
	switch e + -1 {
	case 0:
		goto x
	default:
	case 2:
		goto y
	}
z:
	switch f + -1 {
	case 0:
		goto A
	default:
	case 2:
		goto B
	}
	if 0 < e {
		goto C
	}
	if f < 1 {
		goto D
	}
C:
	if e < 4 {
		goto e
	}
	if f < 4 {
		goto e
	}
D:
	bc = 0
	G = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = G
	*J(p.Add(a, v(u(l0))+16)) = G
	*I(p.Add(a, u(l0))) = bc
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = G
	*J(p.Add(a, v(u(l0))+40)) = G
	bd = 10841320
	*I(p.Add(a, v(u(l0))+8)) = bd
	*I(p.Add(a, v(u(l0))+32)) = bd
	ar = bc
E:
	h = l0 + ar
	H = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(h+72)), 0, 8))) = H
	bn = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(h+64)), 0, 8))) = bn
	be = 56
	*J(p.Add(a, base.MemoryEA(m, v(u(h+be)), 0, 8))) = H
	*J(p.Add(a, base.MemoryEA(m, v(u(h+80)), 0, 8))) = H
	bS = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h+104)), 0, 1))) = b(bS)
	*J(p.Add(a, base.MemoryEA(m, v(u(h+96)), 0, 8))) = H
	*J(p.Add(a, base.MemoryEA(m, v(u(h+88)), 0, 8))) = bn
	bf = ar + be
	if bf != 112 {
		ar = bf
		goto E
	}
F:
	m.G0 = c + 128
	return
t:
	bL = Fn29370(m, an, aX)
	a = m.M
	if bL != 0 {
		e = 3
		goto a
	}
	A = *D(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8)))
	T = *D(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 8)))
	U = *D(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 8)))
	if base.F64_lt(T, U) == 0 {
		goto G
	}
	if base.F64_lt(A, T) != 0 {
		goto f
	}
	if base.F64_gt(A, U) != 0 {
		goto H
	}
	aY = 2
I:
	e = aY
	goto a
f:
	e = 0
	goto a
G:
	if base.F64_gt(A, T) != 0 {
		goto f
	}
	if base.F64_lt(A, U) != 0 {
		goto J
	}
	aZ = 2
K:
	e = aZ
	goto a
H:
	aY = 4
	goto I
J:
	aZ = 4
	goto K
u:
	bN = Fn29370(m, ao, a1)
	a = m.M
	if bN != 0 {
		f = 3
		goto b
	}
	C = *D(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8)))
	V = *D(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 8)))
	W = *D(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 8)))
	if base.F64_lt(V, W) == 0 {
		goto L
	}
	if base.F64_lt(C, V) != 0 {
		goto g
	}
	if base.F64_gt(C, W) != 0 {
		goto M
	}
	a2 = 2
N:
	f = a2
	goto b
g:
	f = 0
	goto b
L:
	if base.F64_gt(C, V) != 0 {
		goto g
	}
	if base.F64_lt(C, W) != 0 {
		goto O
	}
	a3 = 2
P:
	f = a3
	goto b
M:
	a2 = 4
	goto N
O:
	a3 = 4
	goto P
v:
	bP = Fn29370(m, ap, a5)
	a = m.M
	if bP != 0 {
		w = 3
		goto c
	}
	E = *D(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8)))
	X = *D(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 8)))
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 8)))
	if base.F64_lt(X, Y) == 0 {
		goto Q
	}
	if base.F64_lt(E, X) != 0 {
		goto h
	}
	if base.F64_gt(E, Y) != 0 {
		goto R
	}
	a6 = 2
S:
	w = a6
	goto c
h:
	w = 0
	goto c
Q:
	if base.F64_gt(E, X) != 0 {
		goto h
	}
	if base.F64_lt(E, Y) != 0 {
		goto T
	}
	a7 = 2
U:
	w = a7
	goto c
R:
	a6 = 4
	goto S
T:
	a7 = 4
	goto U
w:
	bR = Fn29370(m, aq, a9)
	a = m.M
	if bR != 0 {
		x = 3
		goto d
	}
	F = *D(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8)))
	Z = *D(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 8)))
	aa = *D(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 8)))
	if base.F64_lt(Z, aa) == 0 {
		goto V
	}
	if base.F64_lt(F, Z) != 0 {
		goto i
	}
	if base.F64_gt(F, aa) != 0 {
		goto W
	}
	ba = 2
X:
	x = ba
	goto d
i:
	x = 0
	goto d
V:
	if base.F64_gt(F, Z) != 0 {
		goto i
	}
	if base.F64_lt(F, aa) != 0 {
		goto Y
	}
	bb = 2
Z:
	x = bb
	goto d
W:
	ba = 4
	goto X
Y:
	bb = 4
	goto Z
j:
	aK = d(0)
	af = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	if base.F64_lt(af, aK) == 0 {
		ag = af
		goto aa
	}
	aL = base.F64_neg(af)
	*D(p.Add(a, v(u(g))+8)) = aL
	bB = *D(p.Add(a, u(g)))
	*D(p.Add(a, u(g))) = base.F64_neg(bB)
	ag = aL
aa:
	if base.F64_eq(ag, d(0)) != 0 {
		aM = aK
		goto ab
	}
	bC = *D(p.Add(a, u(g)))
	aM = base.F64_div(base.F64_mul(bC, d(1e+06)), ag)
ab:
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8))) = aM
	goto z
y:
	bk = 4607182418800017408
	*J(p.Add(a, v(u(c))+80)) = bk
	*J(p.Add(a, v(u(c))+72)) = bk
	r = c + 72
	aH = d(0)
	ad = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	if base.F64_lt(ad, aH) == 0 {
		ae = ad
		goto ac
	}
	aI = base.F64_neg(ad)
	*D(p.Add(a, v(u(r))+8)) = aI
	bz = *D(p.Add(a, u(r)))
	*D(p.Add(a, u(r))) = base.F64_neg(bz)
	ae = aI
ac:
	if base.F64_eq(ae, d(0)) != 0 {
		aJ = aH
		goto ad
	}
	bA = *D(p.Add(a, u(r)))
	aJ = base.F64_div(base.F64_mul(bA, d(1e+06)), ae)
ad:
	*D(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 8))) = aJ
	*J(p.Add(a, v(u(c))+8)) = 4607182418800017408
	*J(p.Add(a, u(c))) = 0
	g = c
	goto j
x:
	*J(p.Add(a, v(u(c))+80)) = 4607182418800017408
	*J(p.Add(a, v(u(c))+72)) = 0
	q = c + 72
	aE = d(0)
	ab = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	if base.F64_lt(ab, aE) == 0 {
		ac = ab
		goto ae
	}
	aF = base.F64_neg(ab)
	*D(p.Add(a, v(u(q))+8)) = aF
	bx = *D(p.Add(a, u(q)))
	*D(p.Add(a, u(q))) = base.F64_neg(bx)
	ac = aF
ae:
	if base.F64_eq(ac, d(0)) != 0 {
		aG = aE
		goto af
	}
	by = *D(p.Add(a, u(q)))
	aG = base.F64_div(base.F64_mul(by, d(1e+06)), ac)
af:
	*D(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 8))) = aG
	*J(p.Add(a, v(u(c))+32)) = 4607182418800017408
	*J(p.Add(a, v(u(c))+24)) = 0
	g = c + 24
	goto j
e:
	if base.F64_lt(z, d(0)) != 0 {
		goto ag
	}
	bg = 0
ah:
	if base.F64_gt(z, d(0)) != 0 {
		goto ai
	}
	bh = bg
aj:
	if base.F64_lt(y, d(0)) != 0 {
		goto ak
	}
	bi = 0
al:
	if base.F64_gt(y, d(0)) != 0 {
		goto am
	}
	bj = bi
an:
	Fn30948(m, l0, l1, l2, base.B2i32(bh != bj), e, f, w, x, c+72, c+48, c+24, c)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto ao
	}
	goto F
k:
	aT = d(0)
	al = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	if base.F64_lt(al, aT) == 0 {
		am = al
		goto ap
	}
	aU = base.F64_neg(al)
	*D(p.Add(a, v(u(k))+8)) = aU
	bH = *D(p.Add(a, u(k)))
	*D(p.Add(a, u(k))) = base.F64_neg(bH)
	am = aU
ap:
	if base.F64_eq(am, d(0)) != 0 {
		aV = aT
		goto aq
	}
	bI = *D(p.Add(a, u(k)))
	aV = base.F64_div(base.F64_mul(bI, d(1e+06)), am)
aq:
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8))) = aV
	goto e
A:
	*J(p.Add(a, v(u(c))+56)) = 4607182418800017408
	*J(p.Add(a, v(u(c))+48)) = 0
	t = c + 48
	aQ = d(0)
	aj = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	if base.F64_lt(aj, aQ) == 0 {
		ak = aj
		goto ar
	}
	aR = base.F64_neg(aj)
	*D(p.Add(a, v(u(t))+8)) = aR
	bF = *D(p.Add(a, u(t)))
	*D(p.Add(a, u(t))) = base.F64_neg(bF)
	ak = aR
ar:
	if base.F64_eq(ak, d(0)) != 0 {
		aS = aQ
		goto as
	}
	bG = *D(p.Add(a, u(t)))
	aS = base.F64_div(base.F64_mul(bG, d(1e+06)), ak)
as:
	*D(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 8))) = aS
	bo = 4607182418800017408
	*J(p.Add(a, v(u(c))+32)) = bo
	*J(p.Add(a, v(u(c))+24)) = bo
	k = c + 24
	goto k
B:
	bl = 4607182418800017408
	*J(p.Add(a, v(u(c))+56)) = bl
	*J(p.Add(a, v(u(c))+48)) = bl
	s = c + 48
	aN = d(0)
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	if base.F64_lt(ah, aN) == 0 {
		ai = ah
		goto at
	}
	aO = base.F64_neg(ah)
	*D(p.Add(a, v(u(s))+8)) = aO
	bD = *D(p.Add(a, u(s)))
	*D(p.Add(a, u(s))) = base.F64_neg(bD)
	ai = aO
at:
	if base.F64_eq(ai, d(0)) != 0 {
		aP = aN
		goto au
	}
	bE = *D(p.Add(a, u(s)))
	aP = base.F64_div(base.F64_mul(bE, d(1e+06)), ai)
au:
	*D(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 8))) = aP
	bm = 4607182418800017408
	*J(p.Add(a, v(u(c))+8)) = bm
	*J(p.Add(a, u(c))) = bm
	k = c
	goto k
ag:
	bg = -1
	goto ah
ai:
	bh = 1
	goto aj
ak:
	bi = -1
	goto al
am:
	bj = 1
	goto an
ao:
	return
}
func Fn41965(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 int32, l5 int32) {
	a := m.M
	var aQ, o, aR, aS, aT, aU, aV, V, aW, x, am, aX, y, W, aY, aZ i
	var z, X, a0, an, L, a1, a2, a3, a4, a5, A, Y, ao, ap, N, C i
	var O i
	var a6, Z, aa, a7, aq, a8, ab, a9, ar, ba, E, bb, ac, h, k, as d
	var e, at, s, au, av, F, aw, ad, ax, ay, G, bc, b, bd, P, Q d
	var be, bf, bg, bh, q, R, az, bi, ae, bj, S, T, bk, bl, bm, bn d
	var r, aA, aB, af, aC, aD, bo, c, l, aE, f, aF, t, aG, aH, H d
	var aI, ag, aJ, aK, U, aL, aM, ah, bp, n, w, bq, br, bs, K, bt d
	var ai, g, aN, bu, aO d
	var aj, bv, ak, aP, al j
	_, _ = a4, a5
	aQ = m.G0
	o = aQ - 32
	m.G0 = o
	aR = base.AtomicLoad32_8u(m, i(0), i(18372416))
	if aR&1 != 0 {
		goto h
	}
	aS = Fn8947(m, 18372416)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto d
	}
	if aS == 0 {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18372408, 8))) = 4609753056924675352
	Fn8949(m, 18372416)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto d
	}
h:
	a6 = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	Z = base.F64_sub(a6, l3)
	aa = Fn33775(m, l2, Z)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto d
	}
	if base.F64_eq(aa, d(0)) != 0 {
		goto o
	}
	a7 = *D(p.Add(a, v(u(l0))+8))
	V = base.F64_lt(a7, d(0))
	if V != 0 {
		goto p
	}
	aq = aa
q:
	a8 = *D(p.Add(a, v(u(l0))+24))
	ab = base.F64_div(aq, a8)
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = ab
	a9 = *D(p.Add(a, v(u(l0))+16))
	ar = base.F64_sub(a9, base.F64_mul(ab, ab))
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))))
	if aW != 1 {
		goto r
	}
	ba = *D(p.Add(a, v(u(l0))+8))
	E = base.F64_div(ar, ba)
	*D(p.Add(a, u(l5))) = E
	bb = *D(p.Add(a, u(l0)))
	if base.F64_gt(base.F64_abs(base.F64_sub(bb, base.F64_abs(E))), d(1e-07)) == 0 {
		goto s
	}
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	h = base.F64_mul(E, d(0.5))
	aj = base.I64_reinterpret_f64(h)
	x = base.I32_wrap_i64(j(v(aj)>>32)) & 2147483647
	if u(x) < 1072693248 {
		goto t
	}
	if x+-1072693248|base.I32_wrap_i64(aj) != 0 {
		goto u
	}
	G = base.F64_add(base.F64_mul(h, d(1.5707963267948966)), d(7.52316384526264e-37))
e:
	if base.F64_lt(ac, d(1e-07)) != 0 {
		af = G
		goto i
	}
	bc = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	am = -15
	b = G
v:
	aX = m.G0
	y = aX - 16
	m.G0 = y
	W = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(W) {
		goto w
	}
	if u(W) < 1045430272 {
		q = b
		goto b
	}
	bd = Fn11985(m, b, d(0), 0)
	a = m.M
	q = bd
b:
	m.G0 = y + 16
	R = base.F64_mul(ac, q)
	az = d(1)
	bi = Fn9283(m, base.F64_div(base.F64_sub(d(1), R), base.F64_add(R, az)))
	a = m.M
	ae = base.F64_sub(az, base.F64_mul(R, R))
	aZ = m.G0
	z = aZ - 16
	m.G0 = z
	X = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(X) {
		goto x
	}
	if u(X) < 1044816030 {
		r = d(1)
		goto c
	}
	bj = Fn11982(m, b, d(0))
	a = m.M
	r = bj
c:
	m.G0 = z + 16
	aA = base.F64_mul(base.F64_div(base.F64_mul(ae, base.F64_mul(ae, d(0.5))), r), base.F64_add(base.F64_mul(base.F64_div(d(0.5), ac), bi), base.F64_sub(base.F64_div(E, bc), base.F64_div(q, ae))))
	aB = base.F64_add(b, aA)
	if base.F64_gt(base.F64_abs(aA), d(1e-10)) == 0 {
		af = aB
		goto i
	}
	an = am + 1
	if an != 0 {
		am = an
		b = aB
		goto v
	}
	*J(p.Add(a, u(l5))) = 9218868437227405312
y:
	L = Fn41819(m, o+16, -20)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = 463856468123
	*I(p.Add(a, v(u(o))+4)) = 570491
	*I(p.Add(a, u(o))) = 247782
	Fn41820(m, L, o)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return
j:
	m.G0 = o + 32
	return
o:
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = 0
	aN = *D(p.Add(a, base.MemoryEA(m, 0, 18372408, 8)))
	bu = *D(p.Add(a, v(u(l0))+8))
	if base.F64_gt(bu, d(0)) != 0 {
		goto A
	}
	aO = base.F64_neg(aN)
B:
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = aO
	goto j
p:
	aq = base.F64_neg(aa)
	goto q
k:
	bp = *D(p.Add(a, v(u(l0))+8))
	if V != 0 {
		goto C
	}
	n = l2
D:
	if V != 0 {
		goto E
	}
	w = Z
F:
	if base.F64_eq(w, w)&base.F64_eq(n, n) != 0 {
		goto G
	}
	g = base.F64_add(n, w)
a:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_div(g, bp)
	goto j
f:
	*D(p.Add(a, u(l5))) = ah
	goto k
r:
	bo = *D(p.Add(a, v(u(l0))+32))
	c = base.F64_div(ar, bo)
	*D(p.Add(a, u(l5))) = c
	if base.F64_le(base.F64_abs(c), d(1)) == 0 {
		goto H
	}
	ak = base.I64_reinterpret_f64(c)
	A = base.I32_wrap_i64(j(v(ak)>>32)) & 2147483647
	if u(A) < 1072693248 {
		goto I
	}
	if A+-1072693248|base.I32_wrap_i64(ak) != 0 {
		goto J
	}
	U = base.F64_add(base.F64_mul(c, d(1.5707963267948966)), d(7.52316384526264e-37))
g:
	ah = U
	goto f
s:
	aC = *D(p.Add(a, base.MemoryEA(m, 0, 18372408, 8)))
	if base.F64_lt(E, d(0)) != 0 {
		goto K
	}
	aD = aC
L:
	ah = aD
	goto f
t:
	if 1071644671 < u(x) {
		goto M
	}
	if u(x+-1048576) < 1044381696 {
		ay = h
		goto l
	}
	k = base.F64_mul(h, h)
	G = base.F64_add(base.F64_mul(h, base.F64_div(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1)))), h)
	goto e
u:
	G = base.F64_div(d(0), base.F64_sub(h, h))
	goto e
l:
	G = ay
	goto e
M:
	as = d(1)
	e = base.F64_mul(base.F64_sub(as, base.F64_abs(h)), d(0.5))
	at = base.F64_div(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), as))
	s = base.F64_sqrt(e)
	if u(x) < 1072640819 {
		goto N
	}
	au = base.F64_add(base.F64_mul(s, at), s)
	ad = base.F64_sub(d(1.5707963267948966), base.F64_add(base.F64_add(au, au), d(-6.123233995736766e-17)))
O:
	if aj < 0 {
		goto P
	}
	ax = ad
Q:
	ay = ax
	goto l
N:
	av = d(0.7853981633974483)
	F = base.F64_reinterpret_i64(base.I64_reinterpret_f64(s) & -4294967296)
	aw = base.F64_div(base.F64_sub(e, base.F64_mul(F, F)), base.F64_add(s, F))
	ad = base.F64_add(base.F64_sub(base.F64_sub(av, base.F64_add(F, F)), base.F64_sub(base.F64_mul(base.F64_add(s, s), at), base.F64_sub(d(6.123233995736766e-17), base.F64_add(aw, aw)))), av)
	goto O
P:
	ax = base.F64_neg(ad)
	goto Q
i:
	*D(p.Add(a, u(l5))) = af
	if base.F64_ne(af, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto k
	}
	goto y
w:
	if !(u(W) < 2146435072) {
		q = base.F64_sub(b, b)
		goto b
	}
	aY = Fn11984(m, b, y)
	a = m.M
	P = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	Q = *D(p.Add(a, u(y)))
	switch aY & 3 {
	default:
	case 1:
		goto R
	case 2:
		goto S
	case 3:
		goto T
	}
	be = Fn11985(m, Q, P, 1)
	a = m.M
	q = be
	goto b
T:
	bh = Fn11982(m, Q, P)
	a = m.M
	q = base.F64_neg(bh)
	goto b
S:
	bg = Fn11985(m, Q, P, 1)
	a = m.M
	q = base.F64_neg(bg)
	goto b
R:
	bf = Fn11982(m, Q, P)
	a = m.M
	q = bf
	goto b
x:
	if !(u(X) < 2146435072) {
		r = base.F64_sub(b, b)
		goto c
	}
	a0 = Fn11984(m, b, z)
	a = m.M
	S = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	T = *D(p.Add(a, u(z)))
	switch a0 & 3 {
	default:
	case 1:
		goto U
	case 2:
		goto V
	case 3:
		goto W
	}
	bk = Fn11982(m, T, S)
	a = m.M
	r = bk
	goto c
W:
	bn = Fn11985(m, T, S, 1)
	a = m.M
	r = bn
	goto c
V:
	bm = Fn11982(m, T, S)
	a = m.M
	r = base.F64_neg(bm)
	goto c
U:
	bl = Fn11985(m, T, S, 1)
	a = m.M
	r = base.F64_neg(bl)
	goto c
z:
	a3 = i(m.ExcTag)
	bv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = o
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = 10891920
	a4 = Fn8971(m, L+8)
	a = m.M
	a5 = Fn8959(m, L)
	a = m.M
	{
		m.ExcTag = u(a3)
		m.ExcVals[0] = v(bv)
		m.ExcPending = 1
	}
	goto d
K:
	aD = base.F64_neg(aC)
	goto L
H:
	aL = *D(p.Add(a, base.MemoryEA(m, 0, 18372408, 8)))
	if base.F64_lt(c, d(0)) != 0 {
		goto X
	}
	aM = aL
Y:
	ah = aM
	goto f
I:
	if 1071644671 < u(A) {
		goto Z
	}
	if u(A+-1048576) < 1044381696 {
		aK = c
		goto m
	}
	l = base.F64_mul(c, c)
	U = base.F64_add(base.F64_mul(c, base.F64_div(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1)))), c)
	goto g
J:
	U = base.F64_div(d(0), base.F64_sub(c, c))
	goto g
m:
	U = aK
	goto g
Z:
	aE = d(1)
	f = base.F64_mul(base.F64_sub(aE, base.F64_abs(c)), d(0.5))
	aF = base.F64_div(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), aE))
	t = base.F64_sqrt(f)
	if u(A) < 1072640819 {
		goto aa
	}
	aG = base.F64_add(base.F64_mul(t, aF), t)
	ag = base.F64_sub(d(1.5707963267948966), base.F64_add(base.F64_add(aG, aG), d(-6.123233995736766e-17)))
ab:
	if ak < 0 {
		goto ac
	}
	aJ = ag
ad:
	aK = aJ
	goto m
aa:
	aH = d(0.7853981633974483)
	H = base.F64_reinterpret_i64(base.I64_reinterpret_f64(t) & -4294967296)
	aI = base.F64_div(base.F64_sub(f, base.F64_mul(H, H)), base.F64_add(t, H))
	ag = base.F64_add(base.F64_sub(base.F64_sub(aH, base.F64_add(H, H)), base.F64_sub(base.F64_mul(base.F64_add(t, t), aF), base.F64_sub(d(6.123233995736766e-17), base.F64_add(aI, aI)))), aH)
	goto ab
ac:
	aJ = base.F64_neg(ag)
	goto ad
X:
	aM = base.F64_neg(aL)
	goto Y
C:
	n = base.F64_neg(l2)
	goto D
E:
	w = base.F64_neg(Z)
	goto F
G:
	aP = base.I64_reinterpret_f64(w)
	Y = base.I32_wrap_i64(j(v(aP) >> 32))
	ao = base.I32_wrap_i64(aP)
	if Y+-1072693248|ao == 0 {
		bq = Fn11980(m, n)
		a = m.M
		g = bq
		goto a
	}
	ap = i(u(Y)>>30) & 2
	al = base.I64_reinterpret_f64(n)
	N = ap | base.I32_wrap_i64(j(v(al)>>63))
	C = base.I32_wrap_i64(j(v(al)>>32)) & 2147483647
	if C|base.I32_wrap_i64(al) != 0 {
		goto ae
	}
	switch N {
	default:
		ai = n
	case 2:
		goto af
	case 3:
		goto ag
	}
n:
	g = ai
	goto a
ae:
	O = Y & 2147483647
	if O|ao != 0 {
		goto ah
	}
	g = base.F64_copysign(d(1.5707963267948966), n)
	goto a
ag:
	g = d(-3.141592653589793)
	goto a
af:
	g = d(3.141592653589793)
	goto a
ah:
	if O != 2146435072 {
		goto ai
	}
	if C == 2146435072 {
		br = *D(p.Add(a, base.MemoryEA(m, v(u(N<<3)), 9826144, 8)))
		g = br
		goto a
	}
	bt = *D(p.Add(a, base.MemoryEA(m, v(u(N<<3)), 9826176, 8)))
	ai = bt
	goto n
ai:
	if C == 2146435072 {
		goto aj
	}
	if u(C) <= u(O+67108864) {
		goto ak
	}
aj:
	g = base.F64_copysign(d(1.5707963267948966), n)
	goto a
ak:
	if ap == 0 {
		goto al
	}
	if u(C+67108864) < u(O) {
		K = d(0)
		goto am
	}
al:
	bs = Fn11980(m, base.F64_abs(base.F64_div(n, w)))
	a = m.M
	K = bs
am:
	switch N {
	default:
		ai = K
		goto n
	case 1:
		goto an
	case 2:
		goto ao
	case 3:
	}
	g = base.F64_add(base.F64_add(K, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto a
ao:
	g = base.F64_sub(d(3.141592653589793), base.F64_add(K, d(-1.2246467991473532e-16)))
	goto a
an:
	g = base.F64_neg(K)
	goto a
A:
	aO = aN
	goto B
}
func Fn42420(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var x, y, a1, am, an, n, ao, o, ap, aq, ar, as, at, au, av, aw d
	var ax, A, c, W, X, a2, ay, e, a3, N, O, a4, a5, a6, a7, q d
	var az, aA, a8, z, a9, ba, bb, bc, P, bd, Q, be, bf, bg, aB, aC d
	var aD, bh, bi, B, Y, bj, bk, bl, bm, bn, aE, bo, aF, b, h, f d
	var Z, g, aG, aH, bp, bq, aI, aJ, aa, ab, aK, aL, aM, l, br, R d
	var S, bs, bt, bu, bv, r, bw, bx, ac, T, by, bz, bA, bB, s, C d
	var aN, ad, aO, aP, ae, aQ, bC, U, V, bD, bE, bF, bG, t, aR, aS d
	var aT d
	var bH, bI, bJ, bK, aU, aV, bL, E, af, bM, bN, F, ag, bO, G, aW i
	var bP, aX, w, H, aY, bQ, I, ah, bR, bS, K, ai, bT, bU, L, aj i
	var bV i
	var ak, al, bW, aZ, a0 j
	_ = bP
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	bH = base.AtomicLoad32_8u(m, i(0), i(18374544))
	if bH&1 != 0 {
		goto i
	}
	bI = Fn8947(m, 18374544)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto j
	}
	if bI == 0 {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18374536, 8))) = 4605249457297304856
	Fn8949(m, 18374544)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto j
	}
i:
	a1 = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 8)))
	am = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 312, 8)))
	an = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 352, 8)))
	n = base.F64_mul(y, y)
	ao = d(5)
	o = base.F64_mul(x, x)
	ap = d(-10)
	aq = base.F64_mul(x, base.F64_add(base.F64_mul(base.F64_mul(n, ao), n), base.F64_mul(o, base.F64_add(o, base.F64_mul(n, ap)))))
	ar = *D(p.Add(a, v(u(l0))+344))
	as = d(3)
	at = base.F64_sub(base.F64_mul(base.F64_mul(y, as), o), base.F64_mul(y, n))
	au = *D(p.Add(a, v(u(l0))+336))
	av = base.F64_sub(base.F64_mul(x, o), base.F64_mul(base.F64_mul(n, as), x))
	aw = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 360, 8)))
	ax = base.F64_mul(y, base.F64_add(base.F64_mul(base.F64_mul(o, ao), o), base.F64_mul(n, base.F64_add(n, base.F64_mul(o, ap)))))
	A = *D(p.Add(a, v(u(l0))+304))
	c = base.F64_add(am, base.F64_div(base.F64_add(x, base.F64_add(base.F64_mul(an, aq), base.F64_sub(base.F64_sub(base.F64_mul(ar, at), base.F64_mul(au, av)), base.F64_mul(aw, ax)))), A))
	W = *D(p.Add(a, v(u(l0))+320))
	X = *D(p.Add(a, v(u(l1))+16))
	a2 = *D(p.Add(a, v(u(l0))+328))
	ay = *D(p.Add(a, base.MemoryEA(m, 0, 18374536, 8)))
	aU = -21
	e = base.F64_sub(base.F64_add(a1, c), am)
l:
	aV = aU + 1
	if aV == 0 {
		l = e
		goto m
	}
	bL = m.G0
	E = bL - 16
	m.G0 = E
	af = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(af) {
		goto n
	}
	if u(af) < 1045430272 {
		q = e
		goto a
	}
	a3 = Fn11985(m, e, d(0), 0)
	a = m.M
	q = a3
a:
	m.G0 = E + 16
	az = base.F64_mul(X, q)
	aA = d(1)
	a8 = Fn9283(m, base.F64_div(base.F64_add(az, aA), base.F64_sub(aA, az)))
	a = m.M
	z = base.F64_add(base.F64_mul(e, d(0.5)), ay)
	bN = m.G0
	F = bN - 16
	m.G0 = F
	ag = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(z))>>32)) & 2147483647
	if 1072243195 < u(ag) {
		goto o
	}
	if u(ag) < 1044381696 {
		P = z
		goto f
	}
	a9 = Fn11988(m, z, d(0), 0)
	a = m.M
	P = a9
f:
	m.G0 = F + 16
	bd = Fn9283(m, P)
	a = m.M
	Q = base.F64_add(a2, base.F64_sub(base.F64_mul(W, bd), base.F64_mul(base.F64_mul(W, base.F64_mul(X, d(0.5))), a8)))
	ak = base.I64_reinterpret_f64(Q)
	G = base.I32_wrap_i64(j(v(ak)>>52)) & 2047
	if 63 <= u(G+-969) {
		goto p
	}
	aW = G
q:
	bP = 0
	bg = *D(p.Add(a, k[28]))
	aB = *D(p.Add(a, k[29]))
	aC = base.F64_add(base.F64_mul(Q, bg), aB)
	aD = base.F64_sub(aC, aB)
	bh = *D(p.Add(a, k[30]))
	bi = *D(p.Add(a, k[31]))
	B = base.F64_add(base.F64_mul(aD, bh), base.F64_add(base.F64_mul(aD, bi), Q))
	Y = base.F64_mul(B, B)
	bj = *D(p.Add(a, k[32]))
	bk = *D(p.Add(a, k[33]))
	bl = *D(p.Add(a, k[34]))
	bm = *D(p.Add(a, k[35]))
	al = base.I64_reinterpret_f64(aC)
	aX = base.I32_wrap_i64(al) << 4 & 2032
	bn = *D(p.Add(a, base.MemoryEA(m, v(u(aX)), 9729496, 8)))
	aE = base.F64_add(base.F64_mul(base.F64_mul(Y, Y), base.F64_add(base.F64_mul(B, bj), bk)), base.F64_add(base.F64_mul(Y, base.F64_add(base.F64_mul(B, bl), bm)), base.F64_add(bn, B)))
	bW = *J(p.Add(a, base.MemoryEA(m, v(u(aX+i(k[36]))), 0, 8)))
	aZ = bW + al<<45
	if aW != 0 {
		goto r
	}
	bo = Fn11977(m, aE, aZ, al)
	a = m.M
	b = bo
b:
	a0 = base.I64_reinterpret_f64(b)
	w = base.I32_wrap_i64(j(v(a0)>>32)) & 2147483647
	if u(w) < 1141899264 {
		goto s
	}
	if base.F64_ne(b, b) != 0 {
		aa = b
		goto g
	}
	ab = base.F64_copysign(d(1.5707963267948966), b)
k:
	aK = base.F64_sub(ab, ay)
	aL = base.F64_sub(c, base.F64_add(aK, aK))
	aM = base.F64_add(e, aL)
	if base.F64_lt(base.F64_abs(aL), d(1e-10)) == 0 {
		aU = aV
		e = aM
		goto l
	}
	l = aM
m:
	bQ = m.G0
	I = bQ - 16
	m.G0 = I
	ah = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(l))>>32)) & 2147483647
	if 1072243195 < u(ah) {
		goto t
	}
	if u(ah) < 1045430272 {
		r = l
		goto c
	}
	br = Fn11985(m, l, d(0), 0)
	a = m.M
	r = br
c:
	m.G0 = I + 16
	bw = *D(p.Add(a, v(u(l1))+32))
	bx = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 8)))
	ac = base.F64_add(y, base.F64_add(base.F64_mul(aw, aq), base.F64_add(base.F64_mul(an, ax), base.F64_sub(base.F64_mul(ar, base.F64_neg(av)), base.F64_mul(au, at)))))
	T = base.F64_mul(ac, ac)
	bS = m.G0
	K = bS - 16
	m.G0 = K
	ai = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(ai) {
		goto u
	}
	if u(ai) < 1044381696 {
		s = c
		goto h
	}
	by = Fn11988(m, c, d(0), 0)
	a = m.M
	s = by
h:
	m.G0 = K + 16
	C = base.F64_mul(s, s)
	aN = d(5)
	ad = base.F64_mul(A, A)
	aO = base.F64_mul(X, r)
	aP = base.F64_sub(d(1), base.F64_mul(aO, aO))
	ae = base.F64_mul(A, base.F64_mul(bx, base.F64_div(bw, base.F64_mul(aP, base.F64_sqrt(aP)))))
	aQ = d(24)
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_add(base.F64_mul(T, base.F64_sub(base.F64_mul(T, base.F64_div(base.F64_mul(s, base.F64_add(base.F64_mul(C, d(3)), aN)), base.F64_mul(ad, base.F64_mul(ae, aQ)))), base.F64_div(s, base.F64_add(ae, ae)))), l)
	bU = m.G0
	L = bU - 16
	m.G0 = L
	aj = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(aj) {
		goto v
	}
	if u(aj) < 1044816030 {
		t = d(1)
		goto d
	}
	bC = Fn11982(m, c, d(0))
	a = m.M
	t = bC
d:
	m.G0 = L + 16
	aR = base.F64_mul(W, base.F64_mul(A, t))
	aS = base.F64_mul(ad, aR)
	aT = d(1)
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(ac, base.F64_add(base.F64_mul(T, base.F64_add(base.F64_mul(T, base.F64_div(base.F64_add(base.F64_mul(C, base.F64_add(base.F64_mul(C, aQ), d(28))), aN), base.F64_mul(ad, base.F64_mul(aS, d(120))))), base.F64_div(base.F64_add(base.F64_add(C, C), aT), base.F64_mul(aS, d(-6))))), base.F64_div(aT, aR)))
	return
j:
	return
n:
	if !(u(af) < 2146435072) {
		q = base.F64_sub(e, e)
		goto a
	}
	bM = Fn11984(m, e, E)
	a = m.M
	N = *D(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 8)))
	O = *D(p.Add(a, u(E)))
	switch bM & 3 {
	default:
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	}
	a4 = Fn11985(m, O, N, 1)
	a = m.M
	q = a4
	goto a
y:
	a7 = Fn11982(m, O, N)
	a = m.M
	q = base.F64_neg(a7)
	goto a
x:
	a6 = Fn11985(m, O, N, 1)
	a = m.M
	q = base.F64_neg(a6)
	goto a
w:
	a5 = Fn11982(m, O, N)
	a = m.M
	q = a5
	goto a
o:
	if !(u(ag) < 2146435072) {
		P = base.F64_sub(z, z)
		goto f
	}
	bO = Fn11984(m, z, F)
	a = m.M
	ba = *D(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	bb = *D(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8)))
	bc = Fn11988(m, ba, bb, bO&1)
	a = m.M
	P = bc
	goto f
p:
	if !(969 <= u(G)) {
		b = d(1)
		goto b
	}
	if u(G) < 1033 {
		aW = 0
		goto q
	}
	if ak == -4503599627370496 {
		b = d(0)
		goto b
	}
	if G == 2047 {
		b = base.F64_add(Q, d(1))
		goto b
	}
	if !(-1 < ak) {
		be = Fn9792(m, 0)
		a = m.M
		b = be
		goto b
	}
	bf = Fn9791(m, 0)
	a = m.M
	b = bf
	goto b
r:
	aF = base.F64_reinterpret_i64(aZ)
	b = base.F64_add(base.F64_mul(aF, aE), aF)
	goto b
g:
	ab = aa
	goto k
s:
	if 1071382527 < u(w) {
		goto z
	}
	if 1044381696 <= u(w) {
		f = b
		H = -1
		goto e
	}
	aa = b
	goto g
e:
	Z = base.F64_mul(f, f)
	g = base.F64_mul(Z, Z)
	aG = base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	aH = base.F64_mul(Z, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(w) {
		goto A
	}
	ab = base.F64_sub(f, base.F64_mul(f, base.F64_add(aG, aH)))
	goto k
z:
	h = base.F64_abs(b)
	if 1072889855 < u(w) {
		goto B
	}
	if 1072037887 < u(w) {
		goto C
	}
	f = base.F64_div(base.F64_add(base.F64_add(h, h), d(-1)), base.F64_add(h, d(2)))
	H = 0
	goto e
B:
	if 1073971199 < u(w) {
		goto D
	}
	f = base.F64_div(base.F64_add(h, d(-1.5)), base.F64_add(base.F64_mul(h, d(1.5)), d(1)))
	H = 2
	goto e
C:
	f = base.F64_div(base.F64_add(h, d(-1)), base.F64_add(h, d(1)))
	H = 1
	goto e
D:
	f = base.F64_div(d(-1), h)
	H = 3
	goto e
A:
	aY = H << 3
	bp = *D(p.Add(a, base.MemoryEA(m, v(u(aY)), 9826080, 8)))
	bq = *D(p.Add(a, base.MemoryEA(m, v(u(aY)), 9826112, 8)))
	aI = base.F64_sub(bp, base.F64_sub(base.F64_sub(base.F64_mul(f, base.F64_add(aG, aH)), bq), f))
	if a0 < 0 {
		goto E
	}
	aJ = aI
F:
	aa = aJ
	goto g
E:
	aJ = base.F64_neg(aI)
	goto F
t:
	if !(u(ah) < 2146435072) {
		r = base.F64_sub(l, l)
		goto c
	}
	bR = Fn11984(m, l, I)
	a = m.M
	R = *D(p.Add(a, base.MemoryEA(m, v(u(I)), 8, 8)))
	S = *D(p.Add(a, u(I)))
	switch bR & 3 {
	default:
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	}
	bs = Fn11985(m, S, R, 1)
	a = m.M
	r = bs
	goto c
I:
	bv = Fn11982(m, S, R)
	a = m.M
	r = base.F64_neg(bv)
	goto c
H:
	bu = Fn11985(m, S, R, 1)
	a = m.M
	r = base.F64_neg(bu)
	goto c
G:
	bt = Fn11982(m, S, R)
	a = m.M
	r = bt
	goto c
u:
	if !(u(ai) < 2146435072) {
		s = base.F64_sub(c, c)
		goto h
	}
	bT = Fn11984(m, c, K)
	a = m.M
	bz = *D(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
	bA = *D(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 8)))
	bB = Fn11988(m, bz, bA, bT&1)
	a = m.M
	s = bB
	goto h
v:
	if !(u(aj) < 2146435072) {
		t = base.F64_sub(c, c)
		goto d
	}
	bV = Fn11984(m, c, L)
	a = m.M
	U = *D(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 8)))
	V = *D(p.Add(a, u(L)))
	switch bV & 3 {
	default:
	case 1:
		goto J
	case 2:
		goto K
	case 3:
		goto L
	}
	bD = Fn11982(m, V, U)
	a = m.M
	t = bD
	goto d
L:
	bG = Fn11985(m, V, U, 1)
	a = m.M
	t = bG
	goto d
K:
	bF = Fn11982(m, V, U)
	a = m.M
	t = base.F64_neg(bF)
	goto d
J:
	bE = Fn11985(m, V, U, 1)
	a = m.M
	t = base.F64_neg(bE)
	goto d
}
func Fn43658(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var O, c, P, A, Q, C, R, S, T, V, n, W, D, X, Y, Z i
	var aa, ab, e, ac, ad, o, E, ae, q, F, af, r, G, l, K, s i
	var L, t, ag, w, x, ah, y, z, ai, aj, ak, al, am, an, ao, ap i
	var aq, ar, as, d, at, g, f, au i
	var av, N j
	_, _, _, _, _, _, _, _, _ = R, T, Y, aa, ai, al, an, aq, au
	O = m.G0
	c = O - 1104
	m.G0 = c
	base.MemoryFill(m, c+592, i(0), i(512))
	if l3 != 0 {
		goto f
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6280, 4)))
	if P == 1 {
		goto g
	}
	A = 498943
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = A
	Q = *I(p.Add(a, base.MemoryEA(m, 0, 17709632, 4)))
	if Q == 1 {
		goto i
	}
	C = 820332
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = C
	R = Fn9424(m, c+592, 1398248, c+32)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
k:
	V = *I(p.Add(a, base.MemoryEA(m, 0, 17709632, 4)))
	if V == 1 {
		goto l
	}
	if l2 == 0 {
		goto d
	}
	n = l0 + 4
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if W&15 != 0 {
		goto m
	}
	D = 0
	X = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, n, i(4), 4))), base.Ui32(D), base.Ui32(i(10))))
	if X == D {
		goto d
	}
m:
	Y = Fn9547(m, n, 0)
	a = m.M
d:
	Z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(3336), 4)))))
	if Z == 1 {
		goto n
	}
	aa = Fn43570(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	e = Fn9626(m, c+48)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	o = 0
	E = Fn64572(m, ad, 65536, o, o)
	a = m.M
	if E == o {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = 1
o:
	ae = *I(p.Add(a, u(e)))
	q = 0
	F = Fn64572(m, ae, 2, q, q)
	a = m.M
	if F == q {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = 10861
p:
	af = *I(p.Add(a, u(e)))
	r = 0
	G = Fn64572(m, af, 128, r, r)
	a = m.M
	if G == r {
		goto q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = 8926
q:
	l = 26
r:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[37]))), 0, 1))))
	if K == 47 {
		goto e
	}
	if K == 92 {
		goto e
	}
	s = -1
	L = l + s
	if L != s {
		l = L
		goto r
	}
	t = s
s:
	ag = *I(p.Add(a, u(e)))
	w = 0
	x = Fn64572(m, ag, 64, w, w)
	a = m.M
	if x == w {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = 25 - t
	*I(p.Add(a, u(x))) = t + 513228
t:
	ah = *I(p.Add(a, u(e)))
	y = 0
	z = Fn64572(m, ah, 256, y, y)
	a = m.M
	if z == y {
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))) = 33
	*I(p.Add(a, u(z))) = 210991
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = c + 592
	ai = Fn9627(m, e, 10861, c+16)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto v
	}
	aq = Fn9629(m, e)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
n:
	Fn43704(m, l0, 5, 0, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 4)))
	if at != 3 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 600, 4)))
	if 1597 < g {
		goto w
	}
	if g == 1026 {
		goto b
	}
	if g == 1197 {
		goto b
	}
c:
	if l2 == 0 {
		goto x
	}
	au = Fn9550(m, l0+4)
	a = m.M
x:
	m.G0 = c + 1104
	return
f:
	T = Fn9466(m, c+592, l3, 511)
	a = m.M
	goto k
g:
	A = 333140
	goto h
i:
	C = 824856
	goto j
a:
	return
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = c + 592
	an = Fn9424(m, c+48, 1323830, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn43709(m, c+48)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	t = l
	goto s
v:
	ak = i(m.ExcTag)
	av = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	al = Fn9629(m, e)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(av)
		m.ExcPending = 1
	}
	goto a
b:
	f = 0
	*B(p.Add(a, v(u(d))+76)) = b(f)
	*H(p.Add(a, v(u(d))+68)) = h(f)
	N = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 608, 8))) = N
	*J(p.Add(a, base.MemoryEA(m, v(u(d+616)), 0, 8))) = N
	*I(p.Add(a, base.MemoryEA(m, v(u(d+624)), 0, 4))) = f
	*I(p.Add(a, v(u(d))+600)) = f
	*I(p.Add(a, v(u(d))+588)) = f
	*I(p.Add(a, v(u(d))+72)) = f
	*B(p.Add(a, v(u(l1))+v(k[38]))) = b(f)
	goto c
w:
	if g == 1705 {
		goto b
	}
	if g != 1598 {
		goto c
	}
	goto b
	goto b
}
func Fn44339(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, C, D, E, F, G, H, K, L, N, O, P, Q i
	var R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag i
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw i
	var ax, ay, az, aA i
	var aB j
	_, _ = av, az
	c = m.G0
	b = c - 480
	m.G0 = b
	Fn44341(m, b, l0+-92)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, b+8)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = i(*B(p.Add(a, v(u(b))+4)))
	if f&base.B2i32(h&255 != 0) != 1 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = 1
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, b+48)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = i(*B(p.Add(a, v(u(b))+44)))
	if n&base.B2i32(q&255 != 0) != 1 {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = 2
d:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, b+88)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = i(*B(p.Add(a, v(u(b))+84)))
	if t&base.B2i32(x&255 != 0) != 1 {
		goto e
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = 3
e:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, b+128)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = i(*B(p.Add(a, v(u(b))+124)))
	if A&base.B2i32(D&255 != 0) != 1 {
		goto f
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = 4
f:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 176, 4)))
	G = m.T0[F].(func(*base.Module, i) i)(m, b+168)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = i(*B(p.Add(a, v(u(b))+164)))
	if G&base.B2i32(K&255 != 0) != 1 {
		goto g
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = 5
g:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 216, 4)))
	O = m.T0[N].(func(*base.Module, i) i)(m, b+208)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = i(*B(p.Add(a, v(u(b))+204)))
	if O&base.B2i32(Q&255 != 0) != 1 {
		goto h
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8))) = 6
h:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 256, 4)))
	T = m.T0[S].(func(*base.Module, i) i)(m, b+248)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = i(*B(p.Add(a, v(u(b))+244)))
	if T&base.B2i32(V&255 != 0) != 1 {
		goto i
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8))) = 7
i:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 296, 4)))
	Y = m.T0[X].(func(*base.Module, i) i)(m, b+288)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = i(*B(p.Add(a, v(u(b))+284)))
	if Y&base.B2i32(aa&255 != 0) != 1 {
		goto j
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8))) = 8
j:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 336, 4)))
	ad = m.T0[ac].(func(*base.Module, i) i)(m, b+328)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = i(*B(p.Add(a, v(u(b))+324)))
	if ad&base.B2i32(af&255 != 0) != 1 {
		goto k
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8))) = 9
k:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 376, 4)))
	ai = m.T0[ah].(func(*base.Module, i) i)(m, b+368)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = i(*B(p.Add(a, v(u(b))+364)))
	if ai&base.B2i32(ak&255 != 0) != 1 {
		goto l
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8))) = 10
l:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 416, 4)))
	an = m.T0[am].(func(*base.Module, i) i)(m, b+408)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = i(*B(p.Add(a, v(u(b))+404)))
	if an&base.B2i32(ap&255 != 0) != 1 {
		goto m
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8))) = 11
m:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 456, 4)))
	as = m.T0[ar].(func(*base.Module, i) i)(m, b+448)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	ax = i(*B(p.Add(a, v(u(b))+444)))
	if as&base.B2i32(ax&255 != 0) != 1 {
		goto n
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 8))) = 12
n:
	az = Fn44347(m, b)
	a = m.M
	aA = m.ExcPending
	if aA == 0 {
		m.G0 = b + 480
		return
	}
b:
	return
a:
	au = i(m.ExcTag)
	aB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	av = Fn44347(m, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(aB)
		m.ExcPending = 1
	}
	goto b
}
func Fn45532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, q, c, r, s, t, w, d, g, x, y, z, A, C, D, E i
	var F, G, e, H, K, L, N, O, P, Q, R, T, V, W, X, Y i
	var k, Z, aa, ab, ac, ad, ae, af, ag, l, ah, ai, aj, ak, al, n i
	var am, an, ao, ap, aq, ar, as, at, h, o, au, av, aw, ax i
	var ay, az, aA, aB, aC, aD j
	f = 0
	q = m.G0
	c = q - 80
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = l2
	*B(p.Add(a, v(u(c))+19)) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = f
	*J(p.Add(a, u(c))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = l3
	*I(p.Add(a, v(u(c))+24)) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = c + 19
	*I(p.Add(a, v(u(c))+32)) = c
	*I(p.Add(a, v(u(c))+28)) = c + 20
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = f
	Fn45534(m, c+24, c+52, l4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+48)) = 1
	Fn45534(m, c+24, c+48, l4+12)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	ay = j(*U(p.Add(a, base.MemoryEA(m, v(u(l4)), 24, 4))))
	t = *I(p.Add(a, v(u(c))+20))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 48, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if g == 0 {
		goto e
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 106, 1))))
	z = x & (y ^ -1)
	*B(p.Add(a, u(g))) = b(z)
b:
	D = *I(p.Add(a, u(d)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 32, 4)))
	F = m.T0[E].(func(*base.Module, i, j, i) i)(m, d, ay, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto f
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 35, 1))))
	if H < 0 {
		goto g
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e+32)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 4))) = K
	az = *J(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = az
h:
	Fn45987(m, c+68, l1, c+56)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto i
	}
	ad = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < ad {
		goto j
	}
	ae = *I(p.Add(a, u(c)))
	af = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, ae, af&2147483647)
	a = m.M
j:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(c+76)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = ag
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 8)))
	*J(p.Add(a, u(c))) = aB
	l = 0
	*B(p.Add(a, v(u(c))+68)) = b(l)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 79, 1))) = b(l)
	ah = i(*S(p.Add(a, v(u(c))+67)))
	if -1 < ah {
		goto k
	}
	ai = *I(p.Add(a, v(u(c))+56))
	aj = *I(p.Add(a, v(u(c))+64))
	Fn9018(m, ai, aj&2147483647)
	a = m.M
k:
	ak = 1
	*B(p.Add(a, v(u(c))+19)) = b(ak)
l:
	al = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(al)
	n = l0 + 4
	am = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < am {
		h = n
		goto c
	}
	an = *I(p.Add(a, u(c)))
	ao = *I(p.Add(a, v(u(c))+4))
	Fn7948(m, n, an, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
d:
	av = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < av {
		goto m
	}
	aw = *I(p.Add(a, u(c)))
	ax = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aw, ax&2147483647)
	a = m.M
m:
	m.G0 = c + 80
	return
c:
	aD = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = aD
	o = 8
	au = *I(p.Add(a, base.MemoryEA(m, v(u(c+o)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h+o)), 0, 4))) = au
	goto d
a:
	aq = i(m.ExcTag)
	aC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ar = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < ar {
		goto n
	}
	as = *I(p.Add(a, u(c)))
	at = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, as, at&2147483647)
	a = m.M
n:
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(aC)
		m.ExcPending = 1
	}
	return
e:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
	if A != 1 {
		goto b
	}
	C = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 17, 1))) = b(C)
	goto b
f:
	W = i(*B(p.Add(a, v(u(c))+19)))
	if W == 1 {
		goto l
	}
	Fn45986(m, l1, c+19, c, 0, -1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = i(*B(p.Add(a, v(u(c))+19)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(Y)
	k = l0 + 4
	Z = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < Z {
		h = k
		goto c
	}
	aa = *I(p.Add(a, u(c)))
	ab = *I(p.Add(a, v(u(c))+4))
	Fn7948(m, k, aa, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto d
g:
	L = *I(p.Add(a, v(u(e))+24))
	N = *I(p.Add(a, v(u(e))+28))
	Fn7948(m, c+56, L, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
i:
	Q = i(m.ExcTag)
	aA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 67, 1))))
	if -1 < R {
		goto o
	}
	T = *I(p.Add(a, v(u(c))+56))
	V = *I(p.Add(a, v(u(c))+64))
	Fn9018(m, T, V&2147483647)
	a = m.M
o:
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(aA)
		m.ExcPending = 1
	}
	goto a
}
func Fn46822(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, b, R, c, S, T, x, U, V, W, y, X, k, z, f, A i
	var Y, B, e, C, Z, l, aa, D, ab, ac, ad, ae, E, F, g, G i
	var H, af, ag, ah, d, ai, aj, ak, al, J, am, an, ao, ap, aq, ar i
	var as, at, au, h, K, av, aw, ax, ay, az, aA, aB, aC, n, L, aD i
	var aE, aF, aG, aH, o, N, aI, aJ, aK, aL, aM, aN, aO, q, O, aP i
	var aQ, aR, r, aS, s, t, P, aT, aU, w, aV, aW, aX, aY, aZ, a0 i
	var a1 i
	var a2, a3, a4, a5 j
	_, _, _, _, _ = ar, at, aG, aV, a0
	Q = m.G0
	b = Q - 112
	m.G0 = b
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	c = Fn46828(m, b+64, R, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	Fn51562(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	x = Fn48563(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	y = m.T0[W].(func(*base.Module, i) i)(m, x)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	k = c + 16
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 4, 4)))
	if z == 0 {
		goto h
	}
	f = z
	A = k
l:
	Y = Fn25398(m, f+16, y)
	a = m.M
	B = base.I32_extend8_s(Y)
	if B < 0 {
		goto m
	}
	e = f
n:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(u(B)>>29)&4)), 0, 4)))
	if C != 0 {
		f = C
		A = e
		goto l
	}
	if e == k {
		goto h
	}
	Z = Fn25398(m, y, e+16)
	a = m.M
	if -1 < base.I32_extend8_s(Z) {
		l = e
		goto o
	}
h:
	l = k
o:
	if l != c+16 {
		goto p
	}
	D = 0
q:
	ab = Fn47146(m, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	if ab != 0 {
		w = 1
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = 0
	ad = Fn48002(m, D, l1, b+60)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(b))+60))
	if ad != 0 {
		s = E
		t = 1
		goto i
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	*I(p.Add(a, v(u(b))+56)) = F
	g = F
r:
	G = 0
	H = base.B2i32(g != G)
	if g == G {
		r = H
		goto e
	}
	*I(p.Add(a, v(u(b))+52)) = 0
	af = Fn48563(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *I(p.Add(a, v(u(l0))+132))
	d = Fn46828(m, b+4, ah, 1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn51562(m, d)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto f
	}
	ak = Fn47146(m, d)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto f
	}
	if ak != 0 {
		goto j
	}
	J = af + 312
	am = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 56, 4)))
	ao = m.T0[an].(func(*base.Module, i, i, i, i) i)(m, J, d, g, b+52)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto f
	}
	if ao != 0 {
		goto j
	}
	at = Fn46829(m, d)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(b))+52))
	if h == 0 {
		goto k
	}
	K = Fn8999(m, h, 10282852, 11023176, -1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+4)) = K
	if K != 0 {
		goto s
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 8, 4)))
	m.T0[ax].(func(*base.Module, i))(m, h)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
t:
	o = *I(p.Add(a, v(u(b))+4))
	N = 0
	*I(p.Add(a, v(u(b))+4)) = N
	if o == N {
		goto k
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 8, 4)))
	m.T0[aJ].(func(*base.Module, i))(m, o)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
k:
	aL = *I(p.Add(a, v(u(b))+60))
	aM = Fn47997(m, aL, b+56)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 0 {
		r = H
		goto e
	}
	aO = *I(p.Add(a, v(u(b))+56))
	g = aO
	goto r
c:
	aZ = i(m.ExcTag)
	a5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a0 = Fn46829(m, c)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	{
		m.ExcTag = u(aZ)
		m.ExcVals[0] = v(a5)
		m.ExcPending = 1
	}
b:
	return 0
m:
	e = A
	goto n
p:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 4)))
	D = aa
	goto q
a:
	aX = i(m.ExcTag)
	a4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn46049(m, b+60, 0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto c
	}
	{
		m.ExcTag = u(aX)
		m.ExcVals[0] = v(a4)
		m.ExcPending = 1
	}
	goto c
d:
	aV = Fn46829(m, c)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.G0 = b + 112
	return w
i:
	P = 0
	*I(p.Add(a, v(u(b))+60)) = P
	if s == P {
		w = t
		goto d
	}
	aT = Fn47998(m, s)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Fn9018(m, aT, 12)
	a = m.M
	w = t
	goto d
e:
	aS = *I(p.Add(a, v(u(b))+60))
	s = aS
	t = r
	goto i
g:
	r = 1
	goto e
u:
	q = *I(p.Add(a, v(u(b))+4))
	O = 0
	*I(p.Add(a, v(u(b))+4)) = O
	if q == O {
		goto g
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 8, 4)))
	m.T0[aQ].(func(*base.Module, i))(m, q)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	goto g
v:
	if aA != 0 {
		goto u
	}
	goto t
j:
	aG = Fn46829(m, d)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto g
f:
	aq = i(m.ExcTag)
	a2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ar = Fn46829(m, d)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(a2)
		m.ExcPending = 1
	}
	goto a
s:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	aA = m.T0[az].(func(*base.Module, i, i) i)(m, l2, b+4)
	a = m.M
	aB = m.ExcPending
	if aB == 0 {
		goto v
	}
	aC = i(m.ExcTag)
	a3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	L = 0
	*I(p.Add(a, v(u(b))+4)) = L
	if n == L {
		goto w
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 8, 4)))
	m.T0[aE].(func(*base.Module, i))(m, n)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
w:
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(a3)
		m.ExcPending = 1
	}
	goto a
	goto b
}
func Fn47130(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, b, R, c, S, T, x, U, V, W, y, X, k, z, f, A i
	var Y, B, e, C, Z, l, aa, D, ab, ac, ad, ae, E, F, g, G i
	var H, af, ag, ah, d, ai, aj, ak, al, J, am, an, ao, ap, aq, ar i
	var as, at, au, h, K, av, aw, ax, ay, az, aA, aB, aC, n, L, aD i
	var aE, aF, aG, aH, o, N, aI, aJ, aK, aL, aM, aN, aO, q, O, aP i
	var aQ, aR, r, aS, s, t, P, aT, aU, w, aV, aW, aX, aY, aZ, a0 i
	var a1 i
	var a2, a3, a4, a5 j
	_, _, _, _, _ = ar, at, aG, aV, a0
	Q = m.G0
	b = Q - 112
	m.G0 = b
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	c = Fn46828(m, b+64, R, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	Fn50490(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	x = Fn48497(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	y = m.T0[W].(func(*base.Module, i) i)(m, x)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	k = c + 16
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 4, 4)))
	if z == 0 {
		goto h
	}
	f = z
	A = k
l:
	Y = Fn25398(m, f+16, y)
	a = m.M
	B = base.I32_extend8_s(Y)
	if B < 0 {
		goto m
	}
	e = f
n:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(u(B)>>29)&4)), 0, 4)))
	if C != 0 {
		f = C
		A = e
		goto l
	}
	if e == k {
		goto h
	}
	Z = Fn25398(m, y, e+16)
	a = m.M
	if -1 < base.I32_extend8_s(Z) {
		l = e
		goto o
	}
h:
	l = k
o:
	if l != c+16 {
		goto p
	}
	D = 0
q:
	ab = Fn47146(m, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	if ab != 0 {
		w = 1
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = 0
	ad = Fn48002(m, D, l1, b+60)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(b))+60))
	if ad != 0 {
		s = E
		t = 1
		goto i
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	*I(p.Add(a, v(u(b))+56)) = F
	g = F
r:
	G = 0
	H = base.B2i32(g != G)
	if g == G {
		r = H
		goto e
	}
	*I(p.Add(a, v(u(b))+52)) = 0
	af = Fn48497(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *I(p.Add(a, v(u(l0))+132))
	d = Fn46828(m, b+4, ah, 1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn50490(m, d)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto f
	}
	ak = Fn47146(m, d)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto f
	}
	if ak != 0 {
		goto j
	}
	J = af + 312
	am = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 56, 4)))
	ao = m.T0[an].(func(*base.Module, i, i, i, i) i)(m, J, d, g, b+52)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto f
	}
	if ao != 0 {
		goto j
	}
	at = Fn46829(m, d)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(b))+52))
	if h == 0 {
		goto k
	}
	K = Fn8999(m, h, 10282852, 11026760, -1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+4)) = K
	if K != 0 {
		goto s
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 8, 4)))
	m.T0[ax].(func(*base.Module, i))(m, h)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
t:
	o = *I(p.Add(a, v(u(b))+4))
	N = 0
	*I(p.Add(a, v(u(b))+4)) = N
	if o == N {
		goto k
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 8, 4)))
	m.T0[aJ].(func(*base.Module, i))(m, o)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
k:
	aL = *I(p.Add(a, v(u(b))+60))
	aM = Fn47997(m, aL, b+56)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 0 {
		r = H
		goto e
	}
	aO = *I(p.Add(a, v(u(b))+56))
	g = aO
	goto r
c:
	aZ = i(m.ExcTag)
	a5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a0 = Fn46829(m, c)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	{
		m.ExcTag = u(aZ)
		m.ExcVals[0] = v(a5)
		m.ExcPending = 1
	}
b:
	return 0
m:
	e = A
	goto n
p:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 4)))
	D = aa
	goto q
a:
	aX = i(m.ExcTag)
	a4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn46049(m, b+60, 0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto c
	}
	{
		m.ExcTag = u(aX)
		m.ExcVals[0] = v(a4)
		m.ExcPending = 1
	}
	goto c
d:
	aV = Fn46829(m, c)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.G0 = b + 112
	return w
i:
	P = 0
	*I(p.Add(a, v(u(b))+60)) = P
	if s == P {
		w = t
		goto d
	}
	aT = Fn47998(m, s)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Fn9018(m, aT, 12)
	a = m.M
	w = t
	goto d
e:
	aS = *I(p.Add(a, v(u(b))+60))
	s = aS
	t = r
	goto i
g:
	r = 1
	goto e
u:
	q = *I(p.Add(a, v(u(b))+4))
	O = 0
	*I(p.Add(a, v(u(b))+4)) = O
	if q == O {
		goto g
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 8, 4)))
	m.T0[aQ].(func(*base.Module, i))(m, q)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	goto g
v:
	if aA != 0 {
		goto u
	}
	goto t
j:
	aG = Fn46829(m, d)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto g
f:
	aq = i(m.ExcTag)
	a2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ar = Fn46829(m, d)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(a2)
		m.ExcPending = 1
	}
	goto a
s:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	aA = m.T0[az].(func(*base.Module, i, i) i)(m, l2, b+4)
	a = m.M
	aB = m.ExcPending
	if aB == 0 {
		goto v
	}
	aC = i(m.ExcTag)
	a3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	L = 0
	*I(p.Add(a, v(u(b))+4)) = L
	if n == L {
		goto w
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 8, 4)))
	m.T0[aE].(func(*base.Module, i))(m, n)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
w:
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(a3)
		m.ExcPending = 1
	}
	goto a
	goto b
}
func Fn47843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var x, T, b, V, W, y, X, z, Y, Z, aa, ab, o, A, ac, C i
	var D, ad, ae, af, ag, ah, ai, aj, ak, E, al, am, c, an, ao, ap i
	var aq, ar, F, as, q, at, au, G, av, aw, H, ax, r, J, g, K i
	var ay, L, e, N, az, O, aA, aB, aC, h, f, aD, aE, aF, aG, l i
	var P, aH, aI, aJ, s, aK, aL, aM, Q, aN, aO, R, aP, aQ, aR, t i
	var aS, aT, aU, d, w, aV, aW, n i
	var aX, aY, aZ j
	_, _, _, _, _, _ = V, Z, ai, ak, aQ, aV
	x = 0
	T = m.G0
	b = T - 64
	m.G0 = b
	*I(p.Add(a, base.MemoryEA32(m, u(l4), 0, 4))) = x
	if l3 != 0 {
		goto k
	}
	V = Fn47844(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*I(p.Add(a, u(l4))) = 0
	*I(p.Add(a, base.MemoryEA32(m, u(b), 24, 28))) = 120
	*I(p.Add(a, v(u(b))+20)) = 507941
	*I(p.Add(a, v(u(b))+16)) = 18388452
	y = 18388452
	X = i(*B(p.Add(a, base.MemoryEA32(m, 18388452, 0, 1))))
	if X&15 != 0 {
		goto l
	}
	z = 0
	Y = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, y, i(4), 4))), base.Ui32(z), base.Ui32(i(10))))
	if Y == z {
		goto m
	}
l:
	Z = Fn9547(m, y, 0)
	a = m.M
m:
	ab = 0
	o = *I(p.Add(a, base.MemoryEA32(m, 0, 18388412, 18388416)))
	if o == ab {
		goto e
	}
	A = Fn46846(m, o+64, l1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto g
	}
	if A == o+68 {
		goto e
	}
	C = *I(p.Add(a, base.MemoryEA32(m, u(A), 56, 60)))
	if C == 0 {
		goto e
	}
	D = *I(p.Add(a, base.MemoryEA32(m, u(C), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA32(m, u(D), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA32(m, u(ad), 124, 128)))
	af = m.T0[ae].(func(*base.Module, i) i)(m, D)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto g
	}
	*I(p.Add(a, u(l4))) = af
e:
	ak = Fn9550(m, 18388452)
	a = m.M
	E = 0
	al = *I(p.Add(a, u(l4)))
	if al != 0 {
		n = E
		goto f
	}
	am = *I(p.Add(a, k[39]))
	if am < 4 {
		n = E
		goto f
	}
n:
	c = Fn46828(m, b+16, l0, l2)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn51272(m, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	Fn51702(m, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	aq = Fn47146(m, c)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	if aq != 0 {
		w = 1
		goto h
	}
	F = Fn48549(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	q = F + 312
	at = *I(p.Add(a, base.MemoryEA32(m, u(F), 312, 316)))
	au = *I(p.Add(a, base.MemoryEA32(m, u(at+-60), 0, 4)))
	G = q + au
	av = *I(p.Add(a, base.MemoryEA32(m, u(G), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA32(m, u(av), 0, 4)))
	H = m.T0[aw].(func(*base.Module, i) i)(m, G)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	r = c + 16
	J = *I(p.Add(a, base.MemoryEA32(m, u(c+12), 4, 8)))
	if J == 0 {
		goto i
	}
	g = J
	K = r
o:
	ay = Fn25398(m, g+16, H)
	a = m.M
	L = base.I32_extend8_s(ay)
	if L < 0 {
		goto p
	}
	e = g
q:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(u(L)>>29)&4)), 0, 4)))
	if N != 0 {
		g = N
		K = e
		goto o
	}
	if e == r {
		goto i
	}
	az = Fn25398(m, H, e+16)
	a = m.M
	if -1 < base.I32_extend8_s(az) {
		O = e
		goto r
	}
i:
	O = r
r:
	aA = *I(p.Add(a, base.MemoryEA32(m, u(O), 28, 32)))
	*I(p.Add(a, base.MemoryEA32(m, u(b), 12, 16))) = 0
	aB = Fn47999(m, aA, l1, b+12)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto c
	}
	h = *I(p.Add(a, v(u(b))+12))
	if aB != 0 {
		d = 1
		goto d
	}
	f = 0
	*I(p.Add(a, v(u(b))+8)) = f
	if h == f {
		d = f
		goto d
	}
	aD = *I(p.Add(a, base.MemoryEA32(m, u(q), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA32(m, u(aD), 56, 60)))
	aF = m.T0[aE].(func(*base.Module, i, i, i, i) i)(m, q, c, h, b+8)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto c
	}
	if aF != 0 {
		goto j
	}
	l = *I(p.Add(a, v(u(b))+8))
	if l == 0 {
		d = f
		goto d
	}
	P = Fn8999(m, l, 10282852, 10282704, -1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto c
	}
	*I(p.Add(a, u(l4))) = P
	if P != 0 {
		d = f
		goto d
	}
	aI = *I(p.Add(a, base.MemoryEA32(m, u(l), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA32(m, u(aI), 20, 24)))
	s = m.T0[aJ].(func(*base.Module, i) i)(m, l)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto c
	}
	aL = *I(p.Add(a, base.MemoryEA32(m, u(s), 0, 4)))
	aM = i(*S(p.Add(a, base.MemoryEA32(m, u(s), 11, 12))))
	if aM < 0 {
		goto s
	}
	Q = s
t:
	*I(p.Add(a, u(b))) = Q
	Fn52178(m, 3506, 0, b)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto c
	}
	t = *I(p.Add(a, v(u(b))+8))
	if t == 0 {
		goto j
	}
	aS = *I(p.Add(a, base.MemoryEA32(m, u(t), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA32(m, u(aS), 8, 12)))
	m.T0[aT].(func(*base.Module, i))(m, t)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
j:
	d = 1
d:
	if h == 0 {
		w = d
		goto h
	}
	Fn9018(m, h, 4)
	a = m.M
	w = d
h:
	aV = Fn46829(m, c)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	n = w
f:
	m.G0 = b + 64
	return n
k:
	aa = *I(p.Add(a, base.MemoryEA32(m, 0, 18385924, 18385928)))
	if aa < 4 {
		n = x
		goto f
	}
	goto n
a:
	return 0
g:
	ah = i(m.ExcTag)
	aX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ai = Fn12971(m, b+16)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(aX)
		m.ExcPending = 1
	}
	goto a
b:
	aP = i(m.ExcTag)
	aZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aQ = Fn46829(m, c)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	{
		m.ExcTag = u(aP)
		m.ExcVals[0] = v(aZ)
		m.ExcPending = 1
	}
	goto a
p:
	e = K
	goto q
c:
	aO = i(m.ExcTag)
	aY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	R = *I(p.Add(a, base.MemoryEA32(m, u(b), 12, 16)))
	if R == 0 {
		goto u
	}
	Fn9018(m, R, 4)
	a = m.M
u:
	{
		m.ExcTag = u(aO)
		m.ExcVals[0] = v(aY)
		m.ExcPending = 1
	}
	goto b
s:
	Q = aL
	goto t
}
func Fn47855(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var A, aa, b, ab, ac, C, ad, D, ae, af, ag, ah, h, E, ai, s i
	var e, aj, l, F, G, ak, al, am, an, ao, ap, aq, ar, H, as, at i
	var c, au, av, aw, ax, ay, K, az, t, aA, aB, L, aC, aD, N, aE i
	var w, O, n, P, aF, Q, f, R, aG, T, aH, aI, aJ, o, g, aK i
	var aL, aM, aN, q, V, aO, aP, aQ, x, aR, aS, aT, W, aU, aV, X i
	var aW, aX, aY, y, aZ, a0, a1, d, z, a2, a3, r i
	var Y, Z, a4, a5, a6 j
	_, _, _, _, _, _ = ab, af, ap, ar, aX, a2
	A = 0
	aa = m.G0
	b = aa - 64
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = A
	if l3 != 0 {
		goto l
	}
	ab = Fn47844(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*I(p.Add(a, u(l4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 120
	*I(p.Add(a, v(u(b))+20)) = 507941
	*I(p.Add(a, v(u(b))+16)) = 18388452
	C = 18388452
	ad = i(*B(p.Add(a, base.MemoryEA(m, 18388452, 0, 1))))
	if ad&15 != 0 {
		goto m
	}
	D = 0
	ae = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, C, i(4), 4))), base.Ui32(D), base.Ui32(i(10))))
	if ae == D {
		goto n
	}
m:
	af = Fn9547(m, C, 0)
	a = m.M
n:
	ah = 0
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18388412, 4)))
	if h == ah {
		goto e
	}
	E = h + 96
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	s = h + 100
	e = Fn47778(m, E, l1, ai, s)
	a = m.M
	if e == s {
		goto g
	}
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8)))
	if v(Y) < v(Z) {
		goto g
	}
	if v(Z) < v(Y) {
		l = e
		goto h
	}
	aj = Fn25398(m, l1+12, e+28)
	a = m.M
	if -1 < base.I32_extend8_s(aj) {
		l = e
		goto h
	}
g:
	l = s
h:
	if l == h+100 {
		goto e
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 56, 4)))
	if F == 0 {
		goto e
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 124, 4)))
	am = m.T0[al].(func(*base.Module, i) i)(m, G)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto o
	}
	*I(p.Add(a, u(l4))) = am
e:
	ar = Fn9550(m, 18388452)
	a = m.M
	H = 0
	as = *I(p.Add(a, u(l4)))
	if as != 0 {
		r = H
		goto f
	}
	at = *I(p.Add(a, k[39]))
	if at < 4 {
		r = H
		goto f
	}
p:
	c = Fn46828(m, b+16, l0, l2)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn51272(m, c)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	Fn51702(m, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	ax = Fn47146(m, c)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	if ax != 0 {
		z = 1
		goto i
	}
	K = Fn48549(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	t = K + 312
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 312, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA+-60)), 0, 4)))
	L = t + aB
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	N = m.T0[aD].(func(*base.Module, i) i)(m, L)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	w = c + 16
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 4, 4)))
	if O == 0 {
		goto j
	}
	n = O
	P = w
q:
	aF = Fn25398(m, n+16, N)
	a = m.M
	Q = base.I32_extend8_s(aF)
	if Q < 0 {
		goto r
	}
	f = n
s:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(u(Q)>>29)&4)), 0, 4)))
	if R != 0 {
		n = R
		P = f
		goto q
	}
	if f == w {
		goto j
	}
	aG = Fn25398(m, N, f+16)
	a = m.M
	if -1 < base.I32_extend8_s(aG) {
		T = f
		goto t
	}
j:
	T = w
t:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	aI = Fn47999(m, aH, l1, b+12)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto c
	}
	o = *I(p.Add(a, v(u(b))+12))
	if aI != 0 {
		d = 1
		goto d
	}
	g = 0
	*I(p.Add(a, v(u(b))+8)) = g
	if o == g {
		d = g
		goto d
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 56, 4)))
	aM = m.T0[aL].(func(*base.Module, i, i, i, i) i)(m, t, c, o, b+8)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto c
	}
	if aM != 0 {
		goto k
	}
	q = *I(p.Add(a, v(u(b))+8))
	if q == 0 {
		d = g
		goto d
	}
	V = Fn8999(m, q, 10282852, 10282704, -1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto c
	}
	*I(p.Add(a, u(l4))) = V
	if V != 0 {
		d = g
		goto d
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 20, 4)))
	x = m.T0[aQ].(func(*base.Module, i) i)(m, q)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto c
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	aT = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if aT < 0 {
		goto u
	}
	W = x
v:
	*I(p.Add(a, u(b))) = W
	Fn52178(m, 3506, 0, b)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto c
	}
	y = *I(p.Add(a, v(u(b))+8))
	if y == 0 {
		goto k
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 8, 4)))
	m.T0[a0].(func(*base.Module, i))(m, y)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
k:
	d = 1
d:
	if o == 0 {
		z = d
		goto i
	}
	Fn9018(m, o, 4)
	a = m.M
	z = d
i:
	a2 = Fn46829(m, c)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	r = z
f:
	m.G0 = b + 64
	return r
l:
	ag = *I(p.Add(a, base.MemoryEA(m, 0, 18385924, 4)))
	if ag < 4 {
		r = A
		goto f
	}
	goto p
a:
	return 0
o:
	ao = i(m.ExcTag)
	a4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ap = Fn12971(m, b+16)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(a4)
		m.ExcPending = 1
	}
	goto a
b:
	aW = i(m.ExcTag)
	a6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aX = Fn46829(m, c)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	{
		m.ExcTag = u(aW)
		m.ExcVals[0] = v(a6)
		m.ExcPending = 1
	}
	goto a
r:
	f = P
	goto s
c:
	aV = i(m.ExcTag)
	a5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	X = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if X == 0 {
		goto w
	}
	Fn9018(m, X, 4)
	a = m.M
w:
	{
		m.ExcTag = u(aV)
		m.ExcVals[0] = v(a5)
		m.ExcPending = 1
	}
	goto b
u:
	W = aS
	goto v
}
func Fn48291(m *base.Module) {
	a := m.M
	var x, y, d, g, z, s, A, C, c, D, t, e, E, F, h, G i
	var l, H, w, K, L, N, O, P, Q, R, T, U, V, W, n, X i
	var o, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, q, ak, al i
	var am, an, ao, ap, aq, f, ar, as, at, au, av, aw, ax, ay i
	var az, aA, aB, r, aC, aD, aE, aF, aG, aH j
	_, _ = A, E
	x = 0
	y = m.G0
	d = y - 32
	m.G0 = d
	g = Fn11139(m, 18389292, 24, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18389292, 4))) = g
	s = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 18389296, 8))) = -9223371933775560682
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 22, 1))) = b(s)
	az = *J(p.Add(a, k[40]))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 8))) = az
	aA = *J(p.Add(a, k[41]))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+14)), 0, 8))) = aA
	aB = *J(p.Add(a, k[42]))
	*J(p.Add(a, u(g))) = aB
	A = Fn9255(m, 19479, s, 1024)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	c = Fn9012(m, 84)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = r
	*I(p.Add(a, v(u(c))+4)) = 11028624
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 8))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = 0
	*I(p.Add(a, v(u(c))+20)) = c + 24
	*I(p.Add(a, v(u(c))+32)) = c + 36
	t = c + 44
	base.MemoryFill(m, t, i(0), i(38))
	*I(p.Add(a, u(c))) = 11040600
	e = c + 4
	E = Fn12400(m, c+8, 18389292)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = Fn11138(m, d+20, 930666)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	l = Fn11138(m, d+8, 405069)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	w = 0
	Fn48023(m, e, w, h, l, w)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto e
	}
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < T {
		goto f
	}
	U = *I(p.Add(a, u(l)))
	Fn9058(m, U)
	a = m.M
f:
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < V {
		goto g
	}
	W = *I(p.Add(a, u(h)))
	Fn9058(m, W)
	a = m.M
g:
	n = Fn11138(m, d+20, 914071)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	o = Fn11138(m, d+8, 373055)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto d
	}
	Fn48023(m, e, 1, n, o, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto h
	}
	ag = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < ag {
		goto i
	}
	ah = *I(p.Add(a, u(o)))
	Fn9058(m, ah)
	a = m.M
i:
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < ai {
		goto j
	}
	aj = *I(p.Add(a, u(n)))
	Fn9058(m, aj)
	a = m.M
j:
	q = Fn11138(m, d+20, 123118)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn25388(m, t, q)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto k
	}
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < ax {
		goto l
	}
	ay = *I(p.Add(a, u(q)))
	Fn9058(m, ay)
	a = m.M
l:
	*I(p.Add(a, base.MemoryEA(m, 0, 18389304, 4))) = c
	m.G0 = d + 32
	return
b:
	return
a:
	ap = i(m.ExcTag)
	aH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11040648
	aq = m.G0
	f = aq - 16
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 11028624
	ar = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 75, 1))))
	if -1 < ar {
		goto m
	}
	as = *I(p.Add(a, v(u(e))+64))
	Fn9058(m, as)
	a = m.M
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = c + 56
	Fn23093(m, f+8)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = c + 44
	Fn23093(m, f+12)
	a = m.M
	at = *I(p.Add(a, v(u(e))+32))
	Fn46651(m, c+32, at)
	a = m.M
	au = *I(p.Add(a, v(u(e))+20))
	Fn46652(m, c+20, au)
	a = m.M
	*I(p.Add(a, u(e))) = 11028864
	av = i(*S(p.Add(a, v(u(e))+15)))
	if -1 < av {
		goto n
	}
	aw = *I(p.Add(a, v(u(e))+4))
	Fn9058(m, aw)
	a = m.M
n:
	m.G0 = f + 16
	Fn9018(m, c, 84)
	a = m.M
	{
		m.ExcTag = u(ap)
		m.ExcVals[0] = v(aH)
		m.ExcPending = 1
	}
	goto b
c:
	P = i(m.ExcTag)
	aD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < Q {
		goto o
	}
	R = *I(p.Add(a, u(h)))
	Fn9058(m, R)
	a = m.M
o:
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(aD)
		m.ExcPending = 1
	}
	goto a
e:
	L = i(m.ExcTag)
	aC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < N {
		goto p
	}
	O = *I(p.Add(a, u(l)))
	Fn9058(m, O)
	a = m.M
p:
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(aC)
		m.ExcPending = 1
	}
	goto c
d:
	ad = i(m.ExcTag)
	aF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < ae {
		goto q
	}
	af = *I(p.Add(a, u(n)))
	Fn9058(m, af)
	a = m.M
q:
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(aF)
		m.ExcPending = 1
	}
	goto a
h:
	aa = i(m.ExcTag)
	aE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < ab {
		goto r
	}
	ac = *I(p.Add(a, u(o)))
	Fn9058(m, ac)
	a = m.M
r:
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(aE)
		m.ExcPending = 1
	}
	goto d
k:
	am = i(m.ExcTag)
	aG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < an {
		goto s
	}
	ao = *I(p.Add(a, u(q)))
	Fn9058(m, ao)
	a = m.M
s:
	{
		m.ExcTag = u(am)
		m.ExcVals[0] = v(aG)
		m.ExcPending = 1
	}
	goto a
}
func Fn48414(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, V, c, F, W, X, Y, Z, e, aa, ab, ac, ad, ae, af, r i
	var ag, ah, ai, f, s, aj, k, l, ak, al, d, am, n, an, G, ao i
	var t, w, x, H, y, K, L, g, z, N, A, ap, aq, O, P, o i
	var Q, h, ar, as, at, au, av, aw, C, ax, ay, az, aA, aB, R, T i
	var aC, U, aD, q, aE, aF, aG, aH, aI, aJ, aK, D, aL, aM i
	var aN, aO, aP, aQ, aR, aS, aT j
	_, _ = al, an
	E = 0
	V = m.G0
	c = V - 48
	m.G0 = c
	F = i(*B(p.Add(a, base.MemoryEA32(m, u(l0), 20, 21))))
	W = 1
	*B(p.Add(a, v(u(l0))+20)) = b(W)
	*I(p.Add(a, base.MemoryEA32(m, u(c+24), 0, 4))) = E
	*J(p.Add(a, base.MemoryEA32(m, u(c), 16, 24))) = 0
	*B(p.Add(a, v(u(c))+15)) = b(E)
	X = Fn48400(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *I(p.Add(a, u(l0)))
	e = Fn11138(m, c, 804226)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = Fn48410(m, X, Z, e, c+16, c+15)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto f
	}
	r = 1
	ag = i(*B(p.Add(a, v(u(c))+15)))
	ah = i(*S(p.Add(a, base.MemoryEA32(m, u(e), 11, 12))))
	if -1 < ah {
		goto g
	}
	ai = *I(p.Add(a, u(e)))
	Fn9058(m, ai)
	a = m.M
g:
	if (ab|(ag^r))&1 != 0 {
		D = r
		goto c
	}
	f = i(*S(p.Add(a, base.MemoryEA32(m, u(c), 27, 28))))
	s = *I(p.Add(a, v(u(l0))+16))
	if s != 0 {
		goto h
	}
	aj = *I(p.Add(a, v(u(c))+16))
	o = aj
b:
	if f < 0 {
		goto i
	}
	Q = c + 16
j:
	h = Fn11138(m, c, Q)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = Fn46546(m, h)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto k
	}
	C = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = as
	if C == 0 {
		goto l
	}
	ax = *I(p.Add(a, base.MemoryEA32(m, u(C), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA32(m, u(ax), 64, 68)))
	m.T0[ay].(func(*base.Module, i))(m, C)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto d
	}
l:
	aA = i(*S(p.Add(a, base.MemoryEA32(m, u(h), 11, 12))))
	if -1 < aA {
		goto m
	}
	aB = *I(p.Add(a, u(h)))
	Fn9058(m, aB)
	a = m.M
m:
	R = *I(p.Add(a, v(u(l0))+16))
	if R == 0 {
		D = r
		goto c
	}
	aR = *J(p.Add(a, v(u(l0))+4))
	aS = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, v(u(l0))+4)) = aS
	T = c + 24
	aC = *I(p.Add(a, base.MemoryEA32(m, u(T), 0, 4)))
	U = l0 + 12
	aD = *I(p.Add(a, base.MemoryEA32(m, u(U), 0, 4)))
	*I(p.Add(a, u(T))) = aD
	*I(p.Add(a, u(U))) = aC
	*J(p.Add(a, v(u(c))+16)) = aR
	q = R
e:
	aE = *I(p.Add(a, base.MemoryEA32(m, u(q), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA32(m, u(aE), 52, 56)))
	aG = m.T0[aF].(func(*base.Module, i, i, i) i)(m, q, l1, l2)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	D = aG
c:
	aL = i(*S(p.Add(a, base.MemoryEA32(m, u(c), 27, 28))))
	if -1 < aL {
		goto n
	}
	aM = *I(p.Add(a, v(u(c))+16))
	Fn9058(m, aM)
	a = m.M
n:
	*B(p.Add(a, v(u(l0))+20)) = b(F)
	m.G0 = c + 48
	return D
a:
	aI = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aJ = i(*S(p.Add(a, base.MemoryEA32(m, u(c), 27, 28))))
	if -1 < aJ {
		goto o
	}
	aK = *I(p.Add(a, v(u(c))+16))
	Fn9058(m, aK)
	a = m.M
o:
	*B(p.Add(a, base.MemoryEA32(m, u(l0), 20, 21))) = b(F)
	{
		m.ExcTag = u(aI)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
d:
	return 0
f:
	ad = i(m.ExcTag)
	aN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ae = i(*S(p.Add(a, base.MemoryEA32(m, u(e), 11, 12))))
	if -1 < ae {
		goto p
	}
	af = *I(p.Add(a, u(e)))
	Fn9058(m, af)
	a = m.M
p:
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(aN)
		m.ExcPending = 1
	}
	goto a
h:
	k = 0
	l = *I(p.Add(a, v(u(c))+16))
	ak = *I(p.Add(a, v(u(c))+20))
	al = base.B2i32(f < k)
	if f < k {
		goto q
	}
	d = f
r:
	am = *I(p.Add(a, v(u(l0))+8))
	n = i(*S(p.Add(a, v(u(l0))+15)))
	an = base.B2i32(n < 0)
	if n < 0 {
		goto s
	}
	G = n
t:
	if d != G {
		o = l
		goto b
	}
	ao = *I(p.Add(a, v(u(l0))+4))
	if n < 0 {
		goto u
	}
	t = l0 + 4
v:
	if f < k {
		goto w
	}
	w = c + 16
x:
	if u(d) < 8 {
		g = k
		goto y
	}
	x = t
	H = d
	y = w
z:
	aO = *J(p.Add(a, base.MemoryEA32(m, u(y), 0, 8)))
	aP = *J(p.Add(a, base.MemoryEA32(m, u(x), 0, 8)))
	if aO != aP {
		o = l
		goto b
	}
	K = 8
	L = H + -8
	if 7 < u(L) {
		x = x + K
		H = L
		y = y + K
		goto z
	}
	g = d & -8
y:
	if u(d) <= u(g) {
		q = s
		goto e
	}
	z = t + g
	N = d - g
	A = w + g
A:
	ap = i(*B(p.Add(a, base.MemoryEA32(m, u(A), 0, 1))))
	aq = i(*B(p.Add(a, base.MemoryEA32(m, u(z), 0, 1))))
	if ap != aq {
		o = l
		goto b
	}
	O = 1
	P = N + -1
	if P == 0 {
		q = s
		goto e
	}
	z = z + O
	N = P
	A = A + O
	goto A
q:
	d = ak
	goto r
s:
	G = am
	goto t
u:
	t = ao
	goto v
w:
	w = l
	goto x
i:
	Q = o
	goto j
k:
	au = i(m.ExcTag)
	aQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	av = i(*S(p.Add(a, base.MemoryEA32(m, u(h), 11, 12))))
	if -1 < av {
		goto B
	}
	aw = *I(p.Add(a, u(h)))
	Fn9058(m, aw)
	a = m.M
B:
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(aQ)
		m.ExcPending = 1
	}
	goto a
	goto d
}
func Fn51190(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ai, c, e, d, aj, N, k, ak, l, O, al, am, P, an, f, ao i
	var Q, R, ap, n, aq, g, h, o, q, ar, T, as, r, at, au, U i
	var av, s, aw, ax, ay, t, w, V, az, W, x, aA, aB, aC, y, X i
	var Y, aD, aE, aF, aG, aH, z, A, Z, aI, aa, C, aJ, aK, aL, D i
	var ab, ac, aM, aN, aO, aP, ad, ae, aQ, E, F, af, aR, ag, G, aS i
	var aT, aU, H, ah, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 i
	var a7, a8, K i
	var L, a9 j
	_, _, _, _, _, _ = ao, aZ, a2, a3, a4, a5
	ai = m.G0
	c = ai - 128
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = aj
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = l4
	*I(p.Add(a, v(u(c))+16)) = l3
	*I(p.Add(a, v(u(c))+12)) = l2
	N = c + 4
	*I(p.Add(a, v(u(c))+8)) = N
k:
	k = 11089750
	ak = Fn51155(m, l4, N, l2, k, k, k)
	a = m.M
	if ak != 0 {
		goto k
	}
	l = d + 12
	O = c + 4
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if am < 0 {
		goto l
	}
	P = l
m:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	ao = base.B2i32(f < 0)
	if f < 0 {
		goto n
	}
	Q = d
o:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	ap = *I(p.Add(a, v(u(d))+4))
	if f < 0 {
		goto p
	}
	n = f
q:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	g = n
	h = R
	o = P
	q = Q
r:
	if g == 0 {
		goto s
	}
	if h == aq {
		goto c
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if ar == T {
		goto t
	}
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if as != T {
		goto c
	}
t:
	r = 1
	g = g + -1
	h = h + r
	o = o + r
	q = q + r
	goto r
d:
	m.G0 = c + 128
	return K
a:
	K = 0
	goto d
u:
	if base.B2i32(g == 0) == 0 {
		goto a
	}
	at = Fn51191(m, c+8, d+24)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if at != 0 {
		goto a
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 16, 4)))
	if av == 0 {
		goto a
	}
v:
	s = 11089750
	aw = Fn51155(m, l4, c+4, l2, s, s, s)
	a = m.M
	if aw != 0 {
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = e
	ax = Fn51157(m, U+16, c+4, l2, c+24, c+96)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	if ax == 0 {
		goto a
	}
	t = c + 8
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	Fn51151(m, w, V, az)
	a = m.M
	W = 1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	if x == aA {
		y = W
		goto f
	}
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 1))))
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if aB != aC {
		y = W
		goto f
	}
	*I(p.Add(a, u(w))) = x + 1
	y = 0
f:
	if y != 0 {
		goto a
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 16, 4)))
	if Y == 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+24)) = e + 16
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(Y&-2)), 4, 4)))
	aE = m.T0[aD].(func(*base.Module, i, i, i, i, i) i)(m, X+20, c+4, l2, c+24, l4)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	if aE == 0 {
		goto a
	}
	aG = 0
	*B(p.Add(a, v(u(c))+24)) = b(aG)
	base.MemoryFill(m, c+32, i(0), i(56))
	aH = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = aH
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = l4
	*I(p.Add(a, v(u(c))+104)) = l3
	*I(p.Add(a, v(u(c))+100)) = l2
	*I(p.Add(a, v(u(c))+96)) = c + 92
	z = c + 96
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4)))
	Fn51151(m, A, Z, aI)
	a = m.M
	aa = 1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	if C == aJ {
		D = aa
		goto g
	}
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+40)), 0, 1))))
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if aK != aL {
		D = aa
		goto g
	}
	*I(p.Add(a, u(A))) = C + 1
	D = 0
g:
	if D != 0 {
		goto h
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 16, 4)))
	if ac == 0 {
		goto h
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(ac&-2)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4))) = c + 24
	aN = m.T0[aM].(func(*base.Module, i, i, i, i, i) i)(m, ab+20, c+92, l2, c+116, l4)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	if aN != 0 {
		goto w
	}
h:
	aP = *I(p.Add(a, v(u(c))+4))
	ae = aP
x:
	L = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 8))) = L
	*J(p.Add(a, base.MemoryEA(m, v(u(c+44)), 0, 8))) = L
	*J(p.Add(a, v(u(c))+28)) = L
	aQ = 0
	*B(p.Add(a, v(u(c))+24)) = b(aQ)
	*I(p.Add(a, v(u(c))+92)) = ae
	*I(p.Add(a, v(u(c))+108)) = l4
	*I(p.Add(a, v(u(c))+104)) = l3
	*I(p.Add(a, v(u(c))+100)) = l2
	*I(p.Add(a, v(u(c))+96)) = c + 92
	E = c + 96
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	Fn51151(m, F, af, aR)
	a = m.M
	ag = 1
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	if G == aS {
		H = ag
		goto i
	}
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+52)), 0, 1))))
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	if aT != aU {
		H = ag
		goto i
	}
	*I(p.Add(a, u(F))) = G + 1
	H = 0
i:
	if H != 0 {
		goto e
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 16, 4)))
	if aV == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4))) = c + 24
	aW = Fn51175(m, ah+16, c+92, l2, c+116, l4)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto j
	}
	if aW == 0 {
		goto e
	}
	aY = *I(p.Add(a, v(u(c))+92))
	*I(p.Add(a, v(u(c))+4)) = aY
	aZ = Fn51176(m, e+144, c+24)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto j
	}
e:
	a4 = Fn7946(m, c+40)
	a = m.M
	a5 = Fn7946(m, c+28)
	a = m.M
	a6 = Fn51191(m, c+8, d+64)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	if a6 != 0 {
		K = 0
		goto d
	}
	a8 = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, u(l1))) = a8
	K = 1
	goto d
l:
	P = al
	goto m
n:
	Q = an
	goto o
p:
	n = ap
	goto q
c:
	goto u
s:
	*I(p.Add(a, u(O))) = R + n
	goto c
b:
	return 0
w:
	ad = *I(p.Add(a, v(u(c))+92))
	*I(p.Add(a, v(u(c))+4)) = ad
	base.MemoryCopy(m, e+80, c+24, i(64))
	ae = ad
	goto x
j:
	a1 = i(m.ExcTag)
	a9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a2 = Fn7946(m, c+40)
	a = m.M
	a3 = Fn7946(m, c+28)
	a = m.M
	{
		m.ExcTag = u(a1)
		m.ExcVals[0] = v(a9)
		m.ExcPending = 1
	}
	goto b
}
func Fn51241(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, o, y, g, k, a4, a5, a6, a7, z, A, s, t, a8, a9, ba i
	var bb, bc, bd, C, q, w, be, bf, bg, bh, E, F, bi, bj, G, bk i
	var H, bl, bm, K, L, N, bn, O, bo, bp, bq, P, br, bs, bt, bu i
	var bv, bw, bx, Q, x, R, T, by, bz, U, V, W, bA, c, X, bB i
	var Y, Z, bC, bD, aa, ab, bE, ac, ad, bF, bG, ae, l, f, af, bH i
	var bI, ag, bJ, ah, bK, ai, n, h, aj, bL, ak, bM, bN, al, bO, bP i
	var bQ, am, an, bR, ao, ap, aq, bS, bT, ar, as, at, au, av, aw, ax i
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN i
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 i
	var bU, bV, bW, bX, bY, bZ, b0, b1, e, b2, b3, b4, b5, b6, b7, b8 j
	var b9, a2, ca, cb, a3, cc j
	var cd, ce, cf, cg d
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a8, a9, ba, bb, bc, bd, bn, bp, bq, bs, bt, bu, bv, bw, bx, by
	_, _, _ = bz, bB, bT
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if r != o {
		Q = 8
		x = l1 + Q
		R = l0 + Q
		T = *I(p.Add(a, u(l0)))
		if T>>31 != T {
			bz = Fn50973(m, R)
			a = m.M
		} else {
			by = Fn50980(m, R)
			a = m.M
		}
		U = l0 + 8
		V = o >> 31
		if V != o {
			bT = Fn51248(m, U, x)
			a = m.M
		} else {
			b1 = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8))) = b1
			aW = 16
			W = l1 + aW
			bA = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(l0+aW)), 0, 4))) = bA
			e = 0
			*J(p.Add(a, u(x))) = e
			c = 0
			*I(p.Add(a, u(W))) = c
			X = 24
			bB = Fn51248(m, l0+X, l1+X)
			a = m.M
			Y = 400
			Z = l1 + Y
			bC = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(l0+Y)), 0, 4))) = bC
			b2 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 392, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 392, 8))) = b2
			*I(p.Add(a, u(Z))) = c
			*J(p.Add(a, v(u(l1))+392)) = e
			bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 404, 1))))
			*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 404, 1))) = b(bD)
			aa = 416
			ab = l1 + aa
			bE = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(l0+aa)), 0, 4))) = bE
			b3 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 408, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 408, 8))) = b3
			*I(p.Add(a, u(ab))) = c
			*J(p.Add(a, v(u(l1))+408)) = e
			ac = 428
			ad = l1 + ac
			bF = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(l0+ac)), 0, 4))) = bF
			b4 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 420, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 420, 8))) = b4
			*J(p.Add(a, v(u(l1))+420)) = e
			*I(p.Add(a, u(ad))) = c
			*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 432, 8))) = e
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 440, 4))) = c
			b5 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 432, 8)))
			*J(p.Add(a, v(u(l0))+432)) = b5
			bG = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 440, 4)))
			*I(p.Add(a, v(u(l0))+440)) = bG
			*J(p.Add(a, v(u(l1))+432)) = e
			*I(p.Add(a, v(u(l1))+440)) = c
			ae = 448
			l = l0 + ae
			f = l1 + ae
			b6 = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = b6
			aX = 456
			af = l1 + aX
			bH = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(l0+aX)), 0, 4))) = bH
			*I(p.Add(a, u(af))) = c
			*J(p.Add(a, u(f))) = e
			cg = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
			*D(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8))) = cg
			bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 1))))
			*B(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 1))) = b(bI)
			aY = 484
			ag = l1 + aY
			bJ = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(l0+aY)), 0, 4))) = bJ
			b7 = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 8))) = b7
			*J(p.Add(a, v(u(f))+28)) = e
			*I(p.Add(a, u(ag))) = c
			aZ = 496
			ah = l1 + aZ
			bK = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(l0+aZ)), 0, 4))) = bK
			b8 = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 8))) = b8
			*J(p.Add(a, v(u(f))+40)) = e
			*I(p.Add(a, u(ah))) = c
			ai = 504
			n = l0 + ai
			h = l1 + ai
			aj = 0
			bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
			*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(bL)
			a0 = 516
			ak = l1 + a0
			bM = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(l0+a0)), 0, 4))) = bM
			b9 = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 8))) = b9
			*I(p.Add(a, u(ak))) = aj
			a2 = 0
			*J(p.Add(a, v(u(h))+4)) = a2
			bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 1))))
			*B(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 1))) = b(bN)
			a1 = 532
			al = l1 + a1
			bO = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(l0+a1)), 0, 4))) = bO
			ca = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 8))) = ca
			*J(p.Add(a, v(u(h))+20)) = a2
			*I(p.Add(a, u(al))) = aj
			bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 1))))
			*B(p.Add(a, base.MemoryEA(m, v(u(n)), 32, 1))) = b(bP)
			bQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 540, 1))))
			*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 540, 1))) = b(bQ)
			am = 552
			an = l1 + am
			bR = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(l0+am)), 0, 4))) = bR
			cb = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 544, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 544, 8))) = cb
			a3 = 0
			*J(p.Add(a, v(u(l1))+544)) = a3
			ao = 0
			*I(p.Add(a, u(an))) = ao
			ap = 564
			aq = l1 + ap
			bS = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(l0+ap)), 0, 4))) = bS
			cc = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 556, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 556, 8))) = cc
			*J(p.Add(a, v(u(l1))+556)) = a3
			*I(p.Add(a, u(aq))) = ao
		}
		*I(p.Add(a, u(l0))) = V ^ o
		return l0
	}
	y = 8
	g = l0 + y
	k = l1 + y
	if r>>31 != r {
		Fn29413(m, g, k)
		a = m.M
		ar = 24
		Fn29413(m, l0+ar, l1+ar)
		a = m.M
		as = 40
		Fn29413(m, l0+as, l1+as)
		a = m.M
		at = 64
		bZ = *J(p.Add(a, base.MemoryEA(m, v(u(l1+at)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+at)), 0, 8))) = bZ
		b0 = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 48, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 8))) = b0
		au = 72
		bs = Fn51220(m, l0+au, l1+au)
		a = m.M
		aV = 104
		base.MemoryCopy(m, l0+aV, l1+aV, i(64))
		aP = 168
		aQ = 200
		bt = Fn51220(m, l0+aP, l1+aP)
		a = m.M
		aR = 224
		Fn29413(m, l0+aQ, l1+aQ)
		a = m.M
		cf = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 208, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(g)), 208, 8))) = cf
		aS = 256
		aT = 312
		bu = Fn51220(m, l0+aR, l1+aR)
		a = m.M
		aU = 348
		bv = Fn51246(m, l0+aS, l1+aS)
		a = m.M
		bw = Fn51247(m, l0+aT, l1+aT)
		a = m.M
		bx = Fn51220(m, l0+aU, l1+aU)
		a = m.M
		return l0
	}
	a4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < a4 {
	} else {
		a5 = *I(p.Add(a, u(g)))
		a6 = *I(p.Add(a, v(u(g))+8))
		Fn9018(m, a5, a6&2147483647)
		a = m.M
	}
	bU = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, u(g))) = bU
	az = 16
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l1+az)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+az)), 0, 4))) = a7
	z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))) = b(z)
	*B(p.Add(a, u(k))) = b(z)
	A = 24
	s = l0 + A
	t = l1 + A
	Fn29413(m, s, t)
	a = m.M
	av = 40
	Fn29413(m, l0+av, l1+av)
	a = m.M
	aw = 56
	ax = 80
	Fn29413(m, l0+aw, l1+aw)
	a = m.M
	ay = 88
	bV = *J(p.Add(a, base.MemoryEA(m, v(u(l1+ax)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+ax)), 0, 8))) = bV
	bW = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 48, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 48, 8))) = bW
	a8 = Fn51220(m, l0+ay, l1+ay)
	a = m.M
	aG = 120
	base.MemoryCopy(m, l0+aG, l1+aG, i(64))
	aA = 184
	aB = 216
	a9 = Fn51220(m, l0+aA, l1+aA)
	a = m.M
	aC = 240
	Fn29413(m, l0+aB, l1+aB)
	a = m.M
	cd = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 208, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(s)), 208, 8))) = cd
	aD = 272
	aE = 328
	ba = Fn51220(m, l0+aC, l1+aC)
	a = m.M
	aF = 364
	bb = Fn51246(m, l0+aD, l1+aD)
	a = m.M
	bc = Fn51247(m, l0+aE, l1+aE)
	a = m.M
	bd = Fn51220(m, l0+aF, l1+aF)
	a = m.M
	C = 392
	q = l0 + C
	w = l1 + C
	be = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < be {
	} else {
		bf = *I(p.Add(a, u(q)))
		bg = *I(p.Add(a, v(u(q))+8))
		Fn9018(m, bf, bg&2147483647)
		a = m.M
	}
	bX = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, u(q))) = bX
	aJ = 400
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l1+aJ)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+aJ)), 0, 4))) = bh
	E = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))) = b(E)
	*B(p.Add(a, u(w))) = b(E)
	F = 404
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+F)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+F)), 0, 1))) = b(bi)
	aH = 408
	aI = 420
	Fn29413(m, l0+aH, l1+aH)
	a = m.M
	Fn29413(m, l0+aI, l1+aI)
	a = m.M
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 432, 4)))
	if bj == 0 {
	} else {
		G = l0 + 432
		bk = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
		Fn50978(m, G, bk)
		a = m.M
		H = *I(p.Add(a, v(u(l0))+432))
		bl = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 440, 4)))
		Fn9018(m, H, bl-H)
		a = m.M
		*I(p.Add(a, v(u(l0))+440)) = 0
		*J(p.Add(a, v(u(l0))+432)) = 0
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 440, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 440, 4))) = bm
	bY = *J(p.Add(a, v(u(l1))+432))
	*J(p.Add(a, v(u(l0))+432)) = bY
	*I(p.Add(a, v(u(l1))+440)) = 0
	*J(p.Add(a, v(u(l1))+432)) = 0
	K = 448
	L = l0 + K
	N = l1 + K
	Fn29413(m, L, N)
	a = m.M
	ce = *D(p.Add(a, base.MemoryEA(m, v(u(N)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(L)), 16, 8))) = ce
	aK = 472
	bn = Fn51220(m, l0+aK, l1+aK)
	a = m.M
	O = 504
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+O)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+O)), 0, 1))) = b(bo)
	aL = 508
	aM = 524
	bp = Fn51252(m, l0+aL, l1+aL)
	a = m.M
	bq = Fn51252(m, l0+aM, l1+aM)
	a = m.M
	P = 540
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+P)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+P)), 0, 1))) = b(br)
	aN = 544
	aO = 556
	Fn29413(m, l0+aN, l1+aN)
	a = m.M
	Fn29413(m, l0+aO, l1+aO)
	a = m.M
	return l0
}
func Fn51945(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, c, P, Q, R, af, ag, ah, T, ai, aj, U, ak, V, W, h i
	var d, l, al, am, an, n, o, ao, ap, aq, q, F, r, ar, as, at i
	var s, X, au, G, Y, t, av, aw, H, K, f, ax, ay, az, aA, Z i
	var aB, aC, L, aD, aa, aE, aF, aG, aH, aI, aJ, aK, aL, aM, N, aN i
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, ab, g, a0, a1 i
	var w, x, e, y, a2, a3, a4, z, A, a5, a6, a7, C, O, D, a8 i
	var a9, ba, E, bb i
	var ac, ad, bc, bd, be, bf j
	_, _ = aM, aU
	ae = m.G0
	c = ae - 208
	m.G0 = c
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6049, 1))))
	Q = 1
	*B(p.Add(a, v(u(l0))+v(k[43]))) = b(Q)
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6896, 1))))
	*B(p.Add(a, v(u(l0))+v(k[44]))) = b(Q)
	ac = *J(p.Add(a, v(u(l0))+1440))
	*J(p.Add(a, v(u(l0))+1440)) = ac & -262145
	af = *I(p.Add(a, v(u(l0))+1752))
	ag = *I(p.Add(a, v(u(l0))+1736))
	ah = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	base.MemoryFill(m, c+12, i(0), i(196))
	ad = ac & 262144
	T = Fn52009(m, 1057771, 32, 0, c+12)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *I(p.Add(a, k[10]))
	base.MemoryFill(m, c+12, i(0), i(196))
	U = Fn52008(m, 325596, 0, c+12)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if U != 0 {
		goto k
	}
	V = aj
l:
	*I(p.Add(a, v(u(l0))+1752)) = V
	if T != 0 {
		goto m
	}
	W = ah
n:
	*I(p.Add(a, v(u(l0))+1736)) = W
	h = 1
	d = *I(p.Add(a, v(u(l0))+1736))
	l = *I(p.Add(a, k[10]))
	if d == l {
		n = h
		goto c
	}
	if l == 0 {
		n = 1
		goto c
	}
	if l == 15060140 {
		n = 1
		goto c
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	an = Fn9471(m, al, am)
	a = m.M
	n = base.B2i32(d == 15060140) | base.B2i32(an == 0)
c:
	*B(p.Add(a, v(u(l0))+v(k[45]))) = b(n)
	o = *I(p.Add(a, v(u(l0))+1752))
	if d == o {
		q = h
		goto d
	}
	if o == 0 {
		q = h
		goto d
	}
	if o == 15060140 {
		q = h
		goto d
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	aq = Fn9471(m, ao, ap)
	a = m.M
	q = base.B2i32(d == 15060140) | base.B2i32(aq == 0)
d:
	*B(p.Add(a, v(u(l0))+v(k[46]))) = b(q)
	F = 1
	r = *I(p.Add(a, v(u(l0))+1732))
	if d == r {
		s = F
		goto e
	}
	if r == 0 {
		s = F
		goto e
	}
	if r == 15060140 {
		s = F
		goto e
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	at = Fn9471(m, ar, as)
	a = m.M
	s = base.B2i32(d == 15060140) | base.B2i32(at == 0)
e:
	*B(p.Add(a, v(u(l0))+v(k[47]))) = b(s)
	X = Fn46588(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	if G == Y {
		K = G
		goto j
	}
	t = G
o:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 28, 4)))
	if aw == l1 {
		K = t
		goto j
	}
	H = t + 4
	if H != Y {
		t = H
		goto o
	}
	K = H
j:
	f = K
f:
	ax = Fn46588(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	if f == az {
		goto p
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 24, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 4)))
	L = m.T0[aC].(func(*base.Module, i) i)(m, Z)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aa = 1
	if L == 0 {
		w = aa
		goto b
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 8, 4)))
	m.T0[aF].(func(*base.Module, i, i))(m, c+12, L)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = Fn46667(m, l0, c+12)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto q
	}
	aW = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))))
	if -1 < aW {
		goto r
	}
	aX = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, aX)
	a = m.M
r:
	if aH != 0 {
		w = aa
		goto b
	}
	aY = Fn46588(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 4, 4)))
	if f == ab {
		goto f
	}
	g = f + 4
s:
	if g != ab {
		goto t
	}
	f = g
	goto f
a:
	bb = i(m.ExcTag)
	be = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6896, 1))) = b(R)
	*B(p.Add(a, v(u(l0))+v(k[43]))) = b(P)
	if ad == 0 {
		goto u
	}
	bf = *J(p.Add(a, v(u(l0))+1440))
	*J(p.Add(a, v(u(l0))+1440)) = bf | 262144
u:
	{
		m.ExcTag = u(bb)
		m.ExcVals[0] = v(be)
		m.ExcPending = 1
	}
	return 0
k:
	V = U
	goto l
m:
	W = T
	goto n
b:
	*I(p.Add(a, v(u(l0))+1752)) = af
	*I(p.Add(a, v(u(l0))+1736)) = ag
	x = 1
	e = *I(p.Add(a, v(u(l0))+1736))
	y = *I(p.Add(a, k[10]))
	if e == y {
		z = x
		goto g
	}
	if y == 0 {
		z = 1
		goto g
	}
	if y == 15060140 {
		z = 1
		goto g
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 4)))
	a4 = Fn9471(m, a2, a3)
	a = m.M
	z = base.B2i32(e == 15060140) | base.B2i32(a4 == 0)
g:
	*B(p.Add(a, v(u(l0))+v(k[45]))) = b(z)
	A = *I(p.Add(a, v(u(l0))+1752))
	if e == A {
		C = x
		goto h
	}
	if A == 0 {
		C = x
		goto h
	}
	if A == 15060140 {
		C = x
		goto h
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 4)))
	a7 = Fn9471(m, a5, a6)
	a = m.M
	C = base.B2i32(e == 15060140) | base.B2i32(a7 == 0)
h:
	*B(p.Add(a, v(u(l0))+v(k[46]))) = b(C)
	O = 1
	D = *I(p.Add(a, v(u(l0))+1732))
	if e == D {
		E = O
		goto i
	}
	if D == 0 {
		E = O
		goto i
	}
	if D == 15060140 {
		E = O
		goto i
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 16, 4)))
	ba = Fn9471(m, a8, a9)
	a = m.M
	E = base.B2i32(e == 15060140) | base.B2i32(ba == 0)
i:
	*B(p.Add(a, v(u(l0))+v(k[47]))) = b(E)
	*B(p.Add(a, v(u(l0))+v(k[44]))) = b(R)
	*B(p.Add(a, v(u(l0))+v(k[43]))) = b(P)
	if ad == 0 {
		goto v
	}
	bd = *J(p.Add(a, v(u(l0))+1440))
	*J(p.Add(a, v(u(l0))+1440)) = bd | 262144
v:
	m.G0 = c + 208
	return w
p:
	if l1 != 0 {
		w = 0
		goto b
	}
	aM = 0
	N = *I(p.Add(a, base.MemoryEA(m, 0, 18385280, 4)))
	aN = i(*B(p.Add(a, k[48])))
	if aN != 0 {
		goto w
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 44, 4)))
	aQ = m.T0[aP].(func(*base.Module, i, i) i)(m, N, l0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18385932, 4))) = aQ
w:
	aS = Fn46521(m, N, l0, 80400)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = 0
	aV = *I(p.Add(a, base.MemoryEA(m, 0, 18385932, 4)))
	*I(p.Add(a, k[49])) = aV
	w = aS
	goto b
q:
	aJ = i(m.ExcTag)
	bc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aK = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))))
	if -1 < aK {
		goto x
	}
	aL = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, aL)
	a = m.M
x:
	{
		m.ExcTag = u(aJ)
		m.ExcVals[0] = v(bc)
		m.ExcPending = 1
	}
	goto a
t:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 28, 4)))
	if a1 == l1 {
		f = g
		goto f
	}
	g = g + 4
	goto s
}
func Fn51962(m *base.Module, l0 int32, l1 int32) int32 {
	var b, x, y, z, A, B, C, D, E, F, G, H, I, J, K, L i
	var M, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab i
	var ac, ad, ae, c, d, af, ag, e, ah, ai, f, aj, ak, g, al, am i
	var h, an, ao, j, ap, aq, k, ar, as, l, at, au, n, av, aw, o i
	var ax, ay, q, az, aA, r, aB, aC, s, aD, aE, t, aF, aG, u, aH i
	var aI, v, aJ, aK, w, aL, aM, a i
	if l1 != 0 {
		goto d
	}
	b = 1
	x = Fn51970(m, l0, 11139800, 11139808)
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		a = b
		goto b
	}
	z = Fn51970(m, l0, 11139816, 11139824)
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		a = b
		goto b
	}
	B = Fn51970(m, l0, 11139832, 11139840)
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		a = b
		goto b
	}
	D = Fn51970(m, l0, 11139848, 11139856)
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		a = b
		goto b
	}
	F = Fn51970(m, l0, 11139864, 11139872)
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		a = b
		goto b
	}
	H = Fn51970(m, l0, 11139880, 11139888)
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		a = b
		goto b
	}
	J = Fn51970(m, l0, 11139896, 11139904)
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		a = b
		goto b
	}
	L = Fn51970(m, l0, 11139912, 11139920)
	M = m.ExcPending
	if M != 0 {
		goto a
	}
	if L != 0 {
		a = b
		goto b
	}
	N = Fn51970(m, l0, 11139928, 11139936)
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		a = b
		goto b
	}
	P = Fn51970(m, l0, 11139944, 11139952)
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		a = b
		goto b
	}
	R = Fn51970(m, l0, 11139960, 11139968)
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		a = b
		goto b
	}
	T = Fn51970(m, l0, 11139976, 11139984)
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		a = b
		goto b
	}
	V = Fn51970(m, l0, 11139992, 11140000)
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		a = b
		goto b
	}
	X = Fn51970(m, l0, 11140008, 11140016)
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		a = b
		goto b
	}
	Z = Fn51970(m, l0, 11140024, 11140032)
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		a = b
		goto b
	}
	ab = Fn51970(m, l0, 11140040, 11140048)
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		a = b
		goto b
	}
	ad = Fn51970(m, l0, 11140056, 11140064)
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto c
	}
	a = b
b:
	return a
c:
	a = 0
	goto b
d:
	c = 1
	d = 11139808
	af = Fn51970(m, l0, d, d)
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		a = c
		goto b
	}
	e = 11139824
	ah = Fn51970(m, l0, e, e)
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		a = c
		goto b
	}
	f = 11139840
	aj = Fn51970(m, l0, f, f)
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		a = c
		goto b
	}
	g = 11139856
	al = Fn51970(m, l0, g, g)
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		a = c
		goto b
	}
	h = 11139872
	an = Fn51970(m, l0, h, h)
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		a = c
		goto b
	}
	j = 11139888
	ap = Fn51970(m, l0, j, j)
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		a = c
		goto b
	}
	k = 11139904
	ar = Fn51970(m, l0, k, k)
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		a = c
		goto b
	}
	l = 11139920
	at = Fn51970(m, l0, l, l)
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		a = c
		goto b
	}
	n = 11139936
	av = Fn51970(m, l0, n, n)
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		a = c
		goto b
	}
	o = 11139952
	ax = Fn51970(m, l0, o, o)
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 0 {
		a = c
		goto b
	}
	q = 11139968
	az = Fn51970(m, l0, q, q)
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az != 0 {
		a = c
		goto b
	}
	r = 11139984
	aB = Fn51970(m, l0, r, r)
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		a = c
		goto b
	}
	s = 11140000
	aD = Fn51970(m, l0, s, s)
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 0 {
		a = c
		goto b
	}
	t = 11140016
	aF = Fn51970(m, l0, t, t)
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		a = c
		goto b
	}
	u = 11140032
	aH = Fn51970(m, l0, u, u)
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		a = c
		goto b
	}
	v = 11140048
	aJ = Fn51970(m, l0, v, v)
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		a = c
		goto b
	}
	w = 11140064
	aL = Fn51970(m, l0, w, w)
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != 0 {
		a = c
		goto b
	}
	goto c
a:
	return 0
}
func Fn52146(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	c := m.M
	var b, e, I, f, a, z, J, l, K, af, n, ag, L, N, r, ah i
	var O, o, P, A, d, s, C, Q, t, ai, R, aj, g, S, D, h i
	var T, U, ak, w, q, V, x, al, W, X, j, Y, am, Z, aa, ab i
	var ac, ad, ae, E, F, y, G, an, ao, k, H i
	b = l0 + l1
	if 1 <= l3 {
		goto m
	}
	H = l0
f:
	return base.B2i32(u(H) < u(b))
m:
	e = l2 + l3
	I = l7 & 255
	f = l2
	a = l0
g:
	if u(e) <= u(f) {
		goto c
	}
	z = i(*B(p.Add(c, base.MemoryEA(m, v(u(f)), 0, 1))))
	if z == I {
		goto c
	}
	if z == l6&255 {
		goto c
	}
	J = l5 & 255
	if z == J {
		goto n
	}
	E = f
h:
	F = E
	y = a
o:
	if y != b {
		goto p
	}
q:
	return 1
a:
	return k
r:
	k = G
	goto a
p:
	G = 1
	an = i(*B(p.Add(c, base.MemoryEA(m, v(u(F)), 0, 1))))
	ao = i(*B(p.Add(c, base.MemoryEA(m, v(u(y)), 0, 1))))
	if an == ao {
		f = F + G
		a = y + G
		goto g
	}
	goto r
i:
	E = K
	goto h
c:
	if f == e {
		H = a
		goto f
	}
	n = f + 1
	ag = i(*B(p.Add(c, base.MemoryEA(m, v(u(f)), 0, 1))))
	if ag == l6&255 {
		goto s
	}
	if l4 == 0 {
		o = a
		goto d
	}
	if u(b) <= u(a) {
		o = a
		goto d
	}
	L = l0 + l1
	N = L - a
	r = a
t:
	ah = i(*B(p.Add(c, base.MemoryEA(m, v(u(r)), 0, 1))))
	if ah != l7&255 {
		o = r
		goto d
	}
	O = N + -1
	if O != 0 {
		N = O
		r = r + 1
		goto t
	}
	o = L
d:
	if u(e) <= u(n) {
		D = o
		h = n
		goto j
	}
	P = l0 + l1
	A = l7 & 255
	d = o
	s = n
u:
	C = i(*B(p.Add(c, base.MemoryEA(m, v(u(s)), 0, 1))))
	if C == A {
		goto v
	}
	if C != l6&255 {
		D = d
		h = s
		goto j
	}
v:
	if C != A {
		goto w
	}
	if l4 == 0 {
		g = d
		goto b
	}
	if u(b) <= u(d) {
		g = d
		goto b
	}
	Q = P - d
	t = d
x:
	ai = i(*B(p.Add(c, base.MemoryEA(m, v(u(t)), 0, 1))))
	if ai != A {
		g = t
		goto b
	}
	R = Q + -1
	if R != 0 {
		Q = R
		t = t + 1
		goto x
	}
	g = P
b:
	S = s + 1
	if S != e {
		d = g
		s = S
		goto u
	}
	D = g
	h = e
j:
	if h != e {
		goto y
	}
	return 0
n:
	l = f + 1
	if u(l) < u(e) {
		goto z
	}
	K = f
A:
	if l4 == 0 {
		goto i
	}
	if u(e) <= u(l) {
		goto i
	}
	if u(b) <= u(a) {
		E = l
		goto h
	}
	af = i(*B(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 1))))
	if af != J {
		k = 1
		goto a
	}
	F = l
	y = a + 1
	goto o
z:
	K = l
	goto A
s:
	Z = 1
	if a == b {
		k = Z
		goto a
	}
	aa = i(*B(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 1))))
	if l4 == 0 {
		goto B
	}
	if aa&255 == I {
		k = Z
		goto a
	}
B:
	ab = 255
	if aa&ab == l5&ab {
		goto C
	}
	ac = 1
D:
	if l4 != 0 {
		goto E
	}
	ad = 1
F:
	ae = a + ad
	if u(n) < u(e) {
		f = n
		a = ae
		goto g
	}
	H = ae
	goto f
w:
	if l4 == 0 {
		goto k
	}
	if u(b) <= u(d+1) {
		goto k
	}
	aj = i(*B(p.Add(c, base.MemoryEA(m, v(u(d)), 0, 1))))
	if aj == l5&255 {
		g = d + 2
		goto b
	}
k:
	if d == b {
		goto q
	}
	g = d
	goto b
y:
	T = i(*B(p.Add(c, base.MemoryEA(m, v(u(h)), 0, 1))))
	if T != l5&255 {
		w = T
		goto e
	}
	if l4 != 0 {
		w = l5
		goto e
	}
	U = h + 1
	if u(e) <= u(U) {
		w = l5
		goto e
	}
	ak = i(*B(p.Add(c, base.MemoryEA(m, v(u(U)), 0, 1))))
	w = ak
e:
	q = D
G:
	if u(b) <= u(q) {
		X = q
		goto l
	}
	V = b - q
	x = q
H:
	al = i(*B(p.Add(c, base.MemoryEA(m, v(u(x)), 0, 1))))
	if al == w&255 {
		X = x
		goto l
	}
	W = V + -1
	if W != 0 {
		V = W
		x = x + 1
		goto H
	}
	j = b
I:
	Y = base.B2i32(j == b)
	if j == b {
		k = Y
		goto a
	}
	am = Fn52146(m, j, b-j, h, e-h, l4, l5, l6, l7)
	c = m.M
	if am != 0 {
		q = j + 1
		goto G
	}
	k = Y
	goto a
l:
	j = X
	goto I
C:
	ac = 2
	goto D
E:
	ad = ac
	goto F
}
func Fn53459(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var U, d, V, W, X, r, s, E, l, Y, Z, t, F, w, aa, ab i
	var G, ac, ad, f, ae, H, J, K, g, x, L, y, c, af, ag, N i
	var h, ah, O, ai, P, n, z, Q, A, e, aj, ak, al, am, an, o i
	var ao, R, ap, T, aq, ar, as, at, au, av, aw, ax, ay, az, C, D i
	var aA, aB, aC, q, aD, aE, aF, k i
	var aG, aH j
	_, _, _, _, _, _ = V, ae, ah, ak, ao, aq
	U = m.G0
	d = U - 32
	m.G0 = d
	V = Fn9696(m, l2, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if r < 0 {
		goto g
	}
	s = r
h:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1<<2)), 14853712, 4)))
	l = Fn9478(m, E)
	a = m.M
	if u(s) < u(l) {
		F = r
		goto i
	}
	Y = Fn7963(m, l2, s-l, l, E)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	t = i(*S(p.Add(a, v(u(l2))+11)))
	if Y == 0 {
		goto j
	}
	F = t
i:
	if -1 < F {
		goto e
	}
	w = 0
	aa = *I(p.Add(a, u(l2)))
	*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))) = b(w)
	*I(p.Add(a, v(u(l2))+4)) = w
	k = w
b:
	m.G0 = d + 32
	return k
a:
	return 0
c:
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < aD {
		k = q
		goto b
	}
	aE = *I(p.Add(a, u(c)))
	aF = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aE, aF&2147483647)
	a = m.M
	k = q
	goto b
k:
	aA = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aA {
		goto l
	}
	aB = *I(p.Add(a, u(e)))
	aC = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, aB, aC&2147483647)
	a = m.M
l:
	q = 1
	goto c
m:
	D = 0
	*B(p.Add(a, v(u(l2))+11)) = b(D)
	*B(p.Add(a, u(l2))) = b(D)
	q = D
	goto c
e:
	C = 0
	*B(p.Add(a, v(u(l2))+11)) = b(C)
	*B(p.Add(a, u(l2))) = b(C)
	k = C
	goto b
j:
	ab = *I(p.Add(a, v(u(l2))+4))
	if t < 0 {
		goto n
	}
	G = t
o:
	Fn7968(m, l2, G-l, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *I(p.Add(a, v(u(l2))+4))
	f = i(*S(p.Add(a, v(u(l2))+11)))
	ae = base.B2i32(f < 0)
	if f < 0 {
		goto p
	}
	H = f
q:
	J = *I(p.Add(a, u(l2)))
	if f < 0 {
		goto r
	}
	K = l2
s:
	g = H
t:
	if g == 0 {
		goto u
	}
	x = g + -1
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(K+-1+g)), 0, 1))))
	if L == 92 {
		goto v
	}
	if L != 47 {
		g = x
		goto t
	}
v:
	if x != -1 {
		goto w
	}
u:
	if -1 < f {
		goto e
	}
	y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))) = b(y)
	*I(p.Add(a, v(u(l2))+4)) = y
	k = y
	goto b
g:
	s = X
	goto h
n:
	G = ab
	goto o
p:
	H = ad
	goto q
r:
	K = J
	goto s
w:
	c = Fn7955(m, d+16, l2, g, -1, d+4)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn7968(m, l2, x, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto d
	}
	N = *I(p.Add(a, u(l2)))
	h = i(*S(p.Add(a, v(u(l2))+11)))
	ah = base.B2i32(h < 0)
	if h < 0 {
		goto x
	}
	O = l2
y:
	ai = *I(p.Add(a, v(u(l2))+4))
	if h < 0 {
		goto z
	}
	P = h
A:
	n = P + 1
B:
	if n == 1 {
		goto C
	}
	z = n + -1
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(O+n+-2)), 0, 1))))
	if Q == 92 {
		goto D
	}
	if Q != 47 {
		n = z
		goto B
	}
D:
	if z != 0 {
		goto E
	}
C:
	if -1 < h {
		goto m
	}
	A = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))) = b(A)
	*I(p.Add(a, v(u(l2))+4)) = A
	q = A
	goto c
d:
	aw = i(m.ExcTag)
	aH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < ax {
		goto F
	}
	ay = *I(p.Add(a, u(c)))
	az = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, ay, az&2147483647)
	a = m.M
F:
	{
		m.ExcTag = u(aw)
		m.ExcVals[0] = v(aH)
		m.ExcPending = 1
	}
	goto a
x:
	O = N
	goto y
z:
	P = ai
	goto A
E:
	e = Fn7955(m, d+4, l2, z, -1, d+31)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto d
	}
	ak = Fn9696(m, l2, e)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto f
	}
	Fn7959(m, l2, 47)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto f
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	ao = base.B2i32(o < 0)
	if o < 0 {
		goto G
	}
	R = c
H:
	ap = *I(p.Add(a, v(u(c))+4))
	if o < 0 {
		goto I
	}
	T = o
J:
	aq = Fn7953(m, l2, R, T)
	a = m.M
	ar = m.ExcPending
	if ar == 0 {
		goto k
	}
f:
	as = i(m.ExcTag)
	aG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	at = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < at {
		goto K
	}
	au = *I(p.Add(a, u(e)))
	av = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, au, av&2147483647)
	a = m.M
K:
	{
		m.ExcTag = u(as)
		m.ExcVals[0] = v(aG)
		m.ExcPending = 1
	}
	goto d
G:
	R = an
	goto H
I:
	T = ap
	goto J
}
func Fn53997(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var Z, c, aa, ab, w, e, x, ac, ad, y, ae, z, A, af, ag, ah i
	var ai, q, C, d, r, g, D, E, aj, ak, al, F, G, am, an, ao i
	var k, K, s, ap, aq, ar, L, as, at, au, av, aw, ax, ay, o, N i
	var az, aA, aB, O, P, aC, l, aD, aE, aF, aG, aH, aI i
	var t, n, Q, R, S, T, V, W, X, f, Y, aJ j
	_, _, _, _, _, _, _ = ac, af, aj, am, az, aF, aH
	Z = m.G0
	c = Z - 1312
	m.G0 = c
	base.MemoryFill(m, c+1152, i(0), i(63))
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1224)), 0, 8))) = t
	aa = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+1244)), 0, 1))) = b(aa)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1216, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1236, 8))) = t
	ab = 1
	*B(p.Add(a, v(u(c))+1232)) = b(ab)
	base.MemoryFill(m, c+1248, i(0), i(60))
	w = c + 24
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = n
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = e
	x = c + 36
	*I(p.Add(a, u(w))) = x
	*J(p.Add(a, v(u(c))+16)) = n
	*I(p.Add(a, v(u(c))+556)) = e
	*J(p.Add(a, v(u(c))+548)) = n
	*I(p.Add(a, v(u(c))+20)) = x
	ac = 28
	ad = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(28), 4)))))
	y = 1
	ae = ad + y
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(28), 4))), u(ae))
	z = c + 568
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c+576)), 0, 4))) = e
	A = c + 580
	*I(p.Add(a, u(z))) = A
	*J(p.Add(a, v(u(c))+560)) = n
	*I(p.Add(a, v(u(c))+1100)) = e
	*J(p.Add(a, v(u(c))+1092)) = n
	*I(p.Add(a, v(u(c))+564)) = A
	af = 572
	ag = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(572), 4)))))
	ah = ag + y
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(572), 4))), u(ah))
	*I(p.Add(a, v(u(c))+1108)) = e
	*B(p.Add(a, v(u(c))+1106)) = b(e)
	*I(p.Add(a, v(u(c))+1120)) = e
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	Q = 56
	R = 65280
	S = 40
	T = 16711680
	V = 24
	W = 4278190080
	X = 8
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = l1<<(uint(Q)%64) | l1&R<<(uint(S)%64) | (l1&T<<(uint(V)%64) | l1&W<<(uint(X)%64)) | (j(v(l1)>>(uint(X)%64))&W | j(v(l1)>>(uint(V)%64))&T | (j(v(l1)>>(uint(S)%64))&R | j(v(l1)>>(uint(Q)%64))))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = 8
	*B(p.Add(a, v(u(q))+4)) = b(e)
	*I(p.Add(a, u(q))) = C
	d = c + 16
	r = 1
	g = 0
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = f
	D = c + 568
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = f
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(r)
	*I(p.Add(a, v(u(d))+1084)) = g
	*J(p.Add(a, v(u(d))+1076)) = f
	E = c + 580
	*I(p.Add(a, v(u(d))+548)) = E
	*I(p.Add(a, base.MemoryEA(m, v(u(c+576)), 0, 4))) = g
	*I(p.Add(a, u(D))) = E
	aj = 556
	ak = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	al = ak + r
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(al))
	*J(p.Add(a, u(d))) = f
	F = c + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = f
	*I(p.Add(a, v(u(d))+540)) = g
	*J(p.Add(a, v(u(d))+532)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = g
	G = c + 36
	*I(p.Add(a, v(u(d))+4)) = G
	*I(p.Add(a, u(F))) = G
	am = 12
	an = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	ao = an + r
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(ao))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = f
	*H(p.Add(a, v(u(d))+1088)) = h(g)
	*B(p.Add(a, v(u(d))+1090)) = b(g)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1292, 4))) = k
	*B(p.Add(a, v(u(c))+1244)) = b(k)
	*I(p.Add(a, v(u(c))+1248)) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1300, 8))) = 0
	*I(p.Add(a, v(u(c))+1228)) = k
	*I(p.Add(a, v(u(c))+1284)) = 4
	*I(p.Add(a, v(u(c))+1260)) = k
	*J(p.Add(a, v(u(c))+1236)) = 141733920768
	K = *I(p.Add(a, v(u(l0))+16))
	s = *I(p.Add(a, u(l0)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 20, 4)))
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 49, 1))))
	if aq&128 == k {
		goto e
	}
	Fn54359(m, s, 0, K, 4, c+1152, 505635, 5542, c+16, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
b:
	*I(p.Add(a, v(u(c))+1280)) = 3
	at = 0
	*I(p.Add(a, v(u(c))+1288)) = at
	au = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	av = *I(p.Add(a, v(u(c))+1160))
	switch (au+-1)&av + -99 {
	case 0, 2:
		goto c
	default:
	}
	aw = *I(p.Add(a, v(u(c))+1200))
	ax = *I(p.Add(a, u(l0)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 36, 4)))
	if aw != i(u(ay)>>13)&1023 {
		goto c
	}
	o = 0
	N = 16
	Y = 0
	az = Fn54390(m, c+12, o, c+1152, N, o, Y, Y, o, c+N, o, o)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
c:
	aB = *I(p.Add(a, v(u(c))+1292))
	Fn9058(m, aB)
	a = m.M
	O = 0
	*I(p.Add(a, v(u(c))+1292)) = O
	P = *I(p.Add(a, v(u(c))+1228))
	if P == O {
		goto f
	}
	Fn54401(m, P, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+1228)) = 0
f:
	l = 0
	*I(p.Add(a, v(u(c))+1248)) = l
	*I(p.Add(a, v(u(c))+1168)) = l
	*I(p.Add(a, v(u(c))+1160)) = l
	*B(p.Add(a, v(u(c))+1244)) = b(l)
	*I(p.Add(a, v(u(c))+1288)) = l
	*I(p.Add(a, v(u(c))+1280)) = l
	*I(p.Add(a, v(u(c))+1240)) = 8
	Fn57561(m, c+16)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aH = Fn53157(m, c+16)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto d
	}
	m.G0 = c + 1312
	return 10
a:
	aE = i(m.ExcTag)
	aJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aF = Fn53157(m, c+16)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto d
	}
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(aJ)
		m.ExcPending = 1
	}
d:
	return 0
e:
	L = 0
	Fn54348(m, s, L, K, 4, 65569, c+1152, L, 505635, 5542, c+16)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn54771(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, c, z, l, e, h, A, C, n, D, E, F, G, o, H, K i
	var L, N, f, q, O, P, Q, R, S, T, V, W, r, X, Y, Z i
	var aa, ab, s, ac, t, ad, ae, af, ag, ah, ai, g, aj, w, ak, al i
	var am, an, ao, ap, aq, x, ar, as i
	var d, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE j
	_, _ = T, ap
	y = m.G0
	c = y - 752
	m.G0 = c
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	e = *I(p.Add(a, u(l0)))
	h = Fn57816(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	n = -3
	if u(C+n) <= u(n) {
		goto e
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 320, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 44, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 716, 4))) = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 740, 4))) = e
	at = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, v(u(c))+720)) = at
	F = *I(p.Add(a, v(u(e))+20))
	*I(p.Add(a, v(u(c))+712)) = F
	*B(p.Add(a, v(u(c))+711)) = b(d)
	au = j(v(d) >> 8)
	*B(p.Add(a, v(u(c))+710)) = b(au)
	av = j(v(d) >> 16)
	*B(p.Add(a, v(u(c))+709)) = b(av)
	aw = j(v(d) >> 24)
	*B(p.Add(a, v(u(c))+708)) = b(aw)
	ax = j(v(d) >> 32)
	*B(p.Add(a, v(u(c))+707)) = b(ax)
	ay = j(v(d) >> 40)
	*B(p.Add(a, v(u(c))+706)) = b(ay)
	az = j(v(d) >> 48)
	*B(p.Add(a, v(u(c))+705)) = b(az)
	aA = j(v(d) >> 56)
	*B(p.Add(a, v(u(c))+704)) = b(aA)
	Fn57826(m, h, 457196, c+704)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(e))+320))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 36, 1))))
	if H&8 == 0 {
		goto c
	}
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 288, 8)))
	if v(d) <= v(aB) {
		goto c
	}
	*I(p.Add(a, v(u(c))+700)) = 3129
	*I(p.Add(a, v(u(c))+696)) = 505868
	K = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 44, 4)))
	aC = *J(p.Add(a, v(u(c))+696))
	*J(p.Add(a, v(u(c))+16)) = aC
	Fn52839(m, K+176, c+16)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, v(u(e))+320))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 44, 4)))
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 296, 8)))
	if v(d) < v(aD) {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 308, 4)))
	if q == 0 {
		goto d
	}
	*I(p.Add(a, v(u(f))+308)) = q + -1
d:
	O = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(176), 4))), u(O))
	P = base.AtomicLoad32_8u(m, f, i(204))
	if P != 1 {
		goto f
	}
	Q = 0
	base.AtomicStore32_8(m, f, i(204), Q)
	R = *I(p.Add(a, v(u(f))+180))
	Fn57688(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = 0
	V = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[50])) = V + 1
f:
	W = *I(p.Add(a, v(u(l1))+8))
	r = -3
	if u(W+r) <= u(r) {
		goto g
	}
c:
	X = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 1))) = b(X)
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 216, 4))) = 976855
	Y = 0
	Z = *I(p.Add(a, base.MemoryEA(m, 0, 18408172, 4)))
	*I(p.Add(a, v(u(c))+736)) = Z
	Fn54699(m, c+712, c+32, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn57829(m, h, 1, 467929, c+32)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	s = Fn54700(m, c+712, h, 1025698)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	t = Fn54701(m, l, s)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn57887(m, s)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if t != 10 {
		x = t
		goto h
	}
	*I(p.Add(a, v(u(c))+28)) = 3172
	*I(p.Add(a, v(u(c))+24)) = 505868
	af = *I(p.Add(a, v(u(e))+320))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 44, 4)))
	aE = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+8)) = aE
	Fn52839(m, ag+176, c+8)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *I(p.Add(a, v(u(e))+320))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 44, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 304, 4)))
	w = 1
	*I(p.Add(a, v(u(g))+304)) = aj + w
	ak = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(176), 4))), u(ak))
	al = base.AtomicLoad32_8u(m, g, i(204))
	if al != w {
		goto b
	}
	am = 0
	base.AtomicStore32_8(m, g, i(204), am)
	an = *I(p.Add(a, v(u(g))+180))
	Fn57688(m, an)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = 0
	aq = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[50])) = aq + 1
b:
	x = 10
h:
	m.G0 = c + 752
	return x
a:
	return 0
g:
	Fn58989(m, 754388, 505868, 3143)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn58989(m, 754388, 505868, 3115)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn55233(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, E, b, f, F, n, s, g, o, h, c, t, G, w, H, K i
	var L, N, O, P, x, Q, q, y, R, S, T, e, V, z, A, W i
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, d, aj, ak, al i
	var am, an, ao, ap, aq, k, r, ar, B, C, as, at, au, av, aw, ax i
	var ay, D, az, aA, aB i
	var aC, aD, aE, aF, aG j
	_, _, _, _, _ = Z, ad, ah, ak, an
	l = 0
	E = m.G0
	b = E - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = l1
	*I(p.Add(a, v(u(b))+16)) = l
	*J(p.Add(a, v(u(b))+8)) = 0
	f = Fn9055(m, 24)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if f == 0 {
		goto g
	}
	n = l
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(f+n)), 0, 4))) = 10
	s = n + 4
	if s != 24 {
		n = s
		goto h
	}
	g = 0
	o = l
i:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if 4 < u(g) {
		goto j
	}
	c = f + g<<2
	t = Fn9012(m, 4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		d = c
		goto b
	}
	w = Fn8057(m, t)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = w
	e = Fn9012(m, 24)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4))) = c
	*I(p.Add(a, v(u(e))+16)) = h + g<<4 + 12
	z = g + 1
	*I(p.Add(a, v(u(e))+12)) = z
	*I(p.Add(a, v(u(e))+4)) = l0
	*I(p.Add(a, u(e))) = w
	*I(p.Add(a, v(u(e))+8)) = b + 20
	*I(p.Add(a, v(u(b))+24)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = e
	A = Fn9533(m, b+4, 0, 23368, e)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto e
	}
	if A == 0 {
		goto l
	}
	Fn8001(m, A, 476932)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto e
	}
m:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	D = Fn9036(m, 4)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = 9706628
	Fn9040(m, D, 9706744, 3542)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto m
d:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	aq = *I(p.Add(a, v(u(b))+8))
	k = aq
	r = 0
n:
	if k == ap {
		goto o
	}
	Fn8049(m, k)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(f+r<<2)), 0, 4)))
	if B == 10 {
		goto p
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	at = *I(p.Add(a, u(C)))
	Fn55203(m, as, B, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
p:
	k = k + 4
	r = r + 1
	goto n
q:
	an = Fn8048(m, b+4)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	g = z
	o = c
	goto i
b:
	aj = i(m.ExcTag)
	aG = j(m.ExcVals[0])
	m.ExcPending = 0
	if aj == 0 {
		goto r
	}
	m.ExcPending = 1
	goto a
j:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 100, 4)))
	if L != N {
		goto s
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	q = O
t:
	if q == 10 {
		goto d
	}
	y = *I(p.Add(a, v(u(b))+20))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	S = *I(p.Add(a, u(y)))
	Fn55203(m, R, q, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		d = o
		goto b
	}
	goto d
k:
	K = i(m.ExcTag)
	aC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, t, 4)
	a = m.M
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(aC)
		m.ExcPending = 1
	}
	d = c
	goto b
s:
	P = *I(p.Add(a, v(u(b))+20))
	x = Fn55209(m, h, P, h+92)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		d = o
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4))) = x
	q = x
	goto t
l:
	*I(p.Add(a, v(u(b))+28)) = 0
	ad = Fn55235(m, b+28)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		d = c
		goto b
	}
	Fn55227(m, b+8, b+4)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto u
	}
	goto q
c:
	ab = i(m.ExcTag)
	aE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn53170(m, b+24, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		d = c
		goto b
	}
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(aE)
		m.ExcPending = 1
	}
	d = c
	goto b
e:
	Y = i(m.ExcTag)
	aD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Z = Fn55235(m, b+28)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(aD)
		m.ExcPending = 1
	}
	goto c
u:
	ag = i(m.ExcTag)
	aF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ah = Fn8048(m, b+4)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		d = c
		goto b
	}
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(aF)
		m.ExcPending = 1
	}
	d = c
	goto b
r:
	m.G0 = b
	ak = Fn9042(m, i(aG))
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 121
	Fn9043(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto d
o:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 8, 4)))
	ax = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, aw, i(0), 4)))))
	Fn9058(m, f)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = b + 8
	Fn55215(m, b+28)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.G0 = b + 32
	return ax
f:
	return 0
}
func Fn55555(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, d, r, g, Q, s, R, T, V, W, X, Y, Z, aa, ab, ac i
	var ad, t, ae, w, x, af, y, ag, ah, z, A, ai, c, C, aj, ak i
	var D, al, E, am, an, ao, ap, F, aq, G, ar, as, at, H, au, n i
	var e, av, J, aw, h, o, q, K, L, ax, ay, az, aA, f, N, aB i
	var O, aC, aD, aE, l i
	var aF j
	_, _, _, _, _ = R, W, Z, ab, ay
	P = m.G0
	d = P - 224
	m.G0 = d
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6756, 4)))
	if l1 == 0 {
		l = r
		goto d
	}
	if r == 0 {
		goto m
	}
	g = Fn52838(m, d+64, 3, 13458)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 11150376
	s = g + 4
	R = Fn9639(m, s, 1545787, 34)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto e
	}
	V = *I(p.Add(a, v(u(l0))+v(k[51])))
	W = Fn8117(m, s, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto e
	}
	ab = Fn59015(m, g)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
m:
	ad = m.G1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(ad+384)), 0, 4)))
	if t == 0 {
		goto f
	}
	ae = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, t, i(6288), 4)))))
	if ae == 0 {
		goto f
	}
	w = 1317
	x = 0
	Fn52178(m, w, x, x)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	l = w
d:
	m.G0 = d + 224
	return l
a:
	return 0
e:
	Y = i(m.ExcTag)
	aF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Z = Fn59015(m, g)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(aF)
		m.ExcPending = 1
	}
	goto a
f:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6772, 4)))
	if y == 0 {
		goto n
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if ag != 1 {
		goto g
	}
n:
	ah = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18409552), 4)))))
	if ah != 2 {
		goto g
	}
	z = 3633
	A = 0
	Fn52178(m, z, A, A)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	l = z
	goto d
g:
	c = *I(p.Add(a, v(u(l0))+v(k[51])))
	if 1152 < c {
		goto o
	}
	if 1023 < c {
		goto p
	}
	if c == 0 {
		goto b
	}
	if c == 1004 {
		goto h
	}
	if c != 1016 {
		goto c
	}
h:
	as = *I(p.Add(a, v(u(l0))+v(k[52])))
	at = i(*S(p.Add(a, v(u(l0))+v(k[53]))))
	if at < 0 {
		goto q
	}
	H = l0 + 6760
r:
	au = m.G4
	n = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	e = d + 64
	av = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(av)
	J = n + -120
	if 89 < u(J) {
		goto s
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(J<<2)), 11141184, 4)))
	h = e
	o = aw
	q = 127
t:
	if q == 0 {
		goto u
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(K)
	L = 1
	if K != 0 {
		h = h + L
		o = o + L
		q = q + -1
		goto t
	}
i:
	az = i(*B(p.Add(a, u(e))))
	if az == 0 {
		goto v
	}
	aA = Fn9471(m, e, 276951)
	a = m.M
	if aA != 0 {
		goto j
	}
v:
	f = 0
w:
	N = e + f
	if 127 == f {
		goto x
	}
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[54]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))) = b(aB)
	O = f + 1
	if O != 14 {
		f = O
		goto w
	}
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = e
	*I(p.Add(a, v(u(d))+20)) = n
	*I(p.Add(a, v(u(d))+16)) = H
	Fn52178(m, c, 0, d+16)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
b:
	aE = *I(p.Add(a, v(u(l0))+v(k[51])))
	l = aE
	goto d
k:
	G = 0
	Fn52178(m, c, G, G)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
y:
	ao = *I(p.Add(a, v(u(l0))+v(k[52])))
	ap = i(*S(p.Add(a, v(u(l0))+v(k[53]))))
	if ap < 0 {
		goto z
	}
	F = l0 + 6760
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4))) = F
	Fn52178(m, 1086, 0, d+32)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 315268
	Fn52178(m, 1815, 0, d)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
B:
	if c == 1086 {
		goto y
	}
	goto c
o:
	if 1316 < c {
		goto C
	}
	C = c + -1153
	if 8 < u(C) {
		goto c
	}
	if i(1)<<(uint(C)%32)&505 == 0 {
		goto c
	}
	goto k
p:
	switch c + -1024 {
	case 0, 2:
		goto h
	case 1:
		goto c
	default:
		goto B
	}
C:
	if 3632 < c {
		goto D
	}
	if c == 1317 {
		goto l
	}
	if c != 1525 {
		goto c
	}
	aj = *I(p.Add(a, v(u(l0))+v(k[52])))
	ak = i(*S(p.Add(a, v(u(l0))+v(k[53]))))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4))) = 332178
	if ak < 0 {
		goto E
	}
	D = l0 + 6760
F:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4))) = D
	Fn52178(m, 1525, 0, d+48)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
l:
	E = 0
	Fn52178(m, c, E, E)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
D:
	if c == 13417 {
		goto k
	}
	if c == 3862 {
		goto b
	}
	if c != 3633 {
		goto c
	}
	goto l
E:
	D = aj
	goto F
z:
	F = ao
	goto A
q:
	H = as
	goto r
s:
	ay = Fn9475(m, n, e, 128)
	a = m.M
	goto i
u:
	ax = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(ax)
	goto i
x:
	aC = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))) = b(aC)
	goto j
}
func Fn56611(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, O, c, t, w, P, Q, x, R, y, z, S, T, V, W, d i
	var q, g, A, C, X, Y, Z, D, E, aa, ab, ac, r, n, ad, ae i
	var af, ag, F, ah, ai, aj, ak, al, am, o, G, an, ao, ap, aq, ar i
	var as, K, L, at, k, au, av, aw, ax, ay, s, az, aA i
	var l, N, e, aB j
	_, _, _, _, _, _ = P, S, X, aa, ax, az
	f = 0
	O = m.G0
	c = O - 1360
	m.G0 = c
	t = c + 232
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c+240)), 0, 4))) = f
	w = c + 244
	*I(p.Add(a, u(t))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 224, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 764, 4))) = f
	*J(p.Add(a, v(u(c))+756)) = l
	*I(p.Add(a, v(u(c))+228)) = w
	P = 236
	Q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(236), 4)))))
	x = 1
	R = Q + x
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(236), 4))), u(R))
	y = c + 776
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c+784)), 0, 4))) = f
	z = c + 788
	*I(p.Add(a, u(y))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 768, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1308, 4))) = f
	*J(p.Add(a, v(u(c))+1300)) = l
	*I(p.Add(a, v(u(c))+772)) = z
	S = 780
	T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(780), 4)))))
	V = T + x
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(780), 4))), u(V))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1316, 4))) = f
	*B(p.Add(a, v(u(c))+1314)) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1328, 4))) = f
	base.MemoryFill(m, c+64, i(0), i(63))
	N = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 8))) = N
	*J(p.Add(a, v(u(c))+128)) = N
	W = 1
	*B(p.Add(a, v(u(c))+144)) = b(W)
	base.MemoryFill(m, c+160, i(0), i(56))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
	d = c + 224
	q = 1
	g = 0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = e
	A = c + 776
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(q)
	*I(p.Add(a, v(u(d))+1084)) = g
	*J(p.Add(a, v(u(d))+1076)) = e
	C = c + 788
	*I(p.Add(a, v(u(d))+548)) = C
	*I(p.Add(a, base.MemoryEA(m, v(u(c+784)), 0, 4))) = g
	*I(p.Add(a, u(A))) = C
	X = 556
	Y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	Z = Y + q
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(Z))
	*J(p.Add(a, u(d))) = e
	D = c + 232
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = e
	*I(p.Add(a, v(u(d))+540)) = g
	*J(p.Add(a, v(u(d))+532)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+240)), 0, 4))) = g
	E = c + 244
	*I(p.Add(a, v(u(d))+4)) = E
	*I(p.Add(a, u(D))) = E
	aa = 12
	ab = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	ac = ab + q
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(ac))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = e
	*H(p.Add(a, v(u(d))+1088)) = h(g)
	*B(p.Add(a, v(u(d))+1090)) = b(g)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	r = 1
	*B(p.Add(a, v(u(c))+1312)) = b(r)
	*I(p.Add(a, v(u(c))+196)) = r
	n = 0
	*I(p.Add(a, v(u(c))+204)) = n
	*B(p.Add(a, v(u(c))+156)) = b(n)
	*J(p.Add(a, v(u(c))+148)) = 4294967296
	*I(p.Add(a, v(u(c))+160)) = n
	*J(p.Add(a, v(u(c))+212)) = 0
	*I(p.Add(a, v(u(c))+140)) = n
	*I(p.Add(a, v(u(c))+172)) = n
	ad = *I(p.Add(a, base.MemoryEA(m, 0, 18410876, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 24, 4)))
	af = Fn54363(m, ae, r, c+64, 513745, 2262, c+224)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	F = 0
	*I(p.Add(a, v(u(c))+200)) = F
	*B(p.Add(a, v(u(c))+156)) = b(F)
	*I(p.Add(a, v(u(c))+192)) = 3
	if af != 0 {
		goto e
	}
	Fn58989(m, 419286, 513745, 2264)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	az = Fn53157(m, c+224)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto c
	}
	m.G0 = c + 1360
	return s
d:
	s = ap + 1
	goto b
a:
	aw = i(m.ExcTag)
	aB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ax = Fn53157(m, c+224)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto c
	}
	{
		m.ExcTag = u(aw)
		m.ExcVals[0] = v(aB)
		m.ExcPending = 1
	}
c:
	return 0
e:
	ai = *I(p.Add(a, v(u(c))+80))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 184, 4)))
	ak = i(*H(p.Add(a, base.MemoryEA(m, v(u(aj)), 54, 2))))
	if ak != 0 {
		goto f
	}
	Fn57561(m, c+224)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *I(p.Add(a, v(u(c))+204))
	Fn9058(m, am)
	a = m.M
	o = 0
	*I(p.Add(a, v(u(c))+204)) = o
	G = *I(p.Add(a, v(u(c))+140))
	if G == o {
		s = o
		goto b
	}
	Fn54401(m, G, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	s = o
	goto b
f:
	ao = *I(p.Add(a, v(u(c))+72))
	ap = Fn56620(m, 1, ao, c, c+32, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn57561(m, c+224)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *I(p.Add(a, v(u(c))+204))
	Fn9058(m, as)
	a = m.M
	K = 0
	*I(p.Add(a, v(u(c))+204)) = K
	L = *I(p.Add(a, v(u(c))+140))
	if L == K {
		goto g
	}
	Fn54401(m, L, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+140)) = 0
g:
	k = 0
	*I(p.Add(a, v(u(c))+160)) = k
	*I(p.Add(a, v(u(c))+80)) = k
	*I(p.Add(a, v(u(c))+72)) = k
	*B(p.Add(a, v(u(c))+156)) = b(k)
	*I(p.Add(a, v(u(c))+200)) = k
	*I(p.Add(a, v(u(c))+192)) = k
	*I(p.Add(a, v(u(c))+152)) = 8
	au = *I(p.Add(a, u(l0)))
	Fn54537(m, l1, c, c+32, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn56819(m *base.Module, l0 int32) int32 {
	a := m.M
	var ag, e, ah, o, ai, aj, ak, al, am, C, an, ao, ap, aq, D, s i
	var E, ar, F, as, at, G, au, c, t, av, K, L, aw, N, O, d i
	var P, f, g, ax, w, Q, R, S, T, k, ay, az, x, l, aA, U i
	var V, y, z, n, aB, aC, W, aD, aE, aF, aG, aH, aI, aJ, q, X i
	var Y, Z, aK, r, aL, aM, aa, ab, aN, aO, ac, ad, ae, aP, aQ, aR i
	var af, A, aS, aT, aU, aV, aW, aX i
	var aY j
	_ = ao
	ag = m.G0
	e = ag - 16
	m.G0 = e
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1164, 4)))
	o = e + 8
	ai = *I(p.Add(a, u(l0)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 4, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 20, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 48, 4)))
	C = i(u(am)>>1) & 15
	if C != 0 {
		goto d
	}
	aY = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = aY
e:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	G = at&131071 + -38
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1176, 4))) = G
	au = *I(p.Add(a, v(u(l0))+1148))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 184, 4)))
	*I(p.Add(a, v(u(l0))+1172)) = c + 38
	t = Fn66518(m, l0+1160, 4)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if 2 <= u(t) {
		goto f
	}
	K = *I(p.Add(a, v(u(l0))+1176))
	if t == 1 {
		goto g
	}
	if K != 0 {
		goto h
	}
g:
	L = G - K
	aw = *I(p.Add(a, v(u(l0))+1164))
	N = ah - aw
	O = *I(p.Add(a, v(u(l0))+1152))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1220, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1224, 4)))
	if u(P) <= u(d) {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = L
	*I(p.Add(a, v(u(d))+4)) = N
	*I(p.Add(a, u(d))) = O
	z = d + 12
b:
	*I(p.Add(a, v(u(l0))+1220)) = z
	n = l0 + 8
	Fn57541(m, c+12, -1, 4, n)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn57541(m, c+8, -1, 4, n)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	W = c + 26
	aD = *I(p.Add(a, u(l0)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 8, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 24, 4)))
	Fn57541(m, W, aF, 4, n)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *I(p.Add(a, u(l0)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 20, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 184, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 4, 4)))
	X = 24
	Y = 65280
	Z = 8
	Fn57541(m, c+30, q<<(uint(X)%32)|q&Y<<(uint(Z)%32)|(i(u(q)>>(uint(Z)%32))&Y|i(u(q)>>(uint(X)%32))), 4, n)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+1176))
	if r == 0 {
		goto c
	}
	if r == 0 {
		goto c
	}
	aL = *I(p.Add(a, u(l0)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 20, 4)))
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(aM)), 73, 1))))
	if aa != 0 {
		goto j
	}
	ab = 0
k:
	base.MemoryFill(m, c+ab-r, i(0), r)
c:
	aN = *I(p.Add(a, u(l0)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 20, 4)))
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(aO)), 73, 1))))
	ad = -26
	if ac != 0 {
		goto l
	}
	ae = ad
m:
	Fn57544(m, W, ae, n)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *I(p.Add(a, u(l0)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 20, 4)))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(aR)), 73, 1))))
	if af != 0 {
		goto n
	}
	A = 0
o:
	if A == 0 {
		goto p
	}
	aS = *I(p.Add(a, v(u(l0))+1148))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 64, 4)))
	base.MemoryCopy(m, aT, c, A)
p:
	m.G0 = e + 16
	return t
d:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	*I(p.Add(a, u(o))) = an&-131072 | i(512)<<(uint(C)%32)&130048
	ao = 0
	ap = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	aq = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	D = (ap | aq<<16) & 131071
	if D != 0 {
		goto q
	}
	s = 147456
r:
	*H(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 2))) = h(s)
	E = e + 14
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	F = 16
	as = i(u(ar<<(uint(F)%32)&16515072|s) >> (uint(F) % 32))
	*B(p.Add(a, u(E))) = b(as)
	goto e
q:
	s = D | 131072
	goto r
s:
	Fn9770(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn56820(m)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn58989(m, 1084869, 506617, 179)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn58989(m, 957566, 506617, 178)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
i:
	f = *I(p.Add(a, v(u(l0))+1216))
	g = d - f
	ax = base.I32_div_s(g, i(12))
	w = ax + 1
	if 357913942 <= u(w) {
		goto t
	}
	Q = P - f
	R = base.I32_div_s(Q, i(12))
	S = R << 1
	if u(w) < u(S) {
		goto u
	}
	T = w
v:
	if u(R) < 178956970 {
		goto w
	}
	k = 357913941
x:
	if k != 0 {
		goto y
	}
	x = 0
z:
	l = x + g
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4))) = L
	*I(p.Add(a, v(u(l))+4)) = N
	*I(p.Add(a, u(l))) = O
	aA = base.I32_div_s(g, i(-12))
	U = l + aA*12
	if g == 0 {
		goto A
	}
	base.MemoryCopy(m, U, f, g)
A:
	V = 12
	*I(p.Add(a, v(u(l0))+1224)) = x + k*V
	y = l + V
	*I(p.Add(a, v(u(l0))+1220)) = y
	*I(p.Add(a, v(u(l0))+1216)) = U
	if f == 0 {
		z = y
		goto b
	}
	Fn9018(m, f, Q)
	a = m.M
	z = y
	goto b
y:
	if 357913942 <= u(k) {
		goto s
	}
	ay = Fn9012(m, k*12)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	x = ay
	goto z
u:
	T = S
	goto v
w:
	k = T
	goto x
j:
	ab = i(512) << (uint(aa) % 32)
	goto k
l:
	ae = i(j(i(512)<<(uint(ac)%32)) + j(ad))
	goto m
n:
	A = i(512) << (uint(af) % 32)
	goto o
}
func Fn56893(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var ab, b, ac, c, s, ad, t, ae, af, w, x, ag, ah, y, d, z i
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, A, au, av, aw i
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, g, aI, aJ, aK, aL i
	var aM, C, aN, aO, D, aP, l i
	var aQ, o, q, E, h, f, F, n, G, H, K, L, N, O, P, r j
	var aR, Q, R, aS, aT, e, S, T, V, W, X, Y, Z, aa j
	_, _, _ = aB, aG, aI
	ab = m.G0
	b = ab - 128
	m.G0 = b
	if l0&2 != 0 {
		l = 10
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 4))) = 438
	*I(p.Add(a, v(u(b))+108)) = 505535
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 44, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 48, 4)))
	aQ = *J(p.Add(a, v(u(b))+108))
	*J(p.Add(a, v(u(b))+40)) = aQ
	s = Fn54415(m, b+116, b+40, l2)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	t = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 98392, 4)))
	Fn52871(m, b+48, ae+16, b+127)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	w = b + 16
	q = *J(p.Add(a, v(u(b))+56))
	E = 0
	h = 4294967295
	f = 32
	F = j(v(o) >> (uint(f) % 64))
	n = o&h*1048577 + F ^ 1653893711
	G = j(v(n) >> (uint(f) % 64))
	H = j(v(q) >> (uint(f) % 64))
	K = n & h
	L = q & h
	N = K * L
	O = j(v(N)>>(uint(f)%64)) + K*H
	P = O&h + G*L
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8))) = E*q + E*n + G*H + j(v(O)>>(uint(f)%64)) + j(v(P)>>(uint(f)%64))
	*J(p.Add(a, u(w))) = P<<(uint(f)%64) | N&h
	x = 10
	ag = *I(p.Add(a, v(u(t))+v(k[55])))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 40, 4)))
	r = *J(p.Add(a, v(u(b))+48))
	aR = *J(p.Add(a, v(u(b))+24))
	Q = n - r*aR
	if v(Q) < v(r) {
		goto f
	}
	R = r
g:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(ah+base.I32_wrap_i64(Q-R)<<2)), 0, 4)))
	if y == 0 {
		g = x
		goto e
	}
	d = y
h:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	if ai != base.I32_wrap_i64(o) {
		goto c
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	if aj != base.I32_wrap_i64(F) {
		goto c
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	if ak == 0 {
		goto c
	}
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 1))))
	if al&1 == 0 {
		goto c
	}
	am = Fn56891(m, c, 10243, l6, d)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if am != 0 {
		goto i
	}
c:
	if z != 0 {
		d = z
		goto h
	}
	g = x
e:
	aI = Fn56864(m, s+4)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *I(p.Add(a, k[56]))
	Fn56866(m, aK+64)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto j
	}
	if 2 <= u(g+-9) {
		l = g
		goto d
	}
	C = 10
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 184, 4)))
	e = *J(p.Add(a, base.MemoryEA(m, v(u(aN)), 56, 8)))
	S = 56
	T = 65280
	V = 40
	W = 16711680
	X = 24
	Y = 4278190080
	Z = 8
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8)))
	if v(aa) <= v(e<<(uint(S)%64)|e&T<<(uint(V)%64)|(e&W<<(uint(X)%64)|e&Y<<(uint(Z)%64))|(j(v(e)>>(uint(Z)%64))&Y|j(v(e)>>(uint(X)%64))&W|(j(v(e)>>(uint(V)%64))&T|j(v(e)>>(uint(S)%64))))) {
		l = C
		goto d
	}
	aO = *I(p.Add(a, v(u(l2))+64))
	if aO != 0 {
		goto k
	}
	D = 0
l:
	Fn57718(m, l2, D, aa, l5)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	l = C
d:
	m.G0 = b + 128
	return l
a:
	return 0
m:
	aG = 0
	aH = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[50])) = aH + 1
	g = A
	goto e
b:
	aA = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aB = Fn56864(m, s+4)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	Fn56866(m, aD+64)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto n
	}
	{
		m.ExcTag = u(aA)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
	goto a
f:
	R = 0
	goto g
i:
	*I(p.Add(a, v(u(b))+104)) = 462
	*I(p.Add(a, v(u(b))+100)) = 505535
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	aS = *J(p.Add(a, v(u(b))+100))
	*J(p.Add(a, v(u(b))+8)) = aS
	Fn52839(m, c, b+8)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4)))
	Fn56894(m, l6, ao, 0, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	as = Fn56895(m, b+48, l4, l3, l2, 0, 10243)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	A = Fn56954(m, as, d, l6)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	av = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), u(av))
	aw = base.AtomicLoad32_8u(m, c, i(28))
	if aw != 1 {
		g = A
		goto e
	}
	ax = 0
	base.AtomicStore32_8(m, c, i(28), ax)
	ay = *I(p.Add(a, v(u(c))+4))
	Fn57688(m, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	goto m
n:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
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
k:
	D = l2 + 64
	goto l
}
func Fn56989(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, aa, f, ab, x, ac, y, c, h, z, ad, A, ae, B, C, af i
	var D, ag, ah, E, F, l, ai, n, aj, G, ak, al, am, an, o, b i
	var ao, q, d, ap, H, r, aq, K, s, ar, as, at, au, L, N, t i
	var av, aw, ax, ay, g, w, az, O, aA, P, Q, aB, R, aC, aD, aE i
	var aF i
	var aG, aH, S, T, aI, W, X, aJ, Y, Z, aK j
	_, _, _, _ = as, aw, aB, aC
	e = l2
	aa = m.G0
	f = aa - 16
	m.G0 = f
	ab = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(64), 4)))))
	if 3 <= u(ab+-2) {
		goto e
	}
	x = l0 + l1&15<<2
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 356, 4)))
	*I(p.Add(a, v(u(x))+356)) = ac + 1
	if l1 != 4 {
		goto f
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 276, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = y
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(316), 4))), u(e))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 188, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if u(z) <= u(h) {
		goto g
	}
	ad = *I(p.Add(a, v(u(c))+4))
	E = h
	F = ad
h:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if l == 0 {
		goto i
	}
	base.MemoryCopy(m, F+l*E, f+12, l)
i:
	ai = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+8)) = ai + 1
	b = y
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = l0
	*I(p.Add(a, u(b))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = l1 | 16
	ao = m.G1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(ao+544)), 0, 4)))
	if q == 0 {
		goto k
	}
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 504, 8)))
	*J(p.Add(a, v(u(b))+32)) = aG
	aH = *J(p.Add(a, v(u(q))+456))
	T = aH
l:
	*J(p.Add(a, v(u(b))+40)) = T
	d = *I(p.Add(a, u(b)))
	ap = *I(p.Add(a, v(u(b))+48))
	if ap&240 != 32 {
		goto m
	}
	H = 0
	*I(p.Add(a, v(u(b))+8)) = H
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 180, 4)))
	*I(p.Add(a, v(u(b))+4)) = r
	if r == H {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = b
n:
	*I(p.Add(a, v(u(d))+180)) = b
	aq = *I(p.Add(a, v(u(d))+176))
	if aq != 0 {
		goto a
	}
	*I(p.Add(a, v(u(d))+176)) = b
a:
	as = 184
	at = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(184), 4)))))
	au = at + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(184), 4))), u(au))
	L = *I(p.Add(a, u(b)))
	aI = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 104, 8)))
	*J(p.Add(a, v(u(L))+104)) = aI + 1
	N = 0
	*I(p.Add(a, v(u(b))+28)) = N
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 348, 4)))
	*I(p.Add(a, v(u(b))+24)) = t
	if t == N {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 28, 4))) = b
o:
	*I(p.Add(a, v(u(l0))+348)) = b
	av = *I(p.Add(a, v(u(l0))+344))
	if av != 0 {
		goto p
	}
	*I(p.Add(a, v(u(l0))+344)) = b
p:
	aw = 352
	ax = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(352), 4)))))
	ay = ax + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(352), 4))), u(ay))
	if l1&256 == 0 {
		goto q
	}
	g = *I(p.Add(a, v(u(f))+12))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	az = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, w, i(116), 4)))))
	if az != 0 {
		goto r
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, w, i(116), 4))), u(g))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 120, 4))) = O & 240
	*I(p.Add(a, v(u(g))+48)) = O | 256
q:
	aA = 0
	P = *I(p.Add(a, base.MemoryEA(m, 0, 18427020, 4)))
	if P&524288 == aA {
		goto c
	}
	Q = 0
	aB = 18428920
	W = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, Q, i(18428920), 8)))))
	X = W + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, Q, i(18428920), 8))), v(X))
	aJ = *J(p.Add(a, base.MemoryEA(m, 0, 18428928, 8)))
	if W < aJ {
		goto c
	}
	*J(p.Add(a, k[57])) = X
c:
	if P&2097152 == 0 {
		goto d
	}
	R = 0
	aC = 18429112
	Y = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, R, i(18429112), 8)))))
	Z = Y + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, R, i(18429112), 8))), v(Z))
	aK = *J(p.Add(a, base.MemoryEA(m, 0, 18429120, 8)))
	if Y < aK {
		goto d
	}
	*J(p.Add(a, k[58])) = Z
d:
	aD = *I(p.Add(a, v(u(f))+12))
	m.G0 = f + 16
	return aD
r:
	Fn58989(m, 204357, 512797, 487)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn58989(m, 0, 337518, 1168)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 168, 4)))
	aj = *I(p.Add(a, v(u(e))+156))
	G = *I(p.Add(a, v(u(e))+152))
	if u((aj-G)>>2) <= u(n) {
		goto s
	}
	*I(p.Add(a, v(u(e))+168)) = n + 1
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(G+n<<2)), 0, 4)))
	o = ak
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = o
	b = o
	goto j
g:
	A = *I(p.Add(a, u(c)))
	ae = *I(p.Add(a, v(u(c))+4))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	C = z << 1
	af = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	D = m.T0[af].(func(*base.Module, i, i, i, i) i)(m, A, ae, B*h, B*C)
	a = m.M
	ag = m.ExcPending
	if ag == 0 {
		*I(p.Add(a, v(u(c))+12)) = C
		*I(p.Add(a, v(u(c))+4)) = D
		ah = *I(p.Add(a, v(u(c))+8))
		E = ah
		F = D
		goto h
	}
b:
	return 0
s:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 172, 4)))
	am = Fn56947(m, al, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	o = am
	goto t
k:
	S = 0
	*J(p.Add(a, v(u(b))+32)) = S
	T = S
	goto l
m:
	K = 0
	*I(p.Add(a, v(u(b))+4)) = K
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 176, 4)))
	*I(p.Add(a, v(u(b))+8)) = s
	if s == K {
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4))) = b
u:
	*I(p.Add(a, v(u(d))+176)) = b
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 180, 4)))
	if ar != 0 {
		goto a
	}
	*I(p.Add(a, v(u(d))+180)) = b
	goto a
}
func Fn56998(m *base.Module, l0 int32) {
	a := m.M
	var Q, e, b, R, s, t, S, T, W, f, d, n, c, w, x, y i
	var o, g, X, q, r, z, A, Y, C, D, E, Z, aa, F, ab, h i
	var l, ac, ad, ae, af, G, H, ag, K, ah, ai, aj, ak, al, am, an i
	var ao, L, N, ap, O, P, aq j
	_, _, _ = ac, ag, ah
	Q = m.G0
	e = Q - 16
	m.G0 = e
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	s = R & 15
	if s != 4 {
		goto b
	}
	t = *I(p.Add(a, u(l0)))
	S = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(316), 4)))))
	if t != S {
		goto e
	}
	T = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(316), 4))), u(T))
e:
	W = i(*B(p.Add(a, v(u(l0))+49)))
	if W&1 != 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 188, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if d == 0 {
		goto f
	}
	n = *I(p.Add(a, v(u(f))+4))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	w = d + -1
	x = c * w
	y = *I(p.Add(a, base.MemoryEA(m, v(u(n+x)), 0, 4)))
	if y != l0 {
		goto g
	}
	o = n + c*(d+-2)
	g = d + -1
h:
	if g == 0 {
		goto i
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if X == 0 {
		o = o + (0 - c)
		g = g + -1
		goto h
	}
i:
	*I(p.Add(a, v(u(f))+8)) = g
b:
	D = b + s<<2
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 356, 4)))
	if E == 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D+356)), 0, 4))) = E + -1
	Z = *I(p.Add(a, u(l0)))
	Fn56959(m, Z+176, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	F = *I(p.Add(a, u(l0)))
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 104, 8)))
	*J(p.Add(a, v(u(F))+104)) = ao + 1
	ab = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(352), 4)))))
	if ab == 0 {
		goto k
	}
	h = *I(p.Add(a, v(u(l0))+24))
	l = *I(p.Add(a, v(u(l0))+28))
	if l == 0 {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 4))) = h
m:
	if h == 0 {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 4))) = l
o:
	*J(p.Add(a, v(u(l0))+24)) = 0
	ac = 352
	ad = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(352), 4)))))
	ae = ad + -1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(352), 4))), u(ae))
	af = 0
	G = *I(p.Add(a, base.MemoryEA(m, 0, 18427020, 4)))
	if G&1048576 == af {
		goto c
	}
	H = 0
	ag = 18429016
	L = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, H, i(18429016), 8)))))
	N = L + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, H, i(18429016), 8))), v(N))
	ap = *J(p.Add(a, base.MemoryEA(m, 0, 18429024, 8)))
	if L < ap {
		goto c
	}
	*J(p.Add(a, k[59])) = N
c:
	if G&2097152 == 0 {
		goto d
	}
	K = 0
	ah = 18429112
	O = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, K, i(18429112), 8)))))
	P = O + -1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, K, i(18429112), 8))), v(P))
	aq = *J(p.Add(a, base.MemoryEA(m, 0, 18429128, 8)))
	if aq < O {
		goto d
	}
	*J(p.Add(a, k[60])) = P
d:
	m.G0 = e + 16
	return
p:
	Fn58989(m, 0, 512797, 3390)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn58989(m, 1084711, 337996, 398)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn58989(m, 568616, 512797, 3434)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn58989(m, 470030, 501720, 116)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn58989(m, 206144, 512797, 3374)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn58989(m, 470030, 501720, 116)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if y == 0 {
		goto r
	}
	q = n
	r = w
s:
	if r < 1 {
		goto p
	}
	z = r + -1
	if u(d) <= u(z) {
		goto q
	}
	A = q + (0 - c)
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(q+c*(d+-2))), 0, 4)))
	if Y != l0 {
		q = A
		r = z
		goto s
	}
	C = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = C
	if c == C {
		goto b
	}
	base.MemoryCopy(m, A+x, e+12, c)
	goto b
a:
	return
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 348, 4))) = h
	goto m
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 344, 4))) = l
	goto o
}
func Fn57083(m *base.Module, l0 int32) {
	var ax u
	a := m.M
	var ay, c, az, aA, aB, aC, aD, F, aE, aF, aG, x, G, aH, H, aI i
	var aJ, K, L, aK, aL, N, aM, O, aN, P, aO, y, aP, aQ, Q, R i
	var aR, aS, T, aT, W, aU, X, aV, aW, aX, Y, Z, aY, aZ, aa, a0 i
	var ab, a1, ac, a2, a3, a4, ad, ae, af, ag, ah, a5, n, a6, a7, ai i
	var a8, aj, a9, f, ba, bb, bc, bd, be, bf, o, d, bg, z, ak, q i
	var al, bh, am, h, an, bi, A, ao, bj, bk, bl, bm, bn, bo, bp, bq i
	var br, bs i
	var bt, l, ap, g, aq, r, s, bu, e, bv, bw, ar, C, as, bx, at j
	var au, by, bz, bA, bB, t, w, bC, D, bD, av, E, aw, bE, bF, bG j
	_, _, _ = aB, a6, bd
	ay = m.G0
	c = ay - 32
	m.G0 = c
	Fn57084(m, 318880)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 604
	*I(p.Add(a, v(u(c))+8)) = 513793
	bt = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = bt
	Fn52839(m, l0+80, c)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = 64
	l = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(64), 8)))))
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(72), 8))), v(l))
	ap = j(base.AtomicRmwCmpxchgU64(V(p.Add(a, base.AtomicEA(m, l0, i(64), 8))), base.Ui64(l), base.Ui64(l|j(-9223372036854775807-1))))
	if l == ap {
		r = l
		goto h
	}
	g = ap
i:
	ax++
	if ax&16383 == 0 {
		base.SpinRelax()
	}
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(72), 8))), v(g))
	aq = j(base.AtomicRmwCmpxchgU64(V(p.Add(a, base.AtomicEA(m, l0, i(64), 8))), base.Ui64(g), base.Ui64(g|j(-9223372036854775807-1))))
	if g != aq {
		g = aq
		goto i
	}
	r = g
h:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn57688(m, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if r == 0 {
		goto c
	}
	s = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(448), 8)))))
	bu = base.I64_div_u_s(r, j(496))
	e = r + bu<<4 + 12
	F = base.B2i32(v(s) < v(e))
	if v(e) <= v(s) {
		w = s
		n = F
		goto b
	}
	aE = 0
	aF = *I(p.Add(a, base.MemoryEA(m, 0, 14870652, 4)))
	if aF == aE {
		w = s
		n = F
		goto b
	}
	aG = m.G1
	x = aG + 528
	G = 0
j:
	aH = 0
	H = *I(p.Add(a, base.MemoryEA(m, 0, 14870656, 4)))
	if H == aH {
		goto d
	}
	aI = m.G1
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aI+536)), 0, 1))))
	if aJ != 0 {
		goto k
	}
	K = m.G1
	L = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(K+536)), 0, 1))) = b(L)
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(K+512)), 0, 1))))
	if aK&L == 0 {
		goto l
	}
	aL = m.G1
	P = aL + 508
m:
	aO = m.G1
	Fn53267(m)
	a = m.M
	bv = j(*U(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(aO+528)), 0, 8))) = bv
k:
	bw = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	ar = 0
	C = ar
	as = ar
	y = 14870720
n:
	bx = *J(p.Add(a, base.MemoryEA(m, v(u(y+base.I32_wrap_i64(j(v(bw)>>(uint(C)%64)))&255<<6)), 0, 8)))
	at = bx ^ as
	au = C + 8
	if au != 64 {
		C = au
		as = at
		y = y + 8
		goto n
	}
	aP = m.G1
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aP+536)), 0, 1))))
	if aQ != 0 {
		goto o
	}
	Q = m.G1
	R = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(Q+536)), 0, 1))) = b(R)
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q+512)), 0, 1))))
	if aR&R == 0 {
		goto p
	}
	aS = m.G1
	X = aS + 508
q:
	aV = m.G1
	Fn53267(m)
	a = m.M
	by = j(*U(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(aV+528)), 0, 8))) = by
o:
	*J(p.Add(a, u(x))) = at
	aW = m.G1
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(aW+536)), 0, 1))))
	if aX != 0 {
		goto r
	}
	Y = m.G1
	Z = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(Y+536)), 0, 1))) = b(Z)
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y+512)), 0, 1))))
	if aY&Z == 0 {
		goto s
	}
	aZ = m.G1
	ac = aZ + 508
t:
	a2 = m.G1
	Fn53267(m)
	a = m.M
	bz = j(*U(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(a2+528)), 0, 8))) = bz
r:
	a3 = 0
	a4 = *I(p.Add(a, base.MemoryEA(m, 0, 14887104, 4)))
	bA = *J(p.Add(a, u(x)))
	bB = base.I64_rem_u_s(bA, base.I64_extend_i32_u(H))
	ad = a4 * base.I32_wrap_i64(bB)
	if ad == a3 {
		goto d
	}
	ae = ad
u:
	af = ae + -1
	if af != 0 {
		ae = af
		goto u
	}
d:
	t = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(448), 8)))))
	ag = base.B2i32(v(t) < v(e))
	if v(e) <= v(t) {
		w = t
		n = ag
		goto b
	}
	ah = G + 1
	a5 = *I(p.Add(a, k[61]))
	if u(ah) < u(a5) {
		G = ah
		goto j
	}
	w = t
	n = ag
b:
	if n == 0 {
		D = w
		goto v
	}
	a6 = Fn54952(m, l0+384, 1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	bC = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(448), 8)))))
	D = bC
v:
	if v(e) <= v(D) {
		av = D
		goto w
	}
	ai = Fn9143(m)
	a = m.M
	if ai != 0 {
		goto x
	}
y:
	bD = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(448), 8)))))
	av = bD
w:
	if v(e) <= v(av) {
		goto c
	}
z:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = 20000
	aj = 16
	a9 = m.G0
	f = a9 - aj
	m.G0 = f
	E = *J(p.Add(a, base.MemoryEA(m, v(u(c+aj)), 0, 8)))
	if E < 1 {
		goto e
	}
	aw = base.I64_div_u_s(E, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = aw
	bE = aw*3294967296 + E
	*U(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = u(bE)
	ba = m.G1
A:
	bb = Fn9094(m, f, f)
	a = m.M
	if bb != -1 {
		goto e
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(ba+28)), 0, 4)))
	if bc == 27 {
		goto A
	}
e:
	m.G0 = f + 16
	bd = Fn54952(m, l0+384, 1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bF = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(448), 8)))))
	if v(bF) < v(e) {
		goto z
	}
c:
	bf = 0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 18416404, 4)))
	if o == bf {
		goto f
	}
	d = Fn9646(m, c+16, 318178)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	z = o + 100
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(o+96)), 4, 4)))
	if ak == 0 {
		goto g
	}
	q = ak
	al = z
B:
	bh = Fn15126(m, q+16, d)
	a = m.M
	am = base.I32_extend8_s(bh)
	if am < 0 {
		goto C
	}
	h = q
D:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(q+i(u(am)>>29)&4)), 0, 4)))
	if an != 0 {
		q = an
		al = h
		goto B
	}
	if h == z {
		goto g
	}
	bi = Fn15126(m, d, h+16)
	a = m.M
	if -1 < base.I32_extend8_s(bi) {
		A = h
		goto E
	}
g:
	A = z
E:
	if A == o+100 {
		goto F
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 28, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 4)))
	m.T0[bk].(func(*base.Module, i))(m, ao)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto G
	}
F:
	bq = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < bq {
		goto f
	}
	br = *I(p.Add(a, u(d)))
	bs = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, br, bs&2147483647)
	a = m.M
f:
	m.G0 = c + 32
	return
a:
	return
l:
	N = m.G1
	aM = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(N+512)), 0, 1))) = b(aM)
	O = N + 508
	aN = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = aN
	P = O
	goto m
p:
	T = m.G1
	aT = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(T+512)), 0, 1))) = b(aT)
	W = T + 508
	aU = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4))) = aU
	X = W
	goto q
s:
	aa = m.G1
	a0 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aa+512)), 0, 1))) = b(a0)
	ab = aa + 508
	a1 = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = a1
	ac = ab
	goto t
x:
	a8 = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(a8+28)), 0, 4))) = ai
	goto y
G:
	bm = i(m.ExcTag)
	bG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bn = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < bn {
		goto H
	}
	bo = *I(p.Add(a, u(d)))
	bp = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, bo, bp&2147483647)
	a = m.M
H:
	{
		m.ExcTag = u(bm)
		m.ExcVals[0] = v(bG)
		m.ExcPending = 1
	}
	goto a
C:
	h = al
	goto D
}
func Fn57362(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, b, g, l, n, o, d, C, D, e, f, h, q, E, F, G i
	var H, r, s, K, L, N, O, P, Q, R, T, t, w, V, W, X i
	var Y, Z, x, y, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al i
	var am, an, z i
	var ao, ap, c, aq, ar, as, at, k, A j
	_, _ = ae, aj
	B = m.G0
	b = B - 352
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g == l {
		goto e
	}
	n = (l - g) >> 4
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	d = *I(p.Add(a, u(l2)))
	C = base.I32_div_s(o-d, i(48))
	if n != C {
		goto f
	}
	if o == d {
		goto d
	}
	ao = j(*U(p.Add(a, base.MemoryEA(m, 0, 14870640, 4))))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8)))
	e = d
	f = D
	h = g + 8
	q = n
	c = ap
g:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if f == E {
		goto h
	}
	Fn57275(m, b+340, l0, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 340, 4)))
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 351, 1))))
	if H < 0 {
		goto i
	}
	r = b + 340
j:
	*I(p.Add(a, v(u(b))+8)) = r
	*J(p.Add(a, v(u(b))+176)) = c
	s = Fn57114(m, b+188, 1, 13882, b+8, b+176)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = 11150416
	aj = Fn59015(m, s)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = i(*S(p.Add(a, v(u(b))+351)))
	if -1 < al {
		goto c
	}
	am = *I(p.Add(a, v(u(b))+340))
	an = *I(p.Add(a, v(u(b))+348))
	Fn9018(m, am, an&2147483647)
	a = m.M
c:
	z = 0
l:
	m.G0 = b + 352
	return z
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = 11150416
	ae = Fn59015(m, w)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = i(*S(p.Add(a, v(u(b))+351)))
	if -1 < ag {
		goto c
	}
	ah = *I(p.Add(a, v(u(b))+340))
	ai = *I(p.Add(a, v(u(b))+348))
	Fn9018(m, ah, ai&2147483647)
	a = m.M
	goto c
n:
	Fn58989(m, 499363, 338546, 572)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn58989(m, 93291, 509183, 162)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn58989(m, 1468839, 509183, 133)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn58989(m, 1464539, 509183, 132)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	z = 1
	goto l
h:
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8)))
	if ar == c {
		goto o
	}
	Fn57275(m, b+340, l0, f)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 340, 4)))
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 351, 1))))
	if T < 0 {
		goto p
	}
	t = b + 340
q:
	*I(p.Add(a, v(u(b))+20)) = t
	as = *J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8)))
	*J(p.Add(a, v(u(b))+176)) = as
	*J(p.Add(a, v(u(b))+8)) = c
	w = Fn57363(m, b+24, 13881, b+20, b+176, b+8)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto r
	}
	goto m
a:
	return 0
i:
	r = G
	goto j
k:
	L = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 351, 1))))
	if -1 < N {
		goto s
	}
	O = *I(p.Add(a, v(u(b))+340))
	P = *I(p.Add(a, v(u(b))+348))
	Fn9018(m, O, P&2147483647)
	a = m.M
s:
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	goto a
o:
	k = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	if v(k) < 2048 {
		goto b
	}
	if v(k) < v(ao) {
		goto b
	}
	if 9223372036854767613 < v(c+-8192) {
		goto b
	}
	A = k + -2048
	if v(9223372036854775806-c) <= v(A) {
		goto b
	}
	x = f + 1
	if x == 0 {
		goto n
	}
	y = q + -1
	if y != 0 {
		e = e + 48
		f = x
		h = h + 16
		q = y
		c = A + c
		goto g
	}
	goto d
p:
	t = R
	goto q
r:
	W = i(m.ExcTag)
	at = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 351, 1))))
	if -1 < X {
		goto t
	}
	Y = *I(p.Add(a, v(u(b))+340))
	Z = *I(p.Add(a, v(u(b))+348))
	Fn9018(m, Y, Z&2147483647)
	a = m.M
t:
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(at)
		m.ExcPending = 1
	}
	goto a
}
func Fn57617(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var K, L, b, N, d, g, e, s, O, t, P, Q, R, c, S, w i
	var T, W, X, x, l, Y, y, z, n, o, Z, aa, ab, ac, ad, ae i
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, A, at i
	var au, C, D, q, f, av, r, aw, ax, ay, az, aA, aB, aC, aD, aE i
	var aF, aG, aH i
	var h, E, aI, F, aJ, aK, G j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = P, T, aa, ac, ae, ag, ai, ak, an, ap, aw, aA, aC, aE, aG
	K = 0
	L = m.G0
	b = L - 176
	m.G0 = b
	N = *I(p.Add(a, base.MemoryEA(m, 0, 18424776, 4)))
	*I(p.Add(a, k[62])) = N + l5
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 172, 4))) = K
	d = b + 16
	g = l3
	h = l4
	e = l5
i:
	s = 0
	O = *I(p.Add(a, base.MemoryEA(m, 0, 18424824, 4)))
	t = 1
	*I(p.Add(a, k[63])) = O + t
	P = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, s, i(18424832), 4))), base.Ui32(t)))
	Q = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427038, 1))))
	if Q&16 == s {
		goto d
	}
	R = 0
	E = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, R, i(18441304), 8))), base.Ui64(j(1))))
	aI = *J(p.Add(a, base.MemoryEA(m, 0, 18441312, 8)))
	if E < aI {
		goto d
	}
	*J(p.Add(a, k[64])) = E + 1
d:
	c = Fn57614(m, l0, l2, g, e, h, b+172, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	w = 0
	T = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, w, i(18424832), 4))), base.Ui32(i(1))))
	W = i(*B(p.Add(a, k[65])))
	if W&16 == w {
		goto e
	}
	X = 0
	F = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, X, i(18441304), 8))), base.Ui64(j(1))))
	aJ = *J(p.Add(a, base.MemoryEA(m, 0, 18441320, 8)))
	if aJ < F {
		goto e
	}
	*J(p.Add(a, k[66])) = F + -1
e:
	if l6 == 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4))) = c
j:
	x = 105
	l = *I(p.Add(a, v(u(b))+172))
	if l == x {
		n = x
		goto f
	}
	if l7 != 0 {
		goto k
	}
	if l != 10 {
		goto g
	}
k:
	if c != e {
		goto l
	}
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 5, 1))))
	if Y&2 != 0 {
		goto g
	}
	y = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 2))))
	z = 8
	if (y<<(uint(z)%32)|i(u(y)>>(uint(z)%32)))&65535 != 14 {
		n = 10
		goto f
	}
g:
	n = l
f:
	m.G0 = b + 176
	return n
m:
	f = Fn52838(m, b+12, 1, 12643)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 156, 4))) = 5169
	*I(p.Add(a, v(u(f))+152)) = 515009
	*I(p.Add(a, u(f))) = 11200404
	r = f + 4
	aw = Fn9639(m, r, 1515222, 39)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto c
	}
	ay = m.G4
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	aA = Fn8117(m, r, az)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto c
	}
	aC = Fn9639(m, r, 1409169, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto c
	}
	aG = Fn59017(m, f)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
l:
	o = Fn52838(m, b+12, 1, 12642)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 11150416
	aa = Fn9639(m, d, 1528499, 14)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	ac = Fn8123(m, d, e)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	ae = Fn9639(m, d, 1511965, 17)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	ag = Fn8127(m, d, h)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	ai = Fn9639(m, d, 1528421, 28)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	ak = Fn8121(m, d, c)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	ap = Fn59015(m, o)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if l7 == 0 {
		goto n
	}
	ar = Fn57589(m, l1, 492509, 1, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		goto h
	}
o:
	goto m
b:
	am = i(m.ExcTag)
	aK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	an = Fn59015(m, o)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	{
		m.ExcTag = u(am)
		m.ExcVals[0] = v(aK)
		m.ExcPending = 1
	}
	goto a
h:
	C = 0
	D = base.B2i32(C < c) & base.B2i32(u(c) < u(e))
	if D != 0 {
		goto p
	}
	q = C
q:
	if D != 0 {
		goto r
	}
	G = 0
s:
	g = g + q
	h = G + h
	e = e - q
	goto i
n:
	A = 0
	at = Fn57589(m, l1, 492509, A, A)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto o
	}
	goto h
p:
	q = c
	goto q
r:
	G = base.I64_extend_i32_u(c)
	goto s
c:
	m.ExcPending = 0
	m.G0 = b
	aE = Fn59017(m, f)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn58560(m *base.Module) {
	a := m.M
	var l, c, n, o, q, r, d, h, s, t, w, x, y, z, A, C i
	var D, E, F, G, H, K, L, N, e, O, P, Q, R, S, T, V i
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, f, aj, ak i
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA i
	var aB, aC, g, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN i
	var aO, aP j
	_, _, _, _, _, _, _, _, _, _, _ = y, H, L, T, af, ah, ao, az, aB, aI, aN
	l = m.G0
	c = l - 32
	m.G0 = c
	n = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if n != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = 2509
	*I(p.Add(a, v(u(c))+20)) = 504676
	aO = *J(p.Add(a, v(u(c))+20))
	*J(p.Add(a, u(c))) = aO
	o = *I(p.Add(a, k[68]))
	Fn52839(m, o+2688, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 0
	d = *I(p.Add(a, k[68]))
	h = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2744, 1))) = b(h)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(2688), 4))), u(r))
	s = base.AtomicLoad32_8u(m, d, i(2716))
	if s != h {
		goto b
	}
	t = 0
	base.AtomicStore32_8(m, d, i(2716), t)
	w = *I(p.Add(a, v(u(d))+2692))
	Fn57688(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 0
	z = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[50])) = z + 1
b:
	A = 0
	C = *I(p.Add(a, base.MemoryEA(m, 0, 18515020, 4)))
	Fn54945(m, c+8, C, A, 24201)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 0
	F = *I(p.Add(a, k[67]))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, k[67])) = G
	*I(p.Add(a, v(u(c))+8)) = E
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = F
	H = Fn8033(m, c+28)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn54681(m, 18514492, c+12)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(c))+16))
	if e == 0 {
		goto c
	}
	O = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(i(-1))))
	if O != 0 {
		goto c
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	m.T0[Q].(func(*base.Module, i))(m, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn7929(m, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
c:
	T = Fn8033(m, c+8)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn59063(m, 18514488)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = i(*B(p.Add(a, k[69])))
	if X != 1 {
		goto f
	}
	Y = *I(p.Add(a, base.MemoryEA(m, 0, 18516460, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 92, 4))) = 4
g:
	m.G0 = c + 32
	return
a:
	return
f:
	Z = 0
	aa = *I(p.Add(a, base.MemoryEA(m, 0, 18515032, 4)))
	Fn54945(m, c+8, aa, Z, 24202)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = 0
	ad = *I(p.Add(a, k[70]))
	ae = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, k[70])) = ae
	*I(p.Add(a, v(u(c))+8)) = ac
	*I(p.Add(a, v(u(c))+28)) = ad
	af = Fn8033(m, c+28)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = Fn54681(m, 18514528, c+12)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(c))+16))
	if f == 0 {
		goto d
	}
	aj = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(i(-1))))
	if aj != 0 {
		goto d
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 8, 4)))
	m.T0[al].(func(*base.Module, i))(m, f)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn7929(m, f)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
d:
	ao = Fn8033(m, c+8)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn59063(m, 18514524)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *I(p.Add(a, k[71]))
	if ar != 0 {
		goto h
	}
	Fn56612(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
h:
	at = 0
	au = *I(p.Add(a, k[72]))
	Fn54945(m, c+8, au, at, 24203)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = 0
	ax = *I(p.Add(a, k[73]))
	ay = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, k[73])) = ay
	*I(p.Add(a, v(u(c))+8)) = aw
	*I(p.Add(a, v(u(c))+28)) = ax
	az = Fn8033(m, c+28)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = Fn54681(m, 18514504, c+12)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(c))+16))
	if g == 0 {
		goto e
	}
	aD = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(i(-1))))
	if aD != 0 {
		goto e
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 8, 4)))
	m.T0[aF].(func(*base.Module, i))(m, g)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn7929(m, g)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
e:
	aI = Fn8033(m, c+8)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn56451(m)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn59063(m, 18514500)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn54678(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = 0
	aP = *J(p.Add(a, k[74]))
	*J(p.Add(a, k[74])) = aP | 4
	goto g
}
func Fn58681(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var ag, d, ah, ai, aj, e, f, ak, g, A, b, c, C, D, h, l i
	var al, am, an, ao, ap, aq, ar, as, at, E, n, F, au, G, H, K j
	var o, av, L, N, O, P, q, aw, Q, R, ax, ay, az, aA, aB, aC j
	var aD, aE, aF, S, T, r, aG, V, W, s, aH, t, aI, aJ, w, aK j
	var X, Y, Z, x, aL, aa, ab, ac, ad, y, aM, ae, af, z j
	_, _ = ag, ak
	if u(l1) < 15 {
		goto b
	}
	ag = 0
	al = *J(p.Add(a, base.MemoryEA(m, 0, 14874368, 8)))
	am = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	an = *J(p.Add(a, base.MemoryEA(m, 0, 14884872, 8)))
	ao = *J(p.Add(a, k[75]))
	ap = *J(p.Add(a, k[76]))
	aq = *J(p.Add(a, k[77]))
	ar = *J(p.Add(a, base.MemoryEA(m, 0, 14886312, 8)))
	as = *J(p.Add(a, k[78]))
	at = *J(p.Add(a, k[79]))
	E = 0
	n = E
	d = 14870720
	F = E
c:
	au = *J(p.Add(a, base.MemoryEA(m, v(u(d+base.I32_wrap_i64(j(v(al^am^an^ao^ap^aq^ar^as^at)>>(uint(n)%64)))&255<<6)), 0, 8)))
	G = au ^ F
	H = n + 8
	if H != 64 {
		n = H
		d = d + 8
		F = G
		goto c
	}
	ah = *I(p.Add(a, base.MemoryEA(m, 0, 18517172, 4)))
	ai = m.T0[ah].(func(*base.Module, i, i) i)(m, l0+8, l1+-8)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto d
	}
	K = 0
	o = 0
	e = 14870720
e:
	av = *J(p.Add(a, base.MemoryEA(m, v(u(e+base.I32_wrap_i64(j(v(G)>>(uint(o)%64)))&255<<6)), 0, 8)))
	L = av ^ K
	N = o + 8
	if N != 64 {
		K = L
		o = N
		e = e + 8
		goto e
	}
	O = 0
	P = O
	f = 14870720
	q = O
f:
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(f+base.I32_wrap_i64(j(v(L^base.I64_extend_i32_u(ai))>>(uint(q)%64)))&255<<6)), 0, 8)))
	Q = aw ^ P
	R = q + 8
	if R != 64 {
		P = Q
		f = f + 8
		q = R
		goto f
	}
	z = Q
a:
	return z
b:
	if 8 <= u(l1) {
		goto g
	}
	s = -6002749292947317447
	b = 0
h:
	if l1&7 == 0 {
		z = s
		goto a
	}
	if l1&4 != 0 {
		goto i
	}
	c = b
	t = 0
j:
	if l1&2 == 0 {
		D = c
		w = t
		goto k
	}
	C = l0 + c
	aI = j(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	aJ = j(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 1, 1))))
	D = c + 2
	w = aI<<8 | aJ<<16 | t
k:
	if l1&1 == 0 {
		X = w
		goto l
	}
	aK = j(*B(p.Add(a, base.MemoryEA(m, v(u(l0+D)), 0, 1))))
	X = w | aK
l:
	Y = 0
	Z = Y
	h = 14870720
	x = Y
m:
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(h+base.I32_wrap_i64(j(v(s)>>(uint(x)%64)))&255<<6)), 0, 8)))
	aa = aL ^ Z
	ab = x + 8
	if ab != 64 {
		Z = aa
		h = h + 8
		x = ab
		goto m
	}
	ac = 0
	ad = ac
	l = 14870720
	y = ac
n:
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(l+base.I32_wrap_i64(j(v(aa^X)>>(uint(y)%64)))&255<<6)), 0, 8)))
	ae = aM ^ ad
	af = y + 8
	if af != 64 {
		ad = ae
		l = l + 8
		y = af
		goto n
	}
	z = ae
	goto a
d:
	return 0
g:
	ak = 0
	ax = *J(p.Add(a, base.MemoryEA(m, 0, 14874368, 8)))
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	az = *J(p.Add(a, base.MemoryEA(m, 0, 14884872, 8)))
	aA = *J(p.Add(a, k[75]))
	aB = *J(p.Add(a, k[76]))
	aC = *J(p.Add(a, k[77]))
	aD = *J(p.Add(a, base.MemoryEA(m, 0, 14886312, 8)))
	aE = *J(p.Add(a, k[78]))
	aF = *J(p.Add(a, k[79]))
	S = 0
	T = S
	g = 14870720
	r = S
o:
	A = 8
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(g+base.I32_wrap_i64(j(v(ax^ay^az^aA^aB^aC^aD^aE^aF)>>(uint(r)%64)))&255<<6)), 0, 8)))
	V = aG ^ T
	W = r + 8
	if W != 64 {
		T = V
		g = g + A
		r = W
		goto o
	}
	s = V
	b = A
	goto h
i:
	aH = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0+b)), 0, 4))))
	c = b | 4
	t = aH << 24
	goto j
}
func Fn59101(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, C, c, D, g, E, l, b, F, G, t, K, L, N, O, P i
	var e, q, r, Q, w, R, S, T, V, W, d, X, Y, Z, aa, x i
	var ab, ac, s, ad, y, ae, af, z, ag, ah, ai, aj, ak, al, am, A i
	var an, ao, B, ap, aq, ar, as, at, au, av, aw, f i
	var n j
	_, _ = ah, an
	o = 0
	C = m.G0
	c = C - 192
	m.G0 = c
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if o < D {
		f = o
		goto b
	}
	if l1 == 0 {
		goto c
	}
	if l0 == 0 {
		goto c
	}
	if -2 < l1 {
		goto i
	}
c:
	*I(p.Add(a, u(l4))) = 1
	f = o
b:
	m.G0 = c + 192
	return f
i:
	if l1 != -1 {
		l = l1
		goto j
	}
	g = 0
k:
	E = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0+g)), 0, 2))))
	if E != 0 {
		g = g + 2
		goto k
	}
	l = g >> 1
j:
	b = Fn60392(m, 36)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if b == 0 {
		goto l
	}
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8))) = n
	*I(p.Add(a, u(b))) = 1919252592
	*J(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(b+25)), 0, 8))) = n
l:
	G = 0
	t = *I(p.Add(a, base.MemoryEA(m, 0, 18525556, 4)))
	if t == G {
		goto m
	}
	K = *I(p.Add(a, base.MemoryEA(m, 0, 18525560, 4)))
	L = m.T0[t].(func(*base.Module, i, i) i)(m, K, 4)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	e = L
n:
	q = l << 1
	r = q + 2
	if r != 0 {
		goto o
	}
	d = 11206224
d:
	if b == 0 {
		goto e
	}
	if e == 0 {
		goto e
	}
	if d != 0 {
		goto p
	}
e:
	*I(p.Add(a, u(l4))) = 7
	if b == 0 {
		goto q
	}
	X = Fn59100(m, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn60393(m, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
q:
	if e == 11206224 {
		goto f
	}
	aa = 0
	x = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if x == aa {
		goto r
	}
	ab = *I(p.Add(a, k[80]))
	m.T0[x].(func(*base.Module, i, i))(m, ab, e)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
f:
	s = 0
	if d == 11206224 {
		f = s
		goto b
	}
	ad = 0
	y = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if y == ad {
		goto s
	}
	ae = *I(p.Add(a, k[80]))
	m.T0[y].(func(*base.Module, i, i))(m, ae, d)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		f = s
		goto b
	}
a:
	return 0
m:
	O = Fn9055(m, 4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	e = O
	goto n
o:
	Q = 0
	w = *I(p.Add(a, k[81]))
	if w == Q {
		goto t
	}
	R = *I(p.Add(a, base.MemoryEA(m, 0, 18525560, 4)))
	S = m.T0[w].(func(*base.Module, i, i) i)(m, R, r)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	d = S
	goto d
t:
	V = Fn9055(m, r)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	d = V
	goto d
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = e
	z = 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), u(z))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l1
	*I(p.Add(a, v(u(b))+12)) = d
	if l < z {
		goto g
	}
	if q == 0 {
		goto g
	}
	base.MemoryCopy(m, d, l0, q)
g:
	ag = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(d+l<<1)), 0, 2))) = h(ag)
	base.MemoryFill(m, c+8, i(0), i(112))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 112
	*I(p.Add(a, v(u(c))+8)) = 878368812
	ah = Fn60591(m, c+8, d, base.I64_extend_i32_s(l1), l4)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if l3 == 0 {
		goto u
	}
	aj = Fn59199(m, c+8, l2, l3, l4)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	A = aj
v:
	*I(p.Add(a, v(u(b))+4)) = A
	an = Fn60589(m, c+8)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	B = 0
	ap = *I(p.Add(a, u(l4)))
	if B < ap {
		goto h
	}
	aq = *I(p.Add(a, v(u(b))+4))
	ar = Fn59202(m, aq, l4)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = ar
	at = *I(p.Add(a, u(l4)))
	if 1 <= at {
		goto h
	}
	f = b
	goto b
r:
	Fn9058(m, e)
	a = m.M
	goto f
s:
	Fn9058(m, d)
	a = m.M
	f = s
	goto b
u:
	al = Fn59199(m, c+8, l2, c+120, l4)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	A = al
	goto v
h:
	au = Fn59100(m, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn60393(m, au)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	f = B
	goto b
}
func Fn60791(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, C, b, g, D, E, F, as, at, G, au, J, K, d, L, av i
	var h, c, N, aw, n, O, P, ax, ay, Q, az, o, R, aA, aB, S i
	var aC, T, U, V, q, r, aD, aE, aF, aG, aH, aI, aJ, aK, aL, W i
	var X, aM, aN, aO, aP, aQ, s, Y, aR, aS, f, Z, j, t, k, e i
	var aa, aT, aU, ab, aV, aW, ac, aX, ad, aY, aZ, ae, a0, af, a1, ag i
	var ah, ai, aj, ak, a2, a3, a4, a5, a6, al, w, x, y, am, an, ao i
	var ap, aq, z, l, a7, ar i
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if A == 0 {
		goto h
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	b = C
	g = l2
i:
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+21)), 0, 1))))
	if D != 0 {
		goto j
	}
	d = g
k:
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 1))))
	if L == 15 {
		goto l
	}
	if L != 1 {
		goto m
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4)))
	h = l1 + av
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4)))
	if u(N) < 2 {
		goto d
	}
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+14)), 0, 1))))
	if aw&4 == 0 {
		goto d
	}
	n = b + 16
	O = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 2))))
	P = base.I32_div_u_s(O, N)
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 16, 4)))
	Q = m.T0[ay].(func(*base.Module, i, i, i, i) i)(m, c, d, d+O, P)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	o = i(*H(p.Add(a, u(n))))
	if u(Q) < u(o) {
		goto n
	}
	R = o
o:
	aA = *I(p.Add(a, v(u(c))+108))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 16, 4)))
	S = m.T0[aB].(func(*base.Module, i, i, i, i) i)(m, c, h, h+o, P)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	T = i(*H(p.Add(a, u(n))))
	if u(S) < u(T) {
		goto p
	}
	U = T
q:
	q = R
	r = U
r:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4)))
	if aD != 1 {
		W = q
		X = r
		goto s
	}
	aE = *I(p.Add(a, v(u(c))+108))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 24, 4)))
	aG = m.T0[aF].(func(*base.Module, i, i, i) i)(m, c, h, r)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *I(p.Add(a, v(u(c))+108))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 24, 4)))
	aK = m.T0[aJ].(func(*base.Module, i, i, i) i)(m, c, d, q)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	W = aK
	X = aG
s:
	aM = *I(p.Add(a, v(u(c))+112))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 12, 4)))
	aO = m.T0[aN].(func(*base.Module, i, i, i, i, i) i)(m, c, h, X, d, W)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 0 {
		goto b
	}
	l = d
c:
	a7 = i(*H(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 2))))
	ar = b + 28
	if u(ar) < u(C+A*28) {
		b = ar
		g = l + a7
		goto i
	}
h:
	return 0
b:
	return 1
j:
	E = g + 1
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+as)), 0, 1))))
	G = at & D
	if G == 0 {
		goto e
	}
	if F&255 == 0 {
		goto e
	}
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 1))))
	if au == 15 {
		goto t
	}
	J = E
u:
	l = J
	goto c
e:
	K = 0
	if base.B2i32(G != K)^base.B2i32(F&255 != K) != 0 {
		goto b
	}
	d = E
	goto k
t:
	J = g + 3
	goto u
m:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4)))
	al = i(*H(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 2))))
	w = 0
	if al == w {
		z = w
		goto f
	}
	x = l1 + a6
	y = d
	am = al
v:
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if an != ao {
		goto w
	}
	ap = 1
	aq = am + -1
	if aq != 0 {
		x = x + ap
		y = y + ap
		am = aq
		goto v
	}
	z = w
f:
	if z != 0 {
		goto b
	}
	l = d
	goto c
l:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4)))
	s = l1 + aQ
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+22)), 0, 1))))
	if Y != 1 {
		goto x
	}
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	f = aR
y:
	Z = 2
	j = d + Z
	t = s + Y
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 88, 4)))
	if u(aa) < u(Z) {
		goto g
	}
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+14)), 0, 1))))
	if aT&4 == 0 {
		goto g
	}
	aU = i(*H(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 2))))
	ab = base.I32_div_u_s(aU, aa)
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 108, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 16, 4)))
	ac = m.T0[aW].(func(*base.Module, i, i, i, i) i)(m, e, j, j+k, ab)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if u(ac) < u(k) {
		goto z
	}
	ad = k
A:
	aY = *I(p.Add(a, v(u(e))+108))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 16, 4)))
	ae = m.T0[aZ].(func(*base.Module, i, i, i, i) i)(m, e, t, t+f, ab)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if u(ae) < u(f) {
		goto B
	}
	af = f
C:
	a1 = *I(p.Add(a, u(b)))
	ai = af
	aj = ad
	ak = a1
D:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 12, 4)))
	a4 = m.T0[a3].(func(*base.Module, i, i, i, i, i) i)(m, ak, t, ai, j, aj)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 != 0 {
		goto b
	}
	l = j
	goto c
d:
	V = i(*H(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 2))))
	q = V
	r = V
	goto r
a:
	return 0
n:
	R = Q
	goto o
p:
	U = S
	goto q
x:
	aS = i(*H(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 2))))
	f = aS
	goto y
g:
	ag = i(*H(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 2))))
	if u(f) < u(ag) {
		goto E
	}
	ah = ag
F:
	ai = ah
	aj = k
	ak = e
	goto D
z:
	ad = ac
	goto A
B:
	af = ae
	goto C
E:
	ah = f
	goto F
w:
	z = an - ao
	goto f
}
func Fn60942(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aJ, b, T, aK, aL, aM, aN, U, V, W, X, aO, c, q, aP, Y i
	var E, Z, aQ, G, aR, aa, z, K, aS, ab, aT, ac, ad, h, ae, af i
	var aU, aV, aW, d, ag, ah, aX, aY, ai, aj, aZ, a0, a1, a2, a3, r i
	var a4, a5, s, ak, al, k, am, an, a6, a7, a8, e, ao, ap, a9, ba i
	var aq, ar, bb, bc, bd, be, bf, t, bg, bh, w, bi, as, bj, bk, l i
	var bl, L, bm, at, N, au, av, aw, ax, ay, bn, bo, bp, bq, O, az i
	var n, aA, aB, br, bs, bt, g, aC, aD, bu, bv, aE, aF, bw, bx, by i
	var bz, bA, x, bB, bC, y, P, bD, Q, A, aG, o i
	var aH, bE, bF, bG j
	var bH, C, bI, aI, bJ, R, S, bK, bL, D f
	aJ = m.G0
	b = aJ - 48
	m.G0 = b
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 456, 4)))
	if T != -1 {
		goto t
	}
	U = 14890192
u:
	V = 0
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if W == V {
		o = V
		goto a
	}
	X = base.B2i32(l2 != 0) << 3
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(l1+X)), 8, 8)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	bH = *F(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	c = W
	q = aO
	C = bH
v:
	if l2 != 0 {
		Y = 0
		goto w
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	Y = aP
w:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	Z = c + X
	bE = *J(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 8)))
	if bE == aH {
		goto x
	}
	*I(p.Add(a, v(u(c))+36)) = 0
	*J(p.Add(a, v(u(c))+48)) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(Z+8)), 0, 8))) = aH
y:
	G = E - Y
	if q&2 == 0 {
		goto z
	}
	aR = *I(p.Add(a, v(u(c))+48))
	aa = aR + 1
	*I(p.Add(a, v(u(c))+48)) = aa
	bI = *F(p.Add(a, v(u(c))+36))
	aI = base.F32_add(base.F32_div(C, base.F32_convert_i32_u(E)), bI)
	*F(p.Add(a, v(u(c))+36)) = aI
	z = 0
	if aa != G {
		o = z
		goto a
	}
	bJ = *F(p.Add(a, v(u(c))+32))
	R = base.F32_mul(aI, bJ)
	K = *I(p.Add(a, v(u(c))+4))
	if l2 == 0 {
		A = K
		D = R
		goto b
	}
	aS = *I(p.Add(a, v(u(c))+40))
	if aS == 0 {
		A = K
		D = R
		goto b
	}
	ab = 16
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l2+ab)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+ab)), 0, 4))) = aT
	ac = 8
	bF = *J(p.Add(a, base.MemoryEA(m, v(u(l2+ac)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+ac)), 0, 8))) = bF
	bG = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = bG
	ad = *I(p.Add(a, u(b)))
	if ad != 0 {
		goto A
	}
	s = 0
c:
	if s == 0 {
		o = z
		goto a
	}
j:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if ak != 0 {
		goto B
	}
	al = *I(p.Add(a, u(b)))
	if al != 0 {
		goto C
	}
	w = 0
d:
	if w != 0 {
		goto j
	}
	o = z
a:
	m.G0 = b + 48
	return o
t:
	aK = *I(p.Add(a, v(u(l0))+4))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 412, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM+T*68)), 40, 4)))
	U = aN
	goto u
D:
	o = 0
	goto a
e:
	goto D
x:
	aQ = *I(p.Add(a, v(u(c))+52))
	if aQ != 0 {
		goto e
	}
	goto y
b:
	aG = *I(p.Add(a, u(c)))
	if aG != 0 {
		c = aG
		q = A
		C = D
		goto v
	}
	goto e
z:
	if q&4 == 0 {
		goto E
	}
	*I(p.Add(a, v(u(c))+52)) = 1
	goto e
A:
	*I(p.Add(a, u(b))) = ad + -1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if h == 0 {
		goto k
	}
	*I(p.Add(a, v(u(b))+8)) = h + -28
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+-7)), 0, 1))))
	if af == 0 {
		goto l
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(h+-20)), 0, 4)))
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae+aU)), 0, 1))))
	if aV&af == 0 {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 0
	s = 1
	goto c
k:
	s = 1
	goto c
l:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(h+-24)), 0, 4)))
	d = ae + aW
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = d
	ag = i(*H(p.Add(a, base.MemoryEA(m, v(u(h+-14)), 0, 2))))
	if ag&8 == 0 {
		goto F
	}
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+-6)), 0, 1))))
	if ah != 1 {
		goto G
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	ai = aX
H:
	*I(p.Add(a, v(u(b))+4)) = ai
	*I(p.Add(a, v(u(b))+16)) = d + ah
	s = 1
	goto c
F:
	if ag&32 == 0 {
		goto I
	}
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+-6)), 0, 1))))
	switch aj + -1 {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		goto M
	default:
		r = 0
	}
f:
	*I(p.Add(a, v(u(b))+4)) = r
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(d+aj)), 0, 4)))
	*I(p.Add(a, v(u(b))+16)) = a4
	s = 1
	goto c
G:
	aY = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	ai = aY
	goto H
I:
	a5 = i(*H(p.Add(a, base.MemoryEA(m, v(u(h+-12)), 0, 2))))
	*I(p.Add(a, v(u(b))+4)) = a5
	goto k
M:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	r = a3
	goto f
L:
	a1 = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	r = a1 | a2<<16
	goto f
K:
	a0 = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	r = a0
	goto f
J:
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	r = aZ
	goto f
N:
	if O == 0 {
		A = K
		D = R
		goto b
	}
	o = z
	goto a
B:
	bi = *I(p.Add(a, v(u(b))+4))
	as = 1
	bj = *I(p.Add(a, v(u(l0))+4))
	bk = *I(p.Add(a, v(u(l0))+456))
	l = Fn60914(m, bj, bk, as)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto m
	}
	if l == 0 {
		O = as
		goto n
	}
	L = *I(p.Add(a, v(u(c))+40))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = L
	bm = *I(p.Add(a, v(u(c))+44))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = bm
	at = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = at
	N = 0
	if L == N {
		ay = N
		goto O
	}
	au = L
	av = N
P:
	aw = av + 1
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 4, 4)))
	if ax != 0 {
		au = ax
		av = aw
		goto P
	}
	ay = aw
O:
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 8))) = 4294967296
	*I(p.Add(a, v(u(l))+24)) = bi
	*I(p.Add(a, v(u(l))+20)) = ak
	*I(p.Add(a, v(u(l))+16)) = at
	*I(p.Add(a, v(u(l))+4)) = 25239
	*I(p.Add(a, u(l))) = 25240
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = 1
	*I(p.Add(a, v(u(b))+36)) = ay
	*I(p.Add(a, v(u(l))+12)) = b + 24
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	bo = m.T0[bn].(func(*base.Module, i) i)(m, l)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto m
	}
	if bo == 0 {
		goto Q
	}
	o = 1
	goto a
C:
	*I(p.Add(a, u(b))) = al + -1
	k = *I(p.Add(a, v(u(b))+8))
	if k == 0 {
		goto o
	}
	*I(p.Add(a, v(u(b))+8)) = k + -28
	am = *I(p.Add(a, v(u(b))+12))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+-7)), 0, 1))))
	if an == 0 {
		goto p
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(k+-20)), 0, 4)))
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(am+a6)), 0, 1))))
	if a7&an == 0 {
		goto p
	}
	*I(p.Add(a, v(u(b))+16)) = 0
	w = 1
	goto d
o:
	w = 1
	goto d
p:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(k+-24)), 0, 4)))
	e = am + a8
	*I(p.Add(a, v(u(b))+16)) = e
	ao = i(*H(p.Add(a, base.MemoryEA(m, v(u(k+-14)), 0, 2))))
	if ao&8 == 0 {
		goto R
	}
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+-6)), 0, 1))))
	if ap != 1 {
		goto S
	}
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	aq = a9
T:
	*I(p.Add(a, v(u(b))+4)) = aq
	*I(p.Add(a, v(u(b))+16)) = e + ap
	w = 1
	goto d
R:
	if ao&32 == 0 {
		goto U
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+-6)), 0, 1))))
	switch ar + -1 {
	case 0:
		goto V
	case 1:
		goto W
	case 2:
		goto X
	case 3:
		goto Y
	default:
		t = 0
	}
g:
	*I(p.Add(a, v(u(b))+4)) = t
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(e+ar)), 0, 4)))
	*I(p.Add(a, v(u(b))+16)) = bg
	w = 1
	goto d
S:
	ba = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
	aq = ba
	goto T
U:
	bh = i(*H(p.Add(a, base.MemoryEA(m, v(u(k+-12)), 0, 2))))
	*I(p.Add(a, v(u(b))+4)) = bh
	goto o
Y:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	t = bf
	goto g
X:
	bd = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	t = bd | be<<16
	goto g
W:
	bc = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
	t = bc
	goto g
V:
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	t = bb
	goto g
n:
	az = *I(p.Add(a, u(b)))
	if az != 0 {
		goto Z
	}
	y = 0
h:
	if O == 0 {
		goto aa
	}
	if y != 0 {
		goto j
	}
aa:
	goto N
m:
	return 0
Q:
	bq = *I(p.Add(a, v(u(b))+44))
	O = base.B2i32(bq == 0)
	goto n
Z:
	*I(p.Add(a, u(b))) = az + -1
	n = *I(p.Add(a, v(u(b))+8))
	if n == 0 {
		goto q
	}
	*I(p.Add(a, v(u(b))+8)) = n + -28
	aA = *I(p.Add(a, v(u(b))+12))
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+-7)), 0, 1))))
	if aB == 0 {
		goto r
	}
	br = *I(p.Add(a, base.MemoryEA(m, v(u(n+-20)), 0, 4)))
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA+br)), 0, 1))))
	if bs&aB == 0 {
		goto r
	}
	*I(p.Add(a, v(u(b))+16)) = 0
	y = 1
	goto h
q:
	y = 1
	goto h
r:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(n+-24)), 0, 4)))
	g = aA + bt
	*I(p.Add(a, v(u(b))+16)) = g
	aC = i(*H(p.Add(a, base.MemoryEA(m, v(u(n+-14)), 0, 2))))
	if aC&8 == 0 {
		goto ab
	}
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+-6)), 0, 1))))
	if aD != 1 {
		goto ac
	}
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	aE = bu
ad:
	*I(p.Add(a, v(u(b))+4)) = aE
	*I(p.Add(a, v(u(b))+16)) = g + aD
	y = 1
	goto h
ab:
	if aC&32 == 0 {
		goto ae
	}
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+-6)), 0, 1))))
	switch aF + -1 {
	case 0:
		goto af
	case 1:
		goto ag
	case 2:
		goto ah
	case 3:
		goto ai
	default:
		x = 0
	}
i:
	*I(p.Add(a, v(u(b))+4)) = x
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(g+aF)), 0, 4)))
	*I(p.Add(a, v(u(b))+16)) = bB
	y = 1
	goto h
ac:
	bv = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	aE = bv
	goto ad
ae:
	bC = i(*H(p.Add(a, base.MemoryEA(m, v(u(n+-12)), 0, 2))))
	*I(p.Add(a, v(u(b))+4)) = bC
	goto q
ai:
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	x = bA
	goto i
ah:
	by = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))))
	x = by | bz<<16
	goto i
ag:
	bx = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	x = bx
	goto i
af:
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	x = bw
	goto i
E:
	if E != 0 {
		goto aj
	}
	S = C
ak:
	bK = *F(p.Add(a, v(u(c))+36))
	*F(p.Add(a, v(u(c))+36)) = base.F32_add(S, bK)
	P = *I(p.Add(a, v(u(c))+48))
	if P < G {
		goto e
	}
	if q&8 != 0 {
		Q = q
		goto s
	}
	*I(p.Add(a, v(u(c))+48)) = P + 1
	if P != G {
		Q = 8
		goto s
	}
	bD = *I(p.Add(a, v(u(c))+4))
	Q = bD
s:
	bL = *F(p.Add(a, v(u(c))+32))
	A = Q
	D = base.F32_mul(S, bL)
	goto b
aj:
	S = base.F32_div(C, f(3))
	goto ak
}
func Fn61533(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, s, t, w, R, S, T, x, V, e, y, g, z, W, X, Y j
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am j
	var an, l, q, A, C, ao, n, D, ap, f, aq, d, ar, o, h, as i
	var E, at, F, au, av, G, H, aw, K, L, ax, N, ay, az, aA, aB i
	var aC, aD, O, aE, aF, P, c, Q i
	r = 0
	an = m.G0
	l = an - 16
	m.G0 = l
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	A = q & 1
	if A == 0 {
		e = r
		y = r
		goto d
	}
	C = 0
	ao = m.G0
	n = ao - 16
	m.G0 = n
	D = Fn9115(m, C, 1, n+8)
	a = m.M
	if D == C {
		goto e
	}
	ap = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(ap+28)), 0, 4))) = D
f:
	m.G0 = n + 16
	S = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	T = j(*I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4))))
	x = S*1000000000 + T
	V = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	e = x - V
	y = x
d:
	if q&2 == 0 {
		c = 18699840
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 1))))
	if aq != 0 {
		goto g
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	if d == 0 {
		goto h
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8))) = g
	z = -1
	*J(p.Add(a, v(u(d))+16)) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 8))) = g
	*J(p.Add(a, v(u(d))+48)) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d+40)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d+64)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d+72)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d+80)), 0, 8))) = g
h:
	ar = 1
	*B(p.Add(a, v(u(f))+4)) = b(ar)
g:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	if q&4 == 0 {
		c = o
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 48, 4)))
	if as == 0 {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 64, 8))) = y
	if l1 != 0 {
		goto j
	}
	E = 3
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 144, 4))) = E
	W = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 456, 8)))
	*J(p.Add(a, v(u(h))+16)) = W
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 216, 1))))
	if at != 1 {
		goto l
	}
	if l1 != 0 {
		goto m
	}
	F = 4
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 360, 4))) = F
l:
	au = i(*B(p.Add(a, v(u(f))+444)))
	if au != 1 {
		goto c
	}
	av = 0
	G = *I(p.Add(a, base.MemoryEA(m, 0, 18695444, 4)))
	if G == av {
		goto c
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 1400, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 1404, 4)))
	K = 400
	base.MemoryCopy(m, aw+H*K, h, K)
	L = H + 1
	if u(L) < u(G) {
		N = L
		goto o
	}
	ax = 1
	*B(p.Add(a, v(u(f))+1396)) = b(ax)
	N = 0
o:
	*I(p.Add(a, v(u(f))+1400)) = N
c:
	ay = i(*B(p.Add(a, v(u(f))+445)))
	if ay != 1 {
		c = o
		goto b
	}
	az = 0
	aA = *I(p.Add(a, base.MemoryEA(m, 0, 18690880, 4)))
	if aA == az {
		c = o
		goto b
	}
	aB = 0
	aC = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, aB, i(18690624), 4))), base.Ui32(i(1))))
	aD = *I(p.Add(a, k[82]))
	O = base.I32_rem_u_s(aC, aD)
	if O != 0 {
		goto p
	}
	aE = 1
	*B(p.Add(a, k[83])) = b(aE)
p:
	aF = *I(p.Add(a, k[84]))
	P = 400
	base.MemoryCopy(m, aF+O*P, h, P)
	c = o
b:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	if A == 0 {
		goto q
	}
	if Q&1 == 0 {
		goto r
	}
	X = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	*J(p.Add(a, v(u(c))+32)) = X + 1
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	*J(p.Add(a, v(u(c))+40)) = Y + e
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8)))
	if v(Z) <= v(e) {
		goto s
	}
	*J(p.Add(a, v(u(c))+48)) = e
s:
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	if v(e) <= v(aa) {
		goto a
	}
	*J(p.Add(a, v(u(c))+56)) = e
a:
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8)))
	ai = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))))
	*J(p.Add(a, v(u(c))+64)) = ah + ai
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8)))
	ak = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))))
	*J(p.Add(a, v(u(c))+72)) = aj + ak
	al = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8)))
	am = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))))
	*J(p.Add(a, v(u(c))+80)) = al + am
i:
	m.G0 = l + 16
	return
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = 0
	s = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	t = 1000000000
	w = base.I64_div_u_s(s, t)
	*J(p.Add(a, u(l))) = w
	R = s - w*t
	*U(p.Add(a, v(u(l))+8)) = u(R)
	goto f
j:
	E = 2
	goto k
m:
	F = 5
	goto n
q:
	if Q&1 == 0 {
		goto t
	}
	af = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	*J(p.Add(a, v(u(c))+32)) = af + 1
	goto a
r:
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, u(c))) = ab + 1
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, v(u(c))+8)) = ac + e
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	if v(ad) <= v(e) {
		goto u
	}
	*J(p.Add(a, v(u(c))+16)) = e
u:
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	if v(e) <= v(ae) {
		goto a
	}
	*J(p.Add(a, v(u(c))+24)) = e
	goto a
t:
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, u(c))) = ag + 1
	goto a
}
func Fn61883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a2, c, a3, l, a4, d, S, T, U, a5, n, a6, e, a7, o, a8 i
	var f, V, W, X, a9, q, ba, g, bb, Y, Z, aa, bc, r, bd, h i
	var ab, ac, ad, be, ae, af, ag i
	var s, ah, ai, F, bf, bg, bh, bi, aj, bj, ak, bk, G, bl, bm, bn j
	var bo, al, bp, am, bq, br, bs, bt, bu, bv, an, t, w, ao, x, ap j
	var aq, H, bw, bx, by, bz, ar, bA, as, bB, K, bC, bD, bE, bF, at j
	var bG, au, bH, bI, bJ, bK, bL, bM, av, bN, bO, bP, bQ, aw, bR, ax j
	var ay, bS, bT, bU, bV, az, bW, aA, bX, bY, bZ, b0, b1, b2, aB, y j
	var z, aC, aD, L, b3, b4, b5, b6, aE, b7, aF, b8, N, b9, ca, cb j
	var cc, aG, cd, aH, ce, cf, cg, ch, ci, cj, aI, ck, cl, cm, cn, aJ j
	var co, aK, aL, cp, cq, cr, cs, aM, ct, aN, cu, cv, cw, cx, cy, cz j
	var aO, A, C, aP, aQ, O, cA, cB, cC, cD, aR, cE, aS, cF, P, cG j
	var cH, cI, cJ, aT, cK, aU, cL, cM, cN, cO, cP, cQ, aV, D, aW, Q j
	var cR, cS, cT, cU, aX, cV, aY, cW, R, cX, cY, cZ, c0, aZ, c1, a0 j
	var c2, c3, c4, c5, c6, c7, a1, E j
	_, _ = bb, be
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if a2 != 1 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if c == 0 {
		goto a
	}
	if l1 == 0 {
		goto l
	}
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))))
	if a3 != 0 {
		goto m
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if l == 0 {
		goto n
	}
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 8))) = s
	ah = -1
	*J(p.Add(a, v(u(l))+16)) = ah
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 56, 8))) = s
	*J(p.Add(a, v(u(l))+48)) = ah
	*J(p.Add(a, base.MemoryEA(m, v(u(l+8)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(l+32)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(l+40)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(l+64)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(l+72)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(l+80)), 0, 8))) = s
n:
	a4 = 1
	*B(p.Add(a, v(u(l1))+4)) = b(a4)
m:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	F = *J(p.Add(a, u(c)))
	if ai == 0-F {
		goto o
	}
	if F == 0 {
		G = ai
		goto p
	}
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, u(d))) = bf + F
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	bh = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(d))+8)) = bg + bh
	bi = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8)))
	aj = *J(p.Add(a, v(u(c))+16))
	if v(bi) <= v(aj) {
		goto q
	}
	*J(p.Add(a, v(u(d))+16)) = aj
q:
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8)))
	ak = *J(p.Add(a, v(u(c))+24))
	if v(ak) <= v(bj) {
		goto r
	}
	*J(p.Add(a, v(u(d))+24)) = ak
r:
	bk = *J(p.Add(a, v(u(c))+32))
	G = bk
p:
	if G == 0 {
		goto b
	}
	bl = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8)))
	*J(p.Add(a, v(u(d))+32)) = bl + G
	bm = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 8)))
	bn = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	*J(p.Add(a, v(u(d))+40)) = bm + bn
	bo = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 8)))
	al = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8)))
	if v(bo) <= v(al) {
		goto s
	}
	*J(p.Add(a, v(u(d))+48)) = al
s:
	bp = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 8)))
	am = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	if v(am) <= v(bp) {
		goto b
	}
	*J(p.Add(a, v(u(d))+56)) = am
b:
	bq = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 8)))
	S = c + 64
	br = *J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8)))
	*J(p.Add(a, v(u(d))+64)) = bq + br
	bs = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 8)))
	T = c + 72
	bt = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8)))
	*J(p.Add(a, v(u(d))+72)) = bs + bt
	bu = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 8)))
	U = c + 80
	bv = *J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8)))
	*J(p.Add(a, v(u(d))+80)) = bu + bv
	an = -1
	*J(p.Add(a, v(u(c))+16)) = an
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = t
	*J(p.Add(a, u(c))) = t
	*J(p.Add(a, v(u(c))+24)) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = t
	*J(p.Add(a, u(S))) = t
	*J(p.Add(a, u(T))) = t
	*J(p.Add(a, u(U))) = t
	*J(p.Add(a, v(u(c))+48)) = an
o:
	return
a:
	return
l:
	if l2 == 0 {
		goto c
	}
	if l3 == 0 {
		goto c
	}
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 1))))
	if a5 != 0 {
		goto t
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	if n == 0 {
		goto u
	}
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 8))) = w
	ao = -1
	*J(p.Add(a, v(u(n))+16)) = ao
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 56, 8))) = w
	*J(p.Add(a, v(u(n))+48)) = ao
	*J(p.Add(a, base.MemoryEA(m, v(u(n+8)), 0, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(n+32)), 0, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(n+40)), 0, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(n+64)), 0, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(n+72)), 0, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(n+80)), 0, 8))) = w
u:
	a6 = 1
	*B(p.Add(a, v(u(l2))+4)) = b(a6)
t:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 1))))
	if a7 != 0 {
		goto v
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 4)))
	if o == 0 {
		goto w
	}
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 8))) = x
	ap = -1
	*J(p.Add(a, v(u(o))+16)) = ap
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 56, 8))) = x
	*J(p.Add(a, v(u(o))+48)) = ap
	*J(p.Add(a, base.MemoryEA(m, v(u(o+8)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(o+32)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(o+40)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(o+64)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(o+72)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(o+80)), 0, 8))) = x
w:
	a8 = 1
	*B(p.Add(a, v(u(l3))+4)) = b(a8)
v:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 4)))
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	H = *J(p.Add(a, u(c)))
	if aq == 0-H {
		goto x
	}
	if H == 0 {
		K = aq
		goto y
	}
	bw = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, u(e))) = bw + H
	bx = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	by = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(e))+8)) = bx + by
	bz = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	ar = *J(p.Add(a, v(u(c))+16))
	if v(bz) <= v(ar) {
		goto z
	}
	*J(p.Add(a, v(u(e))+16)) = ar
z:
	bA = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	as = *J(p.Add(a, v(u(c))+24))
	if v(as) <= v(bA) {
		goto A
	}
	*J(p.Add(a, v(u(e))+24)) = as
A:
	bB = *J(p.Add(a, v(u(c))+32))
	K = bB
y:
	if K == 0 {
		goto d
	}
	bC = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8)))
	*J(p.Add(a, v(u(e))+32)) = bC + K
	bD = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	bE = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	*J(p.Add(a, v(u(e))+40)) = bD + bE
	bF = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8)))
	at = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8)))
	if v(bF) <= v(at) {
		goto B
	}
	*J(p.Add(a, v(u(e))+48)) = at
B:
	bG = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 8)))
	au = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	if v(au) <= v(bG) {
		goto d
	}
	*J(p.Add(a, v(u(e))+56)) = au
d:
	bH = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 8)))
	bI = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8)))
	*J(p.Add(a, v(u(e))+64)) = bH + bI
	bJ = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 8)))
	bK = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8)))
	*J(p.Add(a, v(u(e))+72)) = bJ + bK
	bL = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 8)))
	bM = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8)))
	*J(p.Add(a, v(u(e))+80)) = bL + bM
	av = *J(p.Add(a, u(c)))
	if av == 0 {
		goto e
	}
	bN = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, u(f))) = bN + av
	bO = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	bP = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(f))+8)) = bO + bP
	bQ = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	aw = *J(p.Add(a, v(u(c))+16))
	if v(bQ) <= v(aw) {
		goto C
	}
	*J(p.Add(a, v(u(f))+16)) = aw
C:
	bR = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	ax = *J(p.Add(a, v(u(c))+24))
	if v(ax) <= v(bR) {
		goto e
	}
	*J(p.Add(a, v(u(f))+24)) = ax
e:
	ay = *J(p.Add(a, v(u(c))+32))
	if ay == 0 {
		goto f
	}
	bS = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 8)))
	*J(p.Add(a, v(u(f))+32)) = bS + ay
	bT = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8)))
	bU = *J(p.Add(a, v(u(c))+40))
	*J(p.Add(a, v(u(f))+40)) = bT + bU
	bV = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 8)))
	az = *J(p.Add(a, v(u(c))+48))
	if v(bV) <= v(az) {
		goto D
	}
	*J(p.Add(a, v(u(f))+48)) = az
D:
	bW = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 8)))
	aA = *J(p.Add(a, v(u(c))+56))
	if v(aA) <= v(bW) {
		goto f
	}
	*J(p.Add(a, v(u(f))+56)) = aA
f:
	bX = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 64, 8)))
	V = c + 64
	bY = *J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8)))
	*J(p.Add(a, v(u(f))+64)) = bX + bY
	bZ = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 72, 8)))
	W = c + 72
	b0 = *J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8)))
	*J(p.Add(a, v(u(f))+72)) = bZ + b0
	b1 = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 80, 8)))
	X = c + 80
	b2 = *J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8)))
	*J(p.Add(a, v(u(f))+80)) = b1 + b2
	aB = -1
	*J(p.Add(a, v(u(c))+16)) = aB
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = y
	*J(p.Add(a, u(c))) = y
	*J(p.Add(a, v(u(c))+24)) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = y
	*J(p.Add(a, v(u(c))+56)) = y
	*J(p.Add(a, u(V))) = y
	*J(p.Add(a, u(W))) = y
	*J(p.Add(a, u(X))) = y
	*J(p.Add(a, v(u(c))+48)) = aB
x:
	return
c:
	if l2 == 0 {
		goto E
	}
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 1))))
	if a9 != 0 {
		goto F
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	if q == 0 {
		goto G
	}
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 8))) = z
	aC = -1
	*J(p.Add(a, v(u(q))+16)) = aC
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 56, 8))) = z
	*J(p.Add(a, v(u(q))+48)) = aC
	*J(p.Add(a, base.MemoryEA(m, v(u(q+8)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(q+32)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(q+40)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(q+64)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(q+72)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(q+80)), 0, 8))) = z
G:
	ba = 1
	*B(p.Add(a, v(u(l2))+4)) = b(ba)
F:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	bb = 18699840
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	L = *J(p.Add(a, u(c)))
	if aD == 0-L {
		goto H
	}
	if L == 0 {
		N = aD
		goto I
	}
	b3 = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, u(g))) = b3 + L
	b4 = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	b5 = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(g))+8)) = b4 + b5
	b6 = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	aE = *J(p.Add(a, v(u(c))+16))
	if v(b6) <= v(aE) {
		goto J
	}
	*J(p.Add(a, v(u(g))+16)) = aE
J:
	b7 = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8)))
	aF = *J(p.Add(a, v(u(c))+24))
	if v(aF) <= v(b7) {
		goto K
	}
	*J(p.Add(a, v(u(g))+24)) = aF
K:
	b8 = *J(p.Add(a, v(u(c))+32))
	N = b8
I:
	if N == 0 {
		goto g
	}
	b9 = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 8)))
	*J(p.Add(a, v(u(g))+32)) = b9 + N
	ca = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 8)))
	cb = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	*J(p.Add(a, v(u(g))+40)) = ca + cb
	cc = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 8)))
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8)))
	if v(cc) <= v(aG) {
		goto L
	}
	*J(p.Add(a, v(u(g))+48)) = aG
L:
	cd = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 8)))
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	if v(aH) <= v(cd) {
		goto g
	}
	*J(p.Add(a, v(u(g))+56)) = aH
g:
	ce = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 64, 8)))
	cf = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8)))
	*J(p.Add(a, v(u(g))+64)) = ce + cf
	cg = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 72, 8)))
	ch = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8)))
	*J(p.Add(a, v(u(g))+72)) = cg + ch
	ci = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 80, 8)))
	cj = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8)))
	*J(p.Add(a, v(u(g))+80)) = ci + cj
	aI = *J(p.Add(a, u(c)))
	if aI == 0 {
		goto h
	}
	ck = *J(p.Add(a, base.MemoryEA(m, 18699840, 0, 8)))
	*J(p.Add(a, k[85])) = ck + aI
	cl = *J(p.Add(a, base.MemoryEA(m, 18699840, 8, 8)))
	cm = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, k[86])) = cl + cm
	cn = *J(p.Add(a, base.MemoryEA(m, 18699840, 16, 8)))
	aJ = *J(p.Add(a, v(u(c))+16))
	if v(cn) <= v(aJ) {
		goto M
	}
	*J(p.Add(a, k[87])) = aJ
M:
	co = *J(p.Add(a, base.MemoryEA(m, 18699840, 24, 8)))
	aK = *J(p.Add(a, v(u(c))+24))
	if v(aK) <= v(co) {
		goto h
	}
	*J(p.Add(a, k[88])) = aK
h:
	aL = *J(p.Add(a, v(u(c))+32))
	if aL == 0 {
		goto i
	}
	cp = *J(p.Add(a, base.MemoryEA(m, 18699840, 32, 8)))
	*J(p.Add(a, k[89])) = cp + aL
	cq = *J(p.Add(a, base.MemoryEA(m, 18699840, 40, 8)))
	cr = *J(p.Add(a, v(u(c))+40))
	*J(p.Add(a, k[90])) = cq + cr
	cs = *J(p.Add(a, base.MemoryEA(m, 18699840, 48, 8)))
	aM = *J(p.Add(a, v(u(c))+48))
	if v(cs) <= v(aM) {
		goto N
	}
	*J(p.Add(a, k[91])) = aM
N:
	ct = *J(p.Add(a, base.MemoryEA(m, 18699840, 56, 8)))
	aN = *J(p.Add(a, v(u(c))+56))
	if v(aN) <= v(ct) {
		goto i
	}
	*J(p.Add(a, k[92])) = aN
i:
	cu = *J(p.Add(a, base.MemoryEA(m, 18699840, 64, 8)))
	Y = c + 64
	cv = *J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8)))
	*J(p.Add(a, k[93])) = cu + cv
	cw = *J(p.Add(a, base.MemoryEA(m, 18699840, 72, 8)))
	Z = c + 72
	cx = *J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8)))
	*J(p.Add(a, k[94])) = cw + cx
	cy = *J(p.Add(a, base.MemoryEA(m, 18699840, 80, 8)))
	aa = c + 80
	cz = *J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8)))
	*J(p.Add(a, k[95])) = cy + cz
	aO = -1
	*J(p.Add(a, v(u(c))+16)) = aO
	A = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = A
	*J(p.Add(a, u(c))) = A
	*J(p.Add(a, v(u(c))+24)) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = A
	*J(p.Add(a, v(u(c))+56)) = A
	*J(p.Add(a, u(Y))) = A
	*J(p.Add(a, u(Z))) = A
	*J(p.Add(a, u(aa))) = A
	*J(p.Add(a, v(u(c))+48)) = aO
H:
	return
E:
	if l3 == 0 {
		goto O
	}
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 1))))
	if bc != 0 {
		goto P
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 4)))
	if r == 0 {
		goto Q
	}
	C = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 8))) = C
	aP = -1
	*J(p.Add(a, v(u(r))+16)) = aP
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 56, 8))) = C
	*J(p.Add(a, v(u(r))+48)) = aP
	*J(p.Add(a, base.MemoryEA(m, v(u(r+8)), 0, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(r+32)), 0, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(r+40)), 0, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(r+64)), 0, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(r+72)), 0, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(r+80)), 0, 8))) = C
Q:
	bd = 1
	*B(p.Add(a, v(u(l3))+4)) = b(bd)
P:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 4)))
	aQ = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	O = *J(p.Add(a, u(c)))
	if aQ == 0-O {
		goto R
	}
	if O == 0 {
		P = aQ
		goto S
	}
	cA = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, u(h))) = cA + O
	cB = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	cC = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(h))+8)) = cB + cC
	cD = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	aR = *J(p.Add(a, v(u(c))+16))
	if v(cD) <= v(aR) {
		goto T
	}
	*J(p.Add(a, v(u(h))+16)) = aR
T:
	cE = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	aS = *J(p.Add(a, v(u(c))+24))
	if v(aS) <= v(cE) {
		goto U
	}
	*J(p.Add(a, v(u(h))+24)) = aS
U:
	cF = *J(p.Add(a, v(u(c))+32))
	P = cF
S:
	if P == 0 {
		goto j
	}
	cG = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 8)))
	*J(p.Add(a, v(u(h))+32)) = cG + P
	cH = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 8)))
	cI = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	*J(p.Add(a, v(u(h))+40)) = cH + cI
	cJ = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 48, 8)))
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8)))
	if v(cJ) <= v(aT) {
		goto V
	}
	*J(p.Add(a, v(u(h))+48)) = aT
V:
	cK = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 56, 8)))
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	if v(aU) <= v(cK) {
		goto j
	}
	*J(p.Add(a, v(u(h))+56)) = aU
j:
	cL = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 64, 8)))
	ab = c + 64
	cM = *J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8)))
	*J(p.Add(a, v(u(h))+64)) = cL + cM
	cN = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 72, 8)))
	ac = c + 72
	cO = *J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8)))
	*J(p.Add(a, v(u(h))+72)) = cN + cO
	cP = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 80, 8)))
	ad = c + 80
	cQ = *J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8)))
	*J(p.Add(a, v(u(h))+80)) = cP + cQ
	aV = -1
	*J(p.Add(a, v(u(c))+16)) = aV
	D = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = D
	*J(p.Add(a, u(c))) = D
	*J(p.Add(a, v(u(c))+24)) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = D
	*J(p.Add(a, u(ab))) = D
	*J(p.Add(a, u(ac))) = D
	*J(p.Add(a, u(ad))) = D
	*J(p.Add(a, v(u(c))+48)) = aV
R:
	return
O:
	be = 18699840
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	Q = *J(p.Add(a, u(c)))
	if aW == 0-Q {
		goto W
	}
	if Q == 0 {
		R = aW
		goto X
	}
	cR = *J(p.Add(a, base.MemoryEA(m, 18699840, 0, 8)))
	*J(p.Add(a, k[85])) = cR + Q
	cS = *J(p.Add(a, base.MemoryEA(m, 18699840, 8, 8)))
	cT = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, k[86])) = cS + cT
	cU = *J(p.Add(a, base.MemoryEA(m, 18699840, 16, 8)))
	aX = *J(p.Add(a, v(u(c))+16))
	if v(cU) <= v(aX) {
		goto Y
	}
	*J(p.Add(a, k[87])) = aX
Y:
	cV = *J(p.Add(a, base.MemoryEA(m, 18699840, 24, 8)))
	aY = *J(p.Add(a, v(u(c))+24))
	if v(aY) <= v(cV) {
		goto Z
	}
	*J(p.Add(a, k[88])) = aY
Z:
	cW = *J(p.Add(a, v(u(c))+32))
	R = cW
X:
	if R == 0 {
		goto k
	}
	cX = *J(p.Add(a, base.MemoryEA(m, 18699840, 32, 8)))
	*J(p.Add(a, k[89])) = cX + R
	cY = *J(p.Add(a, base.MemoryEA(m, 18699840, 40, 8)))
	cZ = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	*J(p.Add(a, k[90])) = cY + cZ
	c0 = *J(p.Add(a, base.MemoryEA(m, 18699840, 48, 8)))
	aZ = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8)))
	if v(c0) <= v(aZ) {
		goto aa
	}
	*J(p.Add(a, k[91])) = aZ
aa:
	c1 = *J(p.Add(a, base.MemoryEA(m, 18699840, 56, 8)))
	a0 = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	if v(a0) <= v(c1) {
		goto k
	}
	*J(p.Add(a, k[92])) = a0
k:
	c2 = *J(p.Add(a, base.MemoryEA(m, 18699840, 64, 8)))
	ae = c + 64
	c3 = *J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8)))
	*J(p.Add(a, k[93])) = c2 + c3
	c4 = *J(p.Add(a, base.MemoryEA(m, 18699840, 72, 8)))
	af = c + 72
	c5 = *J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8)))
	*J(p.Add(a, k[94])) = c4 + c5
	c6 = *J(p.Add(a, base.MemoryEA(m, 18699840, 80, 8)))
	ag = c + 80
	c7 = *J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8)))
	*J(p.Add(a, k[95])) = c6 + c7
	a1 = -1
	*J(p.Add(a, v(u(c))+16)) = a1
	E = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = E
	*J(p.Add(a, u(c))) = E
	*J(p.Add(a, v(u(c))+24)) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = E
	*J(p.Add(a, u(ae))) = E
	*J(p.Add(a, u(af))) = E
	*J(p.Add(a, u(ag))) = E
	*J(p.Add(a, v(u(c))+48)) = a1
W:
	goto a
	goto a
}
func Fn63082(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var V, c, W, X, r, Y, g, s, Z, t, e, aa, ab, ac, w, ad i
	var x, y, z, ae, af, A, ag, C, D, ah, ai, aj, ak, al, am, E i
	var d, an, ao, ap, aq, ar, F, l, as, at, au, av, aw, ax, ay, az i
	var G, f, aA, aB, aC, aD, aE, aF, aG, aH, aI, K i
	var aJ, aK, L, aL, N, O, P, aM, aN, aO, aP, n, Q, o, R, aQ j
	var aR, T, aS, aT, aU, q, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 j
	var a5, a6 j
	_, _, _ = at, av, ay
	V = m.G0
	c = V - 32
	m.G0 = c
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	if W != 18700992 {
		K = 134
		goto f
	}
	aJ = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = aJ
	aK = *J(p.Add(a, v(u(l1))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = aK
	L = *J(p.Add(a, v(u(l1))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = L
	aL = *J(p.Add(a, v(u(l1))+32))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = aL
	X = *I(p.Add(a, v(u(l1))+40))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))) = X
	if L != 0 {
		goto g
	}
	r = 0
	Y = m.G0
	g = Y - 16
	m.G0 = g
	s = Fn9115(m, r, 1, g+8)
	a = m.M
	if s == r {
		goto h
	}
	Z = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(Z+28)), 0, 4))) = s
i:
	m.G0 = g + 16
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	aO = j(*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))))
	n = aN*1000000000 + aO
j:
	t = l0 + 72
	Q = 0
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8)))
	if o != Q {
		goto k
	}
	R = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = R
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+80)), 0, 8))) = R
	q = Q
b:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 8))) = q
	aa = *I(p.Add(a, base.MemoryEA(m, 0, 18701148, 4)))
	if aa != 0 {
		goto l
	}
	*I(p.Add(a, v(u(l0))+60)) = 18701016
c:
	D = 128
m:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 18701016, 4)))
	*I(p.Add(a, v(u(l0))+64)) = ah
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	Fn63355(m, ai, aj, l0+96, 64, l0+160)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto d
	}
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(l1+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = aV
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = aW
	al = Fn65736(m, c+16, l1+96)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto d
	}
	E = l1 + 152
	d = l0 + 180
	an = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	switch an {
	case 0:
		goto n
	case 1, 3:
		goto o
	case 2:
		goto p
	case 4:
		goto q
	case 5:
		goto r
	default:
		G = 0
	}
s:
	f = G
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 4))) = f
	base.MemoryCopy(m, l0+276, l1+220, i(140))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 364, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 424, 4))) = aA
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 368, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 428, 1))) = b(aB)
	a3 = *J(p.Add(a, v(u(l1))+136))
	*J(p.Add(a, v(u(l0))+168)) = a3
	aC = *I(p.Add(a, v(u(l1))+144))
	*I(p.Add(a, v(u(l0))+176)) = aC
	aD = *I(p.Add(a, v(u(l1))+360))
	*I(p.Add(a, v(u(l0))+416)) = aD
	aE = i(*B(p.Add(a, v(u(l1))+216)))
	*B(p.Add(a, v(u(l0))+420)) = b(aE)
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 369, 1))))
	*B(p.Add(a, v(u(l0))+421)) = b(aF)
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 376, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 432, 8))) = a4
	a5 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 384, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 440, 8))) = a5
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 392, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 448, 8))) = a6
	aG = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < aG {
		goto t
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	aI = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, aH, aI&2147483647)
	a = m.M
t:
	K = 0
f:
	m.G0 = c + 32
	return K
g:
	aP = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 8)))
	n = aP
	goto j
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 0
	N = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	O = 1000000000
	P = base.I64_div_u_s(N, O)
	*J(p.Add(a, u(c))) = P
	aM = N - P*O
	*U(p.Add(a, v(u(c))+8)) = u(aM)
	goto i
k:
	e = *I(p.Add(a, v(u(l0))+12))
	aQ = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = (o - aQ) * aR
	if n == 0 {
		T = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8))) = T
		q = T
		goto b
	}
	aS = *J(p.Add(a, u(e)))
	aT = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8))) = (n - aS) * aT
	aU = *J(p.Add(a, v(u(e))+8))
	q = aU * (n - o)
	goto b
l:
	ab = *I(p.Add(a, base.MemoryEA(m, 0, 18701156, 4)))
	ac = m.G1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(ac+384)), 0, 4)))
	if w != 0 {
		goto u
	}
	x = 0
v:
	y = *I(p.Add(a, k[96]))
	if u(x+-1) < u(ab) {
		goto w
	}
	z = 18701016
x:
	*I(p.Add(a, v(u(l0))+60)) = z
	if y == 0 {
		goto c
	}
	ae = *I(p.Add(a, k[97]))
	af = m.G1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(af+384)), 0, 4)))
	if A != 0 {
		goto y
	}
	C = 0
z:
	if u(C+-1) < u(ae) {
		D = 136
		goto m
	}
	goto c
u:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 1968, 4)))
	x = ad
	goto v
w:
	z = y
	goto x
y:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 1968, 4)))
	C = ag
	goto z
d:
	return 0
e:
	f = 9
	goto a
r:
	ay = 0
	az = i(*H(p.Add(a, k[98])))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+196)), 0, 2))) = h(az)
	a1 = *J(p.Add(a, k[99]))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+188)), 0, 8))) = a1
	a2 = *J(p.Add(a, k[100]))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = a2
	G = 17
	goto s
o:
	ax = Fn44840(m, l1+160, c, d)
	a = m.M
	f = ax
	goto a
p:
	av = 0
	aw = i(*H(p.Add(a, k[101])))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+188)), 0, 2))) = h(aw)
	a0 = *J(p.Add(a, k[102]))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = a0
	goto e
q:
	at = 0
	au = *I(p.Add(a, k[103]))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+195)), 0, 4))) = au
	aY = *J(p.Add(a, k[104]))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+188)), 0, 8))) = aY
	aZ = *J(p.Add(a, k[105]))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aZ
	f = 18
	goto a
n:
	ao = 0
	ap = i(*H(p.Add(a, k[106])))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+188)), 0, 2))) = h(ap)
	aX = *J(p.Add(a, k[107]))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aX
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 24, 1))))
	if aq == ao {
		goto e
	}
	ar = 58
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 9, 2))) = h(ar)
	F = l1 + 176
	l = Fn9478(m, F)
	a = m.M
	if l == 0 {
		goto A
	}
	base.MemoryCopy(m, l0+190, F, l)
A:
	as = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d+l+10)), 0, 1))) = b(as)
	f = l + 11
	goto a
}
func Fn63358(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, d, c, f, g, h, j, k, l, n, o, q, r, s, t i
	var w, x, y, z, A, C, D, E, F, G, H, J, K, L, N, O i
	var P, Q, R, S, T, U, V, W, X, Y i
	_ = V
	e = m.G0
	b = e - 128
	m.G0 = b
	d = l1 + 4
	if l0 == d {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 196, 4)))
	if 191 < u(c+-1) {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 4))) = c
	if c == 0 {
		goto a
	}
	base.MemoryCopy(m, l0, d, c)
a:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 236, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18695428, 4)))
	if u(g) <= u(f+-1) {
		goto e
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 240, 1))))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 241, 1))))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 242, 1))))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 243, 1))))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 244, 1))))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 245, 1))))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 246, 1))))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 247, 1))))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 248, 1))))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 249, 1))))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 250, 1))))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 251, 1))))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 252, 1))))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 253, 1))))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 254, 1))))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 255, 1))))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 256, 1))))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 257, 1))))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 258, 1))))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 259, 1))))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 260, 1))))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 261, 1))))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 262, 1))))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 263, 1))))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 264, 1))))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 265, 1))))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 266, 1))))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 267, 1))))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 268, 1))))
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 269, 1))))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 270, 1))))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 271, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+124)), 0, 4))) = U
	*I(p.Add(a, base.MemoryEA(m, v(u(b+120)), 0, 4))) = T
	*I(p.Add(a, base.MemoryEA(m, v(u(b+116)), 0, 4))) = S
	*I(p.Add(a, base.MemoryEA(m, v(u(b+112)), 0, 4))) = R
	*I(p.Add(a, base.MemoryEA(m, v(u(b+108)), 0, 4))) = Q
	*I(p.Add(a, base.MemoryEA(m, v(u(b+104)), 0, 4))) = P
	*I(p.Add(a, base.MemoryEA(m, v(u(b+100)), 0, 4))) = O
	*I(p.Add(a, base.MemoryEA(m, v(u(b+96)), 0, 4))) = N
	*I(p.Add(a, base.MemoryEA(m, v(u(b+92)), 0, 4))) = L
	*I(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 4))) = K
	*I(p.Add(a, base.MemoryEA(m, v(u(b+84)), 0, 4))) = J
	*I(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 4))) = H
	*I(p.Add(a, base.MemoryEA(m, v(u(b+76)), 0, 4))) = G
	*I(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 4))) = F
	*I(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 4))) = E
	*I(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 4))) = D
	*I(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 4))) = C
	*I(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 4))) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(b+52)), 0, 4))) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(b+44)), 0, 4))) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4))) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 4))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 4))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l
	*I(p.Add(a, v(u(b))+8)) = k
	*I(p.Add(a, v(u(b))+4)) = j
	*I(p.Add(a, u(b))) = h
	V = Fn9424(m, l0+196, 39853, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 4))) = 64
	Fn25202(m, l1+232, l0+268)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 4)))
	if Y != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+264)) = 0
c:
	m.G0 = b + 128
	return 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 4))) = 0
	goto a
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 4))) = 0
	goto c
b:
	return 0
}
func Fn63919(m *base.Module, l0 int32) int32 {
	var H u
	a := m.M
	var J, l, z, e, c, K, L, N, O, P, Q, R, S, n, A, T i
	var V, W, X, C, Y, Z, D, aa, ab, ac, d, f, o, E, ad, F i
	var G, g, h, q, j, r, s, t, ae, af, w, x, y i
	J = i(*B(p.Add(a, base.MemoryEA(m, 0, 18691457, 1))))
	if J != 1 {
		goto f
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	*I(p.Add(a, v(u(l0))+28)) = l
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	*I(p.Add(a, v(u(l0))+32)) = z
	if 14 < u(l) {
		goto f
	}
	e = l
	c = z
h:
	H++
	if H&1023 == 0 {
		base.SpinRelax()
	}
	switch e + -1 {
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
		w = e
	}
g:
	x = 1
	*I(p.Add(a, v(u(l0))+32)) = x
	y = w + x
	*I(p.Add(a, v(u(l0))+28)) = y
	if u(y) < 15 {
		e = y
		c = x
		goto h
	}
f:
	return 137
a:
	af = *I(p.Add(a, v(u(l0))+28))
	w = af
	goto g
d:
	*I(p.Add(a, v(u(l0))+40)) = r
	*I(p.Add(a, v(u(l0))+36)) = q
	*B(p.Add(a, v(u(l0))+24)) = b(s)
	*I(p.Add(a, v(u(l0))+20)) = j
	t = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	*B(p.Add(a, v(u(l0))+26)) = b(base.B2i32(t == 13))
	ae = (base.B2i32(16 < u(t)) | i(base.Ui32(i(24575))>>(uint(t&131071)%32))) & 1
	*B(p.Add(a, v(u(l0))+25)) = b(ae)
	return 0
c:
	q = e
	j = g
	r = 2
	s = h
	goto d
v:
	G = 1
	if c != G {
		goto a
	}
	g = 18700800
	h = G
	goto c
p:
	F = 1
	if c != F {
		goto a
	}
	g = 18700608
	h = F
	goto c
e:
	E = *I(p.Add(a, v(u(l0))+28))
	if f == 0 {
		w = E
		goto g
	}
	ad = *I(p.Add(a, v(u(l0))+32))
	q = E
	j = f
	r = ad + 1
	s = o
	goto d
b:
	f = d
	o = 1
	goto e
u:
	if c == 0 {
		goto a
	}
	ab = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701428), 4)))))
	if u(ab) < u(c) {
		goto a
	}
	ac = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701436), 4)))))
	d = ac + c*192 + -192
	goto b
t:
	if c == 0 {
		goto a
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(c<<2+i(k[108]))), 0, 4)))
	f = aa
	o = 0
	goto e
o:
	D = 1
	if c != D {
		goto a
	}
	g = 18700416
	h = D
	goto c
n:
	if c == 0 {
		goto a
	}
	Y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701420), 4)))))
	if u(Y) < u(c) {
		goto a
	}
	Z = *I(p.Add(a, base.MemoryEA(m, 0, 18701348, 4)))
	d = Z + c*320 + -320
	goto b
s:
	C = 1
	if c != C {
		goto a
	}
	g = 18700992
	h = C
	goto c
r:
	if c == 0 {
		goto a
	}
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701412), 4)))))
	if u(W) < u(c) {
		goto a
	}
	X = *I(p.Add(a, base.MemoryEA(m, 0, 18701344, 4)))
	d = X + c*192 + -192
	goto b
q:
	if c == 0 {
		goto a
	}
	T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701404), 4)))))
	if u(T) < u(c) {
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, 0, 18701340, 4)))
	d = V + c<<8 + -256
	goto b
m:
	n = 1
	if c == n {
		goto w
	}
	if c == 2 {
		goto x
	}
	A = 0
y:
	f = A
	o = n
	goto e
l:
	if c == 0 {
		goto a
	}
	R = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701396), 4)))))
	if u(R) < u(c) {
		goto a
	}
	S = *I(p.Add(a, base.MemoryEA(m, 0, 18701308, 4)))
	d = S + c*320 + -320
	goto b
k:
	if c == 0 {
		goto a
	}
	P = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701368), 4)))))
	if u(P) < u(c) {
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, 0, 18699172, 4)))
	d = Q + c<<8 + -256
	goto b
j:
	if c == 0 {
		goto a
	}
	N = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701360), 4)))))
	if u(N) < u(c) {
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, 0, 18699168, 4)))
	d = O + c<<8 + -256
	goto b
i:
	if c == 0 {
		goto a
	}
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701352), 4)))))
	if u(K) < u(c) {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, 0, 18699164, 4)))
	d = L + c<<8 + -256
	goto b
w:
	q = e
	j = 18700032
	r = 2
	s = n
	goto d
x:
	A = 18700224
	goto y
}
func Fn64649(m *base.Module) int32 {
	a := m.M
	var aa, ab, ac, d, ad, ae, q, af, e, ag, ah, z, ai, h, A, C i
	var D, aj, ak, E, F, al, f, am, an, G, ao, l, H, K, L, ap i
	var aq, N, O, ar, g, as, at, P, au, n, Q, R, S, av, aw, T i
	var V, ax, c, ay, az, W, aA, o, X, Y, Z, r, y, aB, aC i
	var s, aD, aE, aF, aG, t, aH, aI, aJ, aK, aL, w, aM, aN, aO, aP j
	var x, aQ, aR, aS, aT j
	_, _, _, _ = ag, am, as, ay
	aa = 0
	ab = i(*B(p.Add(a, base.MemoryEA(m, 0, 23987832, 1))))
	if ab == aa {
		ac = 0
		d = Fn64650(m, 15056628, ac)
		a = m.M
		ad = m.ExcPending
		if ad != 0 {
			return 0
		}
		*I(p.Add(a, base.MemoryEA(m, 0, 23987844, 4))) = d
		if d != 0 {
			ae = 0
			*I(p.Add(a, k[109])) = ae
			q = d + 16
			af = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
			e = q + af*144
			base.MemoryFill(m, e, i(0), i(144))
			ag = 0
			ah = *I(p.Add(a, k[110]))
			z = ah + 1
			*I(p.Add(a, k[110])) = z
			*I(p.Add(a, base.MemoryEA(m, v(u(e)), 88, 4))) = 60
			*I(p.Add(a, u(e))) = z
			ai = m.G0
			h = ai - 32
			A = h + 8
			s = 0
			*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = s
			C = h + 16
			*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = s
			D = h + 24
			*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = s
			*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = s
			aD = *J(p.Add(a, u(h)))
			*J(p.Add(a, base.MemoryEA(m, v(u(e+104)), 0, 8))) = aD
			aE = *J(p.Add(a, u(A)))
			*J(p.Add(a, base.MemoryEA(m, v(u(e+112)), 0, 8))) = aE
			aF = *J(p.Add(a, u(C)))
			*J(p.Add(a, base.MemoryEA(m, v(u(e+120)), 0, 8))) = aF
			aG = *J(p.Add(a, u(D)))
			*J(p.Add(a, base.MemoryEA(m, v(u(e+128)), 0, 8))) = aG
			aj = 0
			*I(p.Add(a, v(u(e))+32)) = aj
			*I(p.Add(a, v(u(e))+16)) = 254944
			*J(p.Add(a, v(u(e))+40)) = 34359738371
			*J(p.Add(a, v(u(e))+24)) = 2
			*J(p.Add(a, v(u(e))+8)) = 8590000128
			ak = *I(p.Add(a, v(u(d))+4))
			E = 1
			F = ak + E
			*I(p.Add(a, v(u(d))+4)) = F
			al = *I(p.Add(a, k[109]))
			*I(p.Add(a, k[109])) = al + E
			f = q + F*144
			base.MemoryFill(m, f, i(0), i(144))
			am = 0
			an = *I(p.Add(a, k[110]))
			G = an + 1
			*I(p.Add(a, k[110])) = G
			*I(p.Add(a, base.MemoryEA(m, v(u(f)), 88, 4))) = 60
			*I(p.Add(a, u(f))) = G
			ao = m.G0
			l = ao - 32
			H = l + 8
			t = 0
			*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = t
			K = l + 16
			*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = t
			L = l + 24
			*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = t
			*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = t
			aH = *J(p.Add(a, u(l)))
			*J(p.Add(a, base.MemoryEA(m, v(u(f+104)), 0, 8))) = aH
			aI = *J(p.Add(a, u(H)))
			*J(p.Add(a, base.MemoryEA(m, v(u(f+112)), 0, 8))) = aI
			aJ = *J(p.Add(a, u(K)))
			*J(p.Add(a, base.MemoryEA(m, v(u(f+120)), 0, 8))) = aJ
			aK = *J(p.Add(a, u(L)))
			*J(p.Add(a, base.MemoryEA(m, v(u(f+128)), 0, 8))) = aK
			ap = 0
			*I(p.Add(a, v(u(f))+32)) = ap
			*I(p.Add(a, v(u(f))+16)) = 254944
			*J(p.Add(a, v(u(f))+40)) = 4294967302
			*J(p.Add(a, v(u(f))+8)) = 8590000128
			aL = j(*U(p.Add(a, k[111])))
			*J(p.Add(a, v(u(f))+24)) = aL
			aq = *I(p.Add(a, v(u(d))+4))
			N = 1
			O = aq + N
			*I(p.Add(a, v(u(d))+4)) = O
			ar = *I(p.Add(a, k[109]))
			*I(p.Add(a, k[109])) = ar + N
			g = q + O*144
			base.MemoryFill(m, g, i(0), i(144))
			as = 0
			at = *I(p.Add(a, k[110]))
			P = at + 1
			*I(p.Add(a, k[110])) = P
			*I(p.Add(a, base.MemoryEA(m, v(u(g)), 88, 4))) = 60
			*I(p.Add(a, u(g))) = P
			au = m.G0
			n = au - 32
			Q = n + 8
			w = 0
			*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = w
			R = n + 16
			*J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8))) = w
			S = n + 24
			*J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8))) = w
			*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = w
			aM = *J(p.Add(a, u(n)))
			*J(p.Add(a, base.MemoryEA(m, v(u(g+104)), 0, 8))) = aM
			aN = *J(p.Add(a, u(Q)))
			*J(p.Add(a, base.MemoryEA(m, v(u(g+112)), 0, 8))) = aN
			aO = *J(p.Add(a, u(R)))
			*J(p.Add(a, base.MemoryEA(m, v(u(g+120)), 0, 8))) = aO
			aP = *J(p.Add(a, u(S)))
			*J(p.Add(a, base.MemoryEA(m, v(u(g+128)), 0, 8))) = aP
			av = 0
			*I(p.Add(a, v(u(g))+32)) = av
			*I(p.Add(a, v(u(g))+16)) = 394456
			*J(p.Add(a, v(u(g))+40)) = 17179869191
			*J(p.Add(a, v(u(g))+8)) = 8589934720
			aw = *I(p.Add(a, v(u(d))+4))
			T = 1
			V = aw + T
			*I(p.Add(a, v(u(d))+4)) = V
			ax = *I(p.Add(a, k[109]))
			*I(p.Add(a, k[109])) = ax + T
			c = q + V*144
			base.MemoryFill(m, c, i(0), i(144))
			ay = 0
			az = *I(p.Add(a, k[110]))
			W = az + 1
			*I(p.Add(a, k[110])) = W
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4))) = 60
			*I(p.Add(a, u(c))) = W
			aA = m.G0
			o = aA - 32
			X = o + 8
			x = 0
			*J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8))) = x
			Y = o + 16
			*J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8))) = x
			Z = o + 24
			*J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8))) = x
			*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = x
			aQ = *J(p.Add(a, u(o)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = aQ
			aR = *J(p.Add(a, u(X)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = aR
			aS = *J(p.Add(a, u(Y)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+120)), 0, 8))) = aS
			aT = *J(p.Add(a, u(Z)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8))) = aT
			r = 0
			*I(p.Add(a, v(u(c))+32)) = r
			*I(p.Add(a, v(u(c))+72)) = r
			*J(p.Add(a, v(u(c))+64)) = 1
			*J(p.Add(a, v(u(c))+40)) = 8589934593
			*I(p.Add(a, v(u(c))+16)) = 433493
			*J(p.Add(a, v(u(c))+24)) = 15116
			*J(p.Add(a, v(u(c))+8)) = 8589934594
			*I(p.Add(a, v(u(c))+56)) = r
			*J(p.Add(a, v(u(c))+48)) = 8657043456
			y = 1
			*B(p.Add(a, k[112])) = b(y)
			aB = *I(p.Add(a, k[109]))
			*I(p.Add(a, k[109])) = aB + y
			aC = *I(p.Add(a, v(u(d))+4))
			*I(p.Add(a, v(u(d))+4)) = aC + y
			return r
		}
		return -1
	}
	return -2
}
func Fn66114(m *base.Module, l0 int32, l1 int32) int32 {
	var y u
	a := m.M
	var af, e, ag, f, ah, F, G, z, q, r, A, H, s, K, ai, aj i
	var L, l, N, O, ak, al, c, t, C, h, g, w, P, Q, R, am i
	var D, an, k, ao, S, x, T, V, ap, W, X, Y, Z, aa, E, d i
	var aq, ar, as, at, ab, ac, n, au, ad, av, aw, o i
	var ae, ax, ay j
	_ = au
	af = m.G0
	e = af - 16
	m.G0 = e
	ag = m.G1
	f = ag + 576
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if f != ah {
		goto f
	}
	o = l0 + 28
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4))) = o
	ay = *J(p.Add(a, u(l0)))
	*J(p.Add(a, v(u(f))+8)) = ay
	m.G0 = e + 16
	return o
f:
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(20), 4)))))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	if G == 0 {
		goto g
	}
	z = 0
	q = F
	r = G
h:
	y++
	if y&8191 == 0 {
		base.SpinRelax()
	}
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q, i(8), 4)))))
	if A == 0 {
		l = z
		goto c
	}
	if u(A) < u(r) {
		goto i
	}
	H = r
j:
	s = q + 12
	K = H
k:
	y++
	if y&16383 == 0 {
		base.SpinRelax()
	}
	ai = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, s, i(0), 4)))))
	if f != ai {
		goto l
	}
	aj = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, s+r<<2, i(0), 4)))))
	l = aj
c:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	if O != 0 {
		z = l
		q = N
		r = O
		goto h
	}
	if l != 0 {
		o = l
		goto b
	}
g:
	ak = *I(p.Add(a, v(u(l0))+8))
	Fn66116(m, e+8, ak&-8, 0, l1+40)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	t = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = t
	*B(p.Add(a, v(u(c))+48)) = b(t)
	*I(p.Add(a, v(u(c))+44)) = l0
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	*I(p.Add(a, v(u(c))+40)) = C
	*I(p.Add(a, v(u(c))+36)) = t
	ae = 0
	*J(p.Add(a, v(u(c))+24)) = ae
	*I(p.Add(a, v(u(c))+8)) = C
	*J(p.Add(a, u(c))) = ae
	*I(p.Add(a, v(u(c))+16)) = c + 56
	*I(p.Add(a, v(u(c))+20)) = c + C&-8
	*I(p.Add(a, v(u(c))+32)) = c
	h = c + 16
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(20), 4)))))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if w == t {
		goto d
	}
	P = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(8), 4))), base.Ui32(i(1))))
	if u(w) <= u(P) {
		goto m
	}
	Q = 2
	R = g + P<<(uint(Q)%32)
	am = 12
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, R, i(12), 4))), u(f))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, R+w<<(uint(Q)%32)+am, i(0), 4))), u(h))
	o = h
	goto b
i:
	H = A
	goto j
n:
	l = z
	goto c
l:
	L = K + -1
	if L != 0 {
		s = s + 4
		K = L
		goto k
	}
	goto n
a:
	return 0
d:
	D = l0 + 16
	Fn66449(m, D)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	k = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(20), 4)))))
	if k != g {
		goto o
	}
	ao = *I(p.Add(a, v(u(g))+4))
	W = ao
	X = g
p:
	Y = W<<5 + 48
	Z = 4096
	if u(Y) < u(Z) {
		goto q
	}
	aa = Z
r:
	E = aa + -12
	d = Fn9012(m, E|12)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = 1
	*I(p.Add(a, u(d))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4))) = f
	ab = i(u(E) >> 3)
	*I(p.Add(a, v(u(d))+4)) = ab
	if 7 < u(E) {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4))) = h
e:
	*I(p.Add(a, u(d))) = X
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(20), 4))), u(d))
u:
	Fn66458(m, D)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto v
	}
	o = h
	goto b
m:
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(8), 4))), u(w))
	goto d
o:
	S = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, k, i(8), 4))), base.Ui32(i(1))))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if !(u(x) <= u(S)) {
		T = 2
		V = k + S<<(uint(T)%32)
		ap = 12
		atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, V, i(12), 4))), u(f))
		atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, V+x<<(uint(T)%32)+ap, i(0), 4))), u(h))
		goto u
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, k, i(8), 4))), u(x))
	W = x
	X = k
	goto p
s:
	ar = i(m.ExcTag)
	ax = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	Fn66458(m, D)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto w
	}
	{
		m.ExcTag = u(ar)
		m.ExcVals[0] = v(ax)
		m.ExcPending = 1
	}
	goto a
q:
	aa = Y
	goto r
w:
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ac = ab << 2
	n = ac + -4
	au = base.B2i32(n == 0)
	if n == 0 {
		goto x
	}
	base.MemoryFill(m, d+16, i(0), n)
x:
	ad = d + ac
	*I(p.Add(a, base.MemoryEA(m, v(u(ad+12)), 0, 4))) = h
	if n == 0 {
		goto e
	}
	base.MemoryFill(m, ad+16, i(0), n)
	goto e
v:
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn66206(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int64) int32 {
	a := m.M
	var ap, b, G, aq, ar, as, c, q, r, at, au, K, L, N, av, O i
	var aw, ax, P, ay, az, aA, d, aB, aC, s, aD, t, aE, aF, aG, aH i
	var g, Q, R, T, U, h, w, V, W, x, X, Y, Z, k, aI, aa i
	var ab, y, z, ac, aJ, ad, ae, af, aK, aL, A, e, C, aM, D, aN i
	var aO, ag, l, aP, ah, aQ, aR, E, aS, n, aT, o, aU, ai, aV, aj i
	var aW, aX, F, ak, al, aY, am, an, aZ, f i
	var ao, a0 j
	_, _ = aI, aU
	ap = m.G0
	b = ap - 32
	m.G0 = b
	G = base.I32_wrap_i64(l3)
	if G&7 == 2 {
		goto g
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 32, 4)))
	ar = m.T0[aq].(func(*base.Module, i, i, i, j, i, j) i)(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	f = ar
b:
	m.G0 = b + 32
	return f
g:
	c = l4 + base.I32_wrap_i64(j(v(l3)>>32))
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 10, 2))))
	r = q & 48
	if r != 32 {
		goto h
	}
	at = Fn66171(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	au = m.ExcPending
	if au == 0 {
		f = at
		goto b
	}
a:
	return 0
h:
	K = q & 448
	if r == 48 {
		goto i
	}
	if r != 16 {
		goto j
	}
	L = *I(p.Add(a, v(u(c))+4))
	N = l0 + i(u(L)>>3)&536870908
	av = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	*I(p.Add(a, u(N))) = i(j(i(1)<<(uint(L)%32)) | j(av))
j:
	O = Fn66153(m, l0, l4)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if K != 0 {
		goto k
	}
	ax = *I(p.Add(a, u(c)))
	e = O + ax
e:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if C&1 == 0 {
		D = C
		goto l
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(C&-2)), 0, 4)))
	D = aM
l:
	if D == 0 {
		goto m
	}
	aN = Fn66131(m, l2, l1, e, D)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	E = aN
n:
	if E == 0 {
		goto c
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	n = aS & -4
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	aU = base.B2i32(o < 0)
	if o < 0 {
		goto o
	}
	ai = o
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = ai
	aV = *I(p.Add(a, u(n)))
	if o < 0 {
		goto q
	}
	aj = n
r:
	*I(p.Add(a, v(u(b))+16)) = aj
	a0 = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(b))+8)) = a0
	aW = Fn66170(m, b+8, l4, c, q&1536)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		goto c
	}
	F = E
s:
	ak = i(*H(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 2))))
	if ak == 0 {
		f = F
		goto b
	}
	al = l0 + ak
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	*I(p.Add(a, u(al))) = aY | base.I32_wrap_i64(l5)
	f = F
	goto b
c:
	am = i(*H(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 2))))
	if am == 0 {
		goto t
	}
	an = l0 + am
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	*I(p.Add(a, u(an))) = aZ | base.I32_wrap_i64(l5)
t:
	f = 0
	goto b
u:
	aL = *I(p.Add(a, u(c)))
	A = az + aL
	if P == 0 {
		e = A
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = 23988312
	e = A
	goto e
d:
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	R = Q & 255
	if Q < 0 {
		goto v
	}
	ad = l1 + 1
	ae = R
w:
	af = Fn66200(m, l2, ad, ae, g)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if af != 0 {
		F = af
		goto s
	}
	goto c
k:
	aH = *I(p.Add(a, u(c)))
	g = O + aH
	goto d
i:
	P = Fn66152(m, l4, c, i(u(G)>>3), l0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = Fn66153(m, l0, l4)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if K == 0 {
		goto u
	}
	if P == 0 {
		goto x
	}
	d = Fn9012(m, 16)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	ao = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = ao
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = ao
	aC = *I(p.Add(a, u(c)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+aC)), 0, 4))) = d
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if s&1 == 0 {
		t = s
		goto y
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(s&-2)), 0, 4)))
	t = aD
y:
	if t == 0 {
		g = d
		goto d
	}
	Fn66124(m, t, d, 28826)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	g = d
	goto d
x:
	aF = *I(p.Add(a, u(c)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l0+aF)), 0, 4)))
	g = aG
	goto d
v:
	T = b + 24
	U = R
	h = l1 + 2
	w = 7
z:
	V = -1
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(h+V)), 0, 1))))
	x = i(j((W&255+V)<<(uint(w)%32)) + j(U))
	if 0 <= W {
		y = x
		z = h
		goto f
	}
	X = w + 7
	if X != 28 {
		U = x
		h = h + 1
		w = X
		goto z
	}
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))))
	if u(Y) <= 7 {
		goto A
	}
	Z = 0
	y = Z
	z = Z
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4))) = y
	*I(p.Add(a, u(T))) = z
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if ac == 0 {
		goto c
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	ad = ac
	ae = aJ
	goto w
A:
	k = x + Y<<28 + -268435456
	aI = base.B2i32(2147483631 < u(k))
	if 2147483631 < u(k) {
		goto B
	}
	aa = k
C:
	if 2147483631 < u(k) {
		goto D
	}
	ab = l1 + 5
E:
	y = aa
	z = ab
	goto f
B:
	aa = 0
	goto C
D:
	ab = 0
	goto E
m:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if ag&2 == 0 {
		goto F
	}
	ah = ag & -4
G:
	aQ = Fn66299(m, ah, l1, l2)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	E = aQ
	goto n
F:
	l = Fn9012(m, 12)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l+8)), 0, 4))) = 0
	*I(p.Add(a, u(e))) = l | 2
	ah = l
	goto G
o:
	ai = aT
	goto p
q:
	aj = aV
	goto r
}
