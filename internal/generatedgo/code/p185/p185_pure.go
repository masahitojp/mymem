package p185

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p184"
	"math"
	"sync/atomic"
	p "unsafe"
)

func Fn767(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, ab, b, ac, ad, ae, af, ag, ah, ai, aj, E, ak, al, F, G i
	var J, am, an, k, l, ao, ap, aq, e, ar, as, K, L, at, au, av i
	var f, aw, n, ax, ay, o, az, N, O, P, aA, q, aB, aC, aD, h i
	var g, Q, r, d, aE, aF, aG, aH, aI, aJ, R, aK, S, s, aL, aM i
	var aN, T, t, w, aO, x, U, aP, V, W, aQ, aR, aS, y, X, aT i
	var Y, aU, aV, z, aW, aX, aY, Z, A, aZ, aa, a0, a1, C, a2, a3 i
	var a4, a5, a6, a7, a8, D, a9, c i
	j = 0
	ab = m.G0
	b = ab - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = j
	*I(p.Add(a, v(u(b))+8)) = j
	ac = Fn3788(m, l1, 51, 2)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto e
	}
	ae = Fn3774(m, l1, 2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto e
	}
	ag = Fn3774(m, l1, 2)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto k
	}
e:
	Fn2571(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn2573(m, 522350, 718, 388051)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	E = 0
	Fn863(m, l0, 80, 786691, E, E)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	c = j
b:
	m.G0 = b + 16
	return c
k:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2132, 4)))
	if al != 0 {
		goto l
	}
	F = *I(p.Add(a, v(u(l0))+4))
	G = F + 392
	J = F + 388
m:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = am
	an = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4))) = an
	k = 1
	l = *I(p.Add(a, v(u(b))+12))
	ao = base.B2i32(l != k)
	if l != k {
		n = l
		goto n
	}
	ap = *I(p.Add(a, v(u(b))+8))
	aq = i(*H(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 2))))
	if aq != 0 {
		N = k
		O = 1
		goto f
	}
	e = b + 8
	ar = *I(p.Add(a, v(u(l0))+1768))
	as = i(*H(p.Add(a, base.MemoryEA(m, v(u(ar)), 18, 2))))
	switch as & 3 {
	default:
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	}
	K = *I(p.Add(a, v(u(l0))+2132))
	if K != 0 {
		goto r
	}
	L = *I(p.Add(a, v(u(l0))+4))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 392, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = at
	au = *I(p.Add(a, v(u(L))+388))
	f = au
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4))) = f
	aw = *I(p.Add(a, v(u(b))+12))
	n = aw
n:
	if n != 0 {
		N = ao
		O = n
		goto f
	}
	Fn2571(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn2573(m, 522350, 730, 388051)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	o = 0
	Fn863(m, l0, 80, 101, o, o)
	a = m.M
	az = m.ExcPending
	if az == 0 {
		c = o
		goto b
	}
a:
	return 0
l:
	G = l0 + 2148
	J = l0 + 2144
	goto m
f:
	P = i(*H(p.Add(a, v(u(l0))+914)))
	if P == 0 {
		goto g
	}
	aA = *I(p.Add(a, v(u(l0))+608))
	if aA != 0 {
		goto g
	}
	q = 0
	*I(p.Add(a, v(u(l0))+636)) = q
	aB = Fn768(m, l0, l1, P, q)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		c = q
		goto b
	}
s:
	a3 = Fn3775(m, l1)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 == 0 {
		goto h
	}
	a5 = Fn3775(m, l1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 == 0 {
		goto h
	}
	c = 1
	goto b
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 9370446
	f = 1
	goto c
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 9370444
	f = 1
	goto c
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 9370444
	f = 2
	goto c
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = K
	av = *I(p.Add(a, v(u(l0))+2128))
	f = av
	goto c
g:
	aD = *I(p.Add(a, v(u(l0))+2132))
	h = 0
	g = h
	Q = O
	r = h
	d = h
t:
	if u(Q) <= u(r) {
		aa = d
		goto i
	}
	aE = *I(p.Add(a, v(u(b))+8))
	aF = i(*H(p.Add(a, base.MemoryEA(m, v(u(aE+g)), 0, 2))))
	aG = Fn502(m, l0, aF, 131076)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		A = d
		goto d
	}
	aI = *I(p.Add(a, v(u(b))+8))
	aJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(aI+g)), 0, 2))))
	R = 772
	aK = *I(p.Add(a, v(u(l0))+4))
	S = Fn495(m, aK, aJ)
	a = m.M
	if S != 0 {
		goto u
	}
	X = 0
v:
	if X == 0 {
		A = d
		goto d
	}
	aT = *I(p.Add(a, v(u(b))+8))
	Y = i(*H(p.Add(a, base.MemoryEA(m, v(u(aT+g)), 0, 2))))
	if Y != 0 {
		goto w
	}
	Fn2571(m)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Fn2573(m, 522350, 759, 388051)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	z = 0
	Fn863(m, l0, 80, 101, z, z)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	c = z
	goto b
i:
	if aa != 0 {
		goto s
	}
	Fn2571(m)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn2573(m, 522350, 774, 388051)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	C = 0
	Fn863(m, l0, 80, 101, C, C)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	c = C
	goto b
d:
	aZ = *I(p.Add(a, v(u(b))+12))
	g = g + 2
	Q = aZ
	r = r + 1
	d = A
	goto t
u:
	s = 0
	aL = *I(p.Add(a, v(u(l0))+12))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 116, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 40, 4)))
	T = S + aN&8
	t = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 20, 4)))
	if t < s {
		y = s
		goto j
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 24, 4)))
	if w < 0 {
		y = s
		goto j
	}
	if w != 0 {
		goto x
	}
	x = 1
y:
	if t == 0 {
		W = x
		goto z
	}
	U = 0
	aP = Fn934(m, l0, R, t)
	a = m.M
	if aP < U {
		goto A
	}
	V = x
B:
	W = V
z:
	aQ = *I(p.Add(a, v(u(l0))+12))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 116, 4)))
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(aR)), 40, 1))))
	if aS&8 == 0 {
	}
	y = 1 & W
j:
	X = y
	goto v
x:
	aO = Fn934(m, l0, R, w)
	a = m.M
	x = base.B2i32(aO < 1)
	goto y
A:
	V = U
	goto B
w:
	aX = Fn768(m, l0, l1, Y, d)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		c = 0
		goto b
	}
	Z = d + 1
	if N&base.B2i32(aD != h) == 0 {
		aa = Z
		goto i
	}
	A = Z
	goto d
h:
	Fn2571(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Fn2573(m, 522350, 779, 388051)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	D = 0
	Fn863(m, l0, 80, 786691, D, D)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	c = D
	goto b
}
func Fn951(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, E, c, d, o, F, G, e, H, q, J, K, L, N, O, f i
	var P, r, Q, R, S, T, s, U, V, W, g, t, X, Y, w, Z i
	var x, aa, ab, y, ac, ad, ae, af, h, ag, ah, ai, aj, ak, al, j i
	var am, k, z, an, ao, A, C, ap, aq, ar, as, at, au, l, av, b i
	var aw, ax, D i
	n = 0
	E = m.G0
	c = E - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = n
	if l2 == n {
		goto d
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if d == 0 {
		goto f
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	if o != 0 {
		goto g
	}
	Fn2571(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn2573(m, 531317, 1340, 315913)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = 0
	Fn863(m, l0, 80, 786691, e, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	b = e
b:
	aw = *I(p.Add(a, v(u(c))+12))
	Fn3734(m, aw, 531317, 1401)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	D = b
h:
	m.G0 = c + 16
	return D
e:
	t = 0
	if t < g {
		goto i
	}
	Fn2571(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn2573(m, 531317, 1362, 315913)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	w = 0
	Fn863(m, l0, 80, 786691, w, w)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	b = t
	goto b
g:
	V = Fn5622(m, o, c+12)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	g = V
	goto e
d:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if L == 0 {
		goto j
	}
	Fn2571(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn2573(m, 531317, 1350, 315913)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	f = 0
	Fn863(m, l0, 80, 786691, f, f)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	b = f
	goto b
f:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if q == 0 {
		goto d
	}
	J = Fn5634(m, q, c+12)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		g = J
		goto e
	}
a:
	return 0
j:
	r = 0
	Q = Fn3793(m, l1, r, r, 3)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		D = 1
		goto h
	}
	Fn2571(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn2573(m, 531317, 1355, 315913)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	s = 0
	Fn863(m, l0, 80, 786691, s, s)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	b = 0
	goto b
i:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 116, 4)))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 40, 1))))
	if ab&8 != 0 {
		goto c
	}
	y = *I(p.Add(a, u(x)))
	if y < 772 {
		goto c
	}
	if y == 65536 {
		goto c
	}
	ac = Fn3774(m, l1, 3)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn2573(m, 531317, 1372, 315913)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	h = 0
	Fn863(m, l0, 80, 786691, h, h)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	b = h
	goto b
c:
	ah = *I(p.Add(a, v(u(c))+12))
	ai = Fn3793(m, l1, ah, g, 3)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto k
	}
	Fn2571(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn2573(m, 531317, 1378, 315913)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	j = 0
	Fn863(m, l0, 80, 786691, j, j)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	b = j
	goto b
k:
	k = 1
	z = *I(p.Add(a, v(u(l0))+12))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 116, 4)))
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 40, 1))))
	if ao&8 != 0 {
		b = k
		goto b
	}
	A = *I(p.Add(a, u(z)))
	if A < 772 {
		b = k
		goto b
	}
	if A == 65536 {
		b = k
		goto b
	}
	C = 0
	ap = Fn719(m, l0, l1, 65536, d, C)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		b = C
		goto b
	}
	ar = Fn3775(m, l1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		b = 1
		goto b
	}
	Fn2571(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn2573(m, 531317, 1394, 315913)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	l = 0
	Fn863(m, l0, 80, 786691, l, l)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	b = l
	goto b
}
func Fn2727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var F, c, g, b, G, l, n, H, J, o, K, L, q, N, d, r i
	var s, t, O, P, w, Q, R, S, T, U, x, e, V, y, W, X i
	var z, Y, A, Z, aa, ab, ac, C, j, k, D, f, h, ad, ae, af i
	var ag, ah, E, ai i
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if F&8192 != 0 {
		goto i
	}
	c = l4
j:
	g = *I(p.Add(a, u(l0)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 18, 1))))
	if G&16 == 0 {
		goto k
	}
	if b != 1 {
		goto c
	}
	l = 0
	n = l1 - l3
	if base.B2i32(l1 != l3)&base.B2i32(l < c)&(base.B2i32(u(n) < u(c))|base.B2i32(u(l-c) < u(n))) == 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn2573(m, 530709, 899, 377879)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	o = 0
	Fn2574(m, 6, 162, o, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return 0
i:
	c = i(u(l4+7) >> 3)
	goto j
d:
	Fn3552(m, 1429990, 530709, 930)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return 0
f:
	return E
b:
	E = 1
	goto f
k:
	if l4 != 0 {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 0
	goto b
c:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4)))
	q = m.T0[L].(func(*base.Module, i, i, i, i) i)(m, l0, l1, l3, l4)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if q < 0 {
		E = 0
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = q
	goto b
a:
	return 0
l:
	d = *I(p.Add(a, v(u(l0))+12))
	r = l1 + d
	s = 0
	t = r - l3
	if base.B2i32(r != l3)&base.B2i32(s < c)&(base.B2i32(u(t) < u(c))|base.B2i32(u(s-c) < u(t))) == 0 {
		goto m
	}
	Fn2571(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn2573(m, 530709, 916, 377879)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	w = 0
	Fn2574(m, 6, 162, w, w)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return 0
m:
	if d != 0 {
		goto n
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if R&l4 != 0 {
		goto o
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4)))
	T = m.T0[S].(func(*base.Module, i, i, i, i) i)(m, l0, l1, l3, l4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l4
	goto b
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = D
	f = k & (b + -1)
	h = k - f
	if h < 1 {
		goto q
	}
	ad = *I(p.Add(a, u(l0)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 28, 4)))
	af = m.T0[ae].(func(*base.Module, i, i, i, i) i)(m, l0, C, j, h)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto e
	}
	ah = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l2))) = ah + h
q:
	if f == 0 {
		goto h
	}
	if f == 0 {
		goto h
	}
	base.MemoryCopy(m, l0+48, j+h, f)
h:
	*I(p.Add(a, v(u(l0))+12)) = f
	goto b
n:
	if 33 <= b {
		goto d
	}
	e = b - d
	if e <= l4 {
		goto r
	}
	if l4 == 0 {
		goto s
	}
	base.MemoryCopy(m, l0+d+48, l3, l4)
s:
	V = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = V + l4
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 0
	goto b
o:
	if b < 33 {
		C = l1
		j = l3
		k = l4
		D = 0
		goto g
	}
	goto d
p:
	x = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = x
	return x
r:
	y = l4 - e
	if y&(0-b) <= b^2147483647 {
		goto t
	}
	Fn2571(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn2573(m, 530709, 948, 377879)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	z = 0
	Fn2574(m, 6, 202, z, z)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return 0
t:
	A = l0 + 48
	if e == 0 {
		goto u
	}
	base.MemoryCopy(m, A+d, l3, e)
u:
	Z = *I(p.Add(a, u(l0)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 28, 4)))
	ab = m.T0[aa].(func(*base.Module, i, i, i, i) i)(m, l0, l1, A, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		goto e
	}
	C = l1 + b
	j = l3 + e
	k = y
	D = b
	goto g
}
func Fn3228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, V, W, G, X, Y, H, J, k, Z, t, w, K, aa, x, b i
	var L, ab, ac, ad, ae, af, ag, ah, ai, N, y, aj, O, P, l, ak i
	var n, al, z, am, an, ao, ap, f, aq, ar, as, at, au, av, g, aw i
	var ax, ay, az, aA, d, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL i
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, Q, A, aW, R, S, o i
	var aX, q, aY, B, aZ, a0, a1, a2, h, a3, a4, a5, a6, a7, a8, a9 i
	var ba, bb, bc, bd, be, bf, bg, bh, bi, C, bj, c, T, r, D, s i
	var E, F, bk, j i
	_, _, _, _, _, _, _ = at, av, aH, aS, a6, ba, bg
	e = 0
	if l0 == e {
		j = e
		goto c
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if V != 0 {
		goto p
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if W != 0 {
		goto e
	}
	j = e
c:
	return j
e:
	if l2 == 0 {
		goto q
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	J = 0
	*I(p.Add(a, u(l2))) = J
	if H != 0 {
		b = H
		L = J
		goto f
	}
q:
	k = Fn3352(m, l1, l0, l3)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if k != 0 {
		goto r
	}
	t = 0
	r = t
	D = t
	s = t
g:
	if l2 == 0 {
		F = s
		goto h
	}
	if r != 0 {
		goto s
	}
	E = 0
t:
	if E == 0 {
		F = s
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = E
	F = 0
h:
	Fn2977(m, F)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	j = r
	goto c
p:
	G = *I(p.Add(a, v(u(l0))+8))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 144, 4)))
	if X == 0 {
		j = e
		goto c
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 148, 4)))
	if Y == 0 {
		j = e
		goto c
	}
	goto e
f:
	ab = *I(p.Add(a, v(u(l0))+20))
	if ab == 0 {
		goto u
	}
	ac = *I(p.Add(a, v(u(l0))+8))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 144, 4)))
	ae = m.T0[ad].(func(*base.Module, i) i)(m, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if ae != ag {
		goto i
	}
	ah = *I(p.Add(a, v(u(l0))+32))
	ai = Fn9558(m, ah)
	a = m.M
	if ai == 0 {
		goto v
	}
	c = 0
b:
	T = c
w:
	r = T
	D = b
	s = L
	goto g
r:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	K = 0
	*I(p.Add(a, v(u(k))+16)) = K
	Fn3351(m, k)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	x = 0
	if w == x {
		r = x
		D = K
		s = x
		goto g
	}
	b = w
	L = w
	goto f
a:
	return 0
d:
	Fn2988(m, b, d)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	c = C
	goto b
j:
	T = d
	goto w
u:
	bh = Fn2960(m, l0, b, 135)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	c = bh
	goto b
i:
	g = 0
	aw = *I(p.Add(a, u(l0)))
	ax = Fn4140(m, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = Fn2985(m, b, ax)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		c = g
		goto b
	}
	d = Fn2987(m, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if d == 0 {
		c = g
		goto b
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4)))
	aD = *I(p.Add(a, v(u(l0))+8))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 148, 4)))
	aF = m.T0[aE].(func(*base.Module, i, i, i, i, i) i)(m, l0, d, aC, l1, l3)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		C = g
		goto d
	}
	aH = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(24), 4))), base.Ui32(i(1))))
	aI = *I(p.Add(a, v(u(l0))+32))
	aJ = Fn9564(m, aI)
	a = m.M
	if base.B2i32(aJ == 0) == 0 {
		goto j
	}
	aK = *I(p.Add(a, v(u(l0))+8))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 144, 4)))
	aM = m.T0[aL].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *I(p.Add(a, v(u(l0))+72))
	if aM == aO {
		goto k
	}
	aP = Fn2963(m, l0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 0 {
		goto k
	}
	aR = *I(p.Add(a, v(u(l0))+32))
	aS = Fn9562(m, aR)
	a = m.M
	Fn2988(m, b, d)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Fn2977(m, b)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	c = g
	goto b
v:
	N = 135
	y = 0
	aj = *I(p.Add(a, v(u(l0))+68))
	O = Fn4797(m, aj)
	a = m.M
	if y < O {
		goto x
	}
	P = y
y:
	l = y
z:
	if P != l {
		goto A
	}
	f = 0
l:
	if f == 0 {
		goto B
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if aq != 0 {
		ar = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
		as = *I(p.Add(a, v(u(l0))+32))
		at = Fn9562(m, as)
		a = m.M
		c = ar
		goto b
	}
B:
	au = *I(p.Add(a, v(u(l0))+32))
	av = Fn9562(m, au)
	a = m.M
	goto i
x:
	P = O
	goto y
A:
	ak = *I(p.Add(a, v(u(l0))+68))
	n = Fn4798(m, ak, l)
	a = m.M
	al = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	if al&N != N {
		goto m
	}
	z = *I(p.Add(a, u(n)))
	if b == z {
		f = n
		goto l
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if am != an {
		goto m
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 20, 4)))
	if ao == ap {
		f = n
		goto l
	}
m:
	l = l + 1
	goto z
k:
	Fn2977(m, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Q = 135
	A = 0
	aW = *I(p.Add(a, v(u(l0))+68))
	R = Fn4797(m, aW)
	a = m.M
	if A < R {
		goto C
	}
	S = A
D:
	o = A
E:
	if S != o {
		goto F
	}
	h = 0
n:
	if h == 0 {
		goto G
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if a3 != 0 {
		a4 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
		a5 = *I(p.Add(a, v(u(l0))+32))
		a6 = Fn9562(m, a5)
		a = m.M
		C = a4
		goto d
	}
G:
	a7 = Fn2964(m, l0, b, d, 135)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 != 0 {
		goto H
	}
	a9 = *I(p.Add(a, v(u(l0))+32))
	ba = Fn9562(m, a9)
	a = m.M
	C = g
	goto d
C:
	S = R
	goto D
F:
	aX = *I(p.Add(a, v(u(l0))+68))
	q = Fn4798(m, aX, o)
	a = m.M
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	if aY&Q != Q {
		goto o
	}
	B = *I(p.Add(a, u(q)))
	if b == B {
		h = q
		goto n
	}
	aZ = *I(p.Add(a, v(u(b))+4))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 4, 4)))
	if aZ != a0 {
		goto o
	}
	a1 = *I(p.Add(a, v(u(b))+20))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 20, 4)))
	if a1 == a2 {
		h = q
		goto n
	}
o:
	o = o + 1
	goto E
H:
	bb = *I(p.Add(a, v(u(l0))+8))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 144, 4)))
	bd = m.T0[bc].(func(*base.Module, i) i)(m, l0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+72)) = bd
	bf = *I(p.Add(a, v(u(l0))+32))
	bg = Fn9562(m, bf)
	a = m.M
	goto j
s:
	E = D
	goto t
}
func Fn4733(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, c, ad, d, ae, e, af, j, ag, f, ah, ai, aj, ak, al, am i
	var an, ao, ap, aq, ar, as, G, at, au, av, k, aw, ax, ay, az, aA i
	var H, g, o, h, aB, J, K, L, l, b, q, r, N, aC, s, aD i
	var aE, aF, O, P, aG, aH, aI, t, Q, w, aJ, R, aK, aL, aM, aN i
	var S, x, aO, y, aP, aQ, aR, aS, aT, T, z, aU, A, aV, aW, aX i
	var aY, aZ, a0, a1, n, a2, a3, a4, a5, a6, a7, a8, U, a9, C, ba i
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, V, bm, bn, bo, bp i
	var bq, W, br, X, bs, D, Y, Z, aa, E, F, bt, bu, ab i
	_ = aC
	Fn1421(m, l3)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	c = Fn1423(m, l3)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	d = Fn1423(m, l3)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	e = Fn1423(m, l3)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	j = Fn1423(m, l3)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	f = Fn1423(m, l3)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	*I(p.Add(a, v(u(c))+16)) = ai | 4
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	*I(p.Add(a, v(u(d))+16)) = aj | 4
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	*I(p.Add(a, v(u(e))+16)) = ak | 4
	al = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 4)))
	*I(p.Add(a, v(u(j))+16)) = al | 4
	am = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	*I(p.Add(a, v(u(f))+16)) = am | 4
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	ap = Fn4726(m, l3, an, ao, e, f, c, d, j)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 1 {
		goto b
	}
	if l2 == 0 {
		goto e
	}
	ar = *I(p.Add(a, v(u(l0))+24))
	Fn1363(m, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	G = Fn1368(m, l2)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+24)) = G
	if G == 0 {
		goto b
	}
	au = *I(p.Add(a, v(u(l0))+28))
	Fn1360(m, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	k = Fn1366(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+28)) = k
	if k == 0 {
		goto b
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	*I(p.Add(a, v(u(k))+16)) = ax | 4
	ay = *I(p.Add(a, v(u(l0))+28))
	az = Fn1452(m, ay, l2, e, l3)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		goto b
	}
	H = 0
	g = *I(p.Add(a, v(u(l0))+28))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	h = o + -1
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 1))))
	if aB&4 == H {
		goto i
	}
	J = *I(p.Add(a, v(u(g))+8))
	K = 0
	if K < J {
		goto j
	}
	L = K
k:
	l = 0
	b = l
	q = l
	r = l
	N = l
l:
	if L == b {
		goto m
	}
	aC = base.B2i32(h == b)
	if h == b {
		goto n
	}
	s = N
o:
	aD = *I(p.Add(a, u(g)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD+q)), 0, 4)))
	aF = Fn1357(m, aE)
	a = m.M
	if h == b {
		goto p
	}
	O = 0
q:
	b = b + 1
	q = q + 4
	r = (s^-1)&32 + r + O
	N = s
	goto l
a:
	return 0
f:
	Fn1371(m, c)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	Fn1371(m, d)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	Fn1371(m, e)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Fn1371(m, j)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	Fn1371(m, f)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if l3 == 0 {
		goto g
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 36, 4)))
	if W == 0 {
		goto r
	}
	*I(p.Add(a, v(u(l3))+36)) = W + -1
s:
	return V
c:
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	Fn1363(m, ba)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+24)) = 0
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	Fn1363(m, bc)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+28)) = 0
	be = *I(p.Add(a, v(u(l0))+20))
	Fn1363(m, be)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = 0
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	Fn1363(m, bg)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+48)) = 0
	bi = *I(p.Add(a, v(u(l0))+44))
	Fn1363(m, bi)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+44)) = 0
	bk = *I(p.Add(a, v(u(l0))+40))
	Fn1363(m, bk)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+40)) = 0
	V = C
	goto f
b:
	C = -1
	goto c
e:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if S != 0 {
		y = S
		goto t
	}
	x = Fn1366(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+40)) = x
	if x == 0 {
		goto b
	}
	y = x
t:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 4)))
	*I(p.Add(a, v(u(y))+16)) = aP | 4
	aQ = *I(p.Add(a, v(u(l0))+40))
	aR = *I(p.Add(a, v(u(l0))+28))
	aS = Fn1434(m, 0, aQ, aR, c, l3)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto b
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if T != 0 {
		A = T
		goto u
	}
	z = Fn1366(m)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+44)) = z
	if z == 0 {
		goto b
	}
	A = z
u:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 4)))
	*I(p.Add(a, v(u(A))+16)) = aV | 4
	aW = *I(p.Add(a, v(u(l0))+44))
	aX = *I(p.Add(a, v(u(l0))+28))
	aY = Fn1434(m, 0, aW, aX, d, l3)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		goto b
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	Fn1363(m, a0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	n = Fn1366(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+48)) = n
	if n == 0 {
		goto b
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	*I(p.Add(a, v(u(n))+16)) = a3 | 4
	a4 = *I(p.Add(a, v(u(l0))+48))
	a5 = *I(p.Add(a, v(u(l0))+36))
	a6 = *I(p.Add(a, v(u(l0))+32))
	a7 = Fn1452(m, a4, a5, a6, l3)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == 0 {
		C = -1
		goto c
	}
	U = 1
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	*I(p.Add(a, v(u(l0))+120)) = a9 + U
	V = U
	goto f
d:
	if t <= l1>>1 {
		C = H
		goto c
	}
	Q = *I(p.Add(a, v(u(l0))+20))
	if Q != 0 {
		R = Q
		goto v
	}
	w = Fn1365(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = w
	if w == 0 {
		goto b
	}
	R = w
v:
	aK = *I(p.Add(a, v(u(l0))+32))
	aL = *I(p.Add(a, v(u(l0))+36))
	aM = Fn1471(m, R, aK, aL, l3)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		goto b
	}
	goto e
i:
	if o != 0 {
		goto w
	}
	t = 0
	goto d
j:
	L = J
	goto k
m:
	if o != 0 {
		goto x
	}
	P = 0
y:
	t = P
	goto d
n:
	s = -1
	goto o
p:
	O = aF
	goto q
x:
	P = r
	goto y
w:
	aG = *I(p.Add(a, u(g)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG+h<<2)), 0, 4)))
	aI = Fn1357(m, aH)
	a = m.M
	t = aI + h<<5
	goto d
g:
	goto s
r:
	br = *I(p.Add(a, v(u(l3))+24))
	X = br + -1
	*I(p.Add(a, v(u(l3))+24)) = X
	bs = *I(p.Add(a, v(u(l3))+20))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(bs+X<<2)), 0, 4)))
	Y = *I(p.Add(a, v(u(l3))+32))
	if u(Y) <= u(D) {
		goto h
	}
	Z = *I(p.Add(a, v(u(l3))+12))
	aa = D - Y
	*I(p.Add(a, v(u(l3))+12)) = Z + aa
	E = aa
	F = (Z + -1) & 15
z:
	if E == 0 {
		goto h
	}
	if F != 0 {
		goto A
	}
	bt = *I(p.Add(a, v(u(l3))+4))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 320, 4)))
	*I(p.Add(a, v(u(l3))+4)) = bu
	ab = 15
B:
	E = E + 1
	F = ab
	goto z
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4))) = 0
	*I(p.Add(a, v(u(l3))+32)) = D
	goto g
A:
	ab = F + -1
	goto B
}
func Fn7479(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, c, N, s, k, O, P, d, Q, t, R, S, T, U, V, W i
	var X, Y, Z, aa, ab, w, x, ac, ad, y, ae, af, ag, z, ah, ai i
	var aj, ak, al, am, an, ao, ap, aq, h, l, A, ar, as, at, au, av i
	var aw, ax, ay, e, C, n, D, E, o, az, aA, aB, aC, q, F, f i
	var aD, r, G, g, H, J, K, aE, aF, aG, j i
	_ = aF
	L = m.G0
	c = L - 96
	m.G0 = c
	if l2 != 0 {
		s = l2
		goto h
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	s = N
h:
	k = 1
	if l1 == 0 {
		j = k
		goto c
	}
	O = Fn9478(m, l1)
	a = m.M
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = Fn2612(m, P, l1, s)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	t = Fn7454(m, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if d != 0 {
		goto i
	}
	Fn2571(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn2573(m, 528368, 168, 447805)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = l1
	Fn2574(m, 57, 122, 483470, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	Fn2603(m, d)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	j = 0
c:
	m.G0 = c + 96
	return j
a:
	return 0
i:
	if t != 0 {
		goto j
	}
	Fn2571(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn2573(m, 528368, 173, 447805)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = l1
	Fn2574(m, 57, 174, 173148, c+16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
j:
	if u(O) < 50 {
		goto k
	}
	Fn2571(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn2573(m, 528368, 178, 447805)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = l1
	Fn2574(m, 57, 122, 330729, c+32)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
k:
	if d != 0 {
		goto l
	}
	x = 0
m:
	if x == 0 {
		goto n
	}
	Fn2571(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn2573(m, 528368, 184, 447805)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	y = 0
	Fn2574(m, 57, 183, y, y)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
n:
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if af&2 != 0 {
		goto o
	}
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 284, 1))))
	if ag == 0 {
		goto g
	}
	z = l0 + 284
	ah = Fn2816(m, d, z)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto g
	}
	Fn2571(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn2573(m, 528368, 206, 447805)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = z
	*I(p.Add(a, v(u(c))+48)) = l1
	Fn2574(m, 57, 174, 185231, c+48)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
l:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	w = 1
	x = i(u(ab)>>(uint(w)%32)) & w
	goto m
o:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 340, 4)))
	Fn2608(m, an)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *I(p.Add(a, v(u(l0))+336))
	Fn2603(m, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	h = 0
	*I(p.Add(a, v(u(l0))+280)) = h
	l = l0 + 280
	A = l0 + 24
	ar = Fn3780(m, c+68, A, 256)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		f = h
		goto d
	}
	at = *I(p.Add(a, v(u(l0))+8))
	au = Fn7841(m, c+68, -1, at, t)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		f = h
		goto d
	}
	aw = Fn3789(m, c+68)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		f = h
		goto d
	}
	if l != 0 {
		goto p
	}
q:
	e = c + 68
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if C != 0 {
		o = C
		goto r
	}
	n = 0
	D = *I(p.Add(a, u(e)))
	if D == n {
		q = n
		goto e
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	if E == 0 {
		q = n
		goto e
	}
	o = E
r:
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 1))))
	if az&1 == 0 {
		goto s
	}
	aA = *I(p.Add(a, v(u(e))+16))
	aB = *I(p.Add(a, v(u(e))+8))
	F = o + aA - aB
t:
	f = F
d:
	Fn3797(m, c+68)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if f == 0 {
		goto f
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if r == 0 {
		goto f
	}
	if r == 0 {
		goto f
	}
	base.MemoryCopy(m, A, f, r)
f:
	*I(p.Add(a, v(u(l0))+336)) = d
	G = 0
	*I(p.Add(a, v(u(l0))+340)) = G
	g = G
u:
	H = l1 + g
	J = l0 + 284 + g
	if 49 == g {
		goto v
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	if K != 0 {
		goto w
	}
v:
	aE = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))) = b(aE)
	aF = Fn9478(m, H)
	a = m.M
	j = k
	goto c
g:
	Fn2603(m, d)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	j = k
	goto c
p:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(c+68)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = ay
	goto q
e:
	F = q
	goto t
s:
	aC = *I(p.Add(a, v(u(e))+8))
	q = o + aC
	goto e
w:
	*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))) = b(K)
	g = g + 1
	goto u
}
func Fn9003(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, c, o, f, r, R, S, T, U, V, s, t, W, w, q, X i
	var h, x, y, k, z, l, A, g, Y, Z, aa, C, D, ab, ac, ad i
	var E, F, ae, af, ag, G, H, ah, K, n, ai, L, N, aj, ak, al i
	var O, am, P, d i
	var e j
	Q = m.G0
	c = Q - 64
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if o != 9707658 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 0
	d = 1
a:
	m.G0 = c + 64
	return d
f:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if f&24 != 0 {
		goto d
	}
	r = Fn8999(m, l1, 9707264, 9707360, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if r == 0 {
		goto e
	}
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 1))))
	if S&24 != 0 {
		goto d
	}
	T = *I(p.Add(a, v(u(l0))+4))
	if T == o {
		goto c
	}
e:
	w = 0
	q = Fn8999(m, l1, 9707264, 9707408, w)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if q == 0 {
		d = w
		goto a
	}
	h = 0
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if x == h {
		k = h
		goto g
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	*I(p.Add(a, u(l2))) = y
	k = y
g:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	if (f^-1)&z&7 != 0 {
		d = h
		goto a
	}
	if f&(z^-1)&96 != 0 {
		d = h
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if A != Y {
		goto h
	}
	d = 1
	goto a
c:
	s = 1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if t == 0 {
		d = s
		goto a
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	*I(p.Add(a, u(l2))) = W
	d = s
	goto a
d:
	if l0 == l1 {
		goto c
	}
	U = *I(p.Add(a, v(u(l0))+4))
	V = Fn9471(m, U, o)
	a = m.M
	if V != 0 {
		goto e
	}
	goto c
b:
	return 0
h:
	if A != 9707656 {
		goto i
	}
	Z = Fn8999(m, g, 9707264, 9707456, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	d = base.B2i32(Z == 0)
	goto a
i:
	C = 0
	D = Fn8999(m, l, 9707264, 9707408, C)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if D == 0 {
		goto j
	}
	if f&1 == 0 {
		d = C
		goto a
	}
	ac = Fn9004(m, D, g)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	d = ac
	goto a
j:
	E = 0
	F = Fn8999(m, l, 9707264, 9707508, E)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if F == 0 {
		goto k
	}
	if f&1 == 0 {
		d = E
		goto a
	}
	af = Fn9005(m, F, g)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	d = af
	goto a
k:
	G = 0
	H = Fn8999(m, l, 9707264, 9707312, G)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if H == 0 {
		d = G
		goto a
	}
	K = 0
	n = Fn8999(m, g, 9707264, 9707312, K)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if n == 0 {
		d = K
		goto a
	}
	L = c + 16
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = e
	*I(p.Add(a, u(L))) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))) = b(base.B2i32(k != 0))
	N = 1
	*I(p.Add(a, v(u(c))+52)) = N
	*I(p.Add(a, v(u(c))+4)) = n
	*I(p.Add(a, v(u(c))+12)) = H
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 28, 4)))
	m.T0[ak].(func(*base.Module, i, i, i, i))(m, n, c+4, k, N)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	O = *I(p.Add(a, v(u(c))+28))
	if O != 1 {
		goto l
	}
	am = *I(p.Add(a, v(u(c))+20))
	if k != 0 {
		goto m
	}
	P = 0
n:
	*I(p.Add(a, u(l2))) = P
l:
	d = base.B2i32(O == 1)
	goto a
m:
	P = am
	goto n
}
func Fn9080(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aa, c, r, ab, s, t, ac, ad, ae, l, w, x, af, ag, e, n i
	var ah, d, y, ai, aj, ak, al, am, an, z, ao, ap, A, C, aq, ar i
	var D, as, at, E, f, au, av, F, aw, ax, G, K, L, N, ay, O i
	var o, az, aA, P, aB, aC, aD, Q, aE, aF, R, S, T, U, V, q i
	var aG, W, X, aH, Y, g i
	var Z, aI, aJ j
	aa = m.G0
	c = aa - 240
	m.G0 = c
	r = Fn9171(m, l0, c+2)
	a = m.M
	if r == 0 {
		goto f
	}
	ab = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(ab+28)), 0, 4))) = r
	g = -1
a:
	m.G0 = c + 240
	return g
f:
	s = 0
	if l1 == s {
		goto b
	}
	t = 1
	ac = i(*B(p.Add(a, base.MemoryEA(m, 0, 17643112, 1))))
	if ac&t != 0 {
		goto b
	}
	ad = 1
	*B(p.Add(a, k[0])) = b(ad)
	ae = m.G0
	l = ae - 32
	m.G0 = l
	w = 1
	x = Fn9172(m, w, w, 6, l+28)
	a = m.M
	if x == 0 {
		goto g
	}
	af = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(af+28)), 0, 4))) = x
	e = -1
h:
	m.G0 = l + 32
	if e < 0 {
		E = t
		goto c
	}
	Z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 224, 8))) = Z
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 232, 8))) = Z
	*I(p.Add(a, v(u(c))+224)) = 589824001
	n = c + 224
	ah = m.G0
	d = ah - 112
	m.G0 = d
	base.MemoryFill(m, d+2, i(0), i(110))
	y = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 2))))
	if y&65535 != 1 {
		goto i
	}
	ai = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(ai)
	aj = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 2, 2))))
	ak = Fn9318(m, aj)
	a = m.M
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 2))) = h(ak)
	al = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 6, 4))) = al
j:
	z = Fn9179(m, e, d+2)
	a = m.M
	if z != 0 {
		goto k
	}
	A = 0
l:
	m.G0 = d + 112
	if -1 < A {
		goto m
	}
	C = Fn9118(m, e)
	a = m.M
	if C != 0 {
		goto n
	}
o:
	*I(p.Add(a, k[1])) = 1
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if f == 0 {
		goto p
	}
	base.MemoryFill(m, l1, i(0), f)
p:
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	switch au + -1 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	default:
	}
	*I(p.Add(a, u(l2))) = 16
	Y = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 2))) = h(Y)
	g = Y
	goto a
b:
	if l1 == 0 {
		g = s
		goto a
	}
	goto d
c:
	*I(p.Add(a, k[1])) = E
	goto d
g:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 4)))
	e = ag
	goto h
m:
	ar = Fn9170(m, e, c+112)
	a = m.M
	D = Fn9118(m, e)
	a = m.M
	if D != 0 {
		goto t
	}
u:
	at = i(*H(p.Add(a, v(u(c))+114)))
	E = base.B2i32(ar != 0) | base.B2i32(at&65535 == 10275)
	goto c
e:
	A = -1
	goto l
v:
	ap = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(ap+28)), 0, 4))) = 65535
	goto e
i:
	if y&65535 != 3 {
		goto v
	}
	am = 3
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(am)
	base.MemoryCopy(m, d+4, c+226, i(14))
	an = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d+18)), 0, 1))) = b(an)
	goto j
k:
	ao = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(ao+28)), 0, 4))) = z
	goto e
n:
	aq = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aq+28)), 0, 4))) = C
	goto o
t:
	as = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(as+28)), 0, 4))) = D
	goto u
s:
	aG = 3
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 2))) = h(aG)
	W = c + 112 | 2
	base.MemoryCopy(m, W, c+4, i(108))
	X = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 221, 1))) = b(X)
	aH = Fn9478(m, W)
	a = m.M
	*I(p.Add(a, u(l2))) = aH + 2
	g = X
	goto a
r:
	az = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 2))) = h(az)
	aA = i(*H(p.Add(a, v(u(c))+22)))
	P = 16
	aB = i(*H(p.Add(a, v(u(c))+24)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4))) = aA<<(uint(P)%32) | aB
	aC = i(*H(p.Add(a, v(u(c))+26)))
	aD = i(*H(p.Add(a, v(u(c))+28)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4))) = aC<<(uint(P)%32) | aD
	Q = i(*H(p.Add(a, v(u(c))+4)))
	aE = 0
	aF = *I(p.Add(a, base.MemoryEA(m, 0, 14761828, 4)))
	if aF == aE {
		U = Q
		goto w
	}
	R = 65535
	S = Q & R
	T = 8
	U = (S<<(uint(T)%32) | i(u(S)>>(uint(T)%32))) & R
w:
	aI = *J(p.Add(a, base.MemoryEA(m, v(u(c+14)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8))) = aI
	*H(p.Add(a, v(u(c))+114)) = h(U)
	aJ = *J(p.Add(a, base.MemoryEA(m, v(u(c+6)), 0, 8)))
	*J(p.Add(a, v(u(c))+120)) = aJ
	V = 32
	if u(f) < u(V) {
		goto x
	}
	q = V
y:
	if q == 0 {
		goto z
	}
	base.MemoryCopy(m, l1, c+112, q)
z:
	*I(p.Add(a, u(l2))) = 32
	g = 0
	goto a
q:
	av = 1
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 2))) = h(av)
	F = i(*H(p.Add(a, v(u(c))+4)))
	aw = 0
	ax = *I(p.Add(a, base.MemoryEA(m, 0, 14761828, 4)))
	if ax == aw {
		N = F
		goto A
	}
	G = 65535
	K = F & G
	L = 8
	N = (K<<(uint(L)%32) | i(u(K)>>(uint(L)%32))) & G
A:
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 114, 2))) = h(N)
	ay = *I(p.Add(a, v(u(c))+6))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4))) = ay
	O = 16
	if u(f) < u(O) {
		goto B
	}
	o = O
C:
	if o == 0 {
		goto D
	}
	base.MemoryCopy(m, l1, c+112, o)
D:
	*I(p.Add(a, u(l2))) = 16
	g = 0
	goto a
B:
	o = f
	goto C
x:
	q = f
	goto y
}
func Fn10134(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, E, c, q, F, r, G, k, d, l, K, s, t, L, w, x i
	var N, f, O, n, P, Q, R, e, S, T, V, y, z, W, X i
	var A, Y, C, D, o j
	g = 0
	E = m.G0
	A = 0
	c = Fn12990(m, l0)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = A
	q = 1
	*I(p.Add(a, v(u(c))+136)) = q
	*B(p.Add(a, v(u(c))+132)) = b(q)
	*I(p.Add(a, v(u(c))+128)) = g
	*I(p.Add(a, v(u(c))+112)) = g
	F = 8
	*B(p.Add(a, v(u(c))+98)) = b(F)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(g)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = A
	Y = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	C = Y * 21
	if base.I32_wrap_i64(j(v(C)>>32)) != 0 {
		goto a
	}
	r = base.I32_wrap_i64(C)
b:
	*I(p.Add(a, v(u(c))+80)) = r
	G = 8
	*B(p.Add(a, v(u(c))+98)) = b(G)
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(k)
	*B(p.Add(a, v(u(c))+104)) = b(k)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+80)) = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4))) = k
	*I(p.Add(a, u(c))) = 9731780
	D = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 216, 8))) = D
	*I(p.Add(a, v(u(c))+164)) = 14814388
	*I(p.Add(a, v(u(c))+168)) = c + 164
	*J(p.Add(a, base.MemoryEA(m, v(u(c+224)), 0, 8))) = D
	base.MemoryFill(m, c+176, i(0), i(34))
	d = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 304, 2))) = h(d)
	o = 0
	*J(p.Add(a, v(u(c))+292)) = o
	*J(p.Add(a, v(u(c))+272)) = o
	*J(p.Add(a, v(u(c))+252)) = o
	*J(p.Add(a, v(u(c))+244)) = 12884901889
	*I(p.Add(a, v(u(c))+300)) = -1
	*B(p.Add(a, v(u(c))+288)) = b(d)
	*I(p.Add(a, v(u(c))+284)) = d
	l = 15060140
	*I(p.Add(a, v(u(c))+280)) = l
	*B(p.Add(a, v(u(c))+268)) = b(d)
	*I(p.Add(a, v(u(c))+264)) = d
	*I(p.Add(a, v(u(c))+260)) = l
	*I(p.Add(a, v(u(c))+240)) = l
	*I(p.Add(a, v(u(c))+236)) = d
	K = 1
	*B(p.Add(a, v(u(c))+232)) = b(K)
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 164, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if t == d {
		goto c
	}
	L = m.G1
	w = s
	x = t
d:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+380)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	n = *I(p.Add(a, v(u(f))+4))
	if u(O-n) < 8 {
		goto e
	}
	*I(p.Add(a, v(u(f))+4)) = n + 8
	e = n
f:
	if e != 0 {
		goto g
	}
	S = *I(p.Add(a, v(u(c))+168))
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4))) = 0
h:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	if z != 0 {
		w = y
		x = z
		goto d
	}
c:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 176, 4)))
	*I(p.Add(a, v(u(c))+176)) = W
	X = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 304, 2))))
	*H(p.Add(a, v(u(c))+304)) = h(X)
	return c
a:
	r = -1
	goto b
e:
	P = Fn52150(m, f, 8)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		e = P
		goto f
	}
	m.ExcPending = 0
	m.G0 = E
	Fn8954(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	return 0
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = x
	T = *I(p.Add(a, v(u(c))+168))
	*I(p.Add(a, v(u(c))+168)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4))) = e
	V = *I(p.Add(a, v(u(c))+172))
	*I(p.Add(a, v(u(c))+172)) = V + 1
	goto h
}
func Fn10143(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32, l5 float64) float32 {
	a := m.M
	var ay, k, S, T, az, U, e, A, aA, aB, aC, aD, aE, aF, aG, aH i
	var V, aI, aJ, r, W, aK, X, C, aL, E, G, Y, aM, aN, Z, aO i
	var K, aP, aQ, s, aa, aR, ab, ac, t, ad, ae, af, aS, ag, aT, n i
	var aU, aV, aW, ah, aX, aY, L, aZ, a0, c, a1, g, ai, N, aj, ak i
	var a2, w, al, am i
	var an, x, o, ao, a3, O, ap, aq, y, ar, as, q, z, at, P f
	var a4, a5, a6, au, Q, av, l j
	var aw, ax, R d
	ay = m.G0
	k = ay - 16
	m.G0 = k
	an = f(1)
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	if a4&l2 == 0 {
		P = an
		goto e
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	if T == 0 {
		P = an
		goto e
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4)))
	U = S
	e = T
	A = base.B2i32(az != 0)
	x = f(1)
l:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 188, 4)))
	a5 = m.T0[aB].(func(*base.Module, i) j)(m, e)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if a5&l3 != 0 {
		goto f
	}
	aD = *I(p.Add(a, u(e)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 188, 4)))
	a6 = m.T0[aE].(func(*base.Module, i) j)(m, e)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if a6 != l2 {
		w = A
		z = x
		goto g
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 156, 4)))
	V = i(*H(p.Add(a, base.MemoryEA(m, v(u(aH)), 104, 2))))
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(aG+i(u(V)>>3))), 0, 1))))
	if i(u(aI)>>(uint(V&7)%32))&1 != 0 {
		goto f
	}
	o = Fn13329(m, e, l5, f(0.1))
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(e))+156))
	au = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 56, 8)))
	if au == 0 {
		goto m
	}
	W = *I(p.Add(a, v(u(r))+24))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 372, 4)))
	if X == 0 {
		y = o
		goto h
	}
	C = 60
	Q = 0
n:
	if j(v(au)>>(uint(Q)%64))&1 == 0 {
		goto d
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 160, 4)))
	E = aL + C
	G = *I(p.Add(a, base.MemoryEA(m, v(u(E+28)), 0, 4)))
	if G == 0 {
		goto o
	}
	ao = *F(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if base.F32_ne(ao, f(-1)) != 0 {
		O = ao
		goto p
	}
o:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if Y == 0 {
		goto d
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	if aM == 0 {
		goto d
	}
	a3 = *F(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	O = a3
p:
	if base.F32_ne(O, f(-1)) != 0 {
		aq = O
		goto q
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	if Z != 0 {
		goto r
	}
	ap = f(-1)
s:
	aq = ap
q:
	y = base.F32_demote_f64(base.F64_div(base.F64_promote_f32(aq), l5))
h:
	ar = f(1)
	if base.F32_ge(y, ar) != 0 {
		goto t
	}
	as = y
u:
	q = as
b:
	w = A
	z = base.F32_mul(x, q)
g:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 4, 4)))
	if am != 0 {
		U = al
		e = am
		A = w
		x = z
		goto l
	}
	if w&1 != 0 {
		goto v
	}
	at = f(1)
w:
	P = at
e:
	m.G0 = k + 16
	return P
f:
	w = 1
	z = x
	goto g
a:
	return f(0)
m:
	aO = *I(p.Add(a, v(u(l0))+176))
	if aO == 0 {
		q = o
		goto b
	}
	K = *I(p.Add(a, v(u(r))+24))
	aP = i(*H(p.Add(a, base.MemoryEA(m, v(u(r)), 104, 2))))
	aQ = m.G0
	s = aQ - 16
	m.G0 = s
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if aa == 0 {
		goto i
	}
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 584, 1))))
	if aR != 0 {
		goto i
	}
	ac = K + 4
x:
	t = 0
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if ad == t {
		n = t
		goto c
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4)))
	if ae == 0 {
		n = t
		goto c
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 24, 4)))
	if af == 0 {
		n = t
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4))) = aP
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 40, 4)))
	ag = Fn16383(m, aS, s+12)
	a = m.M
	if ag == 0 {
		goto j
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 12, 4)))
	n = aT
c:
	m.G0 = s + 16
	if n == 0 {
		q = o
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4))) = e
	aU = *I(p.Add(a, v(u(l0))+176))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = aU
	aV = Fn18756(m, n, k+8, 2, 0, k)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV != 0 {
		q = o
		goto b
	}
	aw = d(0.001)
	ax = *D(p.Add(a, u(k)))
	if base.F64_lt(ax, aw) != 0 {
		goto y
	}
	R = ax
z:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6936, 4)))
	if ah == 0 {
		goto k
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	if aX == 0 {
		goto k
	}
	aY = *I(p.Add(a, v(u(l1))+12))
	L = Fn9693(m, 296, aY, 9685386)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if L == 0 {
		goto A
	}
	a0 = *I(p.Add(a, v(u(l0))+176))
	c = Fn10571(m, L, e, a0)
	a = m.M
	a1 = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(a1)
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(g)
	*B(p.Add(a, v(u(c))+104)) = b(g)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	ai = 1
	*I(p.Add(a, v(u(c))+80)) = ai
	*I(p.Add(a, u(c))) = 9758276
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 8))) = l
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 1))) = b(g)
	*I(p.Add(a, v(u(c))+284)) = -1
	*J(p.Add(a, v(u(c))+276)) = l
	*B(p.Add(a, v(u(c))+272)) = b(g)
	*I(p.Add(a, v(u(c))+268)) = g
	N = 15060140
	*I(p.Add(a, v(u(c))+264)) = N
	*J(p.Add(a, v(u(c))+256)) = l
	*B(p.Add(a, v(u(c))+252)) = b(g)
	*I(p.Add(a, v(u(c))+248)) = g
	*I(p.Add(a, v(u(c))+244)) = N
	*J(p.Add(a, v(u(c))+236)) = l
	*J(p.Add(a, v(u(c))+228)) = 12884901889
	*I(p.Add(a, v(u(c))+224)) = N
	*I(p.Add(a, v(u(c))+220)) = g
	*B(p.Add(a, v(u(c))+216)) = b(ai)
	aj = *I(p.Add(a, v(u(c))+116))
	*I(p.Add(a, v(u(c))+168)) = aj
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = l
	*H(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 2))) = h(g)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = l
	*I(p.Add(a, v(u(c))+172)) = aj + 4
	ak = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 292, 4))) = ak
	*I(p.Add(a, v(u(c))+136)) = ak
	*I(p.Add(a, u(c))) = 9757524
A:
	Fn9885(m, l1, L, R)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
k:
	q = base.F32_demote_f64(R)
	goto b
B:
	y = o
	goto h
d:
	av = Q + 1
	if base.I64_extend_i32_u(X) != av {
		C = C + 112
		Q = av
		goto n
	}
	goto B
r:
	ap = base.F32_convert_i32_u(Z)
	goto s
t:
	as = ar
	goto u
j:
	n = 0
	goto c
i:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	if ab == 0 {
		goto j
	}
	ac = ab + 248
	goto x
y:
	R = aw
	goto z
v:
	at = z
	goto w
}
func Fn11665(m *base.Module, l0 int32) int64 {
	a := m.M
	var au, av, c, aw, D, ax, ay, az, aA, aB, E, aC, aD, aE, aF, h i
	var e, F, aG, aH, aI, aJ, aK, aL, G, aM, aN, aO, aP, aQ, aR, q i
	var r, aS, H, aT, K, aU, aV, aW, aX, d, L, N, O, P, Q, R i
	var s, t, w, x, y, z, n, o, S, T, V, W, l, X, Y, Z i
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, k i
	var f, aY, aZ, a0 i
	var ap, A, a1, a2, C, aq, ar, as, at, a3, a4, a5, a6, a7, a8, a9 j
	var ba, bb, bc, bd, be, g j
	au = 0
	av = m.G0
	c = av - 96
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(au)
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 232, 4)))
	az = m.T0[ay].(func(*base.Module, i, i, i) i)(m, D, c+56, 32)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto c
	}
	if az != 0 {
		goto d
	}
	aB = *I(p.Add(a, v(u(l0))+116))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 4, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 232, 4)))
	aE = m.T0[aD].(func(*base.Module, i, i, i) i)(m, E, c+16, 32)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto c
	}
	if aE != 0 {
		goto d
	}
	h = c + 16
	e = c + 56
	F = 1
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 4)))
	if aG != 2 {
		goto g
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	aI = *I(p.Add(a, v(u(h))+8))
	q = aH
	r = aI
e:
	aS = *I(p.Add(a, v(u(h))+16))
	H = 60
	aT = *I(p.Add(a, v(u(h))+12))
	K = 3600
	aU = *I(p.Add(a, v(u(h))+20))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	aW = *I(p.Add(a, v(u(e))+12))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	ap = base.I64_extend_i32_s(F)
	A = 1000000
	a1 = j(*U(p.Add(a, v(u(h))+24)))
	a2 = j(*U(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4))))
	C = (base.I64_extend_i32_s(r-q*F)*86400+base.I64_extend_i32_u(aS*H+aT*K+aU)-base.I64_extend_i32_u(aV*H+aW*K+aX)*ap)*A + (a1 - a2*ap)
	aq = 63
	ar = C >> (uint(aq) % 64)
	as = C ^ ar - ar
	at = base.I64_div_u_s(as, A)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = at
	a3 = as - at*A
	*U(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4))) = u(a3)
	d = base.I32_wrap_i64(j(v(C) >> (uint(aq) % 64)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	if 2 < u(L) {
		k = 0
		goto b
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	O = *I(p.Add(a, v(u(c))+16))
	if d != 0 {
		goto h
	}
	P = O
i:
	if d != 0 {
		goto j
	}
	Q = N
k:
	R = P - Q
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4)))
	t = *I(p.Add(a, v(u(c))+24))
	if d != 0 {
		goto l
	}
	w = t
m:
	if d != 0 {
		goto n
	}
	x = s
o:
	y = *I(p.Add(a, v(u(c))+60))
	z = *I(p.Add(a, v(u(c))+20))
	if d != 0 {
		goto p
	}
	n = z
q:
	if d != 0 {
		goto r
	}
	o = y
s:
	if u(o) <= u(n) {
		goto t
	}
	T = R * 12
u:
	V = T + -12
	W = n - o + 12
v:
	l = W + V
	if u(x) <= u(w) {
		goto w
	}
	k = l + -1
b:
	if d != 0 {
		goto x
	}
	f = 1
y:
	switch L {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	case 4:
		goto D
	case 5:
		goto E
	case 6:
		goto F
	case 7:
		goto G
	case 8:
		goto H
	default:
	}
d:
	a0 = 1
	*B(p.Add(a, v(u(l0))+106)) = b(a0)
	g = 0
a:
	m.G0 = c + 96
	return g
c:
	return 0
g:
	aJ = *I(p.Add(a, u(h)))
	aK = *I(p.Add(a, v(u(h))+4))
	aL = *I(p.Add(a, v(u(h))+8))
	G = Fn65681(m, aJ, aK, aL)
	a = m.M
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	if aM == 2 {
		aN = *I(p.Add(a, v(u(e))+8))
		q = aN
		r = G
		goto e
	}
	aO = *I(p.Add(a, u(e)))
	aP = *I(p.Add(a, v(u(e))+4))
	aQ = *I(p.Add(a, v(u(e))+8))
	aR = Fn65681(m, aO, aP, aQ)
	a = m.M
	q = aR
	r = G
	goto e
h:
	P = N
	goto i
j:
	Q = O
	goto k
l:
	w = s
	goto m
n:
	x = t
	goto o
f:
	V = S
	W = n - o
	goto v
t:
	S = R * 12
	if y != z {
		goto f
	}
	if u(x) <= u(w) {
		goto f
	}
	T = S
	goto u
p:
	n = y
	goto q
r:
	o = z
	goto s
w:
	if s != t {
		k = l
		goto b
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	Y = *I(p.Add(a, v(u(c))+32))
	if d != 0 {
		goto I
	}
	Z = Y
J:
	aa = *I(p.Add(a, v(u(c))+68))
	ab = *I(p.Add(a, v(u(c))+28))
	if d != 0 {
		goto K
	}
	ac = ab
L:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	ae = *I(p.Add(a, v(u(c))+36))
	if d != 0 {
		goto M
	}
	af = ae
N:
	ag = Z*60 + ac*3600 + af
	if d != 0 {
		goto O
	}
	ah = X
P:
	if d != 0 {
		goto Q
	}
	ai = aa
R:
	if d != 0 {
		goto S
	}
	aj = ad
T:
	ak = ah*60 + ai*3600 + aj
	if u(ag) < u(ak) {
		goto U
	}
	if ag != ak {
		k = l
		goto b
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4)))
	am = *I(p.Add(a, v(u(c))+40))
	if d != 0 {
		goto V
	}
	an = am
W:
	if d != 0 {
		goto X
	}
	ao = al
Y:
	if u(ao) <= u(an) {
		k = l
		goto b
	}
U:
	k = l + -1
	goto b
I:
	Z = X
	goto J
K:
	ac = aa
	goto L
M:
	af = ad
	goto N
O:
	ah = Y
	goto P
Q:
	ai = ab
	goto R
S:
	aj = ae
	goto T
V:
	an = al
	goto W
X:
	ao = am
	goto Y
x:
	f = -1
	goto y
H:
	bd = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	be = j(*I(p.Add(a, v(u(c))+4)))
	g = (bd*1000000 + be) * base.I64_extend_i32_s(f)
	goto a
G:
	bc = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	g = bc * base.I64_extend_i32_s(f)
	goto a
F:
	ba = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	bb = base.I64_div_s(ba, j(60))
	g = bb * base.I64_extend_i32_s(f)
	goto a
E:
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	a9 = base.I64_div_s(a8, j(3600))
	g = a9 * base.I64_extend_i32_s(f)
	goto a
D:
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	a7 = base.I64_div_s(a6, j(86400))
	g = a7 * base.I64_extend_i32_s(f)
	goto a
C:
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	a5 = base.I64_div_s(a4, j(604800))
	g = a5 * base.I64_extend_i32_s(f)
	goto a
B:
	g = base.I64_extend_i32_s(k * f)
	goto a
A:
	aZ = base.I32_div_s(k, i(3))
	g = base.I64_extend_i32_s(aZ * f)
	goto a
z:
	aY = base.I32_div_s(k, i(12))
	g = base.I64_extend_i32_s(aY * f)
	goto a
}
func Fn12214(m *base.Module, l0 int32) int32 {
	a := m.M
	var K, e, L, N, O, r, f, g, l, s, P, Q, R, S, x, T i
	var U, V, c, W, X, Y, Z, aa, t, y, z, ab, ac, ad, ae, af i
	var ag, ah, ai, h, aj, A, ak, al, am, an, ao, C, ap, aq, ar, as i
	var at, au, av, aw, E, ax, ay, az, aA, aB, aC, aD, aE, n, aF, F i
	var aG, aH, aI, aJ, G, aK, o, aL, aM, aN, aO, aP, w, aQ, aR, k i
	var H, aS, q i
	var aT, aU, aV, aW, aX, aY j
	var aZ d
	K = m.G0
	e = K - 32
	m.G0 = e
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 1))))
	if L == 0 {
		goto g
	}
	q = 1
d:
	m.G0 = e + 32
	return q
g:
	N = *I(p.Add(a, v(u(l0))+8))
	if N == 0 {
		goto h
	}
	O = *I(p.Add(a, v(u(l0))+64))
	r = 0
	f = r
	g = O
	l = r
	s = r
i:
	P = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(P+f)), 0, 4))) = 0
	Q = *I(p.Add(a, v(u(l0))+12))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+f)), 0, 4)))
	switch R {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
		k = g
	case 4:
		goto m
	}
a:
	H = s + 1
	aS = *I(p.Add(a, v(u(l0))+8))
	if u(H) < u(aS) {
		f = f + 4
		g = k
		l = l + 20
		s = H
		goto i
	}
h:
	q = 0
	goto d
n:
	w = 1
	aQ = i(*B(p.Add(a, v(u(e))+28)))
	if aQ != w {
		q = w
		goto d
	}
	aR = *I(p.Add(a, v(u(e))+12))
	Fn9058(m, aR)
	a = m.M
	q = w
	goto d
c:
	aL = Fn11009(m, o)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	aN = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(aN+f)), 0, 4))) = aL
	aO = *I(p.Add(a, v(u(l0))+20))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aO+f)), 0, 4))) = aP
	k = g
	goto a
o:
	if ad != 0 {
		goto n
	}
	n = e + 12
	if n == c {
		goto p
	}
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if aF != 1 {
		goto q
	}
	F = 0
	*I(p.Add(a, v(u(c))+12)) = F
	*B(p.Add(a, v(u(c))+16)) = b(F)
	aG = *I(p.Add(a, u(c)))
	Fn9058(m, aG)
	a = m.M
	*J(p.Add(a, u(c))) = 0
q:
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 1))))
	*B(p.Add(a, v(u(c))+16)) = b(aH)
	aX = *J(p.Add(a, u(n)))
	*J(p.Add(a, u(c))) = aX
	aY = *J(p.Add(a, v(u(n))+8))
	*J(p.Add(a, v(u(c))+8)) = aY
	aI = 0
	*B(p.Add(a, v(u(n))+16)) = b(aI)
p:
	aJ = i(*B(p.Add(a, v(u(e))+28)))
	if aJ != 1 {
		o = c
		goto c
	}
	G = 0
	*I(p.Add(a, v(u(e))+24)) = G
	*B(p.Add(a, v(u(e))+28)) = b(G)
	aK = *I(p.Add(a, v(u(e))+12))
	Fn9058(m, aK)
	a = m.M
	o = c
	goto c
r:
	aE = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(aE+f)), 0, 4))) = 0
	k = g
	goto a
e:
	k = g + 8
	goto a
k:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(aw+f)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 128, 4)))
	aZ = m.T0[ay].(func(*base.Module, i) d)(m, E)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = aZ
	aA = *I(p.Add(a, v(u(l0))+72))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA+f)), 0, 4)))
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 106, 1))))
	if aC != 0 {
		k = g
		goto a
	}
	aD = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(aD+f)), 0, 4))) = g
	goto e
l:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(ao+f)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 132, 4)))
	aW = m.T0[aq].(func(*base.Module, i) j)(m, C)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = aW
	as = *I(p.Add(a, v(u(l0))+72))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as+f)), 0, 4)))
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(at)), 106, 1))))
	if au != 0 {
		k = g
		goto a
	}
	av = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(av+f)), 0, 4))) = g
	goto e
m:
	Fn12213(m, l0, s)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	k = g
	goto a
j:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(S+f)), 0, 4)))
	T = *I(p.Add(a, v(u(l0))+4))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 144, 4)))
	c = m.T0[V].(func(*base.Module, i, i) i)(m, x, T+l)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	X = *I(p.Add(a, v(u(l0))+72))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X+f)), 0, 4)))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 106, 1))))
	if Z != 0 {
		goto r
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(aa+f)), 0, 4)))
	if t == 0 {
		goto f
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if y == t {
		goto f
	}
	z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 1))) = b(z)
	*I(p.Add(a, v(u(e))+24)) = z
	*I(p.Add(a, v(u(e))+20)) = 15060140
	*J(p.Add(a, v(u(e))+12)) = 0
	ab = *I(p.Add(a, u(c)))
	ac = *I(p.Add(a, v(u(c))+4))
	ad = Fn28755(m, e+12, ab, ac, y, t, e+8)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto s
	}
	goto o
b:
	return 0
f:
	ai = *I(p.Add(a, v(u(l0))+4))
	h = ai + l
	if h == c {
		o = c
		goto c
	}
	if c == h {
		goto t
	}
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 1))))
	if aj != 1 {
		goto u
	}
	A = 0
	*I(p.Add(a, v(u(h))+12)) = A
	*B(p.Add(a, v(u(h))+16)) = b(A)
	ak = *I(p.Add(a, u(h)))
	Fn9058(m, ak)
	a = m.M
	*J(p.Add(a, u(h))) = 0
u:
	al = 0
	*B(p.Add(a, v(u(h))+16)) = b(al)
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, u(h))) = aU
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, v(u(h))+8)) = aV
t:
	am = *I(p.Add(a, v(u(l0))+4))
	o = am + l
	goto c
s:
	af = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 1))))
	if ag != 1 {
		goto v
	}
	ah = *I(p.Add(a, v(u(e))+12))
	Fn9058(m, ah)
	a = m.M
v:
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
	goto b
}
func Fn12262(m *base.Module, l0 int32) int64 {
	a := m.M
	var n, ag, c, A, ah, C, ai, aj, D, ak, al, am, an, E, ao, ap i
	var F, G, aq, o, ar, g, K, q, L, as, r, N, s, at, au, O i
	var av, aw, t, w, l, P, x, ax, Q, ay, R, S, az, aA, aB, aC i
	var aD, T, aE, aF, aG, aH, aI, V, aJ, aK, aL, aM, W, aN, aO, aP i
	var aQ, X, aR, aS, aT, aU, aV, Y, aW, aX, aY, aZ, a0, Z, a1, a2 i
	var a3, aa, a4 i
	var e, f, ab, ac, ad, y, ae, af, z, a5, a6 j
	var a7 d
	_, _, _, _ = aT, aY, a5, a7
	n = 0
	ag = m.G0
	c = ag - 896
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 1))) = b(n)
	A = 766
	*I(p.Add(a, v(u(c))+120)) = A
	*I(p.Add(a, v(u(c))+116)) = 15060140
	*I(p.Add(a, v(u(c))+112)) = A
	*I(p.Add(a, v(u(c))+108)) = c + 128
	*I(p.Add(a, v(u(c))+72)) = n
	*I(p.Add(a, v(u(c))+68)) = c + 72
	*I(p.Add(a, v(u(c))+60)) = 9
	*B(p.Add(a, v(u(c))+64)) = b(n)
	*J(p.Add(a, v(u(c))+52)) = 1
	ah = m.G1
	C = ah + 384
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 132, 4)))
	e = m.T0[al].(func(*base.Module, i) j)(m, D)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *I(p.Add(a, v(u(l0))+116))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 106, 1))))
	if ao != 0 {
		goto g
	}
	if -1 < e {
		goto c
	}
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 107, 1))))
	if ap&1 != 0 {
		goto c
	}
	F = 16
	G = c + F
	aq = m.G0
	o = aq - F
	m.G0 = o
	if -1 < e {
		f = e
		g = G
		goto h
	}
	ar = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))) = b(ar)
	f = 0 - e
	g = c + 17
h:
	K = Fn65655(m, o+15, f)
	a = m.M
	q = g + K
	if K&1 != 0 {
		goto i
	}
	r = q
	ad = f
j:
	if u(r) <= u(g) {
		goto k
	}
	N = r
	y = ad
l:
	s = N + -2
	ae = 100
	af = base.I64_div_u_s(y, ae)
	at = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(y-af*ae)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 2))) = h(at)
	if u(g) < u(s) {
		N = s
		y = af
		goto l
	}
k:
	au = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(au)
	m.G0 = o + 16
	O = *I(p.Add(a, u(C)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 1756, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 52, 4)))
	t = 1411
	w = 0
	l = -40
m:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(k[2]))), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(k[3]))), 0, 4)))
	if t < x {
		goto d
	}
	if P+x <= t {
		goto d
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 4, 4)))
	Q = 2
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax+(t-x)<<(uint(Q)%32)+w<<(uint(Q)%32))), 0, 4)))
	S = ay
n:
	*I(p.Add(a, v(u(c))+8)) = 315673
	*I(p.Add(a, u(c))) = 75743
	*I(p.Add(a, v(u(c))+4)) = c + 16
	Fn25222(m, O, 1, 1411, S, c)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
g:
	aA = 1
	*B(p.Add(a, v(u(l0))+106)) = b(aA)
e:
	m.G0 = c + 896
	return 0
a:
	a2 = i(m.ExcTag)
	a6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 1))))
	if a3 != 1 {
		goto o
	}
	aa = 0
	*I(p.Add(a, v(u(c))+120)) = aa
	*B(p.Add(a, v(u(c))+124)) = b(aa)
	a4 = *I(p.Add(a, v(u(c))+108))
	Fn9058(m, a4)
	a = m.M
o:
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(a6)
		m.ExcPending = 1
	}
	return 0
c:
	aB = 0
	*B(p.Add(a, v(u(l0))+106)) = b(aB)
	z = 0
p:
	if v(e) <= v(z) {
		goto f
	}
	aC = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ai, i(6288), 4)))))
	if aC != 0 {
		goto f
	}
	aD = *I(p.Add(a, v(u(l0))+116))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 4, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 84, 4)))
	aG = m.T0[aF].(func(*base.Module, i) i)(m, T)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	switch aG {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	default:
	case 4:
		goto t
	}
f:
	a0 = i(*B(p.Add(a, v(u(c))+124)))
	if a0 != 1 {
		goto e
	}
	Z = 0
	*I(p.Add(a, v(u(c))+120)) = Z
	*B(p.Add(a, v(u(c))+124)) = b(Z)
	a1 = *I(p.Add(a, v(u(c))+108))
	Fn9058(m, a1)
	a = m.M
	goto e
i:
	L = q + -1
	ab = 10
	ac = base.I64_div_u_s(f, ab)
	as = base.I32_wrap_i64(f-ac*ab) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))) = b(as)
	r = L
	ad = ac
	goto j
u:
	S = 433701
	goto n
d:
	R = l + 4
	if R != 0 {
		w = P + w
		l = R
		goto m
	}
	goto u
b:
	z = z + 1
	goto p
t:
	aV = *I(p.Add(a, v(u(l0))+116))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 4, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 152, 4)))
	aY = m.T0[aX].(func(*base.Module, i, i) i)(m, Y, c+52)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
q:
	aQ = *I(p.Add(a, v(u(l0))+116))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 4, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 144, 4)))
	aT = m.T0[aS].(func(*base.Module, i, i) i)(m, X, c+108)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
s:
	aM = *I(p.Add(a, v(u(l0))+116))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 4, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 132, 4)))
	a5 = m.T0[aO].(func(*base.Module, i) j)(m, W)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
r:
	aI = *I(p.Add(a, v(u(l0))+116))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 4, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 128, 4)))
	a7 = m.T0[aK].(func(*base.Module, i) d)(m, V)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn15652(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, c, K, r, L, N, O, P, Q, R, T, d, U, V, s, W i
	var X, t, Y, Z, aa, ab, ac, h, ad, w, ae, x, af, y, ag, ah i
	var f, ai, n, z, k, A, aj, C, g, D, ak, o, al, am, an, ao i
	var ap, aq, ar, e, as, E, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, F, aE, aF, aG, aH, l, aI, aJ, aK, aL, G, aM, q i
	var aN, aO, aP j
	_, _, _ = P, aa, ad
	H = m.G0
	c = H - 48
	m.G0 = c
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 848, 4)))
	if K != 0 {
		goto f
	}
	q = 0
c:
	m.G0 = c + 48
	return q
f:
	r = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))) = b(r)
	*I(p.Add(a, v(u(c))+40)) = r
	*I(p.Add(a, v(u(c))+36)) = 15060140
	*J(p.Add(a, v(u(c))+28)) = 0
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Fn26874(m, c+28, L, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	P = Fn28764(m, c+28, 1409169, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	d = Fn9782(m, c+16, R, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	V = 0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 17709708, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if X < V {
		goto g
	}
	t = d
h:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 108, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 48, 4)))
	aa = m.T0[Z].(func(*base.Module, i, i) i)(m, s, t)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *I(p.Add(a, u(d)))
	h = i(*S(p.Add(a, v(u(d))+11)))
	ad = base.B2i32(h < 0)
	if h < 0 {
		goto i
	}
	w = d
j:
	ae = *I(p.Add(a, v(u(d))+4))
	if h < 0 {
		goto k
	}
	x = h
l:
	Fn26874(m, c+28, w, x)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+848))
	ag = Fn9694(m, c+28)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	f = Fn9646(m, c+4, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	n = y + 64
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y+60)), 4, 4)))
	if z == 0 {
		goto d
	}
	k = z
	A = n
m:
	aj = Fn15126(m, k+16, f)
	a = m.M
	C = base.I32_extend8_s(aj)
	if C < 0 {
		goto n
	}
	g = k
o:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(k+i(u(C)>>29)&4)), 0, 4)))
	if D != 0 {
		k = D
		A = g
		goto m
	}
	if g == n {
		goto d
	}
	ak = Fn15126(m, f, g+16)
	a = m.M
	if -1 < base.I32_extend8_s(ak) {
		o = g
		goto p
	}
d:
	o = n
p:
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < al {
		goto q
	}
	am = *I(p.Add(a, u(f)))
	an = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, am, an&2147483647)
	a = m.M
q:
	ao = *I(p.Add(a, v(u(l0))+848))
	if o != ao+64 {
		goto r
	}
	l = 0
e:
	aI = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < aI {
		goto s
	}
	aJ = *I(p.Add(a, u(d)))
	aK = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, aJ, aK&2147483647)
	a = m.M
s:
	aL = i(*B(p.Add(a, v(u(c))+44)))
	if aL != 1 {
		q = l
		goto c
	}
	G = 0
	*I(p.Add(a, v(u(c))+40)) = G
	*B(p.Add(a, v(u(c))+44)) = b(G)
	aM = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, aM)
	a = m.M
	q = l
	goto c
t:
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aF {
		l = E
		goto e
	}
	aG = *I(p.Add(a, u(e)))
	aH = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, aG, aH&2147483647)
	a = m.M
	l = E
	goto e
b:
	aC = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))))
	if aD != 1 {
		goto u
	}
	F = 0
	*I(p.Add(a, v(u(c))+40)) = F
	*B(p.Add(a, v(u(c))+44)) = b(F)
	aE = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, aE)
	a = m.M
u:
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(aP)
		m.ExcPending = 1
	}
	return 0
a:
	ay = i(m.ExcTag)
	aO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < az {
		goto v
	}
	aA = *I(p.Add(a, u(d)))
	aB = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, aA, aB&2147483647)
	a = m.M
v:
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(aO)
		m.ExcPending = 1
	}
	goto b
g:
	t = W
	goto h
i:
	w = ac
	goto j
k:
	x = ae
	goto l
n:
	g = A
	goto o
r:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 28, 4)))
	aq = Fn9694(m, c+28)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	e = Fn9646(m, c+4, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	E = Fn15645(m, l0, ap, e)
	a = m.M
	at = m.ExcPending
	if at == 0 {
		goto t
	}
	au = i(m.ExcTag)
	aN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	av = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < av {
		goto w
	}
	aw = *I(p.Add(a, u(e)))
	ax = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, aw, ax&2147483647)
	a = m.M
w:
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(aN)
		m.ExcPending = 1
	}
	goto a
}
func Fn15653(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, c, K, r, L, N, O, P, Q, R, T, d, U, V, s, W i
	var X, t, Y, Z, aa, ab, ac, h, ad, w, ae, x, af, y, ag, ah i
	var f, ai, n, z, k, A, aj, C, g, D, ak, o, al, am, an, ao i
	var ap, aq, ar, e, as, E, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, F, aE, aF, aG, aH, l, aI, aJ, aK, aL, G, aM, q i
	var aN, aO, aP j
	_, _, _ = P, aa, ad
	H = m.G0
	c = H - 48
	m.G0 = c
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 848, 4)))
	if K != 0 {
		goto f
	}
	q = 0
c:
	m.G0 = c + 48
	return q
f:
	r = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))) = b(r)
	*I(p.Add(a, v(u(c))+40)) = r
	*I(p.Add(a, v(u(c))+36)) = 15060140
	*J(p.Add(a, v(u(c))+28)) = 0
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Fn26874(m, c+28, L, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	P = Fn28764(m, c+28, 1409169, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	d = Fn9782(m, c+16, R, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	V = 0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 17709708, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if X < V {
		goto g
	}
	t = d
h:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 108, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 48, 4)))
	aa = m.T0[Z].(func(*base.Module, i, i) i)(m, s, t)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *I(p.Add(a, u(d)))
	h = i(*S(p.Add(a, v(u(d))+11)))
	ad = base.B2i32(h < 0)
	if h < 0 {
		goto i
	}
	w = d
j:
	ae = *I(p.Add(a, v(u(d))+4))
	if h < 0 {
		goto k
	}
	x = h
l:
	Fn26874(m, c+28, w, x)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+848))
	ag = Fn9694(m, c+28)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	f = Fn9646(m, c+4, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	n = y + 76
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y+72)), 4, 4)))
	if z == 0 {
		goto d
	}
	k = z
	A = n
m:
	aj = Fn15126(m, k+16, f)
	a = m.M
	C = base.I32_extend8_s(aj)
	if C < 0 {
		goto n
	}
	g = k
o:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(k+i(u(C)>>29)&4)), 0, 4)))
	if D != 0 {
		k = D
		A = g
		goto m
	}
	if g == n {
		goto d
	}
	ak = Fn15126(m, f, g+16)
	a = m.M
	if -1 < base.I32_extend8_s(ak) {
		o = g
		goto p
	}
d:
	o = n
p:
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < al {
		goto q
	}
	am = *I(p.Add(a, u(f)))
	an = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, am, an&2147483647)
	a = m.M
q:
	ao = *I(p.Add(a, v(u(l0))+848))
	if o != ao+76 {
		goto r
	}
	l = 0
e:
	aI = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < aI {
		goto s
	}
	aJ = *I(p.Add(a, u(d)))
	aK = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, aJ, aK&2147483647)
	a = m.M
s:
	aL = i(*B(p.Add(a, v(u(c))+44)))
	if aL != 1 {
		q = l
		goto c
	}
	G = 0
	*I(p.Add(a, v(u(c))+40)) = G
	*B(p.Add(a, v(u(c))+44)) = b(G)
	aM = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, aM)
	a = m.M
	q = l
	goto c
t:
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aF {
		l = E
		goto e
	}
	aG = *I(p.Add(a, u(e)))
	aH = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, aG, aH&2147483647)
	a = m.M
	l = E
	goto e
b:
	aC = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))))
	if aD != 1 {
		goto u
	}
	F = 0
	*I(p.Add(a, v(u(c))+40)) = F
	*B(p.Add(a, v(u(c))+44)) = b(F)
	aE = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, aE)
	a = m.M
u:
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(aP)
		m.ExcPending = 1
	}
	return 0
a:
	ay = i(m.ExcTag)
	aO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < az {
		goto v
	}
	aA = *I(p.Add(a, u(d)))
	aB = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, aA, aB&2147483647)
	a = m.M
v:
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(aO)
		m.ExcPending = 1
	}
	goto b
g:
	t = W
	goto h
i:
	w = ac
	goto j
k:
	x = ae
	goto l
n:
	g = A
	goto o
r:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 28, 4)))
	aq = Fn9694(m, c+28)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	e = Fn9646(m, c+4, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	E = Fn15645(m, l0, ap, e)
	a = m.M
	at = m.ExcPending
	if at == 0 {
		goto t
	}
	au = i(m.ExcTag)
	aN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	av = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < av {
		goto w
	}
	aw = *I(p.Add(a, u(e)))
	ax = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, aw, ax&2147483647)
	a = m.M
w:
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(aN)
		m.ExcPending = 1
	}
	goto a
}
func Fn15659(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var V, c, W, X, Y, e, Z, o, C, aa, D, ab, E, ac, ad, ae i
	var af, ag, ah, d, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at i
	var au, av, aw, ax, ay, az, q, F, l, G, aA, J, f, K, aB, r i
	var aC, aD, aE, aF, aG, aH, aI, aJ, s, t, g, w, L, aK, x, y i
	var aL, z, N, aM, O, aN, P, aO, Q, A, n, R, aP, T, U, aQ i
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 i
	var a6, a7, a8 j
	V = m.G0
	c = V - 80
	m.G0 = c
	W = i(*B(p.Add(a, base.MemoryEA(m, 0, 17822428, 1))))
	if W != 1 {
		goto j
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 853, 1))))
	if X&1 == 0 {
		goto k
	}
j:
	Y = 257
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 2))) = h(Y)
d:
	m.G0 = c + 80
	return
k:
	e = Fn9782(m, c+56, l2, l3)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	o = *I(p.Add(a, v(u(l1))+848))
	if o != 0 {
		goto l
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 872, 4)))
	if C != 0 {
		E = C
		goto e
	}
	aa = m.G1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(aa+384)), 0, 4)))
	if D != 0 {
		E = D
		goto e
	}
	ab = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 2))) = h(ab)
a:
	a3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < a3 {
		goto d
	}
	a4 = *I(p.Add(a, u(e)))
	a5 = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, a4, a5&2147483647)
	a = m.M
	goto d
b:
	return
f:
	aZ = i(*B(p.Add(a, v(u(c))+52)))
	if aZ != 1 {
		goto a
	}
	*I(p.Add(a, v(u(c))+8)) = 9969724
	a0 = *I(p.Add(a, v(u(c))+44))
	Fn15035(m, a0+776, c+8)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto m
	}
	goto a
n:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	if s == t {
		n = s
		goto g
	}
	g = s
o:
	w = g + 8
	L = 0
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 47, 1))))
	if x < L {
		goto p
	}
	y = x
q:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if z < 0 {
		goto r
	}
	N = z
s:
	if y != N {
		Q = L
		goto t
	}
	aM = *I(p.Add(a, v(u(w))+36))
	if x < 0 {
		goto u
	}
	O = g + 44
v:
	aN = *I(p.Add(a, u(e)))
	if z < 0 {
		goto w
	}
	P = e
x:
	aO = Fn9463(m, O, P, y)
	a = m.M
	Q = base.B2i32(aO == 0)
t:
	if Q != 0 {
		n = g
		goto g
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if A != t {
		g = A
		goto o
	}
	n = A
g:
	if n != t {
		goto y
	}
	R = 0
	T = R
	U = R
z:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))) = b(U)
	*B(p.Add(a, u(l0))) = b(T)
	aQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 35, 1))))
	if -1 < aQ {
		goto A
	}
	aR = *I(p.Add(a, v(u(d))+24))
	aS = *I(p.Add(a, v(u(d))+32))
	Fn9018(m, aR, aS&2147483647)
	a = m.M
A:
	aT = i(*S(p.Add(a, v(u(d))+23)))
	if -1 < aT {
		goto B
	}
	aU = *I(p.Add(a, v(u(d))+12))
	aV = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, aU, aV&2147483647)
	a = m.M
B:
	aW = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < aW {
		goto C
	}
	aX = *I(p.Add(a, u(d)))
	aY = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, aX, aY&2147483647)
	a = m.M
C:
	goto f
D:
	aG = *I(p.Add(a, v(u(l1))+848))
	if r == aG+108 {
		goto E
	}
	aH = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(aH)
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 28, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))) = b(aI)
	goto a
h:
	aC = i(m.ExcTag)
	a8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aD {
		goto F
	}
	aE = *I(p.Add(a, u(e)))
	aF = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, aE, aF&2147483647)
	a = m.M
F:
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(a8)
		m.ExcPending = 1
	}
	goto b
l:
	q = o + 108
	F = *I(p.Add(a, base.MemoryEA(m, v(u(o+104)), 4, 4)))
	if F == 0 {
		goto i
	}
	l = F
	G = q
G:
	aA = Fn15126(m, l+16, e)
	a = m.M
	J = base.I32_extend8_s(aA)
	if J < 0 {
		goto H
	}
	f = l
I:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(u(J)>>29)&4)), 0, 4)))
	if K != 0 {
		l = K
		G = f
		goto G
	}
	if f == q {
		goto i
	}
	aB = Fn15126(m, e, f+16)
	a = m.M
	if -1 < base.I32_extend8_s(aB) {
		r = f
		goto J
	}
i:
	r = q
J:
	goto D
e:
	ac = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 1))) = b(ac)
	*I(p.Add(a, v(u(c))+48)) = 1
	*I(p.Add(a, v(u(c))+44)) = E
	ad = Fn15792(m, c+44, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	if ad != 0 {
		goto K
	}
	af = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 2))) = h(af)
	goto f
c:
	av = i(m.ExcTag)
	a7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 1))))
	if aw != 1 {
		goto L
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = 9969724
	ax = *I(p.Add(a, v(u(c))+44))
	Fn15035(m, ax+776, c+76)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto M
	}
L:
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(a7)
		m.ExcPending = 1
	}
	goto h
K:
	ag = *I(p.Add(a, v(u(l1))+196))
	ah = *I(p.Add(a, v(u(l1))+820))
	d = Fn15509(m, c+8, l1+100, ag, l1+564, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	aj = *I(p.Add(a, k[4]))
	Fn15124(m, c+68, aj, d)
	a = m.M
	ak = m.ExcPending
	if ak == 0 {
		goto n
	}
	al = i(m.ExcTag)
	a6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 35, 1))))
	if -1 < am {
		goto N
	}
	an = *I(p.Add(a, v(u(d))+24))
	ao = *I(p.Add(a, v(u(d))+32))
	Fn9018(m, an, ao&2147483647)
	a = m.M
N:
	ap = i(*S(p.Add(a, v(u(d))+23)))
	if -1 < ap {
		goto O
	}
	aq = *I(p.Add(a, v(u(d))+12))
	ar = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, aq, ar&2147483647)
	a = m.M
O:
	as = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < as {
		goto P
	}
	at = *I(p.Add(a, u(d)))
	au = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, at, au&2147483647)
	a = m.M
P:
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(a6)
		m.ExcPending = 1
	}
	goto c
M:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	f = G
	goto I
E:
	aJ = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 2))) = h(aJ)
	goto a
p:
	y = aK
	goto q
r:
	N = aL
	goto s
u:
	O = aM
	goto v
w:
	P = aN
	goto x
y:
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 56, 1))))
	T = 1
	U = aP
	goto z
m:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn16146(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, C, c, D, E, F, l, n, G, o, H, K, L, N, O, P i
	var Q, R, T, U, V, W, X, Y, Z, aa, ab, ac, ad, q, r, ae i
	var af, ag, ah, ai, aj, ak, e, f, d, s, g, al, t, am, w, x i
	var an, ao, ap, aq, y, ar, as, at, z, au, av, aw, ax, ay, A, az i
	var aA, aB, aC, aD j
	_, _, _, _, _ = H, L, P, R, U
	h = 0
	C = m.G0
	c = C - 64
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 1))) = b(h)
	*I(p.Add(a, v(u(c))+56)) = h
	*I(p.Add(a, v(u(c))+52)) = 15060140
	*J(p.Add(a, v(u(c))+44)) = 0
	Fn16127(m, l0, c+44, l1, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4260, 4)))
	Fn15659(m, c+32, E, 828429, 25)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = i(*B(p.Add(a, v(u(c))+32)))
	if l != 0 {
		goto g
	}
	n = c + 40
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+32)) = 0
	G = *I(p.Add(a, v(u(l0))+1024))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	switch o + -84 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	default:
	}
	switch o + -142 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
c:
	Y = *I(p.Add(a, v(u(c))+32))
	Z = i(*S(p.Add(a, v(u(c))+43)))
	aa = Fn11009(m, c+44)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	*I(p.Add(a, v(u(c))+20)) = aa
	if Z < 0 {
		goto m
	}
	q = c + 32
n:
	*I(p.Add(a, v(u(c))+16)) = q
	if ad < 0 {
		goto o
	}
	r = l2
p:
	*I(p.Add(a, v(u(c))+24)) = r
	Fn52178(m, 4006, 0, c+16)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	av = i(*S(p.Add(a, v(u(c))+43)))
	if -1 < av {
		goto d
	}
	aw = *I(p.Add(a, v(u(c))+32))
	ax = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, aw, ax&2147483647)
	a = m.M
d:
	ay = i(*B(p.Add(a, v(u(c))+60)))
	if ay != 1 {
		goto q
	}
	A = 0
	*I(p.Add(a, v(u(c))+56)) = A
	*B(p.Add(a, v(u(c))+60)) = b(A)
	az = *I(p.Add(a, v(u(c))+44))
	Fn9058(m, az)
	a = m.M
q:
	m.G0 = c + 64
	return l ^ 1
a:
	as = i(m.ExcTag)
	aD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 1))))
	if at != 1 {
		goto r
	}
	z = 0
	*I(p.Add(a, v(u(c))+56)) = z
	*B(p.Add(a, v(u(c))+60)) = b(z)
	au = *I(p.Add(a, v(u(c))+44))
	Fn9058(m, au)
	a = m.M
r:
	{
		m.ExcTag = u(as)
		m.ExcVals[0] = v(aD)
		m.ExcPending = 1
	}
	return 0
g:
	aj = *I(p.Add(a, v(u(l0))+1756))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 52, 4)))
	e = 4005
	f = 0
	d = -40
s:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[2]))), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[3]))), 0, 4)))
	if e < g {
		goto e
	}
	if s+g <= e {
		goto e
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4)))
	t = 2
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al+(e-g)<<(uint(t)%32)+f<<(uint(t)%32))), 0, 4)))
	x = am
t:
	an = Fn11009(m, c+44)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aq = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	*I(p.Add(a, u(c))) = an
	if aq < 0 {
		goto u
	}
	y = l2
v:
	*I(p.Add(a, v(u(c))+4)) = y
	Fn25222(m, l0, 1, 4005, x, c)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto d
b:
	af = i(m.ExcTag)
	aC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ag = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < ag {
		goto w
	}
	ah = *I(p.Add(a, v(u(c))+32))
	ai = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, ah, ai&2147483647)
	a = m.M
w:
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(aC)
		m.ExcPending = 1
	}
	goto a
f:
	X = 0
	*B(p.Add(a, v(u(c))+41)) = b(X)
	goto c
l:
	U = 0
	V = i(*B(p.Add(a, base.MemoryEA(m, 0, 932087, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 1))) = b(V)
	W = 9
	*B(p.Add(a, v(u(c))+43)) = b(W)
	aB = *J(p.Add(a, k[5]))
	*J(p.Add(a, v(u(c))+32)) = aB
	goto f
k:
	R = Fn7950(m, c+32, 932089, 11)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	goto c
j:
	P = Fn7950(m, c+32, 827957, 11)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	goto c
i:
	L = 0
	N = i(*B(p.Add(a, base.MemoryEA(m, 0, 827938, 1))))
	*B(p.Add(a, u(n))) = b(N)
	O = 9
	*B(p.Add(a, v(u(c))+43)) = b(O)
	aA = *J(p.Add(a, k[6]))
	*J(p.Add(a, v(u(c))+32)) = aA
	goto f
h:
	H = Fn7950(m, c+32, 827945, 11)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	goto c
m:
	q = Y
	goto n
o:
	r = ac
	goto p
x:
	x = 433701
	goto t
e:
	w = d + 4
	if w != 0 {
		f = s + f
		d = w
		goto s
	}
	goto x
u:
	y = ap
	goto v
}
func Fn16214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, D, c, E, F, G, H, d, o, K, L, N, O, P, Q, R i
	var S, T, U, V, W, f, X, q, Y, Z, aa, ab, ac, ad, ae, af i
	var ag, ah, ai, aj, r, g, e, h, ak, s, t, w, al, am, an, ao i
	var x, ap, aq, ar, as, at, au, k, l, y, av, aw, ax, ay, z, az i
	var aA, aB, aC, aD, A, aE, aF, C, aG i
	var aH j
	_, _, _, _ = R, T, aa, aA
	n = 0
	D = m.G0
	c = D - 544
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 540, 1))) = b(n)
	*I(p.Add(a, v(u(c))+536)) = n
	*I(p.Add(a, v(u(c))+532)) = 15060140
	*J(p.Add(a, v(u(c))+524)) = 0
	if l2 != 0 {
		goto g
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 108, 4)))
	G = m.T0[F].(func(*base.Module, i) i)(m, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	d = G
h:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if o == 0 {
		goto i
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 106, 1))))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if K&L != 0 {
		goto b
	}
f:
	V = *I(p.Add(a, u(l1)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 308, 4)))
	f = m.T0[W].(func(*base.Module, i) i)(m, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	q = c + 524
	Y = *I(p.Add(a, u(l1)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 76, 4)))
	aa = m.T0[Z].(func(*base.Module, i, i, i) i)(m, l1, q, q)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *I(p.Add(a, u(l1)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 152, 4)))
	ae = m.T0[ad].(func(*base.Module, i) i)(m, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto c
	}
	ag = *I(p.Add(a, u(l1)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 168, 4)))
	ai = m.T0[ah].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 254 {
		goto c
	}
	r = *I(p.Add(a, v(u(c))+528))
	if r == 0 {
		goto c
	}
	g = *I(p.Add(a, v(u(c))+524))
	e = g + r
j:
	if u(e) <= u(g) {
		s = e
		goto k
	}
	h = e + -1
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if ak == 0 {
		e = h
		goto j
	}
	s = h
k:
	*I(p.Add(a, v(u(c))+528)) = s - g + 1
c:
	if l3 == 0 {
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 88, 4)))
	if u(t) < 2 {
		goto d
	}
	w = *I(p.Add(a, v(u(c))+524))
	al = *I(p.Add(a, v(u(c))+528))
	am = base.I32_div_u_s(d, t)
	an = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 108, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 16, 4)))
	x = m.T0[ao].(func(*base.Module, i, i, i, i) i)(m, f, w, w+al, am)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *I(p.Add(a, v(u(c))+528))
	if u(aq) <= u(x) {
		goto d
	}
	*I(p.Add(a, v(u(c))+528)) = x
d:
	ar = *I(p.Add(a, u(l1)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 108, 4)))
	at = m.T0[as].(func(*base.Module, i) i)(m, l1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(c))+528))
	if u(at) <= u(d) {
		y = k
		goto l
	}
	if u(d) < u(k) {
		goto m
	}
	l = k
n:
	*I(p.Add(a, v(u(c))+528)) = l
	y = l
l:
	av = *I(p.Add(a, v(u(c))+524))
	aw = *I(p.Add(a, v(u(c))+532))
	ax = Fn25226(m, c+8, 512, av, y, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+520)) = ax
	z = c + 8
	az = Fn9478(m, z)
	a = m.M
	aA = Fn28764(m, l0, z, az)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aF = i(*B(p.Add(a, v(u(c))+540)))
	if aF != 1 {
		goto e
	}
	C = 0
	*I(p.Add(a, v(u(c))+536)) = C
	*B(p.Add(a, v(u(c))+540)) = b(C)
	aG = *I(p.Add(a, v(u(c))+524))
	Fn9058(m, aG)
	a = m.M
e:
	m.G0 = c + 544
	return
a:
	aC = i(m.ExcTag)
	aH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 540, 1))))
	if aD != 1 {
		goto o
	}
	A = 0
	*I(p.Add(a, v(u(c))+536)) = A
	*B(p.Add(a, v(u(c))+540)) = b(A)
	aE = *I(p.Add(a, v(u(c))+524))
	Fn9058(m, aE)
	a = m.M
o:
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(aH)
		m.ExcPending = 1
	}
	return
p:
	T = Fn28764(m, l0, 1016441, 3)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto e
g:
	if l1 == 0 {
		goto p
	}
	d = l2
	goto h
b:
	R = Fn28764(m, l0, 878768, 4)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto e
i:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	if N != 1 {
		goto q
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 17, 1))))
	if O == 0 {
		goto f
	}
	goto b
q:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 1690, 1))))
	if Q != 1 {
		goto f
	}
	goto b
m:
	l = d
	goto n
}
func Fn16999(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, s, c, t, w, x, y, z, A, C, D, E, F, G, l, H i
	var K, L, N, d, O, P, Q, f, R, n, S, T, U, g, o, V i
	var W, X, Y, Z, aa, q, ab, e, ac, h, ad, ae, af, ag, ah, ai i
	var r, aj i
	var ak, al j
	k = 0
	s = m.G0
	c = s - 64
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 1))) = b(k)
	*I(p.Add(a, v(u(c))+56)) = k
	*I(p.Add(a, v(u(c))+52)) = 15060140
	*J(p.Add(a, v(u(c))+44)) = 0
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 84, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto e
	}
	*I(p.Add(a, v(u(c))+16)) = l3
	Fn52178(m, 3037, 0, c+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 0
	*J(p.Add(a, u(l0))) = 0
b:
	ai = i(*B(p.Add(a, v(u(c))+60)))
	if ai != 1 {
		goto f
	}
	r = 0
	*I(p.Add(a, v(u(c))+56)) = r
	*B(p.Add(a, v(u(c))+60)) = b(r)
	aj = *I(p.Add(a, v(u(c))+44))
	Fn9058(m, aj)
	a = m.M
f:
	m.G0 = c + 64
	return
g:
	e = *I(p.Add(a, v(u(c))+32))
	if S != 0 {
		goto h
	}
	ac = *I(p.Add(a, v(u(c))+36))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = ac
	*I(p.Add(a, v(u(l0))+4)) = e
	*I(p.Add(a, u(l0))) = 2
c:
	ag = Fn46843(m, d)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto d
	}
	Fn9018(m, ag, 48)
	a = m.M
	goto b
a:
	Z = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 1))))
	if aa != 1 {
		goto i
	}
	q = 0
	*I(p.Add(a, v(u(c))+56)) = q
	*B(p.Add(a, v(u(c))+60)) = b(q)
	ab = *I(p.Add(a, v(u(c))+44))
	Fn9058(m, ab)
	a = m.M
i:
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
d:
	return
e:
	A = *I(p.Add(a, u(l1)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 244, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 0
		*J(p.Add(a, u(l0))) = 1
		goto b
	}
	F = *I(p.Add(a, u(l1)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 144, 4)))
	l = m.T0[G].(func(*base.Module, i, i) i)(m, l1, c+44)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8964, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 72, 4)))
	if L == 3 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 0
		*J(p.Add(a, u(l0))) = 0
		goto b
	}
	if l != 0 {
		goto j
	}
	*I(p.Add(a, u(c))) = l3
	Fn52178(m, 3037, 0, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 0
	*J(p.Add(a, u(l0))) = 0
	goto b
j:
	d = Fn9012(m, 48)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = m.G1
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P+384)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = f
	base.MemoryFill(m, d+4, i(0), i(40))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4))) = R
	*I(p.Add(a, v(u(f))+184)) = d
	*I(p.Add(a, v(u(c))+40)) = d
	n = 0
	*I(p.Add(a, v(u(c))+36)) = n
	*I(p.Add(a, v(u(c))+32)) = n
	S = Fn36553(m, l2, l3, l, c+36, c+32, 0)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		goto g
	}
	U = i(m.ExcTag)
	ak = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	o = 0
	*I(p.Add(a, v(u(c))+32)) = o
	if g == o {
		goto k
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	m.T0[W].(func(*base.Module, i))(m, g)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto d
	}
k:
	Fn17000(m, c+40, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(ak)
		m.ExcPending = 1
	}
	goto a
h:
	h = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = h
	*J(p.Add(a, u(l0))) = 0
	*I(p.Add(a, v(u(c))+32)) = h
	if e == h {
		goto c
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 4, 4)))
	m.T0[ae].(func(*base.Module, i))(m, e)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto d
	}
	goto c
	goto c
}
func Fn17279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, ac, ad, ae, af, h, z, ag, d, ah, A, C, f, ai, D, E i
	var n, aj, ak, q, k, o, F, al, am, G, H, an, ao, ap, aq, K i
	var ar, L, as, at, N, O, au, av, P, aw, e, ax, l, ay, r, az i
	var Q, s, R, t, aA, aB, aC, T, aD, U, V, W, c, X, Y, w i
	var aE, aF, aG, aH, aI, aJ, aK, Z, aL, aM, aa, aN, aO, aP, ab, x i
	var aQ, y j
	_, _, _, _ = ah, an, ap, ay
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2+l3<<2)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 188, 4)))
	aQ = m.T0[ad].(func(*base.Module, i) j)(m, g)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 704, 4)))
	h = af + l3<<3
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if aQ&-2305843009213693953 != 0 {
		goto h
	}
	if z&255 == 0 {
		goto b
	}
i:
	x = 0
c:
	return x
a:
	return 0
d:
	aE = *I(p.Add(a, u(g)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 144, 4)))
	aG = m.T0[aF].(func(*base.Module, i, i) i)(m, g, l0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 72, 4)))
	if aJ != 3 {
		goto j
	}
	return 1
e:
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 8))) = y
	*J(p.Add(a, v(u(c))+52)) = 1099511628032
	X = 18399584
	*I(p.Add(a, v(u(c))+48)) = X
	*I(p.Add(a, v(u(c))+44)) = X
	Y = 0
	*I(p.Add(a, v(u(c))+40)) = Y
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4))) = 4192
	w = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, u(c))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 8))) = y
	*B(p.Add(a, base.MemoryEA(m, v(u(c+68)), 0, 1))) = b(Y)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = w
	goto d
f:
	*I(p.Add(a, v(u(l0))+32)) = W + 1
	c = V
	goto e
k:
	au = *I(p.Add(a, v(u(l0))+28))
	av = *I(p.Add(a, v(u(l0))+24))
	if av < 0 {
		goto l
	}
	P = l0 + 28
m:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	e = P + aw*84
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	l = *I(p.Add(a, v(u(e))+4))
	ay = base.B2i32(l < 0)
	if l < 0 {
		goto n
	}
	r = l
o:
	if r == 0 {
		U = l
		goto p
	}
	az = *I(p.Add(a, v(u(e))+8))
	if l < 0 {
		goto q
	}
	Q = e + 8
r:
	s = Q
	R = r << 2
s:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	aA = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 31, 1))))
	if -1 < aA {
		goto t
	}
	aB = *I(p.Add(a, v(u(t))+20))
	aC = *I(p.Add(a, v(u(t))+28))
	Fn9018(m, aB, aC&2147483647)
	a = m.M
t:
	T = R + -4
	if T != 0 {
		s = s + 4
		R = T
		goto s
	}
	aD = *I(p.Add(a, v(u(e))+4))
	U = aD
p:
	if U < 0 {
		goto u
	}
	*I(p.Add(a, v(u(e))+4)) = 0
v:
	Fn52153(m, e+40)
	a = m.M
	goto d
b:
	ag = *I(p.Add(a, v(u(l0))+32))
	d = *I(p.Add(a, v(u(l0))+24))
	ah = base.B2i32(d < 0)
	if d < 0 {
		goto w
	}
	A = d
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4))) = A
	C = *I(p.Add(a, v(u(l0))+32))
	if d < 0 {
		goto y
	}
	f = d
z:
	ai = *I(p.Add(a, v(u(l0))+36))
	if -1 < d {
		goto A
	}
	D = ai
B:
	if f != D {
		goto g
	}
	E = 1
	if f < E {
		goto g
	}
	n = Fn52206(m, f*168, 16)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if n == 0 {
		x = E
		goto c
	}
	ak = *I(p.Add(a, v(u(l0))+32))
	q = *I(p.Add(a, v(u(l0))+24))
	if q < 0 {
		goto C
	}
	k = q
D:
	if k == 0 {
		L = q
		goto E
	}
	o = 0
	F = k
F:
	al = *I(p.Add(a, v(u(l0))+28))
	am = *I(p.Add(a, v(u(l0))+24))
	if am < 0 {
		goto G
	}
	G = l0 + 28
H:
	H = G + o
	an = Fn17280(m, n+o, H)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = Fn17281(m, H)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	K = F + -1
	if K != 0 {
		o = o + 84
		F = K
		goto F
	}
	ar = *I(p.Add(a, v(u(l0))+24))
	L = ar
E:
	if -1 < L {
		goto I
	}
	as = *I(p.Add(a, v(u(l0))+28))
	Fn9058(m, as)
	a = m.M
I:
	*I(p.Add(a, v(u(l0))+36)) = f << 1
	*I(p.Add(a, v(u(l0))+28)) = n
	*I(p.Add(a, v(u(l0))+24)) = -1
	V = n + k*84
	W = k
	goto f
h:
	if z&255 != 0 {
		goto k
	}
	goto b
w:
	A = ag
	goto x
g:
	at = *I(p.Add(a, v(u(l0))+28))
	if d < 0 {
		goto J
	}
	N = l0 + 28
K:
	O = N + f*84
	if d < 0 {
		V = O
		W = C
		goto f
	}
	*I(p.Add(a, v(u(l0))+24)) = d + 1
	c = O
	goto e
y:
	f = C
	goto z
A:
	D = 8
	goto B
C:
	k = ak
	goto D
G:
	G = al
	goto H
J:
	N = at
	goto K
l:
	P = au
	goto m
n:
	r = ax
	goto o
q:
	Q = az
	goto r
u:
	*I(p.Add(a, v(u(e))+12)) = 0
	goto v
j:
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 106, 1))))
	if aK != 0 {
		ab = 2
		goto L
	}
	Z = 1
	aL = *I(p.Add(a, v(u(l0))+28))
	aM = *I(p.Add(a, v(u(l0))+24))
	if aM < 0 {
		goto M
	}
	aa = l0 + 28
N:
	aN = *I(p.Add(a, v(u(h))+4))
	aO = Fn17273(m, aG, l4, aa+aN*84)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 0 {
		x = Z
		goto c
	}
	ab = Z
L:
	*B(p.Add(a, u(h))) = b(ab)
	goto i
M:
	aa = aL
	goto N
}
func Fn18149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, aq, c, y, k, ar, as, at, au, av, aw, z, d, ax, A, ay i
	var C, az, aA, l, n, D, E, F, G, H, K, aB, L, aC, aD, aE i
	var aF, aG, aH, aI, N, aJ, aK, aL, aM, O, o, aN, aO, aP, q, r i
	var P, Q, R, T, U, V, W, s, aQ, aR, aS, aT, aU, aV, aW, f i
	var aX, aY, aZ, X, e, t, g, Y, Z, a0, aa, ab, ac, ad, w, ae i
	var af, ag, ah, a1, ai, x, aj, a2, a3, a4, a5, a6, a7, a8, ak, al i
	var am, an, ao, a9, ba, bb, bc, bd i
	var ap, be j
	_ = ax
	h = 0
	aq = m.G0
	c = aq - 48
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = h
	ap = 0
	*J(p.Add(a, u(l0))) = ap
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = h
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))) = b(h)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = ap
	if u(l2) < 4 {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	k = l1 + 256
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 144, 4)))
	at = m.T0[as].(func(*base.Module, i, i) i)(m, y, k)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = Fn18152(m, at, c+32, l5, 256)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto b
	}
	z = *I(p.Add(a, v(u(c))+36))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	ax = base.B2i32(d < 0)
	if d < 0 {
		goto g
	}
	A = d
h:
	if A != 4 {
		goto i
	}
	ay = *I(p.Add(a, v(u(c))+32))
	if d < 0 {
		goto j
	}
	C = c + 32
k:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if az == 1717857128 {
		goto l
	}
i:
	if -1 < d {
		goto c
	}
	if z != 11 {
		goto c
	}
	aA = *I(p.Add(a, v(u(c))+32))
	l = aA
	n = 519727
	D = 11
m:
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if E != F {
		goto n
	}
	G = 1
	H = D + -1
	if H != 0 {
		l = l + G
		n = n + G
		D = H
		goto m
	}
	K = 0
o:
	if K != 0 {
		goto c
	}
l:
	Fn15182(m, l0, c+32)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if l2 == 4 {
		goto b
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 144, 4)))
	aE = m.T0[aD].(func(*base.Module, i, i) i)(m, L, k)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = Fn18152(m, aE, c+32, l5, 256)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
	Fn15182(m, l0, c+32)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if u(l2) < 6 {
		goto b
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 144, 4)))
	aL = m.T0[aK].(func(*base.Module, i, i) i)(m, N, k)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	O = 256
	o = *I(p.Add(a, u(l0)))
	aN = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aN {
		s = O
		goto d
	}
	aO = *I(p.Add(a, v(u(o))+4))
	if aO != 11 {
		s = O
		goto d
	}
	aP = *I(p.Add(a, u(o)))
	q = aP
	r = 519727
	P = 11
p:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if Q != R {
		goto q
	}
	T = 1
	U = P + -1
	if U != 0 {
		q = q + T
		r = r + T
		P = U
		goto p
	}
	V = 0
r:
	if V != 0 {
		goto s
	}
	W = 6
t:
	s = W
d:
	aQ = Fn18152(m, aL, c+32, l5, s)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		goto b
	}
	Fn15182(m, l0, c+32)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *I(p.Add(a, u(l0)))
	aU = Fn18153(m, aT, 519727)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto b
	}
	aW = *I(p.Add(a, v(u(l0))+4))
	f = *I(p.Add(a, u(l0)))
	aX = base.I32_div_s(aW-f, i(12))
	if u(aX) < 3 {
		goto b
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	aZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 35, 1))))
	if aZ < 0 {
		goto u
	}
	X = f + 24
v:
	e = X
e:
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	g = e + 1
	Y = t & 255
	if Y == 32 {
		e = g
		goto e
	}
	if 4294967290 < u(t+-14) {
		e = g
		goto e
	}
	switch Y + -43 {
	case 0:
		Z = 1
		goto f
	default:
	case 2:
		goto w
	}
	aa = t
	ab = e + 0
	ac = 1
x:
	ad = aa + -48
	if 9 < u(ad) {
		x = 0
		goto y
	}
	w = ab + 1
	ae = ad
	af = 0
z:
	ag = 10
	ah = af*ag - ae
	a1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	ai = a1 + -48
	if u(ai) < u(ag) {
		w = w + 1
		ae = ai
		af = ah
		goto z
	}
	x = ah
y:
	if ac != 0 {
		goto A
	}
	aj = x
B:
	if 4294902759 < u(aj+-65536) {
		goto b
	}
	a2 = 1
	*B(p.Add(a, u(l5))) = b(a2)
	*I(p.Add(a, u(c))) = l4
	Fn52178(m, 3236, 0, c)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
b:
	bb = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < bb {
		goto C
	}
	bc = *I(p.Add(a, v(u(c))+32))
	bd = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, bc, bd&2147483647)
	a = m.M
C:
	m.G0 = c + 48
	return
D:
	ba = 1
	*B(p.Add(a, u(l5))) = b(ba)
	goto b
a:
	a5 = i(m.ExcTag)
	be = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < a6 {
		goto E
	}
	a7 = *I(p.Add(a, v(u(c))+32))
	a8 = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, a7, a8&2147483647)
	a = m.M
E:
	*I(p.Add(a, v(u(c))+32)) = l0
	ak = c + 32
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	if am == 0 {
		goto F
	}
	Fn14958(m, al, am)
	a = m.M
	an = *I(p.Add(a, u(ak)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 8, 4)))
	Fn9018(m, ao, a9-ao)
	a = m.M
F:
	{
		m.ExcTag = u(a5)
		m.ExcVals[0] = v(be)
		m.ExcPending = 1
	}
	return
c:
	*I(p.Add(a, v(u(c))+16)) = l4
	Fn52178(m, 3235, 0, c+16)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto D
g:
	A = z
	goto h
j:
	C = ay
	goto k
n:
	K = E - F
	goto o
q:
	V = Q - R
	goto r
s:
	W = 256
	goto t
u:
	X = aY
	goto v
f:
	a0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	aa = a0
	ab = g
	ac = Z
	goto x
w:
	Z = 0
	goto f
A:
	aj = 0 - x
	goto B
}
func Fn18286(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Y, c, Z, w, aa, ab, o, ac, ad, q, ae, af, r, ag, ah, ai i
	var aj, ak, x, al, am, an, ao, ap, aq, y, z, ar, f, as, A, at i
	var e, C, au, n, av, D, aw, s, E, ax, ay, F, az, aA, aB, G i
	var aC, aD, aE, H, K, L, aF, N, aG, aH, O, aI, aJ, aK, aL, aM i
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, P, aX, t, g, d i
	var h, aY, aZ, a0, a1, Q, l, R, T, V, W, X, a2, a3, a4 j
	_, _, _, _, _, _, _ = an, ax, aD, aG, aI, aN, aS
	Y = m.G0
	c = Y - 4768
	m.G0 = c
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 144, 4)))
	o = m.T0[ab].(func(*base.Module, i, i) i)(m, w, l1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if o == 0 {
		goto e
	}
	ad = m.G1
	q = ad + 384
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4260, 4)))
	r = Fn9646(m, c+16, 9359917)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 824, 4)))
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < ai {
		goto f
	}
	aj = *I(p.Add(a, u(r)))
	ak = *I(p.Add(a, v(u(r))+8))
	Fn9018(m, aj, ak&2147483647)
	a = m.M
f:
	if ah&512 != 0 {
		goto g
	}
e:
	x = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(x)
	if x == 0 {
		goto b
	}
h:
	g = 0
c:
	m.G0 = c + 4768
	return g
b:
	aV = *I(p.Add(a, v(u(l0))+44))
	aW = i(*B(p.Add(a, v(u(l0))+40)))
	if aW != 1 {
		goto i
	}
	P = 0
	*I(p.Add(a, v(u(l0))+36)) = P
	*B(p.Add(a, v(u(l0))+40)) = b(P)
	aX = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, aX)
	a = m.M
i:
	t = 0
	*B(p.Add(a, v(u(l0))+40)) = b(t)
	*I(p.Add(a, v(u(l0))+36)) = t
	*I(p.Add(a, v(u(l0))+28)) = t
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = aV
	g = l0 + 24
	goto c
g:
	al = Fn11009(m, o)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = Fn52070(m, c+4112, al, 17820240, 9359917, 132)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = Fn9750(m, c+4112)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		goto j
	}
	y = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(y)
	if y != 0 {
		goto h
	}
	goto b
a:
	return 0
j:
	z = 0
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	f = Fn52214(m, ar, 67108864, z)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if -1 < f {
		goto k
	}
	A = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(A)
	if A == 0 {
		goto b
	}
	g = z
	goto c
k:
	d = c + i(k[7])
	at = m.G0
	e = at - 64
	m.G0 = e
	C = Fn9122(m, f, e)
	a = m.M
	if C == 0 {
		goto l
	}
	au = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(au+28)), 0, 4))) = C
	s = -1
d:
	m.G0 = e + 64
	if s == 0 {
		goto m
	}
	E = 0
	ax = Fn52215(m, f, E)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	F = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(F)
	if F == 0 {
		goto b
	}
	g = E
	goto c
m:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4648, 4)))
	if az&57344 == 32768 {
		goto n
	}
	aA = Fn9694(m, o)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = aA
	G = 0
	Fn52178(m, 1085, G, c)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = Fn52215(m, f, 0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	H = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(H)
	if H == 0 {
		goto b
	}
	g = G
	goto c
l:
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8))) = h
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	*J(p.Add(a, v(u(d))+16)) = aY
	aZ = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, v(u(d))+8)) = aZ
	a0 = *J(p.Add(a, u(e)))
	*J(p.Add(a, u(d))) = a0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 8))) = h
	a1 = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8)))
	*J(p.Add(a, v(u(d))+48)) = a1
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 100, 4))) = n
	*I(p.Add(a, v(u(d))+84)) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[8]))), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[9]))), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[10]))), 0, 8))) = h
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 8)))
	l = 1000000000
	R = base.I64_div_u_s(Q, l)
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 8))) = R
	T = *J(p.Add(a, v(u(e))+48))
	V = base.I64_div_u_s(T, l)
	*J(p.Add(a, v(u(d))+88)) = V
	W = *J(p.Add(a, v(u(e))+40))
	X = base.I64_div_u_s(W, l)
	*J(p.Add(a, v(u(d))+72)) = X
	a2 = W - X*l
	*U(p.Add(a, v(u(d))+80)) = u(a2)
	a3 = T - V*l
	*U(p.Add(a, v(u(d))+96)) = u(a3)
	a4 = Q - R*l
	*U(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 4))) = u(a4)
	*I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[11]))), 0, 4))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[12]))), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[13]))), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 116, 8))) = h
	av = i(*B(p.Add(a, v(u(e))+16)))
	D = (av + -1) & 255
	if 8 < u(D) {
		s = n
		goto d
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(D<<2)), 9708236, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[14]))), 0, 4))) = aw
	s = n
	goto d
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4))) = 0
	K = l0 + 160
o:
	L = Fn52218(m, f, c+16, 4096, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	switch L + 1 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	aI = Fn28764(m, K, c+16, L)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *I(p.Add(a, v(u(l0))+164))
	aL = *I(p.Add(a, u(q)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 1504, 4)))
	if u(aK) <= u(aM) {
		goto o
	}
	aN = Fn52215(m, f, 0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *I(p.Add(a, u(q)))
	aQ = Fn18164(m, l0, aP, 408898)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	g = aQ
	goto c
q:
	aS = Fn52215(m, f, 0)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = 0
	*B(p.Add(a, v(u(l0))+106)) = b(aU)
	g = K
	goto c
p:
	N = 0
	aG = Fn52215(m, f, N)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	O = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(O)
	if O != 0 {
		g = N
		goto c
	}
	goto b
	goto b
}
func Fn19719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, e, ah, A, C, D, E, ai, F, q, aj, G, K, f, ak, L i
	var al, c, am, N, an, ao, O, P, ap, aq, ar, Q, r, as, at, s i
	var au, R, t, S, d, av, T, aw, ax, w, U, x, V, W, ay, X i
	var az, n, Y, aA, aB, aC, Z, y, aD, aE, aF, aa, z, ab, l i
	var o, aG, g, aH, aI, ac, ad, k, aJ, aK, ae, af j
	ag = m.G0
	e = ag - 32
	m.G0 = e
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	C = *I(p.Add(a, v(u(l3))+24))
	if A == C {
		goto c
	}
	D = A - C
	if u(D) < 3 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = ah
	E = 0
	Fn52178(m, 1582, E, e)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	l = E
b:
	m.G0 = e + 32
	return l
d:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if D != 1 {
		goto e
	}
	q = Fn9693(m, 128, F, 9685386)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if q == 0 {
		goto f
	}
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = o
	G = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4))) = G
	*I(p.Add(a, v(u(e))+24)) = 1089314
	K = 8
	f = Fn12992(m, q, e+K)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 8))) = 4294967301
	*I(p.Add(a, v(u(f))+44)) = 15078284
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 112, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 120, 8))) = o
	*I(p.Add(a, u(f))) = 9948728
	*B(p.Add(a, v(u(f))+98)) = b(K)
	*I(p.Add(a, v(u(f))+80)) = G
	ak = i(*B(p.Add(a, v(u(f))+107)))
	if ak&1 != 0 {
		goto g
	}
	*I(p.Add(a, v(u(f))+80)) = 2
g:
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 8)))
	L = 1
	*B(p.Add(a, v(u(f))+103)) = b(L)
	*B(p.Add(a, v(u(f))+64)) = b(L)
	*J(p.Add(a, v(u(f))+56)) = aG
	*I(p.Add(a, u(f))) = 10115432
f:
	al = *I(p.Add(a, v(u(l1))+12))
	c = Fn9693(m, 168, al, 9685386)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if c == 0 {
		l = c
		goto b
	}
	N = e + 16
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = g
	an = *I(p.Add(a, v(u(l3))+20))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	O = 2
	P = *I(p.Add(a, v(u(l3))+24))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(an+ao<<(uint(O)%32)+i(u(P)>>6)&67108860)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap+P&255<<(uint(O)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aH
	ar = 12
	aI = *J(p.Add(a, u(N)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+ar)), 0, 8))) = aI
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	Q = 15060140
	*I(p.Add(a, v(u(c))+44)) = Q
	r = 0
	*B(p.Add(a, v(u(c))+40)) = b(r)
	*I(p.Add(a, v(u(c))+36)) = r
	*I(p.Add(a, v(u(c))+32)) = Q
	*I(p.Add(a, v(u(c))+28)) = r
	*J(p.Add(a, v(u(c))+20)) = g
	*I(p.Add(a, u(c))) = 9948048
	as = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(as)
	at = 256
	*H(p.Add(a, v(u(c))+96)) = h(at)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = g
	s = 1
	*B(p.Add(a, v(u(c))+76)) = b(s)
	*J(p.Add(a, v(u(c))+68)) = g
	*B(p.Add(a, v(u(c))+64)) = b(s)
	*J(p.Add(a, v(u(c))+56)) = g
	au = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if au&4096 != 0 {
		goto h
	}
	R = 3
i:
	*I(p.Add(a, v(u(c))+52)) = R
	ac = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = ac
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = ac
	ad = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = ad
	t = 1
	*I(p.Add(a, v(u(c))+136)) = t
	*B(p.Add(a, v(u(c))+132)) = b(t)
	*I(p.Add(a, v(u(c))+128)) = 2
	S = 0
	*I(p.Add(a, v(u(c))+112)) = S
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = t
	*I(p.Add(a, v(u(c))+124)) = q
	*I(p.Add(a, v(u(c))+120)) = aq
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 1))) = b(S)
	*I(p.Add(a, u(c))) = 9854852
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = ad
	l = c
	goto b
a:
	return 0
e:
	d = Fn9693(m, 168, F, 9685386)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if d == 0 {
		l = d
		goto b
	}
	T = e + 16
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = k
	aw = *I(p.Add(a, v(u(l3))+20))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	w = 2
	U = aw + ax<<(uint(w)%32)
	x = *I(p.Add(a, v(u(l3))+24))
	V = 6
	W = 67108860
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(U+i(u(x)>>(uint(V)%32))&W)), 0, 4)))
	X = 255
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay+x&X<<(uint(w)%32))), 0, 4)))
	n = 1
	Y = x + n
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(U+i(u(Y)>>(uint(V)%32))&W)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA+Y&X<<(uint(w)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9941168
	aJ = *J(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 8))) = aJ
	aC = 12
	aK = *J(p.Add(a, u(T)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+aC)), 0, 8))) = aK
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4))) = 4
	Z = 15060140
	*I(p.Add(a, v(u(d))+44)) = Z
	y = 0
	*B(p.Add(a, v(u(d))+40)) = b(y)
	*I(p.Add(a, v(u(d))+36)) = y
	*I(p.Add(a, v(u(d))+32)) = Z
	*I(p.Add(a, v(u(d))+28)) = y
	*J(p.Add(a, v(u(d))+20)) = k
	*I(p.Add(a, u(d))) = 9948048
	aD = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 98, 1))) = b(aD)
	aE = 256
	*H(p.Add(a, v(u(d))+96)) = h(aE)
	*J(p.Add(a, v(u(d))+88)) = 4294967295
	*J(p.Add(a, v(u(d))+80)) = k
	*B(p.Add(a, v(u(d))+76)) = b(n)
	*J(p.Add(a, v(u(d))+68)) = k
	*B(p.Add(a, v(u(d))+64)) = b(n)
	*J(p.Add(a, v(u(d))+56)) = k
	aF = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if aF&4096 != 0 {
		goto j
	}
	aa = 3
k:
	*I(p.Add(a, v(u(d))+52)) = aa
	ae = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+104)), 0, 8))) = ae
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 99, 8))) = ae
	af = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 8))) = af
	z = 1
	*I(p.Add(a, v(u(d))+136)) = z
	*B(p.Add(a, v(u(d))+132)) = b(z)
	*I(p.Add(a, v(u(d))+128)) = 2
	ab = 0
	*I(p.Add(a, v(u(d))+112)) = ab
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 4))) = z
	*I(p.Add(a, v(u(d))+124)) = aB
	*I(p.Add(a, v(u(d))+120)) = az
	*J(p.Add(a, v(u(d))+48)) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 164, 1))) = b(ab)
	*I(p.Add(a, u(d))) = 9854852
	*I(p.Add(a, v(u(d))+116)) = d + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(d+152)), 0, 8))) = af
	l = d
	goto b
h:
	R = s
	goto i
j:
	aa = n
	goto k
}
func Fn20938(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, d, C, N, O, P, D, E, h, Q, R, t, S, T, U, V i
	var l, W, X, Y, Z, n, aa, ab, ac, ad, F, ae, af, ag, ah, c i
	var ai, aj, ak, o, al, w, am, an, ao, e, ap, aq, q, ar, x, as i
	var at, au, f, y, av, aw, ax, k, r, ay, z, az, aA, aB, g, aC i
	var A, G, aD, aE, aF, s i
	var aG, aH, H, K j
	L = m.G0
	d = L - 16
	m.G0 = d
	C = 1
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	O = Fn16390(m, N, 20000, d+15)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		s = C
		goto b
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 136, 8)))
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	*J(p.Add(a, v(u(D))+136)) = aG | aH
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if E == 0 {
		goto c
	}
	h = l0 + 36
	Q = Fn10068(m, E, l1, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		s = C
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if t == 0 {
		goto c
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 196, 4)))
	U = m.T0[T].(func(*base.Module, i) i)(m, t)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto h
	}
	l = *I(p.Add(a, u(h)))
	if l == 0 {
		goto c
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 116, 4)))
	Y = m.T0[X].(func(*base.Module, i) i)(m, l)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 2 {
		k = l
		goto d
	}
	n = *I(p.Add(a, u(h)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 84, 4)))
	ac = m.T0[ab].(func(*base.Module, i) i)(m, n)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 2 {
		goto i
	}
	F = Fn9798(m, 128)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if F == 0 {
		k = 0
		goto d
	}
	af = *I(p.Add(a, u(n)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 132, 4)))
	H = m.T0[ag].(func(*base.Module, i) j)(m, n)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	c = Fn12990(m, F)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	K = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = K
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = H
	*I(p.Add(a, u(c))) = 9948728
	ai = 8
	*B(p.Add(a, v(u(c))+98)) = b(ai)
	*I(p.Add(a, v(u(c))+80)) = 21
	if H < K {
		goto f
	}
	aj = i(*B(p.Add(a, v(u(c))+107)))
	if aj&1 != 0 {
		goto f
	}
	*I(p.Add(a, v(u(c))+80)) = 22
f:
	ak = 1
	*B(p.Add(a, v(u(c))+103)) = b(ak)
	k = c
d:
	r = *I(p.Add(a, v(u(l1))+8))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	z = *I(p.Add(a, v(u(r))+4))
	if u(ay-z) < 24 {
		goto j
	}
	*I(p.Add(a, v(u(r))+4)) = z + 24
	g = z
k:
	if g != 0 {
		goto l
	}
e:
	s = 1
b:
	m.G0 = d + 16
	return s
a:
	return 0
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 4))) = G
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = A
	aD = *I(p.Add(a, v(u(l1))+52))
	aE = Fn20939(m, aD+16, d+8)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	s = aE
	goto b
l:
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = 0
	*I(p.Add(a, v(u(g))+4)) = k
	aC = *I(p.Add(a, v(u(l0))+32))
	*I(p.Add(a, u(g))) = aC
	A = g
	G = base.B2i32(k == 0)
	goto g
c:
	k = 0
	goto d
i:
	aw = *I(p.Add(a, v(u(l0))+32))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = aw
	Fn52178(m, 1067, 0, d)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto e
h:
	o = *I(p.Add(a, v(u(l1))+8))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	w = *I(p.Add(a, v(u(o))+4))
	if u(al-w) < 48 {
		goto m
	}
	*I(p.Add(a, v(u(o))+4)) = w + 48
	e = w
n:
	if e == 0 {
		goto e
	}
	base.MemoryFill(m, e, i(0), i(36))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4))) = 0
	*I(p.Add(a, v(u(e))+36)) = 243
	ap = 1
	*B(p.Add(a, v(u(e))+40)) = b(ap)
	aq = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(e))) = aq
	q = *I(p.Add(a, v(u(l1))+8))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	x = *I(p.Add(a, v(u(q))+4))
	if u(ar-x) < 24 {
		goto o
	}
	*I(p.Add(a, v(u(q))+4)) = x + 24
	f = x
p:
	if f == 0 {
		goto e
	}
	y = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = y
	*I(p.Add(a, v(u(f))+8)) = e
	*I(p.Add(a, v(u(f))+4)) = y
	av = *I(p.Add(a, v(u(l0))+32))
	*I(p.Add(a, u(f))) = av
	A = f
	G = y
	goto g
m:
	am = Fn52150(m, o, 48)
	a = m.M
	an = m.ExcPending
	if an == 0 {
		e = am
		goto n
	}
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	as = Fn52150(m, q, 24)
	a = m.M
	at = m.ExcPending
	if at == 0 {
		f = as
		goto p
	}
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	az = Fn52150(m, r, 24)
	a = m.M
	aA = m.ExcPending
	if aA == 0 {
		g = az
		goto k
	}
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn22220(m *base.Module, l0 int32) int32 {
	a := m.M
	var an, bm, ao, d, ap, bn, bo, bp, bq, s, br, l, aq, t, ar, w i
	var x, as, y, z, at, A, au, C, av, aw, ax, ay, az, bs, bt, aA i
	var D, E, aB, F, aC, G, aD, aE, n, g, bu, bv, bw, bx, J, by i
	var bz, bA, bB, K, bC, bD, aF, bE, o, bF, bG, bH, aG, bI, bJ, bK i
	var bL, bM, e, aH, bN, aI, aJ, L, bO, bP, bQ, bR, bS, bT, bU, aK i
	var aL, N, O, bV, aM, aN, bW, aO, aP, aQ, aR, bX, bY, aS, bZ, aT i
	var b0, aU, P, aV, b1, aW, b2, b3, b4, b5, b6, h, b7, c, k, b8 i
	var Q, b9, R, S, ca, aX, q, aY, cb, cc, T, cd, aZ, U, V, a0 i
	var W, a1, X, a2, a3, a4, r, Y, a5, Z, aa, a6, ab, a7, ac, a8 i
	var a9, ce, cf, ad, ae, ba, af, bb, ag, bc, bd, ah, ai, be, aj, bf i
	var ak, bg, bh, f, al, cg, bi, ch, ci, bj, cj, bk, ck, cl, am i
	var bl j
	_, _ = bO, bR
	an = 0
	bm = m.G0
	ao = 16
	d = bm - ao
	m.G0 = d
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 16, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 20, 4)))
	bp = *I(p.Add(a, v(u(l0))+76))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = bp
	bq = *I(p.Add(a, v(u(l0))+12))
	s = bq + 132
	br = m.G0
	l = br - ao
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	if u(t) <= u(aq) {
		az = an
		goto e
	}
	ar = 0
	w = aq
	x = -1
k:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if as == 0 {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4))) = as
	y = 0
	z = l + 8
m:
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if at == 0 {
		goto n
	}
	A = 0
	au = x - y
o:
	C = 1
	av = au + C
	if i(u(at)>>(uint(A)%32))&C == 0 {
		A = A + C
		au = av
		goto o
	}
	n = av
f:
	if n == -1 {
		goto p
	}
	g = n
q:
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(bu+i(u(g)>>3))), 0, 1))))
	if i(u(bv)>>(uint(g&7)%32))&1 == 0 {
		goto b
	}
	bw = *I(p.Add(a, v(u(d))+12))
	bx = *I(p.Add(a, v(u(l0))+88))
	J = bw + bx
	by = *I(p.Add(a, v(u(l0))+4))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 300, 4)))
	if bz == 0 {
		K = J
		goto r
	}
	bA = *I(p.Add(a, v(u(l0))+8))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 56, 4)))
	K = bB
r:
	bC = *I(p.Add(a, u(l0)))
	bD = i(*B(p.Add(a, v(u(l0))+74)))
	if bD != 0 {
		goto s
	}
	aF = 92
t:
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bC+aF)), 0, 4)))
	o = m.T0[bE].(func(*base.Module, i, i, i) i)(m, l0, g, K)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if o == 137 {
		goto b
	}
	if o == 120 {
		goto b
	}
	if o != 0 {
		am = o
		goto g
	}
	bG = *I(p.Add(a, v(u(l0))+4))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 300, 4)))
	if bH == 0 {
		goto h
	}
	aG = *I(p.Add(a, v(u(l0))+68))
	if aG == 0 {
		goto h
	}
	base.MemoryCopy(m, J, K, aG)
h:
	bI = *I(p.Add(a, v(u(l0))+104))
	if bI == 0 {
		goto u
	}
	*I(p.Add(a, v(u(l0))+24)) = g
	bJ = *I(p.Add(a, v(u(d))+12))
	bK = *I(p.Add(a, u(l0)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 76, 4)))
	m.T0[bL].(func(*base.Module, i, i, i))(m, l0, bJ+2, J)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
u:
	e = *I(p.Add(a, v(u(l0))+80))
	aH = e + 16
	Fn14588(m, aH, d+12)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto v
	}
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	aK = *I(p.Add(a, v(u(e))+16))
	aL = (bU-aK)>>2 + -1
	if aL == 0 {
		goto b
	}
	N = aL
	O = aK
w:
	bV = *I(p.Add(a, u(e)))
	aM = 2
	aN = N << (uint(aM) % 32)
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(O+aN)), 0, 4)))
	aO = *I(p.Add(a, v(u(e))+8))
	aP = N + -1
	aQ = i(u(aP) >> 1)
	aR = aQ << (uint(aM) % 32)
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(O+aR)), 0, 4)))
	bY = *I(p.Add(a, v(u(e))+4))
	aS = m.T0[bY].(func(*base.Module, i, i, i) i)(m, bV, bW+aO, bX+aO)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aT = 0
	b0 = i(*B(p.Add(a, v(u(e))+12)))
	if b0 != 0 {
		goto x
	}
	aU = base.B2i32(aT < aS)
y:
	if aU != 0 {
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	aV = P + aR
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	aW = P + aN
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4)))
	*I(p.Add(a, u(aV))) = b2
	*I(p.Add(a, u(aW))) = b1
	if 1 < u(aP) {
		N = aQ
		O = P
		goto w
	}
b:
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	b5 = *I(p.Add(a, v(u(l0))+68))
	*I(p.Add(a, v(u(d))+12)) = b3 + b4 + b5
	b6 = *I(p.Add(a, v(u(l0))+12))
	h = b6 + 132
	b7 = m.G0
	c = b7 - 16
	k = g + 1
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if u(b8) <= u(k) {
		f = -1
		goto c
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	b9 = *I(p.Add(a, u(h)))
	R = i(u(k) >> 5)
	S = b9 + R<<2
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = ca
	aX = 3
	q = i(u(k)>>(uint(aX)%32)) & aX
	if q == 0 {
		goto i
	}
	if q == 0 {
		goto i
	}
	base.MemoryFill(m, c+8, i(0), q)
i:
	aY = c + 8 | q
	cb = i(*B(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 1))))
	cc = cb & (i(255) << (uint(k&7) % 32))
	*B(p.Add(a, u(aY))) = b(cc)
	T = *I(p.Add(a, v(u(c))+8))
	if S != Q {
		goto z
	}
	cd = *I(p.Add(a, v(u(h))+8))
	aZ = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = T & (cd ^ aZ)
	U = 0
	V = k&-32 + aZ
A:
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12+U)), 0, 1))))
	if a0 == 0 {
		goto B
	}
	W = 0
	a1 = V
C:
	X = 1
	a2 = a1 + X
	if i(u(a0)>>(uint(W)%32))&X == 0 {
		W = W + X
		a1 = a2
		goto C
	}
	f = a2
c:
	if f != -1 {
		g = f
		goto q
	}
p:
	al = 0
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	bi = i(u(cg+31)>>3) & 536870908
	if bi == al {
		goto D
	}
	ch = *I(p.Add(a, v(u(l0))+112))
	base.MemoryFill(m, ch, i(0), bi)
D:
	ci = 0
	*B(p.Add(a, v(u(l0))+108)) = b(ci)
	bj = *I(p.Add(a, v(u(l0))+80))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 20, 4)))
	bk = *I(p.Add(a, v(u(bj))+16))
	if u(cj-bk) <= u(bo-bn) {
		am = al
		goto g
	}
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 4)))
	cl = i(*H(p.Add(a, base.MemoryEA(m, v(u(ck)), 0, 2))))
	*I(p.Add(a, v(u(l0))+84)) = cl
	am = al
g:
	m.G0 = d + 16
	return am
j:
	n = -1
	goto f
e:
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	bt = *I(p.Add(a, v(u(s))+8))
	aA = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = bs & (bt ^ aA)
	D = an
	E = az + aA
E:
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+12+D)), 0, 1))))
	if aB == 0 {
		goto F
	}
	F = 0
	aC = E
G:
	G = 1
	aD = aC + G
	if i(u(aB)>>(uint(F)%32))&G == 0 {
		F = F + G
		aC = aD
		goto G
	}
	n = aD
	goto f
H:
	az = ax << 5
	goto e
l:
	ax = ar + 1
	ay = w + 4
	if u(ay) < u(t) {
		ar = ax
		w = ay
		x = x + 32
		goto k
	}
	goto H
n:
	aw = y + -8
	if aw != -32 {
		y = aw
		z = z + 1
		goto m
	}
	goto j
F:
	aE = D + 1
	if aE != 4 {
		D = aE
		E = E + 8
		goto E
	}
	goto j
s:
	aF = 88
	goto t
a:
	return 0
v:
	aI = i(m.ExcTag)
	bl = j(m.ExcVals[0])
	m.ExcPending = 0
	if aI != 0 {
		m.ExcPending = 1
		goto a
	}
	aJ = i(bl)
	m.G0 = d
	L = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4))) = 10266528
	*I(p.Add(a, u(L))) = 0
	bO = Fn9026(m, aJ)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	if bQ != 1 {
		goto I
	}
	bR = Fn9042(m, aJ)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto b
I:
	{
		m.ExcTag = u(aI)
		m.ExcVals[0] = v(bl)
		m.ExcPending = 1
	}
	goto a
x:
	aU = base.B2i32(aS < aT)
	goto y
d:
	f = -1
	goto c
z:
	if T != 0 {
		goto J
	}
	a4 = S
	r = R<<5 | 31
K:
	Y = a4 + 4
	if u(Q) <= u(Y) {
		goto L
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	if a5 == 0 {
		a4 = Y
		r = r + 32
		goto K
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = a5
	Z = 0
	aa = r
M:
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12+Z)), 0, 1))))
	if a6 == 0 {
		goto N
	}
	ab = 0
	a7 = aa
O:
	ac = 1
	a8 = a7 + ac
	if i(u(a6)>>(uint(ab)%32))&ac == 0 {
		ab = ab + ac
		a7 = a8
		goto O
	}
	f = a8
	goto c
B:
	a3 = U + 1
	if a3 != 4 {
		U = a3
		V = V + 8
		goto A
	}
	goto d
J:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = T
	ah = 0
	ai = R<<5 + -1
P:
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12+ah)), 0, 1))))
	if be == 0 {
		goto Q
	}
	aj = 0
	bf = ai
R:
	ak = 1
	bg = bf + ak
	if i(u(be)>>(uint(aj)%32))&ak == 0 {
		aj = aj + ak
		bf = bg
		goto R
	}
	f = bg
	goto c
L:
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	cf = *I(p.Add(a, v(u(h))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = ce & (cf ^ -1)
	ad = 0
	ae = c + 12
S:
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 1))))
	if ba == 0 {
		goto T
	}
	af = 0
	bb = r - ad
U:
	ag = 1
	bc = bb + ag
	if i(u(ba)>>(uint(af)%32))&ag == 0 {
		af = af + ag
		bb = bc
		goto U
	}
	f = bc
	goto c
N:
	a9 = Z + 1
	if a9 != 4 {
		Z = a9
		aa = aa + 8
		goto M
	}
	goto d
T:
	bd = ad + -8
	if bd != -32 {
		ad = bd
		ae = ae + 1
		goto S
	}
	goto d
Q:
	bh = ah + 1
	if bh != 4 {
		ah = bh
		ai = ai + 8
		goto P
	}
	goto d
	goto d
}
func Fn22684(m *base.Module) {
	a := m.M
	var l, D, w, x, b, r, E, c, ah, ai, e, G, H, s, n, aj i
	var y, ak, K, o, d, al, L, N, O, P, am, an, ao, ap, Q, z i
	var R, S, T, aq, h, U, ar, g, q, A, V, B, as, at, W, t i
	var X, au, C, av, aw, ax, Y, Z, aa, ab, ac, ad, ay, az i
	var ae, aA, aB, aC j
	var af, ag f
	_, _, _ = ah, aw, ay
	l = 0
	D = m.G0
	ae = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17901992, 8))) = ae
	*J(p.Add(a, k[15])) = ae
	*I(p.Add(a, base.MemoryEA(m, 0, 17902000, 4))) = 1065353216
	w = l
	x = l
	b = l
	r = l
	E = l
i:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 10271044, 4)))
	if b == 0 {
		o = E
		goto a
	}
	ah = base.B2i32(1 < u(base.I32_popcnt(b)))
	if 1 < u(base.I32_popcnt(b)) {
		goto j
	}
	e = c & (b + -1)
c:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(x+e<<2)), 0, 4)))
	if G == 0 {
		o = e
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if H == 0 {
		o = e
		goto a
	}
	s = H
k:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if n == c {
		goto l
	}
	if 1 < u(base.I32_popcnt(b)) {
		goto m
	}
	y = n & (b + -1)
d:
	if y == e {
		goto e
	}
	o = e
a:
	d = Fn9012(m, 16)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = c
	L = 0
	*I(p.Add(a, u(d))) = L
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(r+i(k[16]))), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = aA
	af = *F(p.Add(a, k[17]))
	ag = base.F32_convert_i32_u(w + 1)
	if b == L {
		goto n
	}
	if base.F32_lt(base.F32_mul(af, base.F32_convert_i32_u(b)), ag) == 0 {
		g = b
		q = o
		goto b
	}
n:
	N = b<<1 | (base.B2i32(u(b) < 3) | base.B2i32(b&(b+-1) != 0))
	O = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(ag, af)))
	if u(O) < u(N) {
		goto o
	}
	P = O
p:
	Fn22683(m, 17901984, P)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto q
	}
	h = *I(p.Add(a, k[18]))
	U = h + -1
	if h&U != 0 {
		goto r
	}
	g = h
	q = U & c
b:
	A = *I(p.Add(a, k[15]))
	V = A + q<<2
	B = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	if B != 0 {
		goto s
	}
	as = 0
	at = *I(p.Add(a, k[19]))
	*I(p.Add(a, u(d))) = at
	*I(p.Add(a, k[19])) = d
	*I(p.Add(a, u(V))) = 17901992
	W = *I(p.Add(a, u(d)))
	if W == as {
		goto g
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	X = g + -1
	if g&X != 0 {
		goto t
	}
	C = t & X
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(A+C<<2)), 0, 4))) = d
g:
	aw = 0
	ax = *I(p.Add(a, k[20]))
	Y = ax + 1
	*I(p.Add(a, k[20])) = Y
	Z = Y
	aa = A
	ab = g
	ac = q
u:
	ad = r + 8
	if ad != 200 {
		w = Z
		x = aa
		b = ab
		r = ad
		E = ac
		goto i
	}
	ay = Fn9255(m, 13434, 0, 1024)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto v
	}
	return
j:
	if u(c) < u(b) {
		e = c
		goto c
	}
	ai = base.I32_rem_u_s(c, b)
	e = ai
	goto c
w:
	o = e
	goto a
e:
	K = *I(p.Add(a, u(s)))
	if K != 0 {
		s = K
		goto k
	}
	goto w
l:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	if ak == c {
		Z = w
		aa = x
		ab = b
		ac = e
		goto u
	}
	goto e
m:
	if u(n) < u(b) {
		y = n
		goto d
	}
	aj = base.I32_rem_u_s(n, b)
	y = aj
	goto d
f:
	ao = i(m.ExcTag)
	aC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = D
	ap = 0
	Q = *I(p.Add(a, base.MemoryEA(m, 0, 17901992, 4)))
	if Q == ap {
		goto x
	}
	z = Q
y:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	Fn9018(m, z, 16)
	a = m.M
	if R != 0 {
		z = R
		goto y
	}
x:
	S = 0
	T = *I(p.Add(a, k[15]))
	*I(p.Add(a, k[15])) = S
	if T == S {
		goto z
	}
	aq = *I(p.Add(a, k[18]))
	Fn9018(m, T, aq<<2)
	a = m.M
z:
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(aC)
		m.ExcPending = 1
	}
v:
	return
q:
	an = i(m.ExcTag)
	aB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = D
	Fn9018(m, d, 16)
	a = m.M
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(aB)
		m.ExcPending = 1
	}
	goto f
o:
	P = N
	goto p
r:
	if !(u(h) <= u(c)) {
		g = h
		q = c
		goto b
	}
	ar = base.I32_rem_u_s(c, h)
	g = h
	q = ar
	goto b
s:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	*I(p.Add(a, u(d))) = av
	*I(p.Add(a, u(B))) = d
	goto g
t:
	if u(t) < u(g) {
		C = t
		goto h
	}
	au = base.I32_rem_u_s(t, g)
	C = au
	goto h
}
func Fn23202(m *base.Module, l0 int32) int32 {
	a := m.M
	var T, c, U, s, j, t, V, k, W, X, Y, Z, w, aa, b, ab i
	var ac, ad, ae, af, ag, x, l, ah, ai, y, n, o, g, aj, ak, al i
	var z, q, am, an, ao, ap, aq, A, ar, as, at, B, au, av, aw, ax i
	var ay, C, D, az, aA, aB, aC, aD, h, aE, E, e, F, aF, aG, aH i
	var G, H, aI, d, J, K, L, aJ, r, N, aK, aL, O, f, P, aM i
	var aN, aO, Q, R i
	_, _, _, _ = Y, aw, aB, aK
	T = m.G0
	c = T - 16
	m.G0 = c
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1352, 4)))
	if U == 0 {
		goto d
	}
	s = 0
	j = s
	t = s
g:
	V = *I(p.Add(a, v(u(l0))+1348))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(V+j)), 0, 4)))
	if k == 0 {
		goto d
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	Y = m.T0[X].(func(*base.Module, i) i)(m, k)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	w = t + 1
	aa = *I(p.Add(a, v(u(l0))+1352))
	if u(w) < u(aa) {
		j = j + 4
		t = w
		goto g
	}
d:
	b = *I(p.Add(a, v(u(l0))+1340))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 132, 4)))
	if ab == 0 {
		goto h
	}
	*I(p.Add(a, v(u(b))+132)) = 0
h:
	ac = *I(p.Add(a, v(u(b))+104))
	if ac == 0 {
		goto i
	}
	*I(p.Add(a, v(u(b))+104)) = 0
i:
	ad = *I(p.Add(a, v(u(b))+88))
	if ad == 0 {
		goto j
	}
	*I(p.Add(a, v(u(b))+88)) = 0
j:
	ae = *I(p.Add(a, v(u(b))+72))
	if ae == 0 {
		goto k
	}
	*I(p.Add(a, v(u(b))+72)) = 0
k:
	af = *I(p.Add(a, v(u(b))+56))
	if af == 0 {
		goto l
	}
	*I(p.Add(a, v(u(b))+56)) = 0
l:
	ag = *I(p.Add(a, v(u(b))+40))
	if ag == 0 {
		goto m
	}
	*I(p.Add(a, v(u(b))+40)) = 0
m:
	x = l0 + 156
n:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if l == 14814388 {
		goto e
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, v(u(l0))+156)) = ah
	ai = *I(p.Add(a, v(u(l0))+164))
	y = ai + -1
	*I(p.Add(a, v(u(l0))+164)) = y
	if y != 0 {
		goto o
	}
	*I(p.Add(a, v(u(l0))+160)) = x
o:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if n == 0 {
		goto e
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 228, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 1024, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 1084, 4))) = 0
	Fn25478(m, g)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	ak = *I(p.Add(a, v(u(g))+1084))
	Fn23201(m, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	z = 0
	*I(p.Add(a, v(u(g))+1084)) = z
	q = *I(p.Add(a, v(u(o))+1024))
	if q == z {
		goto p
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 4, 4)))
	m.T0[an].(func(*base.Module, i))(m, q)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
p:
	*I(p.Add(a, v(u(o))+1024)) = n
	goto n
a:
	return 0
c:
	h = *I(p.Add(a, v(u(l0))+1404))
	if h == 0 {
		goto q
	}
	*I(p.Add(a, v(u(l0))+1408)) = h
	aE = *I(p.Add(a, v(u(l0))+1412))
	Fn9018(m, h, aE-h)
	a = m.M
q:
	E = *I(p.Add(a, v(u(l0))+1372))
	if E == 0 {
		goto r
	}
	e = E
s:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 19, 1))))
	if -1 < aF {
		goto t
	}
	aG = *I(p.Add(a, v(u(e))+8))
	aH = *I(p.Add(a, v(u(e))+16))
	Fn9018(m, aG, aH&2147483647)
	a = m.M
t:
	Fn9058(m, e)
	a = m.M
	if F != 0 {
		e = F
		goto s
	}
r:
	G = *I(p.Add(a, v(u(l0))+1360))
	H = 0
	*I(p.Add(a, v(u(l0))+1360)) = H
	if G == H {
		goto u
	}
	Fn9058(m, G)
	a = m.M
u:
	aI = *I(p.Add(a, v(u(l0))+1352))
	if aI == 0 {
		goto v
	}
	*I(p.Add(a, v(u(l0))+1352)) = 0
v:
	d = l0 + 1300
	J = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if J == 0 {
		goto w
	}
	K = 0
	*I(p.Add(a, u(d))) = K
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = K
	L = 18399584
	*I(p.Add(a, v(u(d))+8)) = L
	*I(p.Add(a, v(u(d))+4)) = L
	aJ = *I(p.Add(a, v(u(d))+16))
	*I(p.Add(a, v(u(d))+12)) = aJ
	r = J
x:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	Fn9058(m, r)
	a = m.M
	if N != 0 {
		r = N
		goto x
	}
w:
	aK = Fn15630(m, l0+376)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	O = *I(p.Add(a, v(u(l0))+360))
	if O == 0 {
		goto y
	}
	f = O
z:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 19, 1))))
	if -1 < aM {
		goto A
	}
	aN = *I(p.Add(a, v(u(f))+8))
	aO = *I(p.Add(a, v(u(f))+16))
	Fn9018(m, aN, aO&2147483647)
	a = m.M
A:
	Fn9058(m, f)
	a = m.M
	if P != 0 {
		f = P
		goto z
	}
y:
	Q = *I(p.Add(a, v(u(l0))+348))
	R = 0
	*I(p.Add(a, v(u(l0))+348)) = R
	if Q == R {
		goto B
	}
	Fn9058(m, Q)
	a = m.M
B:
	m.G0 = c + 16
	return l0
C:
	C = 0
	*I(p.Add(a, v(u(l0))+1432)) = C
	D = *I(p.Add(a, v(u(c))+8))
	if D == C {
		goto c
	}
	az = *I(p.Add(a, v(u(c))+12))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 8, 4)))
	aB = m.T0[aA].(func(*base.Module, i) i)(m, D)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto D
	}
	goto c
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1432, 4))) = 0
	goto c
b:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ap = *I(p.Add(a, v(u(l0))+332))
	Fn23201(m, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = A
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	as = m.T0[ar].(func(*base.Module, i, i) i)(m, 262478, c+8)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if as != 0 {
		goto f
	}
	B = *I(p.Add(a, v(u(c))+8))
	if B == 0 {
		goto f
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1432, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 4, 4)))
	aw = m.T0[av].(func(*base.Module, i, i, i) i)(m, 0, au, l0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	goto C
D:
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
}
func Fn24007(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, b, R, S, T, f, d, U, V, C, W, c, X, Y, h, D i
	var Z, l, E, aa, n, F, g, G, o, H, q, ab, r, s, ac, t i
	var w, ad, ae, af, ag, ah, ai, aj, ak, al, K, am, an, ao, x, e i
	var ap, L, y, aq, ar, as, at, N, O, au, av, aw, z, ax, ay, az i
	var aA, A i
	var P, aB j
	_, _, _ = af, ai, ak
	Q = m.G0
	b = Q - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA32(m, u(b), 28, 32))) = l1
	Fn24152(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+8)) = 10282684
	S = Fn23960(m, l0, b+28, b+24, 2050, b+8)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto b
	}
	f = *I(p.Add(a, v(u(b))+28))
	if f == 0 {
		goto f
	}
	d = f
g:
	U = *I(p.Add(a, base.MemoryEA32(m, u(d), 100, 104)))
	V = *I(p.Add(a, base.MemoryEA32(m, u(U), 4, 8)))
	P = *J(p.Add(a, base.MemoryEA32(m, u(V), 16, 24)))
	if P&35184372088832 != 0 {
		goto h
	}
	C = 0
	Fn52178(m, 1105, C, C)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	z = *I(p.Add(a, base.MemoryEA32(m, u(l0), 5848, 5852)))
	ax = *I(p.Add(a, base.MemoryEA32(m, u(z), 12, 16)))
	ay = *I(p.Add(a, u(z)))
	az = *I(p.Add(a, base.MemoryEA32(m, u(ay), 4, 8)))
	m.T0[az].(func(*base.Module, i))(m, z)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+v(k[21]))) = ax
	A = 1
c:
	m.G0 = b + 32
	return A
a:
	return 0
f:
	O = 0
	au = *I(p.Add(a, v(u(b))+24))
	av = Fn23975(m, l0, O, au, 2050)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		A = O
		goto c
	}
	goto b
i:
	am = *I(p.Add(a, v(u(b))+24))
	an = Fn23975(m, l0, f, am, 2050)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		goto b
	}
	x = f
j:
	e = *I(p.Add(a, base.MemoryEA32(m, u(x), 100, 104)))
	ap = *I(p.Add(a, base.MemoryEA32(m, u(e), 0, 4)))
	L = ap + 172
	*I(p.Add(a, base.MemoryEA32(m, u(e), 344, 348))) = L
	*I(p.Add(a, v(u(e))+340)) = L
	y = *I(p.Add(a, v(u(e))+4))
	if y == 0 {
		goto d
	}
	aq = i(*B(p.Add(a, base.MemoryEA32(m, u(e), 1706, 1707))))
	if aq&1 == 0 {
		goto d
	}
	ar = *I(p.Add(a, base.MemoryEA32(m, u(y), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA32(m, u(ar), 152, 156)))
	m.T0[as].(func(*base.Module, i))(m, y)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
d:
	N = *I(p.Add(a, v(u(x))+4))
	if N != 0 {
		x = N
		goto j
	}
	A = 0
	goto c
h:
	if P&1 == 0 {
		goto k
	}
	c = Fn9626(m, b+8)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *I(p.Add(a, base.MemoryEA32(m, u(c), 0, 4)))
	h = 0
	D = Fn64572(m, Y, 65536, h, h)
	a = m.M
	if D == h {
		goto l
	}
	*J(p.Add(a, base.MemoryEA32(m, u(D), 0, 8))) = 2
l:
	Z = *I(p.Add(a, u(c)))
	l = 0
	E = Fn64572(m, Z, 2, l, l)
	a = m.M
	if E == l {
		goto m
	}
	*J(p.Add(a, base.MemoryEA32(m, u(E), 0, 8))) = 10727
m:
	aa = *I(p.Add(a, u(c)))
	n = 0
	F = Fn64572(m, aa, 128, n, n)
	a = m.M
	if F == n {
		goto n
	}
	*J(p.Add(a, base.MemoryEA32(m, u(F), 0, 8))) = 10610
n:
	g = 28
o:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[22]))), 0, 1))))
	if G == 47 {
		goto e
	}
	if G == 92 {
		goto e
	}
	o = -1
	H = g + o
	if H != o {
		g = H
		goto o
	}
	q = o
p:
	ab = *I(p.Add(a, u(c)))
	r = 0
	s = Fn64572(m, ab, 64, r, r)
	a = m.M
	if s == r {
		goto q
	}
	*I(p.Add(a, base.MemoryEA32(m, u(s), 4, 8))) = 27 - q
	*I(p.Add(a, u(s))) = q + 514684
q:
	ac = *I(p.Add(a, u(c)))
	t = 0
	w = Fn64572(m, ac, 256, t, t)
	a = m.M
	if w == t {
		goto r
	}
	*I(p.Add(a, base.MemoryEA32(m, u(w), 4, 8))) = 33
	*I(p.Add(a, u(w))) = 490872
r:
	ad = *I(p.Add(a, base.MemoryEA32(m, u(d), 484, 488)))
	ae = *I(p.Add(a, v(u(d))+16))
	*I(p.Add(a, v(u(b))+4)) = ae
	*I(p.Add(a, u(b))) = ad
	af = Fn9627(m, c, 10727, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto s
	}
	ak = Fn9629(m, c)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
k:
	K = *I(p.Add(a, v(u(d))+4))
	if K != 0 {
		d = K
		goto g
	}
	goto i
e:
	q = g
	goto p
s:
	ah = i(m.ExcTag)
	aB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ai = Fn9629(m, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(aB)
		m.ExcPending = 1
	}
	goto a
}
func Fn24042(m *base.Module) {
	a := m.M
	var e, f, l, g, n, o i
	var c, h, d j
	_, _ = l, n
	e = 0
	c = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17902612, 8))) = c
	*J(p.Add(a, k[23])) = 2199023256064
	f = 18399584
	*I(p.Add(a, k[24])) = f
	*I(p.Add(a, k[25])) = f
	*J(p.Add(a, k[26])) = c
	*J(p.Add(a, base.MemoryEA(m, 0, 17902632, 8))) = c
	*I(p.Add(a, k[27])) = 4192
	*J(p.Add(a, base.MemoryEA(m, 0, 17902640, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, 0, 17902648, 8))) = c
	*I(p.Add(a, k[28])) = e
	*B(p.Add(a, k[29])) = b(e)
	*I(p.Add(a, k[30])) = e
	base.MemoryFill(m, i(17902680), i(0), i(69))
	base.MemoryFill(m, i(17902752), i(0), i(68))
	l = 0
	h = *J(p.Add(a, k[31]))
	*J(p.Add(a, base.MemoryEA(m, 0, 17902828, 8))) = h
	*J(p.Add(a, k[32])) = h
	base.MemoryFill(m, i(17902840), i(0), i(137))
	base.MemoryFill(m, i(17902980), i(0), i(65))
	g = 0
	d = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17903056, 8))) = d
	*J(p.Add(a, k[33])) = d
	*J(p.Add(a, base.MemoryEA(m, 0, 17903072, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, 0, 17903080, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, 0, 17903088, 8))) = d
	*B(p.Add(a, k[34])) = b(g)
	*B(p.Add(a, base.MemoryEA(m, 0, 17903096, 1))) = b(g)
	base.MemoryFill(m, i(17903100), i(0), i(69))
	n = Fn9255(m, 14051, 0, 1024)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		return
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 17903184, 8))) = 0
	return
}
func Fn25192(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aE, c, aF, aG, aH, aI, aJ, r, C, aK, aL, aM, aN, aO, aP, aQ i
	var aR, aS, aT, D, g, h, k, aU, aV, e, f, aW, aX, E, aY, aZ i
	var F, a0, a1, a2, G, a3, a4, a5, H, K, L, a6, a7, N, O, a8 i
	var a9, l, n, P, Q, ba, R, S, bb, bc, T, V, W, X, Y, Z i
	var bd, aa, ab, ac, be, bf, ad, ae, bg, bh, o, q, af, ag, bi, ah i
	var ai, bj, bk, aj, ak, al, am, bl, an, bm, s, bn, d, bo, bp, bq i
	var br, bs, bt, bu, ao, ap i
	var aq, ar, as, bv, bw, t, w, x, at, au, av, aw, ax, ay, az, bx j
	var by, y, z, A, aA, aB, aC, aD, bz j
	_, _ = br, bt
	aE = m.G0
	c = aE - 96
	m.G0 = c
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 116, 4)))
	aH = m.T0[aG].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	if aH != 12 {
		goto d
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	r = aJ
e:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if C == 0 {
		goto a
	}
	Fn25192(m, C, l1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	aL = *I(p.Add(a, u(r)))
	r = aL
	goto e
a:
	m.G0 = c + 96
	return
d:
	aM = *I(p.Add(a, u(l0)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 116, 4)))
	aO = m.T0[aN].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	if aO != 2 {
		goto a
	}
	aQ = *I(p.Add(a, u(l0)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 672, 4)))
	aS = m.T0[aR].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	if aS != 1 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 132, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 136, 4)))
	if D == g {
		goto a
	}
	h = l1 + 128
	k = l1 + 96
	aU = *I(p.Add(a, v(u(l1))+104))
	aV = *I(p.Add(a, v(u(l1))+100))
	e = aV
	f = D
f:
	if aU == e {
		goto a
	}
	aW = *I(p.Add(a, v(u(l1))+96))
	aX = *I(p.Add(a, v(u(l1))+116))
	E = 2
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aW+aX<<(uint(E)%32)+i(u(e)>>6)&67108860)), 0, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY+e&255<<(uint(E)%32))), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if aZ != a0 {
		goto c
	}
	a1 = *I(p.Add(a, v(u(l1))+128))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 148, 4)))
	G = 2
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a1+a2<<(uint(G)%32)+i(u(f)>>6)&67108860)), 0, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3+f&255<<(uint(G)%32))), 0, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	if a4 != a5 {
		goto c
	}
	aq = 32
	ar = base.I64_extend_i32_u(f)<<(uint(aq)%64) + 4294967296
	if f == base.I32_wrap_i64(j(v(ar)>>(uint(aq)%64))) {
		Z = g
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = g
	*I(p.Add(a, v(u(c))+80)) = h
	*I(p.Add(a, v(u(c))+76)) = f
	*I(p.Add(a, v(u(c))+72)) = h
	as = ar | base.I64_extend_i32_u(h)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 8))) = as
	*J(p.Add(a, v(u(c))+48)) = as
	bv = *J(p.Add(a, v(u(c))+80))
	*J(p.Add(a, v(u(c))+40)) = bv
	bw = *J(p.Add(a, v(u(c))+72))
	*J(p.Add(a, v(u(c))+32)) = bw
	H = c + 56
	t = *J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8)))
	w = 32
	K = base.I32_wrap_i64(j(v(t) >> (uint(w) % 64)))
	x = *J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8)))
	at = j(v(x) >> (uint(w) % 64))
	au = *J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8)))
	av = j(v(au) >> (uint(w) % 64))
	if at == av {
		X = K
		goto h
	}
	L = base.I32_wrap_i64(t)
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 20, 4)))
	N = 2
	O = base.I32_wrap_i64(x)
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 20, 4)))
	l = base.I32_wrap_i64(at)
	n = K
i:
	P = 6
	Q = 67108860
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a6+a7<<(uint(N)%32)+i(u(n)>>(uint(P)%32))&Q)), 0, 4)))
	R = 255
	S = 2
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(a8+a9<<(uint(N)%32)+i(u(l)>>(uint(P)%32))&Q)), 0, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb+l&R<<(uint(S)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ba+n&R<<(uint(S)%32))), 0, 4))) = bc
	T = 1
	V = n + T
	W = l + T
	if base.I32_wrap_i64(av) != W {
		l = W
		n = V
		goto i
	}
	X = V
h:
	aw = 4294967295
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = au&-4294967296 | x&aw
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 8))) = base.I64_extend_i32_u(X)<<32 | t&aw
	Y = *I(p.Add(a, v(u(c))+68))
	*I(p.Add(a, v(u(l1))+136)) = Y
	Z = Y
g:
	ax = 32
	ay = base.I64_extend_i32_u(e)<<(uint(ax)%64) + 4294967296
	if e == base.I32_wrap_i64(j(v(ay)>>(uint(ax)%64))) {
		an = Z
		goto j
	}
	bd = *I(p.Add(a, v(u(l1))+104))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = bd
	*I(p.Add(a, v(u(c))+80)) = k
	*I(p.Add(a, v(u(c))+76)) = e
	*I(p.Add(a, v(u(c))+72)) = k
	az = ay | base.I64_extend_i32_u(k)
	*J(p.Add(a, v(u(c))+24)) = az
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 8))) = az
	bx = *J(p.Add(a, v(u(c))+80))
	*J(p.Add(a, v(u(c))+16)) = bx
	by = *J(p.Add(a, v(u(c))+72))
	*J(p.Add(a, v(u(c))+8)) = by
	aa = c + 56
	y = *J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8)))
	z = 32
	ab = base.I32_wrap_i64(j(v(y) >> (uint(z) % 64)))
	A = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	aA = j(v(A) >> (uint(z) % 64))
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	aC = j(v(aB) >> (uint(z) % 64))
	if aA == aC {
		am = ab
		goto k
	}
	ac = base.I32_wrap_i64(y)
	be = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 20, 4)))
	ad = 2
	ae = base.I32_wrap_i64(A)
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 20, 4)))
	o = base.I32_wrap_i64(aA)
	q = ab
l:
	af = 6
	ag = 67108860
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(be+bf<<(uint(ad)%32)+i(u(q)>>(uint(af)%32))&ag)), 0, 4)))
	ah = 255
	ai = 2
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bg+bh<<(uint(ad)%32)+i(u(o)>>(uint(af)%32))&ag)), 0, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj+o&ah<<(uint(ai)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bi+q&ah<<(uint(ai)%32))), 0, 4))) = bk
	aj = 1
	ak = q + aj
	al = o + aj
	if base.I32_wrap_i64(aC) != al {
		o = al
		q = ak
		goto l
	}
	am = ak
k:
	aD = 4294967295
	*J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8))) = aB&-4294967296 | A&aD
	*J(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 8))) = base.I64_extend_i32_u(am)<<32 | y&aD
	bz = j(*U(p.Add(a, v(u(c))+68)))
	*U(p.Add(a, v(u(l1))+104)) = u(bz)
	bl = *I(p.Add(a, v(u(l1))+136))
	an = bl
j:
	bm = *I(p.Add(a, v(u(l1))+132))
	if an != bm {
		goto a
	}
	s = Fn9798(m, 128)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	if s == 0 {
		goto m
	}
	d = Fn12990(m, s)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 8))) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 8))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 120, 8))) = base.I64_extend_i32_s(i(1))
	*I(p.Add(a, u(d))) = 9948728
	bo = 8
	*B(p.Add(a, v(u(d))+98)) = b(bo)
	*I(p.Add(a, v(u(d))+80)) = 11
	bp = i(*B(p.Add(a, v(u(d))+107)))
	if bp&1 != 0 {
		goto n
	}
	*I(p.Add(a, v(u(d))+80)) = 12
n:
	bq = 1
	*B(p.Add(a, v(u(d))+103)) = b(bq)
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = s
	br = Fn12335(m, h, c+56)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	bt = Fn12335(m, k, c+56)
	a = m.M
	bu = m.ExcPending
	if bu == 0 {
		goto a
	}
b:
	return
c:
	ao = 1
	ap = f + ao
	if g != ap {
		e = e + ao
		f = ap
		goto f
	}
	goto a
	goto a
}
func Fn25202(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, b, r, O, P, Q, R, j, S, T, U, V, W, X, w, x i
	var l, d, n, o, Y, y, e, z, A, C, D, E, F, G, J, c i
	var q, g, Z, aa, ab, ac, ad, ae, af, ag, K, L, s, ah, ai, aj i
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, f, h, t i
	_, _, _, _, _, _, _, _, _, _ = P, T, aa, ac, ah, aj, al, an, ap, at
	N = m.G0
	b = N - 224
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = 0
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if u(r) <= u(O) {
		goto g
	}
	P = Fn28764(m, l1, 10740214, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	m.G0 = b + 224
	return
g:
	R = *I(p.Add(a, v(u(l0))+40))
	j = Fn52007(m, R, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if j != 0 {
		goto h
	}
	T = Fn28764(m, l1, 10740214, 1)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		goto b
	}
a:
	return
h:
	base.MemoryFill(m, b+16, i(0), i(193))
	if j != 16044116 {
		goto i
	}
	w = 1
j:
	if r == 0 {
		goto b
	}
	x = 0
	l = x
	d = x
k:
	n = l + 2
	o = *I(p.Add(a, v(u(l0))+4))
	if u(o) < u(n) {
		goto b
	}
	Y = *I(p.Add(a, v(u(l0))+48))
	if u(Y) < u(o) {
		goto b
	}
	y = *I(p.Add(a, v(u(l0))+44))
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(y+l)), 0, 2))))
	if e == 0 {
		goto b
	}
	if 1215 < u(e) {
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, 0, 17903576, 4)))
	if u(z) < u(n) {
		goto b
	}
	switch e + -482 {
	case 0, 2:
		goto l
	case 1:
		goto d
	default:
	}
	if 2 <= u(e+-1106) {
		goto d
	}
l:
	A = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = A
	C = l + 4
	D = 1048577
	if u(C) <= u(o) {
		goto m
	}
	c = D
	q = A
	g = 0
e:
	if u(z) < u(c) {
		goto b
	}
	if w != 0 {
		K = 0
		L = q
		s = g
		goto f
	}
	Z = *I(p.Add(a, base.MemoryEA(m, 88, 16044116, 4)))
	if u(Z*g) < 193 {
		goto n
	}
	if d&1 == 0 {
		goto o
	}
	aa = Fn28764(m, l1, 1555618, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
o:
	ac = Fn28764(m, l1, 1378229, 3)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	f = c
	h = 0
c:
	if u(f) < u(r) {
		l = f
		d = h
		goto k
	}
	goto b
i:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, 16, 16044116, 4)))
	X = Fn9471(m, V, W)
	a = m.M
	w = base.B2i32(X == 0)
	goto j
d:
	t = e*12 + i(k[35])
	if d&1 == 0 {
		goto p
	}
	ap = Fn28764(m, l1, 1555618, 1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
p:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	at = Fn28764(m, l1, ar, as)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 1))))
	f = n
	h = av
	goto c
m:
	E = 0
	F = y + n
	G = i(*H(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 2))))
	J = G + C
	if u(o) < u(J) {
		c = D
		q = E
		g = E
		goto e
	}
	c = J
	q = F + 2
	g = G
	goto e
f:
	if s == 0 {
		f = c
		h = d
		goto c
	}
	if K != 0 {
		f = c
		h = d
		goto c
	}
	if d&1 == 0 {
		goto q
	}
	ah = Fn28764(m, l1, 1555618, 1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
q:
	aj = Fn28764(m, l1, 545043, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = Fn28764(m, l1, L, s)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = Fn28764(m, l1, 545043, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	f = c
	h = base.B2i32(e != 1107)
	goto c
n:
	ae = Fn65624(m, b+16, 192, 16044116, q, g, j, b+12)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *I(p.Add(a, v(u(b))+12))
	K = base.B2i32(ag != 0)
	L = b + 16
	s = ae
	goto f
}
func Fn25664(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, G, H, l, n, K, L, N, O, P, Q, g, R, S, T, V i
	var h, W, X, w, x, Y, k, Z, aa, ab, ac, o, ad, ae, af, ag i
	var ah, ai, aj, y, ak, z, al, q, A, r, am, an, ao, ap, aq, ar i
	var as, at, au, av, C, aw, ax, ay, az, aA, aB, aC, s, D, f, aD i
	var E, aE, F, aF, aG, aH, aI, aJ, aK, e, aL, t, aM, aN, aO, aP i
	var aQ, aR, aS, aT, aU, c i
	var aV, aW, aX j
	_ = aH
	d = 0
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 448, 4)))
	if G != 0 {
		c = d
		goto a
	}
	H = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 524, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 112, 4)))
	if n == 0 {
		c = d
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 672, 4)))
	N = m.T0[L].(func(*base.Module, i) i)(m, n)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N != 2 {
		c = d
		goto a
	}
	P = *I(p.Add(a, v(u(l0))+72))
	if P != 1 {
		c = d
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 532, 4)))
	if Q == 0 {
		c = d
		goto a
	}
	g = *I(p.Add(a, v(u(l))+16))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	T = m.T0[S].(func(*base.Module, i) i)(m, g)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if T != 1 {
		o = g
		goto e
	}
	h = g
f:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 52, 4)))
	w = 2
	x = *I(p.Add(a, v(u(h))+36))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(W+X<<(uint(w)%32)+i(u(x)>>6)&67108860)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(Y+x&255<<(uint(w)%32))), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	ab = m.T0[aa].(func(*base.Module, i) i)(m, k)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if ab == 1 {
		h = k
		goto f
	}
	o = k
e:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	af = m.T0[ae].(func(*base.Module, i) i)(m, o)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if u(af+-2) < 3 {
		c = d
		goto a
	}
	ah = *I(p.Add(a, v(u(l))+112))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 172, 4)))
	if ai == 7 {
		c = d
		goto a
	}
	aj = *I(p.Add(a, v(u(l0))+16))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 144, 4)))
	if z == 0 {
		goto g
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 124, 4)))
	if al != 0 {
		c = d
		goto a
	}
g:
	q = *I(p.Add(a, u(y)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 116, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 536, 4)))
	if r != 0 {
		goto h
	}
	if 1 < u(A+-3) {
		c = d
		goto a
	}
	am = *I(p.Add(a, v(u(q))+68))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 56, 4)))
	if ao == 1017147 {
		goto c
	}
	c = d
a:
	return c
b:
	return 0
c:
	C = -1
	aw = *I(p.Add(a, v(u(l0))+4))
	ax = Fn25670(m, l0, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	if ax != 0 {
		c = C
		goto a
	}
	az = *I(p.Add(a, v(u(l0))+68))
	aA = Fn25668(m, l0, az)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	if aA != 0 {
		c = C
		goto a
	}
	Fn26758(m, l0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+420)) = 0
	s = *I(p.Add(a, v(u(l0))+12))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4)))
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 8)))
	aW = j(*U(p.Add(a, base.MemoryEA(m, v(u(D)), 52, 4))))
	if j(v(aV)>>(uint(aW)%64))&1 == 0 {
		goto d
	}
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1697, 1))))
	if aD != 0 {
		goto d
	}
	E = 1
	*B(p.Add(a, v(u(f))+1697)) = b(E)
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1706, 1))))
	if aE != E {
		goto d
	}
	F = *I(p.Add(a, v(u(f))+4))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 260, 4)))
	aH = m.T0[aG].(func(*base.Module, i, i) i)(m, F, 7)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
d:
	aJ = *I(p.Add(a, v(u(l0))+4))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 12, 4)))
	e = Fn9898(m, 112, aK, 9685386)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	if e == 0 {
		goto i
	}
	t = *I(p.Add(a, u(s)))
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 116, 8)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = aM
	aN = *I(p.Add(a, v(u(t))+8))
	*I(p.Add(a, v(u(e))+8)) = aN
	*I(p.Add(a, v(u(e))+4)) = 0
	*I(p.Add(a, u(e))) = 10116232
	aO = *I(p.Add(a, v(u(l0))+536))
	aP = *I(p.Add(a, u(l0)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 524, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 112, 4)))
	base.MemoryCopy(m, e+16, t+40, i(72))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 108, 4))) = aR
	*I(p.Add(a, v(u(e))+104)) = aO
	*J(p.Add(a, v(u(e))+88)) = aX
i:
	aS = *I(p.Add(a, u(l0)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 524, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 112, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aU)), 128, 4))) = e
	c = 1
	goto a
h:
	if A != 9 {
		c = d
		goto a
	}
	ap = *I(p.Add(a, v(u(q))+68))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 56, 4)))
	if ar != 1017147 {
		c = d
		goto a
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 616, 4)))
	au = m.T0[at].(func(*base.Module, i) i)(m, r)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	if au == 0 {
		c = d
		goto a
	}
	goto c
	goto c
}
func Fn26112(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, N, c, O, d, P, l, Q, e, g, R, S, o, t, T, U i
	var w, V, W, X, Y, f, Z, aa, ab, ac, ad, x, y, n, z, A i
	var ae, af, ag, ah, ai, aj, C, ak, al, am, D, an, E, F, G, ao i
	var q, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD i
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, r i
	var K, L, aP j
	_, _, _, _ = aq, aB, aG, aI
	s = 0
	N = m.G0
	c = N - 1088
	m.G0 = c
	*I(p.Add(a, base.MemoryEA32(m, u(c), 1084, 1088))) = s
	O = *I(p.Add(a, base.MemoryEA32(m, u(l0), 1024, 1028)))
	*I(p.Add(a, base.MemoryEA32(m, u(O), 76, 80))) = s
	d = *I(p.Add(a, base.MemoryEA32(m, u(l0), 8964, 8968)))
	P = *I(p.Add(a, base.MemoryEA32(m, u(d), 72, 76)))
	if P != 3 {
		e = d
		goto c
	}
	K = 0
	*J(p.Add(a, base.MemoryEA32(m, u(d), 608, 616))) = K
	l = 0
	*B(p.Add(a, v(u(d))+76)) = b(l)
	*H(p.Add(a, v(u(d))+68)) = h(l)
	*J(p.Add(a, base.MemoryEA32(m, u(d+616), 0, 8))) = K
	*I(p.Add(a, base.MemoryEA32(m, u(d+624), 0, 4))) = l
	*I(p.Add(a, v(u(d))+600)) = l
	*I(p.Add(a, v(u(d))+588)) = l
	*I(p.Add(a, v(u(d))+72)) = l
	Q = *I(p.Add(a, v(u(l0))+v(k[36])))
	e = Q
c:
	g = 0
	*B(p.Add(a, v(u(l0))+v(k[37]))) = b(g)
	*I(p.Add(a, base.MemoryEA32(m, u(e), 600, 604))) = g
	*I(p.Add(a, v(u(e))+588)) = g
	*I(p.Add(a, v(u(e))+72)) = g
	*H(p.Add(a, v(u(e))+68)) = h(g)
	*B(p.Add(a, v(u(e))+76)) = b(g)
	L = 0
	*J(p.Add(a, base.MemoryEA32(m, u(e), 608, 616))) = L
	*J(p.Add(a, base.MemoryEA32(m, u(e+616), 0, 8))) = L
	*I(p.Add(a, base.MemoryEA32(m, u(e+624), 0, 4))) = g
	R = Fn24124(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA32(m, u(R), 12, 16)))
	t = o + 5216
	T = *I(p.Add(a, v(u(l0))+1548))
	Fn28746(m, t, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	w = 0
	*I(p.Add(a, base.MemoryEA32(m, u(o), 5264, 5268))) = w
	*I(p.Add(a, v(u(l0))+3080)) = w
	V = i(*B(p.Add(a, base.MemoryEA32(m, 0, 17710416, 17710417))))
	if V != 1 {
		goto d
	}
	base.MemoryCopy(m, c+8, l0+2024, i(1056))
	*I(p.Add(a, v(u(l0))+3080)) = c + 8
d:
	W = Fn24063(m, l0+72)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto e
	}
	Y = *I(p.Add(a, v(u(l0))+76))
	f = *I(p.Add(a, base.MemoryEA32(m, u(Y), 8964, 8968)))
	Z = 1
	*B(p.Add(a, base.MemoryEA32(m, u(f), 69, 70))) = b(Z)
	aa = *I(p.Add(a, v(u(l0))+680))
	ab = *I(p.Add(a, base.MemoryEA32(m, u(f), 72, 76)))
	if ab == 4 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA32(m, u(f), 600, 604))) = aa
	ac = *I(p.Add(a, base.MemoryEA32(m, u(l0+672), 0, 4)))
	*I(p.Add(a, v(u(f))+592)) = ac
	ad = i(*B(p.Add(a, base.MemoryEA32(m, u(l0+676), 0, 1))))
	*B(p.Add(a, base.MemoryEA32(m, u(f+596), 0, 1))) = b(ad)
	x = 0
	*B(p.Add(a, v(u(f))+597)) = b(x)
	y = f + 76
	n = x
g:
	z = y + n
	if n == 511 {
		goto h
	}
	A = i(*B(p.Add(a, base.MemoryEA32(m, u(l0+156+n), 0, 1))))
	*B(p.Add(a, base.MemoryEA32(m, u(z), 0, 1))) = b(A)
	if A != 0 {
		n = n + 1
		goto g
	}
i:
	af = Fn9478(m, y)
	a = m.M
	*I(p.Add(a, v(u(f))+72)) = 3
	*I(p.Add(a, v(u(f))+588)) = af
f:
	ag = *I(p.Add(a, v(u(l0))+76))
	ah = *I(p.Add(a, base.MemoryEA32(m, u(ag), 8964, 8968)))
	ai = 0
	*B(p.Add(a, base.MemoryEA32(m, u(ah), 69, 70))) = b(ai)
	F = -1
j:
	G = 0
	*I(p.Add(a, v(u(l0))+v(k[38]))) = G
	Fn24166(m, l0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	q = 0
	*I(p.Add(a, v(u(l0))+v(k[39]))) = q
	*I(p.Add(a, v(u(l0))+v(k[38]))) = q
	if q <= F {
		goto k
	}
	r = 1
b:
	m.G0 = c + 1088
	return r
a:
	return 0
l:
	aq = Fn24124(m, l0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = Fn24124(m, l0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *I(p.Add(a, base.MemoryEA32(m, u(as), 12, 16)))
	av = *I(p.Add(a, v(u(l0))+1532))
	Fn22355(m, au+5824, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *I(p.Add(a, v(u(l0))+1540))
	Fn28746(m, t, ax)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = l0
	az = *I(p.Add(a, v(u(l0))+v(k[40])))
	aA = *I(p.Add(a, v(u(c))+1084))
	aB = m.Wasi_snapshot_preview1.Mysql_command_gate(m, az, i(1), aA)
	a = m.M
	aC = *I(p.Add(a, v(u(c))+1084))
	aD = Fn26106(m, l0, c+1064, aC)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto m
	}
	aI = Fn26113(m, c+4)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = Fn24124(m, l0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *I(p.Add(a, base.MemoryEA32(m, u(aK), 12, 16)))
	aN = *I(p.Add(a, v(u(l0))+1532))
	Fn22355(m, aM+5824, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	r = aD
	goto b
e:
	aj = 1
	*B(p.Add(a, v(u(l0))+v(k[41]))) = b(aj)
	C = Fn24176(m, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *I(p.Add(a, base.MemoryEA32(m, u(C), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA32(m, u(al), 12, 16)))
	D = m.T0[am].(func(*base.Module, i, i, i) i)(m, C, c+1064, c+1084)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	E = 0
	*B(p.Add(a, v(u(l0))+v(k[41]))) = b(E)
	if D == E {
		goto l
	}
	F = D
	goto j
h:
	ae = 0
	*B(p.Add(a, base.MemoryEA32(m, u(z), 0, 1))) = b(ae)
	goto i
k:
	ap = 0
	*B(p.Add(a, base.MemoryEA32(m, u(o), 5300, 5301))) = b(ap)
	r = G
	goto b
m:
	aF = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aG = Fn26113(m, c+4)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	{
		m.ExcTag = u(aF)
		m.ExcVals[0] = v(aP)
		m.ExcPending = 1
	}
	goto a
}
func Fn26213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var h, E, c, l, n, o, e, q, F, G, H, J, K, L, N, O i
	var P, Q, r, R, f, S, s, t, T, U, V, W, X, Y, Z, aa i
	var ab, ac, ad, ae, af, ag, ah, ai, w, aj, d, ak, al, am, an, ao i
	var x, ap, aq, y, ar, z, as, g, at, au, av, aw, ax, ay, az, A i
	var aA, aB, aC, C, aD, aE, D, aF, k i
	var aG j
	h = 0
	E = m.G0
	c = E - 3104
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(h)
	l = 3072
	*I(p.Add(a, v(u(c))+24)) = l
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*I(p.Add(a, v(u(c))+16)) = l
	*I(p.Add(a, v(u(c))+12)) = c + 32
	*B(p.Add(a, v(u(c))+11)) = b(h)
	*I(p.Add(a, v(u(c))+4)) = h
	if l4 == 0 {
		goto h
	}
	n = l5
i:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if e == 0 {
		goto j
	}
	q = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 112, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 32, 4)))
	J = m.T0[H].(func(*base.Module, i, i, i) i)(m, q, F, l3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		n = o
		goto i
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	N = *I(p.Add(a, v(u(e))+4))
	O = Fn26214(m, L, N, c+4, c+11)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto b
	}
	Q = i(*B(p.Add(a, v(u(c))+11)))
	if Q != 1 {
		goto e
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 60, 4)))
	if r != 0 {
		f = r
		goto k
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	f = R
k:
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 108, 1))))
	if S != 0 {
		d = f
		goto c
	}
	if f == 15060140 {
		d = f
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if s != 0 {
		goto l
	}
	t = f
m:
	d = t
c:
	ak = *I(p.Add(a, v(u(c))+4))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 84, 4)))
	an = m.T0[am].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if ak == an {
		goto n
	}
	x = 0
	Fn52178(m, 1654, x, x)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
b:
	k = 1
f:
	m.G0 = c + 3104
	return k
g:
	aE = i(*B(p.Add(a, v(u(c))+28)))
	if aE != 1 {
		k = A
		goto f
	}
	D = 0
	*I(p.Add(a, v(u(c))+24)) = D
	*B(p.Add(a, v(u(c))+28)) = b(D)
	aF = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, aF)
	a = m.M
	k = A
	goto f
a:
	aB = i(m.ExcTag)
	aG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if aC != 1 {
		goto o
	}
	C = 0
	*I(p.Add(a, v(u(c))+24)) = C
	*B(p.Add(a, v(u(c))+28)) = b(C)
	aD = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, aD)
	a = m.M
o:
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(aG)
		m.ExcPending = 1
	}
	return 0
e:
	d = 0
	goto c
j:
	w = 0
	Fn52178(m, 1488, w, w)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
h:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 84, 4)))
	V = m.T0[U].(func(*base.Module, i) i)(m, l2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = V
	X = *I(p.Add(a, u(l2)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 172, 4)))
	Z = m.T0[Y].(func(*base.Module, i) i)(m, l2)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	ac = Fn26214(m, Z, ab, c+4, c+11)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto b
	}
	ae = i(*B(p.Add(a, v(u(c))+11)))
	if ae != 1 {
		goto e
	}
	af = *I(p.Add(a, u(l2)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 308, 4)))
	ah = m.T0[ag].(func(*base.Module, i) i)(m, l2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	d = ah
	goto c
l:
	t = s
	goto m
n:
	if d == 0 {
		g = l1
		goto d
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	if d == aq {
		g = l1
		goto d
	}
	y = Fn26180(m, l1, d)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if y != 0 {
		g = y
		goto d
	}
	z = 0
	Fn52178(m, 1564, z, z)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
d:
	at = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = at
	au = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 144, 4)))
	aw = m.T0[av].(func(*base.Module, i, i) i)(m, g, c+12)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = m.G1
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay+384)), 0, 4)))
	A = Fn26894(m, az, g, aw, l0, d, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn26996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var bK, c, bL, bM, ac, bN, aM, aN, N, s, E, ad, aO, bO, bP, ae i
	var bQ, bR, bS, f, af, aP, ag, aQ, ah, aR, ai, aS, aj, aT, aU, ak i
	var aV, al, aW, t, j, l, F, bT, O, am, P, an, aX, aY, aZ, a0 i
	var ao, ap, Q, R, a1, a2, a3, aq, ar, T, a4, a5, a6, a7, as, w i
	var n, bU, bV, at, bW, bX, bY, g, au, a8, a9, av, ba, aw, bb, bc i
	var ax, bd, ay, be, az, aA, bf, aB, bg, bh, x, o, q, G, bZ, U i
	var aC, V, aD, bi, bj, bk, bl, aE, aF, W, X, bm, bn, bo, aG, aH i
	var Y, bp, bq, br, bs, aI, y, r, b0, bt, b1, b2, b3, b4, bu, b5 i
	var b6, b7, b8, b9, d, ca, z, cb, A, bv, bw, cc, Z, K, bx, by i
	var bz, cd, ce, cf, cg, aJ, aK, ch, ci, e, cj, C, ck, D, bA, bB i
	var cl, aa, L, bC, bD, bE, cm, cn, co, cp, bF, aL, cq, cr, bG, ab i
	var cs, bH, bI, bJ i
	_, _, _ = b3, b7, cs
	bK = m.G0
	c = bK - 416
	m.G0 = c
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 316, 4)))
	ac = m.T0[bM].(func(*base.Module, i) i)(m, l1)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	if aM == aN {
		goto h
	}
	N = l4 + 4
	s = aM
m:
	E = c + 208
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	aO = ad + 32
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 32, 4)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 84, 4)))
	ae = m.T0[bP].(func(*base.Module, i) i)(m, aO)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	bS = i(*S(p.Add(a, base.MemoryEA(m, v(u(ae)), 11, 1))))
	if bS < 0 {
		goto n
	}
	f = ae
o:
	af = 192
	if (f^E)&3 == 0 {
		goto p
	}
	ap = f
	Q = af
	R = E
i:
	if Q == 0 {
		as = R
		goto f
	}
	a1 = ap
	a2 = Q
	a3 = R
q:
	aq = a1
	ar = a2
	T = a3
r:
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))) = b(a4)
	if a4 != 0 {
		goto s
	}
	w = T
	n = ar
b:
	if n == 0 {
		goto t
	}
	base.MemoryFill(m, w, i(0), n)
t:
	bU = *I(p.Add(a, v(u(ad))+32))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 92, 4)))
	at = m.T0[bV].(func(*base.Module, i) i)(m, aO)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	bY = i(*S(p.Add(a, base.MemoryEA(m, v(u(at)), 11, 1))))
	if bY < 0 {
		goto u
	}
	g = at
v:
	au = 192
	if (g^c)&3 == 0 {
		goto w
	}
	aF = g
	W = au
	X = c
j:
	if W == 0 {
		aI = X
		goto g
	}
	bm = aF
	bn = W
	bo = X
x:
	aG = bm
	aH = bn
	Y = bo
y:
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))) = b(bp)
	if bp != 0 {
		goto z
	}
	y = Y
	r = aH
c:
	if r == 0 {
		goto A
	}
	base.MemoryFill(m, y, i(0), r)
A:
	b0 = *I(p.Add(a, base.MemoryEA(m, 0, 17820812, 4)))
	if b0 != 2 {
		goto B
	}
	bt = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 108, 4)))
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(b1)), 48, 4)))
	b3 = m.T0[b2].(func(*base.Module, i, i) i)(m, bt, c+208)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	bu = *I(p.Add(a, k[42]))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 108, 4)))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(b5)), 48, 4)))
	b7 = m.T0[b6].(func(*base.Module, i, i) i)(m, bu, c)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
B:
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = Fn16235(m, 424, b9, 9685386)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if d == 0 {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 416, 8))) = 0
	base.MemoryFill(m, d, i(0), i(413))
	z = d + 20
	cb = 4
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 6, 1))) = b(cb)
	A = 0
C:
	bv = z + A
	if A == 192 {
		goto D
	}
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+208+A)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(bv+7)), 0, 1))) = b(bw)
	if bw != 0 {
		A = A + 1
		goto C
	}
E:
	*H(p.Add(a, v(u(z))+2)) = h(A)
	Z = 0
	K = A + 8
F:
	bx = z + K
	if Z == 192 {
		goto G
	}
	by = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+Z)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 1))) = b(by)
	bz = 1
	if by != 0 {
		Z = Z + bz
		K = K + bz
		goto F
	}
H:
	ce = K + -5
	*H(p.Add(a, u(z))) = h(ce)
	cf = i(*H(p.Add(a, v(u(z))+2)))
	cg = K - cf + -8
	*H(p.Add(a, v(u(z))+4)) = h(cg)
	*I(p.Add(a, v(u(d))+420)) = 1339
	*I(p.Add(a, v(u(d))+416)) = 515174
	aJ = 0
	*I(p.Add(a, v(u(d))+16)) = aJ
	*I(p.Add(a, v(u(d))+4)) = aJ
	*I(p.Add(a, u(d))) = l3
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	*I(p.Add(a, v(u(d))+8)) = aK
	if aK == aJ {
		goto I
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 4))) = d + 8
I:
	*I(p.Add(a, v(u(d))+12)) = N
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4))) = d
	ch = *I(p.Add(a, u(l4)))
	*I(p.Add(a, u(l4))) = ch + 1
	ci = *I(p.Add(a, v(u(l0))+12))
	e = Fn16235(m, 424, ci, 9685386)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if e == 0 {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 416, 8))) = 0
	base.MemoryFill(m, e, i(0), i(413))
	C = e + 20
	ck = 3
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 6, 1))) = b(ck)
	D = 0
J:
	bA = C + D
	if D == 192 {
		goto K
	}
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+208+D)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(bA+7)), 0, 1))) = b(bB)
	if bB != 0 {
		D = D + 1
		goto J
	}
L:
	*H(p.Add(a, v(u(C))+2)) = h(D)
	aa = 0
	L = D + 8
M:
	bC = C + L
	if aa == 192 {
		goto N
	}
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa+i(k[43]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(bC)), 0, 1))) = b(bD)
	bE = 1
	if bD != 0 {
		aa = aa + bE
		L = L + bE
		goto M
	}
O:
	cn = L + -5
	*H(p.Add(a, u(C))) = h(cn)
	co = i(*H(p.Add(a, v(u(C))+2)))
	cp = L - co + -8
	*H(p.Add(a, v(u(C))+4)) = h(cp)
	*I(p.Add(a, v(u(e))+420)) = 1347
	*I(p.Add(a, v(u(e))+416)) = 515174
	bF = 0
	*I(p.Add(a, v(u(e))+16)) = bF
	*J(p.Add(a, u(e))) = 0
	aL = *I(p.Add(a, u(N)))
	*I(p.Add(a, v(u(e))+8)) = aL
	if aL == bF {
		goto P
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aL)), 12, 4))) = e + 8
P:
	*I(p.Add(a, v(u(e))+12)) = N
	*I(p.Add(a, v(u(l4))+4)) = e
	cq = *I(p.Add(a, u(l4)))
	*I(p.Add(a, u(l4))) = cq + 1
	if l5 == 0 {
		goto Q
	}
	Fn26999(m, l5, c+208, c, l2, 0)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
Q:
	bG = s + 4
	ab = *I(p.Add(a, v(u(ac))+4))
	cs = base.B2i32(s == ab)
	if s == ab {
		goto R
	}
	bH = bG
S:
	if s == ab {
		goto T
	}
	bI = bG
U:
	if bI == aN {
		goto h
	}
	s = bH
	goto m
l:
	m.G0 = c + 416
	return bJ
h:
	bJ = 0
	goto l
a:
	return 0
V:
	bJ = 1
	goto l
n:
	f = bR
	goto o
f:
	w = as
	n = 0
	goto b
p:
	if f&3 != 0 {
		goto W
	}
	t = f
	j = af
	l = E
	F = 1
d:
	if F == 0 {
		as = l
		goto f
	}
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if bT != 0 {
		goto X
	}
	w = l
	n = j
	goto b
W:
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))) = b(aP)
	if aP == 0 {
		w = E
		n = af
		goto b
	}
	ag = c + 209
	aQ = 191
	ah = f + 1
	if ah&3 == 0 {
		goto Y
	}
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))) = b(aR)
	if aR == 0 {
		w = ag
		n = aQ
		goto b
	}
	ai = c + 210
	aS = 190
	aj = f + 2
	if aj&3 == 0 {
		goto Z
	}
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))) = b(aT)
	if aT == 0 {
		w = ai
		n = aS
		goto b
	}
	aU = 3
	ak = c + 211
	aV = 189
	al = f + aU
	if al&aU == 0 {
		goto aa
	}
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 1))) = b(aW)
	if aW == 0 {
		w = ak
		n = aV
		goto b
	}
	t = f + 4
	j = 188
	l = c + 212
	F = 1
	goto d
Y:
	t = ah
	j = aQ
	l = ag
	F = 1
	goto d
Z:
	t = aj
	j = aS
	l = ai
	F = 1
	goto d
aa:
	t = al
	j = aV
	l = ak
	F = 1
	goto d
X:
	if u(j) < 4 {
		ap = t
		Q = j
		R = l
		goto i
	}
	O = t
	am = j
	P = l
ab:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	aX = -2139062144
	if (16843008-an|an)&aX != aX {
		a1 = O
		a2 = am
		a3 = P
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = an
	aY = 4
	aZ = P + aY
	a0 = O + aY
	ao = am + -4
	if 3 < u(ao) {
		O = a0
		am = ao
		P = aZ
		goto ab
	}
	ap = a0
	Q = ao
	R = aZ
	goto i
ac:
	as = a6
	goto f
s:
	a5 = 1
	a6 = T + a5
	a7 = ar + -1
	if a7 != 0 {
		aq = aq + a5
		ar = a7
		T = a6
		goto r
	}
	goto ac
u:
	g = bX
	goto v
g:
	y = aI
	r = 0
	goto c
w:
	if g&3 != 0 {
		goto ad
	}
	x = g
	o = au
	q = c
	G = 1
e:
	if G == 0 {
		aI = q
		goto g
	}
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if bZ != 0 {
		goto ae
	}
	y = q
	r = o
	goto c
ad:
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(a8)
	if a8 == 0 {
		y = c
		r = au
		goto c
	}
	a9 = 1
	av = c + a9
	ba = 191
	aw = g + a9
	if aw&3 == 0 {
		goto af
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 1))) = b(bb)
	if bb == 0 {
		y = av
		r = ba
		goto c
	}
	bc = 2
	ax = c + bc
	bd = 190
	ay = g + bc
	if ay&3 == 0 {
		goto ag
	}
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 1))) = b(be)
	if be == 0 {
		y = ax
		r = bd
		goto c
	}
	az = 3
	aA = c + az
	bf = 189
	aB = g + az
	if aB&az == 0 {
		goto ah
	}
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))) = b(bg)
	if bg == 0 {
		y = aA
		r = bf
		goto c
	}
	bh = 4
	x = g + bh
	o = 188
	q = c + bh
	G = 1
	goto e
af:
	x = aw
	o = ba
	q = av
	G = 1
	goto e
ag:
	x = ay
	o = bd
	q = ax
	G = 1
	goto e
ah:
	x = aB
	o = bf
	q = aA
	G = 1
	goto e
ae:
	if u(o) < 4 {
		aF = x
		W = o
		X = q
		goto j
	}
	U = x
	aC = o
	V = q
ai:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	bi = -2139062144
	if (16843008-aD|aD)&bi != bi {
		bm = U
		bn = aC
		bo = V
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4))) = aD
	bj = 4
	bk = V + bj
	bl = U + bj
	aE = aC + -4
	if 3 < u(aE) {
		U = bl
		aC = aE
		V = bk
		goto ai
	}
	aF = bl
	W = aE
	X = bk
	goto j
aj:
	aI = br
	goto g
z:
	bq = 1
	br = Y + bq
	bs = aH + -1
	if bs != 0 {
		aG = aG + bq
		aH = bs
		Y = br
		goto y
	}
	goto aj
k:
	goto V
D:
	cc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(bv+7)), 0, 1))) = b(cc)
	goto E
G:
	cd = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 1))) = b(cd)
	goto H
K:
	cl = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(bA+7)), 0, 1))) = b(cl)
	goto L
N:
	cm = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(bC)), 0, 1))) = b(cm)
	goto O
R:
	bH = s
	goto S
T:
	bI = ab
	goto U
}
func Fn27153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ae, b, f, af, ag, l, ah, A, B, c, n, C, ai, aj, D, ak i
	var al, o, am, an, ao, E, ap, aq, F, g, ar, G, H, as, at, q i
	var au, K, L, d, e, r, h, av, aw, N, ax, ay, s, az, aA, aB i
	var aC, aD, O, aE, aF, t, aG, aH, aI, w, aJ, aK, P, aL, aM, Q i
	var aN, aO, R, T, V, aP, aQ, x, aR, aS, W, aT, aU, y, aV, aW i
	var aX, X, aY, aZ, a0, a1, Y, a2, a3, a4, a5, Z, aa, a6, a7, ab i
	var k, a8, ac, ad, a9, ba, bb, z i
	var bc, bd j
	_, _ = ar, a8
	ae = m.G0
	b = ae - 32
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 0
	f = Fn9478(m, l2)
	a = m.M
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 404, 4)))
	l = m.T0[ag].(func(*base.Module, i) i)(m, l3)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if A == B {
		goto e
	}
	c = A
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if n != 0 {
		goto g
	}
	C = 0
h:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 32, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai+-48)), 0, 4)))
	D = C + aj
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 20, 4)))
	o = m.T0[al].(func(*base.Module, i) i)(m, D)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	ao = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if ao < 0 {
		goto i
	}
	E = o
j:
	ap = Fn27012(m, l0, l1, E, b+24)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		goto b
	}
	F = c + 4
	g = *I(p.Add(a, v(u(l))+4))
	ar = base.B2i32(c == g)
	if c == g {
		goto k
	}
	G = F
l:
	if c == g {
		goto m
	}
	H = F
n:
	if H != B {
		c = G
		goto f
	}
e:
	as = *I(p.Add(a, u(l3)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 404, 4)))
	q = m.T0[at].(func(*base.Module, i) i)(m, l3)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if K == L {
		goto o
	}
	d = K
p:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	r = e + 32
	if e != 0 {
		goto q
	}
	h = 0
r:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av+-48)), 0, 4)))
	N = h + aw
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 20, 4)))
	s = m.T0[ay].(func(*base.Module, i) i)(m, N)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	aB = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	aC = *I(p.Add(a, v(u(e))+32))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC+-48)), 0, 4)))
	O = h + aD
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 20, 4)))
	t = m.T0[aF].(func(*base.Module, i) i)(m, O)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aI = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if aI < 0 {
		goto s
	}
	w = t
t:
	aJ = *I(p.Add(a, v(u(e))+32))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ+-48)), 0, 4)))
	P = h + aK
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 20, 4)))
	Q = m.T0[aM].(func(*base.Module, i) i)(m, P)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(Q)), 11, 1))))
	if R < 0 {
		goto u
	}
	T = R
v:
	V = 0
	if u(T) <= u(f+5) {
		x = V
		goto c
	}
	aP = Fn9463(m, w, l2, f)
	a = m.M
	if aP != 0 {
		x = V
		goto c
	}
	aQ = Fn9463(m, w+f, 11021400, 5)
	a = m.M
	x = base.B2i32(aQ == 0)
c:
	if x == 0 {
		goto w
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR+-48)), 0, 4)))
	W = r + aS
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 20, 4)))
	y = m.T0[aU].(func(*base.Module, i) i)(m, W)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	aX = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if aX < 0 {
		goto x
	}
	X = y
y:
	bc = Fn9458(m, X+f+5, b+20, 10)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = Fn27089(m, l0, l5, base.I32_wrap_i64(bc), b+12, 1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ != 0 {
		z = 1
		goto d
	}
	a1 = *I(p.Add(a, v(u(b))+12))
	aa = a1
z:
	a6 = Fn27012(m, l0, l4, aa, b+24)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 != 0 {
		goto b
	}
A:
	ab = d + 4
	k = *I(p.Add(a, v(u(q))+4))
	a8 = base.B2i32(d == k)
	if d == k {
		goto B
	}
	ac = ab
C:
	if d == k {
		goto D
	}
	ad = ab
E:
	if ad != L {
		d = ac
		goto p
	}
o:
	a9 = *I(p.Add(a, v(u(b))+28))
	if a9 == 0 {
		goto F
	}
	bd = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 1500, 4))))
	ba = Fn15020(m, l0+776, b+24, bd)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba != 0 {
		goto b
	}
F:
	z = 0
d:
	m.G0 = b + 32
	return z
b:
	z = 1
	goto d
a:
	return 0
g:
	C = n + 32
	goto h
i:
	E = an
	goto j
k:
	G = c
	goto l
m:
	H = g
	goto n
q:
	h = r
	goto r
w:
	Y = *I(p.Add(a, base.MemoryEA(m, 0, 17710968, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 112, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 32, 4)))
	a4 = m.T0[a3].(func(*base.Module, i, i, i) i)(m, Y, l1, l4)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 == 0 {
		goto A
	}
	if aB < 0 {
		goto G
	}
	Z = s
H:
	aa = Z
	goto z
s:
	w = aH
	goto t
u:
	T = aO
	goto v
x:
	X = aW
	goto y
G:
	Z = aA
	goto H
B:
	ac = d
	goto C
D:
	ad = k
	goto E
}
func Fn28811(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Y, b, Z, y, aa, ab, h, j, c, z, l, ac, A, ad, B, C i
	var ae, D, af, ag, E, ah, ai, n, o, d, F, q, aj, G, ak, H i
	var J, al, am, K, e, L, an, ao, r, f, N, s, ap, O, aq, P i
	var Q, ar, as, R, at, au, S, av, aw, t, w, g, T, x, ax, U i
	var ay, V, W, az, X, aA i
	_, _, _ = af, ar, at
	Y = m.G0
	b = Y - 144
	m.G0 = b
	if l2&l1 == 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 140, 4))) = 84
	switch l2 + -1 {
	case 0:
		goto h
	case 1:
		goto i
	case 2, 4, 5, 6:
		goto a
	case 3:
		goto j
	case 7:
		goto k
	default:
	}
	if l2 != 16 {
		goto a
	}
	X = 0
	Fn52178(m, 1041, X, X)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
a:
	m.G0 = b + 144
	return l2
k:
	R = 0
	at = Fn52019(m, l0, b+48, b+140, R, R)
	a = m.M
	au = m.G1
	S = *I(p.Add(a, base.MemoryEA(m, v(u(au+384)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 1756, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 52, 4)))
	t = 1366
	w = 0
	g = -40
l:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(k[2]))), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(k[3]))), 0, 4)))
	if t < x {
		goto c
	}
	if T+x <= t {
		goto c
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 4, 4)))
	U = 2
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax+(t-x)<<(uint(U)%32)+w<<(uint(U)%32))), 0, 4)))
	W = ay
m:
	*I(p.Add(a, v(u(b))+44)) = -1
	*I(p.Add(a, v(u(b))+40)) = 9359917
	*I(p.Add(a, v(u(b))+32)) = 882979
	*I(p.Add(a, v(u(b))+36)) = b + 48
	Fn25222(m, S, 1, 1366, W, b+32)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	goto a
j:
	am = m.G1
	K = *I(p.Add(a, base.MemoryEA(m, v(u(am+384)), 0, 4)))
	e = 1365
	L = 0
	an = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 1756, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 52, 4)))
	r = L
	f = -40
n:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[2]))), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[3]))), 0, 4)))
	if e < s {
		goto d
	}
	if N+s <= e {
		goto d
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 4, 4)))
	O = 2
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap+(e-s)<<(uint(O)%32)+r<<(uint(O)%32))), 0, 4)))
	Q = aq
o:
	ar = Fn24115(m, K, e, L, 1, Q, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	goto a
i:
	D = 0
	af = Fn52019(m, l0, b+48, b+140, D, D)
	a = m.M
	ag = m.G1
	E = *I(p.Add(a, base.MemoryEA(m, v(u(ag+384)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 1756, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 52, 4)))
	n = 1292
	o = 0
	d = -40
p:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[2]))), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[3]))), 0, 4)))
	if n < q {
		goto e
	}
	if F+q <= n {
		goto e
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 4, 4)))
	G = 2
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj+(n-q)<<(uint(G)%32)+o<<(uint(G)%32))), 0, 4)))
	J = ak
q:
	*I(p.Add(a, v(u(b))+16)) = 882979
	*I(p.Add(a, v(u(b))+20)) = b + 48
	Fn25222(m, E, 1, 1292, J, b+16)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	goto a
h:
	Z = m.G1
	y = *I(p.Add(a, base.MemoryEA(m, v(u(Z+384)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 1756, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 52, 4)))
	h = 1265
	j = 0
	c = -40
r:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[2]))), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[3]))), 0, 4)))
	if h < l {
		goto f
	}
	if z+l <= h {
		goto f
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	A = 2
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac+(h-l)<<(uint(A)%32)+j<<(uint(A)%32))), 0, 4)))
	C = ad
s:
	*I(p.Add(a, v(u(b))+4)) = -1
	*I(p.Add(a, u(b))) = 9359917
	Fn25222(m, y, 1, 1265, C, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	goto a
t:
	C = 433701
	goto s
f:
	B = c + 4
	if B != 0 {
		j = z + j
		c = B
		goto r
	}
	goto t
b:
	return 0
u:
	J = 433701
	goto q
e:
	H = d + 4
	if H != 0 {
		o = F + o
		d = H
		goto p
	}
	goto u
v:
	Q = 433701
	goto o
d:
	P = f + 4
	if P != 0 {
		r = N + r
		f = P
		goto n
	}
	goto v
g:
	W = 433701
	goto m
c:
	V = g + 4
	if V != 0 {
		w = T + w
		g = V
		goto l
	}
	goto g
	goto g
}
func Fn31132(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var bc, e, g, o, bd, N, O, P, Q, R, z, S, T, U, be, bf i
	var bg, h, V, W, X, bh, bi, bj, Y, Z, k, aa, bk, bl, bm, ab i
	var ac, bn, bo, bp, ad, ae, c, bq, br, bs, bt, t, af, bu, bv, bw i
	var A, ag, bx, by, bz, f, l, C, bA, q, ah, bB, bC, ai, aj, ak i
	var w, n, al, am, an, bD, bE, bF, ao, ap, bG, bH, bI, aq, ar, E i
	var as, at, au, av, aw, ax, x, bJ, ay, az, aA, aB, r, bK, aC, aD i
	var aE, F, bL, aF, aG, G, aH, aI, aJ, bM, aK, bN, bO, bP, aL, aM i
	var bQ, bR, bS, aN, aO, H, aP, aQ, K, L, bT, bU, bV, bW, aR, aS i
	var s, bX, aT, aU, y, bY, aV, aW, aX, aY i
	var bZ, b0, aZ, b1, b2, b3, b4, b5, b6, b7, b8, b9 j
	var a0, a1, ca, cb, a2, cc, cd, a3, ce, cf, a4, cg, ch, a5, a6, ci d
	var a7, a8, a9, ba, bb d
	_, _, _, _ = bJ, bK, bX, bY
	bc = m.G0
	e = bc - 32
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 3
	bZ = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	*J(p.Add(a, v(u(l2))+8)) = bZ
	b0 = *J(p.Add(a, base.MemoryEA(m, v(u(l3+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8))) = b0
	g = l2 + 64
	o = 0
k:
	if o == 8 {
		goto l
	}
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+o)), 0, 4)))
	switch bd + 1 {
	case 0:
		goto m
	default:
	case 2:
		goto n
	}
	if o != 0 {
		goto o
	}
	R = 56
p:
	z = l3 + R
	b7 = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = b7
	S = 16
	b8 = *J(p.Add(a, base.MemoryEA(m, v(u(z+S)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+S)), 0, 8))) = b8
	T = 8
	b9 = *J(p.Add(a, base.MemoryEA(m, v(u(z+T)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+T)), 0, 8))) = b9
c:
	g = g + 104
	o = o + 4
	goto k
q:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 12, 4)))
	bg = Fn31190(m, l5)
	a = m.M
	h = Fn29558(m, be, bf, bg)
	a = m.M
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 28, 4)))
	W = 0
	if V != 0 {
		k = V
		goto r
	}
	X = 1
	bh = Fn30929(m, l0, W)
	a = m.M
	bi = Fn30929(m, l0, X)
	a = m.M
	bj = Fn31170(m, l1, W)
	a = m.M
	a0 = Fn30739(m, bh, bi, bj, l6)
	a = m.M
	if base.F64_gt(a0, d(0)) != 0 {
		goto s
	}
	Y = -1
t:
	if base.F64_eq(a0, d(0)) != 0 {
		goto u
	}
	Z = Y
v:
	k = Z
r:
	aa = *I(p.Add(a, v(u(l5))+4))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 4)))
	bm = Fn31189(m, l5)
	a = m.M
	ab = Fn29558(m, bk, bl, bm)
	a = m.M
	if ab != 0 {
		c = ab
		goto w
	}
	ac = 1
	bn = Fn30929(m, l0, 0)
	a = m.M
	bo = Fn30929(m, l0, ac)
	a = m.M
	bp = Fn31170(m, l1, 2)
	a = m.M
	a1 = Fn30739(m, bn, bo, bp, l6)
	a = m.M
	if base.F64_gt(a1, d(0)) != 0 {
		goto x
	}
	ad = -1
y:
	if base.F64_eq(a1, d(0)) != 0 {
		goto z
	}
	ae = ad
A:
	c = ae
w:
	if k*c == -1 {
		goto B
	}
	bq = *I(p.Add(a, v(u(l5))+8))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 12, 4)))
	bs = Fn31189(m, l5)
	a = m.M
	bt = Fn31190(m, l5)
	a = m.M
	t = Fn29558(m, br, bs, bt)
	a = m.M
	af = *I(p.Add(a, v(u(l5))+4))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 8, 4)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 12, 4)))
	bw = Fn31190(m, l5)
	a = m.M
	A = Fn29558(m, bu, bv, bw)
	a = m.M
	ag = *I(p.Add(a, v(u(l5))+8))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 12, 4)))
	bz = Fn31189(m, l5)
	a = m.M
	f = Fn29558(m, bx, by, bz)
	a = m.M
	l = base.B2i32(c == 0) & base.B2i32(f*k != 1)
	if A == k {
		goto d
	}
	if A == c {
		goto d
	}
	if c|k != 0 {
		goto e
	}
	if A == -1 {
		goto e
	}
d:
	if c|h != 0 {
		goto C
	}
	C = 0
	bA = m.G0
	q = bA - 16
	m.G0 = q
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4))) = l6
	ah = 1
	switch t + ah {
	case 0:
		goto D
	default:
		w = C
	case 2:
		goto E
	}
b:
	m.G0 = q + 16
	if w != 0 {
		goto a
	}
C:
	if base.B2i32(t != 0)|l != 0 {
		goto F
	}
	n = 2
	al = Fn30929(m, l0, n)
	a = m.M
	ca = *D(p.Add(a, v(u(l2))+8))
	cb = *D(p.Add(a, base.MemoryEA(m, v(u(al)), 8, 8)))
	a2 = base.F64_sub(ca, cb)
	cc = *D(p.Add(a, v(u(l2))+16))
	cd = *D(p.Add(a, base.MemoryEA(m, v(u(al)), 16, 8)))
	a3 = base.F64_sub(cc, cd)
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 8))) = base.F64_add(base.F64_mul(a2, a2), base.F64_mul(a3, a3))
	am = Fn31170(m, l1, n)
	a = m.M
	ce = *D(p.Add(a, v(u(l2))+8))
	cf = *D(p.Add(a, base.MemoryEA(m, v(u(am)), 8, 8)))
	a4 = base.F64_sub(ce, cf)
	cg = *D(p.Add(a, v(u(l2))+16))
	ch = *D(p.Add(a, base.MemoryEA(m, v(u(am)), 16, 8)))
	a5 = base.F64_sub(cg, ch)
	a6 = base.F64_add(base.F64_mul(a4, a4), base.F64_mul(a5, a5))
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 192, 8))) = a6
	ci = *D(p.Add(a, v(u(l2))+88))
	if base.F64_lt(ci, a6) == 0 {
		goto G
	}
	an = 1
	bD = Fn31170(m, l1, an)
	a = m.M
	bE = Fn31170(m, l1, n)
	a = m.M
	bF = Fn30929(m, l0, n)
	a = m.M
	a7 = Fn30739(m, bD, bE, bF, l6)
	a = m.M
	a8 = d(0)
	ao = base.F64_gt(a7, a8)
	if ao|base.F64_lt(a7, a8) != an {
		goto f
	}
	E = ao
H:
	if E != 0 {
		goto I
	}
	as = 1
J:
	*I(p.Add(a, v(u(l2))+144)) = as
	if E != 0 {
		goto K
	}
	at = 2
L:
	*I(p.Add(a, v(u(l2))+40)) = at
M:
	return
l:
	m.G0 = e + 32
	goto q
m:
	P = 8
	aX = 16
	Q = e + aX
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = 0
	Fn29578(m, e+P)
	a = m.M
	b4 = *J(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+aX)), 0, 8))) = b4
	b5 = *J(p.Add(a, u(Q)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+P)), 0, 8))) = b5
	b6 = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = b6
	goto c
n:
	N = 8
	aY = 16
	O = e + aY
	aZ = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = aZ
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = aZ
	Fn29578(m, e+N)
	a = m.M
	b1 = *J(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+aY)), 0, 8))) = b1
	b2 = *J(p.Add(a, u(O)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+N)), 0, 8))) = b2
	b3 = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = b3
	goto c
o:
	R = 80
	goto p
a:
	return
B:
	aK = *I(p.Add(a, v(u(l5))+4))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 8, 4)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 4)))
	bP = Fn31190(m, l5)
	a = m.M
	aL = Fn29558(m, bN, bO, bP)
	a = m.M
	if aL != 0 {
		H = aL
		goto N
	}
	aM = 1
	bQ = Fn30929(m, l0, 0)
	a = m.M
	bR = Fn30929(m, l0, aM)
	a = m.M
	bS = Fn30929(m, l0, 2)
	a = m.M
	bb = Fn30739(m, bQ, bR, bS, l6)
	a = m.M
	if base.F64_gt(bb, d(0)) != 0 {
		goto O
	}
	aN = -1
P:
	if base.F64_eq(bb, d(0)) != 0 {
		goto Q
	}
	aO = aN
R:
	H = aO
N:
	if H != k {
		goto g
	}
	if h != 0 {
		goto S
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = 3
	aP = 1
	if c == aP {
		goto T
	}
	aQ = 2
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = aQ
	return
s:
	Y = X
	goto t
u:
	Z = 0
	goto v
x:
	ad = ac
	goto y
z:
	ae = 0
	goto A
e:
	aF = 1
	if f == aF {
		goto V
	}
	aG = aF
W:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = aG
	G = 1
	if c == G {
		goto X
	}
	aH = 2
Y:
	if k == 1 {
		goto Z
	}
	aI = aH
aa:
	if l != 0 {
		goto ab
	}
	aJ = aI
ac:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = aJ
	if l != 0 {
		goto a
	}
	bM = 1
	*B(p.Add(a, v(u(l2))+28)) = b(bM)
	return
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = ai
	*I(p.Add(a, v(u(l2))+40)) = aj
	ak = 1
	*B(p.Add(a, v(u(l2))+28)) = b(ak)
	w = ak
	goto b
E:
	bC = Fn31194(m, q+12, l1, l0)
	a = m.M
	if bC == 0 {
		w = C
		goto b
	}
	ai = 3
	aj = ah
	goto h
D:
	bB = Fn31193(m, q+12, l0, l1)
	a = m.M
	if bB == 0 {
		w = C
		goto b
	}
	ai = 1
	aj = 3
	goto h
F:
	if h != 0 {
		goto ad
	}
	au = 3
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = au
	av = 1
	if f == av {
		goto ae
	}
	aw = av
af:
	if l != 0 {
		goto ag
	}
	ax = aw
ah:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = ax
	return
f:
	ar = 4
	*I(p.Add(a, v(u(l2))+144)) = ar
	*I(p.Add(a, v(u(l2))+40)) = ar
	goto M
G:
	ap = 1
	bG = Fn30929(m, l0, ap)
	a = m.M
	bH = Fn30929(m, l0, n)
	a = m.M
	bI = Fn31170(m, l1, n)
	a = m.M
	a9 = Fn30739(m, bG, bH, bI, l6)
	a = m.M
	ba = d(0)
	aq = base.F64_lt(a9, ba)
	if base.F64_gt(a9, ba)|aq == ap {
		E = aq
		goto H
	}
	goto f
I:
	as = 2
	goto J
K:
	at = 1
	goto L
ad:
	if h != t {
		goto i
	}
	if f*h == -1 {
		goto i
	}
	x = 1
	bJ = base.B2i32(f == x)
	if f == x {
		goto ai
	}
	ay = 2
aj:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = ay
	if f == x {
		goto ak
	}
	az = 1
al:
	if l != 0 {
		goto am
	}
	aA = az
an:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = aA
	return
ae:
	aw = 2
	goto af
ag:
	ax = au
	goto ah
i:
	aB = 0 - f
	if t != aB {
		goto ao
	}
	r = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))) = b(r)
	bK = base.B2i32(f == r)
	if f == r {
		goto ap
	}
	aC = 2
aq:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = aC
	if f == r {
		goto ar
	}
	aD = 1
as:
	*I(p.Add(a, v(u(l2))+40)) = aD
	return
ai:
	ay = x
	goto aj
ak:
	az = 2
	goto al
am:
	aA = 3
	goto an
ao:
	if h != aB {
		goto a
	}
	aE = 1
	if f == aE {
		goto at
	}
	F = aE
au:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = F
	*I(p.Add(a, v(u(l2))+40)) = F
	if l == 0 {
		goto av
	}
	*I(p.Add(a, v(u(l2))+144)) = 3
	return
ap:
	aC = r
	goto aq
ar:
	aD = 2
	goto as
at:
	F = 2
	goto au
av:
	bL = 1
	*B(p.Add(a, v(u(l2))+28)) = b(bL)
	return
V:
	aG = 2
	goto W
X:
	aH = G
	goto Y
Z:
	aI = G
	goto aa
ab:
	aJ = 3
	goto ac
g:
	if H != c {
		goto j
	}
	bT = *I(p.Add(a, v(u(l5))+8))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 12, 4)))
	bV = Fn31189(m, l5)
	a = m.M
	bW = Fn31190(m, l5)
	a = m.M
	aR = Fn29558(m, bU, bV, bW)
	a = m.M
	if aR != 0 {
		goto aw
	}
	aS = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = aS
	*I(p.Add(a, v(u(l2))+40)) = aS
	return
O:
	aN = aM
	goto P
Q:
	aO = 0
	goto R
S:
	if h != c {
		goto g
	}
	K = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))) = b(K)
	if c == K {
		goto ax
	}
	L = 2
ay:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = L
	*I(p.Add(a, v(u(l2))+40)) = L
	return
T:
	aQ = aP
	goto U
ax:
	L = K
	goto ay
j:
	y = 1
	bY = base.B2i32(c == y)
	if c == y {
		goto az
	}
	aV = 2
aA:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = aV
	if c == y {
		goto aB
	}
	aW = 1
aC:
	*I(p.Add(a, v(u(l2))+40)) = aW
	goto a
aw:
	if aR != c {
		goto j
	}
	s = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))) = b(s)
	bX = base.B2i32(c == s)
	if c == s {
		goto aD
	}
	aT = s
aE:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = aT
	if c == s {
		goto aF
	}
	aU = 2
aG:
	*I(p.Add(a, v(u(l2))+40)) = aU
	return
aD:
	aT = 2
	goto aE
aF:
	aU = 1
	goto aG
az:
	aV = y
	goto aA
aB:
	aW = 2
	goto aC
}
func Fn31221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var bc, e, g, o, bd, N, O, P, Q, R, z, S, T, U, be, bf i
	var bg, h, V, W, X, bh, bi, bj, Y, Z, k, aa, bk, bl, bm, ab i
	var ac, bn, bo, bp, ad, ae, c, bq, br, bs, bt, t, af, bu, bv, bw i
	var A, ag, bx, by, bz, f, l, C, bA, q, ah, bB, bC, ai, aj, ak i
	var w, n, al, am, an, bD, bE, bF, ao, ap, bG, bH, bI, aq, ar, E i
	var as, at, au, av, aw, ax, x, bJ, ay, az, aA, aB, r, bK, aC, aD i
	var aE, F, bL, aF, aG, G, aH, aI, aJ, bM, aK, bN, bO, bP, aL, aM i
	var bQ, bR, bS, aN, aO, H, aP, aQ, K, L, bT, bU, bV, bW, aR, aS i
	var s, bX, aT, aU, y, bY, aV, aW, aX, aY i
	var bZ, b0, aZ, b1, b2, b3, b4, b5, b6, b7, b8, b9 j
	var a0, a1, ca, cb, a2, cc, cd, a3, ce, cf, a4, cg, ch, a5, a6, ci d
	var a7, a8, a9, ba, bb d
	_, _, _, _ = bJ, bK, bX, bY
	bc = m.G0
	e = bc - 32
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 3
	bZ = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	*J(p.Add(a, v(u(l2))+8)) = bZ
	b0 = *J(p.Add(a, base.MemoryEA(m, v(u(l3+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8))) = b0
	g = l2 + 64
	o = 0
k:
	if o == 8 {
		goto l
	}
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+o)), 0, 4)))
	switch bd + 1 {
	case 0:
		goto m
	default:
	case 2:
		goto n
	}
	if o != 0 {
		goto o
	}
	R = 56
p:
	z = l3 + R
	b7 = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = b7
	S = 16
	b8 = *J(p.Add(a, base.MemoryEA(m, v(u(z+S)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+S)), 0, 8))) = b8
	T = 8
	b9 = *J(p.Add(a, base.MemoryEA(m, v(u(z+T)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+T)), 0, 8))) = b9
c:
	g = g + 104
	o = o + 4
	goto k
q:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 12, 4)))
	bg = Fn31245(m, l5)
	a = m.M
	h = Fn29558(m, be, bf, bg)
	a = m.M
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 28, 4)))
	W = 0
	if V != 0 {
		k = V
		goto r
	}
	X = 1
	bh = Fn30929(m, l0, W)
	a = m.M
	bi = Fn30929(m, l0, X)
	a = m.M
	bj = Fn30929(m, l1, W)
	a = m.M
	a0 = Fn30739(m, bh, bi, bj, l6)
	a = m.M
	if base.F64_gt(a0, d(0)) != 0 {
		goto s
	}
	Y = -1
t:
	if base.F64_eq(a0, d(0)) != 0 {
		goto u
	}
	Z = Y
v:
	k = Z
r:
	aa = *I(p.Add(a, v(u(l5))+4))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 4)))
	bm = Fn31244(m, l5)
	a = m.M
	ab = Fn29558(m, bk, bl, bm)
	a = m.M
	if ab != 0 {
		c = ab
		goto w
	}
	ac = 1
	bn = Fn30929(m, l0, 0)
	a = m.M
	bo = Fn30929(m, l0, ac)
	a = m.M
	bp = Fn30929(m, l1, 2)
	a = m.M
	a1 = Fn30739(m, bn, bo, bp, l6)
	a = m.M
	if base.F64_gt(a1, d(0)) != 0 {
		goto x
	}
	ad = -1
y:
	if base.F64_eq(a1, d(0)) != 0 {
		goto z
	}
	ae = ad
A:
	c = ae
w:
	if k*c == -1 {
		goto B
	}
	bq = *I(p.Add(a, v(u(l5))+8))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 12, 4)))
	bs = Fn31244(m, l5)
	a = m.M
	bt = Fn31245(m, l5)
	a = m.M
	t = Fn29558(m, br, bs, bt)
	a = m.M
	af = *I(p.Add(a, v(u(l5))+4))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 8, 4)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 12, 4)))
	bw = Fn31245(m, l5)
	a = m.M
	A = Fn29558(m, bu, bv, bw)
	a = m.M
	ag = *I(p.Add(a, v(u(l5))+8))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 12, 4)))
	bz = Fn31244(m, l5)
	a = m.M
	f = Fn29558(m, bx, by, bz)
	a = m.M
	l = base.B2i32(c == 0) & base.B2i32(f*k != 1)
	if A == k {
		goto d
	}
	if A == c {
		goto d
	}
	if c|k != 0 {
		goto e
	}
	if A == -1 {
		goto e
	}
d:
	if c|h != 0 {
		goto C
	}
	C = 0
	bA = m.G0
	q = bA - 16
	m.G0 = q
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4))) = l6
	ah = 1
	switch t + ah {
	case 0:
		goto D
	default:
		w = C
	case 2:
		goto E
	}
b:
	m.G0 = q + 16
	if w != 0 {
		goto a
	}
C:
	if base.B2i32(t != 0)|l != 0 {
		goto F
	}
	n = 2
	al = Fn30929(m, l0, n)
	a = m.M
	ca = *D(p.Add(a, v(u(l2))+8))
	cb = *D(p.Add(a, base.MemoryEA(m, v(u(al)), 8, 8)))
	a2 = base.F64_sub(ca, cb)
	cc = *D(p.Add(a, v(u(l2))+16))
	cd = *D(p.Add(a, base.MemoryEA(m, v(u(al)), 16, 8)))
	a3 = base.F64_sub(cc, cd)
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 8))) = base.F64_add(base.F64_mul(a2, a2), base.F64_mul(a3, a3))
	am = Fn30929(m, l1, n)
	a = m.M
	ce = *D(p.Add(a, v(u(l2))+8))
	cf = *D(p.Add(a, base.MemoryEA(m, v(u(am)), 8, 8)))
	a4 = base.F64_sub(ce, cf)
	cg = *D(p.Add(a, v(u(l2))+16))
	ch = *D(p.Add(a, base.MemoryEA(m, v(u(am)), 16, 8)))
	a5 = base.F64_sub(cg, ch)
	a6 = base.F64_add(base.F64_mul(a4, a4), base.F64_mul(a5, a5))
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 192, 8))) = a6
	ci = *D(p.Add(a, v(u(l2))+88))
	if base.F64_lt(ci, a6) == 0 {
		goto G
	}
	an = 1
	bD = Fn30929(m, l1, an)
	a = m.M
	bE = Fn30929(m, l1, n)
	a = m.M
	bF = Fn30929(m, l0, n)
	a = m.M
	a7 = Fn30739(m, bD, bE, bF, l6)
	a = m.M
	a8 = d(0)
	ao = base.F64_gt(a7, a8)
	if ao|base.F64_lt(a7, a8) != an {
		goto f
	}
	E = ao
H:
	if E != 0 {
		goto I
	}
	as = 1
J:
	*I(p.Add(a, v(u(l2))+144)) = as
	if E != 0 {
		goto K
	}
	at = 2
L:
	*I(p.Add(a, v(u(l2))+40)) = at
M:
	return
l:
	m.G0 = e + 32
	goto q
m:
	P = 8
	aX = 16
	Q = e + aX
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = 0
	Fn29578(m, e+P)
	a = m.M
	b4 = *J(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+aX)), 0, 8))) = b4
	b5 = *J(p.Add(a, u(Q)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+P)), 0, 8))) = b5
	b6 = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = b6
	goto c
n:
	N = 8
	aY = 16
	O = e + aY
	aZ = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = aZ
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = aZ
	Fn29578(m, e+N)
	a = m.M
	b1 = *J(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+aY)), 0, 8))) = b1
	b2 = *J(p.Add(a, u(O)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+N)), 0, 8))) = b2
	b3 = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = b3
	goto c
o:
	R = 80
	goto p
a:
	return
B:
	aK = *I(p.Add(a, v(u(l5))+4))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 8, 4)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 4)))
	bP = Fn31245(m, l5)
	a = m.M
	aL = Fn29558(m, bN, bO, bP)
	a = m.M
	if aL != 0 {
		H = aL
		goto N
	}
	aM = 1
	bQ = Fn30929(m, l0, 0)
	a = m.M
	bR = Fn30929(m, l0, aM)
	a = m.M
	bS = Fn30929(m, l0, 2)
	a = m.M
	bb = Fn30739(m, bQ, bR, bS, l6)
	a = m.M
	if base.F64_gt(bb, d(0)) != 0 {
		goto O
	}
	aN = -1
P:
	if base.F64_eq(bb, d(0)) != 0 {
		goto Q
	}
	aO = aN
R:
	H = aO
N:
	if H != k {
		goto g
	}
	if h != 0 {
		goto S
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = 3
	aP = 1
	if c == aP {
		goto T
	}
	aQ = 2
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = aQ
	return
s:
	Y = X
	goto t
u:
	Z = 0
	goto v
x:
	ad = ac
	goto y
z:
	ae = 0
	goto A
e:
	aF = 1
	if f == aF {
		goto V
	}
	aG = aF
W:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = aG
	G = 1
	if c == G {
		goto X
	}
	aH = 2
Y:
	if k == 1 {
		goto Z
	}
	aI = aH
aa:
	if l != 0 {
		goto ab
	}
	aJ = aI
ac:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = aJ
	if l != 0 {
		goto a
	}
	bM = 1
	*B(p.Add(a, v(u(l2))+28)) = b(bM)
	return
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = ai
	*I(p.Add(a, v(u(l2))+40)) = aj
	ak = 1
	*B(p.Add(a, v(u(l2))+28)) = b(ak)
	w = ak
	goto b
E:
	bC = Fn31246(m, q+12, l1, l0)
	a = m.M
	if bC == 0 {
		w = C
		goto b
	}
	ai = 3
	aj = ah
	goto h
D:
	bB = Fn31246(m, q+12, l0, l1)
	a = m.M
	if bB == 0 {
		w = C
		goto b
	}
	ai = 1
	aj = 3
	goto h
F:
	if h != 0 {
		goto ad
	}
	au = 3
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = au
	av = 1
	if f == av {
		goto ae
	}
	aw = av
af:
	if l != 0 {
		goto ag
	}
	ax = aw
ah:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = ax
	return
f:
	ar = 4
	*I(p.Add(a, v(u(l2))+144)) = ar
	*I(p.Add(a, v(u(l2))+40)) = ar
	goto M
G:
	ap = 1
	bG = Fn30929(m, l0, ap)
	a = m.M
	bH = Fn30929(m, l0, n)
	a = m.M
	bI = Fn30929(m, l1, n)
	a = m.M
	a9 = Fn30739(m, bG, bH, bI, l6)
	a = m.M
	ba = d(0)
	aq = base.F64_lt(a9, ba)
	if base.F64_gt(a9, ba)|aq == ap {
		E = aq
		goto H
	}
	goto f
I:
	as = 2
	goto J
K:
	at = 1
	goto L
ad:
	if h != t {
		goto i
	}
	if f*h == -1 {
		goto i
	}
	x = 1
	bJ = base.B2i32(f == x)
	if f == x {
		goto ai
	}
	ay = 2
aj:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = ay
	if f == x {
		goto ak
	}
	az = 1
al:
	if l != 0 {
		goto am
	}
	aA = az
an:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = aA
	return
ae:
	aw = 2
	goto af
ag:
	ax = au
	goto ah
i:
	aB = 0 - f
	if t != aB {
		goto ao
	}
	r = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))) = b(r)
	bK = base.B2i32(f == r)
	if f == r {
		goto ap
	}
	aC = 2
aq:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = aC
	if f == r {
		goto ar
	}
	aD = 1
as:
	*I(p.Add(a, v(u(l2))+40)) = aD
	return
ai:
	ay = x
	goto aj
ak:
	az = 2
	goto al
am:
	aA = 3
	goto an
ao:
	if h != aB {
		goto a
	}
	aE = 1
	if f == aE {
		goto at
	}
	F = aE
au:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = F
	*I(p.Add(a, v(u(l2))+40)) = F
	if l == 0 {
		goto av
	}
	*I(p.Add(a, v(u(l2))+144)) = 3
	return
ap:
	aC = r
	goto aq
ar:
	aD = 2
	goto as
at:
	F = 2
	goto au
av:
	bL = 1
	*B(p.Add(a, v(u(l2))+28)) = b(bL)
	return
V:
	aG = 2
	goto W
X:
	aH = G
	goto Y
Z:
	aI = G
	goto aa
ab:
	aJ = 3
	goto ac
g:
	if H != c {
		goto j
	}
	bT = *I(p.Add(a, v(u(l5))+8))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 12, 4)))
	bV = Fn31244(m, l5)
	a = m.M
	bW = Fn31245(m, l5)
	a = m.M
	aR = Fn29558(m, bU, bV, bW)
	a = m.M
	if aR != 0 {
		goto aw
	}
	aS = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = aS
	*I(p.Add(a, v(u(l2))+40)) = aS
	return
O:
	aN = aM
	goto P
Q:
	aO = 0
	goto R
S:
	if h != c {
		goto g
	}
	K = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))) = b(K)
	if c == K {
		goto ax
	}
	L = 2
ay:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = L
	*I(p.Add(a, v(u(l2))+40)) = L
	return
T:
	aQ = aP
	goto U
ax:
	L = K
	goto ay
j:
	y = 1
	bY = base.B2i32(c == y)
	if c == y {
		goto az
	}
	aV = 2
aA:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = aV
	if c == y {
		goto aB
	}
	aW = 1
aC:
	*I(p.Add(a, v(u(l2))+40)) = aW
	goto a
aw:
	if aR != c {
		goto j
	}
	s = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))) = b(s)
	bX = base.B2i32(c == s)
	if c == s {
		goto aD
	}
	aT = s
aE:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = aT
	if c == s {
		goto aF
	}
	aU = 2
aG:
	*I(p.Add(a, v(u(l2))+40)) = aU
	return
aD:
	aT = 2
	goto aE
aF:
	aU = 1
	goto aG
az:
	aV = y
	goto aA
aB:
	aW = 2
	goto aC
}
func Fn31269(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var bc, e, g, o, bd, N, O, P, Q, R, z, S, T, U, be, bf i
	var bg, h, V, W, X, bh, bi, bj, Y, Z, k, aa, bk, bl, bm, ab i
	var ac, bn, bo, bp, ad, ae, c, bq, br, bs, bt, t, af, bu, bv, bw i
	var A, ag, bx, by, bz, f, l, C, bA, q, ah, bB, bC, ai, aj, ak i
	var w, n, al, am, an, bD, bE, bF, ao, ap, bG, bH, bI, aq, ar, E i
	var as, at, au, av, aw, ax, x, bJ, ay, az, aA, aB, r, bK, aC, aD i
	var aE, F, bL, aF, aG, G, aH, aI, aJ, bM, aK, bN, bO, bP, aL, aM i
	var bQ, bR, bS, aN, aO, H, aP, aQ, K, L, bT, bU, bV, bW, aR, aS i
	var s, bX, aT, aU, y, bY, aV, aW, aX, aY i
	var bZ, b0, aZ, b1, b2, b3, b4, b5, b6, b7, b8, b9 j
	var a0, a1, ca, cb, a2, cc, cd, a3, ce, cf, a4, cg, ch, a5, a6, ci d
	var a7, a8, a9, ba, bb d
	_, _, _, _ = bJ, bK, bX, bY
	bc = m.G0
	e = bc - 32
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 3
	bZ = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	*J(p.Add(a, v(u(l2))+8)) = bZ
	b0 = *J(p.Add(a, base.MemoryEA(m, v(u(l3+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8))) = b0
	g = l2 + 64
	o = 0
k:
	if o == 8 {
		goto l
	}
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+o)), 0, 4)))
	switch bd + 1 {
	case 0:
		goto m
	default:
	case 2:
		goto n
	}
	if o != 0 {
		goto o
	}
	R = 56
p:
	z = l3 + R
	b7 = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = b7
	S = 16
	b8 = *J(p.Add(a, base.MemoryEA(m, v(u(z+S)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+S)), 0, 8))) = b8
	T = 8
	b9 = *J(p.Add(a, base.MemoryEA(m, v(u(z+T)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+T)), 0, 8))) = b9
c:
	g = g + 104
	o = o + 4
	goto k
q:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 12, 4)))
	bg = Fn31294(m, l5)
	a = m.M
	h = Fn29558(m, be, bf, bg)
	a = m.M
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 28, 4)))
	W = 0
	if V != 0 {
		k = V
		goto r
	}
	X = 1
	bh = Fn31170(m, l0, W)
	a = m.M
	bi = Fn31170(m, l0, X)
	a = m.M
	bj = Fn31170(m, l1, W)
	a = m.M
	a0 = Fn30739(m, bh, bi, bj, l6)
	a = m.M
	if base.F64_gt(a0, d(0)) != 0 {
		goto s
	}
	Y = -1
t:
	if base.F64_eq(a0, d(0)) != 0 {
		goto u
	}
	Z = Y
v:
	k = Z
r:
	aa = *I(p.Add(a, v(u(l5))+4))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 4)))
	bm = Fn31293(m, l5)
	a = m.M
	ab = Fn29558(m, bk, bl, bm)
	a = m.M
	if ab != 0 {
		c = ab
		goto w
	}
	ac = 1
	bn = Fn31170(m, l0, 0)
	a = m.M
	bo = Fn31170(m, l0, ac)
	a = m.M
	bp = Fn31170(m, l1, 2)
	a = m.M
	a1 = Fn30739(m, bn, bo, bp, l6)
	a = m.M
	if base.F64_gt(a1, d(0)) != 0 {
		goto x
	}
	ad = -1
y:
	if base.F64_eq(a1, d(0)) != 0 {
		goto z
	}
	ae = ad
A:
	c = ae
w:
	if k*c == -1 {
		goto B
	}
	bq = *I(p.Add(a, v(u(l5))+8))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 12, 4)))
	bs = Fn31293(m, l5)
	a = m.M
	bt = Fn31294(m, l5)
	a = m.M
	t = Fn29558(m, br, bs, bt)
	a = m.M
	af = *I(p.Add(a, v(u(l5))+4))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 8, 4)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 12, 4)))
	bw = Fn31294(m, l5)
	a = m.M
	A = Fn29558(m, bu, bv, bw)
	a = m.M
	ag = *I(p.Add(a, v(u(l5))+8))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 12, 4)))
	bz = Fn31293(m, l5)
	a = m.M
	f = Fn29558(m, bx, by, bz)
	a = m.M
	l = base.B2i32(c == 0) & base.B2i32(f*k != 1)
	if A == k {
		goto d
	}
	if A == c {
		goto d
	}
	if c|k != 0 {
		goto e
	}
	if A == -1 {
		goto e
	}
d:
	if c|h != 0 {
		goto C
	}
	C = 0
	bA = m.G0
	q = bA - 16
	m.G0 = q
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4))) = l6
	ah = 1
	switch t + ah {
	case 0:
		goto D
	default:
		w = C
	case 2:
		goto E
	}
b:
	m.G0 = q + 16
	if w != 0 {
		goto a
	}
C:
	if base.B2i32(t != 0)|l != 0 {
		goto F
	}
	n = 2
	al = Fn31170(m, l0, n)
	a = m.M
	ca = *D(p.Add(a, v(u(l2))+8))
	cb = *D(p.Add(a, base.MemoryEA(m, v(u(al)), 8, 8)))
	a2 = base.F64_sub(ca, cb)
	cc = *D(p.Add(a, v(u(l2))+16))
	cd = *D(p.Add(a, base.MemoryEA(m, v(u(al)), 16, 8)))
	a3 = base.F64_sub(cc, cd)
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 8))) = base.F64_add(base.F64_mul(a2, a2), base.F64_mul(a3, a3))
	am = Fn31170(m, l1, n)
	a = m.M
	ce = *D(p.Add(a, v(u(l2))+8))
	cf = *D(p.Add(a, base.MemoryEA(m, v(u(am)), 8, 8)))
	a4 = base.F64_sub(ce, cf)
	cg = *D(p.Add(a, v(u(l2))+16))
	ch = *D(p.Add(a, base.MemoryEA(m, v(u(am)), 16, 8)))
	a5 = base.F64_sub(cg, ch)
	a6 = base.F64_add(base.F64_mul(a4, a4), base.F64_mul(a5, a5))
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 192, 8))) = a6
	ci = *D(p.Add(a, v(u(l2))+88))
	if base.F64_lt(ci, a6) == 0 {
		goto G
	}
	an = 1
	bD = Fn31170(m, l1, an)
	a = m.M
	bE = Fn31170(m, l1, n)
	a = m.M
	bF = Fn31170(m, l0, n)
	a = m.M
	a7 = Fn30739(m, bD, bE, bF, l6)
	a = m.M
	a8 = d(0)
	ao = base.F64_gt(a7, a8)
	if ao|base.F64_lt(a7, a8) != an {
		goto f
	}
	E = ao
H:
	if E != 0 {
		goto I
	}
	as = 1
J:
	*I(p.Add(a, v(u(l2))+144)) = as
	if E != 0 {
		goto K
	}
	at = 2
L:
	*I(p.Add(a, v(u(l2))+40)) = at
M:
	return
l:
	m.G0 = e + 32
	goto q
m:
	P = 8
	aX = 16
	Q = e + aX
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = 0
	Fn29578(m, e+P)
	a = m.M
	b4 = *J(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+aX)), 0, 8))) = b4
	b5 = *J(p.Add(a, u(Q)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+P)), 0, 8))) = b5
	b6 = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = b6
	goto c
n:
	N = 8
	aY = 16
	O = e + aY
	aZ = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = aZ
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = aZ
	Fn29578(m, e+N)
	a = m.M
	b1 = *J(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+aY)), 0, 8))) = b1
	b2 = *J(p.Add(a, u(O)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+N)), 0, 8))) = b2
	b3 = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = b3
	goto c
o:
	R = 80
	goto p
a:
	return
B:
	aK = *I(p.Add(a, v(u(l5))+4))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 8, 4)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 4)))
	bP = Fn31294(m, l5)
	a = m.M
	aL = Fn29558(m, bN, bO, bP)
	a = m.M
	if aL != 0 {
		H = aL
		goto N
	}
	aM = 1
	bQ = Fn31170(m, l0, 0)
	a = m.M
	bR = Fn31170(m, l0, aM)
	a = m.M
	bS = Fn31170(m, l0, 2)
	a = m.M
	bb = Fn30739(m, bQ, bR, bS, l6)
	a = m.M
	if base.F64_gt(bb, d(0)) != 0 {
		goto O
	}
	aN = -1
P:
	if base.F64_eq(bb, d(0)) != 0 {
		goto Q
	}
	aO = aN
R:
	H = aO
N:
	if H != k {
		goto g
	}
	if h != 0 {
		goto S
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = 3
	aP = 1
	if c == aP {
		goto T
	}
	aQ = 2
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = aQ
	return
s:
	Y = X
	goto t
u:
	Z = 0
	goto v
x:
	ad = ac
	goto y
z:
	ae = 0
	goto A
e:
	aF = 1
	if f == aF {
		goto V
	}
	aG = aF
W:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = aG
	G = 1
	if c == G {
		goto X
	}
	aH = 2
Y:
	if k == 1 {
		goto Z
	}
	aI = aH
aa:
	if l != 0 {
		goto ab
	}
	aJ = aI
ac:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = aJ
	if l != 0 {
		goto a
	}
	bM = 1
	*B(p.Add(a, v(u(l2))+28)) = b(bM)
	return
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = ai
	*I(p.Add(a, v(u(l2))+40)) = aj
	ak = 1
	*B(p.Add(a, v(u(l2))+28)) = b(ak)
	w = ak
	goto b
E:
	bC = Fn31295(m, q+12, l1, l0)
	a = m.M
	if bC == 0 {
		w = C
		goto b
	}
	ai = 3
	aj = ah
	goto h
D:
	bB = Fn31295(m, q+12, l0, l1)
	a = m.M
	if bB == 0 {
		w = C
		goto b
	}
	ai = 1
	aj = 3
	goto h
F:
	if h != 0 {
		goto ad
	}
	au = 3
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = au
	av = 1
	if f == av {
		goto ae
	}
	aw = av
af:
	if l != 0 {
		goto ag
	}
	ax = aw
ah:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = ax
	return
f:
	ar = 4
	*I(p.Add(a, v(u(l2))+144)) = ar
	*I(p.Add(a, v(u(l2))+40)) = ar
	goto M
G:
	ap = 1
	bG = Fn31170(m, l0, ap)
	a = m.M
	bH = Fn31170(m, l0, n)
	a = m.M
	bI = Fn31170(m, l1, n)
	a = m.M
	a9 = Fn30739(m, bG, bH, bI, l6)
	a = m.M
	ba = d(0)
	aq = base.F64_lt(a9, ba)
	if base.F64_gt(a9, ba)|aq == ap {
		E = aq
		goto H
	}
	goto f
I:
	as = 2
	goto J
K:
	at = 1
	goto L
ad:
	if h != t {
		goto i
	}
	if f*h == -1 {
		goto i
	}
	x = 1
	bJ = base.B2i32(f == x)
	if f == x {
		goto ai
	}
	ay = 2
aj:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = ay
	if f == x {
		goto ak
	}
	az = 1
al:
	if l != 0 {
		goto am
	}
	aA = az
an:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = aA
	return
ae:
	aw = 2
	goto af
ag:
	ax = au
	goto ah
i:
	aB = 0 - f
	if t != aB {
		goto ao
	}
	r = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))) = b(r)
	bK = base.B2i32(f == r)
	if f == r {
		goto ap
	}
	aC = 2
aq:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = aC
	if f == r {
		goto ar
	}
	aD = 1
as:
	*I(p.Add(a, v(u(l2))+40)) = aD
	return
ai:
	ay = x
	goto aj
ak:
	az = 2
	goto al
am:
	aA = 3
	goto an
ao:
	if h != aB {
		goto a
	}
	aE = 1
	if f == aE {
		goto at
	}
	F = aE
au:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = F
	*I(p.Add(a, v(u(l2))+40)) = F
	if l == 0 {
		goto av
	}
	*I(p.Add(a, v(u(l2))+144)) = 3
	return
ap:
	aC = r
	goto aq
ar:
	aD = 2
	goto as
at:
	F = 2
	goto au
av:
	bL = 1
	*B(p.Add(a, v(u(l2))+28)) = b(bL)
	return
V:
	aG = 2
	goto W
X:
	aH = G
	goto Y
Z:
	aI = G
	goto aa
ab:
	aJ = 3
	goto ac
g:
	if H != c {
		goto j
	}
	bT = *I(p.Add(a, v(u(l5))+8))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 12, 4)))
	bV = Fn31293(m, l5)
	a = m.M
	bW = Fn31294(m, l5)
	a = m.M
	aR = Fn29558(m, bU, bV, bW)
	a = m.M
	if aR != 0 {
		goto aw
	}
	aS = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = aS
	*I(p.Add(a, v(u(l2))+40)) = aS
	return
O:
	aN = aM
	goto P
Q:
	aO = 0
	goto R
S:
	if h != c {
		goto g
	}
	K = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))) = b(K)
	if c == K {
		goto ax
	}
	L = 2
ay:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = L
	*I(p.Add(a, v(u(l2))+40)) = L
	return
T:
	aQ = aP
	goto U
ax:
	L = K
	goto ay
j:
	y = 1
	bY = base.B2i32(c == y)
	if c == y {
		goto az
	}
	aV = 2
aA:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = aV
	if c == y {
		goto aB
	}
	aW = 1
aC:
	*I(p.Add(a, v(u(l2))+40)) = aW
	goto a
aw:
	if aR != c {
		goto j
	}
	s = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))) = b(s)
	bX = base.B2i32(c == s)
	if c == s {
		goto aD
	}
	aT = s
aE:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = aT
	if c == s {
		goto aF
	}
	aU = 2
aG:
	*I(p.Add(a, v(u(l2))+40)) = aU
	return
aD:
	aT = 2
	goto aE
aF:
	aU = 1
	goto aG
az:
	aV = y
	goto aA
aB:
	aW = 2
	goto aC
}
func Fn31532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var al, b, am, g, an, ao, n, ap, aq, o, ar, as, F, at, au, G i
	var av, aw, ax, ay, az, aA, aB, aC, B, aD, aE, H, aF, c, K, L i
	var q, N, O, aG, h, aH, aI, r, aJ, aK, s, aL, aM, P, aN, aO i
	var Q, aP, aQ, aR, aS, aT, aU, aV, aW, C, aX, aY, R, aZ, d, S i
	var T, U, t, V, a0, k, a1, a2, w, a3, a4, x, a5, a6, W, a7 i
	var a8, X, a9, ba, bb, bc, bd, be, bf, bg, D, bh, bi, Y, bj, e i
	var Z, aa, ab, y, ac, bk, l, bl, bm, z, bn, bo, A, bp, bq, ad i
	var br, bs, ae, bt, bu, bv, bw, bx, by, bz, bA, E, bB, bC, af, bD i
	var f, ag, ah, ai, aj, ak i
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT j
	var bU, bV, bW, bX, bY, bZ, b0, b1 j
	al = m.G0
	b = al - 80
	m.G0 = b
	Fn31531(m, l0, l1, l2, l3, l5)
	a = m.M
	am = m.G0
	g = am - 16
	m.G0 = g
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	n = Fn29558(m, an, ao, l4)
	a = m.M
	ap = *I(p.Add(a, u(l5)))
	aq = *I(p.Add(a, v(u(l5))+4))
	o = Fn29558(m, ap, aq, l3)
	a = m.M
	if n|o != 0 {
		goto j
	}
	ar = *I(p.Add(a, u(l5)))
	as = *I(p.Add(a, v(u(l5))+4))
	F = Fn29555(m, ar, as, l4)
	a = m.M
	at = *I(p.Add(a, u(l5)))
	au = *I(p.Add(a, v(u(l5))+4))
	G = Fn29555(m, at, au, l3)
	a = m.M
	if F == G {
		goto k
	}
	c = base.B2i32(F < G)
a:
	m.G0 = g + 16
	if c == 0 {
		goto e
	}
	K = b + 72
	L = l3 + 16
	bE = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = bE
	bF = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = bF
	q = l3 + 24
	base.MemoryCopy(m, b+8, q, i(52))
	N = l4 + 16
	bG = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
	*J(p.Add(a, u(L))) = bG
	bH = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 8)))
	*J(p.Add(a, v(u(l3))+8)) = bH
	O = l4 + 24
	base.MemoryCopy(m, q, O, i(52))
	bI = *J(p.Add(a, u(K)))
	*J(p.Add(a, u(N))) = bI
	bJ = *J(p.Add(a, v(u(b))+64))
	*J(p.Add(a, v(u(l4))+8)) = bJ
	base.MemoryCopy(m, O, b+8, i(52))
	aG = m.G0
	h = aG - 16
	m.G0 = h
	aH = *I(p.Add(a, u(l5)))
	aI = *I(p.Add(a, v(u(l5))+4))
	r = Fn29558(m, aH, aI, l3)
	a = m.M
	aJ = *I(p.Add(a, u(l5)))
	aK = *I(p.Add(a, v(u(l5))+4))
	s = Fn29558(m, aJ, aK, l2)
	a = m.M
	if r|s != 0 {
		goto l
	}
	aL = *I(p.Add(a, u(l5)))
	aM = *I(p.Add(a, v(u(l5))+4))
	P = Fn29555(m, aL, aM, l3)
	a = m.M
	aN = *I(p.Add(a, u(l5)))
	aO = *I(p.Add(a, v(u(l5))+4))
	Q = Fn29555(m, aN, aO, l2)
	a = m.M
	if P == Q {
		goto m
	}
	d = base.B2i32(P < Q)
b:
	m.G0 = h + 16
	if d == 0 {
		goto e
	}
	S = l3 + 8
	T = b + 72
	U = l2 + 16
	bK = *J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8))) = bK
	bL = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, v(u(b))+64)) = bL
	t = l2 + 24
	base.MemoryCopy(m, b+8, t, i(52))
	V = l3 + 16
	bM = *J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8)))
	*J(p.Add(a, u(U))) = bM
	bN = *J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8)))
	*J(p.Add(a, v(u(l2))+8)) = bN
	base.MemoryCopy(m, t, q, i(52))
	bO = *J(p.Add(a, u(T)))
	*J(p.Add(a, u(V))) = bO
	bP = *J(p.Add(a, v(u(b))+64))
	*J(p.Add(a, u(S))) = bP
	base.MemoryCopy(m, q, b+8, i(52))
	a0 = m.G0
	k = a0 - 16
	m.G0 = k
	a1 = *I(p.Add(a, u(l5)))
	a2 = *I(p.Add(a, v(u(l5))+4))
	w = Fn29558(m, a1, a2, l2)
	a = m.M
	a3 = *I(p.Add(a, u(l5)))
	a4 = *I(p.Add(a, v(u(l5))+4))
	x = Fn29558(m, a3, a4, l1)
	a = m.M
	if w|x != 0 {
		goto n
	}
	a5 = *I(p.Add(a, u(l5)))
	a6 = *I(p.Add(a, v(u(l5))+4))
	W = Fn29555(m, a5, a6, l2)
	a = m.M
	a7 = *I(p.Add(a, u(l5)))
	a8 = *I(p.Add(a, v(u(l5))+4))
	X = Fn29555(m, a7, a8, l1)
	a = m.M
	if W == X {
		goto o
	}
	e = base.B2i32(W < X)
c:
	m.G0 = k + 16
	if e == 0 {
		goto e
	}
	Z = l2 + 8
	aa = b + 72
	ab = l1 + 16
	bQ = *J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8))) = bQ
	bR = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, v(u(b))+64)) = bR
	y = l1 + 24
	base.MemoryCopy(m, b+8, y, i(52))
	ac = l2 + 16
	bS = *J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8)))
	*J(p.Add(a, u(ab))) = bS
	bT = *J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8)))
	*J(p.Add(a, v(u(l1))+8)) = bT
	base.MemoryCopy(m, y, t, i(52))
	bU = *J(p.Add(a, u(aa)))
	*J(p.Add(a, u(ac))) = bU
	bV = *J(p.Add(a, v(u(b))+64))
	*J(p.Add(a, u(Z))) = bV
	base.MemoryCopy(m, t, b+8, i(52))
	bk = m.G0
	l = bk - 16
	m.G0 = l
	bl = *I(p.Add(a, u(l5)))
	bm = *I(p.Add(a, v(u(l5))+4))
	z = Fn29558(m, bl, bm, l1)
	a = m.M
	bn = *I(p.Add(a, u(l5)))
	bo = *I(p.Add(a, v(u(l5))+4))
	A = Fn29558(m, bn, bo, l0)
	a = m.M
	if z|A != 0 {
		goto p
	}
	bp = *I(p.Add(a, u(l5)))
	bq = *I(p.Add(a, v(u(l5))+4))
	ad = Fn29555(m, bp, bq, l1)
	a = m.M
	br = *I(p.Add(a, u(l5)))
	bs = *I(p.Add(a, v(u(l5))+4))
	ae = Fn29555(m, br, bs, l0)
	a = m.M
	if ad == ae {
		goto q
	}
	f = base.B2i32(ad < ae)
d:
	m.G0 = l + 16
	if f == 0 {
		goto e
	}
	ag = l1 + 8
	ah = b + 72
	ai = l0 + 16
	bW = *J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8))) = bW
	bX = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(b))+64)) = bX
	aj = l0 + 24
	base.MemoryCopy(m, b+8, aj, i(52))
	ak = l1 + 16
	bY = *J(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8)))
	*J(p.Add(a, u(ai))) = bY
	bZ = *J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8)))
	*J(p.Add(a, v(u(l0))+8)) = bZ
	base.MemoryCopy(m, aj, y, i(52))
	b0 = *J(p.Add(a, u(ah)))
	*J(p.Add(a, u(ak))) = b0
	b1 = *J(p.Add(a, v(u(b))+64))
	*J(p.Add(a, u(ag))) = b1
	base.MemoryCopy(m, y, b+8, i(52))
e:
	m.G0 = b + 80
	return
j:
	if n != 0 {
		goto f
	}
	aw = *I(p.Add(a, u(l5)))
	ax = *I(p.Add(a, v(u(l5))+4))
	ay = Fn29555(m, aw, ax, l4)
	a = m.M
	if ay != -1 {
		goto f
	}
	c = 1
	goto a
k:
	av = Fn31539(m, g+15, l4, l3)
	a = m.M
	c = av
	goto a
f:
	if o != 0 {
		goto r
	}
	az = *I(p.Add(a, u(l5)))
	aA = *I(p.Add(a, v(u(l5))+4))
	aB = Fn29555(m, az, aA, l3)
	a = m.M
	if aB == -1 {
		c = 0
		goto a
	}
r:
	if n != o {
		c = base.B2i32(n < o)
		goto a
	}
	aC = *I(p.Add(a, v(u(l5))+4))
	B = Fn29558(m, aC, l4, l3)
	a = m.M
	if B == 0 {
		aD = Fn31539(m, g+15, l4, l3)
		a = m.M
		c = aD
		goto a
	}
	aE = *I(p.Add(a, v(u(l5))+4))
	H = Fn29558(m, aE, l3, l4)
	a = m.M
	if B != 0-H {
		aF = Fn31539(m, g+15, l4, l3)
		a = m.M
		c = aF
		goto a
	}
	c = base.B2i32(H < B)
	goto a
l:
	if r != 0 {
		goto g
	}
	aQ = *I(p.Add(a, u(l5)))
	aR = *I(p.Add(a, v(u(l5))+4))
	aS = Fn29555(m, aQ, aR, l3)
	a = m.M
	if aS != -1 {
		goto g
	}
	d = 1
	goto b
m:
	aP = Fn31539(m, h+15, l3, l2)
	a = m.M
	d = aP
	goto b
g:
	if s != 0 {
		goto s
	}
	aT = *I(p.Add(a, u(l5)))
	aU = *I(p.Add(a, v(u(l5))+4))
	aV = Fn29555(m, aT, aU, l2)
	a = m.M
	if aV == -1 {
		d = 0
		goto b
	}
s:
	if r != s {
		d = base.B2i32(r < s)
		goto b
	}
	aW = *I(p.Add(a, v(u(l5))+4))
	C = Fn29558(m, aW, l3, l2)
	a = m.M
	if C == 0 {
		aX = Fn31539(m, h+15, l3, l2)
		a = m.M
		d = aX
		goto b
	}
	aY = *I(p.Add(a, v(u(l5))+4))
	R = Fn29558(m, aY, l2, l3)
	a = m.M
	if C != 0-R {
		aZ = Fn31539(m, h+15, l3, l2)
		a = m.M
		d = aZ
		goto b
	}
	d = base.B2i32(R < C)
	goto b
n:
	if w != 0 {
		goto h
	}
	ba = *I(p.Add(a, u(l5)))
	bb = *I(p.Add(a, v(u(l5))+4))
	bc = Fn29555(m, ba, bb, l2)
	a = m.M
	if bc != -1 {
		goto h
	}
	e = 1
	goto c
o:
	a9 = Fn31539(m, k+15, l2, l1)
	a = m.M
	e = a9
	goto c
h:
	if x != 0 {
		goto t
	}
	bd = *I(p.Add(a, u(l5)))
	be = *I(p.Add(a, v(u(l5))+4))
	bf = Fn29555(m, bd, be, l1)
	a = m.M
	if bf == -1 {
		e = 0
		goto c
	}
t:
	if w != x {
		e = base.B2i32(w < x)
		goto c
	}
	bg = *I(p.Add(a, v(u(l5))+4))
	D = Fn29558(m, bg, l2, l1)
	a = m.M
	if D == 0 {
		bh = Fn31539(m, k+15, l2, l1)
		a = m.M
		e = bh
		goto c
	}
	bi = *I(p.Add(a, v(u(l5))+4))
	Y = Fn29558(m, bi, l1, l2)
	a = m.M
	if D != 0-Y {
		bj = Fn31539(m, k+15, l2, l1)
		a = m.M
		e = bj
		goto c
	}
	e = base.B2i32(Y < D)
	goto c
p:
	if z != 0 {
		goto i
	}
	bu = *I(p.Add(a, u(l5)))
	bv = *I(p.Add(a, v(u(l5))+4))
	bw = Fn29555(m, bu, bv, l1)
	a = m.M
	if bw != -1 {
		goto i
	}
	f = 1
	goto d
q:
	bt = Fn31539(m, l+15, l1, l0)
	a = m.M
	f = bt
	goto d
i:
	if A != 0 {
		goto u
	}
	bx = *I(p.Add(a, u(l5)))
	by = *I(p.Add(a, v(u(l5))+4))
	bz = Fn29555(m, bx, by, l0)
	a = m.M
	if bz == -1 {
		f = 0
		goto d
	}
u:
	if z != A {
		f = base.B2i32(z < A)
		goto d
	}
	bA = *I(p.Add(a, v(u(l5))+4))
	E = Fn29558(m, bA, l1, l0)
	a = m.M
	if E == 0 {
		bB = Fn31539(m, l+15, l1, l0)
		a = m.M
		f = bB
		goto d
	}
	bC = *I(p.Add(a, v(u(l5))+4))
	af = Fn29558(m, bC, l0, l1)
	a = m.M
	if E != 0-af {
		bD = Fn31539(m, l+15, l1, l0)
		a = m.M
		f = bD
		goto d
	}
	f = base.B2i32(af < E)
	goto d
}
func Fn32432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var bc, e, g, o, bd, N, O, P, Q, R, z, S, T, U, be, bf i
	var bg, h, V, W, X, bh, bi, bj, Y, Z, k, aa, bk, bl, bm, ab i
	var ac, bn, bo, bp, ad, ae, c, bq, br, bs, bt, t, af, bu, bv, bw i
	var A, ag, bx, by, bz, f, l, C, bA, q, ah, bB, bC, ai, aj, ak i
	var w, n, al, am, an, bD, bE, bF, ao, ap, bG, bH, bI, aq, ar, E i
	var as, at, au, av, aw, ax, x, bJ, ay, az, aA, aB, r, bK, aC, aD i
	var aE, F, bL, aF, aG, G, aH, aI, aJ, bM, aK, bN, bO, bP, aL, aM i
	var bQ, bR, bS, aN, aO, H, aP, aQ, K, L, bT, bU, bV, bW, aR, aS i
	var s, bX, aT, aU, y, bY, aV, aW, aX, aY i
	var bZ, b0, aZ, b1, b2, b3, b4, b5, b6, b7, b8, b9 j
	var a0, a1, ca, cb, a2, cc, cd, a3, ce, cf, a4, cg, ch, a5, a6, ci d
	var a7, a8, a9, ba, bb d
	_, _, _, _ = bJ, bK, bX, bY
	bc = m.G0
	e = bc - 32
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 3
	bZ = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	*J(p.Add(a, v(u(l2))+8)) = bZ
	b0 = *J(p.Add(a, base.MemoryEA(m, v(u(l3+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8))) = b0
	g = l2 + 64
	o = 0
k:
	if o == 8 {
		goto l
	}
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+o)), 0, 4)))
	switch bd + 1 {
	case 0:
		goto m
	default:
	case 2:
		goto n
	}
	if o != 0 {
		goto o
	}
	R = 56
p:
	z = l3 + R
	b7 = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = b7
	S = 16
	b8 = *J(p.Add(a, base.MemoryEA(m, v(u(z+S)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+S)), 0, 8))) = b8
	T = 8
	b9 = *J(p.Add(a, base.MemoryEA(m, v(u(z+T)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+T)), 0, 8))) = b9
c:
	g = g + 104
	o = o + 4
	goto k
q:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 12, 4)))
	bg = Fn31192(m, l5)
	a = m.M
	h = Fn29558(m, be, bf, bg)
	a = m.M
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 28, 4)))
	W = 0
	if V != 0 {
		k = V
		goto r
	}
	X = 1
	bh = Fn31170(m, l0, W)
	a = m.M
	bi = Fn31170(m, l0, X)
	a = m.M
	bj = Fn30929(m, l1, W)
	a = m.M
	a0 = Fn30739(m, bh, bi, bj, l6)
	a = m.M
	if base.F64_gt(a0, d(0)) != 0 {
		goto s
	}
	Y = -1
t:
	if base.F64_eq(a0, d(0)) != 0 {
		goto u
	}
	Z = Y
v:
	k = Z
r:
	aa = *I(p.Add(a, v(u(l5))+4))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 4)))
	bm = Fn31191(m, l5)
	a = m.M
	ab = Fn29558(m, bk, bl, bm)
	a = m.M
	if ab != 0 {
		c = ab
		goto w
	}
	ac = 1
	bn = Fn31170(m, l0, 0)
	a = m.M
	bo = Fn31170(m, l0, ac)
	a = m.M
	bp = Fn30929(m, l1, 2)
	a = m.M
	a1 = Fn30739(m, bn, bo, bp, l6)
	a = m.M
	if base.F64_gt(a1, d(0)) != 0 {
		goto x
	}
	ad = -1
y:
	if base.F64_eq(a1, d(0)) != 0 {
		goto z
	}
	ae = ad
A:
	c = ae
w:
	if k*c == -1 {
		goto B
	}
	bq = *I(p.Add(a, v(u(l5))+8))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 12, 4)))
	bs = Fn31191(m, l5)
	a = m.M
	bt = Fn31192(m, l5)
	a = m.M
	t = Fn29558(m, br, bs, bt)
	a = m.M
	af = *I(p.Add(a, v(u(l5))+4))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 8, 4)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 12, 4)))
	bw = Fn31192(m, l5)
	a = m.M
	A = Fn29558(m, bu, bv, bw)
	a = m.M
	ag = *I(p.Add(a, v(u(l5))+8))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 12, 4)))
	bz = Fn31191(m, l5)
	a = m.M
	f = Fn29558(m, bx, by, bz)
	a = m.M
	l = base.B2i32(c == 0) & base.B2i32(f*k != 1)
	if A == k {
		goto d
	}
	if A == c {
		goto d
	}
	if c|k != 0 {
		goto e
	}
	if A == -1 {
		goto e
	}
d:
	if c|h != 0 {
		goto C
	}
	C = 0
	bA = m.G0
	q = bA - 16
	m.G0 = q
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4))) = l6
	ah = 1
	switch t + ah {
	case 0:
		goto D
	default:
		w = C
	case 2:
		goto E
	}
b:
	m.G0 = q + 16
	if w != 0 {
		goto a
	}
C:
	if base.B2i32(t != 0)|l != 0 {
		goto F
	}
	n = 2
	al = Fn31170(m, l0, n)
	a = m.M
	ca = *D(p.Add(a, v(u(l2))+8))
	cb = *D(p.Add(a, base.MemoryEA(m, v(u(al)), 8, 8)))
	a2 = base.F64_sub(ca, cb)
	cc = *D(p.Add(a, v(u(l2))+16))
	cd = *D(p.Add(a, base.MemoryEA(m, v(u(al)), 16, 8)))
	a3 = base.F64_sub(cc, cd)
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 8))) = base.F64_add(base.F64_mul(a2, a2), base.F64_mul(a3, a3))
	am = Fn30929(m, l1, n)
	a = m.M
	ce = *D(p.Add(a, v(u(l2))+8))
	cf = *D(p.Add(a, base.MemoryEA(m, v(u(am)), 8, 8)))
	a4 = base.F64_sub(ce, cf)
	cg = *D(p.Add(a, v(u(l2))+16))
	ch = *D(p.Add(a, base.MemoryEA(m, v(u(am)), 16, 8)))
	a5 = base.F64_sub(cg, ch)
	a6 = base.F64_add(base.F64_mul(a4, a4), base.F64_mul(a5, a5))
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 192, 8))) = a6
	ci = *D(p.Add(a, v(u(l2))+88))
	if base.F64_lt(ci, a6) == 0 {
		goto G
	}
	an = 1
	bD = Fn30929(m, l1, an)
	a = m.M
	bE = Fn30929(m, l1, n)
	a = m.M
	bF = Fn31170(m, l0, n)
	a = m.M
	a7 = Fn30739(m, bD, bE, bF, l6)
	a = m.M
	a8 = d(0)
	ao = base.F64_gt(a7, a8)
	if ao|base.F64_lt(a7, a8) != an {
		goto f
	}
	E = ao
H:
	if E != 0 {
		goto I
	}
	as = 1
J:
	*I(p.Add(a, v(u(l2))+144)) = as
	if E != 0 {
		goto K
	}
	at = 2
L:
	*I(p.Add(a, v(u(l2))+40)) = at
M:
	return
l:
	m.G0 = e + 32
	goto q
m:
	P = 8
	aX = 16
	Q = e + aX
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = 0
	Fn29578(m, e+P)
	a = m.M
	b4 = *J(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+aX)), 0, 8))) = b4
	b5 = *J(p.Add(a, u(Q)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+P)), 0, 8))) = b5
	b6 = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = b6
	goto c
n:
	N = 8
	aY = 16
	O = e + aY
	aZ = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = aZ
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = aZ
	Fn29578(m, e+N)
	a = m.M
	b1 = *J(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+aY)), 0, 8))) = b1
	b2 = *J(p.Add(a, u(O)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+N)), 0, 8))) = b2
	b3 = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = b3
	goto c
o:
	R = 80
	goto p
a:
	return
B:
	aK = *I(p.Add(a, v(u(l5))+4))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 8, 4)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 4)))
	bP = Fn31192(m, l5)
	a = m.M
	aL = Fn29558(m, bN, bO, bP)
	a = m.M
	if aL != 0 {
		H = aL
		goto N
	}
	aM = 1
	bQ = Fn31170(m, l0, 0)
	a = m.M
	bR = Fn31170(m, l0, aM)
	a = m.M
	bS = Fn31170(m, l0, 2)
	a = m.M
	bb = Fn30739(m, bQ, bR, bS, l6)
	a = m.M
	if base.F64_gt(bb, d(0)) != 0 {
		goto O
	}
	aN = -1
P:
	if base.F64_eq(bb, d(0)) != 0 {
		goto Q
	}
	aO = aN
R:
	H = aO
N:
	if H != k {
		goto g
	}
	if h != 0 {
		goto S
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = 3
	aP = 1
	if c == aP {
		goto T
	}
	aQ = 2
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = aQ
	return
s:
	Y = X
	goto t
u:
	Z = 0
	goto v
x:
	ad = ac
	goto y
z:
	ae = 0
	goto A
e:
	aF = 1
	if f == aF {
		goto V
	}
	aG = aF
W:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = aG
	G = 1
	if c == G {
		goto X
	}
	aH = 2
Y:
	if k == 1 {
		goto Z
	}
	aI = aH
aa:
	if l != 0 {
		goto ab
	}
	aJ = aI
ac:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = aJ
	if l != 0 {
		goto a
	}
	bM = 1
	*B(p.Add(a, v(u(l2))+28)) = b(bM)
	return
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = ai
	*I(p.Add(a, v(u(l2))+40)) = aj
	ak = 1
	*B(p.Add(a, v(u(l2))+28)) = b(ak)
	w = ak
	goto b
E:
	bC = Fn32451(m, q+12, l1, l0)
	a = m.M
	if bC == 0 {
		w = C
		goto b
	}
	ai = 3
	aj = ah
	goto h
D:
	bB = Fn32450(m, q+12, l0, l1)
	a = m.M
	if bB == 0 {
		w = C
		goto b
	}
	ai = 1
	aj = 3
	goto h
F:
	if h != 0 {
		goto ad
	}
	au = 3
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = au
	av = 1
	if f == av {
		goto ae
	}
	aw = av
af:
	if l != 0 {
		goto ag
	}
	ax = aw
ah:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = ax
	return
f:
	ar = 4
	*I(p.Add(a, v(u(l2))+144)) = ar
	*I(p.Add(a, v(u(l2))+40)) = ar
	goto M
G:
	ap = 1
	bG = Fn31170(m, l0, ap)
	a = m.M
	bH = Fn31170(m, l0, n)
	a = m.M
	bI = Fn30929(m, l1, n)
	a = m.M
	a9 = Fn30739(m, bG, bH, bI, l6)
	a = m.M
	ba = d(0)
	aq = base.F64_lt(a9, ba)
	if base.F64_gt(a9, ba)|aq == ap {
		E = aq
		goto H
	}
	goto f
I:
	as = 2
	goto J
K:
	at = 1
	goto L
ad:
	if h != t {
		goto i
	}
	if f*h == -1 {
		goto i
	}
	x = 1
	bJ = base.B2i32(f == x)
	if f == x {
		goto ai
	}
	ay = 2
aj:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = ay
	if f == x {
		goto ak
	}
	az = 1
al:
	if l != 0 {
		goto am
	}
	aA = az
an:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = aA
	return
ae:
	aw = 2
	goto af
ag:
	ax = au
	goto ah
i:
	aB = 0 - f
	if t != aB {
		goto ao
	}
	r = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))) = b(r)
	bK = base.B2i32(f == r)
	if f == r {
		goto ap
	}
	aC = 2
aq:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = aC
	if f == r {
		goto ar
	}
	aD = 1
as:
	*I(p.Add(a, v(u(l2))+40)) = aD
	return
ai:
	ay = x
	goto aj
ak:
	az = 2
	goto al
am:
	aA = 3
	goto an
ao:
	if h != aB {
		goto a
	}
	aE = 1
	if f == aE {
		goto at
	}
	F = aE
au:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = F
	*I(p.Add(a, v(u(l2))+40)) = F
	if l == 0 {
		goto av
	}
	*I(p.Add(a, v(u(l2))+144)) = 3
	return
ap:
	aC = r
	goto aq
ar:
	aD = 2
	goto as
at:
	F = 2
	goto au
av:
	bL = 1
	*B(p.Add(a, v(u(l2))+28)) = b(bL)
	return
V:
	aG = 2
	goto W
X:
	aH = G
	goto Y
Z:
	aI = G
	goto aa
ab:
	aJ = 3
	goto ac
g:
	if H != c {
		goto j
	}
	bT = *I(p.Add(a, v(u(l5))+8))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 12, 4)))
	bV = Fn31191(m, l5)
	a = m.M
	bW = Fn31192(m, l5)
	a = m.M
	aR = Fn29558(m, bU, bV, bW)
	a = m.M
	if aR != 0 {
		goto aw
	}
	aS = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = aS
	*I(p.Add(a, v(u(l2))+40)) = aS
	return
O:
	aN = aM
	goto P
Q:
	aO = 0
	goto R
S:
	if h != c {
		goto g
	}
	K = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))) = b(K)
	if c == K {
		goto ax
	}
	L = 2
ay:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = L
	*I(p.Add(a, v(u(l2))+40)) = L
	return
T:
	aQ = aP
	goto U
ax:
	L = K
	goto ay
j:
	y = 1
	bY = base.B2i32(c == y)
	if c == y {
		goto az
	}
	aV = 2
aA:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = aV
	if c == y {
		goto aB
	}
	aW = 1
aC:
	*I(p.Add(a, v(u(l2))+40)) = aW
	goto a
aw:
	if aR != c {
		goto j
	}
	s = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))) = b(s)
	bX = base.B2i32(c == s)
	if c == s {
		goto aD
	}
	aT = s
aE:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = aT
	if c == s {
		goto aF
	}
	aU = 2
aG:
	*I(p.Add(a, v(u(l2))+40)) = aU
	return
aD:
	aT = 2
	goto aE
aF:
	aU = 1
	goto aG
az:
	aV = y
	goto aA
aB:
	aW = 2
	goto aC
}
func Fn33164(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aF, e, g, o, aG, G, H, K, L, N, x, O, P, Q, aH, aI i
	var aJ, h, k, R, aK, aL, aM, S, aN, aO, aP, c, aQ, aR, aS, aT i
	var aU, aV, aW, s, T, aX, aY, aZ, y, U, a0, a1, a2, f, l, a3 i
	var a4, n, V, W, a5, a6, a7, a8, a9, ba, X, Y, Z, aa, ab, t i
	var bb, ac, ad, ae, af, q, bc, ag, ah, ai, z, bd, aj, ak, A, al i
	var am, an, be, ao, bf, bg, bh, C, bi, bj, bk, ap, aq, E, F, bl i
	var bm, bn, bo, ar, as, r, bp, at, au, w, bq, av, aw, ax, ay i
	var br, bs, az, bt, bu, bv, bw, bx, by, bz, bA, bB j
	var bC, bD, aA, bE, bF, aB, bG, bH, aC, bI, bJ, aD, aE, bK d
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aK, aL, aM, aQ, aR, aS, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc
	_, _, _, _, _ = bi, bj, bk, bp, bq
	aF = m.G0
	e = aF - 32
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 3
	br = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	*J(p.Add(a, v(u(l2))+8)) = br
	bs = *J(p.Add(a, base.MemoryEA(m, v(u(l3+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8))) = bs
	g = l2 + 64
	o = 0
i:
	if o == 8 {
		goto j
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+o)), 0, 4)))
	switch aG + 1 {
	case 0:
		goto k
	default:
	case 2:
		goto l
	}
	if o != 0 {
		goto m
	}
	N = 56
n:
	x = l3 + N
	bz = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = bz
	O = 16
	bA = *J(p.Add(a, base.MemoryEA(m, v(u(x+O)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+O)), 0, 8))) = bA
	P = 8
	bB = *J(p.Add(a, base.MemoryEA(m, v(u(x+P)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+P)), 0, 8))) = bB
c:
	g = g + 104
	o = o + 4
	goto i
o:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4)))
	aJ = Fn33219(m, l5)
	a = m.M
	h = Fn30039(m, l5, aH, aI, aJ)
	a = m.M
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 28, 4)))
	R = 0
	if k != 0 {
		goto p
	}
	aK = Fn32978(m, l0, R)
	a = m.M
	aL = Fn32978(m, l0, 1)
	a = m.M
	aM = Fn33199(m, l1, R)
	a = m.M
p:
	S = *I(p.Add(a, v(u(l5))+16))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4)))
	aP = Fn33218(m, l5)
	a = m.M
	c = Fn30039(m, l5, aN, aO, aP)
	a = m.M
	if c != 0 {
		goto q
	}
	aQ = Fn32978(m, l0, 0)
	a = m.M
	aR = Fn32978(m, l0, 1)
	a = m.M
	aS = Fn33199(m, l1, 2)
	a = m.M
q:
	if k*c == -1 {
		goto r
	}
	aT = *I(p.Add(a, v(u(l5))+20))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 12, 4)))
	aV = Fn33218(m, l5)
	a = m.M
	aW = Fn33219(m, l5)
	a = m.M
	s = Fn30039(m, l5, aU, aV, aW)
	a = m.M
	T = *I(p.Add(a, v(u(l5))+16))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	aZ = Fn33219(m, l5)
	a = m.M
	y = Fn30039(m, l5, aX, aY, aZ)
	a = m.M
	U = *I(p.Add(a, v(u(l5))+20))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 12, 4)))
	a2 = Fn33218(m, l5)
	a = m.M
	f = Fn30039(m, l5, a0, a1, a2)
	a = m.M
	l = base.B2i32(c == 0) & base.B2i32(f*k != 1)
	if y == k {
		goto d
	}
	if y == c {
		goto d
	}
	if c|k != 0 {
		goto e
	}
	if y == -1 {
		goto e
	}
d:
	if c|h != 0 {
		goto a
	}
	switch s + 1 {
	case 0:
		goto s
	default:
	case 2:
		goto t
	}
a:
	if base.B2i32(s != 0)|l != 0 {
		goto u
	}
	n = 2
	V = Fn32978(m, l0, n)
	a = m.M
	bC = *D(p.Add(a, v(u(l2))+8))
	bD = *D(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 8)))
	aA = base.F64_sub(bC, bD)
	bE = *D(p.Add(a, v(u(l2))+16))
	bF = *D(p.Add(a, base.MemoryEA(m, v(u(V)), 16, 8)))
	aB = base.F64_sub(bE, bF)
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 8))) = base.F64_add(base.F64_mul(aA, aA), base.F64_mul(aB, aB))
	W = Fn33199(m, l1, n)
	a = m.M
	bG = *D(p.Add(a, v(u(l2))+8))
	bH = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 8)))
	aC = base.F64_sub(bG, bH)
	bI = *D(p.Add(a, v(u(l2))+16))
	bJ = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 8)))
	aD = base.F64_sub(bI, bJ)
	aE = base.F64_add(base.F64_mul(aC, aC), base.F64_mul(aD, aD))
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 192, 8))) = aE
	bK = *D(p.Add(a, v(u(l2))+88))
	if base.F64_lt(bK, aE) == 0 {
		goto v
	}
	a5 = Fn33199(m, l1, 1)
	a = m.M
	a6 = Fn33199(m, l1, n)
	a = m.M
	a7 = Fn32978(m, l0, n)
	a = m.M
w:
	X = 4
	*I(p.Add(a, v(u(l2))+144)) = X
	*I(p.Add(a, v(u(l2))+40)) = X
	return
j:
	m.G0 = e + 32
	goto o
k:
	K = 8
	ax = 16
	L = e + ax
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = 0
	Fn29578(m, e+K)
	a = m.M
	bw = *J(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+ax)), 0, 8))) = bw
	bx = *J(p.Add(a, u(L)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+K)), 0, 8))) = bx
	by = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = by
	goto c
l:
	G = 8
	ay = 16
	H = e + ay
	az = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = az
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = az
	Fn29578(m, e+G)
	a = m.M
	bt = *J(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+ay)), 0, 8))) = bt
	bu = *J(p.Add(a, u(H)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+G)), 0, 8))) = bu
	bv = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = bv
	goto c
m:
	N = 80
	goto n
b:
	return
r:
	ao = *I(p.Add(a, v(u(l5))+16))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 8, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 12, 4)))
	bh = Fn33219(m, l5)
	a = m.M
	C = Fn30039(m, l5, bf, bg, bh)
	a = m.M
	if C != 0 {
		goto x
	}
	bi = Fn32978(m, l0, 0)
	a = m.M
	bj = Fn32978(m, l0, 1)
	a = m.M
	bk = Fn32978(m, l0, 2)
	a = m.M
x:
	if C != k {
		goto f
	}
	if h != 0 {
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = 3
	ap = 1
	if c == ap {
		goto z
	}
	aq = 2
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = aq
	return
e:
	aj = 1
	if f == aj {
		goto B
	}
	ak = aj
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = ak
	A = 1
	if c == A {
		goto D
	}
	al = 2
E:
	if k == 1 {
		goto F
	}
	am = al
G:
	if l != 0 {
		goto H
	}
	an = am
I:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = an
	if l != 0 {
		goto b
	}
	be = 1
	*B(p.Add(a, v(u(l2))+28)) = b(be)
	return
t:
	a4 = Fn32953(m, l0)
	a = m.M
	goto a
s:
	a3 = Fn33194(m, l1)
	a = m.M
	goto a
u:
	if h != 0 {
		goto J
	}
	Y = 3
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = Y
	Z = 1
	if f == Z {
		goto K
	}
	aa = Z
L:
	if l != 0 {
		goto M
	}
	ab = aa
N:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = ab
	return
v:
	a8 = Fn32978(m, l0, 1)
	a = m.M
	a9 = Fn32978(m, l0, n)
	a = m.M
	ba = Fn33199(m, l1, n)
	a = m.M
	goto w
J:
	if h != s {
		goto g
	}
	if f*h == -1 {
		goto g
	}
	t = 1
	bb = base.B2i32(f == t)
	if f == t {
		goto O
	}
	ac = 2
P:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = ac
	if f == t {
		goto Q
	}
	ad = 1
R:
	if l != 0 {
		goto S
	}
	ae = ad
T:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = ae
	return
K:
	aa = 2
	goto L
M:
	ab = Y
	goto N
g:
	af = 0 - f
	if s != af {
		goto U
	}
	q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))) = b(q)
	bc = base.B2i32(f == q)
	if f == q {
		goto V
	}
	ag = 2
W:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = ag
	if f == q {
		goto X
	}
	ah = 1
Y:
	*I(p.Add(a, v(u(l2))+40)) = ah
	return
O:
	ac = t
	goto P
Q:
	ad = 2
	goto R
S:
	ae = 3
	goto T
U:
	if h != af {
		goto b
	}
	ai = 1
	if f == ai {
		goto Z
	}
	z = ai
aa:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = z
	*I(p.Add(a, v(u(l2))+40)) = z
	if l == 0 {
		goto ab
	}
	*I(p.Add(a, v(u(l2))+144)) = 3
	return
V:
	ag = q
	goto W
X:
	ah = 2
	goto Y
Z:
	z = 2
	goto aa
ab:
	bd = 1
	*B(p.Add(a, v(u(l2))+28)) = b(bd)
	return
B:
	ak = 2
	goto C
D:
	al = A
	goto E
F:
	am = A
	goto G
H:
	an = 3
	goto I
f:
	if C != c {
		goto h
	}
	bl = *I(p.Add(a, v(u(l5))+20))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 12, 4)))
	bn = Fn33218(m, l5)
	a = m.M
	bo = Fn33219(m, l5)
	a = m.M
	ar = Fn30039(m, l5, bm, bn, bo)
	a = m.M
	if ar != 0 {
		goto ac
	}
	as = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = as
	*I(p.Add(a, v(u(l2))+40)) = as
	return
y:
	if h != c {
		goto f
	}
	E = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))) = b(E)
	if c == E {
		goto ad
	}
	F = 2
ae:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = F
	*I(p.Add(a, v(u(l2))+40)) = F
	return
z:
	aq = ap
	goto A
ad:
	F = E
	goto ae
h:
	w = 1
	bq = base.B2i32(c == w)
	if c == w {
		goto af
	}
	av = 2
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = av
	if c == w {
		goto ah
	}
	aw = 1
ai:
	*I(p.Add(a, v(u(l2))+40)) = aw
	goto b
ac:
	if ar != c {
		goto h
	}
	r = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))) = b(r)
	bp = base.B2i32(c == r)
	if c == r {
		goto aj
	}
	at = r
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = at
	if c == r {
		goto al
	}
	au = 2
am:
	*I(p.Add(a, v(u(l2))+40)) = au
	return
aj:
	at = 2
	goto ak
al:
	au = 1
	goto am
af:
	av = w
	goto ag
ah:
	aw = 2
	goto ai
}
func Fn33248(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aG, e, g, o, aH, G, H, K, L, N, x, O, P, Q, aI, aJ i
	var aK, h, k, R, aL, aM, aN, S, aO, aP, aQ, c, aR, aS, aT, aU i
	var aV, aW, aX, s, T, aY, aZ, a0, y, U, a1, a2, a3, f, l, V i
	var a4, n, W, X, a5, a6, a7, a8, a9, ba, Y, Z, aa, ab, ac, t i
	var bb, ad, ae, af, ag, q, bc, ah, ai, aj, z, bd, ak, al, A, am i
	var an, ao, be, ap, bf, bg, bh, C, bi, bj, bk, aq, ar, E, F, bl i
	var bm, bn, bo, as, at, r, bp, au, av, w, bq, aw, ax, ay, az i
	var br, bs, aA, bt, bu, bv, bw, bx, by, bz, bA, bB j
	var bC, bD, aB, bE, bF, aC, bG, bH, aD, bI, bJ, aE, aF, bK d
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aL, aM, aN, aR, aS, aT, a4, a5, a6, a7, a8, a9, ba, bb, bc, bi
	_, _, _, _ = bj, bk, bp, bq
	aG = m.G0
	e = aG - 32
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 3
	br = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	*J(p.Add(a, v(u(l2))+8)) = br
	bs = *J(p.Add(a, base.MemoryEA(m, v(u(l3+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8))) = bs
	g = l2 + 64
	o = 0
j:
	if o == 8 {
		goto k
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+o)), 0, 4)))
	switch aH + 1 {
	case 0:
		goto l
	default:
	case 2:
		goto m
	}
	if o != 0 {
		goto n
	}
	N = 56
o:
	x = l3 + N
	bz = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = bz
	O = 16
	bA = *J(p.Add(a, base.MemoryEA(m, v(u(x+O)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+O)), 0, 8))) = bA
	P = 8
	bB = *J(p.Add(a, base.MemoryEA(m, v(u(x+P)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+P)), 0, 8))) = bB
b:
	g = g + 104
	o = o + 4
	goto j
p:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4)))
	aK = Fn33270(m, l5)
	a = m.M
	h = Fn30039(m, l5, aI, aJ, aK)
	a = m.M
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 28, 4)))
	R = 0
	if k != 0 {
		goto q
	}
	aL = Fn32978(m, l0, R)
	a = m.M
	aM = Fn32978(m, l0, 1)
	a = m.M
	aN = Fn32978(m, l1, R)
	a = m.M
q:
	S = *I(p.Add(a, v(u(l5))+16))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4)))
	aQ = Fn33269(m, l5)
	a = m.M
	c = Fn30039(m, l5, aO, aP, aQ)
	a = m.M
	if c != 0 {
		goto r
	}
	aR = Fn32978(m, l0, 0)
	a = m.M
	aS = Fn32978(m, l0, 1)
	a = m.M
	aT = Fn32978(m, l1, 2)
	a = m.M
r:
	if k*c == -1 {
		goto s
	}
	aU = *I(p.Add(a, v(u(l5))+20))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 12, 4)))
	aW = Fn33269(m, l5)
	a = m.M
	aX = Fn33270(m, l5)
	a = m.M
	s = Fn30039(m, l5, aV, aW, aX)
	a = m.M
	T = *I(p.Add(a, v(u(l5))+16))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	a0 = Fn33270(m, l5)
	a = m.M
	y = Fn30039(m, l5, aY, aZ, a0)
	a = m.M
	U = *I(p.Add(a, v(u(l5))+20))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 12, 4)))
	a3 = Fn33269(m, l5)
	a = m.M
	f = Fn30039(m, l5, a1, a2, a3)
	a = m.M
	l = base.B2i32(c == 0) & base.B2i32(f*k != 1)
	if y == k {
		goto c
	}
	if y == c {
		goto c
	}
	if c|k != 0 {
		goto d
	}
	if y == -1 {
		goto d
	}
c:
	if c|h != 0 {
		goto e
	}
	switch s + 1 {
	case 0:
		V = l1
		goto f
	default:
	case 2:
		goto t
	}
e:
	if base.B2i32(s != 0)|l != 0 {
		goto u
	}
	n = 2
	W = Fn32978(m, l0, n)
	a = m.M
	bC = *D(p.Add(a, v(u(l2))+8))
	bD = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 8)))
	aB = base.F64_sub(bC, bD)
	bE = *D(p.Add(a, v(u(l2))+16))
	bF = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 8)))
	aC = base.F64_sub(bE, bF)
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 8))) = base.F64_add(base.F64_mul(aB, aB), base.F64_mul(aC, aC))
	X = Fn32978(m, l1, n)
	a = m.M
	bG = *D(p.Add(a, v(u(l2))+8))
	bH = *D(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 8)))
	aD = base.F64_sub(bG, bH)
	bI = *D(p.Add(a, v(u(l2))+16))
	bJ = *D(p.Add(a, base.MemoryEA(m, v(u(X)), 16, 8)))
	aE = base.F64_sub(bI, bJ)
	aF = base.F64_add(base.F64_mul(aD, aD), base.F64_mul(aE, aE))
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 192, 8))) = aF
	bK = *D(p.Add(a, v(u(l2))+88))
	if base.F64_lt(bK, aF) == 0 {
		goto v
	}
	a5 = Fn32978(m, l1, 1)
	a = m.M
	a6 = Fn32978(m, l1, n)
	a = m.M
	a7 = Fn32978(m, l0, n)
	a = m.M
w:
	Y = 4
	*I(p.Add(a, v(u(l2))+144)) = Y
	*I(p.Add(a, v(u(l2))+40)) = Y
	return
k:
	m.G0 = e + 32
	goto p
l:
	K = 8
	ay = 16
	L = e + ay
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = 0
	Fn29578(m, e+K)
	a = m.M
	bw = *J(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+ay)), 0, 8))) = bw
	bx = *J(p.Add(a, u(L)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+K)), 0, 8))) = bx
	by = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = by
	goto b
m:
	G = 8
	az = 16
	H = e + az
	aA = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = aA
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = aA
	Fn29578(m, e+G)
	a = m.M
	bt = *J(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+az)), 0, 8))) = bt
	bu = *J(p.Add(a, u(H)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+G)), 0, 8))) = bu
	bv = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = bv
	goto b
n:
	N = 80
	goto o
a:
	return
s:
	ap = *I(p.Add(a, v(u(l5))+16))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 8, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 12, 4)))
	bh = Fn33270(m, l5)
	a = m.M
	C = Fn30039(m, l5, bf, bg, bh)
	a = m.M
	if C != 0 {
		goto x
	}
	bi = Fn32978(m, l0, 0)
	a = m.M
	bj = Fn32978(m, l0, 1)
	a = m.M
	bk = Fn32978(m, l0, 2)
	a = m.M
x:
	if C != k {
		goto g
	}
	if h != 0 {
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = 3
	aq = 1
	if c == aq {
		goto z
	}
	ar = 2
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = ar
	return
d:
	ak = 1
	if f == ak {
		goto B
	}
	al = ak
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = al
	A = 1
	if c == A {
		goto D
	}
	am = 2
E:
	if k == 1 {
		goto F
	}
	an = am
G:
	if l != 0 {
		goto H
	}
	ao = an
I:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = ao
	if l != 0 {
		goto a
	}
	be = 1
	*B(p.Add(a, v(u(l2))+28)) = b(be)
	return
f:
	a4 = Fn32953(m, V)
	a = m.M
	goto e
t:
	V = l0
	goto f
u:
	if h != 0 {
		goto J
	}
	Z = 3
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = Z
	aa = 1
	if f == aa {
		goto K
	}
	ab = aa
L:
	if l != 0 {
		goto M
	}
	ac = ab
N:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = ac
	return
v:
	a8 = Fn32978(m, l0, 1)
	a = m.M
	a9 = Fn32978(m, l0, n)
	a = m.M
	ba = Fn32978(m, l1, n)
	a = m.M
	goto w
J:
	if h != s {
		goto h
	}
	if f*h == -1 {
		goto h
	}
	t = 1
	bb = base.B2i32(f == t)
	if f == t {
		goto O
	}
	ad = 2
P:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = ad
	if f == t {
		goto Q
	}
	ae = 1
R:
	if l != 0 {
		goto S
	}
	af = ae
T:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = af
	return
K:
	ab = 2
	goto L
M:
	ac = Z
	goto N
h:
	ag = 0 - f
	if s != ag {
		goto U
	}
	q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))) = b(q)
	bc = base.B2i32(f == q)
	if f == q {
		goto V
	}
	ah = 2
W:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = ah
	if f == q {
		goto X
	}
	ai = 1
Y:
	*I(p.Add(a, v(u(l2))+40)) = ai
	return
O:
	ad = t
	goto P
Q:
	ae = 2
	goto R
S:
	af = 3
	goto T
U:
	if h != ag {
		goto a
	}
	aj = 1
	if f == aj {
		goto Z
	}
	z = aj
aa:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = z
	*I(p.Add(a, v(u(l2))+40)) = z
	if l == 0 {
		goto ab
	}
	*I(p.Add(a, v(u(l2))+144)) = 3
	return
V:
	ah = q
	goto W
X:
	ai = 2
	goto Y
Z:
	z = 2
	goto aa
ab:
	bd = 1
	*B(p.Add(a, v(u(l2))+28)) = b(bd)
	return
B:
	al = 2
	goto C
D:
	am = A
	goto E
F:
	an = A
	goto G
H:
	ao = 3
	goto I
g:
	if C != c {
		goto i
	}
	bl = *I(p.Add(a, v(u(l5))+20))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 12, 4)))
	bn = Fn33269(m, l5)
	a = m.M
	bo = Fn33270(m, l5)
	a = m.M
	as = Fn30039(m, l5, bm, bn, bo)
	a = m.M
	if as != 0 {
		goto ac
	}
	at = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = at
	*I(p.Add(a, v(u(l2))+40)) = at
	return
y:
	if h != c {
		goto g
	}
	E = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))) = b(E)
	if c == E {
		goto ad
	}
	F = 2
ae:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = F
	*I(p.Add(a, v(u(l2))+40)) = F
	return
z:
	ar = aq
	goto A
ad:
	F = E
	goto ae
i:
	w = 1
	bq = base.B2i32(c == w)
	if c == w {
		goto af
	}
	aw = 2
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = aw
	if c == w {
		goto ah
	}
	ax = 1
ai:
	*I(p.Add(a, v(u(l2))+40)) = ax
	goto a
ac:
	if as != c {
		goto i
	}
	r = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))) = b(r)
	bp = base.B2i32(c == r)
	if c == r {
		goto aj
	}
	au = r
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = au
	if c == r {
		goto al
	}
	av = 2
am:
	*I(p.Add(a, v(u(l2))+40)) = av
	return
aj:
	au = 2
	goto ak
al:
	av = 1
	goto am
af:
	aw = w
	goto ag
ah:
	ax = 2
	goto ai
}
func Fn33293(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aG, e, g, o, aH, G, H, K, L, N, x, O, P, Q, aI, aJ i
	var aK, h, k, R, aL, aM, aN, S, aO, aP, aQ, c, aR, aS, aT, aU i
	var aV, aW, aX, s, T, aY, aZ, a0, y, U, a1, a2, a3, f, l, V i
	var a4, n, W, X, a5, a6, a7, a8, a9, ba, Y, Z, aa, ab, ac, t i
	var bb, ad, ae, af, ag, q, bc, ah, ai, aj, z, bd, ak, al, A, am i
	var an, ao, be, ap, bf, bg, bh, C, bi, bj, bk, aq, ar, E, F, bl i
	var bm, bn, bo, as, at, r, bp, au, av, w, bq, aw, ax, ay, az i
	var br, bs, aA, bt, bu, bv, bw, bx, by, bz, bA, bB j
	var bC, bD, aB, bE, bF, aC, bG, bH, aD, bI, bJ, aE, aF, bK d
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aL, aM, aN, aR, aS, aT, a4, a5, a6, a7, a8, a9, ba, bb, bc, bi
	_, _, _, _ = bj, bk, bp, bq
	aG = m.G0
	e = aG - 32
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 3
	br = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	*J(p.Add(a, v(u(l2))+8)) = br
	bs = *J(p.Add(a, base.MemoryEA(m, v(u(l3+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8))) = bs
	g = l2 + 64
	o = 0
j:
	if o == 8 {
		goto k
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+o)), 0, 4)))
	switch aH + 1 {
	case 0:
		goto l
	default:
	case 2:
		goto m
	}
	if o != 0 {
		goto n
	}
	N = 56
o:
	x = l3 + N
	bz = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = bz
	O = 16
	bA = *J(p.Add(a, base.MemoryEA(m, v(u(x+O)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+O)), 0, 8))) = bA
	P = 8
	bB = *J(p.Add(a, base.MemoryEA(m, v(u(x+P)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+P)), 0, 8))) = bB
b:
	g = g + 104
	o = o + 4
	goto j
p:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4)))
	aK = Fn33316(m, l5)
	a = m.M
	h = Fn30039(m, l5, aI, aJ, aK)
	a = m.M
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 28, 4)))
	R = 0
	if k != 0 {
		goto q
	}
	aL = Fn33199(m, l0, R)
	a = m.M
	aM = Fn33199(m, l0, 1)
	a = m.M
	aN = Fn33199(m, l1, R)
	a = m.M
q:
	S = *I(p.Add(a, v(u(l5))+16))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4)))
	aQ = Fn33315(m, l5)
	a = m.M
	c = Fn30039(m, l5, aO, aP, aQ)
	a = m.M
	if c != 0 {
		goto r
	}
	aR = Fn33199(m, l0, 0)
	a = m.M
	aS = Fn33199(m, l0, 1)
	a = m.M
	aT = Fn33199(m, l1, 2)
	a = m.M
r:
	if k*c == -1 {
		goto s
	}
	aU = *I(p.Add(a, v(u(l5))+20))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 12, 4)))
	aW = Fn33315(m, l5)
	a = m.M
	aX = Fn33316(m, l5)
	a = m.M
	s = Fn30039(m, l5, aV, aW, aX)
	a = m.M
	T = *I(p.Add(a, v(u(l5))+16))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	a0 = Fn33316(m, l5)
	a = m.M
	y = Fn30039(m, l5, aY, aZ, a0)
	a = m.M
	U = *I(p.Add(a, v(u(l5))+20))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 12, 4)))
	a3 = Fn33315(m, l5)
	a = m.M
	f = Fn30039(m, l5, a1, a2, a3)
	a = m.M
	l = base.B2i32(c == 0) & base.B2i32(f*k != 1)
	if y == k {
		goto c
	}
	if y == c {
		goto c
	}
	if c|k != 0 {
		goto d
	}
	if y == -1 {
		goto d
	}
c:
	if c|h != 0 {
		goto e
	}
	switch s + 1 {
	case 0:
		V = l1
		goto f
	default:
	case 2:
		goto t
	}
e:
	if base.B2i32(s != 0)|l != 0 {
		goto u
	}
	n = 2
	W = Fn33199(m, l0, n)
	a = m.M
	bC = *D(p.Add(a, v(u(l2))+8))
	bD = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 8)))
	aB = base.F64_sub(bC, bD)
	bE = *D(p.Add(a, v(u(l2))+16))
	bF = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 8)))
	aC = base.F64_sub(bE, bF)
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 8))) = base.F64_add(base.F64_mul(aB, aB), base.F64_mul(aC, aC))
	X = Fn33199(m, l1, n)
	a = m.M
	bG = *D(p.Add(a, v(u(l2))+8))
	bH = *D(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 8)))
	aD = base.F64_sub(bG, bH)
	bI = *D(p.Add(a, v(u(l2))+16))
	bJ = *D(p.Add(a, base.MemoryEA(m, v(u(X)), 16, 8)))
	aE = base.F64_sub(bI, bJ)
	aF = base.F64_add(base.F64_mul(aD, aD), base.F64_mul(aE, aE))
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 192, 8))) = aF
	bK = *D(p.Add(a, v(u(l2))+88))
	if base.F64_lt(bK, aF) == 0 {
		goto v
	}
	a5 = Fn33199(m, l1, 1)
	a = m.M
	a6 = Fn33199(m, l1, n)
	a = m.M
	a7 = Fn33199(m, l0, n)
	a = m.M
w:
	Y = 4
	*I(p.Add(a, v(u(l2))+144)) = Y
	*I(p.Add(a, v(u(l2))+40)) = Y
	return
k:
	m.G0 = e + 32
	goto p
l:
	K = 8
	ay = 16
	L = e + ay
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = 0
	Fn29578(m, e+K)
	a = m.M
	bw = *J(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+ay)), 0, 8))) = bw
	bx = *J(p.Add(a, u(L)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+K)), 0, 8))) = bx
	by = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = by
	goto b
m:
	G = 8
	az = 16
	H = e + az
	aA = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = aA
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = aA
	Fn29578(m, e+G)
	a = m.M
	bt = *J(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+az)), 0, 8))) = bt
	bu = *J(p.Add(a, u(H)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+G)), 0, 8))) = bu
	bv = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = bv
	goto b
n:
	N = 80
	goto o
a:
	return
s:
	ap = *I(p.Add(a, v(u(l5))+16))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 8, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 12, 4)))
	bh = Fn33316(m, l5)
	a = m.M
	C = Fn30039(m, l5, bf, bg, bh)
	a = m.M
	if C != 0 {
		goto x
	}
	bi = Fn33199(m, l0, 0)
	a = m.M
	bj = Fn33199(m, l0, 1)
	a = m.M
	bk = Fn33199(m, l0, 2)
	a = m.M
x:
	if C != k {
		goto g
	}
	if h != 0 {
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = 3
	aq = 1
	if c == aq {
		goto z
	}
	ar = 2
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = ar
	return
d:
	ak = 1
	if f == ak {
		goto B
	}
	al = ak
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = al
	A = 1
	if c == A {
		goto D
	}
	am = 2
E:
	if k == 1 {
		goto F
	}
	an = am
G:
	if l != 0 {
		goto H
	}
	ao = an
I:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = ao
	if l != 0 {
		goto a
	}
	be = 1
	*B(p.Add(a, v(u(l2))+28)) = b(be)
	return
f:
	a4 = Fn33194(m, V)
	a = m.M
	goto e
t:
	V = l0
	goto f
u:
	if h != 0 {
		goto J
	}
	Z = 3
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = Z
	aa = 1
	if f == aa {
		goto K
	}
	ab = aa
L:
	if l != 0 {
		goto M
	}
	ac = ab
N:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = ac
	return
v:
	a8 = Fn33199(m, l0, 1)
	a = m.M
	a9 = Fn33199(m, l0, n)
	a = m.M
	ba = Fn33199(m, l1, n)
	a = m.M
	goto w
J:
	if h != s {
		goto h
	}
	if f*h == -1 {
		goto h
	}
	t = 1
	bb = base.B2i32(f == t)
	if f == t {
		goto O
	}
	ad = 2
P:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = ad
	if f == t {
		goto Q
	}
	ae = 1
R:
	if l != 0 {
		goto S
	}
	af = ae
T:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = af
	return
K:
	ab = 2
	goto L
M:
	ac = Z
	goto N
h:
	ag = 0 - f
	if s != ag {
		goto U
	}
	q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))) = b(q)
	bc = base.B2i32(f == q)
	if f == q {
		goto V
	}
	ah = 2
W:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = ah
	if f == q {
		goto X
	}
	ai = 1
Y:
	*I(p.Add(a, v(u(l2))+40)) = ai
	return
O:
	ad = t
	goto P
Q:
	ae = 2
	goto R
S:
	af = 3
	goto T
U:
	if h != ag {
		goto a
	}
	aj = 1
	if f == aj {
		goto Z
	}
	z = aj
aa:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = z
	*I(p.Add(a, v(u(l2))+40)) = z
	if l == 0 {
		goto ab
	}
	*I(p.Add(a, v(u(l2))+144)) = 3
	return
V:
	ah = q
	goto W
X:
	ai = 2
	goto Y
Z:
	z = 2
	goto aa
ab:
	bd = 1
	*B(p.Add(a, v(u(l2))+28)) = b(bd)
	return
B:
	al = 2
	goto C
D:
	am = A
	goto E
F:
	an = A
	goto G
H:
	ao = 3
	goto I
g:
	if C != c {
		goto i
	}
	bl = *I(p.Add(a, v(u(l5))+20))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 12, 4)))
	bn = Fn33315(m, l5)
	a = m.M
	bo = Fn33316(m, l5)
	a = m.M
	as = Fn30039(m, l5, bm, bn, bo)
	a = m.M
	if as != 0 {
		goto ac
	}
	at = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = at
	*I(p.Add(a, v(u(l2))+40)) = at
	return
y:
	if h != c {
		goto g
	}
	E = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))) = b(E)
	if c == E {
		goto ad
	}
	F = 2
ae:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = F
	*I(p.Add(a, v(u(l2))+40)) = F
	return
z:
	ar = aq
	goto A
ad:
	F = E
	goto ae
i:
	w = 1
	bq = base.B2i32(c == w)
	if c == w {
		goto af
	}
	aw = 2
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = aw
	if c == w {
		goto ah
	}
	ax = 1
ai:
	*I(p.Add(a, v(u(l2))+40)) = ax
	goto a
ac:
	if as != c {
		goto i
	}
	r = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))) = b(r)
	bp = base.B2i32(c == r)
	if c == r {
		goto aj
	}
	au = r
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = au
	if c == r {
		goto al
	}
	av = 2
am:
	*I(p.Add(a, v(u(l2))+40)) = av
	return
aj:
	au = 2
	goto ak
al:
	av = 1
	goto am
af:
	aw = w
	goto ag
ah:
	ax = 2
	goto ai
}
func Fn33472(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var C, b, D, E, F, f, g, c, h, k, G, H, l, n, o, d i
	var q, I, K, r, s, t, e, w, L, N, x, y, z, A, B i
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad j
	var ae, af, ag, ah, ai, aj, ak, al j
	C = m.G0
	b = C - 80
	m.G0 = b
	Fn33471(m, l0, l1, l2, l3, l5)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn33469(m, l5, l4, l3)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	f = b + 72
	g = l3 + 16
	O = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = O
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = P
	c = l3 + 24
	base.MemoryCopy(m, b+8, c, i(52))
	h = l4 + 16
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, u(g))) = Q
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 8)))
	*J(p.Add(a, v(u(l3))+8)) = R
	k = l4 + 24
	base.MemoryCopy(m, c, k, i(52))
	S = *J(p.Add(a, u(f)))
	*J(p.Add(a, u(h))) = S
	T = *J(p.Add(a, v(u(b))+64))
	*J(p.Add(a, v(u(l4))+8)) = T
	base.MemoryCopy(m, k, b+8, i(52))
	G = Fn33469(m, l5, l3, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto b
	}
	l = l3 + 8
	n = b + 72
	o = l2 + 16
	U = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = U
	V = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, v(u(b))+64)) = V
	d = l2 + 24
	base.MemoryCopy(m, b+8, d, i(52))
	q = l3 + 16
	W = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, u(o))) = W
	X = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, v(u(l2))+8)) = X
	base.MemoryCopy(m, d, c, i(52))
	Y = *J(p.Add(a, u(n)))
	*J(p.Add(a, u(q))) = Y
	Z = *J(p.Add(a, v(u(b))+64))
	*J(p.Add(a, u(l))) = Z
	base.MemoryCopy(m, c, b+8, i(52))
	I = Fn33469(m, l5, l2, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if I == 0 {
		goto b
	}
	r = l2 + 8
	s = b + 72
	t = l1 + 16
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = aa
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, v(u(b))+64)) = ab
	e = l1 + 24
	base.MemoryCopy(m, b+8, e, i(52))
	w = l2 + 16
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, u(t))) = ac
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, v(u(l1))+8)) = ad
	base.MemoryCopy(m, e, d, i(52))
	ae = *J(p.Add(a, u(s)))
	*J(p.Add(a, u(w))) = ae
	af = *J(p.Add(a, v(u(b))+64))
	*J(p.Add(a, u(r))) = af
	base.MemoryCopy(m, d, b+8, i(52))
	L = Fn33469(m, l5, l1, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto b
	}
	x = l1 + 8
	y = b + 72
	z = l0 + 16
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = ag
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(b))+64)) = ah
	A = l0 + 24
	base.MemoryCopy(m, b+8, A, i(52))
	B = l1 + 16
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8)))
	*J(p.Add(a, u(z))) = ai
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, v(u(l0))+8)) = aj
	base.MemoryCopy(m, A, e, i(52))
	ak = *J(p.Add(a, u(y)))
	*J(p.Add(a, u(B))) = ak
	al = *J(p.Add(a, v(u(b))+64))
	*J(p.Add(a, u(x))) = al
	base.MemoryCopy(m, e, b+8, i(52))
b:
	m.G0 = b + 80
	return
a:
	return
}
func Fn33726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var by, b, G, bz, o, bA, bB, bC, H, ak, bD, t, I, aU, bE, K i
	var al, bF, bG, L, am, bH, bI, N, an, bJ, w, O, aV, bK, P, ao i
	var bL, bM, Q, ap, bN, bO, R, aq, bP, bQ, bR, aW, aX, aY, ar, as i
	var S, aZ, a0, a1, a2, at, au, av, aw, a3, ax, a4, ay, az, aA, aB i
	var a5, aC i
	var bS, bT, bU, bV, bW, bX, C, E, F, c, bY, bZ, b0, a6, T, b1 d
	var b2, aD, aE, U, aF, aG, b3, a7, b4, aH, a8, a9, b5, ba, V, bb d
	var b6, b7, b8, b9, W, k, q, e, aI, f, bc, bd, ca, cb, be, bf d
	var aJ, x, cc, X, Y, cd, ce, cf, cg, l, ch, Z, aa, ci, cj, ck d
	var cl, y, cm, cn, co, cp, ab, n, r, g, aK, h, bg, bh, cq, cr d
	var bi, bj, aL, z, cs, ac, ad, ct, cu, cv, cw, s, cx, ae, af, cy d
	var cz, cA, cB, A, cC, ag, ah, cD, cE, cF, cG, B, aM, aN, bk, bl d
	var bm, cH, bn, cI, bo, aO, ai, aP, bp, aQ, cJ, bq, br, cK, bs, aR d
	var aj, aS, bt, aT, cL, bu, bv, cM d
	var bw, bx j
	by = m.G0
	b = by - 144
	m.G0 = b
	bS = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 8))) = bS
	bT = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, v(u(b))+128)) = bT
	bU = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, v(u(b))+120)) = bU
	bV = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*D(p.Add(a, v(u(b))+112)) = bV
	Fn33769(m, b+72, b+136, b+128, b+120, b+112, l3)
	a = m.M
	bW = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 56, 8)))
	bX = *D(p.Add(a, v(u(l3))+40))
	C = *D(p.Add(a, v(u(b))+112))
	E = *D(p.Add(a, v(u(b))+128))
	F = *D(p.Add(a, v(u(b))+88))
	c = *D(p.Add(a, v(u(b))+80))
	bY = *D(p.Add(a, v(u(b))+120))
	bZ = *D(p.Add(a, v(u(b))+136))
	*D(p.Add(a, v(u(b))+64)) = base.F64_sub(bY, bZ)
	G = b + 64
	bz = m.G0
	o = bz - 16
	m.G0 = o
	b0 = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = base.F64_abs(b0)
	*J(p.Add(a, u(o))) = 4614256656552045848
	bA = Fn29370(m, o+8, o)
	a = m.M
	if bA != 0 {
		aD = d(3.141592653589793)
		goto i
	}
	a6 = d(3.141592653589793)
	T = *D(p.Add(a, u(G)))
	if base.F64_gt(T, a6) == 0 {
		goto s
	}
	b1 = Fn11973(m, base.F64_add(T, d(3.141592653589793)), d(6.283185307179586))
	a = m.M
	*D(p.Add(a, u(G))) = base.F64_add(b1, d(-3.141592653589793))
	*J(p.Add(a, v(u(o))+8)) = -4609115380302729960
	bB = Fn29370(m, G, o+8)
	a = m.M
	if bB != 0 {
		aD = a6
		goto i
	}
o:
	m.G0 = o + 16
	aE = d(3.141592653589793)
	U = *D(p.Add(a, v(u(b))+64))
	if base.F64_eq(U, aE) != 0 {
		V = aE
		goto j
	}
	if base.F64_eq(U, d(-3.141592653589793)) != 0 {
		V = aE
		goto j
	}
	if base.F64_eq(U, d(0)) != 0 {
		goto a
	}
	aF = *D(p.Add(a, v(u(b))+128))
	if base.F64_eq(aF, d(1.5707963267948966)) != 0 {
		goto a
	}
	if base.F64_eq(aF, d(-1.5707963267948966)) != 0 {
		goto a
	}
	aG = *D(p.Add(a, v(u(b))+112))
	if base.F64_eq(aG, d(1.5707963267948966)) != 0 {
		goto a
	}
	if base.F64_eq(aG, d(-1.5707963267948966)) != 0 {
		goto a
	}
	b3 = *D(p.Add(a, v(u(b))+72))
	a7 = *D(p.Add(a, u(l3)))
	b4 = *D(p.Add(a, v(u(l3))+8))
	if base.F64_lt(b3, base.F64_div(base.F64_div(base.F64_add(base.F64_add(a7, a7), b4), d(3)), d(638))) == 0 {
		goto a
	}
	aH = d(0.5)
	a8 = Fn11989(m, base.F64_mul(aF, aH))
	a = m.M
	a9 = Fn11989(m, base.F64_mul(aG, aH))
	a = m.M
	b5 = Fn11989(m, base.F64_mul(U, aH))
	a = m.M
	ba = Fn11980(m, base.F64_mul(b5, base.F64_div(base.F64_add(a8, a9), base.F64_add(base.F64_mul(a8, a9), d(1)))))
	a = m.M
	V = base.F64_add(ba, ba)
j:
	bb = base.F64_sub(d(1), bW)
	bC = m.G0
	H = bC - 16
	m.G0 = H
	ak = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(E))>>32)) & 2147483647
	if 1072243195 < u(ak) {
		goto t
	}
	if u(ak) < 1044381696 {
		W = E
		goto k
	}
	b6 = Fn11988(m, E, d(0), 0)
	a = m.M
	W = b6
k:
	m.G0 = H + 16
	k = base.F64_mul(bb, W)
	bw = base.I64_reinterpret_f64(k)
	t = base.I32_wrap_i64(j(v(bw)>>32)) & 2147483647
	if u(t) < 1141899264 {
		goto u
	}
	if base.F64_ne(k, k) != 0 {
		aJ = k
		goto l
	}
	x = base.F64_copysign(d(1.5707963267948966), k)
p:
	bE = m.G0
	K = bE - 16
	m.G0 = K
	al = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(x))>>32)) & 2147483647
	if 1072243195 < u(al) {
		goto v
	}
	if u(al) < 1044816030 {
		l = d(1)
		goto b
	}
	cc = Fn11982(m, x, d(0))
	a = m.M
	l = cc
b:
	m.G0 = K + 16
	bG = m.G0
	L = bG - 16
	m.G0 = L
	am = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(am) {
		goto w
	}
	if u(am) < 1044816030 {
		y = d(1)
		goto c
	}
	ch = Fn11982(m, c, d(0))
	a = m.M
	y = ch
c:
	m.G0 = L + 16
	*D(p.Add(a, v(u(b))+56)) = base.F64_mul(l, y)
	bI = m.G0
	N = bI - 16
	m.G0 = N
	an = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(C))>>32)) & 2147483647
	if 1072243195 < u(an) {
		goto x
	}
	if u(an) < 1044381696 {
		ab = C
		goto m
	}
	cm = Fn11988(m, C, d(0), 0)
	a = m.M
	ab = cm
m:
	m.G0 = N + 16
	n = base.F64_mul(bb, ab)
	bx = base.I64_reinterpret_f64(n)
	w = base.I32_wrap_i64(j(v(bx)>>32)) & 2147483647
	if u(w) < 1141899264 {
		goto y
	}
	if base.F64_ne(n, n) != 0 {
		aL = n
		goto n
	}
	z = base.F64_copysign(d(1.5707963267948966), n)
q:
	bK = m.G0
	P = bK - 16
	m.G0 = P
	ao = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(z))>>32)) & 2147483647
	if 1072243195 < u(ao) {
		goto z
	}
	if u(ao) < 1044816030 {
		s = d(1)
		goto d
	}
	cs = Fn11982(m, z, d(0))
	a = m.M
	s = cs
d:
	m.G0 = P + 16
	bM = m.G0
	Q = bM - 16
	m.G0 = Q
	ap = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(F))>>32)) & 2147483647
	if 1072243195 < u(ap) {
		goto A
	}
	if u(ap) < 1044816030 {
		A = d(1)
		goto e
	}
	cx = Fn11982(m, F, d(0))
	a = m.M
	A = cx
e:
	m.G0 = Q + 16
	*D(p.Add(a, v(u(b))+48)) = base.F64_mul(s, A)
	*D(p.Add(a, v(u(b))+40)) = base.F64_mul(k, l)
	*D(p.Add(a, v(u(b))+32)) = base.F64_mul(n, s)
	bO = m.G0
	R = bO - 16
	m.G0 = R
	aq = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(aq) {
		goto B
	}
	if u(aq) < 1045430272 {
		B = c
		goto f
	}
	cC = Fn11985(m, c, d(0), 0)
	a = m.M
	B = cC
f:
	m.G0 = R + 16
	Fn33771(m, b+40, b+56)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto r
	}
	Fn33771(m, b+32, b+48)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto r
	}
	aM = d(1)
	aN = base.F64_mul(B, l)
	bk = base.F64_sqrt(base.F64_sub(aM, base.F64_mul(aN, aN)))
	bl = base.F64_mul(bX, bk)
	bm = base.F64_sqrt(base.F64_add(base.F64_mul(bl, bl), aM))
	*D(p.Add(a, v(u(b))+8)) = base.F64_div(base.F64_add(bm, d(-1)), base.F64_add(bm, aM))
	aW = b + 8
	aX = l3 + 64
	aY = 0
	ar = b + 16
	as = aY
	S = aY
C:
	if S != 2 {
		goto D
	}
	a1 = b + 16
	a2 = b + 32
	bo = d(0)
	aO = *D(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8)))
	au = 1
	aw = a2
	aP = bo
	aQ = bo
	at = au
	av = aw
	ai = aP
	bp = aQ
E:
	if at&1 != 0 {
		goto F
	}
	ax = av
	bq = d(0)
G:
	br = base.F64_sub(base.F64_add(base.F64_mul(base.F64_add(aO, aO), ai), bq), bp)
	if ax != a1 {
		au = at ^ 1
		aw = ax
		aP = br
		aQ = ai
		at = au
		av = aw
		ai = aP
		bp = aQ
		goto E
	}
	cK = *D(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 8)))
	a4 = b + 16
	bs = d(0)
	aR = *D(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8)))
	az = 1
	aB = a2
	aS = bs
	aT = bs
	ay = az
	aA = aB
	aj = aS
	bt = aT
H:
	if ay&1 != 0 {
		goto I
	}
	aC = aA
	bu = d(0)
J:
	bv = base.F64_sub(base.F64_add(base.F64_mul(base.F64_add(aR, aR), aj), bu), bt)
	if aC != a4 {
		az = ay ^ 1
		aB = aC
		aS = bv
		aT = aj
		ay = az
		aA = aB
		aj = aS
		bt = aT
		goto H
	}
	cM = *D(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = V
	*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = base.F64_mul(base.F64_mul(aN, bk), base.F64_sub(base.F64_sub(base.F64_add(base.F64_mul(br, aO), cK), ai), base.F64_sub(base.F64_add(base.F64_mul(bv, aR), cM), aj)))
	m.G0 = b + 144
	return
i:
	*D(p.Add(a, u(G))) = aD
	goto o
s:
	if base.F64_lt(T, d(-3.141592653589793)) == 0 {
		goto o
	}
	b2 = Fn11973(m, base.F64_add(T, d(-3.141592653589793)), d(6.283185307179586))
	a = m.M
	aD = base.F64_add(b2, d(3.141592653589793))
	goto i
a:
	V = base.F64_sub(F, c)
	goto j
t:
	if !(u(ak) < 2146435072) {
		W = base.F64_sub(E, E)
		goto k
	}
	bD = Fn11984(m, E, H)
	a = m.M
	b7 = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	b8 = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 8)))
	b9 = Fn11988(m, b7, b8, bD&1)
	a = m.M
	W = b9
	goto k
l:
	x = aJ
	goto p
u:
	if 1071382527 < u(t) {
		goto K
	}
	if 1044381696 <= u(t) {
		e = k
		I = -1
		goto g
	}
	aJ = k
	goto l
g:
	aI = base.F64_mul(e, e)
	f = base.F64_mul(aI, aI)
	bc = base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	bd = base.F64_mul(aI, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(t) {
		goto L
	}
	x = base.F64_sub(e, base.F64_mul(e, base.F64_add(bc, bd)))
	goto p
K:
	q = base.F64_abs(k)
	if 1072889855 < u(t) {
		goto M
	}
	if 1072037887 < u(t) {
		goto N
	}
	e = base.F64_div(base.F64_add(base.F64_add(q, q), d(-1)), base.F64_add(q, d(2)))
	I = 0
	goto g
M:
	if 1073971199 < u(t) {
		goto O
	}
	e = base.F64_div(base.F64_add(q, d(-1.5)), base.F64_add(base.F64_mul(q, d(1.5)), d(1)))
	I = 2
	goto g
N:
	e = base.F64_div(base.F64_add(q, d(-1)), base.F64_add(q, d(1)))
	I = 1
	goto g
O:
	e = base.F64_div(d(-1), q)
	I = 3
	goto g
L:
	aU = I << 3
	ca = *D(p.Add(a, base.MemoryEA(m, v(u(aU)), 9826080, 8)))
	cb = *D(p.Add(a, base.MemoryEA(m, v(u(aU)), 9826112, 8)))
	be = base.F64_sub(ca, base.F64_sub(base.F64_sub(base.F64_mul(e, base.F64_add(bc, bd)), cb), e))
	if bw < 0 {
		goto P
	}
	bf = be
Q:
	aJ = bf
	goto l
P:
	bf = base.F64_neg(be)
	goto Q
v:
	if !(u(al) < 2146435072) {
		l = base.F64_sub(x, x)
		goto b
	}
	bF = Fn11984(m, x, K)
	a = m.M
	X = *D(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 8)))
	Y = *D(p.Add(a, u(K)))
	switch bF & 3 {
	default:
	case 1:
		goto R
	case 2:
		goto S
	case 3:
		goto T
	}
	cd = Fn11982(m, Y, X)
	a = m.M
	l = cd
	goto b
T:
	cg = Fn11985(m, Y, X, 1)
	a = m.M
	l = cg
	goto b
S:
	cf = Fn11982(m, Y, X)
	a = m.M
	l = base.F64_neg(cf)
	goto b
R:
	ce = Fn11985(m, Y, X, 1)
	a = m.M
	l = base.F64_neg(ce)
	goto b
w:
	if !(u(am) < 2146435072) {
		y = base.F64_sub(c, c)
		goto c
	}
	bH = Fn11984(m, c, L)
	a = m.M
	Z = *D(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 8)))
	aa = *D(p.Add(a, u(L)))
	switch bH & 3 {
	default:
	case 1:
		goto U
	case 2:
		goto V
	case 3:
		goto W
	}
	ci = Fn11982(m, aa, Z)
	a = m.M
	y = ci
	goto c
W:
	cl = Fn11985(m, aa, Z, 1)
	a = m.M
	y = cl
	goto c
V:
	ck = Fn11982(m, aa, Z)
	a = m.M
	y = base.F64_neg(ck)
	goto c
U:
	cj = Fn11985(m, aa, Z, 1)
	a = m.M
	y = base.F64_neg(cj)
	goto c
x:
	if !(u(an) < 2146435072) {
		ab = base.F64_sub(C, C)
		goto m
	}
	bJ = Fn11984(m, C, N)
	a = m.M
	cn = *D(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
	co = *D(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 8)))
	cp = Fn11988(m, cn, co, bJ&1)
	a = m.M
	ab = cp
	goto m
n:
	z = aL
	goto q
y:
	if 1071382527 < u(w) {
		goto X
	}
	if 1044381696 <= u(w) {
		g = n
		O = -1
		goto h
	}
	aL = n
	goto n
h:
	aK = base.F64_mul(g, g)
	h = base.F64_mul(aK, aK)
	bg = base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	bh = base.F64_mul(aK, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(w) {
		goto Y
	}
	z = base.F64_sub(g, base.F64_mul(g, base.F64_add(bg, bh)))
	goto q
X:
	r = base.F64_abs(n)
	if 1072889855 < u(w) {
		goto Z
	}
	if 1072037887 < u(w) {
		goto aa
	}
	g = base.F64_div(base.F64_add(base.F64_add(r, r), d(-1)), base.F64_add(r, d(2)))
	O = 0
	goto h
Z:
	if 1073971199 < u(w) {
		goto ab
	}
	g = base.F64_div(base.F64_add(r, d(-1.5)), base.F64_add(base.F64_mul(r, d(1.5)), d(1)))
	O = 2
	goto h
aa:
	g = base.F64_div(base.F64_add(r, d(-1)), base.F64_add(r, d(1)))
	O = 1
	goto h
ab:
	g = base.F64_div(d(-1), r)
	O = 3
	goto h
Y:
	aV = O << 3
	cq = *D(p.Add(a, base.MemoryEA(m, v(u(aV)), 9826080, 8)))
	cr = *D(p.Add(a, base.MemoryEA(m, v(u(aV)), 9826112, 8)))
	bi = base.F64_sub(cq, base.F64_sub(base.F64_sub(base.F64_mul(g, base.F64_add(bg, bh)), cr), g))
	if bx < 0 {
		goto ac
	}
	bj = bi
ad:
	aL = bj
	goto n
ac:
	bj = base.F64_neg(bi)
	goto ad
z:
	if !(u(ao) < 2146435072) {
		s = base.F64_sub(z, z)
		goto d
	}
	bL = Fn11984(m, z, P)
	a = m.M
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 8)))
	ad = *D(p.Add(a, u(P)))
	switch bL & 3 {
	default:
	case 1:
		goto ae
	case 2:
		goto af
	case 3:
		goto ag
	}
	ct = Fn11982(m, ad, ac)
	a = m.M
	s = ct
	goto d
ag:
	cw = Fn11985(m, ad, ac, 1)
	a = m.M
	s = cw
	goto d
af:
	cv = Fn11982(m, ad, ac)
	a = m.M
	s = base.F64_neg(cv)
	goto d
ae:
	cu = Fn11985(m, ad, ac, 1)
	a = m.M
	s = base.F64_neg(cu)
	goto d
A:
	if !(u(ap) < 2146435072) {
		A = base.F64_sub(F, F)
		goto e
	}
	bN = Fn11984(m, F, Q)
	a = m.M
	ae = *D(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 8)))
	af = *D(p.Add(a, u(Q)))
	switch bN & 3 {
	default:
	case 1:
		goto ah
	case 2:
		goto ai
	case 3:
		goto aj
	}
	cy = Fn11982(m, af, ae)
	a = m.M
	A = cy
	goto e
aj:
	cB = Fn11985(m, af, ae, 1)
	a = m.M
	A = cB
	goto e
ai:
	cA = Fn11982(m, af, ae)
	a = m.M
	A = base.F64_neg(cA)
	goto e
ah:
	cz = Fn11985(m, af, ae, 1)
	a = m.M
	A = base.F64_neg(cz)
	goto e
B:
	if !(u(aq) < 2146435072) {
		B = base.F64_sub(c, c)
		goto f
	}
	bP = Fn11984(m, c, R)
	a = m.M
	ag = *D(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 8)))
	ah = *D(p.Add(a, u(R)))
	switch bP & 3 {
	default:
	case 1:
		goto ak
	case 2:
		goto al
	case 3:
		goto am
	}
	cD = Fn11985(m, ah, ag, 1)
	a = m.M
	B = cD
	goto f
am:
	cG = Fn11982(m, ah, ag)
	a = m.M
	B = base.F64_neg(cG)
	goto f
al:
	cF = Fn11985(m, ah, ag, 1)
	a = m.M
	B = base.F64_neg(cF)
	goto f
ak:
	cE = Fn11982(m, ah, ag)
	a = m.M
	B = cE
	goto f
r:
	return
D:
	cH = *D(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 8)))
	if S != 0 {
		goto an
	}
	bn = d(1)
ao:
	aZ = 3
	a0 = as - S + 2
	cI = Fn33776(m, aW, aX+as<<(uint(aZ)%32), aX+a0<<(uint(aZ)%32))
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8))) = base.F64_mul(bn, cI)
	ar = ar + 8
	as = a0
	S = S + 1
	goto C
an:
	bn = cH
	goto ao
F:
	a3 = av + -8
	cJ = *D(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 8)))
	ax = a3
	bq = cJ
	goto G
I:
	a5 = aA + -8
	cL = *D(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 8)))
	aC = a5
	bu = cL
	goto J
}
func Fn34420(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aF, e, g, o, aG, G, H, K, L, N, x, O, P, Q, aH, aI i
	var aJ, h, k, R, aK, aL, aM, S, aN, aO, aP, c, aQ, aR, aS, aT i
	var aU, aV, aW, s, T, aX, aY, aZ, y, U, a0, a1, a2, f, l, a3 i
	var a4, n, V, W, a5, a6, a7, a8, a9, ba, X, Y, Z, aa, ab, t i
	var bb, ac, ad, ae, af, q, bc, ag, ah, ai, z, bd, aj, ak, A, al i
	var am, an, be, ao, bf, bg, bh, C, bi, bj, bk, ap, aq, E, F, bl i
	var bm, bn, bo, ar, as, r, bp, at, au, w, bq, av, aw, ax, ay i
	var br, bs, az, bt, bu, bv, bw, bx, by, bz, bA, bB j
	var bC, bD, aA, bE, bF, aB, bG, bH, aC, bI, bJ, aD, aE, bK d
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aK, aL, aM, aQ, aR, aS, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc
	_, _, _, _, _ = bi, bj, bk, bp, bq
	aF = m.G0
	e = aF - 32
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 3
	br = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	*J(p.Add(a, v(u(l2))+8)) = br
	bs = *J(p.Add(a, base.MemoryEA(m, v(u(l3+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8))) = bs
	g = l2 + 64
	o = 0
i:
	if o == 8 {
		goto j
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+o)), 0, 4)))
	switch aG + 1 {
	case 0:
		goto k
	default:
	case 2:
		goto l
	}
	if o != 0 {
		goto m
	}
	N = 56
n:
	x = l3 + N
	bz = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = bz
	O = 16
	bA = *J(p.Add(a, base.MemoryEA(m, v(u(x+O)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+O)), 0, 8))) = bA
	P = 8
	bB = *J(p.Add(a, base.MemoryEA(m, v(u(x+P)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+P)), 0, 8))) = bB
c:
	g = g + 104
	o = o + 4
	goto i
o:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4)))
	aJ = Fn33221(m, l5)
	a = m.M
	h = Fn30039(m, l5, aH, aI, aJ)
	a = m.M
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 28, 4)))
	R = 0
	if k != 0 {
		goto p
	}
	aK = Fn33199(m, l0, R)
	a = m.M
	aL = Fn33199(m, l0, 1)
	a = m.M
	aM = Fn32978(m, l1, R)
	a = m.M
p:
	S = *I(p.Add(a, v(u(l5))+16))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4)))
	aP = Fn33220(m, l5)
	a = m.M
	c = Fn30039(m, l5, aN, aO, aP)
	a = m.M
	if c != 0 {
		goto q
	}
	aQ = Fn33199(m, l0, 0)
	a = m.M
	aR = Fn33199(m, l0, 1)
	a = m.M
	aS = Fn32978(m, l1, 2)
	a = m.M
q:
	if k*c == -1 {
		goto r
	}
	aT = *I(p.Add(a, v(u(l5))+20))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 12, 4)))
	aV = Fn33220(m, l5)
	a = m.M
	aW = Fn33221(m, l5)
	a = m.M
	s = Fn30039(m, l5, aU, aV, aW)
	a = m.M
	T = *I(p.Add(a, v(u(l5))+16))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	aZ = Fn33221(m, l5)
	a = m.M
	y = Fn30039(m, l5, aX, aY, aZ)
	a = m.M
	U = *I(p.Add(a, v(u(l5))+20))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 12, 4)))
	a2 = Fn33220(m, l5)
	a = m.M
	f = Fn30039(m, l5, a0, a1, a2)
	a = m.M
	l = base.B2i32(c == 0) & base.B2i32(f*k != 1)
	if y == k {
		goto d
	}
	if y == c {
		goto d
	}
	if c|k != 0 {
		goto e
	}
	if y == -1 {
		goto e
	}
d:
	if c|h != 0 {
		goto a
	}
	switch s + 1 {
	case 0:
		goto s
	default:
	case 2:
		goto t
	}
a:
	if base.B2i32(s != 0)|l != 0 {
		goto u
	}
	n = 2
	V = Fn33199(m, l0, n)
	a = m.M
	bC = *D(p.Add(a, v(u(l2))+8))
	bD = *D(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 8)))
	aA = base.F64_sub(bC, bD)
	bE = *D(p.Add(a, v(u(l2))+16))
	bF = *D(p.Add(a, base.MemoryEA(m, v(u(V)), 16, 8)))
	aB = base.F64_sub(bE, bF)
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 8))) = base.F64_add(base.F64_mul(aA, aA), base.F64_mul(aB, aB))
	W = Fn32978(m, l1, n)
	a = m.M
	bG = *D(p.Add(a, v(u(l2))+8))
	bH = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 8)))
	aC = base.F64_sub(bG, bH)
	bI = *D(p.Add(a, v(u(l2))+16))
	bJ = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 8)))
	aD = base.F64_sub(bI, bJ)
	aE = base.F64_add(base.F64_mul(aC, aC), base.F64_mul(aD, aD))
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 192, 8))) = aE
	bK = *D(p.Add(a, v(u(l2))+88))
	if base.F64_lt(bK, aE) == 0 {
		goto v
	}
	a5 = Fn32978(m, l1, 1)
	a = m.M
	a6 = Fn32978(m, l1, n)
	a = m.M
	a7 = Fn33199(m, l0, n)
	a = m.M
w:
	X = 4
	*I(p.Add(a, v(u(l2))+144)) = X
	*I(p.Add(a, v(u(l2))+40)) = X
	return
j:
	m.G0 = e + 32
	goto o
k:
	K = 8
	ax = 16
	L = e + ax
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = 0
	Fn29578(m, e+K)
	a = m.M
	bw = *J(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+ax)), 0, 8))) = bw
	bx = *J(p.Add(a, u(L)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+K)), 0, 8))) = bx
	by = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = by
	goto c
l:
	G = 8
	ay = 16
	H = e + ay
	az = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = az
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = az
	Fn29578(m, e+G)
	a = m.M
	bt = *J(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+ay)), 0, 8))) = bt
	bu = *J(p.Add(a, u(H)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+G)), 0, 8))) = bu
	bv = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = bv
	goto c
m:
	N = 80
	goto n
b:
	return
r:
	ao = *I(p.Add(a, v(u(l5))+16))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 8, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 12, 4)))
	bh = Fn33221(m, l5)
	a = m.M
	C = Fn30039(m, l5, bf, bg, bh)
	a = m.M
	if C != 0 {
		goto x
	}
	bi = Fn33199(m, l0, 0)
	a = m.M
	bj = Fn33199(m, l0, 1)
	a = m.M
	bk = Fn33199(m, l0, 2)
	a = m.M
x:
	if C != k {
		goto f
	}
	if h != 0 {
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = 3
	ap = 1
	if c == ap {
		goto z
	}
	aq = 2
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = aq
	return
e:
	aj = 1
	if f == aj {
		goto B
	}
	ak = aj
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = ak
	A = 1
	if c == A {
		goto D
	}
	al = 2
E:
	if k == 1 {
		goto F
	}
	am = al
G:
	if l != 0 {
		goto H
	}
	an = am
I:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = an
	if l != 0 {
		goto b
	}
	be = 1
	*B(p.Add(a, v(u(l2))+28)) = b(be)
	return
t:
	a4 = Fn33194(m, l0)
	a = m.M
	goto a
s:
	a3 = Fn32953(m, l1)
	a = m.M
	goto a
u:
	if h != 0 {
		goto J
	}
	Y = 3
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = Y
	Z = 1
	if f == Z {
		goto K
	}
	aa = Z
L:
	if l != 0 {
		goto M
	}
	ab = aa
N:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = ab
	return
v:
	a8 = Fn33199(m, l0, 1)
	a = m.M
	a9 = Fn33199(m, l0, n)
	a = m.M
	ba = Fn32978(m, l1, n)
	a = m.M
	goto w
J:
	if h != s {
		goto g
	}
	if f*h == -1 {
		goto g
	}
	t = 1
	bb = base.B2i32(f == t)
	if f == t {
		goto O
	}
	ac = 2
P:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = ac
	if f == t {
		goto Q
	}
	ad = 1
R:
	if l != 0 {
		goto S
	}
	ae = ad
T:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = ae
	return
K:
	aa = 2
	goto L
M:
	ab = Y
	goto N
g:
	af = 0 - f
	if s != af {
		goto U
	}
	q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))) = b(q)
	bc = base.B2i32(f == q)
	if f == q {
		goto V
	}
	ag = 2
W:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = ag
	if f == q {
		goto X
	}
	ah = 1
Y:
	*I(p.Add(a, v(u(l2))+40)) = ah
	return
O:
	ac = t
	goto P
Q:
	ad = 2
	goto R
S:
	ae = 3
	goto T
U:
	if h != af {
		goto b
	}
	ai = 1
	if f == ai {
		goto Z
	}
	z = ai
aa:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = z
	*I(p.Add(a, v(u(l2))+40)) = z
	if l == 0 {
		goto ab
	}
	*I(p.Add(a, v(u(l2))+144)) = 3
	return
V:
	ag = q
	goto W
X:
	ah = 2
	goto Y
Z:
	z = 2
	goto aa
ab:
	bd = 1
	*B(p.Add(a, v(u(l2))+28)) = b(bd)
	return
B:
	ak = 2
	goto C
D:
	al = A
	goto E
F:
	am = A
	goto G
H:
	an = 3
	goto I
f:
	if C != c {
		goto h
	}
	bl = *I(p.Add(a, v(u(l5))+20))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 12, 4)))
	bn = Fn33220(m, l5)
	a = m.M
	bo = Fn33221(m, l5)
	a = m.M
	ar = Fn30039(m, l5, bm, bn, bo)
	a = m.M
	if ar != 0 {
		goto ac
	}
	as = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = as
	*I(p.Add(a, v(u(l2))+40)) = as
	return
y:
	if h != c {
		goto f
	}
	E = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))) = b(E)
	if c == E {
		goto ad
	}
	F = 2
ae:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = F
	*I(p.Add(a, v(u(l2))+40)) = F
	return
z:
	aq = ap
	goto A
ad:
	F = E
	goto ae
h:
	w = 1
	bq = base.B2i32(c == w)
	if c == w {
		goto af
	}
	av = 2
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = av
	if c == w {
		goto ah
	}
	aw = 1
ai:
	*I(p.Add(a, v(u(l2))+40)) = aw
	goto b
ac:
	if ar != c {
		goto h
	}
	r = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))) = b(r)
	bp = base.B2i32(c == r)
	if c == r {
		goto aj
	}
	at = r
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = at
	if c == r {
		goto al
	}
	au = 2
am:
	*I(p.Add(a, v(u(l2))+40)) = au
	return
aj:
	at = 2
	goto ak
al:
	au = 1
	goto am
af:
	av = w
	goto ag
ah:
	aw = 2
	goto ai
}
func Fn35404(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var z, az, c, x, P, aA, aB, aC, aD, t, e, aE, aF, q, Q, A i
	var C, g, f, aG, aH, aI, aJ, aK, aL, R, aM, aN, S, aO, aP, T i
	var U, aQ, aR, V, W, X, E, aS, Y, Z, aa, aT, aU, aV, aW, aX i
	var aY, F, ab, aZ, a0, a1, a2, a3, a4, a5, a6, ac, h, ad, a7, ae i
	var af, a8, a9, ba, bb, ag, k, ah, bc, ai, aj, bd, be, bf, bg, bh i
	var bi, bj, ak, l, al, bk, am, an, ao, bl, bm, bn, bo, ap, n, aq i
	var bp, ar, G, y, H, K, w, bq, br, r, L, bs, bt, bu, bv, as i
	var bw, at, bx, by, N, au, av, s, aw, bz, ax, ay, bA, o i
	var O, bB, bC, bD, bE, bF, bG, bH, bI j
	var bJ, bK, bL, bM, bN, bO, bP, bQ d
	z = 0
	az = m.G0
	c = az - 208
	m.G0 = c
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 32, 4)))
	if x == z {
		o = z
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 80, 1))))
	if aA != 1 {
		goto g
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aC = *I(p.Add(a, v(u(P))+56))
	if aB == aC {
		goto h
	}
g:
	aD = Fn29563(m, l0)
	a = m.M
	if base.B2i32(aD == 2) == 0 {
		o = z
		goto a
	}
h:
	t = 0
	e = c + 184
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	q = l3 + 32
	Q = Fn29563(m, l0)
	a = m.M
	A = base.B2i32(Q == 2)
	C = 0
	O = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = O
	*J(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 8))) = O
	*J(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 8))) = O
	g = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 192, 4)))
	f = *I(p.Add(a, v(u(q))+188))
	aG = *I(p.Add(a, v(u(q))+164))
	aH = *I(p.Add(a, v(u(q))+168))
	if aG|aH != 0 {
		goto i
	}
	aI = *I(p.Add(a, u(q)))
	if aI != 2 {
		goto j
	}
	*I(p.Add(a, u(e))) = 2
	aJ = i(*B(p.Add(a, v(u(q))+153)))
	if aJ != 0 {
		goto k
	}
	*I(p.Add(a, v(u(e))+4)) = 2
	aK = Fn29628(m, f, A)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = aK
	aL = Fn29628(m, g, C)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = aL
	R = l3 + 40
	aM = Fn29538(m, aE, R)
	a = m.M
	*B(p.Add(a, v(u(e))+8)) = b(aM)
	aN = Fn29538(m, aF, R)
	a = m.M
	S = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 23, 1))) = b(base.B2i32(g != S))
	*B(p.Add(a, v(u(e))+21)) = b(base.B2i32(f != S))
	*B(p.Add(a, v(u(e))+10)) = b(aN)
c:
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 185, 1))))
	aT = Fn29563(m, l0)
	a = m.M
	if base.B2i32(aT == 2) == 0 {
		o = t
		goto a
	}
	if x == 1 {
		goto l
	}
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 21, 1))))
	if aU != 1 {
		o = t
		goto a
	}
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 1))))
	if aV&1 == 0 {
		goto d
	}
	o = t
a:
	m.G0 = c + 208
	return o
i:
	X = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 10, 1))) = b(base.B2i32(g == X))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(f == X))
	E = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))) = b(base.B2i32(g == E))
	aS = base.B2i32(f == E)
	*B(p.Add(a, v(u(e))+9)) = b(aS)
	*I(p.Add(a, v(u(e))+4)) = 1
	if f == E {
		goto m
	}
	Y = 1
n:
	if Q == 2 {
		goto o
	}
	Z = 1
p:
	*I(p.Add(a, u(e))) = Z
	goto c
j:
	aQ = Fn29628(m, f, A)
	a = m.M
	*I(p.Add(a, u(e))) = aQ
	aR = Fn29628(m, g, C)
	a = m.M
	V = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 10, 1))) = b(base.B2i32(g == V))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(f == V))
	*I(p.Add(a, v(u(e))+4)) = aR
	W = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))) = b(base.B2i32(g == W))
	*B(p.Add(a, v(u(e))+9)) = b(base.B2i32(f == W))
	goto c
k:
	aO = Fn29628(m, g, C)
	a = m.M
	*I(p.Add(a, v(u(e))+4)) = aO
	aP = Fn29628(m, f, A)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = 2
	*I(p.Add(a, v(u(e))+12)) = aP
	T = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 1))) = b(base.B2i32(f != T))
	U = -1
	*B(p.Add(a, v(u(e))+21)) = b(base.B2i32(f != U))
	*B(p.Add(a, v(u(e))+11)) = b(base.B2i32(g != U))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(g != T))
	goto c
m:
	Y = 3
	goto n
o:
	Z = Y
	goto p
d:
	base.MemoryCopy(m, c+24, l2, i(160))
	aY = *I(p.Add(a, u(q)))
	if u(aY) < 2 {
		goto q
	}
	F = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 1))) = b(F)
	if aa&F != 0 {
		goto r
	}
	ab = F
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4))) = ab
t:
	N = base.B2i32(x != 1)
	au = l3 + N<<4
	bB = *J(p.Add(a, base.MemoryEA(m, v(u(au+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = bB
	av = 88
	s = l3 + N*56
	bC = *J(p.Add(a, base.MemoryEA(m, v(u(s+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+av)), 0, 8))) = bC
	bD = *J(p.Add(a, base.MemoryEA(m, v(u(s+av)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = bD
	bE = *J(p.Add(a, base.MemoryEA(m, v(u(s+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = bE
	bF = *J(p.Add(a, base.MemoryEA(m, v(u(s+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = bF
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 4))) = 0
	*I(p.Add(a, v(u(c))+112)) = 2
	bG = *J(p.Add(a, base.MemoryEA(m, v(u(au)), 40, 8)))
	*J(p.Add(a, v(u(c))+24)) = bG
	bH = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 72, 8)))
	*J(p.Add(a, v(u(c))+80)) = bH
	bI = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 96, 8)))
	*J(p.Add(a, v(u(c))+144)) = bI
	if x != 1 {
		goto u
	}
	aw = c + 195
v:
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 1))))
	ax = 3
	*I(p.Add(a, v(u(c))+56)) = ax
	if bz&1 != 0 {
		goto w
	}
	ay = 4
x:
	*I(p.Add(a, v(u(c))+40)) = ay
	Fn35345(m, l5, c+24)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto y
	}
	o = N&aa ^ 1
	goto a
l:
	aW = i(*B(p.Add(a, v(u(e))+9)))
	if aW != 1 {
		o = t
		goto a
	}
	aX = i(*B(p.Add(a, v(u(e))+10)))
	if aX&1 != 0 {
		o = t
		goto a
	}
	goto d
q:
	aZ = i(*B(p.Add(a, v(u(e))+11)))
	if aZ != 1 {
		goto z
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if a1 != 0 {
		goto A
	}
	a2 = *I(p.Add(a, v(u(l1))+12))
	Fn35446(m, l1, a2, l1+16)
	a = m.M
	a3 = 1
	*B(p.Add(a, v(u(l1))+32)) = b(a3)
A:
	a4 = *I(p.Add(a, v(u(l1))+16))
	a5 = *I(p.Add(a, v(u(l0))+8))
	a6 = m.G0
	ac = 32
	h = a6 - ac
	m.G0 = h
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8))) = 4607182418800017408
	ad = h + 24
	bJ = Fn29585(m, a0, a4+-24, a5, ad)
	a = m.M
	*D(p.Add(a, v(u(h))+16)) = bJ
	*J(p.Add(a, v(u(h))+8)) = 0
	a7 = Fn29574(m, h+16, h+8, ad)
	a = m.M
	bK = *D(p.Add(a, v(u(h))+16))
	m.G0 = h + ac
	if base.F64_gt(bK, d(0)) != 0 {
		goto B
	}
	ae = -1
C:
	if a7 != 0 {
		goto D
	}
	af = ae
E:
	a8 = *I(p.Add(a, v(u(l1))+8))
	a9 = *I(p.Add(a, v(u(l1))+12))
	ba = *I(p.Add(a, v(u(l0))+8))
	bb = m.G0
	ag = 32
	k = bb - ag
	m.G0 = k
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 8))) = 4607182418800017408
	ah = k + 24
	bL = Fn29585(m, a8, a9, ba, ah)
	a = m.M
	*D(p.Add(a, v(u(k))+16)) = bL
	*J(p.Add(a, v(u(k))+8)) = 0
	bc = Fn29574(m, k+16, k+8, ah)
	a = m.M
	bM = *D(p.Add(a, v(u(k))+16))
	m.G0 = k + ag
	if base.F64_gt(bM, d(0)) != 0 {
		goto F
	}
	ai = -1
G:
	if bc != 0 {
		goto H
	}
	aj = ai
I:
	bd = *I(p.Add(a, v(u(l1))+8))
	be = *I(p.Add(a, v(u(l1))+12))
	bf = i(*B(p.Add(a, v(u(l1))+32)))
	if bf != 0 {
		goto J
	}
	bg = *I(p.Add(a, v(u(l1))+12))
	Fn35446(m, l1, bg, l1+16)
	a = m.M
	bh = 1
	*B(p.Add(a, v(u(l1))+32)) = b(bh)
J:
	bi = *I(p.Add(a, v(u(l1))+16))
	bj = m.G0
	ak = 32
	l = bj - ak
	m.G0 = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 8))) = 4607182418800017408
	al = l + 24
	bN = Fn29585(m, bd, be, bi+-24, al)
	a = m.M
	*D(p.Add(a, v(u(l))+16)) = bN
	*J(p.Add(a, v(u(l))+8)) = 0
	bk = Fn29574(m, l+16, l+8, al)
	a = m.M
	bO = *D(p.Add(a, v(u(l))+16))
	m.G0 = l + ak
	if base.F64_gt(bO, d(0)) != 0 {
		goto K
	}
	am = -1
L:
	if bk != 0 {
		goto M
	}
	an = am
N:
	y = aj
	H = an
	K = af
O:
	w = c + 16
	if K != 0 {
		goto e
	}
	if y != H {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = 17179869188
b:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = bq
	br = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4))) = br
	*I(p.Add(a, v(u(c))+12)) = 0
	r = c + 24
	L = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 32, 4)))
	if u(L+-1) < 2 {
		goto P
	}
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 96, 4)))
	if 1 < u(bs+-1) {
		goto Q
	}
P:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	*I(p.Add(a, v(u(r))+16)) = bt
Q:
	bu = base.B2i32(L != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 92, 1))) = b(bu)
	if L != 3 {
		goto R
	}
	*I(p.Add(a, v(u(r))+32)) = 4
R:
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 96, 4)))
	switch bv + -2 {
	case 0:
		goto S
	case 1:
		as = 4
		goto f
	default:
	}
T:
	bw = *I(p.Add(a, v(u(c))+56))
	at = 4
	bx = *I(p.Add(a, v(u(c))+120))
	by = base.B2i32(bw == at) & base.B2i32(bx == at)
	*B(p.Add(a, v(u(c))+116)) = b(by)
	goto t
r:
	ab = 4
	goto s
z:
	ao = 0
	bl = *I(p.Add(a, v(u(l1))+8))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bn = *I(p.Add(a, v(u(l0))+8))
	bo = m.G0
	ap = 32
	n = bo - ap
	m.G0 = n
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 8))) = 4607182418800017408
	aq = n + 24
	bP = Fn29585(m, bl, bm, bn, aq)
	a = m.M
	*D(p.Add(a, v(u(n))+16)) = bP
	*J(p.Add(a, v(u(n))+8)) = 0
	bp = Fn29574(m, n+16, n+8, aq)
	a = m.M
	bQ = *D(p.Add(a, v(u(n))+16))
	m.G0 = n + ap
	if base.F64_gt(bQ, d(0)) != 0 {
		goto U
	}
	ar = -1
V:
	if bp != 0 {
		goto W
	}
	G = ar
X:
	y = G
	H = ao
	K = G
	goto O
B:
	ae = 1
	goto C
D:
	af = 0
	goto E
F:
	ai = 1
	goto G
H:
	aj = 0
	goto I
K:
	am = 1
	goto L
M:
	an = 0
	goto N
U:
	ar = 1
	goto V
W:
	G = ao
	goto X
e:
	if H*y == -1 {
		goto Y
	}
	if K == -1 {
		goto Z
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = 8589934593
	goto b
Y:
	if y == -1 {
		goto aa
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = 8589934593
	goto b
Z:
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = 4294967298
	goto b
aa:
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = 4294967298
	goto b
f:
	*I(p.Add(a, v(u(r))+96)) = as
	goto T
S:
	as = 1
	goto f
u:
	aw = c + 207
	goto v
w:
	ay = ax
	goto x
y:
	return 0
}
func Fn36249(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var al, b, am, g, an, ao, n, ap, aq, o, ar, as, F, at, au, G i
	var av, aw, ax, ay, az, aA, aB, aC, B, aD, aE, H, aF, c, K, L i
	var q, N, O, aG, h, aH, aI, r, aJ, aK, s, aL, aM, P, aN, aO i
	var Q, aP, aQ, aR, aS, aT, aU, aV, aW, C, aX, aY, R, aZ, d, S i
	var T, U, t, V, a0, k, a1, a2, w, a3, a4, x, a5, a6, W, a7 i
	var a8, X, a9, ba, bb, bc, bd, be, bf, bg, D, bh, bi, Y, bj, e i
	var Z, aa, ab, y, ac, bk, l, bl, bm, z, bn, bo, A, bp, bq, ad i
	var br, bs, ae, bt, bu, bv, bw, bx, by, bz, bA, E, bB, bC, af, bD i
	var f, ag, ah, ai, aj, ak i
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT j
	var bU, bV, bW, bX, bY, bZ, b0, b1 j
	al = m.G0
	b = al - 80
	m.G0 = b
	Fn36248(m, l0, l1, l2, l3, l5)
	a = m.M
	am = m.G0
	g = am - 16
	m.G0 = g
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	n = Fn29558(m, an, ao, l4)
	a = m.M
	ap = *I(p.Add(a, u(l5)))
	aq = *I(p.Add(a, v(u(l5))+4))
	o = Fn29558(m, ap, aq, l3)
	a = m.M
	if n|o != 0 {
		goto j
	}
	ar = *I(p.Add(a, u(l5)))
	as = *I(p.Add(a, v(u(l5))+4))
	F = Fn29555(m, ar, as, l4)
	a = m.M
	at = *I(p.Add(a, u(l5)))
	au = *I(p.Add(a, v(u(l5))+4))
	G = Fn29555(m, at, au, l3)
	a = m.M
	if F == G {
		goto k
	}
	c = base.B2i32(F < G)
a:
	m.G0 = g + 16
	if c == 0 {
		goto e
	}
	K = b + 72
	L = l3 + 16
	bE = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = bE
	bF = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = bF
	q = l3 + 24
	base.MemoryCopy(m, b+8, q, i(52))
	N = l4 + 16
	bG = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
	*J(p.Add(a, u(L))) = bG
	bH = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 8)))
	*J(p.Add(a, v(u(l3))+8)) = bH
	O = l4 + 24
	base.MemoryCopy(m, q, O, i(52))
	bI = *J(p.Add(a, u(K)))
	*J(p.Add(a, u(N))) = bI
	bJ = *J(p.Add(a, v(u(b))+64))
	*J(p.Add(a, v(u(l4))+8)) = bJ
	base.MemoryCopy(m, O, b+8, i(52))
	aG = m.G0
	h = aG - 16
	m.G0 = h
	aH = *I(p.Add(a, u(l5)))
	aI = *I(p.Add(a, v(u(l5))+4))
	r = Fn29558(m, aH, aI, l3)
	a = m.M
	aJ = *I(p.Add(a, u(l5)))
	aK = *I(p.Add(a, v(u(l5))+4))
	s = Fn29558(m, aJ, aK, l2)
	a = m.M
	if r|s != 0 {
		goto l
	}
	aL = *I(p.Add(a, u(l5)))
	aM = *I(p.Add(a, v(u(l5))+4))
	P = Fn29555(m, aL, aM, l3)
	a = m.M
	aN = *I(p.Add(a, u(l5)))
	aO = *I(p.Add(a, v(u(l5))+4))
	Q = Fn29555(m, aN, aO, l2)
	a = m.M
	if P == Q {
		goto m
	}
	d = base.B2i32(P < Q)
b:
	m.G0 = h + 16
	if d == 0 {
		goto e
	}
	S = l3 + 8
	T = b + 72
	U = l2 + 16
	bK = *J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8))) = bK
	bL = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, v(u(b))+64)) = bL
	t = l2 + 24
	base.MemoryCopy(m, b+8, t, i(52))
	V = l3 + 16
	bM = *J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8)))
	*J(p.Add(a, u(U))) = bM
	bN = *J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8)))
	*J(p.Add(a, v(u(l2))+8)) = bN
	base.MemoryCopy(m, t, q, i(52))
	bO = *J(p.Add(a, u(T)))
	*J(p.Add(a, u(V))) = bO
	bP = *J(p.Add(a, v(u(b))+64))
	*J(p.Add(a, u(S))) = bP
	base.MemoryCopy(m, q, b+8, i(52))
	a0 = m.G0
	k = a0 - 16
	m.G0 = k
	a1 = *I(p.Add(a, u(l5)))
	a2 = *I(p.Add(a, v(u(l5))+4))
	w = Fn29558(m, a1, a2, l2)
	a = m.M
	a3 = *I(p.Add(a, u(l5)))
	a4 = *I(p.Add(a, v(u(l5))+4))
	x = Fn29558(m, a3, a4, l1)
	a = m.M
	if w|x != 0 {
		goto n
	}
	a5 = *I(p.Add(a, u(l5)))
	a6 = *I(p.Add(a, v(u(l5))+4))
	W = Fn29555(m, a5, a6, l2)
	a = m.M
	a7 = *I(p.Add(a, u(l5)))
	a8 = *I(p.Add(a, v(u(l5))+4))
	X = Fn29555(m, a7, a8, l1)
	a = m.M
	if W == X {
		goto o
	}
	e = base.B2i32(W < X)
c:
	m.G0 = k + 16
	if e == 0 {
		goto e
	}
	Z = l2 + 8
	aa = b + 72
	ab = l1 + 16
	bQ = *J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8))) = bQ
	bR = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, v(u(b))+64)) = bR
	y = l1 + 24
	base.MemoryCopy(m, b+8, y, i(52))
	ac = l2 + 16
	bS = *J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8)))
	*J(p.Add(a, u(ab))) = bS
	bT = *J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8)))
	*J(p.Add(a, v(u(l1))+8)) = bT
	base.MemoryCopy(m, y, t, i(52))
	bU = *J(p.Add(a, u(aa)))
	*J(p.Add(a, u(ac))) = bU
	bV = *J(p.Add(a, v(u(b))+64))
	*J(p.Add(a, u(Z))) = bV
	base.MemoryCopy(m, t, b+8, i(52))
	bk = m.G0
	l = bk - 16
	m.G0 = l
	bl = *I(p.Add(a, u(l5)))
	bm = *I(p.Add(a, v(u(l5))+4))
	z = Fn29558(m, bl, bm, l1)
	a = m.M
	bn = *I(p.Add(a, u(l5)))
	bo = *I(p.Add(a, v(u(l5))+4))
	A = Fn29558(m, bn, bo, l0)
	a = m.M
	if z|A != 0 {
		goto p
	}
	bp = *I(p.Add(a, u(l5)))
	bq = *I(p.Add(a, v(u(l5))+4))
	ad = Fn29555(m, bp, bq, l1)
	a = m.M
	br = *I(p.Add(a, u(l5)))
	bs = *I(p.Add(a, v(u(l5))+4))
	ae = Fn29555(m, br, bs, l0)
	a = m.M
	if ad == ae {
		goto q
	}
	f = base.B2i32(ad < ae)
d:
	m.G0 = l + 16
	if f == 0 {
		goto e
	}
	ag = l1 + 8
	ah = b + 72
	ai = l0 + 16
	bW = *J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8))) = bW
	bX = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(b))+64)) = bX
	aj = l0 + 24
	base.MemoryCopy(m, b+8, aj, i(52))
	ak = l1 + 16
	bY = *J(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8)))
	*J(p.Add(a, u(ai))) = bY
	bZ = *J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8)))
	*J(p.Add(a, v(u(l0))+8)) = bZ
	base.MemoryCopy(m, aj, y, i(52))
	b0 = *J(p.Add(a, u(ah)))
	*J(p.Add(a, u(ak))) = b0
	b1 = *J(p.Add(a, v(u(b))+64))
	*J(p.Add(a, u(ag))) = b1
	base.MemoryCopy(m, y, b+8, i(52))
e:
	m.G0 = b + 80
	return
j:
	if n != 0 {
		goto f
	}
	aw = *I(p.Add(a, u(l5)))
	ax = *I(p.Add(a, v(u(l5))+4))
	ay = Fn29555(m, aw, ax, l4)
	a = m.M
	if ay != -1 {
		goto f
	}
	c = 1
	goto a
k:
	av = Fn31539(m, g+15, l4, l3)
	a = m.M
	c = av
	goto a
f:
	if o != 0 {
		goto r
	}
	az = *I(p.Add(a, u(l5)))
	aA = *I(p.Add(a, v(u(l5))+4))
	aB = Fn29555(m, az, aA, l3)
	a = m.M
	if aB == -1 {
		c = 0
		goto a
	}
r:
	if n != o {
		c = base.B2i32(o < n)
		goto a
	}
	aC = *I(p.Add(a, v(u(l5))+4))
	B = Fn29558(m, aC, l4, l3)
	a = m.M
	if B == 0 {
		aD = Fn31539(m, g+15, l4, l3)
		a = m.M
		c = aD
		goto a
	}
	aE = *I(p.Add(a, v(u(l5))+4))
	H = Fn29558(m, aE, l3, l4)
	a = m.M
	if B != 0-H {
		aF = Fn31539(m, g+15, l4, l3)
		a = m.M
		c = aF
		goto a
	}
	c = base.B2i32(B < H)
	goto a
l:
	if r != 0 {
		goto g
	}
	aQ = *I(p.Add(a, u(l5)))
	aR = *I(p.Add(a, v(u(l5))+4))
	aS = Fn29555(m, aQ, aR, l3)
	a = m.M
	if aS != -1 {
		goto g
	}
	d = 1
	goto b
m:
	aP = Fn31539(m, h+15, l3, l2)
	a = m.M
	d = aP
	goto b
g:
	if s != 0 {
		goto s
	}
	aT = *I(p.Add(a, u(l5)))
	aU = *I(p.Add(a, v(u(l5))+4))
	aV = Fn29555(m, aT, aU, l2)
	a = m.M
	if aV == -1 {
		d = 0
		goto b
	}
s:
	if r != s {
		d = base.B2i32(s < r)
		goto b
	}
	aW = *I(p.Add(a, v(u(l5))+4))
	C = Fn29558(m, aW, l3, l2)
	a = m.M
	if C == 0 {
		aX = Fn31539(m, h+15, l3, l2)
		a = m.M
		d = aX
		goto b
	}
	aY = *I(p.Add(a, v(u(l5))+4))
	R = Fn29558(m, aY, l2, l3)
	a = m.M
	if C != 0-R {
		aZ = Fn31539(m, h+15, l3, l2)
		a = m.M
		d = aZ
		goto b
	}
	d = base.B2i32(C < R)
	goto b
n:
	if w != 0 {
		goto h
	}
	ba = *I(p.Add(a, u(l5)))
	bb = *I(p.Add(a, v(u(l5))+4))
	bc = Fn29555(m, ba, bb, l2)
	a = m.M
	if bc != -1 {
		goto h
	}
	e = 1
	goto c
o:
	a9 = Fn31539(m, k+15, l2, l1)
	a = m.M
	e = a9
	goto c
h:
	if x != 0 {
		goto t
	}
	bd = *I(p.Add(a, u(l5)))
	be = *I(p.Add(a, v(u(l5))+4))
	bf = Fn29555(m, bd, be, l1)
	a = m.M
	if bf == -1 {
		e = 0
		goto c
	}
t:
	if w != x {
		e = base.B2i32(x < w)
		goto c
	}
	bg = *I(p.Add(a, v(u(l5))+4))
	D = Fn29558(m, bg, l2, l1)
	a = m.M
	if D == 0 {
		bh = Fn31539(m, k+15, l2, l1)
		a = m.M
		e = bh
		goto c
	}
	bi = *I(p.Add(a, v(u(l5))+4))
	Y = Fn29558(m, bi, l1, l2)
	a = m.M
	if D != 0-Y {
		bj = Fn31539(m, k+15, l2, l1)
		a = m.M
		e = bj
		goto c
	}
	e = base.B2i32(D < Y)
	goto c
p:
	if z != 0 {
		goto i
	}
	bu = *I(p.Add(a, u(l5)))
	bv = *I(p.Add(a, v(u(l5))+4))
	bw = Fn29555(m, bu, bv, l1)
	a = m.M
	if bw != -1 {
		goto i
	}
	f = 1
	goto d
q:
	bt = Fn31539(m, l+15, l1, l0)
	a = m.M
	f = bt
	goto d
i:
	if A != 0 {
		goto u
	}
	bx = *I(p.Add(a, u(l5)))
	by = *I(p.Add(a, v(u(l5))+4))
	bz = Fn29555(m, bx, by, l0)
	a = m.M
	if bz == -1 {
		f = 0
		goto d
	}
u:
	if z != A {
		f = base.B2i32(A < z)
		goto d
	}
	bA = *I(p.Add(a, v(u(l5))+4))
	E = Fn29558(m, bA, l1, l0)
	a = m.M
	if E == 0 {
		bB = Fn31539(m, l+15, l1, l0)
		a = m.M
		f = bB
		goto d
	}
	bC = *I(p.Add(a, v(u(l5))+4))
	af = Fn29558(m, bC, l0, l1)
	a = m.M
	if E != 0-af {
		bD = Fn31539(m, l+15, l1, l0)
		a = m.M
		f = bD
		goto d
	}
	f = base.B2i32(E < af)
	goto d
}
func Fn36423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var C, b, D, E, F, f, g, c, h, k, G, H, l, n, o, d i
	var q, I, K, r, s, t, e, w, L, N, x, y, z, A, B i
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad j
	var ae, af, ag, ah, ai, aj, ak, al j
	C = m.G0
	b = C - 80
	m.G0 = b
	Fn36422(m, l0, l1, l2, l3, l5)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn36420(m, l5, l4, l3)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	f = b + 72
	g = l3 + 16
	O = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = O
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = P
	c = l3 + 24
	base.MemoryCopy(m, b+8, c, i(52))
	h = l4 + 16
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, u(g))) = Q
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 8)))
	*J(p.Add(a, v(u(l3))+8)) = R
	k = l4 + 24
	base.MemoryCopy(m, c, k, i(52))
	S = *J(p.Add(a, u(f)))
	*J(p.Add(a, u(h))) = S
	T = *J(p.Add(a, v(u(b))+64))
	*J(p.Add(a, v(u(l4))+8)) = T
	base.MemoryCopy(m, k, b+8, i(52))
	G = Fn36420(m, l5, l3, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto b
	}
	l = l3 + 8
	n = b + 72
	o = l2 + 16
	U = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = U
	V = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, v(u(b))+64)) = V
	d = l2 + 24
	base.MemoryCopy(m, b+8, d, i(52))
	q = l3 + 16
	W = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, u(o))) = W
	X = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, v(u(l2))+8)) = X
	base.MemoryCopy(m, d, c, i(52))
	Y = *J(p.Add(a, u(n)))
	*J(p.Add(a, u(q))) = Y
	Z = *J(p.Add(a, v(u(b))+64))
	*J(p.Add(a, u(l))) = Z
	base.MemoryCopy(m, c, b+8, i(52))
	I = Fn36420(m, l5, l2, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if I == 0 {
		goto b
	}
	r = l2 + 8
	s = b + 72
	t = l1 + 16
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = aa
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, v(u(b))+64)) = ab
	e = l1 + 24
	base.MemoryCopy(m, b+8, e, i(52))
	w = l2 + 16
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, u(t))) = ac
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, v(u(l1))+8)) = ad
	base.MemoryCopy(m, e, d, i(52))
	ae = *J(p.Add(a, u(s)))
	*J(p.Add(a, u(w))) = ae
	af = *J(p.Add(a, v(u(b))+64))
	*J(p.Add(a, u(r))) = af
	base.MemoryCopy(m, d, b+8, i(52))
	L = Fn36420(m, l5, l1, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto b
	}
	x = l1 + 8
	y = b + 72
	z = l0 + 16
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = ag
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(b))+64)) = ah
	A = l0 + 24
	base.MemoryCopy(m, b+8, A, i(52))
	B = l1 + 16
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8)))
	*J(p.Add(a, u(z))) = ai
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, v(u(l0))+8)) = aj
	base.MemoryCopy(m, A, e, i(52))
	ak = *J(p.Add(a, u(y)))
	*J(p.Add(a, u(B))) = ak
	al = *J(p.Add(a, v(u(b))+64))
	*J(p.Add(a, u(x))) = al
	base.MemoryCopy(m, e, b+8, i(52))
b:
	m.G0 = b + 80
	return
a:
	return
}
func Fn38088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var z, aA, c, x, P, aB, aC, aD, aE, t, e, aF, aG, q, Q, A i
	var C, g, f, aH, aI, aJ, aK, aL, aM, R, aN, aO, S, aP, aQ, T i
	var U, aR, aS, V, W, X, E, aT, Y, Z, aa, aU, aV, aW, aX, aY i
	var aZ, F, ab, a0, a1, a2, a3, a4, a5, a6, a7, ac, h, ad, a8, ae i
	var af, a9, ba, bb, bc, ag, k, ah, bd, ai, aj, be, bf, bg, bh, bi i
	var bj, bk, ak, l, al, bl, am, an, ao, bm, bn, bo, bp, ap, n, aq i
	var bq, ar, G, y, H, K, w, br, bs, r, L, bt, bu, bv, bw, as i
	var bx, at, by, bz, N, au, av, s, aw, ax, bA, ay, az, bB, bC, o i
	var O, bD, bE, bF, bG, bH, bI, bJ, bK j
	var bL, bM, bN, bO, bP, bQ, bR, bS d
	_ = bB
	z = 0
	aA = m.G0
	c = aA - 208
	m.G0 = c
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 32, 4)))
	if x == z {
		o = z
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 80, 1))))
	if aB != 1 {
		goto g
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aD = *I(p.Add(a, v(u(P))+56))
	if aC == aD {
		goto h
	}
g:
	aE = Fn29563(m, l0)
	a = m.M
	if base.B2i32(aE == 2) == 0 {
		o = z
		goto a
	}
h:
	t = 0
	e = c + 184
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	q = l3 + 32
	Q = Fn29563(m, l0)
	a = m.M
	A = base.B2i32(Q == 2)
	C = 0
	O = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = O
	*J(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 8))) = O
	*J(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 8))) = O
	g = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 192, 4)))
	f = *I(p.Add(a, v(u(q))+188))
	aH = *I(p.Add(a, v(u(q))+164))
	aI = *I(p.Add(a, v(u(q))+168))
	if aH|aI != 0 {
		goto i
	}
	aJ = *I(p.Add(a, u(q)))
	if aJ != 2 {
		goto j
	}
	*I(p.Add(a, u(e))) = 2
	aK = i(*B(p.Add(a, v(u(q))+153)))
	if aK != 0 {
		goto k
	}
	*I(p.Add(a, v(u(e))+4)) = 2
	aL = Fn29628(m, f, A)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = aL
	aM = Fn29628(m, g, C)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = aM
	R = l3 + 40
	aN = Fn29538(m, aF, R)
	a = m.M
	*B(p.Add(a, v(u(e))+8)) = b(aN)
	aO = Fn29538(m, aG, R)
	a = m.M
	S = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 23, 1))) = b(base.B2i32(g != S))
	*B(p.Add(a, v(u(e))+21)) = b(base.B2i32(f != S))
	*B(p.Add(a, v(u(e))+10)) = b(aO)
c:
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 185, 1))))
	aU = Fn29563(m, l0)
	a = m.M
	if base.B2i32(aU == 2) == 0 {
		o = t
		goto a
	}
	if x == 1 {
		goto l
	}
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 21, 1))))
	if aV != 1 {
		o = t
		goto a
	}
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 1))))
	if aW&1 == 0 {
		goto d
	}
	o = t
a:
	m.G0 = c + 208
	return o
i:
	X = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 10, 1))) = b(base.B2i32(g == X))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(f == X))
	E = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))) = b(base.B2i32(g == E))
	aT = base.B2i32(f == E)
	*B(p.Add(a, v(u(e))+9)) = b(aT)
	*I(p.Add(a, v(u(e))+4)) = 1
	if f == E {
		goto m
	}
	Y = 1
n:
	if Q == 2 {
		goto o
	}
	Z = 1
p:
	*I(p.Add(a, u(e))) = Z
	goto c
j:
	aR = Fn29628(m, f, A)
	a = m.M
	*I(p.Add(a, u(e))) = aR
	aS = Fn29628(m, g, C)
	a = m.M
	V = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 10, 1))) = b(base.B2i32(g == V))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(f == V))
	*I(p.Add(a, v(u(e))+4)) = aS
	W = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))) = b(base.B2i32(g == W))
	*B(p.Add(a, v(u(e))+9)) = b(base.B2i32(f == W))
	goto c
k:
	aP = Fn29628(m, g, C)
	a = m.M
	*I(p.Add(a, v(u(e))+4)) = aP
	aQ = Fn29628(m, f, A)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = 2
	*I(p.Add(a, v(u(e))+12)) = aQ
	T = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 1))) = b(base.B2i32(f != T))
	U = -1
	*B(p.Add(a, v(u(e))+21)) = b(base.B2i32(f != U))
	*B(p.Add(a, v(u(e))+11)) = b(base.B2i32(g != U))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(g != T))
	goto c
m:
	Y = 3
	goto n
o:
	Z = Y
	goto p
d:
	base.MemoryCopy(m, c+16, l2, i(168))
	aZ = *I(p.Add(a, u(q)))
	if u(aZ) < 2 {
		goto q
	}
	F = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 1))) = b(F)
	if aa&F != 0 {
		goto r
	}
	ab = F
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4))) = ab
t:
	N = base.B2i32(x != 1)
	au = l3 + N<<4
	bD = *J(p.Add(a, base.MemoryEA(m, v(u(au+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = bD
	av = 80
	s = l3 + N*56
	bE = *J(p.Add(a, base.MemoryEA(m, v(u(s+av)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+av)), 0, 8))) = bE
	aw = 88
	bF = *J(p.Add(a, base.MemoryEA(m, v(u(s+aw)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aw)), 0, 8))) = bF
	bG = *J(p.Add(a, base.MemoryEA(m, v(u(s+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = bG
	bH = *J(p.Add(a, base.MemoryEA(m, v(u(s+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = bH
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 4))) = 0
	*I(p.Add(a, v(u(c))+104)) = 2
	bI = *J(p.Add(a, base.MemoryEA(m, v(u(au)), 40, 8)))
	*J(p.Add(a, v(u(c))+16)) = bI
	bJ = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 72, 8)))
	*J(p.Add(a, v(u(c))+72)) = bJ
	bK = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 96, 8)))
	*J(p.Add(a, v(u(c))+136)) = bK
	if x != 1 {
		goto u
	}
	ax = c + 195
v:
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 1))))
	ay = 3
	*I(p.Add(a, v(u(c))+48)) = ay
	if bA&1 != 0 {
		goto w
	}
	az = 4
x:
	*I(p.Add(a, v(u(c))+32)) = az
	bB = Fn38093(m, l5, c+16)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto y
	}
	o = N&aa ^ 1
	goto a
l:
	aX = i(*B(p.Add(a, v(u(e))+9)))
	if aX != 1 {
		o = t
		goto a
	}
	aY = i(*B(p.Add(a, v(u(e))+10)))
	if aY&1 != 0 {
		o = t
		goto a
	}
	goto d
q:
	a0 = i(*B(p.Add(a, v(u(e))+11)))
	if a0 != 1 {
		goto z
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if a2 != 0 {
		goto A
	}
	a3 = *I(p.Add(a, v(u(l1))+12))
	Fn35446(m, l1, a3, l1+16)
	a = m.M
	a4 = 1
	*B(p.Add(a, v(u(l1))+32)) = b(a4)
A:
	a5 = *I(p.Add(a, v(u(l1))+16))
	a6 = *I(p.Add(a, v(u(l0))+8))
	a7 = m.G0
	ac = 32
	h = a7 - ac
	m.G0 = h
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8))) = 4607182418800017408
	ad = h + 24
	bL = Fn29585(m, a1, a5+-24, a6, ad)
	a = m.M
	*D(p.Add(a, v(u(h))+16)) = bL
	*J(p.Add(a, v(u(h))+8)) = 0
	a8 = Fn29574(m, h+16, h+8, ad)
	a = m.M
	bM = *D(p.Add(a, v(u(h))+16))
	m.G0 = h + ac
	if base.F64_gt(bM, d(0)) != 0 {
		goto B
	}
	ae = -1
C:
	if a8 != 0 {
		goto D
	}
	af = ae
E:
	a9 = *I(p.Add(a, v(u(l1))+8))
	ba = *I(p.Add(a, v(u(l1))+12))
	bb = *I(p.Add(a, v(u(l0))+8))
	bc = m.G0
	ag = 32
	k = bc - ag
	m.G0 = k
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 8))) = 4607182418800017408
	ah = k + 24
	bN = Fn29585(m, a9, ba, bb, ah)
	a = m.M
	*D(p.Add(a, v(u(k))+16)) = bN
	*J(p.Add(a, v(u(k))+8)) = 0
	bd = Fn29574(m, k+16, k+8, ah)
	a = m.M
	bO = *D(p.Add(a, v(u(k))+16))
	m.G0 = k + ag
	if base.F64_gt(bO, d(0)) != 0 {
		goto F
	}
	ai = -1
G:
	if bd != 0 {
		goto H
	}
	aj = ai
I:
	be = *I(p.Add(a, v(u(l1))+8))
	bf = *I(p.Add(a, v(u(l1))+12))
	bg = i(*B(p.Add(a, v(u(l1))+32)))
	if bg != 0 {
		goto J
	}
	bh = *I(p.Add(a, v(u(l1))+12))
	Fn35446(m, l1, bh, l1+16)
	a = m.M
	bi = 1
	*B(p.Add(a, v(u(l1))+32)) = b(bi)
J:
	bj = *I(p.Add(a, v(u(l1))+16))
	bk = m.G0
	ak = 32
	l = bk - ak
	m.G0 = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 8))) = 4607182418800017408
	al = l + 24
	bP = Fn29585(m, be, bf, bj+-24, al)
	a = m.M
	*D(p.Add(a, v(u(l))+16)) = bP
	*J(p.Add(a, v(u(l))+8)) = 0
	bl = Fn29574(m, l+16, l+8, al)
	a = m.M
	bQ = *D(p.Add(a, v(u(l))+16))
	m.G0 = l + ak
	if base.F64_gt(bQ, d(0)) != 0 {
		goto K
	}
	am = -1
L:
	if bl != 0 {
		goto M
	}
	an = am
N:
	y = aj
	H = an
	K = af
O:
	w = c + 8
	if K != 0 {
		goto e
	}
	if y != H {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = 17179869188
b:
	br = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = br
	bs = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4))) = bs
	*I(p.Add(a, v(u(c))+4)) = 0
	r = c + 16
	L = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 32, 4)))
	if u(L+-1) < 2 {
		goto P
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 96, 4)))
	if 1 < u(bt+-1) {
		goto Q
	}
P:
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	*I(p.Add(a, v(u(r))+16)) = bu
Q:
	bv = base.B2i32(L != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 92, 1))) = b(bv)
	if L != 3 {
		goto R
	}
	*I(p.Add(a, v(u(r))+32)) = 4
R:
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 96, 4)))
	switch bw + -2 {
	case 0:
		goto S
	case 1:
		as = 4
		goto f
	default:
	}
T:
	bx = *I(p.Add(a, v(u(c))+48))
	at = 4
	by = *I(p.Add(a, v(u(c))+112))
	bz = base.B2i32(bx == at) & base.B2i32(by == at)
	*B(p.Add(a, v(u(c))+108)) = b(bz)
	goto t
r:
	ab = 4
	goto s
z:
	ao = 0
	bm = *I(p.Add(a, v(u(l1))+8))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bo = *I(p.Add(a, v(u(l0))+8))
	bp = m.G0
	ap = 32
	n = bp - ap
	m.G0 = n
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 8))) = 4607182418800017408
	aq = n + 24
	bR = Fn29585(m, bm, bn, bo, aq)
	a = m.M
	*D(p.Add(a, v(u(n))+16)) = bR
	*J(p.Add(a, v(u(n))+8)) = 0
	bq = Fn29574(m, n+16, n+8, aq)
	a = m.M
	bS = *D(p.Add(a, v(u(n))+16))
	m.G0 = n + ap
	if base.F64_gt(bS, d(0)) != 0 {
		goto U
	}
	ar = -1
V:
	if bq != 0 {
		goto W
	}
	G = ar
X:
	y = G
	H = ao
	K = G
	goto O
B:
	ae = 1
	goto C
D:
	af = 0
	goto E
F:
	ai = 1
	goto G
H:
	aj = 0
	goto I
K:
	am = 1
	goto L
M:
	an = 0
	goto N
U:
	ar = 1
	goto V
W:
	G = ao
	goto X
e:
	if H*y == -1 {
		goto Y
	}
	if K == -1 {
		goto Z
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = 8589934593
	goto b
Y:
	if y == -1 {
		goto aa
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = 8589934593
	goto b
Z:
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = 4294967298
	goto b
aa:
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = 4294967298
	goto b
f:
	*I(p.Add(a, v(u(r))+96)) = as
	goto T
S:
	as = 1
	goto f
u:
	ax = c + 207
	goto v
w:
	az = ay
	goto x
y:
	return 0
}
func Fn38220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var z, aA, c, x, P, aB, aC, aD, aE, t, e, aF, aG, q, Q, A i
	var C, g, f, aH, aI, aJ, aK, aL, aM, R, aN, aO, S, aP, aQ, T i
	var U, aR, aS, V, W, X, E, aT, Y, Z, aa, aU, aV, aW, aX, aY i
	var aZ, F, ab, a0, a1, a2, a3, a4, a5, a6, a7, ac, h, ad, a8, ae i
	var af, a9, ba, bb, bc, ag, k, ah, bd, ai, aj, be, bf, bg, bh, bi i
	var bj, bk, ak, l, al, bl, am, an, ao, bm, bn, bo, bp, ap, n, aq i
	var bq, ar, G, y, H, K, w, br, bs, r, L, bt, bu, bv, bw, as i
	var bx, at, by, bz, N, au, av, s, aw, ax, bA, ay, az, bB, o i
	var O, bC, bD, bE, bF, bG, bH, bI, bJ j
	var bK, bL, bM, bN, bO, bP, bQ, bR d
	z = 0
	aA = m.G0
	c = aA - 208
	m.G0 = c
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 32, 4)))
	if x == z {
		o = z
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 80, 1))))
	if aB != 1 {
		goto g
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aD = *I(p.Add(a, v(u(P))+56))
	if aC == aD {
		goto h
	}
g:
	aE = Fn29563(m, l0)
	a = m.M
	if base.B2i32(aE == 2) == 0 {
		o = z
		goto a
	}
h:
	t = 0
	e = c + 184
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	q = l3 + 32
	Q = Fn29563(m, l0)
	a = m.M
	A = base.B2i32(Q == 2)
	C = 0
	O = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = O
	*J(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 8))) = O
	*J(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 8))) = O
	g = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 192, 4)))
	f = *I(p.Add(a, v(u(q))+188))
	aH = *I(p.Add(a, v(u(q))+164))
	aI = *I(p.Add(a, v(u(q))+168))
	if aH|aI != 0 {
		goto i
	}
	aJ = *I(p.Add(a, u(q)))
	if aJ != 2 {
		goto j
	}
	*I(p.Add(a, u(e))) = 2
	aK = i(*B(p.Add(a, v(u(q))+153)))
	if aK != 0 {
		goto k
	}
	*I(p.Add(a, v(u(e))+4)) = 2
	aL = Fn29628(m, f, A)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = aL
	aM = Fn29628(m, g, C)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = aM
	R = l3 + 40
	aN = Fn29538(m, aF, R)
	a = m.M
	*B(p.Add(a, v(u(e))+8)) = b(aN)
	aO = Fn29538(m, aG, R)
	a = m.M
	S = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 23, 1))) = b(base.B2i32(g != S))
	*B(p.Add(a, v(u(e))+21)) = b(base.B2i32(f != S))
	*B(p.Add(a, v(u(e))+10)) = b(aO)
c:
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 185, 1))))
	aU = Fn29563(m, l0)
	a = m.M
	if base.B2i32(aU == 2) == 0 {
		o = t
		goto a
	}
	if x == 1 {
		goto l
	}
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 21, 1))))
	if aV != 1 {
		o = t
		goto a
	}
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 1))))
	if aW&1 == 0 {
		goto d
	}
	o = t
a:
	m.G0 = c + 208
	return o
i:
	X = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 10, 1))) = b(base.B2i32(g == X))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(f == X))
	E = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))) = b(base.B2i32(g == E))
	aT = base.B2i32(f == E)
	*B(p.Add(a, v(u(e))+9)) = b(aT)
	*I(p.Add(a, v(u(e))+4)) = 1
	if f == E {
		goto m
	}
	Y = 1
n:
	if Q == 2 {
		goto o
	}
	Z = 1
p:
	*I(p.Add(a, u(e))) = Z
	goto c
j:
	aR = Fn29628(m, f, A)
	a = m.M
	*I(p.Add(a, u(e))) = aR
	aS = Fn29628(m, g, C)
	a = m.M
	V = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 10, 1))) = b(base.B2i32(g == V))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(f == V))
	*I(p.Add(a, v(u(e))+4)) = aS
	W = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))) = b(base.B2i32(g == W))
	*B(p.Add(a, v(u(e))+9)) = b(base.B2i32(f == W))
	goto c
k:
	aP = Fn29628(m, g, C)
	a = m.M
	*I(p.Add(a, v(u(e))+4)) = aP
	aQ = Fn29628(m, f, A)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = 2
	*I(p.Add(a, v(u(e))+12)) = aQ
	T = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 1))) = b(base.B2i32(f != T))
	U = -1
	*B(p.Add(a, v(u(e))+21)) = b(base.B2i32(f != U))
	*B(p.Add(a, v(u(e))+11)) = b(base.B2i32(g != U))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(g != T))
	goto c
m:
	Y = 3
	goto n
o:
	Z = Y
	goto p
d:
	base.MemoryCopy(m, c+16, l2, i(168))
	aZ = *I(p.Add(a, u(q)))
	if u(aZ) < 2 {
		goto q
	}
	F = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 1))) = b(F)
	if aa&F != 0 {
		goto r
	}
	ab = F
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4))) = ab
t:
	N = base.B2i32(x != 1)
	au = l3 + N<<4
	bC = *J(p.Add(a, base.MemoryEA(m, v(u(au+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = bC
	av = 80
	s = l3 + N*56
	bD = *J(p.Add(a, base.MemoryEA(m, v(u(s+av)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+av)), 0, 8))) = bD
	aw = 88
	bE = *J(p.Add(a, base.MemoryEA(m, v(u(s+aw)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aw)), 0, 8))) = bE
	bF = *J(p.Add(a, base.MemoryEA(m, v(u(s+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = bF
	bG = *J(p.Add(a, base.MemoryEA(m, v(u(s+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = bG
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 4))) = 0
	*I(p.Add(a, v(u(c))+104)) = 2
	bH = *J(p.Add(a, base.MemoryEA(m, v(u(au)), 40, 8)))
	*J(p.Add(a, v(u(c))+16)) = bH
	bI = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 72, 8)))
	*J(p.Add(a, v(u(c))+72)) = bI
	bJ = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 96, 8)))
	*J(p.Add(a, v(u(c))+136)) = bJ
	if x != 1 {
		goto u
	}
	ax = c + 195
v:
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 1))))
	ay = 3
	*I(p.Add(a, v(u(c))+48)) = ay
	if bA&1 != 0 {
		goto w
	}
	az = 4
x:
	*I(p.Add(a, v(u(c))+32)) = az
	Fn38222(m, l4, c+16)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto y
	}
	o = N&aa ^ 1
	goto a
l:
	aX = i(*B(p.Add(a, v(u(e))+9)))
	if aX != 1 {
		o = t
		goto a
	}
	aY = i(*B(p.Add(a, v(u(e))+10)))
	if aY&1 != 0 {
		o = t
		goto a
	}
	goto d
q:
	a0 = i(*B(p.Add(a, v(u(e))+11)))
	if a0 != 1 {
		goto z
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if a2 != 0 {
		goto A
	}
	a3 = *I(p.Add(a, v(u(l1))+12))
	Fn35446(m, l1, a3, l1+16)
	a = m.M
	a4 = 1
	*B(p.Add(a, v(u(l1))+32)) = b(a4)
A:
	a5 = *I(p.Add(a, v(u(l1))+16))
	a6 = *I(p.Add(a, v(u(l0))+8))
	a7 = m.G0
	ac = 32
	h = a7 - ac
	m.G0 = h
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8))) = 4607182418800017408
	ad = h + 24
	bK = Fn29585(m, a1, a5+-24, a6, ad)
	a = m.M
	*D(p.Add(a, v(u(h))+16)) = bK
	*J(p.Add(a, v(u(h))+8)) = 0
	a8 = Fn29574(m, h+16, h+8, ad)
	a = m.M
	bL = *D(p.Add(a, v(u(h))+16))
	m.G0 = h + ac
	if base.F64_gt(bL, d(0)) != 0 {
		goto B
	}
	ae = -1
C:
	if a8 != 0 {
		goto D
	}
	af = ae
E:
	a9 = *I(p.Add(a, v(u(l1))+8))
	ba = *I(p.Add(a, v(u(l1))+12))
	bb = *I(p.Add(a, v(u(l0))+8))
	bc = m.G0
	ag = 32
	k = bc - ag
	m.G0 = k
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 8))) = 4607182418800017408
	ah = k + 24
	bM = Fn29585(m, a9, ba, bb, ah)
	a = m.M
	*D(p.Add(a, v(u(k))+16)) = bM
	*J(p.Add(a, v(u(k))+8)) = 0
	bd = Fn29574(m, k+16, k+8, ah)
	a = m.M
	bN = *D(p.Add(a, v(u(k))+16))
	m.G0 = k + ag
	if base.F64_gt(bN, d(0)) != 0 {
		goto F
	}
	ai = -1
G:
	if bd != 0 {
		goto H
	}
	aj = ai
I:
	be = *I(p.Add(a, v(u(l1))+8))
	bf = *I(p.Add(a, v(u(l1))+12))
	bg = i(*B(p.Add(a, v(u(l1))+32)))
	if bg != 0 {
		goto J
	}
	bh = *I(p.Add(a, v(u(l1))+12))
	Fn35446(m, l1, bh, l1+16)
	a = m.M
	bi = 1
	*B(p.Add(a, v(u(l1))+32)) = b(bi)
J:
	bj = *I(p.Add(a, v(u(l1))+16))
	bk = m.G0
	ak = 32
	l = bk - ak
	m.G0 = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 8))) = 4607182418800017408
	al = l + 24
	bO = Fn29585(m, be, bf, bj+-24, al)
	a = m.M
	*D(p.Add(a, v(u(l))+16)) = bO
	*J(p.Add(a, v(u(l))+8)) = 0
	bl = Fn29574(m, l+16, l+8, al)
	a = m.M
	bP = *D(p.Add(a, v(u(l))+16))
	m.G0 = l + ak
	if base.F64_gt(bP, d(0)) != 0 {
		goto K
	}
	am = -1
L:
	if bl != 0 {
		goto M
	}
	an = am
N:
	y = aj
	H = an
	K = af
O:
	w = c + 8
	if K != 0 {
		goto e
	}
	if y != H {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = 17179869188
b:
	br = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = br
	bs = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4))) = bs
	*I(p.Add(a, v(u(c))+4)) = 0
	r = c + 16
	L = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 32, 4)))
	if u(L+-1) < 2 {
		goto P
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 96, 4)))
	if 1 < u(bt+-1) {
		goto Q
	}
P:
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	*I(p.Add(a, v(u(r))+16)) = bu
Q:
	bv = base.B2i32(L != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 92, 1))) = b(bv)
	if L != 3 {
		goto R
	}
	*I(p.Add(a, v(u(r))+32)) = 4
R:
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 96, 4)))
	switch bw + -2 {
	case 0:
		goto S
	case 1:
		as = 4
		goto f
	default:
	}
T:
	bx = *I(p.Add(a, v(u(c))+48))
	at = 4
	by = *I(p.Add(a, v(u(c))+112))
	bz = base.B2i32(bx == at) & base.B2i32(by == at)
	*B(p.Add(a, v(u(c))+108)) = b(bz)
	goto t
r:
	ab = 4
	goto s
z:
	ao = 0
	bm = *I(p.Add(a, v(u(l1))+8))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bo = *I(p.Add(a, v(u(l0))+8))
	bp = m.G0
	ap = 32
	n = bp - ap
	m.G0 = n
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 8))) = 4607182418800017408
	aq = n + 24
	bQ = Fn29585(m, bm, bn, bo, aq)
	a = m.M
	*D(p.Add(a, v(u(n))+16)) = bQ
	*J(p.Add(a, v(u(n))+8)) = 0
	bq = Fn29574(m, n+16, n+8, aq)
	a = m.M
	bR = *D(p.Add(a, v(u(n))+16))
	m.G0 = n + ap
	if base.F64_gt(bR, d(0)) != 0 {
		goto U
	}
	ar = -1
V:
	if bq != 0 {
		goto W
	}
	G = ar
X:
	y = G
	H = ao
	K = G
	goto O
B:
	ae = 1
	goto C
D:
	af = 0
	goto E
F:
	ai = 1
	goto G
H:
	aj = 0
	goto I
K:
	am = 1
	goto L
M:
	an = 0
	goto N
U:
	ar = 1
	goto V
W:
	G = ao
	goto X
e:
	if H*y == -1 {
		goto Y
	}
	if K == -1 {
		goto Z
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = 8589934593
	goto b
Y:
	if y == -1 {
		goto aa
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = 8589934593
	goto b
Z:
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = 4294967298
	goto b
aa:
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = 4294967298
	goto b
f:
	*I(p.Add(a, v(u(r))+96)) = as
	goto T
S:
	as = 1
	goto f
u:
	ax = c + 207
	goto v
w:
	az = ay
	goto x
y:
	return 0
}
func Fn38685(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var z, aA, c, x, P, aB, aC, aD, aE, t, e, aF, aG, q, Q, A i
	var C, g, f, aH, aI, aJ, aK, aL, aM, R, aN, aO, S, aP, aQ, T i
	var U, aR, aS, V, W, X, E, aT, Y, Z, aa, aU, aV, aW, aX, aY i
	var aZ, F, ab, a0, a1, a2, a3, a4, a5, a6, a7, ac, h, ad, a8, ae i
	var af, a9, ba, bb, bc, ag, k, ah, bd, ai, aj, be, bf, bg, bh, bi i
	var bj, bk, ak, l, al, bl, am, an, ao, bm, bn, bo, bp, ap, n, aq i
	var bq, ar, G, y, H, K, w, br, bs, r, L, bt, bu, bv, bw, as i
	var bx, at, by, bz, N, au, av, s, aw, ax, bA, ay, az, bB, bC, o i
	var O, bD, bE, bF, bG, bH, bI, bJ, bK j
	var bL, bM, bN, bO, bP, bQ, bR, bS d
	_ = bB
	z = 0
	aA = m.G0
	c = aA - 208
	m.G0 = c
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 32, 4)))
	if x == z {
		o = z
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 80, 1))))
	if aB != 1 {
		goto g
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aD = *I(p.Add(a, v(u(P))+56))
	if aC == aD {
		goto h
	}
g:
	aE = Fn29563(m, l0)
	a = m.M
	if base.B2i32(aE == 2) == 0 {
		o = z
		goto a
	}
h:
	t = 0
	e = c + 184
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	q = l3 + 32
	Q = Fn29563(m, l0)
	a = m.M
	A = base.B2i32(Q == 2)
	C = 0
	O = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = O
	*J(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 8))) = O
	*J(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 8))) = O
	g = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 192, 4)))
	f = *I(p.Add(a, v(u(q))+188))
	aH = *I(p.Add(a, v(u(q))+164))
	aI = *I(p.Add(a, v(u(q))+168))
	if aH|aI != 0 {
		goto i
	}
	aJ = *I(p.Add(a, u(q)))
	if aJ != 2 {
		goto j
	}
	*I(p.Add(a, u(e))) = 2
	aK = i(*B(p.Add(a, v(u(q))+153)))
	if aK != 0 {
		goto k
	}
	*I(p.Add(a, v(u(e))+4)) = 2
	aL = Fn29628(m, f, A)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = aL
	aM = Fn29628(m, g, C)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = aM
	R = l3 + 40
	aN = Fn29538(m, aF, R)
	a = m.M
	*B(p.Add(a, v(u(e))+8)) = b(aN)
	aO = Fn29538(m, aG, R)
	a = m.M
	S = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 23, 1))) = b(base.B2i32(g != S))
	*B(p.Add(a, v(u(e))+21)) = b(base.B2i32(f != S))
	*B(p.Add(a, v(u(e))+10)) = b(aO)
c:
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 185, 1))))
	aU = Fn29563(m, l0)
	a = m.M
	if base.B2i32(aU == 2) == 0 {
		o = t
		goto a
	}
	if x == 1 {
		goto l
	}
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 21, 1))))
	if aV != 1 {
		o = t
		goto a
	}
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 1))))
	if aW&1 == 0 {
		goto d
	}
	o = t
a:
	m.G0 = c + 208
	return o
i:
	X = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 10, 1))) = b(base.B2i32(g == X))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(f == X))
	E = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))) = b(base.B2i32(g == E))
	aT = base.B2i32(f == E)
	*B(p.Add(a, v(u(e))+9)) = b(aT)
	*I(p.Add(a, v(u(e))+4)) = 1
	if f == E {
		goto m
	}
	Y = 1
n:
	if Q == 2 {
		goto o
	}
	Z = 1
p:
	*I(p.Add(a, u(e))) = Z
	goto c
j:
	aR = Fn29628(m, f, A)
	a = m.M
	*I(p.Add(a, u(e))) = aR
	aS = Fn29628(m, g, C)
	a = m.M
	V = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 10, 1))) = b(base.B2i32(g == V))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(f == V))
	*I(p.Add(a, v(u(e))+4)) = aS
	W = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))) = b(base.B2i32(g == W))
	*B(p.Add(a, v(u(e))+9)) = b(base.B2i32(f == W))
	goto c
k:
	aP = Fn29628(m, g, C)
	a = m.M
	*I(p.Add(a, v(u(e))+4)) = aP
	aQ = Fn29628(m, f, A)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = 2
	*I(p.Add(a, v(u(e))+12)) = aQ
	T = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 1))) = b(base.B2i32(f != T))
	U = -1
	*B(p.Add(a, v(u(e))+21)) = b(base.B2i32(f != U))
	*B(p.Add(a, v(u(e))+11)) = b(base.B2i32(g != U))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(g != T))
	goto c
m:
	Y = 3
	goto n
o:
	Z = Y
	goto p
d:
	base.MemoryCopy(m, c+16, l2, i(168))
	aZ = *I(p.Add(a, u(q)))
	if u(aZ) < 2 {
		goto q
	}
	F = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 1))) = b(F)
	if aa&F != 0 {
		goto r
	}
	ab = F
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4))) = ab
t:
	N = base.B2i32(x != 1)
	au = l3 + N<<4
	bD = *J(p.Add(a, base.MemoryEA(m, v(u(au+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = bD
	av = 80
	s = l3 + N*56
	bE = *J(p.Add(a, base.MemoryEA(m, v(u(s+av)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+av)), 0, 8))) = bE
	aw = 88
	bF = *J(p.Add(a, base.MemoryEA(m, v(u(s+aw)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aw)), 0, 8))) = bF
	bG = *J(p.Add(a, base.MemoryEA(m, v(u(s+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = bG
	bH = *J(p.Add(a, base.MemoryEA(m, v(u(s+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = bH
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 4))) = 0
	*I(p.Add(a, v(u(c))+104)) = 2
	bI = *J(p.Add(a, base.MemoryEA(m, v(u(au)), 40, 8)))
	*J(p.Add(a, v(u(c))+16)) = bI
	bJ = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 72, 8)))
	*J(p.Add(a, v(u(c))+72)) = bJ
	bK = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 96, 8)))
	*J(p.Add(a, v(u(c))+136)) = bK
	if x != 1 {
		goto u
	}
	ax = c + 195
v:
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 1))))
	ay = 3
	*I(p.Add(a, v(u(c))+48)) = ay
	if bA&1 != 0 {
		goto w
	}
	az = 4
x:
	*I(p.Add(a, v(u(c))+32)) = az
	bB = Fn38688(m, l5, c+16)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto y
	}
	o = N&aa ^ 1
	goto a
l:
	aX = i(*B(p.Add(a, v(u(e))+9)))
	if aX != 1 {
		o = t
		goto a
	}
	aY = i(*B(p.Add(a, v(u(e))+10)))
	if aY&1 != 0 {
		o = t
		goto a
	}
	goto d
q:
	a0 = i(*B(p.Add(a, v(u(e))+11)))
	if a0 != 1 {
		goto z
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if a2 != 0 {
		goto A
	}
	a3 = *I(p.Add(a, v(u(l1))+12))
	Fn35446(m, l1, a3, l1+16)
	a = m.M
	a4 = 1
	*B(p.Add(a, v(u(l1))+32)) = b(a4)
A:
	a5 = *I(p.Add(a, v(u(l1))+16))
	a6 = *I(p.Add(a, v(u(l0))+8))
	a7 = m.G0
	ac = 32
	h = a7 - ac
	m.G0 = h
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8))) = 4607182418800017408
	ad = h + 24
	bL = Fn29585(m, a1, a5+-24, a6, ad)
	a = m.M
	*D(p.Add(a, v(u(h))+16)) = bL
	*J(p.Add(a, v(u(h))+8)) = 0
	a8 = Fn29574(m, h+16, h+8, ad)
	a = m.M
	bM = *D(p.Add(a, v(u(h))+16))
	m.G0 = h + ac
	if base.F64_gt(bM, d(0)) != 0 {
		goto B
	}
	ae = -1
C:
	if a8 != 0 {
		goto D
	}
	af = ae
E:
	a9 = *I(p.Add(a, v(u(l1))+8))
	ba = *I(p.Add(a, v(u(l1))+12))
	bb = *I(p.Add(a, v(u(l0))+8))
	bc = m.G0
	ag = 32
	k = bc - ag
	m.G0 = k
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 8))) = 4607182418800017408
	ah = k + 24
	bN = Fn29585(m, a9, ba, bb, ah)
	a = m.M
	*D(p.Add(a, v(u(k))+16)) = bN
	*J(p.Add(a, v(u(k))+8)) = 0
	bd = Fn29574(m, k+16, k+8, ah)
	a = m.M
	bO = *D(p.Add(a, v(u(k))+16))
	m.G0 = k + ag
	if base.F64_gt(bO, d(0)) != 0 {
		goto F
	}
	ai = -1
G:
	if bd != 0 {
		goto H
	}
	aj = ai
I:
	be = *I(p.Add(a, v(u(l1))+8))
	bf = *I(p.Add(a, v(u(l1))+12))
	bg = i(*B(p.Add(a, v(u(l1))+32)))
	if bg != 0 {
		goto J
	}
	bh = *I(p.Add(a, v(u(l1))+12))
	Fn35446(m, l1, bh, l1+16)
	a = m.M
	bi = 1
	*B(p.Add(a, v(u(l1))+32)) = b(bi)
J:
	bj = *I(p.Add(a, v(u(l1))+16))
	bk = m.G0
	ak = 32
	l = bk - ak
	m.G0 = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 8))) = 4607182418800017408
	al = l + 24
	bP = Fn29585(m, be, bf, bj+-24, al)
	a = m.M
	*D(p.Add(a, v(u(l))+16)) = bP
	*J(p.Add(a, v(u(l))+8)) = 0
	bl = Fn29574(m, l+16, l+8, al)
	a = m.M
	bQ = *D(p.Add(a, v(u(l))+16))
	m.G0 = l + ak
	if base.F64_gt(bQ, d(0)) != 0 {
		goto K
	}
	am = -1
L:
	if bl != 0 {
		goto M
	}
	an = am
N:
	y = aj
	H = an
	K = af
O:
	w = c + 8
	if K != 0 {
		goto e
	}
	if y != H {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = 17179869188
b:
	br = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = br
	bs = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4))) = bs
	*I(p.Add(a, v(u(c))+4)) = 0
	r = c + 16
	L = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 32, 4)))
	if u(L+-1) < 2 {
		goto P
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 96, 4)))
	if 1 < u(bt+-1) {
		goto Q
	}
P:
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	*I(p.Add(a, v(u(r))+16)) = bu
Q:
	bv = base.B2i32(L != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 92, 1))) = b(bv)
	if L != 3 {
		goto R
	}
	*I(p.Add(a, v(u(r))+32)) = 4
R:
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 96, 4)))
	switch bw + -2 {
	case 0:
		goto S
	case 1:
		as = 4
		goto f
	default:
	}
T:
	bx = *I(p.Add(a, v(u(c))+48))
	at = 4
	by = *I(p.Add(a, v(u(c))+112))
	bz = base.B2i32(bx == at) & base.B2i32(by == at)
	*B(p.Add(a, v(u(c))+108)) = b(bz)
	goto t
r:
	ab = 4
	goto s
z:
	ao = 0
	bm = *I(p.Add(a, v(u(l1))+8))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bo = *I(p.Add(a, v(u(l0))+8))
	bp = m.G0
	ap = 32
	n = bp - ap
	m.G0 = n
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 8))) = 4607182418800017408
	aq = n + 24
	bR = Fn29585(m, bm, bn, bo, aq)
	a = m.M
	*D(p.Add(a, v(u(n))+16)) = bR
	*J(p.Add(a, v(u(n))+8)) = 0
	bq = Fn29574(m, n+16, n+8, aq)
	a = m.M
	bS = *D(p.Add(a, v(u(n))+16))
	m.G0 = n + ap
	if base.F64_gt(bS, d(0)) != 0 {
		goto U
	}
	ar = -1
V:
	if bq != 0 {
		goto W
	}
	G = ar
X:
	y = G
	H = ao
	K = G
	goto O
B:
	ae = 1
	goto C
D:
	af = 0
	goto E
F:
	ai = 1
	goto G
H:
	aj = 0
	goto I
K:
	am = 1
	goto L
M:
	an = 0
	goto N
U:
	ar = 1
	goto V
W:
	G = ao
	goto X
e:
	if H*y == -1 {
		goto Y
	}
	if K == -1 {
		goto Z
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = 8589934593
	goto b
Y:
	if y == -1 {
		goto aa
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = 8589934593
	goto b
Z:
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = 4294967298
	goto b
aa:
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = 4294967298
	goto b
f:
	*I(p.Add(a, v(u(r))+96)) = as
	goto T
S:
	as = 1
	goto f
u:
	ax = c + 207
	goto v
w:
	az = ay
	goto x
y:
	return 0
}
func Fn38804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var z, az, c, x, P, aA, aB, aC, aD, t, e, aE, aF, q, Q, A i
	var C, g, f, aG, aH, aI, aJ, aK, aL, R, aM, aN, S, aO, aP, T i
	var U, aQ, aR, V, W, X, E, aS, Y, Z, aa, aT, aU, aV, aW, aX i
	var aY, F, ab, aZ, a0, a1, a2, a3, a4, a5, a6, ac, h, ad, a7, ae i
	var af, a8, a9, ba, bb, ag, k, ah, bc, ai, aj, bd, be, bf, bg, bh i
	var bi, bj, ak, l, al, bk, am, an, ao, bl, bm, bn, bo, ap, n, aq i
	var bp, ar, G, y, H, K, w, bq, br, r, L, bs, bt, bu, bv, as i
	var bw, at, bx, by, N, au, av, s, aw, bz, ax, ay, bA, bB, o i
	var O, bC, bD, bE, bF, bG, bH, bI, bJ j
	var bK, bL, bM, bN, bO, bP, bQ, bR d
	_ = bA
	z = 0
	az = m.G0
	c = az - 208
	m.G0 = c
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 32, 4)))
	if x == z {
		o = z
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 80, 1))))
	if aA != 1 {
		goto g
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aC = *I(p.Add(a, v(u(P))+56))
	if aB == aC {
		goto h
	}
g:
	aD = Fn29563(m, l0)
	a = m.M
	if base.B2i32(aD == 2) == 0 {
		o = z
		goto a
	}
h:
	t = 0
	e = c + 184
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	q = l3 + 32
	Q = Fn29563(m, l0)
	a = m.M
	A = base.B2i32(Q == 2)
	C = 0
	O = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = O
	*J(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 8))) = O
	*J(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 8))) = O
	g = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 192, 4)))
	f = *I(p.Add(a, v(u(q))+188))
	aG = *I(p.Add(a, v(u(q))+164))
	aH = *I(p.Add(a, v(u(q))+168))
	if aG|aH != 0 {
		goto i
	}
	aI = *I(p.Add(a, u(q)))
	if aI != 2 {
		goto j
	}
	*I(p.Add(a, u(e))) = 2
	aJ = i(*B(p.Add(a, v(u(q))+153)))
	if aJ != 0 {
		goto k
	}
	*I(p.Add(a, v(u(e))+4)) = 2
	aK = Fn29628(m, f, A)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = aK
	aL = Fn29628(m, g, C)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = aL
	R = l3 + 40
	aM = Fn29538(m, aE, R)
	a = m.M
	*B(p.Add(a, v(u(e))+8)) = b(aM)
	aN = Fn29538(m, aF, R)
	a = m.M
	S = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 23, 1))) = b(base.B2i32(g != S))
	*B(p.Add(a, v(u(e))+21)) = b(base.B2i32(f != S))
	*B(p.Add(a, v(u(e))+10)) = b(aN)
c:
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 185, 1))))
	aT = Fn29563(m, l0)
	a = m.M
	if base.B2i32(aT == 2) == 0 {
		o = t
		goto a
	}
	if x == 1 {
		goto l
	}
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 21, 1))))
	if aU != 1 {
		o = t
		goto a
	}
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 1))))
	if aV&1 == 0 {
		goto d
	}
	o = t
a:
	m.G0 = c + 208
	return o
i:
	X = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 10, 1))) = b(base.B2i32(g == X))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(f == X))
	E = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))) = b(base.B2i32(g == E))
	aS = base.B2i32(f == E)
	*B(p.Add(a, v(u(e))+9)) = b(aS)
	*I(p.Add(a, v(u(e))+4)) = 1
	if f == E {
		goto m
	}
	Y = 1
n:
	if Q == 2 {
		goto o
	}
	Z = 1
p:
	*I(p.Add(a, u(e))) = Z
	goto c
j:
	aQ = Fn29628(m, f, A)
	a = m.M
	*I(p.Add(a, u(e))) = aQ
	aR = Fn29628(m, g, C)
	a = m.M
	V = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 10, 1))) = b(base.B2i32(g == V))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(f == V))
	*I(p.Add(a, v(u(e))+4)) = aR
	W = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))) = b(base.B2i32(g == W))
	*B(p.Add(a, v(u(e))+9)) = b(base.B2i32(f == W))
	goto c
k:
	aO = Fn29628(m, g, C)
	a = m.M
	*I(p.Add(a, v(u(e))+4)) = aO
	aP = Fn29628(m, f, A)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = 2
	*I(p.Add(a, v(u(e))+12)) = aP
	T = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 1))) = b(base.B2i32(f != T))
	U = -1
	*B(p.Add(a, v(u(e))+21)) = b(base.B2i32(f != U))
	*B(p.Add(a, v(u(e))+11)) = b(base.B2i32(g != U))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(g != T))
	goto c
m:
	Y = 3
	goto n
o:
	Z = Y
	goto p
d:
	base.MemoryCopy(m, c+24, l2, i(160))
	aY = *I(p.Add(a, u(q)))
	if u(aY) < 2 {
		goto q
	}
	F = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 1))) = b(F)
	if aa&F != 0 {
		goto r
	}
	ab = F
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4))) = ab
t:
	N = base.B2i32(x != 1)
	au = l3 + N<<4
	bC = *J(p.Add(a, base.MemoryEA(m, v(u(au+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = bC
	av = 88
	s = l3 + N*56
	bD = *J(p.Add(a, base.MemoryEA(m, v(u(s+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+av)), 0, 8))) = bD
	bE = *J(p.Add(a, base.MemoryEA(m, v(u(s+av)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = bE
	bF = *J(p.Add(a, base.MemoryEA(m, v(u(s+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = bF
	bG = *J(p.Add(a, base.MemoryEA(m, v(u(s+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = bG
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 4))) = 0
	*I(p.Add(a, v(u(c))+112)) = 2
	bH = *J(p.Add(a, base.MemoryEA(m, v(u(au)), 40, 8)))
	*J(p.Add(a, v(u(c))+24)) = bH
	bI = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 72, 8)))
	*J(p.Add(a, v(u(c))+80)) = bI
	bJ = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 96, 8)))
	*J(p.Add(a, v(u(c))+144)) = bJ
	if x != 1 {
		goto u
	}
	aw = c + 195
v:
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 1))))
	ax = 3
	*I(p.Add(a, v(u(c))+56)) = ax
	if bz&1 != 0 {
		goto w
	}
	ay = 4
x:
	*I(p.Add(a, v(u(c))+40)) = ay
	bA = Fn29517(m, l5, c+24)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto y
	}
	o = N&aa ^ 1
	goto a
l:
	aW = i(*B(p.Add(a, v(u(e))+9)))
	if aW != 1 {
		o = t
		goto a
	}
	aX = i(*B(p.Add(a, v(u(e))+10)))
	if aX&1 != 0 {
		o = t
		goto a
	}
	goto d
q:
	aZ = i(*B(p.Add(a, v(u(e))+11)))
	if aZ != 1 {
		goto z
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if a1 != 0 {
		goto A
	}
	a2 = *I(p.Add(a, v(u(l1))+12))
	Fn35446(m, l1, a2, l1+16)
	a = m.M
	a3 = 1
	*B(p.Add(a, v(u(l1))+32)) = b(a3)
A:
	a4 = *I(p.Add(a, v(u(l1))+16))
	a5 = *I(p.Add(a, v(u(l0))+8))
	a6 = m.G0
	ac = 32
	h = a6 - ac
	m.G0 = h
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8))) = 4607182418800017408
	ad = h + 24
	bK = Fn29585(m, a0, a4+-24, a5, ad)
	a = m.M
	*D(p.Add(a, v(u(h))+16)) = bK
	*J(p.Add(a, v(u(h))+8)) = 0
	a7 = Fn29574(m, h+16, h+8, ad)
	a = m.M
	bL = *D(p.Add(a, v(u(h))+16))
	m.G0 = h + ac
	if base.F64_gt(bL, d(0)) != 0 {
		goto B
	}
	ae = -1
C:
	if a7 != 0 {
		goto D
	}
	af = ae
E:
	a8 = *I(p.Add(a, v(u(l1))+8))
	a9 = *I(p.Add(a, v(u(l1))+12))
	ba = *I(p.Add(a, v(u(l0))+8))
	bb = m.G0
	ag = 32
	k = bb - ag
	m.G0 = k
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 8))) = 4607182418800017408
	ah = k + 24
	bM = Fn29585(m, a8, a9, ba, ah)
	a = m.M
	*D(p.Add(a, v(u(k))+16)) = bM
	*J(p.Add(a, v(u(k))+8)) = 0
	bc = Fn29574(m, k+16, k+8, ah)
	a = m.M
	bN = *D(p.Add(a, v(u(k))+16))
	m.G0 = k + ag
	if base.F64_gt(bN, d(0)) != 0 {
		goto F
	}
	ai = -1
G:
	if bc != 0 {
		goto H
	}
	aj = ai
I:
	bd = *I(p.Add(a, v(u(l1))+8))
	be = *I(p.Add(a, v(u(l1))+12))
	bf = i(*B(p.Add(a, v(u(l1))+32)))
	if bf != 0 {
		goto J
	}
	bg = *I(p.Add(a, v(u(l1))+12))
	Fn35446(m, l1, bg, l1+16)
	a = m.M
	bh = 1
	*B(p.Add(a, v(u(l1))+32)) = b(bh)
J:
	bi = *I(p.Add(a, v(u(l1))+16))
	bj = m.G0
	ak = 32
	l = bj - ak
	m.G0 = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 8))) = 4607182418800017408
	al = l + 24
	bO = Fn29585(m, bd, be, bi+-24, al)
	a = m.M
	*D(p.Add(a, v(u(l))+16)) = bO
	*J(p.Add(a, v(u(l))+8)) = 0
	bk = Fn29574(m, l+16, l+8, al)
	a = m.M
	bP = *D(p.Add(a, v(u(l))+16))
	m.G0 = l + ak
	if base.F64_gt(bP, d(0)) != 0 {
		goto K
	}
	am = -1
L:
	if bk != 0 {
		goto M
	}
	an = am
N:
	y = aj
	H = an
	K = af
O:
	w = c + 16
	if K != 0 {
		goto e
	}
	if y != H {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = 17179869188
b:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = bq
	br = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4))) = br
	*I(p.Add(a, v(u(c))+12)) = 0
	r = c + 24
	L = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 32, 4)))
	if u(L+-1) < 2 {
		goto P
	}
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 96, 4)))
	if 1 < u(bs+-1) {
		goto Q
	}
P:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	*I(p.Add(a, v(u(r))+16)) = bt
Q:
	bu = base.B2i32(L != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 92, 1))) = b(bu)
	if L != 3 {
		goto R
	}
	*I(p.Add(a, v(u(r))+32)) = 4
R:
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 96, 4)))
	switch bv + -2 {
	case 0:
		goto S
	case 1:
		as = 4
		goto f
	default:
	}
T:
	bw = *I(p.Add(a, v(u(c))+56))
	at = 4
	bx = *I(p.Add(a, v(u(c))+120))
	by = base.B2i32(bw == at) & base.B2i32(bx == at)
	*B(p.Add(a, v(u(c))+116)) = b(by)
	goto t
r:
	ab = 4
	goto s
z:
	ao = 0
	bl = *I(p.Add(a, v(u(l1))+8))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bn = *I(p.Add(a, v(u(l0))+8))
	bo = m.G0
	ap = 32
	n = bo - ap
	m.G0 = n
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 8))) = 4607182418800017408
	aq = n + 24
	bQ = Fn29585(m, bl, bm, bn, aq)
	a = m.M
	*D(p.Add(a, v(u(n))+16)) = bQ
	*J(p.Add(a, v(u(n))+8)) = 0
	bp = Fn29574(m, n+16, n+8, aq)
	a = m.M
	bR = *D(p.Add(a, v(u(n))+16))
	m.G0 = n + ap
	if base.F64_gt(bR, d(0)) != 0 {
		goto U
	}
	ar = -1
V:
	if bp != 0 {
		goto W
	}
	G = ar
X:
	y = G
	H = ao
	K = G
	goto O
B:
	ae = 1
	goto C
D:
	af = 0
	goto E
F:
	ai = 1
	goto G
H:
	aj = 0
	goto I
K:
	am = 1
	goto L
M:
	an = 0
	goto N
U:
	ar = 1
	goto V
W:
	G = ao
	goto X
e:
	if H*y == -1 {
		goto Y
	}
	if K == -1 {
		goto Z
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = 8589934593
	goto b
Y:
	if y == -1 {
		goto aa
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = 8589934593
	goto b
Z:
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = 4294967298
	goto b
aa:
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = 4294967298
	goto b
f:
	*I(p.Add(a, v(u(r))+96)) = as
	goto T
S:
	as = 1
	goto f
u:
	aw = c + 207
	goto v
w:
	ay = ax
	goto x
y:
	return 0
}
func Fn40400(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var w, V, W, X, Y, Z, x, aa, ab, g d
	var ac, c, y, z, h, ad, ae, k, q, af, ag, A, C, E, l, r i
	var ah, F, ai, aj, n, s, ak, o, G, al, H, K, L, am, N, an i
	var O, e, P, Q, R, S, ao, T, t, ap, aq, ar, as, at, au, av i
	var f, aw, ax, ay, az, aA, aB, U, aC, aD, aE j
	_, _, _ = ak, as, au
	w = d(0)
	ac = m.G0
	c = ac - 240
	m.G0 = c
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if y == z {
		g = w
		goto b
	}
	h = y
f:
	if h == z {
		goto g
	}
	ad = Fn40742(m, h, l1, l2)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		h = h + 24
		goto f
	}
	g = w
b:
	m.G0 = c + 240
	return g
g:
	k = *I(p.Add(a, v(u(l0))+4))
	q = *I(p.Add(a, v(u(l0))+8))
	if k == q {
		goto c
	}
	if k+24 != q {
		goto c
	}
	V = Fn40389(m, k, l1, l2)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		g = V
		goto b
	}
a:
	return d(0)
c:
	Fn40408(m, c+120, l1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	A = c + 40
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = f
	C = c + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 8))) = f
	*J(p.Add(a, v(u(c))+19)) = f
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	aw = *J(p.Add(a, u(A)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+77)), 0, 8))) = aw
	ax = *J(p.Add(a, u(C)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+93)), 0, 8))) = ax
	l = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 1))) = b(l)
	*I(p.Add(a, v(u(c))+64)) = l
	*B(p.Add(a, v(u(c))+60)) = b(l)
	*I(p.Add(a, v(u(c))+56)) = l
	*I(p.Add(a, v(u(c))+52)) = E
	*I(p.Add(a, v(u(c))+48)) = E
	ay = *J(p.Add(a, v(u(c))+32))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 69, 8))) = ay
	az = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 85, 8))) = az
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 232, 8))) = f
	*J(p.Add(a, v(u(c))+8)) = f
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = aA
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, v(u(c))+176)) = aB
	r = Fn40885(m, c+200, k, q, c+176)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	U = 9221120237041090560
	*J(p.Add(a, v(u(c))+192)) = U
	*J(p.Add(a, v(u(c))+184)) = U
	*I(p.Add(a, v(u(c))+176)) = 10841392
	F = 1
h:
	ai = Fn40749(m, c+120, c+48)
	a = m.M
	if ai^1 == 0 {
		goto d
	}
	aj = *I(p.Add(a, v(u(c))+168))
	n = *I(p.Add(a, v(u(c))+128))
	s = *I(p.Add(a, v(u(c))+136))
	ak = base.B2i32(n == s)
	if n == s {
		goto i
	}
	o = n
j:
	*I(p.Add(a, v(u(c))+108)) = o
	if n == s {
		goto k
	}
	G = c + 132
l:
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	H = 1
	*I(p.Add(a, v(u(c))+116)) = H
	if al&H != 0 {
		goto m
	}
	K = 24
n:
	L = o + K
	*I(p.Add(a, v(u(c))+112)) = L
	Fn40886(m, r, c+108, c+176)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto e
	}
	*I(p.Add(a, v(u(c))+112)) = L
	*I(p.Add(a, v(u(c))+108)) = o
	N = c + 108
	an = m.G0
	O = 64
	e = an - O
	m.G0 = e
	P = 10841392
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4))) = P
	*I(p.Add(a, v(u(e))+16)) = P
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	W = *D(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 8)))
	*D(p.Add(a, v(u(e))+24)) = W
	X = *D(p.Add(a, base.MemoryEA(m, v(u(Q)), 16, 8)))
	*D(p.Add(a, v(u(e))+32)) = X
	R = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8))) = Y
	Z = *D(p.Add(a, base.MemoryEA(m, v(u(R)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 8))) = Z
	S = 8
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(l2+S)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+S)), 0, 8))) = aC
	aD = *J(p.Add(a, u(l2)))
	*J(p.Add(a, u(e))) = aD
	x = Fn40730(m, e, c+176, e+16, e+40)
	a = m.M
	m.G0 = e + O
	aa = *D(p.Add(a, v(u(c))+8))
	if (F|base.F64_lt(x, aa))&1 == 0 {
		goto o
	}
	*D(p.Add(a, v(u(c))+8)) = x
	ao = m.G0
	T = 16
	t = ao - T
	m.G0 = t
	ap = Fn29441(m, c+8, c+232, t+15)
	a = m.M
	m.G0 = t + T
	if ap != 0 {
		goto d
	}
o:
	Fn40747(m, c+120)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto e
	}
	F = 0
	goto h
d:
	au = Fn40888(m, r)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	ab = *D(p.Add(a, v(u(c))+8))
	g = ab
	goto b
e:
	ar = i(m.ExcTag)
	aE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	as = Fn40888(m, r)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	{
		m.ExcTag = u(ar)
		m.ExcVals[0] = v(aE)
		m.ExcPending = 1
	}
	goto a
i:
	o = aj
	goto j
k:
	G = c + 172
	goto l
m:
	K = 0
	goto n
}
func Fn40455(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var ao, c, g, k, ap, aq, y, z, h, A, l, ar, C, E, n, o i
	var as, F, at, G, au, H, av, K, L, aw, N, e, O, P, Q, q i
	var r, ax, ay, az, R, s, aA, S, T, aB, aC, aD, aE, U, V, aF i
	var aG, W, t, X, Y, aH, Z, f, aa, ab, ac i
	var aI, ad, w, x, aJ, aK, aL, aM, ae, aN, af, ag, ah, ai, aj, ak d
	var aO, aP, aQ, aR, aS, al d
	var aT, aU, am, an, aV j
	_, _ = aD, aF
	ao = m.G0
	c = ao - 144
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if g == k {
		goto b
	}
	if g+24 != k {
		goto b
	}
	aI = Fn40370(m, g, l1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	al = aI
e:
	m.G0 = c + 144
	return al
b:
	Fn32263(m, c, l1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	z = c + 68
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(h)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = h
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 1))) = b(h)
	*I(p.Add(a, v(u(c))+80)) = h
	*I(p.Add(a, v(u(c))+76)) = y
	*I(p.Add(a, v(u(c))+72)) = y
	A = c + 112
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = aT
	aU = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 8))) = aU
	am = 0
	*J(p.Add(a, v(u(c))+56)) = am
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 8))) = am
	l = Fn40461(m, c+124, g, k)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	an = 9221120237041090560
	*J(p.Add(a, v(u(c))+32)) = an
	*J(p.Add(a, v(u(c))+24)) = an
	*I(p.Add(a, v(u(c))+16)) = 10841320
	ad = math.Float64frombits(v(0x7ff8000000000000))
	C = 0
	E = 1
	w = ad
	n = C
	o = C
	x = ad
f:
	as = Fn32243(m, c+104, c+72)
	a = m.M
	if as^1 == 0 {
		aj = w
		U = n
		V = o
		ak = x
		goto c
	}
	*I(p.Add(a, v(u(c))+100)) = 1
	F = *I(p.Add(a, v(u(c))+112))
	*I(p.Add(a, v(u(c))+92)) = F
	at = i(*B(p.Add(a, v(u(c))+116)))
	if at != 0 {
		goto g
	}
	G = 24
h:
	*I(p.Add(a, v(u(c))+96)) = F + G
	Fn40635(m, l, c+92, c+16)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto d
	}
	H = *I(p.Add(a, v(u(c))+112))
	*I(p.Add(a, v(u(c))+92)) = H
	av = i(*B(p.Add(a, v(u(c))+116)))
	if av != 0 {
		goto i
	}
	K = 24
j:
	*I(p.Add(a, v(u(c))+96)) = H + K
	L = c + 92
	aw = m.G0
	N = 48
	e = aw - N
	m.G0 = e
	O = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	aJ = *D(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = aJ
	aK = *D(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = aK
	P = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4))) = P
	*I(p.Add(a, u(e))) = P
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	aL = *D(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8))) = aL
	aM = *D(p.Add(a, base.MemoryEA(m, v(u(Q)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = aM
	ae = Fn40483(m, c+16, e, e+24)
	a = m.M
	m.G0 = e + N
	aN = *D(p.Add(a, v(u(c))+56))
	if (E|base.F64_lt(ae, aN))&1 == 0 {
		ah = w
		S = n
		T = o
		ai = x
		goto k
	}
	*D(p.Add(a, v(u(c))+56)) = ae
	q = *I(p.Add(a, v(u(c))+104))
	r = *I(p.Add(a, v(u(c))+108))
	if q == r {
		goto l
	}
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+116)), 0, 1))))
	*B(p.Add(a, u(z))) = b(ax)
	ay = *I(p.Add(a, u(A)))
	*I(p.Add(a, v(u(c))+64)) = ay
l:
	af = *D(p.Add(a, v(u(c))+32))
	ag = *D(p.Add(a, v(u(c))+24))
	az = m.G0
	R = 16
	s = az - R
	m.G0 = s
	aA = Fn29441(m, c+56, c+136, s+15)
	a = m.M
	m.G0 = s + R
	if aA != 0 {
		aj = ag
		U = r
		V = q
		ak = af
		goto c
	}
	ah = ag
	S = r
	T = q
	ai = af
k:
	Fn32230(m, c+104)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto d
	}
	E = 0
	w = ah
	n = S
	o = T
	x = ai
	goto f
a:
	return d(0)
c:
	aF = Fn40475(m, l)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+68)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 1))) = b(W)
	*D(p.Add(a, v(u(c))+32)) = ak
	*D(p.Add(a, v(u(c))+24)) = aj
	*I(p.Add(a, v(u(c))+44)) = U
	*I(p.Add(a, v(u(c))+40)) = V
	*I(p.Add(a, v(u(c))+16)) = 10841320
	t = *I(p.Add(a, v(u(c))+64))
	*I(p.Add(a, v(u(c))+48)) = t
	if W&1 != 0 {
		goto m
	}
	X = 24
n:
	*I(p.Add(a, v(u(c))+108)) = t + X
	*I(p.Add(a, v(u(c))+104)) = t
	Y = c + 104
	aH = m.G0
	Z = 48
	f = aH - Z
	m.G0 = f
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	aO = *D(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = aO
	aP = *D(p.Add(a, base.MemoryEA(m, v(u(aa)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = aP
	ab = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4))) = ab
	*I(p.Add(a, u(f))) = ab
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	aQ = *D(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 8))) = aQ
	aR = *D(p.Add(a, base.MemoryEA(m, v(u(ac)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8))) = aR
	aS = Fn40483(m, c+16, f, f+24)
	a = m.M
	m.G0 = f + Z
	al = aS
	goto e
d:
	aC = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aD = Fn40475(m, l)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
	goto a
g:
	G = 0
	goto h
i:
	K = 0
	goto j
m:
	X = 0
	goto n
}
func Fn42437(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, b, w, C, c, E, f, F, s, G, H, K, L, N, O, P i
	var Q, R, g, T, U, V, W, X, Y, Z, aa, ab, ac, n, ad, ae i
	var af, ag, ah, h, ai, aj, ak, al, am, an, ao, ap, aq, ar, l, t i
	var as, o, at, au, av, aw, ax, ay, az, aA i
	var aB, aC, aD, aE, aF, aG, aH j
	var x, y, z, k, aI, q, r, aJ, aK, aL, aM, e, A, aN, aO d
	_, _, _, _, _ = ag, ah, aw, ax, az
	B = m.G0
	b = B - 32
	m.G0 = b
	w = Fn9012(m, 320)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto e
	}
	c = Fn41958(m, w, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 304, 8))) = 0
	*I(p.Add(a, u(c))) = 10931396
	f = Fn9646(m, b+16, 765064)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	s = c + 304
	G = Fn41895(m, l1, f, s)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto f
	}
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < P {
		goto g
	}
	Q = *I(p.Add(a, u(f)))
	R = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, Q, R&2147483647)
	a = m.M
g:
	if G != 0 {
		goto d
	}
	g = Fn9646(m, b+16, 140893)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn41898(m, l1, g)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto h
	}
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aa {
		goto i
	}
	ab = *I(p.Add(a, u(g)))
	ac = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, ab, ac&2147483647)
	a = m.M
i:
	if U != 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 4611686018427387904
	y = d(2)
j:
	z = base.F64_div(d(1), y)
	*D(p.Add(a, v(u(c))+304)) = z
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 312, 8))) = base.F64_mul(z, d(0.5))
	h = Fn9646(m, b+16, 1071258)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	k = Fn41900(m, l1, h)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto k
	}
	ao = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < ao {
		goto l
	}
	ap = *I(p.Add(a, u(h)))
	aq = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, ap, aq&2147483647)
	a = m.M
l:
	ar = m.G0
	l = ar - 16
	m.G0 = l
	t = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(k))>>32)) & 2147483647
	if 1072243195 < u(t) {
		goto m
	}
	if u(t) < 1045430272 {
		e = k
		goto b
	}
	aI = Fn11985(m, k, d(0), 0)
	a = m.M
	e = aI
b:
	m.G0 = l + 16
	if base.F64_lt(base.F64_abs(base.F64_add(base.F64_abs(e), d(-1))), d(1e-10)) == 0 {
		goto n
	}
	o = Fn41819(m, b+16, -22)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 390842024064
	*I(p.Add(a, v(u(b))+4)) = 565509
	*I(p.Add(a, u(b))) = 245343
	Fn41820(m, o, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto o
	}
p:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*J(p.Add(a, v(u(c))+32)) = 0
	*I(p.Add(a, u(c))) = 10931396
	A = d(1)
	aN = *D(p.Add(a, v(u(c))+312))
	aO = Fn9793(m, base.F64_div(base.F64_sub(A, e), base.F64_add(e, A)), aN)
	a = m.M
	*D(p.Add(a, v(u(c))+296)) = aO
	m.G0 = b + 32
	return c
c:
	aA = i(m.ExcTag)
	aH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, w, 320)
	a = m.M
	{
		m.ExcTag = u(aA)
		m.ExcVals[0] = v(aH)
		m.ExcPending = 1
	}
e:
	return 0
a:
	ay = i(m.ExcTag)
	aG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10893948
	az = Fn41872(m, c+8)
	a = m.M
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(aG)
		m.ExcPending = 1
	}
	goto c
f:
	K = i(m.ExcTag)
	aB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < L {
		goto q
	}
	N = *I(p.Add(a, u(f)))
	O = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, N, O&2147483647)
	a = m.M
q:
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(aB)
		m.ExcPending = 1
	}
	goto a
d:
	x = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	if base.F64_le(x, d(0)) == 0 {
		y = x
		goto j
	}
	n = Fn41819(m, b+16, -27)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 395136991354
	*I(p.Add(a, v(u(b))+4)) = 565509
	*I(p.Add(a, u(b))) = 245343
	Fn41820(m, n, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto r
	}
	goto p
h:
	W = i(m.ExcTag)
	aC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < X {
		goto s
	}
	Y = *I(p.Add(a, u(g)))
	Z = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, Y, Z&2147483647)
	a = m.M
s:
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(aC)
		m.ExcPending = 1
	}
	goto a
r:
	af = i(m.ExcTag)
	aD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 10891920
	ag = Fn8971(m, n+8)
	a = m.M
	ah = Fn8959(m, n)
	a = m.M
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(aD)
		m.ExcPending = 1
	}
	goto a
k:
	ak = i(m.ExcTag)
	aE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < al {
		goto t
	}
	am = *I(p.Add(a, u(h)))
	an = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, am, an&2147483647)
	a = m.M
t:
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(aE)
		m.ExcPending = 1
	}
	goto a
m:
	if !(u(t) < 2146435072) {
		e = base.F64_sub(k, k)
		goto b
	}
	as = Fn11984(m, k, l)
	a = m.M
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	r = *D(p.Add(a, u(l)))
	switch as & 3 {
	default:
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	}
	aJ = Fn11985(m, r, q, 1)
	a = m.M
	e = aJ
	goto b
w:
	aM = Fn11982(m, r, q)
	a = m.M
	e = base.F64_neg(aM)
	goto b
v:
	aL = Fn11985(m, r, q, 1)
	a = m.M
	e = base.F64_neg(aL)
	goto b
u:
	aK = Fn11982(m, r, q)
	a = m.M
	e = aK
	goto b
o:
	av = i(m.ExcTag)
	aF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 10891920
	aw = Fn8971(m, o+8)
	a = m.M
	ax = Fn8959(m, o)
	a = m.M
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(aF)
		m.ExcPending = 1
	}
	goto a
}
func Fn42532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bs, b, bt, bu, bv, bw, aJ, bx, aK, aL, aM, aN, U, aO, aP, al i
	var aQ, am, V, an, ao, ap, by, y, K, aR, bz, L, aq, bA, bB, N i
	var ar, bC, bD, bE, O, as, bF, aS, aT, bG, P, at, bH, z, Q, aU i
	var au, aV, aW, W, R, X i
	var aX, aY, av, aw, q, E, ax, aZ, a0, A, ay, F, az, B, aA, G d
	var aB, a1, a2, bI, bJ, bK, a3, Y, bL, a4, Z, a5, a6, aa, a7, aC d
	var ab, bM, r, s, f, aD, g, a8, a9, bN, bO, ba, bb, aE, ac, c d
	var bP, ad, ae, bQ, bR, bS, bT, t, bU, af, ag, bV, bW, bX, bY, l d
	var bZ, b0, b1, bc, bd, be, bf, H, b2, b3, b4, b5, ah, n, b6, ai d
	var aj, b7, b8, b9, ca, C, bg, bh, cb, w, x, h, aF, k, bi, bj d
	var cc, cd, bk, bl, aG, ak, bm, bn, o, ce, cf, S, cg, ch, ci, T d
	var cj, aH, e, bo d
	var ck, cl, cm, cn, bp, bq, br, aI j
	bs = m.G0
	b = bs - 64
	m.G0 = b
	bt = base.AtomicLoad32_8u(m, i(0), i(18375232))
	if bt&1 != 0 {
		goto k
	}
	bu = Fn8947(m, 18375232)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto g
	}
	if bu == 0 {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18375224, 8))) = 4609753056924675352
	Fn8949(m, 18375232)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto g
	}
k:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	bx = *I(p.Add(a, v(u(l0))+16))
	aX = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	aY = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	aK = -21
	av = aX
	aw = aY
r:
	aL = aK + 1
	if aL == 0 {
		goto l
	}
	aM = 8
	aN = b + 24
	*D(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 8))) = aw
	ck = *J(p.Add(a, u(aN)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+aM)), 0, 8))) = ck
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = av
	cl = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, u(b))) = cl
	U = b + 32
	aO = b + 48
	aP = b + 40
	al = bx + aJ<<4
	cm = *J(p.Add(a, base.MemoryEA(m, v(u(al+aM)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 8))) = cm
	cn = *J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8))) = cn
	q = *D(p.Add(a, u(b)))
	E = *D(p.Add(a, v(u(b))+8))
	ax = base.F64_neg(E)
	aZ = *D(p.Add(a, u(aP)))
	a0 = *D(p.Add(a, u(U)))
	am = 1
	an = al + -16
	ap = aJ
	ay = aZ
	az = aZ
	aA = a0
	aB = a0
	aQ = am
	V = an
	ao = ap
	A = ay
	F = az
	B = aA
	G = aB
s:
	if ao < 1 {
		goto t
	}
	if aQ&1 != 0 {
		a1 = F
		a2 = G
		goto u
	}
	a1 = base.F64_add(base.F64_mul(E, G), base.F64_add(base.F64_mul(q, F), A))
	a2 = base.F64_add(base.F64_mul(ax, F), base.F64_add(base.F64_mul(q, G), B))
u:
	bI = *D(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8)))
	bJ = *D(p.Add(a, base.MemoryEA(m, v(u(V+8)), 0, 8)))
	am = 0
	an = V + -16
	ap = ao + -1
	ay = base.F64_add(base.F64_mul(E, B), base.F64_add(base.F64_mul(q, A), bJ))
	az = a1
	aA = base.F64_add(base.F64_mul(ax, A), base.F64_add(bI, base.F64_mul(q, B)))
	aB = a2
	aQ = am
	V = an
	ao = ap
	A = ay
	F = az
	B = aA
	G = aB
	goto s
g:
	return
m:
	m.G0 = b + 64
	return
n:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = bo
	goto m
l:
	*J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = 9218868437227405312
	bo = math.Float64frombits(v(0x7ff0000000000000))
	goto n
v:
	ab = Fn33775(m, aC, aa)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto g
	}
	bM = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = bM
	r = base.F64_mul(ab, d(0.5))
	bp = base.I64_reinterpret_f64(r)
	y = base.I32_wrap_i64(j(v(bp)>>32)) & 2147483647
	if u(y) < 1141899264 {
		goto w
	}
	if base.F64_ne(r, r) != 0 {
		aE = r
		goto h
	}
	ac = base.F64_copysign(d(1.5707963267948966), r)
o:
	c = base.F64_add(ac, ac)
	bz = m.G0
	L = bz - 16
	m.G0 = L
	aq = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(aq) {
		goto x
	}
	if u(aq) < 1044816030 {
		t = d(1)
		goto b
	}
	bP = Fn11982(m, c, d(0))
	a = m.M
	t = bP
b:
	m.G0 = L + 16
	bB = m.G0
	N = bB - 16
	m.G0 = N
	ar = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(ar) {
		goto y
	}
	if u(ar) < 1045430272 {
		l = c
		goto c
	}
	bU = Fn11985(m, c, d(0), 0)
	a = m.M
	l = bU
c:
	m.G0 = N + 16
	if base.F64_le(base.F64_abs(ab), d(1e-12)) == 0 {
		goto z
	}
	*J(p.Add(a, u(l4))) = 0
	bZ = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = bZ
	goto m
A:
	bK = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
	a3 = base.F64_sub(bK, aY)
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8)))
	bL = *D(p.Add(a, v(u(b))+32))
	a4 = base.F64_sub(bL, aX)
	Z = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8)))
	a5 = base.F64_add(base.F64_mul(Y, Y), base.F64_mul(Z, Z))
	a6 = base.F64_div(base.F64_neg(base.F64_sub(base.F64_mul(a3, Y), base.F64_mul(a4, Z))), a5)
	aa = base.F64_add(aw, a6)
	a7 = base.F64_div(base.F64_neg(base.F64_add(base.F64_mul(a4, Y), base.F64_mul(a3, Z))), a5)
	aC = base.F64_add(av, a7)
	if base.F64_le(base.F64_add(base.F64_abs(a7), base.F64_abs(a6)), d(1e-12)) == 0 {
		aK = aL
		av = aC
		aw = aa
		goto r
	}
	goto v
t:
	*D(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 8))) = base.F64_add(base.F64_mul(q, A), base.F64_mul(E, B))
	*D(p.Add(a, u(U))) = base.F64_sub(base.F64_mul(q, B), base.F64_mul(E, A))
	*D(p.Add(a, base.MemoryEA(m, v(u(aO)), 8, 8))) = base.F64_add(base.F64_mul(E, G), base.F64_add(base.F64_mul(q, F), A))
	*D(p.Add(a, u(aO))) = base.F64_add(base.F64_mul(ax, F), base.F64_add(base.F64_mul(q, G), B))
	goto A
h:
	ac = aE
	goto o
w:
	if 1071382527 < u(y) {
		goto B
	}
	if 1044381696 <= u(y) {
		f = r
		K = -1
		goto e
	}
	aE = r
	goto h
e:
	aD = base.F64_mul(f, f)
	g = base.F64_mul(aD, aD)
	a8 = base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	a9 = base.F64_mul(aD, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(y) {
		goto C
	}
	ac = base.F64_sub(f, base.F64_mul(f, base.F64_add(a8, a9)))
	goto o
B:
	s = base.F64_abs(r)
	if 1072889855 < u(y) {
		goto D
	}
	if 1072037887 < u(y) {
		goto E
	}
	f = base.F64_div(base.F64_add(base.F64_add(s, s), d(-1)), base.F64_add(s, d(2)))
	K = 0
	goto e
D:
	if 1073971199 < u(y) {
		goto F
	}
	f = base.F64_div(base.F64_add(s, d(-1.5)), base.F64_add(base.F64_mul(s, d(1.5)), d(1)))
	K = 2
	goto e
E:
	f = base.F64_div(base.F64_add(s, d(-1)), base.F64_add(s, d(1)))
	K = 1
	goto e
F:
	f = base.F64_div(d(-1), s)
	K = 3
	goto e
C:
	aR = K << 3
	bN = *D(p.Add(a, base.MemoryEA(m, v(u(aR)), 9826080, 8)))
	bO = *D(p.Add(a, base.MemoryEA(m, v(u(aR)), 9826112, 8)))
	ba = base.F64_sub(bN, base.F64_sub(base.F64_sub(base.F64_mul(f, base.F64_add(a8, a9)), bO), f))
	if bp < 0 {
		goto G
	}
	bb = ba
H:
	aE = bb
	goto h
G:
	bb = base.F64_neg(ba)
	goto H
x:
	if !(u(aq) < 2146435072) {
		t = base.F64_sub(c, c)
		goto b
	}
	bA = Fn11984(m, c, L)
	a = m.M
	ad = *D(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 8)))
	ae = *D(p.Add(a, u(L)))
	switch bA & 3 {
	default:
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto K
	}
	bQ = Fn11982(m, ae, ad)
	a = m.M
	t = bQ
	goto b
K:
	bT = Fn11985(m, ae, ad, 1)
	a = m.M
	t = bT
	goto b
J:
	bS = Fn11982(m, ae, ad)
	a = m.M
	t = base.F64_neg(bS)
	goto b
I:
	bR = Fn11985(m, ae, ad, 1)
	a = m.M
	t = base.F64_neg(bR)
	goto b
y:
	if !(u(ar) < 2146435072) {
		l = base.F64_sub(c, c)
		goto c
	}
	bC = Fn11984(m, c, N)
	a = m.M
	af = *D(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 8)))
	ag = *D(p.Add(a, u(N)))
	switch bC & 3 {
	default:
	case 1:
		goto L
	case 2:
		goto M
	case 3:
		goto N
	}
	bV = Fn11985(m, ag, af, 1)
	a = m.M
	l = bV
	goto c
N:
	bY = Fn11982(m, ag, af)
	a = m.M
	l = base.F64_neg(bY)
	goto c
M:
	bX = Fn11985(m, ag, af, 1)
	a = m.M
	l = base.F64_neg(bX)
	goto c
L:
	bW = Fn11982(m, ag, af)
	a = m.M
	l = bW
	goto c
z:
	b0 = *D(p.Add(a, v(u(l0))+8))
	b1 = *D(p.Add(a, u(l0)))
	*D(p.Add(a, v(u(b))+32)) = base.F64_add(base.F64_mul(t, b0), base.F64_div(base.F64_mul(base.F64_mul(aa, l), b1), ab))
	bc = Fn42012(m, b+32)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto g
	}
	bd = *D(p.Add(a, v(u(l1))+16))
	be = d(0.5)
	bf = *D(p.Add(a, base.MemoryEA(m, 0, 18375224, 8)))
	H = base.F64_mul(base.F64_add(bc, bf), be)
	bE = m.G0
	O = bE - 16
	m.G0 = O
	as = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(H))>>32)) & 2147483647
	if 1072243195 < u(as) {
		goto O
	}
	if u(as) < 1044381696 {
		ah = H
		goto i
	}
	b2 = Fn11988(m, H, d(0), 0)
	a = m.M
	ah = b2
i:
	m.G0 = O + 16
	aS = -21
	n = bc
P:
	aT = aS + 1
	if aT == 0 {
		goto l
	}
	bG = m.G0
	P = bG - 16
	m.G0 = P
	at = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(n))>>32)) & 2147483647
	if 1072243195 < u(at) {
		goto Q
	}
	if u(at) < 1045430272 {
		C = n
		goto d
	}
	b6 = Fn11985(m, n, d(0), 0)
	a = m.M
	C = b6
d:
	m.G0 = P + 16
	bg = base.F64_mul(bd, C)
	bh = d(1)
	cb = Fn9793(m, base.F64_div(base.F64_add(bg, bh), base.F64_sub(bh, bg)), base.F64_mul(bd, be))
	a = m.M
	w = base.F64_mul(ah, cb)
	bq = base.I64_reinterpret_f64(w)
	z = base.I32_wrap_i64(j(v(bq)>>32)) & 2147483647
	if u(z) < 1141899264 {
		goto R
	}
	if base.F64_ne(w, w) != 0 {
		aG = w
		goto j
	}
	ak = base.F64_copysign(d(1.5707963267948966), w)
p:
	bm = base.F64_sub(base.F64_add(base.F64_add(ak, ak), base.F64_neg(bf)), n)
	bn = base.F64_add(n, bm)
	if base.F64_le(base.F64_abs(bm), d(1e-12)) == 0 {
		aS = aT
		n = bn
		goto P
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = bn
	o = base.F64_mul(aC, l)
	ce = *D(p.Add(a, u(l0)))
	cf = *D(p.Add(a, v(u(l0))+8))
	S = base.F64_sub(base.F64_mul(base.F64_mul(ab, ce), t), base.F64_mul(base.F64_mul(aa, cf), l))
	if base.F64_eq(S, S)&base.F64_eq(o, o) != 0 {
		goto S
	}
	e = base.F64_add(o, S)
a:
	bo = e
	goto n
O:
	if !(u(as) < 2146435072) {
		ah = base.F64_sub(H, H)
		goto i
	}
	bF = Fn11984(m, H, O)
	a = m.M
	b3 = *D(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8)))
	b4 = *D(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 8)))
	b5 = Fn11988(m, b3, b4, bF&1)
	a = m.M
	ah = b5
	goto i
Q:
	if !(u(at) < 2146435072) {
		C = base.F64_sub(n, n)
		goto d
	}
	bH = Fn11984(m, n, P)
	a = m.M
	ai = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 8)))
	aj = *D(p.Add(a, u(P)))
	switch bH & 3 {
	default:
	case 1:
		goto T
	case 2:
		goto U
	case 3:
		goto V
	}
	b7 = Fn11985(m, aj, ai, 1)
	a = m.M
	C = b7
	goto d
V:
	ca = Fn11982(m, aj, ai)
	a = m.M
	C = base.F64_neg(ca)
	goto d
U:
	b9 = Fn11985(m, aj, ai, 1)
	a = m.M
	C = base.F64_neg(b9)
	goto d
T:
	b8 = Fn11982(m, aj, ai)
	a = m.M
	C = b8
	goto d
j:
	ak = aG
	goto p
R:
	if 1071382527 < u(z) {
		goto W
	}
	if 1044381696 <= u(z) {
		h = w
		Q = -1
		goto f
	}
	aG = w
	goto j
f:
	aF = base.F64_mul(h, h)
	k = base.F64_mul(aF, aF)
	bi = base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	bj = base.F64_mul(aF, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(z) {
		goto X
	}
	ak = base.F64_sub(h, base.F64_mul(h, base.F64_add(bi, bj)))
	goto p
W:
	x = base.F64_abs(w)
	if 1072889855 < u(z) {
		goto Y
	}
	if 1072037887 < u(z) {
		goto Z
	}
	h = base.F64_div(base.F64_add(base.F64_add(x, x), d(-1)), base.F64_add(x, d(2)))
	Q = 0
	goto f
Y:
	if 1073971199 < u(z) {
		goto aa
	}
	h = base.F64_div(base.F64_add(x, d(-1.5)), base.F64_add(base.F64_mul(x, d(1.5)), d(1)))
	Q = 2
	goto f
Z:
	h = base.F64_div(base.F64_add(x, d(-1)), base.F64_add(x, d(1)))
	Q = 1
	goto f
aa:
	h = base.F64_div(d(-1), x)
	Q = 3
	goto f
X:
	aU = Q << 3
	cc = *D(p.Add(a, base.MemoryEA(m, v(u(aU)), 9826080, 8)))
	cd = *D(p.Add(a, base.MemoryEA(m, v(u(aU)), 9826112, 8)))
	bk = base.F64_sub(cc, base.F64_sub(base.F64_sub(base.F64_mul(h, base.F64_add(bi, bj)), cd), h))
	if bq < 0 {
		goto ab
	}
	bl = bk
ac:
	aG = bl
	goto j
ab:
	bl = base.F64_neg(bk)
	goto ac
S:
	br = base.I64_reinterpret_f64(S)
	au = base.I32_wrap_i64(j(v(br) >> 32))
	aV = base.I32_wrap_i64(br)
	if au+-1072693248|aV == 0 {
		cg = Fn11980(m, o)
		a = m.M
		e = cg
		goto a
	}
	aW = i(u(au)>>30) & 2
	aI = base.I64_reinterpret_f64(o)
	W = aW | base.I32_wrap_i64(j(v(aI)>>63))
	R = base.I32_wrap_i64(j(v(aI)>>32)) & 2147483647
	if R|base.I32_wrap_i64(aI) != 0 {
		goto ad
	}
	switch W {
	default:
		aH = o
	case 2:
		goto ae
	case 3:
		goto af
	}
q:
	e = aH
	goto a
ad:
	X = au & 2147483647
	if X|aV != 0 {
		goto ag
	}
	e = base.F64_copysign(d(1.5707963267948966), o)
	goto a
af:
	e = d(-3.141592653589793)
	goto a
ae:
	e = d(3.141592653589793)
	goto a
ag:
	if X != 2146435072 {
		goto ah
	}
	if R == 2146435072 {
		ch = *D(p.Add(a, base.MemoryEA(m, v(u(W<<3)), 9826144, 8)))
		e = ch
		goto a
	}
	cj = *D(p.Add(a, base.MemoryEA(m, v(u(W<<3)), 9826176, 8)))
	aH = cj
	goto q
ah:
	if R == 2146435072 {
		goto ai
	}
	if u(R) <= u(X+67108864) {
		goto aj
	}
ai:
	e = base.F64_copysign(d(1.5707963267948966), o)
	goto a
aj:
	if aW == 0 {
		goto ak
	}
	if u(R+67108864) < u(X) {
		T = d(0)
		goto al
	}
ak:
	ci = Fn11980(m, base.F64_abs(base.F64_div(o, S)))
	a = m.M
	T = ci
al:
	switch W {
	default:
		aH = T
		goto q
	case 1:
		goto am
	case 2:
		goto an
	case 3:
	}
	e = base.F64_add(base.F64_add(T, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto a
an:
	e = base.F64_sub(d(3.141592653589793), base.F64_add(T, d(-1.2246467991473532e-16)))
	goto a
am:
	e = base.F64_neg(T)
	goto a
}
func Fn45252(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, N, c, d, O, l, P, Q, R, S, T, U, W, X, Y, t i
	var Z, w, aa, ab, ac, ad, ae, af, ag, ah, e, x, y, ai, n, o i
	var z, aj, ak, A, al, am, an, ao, C, ap, aq, ar, as, at, q, au i
	var av, aw, ax, ay, D, az, aA, aB, aC, E, aD, aE, F, r, g, aF i
	var aG, G, aH, aI, K, s i
	var h, aJ, L, aK j
	_, _, _, _, _, _, _, _, _, _, _ = X, aa, ac, al, ap, at, ax, ay, aB, aF, aJ
	f = 0
	N = m.G0
	c = N - 736
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 204, 4))) = f
	d = Fn44939(m, c+140, f)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+92)), 0, 8))) = h
	l = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 1))) = b(l)
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2416, 4)))
	*I(p.Add(a, v(u(l0))+2416)) = P + 1
	*I(p.Add(a, v(u(c))+76)) = d
	*I(p.Add(a, v(u(c))+72)) = l
	*I(p.Add(a, v(u(c))+44)) = l
	*J(p.Add(a, v(u(c))+84)) = h
	Q = *I(p.Add(a, base.MemoryEA(m, 0, 18380688, 4)))
	*I(p.Add(a, v(u(c))+80)) = Q
	*J(p.Add(a, v(u(c))+132)) = h
	*J(p.Add(a, v(u(c))+120)) = h
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6208, 4)))
	aJ = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, R&63*1680, i(17711216), 8))), base.Ui64(j(1))))
	S = i(*B(p.Add(a, k[44])))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6335, 1))) = b(S)
	T = Fn15245(m, l0, 524288)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		g = f
		goto d
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6592, 4)))
	if W != 0 {
		goto g
	}
	X = Fn45232(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	t = Fn45236(m, c+28, 18381604)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	w = l0 + 6592
	aa = Fn45237(m, w, t)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = Fn24085(m, t)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn45238(m, w)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		g = f
		goto d
	}
g:
	if u(l2) < 2 {
		goto b
	}
	if u(l2+-2) < 4 {
		goto b
	}
	ag = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 2))))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 4)))
	*I(p.Add(a, v(u(l0))+v(k[45]))) = ah
	if u(l2+-6) < 4 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6, 4)))
	if 512 < u(e) {
		goto b
	}
	x = l2 + -10
	if u(x) < u(e) {
		goto b
	}
	y = l1 + 10
	if e == 0 {
		goto h
	}
	base.MemoryCopy(m, c+208, y, e)
h:
	ai = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+208+e)), 0, 1))) = b(ai)
	n = x - e
	if u(n) < 8 {
		goto b
	}
	if n&-4 == 8 {
		goto b
	}
	o = y + e
	z = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	if u(n+-12) < u(z) {
		goto b
	}
	L = *J(p.Add(a, u(o)))
	aj = Fn44935(m, c+44, o+12, z, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto e
	}
	A = 0
	al = Fn44923(m, c+44, c+204, A, A)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn45250(m, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *I(p.Add(a, v(u(l0))+v(k[46])))
	C = *I(p.Add(a, v(u(c))+204))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = C
	*J(p.Add(a, v(u(c))+8)) = L
	*I(p.Add(a, u(c))) = c + 208
	ap = Fn16042(m, 17823484, l0, ao, 1490335, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn9058(m, C)
	a = m.M
	Fn45251(m, l0, c+208, L, c+44, ag)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *I(p.Add(a, v(u(l0))+v(k[45])))
	if as == 0 {
		goto i
	}
	at = Fn9546(m, 17711184)
	a = m.M
	q = Fn45246(m, 18381576, l0+4512)
	a = m.M
	if q == 0 {
		goto f
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 400, 4)))
	aw = *I(p.Add(a, v(u(l0))+v(k[40])))
	if av != aw {
		goto f
	}
	ax = Fn45247(m, 18381576, q)
	a = m.M
f:
	ay = Fn9550(m, 17711184)
	a = m.M
i:
	g = 1
d:
	aF = Fn44910(m, c+44)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto c
	}
	G = 0
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4)))
	Fn44942(m, d+48, aH)
	a = m.M
	aI = *I(p.Add(a, v(u(d))+32))
	Fn44947(m, d+20, aI)
	a = m.M
	K = *I(p.Add(a, v(u(d))+20))
	*I(p.Add(a, v(u(d))+20)) = G
	if K == G {
		goto j
	}
	Fn9058(m, K)
	a = m.M
j:
	s = *I(p.Add(a, v(u(d))+4))
	if s == 0 {
		goto k
	}
	*I(p.Add(a, v(u(d))+8)) = s
	Fn9058(m, s)
	a = m.M
k:
	m.G0 = c + 736
	return g
c:
	return 0
e:
	g = 1
	goto d
a:
	aA = i(m.ExcTag)
	aK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aB = Fn44910(m, c+44)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto c
	}
	E = 0
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4)))
	Fn44942(m, d+48, aD)
	a = m.M
	aE = *I(p.Add(a, v(u(d))+32))
	Fn44947(m, d+20, aE)
	a = m.M
	F = *I(p.Add(a, v(u(d))+20))
	*I(p.Add(a, v(u(d))+20)) = E
	if F == E {
		goto l
	}
	Fn9058(m, F)
	a = m.M
l:
	r = *I(p.Add(a, v(u(d))+4))
	if r == 0 {
		goto m
	}
	*I(p.Add(a, v(u(d))+8)) = r
	Fn9058(m, r)
	a = m.M
m:
	{
		m.ExcTag = u(aA)
		m.ExcVals[0] = v(aK)
		m.ExcPending = 1
	}
	goto c
b:
	D = 0
	Fn52178(m, 1835, D, D)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn45862(m *base.Module) {
	a := m.M
	var b, c, d, e, f, g, h, l, n, o, q, r, s, t, w, x i
	var y, z, A, B, C, D, E, F, G, H, J, K, L, N, O, P i
	var Q, R, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag i
	var ah, ai, aj, ak, al, am, an i
	var ao, ap, aq, ar, as, at j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = c, e, g, o, w, z, B, D, F, K, Q, U, W, Y, aa, ae
	_, _ = aj, am
	b = m.G0
	*I(p.Add(a, base.MemoryEA(m, 0, 18385008, 4))) = 14769632
	c = Fn9646(m, 18385012, 434832)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18385024, 4))) = 14769648
	e = Fn9646(m, 18385028, 180761)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = Fn9646(m, 18385040, 1014792)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto e
	}
	z = Fn9255(m, 19040, 0, 1024)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18385052, 4))) = 14769664
	B = Fn9646(m, 18385056, 249450)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18385068, 4))) = 14769680
	D = Fn9646(m, 18385072, 180689)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	F = Fn9646(m, 18385084, 836002)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto f
	}
	U = Fn9255(m, 19041, 0, 1024)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18385096, 4))) = 14769696
	W = Fn9646(m, 18385100, 492441)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18385112, 4))) = 14769712
	Y = Fn9646(m, 18385116, 180596)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto d
	}
	aa = Fn9646(m, 18385128, 9359917)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto g
	}
	am = Fn9255(m, 19042, 0, 1024)
	a = m.M
	an = m.ExcPending
	if an == 0 {
		return
	}
a:
	return
b:
	s = i(m.ExcTag)
	ap = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	t = i(*S(p.Add(a, base.MemoryEA(m, 0, 18385023, 1))))
	if -1 < t {
		goto h
	}
	w = 0
	x = *I(p.Add(a, k[47]))
	y = *I(p.Add(a, k[48]))
	Fn9018(m, x, y&2147483647)
	a = m.M
h:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(ap)
		m.ExcPending = 1
	}
	goto a
e:
	l = i(m.ExcTag)
	ao = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	n = i(*S(p.Add(a, base.MemoryEA(m, 0, 18385039, 1))))
	if -1 < n {
		goto i
	}
	o = 0
	q = *I(p.Add(a, k[49]))
	r = *I(p.Add(a, k[50]))
	Fn9018(m, q, r&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(ao)
		m.ExcPending = 1
	}
	goto b
c:
	O = i(m.ExcTag)
	ar = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	P = i(*S(p.Add(a, base.MemoryEA(m, 0, 18385067, 1))))
	if -1 < P {
		goto j
	}
	Q = 0
	R = *I(p.Add(a, k[51]))
	T = *I(p.Add(a, k[52]))
	Fn9018(m, R, T&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(ar)
		m.ExcPending = 1
	}
	goto a
f:
	H = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	J = i(*S(p.Add(a, base.MemoryEA(m, 0, 18385083, 1))))
	if -1 < J {
		goto k
	}
	K = 0
	L = *I(p.Add(a, k[53]))
	N = *I(p.Add(a, k[54]))
	Fn9018(m, L, N&2147483647)
	a = m.M
k:
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	goto c
d:
	ah = i(m.ExcTag)
	at = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ai = i(*S(p.Add(a, base.MemoryEA(m, 0, 18385111, 1))))
	if -1 < ai {
		goto l
	}
	aj = 0
	ak = *I(p.Add(a, k[55]))
	al = *I(p.Add(a, k[56]))
	Fn9018(m, ak, al&2147483647)
	a = m.M
l:
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(at)
		m.ExcPending = 1
	}
	goto a
g:
	ac = i(m.ExcTag)
	as = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ad = i(*S(p.Add(a, base.MemoryEA(m, 0, 18385127, 1))))
	if -1 < ad {
		goto m
	}
	ae = 0
	af = *I(p.Add(a, k[57]))
	ag = *I(p.Add(a, k[58]))
	Fn9018(m, af, ag&2147483647)
	a = m.M
m:
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(as)
		m.ExcPending = 1
	}
	goto d
}
func Fn46110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var y, b, z, A, B, n, h, c, C, D, o, q, E, F, G, H i
	var d, e, K, L, N, O, P, Q, R, S, T, k, l, r, s, U i
	var V, W, X, t, Y, Z, aa, ab, ac, ad, ae, af, ag, f, w, x i
	var ah, ai, aj, ak, al, am, an, ao, ap, aq i
	var g, ar j
	y = m.G0
	b = y - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 0
	z = Fn48002(m, l3, l4, b+8)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		f = 1
		goto c
	}
	B = *I(p.Add(a, v(u(b))+8))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 4)))
	*I(p.Add(a, v(u(b))+4)) = n
	h = n
d:
	if h == 0 {
		goto e
	}
	c = Fn52206(m, 60, 16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto f
	}
	if c == 0 {
		goto g
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = g
	*I(p.Add(a, v(u(c))+4)) = 11105296
	*I(p.Add(a, u(c))) = 11105176
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = g
	*I(p.Add(a, v(u(c))+24)) = 11021644
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = l1
	*I(p.Add(a, v(u(c))+52)) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = g
	*I(p.Add(a, v(u(c))+28)) = c + 32
	*I(p.Add(a, v(u(c))+40)) = c + 44
g:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	W = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = (V-W)>>2 + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	Fn46113(m, l0, b+12)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(b))+12))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 24, 4)))
	aa = m.T0[Z].(func(*base.Module, i, i) i)(m, t, h)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto h
	}
	ac = *I(p.Add(a, v(u(b))+8))
	ad = Fn47997(m, ac, b+4)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto i
	}
h:
	Fn46111(m, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	f = 1
c:
	w = *I(p.Add(a, v(u(b))+8))
	x = 0
	*I(p.Add(a, v(u(b))+8)) = x
	if w == x {
		goto j
	}
	ah = Fn47998(m, w)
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
	m.G0 = b + 16
	return f
a:
	am = i(m.ExcTag)
	ar = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn46049(m, b+8, 0)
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
	o = *I(p.Add(a, v(u(b))+8))
	q = 0
	*I(p.Add(a, v(u(b))+8)) = q
	if o == q {
		goto m
	}
	E = Fn47998(m, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn9018(m, E, 12)
	a = m.M
m:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	H = *I(p.Add(a, u(l0)))
	d = H
n:
	if d == G {
		goto o
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 32, 4)))
	N = m.T0[L].(func(*base.Module, i, i) i)(m, e, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto p
	}
	P = *I(p.Add(a, u(e)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 16, 4)))
	R = m.T0[Q].(func(*base.Module, i) i)(m, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		d = d + 4
		goto n
	}
p:
	Fn46111(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = 1
	goto c
f:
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
o:
	k = *I(p.Add(a, v(u(l0))+4))
	l = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l5
	r = 0
	if k == l {
		goto q
	}
	s = 62 - base.I32_clz((k-l)>>2)<<1
r:
	Fn46112(m, l, k, b+12, s, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	f = r
	goto c
q:
	s = r
	goto r
i:
	ag = *I(p.Add(a, v(u(b))+4))
	h = ag
	goto d
	goto b
}
func Fn46687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, V, c, d, W, e, X, Y, Z, y, aa, ab, z, f, A, C i
	var ac, q, n, D, E, F, ad, ae, af, ag, ah, ai, aj, ak, al, g i
	var am, k, an, ao, G, ap, aq, K, l, L, N, ar, r, o, O, P i
	var Q, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, s, aF i
	var aG, aH, t, R, aI, aJ, T, aK, aL, aM, aN, aO, aP, aQ, aR, w i
	var aS, aT, aU, aV, aW, aX j
	_, _ = aO, aQ
	x = l1
	V = m.G0
	c = V - 448
	m.G0 = c
	if l0 != 0 {
		goto e
	}
	w = 0
b:
	m.G0 = c + 448
	return w
e:
	if x != 2 {
		goto f
	}
	d = Fn11138(m, c+12, 9359917)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 440, 8))) = 0
	base.MemoryFill(m, c+24, i(0), i(413))
	e = c + 44
	X = 2
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if Z < 0 {
		goto g
	}
	y = d
h:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if ab < 0 {
		goto i
	}
	z = l2
j:
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 6, 1))) = b(X)
	f = 0
k:
	A = e + f
	if f == 192 {
		goto l
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+f)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(A+7)), 0, 1))) = b(C)
	if C != 0 {
		f = f + 1
		goto k
	}
m:
	*H(p.Add(a, v(u(e))+2)) = h(f)
	q = 0
	n = f + 8
n:
	D = e + n
	if q == 192 {
		goto o
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+q)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))) = b(E)
	F = 1
	if E != 0 {
		q = q + F
		n = n + F
		goto n
	}
p:
	ae = n + -5
	*H(p.Add(a, u(e))) = h(ae)
	af = i(*H(p.Add(a, v(u(e))+2)))
	ag = n - af + -8
	*H(p.Add(a, v(u(e))+4)) = h(ag)
	*I(p.Add(a, v(u(c))+444)) = 86
	*I(p.Add(a, v(u(c))+440)) = 338345
	*I(p.Add(a, v(u(c))+40)) = 0
	*J(p.Add(a, v(u(c))+24)) = 4294967296
	aS = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 1500, 4))))
	ah = Fn15017(m, l0+776, c+24, aS)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto q
	}
	aD = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < aD {
		goto r
	}
	aE = *I(p.Add(a, u(d)))
	Fn9058(m, aE)
	a = m.M
r:
	if ah == 0 {
		goto c
	}
s:
	w = 1
	goto b
c:
	s = *I(p.Add(a, v(u(l0))+1028))
	*I(p.Add(a, v(u(c))+24)) = s
	base.MemoryFill(m, c+28, i(0), i(40))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 184, 4)))
	*I(p.Add(a, v(u(c))+68)) = aF
	*I(p.Add(a, v(u(s))+184)) = c + 24
	*I(p.Add(a, v(u(c))+12)) = 0
	aG = Fn46967(m, s, l2, c+12)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto d
	}
	t = *I(p.Add(a, v(u(c))+12))
	R = aG | base.B2i32(t == 0)
	if R != 0 {
		goto t
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI+-48)), 0, 4)))
	T = t + aJ
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 4)))
	aW = m.T0[aL].(func(*base.Module, i) j)(m, T)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = aW
t:
	aQ = Fn46843(m, c+24)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	w = R
	goto b
f:
	g = Fn11138(m, c+12, 9359917)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 440, 8))) = 0
	base.MemoryFill(m, c+24, i(0), i(413))
	k = c + 44
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ao = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if ao < 0 {
		goto u
	}
	G = l2
v:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aq = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if aq < 0 {
		goto w
	}
	K = g
x:
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 6, 1))) = b(x)
	l = 0
y:
	L = k + l
	if l == 192 {
		goto z
	}
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(G+l)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(L+7)), 0, 1))) = b(N)
	if N != 0 {
		l = l + 1
		goto y
	}
A:
	*H(p.Add(a, v(u(k))+2)) = h(l)
	r = 0
	o = l + 8
B:
	O = k + o
	if r == 192 {
		goto C
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(K+r)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))) = b(P)
	Q = 1
	if P != 0 {
		r = r + Q
		o = o + Q
		goto B
	}
D:
	at = o + -5
	*H(p.Add(a, u(k))) = h(at)
	au = i(*H(p.Add(a, v(u(k))+2)))
	av = o - au + -8
	*H(p.Add(a, v(u(k))+4)) = h(av)
	*I(p.Add(a, v(u(c))+444)) = 86
	*I(p.Add(a, v(u(c))+440)) = 338345
	*I(p.Add(a, v(u(c))+40)) = 0
	*J(p.Add(a, v(u(c))+24)) = 4294967296
	aU = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 1500, 4))))
	aw = Fn15017(m, l0+776, c+24, aU)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto E
	}
	aB = i(*S(p.Add(a, v(u(g))+11)))
	if -1 < aB {
		goto F
	}
	aC = *I(p.Add(a, u(g)))
	Fn9058(m, aC)
	a = m.M
F:
	if aw != 0 {
		goto s
	}
	goto c
a:
	return 0
q:
	aj = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ak = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < ak {
		goto G
	}
	al = *I(p.Add(a, u(d)))
	Fn9058(m, al)
	a = m.M
G:
	{
		m.ExcTag = u(aj)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
	goto a
g:
	y = Y
	goto h
i:
	z = aa
	goto j
l:
	ac = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(A+7)), 0, 1))) = b(ac)
	goto m
o:
	ad = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))) = b(ad)
	goto p
E:
	ay = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < az {
		goto H
	}
	aA = *I(p.Add(a, u(g)))
	Fn9058(m, aA)
	a = m.M
H:
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
	goto a
u:
	G = an
	goto v
w:
	K = ap
	goto x
z:
	ar = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(L+7)), 0, 1))) = b(ar)
	goto A
C:
	as = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))) = b(as)
	goto D
d:
	aN = i(m.ExcTag)
	aX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aO = Fn46843(m, c+24)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	{
		m.ExcTag = u(aN)
		m.ExcVals[0] = v(aX)
		m.ExcPending = 1
	}
	goto a
}
func Fn48023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var A, c, C, D, d, E, F, e, G, n, H, o, K, L, N, k i
	var O, P, Q, R, f, T, q, U, r, V, W, X, Y, Z, aa, g i
	var ab, s, ac, t, ad, ae, af, ag, ah, h, ai, w, aj, x, ak, al i
	var y, am, an, ao, ap, aq, ar, as, at, l, z, au, av, aw, ax, ay i
	var az, aA, aB, aC i
	var aD, aE, aF j
	_, _, _, _, _, _, _, _, _, _, _ = G, L, T, Y, ab, ad, ai, ak, as, az, aB
	A = m.G0
	c = A - 192
	m.G0 = c
	*I(p.Add(a, base.MemoryEA32(m, u(c), 172, 176))) = l1
	*I(p.Add(a, v(u(c))+12)) = l2
	Fn46643(m, c+24, l0+16, l2, 9958345, c+12, c+184)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	D = *I(p.Add(a, v(u(c))+24))
	*I(p.Add(a, base.MemoryEA32(m, u(D), 28, 32))) = l1
	d = Fn23158(m, c+24)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA32(m, u(l2), 4, 8)))
	e = i(*S(p.Add(a, base.MemoryEA32(m, u(l2), 11, 12))))
	G = base.B2i32(e < 0)
	if e < 0 {
		goto d
	}
	n = e
e:
	if n != 1 {
		goto c
	}
	H = *I(p.Add(a, u(l2)))
	if e < 0 {
		goto f
	}
	o = l2
g:
	K = i(*B(p.Add(a, base.MemoryEA32(m, u(o), 0, 1))))
	if K != 42 {
		goto c
	}
	L = Fn9639(m, d+8, 1553898, 3)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
h:
	y = 12
	Fn23159(m, c+y, d+y, c+184)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA32(m, u(c), 180, 184))) = c + 172
	Fn46644(m, c+184, l0+28, c+172, 9958345, c+180, c+179)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto i
	}
	l = *I(p.Add(a, base.MemoryEA32(m, u(c), 184, 188)))
	z = l + 20
	au = i(*S(p.Add(a, base.MemoryEA32(m, u(l), 31, 32))))
	if -1 < au {
		goto j
	}
	av = *I(p.Add(a, base.MemoryEA32(m, u(z), 0, 4)))
	Fn9058(m, av)
	a = m.M
j:
	aF = *J(p.Add(a, v(u(c))+12))
	*J(p.Add(a, base.MemoryEA32(m, u(z), 0, 8))) = aF
	aw = *I(p.Add(a, base.MemoryEA32(m, u(c+20), 0, 4)))
	*I(p.Add(a, base.MemoryEA32(m, u(l+28), 0, 4))) = aw
	*I(p.Add(a, base.MemoryEA32(m, u(d), 64, 68))) = 10274716
	*I(p.Add(a, u(d))) = 10274676
	*I(p.Add(a, v(u(d))+12)) = 10275044
	*I(p.Add(a, v(u(d))+8)) = 10274696
	ax = i(*S(p.Add(a, v(u(d))+55)))
	if -1 < ax {
		goto k
	}
	ay = *I(p.Add(a, v(u(d))+44))
	Fn9058(m, ay)
	a = m.M
k:
	*I(p.Add(a, v(u(d))+12)) = 9686480
	az = Fn8423(m, d+16)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	aB = Fn8075(m, d+64)
	a = m.M
	aC = m.ExcPending
	if aC == 0 {
		m.G0 = c + 192
		return
	}
b:
	return
a:
	ar = i(m.ExcTag)
	aE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	as = Fn23160(m, d)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	{
		m.ExcTag = u(ar)
		m.ExcVals[0] = v(aE)
		m.ExcPending = 1
	}
	goto b
c:
	k = d + 8
	if l4 == 0 {
		goto l
	}
	O = 39
	*B(p.Add(a, v(u(c))+12)) = b(O)
	P = Fn9639(m, k, c+12, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, base.MemoryEA32(m, u(l3), 0, 4)))
	f = i(*S(p.Add(a, base.MemoryEA32(m, u(l3), 11, 12))))
	T = base.B2i32(f < 0)
	if f < 0 {
		goto m
	}
	q = l3
n:
	U = *I(p.Add(a, v(u(l3))+4))
	if f < 0 {
		goto o
	}
	r = f
p:
	V = Fn9639(m, P, q, r)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = 39
	*B(p.Add(a, v(u(c))+12)) = b(X)
	Y = Fn9639(m, V, c+12, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
q:
	af = Fn9639(m, k, 1529939, 4)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *I(p.Add(a, u(l2)))
	h = i(*S(p.Add(a, v(u(l2))+11)))
	ai = base.B2i32(h < 0)
	if h < 0 {
		goto r
	}
	w = l2
s:
	aj = *I(p.Add(a, v(u(l2))+4))
	if h < 0 {
		goto t
	}
	x = h
u:
	ak = Fn9639(m, af, w, x)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto h
d:
	n = F
	goto e
f:
	o = H
	goto g
l:
	aa = *I(p.Add(a, base.MemoryEA32(m, u(l3), 0, 4)))
	g = i(*S(p.Add(a, base.MemoryEA32(m, u(l3), 11, 12))))
	ab = base.B2i32(g < 0)
	if g < 0 {
		goto v
	}
	s = l3
w:
	ac = *I(p.Add(a, v(u(l3))+4))
	if g < 0 {
		goto x
	}
	t = g
y:
	ad = Fn9639(m, k, s, t)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto q
m:
	q = R
	goto n
o:
	r = U
	goto p
v:
	s = aa
	goto w
x:
	t = ac
	goto y
r:
	w = ah
	goto s
t:
	x = aj
	goto u
i:
	ao = i(m.ExcTag)
	aD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ap = i(*S(p.Add(a, base.MemoryEA32(m, u(c), 23, 24))))
	if -1 < ap {
		goto z
	}
	aq = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, aq)
	a = m.M
z:
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(aD)
		m.ExcPending = 1
	}
	goto a
}
func Fn51248(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, o, q, am, r, s, an, t, w, ao, x, ap, y, z, aq, A i
	var C, ar, E, as, F, G, at, c, H, K, au, L, N, av, aw, O i
	var P, ax, Q, R, ay, S, k, e, T, az, aA, U, aB, V, aC, W i
	var l, g, X, aD, Y, aE, aF, Z, aG, aH, aI, aa, ab, aJ, ac, ad i
	var ae, aK, af, ag, ah, ai, aj i
	var aL, n, aM, aN, aO, aP, aQ, aR, aS, f, aT, aU, aV, aW, aX, aY j
	var aZ, a0, ak, a1, a2, al, a3 j
	var a4, a5 d
	h = 0
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = aL
	o = 8
	q = l1 + o
	am = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+o)), 0, 4))) = am
	n = 0
	*J(p.Add(a, u(l1))) = n
	*I(p.Add(a, u(q))) = h
	r = 24
	s = l1 + r
	an = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+r)), 0, 4))) = an
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = aM
	*J(p.Add(a, v(u(l1))+16)) = n
	*I(p.Add(a, u(s))) = h
	t = 40
	w = l1 + t
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+t)), 0, 4))) = ao
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = aN
	*J(p.Add(a, v(u(l1))+32)) = n
	*I(p.Add(a, u(w))) = h
	x = 56
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(l1+x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+x)), 0, 8))) = aO
	aP = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = aP
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 1))) = b(ap)
	y = 76
	z = l1 + y
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+y)), 0, 4))) = aq
	aQ = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 68, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 8))) = aQ
	*J(p.Add(a, v(u(l1))+68)) = n
	*I(p.Add(a, u(z))) = h
	A = 88
	C = l1 + A
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+A)), 0, 4))) = ar
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8))) = aR
	*J(p.Add(a, v(u(l1))+80)) = n
	*I(p.Add(a, u(C))) = h
	E = 96
	base.MemoryCopy(m, l0+E, l1+E, i(64))
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 1))) = b(as)
	F = 172
	G = l1 + F
	at = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+F)), 0, 4))) = at
	aS = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 164, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 8))) = aS
	c = 0
	*I(p.Add(a, u(G))) = c
	f = 0
	*J(p.Add(a, v(u(l1))+164)) = f
	H = 184
	K = l1 + H
	au = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+H)), 0, 4))) = au
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 176, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 8))) = aT
	*J(p.Add(a, v(u(l1))+176)) = f
	*I(p.Add(a, u(K))) = c
	L = 200
	N = l1 + L
	av = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+L)), 0, 4))) = av
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 192, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 8))) = aU
	*J(p.Add(a, v(u(l1))+192)) = f
	*I(p.Add(a, u(N))) = c
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 216, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 1))) = b(aw)
	a4 = *D(p.Add(a, v(u(l1))+208))
	*D(p.Add(a, v(u(l0))+208)) = a4
	O = 228
	P = l1 + O
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+O)), 0, 4))) = ax
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 220, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 8))) = aV
	*J(p.Add(a, v(u(l1))+220)) = f
	*I(p.Add(a, u(P))) = c
	Q = 240
	R = l1 + Q
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+Q)), 0, 4))) = ay
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 232, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 8))) = aW
	*J(p.Add(a, v(u(l1))+232)) = f
	*I(p.Add(a, u(R))) = c
	S = 248
	k = l0 + S
	e = l1 + S
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = aX
	af = 256
	T = l1 + af
	az = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+af)), 0, 4))) = az
	*I(p.Add(a, u(T))) = c
	*J(p.Add(a, u(e))) = f
	a5 = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8))) = a5
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 1))) = b(aA)
	ag = 284
	U = l1 + ag
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+ag)), 0, 4))) = aB
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 8))) = aY
	*J(p.Add(a, v(u(e))+28)) = f
	*I(p.Add(a, u(U))) = c
	ah = 296
	V = l1 + ah
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+ah)), 0, 4))) = aC
	aZ = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 8))) = aZ
	*J(p.Add(a, v(u(e))+40)) = f
	*I(p.Add(a, u(V))) = c
	W = 304
	l = l0 + W
	g = l1 + W
	X = 0
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(aD)
	ai = 316
	Y = l1 + ai
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+ai)), 0, 4))) = aE
	a0 = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 8))) = a0
	*I(p.Add(a, u(Y))) = X
	ak = 0
	*J(p.Add(a, v(u(g))+4)) = ak
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 1))) = b(aF)
	aj = 332
	Z = l1 + aj
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+aj)), 0, 4))) = aG
	a1 = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 8))) = a1
	*J(p.Add(a, v(u(g))+20)) = ak
	*I(p.Add(a, u(Z))) = X
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 32, 1))) = b(aH)
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 340, 1))) = b(aI)
	aa = 352
	ab = l1 + aa
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+aa)), 0, 4))) = aJ
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 344, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 344, 8))) = a2
	al = 0
	*J(p.Add(a, v(u(l1))+344)) = al
	ac = 0
	*I(p.Add(a, u(ab))) = ac
	ad = 364
	ae = l1 + ad
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+ad)), 0, 4))) = aK
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 356, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 356, 8))) = a3
	*J(p.Add(a, v(u(l1))+356)) = al
	*I(p.Add(a, u(ae))) = ac
	return l0
}
func Fn52540(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var au, c, W, av, d, aw, ax, ay, az, aA, w, x, X, Y, y, o i
	var e, q, Z, aB, aa, aC, ab, ac, t, r, aD, b, aE, aF, aG, aH i
	var ad, aI, aJ, z, ae, af, f, ag, ah, ai, A, B, h, aK, aL, aM i
	var aj, aN, aO, aP, aQ, aR, ak, aS, l, al, C, am, D, an, aT, E i
	var aU, F, G, aV, H, ao, K, aW, aX, aY, L, aZ, N, O, P, a0 i
	var Q, ap, s, a1, a2, a3, g, a4, n, a5, a6, a7, a8, a9, aq, R i
	var T, ba, U, ar, as, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl i
	var bm, bn, bo, bp, bq, br, bs, bt, at, bu, bv, V i
	var bw, bx, by, bz j
	_, _, _, _, _, _ = aF, aN, a7, a9, bn, br
	au = m.G0
	c = au - 16
	m.G0 = c
	W = Fn9012(m, 64)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto d
	}
	d = Fn52530(m, W, l1, l0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto m
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	if ay == 0 {
		goto e
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4)))
	aA = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 63, 1))))
	if aA < 0 {
		goto n
	}
	w = d + 52
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = w
	x = 18402920
	X = *I(p.Add(a, base.MemoryEA(m, 18402916, 4, 4)))
	if X != 0 {
		goto p
	}
	t = x
	r = x
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = t
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if aD != 0 {
		goto e
	}
	b = Fn9012(m, 24)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = d
	*I(p.Add(a, v(u(b))+16)) = w
	aF = 18402916
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*J(p.Add(a, u(b))) = 0
	*I(p.Add(a, v(u(b))+8)) = aG
	*I(p.Add(a, u(r))) = b
	aH = *I(p.Add(a, k[59]))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	if ad == 0 {
		goto q
	}
	*I(p.Add(a, k[59])) = ad
q:
	aI = *I(p.Add(a, k[60]))
	Fn13373(m, aI, b)
	a = m.M
	aJ = *I(p.Add(a, base.MemoryEA(m, 18402916, 8, 4)))
	*I(p.Add(a, k[61])) = aJ + 1
	z = *I(p.Add(a, v(u(d))+36))
	ae = *I(p.Add(a, base.MemoryEA(m, 0, 18402932, 4)))
	if ae != 0 {
		goto r
	}
	af = 18402932
	A = af
	B = af
g:
	h = Fn9012(m, 24)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4))) = d
	*I(p.Add(a, v(u(h))+16)) = z
	*I(p.Add(a, v(u(h))+8)) = A
	aL = 0
	aM = *I(p.Add(a, k[62]))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4)))
	if aj == aL {
		goto s
	}
	*I(p.Add(a, k[62])) = aj
s:
	aN = 0
	aO = *I(p.Add(a, k[63]))
	Fn13373(m, aO, h)
	a = m.M
	aP = *I(p.Add(a, base.MemoryEA(m, 0, 18402936, 4)))
	*I(p.Add(a, k[64])) = aP + 1
t:
	aQ = *I(p.Add(a, v(u(d))+40))
	aR = i(*S(p.Add(a, v(u(d))+51)))
	if aR < 0 {
		goto u
	}
	ak = d + 40
v:
	*I(p.Add(a, v(u(c))+4)) = ak
	aS = 18402916
	l = c + 12
	al = c + 8
	C = c + 4
	am = 18402920
	if b == am {
		goto w
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	an = *I(p.Add(a, v(u(b))+16))
	aT = Fn9471(m, D, an)
	a = m.M
	if -1 < aT {
		goto x
	}
w:
	E = *I(p.Add(a, u(b)))
	aU = *I(p.Add(a, k[59]))
	if b == aU {
		L = b
		goto y
	}
	if E != 0 {
		goto z
	}
	F = b
A:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if F == aV {
		F = G
		goto A
	}
	K = G
B:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	aY = Fn9471(m, aW, aX)
	a = m.M
	if -1 < aY {
		goto i
	}
	L = K
y:
	if E != 0 {
		goto C
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = b
	g = b
a:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if a4 != 0 {
		goto D
	}
	n = Fn9012(m, 24)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4))) = d
	bq = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(n))+16)) = bq
	br = 18402916
	bs = *I(p.Add(a, v(u(c))+12))
	*J(p.Add(a, u(n))) = 0
	*I(p.Add(a, v(u(n))+8)) = bs
	*I(p.Add(a, u(g))) = n
	bt = *I(p.Add(a, k[59]))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 4)))
	if at == 0 {
		goto E
	}
	*I(p.Add(a, k[59])) = at
E:
	bu = *I(p.Add(a, k[60]))
	Fn13373(m, bu, n)
	a = m.M
	bv = *I(p.Add(a, k[61]))
	*I(p.Add(a, k[61])) = bv + 1
D:
	V = 0
j:
	m.G0 = c + 16
	return V
d:
	bm = i(m.ExcTag)
	bz = j(m.ExcVals[0])
	m.ExcPending = 0
	if bm == 0 {
		goto F
	}
	m.ExcPending = 1
c:
	return 0
m:
	ax = i(m.ExcTag)
	bw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, W, 64)
	a = m.M
	{
		m.ExcTag = u(ax)
		m.ExcVals[0] = v(bw)
		m.ExcPending = 1
	}
	goto d
b:
	bi = i(m.ExcTag)
	by = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 4, 4)))
	m.T0[bk].(func(*base.Module, i))(m, d)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto c
	}
	{
		m.ExcTag = u(bi)
		m.ExcVals[0] = v(by)
		m.ExcPending = 1
	}
	goto d
e:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 4, 4)))
	m.T0[bg].(func(*base.Module, i))(m, d)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto c
	}
	V = 1
	goto j
n:
	w = az
	goto o
p:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	o = x
	q = X
	y = o
	e = q
k:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	aB = Fn9471(m, Y, Z)
	a = m.M
	if -1 < aB {
		goto G
	}
	aa = *I(p.Add(a, u(e)))
	if aa != 0 {
		o = e
		q = aa
		y = o
		e = q
		goto k
	}
	t = e
	r = e
	goto f
H:
	t = e
	r = ab
	goto f
G:
	aC = Fn9471(m, Z, Y)
	a = m.M
	if -1 < aC {
		t = e
		r = y
		goto f
	}
	ab = e + 4
	ac = *I(p.Add(a, v(u(e))+4))
	if ac != 0 {
		o = ab
		q = ac
		y = o
		e = q
		goto k
	}
	goto H
h:
	a6 = i(m.ExcTag)
	bx = j(m.ExcVals[0])
	m.ExcPending = 0
	if a6 == 0 {
		goto I
	}
	m.ExcPending = 1
	goto b
r:
	f = ae
l:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	if u(ag) <= u(z) {
		goto J
	}
	ah = *I(p.Add(a, u(f)))
	if ah != 0 {
		f = ah
		goto l
	}
	A = f
	B = f
	goto g
K:
	A = f
	B = f + 4
	goto g
J:
	if u(z) <= u(ag) {
		goto t
	}
	ai = *I(p.Add(a, v(u(f))+4))
	if ai != 0 {
		f = ai
		goto l
	}
	goto K
u:
	ak = aQ
	goto v
L:
	*I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = b
	g = al
	goto a
i:
	a3 = Fn52541(m, aS, l, C)
	a = m.M
	g = a3
	goto a
x:
	aZ = Fn9471(m, an, D)
	a = m.M
	if -1 < aZ {
		goto L
	}
	N = *I(p.Add(a, v(u(b))+4))
	if N != 0 {
		goto M
	}
	O = b
N:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if O != a0 {
		O = P
		goto N
	}
	s = P
O:
	if s == am {
		goto P
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	a2 = Fn9471(m, D, a1)
	a = m.M
	if -1 < a2 {
		goto i
	}
P:
	if N != 0 {
		goto Q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = b
	g = b + 4
	goto a
z:
	H = E
R:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	if ao != 0 {
		H = ao
		goto R
	}
	K = H
	goto B
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = L
	g = L + 4
	goto a
M:
	Q = N
S:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if ap != 0 {
		Q = ap
		goto S
	}
	s = Q
	goto O
Q:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = s
	g = s
	goto a
I:
	m.G0 = c
	a7 = Fn9042(m, i(bx))
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	a9 = 18402916
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if aq != 0 {
		goto T
	}
	R = b
U:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	if R != ba {
		R = T
		goto U
	}
	as = T
V:
	bb = *I(p.Add(a, base.MemoryEA(m, 18402916, 0, 4)))
	if bb != b {
		goto W
	}
	*I(p.Add(a, k[59])) = as
W:
	bc = *I(p.Add(a, base.MemoryEA(m, 18402916, 8, 4)))
	*I(p.Add(a, k[61])) = bc + -1
	bd = *I(p.Add(a, k[60]))
	Fn15374(m, bd, b)
	a = m.M
	Fn9018(m, b, 24)
	a = m.M
	Fn9043(m)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	goto e
T:
	U = aq
X:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	if ar != 0 {
		U = ar
		goto X
	}
	as = U
	goto V
F:
	m.G0 = c
	bn = Fn9042(m, i(bz))
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto c
	}
	Fn9043(m)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto c
	}
	V = 1
	goto j
}
func Fn52557(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var w, a5, c, f, a6, Z, g, h, a7, x, k, aa, K, ab, ac, L i
	var a8, a9, ad, ae, af, ag, y, z, ah, ai, aj, ak, ba, A, l, al i
	var N, am, an, O, bb, bc, ao, ap, aq, bd, C, n, ar, P, as, at i
	var Q, be, bf, au, av, aw, bg, D, o, ax, R, ay, az, S, bh, bi i
	var aA, aB, aC, bj, aD, aE, aF, bk, E, q, aG, T, aH, aI, V, bl i
	var bm, aJ, aK, aL, bn, aM, r, s, F, G, aN, bo, aO, d, e i
	var aP, aQ, aR, bp, H, aS, bq, aT, aU, aV, br, W, aW, aX, aY, bs j
	var X, aZ, a0, bt, t, a1, a2, bu, Y, a3, bv, a4 j
	_ = bo
	w = 0
	a5 = m.G0
	c = a5 - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = w
	*I(p.Add(a, v(u(c))+4)) = l2
	*I(p.Add(a, u(c))) = l2
	aP = base.I64_extend_i32_u(l3)
	*J(p.Add(a, v(u(c))+16)) = aP
	*J(p.Add(a, v(u(c))+8)) = aP
	f = 1
	if l3 == w {
		d = w
		e = f
		goto a
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 56, 4)))
	if a6 != 40 {
		d = w
		e = f
		goto a
	}
	Z = 0
	g = Z
	h = Z
i:
	a7 = m.G0
	x = a7 - 16
	m.G0 = x
	k = *I(p.Add(a, v(u(c))+4))
	aa = *I(p.Add(a, u(c)))
	if u(k) < u(aa) {
		goto j
	}
	aQ = *J(p.Add(a, v(u(c))+16))
	aR = base.I64_extend_i32_s(k - aa)
	if aQ != aR {
		goto k
	}
j:
	*I(p.Add(a, v(u(c))+24)) = 163899
	H = 0
c:
	m.G0 = x + 16
	a8 = *I(p.Add(a, v(u(c))+24))
	if a8 == 0 {
		goto l
	}
	a9 = *I(p.Add(a, v(u(c))+16))
	ad = *I(p.Add(a, v(u(c))+4))
	ae = *I(p.Add(a, u(c)))
	if u(ad) < u(ae) {
		goto m
	}
	af = ad - ae
n:
	d = af
	e = f
a:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(e)
	*I(p.Add(a, u(l0))) = d
	m.G0 = c + 32
	return
o:
	if u(F) < u(G) {
		goto p
	}
	aO = aN
q:
	d = aO
	e = f
	goto a
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4))) = k
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if K == 253 {
		goto r
	}
	ab = 9
s:
	if K == 252 {
		goto t
	}
	ac = ab
u:
	if u(K) < 252 {
		goto v
	}
	L = ac
w:
	if !(v(base.I64_extend_i32_u(L)) <= v(aQ-aR)) {
		*I(p.Add(a, v(u(c))+24)) = 163899
		H = 0
		goto c
	}
	bp = Fn52249(m, x+12)
	a = m.M
	*I(p.Add(a, v(u(c))+4)) = k + L
	H = bp
	goto c
r:
	ab = 4
	goto s
t:
	ac = 3
	goto u
v:
	L = 1
	goto w
l:
	if H != 0 {
		goto x
	}
	ag = 1
	aS = *J(p.Add(a, v(u(c))+16))
	y = *I(p.Add(a, u(c)))
	z = *I(p.Add(a, v(u(c))+4))
	if g&h&ag != 0 {
		goto y
	}
	ai = z - y
	aj = ag
z:
	if u(z) < u(y) {
		goto A
	}
	ak = ai
B:
	d = ak
	e = aj
	goto a
m:
	af = a9
	goto n
x:
	ba = m.G0
	A = ba - 16
	m.G0 = A
	l = *I(p.Add(a, v(u(c))+4))
	al = *I(p.Add(a, u(c)))
	if u(l) < u(al) {
		goto C
	}
	aU = *J(p.Add(a, v(u(c))+16))
	aV = base.I64_extend_i32_s(l - al)
	if aU != aV {
		goto D
	}
C:
	*I(p.Add(a, v(u(c))+24)) = 163899
	W = 0
d:
	m.G0 = A + 16
	bb = *I(p.Add(a, v(u(c))+24))
	if bb == 0 {
		goto E
	}
	bc = *I(p.Add(a, v(u(c))+16))
	ao = *I(p.Add(a, v(u(c))+4))
	ap = *I(p.Add(a, u(c)))
	if u(ao) < u(ap) {
		goto F
	}
	aq = ao - ap
G:
	d = aq
	e = f
	goto a
y:
	bq = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 104, 8)))
	ah = z - y
	if u(z) < u(y) {
		goto H
	}
	aT = aS - base.I64_extend_i32_s(ah)
I:
	ai = ah
	aj = base.B2i32(v(aT) < v(bq))
	goto z
H:
	aT = 0
	goto I
A:
	ak = base.I32_wrap_i64(aS)
	goto B
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4))) = l
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if N == 253 {
		goto J
	}
	am = 9
K:
	if N == 252 {
		goto L
	}
	an = am
M:
	if u(N) < 252 {
		goto N
	}
	O = an
O:
	if !(v(base.I64_extend_i32_u(O)) <= v(aU-aV)) {
		*I(p.Add(a, v(u(c))+24)) = 163899
		W = 0
		goto d
	}
	br = Fn52249(m, A+12)
	a = m.M
	*I(p.Add(a, v(u(c))+4)) = l + O
	W = br
	goto d
J:
	am = 4
	goto K
L:
	an = 3
	goto M
N:
	O = 1
	goto O
E:
	aW = H + -1
	if 2 < v(aW) {
		goto P
	}
	switch base.I32_wrap_i64(aW) {
	default:
	case 1:
		goto Q
	case 2:
		goto R
	}
	bd = m.G0
	C = bd - 16
	m.G0 = C
	n = *I(p.Add(a, v(u(c))+4))
	ar = *I(p.Add(a, u(c)))
	if u(n) < u(ar) {
		goto S
	}
	aX = *J(p.Add(a, v(u(c))+16))
	aY = base.I64_extend_i32_s(n - ar)
	if aX != aY {
		goto T
	}
S:
	*I(p.Add(a, v(u(c))+24)) = 163899
	X = 0
e:
	m.G0 = C + 16
	be = *I(p.Add(a, v(u(c))+24))
	if be == 0 {
		goto U
	}
	bf = *I(p.Add(a, v(u(c))+16))
	au = *I(p.Add(a, v(u(c))+4))
	av = *I(p.Add(a, u(c)))
	if u(au) < u(av) {
		goto V
	}
	aw = au - av
W:
	d = aw
	e = f
	goto a
F:
	aq = bc
	goto G
b:
	F = *I(p.Add(a, v(u(c))+4))
	G = *I(p.Add(a, u(c)))
	aN = F - G
	a4 = *J(p.Add(a, v(u(c))+16))
	bo = base.B2i32(u(F) < u(G))
	if u(F) < u(G) {
		goto X
	}
	if a4 != base.I64_extend_i32_s(aN) {
		g = r
		h = s
		goto i
	}
X:
	goto o
P:
	bn = *I(p.Add(a, v(u(c))+4))
	aM = *I(p.Add(a, u(c)))
	a3 = W + base.I64_extend_i32_s(bn-aM)
	bv = *J(p.Add(a, v(u(c))+16))
	if v(a3) < v(bv) {
		goto Y
	}
	*I(p.Add(a, v(u(c))+24)) = 163862
	r = g
	s = h
	goto b
R:
	bk = m.G0
	E = bk - 16
	m.G0 = E
	q = *I(p.Add(a, v(u(c))+4))
	aG = *I(p.Add(a, u(c)))
	if u(q) < u(aG) {
		goto Z
	}
	a1 = *J(p.Add(a, v(u(c))+16))
	a2 = base.I64_extend_i32_s(q - aG)
	if a1 != a2 {
		goto aa
	}
Z:
	*I(p.Add(a, v(u(c))+24)) = 163899
	Y = 0
f:
	m.G0 = E + 16
	bl = *I(p.Add(a, v(u(c))+24))
	if bl == 0 {
		goto ab
	}
	bm = *I(p.Add(a, v(u(c))+16))
	aJ = *I(p.Add(a, v(u(c))+4))
	aK = *I(p.Add(a, u(c)))
	if u(aJ) < u(aK) {
		goto ac
	}
	aL = aJ - aK
ad:
	d = aL
	e = f
	goto a
Q:
	bg = m.G0
	D = bg - 16
	m.G0 = D
	o = *I(p.Add(a, v(u(c))+4))
	ax = *I(p.Add(a, u(c)))
	if u(o) < u(ax) {
		goto ae
	}
	aZ = *J(p.Add(a, v(u(c))+16))
	a0 = base.I64_extend_i32_s(o - ax)
	if aZ != a0 {
		goto af
	}
ae:
	*I(p.Add(a, v(u(c))+24)) = 163899
	t = 0
g:
	m.G0 = D + 16
	bh = *I(p.Add(a, v(u(c))+24))
	if bh == 0 {
		goto ag
	}
	bi = *I(p.Add(a, v(u(c))+16))
	aA = *I(p.Add(a, v(u(c))+4))
	aB = *I(p.Add(a, u(c)))
	if u(aA) < u(aB) {
		goto ah
	}
	aC = aA - aB
ai:
	d = aC
	e = f
	goto a
T:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 4))) = n
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if P == 253 {
		goto aj
	}
	as = 9
ak:
	if P == 252 {
		goto al
	}
	at = as
am:
	if u(P) < 252 {
		goto an
	}
	Q = at
ao:
	if !(v(base.I64_extend_i32_u(Q)) <= v(aX-aY)) {
		*I(p.Add(a, v(u(c))+24)) = 163899
		X = 0
		goto e
	}
	bs = Fn52249(m, C+12)
	a = m.M
	*I(p.Add(a, v(u(c))+4)) = n + Q
	X = bs
	goto e
aj:
	as = 4
	goto ak
al:
	at = 3
	goto am
an:
	Q = 1
	goto ao
U:
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 104, 8))) = X
	r = 1
	s = h
	goto b
V:
	aw = bf
	goto W
af:
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4))) = o
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if R == 253 {
		goto ap
	}
	ay = 9
aq:
	if R == 252 {
		goto ar
	}
	az = ay
as:
	if u(R) < 252 {
		goto at
	}
	S = az
au:
	if !(v(base.I64_extend_i32_u(S)) <= v(aZ-a0)) {
		*I(p.Add(a, v(u(c))+24)) = 163899
		t = 0
		goto g
	}
	bt = Fn52249(m, D+12)
	a = m.M
	*I(p.Add(a, v(u(c))+4)) = o + S
	t = bt
	goto g
ap:
	ay = 4
	goto aq
ar:
	az = 3
	goto as
at:
	S = 1
	goto au
ag:
	if t == 0 {
		goto h
	}
	if t == 255 {
		goto h
	}
	bj = *I(p.Add(a, v(u(c))+16))
	aD = *I(p.Add(a, v(u(c))+4))
	aE = *I(p.Add(a, u(c)))
	if u(aD) < u(aE) {
		goto av
	}
	aF = aD - aE
aw:
	d = aF
	e = f
	goto a
ah:
	aC = bi
	goto ai
h:
	*U(p.Add(a, base.MemoryEA(m, v(u(l4)), 112, 4))) = u(t)
	r = g
	s = 1
	goto b
av:
	aF = bj
	goto aw
aa:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4))) = q
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if T == 253 {
		goto ax
	}
	aH = 9
ay:
	if T == 252 {
		goto az
	}
	aI = aH
aA:
	if u(T) < 252 {
		goto aB
	}
	V = aI
aC:
	if !(v(base.I64_extend_i32_u(V)) <= v(a1-a2)) {
		*I(p.Add(a, v(u(c))+24)) = 163899
		Y = 0
		goto f
	}
	bu = Fn52249(m, E+12)
	a = m.M
	*I(p.Add(a, v(u(c))+4)) = q + V
	Y = bu
	goto f
ax:
	aH = 4
	goto ay
az:
	aI = 3
	goto aA
aB:
	V = 1
	goto aC
ab:
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 120, 8))) = Y
	r = g
	s = h
	goto b
ac:
	aL = bm
	goto ad
Y:
	*I(p.Add(a, v(u(c))+4)) = aM + base.I32_wrap_i64(a3)
	r = g
	s = h
	goto b
p:
	aO = base.I32_wrap_i64(a4)
	goto q
}
func Fn52618(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) {
	a := m.M
	var D, d, l, E, F, G, H, K, L, N, O, P, Q, R, T, U i
	var n, V, W, X, o, q, r, s, f, Y, g, t, e, w, h, k i
	var c, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, x, aj, y, ak, al i
	var am, an, ao, ap, aq, ar, as, at, au, av i
	var aw, z, ax, A, C, ay, az, aA j
	_, _, _, _, _ = R, aa, ad, as, au
	D = m.G0
	d = D - 192
	m.G0 = d
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	if l2 == 0 {
		goto d
	}
	if l != l2 {
		goto d
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 32, 4)))
	m.T0[E].(func(*base.Module, i))(m, l3+24)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	m.G0 = d + 192
	return
d:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 372, 1))))
	if G != 0 {
		goto b
	}
	H = i(*B(p.Add(a, v(u(l0))+180)))
	if H&1 != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = d + 16
	K = Fn52597(m, l0+8, d+12)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+196)) = l
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8)))
	if l1 != aw {
		goto e
	}
	N = i(*B(p.Add(a, v(u(l0))+372)))
	if N != 0 {
		goto e
	}
	O = i(*B(p.Add(a, v(u(l0))+180)))
	if O&1 == 0 {
		goto f
	}
e:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 32, 4)))
	m.T0[P].(func(*base.Module, i))(m, l3+24)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		goto b
	}
a:
	return
f:
	*I(p.Add(a, v(u(d))+12)) = d + 16
	R = Fn52597(m, K, d+12)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = i(*B(p.Add(a, v(u(l0))+180)))
	if U != 0 {
		goto b
	}
	n = *I(p.Add(a, v(u(l0))+196))
	V = *I(p.Add(a, v(u(l0))+200))
	W = *I(p.Add(a, v(u(l0))+192))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*J(p.Add(a, v(u(d))+16)) = 0
	o = W + n
	q = V - n
	r = 16
	s = d + r
	f = 0
	Y = m.G0
	g = Y - r
	if q == f {
		h = f
		goto c
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	e = base.I32_ctz(t ^ -1)
	if u(q) <= u(e) {
		h = f
		goto c
	}
	w = e + 1
	z = base.I64_extend_i32_u(i(u(t) >> (uint(w) % 32)))
	if e != 0 {
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = z
	k = 1
h:
	A = *J(p.Add(a, v(u(d))+16))
	C = 1
	*J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8))) = j(v(A)>>(uint(C)%64)) ^ (0 - A&C)
	if k != 0 {
		goto i
	}
	c = Fn43633(m, d+16, 273571, 244891, 39, 304227)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 8))) = 0
	aa = Fn8150(m, l0+16, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto j
	}
	ag = i(*S(p.Add(a, v(u(l0))+175)))
	if -1 < ag {
		goto k
	}
	ah = *I(p.Add(a, v(u(l0))+164))
	ai = *I(p.Add(a, v(u(l0))+172))
	Fn9018(m, ah, ai&2147483647)
	a = m.M
k:
	az = *J(p.Add(a, v(u(c))+148))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+164)), 0, 8))) = az
	x = 0
	*B(p.Add(a, v(u(c))+148)) = b(x)
	aj = *I(p.Add(a, v(u(c))+160))
	*I(p.Add(a, v(u(l0))+176)) = aj
	aA = *J(p.Add(a, v(u(c))+168))
	*J(p.Add(a, v(u(l0))+184)) = aA
	y = *I(p.Add(a, base.MemoryEA(m, 0, 9687200, 4)))
	*I(p.Add(a, u(c))) = y
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(c+156)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+172)), 0, 4))) = ak
	*B(p.Add(a, v(u(c))+159)) = b(x)
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+164)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+180)), 0, 1))) = b(al)
	am = *I(p.Add(a, base.MemoryEA(m, v(u(y+-12)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, 32, 9687200, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+am)), 0, 4))) = an
	*I(p.Add(a, v(u(c))+12)) = 9686584
	ao = *I(p.Add(a, base.MemoryEA(m, 36, 9687200, 4)))
	*I(p.Add(a, v(u(c))+8)) = ao
	ap = i(*S(p.Add(a, v(u(c))+55)))
	if -1 < ap {
		goto l
	}
	aq = *I(p.Add(a, v(u(c))+44))
	ar = *I(p.Add(a, v(u(c))+52))
	Fn9018(m, aq, ar&2147483647)
	a = m.M
l:
	*I(p.Add(a, v(u(c))+12)) = 9686480
	as = Fn8423(m, c+16)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = Fn8075(m, c+64)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
c:
	k = h
	goto h
g:
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = 0
	if e == 0 {
		goto m
	}
	base.MemoryCopy(m, g+8, o+1, e)
m:
	ax = *J(p.Add(a, v(u(g))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = ax<<(uint(base.I64_extend_i32_u(i(u(e+8)>>4)-e+7))%64) | z
	h = w
	goto c
i:
	af = *I(p.Add(a, v(u(l0))+196))
	*I(p.Add(a, v(u(l0))+196)) = af + k
	goto b
j:
	ac = i(m.ExcTag)
	ay = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	ad = Fn43635(m, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(ay)
		m.ExcPending = 1
	}
	goto a
}
func Fn52669(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, w, W, X, Y, c, Z, l, aa, x, ab, y, e, ac, ad, z i
	var A, f, ae, n, C, af, D, E, g, ag, o, F, ah, s, G, h i
	var ai, q, H, aj, K, L, k, ak, r, N, al, O, P, am, Q, R i
	var S, T, an, ao, d, U, ap i
	var aq, V, ar, as, at, au, av j
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = t
	w = -12
	W = *I(p.Add(a, base.MemoryEA(m, v(u(t+w)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+W)), 0, 4))) = X
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
	*J(p.Add(a, v(u(l0))+4)) = 0
	Y = *I(p.Add(a, u(l0)))
	c = Y + w
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = l0 + Z
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 82, 1))))
	if aa != 1 {
		goto c
	}
	aq = *J(p.Add(a, v(u(l))+24))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 157, 1))))
	if v(base.I64_extend_i32_u(x)) < v(aq) {
		goto d
	}
	*I(p.Add(a, v(u(l))+32)) = 163862
e:
	y = *I(p.Add(a, u(c)))
	e = l0 + y
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	if ac != 0 {
		d = y
		goto a
	}
	ad = *I(p.Add(a, v(u(e))+12))
	z = *I(p.Add(a, v(u(e))+8))
	V = base.I64_extend_i32_s(ad-z) + 13
	ar = *J(p.Add(a, v(u(e))+24))
	if v(V) < v(ar) {
		goto f
	}
	*I(p.Add(a, v(u(e))+32)) = 163862
g:
	A = *I(p.Add(a, u(c)))
	f = l0 + A
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	if ae != 0 {
		d = A
		goto a
	}
	n = *I(p.Add(a, v(u(f))+12))
	C = *I(p.Add(a, v(u(f))+8))
	if u(n) < u(C) {
		goto h
	}
	as = *J(p.Add(a, v(u(f))+24))
	if 3 < v(as-base.I64_extend_i32_s(n-C)) {
		goto i
	}
h:
	*I(p.Add(a, v(u(f))+32)) = 163899
	D = 0
j:
	*I(p.Add(a, v(u(l0))+4)) = D
	E = *I(p.Add(a, u(c)))
	g = l0 + E
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	if ag != 0 {
		d = E
		goto a
	}
	o = *I(p.Add(a, v(u(g))+12))
	F = *I(p.Add(a, v(u(g))+8))
	if u(o) < u(F) {
		goto k
	}
	at = *J(p.Add(a, v(u(g))+24))
	if 3 < v(at-base.I64_extend_i32_s(o-F)) {
		goto l
	}
k:
	*I(p.Add(a, v(u(g))+32)) = 163899
	s = 0
m:
	*I(p.Add(a, v(u(l0))+8)) = s
	G = *I(p.Add(a, u(c)))
	h = l0 + G
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 4)))
	if ai != 0 {
		d = G
		goto a
	}
	q = *I(p.Add(a, v(u(h))+12))
	H = *I(p.Add(a, v(u(h))+8))
	if u(q) < u(H) {
		goto n
	}
	au = *J(p.Add(a, v(u(h))+24))
	if 3 < v(au-base.I64_extend_i32_s(q-H)) {
		goto o
	}
n:
	*I(p.Add(a, v(u(h))+32)) = 163899
	K = 0
p:
	*I(p.Add(a, v(u(l0))+12)) = K
	L = *I(p.Add(a, u(c)))
	k = l0 + L
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 32, 4)))
	if ak != 0 {
		d = L
		goto a
	}
	r = *I(p.Add(a, v(u(k))+12))
	N = *I(p.Add(a, v(u(k))+8))
	if u(r) < u(N) {
		goto q
	}
	av = *J(p.Add(a, v(u(k))+24))
	if av != base.I64_extend_i32_s(r-N) {
		goto r
	}
q:
	*I(p.Add(a, v(u(k))+32)) = 163899
	O = 0
s:
	P = *I(p.Add(a, u(c)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0+P)), 32, 4)))
	if am != 0 {
		d = P
		goto a
	}
	Q = O & 255
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = Q
	R = *I(p.Add(a, u(c)))
	S = l0 + R
	if 2 < u(Q) {
		goto b
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 144, 4)))
	if u(T) < u(s) {
		goto b
	}
	an = *I(p.Add(a, v(u(l0))+12))
	if u(an) <= u(T) {
		d = R
		goto a
	}
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 32, 4))) = 1121038
	ao = *I(p.Add(a, u(c)))
	d = ao
a:
	U = l0 + d
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 32, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(U)), 82, 1))) = b(base.B2i32(ap == 0))
c:
	return l0
d:
	ab = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, v(u(l))+12)) = ab + x
	goto e
f:
	*I(p.Add(a, v(u(e))+12)) = z + base.I32_wrap_i64(V)
	goto g
i:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, v(u(f))+12)) = n + 4
	D = af
	goto j
l:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	*I(p.Add(a, v(u(g))+12)) = o + 4
	s = ah
	goto m
o:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(h))+12)) = q + 4
	K = aj
	goto p
r:
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	*I(p.Add(a, v(u(k))+12)) = r + 1
	O = al
	goto s
}
func Fn53057(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, b, w, x, l, y, n, c, z, o, f, A, B, C, D, E i
	var F, G, H, K, L, N, q, d, O, r, g, P, Q, R, T, U i
	var V, W, X, Y, Z, aa, e, ab, ac, ad, ae, af, s, ag, ah, ai i
	var aj, ak, al, am, an, ao, ap, aq, h, ar, as i
	var at, au, av, aw, ax, ay j
	t = m.G0
	b = t - 64
	m.G0 = b
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18411836, 4)))
	Fn57341(m, w, b+56, b+48)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 10836904
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = l
	y = *I(p.Add(a, k[65]))
	*I(p.Add(a, v(u(b))+40)) = y
	*I(p.Add(a, v(u(b))+36)) = l
	*I(p.Add(a, v(u(b))+32)) = b + 36
	at = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8)))
	au = *J(p.Add(a, v(u(b))+48))
	n = b + 32
	c = Fn9646(m, b+12, 843877)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	o = 16
	f = Fn52206(m, o, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto e
	}
	if f == 0 {
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = at
	*I(p.Add(a, u(f))) = 9971128
	*I(p.Add(a, v(u(f))+4)) = 0
f:
	C = Fn28845(m, b+24, c, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto g
	}
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < K {
		goto h
	}
	L = *I(p.Add(a, u(c)))
	N = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, L, N&2147483647)
	a = m.M
h:
	q = 1
	if C != 0 {
		h = q
		goto c
	}
	d = Fn9646(m, b+12, 76103)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	r = 16
	g = Fn52206(m, r, r)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto i
	}
	if g == 0 {
		goto j
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = au
	*I(p.Add(a, u(g))) = 9971128
	*I(p.Add(a, v(u(g))+4)) = 0
j:
	R = Fn28845(m, b+24, d, g)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto k
	}
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < Y {
		goto l
	}
	Z = *I(p.Add(a, u(d)))
	aa = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, Z, aa&2147483647)
	a = m.M
l:
	if R != 0 {
		h = q
		goto c
	}
	e = Fn9646(m, b+12, 11149128)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *I(p.Add(a, v(u(b))+24))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 24, 4)))
	ae = m.T0[ad].(func(*base.Module, i) i)(m, b+24)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto d
	}
	s = Fn28845(m, l1, e, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto d
	}
	ao = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < ao {
		h = s
		goto c
	}
	ap = *I(p.Add(a, u(e)))
	aq = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, ap, aq&2147483647)
	a = m.M
	h = s
c:
	ar = *I(p.Add(a, v(u(b))+36))
	Fn15689(m, n, ar)
	a = m.M
	as = m.ExcPending
	if as == 0 {
		m.G0 = b + 64
		return h
	}
b:
	return 0
a:
	al = i(m.ExcTag)
	ay = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	am = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	Fn15689(m, n, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(ay)
		m.ExcPending = 1
	}
	goto b
e:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	E = i(m.ExcTag)
	av = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < F {
		goto m
	}
	G = *I(p.Add(a, u(c)))
	H = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, G, H&2147483647)
	a = m.M
m:
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(av)
		m.ExcPending = 1
	}
	goto a
i:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	U = i(m.ExcTag)
	aw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < V {
		goto n
	}
	W = *I(p.Add(a, u(d)))
	X = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, W, X&2147483647)
	a = m.M
n:
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(aw)
		m.ExcPending = 1
	}
	goto a
d:
	ah = i(m.ExcTag)
	ax = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < ai {
		goto o
	}
	aj = *I(p.Add(a, u(e)))
	ak = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, aj, ak&2147483647)
	a = m.M
o:
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(ax)
		m.ExcPending = 1
	}
	goto a
}
func Fn53985(m *base.Module) {
	a := m.M
	var O, P, b, t, Q, R, w, x, S, T, h, y, V, W, l, z i
	var X, Y, n, A, Z, aa, c, ab, ac, o, q, ad, ae, B, r, C i
	var af, ag, d, D, ah, ai, s, e, E, F, aj, G, f, H, K, L i
	var ak, al, am, an, ao, g, ap, aq, ar, as, at, au, av, aw, ax, ay i
	var az, aA, aB, aC, aD, N, aE, aF, aG, aH, aI i
	var aJ j
	_, _, _ = at, ay, aE
	O = 0
	P = m.G0
	b = P - 16
	m.G0 = b
	t = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	if t == O {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 4790
	*I(p.Add(a, v(u(b))+8)) = 505635
	aJ = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = aJ
	Fn52839(m, t, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = 0
	w = *I(p.Add(a, k[66]))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 72, 4)))
	if x == R {
		h = w
		goto c
	}
	Fn53890(m, x, 1, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *I(p.Add(a, k[66]))
	h = T
c:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 76, 4)))
	if y == 0 {
		l = h
		goto d
	}
	Fn53890(m, y, 1, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, k[66]))
	l = W
d:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 84, 4)))
	if z == 0 {
		n = l
		goto e
	}
	Fn53890(m, z, 1, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *I(p.Add(a, k[66]))
	n = Y
e:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 80, 4)))
	if A == 0 {
		c = n
		goto f
	}
	Fn53890(m, A, 1, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, k[66]))
	c = aa
f:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	ac = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ab, i(4), 4)))))
	if ac == 0 {
		s = c
		goto g
	}
	o = c
	q = 0
h:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 40, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(ae+q<<2)), 0, 4)))
	if B == 0 {
		d = o
		goto i
	}
	r = B
j:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 88, 4)))
	Fn53918(m, r, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C != 0 {
		r = C
		goto j
	}
	ag = *I(p.Add(a, k[66]))
	d = ag
i:
	D = q + 1
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	ai = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ah, i(4), 4)))))
	if u(D) < u(ai) {
		o = d
		q = D
		goto h
	}
	s = d
g:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 4)))
	if e == 0 {
		G = s
		goto k
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	F = 0
	*I(p.Add(a, v(u(e))+40)) = F
	if E == F {
		goto l
	}
	Fn9058(m, E+-16)
	a = m.M
l:
	Fn9058(m, e)
	a = m.M
	aj = *I(p.Add(a, k[66]))
	G = aj
k:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 44, 4)))
	if f == 0 {
		goto m
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	K = 0
	*I(p.Add(a, v(u(f))+40)) = K
	if H == K {
		goto n
	}
	Fn9058(m, H+-16)
	a = m.M
n:
	Fn9058(m, f)
	a = m.M
m:
	L = *I(p.Add(a, k[67]))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 20, 4)))
	Fn54284(m, L)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = 0
	*I(p.Add(a, k[67])) = am
	Fn59042(m, ak)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = 0
	g = *I(p.Add(a, k[66]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), u(ao))
	ap = base.AtomicLoad32_8u(m, g, i(28))
	if ap != 1 {
		goto o
	}
	aq = 0
	base.AtomicStore32_8(m, g, i(28), aq)
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	Fn57688(m, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = 0
	au = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[68])) = au + 1
o:
	av = *I(p.Add(a, k[66]))
	Fn53150(m, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *I(p.Add(a, k[69]))
	ay = Fn58607(m, ax)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = 0
	aB = *I(p.Add(a, k[69]))
	Fn9058(m, aB)
	a = m.M
	*I(p.Add(a, k[69])) = aA
	Fn53150(m, 18406856)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = 0
	N = *I(p.Add(a, k[70]))
	if N == aD {
		goto p
	}
	aE = Fn9373(m, N)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = 0
	*I(p.Add(a, k[70])) = aG
p:
	aH = 0
	aI = *I(p.Add(a, k[66]))
	Fn9058(m, aI)
	a = m.M
	*I(p.Add(a, k[66])) = aH
b:
	m.G0 = b + 16
	return
a:
	return
}
func Fn54475(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var al, am, b, c, C, D, x, l, e, E, d, y, F, f, an, ao i
	var G, z, A, J, g, K, L, N, O, n, ap, h, P, j, Q, R i
	var o, T, U, V, q, W, X, Y, aq, ar, as, at, r, Z, aa, ab i
	var s, ac, ad, ae, au, av, aw, ax, t, af, ag, ah, w, ai, aj, ak i
	var ay, az, aA, aB i
	_, _, _ = ar, av, az
	al = 0
	am = m.G0
	b = am - 96
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	C = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+-2)), 0, 2))))
	D = 8
	x = C<<(uint(D)%32) | i(u(C)>>(uint(D)%32))
	l = x & 65535
	e = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	E = al - e
	d = E & c
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 42, 1))))
	if -1 < y {
		f = l
		goto b
	}
	F = 0
	if x&65535 == F {
		f = F
		goto b
	}
	f = (e + -1) & (c + l)
b:
	if u(e) <= u(f) {
		goto e
	}
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 1))))
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 49, 1))))
	G = an<<8 | ao
	if G != 0 {
		goto f
	}
	z = 0
g:
	if f != 0 {
		goto h
	}
	A = 0
i:
	if z != A {
		goto j
	}
	if y < 0 {
		goto k
	}
	J = 101
l:
	g = d + J
	if g == c {
		goto m
	}
	K = i(*H(p.Add(a, base.MemoryEA(m, v(u(g+-2)), 0, 2))))
	L = 8
	N = K<<(uint(L)%32) | i(u(K)>>(uint(L)%32))
	O = N & 65535
	n = g & E
	ap = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 42, 1))))
	if -1 < ap {
		h = O
		goto c
	}
	if N&65535 != 0 {
		goto n
	}
	h = 0
c:
	if u(e) <= u(h) {
		goto o
	}
	if h != 0 {
		goto p
	}
	P = 0
q:
	if P != c {
		R = c
		goto r
	}
m:
	if -1 < y {
		j = l
		goto d
	}
	if x&65535 != 0 {
		goto s
	}
	j = 0
d:
	if u(e) <= u(j) {
		goto t
	}
	if j != 0 {
		goto u
	}
	Q = 0
v:
	R = Q
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = R
j:
	m.G0 = b + 96
	return base.B2i32(z == A)
t:
	t = *I(p.Add(a, v(u(d))+34))
	af = 24
	ag = 65280
	ah = 8
	w = *I(p.Add(a, v(u(d))+4))
	ai = 24
	aj = 65280
	ak = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = w<<(uint(ai)%32) | w&aj<<(uint(ak)%32) | (i(u(w)>>(uint(ak)%32))&aj | i(u(w)>>(uint(ai)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = t<<(uint(af)%32) | t&ag<<(uint(ah)%32) | (i(u(t)>>(uint(ah)%32))&ag | i(u(t)>>(uint(af)%32)))
	*I(p.Add(a, u(b))) = j
	*I(p.Add(a, v(u(b))+8)) = c
	*I(p.Add(a, v(u(b))+4)) = (e + -1) & c
	ay = *I(p.Add(a, k[71]))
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
o:
	r = *I(p.Add(a, v(u(n))+34))
	Z = 24
	aa = 65280
	ab = 8
	s = *I(p.Add(a, v(u(n))+4))
	ac = 24
	ad = 65280
	ae = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = s<<(uint(ac)%32) | s&ad<<(uint(ae)%32) | (i(u(s)>>(uint(ae)%32))&ad | i(u(s)>>(uint(ac)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = r<<(uint(Z)%32) | r&aa<<(uint(ab)%32) | (i(u(r)>>(uint(ab)%32))&aa | i(u(r)>>(uint(Z)%32)))
	*I(p.Add(a, v(u(b))+32)) = h
	*I(p.Add(a, v(u(b))+40)) = g
	*I(p.Add(a, v(u(b))+36)) = (e + -1) & g
	au = *I(p.Add(a, k[71]))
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
e:
	o = *I(p.Add(a, v(u(d))+34))
	T = 24
	U = 65280
	V = 8
	q = *I(p.Add(a, v(u(d))+4))
	W = 24
	X = 65280
	Y = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 4))) = q<<(uint(W)%32) | q&X<<(uint(Y)%32) | (i(u(q)>>(uint(Y)%32))&X | i(u(q)>>(uint(W)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = o<<(uint(T)%32) | o&U<<(uint(V)%32) | (i(u(o)>>(uint(V)%32))&U | i(u(o)>>(uint(T)%32)))
	*I(p.Add(a, v(u(b))+64)) = f
	*I(p.Add(a, v(u(b))+72)) = c
	*I(p.Add(a, v(u(b))+68)) = (e + -1) & c
	aq = *I(p.Add(a, k[71]))
	ar = Fn9386(m, aq, 1557723, b+64)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	z = d + G
	goto g
h:
	A = d + f
	goto i
k:
	J = 99
	goto l
n:
	h = (e + -1) & (g + O)
	goto c
p:
	P = n + h
	goto q
s:
	j = (e + -1) & (c + l)
	goto d
u:
	Q = d + j
	goto v
a:
	return 0
}
func Fn54865(m *base.Module, l0 int32) int32 {
	a := m.M
	var U, V, c, z, f, t, W, A, C, D, w, E, F, G, H, d i
	var x, y, e, K, X, Y, Z, g, aa, L, ab, h, ac, k, ad, ae i
	var N, af, ag, ah, ai, aj, O, ak, al, am, an, ao, ap, aq, ar, P i
	var l, Q, R, S, as, at, T, n, o, q, r, s, au, av i
	var aw j
	_, _, _, _, _, _ = ad, ag, ai, am, ap, au
	U = 0
	V = m.G0
	c = V - 208
	m.G0 = c
	z = 65536
	f = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	t = Fn9055(m, f+z)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if t == 0 {
		x = U
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = t + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 4))) = f + 65535
	A = 65536
	C = c + 12
	D = c + 168
	w = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if u(w) < u(A) {
		goto e
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	F = (E + f + -1) & (0 - f)
	G = F - E
	if u(w-A) < u(G) {
		goto e
	}
	*I(p.Add(a, u(C))) = F
	*I(p.Add(a, u(D))) = w - G
e:
	H = 0
	d = *I(p.Add(a, v(u(c))+12))
	if d == H {
		x = H
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d+-8)), 0, 4))) = 65536
	*I(p.Add(a, base.MemoryEA(m, v(u(d+-4)), 0, 4))) = d - t
	x = d
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = x
	y = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 204, 4))) = y
	*J(p.Add(a, v(u(c))+196)) = 0
	*I(p.Add(a, v(u(c))+180)) = y
	*B(p.Add(a, v(u(c))+176)) = b(y)
	*J(p.Add(a, v(u(c))+168)) = 141733921280
	e = z
f:
	K = 0
	*I(p.Add(a, v(u(c))+164)) = K
	X = *I(p.Add(a, v(u(l0))+4))
	Y = *I(p.Add(a, v(u(l0))+8))
	Z = *I(p.Add(a, v(u(l0))+48))
	g = Fn57617(m, c+168, X, Y, Z, 0, e, c+164, K)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(c))+164))
	if g != 100 {
		goto g
	}
	if 4095 < u(L) {
		goto h
	}
g:
	if g != 10 {
		goto i
	}
	if L == e {
		goto j
	}
	Fn58989(m, 362759, 515053, 337)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	m.G0 = c + 208
	return g
k:
	au = Fn59015(m, h)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
j:
	ar = *I(p.Add(a, v(u(l0))+20))
	if ar != 0 {
		goto b
	}
	P = *I(p.Add(a, v(u(l0))+48))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(P+54)), 0, 4)))
	Q = 24
	R = 65280
	S = 8
	*I(p.Add(a, v(u(l0))+40)) = l<<(uint(Q)%32) | l&R<<(uint(S)%32) | (i(u(l)>>(uint(S)%32))&R | i(u(l)>>(uint(Q)%32)))
	as = Fn53292(m, P)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+28)) = as
	T = *I(p.Add(a, v(u(l0))+48))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4)))
	o = 24
	q = 65280
	r = 8
	*I(p.Add(a, v(u(l0))+32)) = n<<(uint(o)%32) | n&q<<(uint(r)%32) | (i(u(n)>>(uint(r)%32))&q | i(u(n)>>(uint(o)%32)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	*I(p.Add(a, v(u(l0))+36)) = s<<(uint(o)%32) | s&q<<(uint(r)%32) | (i(u(s)>>(uint(r)%32))&q | i(u(s)>>(uint(o)%32)))
	goto b
h:
	if 8191 < u(e) {
		e = i(u(e) >> 1)
		goto f
	}
	goto b
i:
	h = Fn52838(m, c+12, 1, 12218)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 11150416
	k = h + 4
	ad = Fn9639(m, k, 1496705, 27)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	af = Fn9478(m, N)
	a = m.M
	ag = Fn9639(m, k, N, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	ai = Fn9639(m, k, 1555335, 2)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	O = Fn59013(m, g)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	al = Fn9478(m, O)
	a = m.M
	am = Fn9639(m, k, O, al)
	a = m.M
	an = m.ExcPending
	if an == 0 {
		goto k
	}
c:
	ao = i(m.ExcTag)
	aw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ap = Fn59015(m, h)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(aw)
		m.ExcPending = 1
	}
	goto a
}
func Fn55161(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ag, c, g, ah, ai, h, z, A, C, aj, ak, o, al, am, an, ao i
	var l, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, E, d, aB i
	var e, q, G, r, H, K, L, aC, s, N, O, P, aD, t, Q, R i
	var S, aE, w, T, V, W, aF, x, X, Y, Z, aG, aa, ab, ac, ad i
	var aH, ae, af, aI, aJ, f i
	var aK, n, aL, aM, aN, y, aO j
	_ = ay
	ag = m.G0
	c = ag - 32
	m.G0 = c
	g = 10
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	h = ah + ai*20
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	if z == -1 {
		f = g
		goto a
	}
	A = *I(p.Add(a, u(h)))
	if A != 0 {
		goto e
	}
	o = 0
f:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 24, 1))))
	if am != 1 {
		goto g
	}
	an = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 304, 4))) = 0
	f = 123
a:
	m.G0 = c + 32
	return f
c:
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 1))))
	switch aA + -6 {
	case 0:
		goto h
	default:
		f = g
		goto a
	case 3:
		goto i
	case 4:
		goto j
	}
k:
	ay = 0
	az = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[68])) = az + 1
	goto c
b:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	C = Fn59051(m, l2, A, z)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	*I(p.Add(a, u(h))) = C
	ak = *I(p.Add(a, v(u(h))+8))
	if ak == -1 {
		f = g
		goto a
	}
	o = C
	goto f
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 262
	*I(p.Add(a, v(u(c))+16)) = 503434
	aK = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, v(u(c))+8)) = aK
	Fn52839(m, l0+136, c+8)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	l = *I(p.Add(a, v(u(l0))+80))
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8)))
	aL = j(*U(p.Add(a, v(u(l))+8)))
	aM = j(*U(p.Add(a, v(u(l))+12)))
	aN = *J(p.Add(a, u(l)))
	y = Fn52810(m, n, 1, aL, aM, aN)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto m
	}
	*J(p.Add(a, v(u(l))+16)) = y
	if n != y {
		goto d
	}
	aO = *J(p.Add(a, u(l)))
	if y != aO {
		goto d
	}
	ar = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 1))) = b(ar)
d:
	as = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(136), 4))), u(as))
	at = base.AtomicLoad32_8u(m, l0, i(164))
	if at != 1 {
		goto c
	}
	au = 0
	base.AtomicStore32_8(m, l0, i(164), au)
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	Fn57688(m, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	goto k
m:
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
l:
	return 0
j:
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = base.F64_convert_i64_u(n)
	f = g
	goto a
i:
	*F(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = base.F32_convert_i64_u(n)
	f = g
	goto a
h:
	E = *I(p.Add(a, v(u(h))+8))
	d = o + E
	aB = *I(p.Add(a, v(u(h))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = n
	e = base.I32_wrap_i64(n)
	q = c + 24
	switch E & 7 {
	default:
	case 1:
		ae = e
		af = d
		goto n
	case 2:
		aa = q
		ab = e
		ac = d
		goto o
	case 3:
		x = q
		X = e
		Y = d
		goto p
	case 4:
		w = q
		T = e
		V = d
		goto q
	case 5:
		t = q
		Q = e
		R = d
		goto r
	case 6:
		s = q
		N = e
		O = d
		goto s
	case 7:
		r = q
		H = e
		K = d
		goto t
	}
	G = d + -1
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))) = b(e)
	r = c + 24 | 1
	H = base.I32_wrap_i64(j(v(n) >> 8))
	K = G
t:
	L = K + -1
	*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))) = b(H)
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 1, 1))))
	s = r + 1
	N = aC
	O = L
s:
	P = O + -1
	*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))) = b(N)
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 1, 1))))
	t = s + 1
	Q = aD
	R = P
r:
	S = R + -1
	*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))) = b(Q)
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 1, 1))))
	w = t + 1
	T = aE
	V = S
q:
	W = V + -1
	*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))) = b(T)
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 1, 1))))
	x = w + 1
	X = aF
	Y = W
p:
	Z = Y + -1
	*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))) = b(X)
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 1, 1))))
	aa = x + 1
	ab = aG
	ac = Z
o:
	ad = ac + -1
	*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))) = b(ab)
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 1, 1))))
	ae = aH
	af = ad
n:
	*B(p.Add(a, base.MemoryEA(m, v(u(af+-1)), 0, 1))) = b(ae)
	if aB&512 != 0 {
		f = g
		goto a
	}
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	aJ = aI ^ 128
	*B(p.Add(a, u(o))) = b(aJ)
	f = g
	goto a
}
func Fn55468(m *base.Module, l0 int32) {
	a := m.M
	var t, b, c, w, e, x, f, y, z, A, g, B, n, C, o, D i
	var E, F, G, H, K, L, N, O, P, Q, R, T, U, V, W, X i
	var h, Y, k, Z, aa, ab, l, ac, q, ad, r, ae, af, ag, ah, ai i
	var aj, ak, al, am, an, ao, ap, aq, d, ar, s, as, at, au, av, aw i
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG i
	var aH, aI, aJ, aK j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = y, B, D, F, H, N, V, Z, ac, ae, ag, ai, al, as, au, aw
	_, _, _ = ay, aA, aF
	t = m.G0
	b = t - 176
	m.G0 = b
	c = Fn55486(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 100 < c {
		goto h
	}
	if u(c) < 2 {
		goto c
	}
	switch c + -10 {
	case 0:
		goto i
	case 1:
		goto f
	default:
	}
j:
	d = Fn52838(m, b, 1, 11976)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 156, 4))) = 1271
	*I(p.Add(a, v(u(d))+152)) = 513028
	*I(p.Add(a, u(d))) = 11200404
	s = d + 4
	as = Fn9639(m, s, 1543697, 46)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto g
	}
	au = Fn8117(m, s, c)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto g
	}
	ay = Fn59017(m, d)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 176
	return
k:
	aF = Fn59015(m, e)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto c
l:
	aA = Fn59015(m, h)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 171, 1))))
	if -1 < aC {
		goto c
	}
	aD = *I(p.Add(a, v(u(b))+160))
	aE = *I(p.Add(a, v(u(b))+168))
	Fn9018(m, aD, aE&2147483647)
	a = m.M
	goto c
i:
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if P < 0 {
		goto m
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+168)), 0, 4))) = Q
	aI = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 8))) = aI
n:
	V = Fn7953(m, b+160, 11162673, 12)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	Fn55487(m, b+160, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	h = Fn52838(m, b, 3, 11976)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 11150376
	k = h + 4
	Z = Fn9639(m, k, 1523001, 50)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto d
	}
	ab = *I(p.Add(a, u(l0)))
	l = i(*S(p.Add(a, v(u(l0))+11)))
	ac = base.B2i32(l < 0)
	if l < 0 {
		goto o
	}
	q = l0
p:
	ad = *I(p.Add(a, v(u(l0))+4))
	if l < 0 {
		goto q
	}
	r = l
r:
	ae = Fn9639(m, k, q, r)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto d
	}
	ag = Fn9639(m, k, 1543645, 8)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto d
	}
	ai = Fn8117(m, k, 10)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto d
	}
	goto l
f:
	e = Fn52838(m, b, 3, 11976)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 11150376
	f = e + 4
	y = Fn9639(m, f, 1522624, 43)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto e
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	B = base.B2i32(g < 0)
	if g < 0 {
		goto s
	}
	n = l0
t:
	C = *I(p.Add(a, v(u(l0))+4))
	if g < 0 {
		goto u
	}
	o = g
v:
	D = Fn9639(m, f, n, o)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto e
	}
	F = Fn9639(m, f, 1543645, 8)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto e
	}
	H = Fn8117(m, f, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto e
	}
	goto k
h:
	if c == 110 {
		goto f
	}
	if c != 101 {
		goto j
	}
	goto f
a:
	return
e:
	L = i(m.ExcTag)
	aH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	N = Fn59015(m, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(aH)
		m.ExcPending = 1
	}
	goto a
s:
	n = A
	goto t
u:
	o = C
	goto v
m:
	R = *I(p.Add(a, u(l0)))
	T = *I(p.Add(a, v(u(l0))+4))
	Fn7948(m, b+160, R, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto n
b:
	an = i(m.ExcTag)
	aK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ao = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 171, 1))))
	if -1 < ao {
		goto w
	}
	ap = *I(p.Add(a, v(u(b))+160))
	aq = *I(p.Add(a, v(u(b))+168))
	Fn9018(m, ap, aq&2147483647)
	a = m.M
w:
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(aK)
		m.ExcPending = 1
	}
	goto a
d:
	ak = i(m.ExcTag)
	aJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	al = Fn59015(m, h)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(aJ)
		m.ExcPending = 1
	}
	goto b
o:
	q = ab
	goto p
q:
	r = ad
	goto r
g:
	m.ExcPending = 0
	m.G0 = b
	aw = Fn59017(m, d)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn55505(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, c, g, t, w, d, x, y, z, A, C, f, D, E, F, G i
	var J, K, L, N, O, P, Q, R, T, U, V, W, X, Y, Z, aa i
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, e, am, l, an, n i
	var ao, ap, aq, ar, as, at, au, av, aw, o, q, ax, ay, az, aA, r i
	var aB, aC, aD i
	var aE j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = F, J, L, O, Q, T, V, X, Z, ab, ad, af, ah, am, ao, az
	_ = aC
	s = m.G0
	c = s - 16
	m.G0 = c
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if l1 == 0 {
		goto d
	}
	if -1 < g {
		goto e
	}
	*I(p.Add(a, v(u(l2))+4)) = 6
	t = *I(p.Add(a, u(l2)))
	d = t
f:
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 6, 1))) = b(x)
	y = i(*H(p.Add(a, base.MemoryEA(m, 0, 1531828, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 2))) = h(y)
	z = *I(p.Add(a, k[72]))
	*I(p.Add(a, u(d))) = z
g:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	switch E {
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
	default:
	}
	af = Fn7953(m, l2, 1529024, 10)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	ah = Fn7953(m, l2, 1548151, 10)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *I(p.Add(a, u(l0)))
	Fn7985(m, c+4, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))))
	am = base.B2i32(e < 0)
	if e < 0 {
		goto s
	}
	l = c + 4
t:
	an = *I(p.Add(a, v(u(c))+8))
	if e < 0 {
		goto u
	}
	n = e
v:
	ao = Fn7953(m, l2, l, n)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto w
	}
	au = i(*S(p.Add(a, v(u(c))+15)))
	if -1 < au {
		goto x
	}
	av = *I(p.Add(a, v(u(c))+4))
	aw = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, av, aw&2147483647)
	a = m.M
x:
	o = *I(p.Add(a, u(l0)))
	if o == -1 {
		goto c
	}
	q = Fn53374(m, o)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if q == 0 {
		goto c
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 76, 4)))
	az = Fn7953(m, l2, 1545209, 7)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 4, 4)))
	aB = Fn9478(m, r)
	a = m.M
	aC = Fn7953(m, l2, r, aB)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	return
d:
	if -1 < g {
		goto y
	}
	*I(p.Add(a, v(u(l2))+4)) = 4
	A = *I(p.Add(a, u(l2)))
	f = A
z:
	D = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 1))) = b(D)
	*I(p.Add(a, u(f))) = 541347397
	goto g
e:
	w = 6
	*B(p.Add(a, v(u(l2))+11)) = b(w)
	d = l2
	goto f
y:
	C = 4
	*B(p.Add(a, v(u(l2))+11)) = b(C)
	f = l2
	goto z
r:
	ad = Fn7953(m, l2, 970846, 30)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
q:
	ab = Fn7953(m, l2, 1529035, 17)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
p:
	Z = Fn7953(m, l2, 1529093, 27)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
o:
	X = Fn7953(m, l2, 1529153, 22)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
n:
	V = Fn7953(m, l2, 1528987, 36)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
m:
	T = Fn7953(m, l2, 1529062, 30)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
k:
	Q = Fn7953(m, l2, 1528948, 15)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
l:
	O = Fn7953(m, l2, 1528964, 22)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
j:
	L = Fn7953(m, l2, 1529137, 15)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
i:
	J = Fn7953(m, l2, 1549543, 15)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
h:
	F = Fn7953(m, l2, 1529121, 15)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		goto b
	}
a:
	return
w:
	aq = i(m.ExcTag)
	aE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ar = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))))
	if -1 < ar {
		goto A
	}
	as = *I(p.Add(a, v(u(c))+4))
	at = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, as, at&2147483647)
	a = m.M
A:
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(aE)
		m.ExcPending = 1
	}
	goto a
s:
	l = al
	goto t
u:
	n = an
	goto v
}
func Fn55820(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var X, c, C, D, E, Y, h, q, Z, aa, j, ab, F, ac, e, G i
	var ad, ae, af, ag, ah, ai, H, aj, J, K, ak, d, k, L, al, am i
	var an, ao, ap, aq, ar, as, f, at, r, au, av, aw, ax, ay, az, s i
	var aA, aB, N, aC, O, aD, g, P, Q, aE, t, l, aF, w, R, S i
	var aG, aH, x, n, y, T, U, aI, z, o, aJ, A, V, W i
	_ = Z
	X = m.G0
	c = X - 368
	m.G0 = c
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	D = C + -1
	E = *I(p.Add(a, u(l2)))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(D+E)), 0, 1))))
	if Y == 37 {
		goto f
	}
	h = C
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 360, 4))) = h
	q = c + 16
	Z = Fn9466(m, q, E, h)
	a = m.M
	aa = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(q+h)), 0, 1))) = b(aa)
	*I(p.Add(a, v(u(c))+356)) = q
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	ac = *I(p.Add(a, u(j)))
	if F == ac {
		goto a
	}
	e = F
h:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 24, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	af = *I(p.Add(a, v(u(c))+356))
	ag = *I(p.Add(a, v(u(c))+360))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 112, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	H = m.T0[ai].(func(*base.Module, i, i, i, i, i, i) i)(m, G, ad, ae, af, ag, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if 0 <= H {
		goto i
	}
	J = 8
j:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e+J)), 0, 4)))
	ak = *I(p.Add(a, u(j)))
	if K != ak {
		e = K
		goto h
	}
a:
	m.G0 = c + 368
	return
f:
	h = D
	goto g
k:
	d = e
	k = 0
d:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	an = *I(p.Add(a, v(u(c))+356))
	ao = *I(p.Add(a, v(u(c))+360))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 112, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 8, 4)))
	ar = m.T0[aq].(func(*base.Module, i, i, i, i, i, i) i)(m, L, al, am, an, ao, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	if ar != 0 {
		goto l
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	if f == 0 {
		goto e
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if at == 0 {
		goto e
	}
	r = 0
m:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	av = *I(p.Add(a, v(u(f))+4))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 4)))
	ax = Fn59005(m, aw, c+8, c+356)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	if ax != 0 {
		goto n
	}
	az = *I(p.Add(a, v(u(c))+8))
	s = av + au*r
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 4)))
	N = Fn55825(m, l0, c+356, az+16, s, aA, aB, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+196)) = N
	if N != 10 {
		goto a
	}
	O = r + 1
	aD = *I(p.Add(a, v(u(f))+8))
	if u(O) < u(aD) {
		r = O
		goto m
	}
e:
	g = *I(p.Add(a, v(u(l1))+4))
	if k&1 == 0 {
		goto o
	}
	n = d
	y = g
p:
	if n == 0 {
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if T != U {
		goto q
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	z = n
r:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4)))
	if o == aI {
		goto a
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	if z == aJ {
		z = o
		goto r
	}
	W = o
s:
	d = W
	k = 1
	goto d
i:
	if H == 0 {
		goto k
	}
	J = 4
	goto j
b:
	return
c:
	n = e
	y = x
	goto p
n:
	Fn58989(m, 1085011, 513946, 958)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if k&1 != 0 {
		goto a
	}
	aG = *I(p.Add(a, v(u(l1))+4))
	x = aG
	goto c
o:
	if d == 0 {
		x = g
		goto c
	}
	P = *I(p.Add(a, v(u(d))+4))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if P != Q {
		goto t
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	t = d
u:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	if l == aE {
		x = g
		goto c
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if t == aF {
		t = l
		goto u
	}
	S = l
v:
	d = S
	k = 0
	goto d
t:
	w = P
w:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	if R != Q {
		w = R
		goto w
	}
	S = w
	goto v
q:
	A = T
x:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if V != U {
		A = V
		goto x
	}
	W = A
	goto s
}
func Fn57190(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, b, c, L, w, N, O, P, Q, R, f, o, x, q, y, S i
	var T, z, U, d, V, W, X, g, r, Y, Z, aa, ab, A, ac, ad i
	var h, ae, k, af, C, s, D, t, E, ag, ah, ai, F, aj, e, ak i
	var al, am, G, an, ao, ap, aq, ar, as, l, at, au, n, av, aw, ax i
	var H, ay, az, aA j
	_, _, _ = Z, al, aw
	K = m.G0
	b = K - 48
	m.G0 = b
	c = Fn57161(m, b+16, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	w = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = w
	H = 0
	*J(p.Add(a, v(u(b))+4)) = H
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = w
	*J(p.Add(a, v(u(b))+36)) = H
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 100, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 348, 4)))
	Fn57170(m, c, l1, P, b+36)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, v(u(b))+40))
	f = R
e:
	o = *I(p.Add(a, v(u(b))+36))
	if f != o {
		goto f
	}
	x = *I(p.Add(a, v(u(b))+40))
	if f == x {
		d = o
		goto g
	}
	q = o
h:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if y == 0 {
		goto i
	}
	S = Fn57157(m, y)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn9058(m, S)
	a = m.M
i:
	z = q + 4
	if z != x {
		q = z
		goto h
	}
	U = *I(p.Add(a, v(u(b))+36))
	d = U
g:
	if d == 0 {
		goto j
	}
	*I(p.Add(a, v(u(b))+40)) = d
	V = *I(p.Add(a, v(u(b))+44))
	Fn9018(m, d, V-d)
	a = m.M
j:
	W = *I(p.Add(a, v(u(b))+8))
	X = *I(p.Add(a, v(u(b))+4))
	g = X
k:
	if g != W {
		goto l
	}
	C = 10
m:
	s = *I(p.Add(a, v(u(b))+4))
	D = *I(p.Add(a, v(u(b))+8))
	if s == D {
		e = s
		goto n
	}
	t = s
o:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 44, 1))))
	if ag != 1 {
		goto p
	}
	ah = Fn57157(m, E)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn9058(m, ah)
	a = m.M
p:
	F = t + 4
	if F != D {
		t = F
		goto o
	}
	aj = *I(p.Add(a, v(u(b))+4))
	e = aj
n:
	if e == 0 {
		goto q
	}
	*I(p.Add(a, v(u(b))+8)) = e
	ak = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, e, ak-e)
	a = m.M
q:
	al = Fn57162(m, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.G0 = b + 48
	return C
c:
	return 0
b:
	au = i(m.ExcTag)
	aA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if n == 0 {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = n
	av = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	Fn9018(m, n, av-n)
	a = m.M
r:
	aw = Fn57162(m, c)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto c
	}
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(aA)
		m.ExcPending = 1
	}
	goto c
a:
	as = i(m.ExcTag)
	az = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if l == 0 {
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = l
	at = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	Fn9018(m, l, at-l)
	a = m.M
s:
	{
		m.ExcTag = u(as)
		m.ExcVals[0] = v(az)
		m.ExcPending = 1
	}
	goto b
f:
	G = f + -4
	an = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	ap = *I(p.Add(a, u(c)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 100, 4)))
	Fn57170(m, c, ao, aq, b+4)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	f = G
	goto e
t:
	C = A
	goto m
l:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, u(b))) = r
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if u(Y+-7) <= 1 {
		goto u
	}
	Z = Fn57188(m, r)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
u:
	*I(p.Add(a, v(u(b))+44)) = 0
	*J(p.Add(a, v(u(b))+36)) = 0
	Fn57166(m, b+36, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto d
	}
	A = Fn57189(m, b+36)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto d
	}
	k = *I(p.Add(a, v(u(b))+36))
	if k == 0 {
		goto v
	}
	*I(p.Add(a, v(u(b))+40)) = k
	af = *I(p.Add(a, v(u(b))+44))
	Fn9018(m, k, af-k)
	a = m.M
v:
	if A == 10 {
		g = g + 4
		goto k
	}
	goto t
d:
	ad = i(m.ExcTag)
	ay = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if h == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = h
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	Fn9018(m, h, ae-h)
	a = m.M
w:
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(ay)
		m.ExcPending = 1
	}
	goto b
	goto b
}
func Fn57251(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var c, o, q, G, e, r, H, s, t, K, L, N, O j
	var P, b, Q, R, T, U, W, X, Y, Z, aa, ab, ac, ad, ae, f i
	var g, w, x, y, z, A, C, af, ag, h, k, ah, ai, D, aj, ak i
	var al, am, E, an, ao, ap, aq, ar, as, F, at, au, l, av, aw, ax i
	var d, n i
	_, _ = ao, aw
	c = l1
	P = m.G0
	b = P - 336
	m.G0 = b
	o = 0
	Fn57252(m, l0, o, o)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if v(c) < 8192 {
		goto f
	}
	if u(base.I32_wrap_i64(c)&508+-508) <= 4294966799 {
		goto f
	}
	Fn57253(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 332, 4))) = 0
	*J(p.Add(a, v(u(b))+324)) = 0
	T = Fn57294(m, l0+1632, 9359917, b+324)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 10 {
		goto h
	}
	Fn58989(m, 795263, 507661, 1561)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
d:
	n = *I(p.Add(a, v(u(b))+324))
	if n == 0 {
		goto i
	}
	*I(p.Add(a, v(u(b))+328)) = n
	Fn9058(m, n)
	a = m.M
i:
	m.G0 = b + 336
	return d
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = 11150376
	aw = Fn59015(m, F)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	d = 10
	goto d
f:
	Fn58989(m, 1427052, 507661, 1554)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	au = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 324, 4)))
	if l == 0 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 328, 4))) = l
	Fn9058(m, l)
	a = m.M
k:
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
	goto b
h:
	X = *I(p.Add(a, v(u(b))+324))
	Y = *I(p.Add(a, v(u(b))+328))
	if X == Y {
		goto l
	}
	Fn58989(m, 1464719, 507661, 1562)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto c
l:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2608, 4)))
	if aa == 6 {
		goto m
	}
	Fn58989(m, 776610, 507661, 1564)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto c
m:
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 2623, 1))))
	if -1 < ac {
		goto g
	}
	ad = *I(p.Add(a, v(u(l0))+2616))
	if ad != 12 {
		goto g
	}
	ae = *I(p.Add(a, v(u(l0))+2612))
	f = ae
	g = 1060150
	w = 12
n:
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if x != y {
		goto o
	}
	z = 1
	A = w + -1
	if A != 0 {
		f = f + z
		g = g + z
		w = A
		goto n
	}
	C = 0
p:
	if C == 0 {
		goto q
	}
g:
	Fn58989(m, 776473, 507661, 1565)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto c
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2624, 4))) = 4
	q = 0
	ag = m.G1
	Fn59007(m)
	a = m.M
	h = ag + 528
	G = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	k = 14870720
	e = q
	r = q
r:
	H = *J(p.Add(a, base.MemoryEA(m, v(u(k+base.I32_wrap_i64(j(v(G)>>(uint(e)%64)))&255<<6)), 0, 8)))
	s = H ^ r
	t = e + 8
	if t != 64 {
		k = k + 8
		e = t
		r = s
		goto r
	}
	Fn59007(m)
	a = m.M
	*J(p.Add(a, u(h))) = s
	Fn59007(m)
	a = m.M
	K = *J(p.Add(a, u(h)))
	L = base.I64_rem_u_s(K, j(4294967295))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2628, 4))) = base.I32_wrap_i64(L) + 1
	if c&511 == 12 {
		goto s
	}
	Fn58989(m, 907060, 507661, 1581)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto c
o:
	C = x - y
	goto p
s:
	N = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(2856), 8)))))
	if N == 0 {
		goto t
	}
	Fn58989(m, 1088546, 507661, 1584)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto c
t:
	D = Fn57237(m, l0, 0, c+-12, c, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if D != 10 {
		d = D
		goto d
	}
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(2856), 8))), v(c))
	ak = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514301, 1))))
	if ak != 1 {
		goto e
	}
	al = Fn57675(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		goto u
	}
	E = Fn52838(m, b+172, 1, 12890)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = 11150416
	ao = Fn59015(m, E)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	d = 11
	goto d
e:
	Fn57345(m, l0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*J(p.Add(a, v(u(b))+8)) = c
	F = Fn53203(m, b+20, 3, 12893, b+8)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto j
u:
	aq = Fn57200(m, l0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 10 {
		d = 11
		goto d
	}
	goto e
	goto e
}
func Fn57649(m *base.Module, l0 int32) {
	a := m.M
	var z, A, b, C, h, c, e, E, F, G, H, K, L, N, O, P i
	var Q, R, l, S, T, W, X, Y, Z, aa, n, ab, ac, ad, ae, af i
	var f, o, q, ag, ah, ai, r, s, aj, t, ak, al, am, an, ao, ap i
	var aq, ar, as, at, au i
	var w, av, aw, ax j
	var x, y, g d
	_, _, _, _, _, _, _, _, _, _ = G, O, Q, T, Y, ae, ag, ai, ak, ap
	z = 0
	A = m.G0
	b = A - 96
	m.G0 = b
	C = *I(p.Add(a, base.MemoryEA(m, 0, 14862272, 4)))
	if C == z {
		goto b
	}
	h = 0
	c = h
	e = h
c:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[73]))), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[74]))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4))) = F
	*I(p.Add(a, v(u(b))+84)) = E
	*I(p.Add(a, v(u(b))+80)) = e
	G = Fn9386(m, l0, 1422291, b+80)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, 0, 18424764, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K+c)), 0, 4)))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	if N != 1 {
		goto d
	}
	O = Fn9405(m, 91326, 7, 1, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
d:
	Q = Fn9389(m, 10, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	l = e + 1
	S = *I(p.Add(a, k[75]))
	if u(l) < u(S) {
		c = c + 4
		e = l
		goto c
	}
b:
	T = Fn9391(m, 1027206, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn57648(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = Fn9415(m, 10, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	w = Fn7923(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	n = 0
	av = *J(p.Add(a, base.MemoryEA(m, 0, 18424768, 8)))
	aw = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, n, i(18411776), 8)))))
	ax = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, n, i(18405936), 8)))))
	ab = *I(p.Add(a, base.MemoryEA(m, 0, 18424824, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 4))) = ab
	ac = *I(p.Add(a, base.MemoryEA(m, 0, 18424828, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 4))) = ac
	ad = *I(p.Add(a, k[76]))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 4))) = ad
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = aw
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = ax
	ae = Fn9386(m, l0, 1560474, b+48)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	f = 0
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(18424836), 4)))))
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(18424832), 4)))))
	if o|q == f {
		goto e
	}
	*I(p.Add(a, v(u(b))+36)) = o
	*I(p.Add(a, v(u(b))+32)) = q
	ag = Fn9386(m, l0, 1560068, b+32)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
e:
	ai = 0
	r = *I(p.Add(a, k[77]))
	s = *I(p.Add(a, k[78]))
	if r == s {
		t = 0
		y = d(0)
		goto f
	}
	aj = *I(p.Add(a, k[79]))
	x = base.F64_convert_i32_u(r - s)
	t = base.I32_trunc_sat_f64_u(base.F64_div(base.F64_convert_i32_u(aj), x))
	y = x
f:
	ak = 0
	al = *I(p.Add(a, k[80]))
	am = *I(p.Add(a, k[81]))
	g = base.F64_add(base.F64_div(base.F64_convert_i64_s(w-av), d(1e+09)), d(0.001))
	*D(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = base.F64_div(base.F64_convert_i32_u(al-am), g)
	an = *I(p.Add(a, k[76]))
	ao = *I(p.Add(a, k[82]))
	*D(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = base.F64_div(base.F64_convert_i32_u(an-ao), g)
	*I(p.Add(a, v(u(b))+8)) = t
	*D(p.Add(a, u(b))) = base.F64_div(y, g)
	ap = Fn9386(m, l0, 1560978, b)
	a = m.M
	aq = m.ExcPending
	if aq == 0 {
		ar = 0
		*J(p.Add(a, k[83])) = w
		as = *I(p.Add(a, k[77]))
		*I(p.Add(a, k[78])) = as
		at = *I(p.Add(a, k[80]))
		*I(p.Add(a, k[81])) = at
		au = *I(p.Add(a, k[76]))
		*I(p.Add(a, k[82])) = au
		*I(p.Add(a, k[79])) = ar
		m.G0 = b + 96
		return
	}
a:
	return
}
func Fn57924(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var D, w, x, k, b, ak, al, am, d, an, ao, E, ap, F, aq, G i
	var l, ar, y, as, f, n, e, o, J, K, L, N, O, P, Q, at i
	var R, S, T, au, z, U, av, V, q, r, s, c, t, W, X, Y i
	var Z, aa, aw, ab, A, C, ac, ad, ae, af, ag, ah, ai, aj, g, h i
	var j i
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 2))))
	if u(x) <= u(w) {
		ai = D
		aj = w
		goto e
	}
	k = D
	b = w
j:
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 33, 1))))
	if ak&2 != 0 {
		d = 1
		goto k
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(al+b*12)), 10, 1))))
	d = i(u(am&64) >> 6)
k:
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 47, 1))))
	if an&4 == 0 {
		l = b
		goto l
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	E = ao + b*12
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 16, 4)))
	aq = i(*H(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 2))))
	if aq&4095 != 0 {
		goto m
	}
	G = F & 32767
n:
	l = G
l:
	if l != 0 {
		goto o
	}
	y = 0
p:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = as + b*20
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3+12+l<<2)), 0, 4)))
	if 0 <= n {
		goto q
	}
	e = -1
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	J = *I(p.Add(a, u(f)))
	if k != 0 {
		goto f
	}
	if o != -1 {
		goto r
	}
	if e == -1 {
		goto c
	}
	if d != 0 {
		goto s
	}
	K = 1
t:
	z = K
g:
	g = z
	h = 0
	j = b
a:
	*I(p.Add(a, u(l4))) = j
	*I(p.Add(a, u(l5))) = h
	return g
e:
	g = 0
	h = ai
	j = aj
	goto a
u:
	ai = ag
	aj = x
	goto e
m:
	G = i(u(F) >> 16)
	goto n
o:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l3+8+l<<2)), 0, 4)))
	y = ar & 268435455
	goto p
q:
	if n&536870912 != 0 {
		e = -2
		goto b
	}
	if n&268435456 != 0 {
		e = -5
		goto b
	}
	e = n&268435455 - y
	goto b
c:
	ag = 0
	ah = b + 1
	if ah != x {
		k = ag
		b = ah
		goto j
	}
	goto u
d:
	s = N + k
	c = k
	t = J + k
v:
	if u(c) < u(e) {
		goto w
	}
	if u(o) <= u(c) {
		goto c
	}
	if r == 0 {
		Z = s
		aa = q
		goto h
	}
	if d != 0 {
		goto x
	}
	W = -1
y:
	g = W
	h = c
	j = b
	goto a
z:
	U = *I(p.Add(a, v(u(f))+12))
	av = base.B2i32(U&2147418112 == 4128768)
	if U&2147418112 == 4128768 {
		goto A
	}
	V = 32
B:
	q = V
	r = av
	goto d
f:
	N = l1 + y
	O = -1
	P = 1
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))))
	switch Q + -3 {
	case 0, 1:
		goto z
	case 2:
		goto C
	case 3, 4, 5:
		q = O
		r = P
		goto d
	default:
	}
	at = *I(p.Add(a, v(u(f))+12))
	S = at
D:
	T = Fn57921(m, Q, S, d, J, o, N, e)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto E
	}
	if T == 0 {
		goto c
	}
	z = T
	goto g
r:
	if e != -1 {
		goto f
	}
	if d != 0 {
		goto F
	}
	L = -1
G:
	z = L
	goto g
s:
	K = -1
	goto t
F:
	L = 1
	goto G
C:
	R = *I(p.Add(a, v(u(f))+12))
	if R&1024 != 0 {
		q = O
		r = P
		goto d
	}
	S = R
	goto D
E:
	return 0
A:
	V = -1
	goto B
i:
	if u(A) <= u(C) {
		goto H
	}
	if d != 0 {
		goto I
	}
	ae = 1
J:
	g = ae
	h = c
	j = b
	goto a
K:
	if r == 0 {
		A = Y
		C = q
		ac = X
		ad = t
		goto i
	}
	if d != 0 {
		goto L
	}
	ab = 1
M:
	g = ab
	h = c
	j = b
	goto a
h:
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	A = aa
	C = aw
	ac = Z
	ad = t + 1
	goto i
w:
	X = s + 1
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if u(o) <= u(c) {
		goto K
	}
	Z = X
	aa = Y
	goto h
x:
	W = 1
	goto y
L:
	ab = -1
	goto M
H:
	if u(C) <= u(A) {
		goto N
	}
	if d != 0 {
		goto O
	}
	af = -1
P:
	g = af
	h = c
	j = b
	goto a
I:
	ae = -1
	goto J
N:
	s = ac
	c = c + 1
	t = ad
	goto v
O:
	af = 1
	goto P
}
func Fn57947(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, t, w, x, y, z, c, e, A, l, f, C, d i
	var D, E, F, G, H, K, g, L, N, O, P, n, Q, h, k, R i
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, o, ag i
	var ah, ai i
	var aj, ak j
	_, _, _, _, _, _, _, _, _, _, _, _ = x, D, F, H, L, O, U, Y, aa, ac, ae, ah
	q = m.G0
	b = q - 112
	m.G0 = b
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if r < 0 {
		goto e
	}
	Fn57945(m, l0, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
f:
	m.G0 = b + 112
	return
e:
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+-5)), 0, 1))))
	w = *I(p.Add(a, v(u(l2))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4))) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4))) = t & 240
	x = Fn9386(m, l0, 1557339, b+96)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(l2))+4))
	if z == 0 {
		goto g
	}
	c = 0
	e = l2 + 8
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = 140
	*I(p.Add(a, v(u(b))+104)) = 517987
	aj = *J(p.Add(a, v(u(b))+104))
	*J(p.Add(a, v(u(b))+88)) = aj
	Fn57954(m, 0, l2, c, b+88)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = e + 4
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if f&536870912 != 0 {
		goto i
	}
	if c != 0 {
		goto j
	}
	d = 0
k:
	if -1 < f {
		goto l
	}
	*I(p.Add(a, v(u(b))+64)) = c
	D = Fn9386(m, l0, 1026750, b+64)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
m:
	aa = Fn9391(m, 878685, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
b:
	ac = Fn9415(m, 59, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn9415(m, 10, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	o = c + 1
	ag = *I(p.Add(a, v(u(l2))+4))
	if u(o) < u(ag) {
		c = o
		e = l
		goto h
	}
g:
	ah = Fn57943(m, l1, l2)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		goto f
	}
a:
	return
c:
	*I(p.Add(a, v(u(b))+108)) = 156
	*I(p.Add(a, v(u(b))+104)) = 340804
	ak = *J(p.Add(a, v(u(b))+104))
	*J(p.Add(a, v(u(b))+24)) = ak
	Fn57954(m, 0, l2, c, b+24)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(e+4)), 0, 4)))
	if S&1073741824 == 0 {
		goto n
	}
	Fn59095(m, l0, k, 30)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+16)) = h
	U = Fn9386(m, l0, 1428986, b+16)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn59095(m, l0, l1+d+h+-20, 20)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
o:
	n = l1 + d
	if 30 < u(g) {
		h = g
		k = n
		goto c
	}
	Fn59095(m, l0, n, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
d:
	O = Fn9391(m, 780641, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
i:
	*I(p.Add(a, v(u(b))+80)) = c
	L = Fn9386(m, l0, 1026750, b+80)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto d
j:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	d = C & 268435455
	goto k
l:
	if f&268435456 == 0 {
		goto p
	}
	*I(p.Add(a, v(u(b))+48)) = c
	F = Fn9386(m, l0, 1026750, b+48)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = -5
	k = l1 + d
	goto c
p:
	*I(p.Add(a, v(u(b))+32)) = c
	H = Fn9386(m, l0, 1026750, b+32)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	g = f&268435455 - d
	switch g + 2 {
	case 0:
		goto d
	case 1:
		goto m
	default:
		goto o
	}
n:
	Fn59095(m, l0, k, 30)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*I(p.Add(a, u(b))) = h
	Y = Fn9386(m, l0, 1419258, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn58092(m *base.Module, l0 int32) {
	a := m.M
	var d, l, at, au, av, aw, ax, n, ay, az, Q, o, R, S, T, q i
	var aA, aB, r, s, V, t, W, aC, X, w, Y, f, x, aD, aE, y i
	var z, A, Z, aa, C, ab, aF, aG, aH, ac, ad, g, aI, ae, k, D i
	var af, E, ag, ah, F, ai, G, aJ, aK, K, L, c, aj, ak, al, aL i
	var N, O, am, aM, e, an, aN, aO, P, ao, aP, ap, aQ, aR, aq, aS i
	var ar, aT, aU, aV, aW, aX, aY, as i
	var aZ, a0, a1, a2, a3, a4 j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if l == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 104, 4))) = 0
	aZ = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8)))
	a0 = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 168, 8)))
	if aZ != a0 {
		goto g
	}
	at = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(76), 4)))))
	au = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(108), 4)))))
	if at == au {
		goto h
	}
g:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	Fn57884(m, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+64)) = 0
f:
	ax = *I(p.Add(a, v(u(l0))+24))
	n = Fn58033(m, 2, d, ax)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+32)) = n
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if az != 0 {
		goto i
	}
	Q = *I(p.Add(a, v(u(l0))+24))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 20, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	T = (S + 7) & -8
	a1 = j(*U(p.Add(a, v(u(o))+28)))
	if v(base.I64_extend_i32_u(R)+base.I64_extend_i32_u(T)) <= v(a1) {
		r = o
		s = R
		goto c
	}
	q = Fn59052(m, Q, S)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if q != 0 {
		goto j
	}
	V = 0
k:
	*I(p.Add(a, v(u(l0))+36)) = V
i:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 60, 4)))
	W = i(u(t)>>10) & 1023
	if W == 0 {
		g = t
		goto b
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if aC != 0 {
		g = t
		goto b
	}
	X = *I(p.Add(a, v(u(l0))+24))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 20, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	f = W * 24
	a2 = j(*U(p.Add(a, v(u(w))+28)))
	if v(base.I64_extend_i32_u(Y)+base.I64_extend_i32_u(f)) <= v(a2) {
		y = w
		z = Y
		goto d
	}
	x = Fn59052(m, X, f)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if x != 0 {
		goto l
	}
	A = 0
m:
	if f == 0 {
		goto n
	}
	base.MemoryFill(m, A, i(0), f)
n:
	*I(p.Add(a, v(u(l0))+40)) = A
	Z = *I(p.Add(a, v(u(d))+60))
	if Z&1047552 == 0 {
		g = Z
		goto b
	}
	aa = 0
	C = aa
	ab = aa
o:
	aF = *I(p.Add(a, v(u(l0))+40))
	aG = *I(p.Add(a, v(u(l0))+24))
	Fn54522(m, aF+C, 24, 0, aG)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	ac = ab + 1
	ad = *I(p.Add(a, v(u(d))+60))
	if u(ac) < u(i(u(ad)>>10)&1023) {
		C = C + 24
		ab = ac
		goto o
	}
	g = ad
b:
	aI = *I(p.Add(a, v(u(d))+52))
	ae = 1023
	k = i(u(aI)>>10) & ae
	D = g & ae
	af = (k + D) * 20
	E = af + 28
	ag = (af + 35) & 131064
	ah = *I(p.Add(a, v(u(l0))+24))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 20, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 40, 4)))
	a3 = j(*U(p.Add(a, v(u(F))+28)))
	if v(base.I64_extend_i32_u(ag)+base.I64_extend_i32_u(ai)) <= v(a3) {
		K = F
		L = ai
		goto e
	}
	G = Fn59052(m, ah, E)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if G != 0 {
		goto p
	}
	c = 0
q:
	if E == 0 {
		goto r
	}
	base.MemoryFill(m, c, i(0), E)
r:
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 2))) = h(D)
	*H(p.Add(a, v(u(c))+2)) = h(k)
	aj = 0
	*H(p.Add(a, u(c))) = h(aj)
	ak = c + 28
	*I(p.Add(a, v(u(c))+8)) = ak
	*H(p.Add(a, v(u(c))+4)) = h(k)
	if D != 0 {
		goto s
	}
	al = aj
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = al
	aL = i(*H(p.Add(a, v(u(c))+2)))
	if aL == 0 {
		goto u
	}
	N = 16
	O = 4
	am = 0
v:
	aM = *I(p.Add(a, v(u(c))+8))
	e = aM + N
	*I(p.Add(a, base.MemoryEA(m, v(u(e+-8)), 0, 4))) = -1
	an = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e+-12)), 0, 1))) = b(an)
	*I(p.Add(a, base.MemoryEA(m, v(u(e+-16)), 0, 4))) = an
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 4)))
	P = aO + O
	ao = P + 4
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 1))))
	ap = aN&-256 | aP
	*I(p.Add(a, u(e))) = ap
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+-4)), 0, 4))) = aQ
	aR = i(*H(p.Add(a, base.MemoryEA(m, v(u(P+5)), 0, 2))))
	aq = aR<<8 | ap&-16776961
	*I(p.Add(a, u(e))) = aq
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	*I(p.Add(a, u(e))) = aq&-520093697 | aS&520093696
	ar = am + 1
	aT = i(*H(p.Add(a, v(u(c))+2)))
	if u(ar) < u(aT) {
		N = N + 20
		O = O + 24
		am = ar
		goto v
	}
u:
	Fn53947(m, c, d)
	a = m.M
	Fn58034(m, n, c)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *I(p.Add(a, v(u(l0))+12))
	aW = *I(p.Add(a, v(u(l0))+24))
	aX = Fn57815(m, n, aV, aW, l0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4))) = as
	*I(p.Add(a, base.MemoryEA(m, v(u(as)), 52, 4))) = 1
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 168, 8)))
	*J(p.Add(a, v(u(l0))+56)) = a4
h:
	return
a:
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 40, 4))) = s + T
	V = r + s
	goto k
j:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 4)))
	r = q
	s = aB
	goto c
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 40, 4))) = z + f
	A = y + z
	goto m
l:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 40, 4)))
	y = x
	z = aE
	goto d
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 40, 4))) = L + ag
	c = K + L
	goto q
p:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 40, 4)))
	K = G
	L = aK
	goto e
s:
	al = ak + k*20
	goto t
}
func Fn58300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, V, c, y, e, W, X, q, Y, r, Z, z, s, t, k, aa i
	var ab, ac, A, C, ad, D, ae, E, af, l, f, ag, ah, ai, aj, F i
	var ak, G, g, al, am, K, an, L, ao, N, n, h, ap, w, o, d i
	var O, P, Q, R, aq, ar, S, as, at, au, av, aw, T, U, ax, ay i
	var az, aA, aB, aC i
	var aD j
	x = 0
	V = m.G0
	c = V - 432
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 428, 4))) = x
	*I(p.Add(a, v(u(c))+16)) = 100
	if l0 == x {
		goto f
	}
	if l2 == 0 {
		goto g
	}
	if l1 == 0 {
		goto h
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	if y == 0 {
		goto i
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 100, 4)))
	if l3 != 0 {
		q = l3
		goto j
	}
	*I(p.Add(a, v(u(c))+12)) = 794
	*I(p.Add(a, v(u(c))+8)) = 503767
	aD = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = aD
	W = Fn59087(m, l1, l2, c+16, -1, c, c+428)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	q = W
j:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4)))
	r = i(u(Y)>>13) & 1023
	Fn53946(m, l0, e, r)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if r == 0 {
		goto k
	}
	z = 8
	s = z
	t = 16
	k = 0
l:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 47, 1))))
	if ac&4 != 0 {
		goto m
	}
	A = 10
n:
	C = i(u(ab)>>(uint(A)%32)) & 1023
	if k != 0 {
		D = 0
		goto o
	}
	ad = i(*B(p.Add(a, v(u(e))+33)))
	D = i(u(ad&16) >> 4)
o:
	if C == 0 {
		goto p
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 60, 4)))
	E = ae + k*12
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	l = af
	f = 0
q:
	if f != 0 {
		goto r
	}
	ag = i(*B(p.Add(a, v(u(l2))+33)))
	if (D^-1)&i(u(ag&16)>>4) != 0 {
		goto c
	}
r:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if ah != ai {
		goto c
	}
	aj = i(*H(p.Add(a, base.MemoryEA(m, v(u(l+8)), 0, 2))))
	F = aj & 4095
	if F == 0 {
		g = f
		goto d
	}
	ak = i(*H(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 2))))
	if u(ak&4095+-1) < u(F) {
		g = f
		goto d
	}
c:
	G = f + 1
	if C != G {
		l = l + 12
		f = G
		goto q
	}
p:
	g = -1
d:
	if g == -1 {
		goto s
	}
	al = i(*B(p.Add(a, v(u(l2))+47)))
	if al&4 == 0 {
		n = g
		goto t
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	K = am + g*12
	an = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 16, 4)))
	ao = i(*H(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 2))))
	if ao&4095 != 0 {
		goto u
	}
	N = L & 32767
v:
	n = N
t:
	h = aa + t
	if n != 0 {
		goto w
	}
	w = 0
x:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(q+12+n<<2)), 0, 4)))
	if 0 <= o {
		goto y
	}
	d = -1
b:
	O = l1 + w
	*I(p.Add(a, base.MemoryEA(m, v(u(h+-16)), 0, 4))) = O
	P = h + -8
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = d
	Q = h + -12
	R = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))) = b(R)
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 60, 4)))
	ar = i(*H(p.Add(a, base.MemoryEA(m, v(u(aq+s)), 0, 2))))
	S = ar & 4095
	if S == R {
		goto e
	}
	if d == -1 {
		goto e
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(h+-4)), 0, 4)))
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 3, 1))))
	au = Fn54296(m, as, at&31, S, d, O)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*I(p.Add(a, u(P))) = au
	aw = 0
	*B(p.Add(a, u(Q))) = b(aw)
e:
	T = k + 1
	if r != T {
		s = s + 12
		t = t + 20
		k = T
		goto l
	}
k:
	U = *I(p.Add(a, v(u(c))+428))
	if U == 0 {
		goto z
	}
	Fn58295(m, U)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
z:
	m.G0 = c + 432
	return
s:
	Fn58989(m, 983052, 503767, 812)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn58989(m, 414941, 503767, 787)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn58989(m, 502297, 503767, 785)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn58989(m, 37170, 503767, 784)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn58989(m, 358431, 503767, 783)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
m:
	A = 20
	goto n
u:
	N = i(u(L) >> 16)
	goto v
w:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(q+z+n<<2)), 0, 4)))
	w = ap & 268435455
	goto x
y:
	if o&536870912 != 0 {
		d = -2
		goto b
	}
	if o&268435456 != 0 {
		d = -5
		goto b
	}
	d = o&268435455 - w
	goto b
}
func Fn58338(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var A, h, C, d, D, j, E, F, G, H, J, K, L, N, O, P i
	var Q, c, R, k, l, S, q, T, r, U, V, W, X, Y, Z, e i
	var s, aa, t, ab, ac, f, g, ad, ae, w, n, x, o, y, af, ag i
	var ah, z, ai, aj i
	_, _, _, _, _, _ = E, H, K, N, P, ai
	A = m.G0
	h = A - 160
	m.G0 = h
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 68, 4)))
	if C == 0 {
		goto e
	}
	d = Fn52838(m, h, 1, 14055)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 156, 4))) = 2515
	*I(p.Add(a, v(u(d))+152)) = 512284
	*I(p.Add(a, u(d))) = 11200404
	j = d + 4
	E = Fn9639(m, j, 1544967, 12)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	H = Fn54262(m, j, G+20)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	K = Fn9639(m, j, 1544701, 13)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	N = Fn54261(m, j, l2+12)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	ai = Fn59017(m, d)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c = *I(p.Add(a, v(u(l1))+20))
	R = *I(p.Add(a, v(u(l1))+36))
	switch R + -1 {
	case 0, 3, 11:
		goto f
	default:
	case 4:
		goto g
	case 5:
		goto h
	case 12:
		goto i
	case 13, 14, 15:
		goto j
	}
	if l4 == 0 {
		goto a
	}
	base.MemoryCopy(m, l0, l3, l4)
a:
	m.G0 = h + 160
	return
b:
	return
c:
	m.ExcPending = 0
	m.G0 = h
	P = Fn59017(m, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if l4 == 0 {
		goto k
	}
	base.MemoryCopy(m, l0, l3, l4)
k:
	af = *I(p.Add(a, v(u(l1))+52))
	if af != 1 {
		goto l
	}
	ag = *I(p.Add(a, v(u(l1))+56))
	if ag != 1 {
		goto m
	}
l:
	ah = *I(p.Add(a, v(u(l1))+64))
	if ah == 0 {
		goto a
	}
	if u(c) <= u(l4) {
		goto a
	}
m:
	z = c - l4
	if z == 0 {
		goto a
	}
	base.MemoryFill(m, l0+l4, i(32), z)
	goto a
j:
	if c == 0 {
		goto n
	}
	base.MemoryFill(m, l0, i(0), c)
n:
	w = c + -8
	n = l0
	x = w
	o = l4
o:
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(o)
	y = x + -1
	if y != 0 {
		n = n + 1
		x = y
		o = i(u(o) >> 8)
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w+l0)), 0, 4))) = l3
	goto a
g:
	Fn58082(m, l0, c, l3, l4)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	goto a
f:
	W = *I(p.Add(a, v(u(l1))+40))
	if W != 15 {
		goto p
	}
	X = *I(p.Add(a, v(u(l1))+44))
	Y = Fn58080(m, l0, l4, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if l4 == 0 {
		goto a
	}
	base.MemoryCopy(m, Y, l3, l4)
	goto a
h:
	k = l3
	l = l4
q:
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+-1+l)), 0, 1))) = b(S)
	q = l + -1
	if q != 0 {
		k = k + 1
		l = q
		goto q
	}
	T = *I(p.Add(a, v(u(l1))+60))
	if T != 0 {
		goto a
	}
	r = l0 + l4 + -1
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	V = U ^ 128
	*B(p.Add(a, u(r))) = b(V)
	goto a
p:
	if l4 == 0 {
		goto r
	}
	base.MemoryCopy(m, l0, l3, l4)
r:
	e = l0 + l4
	s = *I(p.Add(a, v(u(l1))+52))
	switch s + -2 {
	case 0:
		goto s
	default:
		f = e
		g = s
	case 2:
		goto t
	}
d:
	Fn58083(m, g, f, l0+c-f)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	goto a
s:
	t = 2
	if l4&1 == 0 {
		f = e
		g = t
		goto d
	}
	if u(c) <= u(l4) {
		f = e
		g = t
		goto d
	}
	ab = 32
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(ab)
	ac = *I(p.Add(a, v(u(l1))+52))
	f = e + 1
	g = ac
	goto d
t:
	if l4&3 == 0 {
		f = e
		g = 4
		goto d
	}
	Fn58989(m, 1453435, 512284, 2585)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn59487(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, e, k, g, f, C, D, c, E, F, G, K, l, L, d, N i
	var O, P, Q, R, S, T, U, V, n, o, q, r, s, W, X, Y i
	var Z, aa, ab i
	var t, w, ac, x, y, ad, ae, z j
	_, _, _, _ = C, R, U, Z
	A = m.G0
	e = A - 16
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
	*J(p.Add(a, v(u(l0))+4)) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = 481036337152
	*J(p.Add(a, v(u(l0))+16)) = 878368812
	*I(p.Add(a, u(l0))) = 11254592
	base.MemoryFill(m, l0+32, i(0), i(132))
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 8))) = t
	*I(p.Add(a, v(u(l0))+164)) = l0 + 168
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+180)), 0, 8))) = t
	k = 11254696
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4))) = k
	*I(p.Add(a, v(u(l0))+168)) = 11476912
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = k
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 1))) = b(g)
	*I(p.Add(a, v(u(l0))+196)) = g
	*B(p.Add(a, v(u(l0))+192)) = b(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = g
	if l1 != 0 {
		goto f
	}
	f = e + 12
g:
	C = Fn60591(m, l0+16, 0, 0, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = Fn60392(m, 44)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if c == 0 {
		goto h
	}
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = w
	*I(p.Add(a, u(c))) = l0
	*I(p.Add(a, v(u(c))+4)) = 11535592
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = w
	Fn60644(m, c+4, 8, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto i
	}
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 8))) = x
	*I(p.Add(a, v(u(c))+24)) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 8))) = x
	*I(p.Add(a, v(u(e))+8)) = c
d:
	d = Fn60392(m, 812)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if d == 0 {
		goto j
	}
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 796, 8))) = y
	*I(p.Add(a, v(u(d))+4)) = l0
	*I(p.Add(a, v(u(d))+792)) = 11535592
	*I(p.Add(a, u(d))) = 11254756
	*J(p.Add(a, base.MemoryEA(m, v(u(d+804)), 0, 8))) = y
	Fn60644(m, d+792, 8, f)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto k
	}
	z = 0
	*J(p.Add(a, v(u(d))+8)) = z
	r = 0
	*H(p.Add(a, v(u(d))+536)) = h(r)
	*J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8))) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 4))) = r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if 1 <= s {
		goto l
	}
	*I(p.Add(a, v(u(l0))+144)) = d
	*I(p.Add(a, v(u(l0))+148)) = c
e:
	m.G0 = e + 16
	return l0
c:
	if c == 0 {
		goto e
	}
	Z = Fn60645(m, c+4)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	Fn60393(m, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	goto e
j:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if 0 < n {
		q = n
		goto m
	}
	o = 7
	*I(p.Add(a, u(f))) = o
	q = o
m:
	*I(p.Add(a, v(u(l0))+132)) = q
	goto c
a:
	T = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	U = Fn59267(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(ae)
		m.ExcPending = 1
	}
b:
	return 0
f:
	f = l1
	goto g
h:
	l = 0
	*I(p.Add(a, v(u(e))+8)) = l
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if l < L {
		goto d
	}
	*I(p.Add(a, u(f))) = 7
	goto d
i:
	G = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	Fn60393(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
	goto a
k:
	P = i(m.ExcTag)
	ad = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	Fn60393(m, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn59488(m, e+8)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(ad)
		m.ExcPending = 1
	}
	goto a
l:
	*I(p.Add(a, v(u(l0))+132)) = s
	W = *I(p.Add(a, u(d)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	m.T0[X].(func(*base.Module, i))(m, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn59898(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, k, F, G, J, d, e, l, c, n, b, o, q, g, r, s i
	var t, K, w, L, N, h, x, y, z, A, O, C, P, Q, f, D i
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 0
	if 55295 < u(l0) {
		goto f
	}
	E = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>4)&268435454)), 11302144, 2))))
	d = E<<2 + l0&31
a:
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(d<<1)), 11302144, 2))))
	if e&8 != 0 {
		goto g
	}
	if e&2 == 0 {
		f = l0
		goto b
	}
	f = l0 + base.I32_extend16_s(e)>>7
b:
	if f == l0 {
		goto h
	}
	D = 0
i:
	return f ^ D
f:
	if 65535 < u(l0) {
		goto j
	}
	if u(l0) < 56320 {
		goto k
	}
	k = 0
l:
	F = i(*H(p.Add(a, base.MemoryEA(m, v(u(k+i(u(l0)>>4)&268435454)), 11302144, 2))))
	d = F<<2 + l0&31
	goto a
j:
	if u(l0) <= 1114111 {
		goto m
	}
	d = 3596
	goto a
k:
	k = 640
	goto l
m:
	if !(u(l0) <= 919551) {
		d = 13368
		goto a
	}
	G = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>10)&4194302)), 11306304, 2))))
	J = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>4)&126+G<<1)), 11302144, 2))))
	d = J<<2 + l0&31
	goto a
d:
	return 105
n:
	return l0 ^ -1
g:
	l = i(u(e)>>3) & 8190
	c = l + 11298050
	n = i(*T(p.Add(a, base.MemoryEA(m, v(u(l)), 11298048, 2))))
	b = n & 65535
	if -1 < n {
		goto o
	}
	if l2&7 != 0 {
		goto p
	}
	if l0 == 73 {
		goto d
	}
	if l0 == 304 {
		*I(p.Add(a, u(l1))) = 11296400
		return 2
	}
c:
	if b&512 == 0 {
		goto q
	}
	return l0 ^ -1
r:
	if l0 == 304 {
		goto d
	}
	goto c
o:
	if b&128 == 0 {
		goto c
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(b&127)), 11296144, 1))))
	q = 2
	if b&256 != 0 {
		goto s
	}
	g = c + o<<1
t:
	r = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	s = i(u(r)>>4) & 15
	if s == 0 {
		goto c
	}
	*I(p.Add(a, u(l1))) = g + r&15<<1 + 2
	return s
p:
	if l0 != 73 {
		goto r
	}
	return 305
s:
	g = c + o<<(uint(q)%32) + q
	goto t
q:
	if e&2 == 0 {
		goto e
	}
	if b&16 == 0 {
		goto e
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(b&15)), 11296144, 1))))
	if b&256 != 0 {
		goto u
	}
	K = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+t<<1)), 0, 2))))
	h = K
v:
	if b&1024 != 0 {
		goto w
	}
	x = h
x:
	return x + l0
e:
	if b&2 == 0 {
		goto y
	}
	y = 1
z:
	z = -1
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(j(z<<(uint(y)%32))^j(z))&b)), 11296144, 1))))
	if b&256 != 0 {
		goto A
	}
	O = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+A<<1)), 0, 2))))
	f = O
	goto b
u:
	w = c + t<<2
	L = i(*H(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 2))))
	N = i(*H(p.Add(a, base.MemoryEA(m, v(u(w)), 2, 2))))
	h = L<<16 | N
	goto v
w:
	x = 0 - h
	goto x
y:
	if b&1 == 0 {
		goto n
	}
	y = 0
	goto z
A:
	C = c + A<<2
	P = i(*H(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 2))))
	Q = i(*H(p.Add(a, base.MemoryEA(m, v(u(C)), 2, 2))))
	f = P<<16 | Q
	goto b
h:
	D = -1
	goto i
}
func Fn60307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, aq, ar, as, d, j, e, k, f, b, a7, a8, a9, at, au, av i
	var aw, o, l, Z, ba, bb, ax, x, ay, az, aa, bc, y, z, aA, A i
	var aB, ab, aC, ac, bd, be, aD, C, aE, aF, ad, bf, D, E, aG, F i
	var aH, t, ae, bg, bh, aI, G, aJ, aK, af, bi, J, K, aL, L, aM i
	var q, ag, g, c, bj, bk, bl, aN, aO, aP, aQ, r, n, ah, bm, bn i
	var aR, N, aS, aT, ai, bo, O, P, aU, Q, aV, aj, aW, ak, bp, bq i
	var aX, R, aY, aZ, al, br, S, T, a0, U, a1, w, am, bs, bt, a2 i
	var V, a3, a4, an, bu, W, X, a5, Y, a6, s, ao, h i
	_, _, _, _, _, _ = bc, bf, bi, bo, br, bu
	ap = l0 + 520
	aq = l0 + 4
	ar = l0 + 264
	as = l0 + 776
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 832, 4)))
	j = *I(p.Add(a, v(u(l0))+828))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 844, 4)))
	k = *I(p.Add(a, v(u(l0))+840))
	if l3 != 0 {
		goto l
	}
	f = l1
m:
	b = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 2))))
	if 255 < u(b) {
		goto n
	}
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aq+b)), 0, 1))))
	if a7 == 0 {
		q = f
		goto b
	}
	h = f
a:
	return h
l:
	g = l1
o:
	c = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	if 255 < u(c) {
		goto p
	}
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(aq+c)), 0, 1))))
	if bj != 0 {
		s = g
		goto c
	}
	h = g
	goto a
b:
	ag = q + 2
	if u(ag) < u(l2) {
		f = ag
		goto m
	}
	h = ag
	goto a
n:
	if 2047 < u(b) {
		goto q
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(ar+b&63<<2)), 0, 4)))
	if i(u(a8)>>(uint(i(u(b)>>6))%32))&1 == 0 {
		q = f
		goto b
	}
	h = f
	goto a
q:
	if 63487 < u((b+8192)&65535) {
		goto r
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(ap+i(u(b)>>4)&252)), 0, 4)))
	at = i(u(b) >> 12)
	au = i(u(a9)>>(uint(at)%32)) & 65537
	if 1 < u(au) {
		goto s
	}
	if au == 0 {
		q = f
		goto b
	}
	h = f
	goto a
r:
	if 56319 < u(b) {
		goto j
	}
	ab = f + 2
	if ab == l2 {
		goto j
	}
	aC = i(*H(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 2))))
	if 64511 < u((aC+8192)&65535) {
		goto t
	}
j:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 848, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(ac+j<<2)), 0, 4)))
	if bd <= b {
		goto u
	}
	aH = j
v:
	if aH&1 == 0 {
		q = f
		goto b
	}
	h = f
	goto a
s:
	av = 2
	aw = as + at<<(uint(av)%32)
	o = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(aw+4)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 848, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(Z+o<<(uint(av)%32))), 0, 4)))
	if ba <= b {
		goto w
	}
	aB = o
x:
	if aB&1 == 0 {
		q = f
		goto b
	}
	h = f
	goto a
w:
	if l <= o {
		A = l
		goto d
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(Z+l<<2+-4)), 0, 4)))
	if bb <= b {
		A = l
		goto d
	}
	ax = (l + o) >> 1
	if ax == o {
		A = l
		goto d
	}
	x = ax
	ay = o
	az = l
y:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z+x<<2)), 0, 4)))
	bc = base.B2i32(b < aa)
	if b < aa {
		goto z
	}
	y = x
A:
	if b < aa {
		goto B
	}
	z = az
C:
	aA = (y + z) >> 1
	if y != aA {
		x = aA
		ay = y
		az = z
		goto y
	}
	A = z
d:
	aB = A
	goto x
z:
	y = ay
	goto A
B:
	z = x
	goto C
t:
	t = b<<10 + aC + -56613888
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 848, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(ae+k<<2)), 0, 4)))
	if bg <= t {
		goto D
	}
	aM = k
E:
	if aM&1 != 0 {
		h = f
		goto a
	}
	q = ab
	goto b
u:
	if d <= j {
		F = d
		goto e
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(ac+d<<2+-4)), 0, 4)))
	if be <= b {
		F = d
		goto e
	}
	aD = (d + j) >> 1
	if aD == j {
		F = d
		goto e
	}
	C = aD
	aE = j
	aF = d
F:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac+C<<2)), 0, 4)))
	bf = base.B2i32(b < ad)
	if b < ad {
		goto G
	}
	D = C
H:
	if b < ad {
		goto I
	}
	E = aF
J:
	aG = (D + E) >> 1
	if D != aG {
		C = aG
		aE = D
		aF = E
		goto F
	}
	F = E
e:
	aH = F
	goto v
G:
	D = aE
	goto H
I:
	E = C
	goto J
D:
	if e <= k {
		L = e
		goto f
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(ae+e<<2+-4)), 0, 4)))
	if bh <= t {
		L = e
		goto f
	}
	aI = (e + k) >> 1
	if aI == k {
		L = e
		goto f
	}
	G = aI
	aJ = k
	aK = e
K:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae+G<<2)), 0, 4)))
	bi = base.B2i32(t < af)
	if t < af {
		goto L
	}
	J = G
M:
	if t < af {
		goto N
	}
	K = aK
O:
	aL = (J + K) >> 1
	if J != aL {
		G = aL
		aJ = J
		aK = K
		goto K
	}
	L = K
f:
	aM = L
	goto E
L:
	J = aJ
	goto M
N:
	K = G
	goto O
P:
	h = ao
	goto a
c:
	ao = s + 2
	if u(ao) < u(l2) {
		g = ao
		goto o
	}
	goto P
p:
	if 2047 < u(c) {
		goto Q
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(ar+c&63<<2)), 0, 4)))
	if i(u(bk)>>(uint(i(u(c)>>6))%32))&1 != 0 {
		s = g
		goto c
	}
	h = g
	goto a
Q:
	if 63487 < u((c+8192)&65535) {
		goto R
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(ap+i(u(c)>>4)&252)), 0, 4)))
	aN = i(u(c) >> 12)
	aO = i(u(bl)>>(uint(aN)%32)) & 65537
	if 1 < u(aO) {
		goto S
	}
	if aO != 0 {
		s = g
		goto c
	}
	h = g
	goto a
R:
	if 56319 < u(c) {
		goto k
	}
	aj = g + 2
	if aj == l2 {
		goto k
	}
	aW = i(*H(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 2))))
	if 64511 < u((aW+8192)&65535) {
		goto T
	}
k:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 848, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(ak+j<<2)), 0, 4)))
	if bp <= c {
		goto U
	}
	a1 = j
V:
	if a1&1 != 0 {
		s = g
		goto c
	}
	h = g
	goto a
S:
	aP = 2
	aQ = as + aN<<(uint(aP)%32)
	r = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(aQ+4)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 848, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(ah+r<<(uint(aP)%32))), 0, 4)))
	if bm <= c {
		goto W
	}
	aV = r
X:
	if aV&1 != 0 {
		s = g
		goto c
	}
	h = g
	goto a
W:
	if n <= r {
		Q = n
		goto g
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(ah+n<<2+-4)), 0, 4)))
	if bn <= c {
		Q = n
		goto g
	}
	aR = (n + r) >> 1
	if aR == r {
		Q = n
		goto g
	}
	N = aR
	aS = r
	aT = n
Y:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah+N<<2)), 0, 4)))
	bo = base.B2i32(c < ai)
	if c < ai {
		goto Z
	}
	O = N
aa:
	if c < ai {
		goto ab
	}
	P = aT
ac:
	aU = (O + P) >> 1
	if O != aU {
		N = aU
		aS = O
		aT = P
		goto Y
	}
	Q = P
g:
	aV = Q
	goto X
Z:
	O = aS
	goto aa
ab:
	P = N
	goto ac
T:
	w = c<<10 + aW + -56613888
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 848, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(am+k<<2)), 0, 4)))
	if bs <= w {
		goto ad
	}
	a6 = k
ae:
	if a6&1 == 0 {
		h = g
		goto a
	}
	s = aj
	goto c
U:
	if d <= j {
		U = d
		goto h
	}
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(ak+d<<2+-4)), 0, 4)))
	if bq <= c {
		U = d
		goto h
	}
	aX = (d + j) >> 1
	if aX == j {
		U = d
		goto h
	}
	R = aX
	aY = j
	aZ = d
af:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak+R<<2)), 0, 4)))
	br = base.B2i32(c < al)
	if c < al {
		goto ag
	}
	S = R
ah:
	if c < al {
		goto ai
	}
	T = aZ
aj:
	a0 = (S + T) >> 1
	if S != a0 {
		R = a0
		aY = S
		aZ = T
		goto af
	}
	U = T
h:
	a1 = U
	goto V
ag:
	S = aY
	goto ah
ai:
	T = R
	goto aj
ad:
	if e <= k {
		Y = e
		goto i
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(am+e<<2+-4)), 0, 4)))
	if bt <= w {
		Y = e
		goto i
	}
	a2 = (e + k) >> 1
	if a2 == k {
		Y = e
		goto i
	}
	V = a2
	a3 = k
	a4 = e
ak:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am+V<<2)), 0, 4)))
	bu = base.B2i32(w < an)
	if w < an {
		goto al
	}
	W = V
am:
	if w < an {
		goto an
	}
	X = a4
ao:
	a5 = (W + X) >> 1
	if W != a5 {
		V = a5
		a3 = W
		a4 = X
		goto ak
	}
	Y = X
i:
	a6 = Y
	goto ae
al:
	W = a3
	goto am
an:
	X = V
	goto ao
}
func Fn60552(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var z, I, J, K, L, N, O, A, B, C, P, Q, n, R, o, q i
	var D, E, S, T, r, ad, e, s, ae, f, af, F, G, t, w, U i
	var V, W, X, Y, Z, x, g, b, c, h, y, aa, ag, ah, l, ab i
	var ai, aj, j, k, ac, d i
	if -1 < l3&l1 {
		goto j
	}
	if l0 == l2 {
		goto d
	}
	z = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 2))))
	I = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 2))))
	if z == I {
		goto k
	}
	J = 0
	x = J
	g = l2
	b = z
	c = I
	h = l0
	y = J
c:
	if l5 == 0 {
		j = b
		k = c
		goto b
	}
	if u(b) < 55296 {
		j = b
		k = c
		goto b
	}
	if u(c) < 55296 {
		j = b
		k = c
		goto b
	}
	if 56319 < u(b) {
		goto e
	}
	aa = h + 2
	if aa == x {
		goto e
	}
	ag = i(*H(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 2))))
	if ag&64512 == 56320 {
		l = b
		goto f
	}
e:
	if l0 == h {
		goto g
	}
	if b&64512 != 56320 {
		goto g
	}
	ah = i(*H(p.Add(a, base.MemoryEA(m, v(u(h+-2)), 0, 2))))
	if ah&64512 == 55296 {
		l = b
		goto f
	}
g:
	l = b + -10240
f:
	if 56319 < u(c) {
		goto h
	}
	ab = g + 2
	if ab == y {
		goto h
	}
	ai = i(*H(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 2))))
	if ai&64512 == 56320 {
		j = l
		k = c
		goto b
	}
h:
	if l2 == g {
		goto i
	}
	if c&64512 != 56320 {
		goto i
	}
	aj = i(*H(p.Add(a, base.MemoryEA(m, v(u(g+-2)), 0, 2))))
	if aj&64512 == 55296 {
		j = l
		k = c
		goto b
	}
i:
	j = l
	k = c + -10240
b:
	ac = 65535
	d = j&ac - k&ac
a:
	return d
d:
	return 0
j:
	if l4 == 0 {
		goto l
	}
	n = 0
	if l0 == l2 {
		d = n
		goto a
	}
	if l1 == 0 {
		d = n
		goto a
	}
	R = l1 << 1
	o = l2
	q = l0
	D = R + -2
m:
	E = i(*H(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 2))))
	S = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))))
	if E != S {
		goto n
	}
	if E == 0 {
		d = n
		goto a
	}
	T = 2
	if D != 0 {
		o = o + T
		q = q + T
		D = D + -2
		goto m
	}
	d = n
	goto a
k:
	K = l2
	L = z
	N = l0
o:
	if L&65535 == 0 {
		goto d
	}
	O = 2
	A = N + O
	B = i(*H(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 2))))
	C = K + O
	P = i(*H(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 2))))
	if B == P {
		K = C
		L = B
		N = A
		goto o
	}
	Q = 0
	x = Q
	g = C
	b = B
	c = P
	h = A
	y = Q
	goto c
l:
	if -1 < l1 {
		e = l1
		goto p
	}
	r = 0
q:
	ad = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0+r)), 0, 2))))
	if ad != 0 {
		r = r + 2
		goto q
	}
	e = (r + 0) >> 1
p:
	if -1 < l3 {
		f = l3
		goto r
	}
	s = 0
s:
	ae = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2+s)), 0, 2))))
	if ae != 0 {
		s = s + 2
		goto s
	}
	f = (s + 0) >> 1
r:
	af = base.B2i32(e < f)
	F = base.B2i32(f < e) - af
	if l0 == l2 {
		d = F
		goto a
	}
	if e < f {
		goto t
	}
	G = f
u:
	if G == 0 {
		d = F
		goto a
	}
	t = l2
	w = l0
	U = G << 1
v:
	V = i(*H(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 2))))
	W = i(*H(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 2))))
	if V != W {
		goto w
	}
	X = 2
	Y = U + -2
	if Y != 0 {
		t = t + X
		w = w + X
		U = Y
		goto v
	}
	d = F
	goto a
n:
	x = l0 + R
	g = o
	b = E
	c = S
	h = q
	y = l2 + l1<<1
	goto c
t:
	G = e
	goto u
w:
	Z = 1
	x = l0 + e<<(uint(Z)%32)
	g = t
	b = V
	c = W
	h = w
	y = l2 + f<<(uint(Z)%32)
	goto c
}
func Fn61880(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bl, c, bm, bn, T, U, d, V, bo, bp, W, X, z, n, o, Y i
	var Z, aa, ab, ac, ad, ae, af, ag, ah, bq, br, ai, aj, e, ak, bs i
	var bt, bu, bv, al, am, f, an, bw, bx, ao, ap, q, g, r, aq, ar i
	var D, as, at, E, au, av, F, s, aw, ax, ay, az, by, bz, aA, aB i
	var h, aC, bA, bB, aD, aE, A, t, w, aF, aG, aH, aI, aJ, aK, aL i
	var aM, aN, aO, bC, bD, aP, aQ, k, aR, bE, bF, aS, aT, C, x, y i
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, bG, a4, l, a5 i
	var G, a6, bH, bI, bJ, bK, a7, bL, a8, H, K, L, a9, bM, bN, bO j
	var bP, ba, bQ, bb, bc, bR, bS, bT, bU, bd, bV, be, N, O, bf, bW j
	var bX, bY, bZ, bg, b0, bh, P, Q, bi, b1, b2, b3, b4, bj, b5, bk j
	var R, S j
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))))
	if bl != 1 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
		goto a
	}
	if l1 == 0 {
		goto d
	}
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
	if bm != 0 {
		goto e
	}
	bn = 0
	T = *I(p.Add(a, base.MemoryEA(m, 0, 18701440, 4)))
	if T == bn {
		goto f
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	d = U
g:
	G = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8))) = -1
	V = d + 32
	if u(V) < u(U+T<<5) {
		d = V
		goto g
	}
f:
	bo = 1
	*B(p.Add(a, v(u(l1))+1)) = b(bo)
e:
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	W = 0
	X = *I(p.Add(a, base.MemoryEA(m, 0, 18701440, 4)))
	if X == W {
		goto h
	}
	z = W
i:
	n = c + z
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	if a6 == 0 {
		goto j
	}
	o = bp + z
	bH = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	*J(p.Add(a, u(o))) = bH + a6
	Y = 8
	Z = o + Y
	bI = *J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8)))
	aa = n + Y
	bJ = *J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8)))
	*J(p.Add(a, u(Z))) = bI + bJ
	ab = 16
	ac = o + ab
	bK = *J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8)))
	ad = n + ab
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8)))
	if v(bK) <= v(a7) {
		goto k
	}
	*J(p.Add(a, u(ac))) = a7
k:
	ae = 24
	af = o + ae
	bL = *J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8)))
	ag = n + ae
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8)))
	if v(a8) <= v(bL) {
		goto l
	}
	*J(p.Add(a, u(af))) = a8
l:
	H = 0
	*J(p.Add(a, u(n))) = H
	*J(p.Add(a, u(aa))) = H
	*J(p.Add(a, u(ad))) = -1
	*J(p.Add(a, u(ag))) = H
j:
	ah = z + 32
	if u(c+ah) < u(c+X<<5) {
		z = ah
		goto i
	}
h:
	return
a:
	return
d:
	if l2 == 0 {
		goto b
	}
	if l3 == 0 {
		goto b
	}
	bq = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1, 1))))
	if bq != 0 {
		goto m
	}
	br = 0
	ai = *I(p.Add(a, base.MemoryEA(m, 0, 18701440, 4)))
	if ai == br {
		goto n
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	e = aj
o:
	K = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = K
	*J(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 8))) = K
	*J(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 8))) = K
	*J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8))) = -1
	ak = e + 32
	if u(ak) < u(aj+ai<<5) {
		e = ak
		goto o
	}
n:
	bs = 1
	*B(p.Add(a, v(u(l2))+1)) = b(bs)
m:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 1, 1))))
	if bu != 0 {
		goto p
	}
	bv = 0
	al = *I(p.Add(a, base.MemoryEA(m, 0, 18701440, 4)))
	if al == bv {
		goto q
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	f = am
r:
	L = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = L
	*J(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 8))) = L
	*J(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 8))) = L
	*J(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 8))) = -1
	an = f + 32
	if u(an) < u(am+al<<5) {
		f = an
		goto r
	}
q:
	bw = 1
	*B(p.Add(a, v(u(l3))+1)) = b(bw)
p:
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	ao = 0
	ap = *I(p.Add(a, base.MemoryEA(m, 0, 18701440, 4)))
	if ap == ao {
		goto s
	}
	q = ao
t:
	g = c + q
	a9 = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	if a9 == 0 {
		goto u
	}
	r = bt + q
	bM = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, u(r))) = bM + a9
	aq = 8
	ar = r + aq
	bN = *J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8)))
	D = g + aq
	bO = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8)))
	*J(p.Add(a, u(ar))) = bN + bO
	as = 16
	at = r + as
	bP = *J(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 8)))
	E = g + as
	ba = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	if v(bP) <= v(ba) {
		goto v
	}
	*J(p.Add(a, u(at))) = ba
v:
	au = 24
	av = r + au
	bQ = *J(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 8)))
	F = g + au
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	if v(bb) <= v(bQ) {
		goto w
	}
	*J(p.Add(a, u(av))) = bb
w:
	bc = *J(p.Add(a, u(g)))
	if bc == 0 {
		goto c
	}
	s = bx + q
	bR = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(a, u(s))) = bR + bc
	aw = s + 8
	bS = *J(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 8)))
	bT = *J(p.Add(a, u(D)))
	*J(p.Add(a, u(aw))) = bS + bT
	ax = s + 16
	bU = *J(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 8)))
	bd = *J(p.Add(a, u(E)))
	if v(bU) <= v(bd) {
		goto x
	}
	*J(p.Add(a, u(ax))) = bd
x:
	ay = s + 24
	bV = *J(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 8)))
	be = *J(p.Add(a, u(F)))
	if v(be) <= v(bV) {
		goto c
	}
	*J(p.Add(a, u(ay))) = be
c:
	N = 0
	*J(p.Add(a, u(g))) = N
	*J(p.Add(a, u(D))) = N
	*J(p.Add(a, u(E))) = -1
	*J(p.Add(a, u(F))) = N
u:
	az = q + 32
	if u(c+az) < u(c+ap<<5) {
		q = az
		goto t
	}
s:
	return
b:
	if l2 == 0 {
		goto y
	}
	by = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1, 1))))
	if by != 0 {
		goto z
	}
	bz = 0
	aA = *I(p.Add(a, base.MemoryEA(m, 0, 18701440, 4)))
	if aA == bz {
		goto A
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	h = aB
B:
	O = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = O
	*J(p.Add(a, base.MemoryEA(m, v(u(h+8)), 0, 8))) = O
	*J(p.Add(a, base.MemoryEA(m, v(u(h+24)), 0, 8))) = O
	*J(p.Add(a, base.MemoryEA(m, v(u(h+16)), 0, 8))) = -1
	aC = h + 32
	if u(aC) < u(aB+aA<<5) {
		h = aC
		goto B
	}
A:
	bA = 1
	*B(p.Add(a, v(u(l2))+1)) = b(bA)
z:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	aD = 0
	aE = *I(p.Add(a, base.MemoryEA(m, 0, 18701440, 4)))
	if aE == aD {
		goto C
	}
	A = aD
D:
	t = c + A
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	if bf == 0 {
		goto E
	}
	w = bB + A
	bW = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, u(w))) = bW + bf
	aF = 8
	aG = w + aF
	bX = *J(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 8)))
	aH = t + aF
	bY = *J(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 8)))
	*J(p.Add(a, u(aG))) = bX + bY
	aI = 16
	aJ = w + aI
	bZ = *J(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 8)))
	aK = t + aI
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 8)))
	if v(bZ) <= v(bg) {
		goto F
	}
	*J(p.Add(a, u(aJ))) = bg
F:
	aL = 24
	aM = w + aL
	b0 = *J(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 8)))
	aN = t + aL
	bh = *J(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 8)))
	if v(bh) <= v(b0) {
		goto G
	}
	*J(p.Add(a, u(aM))) = bh
G:
	P = 0
	*J(p.Add(a, u(t))) = P
	*J(p.Add(a, u(aH))) = P
	*J(p.Add(a, u(aK))) = -1
	*J(p.Add(a, u(aN))) = P
E:
	aO = A + 32
	if u(c+aO) < u(c+aE<<5) {
		A = aO
		goto D
	}
C:
	return
y:
	if l3 == 0 {
		goto H
	}
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 1, 1))))
	if bC != 0 {
		goto I
	}
	bD = 0
	aP = *I(p.Add(a, base.MemoryEA(m, 0, 18701440, 4)))
	if aP == bD {
		goto J
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	k = aQ
K:
	Q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = Q
	*J(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 8))) = Q
	*J(p.Add(a, base.MemoryEA(m, v(u(k+24)), 0, 8))) = Q
	*J(p.Add(a, base.MemoryEA(m, v(u(k+16)), 0, 8))) = -1
	aR = k + 32
	if u(aR) < u(aQ+aP<<5) {
		k = aR
		goto K
	}
J:
	bE = 1
	*B(p.Add(a, v(u(l3))+1)) = b(bE)
I:
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	aS = 0
	aT = *I(p.Add(a, base.MemoryEA(m, 0, 18701440, 4)))
	if aT == aS {
		goto L
	}
	C = aS
M:
	x = c + C
	bi = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	if bi == 0 {
		goto N
	}
	y = bF + C
	b1 = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, u(y))) = b1 + bi
	aU = 8
	aV = y + aU
	b2 = *J(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 8)))
	aW = x + aU
	b3 = *J(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 8)))
	*J(p.Add(a, u(aV))) = b2 + b3
	aX = 16
	aY = y + aX
	b4 = *J(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 8)))
	aZ = x + aX
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 8)))
	if v(b4) <= v(bj) {
		goto O
	}
	*J(p.Add(a, u(aY))) = bj
O:
	a0 = 24
	a1 = y + a0
	b5 = *J(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 8)))
	a2 = x + a0
	bk = *J(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 8)))
	if v(bk) <= v(b5) {
		goto P
	}
	*J(p.Add(a, u(a1))) = bk
P:
	R = 0
	*J(p.Add(a, u(x))) = R
	*J(p.Add(a, u(aW))) = R
	*J(p.Add(a, u(aZ))) = -1
	*J(p.Add(a, u(a2))) = R
N:
	a3 = C + 32
	if u(c+a3) < u(c+aT<<5) {
		C = a3
		goto M
	}
L:
	return
H:
	bG = 0
	a4 = *I(p.Add(a, base.MemoryEA(m, 0, 18701440, 4)))
	if a4 == bG {
		goto a
	}
	l = c
Q:
	S = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = S
	*J(p.Add(a, base.MemoryEA(m, v(u(l+8)), 0, 8))) = S
	*J(p.Add(a, base.MemoryEA(m, v(u(l+24)), 0, 8))) = S
	*J(p.Add(a, base.MemoryEA(m, v(u(l+16)), 0, 8))) = -1
	a5 = l + 32
	if u(a5) < u(c+a4<<5) {
		l = a5
		goto Q
	}
	goto a
	goto a
}
func Fn62917(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, b, D, e, E, F, G, h, H, k, l, n, K, L, o, N i
	var q, r, O, P, f, s, Q, t, R, w i
	var x, g, y, z, c, A, S, d, T, U, V, W, X, Y, Z, aa j
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap j
	C = m.G0
	b = C - 224
	m.G0 = b
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))))
	if D&2 != 0 {
		w = 134
		goto b
	}
	e = l1 + 24
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 156, 4)))
	if E != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = e
a:
	r = 128
d:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e+r)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = O
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = x
	*I(p.Add(a, u(b))) = 11545148
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = -1
	base.MemoryFill(m, b+32, i(0), i(192))
	P = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(b))+4)) = P
	f = 1
	s = 0
	Fn62230(m, f, s, f, f, s, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto e
	}
	t = l0 + 32
	g = *J(p.Add(a, v(u(b))+8))
	if g == 0 {
		goto f
	}
	R = *I(p.Add(a, v(u(l0))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = g
	y = *J(p.Add(a, v(u(b))+24))
	z = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
	if v(z) < v(y) {
		goto g
	}
	c = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8))) = c * z
	*J(p.Add(a, v(u(l0))+48)) = c * y
	A = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(l0))+40)) = c * A
	S = base.I64_div_u_s(A, g)
	*J(p.Add(a, v(u(l0))+56)) = c * S
h:
	T = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8))) = T
	U = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8))) = U
	V = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 8))) = V
	W = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8))) = W
	X = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8))) = X
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8))) = Y
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8))) = Z
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8))) = aa
	ab = *J(p.Add(a, v(u(b))+64))
	*J(p.Add(a, v(u(l0))+96)) = ab * 1000000
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = ac
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 120, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 8))) = ad
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 8))) = ae
	af = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 8))) = af
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 8))) = ag
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 152, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 8))) = ah
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 8))) = ai
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 8))) = aj
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 176, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 8))) = ak
	al = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 184, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 8))) = al
	am = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 192, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 8))) = am * 1000
	an = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 200, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 8))) = an
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 208, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 8))) = ao
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 216, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 8))) = ap
i:
	w = 0
b:
	m.G0 = b + 224
	return w
c:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 164, 4)))
	G = m.G1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(G+384)), 0, 4)))
	if h != 0 {
		goto j
	}
	k = 0
k:
	l = *I(p.Add(a, v(u(l1))+156))
	if u(k+-1) < u(F) {
		goto l
	}
	n = e
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = n
	if l == 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(l1))+164))
	L = m.G1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(L+384)), 0, 4)))
	if o != 0 {
		goto n
	}
	q = 0
o:
	if u(q+-1) < u(K) {
		r = 136
		goto d
	}
	goto a
j:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 1968, 4)))
	k = H
	goto k
l:
	n = l
	goto m
n:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 1968, 4)))
	q = N
	goto o
e:
	return 0
f:
	base.MemoryFill(m, t, i(0), i(224))
	goto i
g:
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+64)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+56)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+48)), 0, 8))) = d
	goto h
}
func Fn64752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var ab, e, z, ac, A, C, ad, D, E, F, ae, q, r, af, G, ag i
	var ah, K, L, N, ai, aj, ak, O, s, al, f, am, l, an, c, ao i
	var ap, aq, P, ar, as, t, Q, R, at, g, au, n, av, d, aw, ax i
	var ay, S, az, aA, w, x, T, aB, y, V, aC, aD, o, W i
	var aE, aF, X, Y, Z, aa j
	ab = m.G0
	e = ab - 80
	m.G0 = e
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 4)))
	if z != 0 {
		W = z
		goto f
	}
	if l2 == 0 {
		goto c
	}
	ac = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(6288), 4)))))
	if ac == 0 {
		goto c
	}
	A = 1317
	C = 0
	Fn52178(m, A, C, C)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	o = A
b:
	W = o
f:
	m.G0 = e + 80
	return W
a:
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	D = 0
	*I(p.Add(a, v(u(l1))+48)) = D
	if l3 == D {
		goto h
	}
	E = 30
	if u(E) < u(l3) {
		goto i
	}
	F = E
j:
	Fn28746(m, l1, F)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
h:
	q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 1))) = b(q)
	*I(p.Add(a, v(u(e))+52)) = q
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 76, 1))) = b(q)
	*B(p.Add(a, v(u(e))+20)) = b(q)
	*I(p.Add(a, v(u(e))+16)) = l6
	*I(p.Add(a, v(u(e))+12)) = 28201
	*I(p.Add(a, v(u(e))+8)) = 28202
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 604, 4)))
	if r == q {
		goto d
	}
	af = i(*B(p.Add(a, v(u(l1))+78)))
	if af != 1 {
		goto d
	}
	G = 60
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 52, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+G)), 0, 8))) = aE
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(r+G)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+68)), 0, 8))) = aF
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4))) = 0
	*I(p.Add(a, v(u(l1))+604)) = e + 8
	ag = Fn28744(m, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = ag
	*I(p.Add(a, v(u(l1))+604)) = r
	*I(p.Add(a, v(u(e))+60)) = 1
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1540, 4)))
	L = 30
	if u(L) < u(K) {
		goto l
	}
	N = L
m:
	Fn28746(m, l1, N)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *I(p.Add(a, v(u(l1))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = aj
	ak = *I(p.Add(a, u(l5)))
	O = 1
	if u(ak+O) <= u(O) {
		goto n
	}
	o = 0
	goto b
i:
	F = l3
	goto j
d:
	*I(p.Add(a, v(u(e))+60)) = 1
	goto k
l:
	N = K
	goto m
n:
	s = *I(p.Add(a, v(u(l1))+80))
	if l2 == 0 {
		goto e
	}
	al = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(6288), 4)))))
	if al == 0 {
		goto e
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 72, 4)))
	if am != 3 {
		c = f
		goto o
	}
	X = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 608, 8))) = X
	l = 0
	*B(p.Add(a, v(u(f))+76)) = b(l)
	*H(p.Add(a, v(u(f))+68)) = h(l)
	*J(p.Add(a, base.MemoryEA(m, v(u(f+616)), 0, 8))) = X
	*I(p.Add(a, base.MemoryEA(m, v(u(f+624)), 0, 4))) = l
	*I(p.Add(a, v(u(f))+600)) = l
	*I(p.Add(a, v(u(f))+588)) = l
	*I(p.Add(a, v(u(f))+72)) = l
	an = *I(p.Add(a, v(u(l0))+v(k[36])))
	c = an
o:
	ao = 0
	*B(p.Add(a, v(u(l0))+v(k[37]))) = b(ao)
	ap = *I(p.Add(a, v(u(l0))+1024))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 1096, 4)))
	if aq != 2 {
		goto p
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 640, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 648, 4))) = P
	ar = *I(p.Add(a, v(u(c))+632))
	as = *I(p.Add(a, v(u(c))+636))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 652, 4))) = P + ar + as
p:
	t = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = t
	*I(p.Add(a, v(u(c))+44)) = t
	*I(p.Add(a, v(u(c))+52)) = t
	*I(p.Add(a, v(u(c))+56)) = 14814388
	*I(p.Add(a, v(u(c))+48)) = c + 52
	*I(p.Add(a, v(u(c))+60)) = c + 56
	Fn52153(m, c+4)
	a = m.M
	Y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+636)), 0, 8))) = Y
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 628, 8))) = Y
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 644, 4))) = 1
	Q = 1317
	R = 0
	Fn52178(m, Q, R, R)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	o = Q
	goto b
e:
	if s == 0 {
		goto q
	}
	if s != 4031 {
		o = s
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 72, 4)))
	if au != 3 {
		d = g
		goto r
	}
	Z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 608, 8))) = Z
	n = 0
	*B(p.Add(a, v(u(g))+76)) = b(n)
	*H(p.Add(a, v(u(g))+68)) = h(n)
	*J(p.Add(a, base.MemoryEA(m, v(u(g+616)), 0, 8))) = Z
	*I(p.Add(a, base.MemoryEA(m, v(u(g+624)), 0, 4))) = n
	*I(p.Add(a, v(u(g))+600)) = n
	*I(p.Add(a, v(u(g))+588)) = n
	*I(p.Add(a, v(u(g))+72)) = n
	av = *I(p.Add(a, v(u(l0))+v(k[36])))
	d = av
r:
	aw = 0
	*B(p.Add(a, v(u(l0))+v(k[37]))) = b(aw)
	ax = *I(p.Add(a, v(u(l0))+1024))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 1096, 4)))
	if ay != 2 {
		goto s
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 640, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 648, 4))) = S
	az = *I(p.Add(a, v(u(d))+632))
	aA = *I(p.Add(a, v(u(d))+636))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 652, 4))) = S + az + aA
s:
	w = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 4))) = w
	*I(p.Add(a, v(u(d))+44)) = w
	*I(p.Add(a, v(u(d))+52)) = w
	*I(p.Add(a, v(u(d))+56)) = 14814388
	*I(p.Add(a, v(u(d))+48)) = d + 52
	*I(p.Add(a, v(u(d))+60)) = d + 56
	Fn52153(m, d+4)
	a = m.M
	aa = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+636)), 0, 8))) = aa
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 628, 8))) = aa
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 644, 4))) = 1
	x = 1158
	*I(p.Add(a, v(u(l1))+80)) = x
	T = 0
	Fn52178(m, x, T, T)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	o = x
	goto b
q:
	y = 1156
	*I(p.Add(a, v(u(l1))+80)) = y
	V = 0
	Fn52178(m, y, V, V)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	o = y
	goto b
g:
	return 0
}
func Fn66511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var n, T, f, y, z, A, U, C, D, E, g, F, G, o, V, c i
	var W, q, K, L, r, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah i
	var ai, aj, ak, al, N, am, an, s, ao, t, ap, aq, ar, as, at, au i
	var O, d, av, P, aw, w, Q, R, x, ax, l, ay, az, aA, aB, e i
	var S j
	_ = as
	n = -6
	if l6 == 0 {
		e = n
		goto a
	}
	if l7 != 56 {
		e = n
		goto a
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 1))))
	if T&255 != 49 {
		e = n
		goto a
	}
	f = -2
	if l0 == 0 {
		e = f
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = 0
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if y != 0 {
		A = y
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = 0
	z = 28871
	*I(p.Add(a, v(u(l0))+32)) = z
	A = z
d:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if U != 0 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+36)) = 28872
e:
	if -1 < l3 {
		goto f
	}
	if u(l3) < 4294967281 {
		e = f
		goto a
	}
	C = 0
	D = C - l3
	E = C
g:
	g = D
	F = 1
	G = E
h:
	if 4 < u(l5) {
		e = f
		goto a
	}
	if l1 == -1 {
		goto i
	}
	o = l1
j:
	if 9 < u(o) {
		e = f
		goto a
	}
	if l2 != 8 {
		e = f
		goto a
	}
	if u(l4+-10) < 4294967287 {
		e = f
		goto a
	}
	if u(g+-16) < 4294967288 {
		e = f
		goto a
	}
	if base.B2i32(g == 8)&F != 0 {
		e = f
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	c = m.T0[A].(func(*base.Module, i, i, i) i)(m, V, 1, 5836)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if c == 0 {
		e = -4
		goto a
	}
	base.MemoryFill(m, c+8, i(0), i(5828))
	if g == 8 {
		goto k
	}
	q = g
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = q
	*I(p.Add(a, v(u(c))+24)) = G
	*I(p.Add(a, v(u(c))+4)) = 42
	*I(p.Add(a, u(c))) = l0
	*I(p.Add(a, v(u(l0))+28)) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = l4 + 7
	K = i(128) << (uint(l4) % 32)
	L = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = i(j(K) + j(L))
	*I(p.Add(a, v(u(c))+76)) = K
	r = i(1) << (uint(q) % 32)
	*I(p.Add(a, v(u(c))+44)) = r
	X = base.I32_div_u_s((l4+9)&255, i(3))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4))) = X
	*I(p.Add(a, v(u(c))+52)) = i(j(r) + j(L))
	Y = *I(p.Add(a, v(u(l0))+40))
	Z = *I(p.Add(a, v(u(l0))+32))
	aa = m.T0[Z].(func(*base.Module, i, i, i) i)(m, Y, r, 2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+56)) = aa
	ac = *I(p.Add(a, v(u(l0))+40))
	ad = *I(p.Add(a, v(u(c))+44))
	ae = *I(p.Add(a, v(u(l0))+32))
	af = m.T0[ae].(func(*base.Module, i, i, i) i)(m, ac, ad, 2)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+64)) = af
	ah = *I(p.Add(a, v(u(l0))+40))
	ai = *I(p.Add(a, v(u(c))+76))
	aj = *I(p.Add(a, v(u(l0))+32))
	ak = m.T0[aj].(func(*base.Module, i, i, i) i)(m, ah, ai, 2)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 5828, 4))) = 0
	*I(p.Add(a, v(u(c))+68)) = ak
	N = i(64) << (uint(l4) % 32)
	*I(p.Add(a, v(u(c))+v(k[84]))) = N
	am = *I(p.Add(a, v(u(l0))+40))
	an = *I(p.Add(a, v(u(l0))+32))
	s = m.T0[an].(func(*base.Module, i, i, i) i)(m, am, N, 4)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+8)) = s
	t = *I(p.Add(a, v(u(c))+v(k[84])))
	*I(p.Add(a, v(u(c))+12)) = t << 2
	ap = *I(p.Add(a, v(u(c))+56))
	if ap == 0 {
		goto c
	}
	aq = *I(p.Add(a, v(u(c))+64))
	if aq == 0 {
		goto c
	}
	ar = *I(p.Add(a, v(u(c))+68))
	if ar == 0 {
		goto c
	}
	if s != 0 {
		goto m
	}
c:
	*I(p.Add(a, v(u(l0))+24)) = 19168
	*I(p.Add(a, v(u(c))+4)) = 666
	as = Fn66512(m, l0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	return -4
a:
	return e
f:
	if !(16 <= u(l3)) {
		g = l3
		F = 0
		G = 1
		goto h
	}
	D = l3 + -16
	E = 2
	goto g
i:
	o = 6
	goto j
b:
	return 0
k:
	q = 9
	goto l
m:
	*I(p.Add(a, v(u(c))+136)) = l5
	*I(p.Add(a, v(u(c))+132)) = o
	au = 8
	*B(p.Add(a, v(u(c))+36)) = b(au)
	*I(p.Add(a, v(u(c))+v(k[85]))) = s + t
	*I(p.Add(a, v(u(c))+v(k[86]))) = t*3 + -3
	O = Fn66515(m, l0)
	a = m.M
	if O != 0 {
		goto n
	}
	d = *I(p.Add(a, v(u(l0))+28))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	P = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 60, 4))) = av << (uint(P) % 32)
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 76, 4)))
	w = aw<<(uint(P)%32) + -2
	Q = *I(p.Add(a, v(u(d))+68))
	R = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(w+Q)), 0, 2))) = h(R)
	if w == R {
		goto o
	}
	base.MemoryFill(m, Q, i(0), w)
o:
	x = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 5832, 4))) = x
	*I(p.Add(a, v(u(d))+v(k[87]))) = x
	S = 8589934592
	*J(p.Add(a, v(u(d))+116)) = S
	*J(p.Add(a, v(u(d))+104)) = 0
	*J(p.Add(a, v(u(d))+92)) = S
	*I(p.Add(a, v(u(d))+72)) = x
	ax = *I(p.Add(a, v(u(d))+132))
	l = ax * 12
	ay = i(*H(p.Add(a, base.MemoryEA(m, v(u(l+i(k[88]))), 0, 2))))
	*I(p.Add(a, v(u(d))+144)) = ay
	az = i(*H(p.Add(a, base.MemoryEA(m, v(u(l+i(k[89]))), 0, 2))))
	*I(p.Add(a, v(u(d))+140)) = az
	aA = i(*H(p.Add(a, base.MemoryEA(m, v(u(l+i(k[90]))), 0, 2))))
	*I(p.Add(a, v(u(d))+128)) = aA
	aB = i(*H(p.Add(a, base.MemoryEA(m, v(u(l+i(k[91]))), 0, 2))))
	*I(p.Add(a, v(u(d))+124)) = aB
n:
	e = O
	goto a
}
