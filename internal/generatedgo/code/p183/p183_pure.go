package p183

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p182"
	"sync/atomic"
	p "unsafe"
)

func Fn240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) {
	a := m.M
	var T, q, g, r, s, F, G, U, V, H, K, L, N, e, c, b i
	var d, f, h, W, X, Y, Z, aa, ab, ac, ad, ae, af, O, k, ag i
	var ah, ai, t, w, aj, ak, al, P, l, am, an, ao, x, y, ap, aq i
	var ar, n, Q, as, at, au, z, A, av, aw, ax, o, R, ay, az, aA i
	var C, D, aB, aC, j, aD, aE, aF, aG, S, E, aH, aI i
	T = m.G0
	q = 16
	g = T - q
	m.G0 = g
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l9)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l10)), 0, 4)))
	*I(p.Add(a, v(u(g))+8)) = s
	if l7 == 3 {
		goto d
	}
	F = 12
e:
	if l7 == 6 {
		goto f
	}
	G = F
g:
	U = base.B2i32(l7 != 3)
	V = base.B2i32(l7 != 6)
	H = U & V
	if H != 0 {
		goto h
	}
	K = s
i:
	if H != 0 {
		goto j
	}
	L = r
k:
	N = l6 & 31
	c = 0
	d = K
	e = c
	b = d
a:
	if e == L {
		goto b
	}
	if b == 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b+G)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if l8 < 0 {
		goto l
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 56, 4)))
	if l8 != W {
		c = b
		d = f
		e = c
		b = d
		goto a
	}
c:
	switch l7 + -1 {
	case 0:
		goto m
	default:
	case 3:
		goto n
	}
	if l7 != 3 {
		goto o
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if ar == 0 {
		c = b
		d = f
		e = c
		b = d
		goto a
	}
	n = g + 12
	Q = g + 8
	as = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if b == as {
		goto p
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if b != at {
		goto q
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	*I(p.Add(a, u(Q))) = au
q:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	A = *I(p.Add(a, v(u(b))+12))
	if A == 0 {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 4))) = z
r:
	if z == 0 {
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4))) = A
s:
	av = *I(p.Add(a, u(n)))
	*I(p.Add(a, base.MemoryEA(m, v(u(av)), 16, 4))) = b
	aw = *I(p.Add(a, u(n)))
	*I(p.Add(a, v(u(b))+16)) = 0
	*I(p.Add(a, v(u(b))+12)) = aw
	*I(p.Add(a, u(n))) = b
p:
	*I(p.Add(a, v(u(b))+4)) = 0
	c = b
	d = f
	e = c
	b = d
	goto a
d:
	F = q
	goto e
f:
	G = q
	goto g
h:
	K = r
	goto i
j:
	L = s
	goto k
b:
	aH = *I(p.Add(a, v(u(g))+12))
	*I(p.Add(a, u(l9))) = aH
	aI = *I(p.Add(a, v(u(g))+8))
	*I(p.Add(a, u(l10))) = aI
	m.G0 = g + 16
	return
l:
	if l0 == 0 {
		goto t
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	if l0 != X {
		c = b
		d = f
		e = c
		b = d
		goto a
	}
t:
	if l1 == 0 {
		goto u
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	if Y&l1 == 0 {
		c = b
		d = f
		e = c
		b = d
		goto a
	}
u:
	if l2 == 0 {
		goto v
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	if Z&l2 == 0 {
		c = b
		d = f
		e = c
		b = d
		goto a
	}
v:
	if l3 == 0 {
		goto w
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4)))
	if aa&l3 == 0 {
		c = b
		d = f
		e = c
		b = d
		goto a
	}
w:
	if l4 == 0 {
		goto x
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 4)))
	if ab&l4 == 0 {
		c = b
		d = f
		e = c
		b = d
		goto a
	}
x:
	if l5 == 0 {
		goto y
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 4)))
	if l5 != ac {
		c = b
		d = f
		e = c
		b = d
		goto a
	}
y:
	if N == 0 {
		goto z
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 48, 4)))
	if ad&N == 0 {
		c = b
		d = f
		e = c
		b = d
		goto a
	}
z:
	if u(l6) < 32 {
		goto c
	}
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 48, 1))))
	if ae&32 == 0 {
		c = b
		d = f
		e = c
		b = d
		goto a
	}
	goto c
n:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if al == 0 {
		c = b
		d = f
		e = c
		b = d
		goto a
	}
	P = g + 12
	l = g + 8
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if b == am {
		goto A
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if b != an {
		goto B
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, u(P))) = ao
B:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if y == 0 {
		goto C
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4))) = x
C:
	if x == 0 {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4))) = y
D:
	ap = *I(p.Add(a, u(l)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 12, 4))) = b
	aq = *I(p.Add(a, u(l)))
	*I(p.Add(a, v(u(b))+12)) = 0
	*I(p.Add(a, v(u(b))+16)) = aq
	*I(p.Add(a, u(l))) = b
A:
	c = b
	d = f
	e = c
	b = d
	goto a
m:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if af != 0 {
		c = b
		d = f
		e = c
		b = d
		goto a
	}
	O = g + 12
	k = g + 8
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if b == ag {
		goto E
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if b != ah {
		goto F
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, u(O))) = ai
F:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if w == 0 {
		goto G
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4))) = t
G:
	if t == 0 {
		goto H
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4))) = w
H:
	aj = *I(p.Add(a, u(k)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 12, 4))) = b
	ak = *I(p.Add(a, u(k)))
	*I(p.Add(a, v(u(b))+12)) = 0
	*I(p.Add(a, v(u(b))+16)) = ak
	*I(p.Add(a, u(k))) = b
E:
	*I(p.Add(a, v(u(b))+4)) = 1
	c = b
	d = f
	e = c
	b = d
	goto a
o:
	if l7 != 6 {
		goto I
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if ax == 0 {
		c = b
		d = f
		e = c
		b = d
		goto a
	}
	o = g + 12
	R = g + 8
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if b == ay {
		goto J
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if b != az {
		goto K
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	*I(p.Add(a, u(R))) = aA
K:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	D = *I(p.Add(a, v(u(b))+12))
	if D == 0 {
		goto L
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 16, 4))) = C
L:
	if C == 0 {
		goto M
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 4))) = D
M:
	aB = *I(p.Add(a, u(o)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aB)), 16, 4))) = b
	aC = *I(p.Add(a, u(o)))
	*I(p.Add(a, v(u(b))+16)) = 0
	*I(p.Add(a, v(u(b))+12)) = aC
	*I(p.Add(a, u(o))) = b
J:
	c = b
	d = f
	e = c
	b = d
	goto a
I:
	if l7 != 2 {
		c = b
		d = f
		e = c
		b = d
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	aD = *I(p.Add(a, v(u(g))+12))
	if aD != b {
		goto N
	}
	*I(p.Add(a, v(u(g))+12)) = j
O:
	aF = *I(p.Add(a, v(u(g))+8))
	if aF != b {
		goto P
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	*I(p.Add(a, v(u(g))+8)) = aG
P:
	S = 0
	*I(p.Add(a, v(u(b))+4)) = S
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if j == S {
		goto Q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 4))) = E
Q:
	if E == 0 {
		goto R
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4))) = j
R:
	*J(p.Add(a, v(u(b))+12)) = 0
	c = b
	d = f
	e = c
	b = d
	goto a
N:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aE)), 12, 4))) = j
	goto O
}
func Fn758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, X, b, E, Y, Z, aa, F, ab, ac, ad, ae, af, G, ag, ah i
	var ai, aj, d, ak, al, J, K, am, an, ao, e, ap, aq, ar, as, at i
	var au, L, N, j, n, o, f, g, av, aw, q, ax, O, k, ay, P i
	var r, az, aA, aB, Q, s, l, aC, t, R, aD, S, w, aE, aF, aG i
	var x, T, aH, aI, aJ, aK, aL, aM, y, z, aN, aO, aP, aQ, aR, aS i
	var U, aT, aU, A, aV, V, aW, aX, aY, W, aZ, a0, a1, C, a2, a3 i
	var a4, D, a5, c i
	h = 0
	X = m.G0
	b = X - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = h
	*I(p.Add(a, v(u(b))+24)) = h
	E = Fn933(m, l0, b+20, b+16, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if E == 0 {
		goto h
	}
	Fn2571(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn2573(m, 522350, 224, 122882)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	F = 0
	Fn863(m, l0, 80, E, F, F)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	c = h
b:
	m.G0 = b + 32
	return c
h:
	ac = *I(p.Add(a, v(u(b))+20))
	ad = *I(p.Add(a, v(u(b))+16))
	ae = Fn757(m, l0, ac, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto i
	}
	G = 2
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 116, 4)))
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 40, 1))))
	if ai&8 != 0 {
		c = G
		goto b
	}
	aj = *I(p.Add(a, v(u(b))+16))
	if aj < 772 {
		c = G
		goto b
	}
i:
	d = b + 28
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 4)))
	al = i(*H(p.Add(a, base.MemoryEA(m, v(u(ak)), 18, 2))))
	switch al & 3 {
	default:
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2132, 4)))
	if J != 0 {
		goto m
	}
	K = *I(p.Add(a, v(u(l0))+4))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 392, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = am
	an = *I(p.Add(a, v(u(K))+388))
	e = an
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = e
	ap = Fn3788(m, l1, 10, 2)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto d
	}
	ar = Fn3774(m, l1, 2)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto d
	}
	at = Fn3774(m, l1, 2)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto d
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if L != 0 {
		goto n
	}
	N = 0
o:
	if N == 0 {
		goto d
	}
	j = 0
	n = j
	o = j
	f = j
	g = j
p:
	av = *I(p.Add(a, v(u(b))+24))
	if u(av) <= u(n) {
		goto q
	}
	aw = *I(p.Add(a, v(u(b))+28))
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(aw+o)), 0, 2))))
	ax = *I(p.Add(a, v(u(b))+20))
	O = *I(p.Add(a, v(u(b))+16))
	k = b + 12
	ay = *I(p.Add(a, v(u(l0))+4))
	P = Fn495(m, ay, q)
	a = m.M
	if k == 0 {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = 0
r:
	if P != 0 {
		goto s
	}
	T = 0
t:
	if T == 0 {
		y = f
		z = g
		goto f
	}
	aH = Fn502(m, l0, q, 131076)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		y = f
		z = g
		goto f
	}
	aJ = Fn3788(m, l1, base.I64_extend_i32_u(q), 2)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		goto u
	}
	aL = *I(p.Add(a, v(u(b))+12))
	aM = *I(p.Add(a, v(u(b))+16))
	y = f + base.B2i32(aL != 0)&base.B2i32(aM == 772)
	z = g + 1
f:
	n = n + 1
	o = o + 2
	f = y
	g = z
	goto p
a:
	return 0
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9370446
	e = 1
	goto c
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9370444
	e = 1
	goto c
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9370444
	e = 2
	goto c
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = J
	ao = *I(p.Add(a, v(u(l0))+2128))
	e = ao
	goto c
u:
	Fn2571(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Fn2573(m, 522350, 257, 122882)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	D = 0
	Fn863(m, l0, 80, 786691, D, D)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	c = D
	goto b
d:
	Fn2571(m)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn2573(m, 522350, 246, 122882)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	C = 0
	Fn863(m, l0, 80, 786691, C, C)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	c = C
	goto b
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 16, 4))) = 1
	N = 1
	goto o
q:
	aN = Fn3775(m, l1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		goto v
	}
	aP = Fn3775(m, l1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 0 {
		goto w
	}
v:
	Fn2571(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if g != 0 {
		goto x
	}
	Fn2573(m, 522350, 267, 122882)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	U = 0
	Fn863(m, l0, 80, 295, 284353, U)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	c = U
	goto b
s:
	r = 0
	az = *I(p.Add(a, v(u(l0))+12))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 116, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 40, 4)))
	Q = P + aB&8
	s = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 20, 4)))
	if s < r {
		x = r
		goto g
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 24, 4)))
	if l < 0 {
		x = r
		goto g
	}
	if l != 0 {
		goto y
	}
	t = 1
z:
	if s == 0 {
		w = t
		goto A
	}
	R = 0
	aD = Fn934(m, l0, O, s)
	a = m.M
	if aD < R {
		goto B
	}
	S = t
C:
	w = S
A:
	aE = *I(p.Add(a, v(u(l0))+12))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 116, 4)))
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(aF)), 40, 1))))
	if aG&8 != 0 {
		goto e
	}
	if k == 0 {
		goto e
	}
	if O != 772 {
		goto e
	}
	if w == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = base.B2i32(u(l+-772) < 4294966525)
e:
	x = 1 & w
g:
	T = x
	goto t
y:
	aC = Fn934(m, l0, ax, l)
	a = m.M
	t = base.B2i32(aC < 1)
	goto z
B:
	S = R
	goto C
w:
	V = 1
	if f != 0 {
		c = V
		goto b
	}
	aW = *I(p.Add(a, v(u(b))+16))
	if aW != 772 {
		c = V
		goto b
	}
	Fn2571(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Fn2573(m, 522350, 275, 122882)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	W = 0
	Fn863(m, l0, 80, 295, 284353, W)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	c = W
	goto b
x:
	Fn2573(m, 522350, 270, 122882)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	A = 0
	Fn863(m, l0, 80, 786691, A, A)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	c = A
	goto b
}
func Fn797(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var F, c, o, f, q, g, h, G, d, J, b, k, K, L, N, O i
	var e, P, l, n, Q, R, S, r, T, U, V, W, s, X, Y, Z i
	var aa, ab, t, ac, ad, ae, af, ag, w, ah, ai, aj, ak, al, am, an i
	var x, ao, y, z, A, ap, aq, ar, as, at, au, av, C, aw, D, E i
	var ax, ay, az, aA, aB i
	var aC j
	F = m.G0
	c = F - 16
	m.G0 = c
	o = l1 & 128
	f = l1 & 32768
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 4)))
	g = 24
	h = 0
k:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 72, 4)))
	if u(G) <= u(h) {
		D = 1
		goto f
	}
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = d
	*I(p.Add(a, v(u(c))+4)) = d
	J = *I(p.Add(a, v(u(q))+68))
	b = J + g
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b+-16)), 0, 4)))
	if l1&k == d {
		e = d
		goto d
	}
	K = Fn714(m, l0, k, l1)
	a = m.M
	if K == 0 {
		e = d
		goto d
	}
	if k&32 == 0 {
		goto g
	}
	if l1&128 == 0 {
		goto g
	}
	if l5 < 772 {
		e = d
		goto d
	}
	L = *I(p.Add(a, v(u(l0))+12))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 116, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 40, 4)))
	if O&8 != 0 {
		e = d
		goto d
	}
g:
	e = 1
d:
	if e == 0 {
		goto c
	}
	if l1&73472 == 0 {
		goto l
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 1))))
	if P&1 == 0 {
		goto c
	}
l:
	l = b + -24
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b+-8)), 0, 4)))
	if o != 0 {
		goto m
	}
	if n != 0 {
		goto h
	}
c:
	g = g + 36
	h = h + 1
	goto k
i:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b+-4)), 0, 4)))
	if E == 0 {
		goto c
	}
	ax = *I(p.Add(a, v(u(l0))+32))
	ay = i(*H(p.Add(a, u(l))))
	az = *I(p.Add(a, v(u(c))+8))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	m.T0[E].(func(*base.Module, i, i, i, i, i))(m, ax, ay, l1, az, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto c
n:
	*I(p.Add(a, u(y))) = z | 2
	goto i
f:
	m.G0 = c + 16
	return D
b:
	D = 0
	goto f
j:
	aC = j(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 2))))
	Y = Fn3788(m, l2, aC, 2)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto e
	}
	aa = Fn3774(m, l2, 2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto e
	}
	t = *I(p.Add(a, v(u(c))+4))
	if t == 0 {
		goto o
	}
	ac = *I(p.Add(a, v(u(c))+8))
	ad = Fn3792(m, l2, ac, t)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto e
	}
o:
	af = Fn3775(m, l2)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto p
	}
e:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b+-4)), 0, 4)))
	if w == 0 {
		goto q
	}
	ah = *I(p.Add(a, v(u(l0))+32))
	ai = i(*H(p.Add(a, base.MemoryEA(m, v(u(b+-24)), 0, 2))))
	aj = *I(p.Add(a, v(u(c))+8))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	m.T0[w].(func(*base.Module, i, i, i, i, i))(m, ah, ai, l1, aj, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
q:
	if f != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn2573(m, 522018, 226, 487577)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	x = 0
	Fn863(m, l0, 80, 786691, x, x)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
h:
	Q = *I(p.Add(a, v(u(l0))+32))
	R = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 2))))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	r = m.T0[n].(func(*base.Module, i, i, i, i, i, i, i, i, i) i)(m, Q, R, l1, c+8, c+4, l3, l4, c+12, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if -1 < r {
		goto r
	}
	if f != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn2573(m, 522018, 211, 487577)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	s = 0
	Fn863(m, l0, W, 234, s, s)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
m:
	if n == 0 {
		goto j
	}
	goto h
r:
	if r == 0 {
		goto c
	}
	goto j
a:
	return 0
p:
	if o == 0 {
		goto i
	}
	y = b + -12
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if z&2 == 0 {
		goto n
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b+-4)), 0, 4)))
	if A == 0 {
		goto s
	}
	ap = *I(p.Add(a, v(u(l0))+32))
	aq = i(*H(p.Add(a, base.MemoryEA(m, v(u(b+-24)), 0, 2))))
	ar = *I(p.Add(a, v(u(c))+8))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	m.T0[A].(func(*base.Module, i, i, i, i, i))(m, ap, aq, l1, ar, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
s:
	if f != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn2573(m, 522018, 238, 487577)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	C = 0
	Fn863(m, l0, 80, 786691, C, C)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1714(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, ae, x, b8, aW, aX, aY, N, g, af, ag, aZ, b9, ah, ca, cb i
	var cc, a0, a1, cd, ce, cf, ai, cg, ch, a2, ci, h, aj, y, cj, a3 i
	var a4, a5, O, k, ak, al, a6, ck, am, cl, cm, cn, a7, a8, co, cp i
	var cq, an, cr, cs, a9, ct, z, A, ao, C, cu, ba, bb, bc, P, l i
	var ap, aq, bd, cv, ar, cw, cx, cy, be, bf, cz, cA, cB, as, cC, cD i
	var bg, cE, at, cF, n, cG, au, bh, bi, cH, d, bj, bk, cI, c, cJ i
	var bl, D, av, E, cK, bm, bn, bo, Q, o, aw, ax, bp, cL, ay, cM i
	var cN, cO, bq, br, cP, cQ, cR, b, az, aA, R, cS, bs, S, cT, bt i
	var bu, aB, bv, e, q, cU, aC, F, cV, bw, bx, by, T, r, aD, aE i
	var bz, cW, aF, cX, cY, cZ, bA, bB, c0, c1, c2, aG, c3, c4, c5, c6 i
	var G, aH, H, c7, bC, bD, bE, U, s, aI, aJ, bF, c8, aK, c9, da i
	var db, bG, bH, dc, dd, de, V, W, aL, bI, bJ, aM, df, dg, bK, dh i
	var di, bL, bM, dj, dk, dl, bN, bO, dm, dn, bP, do, bQ, dp, dq, dr i
	var J, aN, K, ds, bR, bS, bT, X, t, aO, aP, bU, dt, aQ, du, dv i
	var dw, bV, bW, dx, dy, dz, aR, dA, dB, dC, dD, bX, dE, f, Y, aS i
	var dF, dG, bY, dH, dI, dJ, aT, bZ, dK, dL, dM i
	var b0, Z, aU, aa, b1, aV, b2, L, ab, b3, b4, b5, ac, ad, b6, b7 j
	var dN j
	_, _, _, _, _, _, _, _, _ = b9, ck, cv, cL, cS, cT, cW, c8, dt
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	x = ae + -1
	b8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 1))))
	if b8&4 == 0 {
		goto o
	}
	aW = *I(p.Add(a, v(u(w))+8))
	aX = 0
	if aX < aW {
		goto p
	}
	aY = aX
q:
	N = 0
	g = N
	af = N
	ag = N
	aZ = N
r:
	if aY == g {
		goto s
	}
	b9 = base.B2i32(x == g)
	if x == g {
		goto t
	}
	ah = aZ
u:
	ca = *I(p.Add(a, u(w)))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ca+af)), 0, 4)))
	cc = Fn1357(m, cb)
	a = m.M
	if x == g {
		goto v
	}
	a0 = 0
w:
	g = g + 1
	af = af + 4
	ag = (ah^-1)&32 + ag + a0
	aZ = ah
	goto r
x:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if h == 0 {
		goto l
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	y = aj + -1
	cj = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 1))))
	if cj&4 == 0 {
		goto y
	}
	a3 = *I(p.Add(a, v(u(h))+8))
	a4 = 0
	if a4 < a3 {
		goto z
	}
	a5 = a4
A:
	O = 0
	k = O
	ak = O
	al = O
	a6 = O
B:
	if a5 == k {
		goto C
	}
	ck = base.B2i32(y == k)
	if y == k {
		goto D
	}
	am = a6
E:
	cl = *I(p.Add(a, u(h)))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(cl+ak)), 0, 4)))
	cn = Fn1357(m, cm)
	a = m.M
	if y == k {
		goto F
	}
	a7 = 0
G:
	k = k + 1
	ak = ak + 4
	al = (am^-1)&32 + al + a7
	a6 = am
	goto B
e:
	if ai < 10001 {
		goto x
	}
	Fn2571(m)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	Fn2573(m, 520658, 277, 27760)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	a2 = 0
	Fn2574(m, 5, 103, a2, a2)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	return 0
o:
	if ae != 0 {
		goto H
	}
	ai = 0
	goto e
p:
	aY = aW
	goto q
s:
	if ae != 0 {
		goto I
	}
	a1 = 0
J:
	ai = a1
	goto e
t:
	ah = -1
	goto u
v:
	a0 = cc
	goto w
I:
	a1 = ag
	goto J
H:
	cd = *I(p.Add(a, u(w)))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(cd+x<<2)), 0, 4)))
	cf = Fn1357(m, ce)
	a = m.M
	ai = cf + x<<5
	goto e
a:
	return 0
l:
	z = l0 + 8
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	C = ao + -1
	cu = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 1))))
	if cu&4 == 0 {
		goto K
	}
	ba = *I(p.Add(a, v(u(A))+8))
	bb = 0
	if bb < ba {
		goto L
	}
	bc = bb
M:
	P = 0
	l = P
	ap = P
	aq = P
	bd = P
N:
	if bc == l {
		goto O
	}
	cv = base.B2i32(C == l)
	if C == l {
		goto P
	}
	ar = bd
Q:
	cw = *I(p.Add(a, u(A)))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(cw+ap)), 0, 4)))
	cy = Fn1357(m, cx)
	a = m.M
	if C == l {
		goto R
	}
	be = 0
S:
	l = l + 1
	ap = ap + 4
	aq = (ar^-1)&32 + aq + be
	bd = ar
	goto N
f:
	if an < 10001 {
		goto l
	}
	Fn2571(m)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	Fn2573(m, 520658, 283, 27760)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	a9 = 0
	Fn2574(m, 5, 130, a9, a9)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	return 0
y:
	if aj != 0 {
		goto T
	}
	an = 0
	goto f
z:
	a5 = a3
	goto A
C:
	if aj != 0 {
		goto U
	}
	a8 = 0
V:
	an = a8
	goto f
D:
	am = -1
	goto E
F:
	a7 = cn
	goto G
U:
	a8 = al
	goto V
T:
	co = *I(p.Add(a, u(h)))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(co+y<<2)), 0, 4)))
	cq = Fn1357(m, cp)
	a = m.M
	an = cq + y<<5
	goto f
W:
	at = 0
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	n = Fn1416(m, cF)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if n == 0 {
		Y = at
		aS = at
		goto m
	}
	au = *I(p.Add(a, v(u(l0))+72))
	if au != 0 {
		d = au
		goto X
	}
	bh = 0
	bi = Fn1366(m)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if bi == 0 {
		Y = bh
		aS = bh
		goto m
	}
	d = bi
X:
	bj = *I(p.Add(a, v(u(l0))+68))
	if bj != 0 {
		c = bj
		goto n
	}
	bk = Fn1365(m)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if bk != 0 {
		c = bk
		goto n
	}
	f = 0
b:
	Y = f
	aS = d
m:
	Fn2571(m)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	Fn2573(m, 520658, 380, 27760)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	bY = 0
	Fn2574(m, 5, 524291, bY, bY)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	dI = *I(p.Add(a, v(u(l0))+68))
	if Y == dI {
		goto Y
	}
	Fn1363(m, Y)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
Y:
	aT = aS
	bZ = at
Z:
	dK = *I(p.Add(a, v(u(l0))+72))
	if aT == dK {
		goto aa
	}
	Fn1363(m, aT)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
aa:
	Fn1420(m, n)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	return bZ
g:
	if 511 < as {
		goto W
	}
	Fn2571(m)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	Fn2573(m, 520658, 288, 27760)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	bg = 0
	Fn2574(m, 5, 126, bg, bg)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	return 0
K:
	if ao != 0 {
		goto ab
	}
	as = 0
	goto g
L:
	bc = ba
	goto M
O:
	if ao != 0 {
		goto ac
	}
	bf = 0
ad:
	as = bf
	goto g
P:
	ar = -1
	goto Q
R:
	be = cy
	goto S
ac:
	bf = aq
	goto ad
ab:
	cz = *I(p.Add(a, u(A)))
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(cz+C<<2)), 0, 4)))
	cB = Fn1357(m, cA)
	a = m.M
	as = cB + C<<5
	goto g
n:
	if au != 0 {
		goto d
	}
	if l0 != 0 {
		goto ae
	}
	bl = 0
af:
	if bl == 0 {
		goto ag
	}
	D = *I(p.Add(a, v(u(l0))+8))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	E = av + -1
	cK = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 16, 1))))
	if cK&4 == 0 {
		goto ah
	}
	bm = *I(p.Add(a, v(u(D))+8))
	bn = 0
	if bn < bm {
		goto ai
	}
	bo = bn
aj:
	Q = 0
	o = Q
	aw = Q
	ax = Q
	bp = Q
ak:
	if bo == o {
		goto al
	}
	cL = base.B2i32(E == o)
	if E == o {
		goto am
	}
	ay = bp
an:
	cM = *I(p.Add(a, u(D)))
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(cM+aw)), 0, 4)))
	cO = Fn1357(m, cN)
	a = m.M
	if E == o {
		goto ao
	}
	bq = 0
ap:
	o = o + 1
	aw = aw + 4
	ax = (ay^-1)&32 + ax + bq
	bp = ay
	goto ak
d:
	dC = Fn1711(m, n, l0, d, c)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	if dC == 0 {
		f = c
		goto b
	}
	*I(p.Add(a, v(u(l0))+72)) = d
	*I(p.Add(a, v(u(l0))+68)) = c
	bX = 1
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	*I(p.Add(a, v(u(l0))+112)) = dE + bX
	aT = d
	bZ = bX
	goto Z
ag:
	c6 = *I(p.Add(a, v(u(l0))+12))
	if c6 != 0 {
		goto aq
	}
	G = *I(p.Add(a, v(u(l0))+8))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	H = aH + -1
	c7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 16, 1))))
	if c7&4 == 0 {
		goto ar
	}
	bC = *I(p.Add(a, v(u(G))+8))
	bD = 0
	if bD < bC {
		goto as
	}
	bE = bD
at:
	U = 0
	s = U
	aI = U
	aJ = U
	bF = U
au:
	if bE == s {
		goto av
	}
	c8 = base.B2i32(H == s)
	if H == s {
		goto aw
	}
	aK = bF
ax:
	c9 = *I(p.Add(a, u(G)))
	da = *I(p.Add(a, base.MemoryEA(m, v(u(c9+aI)), 0, 4)))
	db = Fn1357(m, da)
	a = m.M
	if H == s {
		goto ay
	}
	bG = 0
az:
	s = s + 1
	aI = aI + 4
	aJ = (aK^-1)&32 + aJ + bG
	bF = aK
	goto au
ae:
	cJ = *I(p.Add(a, v(u(l0))+36))
	bl = cJ
	goto af
h:
	if b != 2048 {
		goto aA
	}
	e = 112
c:
	q = *I(p.Add(a, v(u(l0))+12))
	if q == 0 {
		f = c
		goto b
	}
	cU = *I(p.Add(a, v(u(l0))+64))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	F = aC + -1
	cV = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 1))))
	if cV&4 == 0 {
		goto aB
	}
	bw = *I(p.Add(a, v(u(q))+8))
	bx = 0
	if bx < bw {
		goto aC
	}
	by = bx
aD:
	T = 0
	r = T
	aD = T
	aE = T
	bz = T
aE:
	if by == r {
		goto aF
	}
	cW = base.B2i32(F == r)
	if F == r {
		goto aG
	}
	aF = bz
aH:
	cX = *I(p.Add(a, u(q)))
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(cX+aD)), 0, 4)))
	cZ = Fn1357(m, cY)
	a = m.M
	if F == r {
		goto aI
	}
	bA = 0
aJ:
	r = r + 1
	aD = aD + 4
	aE = (aF^-1)&32 + aE + bA
	bz = aF
	goto aE
ah:
	if av != 0 {
		goto aK
	}
	b = 0
	goto h
ai:
	bo = bm
	goto aj
al:
	if av != 0 {
		goto aL
	}
	br = 0
aM:
	b = br
	goto h
am:
	ay = -1
	goto an
ao:
	bq = cO
	goto ap
aL:
	br = ax
	goto aM
aK:
	cP = *I(p.Add(a, u(D)))
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(cP+E<<2)), 0, 4)))
	cR = Fn1357(m, cQ)
	a = m.M
	b = cR + E<<5
	goto h
aA:
	if b == 15360 {
		goto aN
	}
	if b == 4096 {
		goto aO
	}
	if b == 6144 {
		goto aP
	}
	if b == 7680 {
		goto aQ
	}
	if b == 8192 {
		goto aR
	}
	if b == 3072 {
		e = 128
		goto c
	}
	if b <= 687736 {
		goto aS
	}
	e = 1200
	goto c
aN:
	e = 256
	goto c
aR:
	e = 200
	goto c
aQ:
	e = 192
	goto c
aP:
	e = 176
	goto c
aO:
	e = 152
	goto c
aS:
	if !(8 <= b) {
		e = 0
		goto c
	}
	b0 = base.I64_extend_i32_u(b) * 181704
	az = 0
	Z = b0
aT:
	if 524287 < v(Z) {
		goto aU
	}
	aA = az
	aU = Z
	R = 131072
aV:
	if R == 0 {
		goto aW
	}
	aa = aU * aU
	cS = base.B2i32(137438953471 < v(aa))
	if 137438953471 < v(aa) {
		goto aX
	}
	bs = 0
aY:
	if 137438953471 < v(aa) {
		goto aZ
	}
	b1 = 18
a0:
	aA = bs + aA
	aU = j(v(aa) >> (uint(b1) % 64))
	R = i(u(R) >> 1)
	goto aV
aU:
	az = az + 262144
	Z = j(v(Z) >> 1)
	goto aT
aW:
	aV = 18
	b2 = base.I64_div_u_s(base.I64_extend_i32_u(aA)<<(uint(aV)%64), j(378193))
	S = 63
	L = j(v(j(v(b2*b0)>>(uint(aV)%64))*b2) >> (uint(aV) % 64))
	ab = 0
a1:
	if S < 0 {
		goto a2
	}
	b3 = 1
	b4 = ab << (uint(b3) % 64)
	b5 = b4 | b3
	ac = base.I64_extend_i32_u(S)
	ad = ab * b5 * 6
	cT = base.B2i32(v(ad) < v(j(v(L)>>(uint(ac)%64))))
	if v(ad) < v(j(v(L)>>(uint(ac)%64))) {
		goto a3
	}
	b6 = b4
a4:
	if v(ad) < v(j(v(L)>>(uint(ac)%64))) {
		goto a5
	}
	b7 = 0
a6:
	S = S + -3
	L = b7 + L
	ab = b6
	goto a1
aX:
	bs = R
	goto aY
aZ:
	b1 = 19
	goto a0
a2:
	dN = base.I64_div_u_s(j(v(ab*2064801792)>>18)+-1229455, j(181704))
	bt = (base.I32_wrap_i64(dN) + 4) & 65528
	if u(b) < 15361 {
		goto a7
	}
	bu = 1200
a8:
	if u(b) < 7681 {
		goto a9
	}
	aB = bu
ba:
	if u(bt) < u(aB) {
		goto bb
	}
	bv = aB
bc:
	e = bv
	goto c
a3:
	b6 = b5
	goto a4
a5:
	b7 = (ad ^ -1) << (uint(ac) % 64)
	goto a6
a7:
	bu = 256
	goto a8
a9:
	aB = 192
	goto ba
bb:
	bv = bt
	goto bc
i:
	if aG < cU {
		f = c
		goto b
	}
	c3 = *I(p.Add(a, v(u(l0))+64))
	c4 = Fn3407(m, n, z, c3, e, d)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	if c4 == 0 {
		f = c
		goto b
	}
	goto d
aB:
	if aC != 0 {
		goto bd
	}
	aG = 0
	goto i
aC:
	by = bw
	goto aD
aF:
	if aC != 0 {
		goto be
	}
	bB = 0
bf:
	aG = bB
	goto i
aG:
	aF = -1
	goto aH
aI:
	bA = cZ
	goto aJ
be:
	bB = aE
	goto bf
bd:
	c0 = *I(p.Add(a, u(q)))
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(c0+F<<2)), 0, 4)))
	c2 = Fn1357(m, c1)
	a = m.M
	aG = c2 + F<<5
	goto i
aq:
	dp = *I(p.Add(a, v(u(l0))+100))
	dq = Fn3438(m, dp, z, 1, 0)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	if dq == 0 {
		f = c
		goto b
	}
	J = *I(p.Add(a, v(u(l0))+12))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4)))
	K = aN + -1
	ds = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 16, 1))))
	if ds&4 == 0 {
		goto bg
	}
	bR = *I(p.Add(a, v(u(J))+8))
	bS = 0
	if bS < bR {
		goto bh
	}
	bT = bS
bi:
	X = 0
	t = X
	aO = X
	aP = X
	bU = X
bj:
	if bT == t {
		goto bk
	}
	dt = base.B2i32(K == t)
	if K == t {
		goto bl
	}
	aQ = bU
bm:
	du = *I(p.Add(a, u(J)))
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(du+aO)), 0, 4)))
	dw = Fn1357(m, dv)
	a = m.M
	if K == t {
		goto bn
	}
	bV = 0
bo:
	t = t + 1
	aO = aO + 4
	aP = (aQ^-1)&32 + aP + bV
	bU = aQ
	goto bj
j:
	W = *I(p.Add(a, v(u(l0))+64))
	if V <= W {
		f = c
		goto b
	}
	aL = V + -2
	if W < aL {
		goto bp
	}
	bI = aL
bq:
	if W != 0 {
		goto br
	}
	bJ = aL
bs:
	aM = 0
	df = Fn1677(m, d, bJ, aM, aM, aM, n)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	if df == 0 {
		f = c
		goto b
	}
	bK = *I(p.Add(a, v(u(l0))+16))
	dh = Fn1402(m, bK, 2)
	a = m.M
	if dh != 0 {
		goto bt
	}
	bL = 0
bu:
	if bL == 0 {
		goto d
	}
	bM = *I(p.Add(a, u(z)))
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 4, 4)))
	if dj <= 0 {
		bN = 0
		goto bv
	}
	dk = *I(p.Add(a, u(bM)))
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(dk+0)), 0, 4)))
	bN = i(u(dl)>>2) & 1
bv:
	if bN != 0 {
		goto d
	}
	bO = 0
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if dm <= 0 {
		bQ = bO
		goto bw
	}
	dn = *I(p.Add(a, u(d)))
	bP = dn + 0
	do = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 0, 4)))
	*I(p.Add(a, u(bP))) = do & base.I32_rotl(i(-2), bO)
	Fn1376(m, d)
	a = m.M
	bQ = 1
bw:
	if bQ == 0 {
		f = c
		goto b
	}
	goto d
ar:
	if aH != 0 {
		goto bx
	}
	V = 0
	goto j
as:
	bE = bC
	goto at
av:
	if aH != 0 {
		goto by
	}
	bH = 0
bz:
	V = bH
	goto j
aw:
	aK = -1
	goto ax
ay:
	bG = db
	goto az
by:
	bH = aJ
	goto bz
bx:
	dc = *I(p.Add(a, u(G)))
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(dc+H<<2)), 0, 4)))
	de = Fn1357(m, dd)
	a = m.M
	V = de + H<<5
	goto j
bp:
	bI = W
	goto bq
br:
	bJ = bI
	goto bs
bt:
	di = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 12, 4)))
	bL = base.B2i32(di == 0)
	goto bu
k:
	dA = Fn3407(m, n, z, aR, 80, d)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	if dA == 0 {
		f = c
		goto b
	}
	goto d
bg:
	if aN != 0 {
		goto bA
	}
	aR = 0
	goto k
bh:
	bT = bR
	goto bi
bk:
	if aN != 0 {
		goto bB
	}
	bW = 0
bC:
	aR = bW
	goto k
bl:
	aQ = -1
	goto bm
bn:
	bV = dw
	goto bo
bB:
	bW = aP
	goto bC
bA:
	dx = *I(p.Add(a, u(J)))
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(dx+K<<2)), 0, 4)))
	dz = Fn1357(m, dy)
	a = m.M
	aR = dz + K<<5
	goto k
}
func Fn1888(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, F, c, G, H, J, K, L, q, N, b, O, P, Q, j, R i
	var S, d, T, U, V, k, W, X, Y, Z, r, aa, ab, s, ac, ad i
	var t, w, ae, af, ag, l, ah, x, ai, y, aj, ak, al, z, am, A i
	var an, ao, ap, aq, C, ar, as, at, n, au, av, aw, o, ax, D, E i
	var e, f, g, ay, az, aA, aB, aC i
	h = 0
	F = m.G0
	c = F - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = h
	*I(p.Add(a, v(u(c))+8)) = h
	if l0 == h {
		goto c
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if G == 0 {
		goto c
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	if H&2 != 0 {
		goto d
	}
	J = *I(p.Add(a, v(u(l0))+16))
	if J != 0 {
		goto d
	}
c:
	Fn2571(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn2573(m, 532309, 1018, 30328)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	q = 0
	Fn2574(m, 16, 786690, q, q)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	D = h
f:
	E = 0
	e = D
	f = E
	g = E
b:
	ay = *I(p.Add(a, v(u(c))+12))
	Fn3736(m, ay, g, 532309, 1073)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *I(p.Add(a, v(u(c))+8))
	Fn3734(m, aA, 532309, 1074)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn1880(m, f)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.G0 = c + 16
	return e
d:
	b = Fn1879(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if b != 0 {
		goto g
	}
	Fn2571(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn2573(m, 532309, 1023, 30328)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 16, 524304, j, j)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		D = j
		goto f
	}
a:
	return 0
g:
	S = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = S
	d = Fn2024(m, l0, c+12)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if d != 0 {
		goto h
	}
	Fn2571(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn2573(m, 532309, 1032, 30328)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 16, 524304, k, k)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	e = k
	f = b
	g = 0
	goto b
h:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Y = *I(p.Add(a, v(u(c))+12))
	Fn1074(m, X, Y, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+12)) = 0
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if r&1 != 0 {
		t = r
		goto i
	}
	aa = *I(p.Add(a, v(u(l0))+12))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	s = Fn1882(m, aa, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+8)) = s
	if s == 0 {
		goto j
	}
	ad = *I(p.Add(a, v(u(l0))+24))
	t = ad
i:
	if t&2 != 0 {
		goto e
	}
	w = Fn1156(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = w
	if w != 0 {
		goto k
	}
	Fn2571(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn2573(m, 532309, 1051, 30328)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	l = 0
	Fn2574(m, 16, 524301, l, l)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	e = l
	f = b
	g = d
	goto b
j:
	Fn2571(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn2573(m, 532309, 1043, 30328)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	o = 0
	Fn2574(m, 16, 524304, o, o)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	e = o
	f = b
	g = d
	goto b
e:
	C = Fn1878(m, b, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if C != 0 {
		e = C
		f = b
		g = d
		goto b
	}
	Fn2571(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn2573(m, 532309, 1068, 30328)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	n = 0
	Fn2574(m, 16, 524304, n, n)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	e = n
	f = b
	g = d
	goto b
k:
	x = 0
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	y = Fn2018(m, l0, ai, c+8, x)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if y != 0 {
		goto l
	}
	Fn2571(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn2573(m, 532309, 1058, 30328)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	z = 0
	Fn2574(m, 16, 524304, z, z)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	e = x
	f = b
	g = d
	goto b
l:
	A = *I(p.Add(a, v(u(b))+12))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4)))
	*I(p.Add(a, v(u(A))+12)) = 0 | an&-16 | 8
	ao = *I(p.Add(a, v(u(b))+12))
	ap = *I(p.Add(a, v(u(c))+8))
	Fn1074(m, ao, ap, y)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+8)) = 0
	goto e
}
func Fn2730(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, h, t, L, N, O, w, P, e, Q, R, k, S, T, l, x i
	var U, f, V, y, W, X, n, Y, z, Z, A, C, aa, D, ab, ac i
	var o, ad, ae, q, af, E, ag, d, F, G, g, ah, ai, aj, r, ak i
	var H, al, j, am, J, an, ao, ap, s, aq, ar, c i
	K = m.G0
	h = K - 16
	m.G0 = h
	if l2 == 0 {
		goto d
	}
	t = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = t
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if L != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn2573(m, 530709, 1058, 38196)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	w = 0
	Fn2574(m, 6, 148, w, w)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = t
b:
	m.G0 = h + 16
	return c
f:
	Fn3552(m, 1430036, 530709, 1102)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn2571(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn2573(m, 530709, 1052, 38196)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	s = 0
	Fn2574(m, 6, 786690, s, s)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	c = s
	goto b
e:
	e = *I(p.Add(a, u(l0)))
	if e != 0 {
		goto g
	}
	Fn2571(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn2573(m, 530709, 1063, 38196)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 6, 131, k, k)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		c = k
		goto b
	}
a:
	return 0
g:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 68, 4)))
	if T == 0 {
		goto h
	}
	l = 0
	if l0 == l {
		f = l
		goto c
	}
	x = *I(p.Add(a, u(l0)))
	if x == 0 {
		f = l
		goto c
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	f = U
c:
	if f < 1 {
		goto i
	}
	V = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 92, 4)))
	if y != 0 {
		goto j
	}
i:
	Fn2571(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn2573(m, 530709, 1072, 38196)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	n = 0
	Fn2574(m, 6, 188, n, n)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	c = n
	goto b
h:
	ae = i(*B(p.Add(a, v(u(e))+18)))
	if ae&16 == 0 {
		goto k
	}
	q = 0
	af = *I(p.Add(a, v(u(e))+28))
	E = m.T0[af].(func(*base.Module, i, i, i, i) i)(m, l0, l1, q, q)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if E < 0 {
		c = q
		goto b
	}
	*I(p.Add(a, u(l2))) = E
	c = 1
	goto b
j:
	z = 0
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	if f == 1 {
		goto l
	}
	A = f
m:
	C = m.T0[y].(func(*base.Module, i, i, i, i) i)(m, Z, l1, h+12, A)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if C == 0 {
		c = z
		goto b
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	if -1 < D {
		goto n
	}
	Fn2571(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn2573(m, 530709, 1081, 38196)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	o = 0
	Fn2574(m, 6, 188, o, o)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	c = o
	goto b
l:
	A = z
	goto m
n:
	*I(p.Add(a, u(l2))) = D
	c = C
	goto b
k:
	d = *I(p.Add(a, v(u(e))+4))
	if 33 <= u(d) {
		goto f
	}
	F = 1
	if d == F {
		c = F
		goto b
	}
	G = 1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 97, 1))))
	if ah&G == 0 {
		goto o
	}
	if g == 0 {
		c = G
		goto b
	}
	Fn2571(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn2573(m, 530709, 1110, 38196)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	r = 0
	Fn2574(m, 6, 138, r, r)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	c = r
	goto b
o:
	if u(d) < u(g) {
		goto p
	}
	H = d
q:
	al = d - g
	j = g
r:
	if H == j {
		goto s
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+j+48)), 0, 1))) = b(al)
	j = j + 1
	goto r
p:
	H = g
	goto q
s:
	am = *I(p.Add(a, v(u(e))+28))
	J = m.T0[am].(func(*base.Module, i, i, i, i) i)(m, l0, l1, l0+48, d)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if J == 0 {
		c = 0
		goto b
	}
	*I(p.Add(a, u(l2))) = d
	c = J
	goto b
}
func Fn2864(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, aa, c, ab, ac, r, l, ad, ae, af, s, e, ag, H, J, K i
	var n, d, t, w, L, ah, x, ai, aj, ak, N, O, al, am, an, y i
	var ao, ap, P, z, aq, ar, o, as, Q, at, R, T, au, av, aw, ax i
	var U, ay, V, az, aA, W, X, f, g, A, aB, C, aC, aD, aE, D i
	var E, F, Y, G, Z, aF, aG, aH, aI, h, aJ, j i
	_ = ah
	q = 0
	aa = m.G0
	c = aa - 128
	m.G0 = c
	ab = i(*B(p.Add(a, base.MemoryEA(m, 0, 1555541, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+124)), 0, 1))) = b(ab)
	ac = *I(p.Add(a, k[0]))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4))) = ac
	if l2 == q {
		j = q
		goto c
	}
	if l1 != 0 {
		goto g
	}
	r = 9359917
h:
	if l1 != 0 {
		goto i
	}
	l = 9359917
j:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if base.B2i32(ad == 0) == 0 {
		goto k
	}
	*I(p.Add(a, v(u(c))+116)) = r
	*I(p.Add(a, v(u(c))+112)) = l
	ae = Fn1302(m, l0, 9326367, c+112)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	j = ae
c:
	m.G0 = c + 128
	return j
g:
	r = 1555618
	goto h
i:
	l = l1
	goto j
k:
	s = *I(p.Add(a, v(u(l2))+4))
	e = s + -1
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 1))))
	if ag&4 == 0 {
		goto l
	}
	H = *I(p.Add(a, v(u(l2))+8))
	J = 0
	if J < H {
		goto m
	}
	K = J
n:
	n = 0
	d = n
	t = n
	w = n
	L = n
o:
	if K == d {
		goto p
	}
	ah = base.B2i32(e == d)
	if e == d {
		goto q
	}
	x = L
r:
	ai = *I(p.Add(a, u(l2)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai+t)), 0, 4)))
	ak = Fn1357(m, aj)
	a = m.M
	if e == d {
		goto s
	}
	N = 0
t:
	d = d + 1
	t = t + 4
	w = (x^-1)&32 + w + N
	L = x
	goto o
a:
	return 0
u:
	o = Fn2843(m, l2)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if o == 0 {
		j = q
		goto c
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	*I(p.Add(a, v(u(c))+96)) = l
	at = base.B2i32(Q == 45)
	if Q == 45 {
		goto v
	}
	R = 9359917
w:
	*I(p.Add(a, v(u(c))+100)) = R
	T = 0
	au = Fn1302(m, l0, 1561288, c+96)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au < 1 {
		h = T
		goto b
	}
	*I(p.Add(a, v(u(c))+80)) = c + 120
	aw = Fn1302(m, l0, 202486, c+80)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw < 1 {
		h = T
		goto b
	}
	U = o + at
	ay = i(*S(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	if 56 <= ay {
		goto x
	}
	W = 0
	X = 9359917
y:
	f = U
	g = W
	A = X
z:
	aB = base.I32_div_u_s(g, i(15))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if C == 0 {
		goto A
	}
	if g == 0 {
		D = A
		E = C
		goto e
	}
	if aB*15 != g {
		D = A
		E = C
		goto e
	}
	*I(p.Add(a, v(u(c))+48)) = c + 120
	aC = Fn1302(m, l0, 202484, c+48)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC < 1 {
		goto f
	}
	aE = i(*B(p.Add(a, u(f))))
	D = 9359917
	E = aE
e:
	F = E & 255
	if u(F+-65) < 26 {
		goto B
	}
	Y = F
C:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+1)), 0, 1))))
	if u(G+-65) < 26 {
		goto D
	}
	Z = G
E:
	*I(p.Add(a, v(u(c))+40)) = Z
	*I(p.Add(a, v(u(c))+36)) = Y
	*I(p.Add(a, v(u(c))+32)) = D
	aF = Fn1302(m, l0, 532486, c+32)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF < 1 {
		goto f
	}
	f = f + 2
	g = g + 1
	A = 1028868
	goto z
d:
	if 32 < y {
		goto u
	}
	ao = *I(p.Add(a, u(l2)))
	ap = *I(p.Add(a, v(u(l2))+12))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 4))) = P
	if ap != 0 {
		goto F
	}
	z = 9359917
G:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = z
	*I(p.Add(a, v(u(c))+12)) = P
	*I(p.Add(a, v(u(c))+8)) = z
	*I(p.Add(a, v(u(c))+4)) = r
	*I(p.Add(a, u(c))) = l
	aq = Fn1302(m, l0, 9330736, c)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	j = aq
	goto c
l:
	if s != 0 {
		goto H
	}
	y = 0
	goto d
m:
	K = H
	goto n
p:
	if s != 0 {
		goto I
	}
	O = 0
J:
	y = O
	goto d
q:
	x = -1
	goto r
s:
	N = ak
	goto t
I:
	O = w
	goto J
H:
	al = *I(p.Add(a, u(l2)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al+e<<2)), 0, 4)))
	an = Fn1357(m, am)
	a = m.M
	y = an + e<<5
	goto d
F:
	z = 1409390
	goto G
v:
	R = 1430383
	goto w
b:
	Fn3734(m, o, 531123, 781)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	j = h
	goto c
x:
	V = 0
	*I(p.Add(a, v(u(c))+64)) = V
	az = Fn1302(m, l0, 39984, c+64)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az < 1 {
		h = V
		goto b
	}
	W = 1
	X = 1028868
	goto y
f:
	h = 0
	goto b
A:
	aH = Fn1302(m, l0, 9359890, 0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	h = base.B2i32(0 < aH)
	goto b
B:
	Y = F | 32
	goto C
D:
	Z = G | 32
	goto E
}
func Fn3844(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var c, r j
	var x, d, y, z, e, A, f, g, B, C, E, h, F, s, G, H i
	var k, K, L, N, l, O, t, P, Q, w, R, S, T, n, V, W i
	var X, o, Y, Z, aa, q, ab, b i
	c = l1
	x = m.G0
	d = x - 16
	m.G0 = d
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = c
	if l0 != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn2573(m, 523578, 779, 1054252)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 15, 786690, e, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	b = e
b:
	m.G0 = d + 16
	return b
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = 0
	f = *I(p.Add(a, v(u(l0))+4))
	if f != 1 {
		goto e
	}
	g = *I(p.Add(a, v(u(l0))+8))
	if g != 0 {
		goto f
	}
	*I(p.Add(a, v(u(l0))+16)) = 8
	b = 1
	goto b
a:
	return 0
e:
	if c < 0 {
		goto c
	}
	if f != 2 {
		goto c
	}
	k = *I(p.Add(a, v(u(l0))+8))
	if k != 0 {
		goto g
	}
	*I(p.Add(a, v(u(l0))+16)) = 8
	b = 1
	goto b
f:
	B = *I(p.Add(a, v(u(l0))+12))
	switch B + -4 {
	case 0:
		goto h
	default:
	case 4:
		goto i
	}
	s = 8
	G = Fn3827(m, l0, d+s, s)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	b = G
	goto b
i:
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = c
	*I(p.Add(a, v(u(l0))+16)) = 8
	b = 1
	goto b
h:
	if !(4294967295 < v(c+2147483648)) {
		*U(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = u(c)
		*I(p.Add(a, v(u(l0))+16)) = 4
		b = 1
		goto b
	}
	Fn2571(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn2573(m, 523578, 796, 1054252)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 15, 126, h, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	b = h
	goto b
c:
	if f != 3 {
		goto j
	}
	w = *I(p.Add(a, v(u(l0))+8))
	if w != 0 {
		goto k
	}
	*I(p.Add(a, v(u(l0))+16)) = 8
	b = 1
	goto b
g:
	K = *I(p.Add(a, v(u(l0))+12))
	switch K + -4 {
	case 0:
		goto l
	default:
	case 4:
		goto m
	}
	t = 8
	P = Fn3827(m, l0, d+t, t)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	b = P
	goto b
m:
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = c
	*I(p.Add(a, v(u(l0))+16)) = 8
	b = 1
	goto b
l:
	if !(4294967295 < v(c)) {
		*U(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = u(c)
		*I(p.Add(a, v(u(l0))+16)) = 4
		b = 1
		goto b
	}
	Fn2571(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn2573(m, 523578, 818, 1054252)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	l = 0
	Fn2574(m, 15, 126, l, l)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	b = l
	goto b
j:
	Fn2571(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn2573(m, 523578, 850, 1054252)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	q = 0
	Fn2574(m, 15, 129, q, q)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	b = q
	goto b
k:
	R = *I(p.Add(a, v(u(l0))+12))
	if R != 8 {
		goto n
	}
	r = c >> 63
	if 9007199254740991 < v(c^r-r) {
		goto o
	}
	*I(p.Add(a, v(u(l0))+16)) = 8
	*D(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = base.F64_convert_i64_s(c)
	b = 1
	goto b
n:
	Fn2571(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn2573(m, 523578, 846, 1054252)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	o = 0
	Fn2574(m, 15, 130, o, o)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	b = o
	goto b
o:
	Fn2571(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn2573(m, 523578, 843, 1054252)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	n = 0
	Fn2574(m, 15, 123, n, n)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	b = n
	goto b
}
func Fn7002(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, P, c, Q, R, l, S, T, n, U, o, q, V, W, r, X i
	var s, t, w, Y, Z, x, aa, ab, y, z, A, ac, ad, B, ae, af i
	var C, ag, ah, D, ai, aj, E, ak, al, d, am, an, e, F, G, f i
	var ao, b, g, ap, aq, ar, H, as, at, K, au, L, N, av, O, aw i
	var ax j
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if h != 0 {
		goto f
	}
	c = 0
g:
	if l1 == 0 {
		goto c
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if Q == 0 {
		goto c
	}
	R = Fn3819(m, l1, 66308)
	a = m.M
	if R == 0 {
		goto d
	}
	l = l0 + 4
	S = Fn5717(m, l, l1, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if n != 0 {
		goto h
	}
	q = 0
i:
	if q == 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn2573(m, 529037, 550, 132649)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	r = 0
	Fn2574(m, 57, 183, r, r)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	return 0
f:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	c = P
	goto g
b:
	return 0
c:
	return 1
d:
	s = Fn3819(m, l1, 93195)
	a = m.M
	if s != 0 {
		w = s
		goto j
	}
	t = Fn3819(m, l1, 30181)
	a = m.M
	if t == 0 {
		goto k
	}
	w = t
j:
	Y = Fn7005(m, l0+16, l0+20, w)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto b
	}
k:
	x = Fn3819(m, l1, 256068)
	a = m.M
	if x == 0 {
		goto l
	}
	aa = Fn7005(m, l0+24, l0+28, x)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto b
	}
l:
	y = Fn3819(m, l1, 256046)
	a = m.M
	if y != 0 {
		A = y
		goto m
	}
	z = Fn3819(m, l1, 300088)
	a = m.M
	if z == 0 {
		goto n
	}
	A = z
m:
	ac = Fn7005(m, l0+32, l0+48, A)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto b
	}
n:
	B = Fn3819(m, l1, 256034)
	a = m.M
	if B == 0 {
		goto o
	}
	ae = Fn7005(m, l0+36, l0+52, B)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto b
	}
o:
	C = Fn3819(m, l1, 111923)
	a = m.M
	if C == 0 {
		goto p
	}
	ag = Fn3822(m, C, l0+76)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
p:
	D = Fn3819(m, l1, 255541)
	a = m.M
	if D == 0 {
		goto q
	}
	ai = Fn7005(m, l0+40, l0+56, D)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4))) = 0
q:
	E = Fn3819(m, l1, 255477)
	a = m.M
	if E == 0 {
		goto r
	}
	ak = Fn7005(m, l0+44, l0+60, E)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto b
	}
r:
	d = Fn3819(m, l1, 354757)
	a = m.M
	if d == 0 {
		goto c
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if am != 4 {
		goto b
	}
	an = Fn3819(m, l1, 155499)
	a = m.M
	e = 0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if an != 0 {
		goto s
	}
	G = e
t:
	f = Fn2718(m, c, F, G)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if f == 0 {
		H = e
		goto e
	}
	b = e
	g = 9657968
u:
	if b == 4 {
		H = b
		goto e
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aq = Fn2786(m, f, ap)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto v
	}
	L = b
	N = 0
w:
	Fn2711(m, f)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if N != 0 {
		goto b
	}
	O = L << 4
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 9657980, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4))) = aw
	ax = *J(p.Add(a, v(u(O))+v(k[1])))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 8))) = ax
	goto c
a:
	return 0
h:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	o = 1
	q = i(u(U)>>(uint(o)%32)) & o
	goto i
e:
	Fn2571(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn2573(m, 529037, 97, 456027)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	K = 0
	Fn2574(m, 57, 145, K, K)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	L = H
	N = 1
	goto w
s:
	G = F
	goto t
v:
	b = b + 1
	g = g + 16
	goto u
}
func Fn7020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, b, E, e, q, F, r, G, H, J, K, L, s, N, O, P i
	var Q, R, t, S, w, k, T, U, c, V, W, X, Y, Z, aa, l i
	var x, ab, ac, ad, n, j, y, ae, af, ag, z, ah, ai, A, aj, o i
	var ak, al, am, an, ao, h, ap, aq, ar, as, B, at, C, au, av, aw i
	var ax, f, g, ay, d i
	D = m.G0
	b = D - 304
	m.G0 = b
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if E != 1 {
		goto f
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if l1 != 0 {
		goto g
	}
	q = 0
	if l2|l4 == q {
		d = q
		goto b
	}
	if l2 == 0 {
		goto h
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = F
h:
	r = 1
	if l4 == 0 {
		d = r
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = G
	d = r
b:
	m.G0 = b + 304
	return d
c:
	Fn1987(m, g)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	d = f
	goto b
e:
	o = 0
	ak = Fn7021(m, c, b+160, b+12)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		f = o
		g = c
		goto c
	}
	am = *I(p.Add(a, u(l0)))
	an = Fn7021(m, am, b+16, b+8)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		f = o
		g = c
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	if h != ap {
		goto i
	}
	aq = *I(p.Add(a, v(u(b))+8))
	if aq == h {
		goto j
	}
i:
	Fn2571(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn2573(m, 525656, 686, 252406)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	B = 0
	Fn2574(m, 57, 158, 29684, B)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	f = B
	g = c
	goto c
f:
	Fn2571(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn2573(m, 525656, 779, 375842)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	A = 0
	Fn2574(m, 57, 125, A, A)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	d = -2
	goto b
g:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if u(J) <= u(H) {
		goto k
	}
	Fn2571(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn2573(m, 525656, 666, 252406)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	s = 0
	Fn2574(m, 57, 142, 309219, s)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = s
	goto b
k:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	if u(P) <= u(O) {
		goto l
	}
	Fn2571(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn2573(m, 525656, 670, 252406)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	t = 0
	Fn2574(m, 57, 142, 309240, t)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		d = t
		goto b
	}
a:
	return 0
l:
	w = *I(p.Add(a, v(u(l0))+28))
	k = *I(p.Add(a, v(u(l0))+24))
	T = *I(p.Add(a, v(u(l0))+8))
	U = *I(p.Add(a, v(u(l0))+12))
	c = Fn1986(m, T, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	W = *I(p.Add(a, u(l0)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 12, 4)))
	Y = Fn2006(m, c, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto d
	}
	if k == 0 {
		goto m
	}
	if w != 0 {
		n = w
		j = k
		goto n
	}
m:
	aa = *I(p.Add(a, v(u(l0))+36))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 28, 4)))
	if 66 < u(l) {
		goto d
	}
	x = b + 160
	ab = *I(p.Add(a, v(u(l0))+8))
	ac = Fn4478(m, ab, x, l, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac < 1 {
		goto d
	}
	n = l
	j = x
n:
	y = Fn1992(m, c, j, n)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if j == k {
		goto o
	}
	Fn3737(m, j, n)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if !(y < 1) {
		goto e
	}
d:
	Fn1987(m, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	z = 0
	f = z
	g = z
	goto c
o:
	if 0 < y {
		goto e
	}
	goto d
j:
	C = *I(p.Add(a, u(l0)))
	au = *I(p.Add(a, v(u(l0))+4))
	av = Fn7022(m, l0, l3, c, C, au, C, b+160, b+16)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		f = o
		g = c
		goto c
	}
	if h == 0 {
		goto p
	}
	base.MemoryCopy(m, l1, b+160, h)
p:
	*I(p.Add(a, u(l2))) = h
	ax = *I(p.Add(a, v(u(e))+16))
	*I(p.Add(a, u(l4))) = ax
	f = 1
	g = c
	goto c
}
func Fn8466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var bB, f, bC, R, bD, aS, ai, D, g, T, aj, bE, aT, aU, aV, ak i
	var o, al, bF, b, E, F, U, aW, q, am, r, s, an, ao, aX, ap i
	var h, aq, V, ar, W, as, G, t, H, K, w, at, aY, au, aZ, X i
	var av, a0, Y, aw, ax, L, a1, bG, a2, ay, a3, c, bH, bI, bJ, a4 i
	var bK, d, l, az, bL, a5, a6, a7, aA, x, Z, N, aB, aC, aD, bM i
	var a8, a9, ba, aE, aF, bb, bc, bd, aa, be, bf, aG, ab, bg, bh, bN i
	var aH, bi, n, bO, bP, bj, bk, bQ, bl, aI, bR, aJ, bS, e, O, aK i
	var bT, bm, bn, bo, aL, y, P, ac, aM, aN, bU, bp, bV, bq, br, ad i
	var bs, bt, aO, ae, bu, bv, bW, bw, bx, z, bX, bY, bZ, by, b0, af i
	var b1, A, ag, b2, bz, aP, aQ, Q, aR, bA, C, ah i
	var b3 j
	_, _, _, _ = bC, bJ, bP, bZ
	bB = m.G0
	f = bB - 16
	m.G0 = f
	bC = base.B2i32(l2 == l3)
	if l2 == l3 {
		ai = l3
		goto k
	}
	R = l2
t:
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))))
	if bD == 0 {
		ai = R
		goto k
	}
	aS = R + 1
	if aS != l3 {
		R = aS
		goto t
	}
	ai = l3
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4))) = l5
	if l2 == l3 {
		C = l2
		goto b
	}
	if l5 == l6 {
		C = l2
		goto b
	}
	D = l2
	g = l5
	T = ai
u:
	b3 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = b3
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	bE = 0
	aT = *I(p.Add(a, base.MemoryEA(m, 0, 17643488, 4)))
	if aj == bE {
		goto v
	}
	if aj == -1 {
		goto w
	}
	aU = aj
x:
	*I(p.Add(a, k[2])) = aU
v:
	aV = -1
	if aT != 0 {
		goto y
	}
	ak = aV
z:
	if ak == 17643464 {
		goto A
	}
	o = ak
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = o
	al = T - D
	bF = m.G0
	b = bF - 1040
	m.G0 = b
	E = *I(p.Add(a, u(l4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = E
	if g != 0 {
		goto C
	}
	F = 256
D:
	if g != 0 {
		goto E
	}
	U = b + 16
F:
	aW = 0
	if E != 0 {
		goto G
	}
	G = al
	t = E
	H = F
	K = U
	w = aW
e:
	if t == 0 {
		c = w
		goto a
	}
	at = G
	aY = t
	au = H
	aZ = K
	X = w
H:
	if au == 0 {
		c = X
		goto a
	}
	if at == 0 {
		c = X
		goto a
	}
	av = at
	a0 = aY
	Y = X
	aw = aZ
	ax = au + -1
I:
	L = Fn9295(m, aw, a0, av, l1)
	a = m.M
	a1 = 2
	if u(a1) < u(L+a1) {
		goto J
	}
	switch L + 1 {
	case 0:
		c = L
		goto a
	case 1:
		goto K
	default:
	}
	*I(p.Add(a, u(l1))) = 0
	c = Y
a:
	if g == 0 {
		goto L
	}
	bH = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, u(l4))) = bH
L:
	m.G0 = b + 1040
	if o == 0 {
		goto l
	}
	bI = 0
	bJ = *I(p.Add(a, k[2]))
	if o == bI {
		goto l
	}
	if o == -1 {
		goto M
	}
	a4 = o
N:
	*I(p.Add(a, k[2])) = a4
l:
	if c != -1 {
		goto O
	}
	*I(p.Add(a, u(l7))) = g
	bK = *I(p.Add(a, u(l4)))
	if D == bK {
		aJ = D
		goto P
	}
	d = D
	l = g
Q:
	az = *I(p.Add(a, v(u(l0))+8))
	bL = 0
	a5 = *I(p.Add(a, k[2]))
	if az == bL {
		goto R
	}
	if az == -1 {
		goto S
	}
	a6 = az
T:
	*I(p.Add(a, k[2])) = a6
R:
	a7 = -1
	if a5 != 0 {
		goto U
	}
	aA = a7
V:
	if aA == 17643464 {
		goto W
	}
	x = aA
X:
	*I(p.Add(a, v(u(f))+12)) = x
	Z = T - d
	if f != 0 {
		goto Y
	}
	N = 17643896
Z:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if d != 0 {
		goto aa
	}
	if aB != 0 {
		goto f
	}
	n = 0
c:
	if x == 0 {
		goto m
	}
	bO = 0
	bP = *I(p.Add(a, k[2]))
	if x == bO {
		goto m
	}
	if x == -1 {
		goto ab
	}
	bj = x
ac:
	*I(p.Add(a, k[2])) = bj
m:
	switch n + 2 {
	case 0:
		goto ad
	case 1:
		goto ae
	case 2:
		bk = 1
		goto af
	default:
	}
	bk = n
af:
	bQ = *I(p.Add(a, u(l7)))
	bl = bQ + 4
	*I(p.Add(a, u(l7))) = bl
	aI = d + bk
	bR = *I(p.Add(a, u(l4)))
	if aI != bR {
		d = aI
		l = bl
		goto Q
	}
	aJ = aI
P:
	*I(p.Add(a, u(l4))) = aJ
	C = aJ
b:
	ah = base.B2i32(C != l3)
h:
	m.G0 = f + 16
	return ah
ag:
	C = Q
	goto b
w:
	aU = 17643464
	goto x
y:
	ak = aT
	goto z
A:
	o = aV
	goto B
C:
	F = (l6 - g) >> 2
	goto D
E:
	U = g
	goto F
G:
	if F == 0 {
		G = al
		t = E
		H = F
		K = U
		w = aW
		goto e
	}
	q = al
	am = E
	r = F
	s = U
	an = 0
ah:
	ao = i(u(q) >> 2)
	if 131 < u(q) {
		goto n
	}
	if u(r) <= u(ao) {
		goto n
	}
	at = q
	aY = am
	au = r
	aZ = s
	X = an
	goto H
ai:
	G = W
	t = h
	H = V
	K = ar
	w = as
	goto e
n:
	if u(ao) < u(r) {
		goto aj
	}
	aX = r
ak:
	ap = Fn9297(m, s, b+12, aX, l1)
	a = m.M
	h = *I(p.Add(a, v(u(b))+12))
	if ap != -1 {
		goto al
	}
	G = q
	t = h
	H = 0
	K = s
	w = -1
	goto e
aj:
	aX = ao
	goto ak
al:
	if s == b+16 {
		goto am
	}
	aq = ap
an:
	V = r - aq
	ar = s + aq<<2
	if h != 0 {
		goto ao
	}
	W = 0
ap:
	as = ap + an
	if h == 0 {
		G = W
		t = h
		H = V
		K = ar
		w = as
		goto e
	}
	if V != 0 {
		q = W
		am = h
		r = V
		s = ar
		an = as
		goto ah
	}
	goto ai
am:
	aq = 0
	goto an
ao:
	W = q + am - h
	goto ap
aq:
	c = ay
	goto a
J:
	bG = *I(p.Add(a, v(u(b))+12))
	a2 = bG + L
	*I(p.Add(a, v(u(b))+12)) = a2
	ay = Y + 1
	if ax != 0 {
		goto ar
	}
	c = ay
	goto a
K:
	*I(p.Add(a, v(u(b))+12)) = 0
	c = Y
	goto a
ar:
	a3 = av - L
	if a3 != 0 {
		av = a3
		a0 = a2
		Y = ay
		aw = aw + 4
		ax = ax + -1
		goto I
	}
	goto aq
M:
	a4 = 17643464
	goto N
O:
	bS = *I(p.Add(a, u(l7)))
	e = bS + c<<2
	*I(p.Add(a, u(l7))) = e
	if e == l6 {
		goto as
	}
	O = *I(p.Add(a, u(l4)))
	if T == l3 {
		aP = O
		aQ = e
		goto i
	}
	aK = *I(p.Add(a, v(u(l0))+8))
	bT = 0
	bm = *I(p.Add(a, k[2]))
	if aK == bT {
		goto at
	}
	if aK == -1 {
		goto au
	}
	bn = aK
av:
	*I(p.Add(a, k[2])) = bn
at:
	bo = -1
	if bm != 0 {
		goto aw
	}
	aL = bo
ax:
	if aL == 17643464 {
		goto ay
	}
	y = aL
az:
	*I(p.Add(a, v(u(f))+12)) = y
	if l1 != 0 {
		goto aA
	}
	P = 17643896
aB:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if O != 0 {
		goto aC
	}
	if ac != 0 {
		goto g
	}
	z = 0
d:
	if y == 0 {
		goto o
	}
	bY = 0
	bZ = *I(p.Add(a, k[2]))
	if y == bY {
		goto o
	}
	if y == -1 {
		goto aD
	}
	by = y
aE:
	*I(p.Add(a, k[2])) = by
o:
	if z == 0 {
		goto aF
	}
	ah = 2
	goto h
ae:
	*I(p.Add(a, u(l4))) = d
	ah = 2
	goto h
S:
	a6 = 17643464
	goto T
U:
	aA = a5
	goto V
W:
	x = a7
	goto X
Y:
	N = f
	goto Z
p:
	*I(p.Add(a, u(N))) = bi
	n = -2
	goto c
j:
	n = aH
	goto c
f:
	*I(p.Add(a, u(N))) = 0
	bN = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(bN+28)), 0, 4))) = 25
	aH = -1
	goto j
aa:
	if Z == 0 {
		aH = -2
		goto j
	}
	if aB == 0 {
		goto aG
	}
	aE = d
	aF = aB
	bb = Z
aH:
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 1))))
	bd = i(u(bc) >> 3)
	if 7 < u(bd+-16|(aF>>26+bd)) {
		goto f
	}
	aa = bb + -1
	be = aF
	bf = bc
	aG = aE + 1
aI:
	ab = bf&255 + -128 | be<<6
	if ab < 0 {
		goto aJ
	}
	bg = 0
	*I(p.Add(a, u(N))) = bg
	if l == bg {
		goto aK
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = ab
aK:
	n = Z - aa
	goto c
aG:
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	aD = base.I32_extend8_s(aC)
	if aD < 0 {
		goto aL
	}
	if l == 0 {
		goto aM
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = aC
aM:
	n = base.B2i32(aD != 0)
	goto c
aL:
	bM = *I(p.Add(a, k[3]))
	if bM != 0 {
		goto aN
	}
	if l == 0 {
		aH = 1
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = aD & 57343
	n = 1
	goto c
aN:
	a8 = aC + -194
	if 50 < u(a8) {
		goto f
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8<<2)), 9719984, 4)))
	ba = Z + -1
	if ba == 0 {
		bi = a9
		goto p
	}
	aE = d + 1
	aF = a9
	bb = ba
	goto aH
aJ:
	if aa == 0 {
		bi = ab
		goto p
	}
	bh = i(*S(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 1))))
	if bh < -64 {
		aa = aa + -1
		be = ab
		bf = bh
		aG = aG + 1
		goto aI
	}
	goto f
ab:
	bj = 17643464
	goto ac
ad:
	*I(p.Add(a, u(l4))) = d
	ah = 1
	goto h
q:
	if Q == l3 {
		C = Q
		goto b
	}
	if aR != l6 {
		D = Q
		g = aR
		T = bA
		goto u
	}
	goto ag
i:
	Q = aP
	aR = aQ
	bA = l3
	goto q
as:
	bX = *I(p.Add(a, u(l4)))
	C = bX
	goto b
au:
	bn = 17643464
	goto av
aw:
	aL = bm
	goto ax
ay:
	y = bo
	goto az
aA:
	P = l1
	goto aB
r:
	*I(p.Add(a, u(P))) = bx
	z = -2
	goto d
s:
	z = bw
	goto d
g:
	*I(p.Add(a, u(P))) = 0
	bW = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(bW+28)), 0, 4))) = 25
	bw = -1
	goto s
aC:
	if ac == 0 {
		goto aO
	}
	bq = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	br = i(u(bq) >> 3)
	if 7 < u(br+-16|(ac>>26+br)) {
		goto g
	}
	ad = 0
	bs = ac
	bt = bq
	aO = O + 1
aP:
	ae = bt&255 + -128 | bs<<6
	if ae < 0 {
		goto aQ
	}
	bu = 0
	*I(p.Add(a, u(P))) = bu
	if e == bu {
		goto aR
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = ae
aR:
	z = 1 - ad
	goto d
aO:
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	aN = base.I32_extend8_s(aM)
	if aN < 0 {
		goto aS
	}
	if e == 0 {
		goto aT
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = aM
aT:
	z = base.B2i32(aN != 0)
	goto d
aS:
	bU = *I(p.Add(a, k[3]))
	if bU != 0 {
		goto aU
	}
	if e == 0 {
		bw = 1
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = aN & 57343
	z = 1
	goto d
aU:
	bp = aM + -194
	if 50 < u(bp) {
		goto g
	}
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(bp<<2)), 9719984, 4)))
	bx = bV
	goto r
aQ:
	if ad == 0 {
		bx = ae
		goto r
	}
	bv = i(*S(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 1))))
	if bv < -64 {
		ad = ad + -1
		bs = ae
		bt = bv
		aO = aO + 1
		goto aP
	}
	goto g
aD:
	by = 17643464
	goto aE
aF:
	b0 = *I(p.Add(a, u(l7)))
	af = b0 + 4
	*I(p.Add(a, u(l7))) = af
	b1 = *I(p.Add(a, u(l4)))
	A = b1 + 1
	*I(p.Add(a, u(l4))) = A
	if A == l3 {
		aP = A
		aQ = af
		goto i
	}
	ag = A
aV:
	b2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))))
	if b2 == 0 {
		Q = A
		aR = af
		bA = ag
		goto q
	}
	bz = ag + 1
	if bz != l3 {
		ag = bz
		goto aV
	}
	aP = A
	aQ = af
	goto i
}
func Fn10030(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, y, c, l, e, z, A, C, D, E, F, G, f, n, H, K i
	var L, N, o, O, P, q, Q, R, S, r, T, U, s, V, W, t i
	var X, Y, w, Z, aa, ab, ac, ad, ae, af, h, ag, ah, ai, aj, ak i
	var al, am, d, an, ao, k, ap, aq, ar, as, at, au, av i
	var x, aw, ax j
	_, _ = al, au
	g = 0
	y = m.G0
	c = y - 160
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4))) = l1
	*I(p.Add(a, v(u(c))+144)) = g
	*I(p.Add(a, v(u(c))+80)) = 9755556
	*I(p.Add(a, v(u(c))+84)) = g
	l = 1
	*B(p.Add(a, v(u(c))+72)) = b(l)
	*B(p.Add(a, v(u(c))+52)) = b(l)
	*I(p.Add(a, v(u(c))+48)) = g
	e = -1
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if z != 0 {
		d = e
		goto a
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 98, 1))))
	if A != 245 {
		goto h
	}
	C = *I(p.Add(a, u(l1)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 160, 4)))
	E = m.T0[D].(func(*base.Module, i, i) i)(m, l1, c+48)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	if E != 0 {
		d = e
		goto a
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 106, 1))))
	if G != 0 {
		d = e
		goto a
	}
f:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	ab = Fn28912(m, aa, c+48, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	d = base.B2i32(ab != 0)
a:
	an = i(*B(p.Add(a, v(u(c))+72)))
	if an != 1 {
		goto d
	}
	ao = i(*B(p.Add(a, v(u(c))+52)))
	if ao&1 != 0 {
		goto d
	}
	k = *I(p.Add(a, v(u(c))+48))
	if k == 0 {
		goto d
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 4, 4)))
	m.T0[aq].(func(*base.Module, i))(m, k)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
d:
	as = *I(p.Add(a, v(u(c))+80))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	au = m.T0[at].(func(*base.Module, i) i)(m, c+80)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	m.G0 = c + 160
	return d
c:
	ad = i(m.ExcTag)
	ax = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 1))))
	if ae != 1 {
		goto e
	}
	af = i(*B(p.Add(a, v(u(c))+52)))
	if af&1 != 0 {
		goto e
	}
	h = *I(p.Add(a, v(u(c))+48))
	if h == 0 {
		goto e
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4)))
	m.T0[ah].(func(*base.Module, i))(m, h)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
e:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	al = m.T0[ak].(func(*base.Module, i) i)(m, c+80)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(ax)
		m.ExcPending = 1
	}
b:
	return 0
h:
	f = 0
	*B(p.Add(a, v(u(c))+44)) = b(f)
	*I(p.Add(a, v(u(c))+40)) = f
	n = 15060140
	*I(p.Add(a, v(u(c))+36)) = n
	x = 0
	*J(p.Add(a, v(u(c))+28)) = x
	*B(p.Add(a, v(u(c))+24)) = b(f)
	*I(p.Add(a, v(u(c))+20)) = f
	*I(p.Add(a, v(u(c))+16)) = n
	*J(p.Add(a, v(u(c))+8)) = x
	H = Fn17338(m, c+156, 0, 860687, c+8, c+28, c+48, c+80, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto i
	}
	if H != 0 {
		goto g
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 106, 1))))
	if R != 0 {
		goto g
	}
	S = i(*B(p.Add(a, v(u(c))+24)))
	if S != 1 {
		goto j
	}
	r = 0
	*I(p.Add(a, v(u(c))+20)) = r
	*B(p.Add(a, v(u(c))+24)) = b(r)
	T = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, T)
	a = m.M
j:
	U = i(*B(p.Add(a, v(u(c))+44)))
	if U != 1 {
		goto f
	}
	s = 0
	*I(p.Add(a, v(u(c))+40)) = s
	*B(p.Add(a, v(u(c))+44)) = b(s)
	V = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, V)
	a = m.M
	goto f
i:
	L = i(m.ExcTag)
	aw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))))
	if N != 1 {
		goto k
	}
	o = 0
	*I(p.Add(a, v(u(c))+20)) = o
	*B(p.Add(a, v(u(c))+24)) = b(o)
	O = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, O)
	a = m.M
k:
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))))
	if P != 1 {
		goto l
	}
	q = 0
	*I(p.Add(a, v(u(c))+40)) = q
	*B(p.Add(a, v(u(c))+44)) = b(q)
	Q = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, Q)
	a = m.M
l:
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(aw)
		m.ExcPending = 1
	}
	goto c
g:
	W = i(*B(p.Add(a, v(u(c))+24)))
	if W != 1 {
		goto m
	}
	t = 0
	*I(p.Add(a, v(u(c))+20)) = t
	*B(p.Add(a, v(u(c))+24)) = b(t)
	X = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, X)
	a = m.M
m:
	Y = i(*B(p.Add(a, v(u(c))+44)))
	if Y != 1 {
		d = e
		goto a
	}
	w = 0
	*I(p.Add(a, v(u(c))+40)) = w
	*B(p.Add(a, v(u(c))+44)) = b(w)
	Z = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, Z)
	a = m.M
	d = e
	goto a
}
func Fn10583(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c9, c, a0, by, da, ak, al, db, dc, dd, bz, bA, bB, K, L, bC i
	var bD, a1, de, o, df, am, d, a2, a3, dg, q, dh, an, a4, e, a5 i
	var r, bE, di, a6, s, bF, dj, ao, a7, dk, bG, bH, N, bI, O, bJ i
	var ap, aq, ar, P, dl, bK, bL, dm, a8, bM, dn, bN, bO, do, bP, bQ i
	var bR, bS, dp, as, at, dq, dr, ds, bT, bU, bV, Q, R, bW, bX, a9 i
	var dt, t, du, au, f, ba, bb, dv, w, dw, av, bc, g, bd, x, bY i
	var dx, be, y, bZ, dy, aw, bf, dz, b0, b1, S, b2, T, b3, ax, ay i
	var az, U, dA, b4, b5, dB, bg, b6, dC, b7, b8, bh, b9, dD, dE, ca i
	var aA, dF, cb, V, dG, dH, cc, aB, dI, cd, ce, cf, dJ, aC, aD, dK i
	var dL, dM, cg, ch, ci, W, X, cj, ck, bi, dN, z, dO, aE, h, bj i
	var bk, dP, A, dQ, aF, bl, k, bm, C, cl, dR, bn, D, cm, dS, aG i
	var bo, dT, cn, co, Y, cp, Z, cq, aH, aI, aJ, aa, dU, cr, cs, dV i
	var bp, ct, dW, cu, cv, cw, dX, dY, cx, aK, dZ, cy, ab, d0, d1, cz i
	var aL, d2, cA, cB, cC, d3, d4, cD, aM, d5, cE, ac, d6, d7, cF, aN i
	var d8, cG, cH, d9, ea, cI, aO, eb, cJ, ad, ec, ed, cK, aP, ee, cL i
	var cM, cN, ef, aQ, aR, eg, eh, ei, cO, cP, cQ, ae, af, cR, cS, bq i
	var ej, E, ek, aS, l, br, bs, el, F, em, aT, bt, n, bu, G, cT i
	var en, bv, H, cU, eo, aU, bw, ep, cV, cW, ag, cX, ah, cY, aV, aW i
	var aX, ai, eq, cZ, c0, er, bx, c1, es, c2, c3, c4, et, eu, c5, aY i
	var ev, c6, aj, ew, ex, c7, aZ, ey, c8 i
	var ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO j
	var eP, eQ, eR, eS j
	c9 = m.G0
	c = c9 - 64
	m.G0 = c
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	by = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if a0 != by {
		goto w
	}
	da = *I(p.Add(a, v(u(l0))+4))
	ak = 8
	al = 9
	db = base.I32_div_s(da+ak, al)
	dc = *I(p.Add(a, v(u(l1))+4))
	dd = base.I32_div_s(dc+ak, al)
	bz = *I(p.Add(a, u(l0)))
	bA = base.I32_div_s(bz+ak, al)
	bB = 2
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	bC = *I(p.Add(a, u(l1)))
	bD = base.I32_div_s(bC+ak, al)
	a1 = L + bD<<(uint(bB)%32)
	de = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if de != 0 {
		d = L
		a2 = bD
		goto x
	}
	if bC < 1 {
		am = L
		goto f
	}
	o = L + 4
y:
	if u(a1) <= u(o) {
		am = o
		goto f
	}
	df = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if df == 0 {
		o = o + 4
		goto y
	}
	am = o
f:
	d = am
	a2 = (a1 - am) >> 2
x:
	a3 = K + bA<<(uint(bB)%32)
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if dg != 0 {
		a4 = bA
		e = K
		goto z
	}
	if bz < 1 {
		an = K
		goto g
	}
	q = K + 4
A:
	if u(a3) <= u(q) {
		an = q
		goto g
	}
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if dh == 0 {
		q = q + 4
		goto A
	}
	an = q
g:
	a4 = (a3 - an) >> 2
	e = an
z:
	if a4 <= a2 {
		goto B
	}
	a8 = 1
h:
	bM = a8
C:
	dn = i(*B(p.Add(a, v(u(l1))+12)))
	if dn == bM {
		goto D
	}
	bN = -1
E:
	bO = bN
F:
	do = i(*B(p.Add(a, v(u(l1))+12)))
	bP = do
	bQ = i(u(bO) >> 31)
G:
	bR = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 1))))
	bS = bP & 255
	if bR != bS {
		goto H
	}
	dp = *I(p.Add(a, v(u(l1))+4))
	as = 8
	at = 9
	dq = base.I32_div_s(dp+as, at)
	dr = *I(p.Add(a, v(u(l2))+4))
	ds = base.I32_div_s(dr+as, at)
	bT = *I(p.Add(a, u(l1)))
	bU = base.I32_div_s(bT+as, at)
	bV = 2
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	bW = *I(p.Add(a, u(l2)))
	bX = base.I32_div_s(bW+as, at)
	a9 = R + bX<<(uint(bV)%32)
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if dt != 0 {
		f = R
		ba = bX
		goto I
	}
	if bW < 1 {
		au = R
		goto i
	}
	t = R + 4
J:
	if u(a9) <= u(t) {
		au = t
		goto i
	}
	du = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if du == 0 {
		t = t + 4
		goto J
	}
	au = t
i:
	f = au
	ba = (a9 - au) >> 2
I:
	bb = Q + bU<<(uint(bV)%32)
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if dv != 0 {
		bc = bU
		g = Q
		goto K
	}
	if bT < 1 {
		av = Q
		goto j
	}
	w = Q + 4
L:
	if u(bb) <= u(w) {
		av = w
		goto j
	}
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if dw == 0 {
		w = w + 4
		goto L
	}
	av = w
j:
	bc = (bb - av) >> 2
	g = av
K:
	if bc <= ba {
		goto M
	}
	bg = 1
k:
	b6 = bg
N:
	dC = i(*B(p.Add(a, v(u(l2))+12)))
	if dC == b6 {
		goto O
	}
	b7 = -1
P:
	b8 = b7
Q:
	bh = i(u(b8) >> 31)
R:
	if bQ != 0 {
		goto S
	}
	if bh == 0 {
		goto a
	}
	ez = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = ez
	eA = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = eA
	b9 = c + 28
	base.MemoryCopy(m, b9, l1+20, i(36))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = b9
	if l1 == l2 {
		goto T
	}
	eB = *J(p.Add(a, u(l2)))
	*J(p.Add(a, u(l1))) = eB
	dD = *I(p.Add(a, v(u(l2))+8))
	*I(p.Add(a, v(u(l1))+8)) = dD
	dE = i(*B(p.Add(a, v(u(l2))+12)))
	*B(p.Add(a, v(u(l1))+12)) = b(dE)
	ca = 20
	aA = ca
U:
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(l2+aA)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+aA)), 0, 4))) = dF
	cb = aA + 4
	if cb != 56 {
		aA = cb
		goto U
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = l1 + ca
T:
	V = c + 8
	if l2 == V {
		goto V
	}
	eC = *J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8)))
	*J(p.Add(a, u(l2))) = eC
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4)))
	*I(p.Add(a, v(u(l2))+8)) = dG
	dH = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 12, 1))))
	*B(p.Add(a, v(u(l2))+12)) = b(dH)
	cc = 20
	aB = cc
W:
	dI = *I(p.Add(a, base.MemoryEA(m, v(u(V+aB)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2+aB)), 0, 4))) = dI
	cd = aB + 4
	if cd != 56 {
		aB = cd
		goto W
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = l2 + cc
V:
	ce = i(*B(p.Add(a, v(u(l1))+12)))
	cf = i(*B(p.Add(a, v(u(l0))+12)))
	if ce == cf {
		goto X
	}
	if u(cf) < u(ce) {
		goto l
	}
a:
	m.G0 = c + 64
	return
w:
	bP = a0
	bQ = base.B2i32(u(by) < u(a0))
	goto G
B:
	if a4 != a2 {
		goto m
	}
	a5 = dd<<2 + -4
Y:
	r = a1 + a5
	bE = base.B2i32(u(r) < u(d))
	if u(r) < u(d) {
		goto Z
	}
	di = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if di == 0 {
		a5 = a5 + -4
		goto Y
	}
Z:
	a6 = db<<2 + -4
aa:
	s = a3 + a6
	bF = base.B2i32(u(s) < u(e))
	if u(s) < u(e) {
		goto ab
	}
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if dj == 0 {
		a6 = a6 + -4
		goto aa
	}
ab:
	if u(d) <= u(r) {
		goto ac
	}
	ap = d
	aq = e
	ar = bE
	P = bF
b:
	if ar != 0 {
		goto ad
	}
	if P != 0 {
		goto m
	}
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	bK = ap
	bL = dl
ae:
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 0, 4)))
	a8 = base.B2i32(dm < bL)
	goto h
m:
	bM = 0
	goto C
ad:
	if P != 0 {
		goto af
	}
	a8 = 1
	goto h
ac:
	if u(s) < u(e) {
		ap = d
		aq = e
		ar = bE
		P = bF
		goto b
	}
	ao = d
	a7 = e
ag:
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4)))
	if dk != bG {
		bK = ao
		bL = bG
		goto ae
	}
	bH = 4
	N = a7 + bH
	bI = base.B2i32(u(s) < u(N))
	O = ao + bH
	bJ = base.B2i32(u(r) < u(O))
	if u(r) < u(O) {
		ap = O
		aq = N
		ar = bJ
		P = bI
		goto b
	}
	if u(N) <= u(s) {
		ao = O
		a7 = N
		goto ag
	}
	ap = O
	aq = N
	ar = bJ
	P = bI
	goto b
af:
	bO = 0
	goto F
D:
	bN = 1
	goto E
H:
	bh = base.B2i32(u(bS) < u(bR))
	goto R
M:
	if bc != ba {
		goto n
	}
	bd = ds<<2 + -4
ah:
	x = a9 + bd
	bY = base.B2i32(u(x) < u(f))
	if u(x) < u(f) {
		goto ai
	}
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if dx == 0 {
		bd = bd + -4
		goto ah
	}
ai:
	be = dq<<2 + -4
aj:
	y = bb + be
	bZ = base.B2i32(u(y) < u(g))
	if u(y) < u(g) {
		goto ak
	}
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if dy == 0 {
		be = be + -4
		goto aj
	}
ak:
	if u(f) <= u(x) {
		goto al
	}
	ax = f
	ay = g
	az = bY
	U = bZ
c:
	if az != 0 {
		goto am
	}
	if U != 0 {
		goto n
	}
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	b4 = ax
	b5 = dA
an:
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 0, 4)))
	bg = base.B2i32(dB < b5)
	goto k
n:
	b6 = 0
	goto N
am:
	if U != 0 {
		goto ao
	}
	bg = 1
	goto k
al:
	if u(y) < u(g) {
		ax = f
		ay = g
		az = bY
		U = bZ
		goto c
	}
	aw = f
	bf = g
ap:
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 4)))
	if dz != b0 {
		b4 = aw
		b5 = b0
		goto an
	}
	b1 = 4
	S = bf + b1
	b2 = base.B2i32(u(y) < u(S))
	T = aw + b1
	b3 = base.B2i32(u(x) < u(T))
	if u(x) < u(T) {
		ax = T
		ay = S
		az = b3
		U = b2
		goto c
	}
	if u(S) <= u(y) {
		aw = T
		bf = S
		goto ap
	}
	ax = T
	ay = S
	az = b3
	U = b2
	goto c
ao:
	b8 = 0
	goto Q
O:
	b7 = 1
	goto P
S:
	cB = l0 + 20
	if bh == 0 {
		goto aq
	}
	eH = *J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = eH
	eI = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = eI
	cC = c + 28
	base.MemoryCopy(m, cC, cB, i(36))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = cC
	if l0 == l2 {
		goto ar
	}
	eJ = *J(p.Add(a, u(l2)))
	*J(p.Add(a, u(l0))) = eJ
	d3 = *I(p.Add(a, v(u(l2))+8))
	*I(p.Add(a, v(u(l0))+8)) = d3
	d4 = i(*B(p.Add(a, v(u(l2))+12)))
	*B(p.Add(a, v(u(l0))+12)) = b(d4)
	cD = 20
	aM = cD
as:
	d5 = *I(p.Add(a, base.MemoryEA(m, v(u(l2+aM)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+aM)), 0, 4))) = d5
	cE = aM + 4
	if cE != 56 {
		aM = cE
		goto as
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l0 + cD
ar:
	ac = c + 8
	if l2 == ac {
		goto at
	}
	eK = *J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8)))
	*J(p.Add(a, u(l2))) = eK
	d6 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	*I(p.Add(a, v(u(l2))+8)) = d6
	d7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 1))))
	*B(p.Add(a, v(u(l2))+12)) = b(d7)
	cF = 20
	aN = cF
au:
	d8 = *I(p.Add(a, base.MemoryEA(m, v(u(ac+aN)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2+aN)), 0, 4))) = d8
	cG = aN + 4
	if cG != 56 {
		aN = cG
		goto au
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = l2 + cF
at:
	goto a
l:
	eD = *J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = eD
	eE = *J(p.Add(a, u(l0)))
	*J(p.Add(a, v(u(c))+8)) = eE
	cw = c + 28
	base.MemoryCopy(m, cw, l0+20, i(36))
	*I(p.Add(a, v(u(c))+24)) = cw
	if l0 == l1 {
		goto av
	}
	eF = *J(p.Add(a, u(l1)))
	*J(p.Add(a, u(l0))) = eF
	dX = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, v(u(l0))+8)) = dX
	dY = i(*B(p.Add(a, v(u(l1))+12)))
	*B(p.Add(a, v(u(l0))+12)) = b(dY)
	cx = 20
	aK = cx
aw:
	dZ = *I(p.Add(a, base.MemoryEA(m, v(u(l1+aK)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+aK)), 0, 4))) = dZ
	cy = aK + 4
	if cy != 56 {
		aK = cy
		goto aw
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l0 + cx
av:
	ab = c + 8
	if l1 == ab {
		goto ax
	}
	eG = *J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8)))
	*J(p.Add(a, u(l1))) = eG
	d0 = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = d0
	d1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 12, 1))))
	*B(p.Add(a, v(u(l1))+12)) = b(d1)
	cz = 20
	aL = cz
ay:
	d2 = *I(p.Add(a, base.MemoryEA(m, v(u(ab+aL)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+aL)), 0, 4))) = d2
	cA = aL + 4
	if cA != 56 {
		aL = cA
		goto ay
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = l1 + cz
ax:
	goto a
X:
	dJ = *I(p.Add(a, v(u(l0))+4))
	aC = 8
	aD = 9
	dK = base.I32_div_s(dJ+aC, aD)
	dL = *I(p.Add(a, v(u(l1))+4))
	dM = base.I32_div_s(dL+aC, aD)
	cg = *I(p.Add(a, u(l0)))
	ch = base.I32_div_s(cg+aC, aD)
	ci = 2
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	cj = *I(p.Add(a, u(l1)))
	ck = base.I32_div_s(cj+aC, aD)
	bi = X + ck<<(uint(ci)%32)
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	if dN != 0 {
		h = X
		bj = ck
		goto az
	}
	if cj < 1 {
		aE = X
		goto o
	}
	z = X + 4
aA:
	if u(bi) <= u(z) {
		aE = z
		goto o
	}
	dO = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if dO == 0 {
		z = z + 4
		goto aA
	}
	aE = z
o:
	h = aE
	bj = (bi - aE) >> 2
az:
	bk = W + ch<<(uint(ci)%32)
	dP = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	if dP != 0 {
		bl = ch
		k = W
		goto aB
	}
	if cg < 1 {
		aF = W
		goto p
	}
	A = W + 4
aC:
	if u(bk) <= u(A) {
		aF = A
		goto p
	}
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if dQ == 0 {
		A = A + 4
		goto aC
	}
	aF = A
p:
	bl = (bk - aF) >> 2
	k = aF
aB:
	if bl <= bj {
		goto aD
	}
	bp = 1
q:
	ct = bp
aE:
	dW = i(*B(p.Add(a, v(u(l1))+12)))
	if dW == ct {
		goto aF
	}
	cu = -1
aG:
	cv = cu
aH:
	if -1 < cv {
		goto a
	}
	goto l
aD:
	if bl != bj {
		goto r
	}
	bm = dM<<2 + -4
aI:
	C = bi + bm
	cl = base.B2i32(u(C) < u(h))
	if u(C) < u(h) {
		goto aJ
	}
	dR = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if dR == 0 {
		bm = bm + -4
		goto aI
	}
aJ:
	bn = dK<<2 + -4
aK:
	D = bk + bn
	cm = base.B2i32(u(D) < u(k))
	if u(D) < u(k) {
		goto aL
	}
	dS = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if dS == 0 {
		bn = bn + -4
		goto aK
	}
aL:
	if u(h) <= u(C) {
		goto aM
	}
	aH = h
	aI = k
	aJ = cl
	aa = cm
d:
	if aJ != 0 {
		goto aN
	}
	if aa != 0 {
		goto r
	}
	dU = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	cr = aH
	cs = dU
aO:
	dV = *I(p.Add(a, base.MemoryEA(m, v(u(cr)), 0, 4)))
	bp = base.B2i32(dV < cs)
	goto q
r:
	ct = 0
	goto aE
aN:
	if aa != 0 {
		goto aP
	}
	bp = 1
	goto q
aM:
	if u(D) < u(k) {
		aH = h
		aI = k
		aJ = cl
		aa = cm
		goto d
	}
	aG = h
	bo = k
aQ:
	dT = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 4)))
	if dT != cn {
		cr = aG
		cs = cn
		goto aO
	}
	co = 4
	Y = bo + co
	cp = base.B2i32(u(D) < u(Y))
	Z = aG + co
	cq = base.B2i32(u(C) < u(Z))
	if u(C) < u(Z) {
		aH = Z
		aI = Y
		aJ = cq
		aa = cp
		goto d
	}
	if u(Y) <= u(D) {
		aG = Z
		bo = Y
		goto aQ
	}
	aH = Z
	aI = Y
	aJ = cq
	aa = cp
	goto d
aP:
	cv = 0
	goto aH
aF:
	cu = 1
	goto aG
aq:
	eL = *J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = eL
	eM = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = eM
	cH = c + 28
	base.MemoryCopy(m, cH, cB, i(36))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = cH
	if l0 == l1 {
		goto aR
	}
	eN = *J(p.Add(a, u(l1)))
	*J(p.Add(a, u(l0))) = eN
	d9 = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, v(u(l0))+8)) = d9
	ea = i(*B(p.Add(a, v(u(l1))+12)))
	*B(p.Add(a, v(u(l0))+12)) = b(ea)
	cI = 20
	aO = cI
aS:
	eb = *I(p.Add(a, base.MemoryEA(m, v(u(l1+aO)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+aO)), 0, 4))) = eb
	cJ = aO + 4
	if cJ != 56 {
		aO = cJ
		goto aS
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l0 + cI
aR:
	ad = c + 8
	if l1 == ad {
		goto aT
	}
	eO = *J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8)))
	*J(p.Add(a, u(l1))) = eO
	ec = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = ec
	ed = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 12, 1))))
	*B(p.Add(a, v(u(l1))+12)) = b(ed)
	cK = 20
	aP = cK
aU:
	ee = *I(p.Add(a, base.MemoryEA(m, v(u(ad+aP)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+aP)), 0, 4))) = ee
	cL = aP + 4
	if cL != 56 {
		aP = cL
		goto aU
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = l1 + cK
aT:
	cM = i(*B(p.Add(a, v(u(l2))+12)))
	cN = i(*B(p.Add(a, v(u(l1))+12)))
	if cM == cN {
		goto aV
	}
	if !(u(cN) < u(cM)) {
		goto a
	}
aW:
	eP = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = eP
	eQ = *J(p.Add(a, u(l1)))
	*J(p.Add(a, v(u(c))+8)) = eQ
	c4 = c + 28
	base.MemoryCopy(m, c4, l1+20, i(36))
	*I(p.Add(a, v(u(c))+24)) = c4
	if l1 == l2 {
		goto aX
	}
	eR = *J(p.Add(a, u(l2)))
	*J(p.Add(a, u(l1))) = eR
	et = *I(p.Add(a, v(u(l2))+8))
	*I(p.Add(a, v(u(l1))+8)) = et
	eu = i(*B(p.Add(a, v(u(l2))+12)))
	*B(p.Add(a, v(u(l1))+12)) = b(eu)
	c5 = 20
	aY = c5
aY:
	ev = *I(p.Add(a, base.MemoryEA(m, v(u(l2+aY)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+aY)), 0, 4))) = ev
	c6 = aY + 4
	if c6 != 56 {
		aY = c6
		goto aY
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = l1 + c5
aX:
	aj = c + 8
	if l2 == aj {
		goto aZ
	}
	eS = *J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8)))
	*J(p.Add(a, u(l2))) = eS
	ew = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4)))
	*I(p.Add(a, v(u(l2))+8)) = ew
	ex = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 12, 1))))
	*B(p.Add(a, v(u(l2))+12)) = b(ex)
	c7 = 20
	aZ = c7
a0:
	ey = *I(p.Add(a, base.MemoryEA(m, v(u(aj+aZ)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2+aZ)), 0, 4))) = ey
	c8 = aZ + 4
	if c8 != 56 {
		aZ = c8
		goto a0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = l2 + c7
aZ:
	goto a
aV:
	ef = *I(p.Add(a, v(u(l1))+4))
	aQ = 8
	aR = 9
	eg = base.I32_div_s(ef+aQ, aR)
	eh = *I(p.Add(a, v(u(l2))+4))
	ei = base.I32_div_s(eh+aQ, aR)
	cO = *I(p.Add(a, u(l1)))
	cP = base.I32_div_s(cO+aQ, aR)
	cQ = 2
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	cR = *I(p.Add(a, u(l2)))
	cS = base.I32_div_s(cR+aQ, aR)
	bq = af + cS<<(uint(cQ)%32)
	ej = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	if ej != 0 {
		l = af
		br = cS
		goto a1
	}
	if cR < 1 {
		aS = af
		goto s
	}
	E = af + 4
a2:
	if u(bq) <= u(E) {
		aS = E
		goto s
	}
	ek = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if ek == 0 {
		E = E + 4
		goto a2
	}
	aS = E
s:
	l = aS
	br = (bq - aS) >> 2
a1:
	bs = ae + cP<<(uint(cQ)%32)
	el = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	if el != 0 {
		bt = cP
		n = ae
		goto a3
	}
	if cO < 1 {
		aT = ae
		goto t
	}
	F = ae + 4
a4:
	if u(bs) <= u(F) {
		aT = F
		goto t
	}
	em = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if em == 0 {
		F = F + 4
		goto a4
	}
	aT = F
t:
	bt = (bs - aT) >> 2
	n = aT
a3:
	if bt <= br {
		goto a5
	}
	bx = 1
u:
	c1 = bx
a6:
	es = i(*B(p.Add(a, v(u(l2))+12)))
	if es == c1 {
		goto a7
	}
	c2 = -1
a8:
	c3 = c2
a9:
	if -1 < c3 {
		goto a
	}
	goto aW
a5:
	if bt != br {
		goto v
	}
	bu = ei<<2 + -4
ba:
	G = bq + bu
	cT = base.B2i32(u(G) < u(l))
	if u(G) < u(l) {
		goto bb
	}
	en = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if en == 0 {
		bu = bu + -4
		goto ba
	}
bb:
	bv = eg<<2 + -4
bc:
	H = bs + bv
	cU = base.B2i32(u(H) < u(n))
	if u(H) < u(n) {
		goto bd
	}
	eo = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if eo == 0 {
		bv = bv + -4
		goto bc
	}
bd:
	if u(l) <= u(G) {
		goto be
	}
	aV = l
	aW = n
	aX = cT
	ai = cU
e:
	if aX != 0 {
		goto bf
	}
	if ai != 0 {
		goto v
	}
	eq = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4)))
	cZ = aV
	c0 = eq
bg:
	er = *I(p.Add(a, base.MemoryEA(m, v(u(cZ)), 0, 4)))
	bx = base.B2i32(er < c0)
	goto u
v:
	c1 = 0
	goto a6
bf:
	if ai != 0 {
		goto bh
	}
	bx = 1
	goto u
be:
	if u(H) < u(n) {
		aV = l
		aW = n
		aX = cT
		ai = cU
		goto e
	}
	aU = l
	bw = n
bi:
	ep = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 0, 4)))
	if ep != cV {
		cZ = aU
		c0 = cV
		goto bg
	}
	cW = 4
	ag = bw + cW
	cX = base.B2i32(u(H) < u(ag))
	ah = aU + cW
	cY = base.B2i32(u(G) < u(ah))
	if u(G) < u(ah) {
		aV = ah
		aW = ag
		aX = cY
		ai = cX
		goto e
	}
	if u(ag) <= u(H) {
		aU = ah
		bw = ag
		goto bi
	}
	aV = ah
	aW = ag
	aX = cY
	ai = cX
	goto e
bh:
	c3 = 0
	goto a9
a7:
	c2 = 1
	goto a8
}
func Fn12089(m *base.Module, l0 int32) int64 {
	a := m.M
	var V, r, W, X, Y, Z, s, aa, ab, ac, ad, ae, t, af, ag, ah i
	var ai, aj, ak, al, w, x, am, y, z, A, C, D, E, F, e, k i
	var G, an, H, ao, l, J, ap, K, aq, ar, as, L, at, au i
	var c, d, n, N, f, g, o, O, P, Q, R, S, T, q, U, av j
	var h j
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 132, 4)))
	c = m.T0[X].(func(*base.Module, i) j)(m, r)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = m.G1
	s = Z + 384
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 8964, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 72, 4)))
	if ac != 3 {
		goto h
	}
	ad = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(ad)
b:
	h = 0
d:
	return h
a:
	return 0
e:
	return j(-9223372036854775807 - 1)
h:
	ae = *I(p.Add(a, v(u(l0))+116))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 132, 4)))
	d = m.T0[ag].(func(*base.Module, i) j)(m, t)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *I(p.Add(a, u(s)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8964, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 72, 4)))
	if ak == 3 {
		al = i(*B(p.Add(a, v(u(l0))+105)))
		*B(p.Add(a, v(u(l0))+106)) = b(al)
		goto b
	}
	w = *I(p.Add(a, v(u(l0))+116))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 106, 1))))
	if am != 0 {
		goto i
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(z)
	n = 0
	if z != 0 {
		h = n
		goto d
	}
	if c == 0 {
		h = n
		goto d
	}
	if d == 0 {
		h = n
		goto d
	}
	N = 0
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 107, 1))))
	C = 1
	D = base.B2i32(c < N) & (A ^ C)
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 107, 1))))
	F = base.B2i32(d < N) & (E ^ C)
	e = D ^ F
	if c != j(-9223372036854775807-1) {
		goto f
	}
	if A&1 != 0 {
		goto f
	}
	k = i(*B(p.Add(a, v(u(l0))+107)))
	if d != 1 {
		goto j
	}
	if (e^k)&1 != 0 {
		goto e
	}
	if k&1 != 0 {
		goto k
	}
	G = 774777
l:
	Fn13471(m, l0, G)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
i:
	au = 1
	*B(p.Add(a, v(u(l0))+106)) = b(au)
	goto b
f:
	if d != j(-9223372036854775807-1) {
		goto g
	}
	if E&1 != 0 {
		goto g
	}
	l = i(*B(p.Add(a, v(u(l0))+107)))
	if c != 1 {
		goto m
	}
	if (e^l)&1 != 0 {
		goto e
	}
	if l&1 != 0 {
		goto n
	}
	J = 774777
o:
	Fn13471(m, l0, J)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
j:
	if k&1 != 0 {
		goto p
	}
	H = 774777
q:
	Fn13471(m, l0, H)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
k:
	G = 984066
	goto l
p:
	H = 984066
	goto q
g:
	if F != 0 {
		goto r
	}
	f = d
s:
	if D != 0 {
		goto t
	}
	g = c
u:
	if v(g) < 4294967296 {
		goto v
	}
	if 4294967295 < v(f) {
		goto c
	}
v:
	o = 4294967295
	O = f & o
	P = 32
	Q = g & o
	R = O*j(v(g)>>(uint(P)%64)) + j(v(f)>>(uint(P)%64))*Q
	if v(o) < v(R) {
		goto c
	}
	S = O * Q
	T = R << 32
	if v(T^-1) < v(S) {
		goto c
	}
	q = T + S
	if e == 0 {
		U = q
		goto w
	}
	if q < 0 {
		goto c
	}
	U = 0 - q
w:
	av = Fn12081(m, l0, U, e^1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	return av
m:
	if l&1 != 0 {
		goto x
	}
	K = 774777
y:
	Fn13471(m, l0, K)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
n:
	J = 984066
	goto o
x:
	K = 984066
	goto y
r:
	f = 0 - d
	goto s
c:
	as = i(*B(p.Add(a, v(u(l0))+107)))
	if as != 0 {
		goto z
	}
	L = 774777
A:
	Fn13471(m, l0, L)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
t:
	g = 0 - c
	goto u
z:
	L = 984066
	goto A
}
func Fn16212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ab, t, ac, o, c, w, x, y, ad, ae, F, af, ag, ah, G, ai i
	var aj, d, g, J, ak, k, K, L, al, am, N, q, O, an, ao, ap i
	var P, aq, Q, ar, R, S, as, at, T, au, av, l, U, V, r, aw i
	var ax, ay, e, n, az, aA, aB, aC, aD, f, aE, aF, W, aG, aH, aI i
	var z, X, A, aJ, aK, aL, aM, aN, aO, Y, C, Z, aP, D, s, E i
	var aa i
	if l3 != 0 {
		t = l3
		goto e
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	t = ab
e:
	if t < 1 {
		goto f
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 52, 4)))
	o = l1
	c = ac
	w = t
g:
	x = c + 21
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if y == 0 {
		d = o
		g = w
		goto h
	}
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if ad == 0 {
		goto i
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	F = l0 + ae
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	ag = af | y
	*B(p.Add(a, u(F))) = b(ag)
j:
	d = o + 1
	g = w + -1
h:
	J = 0
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 1))))
	if ak != 19 {
		l = J
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 152, 4)))
	if K == 0 {
		l = J
		goto b
	}
	L = c + 8
	al = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	am = i(*B(p.Add(a, u(x))))
	N = l0 + al + base.B2i32(am == 128)
	q = -1
	O = i(*B(p.Add(a, v(u(k))+148)))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 156, 4)))
	ap = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 2))))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao^q+(d+ap))), 0, 1))))
	aq = i(j(i(j(i(j(q<<(uint(K)%32))^j(q))<<(uint(O)%32))^j(q))&an) | j(P<<(uint(O)%32)))
	*B(p.Add(a, u(N))) = b(aq)
	Q = 1
	ar = *I(p.Add(a, v(u(k))+152))
	R = i(*B(p.Add(a, v(u(k))+148)))
	S = ar + R
	if u(S) < 9 {
		l = Q
		goto b
	}
	as = *I(p.Add(a, u(L)))
	at = i(*B(p.Add(a, u(x))))
	T = l0 + as + base.B2i32(at == 128)
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 1, 1))))
	av = i(-1)<<(uint(S+-8)%32)&au | i(u(P)>>(uint(8-R)%32))
	*B(p.Add(a, v(u(T))+1)) = b(av)
	l = Q
b:
	U = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+18)), 0, 2))))
	if U&32 == 0 {
		goto k
	}
	V = d + 2
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 56, 4)))
	e = aw + (l0 - ay)
	n = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 156, 4)))
	switch az + -1 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	default:
	}
a:
	aC = *I(p.Add(a, v(u(r))+156))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+aC)), 0, 4))) = V
	aD = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 2))))
	D = g + -2
	s = aD
	E = V
d:
	aa = D - s
	if 0 < aa {
		o = E + s
		c = c + 24
		w = aa
		goto g
	}
f:
	return
i:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	G = l0 + ah
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	aj = ai & (y ^ -1)
	*B(p.Add(a, u(G))) = b(aj)
	goto j
k:
	if U&8 == 0 {
		goto p
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 56, 4)))
	W = l0 - aF
	aG = *I(p.Add(a, u(f)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 256, 4)))
	m.T0[aH].(func(*base.Module, i, i))(m, f, W)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto c
	}
	z = g + -2
	X = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 2))))
	if u(z) < u(X) {
		goto q
	}
	A = X
r:
	aJ = *I(p.Add(a, u(f)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 272, 4)))
	m.T0[aK].(func(*base.Module, i, i, i))(m, f, d, A)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto c
	}
	aM = *I(p.Add(a, u(f)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 256, 4)))
	m.T0[aN].(func(*base.Module, i, i))(m, f, 0-W)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto c
	}
	D = z
	s = A
	E = d + 2
	goto d
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = n
	goto a
n:
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))) = b(aA)
	*B(p.Add(a, u(e))) = b(n)
	aB = i(u(n) >> 8)
	*B(p.Add(a, v(u(e))+1)) = b(aB)
	goto a
m:
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))) = h(n)
	goto a
l:
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(n)
	goto a
p:
	Y = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 2))))
	if u(g) < u(Y) {
		goto s
	}
	C = Y
t:
	Z = C - l
	if Z == 0 {
		goto u
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	base.MemoryCopy(m, l0+aP, d+l, Z)
u:
	D = g
	s = C
	E = d
	goto d
c:
	return
q:
	A = z
	goto r
s:
	C = g
	goto t
}
func Fn17641(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, c9, da, aD, d, aE, aF, e, aj, aG, aH, aI, aJ, ak, aK, aL i
	var db, f, dc, dd, aM, g, aN, aO, h, al, aP, aQ, aR, aS, aT, aU i
	var j, de, df, aV, k, aW, aX, l, am, aY, aZ, a0, a1, a2, a3, n i
	var dg, dh, a4, o, a5, a6, q, an, a7, a8, a9, ba, bb, bc, bd, r i
	var di, dj, be, s, bf, bg, t, ao, bh, bi, bj, bk, bl, bm, w, dk i
	var dl, bn, x, bo, bp, y, ap, bq, br, bs, bt, bu, bv, z, dm, dn i
	var bw, A, bx, by, C, aq, bz, bA, bB, bC, bD, bE, D, do, dp, bF i
	var E, bG, bH, F, ar, bI, bJ, bK, bL, bM, bN, G, dq, dr, bO, H i
	var bP, bQ, J, as, bR, bS, bT, bU, bV, bW, bX, K, ds, dt, bY, L i
	var bZ, b0, N, at, b1, b2, b3, b4, b5, b6, O, du, dv, b7, P, b8 i
	var b9, Q, au, ca, cb, cc, cd, ce, cf, R, dw, dx, cg, S, ch, ci i
	var T, av, cj, ck, cl, cm, cn, co, aw, U, dy, dz, cp, V, cq, cr i
	var W, ax, cs, ct, cu, cv, cw, cx, X, dA, dB, cy, Y, cz, cA, Z i
	var ay, cB, cC, cD, cE, cF, cG, aa, dC, dD, cH, ab, cI, cJ, ac, az i
	var cK, cL, cM, cN, cO, cP, ad, dE, dF, cQ, ae, cR, cS, af, aA, cT i
	var cU, cV, cW, cX, cY, ag, dG, dH, cZ, ah, c0, c1, ai, aB, c2, c3 i
	var c4, c5, c6, c7, c8, aC i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if c9 != 37 {
		goto a
	}
	da = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(da) < u(c+3) {
		goto a
	}
	aD = 1
	*I(p.Add(a, u(l0))) = c + aD
	d = c + 2
	aE = 0
	aF = aD
J:
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+-1)), 0, 1))))
	if 10 <= u((e+-48)&255) {
		goto K
	}
	aj = 208
r:
	*I(p.Add(a, u(l0))) = d
	aG = 1
	aH = e + aE<<4 + aj
	if aF&aG != 0 {
		d = d + aG
		aE = aH
		aF = 0
		goto J
	}
	aJ = aH
L:
	ak = base.I32_extend8_s(aJ)
	aK = 1
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, v(u(l1))+4)) = aL + aK
	*B(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 1))) = b(ak)
	if -1 < ak {
		aC = aK
		goto s
	}
	db = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak&255)), 10036800, 1))))
	switch db + -2 {
	case 0:
		goto M
	case 1:
		goto N
	case 2:
		goto O
	case 3:
		goto P
	case 4:
		goto Q
	default:
		aC = 0
	case 8:
		goto R
	case 9:
		goto S
	}
s:
	return aC
a:
	aI = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))) = b(aI)
	aJ = aI
	goto L
K:
	if !(6 <= u((e+-65)&255)) {
		aj = 201
		goto r
	}
	if 5 < u((e+-97)&255) {
		goto a
	}
	aj = 169
	goto r
S:
	aa = *I(p.Add(a, u(l0)))
	dC = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))))
	if dC != 37 {
		goto b
	}
	dD = *I(p.Add(a, v(u(l0))+8))
	if u(dD) < u(aa+3) {
		goto b
	}
	cH = 1
	*I(p.Add(a, u(l0))) = aa + cH
	ab = aa + 2
	cI = 0
	cJ = cH
T:
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab+-1)), 0, 1))))
	if 10 <= u((ac+-48)&255) {
		goto U
	}
	az = 208
t:
	*I(p.Add(a, u(l0))) = ab
	cK = 1
	cL = ac + cI<<4 + az
	if cJ&cK != 0 {
		ab = ab + cK
		cI = cL
		cJ = 0
		goto T
	}
	cN = cL
V:
	cO = base.I32_extend8_s(cN)
	cP = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = cP + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(cP)), 0, 1))) = b(cO)
	ad = *I(p.Add(a, u(l0)))
	dE = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))))
	if dE != 37 {
		goto c
	}
	dF = *I(p.Add(a, v(u(l0))+8))
	if u(dF) < u(ad+3) {
		goto c
	}
	cQ = 1
	*I(p.Add(a, u(l0))) = ad + cQ
	ae = ad + 2
	cR = 0
	cS = cQ
W:
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae+-1)), 0, 1))))
	if 10 <= u((af+-48)&255) {
		goto X
	}
	aA = 208
u:
	*I(p.Add(a, u(l0))) = ae
	cT = 1
	cU = af + cR<<4 + aA
	if cS&cT != 0 {
		ae = ae + cT
		cR = cU
		cS = 0
		goto W
	}
	cW = cU
Y:
	cX = base.I32_extend8_s(cW)
	cY = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = cY + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(cY)), 0, 1))) = b(cX)
	ag = *I(p.Add(a, u(l0)))
	dG = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))))
	if dG != 37 {
		goto d
	}
	dH = *I(p.Add(a, v(u(l0))+8))
	if u(dH) < u(ag+3) {
		goto d
	}
	cZ = 1
	*I(p.Add(a, u(l0))) = ag + cZ
	ah = ag + 2
	c0 = 0
	c1 = cZ
Z:
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah+-1)), 0, 1))))
	if 10 <= u((ai+-48)&255) {
		goto aa
	}
	aB = 208
v:
	*I(p.Add(a, u(l0))) = ah
	c2 = 1
	c3 = ai + c0<<4 + aB
	if c1&c2 != 0 {
		ah = ah + c2
		c0 = c3
		c1 = 0
		goto Z
	}
	c5 = c3
ab:
	c6 = base.I32_extend8_s(c5)
	c7 = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = c7 + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c7)), 0, 1))) = b(c6)
	c8 = -64
	aC = base.B2i32(cX < c8) & base.B2i32(c6 < c8) & base.B2i32(u((cO+112)&255) < 48)
	goto s
R:
	U = *I(p.Add(a, u(l0)))
	dy = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	if dy != 37 {
		goto e
	}
	dz = *I(p.Add(a, v(u(l0))+8))
	if u(dz) < u(U+3) {
		goto e
	}
	cp = 1
	*I(p.Add(a, u(l0))) = U + cp
	V = U + 2
	cq = 0
	cr = cp
ac:
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(V+-1)), 0, 1))))
	if 10 <= u((W+-48)&255) {
		goto ad
	}
	ax = 208
w:
	*I(p.Add(a, u(l0))) = V
	cs = 1
	ct = W + cq<<4 + ax
	if cr&cs != 0 {
		V = V + cs
		cq = ct
		cr = 0
		goto ac
	}
	cv = ct
ae:
	cw = base.I32_extend8_s(cv)
	cx = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = cx + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(cx)), 0, 1))) = b(cw)
	X = *I(p.Add(a, u(l0)))
	dA = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	if dA != 37 {
		goto f
	}
	dB = *I(p.Add(a, v(u(l0))+8))
	if u(dB) < u(X+3) {
		goto f
	}
	cy = 1
	*I(p.Add(a, u(l0))) = X + cy
	Y = X + 2
	cz = 0
	cA = cy
af:
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y+-1)), 0, 1))))
	if 10 <= u((Z+-48)&255) {
		goto ag
	}
	ay = 208
x:
	*I(p.Add(a, u(l0))) = Y
	cB = 1
	cC = Z + cz<<4 + ay
	if cA&cB != 0 {
		Y = Y + cB
		cz = cC
		cA = 0
		goto af
	}
	cE = cC
ah:
	cF = base.I32_extend8_s(cE)
	cG = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = cG + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(cG)), 0, 1))) = b(cF)
	return base.B2i32(cw&-32 == -96) & base.B2i32(cF < -64)
Q:
	K = *I(p.Add(a, u(l0)))
	ds = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	if ds != 37 {
		goto g
	}
	dt = *I(p.Add(a, v(u(l0))+8))
	if u(dt) < u(K+3) {
		goto g
	}
	bY = 1
	*I(p.Add(a, u(l0))) = K + bY
	L = K + 2
	bZ = 0
	b0 = bY
ai:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(L+-1)), 0, 1))))
	if 10 <= u((N+-48)&255) {
		goto aj
	}
	at = 208
y:
	*I(p.Add(a, u(l0))) = L
	b1 = 1
	b2 = N + bZ<<4 + at
	if b0&b1 != 0 {
		L = L + b1
		bZ = b2
		b0 = 0
		goto ai
	}
	b4 = b2
ak:
	b5 = base.I32_extend8_s(b4)
	b6 = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = b6 + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(b6)), 0, 1))) = b(b5)
	O = *I(p.Add(a, u(l0)))
	du = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	if du != 37 {
		goto h
	}
	dv = *I(p.Add(a, v(u(l0))+8))
	if u(dv) < u(O+3) {
		goto h
	}
	b7 = 1
	*I(p.Add(a, u(l0))) = O + b7
	P = O + 2
	b8 = 0
	b9 = b7
al:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(P+-1)), 0, 1))))
	if 10 <= u((Q+-48)&255) {
		goto am
	}
	au = 208
z:
	*I(p.Add(a, u(l0))) = P
	ca = 1
	cb = Q + b8<<4 + au
	if b9&ca != 0 {
		P = P + ca
		b8 = cb
		b9 = 0
		goto al
	}
	cd = cb
an:
	ce = base.I32_extend8_s(cd)
	cf = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = cf + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(cf)), 0, 1))) = b(ce)
	R = *I(p.Add(a, u(l0)))
	dw = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))))
	if dw != 37 {
		goto i
	}
	dx = *I(p.Add(a, v(u(l0))+8))
	if u(dx) < u(R+3) {
		goto i
	}
	cg = 1
	*I(p.Add(a, u(l0))) = R + cg
	S = R + 2
	ch = 0
	ci = cg
ao:
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(S+-1)), 0, 1))))
	if 10 <= u((T+-48)&255) {
		goto ap
	}
	av = 208
A:
	*I(p.Add(a, u(l0))) = S
	cj = 1
	ck = T + ch<<4 + av
	if ci&cj != 0 {
		S = S + cj
		ch = ck
		ci = 0
		goto ao
	}
	cm = ck
aq:
	cn = base.I32_extend8_s(cm)
	co = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = co + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(co)), 0, 1))) = b(cn)
	aw = -64
	return base.B2i32(b5 < aw) & base.B2i32(ce < aw) & base.B2i32(cn < aw)
P:
	z = *I(p.Add(a, u(l0)))
	dm = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if dm != 37 {
		goto j
	}
	dn = *I(p.Add(a, v(u(l0))+8))
	if u(dn) < u(z+3) {
		goto j
	}
	bw = 1
	*I(p.Add(a, u(l0))) = z + bw
	A = z + 2
	bx = 0
	by = bw
ar:
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(A+-1)), 0, 1))))
	if 10 <= u((C+-48)&255) {
		goto as
	}
	aq = 208
B:
	*I(p.Add(a, u(l0))) = A
	bz = 1
	bA = C + bx<<4 + aq
	if by&bz != 0 {
		A = A + bz
		bx = bA
		by = 0
		goto ar
	}
	bC = bA
at:
	bD = base.I32_extend8_s(bC)
	bE = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = bE + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(bE)), 0, 1))) = b(bD)
	D = *I(p.Add(a, u(l0)))
	do = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	if do != 37 {
		goto k
	}
	dp = *I(p.Add(a, v(u(l0))+8))
	if u(dp) < u(D+3) {
		goto k
	}
	bF = 1
	*I(p.Add(a, u(l0))) = D + bF
	E = D + 2
	bG = 0
	bH = bF
au:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(E+-1)), 0, 1))))
	if 10 <= u((F+-48)&255) {
		goto av
	}
	ar = 208
C:
	*I(p.Add(a, u(l0))) = E
	bI = 1
	bJ = F + bG<<4 + ar
	if bH&bI != 0 {
		E = E + bI
		bG = bJ
		bH = 0
		goto au
	}
	bL = bJ
aw:
	bM = base.I32_extend8_s(bL)
	bN = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = bN + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(bN)), 0, 1))) = b(bM)
	G = *I(p.Add(a, u(l0)))
	dq = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	if dq != 37 {
		goto l
	}
	dr = *I(p.Add(a, v(u(l0))+8))
	if u(dr) < u(G+3) {
		goto l
	}
	bO = 1
	*I(p.Add(a, u(l0))) = G + bO
	H = G + 2
	bP = 0
	bQ = bO
ax:
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(H+-1)), 0, 1))))
	if 10 <= u((J+-48)&255) {
		goto ay
	}
	as = 208
D:
	*I(p.Add(a, u(l0))) = H
	bR = 1
	bS = J + bP<<4 + as
	if bQ&bR != 0 {
		H = H + bR
		bP = bS
		bQ = 0
		goto ax
	}
	bU = bS
az:
	bV = base.I32_extend8_s(bU)
	bW = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = bW + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(bW)), 0, 1))) = b(bV)
	bX = -64
	return base.B2i32(bD < -112) & base.B2i32(bM < bX) & base.B2i32(bV < bX)
O:
	r = *I(p.Add(a, u(l0)))
	di = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if di != 37 {
		goto m
	}
	dj = *I(p.Add(a, v(u(l0))+8))
	if u(dj) < u(r+3) {
		goto m
	}
	be = 1
	*I(p.Add(a, u(l0))) = r + be
	s = r + 2
	bf = 0
	bg = be
aA:
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+-1)), 0, 1))))
	if 10 <= u((t+-48)&255) {
		goto aB
	}
	ao = 208
E:
	*I(p.Add(a, u(l0))) = s
	bh = 1
	bi = t + bf<<4 + ao
	if bg&bh != 0 {
		s = s + bh
		bf = bi
		bg = 0
		goto aA
	}
	bk = bi
aC:
	bl = base.I32_extend8_s(bk)
	bm = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = bm + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 1))) = b(bl)
	w = *I(p.Add(a, u(l0)))
	dk = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if dk != 37 {
		goto n
	}
	dl = *I(p.Add(a, v(u(l0))+8))
	if u(dl) < u(w+3) {
		goto n
	}
	bn = 1
	*I(p.Add(a, u(l0))) = w + bn
	x = w + 2
	bo = 0
	bp = bn
aD:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+-1)), 0, 1))))
	if 10 <= u((y+-48)&255) {
		goto aE
	}
	ap = 208
F:
	*I(p.Add(a, u(l0))) = x
	bq = 1
	br = y + bo<<4 + ap
	if bp&bq != 0 {
		x = x + bq
		bo = br
		bp = 0
		goto aD
	}
	bt = br
aF:
	bu = base.I32_extend8_s(bt)
	bv = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = bv + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(bv)), 0, 1))) = b(bu)
	return base.B2i32(bl < -96) & base.B2i32(bu < -64)
N:
	j = *I(p.Add(a, u(l0)))
	de = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	if de != 37 {
		goto o
	}
	df = *I(p.Add(a, v(u(l0))+8))
	if u(df) < u(j+3) {
		goto o
	}
	aV = 1
	*I(p.Add(a, u(l0))) = j + aV
	k = j + 2
	aW = 0
	aX = aV
aG:
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+-1)), 0, 1))))
	if 10 <= u((l+-48)&255) {
		goto aH
	}
	am = 208
G:
	*I(p.Add(a, u(l0))) = k
	aY = 1
	aZ = l + aW<<4 + am
	if aX&aY != 0 {
		k = k + aY
		aW = aZ
		aX = 0
		goto aG
	}
	a1 = aZ
aI:
	a2 = base.I32_extend8_s(a1)
	a3 = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = a3 + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 1))) = b(a2)
	n = *I(p.Add(a, u(l0)))
	dg = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if dg != 37 {
		goto p
	}
	dh = *I(p.Add(a, v(u(l0))+8))
	if u(dh) < u(n+3) {
		goto p
	}
	a4 = 1
	*I(p.Add(a, u(l0))) = n + a4
	o = n + 2
	a5 = 0
	a6 = a4
aJ:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+-1)), 0, 1))))
	if 10 <= u((q+-48)&255) {
		goto aK
	}
	an = 208
H:
	*I(p.Add(a, u(l0))) = o
	a7 = 1
	a8 = q + a5<<4 + an
	if a6&a7 != 0 {
		o = o + a7
		a5 = a8
		a6 = 0
		goto aJ
	}
	ba = a8
aL:
	bb = base.I32_extend8_s(ba)
	bc = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = bc + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 1))) = b(bb)
	bd = -64
	return base.B2i32(a2 < bd) & base.B2i32(bb < bd)
M:
	f = *I(p.Add(a, u(l0)))
	dc = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if dc != 37 {
		goto q
	}
	dd = *I(p.Add(a, v(u(l0))+8))
	if u(dd) < u(f+3) {
		goto q
	}
	aM = 1
	*I(p.Add(a, u(l0))) = f + aM
	g = f + 2
	aN = 0
	aO = aM
aM:
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+-1)), 0, 1))))
	if 10 <= u((h+-48)&255) {
		goto aN
	}
	al = 208
I:
	*I(p.Add(a, u(l0))) = g
	aP = 1
	aQ = h + aN<<4 + al
	if aO&aP != 0 {
		g = g + aP
		aN = aQ
		aO = 0
		goto aM
	}
	aS = aQ
aO:
	aT = base.I32_extend8_s(aS)
	aU = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = aU + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 1))) = b(aT)
	return base.B2i32(aT < -64)
q:
	aR = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))) = b(aR)
	aS = aR
	goto aO
aN:
	if !(6 <= u((h+-65)&255)) {
		al = 201
		goto I
	}
	if 5 < u((h+-97)&255) {
		goto q
	}
	al = 169
	goto I
o:
	a0 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))) = b(a0)
	a1 = a0
	goto aI
aH:
	if !(6 <= u((l+-65)&255)) {
		am = 201
		goto G
	}
	if 5 < u((l+-97)&255) {
		goto o
	}
	am = 169
	goto G
p:
	a9 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))) = b(a9)
	ba = a9
	goto aL
aK:
	if !(6 <= u((q+-65)&255)) {
		an = 201
		goto H
	}
	if 5 < u((q+-97)&255) {
		goto p
	}
	an = 169
	goto H
m:
	bj = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))) = b(bj)
	bk = bj
	goto aC
aB:
	if !(6 <= u((t+-65)&255)) {
		ao = 201
		goto E
	}
	if 5 < u((t+-97)&255) {
		goto m
	}
	ao = 169
	goto E
n:
	bs = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))) = b(bs)
	bt = bs
	goto aF
aE:
	if !(6 <= u((y+-65)&255)) {
		ap = 201
		goto F
	}
	if 5 < u((y+-97)&255) {
		goto n
	}
	ap = 169
	goto F
j:
	bB = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))) = b(bB)
	bC = bB
	goto at
as:
	if !(6 <= u((C+-65)&255)) {
		aq = 201
		goto B
	}
	if 5 < u((C+-97)&255) {
		goto j
	}
	aq = 169
	goto B
k:
	bK = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))) = b(bK)
	bL = bK
	goto aw
av:
	if !(6 <= u((F+-65)&255)) {
		ar = 201
		goto C
	}
	if 5 < u((F+-97)&255) {
		goto k
	}
	ar = 169
	goto C
l:
	bT = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))) = b(bT)
	bU = bT
	goto az
ay:
	if !(6 <= u((J+-65)&255)) {
		as = 201
		goto D
	}
	if 5 < u((J+-97)&255) {
		goto l
	}
	as = 169
	goto D
g:
	b3 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))) = b(b3)
	b4 = b3
	goto ak
aj:
	if !(6 <= u((N+-65)&255)) {
		at = 201
		goto y
	}
	if 5 < u((N+-97)&255) {
		goto g
	}
	at = 169
	goto y
h:
	cc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))) = b(cc)
	cd = cc
	goto an
am:
	if !(6 <= u((Q+-65)&255)) {
		au = 201
		goto z
	}
	if 5 < u((Q+-97)&255) {
		goto h
	}
	au = 169
	goto z
i:
	cl = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))) = b(cl)
	cm = cl
	goto aq
ap:
	if !(6 <= u((T+-65)&255)) {
		av = 201
		goto A
	}
	if 5 < u((T+-97)&255) {
		goto i
	}
	av = 169
	goto A
e:
	cu = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))) = b(cu)
	cv = cu
	goto ae
ad:
	if !(6 <= u((W+-65)&255)) {
		ax = 201
		goto w
	}
	if 5 < u((W+-97)&255) {
		goto e
	}
	ax = 169
	goto w
f:
	cD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))) = b(cD)
	cE = cD
	goto ah
ag:
	if !(6 <= u((Z+-65)&255)) {
		ay = 201
		goto x
	}
	if 5 < u((Z+-97)&255) {
		goto f
	}
	ay = 169
	goto x
b:
	cM = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))) = b(cM)
	cN = cM
	goto V
U:
	if !(6 <= u((ac+-65)&255)) {
		az = 201
		goto t
	}
	if 5 < u((ac+-97)&255) {
		goto b
	}
	az = 169
	goto t
c:
	cV = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))) = b(cV)
	cW = cV
	goto Y
X:
	if !(6 <= u((af+-65)&255)) {
		aA = 201
		goto u
	}
	if 5 < u((af+-97)&255) {
		goto c
	}
	aA = 169
	goto u
d:
	c4 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))) = b(c4)
	c5 = c4
	goto ab
aa:
	if !(6 <= u((ai+-65)&255)) {
		aB = 201
		goto v
	}
	if 5 < u((ai+-97)&255) {
		goto d
	}
	aB = 169
	goto v
}
func Fn18297(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ab, c, ac, C, ad, ae, d, af, ag, D, ah, E, f, F, ai, aj i
	var n, g, G, o, ak, H, al, J, K, am, an, ao, ap, q, aq, L i
	var r, N, ar, as, s, t, h, O, w, at, P, au, Q, R, av, x i
	var aw, ax, ay, az, aA, e, aB, aC, S, aD, T, U, V, j, W, aE i
	var aF, y, l, X, z, aG, Y, aH, Z, aa, aI, aJ, aK, A i
	_, _, _ = am, aD, aI
	ab = m.G0
	c = ab - 16
	m.G0 = c
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 144, 4)))
	d = m.T0[ae].(func(*base.Module, i, i) i)(m, C, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	ag = 0
	*B(p.Add(a, v(u(l0))+106)) = b(ag)
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if D != 0 {
		goto h
	}
	A = d
c:
	m.G0 = c + 16
	return A
b:
	aK = 1
	*B(p.Add(a, v(u(l0))+106)) = b(aK)
	A = 0
	goto c
a:
	return 0
h:
	if 4 < u(D) {
		goto i
	}
	ah = m.G1
	E = *I(p.Add(a, base.MemoryEA(m, v(u(ah+384)), 0, 4)))
	f = 1259
	F = 0
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 1756, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 52, 4)))
	n = F
	g = -40
j:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(k[4]))), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(k[5]))), 0, 4)))
	if f < o {
		goto d
	}
	if G+o <= f {
		goto d
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	H = 2
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak+(f-o)<<(uint(H)%32)+n<<(uint(H)%32))), 0, 4)))
	K = al
k:
	am = Fn24115(m, E, f, F, 1, K, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
i:
	ao = *I(p.Add(a, u(d)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	q = ap & 1073741823
	aq = m.G1
	L = aq + 384
	r = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 1504, 4)))
	if u(q) <= u(N) {
		goto l
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 1756, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 52, 4)))
	s = 1256
	t = 0
	h = -40
m:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(k[4]))), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(k[5]))), 0, 4)))
	if s < w {
		goto e
	}
	if O+w <= s {
		goto e
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 4, 4)))
	P = 2
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at+(s-w)<<(uint(P)%32)+t<<(uint(P)%32))), 0, 4)))
	R = au
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = N
	Fn25222(m, r, 1, 1256, R, c)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
o:
	K = 433701
	goto k
d:
	J = g + 4
	if J != 0 {
		n = G + n
		g = J
		goto j
	}
	goto o
l:
	x = l0 + 160
	aw = Fn28751(m, x, q, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto b
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	az = *I(p.Add(a, u(d)))
	aA = *I(p.Add(a, v(u(d))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = q
	*I(p.Add(a, v(u(c))+8)) = aA + -4
	e = Fn66547(m, ay, c+12, az+4, c+8)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if e != 0 {
		goto p
	}
	aC = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4))) = aC
	A = x
	goto c
q:
	R = 433701
	goto n
e:
	Q = h + 4
	if Q != 0 {
		t = O + t
		h = Q
		goto m
	}
	goto q
p:
	if e == -4 {
		goto r
	}
	S = 1259
s:
	aD = base.B2i32(e == -5)
	if e == -5 {
		goto t
	}
	T = S
u:
	U = *I(p.Add(a, u(L)))
	if u(e+5) < 2 {
		goto v
	}
	j = 1259
w:
	W = 0
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 1756, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 52, 4)))
	y = W
	l = -40
x:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(k[4]))), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(k[5]))), 0, 4)))
	if j < z {
		goto f
	}
	if X+z <= j {
		goto f
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 4, 4)))
	Y = 2
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG+(j-z)<<(uint(Y)%32)+y<<(uint(Y)%32))), 0, 4)))
	aa = aH
y:
	aI = Fn24115(m, U, T, W, 1, aa, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
r:
	S = 1257
	goto s
t:
	T = 1258
	goto u
v:
	if e == -5 {
		goto z
	}
	V = 1257
A:
	j = V
	goto w
z:
	V = 1258
	goto A
g:
	aa = 433701
	goto y
f:
	Z = l + 4
	if Z != 0 {
		y = X + y
		l = Z
		goto x
	}
	goto g
	goto g
}
func Fn19894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = 8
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
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 160, 4))) = 8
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
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = 8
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
func Fn22119(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var d, aw, ax, ay, az, aA, aB, aC, e, E, F, G, J, l, aD, aE i
	var K, L, n, f, o, aF, aG, N, aH, O, P, Q, q, R, aI, S i
	var r, T, aJ, U, s, V, aK, W, t, X, aL, Y, Z, aM, aa, aN i
	var w, g, ab, x, aO, y, z, aP, aQ, ac, ad, aR, aS, ae, aT, aU i
	var aV, af, aW, aX, aY, ag, ah, ai, aj, A, aZ, a0, ak, al, C, h i
	var D, a1, a2, am, a3, an, ao, ap, a4, a5, a6, a7, j, aq, ar, k i
	var a8, a9, as, ba, at, bb, bc, bd, be, bf, bg, au, bh, bi, bj, bk i
	var bl, bm, bn, bo, bp, av, c i
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4))) = d
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 204, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 320, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 24, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 108, 4)))
	aB = m.T0[aA].(func(*base.Module) i)(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	if aB&8 != 0 {
		c = d
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+204))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 216, 4)))
	if E == 0 {
		goto d
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	if F == 0 {
		goto d
	}
	G = F
l:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4)))
	if l == 0 {
		goto d
	}
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 176, 1))))
	if aD != 0 {
		goto d
	}
	aE = *I(p.Add(a, v(u(l))+172))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 1256, 4)))
	if K == 0 {
		goto m
	}
	L = K
n:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	if n == 0 {
		goto o
	}
	f = n
p:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 228, 4)))
	if o == -1 {
		goto g
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l0+88)), 0, 4)))
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(aF+i(u(o)>>3))), 0, 1))))
	if i(u(aG)>>(uint(o&7)%32))&1 == 0 {
		goto g
	}
	N = 1
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 244, 1))))
	if aH != N {
		Q = N
		goto q
	}
g:
	O = *I(p.Add(a, v(u(f))+220))
	if O != 0 {
		f = O
		goto p
	}
o:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 224, 4)))
	if P != 0 {
		L = P
		goto n
	}
m:
	Q = 0
q:
	if Q == 0 {
		G = J
		goto l
	}
	c = d
a:
	return c
b:
	return 0
d:
	q = *I(p.Add(a, v(u(e))+176))
	if q == 0 {
		goto h
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if R == 0 {
		goto h
	}
	aI = *I(p.Add(a, v(u(l0))+88))
	S = R
	r = q + 4
r:
	T = i(*H(p.Add(a, base.MemoryEA(m, v(u(S)), 104, 2))))
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aI+i(u(T)>>3))), 0, 1))))
	if i(u(aJ)>>(uint(T&7)%32))&1 != 0 {
		c = d
		goto a
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if U != 0 {
		S = U
		r = r + 4
		goto r
	}
h:
	s = *I(p.Add(a, v(u(e))+180))
	if s == 0 {
		goto i
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if V == 0 {
		goto i
	}
	aK = *I(p.Add(a, v(u(l0))+88))
	W = V
	t = s + 4
s:
	X = i(*H(p.Add(a, base.MemoryEA(m, v(u(W)), 104, 2))))
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(aK+i(u(X)>>3))), 0, 1))))
	if i(u(aL)>>(uint(X&7)%32))&1 != 0 {
		c = d
		goto a
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if Y != 0 {
		W = Y
		t = t + 4
		goto s
	}
i:
	Z = *I(p.Add(a, v(u(e))+172))
	if Z == 0 {
		goto t
	}
	aM = *I(p.Add(a, v(u(l0))+88))
	aa = i(*H(p.Add(a, base.MemoryEA(m, v(u(Z)), 104, 2))))
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(aM+i(u(aa)>>3))), 0, 1))))
	if i(u(aN)>>(uint(aa&7)%32))&1 != 0 {
		c = d
		goto a
	}
t:
	if l2 != 2 {
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 4)))
	g = l0 + 88
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	if u(x) <= u(ab) {
		goto j
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	y = ab
	z = aO
u:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if aP&aQ == 0 {
		goto v
	}
	af = 1
w:
	if af != 0 {
		c = d
		goto a
	}
	aW = Fn22120(m, l0, l4)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	if aW != 0 {
		c = d
		goto a
	}
	aY = *I(p.Add(a, v(u(l0))+204))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 216, 4)))
	if ag == 0 {
		goto c
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 16, 4)))
	if ah == 0 {
		goto c
	}
	ai = ah
x:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	if A == 0 {
		goto c
	}
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 176, 1))))
	if aZ != 0 {
		goto c
	}
	a0 = *I(p.Add(a, v(u(A))+172))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 1256, 4)))
	if ak == 0 {
		goto y
	}
	al = ak
z:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 4, 4)))
	if C == 0 {
		goto A
	}
	h = C
B:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 228, 4)))
	if D == -1 {
		goto k
	}
	a1 = *I(p.Add(a, u(g)))
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a1+i(u(D)>>3))), 0, 1))))
	if i(u(a2)>>(uint(D&7)%32))&1 == 0 {
		goto k
	}
	am = 1
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 244, 1))))
	if a3 != am {
		ap = am
		goto C
	}
k:
	an = *I(p.Add(a, v(u(h))+220))
	if an != 0 {
		h = an
		goto B
	}
A:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 224, 4)))
	if ao != 0 {
		al = ao
		goto z
	}
y:
	ap = 0
C:
	if ap == 0 {
		ai = aj
		goto x
	}
	c = d
	goto a
c:
	a4 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 1))) = b(a4)
	if l6 != 0 {
		goto f
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	a6 = *I(p.Add(a, v(u(l5))+4))
	if a5 == a6 {
		goto e
	}
	a7 = *I(p.Add(a, v(u(l0))+84))
	j = a7
D:
	aq = *I(p.Add(a, v(u(l5))+4))
	ar = *I(p.Add(a, v(u(l5))+8))
	if aq == ar {
		goto f
	}
	k = aq
E:
	a8 = *I(p.Add(a, u(l5)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	as = 2
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a8+a9<<(uint(as)%32)+i(u(k)>>6)&67108860)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(ba+k&255<<(uint(as)%32))), 0, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 556, 4)))
	bd = m.T0[bc].(func(*base.Module, i) i)(m, at)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 156, 4)))
	if bf == bg {
		goto F
	}
	au = k + 1
	if ar == au {
		goto f
	}
	k = au
	goto E
j:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	aS = *I(p.Add(a, v(u(w))+8))
	ae = -1
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4)))
	aV = *I(p.Add(a, v(u(g))+8))
	af = base.B2i32(aR&(aS^ae)&aU&(aV^ae) != 0)
	goto w
v:
	ac = 4
	ad = y + ac
	if u(ad) < u(x) {
		y = ad
		z = z + ac
		goto u
	}
	goto j
e:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bk = Fn22121(m, l0, l9, bj)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	if bk != 0 {
		c = 1
		goto a
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	bn = *I(p.Add(a, v(u(l5))+4))
	if bm == bn {
		goto G
	}
	bo = Fn22120(m, l0, l5)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	if bo == 0 {
		av = 1
		goto H
	}
G:
	av = 2
H:
	*I(p.Add(a, u(l7))) = av
	c = 0
	goto a
f:
	bi = 1
	*B(p.Add(a, u(l8))) = b(bi)
	goto e
F:
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if bh != 0 {
		j = j + 4
		goto D
	}
	goto e
	goto e
}
func Fn22303(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, b, o, c, E, d, F, q, k, r, l, s, t, w, G, H i
	var K, L, x, n, e, y, f, N, O, P, z, Q, g, R, T, h i
	var U, A, V, C, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah i
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax i
	var ay, az i
	var aA, aB, aC j
	_, _, _, _, _, _, _ = E, U, W, af, ak, au, aw
	D = m.G0
	b = D - 176
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	E = base.B2i32(c < 0)
	if c < 0 {
		goto g
	}
	d = c
h:
	if d&1 != 0 {
		goto b
	}
	if d == 0 {
		goto d
	}
	F = *I(p.Add(a, u(l1)))
	if c < 0 {
		goto i
	}
	q = l1
j:
	k = q
	r = d
k:
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if u(l+-65) < 26 {
		goto b
	}
	if base.B2i32(u(l+-48) < 10)|base.B2i32(u(l|32+-97) < 6) == 0 {
		goto b
	}
	s = r + -1
	if s == 0 {
		goto d
	}
	k = k + 1
	r = s
	goto k
e:
	m.G0 = b + 176
	return
d:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	t = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = t
	w = *I(p.Add(a, base.MemoryEA(m, 0, 9687200, 4)))
	G = 36
	H = *I(p.Add(a, base.MemoryEA(m, 36, 9687200, 4)))
	K = 32
	L = *I(p.Add(a, base.MemoryEA(m, 32, 9687200, 4)))
	x = o
	n = c
	e = t
l:
	if base.I32_extend8_s(n) < 0 {
		goto m
	}
	y = n & 255
n:
	if u(y) <= u(e) {
		goto e
	}
	f = Fn15194(m, b+24)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+-12)), 0, 4)))
	z = b + G + P
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	*I(p.Add(a, u(z))) = Q&-75 | 8
	g = Fn7955(m, b+12, l1, e, 2, b+175)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = i(*S(p.Add(a, v(u(b))+23)))
	U = base.B2i32(h < 0)
	if h < 0 {
		goto o
	}
	A = g
p:
	V = *I(p.Add(a, v(u(b))+16))
	if h < 0 {
		goto q
	}
	C = h
r:
	W = Fn9639(m, b+K, A, C)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto s
	}
	ac = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < ac {
		goto t
	}
	ad = *I(p.Add(a, u(g)))
	ae = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, ad, ae&2147483647)
	a = m.M
t:
	af = Fn8098(m, f, b+12)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = i(*S(p.Add(a, v(u(b))+12)))
	Fn7959(m, l0, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = w
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(w+-12)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+aq)), 0, 4))) = L
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = 9686584
	*I(p.Add(a, v(u(b))+32)) = H
	ar = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 79, 1))))
	if -1 < ar {
		goto u
	}
	as = *I(p.Add(a, v(u(b))+68))
	at = *I(p.Add(a, v(u(b))+76))
	Fn9018(m, as, at&2147483647)
	a = m.M
u:
	*I(p.Add(a, v(u(b))+36)) = 9686480
	au = Fn8423(m, b+40)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto f
	}
	aw = Fn8075(m, b+88)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto f
	}
	ay = *I(p.Add(a, v(u(l1))+4))
	az = i(*B(p.Add(a, v(u(l1))+11)))
	x = ay
	n = az
	e = e + 2
	goto l
b:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = 0
	goto e
g:
	d = o
	goto h
i:
	q = F
	goto j
m:
	y = x
	goto n
c:
	am = i(m.ExcTag)
	aC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < an {
		goto v
	}
	ao = *I(p.Add(a, u(l0)))
	ap = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, ao, ap&2147483647)
	a = m.M
v:
	{
		m.ExcTag = u(am)
		m.ExcVals[0] = v(aC)
		m.ExcPending = 1
	}
f:
	return
a:
	aj = i(m.ExcTag)
	aB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ak = Fn15197(m, f)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	{
		m.ExcTag = u(aj)
		m.ExcVals[0] = v(aB)
		m.ExcPending = 1
	}
	goto c
s:
	Y = i(m.ExcTag)
	aA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
	if -1 < Z {
		goto w
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ab = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, aa, ab&2147483647)
	a = m.M
w:
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(aA)
		m.ExcPending = 1
	}
	goto a
o:
	A = T
	goto p
q:
	C = V
	goto r
}
func Fn25076(m *base.Module, l0 int32) {
	a := m.M
	var W, b, X, Y, f, Z, aa, z, ab, ac, ad, ae, af, ag, ah, ai i
	var A, aj, ak, al, am, an, ao, ap, C, D, c, aq, ar, g, E, as i
	var h, F, at, l, G, d, H, n, K, o, au, q, r, av, s, t i
	var L, N, O, aw, ax, P, ay, az, aA, aB, w, x, e, Q, y, aC i
	var R, aD, S, T, V, aE, aF, aG, aH, aI, aJ, aK i
	var aL j
	_, _, _, _, _, _ = Z, af, ak, aE, aH, aJ
	W = m.G0
	b = W - 48
	m.G0 = b
	X = Fn24124(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 12, 4)))
	Z = Fn29153(m, l0, 2, 786938, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(6932), 4)))))
	if z == 0 {
		goto e
	}
	Fn62421(m, z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
e:
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6532, 1))))
	Fn26363(m, l0, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 9220, 4)))
	if ae == 0 {
		goto f
	}
	af = Fn65054(m, l0, l0+9208)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
f:
	Fn25068(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(6288), 4)))))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 5300, 1))))
	if ai != 0 {
		goto g
	}
	if A&255 == 0 {
		goto b
	}
	aj = *I(p.Add(a, v(u(f))+v(k[6])))
	if aj == 0 {
		goto b
	}
	ak = 0
	al = *I(p.Add(a, base.MemoryEA(m, 0, 17704372, 4)))
	*I(p.Add(a, k[7])) = al + 1
h:
	ap = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(6288), 4)))))
	if ap != 0 {
		goto b
	}
	C = *I(p.Add(a, v(u(l0))+v(k[8])))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	c = Fn9626(m, b+32)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = 0
	E = Fn64572(m, ar, 65536, g, g)
	a = m.M
	if E == g {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = 3
i:
	as = *I(p.Add(a, u(c)))
	h = 0
	F = Fn64572(m, as, 2, h, h)
	a = m.M
	if F == h {
		goto j
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = 10914
j:
	at = *I(p.Add(a, u(c)))
	l = 0
	G = Fn64572(m, at, 128, l, l)
	a = m.M
	if G == l {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = 768
k:
	d = 31
l:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[9]))), 0, 1))))
	if H == 47 {
		goto c
	}
	if H == 92 {
		goto c
	}
	n = -1
	K = d + n
	if K != n {
		d = K
		goto l
	}
	o = n
m:
	au = *I(p.Add(a, u(c)))
	q = 0
	r = Fn64572(m, au, 64, q, q)
	a = m.M
	if r == q {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = 30 - o
	*I(p.Add(a, u(r))) = o + 505722
n:
	av = *I(p.Add(a, u(c)))
	s = 0
	t = Fn64572(m, av, 256, s, s)
	a = m.M
	if t == s {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = 14
	*I(p.Add(a, u(t))) = 269816
o:
	if D != 0 {
		goto p
	}
	L = 469609
q:
	N = *I(p.Add(a, v(u(l0))+1072))
	if N != 0 {
		goto r
	}
	O = 468398
s:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 60, 4)))
	ax = *I(p.Add(a, v(u(l0))+v(k[10])))
	P = *I(p.Add(a, v(u(l0))+v(k[11])))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 72, 4)))
	if ay != 3 {
		goto t
	}
	V = P + 76
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = V
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = aw
	*I(p.Add(a, v(u(b))+8)) = L
	*I(p.Add(a, v(u(b))+4)) = O
	*I(p.Add(a, u(b))) = ax
	aE = Fn9627(m, c, 10914, b)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto v
	}
	aJ = Fn9629(m, c)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
a:
	return
g:
	am = 0
	an = *I(p.Add(a, base.MemoryEA(m, 0, 17704372, 4)))
	*I(p.Add(a, k[7])) = an + 1
	if A&255 == am {
		goto b
	}
	ao = *I(p.Add(a, v(u(f))+v(k[6])))
	if ao == 0 {
		goto b
	}
	goto h
c:
	o = d
	goto m
p:
	L = D
	goto q
r:
	O = N
	goto s
t:
	az = 0
	aA = *I(p.Add(a, base.MemoryEA(m, 0, 17708184, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 52, 4)))
	w = 1105
	x = az
	e = -40
w:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[4]))), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[5]))), 0, 4)))
	if w < y {
		goto d
	}
	if Q+y <= w {
		goto d
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 4, 4)))
	R = 2
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC+(w-y)<<(uint(R)%32)+x<<(uint(R)%32))), 0, 4)))
	T = aD
x:
	V = T
	goto u
y:
	T = 433701
	goto x
d:
	S = e + 4
	if S != 0 {
		x = Q + x
		e = S
		goto w
	}
	goto y
v:
	aG = i(m.ExcTag)
	aL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aH = Fn9629(m, c)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(aL)
		m.ExcPending = 1
	}
	goto a
}
func Fn25884(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, h, f, l, g, n, o, q, b, d, e, r, s, t i
	var c, w j
	k = m.G0
	if l1 == 0 {
		return 0
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 520, 4)))
	if h != 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	g = *I(p.Add(a, v(u(f))+4))
	if u(l-g) < 176 {
		goto c
	}
	*I(p.Add(a, v(u(f))+4)) = g + 176
	b = g
d:
	if b != 0 {
		d = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = d
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4))) = d
		c = 0
		*J(p.Add(a, v(u(b))+92)) = c
		*I(p.Add(a, v(u(b))+84)) = d
		*J(p.Add(a, v(u(b))+76)) = c
		*I(p.Add(a, v(u(b))+68)) = d
		*J(p.Add(a, v(u(b))+60)) = c
		*I(p.Add(a, v(u(b))+52)) = d
		*J(p.Add(a, v(u(b))+44)) = c
		e = *I(p.Add(a, v(u(l0))+12))
		*J(p.Add(a, base.MemoryEA(m, v(u(b+113)), 0, 8))) = c
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 8))) = c
		*J(p.Add(a, base.MemoryEA(m, v(u(b+152)), 0, 8))) = c
		*J(p.Add(a, base.MemoryEA(m, v(u(b+144)), 0, 8))) = c
		*J(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8))) = c
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 8))) = c
		*I(p.Add(a, v(u(b))+104)) = e
		*I(p.Add(a, v(u(b))+88)) = e
		*I(p.Add(a, v(u(b))+72)) = e
		*I(p.Add(a, v(u(b))+56)) = e
		*I(p.Add(a, v(u(b))+40)) = e
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 172, 4))) = d
		r = *I(p.Add(a, v(u(l0))+12))
		*I(p.Add(a, v(u(b))+160)) = r
		*J(p.Add(a, v(u(b))+164)) = c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = l1
	*I(p.Add(a, u(b))) = 100
	w = *J(p.Add(a, v(u(l1))+48))
	*J(p.Add(a, v(u(b))+8)) = w
	return b
b:
	s = Fn25889(m, l0, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return s
c:
	n = Fn52150(m, f, 176)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		b = n
		goto d
	}
	m.ExcPending = 0
	m.G0 = k
	Fn8954(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn25889(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, d, N, y, n, z, O, P, A, k, Q, f, R, S, l, T i
	var o, U, V, W, c, g, h, X, Y, Z, C, aa, ab, D, ac, E i
	var q, ad, ae, af, F, r, s, ag, t, G, ah, ai, aj, ak, w, al i
	var am, an, ao, ap, aq, x, ar, H i
	var e, as, at, K, au, av j
	_, _ = al, ao
	L = m.G0
	d = L - 48
	m.G0 = d
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if N == y {
		H = 0
		goto c
	}
	n = 0
	z = y
d:
	O = *I(p.Add(a, u(l1)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	A = 2
	k = z + -1
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(O+P<<(uint(A)%32)+i(u(k)>>6)&67108860)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(Q+k&255<<(uint(A)%32))), 0, 4)))
	if n != 0 {
		goto e
	}
	R = Fn25884(m, l0, f)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	x = R
f:
	ar = *I(p.Add(a, v(u(l1))+4))
	if k != ar {
		n = x
		z = k
		goto d
	}
	H = x
c:
	m.G0 = d + 48
	return H
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	o = *I(p.Add(a, v(u(l))+4))
	if u(T-o) < 176 {
		goto g
	}
	*I(p.Add(a, v(u(l))+4)) = o + 176
	c = o
h:
	if c != 0 {
		g = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = g
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4))) = g
		e = 0
		*J(p.Add(a, v(u(c))+92)) = e
		*I(p.Add(a, v(u(c))+84)) = g
		*J(p.Add(a, v(u(c))+76)) = e
		*I(p.Add(a, v(u(c))+68)) = g
		*J(p.Add(a, v(u(c))+60)) = e
		*I(p.Add(a, v(u(c))+52)) = g
		*J(p.Add(a, v(u(c))+44)) = e
		h = *I(p.Add(a, v(u(l0))+12))
		*J(p.Add(a, base.MemoryEA(m, v(u(c+113)), 0, 8))) = e
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 8))) = e
		*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = e
		*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = e
		*J(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 8))) = e
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 8))) = e
		*I(p.Add(a, v(u(c))+104)) = h
		*I(p.Add(a, v(u(c))+88)) = h
		*I(p.Add(a, v(u(c))+72)) = h
		*I(p.Add(a, v(u(c))+56)) = h
		*I(p.Add(a, v(u(c))+40)) = h
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4))) = g
		X = *I(p.Add(a, v(u(l0))+12))
		*I(p.Add(a, v(u(c))+160)) = X
		*J(p.Add(a, v(u(c))+164)) = e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = n
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 60, 1))))
	if Y != 1 {
		goto i
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 520, 4)))
	C = Fn25889(m, l0, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = C
	ab = *I(p.Add(a, v(u(f))+56))
	if ab != 0 {
		goto j
	}
	D = 3
k:
	ac = i(*B(p.Add(a, v(u(f))+60)))
	if ac != 0 {
		goto l
	}
	E = 2
m:
	r = E
	s = C
b:
	*I(p.Add(a, u(c))) = r
	as = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	ag = *I(p.Add(a, v(u(c))+32))
	at = *J(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 8)))
	K = as | at
	*J(p.Add(a, v(u(c))+8)) = K
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 1060, 4)))
	if t == 0 {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = K
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4))) = d + 27
	G = 0
	*I(p.Add(a, v(u(d))+40)) = G
	*I(p.Add(a, v(u(d))+36)) = 14888
	*I(p.Add(a, v(u(d))+32)) = G
	*I(p.Add(a, v(u(d))+28)) = 14889
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 308, 4)))
	au = *J(p.Add(a, v(u(d))+28))
	*J(p.Add(a, u(d))) = au
	av = *J(p.Add(a, v(u(d))+36))
	*J(p.Add(a, v(u(d))+8)) = av
	aj = m.T0[ai].(func(*base.Module, i, i, i, i, i) i)(m, t, d+8, d+44, d, d+16)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	w = c + 56
	al = Fn25243(m, aj, w)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = 0
	*B(p.Add(a, v(u(d))+36)) = b(an)
	ao = Fn25886(m, l0, c, w, d+36)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn25895(m, w)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
n:
	x = c
	goto f
a:
	return 0
g:
	U = Fn52150(m, l, 176)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		c = U
		goto h
	}
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	q = Fn25884(m, l0, f)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = q
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 472, 1))))
	if ae != 0 {
		r = 1
		s = q
		goto b
	}
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 494, 1))))
	if af != 0 {
		goto o
	}
	F = 0
p:
	r = F
	s = q
	goto b
j:
	D = 2
	goto k
l:
	E = D
	goto m
o:
	F = 101
	goto p
}
func Fn26039(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, z, c, f, A, C, D, E, F, G, H, K, n, L, N, O i
	var P, Q, R, S, o, q, T, U, V, W, X, Y, Z, aa, ab, ac i
	var ad, g, ae, af, ag, ah, ai, h, aj, ak, al, am, an, ao, e, k i
	var ap, aq, ar, as, r, s, at, au, av, aw, ax, ay, az, aA, aB, t i
	var w, aC, aD, aE, d i
	var aF, x, aG, aH, aI, y, aJ, aK j
	_, _, _ = N, ab, ag
	l = l2
	z = m.G0
	c = z - 144
	m.G0 = c
	f = -1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 116, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 2 {
		d = f
		goto b
	}
	F = *I(p.Add(a, u(l1)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 672, 4)))
	H = m.T0[G].(func(*base.Module, i) i)(m, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	n = *I(p.Add(a, u(l1)))
	if H != 11 {
		goto c
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 668, 4)))
	N = m.T0[L].(func(*base.Module, i) i)(m, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 116, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	R = Fn25983(m, l3, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	o = c + 132
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 0
	q = c + 140
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(l)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4))) = R
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = aF
	T = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = T
	x = 1
	*J(p.Add(a, v(u(c))+124)) = x
	*J(p.Add(a, v(u(c))+8)) = x
	U = Fn25989(m, l3, l0, c+8)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	d = U
b:
	m.G0 = c + 144
	return d
a:
	return 0
c:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 672, 4)))
	X = m.T0[W].(func(*base.Module, i) i)(m, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 1 {
		d = f
		goto b
	}
	Z = *I(p.Add(a, u(l1)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 668, 4)))
	ab = m.T0[aa].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 116, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	ae = *I(p.Add(a, u(l1)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 668, 4)))
	ag = m.T0[af].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *I(p.Add(a, v(u(l1))+116))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 4, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 188, 4)))
	aG = m.T0[ak].(func(*base.Module, i) j)(m, g)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if aG&-2305843009213693953 == 0 {
		goto d
	}
	e = g
	k = h
e:
	ap = Fn26745(m, l1, e, k)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto f
	}
	ar = Fn25983(m, l3, e)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	r = c + 112
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = 0
	s = c + 120
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(l)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4))) = ar
	aI = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = aI
	at = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 4))) = at
	y = 1
	*J(p.Add(a, v(u(c))+104)) = y
	*J(p.Add(a, v(u(c))+32)) = y
	au = Fn25989(m, l3, l0, c+32)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	d = au
	goto b
d:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 188, 4)))
	aH = m.T0[an].(func(*base.Module, i) j)(m, h)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if aH&-2305843009213693953 == 0 {
		d = f
		goto b
	}
	e = h
	k = g
	goto e
f:
	aw = Fn26746(m, l1, e, k)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		d = f
		goto b
	}
	ay = Fn25983(m, l3, e)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4))) = ay
	aA = Fn25983(m, l3, k)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	t = c + 88
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = 1
	w = c + 96
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(l)
	*I(p.Add(a, v(u(c))+92)) = aA
	aJ = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = aJ
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = aC
	*I(p.Add(a, v(u(c))+80)) = 2
	*I(p.Add(a, v(u(c))+84)) = c + 100
	aK = *J(p.Add(a, v(u(c))+80))
	*J(p.Add(a, v(u(c))+56)) = aK
	aD = Fn25989(m, l3, l0, c+56)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	d = aD
	goto b
}
func Fn26069(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64, l6 int32) int32 {
	a := m.M
	var F, c, o, d, G, g, H, ay, az, aA, h, K, L, N, O, P j
	var Q, b, k, e, q, R, S, T, l, U, aB, V, r, s, t, W j
	var X, Y, Z, w, aa, ab, ac, ad, ae, af j
	var aC, n, aD, aE, x, ag, y, ah, ai, z, aF, aj, ak, al, aG, aH i
	var am, aI, A, an, ao, ap, B, aJ, aq, ar, as, aK, aL, at, aM, aN i
	var C, au, av, D, aO, aw, ax, E, aP, aQ, f i
	_ = aQ
	F = 0
	aC = m.G0
	n = aC - 16
	m.G0 = n
	c = l4 & (F - l4)
	if base.B2i32(c == F) == 0 {
		goto g
	}
	f = 0
a:
	m.G0 = n + 16
	return f
g:
	o = c
h:
	d = o | l3
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8))) = d
	aD = Fn26070(m, l6+8, n+8)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	if aD == 0 {
		goto d
	}
	G = d & l2
	if G == 0 {
		goto d
	}
	g = G
i:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	H = base.I64_ctz(g)
	ag = base.I32_wrap_i64(H) << 6
	y = x + ag
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 8)))
	if ay&l1 == 0 {
		A = x
		goto e
	}
	ah = *I(p.Add(a, v(u(y))+12))
	ai = *I(p.Add(a, v(u(y))+16))
	if ah == ai {
		A = x
		goto e
	}
	z = ah
j:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	ak = aF + aj<<4
	az = *J(p.Add(a, base.MemoryEA(m, v(u(ak)), 8, 8)))
	if az&l1 == 0 {
		goto f
	}
	aA = *J(p.Add(a, u(ak)))
	if aA&d == 0 {
		goto f
	}
	al = 1
	aG = Fn26068(m, l6, l1, d, i(u(aj)>>(uint(al)%32)))
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	if aG != 0 {
		f = al
		goto a
	}
f:
	am = z + 4
	if am != ai {
		z = am
		goto j
	}
	aI = *I(p.Add(a, v(u(l0))+4))
	A = aI
e:
	an = A + ag
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 4, 4)))
	if ao == ap {
		goto k
	}
	B = ao
l:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	ar = aJ + aq<<4
	h = *J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8)))
	if h&(0-h) != j(1)<<(uint(H)%64) {
		goto c
	}
	if h&d != h {
		goto c
	}
	K = *J(p.Add(a, base.MemoryEA(m, v(u(ar)), 8, 8)))
	if K&l1 != K {
		goto c
	}
	as = 1
	aK = Fn26068(m, l6, l1, d, i(u(aq)>>(uint(as)%32)))
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	if aK != 0 {
		f = as
		goto a
	}
c:
	at = B + 4
	if at != ap {
		B = at
		goto l
	}
k:
	L = (g + -1) & g
	if L != 0 {
		g = L
		goto i
	}
d:
	N = (o - l4) & l4
	if base.B2i32(N == 0) == 0 {
		o = N
		goto h
	}
	O = l5 | l4
	P = O | l3
	Q = -1
	b = c
	k = 0
	e = Q
m:
	q = b | l3
	if e&b != e {
		S = b
		T = 0
		goto n
	}
	R = b & (e ^ -1)
	if R == 0 {
		ab = k
		goto o
	}
	S = R
	T = k
n:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	aN = *I(p.Add(a, v(u(l0))+4))
	l = S
	U = T
p:
	C = aN + base.I32_wrap_i64(base.I64_ctz(l))<<6
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 24, 8)))
	V = aB | U
	au = *I(p.Add(a, u(C)))
	av = *I(p.Add(a, v(u(C))+4))
	if au == av {
		w = V
		goto q
	}
	r = V
	D = au
r:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	aw = aM + aO<<4
	s = *J(p.Add(a, base.MemoryEA(m, v(u(aw)), 8, 8)))
	t = 0
	if s&(P|r) == t {
		goto s
	}
	W = t
t:
	X = *J(p.Add(a, u(aw)))
	if X&q == X {
		goto u
	}
	Y = 0
v:
	Z = Y | r
	ax = D + 4
	if ax != av {
		r = Z
		D = ax
		goto r
	}
	w = Z
q:
	aa = (l + -1) & l
	if base.B2i32(aa == 0) == 0 {
		l = aa
		U = w
		goto p
	}
	ab = w
o:
	ac = ab & (P ^ Q)
	E = Fn26069(m, l0, l1, l2, q, ac, O&(q^-1), l6)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	if E != 0 {
		f = E
		goto a
	}
	aQ = base.B2i32(b&c == 0)
	if b&c == 0 {
		goto w
	}
	ad = e
x:
	if b&c == 0 {
		goto y
	}
	ae = k
z:
	af = (b - l4) & l4
	if af != 0 {
		b = af
		k = ae
		e = ad
		goto m
	}
	f = E
	goto a
b:
	return 0
s:
	W = s & (t - s)
	goto t
u:
	Y = W
	goto v
w:
	ad = b
	goto x
y:
	ae = ac
	goto z
}
func Fn26460(m *base.Module, l0 int32) int32 {
	a := m.M
	var C, d, D, c, E, F, G, H, o, f, K, L, g, N, h, O i
	var P, Q, R, k, S, T, V, W, X, Y, Z, aa, ab, ac, ad, ae i
	var af, q, e, ag, ah, ai, r, aj, ak, al, am, an, ao, ap, aq, ar i
	var as, at, au, av, aw, ax, ay, s, az, t, aA, aB, aC, aD, w, aE i
	var aF, aG, aH, aI, l, aJ, x, aK, aL, aM, y, aN, aO, aP, aQ, n i
	var aR, aS, aT, aU, aV, z, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 i
	var a6, A, a7, a8, a9, ba, bb, bc, bd, be, bf i
	var bg j
	_, _, _, _, _ = ac, aL, aP, aT, bc
	C = m.G0
	d = C - 16
	m.G0 = d
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if D != 0 {
		goto d
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	E = *I(p.Add(a, v(u(l0))+4))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if F != 1 {
		goto b
	}
	G = *I(p.Add(a, v(u(l0))+8))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	if H != 1 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if o != 0 {
		h = o
		goto e
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 584, 4)))
	if f == 0 {
		goto b
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 76, 4)))
	g = m.T0[L].(func(*base.Module, i) i)(m, f)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+28)) = g
	if g == 0 {
		goto b
	}
	h = g
e:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	Q = m.T0[P].(func(*base.Module, i) i)(m, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto b
	}
	k = *I(p.Add(a, v(u(c))+28))
	if k == 0 {
		goto b
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4)))
	m.T0[T].(func(*base.Module, i))(m, k)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 576, 1))) = b(W)
b:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	if Y != 1 {
		goto f
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = bg
	ac = Fn25120(m, aa, d+8, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
f:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if q == 0 {
		goto g
	}
	e = q
h:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 28, 4)))
	m.T0[ah].(func(*base.Module, i))(m, e)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	if r != 0 {
		e = r
		goto h
	}
g:
	Fn24135(m, af)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 560, 4)))
	Fn25478(m, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 1))))
	if an != 1 {
		goto i
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	aq = *I(p.Add(a, v(u(l0))+20))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	Fn26116(m, ap, ar, at, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
i:
	ax = *I(p.Add(a, v(u(l0))+20))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 1084, 1))) = b(s)
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	if t == s {
		goto j
	}
	aA = *I(p.Add(a, v(u(l0))+20))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	Fn15025(m, aB+776, 2, t)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
j:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	if w == 0 {
		goto k
	}
	aE = *I(p.Add(a, v(u(l0))+20))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	Fn15025(m, aF+776, 2, w)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
k:
	aH = *I(p.Add(a, v(u(l0))+20))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	l = aI + 3128
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if aJ&15 != 0 {
		goto l
	}
	x = 0
	aK = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l, i(4), 4))), base.Ui32(x), base.Ui32(i(10))))
	if aK == x {
		goto m
	}
l:
	aL = Fn9547(m, l, 0)
	a = m.M
m:
	aM = *I(p.Add(a, v(u(l0))+20))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 1024, 4))) = aO
	aP = Fn9550(m, y+3128)
	a = m.M
	aQ = *I(p.Add(a, v(u(l0))+20))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 1032, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 1036, 4)))
	aT = Fn26109(m, n, aR, aS)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *I(p.Add(a, v(u(l0))+20))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 5884, 4))) = aX
	aY = *I(p.Add(a, v(u(l0))+52))
	Fn26447(m, aY, z)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *I(p.Add(a, v(u(c))+20))
	if a0 != 2 {
		goto n
	}
	*I(p.Add(a, v(u(c))+20)) = 4
n:
	a1 = *I(p.Add(a, v(u(l0))+4))
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 1))))
	if a2 != 0 {
		goto c
	}
	a3 = *I(p.Add(a, v(u(c))+560))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 4, 4)))
	if a4 != 91 {
		goto c
	}
	a5 = *I(p.Add(a, v(u(l0))+20))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 4)))
	A = Fn24176(m, a6)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *I(p.Add(a, v(u(c))+560))
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 592, 1))))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 156, 4)))
	bc = m.T0[bb].(func(*base.Module, i, i, i) i)(m, A, a8+432, a9)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
c:
	bf = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 593, 1))) = b(bf)
d:
	m.G0 = d + 16
	return l0
a:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	return 0
}
func Fn26530(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, x, y, z, A, C, D, E, F, G, H, J, K, L, N, O i
	var k, P, l, n, d, e, Q, R, o, S, T, U, V, W, X, Y i
	var Z, aa, ab, ac, ad, c, ae, af, ag, ah, f, ai, q, aj, ak, al i
	var am, an, ao, ap, aq, r, ar, g, h, j, as, s, at, t, au, av i
	var aw, ax, ay, az, aA, aB, aC, aD, b i
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 116, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 2 {
		goto e
	}
	A = *I(p.Add(a, u(l1)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 116, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 3 {
		goto c
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 1))))
	if F != 1 {
		goto c
	}
e:
	G = *I(p.Add(a, u(l1)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 668, 4)))
	J = m.T0[H].(func(*base.Module, i) i)(m, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 116, 4)))
	N = *I(p.Add(a, u(l1)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 668, 4)))
	k = m.T0[O].(func(*base.Module, i) i)(m, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if k == 0 {
		goto f
	}
	l = 0
	if J != 0 {
		goto g
	}
	n = l
h:
	d = n
	e = l
i:
	Q = Fn26578(m, l0, l1, e, l2, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		b = 1
		goto b
	}
	o = e + 1
	if k != o {
		d = d + 4
		e = o
		goto i
	}
f:
	S = i(*B(p.Add(a, v(u(l1))+108)))
	if S != 1 {
		b = 0
		goto b
	}
	T = *I(p.Add(a, u(l1)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 764, 4)))
	m.T0[U].(func(*base.Module, i, i))(m, l1, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	return 0
d:
	return 0
b:
	return b
c:
	W = *I(p.Add(a, u(l1)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 116, 4)))
	Y = m.T0[X].(func(*base.Module, i) i)(m, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 16 {
		goto j
	}
	aa = *I(p.Add(a, u(l1)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 532, 4)))
	ac = m.T0[ab].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto d
	}
	c = 0
k:
	ae = *I(p.Add(a, u(l1)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 540, 4)))
	ag = m.T0[af].(func(*base.Module, i, i) i)(m, l1, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	f = Fn26578(m, l0, l1, c, l2, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if f != 0 {
		b = f
		goto b
	}
	q = c + 1
	aj = *I(p.Add(a, u(l1)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 532, 4)))
	al = m.T0[ak].(func(*base.Module, i) i)(m, l1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if u(al) <= u(q) {
		b = f
		goto b
	}
	c = q
	goto k
a:
	return 0
g:
	n = L
	goto h
j:
	an = *I(p.Add(a, u(l1)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 116, 4)))
	ap = m.T0[ao].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 12 {
		goto l
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 164, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if ar == 0 {
		goto d
	}
	g = 0
	h = r
m:
	j = Fn26578(m, l0, l1, g, l2, h+4)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if j != 0 {
		b = j
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if at == 0 {
		b = j
		goto b
	}
	g = g + 1
	h = s
	goto m
l:
	t = 0
	au = *I(p.Add(a, u(l1)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 116, 4)))
	aw = m.T0[av].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 15 {
		b = t
		goto b
	}
	ay = *I(p.Add(a, u(l1)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 672, 4)))
	aA = m.T0[az].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if 2 < u(aA+-2) {
		b = t
		goto b
	}
	aC = Fn26578(m, l0, l1, 0, l2, l1+164)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	b = aC
	goto b
}
func Fn26578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, b, f, g, h, j, d, k, l, n, o, q, r, s, t, c i
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	m.T0[g].(func(*base.Module, i, i, i, i, i))(m, b+8, l3, f, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	switch j {
	case 0:
		c = 1
		goto b
	case 1:
		goto d
	default:
	}
	r = *I(p.Add(a, u(l4)))
	s = Fn26530(m, l0, r, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = s
b:
	m.G0 = b + 16
	return c
a:
	return 0
d:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 1105, 1))))
	if l != 1 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5884, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	if o == 3 {
		goto c
	}
	Fn24138(m, l0, l4, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	*I(p.Add(a, u(l4))) = d
	c = 0
	goto b
}
func Fn27325(m *base.Module, l0 int32) {
	a := m.M
	var A, d, b, f, k, c, l, B, n, o, e, C, q, g, h, r i
	var D, s, E, t, w, x, y, F, G, j, z i
	A = m.G0
	d = A - 16
	m.G0 = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	if f == 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 148, 4)))
	if k == 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = f
	c = k + 20
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	o = Fn9494(m, l, B, n)
	a = m.M
	if o != 0 {
		goto c
	}
	e = l + n<<2
d:
	C = *I(p.Add(a, v(u(c))+4))
	q = *I(p.Add(a, v(u(c))+8))
	g = C + q<<2
	if e != g {
		goto e
	}
a:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 576, 4)))
	t = E + -1
	*I(p.Add(a, v(u(b))+576)) = t
	if t != 0 {
		goto b
	}
	w = 0
	*I(p.Add(a, v(u(b))+32)) = w
	x = 18399584
	*I(p.Add(a, v(u(b))+16)) = x
	*I(p.Add(a, v(u(b))+12)) = x
	y = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = w
	F = *I(p.Add(a, v(u(b))+24))
	*I(p.Add(a, v(u(b))+20)) = F
	Fn14756(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto f
	}
	if y == 0 {
		goto b
	}
	j = y
g:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	Fn9058(m, j)
	a = m.M
	if z != 0 {
		j = z
		goto g
	}
b:
	m.G0 = d + 16
	return
e:
	h = e + 4
	if h == g {
		s = q
		goto h
	}
	r = g - h
	if r == 0 {
		goto i
	}
	base.MemoryCopy(m, e, h, r)
i:
	D = *I(p.Add(a, v(u(c))+8))
	s = D
h:
	*I(p.Add(a, v(u(c))+8)) = s + -1
	goto a
c:
	e = o
	goto d
f:
	return
}
func Fn28135(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, y, z, l, Q, R, S, A, T, n, o, C, D, E, q, U i
	var V, W, e, f, c, g, X, Y, t, r, w, F, G, Z, d, aa i
	var H, ab, K, L, ac, ad, ae, x, s, af, ag, N, ah, ai, aj, ak i
	var O, al, am, an, ao, ap, aq, h i
	var ar, as, at, au, av, aw j
	P = m.G0
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 424, 8)))
	y = l2 | base.B2i32(ar == 2)
	z = *I(p.Add(a, v(u(l0))+184))
	if z == 0 {
		goto i
	}
	l = z
j:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 172, 4)))
	if Q == 0 {
		goto k
	}
	R = Fn28135(m, l, l1, y)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto e
	}
k:
	A = *I(p.Add(a, u(l)))
	if A != 0 {
		l = A
		goto j
	}
i:
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 541, 1))))
	if T != 0 {
		goto c
	}
	n = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5884, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	if C == 3 {
		e = n
		f = n
		c = n
		g = n
		goto f
	}
	D = *I(p.Add(a, v(u(l1))+12))
	E = *I(p.Add(a, v(u(o))+8))
	if D != E {
		goto l
	}
	q = 0
	e = q
	f = q
	c = q
	g = q
f:
	as = *J(p.Add(a, v(u(l0))+424))
	if (base.B2i32(as != 0)|y)&1 == 0 {
		goto m
	}
	X = Fn28136(m, l1, l0, l0+220)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto d
	}
	if X != 0 {
		goto g
	}
m:
	t = l0 + 184
h:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if r == 0 {
		goto n
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 220, 4)))
	if w == 0 {
		t = r
		goto h
	}
	F = *I(p.Add(a, v(u(l0))+220))
	if F == 0 {
		K = w
		goto o
	}
	G = Fn9798(m, 200)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto d
	}
	if G == 0 {
		goto p
	}
	d = Fn10092(m, G, F, w)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto d
	}
	H = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 196, 4))) = H
	*I(p.Add(a, u(d))) = 9761284
	*I(p.Add(a, v(u(d))+188)) = 14814388
	*I(p.Add(a, v(u(d))+184)) = H
	*I(p.Add(a, v(u(d))+192)) = d + 188
	ab = 1
	*B(p.Add(a, v(u(d))+176)) = b(ab)
	K = d
o:
	*I(p.Add(a, v(u(l0))+220)) = K
	t = r
	goto h
e:
	return 1
a:
	return 0
b:
	return h
d:
	ap = i(m.ExcTag)
	av = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = P
	if c == 0 {
		goto q
	}
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aw
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = aq
	*I(p.Add(a, v(u(l1))+8)) = g
	*I(p.Add(a, v(u(l1))+20)) = e
	*I(p.Add(a, v(u(l1))+12)) = f
q:
	{
		m.ExcTag = u(ap)
		m.ExcVals[0] = v(av)
		m.ExcPending = 1
	}
	goto a
c:
	x = 0
	s = *I(p.Add(a, v(u(l0))+220))
	if s == x {
		h = x
		goto b
	}
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 103, 1))))
	if af != 0 {
		h = x
		goto b
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4324, 4)))
	*I(p.Add(a, v(u(l1))+v(k[12]))) = 263795
	N = l0 + 220
	ah = *I(p.Add(a, u(s)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 44, 4)))
	aj = m.T0[ai].(func(*base.Module, i, i, i) i)(m, s, l1, N)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto e
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 544, 4)))
	an = m.T0[am].(func(*base.Module, i, i) i)(m, O, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		h = 1
		goto b
	}
	*I(p.Add(a, v(u(l1))+v(k[12]))) = ag
	return 0
l:
	*I(p.Add(a, v(u(l1))+12)) = E
	U = *I(p.Add(a, v(u(l1))+8))
	V = *I(p.Add(a, v(u(o))+4))
	*I(p.Add(a, v(u(l1))+8)) = V
	W = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+20)) = C
	e = W
	f = D
	c = o
	g = U
	goto f
n:
	ad = 1
	*B(p.Add(a, v(u(l0))+541)) = b(ad)
	if c == 0 {
		goto c
	}
	au = *J(p.Add(a, v(u(l1))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = au
	ae = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = ae
	*I(p.Add(a, v(u(l1))+8)) = g
	*I(p.Add(a, v(u(l1))+20)) = e
	*I(p.Add(a, v(u(l1))+12)) = f
	goto c
g:
	L = 1
	if c == 0 {
		h = L
		goto b
	}
	at = *J(p.Add(a, v(u(l1))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = at
	ac = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = ac
	*I(p.Add(a, v(u(l1))+8)) = g
	*I(p.Add(a, v(u(l1))+20)) = e
	*I(p.Add(a, v(u(l1))+12)) = f
	h = L
	goto b
p:
	*I(p.Add(a, v(u(l0))+220)) = 0
	goto g
	goto a
}
func Fn28201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var am, an, ao, b, f, c, T, s, t, w, x, y, z, ap, A, B i
	var d, C, g, D, E, F, U, G, aq, e, K, ar, as, V, W, L i
	var N, X, at, Y, O, au, Z, av, aa, ab, n, o, aw, P, Q, ax i
	var ay, k, az, ac, q, ad, aA, ae, af, ag, r, R, ah, ai, aj, h i
	var aB, ak, al, l, S i
	var aC, aD, aE, aF j
	_, _ = ap, aq
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1828, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 36, 4)))
	ao = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 2))))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(an+ao<<2)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	T = f + c<<3
	if c == 0 {
		d = f
		goto d
	}
	s = c
	t = f
e:
	w = i(u(s) >> 1)
	x = t + w<<3
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	z = *I(p.Add(a, u(x)))
	ap = base.B2i32(u(y+z) < u(l2))
	if u(y+z) < u(l2) {
		goto f
	}
	A = t
g:
	if u(y+z) < u(l2) {
		goto h
	}
	B = w
i:
	if B != 0 {
		s = B
		t = A
		goto e
	}
	d = A
d:
	if d == T {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = l3 + l2
	if u(g) < u(C) {
		goto b
	}
	D = d
	E = (T - d) >> 3
j:
	F = i(u(E) >> 1)
	U = D + F<<3
	G = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	aq = base.B2i32(u(g) < u(G))
	if u(g) < u(G) {
		goto k
	}
	e = U + 8
l:
	if u(g) < u(G) {
		goto m
	}
	K = E + (F ^ -1)
n:
	if K != 0 {
		D = e
		E = K
		goto j
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(e+-4)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(e+-8)), 0, 4)))
	V = ar + as
	if u(V) < u(g) {
		goto o
	}
	W = V
p:
	if u(C) < u(l2) {
		goto q
	}
	L = l2
r:
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = base.I64_extend_i32_u(W-L)<<32 | base.I64_extend_i32_u(L)
	N = d + 8
	if N == e {
		goto a
	}
	X = *I(p.Add(a, v(u(b))+4))
	at = *I(p.Add(a, v(u(b))+8))
	Y = X + at<<3
	O = Y - e
	if Y == e {
		Z = X
		goto s
	}
	if O == 0 {
		goto t
	}
	base.MemoryCopy(m, N, e, O)
t:
	au = *I(p.Add(a, v(u(b))+4))
	Z = au
s:
	*I(p.Add(a, v(u(b))+8)) = (N + O - Z) >> 3
a:
	return 0
f:
	A = x + 8
	goto g
h:
	B = s + (w ^ -1)
	goto i
b:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if c == av {
		goto u
	}
	r = c
	R = f
c:
	*I(p.Add(a, v(u(b))+8)) = r + 1
	ah = 3
	*J(p.Add(a, base.MemoryEA(m, v(u(R+r<<(uint(ah)%32))), 0, 8))) = base.I64_extend_i32_u(l3)<<32 | base.I64_extend_i32_u(l2)
	ai = *I(p.Add(a, v(u(b))+4))
	aj = d - f
	h = ai + aj
	aB = *I(p.Add(a, v(u(b))+8))
	ak = aB << (uint(ah) % 32)
	al = ai + ak
	l = al + -8
	if h == l {
		goto a
	}
	if h+8 != l {
		goto v
	}
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, u(h))) = aE
	*J(p.Add(a, u(l))) = aD
	goto a
k:
	e = D
	goto l
m:
	K = F
	goto n
o:
	W = g
	goto p
q:
	L = C
	goto r
u:
	aa = c << 1
	ab = 20
	if u(ab) < u(aa) {
		goto w
	}
	n = ab
x:
	if u(n) <= u(c) {
		r = c
		R = f
		goto c
	}
	o = *I(p.Add(a, u(b)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	P = *I(p.Add(a, v(u(o))+4))
	Q = n << 3
	if u(aw-P) < u(Q) {
		goto y
	}
	*I(p.Add(a, v(u(o))+4)) = P + Q
	k = P
z:
	if k == 0 {
		goto a
	}
	az = *I(p.Add(a, v(u(b))+8))
	if az != 0 {
		goto A
	}
	ag = 0
B:
	*I(p.Add(a, v(u(b))+12)) = n
	*I(p.Add(a, v(u(b))+4)) = k
	r = ag
	R = k
	goto c
w:
	n = aa
	goto x
y:
	ax = Fn52150(m, o, Q)
	a = m.M
	ay = m.ExcPending
	if ay == 0 {
		k = ax
		goto z
	}
	return 0
A:
	ac = 0
	q = ac
	ad = ac
C:
	aA = *I(p.Add(a, v(u(b))+4))
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(aA+q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k+q)), 0, 8))) = aC
	ae = ad + 1
	af = *I(p.Add(a, v(u(b))+8))
	if u(ae) < u(af) {
		q = q + 8
		ad = ae
		goto C
	}
	ag = af
	goto B
v:
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	S = ak - aj + -8
	if S == 0 {
		goto D
	}
	base.MemoryCopy(m, al-S, h, S)
D:
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = aF
	goto a
}
func Fn29267(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aa, d, ab, w, x, y, ac, z, A, n, C, D, ad, ae, af, g i
	var c, l, ag, ah, ai, aj, ak, al, am, an, ao, E, F, ap, G, aq i
	var ar, as, at, K, au, av, L, aw, ax, o, N, O, P, q, ay, az i
	var aA, Q, R, aB, aC, f, aD, r, aE, aF, aG, S, aH, aI, aJ, aK i
	var aL, aM, T, aN, aO, aP, U, V, W, X, aQ, aR, aS, aT, e i
	var Y, s, aU, t, Z j
	_, _ = az, aI
	aa = m.G0
	d = aa - 48
	m.G0 = d
	if l2 == 0 {
		goto g
	}
	ab = m.G1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if x == 0 {
		goto c
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(ab+384)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 1024, 4)))
	z = w
	A = ac + 1072
	n = x
h:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	if D == 0 {
		goto c
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 272, 4)))
	if ad == 0 {
		goto i
	}
	ae = Fn9798(m, 264)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = Y
	*J(p.Add(a, u(d))) = Y
	g = 1
	c = Fn12990(m, ae)
	a = m.M
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = s
	*I(p.Add(a, v(u(c))+136)) = g
	*B(p.Add(a, v(u(c))+132)) = b(g)
	*I(p.Add(a, v(u(c))+128)) = g
	l = 0
	*I(p.Add(a, v(u(c))+112)) = l
	*I(p.Add(a, v(u(c))+120)) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 208, 4))) = l
	*I(p.Add(a, v(u(c))+196)) = 9
	*B(p.Add(a, v(u(c))+184)) = b(l)
	*I(p.Add(a, v(u(c))+180)) = l
	*I(p.Add(a, v(u(c))+176)) = 15060140
	*I(p.Add(a, v(u(c))+172)) = l
	*J(p.Add(a, v(u(c))+164)) = s
	*I(p.Add(a, u(c))) = 9916812
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*I(p.Add(a, v(u(c))+204)) = c + 208
	ag = i(*B(p.Add(a, v(u(n))+111)))
	*B(p.Add(a, v(u(c))+111)) = b(ag)
	*J(p.Add(a, v(u(c))+188)) = 1
	*B(p.Add(a, v(u(c))+200)) = b(l)
	aU = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 256, 8))) = aU
	ah = *I(p.Add(a, u(c)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 44, 4)))
	aj = m.T0[ai].(func(*base.Module, i, i, i) i)(m, c, y, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	if aj != 0 {
		e = g
		goto a
	}
	al = Fn12283(m, c, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if al != 0 {
		e = g
		goto a
	}
	an = Fn12285(m, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if an != 0 {
		e = g
		goto a
	}
i:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	if F == 0 {
		goto c
	}
	z = E
	A = C
	n = F
	goto h
a:
	m.G0 = d + 48
	return e
c:
	e = 0
	goto a
g:
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 1))))
	if ap != 0 {
		goto d
	}
	G = *I(p.Add(a, v(u(l0))+36))
	if G == 0 {
		goto d
	}
	aq = 1
	*B(p.Add(a, v(u(l0))+96)) = b(aq)
	ar = *I(p.Add(a, v(u(l0))+8))
	as = m.T0[G].(func(*base.Module, i) i)(m, ar)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+92)) = as
d:
	K = 0
	au = i(*B(p.Add(a, v(u(l0))+94)))
	if au&4 == K {
		e = K
		goto a
	}
	av = m.G1
	L = av + 384
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 12, 4)))
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 8))) = t
	o = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(d+40)), 0, 2))) = h(o)
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4))) = ax
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	if O == o {
		e = o
		goto a
	}
	P = N
	q = O
j:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 272, 4)))
	if ay == 0 {
		goto k
	}
	*I(p.Add(a, v(u(d))+12)) = q
	az = Fn12334(m, d+16, d+12)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
k:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	if R != 0 {
		P = Q
		q = R
		goto j
	}
	aB = *I(p.Add(a, v(u(d))+24))
	aC = *I(p.Add(a, v(u(d))+20))
	if aB == aC {
		e = o
		goto a
	}
	f = *I(p.Add(a, u(L)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 6216, 4)))
	*I(p.Add(a, v(u(f))+v(k[13]))) = aD | 4104
	r = 1
	aE = Fn24164(m, f, d+16, 5)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	if aE != 0 {
		e = r
		goto a
	}
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))))
	if aG != 0 {
		goto e
	}
	S = *I(p.Add(a, v(u(l0))+24))
	if S == 0 {
		goto e
	}
	aH = *I(p.Add(a, v(u(l0))+8))
	aI = m.T0[S].(func(*base.Module, i) i)(m, aH)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
e:
	aK = Fn24165(m, f, d+16)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	if aK != 0 {
		e = r
		goto a
	}
	aM = i(*B(p.Add(a, v(u(l0))+104)))
	if aM != 0 {
		goto f
	}
	T = *I(p.Add(a, v(u(l0))+28))
	if T == 0 {
		goto f
	}
	aN = *I(p.Add(a, v(u(l0))+8))
	aO = m.T0[T].(func(*base.Module, i) i)(m, aN)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	if aO != 0 {
		e = r
		goto a
	}
f:
	U = *I(p.Add(a, v(u(f))+v(k[13])))
	*I(p.Add(a, v(u(f))+v(k[13]))) = U & -4105
	V = 0
	W = *I(p.Add(a, v(u(l0))+76))
	if W == V {
		e = V
		goto a
	}
	X = 0
	aQ = *I(p.Add(a, v(u(l0))+8))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8964, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 628, 4)))
	Z = 0
	m.T0[W].(func(*base.Module, i, i, i, j, j, i))(m, aQ, U|4104, aS, Z, Z, X)
	a = m.M
	aT = m.ExcPending
	if aT == 0 {
		e = X
		goto a
	}
b:
	return 0
}
func Fn29672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.M
	var bX, y, af, e, ag, ah, C, D, j, a, aa, ai, au, a5, av, a6 i
	var a7, bY, bZ, b0, aw, a8, k, E, b1, l, b2, a9, b3, b4, ba, K i
	var L, ax, b5, F, b6, b7, b8, b9, bb, N, O, P, ay, ca, z, cb i
	var cc, cd, ce, cf, ab, az, aA, aj, cg, ak, bc, bd, be, bf, ch, bg i
	var ci, ac, aB, aC, al, cj, V, bh, ck, cl, d, cm, n, cn, bi, co i
	var cp, bj, G, f, cq, o, cr, bk, cs, ct, H, bl, g, cu, q, cv i
	var bm, cw, cx, cy, r, cz, bn, cA, cB, cC, s, cD, bo, cE, cF, bp i
	var bq, br, cG, cH, cI, aD, cJ, t, cK, W, cL, bs, aE, cM, am, bt i
	var aF, cN, bu, ad, Q, bv, bw, bx, aG, cO, by, aH, cP, aI, cQ, x i
	var bz, aJ, an, cR, bA, aK, cS, ao, aL, cT, ap, X, ae, bB, bC, bD i
	var aM, cU, bE, aN, cV, aq, ar, h, cW, cX, bF, R, Y, cY, aO, cZ i
	var bG, c0, bH, bI, aP, S, aQ, aR, aS, aT, aU, c1, as, aV, bJ, c2 i
	var bK, bL, bM, bN, c3, A, aW, w, c4, T, Z, c5, aX, c6, bO, c7 i
	var bP, bQ, aY, U, aZ, a0, a1, a2, a3, c8, at, a4, bR, c9, bS, bT i
	var bU, bV, da, J, bW i
	_, _, _, _, _, _ = b6, cl, c0, c3, c7, da
	bX = m.G0
	y = bX - 160
	m.G0 = y
	af = l0
	e = l1
	ag = l3
	ah = l4
k:
	C = e + -480
	D = e + -320
	j = e + -160
	a = af
	aa = ah
	ai = 1 - ag
x:
	au = e - a
	a5 = base.I32_div_s(au, i(160))
	switch a5 {
	case 0, 1:
		goto a
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto A
	case 5:
		goto B
	default:
	}
	if 3839 < au {
		goto C
	}
	if aa&1 == 0 {
		goto D
	}
	cf = m.G0
	ab = cf - 160
	m.G0 = ab
	if a == e {
		goto m
	}
	az = 0
	aA = a
E:
	aj = aA + 160
	if aj == e {
		goto m
	}
	cg = Fn29673(m, l2, aj, aA)
	c = m.M
	if cg == 0 {
		goto F
	}
	base.MemoryCopy(m, ab, aj, i(160))
	ak = az
G:
	bc = a + ak
	bd = 160
	base.MemoryCopy(m, bc+bd, bc, bd)
	if ak != 0 {
		goto H
	}
	bg = a
I:
	base.MemoryCopy(m, bg, ab, i(160))
F:
	az = az + 160
	aA = aj
	goto E
J:
	m.G0 = y + 160
	return
a:
	goto J
K:
	cQ = m.G0
	x = cQ - 320
	m.G0 = x
	base.MemoryCopy(m, x, a, i(160))
	bz = 0
L:
	aJ = bz + 160
	an = aJ + a
	cR = Fn29673(m, l2, an, x)
	c = m.M
	if cR != 0 {
		bz = aJ
		goto L
	}
	if aJ == 160 {
		goto M
	}
	bA = e
N:
	aK = bA + -160
	cS = Fn29673(m, l2, aK, x)
	c = m.M
	if cS == 0 {
		bA = aK
		goto N
	}
	ap = aK
n:
	X = an
	ae = ap
O:
	if u(ae) <= u(X) {
		goto P
	}
	bB = 160
	base.MemoryCopy(m, x+bB, X, bB)
	base.MemoryCopy(m, X, ae, i(160))
	bC = 160
	base.MemoryCopy(m, ae, x+bC, bC)
	bD = X
Q:
	aM = bD + 160
	cU = Fn29673(m, l2, aM, x)
	c = m.M
	if cU != 0 {
		bD = aM
		goto Q
	}
	bE = ae
R:
	aN = bE + -160
	cV = Fn29673(m, l2, aN, x)
	c = m.M
	if cV == 0 {
		bE = aN
		goto R
	}
	X = aM
	ae = aN
	goto O
B:
	bb = 160
	N = a + bb
	O = a + 320
	P = a + 480
	ay = e + -160
	ca = m.G0
	z = ca - bb
	m.G0 = z
	Fn29675(m, a, N, O, P, l2)
	c = m.M
	cb = Fn29673(m, l2, ay, P)
	c = m.M
	if cb == 0 {
		goto j
	}
	base.MemoryCopy(m, z, P, i(160))
	base.MemoryCopy(m, P, ay, i(160))
	base.MemoryCopy(m, ay, z, i(160))
	cc = Fn29673(m, l2, P, O)
	c = m.M
	if cc == 0 {
		goto j
	}
	base.MemoryCopy(m, z, O, i(160))
	base.MemoryCopy(m, O, P, i(160))
	base.MemoryCopy(m, P, z, i(160))
	cd = Fn29673(m, l2, O, N)
	c = m.M
	if cd == 0 {
		goto j
	}
	base.MemoryCopy(m, z, N, i(160))
	base.MemoryCopy(m, N, O, i(160))
	base.MemoryCopy(m, O, z, i(160))
	ce = Fn29673(m, l2, N, a)
	c = m.M
	if ce == 0 {
		goto j
	}
	base.MemoryCopy(m, z, a, i(160))
	base.MemoryCopy(m, a, N, i(160))
	base.MemoryCopy(m, N, z, i(160))
j:
	m.G0 = z + 160
	goto a
A:
	ba = 160
	K = a + ba
	L = a + 320
	ax = e + -160
	b5 = m.G0
	F = b5 - ba
	m.G0 = F
	b6 = Fn29674(m, a, K, L, l2)
	c = m.M
	b7 = Fn29673(m, l2, ax, L)
	c = m.M
	if b7 == 0 {
		goto l
	}
	base.MemoryCopy(m, F, L, i(160))
	base.MemoryCopy(m, L, ax, i(160))
	base.MemoryCopy(m, ax, F, i(160))
	b8 = Fn29673(m, l2, L, K)
	c = m.M
	if b8 == 0 {
		goto l
	}
	base.MemoryCopy(m, F, K, i(160))
	base.MemoryCopy(m, K, L, i(160))
	base.MemoryCopy(m, L, F, i(160))
	b9 = Fn29673(m, l2, K, a)
	c = m.M
	if b9 == 0 {
		goto l
	}
	base.MemoryCopy(m, F, a, i(160))
	base.MemoryCopy(m, a, K, i(160))
	base.MemoryCopy(m, K, F, i(160))
l:
	m.G0 = F + 160
	goto a
z:
	a8 = 160
	k = a + a8
	E = e + -160
	b1 = m.G0
	l = b1 - a8
	m.G0 = l
	b2 = Fn29673(m, l2, k, a)
	c = m.M
	a9 = Fn29673(m, l2, E, k)
	c = m.M
	if b2 != 0 {
		goto S
	}
	if a9 == 0 {
		goto d
	}
	base.MemoryCopy(m, l, k, i(160))
	base.MemoryCopy(m, k, E, i(160))
	base.MemoryCopy(m, E, l, i(160))
	b3 = Fn29673(m, l2, k, a)
	c = m.M
	if b3 == 0 {
		goto d
	}
	base.MemoryCopy(m, l, a, i(160))
	base.MemoryCopy(m, a, k, i(160))
	base.MemoryCopy(m, k, l, i(160))
d:
	m.G0 = l + 160
	goto a
y:
	av = e + -160
	a6 = e + -124
	a7 = a + 36
	bY = Fn29683(m, a6, a7)
	c = m.M
	if bY == 0 {
		goto T
	}
	aw = 1
o:
	if aw == 0 {
		goto a
	}
	base.MemoryCopy(m, y, a, i(160))
	base.MemoryCopy(m, a, av, i(160))
	base.MemoryCopy(m, av, y, i(160))
	goto a
T:
	bZ = Fn29684(m, a6, a7)
	c = m.M
	if bZ == 0 {
		aw = 0
		goto o
	}
	b0 = Fn29685(m, av, a)
	c = m.M
	aw = b0
	goto o
S:
	if a9 != 0 {
		base.MemoryCopy(m, l, a, i(160))
		base.MemoryCopy(m, a, E, i(160))
		base.MemoryCopy(m, E, l, i(160))
		goto d
	}
	base.MemoryCopy(m, l, a, i(160))
	base.MemoryCopy(m, a, k, i(160))
	base.MemoryCopy(m, k, l, i(160))
	b4 = Fn29673(m, l2, E, k)
	c = m.M
	if b4 == 0 {
		goto d
	}
	base.MemoryCopy(m, l, k, i(160))
	base.MemoryCopy(m, k, E, i(160))
	base.MemoryCopy(m, E, l, i(160))
	goto d
C:
	if ai != 1 {
		goto U
	}
	if a == e {
		goto V
	}
	cl = Fn29686(m, a, e, e, l2)
	c = m.M
V:
	goto a
D:
	ci = m.G0
	ac = ci - 160
	m.G0 = ac
	if a == e {
		goto p
	}
	aB = a
	aC = a + -160
W:
	al = aB + 160
	if al == e {
		goto p
	}
	cj = Fn29673(m, l2, al, aB)
	c = m.M
	if cj == 0 {
		goto X
	}
	base.MemoryCopy(m, ac, al, i(160))
	V = aC
Y:
	bh = 160
	base.MemoryCopy(m, V+320, V+bh, bh)
	ck = Fn29673(m, l2, ac, V)
	c = m.M
	if ck != 0 {
		V = V + -160
		goto Y
	}
	bW = 160
	base.MemoryCopy(m, V+bW, ac, bW)
X:
	aB = al
	aC = aC + 160
	goto W
m:
	m.G0 = ab + 160
	goto a
Z:
	bg = bf + 160
	goto I
H:
	be = ak + -160
	bf = be + a
	ch = Fn29673(m, l2, ab, bf)
	c = m.M
	if ch != 0 {
		ak = be
		goto G
	}
	goto Z
p:
	m.G0 = ac + 160
	goto a
U:
	d = a + i(u(a5)>>1)*160
	if u(au) < 20481 {
		goto aa
	}
	cm = m.G0
	n = cm - 160
	m.G0 = n
	cn = Fn29673(m, l2, d, a)
	c = m.M
	bi = Fn29673(m, l2, j, d)
	c = m.M
	if cn != 0 {
		goto ab
	}
	if bi == 0 {
		goto e
	}
	base.MemoryCopy(m, n, d, i(160))
	base.MemoryCopy(m, d, j, i(160))
	base.MemoryCopy(m, j, n, i(160))
	co = Fn29673(m, l2, d, a)
	c = m.M
	if co == 0 {
		goto e
	}
	base.MemoryCopy(m, n, a, i(160))
	base.MemoryCopy(m, a, d, i(160))
	base.MemoryCopy(m, d, n, i(160))
e:
	m.G0 = n + 160
	bj = 160
	G = a + bj
	f = d + -160
	cq = m.G0
	o = cq - bj
	m.G0 = o
	cr = Fn29673(m, l2, f, G)
	c = m.M
	bk = Fn29673(m, l2, D, f)
	c = m.M
	if cr != 0 {
		goto ac
	}
	if bk == 0 {
		goto f
	}
	base.MemoryCopy(m, o, f, i(160))
	base.MemoryCopy(m, f, D, i(160))
	base.MemoryCopy(m, D, o, i(160))
	cs = Fn29673(m, l2, f, G)
	c = m.M
	if cs == 0 {
		goto f
	}
	base.MemoryCopy(m, o, G, i(160))
	base.MemoryCopy(m, G, f, i(160))
	base.MemoryCopy(m, f, o, i(160))
f:
	m.G0 = o + 160
	H = a + 320
	bl = 160
	g = d + bl
	cu = m.G0
	q = cu - bl
	m.G0 = q
	cv = Fn29673(m, l2, g, H)
	c = m.M
	bm = Fn29673(m, l2, C, g)
	c = m.M
	if cv != 0 {
		goto ad
	}
	if bm == 0 {
		goto g
	}
	base.MemoryCopy(m, q, g, i(160))
	base.MemoryCopy(m, g, C, i(160))
	base.MemoryCopy(m, C, q, i(160))
	cw = Fn29673(m, l2, g, H)
	c = m.M
	if cw == 0 {
		goto g
	}
	base.MemoryCopy(m, q, H, i(160))
	base.MemoryCopy(m, H, g, i(160))
	base.MemoryCopy(m, g, q, i(160))
g:
	m.G0 = q + 160
	cy = m.G0
	r = cy - 160
	m.G0 = r
	cz = Fn29673(m, l2, d, f)
	c = m.M
	bn = Fn29673(m, l2, g, d)
	c = m.M
	if cz != 0 {
		goto ae
	}
	if bn == 0 {
		goto h
	}
	base.MemoryCopy(m, r, d, i(160))
	base.MemoryCopy(m, d, g, i(160))
	base.MemoryCopy(m, g, r, i(160))
	cA = Fn29673(m, l2, d, f)
	c = m.M
	if cA == 0 {
		goto h
	}
	base.MemoryCopy(m, r, f, i(160))
	base.MemoryCopy(m, f, d, i(160))
	base.MemoryCopy(m, d, r, i(160))
h:
	m.G0 = r + 160
	base.MemoryCopy(m, y, a, i(160))
	base.MemoryCopy(m, a, d, i(160))
	base.MemoryCopy(m, d, y, i(160))
af:
	bp = aa & 1
	if bp != 0 {
		goto q
	}
	bq = a + -124
	br = a + 36
	cG = Fn29683(m, bq, br)
	c = m.M
	if cG == 0 {
		goto ag
	}
	aD = 1
r:
	if aD != 0 {
		goto q
	}
	cJ = m.G0
	t = cJ - 320
	m.G0 = t
	base.MemoryCopy(m, t, a, i(160))
	cK = Fn29673(m, l2, t, e+-160)
	c = m.M
	if cK != 0 {
		goto ah
	}
	W = a + 160
ai:
	if u(e) <= u(W) {
		am = W
		goto s
	}
	cL = Fn29673(m, l2, t, W)
	c = m.M
	if cL == 0 {
		W = W + 160
		goto ai
	}
	am = W
s:
	if u(e) <= u(am) {
		bu = e
		goto aj
	}
	bt = e
ak:
	aF = bt + -160
	cN = Fn29673(m, l2, t, aF)
	c = m.M
	if cN != 0 {
		bt = aF
		goto ak
	}
	bu = aF
aj:
	ad = bu
	Q = am
al:
	if u(ad) <= u(Q) {
		goto am
	}
	bv = 160
	base.MemoryCopy(m, t+bv, Q, bv)
	base.MemoryCopy(m, Q, ad, i(160))
	bw = 160
	base.MemoryCopy(m, ad, t+bw, bw)
	bx = Q
an:
	aG = bx + 160
	cO = Fn29673(m, l2, t, aG)
	c = m.M
	if cO == 0 {
		bx = aG
		goto an
	}
	by = ad
ao:
	aH = by + -160
	cP = Fn29673(m, l2, t, aH)
	c = m.M
	if cP != 0 {
		by = aH
		goto ao
	}
	ad = aH
	Q = aG
	goto al
aa:
	cC = m.G0
	s = cC - 160
	m.G0 = s
	cD = Fn29673(m, l2, a, d)
	c = m.M
	bo = Fn29673(m, l2, j, a)
	c = m.M
	if cD != 0 {
		goto ap
	}
	if bo == 0 {
		goto i
	}
	base.MemoryCopy(m, s, a, i(160))
	base.MemoryCopy(m, a, j, i(160))
	base.MemoryCopy(m, j, s, i(160))
	cE = Fn29673(m, l2, a, d)
	c = m.M
	if cE == 0 {
		goto i
	}
	base.MemoryCopy(m, s, d, i(160))
	base.MemoryCopy(m, d, a, i(160))
	base.MemoryCopy(m, a, s, i(160))
i:
	m.G0 = s + 160
	goto af
ab:
	if bi != 0 {
		base.MemoryCopy(m, n, a, i(160))
		base.MemoryCopy(m, a, j, i(160))
		base.MemoryCopy(m, j, n, i(160))
		goto e
	}
	base.MemoryCopy(m, n, a, i(160))
	base.MemoryCopy(m, a, d, i(160))
	base.MemoryCopy(m, d, n, i(160))
	cp = Fn29673(m, l2, j, d)
	c = m.M
	if cp == 0 {
		goto e
	}
	base.MemoryCopy(m, n, d, i(160))
	base.MemoryCopy(m, d, j, i(160))
	base.MemoryCopy(m, j, n, i(160))
	goto e
ac:
	if bk != 0 {
		base.MemoryCopy(m, o, G, i(160))
		base.MemoryCopy(m, G, D, i(160))
		base.MemoryCopy(m, D, o, i(160))
		goto f
	}
	base.MemoryCopy(m, o, G, i(160))
	base.MemoryCopy(m, G, f, i(160))
	base.MemoryCopy(m, f, o, i(160))
	ct = Fn29673(m, l2, D, f)
	c = m.M
	if ct == 0 {
		goto f
	}
	base.MemoryCopy(m, o, f, i(160))
	base.MemoryCopy(m, f, D, i(160))
	base.MemoryCopy(m, D, o, i(160))
	goto f
ad:
	if bm != 0 {
		base.MemoryCopy(m, q, H, i(160))
		base.MemoryCopy(m, H, C, i(160))
		base.MemoryCopy(m, C, q, i(160))
		goto g
	}
	base.MemoryCopy(m, q, H, i(160))
	base.MemoryCopy(m, H, g, i(160))
	base.MemoryCopy(m, g, q, i(160))
	cx = Fn29673(m, l2, C, g)
	c = m.M
	if cx == 0 {
		goto g
	}
	base.MemoryCopy(m, q, g, i(160))
	base.MemoryCopy(m, g, C, i(160))
	base.MemoryCopy(m, C, q, i(160))
	goto g
ae:
	if bn != 0 {
		base.MemoryCopy(m, r, f, i(160))
		base.MemoryCopy(m, f, g, i(160))
		base.MemoryCopy(m, g, r, i(160))
		goto h
	}
	base.MemoryCopy(m, r, f, i(160))
	base.MemoryCopy(m, f, d, i(160))
	base.MemoryCopy(m, d, r, i(160))
	cB = Fn29673(m, l2, g, d)
	c = m.M
	if cB == 0 {
		goto h
	}
	base.MemoryCopy(m, r, d, i(160))
	base.MemoryCopy(m, d, g, i(160))
	base.MemoryCopy(m, g, r, i(160))
	goto h
ap:
	if bo != 0 {
		base.MemoryCopy(m, s, d, i(160))
		base.MemoryCopy(m, d, j, i(160))
		base.MemoryCopy(m, j, s, i(160))
		goto i
	}
	base.MemoryCopy(m, s, d, i(160))
	base.MemoryCopy(m, d, a, i(160))
	base.MemoryCopy(m, a, s, i(160))
	cF = Fn29673(m, l2, j, a)
	c = m.M
	if cF == 0 {
		goto i
	}
	base.MemoryCopy(m, s, a, i(160))
	base.MemoryCopy(m, a, j, i(160))
	base.MemoryCopy(m, j, s, i(160))
	goto i
q:
	goto K
ag:
	cH = Fn29684(m, bq, br)
	c = m.M
	if cH == 0 {
		aD = 0
		goto r
	}
	cI = Fn29685(m, a+-160, a)
	c = m.M
	aD = cI
	goto r
aq:
	a = Q
	aa = 0
	ai = ai + 1
	goto x
ah:
	bs = a
ar:
	aE = bs + 160
	cM = Fn29673(m, l2, t, aE)
	c = m.M
	if cM == 0 {
		bs = aE
		goto ar
	}
	am = aE
	goto s
am:
	aI = Q + -160
	if a == aI {
		goto as
	}
	base.MemoryCopy(m, a, aI, i(160))
as:
	base.MemoryCopy(m, aI, t, i(160))
	m.G0 = t + 320
	goto aq
at:
	ar = 0 - ai
	h = *I(p.Add(c, u(y)))
	cW = i(*B(p.Add(c, v(u(y))+4)))
	if cW != 1 {
		goto t
	}
	cX = m.G0
	bF = 160
	R = cX - bF
	m.G0 = R
	Y = 1
	cY = base.I32_div_s(h-a, bF)
	switch cY {
	case 0, 1:
		A = Y
		goto b
	case 2:
		goto au
	case 3:
		goto av
	case 4:
		goto aw
	case 5:
		goto ax
	default:
	}
	bG = a + 320
	c0 = Fn29674(m, a, a+160, bG, l2)
	c = m.M
	bH = 0
	aP = bG
	aQ = a + 480
	aS = bH
	aU = bH
	bI = aP
	S = aQ
	aR = aS
	aT = aU
ay:
	if S == h {
		A = 1
		goto b
	}
	c1 = Fn29673(m, l2, S, bI)
	c = m.M
	if c1 == 0 {
		bM = aT
		goto u
	}
	base.MemoryCopy(m, R, S, i(160))
	as = aR
az:
	aV = a + as
	base.MemoryCopy(m, aV+480, aV+320, i(160))
	if as != -320 {
		goto aA
	}
	bK = a
aB:
	base.MemoryCopy(m, bK, R, i(160))
	bL = aT + 1
	if bL != 8 {
		bM = bL
		goto u
	}
	A = base.B2i32(S+160 == h)
b:
	m.G0 = R + 160
	aW = 160
	w = h + aW
	c4 = m.G0
	T = c4 - aW
	m.G0 = T
	Z = 1
	c5 = base.I32_div_s(e-w, aW)
	switch c5 {
	case 0, 1:
		J = Z
		goto c
	case 2:
		goto aC
	case 3:
		goto aD
	case 4:
		goto aE
	case 5:
		goto aF
	default:
	}
	bO = h + 480
	c7 = Fn29674(m, w, h+320, bO, l2)
	c = m.M
	bP = 0
	aY = bO
	aZ = h + 640
	a1 = bP
	a3 = bP
	bQ = aY
	U = aZ
	a0 = a1
	a2 = a3
aG:
	if U == e {
		J = 1
		goto c
	}
	c8 = Fn29673(m, l2, U, bQ)
	c = m.M
	if c8 == 0 {
		bU = a2
		goto v
	}
	base.MemoryCopy(m, T, U, i(160))
	at = a0
aH:
	a4 = w + at
	base.MemoryCopy(m, a4+480, a4+320, i(160))
	if at != -320 {
		goto aI
	}
	bS = w
aJ:
	base.MemoryCopy(m, bS, T, i(160))
	bT = a2 + 1
	if bT != 8 {
		bU = bT
		goto v
	}
	J = base.B2i32(U+160 == e)
c:
	m.G0 = T + 160
	if J == 0 {
		goto aK
	}
	if A == 0 {
		af = a
		e = h
		ag = ar
		ah = aa
		goto k
	}
	goto a
M:
	ao = e
aL:
	if u(ao) <= u(an) {
		ap = ao
		goto n
	}
	aL = ao + -160
	cT = Fn29673(m, l2, aL, x)
	c = m.M
	if cT == 0 {
		ao = aL
		goto aL
	}
	ap = aL
	goto n
P:
	aq = X + -160
	if a == aq {
		goto aM
	}
	base.MemoryCopy(m, a, aq, i(160))
aM:
	base.MemoryCopy(m, aq, x, i(160))
	*B(p.Add(c, base.MemoryEA(m, v(u(y)), 4, 1))) = b(base.B2i32(u(ap) <= u(an)))
	*I(p.Add(c, u(y))) = aq
	m.G0 = x + 320
	goto at
t:
	Fn29672(m, a, h, l2, ar, bp)
	c = m.M
	af = h + 160
	ag = ar
	ah = 0
	goto k
av:
	c3 = Fn29674(m, a, a+160, h+-160, l2)
	c = m.M
	A = Y
	goto b
ax:
	Fn29676(m, a, a+160, a+320, a+480, h+-160, l2)
	c = m.M
	A = Y
	goto b
aw:
	Fn29675(m, a, a+160, a+320, h+-160, l2)
	c = m.M
	A = Y
	goto b
au:
	aO = h + -160
	cZ = Fn29673(m, l2, aO, a)
	c = m.M
	if cZ == 0 {
		A = Y
		goto b
	}
	base.MemoryCopy(m, R, a, i(160))
	base.MemoryCopy(m, a, aO, i(160))
	base.MemoryCopy(m, aO, R, i(160))
	A = Y
	goto b
u:
	bN = 160
	aP = S
	aQ = S + bN
	aS = aR + bN
	aU = bM
	bI = aP
	S = aQ
	aR = aS
	aT = aU
	goto ay
aN:
	bK = a + bJ + 480
	goto aB
aA:
	bJ = as + -160
	c2 = Fn29673(m, l2, R, aV+160)
	c = m.M
	if c2 != 0 {
		as = bJ
		goto az
	}
	goto aN
aK:
	if A == 0 {
		goto t
	}
	af = w
	ag = ar
	ah = aa
	goto k
aD:
	da = Fn29674(m, w, h+320, e+-160, l2)
	c = m.M
	J = Z
	goto c
aF:
	Fn29676(m, w, h+320, h+480, h+640, e+-160, l2)
	c = m.M
	J = Z
	goto c
aE:
	Fn29675(m, w, h+320, h+480, e+-160, l2)
	c = m.M
	J = Z
	goto c
aC:
	aX = e + -160
	c6 = Fn29673(m, l2, aX, w)
	c = m.M
	if c6 == 0 {
		J = Z
		goto c
	}
	base.MemoryCopy(m, T, w, i(160))
	base.MemoryCopy(m, w, aX, i(160))
	base.MemoryCopy(m, aX, T, i(160))
	J = Z
	goto c
v:
	bV = 160
	aY = U
	aZ = U + bV
	a1 = a0 + bV
	a3 = bU
	bQ = aY
	U = aZ
	a0 = a1
	a2 = a3
	goto aG
w:
	bS = w + bR + 480
	goto aJ
aI:
	bR = at + -160
	c9 = Fn29673(m, l2, T, a4+160)
	c = m.M
	if c9 != 0 {
		at = bR
		goto aH
	}
	goto w
	goto w
}
func Fn29712(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.M
	var bX, y, af, e, ag, ah, C, D, j, a, aa, ai, au, a5, av, a6 i
	var a7, bY, bZ, b0, aw, a8, k, E, b1, l, b2, a9, b3, b4, ba, K i
	var L, ax, b5, F, b6, b7, b8, b9, bb, N, O, P, ay, ca, z, cb i
	var cc, cd, ce, cf, ab, az, aA, aj, cg, ak, bc, bd, be, bf, ch, bg i
	var ci, ac, aB, aC, al, cj, V, bh, ck, cl, d, cm, n, cn, bi, co i
	var cp, bj, G, f, cq, o, cr, bk, cs, ct, H, bl, g, cu, q, cv i
	var bm, cw, cx, cy, r, cz, bn, cA, cB, cC, s, cD, bo, cE, cF, bp i
	var bq, br, cG, cH, cI, aD, cJ, t, cK, W, cL, bs, aE, cM, am, bt i
	var aF, cN, bu, ad, Q, bv, bw, bx, aG, cO, by, aH, cP, aI, cQ, x i
	var bz, aJ, an, cR, bA, aK, cS, ao, aL, cT, ap, X, ae, bB, bC, bD i
	var aM, cU, bE, aN, cV, aq, ar, h, cW, cX, bF, R, Y, cY, aO, cZ i
	var bG, c0, bH, bI, aP, S, aQ, aR, aS, aT, aU, c1, as, aV, bJ, c2 i
	var bK, bL, bM, bN, c3, A, aW, w, c4, T, Z, c5, aX, c6, bO, c7 i
	var bP, bQ, aY, U, aZ, a0, a1, a2, a3, c8, at, a4, bR, c9, bS, bT i
	var bU, bV, da, J, bW i
	_, _, _, _, _, _ = b6, cl, c0, c3, c7, da
	bX = m.G0
	y = bX - 160
	m.G0 = y
	af = l0
	e = l1
	ag = l3
	ah = l4
k:
	C = e + -480
	D = e + -320
	j = e + -160
	a = af
	aa = ah
	ai = 1 - ag
x:
	au = e - a
	a5 = base.I32_div_s(au, i(160))
	switch a5 {
	case 0, 1:
		goto a
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto A
	case 5:
		goto B
	default:
	}
	if 3839 < au {
		goto C
	}
	if aa&1 == 0 {
		goto D
	}
	cf = m.G0
	ab = cf - 160
	m.G0 = ab
	if a == e {
		goto m
	}
	az = 0
	aA = a
E:
	aj = aA + 160
	if aj == e {
		goto m
	}
	cg = Fn29713(m, l2, aj, aA)
	c = m.M
	if cg == 0 {
		goto F
	}
	base.MemoryCopy(m, ab, aj, i(160))
	ak = az
G:
	bc = a + ak
	bd = 160
	base.MemoryCopy(m, bc+bd, bc, bd)
	if ak != 0 {
		goto H
	}
	bg = a
I:
	base.MemoryCopy(m, bg, ab, i(160))
F:
	az = az + 160
	aA = aj
	goto E
J:
	m.G0 = y + 160
	return
a:
	goto J
K:
	cQ = m.G0
	x = cQ - 320
	m.G0 = x
	base.MemoryCopy(m, x, a, i(160))
	bz = 0
L:
	aJ = bz + 160
	an = aJ + a
	cR = Fn29713(m, l2, an, x)
	c = m.M
	if cR != 0 {
		bz = aJ
		goto L
	}
	if aJ == 160 {
		goto M
	}
	bA = e
N:
	aK = bA + -160
	cS = Fn29713(m, l2, aK, x)
	c = m.M
	if cS == 0 {
		bA = aK
		goto N
	}
	ap = aK
n:
	X = an
	ae = ap
O:
	if u(ae) <= u(X) {
		goto P
	}
	bB = 160
	base.MemoryCopy(m, x+bB, X, bB)
	base.MemoryCopy(m, X, ae, i(160))
	bC = 160
	base.MemoryCopy(m, ae, x+bC, bC)
	bD = X
Q:
	aM = bD + 160
	cU = Fn29713(m, l2, aM, x)
	c = m.M
	if cU != 0 {
		bD = aM
		goto Q
	}
	bE = ae
R:
	aN = bE + -160
	cV = Fn29713(m, l2, aN, x)
	c = m.M
	if cV == 0 {
		bE = aN
		goto R
	}
	X = aM
	ae = aN
	goto O
B:
	bb = 160
	N = a + bb
	O = a + 320
	P = a + 480
	ay = e + -160
	ca = m.G0
	z = ca - bb
	m.G0 = z
	Fn29715(m, a, N, O, P, l2)
	c = m.M
	cb = Fn29713(m, l2, ay, P)
	c = m.M
	if cb == 0 {
		goto j
	}
	base.MemoryCopy(m, z, P, i(160))
	base.MemoryCopy(m, P, ay, i(160))
	base.MemoryCopy(m, ay, z, i(160))
	cc = Fn29713(m, l2, P, O)
	c = m.M
	if cc == 0 {
		goto j
	}
	base.MemoryCopy(m, z, O, i(160))
	base.MemoryCopy(m, O, P, i(160))
	base.MemoryCopy(m, P, z, i(160))
	cd = Fn29713(m, l2, O, N)
	c = m.M
	if cd == 0 {
		goto j
	}
	base.MemoryCopy(m, z, N, i(160))
	base.MemoryCopy(m, N, O, i(160))
	base.MemoryCopy(m, O, z, i(160))
	ce = Fn29713(m, l2, N, a)
	c = m.M
	if ce == 0 {
		goto j
	}
	base.MemoryCopy(m, z, a, i(160))
	base.MemoryCopy(m, a, N, i(160))
	base.MemoryCopy(m, N, z, i(160))
j:
	m.G0 = z + 160
	goto a
A:
	ba = 160
	K = a + ba
	L = a + 320
	ax = e + -160
	b5 = m.G0
	F = b5 - ba
	m.G0 = F
	b6 = Fn29714(m, a, K, L, l2)
	c = m.M
	b7 = Fn29713(m, l2, ax, L)
	c = m.M
	if b7 == 0 {
		goto l
	}
	base.MemoryCopy(m, F, L, i(160))
	base.MemoryCopy(m, L, ax, i(160))
	base.MemoryCopy(m, ax, F, i(160))
	b8 = Fn29713(m, l2, L, K)
	c = m.M
	if b8 == 0 {
		goto l
	}
	base.MemoryCopy(m, F, K, i(160))
	base.MemoryCopy(m, K, L, i(160))
	base.MemoryCopy(m, L, F, i(160))
	b9 = Fn29713(m, l2, K, a)
	c = m.M
	if b9 == 0 {
		goto l
	}
	base.MemoryCopy(m, F, a, i(160))
	base.MemoryCopy(m, a, K, i(160))
	base.MemoryCopy(m, K, F, i(160))
l:
	m.G0 = F + 160
	goto a
z:
	a8 = 160
	k = a + a8
	E = e + -160
	b1 = m.G0
	l = b1 - a8
	m.G0 = l
	b2 = Fn29713(m, l2, k, a)
	c = m.M
	a9 = Fn29713(m, l2, E, k)
	c = m.M
	if b2 != 0 {
		goto S
	}
	if a9 == 0 {
		goto d
	}
	base.MemoryCopy(m, l, k, i(160))
	base.MemoryCopy(m, k, E, i(160))
	base.MemoryCopy(m, E, l, i(160))
	b3 = Fn29713(m, l2, k, a)
	c = m.M
	if b3 == 0 {
		goto d
	}
	base.MemoryCopy(m, l, a, i(160))
	base.MemoryCopy(m, a, k, i(160))
	base.MemoryCopy(m, k, l, i(160))
d:
	m.G0 = l + 160
	goto a
y:
	av = e + -160
	a6 = e + -60
	a7 = a + 100
	bY = Fn29683(m, a6, a7)
	c = m.M
	if bY == 0 {
		goto T
	}
	aw = 1
o:
	if aw == 0 {
		goto a
	}
	base.MemoryCopy(m, y, a, i(160))
	base.MemoryCopy(m, a, av, i(160))
	base.MemoryCopy(m, av, y, i(160))
	goto a
T:
	bZ = Fn29684(m, a6, a7)
	c = m.M
	if bZ == 0 {
		aw = 0
		goto o
	}
	b0 = Fn29723(m, av, a)
	c = m.M
	aw = b0
	goto o
S:
	if a9 != 0 {
		base.MemoryCopy(m, l, a, i(160))
		base.MemoryCopy(m, a, E, i(160))
		base.MemoryCopy(m, E, l, i(160))
		goto d
	}
	base.MemoryCopy(m, l, a, i(160))
	base.MemoryCopy(m, a, k, i(160))
	base.MemoryCopy(m, k, l, i(160))
	b4 = Fn29713(m, l2, E, k)
	c = m.M
	if b4 == 0 {
		goto d
	}
	base.MemoryCopy(m, l, k, i(160))
	base.MemoryCopy(m, k, E, i(160))
	base.MemoryCopy(m, E, l, i(160))
	goto d
C:
	if ai != 1 {
		goto U
	}
	if a == e {
		goto V
	}
	cl = Fn29724(m, a, e, e, l2)
	c = m.M
V:
	goto a
D:
	ci = m.G0
	ac = ci - 160
	m.G0 = ac
	if a == e {
		goto p
	}
	aB = a
	aC = a + -160
W:
	al = aB + 160
	if al == e {
		goto p
	}
	cj = Fn29713(m, l2, al, aB)
	c = m.M
	if cj == 0 {
		goto X
	}
	base.MemoryCopy(m, ac, al, i(160))
	V = aC
Y:
	bh = 160
	base.MemoryCopy(m, V+320, V+bh, bh)
	ck = Fn29713(m, l2, ac, V)
	c = m.M
	if ck != 0 {
		V = V + -160
		goto Y
	}
	bW = 160
	base.MemoryCopy(m, V+bW, ac, bW)
X:
	aB = al
	aC = aC + 160
	goto W
m:
	m.G0 = ab + 160
	goto a
Z:
	bg = bf + 160
	goto I
H:
	be = ak + -160
	bf = be + a
	ch = Fn29713(m, l2, ab, bf)
	c = m.M
	if ch != 0 {
		ak = be
		goto G
	}
	goto Z
p:
	m.G0 = ac + 160
	goto a
U:
	d = a + i(u(a5)>>1)*160
	if u(au) < 20481 {
		goto aa
	}
	cm = m.G0
	n = cm - 160
	m.G0 = n
	cn = Fn29713(m, l2, d, a)
	c = m.M
	bi = Fn29713(m, l2, j, d)
	c = m.M
	if cn != 0 {
		goto ab
	}
	if bi == 0 {
		goto e
	}
	base.MemoryCopy(m, n, d, i(160))
	base.MemoryCopy(m, d, j, i(160))
	base.MemoryCopy(m, j, n, i(160))
	co = Fn29713(m, l2, d, a)
	c = m.M
	if co == 0 {
		goto e
	}
	base.MemoryCopy(m, n, a, i(160))
	base.MemoryCopy(m, a, d, i(160))
	base.MemoryCopy(m, d, n, i(160))
e:
	m.G0 = n + 160
	bj = 160
	G = a + bj
	f = d + -160
	cq = m.G0
	o = cq - bj
	m.G0 = o
	cr = Fn29713(m, l2, f, G)
	c = m.M
	bk = Fn29713(m, l2, D, f)
	c = m.M
	if cr != 0 {
		goto ac
	}
	if bk == 0 {
		goto f
	}
	base.MemoryCopy(m, o, f, i(160))
	base.MemoryCopy(m, f, D, i(160))
	base.MemoryCopy(m, D, o, i(160))
	cs = Fn29713(m, l2, f, G)
	c = m.M
	if cs == 0 {
		goto f
	}
	base.MemoryCopy(m, o, G, i(160))
	base.MemoryCopy(m, G, f, i(160))
	base.MemoryCopy(m, f, o, i(160))
f:
	m.G0 = o + 160
	H = a + 320
	bl = 160
	g = d + bl
	cu = m.G0
	q = cu - bl
	m.G0 = q
	cv = Fn29713(m, l2, g, H)
	c = m.M
	bm = Fn29713(m, l2, C, g)
	c = m.M
	if cv != 0 {
		goto ad
	}
	if bm == 0 {
		goto g
	}
	base.MemoryCopy(m, q, g, i(160))
	base.MemoryCopy(m, g, C, i(160))
	base.MemoryCopy(m, C, q, i(160))
	cw = Fn29713(m, l2, g, H)
	c = m.M
	if cw == 0 {
		goto g
	}
	base.MemoryCopy(m, q, H, i(160))
	base.MemoryCopy(m, H, g, i(160))
	base.MemoryCopy(m, g, q, i(160))
g:
	m.G0 = q + 160
	cy = m.G0
	r = cy - 160
	m.G0 = r
	cz = Fn29713(m, l2, d, f)
	c = m.M
	bn = Fn29713(m, l2, g, d)
	c = m.M
	if cz != 0 {
		goto ae
	}
	if bn == 0 {
		goto h
	}
	base.MemoryCopy(m, r, d, i(160))
	base.MemoryCopy(m, d, g, i(160))
	base.MemoryCopy(m, g, r, i(160))
	cA = Fn29713(m, l2, d, f)
	c = m.M
	if cA == 0 {
		goto h
	}
	base.MemoryCopy(m, r, f, i(160))
	base.MemoryCopy(m, f, d, i(160))
	base.MemoryCopy(m, d, r, i(160))
h:
	m.G0 = r + 160
	base.MemoryCopy(m, y, a, i(160))
	base.MemoryCopy(m, a, d, i(160))
	base.MemoryCopy(m, d, y, i(160))
af:
	bp = aa & 1
	if bp != 0 {
		goto q
	}
	bq = a + -60
	br = a + 100
	cG = Fn29683(m, bq, br)
	c = m.M
	if cG == 0 {
		goto ag
	}
	aD = 1
r:
	if aD != 0 {
		goto q
	}
	cJ = m.G0
	t = cJ - 320
	m.G0 = t
	base.MemoryCopy(m, t, a, i(160))
	cK = Fn29713(m, l2, t, e+-160)
	c = m.M
	if cK != 0 {
		goto ah
	}
	W = a + 160
ai:
	if u(e) <= u(W) {
		am = W
		goto s
	}
	cL = Fn29713(m, l2, t, W)
	c = m.M
	if cL == 0 {
		W = W + 160
		goto ai
	}
	am = W
s:
	if u(e) <= u(am) {
		bu = e
		goto aj
	}
	bt = e
ak:
	aF = bt + -160
	cN = Fn29713(m, l2, t, aF)
	c = m.M
	if cN != 0 {
		bt = aF
		goto ak
	}
	bu = aF
aj:
	ad = bu
	Q = am
al:
	if u(ad) <= u(Q) {
		goto am
	}
	bv = 160
	base.MemoryCopy(m, t+bv, Q, bv)
	base.MemoryCopy(m, Q, ad, i(160))
	bw = 160
	base.MemoryCopy(m, ad, t+bw, bw)
	bx = Q
an:
	aG = bx + 160
	cO = Fn29713(m, l2, t, aG)
	c = m.M
	if cO == 0 {
		bx = aG
		goto an
	}
	by = ad
ao:
	aH = by + -160
	cP = Fn29713(m, l2, t, aH)
	c = m.M
	if cP != 0 {
		by = aH
		goto ao
	}
	ad = aH
	Q = aG
	goto al
aa:
	cC = m.G0
	s = cC - 160
	m.G0 = s
	cD = Fn29713(m, l2, a, d)
	c = m.M
	bo = Fn29713(m, l2, j, a)
	c = m.M
	if cD != 0 {
		goto ap
	}
	if bo == 0 {
		goto i
	}
	base.MemoryCopy(m, s, a, i(160))
	base.MemoryCopy(m, a, j, i(160))
	base.MemoryCopy(m, j, s, i(160))
	cE = Fn29713(m, l2, a, d)
	c = m.M
	if cE == 0 {
		goto i
	}
	base.MemoryCopy(m, s, d, i(160))
	base.MemoryCopy(m, d, a, i(160))
	base.MemoryCopy(m, a, s, i(160))
i:
	m.G0 = s + 160
	goto af
ab:
	if bi != 0 {
		base.MemoryCopy(m, n, a, i(160))
		base.MemoryCopy(m, a, j, i(160))
		base.MemoryCopy(m, j, n, i(160))
		goto e
	}
	base.MemoryCopy(m, n, a, i(160))
	base.MemoryCopy(m, a, d, i(160))
	base.MemoryCopy(m, d, n, i(160))
	cp = Fn29713(m, l2, j, d)
	c = m.M
	if cp == 0 {
		goto e
	}
	base.MemoryCopy(m, n, d, i(160))
	base.MemoryCopy(m, d, j, i(160))
	base.MemoryCopy(m, j, n, i(160))
	goto e
ac:
	if bk != 0 {
		base.MemoryCopy(m, o, G, i(160))
		base.MemoryCopy(m, G, D, i(160))
		base.MemoryCopy(m, D, o, i(160))
		goto f
	}
	base.MemoryCopy(m, o, G, i(160))
	base.MemoryCopy(m, G, f, i(160))
	base.MemoryCopy(m, f, o, i(160))
	ct = Fn29713(m, l2, D, f)
	c = m.M
	if ct == 0 {
		goto f
	}
	base.MemoryCopy(m, o, f, i(160))
	base.MemoryCopy(m, f, D, i(160))
	base.MemoryCopy(m, D, o, i(160))
	goto f
ad:
	if bm != 0 {
		base.MemoryCopy(m, q, H, i(160))
		base.MemoryCopy(m, H, C, i(160))
		base.MemoryCopy(m, C, q, i(160))
		goto g
	}
	base.MemoryCopy(m, q, H, i(160))
	base.MemoryCopy(m, H, g, i(160))
	base.MemoryCopy(m, g, q, i(160))
	cx = Fn29713(m, l2, C, g)
	c = m.M
	if cx == 0 {
		goto g
	}
	base.MemoryCopy(m, q, g, i(160))
	base.MemoryCopy(m, g, C, i(160))
	base.MemoryCopy(m, C, q, i(160))
	goto g
ae:
	if bn != 0 {
		base.MemoryCopy(m, r, f, i(160))
		base.MemoryCopy(m, f, g, i(160))
		base.MemoryCopy(m, g, r, i(160))
		goto h
	}
	base.MemoryCopy(m, r, f, i(160))
	base.MemoryCopy(m, f, d, i(160))
	base.MemoryCopy(m, d, r, i(160))
	cB = Fn29713(m, l2, g, d)
	c = m.M
	if cB == 0 {
		goto h
	}
	base.MemoryCopy(m, r, d, i(160))
	base.MemoryCopy(m, d, g, i(160))
	base.MemoryCopy(m, g, r, i(160))
	goto h
ap:
	if bo != 0 {
		base.MemoryCopy(m, s, d, i(160))
		base.MemoryCopy(m, d, j, i(160))
		base.MemoryCopy(m, j, s, i(160))
		goto i
	}
	base.MemoryCopy(m, s, d, i(160))
	base.MemoryCopy(m, d, a, i(160))
	base.MemoryCopy(m, a, s, i(160))
	cF = Fn29713(m, l2, j, a)
	c = m.M
	if cF == 0 {
		goto i
	}
	base.MemoryCopy(m, s, a, i(160))
	base.MemoryCopy(m, a, j, i(160))
	base.MemoryCopy(m, j, s, i(160))
	goto i
q:
	goto K
ag:
	cH = Fn29684(m, bq, br)
	c = m.M
	if cH == 0 {
		aD = 0
		goto r
	}
	cI = Fn29723(m, a+-160, a)
	c = m.M
	aD = cI
	goto r
aq:
	a = Q
	aa = 0
	ai = ai + 1
	goto x
ah:
	bs = a
ar:
	aE = bs + 160
	cM = Fn29713(m, l2, t, aE)
	c = m.M
	if cM == 0 {
		bs = aE
		goto ar
	}
	am = aE
	goto s
am:
	aI = Q + -160
	if a == aI {
		goto as
	}
	base.MemoryCopy(m, a, aI, i(160))
as:
	base.MemoryCopy(m, aI, t, i(160))
	m.G0 = t + 320
	goto aq
at:
	ar = 0 - ai
	h = *I(p.Add(c, u(y)))
	cW = i(*B(p.Add(c, v(u(y))+4)))
	if cW != 1 {
		goto t
	}
	cX = m.G0
	bF = 160
	R = cX - bF
	m.G0 = R
	Y = 1
	cY = base.I32_div_s(h-a, bF)
	switch cY {
	case 0, 1:
		A = Y
		goto b
	case 2:
		goto au
	case 3:
		goto av
	case 4:
		goto aw
	case 5:
		goto ax
	default:
	}
	bG = a + 320
	c0 = Fn29714(m, a, a+160, bG, l2)
	c = m.M
	bH = 0
	aP = bG
	aQ = a + 480
	aS = bH
	aU = bH
	bI = aP
	S = aQ
	aR = aS
	aT = aU
ay:
	if S == h {
		A = 1
		goto b
	}
	c1 = Fn29713(m, l2, S, bI)
	c = m.M
	if c1 == 0 {
		bM = aT
		goto u
	}
	base.MemoryCopy(m, R, S, i(160))
	as = aR
az:
	aV = a + as
	base.MemoryCopy(m, aV+480, aV+320, i(160))
	if as != -320 {
		goto aA
	}
	bK = a
aB:
	base.MemoryCopy(m, bK, R, i(160))
	bL = aT + 1
	if bL != 8 {
		bM = bL
		goto u
	}
	A = base.B2i32(S+160 == h)
b:
	m.G0 = R + 160
	aW = 160
	w = h + aW
	c4 = m.G0
	T = c4 - aW
	m.G0 = T
	Z = 1
	c5 = base.I32_div_s(e-w, aW)
	switch c5 {
	case 0, 1:
		J = Z
		goto c
	case 2:
		goto aC
	case 3:
		goto aD
	case 4:
		goto aE
	case 5:
		goto aF
	default:
	}
	bO = h + 480
	c7 = Fn29714(m, w, h+320, bO, l2)
	c = m.M
	bP = 0
	aY = bO
	aZ = h + 640
	a1 = bP
	a3 = bP
	bQ = aY
	U = aZ
	a0 = a1
	a2 = a3
aG:
	if U == e {
		J = 1
		goto c
	}
	c8 = Fn29713(m, l2, U, bQ)
	c = m.M
	if c8 == 0 {
		bU = a2
		goto v
	}
	base.MemoryCopy(m, T, U, i(160))
	at = a0
aH:
	a4 = w + at
	base.MemoryCopy(m, a4+480, a4+320, i(160))
	if at != -320 {
		goto aI
	}
	bS = w
aJ:
	base.MemoryCopy(m, bS, T, i(160))
	bT = a2 + 1
	if bT != 8 {
		bU = bT
		goto v
	}
	J = base.B2i32(U+160 == e)
c:
	m.G0 = T + 160
	if J == 0 {
		goto aK
	}
	if A == 0 {
		af = a
		e = h
		ag = ar
		ah = aa
		goto k
	}
	goto a
M:
	ao = e
aL:
	if u(ao) <= u(an) {
		ap = ao
		goto n
	}
	aL = ao + -160
	cT = Fn29713(m, l2, aL, x)
	c = m.M
	if cT == 0 {
		ao = aL
		goto aL
	}
	ap = aL
	goto n
P:
	aq = X + -160
	if a == aq {
		goto aM
	}
	base.MemoryCopy(m, a, aq, i(160))
aM:
	base.MemoryCopy(m, aq, x, i(160))
	*B(p.Add(c, base.MemoryEA(m, v(u(y)), 4, 1))) = b(base.B2i32(u(ap) <= u(an)))
	*I(p.Add(c, u(y))) = aq
	m.G0 = x + 320
	goto at
t:
	Fn29712(m, a, h, l2, ar, bp)
	c = m.M
	af = h + 160
	ag = ar
	ah = 0
	goto k
av:
	c3 = Fn29714(m, a, a+160, h+-160, l2)
	c = m.M
	A = Y
	goto b
ax:
	Fn29716(m, a, a+160, a+320, a+480, h+-160, l2)
	c = m.M
	A = Y
	goto b
aw:
	Fn29715(m, a, a+160, a+320, h+-160, l2)
	c = m.M
	A = Y
	goto b
au:
	aO = h + -160
	cZ = Fn29713(m, l2, aO, a)
	c = m.M
	if cZ == 0 {
		A = Y
		goto b
	}
	base.MemoryCopy(m, R, a, i(160))
	base.MemoryCopy(m, a, aO, i(160))
	base.MemoryCopy(m, aO, R, i(160))
	A = Y
	goto b
u:
	bN = 160
	aP = S
	aQ = S + bN
	aS = aR + bN
	aU = bM
	bI = aP
	S = aQ
	aR = aS
	aT = aU
	goto ay
aN:
	bK = a + bJ + 480
	goto aB
aA:
	bJ = as + -160
	c2 = Fn29713(m, l2, R, aV+160)
	c = m.M
	if c2 != 0 {
		as = bJ
		goto az
	}
	goto aN
aK:
	if A == 0 {
		goto t
	}
	af = w
	ag = ar
	ah = aa
	goto k
aD:
	da = Fn29714(m, w, h+320, e+-160, l2)
	c = m.M
	J = Z
	goto c
aF:
	Fn29716(m, w, h+320, h+480, h+640, e+-160, l2)
	c = m.M
	J = Z
	goto c
aE:
	Fn29715(m, w, h+320, h+480, e+-160, l2)
	c = m.M
	J = Z
	goto c
aC:
	aX = e + -160
	c6 = Fn29713(m, l2, aX, w)
	c = m.M
	if c6 == 0 {
		J = Z
		goto c
	}
	base.MemoryCopy(m, T, w, i(160))
	base.MemoryCopy(m, w, aX, i(160))
	base.MemoryCopy(m, aX, T, i(160))
	J = Z
	goto c
v:
	bV = 160
	aY = U
	aZ = U + bV
	a1 = a0 + bV
	a3 = bU
	bQ = aY
	U = aZ
	a0 = a1
	a2 = a3
	goto aG
w:
	bS = w + bR + 480
	goto aJ
aI:
	bR = at + -160
	c9 = Fn29713(m, l2, T, a4+160)
	c = m.M
	if c9 != 0 {
		at = bR
		goto aH
	}
	goto w
	goto w
}
func Fn29794(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var av, q, aw, r, s, t, ax, w, x, y, ay, c, az, z, A, B i
	var aA, C, E, F, aB, b, G, e, H, I, f, K, L, g, N, aC i
	var O, P, Q, aD, R, S, T, aE, h, U, V, W, X, Y, Z, aa i
	var ab, ac, ad, ae, af, ag, ah, k, ai, aj, l, ak, al, n, aF, am i
	var an, ao, aG, ap, aq, ar, aH, o, as, at, au i
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX d
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd d
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt j
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ j
	var bK, bL, bM, bN, bO, bP, bQ, bR j
	av = m.G0
	q = av - 160
	m.G0 = q
	aw = Fn29370(m, l1, l0)
	a = m.M
	if aw == 0 {
		aO = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
		aP = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
		c = base.F64_lt(aO, aP)
	} else {
		r = 8
		s = l1 + r
		t = l0 + r
		ax = Fn29370(m, s, t)
		a = m.M
		if ax == 0 {
			aM = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
			aN = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
			c = base.F64_lt(aM, aN)
		} else {
			w = 16
			x = l1 + w
			y = l0 + w
			ay = Fn29370(m, x, y)
			a = m.M
			if ay == 0 {
				aK = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
				aL = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
				c = base.F64_lt(aK, aL)
			} else {
				aI = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
				aJ = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
				c = base.F64_lt(aI, aJ)
			}
		}
	}
	az = Fn29370(m, l2, l1)
	a = m.M
	if az == 0 {
		aW = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
		aX = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
		b = base.F64_lt(aW, aX)
	} else {
		z = 8
		A = l2 + z
		B = l1 + z
		aA = Fn29370(m, A, B)
		a = m.M
		if aA == 0 {
			aU = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
			aV = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8)))
			b = base.F64_lt(aU, aV)
		} else {
			C = 16
			E = l2 + C
			F = l1 + C
			aB = Fn29370(m, E, F)
			a = m.M
			if aB == 0 {
				aS = *D(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
				aT = *D(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
				b = base.F64_lt(aS, aT)
			} else {
				aQ = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
				aR = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
				b = base.F64_lt(aQ, aR)
			}
		}
	}
	if c != 0 {
		if b == 0 {
			bC = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
			bD = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
			*J(p.Add(a, u(l0))) = bD
			ag = 24
			ah = l0 + ag
			bE = *J(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8)))
			k = l1 + ag
			bF = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
			*J(p.Add(a, u(ah))) = bF
			ai = 16
			aj = l0 + ai
			bG = *J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8)))
			l = l1 + ai
			bH = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
			*J(p.Add(a, u(aj))) = bH
			ak = 8
			al = l0 + ak
			bI = *J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8)))
			n = l1 + ak
			bJ = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
			*J(p.Add(a, u(al))) = bJ
			*J(p.Add(a, u(l1))) = bC
			*J(p.Add(a, u(k))) = bE
			*J(p.Add(a, u(l))) = bG
			*J(p.Add(a, u(n))) = bI
			aF = Fn29370(m, l2, l1)
			a = m.M
			if aF == 0 {
				bc = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
				bd = *D(p.Add(a, u(l1)))
				o = base.F64_lt(bc, bd)
			} else {
				am = 8
				an = l2 + am
				ao = l1 + am
				aG = Fn29370(m, an, ao)
				a = m.M
				if aG == 0 {
					ba = *D(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8)))
					bb = *D(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8)))
					o = base.F64_lt(ba, bb)
				} else {
					ap = 16
					aq = l2 + ap
					ar = l1 + ap
					aH = Fn29370(m, aq, ar)
					a = m.M
					if aH == 0 {
						a8 = *D(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8)))
						a9 = *D(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8)))
						o = base.F64_lt(a8, a9)
					} else {
						a6 = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
						a7 = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
						o = base.F64_lt(a6, a7)
					}
				}
			}
			if o == 0 {
			} else {
				bK = *J(p.Add(a, u(l1)))
				bL = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
				*J(p.Add(a, u(l1))) = bL
				bM = *J(p.Add(a, u(k)))
				as = l2 + 24
				bN = *J(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 8)))
				*J(p.Add(a, u(k))) = bN
				bO = *J(p.Add(a, u(l)))
				at = l2 + 16
				bP = *J(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 8)))
				*J(p.Add(a, u(l))) = bP
				bQ = *J(p.Add(a, u(n)))
				au = l2 + 8
				bR = *J(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 8)))
				*J(p.Add(a, u(n))) = bR
				*J(p.Add(a, u(l2))) = bK
				*J(p.Add(a, u(as))) = bM
				*J(p.Add(a, u(at))) = bO
				*J(p.Add(a, u(au))) = bQ
			}
		} else {
			bu = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
			bv = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
			*J(p.Add(a, u(l0))) = bv
			X = 24
			Y = l0 + X
			bw = *J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8)))
			Z = l2 + X
			bx = *J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8)))
			*J(p.Add(a, u(Y))) = bx
			aa = 16
			ab = l0 + aa
			by = *J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8)))
			ac = l2 + aa
			bz = *J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8)))
			*J(p.Add(a, u(ab))) = bz
			ad = 8
			ae = l0 + ad
			bA = *J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8)))
			af = l2 + ad
			bB = *J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8)))
			*J(p.Add(a, u(ae))) = bB
			*J(p.Add(a, u(l2))) = bu
			*J(p.Add(a, u(Z))) = bw
			*J(p.Add(a, u(ac))) = by
			*J(p.Add(a, u(af))) = bA
		}
	} else {
		if b == 0 {
		} else {
			be = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
			bf = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
			*J(p.Add(a, u(l1))) = bf
			G = 24
			e = l1 + G
			bg = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
			H = l2 + G
			bh = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
			*J(p.Add(a, u(e))) = bh
			I = 16
			f = l1 + I
			bi = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
			K = l2 + I
			bj = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
			*J(p.Add(a, u(f))) = bj
			L = 8
			g = l1 + L
			bk = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
			N = l2 + L
			bl = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
			*J(p.Add(a, u(g))) = bl
			*J(p.Add(a, u(l2))) = be
			*J(p.Add(a, u(H))) = bg
			*J(p.Add(a, u(K))) = bi
			*J(p.Add(a, u(N))) = bk
			aC = Fn29370(m, l1, l0)
			a = m.M
			if aC == 0 {
				a4 = *D(p.Add(a, u(l1)))
				a5 = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
				h = base.F64_lt(a4, a5)
			} else {
				O = 8
				P = l1 + O
				Q = l0 + O
				aD = Fn29370(m, P, Q)
				a = m.M
				if aD == 0 {
					a2 = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
					a3 = *D(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8)))
					h = base.F64_lt(a2, a3)
				} else {
					R = 16
					S = l1 + R
					T = l0 + R
					aE = Fn29370(m, S, T)
					a = m.M
					if aE == 0 {
						a0 = *D(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8)))
						a1 = *D(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8)))
						h = base.F64_lt(a0, a1)
					} else {
						aY = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
						aZ = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
						h = base.F64_lt(aY, aZ)
					}
				}
			}
			if h == 0 {
			} else {
				bm = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
				bn = *J(p.Add(a, u(l1)))
				*J(p.Add(a, u(l0))) = bn
				U = l0 + 24
				bo = *J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8)))
				bp = *J(p.Add(a, u(e)))
				*J(p.Add(a, u(U))) = bp
				V = l0 + 16
				bq = *J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8)))
				br = *J(p.Add(a, u(f)))
				*J(p.Add(a, u(V))) = br
				W = l0 + 8
				bs = *J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8)))
				bt = *J(p.Add(a, u(g)))
				*J(p.Add(a, u(W))) = bt
				*J(p.Add(a, u(l1))) = bm
				*J(p.Add(a, u(e))) = bo
				*J(p.Add(a, u(f))) = bq
				*J(p.Add(a, u(g))) = bs
			}
		}
	}
	m.G0 = q + 160
	return
}
func Fn29852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ag, c, ah, e, z, A, ai, aj, C, ak, E, l, o, f, r, q i
	var al, am, an, ao, ap, F, aq, ar, s, as, G, at, K, au, av, t i
	var L, aw, g, ax, ay, N, O, P, az, w, Q, aA, k, aB, aC, aD i
	var aE, R, n, S, aF, aG, aH, aI, aJ, aK, aL, aM, x, aN, aO, T i
	var U, aP, V, W, aQ, aR, X, aS, Y, aT, Z, aa, aU, y i
	var ab, ac, ad, ae, aV, aW, aX, aY j
	var aZ, a0, a1, a2, a3, a4, af, a5, a6 d
	_, _ = aq, aN
	ag = m.G0
	c = ag - 224
	m.G0 = c
	ah = base.I32_div_s(l2-l1, i(24))
	if l2 == l1 {
		goto b
	}
	e = c + 136
	ab = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 8))) = ab
	ac = -1
	*J(p.Add(a, v(u(e))+56)) = ac
	z = -1
	*I(p.Add(a, v(u(e))+16)) = z
	*J(p.Add(a, v(u(e))+8)) = ac
	A = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 2))) = h(A)
	*I(p.Add(a, v(u(e))+76)) = z
	*B(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 1))) = b(A)
	Fn29300(m, c+160)
	a = m.M
	*J(p.Add(a, u(e))) = ab
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aZ = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 8))) = aZ
	a0 = *D(p.Add(a, v(u(l1))+8))
	*D(p.Add(a, v(u(c))+120)) = a0
	C = c + 160
	ak = base.I32_div_s(aj-ai, i(88))
	E = 1
	l = l1 + 40
	o = E
	f = ak
	r = 0
	q = E
f:
	if l+-16 != l2 {
		goto g
	}
	al = *I(p.Add(a, v(u(e))+64))
	if al == 0 {
		s = f
		goto h
	}
	am = i(*B(p.Add(a, v(u(e))+72)))
	if am != 0 {
		F = f
		goto i
	}
	an = *I(p.Add(a, v(u(l0))+4))
	ao = *I(p.Add(a, u(l0)))
	ap = base.I32_div_s(an-ao, i(88))
	F = ap
i:
	aq = Fn29855(m, l0, e)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	s = F
h:
	as = *I(p.Add(a, v(u(l0))+4))
	G = *I(p.Add(a, u(l0)))
	at = base.I32_div_s(as-G, i(88))
	if u(at) <= u(s) {
		goto b
	}
	K = G + s*88
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 72, 1))))
	if au != 0 {
		goto b
	}
	av = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 81, 1))) = b(av)
b:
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
	t = c + 96
	L = c + 88
	aw = m.G0
	g = aw - 16
	m.G0 = g
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	a3 = *D(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = a3
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	a4 = *D(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 8)))
	*D(p.Add(a, u(g))) = a4
	af = Fn29860(m, g+8, g)
	a = m.M
	if base.F64_lt(af, d(0)) != 0 {
		goto j
	}
	N = 0
k:
	if base.F64_gt(af, d(0)) != 0 {
		goto l
	}
	O = N
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = O
	Fn29861(m, t, L)
	a = m.M
	m.G0 = g + 16
	P = 0
	az = *I(p.Add(a, v(u(c))+88))
	if az != 0 {
		n = P
		goto c
	}
	w = c + 96
	Q = 0
	aA = m.G0
	k = aA - 16
	m.G0 = k
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	a5 = *D(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = a5
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	a6 = *D(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 8)))
	*D(p.Add(a, u(k))) = a6
	aD = Fn29370(m, k+8, k)
	a = m.M
	if aD == Q {
		R = Q
		goto n
	}
	aE = Fn29862(m, w)
	a = m.M
	R = aE
n:
	m.G0 = k + 16
	if R == 0 {
		n = P
		goto c
	}
	*J(p.Add(a, v(u(c))+88)) = -420906795107
	n = 1
c:
	S = *I(p.Add(a, v(u(e))+64))
	if S == 0 {
		V = f
		goto o
	}
	aF = *I(p.Add(a, v(u(c))+88))
	aG = *I(p.Add(a, u(e)))
	if aF != aG {
		goto d
	}
	if u(l6) < u(S) {
		goto d
	}
	aH = *I(p.Add(a, v(u(c))+92))
	aI = *I(p.Add(a, v(u(e))+4))
	if aH == aI {
		Y = f
		goto e
	}
d:
	aJ = i(*B(p.Add(a, v(u(e))+72)))
	if aJ != 0 {
		x = f
		goto p
	}
	aK = *I(p.Add(a, v(u(l0))+4))
	aL = *I(p.Add(a, u(l0)))
	aM = base.I32_div_s(aK-aL, i(88))
	x = aM
p:
	aN = Fn29855(m, l0, e)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	ad = 0
	*J(p.Add(a, v(u(c))+64)) = ad
	ae = -1
	*J(p.Add(a, v(u(c))+56)) = ae
	T = -1
	*I(p.Add(a, v(u(c))+16)) = T
	*J(p.Add(a, v(u(c))+8)) = ae
	U = 0
	*H(p.Add(a, v(u(c))+80)) = h(U)
	*I(p.Add(a, v(u(c))+76)) = T
	*B(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 1))) = b(U)
	Fn29300(m, c+24)
	a = m.M
	*J(p.Add(a, u(c))) = ad
	base.MemoryCopy(m, e, c, i(82))
	aP = *I(p.Add(a, v(u(e))+64))
	if aP != 0 {
		Y = x
		goto e
	}
	V = x
o:
	W = -1
	*I(p.Add(a, v(u(e))+56)) = o + W
	*I(p.Add(a, v(u(e))+76)) = r
	*B(p.Add(a, v(u(e))+72)) = b(n)
	*I(p.Add(a, v(u(e))+68)) = ah
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = aV
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l5+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 4))) = aQ
	if (n|(q^W))&1 != 0 {
		X = q
		goto q
	}
	aR = 1
	*B(p.Add(a, v(u(e))+80)) = b(aR)
	X = 0
q:
	aW = *J(p.Add(a, v(u(c))+88))
	*J(p.Add(a, u(e))) = aW
	Fn29858(m, C, c+120, c+104, l4)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Z = V
	aa = X
r:
	*I(p.Add(a, v(u(e))+60)) = o
	aU = *I(p.Add(a, v(u(e))+64))
	y = 1
	*I(p.Add(a, v(u(e))+64)) = aU + y
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8))) = aX
	aY = *J(p.Add(a, v(u(c))+104))
	*J(p.Add(a, v(u(c))+120)) = aY
	l = l + 24
	o = o + y
	f = Z
	r = r + (n ^ y)
	q = aa
	goto f
a:
	return
j:
	N = -1
	goto k
l:
	O = 1
	goto m
e:
	Fn29859(m, C, c+120, c+104, l4)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Z = Y
	aa = q
	goto r
}
func Fn30115(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.M
	var bX, y, af, e, ag, ah, C, D, j, a, aa, ai, au, a5, av, a6 i
	var a7, bY, bZ, b0, aw, a8, k, E, b1, l, b2, a9, b3, b4, ba, K i
	var L, ax, b5, F, b6, b7, b8, b9, bb, N, O, P, ay, ca, z, cb i
	var cc, cd, ce, cf, ab, az, aA, aj, cg, ak, bc, bd, be, bf, ch, bg i
	var ci, ac, aB, aC, al, cj, V, bh, ck, cl, d, cm, n, cn, bi, co i
	var cp, bj, G, f, cq, o, cr, bk, cs, ct, H, bl, g, cu, q, cv i
	var bm, cw, cx, cy, r, cz, bn, cA, cB, cC, s, cD, bo, cE, cF, bp i
	var bq, br, cG, cH, cI, aD, cJ, t, cK, W, cL, bs, aE, cM, am, bt i
	var aF, cN, bu, ad, Q, bv, bw, bx, aG, cO, by, aH, cP, aI, cQ, x i
	var bz, aJ, an, cR, bA, aK, cS, ao, aL, cT, ap, X, ae, bB, bC, bD i
	var aM, cU, bE, aN, cV, aq, ar, h, cW, cX, bF, R, Y, cY, aO, cZ i
	var bG, c0, bH, bI, aP, S, aQ, aR, aS, aT, aU, c1, as, aV, bJ, c2 i
	var bK, bL, bM, bN, c3, A, aW, w, c4, T, Z, c5, aX, c6, bO, c7 i
	var bP, bQ, aY, U, aZ, a0, a1, a2, a3, c8, at, a4, bR, c9, bS, bT i
	var bU, bV, da, J, bW i
	_, _, _, _, _, _ = b6, cl, c0, c3, c7, da
	bX = m.G0
	y = bX - 160
	m.G0 = y
	af = l0
	e = l1
	ag = l3
	ah = l4
k:
	C = e + -480
	D = e + -320
	j = e + -160
	a = af
	aa = ah
	ai = 1 - ag
x:
	au = e - a
	a5 = base.I32_div_s(au, i(160))
	switch a5 {
	case 0, 1:
		goto a
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto A
	case 5:
		goto B
	default:
	}
	if 3839 < au {
		goto C
	}
	if aa&1 == 0 {
		goto D
	}
	cf = m.G0
	ab = cf - 160
	m.G0 = ab
	if a == e {
		goto m
	}
	az = 0
	aA = a
E:
	aj = aA + 160
	if aj == e {
		goto m
	}
	cg = Fn30116(m, l2, aj, aA)
	c = m.M
	if cg == 0 {
		goto F
	}
	base.MemoryCopy(m, ab, aj, i(160))
	ak = az
G:
	bc = a + ak
	bd = 160
	base.MemoryCopy(m, bc+bd, bc, bd)
	if ak != 0 {
		goto H
	}
	bg = a
I:
	base.MemoryCopy(m, bg, ab, i(160))
F:
	az = az + 160
	aA = aj
	goto E
J:
	m.G0 = y + 160
	return
a:
	goto J
K:
	cQ = m.G0
	x = cQ - 320
	m.G0 = x
	base.MemoryCopy(m, x, a, i(160))
	bz = 0
L:
	aJ = bz + 160
	an = aJ + a
	cR = Fn30116(m, l2, an, x)
	c = m.M
	if cR != 0 {
		bz = aJ
		goto L
	}
	if aJ == 160 {
		goto M
	}
	bA = e
N:
	aK = bA + -160
	cS = Fn30116(m, l2, aK, x)
	c = m.M
	if cS == 0 {
		bA = aK
		goto N
	}
	ap = aK
n:
	X = an
	ae = ap
O:
	if u(ae) <= u(X) {
		goto P
	}
	bB = 160
	base.MemoryCopy(m, x+bB, X, bB)
	base.MemoryCopy(m, X, ae, i(160))
	bC = 160
	base.MemoryCopy(m, ae, x+bC, bC)
	bD = X
Q:
	aM = bD + 160
	cU = Fn30116(m, l2, aM, x)
	c = m.M
	if cU != 0 {
		bD = aM
		goto Q
	}
	bE = ae
R:
	aN = bE + -160
	cV = Fn30116(m, l2, aN, x)
	c = m.M
	if cV == 0 {
		bE = aN
		goto R
	}
	X = aM
	ae = aN
	goto O
B:
	bb = 160
	N = a + bb
	O = a + 320
	P = a + 480
	ay = e + -160
	ca = m.G0
	z = ca - bb
	m.G0 = z
	Fn30118(m, a, N, O, P, l2)
	c = m.M
	cb = Fn30116(m, l2, ay, P)
	c = m.M
	if cb == 0 {
		goto j
	}
	base.MemoryCopy(m, z, P, i(160))
	base.MemoryCopy(m, P, ay, i(160))
	base.MemoryCopy(m, ay, z, i(160))
	cc = Fn30116(m, l2, P, O)
	c = m.M
	if cc == 0 {
		goto j
	}
	base.MemoryCopy(m, z, O, i(160))
	base.MemoryCopy(m, O, P, i(160))
	base.MemoryCopy(m, P, z, i(160))
	cd = Fn30116(m, l2, O, N)
	c = m.M
	if cd == 0 {
		goto j
	}
	base.MemoryCopy(m, z, N, i(160))
	base.MemoryCopy(m, N, O, i(160))
	base.MemoryCopy(m, O, z, i(160))
	ce = Fn30116(m, l2, N, a)
	c = m.M
	if ce == 0 {
		goto j
	}
	base.MemoryCopy(m, z, a, i(160))
	base.MemoryCopy(m, a, N, i(160))
	base.MemoryCopy(m, N, z, i(160))
j:
	m.G0 = z + 160
	goto a
A:
	ba = 160
	K = a + ba
	L = a + 320
	ax = e + -160
	b5 = m.G0
	F = b5 - ba
	m.G0 = F
	b6 = Fn30117(m, a, K, L, l2)
	c = m.M
	b7 = Fn30116(m, l2, ax, L)
	c = m.M
	if b7 == 0 {
		goto l
	}
	base.MemoryCopy(m, F, L, i(160))
	base.MemoryCopy(m, L, ax, i(160))
	base.MemoryCopy(m, ax, F, i(160))
	b8 = Fn30116(m, l2, L, K)
	c = m.M
	if b8 == 0 {
		goto l
	}
	base.MemoryCopy(m, F, K, i(160))
	base.MemoryCopy(m, K, L, i(160))
	base.MemoryCopy(m, L, F, i(160))
	b9 = Fn30116(m, l2, K, a)
	c = m.M
	if b9 == 0 {
		goto l
	}
	base.MemoryCopy(m, F, a, i(160))
	base.MemoryCopy(m, a, K, i(160))
	base.MemoryCopy(m, K, F, i(160))
l:
	m.G0 = F + 160
	goto a
z:
	a8 = 160
	k = a + a8
	E = e + -160
	b1 = m.G0
	l = b1 - a8
	m.G0 = l
	b2 = Fn30116(m, l2, k, a)
	c = m.M
	a9 = Fn30116(m, l2, E, k)
	c = m.M
	if b2 != 0 {
		goto S
	}
	if a9 == 0 {
		goto d
	}
	base.MemoryCopy(m, l, k, i(160))
	base.MemoryCopy(m, k, E, i(160))
	base.MemoryCopy(m, E, l, i(160))
	b3 = Fn30116(m, l2, k, a)
	c = m.M
	if b3 == 0 {
		goto d
	}
	base.MemoryCopy(m, l, a, i(160))
	base.MemoryCopy(m, a, k, i(160))
	base.MemoryCopy(m, k, l, i(160))
d:
	m.G0 = l + 160
	goto a
y:
	av = e + -160
	a6 = e + -124
	a7 = a + 36
	bY = Fn29683(m, a6, a7)
	c = m.M
	if bY == 0 {
		goto T
	}
	aw = 1
o:
	if aw == 0 {
		goto a
	}
	base.MemoryCopy(m, y, a, i(160))
	base.MemoryCopy(m, a, av, i(160))
	base.MemoryCopy(m, av, y, i(160))
	goto a
T:
	bZ = Fn29684(m, a6, a7)
	c = m.M
	if bZ == 0 {
		aw = 0
		goto o
	}
	b0 = Fn30126(m, av, a)
	c = m.M
	aw = b0
	goto o
S:
	if a9 != 0 {
		base.MemoryCopy(m, l, a, i(160))
		base.MemoryCopy(m, a, E, i(160))
		base.MemoryCopy(m, E, l, i(160))
		goto d
	}
	base.MemoryCopy(m, l, a, i(160))
	base.MemoryCopy(m, a, k, i(160))
	base.MemoryCopy(m, k, l, i(160))
	b4 = Fn30116(m, l2, E, k)
	c = m.M
	if b4 == 0 {
		goto d
	}
	base.MemoryCopy(m, l, k, i(160))
	base.MemoryCopy(m, k, E, i(160))
	base.MemoryCopy(m, E, l, i(160))
	goto d
C:
	if ai != 1 {
		goto U
	}
	if a == e {
		goto V
	}
	cl = Fn30127(m, a, e, e, l2)
	c = m.M
V:
	goto a
D:
	ci = m.G0
	ac = ci - 160
	m.G0 = ac
	if a == e {
		goto p
	}
	aB = a
	aC = a + -160
W:
	al = aB + 160
	if al == e {
		goto p
	}
	cj = Fn30116(m, l2, al, aB)
	c = m.M
	if cj == 0 {
		goto X
	}
	base.MemoryCopy(m, ac, al, i(160))
	V = aC
Y:
	bh = 160
	base.MemoryCopy(m, V+320, V+bh, bh)
	ck = Fn30116(m, l2, ac, V)
	c = m.M
	if ck != 0 {
		V = V + -160
		goto Y
	}
	bW = 160
	base.MemoryCopy(m, V+bW, ac, bW)
X:
	aB = al
	aC = aC + 160
	goto W
m:
	m.G0 = ab + 160
	goto a
Z:
	bg = bf + 160
	goto I
H:
	be = ak + -160
	bf = be + a
	ch = Fn30116(m, l2, ab, bf)
	c = m.M
	if ch != 0 {
		ak = be
		goto G
	}
	goto Z
p:
	m.G0 = ac + 160
	goto a
U:
	d = a + i(u(a5)>>1)*160
	if u(au) < 20481 {
		goto aa
	}
	cm = m.G0
	n = cm - 160
	m.G0 = n
	cn = Fn30116(m, l2, d, a)
	c = m.M
	bi = Fn30116(m, l2, j, d)
	c = m.M
	if cn != 0 {
		goto ab
	}
	if bi == 0 {
		goto e
	}
	base.MemoryCopy(m, n, d, i(160))
	base.MemoryCopy(m, d, j, i(160))
	base.MemoryCopy(m, j, n, i(160))
	co = Fn30116(m, l2, d, a)
	c = m.M
	if co == 0 {
		goto e
	}
	base.MemoryCopy(m, n, a, i(160))
	base.MemoryCopy(m, a, d, i(160))
	base.MemoryCopy(m, d, n, i(160))
e:
	m.G0 = n + 160
	bj = 160
	G = a + bj
	f = d + -160
	cq = m.G0
	o = cq - bj
	m.G0 = o
	cr = Fn30116(m, l2, f, G)
	c = m.M
	bk = Fn30116(m, l2, D, f)
	c = m.M
	if cr != 0 {
		goto ac
	}
	if bk == 0 {
		goto f
	}
	base.MemoryCopy(m, o, f, i(160))
	base.MemoryCopy(m, f, D, i(160))
	base.MemoryCopy(m, D, o, i(160))
	cs = Fn30116(m, l2, f, G)
	c = m.M
	if cs == 0 {
		goto f
	}
	base.MemoryCopy(m, o, G, i(160))
	base.MemoryCopy(m, G, f, i(160))
	base.MemoryCopy(m, f, o, i(160))
f:
	m.G0 = o + 160
	H = a + 320
	bl = 160
	g = d + bl
	cu = m.G0
	q = cu - bl
	m.G0 = q
	cv = Fn30116(m, l2, g, H)
	c = m.M
	bm = Fn30116(m, l2, C, g)
	c = m.M
	if cv != 0 {
		goto ad
	}
	if bm == 0 {
		goto g
	}
	base.MemoryCopy(m, q, g, i(160))
	base.MemoryCopy(m, g, C, i(160))
	base.MemoryCopy(m, C, q, i(160))
	cw = Fn30116(m, l2, g, H)
	c = m.M
	if cw == 0 {
		goto g
	}
	base.MemoryCopy(m, q, H, i(160))
	base.MemoryCopy(m, H, g, i(160))
	base.MemoryCopy(m, g, q, i(160))
g:
	m.G0 = q + 160
	cy = m.G0
	r = cy - 160
	m.G0 = r
	cz = Fn30116(m, l2, d, f)
	c = m.M
	bn = Fn30116(m, l2, g, d)
	c = m.M
	if cz != 0 {
		goto ae
	}
	if bn == 0 {
		goto h
	}
	base.MemoryCopy(m, r, d, i(160))
	base.MemoryCopy(m, d, g, i(160))
	base.MemoryCopy(m, g, r, i(160))
	cA = Fn30116(m, l2, d, f)
	c = m.M
	if cA == 0 {
		goto h
	}
	base.MemoryCopy(m, r, f, i(160))
	base.MemoryCopy(m, f, d, i(160))
	base.MemoryCopy(m, d, r, i(160))
h:
	m.G0 = r + 160
	base.MemoryCopy(m, y, a, i(160))
	base.MemoryCopy(m, a, d, i(160))
	base.MemoryCopy(m, d, y, i(160))
af:
	bp = aa & 1
	if bp != 0 {
		goto q
	}
	bq = a + -124
	br = a + 36
	cG = Fn29683(m, bq, br)
	c = m.M
	if cG == 0 {
		goto ag
	}
	aD = 1
r:
	if aD != 0 {
		goto q
	}
	cJ = m.G0
	t = cJ - 320
	m.G0 = t
	base.MemoryCopy(m, t, a, i(160))
	cK = Fn30116(m, l2, t, e+-160)
	c = m.M
	if cK != 0 {
		goto ah
	}
	W = a + 160
ai:
	if u(e) <= u(W) {
		am = W
		goto s
	}
	cL = Fn30116(m, l2, t, W)
	c = m.M
	if cL == 0 {
		W = W + 160
		goto ai
	}
	am = W
s:
	if u(e) <= u(am) {
		bu = e
		goto aj
	}
	bt = e
ak:
	aF = bt + -160
	cN = Fn30116(m, l2, t, aF)
	c = m.M
	if cN != 0 {
		bt = aF
		goto ak
	}
	bu = aF
aj:
	ad = bu
	Q = am
al:
	if u(ad) <= u(Q) {
		goto am
	}
	bv = 160
	base.MemoryCopy(m, t+bv, Q, bv)
	base.MemoryCopy(m, Q, ad, i(160))
	bw = 160
	base.MemoryCopy(m, ad, t+bw, bw)
	bx = Q
an:
	aG = bx + 160
	cO = Fn30116(m, l2, t, aG)
	c = m.M
	if cO == 0 {
		bx = aG
		goto an
	}
	by = ad
ao:
	aH = by + -160
	cP = Fn30116(m, l2, t, aH)
	c = m.M
	if cP != 0 {
		by = aH
		goto ao
	}
	ad = aH
	Q = aG
	goto al
aa:
	cC = m.G0
	s = cC - 160
	m.G0 = s
	cD = Fn30116(m, l2, a, d)
	c = m.M
	bo = Fn30116(m, l2, j, a)
	c = m.M
	if cD != 0 {
		goto ap
	}
	if bo == 0 {
		goto i
	}
	base.MemoryCopy(m, s, a, i(160))
	base.MemoryCopy(m, a, j, i(160))
	base.MemoryCopy(m, j, s, i(160))
	cE = Fn30116(m, l2, a, d)
	c = m.M
	if cE == 0 {
		goto i
	}
	base.MemoryCopy(m, s, d, i(160))
	base.MemoryCopy(m, d, a, i(160))
	base.MemoryCopy(m, a, s, i(160))
i:
	m.G0 = s + 160
	goto af
ab:
	if bi != 0 {
		base.MemoryCopy(m, n, a, i(160))
		base.MemoryCopy(m, a, j, i(160))
		base.MemoryCopy(m, j, n, i(160))
		goto e
	}
	base.MemoryCopy(m, n, a, i(160))
	base.MemoryCopy(m, a, d, i(160))
	base.MemoryCopy(m, d, n, i(160))
	cp = Fn30116(m, l2, j, d)
	c = m.M
	if cp == 0 {
		goto e
	}
	base.MemoryCopy(m, n, d, i(160))
	base.MemoryCopy(m, d, j, i(160))
	base.MemoryCopy(m, j, n, i(160))
	goto e
ac:
	if bk != 0 {
		base.MemoryCopy(m, o, G, i(160))
		base.MemoryCopy(m, G, D, i(160))
		base.MemoryCopy(m, D, o, i(160))
		goto f
	}
	base.MemoryCopy(m, o, G, i(160))
	base.MemoryCopy(m, G, f, i(160))
	base.MemoryCopy(m, f, o, i(160))
	ct = Fn30116(m, l2, D, f)
	c = m.M
	if ct == 0 {
		goto f
	}
	base.MemoryCopy(m, o, f, i(160))
	base.MemoryCopy(m, f, D, i(160))
	base.MemoryCopy(m, D, o, i(160))
	goto f
ad:
	if bm != 0 {
		base.MemoryCopy(m, q, H, i(160))
		base.MemoryCopy(m, H, C, i(160))
		base.MemoryCopy(m, C, q, i(160))
		goto g
	}
	base.MemoryCopy(m, q, H, i(160))
	base.MemoryCopy(m, H, g, i(160))
	base.MemoryCopy(m, g, q, i(160))
	cx = Fn30116(m, l2, C, g)
	c = m.M
	if cx == 0 {
		goto g
	}
	base.MemoryCopy(m, q, g, i(160))
	base.MemoryCopy(m, g, C, i(160))
	base.MemoryCopy(m, C, q, i(160))
	goto g
ae:
	if bn != 0 {
		base.MemoryCopy(m, r, f, i(160))
		base.MemoryCopy(m, f, g, i(160))
		base.MemoryCopy(m, g, r, i(160))
		goto h
	}
	base.MemoryCopy(m, r, f, i(160))
	base.MemoryCopy(m, f, d, i(160))
	base.MemoryCopy(m, d, r, i(160))
	cB = Fn30116(m, l2, g, d)
	c = m.M
	if cB == 0 {
		goto h
	}
	base.MemoryCopy(m, r, d, i(160))
	base.MemoryCopy(m, d, g, i(160))
	base.MemoryCopy(m, g, r, i(160))
	goto h
ap:
	if bo != 0 {
		base.MemoryCopy(m, s, d, i(160))
		base.MemoryCopy(m, d, j, i(160))
		base.MemoryCopy(m, j, s, i(160))
		goto i
	}
	base.MemoryCopy(m, s, d, i(160))
	base.MemoryCopy(m, d, a, i(160))
	base.MemoryCopy(m, a, s, i(160))
	cF = Fn30116(m, l2, j, a)
	c = m.M
	if cF == 0 {
		goto i
	}
	base.MemoryCopy(m, s, a, i(160))
	base.MemoryCopy(m, a, j, i(160))
	base.MemoryCopy(m, j, s, i(160))
	goto i
q:
	goto K
ag:
	cH = Fn29684(m, bq, br)
	c = m.M
	if cH == 0 {
		aD = 0
		goto r
	}
	cI = Fn30126(m, a+-160, a)
	c = m.M
	aD = cI
	goto r
aq:
	a = Q
	aa = 0
	ai = ai + 1
	goto x
ah:
	bs = a
ar:
	aE = bs + 160
	cM = Fn30116(m, l2, t, aE)
	c = m.M
	if cM == 0 {
		bs = aE
		goto ar
	}
	am = aE
	goto s
am:
	aI = Q + -160
	if a == aI {
		goto as
	}
	base.MemoryCopy(m, a, aI, i(160))
as:
	base.MemoryCopy(m, aI, t, i(160))
	m.G0 = t + 320
	goto aq
at:
	ar = 0 - ai
	h = *I(p.Add(c, u(y)))
	cW = i(*B(p.Add(c, v(u(y))+4)))
	if cW != 1 {
		goto t
	}
	cX = m.G0
	bF = 160
	R = cX - bF
	m.G0 = R
	Y = 1
	cY = base.I32_div_s(h-a, bF)
	switch cY {
	case 0, 1:
		A = Y
		goto b
	case 2:
		goto au
	case 3:
		goto av
	case 4:
		goto aw
	case 5:
		goto ax
	default:
	}
	bG = a + 320
	c0 = Fn30117(m, a, a+160, bG, l2)
	c = m.M
	bH = 0
	aP = bG
	aQ = a + 480
	aS = bH
	aU = bH
	bI = aP
	S = aQ
	aR = aS
	aT = aU
ay:
	if S == h {
		A = 1
		goto b
	}
	c1 = Fn30116(m, l2, S, bI)
	c = m.M
	if c1 == 0 {
		bM = aT
		goto u
	}
	base.MemoryCopy(m, R, S, i(160))
	as = aR
az:
	aV = a + as
	base.MemoryCopy(m, aV+480, aV+320, i(160))
	if as != -320 {
		goto aA
	}
	bK = a
aB:
	base.MemoryCopy(m, bK, R, i(160))
	bL = aT + 1
	if bL != 8 {
		bM = bL
		goto u
	}
	A = base.B2i32(S+160 == h)
b:
	m.G0 = R + 160
	aW = 160
	w = h + aW
	c4 = m.G0
	T = c4 - aW
	m.G0 = T
	Z = 1
	c5 = base.I32_div_s(e-w, aW)
	switch c5 {
	case 0, 1:
		J = Z
		goto c
	case 2:
		goto aC
	case 3:
		goto aD
	case 4:
		goto aE
	case 5:
		goto aF
	default:
	}
	bO = h + 480
	c7 = Fn30117(m, w, h+320, bO, l2)
	c = m.M
	bP = 0
	aY = bO
	aZ = h + 640
	a1 = bP
	a3 = bP
	bQ = aY
	U = aZ
	a0 = a1
	a2 = a3
aG:
	if U == e {
		J = 1
		goto c
	}
	c8 = Fn30116(m, l2, U, bQ)
	c = m.M
	if c8 == 0 {
		bU = a2
		goto v
	}
	base.MemoryCopy(m, T, U, i(160))
	at = a0
aH:
	a4 = w + at
	base.MemoryCopy(m, a4+480, a4+320, i(160))
	if at != -320 {
		goto aI
	}
	bS = w
aJ:
	base.MemoryCopy(m, bS, T, i(160))
	bT = a2 + 1
	if bT != 8 {
		bU = bT
		goto v
	}
	J = base.B2i32(U+160 == e)
c:
	m.G0 = T + 160
	if J == 0 {
		goto aK
	}
	if A == 0 {
		af = a
		e = h
		ag = ar
		ah = aa
		goto k
	}
	goto a
M:
	ao = e
aL:
	if u(ao) <= u(an) {
		ap = ao
		goto n
	}
	aL = ao + -160
	cT = Fn30116(m, l2, aL, x)
	c = m.M
	if cT == 0 {
		ao = aL
		goto aL
	}
	ap = aL
	goto n
P:
	aq = X + -160
	if a == aq {
		goto aM
	}
	base.MemoryCopy(m, a, aq, i(160))
aM:
	base.MemoryCopy(m, aq, x, i(160))
	*B(p.Add(c, base.MemoryEA(m, v(u(y)), 4, 1))) = b(base.B2i32(u(ap) <= u(an)))
	*I(p.Add(c, u(y))) = aq
	m.G0 = x + 320
	goto at
t:
	Fn30115(m, a, h, l2, ar, bp)
	c = m.M
	af = h + 160
	ag = ar
	ah = 0
	goto k
av:
	c3 = Fn30117(m, a, a+160, h+-160, l2)
	c = m.M
	A = Y
	goto b
ax:
	Fn30119(m, a, a+160, a+320, a+480, h+-160, l2)
	c = m.M
	A = Y
	goto b
aw:
	Fn30118(m, a, a+160, a+320, h+-160, l2)
	c = m.M
	A = Y
	goto b
au:
	aO = h + -160
	cZ = Fn30116(m, l2, aO, a)
	c = m.M
	if cZ == 0 {
		A = Y
		goto b
	}
	base.MemoryCopy(m, R, a, i(160))
	base.MemoryCopy(m, a, aO, i(160))
	base.MemoryCopy(m, aO, R, i(160))
	A = Y
	goto b
u:
	bN = 160
	aP = S
	aQ = S + bN
	aS = aR + bN
	aU = bM
	bI = aP
	S = aQ
	aR = aS
	aT = aU
	goto ay
aN:
	bK = a + bJ + 480
	goto aB
aA:
	bJ = as + -160
	c2 = Fn30116(m, l2, R, aV+160)
	c = m.M
	if c2 != 0 {
		as = bJ
		goto az
	}
	goto aN
aK:
	if A == 0 {
		goto t
	}
	af = w
	ag = ar
	ah = aa
	goto k
aD:
	da = Fn30117(m, w, h+320, e+-160, l2)
	c = m.M
	J = Z
	goto c
aF:
	Fn30119(m, w, h+320, h+480, h+640, e+-160, l2)
	c = m.M
	J = Z
	goto c
aE:
	Fn30118(m, w, h+320, h+480, e+-160, l2)
	c = m.M
	J = Z
	goto c
aC:
	aX = e + -160
	c6 = Fn30116(m, l2, aX, w)
	c = m.M
	if c6 == 0 {
		J = Z
		goto c
	}
	base.MemoryCopy(m, T, w, i(160))
	base.MemoryCopy(m, w, aX, i(160))
	base.MemoryCopy(m, aX, T, i(160))
	J = Z
	goto c
v:
	bV = 160
	aY = U
	aZ = U + bV
	a1 = a0 + bV
	a3 = bU
	bQ = aY
	U = aZ
	a0 = a1
	a2 = a3
	goto aG
w:
	bS = w + bR + 480
	goto aJ
aI:
	bR = at + -160
	c9 = Fn30116(m, l2, T, a4+160)
	c = m.M
	if c9 != 0 {
		at = bR
		goto aH
	}
	goto w
	goto w
}
func Fn30150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.M
	var bX, y, af, e, ag, ah, C, D, j, a, aa, ai, au, a5, av, a6 i
	var a7, bY, bZ, b0, aw, a8, k, E, b1, l, b2, a9, b3, b4, ba, K i
	var L, ax, b5, F, b6, b7, b8, b9, bb, N, O, P, ay, ca, z, cb i
	var cc, cd, ce, cf, ab, az, aA, aj, cg, ak, bc, bd, be, bf, ch, bg i
	var ci, ac, aB, aC, al, cj, V, bh, ck, cl, d, cm, n, cn, bi, co i
	var cp, bj, G, f, cq, o, cr, bk, cs, ct, H, bl, g, cu, q, cv i
	var bm, cw, cx, cy, r, cz, bn, cA, cB, cC, s, cD, bo, cE, cF, bp i
	var bq, br, cG, cH, cI, aD, cJ, t, cK, W, cL, bs, aE, cM, am, bt i
	var aF, cN, bu, ad, Q, bv, bw, bx, aG, cO, by, aH, cP, aI, cQ, x i
	var bz, aJ, an, cR, bA, aK, cS, ao, aL, cT, ap, X, ae, bB, bC, bD i
	var aM, cU, bE, aN, cV, aq, ar, h, cW, cX, bF, R, Y, cY, aO, cZ i
	var bG, c0, bH, bI, aP, S, aQ, aR, aS, aT, aU, c1, as, aV, bJ, c2 i
	var bK, bL, bM, bN, c3, A, aW, w, c4, T, Z, c5, aX, c6, bO, c7 i
	var bP, bQ, aY, U, aZ, a0, a1, a2, a3, c8, at, a4, bR, c9, bS, bT i
	var bU, bV, da, J, bW i
	_, _, _, _, _, _ = b6, cl, c0, c3, c7, da
	bX = m.G0
	y = bX - 160
	m.G0 = y
	af = l0
	e = l1
	ag = l3
	ah = l4
k:
	C = e + -480
	D = e + -320
	j = e + -160
	a = af
	aa = ah
	ai = 1 - ag
x:
	au = e - a
	a5 = base.I32_div_s(au, i(160))
	switch a5 {
	case 0, 1:
		goto a
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto A
	case 5:
		goto B
	default:
	}
	if 3839 < au {
		goto C
	}
	if aa&1 == 0 {
		goto D
	}
	cf = m.G0
	ab = cf - 160
	m.G0 = ab
	if a == e {
		goto m
	}
	az = 0
	aA = a
E:
	aj = aA + 160
	if aj == e {
		goto m
	}
	cg = Fn30151(m, l2, aj, aA)
	c = m.M
	if cg == 0 {
		goto F
	}
	base.MemoryCopy(m, ab, aj, i(160))
	ak = az
G:
	bc = a + ak
	bd = 160
	base.MemoryCopy(m, bc+bd, bc, bd)
	if ak != 0 {
		goto H
	}
	bg = a
I:
	base.MemoryCopy(m, bg, ab, i(160))
F:
	az = az + 160
	aA = aj
	goto E
J:
	m.G0 = y + 160
	return
a:
	goto J
K:
	cQ = m.G0
	x = cQ - 320
	m.G0 = x
	base.MemoryCopy(m, x, a, i(160))
	bz = 0
L:
	aJ = bz + 160
	an = aJ + a
	cR = Fn30151(m, l2, an, x)
	c = m.M
	if cR != 0 {
		bz = aJ
		goto L
	}
	if aJ == 160 {
		goto M
	}
	bA = e
N:
	aK = bA + -160
	cS = Fn30151(m, l2, aK, x)
	c = m.M
	if cS == 0 {
		bA = aK
		goto N
	}
	ap = aK
n:
	X = an
	ae = ap
O:
	if u(ae) <= u(X) {
		goto P
	}
	bB = 160
	base.MemoryCopy(m, x+bB, X, bB)
	base.MemoryCopy(m, X, ae, i(160))
	bC = 160
	base.MemoryCopy(m, ae, x+bC, bC)
	bD = X
Q:
	aM = bD + 160
	cU = Fn30151(m, l2, aM, x)
	c = m.M
	if cU != 0 {
		bD = aM
		goto Q
	}
	bE = ae
R:
	aN = bE + -160
	cV = Fn30151(m, l2, aN, x)
	c = m.M
	if cV == 0 {
		bE = aN
		goto R
	}
	X = aM
	ae = aN
	goto O
B:
	bb = 160
	N = a + bb
	O = a + 320
	P = a + 480
	ay = e + -160
	ca = m.G0
	z = ca - bb
	m.G0 = z
	Fn30153(m, a, N, O, P, l2)
	c = m.M
	cb = Fn30151(m, l2, ay, P)
	c = m.M
	if cb == 0 {
		goto j
	}
	base.MemoryCopy(m, z, P, i(160))
	base.MemoryCopy(m, P, ay, i(160))
	base.MemoryCopy(m, ay, z, i(160))
	cc = Fn30151(m, l2, P, O)
	c = m.M
	if cc == 0 {
		goto j
	}
	base.MemoryCopy(m, z, O, i(160))
	base.MemoryCopy(m, O, P, i(160))
	base.MemoryCopy(m, P, z, i(160))
	cd = Fn30151(m, l2, O, N)
	c = m.M
	if cd == 0 {
		goto j
	}
	base.MemoryCopy(m, z, N, i(160))
	base.MemoryCopy(m, N, O, i(160))
	base.MemoryCopy(m, O, z, i(160))
	ce = Fn30151(m, l2, N, a)
	c = m.M
	if ce == 0 {
		goto j
	}
	base.MemoryCopy(m, z, a, i(160))
	base.MemoryCopy(m, a, N, i(160))
	base.MemoryCopy(m, N, z, i(160))
j:
	m.G0 = z + 160
	goto a
A:
	ba = 160
	K = a + ba
	L = a + 320
	ax = e + -160
	b5 = m.G0
	F = b5 - ba
	m.G0 = F
	b6 = Fn30152(m, a, K, L, l2)
	c = m.M
	b7 = Fn30151(m, l2, ax, L)
	c = m.M
	if b7 == 0 {
		goto l
	}
	base.MemoryCopy(m, F, L, i(160))
	base.MemoryCopy(m, L, ax, i(160))
	base.MemoryCopy(m, ax, F, i(160))
	b8 = Fn30151(m, l2, L, K)
	c = m.M
	if b8 == 0 {
		goto l
	}
	base.MemoryCopy(m, F, K, i(160))
	base.MemoryCopy(m, K, L, i(160))
	base.MemoryCopy(m, L, F, i(160))
	b9 = Fn30151(m, l2, K, a)
	c = m.M
	if b9 == 0 {
		goto l
	}
	base.MemoryCopy(m, F, a, i(160))
	base.MemoryCopy(m, a, K, i(160))
	base.MemoryCopy(m, K, F, i(160))
l:
	m.G0 = F + 160
	goto a
z:
	a8 = 160
	k = a + a8
	E = e + -160
	b1 = m.G0
	l = b1 - a8
	m.G0 = l
	b2 = Fn30151(m, l2, k, a)
	c = m.M
	a9 = Fn30151(m, l2, E, k)
	c = m.M
	if b2 != 0 {
		goto S
	}
	if a9 == 0 {
		goto d
	}
	base.MemoryCopy(m, l, k, i(160))
	base.MemoryCopy(m, k, E, i(160))
	base.MemoryCopy(m, E, l, i(160))
	b3 = Fn30151(m, l2, k, a)
	c = m.M
	if b3 == 0 {
		goto d
	}
	base.MemoryCopy(m, l, a, i(160))
	base.MemoryCopy(m, a, k, i(160))
	base.MemoryCopy(m, k, l, i(160))
d:
	m.G0 = l + 160
	goto a
y:
	av = e + -160
	a6 = e + -60
	a7 = a + 100
	bY = Fn29683(m, a6, a7)
	c = m.M
	if bY == 0 {
		goto T
	}
	aw = 1
o:
	if aw == 0 {
		goto a
	}
	base.MemoryCopy(m, y, a, i(160))
	base.MemoryCopy(m, a, av, i(160))
	base.MemoryCopy(m, av, y, i(160))
	goto a
T:
	bZ = Fn29684(m, a6, a7)
	c = m.M
	if bZ == 0 {
		aw = 0
		goto o
	}
	b0 = Fn30161(m, av, a)
	c = m.M
	aw = b0
	goto o
S:
	if a9 != 0 {
		base.MemoryCopy(m, l, a, i(160))
		base.MemoryCopy(m, a, E, i(160))
		base.MemoryCopy(m, E, l, i(160))
		goto d
	}
	base.MemoryCopy(m, l, a, i(160))
	base.MemoryCopy(m, a, k, i(160))
	base.MemoryCopy(m, k, l, i(160))
	b4 = Fn30151(m, l2, E, k)
	c = m.M
	if b4 == 0 {
		goto d
	}
	base.MemoryCopy(m, l, k, i(160))
	base.MemoryCopy(m, k, E, i(160))
	base.MemoryCopy(m, E, l, i(160))
	goto d
C:
	if ai != 1 {
		goto U
	}
	if a == e {
		goto V
	}
	cl = Fn30162(m, a, e, e, l2)
	c = m.M
V:
	goto a
D:
	ci = m.G0
	ac = ci - 160
	m.G0 = ac
	if a == e {
		goto p
	}
	aB = a
	aC = a + -160
W:
	al = aB + 160
	if al == e {
		goto p
	}
	cj = Fn30151(m, l2, al, aB)
	c = m.M
	if cj == 0 {
		goto X
	}
	base.MemoryCopy(m, ac, al, i(160))
	V = aC
Y:
	bh = 160
	base.MemoryCopy(m, V+320, V+bh, bh)
	ck = Fn30151(m, l2, ac, V)
	c = m.M
	if ck != 0 {
		V = V + -160
		goto Y
	}
	bW = 160
	base.MemoryCopy(m, V+bW, ac, bW)
X:
	aB = al
	aC = aC + 160
	goto W
m:
	m.G0 = ab + 160
	goto a
Z:
	bg = bf + 160
	goto I
H:
	be = ak + -160
	bf = be + a
	ch = Fn30151(m, l2, ab, bf)
	c = m.M
	if ch != 0 {
		ak = be
		goto G
	}
	goto Z
p:
	m.G0 = ac + 160
	goto a
U:
	d = a + i(u(a5)>>1)*160
	if u(au) < 20481 {
		goto aa
	}
	cm = m.G0
	n = cm - 160
	m.G0 = n
	cn = Fn30151(m, l2, d, a)
	c = m.M
	bi = Fn30151(m, l2, j, d)
	c = m.M
	if cn != 0 {
		goto ab
	}
	if bi == 0 {
		goto e
	}
	base.MemoryCopy(m, n, d, i(160))
	base.MemoryCopy(m, d, j, i(160))
	base.MemoryCopy(m, j, n, i(160))
	co = Fn30151(m, l2, d, a)
	c = m.M
	if co == 0 {
		goto e
	}
	base.MemoryCopy(m, n, a, i(160))
	base.MemoryCopy(m, a, d, i(160))
	base.MemoryCopy(m, d, n, i(160))
e:
	m.G0 = n + 160
	bj = 160
	G = a + bj
	f = d + -160
	cq = m.G0
	o = cq - bj
	m.G0 = o
	cr = Fn30151(m, l2, f, G)
	c = m.M
	bk = Fn30151(m, l2, D, f)
	c = m.M
	if cr != 0 {
		goto ac
	}
	if bk == 0 {
		goto f
	}
	base.MemoryCopy(m, o, f, i(160))
	base.MemoryCopy(m, f, D, i(160))
	base.MemoryCopy(m, D, o, i(160))
	cs = Fn30151(m, l2, f, G)
	c = m.M
	if cs == 0 {
		goto f
	}
	base.MemoryCopy(m, o, G, i(160))
	base.MemoryCopy(m, G, f, i(160))
	base.MemoryCopy(m, f, o, i(160))
f:
	m.G0 = o + 160
	H = a + 320
	bl = 160
	g = d + bl
	cu = m.G0
	q = cu - bl
	m.G0 = q
	cv = Fn30151(m, l2, g, H)
	c = m.M
	bm = Fn30151(m, l2, C, g)
	c = m.M
	if cv != 0 {
		goto ad
	}
	if bm == 0 {
		goto g
	}
	base.MemoryCopy(m, q, g, i(160))
	base.MemoryCopy(m, g, C, i(160))
	base.MemoryCopy(m, C, q, i(160))
	cw = Fn30151(m, l2, g, H)
	c = m.M
	if cw == 0 {
		goto g
	}
	base.MemoryCopy(m, q, H, i(160))
	base.MemoryCopy(m, H, g, i(160))
	base.MemoryCopy(m, g, q, i(160))
g:
	m.G0 = q + 160
	cy = m.G0
	r = cy - 160
	m.G0 = r
	cz = Fn30151(m, l2, d, f)
	c = m.M
	bn = Fn30151(m, l2, g, d)
	c = m.M
	if cz != 0 {
		goto ae
	}
	if bn == 0 {
		goto h
	}
	base.MemoryCopy(m, r, d, i(160))
	base.MemoryCopy(m, d, g, i(160))
	base.MemoryCopy(m, g, r, i(160))
	cA = Fn30151(m, l2, d, f)
	c = m.M
	if cA == 0 {
		goto h
	}
	base.MemoryCopy(m, r, f, i(160))
	base.MemoryCopy(m, f, d, i(160))
	base.MemoryCopy(m, d, r, i(160))
h:
	m.G0 = r + 160
	base.MemoryCopy(m, y, a, i(160))
	base.MemoryCopy(m, a, d, i(160))
	base.MemoryCopy(m, d, y, i(160))
af:
	bp = aa & 1
	if bp != 0 {
		goto q
	}
	bq = a + -60
	br = a + 100
	cG = Fn29683(m, bq, br)
	c = m.M
	if cG == 0 {
		goto ag
	}
	aD = 1
r:
	if aD != 0 {
		goto q
	}
	cJ = m.G0
	t = cJ - 320
	m.G0 = t
	base.MemoryCopy(m, t, a, i(160))
	cK = Fn30151(m, l2, t, e+-160)
	c = m.M
	if cK != 0 {
		goto ah
	}
	W = a + 160
ai:
	if u(e) <= u(W) {
		am = W
		goto s
	}
	cL = Fn30151(m, l2, t, W)
	c = m.M
	if cL == 0 {
		W = W + 160
		goto ai
	}
	am = W
s:
	if u(e) <= u(am) {
		bu = e
		goto aj
	}
	bt = e
ak:
	aF = bt + -160
	cN = Fn30151(m, l2, t, aF)
	c = m.M
	if cN != 0 {
		bt = aF
		goto ak
	}
	bu = aF
aj:
	ad = bu
	Q = am
al:
	if u(ad) <= u(Q) {
		goto am
	}
	bv = 160
	base.MemoryCopy(m, t+bv, Q, bv)
	base.MemoryCopy(m, Q, ad, i(160))
	bw = 160
	base.MemoryCopy(m, ad, t+bw, bw)
	bx = Q
an:
	aG = bx + 160
	cO = Fn30151(m, l2, t, aG)
	c = m.M
	if cO == 0 {
		bx = aG
		goto an
	}
	by = ad
ao:
	aH = by + -160
	cP = Fn30151(m, l2, t, aH)
	c = m.M
	if cP != 0 {
		by = aH
		goto ao
	}
	ad = aH
	Q = aG
	goto al
aa:
	cC = m.G0
	s = cC - 160
	m.G0 = s
	cD = Fn30151(m, l2, a, d)
	c = m.M
	bo = Fn30151(m, l2, j, a)
	c = m.M
	if cD != 0 {
		goto ap
	}
	if bo == 0 {
		goto i
	}
	base.MemoryCopy(m, s, a, i(160))
	base.MemoryCopy(m, a, j, i(160))
	base.MemoryCopy(m, j, s, i(160))
	cE = Fn30151(m, l2, a, d)
	c = m.M
	if cE == 0 {
		goto i
	}
	base.MemoryCopy(m, s, d, i(160))
	base.MemoryCopy(m, d, a, i(160))
	base.MemoryCopy(m, a, s, i(160))
i:
	m.G0 = s + 160
	goto af
ab:
	if bi != 0 {
		base.MemoryCopy(m, n, a, i(160))
		base.MemoryCopy(m, a, j, i(160))
		base.MemoryCopy(m, j, n, i(160))
		goto e
	}
	base.MemoryCopy(m, n, a, i(160))
	base.MemoryCopy(m, a, d, i(160))
	base.MemoryCopy(m, d, n, i(160))
	cp = Fn30151(m, l2, j, d)
	c = m.M
	if cp == 0 {
		goto e
	}
	base.MemoryCopy(m, n, d, i(160))
	base.MemoryCopy(m, d, j, i(160))
	base.MemoryCopy(m, j, n, i(160))
	goto e
ac:
	if bk != 0 {
		base.MemoryCopy(m, o, G, i(160))
		base.MemoryCopy(m, G, D, i(160))
		base.MemoryCopy(m, D, o, i(160))
		goto f
	}
	base.MemoryCopy(m, o, G, i(160))
	base.MemoryCopy(m, G, f, i(160))
	base.MemoryCopy(m, f, o, i(160))
	ct = Fn30151(m, l2, D, f)
	c = m.M
	if ct == 0 {
		goto f
	}
	base.MemoryCopy(m, o, f, i(160))
	base.MemoryCopy(m, f, D, i(160))
	base.MemoryCopy(m, D, o, i(160))
	goto f
ad:
	if bm != 0 {
		base.MemoryCopy(m, q, H, i(160))
		base.MemoryCopy(m, H, C, i(160))
		base.MemoryCopy(m, C, q, i(160))
		goto g
	}
	base.MemoryCopy(m, q, H, i(160))
	base.MemoryCopy(m, H, g, i(160))
	base.MemoryCopy(m, g, q, i(160))
	cx = Fn30151(m, l2, C, g)
	c = m.M
	if cx == 0 {
		goto g
	}
	base.MemoryCopy(m, q, g, i(160))
	base.MemoryCopy(m, g, C, i(160))
	base.MemoryCopy(m, C, q, i(160))
	goto g
ae:
	if bn != 0 {
		base.MemoryCopy(m, r, f, i(160))
		base.MemoryCopy(m, f, g, i(160))
		base.MemoryCopy(m, g, r, i(160))
		goto h
	}
	base.MemoryCopy(m, r, f, i(160))
	base.MemoryCopy(m, f, d, i(160))
	base.MemoryCopy(m, d, r, i(160))
	cB = Fn30151(m, l2, g, d)
	c = m.M
	if cB == 0 {
		goto h
	}
	base.MemoryCopy(m, r, d, i(160))
	base.MemoryCopy(m, d, g, i(160))
	base.MemoryCopy(m, g, r, i(160))
	goto h
ap:
	if bo != 0 {
		base.MemoryCopy(m, s, d, i(160))
		base.MemoryCopy(m, d, j, i(160))
		base.MemoryCopy(m, j, s, i(160))
		goto i
	}
	base.MemoryCopy(m, s, d, i(160))
	base.MemoryCopy(m, d, a, i(160))
	base.MemoryCopy(m, a, s, i(160))
	cF = Fn30151(m, l2, j, a)
	c = m.M
	if cF == 0 {
		goto i
	}
	base.MemoryCopy(m, s, a, i(160))
	base.MemoryCopy(m, a, j, i(160))
	base.MemoryCopy(m, j, s, i(160))
	goto i
q:
	goto K
ag:
	cH = Fn29684(m, bq, br)
	c = m.M
	if cH == 0 {
		aD = 0
		goto r
	}
	cI = Fn30161(m, a+-160, a)
	c = m.M
	aD = cI
	goto r
aq:
	a = Q
	aa = 0
	ai = ai + 1
	goto x
ah:
	bs = a
ar:
	aE = bs + 160
	cM = Fn30151(m, l2, t, aE)
	c = m.M
	if cM == 0 {
		bs = aE
		goto ar
	}
	am = aE
	goto s
am:
	aI = Q + -160
	if a == aI {
		goto as
	}
	base.MemoryCopy(m, a, aI, i(160))
as:
	base.MemoryCopy(m, aI, t, i(160))
	m.G0 = t + 320
	goto aq
at:
	ar = 0 - ai
	h = *I(p.Add(c, u(y)))
	cW = i(*B(p.Add(c, v(u(y))+4)))
	if cW != 1 {
		goto t
	}
	cX = m.G0
	bF = 160
	R = cX - bF
	m.G0 = R
	Y = 1
	cY = base.I32_div_s(h-a, bF)
	switch cY {
	case 0, 1:
		A = Y
		goto b
	case 2:
		goto au
	case 3:
		goto av
	case 4:
		goto aw
	case 5:
		goto ax
	default:
	}
	bG = a + 320
	c0 = Fn30152(m, a, a+160, bG, l2)
	c = m.M
	bH = 0
	aP = bG
	aQ = a + 480
	aS = bH
	aU = bH
	bI = aP
	S = aQ
	aR = aS
	aT = aU
ay:
	if S == h {
		A = 1
		goto b
	}
	c1 = Fn30151(m, l2, S, bI)
	c = m.M
	if c1 == 0 {
		bM = aT
		goto u
	}
	base.MemoryCopy(m, R, S, i(160))
	as = aR
az:
	aV = a + as
	base.MemoryCopy(m, aV+480, aV+320, i(160))
	if as != -320 {
		goto aA
	}
	bK = a
aB:
	base.MemoryCopy(m, bK, R, i(160))
	bL = aT + 1
	if bL != 8 {
		bM = bL
		goto u
	}
	A = base.B2i32(S+160 == h)
b:
	m.G0 = R + 160
	aW = 160
	w = h + aW
	c4 = m.G0
	T = c4 - aW
	m.G0 = T
	Z = 1
	c5 = base.I32_div_s(e-w, aW)
	switch c5 {
	case 0, 1:
		J = Z
		goto c
	case 2:
		goto aC
	case 3:
		goto aD
	case 4:
		goto aE
	case 5:
		goto aF
	default:
	}
	bO = h + 480
	c7 = Fn30152(m, w, h+320, bO, l2)
	c = m.M
	bP = 0
	aY = bO
	aZ = h + 640
	a1 = bP
	a3 = bP
	bQ = aY
	U = aZ
	a0 = a1
	a2 = a3
aG:
	if U == e {
		J = 1
		goto c
	}
	c8 = Fn30151(m, l2, U, bQ)
	c = m.M
	if c8 == 0 {
		bU = a2
		goto v
	}
	base.MemoryCopy(m, T, U, i(160))
	at = a0
aH:
	a4 = w + at
	base.MemoryCopy(m, a4+480, a4+320, i(160))
	if at != -320 {
		goto aI
	}
	bS = w
aJ:
	base.MemoryCopy(m, bS, T, i(160))
	bT = a2 + 1
	if bT != 8 {
		bU = bT
		goto v
	}
	J = base.B2i32(U+160 == e)
c:
	m.G0 = T + 160
	if J == 0 {
		goto aK
	}
	if A == 0 {
		af = a
		e = h
		ag = ar
		ah = aa
		goto k
	}
	goto a
M:
	ao = e
aL:
	if u(ao) <= u(an) {
		ap = ao
		goto n
	}
	aL = ao + -160
	cT = Fn30151(m, l2, aL, x)
	c = m.M
	if cT == 0 {
		ao = aL
		goto aL
	}
	ap = aL
	goto n
P:
	aq = X + -160
	if a == aq {
		goto aM
	}
	base.MemoryCopy(m, a, aq, i(160))
aM:
	base.MemoryCopy(m, aq, x, i(160))
	*B(p.Add(c, base.MemoryEA(m, v(u(y)), 4, 1))) = b(base.B2i32(u(ap) <= u(an)))
	*I(p.Add(c, u(y))) = aq
	m.G0 = x + 320
	goto at
t:
	Fn30150(m, a, h, l2, ar, bp)
	c = m.M
	af = h + 160
	ag = ar
	ah = 0
	goto k
av:
	c3 = Fn30152(m, a, a+160, h+-160, l2)
	c = m.M
	A = Y
	goto b
ax:
	Fn30154(m, a, a+160, a+320, a+480, h+-160, l2)
	c = m.M
	A = Y
	goto b
aw:
	Fn30153(m, a, a+160, a+320, h+-160, l2)
	c = m.M
	A = Y
	goto b
au:
	aO = h + -160
	cZ = Fn30151(m, l2, aO, a)
	c = m.M
	if cZ == 0 {
		A = Y
		goto b
	}
	base.MemoryCopy(m, R, a, i(160))
	base.MemoryCopy(m, a, aO, i(160))
	base.MemoryCopy(m, aO, R, i(160))
	A = Y
	goto b
u:
	bN = 160
	aP = S
	aQ = S + bN
	aS = aR + bN
	aU = bM
	bI = aP
	S = aQ
	aR = aS
	aT = aU
	goto ay
aN:
	bK = a + bJ + 480
	goto aB
aA:
	bJ = as + -160
	c2 = Fn30151(m, l2, R, aV+160)
	c = m.M
	if c2 != 0 {
		as = bJ
		goto az
	}
	goto aN
aK:
	if A == 0 {
		goto t
	}
	af = w
	ag = ar
	ah = aa
	goto k
aD:
	da = Fn30152(m, w, h+320, e+-160, l2)
	c = m.M
	J = Z
	goto c
aF:
	Fn30154(m, w, h+320, h+480, h+640, e+-160, l2)
	c = m.M
	J = Z
	goto c
aE:
	Fn30153(m, w, h+320, h+480, e+-160, l2)
	c = m.M
	J = Z
	goto c
aC:
	aX = e + -160
	c6 = Fn30151(m, l2, aX, w)
	c = m.M
	if c6 == 0 {
		J = Z
		goto c
	}
	base.MemoryCopy(m, T, w, i(160))
	base.MemoryCopy(m, w, aX, i(160))
	base.MemoryCopy(m, aX, T, i(160))
	J = Z
	goto c
v:
	bV = 160
	aY = U
	aZ = U + bV
	a1 = a0 + bV
	a3 = bU
	bQ = aY
	U = aZ
	a0 = a1
	a2 = a3
	goto aG
w:
	bS = w + bR + 480
	goto aJ
aI:
	bR = at + -160
	c9 = Fn30151(m, l2, T, a4+160)
	c = m.M
	if c9 != 0 {
		at = bR
		goto aH
	}
	goto w
	goto w
}
func Fn30228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ah, c, ai, e, z, A, aj, ak, C, al, E, l, o, f, r, q i
	var am, an, ao, ap, aq, F, ar, as, s, at, G, au, K, av, aw, L i
	var t, N, ax, g, ay, az, O, P, Q, aA, w, R, aB, k, aC, aD i
	var aE, aF, S, n, T, aG, aH, aI, aJ, aK, aL, aM, aN, x, aO, aP i
	var U, V, aQ, W, X, aR, aS, Y, aT, Z, aU, aa, ab, aV, y i
	var ac, ad, ae, af, aW, aX, aY, aZ j
	var a0, a1, a2, a3, a4, a5, ag, a6, a7 d
	_, _ = ar, aO
	ah = m.G0
	c = ah - 224
	m.G0 = c
	ai = base.I32_div_s(l2-l1, i(-24))
	if l2 == l1 {
		goto b
	}
	e = c + 136
	ac = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 8))) = ac
	ad = -1
	*J(p.Add(a, v(u(e))+56)) = ad
	z = -1
	*I(p.Add(a, v(u(e))+16)) = z
	*J(p.Add(a, v(u(e))+8)) = ad
	A = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 2))) = h(A)
	*I(p.Add(a, v(u(e))+76)) = z
	*B(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 1))) = b(A)
	Fn29300(m, c+160)
	a = m.M
	*J(p.Add(a, u(e))) = ac
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	a0 = *D(p.Add(a, base.MemoryEA(m, v(u(l1+-8)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 8))) = a0
	a1 = *D(p.Add(a, base.MemoryEA(m, v(u(l1+-16)), 0, 8)))
	*D(p.Add(a, v(u(c))+120)) = a1
	C = c + 160
	al = base.I32_div_s(ak-aj, i(88))
	E = 1
	l = l1 + -40
	o = E
	f = al
	r = 0
	q = E
f:
	if l+16 != l2 {
		goto g
	}
	am = *I(p.Add(a, v(u(e))+64))
	if am == 0 {
		s = f
		goto h
	}
	an = i(*B(p.Add(a, v(u(e))+72)))
	if an != 0 {
		F = f
		goto i
	}
	ao = *I(p.Add(a, v(u(l0))+4))
	ap = *I(p.Add(a, u(l0)))
	aq = base.I32_div_s(ao-ap, i(88))
	F = aq
i:
	ar = Fn29855(m, l0, e)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	s = F
h:
	at = *I(p.Add(a, v(u(l0))+4))
	G = *I(p.Add(a, u(l0)))
	au = base.I32_div_s(at-G, i(88))
	if u(au) <= u(s) {
		goto b
	}
	K = G + s*88
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 72, 1))))
	if av != 0 {
		goto b
	}
	aw = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 81, 1))) = b(aw)
b:
	m.G0 = c + 224
	return
g:
	a2 = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*D(p.Add(a, v(u(c))+104)) = a2
	L = 8
	a3 = *D(p.Add(a, base.MemoryEA(m, v(u(l+L)), 0, 8)))
	*D(p.Add(a, v(u(c))+112)) = a3
	*I(p.Add(a, v(u(c))+100)) = c + 104
	*I(p.Add(a, v(u(c))+96)) = c + 120
	*J(p.Add(a, v(u(c))+88)) = 0
	t = c + 96
	N = c + 88
	ax = m.G0
	g = ax - 16
	m.G0 = g
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	a4 = *D(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = a4
	az = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	a5 = *D(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 8)))
	*D(p.Add(a, u(g))) = a5
	ag = Fn29860(m, g+L, g)
	a = m.M
	if base.F64_lt(ag, d(0)) != 0 {
		goto j
	}
	O = 0
k:
	if base.F64_gt(ag, d(0)) != 0 {
		goto l
	}
	P = O
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = P
	Fn29861(m, t, N)
	a = m.M
	m.G0 = g + 16
	Q = 0
	aA = *I(p.Add(a, v(u(c))+88))
	if aA != 0 {
		n = Q
		goto c
	}
	w = c + 96
	R = 0
	aB = m.G0
	k = aB - 16
	m.G0 = k
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	a6 = *D(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = a6
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	a7 = *D(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 8)))
	*D(p.Add(a, u(k))) = a7
	aE = Fn29370(m, k+8, k)
	a = m.M
	if aE == R {
		S = R
		goto n
	}
	aF = Fn29862(m, w)
	a = m.M
	S = aF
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
		W = f
		goto o
	}
	aG = *I(p.Add(a, v(u(c))+88))
	aH = *I(p.Add(a, u(e)))
	if aG != aH {
		goto d
	}
	if u(l6) < u(T) {
		goto d
	}
	aI = *I(p.Add(a, v(u(c))+92))
	aJ = *I(p.Add(a, v(u(e))+4))
	if aI == aJ {
		Z = f
		goto e
	}
d:
	aK = i(*B(p.Add(a, v(u(e))+72)))
	if aK != 0 {
		x = f
		goto p
	}
	aL = *I(p.Add(a, v(u(l0))+4))
	aM = *I(p.Add(a, u(l0)))
	aN = base.I32_div_s(aL-aM, i(88))
	x = aN
p:
	aO = Fn29855(m, l0, e)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	ae = 0
	*J(p.Add(a, v(u(c))+64)) = ae
	af = -1
	*J(p.Add(a, v(u(c))+56)) = af
	U = -1
	*I(p.Add(a, v(u(c))+16)) = U
	*J(p.Add(a, v(u(c))+8)) = af
	V = 0
	*H(p.Add(a, v(u(c))+80)) = h(V)
	*I(p.Add(a, v(u(c))+76)) = U
	*B(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 1))) = b(V)
	Fn29300(m, c+24)
	a = m.M
	*J(p.Add(a, u(c))) = ae
	base.MemoryCopy(m, e, c, i(82))
	aQ = *I(p.Add(a, v(u(e))+64))
	if aQ != 0 {
		Z = x
		goto e
	}
	W = x
o:
	X = -1
	*I(p.Add(a, v(u(e))+56)) = o + X
	*I(p.Add(a, v(u(e))+76)) = r
	*B(p.Add(a, v(u(e))+72)) = b(n)
	*I(p.Add(a, v(u(e))+68)) = ai
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = aW
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l5+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 4))) = aR
	if (n|(q^X))&1 != 0 {
		Y = q
		goto q
	}
	aS = 1
	*B(p.Add(a, v(u(e))+80)) = b(aS)
	Y = 0
q:
	aX = *J(p.Add(a, v(u(c))+88))
	*J(p.Add(a, u(e))) = aX
	Fn29858(m, C, c+120, c+104, l4)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aa = W
	ab = Y
r:
	*I(p.Add(a, v(u(e))+60)) = o
	aV = *I(p.Add(a, v(u(e))+64))
	y = 1
	*I(p.Add(a, v(u(e))+64)) = aV + y
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8))) = aY
	aZ = *J(p.Add(a, v(u(c))+104))
	*J(p.Add(a, v(u(c))+120)) = aZ
	l = l + -24
	o = o + y
	f = aa
	r = r + (n ^ y)
	q = ab
	goto f
a:
	return
j:
	O = -1
	goto k
l:
	P = 1
	goto m
e:
	Fn29859(m, C, c+120, c+104, l4)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aa = Z
	ab = q
	goto r
}
func Fn30304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.M
	var bX, y, af, e, ag, ah, C, D, j, a, aa, ai, au, a5, av, a6 i
	var a7, bY, bZ, b0, aw, a8, k, E, b1, l, b2, a9, b3, b4, ba, K i
	var L, ax, b5, F, b6, b7, b8, b9, bb, N, O, P, ay, ca, z, cb i
	var cc, cd, ce, cf, ab, az, aA, aj, cg, ak, bc, bd, be, bf, ch, bg i
	var ci, ac, aB, aC, al, cj, V, bh, ck, cl, d, cm, n, cn, bi, co i
	var cp, bj, G, f, cq, o, cr, bk, cs, ct, H, bl, g, cu, q, cv i
	var bm, cw, cx, cy, r, cz, bn, cA, cB, cC, s, cD, bo, cE, cF, bp i
	var bq, br, cG, cH, cI, aD, cJ, t, cK, W, cL, bs, aE, cM, am, bt i
	var aF, cN, bu, ad, Q, bv, bw, bx, aG, cO, by, aH, cP, aI, cQ, x i
	var bz, aJ, an, cR, bA, aK, cS, ao, aL, cT, ap, X, ae, bB, bC, bD i
	var aM, cU, bE, aN, cV, aq, ar, h, cW, cX, bF, R, Y, cY, aO, cZ i
	var bG, c0, bH, bI, aP, S, aQ, aR, aS, aT, aU, c1, as, aV, bJ, c2 i
	var bK, bL, bM, bN, c3, A, aW, w, c4, T, Z, c5, aX, c6, bO, c7 i
	var bP, bQ, aY, U, aZ, a0, a1, a2, a3, c8, at, a4, bR, c9, bS, bT i
	var bU, bV, da, J, bW i
	_, _, _, _, _, _ = b6, cl, c0, c3, c7, da
	bX = m.G0
	y = bX - 144
	m.G0 = y
	af = l0
	e = l1
	ag = l3
	ah = l4
k:
	C = e + -432
	D = e + -288
	j = e + -144
	a = af
	aa = ah
	ai = 1 - ag
x:
	au = e - a
	a5 = base.I32_div_s(au, i(144))
	switch a5 {
	case 0, 1:
		goto a
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto A
	case 5:
		goto B
	default:
	}
	if 3455 < au {
		goto C
	}
	if aa&1 == 0 {
		goto D
	}
	cf = m.G0
	ab = cf - 144
	m.G0 = ab
	if a == e {
		goto m
	}
	az = 0
	aA = a
E:
	aj = aA + 144
	if aj == e {
		goto m
	}
	cg = Fn30305(m, l2, aj, aA)
	c = m.M
	if cg == 0 {
		goto F
	}
	base.MemoryCopy(m, ab, aj, i(144))
	ak = az
G:
	bc = a + ak
	bd = 144
	base.MemoryCopy(m, bc+bd, bc, bd)
	if ak != 0 {
		goto H
	}
	bg = a
I:
	base.MemoryCopy(m, bg, ab, i(144))
F:
	az = az + 144
	aA = aj
	goto E
J:
	m.G0 = y + 144
	return
a:
	goto J
K:
	cQ = m.G0
	x = cQ - 288
	m.G0 = x
	base.MemoryCopy(m, x, a, i(144))
	bz = 0
L:
	aJ = bz + 144
	an = aJ + a
	cR = Fn30305(m, l2, an, x)
	c = m.M
	if cR != 0 {
		bz = aJ
		goto L
	}
	if aJ == 144 {
		goto M
	}
	bA = e
N:
	aK = bA + -144
	cS = Fn30305(m, l2, aK, x)
	c = m.M
	if cS == 0 {
		bA = aK
		goto N
	}
	ap = aK
n:
	X = an
	ae = ap
O:
	if u(ae) <= u(X) {
		goto P
	}
	bB = 144
	base.MemoryCopy(m, x+bB, X, bB)
	base.MemoryCopy(m, X, ae, i(144))
	bC = 144
	base.MemoryCopy(m, ae, x+bC, bC)
	bD = X
Q:
	aM = bD + 144
	cU = Fn30305(m, l2, aM, x)
	c = m.M
	if cU != 0 {
		bD = aM
		goto Q
	}
	bE = ae
R:
	aN = bE + -144
	cV = Fn30305(m, l2, aN, x)
	c = m.M
	if cV == 0 {
		bE = aN
		goto R
	}
	X = aM
	ae = aN
	goto O
B:
	bb = 144
	N = a + bb
	O = a + 288
	P = a + 432
	ay = e + -144
	ca = m.G0
	z = ca - bb
	m.G0 = z
	Fn30307(m, a, N, O, P, l2)
	c = m.M
	cb = Fn30305(m, l2, ay, P)
	c = m.M
	if cb == 0 {
		goto j
	}
	base.MemoryCopy(m, z, P, i(144))
	base.MemoryCopy(m, P, ay, i(144))
	base.MemoryCopy(m, ay, z, i(144))
	cc = Fn30305(m, l2, P, O)
	c = m.M
	if cc == 0 {
		goto j
	}
	base.MemoryCopy(m, z, O, i(144))
	base.MemoryCopy(m, O, P, i(144))
	base.MemoryCopy(m, P, z, i(144))
	cd = Fn30305(m, l2, O, N)
	c = m.M
	if cd == 0 {
		goto j
	}
	base.MemoryCopy(m, z, N, i(144))
	base.MemoryCopy(m, N, O, i(144))
	base.MemoryCopy(m, O, z, i(144))
	ce = Fn30305(m, l2, N, a)
	c = m.M
	if ce == 0 {
		goto j
	}
	base.MemoryCopy(m, z, a, i(144))
	base.MemoryCopy(m, a, N, i(144))
	base.MemoryCopy(m, N, z, i(144))
j:
	m.G0 = z + 144
	goto a
A:
	ba = 144
	K = a + ba
	L = a + 288
	ax = e + -144
	b5 = m.G0
	F = b5 - ba
	m.G0 = F
	b6 = Fn30306(m, a, K, L, l2)
	c = m.M
	b7 = Fn30305(m, l2, ax, L)
	c = m.M
	if b7 == 0 {
		goto l
	}
	base.MemoryCopy(m, F, L, i(144))
	base.MemoryCopy(m, L, ax, i(144))
	base.MemoryCopy(m, ax, F, i(144))
	b8 = Fn30305(m, l2, L, K)
	c = m.M
	if b8 == 0 {
		goto l
	}
	base.MemoryCopy(m, F, K, i(144))
	base.MemoryCopy(m, K, L, i(144))
	base.MemoryCopy(m, L, F, i(144))
	b9 = Fn30305(m, l2, K, a)
	c = m.M
	if b9 == 0 {
		goto l
	}
	base.MemoryCopy(m, F, a, i(144))
	base.MemoryCopy(m, a, K, i(144))
	base.MemoryCopy(m, K, F, i(144))
l:
	m.G0 = F + 144
	goto a
z:
	a8 = 144
	k = a + a8
	E = e + -144
	b1 = m.G0
	l = b1 - a8
	m.G0 = l
	b2 = Fn30305(m, l2, k, a)
	c = m.M
	a9 = Fn30305(m, l2, E, k)
	c = m.M
	if b2 != 0 {
		goto S
	}
	if a9 == 0 {
		goto d
	}
	base.MemoryCopy(m, l, k, i(144))
	base.MemoryCopy(m, k, E, i(144))
	base.MemoryCopy(m, E, l, i(144))
	b3 = Fn30305(m, l2, k, a)
	c = m.M
	if b3 == 0 {
		goto d
	}
	base.MemoryCopy(m, l, a, i(144))
	base.MemoryCopy(m, a, k, i(144))
	base.MemoryCopy(m, k, l, i(144))
d:
	m.G0 = l + 144
	goto a
y:
	av = e + -144
	a6 = e + -108
	a7 = a + 36
	bY = Fn29683(m, a6, a7)
	c = m.M
	if bY == 0 {
		goto T
	}
	aw = 1
o:
	if aw == 0 {
		goto a
	}
	base.MemoryCopy(m, y, a, i(144))
	base.MemoryCopy(m, a, av, i(144))
	base.MemoryCopy(m, av, y, i(144))
	goto a
T:
	bZ = Fn29684(m, a6, a7)
	c = m.M
	if bZ == 0 {
		aw = 0
		goto o
	}
	b0 = Fn30315(m, av, a)
	c = m.M
	aw = b0
	goto o
S:
	if a9 != 0 {
		base.MemoryCopy(m, l, a, i(144))
		base.MemoryCopy(m, a, E, i(144))
		base.MemoryCopy(m, E, l, i(144))
		goto d
	}
	base.MemoryCopy(m, l, a, i(144))
	base.MemoryCopy(m, a, k, i(144))
	base.MemoryCopy(m, k, l, i(144))
	b4 = Fn30305(m, l2, E, k)
	c = m.M
	if b4 == 0 {
		goto d
	}
	base.MemoryCopy(m, l, k, i(144))
	base.MemoryCopy(m, k, E, i(144))
	base.MemoryCopy(m, E, l, i(144))
	goto d
C:
	if ai != 1 {
		goto U
	}
	if a == e {
		goto V
	}
	cl = Fn30316(m, a, e, e, l2)
	c = m.M
V:
	goto a
D:
	ci = m.G0
	ac = ci - 144
	m.G0 = ac
	if a == e {
		goto p
	}
	aB = a
	aC = a + -144
W:
	al = aB + 144
	if al == e {
		goto p
	}
	cj = Fn30305(m, l2, al, aB)
	c = m.M
	if cj == 0 {
		goto X
	}
	base.MemoryCopy(m, ac, al, i(144))
	V = aC
Y:
	bh = 144
	base.MemoryCopy(m, V+288, V+bh, bh)
	ck = Fn30305(m, l2, ac, V)
	c = m.M
	if ck != 0 {
		V = V + -144
		goto Y
	}
	bW = 144
	base.MemoryCopy(m, V+bW, ac, bW)
X:
	aB = al
	aC = aC + 144
	goto W
m:
	m.G0 = ab + 144
	goto a
Z:
	bg = bf + 144
	goto I
H:
	be = ak + -144
	bf = be + a
	ch = Fn30305(m, l2, ab, bf)
	c = m.M
	if ch != 0 {
		ak = be
		goto G
	}
	goto Z
p:
	m.G0 = ac + 144
	goto a
U:
	d = a + i(u(a5)>>1)*144
	if u(au) < 18433 {
		goto aa
	}
	cm = m.G0
	n = cm - 144
	m.G0 = n
	cn = Fn30305(m, l2, d, a)
	c = m.M
	bi = Fn30305(m, l2, j, d)
	c = m.M
	if cn != 0 {
		goto ab
	}
	if bi == 0 {
		goto e
	}
	base.MemoryCopy(m, n, d, i(144))
	base.MemoryCopy(m, d, j, i(144))
	base.MemoryCopy(m, j, n, i(144))
	co = Fn30305(m, l2, d, a)
	c = m.M
	if co == 0 {
		goto e
	}
	base.MemoryCopy(m, n, a, i(144))
	base.MemoryCopy(m, a, d, i(144))
	base.MemoryCopy(m, d, n, i(144))
e:
	m.G0 = n + 144
	bj = 144
	G = a + bj
	f = d + -144
	cq = m.G0
	o = cq - bj
	m.G0 = o
	cr = Fn30305(m, l2, f, G)
	c = m.M
	bk = Fn30305(m, l2, D, f)
	c = m.M
	if cr != 0 {
		goto ac
	}
	if bk == 0 {
		goto f
	}
	base.MemoryCopy(m, o, f, i(144))
	base.MemoryCopy(m, f, D, i(144))
	base.MemoryCopy(m, D, o, i(144))
	cs = Fn30305(m, l2, f, G)
	c = m.M
	if cs == 0 {
		goto f
	}
	base.MemoryCopy(m, o, G, i(144))
	base.MemoryCopy(m, G, f, i(144))
	base.MemoryCopy(m, f, o, i(144))
f:
	m.G0 = o + 144
	H = a + 288
	bl = 144
	g = d + bl
	cu = m.G0
	q = cu - bl
	m.G0 = q
	cv = Fn30305(m, l2, g, H)
	c = m.M
	bm = Fn30305(m, l2, C, g)
	c = m.M
	if cv != 0 {
		goto ad
	}
	if bm == 0 {
		goto g
	}
	base.MemoryCopy(m, q, g, i(144))
	base.MemoryCopy(m, g, C, i(144))
	base.MemoryCopy(m, C, q, i(144))
	cw = Fn30305(m, l2, g, H)
	c = m.M
	if cw == 0 {
		goto g
	}
	base.MemoryCopy(m, q, H, i(144))
	base.MemoryCopy(m, H, g, i(144))
	base.MemoryCopy(m, g, q, i(144))
g:
	m.G0 = q + 144
	cy = m.G0
	r = cy - 144
	m.G0 = r
	cz = Fn30305(m, l2, d, f)
	c = m.M
	bn = Fn30305(m, l2, g, d)
	c = m.M
	if cz != 0 {
		goto ae
	}
	if bn == 0 {
		goto h
	}
	base.MemoryCopy(m, r, d, i(144))
	base.MemoryCopy(m, d, g, i(144))
	base.MemoryCopy(m, g, r, i(144))
	cA = Fn30305(m, l2, d, f)
	c = m.M
	if cA == 0 {
		goto h
	}
	base.MemoryCopy(m, r, f, i(144))
	base.MemoryCopy(m, f, d, i(144))
	base.MemoryCopy(m, d, r, i(144))
h:
	m.G0 = r + 144
	base.MemoryCopy(m, y, a, i(144))
	base.MemoryCopy(m, a, d, i(144))
	base.MemoryCopy(m, d, y, i(144))
af:
	bp = aa & 1
	if bp != 0 {
		goto q
	}
	bq = a + -108
	br = a + 36
	cG = Fn29683(m, bq, br)
	c = m.M
	if cG == 0 {
		goto ag
	}
	aD = 1
r:
	if aD != 0 {
		goto q
	}
	cJ = m.G0
	t = cJ - 288
	m.G0 = t
	base.MemoryCopy(m, t, a, i(144))
	cK = Fn30305(m, l2, t, e+-144)
	c = m.M
	if cK != 0 {
		goto ah
	}
	W = a + 144
ai:
	if u(e) <= u(W) {
		am = W
		goto s
	}
	cL = Fn30305(m, l2, t, W)
	c = m.M
	if cL == 0 {
		W = W + 144
		goto ai
	}
	am = W
s:
	if u(e) <= u(am) {
		bu = e
		goto aj
	}
	bt = e
ak:
	aF = bt + -144
	cN = Fn30305(m, l2, t, aF)
	c = m.M
	if cN != 0 {
		bt = aF
		goto ak
	}
	bu = aF
aj:
	ad = bu
	Q = am
al:
	if u(ad) <= u(Q) {
		goto am
	}
	bv = 144
	base.MemoryCopy(m, t+bv, Q, bv)
	base.MemoryCopy(m, Q, ad, i(144))
	bw = 144
	base.MemoryCopy(m, ad, t+bw, bw)
	bx = Q
an:
	aG = bx + 144
	cO = Fn30305(m, l2, t, aG)
	c = m.M
	if cO == 0 {
		bx = aG
		goto an
	}
	by = ad
ao:
	aH = by + -144
	cP = Fn30305(m, l2, t, aH)
	c = m.M
	if cP != 0 {
		by = aH
		goto ao
	}
	ad = aH
	Q = aG
	goto al
aa:
	cC = m.G0
	s = cC - 144
	m.G0 = s
	cD = Fn30305(m, l2, a, d)
	c = m.M
	bo = Fn30305(m, l2, j, a)
	c = m.M
	if cD != 0 {
		goto ap
	}
	if bo == 0 {
		goto i
	}
	base.MemoryCopy(m, s, a, i(144))
	base.MemoryCopy(m, a, j, i(144))
	base.MemoryCopy(m, j, s, i(144))
	cE = Fn30305(m, l2, a, d)
	c = m.M
	if cE == 0 {
		goto i
	}
	base.MemoryCopy(m, s, d, i(144))
	base.MemoryCopy(m, d, a, i(144))
	base.MemoryCopy(m, a, s, i(144))
i:
	m.G0 = s + 144
	goto af
ab:
	if bi != 0 {
		base.MemoryCopy(m, n, a, i(144))
		base.MemoryCopy(m, a, j, i(144))
		base.MemoryCopy(m, j, n, i(144))
		goto e
	}
	base.MemoryCopy(m, n, a, i(144))
	base.MemoryCopy(m, a, d, i(144))
	base.MemoryCopy(m, d, n, i(144))
	cp = Fn30305(m, l2, j, d)
	c = m.M
	if cp == 0 {
		goto e
	}
	base.MemoryCopy(m, n, d, i(144))
	base.MemoryCopy(m, d, j, i(144))
	base.MemoryCopy(m, j, n, i(144))
	goto e
ac:
	if bk != 0 {
		base.MemoryCopy(m, o, G, i(144))
		base.MemoryCopy(m, G, D, i(144))
		base.MemoryCopy(m, D, o, i(144))
		goto f
	}
	base.MemoryCopy(m, o, G, i(144))
	base.MemoryCopy(m, G, f, i(144))
	base.MemoryCopy(m, f, o, i(144))
	ct = Fn30305(m, l2, D, f)
	c = m.M
	if ct == 0 {
		goto f
	}
	base.MemoryCopy(m, o, f, i(144))
	base.MemoryCopy(m, f, D, i(144))
	base.MemoryCopy(m, D, o, i(144))
	goto f
ad:
	if bm != 0 {
		base.MemoryCopy(m, q, H, i(144))
		base.MemoryCopy(m, H, C, i(144))
		base.MemoryCopy(m, C, q, i(144))
		goto g
	}
	base.MemoryCopy(m, q, H, i(144))
	base.MemoryCopy(m, H, g, i(144))
	base.MemoryCopy(m, g, q, i(144))
	cx = Fn30305(m, l2, C, g)
	c = m.M
	if cx == 0 {
		goto g
	}
	base.MemoryCopy(m, q, g, i(144))
	base.MemoryCopy(m, g, C, i(144))
	base.MemoryCopy(m, C, q, i(144))
	goto g
ae:
	if bn != 0 {
		base.MemoryCopy(m, r, f, i(144))
		base.MemoryCopy(m, f, g, i(144))
		base.MemoryCopy(m, g, r, i(144))
		goto h
	}
	base.MemoryCopy(m, r, f, i(144))
	base.MemoryCopy(m, f, d, i(144))
	base.MemoryCopy(m, d, r, i(144))
	cB = Fn30305(m, l2, g, d)
	c = m.M
	if cB == 0 {
		goto h
	}
	base.MemoryCopy(m, r, d, i(144))
	base.MemoryCopy(m, d, g, i(144))
	base.MemoryCopy(m, g, r, i(144))
	goto h
ap:
	if bo != 0 {
		base.MemoryCopy(m, s, d, i(144))
		base.MemoryCopy(m, d, j, i(144))
		base.MemoryCopy(m, j, s, i(144))
		goto i
	}
	base.MemoryCopy(m, s, d, i(144))
	base.MemoryCopy(m, d, a, i(144))
	base.MemoryCopy(m, a, s, i(144))
	cF = Fn30305(m, l2, j, a)
	c = m.M
	if cF == 0 {
		goto i
	}
	base.MemoryCopy(m, s, a, i(144))
	base.MemoryCopy(m, a, j, i(144))
	base.MemoryCopy(m, j, s, i(144))
	goto i
q:
	goto K
ag:
	cH = Fn29684(m, bq, br)
	c = m.M
	if cH == 0 {
		aD = 0
		goto r
	}
	cI = Fn30315(m, a+-144, a)
	c = m.M
	aD = cI
	goto r
aq:
	a = Q
	aa = 0
	ai = ai + 1
	goto x
ah:
	bs = a
ar:
	aE = bs + 144
	cM = Fn30305(m, l2, t, aE)
	c = m.M
	if cM == 0 {
		bs = aE
		goto ar
	}
	am = aE
	goto s
am:
	aI = Q + -144
	if a == aI {
		goto as
	}
	base.MemoryCopy(m, a, aI, i(144))
as:
	base.MemoryCopy(m, aI, t, i(144))
	m.G0 = t + 288
	goto aq
at:
	ar = 0 - ai
	h = *I(p.Add(c, u(y)))
	cW = i(*B(p.Add(c, v(u(y))+4)))
	if cW != 1 {
		goto t
	}
	cX = m.G0
	bF = 144
	R = cX - bF
	m.G0 = R
	Y = 1
	cY = base.I32_div_s(h-a, bF)
	switch cY {
	case 0, 1:
		A = Y
		goto b
	case 2:
		goto au
	case 3:
		goto av
	case 4:
		goto aw
	case 5:
		goto ax
	default:
	}
	bG = a + 288
	c0 = Fn30306(m, a, a+144, bG, l2)
	c = m.M
	bH = 0
	aP = bG
	aQ = a + 432
	aS = bH
	aU = bH
	bI = aP
	S = aQ
	aR = aS
	aT = aU
ay:
	if S == h {
		A = 1
		goto b
	}
	c1 = Fn30305(m, l2, S, bI)
	c = m.M
	if c1 == 0 {
		bM = aT
		goto u
	}
	base.MemoryCopy(m, R, S, i(144))
	as = aR
az:
	aV = a + as
	base.MemoryCopy(m, aV+432, aV+288, i(144))
	if as != -288 {
		goto aA
	}
	bK = a
aB:
	base.MemoryCopy(m, bK, R, i(144))
	bL = aT + 1
	if bL != 8 {
		bM = bL
		goto u
	}
	A = base.B2i32(S+144 == h)
b:
	m.G0 = R + 144
	aW = 144
	w = h + aW
	c4 = m.G0
	T = c4 - aW
	m.G0 = T
	Z = 1
	c5 = base.I32_div_s(e-w, aW)
	switch c5 {
	case 0, 1:
		J = Z
		goto c
	case 2:
		goto aC
	case 3:
		goto aD
	case 4:
		goto aE
	case 5:
		goto aF
	default:
	}
	bO = h + 432
	c7 = Fn30306(m, w, h+288, bO, l2)
	c = m.M
	bP = 0
	aY = bO
	aZ = h + 576
	a1 = bP
	a3 = bP
	bQ = aY
	U = aZ
	a0 = a1
	a2 = a3
aG:
	if U == e {
		J = 1
		goto c
	}
	c8 = Fn30305(m, l2, U, bQ)
	c = m.M
	if c8 == 0 {
		bU = a2
		goto v
	}
	base.MemoryCopy(m, T, U, i(144))
	at = a0
aH:
	a4 = w + at
	base.MemoryCopy(m, a4+432, a4+288, i(144))
	if at != -288 {
		goto aI
	}
	bS = w
aJ:
	base.MemoryCopy(m, bS, T, i(144))
	bT = a2 + 1
	if bT != 8 {
		bU = bT
		goto v
	}
	J = base.B2i32(U+144 == e)
c:
	m.G0 = T + 144
	if J == 0 {
		goto aK
	}
	if A == 0 {
		af = a
		e = h
		ag = ar
		ah = aa
		goto k
	}
	goto a
M:
	ao = e
aL:
	if u(ao) <= u(an) {
		ap = ao
		goto n
	}
	aL = ao + -144
	cT = Fn30305(m, l2, aL, x)
	c = m.M
	if cT == 0 {
		ao = aL
		goto aL
	}
	ap = aL
	goto n
P:
	aq = X + -144
	if a == aq {
		goto aM
	}
	base.MemoryCopy(m, a, aq, i(144))
aM:
	base.MemoryCopy(m, aq, x, i(144))
	*B(p.Add(c, base.MemoryEA(m, v(u(y)), 4, 1))) = b(base.B2i32(u(ap) <= u(an)))
	*I(p.Add(c, u(y))) = aq
	m.G0 = x + 288
	goto at
t:
	Fn30304(m, a, h, l2, ar, bp)
	c = m.M
	af = h + 144
	ag = ar
	ah = 0
	goto k
av:
	c3 = Fn30306(m, a, a+144, h+-144, l2)
	c = m.M
	A = Y
	goto b
ax:
	Fn30308(m, a, a+144, a+288, a+432, h+-144, l2)
	c = m.M
	A = Y
	goto b
aw:
	Fn30307(m, a, a+144, a+288, h+-144, l2)
	c = m.M
	A = Y
	goto b
au:
	aO = h + -144
	cZ = Fn30305(m, l2, aO, a)
	c = m.M
	if cZ == 0 {
		A = Y
		goto b
	}
	base.MemoryCopy(m, R, a, i(144))
	base.MemoryCopy(m, a, aO, i(144))
	base.MemoryCopy(m, aO, R, i(144))
	A = Y
	goto b
u:
	bN = 144
	aP = S
	aQ = S + bN
	aS = aR + bN
	aU = bM
	bI = aP
	S = aQ
	aR = aS
	aT = aU
	goto ay
aN:
	bK = a + bJ + 432
	goto aB
aA:
	bJ = as + -144
	c2 = Fn30305(m, l2, R, aV+144)
	c = m.M
	if c2 != 0 {
		as = bJ
		goto az
	}
	goto aN
aK:
	if A == 0 {
		goto t
	}
	af = w
	ag = ar
	ah = aa
	goto k
aD:
	da = Fn30306(m, w, h+288, e+-144, l2)
	c = m.M
	J = Z
	goto c
aF:
	Fn30308(m, w, h+288, h+432, h+576, e+-144, l2)
	c = m.M
	J = Z
	goto c
aE:
	Fn30307(m, w, h+288, h+432, e+-144, l2)
	c = m.M
	J = Z
	goto c
aC:
	aX = e + -144
	c6 = Fn30305(m, l2, aX, w)
	c = m.M
	if c6 == 0 {
		J = Z
		goto c
	}
	base.MemoryCopy(m, T, w, i(144))
	base.MemoryCopy(m, w, aX, i(144))
	base.MemoryCopy(m, aX, T, i(144))
	J = Z
	goto c
v:
	bV = 144
	aY = U
	aZ = U + bV
	a1 = a0 + bV
	a3 = bU
	bQ = aY
	U = aZ
	a0 = a1
	a2 = a3
	goto aG
w:
	bS = w + bR + 432
	goto aJ
aI:
	bR = at + -144
	c9 = Fn30305(m, l2, T, a4+144)
	c = m.M
	if c9 != 0 {
		at = bR
		goto aH
	}
	goto w
	goto w
}
func Fn30337(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.M
	var bX, y, af, e, ag, ah, C, D, j, a, aa, ai, au, a5, av, a6 i
	var a7, bY, bZ, b0, aw, a8, k, E, b1, l, b2, a9, b3, b4, ba, K i
	var L, ax, b5, F, b6, b7, b8, b9, bb, N, O, P, ay, ca, z, cb i
	var cc, cd, ce, cf, ab, az, aA, aj, cg, ak, bc, bd, be, bf, ch, bg i
	var ci, ac, aB, aC, al, cj, V, bh, ck, cl, d, cm, n, cn, bi, co i
	var cp, bj, G, f, cq, o, cr, bk, cs, ct, H, bl, g, cu, q, cv i
	var bm, cw, cx, cy, r, cz, bn, cA, cB, cC, s, cD, bo, cE, cF, bp i
	var bq, br, cG, cH, cI, aD, cJ, t, cK, W, cL, bs, aE, cM, am, bt i
	var aF, cN, bu, ad, Q, bv, bw, bx, aG, cO, by, aH, cP, aI, cQ, x i
	var bz, aJ, an, cR, bA, aK, cS, ao, aL, cT, ap, X, ae, bB, bC, bD i
	var aM, cU, bE, aN, cV, aq, ar, h, cW, cX, bF, R, Y, cY, aO, cZ i
	var bG, c0, bH, bI, aP, S, aQ, aR, aS, aT, aU, c1, as, aV, bJ, c2 i
	var bK, bL, bM, bN, c3, A, aW, w, c4, T, Z, c5, aX, c6, bO, c7 i
	var bP, bQ, aY, U, aZ, a0, a1, a2, a3, c8, at, a4, bR, c9, bS, bT i
	var bU, bV, da, J, bW i
	_, _, _, _, _, _ = b6, cl, c0, c3, c7, da
	bX = m.G0
	y = bX - 144
	m.G0 = y
	af = l0
	e = l1
	ag = l3
	ah = l4
k:
	C = e + -432
	D = e + -288
	j = e + -144
	a = af
	aa = ah
	ai = 1 - ag
x:
	au = e - a
	a5 = base.I32_div_s(au, i(144))
	switch a5 {
	case 0, 1:
		goto a
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto A
	case 5:
		goto B
	default:
	}
	if 3455 < au {
		goto C
	}
	if aa&1 == 0 {
		goto D
	}
	cf = m.G0
	ab = cf - 144
	m.G0 = ab
	if a == e {
		goto m
	}
	az = 0
	aA = a
E:
	aj = aA + 144
	if aj == e {
		goto m
	}
	cg = Fn30338(m, l2, aj, aA)
	c = m.M
	if cg == 0 {
		goto F
	}
	base.MemoryCopy(m, ab, aj, i(144))
	ak = az
G:
	bc = a + ak
	bd = 144
	base.MemoryCopy(m, bc+bd, bc, bd)
	if ak != 0 {
		goto H
	}
	bg = a
I:
	base.MemoryCopy(m, bg, ab, i(144))
F:
	az = az + 144
	aA = aj
	goto E
J:
	m.G0 = y + 144
	return
a:
	goto J
K:
	cQ = m.G0
	x = cQ - 288
	m.G0 = x
	base.MemoryCopy(m, x, a, i(144))
	bz = 0
L:
	aJ = bz + 144
	an = aJ + a
	cR = Fn30338(m, l2, an, x)
	c = m.M
	if cR != 0 {
		bz = aJ
		goto L
	}
	if aJ == 144 {
		goto M
	}
	bA = e
N:
	aK = bA + -144
	cS = Fn30338(m, l2, aK, x)
	c = m.M
	if cS == 0 {
		bA = aK
		goto N
	}
	ap = aK
n:
	X = an
	ae = ap
O:
	if u(ae) <= u(X) {
		goto P
	}
	bB = 144
	base.MemoryCopy(m, x+bB, X, bB)
	base.MemoryCopy(m, X, ae, i(144))
	bC = 144
	base.MemoryCopy(m, ae, x+bC, bC)
	bD = X
Q:
	aM = bD + 144
	cU = Fn30338(m, l2, aM, x)
	c = m.M
	if cU != 0 {
		bD = aM
		goto Q
	}
	bE = ae
R:
	aN = bE + -144
	cV = Fn30338(m, l2, aN, x)
	c = m.M
	if cV == 0 {
		bE = aN
		goto R
	}
	X = aM
	ae = aN
	goto O
B:
	bb = 144
	N = a + bb
	O = a + 288
	P = a + 432
	ay = e + -144
	ca = m.G0
	z = ca - bb
	m.G0 = z
	Fn30340(m, a, N, O, P, l2)
	c = m.M
	cb = Fn30338(m, l2, ay, P)
	c = m.M
	if cb == 0 {
		goto j
	}
	base.MemoryCopy(m, z, P, i(144))
	base.MemoryCopy(m, P, ay, i(144))
	base.MemoryCopy(m, ay, z, i(144))
	cc = Fn30338(m, l2, P, O)
	c = m.M
	if cc == 0 {
		goto j
	}
	base.MemoryCopy(m, z, O, i(144))
	base.MemoryCopy(m, O, P, i(144))
	base.MemoryCopy(m, P, z, i(144))
	cd = Fn30338(m, l2, O, N)
	c = m.M
	if cd == 0 {
		goto j
	}
	base.MemoryCopy(m, z, N, i(144))
	base.MemoryCopy(m, N, O, i(144))
	base.MemoryCopy(m, O, z, i(144))
	ce = Fn30338(m, l2, N, a)
	c = m.M
	if ce == 0 {
		goto j
	}
	base.MemoryCopy(m, z, a, i(144))
	base.MemoryCopy(m, a, N, i(144))
	base.MemoryCopy(m, N, z, i(144))
j:
	m.G0 = z + 144
	goto a
A:
	ba = 144
	K = a + ba
	L = a + 288
	ax = e + -144
	b5 = m.G0
	F = b5 - ba
	m.G0 = F
	b6 = Fn30339(m, a, K, L, l2)
	c = m.M
	b7 = Fn30338(m, l2, ax, L)
	c = m.M
	if b7 == 0 {
		goto l
	}
	base.MemoryCopy(m, F, L, i(144))
	base.MemoryCopy(m, L, ax, i(144))
	base.MemoryCopy(m, ax, F, i(144))
	b8 = Fn30338(m, l2, L, K)
	c = m.M
	if b8 == 0 {
		goto l
	}
	base.MemoryCopy(m, F, K, i(144))
	base.MemoryCopy(m, K, L, i(144))
	base.MemoryCopy(m, L, F, i(144))
	b9 = Fn30338(m, l2, K, a)
	c = m.M
	if b9 == 0 {
		goto l
	}
	base.MemoryCopy(m, F, a, i(144))
	base.MemoryCopy(m, a, K, i(144))
	base.MemoryCopy(m, K, F, i(144))
l:
	m.G0 = F + 144
	goto a
z:
	a8 = 144
	k = a + a8
	E = e + -144
	b1 = m.G0
	l = b1 - a8
	m.G0 = l
	b2 = Fn30338(m, l2, k, a)
	c = m.M
	a9 = Fn30338(m, l2, E, k)
	c = m.M
	if b2 != 0 {
		goto S
	}
	if a9 == 0 {
		goto d
	}
	base.MemoryCopy(m, l, k, i(144))
	base.MemoryCopy(m, k, E, i(144))
	base.MemoryCopy(m, E, l, i(144))
	b3 = Fn30338(m, l2, k, a)
	c = m.M
	if b3 == 0 {
		goto d
	}
	base.MemoryCopy(m, l, a, i(144))
	base.MemoryCopy(m, a, k, i(144))
	base.MemoryCopy(m, k, l, i(144))
d:
	m.G0 = l + 144
	goto a
y:
	av = e + -144
	a6 = e + -52
	a7 = a + 92
	bY = Fn29683(m, a6, a7)
	c = m.M
	if bY == 0 {
		goto T
	}
	aw = 1
o:
	if aw == 0 {
		goto a
	}
	base.MemoryCopy(m, y, a, i(144))
	base.MemoryCopy(m, a, av, i(144))
	base.MemoryCopy(m, av, y, i(144))
	goto a
T:
	bZ = Fn29684(m, a6, a7)
	c = m.M
	if bZ == 0 {
		aw = 0
		goto o
	}
	b0 = Fn30348(m, av, a)
	c = m.M
	aw = b0
	goto o
S:
	if a9 != 0 {
		base.MemoryCopy(m, l, a, i(144))
		base.MemoryCopy(m, a, E, i(144))
		base.MemoryCopy(m, E, l, i(144))
		goto d
	}
	base.MemoryCopy(m, l, a, i(144))
	base.MemoryCopy(m, a, k, i(144))
	base.MemoryCopy(m, k, l, i(144))
	b4 = Fn30338(m, l2, E, k)
	c = m.M
	if b4 == 0 {
		goto d
	}
	base.MemoryCopy(m, l, k, i(144))
	base.MemoryCopy(m, k, E, i(144))
	base.MemoryCopy(m, E, l, i(144))
	goto d
C:
	if ai != 1 {
		goto U
	}
	if a == e {
		goto V
	}
	cl = Fn30349(m, a, e, e, l2)
	c = m.M
V:
	goto a
D:
	ci = m.G0
	ac = ci - 144
	m.G0 = ac
	if a == e {
		goto p
	}
	aB = a
	aC = a + -144
W:
	al = aB + 144
	if al == e {
		goto p
	}
	cj = Fn30338(m, l2, al, aB)
	c = m.M
	if cj == 0 {
		goto X
	}
	base.MemoryCopy(m, ac, al, i(144))
	V = aC
Y:
	bh = 144
	base.MemoryCopy(m, V+288, V+bh, bh)
	ck = Fn30338(m, l2, ac, V)
	c = m.M
	if ck != 0 {
		V = V + -144
		goto Y
	}
	bW = 144
	base.MemoryCopy(m, V+bW, ac, bW)
X:
	aB = al
	aC = aC + 144
	goto W
m:
	m.G0 = ab + 144
	goto a
Z:
	bg = bf + 144
	goto I
H:
	be = ak + -144
	bf = be + a
	ch = Fn30338(m, l2, ab, bf)
	c = m.M
	if ch != 0 {
		ak = be
		goto G
	}
	goto Z
p:
	m.G0 = ac + 144
	goto a
U:
	d = a + i(u(a5)>>1)*144
	if u(au) < 18433 {
		goto aa
	}
	cm = m.G0
	n = cm - 144
	m.G0 = n
	cn = Fn30338(m, l2, d, a)
	c = m.M
	bi = Fn30338(m, l2, j, d)
	c = m.M
	if cn != 0 {
		goto ab
	}
	if bi == 0 {
		goto e
	}
	base.MemoryCopy(m, n, d, i(144))
	base.MemoryCopy(m, d, j, i(144))
	base.MemoryCopy(m, j, n, i(144))
	co = Fn30338(m, l2, d, a)
	c = m.M
	if co == 0 {
		goto e
	}
	base.MemoryCopy(m, n, a, i(144))
	base.MemoryCopy(m, a, d, i(144))
	base.MemoryCopy(m, d, n, i(144))
e:
	m.G0 = n + 144
	bj = 144
	G = a + bj
	f = d + -144
	cq = m.G0
	o = cq - bj
	m.G0 = o
	cr = Fn30338(m, l2, f, G)
	c = m.M
	bk = Fn30338(m, l2, D, f)
	c = m.M
	if cr != 0 {
		goto ac
	}
	if bk == 0 {
		goto f
	}
	base.MemoryCopy(m, o, f, i(144))
	base.MemoryCopy(m, f, D, i(144))
	base.MemoryCopy(m, D, o, i(144))
	cs = Fn30338(m, l2, f, G)
	c = m.M
	if cs == 0 {
		goto f
	}
	base.MemoryCopy(m, o, G, i(144))
	base.MemoryCopy(m, G, f, i(144))
	base.MemoryCopy(m, f, o, i(144))
f:
	m.G0 = o + 144
	H = a + 288
	bl = 144
	g = d + bl
	cu = m.G0
	q = cu - bl
	m.G0 = q
	cv = Fn30338(m, l2, g, H)
	c = m.M
	bm = Fn30338(m, l2, C, g)
	c = m.M
	if cv != 0 {
		goto ad
	}
	if bm == 0 {
		goto g
	}
	base.MemoryCopy(m, q, g, i(144))
	base.MemoryCopy(m, g, C, i(144))
	base.MemoryCopy(m, C, q, i(144))
	cw = Fn30338(m, l2, g, H)
	c = m.M
	if cw == 0 {
		goto g
	}
	base.MemoryCopy(m, q, H, i(144))
	base.MemoryCopy(m, H, g, i(144))
	base.MemoryCopy(m, g, q, i(144))
g:
	m.G0 = q + 144
	cy = m.G0
	r = cy - 144
	m.G0 = r
	cz = Fn30338(m, l2, d, f)
	c = m.M
	bn = Fn30338(m, l2, g, d)
	c = m.M
	if cz != 0 {
		goto ae
	}
	if bn == 0 {
		goto h
	}
	base.MemoryCopy(m, r, d, i(144))
	base.MemoryCopy(m, d, g, i(144))
	base.MemoryCopy(m, g, r, i(144))
	cA = Fn30338(m, l2, d, f)
	c = m.M
	if cA == 0 {
		goto h
	}
	base.MemoryCopy(m, r, f, i(144))
	base.MemoryCopy(m, f, d, i(144))
	base.MemoryCopy(m, d, r, i(144))
h:
	m.G0 = r + 144
	base.MemoryCopy(m, y, a, i(144))
	base.MemoryCopy(m, a, d, i(144))
	base.MemoryCopy(m, d, y, i(144))
af:
	bp = aa & 1
	if bp != 0 {
		goto q
	}
	bq = a + -52
	br = a + 92
	cG = Fn29683(m, bq, br)
	c = m.M
	if cG == 0 {
		goto ag
	}
	aD = 1
r:
	if aD != 0 {
		goto q
	}
	cJ = m.G0
	t = cJ - 288
	m.G0 = t
	base.MemoryCopy(m, t, a, i(144))
	cK = Fn30338(m, l2, t, e+-144)
	c = m.M
	if cK != 0 {
		goto ah
	}
	W = a + 144
ai:
	if u(e) <= u(W) {
		am = W
		goto s
	}
	cL = Fn30338(m, l2, t, W)
	c = m.M
	if cL == 0 {
		W = W + 144
		goto ai
	}
	am = W
s:
	if u(e) <= u(am) {
		bu = e
		goto aj
	}
	bt = e
ak:
	aF = bt + -144
	cN = Fn30338(m, l2, t, aF)
	c = m.M
	if cN != 0 {
		bt = aF
		goto ak
	}
	bu = aF
aj:
	ad = bu
	Q = am
al:
	if u(ad) <= u(Q) {
		goto am
	}
	bv = 144
	base.MemoryCopy(m, t+bv, Q, bv)
	base.MemoryCopy(m, Q, ad, i(144))
	bw = 144
	base.MemoryCopy(m, ad, t+bw, bw)
	bx = Q
an:
	aG = bx + 144
	cO = Fn30338(m, l2, t, aG)
	c = m.M
	if cO == 0 {
		bx = aG
		goto an
	}
	by = ad
ao:
	aH = by + -144
	cP = Fn30338(m, l2, t, aH)
	c = m.M
	if cP != 0 {
		by = aH
		goto ao
	}
	ad = aH
	Q = aG
	goto al
aa:
	cC = m.G0
	s = cC - 144
	m.G0 = s
	cD = Fn30338(m, l2, a, d)
	c = m.M
	bo = Fn30338(m, l2, j, a)
	c = m.M
	if cD != 0 {
		goto ap
	}
	if bo == 0 {
		goto i
	}
	base.MemoryCopy(m, s, a, i(144))
	base.MemoryCopy(m, a, j, i(144))
	base.MemoryCopy(m, j, s, i(144))
	cE = Fn30338(m, l2, a, d)
	c = m.M
	if cE == 0 {
		goto i
	}
	base.MemoryCopy(m, s, d, i(144))
	base.MemoryCopy(m, d, a, i(144))
	base.MemoryCopy(m, a, s, i(144))
i:
	m.G0 = s + 144
	goto af
ab:
	if bi != 0 {
		base.MemoryCopy(m, n, a, i(144))
		base.MemoryCopy(m, a, j, i(144))
		base.MemoryCopy(m, j, n, i(144))
		goto e
	}
	base.MemoryCopy(m, n, a, i(144))
	base.MemoryCopy(m, a, d, i(144))
	base.MemoryCopy(m, d, n, i(144))
	cp = Fn30338(m, l2, j, d)
	c = m.M
	if cp == 0 {
		goto e
	}
	base.MemoryCopy(m, n, d, i(144))
	base.MemoryCopy(m, d, j, i(144))
	base.MemoryCopy(m, j, n, i(144))
	goto e
ac:
	if bk != 0 {
		base.MemoryCopy(m, o, G, i(144))
		base.MemoryCopy(m, G, D, i(144))
		base.MemoryCopy(m, D, o, i(144))
		goto f
	}
	base.MemoryCopy(m, o, G, i(144))
	base.MemoryCopy(m, G, f, i(144))
	base.MemoryCopy(m, f, o, i(144))
	ct = Fn30338(m, l2, D, f)
	c = m.M
	if ct == 0 {
		goto f
	}
	base.MemoryCopy(m, o, f, i(144))
	base.MemoryCopy(m, f, D, i(144))
	base.MemoryCopy(m, D, o, i(144))
	goto f
ad:
	if bm != 0 {
		base.MemoryCopy(m, q, H, i(144))
		base.MemoryCopy(m, H, C, i(144))
		base.MemoryCopy(m, C, q, i(144))
		goto g
	}
	base.MemoryCopy(m, q, H, i(144))
	base.MemoryCopy(m, H, g, i(144))
	base.MemoryCopy(m, g, q, i(144))
	cx = Fn30338(m, l2, C, g)
	c = m.M
	if cx == 0 {
		goto g
	}
	base.MemoryCopy(m, q, g, i(144))
	base.MemoryCopy(m, g, C, i(144))
	base.MemoryCopy(m, C, q, i(144))
	goto g
ae:
	if bn != 0 {
		base.MemoryCopy(m, r, f, i(144))
		base.MemoryCopy(m, f, g, i(144))
		base.MemoryCopy(m, g, r, i(144))
		goto h
	}
	base.MemoryCopy(m, r, f, i(144))
	base.MemoryCopy(m, f, d, i(144))
	base.MemoryCopy(m, d, r, i(144))
	cB = Fn30338(m, l2, g, d)
	c = m.M
	if cB == 0 {
		goto h
	}
	base.MemoryCopy(m, r, d, i(144))
	base.MemoryCopy(m, d, g, i(144))
	base.MemoryCopy(m, g, r, i(144))
	goto h
ap:
	if bo != 0 {
		base.MemoryCopy(m, s, d, i(144))
		base.MemoryCopy(m, d, j, i(144))
		base.MemoryCopy(m, j, s, i(144))
		goto i
	}
	base.MemoryCopy(m, s, d, i(144))
	base.MemoryCopy(m, d, a, i(144))
	base.MemoryCopy(m, a, s, i(144))
	cF = Fn30338(m, l2, j, a)
	c = m.M
	if cF == 0 {
		goto i
	}
	base.MemoryCopy(m, s, a, i(144))
	base.MemoryCopy(m, a, j, i(144))
	base.MemoryCopy(m, j, s, i(144))
	goto i
q:
	goto K
ag:
	cH = Fn29684(m, bq, br)
	c = m.M
	if cH == 0 {
		aD = 0
		goto r
	}
	cI = Fn30348(m, a+-144, a)
	c = m.M
	aD = cI
	goto r
aq:
	a = Q
	aa = 0
	ai = ai + 1
	goto x
ah:
	bs = a
ar:
	aE = bs + 144
	cM = Fn30338(m, l2, t, aE)
	c = m.M
	if cM == 0 {
		bs = aE
		goto ar
	}
	am = aE
	goto s
am:
	aI = Q + -144
	if a == aI {
		goto as
	}
	base.MemoryCopy(m, a, aI, i(144))
as:
	base.MemoryCopy(m, aI, t, i(144))
	m.G0 = t + 288
	goto aq
at:
	ar = 0 - ai
	h = *I(p.Add(c, u(y)))
	cW = i(*B(p.Add(c, v(u(y))+4)))
	if cW != 1 {
		goto t
	}
	cX = m.G0
	bF = 144
	R = cX - bF
	m.G0 = R
	Y = 1
	cY = base.I32_div_s(h-a, bF)
	switch cY {
	case 0, 1:
		A = Y
		goto b
	case 2:
		goto au
	case 3:
		goto av
	case 4:
		goto aw
	case 5:
		goto ax
	default:
	}
	bG = a + 288
	c0 = Fn30339(m, a, a+144, bG, l2)
	c = m.M
	bH = 0
	aP = bG
	aQ = a + 432
	aS = bH
	aU = bH
	bI = aP
	S = aQ
	aR = aS
	aT = aU
ay:
	if S == h {
		A = 1
		goto b
	}
	c1 = Fn30338(m, l2, S, bI)
	c = m.M
	if c1 == 0 {
		bM = aT
		goto u
	}
	base.MemoryCopy(m, R, S, i(144))
	as = aR
az:
	aV = a + as
	base.MemoryCopy(m, aV+432, aV+288, i(144))
	if as != -288 {
		goto aA
	}
	bK = a
aB:
	base.MemoryCopy(m, bK, R, i(144))
	bL = aT + 1
	if bL != 8 {
		bM = bL
		goto u
	}
	A = base.B2i32(S+144 == h)
b:
	m.G0 = R + 144
	aW = 144
	w = h + aW
	c4 = m.G0
	T = c4 - aW
	m.G0 = T
	Z = 1
	c5 = base.I32_div_s(e-w, aW)
	switch c5 {
	case 0, 1:
		J = Z
		goto c
	case 2:
		goto aC
	case 3:
		goto aD
	case 4:
		goto aE
	case 5:
		goto aF
	default:
	}
	bO = h + 432
	c7 = Fn30339(m, w, h+288, bO, l2)
	c = m.M
	bP = 0
	aY = bO
	aZ = h + 576
	a1 = bP
	a3 = bP
	bQ = aY
	U = aZ
	a0 = a1
	a2 = a3
aG:
	if U == e {
		J = 1
		goto c
	}
	c8 = Fn30338(m, l2, U, bQ)
	c = m.M
	if c8 == 0 {
		bU = a2
		goto v
	}
	base.MemoryCopy(m, T, U, i(144))
	at = a0
aH:
	a4 = w + at
	base.MemoryCopy(m, a4+432, a4+288, i(144))
	if at != -288 {
		goto aI
	}
	bS = w
aJ:
	base.MemoryCopy(m, bS, T, i(144))
	bT = a2 + 1
	if bT != 8 {
		bU = bT
		goto v
	}
	J = base.B2i32(U+144 == e)
c:
	m.G0 = T + 144
	if J == 0 {
		goto aK
	}
	if A == 0 {
		af = a
		e = h
		ag = ar
		ah = aa
		goto k
	}
	goto a
M:
	ao = e
aL:
	if u(ao) <= u(an) {
		ap = ao
		goto n
	}
	aL = ao + -144
	cT = Fn30338(m, l2, aL, x)
	c = m.M
	if cT == 0 {
		ao = aL
		goto aL
	}
	ap = aL
	goto n
P:
	aq = X + -144
	if a == aq {
		goto aM
	}
	base.MemoryCopy(m, a, aq, i(144))
aM:
	base.MemoryCopy(m, aq, x, i(144))
	*B(p.Add(c, base.MemoryEA(m, v(u(y)), 4, 1))) = b(base.B2i32(u(ap) <= u(an)))
	*I(p.Add(c, u(y))) = aq
	m.G0 = x + 288
	goto at
t:
	Fn30337(m, a, h, l2, ar, bp)
	c = m.M
	af = h + 144
	ag = ar
	ah = 0
	goto k
av:
	c3 = Fn30339(m, a, a+144, h+-144, l2)
	c = m.M
	A = Y
	goto b
ax:
	Fn30341(m, a, a+144, a+288, a+432, h+-144, l2)
	c = m.M
	A = Y
	goto b
aw:
	Fn30340(m, a, a+144, a+288, h+-144, l2)
	c = m.M
	A = Y
	goto b
au:
	aO = h + -144
	cZ = Fn30338(m, l2, aO, a)
	c = m.M
	if cZ == 0 {
		A = Y
		goto b
	}
	base.MemoryCopy(m, R, a, i(144))
	base.MemoryCopy(m, a, aO, i(144))
	base.MemoryCopy(m, aO, R, i(144))
	A = Y
	goto b
u:
	bN = 144
	aP = S
	aQ = S + bN
	aS = aR + bN
	aU = bM
	bI = aP
	S = aQ
	aR = aS
	aT = aU
	goto ay
aN:
	bK = a + bJ + 432
	goto aB
aA:
	bJ = as + -144
	c2 = Fn30338(m, l2, R, aV+144)
	c = m.M
	if c2 != 0 {
		as = bJ
		goto az
	}
	goto aN
aK:
	if A == 0 {
		goto t
	}
	af = w
	ag = ar
	ah = aa
	goto k
aD:
	da = Fn30339(m, w, h+288, e+-144, l2)
	c = m.M
	J = Z
	goto c
aF:
	Fn30341(m, w, h+288, h+432, h+576, e+-144, l2)
	c = m.M
	J = Z
	goto c
aE:
	Fn30340(m, w, h+288, h+432, e+-144, l2)
	c = m.M
	J = Z
	goto c
aC:
	aX = e + -144
	c6 = Fn30338(m, l2, aX, w)
	c = m.M
	if c6 == 0 {
		J = Z
		goto c
	}
	base.MemoryCopy(m, T, w, i(144))
	base.MemoryCopy(m, w, aX, i(144))
	base.MemoryCopy(m, aX, T, i(144))
	J = Z
	goto c
v:
	bV = 144
	aY = U
	aZ = U + bV
	a1 = a0 + bV
	a3 = bU
	bQ = aY
	U = aZ
	a0 = a1
	a2 = a3
	goto aG
w:
	bS = w + bR + 432
	goto aJ
aI:
	bR = at + -144
	c9 = Fn30338(m, l2, T, a4+144)
	c = m.M
	if c9 != 0 {
		at = bR
		goto aH
	}
	goto w
	goto w
}
func Fn30750(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.M
	var bX, y, af, e, ag, ah, C, D, j, a, aa, ai, au, a5, av, a6 i
	var a7, bY, bZ, b0, aw, a8, k, E, b1, l, b2, a9, b3, b4, ba, K i
	var L, ax, b5, F, b6, b7, b8, b9, bb, N, O, P, ay, ca, z, cb i
	var cc, cd, ce, cf, ab, az, aA, aj, cg, ak, bc, bd, be, bf, ch, bg i
	var ci, ac, aB, aC, al, cj, V, bh, ck, cl, d, cm, n, cn, bi, co i
	var cp, bj, G, f, cq, o, cr, bk, cs, ct, H, bl, g, cu, q, cv i
	var bm, cw, cx, cy, r, cz, bn, cA, cB, cC, s, cD, bo, cE, cF, bp i
	var bq, br, cG, cH, cI, aD, cJ, t, cK, W, cL, bs, aE, cM, am, bt i
	var aF, cN, bu, ad, Q, bv, bw, bx, aG, cO, by, aH, cP, aI, cQ, x i
	var bz, aJ, an, cR, bA, aK, cS, ao, aL, cT, ap, X, ae, bB, bC, bD i
	var aM, cU, bE, aN, cV, aq, ar, h, cW, cX, bF, R, Y, cY, aO, cZ i
	var bG, c0, bH, bI, aP, S, aQ, aR, aS, aT, aU, c1, as, aV, bJ, c2 i
	var bK, bL, bM, bN, c3, A, aW, w, c4, T, Z, c5, aX, c6, bO, c7 i
	var bP, bQ, aY, U, aZ, a0, a1, a2, a3, c8, at, a4, bR, c9, bS, bT i
	var bU, bV, da, J, bW i
	_, _, _, _, _, _ = b6, cl, c0, c3, c7, da
	bX = m.G0
	y = bX - 160
	m.G0 = y
	af = l0
	e = l1
	ag = l3
	ah = l4
k:
	C = e + -480
	D = e + -320
	j = e + -160
	a = af
	aa = ah
	ai = 1 - ag
x:
	au = e - a
	a5 = base.I32_div_s(au, i(160))
	switch a5 {
	case 0, 1:
		goto a
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto A
	case 5:
		goto B
	default:
	}
	if 3839 < au {
		goto C
	}
	if aa&1 == 0 {
		goto D
	}
	cf = m.G0
	ab = cf - 160
	m.G0 = ab
	if a == e {
		goto m
	}
	az = 0
	aA = a
E:
	aj = aA + 160
	if aj == e {
		goto m
	}
	cg = Fn30751(m, l2, aj, aA)
	c = m.M
	if cg == 0 {
		goto F
	}
	base.MemoryCopy(m, ab, aj, i(160))
	ak = az
G:
	bc = a + ak
	bd = 160
	base.MemoryCopy(m, bc+bd, bc, bd)
	if ak != 0 {
		goto H
	}
	bg = a
I:
	base.MemoryCopy(m, bg, ab, i(160))
F:
	az = az + 160
	aA = aj
	goto E
J:
	m.G0 = y + 160
	return
a:
	goto J
K:
	cQ = m.G0
	x = cQ - 320
	m.G0 = x
	base.MemoryCopy(m, x, a, i(160))
	bz = 0
L:
	aJ = bz + 160
	an = aJ + a
	cR = Fn30751(m, l2, an, x)
	c = m.M
	if cR != 0 {
		bz = aJ
		goto L
	}
	if aJ == 160 {
		goto M
	}
	bA = e
N:
	aK = bA + -160
	cS = Fn30751(m, l2, aK, x)
	c = m.M
	if cS == 0 {
		bA = aK
		goto N
	}
	ap = aK
n:
	X = an
	ae = ap
O:
	if u(ae) <= u(X) {
		goto P
	}
	bB = 160
	base.MemoryCopy(m, x+bB, X, bB)
	base.MemoryCopy(m, X, ae, i(160))
	bC = 160
	base.MemoryCopy(m, ae, x+bC, bC)
	bD = X
Q:
	aM = bD + 160
	cU = Fn30751(m, l2, aM, x)
	c = m.M
	if cU != 0 {
		bD = aM
		goto Q
	}
	bE = ae
R:
	aN = bE + -160
	cV = Fn30751(m, l2, aN, x)
	c = m.M
	if cV == 0 {
		bE = aN
		goto R
	}
	X = aM
	ae = aN
	goto O
B:
	bb = 160
	N = a + bb
	O = a + 320
	P = a + 480
	ay = e + -160
	ca = m.G0
	z = ca - bb
	m.G0 = z
	Fn30753(m, a, N, O, P, l2)
	c = m.M
	cb = Fn30751(m, l2, ay, P)
	c = m.M
	if cb == 0 {
		goto j
	}
	base.MemoryCopy(m, z, P, i(160))
	base.MemoryCopy(m, P, ay, i(160))
	base.MemoryCopy(m, ay, z, i(160))
	cc = Fn30751(m, l2, P, O)
	c = m.M
	if cc == 0 {
		goto j
	}
	base.MemoryCopy(m, z, O, i(160))
	base.MemoryCopy(m, O, P, i(160))
	base.MemoryCopy(m, P, z, i(160))
	cd = Fn30751(m, l2, O, N)
	c = m.M
	if cd == 0 {
		goto j
	}
	base.MemoryCopy(m, z, N, i(160))
	base.MemoryCopy(m, N, O, i(160))
	base.MemoryCopy(m, O, z, i(160))
	ce = Fn30751(m, l2, N, a)
	c = m.M
	if ce == 0 {
		goto j
	}
	base.MemoryCopy(m, z, a, i(160))
	base.MemoryCopy(m, a, N, i(160))
	base.MemoryCopy(m, N, z, i(160))
j:
	m.G0 = z + 160
	goto a
A:
	ba = 160
	K = a + ba
	L = a + 320
	ax = e + -160
	b5 = m.G0
	F = b5 - ba
	m.G0 = F
	b6 = Fn30752(m, a, K, L, l2)
	c = m.M
	b7 = Fn30751(m, l2, ax, L)
	c = m.M
	if b7 == 0 {
		goto l
	}
	base.MemoryCopy(m, F, L, i(160))
	base.MemoryCopy(m, L, ax, i(160))
	base.MemoryCopy(m, ax, F, i(160))
	b8 = Fn30751(m, l2, L, K)
	c = m.M
	if b8 == 0 {
		goto l
	}
	base.MemoryCopy(m, F, K, i(160))
	base.MemoryCopy(m, K, L, i(160))
	base.MemoryCopy(m, L, F, i(160))
	b9 = Fn30751(m, l2, K, a)
	c = m.M
	if b9 == 0 {
		goto l
	}
	base.MemoryCopy(m, F, a, i(160))
	base.MemoryCopy(m, a, K, i(160))
	base.MemoryCopy(m, K, F, i(160))
l:
	m.G0 = F + 160
	goto a
z:
	a8 = 160
	k = a + a8
	E = e + -160
	b1 = m.G0
	l = b1 - a8
	m.G0 = l
	b2 = Fn30751(m, l2, k, a)
	c = m.M
	a9 = Fn30751(m, l2, E, k)
	c = m.M
	if b2 != 0 {
		goto S
	}
	if a9 == 0 {
		goto d
	}
	base.MemoryCopy(m, l, k, i(160))
	base.MemoryCopy(m, k, E, i(160))
	base.MemoryCopy(m, E, l, i(160))
	b3 = Fn30751(m, l2, k, a)
	c = m.M
	if b3 == 0 {
		goto d
	}
	base.MemoryCopy(m, l, a, i(160))
	base.MemoryCopy(m, a, k, i(160))
	base.MemoryCopy(m, k, l, i(160))
d:
	m.G0 = l + 160
	goto a
y:
	av = e + -160
	a6 = e + -124
	a7 = a + 36
	bY = Fn29683(m, a6, a7)
	c = m.M
	if bY == 0 {
		goto T
	}
	aw = 1
o:
	if aw == 0 {
		goto a
	}
	base.MemoryCopy(m, y, a, i(160))
	base.MemoryCopy(m, a, av, i(160))
	base.MemoryCopy(m, av, y, i(160))
	goto a
T:
	bZ = Fn29684(m, a6, a7)
	c = m.M
	if bZ == 0 {
		aw = 0
		goto o
	}
	b0 = Fn30761(m, av, a)
	c = m.M
	aw = b0
	goto o
S:
	if a9 != 0 {
		base.MemoryCopy(m, l, a, i(160))
		base.MemoryCopy(m, a, E, i(160))
		base.MemoryCopy(m, E, l, i(160))
		goto d
	}
	base.MemoryCopy(m, l, a, i(160))
	base.MemoryCopy(m, a, k, i(160))
	base.MemoryCopy(m, k, l, i(160))
	b4 = Fn30751(m, l2, E, k)
	c = m.M
	if b4 == 0 {
		goto d
	}
	base.MemoryCopy(m, l, k, i(160))
	base.MemoryCopy(m, k, E, i(160))
	base.MemoryCopy(m, E, l, i(160))
	goto d
C:
	if ai != 1 {
		goto U
	}
	if a == e {
		goto V
	}
	cl = Fn30762(m, a, e, e, l2)
	c = m.M
V:
	goto a
D:
	ci = m.G0
	ac = ci - 160
	m.G0 = ac
	if a == e {
		goto p
	}
	aB = a
	aC = a + -160
W:
	al = aB + 160
	if al == e {
		goto p
	}
	cj = Fn30751(m, l2, al, aB)
	c = m.M
	if cj == 0 {
		goto X
	}
	base.MemoryCopy(m, ac, al, i(160))
	V = aC
Y:
	bh = 160
	base.MemoryCopy(m, V+320, V+bh, bh)
	ck = Fn30751(m, l2, ac, V)
	c = m.M
	if ck != 0 {
		V = V + -160
		goto Y
	}
	bW = 160
	base.MemoryCopy(m, V+bW, ac, bW)
X:
	aB = al
	aC = aC + 160
	goto W
m:
	m.G0 = ab + 160
	goto a
Z:
	bg = bf + 160
	goto I
H:
	be = ak + -160
	bf = be + a
	ch = Fn30751(m, l2, ab, bf)
	c = m.M
	if ch != 0 {
		ak = be
		goto G
	}
	goto Z
p:
	m.G0 = ac + 160
	goto a
U:
	d = a + i(u(a5)>>1)*160
	if u(au) < 20481 {
		goto aa
	}
	cm = m.G0
	n = cm - 160
	m.G0 = n
	cn = Fn30751(m, l2, d, a)
	c = m.M
	bi = Fn30751(m, l2, j, d)
	c = m.M
	if cn != 0 {
		goto ab
	}
	if bi == 0 {
		goto e
	}
	base.MemoryCopy(m, n, d, i(160))
	base.MemoryCopy(m, d, j, i(160))
	base.MemoryCopy(m, j, n, i(160))
	co = Fn30751(m, l2, d, a)
	c = m.M
	if co == 0 {
		goto e
	}
	base.MemoryCopy(m, n, a, i(160))
	base.MemoryCopy(m, a, d, i(160))
	base.MemoryCopy(m, d, n, i(160))
e:
	m.G0 = n + 160
	bj = 160
	G = a + bj
	f = d + -160
	cq = m.G0
	o = cq - bj
	m.G0 = o
	cr = Fn30751(m, l2, f, G)
	c = m.M
	bk = Fn30751(m, l2, D, f)
	c = m.M
	if cr != 0 {
		goto ac
	}
	if bk == 0 {
		goto f
	}
	base.MemoryCopy(m, o, f, i(160))
	base.MemoryCopy(m, f, D, i(160))
	base.MemoryCopy(m, D, o, i(160))
	cs = Fn30751(m, l2, f, G)
	c = m.M
	if cs == 0 {
		goto f
	}
	base.MemoryCopy(m, o, G, i(160))
	base.MemoryCopy(m, G, f, i(160))
	base.MemoryCopy(m, f, o, i(160))
f:
	m.G0 = o + 160
	H = a + 320
	bl = 160
	g = d + bl
	cu = m.G0
	q = cu - bl
	m.G0 = q
	cv = Fn30751(m, l2, g, H)
	c = m.M
	bm = Fn30751(m, l2, C, g)
	c = m.M
	if cv != 0 {
		goto ad
	}
	if bm == 0 {
		goto g
	}
	base.MemoryCopy(m, q, g, i(160))
	base.MemoryCopy(m, g, C, i(160))
	base.MemoryCopy(m, C, q, i(160))
	cw = Fn30751(m, l2, g, H)
	c = m.M
	if cw == 0 {
		goto g
	}
	base.MemoryCopy(m, q, H, i(160))
	base.MemoryCopy(m, H, g, i(160))
	base.MemoryCopy(m, g, q, i(160))
g:
	m.G0 = q + 160
	cy = m.G0
	r = cy - 160
	m.G0 = r
	cz = Fn30751(m, l2, d, f)
	c = m.M
	bn = Fn30751(m, l2, g, d)
	c = m.M
	if cz != 0 {
		goto ae
	}
	if bn == 0 {
		goto h
	}
	base.MemoryCopy(m, r, d, i(160))
	base.MemoryCopy(m, d, g, i(160))
	base.MemoryCopy(m, g, r, i(160))
	cA = Fn30751(m, l2, d, f)
	c = m.M
	if cA == 0 {
		goto h
	}
	base.MemoryCopy(m, r, f, i(160))
	base.MemoryCopy(m, f, d, i(160))
	base.MemoryCopy(m, d, r, i(160))
h:
	m.G0 = r + 160
	base.MemoryCopy(m, y, a, i(160))
	base.MemoryCopy(m, a, d, i(160))
	base.MemoryCopy(m, d, y, i(160))
af:
	bp = aa & 1
	if bp != 0 {
		goto q
	}
	bq = a + -124
	br = a + 36
	cG = Fn29683(m, bq, br)
	c = m.M
	if cG == 0 {
		goto ag
	}
	aD = 1
r:
	if aD != 0 {
		goto q
	}
	cJ = m.G0
	t = cJ - 320
	m.G0 = t
	base.MemoryCopy(m, t, a, i(160))
	cK = Fn30751(m, l2, t, e+-160)
	c = m.M
	if cK != 0 {
		goto ah
	}
	W = a + 160
ai:
	if u(e) <= u(W) {
		am = W
		goto s
	}
	cL = Fn30751(m, l2, t, W)
	c = m.M
	if cL == 0 {
		W = W + 160
		goto ai
	}
	am = W
s:
	if u(e) <= u(am) {
		bu = e
		goto aj
	}
	bt = e
ak:
	aF = bt + -160
	cN = Fn30751(m, l2, t, aF)
	c = m.M
	if cN != 0 {
		bt = aF
		goto ak
	}
	bu = aF
aj:
	ad = bu
	Q = am
al:
	if u(ad) <= u(Q) {
		goto am
	}
	bv = 160
	base.MemoryCopy(m, t+bv, Q, bv)
	base.MemoryCopy(m, Q, ad, i(160))
	bw = 160
	base.MemoryCopy(m, ad, t+bw, bw)
	bx = Q
an:
	aG = bx + 160
	cO = Fn30751(m, l2, t, aG)
	c = m.M
	if cO == 0 {
		bx = aG
		goto an
	}
	by = ad
ao:
	aH = by + -160
	cP = Fn30751(m, l2, t, aH)
	c = m.M
	if cP != 0 {
		by = aH
		goto ao
	}
	ad = aH
	Q = aG
	goto al
aa:
	cC = m.G0
	s = cC - 160
	m.G0 = s
	cD = Fn30751(m, l2, a, d)
	c = m.M
	bo = Fn30751(m, l2, j, a)
	c = m.M
	if cD != 0 {
		goto ap
	}
	if bo == 0 {
		goto i
	}
	base.MemoryCopy(m, s, a, i(160))
	base.MemoryCopy(m, a, j, i(160))
	base.MemoryCopy(m, j, s, i(160))
	cE = Fn30751(m, l2, a, d)
	c = m.M
	if cE == 0 {
		goto i
	}
	base.MemoryCopy(m, s, d, i(160))
	base.MemoryCopy(m, d, a, i(160))
	base.MemoryCopy(m, a, s, i(160))
i:
	m.G0 = s + 160
	goto af
ab:
	if bi != 0 {
		base.MemoryCopy(m, n, a, i(160))
		base.MemoryCopy(m, a, j, i(160))
		base.MemoryCopy(m, j, n, i(160))
		goto e
	}
	base.MemoryCopy(m, n, a, i(160))
	base.MemoryCopy(m, a, d, i(160))
	base.MemoryCopy(m, d, n, i(160))
	cp = Fn30751(m, l2, j, d)
	c = m.M
	if cp == 0 {
		goto e
	}
	base.MemoryCopy(m, n, d, i(160))
	base.MemoryCopy(m, d, j, i(160))
	base.MemoryCopy(m, j, n, i(160))
	goto e
ac:
	if bk != 0 {
		base.MemoryCopy(m, o, G, i(160))
		base.MemoryCopy(m, G, D, i(160))
		base.MemoryCopy(m, D, o, i(160))
		goto f
	}
	base.MemoryCopy(m, o, G, i(160))
	base.MemoryCopy(m, G, f, i(160))
	base.MemoryCopy(m, f, o, i(160))
	ct = Fn30751(m, l2, D, f)
	c = m.M
	if ct == 0 {
		goto f
	}
	base.MemoryCopy(m, o, f, i(160))
	base.MemoryCopy(m, f, D, i(160))
	base.MemoryCopy(m, D, o, i(160))
	goto f
ad:
	if bm != 0 {
		base.MemoryCopy(m, q, H, i(160))
		base.MemoryCopy(m, H, C, i(160))
		base.MemoryCopy(m, C, q, i(160))
		goto g
	}
	base.MemoryCopy(m, q, H, i(160))
	base.MemoryCopy(m, H, g, i(160))
	base.MemoryCopy(m, g, q, i(160))
	cx = Fn30751(m, l2, C, g)
	c = m.M
	if cx == 0 {
		goto g
	}
	base.MemoryCopy(m, q, g, i(160))
	base.MemoryCopy(m, g, C, i(160))
	base.MemoryCopy(m, C, q, i(160))
	goto g
ae:
	if bn != 0 {
		base.MemoryCopy(m, r, f, i(160))
		base.MemoryCopy(m, f, g, i(160))
		base.MemoryCopy(m, g, r, i(160))
		goto h
	}
	base.MemoryCopy(m, r, f, i(160))
	base.MemoryCopy(m, f, d, i(160))
	base.MemoryCopy(m, d, r, i(160))
	cB = Fn30751(m, l2, g, d)
	c = m.M
	if cB == 0 {
		goto h
	}
	base.MemoryCopy(m, r, d, i(160))
	base.MemoryCopy(m, d, g, i(160))
	base.MemoryCopy(m, g, r, i(160))
	goto h
ap:
	if bo != 0 {
		base.MemoryCopy(m, s, d, i(160))
		base.MemoryCopy(m, d, j, i(160))
		base.MemoryCopy(m, j, s, i(160))
		goto i
	}
	base.MemoryCopy(m, s, d, i(160))
	base.MemoryCopy(m, d, a, i(160))
	base.MemoryCopy(m, a, s, i(160))
	cF = Fn30751(m, l2, j, a)
	c = m.M
	if cF == 0 {
		goto i
	}
	base.MemoryCopy(m, s, a, i(160))
	base.MemoryCopy(m, a, j, i(160))
	base.MemoryCopy(m, j, s, i(160))
	goto i
q:
	goto K
ag:
	cH = Fn29684(m, bq, br)
	c = m.M
	if cH == 0 {
		aD = 0
		goto r
	}
	cI = Fn30761(m, a+-160, a)
	c = m.M
	aD = cI
	goto r
aq:
	a = Q
	aa = 0
	ai = ai + 1
	goto x
ah:
	bs = a
ar:
	aE = bs + 160
	cM = Fn30751(m, l2, t, aE)
	c = m.M
	if cM == 0 {
		bs = aE
		goto ar
	}
	am = aE
	goto s
am:
	aI = Q + -160
	if a == aI {
		goto as
	}
	base.MemoryCopy(m, a, aI, i(160))
as:
	base.MemoryCopy(m, aI, t, i(160))
	m.G0 = t + 320
	goto aq
at:
	ar = 0 - ai
	h = *I(p.Add(c, u(y)))
	cW = i(*B(p.Add(c, v(u(y))+4)))
	if cW != 1 {
		goto t
	}
	cX = m.G0
	bF = 160
	R = cX - bF
	m.G0 = R
	Y = 1
	cY = base.I32_div_s(h-a, bF)
	switch cY {
	case 0, 1:
		A = Y
		goto b
	case 2:
		goto au
	case 3:
		goto av
	case 4:
		goto aw
	case 5:
		goto ax
	default:
	}
	bG = a + 320
	c0 = Fn30752(m, a, a+160, bG, l2)
	c = m.M
	bH = 0
	aP = bG
	aQ = a + 480
	aS = bH
	aU = bH
	bI = aP
	S = aQ
	aR = aS
	aT = aU
ay:
	if S == h {
		A = 1
		goto b
	}
	c1 = Fn30751(m, l2, S, bI)
	c = m.M
	if c1 == 0 {
		bM = aT
		goto u
	}
	base.MemoryCopy(m, R, S, i(160))
	as = aR
az:
	aV = a + as
	base.MemoryCopy(m, aV+480, aV+320, i(160))
	if as != -320 {
		goto aA
	}
	bK = a
aB:
	base.MemoryCopy(m, bK, R, i(160))
	bL = aT + 1
	if bL != 8 {
		bM = bL
		goto u
	}
	A = base.B2i32(S+160 == h)
b:
	m.G0 = R + 160
	aW = 160
	w = h + aW
	c4 = m.G0
	T = c4 - aW
	m.G0 = T
	Z = 1
	c5 = base.I32_div_s(e-w, aW)
	switch c5 {
	case 0, 1:
		J = Z
		goto c
	case 2:
		goto aC
	case 3:
		goto aD
	case 4:
		goto aE
	case 5:
		goto aF
	default:
	}
	bO = h + 480
	c7 = Fn30752(m, w, h+320, bO, l2)
	c = m.M
	bP = 0
	aY = bO
	aZ = h + 640
	a1 = bP
	a3 = bP
	bQ = aY
	U = aZ
	a0 = a1
	a2 = a3
aG:
	if U == e {
		J = 1
		goto c
	}
	c8 = Fn30751(m, l2, U, bQ)
	c = m.M
	if c8 == 0 {
		bU = a2
		goto v
	}
	base.MemoryCopy(m, T, U, i(160))
	at = a0
aH:
	a4 = w + at
	base.MemoryCopy(m, a4+480, a4+320, i(160))
	if at != -320 {
		goto aI
	}
	bS = w
aJ:
	base.MemoryCopy(m, bS, T, i(160))
	bT = a2 + 1
	if bT != 8 {
		bU = bT
		goto v
	}
	J = base.B2i32(U+160 == e)
c:
	m.G0 = T + 160
	if J == 0 {
		goto aK
	}
	if A == 0 {
		af = a
		e = h
		ag = ar
		ah = aa
		goto k
	}
	goto a
M:
	ao = e
aL:
	if u(ao) <= u(an) {
		ap = ao
		goto n
	}
	aL = ao + -160
	cT = Fn30751(m, l2, aL, x)
	c = m.M
	if cT == 0 {
		ao = aL
		goto aL
	}
	ap = aL
	goto n
P:
	aq = X + -160
	if a == aq {
		goto aM
	}
	base.MemoryCopy(m, a, aq, i(160))
aM:
	base.MemoryCopy(m, aq, x, i(160))
	*B(p.Add(c, base.MemoryEA(m, v(u(y)), 4, 1))) = b(base.B2i32(u(ap) <= u(an)))
	*I(p.Add(c, u(y))) = aq
	m.G0 = x + 320
	goto at
t:
	Fn30750(m, a, h, l2, ar, bp)
	c = m.M
	af = h + 160
	ag = ar
	ah = 0
	goto k
av:
	c3 = Fn30752(m, a, a+160, h+-160, l2)
	c = m.M
	A = Y
	goto b
ax:
	Fn30754(m, a, a+160, a+320, a+480, h+-160, l2)
	c = m.M
	A = Y
	goto b
aw:
	Fn30753(m, a, a+160, a+320, h+-160, l2)
	c = m.M
	A = Y
	goto b
au:
	aO = h + -160
	cZ = Fn30751(m, l2, aO, a)
	c = m.M
	if cZ == 0 {
		A = Y
		goto b
	}
	base.MemoryCopy(m, R, a, i(160))
	base.MemoryCopy(m, a, aO, i(160))
	base.MemoryCopy(m, aO, R, i(160))
	A = Y
	goto b
u:
	bN = 160
	aP = S
	aQ = S + bN
	aS = aR + bN
	aU = bM
	bI = aP
	S = aQ
	aR = aS
	aT = aU
	goto ay
aN:
	bK = a + bJ + 480
	goto aB
aA:
	bJ = as + -160
	c2 = Fn30751(m, l2, R, aV+160)
	c = m.M
	if c2 != 0 {
		as = bJ
		goto az
	}
	goto aN
aK:
	if A == 0 {
		goto t
	}
	af = w
	ag = ar
	ah = aa
	goto k
aD:
	da = Fn30752(m, w, h+320, e+-160, l2)
	c = m.M
	J = Z
	goto c
aF:
	Fn30754(m, w, h+320, h+480, h+640, e+-160, l2)
	c = m.M
	J = Z
	goto c
aE:
	Fn30753(m, w, h+320, h+480, e+-160, l2)
	c = m.M
	J = Z
	goto c
aC:
	aX = e + -160
	c6 = Fn30751(m, l2, aX, w)
	c = m.M
	if c6 == 0 {
		J = Z
		goto c
	}
	base.MemoryCopy(m, T, w, i(160))
	base.MemoryCopy(m, w, aX, i(160))
	base.MemoryCopy(m, aX, T, i(160))
	J = Z
	goto c
v:
	bV = 160
	aY = U
	aZ = U + bV
	a1 = a0 + bV
	a3 = bU
	bQ = aY
	U = aZ
	a0 = a1
	a2 = a3
	goto aG
w:
	bS = w + bR + 480
	goto aJ
aI:
	bR = at + -160
	c9 = Fn30751(m, l2, T, a4+160)
	c = m.M
	if c9 != 0 {
		at = bR
		goto aH
	}
	goto w
	goto w
}
func Fn32787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.M
	var bX, y, af, e, ag, ah, C, D, j, a, aa, ai, au, a5, av, a6 i
	var a7, bY, bZ, b0, aw, a8, k, E, b1, l, b2, a9, b3, b4, ba, K i
	var L, ax, b5, F, b6, b7, b8, b9, bb, N, O, P, ay, ca, z, cb i
	var cc, cd, ce, cf, ab, az, aA, aj, cg, ak, bc, bd, be, bf, ch, bg i
	var ci, ac, aB, aC, al, cj, V, bh, ck, cl, d, cm, n, cn, bi, co i
	var cp, bj, G, f, cq, o, cr, bk, cs, ct, H, bl, g, cu, q, cv i
	var bm, cw, cx, cy, r, cz, bn, cA, cB, cC, s, cD, bo, cE, cF, bp i
	var bq, br, cG, cH, cI, aD, cJ, t, cK, W, cL, bs, aE, cM, am, bt i
	var aF, cN, bu, ad, Q, bv, bw, bx, aG, cO, by, aH, cP, aI, cQ, x i
	var bz, aJ, an, cR, bA, aK, cS, ao, aL, cT, ap, X, ae, bB, bC, bD i
	var aM, cU, bE, aN, cV, aq, ar, h, cW, cX, bF, R, Y, cY, aO, cZ i
	var bG, c0, bH, bI, aP, S, aQ, aR, aS, aT, aU, c1, as, aV, bJ, c2 i
	var bK, bL, bM, bN, c3, A, aW, w, c4, T, Z, c5, aX, c6, bO, c7 i
	var bP, bQ, aY, U, aZ, a0, a1, a2, a3, c8, at, a4, bR, c9, bS, bT i
	var bU, bV, da, J, bW i
	_, _, _, _, _, _ = b6, cl, c0, c3, c7, da
	bX = m.G0
	y = bX - 160
	m.G0 = y
	af = l0
	e = l1
	ag = l3
	ah = l4
k:
	C = e + -480
	D = e + -320
	j = e + -160
	a = af
	aa = ah
	ai = 1 - ag
x:
	au = e - a
	a5 = base.I32_div_s(au, i(160))
	switch a5 {
	case 0, 1:
		goto a
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto A
	case 5:
		goto B
	default:
	}
	if 3839 < au {
		goto C
	}
	if aa&1 == 0 {
		goto D
	}
	cf = m.G0
	ab = cf - 160
	m.G0 = ab
	if a == e {
		goto m
	}
	az = 0
	aA = a
E:
	aj = aA + 160
	if aj == e {
		goto m
	}
	cg = Fn32788(m, l2, aj, aA)
	c = m.M
	if cg == 0 {
		goto F
	}
	base.MemoryCopy(m, ab, aj, i(160))
	ak = az
G:
	bc = a + ak
	bd = 160
	base.MemoryCopy(m, bc+bd, bc, bd)
	if ak != 0 {
		goto H
	}
	bg = a
I:
	base.MemoryCopy(m, bg, ab, i(160))
F:
	az = az + 160
	aA = aj
	goto E
J:
	m.G0 = y + 160
	return
a:
	goto J
K:
	cQ = m.G0
	x = cQ - 320
	m.G0 = x
	base.MemoryCopy(m, x, a, i(160))
	bz = 0
L:
	aJ = bz + 160
	an = aJ + a
	cR = Fn32788(m, l2, an, x)
	c = m.M
	if cR != 0 {
		bz = aJ
		goto L
	}
	if aJ == 160 {
		goto M
	}
	bA = e
N:
	aK = bA + -160
	cS = Fn32788(m, l2, aK, x)
	c = m.M
	if cS == 0 {
		bA = aK
		goto N
	}
	ap = aK
n:
	X = an
	ae = ap
O:
	if u(ae) <= u(X) {
		goto P
	}
	bB = 160
	base.MemoryCopy(m, x+bB, X, bB)
	base.MemoryCopy(m, X, ae, i(160))
	bC = 160
	base.MemoryCopy(m, ae, x+bC, bC)
	bD = X
Q:
	aM = bD + 160
	cU = Fn32788(m, l2, aM, x)
	c = m.M
	if cU != 0 {
		bD = aM
		goto Q
	}
	bE = ae
R:
	aN = bE + -160
	cV = Fn32788(m, l2, aN, x)
	c = m.M
	if cV == 0 {
		bE = aN
		goto R
	}
	X = aM
	ae = aN
	goto O
B:
	bb = 160
	N = a + bb
	O = a + 320
	P = a + 480
	ay = e + -160
	ca = m.G0
	z = ca - bb
	m.G0 = z
	Fn32790(m, a, N, O, P, l2)
	c = m.M
	cb = Fn32788(m, l2, ay, P)
	c = m.M
	if cb == 0 {
		goto j
	}
	base.MemoryCopy(m, z, P, i(160))
	base.MemoryCopy(m, P, ay, i(160))
	base.MemoryCopy(m, ay, z, i(160))
	cc = Fn32788(m, l2, P, O)
	c = m.M
	if cc == 0 {
		goto j
	}
	base.MemoryCopy(m, z, O, i(160))
	base.MemoryCopy(m, O, P, i(160))
	base.MemoryCopy(m, P, z, i(160))
	cd = Fn32788(m, l2, O, N)
	c = m.M
	if cd == 0 {
		goto j
	}
	base.MemoryCopy(m, z, N, i(160))
	base.MemoryCopy(m, N, O, i(160))
	base.MemoryCopy(m, O, z, i(160))
	ce = Fn32788(m, l2, N, a)
	c = m.M
	if ce == 0 {
		goto j
	}
	base.MemoryCopy(m, z, a, i(160))
	base.MemoryCopy(m, a, N, i(160))
	base.MemoryCopy(m, N, z, i(160))
j:
	m.G0 = z + 160
	goto a
A:
	ba = 160
	K = a + ba
	L = a + 320
	ax = e + -160
	b5 = m.G0
	F = b5 - ba
	m.G0 = F
	b6 = Fn32789(m, a, K, L, l2)
	c = m.M
	b7 = Fn32788(m, l2, ax, L)
	c = m.M
	if b7 == 0 {
		goto l
	}
	base.MemoryCopy(m, F, L, i(160))
	base.MemoryCopy(m, L, ax, i(160))
	base.MemoryCopy(m, ax, F, i(160))
	b8 = Fn32788(m, l2, L, K)
	c = m.M
	if b8 == 0 {
		goto l
	}
	base.MemoryCopy(m, F, K, i(160))
	base.MemoryCopy(m, K, L, i(160))
	base.MemoryCopy(m, L, F, i(160))
	b9 = Fn32788(m, l2, K, a)
	c = m.M
	if b9 == 0 {
		goto l
	}
	base.MemoryCopy(m, F, a, i(160))
	base.MemoryCopy(m, a, K, i(160))
	base.MemoryCopy(m, K, F, i(160))
l:
	m.G0 = F + 160
	goto a
z:
	a8 = 160
	k = a + a8
	E = e + -160
	b1 = m.G0
	l = b1 - a8
	m.G0 = l
	b2 = Fn32788(m, l2, k, a)
	c = m.M
	a9 = Fn32788(m, l2, E, k)
	c = m.M
	if b2 != 0 {
		goto S
	}
	if a9 == 0 {
		goto d
	}
	base.MemoryCopy(m, l, k, i(160))
	base.MemoryCopy(m, k, E, i(160))
	base.MemoryCopy(m, E, l, i(160))
	b3 = Fn32788(m, l2, k, a)
	c = m.M
	if b3 == 0 {
		goto d
	}
	base.MemoryCopy(m, l, a, i(160))
	base.MemoryCopy(m, a, k, i(160))
	base.MemoryCopy(m, k, l, i(160))
d:
	m.G0 = l + 160
	goto a
y:
	av = e + -160
	a6 = e + -124
	a7 = a + 36
	bY = Fn29683(m, a6, a7)
	c = m.M
	if bY == 0 {
		goto T
	}
	aw = 1
o:
	if aw == 0 {
		goto a
	}
	base.MemoryCopy(m, y, a, i(160))
	base.MemoryCopy(m, a, av, i(160))
	base.MemoryCopy(m, av, y, i(160))
	goto a
T:
	bZ = Fn29684(m, a6, a7)
	c = m.M
	if bZ == 0 {
		aw = 0
		goto o
	}
	b0 = Fn32798(m, av, a)
	c = m.M
	aw = b0
	goto o
S:
	if a9 != 0 {
		base.MemoryCopy(m, l, a, i(160))
		base.MemoryCopy(m, a, E, i(160))
		base.MemoryCopy(m, E, l, i(160))
		goto d
	}
	base.MemoryCopy(m, l, a, i(160))
	base.MemoryCopy(m, a, k, i(160))
	base.MemoryCopy(m, k, l, i(160))
	b4 = Fn32788(m, l2, E, k)
	c = m.M
	if b4 == 0 {
		goto d
	}
	base.MemoryCopy(m, l, k, i(160))
	base.MemoryCopy(m, k, E, i(160))
	base.MemoryCopy(m, E, l, i(160))
	goto d
C:
	if ai != 1 {
		goto U
	}
	if a == e {
		goto V
	}
	cl = Fn32799(m, a, e, e, l2)
	c = m.M
V:
	goto a
D:
	ci = m.G0
	ac = ci - 160
	m.G0 = ac
	if a == e {
		goto p
	}
	aB = a
	aC = a + -160
W:
	al = aB + 160
	if al == e {
		goto p
	}
	cj = Fn32788(m, l2, al, aB)
	c = m.M
	if cj == 0 {
		goto X
	}
	base.MemoryCopy(m, ac, al, i(160))
	V = aC
Y:
	bh = 160
	base.MemoryCopy(m, V+320, V+bh, bh)
	ck = Fn32788(m, l2, ac, V)
	c = m.M
	if ck != 0 {
		V = V + -160
		goto Y
	}
	bW = 160
	base.MemoryCopy(m, V+bW, ac, bW)
X:
	aB = al
	aC = aC + 160
	goto W
m:
	m.G0 = ab + 160
	goto a
Z:
	bg = bf + 160
	goto I
H:
	be = ak + -160
	bf = be + a
	ch = Fn32788(m, l2, ab, bf)
	c = m.M
	if ch != 0 {
		ak = be
		goto G
	}
	goto Z
p:
	m.G0 = ac + 160
	goto a
U:
	d = a + i(u(a5)>>1)*160
	if u(au) < 20481 {
		goto aa
	}
	cm = m.G0
	n = cm - 160
	m.G0 = n
	cn = Fn32788(m, l2, d, a)
	c = m.M
	bi = Fn32788(m, l2, j, d)
	c = m.M
	if cn != 0 {
		goto ab
	}
	if bi == 0 {
		goto e
	}
	base.MemoryCopy(m, n, d, i(160))
	base.MemoryCopy(m, d, j, i(160))
	base.MemoryCopy(m, j, n, i(160))
	co = Fn32788(m, l2, d, a)
	c = m.M
	if co == 0 {
		goto e
	}
	base.MemoryCopy(m, n, a, i(160))
	base.MemoryCopy(m, a, d, i(160))
	base.MemoryCopy(m, d, n, i(160))
e:
	m.G0 = n + 160
	bj = 160
	G = a + bj
	f = d + -160
	cq = m.G0
	o = cq - bj
	m.G0 = o
	cr = Fn32788(m, l2, f, G)
	c = m.M
	bk = Fn32788(m, l2, D, f)
	c = m.M
	if cr != 0 {
		goto ac
	}
	if bk == 0 {
		goto f
	}
	base.MemoryCopy(m, o, f, i(160))
	base.MemoryCopy(m, f, D, i(160))
	base.MemoryCopy(m, D, o, i(160))
	cs = Fn32788(m, l2, f, G)
	c = m.M
	if cs == 0 {
		goto f
	}
	base.MemoryCopy(m, o, G, i(160))
	base.MemoryCopy(m, G, f, i(160))
	base.MemoryCopy(m, f, o, i(160))
f:
	m.G0 = o + 160
	H = a + 320
	bl = 160
	g = d + bl
	cu = m.G0
	q = cu - bl
	m.G0 = q
	cv = Fn32788(m, l2, g, H)
	c = m.M
	bm = Fn32788(m, l2, C, g)
	c = m.M
	if cv != 0 {
		goto ad
	}
	if bm == 0 {
		goto g
	}
	base.MemoryCopy(m, q, g, i(160))
	base.MemoryCopy(m, g, C, i(160))
	base.MemoryCopy(m, C, q, i(160))
	cw = Fn32788(m, l2, g, H)
	c = m.M
	if cw == 0 {
		goto g
	}
	base.MemoryCopy(m, q, H, i(160))
	base.MemoryCopy(m, H, g, i(160))
	base.MemoryCopy(m, g, q, i(160))
g:
	m.G0 = q + 160
	cy = m.G0
	r = cy - 160
	m.G0 = r
	cz = Fn32788(m, l2, d, f)
	c = m.M
	bn = Fn32788(m, l2, g, d)
	c = m.M
	if cz != 0 {
		goto ae
	}
	if bn == 0 {
		goto h
	}
	base.MemoryCopy(m, r, d, i(160))
	base.MemoryCopy(m, d, g, i(160))
	base.MemoryCopy(m, g, r, i(160))
	cA = Fn32788(m, l2, d, f)
	c = m.M
	if cA == 0 {
		goto h
	}
	base.MemoryCopy(m, r, f, i(160))
	base.MemoryCopy(m, f, d, i(160))
	base.MemoryCopy(m, d, r, i(160))
h:
	m.G0 = r + 160
	base.MemoryCopy(m, y, a, i(160))
	base.MemoryCopy(m, a, d, i(160))
	base.MemoryCopy(m, d, y, i(160))
af:
	bp = aa & 1
	if bp != 0 {
		goto q
	}
	bq = a + -124
	br = a + 36
	cG = Fn29683(m, bq, br)
	c = m.M
	if cG == 0 {
		goto ag
	}
	aD = 1
r:
	if aD != 0 {
		goto q
	}
	cJ = m.G0
	t = cJ - 320
	m.G0 = t
	base.MemoryCopy(m, t, a, i(160))
	cK = Fn32788(m, l2, t, e+-160)
	c = m.M
	if cK != 0 {
		goto ah
	}
	W = a + 160
ai:
	if u(e) <= u(W) {
		am = W
		goto s
	}
	cL = Fn32788(m, l2, t, W)
	c = m.M
	if cL == 0 {
		W = W + 160
		goto ai
	}
	am = W
s:
	if u(e) <= u(am) {
		bu = e
		goto aj
	}
	bt = e
ak:
	aF = bt + -160
	cN = Fn32788(m, l2, t, aF)
	c = m.M
	if cN != 0 {
		bt = aF
		goto ak
	}
	bu = aF
aj:
	ad = bu
	Q = am
al:
	if u(ad) <= u(Q) {
		goto am
	}
	bv = 160
	base.MemoryCopy(m, t+bv, Q, bv)
	base.MemoryCopy(m, Q, ad, i(160))
	bw = 160
	base.MemoryCopy(m, ad, t+bw, bw)
	bx = Q
an:
	aG = bx + 160
	cO = Fn32788(m, l2, t, aG)
	c = m.M
	if cO == 0 {
		bx = aG
		goto an
	}
	by = ad
ao:
	aH = by + -160
	cP = Fn32788(m, l2, t, aH)
	c = m.M
	if cP != 0 {
		by = aH
		goto ao
	}
	ad = aH
	Q = aG
	goto al
aa:
	cC = m.G0
	s = cC - 160
	m.G0 = s
	cD = Fn32788(m, l2, a, d)
	c = m.M
	bo = Fn32788(m, l2, j, a)
	c = m.M
	if cD != 0 {
		goto ap
	}
	if bo == 0 {
		goto i
	}
	base.MemoryCopy(m, s, a, i(160))
	base.MemoryCopy(m, a, j, i(160))
	base.MemoryCopy(m, j, s, i(160))
	cE = Fn32788(m, l2, a, d)
	c = m.M
	if cE == 0 {
		goto i
	}
	base.MemoryCopy(m, s, d, i(160))
	base.MemoryCopy(m, d, a, i(160))
	base.MemoryCopy(m, a, s, i(160))
i:
	m.G0 = s + 160
	goto af
ab:
	if bi != 0 {
		base.MemoryCopy(m, n, a, i(160))
		base.MemoryCopy(m, a, j, i(160))
		base.MemoryCopy(m, j, n, i(160))
		goto e
	}
	base.MemoryCopy(m, n, a, i(160))
	base.MemoryCopy(m, a, d, i(160))
	base.MemoryCopy(m, d, n, i(160))
	cp = Fn32788(m, l2, j, d)
	c = m.M
	if cp == 0 {
		goto e
	}
	base.MemoryCopy(m, n, d, i(160))
	base.MemoryCopy(m, d, j, i(160))
	base.MemoryCopy(m, j, n, i(160))
	goto e
ac:
	if bk != 0 {
		base.MemoryCopy(m, o, G, i(160))
		base.MemoryCopy(m, G, D, i(160))
		base.MemoryCopy(m, D, o, i(160))
		goto f
	}
	base.MemoryCopy(m, o, G, i(160))
	base.MemoryCopy(m, G, f, i(160))
	base.MemoryCopy(m, f, o, i(160))
	ct = Fn32788(m, l2, D, f)
	c = m.M
	if ct == 0 {
		goto f
	}
	base.MemoryCopy(m, o, f, i(160))
	base.MemoryCopy(m, f, D, i(160))
	base.MemoryCopy(m, D, o, i(160))
	goto f
ad:
	if bm != 0 {
		base.MemoryCopy(m, q, H, i(160))
		base.MemoryCopy(m, H, C, i(160))
		base.MemoryCopy(m, C, q, i(160))
		goto g
	}
	base.MemoryCopy(m, q, H, i(160))
	base.MemoryCopy(m, H, g, i(160))
	base.MemoryCopy(m, g, q, i(160))
	cx = Fn32788(m, l2, C, g)
	c = m.M
	if cx == 0 {
		goto g
	}
	base.MemoryCopy(m, q, g, i(160))
	base.MemoryCopy(m, g, C, i(160))
	base.MemoryCopy(m, C, q, i(160))
	goto g
ae:
	if bn != 0 {
		base.MemoryCopy(m, r, f, i(160))
		base.MemoryCopy(m, f, g, i(160))
		base.MemoryCopy(m, g, r, i(160))
		goto h
	}
	base.MemoryCopy(m, r, f, i(160))
	base.MemoryCopy(m, f, d, i(160))
	base.MemoryCopy(m, d, r, i(160))
	cB = Fn32788(m, l2, g, d)
	c = m.M
	if cB == 0 {
		goto h
	}
	base.MemoryCopy(m, r, d, i(160))
	base.MemoryCopy(m, d, g, i(160))
	base.MemoryCopy(m, g, r, i(160))
	goto h
ap:
	if bo != 0 {
		base.MemoryCopy(m, s, d, i(160))
		base.MemoryCopy(m, d, j, i(160))
		base.MemoryCopy(m, j, s, i(160))
		goto i
	}
	base.MemoryCopy(m, s, d, i(160))
	base.MemoryCopy(m, d, a, i(160))
	base.MemoryCopy(m, a, s, i(160))
	cF = Fn32788(m, l2, j, a)
	c = m.M
	if cF == 0 {
		goto i
	}
	base.MemoryCopy(m, s, a, i(160))
	base.MemoryCopy(m, a, j, i(160))
	base.MemoryCopy(m, j, s, i(160))
	goto i
q:
	goto K
ag:
	cH = Fn29684(m, bq, br)
	c = m.M
	if cH == 0 {
		aD = 0
		goto r
	}
	cI = Fn32798(m, a+-160, a)
	c = m.M
	aD = cI
	goto r
aq:
	a = Q
	aa = 0
	ai = ai + 1
	goto x
ah:
	bs = a
ar:
	aE = bs + 160
	cM = Fn32788(m, l2, t, aE)
	c = m.M
	if cM == 0 {
		bs = aE
		goto ar
	}
	am = aE
	goto s
am:
	aI = Q + -160
	if a == aI {
		goto as
	}
	base.MemoryCopy(m, a, aI, i(160))
as:
	base.MemoryCopy(m, aI, t, i(160))
	m.G0 = t + 320
	goto aq
at:
	ar = 0 - ai
	h = *I(p.Add(c, u(y)))
	cW = i(*B(p.Add(c, v(u(y))+4)))
	if cW != 1 {
		goto t
	}
	cX = m.G0
	bF = 160
	R = cX - bF
	m.G0 = R
	Y = 1
	cY = base.I32_div_s(h-a, bF)
	switch cY {
	case 0, 1:
		A = Y
		goto b
	case 2:
		goto au
	case 3:
		goto av
	case 4:
		goto aw
	case 5:
		goto ax
	default:
	}
	bG = a + 320
	c0 = Fn32789(m, a, a+160, bG, l2)
	c = m.M
	bH = 0
	aP = bG
	aQ = a + 480
	aS = bH
	aU = bH
	bI = aP
	S = aQ
	aR = aS
	aT = aU
ay:
	if S == h {
		A = 1
		goto b
	}
	c1 = Fn32788(m, l2, S, bI)
	c = m.M
	if c1 == 0 {
		bM = aT
		goto u
	}
	base.MemoryCopy(m, R, S, i(160))
	as = aR
az:
	aV = a + as
	base.MemoryCopy(m, aV+480, aV+320, i(160))
	if as != -320 {
		goto aA
	}
	bK = a
aB:
	base.MemoryCopy(m, bK, R, i(160))
	bL = aT + 1
	if bL != 8 {
		bM = bL
		goto u
	}
	A = base.B2i32(S+160 == h)
b:
	m.G0 = R + 160
	aW = 160
	w = h + aW
	c4 = m.G0
	T = c4 - aW
	m.G0 = T
	Z = 1
	c5 = base.I32_div_s(e-w, aW)
	switch c5 {
	case 0, 1:
		J = Z
		goto c
	case 2:
		goto aC
	case 3:
		goto aD
	case 4:
		goto aE
	case 5:
		goto aF
	default:
	}
	bO = h + 480
	c7 = Fn32789(m, w, h+320, bO, l2)
	c = m.M
	bP = 0
	aY = bO
	aZ = h + 640
	a1 = bP
	a3 = bP
	bQ = aY
	U = aZ
	a0 = a1
	a2 = a3
aG:
	if U == e {
		J = 1
		goto c
	}
	c8 = Fn32788(m, l2, U, bQ)
	c = m.M
	if c8 == 0 {
		bU = a2
		goto v
	}
	base.MemoryCopy(m, T, U, i(160))
	at = a0
aH:
	a4 = w + at
	base.MemoryCopy(m, a4+480, a4+320, i(160))
	if at != -320 {
		goto aI
	}
	bS = w
aJ:
	base.MemoryCopy(m, bS, T, i(160))
	bT = a2 + 1
	if bT != 8 {
		bU = bT
		goto v
	}
	J = base.B2i32(U+160 == e)
c:
	m.G0 = T + 160
	if J == 0 {
		goto aK
	}
	if A == 0 {
		af = a
		e = h
		ag = ar
		ah = aa
		goto k
	}
	goto a
M:
	ao = e
aL:
	if u(ao) <= u(an) {
		ap = ao
		goto n
	}
	aL = ao + -160
	cT = Fn32788(m, l2, aL, x)
	c = m.M
	if cT == 0 {
		ao = aL
		goto aL
	}
	ap = aL
	goto n
P:
	aq = X + -160
	if a == aq {
		goto aM
	}
	base.MemoryCopy(m, a, aq, i(160))
aM:
	base.MemoryCopy(m, aq, x, i(160))
	*B(p.Add(c, base.MemoryEA(m, v(u(y)), 4, 1))) = b(base.B2i32(u(ap) <= u(an)))
	*I(p.Add(c, u(y))) = aq
	m.G0 = x + 320
	goto at
t:
	Fn32787(m, a, h, l2, ar, bp)
	c = m.M
	af = h + 160
	ag = ar
	ah = 0
	goto k
av:
	c3 = Fn32789(m, a, a+160, h+-160, l2)
	c = m.M
	A = Y
	goto b
ax:
	Fn32791(m, a, a+160, a+320, a+480, h+-160, l2)
	c = m.M
	A = Y
	goto b
aw:
	Fn32790(m, a, a+160, a+320, h+-160, l2)
	c = m.M
	A = Y
	goto b
au:
	aO = h + -160
	cZ = Fn32788(m, l2, aO, a)
	c = m.M
	if cZ == 0 {
		A = Y
		goto b
	}
	base.MemoryCopy(m, R, a, i(160))
	base.MemoryCopy(m, a, aO, i(160))
	base.MemoryCopy(m, aO, R, i(160))
	A = Y
	goto b
u:
	bN = 160
	aP = S
	aQ = S + bN
	aS = aR + bN
	aU = bM
	bI = aP
	S = aQ
	aR = aS
	aT = aU
	goto ay
aN:
	bK = a + bJ + 480
	goto aB
aA:
	bJ = as + -160
	c2 = Fn32788(m, l2, R, aV+160)
	c = m.M
	if c2 != 0 {
		as = bJ
		goto az
	}
	goto aN
aK:
	if A == 0 {
		goto t
	}
	af = w
	ag = ar
	ah = aa
	goto k
aD:
	da = Fn32789(m, w, h+320, e+-160, l2)
	c = m.M
	J = Z
	goto c
aF:
	Fn32791(m, w, h+320, h+480, h+640, e+-160, l2)
	c = m.M
	J = Z
	goto c
aE:
	Fn32790(m, w, h+320, h+480, e+-160, l2)
	c = m.M
	J = Z
	goto c
aC:
	aX = e + -160
	c6 = Fn32788(m, l2, aX, w)
	c = m.M
	if c6 == 0 {
		J = Z
		goto c
	}
	base.MemoryCopy(m, T, w, i(160))
	base.MemoryCopy(m, w, aX, i(160))
	base.MemoryCopy(m, aX, T, i(160))
	J = Z
	goto c
v:
	bV = 160
	aY = U
	aZ = U + bV
	a1 = a0 + bV
	a3 = bU
	bQ = aY
	U = aZ
	a0 = a1
	a2 = a3
	goto aG
w:
	bS = w + bR + 480
	goto aJ
aI:
	bR = at + -160
	c9 = Fn32788(m, l2, T, a4+160)
	c = m.M
	if c9 != 0 {
		at = bR
		goto aH
	}
	goto w
	goto w
}
func Fn32820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	K = Fn33017(m, G, E)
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
	Fn33018(m, d+F, d, b+H, L, 1)
	a = m.M
	m.G0 = d + 32
	*I(p.Add(a, v(u(b))+64)) = 10843052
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
	aC = Fn32831(m, c, e, l, l0, l1, l6)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aa = g | aC
	ab = aa & 1
	aE = Fn32832(m, c, e, ab, l, l0, l1, l6)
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
	Fn32833(m, b+64, l0, b+40, aH, c, e, l6, l4, b+108)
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
	a5 = Fn30511(m, b+64)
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
	a2 = Fn30511(m, b+64)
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
	Fn32812(m, l0, b+40, aR+-1, l6, l4, b+64)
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
	aJ = Fn32834(m, c, e, ab, l, l0, l1, l6)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		f = aa
		goto b
	}
	Fn32813(m, b+64, c, l6)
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
func Fn33080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	K = Fn33017(m, G, E)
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
	Fn33018(m, d+F, d, b+H, L, 1)
	a = m.M
	m.G0 = d + 32
	*I(p.Add(a, v(u(b))+64)) = 10843052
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
	aC = Fn33083(m, c, e, l, l0, l1, l6)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aa = g | aC
	ab = aa & 1
	aE = Fn33084(m, c, e, ab, l, l0, l1, l6)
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
	Fn32833(m, b+64, l0, b+40, aH, c, e, l6, l4, b+108)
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
	a5 = Fn30511(m, b+64)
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
	a2 = Fn30511(m, b+64)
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
	Fn32812(m, l0, b+40, aR+-1, l6, l4, b+64)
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
	aJ = Fn33085(m, c, e, ab, l, l0, l1, l6)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		f = aa
		goto b
	}
	Fn32813(m, b+64, c, l6)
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
func Fn34096(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ao, b, x, ap, y, e, g, f, aq, ar, as, at, z, h, au, av i
	var aw, A, B, C, ax, k, ay, E, F, G, H, K, az, l, aA, L i
	var N, O, aB, n, aC, o, P, Q, R, S, T, aD, q, aE, U, V i
	var W, X, Y, aF, r, aG, Z i
	var aa j
	var aH, aI, aJ, aK, c, s, aL, aM, aN, aO, ab, ac, aP, t, aQ, ad d
	var ae, af, ag, aR, w, ah, ai, aj, ak, al, aS, aT, aU, aV, aW, aX d
	var aY, aZ, a0, a1, a2, a3, a4, a5, am, an, a6, a7, a8, a9, ba, bb d
	var bc, bd, be, bf d
	ao = m.G0
	b = ao - 96
	m.G0 = b
	aa = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8))) = aa
	*J(p.Add(a, v(u(b))+80)) = aa
	*I(p.Add(a, v(u(b))+72)) = 10841392
	x = b + 72
	ap = m.G0
	y = 16
	e = ap - y
	m.G0 = e
	aH = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = aH
	aI = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, u(e))) = aI
	Fn29842(m, e+8, e)
	a = m.M
	aJ = *D(p.Add(a, v(u(e))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8))) = aJ
	aK = *D(p.Add(a, u(e)))
	*D(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 8))) = aK
	m.G0 = e + y
	c = *D(p.Add(a, v(u(b))+88))
	s = *D(p.Add(a, v(u(b))+80))
	g = 0
	aL = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	if base.F64_ne(aL, d(1.7976931348623157e+308)) != 0 {
		f = g
		goto b
	}
	aM = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	if base.F64_ne(aM, d(1.7976931348623157e+308)) != 0 {
		f = g
		goto b
	}
	aN = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	if base.F64_ne(aN, d(-1.7976931348623157e+308)) != 0 {
		f = g
		goto b
	}
	aO = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	f = base.F64_eq(aO, d(-1.7976931348623157e+308))
b:
	if f == 0 {
		goto g
	}
	ab = *D(p.Add(a, v(u(b))+80))
	*D(p.Add(a, v(u(l0))+8)) = ab
	ac = *D(p.Add(a, v(u(b))+88))
	*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = ac
	*D(p.Add(a, v(u(l0))+32)) = ab
	*D(p.Add(a, v(u(l0))+16)) = ac
d:
	m.G0 = b + 96
	return
g:
	Fn34113(m, l0, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	*D(p.Add(a, v(u(b))+64)) = s
	*D(p.Add(a, v(u(b))+56)) = c
	aP = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, v(u(b))+48)) = aP
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, v(u(b))+40)) = t
	aQ = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*D(p.Add(a, v(u(b))+32)) = aQ
	ad = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	*D(p.Add(a, v(u(b))+24)) = ad
	ar = Fn34114(m, b+56)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto c
	}
	if ar == 0 {
		goto h
	}
	if base.F64_lt(t, c) != 0 {
		goto i
	}
	ae = c
j:
	*D(p.Add(a, v(u(l0))+16)) = ae
	w = ad
k:
	if base.F64_lt(c, w) != 0 {
		goto l
	}
	ah = c
m:
	*D(p.Add(a, v(u(l0))+40)) = ah
	goto d
c:
	return
e:
	ai = *D(p.Add(a, v(u(b))+40))
	if base.F64_lt(c, ai) != 0 {
		goto n
	}
	aj = ai
o:
	*D(p.Add(a, v(u(b))+40)) = aj
	ak = *D(p.Add(a, v(u(b))+24))
	if base.F64_lt(ak, c) != 0 {
		goto p
	}
	al = ak
q:
	*D(p.Add(a, v(u(b))+24)) = al
	A = b + 64
	B = b + 48
	C = 0
	ax = m.G0
	k = ax - 16
	m.G0 = k
	aS = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	aT = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8)))
	if base.F64_lt(aS, aT) == C {
		E = C
		goto r
	}
	ay = Fn29441(m, B, A, k+15)
	a = m.M
	E = ay ^ 1
r:
	m.G0 = k + 16
	if E == 0 {
		goto s
	}
	aU = *D(p.Add(a, v(u(b))+64))
	*D(p.Add(a, v(u(b))+16)) = base.F64_add(aU, d(6.283185307179586))
	F = b + 32
	G = 16
	H = b + G
	K = 0
	az = m.G0
	l = az - G
	m.G0 = l
	aV = *D(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	aW = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	if base.F64_lt(aV, aW) == K {
		L = K
		goto t
	}
	aA = Fn29441(m, H, F, l+15)
	a = m.M
	L = aA ^ 1
t:
	m.G0 = l + 16
	if L == 0 {
		goto a
	}
	aX = *D(p.Add(a, v(u(b))+48))
	aY = *D(p.Add(a, v(u(b))+64))
	*D(p.Add(a, v(u(b))+8)) = base.F64_sub(aX, aY)
	aZ = *D(p.Add(a, v(u(b))+16))
	a0 = *D(p.Add(a, v(u(b))+32))
	*D(p.Add(a, u(b))) = base.F64_sub(aZ, a0)
	N = b + 8
	O = 0
	aB = m.G0
	n = aB - 16
	m.G0 = n
	a1 = *D(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
	a2 = *D(p.Add(a, u(b)))
	if base.F64_lt(a1, a2) == O {
		o = O
		goto u
	}
	aC = Fn29441(m, b, N, n+15)
	a = m.M
	o = aC ^ 1
u:
	m.G0 = n + 16
	if o != 0 {
		goto v
	}
	P = b + 32
w:
	if o != 0 {
		goto x
	}
	Q = b + 16
y:
	a3 = *D(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = a3
a:
	bc = *D(p.Add(a, v(u(b))+48))
	*D(p.Add(a, v(u(l0))+8)) = bc
	bd = *D(p.Add(a, v(u(b))+40))
	*D(p.Add(a, v(u(l0))+16)) = bd
	be = *D(p.Add(a, v(u(b))+32))
	*D(p.Add(a, v(u(l0))+32)) = be
	bf = *D(p.Add(a, v(u(b))+24))
	*D(p.Add(a, v(u(l0))+40)) = bf
	goto d
h:
	at = m.G0
	z = 16
	h = at - z
	m.G0 = h
	au = Fn29441(m, b+40, b+24, h+15)
	a = m.M
	m.G0 = h + z
	if au == 0 {
		goto e
	}
	av = Fn34114(m, b+40)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto c
	}
	if av == 0 {
		goto e
	}
	*D(p.Add(a, v(u(l0))+8)) = s
	*D(p.Add(a, v(u(l0))+32)) = s
	af = *D(p.Add(a, v(u(b))+40))
	if base.F64_lt(af, c) != 0 {
		goto z
	}
	ag = c
A:
	*D(p.Add(a, v(u(l0))+16)) = ag
	aR = *D(p.Add(a, v(u(b))+24))
	w = aR
	goto k
i:
	ae = t
	goto j
z:
	ag = af
	goto A
l:
	ah = w
	goto m
n:
	aj = c
	goto o
p:
	al = c
	goto q
s:
	R = b + 32
	S = b + 64
	T = 0
	aD = m.G0
	q = aD - 16
	m.G0 = q
	a4 = *D(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8)))
	a5 = *D(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8)))
	if base.F64_lt(a4, a5) == T {
		U = T
		goto B
	}
	aE = Fn29441(m, S, R, q+15)
	a = m.M
	U = aE ^ 1
B:
	m.G0 = q + 16
	if U == 0 {
		goto a
	}
	am = *D(p.Add(a, v(u(b))+48))
	if base.F64_lt(am, d(0)) == 0 {
		goto f
	}
	an = *D(p.Add(a, v(u(b))+64))
	a6 = *D(p.Add(a, v(u(b))+32))
	*D(p.Add(a, v(u(b))+16)) = base.F64_sub(an, a6)
	*D(p.Add(a, v(u(b))+8)) = base.F64_add(am, base.F64_sub(d(6.283185307179586), an))
	V = b + 8
	W = 16
	X = b + W
	Y = 0
	aF = m.G0
	r = aF - W
	m.G0 = r
	a7 = *D(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8)))
	a8 = *D(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8)))
	if base.F64_lt(a7, a8) == Y {
		Z = Y
		goto C
	}
	aG = Fn29441(m, X, V, r+15)
	a = m.M
	Z = aG ^ 1
C:
	m.G0 = r + 16
	if Z == 0 {
		goto f
	}
	a9 = *D(p.Add(a, v(u(b))+64))
	*D(p.Add(a, v(u(b))+48)) = a9
	ba = *D(p.Add(a, v(u(b))+32))
	*D(p.Add(a, v(u(b))+32)) = base.F64_add(ba, d(6.283185307179586))
	goto a
v:
	P = b + 48
	goto w
x:
	Q = b + 64
	goto y
f:
	bb = *D(p.Add(a, v(u(b))+64))
	*D(p.Add(a, v(u(b))+32)) = bb
	goto a
}
func Fn34286(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ao, b, x, ap, y, e, g, f, aq, ar, as, at, z, h, au, av i
	var aw, A, B, C, ax, k, ay, E, F, G, H, K, az, l, aA, L i
	var N, O, aB, n, aC, o, P, Q, R, S, T, aD, q, aE, U, V i
	var W, X, Y, aF, r, aG, Z i
	var aa j
	var aH, aI, aJ, aK, c, s, aL, aM, aN, aO, ab, ac, aP, t, aQ, ad d
	var ae, af, ag, aR, w, ah, ai, aj, ak, al, aS, aT, aU, aV, aW, aX d
	var aY, aZ, a0, a1, a2, a3, a4, a5, am, an, a6, a7, a8, a9, ba, bb d
	var bc, bd, be, bf d
	ao = m.G0
	b = ao - 96
	m.G0 = b
	aa = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8))) = aa
	*J(p.Add(a, v(u(b))+80)) = aa
	*I(p.Add(a, v(u(b))+72)) = 10841392
	x = b + 72
	ap = m.G0
	y = 16
	e = ap - y
	m.G0 = e
	aH = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = aH
	aI = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, u(e))) = aI
	Fn29842(m, e+8, e)
	a = m.M
	aJ = *D(p.Add(a, v(u(e))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8))) = aJ
	aK = *D(p.Add(a, u(e)))
	*D(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 8))) = aK
	m.G0 = e + y
	c = *D(p.Add(a, v(u(b))+88))
	s = *D(p.Add(a, v(u(b))+80))
	g = 0
	aL = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	if base.F64_ne(aL, d(1.7976931348623157e+308)) != 0 {
		f = g
		goto b
	}
	aM = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	if base.F64_ne(aM, d(1.7976931348623157e+308)) != 0 {
		f = g
		goto b
	}
	aN = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	if base.F64_ne(aN, d(-1.7976931348623157e+308)) != 0 {
		f = g
		goto b
	}
	aO = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	f = base.F64_eq(aO, d(-1.7976931348623157e+308))
b:
	if f == 0 {
		goto g
	}
	ab = *D(p.Add(a, v(u(b))+80))
	*D(p.Add(a, u(l0))) = ab
	ac = *D(p.Add(a, v(u(b))+88))
	*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = ac
	*D(p.Add(a, v(u(l0))+16)) = ab
	*D(p.Add(a, v(u(l0))+8)) = ac
d:
	m.G0 = b + 96
	return
g:
	Fn29892(m, l0, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	*D(p.Add(a, v(u(b))+64)) = s
	*D(p.Add(a, v(u(b))+56)) = c
	aP = *D(p.Add(a, u(l0)))
	*D(p.Add(a, v(u(b))+48)) = aP
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, v(u(b))+40)) = t
	aQ = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, v(u(b))+32)) = aQ
	ad = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	*D(p.Add(a, v(u(b))+24)) = ad
	ar = Fn34114(m, b+56)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto c
	}
	if ar == 0 {
		goto h
	}
	if base.F64_lt(t, c) != 0 {
		goto i
	}
	ae = c
j:
	*D(p.Add(a, v(u(l0))+8)) = ae
	w = ad
k:
	if base.F64_lt(c, w) != 0 {
		goto l
	}
	ah = c
m:
	*D(p.Add(a, v(u(l0))+24)) = ah
	goto d
c:
	return
e:
	ai = *D(p.Add(a, v(u(b))+40))
	if base.F64_lt(c, ai) != 0 {
		goto n
	}
	aj = ai
o:
	*D(p.Add(a, v(u(b))+40)) = aj
	ak = *D(p.Add(a, v(u(b))+24))
	if base.F64_lt(ak, c) != 0 {
		goto p
	}
	al = ak
q:
	*D(p.Add(a, v(u(b))+24)) = al
	A = b + 64
	B = b + 48
	C = 0
	ax = m.G0
	k = ax - 16
	m.G0 = k
	aS = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	aT = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8)))
	if base.F64_lt(aS, aT) == C {
		E = C
		goto r
	}
	ay = Fn29441(m, B, A, k+15)
	a = m.M
	E = ay ^ 1
r:
	m.G0 = k + 16
	if E == 0 {
		goto s
	}
	aU = *D(p.Add(a, v(u(b))+64))
	*D(p.Add(a, v(u(b))+16)) = base.F64_add(aU, d(6.283185307179586))
	F = b + 32
	G = 16
	H = b + G
	K = 0
	az = m.G0
	l = az - G
	m.G0 = l
	aV = *D(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	aW = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	if base.F64_lt(aV, aW) == K {
		L = K
		goto t
	}
	aA = Fn29441(m, H, F, l+15)
	a = m.M
	L = aA ^ 1
t:
	m.G0 = l + 16
	if L == 0 {
		goto a
	}
	aX = *D(p.Add(a, v(u(b))+48))
	aY = *D(p.Add(a, v(u(b))+64))
	*D(p.Add(a, v(u(b))+8)) = base.F64_sub(aX, aY)
	aZ = *D(p.Add(a, v(u(b))+16))
	a0 = *D(p.Add(a, v(u(b))+32))
	*D(p.Add(a, u(b))) = base.F64_sub(aZ, a0)
	N = b + 8
	O = 0
	aB = m.G0
	n = aB - 16
	m.G0 = n
	a1 = *D(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
	a2 = *D(p.Add(a, u(b)))
	if base.F64_lt(a1, a2) == O {
		o = O
		goto u
	}
	aC = Fn29441(m, b, N, n+15)
	a = m.M
	o = aC ^ 1
u:
	m.G0 = n + 16
	if o != 0 {
		goto v
	}
	P = b + 32
w:
	if o != 0 {
		goto x
	}
	Q = b + 16
y:
	a3 = *D(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = a3
a:
	bc = *D(p.Add(a, v(u(b))+48))
	*D(p.Add(a, u(l0))) = bc
	bd = *D(p.Add(a, v(u(b))+40))
	*D(p.Add(a, v(u(l0))+8)) = bd
	be = *D(p.Add(a, v(u(b))+32))
	*D(p.Add(a, v(u(l0))+16)) = be
	bf = *D(p.Add(a, v(u(b))+24))
	*D(p.Add(a, v(u(l0))+24)) = bf
	goto d
h:
	at = m.G0
	z = 16
	h = at - z
	m.G0 = h
	au = Fn29441(m, b+40, b+24, h+15)
	a = m.M
	m.G0 = h + z
	if au == 0 {
		goto e
	}
	av = Fn34114(m, b+40)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto c
	}
	if av == 0 {
		goto e
	}
	*D(p.Add(a, u(l0))) = s
	*D(p.Add(a, v(u(l0))+16)) = s
	af = *D(p.Add(a, v(u(b))+40))
	if base.F64_lt(af, c) != 0 {
		goto z
	}
	ag = c
A:
	*D(p.Add(a, v(u(l0))+8)) = ag
	aR = *D(p.Add(a, v(u(b))+24))
	w = aR
	goto k
i:
	ae = t
	goto j
z:
	ag = af
	goto A
l:
	ah = w
	goto m
n:
	aj = c
	goto o
p:
	al = c
	goto q
s:
	R = b + 32
	S = b + 64
	T = 0
	aD = m.G0
	q = aD - 16
	m.G0 = q
	a4 = *D(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8)))
	a5 = *D(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8)))
	if base.F64_lt(a4, a5) == T {
		U = T
		goto B
	}
	aE = Fn29441(m, S, R, q+15)
	a = m.M
	U = aE ^ 1
B:
	m.G0 = q + 16
	if U == 0 {
		goto a
	}
	am = *D(p.Add(a, v(u(b))+48))
	if base.F64_lt(am, d(0)) == 0 {
		goto f
	}
	an = *D(p.Add(a, v(u(b))+64))
	a6 = *D(p.Add(a, v(u(b))+32))
	*D(p.Add(a, v(u(b))+16)) = base.F64_sub(an, a6)
	*D(p.Add(a, v(u(b))+8)) = base.F64_add(am, base.F64_sub(d(6.283185307179586), an))
	V = b + 8
	W = 16
	X = b + W
	Y = 0
	aF = m.G0
	r = aF - W
	m.G0 = r
	a7 = *D(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8)))
	a8 = *D(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8)))
	if base.F64_lt(a7, a8) == Y {
		Z = Y
		goto C
	}
	aG = Fn29441(m, X, V, r+15)
	a = m.M
	Z = aG ^ 1
C:
	m.G0 = r + 16
	if Z == 0 {
		goto f
	}
	a9 = *D(p.Add(a, v(u(b))+64))
	*D(p.Add(a, v(u(b))+48)) = a9
	ba = *D(p.Add(a, v(u(b))+32))
	*D(p.Add(a, v(u(b))+32)) = base.F64_add(ba, d(6.283185307179586))
	goto a
v:
	P = b + 48
	goto w
x:
	Q = b + 64
	goto y
f:
	bb = *D(p.Add(a, v(u(b))+64))
	*D(p.Add(a, v(u(b))+32)) = bb
	goto a
}
func Fn34765(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, w, b, x, d, y, z, f, c, A, B, C, D, e, E, h i
	var F, G, k, H, K, L, N, l, O, P, Q, R, n, S, T, U i
	var V, o, W, X, Y, Z, q, aa, ab, ac, ad, r, ae, af, ag, ah i
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, s, g i
	var aw, ax, ay, az, aA, aB, aC, aD, aE j
	_, _, _, _, _, _, _ = F, ai, ak, am, ao, aq, as
	t = 0
	w = m.G0
	b = w - 16
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = 0
	*I(p.Add(a, v(u(l0))+4)) = t
	*I(p.Add(a, u(l0))) = 10842616
	x = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = x
	d = l0 + 4
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	z = *I(p.Add(a, v(u(l1))+4))
	f = z
c:
	if f == y {
		goto d
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4)))
	C = m.T0[B].(func(*base.Module, i) i)(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	switch C + -1 {
	case 0:
		goto e
	case 1:
		goto f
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
	default:
	}
b:
	f = f + 4
	goto c
a:
	au = i(m.ExcTag)
	aE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	av = m.G0
	s = 16
	g = av - s
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = d
	Fn34769(m, g+12)
	a = m.M
	m.G0 = g + s
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(aE)
		m.ExcPending = 1
	}
	return 0
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = K
	as = Fn34766(m, d, b+12)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = P
	aq = Fn34766(m, d, b+12)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = T
	ao = Fn34766(m, d, b+12)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = X
	am = Fn34766(m, d, b+12)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = ab
	ak = Fn34766(m, d, b+12)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = af
	ai = Fn34766(m, d, b+12)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
d:
	m.G0 = b + 16
	return l0
j:
	r = Fn9012(m, 20)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn30435(m, r, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto r
	}
	goto q
i:
	q = Fn9012(m, 20)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = Fn30685(m, q, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto s
	}
	goto p
h:
	o = Fn9012(m, 20)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn34767(m, o, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto t
	}
	goto o
k:
	n = Fn9012(m, 20)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = Fn34765(m, n, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto u
	}
	goto n
g:
	l = Fn9012(m, 44)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn30455(m, l, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto v
	}
	goto m
f:
	k = Fn9012(m, 20)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn30459(m, k, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto w
	}
	goto l
e:
	e = Fn9012(m, 24)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 10842776
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = aw
	h = 16
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(c+h)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+h)), 0, 8))) = ax
	*I(p.Add(a, u(e))) = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e
	F = Fn34766(m, d, b+12)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
w:
	N = i(m.ExcTag)
	ay = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, k, 20)
	a = m.M
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(ay)
		m.ExcPending = 1
	}
	goto a
v:
	R = i(m.ExcTag)
	az = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, l, 44)
	a = m.M
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(az)
		m.ExcPending = 1
	}
	goto a
u:
	V = i(m.ExcTag)
	aA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, n, 20)
	a = m.M
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(aA)
		m.ExcPending = 1
	}
	goto a
t:
	Z = i(m.ExcTag)
	aB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, o, 20)
	a = m.M
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(aB)
		m.ExcPending = 1
	}
	goto a
s:
	ad = i(m.ExcTag)
	aC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, q, 20)
	a = m.M
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(aC)
		m.ExcPending = 1
	}
	goto a
r:
	ah = i(m.ExcTag)
	aD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, r, 20)
	a = m.M
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(aD)
		m.ExcPending = 1
	}
	goto a
}
func Fn34783(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, w, b, x, d, y, z, f, c, A, B, C, D, e, E, h i
	var F, G, k, H, K, L, N, l, O, P, Q, R, n, S, T, U i
	var V, o, W, X, Y, Z, q, aa, ab, ac, ad, r, ae, af, ag, ah i
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, s, g i
	var aw, ax, ay, az, aA, aB, aC, aD, aE j
	_, _, _, _, _, _, _ = F, ai, ak, am, ao, aq, as
	t = 0
	w = m.G0
	b = w - 16
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = 0
	*I(p.Add(a, v(u(l0))+4)) = t
	*I(p.Add(a, u(l0))) = 10842696
	x = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = x
	d = l0 + 4
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	z = *I(p.Add(a, v(u(l1))+4))
	f = z
c:
	if f == y {
		goto d
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4)))
	C = m.T0[B].(func(*base.Module, i) i)(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	switch C + -1 {
	case 0:
		goto e
	case 1:
		goto f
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
	default:
	}
b:
	f = f + 4
	goto c
a:
	au = i(m.ExcTag)
	aE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	av = m.G0
	s = 16
	g = av - s
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = d
	Fn34769(m, g+12)
	a = m.M
	m.G0 = g + s
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(aE)
		m.ExcPending = 1
	}
	return 0
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = K
	as = Fn34766(m, d, b+12)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = P
	aq = Fn34766(m, d, b+12)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = T
	ao = Fn34766(m, d, b+12)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = X
	am = Fn34766(m, d, b+12)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = ab
	ak = Fn34766(m, d, b+12)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = af
	ai = Fn34766(m, d, b+12)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
d:
	m.G0 = b + 16
	return l0
j:
	r = Fn9012(m, 20)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn30438(m, r, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto r
	}
	goto q
i:
	q = Fn9012(m, 20)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = Fn30686(m, q, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto s
	}
	goto p
h:
	o = Fn9012(m, 20)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn34784(m, o, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto t
	}
	goto o
k:
	n = Fn9012(m, 20)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = Fn34783(m, n, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto u
	}
	goto n
g:
	l = Fn9012(m, 44)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn30508(m, l, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto v
	}
	goto m
f:
	k = Fn9012(m, 20)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn30512(m, k, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto w
	}
	goto l
e:
	e = Fn9012(m, 24)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 10842776
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = aw
	h = 16
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(c+h)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+h)), 0, 8))) = ax
	*I(p.Add(a, u(e))) = 10841392
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e
	F = Fn34766(m, d, b+12)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
w:
	N = i(m.ExcTag)
	ay = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, k, 20)
	a = m.M
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(ay)
		m.ExcPending = 1
	}
	goto a
v:
	R = i(m.ExcTag)
	az = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, l, 44)
	a = m.M
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(az)
		m.ExcPending = 1
	}
	goto a
u:
	V = i(m.ExcTag)
	aA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, n, 20)
	a = m.M
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(aA)
		m.ExcPending = 1
	}
	goto a
t:
	Z = i(m.ExcTag)
	aB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, o, 20)
	a = m.M
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(aB)
		m.ExcPending = 1
	}
	goto a
s:
	ad = i(m.ExcTag)
	aC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, q, 20)
	a = m.M
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(aC)
		m.ExcPending = 1
	}
	goto a
r:
	ah = i(m.ExcTag)
	aD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, r, 20)
	a = m.M
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(aD)
		m.ExcPending = 1
	}
	goto a
}
func Fn35392(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	ak = base.I32_div_s(l2-l1, i(-24))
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
	aZ = *D(p.Add(a, base.MemoryEA(m, v(u(l1+-8)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 8))) = aZ
	a0 = *D(p.Add(a, base.MemoryEA(m, v(u(l1+-16)), 0, 8)))
	*D(p.Add(a, v(u(c))+120)) = a0
	f = c + 160
	an = base.I32_div_s(am-al, i(88))
	F = 1
	l = l1 + -40
	o = F
	g = an
	t = 0
	q = F
f:
	if l+16 != l2 {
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
	*D(p.Add(a, v(u(c))+104)) = a1
	a2 = *D(p.Add(a, base.MemoryEA(m, v(u(l+8)), 0, 8)))
	*D(p.Add(a, v(u(c))+112)) = a2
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
	l = l + -24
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
func Fn36802(m *base.Module, l0 int32) int64 {
	a := m.M
	var y, K, c, L, z, N, O, k, P, Q, R, A, S, T, U, V i
	var W, X, r, e, Y, Z, aa, l, ab, ac, ad, ae, af, n, ag, ah i
	var ai, aj, s, ak, al, t, am, an, ao, ap, aq, ar, as, at, au, av i
	var C, aw, ax, ay, o, az, aA, aB, aC, f, aD, D, aE, aF, aG, aH i
	var g, aI, E, aJ, aK, aL, w, F, aM, aN, aO, h, aP, G, aQ i
	var x, H, aR, aS, aT, aU, d, q j
	_, _ = aA, aK
	y = 0
	x = 0
	K = m.G0
	c = K - 64
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 1))) = b(y)
	*I(p.Add(a, v(u(c))+56)) = y
	*I(p.Add(a, v(u(c))+52)) = 15060140
	*J(p.Add(a, v(u(c))+44)) = x
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 144, 4)))
	k = m.T0[O].(func(*base.Module, i, i) i)(m, z, c+44)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Q = *I(p.Add(a, v(u(l0))+116))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(A)
	if A != 0 {
		q = x
		goto e
	}
	if k != 0 {
		goto g
	}
	S = *I(p.Add(a, u(l0)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 664, 4)))
	U = m.T0[T].(func(*base.Module, i) i)(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	*I(p.Add(a, u(c))) = U
	Fn52178(m, 3037, 0, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	X = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(X)
	q = x
e:
	h = c + 44
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 1))))
	if aP != 1 {
		goto h
	}
	G = 0
	*I(p.Add(a, v(u(h))+12)) = G
	*B(p.Add(a, v(u(h))+16)) = b(G)
	aQ = *I(p.Add(a, u(h)))
	Fn9058(m, aQ)
	a = m.M
	*J(p.Add(a, u(h))) = 0
h:
	m.G0 = c + 64
	return q
a:
	aK = Fn35208(m, c+32)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto c
	}
	w = *I(p.Add(a, v(u(c))+36))
	F = 0
	*I(p.Add(a, v(u(c))+36)) = F
	if w == F {
		q = d
		goto e
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 4, 4)))
	m.T0[aN].(func(*base.Module, i))(m, w)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto c
	}
	q = d
	goto e
b:
	aH = i(m.ExcTag)
	aU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	g = c + 44
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 1))))
	if aI != 1 {
		goto i
	}
	E = 0
	*I(p.Add(a, v(u(g))+12)) = E
	*B(p.Add(a, v(u(g))+16)) = b(E)
	aJ = *I(p.Add(a, u(g)))
	Fn9058(m, aJ)
	a = m.M
	*J(p.Add(a, u(g))) = 0
i:
	{
		m.ExcTag = u(aH)
		m.ExcVals[0] = v(aU)
		m.ExcPending = 1
	}
c:
	return 0
g:
	r = 0
	*I(p.Add(a, v(u(c))+40)) = r
	*I(p.Add(a, v(u(c))+36)) = r
	e = Fn9012(m, 48)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		f = r
		goto f
	}
	Z = m.G1
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z+384)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = l
	base.MemoryFill(m, e+4, i(0), i(40))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4))) = ab
	*I(p.Add(a, v(u(l))+184)) = e
	*I(p.Add(a, v(u(c))+32)) = e
	ac = m.G1
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac+384)), 0, 4)))
	ae = *I(p.Add(a, u(l0)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 664, 4)))
	n = m.T0[af].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		o = l
		goto d
	}
	ah = Fn36553(m, ad, n, k, c+40, c+36, 1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		o = n
		goto d
	}
	if ah == 0 {
		goto j
	}
	aj = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(aj)
	d = 0
	goto a
k:
	d = aR
	goto a
f:
	aD = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	D = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = D
	if f == D {
		goto l
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 4, 4)))
	m.T0[aF].(func(*base.Module, i))(m, f)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto c
	}
l:
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
	goto b
d:
	az = i(m.ExcTag)
	aS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aA = Fn35208(m, c+32)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		f = o
		goto f
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	{
		m.ExcTag = u(az)
		m.ExcVals[0] = v(aS)
		m.ExcPending = 1
	}
	f = aC
	goto f
j:
	s = *I(p.Add(a, v(u(c))+40))
	if s != 0 {
		goto m
	}
	H = 0
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if u(ak) < 4 {
		d = H
		goto a
	}
	al = *I(p.Add(a, u(k)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	if t == 0 {
		d = H
		goto a
	}
	am = m.G1
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am+384)), 0, 4)))
	ao = m.G1
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao+384)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 1756, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 52, 4)))
	as = Fn11504(m, ar, 3519)
	a = m.M
	*I(p.Add(a, v(u(c))+16)) = t
	Fn25222(m, an, 1, 3519, as, c+16)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		o = n
		goto d
	}
	d = base.I64_extend_i32_u(t)
	goto a
m:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au+-48)), 0, 4)))
	C = s + av
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 12, 4)))
	aR = m.T0[ax].(func(*base.Module, i) j)(m, C)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		o = n
		goto d
	}
	goto k
	goto c
}
func Fn37228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.M
	var bX, y, af, e, ag, ah, C, D, j, a, aa, ai, au, a5, av, a6 i
	var a7, bY, bZ, b0, aw, a8, k, E, b1, l, b2, a9, b3, b4, ba, K i
	var L, ax, b5, F, b6, b7, b8, b9, bb, N, O, P, ay, ca, z, cb i
	var cc, cd, ce, cf, ab, az, aA, aj, cg, ak, bc, bd, be, bf, ch, bg i
	var ci, ac, aB, aC, al, cj, V, bh, ck, cl, d, cm, n, cn, bi, co i
	var cp, bj, G, f, cq, o, cr, bk, cs, ct, H, bl, g, cu, q, cv i
	var bm, cw, cx, cy, r, cz, bn, cA, cB, cC, s, cD, bo, cE, cF, bp i
	var bq, br, cG, cH, cI, aD, cJ, t, cK, W, cL, bs, aE, cM, am, bt i
	var aF, cN, bu, ad, Q, bv, bw, bx, aG, cO, by, aH, cP, aI, cQ, x i
	var bz, aJ, an, cR, bA, aK, cS, ao, aL, cT, ap, X, ae, bB, bC, bD i
	var aM, cU, bE, aN, cV, aq, ar, h, cW, cX, bF, R, Y, cY, aO, cZ i
	var bG, c0, bH, bI, aP, S, aQ, aR, aS, aT, aU, c1, as, aV, bJ, c2 i
	var bK, bL, bM, bN, c3, A, aW, w, c4, T, Z, c5, aX, c6, bO, c7 i
	var bP, bQ, aY, U, aZ, a0, a1, a2, a3, c8, at, a4, bR, c9, bS, bT i
	var bU, bV, da, J, bW i
	_, _, _, _, _, _ = b6, cl, c0, c3, c7, da
	bX = m.G0
	y = bX - 144
	m.G0 = y
	af = l0
	e = l1
	ag = l3
	ah = l4
k:
	C = e + -432
	D = e + -288
	j = e + -144
	a = af
	aa = ah
	ai = 1 - ag
x:
	au = e - a
	a5 = base.I32_div_s(au, i(144))
	switch a5 {
	case 0, 1:
		goto a
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto A
	case 5:
		goto B
	default:
	}
	if 3455 < au {
		goto C
	}
	if aa&1 == 0 {
		goto D
	}
	cf = m.G0
	ab = cf - 144
	m.G0 = ab
	if a == e {
		goto m
	}
	az = 0
	aA = a
E:
	aj = aA + 144
	if aj == e {
		goto m
	}
	cg = Fn37229(m, l2, aj, aA)
	c = m.M
	if cg == 0 {
		goto F
	}
	base.MemoryCopy(m, ab, aj, i(144))
	ak = az
G:
	bc = a + ak
	bd = 144
	base.MemoryCopy(m, bc+bd, bc, bd)
	if ak != 0 {
		goto H
	}
	bg = a
I:
	base.MemoryCopy(m, bg, ab, i(144))
F:
	az = az + 144
	aA = aj
	goto E
J:
	m.G0 = y + 144
	return
a:
	goto J
K:
	cQ = m.G0
	x = cQ - 288
	m.G0 = x
	base.MemoryCopy(m, x, a, i(144))
	bz = 0
L:
	aJ = bz + 144
	an = aJ + a
	cR = Fn37229(m, l2, an, x)
	c = m.M
	if cR != 0 {
		bz = aJ
		goto L
	}
	if aJ == 144 {
		goto M
	}
	bA = e
N:
	aK = bA + -144
	cS = Fn37229(m, l2, aK, x)
	c = m.M
	if cS == 0 {
		bA = aK
		goto N
	}
	ap = aK
n:
	X = an
	ae = ap
O:
	if u(ae) <= u(X) {
		goto P
	}
	bB = 144
	base.MemoryCopy(m, x+bB, X, bB)
	base.MemoryCopy(m, X, ae, i(144))
	bC = 144
	base.MemoryCopy(m, ae, x+bC, bC)
	bD = X
Q:
	aM = bD + 144
	cU = Fn37229(m, l2, aM, x)
	c = m.M
	if cU != 0 {
		bD = aM
		goto Q
	}
	bE = ae
R:
	aN = bE + -144
	cV = Fn37229(m, l2, aN, x)
	c = m.M
	if cV == 0 {
		bE = aN
		goto R
	}
	X = aM
	ae = aN
	goto O
B:
	bb = 144
	N = a + bb
	O = a + 288
	P = a + 432
	ay = e + -144
	ca = m.G0
	z = ca - bb
	m.G0 = z
	Fn37231(m, a, N, O, P, l2)
	c = m.M
	cb = Fn37229(m, l2, ay, P)
	c = m.M
	if cb == 0 {
		goto j
	}
	base.MemoryCopy(m, z, P, i(144))
	base.MemoryCopy(m, P, ay, i(144))
	base.MemoryCopy(m, ay, z, i(144))
	cc = Fn37229(m, l2, P, O)
	c = m.M
	if cc == 0 {
		goto j
	}
	base.MemoryCopy(m, z, O, i(144))
	base.MemoryCopy(m, O, P, i(144))
	base.MemoryCopy(m, P, z, i(144))
	cd = Fn37229(m, l2, O, N)
	c = m.M
	if cd == 0 {
		goto j
	}
	base.MemoryCopy(m, z, N, i(144))
	base.MemoryCopy(m, N, O, i(144))
	base.MemoryCopy(m, O, z, i(144))
	ce = Fn37229(m, l2, N, a)
	c = m.M
	if ce == 0 {
		goto j
	}
	base.MemoryCopy(m, z, a, i(144))
	base.MemoryCopy(m, a, N, i(144))
	base.MemoryCopy(m, N, z, i(144))
j:
	m.G0 = z + 144
	goto a
A:
	ba = 144
	K = a + ba
	L = a + 288
	ax = e + -144
	b5 = m.G0
	F = b5 - ba
	m.G0 = F
	b6 = Fn37230(m, a, K, L, l2)
	c = m.M
	b7 = Fn37229(m, l2, ax, L)
	c = m.M
	if b7 == 0 {
		goto l
	}
	base.MemoryCopy(m, F, L, i(144))
	base.MemoryCopy(m, L, ax, i(144))
	base.MemoryCopy(m, ax, F, i(144))
	b8 = Fn37229(m, l2, L, K)
	c = m.M
	if b8 == 0 {
		goto l
	}
	base.MemoryCopy(m, F, K, i(144))
	base.MemoryCopy(m, K, L, i(144))
	base.MemoryCopy(m, L, F, i(144))
	b9 = Fn37229(m, l2, K, a)
	c = m.M
	if b9 == 0 {
		goto l
	}
	base.MemoryCopy(m, F, a, i(144))
	base.MemoryCopy(m, a, K, i(144))
	base.MemoryCopy(m, K, F, i(144))
l:
	m.G0 = F + 144
	goto a
z:
	a8 = 144
	k = a + a8
	E = e + -144
	b1 = m.G0
	l = b1 - a8
	m.G0 = l
	b2 = Fn37229(m, l2, k, a)
	c = m.M
	a9 = Fn37229(m, l2, E, k)
	c = m.M
	if b2 != 0 {
		goto S
	}
	if a9 == 0 {
		goto d
	}
	base.MemoryCopy(m, l, k, i(144))
	base.MemoryCopy(m, k, E, i(144))
	base.MemoryCopy(m, E, l, i(144))
	b3 = Fn37229(m, l2, k, a)
	c = m.M
	if b3 == 0 {
		goto d
	}
	base.MemoryCopy(m, l, a, i(144))
	base.MemoryCopy(m, a, k, i(144))
	base.MemoryCopy(m, k, l, i(144))
d:
	m.G0 = l + 144
	goto a
y:
	av = e + -144
	a6 = e + -108
	a7 = a + 36
	bY = Fn29683(m, a6, a7)
	c = m.M
	if bY == 0 {
		goto T
	}
	aw = 1
o:
	if aw == 0 {
		goto a
	}
	base.MemoryCopy(m, y, a, i(144))
	base.MemoryCopy(m, a, av, i(144))
	base.MemoryCopy(m, av, y, i(144))
	goto a
T:
	bZ = Fn29684(m, a6, a7)
	c = m.M
	if bZ == 0 {
		aw = 0
		goto o
	}
	b0 = Fn37239(m, av, a)
	c = m.M
	aw = b0
	goto o
S:
	if a9 != 0 {
		base.MemoryCopy(m, l, a, i(144))
		base.MemoryCopy(m, a, E, i(144))
		base.MemoryCopy(m, E, l, i(144))
		goto d
	}
	base.MemoryCopy(m, l, a, i(144))
	base.MemoryCopy(m, a, k, i(144))
	base.MemoryCopy(m, k, l, i(144))
	b4 = Fn37229(m, l2, E, k)
	c = m.M
	if b4 == 0 {
		goto d
	}
	base.MemoryCopy(m, l, k, i(144))
	base.MemoryCopy(m, k, E, i(144))
	base.MemoryCopy(m, E, l, i(144))
	goto d
C:
	if ai != 1 {
		goto U
	}
	if a == e {
		goto V
	}
	cl = Fn37240(m, a, e, e, l2)
	c = m.M
V:
	goto a
D:
	ci = m.G0
	ac = ci - 144
	m.G0 = ac
	if a == e {
		goto p
	}
	aB = a
	aC = a + -144
W:
	al = aB + 144
	if al == e {
		goto p
	}
	cj = Fn37229(m, l2, al, aB)
	c = m.M
	if cj == 0 {
		goto X
	}
	base.MemoryCopy(m, ac, al, i(144))
	V = aC
Y:
	bh = 144
	base.MemoryCopy(m, V+288, V+bh, bh)
	ck = Fn37229(m, l2, ac, V)
	c = m.M
	if ck != 0 {
		V = V + -144
		goto Y
	}
	bW = 144
	base.MemoryCopy(m, V+bW, ac, bW)
X:
	aB = al
	aC = aC + 144
	goto W
m:
	m.G0 = ab + 144
	goto a
Z:
	bg = bf + 144
	goto I
H:
	be = ak + -144
	bf = be + a
	ch = Fn37229(m, l2, ab, bf)
	c = m.M
	if ch != 0 {
		ak = be
		goto G
	}
	goto Z
p:
	m.G0 = ac + 144
	goto a
U:
	d = a + i(u(a5)>>1)*144
	if u(au) < 18433 {
		goto aa
	}
	cm = m.G0
	n = cm - 144
	m.G0 = n
	cn = Fn37229(m, l2, d, a)
	c = m.M
	bi = Fn37229(m, l2, j, d)
	c = m.M
	if cn != 0 {
		goto ab
	}
	if bi == 0 {
		goto e
	}
	base.MemoryCopy(m, n, d, i(144))
	base.MemoryCopy(m, d, j, i(144))
	base.MemoryCopy(m, j, n, i(144))
	co = Fn37229(m, l2, d, a)
	c = m.M
	if co == 0 {
		goto e
	}
	base.MemoryCopy(m, n, a, i(144))
	base.MemoryCopy(m, a, d, i(144))
	base.MemoryCopy(m, d, n, i(144))
e:
	m.G0 = n + 144
	bj = 144
	G = a + bj
	f = d + -144
	cq = m.G0
	o = cq - bj
	m.G0 = o
	cr = Fn37229(m, l2, f, G)
	c = m.M
	bk = Fn37229(m, l2, D, f)
	c = m.M
	if cr != 0 {
		goto ac
	}
	if bk == 0 {
		goto f
	}
	base.MemoryCopy(m, o, f, i(144))
	base.MemoryCopy(m, f, D, i(144))
	base.MemoryCopy(m, D, o, i(144))
	cs = Fn37229(m, l2, f, G)
	c = m.M
	if cs == 0 {
		goto f
	}
	base.MemoryCopy(m, o, G, i(144))
	base.MemoryCopy(m, G, f, i(144))
	base.MemoryCopy(m, f, o, i(144))
f:
	m.G0 = o + 144
	H = a + 288
	bl = 144
	g = d + bl
	cu = m.G0
	q = cu - bl
	m.G0 = q
	cv = Fn37229(m, l2, g, H)
	c = m.M
	bm = Fn37229(m, l2, C, g)
	c = m.M
	if cv != 0 {
		goto ad
	}
	if bm == 0 {
		goto g
	}
	base.MemoryCopy(m, q, g, i(144))
	base.MemoryCopy(m, g, C, i(144))
	base.MemoryCopy(m, C, q, i(144))
	cw = Fn37229(m, l2, g, H)
	c = m.M
	if cw == 0 {
		goto g
	}
	base.MemoryCopy(m, q, H, i(144))
	base.MemoryCopy(m, H, g, i(144))
	base.MemoryCopy(m, g, q, i(144))
g:
	m.G0 = q + 144
	cy = m.G0
	r = cy - 144
	m.G0 = r
	cz = Fn37229(m, l2, d, f)
	c = m.M
	bn = Fn37229(m, l2, g, d)
	c = m.M
	if cz != 0 {
		goto ae
	}
	if bn == 0 {
		goto h
	}
	base.MemoryCopy(m, r, d, i(144))
	base.MemoryCopy(m, d, g, i(144))
	base.MemoryCopy(m, g, r, i(144))
	cA = Fn37229(m, l2, d, f)
	c = m.M
	if cA == 0 {
		goto h
	}
	base.MemoryCopy(m, r, f, i(144))
	base.MemoryCopy(m, f, d, i(144))
	base.MemoryCopy(m, d, r, i(144))
h:
	m.G0 = r + 144
	base.MemoryCopy(m, y, a, i(144))
	base.MemoryCopy(m, a, d, i(144))
	base.MemoryCopy(m, d, y, i(144))
af:
	bp = aa & 1
	if bp != 0 {
		goto q
	}
	bq = a + -108
	br = a + 36
	cG = Fn29683(m, bq, br)
	c = m.M
	if cG == 0 {
		goto ag
	}
	aD = 1
r:
	if aD != 0 {
		goto q
	}
	cJ = m.G0
	t = cJ - 288
	m.G0 = t
	base.MemoryCopy(m, t, a, i(144))
	cK = Fn37229(m, l2, t, e+-144)
	c = m.M
	if cK != 0 {
		goto ah
	}
	W = a + 144
ai:
	if u(e) <= u(W) {
		am = W
		goto s
	}
	cL = Fn37229(m, l2, t, W)
	c = m.M
	if cL == 0 {
		W = W + 144
		goto ai
	}
	am = W
s:
	if u(e) <= u(am) {
		bu = e
		goto aj
	}
	bt = e
ak:
	aF = bt + -144
	cN = Fn37229(m, l2, t, aF)
	c = m.M
	if cN != 0 {
		bt = aF
		goto ak
	}
	bu = aF
aj:
	ad = bu
	Q = am
al:
	if u(ad) <= u(Q) {
		goto am
	}
	bv = 144
	base.MemoryCopy(m, t+bv, Q, bv)
	base.MemoryCopy(m, Q, ad, i(144))
	bw = 144
	base.MemoryCopy(m, ad, t+bw, bw)
	bx = Q
an:
	aG = bx + 144
	cO = Fn37229(m, l2, t, aG)
	c = m.M
	if cO == 0 {
		bx = aG
		goto an
	}
	by = ad
ao:
	aH = by + -144
	cP = Fn37229(m, l2, t, aH)
	c = m.M
	if cP != 0 {
		by = aH
		goto ao
	}
	ad = aH
	Q = aG
	goto al
aa:
	cC = m.G0
	s = cC - 144
	m.G0 = s
	cD = Fn37229(m, l2, a, d)
	c = m.M
	bo = Fn37229(m, l2, j, a)
	c = m.M
	if cD != 0 {
		goto ap
	}
	if bo == 0 {
		goto i
	}
	base.MemoryCopy(m, s, a, i(144))
	base.MemoryCopy(m, a, j, i(144))
	base.MemoryCopy(m, j, s, i(144))
	cE = Fn37229(m, l2, a, d)
	c = m.M
	if cE == 0 {
		goto i
	}
	base.MemoryCopy(m, s, d, i(144))
	base.MemoryCopy(m, d, a, i(144))
	base.MemoryCopy(m, a, s, i(144))
i:
	m.G0 = s + 144
	goto af
ab:
	if bi != 0 {
		base.MemoryCopy(m, n, a, i(144))
		base.MemoryCopy(m, a, j, i(144))
		base.MemoryCopy(m, j, n, i(144))
		goto e
	}
	base.MemoryCopy(m, n, a, i(144))
	base.MemoryCopy(m, a, d, i(144))
	base.MemoryCopy(m, d, n, i(144))
	cp = Fn37229(m, l2, j, d)
	c = m.M
	if cp == 0 {
		goto e
	}
	base.MemoryCopy(m, n, d, i(144))
	base.MemoryCopy(m, d, j, i(144))
	base.MemoryCopy(m, j, n, i(144))
	goto e
ac:
	if bk != 0 {
		base.MemoryCopy(m, o, G, i(144))
		base.MemoryCopy(m, G, D, i(144))
		base.MemoryCopy(m, D, o, i(144))
		goto f
	}
	base.MemoryCopy(m, o, G, i(144))
	base.MemoryCopy(m, G, f, i(144))
	base.MemoryCopy(m, f, o, i(144))
	ct = Fn37229(m, l2, D, f)
	c = m.M
	if ct == 0 {
		goto f
	}
	base.MemoryCopy(m, o, f, i(144))
	base.MemoryCopy(m, f, D, i(144))
	base.MemoryCopy(m, D, o, i(144))
	goto f
ad:
	if bm != 0 {
		base.MemoryCopy(m, q, H, i(144))
		base.MemoryCopy(m, H, C, i(144))
		base.MemoryCopy(m, C, q, i(144))
		goto g
	}
	base.MemoryCopy(m, q, H, i(144))
	base.MemoryCopy(m, H, g, i(144))
	base.MemoryCopy(m, g, q, i(144))
	cx = Fn37229(m, l2, C, g)
	c = m.M
	if cx == 0 {
		goto g
	}
	base.MemoryCopy(m, q, g, i(144))
	base.MemoryCopy(m, g, C, i(144))
	base.MemoryCopy(m, C, q, i(144))
	goto g
ae:
	if bn != 0 {
		base.MemoryCopy(m, r, f, i(144))
		base.MemoryCopy(m, f, g, i(144))
		base.MemoryCopy(m, g, r, i(144))
		goto h
	}
	base.MemoryCopy(m, r, f, i(144))
	base.MemoryCopy(m, f, d, i(144))
	base.MemoryCopy(m, d, r, i(144))
	cB = Fn37229(m, l2, g, d)
	c = m.M
	if cB == 0 {
		goto h
	}
	base.MemoryCopy(m, r, d, i(144))
	base.MemoryCopy(m, d, g, i(144))
	base.MemoryCopy(m, g, r, i(144))
	goto h
ap:
	if bo != 0 {
		base.MemoryCopy(m, s, d, i(144))
		base.MemoryCopy(m, d, j, i(144))
		base.MemoryCopy(m, j, s, i(144))
		goto i
	}
	base.MemoryCopy(m, s, d, i(144))
	base.MemoryCopy(m, d, a, i(144))
	base.MemoryCopy(m, a, s, i(144))
	cF = Fn37229(m, l2, j, a)
	c = m.M
	if cF == 0 {
		goto i
	}
	base.MemoryCopy(m, s, a, i(144))
	base.MemoryCopy(m, a, j, i(144))
	base.MemoryCopy(m, j, s, i(144))
	goto i
q:
	goto K
ag:
	cH = Fn29684(m, bq, br)
	c = m.M
	if cH == 0 {
		aD = 0
		goto r
	}
	cI = Fn37239(m, a+-144, a)
	c = m.M
	aD = cI
	goto r
aq:
	a = Q
	aa = 0
	ai = ai + 1
	goto x
ah:
	bs = a
ar:
	aE = bs + 144
	cM = Fn37229(m, l2, t, aE)
	c = m.M
	if cM == 0 {
		bs = aE
		goto ar
	}
	am = aE
	goto s
am:
	aI = Q + -144
	if a == aI {
		goto as
	}
	base.MemoryCopy(m, a, aI, i(144))
as:
	base.MemoryCopy(m, aI, t, i(144))
	m.G0 = t + 288
	goto aq
at:
	ar = 0 - ai
	h = *I(p.Add(c, u(y)))
	cW = i(*B(p.Add(c, v(u(y))+4)))
	if cW != 1 {
		goto t
	}
	cX = m.G0
	bF = 144
	R = cX - bF
	m.G0 = R
	Y = 1
	cY = base.I32_div_s(h-a, bF)
	switch cY {
	case 0, 1:
		A = Y
		goto b
	case 2:
		goto au
	case 3:
		goto av
	case 4:
		goto aw
	case 5:
		goto ax
	default:
	}
	bG = a + 288
	c0 = Fn37230(m, a, a+144, bG, l2)
	c = m.M
	bH = 0
	aP = bG
	aQ = a + 432
	aS = bH
	aU = bH
	bI = aP
	S = aQ
	aR = aS
	aT = aU
ay:
	if S == h {
		A = 1
		goto b
	}
	c1 = Fn37229(m, l2, S, bI)
	c = m.M
	if c1 == 0 {
		bM = aT
		goto u
	}
	base.MemoryCopy(m, R, S, i(144))
	as = aR
az:
	aV = a + as
	base.MemoryCopy(m, aV+432, aV+288, i(144))
	if as != -288 {
		goto aA
	}
	bK = a
aB:
	base.MemoryCopy(m, bK, R, i(144))
	bL = aT + 1
	if bL != 8 {
		bM = bL
		goto u
	}
	A = base.B2i32(S+144 == h)
b:
	m.G0 = R + 144
	aW = 144
	w = h + aW
	c4 = m.G0
	T = c4 - aW
	m.G0 = T
	Z = 1
	c5 = base.I32_div_s(e-w, aW)
	switch c5 {
	case 0, 1:
		J = Z
		goto c
	case 2:
		goto aC
	case 3:
		goto aD
	case 4:
		goto aE
	case 5:
		goto aF
	default:
	}
	bO = h + 432
	c7 = Fn37230(m, w, h+288, bO, l2)
	c = m.M
	bP = 0
	aY = bO
	aZ = h + 576
	a1 = bP
	a3 = bP
	bQ = aY
	U = aZ
	a0 = a1
	a2 = a3
aG:
	if U == e {
		J = 1
		goto c
	}
	c8 = Fn37229(m, l2, U, bQ)
	c = m.M
	if c8 == 0 {
		bU = a2
		goto v
	}
	base.MemoryCopy(m, T, U, i(144))
	at = a0
aH:
	a4 = w + at
	base.MemoryCopy(m, a4+432, a4+288, i(144))
	if at != -288 {
		goto aI
	}
	bS = w
aJ:
	base.MemoryCopy(m, bS, T, i(144))
	bT = a2 + 1
	if bT != 8 {
		bU = bT
		goto v
	}
	J = base.B2i32(U+144 == e)
c:
	m.G0 = T + 144
	if J == 0 {
		goto aK
	}
	if A == 0 {
		af = a
		e = h
		ag = ar
		ah = aa
		goto k
	}
	goto a
M:
	ao = e
aL:
	if u(ao) <= u(an) {
		ap = ao
		goto n
	}
	aL = ao + -144
	cT = Fn37229(m, l2, aL, x)
	c = m.M
	if cT == 0 {
		ao = aL
		goto aL
	}
	ap = aL
	goto n
P:
	aq = X + -144
	if a == aq {
		goto aM
	}
	base.MemoryCopy(m, a, aq, i(144))
aM:
	base.MemoryCopy(m, aq, x, i(144))
	*B(p.Add(c, base.MemoryEA(m, v(u(y)), 4, 1))) = b(base.B2i32(u(ap) <= u(an)))
	*I(p.Add(c, u(y))) = aq
	m.G0 = x + 288
	goto at
t:
	Fn37228(m, a, h, l2, ar, bp)
	c = m.M
	af = h + 144
	ag = ar
	ah = 0
	goto k
av:
	c3 = Fn37230(m, a, a+144, h+-144, l2)
	c = m.M
	A = Y
	goto b
ax:
	Fn37232(m, a, a+144, a+288, a+432, h+-144, l2)
	c = m.M
	A = Y
	goto b
aw:
	Fn37231(m, a, a+144, a+288, h+-144, l2)
	c = m.M
	A = Y
	goto b
au:
	aO = h + -144
	cZ = Fn37229(m, l2, aO, a)
	c = m.M
	if cZ == 0 {
		A = Y
		goto b
	}
	base.MemoryCopy(m, R, a, i(144))
	base.MemoryCopy(m, a, aO, i(144))
	base.MemoryCopy(m, aO, R, i(144))
	A = Y
	goto b
u:
	bN = 144
	aP = S
	aQ = S + bN
	aS = aR + bN
	aU = bM
	bI = aP
	S = aQ
	aR = aS
	aT = aU
	goto ay
aN:
	bK = a + bJ + 432
	goto aB
aA:
	bJ = as + -144
	c2 = Fn37229(m, l2, R, aV+144)
	c = m.M
	if c2 != 0 {
		as = bJ
		goto az
	}
	goto aN
aK:
	if A == 0 {
		goto t
	}
	af = w
	ag = ar
	ah = aa
	goto k
aD:
	da = Fn37230(m, w, h+288, e+-144, l2)
	c = m.M
	J = Z
	goto c
aF:
	Fn37232(m, w, h+288, h+432, h+576, e+-144, l2)
	c = m.M
	J = Z
	goto c
aE:
	Fn37231(m, w, h+288, h+432, e+-144, l2)
	c = m.M
	J = Z
	goto c
aC:
	aX = e + -144
	c6 = Fn37229(m, l2, aX, w)
	c = m.M
	if c6 == 0 {
		J = Z
		goto c
	}
	base.MemoryCopy(m, T, w, i(144))
	base.MemoryCopy(m, w, aX, i(144))
	base.MemoryCopy(m, aX, T, i(144))
	J = Z
	goto c
v:
	bV = 144
	aY = U
	aZ = U + bV
	a1 = a0 + bV
	a3 = bU
	bQ = aY
	U = aZ
	a0 = a1
	a2 = a3
	goto aG
w:
	bS = w + bR + 432
	goto aJ
aI:
	bR = at + -144
	c9 = Fn37229(m, l2, T, a4+144)
	c = m.M
	if c9 != 0 {
		at = bR
		goto aH
	}
	goto w
	goto w
}
func Fn37250(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.M
	var bX, y, af, e, ag, ah, C, D, j, a, aa, ai, au, a5, av, a6 i
	var a7, bY, bZ, b0, aw, a8, k, E, b1, l, b2, a9, b3, b4, ba, K i
	var L, ax, b5, F, b6, b7, b8, b9, bb, N, O, P, ay, ca, z, cb i
	var cc, cd, ce, cf, ab, az, aA, aj, cg, ak, bc, bd, be, bf, ch, bg i
	var ci, ac, aB, aC, al, cj, V, bh, ck, cl, d, cm, n, cn, bi, co i
	var cp, bj, G, f, cq, o, cr, bk, cs, ct, H, bl, g, cu, q, cv i
	var bm, cw, cx, cy, r, cz, bn, cA, cB, cC, s, cD, bo, cE, cF, bp i
	var bq, br, cG, cH, cI, aD, cJ, t, cK, W, cL, bs, aE, cM, am, bt i
	var aF, cN, bu, ad, Q, bv, bw, bx, aG, cO, by, aH, cP, aI, cQ, x i
	var bz, aJ, an, cR, bA, aK, cS, ao, aL, cT, ap, X, ae, bB, bC, bD i
	var aM, cU, bE, aN, cV, aq, ar, h, cW, cX, bF, R, Y, cY, aO, cZ i
	var bG, c0, bH, bI, aP, S, aQ, aR, aS, aT, aU, c1, as, aV, bJ, c2 i
	var bK, bL, bM, bN, c3, A, aW, w, c4, T, Z, c5, aX, c6, bO, c7 i
	var bP, bQ, aY, U, aZ, a0, a1, a2, a3, c8, at, a4, bR, c9, bS, bT i
	var bU, bV, da, J, bW i
	_, _, _, _, _, _ = b6, cl, c0, c3, c7, da
	bX = m.G0
	y = bX - 144
	m.G0 = y
	af = l0
	e = l1
	ag = l3
	ah = l4
k:
	C = e + -432
	D = e + -288
	j = e + -144
	a = af
	aa = ah
	ai = 1 - ag
x:
	au = e - a
	a5 = base.I32_div_s(au, i(144))
	switch a5 {
	case 0, 1:
		goto a
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto A
	case 5:
		goto B
	default:
	}
	if 3455 < au {
		goto C
	}
	if aa&1 == 0 {
		goto D
	}
	cf = m.G0
	ab = cf - 144
	m.G0 = ab
	if a == e {
		goto m
	}
	az = 0
	aA = a
E:
	aj = aA + 144
	if aj == e {
		goto m
	}
	cg = Fn37251(m, l2, aj, aA)
	c = m.M
	if cg == 0 {
		goto F
	}
	base.MemoryCopy(m, ab, aj, i(144))
	ak = az
G:
	bc = a + ak
	bd = 144
	base.MemoryCopy(m, bc+bd, bc, bd)
	if ak != 0 {
		goto H
	}
	bg = a
I:
	base.MemoryCopy(m, bg, ab, i(144))
F:
	az = az + 144
	aA = aj
	goto E
J:
	m.G0 = y + 144
	return
a:
	goto J
K:
	cQ = m.G0
	x = cQ - 288
	m.G0 = x
	base.MemoryCopy(m, x, a, i(144))
	bz = 0
L:
	aJ = bz + 144
	an = aJ + a
	cR = Fn37251(m, l2, an, x)
	c = m.M
	if cR != 0 {
		bz = aJ
		goto L
	}
	if aJ == 144 {
		goto M
	}
	bA = e
N:
	aK = bA + -144
	cS = Fn37251(m, l2, aK, x)
	c = m.M
	if cS == 0 {
		bA = aK
		goto N
	}
	ap = aK
n:
	X = an
	ae = ap
O:
	if u(ae) <= u(X) {
		goto P
	}
	bB = 144
	base.MemoryCopy(m, x+bB, X, bB)
	base.MemoryCopy(m, X, ae, i(144))
	bC = 144
	base.MemoryCopy(m, ae, x+bC, bC)
	bD = X
Q:
	aM = bD + 144
	cU = Fn37251(m, l2, aM, x)
	c = m.M
	if cU != 0 {
		bD = aM
		goto Q
	}
	bE = ae
R:
	aN = bE + -144
	cV = Fn37251(m, l2, aN, x)
	c = m.M
	if cV == 0 {
		bE = aN
		goto R
	}
	X = aM
	ae = aN
	goto O
B:
	bb = 144
	N = a + bb
	O = a + 288
	P = a + 432
	ay = e + -144
	ca = m.G0
	z = ca - bb
	m.G0 = z
	Fn37253(m, a, N, O, P, l2)
	c = m.M
	cb = Fn37251(m, l2, ay, P)
	c = m.M
	if cb == 0 {
		goto j
	}
	base.MemoryCopy(m, z, P, i(144))
	base.MemoryCopy(m, P, ay, i(144))
	base.MemoryCopy(m, ay, z, i(144))
	cc = Fn37251(m, l2, P, O)
	c = m.M
	if cc == 0 {
		goto j
	}
	base.MemoryCopy(m, z, O, i(144))
	base.MemoryCopy(m, O, P, i(144))
	base.MemoryCopy(m, P, z, i(144))
	cd = Fn37251(m, l2, O, N)
	c = m.M
	if cd == 0 {
		goto j
	}
	base.MemoryCopy(m, z, N, i(144))
	base.MemoryCopy(m, N, O, i(144))
	base.MemoryCopy(m, O, z, i(144))
	ce = Fn37251(m, l2, N, a)
	c = m.M
	if ce == 0 {
		goto j
	}
	base.MemoryCopy(m, z, a, i(144))
	base.MemoryCopy(m, a, N, i(144))
	base.MemoryCopy(m, N, z, i(144))
j:
	m.G0 = z + 144
	goto a
A:
	ba = 144
	K = a + ba
	L = a + 288
	ax = e + -144
	b5 = m.G0
	F = b5 - ba
	m.G0 = F
	b6 = Fn37252(m, a, K, L, l2)
	c = m.M
	b7 = Fn37251(m, l2, ax, L)
	c = m.M
	if b7 == 0 {
		goto l
	}
	base.MemoryCopy(m, F, L, i(144))
	base.MemoryCopy(m, L, ax, i(144))
	base.MemoryCopy(m, ax, F, i(144))
	b8 = Fn37251(m, l2, L, K)
	c = m.M
	if b8 == 0 {
		goto l
	}
	base.MemoryCopy(m, F, K, i(144))
	base.MemoryCopy(m, K, L, i(144))
	base.MemoryCopy(m, L, F, i(144))
	b9 = Fn37251(m, l2, K, a)
	c = m.M
	if b9 == 0 {
		goto l
	}
	base.MemoryCopy(m, F, a, i(144))
	base.MemoryCopy(m, a, K, i(144))
	base.MemoryCopy(m, K, F, i(144))
l:
	m.G0 = F + 144
	goto a
z:
	a8 = 144
	k = a + a8
	E = e + -144
	b1 = m.G0
	l = b1 - a8
	m.G0 = l
	b2 = Fn37251(m, l2, k, a)
	c = m.M
	a9 = Fn37251(m, l2, E, k)
	c = m.M
	if b2 != 0 {
		goto S
	}
	if a9 == 0 {
		goto d
	}
	base.MemoryCopy(m, l, k, i(144))
	base.MemoryCopy(m, k, E, i(144))
	base.MemoryCopy(m, E, l, i(144))
	b3 = Fn37251(m, l2, k, a)
	c = m.M
	if b3 == 0 {
		goto d
	}
	base.MemoryCopy(m, l, a, i(144))
	base.MemoryCopy(m, a, k, i(144))
	base.MemoryCopy(m, k, l, i(144))
d:
	m.G0 = l + 144
	goto a
y:
	av = e + -144
	a6 = e + -52
	a7 = a + 92
	bY = Fn29683(m, a6, a7)
	c = m.M
	if bY == 0 {
		goto T
	}
	aw = 1
o:
	if aw == 0 {
		goto a
	}
	base.MemoryCopy(m, y, a, i(144))
	base.MemoryCopy(m, a, av, i(144))
	base.MemoryCopy(m, av, y, i(144))
	goto a
T:
	bZ = Fn29684(m, a6, a7)
	c = m.M
	if bZ == 0 {
		aw = 0
		goto o
	}
	b0 = Fn37261(m, av, a)
	c = m.M
	aw = b0
	goto o
S:
	if a9 != 0 {
		base.MemoryCopy(m, l, a, i(144))
		base.MemoryCopy(m, a, E, i(144))
		base.MemoryCopy(m, E, l, i(144))
		goto d
	}
	base.MemoryCopy(m, l, a, i(144))
	base.MemoryCopy(m, a, k, i(144))
	base.MemoryCopy(m, k, l, i(144))
	b4 = Fn37251(m, l2, E, k)
	c = m.M
	if b4 == 0 {
		goto d
	}
	base.MemoryCopy(m, l, k, i(144))
	base.MemoryCopy(m, k, E, i(144))
	base.MemoryCopy(m, E, l, i(144))
	goto d
C:
	if ai != 1 {
		goto U
	}
	if a == e {
		goto V
	}
	cl = Fn37262(m, a, e, e, l2)
	c = m.M
V:
	goto a
D:
	ci = m.G0
	ac = ci - 144
	m.G0 = ac
	if a == e {
		goto p
	}
	aB = a
	aC = a + -144
W:
	al = aB + 144
	if al == e {
		goto p
	}
	cj = Fn37251(m, l2, al, aB)
	c = m.M
	if cj == 0 {
		goto X
	}
	base.MemoryCopy(m, ac, al, i(144))
	V = aC
Y:
	bh = 144
	base.MemoryCopy(m, V+288, V+bh, bh)
	ck = Fn37251(m, l2, ac, V)
	c = m.M
	if ck != 0 {
		V = V + -144
		goto Y
	}
	bW = 144
	base.MemoryCopy(m, V+bW, ac, bW)
X:
	aB = al
	aC = aC + 144
	goto W
m:
	m.G0 = ab + 144
	goto a
Z:
	bg = bf + 144
	goto I
H:
	be = ak + -144
	bf = be + a
	ch = Fn37251(m, l2, ab, bf)
	c = m.M
	if ch != 0 {
		ak = be
		goto G
	}
	goto Z
p:
	m.G0 = ac + 144
	goto a
U:
	d = a + i(u(a5)>>1)*144
	if u(au) < 18433 {
		goto aa
	}
	cm = m.G0
	n = cm - 144
	m.G0 = n
	cn = Fn37251(m, l2, d, a)
	c = m.M
	bi = Fn37251(m, l2, j, d)
	c = m.M
	if cn != 0 {
		goto ab
	}
	if bi == 0 {
		goto e
	}
	base.MemoryCopy(m, n, d, i(144))
	base.MemoryCopy(m, d, j, i(144))
	base.MemoryCopy(m, j, n, i(144))
	co = Fn37251(m, l2, d, a)
	c = m.M
	if co == 0 {
		goto e
	}
	base.MemoryCopy(m, n, a, i(144))
	base.MemoryCopy(m, a, d, i(144))
	base.MemoryCopy(m, d, n, i(144))
e:
	m.G0 = n + 144
	bj = 144
	G = a + bj
	f = d + -144
	cq = m.G0
	o = cq - bj
	m.G0 = o
	cr = Fn37251(m, l2, f, G)
	c = m.M
	bk = Fn37251(m, l2, D, f)
	c = m.M
	if cr != 0 {
		goto ac
	}
	if bk == 0 {
		goto f
	}
	base.MemoryCopy(m, o, f, i(144))
	base.MemoryCopy(m, f, D, i(144))
	base.MemoryCopy(m, D, o, i(144))
	cs = Fn37251(m, l2, f, G)
	c = m.M
	if cs == 0 {
		goto f
	}
	base.MemoryCopy(m, o, G, i(144))
	base.MemoryCopy(m, G, f, i(144))
	base.MemoryCopy(m, f, o, i(144))
f:
	m.G0 = o + 144
	H = a + 288
	bl = 144
	g = d + bl
	cu = m.G0
	q = cu - bl
	m.G0 = q
	cv = Fn37251(m, l2, g, H)
	c = m.M
	bm = Fn37251(m, l2, C, g)
	c = m.M
	if cv != 0 {
		goto ad
	}
	if bm == 0 {
		goto g
	}
	base.MemoryCopy(m, q, g, i(144))
	base.MemoryCopy(m, g, C, i(144))
	base.MemoryCopy(m, C, q, i(144))
	cw = Fn37251(m, l2, g, H)
	c = m.M
	if cw == 0 {
		goto g
	}
	base.MemoryCopy(m, q, H, i(144))
	base.MemoryCopy(m, H, g, i(144))
	base.MemoryCopy(m, g, q, i(144))
g:
	m.G0 = q + 144
	cy = m.G0
	r = cy - 144
	m.G0 = r
	cz = Fn37251(m, l2, d, f)
	c = m.M
	bn = Fn37251(m, l2, g, d)
	c = m.M
	if cz != 0 {
		goto ae
	}
	if bn == 0 {
		goto h
	}
	base.MemoryCopy(m, r, d, i(144))
	base.MemoryCopy(m, d, g, i(144))
	base.MemoryCopy(m, g, r, i(144))
	cA = Fn37251(m, l2, d, f)
	c = m.M
	if cA == 0 {
		goto h
	}
	base.MemoryCopy(m, r, f, i(144))
	base.MemoryCopy(m, f, d, i(144))
	base.MemoryCopy(m, d, r, i(144))
h:
	m.G0 = r + 144
	base.MemoryCopy(m, y, a, i(144))
	base.MemoryCopy(m, a, d, i(144))
	base.MemoryCopy(m, d, y, i(144))
af:
	bp = aa & 1
	if bp != 0 {
		goto q
	}
	bq = a + -52
	br = a + 92
	cG = Fn29683(m, bq, br)
	c = m.M
	if cG == 0 {
		goto ag
	}
	aD = 1
r:
	if aD != 0 {
		goto q
	}
	cJ = m.G0
	t = cJ - 288
	m.G0 = t
	base.MemoryCopy(m, t, a, i(144))
	cK = Fn37251(m, l2, t, e+-144)
	c = m.M
	if cK != 0 {
		goto ah
	}
	W = a + 144
ai:
	if u(e) <= u(W) {
		am = W
		goto s
	}
	cL = Fn37251(m, l2, t, W)
	c = m.M
	if cL == 0 {
		W = W + 144
		goto ai
	}
	am = W
s:
	if u(e) <= u(am) {
		bu = e
		goto aj
	}
	bt = e
ak:
	aF = bt + -144
	cN = Fn37251(m, l2, t, aF)
	c = m.M
	if cN != 0 {
		bt = aF
		goto ak
	}
	bu = aF
aj:
	ad = bu
	Q = am
al:
	if u(ad) <= u(Q) {
		goto am
	}
	bv = 144
	base.MemoryCopy(m, t+bv, Q, bv)
	base.MemoryCopy(m, Q, ad, i(144))
	bw = 144
	base.MemoryCopy(m, ad, t+bw, bw)
	bx = Q
an:
	aG = bx + 144
	cO = Fn37251(m, l2, t, aG)
	c = m.M
	if cO == 0 {
		bx = aG
		goto an
	}
	by = ad
ao:
	aH = by + -144
	cP = Fn37251(m, l2, t, aH)
	c = m.M
	if cP != 0 {
		by = aH
		goto ao
	}
	ad = aH
	Q = aG
	goto al
aa:
	cC = m.G0
	s = cC - 144
	m.G0 = s
	cD = Fn37251(m, l2, a, d)
	c = m.M
	bo = Fn37251(m, l2, j, a)
	c = m.M
	if cD != 0 {
		goto ap
	}
	if bo == 0 {
		goto i
	}
	base.MemoryCopy(m, s, a, i(144))
	base.MemoryCopy(m, a, j, i(144))
	base.MemoryCopy(m, j, s, i(144))
	cE = Fn37251(m, l2, a, d)
	c = m.M
	if cE == 0 {
		goto i
	}
	base.MemoryCopy(m, s, d, i(144))
	base.MemoryCopy(m, d, a, i(144))
	base.MemoryCopy(m, a, s, i(144))
i:
	m.G0 = s + 144
	goto af
ab:
	if bi != 0 {
		base.MemoryCopy(m, n, a, i(144))
		base.MemoryCopy(m, a, j, i(144))
		base.MemoryCopy(m, j, n, i(144))
		goto e
	}
	base.MemoryCopy(m, n, a, i(144))
	base.MemoryCopy(m, a, d, i(144))
	base.MemoryCopy(m, d, n, i(144))
	cp = Fn37251(m, l2, j, d)
	c = m.M
	if cp == 0 {
		goto e
	}
	base.MemoryCopy(m, n, d, i(144))
	base.MemoryCopy(m, d, j, i(144))
	base.MemoryCopy(m, j, n, i(144))
	goto e
ac:
	if bk != 0 {
		base.MemoryCopy(m, o, G, i(144))
		base.MemoryCopy(m, G, D, i(144))
		base.MemoryCopy(m, D, o, i(144))
		goto f
	}
	base.MemoryCopy(m, o, G, i(144))
	base.MemoryCopy(m, G, f, i(144))
	base.MemoryCopy(m, f, o, i(144))
	ct = Fn37251(m, l2, D, f)
	c = m.M
	if ct == 0 {
		goto f
	}
	base.MemoryCopy(m, o, f, i(144))
	base.MemoryCopy(m, f, D, i(144))
	base.MemoryCopy(m, D, o, i(144))
	goto f
ad:
	if bm != 0 {
		base.MemoryCopy(m, q, H, i(144))
		base.MemoryCopy(m, H, C, i(144))
		base.MemoryCopy(m, C, q, i(144))
		goto g
	}
	base.MemoryCopy(m, q, H, i(144))
	base.MemoryCopy(m, H, g, i(144))
	base.MemoryCopy(m, g, q, i(144))
	cx = Fn37251(m, l2, C, g)
	c = m.M
	if cx == 0 {
		goto g
	}
	base.MemoryCopy(m, q, g, i(144))
	base.MemoryCopy(m, g, C, i(144))
	base.MemoryCopy(m, C, q, i(144))
	goto g
ae:
	if bn != 0 {
		base.MemoryCopy(m, r, f, i(144))
		base.MemoryCopy(m, f, g, i(144))
		base.MemoryCopy(m, g, r, i(144))
		goto h
	}
	base.MemoryCopy(m, r, f, i(144))
	base.MemoryCopy(m, f, d, i(144))
	base.MemoryCopy(m, d, r, i(144))
	cB = Fn37251(m, l2, g, d)
	c = m.M
	if cB == 0 {
		goto h
	}
	base.MemoryCopy(m, r, d, i(144))
	base.MemoryCopy(m, d, g, i(144))
	base.MemoryCopy(m, g, r, i(144))
	goto h
ap:
	if bo != 0 {
		base.MemoryCopy(m, s, d, i(144))
		base.MemoryCopy(m, d, j, i(144))
		base.MemoryCopy(m, j, s, i(144))
		goto i
	}
	base.MemoryCopy(m, s, d, i(144))
	base.MemoryCopy(m, d, a, i(144))
	base.MemoryCopy(m, a, s, i(144))
	cF = Fn37251(m, l2, j, a)
	c = m.M
	if cF == 0 {
		goto i
	}
	base.MemoryCopy(m, s, a, i(144))
	base.MemoryCopy(m, a, j, i(144))
	base.MemoryCopy(m, j, s, i(144))
	goto i
q:
	goto K
ag:
	cH = Fn29684(m, bq, br)
	c = m.M
	if cH == 0 {
		aD = 0
		goto r
	}
	cI = Fn37261(m, a+-144, a)
	c = m.M
	aD = cI
	goto r
aq:
	a = Q
	aa = 0
	ai = ai + 1
	goto x
ah:
	bs = a
ar:
	aE = bs + 144
	cM = Fn37251(m, l2, t, aE)
	c = m.M
	if cM == 0 {
		bs = aE
		goto ar
	}
	am = aE
	goto s
am:
	aI = Q + -144
	if a == aI {
		goto as
	}
	base.MemoryCopy(m, a, aI, i(144))
as:
	base.MemoryCopy(m, aI, t, i(144))
	m.G0 = t + 288
	goto aq
at:
	ar = 0 - ai
	h = *I(p.Add(c, u(y)))
	cW = i(*B(p.Add(c, v(u(y))+4)))
	if cW != 1 {
		goto t
	}
	cX = m.G0
	bF = 144
	R = cX - bF
	m.G0 = R
	Y = 1
	cY = base.I32_div_s(h-a, bF)
	switch cY {
	case 0, 1:
		A = Y
		goto b
	case 2:
		goto au
	case 3:
		goto av
	case 4:
		goto aw
	case 5:
		goto ax
	default:
	}
	bG = a + 288
	c0 = Fn37252(m, a, a+144, bG, l2)
	c = m.M
	bH = 0
	aP = bG
	aQ = a + 432
	aS = bH
	aU = bH
	bI = aP
	S = aQ
	aR = aS
	aT = aU
ay:
	if S == h {
		A = 1
		goto b
	}
	c1 = Fn37251(m, l2, S, bI)
	c = m.M
	if c1 == 0 {
		bM = aT
		goto u
	}
	base.MemoryCopy(m, R, S, i(144))
	as = aR
az:
	aV = a + as
	base.MemoryCopy(m, aV+432, aV+288, i(144))
	if as != -288 {
		goto aA
	}
	bK = a
aB:
	base.MemoryCopy(m, bK, R, i(144))
	bL = aT + 1
	if bL != 8 {
		bM = bL
		goto u
	}
	A = base.B2i32(S+144 == h)
b:
	m.G0 = R + 144
	aW = 144
	w = h + aW
	c4 = m.G0
	T = c4 - aW
	m.G0 = T
	Z = 1
	c5 = base.I32_div_s(e-w, aW)
	switch c5 {
	case 0, 1:
		J = Z
		goto c
	case 2:
		goto aC
	case 3:
		goto aD
	case 4:
		goto aE
	case 5:
		goto aF
	default:
	}
	bO = h + 432
	c7 = Fn37252(m, w, h+288, bO, l2)
	c = m.M
	bP = 0
	aY = bO
	aZ = h + 576
	a1 = bP
	a3 = bP
	bQ = aY
	U = aZ
	a0 = a1
	a2 = a3
aG:
	if U == e {
		J = 1
		goto c
	}
	c8 = Fn37251(m, l2, U, bQ)
	c = m.M
	if c8 == 0 {
		bU = a2
		goto v
	}
	base.MemoryCopy(m, T, U, i(144))
	at = a0
aH:
	a4 = w + at
	base.MemoryCopy(m, a4+432, a4+288, i(144))
	if at != -288 {
		goto aI
	}
	bS = w
aJ:
	base.MemoryCopy(m, bS, T, i(144))
	bT = a2 + 1
	if bT != 8 {
		bU = bT
		goto v
	}
	J = base.B2i32(U+144 == e)
c:
	m.G0 = T + 144
	if J == 0 {
		goto aK
	}
	if A == 0 {
		af = a
		e = h
		ag = ar
		ah = aa
		goto k
	}
	goto a
M:
	ao = e
aL:
	if u(ao) <= u(an) {
		ap = ao
		goto n
	}
	aL = ao + -144
	cT = Fn37251(m, l2, aL, x)
	c = m.M
	if cT == 0 {
		ao = aL
		goto aL
	}
	ap = aL
	goto n
P:
	aq = X + -144
	if a == aq {
		goto aM
	}
	base.MemoryCopy(m, a, aq, i(144))
aM:
	base.MemoryCopy(m, aq, x, i(144))
	*B(p.Add(c, base.MemoryEA(m, v(u(y)), 4, 1))) = b(base.B2i32(u(ap) <= u(an)))
	*I(p.Add(c, u(y))) = aq
	m.G0 = x + 288
	goto at
t:
	Fn37250(m, a, h, l2, ar, bp)
	c = m.M
	af = h + 144
	ag = ar
	ah = 0
	goto k
av:
	c3 = Fn37252(m, a, a+144, h+-144, l2)
	c = m.M
	A = Y
	goto b
ax:
	Fn37254(m, a, a+144, a+288, a+432, h+-144, l2)
	c = m.M
	A = Y
	goto b
aw:
	Fn37253(m, a, a+144, a+288, h+-144, l2)
	c = m.M
	A = Y
	goto b
au:
	aO = h + -144
	cZ = Fn37251(m, l2, aO, a)
	c = m.M
	if cZ == 0 {
		A = Y
		goto b
	}
	base.MemoryCopy(m, R, a, i(144))
	base.MemoryCopy(m, a, aO, i(144))
	base.MemoryCopy(m, aO, R, i(144))
	A = Y
	goto b
u:
	bN = 144
	aP = S
	aQ = S + bN
	aS = aR + bN
	aU = bM
	bI = aP
	S = aQ
	aR = aS
	aT = aU
	goto ay
aN:
	bK = a + bJ + 432
	goto aB
aA:
	bJ = as + -144
	c2 = Fn37251(m, l2, R, aV+144)
	c = m.M
	if c2 != 0 {
		as = bJ
		goto az
	}
	goto aN
aK:
	if A == 0 {
		goto t
	}
	af = w
	ag = ar
	ah = aa
	goto k
aD:
	da = Fn37252(m, w, h+288, e+-144, l2)
	c = m.M
	J = Z
	goto c
aF:
	Fn37254(m, w, h+288, h+432, h+576, e+-144, l2)
	c = m.M
	J = Z
	goto c
aE:
	Fn37253(m, w, h+288, h+432, e+-144, l2)
	c = m.M
	J = Z
	goto c
aC:
	aX = e + -144
	c6 = Fn37251(m, l2, aX, w)
	c = m.M
	if c6 == 0 {
		J = Z
		goto c
	}
	base.MemoryCopy(m, T, w, i(144))
	base.MemoryCopy(m, w, aX, i(144))
	base.MemoryCopy(m, aX, T, i(144))
	J = Z
	goto c
v:
	bV = 144
	aY = U
	aZ = U + bV
	a1 = a0 + bV
	a3 = bU
	bQ = aY
	U = aZ
	a0 = a1
	a2 = a3
	goto aG
w:
	bS = w + bR + 432
	goto aJ
aI:
	bR = at + -144
	c9 = Fn37251(m, l2, T, a4+144)
	c = m.M
	if c9 != 0 {
		at = bR
		goto aH
	}
	goto w
	goto w
}
func Fn38814(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.M
	var bX, y, af, e, ag, ah, C, D, j, a, aa, ai, au, a5, av, a6 i
	var a7, bY, bZ, b0, aw, a8, k, E, b1, l, b2, a9, b3, b4, ba, K i
	var L, ax, b5, F, b6, b7, b8, b9, bb, N, O, P, ay, ca, z, cb i
	var cc, cd, ce, cf, ab, az, aA, aj, cg, ak, bc, bd, be, bf, ch, bg i
	var ci, ac, aB, aC, al, cj, V, bh, ck, cl, d, cm, n, cn, bi, co i
	var cp, bj, G, f, cq, o, cr, bk, cs, ct, H, bl, g, cu, q, cv i
	var bm, cw, cx, cy, r, cz, bn, cA, cB, cC, s, cD, bo, cE, cF, bp i
	var bq, br, cG, cH, cI, aD, cJ, t, cK, W, cL, bs, aE, cM, am, bt i
	var aF, cN, bu, ad, Q, bv, bw, bx, aG, cO, by, aH, cP, aI, cQ, x i
	var bz, aJ, an, cR, bA, aK, cS, ao, aL, cT, ap, X, ae, bB, bC, bD i
	var aM, cU, bE, aN, cV, aq, ar, h, cW, cX, bF, R, Y, cY, aO, cZ i
	var bG, c0, bH, bI, aP, S, aQ, aR, aS, aT, aU, c1, as, aV, bJ, c2 i
	var bK, bL, bM, bN, c3, A, aW, w, c4, T, Z, c5, aX, c6, bO, c7 i
	var bP, bQ, aY, U, aZ, a0, a1, a2, a3, c8, at, a4, bR, c9, bS, bT i
	var bU, bV, da, J, bW i
	_, _, _, _, _, _ = b6, cl, c0, c3, c7, da
	bX = m.G0
	y = bX - 160
	m.G0 = y
	af = l0
	e = l1
	ag = l3
	ah = l4
k:
	C = e + -480
	D = e + -320
	j = e + -160
	a = af
	aa = ah
	ai = 1 - ag
x:
	au = e - a
	a5 = base.I32_div_s(au, i(160))
	switch a5 {
	case 0, 1:
		goto a
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto A
	case 5:
		goto B
	default:
	}
	if 3839 < au {
		goto C
	}
	if aa&1 == 0 {
		goto D
	}
	cf = m.G0
	ab = cf - 160
	m.G0 = ab
	if a == e {
		goto m
	}
	az = 0
	aA = a
E:
	aj = aA + 160
	if aj == e {
		goto m
	}
	cg = Fn38815(m, l2, aj, aA)
	c = m.M
	if cg == 0 {
		goto F
	}
	base.MemoryCopy(m, ab, aj, i(160))
	ak = az
G:
	bc = a + ak
	bd = 160
	base.MemoryCopy(m, bc+bd, bc, bd)
	if ak != 0 {
		goto H
	}
	bg = a
I:
	base.MemoryCopy(m, bg, ab, i(160))
F:
	az = az + 160
	aA = aj
	goto E
J:
	m.G0 = y + 160
	return
a:
	goto J
K:
	cQ = m.G0
	x = cQ - 320
	m.G0 = x
	base.MemoryCopy(m, x, a, i(160))
	bz = 0
L:
	aJ = bz + 160
	an = aJ + a
	cR = Fn38815(m, l2, an, x)
	c = m.M
	if cR != 0 {
		bz = aJ
		goto L
	}
	if aJ == 160 {
		goto M
	}
	bA = e
N:
	aK = bA + -160
	cS = Fn38815(m, l2, aK, x)
	c = m.M
	if cS == 0 {
		bA = aK
		goto N
	}
	ap = aK
n:
	X = an
	ae = ap
O:
	if u(ae) <= u(X) {
		goto P
	}
	bB = 160
	base.MemoryCopy(m, x+bB, X, bB)
	base.MemoryCopy(m, X, ae, i(160))
	bC = 160
	base.MemoryCopy(m, ae, x+bC, bC)
	bD = X
Q:
	aM = bD + 160
	cU = Fn38815(m, l2, aM, x)
	c = m.M
	if cU != 0 {
		bD = aM
		goto Q
	}
	bE = ae
R:
	aN = bE + -160
	cV = Fn38815(m, l2, aN, x)
	c = m.M
	if cV == 0 {
		bE = aN
		goto R
	}
	X = aM
	ae = aN
	goto O
B:
	bb = 160
	N = a + bb
	O = a + 320
	P = a + 480
	ay = e + -160
	ca = m.G0
	z = ca - bb
	m.G0 = z
	Fn38817(m, a, N, O, P, l2)
	c = m.M
	cb = Fn38815(m, l2, ay, P)
	c = m.M
	if cb == 0 {
		goto j
	}
	base.MemoryCopy(m, z, P, i(160))
	base.MemoryCopy(m, P, ay, i(160))
	base.MemoryCopy(m, ay, z, i(160))
	cc = Fn38815(m, l2, P, O)
	c = m.M
	if cc == 0 {
		goto j
	}
	base.MemoryCopy(m, z, O, i(160))
	base.MemoryCopy(m, O, P, i(160))
	base.MemoryCopy(m, P, z, i(160))
	cd = Fn38815(m, l2, O, N)
	c = m.M
	if cd == 0 {
		goto j
	}
	base.MemoryCopy(m, z, N, i(160))
	base.MemoryCopy(m, N, O, i(160))
	base.MemoryCopy(m, O, z, i(160))
	ce = Fn38815(m, l2, N, a)
	c = m.M
	if ce == 0 {
		goto j
	}
	base.MemoryCopy(m, z, a, i(160))
	base.MemoryCopy(m, a, N, i(160))
	base.MemoryCopy(m, N, z, i(160))
j:
	m.G0 = z + 160
	goto a
A:
	ba = 160
	K = a + ba
	L = a + 320
	ax = e + -160
	b5 = m.G0
	F = b5 - ba
	m.G0 = F
	b6 = Fn38816(m, a, K, L, l2)
	c = m.M
	b7 = Fn38815(m, l2, ax, L)
	c = m.M
	if b7 == 0 {
		goto l
	}
	base.MemoryCopy(m, F, L, i(160))
	base.MemoryCopy(m, L, ax, i(160))
	base.MemoryCopy(m, ax, F, i(160))
	b8 = Fn38815(m, l2, L, K)
	c = m.M
	if b8 == 0 {
		goto l
	}
	base.MemoryCopy(m, F, K, i(160))
	base.MemoryCopy(m, K, L, i(160))
	base.MemoryCopy(m, L, F, i(160))
	b9 = Fn38815(m, l2, K, a)
	c = m.M
	if b9 == 0 {
		goto l
	}
	base.MemoryCopy(m, F, a, i(160))
	base.MemoryCopy(m, a, K, i(160))
	base.MemoryCopy(m, K, F, i(160))
l:
	m.G0 = F + 160
	goto a
z:
	a8 = 160
	k = a + a8
	E = e + -160
	b1 = m.G0
	l = b1 - a8
	m.G0 = l
	b2 = Fn38815(m, l2, k, a)
	c = m.M
	a9 = Fn38815(m, l2, E, k)
	c = m.M
	if b2 != 0 {
		goto S
	}
	if a9 == 0 {
		goto d
	}
	base.MemoryCopy(m, l, k, i(160))
	base.MemoryCopy(m, k, E, i(160))
	base.MemoryCopy(m, E, l, i(160))
	b3 = Fn38815(m, l2, k, a)
	c = m.M
	if b3 == 0 {
		goto d
	}
	base.MemoryCopy(m, l, a, i(160))
	base.MemoryCopy(m, a, k, i(160))
	base.MemoryCopy(m, k, l, i(160))
d:
	m.G0 = l + 160
	goto a
y:
	av = e + -160
	a6 = e + -124
	a7 = a + 36
	bY = Fn29683(m, a6, a7)
	c = m.M
	if bY == 0 {
		goto T
	}
	aw = 1
o:
	if aw == 0 {
		goto a
	}
	base.MemoryCopy(m, y, a, i(160))
	base.MemoryCopy(m, a, av, i(160))
	base.MemoryCopy(m, av, y, i(160))
	goto a
T:
	bZ = Fn29684(m, a6, a7)
	c = m.M
	if bZ == 0 {
		aw = 0
		goto o
	}
	b0 = Fn38825(m, av, a)
	c = m.M
	aw = b0
	goto o
S:
	if a9 != 0 {
		base.MemoryCopy(m, l, a, i(160))
		base.MemoryCopy(m, a, E, i(160))
		base.MemoryCopy(m, E, l, i(160))
		goto d
	}
	base.MemoryCopy(m, l, a, i(160))
	base.MemoryCopy(m, a, k, i(160))
	base.MemoryCopy(m, k, l, i(160))
	b4 = Fn38815(m, l2, E, k)
	c = m.M
	if b4 == 0 {
		goto d
	}
	base.MemoryCopy(m, l, k, i(160))
	base.MemoryCopy(m, k, E, i(160))
	base.MemoryCopy(m, E, l, i(160))
	goto d
C:
	if ai != 1 {
		goto U
	}
	if a == e {
		goto V
	}
	cl = Fn38826(m, a, e, e, l2)
	c = m.M
V:
	goto a
D:
	ci = m.G0
	ac = ci - 160
	m.G0 = ac
	if a == e {
		goto p
	}
	aB = a
	aC = a + -160
W:
	al = aB + 160
	if al == e {
		goto p
	}
	cj = Fn38815(m, l2, al, aB)
	c = m.M
	if cj == 0 {
		goto X
	}
	base.MemoryCopy(m, ac, al, i(160))
	V = aC
Y:
	bh = 160
	base.MemoryCopy(m, V+320, V+bh, bh)
	ck = Fn38815(m, l2, ac, V)
	c = m.M
	if ck != 0 {
		V = V + -160
		goto Y
	}
	bW = 160
	base.MemoryCopy(m, V+bW, ac, bW)
X:
	aB = al
	aC = aC + 160
	goto W
m:
	m.G0 = ab + 160
	goto a
Z:
	bg = bf + 160
	goto I
H:
	be = ak + -160
	bf = be + a
	ch = Fn38815(m, l2, ab, bf)
	c = m.M
	if ch != 0 {
		ak = be
		goto G
	}
	goto Z
p:
	m.G0 = ac + 160
	goto a
U:
	d = a + i(u(a5)>>1)*160
	if u(au) < 20481 {
		goto aa
	}
	cm = m.G0
	n = cm - 160
	m.G0 = n
	cn = Fn38815(m, l2, d, a)
	c = m.M
	bi = Fn38815(m, l2, j, d)
	c = m.M
	if cn != 0 {
		goto ab
	}
	if bi == 0 {
		goto e
	}
	base.MemoryCopy(m, n, d, i(160))
	base.MemoryCopy(m, d, j, i(160))
	base.MemoryCopy(m, j, n, i(160))
	co = Fn38815(m, l2, d, a)
	c = m.M
	if co == 0 {
		goto e
	}
	base.MemoryCopy(m, n, a, i(160))
	base.MemoryCopy(m, a, d, i(160))
	base.MemoryCopy(m, d, n, i(160))
e:
	m.G0 = n + 160
	bj = 160
	G = a + bj
	f = d + -160
	cq = m.G0
	o = cq - bj
	m.G0 = o
	cr = Fn38815(m, l2, f, G)
	c = m.M
	bk = Fn38815(m, l2, D, f)
	c = m.M
	if cr != 0 {
		goto ac
	}
	if bk == 0 {
		goto f
	}
	base.MemoryCopy(m, o, f, i(160))
	base.MemoryCopy(m, f, D, i(160))
	base.MemoryCopy(m, D, o, i(160))
	cs = Fn38815(m, l2, f, G)
	c = m.M
	if cs == 0 {
		goto f
	}
	base.MemoryCopy(m, o, G, i(160))
	base.MemoryCopy(m, G, f, i(160))
	base.MemoryCopy(m, f, o, i(160))
f:
	m.G0 = o + 160
	H = a + 320
	bl = 160
	g = d + bl
	cu = m.G0
	q = cu - bl
	m.G0 = q
	cv = Fn38815(m, l2, g, H)
	c = m.M
	bm = Fn38815(m, l2, C, g)
	c = m.M
	if cv != 0 {
		goto ad
	}
	if bm == 0 {
		goto g
	}
	base.MemoryCopy(m, q, g, i(160))
	base.MemoryCopy(m, g, C, i(160))
	base.MemoryCopy(m, C, q, i(160))
	cw = Fn38815(m, l2, g, H)
	c = m.M
	if cw == 0 {
		goto g
	}
	base.MemoryCopy(m, q, H, i(160))
	base.MemoryCopy(m, H, g, i(160))
	base.MemoryCopy(m, g, q, i(160))
g:
	m.G0 = q + 160
	cy = m.G0
	r = cy - 160
	m.G0 = r
	cz = Fn38815(m, l2, d, f)
	c = m.M
	bn = Fn38815(m, l2, g, d)
	c = m.M
	if cz != 0 {
		goto ae
	}
	if bn == 0 {
		goto h
	}
	base.MemoryCopy(m, r, d, i(160))
	base.MemoryCopy(m, d, g, i(160))
	base.MemoryCopy(m, g, r, i(160))
	cA = Fn38815(m, l2, d, f)
	c = m.M
	if cA == 0 {
		goto h
	}
	base.MemoryCopy(m, r, f, i(160))
	base.MemoryCopy(m, f, d, i(160))
	base.MemoryCopy(m, d, r, i(160))
h:
	m.G0 = r + 160
	base.MemoryCopy(m, y, a, i(160))
	base.MemoryCopy(m, a, d, i(160))
	base.MemoryCopy(m, d, y, i(160))
af:
	bp = aa & 1
	if bp != 0 {
		goto q
	}
	bq = a + -124
	br = a + 36
	cG = Fn29683(m, bq, br)
	c = m.M
	if cG == 0 {
		goto ag
	}
	aD = 1
r:
	if aD != 0 {
		goto q
	}
	cJ = m.G0
	t = cJ - 320
	m.G0 = t
	base.MemoryCopy(m, t, a, i(160))
	cK = Fn38815(m, l2, t, e+-160)
	c = m.M
	if cK != 0 {
		goto ah
	}
	W = a + 160
ai:
	if u(e) <= u(W) {
		am = W
		goto s
	}
	cL = Fn38815(m, l2, t, W)
	c = m.M
	if cL == 0 {
		W = W + 160
		goto ai
	}
	am = W
s:
	if u(e) <= u(am) {
		bu = e
		goto aj
	}
	bt = e
ak:
	aF = bt + -160
	cN = Fn38815(m, l2, t, aF)
	c = m.M
	if cN != 0 {
		bt = aF
		goto ak
	}
	bu = aF
aj:
	ad = bu
	Q = am
al:
	if u(ad) <= u(Q) {
		goto am
	}
	bv = 160
	base.MemoryCopy(m, t+bv, Q, bv)
	base.MemoryCopy(m, Q, ad, i(160))
	bw = 160
	base.MemoryCopy(m, ad, t+bw, bw)
	bx = Q
an:
	aG = bx + 160
	cO = Fn38815(m, l2, t, aG)
	c = m.M
	if cO == 0 {
		bx = aG
		goto an
	}
	by = ad
ao:
	aH = by + -160
	cP = Fn38815(m, l2, t, aH)
	c = m.M
	if cP != 0 {
		by = aH
		goto ao
	}
	ad = aH
	Q = aG
	goto al
aa:
	cC = m.G0
	s = cC - 160
	m.G0 = s
	cD = Fn38815(m, l2, a, d)
	c = m.M
	bo = Fn38815(m, l2, j, a)
	c = m.M
	if cD != 0 {
		goto ap
	}
	if bo == 0 {
		goto i
	}
	base.MemoryCopy(m, s, a, i(160))
	base.MemoryCopy(m, a, j, i(160))
	base.MemoryCopy(m, j, s, i(160))
	cE = Fn38815(m, l2, a, d)
	c = m.M
	if cE == 0 {
		goto i
	}
	base.MemoryCopy(m, s, d, i(160))
	base.MemoryCopy(m, d, a, i(160))
	base.MemoryCopy(m, a, s, i(160))
i:
	m.G0 = s + 160
	goto af
ab:
	if bi != 0 {
		base.MemoryCopy(m, n, a, i(160))
		base.MemoryCopy(m, a, j, i(160))
		base.MemoryCopy(m, j, n, i(160))
		goto e
	}
	base.MemoryCopy(m, n, a, i(160))
	base.MemoryCopy(m, a, d, i(160))
	base.MemoryCopy(m, d, n, i(160))
	cp = Fn38815(m, l2, j, d)
	c = m.M
	if cp == 0 {
		goto e
	}
	base.MemoryCopy(m, n, d, i(160))
	base.MemoryCopy(m, d, j, i(160))
	base.MemoryCopy(m, j, n, i(160))
	goto e
ac:
	if bk != 0 {
		base.MemoryCopy(m, o, G, i(160))
		base.MemoryCopy(m, G, D, i(160))
		base.MemoryCopy(m, D, o, i(160))
		goto f
	}
	base.MemoryCopy(m, o, G, i(160))
	base.MemoryCopy(m, G, f, i(160))
	base.MemoryCopy(m, f, o, i(160))
	ct = Fn38815(m, l2, D, f)
	c = m.M
	if ct == 0 {
		goto f
	}
	base.MemoryCopy(m, o, f, i(160))
	base.MemoryCopy(m, f, D, i(160))
	base.MemoryCopy(m, D, o, i(160))
	goto f
ad:
	if bm != 0 {
		base.MemoryCopy(m, q, H, i(160))
		base.MemoryCopy(m, H, C, i(160))
		base.MemoryCopy(m, C, q, i(160))
		goto g
	}
	base.MemoryCopy(m, q, H, i(160))
	base.MemoryCopy(m, H, g, i(160))
	base.MemoryCopy(m, g, q, i(160))
	cx = Fn38815(m, l2, C, g)
	c = m.M
	if cx == 0 {
		goto g
	}
	base.MemoryCopy(m, q, g, i(160))
	base.MemoryCopy(m, g, C, i(160))
	base.MemoryCopy(m, C, q, i(160))
	goto g
ae:
	if bn != 0 {
		base.MemoryCopy(m, r, f, i(160))
		base.MemoryCopy(m, f, g, i(160))
		base.MemoryCopy(m, g, r, i(160))
		goto h
	}
	base.MemoryCopy(m, r, f, i(160))
	base.MemoryCopy(m, f, d, i(160))
	base.MemoryCopy(m, d, r, i(160))
	cB = Fn38815(m, l2, g, d)
	c = m.M
	if cB == 0 {
		goto h
	}
	base.MemoryCopy(m, r, d, i(160))
	base.MemoryCopy(m, d, g, i(160))
	base.MemoryCopy(m, g, r, i(160))
	goto h
ap:
	if bo != 0 {
		base.MemoryCopy(m, s, d, i(160))
		base.MemoryCopy(m, d, j, i(160))
		base.MemoryCopy(m, j, s, i(160))
		goto i
	}
	base.MemoryCopy(m, s, d, i(160))
	base.MemoryCopy(m, d, a, i(160))
	base.MemoryCopy(m, a, s, i(160))
	cF = Fn38815(m, l2, j, a)
	c = m.M
	if cF == 0 {
		goto i
	}
	base.MemoryCopy(m, s, a, i(160))
	base.MemoryCopy(m, a, j, i(160))
	base.MemoryCopy(m, j, s, i(160))
	goto i
q:
	goto K
ag:
	cH = Fn29684(m, bq, br)
	c = m.M
	if cH == 0 {
		aD = 0
		goto r
	}
	cI = Fn38825(m, a+-160, a)
	c = m.M
	aD = cI
	goto r
aq:
	a = Q
	aa = 0
	ai = ai + 1
	goto x
ah:
	bs = a
ar:
	aE = bs + 160
	cM = Fn38815(m, l2, t, aE)
	c = m.M
	if cM == 0 {
		bs = aE
		goto ar
	}
	am = aE
	goto s
am:
	aI = Q + -160
	if a == aI {
		goto as
	}
	base.MemoryCopy(m, a, aI, i(160))
as:
	base.MemoryCopy(m, aI, t, i(160))
	m.G0 = t + 320
	goto aq
at:
	ar = 0 - ai
	h = *I(p.Add(c, u(y)))
	cW = i(*B(p.Add(c, v(u(y))+4)))
	if cW != 1 {
		goto t
	}
	cX = m.G0
	bF = 160
	R = cX - bF
	m.G0 = R
	Y = 1
	cY = base.I32_div_s(h-a, bF)
	switch cY {
	case 0, 1:
		A = Y
		goto b
	case 2:
		goto au
	case 3:
		goto av
	case 4:
		goto aw
	case 5:
		goto ax
	default:
	}
	bG = a + 320
	c0 = Fn38816(m, a, a+160, bG, l2)
	c = m.M
	bH = 0
	aP = bG
	aQ = a + 480
	aS = bH
	aU = bH
	bI = aP
	S = aQ
	aR = aS
	aT = aU
ay:
	if S == h {
		A = 1
		goto b
	}
	c1 = Fn38815(m, l2, S, bI)
	c = m.M
	if c1 == 0 {
		bM = aT
		goto u
	}
	base.MemoryCopy(m, R, S, i(160))
	as = aR
az:
	aV = a + as
	base.MemoryCopy(m, aV+480, aV+320, i(160))
	if as != -320 {
		goto aA
	}
	bK = a
aB:
	base.MemoryCopy(m, bK, R, i(160))
	bL = aT + 1
	if bL != 8 {
		bM = bL
		goto u
	}
	A = base.B2i32(S+160 == h)
b:
	m.G0 = R + 160
	aW = 160
	w = h + aW
	c4 = m.G0
	T = c4 - aW
	m.G0 = T
	Z = 1
	c5 = base.I32_div_s(e-w, aW)
	switch c5 {
	case 0, 1:
		J = Z
		goto c
	case 2:
		goto aC
	case 3:
		goto aD
	case 4:
		goto aE
	case 5:
		goto aF
	default:
	}
	bO = h + 480
	c7 = Fn38816(m, w, h+320, bO, l2)
	c = m.M
	bP = 0
	aY = bO
	aZ = h + 640
	a1 = bP
	a3 = bP
	bQ = aY
	U = aZ
	a0 = a1
	a2 = a3
aG:
	if U == e {
		J = 1
		goto c
	}
	c8 = Fn38815(m, l2, U, bQ)
	c = m.M
	if c8 == 0 {
		bU = a2
		goto v
	}
	base.MemoryCopy(m, T, U, i(160))
	at = a0
aH:
	a4 = w + at
	base.MemoryCopy(m, a4+480, a4+320, i(160))
	if at != -320 {
		goto aI
	}
	bS = w
aJ:
	base.MemoryCopy(m, bS, T, i(160))
	bT = a2 + 1
	if bT != 8 {
		bU = bT
		goto v
	}
	J = base.B2i32(U+160 == e)
c:
	m.G0 = T + 160
	if J == 0 {
		goto aK
	}
	if A == 0 {
		af = a
		e = h
		ag = ar
		ah = aa
		goto k
	}
	goto a
M:
	ao = e
aL:
	if u(ao) <= u(an) {
		ap = ao
		goto n
	}
	aL = ao + -160
	cT = Fn38815(m, l2, aL, x)
	c = m.M
	if cT == 0 {
		ao = aL
		goto aL
	}
	ap = aL
	goto n
P:
	aq = X + -160
	if a == aq {
		goto aM
	}
	base.MemoryCopy(m, a, aq, i(160))
aM:
	base.MemoryCopy(m, aq, x, i(160))
	*B(p.Add(c, base.MemoryEA(m, v(u(y)), 4, 1))) = b(base.B2i32(u(ap) <= u(an)))
	*I(p.Add(c, u(y))) = aq
	m.G0 = x + 320
	goto at
t:
	Fn38814(m, a, h, l2, ar, bp)
	c = m.M
	af = h + 160
	ag = ar
	ah = 0
	goto k
av:
	c3 = Fn38816(m, a, a+160, h+-160, l2)
	c = m.M
	A = Y
	goto b
ax:
	Fn38818(m, a, a+160, a+320, a+480, h+-160, l2)
	c = m.M
	A = Y
	goto b
aw:
	Fn38817(m, a, a+160, a+320, h+-160, l2)
	c = m.M
	A = Y
	goto b
au:
	aO = h + -160
	cZ = Fn38815(m, l2, aO, a)
	c = m.M
	if cZ == 0 {
		A = Y
		goto b
	}
	base.MemoryCopy(m, R, a, i(160))
	base.MemoryCopy(m, a, aO, i(160))
	base.MemoryCopy(m, aO, R, i(160))
	A = Y
	goto b
u:
	bN = 160
	aP = S
	aQ = S + bN
	aS = aR + bN
	aU = bM
	bI = aP
	S = aQ
	aR = aS
	aT = aU
	goto ay
aN:
	bK = a + bJ + 480
	goto aB
aA:
	bJ = as + -160
	c2 = Fn38815(m, l2, R, aV+160)
	c = m.M
	if c2 != 0 {
		as = bJ
		goto az
	}
	goto aN
aK:
	if A == 0 {
		goto t
	}
	af = w
	ag = ar
	ah = aa
	goto k
aD:
	da = Fn38816(m, w, h+320, e+-160, l2)
	c = m.M
	J = Z
	goto c
aF:
	Fn38818(m, w, h+320, h+480, h+640, e+-160, l2)
	c = m.M
	J = Z
	goto c
aE:
	Fn38817(m, w, h+320, h+480, e+-160, l2)
	c = m.M
	J = Z
	goto c
aC:
	aX = e + -160
	c6 = Fn38815(m, l2, aX, w)
	c = m.M
	if c6 == 0 {
		J = Z
		goto c
	}
	base.MemoryCopy(m, T, w, i(160))
	base.MemoryCopy(m, w, aX, i(160))
	base.MemoryCopy(m, aX, T, i(160))
	J = Z
	goto c
v:
	bV = 160
	aY = U
	aZ = U + bV
	a1 = a0 + bV
	a3 = bU
	bQ = aY
	U = aZ
	a0 = a1
	a2 = a3
	goto aG
w:
	bS = w + bR + 480
	goto aJ
aI:
	bR = at + -160
	c9 = Fn38815(m, l2, T, a4+160)
	c = m.M
	if c9 != 0 {
		at = bR
		goto aH
	}
	goto w
	goto w
}
func Fn39064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.M
	var bX, y, af, e, ag, ah, C, D, j, a, aa, ai, au, a5, av, a6 i
	var a7, bY, bZ, b0, aw, a8, k, E, b1, l, b2, a9, b3, b4, ba, K i
	var L, ax, b5, F, b6, b7, b8, b9, bb, N, O, P, ay, ca, z, cb i
	var cc, cd, ce, cf, ab, az, aA, aj, cg, ak, bc, bd, be, bf, ch, bg i
	var ci, ac, aB, aC, al, cj, V, bh, ck, cl, d, cm, n, cn, bi, co i
	var cp, bj, G, f, cq, o, cr, bk, cs, ct, H, bl, g, cu, q, cv i
	var bm, cw, cx, cy, r, cz, bn, cA, cB, cC, s, cD, bo, cE, cF, bp i
	var bq, br, cG, cH, cI, aD, cJ, t, cK, W, cL, bs, aE, cM, am, bt i
	var aF, cN, bu, ad, Q, bv, bw, bx, aG, cO, by, aH, cP, aI, cQ, x i
	var bz, aJ, an, cR, bA, aK, cS, ao, aL, cT, ap, X, ae, bB, bC, bD i
	var aM, cU, bE, aN, cV, aq, ar, h, cW, cX, bF, R, Y, cY, aO, cZ i
	var bG, c0, bH, bI, aP, S, aQ, aR, aS, aT, aU, c1, as, aV, bJ, c2 i
	var bK, bL, bM, bN, c3, A, aW, w, c4, T, Z, c5, aX, c6, bO, c7 i
	var bP, bQ, aY, U, aZ, a0, a1, a2, a3, c8, at, a4, bR, c9, bS, bT i
	var bU, bV, da, J, bW i
	_, _, _, _, _, _ = b6, cl, c0, c3, c7, da
	bX = m.G0
	y = bX - 160
	m.G0 = y
	af = l0
	e = l1
	ag = l3
	ah = l4
k:
	C = e + -480
	D = e + -320
	j = e + -160
	a = af
	aa = ah
	ai = 1 - ag
x:
	au = e - a
	a5 = base.I32_div_s(au, i(160))
	switch a5 {
	case 0, 1:
		goto a
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto A
	case 5:
		goto B
	default:
	}
	if 3839 < au {
		goto C
	}
	if aa&1 == 0 {
		goto D
	}
	cf = m.G0
	ab = cf - 160
	m.G0 = ab
	if a == e {
		goto m
	}
	az = 0
	aA = a
E:
	aj = aA + 160
	if aj == e {
		goto m
	}
	cg = Fn39065(m, l2, aj, aA)
	c = m.M
	if cg == 0 {
		goto F
	}
	base.MemoryCopy(m, ab, aj, i(160))
	ak = az
G:
	bc = a + ak
	bd = 160
	base.MemoryCopy(m, bc+bd, bc, bd)
	if ak != 0 {
		goto H
	}
	bg = a
I:
	base.MemoryCopy(m, bg, ab, i(160))
F:
	az = az + 160
	aA = aj
	goto E
J:
	m.G0 = y + 160
	return
a:
	goto J
K:
	cQ = m.G0
	x = cQ - 320
	m.G0 = x
	base.MemoryCopy(m, x, a, i(160))
	bz = 0
L:
	aJ = bz + 160
	an = aJ + a
	cR = Fn39065(m, l2, an, x)
	c = m.M
	if cR != 0 {
		bz = aJ
		goto L
	}
	if aJ == 160 {
		goto M
	}
	bA = e
N:
	aK = bA + -160
	cS = Fn39065(m, l2, aK, x)
	c = m.M
	if cS == 0 {
		bA = aK
		goto N
	}
	ap = aK
n:
	X = an
	ae = ap
O:
	if u(ae) <= u(X) {
		goto P
	}
	bB = 160
	base.MemoryCopy(m, x+bB, X, bB)
	base.MemoryCopy(m, X, ae, i(160))
	bC = 160
	base.MemoryCopy(m, ae, x+bC, bC)
	bD = X
Q:
	aM = bD + 160
	cU = Fn39065(m, l2, aM, x)
	c = m.M
	if cU != 0 {
		bD = aM
		goto Q
	}
	bE = ae
R:
	aN = bE + -160
	cV = Fn39065(m, l2, aN, x)
	c = m.M
	if cV == 0 {
		bE = aN
		goto R
	}
	X = aM
	ae = aN
	goto O
B:
	bb = 160
	N = a + bb
	O = a + 320
	P = a + 480
	ay = e + -160
	ca = m.G0
	z = ca - bb
	m.G0 = z
	Fn39067(m, a, N, O, P, l2)
	c = m.M
	cb = Fn39065(m, l2, ay, P)
	c = m.M
	if cb == 0 {
		goto j
	}
	base.MemoryCopy(m, z, P, i(160))
	base.MemoryCopy(m, P, ay, i(160))
	base.MemoryCopy(m, ay, z, i(160))
	cc = Fn39065(m, l2, P, O)
	c = m.M
	if cc == 0 {
		goto j
	}
	base.MemoryCopy(m, z, O, i(160))
	base.MemoryCopy(m, O, P, i(160))
	base.MemoryCopy(m, P, z, i(160))
	cd = Fn39065(m, l2, O, N)
	c = m.M
	if cd == 0 {
		goto j
	}
	base.MemoryCopy(m, z, N, i(160))
	base.MemoryCopy(m, N, O, i(160))
	base.MemoryCopy(m, O, z, i(160))
	ce = Fn39065(m, l2, N, a)
	c = m.M
	if ce == 0 {
		goto j
	}
	base.MemoryCopy(m, z, a, i(160))
	base.MemoryCopy(m, a, N, i(160))
	base.MemoryCopy(m, N, z, i(160))
j:
	m.G0 = z + 160
	goto a
A:
	ba = 160
	K = a + ba
	L = a + 320
	ax = e + -160
	b5 = m.G0
	F = b5 - ba
	m.G0 = F
	b6 = Fn39066(m, a, K, L, l2)
	c = m.M
	b7 = Fn39065(m, l2, ax, L)
	c = m.M
	if b7 == 0 {
		goto l
	}
	base.MemoryCopy(m, F, L, i(160))
	base.MemoryCopy(m, L, ax, i(160))
	base.MemoryCopy(m, ax, F, i(160))
	b8 = Fn39065(m, l2, L, K)
	c = m.M
	if b8 == 0 {
		goto l
	}
	base.MemoryCopy(m, F, K, i(160))
	base.MemoryCopy(m, K, L, i(160))
	base.MemoryCopy(m, L, F, i(160))
	b9 = Fn39065(m, l2, K, a)
	c = m.M
	if b9 == 0 {
		goto l
	}
	base.MemoryCopy(m, F, a, i(160))
	base.MemoryCopy(m, a, K, i(160))
	base.MemoryCopy(m, K, F, i(160))
l:
	m.G0 = F + 160
	goto a
z:
	a8 = 160
	k = a + a8
	E = e + -160
	b1 = m.G0
	l = b1 - a8
	m.G0 = l
	b2 = Fn39065(m, l2, k, a)
	c = m.M
	a9 = Fn39065(m, l2, E, k)
	c = m.M
	if b2 != 0 {
		goto S
	}
	if a9 == 0 {
		goto d
	}
	base.MemoryCopy(m, l, k, i(160))
	base.MemoryCopy(m, k, E, i(160))
	base.MemoryCopy(m, E, l, i(160))
	b3 = Fn39065(m, l2, k, a)
	c = m.M
	if b3 == 0 {
		goto d
	}
	base.MemoryCopy(m, l, a, i(160))
	base.MemoryCopy(m, a, k, i(160))
	base.MemoryCopy(m, k, l, i(160))
d:
	m.G0 = l + 160
	goto a
y:
	av = e + -160
	a6 = e + -124
	a7 = a + 36
	bY = Fn29683(m, a6, a7)
	c = m.M
	if bY == 0 {
		goto T
	}
	aw = 1
o:
	if aw == 0 {
		goto a
	}
	base.MemoryCopy(m, y, a, i(160))
	base.MemoryCopy(m, a, av, i(160))
	base.MemoryCopy(m, av, y, i(160))
	goto a
T:
	bZ = Fn29684(m, a6, a7)
	c = m.M
	if bZ == 0 {
		aw = 0
		goto o
	}
	b0 = Fn39075(m, av, a)
	c = m.M
	aw = b0
	goto o
S:
	if a9 != 0 {
		base.MemoryCopy(m, l, a, i(160))
		base.MemoryCopy(m, a, E, i(160))
		base.MemoryCopy(m, E, l, i(160))
		goto d
	}
	base.MemoryCopy(m, l, a, i(160))
	base.MemoryCopy(m, a, k, i(160))
	base.MemoryCopy(m, k, l, i(160))
	b4 = Fn39065(m, l2, E, k)
	c = m.M
	if b4 == 0 {
		goto d
	}
	base.MemoryCopy(m, l, k, i(160))
	base.MemoryCopy(m, k, E, i(160))
	base.MemoryCopy(m, E, l, i(160))
	goto d
C:
	if ai != 1 {
		goto U
	}
	if a == e {
		goto V
	}
	cl = Fn39076(m, a, e, e, l2)
	c = m.M
V:
	goto a
D:
	ci = m.G0
	ac = ci - 160
	m.G0 = ac
	if a == e {
		goto p
	}
	aB = a
	aC = a + -160
W:
	al = aB + 160
	if al == e {
		goto p
	}
	cj = Fn39065(m, l2, al, aB)
	c = m.M
	if cj == 0 {
		goto X
	}
	base.MemoryCopy(m, ac, al, i(160))
	V = aC
Y:
	bh = 160
	base.MemoryCopy(m, V+320, V+bh, bh)
	ck = Fn39065(m, l2, ac, V)
	c = m.M
	if ck != 0 {
		V = V + -160
		goto Y
	}
	bW = 160
	base.MemoryCopy(m, V+bW, ac, bW)
X:
	aB = al
	aC = aC + 160
	goto W
m:
	m.G0 = ab + 160
	goto a
Z:
	bg = bf + 160
	goto I
H:
	be = ak + -160
	bf = be + a
	ch = Fn39065(m, l2, ab, bf)
	c = m.M
	if ch != 0 {
		ak = be
		goto G
	}
	goto Z
p:
	m.G0 = ac + 160
	goto a
U:
	d = a + i(u(a5)>>1)*160
	if u(au) < 20481 {
		goto aa
	}
	cm = m.G0
	n = cm - 160
	m.G0 = n
	cn = Fn39065(m, l2, d, a)
	c = m.M
	bi = Fn39065(m, l2, j, d)
	c = m.M
	if cn != 0 {
		goto ab
	}
	if bi == 0 {
		goto e
	}
	base.MemoryCopy(m, n, d, i(160))
	base.MemoryCopy(m, d, j, i(160))
	base.MemoryCopy(m, j, n, i(160))
	co = Fn39065(m, l2, d, a)
	c = m.M
	if co == 0 {
		goto e
	}
	base.MemoryCopy(m, n, a, i(160))
	base.MemoryCopy(m, a, d, i(160))
	base.MemoryCopy(m, d, n, i(160))
e:
	m.G0 = n + 160
	bj = 160
	G = a + bj
	f = d + -160
	cq = m.G0
	o = cq - bj
	m.G0 = o
	cr = Fn39065(m, l2, f, G)
	c = m.M
	bk = Fn39065(m, l2, D, f)
	c = m.M
	if cr != 0 {
		goto ac
	}
	if bk == 0 {
		goto f
	}
	base.MemoryCopy(m, o, f, i(160))
	base.MemoryCopy(m, f, D, i(160))
	base.MemoryCopy(m, D, o, i(160))
	cs = Fn39065(m, l2, f, G)
	c = m.M
	if cs == 0 {
		goto f
	}
	base.MemoryCopy(m, o, G, i(160))
	base.MemoryCopy(m, G, f, i(160))
	base.MemoryCopy(m, f, o, i(160))
f:
	m.G0 = o + 160
	H = a + 320
	bl = 160
	g = d + bl
	cu = m.G0
	q = cu - bl
	m.G0 = q
	cv = Fn39065(m, l2, g, H)
	c = m.M
	bm = Fn39065(m, l2, C, g)
	c = m.M
	if cv != 0 {
		goto ad
	}
	if bm == 0 {
		goto g
	}
	base.MemoryCopy(m, q, g, i(160))
	base.MemoryCopy(m, g, C, i(160))
	base.MemoryCopy(m, C, q, i(160))
	cw = Fn39065(m, l2, g, H)
	c = m.M
	if cw == 0 {
		goto g
	}
	base.MemoryCopy(m, q, H, i(160))
	base.MemoryCopy(m, H, g, i(160))
	base.MemoryCopy(m, g, q, i(160))
g:
	m.G0 = q + 160
	cy = m.G0
	r = cy - 160
	m.G0 = r
	cz = Fn39065(m, l2, d, f)
	c = m.M
	bn = Fn39065(m, l2, g, d)
	c = m.M
	if cz != 0 {
		goto ae
	}
	if bn == 0 {
		goto h
	}
	base.MemoryCopy(m, r, d, i(160))
	base.MemoryCopy(m, d, g, i(160))
	base.MemoryCopy(m, g, r, i(160))
	cA = Fn39065(m, l2, d, f)
	c = m.M
	if cA == 0 {
		goto h
	}
	base.MemoryCopy(m, r, f, i(160))
	base.MemoryCopy(m, f, d, i(160))
	base.MemoryCopy(m, d, r, i(160))
h:
	m.G0 = r + 160
	base.MemoryCopy(m, y, a, i(160))
	base.MemoryCopy(m, a, d, i(160))
	base.MemoryCopy(m, d, y, i(160))
af:
	bp = aa & 1
	if bp != 0 {
		goto q
	}
	bq = a + -124
	br = a + 36
	cG = Fn29683(m, bq, br)
	c = m.M
	if cG == 0 {
		goto ag
	}
	aD = 1
r:
	if aD != 0 {
		goto q
	}
	cJ = m.G0
	t = cJ - 320
	m.G0 = t
	base.MemoryCopy(m, t, a, i(160))
	cK = Fn39065(m, l2, t, e+-160)
	c = m.M
	if cK != 0 {
		goto ah
	}
	W = a + 160
ai:
	if u(e) <= u(W) {
		am = W
		goto s
	}
	cL = Fn39065(m, l2, t, W)
	c = m.M
	if cL == 0 {
		W = W + 160
		goto ai
	}
	am = W
s:
	if u(e) <= u(am) {
		bu = e
		goto aj
	}
	bt = e
ak:
	aF = bt + -160
	cN = Fn39065(m, l2, t, aF)
	c = m.M
	if cN != 0 {
		bt = aF
		goto ak
	}
	bu = aF
aj:
	ad = bu
	Q = am
al:
	if u(ad) <= u(Q) {
		goto am
	}
	bv = 160
	base.MemoryCopy(m, t+bv, Q, bv)
	base.MemoryCopy(m, Q, ad, i(160))
	bw = 160
	base.MemoryCopy(m, ad, t+bw, bw)
	bx = Q
an:
	aG = bx + 160
	cO = Fn39065(m, l2, t, aG)
	c = m.M
	if cO == 0 {
		bx = aG
		goto an
	}
	by = ad
ao:
	aH = by + -160
	cP = Fn39065(m, l2, t, aH)
	c = m.M
	if cP != 0 {
		by = aH
		goto ao
	}
	ad = aH
	Q = aG
	goto al
aa:
	cC = m.G0
	s = cC - 160
	m.G0 = s
	cD = Fn39065(m, l2, a, d)
	c = m.M
	bo = Fn39065(m, l2, j, a)
	c = m.M
	if cD != 0 {
		goto ap
	}
	if bo == 0 {
		goto i
	}
	base.MemoryCopy(m, s, a, i(160))
	base.MemoryCopy(m, a, j, i(160))
	base.MemoryCopy(m, j, s, i(160))
	cE = Fn39065(m, l2, a, d)
	c = m.M
	if cE == 0 {
		goto i
	}
	base.MemoryCopy(m, s, d, i(160))
	base.MemoryCopy(m, d, a, i(160))
	base.MemoryCopy(m, a, s, i(160))
i:
	m.G0 = s + 160
	goto af
ab:
	if bi != 0 {
		base.MemoryCopy(m, n, a, i(160))
		base.MemoryCopy(m, a, j, i(160))
		base.MemoryCopy(m, j, n, i(160))
		goto e
	}
	base.MemoryCopy(m, n, a, i(160))
	base.MemoryCopy(m, a, d, i(160))
	base.MemoryCopy(m, d, n, i(160))
	cp = Fn39065(m, l2, j, d)
	c = m.M
	if cp == 0 {
		goto e
	}
	base.MemoryCopy(m, n, d, i(160))
	base.MemoryCopy(m, d, j, i(160))
	base.MemoryCopy(m, j, n, i(160))
	goto e
ac:
	if bk != 0 {
		base.MemoryCopy(m, o, G, i(160))
		base.MemoryCopy(m, G, D, i(160))
		base.MemoryCopy(m, D, o, i(160))
		goto f
	}
	base.MemoryCopy(m, o, G, i(160))
	base.MemoryCopy(m, G, f, i(160))
	base.MemoryCopy(m, f, o, i(160))
	ct = Fn39065(m, l2, D, f)
	c = m.M
	if ct == 0 {
		goto f
	}
	base.MemoryCopy(m, o, f, i(160))
	base.MemoryCopy(m, f, D, i(160))
	base.MemoryCopy(m, D, o, i(160))
	goto f
ad:
	if bm != 0 {
		base.MemoryCopy(m, q, H, i(160))
		base.MemoryCopy(m, H, C, i(160))
		base.MemoryCopy(m, C, q, i(160))
		goto g
	}
	base.MemoryCopy(m, q, H, i(160))
	base.MemoryCopy(m, H, g, i(160))
	base.MemoryCopy(m, g, q, i(160))
	cx = Fn39065(m, l2, C, g)
	c = m.M
	if cx == 0 {
		goto g
	}
	base.MemoryCopy(m, q, g, i(160))
	base.MemoryCopy(m, g, C, i(160))
	base.MemoryCopy(m, C, q, i(160))
	goto g
ae:
	if bn != 0 {
		base.MemoryCopy(m, r, f, i(160))
		base.MemoryCopy(m, f, g, i(160))
		base.MemoryCopy(m, g, r, i(160))
		goto h
	}
	base.MemoryCopy(m, r, f, i(160))
	base.MemoryCopy(m, f, d, i(160))
	base.MemoryCopy(m, d, r, i(160))
	cB = Fn39065(m, l2, g, d)
	c = m.M
	if cB == 0 {
		goto h
	}
	base.MemoryCopy(m, r, d, i(160))
	base.MemoryCopy(m, d, g, i(160))
	base.MemoryCopy(m, g, r, i(160))
	goto h
ap:
	if bo != 0 {
		base.MemoryCopy(m, s, d, i(160))
		base.MemoryCopy(m, d, j, i(160))
		base.MemoryCopy(m, j, s, i(160))
		goto i
	}
	base.MemoryCopy(m, s, d, i(160))
	base.MemoryCopy(m, d, a, i(160))
	base.MemoryCopy(m, a, s, i(160))
	cF = Fn39065(m, l2, j, a)
	c = m.M
	if cF == 0 {
		goto i
	}
	base.MemoryCopy(m, s, a, i(160))
	base.MemoryCopy(m, a, j, i(160))
	base.MemoryCopy(m, j, s, i(160))
	goto i
q:
	goto K
ag:
	cH = Fn29684(m, bq, br)
	c = m.M
	if cH == 0 {
		aD = 0
		goto r
	}
	cI = Fn39075(m, a+-160, a)
	c = m.M
	aD = cI
	goto r
aq:
	a = Q
	aa = 0
	ai = ai + 1
	goto x
ah:
	bs = a
ar:
	aE = bs + 160
	cM = Fn39065(m, l2, t, aE)
	c = m.M
	if cM == 0 {
		bs = aE
		goto ar
	}
	am = aE
	goto s
am:
	aI = Q + -160
	if a == aI {
		goto as
	}
	base.MemoryCopy(m, a, aI, i(160))
as:
	base.MemoryCopy(m, aI, t, i(160))
	m.G0 = t + 320
	goto aq
at:
	ar = 0 - ai
	h = *I(p.Add(c, u(y)))
	cW = i(*B(p.Add(c, v(u(y))+4)))
	if cW != 1 {
		goto t
	}
	cX = m.G0
	bF = 160
	R = cX - bF
	m.G0 = R
	Y = 1
	cY = base.I32_div_s(h-a, bF)
	switch cY {
	case 0, 1:
		A = Y
		goto b
	case 2:
		goto au
	case 3:
		goto av
	case 4:
		goto aw
	case 5:
		goto ax
	default:
	}
	bG = a + 320
	c0 = Fn39066(m, a, a+160, bG, l2)
	c = m.M
	bH = 0
	aP = bG
	aQ = a + 480
	aS = bH
	aU = bH
	bI = aP
	S = aQ
	aR = aS
	aT = aU
ay:
	if S == h {
		A = 1
		goto b
	}
	c1 = Fn39065(m, l2, S, bI)
	c = m.M
	if c1 == 0 {
		bM = aT
		goto u
	}
	base.MemoryCopy(m, R, S, i(160))
	as = aR
az:
	aV = a + as
	base.MemoryCopy(m, aV+480, aV+320, i(160))
	if as != -320 {
		goto aA
	}
	bK = a
aB:
	base.MemoryCopy(m, bK, R, i(160))
	bL = aT + 1
	if bL != 8 {
		bM = bL
		goto u
	}
	A = base.B2i32(S+160 == h)
b:
	m.G0 = R + 160
	aW = 160
	w = h + aW
	c4 = m.G0
	T = c4 - aW
	m.G0 = T
	Z = 1
	c5 = base.I32_div_s(e-w, aW)
	switch c5 {
	case 0, 1:
		J = Z
		goto c
	case 2:
		goto aC
	case 3:
		goto aD
	case 4:
		goto aE
	case 5:
		goto aF
	default:
	}
	bO = h + 480
	c7 = Fn39066(m, w, h+320, bO, l2)
	c = m.M
	bP = 0
	aY = bO
	aZ = h + 640
	a1 = bP
	a3 = bP
	bQ = aY
	U = aZ
	a0 = a1
	a2 = a3
aG:
	if U == e {
		J = 1
		goto c
	}
	c8 = Fn39065(m, l2, U, bQ)
	c = m.M
	if c8 == 0 {
		bU = a2
		goto v
	}
	base.MemoryCopy(m, T, U, i(160))
	at = a0
aH:
	a4 = w + at
	base.MemoryCopy(m, a4+480, a4+320, i(160))
	if at != -320 {
		goto aI
	}
	bS = w
aJ:
	base.MemoryCopy(m, bS, T, i(160))
	bT = a2 + 1
	if bT != 8 {
		bU = bT
		goto v
	}
	J = base.B2i32(U+160 == e)
c:
	m.G0 = T + 160
	if J == 0 {
		goto aK
	}
	if A == 0 {
		af = a
		e = h
		ag = ar
		ah = aa
		goto k
	}
	goto a
M:
	ao = e
aL:
	if u(ao) <= u(an) {
		ap = ao
		goto n
	}
	aL = ao + -160
	cT = Fn39065(m, l2, aL, x)
	c = m.M
	if cT == 0 {
		ao = aL
		goto aL
	}
	ap = aL
	goto n
P:
	aq = X + -160
	if a == aq {
		goto aM
	}
	base.MemoryCopy(m, a, aq, i(160))
aM:
	base.MemoryCopy(m, aq, x, i(160))
	*B(p.Add(c, base.MemoryEA(m, v(u(y)), 4, 1))) = b(base.B2i32(u(ap) <= u(an)))
	*I(p.Add(c, u(y))) = aq
	m.G0 = x + 320
	goto at
t:
	Fn39064(m, a, h, l2, ar, bp)
	c = m.M
	af = h + 160
	ag = ar
	ah = 0
	goto k
av:
	c3 = Fn39066(m, a, a+160, h+-160, l2)
	c = m.M
	A = Y
	goto b
ax:
	Fn39068(m, a, a+160, a+320, a+480, h+-160, l2)
	c = m.M
	A = Y
	goto b
aw:
	Fn39067(m, a, a+160, a+320, h+-160, l2)
	c = m.M
	A = Y
	goto b
au:
	aO = h + -160
	cZ = Fn39065(m, l2, aO, a)
	c = m.M
	if cZ == 0 {
		A = Y
		goto b
	}
	base.MemoryCopy(m, R, a, i(160))
	base.MemoryCopy(m, a, aO, i(160))
	base.MemoryCopy(m, aO, R, i(160))
	A = Y
	goto b
u:
	bN = 160
	aP = S
	aQ = S + bN
	aS = aR + bN
	aU = bM
	bI = aP
	S = aQ
	aR = aS
	aT = aU
	goto ay
aN:
	bK = a + bJ + 480
	goto aB
aA:
	bJ = as + -160
	c2 = Fn39065(m, l2, R, aV+160)
	c = m.M
	if c2 != 0 {
		as = bJ
		goto az
	}
	goto aN
aK:
	if A == 0 {
		goto t
	}
	af = w
	ag = ar
	ah = aa
	goto k
aD:
	da = Fn39066(m, w, h+320, e+-160, l2)
	c = m.M
	J = Z
	goto c
aF:
	Fn39068(m, w, h+320, h+480, h+640, e+-160, l2)
	c = m.M
	J = Z
	goto c
aE:
	Fn39067(m, w, h+320, h+480, e+-160, l2)
	c = m.M
	J = Z
	goto c
aC:
	aX = e + -160
	c6 = Fn39065(m, l2, aX, w)
	c = m.M
	if c6 == 0 {
		J = Z
		goto c
	}
	base.MemoryCopy(m, T, w, i(160))
	base.MemoryCopy(m, w, aX, i(160))
	base.MemoryCopy(m, aX, T, i(160))
	J = Z
	goto c
v:
	bV = 160
	aY = U
	aZ = U + bV
	a1 = a0 + bV
	a3 = bU
	bQ = aY
	U = aZ
	a0 = a1
	a2 = a3
	goto aG
w:
	bS = w + bR + 480
	goto aJ
aI:
	bR = at + -160
	c9 = Fn39065(m, l2, T, a4+160)
	c = m.M
	if c9 != 0 {
		at = bR
		goto aH
	}
	goto w
	goto w
}
func Fn39638(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ag, c, ah, e, z, A, ai, aj, C, ak, E, l, o, f, r, q i
	var al, am, an, ao, ap, F, aq, ar, s, as, G, at, K, au, av, t i
	var L, aw, g, ax, ay, N, O, P, az, w, Q, aA, k, aB, aC, aD i
	var aE, R, n, S, aF, aG, aH, aI, aJ, aK, aL, aM, x, aN, aO, T i
	var U, aP, V, W, aQ, aR, X, aS, Y, aT, Z, aa, aU, y i
	var ab, ac, ad, ae, aV, aW, aX, aY j
	var aZ, a0, a1, a2, a3, a4, af, a5, a6 d
	_, _ = aq, aN
	ag = m.G0
	c = ag - 224
	m.G0 = c
	ah = base.I32_div_s(l2-l1, i(24))
	if l2 == l1 {
		goto b
	}
	e = c + 136
	ab = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 8))) = ab
	ac = -1
	*J(p.Add(a, v(u(e))+56)) = ac
	z = -1
	*I(p.Add(a, v(u(e))+16)) = z
	*J(p.Add(a, v(u(e))+8)) = ac
	A = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 2))) = h(A)
	*I(p.Add(a, v(u(e))+76)) = z
	*B(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 1))) = b(A)
	Fn29300(m, c+160)
	a = m.M
	*J(p.Add(a, u(e))) = ab
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aZ = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 8))) = aZ
	a0 = *D(p.Add(a, v(u(l1))+8))
	*D(p.Add(a, v(u(c))+120)) = a0
	C = c + 160
	ak = base.I32_div_s(aj-ai, i(88))
	E = 1
	l = l1 + 40
	o = E
	f = ak
	r = 0
	q = E
f:
	if l+-16 != l2 {
		goto g
	}
	al = *I(p.Add(a, v(u(e))+64))
	if al == 0 {
		s = f
		goto h
	}
	am = i(*B(p.Add(a, v(u(e))+72)))
	if am != 0 {
		F = f
		goto i
	}
	an = *I(p.Add(a, v(u(l0))+4))
	ao = *I(p.Add(a, u(l0)))
	ap = base.I32_div_s(an-ao, i(88))
	F = ap
i:
	aq = Fn29855(m, l0, e)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	s = F
h:
	as = *I(p.Add(a, v(u(l0))+4))
	G = *I(p.Add(a, u(l0)))
	at = base.I32_div_s(as-G, i(88))
	if u(at) <= u(s) {
		goto b
	}
	K = G + s*88
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 72, 1))))
	if au != 0 {
		goto b
	}
	av = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 81, 1))) = b(av)
b:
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
	t = c + 96
	L = c + 88
	aw = m.G0
	g = aw - 16
	m.G0 = g
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	a3 = *D(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = a3
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	a4 = *D(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 8)))
	*D(p.Add(a, u(g))) = a4
	af = Fn29860(m, g+8, g)
	a = m.M
	if base.F64_lt(af, d(0)) != 0 {
		goto j
	}
	N = 0
k:
	if base.F64_gt(af, d(0)) != 0 {
		goto l
	}
	O = N
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = O
	Fn29861(m, t, L)
	a = m.M
	m.G0 = g + 16
	P = 0
	az = *I(p.Add(a, v(u(c))+88))
	if az != 0 {
		n = P
		goto c
	}
	w = c + 96
	Q = 0
	aA = m.G0
	k = aA - 16
	m.G0 = k
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	a5 = *D(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = a5
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	a6 = *D(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 8)))
	*D(p.Add(a, u(k))) = a6
	aD = Fn29370(m, k+8, k)
	a = m.M
	if aD == Q {
		R = Q
		goto n
	}
	aE = Fn29862(m, w)
	a = m.M
	R = aE
n:
	m.G0 = k + 16
	if R == 0 {
		n = P
		goto c
	}
	*J(p.Add(a, v(u(c))+88)) = -420906795107
	n = 1
c:
	S = *I(p.Add(a, v(u(e))+64))
	if S == 0 {
		V = f
		goto o
	}
	aF = *I(p.Add(a, v(u(c))+88))
	aG = *I(p.Add(a, u(e)))
	if aF != aG {
		goto d
	}
	if u(l6) < u(S) {
		goto d
	}
	aH = *I(p.Add(a, v(u(c))+92))
	aI = *I(p.Add(a, v(u(e))+4))
	if aH == aI {
		Y = f
		goto e
	}
d:
	aJ = i(*B(p.Add(a, v(u(e))+72)))
	if aJ != 0 {
		x = f
		goto p
	}
	aK = *I(p.Add(a, v(u(l0))+4))
	aL = *I(p.Add(a, u(l0)))
	aM = base.I32_div_s(aK-aL, i(88))
	x = aM
p:
	aN = Fn29855(m, l0, e)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	ad = 0
	*J(p.Add(a, v(u(c))+64)) = ad
	ae = -1
	*J(p.Add(a, v(u(c))+56)) = ae
	T = -1
	*I(p.Add(a, v(u(c))+16)) = T
	*J(p.Add(a, v(u(c))+8)) = ae
	U = 0
	*H(p.Add(a, v(u(c))+80)) = h(U)
	*I(p.Add(a, v(u(c))+76)) = T
	*B(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 1))) = b(U)
	Fn29300(m, c+24)
	a = m.M
	*J(p.Add(a, u(c))) = ad
	base.MemoryCopy(m, e, c, i(82))
	aP = *I(p.Add(a, v(u(e))+64))
	if aP != 0 {
		Y = x
		goto e
	}
	V = x
o:
	W = -1
	*I(p.Add(a, v(u(e))+56)) = o + W
	*I(p.Add(a, v(u(e))+76)) = r
	*B(p.Add(a, v(u(e))+72)) = b(n)
	*I(p.Add(a, v(u(e))+68)) = ah
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = aV
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l5+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 4))) = aQ
	if (n|(q^W))&1 != 0 {
		X = q
		goto q
	}
	aR = 1
	*B(p.Add(a, v(u(e))+80)) = b(aR)
	X = 0
q:
	aW = *J(p.Add(a, v(u(c))+88))
	*J(p.Add(a, u(e))) = aW
	Fn39639(m, C, c+120, c+104, l4)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Z = V
	aa = X
r:
	*I(p.Add(a, v(u(e))+60)) = o
	aU = *I(p.Add(a, v(u(e))+64))
	y = 1
	*I(p.Add(a, v(u(e))+64)) = aU + y
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8))) = aX
	aY = *J(p.Add(a, v(u(c))+104))
	*J(p.Add(a, v(u(c))+120)) = aY
	l = l + 24
	o = o + y
	f = Z
	r = r + (n ^ y)
	q = aa
	goto f
a:
	return
j:
	N = -1
	goto k
l:
	O = 1
	goto m
e:
	Fn39640(m, C, c+120, c+104, l4)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Z = Y
	aa = q
	goto r
}
func Fn39697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.M
	var bX, y, af, e, ag, ah, C, D, j, a, aa, ai, au, a5, av, a6 i
	var a7, bY, bZ, b0, aw, a8, k, E, b1, l, b2, a9, b3, b4, ba, K i
	var L, ax, b5, F, b6, b7, b8, b9, bb, N, O, P, ay, ca, z, cb i
	var cc, cd, ce, cf, ab, az, aA, aj, cg, ak, bc, bd, be, bf, ch, bg i
	var ci, ac, aB, aC, al, cj, V, bh, ck, cl, d, cm, n, cn, bi, co i
	var cp, bj, G, f, cq, o, cr, bk, cs, ct, H, bl, g, cu, q, cv i
	var bm, cw, cx, cy, r, cz, bn, cA, cB, cC, s, cD, bo, cE, cF, bp i
	var bq, br, cG, cH, cI, aD, cJ, t, cK, W, cL, bs, aE, cM, am, bt i
	var aF, cN, bu, ad, Q, bv, bw, bx, aG, cO, by, aH, cP, aI, cQ, x i
	var bz, aJ, an, cR, bA, aK, cS, ao, aL, cT, ap, X, ae, bB, bC, bD i
	var aM, cU, bE, aN, cV, aq, ar, h, cW, cX, bF, R, Y, cY, aO, cZ i
	var bG, c0, bH, bI, aP, S, aQ, aR, aS, aT, aU, c1, as, aV, bJ, c2 i
	var bK, bL, bM, bN, c3, A, aW, w, c4, T, Z, c5, aX, c6, bO, c7 i
	var bP, bQ, aY, U, aZ, a0, a1, a2, a3, c8, at, a4, bR, c9, bS, bT i
	var bU, bV, da, J, bW i
	_, _, _, _, _, _ = b6, cl, c0, c3, c7, da
	bX = m.G0
	y = bX - 160
	m.G0 = y
	af = l0
	e = l1
	ag = l3
	ah = l4
k:
	C = e + -480
	D = e + -320
	j = e + -160
	a = af
	aa = ah
	ai = 1 - ag
x:
	au = e - a
	a5 = base.I32_div_s(au, i(160))
	switch a5 {
	case 0, 1:
		goto a
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto A
	case 5:
		goto B
	default:
	}
	if 3839 < au {
		goto C
	}
	if aa&1 == 0 {
		goto D
	}
	cf = m.G0
	ab = cf - 160
	m.G0 = ab
	if a == e {
		goto m
	}
	az = 0
	aA = a
E:
	aj = aA + 160
	if aj == e {
		goto m
	}
	cg = Fn39698(m, l2, aj, aA)
	c = m.M
	if cg == 0 {
		goto F
	}
	base.MemoryCopy(m, ab, aj, i(160))
	ak = az
G:
	bc = a + ak
	bd = 160
	base.MemoryCopy(m, bc+bd, bc, bd)
	if ak != 0 {
		goto H
	}
	bg = a
I:
	base.MemoryCopy(m, bg, ab, i(160))
F:
	az = az + 160
	aA = aj
	goto E
J:
	m.G0 = y + 160
	return
a:
	goto J
K:
	cQ = m.G0
	x = cQ - 320
	m.G0 = x
	base.MemoryCopy(m, x, a, i(160))
	bz = 0
L:
	aJ = bz + 160
	an = aJ + a
	cR = Fn39698(m, l2, an, x)
	c = m.M
	if cR != 0 {
		bz = aJ
		goto L
	}
	if aJ == 160 {
		goto M
	}
	bA = e
N:
	aK = bA + -160
	cS = Fn39698(m, l2, aK, x)
	c = m.M
	if cS == 0 {
		bA = aK
		goto N
	}
	ap = aK
n:
	X = an
	ae = ap
O:
	if u(ae) <= u(X) {
		goto P
	}
	bB = 160
	base.MemoryCopy(m, x+bB, X, bB)
	base.MemoryCopy(m, X, ae, i(160))
	bC = 160
	base.MemoryCopy(m, ae, x+bC, bC)
	bD = X
Q:
	aM = bD + 160
	cU = Fn39698(m, l2, aM, x)
	c = m.M
	if cU != 0 {
		bD = aM
		goto Q
	}
	bE = ae
R:
	aN = bE + -160
	cV = Fn39698(m, l2, aN, x)
	c = m.M
	if cV == 0 {
		bE = aN
		goto R
	}
	X = aM
	ae = aN
	goto O
B:
	bb = 160
	N = a + bb
	O = a + 320
	P = a + 480
	ay = e + -160
	ca = m.G0
	z = ca - bb
	m.G0 = z
	Fn39700(m, a, N, O, P, l2)
	c = m.M
	cb = Fn39698(m, l2, ay, P)
	c = m.M
	if cb == 0 {
		goto j
	}
	base.MemoryCopy(m, z, P, i(160))
	base.MemoryCopy(m, P, ay, i(160))
	base.MemoryCopy(m, ay, z, i(160))
	cc = Fn39698(m, l2, P, O)
	c = m.M
	if cc == 0 {
		goto j
	}
	base.MemoryCopy(m, z, O, i(160))
	base.MemoryCopy(m, O, P, i(160))
	base.MemoryCopy(m, P, z, i(160))
	cd = Fn39698(m, l2, O, N)
	c = m.M
	if cd == 0 {
		goto j
	}
	base.MemoryCopy(m, z, N, i(160))
	base.MemoryCopy(m, N, O, i(160))
	base.MemoryCopy(m, O, z, i(160))
	ce = Fn39698(m, l2, N, a)
	c = m.M
	if ce == 0 {
		goto j
	}
	base.MemoryCopy(m, z, a, i(160))
	base.MemoryCopy(m, a, N, i(160))
	base.MemoryCopy(m, N, z, i(160))
j:
	m.G0 = z + 160
	goto a
A:
	ba = 160
	K = a + ba
	L = a + 320
	ax = e + -160
	b5 = m.G0
	F = b5 - ba
	m.G0 = F
	b6 = Fn39699(m, a, K, L, l2)
	c = m.M
	b7 = Fn39698(m, l2, ax, L)
	c = m.M
	if b7 == 0 {
		goto l
	}
	base.MemoryCopy(m, F, L, i(160))
	base.MemoryCopy(m, L, ax, i(160))
	base.MemoryCopy(m, ax, F, i(160))
	b8 = Fn39698(m, l2, L, K)
	c = m.M
	if b8 == 0 {
		goto l
	}
	base.MemoryCopy(m, F, K, i(160))
	base.MemoryCopy(m, K, L, i(160))
	base.MemoryCopy(m, L, F, i(160))
	b9 = Fn39698(m, l2, K, a)
	c = m.M
	if b9 == 0 {
		goto l
	}
	base.MemoryCopy(m, F, a, i(160))
	base.MemoryCopy(m, a, K, i(160))
	base.MemoryCopy(m, K, F, i(160))
l:
	m.G0 = F + 160
	goto a
z:
	a8 = 160
	k = a + a8
	E = e + -160
	b1 = m.G0
	l = b1 - a8
	m.G0 = l
	b2 = Fn39698(m, l2, k, a)
	c = m.M
	a9 = Fn39698(m, l2, E, k)
	c = m.M
	if b2 != 0 {
		goto S
	}
	if a9 == 0 {
		goto d
	}
	base.MemoryCopy(m, l, k, i(160))
	base.MemoryCopy(m, k, E, i(160))
	base.MemoryCopy(m, E, l, i(160))
	b3 = Fn39698(m, l2, k, a)
	c = m.M
	if b3 == 0 {
		goto d
	}
	base.MemoryCopy(m, l, a, i(160))
	base.MemoryCopy(m, a, k, i(160))
	base.MemoryCopy(m, k, l, i(160))
d:
	m.G0 = l + 160
	goto a
y:
	av = e + -160
	a6 = e + -124
	a7 = a + 36
	bY = Fn29683(m, a6, a7)
	c = m.M
	if bY == 0 {
		goto T
	}
	aw = 1
o:
	if aw == 0 {
		goto a
	}
	base.MemoryCopy(m, y, a, i(160))
	base.MemoryCopy(m, a, av, i(160))
	base.MemoryCopy(m, av, y, i(160))
	goto a
T:
	bZ = Fn29684(m, a6, a7)
	c = m.M
	if bZ == 0 {
		aw = 0
		goto o
	}
	b0 = Fn39708(m, av, a)
	c = m.M
	aw = b0
	goto o
S:
	if a9 != 0 {
		base.MemoryCopy(m, l, a, i(160))
		base.MemoryCopy(m, a, E, i(160))
		base.MemoryCopy(m, E, l, i(160))
		goto d
	}
	base.MemoryCopy(m, l, a, i(160))
	base.MemoryCopy(m, a, k, i(160))
	base.MemoryCopy(m, k, l, i(160))
	b4 = Fn39698(m, l2, E, k)
	c = m.M
	if b4 == 0 {
		goto d
	}
	base.MemoryCopy(m, l, k, i(160))
	base.MemoryCopy(m, k, E, i(160))
	base.MemoryCopy(m, E, l, i(160))
	goto d
C:
	if ai != 1 {
		goto U
	}
	if a == e {
		goto V
	}
	cl = Fn39709(m, a, e, e, l2)
	c = m.M
V:
	goto a
D:
	ci = m.G0
	ac = ci - 160
	m.G0 = ac
	if a == e {
		goto p
	}
	aB = a
	aC = a + -160
W:
	al = aB + 160
	if al == e {
		goto p
	}
	cj = Fn39698(m, l2, al, aB)
	c = m.M
	if cj == 0 {
		goto X
	}
	base.MemoryCopy(m, ac, al, i(160))
	V = aC
Y:
	bh = 160
	base.MemoryCopy(m, V+320, V+bh, bh)
	ck = Fn39698(m, l2, ac, V)
	c = m.M
	if ck != 0 {
		V = V + -160
		goto Y
	}
	bW = 160
	base.MemoryCopy(m, V+bW, ac, bW)
X:
	aB = al
	aC = aC + 160
	goto W
m:
	m.G0 = ab + 160
	goto a
Z:
	bg = bf + 160
	goto I
H:
	be = ak + -160
	bf = be + a
	ch = Fn39698(m, l2, ab, bf)
	c = m.M
	if ch != 0 {
		ak = be
		goto G
	}
	goto Z
p:
	m.G0 = ac + 160
	goto a
U:
	d = a + i(u(a5)>>1)*160
	if u(au) < 20481 {
		goto aa
	}
	cm = m.G0
	n = cm - 160
	m.G0 = n
	cn = Fn39698(m, l2, d, a)
	c = m.M
	bi = Fn39698(m, l2, j, d)
	c = m.M
	if cn != 0 {
		goto ab
	}
	if bi == 0 {
		goto e
	}
	base.MemoryCopy(m, n, d, i(160))
	base.MemoryCopy(m, d, j, i(160))
	base.MemoryCopy(m, j, n, i(160))
	co = Fn39698(m, l2, d, a)
	c = m.M
	if co == 0 {
		goto e
	}
	base.MemoryCopy(m, n, a, i(160))
	base.MemoryCopy(m, a, d, i(160))
	base.MemoryCopy(m, d, n, i(160))
e:
	m.G0 = n + 160
	bj = 160
	G = a + bj
	f = d + -160
	cq = m.G0
	o = cq - bj
	m.G0 = o
	cr = Fn39698(m, l2, f, G)
	c = m.M
	bk = Fn39698(m, l2, D, f)
	c = m.M
	if cr != 0 {
		goto ac
	}
	if bk == 0 {
		goto f
	}
	base.MemoryCopy(m, o, f, i(160))
	base.MemoryCopy(m, f, D, i(160))
	base.MemoryCopy(m, D, o, i(160))
	cs = Fn39698(m, l2, f, G)
	c = m.M
	if cs == 0 {
		goto f
	}
	base.MemoryCopy(m, o, G, i(160))
	base.MemoryCopy(m, G, f, i(160))
	base.MemoryCopy(m, f, o, i(160))
f:
	m.G0 = o + 160
	H = a + 320
	bl = 160
	g = d + bl
	cu = m.G0
	q = cu - bl
	m.G0 = q
	cv = Fn39698(m, l2, g, H)
	c = m.M
	bm = Fn39698(m, l2, C, g)
	c = m.M
	if cv != 0 {
		goto ad
	}
	if bm == 0 {
		goto g
	}
	base.MemoryCopy(m, q, g, i(160))
	base.MemoryCopy(m, g, C, i(160))
	base.MemoryCopy(m, C, q, i(160))
	cw = Fn39698(m, l2, g, H)
	c = m.M
	if cw == 0 {
		goto g
	}
	base.MemoryCopy(m, q, H, i(160))
	base.MemoryCopy(m, H, g, i(160))
	base.MemoryCopy(m, g, q, i(160))
g:
	m.G0 = q + 160
	cy = m.G0
	r = cy - 160
	m.G0 = r
	cz = Fn39698(m, l2, d, f)
	c = m.M
	bn = Fn39698(m, l2, g, d)
	c = m.M
	if cz != 0 {
		goto ae
	}
	if bn == 0 {
		goto h
	}
	base.MemoryCopy(m, r, d, i(160))
	base.MemoryCopy(m, d, g, i(160))
	base.MemoryCopy(m, g, r, i(160))
	cA = Fn39698(m, l2, d, f)
	c = m.M
	if cA == 0 {
		goto h
	}
	base.MemoryCopy(m, r, f, i(160))
	base.MemoryCopy(m, f, d, i(160))
	base.MemoryCopy(m, d, r, i(160))
h:
	m.G0 = r + 160
	base.MemoryCopy(m, y, a, i(160))
	base.MemoryCopy(m, a, d, i(160))
	base.MemoryCopy(m, d, y, i(160))
af:
	bp = aa & 1
	if bp != 0 {
		goto q
	}
	bq = a + -124
	br = a + 36
	cG = Fn29683(m, bq, br)
	c = m.M
	if cG == 0 {
		goto ag
	}
	aD = 1
r:
	if aD != 0 {
		goto q
	}
	cJ = m.G0
	t = cJ - 320
	m.G0 = t
	base.MemoryCopy(m, t, a, i(160))
	cK = Fn39698(m, l2, t, e+-160)
	c = m.M
	if cK != 0 {
		goto ah
	}
	W = a + 160
ai:
	if u(e) <= u(W) {
		am = W
		goto s
	}
	cL = Fn39698(m, l2, t, W)
	c = m.M
	if cL == 0 {
		W = W + 160
		goto ai
	}
	am = W
s:
	if u(e) <= u(am) {
		bu = e
		goto aj
	}
	bt = e
ak:
	aF = bt + -160
	cN = Fn39698(m, l2, t, aF)
	c = m.M
	if cN != 0 {
		bt = aF
		goto ak
	}
	bu = aF
aj:
	ad = bu
	Q = am
al:
	if u(ad) <= u(Q) {
		goto am
	}
	bv = 160
	base.MemoryCopy(m, t+bv, Q, bv)
	base.MemoryCopy(m, Q, ad, i(160))
	bw = 160
	base.MemoryCopy(m, ad, t+bw, bw)
	bx = Q
an:
	aG = bx + 160
	cO = Fn39698(m, l2, t, aG)
	c = m.M
	if cO == 0 {
		bx = aG
		goto an
	}
	by = ad
ao:
	aH = by + -160
	cP = Fn39698(m, l2, t, aH)
	c = m.M
	if cP != 0 {
		by = aH
		goto ao
	}
	ad = aH
	Q = aG
	goto al
aa:
	cC = m.G0
	s = cC - 160
	m.G0 = s
	cD = Fn39698(m, l2, a, d)
	c = m.M
	bo = Fn39698(m, l2, j, a)
	c = m.M
	if cD != 0 {
		goto ap
	}
	if bo == 0 {
		goto i
	}
	base.MemoryCopy(m, s, a, i(160))
	base.MemoryCopy(m, a, j, i(160))
	base.MemoryCopy(m, j, s, i(160))
	cE = Fn39698(m, l2, a, d)
	c = m.M
	if cE == 0 {
		goto i
	}
	base.MemoryCopy(m, s, d, i(160))
	base.MemoryCopy(m, d, a, i(160))
	base.MemoryCopy(m, a, s, i(160))
i:
	m.G0 = s + 160
	goto af
ab:
	if bi != 0 {
		base.MemoryCopy(m, n, a, i(160))
		base.MemoryCopy(m, a, j, i(160))
		base.MemoryCopy(m, j, n, i(160))
		goto e
	}
	base.MemoryCopy(m, n, a, i(160))
	base.MemoryCopy(m, a, d, i(160))
	base.MemoryCopy(m, d, n, i(160))
	cp = Fn39698(m, l2, j, d)
	c = m.M
	if cp == 0 {
		goto e
	}
	base.MemoryCopy(m, n, d, i(160))
	base.MemoryCopy(m, d, j, i(160))
	base.MemoryCopy(m, j, n, i(160))
	goto e
ac:
	if bk != 0 {
		base.MemoryCopy(m, o, G, i(160))
		base.MemoryCopy(m, G, D, i(160))
		base.MemoryCopy(m, D, o, i(160))
		goto f
	}
	base.MemoryCopy(m, o, G, i(160))
	base.MemoryCopy(m, G, f, i(160))
	base.MemoryCopy(m, f, o, i(160))
	ct = Fn39698(m, l2, D, f)
	c = m.M
	if ct == 0 {
		goto f
	}
	base.MemoryCopy(m, o, f, i(160))
	base.MemoryCopy(m, f, D, i(160))
	base.MemoryCopy(m, D, o, i(160))
	goto f
ad:
	if bm != 0 {
		base.MemoryCopy(m, q, H, i(160))
		base.MemoryCopy(m, H, C, i(160))
		base.MemoryCopy(m, C, q, i(160))
		goto g
	}
	base.MemoryCopy(m, q, H, i(160))
	base.MemoryCopy(m, H, g, i(160))
	base.MemoryCopy(m, g, q, i(160))
	cx = Fn39698(m, l2, C, g)
	c = m.M
	if cx == 0 {
		goto g
	}
	base.MemoryCopy(m, q, g, i(160))
	base.MemoryCopy(m, g, C, i(160))
	base.MemoryCopy(m, C, q, i(160))
	goto g
ae:
	if bn != 0 {
		base.MemoryCopy(m, r, f, i(160))
		base.MemoryCopy(m, f, g, i(160))
		base.MemoryCopy(m, g, r, i(160))
		goto h
	}
	base.MemoryCopy(m, r, f, i(160))
	base.MemoryCopy(m, f, d, i(160))
	base.MemoryCopy(m, d, r, i(160))
	cB = Fn39698(m, l2, g, d)
	c = m.M
	if cB == 0 {
		goto h
	}
	base.MemoryCopy(m, r, d, i(160))
	base.MemoryCopy(m, d, g, i(160))
	base.MemoryCopy(m, g, r, i(160))
	goto h
ap:
	if bo != 0 {
		base.MemoryCopy(m, s, d, i(160))
		base.MemoryCopy(m, d, j, i(160))
		base.MemoryCopy(m, j, s, i(160))
		goto i
	}
	base.MemoryCopy(m, s, d, i(160))
	base.MemoryCopy(m, d, a, i(160))
	base.MemoryCopy(m, a, s, i(160))
	cF = Fn39698(m, l2, j, a)
	c = m.M
	if cF == 0 {
		goto i
	}
	base.MemoryCopy(m, s, a, i(160))
	base.MemoryCopy(m, a, j, i(160))
	base.MemoryCopy(m, j, s, i(160))
	goto i
q:
	goto K
ag:
	cH = Fn29684(m, bq, br)
	c = m.M
	if cH == 0 {
		aD = 0
		goto r
	}
	cI = Fn39708(m, a+-160, a)
	c = m.M
	aD = cI
	goto r
aq:
	a = Q
	aa = 0
	ai = ai + 1
	goto x
ah:
	bs = a
ar:
	aE = bs + 160
	cM = Fn39698(m, l2, t, aE)
	c = m.M
	if cM == 0 {
		bs = aE
		goto ar
	}
	am = aE
	goto s
am:
	aI = Q + -160
	if a == aI {
		goto as
	}
	base.MemoryCopy(m, a, aI, i(160))
as:
	base.MemoryCopy(m, aI, t, i(160))
	m.G0 = t + 320
	goto aq
at:
	ar = 0 - ai
	h = *I(p.Add(c, u(y)))
	cW = i(*B(p.Add(c, v(u(y))+4)))
	if cW != 1 {
		goto t
	}
	cX = m.G0
	bF = 160
	R = cX - bF
	m.G0 = R
	Y = 1
	cY = base.I32_div_s(h-a, bF)
	switch cY {
	case 0, 1:
		A = Y
		goto b
	case 2:
		goto au
	case 3:
		goto av
	case 4:
		goto aw
	case 5:
		goto ax
	default:
	}
	bG = a + 320
	c0 = Fn39699(m, a, a+160, bG, l2)
	c = m.M
	bH = 0
	aP = bG
	aQ = a + 480
	aS = bH
	aU = bH
	bI = aP
	S = aQ
	aR = aS
	aT = aU
ay:
	if S == h {
		A = 1
		goto b
	}
	c1 = Fn39698(m, l2, S, bI)
	c = m.M
	if c1 == 0 {
		bM = aT
		goto u
	}
	base.MemoryCopy(m, R, S, i(160))
	as = aR
az:
	aV = a + as
	base.MemoryCopy(m, aV+480, aV+320, i(160))
	if as != -320 {
		goto aA
	}
	bK = a
aB:
	base.MemoryCopy(m, bK, R, i(160))
	bL = aT + 1
	if bL != 8 {
		bM = bL
		goto u
	}
	A = base.B2i32(S+160 == h)
b:
	m.G0 = R + 160
	aW = 160
	w = h + aW
	c4 = m.G0
	T = c4 - aW
	m.G0 = T
	Z = 1
	c5 = base.I32_div_s(e-w, aW)
	switch c5 {
	case 0, 1:
		J = Z
		goto c
	case 2:
		goto aC
	case 3:
		goto aD
	case 4:
		goto aE
	case 5:
		goto aF
	default:
	}
	bO = h + 480
	c7 = Fn39699(m, w, h+320, bO, l2)
	c = m.M
	bP = 0
	aY = bO
	aZ = h + 640
	a1 = bP
	a3 = bP
	bQ = aY
	U = aZ
	a0 = a1
	a2 = a3
aG:
	if U == e {
		J = 1
		goto c
	}
	c8 = Fn39698(m, l2, U, bQ)
	c = m.M
	if c8 == 0 {
		bU = a2
		goto v
	}
	base.MemoryCopy(m, T, U, i(160))
	at = a0
aH:
	a4 = w + at
	base.MemoryCopy(m, a4+480, a4+320, i(160))
	if at != -320 {
		goto aI
	}
	bS = w
aJ:
	base.MemoryCopy(m, bS, T, i(160))
	bT = a2 + 1
	if bT != 8 {
		bU = bT
		goto v
	}
	J = base.B2i32(U+160 == e)
c:
	m.G0 = T + 160
	if J == 0 {
		goto aK
	}
	if A == 0 {
		af = a
		e = h
		ag = ar
		ah = aa
		goto k
	}
	goto a
M:
	ao = e
aL:
	if u(ao) <= u(an) {
		ap = ao
		goto n
	}
	aL = ao + -160
	cT = Fn39698(m, l2, aL, x)
	c = m.M
	if cT == 0 {
		ao = aL
		goto aL
	}
	ap = aL
	goto n
P:
	aq = X + -160
	if a == aq {
		goto aM
	}
	base.MemoryCopy(m, a, aq, i(160))
aM:
	base.MemoryCopy(m, aq, x, i(160))
	*B(p.Add(c, base.MemoryEA(m, v(u(y)), 4, 1))) = b(base.B2i32(u(ap) <= u(an)))
	*I(p.Add(c, u(y))) = aq
	m.G0 = x + 320
	goto at
t:
	Fn39697(m, a, h, l2, ar, bp)
	c = m.M
	af = h + 160
	ag = ar
	ah = 0
	goto k
av:
	c3 = Fn39699(m, a, a+160, h+-160, l2)
	c = m.M
	A = Y
	goto b
ax:
	Fn39701(m, a, a+160, a+320, a+480, h+-160, l2)
	c = m.M
	A = Y
	goto b
aw:
	Fn39700(m, a, a+160, a+320, h+-160, l2)
	c = m.M
	A = Y
	goto b
au:
	aO = h + -160
	cZ = Fn39698(m, l2, aO, a)
	c = m.M
	if cZ == 0 {
		A = Y
		goto b
	}
	base.MemoryCopy(m, R, a, i(160))
	base.MemoryCopy(m, a, aO, i(160))
	base.MemoryCopy(m, aO, R, i(160))
	A = Y
	goto b
u:
	bN = 160
	aP = S
	aQ = S + bN
	aS = aR + bN
	aU = bM
	bI = aP
	S = aQ
	aR = aS
	aT = aU
	goto ay
aN:
	bK = a + bJ + 480
	goto aB
aA:
	bJ = as + -160
	c2 = Fn39698(m, l2, R, aV+160)
	c = m.M
	if c2 != 0 {
		as = bJ
		goto az
	}
	goto aN
aK:
	if A == 0 {
		goto t
	}
	af = w
	ag = ar
	ah = aa
	goto k
aD:
	da = Fn39699(m, w, h+320, e+-160, l2)
	c = m.M
	J = Z
	goto c
aF:
	Fn39701(m, w, h+320, h+480, h+640, e+-160, l2)
	c = m.M
	J = Z
	goto c
aE:
	Fn39700(m, w, h+320, h+480, e+-160, l2)
	c = m.M
	J = Z
	goto c
aC:
	aX = e + -160
	c6 = Fn39698(m, l2, aX, w)
	c = m.M
	if c6 == 0 {
		J = Z
		goto c
	}
	base.MemoryCopy(m, T, w, i(160))
	base.MemoryCopy(m, w, aX, i(160))
	base.MemoryCopy(m, aX, T, i(160))
	J = Z
	goto c
v:
	bV = 160
	aY = U
	aZ = U + bV
	a1 = a0 + bV
	a3 = bU
	bQ = aY
	U = aZ
	a0 = a1
	a2 = a3
	goto aG
w:
	bS = w + bR + 480
	goto aJ
aI:
	bR = at + -160
	c9 = Fn39698(m, l2, T, a4+160)
	c = m.M
	if c9 != 0 {
		at = bR
		goto aH
	}
	goto w
	goto w
}
func Fn39716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.M
	var bX, y, af, e, ag, ah, C, D, j, a, aa, ai, au, a5, av, a6 i
	var a7, bY, bZ, b0, aw, a8, k, E, b1, l, b2, a9, b3, b4, ba, K i
	var L, ax, b5, F, b6, b7, b8, b9, bb, N, O, P, ay, ca, z, cb i
	var cc, cd, ce, cf, ab, az, aA, aj, cg, ak, bc, bd, be, bf, ch, bg i
	var ci, ac, aB, aC, al, cj, V, bh, ck, cl, d, cm, n, cn, bi, co i
	var cp, bj, G, f, cq, o, cr, bk, cs, ct, H, bl, g, cu, q, cv i
	var bm, cw, cx, cy, r, cz, bn, cA, cB, cC, s, cD, bo, cE, cF, bp i
	var bq, br, cG, cH, cI, aD, cJ, t, cK, W, cL, bs, aE, cM, am, bt i
	var aF, cN, bu, ad, Q, bv, bw, bx, aG, cO, by, aH, cP, aI, cQ, x i
	var bz, aJ, an, cR, bA, aK, cS, ao, aL, cT, ap, X, ae, bB, bC, bD i
	var aM, cU, bE, aN, cV, aq, ar, h, cW, cX, bF, R, Y, cY, aO, cZ i
	var bG, c0, bH, bI, aP, S, aQ, aR, aS, aT, aU, c1, as, aV, bJ, c2 i
	var bK, bL, bM, bN, c3, A, aW, w, c4, T, Z, c5, aX, c6, bO, c7 i
	var bP, bQ, aY, U, aZ, a0, a1, a2, a3, c8, at, a4, bR, c9, bS, bT i
	var bU, bV, da, J, bW i
	_, _, _, _, _, _ = b6, cl, c0, c3, c7, da
	bX = m.G0
	y = bX - 160
	m.G0 = y
	af = l0
	e = l1
	ag = l3
	ah = l4
k:
	C = e + -480
	D = e + -320
	j = e + -160
	a = af
	aa = ah
	ai = 1 - ag
x:
	au = e - a
	a5 = base.I32_div_s(au, i(160))
	switch a5 {
	case 0, 1:
		goto a
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto A
	case 5:
		goto B
	default:
	}
	if 3839 < au {
		goto C
	}
	if aa&1 == 0 {
		goto D
	}
	cf = m.G0
	ab = cf - 160
	m.G0 = ab
	if a == e {
		goto m
	}
	az = 0
	aA = a
E:
	aj = aA + 160
	if aj == e {
		goto m
	}
	cg = Fn39717(m, l2, aj, aA)
	c = m.M
	if cg == 0 {
		goto F
	}
	base.MemoryCopy(m, ab, aj, i(160))
	ak = az
G:
	bc = a + ak
	bd = 160
	base.MemoryCopy(m, bc+bd, bc, bd)
	if ak != 0 {
		goto H
	}
	bg = a
I:
	base.MemoryCopy(m, bg, ab, i(160))
F:
	az = az + 160
	aA = aj
	goto E
J:
	m.G0 = y + 160
	return
a:
	goto J
K:
	cQ = m.G0
	x = cQ - 320
	m.G0 = x
	base.MemoryCopy(m, x, a, i(160))
	bz = 0
L:
	aJ = bz + 160
	an = aJ + a
	cR = Fn39717(m, l2, an, x)
	c = m.M
	if cR != 0 {
		bz = aJ
		goto L
	}
	if aJ == 160 {
		goto M
	}
	bA = e
N:
	aK = bA + -160
	cS = Fn39717(m, l2, aK, x)
	c = m.M
	if cS == 0 {
		bA = aK
		goto N
	}
	ap = aK
n:
	X = an
	ae = ap
O:
	if u(ae) <= u(X) {
		goto P
	}
	bB = 160
	base.MemoryCopy(m, x+bB, X, bB)
	base.MemoryCopy(m, X, ae, i(160))
	bC = 160
	base.MemoryCopy(m, ae, x+bC, bC)
	bD = X
Q:
	aM = bD + 160
	cU = Fn39717(m, l2, aM, x)
	c = m.M
	if cU != 0 {
		bD = aM
		goto Q
	}
	bE = ae
R:
	aN = bE + -160
	cV = Fn39717(m, l2, aN, x)
	c = m.M
	if cV == 0 {
		bE = aN
		goto R
	}
	X = aM
	ae = aN
	goto O
B:
	bb = 160
	N = a + bb
	O = a + 320
	P = a + 480
	ay = e + -160
	ca = m.G0
	z = ca - bb
	m.G0 = z
	Fn39719(m, a, N, O, P, l2)
	c = m.M
	cb = Fn39717(m, l2, ay, P)
	c = m.M
	if cb == 0 {
		goto j
	}
	base.MemoryCopy(m, z, P, i(160))
	base.MemoryCopy(m, P, ay, i(160))
	base.MemoryCopy(m, ay, z, i(160))
	cc = Fn39717(m, l2, P, O)
	c = m.M
	if cc == 0 {
		goto j
	}
	base.MemoryCopy(m, z, O, i(160))
	base.MemoryCopy(m, O, P, i(160))
	base.MemoryCopy(m, P, z, i(160))
	cd = Fn39717(m, l2, O, N)
	c = m.M
	if cd == 0 {
		goto j
	}
	base.MemoryCopy(m, z, N, i(160))
	base.MemoryCopy(m, N, O, i(160))
	base.MemoryCopy(m, O, z, i(160))
	ce = Fn39717(m, l2, N, a)
	c = m.M
	if ce == 0 {
		goto j
	}
	base.MemoryCopy(m, z, a, i(160))
	base.MemoryCopy(m, a, N, i(160))
	base.MemoryCopy(m, N, z, i(160))
j:
	m.G0 = z + 160
	goto a
A:
	ba = 160
	K = a + ba
	L = a + 320
	ax = e + -160
	b5 = m.G0
	F = b5 - ba
	m.G0 = F
	b6 = Fn39718(m, a, K, L, l2)
	c = m.M
	b7 = Fn39717(m, l2, ax, L)
	c = m.M
	if b7 == 0 {
		goto l
	}
	base.MemoryCopy(m, F, L, i(160))
	base.MemoryCopy(m, L, ax, i(160))
	base.MemoryCopy(m, ax, F, i(160))
	b8 = Fn39717(m, l2, L, K)
	c = m.M
	if b8 == 0 {
		goto l
	}
	base.MemoryCopy(m, F, K, i(160))
	base.MemoryCopy(m, K, L, i(160))
	base.MemoryCopy(m, L, F, i(160))
	b9 = Fn39717(m, l2, K, a)
	c = m.M
	if b9 == 0 {
		goto l
	}
	base.MemoryCopy(m, F, a, i(160))
	base.MemoryCopy(m, a, K, i(160))
	base.MemoryCopy(m, K, F, i(160))
l:
	m.G0 = F + 160
	goto a
z:
	a8 = 160
	k = a + a8
	E = e + -160
	b1 = m.G0
	l = b1 - a8
	m.G0 = l
	b2 = Fn39717(m, l2, k, a)
	c = m.M
	a9 = Fn39717(m, l2, E, k)
	c = m.M
	if b2 != 0 {
		goto S
	}
	if a9 == 0 {
		goto d
	}
	base.MemoryCopy(m, l, k, i(160))
	base.MemoryCopy(m, k, E, i(160))
	base.MemoryCopy(m, E, l, i(160))
	b3 = Fn39717(m, l2, k, a)
	c = m.M
	if b3 == 0 {
		goto d
	}
	base.MemoryCopy(m, l, a, i(160))
	base.MemoryCopy(m, a, k, i(160))
	base.MemoryCopy(m, k, l, i(160))
d:
	m.G0 = l + 160
	goto a
y:
	av = e + -160
	a6 = e + -60
	a7 = a + 100
	bY = Fn29683(m, a6, a7)
	c = m.M
	if bY == 0 {
		goto T
	}
	aw = 1
o:
	if aw == 0 {
		goto a
	}
	base.MemoryCopy(m, y, a, i(160))
	base.MemoryCopy(m, a, av, i(160))
	base.MemoryCopy(m, av, y, i(160))
	goto a
T:
	bZ = Fn29684(m, a6, a7)
	c = m.M
	if bZ == 0 {
		aw = 0
		goto o
	}
	b0 = Fn39727(m, av, a)
	c = m.M
	aw = b0
	goto o
S:
	if a9 != 0 {
		base.MemoryCopy(m, l, a, i(160))
		base.MemoryCopy(m, a, E, i(160))
		base.MemoryCopy(m, E, l, i(160))
		goto d
	}
	base.MemoryCopy(m, l, a, i(160))
	base.MemoryCopy(m, a, k, i(160))
	base.MemoryCopy(m, k, l, i(160))
	b4 = Fn39717(m, l2, E, k)
	c = m.M
	if b4 == 0 {
		goto d
	}
	base.MemoryCopy(m, l, k, i(160))
	base.MemoryCopy(m, k, E, i(160))
	base.MemoryCopy(m, E, l, i(160))
	goto d
C:
	if ai != 1 {
		goto U
	}
	if a == e {
		goto V
	}
	cl = Fn39728(m, a, e, e, l2)
	c = m.M
V:
	goto a
D:
	ci = m.G0
	ac = ci - 160
	m.G0 = ac
	if a == e {
		goto p
	}
	aB = a
	aC = a + -160
W:
	al = aB + 160
	if al == e {
		goto p
	}
	cj = Fn39717(m, l2, al, aB)
	c = m.M
	if cj == 0 {
		goto X
	}
	base.MemoryCopy(m, ac, al, i(160))
	V = aC
Y:
	bh = 160
	base.MemoryCopy(m, V+320, V+bh, bh)
	ck = Fn39717(m, l2, ac, V)
	c = m.M
	if ck != 0 {
		V = V + -160
		goto Y
	}
	bW = 160
	base.MemoryCopy(m, V+bW, ac, bW)
X:
	aB = al
	aC = aC + 160
	goto W
m:
	m.G0 = ab + 160
	goto a
Z:
	bg = bf + 160
	goto I
H:
	be = ak + -160
	bf = be + a
	ch = Fn39717(m, l2, ab, bf)
	c = m.M
	if ch != 0 {
		ak = be
		goto G
	}
	goto Z
p:
	m.G0 = ac + 160
	goto a
U:
	d = a + i(u(a5)>>1)*160
	if u(au) < 20481 {
		goto aa
	}
	cm = m.G0
	n = cm - 160
	m.G0 = n
	cn = Fn39717(m, l2, d, a)
	c = m.M
	bi = Fn39717(m, l2, j, d)
	c = m.M
	if cn != 0 {
		goto ab
	}
	if bi == 0 {
		goto e
	}
	base.MemoryCopy(m, n, d, i(160))
	base.MemoryCopy(m, d, j, i(160))
	base.MemoryCopy(m, j, n, i(160))
	co = Fn39717(m, l2, d, a)
	c = m.M
	if co == 0 {
		goto e
	}
	base.MemoryCopy(m, n, a, i(160))
	base.MemoryCopy(m, a, d, i(160))
	base.MemoryCopy(m, d, n, i(160))
e:
	m.G0 = n + 160
	bj = 160
	G = a + bj
	f = d + -160
	cq = m.G0
	o = cq - bj
	m.G0 = o
	cr = Fn39717(m, l2, f, G)
	c = m.M
	bk = Fn39717(m, l2, D, f)
	c = m.M
	if cr != 0 {
		goto ac
	}
	if bk == 0 {
		goto f
	}
	base.MemoryCopy(m, o, f, i(160))
	base.MemoryCopy(m, f, D, i(160))
	base.MemoryCopy(m, D, o, i(160))
	cs = Fn39717(m, l2, f, G)
	c = m.M
	if cs == 0 {
		goto f
	}
	base.MemoryCopy(m, o, G, i(160))
	base.MemoryCopy(m, G, f, i(160))
	base.MemoryCopy(m, f, o, i(160))
f:
	m.G0 = o + 160
	H = a + 320
	bl = 160
	g = d + bl
	cu = m.G0
	q = cu - bl
	m.G0 = q
	cv = Fn39717(m, l2, g, H)
	c = m.M
	bm = Fn39717(m, l2, C, g)
	c = m.M
	if cv != 0 {
		goto ad
	}
	if bm == 0 {
		goto g
	}
	base.MemoryCopy(m, q, g, i(160))
	base.MemoryCopy(m, g, C, i(160))
	base.MemoryCopy(m, C, q, i(160))
	cw = Fn39717(m, l2, g, H)
	c = m.M
	if cw == 0 {
		goto g
	}
	base.MemoryCopy(m, q, H, i(160))
	base.MemoryCopy(m, H, g, i(160))
	base.MemoryCopy(m, g, q, i(160))
g:
	m.G0 = q + 160
	cy = m.G0
	r = cy - 160
	m.G0 = r
	cz = Fn39717(m, l2, d, f)
	c = m.M
	bn = Fn39717(m, l2, g, d)
	c = m.M
	if cz != 0 {
		goto ae
	}
	if bn == 0 {
		goto h
	}
	base.MemoryCopy(m, r, d, i(160))
	base.MemoryCopy(m, d, g, i(160))
	base.MemoryCopy(m, g, r, i(160))
	cA = Fn39717(m, l2, d, f)
	c = m.M
	if cA == 0 {
		goto h
	}
	base.MemoryCopy(m, r, f, i(160))
	base.MemoryCopy(m, f, d, i(160))
	base.MemoryCopy(m, d, r, i(160))
h:
	m.G0 = r + 160
	base.MemoryCopy(m, y, a, i(160))
	base.MemoryCopy(m, a, d, i(160))
	base.MemoryCopy(m, d, y, i(160))
af:
	bp = aa & 1
	if bp != 0 {
		goto q
	}
	bq = a + -60
	br = a + 100
	cG = Fn29683(m, bq, br)
	c = m.M
	if cG == 0 {
		goto ag
	}
	aD = 1
r:
	if aD != 0 {
		goto q
	}
	cJ = m.G0
	t = cJ - 320
	m.G0 = t
	base.MemoryCopy(m, t, a, i(160))
	cK = Fn39717(m, l2, t, e+-160)
	c = m.M
	if cK != 0 {
		goto ah
	}
	W = a + 160
ai:
	if u(e) <= u(W) {
		am = W
		goto s
	}
	cL = Fn39717(m, l2, t, W)
	c = m.M
	if cL == 0 {
		W = W + 160
		goto ai
	}
	am = W
s:
	if u(e) <= u(am) {
		bu = e
		goto aj
	}
	bt = e
ak:
	aF = bt + -160
	cN = Fn39717(m, l2, t, aF)
	c = m.M
	if cN != 0 {
		bt = aF
		goto ak
	}
	bu = aF
aj:
	ad = bu
	Q = am
al:
	if u(ad) <= u(Q) {
		goto am
	}
	bv = 160
	base.MemoryCopy(m, t+bv, Q, bv)
	base.MemoryCopy(m, Q, ad, i(160))
	bw = 160
	base.MemoryCopy(m, ad, t+bw, bw)
	bx = Q
an:
	aG = bx + 160
	cO = Fn39717(m, l2, t, aG)
	c = m.M
	if cO == 0 {
		bx = aG
		goto an
	}
	by = ad
ao:
	aH = by + -160
	cP = Fn39717(m, l2, t, aH)
	c = m.M
	if cP != 0 {
		by = aH
		goto ao
	}
	ad = aH
	Q = aG
	goto al
aa:
	cC = m.G0
	s = cC - 160
	m.G0 = s
	cD = Fn39717(m, l2, a, d)
	c = m.M
	bo = Fn39717(m, l2, j, a)
	c = m.M
	if cD != 0 {
		goto ap
	}
	if bo == 0 {
		goto i
	}
	base.MemoryCopy(m, s, a, i(160))
	base.MemoryCopy(m, a, j, i(160))
	base.MemoryCopy(m, j, s, i(160))
	cE = Fn39717(m, l2, a, d)
	c = m.M
	if cE == 0 {
		goto i
	}
	base.MemoryCopy(m, s, d, i(160))
	base.MemoryCopy(m, d, a, i(160))
	base.MemoryCopy(m, a, s, i(160))
i:
	m.G0 = s + 160
	goto af
ab:
	if bi != 0 {
		base.MemoryCopy(m, n, a, i(160))
		base.MemoryCopy(m, a, j, i(160))
		base.MemoryCopy(m, j, n, i(160))
		goto e
	}
	base.MemoryCopy(m, n, a, i(160))
	base.MemoryCopy(m, a, d, i(160))
	base.MemoryCopy(m, d, n, i(160))
	cp = Fn39717(m, l2, j, d)
	c = m.M
	if cp == 0 {
		goto e
	}
	base.MemoryCopy(m, n, d, i(160))
	base.MemoryCopy(m, d, j, i(160))
	base.MemoryCopy(m, j, n, i(160))
	goto e
ac:
	if bk != 0 {
		base.MemoryCopy(m, o, G, i(160))
		base.MemoryCopy(m, G, D, i(160))
		base.MemoryCopy(m, D, o, i(160))
		goto f
	}
	base.MemoryCopy(m, o, G, i(160))
	base.MemoryCopy(m, G, f, i(160))
	base.MemoryCopy(m, f, o, i(160))
	ct = Fn39717(m, l2, D, f)
	c = m.M
	if ct == 0 {
		goto f
	}
	base.MemoryCopy(m, o, f, i(160))
	base.MemoryCopy(m, f, D, i(160))
	base.MemoryCopy(m, D, o, i(160))
	goto f
ad:
	if bm != 0 {
		base.MemoryCopy(m, q, H, i(160))
		base.MemoryCopy(m, H, C, i(160))
		base.MemoryCopy(m, C, q, i(160))
		goto g
	}
	base.MemoryCopy(m, q, H, i(160))
	base.MemoryCopy(m, H, g, i(160))
	base.MemoryCopy(m, g, q, i(160))
	cx = Fn39717(m, l2, C, g)
	c = m.M
	if cx == 0 {
		goto g
	}
	base.MemoryCopy(m, q, g, i(160))
	base.MemoryCopy(m, g, C, i(160))
	base.MemoryCopy(m, C, q, i(160))
	goto g
ae:
	if bn != 0 {
		base.MemoryCopy(m, r, f, i(160))
		base.MemoryCopy(m, f, g, i(160))
		base.MemoryCopy(m, g, r, i(160))
		goto h
	}
	base.MemoryCopy(m, r, f, i(160))
	base.MemoryCopy(m, f, d, i(160))
	base.MemoryCopy(m, d, r, i(160))
	cB = Fn39717(m, l2, g, d)
	c = m.M
	if cB == 0 {
		goto h
	}
	base.MemoryCopy(m, r, d, i(160))
	base.MemoryCopy(m, d, g, i(160))
	base.MemoryCopy(m, g, r, i(160))
	goto h
ap:
	if bo != 0 {
		base.MemoryCopy(m, s, d, i(160))
		base.MemoryCopy(m, d, j, i(160))
		base.MemoryCopy(m, j, s, i(160))
		goto i
	}
	base.MemoryCopy(m, s, d, i(160))
	base.MemoryCopy(m, d, a, i(160))
	base.MemoryCopy(m, a, s, i(160))
	cF = Fn39717(m, l2, j, a)
	c = m.M
	if cF == 0 {
		goto i
	}
	base.MemoryCopy(m, s, a, i(160))
	base.MemoryCopy(m, a, j, i(160))
	base.MemoryCopy(m, j, s, i(160))
	goto i
q:
	goto K
ag:
	cH = Fn29684(m, bq, br)
	c = m.M
	if cH == 0 {
		aD = 0
		goto r
	}
	cI = Fn39727(m, a+-160, a)
	c = m.M
	aD = cI
	goto r
aq:
	a = Q
	aa = 0
	ai = ai + 1
	goto x
ah:
	bs = a
ar:
	aE = bs + 160
	cM = Fn39717(m, l2, t, aE)
	c = m.M
	if cM == 0 {
		bs = aE
		goto ar
	}
	am = aE
	goto s
am:
	aI = Q + -160
	if a == aI {
		goto as
	}
	base.MemoryCopy(m, a, aI, i(160))
as:
	base.MemoryCopy(m, aI, t, i(160))
	m.G0 = t + 320
	goto aq
at:
	ar = 0 - ai
	h = *I(p.Add(c, u(y)))
	cW = i(*B(p.Add(c, v(u(y))+4)))
	if cW != 1 {
		goto t
	}
	cX = m.G0
	bF = 160
	R = cX - bF
	m.G0 = R
	Y = 1
	cY = base.I32_div_s(h-a, bF)
	switch cY {
	case 0, 1:
		A = Y
		goto b
	case 2:
		goto au
	case 3:
		goto av
	case 4:
		goto aw
	case 5:
		goto ax
	default:
	}
	bG = a + 320
	c0 = Fn39718(m, a, a+160, bG, l2)
	c = m.M
	bH = 0
	aP = bG
	aQ = a + 480
	aS = bH
	aU = bH
	bI = aP
	S = aQ
	aR = aS
	aT = aU
ay:
	if S == h {
		A = 1
		goto b
	}
	c1 = Fn39717(m, l2, S, bI)
	c = m.M
	if c1 == 0 {
		bM = aT
		goto u
	}
	base.MemoryCopy(m, R, S, i(160))
	as = aR
az:
	aV = a + as
	base.MemoryCopy(m, aV+480, aV+320, i(160))
	if as != -320 {
		goto aA
	}
	bK = a
aB:
	base.MemoryCopy(m, bK, R, i(160))
	bL = aT + 1
	if bL != 8 {
		bM = bL
		goto u
	}
	A = base.B2i32(S+160 == h)
b:
	m.G0 = R + 160
	aW = 160
	w = h + aW
	c4 = m.G0
	T = c4 - aW
	m.G0 = T
	Z = 1
	c5 = base.I32_div_s(e-w, aW)
	switch c5 {
	case 0, 1:
		J = Z
		goto c
	case 2:
		goto aC
	case 3:
		goto aD
	case 4:
		goto aE
	case 5:
		goto aF
	default:
	}
	bO = h + 480
	c7 = Fn39718(m, w, h+320, bO, l2)
	c = m.M
	bP = 0
	aY = bO
	aZ = h + 640
	a1 = bP
	a3 = bP
	bQ = aY
	U = aZ
	a0 = a1
	a2 = a3
aG:
	if U == e {
		J = 1
		goto c
	}
	c8 = Fn39717(m, l2, U, bQ)
	c = m.M
	if c8 == 0 {
		bU = a2
		goto v
	}
	base.MemoryCopy(m, T, U, i(160))
	at = a0
aH:
	a4 = w + at
	base.MemoryCopy(m, a4+480, a4+320, i(160))
	if at != -320 {
		goto aI
	}
	bS = w
aJ:
	base.MemoryCopy(m, bS, T, i(160))
	bT = a2 + 1
	if bT != 8 {
		bU = bT
		goto v
	}
	J = base.B2i32(U+160 == e)
c:
	m.G0 = T + 160
	if J == 0 {
		goto aK
	}
	if A == 0 {
		af = a
		e = h
		ag = ar
		ah = aa
		goto k
	}
	goto a
M:
	ao = e
aL:
	if u(ao) <= u(an) {
		ap = ao
		goto n
	}
	aL = ao + -160
	cT = Fn39717(m, l2, aL, x)
	c = m.M
	if cT == 0 {
		ao = aL
		goto aL
	}
	ap = aL
	goto n
P:
	aq = X + -160
	if a == aq {
		goto aM
	}
	base.MemoryCopy(m, a, aq, i(160))
aM:
	base.MemoryCopy(m, aq, x, i(160))
	*B(p.Add(c, base.MemoryEA(m, v(u(y)), 4, 1))) = b(base.B2i32(u(ap) <= u(an)))
	*I(p.Add(c, u(y))) = aq
	m.G0 = x + 320
	goto at
t:
	Fn39716(m, a, h, l2, ar, bp)
	c = m.M
	af = h + 160
	ag = ar
	ah = 0
	goto k
av:
	c3 = Fn39718(m, a, a+160, h+-160, l2)
	c = m.M
	A = Y
	goto b
ax:
	Fn39720(m, a, a+160, a+320, a+480, h+-160, l2)
	c = m.M
	A = Y
	goto b
aw:
	Fn39719(m, a, a+160, a+320, h+-160, l2)
	c = m.M
	A = Y
	goto b
au:
	aO = h + -160
	cZ = Fn39717(m, l2, aO, a)
	c = m.M
	if cZ == 0 {
		A = Y
		goto b
	}
	base.MemoryCopy(m, R, a, i(160))
	base.MemoryCopy(m, a, aO, i(160))
	base.MemoryCopy(m, aO, R, i(160))
	A = Y
	goto b
u:
	bN = 160
	aP = S
	aQ = S + bN
	aS = aR + bN
	aU = bM
	bI = aP
	S = aQ
	aR = aS
	aT = aU
	goto ay
aN:
	bK = a + bJ + 480
	goto aB
aA:
	bJ = as + -160
	c2 = Fn39717(m, l2, R, aV+160)
	c = m.M
	if c2 != 0 {
		as = bJ
		goto az
	}
	goto aN
aK:
	if A == 0 {
		goto t
	}
	af = w
	ag = ar
	ah = aa
	goto k
aD:
	da = Fn39718(m, w, h+320, e+-160, l2)
	c = m.M
	J = Z
	goto c
aF:
	Fn39720(m, w, h+320, h+480, h+640, e+-160, l2)
	c = m.M
	J = Z
	goto c
aE:
	Fn39719(m, w, h+320, h+480, e+-160, l2)
	c = m.M
	J = Z
	goto c
aC:
	aX = e + -160
	c6 = Fn39717(m, l2, aX, w)
	c = m.M
	if c6 == 0 {
		J = Z
		goto c
	}
	base.MemoryCopy(m, T, w, i(160))
	base.MemoryCopy(m, w, aX, i(160))
	base.MemoryCopy(m, aX, T, i(160))
	J = Z
	goto c
v:
	bV = 160
	aY = U
	aZ = U + bV
	a1 = a0 + bV
	a3 = bU
	bQ = aY
	U = aZ
	a0 = a1
	a2 = a3
	goto aG
w:
	bS = w + bR + 480
	goto aJ
aI:
	bR = at + -160
	c9 = Fn39717(m, l2, T, a4+160)
	c = m.M
	if c9 != 0 {
		at = bR
		goto aH
	}
	goto w
	goto w
}
func Fn40503(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var aS, b, aT, aU, h, aV, n, U, V, W, k, X, r, aW, Y, g i
	var Z, C, s, aa, w, l, ab, ac, E, F, ad, ae, af, ag, x, G i
	var o, H, ah, aX, aY, ai, t, y, aZ, a0, K, a1, a2, a3, aj, L i
	var ak, a4, al, c, am, an, ao, ap, N, O, q, aq, ar, a5, as, e i
	var at, au, av, a6, aw, P, a7, Q, ax, ay, az, aA, a8, aB, f, aC i
	var aD, aE, a9, ba, aF, aG, aH, aI, aJ, bb, bc, bd i
	var be, bf, bg, bh, z, bi, bj, R, bk, aK, aL, A, bl, bm, bn, bo d
	var aM, aN, bp, bq, br, bs, bt, B, bu, bv, bw, bx, by, S, aO, bz d
	var bA, bB, bC, bD, aP, T, aQ, aR d
	var bE j
	_, _ = a9, bc
	aS = m.G0
	b = aS - 48
	m.G0 = b
	aT = Fn40508(m, l1, l0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		aR = d(0)
		goto c
	}
	h = Fn40509(m, b+8)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	be = *D(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8))) = be
	bf = *D(p.Add(a, base.MemoryEA(m, v(u(U)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 8))) = bf
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	bg = *D(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(n)), 32, 8))) = bg
	bh = *D(p.Add(a, base.MemoryEA(m, v(u(V)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 8))) = bh
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = W
	X = 1
	z = d(0)
	r = W
f:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if k == aW {
		goto g
	}
	Y = b + 32
	g = *I(p.Add(a, u(h)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	C = b + 23
	s = b + 40
	aa = g + 24
	if aa != Z {
		goto h
	}
	bi = Fn37541(m, C, k, g, g)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = bi
	E = g
	F = g
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4))) = F
	*I(p.Add(a, u(Y))) = E
	aK = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
	ad = (X | base.F64_lt(aK, z)) & 1
	if ad != 0 {
		goto i
	}
	aL = z
j:
	if ad != 0 {
		goto k
	}
	ae = r
l:
	k = k + 24
	X = 0
	z = aL
	r = ae
	goto f
c:
	m.G0 = b + 48
	return aR
a:
	return d(0)
m:
	aR = aP
	goto c
b:
	bb = i(m.ExcTag)
	bE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bc = Fn29799(m, h)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	{
		m.ExcTag = u(bb)
		m.ExcVals[0] = v(bE)
		m.ExcPending = 1
	}
	goto a
g:
	af = 0
	ag = *I(p.Add(a, u(h)))
	A = d(0)
	x = af
	G = ag
	o = ag
	H = af
	ah = 1
n:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if o != aX {
		goto o
	}
	if base.F64_lt(z, A) == 0 {
		goto p
	}
	aY = m.G0
	ai = 16
	t = aY - ai
	m.G0 = t
	Fn37549(m, t, r, n, n+24)
	a = m.M
	bl = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	bm = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	bn = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 8)))
	bo = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	m.G0 = t + ai
	aM = base.F64_sub(bn, bo)
	aN = base.F64_sub(bl, bm)
	aP = base.F64_sqrt(base.F64_add(base.F64_mul(aM, aM), base.F64_add(base.F64_mul(aN, aN), d(0))))
q:
	a9 = Fn29799(m, h)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	goto m
h:
	bj = Fn37541(m, C, k, g, aa)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = bj
	w = g
	l = g + 48
r:
	if l == Z {
		goto s
	}
	ab = l + -24
	R = Fn37541(m, C, k, ab, l)
	a = m.M
	if base.F64_eq(R, d(0)) != 0 {
		goto t
	}
	bk = *D(p.Add(a, u(s)))
	if base.F64_lt(R, bk) == 0 {
		ac = w
		goto u
	}
	*D(p.Add(a, u(s))) = R
	ac = ab
u:
	w = ac
	l = l + 24
	goto r
t:
	*J(p.Add(a, u(s))) = 0
	E = l + -24
	F = l
	goto d
s:
	E = w
	F = w + 24
	goto d
i:
	aL = aK
	goto j
k:
	ae = k
	goto l
e:
	if (ah|base.F64_lt(T, A))&1 == 0 {
		aQ = A
		aH = x
		aI = G
		aJ = H
		goto v
	}
	aQ = T
	aH = aF
	aI = o
	aJ = aG
v:
	A = aQ
	x = aH
	G = aI
	o = o + 24
	H = aJ
	ah = 0
	goto n
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = x
	if H&1 != 0 {
		goto w
	}
	az = 24
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = x + az
	aA = b + 40
	a8 = m.G0
	aB = 48
	f = a8 - aB
	m.G0 = f
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	bz = *D(p.Add(a, base.MemoryEA(m, v(u(aC)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = bz
	bA = *D(p.Add(a, base.MemoryEA(m, v(u(aC)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = bA
	aD = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4))) = aD
	*I(p.Add(a, u(f))) = aD
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 4, 4)))
	bB = *D(p.Add(a, base.MemoryEA(m, v(u(aE)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 8))) = bB
	bC = *D(p.Add(a, base.MemoryEA(m, v(u(aE)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8))) = bC
	bD = Fn40483(m, G, f, f+24)
	a = m.M
	m.G0 = f + aB
	aP = bD
	goto q
o:
	y = *I(p.Add(a, v(u(l1))+4))
	aZ = *I(p.Add(a, u(l1)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 44, 4)))
	K = m.T0[a0].(func(*base.Module, i) i)(m, l1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	Fn32197(m, b, l1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = 0
	*I(p.Add(a, v(u(b))+32)) = y
	aj = base.B2i32(u(K) < 2)
	if u(K) < 2 {
		goto y
	}
	L = 24
z:
	*I(p.Add(a, v(u(b))+36)) = y + L
	ak = b + 32
	a4 = m.G0
	al = 48
	c = a4 - al
	m.G0 = c
	am = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	bp = *D(p.Add(a, base.MemoryEA(m, v(u(am)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = bp
	bq = *D(p.Add(a, base.MemoryEA(m, v(u(am)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = bq
	an = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = an
	*I(p.Add(a, u(c))) = an
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4)))
	br = *D(p.Add(a, base.MemoryEA(m, v(u(ao)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = br
	bs = *D(p.Add(a, base.MemoryEA(m, v(u(ao)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = bs
	bt = Fn37541(m, b+23, o, c, c+24)
	a = m.M
	m.G0 = c + al
	ap = y
	N = y
	B = bt
	O = aj
A:
	q = ap + 24
	if q != a3 {
		goto B
	}
	aF = N
	T = B
	aG = O
	goto e
y:
	L = 0
	goto z
B:
	*I(p.Add(a, v(u(b))+24)) = q
	*I(p.Add(a, v(u(b))+28)) = q + L
	aq = 24
	ar = b + aq
	a5 = m.G0
	as = 48
	e = a5 - as
	m.G0 = e
	at = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	bu = *D(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = bu
	bv = *D(p.Add(a, base.MemoryEA(m, v(u(at)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = bv
	au = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4))) = au
	*I(p.Add(a, u(e))) = au
	av = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 4, 4)))
	bw = *D(p.Add(a, base.MemoryEA(m, v(u(av)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8))) = bw
	bx = *D(p.Add(a, base.MemoryEA(m, v(u(av)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = bx
	by = Fn37541(m, b+23, o, e, e+aq)
	a = m.M
	m.G0 = e + as
	*D(p.Add(a, v(u(b))+32)) = by
	a6 = m.G0
	aw = 16
	P = a6 - aw
	m.G0 = P
	a7 = Fn29441(m, b+32, b+40, P+15)
	a = m.M
	m.G0 = P + aw
	S = *D(p.Add(a, v(u(b))+32))
	if a7 != 0 {
		aF = q
		T = S
		aG = aj
		goto e
	}
	Q = base.F64_lt(S, B)
	if Q != 0 {
		goto C
	}
	ax = O
D:
	if Q != 0 {
		goto E
	}
	ay = N
F:
	if Q != 0 {
		goto G
	}
	aO = B
H:
	ap = q
	N = ay
	B = aO
	O = ax
	goto A
C:
	ax = base.B2i32(u(K) < 2)
	goto D
E:
	ay = q
	goto F
G:
	aO = S
	goto H
w:
	az = 0
	goto x
}
func Fn40587(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var am, c, t, l, F, e, G, K, an, ao, f, ap, L, n, w, g i
	var x, q, aq, ar, as, at, au, N, av, aw, y, ax, O, ay, P, az i
	var aA, z, Q, aB, aC, R, S, T, aD, A, U, aE, k, aF, aG, aH i
	var aI, V, o, W, aJ, aK, aL, aM, aN, aO, aP, aQ, C, aR, aS, X i
	var Y, aT, Z, aU, aV, aa, r, ab, ac, ad, ae, E, af, aW i
	var ag, ah, ai, aj, aX, aY, aZ, a0 j
	var a1, a2, a3, a4, ak, al, a5, a6, a7, a8, a9, ba, s, bb, bc d
	_, _ = av, aR
	am = m.G0
	c = am - 224
	m.G0 = c
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	l = *I(p.Add(a, v(u(l0))+4))
	F = base.I32_div_s(t-l, i(24))
	if u(F) < 2 {
		goto a
	}
	if t == l {
		goto a
	}
	e = c + 136
	ag = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 8))) = ag
	ah = -1
	*J(p.Add(a, v(u(e))+56)) = ah
	G = -1
	*I(p.Add(a, v(u(e))+16)) = G
	*J(p.Add(a, v(u(e))+8)) = ah
	K = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 2))) = h(K)
	*I(p.Add(a, v(u(e))+76)) = G
	*B(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 1))) = b(K)
	Fn29288(m, c+160)
	a = m.M
	*J(p.Add(a, u(e))) = ag
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	a1 = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 8))) = a1
	a2 = *D(p.Add(a, v(u(l))+8))
	*D(p.Add(a, v(u(c))+120)) = a2
	f = c + 160
	ap = base.I32_div_s(ao-an, i(88))
	L = 0
	n = l + 40
	w = L
	g = ap
	x = L
	q = 1
f:
	if n+-16 != t {
		goto g
	}
	aq = *I(p.Add(a, v(u(e))+64))
	if aq == 0 {
		y = g
		goto h
	}
	ar = i(*B(p.Add(a, v(u(e))+72)))
	if ar != 0 {
		N = g
		goto i
	}
	as = *I(p.Add(a, v(u(l1))+4))
	at = *I(p.Add(a, u(l1)))
	au = base.I32_div_s(as-at, i(88))
	N = au
i:
	av = Fn29455(m, l1, e)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	y = N
h:
	ax = *I(p.Add(a, v(u(l1))+4))
	O = *I(p.Add(a, u(l1)))
	ay = base.I32_div_s(ax-O, i(88))
	if u(ay) <= u(y) {
		goto a
	}
	P = O + y*88
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 72, 1))))
	if az != 0 {
		goto a
	}
	aA = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(P)), 81, 1))) = b(aA)
a:
	m.G0 = c + 224
	return
g:
	a3 = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*D(p.Add(a, v(u(c))+112)) = a3
	a4 = *D(p.Add(a, base.MemoryEA(m, v(u(n+-8)), 0, 8)))
	*D(p.Add(a, v(u(c))+104)) = a4
	*I(p.Add(a, v(u(c))+100)) = c + 104
	*I(p.Add(a, v(u(c))+96)) = c + 120
	*J(p.Add(a, v(u(c))+88)) = 0
	z = c + 96
	Q = c + 88
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	ak = *D(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 8)))
	aC = *I(p.Add(a, u(z)))
	al = *D(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 8)))
	if base.F64_lt(ak, al) != 0 {
		goto j
	}
	R = 0
k:
	if base.F64_gt(ak, al) != 0 {
		goto l
	}
	S = R
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = S
	Fn29460(m, z, Q)
	a = m.M
	T = 0
	aD = *I(p.Add(a, v(u(c))+88))
	if aD != 0 {
		o = T
		goto c
	}
	A = c + 96
	U = 0
	aE = m.G0
	k = aE - 16
	m.G0 = k
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	a5 = *D(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = a5
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	a6 = *D(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 8)))
	*D(p.Add(a, u(k))) = a6
	aH = Fn29370(m, k+8, k)
	a = m.M
	if aH == U {
		V = U
		goto n
	}
	aI = Fn29461(m, A)
	a = m.M
	V = aI
n:
	m.G0 = k + 16
	if V == 0 {
		o = T
		goto c
	}
	*J(p.Add(a, v(u(c))+88)) = -420906795107
	o = 1
c:
	W = *I(p.Add(a, v(u(e))+64))
	if W == 0 {
		Z = g
		goto o
	}
	aJ = *I(p.Add(a, v(u(c))+88))
	aK = *I(p.Add(a, u(e)))
	if aJ != aK {
		goto d
	}
	if 10 < u(W) {
		goto d
	}
	aL = *I(p.Add(a, v(u(c))+92))
	aM = *I(p.Add(a, v(u(e))+4))
	if aL == aM {
		ab = g
		goto e
	}
d:
	aN = i(*B(p.Add(a, v(u(e))+72)))
	if aN != 0 {
		C = g
		goto p
	}
	aO = *I(p.Add(a, v(u(l1))+4))
	aP = *I(p.Add(a, u(l1)))
	aQ = base.I32_div_s(aO-aP, i(88))
	C = aQ
p:
	aR = Fn29455(m, l1, e)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	ai = 0
	*J(p.Add(a, v(u(c))+64)) = ai
	aj = -1
	*J(p.Add(a, v(u(c))+56)) = aj
	X = -1
	*I(p.Add(a, v(u(c))+16)) = X
	*J(p.Add(a, v(u(c))+8)) = aj
	Y = 0
	*H(p.Add(a, v(u(c))+80)) = h(Y)
	*I(p.Add(a, v(u(c))+76)) = X
	*B(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 1))) = b(Y)
	Fn29288(m, c+24)
	a = m.M
	*J(p.Add(a, u(c))) = ai
	base.MemoryCopy(m, e, c, i(82))
	aT = *I(p.Add(a, v(u(e))+64))
	if aT != 0 {
		ab = C
		goto e
	}
	Z = C
o:
	*I(p.Add(a, v(u(e))+56)) = w
	*I(p.Add(a, v(u(e))+76)) = x
	*B(p.Add(a, v(u(e))+72)) = b(o)
	*I(p.Add(a, v(u(e))+68)) = F
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = aX
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 4))) = aU
	if (o|(q^-1))&1 != 0 {
		aa = q
		goto q
	}
	aV = 1
	*B(p.Add(a, v(u(e))+80)) = b(aV)
	aa = 0
q:
	aY = *J(p.Add(a, v(u(c))+88))
	*J(p.Add(a, u(e))) = aY
	r = c + 120
	a7 = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = a7
	a8 = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = a8
	a9 = *D(p.Add(a, u(r)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = a9
	ba = *D(p.Add(a, v(u(r))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8))) = ba
	Fn29459(m, f, c+104)
	a = m.M
	ad = Z
	ae = aa
r:
	E = 1
	af = w + E
	*I(p.Add(a, v(u(e))+60)) = af
	aW = *I(p.Add(a, v(u(e))+64))
	*I(p.Add(a, v(u(e))+64)) = aW + E
	aZ = *J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8))) = aZ
	a0 = *J(p.Add(a, v(u(c))+104))
	*J(p.Add(a, v(u(c))+120)) = a0
	n = n + 24
	w = af
	g = ad
	x = x + (o ^ E)
	q = ae
	goto f
b:
	return
j:
	R = -1
	goto k
l:
	S = 1
	goto m
e:
	ac = c + 104
	s = *D(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8)))
	bb = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(s, bb) == 0 {
		goto s
	}
	*D(p.Add(a, u(f))) = s
s:
	bc = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(s, bc) == 0 {
		goto t
	}
	*D(p.Add(a, v(u(f))+16)) = s
t:
	Fn29472(m, f, ac)
	a = m.M
	ad = ab
	ae = q
	goto r
}
func Fn40591(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var am, c, t, l, F, e, G, K, an, ao, f, ap, L, n, w, g i
	var x, q, aq, ar, as, at, au, N, av, aw, y, ax, O, ay, P, az i
	var aA, z, Q, aB, aC, R, S, T, aD, A, U, aE, k, aF, aG, aH i
	var aI, V, o, W, aJ, aK, aL, aM, aN, aO, aP, aQ, C, aR, aS, X i
	var Y, aT, Z, aU, aV, aa, r, ab, ac, ad, ae, E, af, aW i
	var ag, ah, ai, aj, aX, aY, aZ, a0 j
	var a1, a2, a3, a4, ak, al, a5, a6, a7, a8, a9, ba, s, bb, bc d
	_, _ = av, aR
	am = m.G0
	c = am - 224
	m.G0 = c
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	F = base.I32_div_s(t-l, i(-24))
	if u(F) < 2 {
		goto a
	}
	if t == l {
		goto a
	}
	e = c + 136
	ag = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 8))) = ag
	ah = -1
	*J(p.Add(a, v(u(e))+56)) = ah
	G = -1
	*I(p.Add(a, v(u(e))+16)) = G
	*J(p.Add(a, v(u(e))+8)) = ah
	K = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 2))) = h(K)
	*I(p.Add(a, v(u(e))+76)) = G
	*B(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 1))) = b(K)
	Fn29288(m, c+160)
	a = m.M
	*J(p.Add(a, u(e))) = ag
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	a1 = *D(p.Add(a, base.MemoryEA(m, v(u(l+-8)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 8))) = a1
	a2 = *D(p.Add(a, base.MemoryEA(m, v(u(l+-16)), 0, 8)))
	*D(p.Add(a, v(u(c))+120)) = a2
	f = c + 160
	ap = base.I32_div_s(ao-an, i(88))
	L = 0
	n = l + -40
	w = L
	g = ap
	x = L
	q = 1
f:
	if n+16 != t {
		goto g
	}
	aq = *I(p.Add(a, v(u(e))+64))
	if aq == 0 {
		y = g
		goto h
	}
	ar = i(*B(p.Add(a, v(u(e))+72)))
	if ar != 0 {
		N = g
		goto i
	}
	as = *I(p.Add(a, v(u(l1))+4))
	at = *I(p.Add(a, u(l1)))
	au = base.I32_div_s(as-at, i(88))
	N = au
i:
	av = Fn29455(m, l1, e)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	y = N
h:
	ax = *I(p.Add(a, v(u(l1))+4))
	O = *I(p.Add(a, u(l1)))
	ay = base.I32_div_s(ax-O, i(88))
	if u(ay) <= u(y) {
		goto a
	}
	P = O + y*88
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 72, 1))))
	if az != 0 {
		goto a
	}
	aA = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(P)), 81, 1))) = b(aA)
a:
	m.G0 = c + 224
	return
g:
	a3 = *D(p.Add(a, base.MemoryEA(m, v(u(n+8)), 0, 8)))
	*D(p.Add(a, v(u(c))+112)) = a3
	a4 = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*D(p.Add(a, v(u(c))+104)) = a4
	*I(p.Add(a, v(u(c))+100)) = c + 104
	*I(p.Add(a, v(u(c))+96)) = c + 120
	*J(p.Add(a, v(u(c))+88)) = 0
	z = c + 96
	Q = c + 88
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	ak = *D(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 8)))
	aC = *I(p.Add(a, u(z)))
	al = *D(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 8)))
	if base.F64_lt(ak, al) != 0 {
		goto j
	}
	R = 0
k:
	if base.F64_gt(ak, al) != 0 {
		goto l
	}
	S = R
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = S
	Fn29460(m, z, Q)
	a = m.M
	T = 0
	aD = *I(p.Add(a, v(u(c))+88))
	if aD != 0 {
		o = T
		goto c
	}
	A = c + 96
	U = 0
	aE = m.G0
	k = aE - 16
	m.G0 = k
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	a5 = *D(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = a5
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	a6 = *D(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 8)))
	*D(p.Add(a, u(k))) = a6
	aH = Fn29370(m, k+8, k)
	a = m.M
	if aH == U {
		V = U
		goto n
	}
	aI = Fn29461(m, A)
	a = m.M
	V = aI
n:
	m.G0 = k + 16
	if V == 0 {
		o = T
		goto c
	}
	*J(p.Add(a, v(u(c))+88)) = -420906795107
	o = 1
c:
	W = *I(p.Add(a, v(u(e))+64))
	if W == 0 {
		Z = g
		goto o
	}
	aJ = *I(p.Add(a, v(u(c))+88))
	aK = *I(p.Add(a, u(e)))
	if aJ != aK {
		goto d
	}
	if 10 < u(W) {
		goto d
	}
	aL = *I(p.Add(a, v(u(c))+92))
	aM = *I(p.Add(a, v(u(e))+4))
	if aL == aM {
		ab = g
		goto e
	}
d:
	aN = i(*B(p.Add(a, v(u(e))+72)))
	if aN != 0 {
		C = g
		goto p
	}
	aO = *I(p.Add(a, v(u(l1))+4))
	aP = *I(p.Add(a, u(l1)))
	aQ = base.I32_div_s(aO-aP, i(88))
	C = aQ
p:
	aR = Fn29455(m, l1, e)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	ai = 0
	*J(p.Add(a, v(u(c))+64)) = ai
	aj = -1
	*J(p.Add(a, v(u(c))+56)) = aj
	X = -1
	*I(p.Add(a, v(u(c))+16)) = X
	*J(p.Add(a, v(u(c))+8)) = aj
	Y = 0
	*H(p.Add(a, v(u(c))+80)) = h(Y)
	*I(p.Add(a, v(u(c))+76)) = X
	*B(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 1))) = b(Y)
	Fn29288(m, c+24)
	a = m.M
	*J(p.Add(a, u(c))) = ai
	base.MemoryCopy(m, e, c, i(82))
	aT = *I(p.Add(a, v(u(e))+64))
	if aT != 0 {
		ab = C
		goto e
	}
	Z = C
o:
	*I(p.Add(a, v(u(e))+56)) = w
	*I(p.Add(a, v(u(e))+76)) = x
	*B(p.Add(a, v(u(e))+72)) = b(o)
	*I(p.Add(a, v(u(e))+68)) = F
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = aX
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 4))) = aU
	if (o|(q^-1))&1 != 0 {
		aa = q
		goto q
	}
	aV = 1
	*B(p.Add(a, v(u(e))+80)) = b(aV)
	aa = 0
q:
	aY = *J(p.Add(a, v(u(c))+88))
	*J(p.Add(a, u(e))) = aY
	r = c + 120
	a7 = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = a7
	a8 = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = a8
	a9 = *D(p.Add(a, u(r)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = a9
	ba = *D(p.Add(a, v(u(r))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8))) = ba
	Fn29459(m, f, c+104)
	a = m.M
	ad = Z
	ae = aa
r:
	E = 1
	af = w + E
	*I(p.Add(a, v(u(e))+60)) = af
	aW = *I(p.Add(a, v(u(e))+64))
	*I(p.Add(a, v(u(e))+64)) = aW + E
	aZ = *J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8))) = aZ
	a0 = *J(p.Add(a, v(u(c))+104))
	*J(p.Add(a, v(u(c))+120)) = a0
	n = n + -24
	w = af
	g = ad
	x = x + (o ^ E)
	q = ae
	goto f
b:
	return
j:
	R = -1
	goto k
l:
	S = 1
	goto m
e:
	ac = c + 104
	s = *D(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8)))
	bb = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(s, bb) == 0 {
		goto s
	}
	*D(p.Add(a, u(f))) = s
s:
	bc = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(s, bc) == 0 {
		goto t
	}
	*D(p.Add(a, v(u(f))+16)) = s
t:
	Fn29472(m, f, ac)
	a = m.M
	ad = ab
	ae = q
	goto r
}
func Fn41793(m *base.Module, l0 float64) float64 {
	var k j
	var f, r, l, b i
	var s, g, h, t, a, n, w, c, x, y, z, e, A, B, o, C d
	var D, E, q d
	k = base.I64_reinterpret_f64(l0)
	f = base.I32_wrap_i64(j(v(k)>>32)) & 2147483647
	if u(f) < 1078159482 {
		goto e
	}
	if base.F64_ne(l0, l0) != 0 {
		q = l0
		goto a
	}
	if 0 <= k {
		goto f
	}
	return d(-1)
a:
	return q
c:
	w = base.F64_mul(a, d(0.5))
	c = base.F64_mul(a, w)
	x = base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, d(-2.0109921818362437e-07)), d(4.008217827329362e-06))), d(-7.93650757867488e-05))), d(0.0015873015872548146))), d(-0.03333333333333313))), d(1))
	y = base.F64_sub(d(3), base.F64_mul(x, w))
	z = base.F64_mul(c, base.F64_div(base.F64_sub(x, y), base.F64_sub(d(6), base.F64_mul(a, y))))
	if b != 0 {
		goto g
	}
	return base.F64_sub(a, base.F64_sub(base.F64_mul(a, z), c))
h:
	if u(f) < 1016070144 {
		q = l0
		goto a
	}
	a = l0
	b = 0
	n = d(0)
	goto c
b:
	t = base.F64_sub(g, h)
	a = t
	b = l
	n = base.F64_sub(base.F64_sub(g, t), h)
	goto c
d:
	r = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(l0, d(1.4426950408889634)), base.F64_copysign(d(0.5), l0)))
	s = base.F64_convert_i32_s(r)
	l = r
	g = base.F64_add(l0, base.F64_mul(s, d(-0.6931471803691238)))
	h = base.F64_mul(s, d(1.9082149292705877e-10))
	goto b
e:
	if u(f) < 1071001155 {
		goto h
	}
	if 1072734897 < u(f) {
		goto d
	}
	if k < 0 {
		goto i
	}
	l = 1
	g = base.F64_add(l0, d(-0.6931471803691238))
	h = d(1.9082149292705877e-10)
	goto b
f:
	if base.F64_gt(l0, d(709.782712893384)) == 0 {
		goto d
	}
	return base.F64_mul(l0, d(8.98846567431158e+307))
i:
	l = -1
	g = base.F64_add(l0, d(0.6931471803691238))
	h = d(-1.9082149292705877e-10)
	goto b
g:
	e = base.F64_sub(base.F64_sub(base.F64_mul(a, base.F64_sub(z, n)), n), c)
	switch b + 1 {
	case 0:
		goto j
	default:
	case 2:
		goto k
	}
	B = base.F64_reinterpret_i64(base.I64_extend_i32_u(b+1023) << 52)
	if u(b) < 57 {
		goto l
	}
	o = base.F64_add(base.F64_sub(a, e), d(1))
	if b == 1024 {
		goto m
	}
	C = base.F64_mul(o, B)
n:
	return base.F64_add(C, d(-1))
k:
	if base.F64_lt(a, d(-0.25)) == 0 {
		goto o
	}
	return base.F64_mul(base.F64_sub(e, base.F64_add(a, d(0.5))), d(-2))
j:
	return base.F64_add(base.F64_mul(base.F64_sub(a, e), d(0.5)), d(-0.5))
o:
	A = base.F64_sub(a, e)
	return base.F64_add(base.F64_add(A, A), d(1))
l:
	D = base.F64_reinterpret_i64(base.I64_extend_i32_u(1023-b) << 52)
	if 19 < u(b) {
		goto p
	}
	E = base.F64_add(base.F64_sub(d(1), D), base.F64_sub(a, e))
q:
	q = base.F64_mul(E, B)
	goto a
m:
	C = base.F64_mul(base.F64_add(o, o), d(8.98846567431158e+307))
	goto n
p:
	E = base.F64_add(base.F64_sub(a, base.F64_add(e, D)), d(1))
	goto q
}
func Fn42059(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bB, x, bC, aE, a3, a4, ag, P, ah, bD, a5, a6, C, Q, a7, bE i
	var R, aF, bF, bG, S, aG, bH, ai, bI, T, aH, bJ, bK, U, aI, bL i
	var bM, V, aJ, bN, bO, W, aK, bP, X, bQ, Y, aL, bR, bS, Z, aM i
	var bT, aN, a8, a9, aj, aa, ak, al, bU, bV, bW, bX, bY i
	var aO, aP, ba, e, aQ, bb, E, bc, aR, aS, bZ, b0, b1, ab, b2, aT d
	var f, bd, be, am, y, z, o, aU, q, bf, bg, b3, b4, bh, bi, aV d
	var an, b, K, b5, b6, b7, b8, ao, b9, L, ca, cb, cc, cd, ap, ce d
	var w, bj, r, bk, l, bl, bm, bn, g, aW, aq, bo, bp, N, ac, cf d
	var ar, as, cg, ch, ci, cj, F, aX, ck, at, au, cl, cm, cn, co, G d
	var n, cp, av, aw, cq, cr, cs, ct, A, cu, ax, ay, cv, cw, cx, cy d
	var H, s, t, bq, h, br, O, bs, bt, ad, bu, aY, bv, bw, az, cz d
	var cA, cB, cC, aA, cD, aB, aC, cE, cF, cG, cH, c, ae, cI, cJ, cK d
	var af, cL, aZ, k, bx d
	var by, a0, bz, aD, a1, bA, a2, cM j
	_, _ = bX, bY
	bB = m.G0
	x = bB - 32
	m.G0 = x
	aO = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	aP = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 1))))
	if bC == 1 {
		goto u
	}
	e = aP
	aQ = aO
v:
	if base.F64_lt(e, d(0)) == 0 {
		goto w
	}
	E = base.F64_sub(d(1.2070912152156872), aQ)
	bc = d(0.8165004367468637)
	aR = d(0.9396926207859084)
	aS = d(-0.3420201433256687)
x:
	if base.F64_eq(E, E)&base.F64_eq(e, e) != 0 {
		goto y
	}
	f = base.F64_add(e, E)
a:
	if base.F64_lt(e, d(0)) != 0 {
		goto z
	}
	bd = base.F64_neg(f)
A:
	be = Fn33775(m, e, E)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto j
	}
	a5 = -11
	am = be
B:
	a6 = a5 + 1
	if a6 == 0 {
		goto C
	}
	y = Fn9793(m, base.F64_div(am, d(1.8972474256746104)), d(1.585895806935677))
	a = m.M
	bz = base.I64_reinterpret_f64(y)
	C = base.I32_wrap_i64(j(v(bz)>>32)) & 2147483647
	if u(C) < 1141899264 {
		goto D
	}
	if base.F64_ne(y, y) != 0 {
		aV = y
		goto k
	}
	an = base.F64_copysign(d(1.5707963267948966), y)
p:
	b = base.F64_add(an, an)
	K = base.F64_mul(b, d(0.5))
	bE = m.G0
	R = bE - 16
	m.G0 = R
	aF = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(K))>>32)) & 2147483647
	if 1072243195 < u(aF) {
		goto E
	}
	if u(aF) < 1044381696 {
		ao = K
		goto l
	}
	b5 = Fn11988(m, K, d(0), 0)
	a = m.M
	ao = b5
l:
	m.G0 = R + 16
	b9 = Fn9793(m, ao, d(0.6305584488127469))
	a = m.M
	L = base.F64_mul(base.F64_sub(d(1.8151424220741028), b), d(0.5))
	bG = m.G0
	S = bG - 16
	m.G0 = S
	aG = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(L))>>32)) & 2147483647
	if 1072243195 < u(aG) {
		goto F
	}
	if u(aG) < 1044381696 {
		ap = L
		goto m
	}
	ca = Fn11988(m, L, d(0), 0)
	a = m.M
	ap = ca
m:
	m.G0 = S + 16
	ce = Fn9793(m, ap, d(0.6305584488127469))
	a = m.M
	w = base.F64_div(base.F64_add(b9, ce), d(1.27246578267089))
	aD = base.I64_reinterpret_f64(w)
	ai = base.I32_wrap_i64(j(v(aD)>>32)) & 2147483647
	if u(ai) < 1072693248 {
		goto G
	}
	if ai+-1072693248|base.I32_wrap_i64(aD) != 0 {
		goto H
	}
	if -1 < aD {
		goto I
	}
	bj = d(3.141592653589793)
J:
	N = bj
i:
	if base.F64_lt(base.F64_abs(f), N) == 0 {
		aX = am
		goto K
	}
	ac = base.F64_add(bd, N)
	bI = m.G0
	T = bI - 16
	m.G0 = T
	aH = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(ac))>>32)) & 2147483647
	if 1072243195 < u(aH) {
		goto L
	}
	if u(aH) < 1044816030 {
		F = d(1)
		goto c
	}
	cf = Fn11982(m, ac, d(0))
	a = m.M
	F = cf
c:
	m.G0 = T + 16
	aX = base.F64_mul(be, F)
K:
	if base.F64_lt(base.F64_abs(base.F64_sub(am, aX)), d(1e-10)) == 0 {
		a5 = a6
		am = aX
		goto B
	}
	bK = m.G0
	U = bK - 16
	m.G0 = U
	aI = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(aI) {
		goto M
	}
	if u(aI) < 1045430272 {
		G = b
		goto d
	}
	ck = Fn11985(m, b, d(0), 0)
	a = m.M
	G = ck
d:
	m.G0 = U + 16
	n = base.F64_add(bc, base.F64_div(f, d(-0.6305584488127469)))
	bM = m.G0
	V = bM - 16
	m.G0 = V
	aJ = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(n))>>32)) & 2147483647
	if 1072243195 < u(aJ) {
		goto N
	}
	if u(aJ) < 1044816030 {
		A = d(1)
		goto e
	}
	cp = Fn11982(m, n, d(0))
	a = m.M
	A = cp
e:
	m.G0 = V + 16
	bO = m.G0
	W = bO - 16
	m.G0 = W
	aK = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(aK) {
		goto O
	}
	if u(aK) < 1044816030 {
		H = d(1)
		goto f
	}
	cu = Fn11982(m, b, d(0))
	a = m.M
	H = cu
f:
	m.G0 = W + 16
	s = base.F64_add(base.F64_mul(aS, H), base.F64_mul(A, base.F64_mul(aR, G)))
	a1 = base.I64_reinterpret_f64(s)
	X = base.I32_wrap_i64(j(v(a1)>>32)) & 2147483647
	if u(X) < 1072693248 {
		goto P
	}
	if X+-1072693248|base.I32_wrap_i64(a1) != 0 {
		goto Q
	}
	az = base.F64_add(base.F64_mul(s, d(1.5707963267948966)), d(7.52316384526264e-37))
n:
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = az
	bQ = m.G0
	Y = bQ - 16
	m.G0 = Y
	aL = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(aL) {
		goto R
	}
	if u(aL) < 1044381696 {
		aA = b
		goto o
	}
	cz = Fn11988(m, b, d(0), 0)
	a = m.M
	aA = cz
o:
	m.G0 = Y + 16
	bS = m.G0
	Z = bS - 16
	m.G0 = Z
	aM = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(n))>>32)) & 2147483647
	if 1072243195 < u(aM) {
		goto S
	}
	if u(aM) < 1045430272 {
		c = n
		goto g
	}
	cD = Fn11985(m, n, d(0), 0)
	a = m.M
	c = cD
g:
	m.G0 = Z + 16
	ae = base.F64_sub(base.F64_div(aR, aA), base.F64_mul(aS, A))
	if base.F64_eq(ae, ae)&base.F64_eq(c, c) != 0 {
		goto T
	}
	k = base.F64_add(c, ae)
b:
	if base.F64_lt(e, d(0)) != 0 {
		goto U
	}
	bx = base.F64_sub(d(-0.3489497672625068), k)
V:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = bx
	m.G0 = x + 32
	return
u:
	ba = d(0.6969152303867837)
	e = base.F64_sub(base.F64_mul(aO, d(0.7171535133114361)), base.F64_mul(aP, ba))
	aQ = base.F64_sub(base.F64_mul(aP, d(-0.7171535133114361)), base.F64_mul(aO, ba))
	goto v
w:
	bb = d(0.7071067811865476)
	E = base.F64_add(aQ, d(1.2070912152156872))
	bc = d(1.8226184385618593)
	aR = bb
	aS = bb
	goto x
y:
	by = base.I64_reinterpret_f64(E)
	aE = base.I32_wrap_i64(j(v(by) >> 32))
	a3 = base.I32_wrap_i64(by)
	if aE+-1072693248|a3 == 0 {
		bZ = Fn11980(m, e)
		a = m.M
		f = bZ
		goto a
	}
	a4 = i(u(aE)>>30) & 2
	a0 = base.I64_reinterpret_f64(e)
	ag = a4 | base.I32_wrap_i64(j(v(a0)>>63))
	P = base.I32_wrap_i64(j(v(a0)>>32)) & 2147483647
	if P|base.I32_wrap_i64(a0) != 0 {
		goto W
	}
	switch ag {
	default:
		aT = e
	case 2:
		goto X
	case 3:
		goto Y
	}
q:
	f = aT
	goto a
W:
	ah = aE & 2147483647
	if ah|a3 != 0 {
		goto Z
	}
	f = base.F64_copysign(d(1.5707963267948966), e)
	goto a
Y:
	f = d(-3.141592653589793)
	goto a
X:
	f = d(3.141592653589793)
	goto a
Z:
	if ah != 2146435072 {
		goto aa
	}
	if P == 2146435072 {
		b0 = *D(p.Add(a, base.MemoryEA(m, v(u(ag<<3)), 9826144, 8)))
		f = b0
		goto a
	}
	b2 = *D(p.Add(a, base.MemoryEA(m, v(u(ag<<3)), 9826176, 8)))
	aT = b2
	goto q
aa:
	if P == 2146435072 {
		goto ab
	}
	if u(P) <= u(ah+67108864) {
		goto ac
	}
ab:
	f = base.F64_copysign(d(1.5707963267948966), e)
	goto a
ac:
	if a4 == 0 {
		goto ad
	}
	if u(P+67108864) < u(ah) {
		ab = d(0)
		goto ae
	}
ad:
	b1 = Fn11980(m, base.F64_abs(base.F64_div(e, E)))
	a = m.M
	ab = b1
ae:
	switch ag {
	default:
		aT = ab
		goto q
	case 1:
		goto af
	case 2:
		goto ag
	case 3:
	}
	f = base.F64_add(base.F64_add(ab, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto a
ag:
	f = base.F64_sub(d(3.141592653589793), base.F64_add(ab, d(-1.2246467991473532e-16)))
	goto a
af:
	f = base.F64_neg(ab)
	goto a
z:
	bd = f
	goto A
j:
	return
C:
	al = Fn41819(m, x+16, -20)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto j
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8))) = 412316860618
	*I(p.Add(a, v(u(x))+4)) = 571747
	*I(p.Add(a, u(x))) = 246766
	Fn41820(m, al, x)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	an = aV
	goto p
D:
	if 1071382527 < u(C) {
		goto ai
	}
	if 1044381696 <= u(C) {
		o = y
		Q = -1
		goto h
	}
	aV = y
	goto k
h:
	aU = base.F64_mul(o, o)
	q = base.F64_mul(aU, aU)
	bf = base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	bg = base.F64_mul(aU, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(C) {
		goto aj
	}
	an = base.F64_sub(o, base.F64_mul(o, base.F64_add(bf, bg)))
	goto p
ai:
	z = base.F64_abs(y)
	if 1072889855 < u(C) {
		goto ak
	}
	if 1072037887 < u(C) {
		goto al
	}
	o = base.F64_div(base.F64_add(base.F64_add(z, z), d(-1)), base.F64_add(z, d(2)))
	Q = 0
	goto h
ak:
	if 1073971199 < u(C) {
		goto am
	}
	o = base.F64_div(base.F64_add(z, d(-1.5)), base.F64_add(base.F64_mul(z, d(1.5)), d(1)))
	Q = 2
	goto h
al:
	o = base.F64_div(base.F64_add(z, d(-1)), base.F64_add(z, d(1)))
	Q = 1
	goto h
am:
	o = base.F64_div(d(-1), z)
	Q = 3
	goto h
aj:
	a7 = Q << 3
	b3 = *D(p.Add(a, base.MemoryEA(m, v(u(a7)), 9826080, 8)))
	b4 = *D(p.Add(a, base.MemoryEA(m, v(u(a7)), 9826112, 8)))
	bh = base.F64_sub(b3, base.F64_sub(base.F64_sub(base.F64_mul(o, base.F64_add(bf, bg)), b4), o))
	if bz < 0 {
		goto an
	}
	bi = bh
ao:
	aV = bi
	goto k
an:
	bi = base.F64_neg(bh)
	goto ao
E:
	if !(u(aF) < 2146435072) {
		ao = base.F64_sub(K, K)
		goto l
	}
	bF = Fn11984(m, K, R)
	a = m.M
	b6 = *D(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8)))
	b7 = *D(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 8)))
	b8 = Fn11988(m, b6, b7, bF&1)
	a = m.M
	ao = b8
	goto l
F:
	if !(u(aG) < 2146435072) {
		ap = base.F64_sub(L, L)
		goto m
	}
	bH = Fn11984(m, L, S)
	a = m.M
	cb = *D(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8)))
	cc = *D(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 8)))
	cd = Fn11988(m, cb, cc, bH&1)
	a = m.M
	ap = cd
	goto m
G:
	if 1071644671 < u(ai) {
		goto ap
	}
	if u(ai) < 1012924417 {
		bp = d(1.5707963267948966)
		goto r
	}
	r = base.F64_mul(w, w)
	N = base.F64_add(base.F64_sub(base.F64_sub(d(6.123233995736766e-17), base.F64_mul(w, base.F64_div(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1))))), w), d(1.5707963267948966))
	goto i
H:
	N = base.F64_div(d(0), base.F64_sub(w, w))
	goto i
I:
	bj = d(0)
	goto J
r:
	N = bp
	goto i
ap:
	if !(-1 < aD) {
		bk = d(1)
		l = base.F64_mul(base.F64_add(w, bk), d(0.5))
		bl = base.F64_sqrt(l)
		bm = base.F64_sub(d(1.5707963267948966), base.F64_add(bl, base.F64_add(base.F64_mul(bl, base.F64_div(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), bk))), d(-6.123233995736766e-17))))
		N = base.F64_add(bm, bm)
		goto i
	}
	bn = d(1)
	g = base.F64_mul(base.F64_sub(bn, w), d(0.5))
	aW = base.F64_sqrt(g)
	aq = base.F64_reinterpret_i64(base.I64_reinterpret_f64(aW) & -4294967296)
	bo = base.F64_add(base.F64_add(base.F64_mul(base.F64_div(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), bn)), aW), base.F64_div(base.F64_sub(g, base.F64_mul(aq, aq)), base.F64_add(aW, aq))), aq)
	bp = base.F64_add(bo, bo)
	goto r
L:
	if !(u(aH) < 2146435072) {
		F = base.F64_sub(ac, ac)
		goto c
	}
	bJ = Fn11984(m, ac, T)
	a = m.M
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 8)))
	as = *D(p.Add(a, u(T)))
	switch bJ & 3 {
	default:
	case 1:
		goto aq
	case 2:
		goto ar
	case 3:
		goto as
	}
	cg = Fn11982(m, as, ar)
	a = m.M
	F = cg
	goto c
as:
	cj = Fn11985(m, as, ar, 1)
	a = m.M
	F = cj
	goto c
ar:
	ci = Fn11982(m, as, ar)
	a = m.M
	F = base.F64_neg(ci)
	goto c
aq:
	ch = Fn11985(m, as, ar, 1)
	a = m.M
	F = base.F64_neg(ch)
	goto c
M:
	if !(u(aI) < 2146435072) {
		G = base.F64_sub(b, b)
		goto d
	}
	bL = Fn11984(m, b, U)
	a = m.M
	at = *D(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 8)))
	au = *D(p.Add(a, u(U)))
	switch bL & 3 {
	default:
	case 1:
		goto at
	case 2:
		goto au
	case 3:
		goto av
	}
	cl = Fn11985(m, au, at, 1)
	a = m.M
	G = cl
	goto d
av:
	co = Fn11982(m, au, at)
	a = m.M
	G = base.F64_neg(co)
	goto d
au:
	cn = Fn11985(m, au, at, 1)
	a = m.M
	G = base.F64_neg(cn)
	goto d
at:
	cm = Fn11982(m, au, at)
	a = m.M
	G = cm
	goto d
N:
	if !(u(aJ) < 2146435072) {
		A = base.F64_sub(n, n)
		goto e
	}
	bN = Fn11984(m, n, V)
	a = m.M
	av = *D(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 8)))
	aw = *D(p.Add(a, u(V)))
	switch bN & 3 {
	default:
	case 1:
		goto aw
	case 2:
		goto ax
	case 3:
		goto ay
	}
	cq = Fn11982(m, aw, av)
	a = m.M
	A = cq
	goto e
ay:
	ct = Fn11985(m, aw, av, 1)
	a = m.M
	A = ct
	goto e
ax:
	cs = Fn11982(m, aw, av)
	a = m.M
	A = base.F64_neg(cs)
	goto e
aw:
	cr = Fn11985(m, aw, av, 1)
	a = m.M
	A = base.F64_neg(cr)
	goto e
O:
	if !(u(aK) < 2146435072) {
		H = base.F64_sub(b, b)
		goto f
	}
	bP = Fn11984(m, b, W)
	a = m.M
	ax = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 8)))
	ay = *D(p.Add(a, u(W)))
	switch bP & 3 {
	default:
	case 1:
		goto az
	case 2:
		goto aA
	case 3:
		goto aB
	}
	cv = Fn11982(m, ay, ax)
	a = m.M
	H = cv
	goto f
aB:
	cy = Fn11985(m, ay, ax, 1)
	a = m.M
	H = cy
	goto f
aA:
	cx = Fn11982(m, ay, ax)
	a = m.M
	H = base.F64_neg(cx)
	goto f
az:
	cw = Fn11985(m, ay, ax, 1)
	a = m.M
	H = base.F64_neg(cw)
	goto f
P:
	if 1071644671 < u(X) {
		goto aC
	}
	if u(X+-1048576) < 1044381696 {
		bw = s
		goto s
	}
	t = base.F64_mul(s, s)
	az = base.F64_add(base.F64_mul(s, base.F64_div(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1)))), s)
	goto n
Q:
	az = base.F64_div(d(0), base.F64_sub(s, s))
	goto n
s:
	az = bw
	goto n
aC:
	bq = d(1)
	h = base.F64_mul(base.F64_sub(bq, base.F64_abs(s)), d(0.5))
	br = base.F64_div(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), bq))
	O = base.F64_sqrt(h)
	if u(X) < 1072640819 {
		goto aD
	}
	bs = base.F64_add(base.F64_mul(O, br), O)
	aY = base.F64_sub(d(1.5707963267948966), base.F64_add(base.F64_add(bs, bs), d(-6.123233995736766e-17)))
aE:
	if a1 < 0 {
		goto aF
	}
	bv = aY
aG:
	bw = bv
	goto s
aD:
	bt = d(0.7853981633974483)
	ad = base.F64_reinterpret_i64(base.I64_reinterpret_f64(O) & -4294967296)
	bu = base.F64_div(base.F64_sub(h, base.F64_mul(ad, ad)), base.F64_add(O, ad))
	aY = base.F64_add(base.F64_sub(base.F64_sub(bt, base.F64_add(ad, ad)), base.F64_sub(base.F64_mul(base.F64_add(O, O), br), base.F64_sub(d(6.123233995736766e-17), base.F64_add(bu, bu)))), bt)
	goto aE
aF:
	bv = base.F64_neg(aY)
	goto aG
R:
	if !(u(aL) < 2146435072) {
		aA = base.F64_sub(b, b)
		goto o
	}
	bR = Fn11984(m, b, Y)
	a = m.M
	cA = *D(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8)))
	cB = *D(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 8)))
	cC = Fn11988(m, cA, cB, bR&1)
	a = m.M
	aA = cC
	goto o
S:
	if !(u(aM) < 2146435072) {
		c = base.F64_sub(n, n)
		goto g
	}
	bT = Fn11984(m, n, Z)
	a = m.M
	aB = *D(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 8)))
	aC = *D(p.Add(a, u(Z)))
	switch bT & 3 {
	default:
	case 1:
		goto aH
	case 2:
		goto aI
	case 3:
		goto aJ
	}
	cE = Fn11985(m, aC, aB, 1)
	a = m.M
	c = cE
	goto g
aJ:
	cH = Fn11982(m, aC, aB)
	a = m.M
	c = base.F64_neg(cH)
	goto g
aI:
	cG = Fn11985(m, aC, aB, 1)
	a = m.M
	c = base.F64_neg(cG)
	goto g
aH:
	cF = Fn11982(m, aC, aB)
	a = m.M
	c = cF
	goto g
T:
	bA = base.I64_reinterpret_f64(ae)
	aN = base.I32_wrap_i64(j(v(bA) >> 32))
	a8 = base.I32_wrap_i64(bA)
	if aN+-1072693248|a8 == 0 {
		cI = Fn11980(m, c)
		a = m.M
		k = cI
		goto b
	}
	a9 = i(u(aN)>>30) & 2
	a2 = base.I64_reinterpret_f64(c)
	aj = a9 | base.I32_wrap_i64(j(v(a2)>>63))
	aa = base.I32_wrap_i64(j(v(a2)>>32)) & 2147483647
	if aa|base.I32_wrap_i64(a2) != 0 {
		goto aK
	}
	switch aj {
	default:
		aZ = c
	case 2:
		goto aL
	case 3:
		goto aM
	}
t:
	k = aZ
	goto b
aK:
	ak = aN & 2147483647
	if ak|a8 != 0 {
		goto aN
	}
	k = base.F64_copysign(d(1.5707963267948966), c)
	goto b
aM:
	k = d(-3.141592653589793)
	goto b
aL:
	k = d(3.141592653589793)
	goto b
aN:
	if ak != 2146435072 {
		goto aO
	}
	if aa == 2146435072 {
		cJ = *D(p.Add(a, base.MemoryEA(m, v(u(aj<<3)), 9826144, 8)))
		k = cJ
		goto b
	}
	cL = *D(p.Add(a, base.MemoryEA(m, v(u(aj<<3)), 9826176, 8)))
	aZ = cL
	goto t
aO:
	if aa == 2146435072 {
		goto aP
	}
	if u(aa) <= u(ak+67108864) {
		goto aQ
	}
aP:
	k = base.F64_copysign(d(1.5707963267948966), c)
	goto b
aQ:
	if a9 == 0 {
		goto aR
	}
	if u(aa+67108864) < u(ak) {
		af = d(0)
		goto aS
	}
aR:
	cK = Fn11980(m, base.F64_abs(base.F64_div(c, ae)))
	a = m.M
	af = cK
aS:
	switch aj {
	default:
		aZ = af
		goto t
	case 1:
		goto aT
	case 2:
		goto aU
	case 3:
	}
	k = base.F64_add(base.F64_add(af, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto b
aU:
	k = base.F64_sub(d(3.141592653589793), base.F64_add(af, d(-1.2246467991473532e-16)))
	goto b
aT:
	k = base.F64_neg(af)
	goto b
U:
	bx = base.F64_add(k, d(-1.9198621771937625))
	goto V
ah:
	bW = i(m.ExcTag)
	cM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = x
	*I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4))) = 10891920
	bX = Fn8971(m, al+8)
	a = m.M
	bY = Fn8959(m, al)
	a = m.M
	{
		m.ExcTag = u(bW)
		m.ExcVals[0] = v(cM)
		m.ExcPending = 1
	}
	goto j
}
func Fn42346(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aF, b, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, t i
	var aT, ab, aU, w, ac, ad, aV, x, ae, y i
	var B, q, N, af, aW, f, g, ag, c, ah, r, ai, aj, z, ak, O d
	var al, am, C, P, an, ao, ap, aq, Q, ar, as, at, h, l, au, e d
	var av, s, aw, ax, A, ay, R, az, aA, E, aX, aB, aC, aD, S d
	var T, U, n, V, W, aY, aZ, F, G, H, a0, a1, aE, X, o, Y j
	var Z, a2, a3, I, K, L, a4, a5, a6, a7, a8, a9, ba, bb, aa j
	aF = m.G0
	b = aF - 80
	m.G0 = b
	aG = base.AtomicLoad32_8u(m, i(0), i(18373280))
	if aG&1 != 0 {
		goto f
	}
	aH = Fn8947(m, 18373280)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18373272, 8))) = 4614256656552045848
	Fn8949(m, 18373280)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
f:
	aK = base.AtomicLoad32_8u(m, i(0), i(18373296))
	if aK&1 != 0 {
		goto g
	}
	aL = Fn8947(m, 18373296)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18373288, 8))) = 4609753056924675352
	Fn8949(m, 18373296)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
g:
	aO = base.AtomicLoad32_8u(m, i(0), i(18373312))
	if aO&1 != 0 {
		goto h
	}
	aP = Fn8947(m, 18373312)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18373304, 8))) = 4605249457297304856
	Fn8949(m, 18373312)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
h:
	B = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	N = base.F64_abs(q)
	aS = 0
	af = *D(p.Add(a, base.MemoryEA(m, 0, 18373304, 8)))
	if base.F64_le(N, af) == aS {
		goto l
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = B
	aW = *D(p.Add(a, k[15]))
	f = base.F64_div(base.F64_mul(q, d(8)), base.F64_mul(aW, d(3)))
	T = base.I64_reinterpret_f64(f)
	t = base.I32_wrap_i64(j(v(T)>>32)) & 2147483647
	if u(t) < 1072693248 {
		goto m
	}
	if t+-1072693248|base.I32_wrap_i64(T) != 0 {
		goto n
	}
	C = base.F64_add(base.F64_mul(f, d(1.5707963267948966)), d(7.52316384526264e-37))
b:
	S = C
i:
	*D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = S
	m.G0 = b + 80
	return
a:
	return
l:
	aT = 0
	P = *D(p.Add(a, k[14]))
	if base.F64_lt(N, P) == aT {
		goto o
	}
	ab = b + 48
	aU = m.G0
	w = aU - 16
	m.G0 = w
	U = base.I64_reinterpret_f64(N)
	n = U & 4503599627370495
	V = j(v(U)>>52) & 2047
	if V == 0 {
		goto p
	}
	if V == 2047 {
		goto q
	}
	F = n << 60
	G = V + 15360
	H = j(v(n) >> 4)
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 8))) = G<<48 | U&j(-9223372036854775807-1) | H
	m.G0 = w + 16
	a0 = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8)))
	a1 = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8)))
	aE = 0
	Fn9602(m, b+32, a0, a1, aE, -4611404543450677248)
	a = m.M
	ad = b + 64
	an = *D(p.Add(a, k[15]))
	aV = m.G0
	x = aV - 16
	m.G0 = x
	X = base.I64_reinterpret_f64(an)
	o = X & 4503599627370495
	Y = j(v(X)>>52) & 2047
	if Y == aE {
		goto r
	}
	if Y == 2047 {
		goto s
	}
	I = o << 60
	K = Y + 15360
	L = j(v(o) >> 4)
d:
	*J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8))) = I
	*J(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 8))) = K<<48 | X&j(-9223372036854775807-1) | L
	m.G0 = x + 16
	a4 = *J(p.Add(a, v(u(b))+32))
	a5 = *J(p.Add(a, v(u(b))+40))
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8)))
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8)))
	Fn9595(m, b+16, a4, a5, a6, a7)
	a = m.M
	a8 = *J(p.Add(a, v(u(b))+16))
	a9 = *J(p.Add(a, v(u(b))+24))
	Fn9591(m, b, a8, a9, 0, 4611686018427387904)
	a = m.M
	ao = base.F64_floor(base.F64_add(base.F64_div(base.F64_add(B, B), an), d(2)))
	if base.F64_ge(ao, d(4)) != 0 {
		goto t
	}
	ap = ao
u:
	aq = base.F64_add(base.F64_mul(af, d(-3)), base.F64_mul(P, ap))
	ba = *J(p.Add(a, u(b)))
	bb = *J(p.Add(a, v(u(b))+8))
	Q = Fn9604(m, ba, bb)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = base.F64_add(aq, base.F64_div(base.F64_sub(B, aq), Q))
	ar = d(0)
	if base.F64_lt(q, ar) != 0 {
		goto v
	}
	as = ar
w:
	if base.F64_gt(q, d(0)) != 0 {
		goto x
	}
	at = as
y:
	h = base.F64_add(base.F64_div(base.F64_mul(Q, Q), d(-3)), d(1))
	aa = base.I64_reinterpret_f64(h)
	y = base.I32_wrap_i64(j(v(aa)>>32)) & 2147483647
	if u(y) < 1072693248 {
		goto z
	}
	if y+-1072693248|base.I32_wrap_i64(aa) != 0 {
		goto A
	}
	E = base.F64_add(base.F64_mul(h, d(1.5707963267948966)), d(7.52316384526264e-37))
e:
	S = base.F64_mul(at, E)
	goto i
m:
	if 1071644671 < u(t) {
		goto B
	}
	if u(t+-1048576) < 1044381696 {
		am = f
		goto j
	}
	g = base.F64_mul(f, f)
	C = base.F64_add(base.F64_mul(f, base.F64_div(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1)))), f)
	goto b
n:
	C = base.F64_div(d(0), base.F64_sub(f, f))
	goto b
j:
	C = am
	goto b
B:
	ag = d(1)
	c = base.F64_mul(base.F64_sub(ag, base.F64_abs(f)), d(0.5))
	ah = base.F64_div(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), ag))
	r = base.F64_sqrt(c)
	if u(t) < 1072640819 {
		goto C
	}
	ai = base.F64_add(base.F64_mul(r, ah), r)
	O = base.F64_sub(d(1.5707963267948966), base.F64_add(base.F64_add(ai, ai), d(-6.123233995736766e-17)))
D:
	if T < 0 {
		goto E
	}
	al = O
F:
	am = al
	goto j
C:
	aj = d(0.7853981633974483)
	z = base.F64_reinterpret_i64(base.I64_reinterpret_f64(r) & -4294967296)
	ak = base.F64_div(base.F64_sub(c, base.F64_mul(z, z)), base.F64_add(r, z))
	O = base.F64_add(base.F64_sub(base.F64_sub(aj, base.F64_add(z, z)), base.F64_sub(base.F64_mul(base.F64_add(r, r), ah), base.F64_sub(d(6.123233995736766e-17), base.F64_add(ak, ak)))), aj)
	goto D
E:
	al = base.F64_neg(O)
	goto F
o:
	aX = *D(p.Add(a, k[15]))
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = base.F64_neg(aX)
	aB = d(0)
	if base.F64_lt(q, aB) != 0 {
		goto G
	}
	aC = aB
H:
	if base.F64_gt(q, d(0)) != 0 {
		goto I
	}
	aD = aC
J:
	S = base.F64_mul(aD, P)
	goto i
p:
	if base.B2i32(n == 0) == 0 {
		goto K
	}
	W = 0
	F = W
	G = W
	H = W
	goto c
q:
	F = n << 60
	G = 32767
	H = j(v(n) >> 4)
	goto c
K:
	ac = base.I32_wrap_i64(base.I64_clz(n))
	Fn9606(m, w, n, 0, ac+49)
	a = m.M
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	aZ = *J(p.Add(a, u(w)))
	F = aZ
	G = base.I64_extend_i32_u(15372 - ac)
	H = aY ^ 281474976710656
	goto c
r:
	if base.B2i32(o == 0) == 0 {
		goto L
	}
	Z = 0
	I = Z
	K = Z
	L = Z
	goto d
s:
	I = o << 60
	K = 32767
	L = j(v(o) >> 4)
	goto d
L:
	ae = base.I32_wrap_i64(base.I64_clz(o))
	Fn9606(m, x, o, 0, ae+49)
	a = m.M
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	a3 = *J(p.Add(a, u(x)))
	I = a3
	K = base.I64_extend_i32_u(15372 - ae)
	L = a2 ^ 281474976710656
	goto d
t:
	ap = d(3)
	goto u
v:
	as = d(-1)
	goto w
x:
	at = d(1)
	goto y
z:
	if 1071644671 < u(y) {
		goto M
	}
	if u(y+-1048576) < 1044381696 {
		aA = h
		goto k
	}
	l = base.F64_mul(h, h)
	E = base.F64_add(base.F64_mul(h, base.F64_div(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1)))), h)
	goto e
A:
	E = base.F64_div(d(0), base.F64_sub(h, h))
	goto e
k:
	E = aA
	goto e
M:
	au = d(1)
	e = base.F64_mul(base.F64_sub(au, base.F64_abs(h)), d(0.5))
	av = base.F64_div(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), au))
	s = base.F64_sqrt(e)
	if u(y) < 1072640819 {
		goto N
	}
	aw = base.F64_add(base.F64_mul(s, av), s)
	R = base.F64_sub(d(1.5707963267948966), base.F64_add(base.F64_add(aw, aw), d(-6.123233995736766e-17)))
O:
	if aa < 0 {
		goto P
	}
	az = R
Q:
	aA = az
	goto k
N:
	ax = d(0.7853981633974483)
	A = base.F64_reinterpret_i64(base.I64_reinterpret_f64(s) & -4294967296)
	ay = base.F64_div(base.F64_sub(e, base.F64_mul(A, A)), base.F64_add(s, A))
	R = base.F64_add(base.F64_sub(base.F64_sub(ax, base.F64_add(A, A)), base.F64_sub(base.F64_mul(base.F64_add(s, s), av), base.F64_sub(d(6.123233995736766e-17), base.F64_add(ay, ay)))), ax)
	goto O
P:
	az = base.F64_neg(R)
	goto Q
G:
	aC = d(-1)
	goto H
I:
	aD = d(1)
	goto J
}
func Fn44760(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, s, d, k, f, t, w, n, x, g, o, q, r, y, z, A i
	var C, D, E, F i
	var c, l, G, K, L, N, O j
	e = 0
	s = m.G0
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = c
	*I(p.Add(a, u(l0))) = 11013056
	d = 1
	*I(p.Add(a, v(u(l0))+8)) = d
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(24), 8))), v(c))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = c
	*J(p.Add(a, v(u(l0))+16)) = c
	*I(p.Add(a, v(u(l0))+32)) = d
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(48), 8))), v(c))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8))) = c
	*J(p.Add(a, v(u(l0))+40)) = c
	*I(p.Add(a, v(u(l0))+56)) = d
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(72), 8))), v(c))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 8))) = c
	*J(p.Add(a, v(u(l0))+64)) = c
	*I(p.Add(a, v(u(l0))+80)) = d
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(96), 8))), v(c))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8))) = c
	*J(p.Add(a, v(u(l0))+88)) = c
	*I(p.Add(a, v(u(l0))+104)) = d
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(120), 8))), v(c))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = c
	*J(p.Add(a, v(u(l0))+112)) = c
	*I(p.Add(a, v(u(l0))+128)) = d
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(144), 8))), v(c))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 8))) = c
	*J(p.Add(a, v(u(l0))+136)) = c
	*I(p.Add(a, v(u(l0))+152)) = d
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(168), 8))), v(c))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 8))) = c
	*H(p.Add(a, v(u(l0))+176)) = h(e)
	*J(p.Add(a, v(u(l0))+160)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+204)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 268, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+276)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 340, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+348)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 412, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+420)), 0, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 496, 4))) = e
	k = *I(p.Add(a, base.MemoryEA(m, 0, 17901600, 4)))
	*I(p.Add(a, v(u(l0))+192)) = k
	*I(p.Add(a, v(u(l0))+264)) = k
	*I(p.Add(a, v(u(l0))+336)) = k
	*I(p.Add(a, v(u(l0))+408)) = k
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+484)), 0, 2))) = h(e)
	*I(p.Add(a, v(u(l0))+480)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 508, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 520, 4))) = e
	*I(p.Add(a, v(u(l0))+488)) = l0 + 492
	*I(p.Add(a, v(u(l0))+492)) = l0 + 488
	*I(p.Add(a, v(u(l0))+500)) = l0 + 504
	*I(p.Add(a, v(u(l0))+504)) = l0 + 500
	*I(p.Add(a, v(u(l0))+512)) = l0 + 516
	*I(p.Add(a, v(u(l0))+516)) = l0 + 512
	f = Fn9012(m, 40)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		y = i(m.ExcTag)
		O = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = s
		z = *I(p.Add(a, base.MemoryEA(m, v(u(l0+340)), 0, 4)))
		if -1 < z {
		} else {
			A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 344, 4)))
			Fn9058(m, A)
			a = m.M
		}
		C = *I(p.Add(a, base.MemoryEA(m, v(u(l0+268)), 0, 4)))
		if -1 < C {
		} else {
			D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 4)))
			Fn9058(m, D)
			a = m.M
		}
		E = *I(p.Add(a, base.MemoryEA(m, v(u(l0+196)), 0, 4)))
		if -1 < E {
		} else {
			F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 4)))
			Fn9058(m, F)
			a = m.M
		}
		{
			m.ExcTag = u(y)
			m.ExcVals[0] = v(O)
			m.ExcPending = 1
		}
		return 0
	}
	w = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(w)
	n = f + 4
	base.MemoryFill(m, n, i(0), i(36))
	x = m.G0
	g = x - 32
	o = g + 8
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = l
	q = g + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = l
	r = g + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = l
	G = *J(p.Add(a, u(g)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = G
	K = *J(p.Add(a, u(o)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+12)), 0, 8))) = K
	L = *J(p.Add(a, u(q)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+20)), 0, 8))) = L
	N = *J(p.Add(a, u(r)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+28)), 0, 8))) = N
	*I(p.Add(a, v(u(l0))+180)) = f
	return l0
}
func Fn45124(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ag, L, t, g, f, d, c, ah, k, N, O, w, ai, l, aj, ak i
	var P, al, q, Q, x, R, am, S, T, U, V, an, r, y, W, z i
	var X, ao, ap, Y, n, Z, aa, ab, s, ac, A, aq, C, ad, ae, o i
	var ar, as, at, au, D, e, E, af, F, G, K, av i
	var aw, ax j
	ag = m.G0
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if L == 0 {
		goto c
	}
	t = 0
	g = L
	f = t
	d = t
	c = t
i:
	if g == 0 {
		goto j
	}
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1699, 1))))
	if ah != 0 {
		F = f
		G = d
		K = c
		goto d
	}
	k = *I(p.Add(a, u(g)))
	N = 0
	O = *I(p.Add(a, v(u(g))+160))
	if O == N {
		l = N
		goto e
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 444, 4)))
	if 63 < u(w) {
		l = 0
		goto e
	}
	if w != 0 {
		l = w
		goto e
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4)))
	l = ai
e:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 320, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 24, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 552, 4)))
	if P == 0 {
		goto f
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 556, 4)))
	q = al + 28
	Q = P
k:
	x = 1
	R = *I(p.Add(a, base.MemoryEA(m, v(u(q+-4)), 0, 4)))
	if R == 3 {
		n = x
		goto a
	}
	if R&-2 == 4 {
		n = x
		goto a
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if u(am+-3) <= 2 {
		n = x
		goto a
	}
	S = Q + -1
	if S == 0 {
		goto f
	}
	q = q + 40
	Q = S
	goto k
g:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
d:
	av = *I(p.Add(a, v(u(g))+8))
	g = av
	f = F
	d = G
	c = K
	goto i
h:
	e = D + s
	E = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 13, 2))) = h(E)
	*B(p.Add(a, v(u(e))+12)) = b(n)
	*I(p.Add(a, v(u(e))+8)) = aa
	*I(p.Add(a, v(u(e))+4)) = l
	*I(p.Add(a, u(e))) = Z
	*B(p.Add(a, base.MemoryEA(m, v(u(e+15)), 0, 1))) = b(E)
	af = e - ac<<4
	if s == E {
		goto l
	}
	base.MemoryCopy(m, af, c, s)
l:
	if c == 0 {
		goto m
	}
	Fn9018(m, c, C)
	a = m.M
m:
	F = D + o<<4
	G = e + 16
	K = af
	goto d
b:
	au = i(m.ExcTag)
	ax = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = ag
	if c == 0 {
		goto n
	}
	Fn9018(m, c, f-c)
	a = m.M
n:
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(ax)
		m.ExcPending = 1
	}
	return
a:
	Z = *I(p.Add(a, v(u(k))+204))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4)))
	if u(f) <= u(d) {
		goto o
	}
	ab = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 13, 2))) = h(ab)
	*B(p.Add(a, v(u(d))+12)) = b(n)
	*I(p.Add(a, v(u(d))+8)) = aa
	*I(p.Add(a, v(u(d))+4)) = l
	*I(p.Add(a, u(d))) = Z
	*B(p.Add(a, base.MemoryEA(m, v(u(d+15)), 0, 1))) = b(ab)
	F = f
	G = d + 16
	K = c
	goto d
f:
	n = 0
	goto a
j:
	if d == c {
		goto p
	}
	T = d - c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = T >> 4
	U = 0
	V = Fn52206(m, T, U)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = V
	r = U
q:
	y = V + r
	W = 4
	z = c + r
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(z+W)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(y+W)), 0, 8))) = aw
	X = 12
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+X)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(y+X)), 0, 1))) = b(ao)
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = ap
	Y = r + 16
	if c+Y != d {
		r = Y
		goto q
	}
p:
	if c == 0 {
		goto c
	}
	Fn9018(m, c, f-c)
	a = m.M
	goto c
o:
	s = d - c
	ac = s >> 4
	A = ac + 1
	if u(A) < 268435456 {
		goto r
	}
	Fn45125(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	goto g
r:
	C = f - c
	ad = C >> 3
	if u(A) < u(ad) {
		goto s
	}
	ae = A
t:
	if u(C) < 2147483632 {
		goto u
	}
	o = 268435455
v:
	if o == 0 {
		D = 0
		goto h
	}
	if u(o) < 268435456 {
		goto w
	}
	Fn9770(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	goto g
s:
	ae = ad
	goto t
u:
	o = ae
	goto v
w:
	as = Fn9012(m, o<<4)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	D = as
	goto h
}
func Fn45565(m *base.Module, l0 int32) int32 {
	a := m.M
	var T, f, U, C, V, W, D, X, E, Y, Z, aa, ab, F, ac, ad i
	var ae, af, ag, G, H, ah, ai, K, aj, ak, al, am, c, an, ao, h i
	var L, ap, l, N, d, O, n, aq, ar, as, P, e, at, o, q, au i
	var av, r, Q, g, R, s, S, t, aw, w, x, ax, y, z, ay, az i
	var aA, aB, aC, aD, aE, A i
	var aF j
	_, _, _ = ay, aB, aD
	T = m.G0
	f = T - 16
	m.G0 = f
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1496, 1))))
	if U != 0 {
		A = 0
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 7980, 8))) = 4294967296
	C = *I(p.Add(a, v(u(l0))+1508))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 16, 4)))
	D = m.T0[W].(func(*base.Module, i) i)(m, C)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if D == 4 {
		goto c
	}
	E = *I(p.Add(a, v(u(l0))+1508))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 4)))
	aa = m.T0[Z].(func(*base.Module, i) i)(m, E)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto c
	}
	if D != 1 {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 10248, 8))) = 0
	F = 0
	*B(p.Add(a, v(u(l0))+v(k[16]))) = b(F)
	*J(p.Add(a, v(u(l0))+v(k[17]))) = 4
	*B(p.Add(a, v(u(l0))+v(k[18]))) = b(F)
i:
	G = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 9716, 1))) = b(G)
	H = 1
	*B(p.Add(a, v(u(l0))+1496)) = b(H)
	ah = Fn45563(m, l0, H)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		A = G
		goto b
	}
c:
	K = *I(p.Add(a, v(u(l0))+1508))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 36, 4)))
	m.T0[ak].(func(*base.Module, i))(m, K)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = 0
	*B(p.Add(a, v(u(l0))+1496)) = b(am)
	c = Fn9626(m, f)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = 0
	L = Fn64572(m, ao, 65536, h, h)
	a = m.M
	if L == h {
		goto j
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = 1
j:
	ap = *I(p.Add(a, u(c)))
	l = 0
	N = Fn64572(m, ap, 2, l, l)
	a = m.M
	if N == l {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = 10729
k:
	d = 0
l:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[19]))), 0, 1))))
	if O == 47 {
		goto e
	}
	if O == 92 {
		goto e
	}
	d = d + -1
	goto l
b:
	m.G0 = f + 16
	return A
a:
	return 0
h:
	ac = *I(p.Add(a, v(u(l0))+1508))
	ad = *I(p.Add(a, u(l0)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 32, 4)))
	af = m.T0[ae].(func(*base.Module, i, i) i)(m, l0, ac)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto c
	}
	goto i
e:
	n = 0
	if d != -10 {
		e = n
		goto d
	}
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[20]))), 0, 1))))
	if aq != 112 {
		e = n
		goto d
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[21]))), 0, 1))))
	if ar != 108 {
		e = n
		goto d
	}
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[22]))), 0, 1))))
	if as == 95 {
		goto m
	}
	P = 0
n:
	e = P
d:
	if e == 0 {
		goto f
	}
	at = *I(p.Add(a, u(c)))
	o = 0
	q = Fn64572(m, at, 512, o, o)
	a = m.M
	if q == o {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = e
	au = Fn9478(m, e)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4))) = au
f:
	av = *I(p.Add(a, u(c)))
	r = 0
	Q = Fn64572(m, av, 128, r, r)
	a = m.M
	if Q == r {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = 434
o:
	g = 26
p:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[23]))), 0, 1))))
	if R == 47 {
		goto g
	}
	if R == 92 {
		goto g
	}
	s = -1
	S = g + s
	if S != s {
		g = S
		goto p
	}
	t = s
q:
	aw = *I(p.Add(a, u(c)))
	w = 0
	x = Fn64572(m, aw, 64, w, w)
	a = m.M
	if x == w {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = 25 - t
	*I(p.Add(a, u(x))) = t + 513078
r:
	ax = *I(p.Add(a, u(c)))
	y = 0
	z = Fn64572(m, ax, 256, y, y)
	a = m.M
	if z == y {
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))) = 12
	*I(p.Add(a, u(z))) = 255658
s:
	ay = Fn9627(m, c, 10729, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto t
	}
	aD = Fn9629(m, c)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	A = 1
	goto b
m:
	P = 305676
	goto n
t:
	aA = i(m.ExcTag)
	aF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	aB = Fn9629(m, c)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	{
		m.ExcTag = u(aA)
		m.ExcVals[0] = v(aF)
		m.ExcPending = 1
	}
	goto a
g:
	t = g
	goto q
}
func Fn45603(m *base.Module, l0 int32) {
	var ag u
	a := m.M
	var ah, f, O, ai, aj, P, Q, c, q, ak, R, r, T, s, t, al i
	var am, an, ao, d, ap, aq, w, V, ar, x, W, e, X, y, as, at i
	var au, Y, g, av, z, A, aw, ax, C, Z, l, aa, D, ab, E, ay i
	var F, G, az, H, K, aA, aB, ac, aC, aD, aE, aF, aG, aH, aI, aJ i
	var aK, aL, aM, n, aN, ad, aO, o, h, aP, ae, L, af, N, aQ, aR i
	var aS j
	_, _, _, _, _ = ai, aC, aF, aH, aR
	ah = m.G0
	f = ah - 32
	m.G0 = f
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	ai = Fn9563(m, O+4, 0)
	a = m.M
	aj = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))) = b(aj)
	P = *I(p.Add(a, u(l0)))
	Q = l0 + 4
	if P == Q {
		goto h
	}
	c = P
i:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 177, 1))))
	if ak != 1 {
		goto j
	}
	R = *I(p.Add(a, v(u(c))+4))
	if R == 0 {
		goto k
	}
	r = R
l:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if T != 0 {
		r = T
		goto l
	}
	n = r
c:
	if n != Q {
		c = n
		goto i
	}
h:
	Fn45599(m, l0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	ad = *I(p.Add(a, v(u(l0))+24))
	aO = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))) = b(aO)
	o = ad + 4
m:
	ag++
	if ag&16383 == 0 {
		base.SpinRelax()
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	ae = 0
	L = h & 2147483647
	if L == 1 {
		goto n
	}
	af = h + -1
o:
	if L == 2147483647 {
		goto p
	}
	N = af
q:
	aQ = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4))), base.Ui32(h), base.Ui32(N)))
	if h != aQ {
		goto m
	}
	if N != 0 {
		goto d
	}
	if aP != 0 {
		goto r
	}
	if -1 < h {
		goto d
	}
r:
	aR = Fn9368(m, o, L)
	a = m.M
d:
	m.G0 = f + 32
	return
j:
	am = *I(p.Add(a, u(q)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 4, 4)))
	m.T0[an].(func(*base.Module, i))(m, q)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+28)) = 0
	d = Fn9626(m, f+16)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	w = 0
	V = Fn64572(m, aq, 65536, w, w)
	a = m.M
	if V == w {
		goto s
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8))) = 2
s:
	ar = *I(p.Add(a, u(d)))
	x = 0
	W = Fn64572(m, ar, 2, x, x)
	a = m.M
	if W == x {
		goto t
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8))) = 11032
t:
	e = 27
u:
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[24]))), 0, 1))))
	if X == 47 {
		goto e
	}
	if X == 92 {
		goto e
	}
	e = e + -1
	goto u
k:
	s = c
v:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if s != al {
		s = t
		goto v
	}
	n = t
	goto c
a:
	return
e:
	y = 0
	if e == 22 {
		goto w
	}
	if e != 16 {
		g = y
		goto b
	}
w:
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[25]))), 0, 1))))
	if as != 112 {
		g = y
		goto b
	}
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[26]))), 0, 1))))
	if at != 108 {
		g = y
		goto b
	}
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[27]))), 0, 1))))
	if au == 95 {
		goto x
	}
	Y = 0
y:
	g = Y
b:
	if g == 0 {
		goto f
	}
	av = *I(p.Add(a, u(d)))
	z = 0
	A = Fn64572(m, av, 512, z, z)
	a = m.M
	if A == z {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = g
	aw = Fn9478(m, g)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = aw
f:
	ax = *I(p.Add(a, u(d)))
	C = 0
	Z = Fn64572(m, ax, 128, C, C)
	a = m.M
	if Z == C {
		goto z
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8))) = 330
z:
	l = 27
A:
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[24]))), 0, 1))))
	if aa == 47 {
		goto g
	}
	if aa == 92 {
		goto g
	}
	D = -1
	ab = l + D
	if ab != D {
		l = ab
		goto A
	}
	E = D
B:
	ay = *I(p.Add(a, u(d)))
	F = 0
	G = Fn64572(m, ay, 64, F, F)
	a = m.M
	if G == F {
		goto C
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = 26 - E
	*I(p.Add(a, u(G))) = E + 507412
C:
	az = *I(p.Add(a, u(d)))
	H = 0
	K = Fn64572(m, az, 256, H, H)
	a = m.M
	if K == H {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = 30
	*I(p.Add(a, u(K))) = 118949
D:
	aA = *I(p.Add(a, v(u(c))+16))
	aB = i(*S(p.Add(a, v(u(c))+27)))
	if aB < 0 {
		goto E
	}
	ac = c + 16
F:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = ac
	aC = Fn9627(m, d, 11032, f)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto G
	}
	aH = Fn9629(m, d)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = Fn45610(m, l0, c)
	a = m.M
	aK = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < aK {
		goto H
	}
	aL = *I(p.Add(a, v(u(c))+16))
	aM = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, aL, aM&2147483647)
	a = m.M
H:
	Fn9018(m, c, 32)
	a = m.M
	n = aJ
	goto c
x:
	Y = 305676
	goto y
G:
	aE = i(m.ExcTag)
	aS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	aF = Fn9629(m, d)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(aS)
		m.ExcPending = 1
	}
	goto a
g:
	E = l
	goto B
E:
	ac = aA
	goto F
n:
	af = ae
	goto o
p:
	N = ae
	goto q
}
func Fn45673(m *base.Module, l0 int32) int32 {
	a := m.M
	var P, c, t, Q, R, S, T, h, V, w, W, X, d, x, y, Y i
	var e, z, A, Z, l, q, C, aa, ab, ac, ad, n, r, D, ae, o i
	var s, E, af, ag, ah, f, F, G, ai, H, g, K, L, aj, ak, N i
	var al, O, am, an, ao, ap j
	_, _ = X, ak
	P = m.G0
	c = P - 1024
	m.G0 = c
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1508, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 108, 4)))
	S = m.T0[R].(func(*base.Module, i) i)(m, t)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		N = 0
		goto b
	}
	h = l0 + 1140
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if V&15 != 0 {
		goto c
	}
	w = 0
	W = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, h, i(4), 4))), base.Ui32(w), base.Ui32(i(10))))
	if W == w {
		goto d
	}
c:
	X = Fn9547(m, h, 0)
	a = m.M
d:
	d = 0
e:
	x = c + 512 + d
	if d == 511 {
		goto f
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+d+i(k[28]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(y)
	if y != 0 {
		d = d + 1
		goto e
	}
g:
	al = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 6880, 8)))
	e = 0
h:
	z = c + e
	if e == 511 {
		goto i
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+e+i(k[29]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(A)
	if A != 0 {
		e = e + 1
		goto h
	}
j:
	O = *J(p.Add(a, v(u(l0))+v(k[30])))
	*J(p.Add(a, v(u(l0))+v(k[31]))) = O
	am = *J(p.Add(a, v(u(l0))+v(k[32])))
	*J(p.Add(a, v(u(l0))+v(k[32]))) = O
	l = 0
k:
	q = l0 + l
	if l == 511 {
		goto l
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+i(k[33]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(q+i(k[29]))), 0, 1))) = b(C)
	if C != 0 {
		l = l + 1
		goto k
	}
m:
	ab = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6936, 1))) = b(ab)
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 14236, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 40, 4)))
	an = *J(p.Add(a, base.MemoryEA(m, v(u(ad)), 32, 8)))
	*J(p.Add(a, v(u(l0))+v(k[34]))) = an
	n = 6368
n:
	r = l0 + n
	if n == 6879 {
		goto o
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(r+i(k[35]))), 0, 1))) = b(D)
	if D != 0 {
		n = n + 1
		goto n
	}
p:
	ao = *J(p.Add(a, v(u(l0))+v(k[34])))
	*J(p.Add(a, v(u(l0))+v(k[36]))) = ao
	o = 0
q:
	s = l0 + o
	if o == 511 {
		goto r
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+i(k[29]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(s+i(k[37]))), 0, 1))) = b(E)
	if E != 0 {
		o = o + 1
		goto q
	}
s:
	ap = *J(p.Add(a, v(u(l0))+v(k[32])))
	*J(p.Add(a, v(u(l0))+v(k[38]))) = ap
	ag = Fn45643(m, l0, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	f = 0
t:
	F = l0 + 6368 + f
	if f == 511 {
		goto u
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+512+f)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))) = b(G)
	if G != 0 {
		f = f + 1
		goto t
	}
v:
	H = 0
	*B(p.Add(a, v(u(l0))+v(k[39]))) = b(H)
	*J(p.Add(a, v(u(l0))+v(k[34]))) = al
	g = H
w:
	K = l0 + 5284 + g
	if g == 511 {
		goto x
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+g)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))) = b(L)
	if L != 0 {
		g = g + 1
		goto w
	}
y:
	*J(p.Add(a, v(u(l0))+v(k[32]))) = am
	ak = Fn9550(m, h)
	a = m.M
	N = ag
b:
	m.G0 = c + 1024
	return N
a:
	return 0
f:
	Y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(Y)
	goto g
i:
	Z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(Z)
	goto j
l:
	aa = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(q+i(k[29]))), 0, 1))) = b(aa)
	goto m
o:
	ae = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(r+i(k[35]))), 0, 1))) = b(ae)
	goto p
r:
	af = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(s+i(k[37]))), 0, 1))) = b(af)
	goto s
u:
	ai = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))) = b(ai)
	goto v
x:
	aj = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))) = b(aj)
	goto y
}
func Fn46095(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var A, c, B, C, D, o, h, b, E, F, q, r, G, H, K, L i
	var d, e, N, O, P, Q, R, S, T, U, V, s, k, l, t, W i
	var w, n, X, x, Y, Z, aa, ab, ac, ad, ae, af, ag, f, y, z i
	var ah, ai, aj, ak, al, am, an, ao, ap, aq i
	var g, ar j
	A = m.G0
	c = A - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 0
	B = Fn48002(m, l3, l4, c+12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		f = 1
		goto c
	}
	D = *I(p.Add(a, v(u(c))+12))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4)))
	*I(p.Add(a, v(u(c))+8)) = o
	h = o
d:
	if h == 0 {
		goto e
	}
	b = Fn52206(m, 88, 16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto f
	}
	if b == 0 {
		goto g
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = g
	w = 11021644
	*I(p.Add(a, v(u(b))+8)) = w
	*I(p.Add(a, v(u(b))+4)) = 11077432
	*I(p.Add(a, u(b))) = 11077284
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = g
	*I(p.Add(a, v(u(b))+40)) = w
	n = 0
	*I(p.Add(a, v(u(b))+36)) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8))) = -1
	*I(p.Add(a, v(u(b))+76)) = n
	*I(p.Add(a, v(u(b))+72)) = l1
	*I(p.Add(a, v(u(b))+68)) = n
	*I(p.Add(a, v(u(b))+12)) = b + 16
	*I(p.Add(a, v(u(b))+24)) = b + 28
	*I(p.Add(a, v(u(b))+44)) = b + 48
	*I(p.Add(a, v(u(b))+56)) = b + 60
g:
	*I(p.Add(a, v(u(c))+4)) = b
	Fn46098(m, l0, c+4)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(c))+4))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 24, 4)))
	aa = m.T0[Z].(func(*base.Module, i, i) i)(m, x, h)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto h
	}
	ac = *I(p.Add(a, v(u(c))+12))
	ad = Fn47997(m, ac, c+8)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto i
	}
h:
	Fn46096(m, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	f = 1
c:
	y = *I(p.Add(a, v(u(c))+12))
	z = 0
	*I(p.Add(a, v(u(c))+12)) = z
	if y == z {
		goto j
	}
	ah = Fn47998(m, y)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn9018(m, ah, 12)
	a = m.M
j:
	if l4 == 0 {
		goto k
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 12, 4)))
	m.T0[ak].(func(*base.Module, i))(m, l4)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
k:
	m.G0 = c + 16
	return f
a:
	am = i(m.ExcTag)
	ar = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn46049(m, c+12, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if l4 == 0 {
		goto l
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 12, 4)))
	m.T0[ap].(func(*base.Module, i))(m, l4)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
l:
	{
		m.ExcTag = u(am)
		m.ExcVals[0] = v(ar)
		m.ExcPending = 1
	}
b:
	return 0
e:
	q = *I(p.Add(a, v(u(c))+12))
	r = 0
	*I(p.Add(a, v(u(c))+12)) = r
	if q == r {
		goto m
	}
	G = Fn47998(m, q)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn9018(m, G, 12)
	a = m.M
m:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	L = *I(p.Add(a, u(l0)))
	d = L
n:
	if d == K {
		goto o
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 32, 4)))
	P = m.T0[O].(func(*base.Module, i, i) i)(m, e, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto p
	}
	R = *I(p.Add(a, u(e)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 16, 4)))
	T = m.T0[S].(func(*base.Module, i) i)(m, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		d = d + 4
		goto n
	}
p:
	Fn46096(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	f = 1
	goto c
f:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	s = 0
	k = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, v(u(l0))+4))
	if l == k {
		goto q
	}
	t = 62 - base.I32_clz((l-k)>>2)<<1
r:
	Fn46097(m, k, l, t, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	f = s
	goto c
q:
	t = s
	goto r
i:
	ag = *I(p.Add(a, v(u(c))+8))
	h = ag
	goto d
	goto b
}
func Fn46778(m *base.Module, l0 int32) int32 {
	a := m.M
	var aw, c, ax, ay, az, e, aA, aB, Q, R, aC, T, aD, aE, D, aF i
	var aG, aH, U, aI, g, w, E, F, aJ, aK, d, aL, f, G, h, aM i
	var V, aN, aO, aP, aQ, aR, H, W, X, aS, aT, Y, K, Z, aU, aa i
	var ab, x, ac, ad, ae, aV, aW, aX, af, aY, aZ, a0, a1, a2, a3, ag i
	var y, k, ah, l, a4, a5, ai, a6, L, aj, a7, a8, a9, ba, ak, z i
	var n, al, o, bb, bc, am, bd, N, an, be, ao, A, q, ap, r, bf i
	var bg, aq, bh, O, ar, bi, bj, bk, as, C, s, at, t, bl, bm, au i
	var bn, P, av, bo i
	var bp, bq, br, bs j
	aw = m.G0
	c = aw - 32
	m.G0 = c
	ax = Fn46585(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	e = az
i:
	aA = Fn46585(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 4, 4)))
	if e == Q {
		goto j
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 28, 4)))
	if aC == 6 {
		goto c
	}
	T = *I(p.Add(a, v(u(R))+24))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 8, 4)))
	D = m.T0[aE].(func(*base.Module, i) i)(m, T)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if D == 0 {
		goto c
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 24, 4)))
	U = m.T0[aH].(func(*base.Module, i) i)(m, D)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8))) = 0
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = g
	w = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(g)
	*I(p.Add(a, v(u(c))+24)) = c + 12
	if E == w {
		aa = g
		ab = g
		goto e
	}
	F = E - w
	aJ = base.I32_div_s(F, i(12))
	if u(aJ) < 357913942 {
		goto k
	}
	Fn25383(m)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	e = e + 4
	goto i
f:
	m.G0 = c + 32
	return base.B2i32(e != Q)
j:
	*I(p.Add(a, base.MemoryEA(m, 0, 18385924, 4))) = 7
	goto f
d:
	bk = i(m.ExcTag)
	bs = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	as = c + 24
	C = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if s == 0 {
		goto l
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	if s == at {
		P = s
		av = C
		goto m
	}
	t = at + -12
n:
	bl = i(*S(p.Add(a, base.MemoryEA(m, v(u(t+11)), 0, 1))))
	if -1 < bl {
		goto o
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	Fn9058(m, bm)
	a = m.M
o:
	if t != s {
		t = t + -12
		goto n
	}
	au = *I(p.Add(a, u(as)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	P = bn
	av = au
m:
	*I(p.Add(a, v(u(C))+4)) = s
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 8, 4)))
	Fn9018(m, P, bo-P)
	a = m.M
l:
	{
		m.ExcTag = u(bk)
		m.ExcVals[0] = v(bs)
		m.ExcPending = 1
	}
	goto a
e:
	x = aa
	ac = g
	ad = ab
p:
	ae = ac & 1
	if ae != 0 {
		goto q
	}
	if x != ad {
		goto r
	}
q:
	aV = Fn46675(m, l0, ae)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	if aV != 0 {
		goto g
	}
	aX = *I(p.Add(a, u(e)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 24, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 32, 4)))
	a0 = m.T0[aZ].(func(*base.Module, i, i) i)(m, af, l0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	a2 = Fn46675(m, l0, a0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	if a2 != 0 {
		goto g
	}
	*I(p.Add(a, v(u(c))+24)) = c + 12
	ag = c + 24
	y = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if k == 0 {
		goto s
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	if k == ah {
		L = k
		aj = y
		goto t
	}
	l = ah + -12
u:
	a4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(l+11)), 0, 1))))
	if -1 < a4 {
		goto v
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Fn9058(m, a5)
	a = m.M
v:
	if l != k {
		l = l + -12
		goto u
	}
	ai = *I(p.Add(a, u(ag)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	L = a6
	aj = ai
t:
	*I(p.Add(a, v(u(y))+4)) = k
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4)))
	Fn9018(m, L, a7-L)
	a = m.M
s:
	goto c
k:
	d = Fn9012(m, F)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto d
	}
	*I(p.Add(a, v(u(c))+16)) = d
	*I(p.Add(a, v(u(c))+12)) = d
	*I(p.Add(a, v(u(c))+20)) = d + F
	f = 0
w:
	G = d + f
	h = w + f
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(h+11)), 0, 1))))
	if aM < 0 {
		goto x
	}
	bp = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = bp
	V = 8
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(h+V)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(G+V)), 0, 4))) = aN
y:
	K = f + 12
	if w+K != E {
		f = K
		goto w
	}
	Z = d + K
	*I(p.Add(a, v(u(c))+16)) = Z
	aU = *I(p.Add(a, v(u(c))+12))
	aa = aU
	ab = Z
	goto e
x:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(h+4)), 0, 4)))
	Fn16351(m, G, aO, aP)
	a = m.M
	aQ = m.ExcPending
	if aQ == 0 {
		goto y
	}
	aR = i(m.ExcTag)
	bq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if f == 0 {
		goto z
	}
	H = f
A:
	W = d + H
	X = -1
	aS = i(*S(p.Add(a, base.MemoryEA(m, v(u(W+X)), 0, 1))))
	if X < aS {
		goto B
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(W+-12)), 0, 4)))
	Fn9058(m, aT)
	a = m.M
B:
	Y = H + -12
	if Y != 0 {
		H = Y
		goto A
	}
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = d
	{
		m.ExcTag = u(aR)
		m.ExcVals[0] = v(bq)
		m.ExcPending = 1
	}
	goto d
h:
	bj = *I(p.Add(a, v(u(c))+16))
	x = x + 12
	ac = a8
	ad = bj
	goto p
g:
	*I(p.Add(a, v(u(c))+24)) = c + 12
	ao = c + 24
	A = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if q == 0 {
		goto C
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if q == ap {
		O = q
		ar = A
		goto D
	}
	r = ap + -12
E:
	bf = i(*S(p.Add(a, base.MemoryEA(m, v(u(r+11)), 0, 1))))
	if -1 < bf {
		goto F
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	Fn9058(m, bg)
	a = m.M
F:
	if r != q {
		r = r + -12
		goto E
	}
	aq = *I(p.Add(a, u(ao)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	O = bh
	ar = aq
D:
	*I(p.Add(a, v(u(A))+4)) = q
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 8, 4)))
	Fn9018(m, O, bi-O)
	a = m.M
C:
	goto f
b:
	ba = i(m.ExcTag)
	br = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c + 12
	ak = c + 24
	z = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if n == 0 {
		goto G
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if n == al {
		N = n
		an = z
		goto H
	}
	o = al + -12
I:
	bb = i(*S(p.Add(a, base.MemoryEA(m, v(u(o+11)), 0, 1))))
	if -1 < bb {
		goto J
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Fn9058(m, bc)
	a = m.M
J:
	if o != n {
		o = o + -12
		goto I
	}
	am = *I(p.Add(a, u(ak)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	N = bd
	an = am
H:
	*I(p.Add(a, v(u(z))+4)) = n
	be = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 8, 4)))
	Fn9018(m, N, be-N)
	a = m.M
G:
	{
		m.ExcTag = u(ba)
		m.ExcVals[0] = v(br)
		m.ExcPending = 1
	}
	goto a
r:
	a8 = Fn46667(m, l0, x)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	goto h
	goto h
}
func Fn51990(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var S, c, T, U, V, W, X, e, d, r, Y, Z, aa, s, t, ab i
	var ac, ad, w, x, ae, af, y, ag, z, A, f, C, D, ah, ai, aj i
	var ak, al, E, l, F, am, an, ao, G, K, ap, L, n, N, aq, O i
	var P, ar, Q, o, R, q i
	var g, as j
	_, _ = ak, an
	S = m.G0
	c = S - 656
	m.G0 = c
	T = Fn51991(m, l0, l2, l3)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto c
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if V&1 == 0 {
		goto c
	}
	q = 1
d:
	m.G0 = c + 656
	return q
c:
	W = Fn51991(m, l0, l2, l3)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto f
	}
	q = 0
	goto d
a:
	return 0
f:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 1))) = b(d)
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+616)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+624)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = g
	*J(p.Add(a, v(u(c))+16)) = 8796093024256
	r = 18399584
	*I(p.Add(a, v(u(c))+12)) = r
	*I(p.Add(a, v(u(c))+8)) = r
	*I(p.Add(a, v(u(c))+4)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = d
	*I(p.Add(a, v(u(c))+36)) = 4192
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 608, 8))) = g
	*I(p.Add(a, v(u(c))+600)) = d
	*I(p.Add(a, v(u(c))+72)) = d
	Y = 1
	*B(p.Add(a, v(u(c))+70)) = b(Y)
	*H(p.Add(a, v(u(c))+68)) = h(d)
	*I(p.Add(a, v(u(c))+60)) = c + 56
	*I(p.Add(a, v(u(c))+56)) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(c+640)), 0, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 652, 4))) = d
	*J(p.Add(a, v(u(c))+644)) = 1
	*I(p.Add(a, v(u(c))+52)) = d
	*I(p.Add(a, v(u(c))+44)) = d
	*I(p.Add(a, v(u(c))+48)) = c + 52
	*J(p.Add(a, v(u(c))+632)) = g
	*I(p.Add(a, v(u(c))+588)) = d
	*B(p.Add(a, v(u(c))+76)) = b(d)
	*I(p.Add(a, u(c))) = e
	*I(p.Add(a, v(u(l1))+v(k[11]))) = c
	Z = Fn51992(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	s = *I(p.Add(a, v(u(l1))+v(k[11])))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	*I(p.Add(a, u(s))) = 0
	*I(p.Add(a, v(u(l1))+v(k[11]))) = t
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 72, 4)))
	if ab == 3 {
		goto e
	}
	ac = *I(p.Add(a, v(u(c))+72))
	if ac != 3 {
		goto e
	}
	ad = *I(p.Add(a, v(u(c))+600))
	w = c + 76
	x = c + 592
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 4)))
	if ae == 4 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 600, 4))) = ad
	af = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	*I(p.Add(a, v(u(e))+592)) = af
	y = 596
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+y)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e+y)), 0, 1))) = b(ag)
	z = 0
	*B(p.Add(a, v(u(e))+597)) = b(z)
	A = e + 76
	f = z
h:
	C = A + f
	if f == 511 {
		goto i
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+f)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(D)
	if D != 0 {
		f = f + 1
		goto h
	}
j:
	ai = Fn9478(m, A)
	a = m.M
	*I(p.Add(a, v(u(e))+72)) = 3
	*I(p.Add(a, v(u(e))+588)) = ai
g:
	aj = *I(p.Add(a, v(u(c))+600))
	ak = Fn25216(m, e, l1, aj, x, 2, w)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
e:
	E = *I(p.Add(a, v(u(c))+52))
	if E == 0 {
		goto k
	}
	l = E
l:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 236, 4)))
	am = *I(p.Add(a, v(u(l))+232))
	if am == 2 {
		goto m
	}
	an = Fn25215(m, e, l1, l)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
m:
	if F != 0 {
		l = F
		goto l
	}
k:
	G = *I(p.Add(a, v(u(c))+4))
	if G == 0 {
		goto n
	}
	K = 0
	*I(p.Add(a, v(u(c))+4)) = K
	ap = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(c))+16)) = ap
	*I(p.Add(a, v(u(c))+28)) = K
	L = 18399584
	*I(p.Add(a, v(u(c))+12)) = L
	*I(p.Add(a, v(u(c))+8)) = L
	n = G
o:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	Fn9058(m, n)
	a = m.M
	if N != 0 {
		n = N
		goto o
	}
n:
	q = Z
	goto d
b:
	aq = i(m.ExcTag)
	as = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if O == 0 {
		goto p
	}
	P = 0
	*I(p.Add(a, v(u(c))+4)) = P
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	*I(p.Add(a, v(u(c))+16)) = ar
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = P
	Q = 18399584
	*I(p.Add(a, v(u(c))+12)) = Q
	*I(p.Add(a, v(u(c))+8)) = Q
	o = O
q:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Fn9058(m, o)
	a = m.M
	if R != 0 {
		o = R
		goto q
	}
p:
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(as)
		m.ExcPending = 1
	}
	goto a
i:
	ah = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(ah)
	goto j
}
func Fn52474(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ah, b, f, ai, aj, ak, w, al, am, x, n, y, an, z, g, A i
	var ao, C, D, E, o, h, c, q, r, F, ap, G, H, J, s, K i
	var L, N, O, P, Q, R, aq, T, U, ar, V, W, X, t, Y, Z i
	var aa, ab, ac, ad, as, at, au, av, l, e, d, aw, ax, ay, ae, az i
	var aA, af, aB, aC, ag, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN i
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 i
	var a4, a5, a6, a7 i
	var a8, a9, ba, bb j
	_, _, _, _ = ax, aL, aT, a2
	ah = m.G0
	b = ah - 48
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = Fn9646(m, b+36, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto g
	}
	aj = *I(p.Add(a, base.MemoryEA(m, 0, 18402744, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 28, 4)))
	w = m.T0[ak].(func(*base.Module, i, i, i) i)(m, 18402808, 514941, 110)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto d
	}
	am = 0
	x = *I(p.Add(a, base.MemoryEA(m, 0, 18402848, 4)))
	if x == am {
		goto h
	}
	n = x
	y = 18402848
l:
	an = Fn15126(m, n+16, f)
	a = m.M
	z = base.I32_extend8_s(an)
	if z < 0 {
		goto m
	}
	g = n
n:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(u(z)>>29)&4)), 0, 4)))
	if A != 0 {
		n = A
		y = g
		goto l
	}
	if g == 18402848 {
		goto h
	}
	ao = Fn15126(m, f, g+16)
	a = m.M
	if -1 < base.I32_extend8_s(ao) {
		C = g
		goto o
	}
h:
	C = 18402848
o:
	if C != 18402848 {
		goto e
	}
	D = 1089459
	E = i(*S(p.Add(a, base.MemoryEA(m, 1089459, 0, 1))))
	o = E & 255
	if o != 0 {
		goto p
	}
	e = l0
a:
	if e == 0 {
		goto e
	}
	d = Fn9646(m, b+24, e+3)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto i
	}
	ax = Fn7953(m, d, 253726, 3)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto j
	}
	ae = 52
	az = m.G4
	*I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4))) = ae
	aA = m.G1
	af = aA + 500
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4))) = 1
	*I(p.Add(a, u(af))) = 0
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 448911
	*I(p.Add(a, v(u(b))+4)) = ae
	if aC < 0 {
		goto q
	}
	ag = d
r:
	*I(p.Add(a, u(b))) = ag
	Fn52425(m, 1126, 0, b)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto j
	}
	aX = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < aX {
		goto e
	}
	aY = *I(p.Add(a, u(d)))
	aZ = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, aY, aZ&2147483647)
	a = m.M
e:
	if w != 0 {
		goto s
	}
	a0 = *I(p.Add(a, k[40]))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 44, 4)))
	a2 = m.T0[a1].(func(*base.Module, i, i, i) i)(m, 18402808, 512737, 71)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto t
	}
s:
	a5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < a5 {
		goto c
	}
	a6 = *I(p.Add(a, u(f)))
	a7 = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, a6, a7&2147483647)
	a = m.M
c:
	m.G0 = b + 48
	return 1
f:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aS = i(m.ExcTag)
	bb = j(m.ExcVals[0])
	m.ExcPending = 0
	if aS == 0 {
		goto u
	}
	m.ExcPending = 1
	goto f
d:
	aO = i(m.ExcTag)
	ba = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aP = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < aP {
		goto v
	}
	aQ = *I(p.Add(a, u(f)))
	aR = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, aQ, aR&2147483647)
	a = m.M
v:
	{
		m.ExcTag = u(aO)
		m.ExcVals[0] = v(ba)
		m.ExcPending = 1
	}
	goto g
m:
	g = y
	goto n
p:
	h = 0
	c = Fn9469(m, l0, E)
	a = m.M
	if c == h {
		l = h
		goto b
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, 1089459, 1, 1))))
	if q != 0 {
		goto w
	}
	e = c
	goto a
b:
	e = l
	goto a
w:
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	if r == 0 {
		l = h
		goto b
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, 1089459, 2, 1))))
	if F != 0 {
		goto x
	}
	ap = i(*B(p.Add(a, u(c))))
	G = 8
	H = ap<<(uint(G)%32) | r
	J = o<<(uint(G)%32) | q
	if H != J {
		goto y
	}
	e = c
	goto a
x:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	if R == 0 {
		l = h
		goto b
	}
	aq = i(*B(p.Add(a, base.MemoryEA(m, 1089459, 3, 1))))
	if aq != 0 {
		goto z
	}
	T = 8
	U = 16
	ar = i(*B(p.Add(a, u(c))))
	V = 24
	W = R<<(uint(T)%32) | r<<(uint(U)%32) | ar<<(uint(V)%32)
	X = q<<(uint(U)%32) | o<<(uint(V)%32) | F<<(uint(T)%32)
	if W != X {
		goto A
	}
	e = c
	goto a
y:
	s = c
	K = H
B:
	L = s + 1
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+2)), 0, 1))))
	O = N & 255
	if O == 0 {
		goto C
	}
	P = K<<8&65280 | O
	if P != J {
		s = L
		K = P
		goto B
	}
C:
	if N&255 != 0 {
		goto D
	}
	Q = 0
E:
	e = Q
	goto a
D:
	Q = L
	goto E
z:
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
	if as == 0 {
		l = h
		goto b
	}
	at = i(*B(p.Add(a, base.MemoryEA(m, 1089459, 4, 1))))
	if at != 0 {
		goto F
	}
	au = Fn9490(m, c, D)
	a = m.M
	e = au
	goto a
A:
	t = c
	Y = W
G:
	Z = t + 1
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+3)), 0, 1))))
	ab = aa & 255
	if ab == 0 {
		goto H
	}
	ac = (Y | ab) << 8
	if ac != X {
		t = Z
		Y = ac
		goto G
	}
H:
	if aa&255 != 0 {
		goto I
	}
	ad = 0
J:
	e = ad
	goto a
I:
	ad = Z
	goto J
F:
	av = Fn9491(m, c, D)
	a = m.M
	l = av
	goto b
i:
	aI = i(m.ExcTag)
	a9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if w != 0 {
		goto K
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, 0, 18402744, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 44, 4)))
	aL = m.T0[aK].(func(*base.Module, i, i, i) i)(m, 18402808, 512737, 71)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto L
	}
K:
	{
		m.ExcTag = u(aI)
		m.ExcVals[0] = v(a9)
		m.ExcPending = 1
	}
	goto d
j:
	aE = i(m.ExcTag)
	a8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < aF {
		goto M
	}
	aG = *I(p.Add(a, u(d)))
	aH = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, aG, aH&2147483647)
	a = m.M
M:
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(a8)
		m.ExcPending = 1
	}
	goto i
q:
	ag = aB
	goto r
L:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.G0 = b
	aT = Fn9042(m, i(bb))
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto f
	}
	Fn9043(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto f
	}
	goto c
k:
	return 0
t:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn53922(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var af, d, ag, ah, ai, aj, ak, E, al, am, l, an, ao, F, c, r i
	var G, ap, H, K, s, b, L, N, aq, O, t, w, ar, x, P, Q i
	var as, at, au, y, av, R, aw, ax, ay, az, aA, aB, S, T, V, n i
	var o, z, aC, W, aD, f, X, e, aE, Y, Z, aF, aG, aH, g, h i
	var aa, ab, ac, A, ad, aI, aJ, aK, C, ae, aL, aM i
	var q, aN, D, aO j
	_, _, _, _ = aj, ap, aq, ay
	af = m.G0
	d = af - 16
	m.G0 = d
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 356, 4)))
	if ag == 0 {
		goto h
	}
	Fn58161(m, l1+356)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
h:
	Fn53817(m, l0, l1, l2^1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = Fn58607(m, l1+472)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if l2 != 0 {
		goto b
	}
	E = *I(p.Add(a, v(u(l1))+20))
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 48, 1))))
	if al&30 == 0 {
		goto b
	}
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 404, 1))))
	if am != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 2806
	*I(p.Add(a, v(u(d))+8)) = 505635
	q = *J(p.Add(a, u(l1)))
	l = *I(p.Add(a, v(u(l1))+24))
	aN = *J(p.Add(a, v(u(d))+8))
	*J(p.Add(a, u(d))) = aN
	Fn52839(m, 18459636, d)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = 0
	F = *I(p.Add(a, base.MemoryEA(m, 0, 18425188, 4)))
	if F == ao {
		goto c
	}
	c = F
	r = 18425188
i:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if u(l) <= u(G) {
		goto j
	}
	s = c + 4
	b = r
e:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if L != 0 {
		c = L
		r = b
		goto i
	}
	if b == 18425188 {
		goto c
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if u(l) < u(N) {
		goto c
	}
	if l != N {
		goto k
	}
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	if v(q) < v(aO) {
		goto c
	}
k:
	aq = 18425184
	O = *I(p.Add(a, v(u(b))+4))
	if O != 0 {
		goto l
	}
	t = b
m:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if t != ar {
		t = w
		goto m
	}
	Q = w
n:
	as = *I(p.Add(a, base.MemoryEA(m, 18425184, 0, 4)))
	if as != b {
		goto o
	}
	*I(p.Add(a, k[41])) = Q
o:
	at = *I(p.Add(a, base.MemoryEA(m, 18425184, 8, 4)))
	*I(p.Add(a, k[42])) = at + -1
	au = *I(p.Add(a, k[43]))
	Fn15374(m, au, b)
	a = m.M
	Fn9058(m, b)
	a = m.M
c:
	y = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, y, i(18459636), 4))), u(y))
	av = base.AtomicLoad32_8u(m, y, i(18459664))
	if av != 1 {
		goto b
	}
	R = 0
	base.AtomicStore32_8(m, R, i(18459664), R)
	aw = *I(p.Add(a, base.MemoryEA(m, 0, 18459640, 4)))
	Fn57688(m, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = 0
	az = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[44])) = az + 1
b:
	Fn52968(m, l0+100, l1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = i(*B(p.Add(a, v(u(l1))+33)))
	if aB&32 == 0 {
		goto f
	}
	S = *I(p.Add(a, v(u(l1))+44))
	if S&67108864 != 0 {
		goto p
	}
	T = 1047552
q:
	V = *I(p.Add(a, v(u(l1))+40))
	if T&V == 0 {
		goto f
	}
	n = S
	o = V
	z = 0
r:
	aC = *I(p.Add(a, v(u(l1))+60))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(aC+z*12)), 0, 4)))
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 5, 1))))
	if aD&32 == 0 {
		g = n
		h = o
		goto d
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 36, 4)))
	if f == 0 {
		g = n
		h = o
		goto d
	}
	X = f
s:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	if e == f {
		g = n
		h = o
		goto d
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if aE != l1 {
		X = e
		goto s
	}
	Y = *I(p.Add(a, u(e)))
	Z = *I(p.Add(a, v(u(e))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4))) = Z
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4))) = Y
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	*I(p.Add(a, v(u(f))+8)) = aF + -1
	Fn9058(m, e)
	a = m.M
	aG = *I(p.Add(a, v(u(l1))+40))
	aH = *I(p.Add(a, v(u(l1))+44))
	g = aH
	h = aG
d:
	aa = z + 1
	if g&67108864 != 0 {
		goto t
	}
	ab = 10
u:
	if u(aa) < u(i(u(h)>>(uint(ab)%32))&1023) {
		n = g
		o = h
		z = aa
		goto r
	}
f:
	ac = *I(p.Add(a, v(u(l1))+8))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 32, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 48, 4)))
	if ad == 0 {
		C = A
		goto g
	}
	aI = 0
	aJ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ad, i(0), 4)))))
	if aJ == aI {
		C = A
		goto g
	}
	aK = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	C = aK + A
g:
	ae = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 48, 4)))
	*I(p.Add(a, v(u(ae))+48)) = aL - C
	Fn54284(m, l1)
	a = m.M
	aM = m.ExcPending
	if aM == 0 {
		m.G0 = d + 16
		return
	}
a:
	return
j:
	if G != l {
		s = c
		b = c
		goto e
	}
	D = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	ap = base.B2i32(v(D) < v(q))
	if v(D) < v(q) {
		goto v
	}
	H = c
w:
	if v(D) < v(q) {
		goto x
	}
	K = 0
y:
	s = c + K
	b = H
	goto e
v:
	H = r
	goto w
x:
	K = 4
	goto y
l:
	x = O
z:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if P != 0 {
		x = P
		goto z
	}
	Q = x
	goto n
p:
	T = 1072693248
	goto q
t:
	ab = 20
	goto u
}
func Fn54116(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, g, b, h, k, l, n, o, q, r, s, t, w, x, y, z i
	var A, d, B, C, D, E, F, G, H, K, L, N, O, P, Q, R i
	var T, U, V, W, e, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah i
	var ai, aj, ak, al i
	var f, am, an, ao, ap, aq j
	c = 0
	g = m.G0
	b = g - 80
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 4))) = c
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 4))) = c
	*J(p.Add(a, v(u(b))+48)) = f
	Fn54234(m, l0, 1, b+64, b+48)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 75, 1))))
	if k < 0 {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4))) = l
	am = *J(p.Add(a, v(u(b))+64))
	*J(p.Add(a, v(u(b))+32)) = am
d:
	r = i(*S(p.Add(a, v(u(b))+59)))
	if r < 0 {
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = s
	an = *J(p.Add(a, v(u(b))+48))
	*J(p.Add(a, v(u(b))+16)) = an
f:
	*I(p.Add(a, v(u(b))+12)) = 11153984
	*I(p.Add(a, v(u(b))+8)) = 23169
	*I(p.Add(a, u(b))) = 23170
	Fn54236(m, b+32, b+16, b, 0, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto g
	}
	W = *I(p.Add(a, v(u(b))+12))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	if e == 0 {
		goto h
	}
	X = *I(p.Add(a, u(b)))
	m.T0[e].(func(*base.Module, i))(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto i
	}
h:
	aa = i(*S(p.Add(a, v(u(b))+27)))
	if -1 < aa {
		goto j
	}
	ab = *I(p.Add(a, v(u(b))+16))
	ac = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, ab, ac&2147483647)
	a = m.M
j:
	ad = i(*S(p.Add(a, v(u(b))+43)))
	if -1 < ad {
		goto k
	}
	ae = *I(p.Add(a, v(u(b))+32))
	af = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, ae, af&2147483647)
	a = m.M
k:
	ag = i(*S(p.Add(a, v(u(b))+59)))
	if -1 < ag {
		goto l
	}
	ah = *I(p.Add(a, v(u(b))+48))
	ai = *I(p.Add(a, v(u(b))+56))
	Fn9018(m, ah, ai&2147483647)
	a = m.M
l:
	aj = i(*S(p.Add(a, v(u(b))+75)))
	if -1 < aj {
		goto m
	}
	ak = *I(p.Add(a, v(u(b))+64))
	al = *I(p.Add(a, v(u(b))+72))
	Fn9018(m, ak, al&2147483647)
	a = m.M
m:
	m.G0 = b + 80
	return
a:
	O = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 59, 1))))
	if -1 < P {
		goto n
	}
	Q = *I(p.Add(a, v(u(b))+48))
	R = *I(p.Add(a, v(u(b))+56))
	Fn9018(m, Q, R&2147483647)
	a = m.M
n:
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 75, 1))))
	if -1 < T {
		goto o
	}
	U = *I(p.Add(a, v(u(b))+64))
	V = *I(p.Add(a, v(u(b))+72))
	Fn9018(m, U, V&2147483647)
	a = m.M
o:
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
p:
	return
c:
	n = *I(p.Add(a, v(u(b))+64))
	o = *I(p.Add(a, v(u(b))+68))
	Fn7948(m, b+32, n, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto d
b:
	H = i(m.ExcTag)
	ap = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	if -1 < K {
		goto q
	}
	L = *I(p.Add(a, v(u(b))+32))
	N = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, L, N&2147483647)
	a = m.M
q:
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(ap)
		m.ExcPending = 1
	}
	goto a
e:
	t = *I(p.Add(a, v(u(b))+48))
	w = *I(p.Add(a, v(u(b))+52))
	Fn7948(m, b+16, t, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto f
g:
	z = i(m.ExcTag)
	ao = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if d == 0 {
		goto r
	}
	B = *I(p.Add(a, u(b)))
	m.T0[d].(func(*base.Module, i))(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto s
	}
r:
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < E {
		goto t
	}
	F = *I(p.Add(a, v(u(b))+16))
	G = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, F, G&2147483647)
	a = m.M
t:
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(ao)
		m.ExcPending = 1
	}
	goto b
s:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn54236(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var A, c, C, D, f, g, l, E, n, o, F, G, K, L, N, O i
	var P, q, Q, R, T, U, V, W, X, Y, Z, aa, d, ab, r, ac i
	var s, ad, ae, af, t, w, x, ag, ah, ai, aj, ak, al, am, an, ao i
	var e, ap, y, aq, z, ar, as, at, au, av, aw, ax, ay, az, aA, aB i
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL i
	var aM j
	_, _, _, _, _, _, _, _, _, _ = G, N, R, U, ab, ad, ag, ai, ap, ar
	A = m.G0
	c = A - 48
	m.G0 = c
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(l4)), 11, 1))))
	if -1 < C {
		goto d
	}
	D = *I(p.Add(a, u(l4)))
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))) = b(f)
	*I(p.Add(a, v(u(l4))+4)) = f
e:
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = 0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if n < l {
		goto f
	}
	o = n
g:
	if o == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+16)) = 0
	F = 3
	*B(p.Add(a, v(u(c))+27)) = b(F)
	*J(p.Add(a, v(u(c))+8)) = 288230376151711744
	if l3 != 0 {
		goto h
	}
	G = 0
	K = i(*B(p.Add(a, base.MemoryEA(m, 0, 11153803, 1))))
	*B(p.Add(a, v(u(c))+18)) = b(K)
	L = i(*H(p.Add(a, k[46])))
	*H(p.Add(a, v(u(c))+16)) = h(L)
	q = 594572067
i:
	*I(p.Add(a, v(u(c))+4)) = q
	Q = 0
	*B(p.Add(a, v(u(c))+19)) = b(Q)
	R = Fn7953(m, l4, c+16, 3)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn9696(m, c+32, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 1))))
	if X != 0 {
		goto j
	}
	Y = *I(p.Add(a, v(u(l2))+8))
	m.T0[Y].(func(*base.Module, i, i))(m, l2, c+32)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
j:
	aa = *I(p.Add(a, v(u(c))+32))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	ab = base.B2i32(d < 0)
	if d < 0 {
		goto k
	}
	r = c + 32
l:
	ac = *I(p.Add(a, v(u(c))+36))
	if d < 0 {
		goto m
	}
	s = d
n:
	ad = Fn7953(m, l4, r, s)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if t < 0 {
		goto o
	}
	w = t
p:
	if w == 0 {
		goto c
	}
	x = 4
	ag = Fn7953(m, l4, c+x, x)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn9696(m, c+32, l1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *I(p.Add(a, v(u(l2))+12))
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 8, 1))))
	if al != 0 {
		goto q
	}
	am = *I(p.Add(a, v(u(l2))+8))
	m.T0[am].(func(*base.Module, i, i))(m, l2, c+32)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
q:
	ao = *I(p.Add(a, v(u(c))+32))
	e = i(*S(p.Add(a, v(u(c))+43)))
	ap = base.B2i32(e < 0)
	if e < 0 {
		goto r
	}
	y = c + 32
s:
	aq = *I(p.Add(a, v(u(c))+36))
	if e < 0 {
		goto t
	}
	z = e
u:
	ar = Fn7953(m, l4, y, z)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	aD = i(*S(p.Add(a, v(u(c))+15)))
	if -1 < aD {
		goto c
	}
	aE = *I(p.Add(a, v(u(c))+4))
	aF = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, aE, aF&2147483647)
	a = m.M
c:
	aG = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < aG {
		goto v
	}
	aH = *I(p.Add(a, v(u(c))+16))
	aI = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, aH, aI&2147483647)
	a = m.M
v:
	aJ = i(*S(p.Add(a, v(u(c))+43)))
	if -1 < aJ {
		goto b
	}
	aK = *I(p.Add(a, v(u(c))+32))
	aL = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, aK, aL&2147483647)
	a = m.M
b:
	m.G0 = c + 48
	return
d:
	g = 0
	*B(p.Add(a, v(u(l4))+11)) = b(g)
	*B(p.Add(a, u(l4))) = b(g)
	goto e
f:
	o = E
	goto g
h:
	N = 0
	O = i(*B(p.Add(a, base.MemoryEA(m, 0, 11153812, 1))))
	*B(p.Add(a, v(u(c))+18)) = b(O)
	P = i(*H(p.Add(a, k[45])))
	*H(p.Add(a, v(u(c))+16)) = h(P)
	q = 592466723
	goto i
a:
	at = i(m.ExcTag)
	aM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	au = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))))
	if -1 < au {
		goto w
	}
	av = *I(p.Add(a, v(u(c))+4))
	aw = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, av, aw&2147483647)
	a = m.M
w:
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < ax {
		goto x
	}
	ay = *I(p.Add(a, v(u(c))+16))
	az = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, ay, az&2147483647)
	a = m.M
x:
	aA = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < aA {
		goto y
	}
	aB = *I(p.Add(a, v(u(c))+32))
	aC = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, aB, aC&2147483647)
	a = m.M
y:
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(aM)
		m.ExcPending = 1
	}
	return
k:
	r = aa
	goto l
m:
	s = ac
	goto n
o:
	w = af
	goto p
r:
	y = ao
	goto s
t:
	z = aq
	goto u
}
func Fn54237(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, g, b, h, k, l, n, o, q, r, s, t, w, x, y, z i
	var A, d, B, C, D, E, F, G, H, K, L, N, O, P, Q, R i
	var T, U, V, W, e, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah i
	var ai, aj, ak, al i
	var f, am, an, ao, ap, aq j
	c = 0
	g = m.G0
	b = g - 80
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 4))) = c
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 4))) = c
	*J(p.Add(a, v(u(b))+48)) = f
	Fn54234(m, l0, 0, b+64, b+48)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 75, 1))))
	if k < 0 {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4))) = l
	am = *J(p.Add(a, v(u(b))+64))
	*J(p.Add(a, v(u(b))+32)) = am
d:
	r = i(*S(p.Add(a, v(u(b))+59)))
	if r < 0 {
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = s
	an = *J(p.Add(a, v(u(b))+48))
	*J(p.Add(a, v(u(b))+16)) = an
f:
	*I(p.Add(a, v(u(b))+12)) = 11153984
	*I(p.Add(a, v(u(b))+8)) = 23169
	*I(p.Add(a, u(b))) = 23170
	Fn54236(m, b+32, b+16, b, 1, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto g
	}
	W = *I(p.Add(a, v(u(b))+12))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	if e == 0 {
		goto h
	}
	X = *I(p.Add(a, u(b)))
	m.T0[e].(func(*base.Module, i))(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto i
	}
h:
	aa = i(*S(p.Add(a, v(u(b))+27)))
	if -1 < aa {
		goto j
	}
	ab = *I(p.Add(a, v(u(b))+16))
	ac = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, ab, ac&2147483647)
	a = m.M
j:
	ad = i(*S(p.Add(a, v(u(b))+43)))
	if -1 < ad {
		goto k
	}
	ae = *I(p.Add(a, v(u(b))+32))
	af = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, ae, af&2147483647)
	a = m.M
k:
	ag = i(*S(p.Add(a, v(u(b))+59)))
	if -1 < ag {
		goto l
	}
	ah = *I(p.Add(a, v(u(b))+48))
	ai = *I(p.Add(a, v(u(b))+56))
	Fn9018(m, ah, ai&2147483647)
	a = m.M
l:
	aj = i(*S(p.Add(a, v(u(b))+75)))
	if -1 < aj {
		goto m
	}
	ak = *I(p.Add(a, v(u(b))+64))
	al = *I(p.Add(a, v(u(b))+72))
	Fn9018(m, ak, al&2147483647)
	a = m.M
m:
	m.G0 = b + 80
	return
a:
	O = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 59, 1))))
	if -1 < P {
		goto n
	}
	Q = *I(p.Add(a, v(u(b))+48))
	R = *I(p.Add(a, v(u(b))+56))
	Fn9018(m, Q, R&2147483647)
	a = m.M
n:
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 75, 1))))
	if -1 < T {
		goto o
	}
	U = *I(p.Add(a, v(u(b))+64))
	V = *I(p.Add(a, v(u(b))+72))
	Fn9018(m, U, V&2147483647)
	a = m.M
o:
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
p:
	return
c:
	n = *I(p.Add(a, v(u(b))+64))
	o = *I(p.Add(a, v(u(b))+68))
	Fn7948(m, b+32, n, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto d
b:
	H = i(m.ExcTag)
	ap = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	if -1 < K {
		goto q
	}
	L = *I(p.Add(a, v(u(b))+32))
	N = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, L, N&2147483647)
	a = m.M
q:
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(ap)
		m.ExcPending = 1
	}
	goto a
e:
	t = *I(p.Add(a, v(u(b))+48))
	w = *I(p.Add(a, v(u(b))+52))
	Fn7948(m, b+16, t, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto f
g:
	z = i(m.ExcTag)
	ao = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if d == 0 {
		goto r
	}
	B = *I(p.Add(a, u(b)))
	m.T0[d].(func(*base.Module, i))(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto s
	}
r:
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < E {
		goto t
	}
	F = *I(p.Add(a, v(u(b))+16))
	G = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, F, G&2147483647)
	a = m.M
t:
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(ao)
		m.ExcPending = 1
	}
	goto b
s:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn54437(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var z, ak, b, A, al, B, f, C, D, E, F, am, g, l, an, d i
	var G, w, ao, c, K, L, ap, aq, N, ar, O, n, P, Q, R, T i
	var U, V, W, as, h, o, at, e, X, x, y, q, Y, Z, aa, r i
	var ab, ac, ad, au, av, aw, ax, s, ae, af, ag, t, ah, ai, aj, ay i
	var az, aA, aB i
	var aC j
	_, _ = av, az
	z = 0
	ak = m.G0
	b = ak - 64
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = l4
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 184, 4)))
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 42, 1))))
	if al < z {
		goto e
	}
	B = 101
f:
	f = A + B
	C = i(*H(p.Add(a, base.MemoryEA(m, v(u(f+-2)), 0, 2))))
	D = 8
	E = C<<(uint(D)%32) | i(u(C)>>(uint(D)%32))
	F = E & 65535
	am = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	l = f & (am - g)
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 42, 1))))
	if an <= -1 {
		goto g
	}
	d = F
b:
	if u(g) <= u(d) {
		goto h
	}
	G = 0
	if d != 0 {
		goto i
	}
	w = G
j:
	if (g+-1)&w&-5 == 112 {
		y = G
		goto c
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	c = w
k:
	*I(p.Add(a, v(u(b))+56)) = 1608
	*I(p.Add(a, v(u(b))+52)) = 515972
	aC = *J(p.Add(a, v(u(b))+52))
	*J(p.Add(a, v(u(b))+24)) = aC
	K = 0
	L = Fn59087(m, c, l0, K, -1, b+24, b+60)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	N = aq + -1
	if N == 0 {
		O = K
		goto l
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(L+N<<2)), 8, 4)))
	O = ar & 268435455
l:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c+O)), 0, 4)))
	P = 24
	Q = 65280
	R = 8
	if n<<(uint(P)%32)|n&Q<<(uint(R)%32)|(i(u(n)>>(uint(R)%32))&Q|i(u(n)>>(uint(P)%32))) != ao {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = l2
	*I(p.Add(a, v(u(l1))+8)) = c
	*I(p.Add(a, u(l1))) = l0
	y = 1
c:
	m.G0 = b + 64
	return y
e:
	B = 99
	goto f
g:
	if E&65535 == 0 {
		d = z
		goto b
	}
	d = (g + -1) & (f + F)
	goto b
n:
	s = *I(p.Add(a, v(u(o))+34))
	ae = 24
	af = 65280
	ag = 8
	t = *I(p.Add(a, v(u(o))+4))
	ah = 24
	ai = 65280
	aj = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = t<<(uint(ah)%32) | t&ai<<(uint(aj)%32) | (i(u(t)>>(uint(aj)%32))&ai | i(u(t)>>(uint(ah)%32)))
	*I(p.Add(a, v(u(b))+12)) = s<<(uint(ae)%32) | s&af<<(uint(ag)%32) | (i(u(s)>>(uint(ag)%32))&af | i(u(s)>>(uint(ae)%32)))
	*I(p.Add(a, v(u(b))+8)) = c
	*I(p.Add(a, v(u(b))+4)) = (h + -1) & c
	*I(p.Add(a, u(b))) = e
	ay = *I(p.Add(a, k[47]))
	az = Fn9386(m, ay, 1557723, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	q = *I(p.Add(a, v(u(l))+34))
	Y = 24
	Z = 65280
	aa = 8
	r = *I(p.Add(a, v(u(l))+4))
	ab = 24
	ac = 65280
	ad = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = r<<(uint(ab)%32) | r&ac<<(uint(ad)%32) | (i(u(r)>>(uint(ad)%32))&ac | i(u(r)>>(uint(ab)%32)))
	*I(p.Add(a, v(u(b))+44)) = q<<(uint(Y)%32) | q&Z<<(uint(aa)%32) | (i(u(q)>>(uint(aa)%32))&Z | i(u(q)>>(uint(Y)%32)))
	*I(p.Add(a, v(u(b))+32)) = d
	*I(p.Add(a, v(u(b))+40)) = f
	*I(p.Add(a, v(u(b))+36)) = (g + -1) & f
	au = *I(p.Add(a, k[47]))
	av = Fn9386(m, au, 1557723, b+32)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	w = l + d
	goto j
o:
	y = X
	goto c
a:
	return 0
m:
	T = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+-2)), 0, 2))))
	U = 8
	V = T<<(uint(U)%32) | i(u(T)>>(uint(U)%32))
	W = V & 65535
	as = 0
	h = *I(p.Add(a, k[48]))
	o = c & (as - h)
	at = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 42, 1))))
	if -1 < at {
		e = W
		goto d
	}
	if V&65535 != 0 {
		goto p
	}
	e = 0
d:
	if u(h) <= u(e) {
		goto n
	}
	X = 0
	if e != 0 {
		goto q
	}
	x = X
r:
	if (h+-1)&x&-5 != 112 {
		c = x
		goto k
	}
	goto o
p:
	e = (h + -1) & (c + W)
	goto d
q:
	x = o + e
	goto r
}
func Fn54588(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, ar, H, K, L, N, y, z, b, d, f, as, l, n, O, P i
	var Q, at, o, R, S, T, au, q, U, A, av, V, W, X, B, Y i
	var aw, ax, Z, C, ay, aa, az, aA, aB, D, ab, g, h, r, ac, e i
	var s, ad, aC, ae, E, af, ag, aD, F, ah, t, ai, w i
	var k, c, aj, ak, al, am, an, ao, ap, x, aq j
	_ = aD
	G = 0
	ar = m.G0
	H = *I(p.Add(a, base.MemoryEA(m, 0, 14853848, 4)))
	if 5 < u(H) {
		w = G
		goto b
	}
	if i(1)<<(uint(H)%32)&46 == 0 {
		w = G
		goto b
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if K != L {
		goto g
	}
	N = 0
	e = N
	s = N
h:
	ad = s - e
	if ad != 4 {
		goto i
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ai = aC
j:
	Fn9058(m, e)
	a = m.M
	w = ai
b:
	return w
g:
	y = 0
	z = K
	b = y
	d = y
	f = y
k:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 34, 4)))
	O = 24
	P = 65280
	Q = 8
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if n<<(uint(O)%32)|n&P<<(uint(Q)%32)|(i(u(n)>>(uint(Q)%32))&P|i(u(n)>>(uint(O)%32))) != at {
		g = b
		h = d
		r = f
		goto c
	}
	o = *I(p.Add(a, v(u(l))+4))
	R = 24
	S = 65280
	T = 8
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if o<<(uint(R)%32)|o&S<<(uint(T)%32)|(i(u(o)>>(uint(T)%32))&S|i(u(o)>>(uint(R)%32))) != au {
		g = b
		h = d
		r = f
		goto c
	}
	if u(f) <= u(d) {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = l
	g = b
	h = d + 4
	r = f
c:
	ac = z + 4
	if ac == L {
		e = g
		s = h
		goto h
	}
	z = ac
	b = g
	d = h
	f = r
	goto k
d:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	q = d - b
	U = q >> 2
	A = U + 1
	if u(A) < 1073741824 {
		goto m
	}
	Fn54604(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto d
n:
	D = C + q
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = l
	ab = D - U<<2
	if q == 0 {
		goto o
	}
	base.MemoryCopy(m, ab, b, q)
o:
	if b == 0 {
		goto p
	}
	Fn9058(m, b)
	a = m.M
p:
	g = ab
	h = D + 4
	r = C + Z
	goto c
a:
	m.ExcPending = 0
	m.G0 = ar
	Fn8954(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	V = f - b
	W = V >> 1
	if u(A) < u(W) {
		goto q
	}
	X = A
r:
	if u(V) < 2147483644 {
		goto s
	}
	B = 1073741823
t:
	if u(B) < 1073741824 {
		goto u
	}
	Y = Fn9036(m, 4)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = 9706648
	Fn9040(m, Y, 9706704, 3542)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto d
u:
	Z = B << 2
	C = Fn9055(m, Z)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if C != 0 {
		goto n
	}
	aa = Fn9036(m, 4)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = 9706628
	Fn9040(m, aa, 9706744, 3542)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto d
q:
	X = W
	goto r
s:
	B = X
	goto t
e:
	return 0
i:
	ae = 0
	if u(ad) < 5 {
		t = ae
		goto f
	}
	if e == s {
		t = ae
		goto f
	}
	E = e
	af = 0
	k = 0
v:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	c = *J(p.Add(a, base.MemoryEA(m, v(u(ag)), 16, 8)))
	aj = 56
	ak = 65280
	al = 40
	am = 16711680
	an = 24
	ao = 4278190080
	ap = 8
	x = c<<(uint(aj)%64) | c&ak<<(uint(al)%64) | (c&am<<(uint(an)%64) | c&ao<<(uint(ap)%64)) | (j(v(c)>>(uint(ap)%64))&ao | j(v(c)>>(uint(an)%64))&am | (j(v(c)>>(uint(al)%64))&ak | j(v(c)>>(uint(aj)%64))))
	aD = base.B2i32(v(k) < v(x))
	if v(k) < v(x) {
		goto w
	}
	aq = k
x:
	if v(k) < v(x) {
		goto y
	}
	F = af
z:
	ah = E + 4
	if ah != s {
		E = ah
		af = F
		k = aq
		goto v
	}
	t = F
f:
	if e == 0 {
		w = t
		goto b
	}
	ai = t
	goto j
w:
	aq = x
	goto x
y:
	F = ag
	goto z
}
func Fn54811(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var dq, d, s, V, t, dr, W, bG, bH, X, ds, Y, bI, bJ, Z, dt i
	var aa, bK, bL, ab, du, bM, w, g, h, dv, aw, a4, dw, bN, bO, bP i
	var a5, a6, ax, A, C, ay, bQ, dx, bR, r, a7, D, bS, bT, a8, E i
	var a9, ac, bU, bV, bW, bX, az, aA, bY, bZ, dy, b0, b1, ba, F, bb i
	var ad, b2, b3, b4, b5, aB, aC, b6, b7, dz, ae, dA, dB, aD, b8, dC i
	var af, b9, ca, ag, dD, ah, cb, cc, ai, dE, aj, cd, ce, ak, dF, cf i
	var x, j, l, dG, aE, bc, dH, cg, ch, ci, bd, be, aF, G, H, aG i
	var cj, dI, ck, n, e, c, dJ, cl, aH, aI, dK, cm, bf, J, bg, al i
	var cn, co, cp, cq, aJ, aK, cr, cs, dL, ct, bh, dM, cu, bi, K, bj i
	var am, cv, cw, cx, cy, aL, aM, cz, cA, dN, cB, cC, cD, cE, bk, L i
	var bl, bm, aN, bn, dO, dP, cF, cG, cH, cI, aO, aP, dQ, dR, dS, cJ i
	var cK, bo, N, bp, bq, aQ, br, dT, dU, cL, cM, cN, cO, aR, aS, dV i
	var dW, dX, an, dY, dZ, cP, d0, ao, cQ, cR, ap, d1, aq, cS, cT, ar i
	var d2, as, cU, cV, at, d3, cW, y, o, q, d4, aT, bs, d5, cX, cY i
	var cZ, bt, bu, aU, O, P, aV, c0, d6, c1, Q, R, z, aW, bv, d7 i
	var c2, bw, S, bx, au, c3, c4, c5, c6, aX, aY, c7, c8, d8, c9, by i
	var d9, da, bz, T, bA, av, db, dc, dd, de, aZ, a0, df, dg, ea, dh i
	var di, dj, dk, bB, U, bC, bD, a1, bE, eb, ec, dl, dm, dn, do, a2 i
	var a3, ed, ee, ef, eg, eh, bF, f, dp i
	dq = m.G0
	d = dq - 688
	m.G0 = d
	if l2 == 0 {
		goto F
	}
	base.MemoryCopy(m, d+32, l1, l2)
F:
	s = 0
	V = d + 32
	t = V + l2
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(s)
	if V&3 == s {
		goto u
	}
	if l2 == 0 {
		goto u
	}
	dr = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	if dr != 47 {
		goto G
	}
	A = V
	C = l2
e:
	ay = A
	bQ = C
H:
	dx = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 1))))
	if dx != 47 {
		goto I
	}
	r = ay
J:
	if r == 0 {
		f = s
		goto a
	}
	a7 = r + 1
	D = t - a7
	if u(D) < 21 {
		f = s
		goto a
	}
	bS = 545087
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 1))))
	if bT != 0 {
		goto K
	}
	bY = bS
	bZ = 0
L:
	dy = i(*B(p.Add(a, base.MemoryEA(m, v(u(bY)), 0, 1))))
	if bZ-dy == 0 {
		goto M
	}
	b0 = 545292
	b1 = i(*B(p.Add(a, u(a7))))
	if b1 != 0 {
		goto N
	}
	b6 = b0
	b7 = 0
O:
	dz = i(*B(p.Add(a, base.MemoryEA(m, v(u(b6)), 0, 1))))
	if b7-dz != 0 {
		f = s
		goto a
	}
M:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = l0 + 8
	ae = r + 5
	dA = Fn9425(m, ae, 34435, d+16)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto h
	}
	if dA != 1 {
		f = s
		goto a
	}
	aD = D + -4
	b8 = 0
	if ae&3 == b8 {
		goto v
	}
	if aD == 0 {
		goto v
	}
	dC = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 1))))
	if dC != 95 {
		goto P
	}
	G = ae
	H = aD
f:
	aG = G
	cj = H
Q:
	dI = i(*B(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 1))))
	if dI != 95 {
		goto R
	}
	n = aG
S:
	if n == 0 {
		f = s
		goto a
	}
	e = n + 1
	if u(t) < u(e) {
		goto T
	}
	if t == e {
		f = s
		goto a
	}
	c = t - e
	dJ = 0
	cl = *I(p.Add(a, base.MemoryEA(m, 0, 14854016, 4)))
	if cl == dJ {
		goto U
	}
	aH = cl
	aI = 4
V:
	dK = Fn9478(m, aH)
	a = m.M
	if c != dK {
		goto W
	}
	if c != 0 {
		goto X
	}
	ct = 0
Y:
	if ct == 0 {
		goto w
	}
W:
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(aI+i(k[49]))), 0, 4)))
	dM = Fn9478(m, bh)
	a = m.M
	if c != dM {
		goto Z
	}
	if c != 0 {
		goto aa
	}
	cB = 0
ab:
	if cB == 0 {
		goto w
	}
Z:
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(aI+i(k[50]))), 0, 4)))
	if cC != 0 {
		aH = cC
		aI = aI + 4
		goto V
	}
U:
	switch c + -5 {
	case 0:
		goto ac
	default:
	case 4:
		goto ad
	}
x:
	*I(p.Add(a, u(d))) = l0 + 16
	an = 0
	dY = Fn9425(m, e, 34435, d)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto h
	}
	if dY != 1 {
		f = an
		goto a
	}
	cP = 0
	if e&3 == cP {
		goto y
	}
	if c == 0 {
		goto y
	}
	d0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if d0 != 95 {
		goto ae
	}
	O = e
	P = c
g:
	aV = O
	c0 = P
af:
	d6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 1))))
	if d6 != 95 {
		goto ag
	}
	Q = aV
ah:
	if Q == 0 {
		f = an
		goto a
	}
	R = Q + 1
	if u(t) < u(R) {
		goto ai
	}
	if t == R {
		f = an
		goto a
	}
	z = t - R
	aW = 4
aj:
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(aW+i(k[51]))), 0, 4)))
	d7 = Fn9478(m, bv)
	a = m.M
	if z != d7 {
		goto ak
	}
	if z != 0 {
		goto al
	}
	c9 = 0
am:
	if c9 == 0 {
		goto z
	}
ak:
	by = *I(p.Add(a, base.MemoryEA(m, v(u(aW+i(k[52]))), 0, 4)))
	d9 = Fn9478(m, by)
	a = m.M
	if z != d9 {
		goto an
	}
	if z != 0 {
		goto ao
	}
	dh = 0
ap:
	if dh == 0 {
		goto z
	}
an:
	di = aW + 8
	if di != 52 {
		aW = di
		goto aj
	}
	if z != 6 {
		f = an
		goto a
	}
	dj = 967322
	dk = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))))
	if dk == 0 {
		do = dj
		goto aq
	}
	bB = Q + 2
	U = dj
	bC = 5
	bD = dk
ar:
	a1 = bD & 255
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	if bE == 0 {
		a2 = U
		a3 = a1
		goto i
	}
	if bC == 0 {
		a2 = U
		a3 = a1
		goto i
	}
	if bD&255 == bE {
		goto as
	}
	eb = Fn9245(m, a1)
	a = m.M
	ec = Fn9245(m, bE)
	a = m.M
	if eb != ec {
		a2 = U
		a3 = a1
		goto i
	}
as:
	dl = 1
	dm = U + dl
	dn = i(*B(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 1))))
	if dn != 0 {
		bB = bB + dl
		U = dm
		bC = bC + -1
		bD = dn
		goto ar
	}
	do = dm
aq:
	a2 = do
	a3 = 0
i:
	ed = Fn9245(m, a3)
	a = m.M
	ee = i(*B(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 1))))
	ef = Fn9245(m, ee)
	a = m.M
	if ed-ef != 0 {
		f = an
		goto a
	}
A:
	bF = 2
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = bF
	f = 1
a:
	m.G0 = d + 688
	return f
j:
	r = 0
	goto J
b:
	if w == 0 {
		goto j
	}
	dv = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if dv == 47 {
		a6 = g
		ax = h
		goto C
	}
	if u(h) < 4 {
		a6 = g
		ax = h
		goto C
	}
	aw = g
	a4 = h
at:
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	bN = dw ^ 791621423
	bO = -2139062144
	if (16843008-bN|bN)&bO != bO {
		A = aw
		C = a4
		goto e
	}
	bP = aw + 4
	a5 = a4 + -4
	if 3 < u(a5) {
		aw = bP
		a4 = a5
		goto at
	}
	a6 = bP
	ax = a5
C:
	if ax == 0 {
		goto j
	}
	A = a6
	C = ax
	goto e
u:
	w = base.B2i32(l2 != s)
	g = V
	h = l2
	goto b
G:
	W = l2 + -1
	bG = 0
	bH = base.B2i32(W != bG)
	X = d + 33
	if X&3 == bG {
		w = bH
		g = X
		h = W
		goto b
	}
	if W == 0 {
		w = bH
		g = X
		h = W
		goto b
	}
	ds = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	if ds == 47 {
		A = X
		C = W
		goto e
	}
	Y = l2 + -2
	bI = 0
	bJ = base.B2i32(Y != bI)
	Z = d + 34
	if Z&3 == bI {
		w = bJ
		g = Z
		h = Y
		goto b
	}
	if Y == 0 {
		w = bJ
		g = Z
		h = Y
		goto b
	}
	dt = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))))
	if dt == 47 {
		A = Z
		C = Y
		goto e
	}
	aa = l2 + -3
	bK = 0
	bL = base.B2i32(aa != bK)
	ab = d + 35
	if ab&3 == bK {
		w = bL
		g = ab
		h = aa
		goto b
	}
	if aa == 0 {
		w = bL
		g = ab
		h = aa
		goto b
	}
	du = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))))
	if du == 47 {
		A = ab
		C = aa
		goto e
	}
	bM = l2 + -4
	w = base.B2i32(bM != 0)
	g = d + 36
	h = bM
	goto b
I:
	bR = bQ + -1
	if bR != 0 {
		ay = ay + 1
		bQ = bR
		goto H
	}
	goto j
K:
	a8 = r + 2
	E = bS
	a9 = 3
	ac = bT
au:
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if ac&255 != bU {
		az = E
		aA = ac
		goto k
	}
	if bU == 0 {
		az = E
		aA = ac
		goto k
	}
	if a9 == 0 {
		az = E
		aA = ac
		goto k
	}
	bV = 1
	bW = E + bV
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 1))))
	if bX != 0 {
		a8 = a8 + bV
		E = bW
		a9 = a9 + -1
		ac = bX
		goto au
	}
	az = bW
	aA = 0
k:
	bY = az
	bZ = aA & 255
	goto L
N:
	ba = r + 2
	F = b0
	bb = 3
	ad = b1
av:
	b2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	if ad&255 != b2 {
		aB = F
		aC = ad
		goto l
	}
	if b2 == 0 {
		aB = F
		aC = ad
		goto l
	}
	if bb == 0 {
		aB = F
		aC = ad
		goto l
	}
	b3 = 1
	b4 = F + b3
	b5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 1))))
	if b5 != 0 {
		ba = ba + b3
		F = b4
		bb = bb + -1
		ad = b5
		goto av
	}
	aB = b4
	aC = 0
l:
	b6 = aB
	b7 = aC & 255
	goto O
h:
	return 0
m:
	n = 0
	goto S
c:
	if x == 0 {
		goto m
	}
	dG = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	if dG == 95 {
		be = j
		aF = l
		goto D
	}
	if u(l) < 4 {
		be = j
		aF = l
		goto D
	}
	aE = j
	bc = l
aw:
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	cg = dH ^ 1600085855
	ch = -2139062144
	if (16843008-cg|cg)&ch != ch {
		G = aE
		H = bc
		goto f
	}
	ci = aE + 4
	bd = bc + -4
	if 3 < u(bd) {
		aE = ci
		bc = bd
		goto aw
	}
	be = ci
	aF = bd
D:
	if aF == 0 {
		goto m
	}
	G = be
	H = aF
	goto f
v:
	x = base.B2i32(aD != b8)
	j = ae
	l = aD
	goto c
P:
	af = D + -5
	b9 = 0
	ca = base.B2i32(af != b9)
	ag = r + 6
	if ag&3 == b9 {
		x = ca
		j = ag
		l = af
		goto c
	}
	if af == 0 {
		x = ca
		j = ag
		l = af
		goto c
	}
	dD = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))))
	if dD == 95 {
		G = ag
		H = af
		goto f
	}
	ah = D + -6
	cb = 0
	cc = base.B2i32(ah != cb)
	ai = r + 7
	if ai&3 == cb {
		x = cc
		j = ai
		l = ah
		goto c
	}
	if ah == 0 {
		x = cc
		j = ai
		l = ah
		goto c
	}
	dE = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))))
	if dE == 95 {
		G = ai
		H = ah
		goto f
	}
	aj = D + -7
	cd = 0
	ce = base.B2i32(aj != cd)
	ak = r + 8
	if ak&3 == cd {
		x = ce
		j = ak
		l = aj
		goto c
	}
	if aj == 0 {
		x = ce
		j = ak
		l = aj
		goto c
	}
	dF = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 1))))
	if dF == 95 {
		G = ak
		H = aj
		goto f
	}
	cf = D + -8
	x = base.B2i32(cf != 0)
	j = r + 9
	l = cf
	goto c
R:
	ck = cj + -1
	if ck != 0 {
		aG = aG + 1
		cj = ck
		goto Q
	}
	goto m
w:
	bF = 1
	goto B
z:
	bF = 0
	goto B
ai:
	Fn58989(m, 207456, 505868, 5938)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn58989(m, 207456, 505868, 5888)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	cm = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if cm != 0 {
		goto ax
	}
	cr = aH
	cs = 0
ay:
	dL = i(*B(p.Add(a, base.MemoryEA(m, v(u(cr)), 0, 1))))
	ct = cs - dL
	goto Y
ax:
	bf = n + 2
	J = aH
	bg = c + -1
	al = cm
az:
	cn = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))))
	if al&255 != cn {
		aJ = J
		aK = al
		goto n
	}
	if cn == 0 {
		aJ = J
		aK = al
		goto n
	}
	if bg == 0 {
		aJ = J
		aK = al
		goto n
	}
	co = 1
	cp = J + co
	cq = i(*B(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 1))))
	if cq != 0 {
		bf = bf + co
		J = cp
		bg = bg + -1
		al = cq
		goto az
	}
	aJ = cp
	aK = 0
n:
	cr = aJ
	cs = aK & 255
	goto ay
aa:
	cu = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if cu != 0 {
		goto aA
	}
	cz = bh
	cA = 0
aB:
	dN = i(*B(p.Add(a, base.MemoryEA(m, v(u(cz)), 0, 1))))
	cB = cA - dN
	goto ab
aA:
	bi = n + 2
	K = bh
	bj = c + -1
	am = cu
aC:
	cv = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	if am&255 != cv {
		aL = K
		aM = am
		goto o
	}
	if cv == 0 {
		aL = K
		aM = am
		goto o
	}
	if bj == 0 {
		aL = K
		aM = am
		goto o
	}
	cw = 1
	cx = K + cw
	cy = i(*B(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 1))))
	if cy != 0 {
		bi = bi + cw
		K = cx
		bj = bj + -1
		am = cy
		goto aC
	}
	aL = cx
	aM = 0
o:
	cz = aL
	cA = aM & 255
	goto aB
ad:
	cJ = 807342
	cK = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if cK == 0 {
		cO = cJ
		goto aD
	}
	bo = n + 2
	N = cJ
	bp = 8
	bq = cK
aE:
	aQ = bq & 255
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	if br == 0 {
		aR = N
		aS = aQ
		goto p
	}
	if bp == 0 {
		aR = N
		aS = aQ
		goto p
	}
	if bq&255 == br {
		goto aF
	}
	dT = Fn9245(m, aQ)
	a = m.M
	dU = Fn9245(m, br)
	a = m.M
	if dT != dU {
		aR = N
		aS = aQ
		goto p
	}
aF:
	cL = 1
	cM = N + cL
	cN = i(*B(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 1))))
	if cN != 0 {
		bo = bo + cL
		N = cM
		bp = bp + -1
		bq = cN
		goto aE
	}
	cO = cM
aD:
	aR = cO
	aS = 0
p:
	dV = Fn9245(m, aS)
	a = m.M
	dW = i(*B(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 1))))
	dX = Fn9245(m, dW)
	a = m.M
	if dV-dX == 0 {
		goto A
	}
	goto x
ac:
	cD = 999492
	cE = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if cE == 0 {
		cI = cD
		goto aG
	}
	bk = n + 2
	L = cD
	bl = 4
	bm = cE
aH:
	aN = bm & 255
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	if bn == 0 {
		aO = L
		aP = aN
		goto q
	}
	if bl == 0 {
		aO = L
		aP = aN
		goto q
	}
	if bm&255 == bn {
		goto aI
	}
	dO = Fn9245(m, aN)
	a = m.M
	dP = Fn9245(m, bn)
	a = m.M
	if dO != dP {
		aO = L
		aP = aN
		goto q
	}
aI:
	cF = 1
	cG = L + cF
	cH = i(*B(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 1))))
	if cH != 0 {
		bk = bk + cF
		L = cG
		bl = bl + -1
		bm = cH
		goto aH
	}
	cI = cG
aG:
	aO = cI
	aP = 0
q:
	dQ = Fn9245(m, aP)
	a = m.M
	dR = i(*B(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 1))))
	dS = Fn9245(m, dR)
	a = m.M
	if dQ-dS != 0 {
		goto x
	}
	goto A
r:
	Q = 0
	goto ah
d:
	if y == 0 {
		goto r
	}
	d4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if d4 == 95 {
		bu = o
		aU = q
		goto E
	}
	if u(q) < 4 {
		bu = o
		aU = q
		goto E
	}
	aT = o
	bs = q
aJ:
	d5 = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4)))
	cX = d5 ^ 1600085855
	cY = -2139062144
	if (16843008-cX|cX)&cY != cY {
		O = aT
		P = bs
		goto g
	}
	cZ = aT + 4
	bt = bs + -4
	if 3 < u(bt) {
		aT = cZ
		bs = bt
		goto aJ
	}
	bu = cZ
	aU = bt
E:
	if aU == 0 {
		goto r
	}
	O = bu
	P = aU
	goto g
y:
	y = base.B2i32(c != cP)
	o = e
	q = c
	goto d
ae:
	ao = c + -1
	cQ = 0
	cR = base.B2i32(ao != cQ)
	ap = n + 2
	if ap&3 == cQ {
		y = cR
		o = ap
		q = ao
		goto d
	}
	if ao == 0 {
		y = cR
		o = ap
		q = ao
		goto d
	}
	d1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 1))))
	if d1 == 95 {
		O = ap
		P = ao
		goto g
	}
	aq = c + -2
	cS = 0
	cT = base.B2i32(aq != cS)
	dp = 3
	ar = n + dp
	if ar&dp == cS {
		y = cT
		o = ar
		q = aq
		goto d
	}
	if aq == 0 {
		y = cT
		o = ar
		q = aq
		goto d
	}
	d2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))))
	if d2 == 95 {
		O = ar
		P = aq
		goto g
	}
	as = c + -3
	cU = 0
	cV = base.B2i32(as != cU)
	at = n + 4
	if at&3 == cU {
		y = cV
		o = at
		q = as
		goto d
	}
	if as == 0 {
		y = cV
		o = at
		q = as
		goto d
	}
	d3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 1))))
	if d3 == 95 {
		O = at
		P = as
		goto g
	}
	cW = c + -4
	y = base.B2i32(cW != 0)
	o = n + 5
	q = cW
	goto d
ag:
	c1 = c0 + -1
	if c1 != 0 {
		aV = aV + 1
		c0 = c1
		goto af
	}
	goto r
al:
	c2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))))
	if c2 != 0 {
		goto aK
	}
	c7 = bv
	c8 = 0
aL:
	d8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c7)), 0, 1))))
	c9 = c8 - d8
	goto am
aK:
	bw = Q + 2
	S = bv
	bx = z + -1
	au = c2
aM:
	c3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))))
	if au&255 != c3 {
		aX = S
		aY = au
		goto s
	}
	if c3 == 0 {
		aX = S
		aY = au
		goto s
	}
	if bx == 0 {
		aX = S
		aY = au
		goto s
	}
	c4 = 1
	c5 = S + c4
	c6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bw)), 0, 1))))
	if c6 != 0 {
		bw = bw + c4
		S = c5
		bx = bx + -1
		au = c6
		goto aM
	}
	aX = c5
	aY = 0
s:
	c7 = aX
	c8 = aY & 255
	goto aL
ao:
	da = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))))
	if da != 0 {
		goto aN
	}
	df = by
	dg = 0
aO:
	ea = i(*B(p.Add(a, base.MemoryEA(m, v(u(df)), 0, 1))))
	dh = dg - ea
	goto ap
aN:
	bz = Q + 2
	T = by
	bA = z + -1
	av = da
aP:
	db = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	if av&255 != db {
		aZ = T
		a0 = av
		goto t
	}
	if db == 0 {
		aZ = T
		a0 = av
		goto t
	}
	if bA == 0 {
		aZ = T
		a0 = av
		goto t
	}
	dc = 1
	dd = T + dc
	de = i(*B(p.Add(a, base.MemoryEA(m, v(u(bz)), 0, 1))))
	if de != 0 {
		bz = bz + dc
		T = dd
		bA = bA + -1
		av = de
		goto aP
	}
	aZ = dd
	a0 = 0
t:
	df = aZ
	dg = a0 & 255
	goto aO
}
func Fn54971(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, c, Q, R, S, t, T, U, V, W, X, Y, x, w, Z, aa i
	var y, z, ab, ac, ad, ae, A, C, D, af, ag, E, F, ah, G, ai i
	var aj, K, ak, al, L, am, an, ao, N, ap, aq, ar, as, O, at, au i
	var av, s i
	var d, g, k, l, n, o, q, r, e, f, aw j
	_, _ = af, ai
	P = m.G0
	c = P - 16
	m.G0 = c
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, 0, 18517172, 4)))
	t = m.T0[S].(func(*base.Module, i, i) i)(m, Q+32, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *I(p.Add(a, u(l0)))
	V = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))) = b(V)
	W = *I(p.Add(a, u(l0)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(W)), 1, 1))) = b(X)
	Y = *I(p.Add(a, u(l0)))
	x = i(*H(p.Add(a, v(u(l0))+4)))
	w = 8
	Z = x<<(uint(w)%32) | i(u(x)>>(uint(w)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(Y)), 6, 2))) = h(Z)
	aa = *I(p.Add(a, u(l0)))
	y = 24
	z = 65280
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 2, 4))) = t<<(uint(y)%32) | t&z<<(uint(w)%32) | (i(u(t)>>(uint(w)%32))&z | i(u(t)>>(uint(y)%32)))
	ab = *I(p.Add(a, u(l0)))
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	g = 56
	k = 65280
	l = 40
	n = 16711680
	o = 24
	q = 4278190080
	r = 8
	*J(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 8))) = d<<(uint(g)%64) | d&k<<(uint(l)%64) | (d&n<<(uint(o)%64) | d&q<<(uint(r)%64)) | (j(v(d)>>(uint(r)%64))&q | j(v(d)>>(uint(o)%64))&n | (j(v(d)>>(uint(l)%64))&k | j(v(d)>>(uint(g)%64))))
	ac = *I(p.Add(a, u(l0)))
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ac)), 16, 8))) = e<<(uint(g)%64) | e&k<<(uint(l)%64) | (e&n<<(uint(o)%64) | e&q<<(uint(r)%64)) | (j(v(e)>>(uint(r)%64))&q | j(v(e)>>(uint(o)%64))&n | (j(v(e)>>(uint(l)%64))&k | j(v(e)>>(uint(g)%64))))
	ad = *I(p.Add(a, u(l0)))
	f = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(ad)), 24, 8))) = f<<(uint(g)%64) | f&k<<(uint(l)%64) | (f&n<<(uint(o)%64) | f&q<<(uint(r)%64)) | (j(v(f)>>(uint(r)%64))&q | j(v(f)>>(uint(o)%64))&n | (j(v(f)>>(uint(l)%64))&k | j(v(f)>>(uint(g)%64))))
	ae = *I(p.Add(a, v(u(l0))+24))
	switch ae {
	case 0:
		goto d
	case 1:
		goto e
	default:
		s = 10
	}
b:
	m.G0 = c + 16
	return s
a:
	return 0
c:
	s = 10
	goto b
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 11157712
	*I(p.Add(a, v(u(c))+8)) = 23310
	K = 0
	ak = *I(p.Add(a, u(l0)))
	al = *I(p.Add(a, v(u(l0))+8))
	L = Fn55071(m, l1, K, ak, al, base.B2i32(l2 != K), 1, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto f
	}
	as = *I(p.Add(a, v(u(c))+12))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 4, 4)))
	if O == 0 {
		s = L
		goto b
	}
	at = *I(p.Add(a, u(c)))
	m.T0[O].(func(*base.Module, i))(m, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto g
	}
	s = L
	goto b
d:
	A = 0
	C = *I(p.Add(a, u(l0)))
	D = *I(p.Add(a, v(u(l0))+8))
	af = Fn54979(m, A, C, D, A)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	E = 0
	F = Fn54980(m, l1+88, E, C, E, D)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if F != 10 {
		s = F
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 112, 4)))
	if G == -1 {
		goto c
	}
	ai = Fn57595(m, G)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto c
f:
	an = i(m.ExcTag)
	aw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 4, 4)))
	if N == 0 {
		goto h
	}
	ap = *I(p.Add(a, u(c)))
	m.T0[N].(func(*base.Module, i))(m, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto i
	}
h:
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(aw)
		m.ExcPending = 1
	}
	goto a
i:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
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
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn55488(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, t, c, f, g, w, x, h, y, z, d, k, A, C, l, D i
	var E, F, G, H, K, n, L, N, O, o, P, Q, R, T, U, V i
	var W, X, Y, Z, q, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, r i
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, s, aw, ax, ay i
	var az, aA, aB, aC i
	var aD, aE, aF, aG, aH j
	_, _, _, _, _, _, _ = G, O, W, Y, ar, az, aB
	e = 0
	t = m.G0
	c = t - 208
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 148, 4))) = e
	f = 9687676
	*I(p.Add(a, v(u(c))+120)) = f
	g = *I(p.Add(a, base.MemoryEA(m, 4, 9687684, 4)))
	*I(p.Add(a, v(u(c))+12)) = g
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g+-12)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, 8, 9687684, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+12+w)), 0, 4))) = x
	*I(p.Add(a, v(u(c))+16)) = e
	h = c + 120
	y = *I(p.Add(a, v(u(c))+12))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y+-12)), 0, 4)))
	d = c + 12 + z
	k = c + 20
	Fn8070(m, d, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	C = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 1))) = b(C)
	*J(p.Add(a, v(u(d))+72)) = -4294967296
	*I(p.Add(a, v(u(c))+120)) = f
	*I(p.Add(a, v(u(c))+12)) = 9687656
	l = Fn8157(m, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto i
	}
	Fn8151(m, c+12, l0, 8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto e
	}
	n = *I(p.Add(a, v(u(c))+84))
	if n == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = 0
	*J(p.Add(a, u(c))) = 0
j:
	L = *I(p.Add(a, v(u(c))+12))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+-12)), 0, 4)))
	O = Fn8422(m, c+204, c+12+N+28)
	a = m.M
	o = Fn8427(m, c+204, 17640416)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto f
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 28, 4)))
	T = m.T0[R].(func(*base.Module, i, i) i)(m, o, 10)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto f
	}
	Y = Fn8423(m, c+204)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	q = Fn16246(m, c+12, c, T)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab+-12)), 0, 4)))
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+ac)), 16, 1))))
	if ad&5 != 0 {
		goto g
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	m.T0[ae].(func(*base.Module, i, i))(m, l1, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto j
d:
	F = i(m.ExcTag)
	aE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	G = Fn8075(m, h)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(aE)
		m.ExcPending = 1
	}
b:
	return 0
i:
	E = i(m.ExcTag)
	aD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(aD)
		m.ExcPending = 1
	}
	goto d
c:
	s = *I(p.Add(a, base.MemoryEA(m, 0, 9687684, 4)))
	*I(p.Add(a, v(u(c))+12)) = s
	aw = 12
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(s+-12)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, 12, 9687684, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+aw+ax)), 0, 4))) = ay
	az = Fn8158(m, l)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	aB = Fn8075(m, h)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	m.G0 = c + 208
	return base.B2i32(n != 0)
h:
	at = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < at {
		goto c
	}
	au = *I(p.Add(a, u(c)))
	av = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, au, av&2147483647)
	a = m.M
	goto c
e:
	aq = i(m.ExcTag)
	aH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ar = Fn24847(m, c+12)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(aH)
		m.ExcPending = 1
	}
	goto b
a:
	am = i(m.ExcTag)
	aG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < an {
		goto k
	}
	ao = *I(p.Add(a, u(c)))
	ap = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, ao, ap&2147483647)
	a = m.M
k:
	{
		m.ExcTag = u(am)
		m.ExcVals[0] = v(aG)
		m.ExcPending = 1
	}
	goto e
g:
	ag = Fn8160(m, l)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto h
	}
	ai = *I(p.Add(a, v(u(c))+12))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai+-12)), 0, 4)))
	r = c + 12 + aj
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	Fn8069(m, r, ak|4)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto h
f:
	V = i(m.ExcTag)
	aF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	W = Fn8423(m, c+204)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(aF)
		m.ExcPending = 1
	}
	goto a
	goto g
}
func Fn56173(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var X, c, s, t, e, w, x, Y, d, y, k, z, Z, aa, ab, A i
	var C, ac, D, g, ad, h, ae, af, E, ag, F, l, ah, ai, aj, G i
	var J, ak, K, n, al, am, an, L, N, ao, O, ap, f, aq, o, b i
	var P, ar, as, at, au, av, Q, aw, ax, R, ay, az, aA, aB, aC, aD i
	var aE, aF, aG, aH, aI, q, S, aJ, T, aK, U, aL, V, aM, aN, r i
	var W, j i
	X = m.G0
	c = X - 48
	m.G0 = c
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if s == 0 {
		goto e
	}
	t = s
	e = 0
k:
	w = *I(p.Add(a, v(u(l0))+12))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(x+e<<2)), 0, 4)))
	d = w + Y*112
	if e == 0 {
		goto f
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 4)))
	k = x
	z = e
l:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(w+Z*112)), 56, 4)))
	ab = Fn9471(m, y, aa)
	a = m.M
	if ab == 0 {
		goto m
	}
	A = z + -1
	if A == 0 {
		goto f
	}
	k = k + 4
	z = A
	goto l
c:
	m.G0 = c + 48
	return j
e:
	j = 0
	goto c
f:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	if D == 0 {
		goto d
	}
	g = D
n:
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 47, 1))))
	if ad&1 != 0 {
		goto g
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 4)))
	ae = *I(p.Add(a, v(u(g))+12))
	af = Fn9471(m, h, ae)
	a = m.M
	if af != 0 {
		goto g
	}
	E = *I(p.Add(a, v(u(l0))+20))
	if E == 0 {
		goto o
	}
	ag = *I(p.Add(a, v(u(l0))+24))
	F = E
	l = ag
p:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 56, 4)))
	aj = Fn9471(m, h, ai)
	a = m.M
	if aj == 0 {
		goto d
	}
	G = F + -1
	if G != 0 {
		F = G
		l = l + 4
		goto p
	}
o:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if J == 0 {
		goto q
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	K = J
	n = ak
r:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 56, 4)))
	an = Fn9471(m, h, am)
	a = m.M
	if an == 0 {
		goto d
	}
	L = K + -1
	if L != 0 {
		K = L
		n = n + 8
		goto r
	}
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = h
	N = 1280
	Fn52178(m, N, 0, c+16)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	j = N
	goto c
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = y
	C = 1280
	Fn52178(m, C, 0, c+32)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		j = C
		goto c
	}
a:
	return 0
d:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if ap == 0 {
		r = t
		goto h
	}
	f = 0
s:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4)))
	o = aq + f*24
	b = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	P = Fn52863(m, c+44, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if 11 < u(P) {
		goto b
	}
	if i(1)<<(uint(P)%32)&3648 == 0 {
		goto b
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 168, 4)))
	au = m.T0[at].(func(*base.Module, i) i)(m, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Q = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 2))))
	aw = *I(p.Add(a, u(b)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 108, 4)))
	R = m.T0[ax].(func(*base.Module, i) i)(m, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if au != 15 {
		goto t
	}
	az = *I(p.Add(a, u(b)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 380, 4)))
	aB = m.T0[aA].(func(*base.Module, i) i)(m, b)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if u(R-aB) <= u(Q) {
		goto b
	}
i:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = aK
	U = 1167
	Fn52178(m, U, 0, c)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	j = U
	goto c
g:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 348, 4)))
	if O != 0 {
		g = O
		goto n
	}
	goto d
h:
	W = e + 1
	if u(W) < u(r) {
		t = r
		e = W
		goto k
	}
	goto e
u:
	aN = *I(p.Add(a, v(u(l0))+28))
	r = aN
	goto h
j:
	V = f + 1
	aM = *I(p.Add(a, v(u(d))+12))
	if u(V) < u(aM) {
		f = V
		goto s
	}
	goto u
b:
	if f == 0 {
		goto j
	}
	aH = *I(p.Add(a, v(u(d))+52))
	aI = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 2))))
	q = aH + 16
	S = f
v:
	aJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 2))))
	if aI&65535 == aJ {
		goto i
	}
	T = S + -1
	if T == 0 {
		goto j
	}
	q = q + 24
	S = T
	goto v
t:
	if u(R) <= u(Q) {
		goto b
	}
	aD = *I(p.Add(a, u(b)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 376, 4)))
	aF = m.T0[aE].(func(*base.Module, i) i)(m, b)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto i
	}
	goto b
	goto b
}
func Fn56560(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var D, E, c, F, G, H, K, h, L, n, N, o, O, P, Q, R i
	var S, T, U, V, W, X, Y, Z, e, aa, ab, ac, ad, q, ae, af i
	var ag, ah, f, r, k, s, t, w, ai, aj, x, ak, al, am, an, ao i
	var ap, aq, ar, g, y, l, z, A, C, as i
	var d, at, au, av, aw, ax, ay, az, aA j
	_, _, _ = S, V, an
	D = l4
	E = m.G0
	c = E - 160
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))) = b(D)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = l1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 20, 4)))
	H = m.T0[G].(func(*base.Module, i, i, i) i)(m, l1, 1008265, 6)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if H == 0 {
		goto d
	}
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = d
	*J(p.Add(a, v(u(c))+32)) = d
	*I(p.Add(a, v(u(c))+48)) = 1065353216
	*I(p.Add(a, v(u(c))+28)) = c + 59
	*I(p.Add(a, v(u(c))+24)) = c + 60
	*I(p.Add(a, v(u(c))+20)) = c + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+120)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = d
	h = Fn58678(m, l2, c+112)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+108)) = h
	if h == 0 {
		goto c
	}
	if h != 32 {
		goto f
	}
	at = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 8)))
	*J(p.Add(a, v(u(c))+64)) = at
	*I(p.Add(a, v(u(c))+96)) = 166
	*I(p.Add(a, v(u(c))+92)) = 506972
	au = *J(p.Add(a, v(u(c))+92))
	*J(p.Add(a, v(u(c))+8)) = au
	n = Fn54415(m, c+100, c+8, c+64)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	av = *J(p.Add(a, v(u(c))+64))
	*J(p.Add(a, v(u(c))+80)) = av
	aw = *J(p.Add(a, v(u(c))+80))
	*J(p.Add(a, u(c))) = aw
	o = Fn56960(m, c, c+112)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto e
	}
	if o == 0 {
		goto g
	}
	P = *I(p.Add(a, v(u(c))+60))
	Q = i(*B(p.Add(a, v(u(c))+59)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4)))
	S = Fn56561(m, c+32, P, o, Q, 1, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto e
	}
g:
	an = Fn56864(m, n+4)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	ap = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	Fn56866(m, ap+64)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto h
	}
c:
	g = c + 32
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if y == 0 {
		goto i
	}
	l = y
j:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Fn9018(m, l, 44)
	a = m.M
	if z != 0 {
		l = z
		goto j
	}
i:
	A = *I(p.Add(a, u(g)))
	C = 0
	*I(p.Add(a, u(g))) = C
	if A == C {
		goto d
	}
	as = *I(p.Add(a, v(u(g))+4))
	Fn9018(m, A, as<<2)
	a = m.M
d:
	m.G0 = c + 160
	return
b:
	return
k:
	aj = *I(p.Add(a, v(u(c))+76))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	if x == 0 {
		goto c
	}
	ak = *I(p.Add(a, v(u(c))+64))
	m.T0[x].(func(*base.Module, i))(m, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto l
	}
	goto c
a:
	ah = i(m.ExcTag)
	aA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	f = c + 32
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if r == 0 {
		goto m
	}
	k = r
n:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	Fn9018(m, k, 44)
	a = m.M
	if s != 0 {
		k = s
		goto n
	}
m:
	t = *I(p.Add(a, u(f)))
	w = 0
	*I(p.Add(a, u(f))) = w
	if t == w {
		goto o
	}
	ai = *I(p.Add(a, v(u(f))+4))
	Fn9018(m, t, ai<<2)
	a = m.M
o:
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(aA)
		m.ExcPending = 1
	}
	goto b
f:
	*I(p.Add(a, v(u(c))+76)) = 11173460
	*I(p.Add(a, v(u(c))+72)) = 23829
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 8)))
	e = Fn9012(m, 12)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = c + 108
	*I(p.Add(a, v(u(e))+4)) = c + 20
	*I(p.Add(a, u(e))) = c + 112
	*I(p.Add(a, v(u(c))+64)) = e
	Fn56884(m, ay, c+64)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto p
	}
	goto k
e:
	U = i(m.ExcTag)
	ax = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	V = Fn56864(m, n+4)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	Fn56866(m, X+64)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		{
			m.ExcTag = u(U)
			m.ExcVals[0] = v(ax)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ac = i(m.ExcTag)
	az = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 4, 4)))
	if q == 0 {
		goto q
	}
	ae = *I(p.Add(a, v(u(c))+64))
	m.T0[q].(func(*base.Module, i))(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto r
	}
q:
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(az)
		m.ExcPending = 1
	}
	goto a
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
l:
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
h:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn57716(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, U, c, q, r, b, d, V, W, A, C, X, Y, s, D, E i
	var F, G, t, Z, aa, e, J, K, w, ab, f, ac, x, L, N, g i
	var h, ad, y, ae, af, l, O, P, Q, ag, ah, ai, aj, ak, al, am i
	var R, an, T, ao, ap, n, aq, ar, as, at, o, au, av, aw, ax, ay i
	var az, aA, aB, aC, aD, aE, aF, aG i
	var aH, aI j
	_, _, _, _, _, _, _, _, _, _ = ae, ag, ai, al, ao, ar, av, ay, aA, aD
	z = 0
	U = m.G0
	c = U - 160
	m.G0 = c
	q = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	r = z - q
	b = r & l0
	d = b + q
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 38, 1))))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 39, 1))))
	A = V<<9 | W<<1
	C = d - A + -8
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 42, 1))))
	if X < z {
		goto f
	}
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+-6)), 0, 1))))
	if Y&15 != 0 {
		f = l0
		goto b
	}
	s = l0
g:
	D = i(*H(p.Add(a, base.MemoryEA(m, v(u(s+-2)), 0, 2))))
	E = 8
	F = (D<<(uint(E)%32) | i(u(D)>>(uint(E)%32))) & 65535
	G = s&r + F
	if F != 0 {
		goto h
	}
	t = 0
i:
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(G+-6)), 0, 1))))
	if Z&15 == 0 {
		s = t
		goto g
	}
	f = t
b:
	ac = i(*H(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 2))))
	x = f - b
	L = 8
	N = (x<<(uint(L)%32) | i(u(x&65280)>>(uint(L)%32))) & 65535
	if ac == N {
		T = C
		goto d
	}
	g = 0 - A
j:
	if g != -2 {
		goto k
	}
	h = Fn52838(m, c+8, 1, 12685)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 11150416
	y = h + 4
	ae = Fn9639(m, y, 1525518, 33)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	l = *I(p.Add(a, v(u(b))+4))
	O = 24
	P = 65280
	Q = 8
	ag = Fn8119(m, y, l<<(uint(O)%32)|l&P<<(uint(Q)%32)|(i(u(l)>>(uint(Q)%32))&P|i(u(l)>>(uint(O)%32))))
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	ai = Fn9639(m, y, 1021520, 31)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	ao = Fn59015(m, h)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	n = *I(p.Add(a, k[47]))
	aq = i(*S(p.Add(a, v(u(b))+42)))
	if -1 < aq {
		goto l
	}
	ar = Fn9391(m, 1436426, n)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
m:
	o = Fn52838(m, c+8, 1, 12686)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 11150416
	av = Fn9639(m, o+4, 1021465, 54)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto n
	}
	aA = Fn59015(m, o)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = i(*S(p.Add(a, v(u(b))+42)))
	if -1 < aC {
		goto o
	}
	aD = Fn9391(m, 1436426, n)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
e:
	Fn58989(m, 0, 515924, 145)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+-5)), 0, 1))))
	if aa&15 != 0 {
		f = l0
		goto b
	}
	e = l0
p:
	J = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+-2)), 0, 2))))
	K = 8
	w = e&r + (q+-1)&(e+(J<<(uint(K)%32)|i(u(J)>>(uint(K)%32)))&65535)
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+-5)), 0, 1))))
	if ab&15 == 0 {
		e = w
		goto p
	}
	f = w
	goto b
h:
	t = G
	goto i
d:
	m.G0 = c + 160
	return i(u(d+-10-T) >> 1)
q:
	T = d + R + -8
	goto d
k:
	R = g + 2
	an = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+g+-6)), 0, 2))))
	if an != N {
		g = R
		goto j
	}
	goto q
a:
	return 0
c:
	ak = i(m.ExcTag)
	aH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	al = Fn59015(m, h)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(aH)
		m.ExcPending = 1
	}
	goto a
l:
	Fn57945(m, n, l0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto m
n:
	ax = i(m.ExcTag)
	aI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ay = Fn59015(m, o)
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
o:
	Fn57945(m, n, b+x&65535)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn58909(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var t, b, w, x, c, y, z, A, C, D, E, F, G, d, H, K i
	var L, N, O, P, Q, R, S, T, W, X, Y, Z, e, f, aa, ab i
	var g, ac, ad, ae, af, ag, ah, ai, aj, h, ak, al, k, am, an, ao i
	var ap, aq, ar, as, l, at i
	var n, o, au, av, aw, q, r, s j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = w, z, C, F, K, N, Q, W, Y, aa, ac, ae, ag, ai, ak, an
	_, _ = ap, ar
	t = m.G0
	b = t - 144
	m.G0 = b
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8)))
	if n == 0 {
		goto f
	}
	o = n
g:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 8))) = o
	w = Fn9386(m, l0, 46666, b+128)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(64), 4)))))
	if 4 < u(c) {
		goto h
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c<<2)), 11200048, 4)))
	*I(p.Add(a, v(u(b))+96)) = y
	z = Fn9386(m, l0, 202107, b+96)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
i:
	if c&-2 != 2 {
		goto j
	}
	au = Fn7920(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	av = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l1, i(248), 8)))))
	aw = base.I64_div_s(au-av, j(1000000))
	*U(p.Add(a, v(u(b))+80)) = u(aw)
	F = Fn9386(m, l0, 502124, b+80)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
j:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 216, 4)))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if H == 0 {
		goto k
	}
	K = Fn9415(m, 32, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9391(m, d, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
k:
	P = i(*B(p.Add(a, v(u(l1))+208)))
	if P != 1 {
		goto l
	}
	Q = Fn9391(m, 34116, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
l:
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 239, 1))))
	if S != 1 {
		goto m
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 240, 4)))
	*I(p.Add(a, v(u(b))+64)) = T
	W = Fn9386(m, l0, 49774, b+64)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
m:
	Y = Fn9415(m, 10, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 280, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 284, 4)))
	if e|f == 0 {
		goto n
	}
	*I(p.Add(a, v(u(b))+52)) = f
	*I(p.Add(a, v(u(b))+48)) = e
	aa = Fn9386(m, l0, 1557896, b+48)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
n:
	g = *I(p.Add(a, v(u(l1))+100))
	switch g {
	case 0:
		h = 0
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	default:
	}
	*I(p.Add(a, v(u(b))+32)) = g
	ai = Fn9386(m, l0, 1511228, b+32)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
b:
	h = 1
o:
	if l4 != 0 {
		goto s
	}
	if u(l5) < 401 {
		k = h
		goto t
	}
s:
	*I(p.Add(a, v(u(b))+24)) = l3
	*I(p.Add(a, v(u(b))+20)) = l5
	*I(p.Add(a, v(u(b))+16)) = l4
	ak = Fn9386(m, l0, 1421613, b+16)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	k = 1
t:
	am = i(*B(p.Add(a, v(u(l1))+229)))
	if am != 0 {
		goto u
	}
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 360, 8)))
	if base.B2i32(q == 0) == 0 {
		s = q
		goto d
	}
	if k != 0 {
		goto c
	}
v:
	if c == 0 {
		goto e
	}
	l = *I(p.Add(a, v(u(l1))+264))
	if l == 0 {
		goto e
	}
	Fn52800(m, l0, l, l2)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
e:
	m.G0 = b + 144
	return
f:
	o = base.I64_extend_i32_u(l1) | 281474976710656
	goto g
a:
	return
h:
	*I(p.Add(a, v(u(b))+112)) = c
	C = Fn9386(m, l0, 495369, b+112)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto i
r:
	ag = Fn9391(m, 1533593, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
q:
	ae = Fn9391(m, 1533499, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
p:
	ac = Fn9391(m, 1529726, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
c:
	ar = Fn9415(m, 10, l0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto v
d:
	*J(p.Add(a, u(b))) = s
	ap = Fn9386(m, l0, 46284, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto c
u:
	an = Fn9391(m, 336334, l0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 360, 8)))
	if r == 0 {
		goto c
	}
	s = r
	goto d
}
func Fn59038(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ad, e, ae, d, af, z, ag, ah, A, k, ai, l, aj, n, o, ak i
	var C, q, al, D, E, r, am, F, G, s, an, J, K, g, L, N i
	var ao, t, O, P, ap, Q, aq, w, R, ar, as, at, c, au, av, aw i
	var S, ax, T, ay, U, V, W, az, X, aA, aB, aC, aD, Y, aE, Z i
	var x, aF, f, y, aG, j, aa, aH, aI, aJ, ab, ac, aK, aL i
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 5, 1))))
	if ad&32 == 0 {
		goto g
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 36, 4)))
	if e == 0 {
		goto h
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	d = Fn9055(m, 16)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if d == 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = ae & 1023
	*I(p.Add(a, v(u(d))+4)) = e
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, u(d))) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))) = d
	*I(p.Add(a, u(e))) = d
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = ag + 1
h:
	ah = i(*H(p.Add(a, v(u(l2))+12)))
	A = 1023
	k = 0
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	l = i(u(ai)>>20) & A
	if l == k {
		q = k
		goto d
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 68, 4)))
	n = 0
	o = aj + 12
j:
	ak = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))))
	if ah&A == ak&1023 {
		q = n
		goto d
	}
	C = n + 1
	if l != C {
		n = C
		o = o + 40
		goto j
	}
	E = 0
k:
	g = E
b:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	N = (L + 1) & 1023
	*I(p.Add(a, v(u(l0))+40)) = N | L&-1024
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	t = ao + N*12
	*I(p.Add(a, base.MemoryEA(m, v(u(t+-8)), 0, 4))) = g
	O = t + -4
	if l4 != 0 {
		goto l
	}
	P = 0
m:
	ap = i(*H(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 2))))
	Q = t + -2
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	w = 16
	R = P | l3&4095 | (ap|aq<<(uint(w)%32))&12578816
	*H(p.Add(a, u(O))) = h(R)
	ar = i(u(R) >> (uint(w) % 32))
	*B(p.Add(a, u(Q))) = b(ar)
	as = *I(p.Add(a, v(u(l0))+60))
	at = *I(p.Add(a, v(u(l0))+40))
	c = as + at&1023*12
	*I(p.Add(a, base.MemoryEA(m, v(u(c+-12)), 0, 4))) = l2
	au = i(*B(p.Add(a, v(u(l0))+33)))
	if au&w == 0 {
		goto c
	}
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 1))))
	if 1 < u(av+-15) {
		goto c
	}
	aw = *I(p.Add(a, v(u(l0))+40))
	if aw&1023 != 1 {
		goto c
	}
	S = c + -4
	ax = i(*H(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 2))))
	T = c + -2
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	U = 16
	V = (ax | ay<<(uint(U)%32)) & -4190209
	*H(p.Add(a, u(S))) = h(V)
	W = V | 131072
	az = i(u(W) >> (uint(U) % 32))
	*B(p.Add(a, u(T))) = b(az)
	f = W
n:
	if l3 == 0 {
		j = f
		goto e
	}
	if u(i(u(f)>>12)&1023) <= u(l3) {
		j = f
		goto e
	}
	y = f&-4190209 | l3<<12
	*H(p.Add(a, base.MemoryEA(m, v(u(c+-4)), 0, 2))) = h(y)
	aG = i(u(y) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+-2)), 0, 1))) = b(aG)
	j = y
e:
	if u(j&4190208) < 3145729 {
		goto o
	}
	aa = j & 12587007
	*H(p.Add(a, base.MemoryEA(m, v(u(c+-4)), 0, 2))) = h(aa)
	aH = i(u(aa) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+-2)), 0, 1))) = b(aH)
o:
	aI = i(*B(p.Add(a, v(u(l2))+5)))
	if aI&1 != 0 {
		goto f
	}
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 21, 1))))
	if u((aJ+-1)&255) < 254 {
		goto f
	}
	ab = *I(p.Add(a, v(u(l0))+44))
	*I(p.Add(a, v(u(l0))+44)) = (ab+1)&1023 | ab&-1024
f:
	return
i:
	ac = Fn9036(m, 4)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4))) = 9706628
	Fn9040(m, ac, 9706744, 3542)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	if r != 0 {
		goto p
	}
	g = 0
	goto b
a:
	return
d:
	if q == l {
		D = k
		goto q
	}
	al = Fn53893(m, l1, q)
	a = m.M
	D = al
q:
	E = D
	goto k
p:
	am = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 2))))
	F = am & 1023
	if F == 0 {
		g = r
		goto b
	}
	G = F
	s = r
r:
	an = Fn9478(m, s)
	a = m.M
	J = s + an + 1
	K = G + -1
	if K != 0 {
		G = K
		s = J
		goto r
	}
	g = J
	goto b
l:
	P = 4194304
	goto m
c:
	X = c + -4
	aA = *I(p.Add(a, v(u(l1))+48))
	aB = Fn53940(m, l2, aA&1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = i(*H(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 2))))
	Y = c + -2
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
	Z = 16
	x = aB<<12&4190208 | (aD|aE<<(uint(Z)%32))&-4190209
	*H(p.Add(a, u(X))) = h(x)
	aF = i(u(x) >> (uint(Z) % 32))
	*B(p.Add(a, u(Y))) = b(aF)
	f = x
	goto n
}
func Fn60301(m *base.Module, l0 int32) {
	a := m.M
	var r, P, k, Q, ap, aq, bk, ar, s, as, at, au, av, aw, ax, bl i
	var bm, ay, az, t, w, aA, aB, R, S, T, aC, U, l, x, n, o i
	var aD, y, e, aE, z, V, aF, bn, A, f, B, aG, bo, aH, W, aI i
	var bp, aJ, X, C, aK, Y, aL, bq, aM, aN, D, aO, br, aP, aQ, Z i
	var aa, bs, aR, bt, ab, ac, ad, aS, aT, aU, aV, aW, c, q, ae, E i
	var af, d, aX, b, aY, bu, aZ, ag, F, a0, ah, ai, aj, g, a1, G i
	var ak, a2, bv, H, h, J, a3, bw, a4, al, a5, bx, a6, am, K, a7 i
	var an, a8, by, a9, ba, L, bb, bz, bc, bd, bA, be, N, O, bf, bg i
	var ao, bB, bh, bC, bi, bj i
	r = 0
g:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 848, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(P+r<<2)), 0, 4)))
	Q = r + 1
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 852, 4)))
	if Q < ap {
		goto h
	}
	ar = Q
	s = 1114112
i:
	if 255 < k {
		ay = P
		az = ap
		goto j
	}
	as = k + 1
	if as < s {
		goto k
	}
	at = as
l:
	au = at + (k ^ -1)
	av = 255 - k
	if u(au) < u(av) {
		goto m
	}
	aw = av
n:
	ax = aw + 1
	if ax == 0 {
		goto o
	}
	base.MemoryFill(m, l0+4+k, i(1), ax)
o:
	if s < 257 {
		r = ar
		goto g
	}
	bl = *I(p.Add(a, v(u(l0))+852))
	bm = *I(p.Add(a, v(u(l0))+848))
	ay = bm
	az = bl
j:
	t = ay
	w = 0
p:
	if az <= w+1 {
		goto q
	}
	aA = w + 2
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(t+4)), 0, 4)))
	if aB <= 128 {
		t = t + 8
		w = aA
		goto p
	}
	R = aA
	S = aB
r:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aC = 128
	if aC < T {
		goto s
	}
	U = aC
t:
	if 2047 < T {
		ad = U
		aS = R
		aT = S
		goto d
	}
	l = l0 + 264
	x = U
	n = R
	o = S
u:
	aD = 2048
	if o < aD {
		goto v
	}
	y = aD
w:
	e = x & 63
	aE = 1
	z = x >> 6
	V = aE << (uint(z) % 32)
	if x+aE != y {
		goto x
	}
	aF = l + e<<2
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	*I(p.Add(a, u(aF))) = i(j(bn) | j(V))
y:
	if o <= 2048 {
		goto z
	}
	aU = 2048
	aV = n
	aW = o
A:
	c = l0 + 520
	q = 2048
	ae = aU
	E = aV
	af = aW
B:
	if q < ae {
		goto C
	}
	d = q
D:
	aX = 65536
	if af < aX {
		goto E
	}
	b = aX
F:
	if b <= d {
		N = q
		O = b
		goto a
	}
	if d&63 == 0 {
		ag = q
		F = d
		goto G
	}
	aY = c + i(u(d)>>4)&252
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 4)))
	*I(p.Add(a, u(aY))) = i(j(bu) | j(i(65537)<<(uint(i(u(d)>>12))%32)))
	aZ = d&-64 + 64
	ag = aZ
	F = aZ
G:
	if b <= F {
		N = ag
		O = b
		goto a
	}
	a0 = b & -64
	if a0 <= F {
		goto e
	}
	ah = 6
	ai = i(u(F) >> (uint(ah) % 32))
	aj = i(u(b) >> (uint(ah) % 32))
	g = ai & 63
	a1 = 1
	G = ai >> (uint(ah) % 32)
	ak = a1 << (uint(G) % 32)
	if ai+a1 != aj {
		goto H
	}
	a2 = c + g<<2
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4)))
	*I(p.Add(a, u(a2))) = i(j(bv) | j(ak))
e:
	if b&63 == 0 {
		N = ag
		O = b
		goto a
	}
	bd = c + i(u(b)>>4)&252
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 4)))
	*I(p.Add(a, u(bd))) = i(j(bA) | j(i(65537)<<(uint(i(u(b)>>12))%32)))
	be = a0 + 64
	N = be
	O = be
a:
	if O == 65536 {
		goto f
	}
	bf = *I(p.Add(a, v(u(l0))+848))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf+E<<2)), 0, 4)))
	ao = E + 1
	bB = *I(p.Add(a, v(u(l0))+852))
	if ao < bB {
		goto I
	}
	bi = ao
	bj = 1114112
J:
	if bg < 65536 {
		q = N
		ae = bg
		E = bi
		af = bj
		goto B
	}
f:
	return
h:
	aq = 2
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(P+Q<<(uint(aq)%32))), 0, 4)))
	ar = r + aq
	s = bk
	goto i
k:
	at = s
	goto l
m:
	aw = au
	goto n
q:
	R = w + 1
	S = 1114112
	goto r
s:
	U = T
	goto t
d:
	if 65535 < u(ad) {
		goto f
	}
	aU = ad
	aV = aS
	aW = aT
	goto A
K:
	ad = Z
	aS = ab
	aT = ac
	goto d
v:
	y = o
	goto w
x:
	A = y & 63
	f = y >> 6
	if z != f {
		goto L
	}
	if u(A) <= u(e) {
		goto b
	}
	B = l + e<<2
	aG = A - e
M:
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	*I(p.Add(a, u(B))) = i(j(bo) | j(V))
	aH = aG + -1
	if aH != 0 {
		B = B + 4
		aG = aH
		goto M
	}
b:
	goto y
L:
	if e == 0 {
		X = z
		goto N
	}
	W = e << 2
O:
	aI = l + W
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	*I(p.Add(a, u(aI))) = i(j(bp) | j(V))
	aJ = W + 4
	if aJ != 256 {
		W = aJ
		goto O
	}
	X = z + 1
N:
	if f <= X {
		goto P
	}
	C = -1
	if f < 32 {
		goto Q
	}
	aK = C
R:
	Y = 0
S:
	aL = l + Y
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	*I(p.Add(a, u(aL))) = bq | C<<(uint(X)%32)&aK
	aM = Y + 4
	if aM != 256 {
		Y = aM
		goto S
	}
P:
	if A == 0 {
		goto b
	}
	if f == 32 {
		goto T
	}
	aN = i(1) << (uint(f) % 32)
U:
	D = l
	aO = A
V:
	br = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	*I(p.Add(a, u(D))) = br | aN
	aP = aO + -1
	if aP != 0 {
		D = D + 4
		aO = aP
		goto V
	}
	goto b
Q:
	aK = i(j(C<<(uint(f)%32)) ^ j(C))
	goto R
T:
	aN = -2147483648
	goto U
z:
	aQ = *I(p.Add(a, v(u(l0))+848))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(aQ+n<<2)), 0, 4)))
	aa = n + 1
	bs = *I(p.Add(a, v(u(l0))+852))
	if aa < bs {
		goto W
	}
	ab = aa
	ac = 1114112
X:
	if Z < 2048 {
		x = Z
		n = ab
		o = ac
		goto u
	}
	goto K
W:
	aR = 2
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(aQ+aa<<(uint(aR)%32))), 0, 4)))
	ab = n + aR
	ac = bt
	goto X
C:
	d = ae
	goto D
E:
	b = af
	goto F
H:
	H = aj & 63
	h = aj >> 6
	if G != h {
		goto Y
	}
	if u(H) <= u(g) {
		goto c
	}
	J = c + g<<2
	a3 = H - g
Z:
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	*I(p.Add(a, u(J))) = i(j(bw) | j(ak))
	a4 = a3 + -1
	if a4 != 0 {
		J = J + 4
		a3 = a4
		goto Z
	}
c:
	goto e
Y:
	if g == 0 {
		am = G
		goto aa
	}
	al = g << 2
ab:
	a5 = c + al
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 4)))
	*I(p.Add(a, u(a5))) = i(j(bx) | j(ak))
	a6 = al + 4
	if a6 != 256 {
		al = a6
		goto ab
	}
	am = G + 1
aa:
	if h <= am {
		goto ac
	}
	K = -1
	if h < 32 {
		goto ad
	}
	a7 = K
ae:
	an = 0
af:
	a8 = c + an
	by = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 4)))
	*I(p.Add(a, u(a8))) = by | K<<(uint(am)%32)&a7
	a9 = an + 4
	if a9 != 256 {
		an = a9
		goto af
	}
ac:
	if H == 0 {
		goto c
	}
	if h == 32 {
		goto ag
	}
	ba = i(1) << (uint(h) % 32)
ah:
	L = c
	bb = H
ai:
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	*I(p.Add(a, u(L))) = bz | ba
	bc = bb + -1
	if bc != 0 {
		L = L + 4
		bb = bc
		goto ai
	}
	goto c
ad:
	a7 = i(j(K<<(uint(h)%32)) ^ j(K))
	goto ae
ag:
	ba = -2147483648
	goto ah
I:
	bh = 2
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bf+ao<<(uint(bh)%32))), 0, 4)))
	bi = E + bh
	bj = bC
	goto J
}
func Fn61882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var as, c, at, au, D, E, k, F, av, aw, ax, G, f, r, H, K i
	var ay, az, L, N, l, O, aA, aB, aC, aD, P, Q, n, R, aE, aF i
	var aG, S, d, s, t, w, T, aH, aI, U, V, o, W, aJ, aK, aL i
	var aM, X, e, x, y, z, Y, aN, aO, Z, aa, q, ab, aP, aQ, aR i
	var ac, g, A, ad, ae, aS, aT, af, h, C, ag, ah i
	var ai, aU, aj, ak, al, aV, am, an, aW, ao, ap, aX, aq, aY, ar j
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 3, 1))))
	if as != 1 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if c == 0 {
		goto a
	}
	if l1 == 0 {
		goto c
	}
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 3, 1))))
	if at != 0 {
		goto d
	}
	au = 0
	D = *I(p.Add(a, base.MemoryEA(m, 0, 18701448, 4)))
	if D == au {
		goto e
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	k = E
f:
	ai = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = ai
	*J(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 8))) = ai
	*J(p.Add(a, base.MemoryEA(m, v(u(k+16)), 0, 8))) = -1
	base.MemoryFill(m, k+24, i(0), i(192))
	F = k + 216
	if u(F) < u(E+D*216) {
		k = F
		goto f
	}
e:
	av = 1
	*B(p.Add(a, v(u(l1))+3)) = b(av)
d:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	ax = 0
	G = *I(p.Add(a, base.MemoryEA(m, 0, 18701448, 4)))
	if G == ax {
		goto g
	}
	f = c
	r = aw
h:
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if aU == 0 {
		goto i
	}
	Fn61867(m, r, f)
	a = m.M
	aj = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 8))) = aj
	*J(p.Add(a, u(f))) = aj
	*J(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 8))) = -1
	base.MemoryFill(m, f+24, i(0), i(192))
i:
	H = 216
	K = f + H
	if u(K) < u(c+G*216) {
		f = K
		r = r + H
		goto h
	}
g:
	return
a:
	return
c:
	if l2 == 0 {
		goto b
	}
	if l3 == 0 {
		goto b
	}
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 3, 1))))
	if ay != 0 {
		goto j
	}
	az = 0
	L = *I(p.Add(a, base.MemoryEA(m, 0, 18701448, 4)))
	if L == az {
		goto k
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	l = N
l:
	ak = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = ak
	*J(p.Add(a, base.MemoryEA(m, v(u(l+8)), 0, 8))) = ak
	*J(p.Add(a, base.MemoryEA(m, v(u(l+16)), 0, 8))) = -1
	base.MemoryFill(m, l+24, i(0), i(192))
	O = l + 216
	if u(O) < u(N+L*216) {
		l = O
		goto l
	}
k:
	aA = 1
	*B(p.Add(a, v(u(l2))+3)) = b(aA)
j:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 3, 1))))
	if aC != 0 {
		goto m
	}
	aD = 0
	P = *I(p.Add(a, base.MemoryEA(m, 0, 18701448, 4)))
	if P == aD {
		goto n
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	n = Q
o:
	al = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = al
	*J(p.Add(a, base.MemoryEA(m, v(u(n+8)), 0, 8))) = al
	*J(p.Add(a, base.MemoryEA(m, v(u(n+16)), 0, 8))) = -1
	base.MemoryFill(m, n+24, i(0), i(192))
	R = n + 216
	if u(R) < u(Q+P*216) {
		n = R
		goto o
	}
n:
	aE = 1
	*B(p.Add(a, v(u(l3))+3)) = b(aE)
m:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	aG = 0
	S = *I(p.Add(a, base.MemoryEA(m, 0, 18701448, 4)))
	if S == aG {
		goto p
	}
	d = c
	s = aB
	t = aF
q:
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	if aV == 0 {
		goto r
	}
	Fn61867(m, s, d)
	a = m.M
	Fn61867(m, t, d)
	a = m.M
	am = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = am
	*J(p.Add(a, u(d))) = am
	*J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8))) = -1
	base.MemoryFill(m, d+24, i(0), i(192))
r:
	w = 216
	T = d + w
	if u(T) < u(c+S*216) {
		d = T
		s = s + w
		t = t + w
		goto q
	}
p:
	return
b:
	if l2 == 0 {
		goto s
	}
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 3, 1))))
	if aH != 0 {
		goto t
	}
	aI = 0
	U = *I(p.Add(a, base.MemoryEA(m, 0, 18701448, 4)))
	if U == aI {
		goto u
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	o = V
v:
	an = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = an
	*J(p.Add(a, base.MemoryEA(m, v(u(o+8)), 0, 8))) = an
	*J(p.Add(a, base.MemoryEA(m, v(u(o+16)), 0, 8))) = -1
	base.MemoryFill(m, o+24, i(0), i(192))
	W = o + 216
	if u(W) < u(V+U*216) {
		o = W
		goto v
	}
u:
	aJ = 1
	*B(p.Add(a, v(u(l2))+3)) = b(aJ)
t:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	aL = 0
	aM = *I(p.Add(a, base.MemoryEA(m, 0, 18695456, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, 0, 18701448, 4)))
	if X == aL {
		goto w
	}
	e = c
	x = aK
	y = aM
x:
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	if aW == 0 {
		goto y
	}
	Fn61867(m, x, e)
	a = m.M
	Fn61867(m, y, e)
	a = m.M
	ao = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 8))) = ao
	*J(p.Add(a, u(e))) = ao
	*J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8))) = -1
	base.MemoryFill(m, e+24, i(0), i(192))
y:
	z = 216
	Y = e + z
	if u(Y) < u(c+X*216) {
		e = Y
		x = x + z
		y = y + z
		goto x
	}
w:
	return
s:
	if l3 == 0 {
		goto z
	}
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 3, 1))))
	if aN != 0 {
		goto A
	}
	aO = 0
	Z = *I(p.Add(a, base.MemoryEA(m, 0, 18701448, 4)))
	if Z == aO {
		goto B
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	q = aa
C:
	ap = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = ap
	*J(p.Add(a, base.MemoryEA(m, v(u(q+8)), 0, 8))) = ap
	*J(p.Add(a, base.MemoryEA(m, v(u(q+16)), 0, 8))) = -1
	base.MemoryFill(m, q+24, i(0), i(192))
	ab = q + 216
	if u(ab) < u(aa+Z*216) {
		q = ab
		goto C
	}
B:
	aP = 1
	*B(p.Add(a, v(u(l3))+3)) = b(aP)
A:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	aR = 0
	ac = *I(p.Add(a, base.MemoryEA(m, 0, 18701448, 4)))
	if ac == aR {
		goto D
	}
	g = c
	A = aQ
E:
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	if aX == 0 {
		goto F
	}
	Fn61867(m, A, g)
	a = m.M
	aq = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 8))) = aq
	*J(p.Add(a, u(g))) = aq
	*J(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 8))) = -1
	base.MemoryFill(m, g+24, i(0), i(192))
F:
	ad = 216
	ae = g + ad
	if u(ae) < u(c+ac*216) {
		g = ae
		A = A + ad
		goto E
	}
D:
	return
z:
	aS = 0
	aT = *I(p.Add(a, base.MemoryEA(m, 0, 18695456, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, 0, 18701448, 4)))
	if af == aS {
		goto G
	}
	h = c
	C = aT
H:
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	if aY == 0 {
		goto I
	}
	Fn61867(m, C, h)
	a = m.M
	ar = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(h+8)), 0, 8))) = ar
	*J(p.Add(a, u(h))) = ar
	*J(p.Add(a, base.MemoryEA(m, v(u(h+16)), 0, 8))) = -1
	base.MemoryFill(m, h+24, i(0), i(192))
I:
	ag = 216
	ah = h + ag
	if u(ah) < u(c+af*216) {
		h = ah
		C = C + ag
		goto H
	}
G:
	goto a
	goto a
}
func Fn64459(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ae, h, D, E, e, F, G, af, ag, ah, ai, aj, ak, k, al, am i
	var an, ao, ap, g, J, K, s, aq, t, ar, L, N, w, as, at, au i
	var av, aw, ax, ay, O, x, y, P, Q, c, l, q, az, aA, aB, aC i
	var R, S, z, T, U, V, W, aD, n, X, aE, o, aF, aG, aH, aI i
	var aJ, f, d, aK, Y, Z, aL, aM, aa, ab, A, r, ac, C, aN i
	var ad j
	_ = as
	ae = m.G0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if D != E {
		goto i
	}
	s = 4
j:
	aq = *I(p.Add(a, u(l0)))
	t = Fn64460(m, aq, s)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = s
	*I(p.Add(a, v(u(l0))+8)) = t
	O = 0
	*B(p.Add(a, v(u(l0))+4)) = b(O)
	x = *I(p.Add(a, u(l1)))
	y = *I(p.Add(a, v(u(l1))+4))
	if x == y {
		C = O
		goto d
	}
	P = 4
	Q = t + P
	c = x
	l = Q
	q = Q + (y-x)>>(uint(P)%32)*12
l:
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if az != 1 {
		goto m
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+aA)), 0, 1))))
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+2)), 0, 1))))
	R = aB & aC & 255
	S = 0
	z = base.B2i32(R != S)
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+3)), 0, 1))))
	if T == S {
		W = z
		goto e
	}
	if R == 0 {
		n = z
		X = T
		goto f
	}
	ab = z
n:
	A = ab
	r = 0
g:
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(A)
	*I(p.Add(a, base.MemoryEA(m, v(u(l+8)), 0, 4))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(l+4)), 0, 4))) = r
	ac = c + 16
	if ac != y {
		c = ac
		l = l + 12
		q = q + r
		goto l
	}
	C = 0
d:
	return C
h:
	Fn52199(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	e = D
	F = 4
o:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+3)), 0, 1))))
	if G != 0 {
		goto p
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(e+4)), 0, 4)))
	g = af
b:
	J = F + g + 12
	K = e + 16
	if K != E {
		e = K
		F = J
		goto o
	}
	s = J
	goto j
p:
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if ag != 1 {
		goto q
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 4)))
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+ah)), 0, 1))))
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+2)), 0, 1))))
	if ai&aj != 0 {
		g = 0
		goto b
	}
q:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(e+4)), 0, 4)))
	k = h + ak
	switch G + -1 {
	case 0:
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	default:
		goto h
	}
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	g = ap
	goto b
t:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	g = ao
	goto b
s:
	am = i(*H(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 2))))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 2, 1))))
	g = am | an<<16
	goto b
r:
	al = i(*H(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 2))))
	g = al
	goto b
k:
	L = i(m.ExcTag)
	ad = j(m.ExcVals[0])
	m.ExcPending = 0
	if L == 0 {
		goto u
	}
	m.ExcPending = 1
a:
	return 0
u:
	N = i(ad)
	m.G0 = ae
	w = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4))) = 11578028
	*I(p.Add(a, u(w))) = 0
	as = Fn9026(m, N)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	if au != 1 {
		goto v
	}
	av = Fn9042(m, N)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	Fn9043(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	C = ax
	goto d
v:
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(ad)
		m.ExcPending = 1
	}
	goto a
c:
	if d == 0 {
		ab = f
		goto n
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	Y = h + aK
	Z = 1
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+Z)), 0, 1))))
	if aL != Z {
		aa = Y
		goto w
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	aa = aM
w:
	if d == 0 {
		A = f
		r = d
		goto g
	}
	base.MemoryCopy(m, q, aa, d)
	A = f
	r = d
	goto g
f:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	o = h + aE
	switch X + -1 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	default:
		goto h
	}
e:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	f = W
	d = aD
	goto c
m:
	U = 0
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+3)), 0, 1))))
	if V != 0 {
		n = U
		X = V
		goto f
	}
	W = U
	goto e
x:
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	f = n
	d = aJ
	goto c
A:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	f = n
	d = aI
	goto c
z:
	aG = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))))
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 2, 1))))
	f = n
	d = aG | aH<<16
	goto c
y:
	aF = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))))
	f = n
	d = aF
	goto c
}
func Fn65063(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var s, b, t, w, e, x, y, z, A, n, B, C, D, E, o, F i
	var G, H, q, K, f, L, h, N, O, P, c, r, Q, R, S, T i
	var g, U, k, V, W, X, d, Y, Z, aa, l i
	var ab, ac, ad, ae j
	s = m.G0
	b = s - 464
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = l2
	*I(p.Add(a, v(u(b))+48)) = l1
	*I(p.Add(a, v(u(b))+44)) = l4
	*I(p.Add(a, v(u(b))+40)) = l3
	ab = *J(p.Add(a, v(u(b))+48))
	*J(p.Add(a, v(u(b))+16)) = ab
	ac = *J(p.Add(a, v(u(b))+40))
	*J(p.Add(a, v(u(b))+8)) = ac
	Fn22975(m, b+56, b+16, b+8)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+36)) = 9916788
	*I(p.Add(a, v(u(b))+32)) = 12058
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	e = 0
	x = Fn22968(m, b+56, w, b+24, e, e, e, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	E = *I(p.Add(a, v(u(b))+36))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	if o == 0 {
		goto e
	}
	F = *I(p.Add(a, v(u(b))+24))
	m.T0[o].(func(*base.Module, i))(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto f
	}
e:
	q = 1
	if x != 0 {
		l = q
		goto c
	}
	K = *I(p.Add(a, v(u(l0))+12))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 12, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	h = *I(p.Add(a, v(u(f))+4))
	if u(L-h) < 432 {
		goto g
	}
	*I(p.Add(a, v(u(f))+4)) = h + 432
	c = h
h:
	if c == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = l6
	*I(p.Add(a, v(u(c))+4)) = l5
	*I(p.Add(a, u(c))) = 10274300
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = r
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 8))) = ae
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 4))) = Q
	switch r {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	default:
	}
b:
	S = m.G1
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S+380)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	k = *I(p.Add(a, v(u(g))+4))
	if u(U-k) < 8 {
		goto m
	}
	*I(p.Add(a, v(u(g))+4)) = k + 8
	d = k
n:
	if d != 0 {
		goto o
	}
	Y = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = 0
	l = q
c:
	m.G0 = b + 464
	return l
a:
	return 0
d:
	z = i(m.ExcTag)
	ad = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if n == 0 {
		goto p
	}
	B = *I(p.Add(a, v(u(b))+24))
	m.T0[n].(func(*base.Module, i))(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto q
	}
p:
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(ad)
		m.ExcPending = 1
	}
	goto a
q:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	N = Fn52150(m, f, 432)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		c = N
		goto h
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	base.MemoryCopy(m, c+40, b+72, i(392))
	goto b
k:
	base.MemoryCopy(m, c+40, b+72, i(200))
	goto b
j:
	base.MemoryCopy(m, c+40, b+72, i(228))
	goto b
i:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = R
	goto b
m:
	V = Fn52150(m, g, 8)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		d = V
		goto n
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = c
	Z = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4))) = d
	aa = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+8)) = aa + 1
	l = 0
	goto c
}
func Fn65786(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b7, eA, O, aU, b8, b9, ca, o, eB, aV, aW, cb, aX, cc, aY, eC i
	var eD, cd, ce, A, aZ, q, l, a0, a1, cf, a2, eE, cg, eF, ch, ci i
	var cj, a3, a4, eG, a5, a6, ck, cl, a7, cm, cn, a8, e, co, c, cp i
	var a9, cq, cr, ba, bb, cs, d, ct, n, cu, cv, cw, cx, cy, ac, bc i
	var bd, P, ad, ae, af, be, ag, eH, cz, bf, cA, Q, ah, eI, cB, cC i
	var R, bg, ai, cD, cE, cF, cG, cH, bh, aj, C, ak, cI, al, eJ, eK i
	var eL, s, D, cJ, am, bi, eM, eN, an, ao, bj, cK, ap, eO, cL, cM i
	var aq, S, cN, bk, V, cO, bl, bm, bn, W, cP, ar, eP, cQ, bo, cR i
	var cS, eQ, eR, as, bp, cT, cU, cV, eS, bq, cW, at, cX, br, eT, eU i
	var cY, eV, au, av, bs, cZ, c0, eW, t, r, bt, bu, f, c1, c2, bv i
	var c3, c4, E, c5, F, c6, aw, eX, c7, c8, X, ax, bw, bx, c9, da i
	var eY, eZ, ay, db, dc, dd, e0, de, by, Y, df, dg, bz, dh, di, az i
	var dj, dk, dl, aA, aB, bA, bB, dm, dn, do, aC, bC, dp, e1, e2, dq i
	var aD, e3, aE, dr, ds, e4, e5, dt, du, dv, dw, dx, bD, w, G, bE i
	var aF, dy, bF, dz, bG, Z, aG, e6, bH, k, x, dA, aa, dB, K, aH i
	var e7, dC, dD, dE, bI, e8, aI, e9, dF, dG, fa, dH, bJ, fb, dI, fc i
	var fd, dJ, dK, L, fe, bK, aJ, dL, dM, dN, bL, dO, dP, ff, dQ, dR i
	var dS, dT, fg, fh, dU, aK, bM, aL, aM, bN, aN, dV, dW, dX, aO, ab i
	var aP, bO, bP, dY, fi, bQ, dZ, fj, fk, d0, fl, fm, d1, bR, d2, fn i
	var fo, bS, fp, d3, d4, bT, bU, d5, bV, d6, d7, aQ, d8, d9, ea, eb i
	var bW, bX, ec, ed, ee, bY, ef, bZ, eg, eh, b0, ei, b1, ej, ek, el i
	var em, b2, y, en, N, eo, ep, eq, fq, b3, b4, b5, er, fr, fs, ft i
	var es, g i
	var fu, z, et, aR, fv, b6, eu, fw, aS, ev, fx, ew, ex, ey, ez, aT j
	_, _ = eI, eP
	b7 = 0
	eA = m.G0
	O = eA - 16
	m.G0 = O
	aU = (b7 - l5) & 3
	b8 = l6 - aU
	if u(l6) < u(b8) {
		goto o
	}
	b9 = b8
p:
	if u(b9) < 748 {
		goto e
	}
	if u(l3) <= 255 {
		goto q
	}
	g = -46
a:
	m.G0 = O + 16
	return g
e:
	g = -1
	goto a
o:
	b9 = b7
	goto p
q:
	ca = l5 + aU
	if u(l6) < u(aU) {
		goto r
	}
	o = ca
s:
	eB = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 480, 1))) = b(eB)
	if u(l4+1) < 2 {
		goto t
	}
	aV = l4
	aW = o + 481
u:
	*B(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 1))) = b(aV)
	cb = aV + -1
	if cb != 0 {
		aV = cb
		aW = aW + 1
		goto u
	}
t:
	if l3 == 0 {
		goto v
	}
	aX = l2 + 4
	cc = l3
	aY = ca + 493
w:
	eC = i(*B(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 1))))
	eD = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+480+eC)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 1))) = b(eD)
	cd = cc + -1
	if cd != 0 {
		aX = aX + 4
		cc = cd
		aY = aY + 1
		goto w
	}
v:
	if l1 == 0 {
		g = -70
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4))) = 12
	ce = (0 - o) & 3
	if ce != 0 {
		goto e
	}
	A = o + 493
	aZ = l0 + 1
	if u(l3) < 2 {
		goto b
	}
	q = o + ce
	l = q + 400
	a0 = O + 12
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
	cf = a1<<2 + 4
	if cf == 0 {
		goto x
	}
	base.MemoryFill(m, l, i(0), cf)
x:
	if l3 == 0 {
		goto y
	}
	a2 = A
z:
	eE = i(*B(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 1))))
	cg = l + eE<<2
	eF = *I(p.Add(a, base.MemoryEA(m, v(u(cg)), 0, 4)))
	ch = 1
	*I(p.Add(a, u(cg))) = eF + ch
	ci = a2 + ch
	if u(ci) < u(A+l3) {
		a2 = ci
		goto z
	}
	cj = a1 + 1
	a3 = l + a1<<2
A:
	a4 = cj + -1
	eG = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	if eG == 0 {
		cj = a4
		a3 = a3 + -4
		goto A
	}
	*I(p.Add(a, u(a0))) = a4
	a5 = l
	a6 = 0
	ck = -1
B:
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 4)))
	if u(a6) < u(cl) {
		goto C
	}
	a7 = a6
D:
	cm = ck + 1
	if a4 != cm {
		a5 = a5 + 4
		a6 = a7
		ck = cm
		goto B
	}
	a8 = a7
E:
	if a8 == l3 {
		goto b
	}
	if a8 == 1 {
		goto b
	}
	e = q + 452
	co = 32 - base.I32_clz(l3)
	c = *I(p.Add(a, v(u(O))+12))
	cp = 33 - base.I32_clz(c)
	if u(co) < u(cp) {
		goto F
	}
	a9 = cp
G:
	cq = 29 - base.I32_clz(l3+-1)
	cr = 6
	if u(cq) < u(cr) {
		goto H
	}
	ba = cr
I:
	if u(ba) < u(a9) {
		goto J
	}
	bb = ba
K:
	cs = 5
	if u(cs) < u(bb) {
		goto L
	}
	d = cs
M:
	ct = -1
	if d != 0 {
		goto N
	}
	n = 11
O:
	if u(n) < 5 {
		au = ct
		goto d
	}
	if u(n) <= 12 {
		goto P
	}
	av = -44
g:
	if 4294967176 < u(av) {
		g = av
		goto a
	}
	bs = l1 + -1
	if u(d) <= 12 {
		goto Q
	}
	t = -44
h:
	if u(t) <= 4294967176 {
		goto R
	}
	g = t
	goto a
r:
	o = 0
	goto s
b:
	if 128 < u(l3) {
		goto e
	}
	eo = 1
	ep = i(u(l3+eo) >> (uint(eo) % 32))
	if u(l1) <= u(ep) {
		g = -70
		goto a
	}
	eq = ep + 1
	fq = l3 + 127
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(fq)
	b3 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(A+l3)), 0, 1))) = b(b3)
	if l3 == b3 {
		g = eq
		goto a
	}
	b4 = b3
	b5 = aZ
S:
	er = o + b4
	fr = i(*B(p.Add(a, base.MemoryEA(m, v(u(er+493)), 0, 1))))
	fs = i(*B(p.Add(a, base.MemoryEA(m, v(u(er+494)), 0, 1))))
	ft = fr<<4 + fs
	*B(p.Add(a, base.MemoryEA(m, v(u(b5)), 0, 1))) = b(ft)
	es = b4 + 2
	if u(es) < u(l3) {
		b4 = es
		b5 = b5 + 1
		goto S
	}
	g = eq
	goto a
y:
	cn = 0
	*I(p.Add(a, u(a0))) = cn
	a8 = cn
	goto E
C:
	a7 = cl
	goto D
F:
	a9 = co
	goto G
H:
	ba = cq
	goto I
J:
	bb = a9
	goto K
L:
	d = bb
	goto M
d:
	av = au
	goto g
N:
	n = d
	goto O
P:
	cu = 32 - base.I32_clz(l3)
	cv = 33 - base.I32_clz(c)
	if u(cu) < u(cv) {
		goto T
	}
	cw = cv
U:
	if u(n) < u(cw) {
		au = ct
		goto d
	}
	cx = 1
	cy = i(u(l3) >> (uint(n) % 32))
	fu = base.I64_div_u_s(j(4611686018427387904), base.I64_extend_i32_u(l3))
	z = base.I64_extend_i32_u(62 - n)
	ac = 0
	bc = i(1) << (uint(n) % 32)
	bd = l
	P = e
	ad = bc
	ae = ac
	af = ac
	be = ac
V:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 4)))
	if ag == l3 {
		au = ac
		goto d
	}
	if ag != 0 {
		goto W
	}
	eH = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 2))) = h(eH)
	R = ad
	bg = ae
	ai = af
i:
	cD = be + 1
	if u(cD) <= u(c) {
		bd = bd + 4
		P = P + 2
		ad = R
		ae = bg
		af = ai
		be = cD
		goto V
	}
	cE = 1
	cF = e + ai<<(uint(cE)%32)
	cG = i(*T(p.Add(a, base.MemoryEA(m, v(u(cF)), 0, 2))))
	if 0-R < cG>>(uint(cE)%32) {
		goto X
	}
	cH = i(u(l3*3) >> (uint(n+1) % 32))
	bh = l
	aj = l3
	C = e
	ak = 0
	cI = -1
Y:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 4)))
	if al != 0 {
		goto Z
	}
	eJ = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 2))) = h(eJ)
	s = aj
	D = ak
j:
	cJ = cI + 1
	if c != cJ {
		bh = bh + 4
		aj = s
		C = C + 2
		ak = D
		cI = cJ
		goto Y
	}
	am = bc - D
	if am == 0 {
		goto c
	}
	bi = c + 1
	eM = base.I32_div_u_s(s, am)
	if u(eM) <= u(cH) {
		bk = s
		V = am
		cO = D
		goto aa
	}
	eN = base.I32_div_u_s(s*3, am<<1)
	an = e
	ao = s
	bj = l
	cK = bi
	ap = D
ab:
	eO = i(*H(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 2))))
	if eO != 65534 {
		aq = ao
		S = ap
		goto k
	}
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 4)))
	if u(eN) < u(cL) {
		aq = ao
		S = ap
		goto k
	}
	cM = 1
	*H(p.Add(a, u(an))) = h(cM)
	aq = ao - cL
	S = ap + cM
k:
	cN = cK + -1
	if cN != 0 {
		an = an + 2
		ao = aq
		bj = bj + 4
		cK = cN
		ap = S
		goto ab
	}
	bk = aq
	V = bc - S
	cO = S
aa:
	if cO != bi {
		goto ac
	}
	bl = 0
	bm = bl
	bn = l
	W = bl
	cP = bl
ad:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 4)))
	eP = base.B2i32(u(W) < u(ar))
	if u(W) < u(ar) {
		goto ae
	}
	cQ = W
af:
	if u(W) < u(ar) {
		goto ag
	}
	bo = cP
ah:
	cR = bm + 1
	if bi != cR {
		bm = cR
		bn = bn + 4
		W = cQ
		cP = bo
		goto ad
	}
	cS = e + bo<<1
	eQ = i(*H(p.Add(a, base.MemoryEA(m, v(u(cS)), 0, 2))))
	eR = eQ + V
	*H(p.Add(a, u(cS))) = h(eR)
c:
	au = n
	goto d
T:
	cw = cu
	goto U
W:
	if !(u(cy) < u(ag)) {
		*H(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 2))) = h(cx)
		R = ad + -1
		bg = ae
		ai = af
		goto i
	}
	et = fu * base.I64_extend_i32_u(ag)
	aR = j(v(et) >> (uint(z) % 64))
	if v(aR) <= 7 {
		goto ai
	}
	bf = base.I32_wrap_i64(aR)
aj:
	*H(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 2))) = h(bf)
	cA = 65535
	Q = bf & cA
	ah = ae & cA
	eI = base.B2i32(u(ah) < u(Q))
	if u(ah) < u(Q) {
		goto ak
	}
	cB = ah
al:
	if u(ah) < u(Q) {
		goto am
	}
	cC = af
an:
	R = ad - Q
	bg = cB
	ai = cC
	goto i
ai:
	cz = base.I32_wrap_i64(aR)
	fv = j(*U(p.Add(a, base.MemoryEA(m, v(u(cz<<2)), 14726016, 4))))
	bf = base.B2i32(v(fv<<(uint(z+-20)%64)) < v(et-aR<<(uint(z)%64))) + cz
	goto aj
ak:
	cB = Q
	goto al
am:
	cC = be
	goto an
X:
	eV = cG + R
	*H(p.Add(a, u(cF))) = h(eV)
	goto c
Z:
	if u(cy) < u(al) {
		goto ao
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 2))) = h(cx)
ap:
	s = aj - al
	D = ak + 1
	goto j
ao:
	if !(u(cH) < u(al)) {
		eK = 1
		*H(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 2))) = h(eK)
		goto ap
	}
	eL = 65534
	*H(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 2))) = h(eL)
	s = aj
	D = ak
	goto j
ac:
	if bk != 0 {
		goto aq
	}
	if V == 0 {
		goto c
	}
	as = 0
	bp = V
ar:
	cT = 1
	cU = e + as<<(uint(cT)%32)
	cV = i(*T(p.Add(a, base.MemoryEA(m, v(u(cU)), 0, 2))))
	if cV < cT {
		bq = bp
		goto as
	}
	eS = cV + 1
	*H(p.Add(a, u(cU))) = h(eS)
	bq = bp + -1
as:
	if as == c {
		goto at
	}
	cW = as + 1
au:
	if bq != 0 {
		as = cW
		bp = bq
		goto ar
	}
	goto c
ae:
	cQ = ar
	goto af
ag:
	bo = bm
	goto ah
aq:
	b6 = -1
	eu = b6<<(uint(z+b6)%64) ^ b6
	fw = base.I64_div_u_s(base.I64_extend_i32_u(V)<<(uint(z)%64)+eu, base.I64_extend_i32_u(bk))
	at = e
	cX = 0
	br = l
	aS = eu
av:
	eT = i(*H(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 2))))
	if eT != 65534 {
		ey = aS
		goto l
	}
	ev = j(v(aS) >> (uint(z) % 64))
	fx = j(*U(p.Add(a, base.MemoryEA(m, v(u(br)), 0, 4))))
	ew = fw*fx + aS
	ex = j(v(ew) >> (uint(z) % 64))
	if ev != ex {
		goto aw
	}
	av = -1
	goto g
at:
	cW = 0
	goto au
l:
	cY = cX + 1
	if u(cY) <= u(c) {
		at = at + 2
		cX = cY
		br = br + 4
		aS = ey
		goto av
	}
	goto c
aw:
	eU = base.I32_wrap_i64(ex) - base.I32_wrap_i64(ev)
	*H(p.Add(a, u(at))) = h(eU)
	ey = ew
	goto l
R:
	r = q + 236
	ez = 1
	bt = c + 2
	if v((ez<<(uint(base.I64_extend_i32_u(d))%64)+base.I64_extend_i32_u(bt))<<(uint(ez)%64)&-4+8) <= v(base.I64_extend_i32_u(i(164))) {
		goto ax
	}
	bG = -44
ay:
	if 4294967176 < u(bG) {
		g = bG
		goto a
	}
	Z = aZ + t
	aG = bs - t
	e6 = base.B2i32(u(l3+i(u(l3)>>7)+8) <= u(aG))
	bH = 0
	if u(l3) < 3 {
		y = bH
		goto f
	}
	if u(aG) < 5 {
		y = bH
		goto f
	}
	k = Z + aG + -4
	x = q + 4
	dA = 1
	aa = i(*H(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 2))))
	if aa != 0 {
		goto az
	}
	dB = dA
aA:
	K = x + dB<<2
	aH = A + l3
	e7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aH+-1)), 0, 1))))
	dC = K + e7<<3
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(dC)), 4, 4)))
	dE = dD + 32768
	bI = 1
	e8 = *I(p.Add(a, u(dC)))
	aI = i(*H(p.Add(a, base.MemoryEA(m, v(u(x+(dE&-65536-dD)>>(uint(i(u(dE)>>16))%32)<<(uint(bI)%32)+e8<<(uint(bI)%32))), 0, 2))))
	if l3&bI == 0 {
		goto aB
	}
	e9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aH+-2)), 0, 1))))
	dF = 3
	dG = K + e9<<(uint(dF)%32)
	fa = *I(p.Add(a, base.MemoryEA(m, v(u(dG)), 0, 4)))
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(dG)), 4, 4)))
	bJ = aH + -3
	fb = i(*B(p.Add(a, base.MemoryEA(m, v(u(bJ)), 0, 1))))
	dI = K + fb<<(uint(dF)%32)
	fc = *I(p.Add(a, base.MemoryEA(m, v(u(dI)), 0, 4)))
	fd = *I(p.Add(a, base.MemoryEA(m, v(u(dI)), 4, 4)))
	dJ = fd + aI
	dK = 16
	L = i(u(dJ) >> (uint(dK) % 32))
	fe = *I(p.Add(a, base.MemoryEA(m, v(u(L<<2)), 14726048, 4)))
	bK = fe & aI
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4))) = bK
	aJ = 1
	dL = i(*H(p.Add(a, base.MemoryEA(m, v(u(x+i(u(aI)>>(uint(L)%32))<<(uint(aJ)%32)+fc<<(uint(aJ)%32))), 0, 2))))
	dM = dH + 32768
	dN = i(*H(p.Add(a, base.MemoryEA(m, v(u(x+(dM&-65536-dH)>>(uint(i(u(dM)>>(uint(dK)%32)))%32)<<(uint(aJ)%32)+fa<<(uint(aJ)%32))), 0, 2))))
	bL = Z + i(u(dJ)>>19)
	if e6 == 0 {
		goto aC
	}
	aK = bJ
	bM = dN
	aL = bL
	aM = L & 7
	bN = dL
	aN = i(u(bK) >> (uint(L&65528) % 32))
m:
	dV = 65535
	dW = bN & dV
	dX = bM & dV
	if u(aK) <= u(A) {
		ea = dW
		eb = dX
		bW = aL
		bX = aM
		ec = aN
		goto aD
	}
	aO = dW
	ab = aK + -2
	aP = dX
	bO = aL
	bP = aM
	dY = aN
aE:
	fi = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab+1)), 0, 1))))
	bQ = 3
	dZ = K + fi<<(uint(bQ)%32)
	fj = *I(p.Add(a, base.MemoryEA(m, v(u(dZ)), 0, 4)))
	fk = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))))
	d0 = K + fk<<(uint(bQ)%32)
	fl = *I(p.Add(a, base.MemoryEA(m, v(u(d0)), 0, 4)))
	fm = *I(p.Add(a, base.MemoryEA(m, v(u(dZ)), 4, 4)))
	d1 = 16
	bR = i(u(fm+aP) >> (uint(d1) % 32))
	d2 = 2
	fn = *I(p.Add(a, base.MemoryEA(m, v(u(bR<<(uint(d2)%32))), 14726048, 4)))
	fo = *I(p.Add(a, base.MemoryEA(m, v(u(d0)), 4, 4)))
	bS = i(u(fo+aO) >> (uint(d1) % 32))
	fp = *I(p.Add(a, base.MemoryEA(m, v(u(bS<<(uint(d2)%32))), 14726048, 4)))
	d3 = bR + bP
	d4 = i(j(i(j(fn&aP<<(uint(bP)%32))|j(dY))) | j(fp&aO<<(uint(d3)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bO)), 0, 4))) = d4
	bT = bS + d3
	bU = bO + i(u(bT)>>(uint(bQ)%32))
	if u(k) < u(bU) {
		goto aF
	}
	d5 = bU
aG:
	if u(l3+i(u(l3)>>7)+8) <= u(aG) {
		goto aH
	}
	bV = d5
aI:
	d6 = i(u(d4) >> (uint(bT&-8) % 32))
	d7 = bT & 7
	aQ = 1
	d8 = i(*H(p.Add(a, base.MemoryEA(m, v(u(x+i(u(aO)>>(uint(bS)%32))<<(uint(aQ)%32)+fl<<(uint(aQ)%32))), 0, 2))))
	d9 = i(*H(p.Add(a, base.MemoryEA(m, v(u(x+i(u(aP)>>(uint(bR)%32))<<(uint(aQ)%32)+fj<<(uint(aQ)%32))), 0, 2))))
	if u(A) < u(ab) {
		aO = d8
		ab = ab + -2
		aP = d9
		bO = bV
		bP = d7
		dY = d6
		goto aE
	}
	ea = d8
	eb = d9
	bW = bV
	bX = d7
	ec = d6
aD:
	ed = *I(p.Add(a, base.MemoryEA(m, v(u(aa<<2)), 14726048, 4)))
	ee = i(j(ed&eb<<(uint(bX)%32)) | j(ec))
	*I(p.Add(a, base.MemoryEA(m, v(u(bW)), 0, 4))) = ee
	bY = bX + aa
	ef = bW + i(u(bY)>>3)
	if u(k) < u(ef) {
		goto aJ
	}
	bZ = ef
aK:
	eg = bY & 7
	eh = i(j(i(u(ee)>>(uint(bY&131064)%32))) | j(ed&ea<<(uint(eg)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 0, 4))) = eh
	b0 = eg + aa
	ei = bZ + i(u(b0)>>3)
	if u(k) < u(ei) {
		goto aL
	}
	b1 = ei
aM:
	ej = 1
	ek = b0 & 7
	*I(p.Add(a, base.MemoryEA(m, v(u(b1)), 0, 4))) = i(j(i(u(eh)>>(uint(b0&131064)%32))) | j(ej<<(uint(ek)%32)))
	el = ek + ej
	em = b1 + i(u(el)>>3)
	if u(k) < u(em) {
		goto aN
	}
	b2 = em
aO:
	if u(k) <= u(b2) {
		y = bH
		goto f
	}
	y = base.B2i32(el&7 != 0) - Z + b2
f:
	if u(y) < 4294967177 {
		goto aP
	}
	g = y
	goto a
Q:
	if !(5 <= u(d)) {
		t = -1
		goto h
	}
	cZ = 3
	if c != 0 {
		goto aQ
	}
	c0 = 512
aR:
	eW = Fn65805(m, aZ, bs, e, c, d, base.B2i32(u(c0) <= u(bs)))
	a = m.M
	t = eW
	goto h
aQ:
	c0 = i(u((c+1)*d+6)>>(uint(cZ)%32)) + cZ
	goto aR
ax:
	bu = 1
	f = bu << (uint(d) % 32)
	c1 = 3
	c2 = i(u(f) >> (uint(bu) % 32))
	bv = i(u(f)>>(uint(c1)%32)) + c2 + c1
	c3 = q + 4
	if d != 0 {
		goto aS
	}
	c4 = bu
aT:
	E = i(j(f) + j(i(-1)))
	c5 = 1
	F = r + c<<(uint(c5)%32) + 4
	*H(p.Add(a, base.MemoryEA(m, v(u(q)), 2, 2))) = h(c)
	*H(p.Add(a, u(q))) = h(d)
	c6 = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 2))) = h(c6)
	aw = c + c5
	if aw != 0 {
		goto aU
	}
	eX = i(j(f) + j(i(1)))
	*H(p.Add(a, u(r))) = h(eX)
aV:
	dn = 1
	do = 0
	aC = do
	bC = do
aW:
	dp = r + i(j(f)+j(c<<(uint(dn)%32))) + bC
	e1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(dp+4)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(F+aC&E)), 0, 1))) = b(e1)
	e2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(dp+5)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(F+(aC+bv)&E)), 0, 1))) = b(e2)
	dq = bC + 2
	if u(dq) < u(f) {
		aC = (aC + bv<<(uint(dn)%32)) & E
		bC = dq
		goto aW
	}
aX:
	aD = 0
aY:
	e3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(F+aD)), 0, 1))))
	aE = 1
	dr = r + e3<<(uint(aE)%32)
	ds = i(*H(p.Add(a, base.MemoryEA(m, v(u(dr)), 0, 2))))
	e4 = ds + aE
	*H(p.Add(a, u(dr))) = h(e4)
	e5 = i(j(f) + j(aD))
	*H(p.Add(a, base.MemoryEA(m, v(u(c3+ds<<(uint(aE)%32))), 0, 2))) = h(e5)
	dt = aD + aE
	if f != dt {
		aD = dt
		goto aY
	}
	du = 1
	if u(du) < u(aw) {
		goto aZ
	}
	dv = du
a0:
	dw = d<<16 - f
	dx = dv
	bD = e
	w = c3 + c4<<2
	G = 0
a1:
	bE = i(*H(p.Add(a, base.MemoryEA(m, v(u(bD)), 0, 2))))
	switch bE {
	case 0:
		goto a2
	case 1:
		goto a3
	default:
	}
	if bE != 65535 {
		goto a4
	}
a3:
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = G + -1
	*I(p.Add(a, base.MemoryEA(m, v(u(w+4)), 0, 4))) = dw
	bF = G + 1
n:
	dz = dx + -1
	if dz != 0 {
		dx = dz
		bD = bD + 2
		w = w + 8
		G = bF
		goto a1
	}
	bG = 0
	goto ay
aS:
	c4 = c2
	goto aT
aU:
	c7 = 2
	if u(c7) < u(bt) {
		goto a5
	}
	c8 = c7
a6:
	X = r
	ax = E
	bw = c6
	bx = e
a7:
	c9 = i(*H(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 2))))
	da = i(*H(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 2))))
	if da != 65535 {
		goto a8
	}
	eY = c9 + 1
	*H(p.Add(a, base.MemoryEA(m, v(u(X+2)), 0, 2))) = h(eY)
	*B(p.Add(a, base.MemoryEA(m, v(u(F+ax)), 0, 1))) = b(bw)
	ay = ax + -1
a9:
	db = 2
	dc = bw + 1
	if c8+-1 != dc {
		X = X + db
		ax = ay
		bw = dc
		bx = bx + db
		goto a7
	}
	dd = 1
	e0 = i(j(f) + j(dd))
	*H(p.Add(a, base.MemoryEA(m, v(u(r+aw<<(uint(dd)%32))), 0, 2))) = h(e0)
	if ay == E {
		goto ba
	}
	de = 0
	by = de
	Y = de
bb:
	df = 1
	dg = i(*T(p.Add(a, base.MemoryEA(m, v(u(e+Y<<(uint(df)%32))), 0, 2))))
	if dg < df {
		dk = by
		goto bc
	}
	bz = by
	dh = 0
bd:
	*B(p.Add(a, base.MemoryEA(m, v(u(F+bz)), 0, 1))) = b(Y)
	di = bz
be:
	az = (di + bv) & E
	if u(ay) < u(az) {
		di = az
		goto be
	}
	dj = dh + 1
	if dj != dg {
		bz = az
		dh = dj
		goto bd
	}
	dk = az
bc:
	if base.B2i32(Y == c) == 0 {
		by = dk
		Y = Y + 1
		goto bb
	}
	goto aX
a5:
	c8 = bt
	goto a6
a8:
	eZ = c9 + da
	*H(p.Add(a, base.MemoryEA(m, v(u(X+2)), 0, 2))) = h(eZ)
	ay = ax
	goto a9
ba:
	dl = 0
	aA = dl
	aB = dl
	aT = 0
bf:
	*J(p.Add(a, base.MemoryEA(m, v(u(i(j(F)+j(f))+aB)), 0, 8))) = aT
	bA = i(*T(p.Add(a, base.MemoryEA(m, v(u(e+aA<<1)), 0, 2))))
	if bA < 9 {
		goto bg
	}
	bB = 8
bh:
	*J(p.Add(a, base.MemoryEA(m, v(u(r+i(j(f)+j(c<<1))+aB+bB+4)), 0, 8))) = aT
	dm = bB + 8
	if dm < bA {
		bB = dm
		goto bh
	}
bg:
	if base.B2i32(aA == c) == 0 {
		aA = aA + 1
		aB = aB + bA
		aT = aT + 72340172838076673
		goto bf
	}
	goto aV
aZ:
	dv = aw
	goto a0
a4:
	aF = base.I32_extend16_s(bE)
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = G - aF
	dy = d + -31 + base.I32_clz(aF+-1)
	*I(p.Add(a, base.MemoryEA(m, v(u(w+4)), 0, 4))) = dy<<16 - aF<<(uint(dy)%32)
	bF = G + aF
	goto n
a2:
	*I(p.Add(a, base.MemoryEA(m, v(u(w+4)), 0, 4))) = dw + 65536
	bF = G
	goto n
aP:
	en = y + t
	if y != 0 {
		goto bi
	}
	N = 0
bj:
	if 4294967176 < u(N) {
		g = en
		goto a
	}
	if u(N) < 2 {
		goto b
	}
	if u(i(u(l3)>>1)) <= u(N) {
		goto b
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(N)
	g = N + 1
	goto a
az:
	dB = dA << (uint(aa+-1) % 32)
	goto aA
aB:
	dP = aH + -2
	ff = i(*B(p.Add(a, base.MemoryEA(m, v(u(dP)), 0, 1))))
	dQ = K + ff<<3
	dR = *I(p.Add(a, base.MemoryEA(m, v(u(dQ)), 4, 4)))
	dS = dR + 32768
	dT = 1
	fg = *I(p.Add(a, u(dQ)))
	fh = i(*H(p.Add(a, base.MemoryEA(m, v(u(x+(dS&-65536-dR)>>(uint(i(u(dS)>>16))%32)<<(uint(dT)%32)+fg<<(uint(dT)%32))), 0, 2))))
	dU = 0
	aK = dP
	bM = aI
	aL = Z
	aM = dU
	bN = fh
	aN = dU
	goto m
aC:
	if u(k) < u(bL) {
		goto bk
	}
	dO = bL
bl:
	aK = bJ
	bM = dN
	aL = dO
	aM = L & 7
	bN = dL
	aN = i(u(bK) >> (uint(L&65528) % 32))
	goto m
bk:
	dO = k
	goto bl
aF:
	d5 = k
	goto aG
aH:
	bV = bU
	goto aI
aJ:
	bZ = k
	goto aK
aL:
	b1 = k
	goto aM
aN:
	b2 = k
	goto aO
bi:
	N = en
	goto bj
}
func Fn66382(m *base.Module, l0 int32, l1 int32) int32 {
	var w u
	a := m.M
	var ag, c, G, f, x, l, y, ah, ai, aj, K, L, n, o, ak, al i
	var N, q, z, O, am, P, Q, d, A, C, g, an, ao, ap, R, aq i
	var ar, as, at, k, au, S, T, V, av, W, X, D, Y, aw, Z, ax i
	var aa, e, ab, E, r, ay, F, s, ac, az, ad, t, aA, aB, ae, af i
	var aC, aD i
	var aE, aF, aG, aH j
	_ = ax
	ag = m.G0
	c = ag - 80
	m.G0 = c
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 9, 1))))
	if f != 0 {
		goto d
	}
	n = 0
	o = l0
b:
	ak = 4
	al = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(4), 4)))))
	N = n + base.B2i32(al&-3 == ak)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = N
	if u(f) <= u(n) {
		d = o
		goto e
	}
	q = o
	z = n<<2 + (c + 28) + 4
	O = f - n
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = q
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(am<<2+q+8)), 0, 4)))
	Q = O + -1
	if Q != 0 {
		q = P
		z = z + 4
		O = Q
		goto f
	}
	d = P
e:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	C = i(*B(p.Add(a, v(u(d))+10)))
	if u(A-C) < 6 {
		goto g
	}
	g = Fn9012(m, 36)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = 4
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))))
	if ao != 3 {
		R = 0
		goto h
	}
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 9, 1))))
	R = ap + 1
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = l1
	aq = 256
	*H(p.Add(a, v(u(g))+10)) = h(aq)
	*B(p.Add(a, v(u(g))+9)) = b(R)
	ar = 3
	*B(p.Add(a, v(u(g))+8)) = b(ar)
	as = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(g))) = as
	ae = g
	af = 2
i:
	*I(p.Add(a, v(u(c))+24)) = af
	*I(p.Add(a, v(u(c))+20)) = ae
	aH = *J(p.Add(a, v(u(c))+20))
	*J(p.Add(a, v(u(c))+8)) = aH
	aC = Fn66383(m, c+28, l0, f, G, c+8)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	m.G0 = c + 80
	return aC
d:
	x = 0
	l = l0
	y = c + 32
j:
	w++
	if w&8191 == 0 {
		base.SpinRelax()
	}
	ah = 4
	ai = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(4), 4)))))
	if ai&-3 != ah {
		n = x
		o = l
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = l
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(aj<<2+l+8)), 0, 4)))
	L = x + 1
	if f != L {
		x = L
		l = K
		y = y + 4
		goto j
	}
	n = f
	o = K
	goto b
g:
	if u(f) < u(N) {
		e = d
		ab = 0
		goto k
	}
	at = *I(p.Add(a, u(d)))
	k = Fn9012(m, 36)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = at
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4))) = 4
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = aE
	S = 16
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(d+S)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k+S)), 0, 8))) = aF
	T = 24
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(d+T)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k+T)), 0, 8))) = aG
	V = 32
	av = *I(p.Add(a, base.MemoryEA(m, v(u(d+V)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k+V)), 0, 4))) = av
	if C == A {
		goto l
	}
	W = 2
	X = C << (uint(W) % 32)
	D = d + 12 + X
	Y = A<<(uint(W)%32) - X
m:
	w++
	if w&16383 == 0 {
		base.SpinRelax()
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	Z = 4
	ax = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, aw, i(4), 4))), base.Ui32(Z)))
	aa = Y + -4
	if aa != 0 {
		D = D + Z
		Y = aa
		goto m
	}
l:
	e = k
	ab = 1
k:
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	r = i(*B(p.Add(a, v(u(e))+10)))
	if r != 0 {
		goto n
	}
	t = E
c:
	aA = t + 1
	*B(p.Add(a, v(u(e))+11)) = b(aA)
	aB = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = aB + G
	*I(p.Add(a, base.MemoryEA(m, v(u(e+t&255<<2)), 12, 4))) = l1
	ae = e
	af = ab
	goto i
a:
	return 0
n:
	ay = 0
	*B(p.Add(a, v(u(e))+10)) = b(ay)
	F = E - r
	if E == r {
		t = F
		goto c
	}
	s = e + 12
	ac = F
o:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(s+r<<2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = az
	ad = ac + -1
	if ad != 0 {
		s = s + 4
		ac = ad
		goto o
	}
	t = F
	goto c
}
