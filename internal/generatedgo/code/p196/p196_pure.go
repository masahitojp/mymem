package p196

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p195"
	"math"
	"sync/atomic"
	p "unsafe"
)

func Fn651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, E, d, f, e, F, l, w, x, G, g, y, K, q, L, z i
	var r, N, s, n, t, O, A, C, P, Q, D, R, S, T, U, V i
	var c, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak i
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA i
	var aB, aC, aD, aE, aF, aG, k i
	var aH j
	o = 0
	E = m.G0
	d = E - 96
	m.G0 = d
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2488, 4)))
	e = Fn2834(m, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if e < 1 {
		k = o
		goto c
	}
	l = l0 + 2520
	w = l0 + 2452
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 4))) = e
	x = 48
	G = base.I32_rem_u_s(x, e)
	g = x - G
	if l3 != 0 {
		goto d
	}
	y = *I(p.Add(a, v(u(l0))+2476))
	if y != 0 {
		goto g
	}
	q = 0
h:
	if q != 0 {
		goto i
	}
	z = 0
j:
	if z != 2 {
		goto d
	}
	r = 1
	N = Fn2833(m, f)
	a = m.M
	s = Fn2818(m, N)
	a = m.M
	if u(s+-672) < 4 {
		n = r
		goto e
	}
	if s == 4 {
		n = r
		goto e
	}
	if s == 64 {
		n = r
		goto e
	}
	n = 0
e:
	if n == 0 {
		goto d
	}
	if e == 0 {
		goto k
	}
	base.MemoryCopy(m, d, l, e)
k:
	if g == 0 {
		goto l
	}
	base.MemoryFill(m, d+e, i(54), g)
l:
	t = d + (e + g)
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = aH
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 1))) = b(O)
	A = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 2))))
	C = 8
	P = A<<(uint(C)%32) | i(u(A)>>(uint(C)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(t)), 9, 2))) = h(P)
	if f != 0 {
		goto m
	}
	D = 0
n:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	S = *I(p.Add(a, v(u(l1))+8))
	T = *I(p.Add(a, v(u(l1))+12))
	U = Fn7765(m, D, l2, d+88, d, R, S, T, l, e, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if 0 < U {
		goto f
	}
	k = 0
c:
	m.G0 = d + 96
	return k
a:
	return 0
f:
	aF = Fn700(m, l0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	k = base.B2i32(aF != 0)
	goto c
d:
	c = Fn2607(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if c == 0 {
		k = o
		goto c
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	Z = i(u(Y) >> 8)
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(Z)
	aa = *I(p.Add(a, v(u(l1))+8))
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1, 1))) = b(aa)
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 95, 1))) = b(X)
	ab = Fn2621(m, c, f)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab < 1 {
		goto b
	}
	ad = Fn2615(m, c, l, e)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad < 1 {
		goto b
	}
	af = Fn2615(m, c, 9373264, g)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af < 1 {
		goto b
	}
	ah = Fn2615(m, c, w, 8)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah < 1 {
		goto b
	}
	aj = Fn2615(m, c, d+95, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj < 1 {
		goto b
	}
	al = Fn2615(m, c, l2, 2)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al < 1 {
		goto b
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	ao = *I(p.Add(a, v(u(l1))+8))
	ap = Fn2615(m, c, an, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap < 1 {
		goto b
	}
	ar = Fn2617(m, c, l2, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar < 1 {
		goto b
	}
	at = Fn2621(m, c, f)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at < 1 {
		goto b
	}
	av = Fn2615(m, c, l, e)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av < 1 {
		goto b
	}
	ax = Fn2615(m, c, 9373312, g)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax < 1 {
		goto b
	}
	az = Fn2615(m, c, l2, e)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az < 1 {
		goto b
	}
	aB = Fn2617(m, c, l2, d)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if 0 < aB {
		goto o
	}
b:
	Fn2608(m, c)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	k = o
	goto c
g:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	q = K
	goto h
i:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	z = L & 983047
	goto j
m:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	D = Q
	goto n
o:
	Fn2608(m, c)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn1009(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, N, c, o, q, r, O, P, Q, R, S, T, U, V, W, s i
	var X, t, Y, Z, w, aa, e, x, y, ab, ac, g, h, j, z, A i
	var C, D, E, k, F, ad, ae, af, G, ag, H, ah, ai, J, aj, K i
	var ak, al, l, am, an, ao, ap, n, aq, L, ar, as, d i
	f = 0
	N = m.G0
	c = N - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = f
	*B(p.Add(a, v(u(c))+11)) = b(f)
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 412, 4)))
	if q == f {
		goto c
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 900, 4)))
	if r == 0 {
		goto c
	}
	O = *I(p.Add(a, v(u(l0))+32))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 904, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 416, 4)))
	R = m.T0[q].(func(*base.Module, i, i, i, i, i, i) i)(m, O, c+12, c+11, r, P, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	switch R {
	case 0:
		goto f
	default:
	case 3:
		goto c
	}
	Fn2571(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn2573(m, 523954, 2336, 261740)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	n = 0
	Fn863(m, l0, 120, 235, n, n)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	d = n
b:
	m.G0 = c + 16
	return d
d:
	d = 1
	goto b
c:
	L = 1
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1880, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 752, 4)))
	if as == 0 {
		d = L
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2208, 4))) = 0
	d = L
	goto b
f:
	T = *I(p.Add(a, v(u(l0))+892))
	Fn3734(m, T, 523954, 2289)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *I(p.Add(a, v(u(c))+12))
	W = i(*B(p.Add(a, v(u(c))+11)))
	s = Fn3750(m, V, W, 523954, 2290)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+892)) = s
	if s != 0 {
		goto g
	}
	t = 0
	*I(p.Add(a, v(u(l0))+896)) = t
	Fn2571(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn2573(m, 523954, 2293, 261740)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	w = 0
	Fn863(m, l0, 80, 786691, w, w)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		d = t
		goto b
	}
a:
	return 0
g:
	e = i(*B(p.Add(a, v(u(c))+11)))
	*I(p.Add(a, v(u(l0))+896)) = e
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1880, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 752, 4)))
	if y == 0 {
		goto h
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 756, 4)))
	if ab != e {
		goto i
	}
	ac = *I(p.Add(a, v(u(c))+12))
	g = 0
	if e == g {
		k = g
		goto e
	}
	h = ac
	j = y
	z = e
j:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	if A != C {
		goto k
	}
	D = 1
	E = z + -1
	if E != 0 {
		h = h + D
		j = j + D
		z = E
		goto j
	}
	k = g
e:
	if k == 0 {
		goto d
	}
i:
	F = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2208, 4))) = F
	ad = *I(p.Add(a, v(u(l0))+936))
	if ad != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn2573(m, 523954, 2319, 261740)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	G = 0
	Fn863(m, l0, 80, 786691, G, G)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	d = F
	goto b
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2208, 4))) = 0
	H = 1
	ah = *I(p.Add(a, v(u(l0))+936))
	if ah != 0 {
		d = H
		goto b
	}
	ai = *I(p.Add(a, v(u(c))+12))
	J = Fn3750(m, ai, e, 523954, 2323)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(l0))+1880))
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 752, 4))) = J
	if J != 0 {
		goto l
	}
	Fn2571(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn2573(m, 523954, 2326, 261740)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	l = 0
	Fn863(m, l0, 80, 786691, l, l)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	d = l
	goto b
k:
	k = A - C
	goto e
l:
	an = i(*B(p.Add(a, v(u(c))+11)))
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 756, 4))) = an
	d = H
	goto b
}
func Fn1593(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var T, h, r, b, U, V, A, W, X, C, Y, Z, l, aa, D, ab i
	var ac, E, d, s, ad, ae, af, ag, e, ah, c, ai, aj, F, ak, al i
	var G, am, o, an, t, ao, ap, q, w, aq, f, x, y, ar, as, at i
	var n, au, H, K, L, N, O, av, z, P, aw, ax, ay, Q, az, aA i
	var R, aB, g, aC, S i
	var aD j
	T = m.G0
	h = T - 32
	m.G0 = h
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = Fn1530(m, l1, r)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
	A = -1
f:
	if 0 < A {
		goto g
	}
	Fn2571(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn2573(m, 526162, 75, 85937)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = r
	if b != 0 {
		goto h
	}
	C = 120
i:
	Fn2574(m, 14, C, 173271, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	g = r
b:
	Fn1594(m, g)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	S = 0
j:
	m.G0 = h + 32
	return S
g:
	if b != 0 {
		goto k
	}
	l = -1
l:
	Fn1594(m, l)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	D = Fn3731(m, l*12, 526162, 80)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 17636744, 4))) = D
	if D == 0 {
		g = l
		goto b
	}
	ac = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 17636748, 4))) = l
	E = l
	d = ac
m:
	if u(E) <= u(d) {
		S = 1
		goto j
	}
	s = 0
	ad = *I(p.Add(a, k[0]))
	if b == s {
		e = s
		goto c
	}
	if d < 0 {
		e = s
		goto c
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if ae <= d {
		e = 0
		goto c
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af+d<<2)), 0, 4)))
	e = ag
c:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	c = Fn1530(m, l1, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if c != 0 {
		goto n
	}
	F = -1
o:
	if 0 < F {
		goto p
	}
	Fn2571(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn2573(m, 526162, 94, 85937)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aD = *J(p.Add(a, v(u(e))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8))) = aD
	if c != 0 {
		goto q
	}
	G = 118
r:
	Fn2574(m, 14, G, 173452, h+16)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		g = e
		goto b
	}
a:
	return 0
e:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	A = V
	goto f
h:
	C = 119
	goto i
k:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = Z
	goto l
p:
	o = ad + d*12
	an = *I(p.Add(a, v(u(e))+4))
	t = Fn3747(m, an, 526162, 98)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = t
	if t == 0 {
		g = t
		goto b
	}
	if c != 0 {
		goto s
	}
	q = -1
t:
	w = Fn3731(m, q<<3, 526162, 102)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = w
	if w == 0 {
		g = w
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = q
	f = 0
	x = 4
u:
	if q == f {
		goto v
	}
	y = 0
	if c == y {
		n = y
		goto d
	}
	if f < 0 {
		n = y
		goto d
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if ar <= f {
		n = 0
		goto d
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as+f<<2)), 0, 4)))
	n = at
d:
	au = *I(p.Add(a, v(u(o))+4))
	H = au + x
	K = H + -4
	L = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	N = 46
	O = Fn9470(m, L, N)
	a = m.M
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	if av == N {
		goto w
	}
	z = 0
x:
	if z != 0 {
		goto y
	}
	P = L
z:
	aw = Fn3747(m, P, 526162, 117)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = aw
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	Q = Fn3747(m, ay, 526162, 118)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = Q
	aA = *I(p.Add(a, u(K)))
	if aA == 0 {
		g = f
		goto b
	}
	R = f + 1
	if Q != 0 {
		f = R
		x = x + 8
		goto u
	}
	g = R
	goto b
n:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	F = aj
	goto o
q:
	G = 117
	goto r
s:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = ap
	goto t
v:
	aB = *I(p.Add(a, k[1]))
	E = aB
	d = d + 1
	goto m
w:
	z = O
	goto x
y:
	P = z + 1
	goto z
}
func Fn2154(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, D, g, s, k, h, E, l, F, b, t, G, d, e, H, f i
	var J, j, K, n, L, N, O, P, Q, R, S, T, U, V, W, X i
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an i
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD i
	var aE, aF, aG, aH, c, w, aI, x, aJ, o, y, z, A, q, r, aK i
	var aL, B, aM i
	C = Fn2069(m, l0, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		return 1
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	s = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 132, 4)))
	h = *I(p.Add(a, v(u(s))+128))
	if l2 != 0 {
		b = l2
		t = 0
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	l = Fn1416(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if l != 0 {
		b = l
		t = l
		goto c
	}
	return -1
a:
	return 0
c:
	Fn1421(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = -1
	e = Fn1423(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = Fn1423(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = Fn1423(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	n = Fn1423(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if n == 0 {
		c = d
		goto b
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	O = m.T0[k].(func(*base.Module, i, i, i, i) i)(m, l0, e, N, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		c = d
		goto b
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if Q != 0 {
		goto h
	}
	R = *I(p.Add(a, v(u(l1))+16))
	S = m.T0[k].(func(*base.Module, i, i, i, i) i)(m, l0, f, R, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		c = d
		goto b
	}
	U = m.T0[k].(func(*base.Module, i, i, i, i) i)(m, l0, j, f, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		c = d
		goto b
	}
	W = m.T0[h].(func(*base.Module, i, i, i, i, i) i)(m, l0, n, j, f, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		c = d
		goto b
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	if Y == 0 {
		goto i
	}
	Z = Fn1449(m, f, j, g)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		c = d
		goto b
	}
	ab = Fn1443(m, f, f, j, g)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		c = d
		goto b
	}
	ad = Fn1446(m, e, e, f, g)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		c = d
		goto b
	}
	af = *I(p.Add(a, v(u(l1))+8))
	ag = m.T0[h].(func(*base.Module, i, i, i, i, i) i)(m, l0, e, e, af, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto d
	}
	c = d
b:
	if b == 0 {
		goto e
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if w == 0 {
		goto j
	}
	*I(p.Add(a, v(u(b))+36)) = w + -1
k:
	Fn1420(m, t)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	return c
f:
	aE = *I(p.Add(a, v(u(l1))+12))
	aF = m.T0[k].(func(*base.Module, i, i, i, i) i)(m, l0, f, aE, b)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		c = d
		goto b
	}
	aH = Fn1388(m, f, e)
	a = m.M
	c = base.B2i32(aH == 0)
	goto b
h:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	aw = Fn1443(m, e, e, av, g)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		c = d
		goto b
	}
	ay = *I(p.Add(a, v(u(l1))+8))
	az = m.T0[h].(func(*base.Module, i, i, i, i, i) i)(m, l0, e, e, ay, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		c = d
		goto b
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	aC = Fn1443(m, e, e, aB, g)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		c = d
		goto b
	}
	goto f
d:
	aq = *I(p.Add(a, v(u(l0))+72))
	ar = m.T0[h].(func(*base.Module, i, i, i, i, i) i)(m, l0, f, aq, n, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		c = d
		goto b
	}
	at = Fn1443(m, e, e, f, g)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		goto f
	}
	c = d
	goto b
i:
	ai = *I(p.Add(a, v(u(l0))+68))
	aj = m.T0[h].(func(*base.Module, i, i, i, i, i) i)(m, l0, f, j, ai, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		c = d
		goto b
	}
	al = Fn1443(m, e, e, f, g)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		c = d
		goto b
	}
	an = *I(p.Add(a, v(u(l1))+8))
	ao = m.T0[h].(func(*base.Module, i, i, i, i, i) i)(m, l0, e, e, an, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		c = d
		goto b
	}
	goto d
e:
	goto k
j:
	aI = *I(p.Add(a, v(u(b))+24))
	x = aI + -1
	*I(p.Add(a, v(u(b))+24)) = x
	aJ = *I(p.Add(a, v(u(b))+20))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(aJ+x<<2)), 0, 4)))
	y = *I(p.Add(a, v(u(b))+32))
	if u(y) <= u(o) {
		goto g
	}
	z = *I(p.Add(a, v(u(b))+12))
	A = o - y
	*I(p.Add(a, v(u(b))+12)) = z + A
	q = A
	r = (z + -1) & 15
l:
	if q == 0 {
		goto g
	}
	if r != 0 {
		goto m
	}
	aK = *I(p.Add(a, v(u(b))+4))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 320, 4)))
	*I(p.Add(a, v(u(b))+4)) = aL
	B = 15
n:
	q = q + 1
	r = B
	goto l
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = 0
	*I(p.Add(a, v(u(b))+32)) = o
	goto e
m:
	B = r + -1
	goto n
}
func Fn2155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aN, aO, aa, aP, ab, aQ, aR, j, k, ac, K, q, aS, r, ad, ae i
	var s, af, ag, aT, ah, aU, ai, t, L, l, n, aj, N, w, aV, x i
	var ak, al, y, am, an, aW, ao, aX, ap, z, O, aq, ar, e, aY, P i
	var aZ, b, as, a0, Q, a1, R, a2, o, a3, f, a4, a5, a6, a7, a8 i
	var a9, ba, bb, bc, c, bd, be, bf, bg, bh, bi, bj, bk, d, at, S i
	var A, bl, B, au, av, C, aw, ax, bm, ay, bn, az, D, T, bo, bp i
	var bq, br, bs, bt, bu, bv, g, bw, bx, by, bz, bA, bB, bC, bD, h i
	var aA, U, E, bE, F, aB, aC, G, aD, aE, bF, aF, bG, aG, H, V i
	var J, aH, bH, aI, bI, W, aJ, aK, aL, X, Y, bJ, bK, aM, bL, Z i
	aN = Fn2069(m, l0, l1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aa = Fn2069(m, l0, l2)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aN == 0 {
		goto v
	}
	return base.B2i32(aa == 0)
a:
	return 0
v:
	ab = 1
	if aa != 0 {
		Z = ab
		goto g
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if aQ == 0 {
		goto i
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	if aR == 0 {
		goto i
	}
	j = *I(p.Add(a, v(u(l1))+8))
	k = *I(p.Add(a, v(u(l2))+8))
	if j == 0 {
		goto w
	}
	if k != 0 {
		goto x
	}
w:
	if j != 0 {
		goto y
	}
	ac = base.B2i32(k != 0)
z:
	L = ac
j:
	if L != 0 {
		Z = ab
		goto g
	}
	l = *I(p.Add(a, v(u(l1))+12))
	n = *I(p.Add(a, v(u(l2))+12))
	if l == 0 {
		goto A
	}
	if n != 0 {
		goto B
	}
A:
	if l != 0 {
		goto C
	}
	aj = base.B2i32(n != 0)
D:
	O = aj
k:
	return base.B2i32(O != 0)
g:
	return Z
i:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 132, 4)))
	e = *I(p.Add(a, v(u(aq))+128))
	if l3 != 0 {
		b = l3
		as = 0
		goto l
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	P = Fn1416(m, aY)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if P != 0 {
		b = P
		as = P
		goto l
	}
	return -1
x:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	if K != 0 {
		goto E
	}
	q = 1
F:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	if K != aS {
		t = q
		goto c
	}
	r = *I(p.Add(a, v(u(j))+4))
	ad = *I(p.Add(a, v(u(k))+4))
	if ad < r {
		t = q
		goto c
	}
	if K != 0 {
		goto G
	}
	ae = -1
H:
	if r < ad {
		goto m
	}
	s = r<<2 + -4
	af = r + 1
I:
	ag = af + -1
	if 1 <= ag {
		goto J
	}
	L = 0
	goto j
y:
	ac = -1
	goto z
E:
	q = -1
	goto F
c:
	L = t
	goto j
G:
	ae = 1
	goto H
m:
	t = ae
	goto c
J:
	aT = *I(p.Add(a, u(j)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(aT+s)), 0, 4)))
	aU = *I(p.Add(a, u(k)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(aU+s)), 0, 4)))
	if u(ai) < u(ah) {
		t = q
		goto c
	}
	if u(ai) <= u(ah) {
		s = s + -4
		af = ag
		goto I
	}
	goto m
B:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	if N != 0 {
		goto K
	}
	w = 1
L:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	if N != aV {
		z = w
		goto d
	}
	x = *I(p.Add(a, v(u(l))+4))
	ak = *I(p.Add(a, v(u(n))+4))
	if ak < x {
		z = w
		goto d
	}
	if N != 0 {
		goto M
	}
	al = -1
N:
	if x < ak {
		goto n
	}
	y = x<<2 + -4
	am = x + 1
O:
	an = am + -1
	if 1 <= an {
		goto P
	}
	O = 0
	goto k
C:
	aj = -1
	goto D
K:
	w = -1
	goto L
d:
	O = z
	goto k
M:
	al = 1
	goto N
n:
	z = al
	goto d
P:
	aW = *I(p.Add(a, u(l)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(aW+y)), 0, 4)))
	aX = *I(p.Add(a, u(n)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(aX+y)), 0, 4)))
	if u(ap) < u(ao) {
		z = w
		goto d
	}
	if u(ap) <= u(ao) {
		y = y + -4
		am = an
		goto O
	}
	goto n
l:
	Fn1421(m, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Q = Fn1423(m, b)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	R = Fn1423(m, b)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	o = Fn1423(m, b)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	f = Fn1423(m, b)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	if a5 != 0 {
		goto Q
	}
	a6 = *I(p.Add(a, v(u(l2))+16))
	a7 = m.T0[ar].(func(*base.Module, i, i, i, i) i)(m, l0, f, a6, b)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == 0 {
		goto b
	}
	a9 = *I(p.Add(a, v(u(l1))+8))
	ba = m.T0[e].(func(*base.Module, i, i, i, i, i) i)(m, l0, Q, a9, f, b)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba == 0 {
		goto b
	}
	c = Q
R:
	bd = *I(p.Add(a, v(u(l1))+20))
	if bd != 0 {
		goto S
	}
	be = *I(p.Add(a, v(u(l1))+16))
	bf = m.T0[ar].(func(*base.Module, i, i, i, i) i)(m, l0, o, be, b)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf == 0 {
		goto b
	}
	bh = *I(p.Add(a, v(u(l2))+8))
	bi = m.T0[e].(func(*base.Module, i, i, i, i, i) i)(m, l0, R, bh, o, b)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 0 {
		goto b
	}
	d = R
T:
	if c == 0 {
		goto U
	}
	if d != 0 {
		goto V
	}
U:
	if c != 0 {
		goto W
	}
	at = base.B2i32(d != 0)
X:
	T = at
o:
	if T != 0 {
		J = 1
		goto h
	}
	bo = *I(p.Add(a, v(u(l2))+20))
	if bo != 0 {
		goto Y
	}
	bp = *I(p.Add(a, v(u(l2))+16))
	bq = m.T0[e].(func(*base.Module, i, i, i, i, i) i)(m, l0, f, f, bp, b)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq == 0 {
		goto b
	}
	bs = *I(p.Add(a, v(u(l1))+12))
	bt = m.T0[e].(func(*base.Module, i, i, i, i, i) i)(m, l0, Q, bs, f, b)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt == 0 {
		goto b
	}
	g = c
Z:
	bw = *I(p.Add(a, v(u(l1))+20))
	if bw != 0 {
		goto aa
	}
	bx = *I(p.Add(a, v(u(l1))+16))
	by = m.T0[e].(func(*base.Module, i, i, i, i, i) i)(m, l0, o, o, bx, b)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by == 0 {
		goto b
	}
	bA = *I(p.Add(a, v(u(l2))+12))
	bB = m.T0[e].(func(*base.Module, i, i, i, i, i) i)(m, l0, R, bA, o, b)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB != 0 {
		h = d
		goto p
	}
	J = -1
h:
	if b == 0 {
		goto q
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if aH == 0 {
		goto ab
	}
	*I(p.Add(a, v(u(b))+36)) = aH + -1
ac:
	Fn1420(m, as)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	Z = J
	goto g
b:
	J = -1
	goto h
Q:
	bc = *I(p.Add(a, v(u(l1))+8))
	c = bc
	goto R
S:
	bk = *I(p.Add(a, v(u(l2))+8))
	d = bk
	goto T
V:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if S != 0 {
		goto ad
	}
	A = 1
ae:
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if S != bl {
		D = A
		goto e
	}
	B = *I(p.Add(a, v(u(c))+4))
	au = *I(p.Add(a, v(u(d))+4))
	if au < B {
		D = A
		goto e
	}
	if S != 0 {
		goto af
	}
	av = -1
ag:
	if B < au {
		goto r
	}
	C = B<<2 + -4
	aw = B + 1
ah:
	ax = aw + -1
	if 1 <= ax {
		goto ai
	}
	T = 0
	goto o
W:
	at = -1
	goto X
ad:
	A = -1
	goto ae
e:
	T = D
	goto o
af:
	av = 1
	goto ag
r:
	D = av
	goto e
ai:
	bm = *I(p.Add(a, u(c)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(bm+C)), 0, 4)))
	bn = *I(p.Add(a, u(d)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(bn+C)), 0, 4)))
	if u(az) < u(ay) {
		D = A
		goto e
	}
	if u(az) <= u(ay) {
		C = C + -4
		aw = ax
		goto ah
	}
	goto r
Y:
	bv = *I(p.Add(a, v(u(l1))+12))
	g = bv
	goto Z
p:
	if g == 0 {
		goto aj
	}
	if h != 0 {
		goto ak
	}
aj:
	if g != 0 {
		goto al
	}
	aA = base.B2i32(h != 0)
am:
	V = aA
s:
	J = base.B2i32(V != 0)
	goto h
aa:
	bD = *I(p.Add(a, v(u(l2))+12))
	h = bD
	goto p
ak:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if U != 0 {
		goto an
	}
	E = 1
ao:
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	if U != bE {
		H = E
		goto f
	}
	F = *I(p.Add(a, v(u(g))+4))
	aB = *I(p.Add(a, v(u(h))+4))
	if aB < F {
		H = E
		goto f
	}
	if U != 0 {
		goto ap
	}
	aC = -1
aq:
	if F < aB {
		goto t
	}
	G = F<<2 + -4
	aD = F + 1
ar:
	aE = aD + -1
	if 1 <= aE {
		goto as
	}
	V = 0
	goto s
al:
	aA = -1
	goto am
an:
	E = -1
	goto ao
f:
	V = H
	goto s
ap:
	aC = 1
	goto aq
t:
	H = aC
	goto f
as:
	bF = *I(p.Add(a, u(g)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(bF+G)), 0, 4)))
	bG = *I(p.Add(a, u(h)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(bG+G)), 0, 4)))
	if u(aG) < u(aF) {
		H = E
		goto f
	}
	if u(aG) <= u(aF) {
		G = G + -4
		aD = aE
		goto ar
	}
	goto t
q:
	goto ac
ab:
	bH = *I(p.Add(a, v(u(b))+24))
	aI = bH + -1
	*I(p.Add(a, v(u(b))+24)) = aI
	bI = *I(p.Add(a, v(u(b))+20))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(bI+aI<<2)), 0, 4)))
	aJ = *I(p.Add(a, v(u(b))+32))
	if u(aJ) <= u(W) {
		goto u
	}
	aK = *I(p.Add(a, v(u(b))+12))
	aL = W - aJ
	*I(p.Add(a, v(u(b))+12)) = aK + aL
	X = aL
	Y = (aK + -1) & 15
at:
	if X == 0 {
		goto u
	}
	if Y != 0 {
		goto au
	}
	bJ = *I(p.Add(a, v(u(b))+4))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 320, 4)))
	*I(p.Add(a, v(u(b))+4)) = bK
	aM = 15
av:
	X = X + 1
	Y = aM
	goto at
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = 0
	*I(p.Add(a, v(u(b))+32)) = W
	goto q
au:
	aM = Y + -1
	goto av
}
func Fn3298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, D, ag, ah, ai, aj, E, ak, al, am, F, an, ao, b, ap, aq i
	var f, ar, d, as, at, G, au, av, H, aw, ax, ay, J, az, aA, aB i
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR i
	var aS, aT, r, s, g, aU, K, h, aV, L, N, t, O, c, w, aW i
	var P, aX, aY, aZ, x, a0, Q, R, a1, S, a2, y, T, U, V, z i
	var A, a3, a4, W, a5 i
	var X, k, B, l, Y, C, Z, e, n, aa, ab, ac, o, q, ad, ae j
	var a6 j
	_, _ = aU, aV
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 32, 4)))
	if D == 0 {
		goto g
	}
	ag = m.T0[D].(func(*base.Module, i, i, i, i) i)(m, l0, l1, l2, l3)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	return ag
g:
	if l1 < 10001 {
		goto h
	}
	Fn2571(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn2573(m, 525391, 164, 132252)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	E = 0
	Fn2574(m, 5, 103, E, E)
	a = m.M
	ak = m.ExcPending
	if ak == 0 {
		return 0
	}
a:
	return 0
h:
	if 511 < l1 {
		goto i
	}
	Fn2571(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn2573(m, 525391, 169, 132252)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	F = 0
	Fn2574(m, 5, 126, F, F)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	return 0
i:
	ao = *I(p.Add(a, v(u(l0))+100))
	b = Fn1416(m, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	Fn1421(m, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	f = Fn1423(m, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	d = Fn1423(m, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	at = *I(p.Add(a, v(u(l0))+8))
	if at != 0 {
		goto j
	}
	G = Fn1365(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = G
	if G == 0 {
		goto b
	}
j:
	av = *I(p.Add(a, v(u(l0))+16))
	if av != 0 {
		goto k
	}
	H = Fn1365(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+16)) = H
	if H == 0 {
		goto b
	}
k:
	if 1 < l2 {
		goto l
	}
	Fn2571(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn2573(m, 525391, 189, 132252)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	J = 0
	Fn2574(m, 5, 101, J, J)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
b:
	Fn2571(m)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	Fn2573(m, 525391, 231, 132252)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	x = 0
	Fn2574(m, 5, 524291, x, x)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Q = x
m:
	if b == 0 {
		goto d
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if R == 0 {
		goto n
	}
	*I(p.Add(a, v(u(b))+36)) = R + -1
o:
	Fn1420(m, b)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	return Q
l:
	switch l2 + -2 {
	case 0:
		goto p
	default:
	case 3:
		goto q
	}
	aI = Fn1373(m, f, 12)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto b
	}
	aK = Fn1373(m, d, 11)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		goto b
	}
e:
	aM = *I(p.Add(a, v(u(l0))+8))
	aN = Fn1684(m, aM, l1, 1, f, d, l3, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		goto b
	}
	aP = Fn1683(m, l3, 3, 0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		goto b
	}
	aR = *I(p.Add(a, v(u(l0))+16))
	aS = Fn1373(m, aR, l2)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto b
	}
	if l1 != 2048 {
		goto r
	}
	c = 112
c:
	w = 1
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	*I(p.Add(a, v(u(l0))+112)) = aW + w
	P = c&65535<<(uint(w)%32) + 24
	aX = base.I32_rem_u_s(P, i(25))
	*I(p.Add(a, v(u(l0))+64)) = P - aX
	Q = w
	goto m
q:
	aE = Fn1373(m, f, 60)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
	aG = Fn1373(m, d, 59)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		goto e
	}
	goto b
p:
	aA = Fn1373(m, f, 24)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		goto b
	}
	aC = Fn1373(m, d, 23)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	goto e
r:
	if l1 == 15360 {
		goto s
	}
	if l1 == 4096 {
		goto t
	}
	if l1 == 6144 {
		goto u
	}
	if l1 == 7680 {
		goto v
	}
	if l1 == 8192 {
		goto w
	}
	if l1 == 3072 {
		c = 128
		goto c
	}
	if l1 <= 687736 {
		goto x
	}
	c = 1200
	goto c
s:
	c = 256
	goto c
w:
	c = 200
	goto c
v:
	c = 192
	goto c
u:
	c = 176
	goto c
t:
	c = 152
	goto c
x:
	if !(8 <= l1) {
		c = 0
		goto c
	}
	X = base.I64_extend_i32_u(l1) * 181704
	r = 0
	k = X
y:
	if 524287 < v(k) {
		goto z
	}
	s = r
	B = k
	g = 131072
A:
	if g == 0 {
		goto B
	}
	l = B * B
	aU = base.B2i32(137438953471 < v(l))
	if 137438953471 < v(l) {
		goto C
	}
	K = 0
D:
	if 137438953471 < v(l) {
		goto E
	}
	Y = 18
F:
	s = K + s
	B = j(v(l) >> (uint(Y) % 64))
	g = i(u(g) >> 1)
	goto A
z:
	r = r + 262144
	k = j(v(k) >> 1)
	goto y
B:
	C = 18
	Z = base.I64_div_u_s(base.I64_extend_i32_u(s)<<(uint(C)%64), j(378193))
	h = 63
	e = j(v(j(v(Z*X)>>(uint(C)%64))*Z) >> (uint(C) % 64))
	n = 0
G:
	if h < 0 {
		goto H
	}
	aa = 1
	ab = n << (uint(aa) % 64)
	ac = ab | aa
	o = base.I64_extend_i32_u(h)
	q = n * ac * 6
	aV = base.B2i32(v(q) < v(j(v(e)>>(uint(o)%64))))
	if v(q) < v(j(v(e)>>(uint(o)%64))) {
		goto I
	}
	ad = ab
J:
	if v(q) < v(j(v(e)>>(uint(o)%64))) {
		goto K
	}
	ae = 0
L:
	h = h + -3
	e = ae + e
	n = ad
	goto G
C:
	K = g
	goto D
E:
	Y = 19
	goto F
H:
	a6 = base.I64_div_u_s(j(v(n*2064801792)>>18)+-1229455, j(181704))
	L = (base.I32_wrap_i64(a6) + 4) & 65528
	if u(l1) < 15361 {
		goto M
	}
	N = 1200
N:
	if u(l1) < 7681 {
		goto O
	}
	t = N
P:
	if u(L) < u(t) {
		goto Q
	}
	O = t
R:
	c = O
	goto c
I:
	ad = ac
	goto J
K:
	ae = (q ^ -1) << (uint(o) % 64)
	goto L
M:
	N = 256
	goto N
O:
	t = 192
	goto P
Q:
	O = L
	goto R
d:
	goto o
n:
	a1 = *I(p.Add(a, v(u(b))+24))
	S = a1 + -1
	*I(p.Add(a, v(u(b))+24)) = S
	a2 = *I(p.Add(a, v(u(b))+20))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(a2+S<<2)), 0, 4)))
	T = *I(p.Add(a, v(u(b))+32))
	if u(T) <= u(y) {
		goto f
	}
	U = *I(p.Add(a, v(u(b))+12))
	V = y - T
	*I(p.Add(a, v(u(b))+12)) = U + V
	z = V
	A = (U + -1) & 15
S:
	if z == 0 {
		goto f
	}
	if A != 0 {
		goto T
	}
	a3 = *I(p.Add(a, v(u(b))+4))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 320, 4)))
	*I(p.Add(a, v(u(b))+4)) = a4
	W = 15
U:
	z = z + 1
	A = W
	goto S
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = 0
	*I(p.Add(a, v(u(b))+32)) = y
	goto d
T:
	W = A + -1
	goto U
}
func Fn3845(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, e, w, b, x, y, f, z, A, B, C, E, F, g, G i
	var H, h, K, L, N, k, O, P, Q, R, S, T, l, V, W, X i
	var n, Y, Z, aa, o, ab i
	var ac, ad, q, r j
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
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn2573(m, 523578, 862, 1054214)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 15, 786690, e, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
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
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn2573(m, 523578, 867, 1054214)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 15, 786690, f, f)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		return 0
	}
a:
	return 0
e:
	A = *I(p.Add(a, v(u(l0))+4))
	switch A + -1 {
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
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn2573(m, 523578, 933, 1054214)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	o = 0
	Fn2574(m, 15, 129, o, o)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	return 0
h:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if R != 8 {
		goto i
	}
	c = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	if base.F64_ge(c, d(0)) == 0 {
		goto b
	}
	if base.F64_lt(c, d(1.8446744073709552e+19)) == 0 {
		goto b
	}
	r = base.I64_trunc_sat_f64_u(c)
	if base.F64_ne(c, base.F64_convert_i64_u(r)) != 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = r
	return 1
f:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	switch F + -4 {
	case 0:
		goto j
	default:
	case 4:
		goto k
	}
	P = Fn3831(m, l0, l1, 8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return P
g:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	switch B + -4 {
	case 0:
		goto l
	default:
	case 4:
		goto m
	}
	C = Fn3831(m, l0, l1, 8)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return C
m:
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = ad
	return 1
l:
	ac = j(*U(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = ac
	return 1
k:
	q = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	if q < 0 {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = q
	return 1
j:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if !(g < 0) {
		*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = base.I64_extend_i32_u(g)
		return 1
	}
	Fn2571(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn2573(m, 523578, 895, 1054214)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 15, 125, h, h)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return 0
n:
	Fn2571(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn2573(m, 523578, 903, 1054214)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 15, 125, k, k)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return 0
i:
	Fn2571(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn2573(m, 523578, 929, 1054214)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	n = 0
	Fn2574(m, 15, 130, n, n)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return 0
b:
	Fn2571(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn2573(m, 523578, 926, 1054214)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	l = 0
	Fn2574(m, 15, 123, l, l)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	return 0
}
func Fn4418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a5, c, am, a6, H, an, d, ao, K, a7, a8, L, ap, N, a9, aq i
	var ba, bb, ar, bc, O, as, bd, be, bf, at, P, au, Q, bg, av, bh i
	var bi, aw, bj, R, ax, bk, T, bl, z, bm, g, h, t, ay, bn, w i
	var A, e, az, bo, bp, U, aA, aB, C, aC, V, aD, aE, bq, W, n i
	var br, bs, bt, bu, bv, bw, bx, X, aF, by, bz, Y, aG, Z, bA, aH i
	var bB, bC, aI, bD, aa, aJ, bE, ab, aK, ac, bF, aL, bG, bH, aM, bI i
	var ad, aN, bJ, bK, bL, D, bM, k, l, x, aO, bN, y, E, f, aP i
	var bO, bP, ae, aQ, aR, F, aS, af, aT, aU, bQ, ag, o, bR, bS, bT i
	var bU, bV, bW, bX, ah, aV, bY, aW, q, bZ, r, aX, b0, b1, aY, aZ i
	var a0, b2, b3, ai, a1, aj, b4, b5, b6, a2, b7, ak, a3, b8, b9, s i
	var G, a4, al, ca j
	_ = b0
	a5 = m.G0
	c = a5 - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = l3
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l2
	*I(p.Add(a, v(u(c))+20)) = 0
	if l1 != 0 {
		goto i
	}
	am = 1
	if l3 == 0 {
		s = am
		goto a
	}
	a6 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(a6)
	s = am
a:
	m.G0 = c + 32
	return s
i:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if H != 0 {
		goto j
	}
	an = 0
k:
	d = an
	ao = H
	K = 0
l:
	if ao <= K {
		goto m
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if a7 == 0 {
		goto b
	}
	a8 = *I(p.Add(a, v(u(c))+20))
	if a8 == 0 {
		goto n
	}
	L = c + 28
	ap = c + 24
	N = c + 20
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	switch a9 {
	case 0:
		O = N
		as = 1
		goto o
	case 1:
		aq = 0
		goto p
	default:
	}
	aq = 44
p:
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 1))) = b(aq)
	bb = *I(p.Add(a, u(L)))
	ar = 1
	*I(p.Add(a, u(L))) = bb + ar
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	*I(p.Add(a, u(N))) = bc + ar
	O = ap
	as = -1
o:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	*I(p.Add(a, u(O))) = bd + as
n:
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))))
	if be&1 == 0 {
		goto q
	}
	at = 63
r:
	P = c + 28
	au = c + 24
	Q = c + 20
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	switch bg {
	case 0:
		R = Q
		ax = 1
		goto s
	case 1:
		av = 0
		goto t
	default:
	}
	av = at
t:
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 1))) = b(av)
	bi = *I(p.Add(a, u(P)))
	aw = 1
	*I(p.Add(a, u(P))) = bi + aw
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	*I(p.Add(a, u(Q))) = bj + aw
	R = au
	ax = -1
s:
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	*I(p.Add(a, u(R))) = bk + ax
u:
	T = 0
	bl = *I(p.Add(a, u(d)))
	z = Fn4439(m, l0, bl)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto c
	}
	if z == 0 {
		s = T
		goto a
	}
	g = c + 28
	h = c + 24
	t = c + 20
	ay = 0
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	w = Fn9478(m, z)
	a = m.M
	*I(p.Add(a, u(t))) = bn + w
	A = ay
	e = ay
v:
	if w == A {
		goto w
	}
	az = z + A
	bo = i(*S(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))))
	bp = Fn3553(m, bo, 7)
	a = m.M
	if bp != 0 {
		C = e
		goto d
	}
	U = i(*B(p.Add(a, u(az))))
	if U == 46 {
		C = e
		goto d
	}
	if U == 95 {
		C = e
		goto d
	}
	if e&255 != 0 {
		goto x
	}
	aA = 39
y:
	if U == 39 {
		goto z
	}
	aB = aA
A:
	C = aB
d:
	A = A + 1
	e = C
	goto v
j:
	an = H*24 + l1 + -16
	goto k
m:
	b3 = 0
	ai = c + 28
	a1 = c + 24
	aj = c + 20
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4)))
	switch b4 {
	case 0:
		ak = aj
		a3 = 1
		goto B
	case 1:
	default:
	}
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(b5)), 0, 1))) = b(b3)
	b6 = *I(p.Add(a, u(ai)))
	a2 = 1
	*I(p.Add(a, u(ai))) = b6 + a2
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	*I(p.Add(a, u(aj))) = b7 + a2
	ak = a1
	a3 = -1
B:
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	*I(p.Add(a, u(ak))) = b8 + a3
	b9 = *I(p.Add(a, v(u(c))+20))
	s = b9
	goto a
b:
	b2 = *I(p.Add(a, u(l1)))
	d = d + -24
	ao = b2
	K = K + 1
	goto l
q:
	bf = *I(p.Add(a, v(u(d))+8))
	if bf != 2 {
		goto u
	}
	at = 45
	goto r
c:
	return 0
C:
	bz = *I(p.Add(a, v(u(d))+8))
	switch bz {
	case 0:
		goto f
	case 1:
		goto D
	default:
		goto b
	}
w:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	V = e & 255
	aD = base.B2i32(V != 0)
	if u(aD) < u(aC) {
		goto E
	}
	if V != 0 {
		goto F
	}
	aE = 0
G:
	X = t
	aF = aE
H:
	by = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	*I(p.Add(a, u(X))) = by + aF
g:
	goto C
x:
	aA = e
	goto y
z:
	aB = 34
	goto A
E:
	if V == 0 {
		W = aC
		goto I
	}
	Fn4419(m, base.I32_extend8_s(e), g, h, t)
	a = m.M
	bq = *I(p.Add(a, u(h)))
	W = bq
I:
	if u(W) < u(w+aD+1) {
		goto J
	}
	n = w
K:
	if n == 0 {
		goto L
	}
	if n == 0 {
		goto M
	}
	br = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	base.MemoryCopy(m, br, z, n)
M:
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, u(g))) = bs + n
	bt = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(h))) = bt - n
L:
	if e&255 == 0 {
		goto N
	}
	Fn4419(m, base.I32_extend8_s(e), g, h, t)
	a = m.M
N:
	if u(w) <= u(n) {
		goto g
	}
	bu = *I(p.Add(a, u(h)))
	if bu != 1 {
		goto g
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	bw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(bv)), 0, 1))) = b(bw)
	bx = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = bx + 1
	X = h
	aF = -1
	goto H
F:
	aE = 2
	goto G
J:
	n = W + -1
	goto K
f:
	ab = c + 28
	aK = c + 24
	ac = c + 20
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	switch bF {
	case 0:
		ad = ac
		aN = 1
		goto O
	case 1:
		aL = 0
		goto P
	default:
	}
	aL = 61
P:
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(bG)), 0, 1))) = b(aL)
	bH = *I(p.Add(a, u(ab)))
	aM = 1
	*I(p.Add(a, u(ab))) = bH + aM
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	*I(p.Add(a, u(ac))) = bI + aM
	ad = aK
	aN = -1
O:
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	*I(p.Add(a, u(ad))) = bJ + aN
	bK = *I(p.Add(a, v(u(d))+4))
	switch bK {
	case 0:
		goto Q
	case 1:
		goto R
	default:
		s = T
		goto a
	}
D:
	Y = c + 28
	aG = c + 24
	Z = c + 20
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	switch bA {
	case 0:
		aa = Z
		aJ = 1
		goto S
	case 1:
		aH = 0
		goto T
	default:
	}
	aH = 33
T:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 1))) = b(aH)
	bC = *I(p.Add(a, u(Y)))
	aI = 1
	*I(p.Add(a, u(Y))) = bC + aI
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	*I(p.Add(a, u(Z))) = bD + aI
	aa = aG
	aJ = -1
S:
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	*I(p.Add(a, u(aa))) = bE + aJ
	goto f
R:
	G = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8)))
	a4 = G >> 63
	if G < 0 {
		goto U
	}
	aW = 1
V:
	q = aW
	al = G ^ a4 - a4
W:
	if v(al) < 10 {
		goto X
	}
	ca = base.I64_div_u_s(al, j(10))
	q = q + 1
	al = ca
	goto W
Q:
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	D = Fn4442(m, l0, bL)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto c
	}
	if D == 0 {
		s = T
		goto a
	}
	k = c + 28
	l = c + 24
	x = c + 20
	aO = 0
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	y = Fn9478(m, D)
	a = m.M
	*I(p.Add(a, u(x))) = bN + y
	E = aO
	f = aO
Y:
	if y == E {
		goto Z
	}
	aP = D + E
	bO = i(*S(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 1))))
	bP = Fn3553(m, bO, 7)
	a = m.M
	if bP != 0 {
		F = f
		goto e
	}
	ae = i(*B(p.Add(a, u(aP))))
	if ae == 46 {
		F = f
		goto e
	}
	if ae == 95 {
		F = f
		goto e
	}
	if f&255 != 0 {
		goto aa
	}
	aQ = 39
ab:
	if ae == 39 {
		goto ac
	}
	aR = aQ
ad:
	F = aR
e:
	E = E + 1
	f = F
	goto Y
Z:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	af = f & 255
	aT = base.B2i32(af != 0)
	if u(aT) < u(aS) {
		goto ae
	}
	if af != 0 {
		goto af
	}
	aU = 0
ag:
	ah = x
	aV = aU
ah:
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	*I(p.Add(a, u(ah))) = bY + aV
h:
	goto b
aa:
	aQ = f
	goto ab
ac:
	aR = 34
	goto ad
ae:
	if af == 0 {
		ag = aS
		goto ai
	}
	Fn4419(m, base.I32_extend8_s(f), k, l, x)
	a = m.M
	bQ = *I(p.Add(a, u(l)))
	ag = bQ
ai:
	if u(ag) < u(y+aT+1) {
		goto aj
	}
	o = y
ak:
	if o == 0 {
		goto al
	}
	if o == 0 {
		goto am
	}
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	base.MemoryCopy(m, bR, D, o)
am:
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, u(k))) = bS + o
	bT = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = bT - o
al:
	if f&255 == 0 {
		goto an
	}
	Fn4419(m, base.I32_extend8_s(f), k, l, x)
	a = m.M
an:
	if u(y) <= u(o) {
		goto h
	}
	bU = *I(p.Add(a, u(l)))
	if bU != 1 {
		goto h
	}
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	bW = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(bV)), 0, 1))) = b(bW)
	bX = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = bX + 1
	ah = l
	aV = -1
	goto ah
af:
	aU = 2
	goto ag
aj:
	o = ag + -1
	goto ak
U:
	aW = 2
	goto V
X:
	bZ = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(c))+20)) = bZ + q
	r = *I(p.Add(a, v(u(c))+24))
	if r == 0 {
		goto b
	}
	*J(p.Add(a, u(c))) = G
	aX = *I(p.Add(a, v(u(c))+28))
	b0 = Fn1308(m, aX, r, 448906, c)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto c
	}
	aY = r - q
	if u(r) < u(aY) {
		goto ao
	}
	aZ = aY
ap:
	*I(p.Add(a, v(u(c))+24)) = aZ
	if u(r) < u(q) {
		goto aq
	}
	a0 = q
ar:
	*I(p.Add(a, v(u(c))+28)) = aX + a0
	goto b
ao:
	aZ = 0
	goto ap
aq:
	a0 = r
	goto ar
}
func Fn4888(m *base.Module, l0 int32) int32 {
	a := m.M
	var S, h, T, t, U, V, w, W, X, f, x, Y, y, z, A, l i
	var n, Z, aa, ab, j, ac, ad, C, D, E, ae, af, b, F, ag, o i
	var G, H, ah, J, K, q, r, ai, aj, ak, k, al, am, L, an, N i
	var c, d, g, e, ao, O, P, ap, aq, Q, R, ar, as, at, s i
	S = m.G0
	h = S - 16
	m.G0 = h
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	if t == 0 {
		goto f
	}
	U = m.T0[t].(func(*base.Module, i) i)(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if 1 <= U {
		goto f
	}
	w = 281915
	c = -1
	d = 1
	g = w
	e = w
b:
	ao = *I(p.Add(a, u(l0)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 20, 4)))
	if O == 0 {
		goto i
	}
	P = m.T0[O].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = base.B2i32(P < 1)
	if d|aq == 0 {
		s = c
		goto g
	}
	if P < 1 {
		goto j
	}
	Q = e
k:
	R = Q
l:
	Fn2571(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn2573(m, 531401, 553, 115828)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = R
	Fn2574(m, 40, 107, 183270, h)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	s = -1
g:
	m.G0 = h + 16
	return s
f:
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 21, 1))))
	if W&1 == 0 {
		goto m
	}
	Fn4874(m, 1392, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
m:
	f = 0
n:
	x = *I(p.Add(a, v(u(l0))+4))
	if x != 0 {
		goto o
	}
	y = -1
p:
	z = *I(p.Add(a, u(l0)))
	if y <= f {
		goto q
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	if A == 0 {
		goto h
	}
	l = *I(p.Add(a, v(u(l0))+4))
	n = 0
	if l == n {
		j = n
		goto c
	}
	if f < 0 {
		j = n
		goto c
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if Z <= f {
		j = 0
		goto c
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa+f<<2)), 0, 4)))
	j = ab
c:
	ac = m.T0[A].(func(*base.Module, i, i) i)(m, l0, j)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if 1 <= ac {
		goto h
	}
	C = 140123
	c = -1
	d = 1
	g = C
	e = C
	goto b
a:
	return 0
q:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4)))
	if D == 0 {
		goto r
	}
	E = 353087
	ae = m.T0[D].(func(*base.Module, i) i)(m, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	switch ae + 1 {
	case 0:
		goto d
	case 1:
		c = -1
		d = 1
		g = E
		e = E
		goto b
	default:
	}
r:
	b = 0
s:
	F = *I(p.Add(a, v(u(l0))+4))
	if F != 0 {
		goto t
	}
	o = -1
u:
	G = base.B2i32(b < o)
	if b < o {
		goto v
	}
	H = 0
	c = H
	d = G
	g = 281899
	e = H
	goto b
o:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	y = Y
	goto p
h:
	f = f + 1
	goto n
d:
	L = -2
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, v(u(l0))+20)) = an & L
	N = 348236
	c = L
	d = 0
	g = N
	e = N
	goto b
t:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	o = ag
	goto u
v:
	ah = *I(p.Add(a, u(l0)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 16, 4)))
	if J == 0 {
		goto d
	}
	K = 140139
	q = *I(p.Add(a, v(u(l0))+4))
	r = 0
	if q == r {
		k = r
		goto e
	}
	if b < 0 {
		k = r
		goto e
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if ai <= b {
		k = 0
		goto e
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj+b<<2)), 0, 4)))
	k = ak
e:
	al = m.T0[J].(func(*base.Module, i, i) i)(m, l0, k)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	switch al + 1 {
	case 0:
		goto d
	case 1:
		c = -1
		d = G
		g = K
		e = K
		goto b
	default:
	}
	b = b + 1
	goto s
i:
	if d == 0 {
		s = c
		goto g
	}
	R = e
	goto l
j:
	Q = g
	goto k
}
func Fn7600(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var C, c, f, D, E, g, F, h, G, H, j, J, e, s, t, K i
	var L, N, w, O, P, Q, R, S, x, T, y, U, V, k, W, X i
	var Y, l, Z, n, o, d, q, z, r, aa, ab, ac, ad, ae, af, A i
	var ag, b i
	C = m.G0
	c = C - 80
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if l1 != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 64
f:
	b = 1
b:
	m.G0 = c + 80
	return b
e:
	if 63 < u(l3) {
		goto g
	}
	Fn2571(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn2573(m, 528272, 402, 292164)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 57, 106, g, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	b = g
	goto b
g:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 68, 4)))
	if h != 0 {
		goto h
	}
	Fn2571(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn2573(m, 528272, 406, 292164)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 57, 221, j, j)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		b = j
		goto b
	}
a:
	return 0
h:
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 1))))
	s = e & 2
	if e&8 == 0 {
		goto i
	}
	if s != 0 {
		goto j
	}
	t = 0
	K = *I(p.Add(a, u(l0)))
	L = Fn2625(m, K, 1067314, t, l4, l5, c+16, c+12)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto c
	}
	w = 64
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if O != w {
		goto c
	}
	P = i(*B(p.Add(a, v(u(l0))+272)))
	Q = *I(p.Add(a, v(u(f))+68))
	n = c + 16
	o = Q
	d = P
	q = w
d:
	z = 0
	r = 1
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 528, 4)))
	ab = *I(p.Add(a, u(l0)))
	ac = Fn2164(m, l1, n, q, f+9, o, i(u(d)>>2)&r, i(u(d)>>3)&r, i(u(d)>>4)&r, l0+273, aa, ab, z)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto k
	}
	Fn2571(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn2573(m, 528272, 456, 292164)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	A = 0
	Fn2574(m, 57, 175, A, A)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	b = z
	goto b
i:
	if s == 0 {
		n = l4
		o = h
		d = e
		q = l5
		goto d
	}
	Fn2571(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn2573(m, 528272, 447, 292164)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	l = 0
	Fn2574(m, 57, 243, l, l)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	b = l
	goto b
j:
	y = 64
	if l5 == y {
		n = l4
		o = h
		d = e
		q = y
		goto d
	}
	Fn2571(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn2573(m, 528272, 441, 292164)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 57, 166, k, k)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	b = k
	goto b
c:
	Fn2571(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn2573(m, 528272, 435, 292164)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	x = 0
	Fn2574(m, 57, 241, x, x)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	b = t
	goto b
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 64
	goto f
}
func Fn8275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, b, t, w, x, y, z, A, C, D, h, E, d, F, e, G i
	var k, H, c, J, l, K, L, N, n, O, o, f, P, Q, R, S i
	var T, V, W, X, Y, Z, g, q, r, aa, ab i
	var ac, ad j
	_, _, _, _ = J, R, T, Y
	s = m.G0
	b = s - 96
	m.G0 = b
	t = base.AtomicLoad32_8u(m, i(0), i(17640228))
	if t&1 != 0 {
		goto d
	}
	w = Fn8947(m, 17640228)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto d
	}
	y = Fn9273(m, 2147483647, 1005282, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 17640224, 4))) = y
	Fn8949(m, 17640228)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l4
	h = b + 64
	E = *I(p.Add(a, base.MemoryEA(m, 0, 17640224, 4)))
	d = Fn8261(m, h, 20, E, 253055, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = h + d
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	switch G&176 + -16 {
	case 0:
		goto g
	default:
	case 16:
		c = e
		goto b
	}
c:
	c = b + 64
b:
	J = Fn8422(m, b+12, l2+28)
	a = m.M
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 84, 4))) = 17640416
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640416), 4)))))
	if K == -1 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4))) = b + 84
	*I(p.Add(a, v(u(b))+88)) = b + 92
	Fn7918(m, 17640416, b+88, 3642)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto e
	}
h:
	N = *I(p.Add(a, base.MemoryEA(m, 4, 17640416, 4)))
	n = N + -1
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	o = *I(p.Add(a, v(u(l))+8))
	if u((O-o)>>2) <= u(n) {
		goto i
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(o+n<<2)), 0, 4)))
	if f != 0 {
		goto j
	}
i:
	Fn8163(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
f:
	A = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 17640228)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
	goto a
g:
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 1))))
	switch k + -43 {
	case 0, 2:
		goto k
	default:
	}
	if d < 2 {
		goto c
	}
	if k != 48 {
		goto c
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 65, 1))))
	if H|32 != 120 {
		goto c
	}
	c = b + 64 | 2
	goto b
k:
	c = b + 64 | 1
	goto b
j:
	T = Fn8423(m, b+12)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 32, 4)))
	Y = m.T0[X].(func(*base.Module, i, i, i, i) i)(m, f, b+64, e, b+16)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	g = b + 16
	q = g + d
	if c == e {
		goto l
	}
	r = g + (c - (b + 64))
m:
	aa = Fn9780(m, l1, g, r, q, l2, l3)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.G0 = b + 96
	return aa
e:
	Q = i(m.ExcTag)
	ad = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	R = Fn8423(m, b+12)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(ad)
		m.ExcPending = 1
	}
	goto a
l:
	r = q
	goto m
}
func Fn8276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var P, b, Q, R, T, V, W, X, t, Y, Z, aa, w, ab, x, g i
	var ac, ad, ae, af, ag, ah, ai, y, aj, ak, h, z, d, al, A, C i
	var k, c, D, E, F, l, n, am, an, ao, ap, aq, ar, as, at, au i
	var G, H, av, aw, ax, o, e, f, q, J, ay, K, L, r, N, O i
	var az, s i
	var aA, aB j
	_, _, _, _ = X, ae, ag, al
	P = m.G0
	b = P - 32
	m.G0 = b
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 1))))
	if Q&1 != 0 {
		goto d
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 24, 4)))
	V = m.T0[T].(func(*base.Module, i, i, i, i, i) i)(m, l0, l1, l2, l3, l4)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	s = V
b:
	m.G0 = b + 32
	return s
d:
	X = Fn8422(m, b+20, l2+28)
	a = m.M
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 17640480
	Y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640480), 4)))))
	if Y == -1 {
		goto e
	}
	*I(p.Add(a, v(u(b))+8)) = b + 24
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = b + 8
	Fn7918(m, 17640480, b+28, 3642)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
e:
	aa = *I(p.Add(a, base.MemoryEA(m, 4, 17640480, 4)))
	w = aa + -1
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	x = *I(p.Add(a, v(u(t))+8))
	if u((ab-x)>>2) <= u(w) {
		goto f
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(x+w<<2)), 0, 4)))
	if g != 0 {
		goto g
	}
f:
	Fn8163(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
g:
	ag = Fn8423(m, b+20)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if l4 != 0 {
		goto h
	}
	y = 28
i:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai+y)), 0, 4)))
	m.T0[aj].(func(*base.Module, i, i))(m, b+8, g)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(b))+8))
	z = *I(p.Add(a, v(u(b))+12))
	d = i(*S(p.Add(a, v(u(b))+19)))
	al = base.B2i32(d < 0)
	if d < 0 {
		goto j
	}
	A = d
k:
	if A != 0 {
		goto l
	}
	r = l1
	N = h
	O = i(u(d) >> 31)
m:
	if O == 0 {
		s = r
		goto b
	}
	az = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, N, az<<2)
	a = m.M
	s = r
	goto b
c:
	ad = i(m.ExcTag)
	aA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ae = Fn8423(m, b+20)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(aA)
		m.ExcPending = 1
	}
	goto a
h:
	y = 24
	goto i
l:
	if d < 0 {
		goto n
	}
	C = b + 8
o:
	k = C
	c = l1
	D = d
	E = h
	F = z
p:
	if c != 0 {
		goto q
	}
	o = 0
	e = D
	f = E
	q = F
r:
	J = k + 4
	ay = base.B2i32(base.I32_extend8_s(e) < 0)
	if base.I32_extend8_s(e) < 0 {
		goto s
	}
	K = b + 8
t:
	if base.I32_extend8_s(e) < 0 {
		goto u
	}
	L = e & 255
v:
	if J != K+L<<2 {
		k = J
		c = o
		D = e
		E = f
		F = q
		goto p
	}
	r = o
	N = f
	O = ay
	goto m
j:
	A = z
	goto k
n:
	C = h
	goto o
q:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if n != am {
		goto w
	}
	an = *I(p.Add(a, u(c)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 52, 4)))
	ap = m.T0[ao].(func(*base.Module, i, i) i)(m, c, l)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto x
	}
	G = ap
y:
	if G == -1 {
		goto z
	}
	H = c
A:
	av = *I(p.Add(a, v(u(b))+12))
	aw = *I(p.Add(a, v(u(b))+8))
	ax = i(*B(p.Add(a, v(u(b))+19)))
	o = H
	e = ax
	f = aw
	q = av
	goto r
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = l
	*I(p.Add(a, v(u(c))+24)) = n + 4
	G = l
	goto y
x:
	ar = i(m.ExcTag)
	aB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	as = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if -1 < as {
		goto B
	}
	at = *I(p.Add(a, v(u(b))+8))
	au = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, at, au<<2)
	a = m.M
B:
	{
		m.ExcTag = u(ar)
		m.ExcVals[0] = v(aB)
		m.ExcPending = 1
	}
	goto a
z:
	H = 0
	goto A
s:
	K = f
	goto t
u:
	L = q
	goto v
}
func Fn8280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var l, F, c, g, n, G, H, J, K, h, d, s, t, L, k, o i
	var w, q, x, y, z, A, e, C, D, N, O, E, P, Q, R, T i
	var U, V, W, X, Y, Z, aa, ab, r, ac, ad, ae, af, f i
	var ag j
	l = 0
	F = m.G0
	c = F - 16
	m.G0 = c
	if l0 == l {
		f = l
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 12, 4)))
	n = (l2 - l1) >> 2
	if n < 1 {
		goto c
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 48, 4)))
	J = m.T0[H].(func(*base.Module, i, i, i) i)(m, l0, l1, n)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != n {
		f = l
		goto b
	}
c:
	h = (l3 - l1) >> 2
	if g <= h {
		goto d
	}
	d = g - h
	if 1073741816 <= u(d) {
		goto e
	}
	if u(d) < 2 {
		goto f
	}
	s = d | 1
	t = Fn9012(m, s<<2+4)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = s + -2147483647
	*I(p.Add(a, v(u(c))+4)) = t
	*I(p.Add(a, v(u(c))+8)) = d
	k = t
g:
	o = d & 7
	if o == 0 {
		z = k
		A = d
		goto h
	}
	w = o
	q = k
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = l5
	x = q + 4
	y = w + -1
	if y != 0 {
		w = y
		q = x
		goto i
	}
	z = x
	A = g - h - o
h:
	if 4294967288 < u(h-g) {
		goto j
	}
	e = z
	C = A
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = l5
	*I(p.Add(a, base.MemoryEA(m, v(u(e+28)), 0, 4))) = l5
	*I(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 4))) = l5
	*I(p.Add(a, base.MemoryEA(m, v(u(e+20)), 0, 4))) = l5
	*I(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 4))) = l5
	*I(p.Add(a, base.MemoryEA(m, v(u(e+12)), 0, 4))) = l5
	*I(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 4))) = l5
	*I(p.Add(a, base.MemoryEA(m, v(u(e+4)), 0, 4))) = l5
	D = C + -8
	if D != 0 {
		e = e + 32
		C = D
		goto k
	}
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(k+d<<2)), 0, 4))) = 0
	N = *I(p.Add(a, v(u(c))+4))
	O = i(*S(p.Add(a, v(u(c))+15)))
	if O < 0 {
		goto l
	}
	E = c + 4
m:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 48, 4)))
	R = m.T0[Q].(func(*base.Module, i, i, i) i)(m, l0, E, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto n
	}
	Z = i(*S(p.Add(a, v(u(c))+15)))
	if -1 < Z {
		goto o
	}
	aa = *I(p.Add(a, v(u(c))+4))
	ab = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, aa, ab<<2)
	a = m.M
o:
	if R != d {
		f = 0
		goto b
	}
d:
	r = (l3 - l2) >> 2
	if r < 1 {
		goto p
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 48, 4)))
	ae = m.T0[ad].(func(*base.Module, i, i, i) i)(m, l0, l2, r)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != r {
		f = 0
		goto b
	}
p:
	*I(p.Add(a, v(u(l4))+12)) = 0
	f = l0
b:
	m.G0 = c + 16
	return f
a:
	return 0
e:
	Fn7970(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(d)
	k = c + 4
	goto g
n:
	U = i(m.ExcTag)
	ag = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))))
	if -1 < V {
		goto q
	}
	W = *I(p.Add(a, v(u(c))+4))
	X = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, W, X<<2)
	a = m.M
q:
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(ag)
		m.ExcPending = 1
	}
	goto a
l:
	E = N
	goto m
}
func Fn8284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.M
	var C, a, e, D, f, l, g, h, n, o, q, r, s, t, w, k i
	var E, F, G, H, K, L, N, O, x, P, y, Q, z, R, A, S i
	var d, T, U, V, W, X, Y, Z, aa, ab, ac, ad i
	var ae, af j
	_, _, _ = T, W, Y
	C = m.G0
	a = C - 144
	m.G0 = a
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 136, 8))) = 37
	e = *I(p.Add(c, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if e&512 != 0 {
		goto f
	}
	f = a + 136 | 1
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
	*I(p.Add(c, u(a))) = l4
	x = a + 123
	P = *I(p.Add(c, base.MemoryEA(m, 0, 17640224, 4)))
	y = Fn8261(m, x, 13, P, a+136, a)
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
	d = a + 123
b:
	T = Fn8422(m, a+4, l2+28)
	c = m.M
	Fn8279(m, a+123, d, z, a+16, a+12, a+8, a+4)
	c = m.M
	U = m.ExcPending
	if U != 0 {
		goto m
	}
	Y = Fn8423(m, a+4)
	c = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(c, v(u(a))+12))
	ab = *I(p.Add(c, v(u(a))+8))
	ac = Fn8280(m, l1, a+16, aa, ab, l2, l3)
	c = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.G0 = a + 144
	return ac
f:
	D = 35
	*B(p.Add(c, v(u(a))+137)) = b(D)
	f = a + 136 | 2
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
	A = i(*B(p.Add(c, v(u(a))+123)))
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
	S = i(*B(p.Add(c, v(u(a))+124)))
	if S|32 != 120 {
		goto c
	}
	d = a + 125
	goto b
q:
	d = a + 124
	goto b
m:
	V = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	W = Fn8423(m, a+4)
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
func Fn9009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var j, Y, Z, aa, ab, ac, ad, ae, af, n, o, ag, q, r, ah, ai i
	var aj, ak, al, s, k, t, w, am, an, x, y, z, A, ao, ap, aq i
	var C, D, E, F, g, c, G, J, d, ar, as, at, au, K, l, L i
	var av, aw, N, O, P, Q, ax, ay, az, R, S, T, U, V, W, e i
	var f, X, aA, aB i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if l5 != 0 {
		goto g
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if Y == Z {
		goto c
	}
h:
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 53, 1))))
	al = i(*B(p.Add(a, v(u(l1))+52)))
	s = 0
	*H(p.Add(a, v(u(l1))+52)) = h(s)
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	t = k >> 8
	w = *I(p.Add(a, v(u(l0))+12))
	if k&1 == s {
		x = t
		goto i
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am+t)), 0, 4)))
	x = an
i:
	y = *I(p.Add(a, v(u(l0))+16))
	z = 2
	if k&z != 0 {
		goto j
	}
	A = z
k:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 20, 4)))
	m.T0[ap].(func(*base.Module, i, i, i, i, i, i))(m, y, l1, l2, l3+x, A, l5)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto f
	}
	C = i(*B(p.Add(a, v(u(l1))+52)))
	D = C | al
	E = i(*B(p.Add(a, v(u(l1))+53)))
	F = E | ak
	if u(w) < 2 {
		e = F
		f = D
		goto a
	}
	g = l0 + 24
	c = F
	G = E
	J = C
	d = D
l:
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 54, 1))))
	if ar != 0 {
		e = c
		f = d
		goto a
	}
	if J&1 == 0 {
		goto m
	}
	as = *I(p.Add(a, v(u(l1))+24))
	if as == 1 {
		e = c
		f = d
		goto a
	}
	at = i(*B(p.Add(a, v(u(l0))+8)))
	if at&2 != 0 {
		goto d
	}
	e = c
	f = d
a:
	X = 1
	aA = e & X
	*B(p.Add(a, v(u(l1))+53)) = b(aA)
	aB = f & X
	*B(p.Add(a, v(u(l1))+52)) = b(aB)
b:
	return
c:
	ad = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 53, 1))) = b(ad)
	ae = *I(p.Add(a, v(u(l1))+4))
	if l3 != ae {
		goto b
	}
	af = 1
	*B(p.Add(a, v(u(l1))+52)) = b(af)
	n = *I(p.Add(a, v(u(l1))+16))
	if n != 0 {
		goto n
	}
	o = 1
	*I(p.Add(a, v(u(l1))+36)) = o
	*I(p.Add(a, v(u(l1))+24)) = l4
	*I(p.Add(a, v(u(l1))+16)) = l2
	if l4 != o {
		goto b
	}
	ag = *I(p.Add(a, v(u(l1))+48))
	if ag == 1 {
		goto e
	}
	goto b
g:
	if l0 == j {
		goto c
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	ac = Fn9471(m, aa, ab)
	a = m.M
	if ac != 0 {
		goto h
	}
	goto c
e:
	aj = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 54, 1))) = b(aj)
	return
n:
	if n != l2 {
		goto o
	}
	q = *I(p.Add(a, v(u(l1))+24))
	if q != 2 {
		r = q
		goto p
	}
	*I(p.Add(a, v(u(l1))+24)) = l4
	r = l4
p:
	if r != 1 {
		goto b
	}
	ah = *I(p.Add(a, v(u(l1))+48))
	if ah == 1 {
		goto e
	}
	goto b
o:
	ai = *I(p.Add(a, v(u(l1))+36))
	*I(p.Add(a, v(u(l1))+36)) = ai + 1
	goto e
j:
	A = l4
	goto k
f:
	return
q:
	e = T
	f = V
	goto a
d:
	K = 0
	*H(p.Add(a, v(u(l1))+52)) = h(K)
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g+4)), 0, 4)))
	L = l >> 8
	if l&1 == K {
		N = L
		goto r
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av+L)), 0, 4)))
	N = aw
r:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	P = 2
	if l&P != 0 {
		goto s
	}
	Q = P
t:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 20, 4)))
	m.T0[ay].(func(*base.Module, i, i, i, i, i, i))(m, O, l1, l2, l3+N, Q, l5)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto f
	}
	R = i(*B(p.Add(a, v(u(l1))+53)))
	S = 1
	T = (R | c) & S
	U = i(*B(p.Add(a, v(u(l1))+52)))
	V = (U | d) & S
	W = g + 8
	if u(W) < u(l0+w<<3+16) {
		g = W
		c = T
		G = R
		J = U
		d = V
		goto l
	}
	goto q
m:
	if G&1 == 0 {
		goto d
	}
	au = i(*B(p.Add(a, v(u(l0))+8)))
	if au&1 == 0 {
		e = c
		f = d
		goto a
	}
	goto d
s:
	Q = l4
	goto t
}
func Fn9049(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, q, g, r, h, s, t, w, x, k, l, y, n, z, o, A i
	var B, C, E, F, e, G, c, d, J, f, K, D i
	if l1 == 255 {
		return 0
	}
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	switch l1 & 15 {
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
	case 9:
		goto i
	case 10:
		goto j
	case 11:
		goto k
	case 12:
		goto l
	}
m:
	Fn9185(m)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if f != 0 {
		goto o
	}
	*I(p.Add(b, u(l0))) = d
	return 0
p:
	f = c + a
	goto c
a:
	switch i(u(l1)>>4) & 7 {
	case 0:
		f = c
		goto c
	case 1:
		goto q
	default:
		goto m
	case 3:
		goto r
	}
b:
	G = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	c = G
	d = e
	goto a
d:
	e = a + 4
	goto b
l:
	e = a + 8
	goto b
k:
	e = a + 4
	goto b
j:
	F = i(*T(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 2))))
	c = F
	d = a + 2
	goto a
h:
	e = a + 8
	goto b
g:
	e = a + 4
	goto b
f:
	E = i(*H(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 2))))
	c = E
	d = a + 2
	goto a
i:
	x = 0
	k = a
	l = x
	y = x
s:
	n = i(*S(p.Add(b, base.MemoryEA(m, v(u(k)), 0, 1))))
	z = i(j(n&127<<(uint(l)%32)) | j(y))
	o = l + 7
	A = k + 1
	if n < 0 {
		k = A
		l = o
		y = z
		goto s
	}
	if u(o) < 32 {
		goto t
	}
	B = 0
u:
	if 63 < u(n) {
		goto v
	}
	C = 0
w:
	c = z | C
	d = A
	goto a
e:
	q = 0
	g = q
	r = q
	h = a
x:
	s = i(*S(p.Add(b, base.MemoryEA(m, v(u(h)), 0, 1))))
	t = i(j(s&127<<(uint(g)%32)) | j(r))
	w = h + 1
	if s <= -1 {
		g = g + 7
		r = t
		h = w
		goto x
	}
	c = t
	d = w
	goto a
t:
	B = i(-1) << (uint(o) % 32)
	goto u
v:
	C = B
	goto w
r:
	if c == 0 {
		goto y
	}
	f = c + l2
	goto c
q:
	if c != 0 {
		goto p
	}
	*I(p.Add(b, u(l0))) = d
	return 0
y:
	*I(p.Add(b, u(l0))) = d
	return 0
n:
	return 0
o:
	if -1 < base.I32_extend8_s(l1) {
		D = f
		goto z
	}
	K = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 0, 4)))
	D = K
z:
	*I(p.Add(b, u(l0))) = d
	return D
}
func Fn9283(m *base.Module, l0 float64) float64 {
	a := m.M
	var e, n, o j
	var b, r, f, s, t, w, g, h, F, G, H, I, J, K, L, N d
	var O, P, x, y, Q, R, z, S, T, U, c, A, q, V, W, X d
	var Y, Z, aa, B d
	var ab, C, E, ac, l i
	_, _ = ab, ac
	e = base.I64_reinterpret_f64(l0)
	if !(854320534781951 < v(e+-4606619468846596096)) {
		b = base.F64_add(l0, d(-1))
		r = base.F64_mul(b, d(1.34217728e+08))
		f = base.F64_sub(base.F64_add(b, r), r)
		ab = 0
		s = *D(p.Add(a, base.MemoryEA(m, 0, 9715776, 8)))
		t = base.F64_mul(base.F64_mul(f, f), s)
		w = base.F64_add(b, t)
		g = base.F64_mul(b, b)
		h = base.F64_mul(b, g)
		F = *D(p.Add(a, base.MemoryEA(m, 0, 9715856, 8)))
		G = *D(p.Add(a, k[8]))
		H = *D(p.Add(a, k[9]))
		I = *D(p.Add(a, k[10]))
		J = *D(p.Add(a, k[11]))
		K = *D(p.Add(a, k[12]))
		L = *D(p.Add(a, k[13]))
		N = *D(p.Add(a, k[14]))
		O = *D(p.Add(a, k[15]))
		P = *D(p.Add(a, k[16]))
		return base.F64_add(w, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, F), base.F64_add(base.F64_mul(g, G), base.F64_add(base.F64_mul(b, H), I)))), base.F64_add(base.F64_mul(g, J), base.F64_add(base.F64_mul(b, K), L)))), base.F64_add(base.F64_mul(g, N), base.F64_add(base.F64_mul(b, O), P)))), base.F64_add(base.F64_mul(base.F64_mul(base.F64_sub(b, f), s), base.F64_add(b, f)), base.F64_add(t, base.F64_sub(b, w)))))
	}
	C = base.I32_wrap_i64(j(v(e) >> 48))
	if 4294934559 < u(C+-32752) {
		n = e
		goto a
	}
	if base.F64_ne(l0, d(0)) != 0 {
		goto c
	}
	return math.Float64frombits(v(0xfff0000000000000))
b:
	return B
a:
	o = n + -4604367669032910848
	y = base.F64_convert_i32_s(base.I32_wrap_i64(o >> 52))
	ac = 0
	Q = *D(p.Add(a, base.MemoryEA(m, 0, 9715720, 8)))
	l = base.I32_wrap_i64(j(v(o)>>45)) & 127 << 4
	R = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 9715872, 8)))
	z = base.F64_add(base.F64_mul(y, Q), R)
	S = *D(p.Add(a, v(u(l))+v(k[2])))
	T = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 9717912, 8)))
	U = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 9717920, 8)))
	c = base.F64_mul(S, base.F64_sub(base.F64_sub(base.F64_reinterpret_i64(n-o&-4503599627370496), T), U))
	A = base.F64_add(z, c)
	q = base.F64_mul(c, c)
	V = *D(p.Add(a, base.MemoryEA(m, 0, 9715768, 8)))
	W = *D(p.Add(a, k[3]))
	X = *D(p.Add(a, k[4]))
	Y = *D(p.Add(a, k[5]))
	Z = *D(p.Add(a, k[6]))
	aa = *D(p.Add(a, k[7]))
	B = base.F64_add(A, base.F64_add(base.F64_mul(base.F64_mul(c, q), base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(c, V), W)), base.F64_add(base.F64_mul(c, X), Y))), base.F64_add(base.F64_mul(q, Z), base.F64_add(base.F64_mul(y, aa), base.F64_add(c, base.F64_sub(z, A))))))
	goto b
c:
	if e == 9218868437227405312 {
		B = l0
		goto b
	}
	if e < 0 {
		goto d
	}
	E = 32752
	if C&E != E {
		goto e
	}
d:
	x = base.F64_sub(l0, l0)
	return base.F64_div(x, x)
e:
	n = base.I64_reinterpret_f64(base.F64_mul(l0, d(4.503599627370496e+15))) + -234187180623265792
	goto a
}
func Fn9986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, x, y, c, aa, ab, z, e, ac, A, C, D, ad, ae, E, l i
	var F, af, f, G, n, H, ag, ah, K, g, ai, L, N, O, aj, ak i
	var P, o, Q, al, q, am, R, r, s, an, S, ao, T, U, V, t i
	var W, ap, d, X, aq, h, ar, as, w, Y, at, au, Z, av i
	var aw, ax j
	k = 0
	x = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = k
	*I(p.Add(a, v(u(l0))+4)) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4))) = k
	*J(p.Add(a, v(u(l0))+116)) = 0
	*I(p.Add(a, v(u(l0))+112)) = l1
	*B(p.Add(a, v(u(l0))+108)) = b(k)
	y = 80
	*I(p.Add(a, v(u(l0))+104)) = y
	*I(p.Add(a, v(u(l0))+100)) = 15060140
	*I(p.Add(a, v(u(l0))+96)) = y
	*I(p.Add(a, u(l0))) = 9731552
	*I(p.Add(a, v(u(l0))+92)) = l0 + 12
	if l2 == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4))) = l3
		*I(p.Add(a, v(u(l0))+140)) = 0
		*J(p.Add(a, v(u(l0))+132)) = 0
		*I(p.Add(a, v(u(l0))+128)) = l1
		return l0
	}
	c = l0 + 112
	aa = Fn9987(m, c, l2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+120))
	if aa|base.B2i32(l2 == z) != 0 {
		goto c
	}
	e = z
d:
	ac = *I(p.Add(a, v(u(l0))+124))
	if e != ac {
		l = e
		goto e
	}
	A = e << 1
	C = 20
	if u(C) < u(A) {
		goto f
	}
	D = C
g:
	ad = Fn9987(m, c, D)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(l0))+120))
	if ad != 0 {
		n = E
		goto h
	}
	l = E
e:
	F = l + 1
	*I(p.Add(a, v(u(l0))+120)) = F
	af = *I(p.Add(a, v(u(l0))+116))
	f = af + l*20
	G = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))) = b(G)
	*I(p.Add(a, v(u(f))+12)) = G
	*I(p.Add(a, v(u(f))+8)) = 15060140
	*J(p.Add(a, u(f))) = 0
	n = F
h:
	if l2 != n {
		e = n
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4))) = 0
	*J(p.Add(a, v(u(l0))+132)) = 0
	*I(p.Add(a, v(u(l0))+128)) = l1
	H = l0 + 128
	ag = Fn9988(m, H, l2)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	K = *I(p.Add(a, v(u(l0))+136))
	if ag|base.B2i32(l2 == K) != 0 {
		goto i
	}
	g = K
j:
	ai = *I(p.Add(a, v(u(l0))+140))
	if g != ai {
		o = g
		goto k
	}
	L = g << 1
	N = 20
	if u(N) < u(L) {
		goto l
	}
	O = N
m:
	aj = Fn9988(m, H, O)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	P = *I(p.Add(a, v(u(l0))+136))
	if aj != 0 {
		q = P
		goto n
	}
	o = P
k:
	Q = o + 1
	*I(p.Add(a, v(u(l0))+136)) = Q
	al = *I(p.Add(a, v(u(l0))+132))
	*I(p.Add(a, base.MemoryEA(m, v(u(al+o<<2)), 0, 4))) = 0
	q = Q
n:
	if l2 != q {
		g = q
		goto j
	}
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4))) = l3
	am = *I(p.Add(a, v(u(l0))+132))
	R = l2
	r = 0
	s = am
o:
	an = *I(p.Add(a, v(u(l0))+116))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = an + r
	S = R + -1
	if S != 0 {
		R = S
		r = r + 20
		s = s + 4
		goto o
	}
	return l0
a:
	at = i(m.ExcTag)
	ax = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = x
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 1))))
	if au != 1 {
		goto p
	}
	Z = 0
	*I(p.Add(a, v(u(l0))+104)) = Z
	*B(p.Add(a, v(u(l0))+108)) = b(Z)
	av = *I(p.Add(a, v(u(l0))+92))
	Fn9058(m, av)
	a = m.M
	*J(p.Add(a, v(u(l0))+92)) = 0
p:
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(ax)
		m.ExcPending = 1
	}
	return 0
f:
	D = A
	goto g
b:
	ao = i(m.ExcTag)
	aw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = x
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if T == 0 {
		goto q
	}
	U = 0
	V = T
	t = U
	W = U
r:
	ap = *I(p.Add(a, v(u(c))+4))
	d = ap + t
	X = d + 16
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	if aq != 1 {
		w = V
		goto s
	}
	h = 0
	*B(p.Add(a, u(X))) = b(h)
	*I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4))) = h
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn9058(m, ar)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4))) = h
	*I(p.Add(a, u(d))) = h
	as = *I(p.Add(a, v(u(c))+8))
	w = as
s:
	Y = W + 1
	if u(Y) < u(w) {
		V = w
		t = t + 20
		W = Y
		goto r
	}
	*I(p.Add(a, v(u(c))+8)) = 0
q:
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(aw)
		m.ExcPending = 1
	}
	goto a
l:
	O = L
	goto m
}
func Fn10963(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, Q, R, c, y, S, e, z, T, U, t, f, V, W, X, A i
	var Y, Z, C, D, w, aa, ab, g, k, ac, ad, ae, af, ag, x, ah i
	var ai, aj, ak, E, F, al, am, G, J, an, ao, l, ap, aq, ar, as i
	var at, au, av, aw, r, K, L, ax, N, s, ay, az, aA, aB, O, P i
	var n, aC, o, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP i
	var aQ, aR, aS, aT, q, aU, aV i
	var aW j
	_, _, _ = al, an, aP
	d = l2
	Q = 0
	R = m.G0
	c = R - 112
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(Q)
	y = 80
	*I(p.Add(a, v(u(c))+24)) = y
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*I(p.Add(a, v(u(c))+16)) = y
	*I(p.Add(a, v(u(c))+12)) = c + 32
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	e = base.I32_wrap_i64(j(-1)<<(uint(base.I64_extend_i32_u(S<<3))%64)) ^ -1
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	T = m.G1
	if u(l1) < u(z) {
		r = l1
		goto h
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	if u(z+U) < u(l1) {
		r = l1
		goto h
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(T+384)), 0, 4)))
	f = *I(p.Add(a, v(u(l0))+144))
	if l3 == f {
		goto d
	}
	if f == 0 {
		goto d
	}
	if f == 15060140 {
		goto d
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	X = Fn9471(m, V, W)
	a = m.M
	if X == 0 {
		goto d
	}
	A = 1
	if l3 != 15060140 {
		g = A
		goto b
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 84, 4)))
	Z = base.I32_rem_u_s(d, Y)
	if Z != 0 {
		g = A
		goto b
	}
d:
	C = 0
	if l3 != 15060140 {
		g = C
		goto b
	}
	if f == 15060140 {
		g = C
		goto b
	}
	D = 1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 84, 4)))
	if 2 < u(w) {
		g = D
		goto b
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 88, 4)))
	if w != aa {
		g = D
		goto b
	}
	ab = base.I32_rem_u_s(d, w)
	g = base.B2i32(ab != 0)
b:
	if g != 0 {
		goto k
	}
	if u(d) <= u(e) {
		goto l
	}
	k = *I(p.Add(a, v(u(l0))+4))
	ac = *I(p.Add(a, v(u(l0))+156))
	switch ac + -1 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	default:
	}
e:
	af = *I(p.Add(a, v(u(l0))+4))
	ag = *I(p.Add(a, v(u(l0))+156))
	*I(p.Add(a, base.MemoryEA(m, v(u(af+ag)), 0, 4))) = l1
	x = 4
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 6244, 4)))
	if ah == 0 {
		q = x
		goto c
	}
	ai = i(*B(p.Add(a, v(u(t))+1434)))
	if ai&96 == 0 {
		goto i
	}
	aj = *I(p.Add(a, v(u(t))+1024))
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 1042, 1))))
	if ak != 0 {
		goto i
	}
	E = 1
	F = 0
	al = Fn10626(m, l0, E, 1406, E, F, F)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	q = x
c:
	aU = i(*B(p.Add(a, v(u(c))+28)))
	if aU != 1 {
		goto q
	}
	aV = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, aV)
	a = m.M
q:
	m.G0 = c + 112
	return q
r:
	q = 8
	goto c
a:
	aR = i(m.ExcTag)
	aW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if aS != 1 {
		goto s
	}
	aT = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, aT)
	a = m.M
s:
	{
		m.ExcTag = u(aR)
		m.ExcVals[0] = v(aW)
		m.ExcPending = 1
	}
	return 0
j:
	aN = *I(p.Add(a, u(l0)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 136, 4)))
	aP = m.T0[aO].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto r
h:
	K = l0 + 160
	L = *I(p.Add(a, v(u(l0))+144))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 88, 4)))
	N = ax * d
	if u(N) < u(e) {
		goto t
	}
	s = e
u:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4)))
	if u(s) < u(ay) {
		O = L
		goto v
	}
	az = Fn28750(m, K, s)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az != 0 {
		goto j
	}
	aB = *I(p.Add(a, v(u(l0))+144))
	O = aB
v:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	n = Fn28777(m, O, P, s, l3, r, d, d, c+8, c+4, c)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+4))
	aD = *I(p.Add(a, v(u(l0))+156))
	switch aD + -1 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	default:
	}
f:
	aG = *I(p.Add(a, v(u(l0))+4))
	aH = *I(p.Add(a, v(u(l0))+156))
	*I(p.Add(a, base.MemoryEA(m, v(u(aG+aH)), 0, 4))) = P
	aI = *I(p.Add(a, v(u(c))+8))
	aJ = *I(p.Add(a, v(u(c))+4))
	aK = *I(p.Add(a, u(c)))
	aL = Fn10904(m, l0, aI, aJ, aK, r+d, 1, l3)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	q = aL
	goto c
k:
	au = Fn28756(m, c+12, l1, d, l3)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		goto j
	}
	aw = *I(p.Add(a, v(u(c))+12))
	r = aw
	goto h
l:
	l = *I(p.Add(a, v(u(l0))+4))
	ap = *I(p.Add(a, v(u(l0))+156))
	switch ap + -1 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	default:
	}
g:
	as = *I(p.Add(a, v(u(l0))+4))
	at = *I(p.Add(a, v(u(l0))+156))
	*I(p.Add(a, base.MemoryEA(m, v(u(as+at)), 0, 4))) = l1
	q = 0
	goto c
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = e
	goto e
o:
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(e)
	ad = i(u(e) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 2, 1))) = b(ad)
	ae = i(u(e) >> 8)
	*B(p.Add(a, v(u(k))+1)) = b(ae)
	goto e
n:
	*H(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 2))) = h(e)
	goto e
m:
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(e)
	goto e
i:
	G = 1
	J = 0
	an = Fn10626(m, l0, G, 1265, G, J, J)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	q = x
	goto c
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = d
	goto g
C:
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(d)
	aq = i(u(d) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 2, 1))) = b(aq)
	ar = i(u(d) >> 8)
	*B(p.Add(a, v(u(l))+1)) = b(ar)
	goto g
B:
	*H(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 2))) = h(d)
	goto g
A:
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(d)
	goto g
t:
	s = N
	goto u
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = n
	goto f
y:
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(n)
	aE = i(u(n) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 2, 1))) = b(aE)
	aF = i(u(n) >> 8)
	*B(p.Add(a, v(u(o))+1)) = b(aF)
	goto f
x:
	*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))) = h(n)
	goto f
w:
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(n)
	goto f
}
func Fn13190(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, F, G, g, H, h, k, K, l, L, n, N, o, O, q, r i
	var s, P, Q, R, e, S, t, T, w, x, y, V, W, X, z, c i
	var A, f, d, Y i
	var Z, C, aa, D j
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4)))
	switch E {
	case 0:
		goto g
	case 1:
		goto b
	default:
	}
	k = *I(p.Add(a, v(u(l0))+240))
	switch k + -5 {
	case 0:
		goto h
	case 1, 2, 4, 8, 9:
		goto i
	case 3:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	case 7:
		goto m
	case 10:
		goto n
	default:
	}
	x = 246
	if k == x {
		goto o
	}
i:
	y = i(*B(p.Add(a, v(u(l0))+98)))
	if y == 243 {
		goto b
	}
	c = y
a:
	A = 2
	switch c {
	case 0:
		goto d
	case 1, 2, 3, 8, 9, 13, 16:
		f = A
		goto e
	case 4, 5:
		goto p
	case 6, 7, 10, 11, 12, 14, 15, 17, 18, 19:
		goto f
	default:
	}
	switch c + -244 {
	case 0:
		f = A
		goto e
	case 1, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto f
	case 2:
		goto d
	default:
	}
	f = -1
e:
	d = f
c:
	*I(p.Add(a, v(u(l0))+256)) = d
b:
	Y = 1
	*B(p.Add(a, v(u(l0))+103)) = b(Y)
	return 0
g:
	F = m.G1
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F+384)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 1752, 4)))
	*I(p.Add(a, v(u(l0))+44)) = g
	H = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if H&4096 != 0 {
		goto q
	}
	h = 3
r:
	*I(p.Add(a, v(u(l0))+52)) = h
	goto b
q:
	h = 1
	goto r
o:
	V = 30
	*B(p.Add(a, v(u(l0))+104)) = b(V)
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	W = 246
	*B(p.Add(a, v(u(l0))+98)) = b(W)
	X = i(*B(p.Add(a, v(u(l0))+107)))
	aa = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	D = base.I64_extend_i32_u(X^67) * aa
	if base.I32_wrap_i64(j(v(D)>>32)) != 0 {
		goto s
	}
	z = base.I32_wrap_i64(D)
t:
	*I(p.Add(a, v(u(l0))+80)) = z
	c = x
	goto a
m:
	T = 6
	*B(p.Add(a, v(u(l0))+104)) = b(T)
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	w = 12
	*B(p.Add(a, v(u(l0))+98)) = b(w)
	*I(p.Add(a, v(u(l0))+80)) = 26
	c = w
	goto a
l:
	S = 6
	*B(p.Add(a, v(u(l0))+104)) = b(S)
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	t = 11
	*B(p.Add(a, v(u(l0))+98)) = b(t)
	*I(p.Add(a, v(u(l0))+80)) = 17
	c = t
	goto a
k:
	R = 0
	*B(p.Add(a, v(u(l0))+104)) = b(R)
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	e = 10
	*B(p.Add(a, v(u(l0))+98)) = b(e)
	*I(p.Add(a, v(u(l0))+80)) = e
	c = e
	goto a
n:
	O = 31
	*B(p.Add(a, v(u(l0))+104)) = b(O)
	q = 15
	*B(p.Add(a, v(u(l0))+98)) = b(q)
	r = *I(p.Add(a, v(u(l0))+252))
	*I(p.Add(a, v(u(l0))+44)) = r
	s = 65535
	P = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 88, 4)))
	Q = base.I32_rem_u_s(s, P)
	*I(p.Add(a, v(u(l0))+80)) = Q ^ s
	c = q
	goto a
h:
	N = 31
	*B(p.Add(a, v(u(l0))+104)) = b(N)
	o = 5
	*B(p.Add(a, v(u(l0))+98)) = b(o)
	*I(p.Add(a, v(u(l0))+80)) = 23
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	c = o
	goto a
j:
	K = 0
	*B(p.Add(a, v(u(l0))+104)) = b(K)
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	l = 8
	*B(p.Add(a, v(u(l0))+98)) = b(l)
	L = i(*B(p.Add(a, v(u(l0))+244)))
	*B(p.Add(a, v(u(l0))+107)) = b(L)
	Z = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	C = Z * 21
	if base.I32_wrap_i64(j(v(C)>>32)) != 0 {
		goto u
	}
	n = base.I32_wrap_i64(C)
v:
	*I(p.Add(a, v(u(l0))+80)) = n
	c = l
	goto a
u:
	n = -1
	goto v
s:
	z = -1
	goto t
f:
	d = 0
	goto c
p:
	d = 1
	goto c
d:
	d = 4
	goto c
}
func Fn13837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var z, b, A, q, e, C, g, D, E, F, G, H, K, L, N, n i
	var O, P, Q, R, S, r, T, f, U, V, s, W, X, t, h, Y i
	var Z, aa, ab, ac, ad, ae, c, af, o, ag, ah, ai, aj, ak, w, al i
	var x, am, an, ao, ap, aq, ar, as, at, au, av, aw, y, d i
	var l j
	z = m.G0
	b = z - 64
	m.G0 = b
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4324, 4)))
	if l6 != 0 {
		goto f
	}
	q = 32561
g:
	*I(p.Add(a, v(u(l1))+v(k[17]))) = q
	if l5 == 0 {
		goto c
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	e = l5
h:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 116, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 6 {
		goto d
	}
	H = *I(p.Add(a, u(g)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 196, 4)))
	L = m.T0[K].(func(*base.Module, i) i)(m, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if n != 0 {
		goto i
	}
	r = 1016807
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = r
	Fn52178(m, 3592, 0, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	d = 1
b:
	m.G0 = b + 64
	return d
f:
	q = 32577
	goto g
c:
	*I(p.Add(a, v(u(l1))+v(k[17]))) = A
	d = 0
	goto b
d:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = l
	f = 1
	U = Fn26527(m, l1, b+40, l3, e, l4, 0, f)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		d = f
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	if s == 0 {
		goto k
	}
	W = *I(p.Add(a, v(u(l1))+v(k[17])))
	*I(p.Add(a, v(u(b))+36)) = W
	*I(p.Add(a, v(u(b))+32)) = s
	Fn52178(m, 1054, 0, b+32)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		d = f
		goto b
	}
a:
	return 0
i:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 144, 4)))
	Q = m.T0[P].(func(*base.Module, i, i) i)(m, n, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	r = S
	goto j
k:
	t = *I(p.Add(a, v(u(e))+12))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 103, 1))))
	if Y != 0 {
		c = h
		goto l
	}
	Z = *I(p.Add(a, u(h)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 44, 4)))
	ab = m.T0[aa].(func(*base.Module, i, i, i) i)(m, h, l1, t)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		d = f
		goto b
	}
	ad = *I(p.Add(a, v(u(e))+12))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	c = ae
l:
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 111, 1))))
	if af&8 == 0 {
		goto m
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if o != 0 {
		goto n
	}
	w = 1016807
o:
	*I(p.Add(a, v(u(b))+16)) = w
	Fn52178(m, 3595, 0, b+16)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	d = f
	goto b
m:
	x = 0
	am = Fn9863(m, c, l1, 15, x, x)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		d = f
		goto b
	}
	ao = i(*B(p.Add(a, v(u(c))+111)))
	if ao&4 == 0 {
		goto e
	}
	ap = *I(p.Add(a, u(c)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 116, 4)))
	ar = m.T0[aq].(func(*base.Module, i) i)(m, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 3 {
		goto e
	}
	*J(p.Add(a, v(u(b))+48)) = l
	at = *I(p.Add(a, u(c)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 228, 4)))
	*J(p.Add(a, v(u(b))+8)) = l
	av = m.T0[au].(func(*base.Module, i, i, i, i) i)(m, c, l1, b+8, l4)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		d = f
		goto b
	}
e:
	y = *I(p.Add(a, u(e)))
	if y != 0 {
		e = y
		goto h
	}
	goto c
n:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 144, 4)))
	ai = m.T0[ah].(func(*base.Module, i, i) i)(m, o, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	w = ak
	goto o
}
func Fn15128(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Y, a1, b, K, a2, L, a3, ah, a4, ai, o, aj, ak, al, am, a5 i
	var an, ao, ap, aq, ar, a6, a7, a8, a9, Z, c, d, as, ba, w, at i
	var au, x, bb, y, av, aw, z, bc, A, ax, ay, az, C, bd, aA, l i
	var e, f, be, N, aa, bf, aB, aC, aD, ab, ac, O, q, r, P, aE i
	var bg, aF, aG, aH, bh, D, aI, aJ, E, bi, F, aK, aL, G, bj, H i
	var aM, aN, aO, J, bk, aP, n, g, h, bl, Q, ad, bm, aQ, aR, aS i
	var ae, af, R, s, t, T, aT, bn, aU, aV, U, bo, bp, bq, br, bs i
	var bt, V, bu, bv, bw, bx, by, bz, aW, bA, bB, bC, bD, aX, bE, bF i
	var bG, bH, aY, ag, W, bI, X, bJ, aZ, bK, a0 i
	var bL, bM j
	_, _ = a3, bJ
	Y = 0
	a1 = m.G0
	b = a1 - 32
	m.G0 = b
	K = *I(p.Add(a, base.MemoryEA(m, 0, 17822328, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 12, 4)))
	L = *I(p.Add(a, v(u(K))+4))
	a3 = base.B2i32(L < Y)
	if L < Y {
		goto m
	}
	ah = L
n:
	if ah == 0 {
		goto o
	}
	a4 = *I(p.Add(a, v(u(K))+8))
	if L < Y {
		goto p
	}
	ai = K + 8
q:
	o = ai
r:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if aj != 0 {
		goto s
	}
	ak = 9359917
t:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(o+28)), 0, 4)))
	if al != 0 {
		goto u
	}
	am = 9359917
v:
	a5 = Fn9471(m, ak, am)
	a = m.M
	if a5 != 0 {
		goto c
	}
	an = *I(p.Add(a, k[18]))
	ao = *I(p.Add(a, u(l0)))
	if ao != 0 {
		goto w
	}
	ap = 9359917
x:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if aq != 0 {
		goto y
	}
	ar = 9359917
z:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 112, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 32, 4)))
	a8 = m.T0[a7].(func(*base.Module, i, i, i) i)(m, an, ap, ar)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto d
	}
	if a8 != 0 {
		goto c
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(o+24)), 0, 4)))
	if Z == 0 {
		goto c
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(o+32)), 0, 4)))
	d = Fn9478(m, c)
	a = m.M
	as = 0
	if c&3 == as {
		goto i
	}
	if d == 0 {
		goto i
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if ba != 95 {
		goto A
	}
	q = c
	r = d
e:
	P = q
	aE = r
B:
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	if bg != 95 {
		goto C
	}
	aG = P
D:
	if aG != 0 {
		goto E
	}
	aH = 0
	if c&3 == aH {
		goto j
	}
	if d == 0 {
		goto j
	}
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if bh != 37 {
		goto F
	}
	s = c
	t = d
f:
	T = s
	aT = t
G:
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	if bn != 37 {
		goto H
	}
	aV = T
I:
	if aV == 0 {
		goto J
	}
E:
	U = Fn9646(m, b+8, c)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = U
	Fn15112(m, b+24, l2, U, b+20)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto K
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 28, 4)))
	*I(p.Add(a, v(u(aX))+28)) = bE | Z
	bF = i(*S(p.Add(a, v(u(b))+19)))
	if -1 < bF {
		goto c
	}
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	bH = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, bG, bH&2147483647)
	a = m.M
c:
	aY = o + 36
	ag = 0
	W = *I(p.Add(a, k[19]))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 4)))
	X = *I(p.Add(a, v(u(W))+4))
	bJ = base.B2i32(X < ag)
	if X < ag {
		goto L
	}
	aZ = W + 8
M:
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 12, 4)))
	if X < ag {
		goto N
	}
	a0 = X
O:
	if aY != aZ+a0*36 {
		o = aY
		goto r
	}
o:
	m.G0 = b + 32
	return
m:
	ah = a2
	goto n
p:
	ai = a4
	goto q
s:
	ak = aj
	goto t
u:
	am = al
	goto v
w:
	ap = ao
	goto x
y:
	ar = aq
	goto z
d:
	return
J:
	V = Fn9646(m, b+8, c)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = V
	Fn15112(m, b+24, l1, V, b+20)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto P
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 28, 4)))
	*I(p.Add(a, v(u(aW))+28)) = bA | Z
	bB = i(*S(p.Add(a, v(u(b))+19)))
	if -1 < bB {
		goto c
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	bD = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, bC, bD&2147483647)
	a = m.M
	goto c
g:
	aG = 0
	goto D
a:
	if l == 0 {
		goto g
	}
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if be == 95 {
		ac = e
		O = f
		goto k
	}
	if u(f) < 4 {
		ac = e
		O = f
		goto k
	}
	N = e
	aa = f
Q:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	aB = bf ^ 1600085855
	aC = -2139062144
	if (16843008-aB|aB)&aC != aC {
		q = N
		r = aa
		goto e
	}
	aD = N + 4
	ab = aa + -4
	if 3 < u(ab) {
		N = aD
		aa = ab
		goto Q
	}
	ac = aD
	O = ab
k:
	if O == 0 {
		goto g
	}
	q = ac
	r = O
	goto e
i:
	l = base.B2i32(d != as)
	e = c
	f = d
	goto a
A:
	w = d + -1
	at = 0
	au = base.B2i32(w != at)
	x = c + 1
	if x&3 == at {
		l = au
		e = x
		f = w
		goto a
	}
	if w == 0 {
		l = au
		e = x
		f = w
		goto a
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if bb == 95 {
		q = x
		r = w
		goto e
	}
	y = d + -2
	av = 0
	aw = base.B2i32(y != av)
	z = c + 2
	if z&3 == av {
		l = aw
		e = z
		f = y
		goto a
	}
	if y == 0 {
		l = aw
		e = z
		f = y
		goto a
	}
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if bc == 95 {
		q = z
		r = y
		goto e
	}
	A = d + -3
	ax = 0
	ay = base.B2i32(A != ax)
	az = 3
	C = c + az
	if C&az == ax {
		l = ay
		e = C
		f = A
		goto a
	}
	if A == 0 {
		l = ay
		e = C
		f = A
		goto a
	}
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if bd == 95 {
		q = C
		r = A
		goto e
	}
	aA = d + -4
	l = base.B2i32(aA != 0)
	e = c + 4
	f = aA
	goto a
C:
	aF = aE + -1
	if aF != 0 {
		P = P + 1
		aE = aF
		goto B
	}
	goto g
h:
	aV = 0
	goto I
b:
	if n == 0 {
		goto h
	}
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if bl == 37 {
		af = g
		R = h
		goto l
	}
	if u(h) < 4 {
		af = g
		R = h
		goto l
	}
	Q = g
	ad = h
R:
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	aQ = bm ^ 623191333
	aR = -2139062144
	if (16843008-aQ|aQ)&aR != aR {
		s = Q
		t = ad
		goto f
	}
	aS = Q + 4
	ae = ad + -4
	if 3 < u(ae) {
		Q = aS
		ad = ae
		goto R
	}
	af = aS
	R = ae
l:
	if R == 0 {
		goto h
	}
	s = af
	t = R
	goto f
j:
	n = base.B2i32(d != aH)
	g = c
	h = d
	goto b
F:
	D = d + -1
	aI = 0
	aJ = base.B2i32(D != aI)
	E = c + 1
	if E&3 == aI {
		n = aJ
		g = E
		h = D
		goto b
	}
	if D == 0 {
		n = aJ
		g = E
		h = D
		goto b
	}
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if bi == 37 {
		s = E
		t = D
		goto f
	}
	F = d + -2
	aK = 0
	aL = base.B2i32(F != aK)
	G = c + 2
	if G&3 == aK {
		n = aL
		g = G
		h = F
		goto b
	}
	if F == 0 {
		n = aL
		g = G
		h = F
		goto b
	}
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	if bj == 37 {
		s = G
		t = F
		goto f
	}
	H = d + -3
	aM = 0
	aN = base.B2i32(H != aM)
	aO = 3
	J = c + aO
	if J&aO == aM {
		n = aN
		g = J
		h = H
		goto b
	}
	if H == 0 {
		n = aN
		g = J
		h = H
		goto b
	}
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))))
	if bk == 37 {
		s = J
		t = H
		goto f
	}
	aP = d + -4
	n = base.B2i32(aP != 0)
	g = c + 4
	h = aP
	goto b
H:
	aU = aT + -1
	if aU != 0 {
		T = T + 1
		aT = aU
		goto G
	}
	goto h
K:
	bq = i(m.ExcTag)
	bL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	br = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if -1 < br {
		goto S
	}
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	bt = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, bs, bt&2147483647)
	a = m.M
S:
	{
		m.ExcTag = u(bq)
		m.ExcVals[0] = v(bL)
		m.ExcPending = 1
	}
	goto d
P:
	bw = i(m.ExcTag)
	bM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bx = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if -1 < bx {
		goto T
	}
	by = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	bz = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, by, bz&2147483647)
	a = m.M
T:
	{
		m.ExcTag = u(bw)
		m.ExcVals[0] = v(bM)
		m.ExcPending = 1
	}
	goto d
L:
	aZ = bI
	goto M
N:
	a0 = bK
	goto O
}
func Fn15137(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var K, d, b, L, N, s, O, P, t, Q, R, T, U, c, V, W i
	var X, Y, Z, aa, ab, l, ac, w, ad, x, ae, af, ag, ah, ai, aj i
	var e, n, h, f, y, z, A, ak, al, am, an, C, D, ao, r, ap i
	var aq, ar, as, at, au, av, o, aw, E, ax, ay, az, aA, q, F, aB i
	var G, H, aC, aD, J, aE, g, aF, aG, k, aH, aI, aJ, aK, aL, aM i
	var aN, aO, aP i
	var aQ, aR j
	_, _, _, _ = T, Y, ac, ae
	K = m.G0
	d = K - 32
	m.G0 = d
	b = Fn9646(m, d+12, l5)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto f
	}
	if l7 == 0 {
		goto h
	}
	N = 0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 17709708, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if P < N {
		goto i
	}
	t = b
j:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 108, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 48, 4)))
	T = m.T0[R].(func(*base.Module, i, i) i)(m, s, t)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto e
	}
h:
	c = Fn9646(m, d, l4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto e
	}
	Fn7959(m, c, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn9478(m, l3)
	a = m.M
	Y = Fn7953(m, c, l3, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn7959(m, c, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	ac = base.B2i32(l < 0)
	if l < 0 {
		goto k
	}
	w = b
l:
	ad = *I(p.Add(a, v(u(b))+4))
	if l < 0 {
		goto m
	}
	x = l
n:
	ae = Fn7953(m, c, w, x)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn7959(m, c, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn15336(m, d+24, l0, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	aj = *I(p.Add(a, v(u(d))+24))
	e = 0
	n = aj
o:
	if n != ai {
		goto p
	}
	r = e
g:
	ap = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < ap {
		goto q
	}
	aq = *I(p.Add(a, u(c)))
	ar = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aq, ar&2147483647)
	a = m.M
q:
	as = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < as {
		goto r
	}
	at = *I(p.Add(a, u(b)))
	au = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, at, au&2147483647)
	a = m.M
r:
	m.G0 = d + 32
	return r
f:
	return 0
e:
	aM = i(m.ExcTag)
	aR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	aN = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < aN {
		goto s
	}
	aO = *I(p.Add(a, u(b)))
	aP = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, aO, aP&2147483647)
	a = m.M
s:
	{
		m.ExcTag = u(aM)
		m.ExcVals[0] = v(aR)
		m.ExcPending = 1
	}
	goto f
i:
	t = O
	goto j
a:
	aI = i(m.ExcTag)
	aQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	aJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < aJ {
		goto t
	}
	aK = *I(p.Add(a, u(c)))
	aL = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aK, aL&2147483647)
	a = m.M
t:
	{
		m.ExcTag = u(aI)
		m.ExcVals[0] = v(aQ)
		m.ExcPending = 1
	}
	goto e
k:
	w = ab
	goto l
m:
	x = ad
	goto n
b:
	aH = *I(p.Add(a, u(n)))
	e = k
	n = aH
	goto o
u:
	av = m.G0
	o = av - 16
	m.G0 = o
	if l2 == 0 {
		goto d
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if aw == 0 {
		goto d
	}
	E = Fn15750(m, l2, o+12)
	a = m.M
	if E == 0 {
		goto d
	}
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if ax != 0 {
		goto d
	}
	ay = *I(p.Add(a, v(u(f))+12))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	aA = *I(p.Add(a, v(u(f))+8))
	g = base.B2i32(ay&az == aA)
c:
	m.G0 = o + 16
	if g == 0 {
		k = e
		goto b
	}
	if e == 0 {
		goto v
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	if u(aG) <= u(aF) {
		k = e
		goto b
	}
v:
	k = h
	goto b
p:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	f = h + 4
	if l6 == 0 {
		goto u
	}
	if l1 == 0 {
		goto w
	}
	y = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z != 0 {
		goto x
	}
	A = 9359917
y:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 112, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 32, 4)))
	am = m.T0[al].(func(*base.Module, i, i, i) i)(m, y, l1, A)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		r = h
		goto g
	}
w:
	if l2 == 0 {
		k = e
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if C != 0 {
		goto z
	}
	D = 9359917
A:
	ao = Fn9471(m, l2, D)
	a = m.M
	if ao != 0 {
		k = e
		goto b
	}
	r = h
	goto g
x:
	A = z
	goto y
z:
	D = C
	goto A
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if q == 0 {
		g = 1
		goto c
	}
	if l1 == 0 {
		goto B
	}
	F = 0
	aB = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	G = Fn15753(m, aB, l1, q)
	a = m.M
	H = base.B2i32(G == F)
	if G == F {
		g = H
		goto c
	}
	if l2 == 0 {
		g = H
		goto c
	}
C:
	aC = Fn9478(m, l2)
	a = m.M
	aD = Fn9478(m, q)
	a = m.M
	J = 0
	aE = Fn52146(m, l2, aC, q, aD, J, 92, 95, 37)
	a = m.M
	g = base.B2i32(aE == J)
	goto c
B:
	if l2 != 0 {
		goto C
	}
	g = 0
	goto c
}
func Fn15206(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, b, aT, t, aU, am, aV, w, aW, an, aX, f, aY, g, ao, ap i
	var aq, x, ar, e, c, as, h, L, at, N, au, O, P, aZ, Q, av i
	var aw, y, ax, R, j, T, ay, U, az, V, W, a0, X, aA, d, k i
	var l, z, a1, A, a2, aB, a3, B, a4, aC, a5, n, a6, o, aD, aE i
	var aF, C, aG, aH, D, E, Y, Z, aa, aI, ab, aJ, ac, ad, a7, ae i
	var F, G, a8, H, a9, aK, ba, J, bb, aL, bc, q, bd, r, aM, aN i
	var aO, K, aP, aQ, af, aR, ag, ah, be, aS, ai, aj, ak, al i
	_, _, _, _, _, _ = aU, aW, a2, a4, a9, bb
	if l0 == l1 {
		ak = l0
		goto b
	}
	s = l0 + 40
	b = l2 + 24
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	aU = base.B2i32(t < 0)
	if t < 0 {
		goto g
	}
	am = s
h:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	aW = base.B2i32(w < 0)
	if w < 0 {
		goto i
	}
	an = b
j:
	aX = *I(p.Add(a, v(u(b))+4))
	if w < 0 {
		goto k
	}
	f = w
l:
	aY = *I(p.Add(a, v(u(s))+4))
	if t < 0 {
		goto m
	}
	g = t
n:
	if u(f) < u(g) {
		goto o
	}
	ao = g
p:
	ap = Fn9463(m, am, an, ao)
	a = m.M
	if ap != 0 {
		x = ap
		goto c
	}
	if g == f {
		x = 0
		goto c
	}
	if u(g) < u(f) {
		goto q
	}
	aq = 1
r:
	x = aq
c:
	ar = 0
	if -1 < base.I32_extend8_s(base.B2i32(ar < x)-base.B2i32(x < ar)) {
		ak = l0
		goto b
	}
	e = l0
	c = 1
s:
	if c < 0 {
		goto t
	}
	if c != 0 {
		goto u
	}
	as = 0
	d = e
	k = as
	l = as
a:
	if d == l1 {
		goto v
	}
	z = d + 40
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	a2 = base.B2i32(A < 0)
	if A < 0 {
		goto w
	}
	aB = z
x:
	a3 = *I(p.Add(a, u(b)))
	B = i(*S(p.Add(a, v(u(b))+11)))
	a4 = base.B2i32(B < 0)
	if B < 0 {
		goto y
	}
	aC = b
z:
	a5 = *I(p.Add(a, v(u(b))+4))
	if B < 0 {
		goto A
	}
	n = B
B:
	a6 = *I(p.Add(a, v(u(z))+4))
	if A < 0 {
		goto C
	}
	o = A
D:
	if u(n) < u(o) {
		goto E
	}
	aD = o
F:
	aE = Fn9463(m, aB, aC, aD)
	a = m.M
	if aE != 0 {
		C = aE
		goto d
	}
	if o == n {
		C = 0
		goto d
	}
	if u(o) < u(n) {
		goto G
	}
	aF = 1
H:
	C = aF
d:
	aG = 0
	if base.I32_extend8_s(base.B2i32(aG < C)-base.B2i32(C < aG)) < 0 {
		goto I
	}
v:
	aH = l - k + c
	switch aH {
	case 0:
		ak = e
		goto b
	case 1:
		al = d
		goto e
	default:
	}
	D = e
	E = aH
J:
	Y = i(u(E) >> 1)
	if u(E) < 2 {
		F = D
		goto K
	}
	Z = Y
	aa = D
L:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	if aI == 0 {
		goto M
	}
	ab = aI
N:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	if aJ != 0 {
		ab = aJ
		goto N
	}
	ae = ab
O:
	if 1 < Z {
		Z = Z + -1
		aa = ae
		goto L
	}
	F = ae
K:
	G = F + 40
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(G)), 11, 1))))
	a9 = base.B2i32(H < 0)
	if H < 0 {
		goto P
	}
	aK = G
Q:
	ba = *I(p.Add(a, u(b)))
	J = i(*S(p.Add(a, v(u(b))+11)))
	bb = base.B2i32(J < 0)
	if J < 0 {
		goto R
	}
	aL = b
S:
	bc = *I(p.Add(a, v(u(b))+4))
	if J < 0 {
		goto T
	}
	q = J
U:
	bd = *I(p.Add(a, v(u(G))+4))
	if H < 0 {
		goto V
	}
	r = H
W:
	if u(q) < u(r) {
		goto X
	}
	aM = r
Y:
	aN = Fn9463(m, aK, aL, aM)
	a = m.M
	if aN != 0 {
		K = aN
		goto f
	}
	if r == q {
		K = 0
		goto f
	}
	if u(r) < u(q) {
		goto Z
	}
	aO = 1
aa:
	K = aO
f:
	aP = 0
	if base.I32_extend8_s(base.B2i32(aP < K)-base.B2i32(K < aP)) <= -1 {
		goto ab
	}
	ai = D
	aj = Y
ac:
	if aj != 0 {
		D = ai
		E = aj
		goto J
	}
	al = ai
e:
	return al
b:
	al = ak
	goto e
g:
	am = aT
	goto h
i:
	an = aV
	goto j
k:
	f = aX
	goto l
m:
	g = aY
	goto n
o:
	ao = f
	goto p
q:
	aq = -1
	goto r
t:
	aw = 0
	y = aw - c
	ax = 1
	if ax < y {
		goto ad
	}
	R = ax
ae:
	j = e
	T = aw
af:
	if j == l1 {
		d = j
		k = y
		l = T
		goto a
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if ay == 0 {
		goto ag
	}
	U = ay
ah:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	if az != 0 {
		U = az
		goto ah
	}
	X = U
ai:
	aA = T + 1
	if aA != R {
		j = X
		T = aA
		goto af
	}
	d = X
	k = y
	l = R
	goto a
u:
	h = e
	L = 0
aj:
	if h != l1 {
		goto ak
	}
	d = h
	k = c
	l = L
	goto a
al:
	d = Q
	k = c
	l = c
	goto a
ak:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if at == 0 {
		goto am
	}
	N = at
an:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if au != 0 {
		N = au
		goto an
	}
	Q = N
ao:
	av = L + 1
	if av != c {
		h = Q
		L = av
		goto aj
	}
	goto al
am:
	O = h
ap:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if O != aZ {
		O = P
		goto ap
	}
	Q = P
	goto ao
ad:
	R = y
	goto ae
ag:
	V = j
aq:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	if V == a0 {
		V = W
		goto aq
	}
	X = W
	goto ai
I:
	e = d
	c = c << 1
	goto s
w:
	aB = a1
	goto x
y:
	aC = a3
	goto z
A:
	n = a5
	goto B
C:
	o = a6
	goto D
E:
	aD = n
	goto F
G:
	aF = -1
	goto H
M:
	ac = aa
ar:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	if ac != a7 {
		ac = ad
		goto ar
	}
	ae = ad
	goto O
ab:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	if aQ == 0 {
		goto as
	}
	af = aQ
at:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	if aR != 0 {
		af = aR
		goto at
	}
	aS = af
au:
	ai = aS
	aj = E + (Y ^ -1)
	goto ac
P:
	aK = a8
	goto Q
R:
	aL = ba
	goto S
T:
	q = bc
	goto U
V:
	r = bd
	goto W
X:
	aM = q
	goto Y
Z:
	aO = -1
	goto aa
as:
	ag = F
av:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	if ag != be {
		ag = ah
		goto av
	}
	aS = ah
	goto au
}
func Fn15662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var s, c, t, w, x, y, z, A, C, g, D, E, h, k, F, l i
	var G, H, J, n, K, L, N, O, P, Q, R, T, e, U, o, V i
	var q, W, X, f, Y, Z, r, aa, ab, ac, ad, ae, af, ag, ah, ai i
	var d, aj, ak, al, am i
	var an, ao j
	_ = U
	s = m.G0
	c = s - 48
	m.G0 = c
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))) = b(t)
	*I(p.Add(a, v(u(c))+36)) = 1
	w = m.G1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+384)), 0, 4)))
	*I(p.Add(a, v(u(c))+32)) = x
	y = Fn15792(m, c+32, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 23, 1))))
	if C < 0 {
		goto e
	}
	g = l1 + 12
f:
	D = *I(p.Add(a, u(l1)))
	E = i(*S(p.Add(a, v(u(l1))+11)))
	if E < 0 {
		goto g
	}
	h = l1
h:
	k = Fn15790(m, g, h, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if k != 0 {
		goto i
	}
	l = l4 ^ 1
	if l4 != 0 {
		d = l
		goto b
	}
	if l5 == 0 {
		d = l
		goto b
	}
	Fn15515(m, c+20, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, v(u(c))+20))
	J = i(*S(p.Add(a, v(u(c))+31)))
	if J < 0 {
		goto j
	}
	n = c + 20
k:
	*I(p.Add(a, u(c))) = n
	Fn52178(m, 3162, 0, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto l
	}
	ag = i(*S(p.Add(a, v(u(c))+31)))
	if -1 < ag {
		goto c
	}
	ah = *I(p.Add(a, v(u(c))+20))
	ai = *I(p.Add(a, v(u(c))+28))
	Fn9018(m, ah, ai&2147483647)
	a = m.M
c:
	d = 1
b:
	aj = i(*B(p.Add(a, v(u(c))+40)))
	if aj != 1 {
		goto m
	}
	*I(p.Add(a, v(u(c))+20)) = 9969724
	ak = *I(p.Add(a, v(u(c))+32))
	Fn15035(m, ak+776, c+20)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto n
	}
m:
	m.G0 = c + 48
	return d & 1
a:
	ab = i(m.ExcTag)
	ao = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))))
	if ac != 1 {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = 9969724
	ad = *I(p.Add(a, v(u(c))+32))
	Fn15035(m, ad+776, c+44)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto p
	}
o:
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(ao)
		m.ExcPending = 1
	}
d:
	return 0
e:
	g = A
	goto f
g:
	h = D
	goto h
i:
	Fn15661(m, c+20, c, k, l2, l3)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = i(*B(p.Add(a, v(u(c))+20)))
	if R == 1 {
		goto q
	}
	d = 0
	goto b
j:
	n = H
	goto k
l:
	L = i(m.ExcTag)
	an = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))))
	if -1 < N {
		goto r
	}
	O = *I(p.Add(a, v(u(c))+20))
	P = *I(p.Add(a, v(u(c))+28))
	Fn9018(m, O, P&2147483647)
	a = m.M
r:
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(an)
		m.ExcPending = 1
	}
	goto a
q:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	U = base.B2i32(e < 0)
	if e < 0 {
		goto s
	}
	o = l2
t:
	V = *I(p.Add(a, v(u(l2))+4))
	if e < 0 {
		goto u
	}
	q = e
v:
	Fn15659(m, c+20, l0, o, q)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = i(*B(p.Add(a, v(u(c))+20)))
	f = X ^ 1
	if l5 == 0 {
		d = f
		goto b
	}
	if f&1 == 0 {
		d = f
		goto b
	}
	Y = *I(p.Add(a, u(l2)))
	Z = i(*S(p.Add(a, v(u(l2))+11)))
	if Z < 0 {
		goto w
	}
	r = l2
x:
	*I(p.Add(a, v(u(c))+16)) = r
	Fn52178(m, 1227, 0, c+16)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto c
s:
	o = T
	goto t
u:
	q = V
	goto v
w:
	r = Y
	goto x
p:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn17299(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, q, c, r, s, t, f, w, x, y, g, h, z, A, C, D i
	var E, F, G, k, H, J, K, L, N, O, d, P, Q, R, T, U i
	var V, W, X, Y, l, Z, aa, n, ab, ac, ad, ae, af, ag, ah, ai i
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, e i
	var au, av j
	o = 0
	q = m.G0
	c = q - 64
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 63, 1))) = b(o)
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 110, 1))))
	if r != 1 {
		goto d
	}
	base.MemoryFill(m, c+24, i(0), i(36))
	s = m.G1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+384)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	g = l0 + 106
	h = Fn17300(m, t, w, x, 453591, y, g, c+63, c+24)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if h == 0 {
		goto e
	}
	A = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(A)
a:
	ak = i(*S(p.Add(a, v(u(c))+59)))
	if -1 < ak {
		goto f
	}
	al = *I(p.Add(a, v(u(c))+48))
	am = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, al, am&2147483647)
	a = m.M
f:
	an = i(*S(p.Add(a, v(u(c))+47)))
	if -1 < an {
		goto g
	}
	ao = *I(p.Add(a, v(u(c))+36))
	ap = *I(p.Add(a, v(u(c))+44))
	Fn9018(m, ao, ap&2147483647)
	a = m.M
g:
	aq = i(*S(p.Add(a, v(u(c))+35)))
	if -1 < aq {
		goto h
	}
	ar = *I(p.Add(a, v(u(c))+24))
	as = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, ar, as&2147483647)
	a = m.M
h:
	if h != 0 {
		e = 0
		goto c
	}
i:
	at = i(*B(p.Add(a, v(u(c))+63)))
	e = at
c:
	m.G0 = c + 64
	return e & 1
j:
	ah = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < ah {
		goto a
	}
	ai = *I(p.Add(a, v(u(c))+12))
	aj = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, ai, aj&2147483647)
	a = m.M
	goto a
d:
	l = 0
	Z = m.G1
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z+384)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	ae = Fn17300(m, aa, ab, ac, 453591, ad, l0+106, c+63, l)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto k
	}
	if ae == 0 {
		goto i
	}
	ag = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(ag)
	e = l
	goto c
b:
	O = i(m.ExcTag)
	av = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	d = c + 24
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 35, 1))))
	if -1 < P {
		goto l
	}
	Q = *I(p.Add(a, v(u(d))+24))
	R = *I(p.Add(a, v(u(d))+32))
	Fn9018(m, Q, R&2147483647)
	a = m.M
l:
	T = i(*S(p.Add(a, v(u(d))+23)))
	if -1 < T {
		goto m
	}
	U = *I(p.Add(a, v(u(d))+12))
	V = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, U, V&2147483647)
	a = m.M
m:
	W = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < W {
		goto n
	}
	X = *I(p.Add(a, u(d)))
	Y = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, X, Y&2147483647)
	a = m.M
n:
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(av)
		m.ExcPending = 1
	}
k:
	return 0
e:
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if C != 0 {
		goto a
	}
	D = i(*B(p.Add(a, v(u(c))+63)))
	if D&1 != 0 {
		goto a
	}
	Fn17615(m, c+12, c+24)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = *I(p.Add(a, v(u(c))+12))
	G = i(*S(p.Add(a, v(u(c))+23)))
	if G < 0 {
		goto o
	}
	k = c + 12
p:
	*I(p.Add(a, u(c))) = k
	Fn52178(m, 3934, 0, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto q
	}
	goto j
o:
	k = F
	goto p
q:
	J = i(m.ExcTag)
	au = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))))
	if -1 < K {
		goto r
	}
	L = *I(p.Add(a, v(u(c))+12))
	N = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, L, N&2147483647)
	a = m.M
r:
	{
		m.ExcTag = u(J)
		m.ExcVals[0] = v(au)
		m.ExcPending = 1
	}
	goto b
}
func Fn17316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, c, z, A, C, h, l, D, E, f, F, n, G, H, J, o i
	var K, L, N, O, P, q, r, Q, R, S, T, U, V, W, X, Y i
	var Z, aa, ab, s, ac, ad, ae, t, af, e, ag, w, ah, d, ai, x i
	var aj, g i
	var ak, al, am j
	y = m.G0
	c = y - 80
	m.G0 = c
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 188, 4)))
	ak = m.T0[A].(func(*base.Module, i) j)(m, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto d
	}
	if ak&-2305843009213693953 != 0 {
		goto h
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if h != 4 {
		g = h
		goto e
	}
h:
	l = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))) = b(l)
	*I(p.Add(a, v(u(c))+28)) = 16
	*I(p.Add(a, v(u(c))+24)) = 15060140
	*I(p.Add(a, v(u(c))+20)) = l
	*I(p.Add(a, v(u(c))+16)) = c + 33
	D = *I(p.Add(a, u(l1)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 144, 4)))
	f = m.T0[E].(func(*base.Module, i, i) i)(m, l1, c+16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto f
	}
	n = 3
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 72, 4)))
	if H == n {
		d = n
		goto b
	}
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 106, 1))))
	if J != 0 {
		d = 2
		goto b
	}
	o = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 1))) = b(o)
	*I(p.Add(a, v(u(c))+68)) = 4
	*I(p.Add(a, v(u(c))+64)) = 15060140
	*I(p.Add(a, v(u(c))+60)) = o
	*I(p.Add(a, v(u(c))+56)) = c + 73
	K = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	O = Fn28755(m, c+56, K, L, N, 16044356, c+52)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	q = 3
	if O != 0 {
		e = q
		goto c
	}
	r = Fn11009(m, c+56)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, base.MemoryEA(m, 112, 16044476, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 32, 4)))
	T = m.T0[S].(func(*base.Module, i, i, i) i)(m, 16044476, r, 309988)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto i
	}
	e = 1
c:
	ag = i(*B(p.Add(a, v(u(c))+72)))
	if ag != 1 {
		d = e
		goto b
	}
	w = 0
	*I(p.Add(a, v(u(c))+68)) = w
	*B(p.Add(a, v(u(c))+72)) = b(w)
	ah = *I(p.Add(a, v(u(c))+56))
	Fn9058(m, ah)
	a = m.M
	d = e
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = d
	ai = i(*B(p.Add(a, v(u(c))+32)))
	if ai != 1 {
		g = d
		goto e
	}
	x = 0
	*I(p.Add(a, v(u(c))+28)) = x
	*B(p.Add(a, v(u(c))+32)) = b(x)
	aj = *I(p.Add(a, v(u(c))+16))
	Fn9058(m, aj)
	a = m.M
	g = d
e:
	m.G0 = c + 80
	return g
d:
	return 0
f:
	ad = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))))
	if ae != 1 {
		goto j
	}
	t = 0
	*I(p.Add(a, v(u(c))+28)) = t
	*B(p.Add(a, v(u(c))+32)) = b(t)
	af = *I(p.Add(a, v(u(c))+16))
	Fn9058(m, af)
	a = m.M
j:
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
	goto d
g:
	e = q
	goto c
a:
	aa = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 1))))
	if ab != 1 {
		goto k
	}
	s = 0
	*I(p.Add(a, v(u(c))+68)) = s
	*B(p.Add(a, v(u(c))+72)) = b(s)
	ac = *I(p.Add(a, v(u(c))+56))
	Fn9058(m, ac)
	a = m.M
k:
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
	goto f
i:
	V = *I(p.Add(a, k[20]))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 32, 4)))
	X = m.T0[W].(func(*base.Module, i, i, i) i)(m, 16044476, r, 394097)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		e = 0
		goto c
	}
	*I(p.Add(a, u(c))) = l3
	Fn52178(m, 3154, 0, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn18093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32 {
	a := m.M
	var Z, c, aa, f, ab, t, ac, ad, ae, af, ag, ah, w, x, ai, aj i
	var ak, y, z, al, d, am, A, an, C, ao, D, ap, E, F, aq, ar i
	var G, K, L, g, as, N, at, k, au, av, aw, O, ax, ay, az, l i
	var aA, aB, aC, P, e i
	var n, aD, Q, R, T, aE, U, V, W, aF, aG, o, q, aH, aI, X j
	var Y, r, s, aJ j
	Z = m.G0
	c = Z - 32
	m.G0 = c
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4)))
	if aa == 0 {
		goto d
	}
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 8))) = n
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 8)))
	if aD == n {
		goto d
	}
	Q = n
	f = 0
h:
	ab = *I(p.Add(a, v(u(l0))+224))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(ab+f+4)), 0, 4)))
	if t == 0 {
		goto e
	}
	ac = Fn18095(m, t, l2, l3)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if ac == 0 {
		goto e
	}
	ae = *I(p.Add(a, v(u(l1))+64))
	R = *J(p.Add(a, v(u(l1))+72))
	af = *I(p.Add(a, v(u(l0))+224))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af+f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ae+base.I32_wrap_i64(R)<<2)), 0, 4))) = ag
	*J(p.Add(a, v(u(l1))+72)) = R + 1
	ah = *I(p.Add(a, v(u(l0))+104))
	*I(p.Add(a, v(u(l1))+16)) = ah
e:
	T = Q + 1
	aE = *J(p.Add(a, v(u(l0))+232))
	if v(T) < v(aE) {
		Q = T
		f = f + 8
		goto h
	}
d:
	U = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = U
	w = c + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = U
	if l2 != 0 {
		goto i
	}
	x = 10036784
j:
	*I(p.Add(a, u(w))) = x
	V = 0
	*J(p.Add(a, v(u(c))+8)) = V
	*J(p.Add(a, u(c))) = l3 & 4294967295
	ai = 1029
	*H(p.Add(a, v(u(c))+22)) = h(ai)
	W = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 8)))
	if W == V {
		goto f
	}
	aj = *I(p.Add(a, v(u(c))+16))
	ak = i(*B(p.Add(a, v(u(c))+23)))
	y = ak & 16
	if y != 0 {
		goto k
	}
	z = aj
l:
	aF = j(*S(p.Add(a, v(u(c))+21)))
	aG = *J(p.Add(a, u(c)))
	if y != 0 {
		goto m
	}
	o = aG
n:
	al = *I(p.Add(a, v(u(l0))+216))
	d = al
	q = 0
o:
	aH = j(*S(p.Add(a, base.MemoryEA(m, v(u(d+21)), 0, 1))))
	aI = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	am = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+22)), 0, 2))))
	A = am & 4096
	if A != 0 {
		goto p
	}
	X = aI
q:
	if X != o {
		goto g
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 4)))
	if A != 0 {
		goto r
	}
	C = an
s:
	ao = Fn9463(m, C, z, base.I32_wrap_i64(o))
	a = m.M
	if ao != 0 {
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = q
	D = 1
t:
	if D == 0 {
		goto u
	}
	ap = *I(p.Add(a, v(u(l0))+216))
	E = *I(p.Add(a, v(u(c))+24))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(ap+E*48)), 24, 4)))
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 8)))
	if r == 0 {
		G = F
		goto v
	}
	aq = *I(p.Add(a, v(u(l1))+64))
	*I(p.Add(a, base.MemoryEA(m, v(u(aq+base.I32_wrap_i64(r)<<2)), 0, 4))) = F
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 4))) = 1
	*J(p.Add(a, v(u(l1))+72)) = r + 1
	ar = *I(p.Add(a, v(u(l0))+104))
	G = ar
v:
	*I(p.Add(a, v(u(l1))+16)) = G
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	if K == 0 {
		goto c
	}
	L = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(K+E)), 0, 1))) = b(L)
	e = L
a:
	m.G0 = c + 32
	return e
b:
	return 0
i:
	x = l2
	goto j
c:
	e = 1
	goto a
u:
	g = *I(p.Add(a, v(u(l0))+220))
	if g == 0 {
		goto w
	}
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 8)))
	if s == 0 {
		goto x
	}
	as = *I(p.Add(a, v(u(l1))+64))
	N = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(as+base.I32_wrap_i64(s)<<(uint(N)%32))), 0, 4))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 4))) = N
	*J(p.Add(a, v(u(l1))+72)) = s + 1
	at = *I(p.Add(a, v(u(l0))+104))
	*I(p.Add(a, v(u(l1))+16)) = at
	goto c
f:
	D = 0
	goto t
k:
	z = c
	goto l
m:
	o = 21 - aF
	goto n
g:
	Y = q + 1
	if W != Y {
		d = d + 48
		q = Y
		goto o
	}
	goto f
p:
	X = 21 - aH
	goto q
r:
	C = d
	goto s
w:
	k = 1
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 1))))
	if au != k {
		goto y
	}
	av = *I(p.Add(a, v(u(l0))+104))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = av
	e = k
	goto a
x:
	*I(p.Add(a, v(u(l1))+16)) = g
	goto c
y:
	aJ = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 8)))
	if aJ != 0 {
		e = k
		goto a
	}
	aw = *I(p.Add(a, v(u(l0))+104))
	*I(p.Add(a, v(u(l1))+16)) = aw
	O = *I(p.Add(a, v(u(l1))+4))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 96, 4)))
	m.T0[ay].(func(*base.Module, i, i, j))(m, O, l2, l3)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l1))+24)) = 16
	l = Fn17676(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	aC = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 22, 2))))
	if aC&4096 != 0 {
		goto z
	}
	P = aB
A:
	*I(p.Add(a, v(u(l1))+20)) = P
	e = 0
	goto a
z:
	P = l
	goto A
}
func Fn19416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, d, X, t, w, x, y, Y, Z, c, aa, z, ab, ac, A, C i
	var ad, ae, af, D, l, ag, ah, n, ai, E, o, aj, ak, F, al, am i
	var q, G, r, K, L, an, N, ao, k, O, ap, aq, ar, P, s, as i
	var at, au, Q, R, av, aw, g i
	var e, ax, ay, S, T, f, az, aA, U, V j
	W = m.G0
	d = W - 32
	m.G0 = d
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	w = *I(p.Add(a, v(u(l3))+24))
	if t == w {
		goto b
	}
	x = t - w
	if u(x) < 3 {
		goto d
	}
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = X
	y = 0
	Fn52178(m, 1582, y, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	g = y
a:
	m.G0 = d + 32
	return g
d:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 160, Z, 9685386)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	if x != 1 {
		goto e
	}
	if c == 0 {
		g = c
		goto a
	}
	z = d + 24
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = e
	ab = *I(p.Add(a, v(u(l3))+20))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	A = 2
	C = *I(p.Add(a, v(u(l3))+24))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ab+ac<<(uint(A)%32)+i(u(C)>>6)&67108860)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad+C&255<<(uint(A)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = ax
	af = 12
	ay = *J(p.Add(a, u(z)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+af)), 0, 8))) = ay
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	D = 15060140
	*I(p.Add(a, v(u(c))+44)) = D
	l = 0
	*B(p.Add(a, v(u(c))+40)) = b(l)
	*I(p.Add(a, v(u(c))+36)) = l
	*I(p.Add(a, v(u(c))+32)) = D
	*I(p.Add(a, v(u(c))+28)) = l
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	ag = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(ag)
	ah = 256
	*H(p.Add(a, v(u(c))+96)) = h(ah)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	n = 1
	*B(p.Add(a, v(u(c))+76)) = b(n)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(n)
	*J(p.Add(a, v(u(c))+56)) = e
	ai = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if ai&4096 != 0 {
		goto f
	}
	E = 3
g:
	*I(p.Add(a, v(u(c))+52)) = E
	S = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = S
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = S
	T = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = T
	o = 1
	*I(p.Add(a, v(u(c))+136)) = o
	*B(p.Add(a, v(u(c))+132)) = b(o)
	*I(p.Add(a, v(u(c))+128)) = o
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+120)) = ae
	aj = 31
	*B(p.Add(a, v(u(c))+104)) = b(aj)
	ak = 5
	*B(p.Add(a, v(u(c))+98)) = b(ak)
	*I(p.Add(a, v(u(c))+80)) = 23
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, u(c))) = 9849376
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = T
	g = c
	goto a
c:
	return 0
e:
	if c == 0 {
		g = c
		goto a
	}
	F = d + 24
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	al = *I(p.Add(a, v(u(l3))+20))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	q = 2
	G = al + am<<(uint(q)%32)
	r = *I(p.Add(a, v(u(l3))+24))
	K = 6
	L = 67108860
	an = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(r)>>(uint(K)%32))&L)), 0, 4)))
	N = 255
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an+r&N<<(uint(q)%32))), 0, 4)))
	k = 1
	O = r + k
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(O)>>(uint(K)%32))&L)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap+O&N<<(uint(q)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	az = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = az
	ar = 12
	aA = *J(p.Add(a, u(F)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+ar)), 0, 8))) = aA
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	P = 15060140
	*I(p.Add(a, v(u(c))+44)) = P
	s = 0
	*B(p.Add(a, v(u(c))+40)) = b(s)
	*I(p.Add(a, v(u(c))+36)) = s
	*I(p.Add(a, v(u(c))+32)) = P
	*I(p.Add(a, v(u(c))+28)) = s
	*J(p.Add(a, v(u(c))+20)) = f
	*I(p.Add(a, u(c))) = 9948048
	as = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(as)
	at = 256
	*H(p.Add(a, v(u(c))+96)) = h(at)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = f
	*B(p.Add(a, v(u(c))+76)) = b(k)
	*J(p.Add(a, v(u(c))+68)) = f
	*B(p.Add(a, v(u(c))+64)) = b(k)
	*J(p.Add(a, v(u(c))+56)) = f
	au = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if au&4096 != 0 {
		goto h
	}
	Q = 3
i:
	*I(p.Add(a, v(u(c))+52)) = Q
	U = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = U
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = U
	V = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = V
	R = 1
	*I(p.Add(a, v(u(c))+136)) = R
	*B(p.Add(a, v(u(c))+132)) = b(R)
	*I(p.Add(a, v(u(c))+128)) = 2
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+124)) = aq
	*I(p.Add(a, v(u(c))+120)) = ao
	av = 31
	*B(p.Add(a, v(u(c))+104)) = b(av)
	aw = 5
	*B(p.Add(a, v(u(c))+98)) = b(aw)
	*I(p.Add(a, v(u(c))+80)) = 23
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, u(c))) = 9849376
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = V
	g = c
	goto a
f:
	E = n
	goto g
h:
	Q = k
	goto i
}
func Fn19423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, d, Z, A, C, D, E, aa, ab, c, ac, F, ad, ae, G, K i
	var af, ag, ah, L, n, ai, aj, o, ak, N, k, q, O, al, am, r i
	var P, s, Q, R, an, S, ao, l, T, ap, aq, ar, U, t, as, at i
	var au, V, w, x, g i
	var e, av, aw, W, y, f, ax, ay, X, z j
	Y = m.G0
	d = Y - 32
	m.G0 = d
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	C = *I(p.Add(a, v(u(l3))+24))
	if A == C {
		goto b
	}
	D = A - C
	if u(D) < 3 {
		goto d
	}
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = Z
	E = 0
	Fn52178(m, 1582, E, d)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	g = E
a:
	m.G0 = d + 32
	return g
d:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 224, ab, 9685386)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	if D != 1 {
		goto e
	}
	if c == 0 {
		g = c
		goto a
	}
	F = d + 24
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = e
	ad = *I(p.Add(a, v(u(l3))+20))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	G = 2
	K = *I(p.Add(a, v(u(l3))+24))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ad+ae<<(uint(G)%32)+i(u(K)>>6)&67108860)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af+K&255<<(uint(G)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	av = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = av
	ah = 12
	aw = *J(p.Add(a, u(F)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+ah)), 0, 8))) = aw
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	L = 15060140
	*I(p.Add(a, v(u(c))+44)) = L
	n = 0
	*B(p.Add(a, v(u(c))+40)) = b(n)
	*I(p.Add(a, v(u(c))+36)) = n
	*I(p.Add(a, v(u(c))+32)) = L
	*I(p.Add(a, v(u(c))+28)) = n
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	ai = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(ai)
	aj = 256
	*H(p.Add(a, v(u(c))+96)) = h(aj)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	o = 1
	*B(p.Add(a, v(u(c))+76)) = b(o)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(o)
	*J(p.Add(a, v(u(c))+56)) = e
	ak = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if ak&4096 != 0 {
		goto f
	}
	N = 3
g:
	*I(p.Add(a, v(u(c))+52)) = N
	W = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = W
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = W
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = y
	k = 1
	*I(p.Add(a, v(u(c))+136)) = k
	*B(p.Add(a, v(u(c))+132)) = b(k)
	*I(p.Add(a, v(u(c))+128)) = k
	q = 0
	*I(p.Add(a, v(u(c))+112)) = q
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))) = b(q)
	*I(p.Add(a, v(u(c))+172)) = q
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = y
	*I(p.Add(a, v(u(c))+120)) = ag
	*I(p.Add(a, v(u(c))+52)) = k
	*I(p.Add(a, u(c))) = 10073288
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = y
	g = c
	goto a
c:
	return 0
e:
	if c == 0 {
		g = c
		goto a
	}
	O = d + 24
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	al = *I(p.Add(a, v(u(l3))+20))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	r = 2
	P = al + am<<(uint(r)%32)
	s = *I(p.Add(a, v(u(l3))+24))
	Q = 6
	R = 67108860
	an = *I(p.Add(a, base.MemoryEA(m, v(u(P+i(u(s)>>(uint(Q)%32))&R)), 0, 4)))
	S = 255
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an+s&S<<(uint(r)%32))), 0, 4)))
	l = 1
	T = s + l
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(P+i(u(T)>>(uint(Q)%32))&R)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap+T&S<<(uint(r)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = ax
	ar = 12
	ay = *J(p.Add(a, u(O)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+ar)), 0, 8))) = ay
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	U = 15060140
	*I(p.Add(a, v(u(c))+44)) = U
	t = 0
	*B(p.Add(a, v(u(c))+40)) = b(t)
	*I(p.Add(a, v(u(c))+36)) = t
	*I(p.Add(a, v(u(c))+32)) = U
	*I(p.Add(a, v(u(c))+28)) = t
	*J(p.Add(a, v(u(c))+20)) = f
	*I(p.Add(a, u(c))) = 9948048
	as = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(as)
	at = 256
	*H(p.Add(a, v(u(c))+96)) = h(at)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = f
	*B(p.Add(a, v(u(c))+76)) = b(l)
	*J(p.Add(a, v(u(c))+68)) = f
	*B(p.Add(a, v(u(c))+64)) = b(l)
	*J(p.Add(a, v(u(c))+56)) = f
	au = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if au&4096 != 0 {
		goto h
	}
	V = 3
i:
	*I(p.Add(a, v(u(c))+52)) = V
	X = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = X
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = X
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = z
	w = 1
	*I(p.Add(a, v(u(c))+136)) = w
	*B(p.Add(a, v(u(c))+132)) = b(w)
	*I(p.Add(a, v(u(c))+128)) = 2
	x = 0
	*I(p.Add(a, v(u(c))+112)) = x
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))) = b(x)
	*I(p.Add(a, v(u(c))+172)) = x
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = z
	*I(p.Add(a, v(u(c))+124)) = aq
	*I(p.Add(a, v(u(c))+120)) = ao
	*I(p.Add(a, v(u(c))+52)) = w
	*I(p.Add(a, u(c))) = 10073288
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = z
	g = c
	goto a
f:
	N = o
	goto g
h:
	V = l
	goto i
}
func Fn19627(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, d, X, t, w, x, y, Y, Z, c, aa, z, ab, ac, A, C i
	var ad, ae, af, D, l, ag, ah, n, ai, E, o, aj, ak, F, al, am i
	var q, G, r, K, L, an, N, ao, k, O, ap, aq, ar, P, s, as i
	var at, au, Q, R, av, aw, g i
	var e, ax, ay, S, T, f, az, aA, U, V j
	W = m.G0
	d = W - 32
	m.G0 = d
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	w = *I(p.Add(a, v(u(l3))+24))
	if t == w {
		goto b
	}
	x = t - w
	if u(x) < 3 {
		goto d
	}
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = X
	y = 0
	Fn52178(m, 1582, y, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	g = y
a:
	m.G0 = d + 32
	return g
d:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 160, Z, 9685386)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	if x != 1 {
		goto e
	}
	if c == 0 {
		g = c
		goto a
	}
	z = d + 24
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = e
	ab = *I(p.Add(a, v(u(l3))+20))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	A = 2
	C = *I(p.Add(a, v(u(l3))+24))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ab+ac<<(uint(A)%32)+i(u(C)>>6)&67108860)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad+C&255<<(uint(A)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = ax
	af = 12
	ay = *J(p.Add(a, u(z)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+af)), 0, 8))) = ay
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	D = 15060140
	*I(p.Add(a, v(u(c))+44)) = D
	l = 0
	*B(p.Add(a, v(u(c))+40)) = b(l)
	*I(p.Add(a, v(u(c))+36)) = l
	*I(p.Add(a, v(u(c))+32)) = D
	*I(p.Add(a, v(u(c))+28)) = l
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	ag = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(ag)
	ah = 256
	*H(p.Add(a, v(u(c))+96)) = h(ah)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	n = 1
	*B(p.Add(a, v(u(c))+76)) = b(n)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(n)
	*J(p.Add(a, v(u(c))+56)) = e
	ai = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if ai&4096 != 0 {
		goto f
	}
	E = 3
g:
	*I(p.Add(a, v(u(c))+52)) = E
	S = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = S
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = S
	T = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = T
	o = 1
	*I(p.Add(a, v(u(c))+136)) = o
	*B(p.Add(a, v(u(c))+132)) = b(o)
	*I(p.Add(a, v(u(c))+128)) = o
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+120)) = ae
	aj = 31
	*B(p.Add(a, v(u(c))+104)) = b(aj)
	ak = 5
	*B(p.Add(a, v(u(c))+98)) = b(ak)
	*I(p.Add(a, v(u(c))+80)) = 23
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, u(c))) = 9843980
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = T
	g = c
	goto a
c:
	return 0
e:
	if c == 0 {
		g = c
		goto a
	}
	F = d + 24
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	al = *I(p.Add(a, v(u(l3))+20))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	q = 2
	G = al + am<<(uint(q)%32)
	r = *I(p.Add(a, v(u(l3))+24))
	K = 6
	L = 67108860
	an = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(r)>>(uint(K)%32))&L)), 0, 4)))
	N = 255
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an+r&N<<(uint(q)%32))), 0, 4)))
	k = 1
	O = r + k
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(O)>>(uint(K)%32))&L)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap+O&N<<(uint(q)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	az = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = az
	ar = 12
	aA = *J(p.Add(a, u(F)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+ar)), 0, 8))) = aA
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	P = 15060140
	*I(p.Add(a, v(u(c))+44)) = P
	s = 0
	*B(p.Add(a, v(u(c))+40)) = b(s)
	*I(p.Add(a, v(u(c))+36)) = s
	*I(p.Add(a, v(u(c))+32)) = P
	*I(p.Add(a, v(u(c))+28)) = s
	*J(p.Add(a, v(u(c))+20)) = f
	*I(p.Add(a, u(c))) = 9948048
	as = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(as)
	at = 256
	*H(p.Add(a, v(u(c))+96)) = h(at)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = f
	*B(p.Add(a, v(u(c))+76)) = b(k)
	*J(p.Add(a, v(u(c))+68)) = f
	*B(p.Add(a, v(u(c))+64)) = b(k)
	*J(p.Add(a, v(u(c))+56)) = f
	au = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if au&4096 != 0 {
		goto h
	}
	Q = 3
i:
	*I(p.Add(a, v(u(c))+52)) = Q
	U = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = U
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = U
	V = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = V
	R = 1
	*I(p.Add(a, v(u(c))+136)) = R
	*B(p.Add(a, v(u(c))+132)) = b(R)
	*I(p.Add(a, v(u(c))+128)) = 2
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+124)) = aq
	*I(p.Add(a, v(u(c))+120)) = ao
	av = 31
	*B(p.Add(a, v(u(c))+104)) = b(av)
	aw = 5
	*B(p.Add(a, v(u(c))+98)) = b(aw)
	*I(p.Add(a, v(u(c))+80)) = 23
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, u(c))) = 9843980
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = V
	g = c
	goto a
f:
	E = n
	goto g
h:
	Q = k
	goto i
}
func Fn19763(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, d, Z, A, C, D, E, aa, ab, c, ac, F, ad, ae, G, K i
	var af, ag, ah, L, n, ai, aj, o, ak, N, k, q, O, al, am, r i
	var P, s, Q, R, an, S, ao, l, T, ap, aq, ar, U, t, as, at i
	var au, V, w, x, g i
	var e, av, aw, W, y, f, ax, ay, X, z j
	Y = m.G0
	d = Y - 32
	m.G0 = d
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	C = *I(p.Add(a, v(u(l3))+24))
	if A == C {
		goto b
	}
	D = A - C
	if u(D) < 3 {
		goto d
	}
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = Z
	E = 0
	Fn52178(m, 1582, E, d)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	g = E
a:
	m.G0 = d + 32
	return g
d:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 184, ab, 9685386)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	if D != 1 {
		goto e
	}
	if c == 0 {
		g = c
		goto a
	}
	F = d + 24
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = e
	ad = *I(p.Add(a, v(u(l3))+20))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	G = 2
	K = *I(p.Add(a, v(u(l3))+24))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ad+ae<<(uint(G)%32)+i(u(K)>>6)&67108860)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af+K&255<<(uint(G)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	av = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = av
	ah = 12
	aw = *J(p.Add(a, u(F)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+ah)), 0, 8))) = aw
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	L = 15060140
	*I(p.Add(a, v(u(c))+44)) = L
	n = 0
	*B(p.Add(a, v(u(c))+40)) = b(n)
	*I(p.Add(a, v(u(c))+36)) = n
	*I(p.Add(a, v(u(c))+32)) = L
	*I(p.Add(a, v(u(c))+28)) = n
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	ai = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(ai)
	aj = 256
	*H(p.Add(a, v(u(c))+96)) = h(aj)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	o = 1
	*B(p.Add(a, v(u(c))+76)) = b(o)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(o)
	*J(p.Add(a, v(u(c))+56)) = e
	ak = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if ak&4096 != 0 {
		goto f
	}
	N = 3
g:
	*I(p.Add(a, v(u(c))+52)) = N
	W = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = W
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = W
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = y
	k = 1
	*I(p.Add(a, v(u(c))+136)) = k
	*B(p.Add(a, v(u(c))+132)) = b(k)
	*I(p.Add(a, v(u(c))+128)) = k
	q = 0
	*I(p.Add(a, v(u(c))+112)) = q
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))) = b(q)
	*I(p.Add(a, v(u(c))+172)) = q
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = y
	*I(p.Add(a, v(u(c))+120)) = ag
	*I(p.Add(a, v(u(c))+52)) = k
	*I(p.Add(a, u(c))) = 10847788
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = y
	g = c
	goto a
c:
	return 0
e:
	if c == 0 {
		g = c
		goto a
	}
	O = d + 24
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	al = *I(p.Add(a, v(u(l3))+20))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	r = 2
	P = al + am<<(uint(r)%32)
	s = *I(p.Add(a, v(u(l3))+24))
	Q = 6
	R = 67108860
	an = *I(p.Add(a, base.MemoryEA(m, v(u(P+i(u(s)>>(uint(Q)%32))&R)), 0, 4)))
	S = 255
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an+s&S<<(uint(r)%32))), 0, 4)))
	l = 1
	T = s + l
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(P+i(u(T)>>(uint(Q)%32))&R)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap+T&S<<(uint(r)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = ax
	ar = 12
	ay = *J(p.Add(a, u(O)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+ar)), 0, 8))) = ay
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	U = 15060140
	*I(p.Add(a, v(u(c))+44)) = U
	t = 0
	*B(p.Add(a, v(u(c))+40)) = b(t)
	*I(p.Add(a, v(u(c))+36)) = t
	*I(p.Add(a, v(u(c))+32)) = U
	*I(p.Add(a, v(u(c))+28)) = t
	*J(p.Add(a, v(u(c))+20)) = f
	*I(p.Add(a, u(c))) = 9948048
	as = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(as)
	at = 256
	*H(p.Add(a, v(u(c))+96)) = h(at)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = f
	*B(p.Add(a, v(u(c))+76)) = b(l)
	*J(p.Add(a, v(u(c))+68)) = f
	*B(p.Add(a, v(u(c))+64)) = b(l)
	*J(p.Add(a, v(u(c))+56)) = f
	au = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if au&4096 != 0 {
		goto h
	}
	V = 3
i:
	*I(p.Add(a, v(u(c))+52)) = V
	X = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = X
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = X
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = z
	w = 1
	*I(p.Add(a, v(u(c))+136)) = w
	*B(p.Add(a, v(u(c))+132)) = b(w)
	*I(p.Add(a, v(u(c))+128)) = 2
	x = 0
	*I(p.Add(a, v(u(c))+112)) = x
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))) = b(x)
	*I(p.Add(a, v(u(c))+172)) = x
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = z
	*I(p.Add(a, v(u(c))+124)) = aq
	*I(p.Add(a, v(u(c))+120)) = ao
	*I(p.Add(a, v(u(c))+52)) = w
	*I(p.Add(a, u(c))) = 10847788
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = z
	g = c
	goto a
f:
	N = o
	goto g
h:
	V = l
	goto i
}
func Fn20452(m *base.Module, l0 int32) {
	a := m.M
	var K, L, b, N, z, O, P, c, Q, R, g, A, S, h, C, d i
	var D, l, T, U, V, E, e, W, n, o, X, Y, q, F, f, G i
	var r, H, s, Z, t, w, aa, x, y, ab, ac, ad, ae, af, ag, ah i
	var ai, aj, ak, al, am j
	_, _, _, _ = K, ab, ae, ag
	K = 0
	L = m.G0
	b = L - 64
	m.G0 = b
	ai = *J(p.Add(a, base.MemoryEA(m, 0, 10212360, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8))) = ai
	aj = *J(p.Add(a, k[21]))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = aj
	ak = *J(p.Add(a, k[22]))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = ak
	al = *J(p.Add(a, k[23]))
	*J(p.Add(a, v(u(b))+32)) = al
	Fn2549(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	if z == 0 {
		goto b
	}
	O = Fn28621(m, z, b+32, 31)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto b
	}
	c = Fn9626(m, b+16)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = 0
	A = Fn64572(m, R, 65536, g, g)
	a = m.M
	if A == g {
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = 1
g:
	S = *I(p.Add(a, u(c)))
	h = 0
	C = Fn64572(m, S, 2, h, h)
	a = m.M
	if C == h {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 13106
h:
	d = 39
i:
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[24]))), 0, 1))))
	if D == 47 {
		goto d
	}
	if D == 92 {
		goto d
	}
	d = d + -1
	goto i
a:
	return
b:
	m.G0 = b + 64
	return
d:
	l = 0
	if (d+-3)&-9 != 20 {
		e = l
		goto c
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[25]))), 0, 1))))
	if T != 112 {
		e = l
		goto c
	}
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[26]))), 0, 1))))
	if U != 108 {
		e = l
		goto c
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[27]))), 0, 1))))
	if V == 95 {
		goto j
	}
	E = 0
k:
	e = E
c:
	if e == 0 {
		goto e
	}
	W = *I(p.Add(a, u(c)))
	n = 0
	o = Fn64572(m, W, 512, n, n)
	a = m.M
	if o == n {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = e
	X = Fn9478(m, e)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = X
e:
	Y = *I(p.Add(a, u(c)))
	q = 0
	F = Fn64572(m, Y, 128, q, q)
	a = m.M
	if F == q {
		goto l
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = 757
l:
	f = 35
m:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[27]))), 0, 1))))
	if G == 47 {
		goto f
	}
	if G == 92 {
		goto f
	}
	r = -1
	H = f + r
	if H != r {
		f = H
		goto m
	}
	s = r
n:
	Z = *I(p.Add(a, u(c)))
	t = 0
	w = Fn64572(m, Z, 64, t, t)
	a = m.M
	if w == t {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4))) = 34 - s
	*I(p.Add(a, u(w))) = s + 513522
o:
	aa = *I(p.Add(a, u(c)))
	x = 0
	y = Fn64572(m, aa, 256, x, x)
	a = m.M
	if y == x {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = 25
	*I(p.Add(a, u(y))) = 128719
p:
	*I(p.Add(a, u(b))) = 1289896
	ab = Fn9627(m, c, 13106, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto q
	}
	ag = Fn9629(m, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
j:
	E = 305676
	goto k
q:
	ad = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ae = Fn9629(m, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
	goto a
f:
	s = f
	goto n
}
func Fn22466(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, l, n, D, E, F, f, G, H, K, L, N, o, O, P, q i
	var Q, R, S, T, U, V, r, W, X, s, Y, Z, aa, ab, d, ac i
	var t, ad, w, ae, af, ag, ah, ai, g, h, aj, ak, al, am, an, c i
	var ao, ap, aq, x, ar, j, as, y, at, au, av, z, A, aw, ax, k i
	var ay, az, aA, C, aB, aC, aD, aE, aF, aG, aH, aI, aJ i
	_, _ = ag, ak
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 304, 4)))
	if n == 0 {
		goto e
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 4)))
	E = *I(p.Add(a, v(u(l))+128))
	base.MemoryCopy(m, D, E, n)
e:
	F = *I(p.Add(a, u(e)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 356, 4)))
	if f == 0 {
		goto b
	}
	if f == 0 {
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 236, 4)))
	base.MemoryFill(m, G, i(255), f)
b:
	H = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 165, 1))) = b(H)
	K = *I(p.Add(a, v(u(l0))+20))
	if K != 0 {
		goto c
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	N = *I(p.Add(a, v(u(l0))+24))
	o = Fn11118(m, L, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+32)) = o
	if o != 0 {
		goto f
	}
	P = *I(p.Add(a, v(u(l0))+8))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 48, 4)))
	m.T0[R].(func(*base.Module, i, i, i))(m, q, 128, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	return 1
c:
	ab = 0
	*B(p.Add(a, v(u(l0))+37)) = b(ab)
	d = *I(p.Add(a, v(u(l0))+8))
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1697, 1))))
	if ac != 0 {
		g = d
		goto d
	}
	t = 1
	*B(p.Add(a, v(u(d))+1697)) = b(t)
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1706, 1))))
	if ad != t {
		g = d
		goto d
	}
	w = *I(p.Add(a, v(u(d))+4))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 260, 4)))
	ag = m.T0[af].(func(*base.Module, i, i) i)(m, w, 7)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *I(p.Add(a, v(u(l0))+8))
	g = ai
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 288, 4)))
	if aj == 0 {
		c = h
		goto g
	}
	ak = Fn13846(m, h)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *I(p.Add(a, v(u(l0))+8))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 4, 4)))
	c = an
g:
	ao = *I(p.Add(a, v(u(l0))+12))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 468, 4)))
	x = m.T0[aq].(func(*base.Module, i, i, i) i)(m, c, ao, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if x == 0 {
		goto h
	}
	j = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 260, 4))) = j
	*B(p.Add(a, v(u(c))+177)) = b(j)
	as = *I(p.Add(a, v(u(l0))+8))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 4, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 48, 4)))
	m.T0[au].(func(*base.Module, i, i, i))(m, y, x, j)
	a = m.M
	av = m.ExcPending
	if av == 0 {
		return 1
	}
a:
	return 0
f:
	T = *I(p.Add(a, v(u(l0))+168))
	U = *I(p.Add(a, v(u(l0))+44))
	V = *I(p.Add(a, v(u(l0))+148))
	r = Fn11118(m, T, U+V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = r
	if r != 0 {
		goto c
	}
	X = *I(p.Add(a, v(u(l0))+8))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 48, 4)))
	m.T0[Z].(func(*base.Module, i, i, i))(m, s, 128, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	return 1
h:
	z = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 260, 4))) = z
	*B(p.Add(a, v(u(c))+177)) = b(z)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 4))) = 1
	*J(p.Add(a, v(u(l0))+132)) = 0
	A = *I(p.Add(a, v(u(l0))+8))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 56, 4)))
	k = Fn14723(m, aw, ax)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if k == 0 {
		goto i
	}
	if k != 137 {
		goto j
	}
	az = 1
	*B(p.Add(a, v(u(l0))+165)) = b(az)
	return 0
i:
	aE = *I(p.Add(a, v(u(l0))+32))
	aF = *I(p.Add(a, v(u(l0))+8))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 56, 4)))
	aH = *I(p.Add(a, v(u(l0))+16))
	aI = *I(p.Add(a, v(u(l0))+24))
	Fn16211(m, aE, aG, aH, aI)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	return 0
j:
	aA = *I(p.Add(a, v(u(l0))+8))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 4, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 48, 4)))
	m.T0[aC].(func(*base.Module, i, i, i))(m, C, k, 0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	return 1
}
func Fn22583(m *base.Module, l0 int32) int32 {
	a := m.M
	var ab, e, ac, f, F, G, ad, ae, af, q, ag, g, r, s, ah, ai i
	var h, aj, t, ak, al, w, am, an, x, ao, ap, aq, c, y, H, K i
	var l, L, z, ar, N, as, O, P, at, Q, R, S, au, A, T, U i
	var av, aw, V, ax, W, X, Y, Z, ay, az, aA, aB, n, aC, aD, aE i
	var aF, aG, C, aH, aI, aa, aJ, aK, aL, aM, E, aN, aO, aP, aQ, o i
	var aR d
	var aS j
	_, _ = av, aP
	ab = m.G0
	e = ab - 32
	m.G0 = e
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))) = ac
	f = *I(p.Add(a, v(u(l0))+8))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 304, 4)))
	if G == 0 {
		goto f
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 4)))
	ae = *I(p.Add(a, v(u(F))+128))
	base.MemoryCopy(m, ad, ae, G)
f:
	af = *I(p.Add(a, u(f)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 356, 4)))
	if q == 0 {
		goto d
	}
	if q == 0 {
		goto d
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 236, 4)))
	base.MemoryFill(m, ag, i(255), q)
d:
	g = *I(p.Add(a, v(u(l0))+8))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 288, 4)))
	ah = i(*B(p.Add(a, v(u(l0))+32)))
	if ah == 0 {
		goto g
	}
	A = r
	T = g
	U = s
h:
	if U == 0 {
		W = A
		X = T
		goto i
	}
	av = Fn13846(m, A)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	V = *I(p.Add(a, v(u(l0))+8))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	W = ax
	X = V
i:
	Y = 0
	*I(p.Add(a, v(u(l0))+76)) = Y
	Z = 1
	ay = *I(p.Add(a, v(u(l0))+12))
	az = *I(p.Add(a, v(u(l0))+52))
	aA = Fn22514(m, X, W, ay, az, Y, l0+36)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		o = Z
		goto b
	}
	n = *I(p.Add(a, v(u(l0))+8))
	if s != 0 {
		C = n
		goto e
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 288, 4)))
	if aD == 0 {
		C = n
		goto e
	}
	aR = *D(p.Add(a, v(u(l0))+16))
	aE = Fn25242(m, n, aR)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		o = Z
		goto b
	}
	aG = *I(p.Add(a, v(u(l0))+8))
	C = aG
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 8))) = 0
	aH = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4))) = aH
	aI = *I(p.Add(a, base.MemoryEA(m, 0, 10270788, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 4))) = aI
	aS = *J(p.Add(a, k[28]))
	*J(p.Add(a, v(u(e))+8)) = aS
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	aJ = *I(p.Add(a, v(u(l0))+60))
	aK = *I(p.Add(a, v(u(l0))+52))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 108, 4)))
	E = m.T0[aM].(func(*base.Module, i, i, i, i, i, i) i)(m, aa, e+8, l0, aJ, aK, e+20)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if E == 0 {
		goto j
	}
	aO = *I(p.Add(a, v(u(l0))+8))
	aP = Fn25295(m, aO, E)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
j:
	o = base.B2i32(E != 0)
b:
	m.G0 = e + 32
	return o
g:
	ai = *I(p.Add(a, v(u(l0))+36))
	if ai == 0 {
		goto k
	}
	Q = r
	R = g
	S = s
l:
	au = 1
	*B(p.Add(a, v(u(l0))+32)) = b(au)
	A = Q
	T = R
	U = S
	goto h
k:
	h = *I(p.Add(a, v(u(l0))+28))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	t = *I(p.Add(a, v(u(h))+4))
	ak = *I(p.Add(a, u(g)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 464, 4)))
	w = (al + 7) & -8
	if u(aj-t) < u(w) {
		goto m
	}
	*I(p.Add(a, v(u(h))+4)) = t + w
	x = t
n:
	if x != 0 {
		goto o
	}
	o = 1
	goto b
m:
	am = Fn52150(m, h, w)
	a = m.M
	an = m.ExcPending
	if an == 0 {
		x = am
		goto n
	}
a:
	return 0
o:
	*I(p.Add(a, v(u(l0))+36)) = x
	ao = *I(p.Add(a, v(u(l0))+8))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 364, 4)))
	*I(p.Add(a, v(u(l0))+40)) = aq
	c = l0 + 36
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	H = 7
	K = y + H
	l = i(-2) << (uint(K&H) % 32)
	L = *I(p.Add(a, u(c)))
	if y != 0 {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = L
q:
	*I(p.Add(a, v(u(c))+8)) = 0
	*B(p.Add(a, v(u(c))+11)) = b(l)
c:
	ar = *I(p.Add(a, v(u(l0))+40))
	N = i(u(ar+31)>>3) & 536870908
	if N == 0 {
		goto r
	}
	as = *I(p.Add(a, v(u(l0))+36))
	base.MemoryFill(m, as, i(0), N)
r:
	O = *I(p.Add(a, v(u(l0))+8))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 288, 4)))
	Q = P
	R = O
	S = at
	goto l
p:
	z = 3
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = L + i(u(y+31)>>(uint(z)%32))&536870908 + -4
	switch i(u(K)>>(uint(z)%32)) & z {
	default:
		goto q
	case 1:
		goto s
	case 2:
		goto t
	case 3:
	}
	*I(p.Add(a, v(u(c))+8)) = -16777216
	*B(p.Add(a, v(u(c))+10)) = b(l)
	goto c
t:
	*I(p.Add(a, v(u(c))+8)) = -256
	*B(p.Add(a, v(u(c))+9)) = b(l)
	goto c
s:
	*I(p.Add(a, v(u(c))+8)) = -1
	*B(p.Add(a, v(u(c))+8)) = b(l)
	goto c
}
func Fn22682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var S, e, c, y, T, g, U, z, A, l, n, V, s, W, C, o i
	var d, X, t, Y, Z, aa, D, E, G, ab, ac, h, ad, k, q, H i
	var J, w, ae, K, r, L, af, x, ag, N, ah, O, P i
	var Q, R f
	var ai j
	S = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if c != 0 {
		goto h
	}
	o = 0
a:
	d = Fn9012(m, 16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = e
	t = 0
	*I(p.Add(a, u(d))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = t
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	*I(p.Add(a, v(u(d))+8)) = Z
	Q = *F(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	aa = *I(p.Add(a, v(u(l1))+12))
	R = base.F32_convert_i32_u(aa + 1)
	if c == t {
		goto i
	}
	if base.F32_lt(base.F32_mul(Q, base.F32_convert_i32_u(c)), R) == 0 {
		k = c
		q = o
		goto b
	}
i:
	D = c<<1 | (base.B2i32(u(c) < 3) | base.B2i32(c&(c+-1) != 0))
	E = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(R, Q)))
	if u(E) < u(D) {
		goto j
	}
	G = E
k:
	Fn22683(m, l1, G)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto l
	}
	h = *I(p.Add(a, v(u(l1))+4))
	if h&(h+-1) != 0 {
		goto m
	}
	k = h
	q = (h + -1) & e
b:
	H = *I(p.Add(a, u(l1)))
	J = H + q<<2
	w = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if w != 0 {
		goto n
	}
	ae = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, u(d))) = ae
	*I(p.Add(a, v(u(l1))+8)) = d
	*I(p.Add(a, u(J))) = l1 + 8
	K = *I(p.Add(a, u(d)))
	if K == 0 {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	L = k + -1
	if k&L != 0 {
		goto o
	}
	x = r & L
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(H+x<<2)), 0, 4))) = d
d:
	N = 1
	ah = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l1))+12)) = ah + N
	O = d
	P = N
p:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(P)
	*I(p.Add(a, u(l0))) = O
	return
h:
	y = base.I32_popcnt(c)
	if 1 < u(y) {
		goto q
	}
	g = (c + -1) & e
f:
	U = *I(p.Add(a, u(l1)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(U+g<<2)), 0, 4)))
	if z == 0 {
		o = g
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if A == 0 {
		o = g
		goto a
	}
	l = A
r:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if n == e {
		goto s
	}
	if 1 < u(y) {
		goto t
	}
	s = n & (c + -1)
g:
	if s != g {
		o = g
		goto a
	}
u:
	C = *I(p.Add(a, u(l)))
	if C != 0 {
		l = C
		goto r
	}
	o = g
	goto a
q:
	if u(e) < u(c) {
		g = e
		goto f
	}
	T = base.I32_rem_u_s(e, c)
	g = T
	goto f
s:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	if W != e {
		goto u
	}
	O = l
	P = 0
	goto p
t:
	if u(n) < u(c) {
		s = n
		goto g
	}
	V = base.I32_rem_u_s(n, c)
	s = V
	goto g
c:
	return
l:
	ac = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = S
	Fn9018(m, d, 16)
	a = m.M
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(ai)
		m.ExcPending = 1
	}
	goto c
j:
	G = D
	goto k
m:
	if !(u(h) <= u(e)) {
		k = h
		q = e
		goto b
	}
	ad = base.I32_rem_u_s(e, h)
	k = h
	q = ad
	goto b
n:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	*I(p.Add(a, u(d))) = ag
	*I(p.Add(a, u(w))) = d
	goto d
o:
	if u(r) < u(k) {
		x = r
		goto e
	}
	af = base.I32_rem_u_s(r, k)
	x = af
	goto e
}
func Fn22803(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, H, K, L, N, k, O, P, Q, o, R, S, c, e, b, T i
	var f, U, V, W, g, X, Y, x, q, d, y, Z, z, aa, r, l i
	var n, s, ab, A, ac, B, C, ad, D, h, ae, af, E, F i
	var t, G j
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8))) = 0
	w = *I(p.Add(a, v(u(l0))+8))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	L = m.T0[K].(func(*base.Module, i) i)(m, w)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L != 0 {
		goto d
	}
	e = 0
a:
	b = Fn22787(m, l0+12)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if b == 0 {
		goto e
	}
	f = *I(p.Add(a, v(u(l0))+56))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = f
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	*I(p.Add(a, v(u(b))+4)) = U
	V = *I(p.Add(a, v(u(l0))+60))
	*I(p.Add(a, u(b))) = V
	base.MemoryFill(m, b+12, i(0), i(36))
	if f == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = f
	*I(p.Add(a, v(u(b))+12)) = f
f:
	*I(p.Add(a, v(u(l0))+52)) = b
	if e == 0 {
		goto g
	}
	W = *I(p.Add(a, v(u(l0))+56))
	x = W
	q = b
	d = f
h:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	if u(Z) <= u(y) {
		goto c
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if aa == 0 {
		goto c
	}
	r = 0
	l = z
	n = d
i:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if u(y) <= u(r) {
		goto j
	}
	C = l
k:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if ad != 0 {
		r = r + 1
		l = s
		n = C
		goto i
	}
c:
	D = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 84, 4))) = q
	*I(p.Add(a, v(u(D))+80)) = q
l:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8))) = 0
	F = 0
	*I(p.Add(a, v(u(l0))+92)) = F
	return F
g:
	h = *I(p.Add(a, v(u(l0))+8))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 80, 4)))
	if ae == 0 {
		goto m
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 84, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 28, 4))) = b
	*I(p.Add(a, v(u(h))+84)) = b
n:
	E = 0
	*I(p.Add(a, v(u(l0))+84)) = E
	G = 0
	*J(p.Add(a, v(u(l0))+72)) = G
	*I(p.Add(a, v(u(l0))+60)) = E
	*J(p.Add(a, v(u(l0))+52)) = G
	goto l
o:
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = t
	g = *I(p.Add(a, v(u(l0))+56))
	*I(p.Add(a, v(u(c))+16)) = g
	*I(p.Add(a, v(u(c))+12)) = g
	*I(p.Add(a, v(u(c))+8)) = g
	X = *I(p.Add(a, v(u(l0))+60))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = t
	*I(p.Add(a, v(u(c))+4)) = Y
	*I(p.Add(a, u(c))) = X
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = t
	x = g
	q = c
	d = g
	goto h
d:
	k = 0
	O = *I(p.Add(a, v(u(l0))+8))
	P = Fn8999(m, O, 10271448, 10271476, k)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 220, 4)))
	if o == 0 {
		e = k
		goto a
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	if R != 4 {
		e = k
		goto a
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 28, 4)))
	if S == 0 {
		e = k
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+52))
	if c != 0 {
		goto o
	}
	e = 1
	goto a
b:
	return 0
e:
	*I(p.Add(a, v(u(l0))+52)) = 0
	return 1
j:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	A = ab + -1
	*I(p.Add(a, v(u(d))+8)) = A
	if A == 0 {
		B = d
		goto p
	}
	ac = *I(p.Add(a, v(u(d))+4))
	if ac != l {
		goto q
	}
	B = n
p:
	*I(p.Add(a, v(u(d))+4)) = B
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = s
	C = n
	goto k
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 84, 4))) = b
	*I(p.Add(a, v(u(h))+80)) = b
	goto n
}
func Fn23243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, R, h, w, x, y, k, S, T, U, l, n, e, o, z, A i
	var q, d, V, W, X, C, Y, Z, aa, ab, r, ac, s, D, ad, E i
	var F, G, f, ae, H, K, L, N, c, O, af, ag, ah, ai, aj, ak i
	var P, t, al, Q, am, an, ao i
	var ap, aq, ar j
	_ = ae
	g = 0
	R = m.G0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5884, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	if w == 3 {
		l = g
		n = g
		e = g
		o = g
		goto d
	}
	x = *I(p.Add(a, v(u(l1))+12))
	y = *I(p.Add(a, v(u(h))+8))
	if x != y {
		goto e
	}
	k = 0
	l = k
	n = k
	e = k
	o = k
d:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1404, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1408, 4)))
	if z == A {
		goto a
	}
	q = z
f:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
	if V != 0 {
		goto b
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	if W == -1 {
		goto b
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	C = Fn13858(m, l1+4, X*1200)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	Z = *I(p.Add(a, v(u(l1))+12))
	aa = *I(p.Add(a, u(d)))
	ab = *I(p.Add(a, v(u(d))+4))
	r = Fn52157(m, Z, aa, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	if C == 0 {
		goto a
	}
	if r == 0 {
		goto a
	}
	s = 0
	D = C
g:
	ad = *I(p.Add(a, v(u(d))+24))
	if u(ad) <= u(s) {
		goto b
	}
	E = *I(p.Add(a, v(u(d))+8))
	F = r + 1 + E
	G = *I(p.Add(a, v(u(d))+12))
	f = *I(p.Add(a, v(u(d))+20))
	ae = base.B2i32(5 < f)
	if 5 < f {
		goto h
	}
	H = 7
i:
	if f == 10 {
		goto j
	}
	K = 4
k:
	if 5 < f {
		goto l
	}
	L = 3
m:
	if l3 == 32 {
		goto n
	}
	N = L
o:
	c = Fn23244(m, D, r, E, F, G, F+G+1, f, N)
	a = m.M
	O = *I(p.Add(a, base.MemoryEA(m, 0, 18385280, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 28, 4)))
	aj = m.T0[ai].(func(*base.Module, i, i, i) i)(m, O, af, ag)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 4))) = l4
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, v(u(c))+8)) = P
	t = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 568, 1))) = b(t)
	*B(p.Add(a, v(u(c))+532)) = b(t)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 608, 1))) = b(aj)
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = c
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 624, 1))) = b(al)
	*I(p.Add(a, u(l2))) = c + 4
	s = s + t
	D = c + 1200
	goto g
e:
	*I(p.Add(a, v(u(l1))+12)) = y
	S = *I(p.Add(a, v(u(l1))+8))
	T = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, v(u(l1))+8)) = T
	U = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+20)) = w
	l = U
	n = x
	e = h
	o = S
	goto d
c:
	an = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = R
	if e == 0 {
		goto p
	}
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 8))) = ar
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = ao
	*I(p.Add(a, v(u(l1))+8)) = o
	*I(p.Add(a, v(u(l1))+20)) = l
	*I(p.Add(a, v(u(l1))+12)) = n
p:
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	return
a:
	if e == 0 {
		goto q
	}
	ap = *J(p.Add(a, v(u(l1))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 8))) = ap
	am = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = am
	*I(p.Add(a, v(u(l1))+8)) = o
	*I(p.Add(a, v(u(l1))+20)) = l
	*I(p.Add(a, v(u(l1))+12)) = n
q:
	return
b:
	Q = q + 4
	if Q != A {
		q = Q
		goto f
	}
	goto a
h:
	H = 9
	goto i
j:
	K = 5
	goto k
l:
	L = K
	goto m
n:
	N = H
	goto o
}
func Fn23825(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var am, bs, an, az, bt, aA, aB, U, V, bu, bv, aC, g, bw, h, W i
	var bx, j, by, bz, X, bA, Y, aD, Z, aE, r, k, aa, aF, bB, D i
	var aG, aH, E, bC, F, aI, aJ, G, bD, J, aK, aL, aM, K, bE, aN i
	var o, c, d, bF, ab, ao, bG, aO, aP, aQ, ap, aq, ac, s, t, ad i
	var aR, bH, aS, w, bI, aT, aU, aV, ar, aW, bJ, aX, ae, L, as, af i
	var aY, aZ, bK, a0, a1, a2, a3, at, a4, a5, a6, a7, bL, a8, au, av i
	var l, bM, bN, ag, a9, bO, ah, ba, x, n, ai, bb, bP, N, bc, bd i
	var O, bQ, P, be, bf, Q, bR, R, bg, bh, bi, T, bS, bj, q, e i
	var f, bT, aj, aw, bU, bk, bl, bm, ax, ay, ak, y, z, al, bn, bV i
	var bo, A, bW, bp, bq, br, b, bX, bY, C i
	_, _ = bz, bN
	am = 0
	bs = m.G0
	an = bs - 16
	m.G0 = an
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = am
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = am
	if l0 == am {
		goto s
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 780, 4)))
	if az != 0 {
		aB = az
		goto i
	}
s:
	bt = m.G1
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(bt+384)), 0, 4)))
	if aA != 0 {
		aB = aA
		goto i
	}
	C = 0
d:
	m.G0 = an + 16
	return C
i:
	U = 0
	V = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 8964, 4)))
	if V == U {
		C = U
		goto d
	}
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 72, 4)))
	if bu != 3 {
		C = U
		goto d
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 600, 4)))
	if bv != 3862 {
		C = U
		goto d
	}
	*I(p.Add(a, u(l1))) = 3862
	aC = V + 76
	*I(p.Add(a, u(l2))) = aC
	g = Fn9646(m, an+4, aC)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto t
	}
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	W = *I(p.Add(a, u(l2)))
	bx = i(*S(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	if 4294967285 < u(bx+-58) {
		aX = W
		ae = 0
		goto j
	}
	j = 0
	by = *I(p.Add(a, u(g)))
	bz = base.B2i32(h < j)
	if h < j {
		goto u
	}
	X = g
v:
	bA = *I(p.Add(a, v(u(g))+4))
	if h < j {
		goto w
	}
	Y = h
x:
	aD = X + Y
	Z = 0
y:
	if u(Y) < u(Z) {
		b = j
		goto a
	}
	aE = Y - Z
	if aE < 2 {
		b = j
		goto a
	}
	r = aE
	k = X + Z
z:
	aa = r + -1
	aF = 0
	if k&3 == aF {
		goto k
	}
	if aa == 0 {
		goto k
	}
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if bB != 58 {
		goto A
	}
	s = k
	t = aa
e:
	ad = s
	aR = t
B:
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))))
	if bH != 58 {
		goto C
	}
	w = ad
D:
	if w == 0 {
		b = j
		goto a
	}
	bI = i(*H(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 2))))
	if bI == 8250 {
		goto E
	}
	aT = w + 1
	aU = aD - aT
	if 2 <= aU {
		r = aU
		k = aT
		goto z
	}
	b = j
a:
	if -1 < h {
		C = b
		goto d
	}
	bX = *I(p.Add(a, u(g)))
	bY = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, bX, bY&2147483647)
	a = m.M
	C = b
	goto d
t:
	return 0
j:
	L = aX
l:
	as = i(*S(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	af = L + 1
	aY = as & 255
	if aY == 32 {
		L = af
		goto l
	}
	if 4294967290 < u(as+-14) {
		L = af
		goto l
	}
	switch aY + -43 {
	case 0:
		aZ = 1
		goto m
	default:
	case 2:
		goto F
	}
	a0 = as
	a1 = L + 0
	a2 = 1
G:
	a3 = a0 + -48
	if 9 < u(a3) {
		au = 0
		goto H
	}
	at = a1 + 1
	a4 = a3
	a5 = 0
I:
	a6 = 10
	a7 = a5*a6 - a4
	bL = i(*S(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 1))))
	a8 = bL + -48
	if u(a8) < u(a6) {
		at = at + 1
		a4 = a8
		a5 = a7
		goto I
	}
	au = a7
H:
	if a2 != 0 {
		goto J
	}
	av = au
K:
	*I(p.Add(a, u(l1))) = av
	if av == 0 {
		goto n
	}
	l = 0
	bM = *I(p.Add(a, v(u(g))+4))
	bN = base.B2i32(h < l)
	if h < l {
		goto L
	}
	ag = h
M:
	if u(ag) < u(ae) {
		b = l
		goto a
	}
	a9 = ag - ae
	if a9 < 2 {
		b = l
		goto a
	}
	bO = *I(p.Add(a, u(g)))
	if h < l {
		goto N
	}
	ah = g
O:
	ba = ah + ag
	x = a9
	n = ah + ae
P:
	ai = x + -1
	bb = 0
	if n&3 == bb {
		goto o
	}
	if ai == 0 {
		goto o
	}
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if bP != 58 {
		goto Q
	}
	y = n
	z = ai
f:
	al = y
	bn = z
R:
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	if bV != 58 {
		goto S
	}
	A = al
T:
	if A == 0 {
		b = l
		goto a
	}
	bW = i(*H(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 2))))
	if bW == 8250 {
		goto p
	}
	bp = A + 1
	bq = ba - bp
	if 2 <= bq {
		x = bq
		n = bp
		goto P
	}
	b = l
	goto a
u:
	X = by
	goto v
w:
	Y = bA
	goto x
U:
	aX = aW
	ae = ar
	goto j
E:
	if w == aD {
		b = j
		goto a
	}
	aV = w - X
	if aV == -1 {
		b = j
		goto a
	}
	ar = aV + 2
	aW = W + ar
	bJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 1))))
	if u(bJ+-58) <= 4294967285 {
		Z = ar
		goto y
	}
	goto U
g:
	w = 0
	goto D
b:
	if o == 0 {
		goto g
	}
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if bF == 58 {
		aq = c
		ac = d
		goto q
	}
	if u(d) < 4 {
		aq = c
		ac = d
		goto q
	}
	ab = c
	ao = d
V:
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	aO = bG ^ 976894522
	aP = -2139062144
	if (16843008-aO|aO)&aP != aP {
		s = ab
		t = ao
		goto e
	}
	aQ = ab + 4
	ap = ao + -4
	if 3 < u(ap) {
		ab = aQ
		ao = ap
		goto V
	}
	aq = aQ
	ac = ap
q:
	if ac == 0 {
		goto g
	}
	s = aq
	t = ac
	goto e
k:
	o = base.B2i32(aa != aF)
	c = k
	d = aa
	goto b
A:
	D = r + -2
	aG = 0
	aH = base.B2i32(D != aG)
	E = k + 1
	if E&3 == aG {
		o = aH
		c = E
		d = D
		goto b
	}
	if D == 0 {
		o = aH
		c = E
		d = D
		goto b
	}
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if bC == 58 {
		s = E
		t = D
		goto e
	}
	F = r + -3
	aI = 0
	aJ = base.B2i32(F != aI)
	G = k + 2
	if G&3 == aI {
		o = aJ
		c = G
		d = F
		goto b
	}
	if F == 0 {
		o = aJ
		c = G
		d = F
		goto b
	}
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	if bD == 58 {
		s = G
		t = F
		goto e
	}
	J = r + -4
	aK = 0
	aL = base.B2i32(J != aK)
	aM = 3
	K = k + aM
	if K&aM == aK {
		o = aL
		c = K
		d = J
		goto b
	}
	if J == 0 {
		o = aL
		c = K
		d = J
		goto b
	}
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	if bE == 58 {
		s = K
		t = J
		goto e
	}
	aN = r + -5
	o = base.B2i32(aN != 0)
	c = k + 4
	d = aN
	goto b
C:
	aS = aR + -1
	if aS != 0 {
		ad = ad + 1
		aR = aS
		goto B
	}
	goto g
m:
	bK = i(*S(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))))
	a0 = bK
	a1 = af
	a2 = aZ
	goto G
F:
	aZ = 0
	goto m
J:
	av = 0 - au
	goto K
n:
	b = 1
	goto a
L:
	ag = bM
	goto M
N:
	ah = bO
	goto O
p:
	if A == ba {
		b = l
		goto a
	}
	br = A - ah
	if br == -1 {
		b = l
		goto a
	}
	*I(p.Add(a, u(l2))) = W + br + 2
	goto n
h:
	A = 0
	goto T
c:
	if q == 0 {
		goto h
	}
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if bT == 58 {
		ay = e
		ak = f
		goto r
	}
	if u(f) < 4 {
		ay = e
		ak = f
		goto r
	}
	aj = e
	aw = f
W:
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	bk = bU ^ 976894522
	bl = -2139062144
	if (16843008-bk|bk)&bl != bl {
		y = aj
		z = aw
		goto f
	}
	bm = aj + 4
	ax = aw + -4
	if 3 < u(ax) {
		aj = bm
		aw = ax
		goto W
	}
	ay = bm
	ak = ax
r:
	if ak == 0 {
		goto h
	}
	y = ay
	z = ak
	goto f
o:
	q = base.B2i32(ai != bb)
	e = n
	f = ai
	goto c
Q:
	N = x + -2
	bc = 0
	bd = base.B2i32(N != bc)
	O = n + 1
	if O&3 == bc {
		q = bd
		e = O
		f = N
		goto c
	}
	if N == 0 {
		q = bd
		e = O
		f = N
		goto c
	}
	bQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	if bQ == 58 {
		y = O
		z = N
		goto f
	}
	P = x + -3
	be = 0
	bf = base.B2i32(P != be)
	Q = n + 2
	if Q&3 == be {
		q = bf
		e = Q
		f = P
		goto c
	}
	if P == 0 {
		q = bf
		e = Q
		f = P
		goto c
	}
	bR = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	if bR == 58 {
		y = Q
		z = P
		goto f
	}
	R = x + -4
	bg = 0
	bh = base.B2i32(R != bg)
	bi = 3
	T = n + bi
	if T&bi == bg {
		q = bh
		e = T
		f = R
		goto c
	}
	if R == 0 {
		q = bh
		e = T
		f = R
		goto c
	}
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	if bS == 58 {
		y = T
		z = R
		goto f
	}
	bj = x + -5
	q = base.B2i32(bj != 0)
	e = n + 4
	f = bj
	goto c
S:
	bo = bn + -1
	if bo != 0 {
		al = al + 1
		bn = bo
		goto R
	}
	goto h
	goto p
}
func Fn24782(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, q, r, c, s, h, t, w, x, y, z, A, C, D i
	var E, F, d, G, H, J, K, L, N, O, P, Q, R, k, T, g i
	var U, V, e, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, l, ah i
	var ai, aj, ak, al, am, an, ao, ap, f i
	var aq, ar, as, at j
	_, _, _ = ak, am, ao
	n = m.G0
	b = n - 96
	m.G0 = b
	o = Fn22698(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = Fn9646(m, b+40, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	h = Fn22723(m, o, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto e
	}
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < A {
		goto f
	}
	C = *I(p.Add(a, u(c)))
	D = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, C, D&2147483647)
	a = m.M
f:
	if h != 0 {
		f = h
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	F = *I(p.Add(a, u(l1)))
	d = Fn11138(m, b+40, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn46323(m, E, d, b+95)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto g
	}
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < O {
		goto h
	}
	P = *I(p.Add(a, u(d)))
	Fn9058(m, P)
	a = m.M
h:
	if H != 0 {
		f = 0
		goto c
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 95, 1))))
	if Q != 0 {
		goto i
	}
	R = *I(p.Add(a, u(l1)))
	*I(p.Add(a, v(u(b))+16)) = R
	k = 0
	Fn52178(m, 3651, k, b+16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = k
c:
	m.G0 = b + 96
	return f
e:
	w = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < x {
		goto j
	}
	y = *I(p.Add(a, u(c)))
	z = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, y, z&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
a:
	return 0
d:
	goto a
g:
	K = i(m.ExcTag)
	ar = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < L {
		goto k
	}
	N = *I(p.Add(a, u(d)))
	Fn9058(m, N)
	a = m.M
k:
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(ar)
		m.ExcPending = 1
	}
	goto a
i:
	*I(p.Add(a, v(u(b))+88)) = 0
	g = *I(p.Add(a, v(u(l0))+1028))
	*I(p.Add(a, v(u(b))+40)) = g
	base.MemoryFill(m, b+44, i(0), i(40))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 184, 4)))
	*I(p.Add(a, v(u(b))+84)) = U
	*I(p.Add(a, v(u(g))+184)) = b + 40
	V = *I(p.Add(a, u(l1)))
	e = Fn11138(m, b+28, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	X = Fn47054(m, g, e, b+88)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto l
	}
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < ac {
		goto m
	}
	ad = *I(p.Add(a, u(e)))
	Fn9058(m, ad)
	a = m.M
m:
	if X != 0 {
		goto n
	}
	ae = Fn22698(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	ag = *I(p.Add(a, v(u(b))+88))
	l = Fn22702(m, ae, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if l != 0 {
		goto o
	}
	*I(p.Add(a, u(b))) = 0
	Fn52178(m, 1037, 1024, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
n:
	ao = Fn46843(m, b+40)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	f = 0
	goto c
o:
	am = Fn46843(m, b+40)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	f = l
	goto c
b:
	aj = i(m.ExcTag)
	at = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ak = Fn46843(m, b+40)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	{
		m.ExcTag = u(aj)
		m.ExcVals[0] = v(at)
		m.ExcPending = 1
	}
	goto a
l:
	Z = i(m.ExcTag)
	as = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aa {
		goto p
	}
	ab = *I(p.Add(a, u(e)))
	Fn9058(m, ab)
	a = m.M
p:
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(as)
		m.ExcPending = 1
	}
	goto b
}
func Fn25291(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var t, b, h, w, x, y, z, A, C, D, E, F, G, H, K, L i
	var N, O, P, Q, R, S, T, U, V, W, X, Y, k, Z, aa, ab i
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, l, ao, ap, aq i
	var ar, as, at, au, av, aw, ax, ay, n, az, o, e, q i
	var d, aA, aB, aC, f, r, g, aD, s, c j
	t = m.G0
	b = t - 16
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
	*J(p.Add(a, u(b))) = 4
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if h == 0 {
		goto f
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if w&x != 0 {
		goto c
	}
d:
	D = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 168, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 245 {
		goto g
	}
	aA = *J(p.Add(a, u(l1)))
	aB = Fn11032(m, l0, aA)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = aB
b:
	*J(p.Add(a, u(l1))) = c
	m.G0 = b + 16
	return c
c:
	c = d<<8 + j(v(d)>>24) + 511
	goto b
f:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if y != 1 {
		goto h
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))))
	if z == 0 {
		goto d
	}
	goto c
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 1690, 1))))
	if C != 1 {
		goto d
	}
	goto c
g:
	K = *I(p.Add(a, u(l0)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 160, 4)))
	N = m.T0[L].(func(*base.Module, i) i)(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 1 {
		goto e
	}
	P = *I(p.Add(a, u(l0)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 160, 4)))
	R = m.T0[Q].(func(*base.Module, i) i)(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 15 {
		goto e
	}
	T = *I(p.Add(a, u(l0)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 160, 4)))
	V = m.T0[U].(func(*base.Module, i) i)(m, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 17 {
		goto i
	}
e:
	X = *I(p.Add(a, u(l0)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 368, 4)))
	k = m.T0[Y].(func(*base.Module, i) i)(m, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, u(l0)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 128, 4)))
	ac = m.T0[ab].(func(*base.Module, i, i) i)(m, l0, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *I(p.Add(a, u(l0)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 308, 4)))
	ag = m.T0[af].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 112, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 40, 4)))
	ak = *I(p.Add(a, u(l0)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 308, 4)))
	am = m.T0[al].(func(*base.Module, i) i)(m, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if k|ac != 0 {
		goto j
	}
	l = 9359917
k:
	ao = *I(p.Add(a, u(l0)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 128, 4)))
	aq = m.T0[ap].(func(*base.Module, i, i) i)(m, l0, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.T0[aj].(func(*base.Module, i, i, i, i, i))(m, am, l, aq, b+8, b)
	a = m.M
	as = m.ExcPending
	if as == 0 {
		aC = *J(p.Add(a, v(u(b))+8))
		f = -4132994306676758123
		r = aC * f
		c = ((j(v(r)>>47)^r)*f^d)*f + 3864292196
		goto b
	}
a:
	return 0
i:
	at = *I(p.Add(a, u(l0)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 368, 4)))
	av = m.T0[au].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *I(p.Add(a, u(l0)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 128, 4)))
	n = m.T0[ay].(func(*base.Module, i, i) i)(m, l0, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if n == 0 {
		c = d
		goto b
	}
	o = n
	g = d
	e = av
l:
	aD = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	s = j(v(g)>>24) + g<<8 + aD
	q = o + -1
	if q != 0 {
		o = q
		g = s
		e = e + 1
		goto l
	}
	c = s
	goto b
j:
	l = k
	goto k
}
func Fn25481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, g, k, l, f i
	var c, e j
	d = 0
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 8))) = c
	*I(p.Add(a, u(l0))) = 10265196
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4))) = d
	*I(p.Add(a, v(u(l0))+60)) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4))) = d
	g = 14814388
	*I(p.Add(a, v(u(l0))+64)) = g
	*I(p.Add(a, v(u(l0))+80)) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+9)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+36)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+44)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+50)), 0, 8))) = c
	k = l0 + 80
	*I(p.Add(a, v(u(l0))+76)) = k
	*I(p.Add(a, v(u(l0))+68)) = l0 + 64
	*I(p.Add(a, v(u(l0))+84)) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+100)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+108)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+114)), 0, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 292, 4))) = d
	*I(p.Add(a, v(u(l0))+284)) = d
	*I(p.Add(a, v(u(l0))+276)) = d
	*I(p.Add(a, v(u(l0))+164)) = l0 + 160
	*I(p.Add(a, v(u(l0))+160)) = d
	*J(p.Add(a, v(u(l0))+152)) = c
	*I(p.Add(a, v(u(l0))+148)) = l0 + 144
	*J(p.Add(a, v(u(l0))+140)) = c
	*I(p.Add(a, v(u(l0))+136)) = l0 + 132
	*J(p.Add(a, v(u(l0))+128)) = c
	*I(p.Add(a, v(u(l0))+124)) = l1
	*J(p.Add(a, v(u(l0))+168)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+176)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+184)), 0, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+192)), 0, 4))) = d
	*J(p.Add(a, v(u(l0))+200)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+208)), 0, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+216)), 0, 4))) = d
	base.MemoryFill(m, l0+224, i(0), i(44))
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 300, 8))) = e
	*I(p.Add(a, v(u(l0))+296)) = l0 + 256
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+308)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+316)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+322)), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 336, 4))) = l0 + 304
	*I(p.Add(a, v(u(l0))+332)) = l1
	base.MemoryFill(m, l0+340, i(0), i(136))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 490, 8))) = 0
	l = 256
	*H(p.Add(a, v(u(l0))+488)) = h(l)
	f = 0
	*I(p.Add(a, v(u(l0))+484)) = f
	*B(p.Add(a, v(u(l0))+480)) = b(f)
	*I(p.Add(a, v(u(l0))+476)) = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+498)), 0, 4))) = f
	base.MemoryFill(m, l0+504, i(0), i(64))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 584, 8))) = 0
	*I(p.Add(a, v(u(l0))+576)) = 0
	*I(p.Add(a, v(u(l0))+572)) = l3
	*I(p.Add(a, v(u(l0))+568)) = l2
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+591)), 0, 8))) = 4294967296
	return l0
}
func Fn26519(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, b, e, f, z, k, A, B, C, D, E, F, l, G, H, K i
	var L, n, N, O, P, c, Q, R, g, S, o, q, d, h, T, U i
	var V, r, W, X, s, t, Y, Z, aa, ab, w i
	var x, ac, ad, ae, af j
	_ = R
	y = m.G0
	b = y - 96
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 84, 4))) = l1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 572, 4)))
	if e != 0 {
		goto b
	}
	w = 0
c:
	m.G0 = b + 96
	return w
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 4))) = 0
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = x
	*J(p.Add(a, v(u(b))+40)) = x
	f = Fn9012(m, 12)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = l1
	*I(p.Add(a, u(f))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = b + 40
	*I(p.Add(a, v(u(b))+36)) = 10810716
	*I(p.Add(a, v(u(b))+32)) = 15025
	*I(p.Add(a, v(u(b))+24)) = f
	k = 0
	*I(p.Add(a, v(u(b))+20)) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4))) = k
	*I(p.Add(a, v(u(b))+88)) = 14872
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 300, 4)))
	ac = *J(p.Add(a, v(u(b))+88))
	*J(p.Add(a, v(u(b))+8)) = ac
	C = m.T0[B].(func(*base.Module, i, i, i, i) i)(m, e, b+8, 3, b+20)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto d
	}
	L = *I(p.Add(a, v(u(b))+36))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	if n == 0 {
		goto e
	}
	N = *I(p.Add(a, v(u(b))+24))
	m.T0[n].(func(*base.Module, i))(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto f
	}
e:
	c = *I(p.Add(a, v(u(b))+44))
	if C != 0 {
		s = 1
		t = c
		goto g
	}
	Q = *I(p.Add(a, v(u(b))+48))
	R = base.B2i32(c < 0)
	if c < 0 {
		goto h
	}
	g = b + 48
i:
	S = *I(p.Add(a, v(u(b))+52))
	if c < 0 {
		goto j
	}
	o = c
k:
	q = g + o<<2
	d = g
	h = e
l:
	if d == q {
		goto m
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, v(u(b))+16)) = T
	*I(p.Add(a, v(u(b))+28)) = l0
	*I(p.Add(a, v(u(b))+24)) = b + 84
	*I(p.Add(a, v(u(b))+20)) = b + 16
	*I(p.Add(a, v(u(b))+92)) = 0
	*I(p.Add(a, v(u(b))+88)) = 15026
	U = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 304, 4)))
	ae = *J(p.Add(a, v(u(b))+88))
	*J(p.Add(a, u(b))) = ae
	r = m.T0[V].(func(*base.Module, i, i, i) i)(m, h, b, b+20)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if r != 0 {
		d = d + 4
		h = r
		goto l
	}
m:
	X = *I(p.Add(a, v(u(b))+44))
	s = base.B2i32(d != q)
	t = X
g:
	if -1 < t {
		goto n
	}
	Y = *I(p.Add(a, v(u(b))+48))
	Fn9058(m, Y)
	a = m.M
n:
	w = s
	goto c
a:
	Z = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	if -1 < aa {
		goto o
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	Fn9058(m, ab)
	a = m.M
o:
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
	return 0
d:
	E = i(m.ExcTag)
	ad = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	if l == 0 {
		goto p
	}
	G = *I(p.Add(a, v(u(b))+24))
	m.T0[l].(func(*base.Module, i))(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto q
	}
p:
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(ad)
		m.ExcPending = 1
	}
	goto a
q:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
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
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	g = Q
	goto i
j:
	o = S
	goto k
}
func Fn27112(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, f, s, K, g, t, L, w, N, x, c, O, P, Q, R, S i
	var b, h, y, z, T, j, k, U, V, W, A, C, X, Y, l, Z i
	var D, E, aa, ab, n, ac, ad, ae, af, ag, ah, ai, F, o, aj, ak i
	var al, am, an, ao, ap, G, H, aq, ar, q, r, as, at, au, J, e i
	_ = al
	d = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1684, 4)))
	if f == d {
		e = d
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if s == 0 {
		e = d
		goto b
	}
	K = *I(p.Add(a, v(u(f))+4))
	g = K + 16
	t = s * 28
f:
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if L == 1 {
		goto g
	}
	w = t + -28
	if w == 0 {
		e = d
		goto b
	}
	g = g + 28
	t = w
	goto f
b:
	return e
g:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	x = N + 172
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 344, 4))) = x
	*I(p.Add(a, v(u(l0))+340)) = x
	c = *I(p.Add(a, v(u(l0))+4))
	if c == 0 {
		b = c
		goto c
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1706, 1))))
	if O&1 == 0 {
		b = c
		goto c
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 152, 4)))
	m.T0[Q].(func(*base.Module, i))(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *I(p.Add(a, v(u(l0))+4))
	b = S
c:
	h = *I(p.Add(a, v(u(l1))+56))
	y = *I(p.Add(a, v(u(l0))+56))
	*I(p.Add(a, v(u(l1))+56)) = y
	z = *I(p.Add(a, v(u(l1))+48))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	j = T
	k = z + 4
h:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 256, 4)))
	m.T0[V].(func(*base.Module, i, i))(m, j, y-h)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if A != 0 {
		j = A
		k = k + 4
		goto h
	}
	C = 1
	X = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 476, 4)))
	l = m.T0[Y].(func(*base.Module, i, i) i)(m, b, C)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	D = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 260, 4))) = D
	if l != 0 {
		goto i
	}
	E = 2
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 288, 4))) = E
	if l != 0 {
		goto k
	}
	aa = m.G1
d:
	ab = *I(p.Add(a, v(u(l0))+56))
	n = Fn14704(m, b, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	switch n + -134 {
	case 0:
		goto d
	case 1, 2:
		goto l
	case 3:
		F = 0
		goto m
	default:
	}
	if n == 0 {
		goto n
	}
l:
	ad = *I(p.Add(a, u(b)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 48, 4)))
	m.T0[ae].(func(*base.Module, i, i, i))(m, b, n, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
e:
	F = 1
m:
	o = 0
	*I(p.Add(a, v(u(b))+260)) = o
	*I(p.Add(a, v(u(b))+288)) = o
	*I(p.Add(a, v(u(b))+220)) = o
	aj = *I(p.Add(a, u(b)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 480, 4)))
	al = m.T0[ak].(func(*base.Module, i) i)(m, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	G = F
o:
	H = *I(p.Add(a, v(u(l1))+48))
	aq = *I(p.Add(a, v(u(l0))+56))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	q = ar
	r = H + 4
p:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 256, 4)))
	m.T0[at].(func(*base.Module, i, i))(m, q, h-aq)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if J != 0 {
		q = J
		r = r + 4
		goto p
	}
	*I(p.Add(a, v(u(l1))+56)) = h
	e = G
	goto b
a:
	return 0
i:
	E = D
	goto j
k:
	an = *I(p.Add(a, u(b)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 48, 4)))
	m.T0[ao].(func(*base.Module, i, i, i))(m, b, l, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	G = C
	goto o
n:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(aa+384)), 0, 4)))
	ah = Fn23998(m, ag, l1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		goto d
	}
	goto e
	goto e
}
func Fn27572(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) {
	a := m.M
	var c, D, E, F, d, r, G, H, e, s, J, K, f, t, L, N i
	var g, w, O, P, h, x, Q, R, l, y, S, T, n, z, U, V i
	var o, A, W, X, q, C, Y, Z, aa, ab, ac, ad, ae, af, ag, ah i
	var ai, aj, ak i
	var al j
	_, _, _, _, _, _, _, _, _ = G, J, L, O, Q, S, U, W, Y
	c = m.G0
	D = *I(p.Add(a, base.MemoryEA(m, 0, 17907332, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	m.T0[E].(func(*base.Module, i))(m, 17907332)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if l1 == 0 {
		goto c
	}
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17908312, 4)))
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
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17909280, 4)))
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
	f = *I(p.Add(a, base.MemoryEA(m, 0, 17910248, 4)))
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
	g = *I(p.Add(a, base.MemoryEA(m, 0, 17911216, 4)))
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
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17912184, 4)))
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
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17913152, 4)))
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
	n = *I(p.Add(a, base.MemoryEA(m, 0, 17914120, 4)))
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
	o = *I(p.Add(a, base.MemoryEA(m, 0, 17915088, 4)))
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
	q = *I(p.Add(a, base.MemoryEA(m, 0, 17916056, 4)))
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
	af = i(*B(p.Add(a, k[29])))
	*B(p.Add(a, base.MemoryEA(m, v(u(l10)), 0, 1))) = b(af)
D:
	if l11 == 0 {
		goto E
	}
	ag = *I(p.Add(a, k[30]))
	*I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4))) = ag
E:
	ah = *I(p.Add(a, k[31]))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	m.T0[ai].(func(*base.Module, i))(m, 17907332)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto F
	}
	return
b:
	return
a:
	aa = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ab = *I(p.Add(a, base.MemoryEA(m, 0, 17907332, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4)))
	m.T0[ac].(func(*base.Module, i))(m, 17907332)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto G
	}
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(al)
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
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn27761(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, c, t, w, x, y, z, l, A, C, D, E, n, g, F, G i
	var H, J, K, o, L, N, O, P, Q, R, h, S, T, U, d, V i
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, q, ai, e, aj i
	var r, ak, f i
	var al j
	s = m.G0
	c = s - 176
	m.G0 = c
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4584, 4)))
	if t == 0 {
		goto i
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = w
	Fn52178(m, 1765, 0, c+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	f = 1
b:
	m.G0 = c + 176
	return f
i:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5844, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 204, 4)))
	if z == 3 {
		goto e
	}
	l = 1
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6216, 1))))
	if A&l == 0 {
		goto e
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = C
	Fn52178(m, 1766, 0, c+16)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		f = l
		goto b
	}
d:
	return 0
e:
	E = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 1))) = b(E)
	n = 90
	*I(p.Add(a, v(u(c))+56)) = n
	*I(p.Add(a, v(u(c))+52)) = 15078284
	*I(p.Add(a, v(u(c))+48)) = n
	*I(p.Add(a, v(u(c))+44)) = c + 64
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if g != 0 {
		goto j
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	h = F
k:
	if h == 0 {
		goto c
	}
	S = Fn44959(m, h)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto c
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if 1 < u(U) {
		goto l
	}
	d = *I(p.Add(a, v(u(l1))+v(k[32])))
	Fn15659(m, c+174, d, 859068, 23)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 174, 1))))
	if W != 0 {
		goto f
	}
	Fn15659(m, c+172, d, 859149, 22)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = i(*B(p.Add(a, v(u(c))+172)))
	if Y != 0 {
		goto f
	}
	Fn15659(m, c+170, d, 829635, 19)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = i(*B(p.Add(a, v(u(c))+170)))
	if aa != 1 {
		goto g
	}
f:
	Fn15659(m, c+168, d, 903163, 20)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = i(*B(p.Add(a, v(u(c))+168)))
	if ac == 0 {
		goto g
	}
l:
	e = 0
h:
	aj = i(*B(p.Add(a, v(u(c))+60)))
	if aj != 1 {
		f = e
		goto b
	}
	r = 0
	*I(p.Add(a, v(u(c))+56)) = r
	*B(p.Add(a, v(u(c))+60)) = b(r)
	ak = *I(p.Add(a, v(u(c))+44))
	Fn9058(m, ak)
	a = m.M
	f = e
	goto b
a:
	ag = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 1))))
	if ah != 1 {
		goto m
	}
	q = 0
	*I(p.Add(a, v(u(c))+56)) = q
	*B(p.Add(a, v(u(c))+60)) = b(q)
	ai = *I(p.Add(a, v(u(c))+44))
	Fn9058(m, ai)
	a = m.M
m:
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
	goto d
c:
	ae = Fn27748(m, c, l1, l2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	e = ae
	goto h
j:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 144, 4)))
	J = m.T0[H].(func(*base.Module, i, i) i)(m, g, c+44)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto c
	}
	o = *I(p.Add(a, v(u(l2))+4))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 144, 4)))
	O = m.T0[N].(func(*base.Module, i, i) i)(m, o, c+44)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn11009(m, O)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	h = Q
	goto k
g:
	*I(p.Add(a, u(c))) = 829413
	Fn52178(m, 6038, 0, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	e = 1
	goto h
}
func Fn28134(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, ah, b, ai, g, h, D, E, F, o, aj, ak, al, q, r, c i
	var s, G, H, am, an, K, t, ao, ap, aq, L, N, O, P, k, ar i
	var z, l, w, d, as, at, Q, R, au, av, aw, e, S, ax, ay, az i
	var A, aA, aB, T, aC, U, V, aD, aE, W, X, Y, x, y, aF, Z i
	var aG, aa, ab, aH, ac, ad, f, aI, aJ, aK, C, ae, aL i
	var af, ag, aM, aN, aO j
	n = 0
	ah = m.G0
	b = ah - 32
	m.G0 = b
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5884, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	if D == 3 {
		q = n
		r = n
		c = n
		s = n
		goto b
	}
	E = *I(p.Add(a, v(u(l1))+12))
	F = *I(p.Add(a, v(u(h))+8))
	if E != F {
		goto f
	}
	o = 0
	q = o
	r = o
	c = o
	s = o
b:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	if G == H {
		P = 0
		goto g
	}
	am = *I(p.Add(a, v(u(g))+32))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4)))
	K = 0
	t = G
h:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(am+an<<2+i(u(t)>>6)&67108860)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao+t&255<<2)), 0, 4)))
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 109, 1))))
	L = 1
	N = K + (aq ^ L)
	O = t + L
	if H != O {
		K = N
		t = O
		goto h
	}
	P = N
g:
	k = Fn13858(m, h, P<<3)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto i
	}
	if k == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = g + 32
	z = b + 12
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	af = 32
	ag = base.I64_extend_i32_u(l)
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8))) = base.I64_extend_i32_u(w)<<(uint(af)%64) | ag
	d = *I(p.Add(a, v(u(l))+4))
	*J(p.Add(a, u(z))) = base.I64_extend_i32_u(d)<<(uint(af)%64) | ag
	if d == w {
		goto d
	}
	as = *I(p.Add(a, u(l)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	Q = 2
	R = as + at<<(uint(Q)%32)
	au = *I(p.Add(a, base.MemoryEA(m, v(u(R+i(u(d)>>6)&67108860)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au+d&255<<(uint(Q)%32))), 0, 4)))
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 109, 1))))
	if aw != 1 {
		A = d
		goto a
	}
	e = d + 1
j:
	if w == e {
		goto k
	}
	S = 1
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(R+i(u(e)>>6)&67108860)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax+e&255<<2)), 0, 4)))
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 109, 1))))
	if az != S {
		goto l
	}
	e = e + S
	goto j
f:
	*I(p.Add(a, v(u(l1))+12)) = F
	aj = *I(p.Add(a, v(u(l1))+8))
	ak = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, v(u(l1))+8)) = ak
	al = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+20)) = D
	q = al
	r = E
	c = h
	s = aj
	goto b
c:
	if c == 0 {
		goto m
	}
	aO = *J(p.Add(a, v(u(l1))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aO
	aL = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = aL
	*I(p.Add(a, v(u(l1))+8)) = s
	*I(p.Add(a, v(u(l1))+20)) = q
	*I(p.Add(a, v(u(l1))+12)) = r
m:
	m.G0 = b + 32
	return base.B2i32(k == 0)
n:
	T = *I(p.Add(a, v(u(b))+16))
	aC = *I(p.Add(a, v(u(b))+28))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 8, 4)))
	if T == U {
		ae = 0
		goto o
	}
	V = *I(p.Add(a, v(u(b))+12))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 20, 4)))
	W = aD + aE<<2
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	Y = *I(p.Add(a, v(u(b))+24))
	x = T
	y = 0
p:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(W+i(u(x)>>6)&67108860)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(aF+x&255<<2)), 0, 4)))
	if X == 0 {
		goto q
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	aa = aG + y<<3
r:
	ab = k + y<<3
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = Z
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4))) = aH
	ac = 1
	ad = y + ac
	f = x + ac
s:
	if Y != f {
		goto t
	}
	C = Y
u:
	if C != U {
		x = C
		y = ad
		goto p
	}
	ae = ad
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 4))) = k + ae<<3
	goto c
i:
	aA = i(m.ExcTag)
	aM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if c == 0 {
		goto v
	}
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aN
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = aB
	*I(p.Add(a, v(u(l1))+8)) = s
	*I(p.Add(a, v(u(l1))+20)) = q
	*I(p.Add(a, v(u(l1))+12)) = r
v:
	{
		m.ExcTag = u(aA)
		m.ExcVals[0] = v(aM)
		m.ExcPending = 1
	}
	return 0
d:
	goto n
a:
	*I(p.Add(a, v(u(z))+4)) = A
	goto d
l:
	A = e + 0
	goto a
k:
	A = w
	goto a
q:
	aa = Z + 56
	goto r
e:
	C = f
	goto u
t:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(W+i(u(f)>>6)&67108860)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI+f&255<<2)), 0, 4)))
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(aJ)), 109, 1))))
	if aK != 0 {
		f = f + 1
		goto s
	}
	goto e
	goto e
}
func Fn30628(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var a6, c, a7, a8, a9, V, W, X, Y, ba, bb, Z, aa, ab, bc, bd i
	var ac, ad, be, bf, ae, bg, bh, bi, z, L, af, f, r, ag, bj, N i
	var bk, bl, s, bm, bn, l, bo, n, bp, ah, bq, br, bs, ai, bt, bu i
	var bv, bw, t, bx, h, aj, ak, by, bz, bA, A, O, P, g, al, am i
	var bB, an, C, bC, ao, E, ap, aq, ar, bD, as, at, au, av, bE, aw i
	var ax, bF, ay, az, aA, bG, F, bH, e, G, aB, bI, bJ, bK, o, bL i
	var bM, aC, aD, bN, aE, bO, Q, H, bP, bQ, w, aF, bR, aG, bS, bT i
	var aH, bU, aI, bV, bW, bX, bY, q, aJ, bZ, b0, b1, b2, b3, aK, b4 i
	var b5, aL, b6, b7, b8, b9, aM, ca, R, S, cb, aN, aO, cc, aP, k i
	var cd, ce, aQ, cf, T, U, cg, aR, ch, aS, ci, x, y, cj, ck, cl i
	var cm, cn, aT, K, aU, aV, co, aW, aX, aY, aZ i
	var cp, cq, a0, cr, a1, a2, cs, a3, ct, a4, cu, a5 d
	var cv j
	_ = bv
	a6 = m.G0
	c = a6 - 32
	m.G0 = c
	Fn32403(m, l0, l2, l3)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = Fn32404(m, l0, l1, l4)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	V = c + 12
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	Y = W + i(u(X)>>2)&1073741820
	ba = *I(p.Add(a, v(u(l0))+8))
	if ba != W {
		goto n
	}
	Z = 0
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4))) = Z
	*I(p.Add(a, u(V))) = Y
	aa = c + 24
	ab = *I(p.Add(a, v(u(l0))+4))
	bc = *I(p.Add(a, v(u(l0))+16))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	ac = bc + bd
	ad = ab + i(u(ac)>>2)&1073741820
	be = *I(p.Add(a, v(u(l0))+8))
	if be != ab {
		goto p
	}
	ae = 0
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4))) = ae
	*I(p.Add(a, u(aa))) = ad
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	z = bg
	L = bh
	af = 0
r:
	f = L
	r = af
	ag = L + -3968
s:
	if f != bi {
		goto t
	}
	Fn32405(m, l0, l1, l2, l3, l5)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	N = c + 16
	*I(p.Add(a, v(u(c))+12)) = N
	*J(p.Add(a, v(u(c))+16)) = 0
	Fn31071(m, l0, c+12, c+24)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto f
	}
	bl = *I(p.Add(a, v(u(c))+12))
	s = bl
u:
	if s != N {
		goto v
	}
	if a8 == 0 {
		goto g
	}
	Fn32406(m, l1, l0, 2, l2, l3, c+24)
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
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	Z = bb + X&15*248
	goto o
p:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	ae = bf + ac&15*248
	goto q
z:
	aX = z + 4
	*I(p.Add(a, v(u(c))+12)) = aX
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	*I(p.Add(a, v(u(c))+16)) = aY
	z = aX
	L = aY
	af = K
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
	*I(p.Add(a, v(u(c))+16)) = aV
	co = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	aW = ag + aU
	if co != aW {
		f = aV
		r = K
		ag = aW
		goto s
	}
	goto z
f:
	ch = i(m.ExcTag)
	cv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aS = c + 12
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 4, 4)))
	Fn31554(m, aS, ci)
	a = m.M
	{
		m.ExcTag = u(ch)
		m.ExcVals[0] = v(cv)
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
	Fn32472(m, ce, cd, k+8)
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
	bw = *I(p.Add(a, v(u(c))+12))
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
	Fn31068(m, h+8, l0)
	a = m.M
	Fn31069(m, h, l0)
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
	cp = *D(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8)))
	if base.F64_ne(cp, d(0)) != 0 {
		goto c
	}
	am = g + 192
	cq = *D(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8)))
	if base.F64_ne(cq, d(0)) != 0 {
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
	cr = *D(p.Add(a, base.MemoryEA(m, v(u(au)), 8, 8)))
	a1 = base.F64_sub(a0, cr)
	a2 = *D(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 8)))
	cs = *D(p.Add(a, base.MemoryEA(m, v(u(au)), 16, 8)))
	a3 = base.F64_sub(a2, cs)
	*D(p.Add(a, u(al))) = base.F64_add(base.F64_mul(a1, a1), base.F64_mul(a3, a3))
	av = ak + E
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(aj+i(u(av)>>(uint(aq)%32))&ar)), 0, 4)))
	aw = bE + av&as*at
	ct = *D(p.Add(a, base.MemoryEA(m, v(u(aw)), 8, 8)))
	a4 = base.F64_sub(a0, ct)
	cu = *D(p.Add(a, base.MemoryEA(m, v(u(aw)), 16, 8)))
	a5 = base.F64_sub(a2, cu)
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
	Fn31316(m, l0, l1)
	a = m.M
	Fn31317(m, l1, l0)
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
	Fn31318(m, e)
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
	Fn31318(m, e)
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
	aA = c + 12
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 4, 4)))
	Fn31554(m, aA, bG)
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
	Fn31318(m, e)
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
func Fn30640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var a6, c, a7, a8, a9, V, W, X, Y, ba, bb, Z, aa, ab, bc, bd i
	var ac, ad, be, bf, ae, bg, bh, bi, z, L, af, f, r, ag, bj, N i
	var bk, bl, s, bm, bn, l, bo, n, bp, ah, bq, br, bs, ai, bt, bu i
	var bv, bw, t, bx, h, aj, ak, by, bz, bA, A, O, P, g, al, am i
	var bB, an, C, bC, ao, E, ap, aq, ar, bD, as, at, au, av, bE, aw i
	var ax, bF, ay, az, aA, bG, F, bH, e, G, aB, bI, bJ, bK, o, bL i
	var bM, aC, aD, bN, aE, bO, Q, H, bP, bQ, w, aF, bR, aG, bS, bT i
	var aH, bU, aI, bV, bW, bX, bY, q, aJ, bZ, b0, b1, b2, b3, aK, b4 i
	var b5, aL, b6, b7, b8, b9, aM, ca, R, S, cb, aN, aO, cc, aP, k i
	var cd, ce, aQ, cf, T, U, cg, aR, ch, aS, ci, x, y, cj, ck, cl i
	var cm, cn, aT, K, aU, aV, co, aW, aX, aY, aZ i
	var cp, cq, a0, cr, a1, a2, cs, a3, ct, a4, cu, a5 d
	var cv j
	_ = bv
	a6 = m.G0
	c = a6 - 32
	m.G0 = c
	Fn32592(m, l0, l2, l3)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = Fn32593(m, l0, l1, l4)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	V = c + 12
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	Y = W + i(u(X)>>2)&1073741820
	ba = *I(p.Add(a, v(u(l0))+8))
	if ba != W {
		goto n
	}
	Z = 0
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4))) = Z
	*I(p.Add(a, u(V))) = Y
	aa = c + 24
	ab = *I(p.Add(a, v(u(l0))+4))
	bc = *I(p.Add(a, v(u(l0))+16))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	ac = bc + bd
	ad = ab + i(u(ac)>>2)&1073741820
	be = *I(p.Add(a, v(u(l0))+8))
	if be != ab {
		goto p
	}
	ae = 0
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4))) = ae
	*I(p.Add(a, u(aa))) = ad
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	z = bg
	L = bh
	af = 0
r:
	f = L
	r = af
	ag = L + -3968
s:
	if f != bi {
		goto t
	}
	Fn32594(m, l0, l1, l2, l3, l5)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	N = c + 16
	*I(p.Add(a, v(u(c))+12)) = N
	*J(p.Add(a, v(u(c))+16)) = 0
	Fn31071(m, l0, c+12, c+24)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto f
	}
	bl = *I(p.Add(a, v(u(c))+12))
	s = bl
u:
	if s != N {
		goto v
	}
	if a8 == 0 {
		goto g
	}
	Fn32595(m, l1, l0, 2, l2, l3, c+24)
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
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	Z = bb + X&15*248
	goto o
p:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	ae = bf + ac&15*248
	goto q
z:
	aX = z + 4
	*I(p.Add(a, v(u(c))+12)) = aX
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	*I(p.Add(a, v(u(c))+16)) = aY
	z = aX
	L = aY
	af = K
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
	*I(p.Add(a, v(u(c))+16)) = aV
	co = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	aW = ag + aU
	if co != aW {
		f = aV
		r = K
		ag = aW
		goto s
	}
	goto z
f:
	ch = i(m.ExcTag)
	cv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aS = c + 12
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 4, 4)))
	Fn31554(m, aS, ci)
	a = m.M
	{
		m.ExcTag = u(ch)
		m.ExcVals[0] = v(cv)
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
	Fn32620(m, ce, cd, k+8)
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
	bw = *I(p.Add(a, v(u(c))+12))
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
	Fn31068(m, h+8, l0)
	a = m.M
	Fn31069(m, h, l0)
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
	cp = *D(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8)))
	if base.F64_ne(cp, d(0)) != 0 {
		goto c
	}
	am = g + 192
	cq = *D(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8)))
	if base.F64_ne(cq, d(0)) != 0 {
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
	cr = *D(p.Add(a, base.MemoryEA(m, v(u(au)), 8, 8)))
	a1 = base.F64_sub(a0, cr)
	a2 = *D(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 8)))
	cs = *D(p.Add(a, base.MemoryEA(m, v(u(au)), 16, 8)))
	a3 = base.F64_sub(a2, cs)
	*D(p.Add(a, u(al))) = base.F64_add(base.F64_mul(a1, a1), base.F64_mul(a3, a3))
	av = ak + E
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(aj+i(u(av)>>(uint(aq)%32))&ar)), 0, 4)))
	aw = bE + av&as*at
	ct = *D(p.Add(a, base.MemoryEA(m, v(u(aw)), 8, 8)))
	a4 = base.F64_sub(a0, ct)
	cu = *D(p.Add(a, base.MemoryEA(m, v(u(aw)), 16, 8)))
	a5 = base.F64_sub(a2, cu)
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
	Fn31316(m, l0, l1)
	a = m.M
	Fn31317(m, l1, l0)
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
	Fn31318(m, e)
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
	Fn31318(m, e)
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
	aA = c + 12
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 4, 4)))
	Fn31554(m, aA, bG)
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
	Fn31318(m, e)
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
func Fn30661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var a6, c, a7, a8, a9, V, W, X, Y, ba, bb, Z, aa, ab, bc, bd i
	var ac, ad, be, bf, ae, bg, bh, bi, z, L, af, f, r, ag, bj, N i
	var bk, bl, s, bm, bn, l, bo, n, bp, ah, bq, br, bs, ai, bt, bu i
	var bv, bw, t, bx, h, aj, ak, by, bz, bA, A, O, P, g, al, am i
	var bB, an, C, bC, ao, E, ap, aq, ar, bD, as, at, au, av, bE, aw i
	var ax, bF, ay, az, aA, bG, F, bH, e, G, aB, bI, bJ, bK, o, bL i
	var bM, aC, aD, bN, aE, bO, Q, H, bP, bQ, w, aF, bR, aG, bS, bT i
	var aH, bU, aI, bV, bW, bX, bY, q, aJ, bZ, b0, b1, b2, b3, aK, b4 i
	var b5, aL, b6, b7, b8, b9, aM, ca, R, S, cb, aN, aO, cc, aP, k i
	var cd, ce, aQ, cf, T, U, cg, aR, ch, aS, ci, x, y, cj, ck, cl i
	var cm, cn, aT, K, aU, aV, co, aW, aX, aY, aZ i
	var cp, cq, a0, cr, a1, a2, cs, a3, ct, a4, cu, a5 d
	var cv j
	_ = bv
	a6 = m.G0
	c = a6 - 32
	m.G0 = c
	Fn31066(m, l0, l2, l3)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = Fn31067(m, l0, l1, l4)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	V = c + 12
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	Y = W + i(u(X)>>2)&1073741820
	ba = *I(p.Add(a, v(u(l0))+8))
	if ba != W {
		goto n
	}
	Z = 0
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4))) = Z
	*I(p.Add(a, u(V))) = Y
	aa = c + 24
	ab = *I(p.Add(a, v(u(l0))+4))
	bc = *I(p.Add(a, v(u(l0))+16))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	ac = bc + bd
	ad = ab + i(u(ac)>>2)&1073741820
	be = *I(p.Add(a, v(u(l0))+8))
	if be != ab {
		goto p
	}
	ae = 0
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4))) = ae
	*I(p.Add(a, u(aa))) = ad
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	z = bg
	L = bh
	af = 0
r:
	f = L
	r = af
	ag = L + -3968
s:
	if f != bi {
		goto t
	}
	Fn31070(m, l0, l1, l2, l3, l5)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	N = c + 16
	*I(p.Add(a, v(u(c))+12)) = N
	*J(p.Add(a, v(u(c))+16)) = 0
	Fn31071(m, l0, c+12, c+24)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto f
	}
	bl = *I(p.Add(a, v(u(c))+12))
	s = bl
u:
	if s != N {
		goto v
	}
	if a8 == 0 {
		goto g
	}
	Fn31072(m, l1, l0, 2, l2, l3, c+24)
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
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	Z = bb + X&15*248
	goto o
p:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	ae = bf + ac&15*248
	goto q
z:
	aX = z + 4
	*I(p.Add(a, v(u(c))+12)) = aX
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	*I(p.Add(a, v(u(c))+16)) = aY
	z = aX
	L = aY
	af = K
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
	*I(p.Add(a, v(u(c))+16)) = aV
	co = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	aW = ag + aU
	if co != aW {
		f = aV
		r = K
		ag = aW
		goto s
	}
	goto z
f:
	ch = i(m.ExcTag)
	cv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aS = c + 12
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 4, 4)))
	Fn31554(m, aS, ci)
	a = m.M
	{
		m.ExcTag = u(ch)
		m.ExcVals[0] = v(cv)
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
	Fn31308(m, ce, cd, k+8)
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
	bw = *I(p.Add(a, v(u(c))+12))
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
	Fn31068(m, h+8, l0)
	a = m.M
	Fn31069(m, h, l0)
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
	cp = *D(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8)))
	if base.F64_ne(cp, d(0)) != 0 {
		goto c
	}
	am = g + 192
	cq = *D(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8)))
	if base.F64_ne(cq, d(0)) != 0 {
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
	cr = *D(p.Add(a, base.MemoryEA(m, v(u(au)), 8, 8)))
	a1 = base.F64_sub(a0, cr)
	a2 = *D(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 8)))
	cs = *D(p.Add(a, base.MemoryEA(m, v(u(au)), 16, 8)))
	a3 = base.F64_sub(a2, cs)
	*D(p.Add(a, u(al))) = base.F64_add(base.F64_mul(a1, a1), base.F64_mul(a3, a3))
	av = ak + E
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(aj+i(u(av)>>(uint(aq)%32))&ar)), 0, 4)))
	aw = bE + av&as*at
	ct = *D(p.Add(a, base.MemoryEA(m, v(u(aw)), 8, 8)))
	a4 = base.F64_sub(a0, ct)
	cu = *D(p.Add(a, base.MemoryEA(m, v(u(aw)), 16, 8)))
	a5 = base.F64_sub(a2, cu)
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
	Fn31316(m, l0, l1)
	a = m.M
	Fn31317(m, l1, l0)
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
	Fn31318(m, e)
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
	Fn31318(m, e)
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
	aA = c + 12
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 4, 4)))
	Fn31554(m, aA, bG)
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
	Fn31318(m, e)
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
func Fn30667(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var a6, c, a7, a8, a9, V, W, X, Y, ba, bb, Z, aa, ab, bc, bd i
	var ac, ad, be, bf, ae, bg, bh, bi, z, L, af, f, r, ag, bj, N i
	var bk, bl, s, bm, bn, l, bo, n, bp, ah, bq, br, bs, ai, bt, bu i
	var bv, bw, t, bx, h, aj, ak, by, bz, bA, A, O, P, g, al, am i
	var bB, an, C, bC, ao, E, ap, aq, ar, bD, as, at, au, av, bE, aw i
	var ax, bF, ay, az, aA, bG, F, bH, e, G, aB, bI, bJ, bK, o, bL i
	var bM, aC, aD, bN, aE, bO, Q, H, bP, bQ, w, aF, bR, aG, bS, bT i
	var aH, bU, aI, bV, bW, bX, bY, q, aJ, bZ, b0, b1, b2, b3, aK, b4 i
	var b5, aL, b6, b7, b8, b9, aM, ca, R, S, cb, aN, aO, cc, aP, k i
	var cd, ce, aQ, cf, T, U, cg, aR, ch, aS, ci, x, y, cj, ck, cl i
	var cm, cn, aT, K, aU, aV, co, aW, aX, aY, aZ i
	var cp, cq, a0, cr, a1, a2, cs, a3, ct, a4, cu, a5 d
	var cv j
	_ = bv
	a6 = m.G0
	c = a6 - 32
	m.G0 = c
	Fn31929(m, l0, l2, l3)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = Fn31930(m, l0, l1, l4)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	V = c + 12
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	Y = W + i(u(X)>>2)&1073741820
	ba = *I(p.Add(a, v(u(l0))+8))
	if ba != W {
		goto n
	}
	Z = 0
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4))) = Z
	*I(p.Add(a, u(V))) = Y
	aa = c + 24
	ab = *I(p.Add(a, v(u(l0))+4))
	bc = *I(p.Add(a, v(u(l0))+16))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	ac = bc + bd
	ad = ab + i(u(ac)>>2)&1073741820
	be = *I(p.Add(a, v(u(l0))+8))
	if be != ab {
		goto p
	}
	ae = 0
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4))) = ae
	*I(p.Add(a, u(aa))) = ad
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	z = bg
	L = bh
	af = 0
r:
	f = L
	r = af
	ag = L + -3968
s:
	if f != bi {
		goto t
	}
	Fn31931(m, l0, l1, l2, l3, l5)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	N = c + 16
	*I(p.Add(a, v(u(c))+12)) = N
	*J(p.Add(a, v(u(c))+16)) = 0
	Fn31071(m, l0, c+12, c+24)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto f
	}
	bl = *I(p.Add(a, v(u(c))+12))
	s = bl
u:
	if s != N {
		goto v
	}
	if a8 == 0 {
		goto g
	}
	Fn31932(m, l1, l0, 2, l2, l3, c+24)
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
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	Z = bb + X&15*248
	goto o
p:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	ae = bf + ac&15*248
	goto q
z:
	aX = z + 4
	*I(p.Add(a, v(u(c))+12)) = aX
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	*I(p.Add(a, v(u(c))+16)) = aY
	z = aX
	L = aY
	af = K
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
	*I(p.Add(a, v(u(c))+16)) = aV
	co = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	aW = ag + aU
	if co != aW {
		f = aV
		r = K
		ag = aW
		goto s
	}
	goto z
f:
	ch = i(m.ExcTag)
	cv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aS = c + 12
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 4, 4)))
	Fn31554(m, aS, ci)
	a = m.M
	{
		m.ExcTag = u(ch)
		m.ExcVals[0] = v(cv)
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
	Fn31979(m, ce, cd, k+8)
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
	bw = *I(p.Add(a, v(u(c))+12))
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
	Fn31068(m, h+8, l0)
	a = m.M
	Fn31069(m, h, l0)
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
	cp = *D(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8)))
	if base.F64_ne(cp, d(0)) != 0 {
		goto c
	}
	am = g + 192
	cq = *D(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8)))
	if base.F64_ne(cq, d(0)) != 0 {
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
	cr = *D(p.Add(a, base.MemoryEA(m, v(u(au)), 8, 8)))
	a1 = base.F64_sub(a0, cr)
	a2 = *D(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 8)))
	cs = *D(p.Add(a, base.MemoryEA(m, v(u(au)), 16, 8)))
	a3 = base.F64_sub(a2, cs)
	*D(p.Add(a, u(al))) = base.F64_add(base.F64_mul(a1, a1), base.F64_mul(a3, a3))
	av = ak + E
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(aj+i(u(av)>>(uint(aq)%32))&ar)), 0, 4)))
	aw = bE + av&as*at
	ct = *D(p.Add(a, base.MemoryEA(m, v(u(aw)), 8, 8)))
	a4 = base.F64_sub(a0, ct)
	cu = *D(p.Add(a, base.MemoryEA(m, v(u(aw)), 16, 8)))
	a5 = base.F64_sub(a2, cu)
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
	Fn31316(m, l0, l1)
	a = m.M
	Fn31317(m, l1, l0)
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
	Fn31318(m, e)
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
	Fn31318(m, e)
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
	aA = c + 12
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 4, 4)))
	Fn31554(m, aA, bG)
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
	Fn31318(m, e)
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
func Fn36541(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, d, r, s, t, w, e, x, c, y, z, f, A, B, g i
	var C, D, h, E, F, G, l, H, K, L, N, O, P, Q, R, S i
	var T, U, V, W, X, Y, n, Z, aa, o, ab, ac, ad, ae, af i
	var ag, ah, ai j
	_, _, _, _, _, _ = N, Q, T, V, X, ae
	q = m.G0
	b = q - 48
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	if d == 0 {
		goto g
	}
	r = Fn16390(m, d, 20000, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto h
	}
	if r != 0 {
		goto i
	}
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10844356
	t = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = t
	*J(p.Add(a, v(u(l0))+4)) = 0
	w = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = w
	e = Fn36599(m, l1, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	if e == 0 {
		goto j
	}
	c = 0
k:
	if u(e) <= u(c) {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 10842864
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 0
	y = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = y
	z = *I(p.Add(a, k[33]))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = z
	f = *I(p.Add(a, v(u(l1))+36))
	if f == 0 {
		goto d
	}
	A = Fn16390(m, f, 20000, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto d
	}
	g = Fn9036(m, 4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 9706668
	Fn9040(m, g, 9706680, 3542)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ad = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ae = Fn35013(m, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(ai)
		m.ExcPending = 1
	}
b:
	return
j:
	o = Fn9036(m, 4)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 9706668
	Fn9040(m, o, 9706680, 3542)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	goto e
i:
	n = Fn9036(m, 4)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 9706668
	Fn9040(m, n, 9706680, 3542)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	goto b
m:
	V = Fn30458(m, b+8)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	X = Fn30458(m, b+28)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	c = c + 1
	goto k
l:
	m.G0 = b + 48
	return
a:
	S = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	T = Fn30458(m, b+28)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	{
		m.ExcTag = u(S)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
	goto c
d:
	h = Fn36535(m, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn36536(m, l1, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 2 {
		goto n
	}
	l = Fn9036(m, 4)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 9706668
	Fn9040(m, l, 9706680, 3542)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto e
n:
	Fn36538(m, b+8, l1, h)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn34814(m, l0+4, b+8)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		goto m
	}
	P = i(m.ExcTag)
	ag = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Q = Fn30458(m, b+8)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(ag)
		m.ExcPending = 1
	}
	goto a
f:
	goto b
	goto b
}
func Fn36550(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, d, r, s, t, w, e, x, c, y, z, f, A, B, g i
	var C, D, h, E, F, G, l, H, K, L, N, O, P, Q, R, S i
	var T, U, V, W, X, Y, n, Z, aa, o, ab, ac, ad, ae, af i
	var ag, ah, ai j
	_, _, _, _, _, _ = N, Q, T, V, X, ae
	q = m.G0
	b = q - 48
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	if d == 0 {
		goto g
	}
	r = Fn16390(m, d, 20000, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto h
	}
	if r != 0 {
		goto i
	}
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10844552
	t = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = t
	*J(p.Add(a, v(u(l0))+4)) = 0
	w = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = w
	e = Fn36606(m, l1, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	if e == 0 {
		goto j
	}
	c = 0
k:
	if u(e) <= u(c) {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 10843052
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 0
	y = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = y
	z = *I(p.Add(a, k[33]))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = z
	f = *I(p.Add(a, v(u(l1))+36))
	if f == 0 {
		goto d
	}
	A = Fn16390(m, f, 20000, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto d
	}
	g = Fn9036(m, 4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 9706668
	Fn9040(m, g, 9706680, 3542)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ad = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ae = Fn35028(m, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(ai)
		m.ExcPending = 1
	}
b:
	return
j:
	o = Fn9036(m, 4)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 9706668
	Fn9040(m, o, 9706680, 3542)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	goto e
i:
	n = Fn9036(m, 4)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 9706668
	Fn9040(m, n, 9706680, 3542)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	goto b
m:
	V = Fn30511(m, b+8)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	X = Fn30511(m, b+28)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	c = c + 1
	goto k
l:
	m.G0 = b + 48
	return
a:
	S = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	T = Fn30511(m, b+28)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	{
		m.ExcTag = u(S)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
	goto c
d:
	h = Fn36544(m, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn36545(m, l1, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 2 {
		goto n
	}
	l = Fn9036(m, 4)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 9706668
	Fn9040(m, l, 9706680, 3542)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto e
n:
	Fn36547(m, b+8, l1, h)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn34824(m, l0+4, b+8)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		goto m
	}
	P = i(m.ExcTag)
	ag = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Q = Fn30511(m, b+8)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(ag)
		m.ExcPending = 1
	}
	goto a
f:
	goto b
	goto b
}
func Fn37519(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, b, c, s, t, w, x, y, z, A, B, f, C, g, h, D i
	var l, E, F, G, n, H, K, L, N, O, P, d, Q, R, S, T i
	var U, e, V, W, o, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah i
	var ai, aj, ak, al, am, an, ao, ap, aq, ar i
	var q, as, at, au j
	_, _ = O, aq
	r = m.G0
	b = r - 48
	m.G0 = b
	c = Fn9012(m, 20)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10844680
	t = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = t
	*J(p.Add(a, v(u(c))+4)) = 0
	w = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = w
	Fn35056(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, u(c)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 52, 4)))
	m.T0[z].(func(*base.Module, i))(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	f = B
e:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if f == C {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 10843676
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = g
	q = 0
	*J(p.Add(a, v(u(b))+12)) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = g
	*J(p.Add(a, v(u(b))+32)) = q
	*I(p.Add(a, v(u(b))+28)) = 10843264
	*I(p.Add(a, v(u(b))+8)) = 10843180
	h = *I(p.Add(a, k[33]))
	*I(p.Add(a, v(u(b))+24)) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = h
	Fn37529(m, f, b+4, l0+8, b+3, b+2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto d
	}
	l = b + 4
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	if E != F {
		n = 0
		goto g
	}
	G = Fn31106(m, b+32)
	a = m.M
	n = G
g:
	if n != 0 {
		goto h
	}
	H = *I(p.Add(a, u(c)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 32, 4)))
	m.T0[K].(func(*base.Module, i, i))(m, c, b+4)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto d
	}
h:
	aq = Fn30680(m, b+4)
	a = m.M
	ar = m.ExcPending
	if ar == 0 {
		f = f + 44
		goto e
	}
a:
	return 0
b:
	am = i(m.ExcTag)
	au = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	an = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 4, 4)))
	m.T0[ao].(func(*base.Module, i))(m, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	{
		m.ExcTag = u(am)
		m.ExcVals[0] = v(au)
		m.ExcPending = 1
	}
	goto a
f:
	d = Fn9012(m, 20)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10844680
	R = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = R
	*J(p.Add(a, v(u(d))+4)) = 0
	S = *I(p.Add(a, k[33]))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = S
	T = *I(p.Add(a, v(u(c))+8))
	U = *I(p.Add(a, v(u(c))+4))
	e = U
i:
	if e == T {
		goto j
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 44, 4)))
	o = m.T0[W].(func(*base.Module, i) i)(m, e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 44, 4)))
	aa = m.T0[Z].(func(*base.Module, i) i)(m, o)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	if u(aa) < 4 {
		goto k
	}
	ac = *I(p.Add(a, u(d)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 28, 4)))
	m.T0[ad].(func(*base.Module, i, i))(m, d, e)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
k:
	e = e + 44
	goto i
d:
	N = i(m.ExcTag)
	as = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	O = Fn30680(m, b+4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(as)
		m.ExcPending = 1
	}
	goto b
j:
	aj = *I(p.Add(a, u(c)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	m.T0[ak].(func(*base.Module, i))(m, c)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.G0 = b + 48
	return d
c:
	af = i(m.ExcTag)
	at = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4)))
	m.T0[ah].(func(*base.Module, i))(m, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(at)
		m.ExcPending = 1
	}
	goto b
	goto a
}
func Fn37644(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, L, c, N, O, x, y, P, z, Q, A, d, R, S, T, U i
	var V, C, e, D, f, E, g, F, W, X, Y, Z, G, h, k, aa i
	var ab, l, ac, ad, ae, H, n, af, K, o, ag, q, ah, ai, r, aj i
	var ak i
	var s, t, al, am j
	_, _, _ = S, ad, ak
	w = 0
	L = m.G0
	c = L - 160
	m.G0 = c
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = s
	*I(p.Add(a, v(u(c))+20)) = l1
	*I(p.Add(a, v(u(c))+16)) = l0
	*B(p.Add(a, v(u(c))+8)) = b(w)
	*I(p.Add(a, v(u(c))+12)) = c + 16
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = w
	*J(p.Add(a, v(u(c))+84)) = s
	Fn37646(m, l0, c+7, c+84, l1, 0, 10)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = 1
	*B(p.Add(a, v(u(c))+80)) = b(O)
	*I(p.Add(a, v(u(c))+76)) = 0
	*I(p.Add(a, v(u(c))+60)) = l1
	*I(p.Add(a, v(u(c))+56)) = l0
	*I(p.Add(a, v(u(c))+72)) = c + 8
	*I(p.Add(a, v(u(c))+68)) = c + 24
	*I(p.Add(a, v(u(c))+64)) = c + 7
	*I(p.Add(a, v(u(c))+52)) = l1
	*I(p.Add(a, v(u(c))+48)) = l1
	x = *I(p.Add(a, v(u(c))+88))
	y = *I(p.Add(a, v(u(c))+84))
	P = base.I32_div_s(x-y, i(104))
	if u(P) < 17 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4))) = 0
	*J(p.Add(a, v(u(c))+148)) = 0
	t = 9221120237041090560
	*J(p.Add(a, v(u(c))+112)) = t
	*J(p.Add(a, v(u(c))+104)) = t
	*J(p.Add(a, v(u(c))+136)) = t
	*J(p.Add(a, v(u(c))+128)) = t
	z = 10841320
	*I(p.Add(a, v(u(c))+96)) = z
	*I(p.Add(a, v(u(c))+120)) = z
	Q = m.G0
	A = 32
	d = Q - A
	m.G0 = d
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(d))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = c + 96
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = d
	*I(p.Add(a, v(u(d))+20)) = d + 8
	Fn30816(m, d+16)
	a = m.M
	m.G0 = d + A
	Fn30835(m, c+84, c+96, c+148, c+52)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	S = Fn37647(m, c+96, c+148, 0, c+56, c+52, c+48)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	ae = m.G0
	H = 16
	n = ae - H
	m.G0 = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = c + 148
	Fn30847(m, n+12)
	a = m.M
	m.G0 = n + H
c:
	af = m.G0
	K = 16
	o = af - K
	m.G0 = o
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4))) = c + 84
	Fn30804(m, o+12)
	a = m.M
	m.G0 = o + K
	ag = i(*B(p.Add(a, v(u(c))+8)))
	q = c + 24
	Fn31709(m, q)
	a = m.M
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	ai = *I(p.Add(a, v(u(q))+4))
	r = ai
e:
	if r == ah {
		goto f
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	Fn9018(m, aj, 3952)
	a = m.M
	r = r + 4
	goto e
a:
	Y = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Z = m.G0
	G = 16
	h = Z - G
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = c + 84
	Fn30804(m, h+12)
	a = m.M
	m.G0 = h + G
	k = c + 24
	Fn31709(m, k)
	a = m.M
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	ab = *I(p.Add(a, v(u(k))+4))
	l = ab
g:
	if l == aa {
		goto h
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Fn9018(m, ac, 3952)
	a = m.M
	l = l + 4
	goto g
d:
	D = x
	f = y
i:
	if f == D {
		goto c
	}
	E = f + 104
	g = E
j:
	F = *I(p.Add(a, v(u(c))+88))
	if g != F {
		goto k
	}
	D = F
	f = E
	goto i
b:
	U = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	V = m.G0
	C = 16
	e = V - C
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = c + 148
	Fn30847(m, e+12)
	a = m.M
	m.G0 = e + C
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
	goto a
k:
	W = Fn37648(m, c+56, f, g)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		g = g + 104
		goto j
	}
	goto c
l:
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
	return 0
h:
	ad = Fn31710(m, k)
	a = m.M
	goto l
m:
	m.G0 = c + 160
	return ag
f:
	ak = Fn31710(m, q)
	a = m.M
	goto m
}
func Fn37718(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, L, c, N, O, x, y, P, z, Q, A, d, R, S, T, U i
	var V, C, e, D, f, E, g, F, W, X, Y, Z, G, h, k, aa i
	var ab, l, ac, ad, ae, H, n, af, K, o, ag, q, ah, ai, r, aj i
	var ak i
	var s, t, al, am j
	_, _, _ = S, ad, ak
	w = 0
	L = m.G0
	c = L - 160
	m.G0 = c
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = s
	*I(p.Add(a, v(u(c))+20)) = l1
	*I(p.Add(a, v(u(c))+16)) = l0
	*B(p.Add(a, v(u(c))+8)) = b(w)
	*I(p.Add(a, v(u(c))+12)) = c + 16
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = w
	*J(p.Add(a, v(u(c))+84)) = s
	Fn37720(m, l0, c+7, c+84, l1, 0, 10)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = 1
	*B(p.Add(a, v(u(c))+80)) = b(O)
	*I(p.Add(a, v(u(c))+76)) = 0
	*I(p.Add(a, v(u(c))+60)) = l1
	*I(p.Add(a, v(u(c))+56)) = l0
	*I(p.Add(a, v(u(c))+72)) = c + 8
	*I(p.Add(a, v(u(c))+68)) = c + 24
	*I(p.Add(a, v(u(c))+64)) = c + 7
	*I(p.Add(a, v(u(c))+52)) = l1
	*I(p.Add(a, v(u(c))+48)) = l1
	x = *I(p.Add(a, v(u(c))+88))
	y = *I(p.Add(a, v(u(c))+84))
	P = base.I32_div_s(x-y, i(104))
	if u(P) < 17 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4))) = 0
	*J(p.Add(a, v(u(c))+148)) = 0
	t = 9221120237041090560
	*J(p.Add(a, v(u(c))+112)) = t
	*J(p.Add(a, v(u(c))+104)) = t
	*J(p.Add(a, v(u(c))+136)) = t
	*J(p.Add(a, v(u(c))+128)) = t
	z = 10841392
	*I(p.Add(a, v(u(c))+96)) = z
	*I(p.Add(a, v(u(c))+120)) = z
	Q = m.G0
	A = 32
	d = Q - A
	m.G0 = d
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(d))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = c + 96
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = d
	*I(p.Add(a, v(u(d))+20)) = d + 8
	Fn32855(m, d+16)
	a = m.M
	m.G0 = d + A
	Fn32890(m, c+84, c+96, c+148, c+52)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	S = Fn37721(m, c+96, c+148, 0, c+56, c+52, c+48)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	ae = m.G0
	H = 16
	n = ae - H
	m.G0 = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = c + 148
	Fn32902(m, n+12)
	a = m.M
	m.G0 = n + H
c:
	af = m.G0
	K = 16
	o = af - K
	m.G0 = o
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4))) = c + 84
	Fn32841(m, o+12)
	a = m.M
	m.G0 = o + K
	ag = i(*B(p.Add(a, v(u(c))+8)))
	q = c + 24
	Fn33635(m, q)
	a = m.M
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	ai = *I(p.Add(a, v(u(q))+4))
	r = ai
e:
	if r == ah {
		goto f
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	Fn9018(m, aj, 3952)
	a = m.M
	r = r + 4
	goto e
a:
	Y = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Z = m.G0
	G = 16
	h = Z - G
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = c + 84
	Fn32841(m, h+12)
	a = m.M
	m.G0 = h + G
	k = c + 24
	Fn33635(m, k)
	a = m.M
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	ab = *I(p.Add(a, v(u(k))+4))
	l = ab
g:
	if l == aa {
		goto h
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Fn9018(m, ac, 3952)
	a = m.M
	l = l + 4
	goto g
d:
	D = x
	f = y
i:
	if f == D {
		goto c
	}
	E = f + 104
	g = E
j:
	F = *I(p.Add(a, v(u(c))+88))
	if g != F {
		goto k
	}
	D = F
	f = E
	goto i
b:
	U = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	V = m.G0
	C = 16
	e = V - C
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = c + 148
	Fn32902(m, e+12)
	a = m.M
	m.G0 = e + C
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
	goto a
k:
	W = Fn37722(m, c+56, f, g)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		g = g + 104
		goto j
	}
	goto c
l:
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
	return 0
h:
	ad = Fn33636(m, k)
	a = m.M
	goto l
m:
	m.G0 = c + 160
	return ag
f:
	ak = Fn33636(m, q)
	a = m.M
	goto m
}
func Fn40373(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var ac, c, g, C, E, ad, F, ae, af, G, ag, ah, ai, H, aj, K i
	var o, q, f, e, r, s, t, w, L, ak, al, N, O, am, P, x i
	var an, ao, h, Q, k, y, R, S, l, T, U, ap, V, W, X, Y i
	var Z i
	var n, z, A, aq j
	var ar, aa, as, at, ab d
	ac = m.G0
	c = ac - 80
	m.G0 = c
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	g = base.I32_wrap_i64(n)
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	C = base.I32_wrap_i64(z)
	if g == C {
		goto b
	}
	if g+24 != C {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = g
	if n&4294967296 == 0 {
		goto e
	}
	E = 0
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = g + E
	ar = Fn40503(m, c+24, l2)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ab = ar
g:
	m.G0 = c + 80
	return ab
b:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	ae = *I(p.Add(a, u(l2)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 44, 4)))
	G = m.T0[af].(func(*base.Module, i) i)(m, l2)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn32197(m, c+16, l2)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	A = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = A
	ai = *I(p.Add(a, v(u(c))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = A
	*J(p.Add(a, v(u(c))+8)) = n
	*J(p.Add(a, u(c))) = z
	H = 0
	*I(p.Add(a, v(u(c))+60)) = H
	*J(p.Add(a, v(u(c))+52)) = A
	*J(p.Add(a, v(u(c))+24)) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8))) = z
	Fn40504(m, c+52, c+8, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+72)) = 0
	K = base.B2i32(u(G) < 2)
	if u(G) < 2 {
		goto h
	}
	o = 24
i:
	q = 0
	f = F
	e = F
	r = H
	s = q
	t = q
	w = q
	L = 1
j:
	if e == ai {
		k = r
		y = s
		R = t
		S = w
		goto k
	}
	*I(p.Add(a, v(u(c))+32)) = 1
	*I(p.Add(a, v(u(c))+24)) = f
	*I(p.Add(a, v(u(c))+28)) = o + f
	Fn40505(m, c+52, c+24, c+72)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+28)) = e + o
	*I(p.Add(a, v(u(c))+24)) = e
	aa = Fn40506(m, c+72, c+24)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	as = *D(p.Add(a, v(u(c))+40))
	if (L|base.F64_lt(aa, as))&1 == 0 {
		V = r
		W = s
		X = t
		Y = w
		goto d
	}
	*D(p.Add(a, v(u(c))+40)) = aa
	N = *I(p.Add(a, v(u(c))+76))
	O = *I(p.Add(a, v(u(c))+72))
	am = m.G0
	P = 16
	x = am - P
	m.G0 = x
	an = Fn29441(m, c+40, c+64, x+15)
	a = m.M
	m.G0 = x + P
	if an == 0 {
		goto l
	}
	k = f
	y = K
	R = O
	S = N
k:
	l = c + 52
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	if T == 0 {
		goto m
	}
	Fn40531(m, T, l)
	a = m.M
	*I(p.Add(a, v(u(l))+8)) = 0
m:
	*J(p.Add(a, u(l))) = 0
	*I(p.Add(a, v(u(c))+32)) = k
	*I(p.Add(a, v(u(c))+28)) = S
	*I(p.Add(a, v(u(c))+24)) = R
	*B(p.Add(a, v(u(c))+36)) = b(y)
	*I(p.Add(a, v(u(c))+52)) = k
	if y&1 != 0 {
		goto n
	}
	U = 24
o:
	*I(p.Add(a, v(u(c))+56)) = k + U
	at = Fn40506(m, c+24, c+52)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	ab = at
	goto g
e:
	E = 24
	goto f
a:
	return d(0)
h:
	o = 0
	goto i
d:
	Z = 24
	f = f + Z
	e = e + Z
	r = V
	s = W
	t = X
	w = Y
	L = 0
	goto j
l:
	V = e
	W = K
	X = O
	Y = N
	goto d
c:
	ao = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	h = c + 52
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	if Q == 0 {
		goto p
	}
	Fn40531(m, Q, h)
	a = m.M
	*I(p.Add(a, v(u(h))+8)) = 0
p:
	*J(p.Add(a, u(h))) = 0
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	goto a
n:
	U = 0
	goto o
}
func Fn40759(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var ab, b, s, n, t, w, x, y, z, A, ac, ad, o, B, C, E i
	var F, G, H, K, h, ae, L, c, k, N, O, af, P, e, Q, R i
	var S, ag, T, f, U, ah, V, g, r, W, q, l, X, Y, Z i
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax d
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN d
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, aa d
	var a3, a4, a5, a6 j
	ab = m.G0
	b = ab - 320
	m.G0 = b
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ai = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 264, 8))) = ai
	aj = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 272, 8))) = aj
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 304, 4))) = l0
	n = 10841392
	*I(p.Add(a, v(u(b))+280)) = n
	*I(p.Add(a, v(u(b))+256)) = n
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ak = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	*D(p.Add(a, v(u(b))+288)) = ak
	al = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 8)))
	*D(p.Add(a, v(u(b))+296)) = al
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	am = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	*D(p.Add(a, v(u(b))+200)) = am
	an = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 8)))
	*D(p.Add(a, v(u(b))+208)) = an
	*I(p.Add(a, v(u(b))+240)) = l1
	*I(p.Add(a, v(u(b))+216)) = n
	*I(p.Add(a, v(u(b))+192)) = n
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	*D(p.Add(a, v(u(b))+224)) = ao
	ap = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 8)))
	*D(p.Add(a, v(u(b))+232)) = ap
	y = 8
	z = b + y
	A = l2 + y
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = a3
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, u(b))) = a4
	Fn40783(m, b+16, b, b+256, b+192)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		return d(0)
	}
	ad = *I(p.Add(a, v(u(b))+16))
	if ad != 0 {
		aa = d(0)
	} else {
		o = 10841392
		*I(p.Add(a, v(u(b))+40)) = o
		*I(p.Add(a, v(u(b))+16)) = o
		B = *I(p.Add(a, u(l0)))
		aq = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 8)))
		*D(p.Add(a, v(u(b))+24)) = aq
		ar = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 16, 8)))
		*D(p.Add(a, v(u(b))+32)) = ar
		C = *I(p.Add(a, v(u(l0))+4))
		as = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 8)))
		*D(p.Add(a, v(u(b))+48)) = as
		at = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 16, 8)))
		*D(p.Add(a, v(u(b))+56)) = at
		*I(p.Add(a, v(u(b))+280)) = o
		*I(p.Add(a, v(u(b))+256)) = o
		E = *I(p.Add(a, u(l1)))
		au = *D(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 8)))
		*D(p.Add(a, v(u(b))+264)) = au
		av = *D(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 8)))
		*D(p.Add(a, v(u(b))+272)) = av
		F = *I(p.Add(a, v(u(l1))+4))
		aw = *D(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8)))
		*D(p.Add(a, v(u(b))+288)) = aw
		ax = *D(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 8)))
		*D(p.Add(a, v(u(b))+296)) = ax
		a5 = *J(p.Add(a, u(A)))
		*J(p.Add(a, u(z))) = a5
		a6 = *J(p.Add(a, u(l2)))
		*J(p.Add(a, u(b))) = a6
		G = b + 256
		H = 16
		K = b + H
		Z = 40
		h = b + Z
		ae = m.G0
		L = 80
		c = ae - L
		m.G0 = c
		ay = *D(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = ay
		az = *D(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 8)))
		*D(p.Add(a, v(u(c))+40)) = az
		aA = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
		*D(p.Add(a, v(u(c))+32)) = aA
		aB = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
		*D(p.Add(a, v(u(c))+24)) = aB
		aC = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 8)))
		*D(p.Add(a, v(u(c))+16)) = aC
		aD = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 16, 8)))
		*D(p.Add(a, v(u(c))+8)) = aD
		Fn40731(m, c+56, c+48, c+Z, c+32, c+24, c+H, c+8, b)
		a = m.M
		aE = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
		m.G0 = c + L
		*D(p.Add(a, v(u(b))+192)) = aE
		k = b + 280
		N = 16
		O = b + N
		af = m.G0
		P = 80
		e = af - P
		m.G0 = e
		aF = *D(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8))) = aF
		aG = *D(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 8)))
		*D(p.Add(a, v(u(e))+40)) = aG
		aH = *D(p.Add(a, v(u(h))+8))
		*D(p.Add(a, v(u(e))+32)) = aH
		aI = *D(p.Add(a, v(u(h))+16))
		*D(p.Add(a, v(u(e))+24)) = aI
		aJ = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
		*D(p.Add(a, v(u(e))+16)) = aJ
		aK = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
		*D(p.Add(a, v(u(e))+8)) = aK
		Fn40731(m, e+56, e+48, e+40, e+32, e+24, e+N, e+8, b)
		a = m.M
		aL = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 8)))
		m.G0 = e + P
		*D(p.Add(a, v(u(b))+200)) = aL
		Q = 16
		R = b + Q
		S = b + 256
		ag = m.G0
		T = 80
		f = ag - T
		m.G0 = f
		aM = *D(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 8))) = aM
		aN = *D(p.Add(a, base.MemoryEA(m, v(u(S)), 16, 8)))
		*D(p.Add(a, v(u(f))+40)) = aN
		aO = *D(p.Add(a, v(u(k))+8))
		*D(p.Add(a, v(u(f))+32)) = aO
		aP = *D(p.Add(a, v(u(k))+16))
		*D(p.Add(a, v(u(f))+24)) = aP
		aQ = *D(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 8)))
		*D(p.Add(a, v(u(f))+16)) = aQ
		aR = *D(p.Add(a, base.MemoryEA(m, v(u(R)), 16, 8)))
		*D(p.Add(a, v(u(f))+8)) = aR
		Fn40731(m, f+56, f+48, f+40, f+32, f+24, f+Q, f+8, b)
		a = m.M
		aS = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 8)))
		m.G0 = f + T
		*D(p.Add(a, v(u(b))+208)) = aS
		U = b + 256
		ah = m.G0
		V = 80
		g = ah - V
		m.G0 = g
		aT = *D(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 8))) = aT
		aU = *D(p.Add(a, base.MemoryEA(m, v(u(U)), 16, 8)))
		*D(p.Add(a, v(u(g))+40)) = aU
		aV = *D(p.Add(a, v(u(k))+8))
		*D(p.Add(a, v(u(g))+32)) = aV
		aW = *D(p.Add(a, v(u(k))+16))
		*D(p.Add(a, v(u(g))+24)) = aW
		aX = *D(p.Add(a, v(u(h))+8))
		*D(p.Add(a, v(u(g))+16)) = aX
		aY = *D(p.Add(a, v(u(h))+16))
		*D(p.Add(a, v(u(g))+8)) = aY
		Fn40731(m, g+56, g+48, g+40, g+32, g+24, g+16, g+8, b)
		a = m.M
		aZ = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 8)))
		m.G0 = g + V
		*D(p.Add(a, v(u(b))+216)) = aZ
		r = b + 192
		W = b + 224
		if r == W {
			Y = r
		} else {
			q = r
			l = b + 200
			for {
				if l == W {
					Y = q
					break
				}
				a0 = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
				a1 = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
				if base.F64_lt(a0, a1) != 0 {
					X = l
				} else {
					X = q
				}
				q = X
				l = l + 8
				continue
				break
			}
		}
		a2 = *D(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8)))
		aa = a2
	}
	m.G0 = b + 320
	return aa
}
func Fn41643(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var S, f, w, c, b, T, o, U, k, V, W, q, x, X, l, Y i
	var Z, aa, g, ab, h, n, r, s, t, y, z, A, ac, ad, ae, C i
	var E, af, ag, ah, F, G, ai, aj, ak, e, al, am, an, H, K, ao i
	var L, ap, aq, ar, as, N, O, at, P, au, av, aw, ax, ay, az, aA i
	var aB i
	var aC, aD, Q, aE, aF, R, aG, aH, aI, aJ, aK d
	var aL j
	S = m.G0
	f = S - 16
	m.G0 = f
	aC = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	aD = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	w = base.F64_lt(aC, aD)
	if w != 0 {
		goto f
	}
	c = l2
g:
	if w != 0 {
		goto h
	}
	b = l1
i:
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))))
	if T != 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = 0
	o = 16
	U = m.G0
	k = U - o
	m.G0 = k
	V = *I(p.Add(a, base.MemoryEA(m, v(u(f+12)), 0, 4)))
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = base.F64_convert_i32_s(V)
	W = Fn29584(m, k+8, b+o)
	a = m.M
	m.G0 = k + o
	if W == 0 {
		goto a
	}
	*I(p.Add(a, v(u(f))+8)) = 0
	q = 16
	x = 8
	X = m.G0
	l = X - q
	m.G0 = l
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(f+x)), 0, 4)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = base.F64_convert_i32_s(Y)
	Z = Fn29584(m, c+q, l+x)
	a = m.M
	m.G0 = l + q
	if Z == 0 {
		goto a
	}
j:
	aa = *I(p.Add(a, v(u(l0))+12))
	g = Fn30633(m, aa, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	h = g + 8
	n = b + 32
	r = 0
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	aE = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	if base.F64_ge(Q, aE) == r {
		s = r
		goto e
	}
	aF = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 32, 8)))
	if base.F64_le(Q, aF) == 0 {
		s = r
		goto e
	}
	R = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	aG = *D(p.Add(a, v(u(n))+16))
	aH = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 8)))
	s = base.F64_ge(R, aG) & base.F64_le(R, aH)
e:
	if s == 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+16))
	y = *I(p.Add(a, v(u(l0))+8))
	z = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, u(l0)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	switch ac {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	default:
	}
a:
	m.G0 = f + 16
	return
f:
	c = l1
	goto g
h:
	b = l2
	goto i
c:
	return
b:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	switch al {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	default:
		goto a
	}
m:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	ak = Fn31840(m, y, aj)
	a = m.M
	e = ak
	goto b
l:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	F = ag + ah*44
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if -1 < G {
		goto q
	}
	e = F + 4
	goto b
k:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	C = ad + ae*44
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if !(-1 < E) {
		e = C + 4
		goto b
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 28, 4)))
	e = af + E*24
	goto b
q:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 28, 4)))
	e = ai + G*24
	goto b
d:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 44, 4)))
	if aA == -1 {
		goto r
	}
	aI = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	aJ = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 8)))
	if base.F64_lt(aI, aJ) == 0 {
		goto a
	}
r:
	aL = *J(p.Add(a, u(b)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+44)), 0, 8))) = aL
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+52)), 0, 4))) = aB
	aK = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 8))) = aK
	goto a
p:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	ax = Fn31840(m, y, aw)
	a = m.M
	ay = Fn31859(m, h, e, ax, t)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto c
	}
	if ay < 0 {
		goto a
	}
	goto d
o:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	N = ar + as*44
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if -1 < O {
		goto s
	}
	P = N + 4
t:
	au = Fn31859(m, h, e, P, t)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto c
	}
	if -1 < au {
		goto d
	}
	goto a
n:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	H = am + an*44
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if -1 < K {
		goto u
	}
	L = H + 4
v:
	ap = Fn31859(m, h, e, L, t)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	if -1 < ap {
		goto d
	}
	goto a
u:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 28, 4)))
	L = ao + K*24
	goto v
s:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 28, 4)))
	P = at + O*24
	goto t
}
func Fn41732(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var U, g, t, c, b, V, q, W, l, X, Y, r, w, Z, n, aa i
	var ab, ac, h, ad, x, k, y, o, z, ae, e, af, A, s, C, E i
	var F, ag, ah, ai, G, H, aj, ak, al, K, L, am, an, ao, f, ap i
	var aq, ar, N, O, as, P, at, au, av, aw, Q, R, ax, S, ay, az i
	var aA, aB, aC, aD, aE, aF i
	var aG, aH, aI, aJ, aK, T, aL, aM, aN, aO, aP d
	var aQ j
	U = m.G0
	g = U - 16
	m.G0 = g
	aG = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	aH = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	t = base.F64_lt(aG, aH)
	if t != 0 {
		goto e
	}
	c = l2
f:
	if t != 0 {
		goto g
	}
	b = l1
h:
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))))
	if V != 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = 0
	q = 16
	W = m.G0
	l = W - q
	m.G0 = l
	X = *I(p.Add(a, base.MemoryEA(m, v(u(g+12)), 0, 4)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = base.F64_convert_i32_s(X)
	Y = Fn29584(m, l+8, b+q)
	a = m.M
	m.G0 = l + q
	if Y == 0 {
		goto a
	}
	*I(p.Add(a, v(u(g))+8)) = 0
	r = 16
	w = 8
	Z = m.G0
	n = Z - r
	m.G0 = n
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(g+w)), 0, 4)))
	*D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8))) = base.F64_convert_i32_s(aa)
	ab = Fn29584(m, c+r, n+w)
	a = m.M
	m.G0 = n + r
	if ab == 0 {
		goto a
	}
i:
	ac = *I(p.Add(a, v(u(l0))+12))
	h = Fn30573(m, ac, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	x = 8
	k = h + x
	y = 32
	o = b + y
	z = 0
	ae = m.G0
	e = ae - y
	m.G0 = e
	aI = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = aI
	aJ = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	*D(p.Add(a, v(u(e))+16)) = aJ
	aK = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 32, 8)))
	*D(p.Add(a, v(u(e))+8)) = aK
	af = Fn32949(m, e+24, e+16, e+x)
	a = m.M
	if af == z {
		A = z
		goto j
	}
	T = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	aL = *D(p.Add(a, v(u(o))+16))
	aM = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 8)))
	A = base.F64_ge(T, aL) & base.F64_le(T, aM)
j:
	m.G0 = e + 32
	if A == 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+16))
	C = *I(p.Add(a, v(u(l0))+8))
	E = *I(p.Add(a, v(u(l0))+4))
	F = *I(p.Add(a, u(l0)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	switch ag {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	default:
	}
a:
	m.G0 = g + 16
	return
e:
	c = l1
	goto f
g:
	b = l2
	goto h
c:
	return
b:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	switch ap {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	default:
		goto a
	}
m:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	ao = Fn33797(m, C, an)
	a = m.M
	f = ao
	goto b
l:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	K = ak + al*44
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if -1 < L {
		goto q
	}
	f = K + 4
	goto b
k:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	G = ah + ai*44
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if !(-1 < H) {
		f = G + 4
		goto b
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 28, 4)))
	f = aj + H*24
	goto b
q:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 28, 4)))
	f = am + L*24
	goto b
d:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 44, 4)))
	if aE == -1 {
		goto r
	}
	aN = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	aO = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 56, 8)))
	if base.F64_lt(aN, aO) == 0 {
		goto a
	}
r:
	aQ = *J(p.Add(a, u(b)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+44)), 0, 8))) = aQ
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h+52)), 0, 4))) = aF
	aP = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 56, 8))) = aP
	goto a
p:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	aB = Fn33797(m, C, aA)
	a = m.M
	aC = Fn33828(m, k, f, aB, s)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto c
	}
	if aC < 0 {
		goto a
	}
	goto d
o:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Q = av + aw*44
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if -1 < R {
		goto s
	}
	S = Q + 4
t:
	ay = Fn33828(m, k, f, S, s)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto c
	}
	if -1 < ay {
		goto d
	}
	goto a
n:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	N = aq + ar*44
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if -1 < O {
		goto u
	}
	P = N + 4
v:
	at = Fn33828(m, k, f, P, s)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto c
	}
	if -1 < at {
		goto d
	}
	goto a
u:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 28, 4)))
	P = as + O*24
	goto v
s:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 28, 4)))
	S = ax + R*24
	goto t
}
func Fn42016(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var T, g, O, U, c, V, W, X, Y, Z, h, aa, ab, ac, ad, ae i
	var af, ag, ah, ai, aj, l, ak, al, am, an, ao, ap, aq, ar, as, at i
	var au, av, aw, r, G, ax, ay, s, H, az, aA, aB, t, K, aC, aD i
	var w, L, aE i
	var aF, aG, aH, aI j
	var aJ, aK, f, aL, aM, aN, aO, x, P, aP, y, z, aQ, aR, aS, aT d
	var n, aU, Q, e, R, N, aV, A, C, aW, aX, aY, aZ, o, a0, E d
	var F, a1, a2, a3, a4, q d
	_ = ar
	T = m.G0
	g = T - 16
	m.G0 = g
	O = Fn9012(m, 336)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto i
	}
	c = Fn41958(m, O, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10896436
	W = base.AtomicLoad32_8u(m, i(0), i(18372512))
	if W&1 != 0 {
		goto h
	}
	X = Fn8947(m, 18372512)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto d
	}
	if X == 0 {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18372504, 8))) = 4609753056924675352
	Fn8949(m, 18372512)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto d
	}
h:
	h = Fn9646(m, g+4, 58757)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto e
	}
	ab = Fn41898(m, l1, h)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto j
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 332, 1))) = b(ab)
	ah = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < ah {
		goto k
	}
	ai = *I(p.Add(a, u(h)))
	aj = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, ai, aj&2147483647)
	a = m.M
k:
	aJ = *D(p.Add(a, base.MemoryEA(m, 0, 18372504, 8)))
	l = Fn9646(m, g+4, 535521)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto e
	}
	aK = Fn41900(m, l1, l)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto l
	}
	at = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < at {
		goto m
	}
	au = *I(p.Add(a, u(l)))
	av = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, au, av&2147483647)
	a = m.M
m:
	f = base.F64_mul(base.F64_sub(aJ, aK), d(0.5))
	if base.F64_lt(base.F64_abs(f), d(1e-10)) != 0 {
		Q = d(-0.5)
		goto n
	}
	aw = m.G0
	r = aw - 16
	m.G0 = r
	G = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(G) {
		goto o
	}
	if u(G) < 1044381696 {
		x = f
		goto f
	}
	aL = Fn11988(m, f, d(0), 0)
	a = m.M
	x = aL
f:
	m.G0 = r + 16
	P = base.F64_div(d(1), x)
	ay = m.G0
	s = ay - 16
	m.G0 = s
	H = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(H) {
		goto p
	}
	if u(H) < 1044816030 {
		n = d(1)
		goto a
	}
	aP = Fn11982(m, f, d(0))
	a = m.M
	n = aP
a:
	m.G0 = s + 16
	aU = Fn9283(m, n)
	a = m.M
	Q = base.F64_mul(P, base.F64_mul(P, aU))
n:
	*D(p.Add(a, v(u(c))+320)) = Q
	e = *D(p.Add(a, v(u(c))+80))
	R = base.F64_abs(e)
	aA = 0
	N = *D(p.Add(a, k[34]))
	if base.F64_lt(base.F64_abs(base.F64_sub(R, N)), d(1e-10)) == aA {
		goto q
	}
	if base.F64_lt(e, d(0)) == 0 {
		goto r
	}
	*I(p.Add(a, v(u(c))+328)) = 1
	*D(p.Add(a, v(u(c))+296)) = base.F64_neg(N)
g:
	*I(p.Add(a, u(c))) = 10896436
	*J(p.Add(a, v(u(c))+32)) = 0
	m.G0 = g + 16
	return c
d:
	as = i(m.ExcTag)
	aI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	Fn9018(m, O, 336)
	a = m.M
	{
		m.ExcTag = u(as)
		m.ExcVals[0] = v(aI)
		m.ExcPending = 1
	}
i:
	return 0
e:
	aq = i(m.ExcTag)
	aH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10893948
	ar = Fn41872(m, c+8)
	a = m.M
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(aH)
		m.ExcPending = 1
	}
	goto d
j:
	ad = i(m.ExcTag)
	aF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < ae {
		goto s
	}
	af = *I(p.Add(a, u(h)))
	ag = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, af, ag&2147483647)
	a = m.M
s:
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(aF)
		m.ExcPending = 1
	}
	goto e
l:
	am = i(m.ExcTag)
	aG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < an {
		goto t
	}
	ao = *I(p.Add(a, u(l)))
	ap = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, ao, ap&2147483647)
	a = m.M
t:
	{
		m.ExcTag = u(am)
		m.ExcVals[0] = v(aG)
		m.ExcPending = 1
	}
	goto e
o:
	if !(u(G) < 2146435072) {
		x = base.F64_sub(f, f)
		goto f
	}
	ax = Fn11984(m, f, r)
	a = m.M
	aM = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	aN = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	aO = Fn11988(m, aM, aN, ax&1)
	a = m.M
	x = aO
	goto f
p:
	if !(u(H) < 2146435072) {
		n = base.F64_sub(f, f)
		goto a
	}
	az = Fn11984(m, f, s)
	a = m.M
	y = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	z = *D(p.Add(a, u(s)))
	switch az & 3 {
	default:
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	}
	aQ = Fn11982(m, z, y)
	a = m.M
	n = aQ
	goto a
w:
	aT = Fn11985(m, z, y, 1)
	a = m.M
	n = aT
	goto a
v:
	aS = Fn11982(m, z, y)
	a = m.M
	n = base.F64_neg(aS)
	goto a
u:
	aR = Fn11985(m, z, y, 1)
	a = m.M
	n = base.F64_neg(aR)
	goto a
r:
	*I(p.Add(a, v(u(c))+328)) = 0
	*D(p.Add(a, v(u(c))+296)) = N
	goto g
q:
	if base.F64_lt(R, d(1e-10)) != 0 {
		*I(p.Add(a, v(u(c))+328)) = 2
		goto g
	}
	*I(p.Add(a, v(u(c))+328)) = 3
	aB = m.G0
	t = aB - 16
	m.G0 = t
	K = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(K) {
		goto x
	}
	if u(K) < 1044816030 {
		o = d(1)
		goto b
	}
	aV = Fn11982(m, e, d(0))
	a = m.M
	o = aV
b:
	m.G0 = t + 16
	*D(p.Add(a, v(u(c))+312)) = o
	aD = m.G0
	w = aD - 16
	m.G0 = w
	L = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(L) {
		goto y
	}
	if u(L) < 1045430272 {
		q = e
		goto c
	}
	a0 = Fn11985(m, e, d(0), 0)
	a = m.M
	q = a0
c:
	m.G0 = w + 16
	*D(p.Add(a, v(u(c))+304)) = q
	goto g
x:
	if !(u(K) < 2146435072) {
		o = base.F64_sub(e, e)
		goto b
	}
	aC = Fn11984(m, e, t)
	a = m.M
	A = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	C = *D(p.Add(a, u(t)))
	switch aC & 3 {
	default:
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	}
	aW = Fn11982(m, C, A)
	a = m.M
	o = aW
	goto b
B:
	aZ = Fn11985(m, C, A, 1)
	a = m.M
	o = aZ
	goto b
A:
	aY = Fn11982(m, C, A)
	a = m.M
	o = base.F64_neg(aY)
	goto b
z:
	aX = Fn11985(m, C, A, 1)
	a = m.M
	o = base.F64_neg(aX)
	goto b
y:
	if !(u(L) < 2146435072) {
		q = base.F64_sub(e, e)
		goto c
	}
	aE = Fn11984(m, e, w)
	a = m.M
	E = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	F = *D(p.Add(a, u(w)))
	switch aE & 3 {
	default:
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	}
	a1 = Fn11985(m, F, E, 1)
	a = m.M
	q = a1
	goto c
E:
	a4 = Fn11982(m, F, E)
	a = m.M
	q = base.F64_neg(a4)
	goto c
D:
	a3 = Fn11985(m, F, E, 1)
	a = m.M
	q = base.F64_neg(a3)
	goto c
C:
	a2 = Fn11982(m, F, E)
	a = m.M
	q = a2
	goto c
}
func Fn42662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var W, b, X, Y, Z, aa, ab, ac, o, N, ad, ae, q, O, af, w i
	var ag, ah, ai, aj, ak, al, r, P, am, an, s, Q, ao, x, ap, aq i
	var ar, as, at, au, y, av, aw, ax, ay, az, aA, t, R, aB i
	var c, n, aC, z, A, aD, aE, aF, aG, e, aH, B, C, aI, aJ, aK d
	var aL, f, aM, E, F, aN, aO, aP, aQ, h, T, aR, G, H, aS, aT d
	var aU, aV, g, U, V, aW, aX, S, aY, k, aZ, K, L, a0, a1, a2 d
	var a3, l d
	var a4, a5, a6 j
	_, _, _, _, _, _ = aj, ak, as, at, ay, az
	W = m.G0
	b = W - 32
	m.G0 = b
	X = base.AtomicLoad32_8u(m, i(0), i(18375552))
	if X&1 != 0 {
		goto i
	}
	Y = Fn8947(m, 18375552)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18375544, 8))) = 4609753056924675352
	Fn8949(m, 18375552)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
i:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 312, 4)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	ac = m.G0
	o = ac - 16
	m.G0 = o
	N = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(n))>>32)) & 2147483647
	if 1072243195 < u(N) {
		goto k
	}
	if u(N) < 1044816030 {
		e = d(1)
		goto b
	}
	aC = Fn11982(m, n, d(0))
	a = m.M
	e = aC
b:
	m.G0 = o + 16
	ae = m.G0
	q = ae - 16
	m.G0 = q
	O = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(O) {
		goto l
	}
	if u(O) < 1044816030 {
		f = d(1)
		goto c
	}
	aH = Fn11982(m, c, d(0))
	a = m.M
	f = aH
c:
	m.G0 = q + 16
	switch ab {
	case 0:
		goto m
	case 1:
		V = e
		goto j
	case 2:
		goto n
	case 3:
		goto o
	default:
		k = n
	}
p:
	aA = m.G0
	t = aA - 16
	m.G0 = t
	R = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(k))>>32)) & 2147483647
	if 1072243195 < u(R) {
		goto q
	}
	if u(R) < 1045430272 {
		l = k
		goto d
	}
	aZ = Fn11985(m, k, d(0), 0)
	a = m.M
	l = aZ
d:
	m.G0 = t + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(f, l)
	m.G0 = b + 32
	return
a:
	return
k:
	if !(u(N) < 2146435072) {
		e = base.F64_sub(n, n)
		goto b
	}
	ad = Fn11984(m, n, o)
	a = m.M
	z = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	A = *D(p.Add(a, u(o)))
	switch ad & 3 {
	default:
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	}
	aD = Fn11982(m, A, z)
	a = m.M
	e = aD
	goto b
t:
	aG = Fn11985(m, A, z, 1)
	a = m.M
	e = aG
	goto b
s:
	aF = Fn11982(m, A, z)
	a = m.M
	e = base.F64_neg(aF)
	goto b
r:
	aE = Fn11985(m, A, z, 1)
	a = m.M
	e = base.F64_neg(aE)
	goto b
l:
	if !(u(O) < 2146435072) {
		f = base.F64_sub(c, c)
		goto c
	}
	af = Fn11984(m, c, q)
	a = m.M
	B = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	C = *D(p.Add(a, u(q)))
	switch af & 3 {
	default:
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	}
	aI = Fn11982(m, C, B)
	a = m.M
	f = aI
	goto c
w:
	aL = Fn11985(m, C, B, 1)
	a = m.M
	f = aL
	goto c
v:
	aK = Fn11982(m, C, B)
	a = m.M
	f = base.F64_neg(aK)
	goto c
u:
	aJ = Fn11985(m, C, B, 1)
	a = m.M
	f = base.F64_neg(aJ)
	goto c
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = S
	aY = *D(p.Add(a, u(l2)))
	k = aY
	goto p
j:
	aW = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 8)))
	au = 0
	aX = *D(p.Add(a, base.MemoryEA(m, 0, 18375544, 8)))
	if base.F64_gt(base.F64_add(base.F64_abs(base.F64_sub(c, aW)), d(-1e-10)), aX) == au {
		goto x
	}
	y = Fn41819(m, b+16, -20)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 429496729712
	*I(p.Add(a, v(u(b))+4)) = 582042
	*I(p.Add(a, u(b))) = 244066
	Fn41820(m, y, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto y
	}
	goto g
m:
	V = base.F64_neg(e)
	goto j
o:
	T = *D(p.Add(a, v(u(l0))+296))
	an = m.G0
	s = an - 16
	m.G0 = s
	Q = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(Q) {
		goto z
	}
	if u(Q) < 1045430272 {
		g = c
		goto e
	}
	aR = Fn11985(m, c, d(0), 0)
	a = m.M
	g = aR
e:
	m.G0 = s + 16
	U = *D(p.Add(a, v(u(l0))+304))
	if base.F64_lt(base.F64_add(base.F64_mul(T, g), base.F64_mul(e, base.F64_mul(f, U))), d(-1e-10)) == 0 {
		goto A
	}
	x = Fn41819(m, b+16, -20)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 429496729703
	*I(p.Add(a, v(u(b))+4)) = 582042
	*I(p.Add(a, u(b))) = 244066
	Fn41820(m, x, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto B
	}
	goto g
n:
	if base.F64_lt(base.F64_mul(f, e), d(-1e-10)) == 0 {
		goto C
	}
	w = Fn41819(m, b+16, -20)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 429496729696
	*I(p.Add(a, v(u(b))+4)) = 582042
	*I(p.Add(a, u(b))) = 244066
	Fn41820(m, w, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto D
	}
	goto g
C:
	al = m.G0
	r = al - 16
	m.G0 = r
	P = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(P) {
		goto E
	}
	if u(P) < 1045430272 {
		h = c
		goto f
	}
	aM = Fn11985(m, c, d(0), 0)
	a = m.M
	h = aM
f:
	m.G0 = r + 16
	S = h
	goto h
D:
	ai = i(m.ExcTag)
	a4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = 10891920
	aj = Fn8971(m, w+8)
	a = m.M
	ak = Fn8959(m, w)
	a = m.M
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(a4)
		m.ExcPending = 1
	}
	goto a
E:
	if !(u(P) < 2146435072) {
		h = base.F64_sub(c, c)
		goto f
	}
	am = Fn11984(m, c, r)
	a = m.M
	E = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	F = *D(p.Add(a, u(r)))
	switch am & 3 {
	default:
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	}
	aN = Fn11985(m, F, E, 1)
	a = m.M
	h = aN
	goto f
H:
	aQ = Fn11982(m, F, E)
	a = m.M
	h = base.F64_neg(aQ)
	goto f
G:
	aP = Fn11985(m, F, E, 1)
	a = m.M
	h = base.F64_neg(aP)
	goto f
F:
	aO = Fn11982(m, F, E)
	a = m.M
	h = aO
	goto f
A:
	S = base.F64_sub(base.F64_mul(U, g), base.F64_mul(base.F64_mul(f, T), e))
	goto h
z:
	if !(u(Q) < 2146435072) {
		g = base.F64_sub(c, c)
		goto e
	}
	ao = Fn11984(m, c, s)
	a = m.M
	G = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	H = *D(p.Add(a, u(s)))
	switch ao & 3 {
	default:
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto K
	}
	aS = Fn11985(m, H, G, 1)
	a = m.M
	g = aS
	goto e
K:
	aV = Fn11982(m, H, G)
	a = m.M
	g = base.F64_neg(aV)
	goto e
J:
	aU = Fn11985(m, H, G, 1)
	a = m.M
	g = base.F64_neg(aU)
	goto e
I:
	aT = Fn11982(m, H, G)
	a = m.M
	g = aT
	goto e
B:
	ar = i(m.ExcTag)
	a5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = 10891920
	as = Fn8971(m, x+8)
	a = m.M
	at = Fn8959(m, x)
	a = m.M
	{
		m.ExcTag = u(ar)
		m.ExcVals[0] = v(a5)
		m.ExcPending = 1
	}
	goto a
x:
	S = base.F64_mul(f, V)
	goto h
y:
	ax = i(m.ExcTag)
	a6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = 10891920
	ay = Fn8971(m, y+8)
	a = m.M
	az = Fn8959(m, y)
	a = m.M
	{
		m.ExcTag = u(ax)
		m.ExcVals[0] = v(a6)
		m.ExcPending = 1
	}
	goto a
q:
	if !(u(R) < 2146435072) {
		l = base.F64_sub(k, k)
		goto d
	}
	aB = Fn11984(m, k, t)
	a = m.M
	K = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	L = *D(p.Add(a, u(t)))
	switch aB & 3 {
	default:
	case 1:
		goto L
	case 2:
		goto M
	case 3:
		goto N
	}
	a0 = Fn11985(m, L, K, 1)
	a = m.M
	l = a0
	goto d
N:
	a3 = Fn11982(m, L, K)
	a = m.M
	l = base.F64_neg(a3)
	goto d
M:
	a2 = Fn11985(m, L, K, 1)
	a = m.M
	l = base.F64_neg(a2)
	goto d
L:
	a1 = Fn11982(m, L, K)
	a = m.M
	l = a1
	goto d
}
func Fn42811(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aW, e, aX, aY, aZ, a0, C, aA, a1, aB, q, E, aC, a2, F, al i
	var a3, a4, G, am, a5, a6, H, an, a7, a8, K, ao, a9, ba, bb, L i
	var ap, bc, bd, be, N, aq, bf, aD, aE, bg, O, ar, bh, bi, P, as i
	var bj, bk, Q, at, bl, S, bm, bn, bo, bp, bq i
	var br, bs, aF, T, bt, bu, bv, aG, aH, aI, bw, bx, R, au, by, bz d
	var bA, bB, bC, aJ, bD, aK, b, n, h, av, l, aL, aM, bE, bF, aN d
	var aO, aw, ax, bG, bH, aP, f, bI, U, V, bJ, bK, bL, bM, o, g d
	var bN, W, X, bO, bP, bQ, bR, r, bS, bT, Y, Z, bU, bV, bW, bX d
	var s, bY, aa, ab, bZ, b0, b1, b2, t, w, b3, ac, ad, b4, b5, b6 d
	var b7, x, b8, b9, aQ, A, ca, cb, cc, cd, ae, ce, cf, cg, ch, ci d
	var c, cj, af, ag, ck, cl, cm, cn, y, ah, aR, co, B, cp, cq, cr d
	var cs, ai, ct, cu, aj, ak, cv, cw, cx, cy, z, aS, aT, cz d
	var ay, az, cA, aU, aV, cB j
	_, _, _ = a1, bp, bq
	aW = m.G0
	e = aW - 32
	m.G0 = e
	aX = base.AtomicLoad32_8u(m, i(0), i(18375888))
	if aX&1 != 0 {
		goto n
	}
	aY = Fn8947(m, 18375888)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18375880, 8))) = 4605249457297304856
	Fn8949(m, 18375888)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
n:
	br = *D(p.Add(a, base.MemoryEA(m, 0, 18375880, 8)))
	bs = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	aF = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 320, 8)))
	T = base.F64_div(bs, aF)
	ay = base.I64_reinterpret_f64(T)
	C = base.I32_wrap_i64(j(v(ay)>>52)) & 2047
	if 63 <= u(C+-969) {
		goto p
	}
	aA = C
q:
	a1 = 0
	bv = *D(p.Add(a, k[35]))
	aG = *D(p.Add(a, k[36]))
	aH = base.F64_add(base.F64_mul(T, bv), aG)
	aI = base.F64_sub(aH, aG)
	bw = *D(p.Add(a, k[37]))
	bx = *D(p.Add(a, k[38]))
	R = base.F64_add(base.F64_mul(aI, bw), base.F64_add(base.F64_mul(aI, bx), T))
	au = base.F64_mul(R, R)
	by = *D(p.Add(a, k[39]))
	bz = *D(p.Add(a, k[40]))
	bA = *D(p.Add(a, k[41]))
	bB = *D(p.Add(a, k[42]))
	az = base.I64_reinterpret_f64(aH)
	aB = base.I32_wrap_i64(az) << 4 & 2032
	bC = *D(p.Add(a, base.MemoryEA(m, v(u(aB)), 9729496, 8)))
	aJ = base.F64_add(base.F64_mul(base.F64_mul(au, au), base.F64_add(base.F64_mul(R, by), bz)), base.F64_add(base.F64_mul(au, base.F64_add(base.F64_mul(R, bA), bB)), base.F64_add(bC, R)))
	cA = *J(p.Add(a, base.MemoryEA(m, v(u(aB+i(k[43]))), 0, 8)))
	aU = cA + az<<45
	if aA != 0 {
		goto r
	}
	bD = Fn11977(m, aJ, aU, az)
	a = m.M
	b = bD
b:
	aV = base.I64_reinterpret_f64(b)
	q = base.I32_wrap_i64(j(v(aV)>>32)) & 2147483647
	if u(q) < 1141899264 {
		goto s
	}
	if base.F64_ne(b, b) != 0 {
		aw = b
		goto k
	}
	ax = base.F64_copysign(d(1.5707963267948966), b)
o:
	bG = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	bH = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 336, 8)))
	aP = base.F64_sub(ax, br)
	f = base.F64_add(aP, aP)
	a2 = m.G0
	F = a2 - 16
	m.G0 = F
	al = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(al) {
		goto t
	}
	if u(al) < 1044816030 {
		o = d(1)
		goto c
	}
	bI = Fn11982(m, f, d(0))
	a = m.M
	o = bI
c:
	m.G0 = F + 16
	g = base.F64_div(bG, aF)
	a4 = m.G0
	G = a4 - 16
	m.G0 = G
	am = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if 1072243195 < u(am) {
		goto u
	}
	if u(am) < 1044816030 {
		r = d(1)
		goto d
	}
	bN = Fn11982(m, g, d(0))
	a = m.M
	r = bN
d:
	m.G0 = G + 16
	bS = *D(p.Add(a, v(u(l0))+328))
	a6 = m.G0
	H = a6 - 16
	m.G0 = H
	an = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(an) {
		goto v
	}
	if u(an) < 1045430272 {
		s = f
		goto e
	}
	bT = Fn11985(m, f, d(0), 0)
	a = m.M
	s = bT
e:
	m.G0 = H + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = base.F64_add(base.F64_mul(bS, s), base.F64_mul(r, base.F64_mul(bH, o)))
	a8 = m.G0
	K = a8 - 16
	m.G0 = K
	ao = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if 1072243195 < u(ao) {
		goto w
	}
	if u(ao) < 1045430272 {
		t = g
		goto f
	}
	bY = Fn11985(m, g, d(0), 0)
	a = m.M
	t = bY
f:
	m.G0 = K + 16
	w = Fn42012(m, e+16)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = m.G0
	L = bb - 16
	m.G0 = L
	ap = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(w))>>32)) & 2147483647
	if 1072243195 < u(ap) {
		goto x
	}
	if u(ap) < 1044816030 {
		x = d(1)
		goto g
	}
	b3 = Fn11982(m, w, d(0))
	a = m.M
	x = b3
g:
	m.G0 = L + 16
	*D(p.Add(a, v(u(e))+16)) = base.F64_div(base.F64_mul(o, t), x)
	b8 = Fn42012(m, e+16)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	b9 = *D(p.Add(a, v(u(l0))+296))
	aQ = *D(p.Add(a, k[44]))
	A = base.F64_add(base.F64_mul(w, d(0.5)), aQ)
	be = m.G0
	N = be - 16
	m.G0 = N
	aq = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(A))>>32)) & 2147483647
	if 1072243195 < u(aq) {
		goto y
	}
	if u(aq) < 1044381696 {
		ae = A
		goto l
	}
	ca = Fn11988(m, A, d(0), 0)
	a = m.M
	ae = ca
l:
	m.G0 = N + 16
	ce = Fn9283(m, ae)
	a = m.M
	cf = *D(p.Add(a, v(u(l0))+304))
	cg = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	ch = *D(p.Add(a, v(u(l1))+16))
	ci = *D(p.Add(a, v(u(l0))+312))
	aD = -7
	c = w
z:
	aE = aD + 1
	if aE == 0 {
		goto A
	}
	bg = m.G0
	O = bg - 16
	m.G0 = O
	ar = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(ar) {
		goto B
	}
	if u(ar) < 1045430272 {
		y = c
		goto h
	}
	cj = Fn11985(m, c, d(0), 0)
	a = m.M
	y = cj
h:
	m.G0 = O + 16
	ah = base.F64_mul(ch, y)
	aR = d(1)
	co = Fn9283(m, base.F64_div(base.F64_add(ah, aR), base.F64_sub(aR, ah)))
	a = m.M
	B = base.F64_add(base.F64_mul(c, d(0.5)), aQ)
	bi = m.G0
	P = bi - 16
	m.G0 = P
	as = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(B))>>32)) & 2147483647
	if 1072243195 < u(as) {
		goto C
	}
	if u(as) < 1044381696 {
		ai = B
		goto m
	}
	cp = Fn11988(m, B, d(0), 0)
	a = m.M
	ai = cp
m:
	m.G0 = P + 16
	ct = Fn9283(m, ai)
	a = m.M
	bk = m.G0
	Q = bk - 16
	m.G0 = Q
	at = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(at) {
		goto D
	}
	if u(at) < 1044816030 {
		z = d(1)
		goto i
	}
	cu = Fn11982(m, c, d(0))
	a = m.M
	z = cu
i:
	m.G0 = Q + 16
	aS = base.F64_mul(cg, base.F64_mul(z, base.F64_mul(base.F64_sub(d(1), base.F64_mul(ah, ah)), base.F64_add(base.F64_mul(base.F64_neg(ci), co), base.F64_add(base.F64_div(base.F64_sub(b9, ce), cf), ct)))))
	aT = base.F64_sub(c, aS)
	if base.F64_lt(base.F64_abs(aS), d(1e-10)) == 0 {
		aD = aE
		c = aT
		goto z
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = aT
	cz = *D(p.Add(a, v(u(l0))+304))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_div(b8, cz)
	m.G0 = e + 32
	return
a:
	return
p:
	if !(969 <= u(C)) {
		b = d(1)
		goto b
	}
	if u(C) < 1033 {
		aA = 0
		goto q
	}
	if ay == -4503599627370496 {
		b = d(0)
		goto b
	}
	if C == 2047 {
		b = base.F64_add(T, d(1))
		goto b
	}
	if !(-1 < ay) {
		bt = Fn9792(m, 0)
		a = m.M
		b = bt
		goto b
	}
	bu = Fn9791(m, 0)
	a = m.M
	b = bu
	goto b
r:
	aK = base.F64_reinterpret_i64(aU)
	b = base.F64_add(base.F64_mul(aK, aJ), aK)
	goto b
k:
	ax = aw
	goto o
s:
	if 1071382527 < u(q) {
		goto E
	}
	if 1044381696 <= u(q) {
		h = b
		E = -1
		goto j
	}
	aw = b
	goto k
j:
	av = base.F64_mul(h, h)
	l = base.F64_mul(av, av)
	aL = base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	aM = base.F64_mul(av, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(q) {
		goto F
	}
	ax = base.F64_sub(h, base.F64_mul(h, base.F64_add(aL, aM)))
	goto o
E:
	n = base.F64_abs(b)
	if 1072889855 < u(q) {
		goto G
	}
	if 1072037887 < u(q) {
		goto H
	}
	h = base.F64_div(base.F64_add(base.F64_add(n, n), d(-1)), base.F64_add(n, d(2)))
	E = 0
	goto j
G:
	if 1073971199 < u(q) {
		goto I
	}
	h = base.F64_div(base.F64_add(n, d(-1.5)), base.F64_add(base.F64_mul(n, d(1.5)), d(1)))
	E = 2
	goto j
H:
	h = base.F64_div(base.F64_add(n, d(-1)), base.F64_add(n, d(1)))
	E = 1
	goto j
I:
	h = base.F64_div(d(-1), n)
	E = 3
	goto j
F:
	aC = E << 3
	bE = *D(p.Add(a, base.MemoryEA(m, v(u(aC)), 9826080, 8)))
	bF = *D(p.Add(a, base.MemoryEA(m, v(u(aC)), 9826112, 8)))
	aN = base.F64_sub(bE, base.F64_sub(base.F64_sub(base.F64_mul(h, base.F64_add(aL, aM)), bF), h))
	if aV < 0 {
		goto J
	}
	aO = aN
K:
	aw = aO
	goto k
J:
	aO = base.F64_neg(aN)
	goto K
t:
	if !(u(al) < 2146435072) {
		o = base.F64_sub(f, f)
		goto c
	}
	a3 = Fn11984(m, f, F)
	a = m.M
	U = *D(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8)))
	V = *D(p.Add(a, u(F)))
	switch a3 & 3 {
	default:
	case 1:
		goto L
	case 2:
		goto M
	case 3:
		goto N
	}
	bJ = Fn11982(m, V, U)
	a = m.M
	o = bJ
	goto c
N:
	bM = Fn11985(m, V, U, 1)
	a = m.M
	o = bM
	goto c
M:
	bL = Fn11982(m, V, U)
	a = m.M
	o = base.F64_neg(bL)
	goto c
L:
	bK = Fn11985(m, V, U, 1)
	a = m.M
	o = base.F64_neg(bK)
	goto c
u:
	if !(u(am) < 2146435072) {
		r = base.F64_sub(g, g)
		goto d
	}
	a5 = Fn11984(m, g, G)
	a = m.M
	W = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 8)))
	X = *D(p.Add(a, u(G)))
	switch a5 & 3 {
	default:
	case 1:
		goto O
	case 2:
		goto P
	case 3:
		goto Q
	}
	bO = Fn11982(m, X, W)
	a = m.M
	r = bO
	goto d
Q:
	bR = Fn11985(m, X, W, 1)
	a = m.M
	r = bR
	goto d
P:
	bQ = Fn11982(m, X, W)
	a = m.M
	r = base.F64_neg(bQ)
	goto d
O:
	bP = Fn11985(m, X, W, 1)
	a = m.M
	r = base.F64_neg(bP)
	goto d
v:
	if !(u(an) < 2146435072) {
		s = base.F64_sub(f, f)
		goto e
	}
	a7 = Fn11984(m, f, H)
	a = m.M
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 8)))
	Z = *D(p.Add(a, u(H)))
	switch a7 & 3 {
	default:
	case 1:
		goto R
	case 2:
		goto S
	case 3:
		goto T
	}
	bU = Fn11985(m, Z, Y, 1)
	a = m.M
	s = bU
	goto e
T:
	bX = Fn11982(m, Z, Y)
	a = m.M
	s = base.F64_neg(bX)
	goto e
S:
	bW = Fn11985(m, Z, Y, 1)
	a = m.M
	s = base.F64_neg(bW)
	goto e
R:
	bV = Fn11982(m, Z, Y)
	a = m.M
	s = bV
	goto e
w:
	if !(u(ao) < 2146435072) {
		t = base.F64_sub(g, g)
		goto f
	}
	a9 = Fn11984(m, g, K)
	a = m.M
	aa = *D(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 8)))
	ab = *D(p.Add(a, u(K)))
	switch a9 & 3 {
	default:
	case 1:
		goto U
	case 2:
		goto V
	case 3:
		goto W
	}
	bZ = Fn11985(m, ab, aa, 1)
	a = m.M
	t = bZ
	goto f
W:
	b2 = Fn11982(m, ab, aa)
	a = m.M
	t = base.F64_neg(b2)
	goto f
V:
	b1 = Fn11985(m, ab, aa, 1)
	a = m.M
	t = base.F64_neg(b1)
	goto f
U:
	b0 = Fn11982(m, ab, aa)
	a = m.M
	t = b0
	goto f
x:
	if !(u(ap) < 2146435072) {
		x = base.F64_sub(w, w)
		goto g
	}
	bc = Fn11984(m, w, L)
	a = m.M
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 8)))
	ad = *D(p.Add(a, u(L)))
	switch bc & 3 {
	default:
	case 1:
		goto X
	case 2:
		goto Y
	case 3:
		goto Z
	}
	b4 = Fn11982(m, ad, ac)
	a = m.M
	x = b4
	goto g
Z:
	b7 = Fn11985(m, ad, ac, 1)
	a = m.M
	x = b7
	goto g
Y:
	b6 = Fn11982(m, ad, ac)
	a = m.M
	x = base.F64_neg(b6)
	goto g
X:
	b5 = Fn11985(m, ad, ac, 1)
	a = m.M
	x = base.F64_neg(b5)
	goto g
y:
	if !(u(aq) < 2146435072) {
		ae = base.F64_sub(A, A)
		goto l
	}
	bf = Fn11984(m, A, N)
	a = m.M
	cb = *D(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
	cc = *D(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 8)))
	cd = Fn11988(m, cb, cc, bf&1)
	a = m.M
	ae = cd
	goto l
A:
	S = Fn41819(m, e+16, -20)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*J(p.Add(a, v(u(e))+8)) = 412316860538
	*I(p.Add(a, v(u(e))+4)) = 576685
	*I(p.Add(a, u(e))) = 246432
	Fn41820(m, S, e)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	if !(u(ar) < 2146435072) {
		y = base.F64_sub(c, c)
		goto h
	}
	bh = Fn11984(m, c, O)
	a = m.M
	af = *D(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 8)))
	ag = *D(p.Add(a, u(O)))
	switch bh & 3 {
	default:
	case 1:
		goto ab
	case 2:
		goto ac
	case 3:
		goto ad
	}
	ck = Fn11985(m, ag, af, 1)
	a = m.M
	y = ck
	goto h
ad:
	cn = Fn11982(m, ag, af)
	a = m.M
	y = base.F64_neg(cn)
	goto h
ac:
	cm = Fn11985(m, ag, af, 1)
	a = m.M
	y = base.F64_neg(cm)
	goto h
ab:
	cl = Fn11982(m, ag, af)
	a = m.M
	y = cl
	goto h
C:
	if !(u(as) < 2146435072) {
		ai = base.F64_sub(B, B)
		goto m
	}
	bj = Fn11984(m, B, P)
	a = m.M
	cq = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
	cr = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 8)))
	cs = Fn11988(m, cq, cr, bj&1)
	a = m.M
	ai = cs
	goto m
D:
	if !(u(at) < 2146435072) {
		z = base.F64_sub(c, c)
		goto i
	}
	bl = Fn11984(m, c, Q)
	a = m.M
	aj = *D(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 8)))
	ak = *D(p.Add(a, u(Q)))
	switch bl & 3 {
	default:
	case 1:
		goto ae
	case 2:
		goto af
	case 3:
		goto ag
	}
	cv = Fn11982(m, ak, aj)
	a = m.M
	z = cv
	goto i
ag:
	cy = Fn11985(m, ak, aj, 1)
	a = m.M
	z = cy
	goto i
af:
	cx = Fn11982(m, ak, aj)
	a = m.M
	z = base.F64_neg(cx)
	goto i
ae:
	cw = Fn11985(m, ak, aj, 1)
	a = m.M
	z = base.F64_neg(cw)
	goto i
aa:
	bo = i(m.ExcTag)
	cB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4))) = 10891920
	bp = Fn8971(m, S+8)
	a = m.M
	bq = Fn8959(m, S)
	a = m.M
	{
		m.ExcTag = u(bo)
		m.ExcVals[0] = v(cB)
		m.ExcPending = 1
	}
	goto a
}
func Fn44089(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, V, aq, E, ar, W, as, at, g, F, G, au, av, aw, ax, X i
	var ay, az, aA, aB, K, aC, aD, l, aE, Y, aF, aG, aH, Z, aI, aJ i
	var aK, aa, aL, aM, aN, aO, aP, aQ, ab, aR, L, N, aS, aT, aU, f i
	var aV, ac, ad, aW, ae, O, n, aX, aY, aZ, af, a0, ag, a1, ah, a2 i
	var ai, a3, a4, e, P, a5, a6, a7, c, a8, a9, ba, o, d, q, bb i
	var bc, bd, r, s, be, bf, bg, t, Q, w, bh, bi, bj, x, aj, R i
	var bk, y, z, ak, al, am, bl, S, an, A i
	var bm, ao, bn, bo, T, ap, C, bp, bq j
	_, _, _, _, _, _ = au, aG, aN, aV, a3, a4
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12960, 4)))
	V = *I(p.Add(a, v(u(l1))+v(k[45])))
	if V == 0 {
		goto g
	}
	if D != 0 {
		goto g
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12972, 4)))
	g = base.B2i32(aq == 1)
c:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, 0, 17711180, 4)))
	au = base.B2i32(F != G)
	if F != G {
		goto n
	}
	av = i(*B(p.Add(a, v(u(l1))+1848)))
	if av != 1 {
		goto h
	}
n:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 40, 1))))
	if (i(u(ax)>>6)|g)&1 != 0 {
		goto h
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 14164, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	if ay == 0 {
		K = D
		goto i
	}
	if F != G {
		goto o
	}
	az = i(*B(p.Add(a, v(u(l1))+1848)))
	if az != 1 {
		K = D
		goto i
	}
o:
	aA = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(X)), 9, 1))) = b(aA)
	aB = *I(p.Add(a, v(u(l1))+v(k[46])))
	K = aB
i:
	if V == 0 {
		goto j
	}
	if K != 0 {
		goto j
	}
	aC = Fn45843(m, l1, 0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto k
	}
	if aC != 0 {
		A = 1
		goto b
	}
j:
	l = l1 + 1140
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if aE&15 != 0 {
		goto p
	}
	Y = 0
	aF = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l, i(4), 4))), base.Ui32(Y), base.Ui32(i(10))))
	if aF == Y {
		goto q
	}
p:
	aG = Fn9547(m, l, 0)
	a = m.M
q:
	aH = *I(p.Add(a, v(u(l0))+96))
	Z = aH + 1
	if Z == 0 {
		goto r
	}
	aI = *I(p.Add(a, v(u(l0))+92))
	base.MemoryCopy(m, l1+6368, aI, Z)
r:
	aJ = *I(p.Add(a, v(u(l1))+v(k[47])))
	if aJ != 1 {
		goto s
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 14228, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aK)), 8, 4))) = -2
s:
	aa = 1
	bm = *J(p.Add(a, v(u(l0))+104))
	aL = Fn45642(m, l1, bm, 0, aa)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto k
	}
	aN = Fn9550(m, l)
	a = m.M
	if aL != 0 {
		A = aa
		goto b
	}
	aO = *I(p.Add(a, v(u(l1))+v(k[45])))
	if aO == 0 {
		goto a
	}
	aP = *I(p.Add(a, v(u(l1))+v(k[46])))
	if aP != 0 {
		goto a
	}
	ao = 0
	aQ = *I(p.Add(a, v(u(l0))+128))
	if aQ != 0 {
		goto t
	}
	L = 0
	T = ao
l:
	N = 0
	aS = *I(p.Add(a, v(u(l1))+v(k[45])))
	if aS == N {
		goto a
	}
	aT = *I(p.Add(a, v(u(l1))+v(k[46])))
	if aT != 0 {
		goto a
	}
	aU = *I(p.Add(a, v(u(l1))+v(k[48])))
	f = *I(p.Add(a, v(u(l1))+v(k[49])))
	aV = base.B2i32(f < 0)
	if f < 0 {
		goto u
	}
	ac = f
v:
	if ac == 0 {
		goto w
	}
	ad = l1 + 8272
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l1+i(k[50]))), 0, 4)))
	if f < 0 {
		goto x
	}
	ae = ad
y:
	O = ae
z:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	aX = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 14974, 1))) = b(aX)
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 14980, 4)))
	*I(p.Add(a, v(u(n))+v(k[51]))) = aY + N
	aZ = 0
	*B(p.Add(a, v(u(n))+v(k[52]))) = b(aZ)
	af = O + 4
	a0 = *I(p.Add(a, v(u(l1))+v(k[50])))
	if f < 0 {
		goto A
	}
	ag = ad
B:
	a1 = *I(p.Add(a, v(u(l1))+v(k[48])))
	if f < 0 {
		goto C
	}
	ah = f
D:
	if af != ag+ah<<2 {
		O = af
		goto z
	}
w:
	a2 = *I(p.Add(a, v(u(l1))+v(k[53])))
	*I(p.Add(a, v(u(l1))+v(k[53]))) = a2 - N
	if L == 0 {
		goto a
	}
	ai = l1 + 1140
	a3 = Fn9546(m, ai)
	a = m.M
	*J(p.Add(a, v(u(l1))+v(k[54]))) = T
	a4 = Fn9550(m, ai)
	a = m.M
a:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4)))
	P = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 6624, 4))) = P
	*I(p.Add(a, v(u(e))+1864)) = P
	*I(p.Add(a, v(u(e))+1684)) = P
	ap = *J(p.Add(a, v(u(e))+1440))
	a5 = i(*B(p.Add(a, k[55])))
	if a5 != 0 {
		goto E
	}
	C = ap&-262657 | 512
F:
	*J(p.Add(a, v(u(e))+1440)) = C
	if C&524288 == 0 {
		goto G
	}
	*J(p.Add(a, v(u(e))+1440)) = C&-524545 | 256
	a6 = *I(p.Add(a, v(u(e))+v(k[56])))
	*I(p.Add(a, v(u(e))+v(k[56]))) = a6 | 2
G:
	a7 = 0
	c = *I(p.Add(a, v(u(l0))+176))
	a8 = *I(p.Add(a, k[57]))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1736, 4))) = a8
	a9 = *I(p.Add(a, k[58]))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1752, 4))) = a9
	ba = *I(p.Add(a, k[59]))
	*I(p.Add(a, v(u(c))+1744)) = ba
	o = 1
	d = *I(p.Add(a, v(u(c))+1736))
	q = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	if d == q {
		r = o
		goto d
	}
	if q == 0 {
		r = 1
		goto d
	}
	if q == 15060140 {
		r = 1
		goto d
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	bd = Fn9471(m, bb, bc)
	a = m.M
	r = base.B2i32(d == 15060140) | base.B2i32(bd == 0)
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 6332, 1))) = b(r)
	s = *I(p.Add(a, v(u(c))+1752))
	if d == s {
		t = o
		goto e
	}
	if s == 0 {
		t = o
		goto e
	}
	if s == 15060140 {
		t = o
		goto e
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	bg = Fn9471(m, be, bf)
	a = m.M
	t = base.B2i32(d == 15060140) | base.B2i32(bg == 0)
e:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 6333, 1))) = b(t)
	Q = 1
	w = *I(p.Add(a, v(u(c))+1732))
	if d == w {
		x = Q
		goto f
	}
	if w == 0 {
		x = Q
		goto f
	}
	if w == 15060140 {
		x = Q
		goto f
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4)))
	bj = Fn9471(m, bh, bi)
	a = m.M
	x = base.B2i32(d == 15060140) | base.B2i32(bj == 0)
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 6334, 1))) = b(x)
	aj = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l1+i(k[60]))), 0, 2))) = h(aj)
	*I(p.Add(a, v(u(l1))+v(k[61]))) = aj
	R = *I(p.Add(a, v(u(l0))+176))
	bp = *J(p.Add(a, k[62]))
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 1432, 8))) = bp
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 1464, 8))) = 4294967297
	bk = *I(p.Add(a, v(u(l0))+128))
	if bk != 0 {
		A = a7
		goto b
	}
	y = *I(p.Add(a, v(u(R))+12))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if z == 0 {
		goto m
	}
	ak = z + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = ak
	al = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	am = 0
	*I(p.Add(a, u(z))) = am
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 4))) = bl - ak
	if al == am {
		goto m
	}
	S = al
H:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	Fn9058(m, S)
	a = m.M
	if an != 0 {
		S = an
		goto H
	}
m:
	return 0
g:
	E = 1
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 14200, 1))))
	if ar&E != 0 {
		g = E
		goto c
	}
	W = *I(p.Add(a, v(u(l1))+1492))
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 1442, 1))))
	if as&16 != 0 {
		g = E
		goto c
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 6544, 4)))
	g = base.B2i32(at != 0)
	goto c
b:
	return A
h:
	bq = *J(p.Add(a, v(u(l1))+v(k[63])))
	*J(p.Add(a, v(u(l1))+v(k[64]))) = bq
	A = 0
	goto b
k:
	return 0
t:
	ab = *I(p.Add(a, v(u(l0))+152))
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 40, 1))))
	if aR&32 != 0 {
		L = 0
		T = ao
		goto l
	}
	bn = *J(p.Add(a, u(ab)))
	bo = j(*U(p.Add(a, v(u(l0))+124)))
	L = 1
	T = bn + bo
	goto l
u:
	ac = aU
	goto v
x:
	ae = aW
	goto y
A:
	ag = a0
	goto B
C:
	ah = a1
	goto D
E:
	C = ap | 262656
	goto F
}
func Fn44343(m *base.Module, l0 int32, l1 int64, l2 int32) {
	a := m.M
	var w, d, x, y, z, A, C, D, E, F, k, G, H, K, l, n i
	var L, o, e, g, q, N, O, c, P, Q, R, T, U, V, W, X i
	var Y, r, Z, s, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al i
	var h, t, f, am, an, ao j
	_, _, _, _, _ = D, Q, U, ai, ak
	w = m.G0
	d = w - 192
	m.G0 = d
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = l1
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 372, 1))))
	if x != 0 {
		goto b
	}
	y = i(*B(p.Add(a, v(u(l0))+180)))
	if y&1 != 0 {
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, l2+8)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if A == 0 {
		goto b
	}
	*I(p.Add(a, v(u(d))+12)) = d + 16
	D = Fn44340(m, l0+8, d+12)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = i(*B(p.Add(a, v(u(l0))+180)))
	if F != 0 {
		goto b
	}
	k = *I(p.Add(a, v(u(l0))+200))
	G = *I(p.Add(a, u(l2)))
	h = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	t = (h>>63 ^ h) << 1
	H = *I(p.Add(a, v(u(l0))+196))
	if u(H) < u(k+i(u((64-base.I32_wrap_i64(base.I64_clz(t)))*575)>>12)+1) {
		goto d
	}
	K = *I(p.Add(a, v(u(l0))+192))
	*J(p.Add(a, v(u(d))+16)) = t | j(v(h)>>63)
	l = K + k
	n = 16
	L = m.G0
	o = L - n
	f = *J(p.Add(a, base.MemoryEA(m, v(u(d+n)), 0, 8)))
	e = i(u((64-base.I32_wrap_i64(base.I64_clz(f)))*575) >> 12)
	g = e + 1
	q = -1
	N = base.I32_wrap_i64(f<<(uint(base.I64_extend_i32_u(g))%64)) | i(j(q<<(uint(e)%32))^j(q))
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(N)
	if v(f) < 128 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = j(v(f) >> (uint(base.I64_extend_i32_u(i(u(e+8)>>4)-e+7)) % 64))
	if e == 0 {
		goto c
	}
	base.MemoryCopy(m, l+1, o+8, e)
c:
	O = *I(p.Add(a, v(u(l0))+200))
	*I(p.Add(a, v(u(l0))+200)) = g + O
	if g != 0 {
		goto b
	}
d:
	c = Fn43633(m, d+16, 273571, 244823, 46, 304192)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 8))) = 1
	Q = Fn8150(m, l0+16, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto e
	}
	W = i(*S(p.Add(a, v(u(l0))+175)))
	if -1 < W {
		goto f
	}
	X = *I(p.Add(a, v(u(l0))+164))
	Y = *I(p.Add(a, v(u(l0))+172))
	Fn9018(m, X, Y&2147483647)
	a = m.M
f:
	an = *J(p.Add(a, v(u(c))+148))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+164)), 0, 8))) = an
	r = 0
	*B(p.Add(a, v(u(c))+148)) = b(r)
	Z = *I(p.Add(a, v(u(c))+160))
	*I(p.Add(a, v(u(l0))+176)) = Z
	ao = *J(p.Add(a, v(u(c))+168))
	*J(p.Add(a, v(u(l0))+184)) = ao
	s = *I(p.Add(a, base.MemoryEA(m, 0, 9687200, 4)))
	*I(p.Add(a, u(c))) = s
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(c+156)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+172)), 0, 4))) = aa
	*B(p.Add(a, v(u(c))+159)) = b(r)
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+164)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+180)), 0, 1))) = b(ab)
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(s+-12)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, 32, 9687200, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+ac)), 0, 4))) = ad
	*I(p.Add(a, v(u(c))+12)) = 9686584
	ae = *I(p.Add(a, base.MemoryEA(m, 36, 9687200, 4)))
	*I(p.Add(a, v(u(c))+8)) = ae
	af = i(*S(p.Add(a, v(u(c))+55)))
	if -1 < af {
		goto g
	}
	ag = *I(p.Add(a, v(u(c))+44))
	ah = *I(p.Add(a, v(u(c))+52))
	Fn9018(m, ag, ah&2147483647)
	a = m.M
g:
	*I(p.Add(a, v(u(c))+12)) = 9686480
	ai = Fn8423(m, c+16)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = Fn8075(m, c+64)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
b:
	m.G0 = d + 192
	return
a:
	return
e:
	T = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	U = Fn43635(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
	goto a
}
func Fn44983(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var T, e, c, x, U, g, V, y, z, l, n, W, s, X, A, o i
	var d, Y, C, Z, aa, ab, D, E, G, ac, ad, h, ae, k, q, H i
	var K, t, af, L, r, N, ag, w, ah, O, ai, P, Q i
	var R, S f
	var aj j
	T = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if c != 0 {
		goto h
	}
	o = 0
a:
	d = Fn9012(m, 24)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = e
	C = 0
	*I(p.Add(a, u(d))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = 0
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	*I(p.Add(a, v(u(d))+8)) = aa
	R = *F(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	ab = *I(p.Add(a, v(u(l1))+12))
	S = base.F32_convert_i32_u(ab + 1)
	if c == C {
		goto i
	}
	if base.F32_lt(base.F32_mul(R, base.F32_convert_i32_u(c)), S) == 0 {
		k = c
		q = o
		goto b
	}
i:
	D = c<<1 | (base.B2i32(u(c) < 3) | base.B2i32(c&(c+-1) != 0))
	E = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(S, R)))
	if u(E) < u(D) {
		goto j
	}
	G = E
k:
	Fn44971(m, l1, G)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto l
	}
	h = *I(p.Add(a, v(u(l1))+4))
	if h&(h+-1) != 0 {
		goto m
	}
	k = h
	q = (h + -1) & e
b:
	H = *I(p.Add(a, u(l1)))
	K = H + q<<2
	t = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if t != 0 {
		goto n
	}
	af = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, u(d))) = af
	*I(p.Add(a, v(u(l1))+8)) = d
	*I(p.Add(a, u(K))) = l1 + 8
	L = *I(p.Add(a, u(d)))
	if L == 0 {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	N = k + -1
	if k&N != 0 {
		goto o
	}
	w = r & N
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(H+w<<2)), 0, 4))) = d
d:
	O = 1
	ai = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l1))+12)) = ai + O
	P = d
	Q = O
p:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(Q)
	*I(p.Add(a, u(l0))) = P
	return
h:
	x = base.I32_popcnt(c)
	if 1 < u(x) {
		goto q
	}
	g = (c + -1) & e
f:
	V = *I(p.Add(a, u(l1)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(V+g<<2)), 0, 4)))
	if y == 0 {
		o = g
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if z == 0 {
		o = g
		goto a
	}
	l = z
r:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if n == e {
		goto s
	}
	if 1 < u(x) {
		goto t
	}
	s = n & (c + -1)
g:
	if s != g {
		o = g
		goto a
	}
u:
	A = *I(p.Add(a, u(l)))
	if A != 0 {
		l = A
		goto r
	}
	o = g
	goto a
q:
	if u(e) < u(c) {
		g = e
		goto f
	}
	U = base.I32_rem_u_s(e, c)
	g = U
	goto f
s:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	if X != e {
		goto u
	}
	P = l
	Q = 0
	goto p
t:
	if u(n) < u(c) {
		s = n
		goto g
	}
	W = base.I32_rem_u_s(n, c)
	s = W
	goto g
c:
	return
l:
	ad = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = T
	Fn9018(m, d, 24)
	a = m.M
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
	goto c
j:
	G = D
	goto k
m:
	if !(u(h) <= u(e)) {
		k = h
		q = e
		goto b
	}
	ae = base.I32_rem_u_s(e, h)
	k = h
	q = ae
	goto b
n:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	*I(p.Add(a, u(d))) = ah
	*I(p.Add(a, u(t))) = d
	goto d
o:
	if u(r) < u(k) {
		w = r
		goto e
	}
	ag = base.I32_rem_u_s(r, k)
	w = ag
	goto e
}
func Fn45859(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var T, c, U, V, W, X, Y, Z, aa, h, l, f, E, n, ab, F i
	var ac, G, H, K, ad, b, ae, af, o, L, ag, q, N, d, O, r i
	var ah, ai, aj, P, e, ak, s, t, al, am, w, Q, g, R, x, S i
	var y, an, z, A, ao, C, D, ap, aq, ar, as, at, au, av i
	var aw j
	_, _, _ = ap, as, au
	T = m.G0
	c = T - 48
	m.G0 = c
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 112, 4)))
	if U == 1 {
		goto h
	}
	V = *I(p.Add(a, v(u(l1))+96))
	if V != 1 {
		goto b
	}
h:
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 10273, 1))))
	if W != 0 {
		goto i
	}
	X = *I(p.Add(a, v(u(l2))+v(k[65])))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 6936, 1))))
	if Y != 1 {
		goto b
	}
i:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1756, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 52, 4)))
	h = 4072
	l = 0
	f = -40
j:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[66]))), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[67]))), 0, 4)))
	if h < n {
		goto d
	}
	if E+n <= h {
		goto d
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	F = 2
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab+(h-n)<<(uint(F)%32)+l<<(uint(F)%32))), 0, 4)))
	H = ac
k:
	K = l2 + 1516
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = K
	Fn25222(m, l0, 1, 4072, H, c+16)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	b = Fn9626(m, c+32)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = 0
	L = Fn64572(m, af, 65536, o, o)
	a = m.M
	if L == o {
		goto l
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = 2
l:
	ag = *I(p.Add(a, u(b)))
	q = 0
	N = Fn64572(m, ag, 2, q, q)
	a = m.M
	if N == q {
		goto m
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = 13806
m:
	d = 35
n:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[68]))), 0, 1))))
	if O == 47 {
		goto e
	}
	if O == 92 {
		goto e
	}
	d = d + -1
	goto n
b:
	m.G0 = c + 48
	return
o:
	H = 433701
	goto k
d:
	G = f + 4
	if G != 0 {
		l = E + l
		f = G
		goto j
	}
	goto o
a:
	return
e:
	r = 0
	if (d+-3)&-5 != 17 {
		e = r
		goto c
	}
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[69]))), 0, 1))))
	if ah != 112 {
		e = r
		goto c
	}
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[70]))), 0, 1))))
	if ai != 108 {
		e = r
		goto c
	}
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[71]))), 0, 1))))
	if aj == 95 {
		goto p
	}
	P = 0
q:
	e = P
c:
	if e == 0 {
		goto f
	}
	ak = *I(p.Add(a, u(b)))
	s = 0
	t = Fn64572(m, ak, 512, s, s)
	a = m.M
	if t == s {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = e
	al = Fn9478(m, e)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = al
f:
	am = *I(p.Add(a, u(b)))
	w = 0
	Q = Fn64572(m, am, 128, w, w)
	a = m.M
	if Q == w {
		goto r
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = 10445
r:
	g = 31
s:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[71]))), 0, 1))))
	if R == 47 {
		goto g
	}
	if R == 92 {
		goto g
	}
	x = -1
	S = g + x
	if S != x {
		g = S
		goto s
	}
	y = x
t:
	an = *I(p.Add(a, u(b)))
	z = 0
	A = Fn64572(m, an, 64, z, z)
	a = m.M
	if A == z {
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = 30 - y
	*I(p.Add(a, u(A))) = y + 519067
u:
	ao = *I(p.Add(a, u(b)))
	C = 0
	D = Fn64572(m, ao, 256, C, C)
	a = m.M
	if D == C {
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4))) = 28
	*I(p.Add(a, u(D))) = 350217
v:
	*I(p.Add(a, u(c))) = K
	ap = Fn9627(m, b, 13806, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto w
	}
	au = Fn9629(m, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
p:
	P = 305676
	goto q
w:
	ar = i(m.ExcTag)
	aw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	as = Fn9629(m, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	{
		m.ExcTag = u(ar)
		m.ExcVals[0] = v(aw)
		m.ExcPending = 1
	}
	goto a
g:
	y = g
	goto t
}
func Fn46881(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, e, O, P, z, Q, R, T, U, k, o, q, A, C, n, D i
	var r, V, l, E, F, G, W, X, f, Y, s, Z, aa, ab, c, ac i
	var t, H, g, ad, K, w, L, ae, d, af, x, ag, ah, ai, y, aj i
	var ak, al i
	var am, h j
	_ = V
	N = m.G0
	e = N - 32
	m.G0 = e
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+-48)), 0, 4)))
	z = l1 + P
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4)))
	am = m.T0[R].(func(*base.Module, i) j)(m, z)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = am
	*I(p.Add(a, v(u(e))+16)) = 11027292
	Fn46869(m, l0, e+16, e+12, e+11)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(e))+12))
	if k == 0 {
		goto e
	}
	o = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if q == o {
		f = o
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if A == 0 {
		f = o
		goto b
	}
	C = q + 4
	n = A
	D = C
f:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	V = base.B2i32(u(r) < u(k))
	if u(r) < u(k) {
		goto g
	}
	l = n
h:
	if u(r) < u(k) {
		goto i
	}
	E = 0
j:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(n+E)), 0, 4)))
	if F != 0 {
		n = F
		D = l
		goto f
	}
	G = 0
	if l == C {
		f = G
		goto b
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	if u(k) < u(W) {
		f = G
		goto b
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	f = X
b:
	Fn46871(m, l0+52, f)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if s == 0 {
		g = f
		goto d
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 4)))
	m.T0[aa].(func(*base.Module, i))(m, s)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	g = f
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = l1
	Fn46882(m, g)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	K = l0 + 92
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if w == 0 {
		goto c
	}
	L = Fn46883(m, w+64, g+36)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if L == w+68 {
		goto c
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 40, 4)))
	if d == 0 {
		goto c
	}
	Fn46871(m, K, d)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if x == 0 {
		goto k
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4)))
	m.T0[ah].(func(*base.Module, i))(m, x)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
k:
	y = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 60, 1))) = b(y)
	*B(p.Add(a, v(u(d))+32)) = b(y)
	*B(p.Add(a, v(u(d))+8)) = b(y)
	*I(p.Add(a, v(u(d))+36)) = 11027416
	aj = i(*S(p.Add(a, v(u(d))+55)))
	if -1 < aj {
		goto l
	}
	ak = *I(p.Add(a, v(u(d))+44))
	Fn9058(m, ak)
	a = m.M
l:
	Fn9018(m, d, 72)
	a = m.M
c:
	Fn46870(m, K, g)
	a = m.M
	al = m.ExcPending
	if al == 0 {
		m.G0 = e + 32
		return
	}
a:
	return
e:
	c = Fn9012(m, 72)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = h
	t = 1
	*B(p.Add(a, v(u(c))+8)) = b(t)
	*J(p.Add(a, u(c))) = h
	*B(p.Add(a, v(u(c))+32)) = b(t)
	*I(p.Add(a, v(u(c))+36)) = 11027416
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = 11026808
	*B(p.Add(a, v(u(c))+60)) = b(t)
	*I(p.Add(a, v(u(c))+16)) = 11027292
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = h
	H = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = H
	*I(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 4))) = H
	*J(p.Add(a, v(u(c))+44)) = h
	g = c
	goto d
g:
	l = D
	goto h
i:
	E = 4
	goto j
}
func Fn46895(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, e, O, P, z, Q, R, T, U, k, o, q, A, C, n, D i
	var r, V, l, E, F, G, W, X, f, Y, s, Z, aa, ab, c, ac i
	var t, H, g, ad, K, w, L, ae, d, af, x, ag, ah, ai, y, aj i
	var ak, al i
	var am, h j
	_ = V
	N = m.G0
	e = N - 32
	m.G0 = e
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+-48)), 0, 4)))
	z = l1 + P
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4)))
	am = m.T0[R].(func(*base.Module, i) j)(m, z)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = am
	*I(p.Add(a, v(u(e))+16)) = 11027292
	Fn46887(m, l0, e+16, e+12, e+11)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(e))+12))
	if k == 0 {
		goto e
	}
	o = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if q == o {
		f = o
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if A == 0 {
		f = o
		goto b
	}
	C = q + 4
	n = A
	D = C
f:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	V = base.B2i32(u(r) < u(k))
	if u(r) < u(k) {
		goto g
	}
	l = n
h:
	if u(r) < u(k) {
		goto i
	}
	E = 0
j:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(n+E)), 0, 4)))
	if F != 0 {
		n = F
		D = l
		goto f
	}
	G = 0
	if l == C {
		f = G
		goto b
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	if u(k) < u(W) {
		f = G
		goto b
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	f = X
b:
	Fn46889(m, l0+52, f)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if s == 0 {
		g = f
		goto d
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 4)))
	m.T0[aa].(func(*base.Module, i))(m, s)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	g = f
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = l1
	Fn46896(m, g)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	K = l0 + 92
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	if w == 0 {
		goto c
	}
	L = Fn46897(m, w+64, g+36)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if L == w+68 {
		goto c
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 40, 4)))
	if d == 0 {
		goto c
	}
	Fn46889(m, K, d)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if x == 0 {
		goto k
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4)))
	m.T0[ah].(func(*base.Module, i))(m, x)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
k:
	y = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 60, 1))) = b(y)
	*B(p.Add(a, v(u(d))+32)) = b(y)
	*B(p.Add(a, v(u(d))+8)) = b(y)
	*I(p.Add(a, v(u(d))+36)) = 11027416
	aj = i(*S(p.Add(a, v(u(d))+55)))
	if -1 < aj {
		goto l
	}
	ak = *I(p.Add(a, v(u(d))+44))
	Fn9058(m, ak)
	a = m.M
l:
	Fn9018(m, d, 72)
	a = m.M
c:
	Fn46888(m, K, g)
	a = m.M
	al = m.ExcPending
	if al == 0 {
		m.G0 = e + 32
		return
	}
a:
	return
e:
	c = Fn9012(m, 72)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = h
	t = 1
	*B(p.Add(a, v(u(c))+8)) = b(t)
	*J(p.Add(a, u(c))) = h
	*B(p.Add(a, v(u(c))+32)) = b(t)
	*I(p.Add(a, v(u(c))+36)) = 11027416
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = 11026808
	*B(p.Add(a, v(u(c))+60)) = b(t)
	*I(p.Add(a, v(u(c))+16)) = 11027292
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = h
	H = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = H
	*I(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 4))) = H
	*J(p.Add(a, v(u(c))+44)) = h
	g = c
	goto d
g:
	l = D
	goto h
i:
	E = 4
	goto j
}
func Fn46909(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, d, O, P, y, Q, R, T, l, U, h, o, z, A, n, C i
	var q, V, k, D, E, F, W, X, f, Y, r, Z, aa, ab, c, ac i
	var G, H, ad, g, ae, K, s, L, af, e, ag, t, ah, ai, aj, w i
	var ak, al, am i
	var an, x j
	_ = V
	N = m.G0
	d = N - 32
	m.G0 = d
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+-48)), 0, 4)))
	y = l1 + P
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4)))
	an = m.T0[R].(func(*base.Module, i) j)(m, y)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8))) = an
	*I(p.Add(a, v(u(d))+16)) = 11027292
	l = 0
	*I(p.Add(a, v(u(d))+12)) = l
	*B(p.Add(a, v(u(d))+11)) = b(l)
	Fn46877(m, l0, d+16, d+12, d+11)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(d))+12))
	if h == 0 {
		goto e
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if o == 0 {
		f = l
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if z == 0 {
		f = l
		goto b
	}
	A = o + 4
	n = z
	C = A
f:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	V = base.B2i32(u(q) < u(h))
	if u(q) < u(h) {
		goto g
	}
	k = n
h:
	if u(q) < u(h) {
		goto i
	}
	D = 0
j:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(n+D)), 0, 4)))
	if E != 0 {
		n = E
		C = k
		goto f
	}
	F = 0
	if k == A {
		f = F
		goto b
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	if u(h) < u(W) {
		f = F
		goto b
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	f = X
b:
	Fn46879(m, l0+52, f)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if r == 0 {
		g = f
		goto d
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 4)))
	m.T0[aa].(func(*base.Module, i))(m, r)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	g = f
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = l1
	Fn46910(m, g)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	K = l0 + 92
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	if s == 0 {
		goto c
	}
	L = Fn46876(m, s+64, g+40)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if L == s+68 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 56, 4)))
	if e == 0 {
		goto c
	}
	Fn46879(m, K, e)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if t == 0 {
		goto k
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	m.T0[ai].(func(*base.Module, i))(m, t)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
k:
	w = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 1))) = b(w)
	*B(p.Add(a, v(u(e))+32)) = b(w)
	*B(p.Add(a, v(u(e))+8)) = b(w)
	*I(p.Add(a, v(u(e))+40)) = 11027476
	ak = i(*S(p.Add(a, v(u(e))+75)))
	if -1 < ak {
		goto l
	}
	al = *I(p.Add(a, v(u(e))+64))
	Fn9058(m, al)
	a = m.M
l:
	Fn9018(m, e, 88)
	a = m.M
c:
	Fn46878(m, K, g)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		m.G0 = d + 32
		return
	}
a:
	return
e:
	c = Fn9012(m, 88)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = x
	G = 1
	*B(p.Add(a, v(u(c))+8)) = b(G)
	*J(p.Add(a, u(c))) = x
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))) = b(G)
	*I(p.Add(a, v(u(c))+16)) = 11027292
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = x
	H = 40
	base.MemoryFill(m, c+H, i(0), H)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = 0
	*I(p.Add(a, v(u(c))+40)) = 11027476
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = 11026808
	ad = 1
	*B(p.Add(a, v(u(c))+80)) = b(ad)
	g = c
	goto d
g:
	k = C
	goto h
i:
	D = 4
	goto j
}
func Fn47064(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, e, O, P, z, Q, R, T, U, k, o, q, A, C, n, D i
	var r, V, l, E, F, G, W, X, f, Y, s, Z, aa, ab, c, ac i
	var t, H, g, ad, K, w, L, ae, d, af, x, ag, ah, ai, y, aj i
	var ak, al i
	var am, h j
	_ = V
	N = m.G0
	e = N - 32
	m.G0 = e
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+-48)), 0, 4)))
	z = l1 + P
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4)))
	am = m.T0[R].(func(*base.Module, i) j)(m, z)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = am
	*I(p.Add(a, v(u(e))+16)) = 11027292
	Fn47058(m, l0, e+16, e+12, e+11)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(e))+12))
	if k == 0 {
		goto e
	}
	o = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if q == o {
		f = o
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if A == 0 {
		f = o
		goto b
	}
	C = q + 4
	n = A
	D = C
f:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	V = base.B2i32(u(r) < u(k))
	if u(r) < u(k) {
		goto g
	}
	l = n
h:
	if u(r) < u(k) {
		goto i
	}
	E = 0
j:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(n+E)), 0, 4)))
	if F != 0 {
		n = F
		D = l
		goto f
	}
	G = 0
	if l == C {
		f = G
		goto b
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	if u(k) < u(W) {
		f = G
		goto b
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	f = X
b:
	Fn47060(m, l0+52, f)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if s == 0 {
		g = f
		goto d
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 4)))
	m.T0[aa].(func(*base.Module, i))(m, s)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	g = f
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = l1
	Fn47066(m, g)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	K = l0 + 92
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	if w == 0 {
		goto c
	}
	L = Fn47057(m, w+64, g+36)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if L == w+68 {
		goto c
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 40, 4)))
	if d == 0 {
		goto c
	}
	Fn47060(m, K, d)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if x == 0 {
		goto k
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4)))
	m.T0[ah].(func(*base.Module, i))(m, x)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
k:
	y = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 60, 1))) = b(y)
	*B(p.Add(a, v(u(d))+32)) = b(y)
	*B(p.Add(a, v(u(d))+8)) = b(y)
	*I(p.Add(a, v(u(d))+36)) = 11027416
	aj = i(*S(p.Add(a, v(u(d))+55)))
	if -1 < aj {
		goto l
	}
	ak = *I(p.Add(a, v(u(d))+44))
	Fn9058(m, ak)
	a = m.M
l:
	Fn9018(m, d, 72)
	a = m.M
c:
	Fn47059(m, K, g)
	a = m.M
	al = m.ExcPending
	if al == 0 {
		m.G0 = e + 32
		return
	}
a:
	return
e:
	c = Fn9012(m, 72)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = h
	t = 1
	*B(p.Add(a, v(u(c))+8)) = b(t)
	*J(p.Add(a, u(c))) = h
	*B(p.Add(a, v(u(c))+32)) = b(t)
	*I(p.Add(a, v(u(c))+36)) = 11027416
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = 11026808
	*B(p.Add(a, v(u(c))+60)) = b(t)
	*I(p.Add(a, v(u(c))+16)) = 11027292
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = h
	H = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = H
	*I(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 4))) = H
	*J(p.Add(a, v(u(c))+44)) = h
	g = c
	goto d
g:
	l = D
	goto h
i:
	E = 4
	goto j
}
func Fn50724(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, c, r, o, s, t, w, x, y, z, l, A, B, C, n i
	var E, F, G, e, H, J, K, L, N, O, P, Q, R, f, T, U i
	var V, W, X, Y, Z, aa, ab, g, ac, ad, ae, af, ag, ah, ai, aj i
	var ak, al, am, an, h, ao, ap, aq, ar, as, at, au, av, aw, ax, ay i
	var az, k, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN i
	var aO i
	var aP, aQ, aR, aS, aT, aU, aV j
	var aW, aX, aY, aZ d
	_, _, _, _ = s, x, aL, aN
	q = m.G0
	b = q - 176
	m.G0 = b
	c = Fn15194(m, b+28)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	o = c + 8
	s = Fn29411(m, o, 297888)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn50702(m, b+16, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn41845(m, o, b+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto e
	}
	n = b + 16
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < E {
		goto f
	}
	F = *I(p.Add(a, u(n)))
	G = *I(p.Add(a, v(u(n))+8))
	Fn9018(m, F, G&2147483647)
	a = m.M
f:
	e = Fn9646(m, b+16, 1020530)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn50683(m, c, e, l1+128)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto g
	}
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < P {
		goto h
	}
	Q = *I(p.Add(a, u(e)))
	R = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, Q, R&2147483647)
	a = m.M
h:
	f = Fn9646(m, b+16, 1020539)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn50683(m, c, f, l1+136)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto i
	}
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < Z {
		goto j
	}
	aa = *I(p.Add(a, u(f)))
	ab = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, aa, ab&2147483647)
	a = m.M
j:
	g = Fn9646(m, b+16, 1020523)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aW = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 8)))
	ad = *I(p.Add(a, u(l1)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 24, 4)))
	aX = m.T0[ae].(func(*base.Module, i) d)(m, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.F64_mul(aW, aX)
	Fn50683(m, c, g, b+8)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < al {
		goto k
	}
	am = *I(p.Add(a, u(g)))
	an = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, am, an&2147483647)
	a = m.M
k:
	h = Fn9646(m, b+16, 1020516)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	aY = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 152, 8)))
	ap = *I(p.Add(a, u(l1)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 24, 4)))
	aZ = m.T0[aq].(func(*base.Module, i) d)(m, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto d
	}
	*D(p.Add(a, v(u(b))+8)) = base.F64_mul(aY, aZ)
	Fn50683(m, c, h, b+8)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto d
	}
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < ax {
		goto l
	}
	ay = *I(p.Add(a, u(h)))
	az = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, ay, az&2147483647)
	a = m.M
l:
	k = Fn9646(m, b+16, 1020555)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn50683(m, c, k, l1+160)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto m
	}
	aG = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aG {
		goto n
	}
	aH = *I(p.Add(a, u(k)))
	aI = *I(p.Add(a, v(u(k))+8))
	Fn9018(m, aH, aI&2147483647)
	a = m.M
n:
	Fn29412(m, l0, c+12)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aN = Fn15197(m, c)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	m.G0 = b + 176
	return
a:
	aK = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aL = Fn15197(m, c)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	{
		m.ExcTag = u(aK)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
b:
	return
e:
	z = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	l = b + 16
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < A {
		goto o
	}
	B = *I(p.Add(a, u(l)))
	C = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, B, C&2147483647)
	a = m.M
o:
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(aP)
		m.ExcPending = 1
	}
	goto a
g:
	K = i(m.ExcTag)
	aQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < L {
		goto p
	}
	N = *I(p.Add(a, u(e)))
	O = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, N, O&2147483647)
	a = m.M
p:
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(aQ)
		m.ExcPending = 1
	}
	goto a
i:
	V = i(m.ExcTag)
	aR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < W {
		goto q
	}
	X = *I(p.Add(a, u(f)))
	Y = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, X, Y&2147483647)
	a = m.M
q:
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(aR)
		m.ExcPending = 1
	}
	goto a
c:
	ah = i(m.ExcTag)
	aS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < ai {
		goto r
	}
	aj = *I(p.Add(a, u(g)))
	ak = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, aj, ak&2147483647)
	a = m.M
r:
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(aS)
		m.ExcPending = 1
	}
	goto a
d:
	at = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	au = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < au {
		goto s
	}
	av = *I(p.Add(a, u(h)))
	aw = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, av, aw&2147483647)
	a = m.M
s:
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
	goto a
m:
	aC = i(m.ExcTag)
	aU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aD {
		goto t
	}
	aE = *I(p.Add(a, u(k)))
	aF = *I(p.Add(a, v(u(k))+8))
	Fn9018(m, aE, aF&2147483647)
	a = m.M
t:
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(aU)
		m.ExcPending = 1
	}
	goto a
}
func Fn50745(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, c, r, o, s, t, w, x, y, z, l, A, B, C, n i
	var E, F, G, e, H, J, K, L, N, O, P, Q, R, f, T, U i
	var V, W, X, Y, Z, aa, ab, g, ac, ad, ae, af, ag, ah, ai, aj i
	var ak, al, am, an, h, ao, ap, aq, ar, as, at, au, av, aw, ax, ay i
	var az, k, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN i
	var aO i
	var aP, aQ, aR, aS, aT, aU, aV j
	var aW, aX, aY, aZ d
	_, _, _, _ = s, x, aL, aN
	q = m.G0
	b = q - 176
	m.G0 = b
	c = Fn15194(m, b+28)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	o = c + 8
	s = Fn29411(m, o, 498200)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn50702(m, b+16, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn41845(m, o, b+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto e
	}
	n = b + 16
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < E {
		goto f
	}
	F = *I(p.Add(a, u(n)))
	G = *I(p.Add(a, v(u(n))+8))
	Fn9018(m, F, G&2147483647)
	a = m.M
f:
	e = Fn9646(m, b+16, 1020530)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn50683(m, c, e, l1+128)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto g
	}
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < P {
		goto h
	}
	Q = *I(p.Add(a, u(e)))
	R = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, Q, R&2147483647)
	a = m.M
h:
	f = Fn9646(m, b+16, 1020539)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn50683(m, c, f, l1+136)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto i
	}
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < Z {
		goto j
	}
	aa = *I(p.Add(a, u(f)))
	ab = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, aa, ab&2147483647)
	a = m.M
j:
	g = Fn9646(m, b+16, 1020523)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aW = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 152, 8)))
	ad = *I(p.Add(a, u(l1)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 24, 4)))
	aX = m.T0[ae].(func(*base.Module, i) d)(m, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.F64_mul(aW, aX)
	Fn50683(m, c, g, b+8)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < al {
		goto k
	}
	am = *I(p.Add(a, u(g)))
	an = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, am, an&2147483647)
	a = m.M
k:
	h = Fn9646(m, b+16, 1020516)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	aY = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 8)))
	ap = *I(p.Add(a, u(l1)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 24, 4)))
	aZ = m.T0[aq].(func(*base.Module, i) d)(m, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto d
	}
	*D(p.Add(a, v(u(b))+8)) = base.F64_mul(aY, aZ)
	Fn50683(m, c, h, b+8)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto d
	}
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < ax {
		goto l
	}
	ay = *I(p.Add(a, u(h)))
	az = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, ay, az&2147483647)
	a = m.M
l:
	k = Fn9646(m, b+16, 1020548)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn50683(m, c, k, l1+144)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto m
	}
	aG = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aG {
		goto n
	}
	aH = *I(p.Add(a, u(k)))
	aI = *I(p.Add(a, v(u(k))+8))
	Fn9018(m, aH, aI&2147483647)
	a = m.M
n:
	Fn29412(m, l0, c+12)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aN = Fn15197(m, c)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	m.G0 = b + 176
	return
a:
	aK = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aL = Fn15197(m, c)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	{
		m.ExcTag = u(aK)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
b:
	return
e:
	z = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	l = b + 16
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < A {
		goto o
	}
	B = *I(p.Add(a, u(l)))
	C = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, B, C&2147483647)
	a = m.M
o:
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(aP)
		m.ExcPending = 1
	}
	goto a
g:
	K = i(m.ExcTag)
	aQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < L {
		goto p
	}
	N = *I(p.Add(a, u(e)))
	O = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, N, O&2147483647)
	a = m.M
p:
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(aQ)
		m.ExcPending = 1
	}
	goto a
i:
	V = i(m.ExcTag)
	aR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < W {
		goto q
	}
	X = *I(p.Add(a, u(f)))
	Y = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, X, Y&2147483647)
	a = m.M
q:
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(aR)
		m.ExcPending = 1
	}
	goto a
c:
	ah = i(m.ExcTag)
	aS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < ai {
		goto r
	}
	aj = *I(p.Add(a, u(g)))
	ak = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, aj, ak&2147483647)
	a = m.M
r:
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(aS)
		m.ExcPending = 1
	}
	goto a
d:
	at = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	au = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < au {
		goto s
	}
	av = *I(p.Add(a, u(h)))
	aw = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, av, aw&2147483647)
	a = m.M
s:
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
	goto a
m:
	aC = i(m.ExcTag)
	aU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aD {
		goto t
	}
	aE = *I(p.Add(a, u(k)))
	aF = *I(p.Add(a, v(u(k))+8))
	Fn9018(m, aE, aF&2147483647)
	a = m.M
t:
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(aU)
		m.ExcPending = 1
	}
	goto a
}
func Fn50748(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, c, r, o, s, t, w, x, y, z, l, A, B, C, n i
	var E, F, G, e, H, J, K, L, N, O, P, Q, R, f, T, U i
	var V, W, X, Y, Z, aa, ab, g, ac, ad, ae, af, ag, ah, ai, aj i
	var ak, al, am, an, h, ao, ap, aq, ar, as, at, au, av, aw, ax, ay i
	var az, k, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN i
	var aO i
	var aP, aQ, aR, aS, aT, aU, aV j
	var aW, aX, aY, aZ d
	_, _, _, _ = s, x, aL, aN
	q = m.G0
	b = q - 176
	m.G0 = b
	c = Fn15194(m, b+28)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	o = c + 8
	s = Fn29411(m, o, 45392)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn50702(m, b+16, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn41845(m, o, b+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto e
	}
	n = b + 16
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < E {
		goto f
	}
	F = *I(p.Add(a, u(n)))
	G = *I(p.Add(a, v(u(n))+8))
	Fn9018(m, F, G&2147483647)
	a = m.M
f:
	e = Fn9646(m, b+16, 1020530)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn50683(m, c, e, l1+128)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto g
	}
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < P {
		goto h
	}
	Q = *I(p.Add(a, u(e)))
	R = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, Q, R&2147483647)
	a = m.M
h:
	f = Fn9646(m, b+16, 1020539)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn50683(m, c, f, l1+136)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto i
	}
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < Z {
		goto j
	}
	aa = *I(p.Add(a, u(f)))
	ab = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, aa, ab&2147483647)
	a = m.M
j:
	g = Fn9646(m, b+16, 1020523)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aW = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 152, 8)))
	ad = *I(p.Add(a, u(l1)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 24, 4)))
	aX = m.T0[ae].(func(*base.Module, i) d)(m, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.F64_mul(aW, aX)
	Fn50683(m, c, g, b+8)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < al {
		goto k
	}
	am = *I(p.Add(a, u(g)))
	an = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, am, an&2147483647)
	a = m.M
k:
	h = Fn9646(m, b+16, 1020516)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	aY = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 8)))
	ap = *I(p.Add(a, u(l1)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 24, 4)))
	aZ = m.T0[aq].(func(*base.Module, i) d)(m, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto d
	}
	*D(p.Add(a, v(u(b))+8)) = base.F64_mul(aY, aZ)
	Fn50683(m, c, h, b+8)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto d
	}
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < ax {
		goto l
	}
	ay = *I(p.Add(a, u(h)))
	az = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, ay, az&2147483647)
	a = m.M
l:
	k = Fn9646(m, b+16, 1020548)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn50683(m, c, k, l1+144)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto m
	}
	aG = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aG {
		goto n
	}
	aH = *I(p.Add(a, u(k)))
	aI = *I(p.Add(a, v(u(k))+8))
	Fn9018(m, aH, aI&2147483647)
	a = m.M
n:
	Fn29412(m, l0, c+12)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aN = Fn15197(m, c)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	m.G0 = b + 176
	return
a:
	aK = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aL = Fn15197(m, c)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	{
		m.ExcTag = u(aK)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
b:
	return
e:
	z = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	l = b + 16
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < A {
		goto o
	}
	B = *I(p.Add(a, u(l)))
	C = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, B, C&2147483647)
	a = m.M
o:
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(aP)
		m.ExcPending = 1
	}
	goto a
g:
	K = i(m.ExcTag)
	aQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < L {
		goto p
	}
	N = *I(p.Add(a, u(e)))
	O = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, N, O&2147483647)
	a = m.M
p:
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(aQ)
		m.ExcPending = 1
	}
	goto a
i:
	V = i(m.ExcTag)
	aR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < W {
		goto q
	}
	X = *I(p.Add(a, u(f)))
	Y = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, X, Y&2147483647)
	a = m.M
q:
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(aR)
		m.ExcPending = 1
	}
	goto a
c:
	ah = i(m.ExcTag)
	aS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < ai {
		goto r
	}
	aj = *I(p.Add(a, u(g)))
	ak = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, aj, ak&2147483647)
	a = m.M
r:
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(aS)
		m.ExcPending = 1
	}
	goto a
d:
	at = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	au = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < au {
		goto s
	}
	av = *I(p.Add(a, u(h)))
	aw = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, av, aw&2147483647)
	a = m.M
s:
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
	goto a
m:
	aC = i(m.ExcTag)
	aU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aD {
		goto t
	}
	aE = *I(p.Add(a, u(k)))
	aF = *I(p.Add(a, v(u(k))+8))
	Fn9018(m, aE, aF&2147483647)
	a = m.M
t:
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(aU)
		m.ExcPending = 1
	}
	goto a
}
func Fn50751(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, c, r, o, s, t, w, x, y, z, l, A, B, C, n i
	var E, F, G, e, H, J, K, L, N, O, P, Q, R, f, T, U i
	var V, W, X, Y, Z, aa, ab, g, ac, ad, ae, af, ag, ah, ai, aj i
	var ak, al, am, an, h, ao, ap, aq, ar, as, at, au, av, aw, ax, ay i
	var az, k, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN i
	var aO i
	var aP, aQ, aR, aS, aT, aU, aV j
	var aW, aX, aY, aZ d
	_, _, _, _ = s, x, aL, aN
	q = m.G0
	b = q - 176
	m.G0 = b
	c = Fn15194(m, b+28)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	o = c + 8
	s = Fn29411(m, o, 543657)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn50702(m, b+16, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn41845(m, o, b+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto e
	}
	n = b + 16
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < E {
		goto f
	}
	F = *I(p.Add(a, u(n)))
	G = *I(p.Add(a, v(u(n))+8))
	Fn9018(m, F, G&2147483647)
	a = m.M
f:
	e = Fn9646(m, b+16, 1020530)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn50683(m, c, e, l1+128)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto g
	}
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < P {
		goto h
	}
	Q = *I(p.Add(a, u(e)))
	R = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, Q, R&2147483647)
	a = m.M
h:
	f = Fn9646(m, b+16, 1020539)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn50683(m, c, f, l1+136)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto i
	}
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < Z {
		goto j
	}
	aa = *I(p.Add(a, u(f)))
	ab = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, aa, ab&2147483647)
	a = m.M
j:
	g = Fn9646(m, b+16, 1020523)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aW = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 152, 8)))
	ad = *I(p.Add(a, u(l1)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 24, 4)))
	aX = m.T0[ae].(func(*base.Module, i) d)(m, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.F64_mul(aW, aX)
	Fn50683(m, c, g, b+8)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < al {
		goto k
	}
	am = *I(p.Add(a, u(g)))
	an = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, am, an&2147483647)
	a = m.M
k:
	h = Fn9646(m, b+16, 1020516)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	aY = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 8)))
	ap = *I(p.Add(a, u(l1)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 24, 4)))
	aZ = m.T0[aq].(func(*base.Module, i) d)(m, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto d
	}
	*D(p.Add(a, v(u(b))+8)) = base.F64_mul(aY, aZ)
	Fn50683(m, c, h, b+8)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto d
	}
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < ax {
		goto l
	}
	ay = *I(p.Add(a, u(h)))
	az = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, ay, az&2147483647)
	a = m.M
l:
	k = Fn9646(m, b+16, 1018796)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn50683(m, c, k, l1+144)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto m
	}
	aG = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aG {
		goto n
	}
	aH = *I(p.Add(a, u(k)))
	aI = *I(p.Add(a, v(u(k))+8))
	Fn9018(m, aH, aI&2147483647)
	a = m.M
n:
	Fn29412(m, l0, c+12)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aN = Fn15197(m, c)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	m.G0 = b + 176
	return
a:
	aK = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aL = Fn15197(m, c)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	{
		m.ExcTag = u(aK)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
b:
	return
e:
	z = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	l = b + 16
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < A {
		goto o
	}
	B = *I(p.Add(a, u(l)))
	C = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, B, C&2147483647)
	a = m.M
o:
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(aP)
		m.ExcPending = 1
	}
	goto a
g:
	K = i(m.ExcTag)
	aQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < L {
		goto p
	}
	N = *I(p.Add(a, u(e)))
	O = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, N, O&2147483647)
	a = m.M
p:
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(aQ)
		m.ExcPending = 1
	}
	goto a
i:
	V = i(m.ExcTag)
	aR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < W {
		goto q
	}
	X = *I(p.Add(a, u(f)))
	Y = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, X, Y&2147483647)
	a = m.M
q:
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(aR)
		m.ExcPending = 1
	}
	goto a
c:
	ah = i(m.ExcTag)
	aS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < ai {
		goto r
	}
	aj = *I(p.Add(a, u(g)))
	ak = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, aj, ak&2147483647)
	a = m.M
r:
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(aS)
		m.ExcPending = 1
	}
	goto a
d:
	at = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	au = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < au {
		goto s
	}
	av = *I(p.Add(a, u(h)))
	aw = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, av, aw&2147483647)
	a = m.M
s:
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
	goto a
m:
	aC = i(m.ExcTag)
	aU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aD {
		goto t
	}
	aE = *I(p.Add(a, u(k)))
	aF = *I(p.Add(a, v(u(k))+8))
	Fn9018(m, aE, aF&2147483647)
	a = m.M
t:
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(aU)
		m.ExcPending = 1
	}
	goto a
}
func Fn50754(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, c, r, o, s, t, w, x, y, z, l, A, B, C, n i
	var E, F, G, e, H, J, K, L, N, O, P, Q, R, f, T, U i
	var V, W, X, Y, Z, aa, ab, g, ac, ad, ae, af, ag, ah, ai, aj i
	var ak, al, am, an, h, ao, ap, aq, ar, as, at, au, av, aw, ax, ay i
	var az, k, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN i
	var aO i
	var aP, aQ, aR, aS, aT, aU, aV j
	var aW, aX, aY, aZ d
	_, _, _, _ = s, x, aL, aN
	q = m.G0
	b = q - 176
	m.G0 = b
	c = Fn15194(m, b+28)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	o = c + 8
	s = Fn29411(m, o, 387495)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn50702(m, b+16, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn41845(m, o, b+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto e
	}
	n = b + 16
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < E {
		goto f
	}
	F = *I(p.Add(a, u(n)))
	G = *I(p.Add(a, v(u(n))+8))
	Fn9018(m, F, G&2147483647)
	a = m.M
f:
	e = Fn9646(m, b+16, 1020530)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn50683(m, c, e, l1+128)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto g
	}
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < P {
		goto h
	}
	Q = *I(p.Add(a, u(e)))
	R = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, Q, R&2147483647)
	a = m.M
h:
	f = Fn9646(m, b+16, 1020539)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn50683(m, c, f, l1+136)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto i
	}
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < Z {
		goto j
	}
	aa = *I(p.Add(a, u(f)))
	ab = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, aa, ab&2147483647)
	a = m.M
j:
	g = Fn9646(m, b+16, 1020523)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aW = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 152, 8)))
	ad = *I(p.Add(a, u(l1)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 24, 4)))
	aX = m.T0[ae].(func(*base.Module, i) d)(m, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.F64_mul(aW, aX)
	Fn50683(m, c, g, b+8)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < al {
		goto k
	}
	am = *I(p.Add(a, u(g)))
	an = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, am, an&2147483647)
	a = m.M
k:
	h = Fn9646(m, b+16, 1020516)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	aY = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 8)))
	ap = *I(p.Add(a, u(l1)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 24, 4)))
	aZ = m.T0[aq].(func(*base.Module, i) d)(m, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto d
	}
	*D(p.Add(a, v(u(b))+8)) = base.F64_mul(aY, aZ)
	Fn50683(m, c, h, b+8)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto d
	}
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < ax {
		goto l
	}
	ay = *I(p.Add(a, u(h)))
	az = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, ay, az&2147483647)
	a = m.M
l:
	k = Fn9646(m, b+16, 1020548)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn50683(m, c, k, l1+144)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto m
	}
	aG = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aG {
		goto n
	}
	aH = *I(p.Add(a, u(k)))
	aI = *I(p.Add(a, v(u(k))+8))
	Fn9018(m, aH, aI&2147483647)
	a = m.M
n:
	Fn29412(m, l0, c+12)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aN = Fn15197(m, c)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	m.G0 = b + 176
	return
a:
	aK = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aL = Fn15197(m, c)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	{
		m.ExcTag = u(aK)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
b:
	return
e:
	z = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	l = b + 16
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < A {
		goto o
	}
	B = *I(p.Add(a, u(l)))
	C = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, B, C&2147483647)
	a = m.M
o:
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(aP)
		m.ExcPending = 1
	}
	goto a
g:
	K = i(m.ExcTag)
	aQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < L {
		goto p
	}
	N = *I(p.Add(a, u(e)))
	O = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, N, O&2147483647)
	a = m.M
p:
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(aQ)
		m.ExcPending = 1
	}
	goto a
i:
	V = i(m.ExcTag)
	aR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < W {
		goto q
	}
	X = *I(p.Add(a, u(f)))
	Y = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, X, Y&2147483647)
	a = m.M
q:
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(aR)
		m.ExcPending = 1
	}
	goto a
c:
	ah = i(m.ExcTag)
	aS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < ai {
		goto r
	}
	aj = *I(p.Add(a, u(g)))
	ak = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, aj, ak&2147483647)
	a = m.M
r:
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(aS)
		m.ExcPending = 1
	}
	goto a
d:
	at = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	au = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < au {
		goto s
	}
	av = *I(p.Add(a, u(h)))
	aw = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, av, aw&2147483647)
	a = m.M
s:
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
	goto a
m:
	aC = i(m.ExcTag)
	aU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aD {
		goto t
	}
	aE = *I(p.Add(a, u(k)))
	aF = *I(p.Add(a, v(u(k))+8))
	Fn9018(m, aE, aF&2147483647)
	a = m.M
t:
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(aU)
		m.ExcPending = 1
	}
	goto a
}
func Fn50777(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, c, r, o, s, t, w, x, y, z, l, A, B, C, n i
	var E, F, G, e, H, J, K, L, N, O, P, Q, R, f, T, U i
	var V, W, X, Y, Z, aa, ab, g, ac, ad, ae, af, ag, ah, ai, aj i
	var ak, al, am, an, h, ao, ap, aq, ar, as, at, au, av, aw, ax, ay i
	var az, k, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN i
	var aO i
	var aP, aQ, aR, aS, aT, aU, aV j
	var aW, aX, aY, aZ d
	_, _, _, _ = s, x, aL, aN
	q = m.G0
	b = q - 176
	m.G0 = b
	c = Fn15194(m, b+28)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	o = c + 8
	s = Fn29411(m, o, 337387)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn50702(m, b+16, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn41845(m, o, b+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto e
	}
	n = b + 16
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < E {
		goto f
	}
	F = *I(p.Add(a, u(n)))
	G = *I(p.Add(a, v(u(n))+8))
	Fn9018(m, F, G&2147483647)
	a = m.M
f:
	e = Fn9646(m, b+16, 1020530)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn50683(m, c, e, l1+128)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto g
	}
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < P {
		goto h
	}
	Q = *I(p.Add(a, u(e)))
	R = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, Q, R&2147483647)
	a = m.M
h:
	f = Fn9646(m, b+16, 1020539)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn50683(m, c, f, l1+136)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto i
	}
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < Z {
		goto j
	}
	aa = *I(p.Add(a, u(f)))
	ab = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, aa, ab&2147483647)
	a = m.M
j:
	g = Fn9646(m, b+16, 1020523)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aW = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 168, 8)))
	ad = *I(p.Add(a, u(l1)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 24, 4)))
	aX = m.T0[ae].(func(*base.Module, i) d)(m, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.F64_mul(aW, aX)
	Fn50683(m, c, g, b+8)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < al {
		goto k
	}
	am = *I(p.Add(a, u(g)))
	an = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, am, an&2147483647)
	a = m.M
k:
	h = Fn9646(m, b+16, 1020516)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	aY = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 176, 8)))
	ap = *I(p.Add(a, u(l1)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 24, 4)))
	aZ = m.T0[aq].(func(*base.Module, i) d)(m, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto d
	}
	*D(p.Add(a, v(u(b))+8)) = base.F64_mul(aY, aZ)
	Fn50683(m, c, h, b+8)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto d
	}
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < ax {
		goto l
	}
	ay = *I(p.Add(a, u(h)))
	az = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, ay, az&2147483647)
	a = m.M
l:
	k = Fn9646(m, b+16, 1020548)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn50683(m, c, k, l1+160)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto m
	}
	aG = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aG {
		goto n
	}
	aH = *I(p.Add(a, u(k)))
	aI = *I(p.Add(a, v(u(k))+8))
	Fn9018(m, aH, aI&2147483647)
	a = m.M
n:
	Fn29412(m, l0, c+12)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aN = Fn15197(m, c)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	m.G0 = b + 176
	return
a:
	aK = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aL = Fn15197(m, c)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	{
		m.ExcTag = u(aK)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
b:
	return
e:
	z = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	l = b + 16
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < A {
		goto o
	}
	B = *I(p.Add(a, u(l)))
	C = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, B, C&2147483647)
	a = m.M
o:
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(aP)
		m.ExcPending = 1
	}
	goto a
g:
	K = i(m.ExcTag)
	aQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < L {
		goto p
	}
	N = *I(p.Add(a, u(e)))
	O = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, N, O&2147483647)
	a = m.M
p:
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(aQ)
		m.ExcPending = 1
	}
	goto a
i:
	V = i(m.ExcTag)
	aR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < W {
		goto q
	}
	X = *I(p.Add(a, u(f)))
	Y = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, X, Y&2147483647)
	a = m.M
q:
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(aR)
		m.ExcPending = 1
	}
	goto a
c:
	ah = i(m.ExcTag)
	aS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < ai {
		goto r
	}
	aj = *I(p.Add(a, u(g)))
	ak = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, aj, ak&2147483647)
	a = m.M
r:
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(aS)
		m.ExcPending = 1
	}
	goto a
d:
	at = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	au = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < au {
		goto s
	}
	av = *I(p.Add(a, u(h)))
	aw = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, av, aw&2147483647)
	a = m.M
s:
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
	goto a
m:
	aC = i(m.ExcTag)
	aU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aD {
		goto t
	}
	aE = *I(p.Add(a, u(k)))
	aF = *I(p.Add(a, v(u(k))+8))
	Fn9018(m, aE, aF&2147483647)
	a = m.M
t:
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(aU)
		m.ExcPending = 1
	}
	goto a
}
func Fn52988(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, d, H, J, o, K, L, g, N, q, r, c, O, s, h, k i
	var t, P, Q, w, R, T, l, V, W, X, x, Y, Z, aa, ab, y i
	var f, ac, z, A, ad, ae, B, af, ag, b, ah, ai, aj, ak, al, am i
	var C, e, an, ao, ap, aq, ar, as, at, au, av, D, aw, ax, n, ay i
	var az, aA, E, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN i
	var aO, aP, F i
	var aQ, aR j
	_ = ac
	G = m.G0
	d = G - 16
	m.G0 = d
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H+-148)), 0, 4)))
	o = l0 + J
	K = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 112, 4)))
	g = m.T0[L].(func(*base.Module, i) i)(m, o)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if q == r {
		goto b
	}
	c = q
c:
	O = 0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = h + 32
	if h != 0 {
		goto d
	}
	t = O
e:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P+-48)), 0, 4)))
	w = t + Q
	R = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 20, 4)))
	l = m.T0[T].(func(*base.Module, i) i)(m, w)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if X < 0 {
		goto f
	}
	x = l
g:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 112, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 32, 4)))
	aa = m.T0[Z].(func(*base.Module, i, i, i) i)(m, s, x, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto h
	}
	y = c + 4
	f = *I(p.Add(a, v(u(g))+4))
	ac = base.B2i32(c == f)
	if c == f {
		goto i
	}
	z = y
j:
	if c == f {
		goto k
	}
	A = y
l:
	if A != r {
		c = z
		goto c
	}
b:
	ad = *I(p.Add(a, u(l0)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad+-148)), 0, 4)))
	B = l0 + ae
	af = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 104, 4)))
	b = m.T0[ag].(func(*base.Module, i) i)(m, B)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 260, 4)))
	m.T0[aj].(func(*base.Module, i, i))(m, b, 2)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *I(p.Add(a, u(b)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al+-48)), 0, 4)))
	C = b + am
	e = Fn11138(m, d+4, l1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 24, 4)))
	m.T0[ap].(func(*base.Module, i, i))(m, C, e)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto m
	}
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aC {
		goto n
	}
	aD = *I(p.Add(a, u(e)))
	Fn9058(m, aD)
	a = m.M
n:
	aE = *I(p.Add(a, u(b)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 64, 4)))
	m.T0[aF].(func(*base.Module, i, i))(m, b, l3)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *I(p.Add(a, u(b)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 72, 4)))
	m.T0[aI].(func(*base.Module, i, i))(m, b, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *I(p.Add(a, u(b)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 108, 4)))
	m.T0[aL].(func(*base.Module, i, i))(m, b, l2)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aR = j(*U(p.Add(a, base.MemoryEA(m, 0, 15060140, 4))))
	aN = *I(p.Add(a, u(b)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 48, 4)))
	m.T0[aO].(func(*base.Module, i, j))(m, b, aR)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	F = b
o:
	m.G0 = d + 16
	return F
h:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au+-48)), 0, 4)))
	D = k + av
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 20, 4)))
	n = m.T0[ax].(func(*base.Module, i) i)(m, D)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aA = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if aA < 0 {
		goto p
	}
	E = n
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = E
	Fn52178(m, 1166, 0, d)
	a = m.M
	aB = m.ExcPending
	if aB == 0 {
		F = 0
		goto o
	}
a:
	return 0
d:
	t = k
	goto e
f:
	x = W
	goto g
i:
	z = c
	goto j
k:
	A = f
	goto l
m:
	ar = i(m.ExcTag)
	aQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	as = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < as {
		goto r
	}
	at = *I(p.Add(a, u(e)))
	Fn9058(m, at)
	a = m.M
r:
	{
		m.ExcTag = u(ar)
		m.ExcVals[0] = v(aQ)
		m.ExcPending = 1
	}
	goto a
p:
	E = az
	goto q
}
func Fn53328(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ar, as, c, at, l, E, F, G, e, K, au, L, av, N, aw, d i
	var O, ax, P, Q, R, S, ay, T, x, U, az, f, aA, V, W, X i
	var Y, aB, y, aC, Z, g, n, aa, ab, ac, ad, ae, af, aD, aE, aF i
	var z, ag, ah, ai, aj, A, ak, al, o, am, an, ao, ap, C, q, r i
	var s, t, aq, aG, aH, w, aI, D, aJ i
	var aK j
	ar = 0
	as = m.G0
	c = as - 32
	m.G0 = c
	at = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u((ar-at)&l0)), 34, 4)))
	E = 24
	F = 65280
	G = 8
	e = l<<(uint(E)%32) | l&F<<(uint(G)%32) | (i(u(l)>>(uint(G)%32))&F | i(u(l)>>(uint(E)%32)))
	K = Fn53374(m, e)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 3763
	*I(p.Add(a, v(u(c))+24)) = 509650
	aK = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, u(c))) = aK
	L = K + 128
	Fn58611(m, L, 0, c)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	N = Fn53755(m, l2, 8)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = L
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4))) = 128
	d = c + 24
	O = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 112, 4)))
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+30)), 0, 1))))
	P = i(u(O)>>6) & 15
	if P != 0 {
		goto e
	}
	Q = 16384
f:
	R = Q & 130560
	S = ax<<16&-131072 | R
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	T = i(u(O)>>1) & 15
	if T != 0 {
		goto g
	}
	x = S & 16645632
	U = R
h:
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 2))) = h(x)
	az = i(u(x) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+30)), 0, 1))) = b(az)
	*I(p.Add(a, u(d))) = U | ay&-131072
	f = Fn53296(m, l0, e, d, l2, c+20)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	V = *I(p.Add(a, v(u(c))+20))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 184, 4)))
	X = i(*H(p.Add(a, base.MemoryEA(m, v(u(W)), 24, 2))))
	Y = 8
	if (X<<(uint(Y)%32)|i(u(X)>>(uint(Y)%32)))&65535 == 3 {
		goto i
	}
	Fn53495(m, V, W, 3, l2)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
i:
	y = Fn53325(m, f, e, d, l2)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if y == 0 {
		goto j
	}
	Z = 0
	g = *I(p.Add(a, k[72]))
	n = *I(p.Add(a, base.MemoryEA(m, v(u((Z-g)&y)), 4, 4)))
	aa = 24
	ab = 65280
	ac = 8
	if u(g) < 32769 {
		goto k
	}
	ad = 4194304
l:
	if u(g) < 16385 {
		goto m
	}
	ae = ad
n:
	af = base.I32_div_u_s(ae, g)
	aD = base.I32_div_u_s((g+-1)&y+-150, i(u(af<<1+7)>>3)+24)
	Fn53326(m, f, e, d, n<<(uint(aa)%32)|n&ab<<(uint(ac)%32)|(i(u(n)>>(uint(ac)%32))&ab|i(u(n)>>(uint(aa)%32)))+aD*af, l1, l2)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	D = Z
b:
	m.G0 = c + 32
	return D
a:
	return 0
e:
	Q = i(512) << (uint(P) % 32)
	goto f
g:
	x = S | 131072
	U = i(512) << (uint(T) % 32) & 130048
	goto h
o:
	Fn58989(m, 0, 509650, 3787)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aF = 0
	z = *I(p.Add(a, k[72]))
	if u(z) < 32769 {
		goto p
	}
	ag = 4194304
q:
	if u(z) < 16385 {
		goto r
	}
	ah = ag
s:
	ai = base.I32_div_u_s(ah, z)
	if u(ai) < 2 {
		goto c
	}
	aj = i(u(ai) >> 1)
	A = aF
t:
	ak = -1
	al = aj + (A ^ ak)
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f+64+al<<2)), 0, 4)))
	am = 24
	an = 65280
	ao = 8
	if o<<(uint(am)%32)|o&an<<(uint(ao)%32)|(i(u(o)>>(uint(ao)%32))&an|i(u(o)>>(uint(am)%32))) != ak {
		goto u
	}
	ap = A + 1
	if u(aj) <= u(ap) {
		goto c
	}
	A = ap
	goto t
k:
	ad = 2097152
	goto l
m:
	ae = 1048576
	goto n
d:
	if C == -1 {
		goto o
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f+C<<2)), 64, 4)))
	r = 24
	s = 65280
	t = 8
	aq = q<<(uint(r)%32) | q&s<<(uint(t)%32) | (i(u(q)>>(uint(t)%32))&s | i(u(q)>>(uint(r)%32)))
	aG = 0
	aH = *I(p.Add(a, k[72]))
	w = *I(p.Add(a, base.MemoryEA(m, v(u((aG-aH)&l0)), 4, 4)))
	if aq == w<<(uint(r)%32)|w&s<<(uint(t)%32)|(i(u(w)>>(uint(t)%32))&s|i(u(w)>>(uint(r)%32))) {
		D = 1
		goto b
	}
	*I(p.Add(a, v(u(c))+16)) = aq
	*I(p.Add(a, v(u(c))+12)) = e
	Fn53321(m, f, c+12, d, l1, l2)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	D = 0
	goto b
c:
	C = -1
	goto d
p:
	ag = 2097152
	goto q
r:
	ah = 1048576
	goto s
u:
	C = al
	goto d
}
func Fn53732(m *base.Module, l0 int32) {
	a := m.M
	var K, L, b, N, O, e, l, P, Q, R, q, S, T, c, V, g i
	var W, r, X, s, Y, t, Z, aa, ab, ac, ad, ae, w, af, ag, ah i
	var ai, aj, ak, al, am, an, ao, ap, aq, ar i
	var x, as, at, au, n, y, f, d, h, z, A, B, C, D, E, F j
	var o, av, aw, G, H, ax, ay j
	_, _, _, _, _ = K, ai, al, ap, aq
	K = 0
	L = m.G0
	b = L - 48
	m.G0 = b
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	N = *I(p.Add(a, base.MemoryEA(m, 0, 18406540, 4)))
	as = j(*U(p.Add(a, u(l0))))
	O = *I(p.Add(a, v(u(l0))+4))
	at = j(*U(p.Add(a, base.MemoryEA(m, 0, 18514296, 4))))
	au = base.I64_rem_u_s(as*1048577+base.I64_extend_i32_u(i(u(O)>>6))^1653893711, at)
	e = N + base.I32_wrap_i64(au)*9120
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 252, 4)))
	Fn52871(m, b+24, l+16, b+47)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	n = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
	y = 0
	f = 4294967295
	d = 32
	h = x&f*1048577 + j(v(x)>>(uint(d)%64)) ^ 1653893711
	z = j(v(h) >> (uint(d) % 64))
	A = j(v(n) >> (uint(d) % 64))
	B = h & f
	C = n & f
	D = B * C
	E = j(v(D)>>(uint(d)%64)) + B*A
	F = E&f + z*C
	*J(p.Add(a, v(u(b))+8)) = y*n + y*h + z*A + j(v(E)>>(uint(d)%64)) + j(v(F)>>(uint(d)%64))
	*J(p.Add(a, u(b))) = F<<(uint(d)%64) | D&f
	o = *J(p.Add(a, v(u(b))+24))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 48, 4)))
	R = *I(p.Add(a, v(u(l))+44))
	*I(p.Add(a, v(u(b))+28)) = 3145
	*I(p.Add(a, v(u(b))+24)) = 513838
	av = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+16)) = av
	aw = *J(p.Add(a, v(u(b))+8))
	G = h - o*aw
	if v(G) < v(o) {
		goto d
	}
	H = o
e:
	q = Q + (R+-1)&base.I32_wrap_i64(G-H)*72
	Fn58611(m, q, 0, b+16)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *I(p.Add(a, v(u(e))+252))
	ax = j(*U(p.Add(a, u(l0))))
	ay = j(*U(p.Add(a, v(u(l0))+4)))
	c = Fn53733(m, q, T, ax*1048577+ay^1653893711)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = Fn53734(m, e, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	r = 1
	X = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, g, i(16), 4))), base.Ui32(r)))
	if X != r {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 9112, 4)))
	if u(g) < u(s) {
		goto b
	}
	Y = *I(p.Add(a, k[73]))
	t = 112
	if u(s+Y*t+t) <= u(g) {
		goto b
	}
	Fn53735(m, e, g)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
b:
	aa = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if aa != 0 {
		goto f
	}
	ab = 0
	base.AtomicStore32_8(m, c, i(5), ab)
f:
	ac = 0
	ad = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if ad == ac {
		goto g
	}
	ae = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if ae != -268435456 {
		goto h
	}
g:
	w = 536870912
	af = 0
	ag = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(w)))
	if ag+w <= af {
		goto i
	}
	ah = base.AtomicLoad32_8u(m, c, i(4))
	if ah != 1 {
		goto c
	}
	ai = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, c, i(4), 1)), 255, base.Ui32(i(1)), base.Ui32(i(0))))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	Fn57688(m, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = 0
	am = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[74])) = am + 1
c:
	m.G0 = b + 48
	return
a:
	return
d:
	H = 0
	goto e
i:
	Fn58989(m, 0, 500378, 399)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	an = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if an == -536870912 {
		goto j
	}
	ao = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if ao != -805306368 {
		goto k
	}
j:
	ap = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(i(536870912))))
	goto c
k:
	aq = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(i(1))))
	goto c
}
func Fn54151(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, d, H, J, o, K, L, g, N, q, r, c, O, s, h, k i
	var t, P, Q, w, R, T, l, V, W, X, x, Y, Z, aa, ab, y i
	var f, ac, z, A, ad, ae, B, af, ag, b, ah, ai, aj, ak, al, am i
	var C, e, an, ao, ap, aq, ar, as, at, au, av, D, aw, ax, n, ay i
	var az, aA, E, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN i
	var aO, aP, F i
	var aQ, aR j
	_ = ac
	G = m.G0
	d = G - 16
	m.G0 = d
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H+-148)), 0, 4)))
	o = l0 + J
	K = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 112, 4)))
	g = m.T0[L].(func(*base.Module, i) i)(m, o)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if q == r {
		goto b
	}
	c = q
c:
	O = 0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = h + 32
	if h != 0 {
		goto d
	}
	t = O
e:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P+-48)), 0, 4)))
	w = t + Q
	R = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 20, 4)))
	l = m.T0[T].(func(*base.Module, i) i)(m, w)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if X < 0 {
		goto f
	}
	x = l
g:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 112, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 32, 4)))
	aa = m.T0[Z].(func(*base.Module, i, i, i) i)(m, s, x, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto h
	}
	y = c + 4
	f = *I(p.Add(a, v(u(g))+4))
	ac = base.B2i32(c == f)
	if c == f {
		goto i
	}
	z = y
j:
	if c == f {
		goto k
	}
	A = y
l:
	if A != r {
		c = z
		goto c
	}
b:
	ad = *I(p.Add(a, u(l0)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad+-148)), 0, 4)))
	B = l0 + ae
	af = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 104, 4)))
	b = m.T0[ag].(func(*base.Module, i) i)(m, B)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 260, 4)))
	m.T0[aj].(func(*base.Module, i, i))(m, b, 2)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *I(p.Add(a, u(b)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al+-48)), 0, 4)))
	C = b + am
	e = Fn11138(m, d+4, l1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 24, 4)))
	m.T0[ap].(func(*base.Module, i, i))(m, C, e)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto m
	}
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aC {
		goto n
	}
	aD = *I(p.Add(a, u(e)))
	Fn9058(m, aD)
	a = m.M
n:
	aE = *I(p.Add(a, u(b)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 64, 4)))
	m.T0[aF].(func(*base.Module, i, i))(m, b, l3)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *I(p.Add(a, u(b)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 72, 4)))
	m.T0[aI].(func(*base.Module, i, i))(m, b, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *I(p.Add(a, u(b)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 108, 4)))
	m.T0[aL].(func(*base.Module, i, i))(m, b, l2)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aR = j(*U(p.Add(a, base.MemoryEA(m, 0, 15060140, 4))))
	aN = *I(p.Add(a, u(b)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 48, 4)))
	m.T0[aO].(func(*base.Module, i, j))(m, b, aR)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	F = b
o:
	m.G0 = d + 16
	return F
h:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au+-48)), 0, 4)))
	D = k + av
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 20, 4)))
	n = m.T0[ax].(func(*base.Module, i) i)(m, D)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aA = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if aA < 0 {
		goto p
	}
	E = n
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = E
	Fn52178(m, 1166, 0, d)
	a = m.M
	aB = m.ExcPending
	if aB == 0 {
		F = 0
		goto o
	}
a:
	return 0
d:
	t = k
	goto e
f:
	x = W
	goto g
i:
	z = c
	goto j
k:
	A = f
	goto l
m:
	ar = i(m.ExcTag)
	aQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	as = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < as {
		goto r
	}
	at = *I(p.Add(a, u(e)))
	Fn9058(m, at)
	a = m.M
r:
	{
		m.ExcTag = u(ar)
		m.ExcVals[0] = v(aQ)
		m.ExcPending = 1
	}
	goto a
p:
	E = az
	goto q
}
func Fn54350(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, t, g, h, l, n, c, d, w, o, q, r, e, x, y, z i
	var A, B, C, D, E, F, G, H, J, K, f, L, N, O, P, Q i
	var R, S, T, W, X, Y, Z, s, aa, ab, ac, ad, ae, af, ag, ah i
	var ai, aj, ak, al, am, an, ao i
	var ap, aq, ar j
	_, _, _, _, _, _, _, _, _, _, _ = B, F, H, O, R, T, ac, af, aj, ak, al
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 520, 4)))
	g = t & -16777217
	if u(l1) < u(g) {
		q = b
		r = l1
		goto c
	}
	h = b
	l = l1
	n = g
d:
	c = l - n
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 516, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 520, 4)))
	o = w & -16777217
	if u(o) <= u(c) {
		h = d
		l = c
		n = o
		goto d
	}
	q = d
	r = c
c:
	e = q + r
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if x != l2 {
		goto e
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	switch y + -1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	case 3:
		goto h
	}
a:
	al = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l2, i(16), 4))), base.Ui32(i(1))))
	*I(p.Add(a, u(e))) = 0
	return
i:
	Fn58989(m, 0, 500378, 399)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn58989(m, 0, 500378, 444)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn58989(m, 317981, 500875, 140)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l2, i(112), 4)))))
	if W != 0 {
		goto k
	}
	X = 0
	base.AtomicStore32_8(m, l2, i(117), X)
k:
	Y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l2, i(112), 4)))))
	if Y == 0 {
		goto l
	}
	Z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l2, i(112), 4)))))
	if Z != -268435456 {
		goto m
	}
l:
	s = 536870912
	aa = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l2, i(112), 4))), base.Ui32(s)))
	if aa+s <= 0 {
		goto i
	}
	ab = base.AtomicLoad32_8u(m, l2, i(116))
	if ab != 1 {
		goto a
	}
	ac = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, l2, i(116), 1)), 255, base.Ui32(i(1)), base.Ui32(i(0))))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 136, 4)))
	Fn57688(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	af = 0
	ag = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[74])) = ag + 1
	goto a
h:
	H = 120
	ap = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l2, i(120), 8)))))
	aq = ap + -1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l2, i(120), 8))), v(aq))
	ar = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l2, i(120), 8)))))
	if ar != 0 {
		goto a
	}
	J = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l2, i(112), 4)))))
	if J < 1 {
		goto n
	}
	K = 0
	base.AtomicStore32_8(m, l2, i(117), K)
	f = 268435456
	L = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l2, i(112), 4))), base.Ui32(f)))
	if L+f <= f {
		goto j
	}
	N = base.AtomicLoad32_8u(m, l2, i(116))
	if N != 1 {
		goto a
	}
	O = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, l2, i(116), 1)), 255, base.Ui32(i(1)), base.Ui32(i(0))))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 136, 4)))
	Fn57688(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	R = 0
	S = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[74])) = S + 1
	goto a
f:
	z = m.G1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z+376)), 0, 4)))
	B = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, l2, i(132), 4))), base.Ui32(A)))
	C = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l2, i(112), 4))), base.Ui32(i(1))))
	if C|268435456 != -1 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 140, 4)))
	Fn57688(m, D)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		F = 0
		G = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
		*I(p.Add(a, k[74])) = G + 1
		goto a
	}
b:
	return
n:
	T = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l2, i(112), 4))), base.Ui32(i(268435456))))
	goto a
m:
	ah = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l2, i(112), 4)))))
	if ah == -536870912 {
		goto o
	}
	ai = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l2, i(112), 4)))))
	if ai != -805306368 {
		goto p
	}
o:
	aj = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l2, i(112), 4))), base.Ui32(i(536870912))))
	goto a
p:
	ak = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l2, i(112), 4))), base.Ui32(i(1))))
	goto a
}
func Fn54909(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, W, c, t, w, X, Y, x, Z, y, z, aa, ab, ac, ad, n i
	var ae, A, o, C, af, D, E, F, G, ag, K, r, L, ah, d, s i
	var g, N, O, ai, aj, ak, P, Q, al, am, an, ao, R, ap, aq, ar i
	var l, as, S, q, at, au, T, av, aw, ax, ay, az, aA, aB, aC, aD i
	var k, e, aE, aF, aG, aH, aI, aJ, aK j
	_, _, _, _, _, _, _, _, _, _, _ = X, aa, ai, al, aA, aC, aE, aF, aG, aH, aI
	f = 0
	W = m.G0
	c = W - 1168
	m.G0 = c
	t = c + 32
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = f
	w = c + 44
	*I(p.Add(a, u(t))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 564, 4))) = f
	*J(p.Add(a, v(u(c))+556)) = k
	*I(p.Add(a, v(u(c))+28)) = w
	X = 36
	Y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(36), 4)))))
	x = 1
	Z = Y + x
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(36), 4))), u(Z))
	y = c + 576
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c+584)), 0, 4))) = f
	z = c + 588
	*I(p.Add(a, u(y))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 568, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1108, 4))) = f
	*J(p.Add(a, v(u(c))+1100)) = k
	*I(p.Add(a, v(u(c))+572)) = z
	aa = 580
	ab = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(580), 4)))))
	ac = ab + x
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(580), 4))), u(ac))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1116, 4))) = f
	*B(p.Add(a, v(u(c))+1114)) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1128, 4))) = f
	ad = *I(p.Add(a, base.MemoryEA(m, 0, 18405920, 4)))
	n = Fn53429(m, ad, l0, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if n == 0 {
		goto e
	}
	A = 16
	o = c + A
	C = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 112, 4)))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+22)), 0, 1))))
	D = i(u(C)>>6) & 15
	if D != 0 {
		goto f
	}
	E = 16384
g:
	F = E & 130560
	G = af<<(uint(A)%32)&-131072 | F
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	K = i(u(C)>>1) & 15
	if K != 0 {
		goto h
	}
	r = G & 16645632
	L = F
i:
	*H(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 2))) = h(r)
	ah = i(u(r) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+22)), 0, 1))) = b(ah)
	*I(p.Add(a, u(o))) = L | ag&-131072
	d = c + 24
	s = 1
	g = 0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = e
	N = c + 576
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(s)
	*I(p.Add(a, v(u(d))+1084)) = g
	*J(p.Add(a, v(u(d))+1076)) = e
	O = c + 588
	*I(p.Add(a, v(u(d))+548)) = O
	*I(p.Add(a, base.MemoryEA(m, v(u(c+584)), 0, 4))) = g
	*I(p.Add(a, u(N))) = O
	ai = 556
	aj = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	ak = aj + s
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(ak))
	*J(p.Add(a, u(d))) = e
	P = c + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = e
	*I(p.Add(a, v(u(d))+540)) = g
	*J(p.Add(a, v(u(d))+532)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = g
	Q = c + 44
	*I(p.Add(a, v(u(d))+4)) = Q
	*I(p.Add(a, u(P))) = Q
	al = 12
	am = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	an = am + s
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(an))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = e
	*H(p.Add(a, v(u(d))+1088)) = h(g)
	*B(p.Add(a, v(u(d))+1090)) = b(g)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	if u(l0+51200015) < 399999 {
		goto j
	}
	ao = *I(p.Add(a, base.MemoryEA(m, 0, 18408332, 4)))
	if l0 != ao {
		goto c
	}
j:
	R = *I(p.Add(a, v(u(c))+1124))
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(R<<2)), 14862258, 1))))
	if ap != 1 {
		goto k
	}
	*I(p.Add(a, v(u(c))+1124)) = 2
k:
	if R != 2 {
		goto c
	}
	aq = i(*B(p.Add(a, v(u(c))+1114)))
	if aq != 1 {
		goto l
	}
	ar = *I(p.Add(a, v(u(c))+1116))
	l = ar<<6&8128 + 18416584
	as = *I(p.Add(a, base.MemoryEA(m, 18416520, 8200, 4)))
	switch as + -1 {
	case 0, 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto p
	default:
	}
	aE = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, l, i(0), 8))), base.Ui64(j(1))))
b:
	S = 0
	*I(p.Add(a, v(u(c))+1116)) = S
	*B(p.Add(a, v(u(c))+1114)) = b(S)
l:
	*I(p.Add(a, v(u(c))+1124)) = 2
c:
	q = 0
	*I(p.Add(a, v(u(c))+12)) = q
	*I(p.Add(a, v(u(c))+8)) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1164, 4))) = 1310
	*I(p.Add(a, v(u(c))+1160)) = 516190
	aJ = *J(p.Add(a, v(u(c))+1160))
	*J(p.Add(a, u(c))) = aJ
	at = Fn53750(m, c+8, o, 4, q, q, c, c+24, q)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 184, 4)))
	Fn57541(m, T+8, 80413, 4, c+24)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if l1 != 0 {
		goto q
	}
	Fn57541(m, T+12, 1, 4, c+24)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
q:
	Fn57561(m, c+24)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn53430(m, n)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
e:
	aC = Fn53157(m, c+24)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto d
	}
	m.G0 = c + 1168
	return base.B2i32(n == 0)
a:
	az = i(m.ExcTag)
	aK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aA = Fn53157(m, c+24)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto d
	}
	{
		m.ExcTag = u(az)
		m.ExcVals[0] = v(aK)
		m.ExcPending = 1
	}
d:
	return 0
f:
	E = i(512) << (uint(D) % 32)
	goto g
h:
	r = G | 131072
	L = i(512) << (uint(K) % 32) & 130048
	goto i
p:
	aI = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, l, i(0), 8))), base.Ui64(j(1))))
	goto b
o:
	aH = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, l, i(0), 8))), base.Ui64(j(1))))
	goto b
n:
	aG = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, l, i(0), 8))), base.Ui64(j(1))))
	goto b
m:
	aF = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, l, i(0), 8))), base.Ui64(j(1))))
	goto b
}
func Fn55526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var G, P, H, Q, R, K, S, T, L, N, O, l, n, g, h, k i
	var o, q, V, r, b, c, d, W, s, X, t, Y, w, Z, x, aa i
	var y, ab, ac i
	var ad, e, z, A, B, C, D, E, F, f j
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = G
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if P != 0 {
		l = P
		goto b
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 40, 4)))
	R = (G + 7) & -8
	ad = j(*U(p.Add(a, v(u(H))+28)))
	if v(base.I64_extend_i32_u(Q)+base.I64_extend_i32_u(R)) <= v(ad) {
		L = H
		N = Q
		goto a
	}
	K = Fn59052(m, l3, G)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	if K != 0 {
		goto d
	}
	O = 0
e:
	*I(p.Add(a, u(l1))) = O
	l = O
b:
	n = *I(p.Add(a, u(l0)))
	g = 24
	h = 65280
	k = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = n<<(uint(g)%32) | n&h<<(uint(k)%32) | (i(u(n)>>(uint(k)%32))&h | i(u(n)>>(uint(g)%32)))
	o = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4))) = o<<(uint(g)%32) | o&h<<(uint(k)%32) | (i(u(o)>>(uint(k)%32))&h | i(u(o)>>(uint(g)%32)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4))) = q<<(uint(g)%32) | q&h<<(uint(k)%32) | (i(u(q)>>(uint(k)%32))&h | i(u(q)>>(uint(g)%32)))
	V = *I(p.Add(a, u(l1)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = 24
	c = 65280
	d = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 12, 4))) = r<<(uint(b)%32) | r&c<<(uint(d)%32) | (i(u(r)>>(uint(d)%32))&c | i(u(r)>>(uint(b)%32)))
	W = *I(p.Add(a, u(l1)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 4))) = s<<(uint(b)%32) | s&c<<(uint(d)%32) | (i(u(s)>>(uint(d)%32))&c | i(u(s)>>(uint(b)%32)))
	X = *I(p.Add(a, u(l1)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 20, 4))) = t<<(uint(b)%32) | t&c<<(uint(d)%32) | (i(u(t)>>(uint(d)%32))&c | i(u(t)>>(uint(b)%32)))
	Y = *I(p.Add(a, u(l1)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 24, 4))) = w<<(uint(b)%32) | w&c<<(uint(d)%32) | (i(u(w)>>(uint(d)%32))&c | i(u(w)>>(uint(b)%32)))
	Z = *I(p.Add(a, u(l1)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 28, 4))) = x<<(uint(b)%32) | x&c<<(uint(d)%32) | (i(u(x)>>(uint(d)%32))&c | i(u(x)>>(uint(b)%32)))
	aa = *I(p.Add(a, u(l1)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 32, 4))) = y<<(uint(b)%32) | y&c<<(uint(d)%32) | (i(u(y)>>(uint(d)%32))&c | i(u(y)>>(uint(b)%32)))
	ab = *I(p.Add(a, u(l1)))
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	z = 56
	A = 65280
	B = 40
	C = 16711680
	D = 24
	E = 4278190080
	F = 8
	*J(p.Add(a, base.MemoryEA(m, v(u(ab)), 36, 8))) = e<<(uint(z)%64) | e&A<<(uint(B)%64) | (e&C<<(uint(D)%64) | e&E<<(uint(F)%64)) | (j(v(e)>>(uint(F)%64))&E | j(v(e)>>(uint(D)%64))&C | (j(v(e)>>(uint(B)%64))&A | j(v(e)>>(uint(z)%64))))
	ac = *I(p.Add(a, u(l1)))
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ac)), 44, 8))) = f<<(uint(z)%64) | f&A<<(uint(B)%64) | (f&C<<(uint(D)%64) | f&E<<(uint(F)%64)) | (j(v(f)>>(uint(F)%64))&E | j(v(f)>>(uint(D)%64))&C | (j(v(f)>>(uint(B)%64))&A | j(v(f)>>(uint(z)%64))))
	return
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 40, 4))) = N + R
	O = L + N
	goto e
d:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 40, 4)))
	L = K
	N = T
	goto a
c:
	return
}
func Fn55634(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, c, w, x, y, z, A, C, D, k, e, d, E, F, G, l i
	var H, o, n, K, L, N, O, g, P, q, Q, r, h, R, T, U i
	var V, W, X, f, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj i
	var s, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw i
	var ax, ay j
	_, _, _, _ = x, P, ae, ag
	t = m.G0
	c = t - 48
	m.G0 = c
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	x = Fn7951(m, l1, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+4))
	switch z + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
b:
	m.G0 = c + 48
	return
a:
	return
g:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	aj = *I(p.Add(a, u(h)))
	*J(p.Add(a, u(h))) = 0
	s = h + 8
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	*I(p.Add(a, u(s))) = 0
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if -1 < al {
		goto h
	}
	am = *I(p.Add(a, u(l1)))
	an = *I(p.Add(a, v(u(l1))+8))
	Fn9018(m, am, an&2147483647)
	a = m.M
h:
	*I(p.Add(a, v(u(l1))+8)) = ak
	*I(p.Add(a, v(u(l1))+4)) = ai
	*I(p.Add(a, u(l1))) = aj
	ao = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < ao {
		goto i
	}
	ap = *I(p.Add(a, u(d)))
	aq = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, ap, aq&2147483647)
	a = m.M
i:
	ar = i(*S(p.Add(a, v(u(c))+43)))
	if -1 < ar {
		goto j
	}
	as = *I(p.Add(a, v(u(c))+32))
	at = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, as, at&2147483647)
	a = m.M
j:
	au = i(*S(p.Add(a, v(u(c))+31)))
	if -1 < au {
		goto b
	}
	av = *I(p.Add(a, v(u(c))+20))
	aw = *I(p.Add(a, v(u(c))+28))
	Fn9018(m, av, aw&2147483647)
	a = m.M
	goto b
f:
	ag = Fn7953(m, l1, 11164084, 11)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
e:
	A = *I(p.Add(a, v(u(l0))+56))
	if A != -16 {
		goto k
	}
	Fn53522(m, c+20, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))))
	if k < 0 {
		goto l
	}
	e = k
m:
	d = Fn14961(m, c+8, e+7, c+47)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if G < 0 {
		goto n
	}
	l = d
o:
	if e == 0 {
		goto d
	}
	if e == 0 {
		goto d
	}
	H = *I(p.Add(a, v(u(c))+20))
	if k < 0 {
		goto p
	}
	o = c + 20
q:
	base.MemoryCopy(m, l, o, e)
d:
	n = l + e
	K = 0
	L = *I(p.Add(a, base.MemoryEA(m, 0, 11164076, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = L
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 7, 1))) = b(K)
	N = *I(p.Add(a, base.MemoryEA(m, 0, 11164079, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n+3)), 0, 4))) = N
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	P = base.B2i32(g < 0)
	if g < 0 {
		goto r
	}
	q = c + 32
s:
	Q = *I(p.Add(a, v(u(c))+36))
	if g < 0 {
		goto t
	}
	r = g
u:
	h = Fn7953(m, d, q, r)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto v
	}
	goto g
k:
	ae = Fn7953(m, l1, 11164076, 7)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
c:
	X = i(m.ExcTag)
	ay = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	f = c + 20
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 23, 1))))
	if -1 < Y {
		goto w
	}
	Z = *I(p.Add(a, v(u(f))+12))
	aa = *I(p.Add(a, v(u(f))+20))
	Fn9018(m, Z, aa&2147483647)
	a = m.M
w:
	ab = i(*S(p.Add(a, v(u(f))+11)))
	if -1 < ab {
		goto x
	}
	ac = *I(p.Add(a, u(f)))
	ad = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, ac, ad&2147483647)
	a = m.M
x:
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(ay)
		m.ExcPending = 1
	}
	goto a
l:
	e = D
	goto m
n:
	l = F
	goto o
p:
	o = H
	goto q
v:
	T = i(m.ExcTag)
	ax = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < U {
		goto y
	}
	V = *I(p.Add(a, u(d)))
	W = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, V, W&2147483647)
	a = m.M
y:
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(ax)
		m.ExcPending = 1
	}
	goto c
r:
	q = O
	goto s
t:
	r = Q
	goto u
}
func Fn55775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var r, c, s, t, w, x, y, z, b, A, k, B, C, l, D, E i
	var n, F, G, H, K, L, N, O, o, P, Q, R, d, S, e, T i
	var f, U, V, W, X, Y, Z, aa, g, ab, ac, ad, ae, af, ag, ah i
	var ai, q, aj, ak, al, am, an, ao, ap, aq, ar, h i
	var as, at j
	_, _, _, _, _, _, _, _, _ = U, X, Z, ac, af, ah, al, ao, aq
	r = m.G0
	c = r - 960
	m.G0 = c
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	t = Fn9471(m, s, 752205)
	a = m.M
	if t != 0 {
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if w&65472 == 64 {
		h = 10
		goto c
	}
d:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 20, 4)))
	Fn53983(m, y, c+752, 193, c+160, 584)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	b = Fn57816(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = c + 752
	B = Fn9478(m, k)
	a = m.M
	Fn57818(m, b, 404334, k, B, 1, 4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = c + 160
	D = Fn9478(m, l)
	a = m.M
	Fn57818(m, b, 404565, l, D, 1, 4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+12))
	F = Fn9478(m, n)
	a = m.M
	Fn57818(m, b, 399420, n, F, 1, 4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn57824(m, b, 376756, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn9478(m, l2)
	a = m.M
	Fn57818(m, b, 403370, l2, K, 1, 4)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn57827(m, b, 369742, l3)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if l4 == 0 {
		goto e
	}
	as = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	Fn57827(m, b, 362294, as)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
f:
	Q = Fn9478(m, l5)
	a = m.M
	Fn57818(m, b, 263953, l5, Q, 1, 4)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = Fn55774(m, b, 1025118, l6)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if d == 10 {
		h = d
		goto c
	}
	e = Fn52838(m, c+8, 1, 12047)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 11150416
	f = e + 4
	U = Fn9639(m, f, 1523355, 39)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	W = *I(p.Add(a, v(u(l0))+20))
	X = Fn54262(m, f, W+20)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Z = Fn9639(m, f, 1511073, 8)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	g = Fn54261(m, f, l0+12)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	ac = Fn9639(m, g, 1500600, 13)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	ae = Fn9478(m, l2)
	a = m.M
	af = Fn9639(m, g, l2, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	ah = Fn9639(m, g, 1548889, 3)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	q = Fn59013(m, d)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	ak = Fn9478(m, q)
	a = m.M
	al = Fn9639(m, g, q, ak)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	aq = Fn59015(m, e)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	h = d
c:
	m.G0 = c + 960
	return h
a:
	return 0
e:
	o = 0
	Fn57818(m, b, 362294, o, -1, 3, o)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto f
b:
	an = i(m.ExcTag)
	at = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ao = Fn59015(m, e)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(at)
		m.ExcPending = 1
	}
	goto a
}
func Fn55784(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, b, f, q, r, C, s, D, E, F, G, d, H, K, L, N i
	var O, P, g, Q, t, R, S, w, T, V, x, W, h, X, y, Y i
	var Z, z, aa, ab, ac, ad, l, ae, af, e, ag, ah, n, o, ai, aj i
	var c i
	var ak j
	_, _ = O, ai
	A = m.G0
	b = A - 864
	m.G0 = b
	f = 10
	q = 47
	r = Fn9470(m, l0, q)
	a = m.M
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if C == q {
		goto c
	}
	s = 0
d:
	if s == 0 {
		c = f
		goto b
	}
	D = Fn9471(m, l0, 114286)
	a = m.M
	if D == 0 {
		c = f
		goto b
	}
	E = Fn9471(m, l0, 114150)
	a = m.M
	if E == 0 {
		c = f
		goto b
	}
	Fn53983(m, l0, b+656, 193, b+64, 584)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), u(G))
	H = base.AtomicLoad32_8u(m, d, i(28))
	if H != 1 {
		goto e
	}
	K = 0
	base.AtomicStore32_8(m, d, i(28), K)
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn57688(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = 0
	P = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[74])) = P + 1
e:
	g = Fn57816(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	t = b + 656
	R = Fn9478(m, t)
	a = m.M
	Fn57818(m, g, 404334, t, R, 1, 4)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	w = b + 64
	T = Fn9478(m, w)
	a = m.M
	Fn57818(m, g, 404565, w, T, 1, 4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	x = Fn55774(m, g, 1977509, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if x != 10 {
		l = x
		goto f
	}
	h = Fn57816(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	y = b + 656
	Y = Fn9478(m, y)
	a = m.M
	Fn57818(m, h, 404334, y, Y, 1, 4)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	z = b + 64
	aa = Fn9478(m, z)
	a = m.M
	Fn57818(m, h, 404565, z, aa, 1, 4)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = Fn55774(m, h, 1977351, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	l = ac
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = 3179
	*I(p.Add(a, v(u(b))+56)) = 506096
	ak = *J(p.Add(a, v(u(b))+56))
	*J(p.Add(a, v(u(b))+48)) = ak
	ae = *I(p.Add(a, k[75]))
	Fn52839(m, ae, b+48)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if l == 50 {
		goto g
	}
	e = l
h:
	if e == 10 {
		c = 10
		goto b
	}
	ag = Fn59013(m, e)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = 114311
	n = b + 64
	*I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4))) = n
	o = b + 656
	*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 4))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = o
	*I(p.Add(a, v(u(b))+12)) = 114175
	*I(p.Add(a, v(u(b))+8)) = ag
	*I(p.Add(a, v(u(b))+4)) = n
	*I(p.Add(a, u(b))) = o
	ai = Fn9423(m, l1, l2, 1025945, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	c = e
b:
	m.G0 = b + 864
	return c
c:
	s = r
	goto d
a:
	return 0
g:
	e = 10
	goto h
}
func Fn55936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var X, c, z, Y, Z, A, C, aa, ab, D, e, E, ac, ad, F, ae i
	var G, K, af, ag, ah, l, ai, aj, L, o, d, q, g, N, O, ak i
	var al, am, P, Q, an, ao, ap, aq, ar, R, n, as, at, au, S, T i
	var r, av, V, s, aw, t, w, ax, ay, x, az, aA, aB, aC, aD, W i
	var aE, aF, y i
	var k, f, aG, aH j
	_, _, _, _, _, _ = ac, af, ak, an, aB, aE
	X = m.G0
	c = X - 1152
	m.G0 = c
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4)))
	Z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, Y, i(64), 4)))))
	if u(Z) <= 1 {
		goto g
	}
	A = 1500
	C = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 72, 4)))
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 92, 1))))
	if aa != 1 {
		y = A
		goto b
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 128, 4)))
	if ab&-3 != 1 {
		y = A
		goto b
	}
	D = c + 24
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = k
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = e
	E = c + 36
	*I(p.Add(a, u(D))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 556, 4))) = e
	*J(p.Add(a, v(u(c))+548)) = k
	*I(p.Add(a, v(u(c))+20)) = E
	ac = 28
	ad = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(28), 4)))))
	F = 1
	ae = ad + F
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(28), 4))), u(ae))
	G = c + 568
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c+576)), 0, 4))) = e
	K = c + 580
	*I(p.Add(a, u(G))) = K
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 560, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1100, 4))) = e
	*J(p.Add(a, v(u(c))+1092)) = k
	*I(p.Add(a, v(u(c))+564)) = K
	af = 572
	ag = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(572), 4)))))
	ah = ag + F
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(572), 4))), u(ah))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1108, 4))) = e
	*B(p.Add(a, v(u(c))+1106)) = b(e)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1120, 4))) = e
	l = *I(p.Add(a, v(u(l0))+40))
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 19, 1))))
	if ai&8 == e {
		goto c
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if aj != 0 {
		goto c
	}
	L = 76
h:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l+L)), 0, 4)))
	if o != 0 {
		goto i
	}
	W = 11
j:
	aE = Fn53157(m, c+16)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	y = W
b:
	m.G0 = c + 1152
	return y
g:
	Fn58989(m, 1411441, 512983, 1615)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	L = 72
	goto h
i:
	d = c + 16
	q = 1
	g = 0
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = f
	N = c + 568
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = f
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(q)
	*I(p.Add(a, v(u(d))+1084)) = g
	*J(p.Add(a, v(u(d))+1076)) = f
	O = c + 580
	*I(p.Add(a, v(u(d))+548)) = O
	*I(p.Add(a, base.MemoryEA(m, v(u(c+576)), 0, 4))) = g
	*I(p.Add(a, u(N))) = O
	ak = 556
	al = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	am = al + q
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(am))
	*J(p.Add(a, u(d))) = f
	P = c + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = f
	*I(p.Add(a, v(u(d))+540)) = g
	*J(p.Add(a, v(u(d))+532)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = g
	Q = c + 36
	*I(p.Add(a, v(u(d))+4)) = Q
	*I(p.Add(a, u(P))) = Q
	an = 12
	ao = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	ap = ao + q
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(ap))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = f
	*H(p.Add(a, v(u(d))+1088)) = h(g)
	*B(p.Add(a, v(u(d))+1090)) = b(g)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	*I(p.Add(a, v(u(c))+12)) = 1639
	*I(p.Add(a, v(u(c))+8)) = 512983
	aG = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = aG
	aq = Fn54335(m, o, 1, c+16, c)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto d
	}
	R = 1500
	if aq == 0 {
		x = R
		goto e
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 20, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 48, 4)))
	S = au & 1
	T = S | -6
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+T)), 0, 1))))
	if r&32 != 0 {
		t = r
		w = n
		goto f
	}
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 236, 1))))
	if av&1 == 0 {
		t = r
		w = n
		goto f
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 240, 4)))
	if V != 0 {
		goto k
	}
	s = n
l:
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+T)), 0, 1))))
	t = aw
	w = s
f:
	if t&32 != 0 {
		x = R
		goto e
	}
	ax = Fn55934(m, w, S, l1, l2, l3, l4, l5, l6)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto d
	}
	x = ax
e:
	Fn57561(m, c+16)
	a = m.M
	az = m.ExcPending
	if az == 0 {
		W = x
		goto j
	}
d:
	aA = i(m.ExcTag)
	aH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aB = Fn53157(m, c+16)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	{
		m.ExcTag = u(aA)
		m.ExcVals[0] = v(aH)
		m.ExcPending = 1
	}
a:
	return 0
k:
	s = V
	goto l
}
func Fn56178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var T, b, V, E, F, k, l, n, o, W, q, G, H, r, X, s i
	var Y, d, Z, t, c, aa, K, w, ab, ac, ad, L, x, N, f, y i
	var ae, af, z, A, h, C, ag, g, O, e, ah, P, ai, D, Q, R i
	var aj, ak i
	var S, al, am, an j
	T = m.G0
	b = T - 32
	m.G0 = b
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 364, 4)))
	if E == 0 {
		goto e
	}
	F = b + 12
	k = 0
	l = k
	n = k
	o = k
f:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(W+l)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 132, 4)))
	if G != 0 {
		goto g
	}
	D = n + 1
b:
	Q = o + 1
	if E != Q {
		l = l + 4
		n = D
		o = Q
		goto f
	}
e:
	m.G0 = b + 32
	return
h:
	R = Fn9036(m, 4)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = 9706628
	Fn9040(m, R, 9706744, 3542)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 136, 1))))
	r = n + H
	if H != 1 {
		D = r
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = o
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4)))
	*I(p.Add(a, v(u(b))+4)) = X + r*24
	s = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 44, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if Y != 0 {
		goto i
	}
	d = Fn9055(m, 12)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if d == 0 {
		goto h
	}
	t = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = t
	*I(p.Add(a, u(l2))) = d
	*I(p.Add(a, v(u(d))+4)) = d
	*I(p.Add(a, u(d))) = d
	c = Fn59055(m, t, 100, t)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if c == 0 {
		goto j
	}
	K = c + 16
	S = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = S
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = S
	w = c + 24
	ab = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = ab
	*I(p.Add(a, u(K))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = c
	ac = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, w, i(0), 4)))))
	ad = ac + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, w, i(0), 4))), u(ad))
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c
i:
	if s != 0 {
		goto k
	}
	C = 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = s
	*I(p.Add(a, v(u(b))+8)) = C
	Fn52936(m, l1, q, b+4)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	g = *I(p.Add(a, u(l2)))
	O = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = O
	e = Fn54265(m, b+20, O, 0)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = 0
		am = *J(p.Add(a, v(u(b))+4))
		*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = am
		an = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8))) = an
		*I(p.Add(a, v(u(e))+4)) = g
		P = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
		*I(p.Add(a, u(e))) = P
		*I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4))) = e
		*I(p.Add(a, u(g))) = e
		ai = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
		*I(p.Add(a, v(u(g))+8)) = ai + 1
		D = r
		goto b
	}
a:
	return
k:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 20, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 40, 4)))
	f = s * 24
	al = j(*U(p.Add(a, v(u(x))+28)))
	if v(base.I64_extend_i32_u(N)+base.I64_extend_i32_u(f)) <= v(al) {
		z = x
		A = N
		goto d
	}
	y = Fn59052(m, L, f)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if y != 0 {
		goto l
	}
	h = 0
m:
	if f == 0 {
		C = h
		goto c
	}
	base.MemoryFill(m, h, i(0), f)
	C = h
	goto c
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 40, 4))) = A + f
	h = z + A
	goto m
l:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 40, 4)))
	z = y
	A = af
	goto d
}
func Fn56205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, d, H, J, o, K, L, g, N, q, r, c, O, s, h, k i
	var t, P, Q, w, R, T, l, V, W, X, x, Y, Z, aa, ab, y i
	var f, ac, z, A, ad, ae, B, af, ag, b, ah, ai, aj, ak, al, am i
	var C, e, an, ao, ap, aq, ar, as, at, au, av, D, aw, ax, n, ay i
	var az, aA, E, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN i
	var aO, aP, F i
	var aQ, aR j
	_ = ac
	G = m.G0
	d = G - 16
	m.G0 = d
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H+-148)), 0, 4)))
	o = l0 + J
	K = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 112, 4)))
	g = m.T0[L].(func(*base.Module, i) i)(m, o)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if q == r {
		goto b
	}
	c = q
c:
	O = 0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = h + 32
	if h != 0 {
		goto d
	}
	t = O
e:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P+-48)), 0, 4)))
	w = t + Q
	R = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 20, 4)))
	l = m.T0[T].(func(*base.Module, i) i)(m, w)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if X < 0 {
		goto f
	}
	x = l
g:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 112, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 32, 4)))
	aa = m.T0[Z].(func(*base.Module, i, i, i) i)(m, s, x, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto h
	}
	y = c + 4
	f = *I(p.Add(a, v(u(g))+4))
	ac = base.B2i32(c == f)
	if c == f {
		goto i
	}
	z = y
j:
	if c == f {
		goto k
	}
	A = y
l:
	if A != r {
		c = z
		goto c
	}
b:
	ad = *I(p.Add(a, u(l0)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad+-148)), 0, 4)))
	B = l0 + ae
	af = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 104, 4)))
	b = m.T0[ag].(func(*base.Module, i) i)(m, B)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 260, 4)))
	m.T0[aj].(func(*base.Module, i, i))(m, b, 2)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *I(p.Add(a, u(b)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al+-48)), 0, 4)))
	C = b + am
	e = Fn11138(m, d+4, l1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 24, 4)))
	m.T0[ap].(func(*base.Module, i, i))(m, C, e)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto m
	}
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aC {
		goto n
	}
	aD = *I(p.Add(a, u(e)))
	Fn9058(m, aD)
	a = m.M
n:
	aE = *I(p.Add(a, u(b)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 64, 4)))
	m.T0[aF].(func(*base.Module, i, i))(m, b, l3)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *I(p.Add(a, u(b)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 72, 4)))
	m.T0[aI].(func(*base.Module, i, i))(m, b, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *I(p.Add(a, u(b)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 108, 4)))
	m.T0[aL].(func(*base.Module, i, i))(m, b, l2)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aR = j(*U(p.Add(a, base.MemoryEA(m, 0, 15060140, 4))))
	aN = *I(p.Add(a, u(b)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 48, 4)))
	m.T0[aO].(func(*base.Module, i, j))(m, b, aR)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	F = b
o:
	m.G0 = d + 16
	return F
h:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au+-48)), 0, 4)))
	D = k + av
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 20, 4)))
	n = m.T0[ax].(func(*base.Module, i) i)(m, D)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aA = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if aA < 0 {
		goto p
	}
	E = n
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = E
	Fn52178(m, 1166, 0, d)
	a = m.M
	aB = m.ExcPending
	if aB == 0 {
		F = 0
		goto o
	}
a:
	return 0
d:
	t = k
	goto e
f:
	x = W
	goto g
i:
	z = c
	goto j
k:
	A = f
	goto l
m:
	ar = i(m.ExcTag)
	aQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	as = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < as {
		goto r
	}
	at = *I(p.Add(a, u(e)))
	Fn9058(m, at)
	a = m.M
r:
	{
		m.ExcTag = u(ar)
		m.ExcVals[0] = v(aQ)
		m.ExcPending = 1
	}
	goto a
p:
	E = az
	goto q
}
func Fn56670(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, c, ao, A, C, D, E, s, ap, l, aq, F, f, G, ar, K i
	var as, q, L, at, au, N, O, av, P, aw, Q, ax, ay, az, R, S i
	var aA, t, w, T, W, e, X, aB, aC, aD, aE, Y, aF, aG, Z, aa i
	var k, aH, aI, ab, aJ, aK, aL, aM, d, x, n, ac, ad, aN, aO, aP i
	var ae, af, aQ, aR, aS, ag, y, aT, aU, aV, r, aW, ah, aX, aY, ai i
	var aZ, a0, a1, a2, aj, z, ak, a3, al, a4, a5, a6, a7, a8, a9, ba i
	var bb, am i
	var o, g, bc, bd, be, bf, bg, bh, bi j
	_, _, _, _, _, _, _, _, _, _, _, _ = aH, aK, aN, aQ, a0, a8, ba, bc, bd, be, bf, bg
	an = m.G0
	c = an - 1152
	m.G0 = c
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if ao&64 == 0 {
		goto d
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	if A == 0 {
		goto d
	}
	C = c + 572
	D = c + 28
	E = A
	s = 0
h:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 4)))
	l = ap + s
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+41)), 0, 1))))
	if aq&32 != 0 {
		goto b
	}
	F = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 2))))
	f = 0
	G = *I(p.Add(a, v(u(l2))+20))
	if G == f {
		e = f
		goto a
	}
	ar = Fn28193(m, G)
	a = m.M
	if ar == 0 {
		e = f
		goto a
	}
	K = *I(p.Add(a, v(u(l2))+24))
	if K == 0 {
		e = f
		goto a
	}
	as = *I(p.Add(a, v(u(l2))+28))
	q = as
	L = K
i:
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+41)), 0, 1))))
	if at&32 != 0 {
		goto j
	}
	au = i(*H(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 2))))
	if au == F {
		goto k
	}
j:
	N = L + -1
	if N != 0 {
		q = q + 96
		L = N
		goto i
	}
	e = f
a:
	X = e
l:
	if X != 0 {
		goto b
	}
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+56)), 0, 1))))
	if aB != 1 {
		goto b
	}
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+32)), 0, 1))))
	if aC != 0 {
		goto b
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l+8)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l+16)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1148, 4))) = aD + aE + -20
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c+1148)), 0, 4)))
	aF = Fn9463(m, 11179840, Y, 20)
	a = m.M
	if aF != 0 {
		goto m
	}
	Z = 1
n:
	if Z != 0 {
		goto b
	}
	aa = c + 16
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8))) = o
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = k
	*I(p.Add(a, u(aa))) = D
	*J(p.Add(a, v(u(c))+8)) = o
	*I(p.Add(a, v(u(c))+548)) = k
	*J(p.Add(a, v(u(c))+540)) = o
	*I(p.Add(a, v(u(c))+12)) = D
	aH = 20
	aI = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(20), 4)))))
	ab = 1
	aJ = aI + ab
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(20), 4))), u(aJ))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+568)), 0, 4))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(c+560)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c+552)), 0, 8))) = o
	*I(p.Add(a, v(u(c))+1092)) = k
	*J(p.Add(a, v(u(c))+1084)) = o
	*I(p.Add(a, v(u(c))+560)) = C
	*I(p.Add(a, v(u(c))+556)) = C
	aK = 564
	aL = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(564), 4)))))
	aM = aL + ab
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(564), 4))), u(aM))
	*I(p.Add(a, v(u(c))+1100)) = k
	*B(p.Add(a, v(u(c))+1098)) = b(k)
	*I(p.Add(a, v(u(c))+1112)) = k
	d = c + 8
	x = 1
	n = 0
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = g
	ac = c + 560
	*J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(x)
	*I(p.Add(a, v(u(d))+1084)) = n
	*J(p.Add(a, v(u(d))+1076)) = g
	ad = c + 572
	*I(p.Add(a, v(u(d))+548)) = ad
	*I(p.Add(a, base.MemoryEA(m, v(u(c+568)), 0, 4))) = n
	*I(p.Add(a, u(ac))) = ad
	aN = 556
	aO = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	aP = aO + x
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(aP))
	*J(p.Add(a, u(d))) = g
	ae = c + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8))) = g
	*I(p.Add(a, v(u(d))+540)) = n
	*J(p.Add(a, v(u(d))+532)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = n
	af = c + 28
	*I(p.Add(a, v(u(d))+4)) = af
	*I(p.Add(a, u(ae))) = af
	aQ = 12
	aR = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	aS = aR + x
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(aS))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = g
	*H(p.Add(a, v(u(d))+1088)) = h(n)
	*B(p.Add(a, v(u(d))+1090)) = b(n)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	ag = *I(p.Add(a, v(u(c))+1108))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 1100, 4)))
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag<<2+y)), 14862256, 1))))
	if aT != 1 {
		goto o
	}
	*I(p.Add(a, v(u(c))+1108)) = y
o:
	if y != 2 {
		goto e
	}
	if ag != 2 {
		goto e
	}
	aU = i(*B(p.Add(a, v(u(c))+1098)))
	if aU != 1 {
		goto p
	}
	aV = *I(p.Add(a, v(u(c))+1100))
	r = aV<<6&8128 + 18416584
	aW = *I(p.Add(a, base.MemoryEA(m, 18416520, 8200, 4)))
	switch aW + -1 {
	case 0, 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	default:
	}
	bc = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, r, i(0), 8))), base.Ui64(j(1))))
c:
	ah = 0
	*I(p.Add(a, v(u(c))+1100)) = ah
	*B(p.Add(a, v(u(c))+1098)) = b(ah)
p:
	*I(p.Add(a, v(u(c))+1108)) = 2
e:
	aX = *I(p.Add(a, v(u(l1))+20))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 48, 4)))
	ai = i(u(aY)>>1) & 15
	if ai != 0 {
		goto u
	}
	bh = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	*J(p.Add(a, u(c))) = bh
v:
	Fn56655(m, c+1148, l0, c+8, l1, c)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto f
	}
	Fn57561(m, c+8)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto f
	}
	ba = Fn53157(m, c+8)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto g
	}
b:
	am = E + -1
	if am != 0 {
		E = am
		s = s + 96
		goto h
	}
d:
	m.G0 = c + 1152
	return 10
k:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(q+52)), 0, 4)))
	if O == 0 {
		e = f
		goto a
	}
	av = *I(p.Add(a, v(u(l2))+20))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 1828, 4)))
	if P == 0 {
		e = f
		goto a
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	Q = i(*H(p.Add(a, base.MemoryEA(m, v(u(O)), 104, 2))))
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw+i(u(Q)>>3))), 0, 1))))
	if i(u(ax)>>(uint(Q&7)%32))&1 == 0 {
		e = f
		goto a
	}
	ay = *I(p.Add(a, v(u(l2))+16))
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 48, 1))))
	if az&32 != 0 {
		X = 1
		goto l
	}
	R = Fn58456(m, l2, F)
	a = m.M
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	if S == 0 {
		e = 1
		goto a
	}
	aA = *I(p.Add(a, v(u(R))+4))
	t = aA
	w = S<<3 + -8
w:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	W = base.B2i32(767 < u(T))
	if u(T) < 768 {
		e = W
		goto a
	}
	if w != 0 {
		t = t + 8
		w = w + -8
		goto w
	}
	e = W
	goto a
m:
	aG = Fn9463(m, 11174288, Y, 20)
	a = m.M
	Z = base.B2i32(aG == 0)
	goto n
f:
	a7 = i(m.ExcTag)
	bi = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a8 = Fn53157(m, c+8)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto g
	}
	{
		m.ExcTag = u(a7)
		m.ExcVals[0] = v(bi)
		m.ExcPending = 1
	}
g:
	return 0
t:
	bg = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, r, i(0), 8))), base.Ui64(j(1))))
	goto c
s:
	bf = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, r, i(0), 8))), base.Ui64(j(1))))
	goto c
r:
	be = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, r, i(0), 8))), base.Ui64(j(1))))
	goto c
q:
	bd = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, r, i(0), 8))), base.Ui64(j(1))))
	goto c
u:
	aZ = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(c))) = aZ&-131072 | i(512)<<(uint(ai)%32)&130048
	a0 = 0
	a1 = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	a2 = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	aj = (a1 | a2<<16) & 131071
	if aj != 0 {
		goto x
	}
	z = 147456
y:
	*H(p.Add(a, v(u(c))+4)) = h(z)
	ak = c + 6
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 1))))
	al = 16
	a4 = i(u(a3<<(uint(al)%32)&16515072|z) >> (uint(al) % 32))
	*B(p.Add(a, u(ak))) = b(a4)
	goto v
x:
	z = aj | 131072
	goto y
}
func Fn56836(m *base.Module, l0 int32) {
	a := m.M
	var l, b, n, o, q, r, f, s, t, w, x, y, z, A, B, C i
	var D, E, F, G, J, K, L, N, c, g, O, P, Q, R, S, T i
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj i
	var d, ak, al, am, an, ao, ap, aq, j, ar, as, at, au, e, av, aw i
	var ax, ay, az, aA, aB, aC, aD, k, aE, aF, aG, aH, aI, aJ, aK, aL i
	l = m.G0
	b = l - 32
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 184, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn57541(m, o+24, 25, 2, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 184, 4)))
	w = *I(p.Add(a, v(u(l0))+4))
	Fn57541(m, t+38, f, 1, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 184, 4)))
	A = *I(p.Add(a, v(u(l0))+4))
	Fn57541(m, z+54, 0, 4, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *I(p.Add(a, u(l0)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 184, 4)))
	E = *I(p.Add(a, v(u(l0))+4))
	Fn57541(m, D+12, -1, 4, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, u(l0)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 184, 4)))
	K = *I(p.Add(a, v(u(l0))+4))
	Fn57541(m, J+8, -1, 4, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, u(l0)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 184, 4)))
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 58, 4))) = g
	*H(p.Add(a, base.MemoryEA(m, v(u(c+62)), 0, 2))) = h(g)
	O = *I(p.Add(a, v(u(l0))+4))
	Fn57544(m, c+58, 6, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, u(l0)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 184, 4)))
	S = *I(p.Add(a, v(u(l0))+4))
	Fn56837(m, R+72, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *I(p.Add(a, u(l0)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 184, 4)))
	W = *I(p.Add(a, v(u(l0))+4))
	Fn56837(m, V+88, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *I(p.Add(a, u(l0)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 184, 4)))
	aa = *I(p.Add(a, v(u(l0))+4))
	Fn56837(m, Z+104, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *I(p.Add(a, u(l0)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 184, 4)))
	ae = *I(p.Add(a, v(u(l0))+4))
	Fn56837(m, ad+120, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *I(p.Add(a, u(l0)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 184, 4)))
	ai = Fn56833(m, l0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	d = f
b:
	ak = *I(p.Add(a, u(l0)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 184, 4)))
	am = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = am
	*I(p.Add(a, v(u(b))+12)) = al + d + 136
	Fn56723(m, b+12)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *I(p.Add(a, v(u(b))+12))
	ap = *I(p.Add(a, v(u(b))+16))
	Fn54500(m, ah+72, ao, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	j = d + 66
	if ai*66 != j {
		d = j
		goto b
	}
	ar = *I(p.Add(a, u(l0)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 184, 4)))
	at = Fn56834(m, l0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	e = 0
c:
	av = *I(p.Add(a, u(l0)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 184, 4)))
	ax = Fn56833(m, l0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(b))+16)) = az
	*I(p.Add(a, v(u(b))+12)) = aw + ax*66 + e + 136
	Fn56675(m, b+12)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *I(p.Add(a, v(u(b))+12))
	aC = *I(p.Add(a, v(u(b))+16))
	Fn54500(m, as+104, aB, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	k = e + 24
	if at*24 != k {
		e = k
		goto c
	}
	aE = *I(p.Add(a, u(l0)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 184, 4)))
	aG = *I(p.Add(a, v(u(l0))+4))
	Fn57541(m, aF+68, -1, 4, aG)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *I(p.Add(a, u(l0)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 184, 4)))
	aK = *I(p.Add(a, v(u(l0))+4))
	Fn57541(m, aJ+64, -1, 4, aK)
	a = m.M
	aL = m.ExcPending
	if aL == 0 {
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn56978(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var F, b, s, G, t, w, x, y, z, d, A, e, K, c, f, g i
	var h, l, n, L, N, O, P, o, q, r, Q, C, R, D, T, U i
	var V, W, E, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj i
	var ak, al j
	_, _, _, _ = N, Q, aa, af
	F = m.G0
	b = F - 64
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = 3059
	*I(p.Add(a, v(u(b))+44)) = 512797
	ak = *J(p.Add(a, v(u(b))+44))
	*J(p.Add(a, v(u(b))+32)) = ak
	s = Fn56901(m, b+52, b+32, l0, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1+-2)), 0, 2))))
	w = 8
	x = t<<(uint(w)%32) | i(u(t)>>(uint(w)%32))
	y = x & 65535
	z = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	A = z - d
	e = A & l1
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 42, 1))))
	if K <= -1 {
		goto d
	}
	c = y
c:
	if u(c) < u(d) {
		goto e
	}
	f = *I(p.Add(a, v(u(e))+34))
	g = *I(p.Add(a, v(u(e))+4))
	h = 24
	l = 65280
	n = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = g<<(uint(h)%32) | g&l<<(uint(n)%32) | (i(u(g)>>(uint(n)%32))&l | i(u(g)>>(uint(h)%32)))
	*I(p.Add(a, u(b))) = c
	*I(p.Add(a, v(u(b))+8)) = l1
	*I(p.Add(a, v(u(b))+4)) = (d + -1) & l1
	*I(p.Add(a, v(u(b))+12)) = f<<(uint(h)%32) | f&l<<(uint(n)%32) | (i(u(f)>>(uint(n)%32))&l | i(u(f)>>(uint(h)%32)))
	L = *I(p.Add(a, k[76]))
	N = Fn9386(m, L, 1557723, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	if x&65535 == 0 {
		c = z
		goto c
	}
	c = (d + -1) & (l1 + y)
	goto c
f:
	af = Fn56872(m, s+4)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	Fn56866(m, ah+64)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto g
	}
	m.G0 = b + 64
	return
b:
	Z = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aa = Fn56872(m, s+4)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	Fn56866(m, ac+64)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto h
	}
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
	goto a
e:
	o = e + c
	if c != 0 {
		goto i
	}
	q = 0
j:
	if (d+-1)&q&-5 == 112 {
		goto k
	}
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(q&A)), 42, 1))))
	Q = base.B2i32(r < 0)
	if r < 0 {
		goto l
	}
	C = -5
m:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+C)), 0, 1))))
	if r < 0 {
		goto n
	}
	D = -4
o:
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+D)), 0, 1))))
	Fn56971(m, l0, l0, i(u(R<<8|T)>>3), 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	V = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	Fn56973(m, V+98376, l0, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
k:
	E = 1
	Fn56970(m, l0, l2, E, E)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	Fn56961(m, l2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	goto f
i:
	q = o
	goto j
l:
	C = -4
	goto m
n:
	D = -3
	goto o
h:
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
g:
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
}
func Fn57005(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var A, af, d, C, ag, ah, ai, aj, D, E, r, F, G, K, L, c i
	var g, N, ak, al, am, an, O, f, ao, s, P, ap, Q, t, R, aq i
	var S, T, ar, as, w, l, n i
	var x, y, U, o, e, V, q, W, X, Y, Z, aa, ab, ac, z, at j
	var ad, ae j
	A = 0
	af = m.G0
	d = af - 48
	m.G0 = d
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 22, 2))) = h(A)
	C = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 98376, 4)))
	Fn52871(m, d+24, ag+16, d+47)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto d
	}
	y = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8)))
	U = 0
	o = 4294967295
	e = 32
	V = j(v(x) >> (uint(e) % 64))
	q = x&o*1048577 + V ^ 1653893711
	W = j(v(q) >> (uint(e) % 64))
	X = j(v(y) >> (uint(e) % 64))
	Y = q & o
	Z = y & o
	aa = Y * Z
	ab = j(v(aa)>>(uint(e)%64)) + Y*X
	ac = ab&o + W*Z
	*J(p.Add(a, v(u(d))+8)) = U*y + U*q + W*X + j(v(ab)>>(uint(e)%64)) + j(v(ac)>>(uint(e)%64))
	*J(p.Add(a, u(d))) = ac<<(uint(e)%64) | aa&o
	ai = *I(p.Add(a, v(u(C))+v(k[77])))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 40, 4)))
	z = *J(p.Add(a, v(u(d))+24))
	at = *J(p.Add(a, v(u(d))+8))
	ad = q - z*at
	if v(ad) < v(z) {
		goto f
	}
	ae = z
g:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(aj+base.I32_wrap_i64(ad-ae)<<2)), 0, 4)))
	if D != 0 {
		goto h
	}
	l = 0
	n = A
b:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(n)
	*I(p.Add(a, u(l0))) = l
	m.G0 = d + 48
	return
d:
	return
h:
	E = l1 & 2048
	r = 0
	F = l1 & 512
	G = 1
	K = base.B2i32(E == r) & (i(u(F)>>9) | base.B2i32(l3 == G))
	L = 3
	c = D
	g = r
i:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	if ak != base.I32_wrap_i64(x) {
		goto a
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if al != base.I32_wrap_i64(V) {
		goto a
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if u(am) <= u(l3) {
		goto a
	}
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(u(l3)>>(uint(L)%32)))), 56, 1))))
	if G<<(uint(l3&7)%32)&an == 0 {
		goto a
	}
	O = *I(p.Add(a, u(c)))
	if l4 == O {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1&15*5+f&15)), 11176384, 1))))
	if ao != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 264, 4)))
	if s == 0 {
		goto c
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 6240, 4)))
	if P != 0 {
		Q = P
		goto j
	}
	ap = *I(p.Add(a, v(u(s))+v(k[78])))
	Q = ap
j:
	if f&256 == 0 {
		goto c
	}
	if Q < 1 {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 264, 4)))
	if t == 0 {
		goto a
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 6240, 4)))
	if R != 0 {
		S = R
		goto k
	}
	aq = *I(p.Add(a, v(u(t))+v(k[78])))
	S = aq
k:
	if base.B2i32(S < 1)|K != 0 {
		goto a
	}
e:
	if E != 0 {
		goto l
	}
	if f&512 != 0 {
		goto a
	}
l:
	if f&2048 != 0 {
		goto a
	}
	T = 0
	if base.B2i32(f&1024 == T)|base.B2i32(F == r) == T {
		goto a
	}
	if l1&2063 != L {
		l = c
		n = g
		goto b
	}
	if f&271 != 259 {
		l = c
		n = g
		goto b
	}
	ar = Fn56942(m, d+22, l4, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto d
	}
	if ar == 0 {
		l = c
		n = g
		goto b
	}
	w = 1
m:
	if N != 0 {
		c = N
		g = w
		goto i
	}
	l = 0
	n = w
	goto b
f:
	ae = 0
	goto g
a:
	w = g
	goto m
c:
	if K != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn57176(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var q, r, s, t, w j
	var x, c, d, y, h, z, A, C, e, D, f, E, F, G, H, K i
	var L, N, O, l, P, n, Q, R, S, T, V, W, X, Y, Z, aa i
	var ab, ac, ad, ae, g, af, o, ag, ah, ai, aj, ak, al, am, an, ao i
	var ap, aq, ar, as, at i
	_, _, _, _, _, _, _, _, _, _ = K, S, V, Z, ag, ai, al, ao, aq, as
	q = l2
	x = m.G0
	c = x - 224
	m.G0 = c
	if l1 != 0 {
		goto f
	}
	d = Fn58867(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	h = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 452, 1))) = b(h)
	*I(p.Add(a, v(u(d))+428)) = h
	Fn58903(m, d, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = 1
	*B(p.Add(a, v(u(d))+236)) = b(A)
	e = d
g:
	if l6 == 0 {
		goto c
	}
	D = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), u(D))
	E = base.AtomicLoad32_8u(m, f, i(28))
	if E != 1 {
		goto c
	}
	F = 0
	base.AtomicStore32_8(m, f, i(28), F)
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	Fn57688(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	K = 0
	L = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[74])) = L + 1
c:
	N = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 220, 1))) = b(N)
	*I(p.Add(a, v(u(c))+216)) = 0
	*J(p.Add(a, v(u(c))+208)) = 0
	*J(p.Add(a, v(u(c))+200)) = 4294967295
	*J(p.Add(a, v(u(c))+192)) = -1
	*I(p.Add(a, v(u(c))+184)) = l3
	*U(p.Add(a, v(u(c))+176)) = u(q)
	*I(p.Add(a, v(u(c))+188)) = l4
	*I(p.Add(a, v(u(c))+180)) = 2
	Fn57158(m, c+176, l5)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	l = Fn57161(m, c+16, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	n = Fn57164(m, l, c+176)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto h
	}
	V = Fn57162(m, l)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if l6 == 0 {
		goto i
	}
	*I(p.Add(a, v(u(c))+172)) = 1056
	*I(p.Add(a, v(u(c))+168)) = 512443
	X = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	s = *J(p.Add(a, v(u(c))+168))
	*J(p.Add(a, v(u(c))+8)) = s
	Fn52839(m, X, c+8)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
i:
	if l1 != 0 {
		goto j
	}
	Z = Fn58906(m, e)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+16)) = e
	Fn58874(m, e)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn58876(m, c+16)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
j:
	if n != 10 {
		goto d
	}
	ad = 0
	ae = i(*B(p.Add(a, base.MemoryEA(m, 0, 18459668, 1))))
	if ae&1 == ad {
		goto d
	}
	g = Fn52838(m, c+16, 3, 12473)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 11150376
	o = g + 4
	ag = Fn9639(m, o, 1549015, 17)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto e
	}
	ai = Fn57160(m, c+176, o)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto e
	}
	aq = Fn59015(m, g)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
d:
	as = Fn57157(m, c+176)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	m.G0 = c + 224
	return n
f:
	Fn58918(m, l1, 1)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		e = l1
		goto g
	}
b:
	return 0
a:
	an = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ao = Fn57157(m, c+176)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
	goto b
h:
	R = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	S = Fn57162(m, l)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	goto a
e:
	ak = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	al = Fn59015(m, g)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn57493(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, L, c, r, s, N, O, t, P, w, x, Q, R, S, d, o i
	var g, y, z, T, W, X, A, C, Y, Z, aa, D, ab, ac, ad, l i
	var ae, E, q, af, ag, ah, F, G, K, ai, aj, n, ak, al, am, an i
	var ao, ap, aq, ar, as i
	var k, e, at, au, av, aw, ax, ay, az j
	_, _, _, _, _, _, _, _, _, _, _, _ = N, Q, T, Y, al, ap, ar, at, au, av, aw, ax
	f = 0
	L = m.G0
	c = L - 1328
	m.G0 = c
	r = c + 192
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 4))) = f
	s = c + 204
	*I(p.Add(a, u(r))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 724, 4))) = f
	*J(p.Add(a, v(u(c))+716)) = k
	*I(p.Add(a, v(u(c))+188)) = s
	N = 196
	O = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(196), 4)))))
	t = 1
	P = O + t
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(196), 4))), u(P))
	w = c + 736
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c+744)), 0, 4))) = f
	x = c + 748
	*I(p.Add(a, u(w))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 728, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1268, 4))) = f
	*J(p.Add(a, v(u(c))+1260)) = k
	*I(p.Add(a, v(u(c))+732)) = x
	Q = 740
	R = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(740), 4)))))
	S = R + t
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(740), 4))), u(S))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1276, 4))) = f
	*B(p.Add(a, v(u(c))+1274)) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1288, 4))) = f
	d = c + 184
	o = 1
	g = 0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = e
	y = c + 736
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(o)
	*I(p.Add(a, v(u(d))+1084)) = g
	*J(p.Add(a, v(u(d))+1076)) = e
	z = c + 748
	*I(p.Add(a, v(u(d))+548)) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(c+744)), 0, 4))) = g
	*I(p.Add(a, u(y))) = z
	T = 556
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	X = W + o
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(X))
	*J(p.Add(a, u(d))) = e
	A = c + 192
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = e
	*I(p.Add(a, v(u(d))+540)) = g
	*J(p.Add(a, v(u(d))+532)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 4))) = g
	C = c + 204
	*I(p.Add(a, v(u(d))+4)) = C
	*I(p.Add(a, u(A))) = C
	Y = 12
	Z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	aa = Z + o
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(aa))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = e
	*H(p.Add(a, v(u(d))+1088)) = h(g)
	*B(p.Add(a, v(u(d))+1090)) = b(g)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	D = *I(p.Add(a, v(u(c))+1284))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(D<<2)), 14862258, 1))))
	if ab != 1 {
		goto e
	}
	*I(p.Add(a, v(u(c))+1284)) = 2
e:
	if D != 2 {
		goto f
	}
	ac = i(*B(p.Add(a, v(u(c))+1274)))
	if ac != 1 {
		goto g
	}
	ad = *I(p.Add(a, v(u(c))+1276))
	l = ad<<6&8128 + 18416584
	ae = *I(p.Add(a, base.MemoryEA(m, 18416520, 8200, 4)))
	switch ae + -1 {
	case 0, 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	default:
	}
	at = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, l, i(0), 8))), base.Ui64(j(1))))
a:
	E = 0
	*I(p.Add(a, v(u(c))+1276)) = E
	*B(p.Add(a, v(u(c))+1274)) = b(E)
g:
	*I(p.Add(a, v(u(c))+1284)) = 2
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1324, 4))) = 4036
	*I(p.Add(a, v(u(c))+1320)) = 503985
	ay = *J(p.Add(a, v(u(c))+1320))
	*J(p.Add(a, u(c))) = ay
	q = 0
	af = Fn53750(m, l0, 18514668, 1, q, q, c, c+184, q)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 184, 4)))
	F = i(*H(p.Add(a, base.MemoryEA(m, v(u(ah)), 24, 2))))
	G = 8
	K = (F<<(uint(G)%32) | i(u(F)>>(uint(G)%32))) & 65535
	if K == l1 {
		goto l
	}
	*I(p.Add(a, v(u(c))+1320)) = l1
	*I(p.Add(a, v(u(c))+20)) = K
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, v(u(c))+16)) = ai
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, v(u(c))+12)) = aj
	n = Fn57494(m, c+24, c+1320, c+20, c+16, c+12)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 156, 4))) = 4040
	*I(p.Add(a, v(u(n))+152)) = 503985
	*I(p.Add(a, u(n))) = 11200404
	al = Fn59017(m, n)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ar = Fn53157(m, c+184)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto d
	}
	m.G0 = c + 1328
	return
b:
	ao = i(m.ExcTag)
	az = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ap = Fn53157(m, c+184)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto d
	}
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(az)
		m.ExcPending = 1
	}
d:
	return
k:
	ax = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, l, i(0), 8))), base.Ui64(j(1))))
	goto a
j:
	aw = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, l, i(0), 8))), base.Ui64(j(1))))
	goto a
i:
	av = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, l, i(0), 8))), base.Ui64(j(1))))
	goto a
h:
	au = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, l, i(0), 8))), base.Ui64(j(1))))
	goto a
l:
	Fn57561(m, c+184)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn57731(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ah, b, ai, c, j, g, d, s, A, C, aj, ak, al, D, am, E i
	var F, G, an, ao, J, ap, K, e, t, aq, ar, l, w, L, N, O i
	var f, x, P, Q, R, h, y, T, as, U, n, V, W, X, o, Y i
	var Z, aa, at, au, av, aw, q, ab, ac, ad, r, ae, af, ag, ax, ay i
	var az, aA, z i
	_, _ = au, ay
	ah = m.G0
	b = ah - 64
	m.G0 = b
	if l1 == 0 {
		goto c
	}
	ai = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	j = ai - c
	g = l1
	d = c + l0 + -10
	s = l0
d:
	A = -5
	C = (c + -5 + s + A) & j
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+1)), 0, 1))))
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 42, 1))))
	if al < 0 {
		goto e
	}
	D = -6
f:
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(C+aj<<8+ak+D)), 0, 1))))
	E = am & 15
	F = -2
	G = s + F
	if u(E) <= u(g) {
		g = g - E
		d = d + F
		s = G
		goto d
	}
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+2)), 0, 1))))
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+3)), 0, 1))))
	J = (c+G+-6)&j + an<<8 + ao
	ap = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 42, 1))))
	if ap < 0 {
		goto g
	}
	K = g + 1
	e = J
h:
	t = e & j
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+-2)), 0, 1))))
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+-1)), 0, 1))))
	l = aq<<8 | ar
	if u(c) <= u(l) {
		goto i
	}
	if l != 0 {
		goto j
	}
	w = 0
k:
	L = K + -1
	if L != 0 {
		K = L
		e = w
		goto h
	}
	z = w
b:
	m.G0 = b + 64
	return z
i:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 34, 4)))
	ab = 24
	ac = 65280
	ad = 8
	r = *I(p.Add(a, v(u(t))+4))
	ae = 24
	af = 65280
	ag = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = r<<(uint(ae)%32) | r&af<<(uint(ag)%32) | (i(u(r)>>(uint(ag)%32))&af | i(u(r)>>(uint(ae)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = q<<(uint(ab)%32) | q&ac<<(uint(ad)%32) | (i(u(q)>>(uint(ad)%32))&ac | i(u(q)>>(uint(ab)%32)))
	*I(p.Add(a, v(u(b))+32)) = l
	*I(p.Add(a, v(u(b))+40)) = e
	*I(p.Add(a, v(u(b))+36)) = (c + -1) & e
	ax = *I(p.Add(a, k[76]))
	ay = Fn9386(m, ax, 1557723, b+32)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 34, 4)))
	V = 24
	W = 65280
	X = 8
	o = *I(p.Add(a, v(u(x))+4))
	Y = 24
	Z = 65280
	aa = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = o<<(uint(Y)%32) | o&Z<<(uint(aa)%32) | (i(u(o)>>(uint(aa)%32))&Z | i(u(o)>>(uint(Y)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = n<<(uint(V)%32) | n&W<<(uint(X)%32) | (i(u(n)>>(uint(X)%32))&W | i(u(n)>>(uint(V)%32)))
	*I(p.Add(a, u(b))) = h
	*I(p.Add(a, v(u(b))+8)) = f
	*I(p.Add(a, v(u(b))+4)) = N & f
	at = *I(p.Add(a, k[76]))
	au = Fn9386(m, at, 1557723, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	as = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 42, 1))))
	if as < 0 {
		goto m
	}
	U = 101
n:
	z = l0 + U
	goto b
e:
	D = A
	goto f
g:
	N = c + -1
	O = g + 1
	f = J
o:
	x = f & j
	P = i(*H(p.Add(a, base.MemoryEA(m, v(u(f+-2)), 0, 2))))
	Q = 8
	R = (P<<(uint(Q)%32) | i(u(P)>>(uint(Q)%32))) & 65535
	if R != 0 {
		goto p
	}
	h = 0
q:
	if u(c) <= u(h) {
		goto l
	}
	if h != 0 {
		goto r
	}
	y = 0
s:
	T = O + -1
	if T != 0 {
		O = T
		f = y
		goto o
	}
	z = y
	goto b
j:
	w = t + l
	goto k
p:
	h = N & (f + R)
	goto q
r:
	y = x + h
	goto s
m:
	U = 99
	goto n
a:
	return 0
}
func Fn58967(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var z, A, h, k, l, n, C, D, o, q, c, E, F, G, H, J i
	var K, L, d, r, f, s, t, w, g, N, x, O, y i
	var e, P, Q, R, S, T, U, V, W, X j
	z = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1089, 1))) = b(z)
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1100, 4)))
	h = -3
	if u(h) < u(A+h) {
		goto b
	}
	k = *I(p.Add(a, v(u(l0))+552))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 520, 4)))
	if u(l+15) < 513 {
		o = k
		q = l
		goto c
	}
	n = Fn53450(m, l0+544)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto d
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 520, 4)))
	o = n
	q = D
c:
	e = j(v(l1) >> 32)
	c = o + q
	if 549755813887 < v(l1) {
		goto e
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(e)
	d = 1
a:
	r = c + d
	f = base.I32_wrap_i64(l1)
	s = 24
	t = 65280
	w = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = f<<(uint(s)%32) | f&t<<(uint(w)%32) | (i(u(f)>>(uint(w)%32))&t | i(u(f)>>(uint(s)%32)))
	g = *I(p.Add(a, v(u(l0))+552))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 520, 4)))
	x = r - g + 4
	*I(p.Add(a, v(u(g))+520)) = x
	O = *I(p.Add(a, v(u(l0))+560))
	y = -16777217
	*I(p.Add(a, v(u(l0))+560)) = O - N&y + x&y
b:
	return
d:
	return
e:
	if !(70368744177663 < v(l1)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(e)
		E = base.I32_wrap_i64(j(v(l1)>>40)) | 128
		*B(p.Add(a, u(c))) = b(E)
		d = 2
		goto a
	}
	if !(9007199254740991 < v(l1)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))) = b(e)
		P = j(v(l1) >> 40)
		*B(p.Add(a, v(u(c))+1)) = b(P)
		F = base.I32_wrap_i64(j(v(l1)>>48)) | 192
		*B(p.Add(a, u(c))) = b(F)
		d = 3
		goto a
	}
	if !(1152921504606846975 < v(l1)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(e)
		Q = j(v(l1) >> 40)
		*B(p.Add(a, v(u(c))+2)) = b(Q)
		R = j(v(l1) >> 48)
		*B(p.Add(a, v(u(c))+1)) = b(R)
		G = base.I32_wrap_i64(j(v(l1)>>56)) | 224
		*B(p.Add(a, u(c))) = b(G)
		d = 4
		goto a
	}
	if !(v(l1) < 18446739675663040512) {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(e)
		H = base.I32_wrap_i64(j(v(l1)>>40)) & 251
		*B(p.Add(a, u(c))) = b(H)
		d = 2
		goto a
	}
	if !(v(l1) < 18446181123756130304) {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))) = b(e)
		S = j(v(l1) >> 40)
		*B(p.Add(a, v(u(c))+1)) = b(S)
		J = base.I32_wrap_i64(j(v(l1)>>48)) & 253
		*B(p.Add(a, u(c))) = b(J)
		d = 3
		goto a
	}
	if !(v(l1) < 18374686479671623680) {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(e)
		K = 254
		*B(p.Add(a, u(c))) = b(K)
		T = j(v(l1) >> 40)
		*B(p.Add(a, v(u(c))+2)) = b(T)
		U = j(v(l1) >> 48)
		*B(p.Add(a, v(u(c))+1)) = b(U)
		d = 4
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))) = b(e)
	L = 240
	*B(p.Add(a, u(c))) = b(L)
	V = j(v(l1) >> 40)
	*B(p.Add(a, v(u(c))+3)) = b(V)
	W = j(v(l1) >> 48)
	*B(p.Add(a, v(u(c))+2)) = b(W)
	X = j(v(l1) >> 56)
	*B(p.Add(a, v(u(c))+1)) = b(X)
	d = 5
	goto a
}
func Fn60603(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var s, t, w, c, f, g, x, n, b, E j
	var d, y, F, G, o, h, e, q, k, K, z, L, N, A, l, B i
	var O, P, C, Q, R, r, S, D i
	s = 0
	if l1 < s {
		b = s
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	t = *J(p.Add(a, v(u(l0))+16))
	if t <= l1 {
		goto g
	}
	if l1 == 0 {
		goto b
	}
	y = d + base.I32_wrap_i64(l1)<<1
	F = i(*H(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 2))))
	if F&-1024&65535 != 56320 {
		goto b
	}
	G = i(*H(p.Add(a, base.MemoryEA(m, v(u(y+-2)), 0, 2))))
	b = l1 - base.I64_extend_i32_u(base.B2i32(G&64512 == 55296))
a:
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = u(b)
	if l2 == 0 {
		goto h
	}
	E = *J(p.Add(a, v(u(l0))+16))
	if b < E {
		D = 1
		goto i
	}
h:
	D = base.B2i32(l2 == 0) & base.B2i32(0 < b)
i:
	return D
b:
	b = l1
	goto a
g:
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8)))
	if -1 < w {
		b = w
		goto a
	}
	o = base.I32_wrap_i64(l1)
	if 2147483615 < v(l1) {
		goto j
	}
	h = o + 32
k:
	e = base.I32_wrap_i64(t)
	if h <= e {
		l = e
		goto c
	}
	c = base.I64_extend_i32_s(e)
	q = d + e<<1
	k = e
l:
	K = i(*H(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 2))))
	if K != 0 {
		goto m
	}
	*I(p.Add(a, v(u(l0))+44)) = k
	*J(p.Add(a, v(u(l0))+80)) = c
	*I(p.Add(a, v(u(l0))+28)) = k
	if c <= l1 {
		n = c
		goto d
	}
	if l1 == 0 {
		goto e
	}
	z = d + o<<1
	L = i(*H(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 2))))
	if L&-1024&65535 != 56320 {
		goto e
	}
	N = i(*H(p.Add(a, base.MemoryEA(m, v(u(z+-2)), 0, 2))))
	n = l1 - base.I64_extend_i32_u(base.B2i32(N&64512 == 55296))
d:
	*J(p.Add(a, v(u(l0))+16)) = c
	S = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+8)) = S & -3
	b = n
	goto a
e:
	n = l1
	goto d
c:
	if l1 == 0 {
		goto f
	}
	B = d + o<<1
	O = i(*H(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 2))))
	if O&-1024&65535 != 56320 {
		goto f
	}
	P = i(*H(p.Add(a, base.MemoryEA(m, v(u(B+-2)), 0, 2))))
	f = l1 - base.I64_extend_i32_u(base.B2i32(P&64512 == 55296))
n:
	if l != 2147483647 {
		goto o
	}
	C = 2147483647
	*I(p.Add(a, v(u(l0))+44)) = C
	g = 2147483647
	*J(p.Add(a, v(u(l0))+80)) = g
	*I(p.Add(a, v(u(l0))+28)) = C
	*J(p.Add(a, v(u(l0))+16)) = g
	Q = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+8)) = Q & -3
	if f < g {
		goto p
	}
	x = g
q:
	b = x
	goto a
j:
	h = 2147483647
	goto k
r:
	l = h
	goto c
m:
	A = k + 1
	if h != A {
		c = c + 1
		q = q + 2
		k = A
		goto l
	}
	goto r
f:
	f = l1
	goto n
o:
	R = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+l<<1+-2)), 0, 2))))
	r = l - base.B2i32(R&64512 == 55296)
	*I(p.Add(a, v(u(l0))+44)) = r
	*I(p.Add(a, v(u(l0))+28)) = r
	*J(p.Add(a, v(u(l0))+16)) = base.I64_extend_i32_s(r)
	b = f
	goto a
p:
	x = f
	goto q
}
func Fn60792(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var V, b, s, t, c, W, f, w, X, Y, d, x, y, n, z, e i
	var A, Z, aa, ab, ac, C, ad, D, E, k, ae, af, ag, ah, ai, F i
	var aj, ak, al, o, am, an, g, h, G, ao, K, ap, aq, ar, L, as i
	var N, q, at, au, av, O i
	var P, Q, R, aw, ax, l, r, ay, S, T, az, U j
	V = m.G0
	b = V - 16
	m.G0 = b
	P = 1
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = P
	*J(p.Add(a, u(b))) = 4
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if s == 0 {
		U = P
		goto f
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = t
g:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 2))))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 21, 1))))
	if w == 0 {
		goto c
	}
	X = *I(p.Add(a, v(u(c))+8))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+X)), 0, 1))))
	if Y&w == 0 {
		goto c
	}
	Q = *J(p.Add(a, v(u(b))+8))
	R = 1
	*J(p.Add(a, v(u(b))+8)) = Q<<(uint(R)%64) | R ^ Q
a:
	O = c + 28
	if u(O) < u(t+s*28) {
		c = O
		goto g
	}
	az = *J(p.Add(a, v(u(b))+8))
	U = az
f:
	m.G0 = b + 16
	return U
c:
	d = l1 + W
	x = d + f
	y = i(*B(p.Add(a, v(u(c))+20)))
	if y == 1 {
		goto h
	}
	if y == 15 {
		goto i
	}
	if f == 0 {
		goto a
	}
	aw = *J(p.Add(a, v(u(b))+8))
	ax = *J(p.Add(a, u(b)))
	n = d
	l = aw
	r = ax
j:
	ay = j(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	S = (r+l&63)*ay + l<<8 ^ l
	T = r + 3
	z = n + 1
	if u(z) < u(x) {
		n = z
		l = S
		r = T
		goto j
	}
	*J(p.Add(a, u(b))) = T
	*J(p.Add(a, v(u(b))+8)) = S
	goto a
i:
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 22, 1))))
	if o != 1 {
		goto k
	}
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	g = am
l:
	h = *I(p.Add(a, u(c)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 88, 4)))
	if u(G) < 2 {
		q = g
		goto d
	}
	ao = i(*B(p.Add(a, v(u(c))+14)))
	if ao&4 == 0 {
		q = g
		goto d
	}
	K = d + o
	ap = base.I32_div_u_s(f, G)
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 108, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 16, 4)))
	L = m.T0[ar].(func(*base.Module, i, i, i, i) i)(m, h, K, K+g, ap)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	if u(L) < u(g) {
		goto m
	}
	N = g
n:
	q = N
d:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 112, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 40, 4)))
	m.T0[au].(func(*base.Module, i, i, i, i, i))(m, h, d+o, q, b+8, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	goto a
h:
	e = *I(p.Add(a, u(c)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 88, 4)))
	if u(A) < 2 {
		k = f
		goto e
	}
	Z = i(*B(p.Add(a, v(u(c))+14)))
	if Z&4 == 0 {
		k = f
		goto e
	}
	aa = base.I32_div_u_s(f, A)
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 108, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 16, 4)))
	C = m.T0[ac].(func(*base.Module, i, i, i, i) i)(m, e, d, x, aa)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	D = i(*H(p.Add(a, v(u(c))+16)))
	if u(C) < u(D) {
		goto o
	}
	E = D
p:
	k = E
e:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 116, 4)))
	if ae != 1 {
		F = k
		goto q
	}
	af = *I(p.Add(a, v(u(e))+108))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 24, 4)))
	ah = m.T0[ag].(func(*base.Module, i, i, i) i)(m, e, d, k)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	F = ah
q:
	aj = *I(p.Add(a, v(u(e))+112))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 40, 4)))
	m.T0[ak].(func(*base.Module, i, i, i, i, i))(m, e, d, F, b+8, b)
	a = m.M
	al = m.ExcPending
	if al == 0 {
		goto a
	}
b:
	return 0
o:
	E = C
	goto p
k:
	an = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	g = an
	goto l
m:
	N = L
	goto n
}
func Fn61187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, D, c, q, b, E, r, F, G, ab, J, ac, K, d, e, L i
	var ad, N, ae, af, O, ag, ah, s, t, P, Q, R, S, T, w, ai i
	var aj, ak, al, am, an, U, ao, ap, aq, ar, f, g, V, W, X, Y i
	var as, at, h, j, k, l, Z, au, av, aw, ax, ay, x, y, z, A i
	var az, aA, n, aa, o i
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(D) <= u(C) {
		goto g
	}
	c = C
	q = D
h:
	b = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 2))))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 1))))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 21, 1))))
	if r == 0 {
		goto i
	}
	F = 1
	G = *I(p.Add(a, v(u(c))+8))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+G)), 0, 1))))
	J = ab & r
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+G)), 0, 1))))
	if J != ac&r {
		o = F
		goto b
	}
	if J != 0 {
		goto j
	}
i:
	K = *I(p.Add(a, v(u(c))+4))
	d = l2 + K
	e = l1 + K
	L = i(*H(p.Add(a, v(u(c))+14)))
	if L&8 == 0 {
		goto k
	}
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 22, 1))))
	if ad != 1 {
		goto l
	}
	N = 1
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	s = ae
	t = af
	P = d + N
	Q = e + N
m:
	if u(s) < u(b) {
		goto n
	}
	R = b
o:
	if u(t) < u(b) {
		goto p
	}
	S = b
q:
	h = R
	j = P
	k = Q
	l = S
c:
	switch E + -15 {
	case 0, 2:
		goto r
	case 1:
		goto d
	default:
	}
	if E != 1 {
		goto d
	}
r:
	Z = *I(p.Add(a, u(c)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 112, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 12, 4)))
	aw = m.T0[av].(func(*base.Module, i, i, i, i, i) i)(m, Z, k, l, j, h)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto s
	}
	if aw != 0 {
		goto e
	}
	ay = *I(p.Add(a, v(u(l0))+8))
	n = ay
f:
	aa = c + 28
	if u(aa) < u(n) {
		c = aa
		q = n
		goto h
	}
g:
	o = 0
b:
	return o
e:
	return 1
j:
	if l3 == 0 {
		o = F
		goto b
	}
	n = q
	goto f
k:
	if L&32 != 0 {
		goto t
	}
	h = b
	j = d
	k = e
	l = b
	goto c
l:
	O = 2
	ag = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	ah = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
	s = ag
	t = ah
	P = d + O
	Q = e + O
	goto m
n:
	R = s
	goto o
p:
	S = t
	goto q
t:
	T = 0
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 22, 1))))
	switch w + -1 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	default:
		f = T
		g = T
	}
a:
	if u(f) < u(b) {
		goto y
	}
	V = b
z:
	if b != 0 {
		goto A
	}
	W = f
B:
	if u(g) < u(b) {
		goto C
	}
	X = b
D:
	if b != 0 {
		goto E
	}
	Y = g
F:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(d+w)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(e+w)), 0, 4)))
	h = Y
	j = as
	k = at
	l = W
	goto c
x:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = ar
	g = aq
	goto a
w:
	am = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	U = 16
	ao = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	f = ao | ap<<(uint(U)%32)
	g = am | an<<(uint(U)%32)
	goto a
v:
	ak = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	al = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
	f = al
	g = ak
	goto a
u:
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	f = aj
	g = ai
	goto a
y:
	V = f
	goto z
A:
	W = V
	goto B
C:
	X = g
	goto D
E:
	Y = X
	goto F
d:
	if l != h {
		goto e
	}
	x = h
	y = j
	z = k
G:
	if x == 0 {
		n = q
		goto f
	}
	A = 1
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if aA == az {
		x = x + -1
		y = y + A
		z = z + A
		goto G
	}
	o = A
	goto b
s:
	return 0
}
func Fn61210(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var dR, g2, al, g3, q, g4, g5, dS, g6, as, da, t, dT, g7, dU, at i
	var au, g8, dV, e, g, dW, am, g9, ha, db, dX, dY, dZ, dc, d0, dd i
	var d1, d2, d3, de, d4, d5, av, df, d6, d7, d8, d9, aw, ea, eb, dg i
	var ec, ed, ax, ee, dh, ef, eg, eh, ei, ay, ej, ek, el, di, em, en i
	var hb, hc, eo, az, ep, hd, he, eq, dj, er, es, hf, hg, et, dk, eu i
	var hh, hi, ev, aA, ew, hj, ex, hk, hl, ey, dl, hm, hn, ho, ez, eA i
	var hp, eB, hq, hr, eC, eD, hs, ht, hu, dm, eE, aB, aC, aD, aE, dn i
	var aF, eF, eG, aG, aH, aI, aJ, eH, aK, do, eI, aL, aM, aN, aO, dp i
	var aP, eJ, eK, aQ, aR, aS, aT, eL, aU, dq, eM, aV, aW, aX, aY, aZ i
	var a0, a1, a2, a3, a4, hv, dr, eN, A, hw, hx, eO, eP, n, hy, hz i
	var hA, a5, k, l, c, eQ, hB, eR, eS, eT, eU, eV, eW, eX, eY, eZ i
	var e0, e1, e2, e3, e4, e5, a6, e6, e7, e8, ds, a7, e9, fa, dt, fb i
	var hC, hD, fc, fd, fe, a8, ff, fg, fh, fi, du, a9, fj, fk, fl, dv i
	var fm, hE, hF, hG, fn, hH, hI, fo, hJ, fp, hK, hL, fq, dw, fr, hM i
	var hN, fs, dx, ba, ft, dy, fu, dz, bb, fv, hO, dA, hP, hQ, hR, hS i
	var hT, hU, hV, hW, hX, hY, fw, hZ, h0, fx, fy, h1, h2, h3, fz, bc i
	var fA, fB, fC, fD, bd, fE, h4, dB, h5, h6, h7, be, bf, bg, bh, bi i
	var bj, fF, bk, fG, an, bl, bm, bn, fH, fI, ao, fJ, h8, fK, h9, dC i
	var ia, ib, ic, id, bo, bp, bq, br, bs, bt, fL, bu, fM, ap, bv, bw i
	var bx, fN, fO, aq, fP, ie, fQ, ig, dD, ih, ii, ij, ik, by, bz, bA i
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, fR, il, fS, im, fT, in, io i
	var ip, iq, ir, bK, fU, is, it, iu, o, iv, iw, fV, ix, fW, iy, iz i
	var iA, iB, iC, iD, iE, iF, iG, iH, bL i
	var fX, bM, ar, fY, fZ, dE, dF, f0, f1, dG, f2, f3, dH, f4, r, s d
	var f5, f6, dI, bN, ak, f7, dJ, dK, f8, f9, ga, gb, gc, gd d
	var C, bO, bP, bQ, bR, bS, bT, bU, dL, E, ge, gf, F, bV, bW, bX j
	var bY, bZ, b0, b1, gg, G, dM, gh, K, b2, b3, b4, b5, b6, b7, b8 j
	var dN, L, gi, gj, N, b9, ca, cb, cc, cd, ce, cf, gk, O, dO, gl j
	var P, cg, ch, ci, cj, ck, cl, cm, Q, R, cn, co, cp, cq, cr, cs j
	var ct, T, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV j
	var iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, gm, ai j
	var U, V, W, cu, cv, cw, cx, cy, cz, cA, gn, X, gp, w, cB, cC j
	var cD, cE, cF, cG, cH, gq, gr, x, gs, ja, gt, jb, gu, jc, gv, jd j
	var gw, je, gx, jf, jg, gy, jh, ji, jj, jk, jl, jm, jn, Y, Z, aa j
	var cI, cJ, cK, cL, cM, cN, cO, gz, ab, gA, y, cP, cQ, cR, cS, cT j
	var cU, cV, gB, gC, z, gD, jo, gE, jp, gF, jq, gG, jr, gH, js, gI j
	var jt, ju, gJ, jv, jw, jx, jy, jz, jA, jB, ac, ad, ae, cW, cX, cY j
	var cZ, c0, c1, c2, af, ag, c3, c4, c5, c6, c7, c8, c9, ah, gK, jC j
	var gL, jD, gM, jE, gN, jF, gO, jG, gP, jH, gQ, jI, jJ, jK, jL, jM j
	var jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2 j
	var j3, j4, j5, j6, j7, j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, gR j
	var aj, ki, kj j
	var gS, dP, gT, gU, dQ, gV, gW, gX, gY, gZ, g0, g1 f
	dR = 0
	g2 = m.G0
	al = g2 - 16
	m.G0 = al
	g3 = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 10, 2))))
	q = al - (g3+1127)&131056
	m.G0 = q
	g4 = Fn61133(m, l0, l1, l4, 3, q, dR)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto c
	}
	if g4 == 0 {
		goto d
	}
	dS = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if -1 < dS {
		da = dR
		goto h
	}
	g6 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(g6)), 300, 4)))
	if l6 != -1 {
		da = as
		goto h
	}
	if as != 0 {
		t = as
		goto n
	}
	da = as
h:
	if l6 < 0 {
		goto i
	}
	if l6 <= l7 {
		goto i
	}
	t = da
n:
	dT = q + t + 2
	g7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 1, 1))))
	dU = q + dS&255<<8&32512 + g7
	if u(dU) <= u(dT) {
		goto d
	}
	fX = d(0)
	at = dT
	bM = fX
	au = 0
	ar = fX
o:
	g8 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	dV = al + 8
	*J(p.Add(a, base.MemoryEA(m, v(u(dV)), 0, 8))) = 4607182418800017408
	if 1 <= l3 {
		goto p
	}
	fY = d(1)
	dI = fY
	bN = fY
j:
	*D(p.Add(a, u(dV))) = bN
	ak = base.F64_sub(bN, dI)
k:
	if base.F64_eq(ak, d(-1)) != 0 {
		goto d
	}
	f7 = *D(p.Add(a, base.MemoryEA(m, v(u(al)), 8, 8)))
	if au == 0 {
		goto l
	}
	if base.F64_lt(ak, ar) != 0 {
		goto l
	}
	if base.F64_ne(ak, ar) != 0 {
		dJ = bM
		A = au
		dK = ar
		goto m
	}
	if base.F64_lt(f7, bM) == 0 {
		dJ = bM
		A = au
		dK = ar
		goto m
	}
l:
	dJ = f7
	A = at
	dK = ak
m:
	if t != 0 {
		eO = t
		goto q
	}
	hw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	hx = *I(p.Add(a, base.MemoryEA(m, v(u(hw)), 296, 4)))
	eO = hx
q:
	eP = at + l3 + eO
	if u(eP) < u(dU) {
		at = eP
		bM = dJ
		au = A
		ar = dK
		goto o
	}
	n = A - t
	switch t + -1 {
	case 0:
		goto r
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
	default:
		gm = -1
	}
y:
	ai = gm
e:
	hy = Fn61210(m, l0, l1, l2, l3, ai, l5, l6, l7+1)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto c
	}
	switch hy {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
d:
	bL = -1
g:
	m.G0 = al + 16
	return bL
c:
	return 0
i:
	iE = Fn61214(m, l0, l1, l2, l3, q, l5)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto c
	}
	iG = Fn61134(m, l0, l1, l4, 3, q)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto c
	}
	if iG == 0 {
		bL = iE
		goto g
	}
	goto d
p:
	fZ = d(1)
	e = at
	g = l2
	dW = l3
	dE = fZ
	dF = fZ
	am = g8 + 16
B:
	f0 = d(-1)
	g9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(am+5)), 0, 1))))
	if g9 != 0 {
		ak = f0
		goto k
	}
	ha = i(*B(p.Add(a, base.MemoryEA(m, v(u(am+4)), 0, 1))))
	switch ha {
	case 0:
		dI = dE
		bN = dF
		goto j
	default:
		ak = f0
		goto k
	case 2:
		goto C
	case 3:
		goto D
	case 4:
		goto E
	case 5:
		goto F
	case 6:
		goto G
	case 8:
		goto H
	case 9:
		goto I
	case 10:
		goto J
	case 11:
		goto K
	case 12:
		goto L
	case 13:
		goto M
	case 14:
		goto N
	}
O:
	dI = f5
	bN = f6
	goto j
a:
	f5 = base.F64_mul(dE, s)
	f6 = base.F64_mul(dF, r)
	hv = i(*H(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 2))))
	dr = hv << 1
	eN = dW - dr
	if 0 < eN {
		e = e + dr
		g = g + dr
		dW = eN
		dE = f5
		dF = f6
		am = am + 56
		goto B
	}
	goto O
G:
	P = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	cg = 56
	ch = 65280
	ci = 40
	cj = 16711680
	ck = 24
	cl = 4278190080
	cm = 8
	f1 = base.F64_reinterpret_i64(P<<(uint(cg)%64) | P&ch<<(uint(ci)%64) | (P&cj<<(uint(ck)%64) | P&cl<<(uint(cm)%64)) | (j(v(P)>>(uint(cm)%64))&cl | j(v(P)>>(uint(ck)%64))&cj | (j(v(P)>>(uint(ci)%64))&ch | j(v(P)>>(uint(cg)%64)))))
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	dG = base.F64_reinterpret_i64(Q<<(uint(cg)%64) | Q&ch<<(uint(ci)%64) | (Q&cj<<(uint(ck)%64) | Q&cl<<(uint(cm)%64)) | (j(v(Q)>>(uint(cm)%64))&cl | j(v(Q)>>(uint(ck)%64))&cj | (j(v(Q)>>(uint(ci)%64))&ch | j(v(Q)>>(uint(cg)%64)))))
	if base.F64_lt(dG, f1) != 0 {
		goto P
	}
	f2 = dG
Q:
	R = *J(p.Add(a, u(g)))
	cn = 56
	co = 65280
	cp = 40
	cq = 16711680
	cr = 24
	cs = 4278190080
	ct = 8
	f3 = base.F64_reinterpret_i64(R<<(uint(cn)%64) | R&co<<(uint(cp)%64) | (R&cq<<(uint(cr)%64) | R&cs<<(uint(ct)%64)) | (j(v(R)>>(uint(ct)%64))&cs | j(v(R)>>(uint(cr)%64))&cq | (j(v(R)>>(uint(cp)%64))&co | j(v(R)>>(uint(cn)%64)))))
	T = *J(p.Add(a, u(e)))
	dH = base.F64_reinterpret_i64(T<<(uint(cn)%64) | T&co<<(uint(cp)%64) | (T&cq<<(uint(cr)%64) | T&cs<<(uint(ct)%64)) | (j(v(T)>>(uint(ct)%64))&cs | j(v(T)>>(uint(cr)%64))&cq | (j(v(T)>>(uint(cp)%64))&co | j(v(T)>>(uint(cn)%64)))))
	if base.F64_lt(f3, dH) != 0 {
		goto R
	}
	f4 = dH
S:
	r = base.F64_sub(f2, f4)
	s = base.F64_sub(dG, dH)
	goto a
F:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	aW = 24
	aX = 65280
	aY = 8
	gS = base.F32_reinterpret_i32(aV<<(uint(aW)%32) | aV&aX<<(uint(aY)%32) | (i(u(aV)>>(uint(aY)%32))&aX | i(u(aV)>>(uint(aW)%32))))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	dP = base.F32_reinterpret_i32(aZ<<(uint(aW)%32) | aZ&aX<<(uint(aY)%32) | (i(u(aZ)>>(uint(aY)%32))&aX | i(u(aZ)>>(uint(aW)%32))))
	if base.F32_lt(dP, gS) != 0 {
		goto T
	}
	gT = dP
U:
	a0 = *I(p.Add(a, u(g)))
	a1 = 24
	a2 = 65280
	a3 = 8
	gU = base.F32_reinterpret_i32(a0<<(uint(a1)%32) | a0&a2<<(uint(a3)%32) | (i(u(a0)>>(uint(a3)%32))&a2 | i(u(a0)>>(uint(a1)%32))))
	a4 = *I(p.Add(a, u(e)))
	dQ = base.F32_reinterpret_i32(a4<<(uint(a1)%32) | a4&a2<<(uint(a3)%32) | (i(u(a4)>>(uint(a3)%32))&a2 | i(u(a4)>>(uint(a1)%32))))
	if base.F32_lt(gU, dQ) != 0 {
		goto V
	}
	gV = dQ
W:
	r = base.F64_sub(base.F64_promote_f32(gT), base.F64_promote_f32(gV))
	s = base.F64_sub(base.F64_promote_f32(dP), base.F64_promote_f32(dQ))
	goto a
K:
	K = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	b2 = 56
	b3 = 65280
	b4 = 40
	b5 = 16711680
	b6 = 24
	b7 = 4278190080
	b8 = 8
	dN = K<<(uint(b2)%64) | K&b3<<(uint(b4)%64) | (K&b5<<(uint(b6)%64) | K&b7<<(uint(b8)%64)) | (j(v(K)>>(uint(b8)%64))&b7 | j(v(K)>>(uint(b6)%64))&b5 | (j(v(K)>>(uint(b4)%64))&b3 | j(v(K)>>(uint(b2)%64))))
	L = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	gi = L<<(uint(b2)%64) | L&b3<<(uint(b4)%64) | (L&b5<<(uint(b6)%64) | L&b7<<(uint(b8)%64)) | (j(v(L)>>(uint(b8)%64))&b7 | j(v(L)>>(uint(b6)%64))&b5 | (j(v(L)>>(uint(b4)%64))&b3 | j(v(L)>>(uint(b2)%64))))
	if gi < dN {
		goto X
	}
	gj = gi
Y:
	N = *J(p.Add(a, u(g)))
	b9 = 56
	ca = 65280
	cb = 40
	cc = 16711680
	cd = 24
	ce = 4278190080
	cf = 8
	gk = N<<(uint(b9)%64) | N&ca<<(uint(cb)%64) | (N&cc<<(uint(cd)%64) | N&ce<<(uint(cf)%64)) | (j(v(N)>>(uint(cf)%64))&ce | j(v(N)>>(uint(cd)%64))&cc | (j(v(N)>>(uint(cb)%64))&ca | j(v(N)>>(uint(b9)%64))))
	O = *J(p.Add(a, u(e)))
	dO = O<<(uint(b9)%64) | O&ca<<(uint(cb)%64) | (O&cc<<(uint(cd)%64) | O&ce<<(uint(cf)%64)) | (j(v(O)>>(uint(cf)%64))&ce | j(v(O)>>(uint(cd)%64))&cc | (j(v(O)>>(uint(cb)%64))&ca | j(v(O)>>(uint(b9)%64))))
	if gk < dO {
		goto Z
	}
	gl = dO
aa:
	r = base.F64_sub(base.F64_convert_i64_s(gj), base.F64_convert_i64_s(gl))
	s = base.F64_sub(base.F64_convert_i64_s(dN), base.F64_convert_i64_s(dO))
	goto a
J:
	C = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	bO = 56
	bP = 65280
	bQ = 40
	bR = 16711680
	bS = 24
	bT = 4278190080
	bU = 8
	dL = C<<(uint(bO)%64) | C&bP<<(uint(bQ)%64) | (C&bR<<(uint(bS)%64) | C&bT<<(uint(bU)%64)) | (j(v(C)>>(uint(bU)%64))&bT | j(v(C)>>(uint(bS)%64))&bR | (j(v(C)>>(uint(bQ)%64))&bP | j(v(C)>>(uint(bO)%64))))
	E = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	ge = E<<(uint(bO)%64) | E&bP<<(uint(bQ)%64) | (E&bR<<(uint(bS)%64) | E&bT<<(uint(bU)%64)) | (j(v(E)>>(uint(bU)%64))&bT | j(v(E)>>(uint(bS)%64))&bR | (j(v(E)>>(uint(bQ)%64))&bP | j(v(E)>>(uint(bO)%64))))
	if ge < dL {
		goto ab
	}
	gf = ge
ac:
	F = *J(p.Add(a, u(g)))
	bV = 56
	bW = 65280
	bX = 40
	bY = 16711680
	bZ = 24
	b0 = 4278190080
	b1 = 8
	gg = F<<(uint(bV)%64) | F&bW<<(uint(bX)%64) | (F&bY<<(uint(bZ)%64) | F&b0<<(uint(b1)%64)) | (j(v(F)>>(uint(b1)%64))&b0 | j(v(F)>>(uint(bZ)%64))&bY | (j(v(F)>>(uint(bX)%64))&bW | j(v(F)>>(uint(bV)%64))))
	G = *J(p.Add(a, u(e)))
	dM = G<<(uint(bV)%64) | G&bW<<(uint(bX)%64) | (G&bY<<(uint(bZ)%64) | G&b0<<(uint(b1)%64)) | (j(v(G)>>(uint(b1)%64))&b0 | j(v(G)>>(uint(bZ)%64))&bY | (j(v(G)>>(uint(bX)%64))&bW | j(v(G)>>(uint(bV)%64))))
	if gg < dM {
		goto ad
	}
	gh = dM
ae:
	r = base.F64_sub(base.F64_convert_i64_s(gf), base.F64_convert_i64_s(gh))
	s = base.F64_sub(base.F64_convert_i64_s(dL), base.F64_convert_i64_s(dM))
	goto a
I:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	aM = 24
	aN = 65280
	aO = 8
	dp = aL<<(uint(aM)%32) | aL&aN<<(uint(aO)%32) | (i(u(aL)>>(uint(aO)%32))&aN | i(u(aL)>>(uint(aM)%32)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	eJ = aP<<(uint(aM)%32) | aP&aN<<(uint(aO)%32) | (i(u(aP)>>(uint(aO)%32))&aN | i(u(aP)>>(uint(aM)%32)))
	if u(eJ) < u(dp) {
		goto af
	}
	eK = eJ
ag:
	aQ = *I(p.Add(a, u(g)))
	aR = 24
	aS = 65280
	aT = 8
	eL = aQ<<(uint(aR)%32) | aQ&aS<<(uint(aT)%32) | (i(u(aQ)>>(uint(aT)%32))&aS | i(u(aQ)>>(uint(aR)%32)))
	aU = *I(p.Add(a, u(e)))
	dq = aU<<(uint(aR)%32) | aU&aS<<(uint(aT)%32) | (i(u(aU)>>(uint(aT)%32))&aS | i(u(aU)>>(uint(aR)%32)))
	if u(eL) < u(dq) {
		goto ah
	}
	eM = dq
ai:
	r = base.F64_sub(base.F64_convert_i32_u(eK), base.F64_convert_i32_u(eM))
	s = base.F64_sub(base.F64_convert_i32_u(dp), base.F64_convert_i32_u(dq))
	goto a
E:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	aC = 24
	aD = 65280
	aE = 8
	dn = aB<<(uint(aC)%32) | aB&aD<<(uint(aE)%32) | (i(u(aB)>>(uint(aE)%32))&aD | i(u(aB)>>(uint(aC)%32)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	eF = aF<<(uint(aC)%32) | aF&aD<<(uint(aE)%32) | (i(u(aF)>>(uint(aE)%32))&aD | i(u(aF)>>(uint(aC)%32)))
	if eF < dn {
		goto aj
	}
	eG = eF
ak:
	aG = *I(p.Add(a, u(g)))
	aH = 24
	aI = 65280
	aJ = 8
	eH = aG<<(uint(aH)%32) | aG&aI<<(uint(aJ)%32) | (i(u(aG)>>(uint(aJ)%32))&aI | i(u(aG)>>(uint(aH)%32)))
	aK = *I(p.Add(a, u(e)))
	do = aK<<(uint(aH)%32) | aK&aI<<(uint(aJ)%32) | (i(u(aK)>>(uint(aJ)%32))&aI | i(u(aK)>>(uint(aH)%32)))
	if eH < do {
		goto al
	}
	eI = do
am:
	r = base.F64_sub(base.F64_convert_i32_s(eG), base.F64_convert_i32_s(eI))
	s = base.F64_sub(base.F64_convert_i32_s(dn), base.F64_convert_i32_s(do))
	goto a
M:
	hj = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))))
	ex = 8
	hk = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 5, 1))))
	hl = i(*B(p.Add(a, v(u(e))+3)))
	ey = 16
	dl = hj<<(uint(ex)%32) | hk | hl<<(uint(ey)%32)
	hm = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 1))))
	hn = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 5, 1))))
	ho = i(*B(p.Add(a, v(u(g))+3)))
	ez = hm<<(uint(ex)%32) | hn | ho<<(uint(ey)%32)
	if u(ez) < u(dl) {
		goto an
	}
	eA = ez
ao:
	hp = i(*B(p.Add(a, v(u(g))+1)))
	eB = 8
	hq = i(*B(p.Add(a, v(u(g))+2)))
	hr = i(*B(p.Add(a, u(g))))
	eC = 16
	eD = hp<<(uint(eB)%32) | hq | hr<<(uint(eC)%32)
	hs = i(*B(p.Add(a, v(u(e))+1)))
	ht = i(*B(p.Add(a, v(u(e))+2)))
	hu = i(*B(p.Add(a, u(e))))
	dm = hs<<(uint(eB)%32) | ht | hu<<(uint(eC)%32)
	if u(eD) < u(dm) {
		goto ap
	}
	eE = dm
aq:
	r = base.F64_convert_i32_s(eA - eE)
	s = base.F64_convert_i32_s(dl - dm)
	goto a
L:
	en = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))))
	hb = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 5, 1))))
	hc = i(*B(p.Add(a, v(u(e))+4)))
	eo = en&255<<16 | hb | hc<<8
	if en < 0 {
		goto ar
	}
	az = eo
as:
	ep = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 3, 1))))
	hd = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 5, 1))))
	he = i(*B(p.Add(a, v(u(g))+4)))
	eq = ep&255<<16 | hd | he<<8
	if ep < 0 {
		goto at
	}
	dj = eq
au:
	if dj < az {
		goto av
	}
	er = dj
aw:
	es = i(*S(p.Add(a, u(g))))
	hf = i(*B(p.Add(a, v(u(g))+2)))
	hg = i(*B(p.Add(a, v(u(g))+1)))
	et = es&255<<16 | hf | hg<<8
	if es < 0 {
		goto ax
	}
	dk = et
ay:
	eu = i(*S(p.Add(a, u(e))))
	hh = i(*B(p.Add(a, v(u(e))+2)))
	hi = i(*B(p.Add(a, v(u(e))+1)))
	ev = eu&255<<16 | hh | hi<<8
	if eu < 0 {
		goto az
	}
	aA = ev
aA:
	if dk < aA {
		goto aB
	}
	ew = aA
aC:
	r = base.F64_sub(base.F64_convert_i32_s(er), base.F64_convert_i32_s(ew))
	s = base.F64_convert_i32_s(az - aA)
	goto a
H:
	ed = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 2))))
	ax = 8
	ee = 65535
	dh = (ed<<(uint(ax)%32) | i(u(ed)>>(uint(ax)%32))) & ee
	ef = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 2))))
	eg = (ef<<(uint(ax)%32) | i(u(ef)>>(uint(ax)%32))) & ee
	if u(eg) < u(dh) {
		goto aD
	}
	eh = eg
aE:
	ei = i(*H(p.Add(a, u(g))))
	ay = 8
	ej = 65535
	ek = (ei<<(uint(ay)%32) | i(u(ei)>>(uint(ay)%32))) & ej
	el = i(*H(p.Add(a, u(e))))
	di = (el<<(uint(ay)%32) | i(u(el)>>(uint(ay)%32))) & ej
	if u(ek) < u(di) {
		goto aF
	}
	em = di
aG:
	r = base.F64_sub(base.F64_convert_i32_u(eh), base.F64_convert_i32_u(em))
	s = base.F64_sub(base.F64_convert_i32_u(dh), base.F64_convert_i32_u(di))
	goto a
D:
	d5 = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 2))))
	av = 8
	df = base.I32_extend16_s(d5<<(uint(av)%32) | i(u(d5)>>(uint(av)%32)))
	d6 = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 2))))
	d7 = base.I32_extend16_s(d6<<(uint(av)%32) | i(u(d6)>>(uint(av)%32)))
	if d7 < df {
		goto aH
	}
	d8 = d7
aI:
	d9 = i(*H(p.Add(a, u(g))))
	aw = 8
	ea = base.I32_extend16_s(d9<<(uint(aw)%32) | i(u(d9)>>(uint(aw)%32)))
	eb = i(*H(p.Add(a, u(e))))
	dg = base.I32_extend16_s(eb<<(uint(aw)%32) | i(u(eb)>>(uint(aw)%32)))
	if ea < dg {
		goto aJ
	}
	ec = dg
aK:
	r = base.F64_sub(base.F64_convert_i32_s(d8), base.F64_convert_i32_s(ec))
	s = base.F64_sub(base.F64_convert_i32_s(df), base.F64_convert_i32_s(dg))
	goto a
C:
	dd = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	d1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))))
	if u(d1) < u(dd) {
		goto aL
	}
	d2 = d1
aM:
	d3 = i(*B(p.Add(a, u(g))))
	de = i(*B(p.Add(a, u(e))))
	if u(d3) < u(de) {
		goto aN
	}
	d4 = de
aO:
	r = base.F64_sub(base.F64_convert_i32_u(d2), base.F64_convert_i32_u(d4))
	s = base.F64_sub(base.F64_convert_i32_u(dd), base.F64_convert_i32_u(de))
	goto a
N:
	db = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	dX = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))))
	if dX < db {
		goto aP
	}
	dY = dX
aQ:
	dZ = i(*S(p.Add(a, u(g))))
	dc = i(*S(p.Add(a, u(e))))
	if dZ < dc {
		goto aR
	}
	d0 = dc
aS:
	r = base.F64_sub(base.F64_convert_i32_s(dY), base.F64_convert_i32_s(d0))
	s = base.F64_sub(base.F64_convert_i32_s(db), base.F64_convert_i32_s(dc))
	goto a
aP:
	dY = db
	goto aQ
aR:
	d0 = dZ
	goto aS
aL:
	d2 = dd
	goto aM
aN:
	d4 = d3
	goto aO
aH:
	d8 = df
	goto aI
aJ:
	ec = ea
	goto aK
aD:
	eh = dh
	goto aE
aF:
	em = ek
	goto aG
ar:
	az = eo | -16777216
	goto as
at:
	dj = eq | -16777216
	goto au
av:
	er = az
	goto aw
ax:
	dk = et | -16777216
	goto ay
az:
	aA = ev | -16777216
	goto aA
aB:
	ew = dk
	goto aC
an:
	eA = dl
	goto ao
ap:
	eE = eD
	goto aq
aj:
	eG = dn
	goto ak
al:
	eI = eH
	goto am
af:
	eK = dp
	goto ag
ah:
	eM = eL
	goto ai
ab:
	gf = dL
	goto ac
ad:
	gh = gg
	goto ae
X:
	gj = dN
	goto Y
Z:
	gl = gk
	goto aa
T:
	gT = gS
	goto U
V:
	gV = gU
	goto W
P:
	f2 = f1
	goto Q
R:
	f4 = f3
	goto S
A:
	iu = i(*H(p.Add(a, v(u(l1))+10)))
	o = A - t
	switch t + -1 {
	case 0:
		goto aT
	case 1:
		goto aU
	case 2:
		goto aV
	case 3:
		goto aW
	case 4:
		goto aX
	case 5:
		goto aY
	case 6:
		goto aZ
	default:
		gR = -1
	}
a0:
	aj = gR
f:
	iv = Fn61216(m, l0, l1, A, l3, aj)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto c
	}
	if iv != 0 {
		goto d
	}
	fV = q + iu
	ki = *J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	Fn61157(m, l0, fV, ki)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto c
	}
	fW = fV + t
	kj = *J(p.Add(a, u(l5)))
	iy = Fn61216(m, l0, l1, fW, l3, kj)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto c
	}
	if iy != 0 {
		goto d
	}
	iA = Fn61214(m, l0, l1, fW, l3, q, l5)
	a = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto c
	}
	iC = Fn61134(m, l0, l1, l4, 3, q)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto c
	}
	if iC != 0 {
		goto d
	}
	bL = iA
	goto g
z:
	hA = *I(p.Add(a, v(u(l1))+32))
	if 1 <= l3 {
		goto a1
	}
a2:
	is = Fn61134(m, l0, l1, l4, 3, q)
	a = m.M
	it = m.ExcPending
	if it != 0 {
		goto c
	}
	if is != 0 {
		goto d
	}
	bL = 0
	goto g
r:
	i9 = j(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	gm = i9 << 10
	goto y
s:
	i7 = j(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	i8 = j(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 1, 1))))
	ai = i7<<18 | i8<<10
	goto e
t:
	i4 = j(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 1, 1))))
	i5 = j(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 2, 1))))
	i6 = j(*B(p.Add(a, u(n))))
	ai = i4<<18 | i5<<10 | i6<<26
	goto e
u:
	i0 = j(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 2, 1))))
	i1 = j(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 3, 1))))
	i2 = j(*B(p.Add(a, v(u(n))+1)))
	i3 = j(*B(p.Add(a, u(n))))
	ai = i0<<18 | i1<<10 | i2<<26 | i3<<34
	goto e
v:
	iV = j(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 3, 1))))
	iW = j(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 1))))
	iX = j(*B(p.Add(a, v(u(n))+2)))
	iY = j(*B(p.Add(a, v(u(n))+1)))
	iZ = j(*B(p.Add(a, u(n))))
	ai = iV<<18 | iW<<10 | iX<<26 | iY<<34 | iZ<<42
	goto e
w:
	iP = j(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 1))))
	iQ = j(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 5, 1))))
	iR = j(*B(p.Add(a, v(u(n))+3)))
	iS = j(*B(p.Add(a, v(u(n))+2)))
	iT = j(*B(p.Add(a, v(u(n))+1)))
	iU = j(*B(p.Add(a, u(n))))
	ai = iP<<18 | iQ<<10 | iR<<26 | iS<<34 | iT<<42 | iU<<50
	goto e
x:
	iI = j(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 5, 1))))
	iJ = j(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 6, 1))))
	iK = j(*B(p.Add(a, v(u(n))+4)))
	iL = j(*B(p.Add(a, v(u(n))+3)))
	iM = j(*B(p.Add(a, v(u(n))+2)))
	iN = j(*B(p.Add(a, v(u(n))+1)))
	iO = j(*B(p.Add(a, u(n))))
	ai = iI<<18 | iJ<<10 | iK<<26 | iL<<34 | iM<<42 | iN<<50 | iO<<58
	goto e
a1:
	a5 = hA + 16
	k = A
	l = l2
	c = A
	eQ = l3
a3:
	hB = i(*B(p.Add(a, base.MemoryEA(m, v(u(a5+4)), 0, 1))))
	switch hB {
	case 0:
	default:
	case 2:
		goto a4
	case 3:
		goto a5
	case 4:
		goto a6
	case 5:
		goto a7
	case 6:
		goto a8
	case 8:
		goto a9
	case 9:
		goto ba
	case 10:
		goto bb
	case 11:
		goto bc
	case 12:
		goto bd
	case 13:
		goto be
	case 14:
		goto bf
	}
bg:
	goto a2
b:
	ir = i(*H(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 2))))
	bK = ir << 1
	fU = eQ - bK
	if 0 < fU {
		a5 = a5 + 56
		k = k + bK
		l = l + bK
		c = c + bK
		eQ = fU
		goto a3
	}
	goto bg
a8:
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	cW = 56
	cX = 65280
	cY = 40
	cZ = 16711680
	c0 = 24
	c1 = 4278190080
	c2 = 8
	f8 = base.F64_reinterpret_i64(ae<<(uint(cW)%64) | ae&cX<<(uint(cY)%64) | (ae&cZ<<(uint(c0)%64) | ae&c1<<(uint(c2)%64)) | (j(v(ae)>>(uint(c2)%64))&c1 | j(v(ae)>>(uint(c0)%64))&cZ | (j(v(ae)>>(uint(cY)%64))&cX | j(v(ae)>>(uint(cW)%64)))))
	af = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	f9 = base.F64_reinterpret_i64(af<<(uint(cW)%64) | af&cX<<(uint(cY)%64) | (af&cZ<<(uint(c0)%64) | af&c1<<(uint(c2)%64)) | (j(v(af)>>(uint(c2)%64))&c1 | j(v(af)>>(uint(c0)%64))&cZ | (j(v(af)>>(uint(cY)%64))&cX | j(v(af)>>(uint(cW)%64)))))
	if base.F64_lt(f9, f8) != 0 {
		goto bh
	}
	ga = f9
bi:
	ag = base.I64_reinterpret_f64(ga)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(ag)
	c3 = 56
	c4 = 65280
	c5 = 40
	c6 = 16711680
	c7 = 24
	c8 = 4278190080
	c9 = 8
	gb = base.F64_reinterpret_i64(ac<<(uint(c3)%64) | ac&c4<<(uint(c5)%64) | (ac&c6<<(uint(c7)%64) | ac&c8<<(uint(c9)%64)) | (j(v(ac)>>(uint(c9)%64))&c8 | j(v(ac)>>(uint(c7)%64))&c6 | (j(v(ac)>>(uint(c5)%64))&c4 | j(v(ac)>>(uint(c3)%64)))))
	gc = base.F64_reinterpret_i64(ad<<(uint(c3)%64) | ad&c4<<(uint(c5)%64) | (ad&c6<<(uint(c7)%64) | ad&c8<<(uint(c9)%64)) | (j(v(ad)>>(uint(c9)%64))&c8 | j(v(ad)>>(uint(c7)%64))&c6 | (j(v(ad)>>(uint(c5)%64))&c4 | j(v(ad)>>(uint(c3)%64)))))
	if base.F64_lt(gb, gc) != 0 {
		goto bj
	}
	gd = gc
bk:
	ah = base.I64_reinterpret_f64(gd)
	*B(p.Add(a, v(u(c))+7)) = b(ah)
	gK = 8
	jC = j(v(ag) >> (uint(gK) % 64))
	*B(p.Add(a, v(u(c))+14)) = b(jC)
	gL = 16
	jD = j(v(ag) >> (uint(gL) % 64))
	*B(p.Add(a, v(u(c))+13)) = b(jD)
	gM = 24
	jE = j(v(ag) >> (uint(gM) % 64))
	*B(p.Add(a, v(u(c))+12)) = b(jE)
	gN = 32
	jF = j(v(ag) >> (uint(gN) % 64))
	*B(p.Add(a, v(u(c))+11)) = b(jF)
	gO = 40
	jG = j(v(ag) >> (uint(gO) % 64))
	*B(p.Add(a, v(u(c))+10)) = b(jG)
	gP = 48
	jH = j(v(ag) >> (uint(gP) % 64))
	*B(p.Add(a, v(u(c))+9)) = b(jH)
	gQ = 56
	jI = j(v(ag) >> (uint(gQ) % 64))
	*B(p.Add(a, v(u(c))+8)) = b(jI)
	jJ = j(v(ah) >> (uint(gK) % 64))
	*B(p.Add(a, v(u(c))+6)) = b(jJ)
	jK = j(v(ah) >> (uint(gL) % 64))
	*B(p.Add(a, v(u(c))+5)) = b(jK)
	jL = j(v(ah) >> (uint(gM) % 64))
	*B(p.Add(a, v(u(c))+4)) = b(jL)
	jM = j(v(ah) >> (uint(gN) % 64))
	*B(p.Add(a, v(u(c))+3)) = b(jM)
	jN = j(v(ah) >> (uint(gO) % 64))
	*B(p.Add(a, v(u(c))+2)) = b(jN)
	jO = j(v(ah) >> (uint(gP) % 64))
	*B(p.Add(a, v(u(c))+1)) = b(jO)
	jP = j(v(ah) >> (uint(gQ) % 64))
	*B(p.Add(a, u(c))) = b(jP)
	goto b
a7:
	by = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	bB = 24
	bC = 65280
	bD = 8
	gW = base.F32_reinterpret_i32(bA<<(uint(bB)%32) | bA&bC<<(uint(bD)%32) | (i(u(bA)>>(uint(bD)%32))&bC | i(u(bA)>>(uint(bB)%32))))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	gX = base.F32_reinterpret_i32(bE<<(uint(bB)%32) | bE&bC<<(uint(bD)%32) | (i(u(bE)>>(uint(bD)%32))&bC | i(u(bE)>>(uint(bB)%32))))
	if base.F32_lt(gX, gW) != 0 {
		goto bl
	}
	gY = gX
bm:
	bF = base.I32_reinterpret_f32(gY)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 7, 1))) = b(bF)
	bG = 24
	bH = 65280
	bI = 8
	gZ = base.F32_reinterpret_i32(by<<(uint(bG)%32) | by&bH<<(uint(bI)%32) | (i(u(by)>>(uint(bI)%32))&bH | i(u(by)>>(uint(bG)%32))))
	g0 = base.F32_reinterpret_i32(bz<<(uint(bG)%32) | bz&bH<<(uint(bI)%32) | (i(u(bz)>>(uint(bI)%32))&bH | i(u(bz)>>(uint(bG)%32))))
	if base.F32_lt(gZ, g0) != 0 {
		goto bn
	}
	g1 = g0
bo:
	bJ = base.I32_reinterpret_f32(g1)
	*B(p.Add(a, v(u(c))+3)) = b(bJ)
	fR = 8
	il = i(u(bF) >> (uint(fR) % 32))
	*B(p.Add(a, v(u(c))+6)) = b(il)
	fS = 16
	im = i(u(bF) >> (uint(fS) % 32))
	*B(p.Add(a, v(u(c))+5)) = b(im)
	fT = 24
	in = i(u(bF) >> (uint(fT) % 32))
	*B(p.Add(a, v(u(c))+4)) = b(in)
	io = i(u(bJ) >> (uint(fR) % 32))
	*B(p.Add(a, v(u(c))+2)) = b(io)
	ip = i(u(bJ) >> (uint(fS) % 32))
	*B(p.Add(a, v(u(c))+1)) = b(ip)
	iq = i(u(bJ) >> (uint(fT) % 32))
	*B(p.Add(a, u(c))) = b(iq)
	goto b
bc:
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	aa = *J(p.Add(a, u(l)))
	cI = 56
	cJ = 65280
	cK = 40
	cL = 16711680
	cM = 24
	cN = 4278190080
	cO = 8
	gz = aa<<(uint(cI)%64) | aa&cJ<<(uint(cK)%64) | (aa&cL<<(uint(cM)%64) | aa&cN<<(uint(cO)%64)) | (j(v(aa)>>(uint(cO)%64))&cN | j(v(aa)>>(uint(cM)%64))&cL | (j(v(aa)>>(uint(cK)%64))&cJ | j(v(aa)>>(uint(cI)%64))))
	ab = *J(p.Add(a, u(k)))
	gA = ab<<(uint(cI)%64) | ab&cJ<<(uint(cK)%64) | (ab&cL<<(uint(cM)%64) | ab&cN<<(uint(cO)%64)) | (j(v(ab)>>(uint(cO)%64))&cN | j(v(ab)>>(uint(cM)%64))&cL | (j(v(ab)>>(uint(cK)%64))&cJ | j(v(ab)>>(uint(cI)%64))))
	if v(gz) < v(gA) {
		goto bp
	}
	y = gA
bq:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 7, 1))) = b(y)
	cP = 56
	cQ = 65280
	cR = 40
	cS = 16711680
	cT = 24
	cU = 4278190080
	cV = 8
	gB = Y<<(uint(cP)%64) | Y&cQ<<(uint(cR)%64) | (Y&cS<<(uint(cT)%64) | Y&cU<<(uint(cV)%64)) | (j(v(Y)>>(uint(cV)%64))&cU | j(v(Y)>>(uint(cT)%64))&cS | (j(v(Y)>>(uint(cR)%64))&cQ | j(v(Y)>>(uint(cP)%64))))
	gC = Z<<(uint(cP)%64) | Z&cQ<<(uint(cR)%64) | (Z&cS<<(uint(cT)%64) | Z&cU<<(uint(cV)%64)) | (j(v(Z)>>(uint(cV)%64))&cU | j(v(Z)>>(uint(cT)%64))&cS | (j(v(Z)>>(uint(cR)%64))&cQ | j(v(Z)>>(uint(cP)%64))))
	if v(gC) < v(gB) {
		goto br
	}
	z = gC
bs:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(z)
	gD = 40
	jo = j(v(y) >> (uint(gD) % 64))
	*B(p.Add(a, v(u(c))+2)) = b(jo)
	gE = 32
	jp = j(v(y) >> (uint(gE) % 64))
	*B(p.Add(a, v(u(c))+3)) = b(jp)
	gF = 48
	jq = j(v(y) >> (uint(gF) % 64))
	*B(p.Add(a, v(u(c))+1)) = b(jq)
	gG = 56
	jr = j(v(y) >> (uint(gG) % 64))
	*B(p.Add(a, u(c))) = b(jr)
	gH = 8
	js = j(v(y) >> (uint(gH) % 64))
	*B(p.Add(a, v(u(c))+6)) = b(js)
	gI = 16
	jt = j(v(y) >> (uint(gI) % 64))
	*B(p.Add(a, v(u(c))+5)) = b(jt)
	ju = j(v(z) >> (uint(gE) % 64))
	*B(p.Add(a, v(u(c))+11)) = b(ju)
	gJ = 24
	jv = j(v(y) >> (uint(gJ) % 64))
	*B(p.Add(a, v(u(c))+4)) = b(jv)
	jw = j(v(z) >> (uint(gD) % 64))
	*B(p.Add(a, v(u(c))+10)) = b(jw)
	jx = j(v(z) >> (uint(gF) % 64))
	*B(p.Add(a, v(u(c))+9)) = b(jx)
	jy = j(v(z) >> (uint(gG) % 64))
	*B(p.Add(a, v(u(c))+8)) = b(jy)
	jz = j(v(z) >> (uint(gH) % 64))
	*B(p.Add(a, v(u(c))+14)) = b(jz)
	jA = j(v(z) >> (uint(gI) % 64))
	*B(p.Add(a, v(u(c))+13)) = b(jA)
	jB = j(v(z) >> (uint(gJ) % 64))
	*B(p.Add(a, v(u(c))+12)) = b(jB)
	goto b
bb:
	U = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	V = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	W = *J(p.Add(a, u(l)))
	cu = 56
	cv = 65280
	cw = 40
	cx = 16711680
	cy = 24
	cz = 4278190080
	cA = 8
	gn = W<<(uint(cu)%64) | W&cv<<(uint(cw)%64) | (W&cx<<(uint(cy)%64) | W&cz<<(uint(cA)%64)) | (j(v(W)>>(uint(cA)%64))&cz | j(v(W)>>(uint(cy)%64))&cx | (j(v(W)>>(uint(cw)%64))&cv | j(v(W)>>(uint(cu)%64))))
	X = *J(p.Add(a, u(k)))
	gp = X<<(uint(cu)%64) | X&cv<<(uint(cw)%64) | (X&cx<<(uint(cy)%64) | X&cz<<(uint(cA)%64)) | (j(v(X)>>(uint(cA)%64))&cz | j(v(X)>>(uint(cy)%64))&cx | (j(v(X)>>(uint(cw)%64))&cv | j(v(X)>>(uint(cu)%64))))
	if gn < gp {
		goto bt
	}
	w = gp
bu:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 7, 1))) = b(w)
	cB = 56
	cC = 65280
	cD = 40
	cE = 16711680
	cF = 24
	cG = 4278190080
	cH = 8
	gq = U<<(uint(cB)%64) | U&cC<<(uint(cD)%64) | (U&cE<<(uint(cF)%64) | U&cG<<(uint(cH)%64)) | (j(v(U)>>(uint(cH)%64))&cG | j(v(U)>>(uint(cF)%64))&cE | (j(v(U)>>(uint(cD)%64))&cC | j(v(U)>>(uint(cB)%64))))
	gr = V<<(uint(cB)%64) | V&cC<<(uint(cD)%64) | (V&cE<<(uint(cF)%64) | V&cG<<(uint(cH)%64)) | (j(v(V)>>(uint(cH)%64))&cG | j(v(V)>>(uint(cF)%64))&cE | (j(v(V)>>(uint(cD)%64))&cC | j(v(V)>>(uint(cB)%64))))
	if gr < gq {
		goto bv
	}
	x = gr
bw:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(x)
	gs = 40
	ja = j(v(w) >> (uint(gs) % 64))
	*B(p.Add(a, v(u(c))+2)) = b(ja)
	gt = 32
	jb = j(v(w) >> (uint(gt) % 64))
	*B(p.Add(a, v(u(c))+3)) = b(jb)
	gu = 48
	jc = j(v(w) >> (uint(gu) % 64))
	*B(p.Add(a, v(u(c))+1)) = b(jc)
	gv = 56
	jd = j(v(w) >> (uint(gv) % 64))
	*B(p.Add(a, u(c))) = b(jd)
	gw = 8
	je = j(v(w) >> (uint(gw) % 64))
	*B(p.Add(a, v(u(c))+6)) = b(je)
	gx = 16
	jf = j(v(w) >> (uint(gx) % 64))
	*B(p.Add(a, v(u(c))+5)) = b(jf)
	jg = j(v(x) >> (uint(gt) % 64))
	*B(p.Add(a, v(u(c))+11)) = b(jg)
	gy = 24
	jh = j(v(w) >> (uint(gy) % 64))
	*B(p.Add(a, v(u(c))+4)) = b(jh)
	ji = j(v(x) >> (uint(gs) % 64))
	*B(p.Add(a, v(u(c))+10)) = b(ji)
	jj = j(v(x) >> (uint(gu) % 64))
	*B(p.Add(a, v(u(c))+9)) = b(jj)
	jk = j(v(x) >> (uint(gv) % 64))
	*B(p.Add(a, v(u(c))+8)) = b(jk)
	jl = j(v(x) >> (uint(gw) % 64))
	*B(p.Add(a, v(u(c))+14)) = b(jl)
	jm = j(v(x) >> (uint(gx) % 64))
	*B(p.Add(a, v(u(c))+13)) = b(jm)
	jn = j(v(x) >> (uint(gy) % 64))
	*B(p.Add(a, v(u(c))+12)) = b(jn)
	goto b
ba:
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	br = 24
	bs = 65280
	bt = 8
	fL = bq<<(uint(br)%32) | bq&bs<<(uint(bt)%32) | (i(u(bq)>>(uint(bt)%32))&bs | i(u(bq)>>(uint(br)%32)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	fM = bu<<(uint(br)%32) | bu&bs<<(uint(bt)%32) | (i(u(bu)>>(uint(bt)%32))&bs | i(u(bu)>>(uint(br)%32)))
	if u(fM) < u(fL) {
		goto bx
	}
	ap = fM
by:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 7, 1))) = b(ap)
	bv = 24
	bw = 65280
	bx = 8
	fN = bo<<(uint(bv)%32) | bo&bw<<(uint(bx)%32) | (i(u(bo)>>(uint(bx)%32))&bw | i(u(bo)>>(uint(bv)%32)))
	fO = bp<<(uint(bv)%32) | bp&bw<<(uint(bx)%32) | (i(u(bp)>>(uint(bx)%32))&bw | i(u(bp)>>(uint(bv)%32)))
	if u(fN) < u(fO) {
		goto bz
	}
	aq = fO
bA:
	fP = 16
	ie = i(u(aq) >> (uint(fP) % 32))
	*B(p.Add(a, v(u(c))+1)) = b(ie)
	fQ = 24
	ig = i(u(aq) >> (uint(fQ) % 32))
	*B(p.Add(a, u(c))) = b(ig)
	dD = 8
	ih = i(u(ap) >> (uint(dD) % 32))
	*B(p.Add(a, v(u(c))+6)) = b(ih)
	ii = i(u(ap) >> (uint(fP) % 32))
	*B(p.Add(a, v(u(c))+5)) = b(ii)
	ij = i(u(ap) >> (uint(fQ) % 32))
	*B(p.Add(a, v(u(c))+4)) = b(ij)
	ik = aq<<(uint(dD)%32) | i(u(aq&65280)>>(uint(dD)%32))
	*H(p.Add(a, v(u(c))+2)) = h(ik)
	goto b
a6:
	be = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	bh = 24
	bi = 65280
	bj = 8
	fF = bg<<(uint(bh)%32) | bg&bi<<(uint(bj)%32) | (i(u(bg)>>(uint(bj)%32))&bi | i(u(bg)>>(uint(bh)%32)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	fG = bk<<(uint(bh)%32) | bk&bi<<(uint(bj)%32) | (i(u(bk)>>(uint(bj)%32))&bi | i(u(bk)>>(uint(bh)%32)))
	if fG < fF {
		goto bB
	}
	an = fG
bC:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 7, 1))) = b(an)
	bl = 24
	bm = 65280
	bn = 8
	fH = be<<(uint(bl)%32) | be&bm<<(uint(bn)%32) | (i(u(be)>>(uint(bn)%32))&bm | i(u(be)>>(uint(bl)%32)))
	fI = bf<<(uint(bl)%32) | bf&bm<<(uint(bn)%32) | (i(u(bf)>>(uint(bn)%32))&bm | i(u(bf)>>(uint(bl)%32)))
	if fH < fI {
		goto bD
	}
	ao = fI
bE:
	fJ = 16
	h8 = i(u(ao) >> (uint(fJ) % 32))
	*B(p.Add(a, v(u(c))+1)) = b(h8)
	fK = 24
	h9 = i(u(ao) >> (uint(fK) % 32))
	*B(p.Add(a, u(c))) = b(h9)
	dC = 8
	ia = i(u(an) >> (uint(dC) % 32))
	*B(p.Add(a, v(u(c))+6)) = b(ia)
	ib = i(u(an) >> (uint(fJ) % 32))
	*B(p.Add(a, v(u(c))+5)) = b(ib)
	ic = i(u(an) >> (uint(fK) % 32))
	*B(p.Add(a, v(u(c))+4)) = b(ic)
	id = ao<<(uint(dC)%32) | i(u(ao&65280)>>(uint(dC)%32))
	*H(p.Add(a, v(u(c))+2)) = h(id)
	goto b
be:
	hS = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 2, 1))))
	hT = i(*B(p.Add(a, v(u(l))+1)))
	hU = i(*B(p.Add(a, u(l))))
	hV = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 2, 1))))
	hW = i(*B(p.Add(a, v(u(k))+1)))
	hX = i(*B(p.Add(a, u(k))))
	hY = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 1))))
	fw = 8
	hZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 5, 1))))
	h0 = i(*B(p.Add(a, v(u(k))+3)))
	fx = 16
	fy = hY<<(uint(fw)%32) | hZ | h0<<(uint(fx)%32)
	h1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 1))))
	h2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 5, 1))))
	h3 = i(*B(p.Add(a, v(u(l))+3)))
	fz = h1<<(uint(fw)%32) | h2 | h3<<(uint(fx)%32)
	if u(fz) < u(fy) {
		goto bF
	}
	bc = fz
bG:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 1))) = b(bc)
	fA = 8
	fB = 16
	fC = hS | hT<<(uint(fA)%32) | hU<<(uint(fB)%32)
	fD = hV | hW<<(uint(fA)%32) | hX<<(uint(fB)%32)
	if u(fC) < u(fD) {
		goto bH
	}
	bd = fD
bI:
	fE = 16
	h4 = i(u(bd) >> (uint(fE) % 32))
	*B(p.Add(a, u(c))) = b(h4)
	dB = 8
	h5 = i(u(bc) >> (uint(dB) % 32))
	*B(p.Add(a, v(u(c))+4)) = b(h5)
	h6 = i(u(bc) >> (uint(fE) % 32))
	*B(p.Add(a, v(u(c))+3)) = b(h6)
	h7 = bd<<(uint(dB)%32) | i(u(bd&65280)>>(uint(dB)%32))
	*H(p.Add(a, v(u(c))+1)) = h(h7)
	goto b
bd:
	hG = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 2, 1))))
	fn = i(*S(p.Add(a, u(l))))
	hH = i(*B(p.Add(a, v(u(l))+1)))
	hI = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 2, 1))))
	fo = i(*S(p.Add(a, u(k))))
	hJ = i(*B(p.Add(a, v(u(k))+1)))
	fp = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 3, 1))))
	hK = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 5, 1))))
	hL = i(*B(p.Add(a, v(u(k))+4)))
	fq = fp&255<<16 | hK | hL<<8
	if fp < 0 {
		goto bJ
	}
	dw = fq
bK:
	fr = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 3, 1))))
	hM = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 5, 1))))
	hN = i(*B(p.Add(a, v(u(l))+4)))
	fs = fr&255<<16 | hM | hN<<8
	if fr < 0 {
		goto bL
	}
	dx = fs
bM:
	if dx < dw {
		goto bN
	}
	ba = dx
bO:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 1))) = b(ba)
	ft = hG | fn&255<<16 | hH<<8
	if fn < 0 {
		goto bP
	}
	dy = ft
bQ:
	fu = hI | fo&255<<16 | hJ<<8
	if fo < 0 {
		goto bR
	}
	dz = fu
bS:
	if dy < dz {
		goto bT
	}
	bb = dz
bU:
	fv = 16
	hO = i(u(bb) >> (uint(fv) % 32))
	*B(p.Add(a, u(c))) = b(hO)
	dA = 8
	hP = i(u(ba) >> (uint(dA) % 32))
	*B(p.Add(a, v(u(c))+4)) = b(hP)
	hQ = i(u(ba) >> (uint(fv) % 32))
	*B(p.Add(a, v(u(c))+3)) = b(hQ)
	hR = bb<<(uint(dA)%32) | i(u(bb&65280)>>(uint(dA)%32))
	*H(p.Add(a, v(u(c))+1)) = h(hR)
	goto b
a9:
	fc = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 2))))
	fd = i(*H(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 2))))
	fe = i(*H(p.Add(a, base.MemoryEA(m, v(u(k)), 2, 2))))
	a8 = 8
	ff = 65535
	fg = (fe<<(uint(a8)%32) | i(u(fe)>>(uint(a8)%32))) & ff
	fh = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 2, 2))))
	fi = (fh<<(uint(a8)%32) | i(u(fh)>>(uint(a8)%32))) & ff
	if u(fi) < u(fg) {
		goto bV
	}
	du = fi
bW:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(du)
	a9 = 8
	fj = 65535
	fk = (fc<<(uint(a9)%32) | i(u(fc)>>(uint(a9)%32))) & fj
	fl = (fd<<(uint(a9)%32) | i(u(fd)>>(uint(a9)%32))) & fj
	if u(fk) < u(fl) {
		goto bX
	}
	dv = fl
bY:
	*B(p.Add(a, v(u(c))+1)) = b(dv)
	fm = 8
	hE = i(u(dv) >> (uint(fm) % 32))
	*B(p.Add(a, u(c))) = b(hE)
	hF = i(u(du) >> (uint(fm) % 32))
	*B(p.Add(a, v(u(c))+2)) = b(hF)
	goto b
a5:
	e3 = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 2))))
	e4 = i(*H(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 2))))
	e5 = i(*H(p.Add(a, base.MemoryEA(m, v(u(k)), 2, 2))))
	a6 = 8
	e6 = base.I32_extend16_s(e5<<(uint(a6)%32) | i(u(e5)>>(uint(a6)%32)))
	e7 = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 2, 2))))
	e8 = base.I32_extend16_s(e7<<(uint(a6)%32) | i(u(e7)>>(uint(a6)%32)))
	if e8 < e6 {
		goto bZ
	}
	ds = e8
b0:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(ds)
	a7 = 8
	e9 = base.I32_extend16_s(e3<<(uint(a7)%32) | i(u(e3)>>(uint(a7)%32)))
	fa = base.I32_extend16_s(e4<<(uint(a7)%32) | i(u(e4)>>(uint(a7)%32)))
	if e9 < fa {
		goto b1
	}
	dt = fa
b2:
	*B(p.Add(a, v(u(c))+1)) = b(dt)
	fb = 8
	hC = i(u(dt) >> (uint(fb) % 32))
	*B(p.Add(a, u(c))) = b(hC)
	hD = i(u(ds) >> (uint(fb) % 32))
	*B(p.Add(a, v(u(c))+2)) = b(hD)
	goto b
a4:
	eX = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	eY = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	eZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 1, 1))))
	e0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1, 1))))
	if u(e0) < u(eZ) {
		goto b3
	}
	e1 = e0
b4:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(e1)
	if u(eX) < u(eY) {
		goto b5
	}
	e2 = eY
b6:
	*B(p.Add(a, u(c))) = b(e2)
	goto b
bf:
	eR = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	eS = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	eT = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 1, 1))))
	eU = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 1, 1))))
	if eU < eT {
		goto b7
	}
	eV = eU
b8:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(eV)
	if eR < eS {
		goto b9
	}
	eW = eS
ca:
	*B(p.Add(a, u(c))) = b(eW)
	goto b
b7:
	eV = eT
	goto b8
b9:
	eW = eR
	goto ca
b3:
	e1 = eZ
	goto b4
b5:
	e2 = eX
	goto b6
bZ:
	ds = e6
	goto b0
b1:
	dt = e9
	goto b2
bV:
	du = fg
	goto bW
bX:
	dv = fk
	goto bY
bJ:
	dw = fq | -16777216
	goto bK
bL:
	dx = fs | -16777216
	goto bM
bN:
	ba = dw
	goto bO
bP:
	dy = ft | -16777216
	goto bQ
bR:
	dz = fu | -16777216
	goto bS
bT:
	bb = dy
	goto bU
bF:
	bc = fy
	goto bG
bH:
	bd = fC
	goto bI
bB:
	an = fF
	goto bC
bD:
	ao = fH
	goto bE
bx:
	ap = fL
	goto by
bz:
	aq = fN
	goto bA
bt:
	w = gn
	goto bu
bv:
	x = gq
	goto bw
bp:
	y = gz
	goto bq
br:
	z = gB
	goto bs
bl:
	gY = gW
	goto bm
bn:
	g1 = gZ
	goto bo
bh:
	ga = f8
	goto bi
bj:
	gd = gb
	goto bk
aT:
	kh = j(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	gR = kh << 10
	goto a0
aU:
	kf = j(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	kg = j(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 1, 1))))
	aj = kf<<18 | kg<<10
	goto f
aV:
	kc = j(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 1, 1))))
	kd = j(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 2, 1))))
	ke = j(*B(p.Add(a, u(o))))
	aj = kc<<18 | kd<<10 | ke<<26
	goto f
aW:
	j8 = j(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 2, 1))))
	j9 = j(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 3, 1))))
	ka = j(*B(p.Add(a, v(u(o))+1)))
	kb = j(*B(p.Add(a, u(o))))
	aj = j8<<18 | j9<<10 | ka<<26 | kb<<34
	goto f
aX:
	j3 = j(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 3, 1))))
	j4 = j(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 1))))
	j5 = j(*B(p.Add(a, v(u(o))+2)))
	j6 = j(*B(p.Add(a, v(u(o))+1)))
	j7 = j(*B(p.Add(a, u(o))))
	aj = j3<<18 | j4<<10 | j5<<26 | j6<<34 | j7<<42
	goto f
aY:
	jX = j(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 1))))
	jY = j(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 5, 1))))
	jZ = j(*B(p.Add(a, v(u(o))+3)))
	j0 = j(*B(p.Add(a, v(u(o))+2)))
	j1 = j(*B(p.Add(a, v(u(o))+1)))
	j2 = j(*B(p.Add(a, u(o))))
	aj = jX<<18 | jY<<10 | jZ<<26 | j0<<34 | j1<<42 | j2<<50
	goto f
aZ:
	jQ = j(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 5, 1))))
	jR = j(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 6, 1))))
	jS = j(*B(p.Add(a, v(u(o))+4)))
	jT = j(*B(p.Add(a, v(u(o))+3)))
	jU = j(*B(p.Add(a, v(u(o))+2)))
	jV = j(*B(p.Add(a, v(u(o))+1)))
	jW = j(*B(p.Add(a, u(o))))
	aj = jQ<<18 | jR<<10 | jS<<26 | jT<<34 | jU<<42 | jV<<50 | jW<<58
	goto f
}
func Fn62086(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, n, d, e, t, c, w, l, o, x, y, z, A, q, C, D i
	var E, F, G, H, J, K, L, N, O, P, Q, R, S, T, f, U i
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, g i
	var h, j, ak, al, am, an, r i
	s = m.G0
	n = 16
	d = s - n
	m.G0 = d
	e = Fn9478(m, l0)
	a = m.M
	t = Fn9478(m, l1)
	a = m.M
	c = Fn52206(m, e+t+14, n)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = c
	if c == 0 {
		goto e
	}
	l = c + 12
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = l
	if e == 0 {
		goto f
	}
	base.MemoryCopy(m, l, l0, e)
f:
	o = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l+e)), 0, 1))) = b(o)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = e
	x = *I(p.Add(a, base.MemoryEA(m, 112, 15078284, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 32, 4)))
	z = m.T0[y].(func(*base.Module, i, i, i) i)(m, 15078284, l1, 467032)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto g
	}
	g = 1
b:
	h = g
	j = 0
c:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 9, 1))) = b(j)
	*B(p.Add(a, v(u(c))+8)) = b(h)
	ak = *I(p.Add(a, base.MemoryEA(m, 0, 18699068, 4)))
	al = Fn62087(m, ak, d+12)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		r = o
		goto h
	}
	an = *I(p.Add(a, v(u(d))+12))
	Fn9058(m, an)
	a = m.M
e:
	r = 1
h:
	m.G0 = d + 16
	return r
a:
	return 0
d:
	h = q
	j = 1
	goto c
g:
	q = 1
	C = *I(p.Add(a, k[79]))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 32, 4)))
	E = m.T0[D].(func(*base.Module, i, i, i) i)(m, 15078284, l1, 369366)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto d
	}
	G = *I(p.Add(a, k[79]))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 32, 4)))
	J = m.T0[H].(func(*base.Module, i, i, i) i)(m, 15078284, l1, 286652)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto d
	}
	L = *I(p.Add(a, k[79]))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 32, 4)))
	O = m.T0[N].(func(*base.Module, i, i, i) i)(m, 15078284, l1, 1077466)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto d
	}
	Q = *I(p.Add(a, k[79]))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 32, 4)))
	S = m.T0[R].(func(*base.Module, i, i, i) i)(m, 15078284, l1, 141149)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		h = q
		j = 1
		goto c
	}
	f = 0
	U = *I(p.Add(a, k[79]))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 32, 4)))
	W = m.T0[V].(func(*base.Module, i, i, i) i)(m, 15078284, l1, 383293)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		g = f
		goto b
	}
	Y = *I(p.Add(a, k[79]))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 32, 4)))
	aa = m.T0[Z].(func(*base.Module, i, i, i) i)(m, 15078284, l1, 358247)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		g = f
		goto b
	}
	ac = *I(p.Add(a, k[79]))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 32, 4)))
	ae = m.T0[ad].(func(*base.Module, i, i, i) i)(m, 15078284, l1, 1089314)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		g = f
		goto b
	}
	ag = *I(p.Add(a, k[79]))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 32, 4)))
	ai = m.T0[ah].(func(*base.Module, i, i, i) i)(m, 15078284, l1, 254631)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		h = f
		j = 0
		goto c
	}
	Fn9058(m, c)
	a = m.M
	goto e
}
func Fn62485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, f, g, c, d, r, s, t, e, w, h, x, k, y, z, A i
	var C, D, l, E, F, G, K, L, N, O, P, Q, R, S, T, U i
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, n, ah, ai, aj i
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az i
	var aA, aB, aC, aD, aE, aF, o i
	var aG, aH, aI, aJ, aK, aL, aM, aN j
	_, _, _, _, _, _, _, _, _, _, _ = C, K, Q, V, aa, af, ak, ap, au, az, aE
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if q == 0 {
		return 134
	}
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
	r = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	h = r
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
	default:
	}
a:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if o != 0 {
		c = o
		d = d + 4
		goto d
	}
c:
	return 0
e:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+i(u(e)>>3))), 0, 1))))
	if i(u(w)>>(uint(e&7)%32))&1 == 0 {
		goto a
	}
	h = e
	goto f
q:
	aB = *I(p.Add(a, v(u(l0))+20))
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(aB)), 328, 8)))
	aC = *I(p.Add(a, u(c)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 32, 4)))
	aE = m.T0[aD].(func(*base.Module, i, j, i) i)(m, c, aN, 1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	goto a
p:
	aw = *I(p.Add(a, v(u(l0))+20))
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(aw)), 320, 8)))
	ax = *I(p.Add(a, u(c)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 32, 4)))
	az = m.T0[ay].(func(*base.Module, i, j, i) i)(m, c, aM, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	goto a
o:
	ar = *I(p.Add(a, v(u(l0))+20))
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(ar)), 312, 8)))
	as = *I(p.Add(a, u(c)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 32, 4)))
	au = m.T0[at].(func(*base.Module, i, j, i) i)(m, c, aL, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	goto a
n:
	am = *I(p.Add(a, v(u(l0))+20))
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(am)), 304, 8)))
	an = *I(p.Add(a, u(c)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 32, 4)))
	ap = m.T0[ao].(func(*base.Module, i, j, i) i)(m, c, aK, 1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	goto a
m:
	n = *I(p.Add(a, v(u(l0))+20))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 264, 4)))
	ai = *I(p.Add(a, u(c)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 24, 4)))
	ak = m.T0[aj].(func(*base.Module, i, i, i, i) i)(m, c, n+136, ah, 16044356)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	goto a
l:
	ac = *I(p.Add(a, v(u(l0))+20))
	aJ = *J(p.Add(a, base.MemoryEA(m, v(u(ac)), 296, 8)))
	ad = *I(p.Add(a, u(c)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 32, 4)))
	af = m.T0[ae].(func(*base.Module, i, j, i) i)(m, c, aJ, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	goto a
k:
	X = *I(p.Add(a, v(u(l0))+20))
	aI = *J(p.Add(a, base.MemoryEA(m, v(u(X)), 288, 8)))
	Y = *I(p.Add(a, u(c)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 32, 4)))
	aa = m.T0[Z].(func(*base.Module, i, j, i) i)(m, c, aI, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	goto a
j:
	S = *I(p.Add(a, v(u(l0))+20))
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(S)), 280, 8)))
	T = *I(p.Add(a, u(c)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 32, 4)))
	V = m.T0[U].(func(*base.Module, i, j, i) i)(m, c, aH, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	goto a
i:
	N = *I(p.Add(a, v(u(l0))+20))
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 272, 8)))
	O = *I(p.Add(a, u(c)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 32, 4)))
	Q = m.T0[P].(func(*base.Module, i, j, i) i)(m, c, aG, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	goto a
h:
	l = *I(p.Add(a, v(u(l0))+20))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 132, 4)))
	F = *I(p.Add(a, u(c)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 24, 4)))
	K = m.T0[G].(func(*base.Module, i, i, i, i) i)(m, c, l+4, E, 16044356)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	goto a
g:
	x = *I(p.Add(a, v(u(l0))+20))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	y = Fn9478(m, k)
	a = m.M
	z = *I(p.Add(a, u(c)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 24, 4)))
	C = m.T0[A].(func(*base.Module, i, i, i, i) i)(m, c, k, y, 16044356)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		goto a
	}
b:
	return 0
}
func Fn63641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, o, c, f, C, D, E, g, F, q, r, G, K, L, N, O i
	var P, Q, R, s, T, V, W, X, t, Y, Z, aa, ab, ac, ad, ae i
	var af, ag, ah, ai, aj, ak, al, am, k, an, ao, w, x, y, ap, aq i
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, l, aD, aE, aF i
	var aG, aH, aI, aJ, aK, aL, aM, aN, z i
	var aO, aP, aQ, A, d, aR, aS, e, aT, aU, aV, aW j
	_, _, _, _, _, _, _, _ = L, Q, W, aa, ae, ai, aH, aL
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(n)
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if o == n {
		goto f
	}
	c = o
	f = l3 + 4
g:
	if l4 == 0 {
		goto h
	}
	C = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	q = C
i:
	r = q & 65535
	switch r {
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
	default:
	}
	Fn63370(m, l0+2600, r+-12, c)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
a:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z != 0 {
		c = z
		f = f + 4
		goto g
	}
f:
	return 0
h:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	g = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(E+i(u(g)>>3))), 0, 1))))
	if i(u(F)>>(uint(g&7)%32))&1 == 0 {
		goto a
	}
	q = g
	goto i
u:
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 2552, 8)))
	aJ = *I(p.Add(a, u(c)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 32, 4)))
	aL = m.T0[aK].(func(*base.Module, i, j, i) i)(m, c, aW, 1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	goto a
t:
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 2520, 8)))
	aF = *I(p.Add(a, u(c)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 32, 4)))
	aH = m.T0[aG].(func(*base.Module, i, j, i) i)(m, c, aV, 1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	goto a
s:
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2592, 1))))
	if az != 0 {
		goto v
	}
	e = 1
w:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	switch aA + -1 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	default:
	case 7:
		goto B
	}
c:
	goto a
r:
	Fn63350(m, c, l0+2312)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	goto a
q:
	Fn63348(m, c, l0+2116)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	goto a
e:
	w = 0
	x = *I(p.Add(a, v(u(c))+12))
	if x == w {
		goto C
	}
	y = x + w
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	ar = ap | aq
	*B(p.Add(a, u(y))) = b(ar)
D:
	goto a
p:
	d = j(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 2112, 1))))
	if d == 0 {
		goto e
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	switch ak + -1 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	default:
	case 7:
		goto I
	}
d:
	goto a
o:
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 2104, 8)))
	if A == 0 {
		goto e
	}
	ag = *I(p.Add(a, u(c)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 32, 4)))
	ai = m.T0[ah].(func(*base.Module, i, j, i) i)(m, c, A, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	goto a
n:
	aQ = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 2096, 8)))
	ac = *I(p.Add(a, u(c)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 32, 4)))
	ae = m.T0[ad].(func(*base.Module, i, j, i) i)(m, c, aQ, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	goto a
m:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2092, 4)))
	if t < 1 {
		goto e
	}
	Y = *I(p.Add(a, u(c)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 24, 4)))
	aa = m.T0[Z].(func(*base.Module, i, i, i, i) i)(m, c, l0+1068, t, 16044356)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	goto a
l:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1064, 4)))
	if s < 1 {
		goto e
	}
	T = *I(p.Add(a, u(c)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 24, 4)))
	W = m.T0[V].(func(*base.Module, i, i, i, i) i)(m, c, l0+40, s, 16044356)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	goto a
k:
	aP = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	O = *I(p.Add(a, u(c)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 32, 4)))
	Q = m.T0[P].(func(*base.Module, i, j, i) i)(m, c, aP, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	goto a
j:
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	G = *I(p.Add(a, u(c)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 32, 4)))
	L = m.T0[K].(func(*base.Module, i, j, i) i)(m, c, aO, 1)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		goto a
	}
b:
	return 0
I:
	ao = *I(p.Add(a, v(u(c))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8))) = d
	goto d
H:
	an = *I(p.Add(a, v(u(c))+4))
	*U(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4))) = u(d)
	goto d
G:
	k = *I(p.Add(a, v(u(c))+4))
	aR = j(v(d) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 2, 1))) = b(aR)
	aS = j(v(d) >> 8)
	*B(p.Add(a, v(u(k))+1)) = b(aS)
	*B(p.Add(a, u(k))) = b(d)
	goto d
F:
	am = *I(p.Add(a, v(u(c))+4))
	*H(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 2))) = h(d)
	goto d
E:
	al = *I(p.Add(a, v(u(c))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))) = b(d)
	goto d
C:
	as = i(*B(p.Add(a, v(u(c))+16)))
	if as != 1 {
		goto J
	}
	at = 1
	*B(p.Add(a, v(u(c))+17)) = b(at)
	au = m.G1
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au+384)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 6244, 4)))
	*I(p.Add(a, v(u(c))+20)) = aw
J:
	goto D
v:
	e = 2
	goto w
B:
	aE = *I(p.Add(a, v(u(c))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 8))) = e
	goto c
A:
	aD = *I(p.Add(a, v(u(c))+4))
	*U(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4))) = u(e)
	goto c
z:
	l = *I(p.Add(a, v(u(c))+4))
	aT = j(v(e) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 2, 1))) = b(aT)
	aU = j(v(e) >> 8)
	*B(p.Add(a, v(u(l))+1)) = b(aU)
	*B(p.Add(a, u(l))) = b(e)
	goto c
y:
	aC = *I(p.Add(a, v(u(c))+4))
	*H(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 2))) = h(e)
	goto c
x:
	aB = *I(p.Add(a, v(u(c))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 1))) = b(e)
	goto c
}
func Fn65395(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var U, d, V, W, A, k, f, c, C, l, D, E, F, G, K, X i
	var n, e, Y, L, Z, aa, r, ab, ac, o, ad, s, t, ae, w, N i
	var af, O, ag, P, Q, R, g, ah, ai, q, aj, x, y, S, T, z i
	var ak j
	U = m.G0
	d = U - 3072
	m.G0 = d
	V = 32
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(V)
	W = 257
	*H(p.Add(a, v(u(l0))+80)) = h(W)
	A = *I(p.Add(a, v(u(l0))+56))
	if A == 0 {
		goto c
	}
	base.MemoryFill(m, d, i(0), i(3072))
	k = 0
f:
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(A+k)), 0, 2))))
	if k == 0 {
		goto g
	}
	if f&65535 == 0 {
		goto h
	}
g:
	c = d + i(u(f&65280)>>8)*12
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if C != 0 {
		goto i
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 6, 2))) = h(f)
	*H(p.Add(a, v(u(c))+4)) = h(f)
j:
	*I(p.Add(a, u(c))) = C + 1
h:
	K = k + 2
	if K != 512 {
		k = K
		goto f
	}
	Fn9451(m, d, 256, 12, 28491)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	n = 0
k:
	e = d + n*12
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if Y != 0 {
		goto l
	}
	g = n
m:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 16, 4)))
	q = m.T0[ai].(func(*base.Module, i, i) i)(m, l1, g<<3+8)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+60)) = q
	if q == 0 {
		goto c
	}
	if g == 0 {
		goto n
	}
	x = d | 4
	y = q
	S = g
o:
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = ak
	T = S + -1
	if T != 0 {
		x = x + 12
		y = y + 8
		S = T
		goto o
	}
n:
	*J(p.Add(a, base.MemoryEA(m, v(u(q+g<<3)), 0, 8))) = 0
	z = 0
d:
	m.G0 = d + 3072
	return z
c:
	z = 1
	goto d
i:
	l = f & 65535
	D = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 2))))
	if u(l) < u(D) {
		goto p
	}
	E = D
q:
	*H(p.Add(a, v(u(c))+4)) = h(E)
	F = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 6, 2))))
	if u(F) < u(l) {
		goto r
	}
	G = F
s:
	*H(p.Add(a, v(u(c))+6)) = h(G)
	goto j
p:
	E = l
	goto q
r:
	G = l
	goto s
a:
	return 0
e:
	g = Q
	goto m
l:
	L = 1
	Z = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 6, 2))))
	aa = i(*H(p.Add(a, v(u(e))+4)))
	r = Z - aa + L
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 16, 4)))
	o = m.T0[ac].(func(*base.Module, i, i) i)(m, l1, r)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = o
	if o == 0 {
		z = L
		goto d
	}
	if r == 0 {
		goto t
	}
	base.MemoryFill(m, o, i(0), r)
t:
	s = 2
	t = 1
u:
	ae = *I(p.Add(a, v(u(l0))+56))
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(ae+s)), 0, 2))))
	N = i(*H(p.Add(a, v(u(e))+4)))
	if u(w) < u(N) {
		goto b
	}
	af = i(*H(p.Add(a, v(u(e))+6)))
	if u(af) <= u((w+-1)&65535) {
		goto b
	}
	O = o + (w - N)
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	if ag != 0 {
		goto b
	}
	*B(p.Add(a, u(O))) = b(t)
b:
	P = s + 2
	if P != 512 {
		s = P
		t = t + 1
		goto u
	}
	Q = 256
	R = n + 1
	if R != Q {
		n = R
		goto k
	}
	goto e
	goto e
}
func Fn65768(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ad, b, z, l, n, A, ae, o, af, ag, ah, B, C, ai, D, aj i
	var ak, al, am, c, f, E, q, r, h, e, F, G, K, L, g, N i
	var O, an, P, k, d, Q, ao, ap, s, R, t, aq, S, T, w, x i
	var U, V, W, X, Y, Z, aa, y, ab, ac i
	var ar j
	ad = m.G0
	b = ad - 16
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	l = *I(p.Add(a, u(l1)))
	n = (z - l) >> 3
	A = n + 1
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	o = *I(p.Add(a, v(u(l0))+8))
	if u(ae-o) < u(A) {
		ac = -70
		goto d
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	ah = *I(p.Add(a, v(u(l0))+4))
	B = ah + o<<4
	C = 8
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l2+C)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+C)), 0, 4))) = ai
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = ar
	D = 0
	if z == l {
		aa = D
		goto e
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	al = *I(p.Add(a, v(u(b))+4))
	am = *I(p.Add(a, u(b)))
	c = B
	f = l
	E = 0
	q = aj
	r = ak
	h = al
	e = am
	F = n
f:
	G = c + 12
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = 0
	K = 4
	L = c + K
	g = i(*H(p.Add(a, base.MemoryEA(m, v(u(f+K)), 0, 2))))
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = g
	N = c + 8
	O = i(*H(p.Add(a, base.MemoryEA(m, v(u(f+6)), 0, 2))))
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = O + 3
	if q != 0 {
		goto a
	}
	an = *I(p.Add(a, v(u(l1))+36))
	switch an + -1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
		k = g
	}
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Q = d + -1
	if 2 < u(Q) {
		goto i
	}
	*I(p.Add(a, u(G))) = d
	if k == 0 {
		goto j
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(b+Q<<2)), 0, 4)))
	s = ao
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = s
k:
	t = d - base.B2i32(g != 0)
	switch t {
	case 0:
		U = r
		V = h
		W = e
		goto l
	default:
	case 3:
		goto m
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(b+t<<2)), 0, 4)))
	S = aq
n:
	if t == 1 {
		goto o
	}
	T = h
p:
	w = T
	x = S
q:
	*I(p.Add(a, v(u(b))+4)) = e
	*I(p.Add(a, v(u(b))+8)) = w
	*I(p.Add(a, u(b))) = x
	U = w
	V = e
	W = x
l:
	X = -1
	Y = k + E
	Z = F + X
	if Z != 0 {
		c = c + 16
		f = f + 8
		E = Y
		q = q + X
		r = U
		h = V
		e = W
		F = Z
		goto f
	}
	aa = Y
e:
	*I(p.Add(a, v(u(l0))+8)) = A + o
	y = B + n<<4
	ab = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4))) = ab
	*I(p.Add(a, v(u(y))+4)) = ag - (aa + af)
	*I(p.Add(a, u(y))) = ab
	ac = D
d:
	return ac
a:
	k = g
	goto b
h:
	*I(p.Add(a, u(N))) = O + 65539
	goto a
g:
	P = g | 65536
	*I(p.Add(a, u(L))) = P
	k = P
	goto b
i:
	R = d + -3
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = R
	if u(d) <= 3 {
		goto k
	}
	w = h
	x = R
	goto q
j:
	if d == 3 {
		s = e + -1
		goto c
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(b+d<<2)), 0, 4)))
	s = ap
	goto c
m:
	S = e + -1
	goto n
o:
	T = r
	goto p
}
func Fn65814(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, E, d, F, e, f, G, H, K, L, N, O, P, Q, R, S j
	var s, t, w, x, T, g, h, k, y, U, z, V, A, W, B j
	var c, X, l, C, Y, n, b, q, o, r i
	if l1 == 0 {
	} else {
		D = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
		*J(p.Add(a, u(l0))) = D + base.I64_extend_i32_u(l2)
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
		if 31 < u(c+l2) {
			l = l1 + l2
			if c == 0 {
				n = l1
			} else {
				C = 32 - c
				if C == 0 {
				} else {
					base.MemoryCopy(m, l0+40+c, l1, C)
				}
				Y = *I(p.Add(a, v(u(l0))+72))
				*I(p.Add(a, v(u(l0))+72)) = 0
				E = *J(p.Add(a, v(u(l0))+40))
				d = -4417276706812531889
				F = *J(p.Add(a, v(u(l0))+8))
				e = 31
				f = -7046029288634856825
				*J(p.Add(a, v(u(l0))+8)) = base.I64_rotl(E*d+F, e) * f
				G = *J(p.Add(a, v(u(l0))+48))
				H = *J(p.Add(a, v(u(l0))+16))
				*J(p.Add(a, v(u(l0))+16)) = base.I64_rotl(G*d+H, e) * f
				K = *J(p.Add(a, v(u(l0))+56))
				L = *J(p.Add(a, v(u(l0))+24))
				*J(p.Add(a, v(u(l0))+24)) = base.I64_rotl(K*d+L, e) * f
				N = *J(p.Add(a, v(u(l0))+64))
				O = *J(p.Add(a, v(u(l0))+32))
				*J(p.Add(a, v(u(l0))+32)) = base.I64_rotl(N*d+O, e) * f
				n = l1 - Y + 32
			}
			if u(l) < u(n+32) {
				o = n
			} else {
				P = *J(p.Add(a, v(u(l0))+32))
				Q = *J(p.Add(a, v(u(l0))+24))
				R = *J(p.Add(a, v(u(l0))+16))
				S = *J(p.Add(a, v(u(l0))+8))
				b = n
				s = P
				t = Q
				w = R
				x = S
				for {
					T = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
					g = -4417276706812531889
					h = 31
					k = -7046029288634856825
					y = base.I64_rotl(T*g+x, h) * k
					*J(p.Add(a, v(u(l0))+8)) = y
					U = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
					z = base.I64_rotl(U*g+w, h) * k
					*J(p.Add(a, v(u(l0))+16)) = z
					V = *J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
					A = base.I64_rotl(V*g+t, h) * k
					*J(p.Add(a, v(u(l0))+24)) = A
					W = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
					B = base.I64_rotl(W*g+s, h) * k
					*J(p.Add(a, v(u(l0))+32)) = B
					q = b + 32
					if u(q) <= u(l+-32) {
						b = q
						s = B
						t = A
						w = z
						x = y
						continue
					}
					break
					break
				}
				o = q
			}
			if u(l) <= u(o) {
			} else {
				r = l - o
				if r == 0 {
				} else {
					base.MemoryCopy(m, l0+40, o, r)
				}
				*I(p.Add(a, v(u(l0))+72)) = r
			}
		} else {
			if l2 == 0 {
			} else {
				base.MemoryCopy(m, l0+c+40, l1, l2)
			}
			X = *I(p.Add(a, v(u(l0))+72))
			*I(p.Add(a, v(u(l0))+72)) = X + l2
		}
	}
	return 0
}
func Fn66422(m *base.Module, l0 float64, l1 int32, l2 int32) int32 {
	a := m.M
	var L, c, o, q, N, O, P, r, s, Q, d, R, f, t, g, T i
	var U, V, W, w, X, x, y, z, Y, A, C, Z, l, aa, E, ab i
	var F, e, ac, ad, n, G, ae, af, K, ag, ah, ai, aj, ak, al, am i
	var an i
	var ao, ap j
	_, _ = R, aa
	L = m.G0
	c = L - 96
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	N = 37
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 1))) = b(N)
	O = i(*B(p.Add(a, v(u(l1))+1)))
	Fn66412(m, c+52, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(c))+52))
	s = c + 64 | 1
	Q = *I(p.Add(a, v(u(c))+56))
	d = i(*S(p.Add(a, v(u(c))+63)))
	R = base.B2i32(d < 0)
	if d < 0 {
		goto e
	}
	f = d
f:
	if f == 0 {
		goto g
	}
	if d < 0 {
		goto h
	}
	t = c + 52
i:
	base.MemoryCopy(m, s, t, f)
g:
	g = s + f
	if -1 < d {
		goto j
	}
	T = *I(p.Add(a, v(u(c))+60))
	Fn9018(m, r, T&2147483647)
	a = m.M
j:
	U = 0
	V = i(*B(p.Add(a, base.MemoryEA(m, 0, 1410056, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(g+2)), 0, 1))) = b(V)
	W = i(*H(p.Add(a, k[80])))
	*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))) = h(W)
	w = i(*B(p.Add(a, u(l1))))
	if 18 < u(w) {
		x = U
		goto k
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 14735680, 1))))
	x = X
k:
	y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 1))) = b(y)
	*B(p.Add(a, v(u(g))+3)) = b(x)
	z = Fn9012(m, 520)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+52)) = z
	*J(p.Add(a, v(u(c))+56)) = -9223369803471781376
	base.MemoryFill(m, z, i(0), i(513))
	if -1 < q {
		goto l
	}
	A = -1
m:
	if y < o {
		goto n
	}
	C = 0
c:
	*I(p.Add(a, v(u(c))+16)) = C
	*I(p.Add(a, v(u(c))+20)) = A
	*D(p.Add(a, v(u(c))+24)) = l0
	Z = *I(p.Add(a, v(u(c))+52))
	l = i(*S(p.Add(a, v(u(c))+63)))
	aa = base.B2i32(l < 0)
	if l < 0 {
		goto o
	}
	E = c + 52
p:
	ab = *I(p.Add(a, v(u(c))+56))
	if l < 0 {
		goto q
	}
	F = l
r:
	e = Fn9423(m, E, F, c+64, c+16)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if e < 0 {
		goto d
	}
	ad = *I(p.Add(a, v(u(c))+56))
	n = i(*S(p.Add(a, v(u(c))+63)))
	if n < 0 {
		goto s
	}
	G = n
t:
	if u(e) < u(G) {
		goto u
	}
	Fn7968(m, c+52, e+1, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	goto c
a:
	return 0
e:
	f = Q
	goto f
h:
	t = r
	goto i
l:
	A = q
	goto m
n:
	C = o
	goto c
d:
	al = i(*S(p.Add(a, v(u(c))+63)))
	if -1 < al {
		goto v
	}
	am = *I(p.Add(a, v(u(c))+52))
	an = *I(p.Add(a, v(u(c))+60))
	Fn9018(m, am, an&2147483647)
	a = m.M
v:
	m.G0 = c + 96
	return i(u(e^-1) >> 31)
b:
	ah = i(m.ExcTag)
	ap = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 63, 1))))
	if -1 < ai {
		goto w
	}
	aj = *I(p.Add(a, v(u(c))+52))
	ak = *I(p.Add(a, v(u(c))+60))
	Fn9018(m, aj, ak&2147483647)
	a = m.M
w:
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(ap)
		m.ExcPending = 1
	}
	goto a
u:
	*I(p.Add(a, v(u(c))+48)) = e
	af = *I(p.Add(a, v(u(c))+52))
	if n < 0 {
		goto x
	}
	K = c + 52
y:
	*I(p.Add(a, v(u(c))+44)) = K
	ao = *J(p.Add(a, v(u(c))+44))
	*J(p.Add(a, v(u(c))+8)) = ao
	Fn66401(m, l2, c+8)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	goto d
o:
	E = Z
	goto p
q:
	F = ab
	goto r
s:
	G = ad
	goto t
x:
	K = af
	goto y
}
