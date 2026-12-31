package p252

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p251"
	"sync/atomic"
	p "unsafe"
)

func Fn528(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, t, c, j, w, x, k, l, n, f, e, o, y, g, h, z i
	var q, r, s, A, B, C, b i
	d = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = d
	j = c + 12
	if l1 == d {
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if w != 0 {
		goto c
	}
	l = 0
d:
	if j == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = l
e:
	n = 1
f:
	if n == 0 {
		b = d
		goto a
	}
	f = *I(p.Add(a, v(u(c))+12))
	if f == 0 {
		goto g
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	o = Fn2821(m, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto h
	}
	if o < 1 {
		b = d
		goto a
	}
	if e == 4 {
		goto i
	}
	if e != 64 {
		goto j
	}
	b = e
a:
	m.G0 = c + 16
	return b
b:
	n = 0
	goto f
c:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	k = Fn230(m, l0, x)
	a = m.M
	if k == 0 {
		goto b
	}
	l = k
	goto d
g:
	g = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 2))))
	if g == 2055 {
		b = 128
		goto a
	}
	h = 0
	z = base.B2i32(g == 2056)
	if z == h {
		goto k
	}
	if g == 2056 {
		goto l
	}
	q = 0
m:
	b = q
	goto a
h:
	return 0
i:
	b = 39
	goto a
j:
	if e != 114 {
		b = o << 2
		goto a
	}
	b = 67
	goto a
k:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	if r < 9 {
		b = h
		goto a
	}
	s = r + -9
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 860, 4)))
	if A <= s {
		b = h
		goto a
	}
	B = *I(p.Add(a, v(u(l0))+856))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B+s*60)), 40, 4)))
	b = C
	goto a
l:
	q = 224
	goto m
}
func Fn635(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, c, h, o, q, r, s, t, d, j, e, f, b, w, x, g i
	var y, z, A, B, C, D, E, F, G, H, J, K, k, L, N, l i
	n = m.G0
	c = n - 16
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1008, 4)))
	if h != 0 {
		goto c
	}
	d = 1
d:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2616, 4)))
	if j == 0 {
		k = d
		goto b
	}
	e = j
	f = d
e:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if b == 0 {
		goto f
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, u(e))) = w
f:
	if b == 0 {
		goto g
	}
	x = *I(p.Add(a, v(u(l0))+44))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	A = Fn1276(m, x, y, z, c+12)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *I(p.Add(a, u(g)))
	Fn3734(m, C, 527452, 563)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(b))+8))
	Fn3734(m, E, 527452, 564)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn125(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, v(u(l0))+2616))
	e = H
	f = A & f
	goto e
c:
	o = *I(p.Add(a, v(u(l0))+44))
	q = *I(p.Add(a, v(u(l0))+992))
	r = *I(p.Add(a, v(u(l0))+1004))
	s = Fn1276(m, o, q+r, h, c+12)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		*I(p.Add(a, v(u(l0))+1008)) = 0
		d = s
		goto d
	}
a:
	return 0
b:
	L = Fn677(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.G0 = c + 16
	l = 0
	return base.B2i32(L != l) & base.B2i32(k != l)
g:
	J = *I(p.Add(a, v(u(l0))+2616))
	Fn127(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	k = f
	goto b
}
func Fn878(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, e, j, k, l, n, o, q, a, r, s, t, w, x, y, f i
	var g, z, A, h, C, D, c i
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 116, 4)))
	switch d + -50 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	if d == 1 {
		goto f
	}
	if d == 18 {
		goto g
	}
	if d != 13 {
		goto a
	}
	e = 0
	*I(p.Add(b, v(u(l0))+72)) = e
	j = *I(p.Add(b, v(u(l0))+12))
	k = *I(p.Add(b, base.MemoryEA(m, v(u(j)), 116, 4)))
	l = i(*B(p.Add(b, base.MemoryEA(m, v(u(k)), 40, 1))))
	if l&8 == e {
		goto h
	}
	n = Fn136(m, l0)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n != 0 {
		goto a
	}
	c = e
c:
	return c
f:
	h = 1
	C = Fn954(m, l0, l1, h, h)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	c = C
	goto c
d:
	z = Fn954(m, l0, l1, 0, 1)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	return z
e:
	f = 2
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 164, 4)))
	if g == 0 {
		c = f
		goto c
	}
	if g == 7 {
		c = f
		goto c
	}
	goto d
a:
	return 2
g:
	t = *I(p.Add(b, v(u(l0))+12))
	w = *I(p.Add(b, base.MemoryEA(m, v(u(t)), 116, 4)))
	x = i(*B(p.Add(b, base.MemoryEA(m, v(u(w)), 40, 1))))
	if x&8 == 0 {
		goto a
	}
	y = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 936, 4)))
	if y == 0 {
		goto a
	}
	*I(p.Add(b, v(u(l0))+144)) = 0
	goto a
h:
	q = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 2204, 4)))
	if q != 1 {
		goto a
	}
	a = 0
	r = Fn616(m, l0, 65536, 1, a, a, a, a, a, a, a, a, a, a, a, a, a, a, a)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != 0 {
		goto a
	}
	c = a
	goto c
b:
	return 0
}
func Fn1517(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, e, Q, f, k, n, R, o, T, s, t, U, w, l, q, V i
	var r, W, x, y, X, z, c, d, Y, Z, A, g, C, D, E, aa i
	var ab, h, F, ac, G, ad, j, H, ae, J, af, K, ag, ah, L, ai i
	var aj, ak, al, N, O i
	_, _, _ = ab, ad, af
	P = Fn9478(m, l0)
	a = m.M
b:
	e = Fn3744(m, l1, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	f = Fn9478(m, e)
	a = m.M
	if u(f) < 6 {
		goto h
	}
	k = e + f + -5
	n = 357337
i:
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	o = Fn3556(m, R)
	a = m.M
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	s = Fn3556(m, T)
	a = m.M
	if o != s {
		w = s
		goto j
	}
	t = 1
	U = i(*B(p.Add(a, u(k))))
	if U != 0 {
		k = k + t
		n = n + t
		goto i
	}
	w = o
j:
	if o-w != 0 {
		goto d
	}
k:
	c = P + 2 + f
	d = Fn3731(m, c, 528731, 857)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if Z != 0 {
		goto l
	}
	A = 0
	g = A
m:
	C = l0 + g
	D = d + g
	if c-base.B2i32(c != A) == g {
		goto n
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if E != 0 {
		goto o
	}
p:
	aa = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))) = b(aa)
q:
	ab = Fn9478(m, C)
	a = m.M
	h = 0
r:
	if c != h {
		goto s
	}
	G = d + c
t:
	ad = Fn3751(m, G, 1089853, c-h)
	a = m.M
l:
	j = 0
u:
	if c != j {
		goto v
	}
	J = d + c
w:
	af = Fn3751(m, J, e, c-j)
	a = m.M
	K = Fn1313(m, d, 238545)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn3734(m, d, 528731, 879)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if K == 0 {
		goto b
	}
	O = K
x:
	return O
c:
	if l1 == 0 {
		goto e
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if L == 0 {
		goto e
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	aj = Fn9066(m, ai)
	a = m.M
	ak = *I(p.Add(a, u(l1)))
	Fn9058(m, ak)
	a = m.M
	switch aj + 1 {
	case 0:
		goto f
	case 1:
		goto f
	default:
	}
e:
	al = m.G4
	*I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4))) = 28
f:
	N = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = N
	O = N
	goto x
a:
	return 0
d:
	l = e + f + -4
	q = 357425
y:
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	r = Fn3556(m, V)
	a = m.M
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	x = Fn3556(m, W)
	a = m.M
	if r != x {
		z = x
		goto z
	}
	y = 1
	X = i(*B(p.Add(a, u(l))))
	if X != 0 {
		l = l + y
		q = q + y
		goto y
	}
	z = r
z:
	if r-z != 0 {
		goto b
	}
	goto k
h:
	if f != 5 {
		goto b
	}
	goto d
n:
	if c == 0 {
		goto q
	}
	goto p
o:
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))) = b(E)
	g = g + 1
	goto m
A:
	G = F
	goto t
s:
	F = d + h
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	if ac == 0 {
		goto A
	}
	h = h + 1
	goto r
g:
	J = H
	goto w
v:
	H = d + j
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	if ae == 0 {
		goto g
	}
	j = j + 1
	goto u
	goto g
}
func Fn1760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, b, l, n, o, f, q, c, r, g, h, s, t, w, x, j i
	var y, z, A, B, C, D, e, E, F, G, H, J, d i
	k = m.G0
	b = k - 16
	m.G0 = b
	if l2 != 0 {
		goto d
	}
	l = Fn1278(m, l0, 9359890)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = base.B2i32(0 < l)
b:
	m.G0 = b + 16
	return d
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = o
	f = 0
	q = *I(p.Add(a, u(l2)))
	c = Fn1813(m, f, b+12, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	g = b + 8
	h = b + 4
	if g == 0 {
		goto f
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = s
f:
	if h == 0 {
		goto g
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = t
g:
	w = Fn1274(m, l0, 9359890, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 1 {
		e = f
		goto c
	}
	j = 0
	y = *I(p.Add(a, v(u(b))+8))
	z = Fn1601(m, l0, 1555465, y, j, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		e = j
		goto c
	}
	B = *I(p.Add(a, v(u(b))+4))
	C = Fn1601(m, l0, 1555459, B, 0, l3)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = base.B2i32(C != 0)
c:
	Fn1812(m, c)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		d = e
		goto b
	}
a:
	return 0
e:
	F = Fn1278(m, l0, 9359890)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if !(1 <= F) {
		d = 0
		goto b
	}
	H = Fn4944(m, l0, l2, l3)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	d = H
	goto b
}
func Fn2158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, x, e, y, b, n, z, c, A, f, B, C, D, E, F, G i
	var H, J, K, L, N, O, P, g, Q, R, S, T, U, d, o, V i
	var q, W, h, r, s, t, j, k, X, Y, w, Z i
	l = 0
	if l3 != 0 {
		b = l3
		n = l
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	e = Fn1418(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if e != 0 {
		b = e
		n = e
		goto c
	}
	return 0
c:
	Fn1421(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = Fn1423(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if c == 0 {
		d = l
		goto b
	}
f:
	f = 0
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	C = Fn1679(m, c, B, f, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		d = f
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if E == 0 {
		goto f
	}
	F = *I(p.Add(a, u(l0)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 128, 4)))
	H = m.T0[G].(func(*base.Module, i, i, i, i, i) i)(m, l0, l1, l2, c, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H == 0 {
		d = f
		goto b
	}
	K = *I(p.Add(a, v(u(l0))+40))
	L = Fn1452(m, l1, l1, K, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto g
	}
	Fn2571(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn2573(m, 526294, 1405, 42646)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 16, 165, g, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	d = g
b:
	if b == 0 {
		goto d
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if o == 0 {
		goto h
	}
	*I(p.Add(a, v(u(b))+36)) = o + -1
i:
	Fn1420(m, n)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		return d
	}
a:
	return 0
g:
	R = *I(p.Add(a, u(l0)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 128, 4)))
	T = m.T0[S].(func(*base.Module, i, i, i, i, i) i)(m, l0, l1, l1, c, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	d = base.B2i32(T != 0)
	goto b
d:
	goto i
h:
	V = *I(p.Add(a, v(u(b))+24))
	q = V + -1
	*I(p.Add(a, v(u(b))+24)) = q
	W = *I(p.Add(a, v(u(b))+20))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(W+q<<2)), 0, 4)))
	r = *I(p.Add(a, v(u(b))+32))
	if u(r) <= u(h) {
		goto e
	}
	s = *I(p.Add(a, v(u(b))+12))
	t = h - r
	*I(p.Add(a, v(u(b))+12)) = s + t
	j = t
	k = (s + -1) & 15
j:
	if j == 0 {
		goto e
	}
	if k != 0 {
		goto k
	}
	X = *I(p.Add(a, v(u(b))+4))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 320, 4)))
	*I(p.Add(a, v(u(b))+4)) = Y
	w = 15
l:
	j = j + 1
	k = w
	goto j
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = 0
	*I(p.Add(a, v(u(b))+32)) = h
	goto d
k:
	w = k + -1
	goto l
}
func Fn2193(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bw, c, bx, by, bz, bA, aw, ax, D, bB, bC, E, bD, bE, d, ay i
	var az, H, aA, aB, aC, aD, aE, aF, aG, aH, r, aI, aJ, aK, aL, e i
	var ap, aq, f, aM, g, aN, aO, aP, aQ, aR, aS, aT, aU, K, aV, bF i
	var aW, bG, L, bH, ar, bI, as, aX, al, bJ, N, aY, bK, at, bL, bM i
	var O, bN, bO, aZ, bP, P, a0, bQ, a1, bR, bS, Q, bT, bU, bV, R i
	var bW, bX, a2, bY, S, bZ, b0, b1, T, b2, a3, b3, b4, am, b5, b6 i
	var b7, b8, b9 i
	var ca, cb, a4, cc, s, V, h, k, w, l, y, W, F, n, X, Y j
	var an, o, z, Z, x, q, t, aa, ab, ac, ad, G, ae, af, ag, a5 j
	var A, a6, C, a7, ah, a8, ai, a9, ba, aj, cd, au, ao, bb, bc, bd j
	var be, bf, bg, bh, ce, av, bi, bj, ak, cf, bk, bl, cg, bm, bn, bo j
	var ch, bp, bq, br, ci, cj, bs, bt, ck, bu, bv, cl, cm j
	bw = m.G0
	c = bw - 336
	m.G0 = c
	ca = *J(p.Add(a, base.MemoryEA(m, v(u(l1+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+328)), 0, 8))) = ca
	cb = *J(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+320)), 0, 8))) = cb
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 304, 8))) = a4
	cc = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 312, 8))) = cc
	bx = base.I32_wrap_i64(a4) & 248
	*B(p.Add(a, v(u(c))+304)) = b(bx)
	by = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 335, 1))))
	bz = by&63 | 64
	*B(p.Add(a, v(u(c))+335)) = b(bz)
	Fn2167(m, c+144, c+304)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	aw = c + 224
	ax = c + 184
	D = 0
b:
	if D == 40 {
		goto c
	}
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(ax+D)), 0, 4)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(aw+D)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+96+D)), 0, 4))) = bB + bC
	D = D + 4
	goto b
a:
	return
c:
	E = 0
d:
	if E != 40 {
		bD = *I(p.Add(a, base.MemoryEA(m, v(u(aw+E)), 0, 4)))
		bE = *I(p.Add(a, base.MemoryEA(m, v(u(ax+E)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(c+48+E)), 0, 4))) = bD - bE
		E = E + 4
		goto d
	}
e:
	Fn2175(m, c, c+48)
	a = m.M
	d = c + 96
	ay = *I(p.Add(a, v(u(c))+4))
	s = base.I64_extend_i32_s(ay)
	az = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	H = 1
	V = base.I64_extend_i32_s(az << (uint(H) % 32))
	h = j(*I(p.Add(a, u(c))))
	k = j(*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))))
	aA = *I(p.Add(a, v(u(c))+8))
	w = base.I64_extend_i32_s(aA)
	l = j(*I(p.Add(a, v(u(d))+16)))
	aB = *I(p.Add(a, v(u(c))+12))
	y = base.I64_extend_i32_s(aB)
	aC = *I(p.Add(a, v(u(d))+12))
	W = base.I64_extend_i32_s(aC << (uint(H) % 32))
	aD = *I(p.Add(a, v(u(c))+16))
	F = base.I64_extend_i32_s(aD)
	n = j(*I(p.Add(a, v(u(d))+8)))
	aE = *I(p.Add(a, v(u(c))+20))
	X = base.I64_extend_i32_s(aE)
	aF = *I(p.Add(a, v(u(d))+4))
	Y = base.I64_extend_i32_s(aF << (uint(H) % 32))
	aG = *I(p.Add(a, v(u(c))+24))
	an = base.I64_extend_i32_s(aG)
	o = j(*I(p.Add(a, u(d))))
	aH = *I(p.Add(a, v(u(c))+28))
	r = 19
	z = base.I64_extend_i32_s(aH * r)
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	Z = base.I64_extend_i32_s(aI << (uint(H) % 32))
	aJ = *I(p.Add(a, v(u(c))+32))
	x = base.I64_extend_i32_s(aJ * r)
	q = j(*I(p.Add(a, v(u(d))+32)))
	aK = *I(p.Add(a, v(u(c))+36))
	t = base.I64_extend_i32_s(aK * r)
	aL = *I(p.Add(a, v(u(d))+28))
	aa = base.I64_extend_i32_s(aL << (uint(H) % 32))
	ab = base.I64_extend_i32_s(az)
	ac = base.I64_extend_i32_s(aC)
	ad = base.I64_extend_i32_s(aF)
	G = base.I64_extend_i32_s(aG * r)
	ae = base.I64_extend_i32_s(aI)
	af = base.I64_extend_i32_s(aL)
	ag = base.I64_extend_i32_s(aE * r)
	a5 = s*W + h*l + w*n + y*Y + F*o + ag*Z + G*q + z*aa + x*k + t*V
	A = 33554432
	a6 = a5 + A
	C = 26
	a7 = s*l + h*ab + w*ac + y*n + F*ad + X*o + G*ae + z*q + x*af + t*k + a6>>(uint(C)%64)
	ah = 16777216
	a8 = a7 + ah
	ai = 25
	a9 = s*V + h*k + w*l + y*W + F*n + X*Y + an*o + z*Z + x*q + t*aa + a8>>(uint(ai)%64)
	ba = a9 + A
	aj = 4227858432
	cd = a9 - ba&aj
	*U(p.Add(a, v(u(d))+24)) = u(cd)
	au = base.I64_extend_i32_s(aB * r)
	ao = base.I64_extend_i32_s(aD * r)
	bb = base.I64_extend_i32_s(aA * r)
	bc = base.I64_extend_i32_s(ay*r)*Z + h*o + bb*q + au*aa + ao*k + ag*V + G*l + z*W + x*n + t*Y
	bd = bc + A
	be = s*o + h*ad + bb*ae + au*q + ao*af + ag*k + G*ab + z*l + x*ac + t*n + bd>>(uint(C)%64)
	bf = be + ah
	bg = s*Y + h*n + w*o + au*Z + q*ao + ag*aa + G*k + z*V + x*l + t*W + bf>>(uint(ai)%64)
	bh = bg + A
	ce = bg - bh&aj
	*U(p.Add(a, v(u(d))+8)) = u(ce)
	av = base.I64_extend_i32_s(aH)
	bi = s*k + h*af + w*ab + y*l + F*ac + X*n + an*ad + o*av + x*ae + t*q + ba>>(uint(C)%64)
	bj = bi + ah
	ak = 4261412864
	cf = bi - bj&ak
	*U(p.Add(a, v(u(d))+28)) = u(cf)
	bk = s*n + h*ac + w*ad + y*o + ao*ae + ag*q + G*af + z*k + x*ab + t*l + bh>>(uint(C)%64)
	bl = bk + ah
	cg = bk - bl&ak
	*U(p.Add(a, v(u(d))+12)) = u(cg)
	bm = base.I64_extend_i32_s(aJ)
	bn = s*aa + h*q + w*k + y*V + F*l + X*W + an*n + av*Y + o*bm + t*Z + bj>>(uint(ai)%64)
	bo = bn + A
	ch = bn - bo&aj
	*U(p.Add(a, v(u(d))+32)) = u(ch)
	bp = -67108864
	bq = bl>>(uint(ai)%64) + (a5 - a6&bp)
	br = bq + A
	ci = a7 - a8&ak + j(v(br)>>(uint(C)%64))
	*U(p.Add(a, v(u(d))+20)) = u(ci)
	cj = bq - br&aj
	*U(p.Add(a, v(u(d))+16)) = u(cj)
	bs = s*q + h*ae + w*af + y*k + F*ab + X*l + an*ac + av*n + bm*ad + o*base.I64_extend_i32_s(aK) + bo>>(uint(C)%64)
	bt = bs + ah
	ck = bs - bt&ak
	*U(p.Add(a, v(u(d))+36)) = u(ck)
	bu = bt>>(uint(ai)%64)*19 + (bc - bd&bp)
	bv = bu + A
	cl = be - bf&ak + j(v(bv)>>(uint(C)%64))
	*U(p.Add(a, v(u(d))+4)) = u(cl)
	cm = bu - bv&aj
	*U(p.Add(a, u(d))) = u(cm)
	e = c + 96
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4)))
	aq = 19
	f = 25
	aM = *I(p.Add(a, u(e)))
	g = 26
	aN = *I(p.Add(a, v(u(e))+4))
	aO = *I(p.Add(a, v(u(e))+8))
	aP = *I(p.Add(a, v(u(e))+12))
	aQ = *I(p.Add(a, v(u(e))+16))
	aR = *I(p.Add(a, v(u(e))+20))
	aS = *I(p.Add(a, v(u(e))+24))
	aT = *I(p.Add(a, v(u(e))+28))
	aU = *I(p.Add(a, v(u(e))+32))
	K = (((((((((((ap*aq+16777216)>>(uint(f)%32)+aM)>>(uint(g)%32)+aN)>>(uint(f)%32)+aO)>>(uint(g)%32)+aP)>>(uint(f)%32)+aQ)>>(uint(g)%32)+aR)>>(uint(f)%32)+aS)>>(uint(g)%32)+aT)>>(uint(f)%32)+aU)>>(uint(g)%32)+ap)>>(uint(f)%32)*aq + aM
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(K)
	aV = 16
	bF = i(u(K) >> (uint(aV) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 1))) = b(bF)
	aW = 8
	bG = i(u(K) >> (uint(aW) % 32))
	*B(p.Add(a, v(u(l0))+1)) = b(bG)
	L = aN + K>>(uint(g)%32)
	bH = i(u(L) >> 14)
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 5, 1))) = b(bH)
	ar = 6
	bI = i(u(L) >> (uint(ar) % 32))
	*B(p.Add(a, v(u(l0))+4)) = b(bI)
	as = 2
	aX = 24
	al = 3
	bJ = L<<(uint(as)%32) | i(u(K)>>(uint(aX)%32))&al
	*B(p.Add(a, v(u(l0))+3)) = b(bJ)
	N = aO + L>>(uint(f)%32)
	aY = 13
	bK = i(u(N) >> (uint(aY) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(bK)
	at = 5
	bL = i(u(N) >> (uint(at) % 32))
	*B(p.Add(a, v(u(l0))+7)) = b(bL)
	bM = N<<(uint(al)%32) | i(u(L&29360128)>>22)
	*B(p.Add(a, v(u(l0))+6)) = b(bM)
	O = aP + N>>(uint(g)%32)
	bN = i(u(O) >> 11)
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))) = b(bN)
	bO = i(u(O) >> (uint(al) % 32))
	*B(p.Add(a, v(u(l0))+10)) = b(bO)
	aZ = 21
	bP = O<<(uint(at)%32) | i(u(N&65011712)>>(uint(aZ)%32))
	*B(p.Add(a, v(u(l0))+9)) = b(bP)
	P = aQ + O>>(uint(f)%32)
	a0 = 18
	bQ = i(u(P) >> (uint(a0) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 15, 1))) = b(bQ)
	a1 = 10
	bR = i(u(P) >> (uint(a1) % 32))
	*B(p.Add(a, v(u(l0))+14)) = b(bR)
	bS = i(u(P) >> (uint(as) % 32))
	*B(p.Add(a, v(u(l0))+13)) = b(bS)
	Q = aR + P>>(uint(g)%32)
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))) = b(Q)
	bT = P<<(uint(ar)%32) | i(u(O&33030144)>>(uint(aq)%32))
	*B(p.Add(a, v(u(l0))+12)) = b(bT)
	bU = i(u(Q) >> (uint(aV) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 18, 1))) = b(bU)
	bV = i(u(Q) >> (uint(aW) % 32))
	*B(p.Add(a, v(u(l0))+17)) = b(bV)
	R = aS + Q>>(uint(f)%32)
	bW = i(u(R) >> 15)
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 21, 1))) = b(bW)
	bX = i(u(R) >> 7)
	*B(p.Add(a, v(u(l0))+20)) = b(bX)
	a2 = 1
	bY = R<<(uint(a2)%32) | i(u(Q)>>(uint(aX)%32))&a2
	*B(p.Add(a, v(u(l0))+19)) = b(bY)
	S = aT + R>>(uint(g)%32)
	bZ = i(u(S) >> (uint(aY) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))) = b(bZ)
	b0 = i(u(S) >> (uint(at) % 32))
	*B(p.Add(a, v(u(l0))+23)) = b(b0)
	b1 = S<<(uint(al)%32) | i(u(R&58720256)>>23)
	*B(p.Add(a, v(u(l0))+22)) = b(b1)
	T = aU + S>>(uint(f)%32)
	b2 = i(u(T) >> 12)
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 27, 1))) = b(b2)
	a3 = 4
	b3 = i(u(T) >> (uint(a3) % 32))
	*B(p.Add(a, v(u(l0))+26)) = b(b3)
	b4 = T<<(uint(a3)%32) | i(u(S&31457280)>>(uint(aZ)%32))
	*B(p.Add(a, v(u(l0))+25)) = b(b4)
	am = ap + T>>(uint(g)%32)
	b5 = i(u(am) >> (uint(a1) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 30, 1))) = b(b5)
	b6 = i(u(am) >> (uint(as) % 32))
	*B(p.Add(a, v(u(l0))+29)) = b(b6)
	b7 = i(u(am&33292288) >> (uint(a0) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 31, 1))) = b(b7)
	b8 = am<<(uint(ar)%32) | i(u(T&66060288)>>20)
	*B(p.Add(a, v(u(l0))+28)) = b(b8)
	Fn3737(m, c+304, 32)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	m.G0 = c + 336
	return
	goto e
}
func Fn2454(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, n, h, o, q, j, f, r, s, g, c, t, w, x, l, y i
	var b, z, A, d i
	_ = A
	e = 0
	if l0 == e {
		d = e
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	if l1|n == 0 {
		d = e
		goto a
	}
	if l2 == 0 {
		goto d
	}
	h = 0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 17636768, 4)))
	q = Fn9564(m, o)
	a = m.M
	if base.B2i32(q == h) == 0 {
		d = h
		goto a
	}
d:
	if l1 == 0 {
		goto c
	}
	j = 17636776
e:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if f == 0 {
		goto f
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 112, 4)))
	if r != l1 {
		j = f + 100
		goto e
	}
g:
	b = 0
b:
	if l2 == 0 {
		d = b
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, 0, 17636768, 4)))
	A = Fn9562(m, z)
	a = m.M
	d = b
a:
	return d
c:
	g = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 17636780, 4)))
	t = *I(p.Add(a, k[0]))
	if t != 0 {
		goto h
	}
	if c != 0 {
		b = g
		goto b
	}
	w = 0
	*I(p.Add(a, k[0])) = l0
	l = w
i:
	y = 0
	*I(p.Add(a, k[1])) = l0
	*I(p.Add(a, v(u(l0))+104)) = l
	*I(p.Add(a, v(u(l0))+108)) = y
	b = 1
	goto b
f:
	s = *I(p.Add(a, v(u(l0))+112))
	if s != 0 {
		goto g
	}
	*I(p.Add(a, v(u(l0))+112)) = l1
	goto c
h:
	if c == 0 {
		b = g
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	if x != 0 {
		b = g
		goto b
	}
	*I(p.Add(a, v(u(c))+108)) = l0
	l = c
	goto i
}
func Fn2793(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, b, d, e, f, n, o, q, g, r, s, h, t, w, x, y i
	var z, j, k, c i
	l = m.G0
	b = l - 48
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if d != 0 {
		goto d
	}
	c = 0
b:
	m.G0 = b + 48
	return c
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	if -1 < e {
		c = e
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = f
	*I(p.Add(a, v(u(b))+40)) = f
	base.MemoryFill(m, b, i(0), i(40))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 128, 4)))
	if n == 0 {
		goto e
	}
	*J(p.Add(a, v(u(b))+12)) = -4294967292
	*I(p.Add(a, v(u(b))+8)) = b + 40
	*I(p.Add(a, v(u(b))+4)) = 2
	*I(p.Add(a, u(b))) = 294005
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	g = Fn2909(m, o, q, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if g < 1 {
		goto f
	}
	if b != 0 {
		goto g
	}
	h = 0
h:
	if h == 0 {
		goto a
	}
	t = Fn3822(m, b, b+44)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	if t != 0 {
		goto a
	}
i:
	c = -1
	goto b
a:
	k = *I(p.Add(a, v(u(b))+44))
	*I(p.Add(a, v(u(l0))+92)) = k
	c = k
	goto b
f:
	j = -1
	if g != j {
		c = j
		goto b
	}
	goto a
e:
	x = i(*B(p.Add(a, v(u(d))+17)))
	if x&8 == 0 {
		goto a
	}
	y = Fn2721(m, l0, 37, 0, b+44)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	if y < 1 {
		goto i
	}
	goto a
c:
	return 0
g:
	s = *I(p.Add(a, v(u(b))+16))
	h = base.B2i32(s != -1)
	goto h
}
func Fn2794(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, e, o, c, q, d, r, f, s, g, t, w, x, h i
	var y, z i
	var A, B, k, C, D j
	l = m.G0
	b = l - 96
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4))) = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	e = Fn1172(m, n, b+92)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if 0 <= e {
		goto b
	}
	h = -1
c:
	y = *I(p.Add(a, v(u(b))+92))
	Fn3734(m, y, 531193, 1263)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.G0 = b + 96
	return h
b:
	c = b + 32
	q = *I(p.Add(a, v(u(b))+92))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = -1
	*I(p.Add(a, v(u(c))+12)) = e
	*I(p.Add(a, v(u(c))+8)) = q
	*I(p.Add(a, v(u(c))+4)) = 5
	*I(p.Add(a, u(c))) = 303885
	d = b + 12
	r = *I(p.Add(a, v(u(b))+92))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = -1
	*I(p.Add(a, v(u(d))+12)) = e
	*I(p.Add(a, v(u(d))+8)) = r
	*I(p.Add(a, v(u(d))+4)) = 5
	*I(p.Add(a, u(d))) = 133796
	f = b + 28
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 4))) = s
	g = b + 20
	A = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 8))) = A
	B = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, v(u(b))+52)) = B
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 8))) = k
	*I(p.Add(a, u(f))) = 0
	*J(p.Add(a, u(g))) = k
	t = *I(p.Add(a, u(f)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 4))) = t
	C = *J(p.Add(a, u(g)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 8))) = C
	D = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, v(u(b))+72)) = D
	w = Fn2720(m, l0, b+32)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		h = w
		goto c
	}
a:
	return 0
}
func Fn2993(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, d, c, h, j, k, l, n, o, q, r, e, s, t, w i
	var x, y, z, A, B, C, f i
	_, _ = o, B
	g = m.G0
	b = g - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if d != 0 {
		goto c
	}
	c = 9359917
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	if h != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 527426, 450, 295909)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = c
	*I(p.Add(a, u(b))) = l
	Fn2574(m, 6, 236, 174522, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = 0
f:
	m.G0 = b + 32
	return f
c:
	c = d
	goto d
e:
	o = Fn2576(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+76))
	e = m.T0[r].(func(*base.Module, i, i, i) i)(m, l1, l2, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if e != 0 {
		goto b
	}
	t = Fn2579(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn2573(m, 527426, 458, 295909)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = c
	*I(p.Add(a, v(u(b))+16)) = z
	Fn2574(m, 6, 233, 174522, b+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	B = Fn2580(m)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		f = e
		goto f
	}
a:
	return 0
}
func Fn3372(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, b, n, o, q, f, r, s, t, w, x, d, c, g, y, h i
	var z, A, B, e i
	var k, C, D j
	l = m.G0
	b = l - 80
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if n&l3 != 0 {
		goto d
	}
c:
	Fn2571(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn2573(m, 531420, 951, 447747)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 6, 147, f, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = -2
b:
	m.G0 = b + 80
	return e
d:
	if l2 == 0 {
		goto e
	}
	s = Fn3368(m, l0, -1, l3, l4, 0, l1)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		e = s
		goto b
	}
a:
	return 0
e:
	if l1 != 0 {
		goto f
	}
	d = 9359917
g:
	c = b + 32
	g = 0
	if d == g {
		h = g
		goto h
	}
	y = Fn9478(m, d)
	a = m.M
	h = y
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = -1
	*I(p.Add(a, v(u(c))+12)) = h
	*I(p.Add(a, v(u(c))+8)) = d
	*I(p.Add(a, v(u(c))+4)) = 4
	*I(p.Add(a, u(c))) = 66308
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = k
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 4))) = z
	C = *J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 8))) = C
	D = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 8))) = D
	A = Fn3361(m, l0, b+32)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = A
	goto b
f:
	w = Fn2817(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = w
	goto g
}
func Fn3469(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, c, n, o, d, q, r, h, j, s, t, b, w, x, y, z i
	var f, k, A, B, g, C, D, E, F, G, H, J, K, L, N, O i
	var P, Q, R, e i
	l = m.G0
	c = l - 32
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if n != 0 {
		d = 0
		goto g
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = base.B2i32(o == 0)
g:
	q = Fn3790(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	if d != 0 {
		b = l0
		goto h
	}
	h = c + 4
	j = 0
	s = Fn3783(m, h, j)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		e = j
		goto c
	}
	b = h
h:
	w = Fn3468(m, b, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto d
	}
	y = Fn3468(m, b, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto d
	}
	f = 0
	if c == f {
		g = f
		goto f
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if k == 0 {
		g = f
		goto f
	}
	A = *I(p.Add(a, v(u(b))+12))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = A - B
	g = 1
f:
	if g == 0 {
		goto d
	}
	if d != 0 {
		goto i
	}
	C = Fn3789(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto e
	}
i:
	E = Fn3788(m, l0, 48, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	H = Fn3467(m, l0, G)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H == 0 {
		goto b
	}
	if d != 0 {
		goto j
	}
	K = Fn3468(m, l0, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto b
	}
	N = Fn3468(m, l0, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		e = 0
		goto c
	}
j:
	P = Fn3775(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	e = base.B2i32(P != 0)
c:
	m.G0 = c + 32
	return e
b:
	e = 0
	goto c
a:
	return 0
e:
	Fn3797(m, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
d:
	if d != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn3649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aI, f, c, s, t, l, aJ, aK, aL, aM, aN, O, aO, A, d, aP i
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, C, D, E, ab i
	var g, h, w, x, n, o, ac, aQ, ad, aR, ae, aS, aT, aU, aV, af i
	var ag, ah, aW, aX, aY, F, ai, aZ, aj, a0, ak, a1, a2, a3, a4, a5 i
	var a6, a7, al, a8, a9, ba, bb, bc, G, am, bd, H, e, be, an, ao i
	var ap, aq, ar, as, at, au, av, aw, ax, J, K, L, ay, j, k, y i
	var z, q, r, az, bf, aA, bg, aB, bh, bi, bj, bk, aC, aD, aE, bl i
	var bm, bn, N, aF, bo, aG, bp, aH, bq, br, bs, bt, bu, bv, bw i
	_, _ = a6, bv
	aI = m.G0
	f = aI - 16
	m.G0 = f
	c = l0 + 32
	s = l1
	t = l2
	l = l3
c:
	if u(l) < 1073741824 {
		goto d
	}
	aJ = Fn2811(m, l0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = aJ
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	aM = *I(p.Add(a, v(u(l0))+100))
	aN = *I(p.Add(a, v(u(l0))+100))
	O = f + 12
	aO = m.G0
	A = 16
	d = aO - A
	m.G0 = d
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 7, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 15, 1))) = b(P)
	Q = i(*B(p.Add(a, v(u(c))+6)))
	*B(p.Add(a, v(u(d))+14)) = b(Q)
	R = i(*B(p.Add(a, v(u(c))+5)))
	*B(p.Add(a, v(u(d))+13)) = b(R)
	S = i(*B(p.Add(a, v(u(c))+4)))
	*B(p.Add(a, v(u(d))+12)) = b(S)
	T = i(*B(p.Add(a, v(u(c))+3)))
	*B(p.Add(a, v(u(d))+11)) = b(T)
	U = i(*B(p.Add(a, v(u(c))+2)))
	*B(p.Add(a, v(u(d))+10)) = b(U)
	V = i(*B(p.Add(a, v(u(c))+1)))
	*B(p.Add(a, v(u(d))+9)) = b(V)
	W = i(*B(p.Add(a, u(c))))
	*B(p.Add(a, v(u(d))+8)) = b(W)
	X = 8
	Y = 24
	Z = S | R<<(uint(X)%32) | Q<<(uint(A)%32) | P<<(uint(Y)%32)
	*I(p.Add(a, v(u(d))+4)) = Z
	aa = W | V<<(uint(X)%32) | U<<(uint(A)%32) | T<<(uint(Y)%32)
	*I(p.Add(a, u(d))) = aa
	C = t
	D = s
	E = 1073741824
	ab = aP
	g = Z
	h = aa
	w = 0
e:
	x = ab & 7
	if E == 0 {
		goto f
	}
	if x != 0 {
		af = g
		ag = h
		ah = w
		goto g
	}
	Fn3608(m, d, aL, aM+128, aN+256)
	a = m.M
	n = *I(p.Add(a, v(u(d))+4))
	*B(p.Add(a, v(u(d))+12)) = b(n)
	o = *I(p.Add(a, u(d)))
	*B(p.Add(a, v(u(d))+8)) = b(o)
	ac = 24
	aQ = i(u(n) >> (uint(ac) % 32))
	*B(p.Add(a, v(u(d))+15)) = b(aQ)
	ad = 16
	aR = i(u(n) >> (uint(ad) % 32))
	*B(p.Add(a, v(u(d))+14)) = b(aR)
	ae = 8
	aS = i(u(n) >> (uint(ae) % 32))
	*B(p.Add(a, v(u(d))+13)) = b(aS)
	aT = i(u(o) >> (uint(ac) % 32))
	*B(p.Add(a, v(u(d))+11)) = b(aT)
	aU = i(u(o) >> (uint(ad) % 32))
	*B(p.Add(a, v(u(d))+10)) = b(aU)
	aV = i(u(o) >> (uint(ae) % 32))
	*B(p.Add(a, v(u(d))+9)) = b(aV)
	af = n
	ag = o
	ah = w + 1
g:
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+8+x)), 0, 1))))
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	aY = aW ^ aX
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))) = b(aY)
	F = 1
	C = C + F
	D = D + F
	E = E + -1
	ab = x + F
	g = af
	h = ag
	w = ah
	goto e
d:
	if l == 0 {
		goto b
	}
	a8 = Fn2811(m, l0)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = a8
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	bb = *I(p.Add(a, v(u(l0))+100))
	bc = *I(p.Add(a, v(u(l0))+100))
	G = 8
	am = f + G
	bd = m.G0
	H = 16
	e = bd - H
	m.G0 = e
	be = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 7, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 15, 1))) = b(an)
	ao = i(*B(p.Add(a, v(u(c))+6)))
	*B(p.Add(a, v(u(e))+14)) = b(ao)
	ap = i(*B(p.Add(a, v(u(c))+5)))
	*B(p.Add(a, v(u(e))+13)) = b(ap)
	aq = i(*B(p.Add(a, v(u(c))+4)))
	*B(p.Add(a, v(u(e))+12)) = b(aq)
	ar = i(*B(p.Add(a, v(u(c))+3)))
	*B(p.Add(a, v(u(e))+11)) = b(ar)
	as = i(*B(p.Add(a, v(u(c))+2)))
	*B(p.Add(a, v(u(e))+10)) = b(as)
	at = i(*B(p.Add(a, v(u(c))+1)))
	*B(p.Add(a, v(u(e))+9)) = b(at)
	au = i(*B(p.Add(a, u(c))))
	*B(p.Add(a, v(u(e))+8)) = b(au)
	av = 24
	aw = aq | ap<<(uint(G)%32) | ao<<(uint(H)%32) | an<<(uint(av)%32)
	*I(p.Add(a, v(u(e))+4)) = aw
	ax = au | at<<(uint(G)%32) | as<<(uint(H)%32) | ar<<(uint(av)%32)
	*I(p.Add(a, u(e))) = ax
	J = t
	K = s
	L = l
	ay = be
	j = aw
	k = ax
	y = 0
h:
	z = ay & 7
	if L == 0 {
		goto i
	}
	if z != 0 {
		aC = j
		aD = k
		aE = y
		goto j
	}
	Fn3608(m, e, ba, bb+128, bc+256)
	a = m.M
	q = *I(p.Add(a, v(u(e))+4))
	*B(p.Add(a, v(u(e))+12)) = b(q)
	r = *I(p.Add(a, u(e)))
	*B(p.Add(a, v(u(e))+8)) = b(r)
	az = 24
	bf = i(u(q) >> (uint(az) % 32))
	*B(p.Add(a, v(u(e))+15)) = b(bf)
	aA = 16
	bg = i(u(q) >> (uint(aA) % 32))
	*B(p.Add(a, v(u(e))+14)) = b(bg)
	aB = 8
	bh = i(u(q) >> (uint(aB) % 32))
	*B(p.Add(a, v(u(e))+13)) = b(bh)
	bi = i(u(r) >> (uint(az) % 32))
	*B(p.Add(a, v(u(e))+11)) = b(bi)
	bj = i(u(r) >> (uint(aA) % 32))
	*B(p.Add(a, v(u(e))+10)) = b(bj)
	bk = i(u(r) >> (uint(aB) % 32))
	*B(p.Add(a, v(u(e))+9)) = b(bk)
	aC = q
	aD = r
	aE = y + 1
j:
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+8+z)), 0, 1))))
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))))
	bn = bl ^ bm
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))) = b(bn)
	N = 1
	J = J + N
	K = K + N
	L = L + -1
	ay = z + N
	j = aC
	k = aD
	y = aE
	goto h
a:
	return 0
k:
	a5 = *I(p.Add(a, v(u(f))+12))
	a6 = Fn2812(m, l0, a5)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	al = 1073741824
	s = s + al
	t = t + al
	l = l + -1073741824
	goto c
f:
	if w == 0 {
		goto l
	}
	*B(p.Add(a, v(u(c))+4)) = b(g)
	*B(p.Add(a, u(c))) = b(h)
	ai = 24
	aZ = i(u(g) >> (uint(ai) % 32))
	*B(p.Add(a, v(u(c))+7)) = b(aZ)
	aj = 16
	a0 = i(u(g) >> (uint(aj) % 32))
	*B(p.Add(a, v(u(c))+6)) = b(a0)
	ak = 8
	a1 = i(u(g) >> (uint(ak) % 32))
	*B(p.Add(a, v(u(c))+5)) = b(a1)
	a2 = i(u(h) >> (uint(ai) % 32))
	*B(p.Add(a, v(u(c))+3)) = b(a2)
	a3 = i(u(h) >> (uint(aj) % 32))
	*B(p.Add(a, v(u(c))+2)) = b(a3)
	a4 = i(u(h) >> (uint(ak) % 32))
	*B(p.Add(a, v(u(c))+1)) = b(a4)
l:
	*I(p.Add(a, u(O))) = x
	m.G0 = d + 16
	goto k
b:
	m.G0 = f + 16
	return 1
m:
	bu = *I(p.Add(a, v(u(f))+8))
	bv = Fn2812(m, l0, bu)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto b
i:
	if y == 0 {
		goto n
	}
	*B(p.Add(a, v(u(c))+4)) = b(j)
	*B(p.Add(a, u(c))) = b(k)
	aF = 24
	bo = i(u(j) >> (uint(aF) % 32))
	*B(p.Add(a, v(u(c))+7)) = b(bo)
	aG = 16
	bp = i(u(j) >> (uint(aG) % 32))
	*B(p.Add(a, v(u(c))+6)) = b(bp)
	aH = 8
	bq = i(u(j) >> (uint(aH) % 32))
	*B(p.Add(a, v(u(c))+5)) = b(bq)
	br = i(u(k) >> (uint(aF) % 32))
	*B(p.Add(a, v(u(c))+3)) = b(br)
	bs = i(u(k) >> (uint(aG) % 32))
	*B(p.Add(a, v(u(c))+2)) = b(bs)
	bt = i(u(k) >> (uint(aH) % 32))
	*B(p.Add(a, v(u(c))+1)) = b(bt)
n:
	*I(p.Add(a, u(am))) = z
	m.G0 = e + 16
	goto m
}
func Fn3873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, o, b, g, k, q, d, e, r, s, j, l, t, h, w, x i
	var y, z, A, n, B, C, D, E, c i
	f = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	if l0 == f {
		d = f
		goto c
	}
	if l1 == 0 {
		d = f
		goto c
	}
	g = l0
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if k == 0 {
		d = f
		goto c
	}
	q = Fn9471(m, l1, k)
	a = m.M
	if q != 0 {
		goto e
	}
	d = g
c:
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e
	if d != 0 {
		goto f
	}
	c = -1
a:
	m.G0 = b + 16
	return c
e:
	g = g + 20
	goto d
f:
	r = Fn3874(m, d, l1, 0, b+12)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == 0 {
		c = e
		goto a
	}
	j = *I(p.Add(a, v(u(b))+12))
	if l4 == 0 {
		goto g
	}
	if u(l4) < u(j) {
		c = e
		goto a
	}
g:
	if j != 0 {
		goto h
	}
	l = Fn3731(m, 1, 523578, 1631)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if l == 0 {
		c = e
		goto a
	}
	n = l
i:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	Fn3736(m, B, C, 523578, 1648)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		*I(p.Add(a, u(l2))) = n
		E = *I(p.Add(a, v(u(b))+12))
		*I(p.Add(a, u(l3))) = E
		c = 1
		goto a
	}
b:
	return 0
h:
	h = Fn3730(m, j, 523578, 1637)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if h == 0 {
		c = e
		goto a
	}
	x = Fn3874(m, d, l1, h, b+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x != 0 {
		n = h
		goto i
	}
	z = *I(p.Add(a, v(u(b))+12))
	Fn3736(m, h, z, 523578, 1643)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	c = e
	goto a
}
func Fn4641(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, l, n, o, e, q, r, s, c, f, t, g, w, x, d i
	var h, y, z j
	k = m.G0
	b = k - 80
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))))
	if l&6 != 0 {
		goto d
	}
c:
	Fn2571(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn2573(m, 531642, 1184, 311623)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 6, 147, e, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = -2
b:
	m.G0 = b + 80
	return d
d:
	r = Fn3360(m, l0, 1010958)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto e
	}
	d = -1
	goto b
a:
	return 0
e:
	c = b + 32
	if l1|l2 != 0 {
		goto f
	}
	f = 9359917
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = -1
	*I(p.Add(a, v(u(c))+12)) = l2
	*I(p.Add(a, v(u(c))+8)) = f
	*I(p.Add(a, v(u(c))+4)) = 5
	*I(p.Add(a, u(c))) = 311656
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 8))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = h
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 4))) = t
	y = *J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 8))) = y
	z = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 8))) = z
	g = Fn3365(m, l0, b+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if g < 1 {
		d = g
		goto b
	}
	Fn3734(m, l1, 531642, 1207)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = 1
	goto b
f:
	f = l1
	goto g
}
func Fn4714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var f, n, b, g, o, q, r, h, s, t, d, w, j, c, x, y i
	var z, k, A, l, B, e i
	_ = y
	f = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = l1
	*I(p.Add(a, v(u(b))+16)) = l2
	g = Fn1144(m, b+16, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	r = Fn1358(m, q)
	a = m.M
	h = base.I32_div_s(r+7, i(8))
	if g <= h+-11 {
		goto c
	}
	Fn2571(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn2573(m, 523385, 39, 898800)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 4, 112, d, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = d
b:
	m.G0 = b + 32
	return e
c:
	j = h + 1
	c = Fn3730(m, j, 523385, 42)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c == 0 {
		e = f
		goto b
	}
	*I(p.Add(a, v(u(b))+12)) = c
	y = Fn1144(m, b+16, b+12)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = Fn4592(m, g, c, l3, l5, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if 1 <= k {
		goto d
	}
	l = 0
e:
	Fn3736(m, c, j, 523385, 53)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		e = l
		goto b
	}
a:
	return 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = k
	l = 1
	goto e
}
func Fn4718(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.M
	var d, a, b, c, e i
	switch l0 + -1094 {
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
		goto l
	default:
	}
	d = 18
	if l0 != 257 {
		goto m
	}
	b = d
	c = 9588336
b:
	*I(p.Add(f, base.MemoryEA(m, v(u(l1)), 0, 4))) = b
	e = c
n:
	return e
a:
	b = 19
	c = a
	goto b
h:
	a = 9588704
	goto a
g:
	a = 9588672
	goto a
f:
	a = 9588640
	goto a
e:
	a = 9588608
	goto a
d:
	a = 9588576
	goto a
c:
	a = 9588544
	goto a
k:
	a = 9588512
	goto a
j:
	a = 9588480
	goto a
i:
	a = 9588448
	goto a
l:
	a = 9588416
	goto a
m:
	if l0 == 64 {
		goto o
	}
	if l0 != 4 {
		e = 0
		goto n
	}
	b = d
	c = 9588368
	goto b
o:
	b = 15
	c = 9588386
	goto b
}
func Fn4720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, c, r, s, j, t, n, b, d, e, k, w, x, l, y, f i
	var o, g, z, h i
	q = m.G0
	c = q - 16
	m.G0 = c
	if l2 != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	Fn2573(m, 525281, 265, 1070018)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	j = 0
	Fn2574(m, 4, 117, j, j)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	h = j
c:
	m.G0 = c + 16
	return h
e:
	switch l2 + -1094 {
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
	default:
	}
	switch l2 + -672 {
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
	n = 18
	if l2 != 257 {
		goto p
	}
	d = n
	e = 9588336
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = d
	k = e
q:
	if k != 0 {
		goto r
	}
	Fn2571(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	Fn2573(m, 525281, 271, 1070018)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	l = 0
	Fn2574(m, 4, 116, l, l)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		h = l
		goto c
	}
b:
	return 0
r:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	o = f + l4
	g = Fn3730(m, o, 525281, 275)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if g != 0 {
		goto s
	}
	h = 0
	goto c
a:
	d = 19
	e = b
	goto d
k:
	b = 9588704
	goto a
j:
	b = 9588672
	goto a
i:
	b = 9588640
	goto a
h:
	b = 9588608
	goto a
g:
	b = 9588576
	goto a
f:
	b = 9588544
	goto a
n:
	b = 9588512
	goto a
m:
	b = 9588480
	goto a
l:
	b = 9588448
	goto a
o:
	b = 9588416
	goto a
p:
	if l2 == 64 {
		goto t
	}
	if l2 != 4 {
		k = 0
		goto q
	}
	d = n
	e = 9588368
	goto d
t:
	d = 15
	e = 9588386
	goto d
s:
	if f == 0 {
		goto u
	}
	base.MemoryCopy(m, g, k, f)
u:
	if l4 == 0 {
		goto v
	}
	base.MemoryCopy(m, g+f, l3, l4)
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = g
	h = 1
	goto c
}
func Fn5627(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, c, n, o, d, q, r, s, b, t, w, x, e, y, z i
	var A, C, f, D, E, g, h, F, G, j, H, J i
	_ = r
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	c = Fn4149(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 1))))
	if o&1 != 0 {
		goto c
	}
	d = Fn2518(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	r = Fn2430(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	b = Fn3230(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn2573(m, 520594, 427, 433216)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 11, 524294, e, e)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		return -1
	}
a:
	return 0
b:
	return 0
d:
	z = Fn3224(m, b, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto e
	}
	g = 111
	h = 432
f:
	Fn2571(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn2573(m, 520594, h, 433216)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 11, g, j, j)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
g:
	Fn3229(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
e:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 20, 4)))
	if f == 0 {
		g = 124
		h = 445
		goto f
	}
	D = m.T0[f].(func(*base.Module, i, i) i)(m, b, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b
	return 1
}
func Fn5847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, y, c, e, f, g, d, h, t, w, x, z, A, C, D, k i
	var l, n, o, E, F, G, q, r i
	var H, K j
	s = 0
	y = m.G0
	c = y - 48
	m.G0 = c
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = H
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = K
	e = l2
	f = l3
	g = s
	d = l4
	h = s
a:
	if u(l4) <= u(h) {
		goto b
	}
	t = 16
	if u(d) < u(t) {
		goto c
	}
	w = t
d:
	x = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = x
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	A = Fn2725(m, z, c+32, c+28, c+8, x)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto e
	}
	D = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+8)) = D + 1
	k = w
	l = c + 32
	n = f
	o = e
f:
	if k == 0 {
		goto g
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	G = E ^ F
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(G)
	q = 1
	k = k + -1
	l = l + q
	n = n + q
	o = o + q
	goto f
b:
	m.G0 = c + 48
	return base.B2i32(g == 0)
c:
	w = d
	goto d
e:
	return 0
g:
	r = 16
	e = e + r
	f = f + r
	g = g | base.B2i32(A == 0)
	d = d + -16
	h = h + r
	goto a
}
func Fn5958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var n, o, q, r, s, t, w, g, x, y, h, c, d, e, f, z i
	var A, j, C, D, k, E, F, G, H, J, K, L, l i
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 1))))
	o = n&253 | l6<<1
	*B(p.Add(a, v(u(l0))+80)) = b(o)
	if l3 == 0 {
		goto f
	}
	q = Fn6056(m, l0, l3, l4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		l = 0
		goto b
	}
f:
	if l1 == 0 {
		goto c
	}
	s = *I(p.Add(a, v(u(l0))+60))
	if l2 == s {
		goto g
	}
	Fn2571(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn2573(m, 523201, 90, 85525)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 57, 105, g, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return 0
b:
	return l
a:
	return 0
c:
	K = Fn5966(m, l0, l5)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	l = K
	goto b
g:
	if l6 != 0 {
		goto h
	}
	y = *I(p.Add(a, base.MemoryEA(m, 0, 9635112, 4)))
	if y != 0 {
		goto d
	}
h:
	h = i(u(l2) >> 1)
	c = l1
	d = l1 + h
	e = h
	f = 0
i:
	if e == 0 {
		goto e
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	j = 1
	c = c + j
	d = d + j
	e = e + -1
	f = z ^ A | f
	goto i
d:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	H = m.T0[G].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H != 0 {
		goto c
	}
	return 0
e:
	if f&255 != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn2573(m, 523201, 59, 234615)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 57, 149, k, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return 0
	goto e
}
func Fn6754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, b, d, q, r, f, g, s, h, t, j, k, w, x, y, z i
	var l, A, B, C, c, D, E, F, G, e, H, n i
	o = m.G0
	b = o - 1040
	m.G0 = b
	d = Fn6755(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d != 0 {
		goto c
	}
	Fn6756(m, l3, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	n = 0
d:
	m.G0 = b + 1040
	return n
c:
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = f
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	if g != 0 {
		goto e
	}
	h = 0
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 12, 4)))
	if t == 0 {
		e = f
		goto b
	}
	j = 0
	k = 16
	w = Fn3891(m, b+k, 1024, b+12, j, 1, l5+k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto g
	}
	Fn2571(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn2573(m, 520283, 124, 1031672)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	l = 0
	Fn2574(m, 57, 159, l, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = j
b:
	Fn1088(m, d)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		n = e
		goto d
	}
a:
	return 0
e:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	h = s
	goto f
g:
	B = *I(p.Add(a, v(u(l5))+12))
	C = *I(p.Add(a, v(u(b))+12))
	c = 0
	D = Fn4250(m, -1, B, b+16, C, c, c, c, d, h, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, v(u(b))+12))
	Fn3737(m, b+16, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = D
	goto b
}
func Fn6892(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, h, a, j, k, l, n, o, q, r, s, t, w, x, y, d i
	var z, A, e, B, f, C, D, E, F, G, H, g i
	c = 0
	h = m.G0
	a = h - 2096
	m.G0 = a
	j = Fn3778(m, a+4, a+32, 2048, c)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	l = Fn3788(m, a+4, base.I64_extend_i32_u(l10), 2)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	o = Fn3774(m, a+4, 1)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	r = Fn3792(m, a+4, l3, l4)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	t = Fn3792(m, a+4, l5, l6)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	x = Fn3775(m, a+4)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto b
	}
	if l7 != 0 {
		goto c
	}
	d = 0
d:
	z = Fn3793(m, a+4, l7, d, 1)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto b
	}
	e = a + 2092
	if e != 0 {
		goto e
	}
	f = 0
f:
	if f == 0 {
		goto b
	}
	C = Fn3789(m, a+4)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto g
	}
b:
	Fn3797(m, a+4)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	g = c
h:
	m.G0 = a + 2096
	return g
g:
	F = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 2092, 4)))
	G = Fn6884(m, l0, l1, l2, a+32, F, l9, l10)
	b = m.M
	H = m.ExcPending
	if H == 0 {
		g = G
		goto h
	}
a:
	return 0
c:
	d = l8
	goto d
e:
	B = *I(p.Add(b, base.MemoryEA(m, v(u(a+4)), 12, 4)))
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 0, 4))) = B
	f = 1
	goto f
}
func Fn7128(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o, q, r, s, t i
	var w, x, y, z, A, B, C, D, E, F, G, H, J, K i
	if l0 == 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	Fn3736(m, b, c, 522644, 1369)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+68))
	Fn2032(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+24))
	Fn1363(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, v(u(l0))+28))
	Fn1363(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+32))
	Fn1363(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+36))
	Fn1363(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+40))
	Fn1363(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+4))
	Fn3734(m, t, 522644, 1376)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(l0))+20))
	Fn3734(m, x, 522644, 1377)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+12))
	Fn3734(m, z, 522644, 1378)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *I(p.Add(a, v(u(l0))+8))
	Fn3734(m, B, 522644, 1379)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, v(u(l0))+48))
	Fn3734(m, D, 522644, 1380)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, v(u(l0))+44))
	Fn3734(m, F, 522644, 1381)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, v(u(l0))+16))
	Fn3734(m, H, 522644, 1382)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn3734(m, l0, 522644, 1383)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn7315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var c, r, s, h, t, j, k, l, w, x, n, d, e, f, o, y i
	var g, q i
	c = l6
	if l0 != 0 {
		goto d
	}
	if l1 != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn2573(m, 521300, 608, 487906)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 57, 786690, h, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return 0
d:
	if u(c) <= 255 {
		goto f
	}
	return 0
e:
	if l4 != 0 {
		goto g
	}
	j = 0
h:
	k = 1
	l = l3 + j + c + k
	w = base.I32_rem_u_s(l, c)
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = l - w
	return k
a:
	return 0
g:
	j = l5
	goto h
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))) = b(c)
	x = 1
	*B(p.Add(a, u(l0))) = b(x)
	n = l0 + 2
	if l3 == 0 {
		goto i
	}
	base.MemoryCopy(m, n, l2, l3)
i:
	d = n + l3
	if l4 == 0 {
		e = d
		goto b
	}
	if l5 == 0 {
		e = d
		goto b
	}
	if l5 == 0 {
		goto j
	}
	base.MemoryCopy(m, d, l4, l5)
j:
	e = d + l5
b:
	f = e - l0
	o = c + f + -1
	y = base.I32_rem_u_s(o, c)
	g = o - y
	if g == f {
		goto c
	}
	q = g - f
	if q == 0 {
		goto c
	}
	base.MemoryFill(m, e, i(0), q)
c:
	if l1 == 0 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = g
k:
	return 1
}
func Fn7457(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, a, h, j, k, e, f, l, n, o, q, r, s, c i
	d = 0
	g = m.G0
	a = g - 352
	m.G0 = a
	if l0 == d {
		c = d
		goto b
	}
	if l1 == 0 {
		goto c
	}
	h = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if h == 0 {
		goto c
	}
	j = Fn7478(m, l0, l1)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		c = d
		goto b
	}
	e = Fn3819(m, l1, 66308)
	b = m.M
	if e == 0 {
		goto c
	}
	base.MemoryFill(m, a+288, i(0), i(50))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 284, 4))) = a + 288
	base.MemoryFill(m, a+16, i(0), i(256))
	*I(p.Add(b, v(u(a))+12)) = a + 16
	f = Fn3819(m, l1, 155499)
	b = m.M
	l = Fn3856(m, e, a+284, 50)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto d
	}
	if f == 0 {
		goto e
	}
	o = Fn3856(m, f, a+12, 256)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		goto d
	}
e:
	r = Fn7479(m, l0, a+288, a+16)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto d
	}
c:
	c = 1
b:
	m.G0 = a + 352
	return c
d:
	c = 0
	goto b
a:
	return 0
}
func Fn9010(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, j, k, l, n, o, q, r, s, d, e, t, f, g, w, x i
	var y, h, z, A, C i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if l5 != 0 {
		goto d
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if j == k {
		goto b
	}
e:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 20, 4)))
	m.T0[A].(func(*base.Module, i, i, i, i, i, i))(m, h, l1, l2, l3, l4, l5)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto f
	}
	return
b:
	q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 53, 1))) = b(q)
	r = *I(p.Add(a, v(u(l1))+4))
	if l3 != r {
		goto a
	}
	s = 1
	*B(p.Add(a, v(u(l1))+52)) = b(s)
	d = *I(p.Add(a, v(u(l1))+16))
	if d != 0 {
		goto g
	}
	e = 1
	*I(p.Add(a, v(u(l1))+36)) = e
	*I(p.Add(a, v(u(l1))+24)) = l4
	*I(p.Add(a, v(u(l1))+16)) = l2
	if l4 != e {
		goto a
	}
	t = *I(p.Add(a, v(u(l1))+48))
	if t == 1 {
		goto c
	}
a:
	return
d:
	if l0 == c {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	o = Fn9471(m, l, n)
	a = m.M
	if o != 0 {
		goto e
	}
	goto b
c:
	y = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 54, 1))) = b(y)
	goto a
g:
	if d != l2 {
		goto h
	}
	f = *I(p.Add(a, v(u(l1))+24))
	if f != 2 {
		g = f
		goto i
	}
	*I(p.Add(a, v(u(l1))+24)) = l4
	g = l4
i:
	if g != 1 {
		goto a
	}
	w = *I(p.Add(a, v(u(l1))+48))
	if w == 1 {
		goto c
	}
	goto a
h:
	x = *I(p.Add(a, v(u(l1))+36))
	*I(p.Add(a, v(u(l1))+36)) = x + 1
	goto c
f:
	return
}
func Fn9496(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, l, n, s, d, o, q, t, w, x, y, z, A, K, C, L i
	var r, N, D, j, O, P, E, c, e, f, g, Q, R, S, T, U i
	var V, F, W, X, Y, Z, aa, G i
	_, _ = O, Y
	J = m.G0
	l = J - 16
	m.G0 = l
	n = Fn9478(m, l0)
	a = m.M
	if u(n) < 6 {
		goto a
	}
	if u(n+-6) < u(l1) {
		goto a
	}
	s = l0 + n - l1
	d = s + -6
	o = d
	q = 758850
	t = 6
b:
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if w != x {
		goto c
	}
	y = 1
	z = t + -1
	if z != 0 {
		o = o + y
		q = q + y
		t = z
		goto b
	}
	A = 0
d:
	if A == 0 {
		goto e
	}
a:
	K = m.G1
	C = 28
	*I(p.Add(a, base.MemoryEA(m, v(u(K+C)), 0, 4))) = C
f:
	G = -1
g:
	m.G0 = l + 16
	return G
e:
	L = m.G1
	r = -99
h:
	N = m.G0
	D = 16
	j = N - D
	m.G0 = j
	O = Fn9092(m, 0, j)
	a = m.M
	P = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	E = 4
	c = P*65537 ^ (i(u(j)>>(uint(E)%32)) + d)
	e = 15
	f = 32
	g = 65
	Q = i(u(c)>>25)&e | i(u(c)>>24)&f + g
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 5, 1))) = b(Q)
	R = i(u(c)>>20)&e | i(u(c)>>19)&f + g
	*B(p.Add(a, v(u(d))+4)) = b(R)
	S = i(u(c)>>(uint(e)%32))&e | i(u(c)>>14)&f + g
	*B(p.Add(a, v(u(d))+3)) = b(S)
	T = i(u(c)>>10)&e | i(u(c)>>9)&f + g
	*B(p.Add(a, v(u(d))+2)) = b(T)
	U = i(u(c)>>5)&e | i(u(c)>>(uint(E)%32))&f + g
	*B(p.Add(a, v(u(d))+1)) = b(U)
	V = c&e | c<<1&f + g
	*B(p.Add(a, u(d))) = b(V)
	m.G0 = j + D
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 384
	F = Fn9209(m, l0, l2&-503336961|335564800, l)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto i
	}
	if -1 < F {
		G = F
		goto g
	}
	if r == 0 {
		goto j
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(L+28)), 0, 4)))
	if X == 20 {
		r = r + 1
		goto h
	}
j:
	Y = 0
	Z = i(*H(p.Add(a, base.MemoryEA(m, 0, 758854, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(s+-2)), 0, 2))) = h(Z)
	aa = *I(p.Add(a, k[2]))
	*I(p.Add(a, u(d))) = aa
	goto f
c:
	A = w - x
	goto d
i:
	return 0
}
func Fn9839(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, e, o, q, r, f, s, g, t, w, x, y, z, A, C, h i
	var D, E, F, G, H, J, K, L, N, O, P, Q, j, R, S, T i
	var c i
	var k, l d
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 128, 4)))
	k = m.T0[q].(func(*base.Module, i) d)(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	f = 0
	s = m.G1
	g = s + 384
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8964, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 72, 4)))
	if x == 3 {
		c = f
		goto a
	}
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 106, 1))))
	if A != 0 {
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 128, 4)))
	l = m.T0[E].(func(*base.Module, i) d)(m, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *I(p.Add(a, u(g)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8964, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 72, 4)))
	if J == 3 {
		c = f
		goto a
	}
	K = *I(p.Add(a, v(u(l0))+4))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 106, 1))))
	if N != 0 {
		goto c
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	if O != 1 {
		goto d
	}
	P = *I(p.Add(a, v(u(l0))+16))
	Q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(P)), 106, 1))) = b(Q)
d:
	if base.F64_lt(k, l) != 0 {
		c = -1
		goto a
	}
	return base.F64_ne(k, l)
b:
	return 0
a:
	return c
c:
	j = -1
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	if R != 1 {
		c = j
		goto a
	}
	S = *I(p.Add(a, v(u(l0))+16))
	T = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(S)), 106, 1))) = b(T)
	c = j
	goto a
}
func Fn9916(m *base.Module, l0 int32) float64 {
	a := m.M
	var k, c, l, n, o, q, e, r, s, t, w, f, x, y, z, g i
	var A, C, D, E, F, G, H, J, K, h i
	var L, N, j d
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 128, 4)))
	L = m.T0[n].(func(*base.Module, i) d)(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = m.G1
	e = q + 384
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8964, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 72, 4)))
	if t != 3 {
		goto b
	}
	w = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(w)
	return d(0)
a:
	return d(0)
b:
	f = *I(p.Add(a, v(u(l0))+116))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 106, 1))))
	if y == 0 {
		z = 0
		*B(p.Add(a, v(u(l0))+106)) = b(z)
		return L
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 128, 4)))
	N = m.T0[C].(func(*base.Module, i) d)(m, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, u(e)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8964, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 72, 4)))
	if G == 3 {
		H = i(*B(p.Add(a, v(u(l0))+105)))
		*B(p.Add(a, v(u(l0))+106)) = b(H)
		return d(0)
	}
	J = *I(p.Add(a, v(u(l0))+116))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(h)
	if h != 0 {
		goto c
	}
	j = N
d:
	return j
c:
	j = d(0)
	goto d
}
func Fn9975(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, t, w, x, y, z, A, C, D, E, F, G, c, h, j, l i
	var H, n, J, d, o, K, e, q, L, N, r, s, f i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if g == 0 {
		goto d
	}
	t = *I(p.Add(a, v(u(l0))+116))
	w = Fn12008(m, l1, g, t, 15)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto c
	}
d:
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 664, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, v(u(l0))+116))
	E = *I(p.Add(a, v(u(l0))+128))
	F = Fn13018(m, l0, A, D, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto c
	}
	c = i(*B(p.Add(a, v(u(l0))+98)))
	h = c + -14
	j = h & 255
	if 5 < u(j) {
		goto e
	}
	if i(base.Ui32(i(57))>>(uint(j)%32))&1 != 0 {
		goto f
	}
e:
	if u(c) < 17 {
		goto g
	}
	l = c + -226
h:
	n = l
i:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(n<<2+i(k[3]))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4))) = J
	d = 0
	o = *I(p.Add(a, v(u(l0))+128))
	if o == d {
		f = d
		goto b
	}
	K = *I(p.Add(a, v(u(l0))+116))
	e = K
	q = o
j:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 105, 1))))
	if N == 0 {
		goto k
	}
	r = q + -1
	if r == 0 {
		f = d
		goto b
	}
	e = e + 4
	q = r
	goto j
c:
	return 1
a:
	return 0
f:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h&255<<2)), 9762852, 4)))
	n = H
	goto i
g:
	l = c
	goto h
b:
	return f
k:
	s = 0
	*B(p.Add(a, v(u(l0))+105)) = b(s)
	f = s
	goto b
}
func Fn10034(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, n, d, e, o, q, f, r, j, b, g, s, k, t, w, c i
	var x, y, z, A, B, C, D, E, F, G, H, J, l, K i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = h
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	d = *I(p.Add(a, v(u(l1))+4))
	e = (h<<2 + 7) & -8
	if u(n-d) < u(e) {
		goto c
	}
	*I(p.Add(a, v(u(l1))+4)) = d + e
	f = d
d:
	*I(p.Add(a, v(u(l0))+4)) = f
	if f != 0 {
		goto e
	}
	return 1
c:
	o = Fn52150(m, l1, e)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		f = o
		goto d
	}
a:
	return 0
e:
	r = *I(p.Add(a, v(u(l0))+8))
	if r == 0 {
		goto f
	}
	j = 0
	b = j
	g = j
g:
	s = *I(p.Add(a, v(u(l2))+4))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(s+b)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	c = m.T0[w].(func(*base.Module, i) i)(m, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(y+b)), 0, 4))) = c
	if c == 0 {
		goto b
	}
	z = *I(p.Add(a, v(u(l2))+4))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z+b)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 536, 4)))
	D = m.T0[C].(func(*base.Module, i, i) i)(m, l3, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	H = m.T0[G].(func(*base.Module, i, i, i, i) i)(m, c, l1, A, D)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H != 0 {
		goto b
	}
	l = g + 1
	K = *I(p.Add(a, v(u(l0))+8))
	if !(u(K) <= u(l)) {
		b = b + 4
		g = l
		goto g
	}
f:
	return 0
b:
	return 1
}
func Fn10070(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, f, g, n, d, h, o, q, r, s, t, c, w, e, x, y i
	var z, b, A, B, C, j, k i
	l = m.G0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 164, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == 0 {
		goto b
	}
	n = m.G1
	d = g
	h = f
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 276, 4)))
	r = m.T0[q].(func(*base.Module, i, i) i)(m, d, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(n+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	e = *I(p.Add(a, v(u(c))+4))
	if u(w-e) < 8 {
		goto d
	}
	*I(p.Add(a, v(u(c))+4)) = e + 8
	b = e
e:
	if b != 0 {
		goto f
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = 0
g:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if k != 0 {
		d = k
		h = j
		goto c
	}
b:
	return
a:
	return
d:
	x = Fn52150(m, c, 8)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		b = x
		goto e
	}
	m.ExcPending = 0
	m.G0 = l
	Fn8954(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = r
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	*I(p.Add(a, v(u(l0))+168)) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4))) = b
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4)))
	*I(p.Add(a, v(u(l0))+172)) = C + 1
	goto g
}
func Fn10627(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64, l6 int64, l7 int64) int32 {
	a := m.M
	var h, b, k, l, n, o, q, r, s, t, w, x, y, z, A, f i
	var g, C, D, d i
	var c, e j
	_ = C
	h = m.G0
	b = h - 16
	m.G0 = b
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 100, 4)))
	c = m.T0[n].(func(*base.Module, i, i, i, i, i, i) j)(m, l1, l2, l3, k, b+12, b+8)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = c
	q = i(*B(p.Add(a, v(u(l0))+144)))
	if q != 1 {
		goto e
	}
	if v(l5) < v(c) {
		e = l5
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if r != 34 {
		goto c
	}
f:
	f = 1
	g = 0
	C = Fn10626(m, l0, f, 1264, f, g, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = 3
d:
	m.G0 = b + 16
	return d
a:
	return 0
b:
	*J(p.Add(a, u(l4))) = e
	goto f
c:
	s = m.G1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+384)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 6244, 4)))
	if w != 0 {
		goto g
	}
	d = 0
	goto d
e:
	if c < l6 {
		e = l6
		goto b
	}
	if l7 < c {
		e = l7
		goto b
	}
	goto c
g:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	y = *I(p.Add(a, v(u(b))+8))
	z = Fn10625(m, l0, l1, l2, l3, x, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = z
	goto d
}
func Fn10700(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var c d
	var o, q, e, f, r, s, t, w, g, h, x, y, z, A, C, D i
	var j, k, E, F, G, H, l, n, J, K, L, N i
	_, _, _, _ = r, x, E, J
	c = base.F64_nearest(l1)
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	if o != 1 {
		goto c
	}
	if base.F64_lt(c, d(0)) == 0 {
		goto d
	}
	q = *I(p.Add(a, v(u(l0))+4))
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(e)
	f = 1
	r = Fn10626(m, l0, f, 1264, f, e, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return 3
b:
	return 0
c:
	if base.F64_lt(c, d(-128)) == 0 {
		goto e
	}
	C = *I(p.Add(a, v(u(l0))+4))
	D = 128
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(D)
	j = 1
	k = 0
	E = Fn10626(m, l0, j, 1264, j, k, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return 3
d:
	if base.F64_gt(c, d(255)) == 0 {
		goto f
	}
	t = *I(p.Add(a, v(u(l0))+4))
	w = 255
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(w)
	g = 1
	h = 0
	x = Fn10626(m, l0, g, 1264, g, h, h)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		return 3
	}
a:
	return 0
f:
	z = *I(p.Add(a, v(u(l0))+4))
	A = base.I32_trunc_sat_f64_u(c)
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(A)
	goto b
e:
	if base.F64_gt(c, d(127)) == 0 {
		goto g
	}
	G = *I(p.Add(a, v(u(l0))+4))
	H = 127
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))) = b(H)
	l = 1
	n = 0
	J = Fn10626(m, l0, l, 1264, l, n, n)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return 3
g:
	L = *I(p.Add(a, v(u(l0))+4))
	N = base.I32_trunc_sat_f64_s(c)
	*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))) = b(N)
	goto b
}
func Fn10711(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var b d
	var s, f, g, t, w, j, k, x, y, l, n, z, A, o, q, C i
	var D, r, c, e, E i
	_, _, _, _ = t, x, z, C
	b = base.F64_nearest(l1)
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	if s != 1 {
		goto d
	}
	if base.F64_lt(b, d(0)) == 0 {
		goto e
	}
	f = 0
	g = 1
	t = Fn10626(m, l0, g, 1264, g, f, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	c = f
	e = 3
a:
	E = *I(p.Add(a, v(u(l0))+4))
	*H(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 2))) = h(c)
	return e
c:
	c = r
	e = 0
	goto a
d:
	if base.F64_lt(b, d(-32768)) == 0 {
		goto f
	}
	l = 1
	n = 0
	z = Fn10626(m, l0, l, 1264, l, n, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	c = 32768
	e = 3
	goto a
e:
	if base.F64_gt(b, d(65535)) == 0 {
		goto g
	}
	j = 1
	k = 0
	x = Fn10626(m, l0, j, 1264, j, k, k)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		c = 65535
		e = 3
		goto a
	}
b:
	return 0
g:
	r = base.I32_trunc_sat_f64_u(b)
	goto c
f:
	if base.F64_gt(b, d(32767)) == 0 {
		goto h
	}
	o = 1
	q = 0
	C = Fn10626(m, l0, o, 1264, o, q, q)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	c = 32767
	e = 3
	goto a
h:
	r = base.I32_trunc_sat_f64_s(b)
	goto c
}
func Fn10841(m *base.Module, l0 int32) int64 {
	a := m.M
	var H, c, K, L, N, O, P, f, g, Q, R, S, h, k, e, T i
	var d, V, l, n, o, q, W, X, r, s, t, w, x, y, Y, Z i
	var aa, ab, ac, ad, ae, af i
	var ag, z, A, C, D, ah, ai, E, F, G j
	H = m.G0
	c = H - 80
	m.G0 = c
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 304, 4)))
	N = m.T0[L].(func(*base.Module, i, i) i)(m, l0, c+40)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		G = 0
		goto b
	}
	P = m.G1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(P+384)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 1764, 4)))
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 4528, 8)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	m.T0[R].(func(*base.Module, i, i, j))(m, g, c, ag)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	h = c + 20
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8))) = z
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = k
	e = c + 40
	T = m.G0
	d = T - 16
	m.G0 = d
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 1))))
	if V == k {
		goto c
	}
	n = 1
d:
	o = 8
	q = 4
	W = Fn65711(m, c, e, n, d+o, d+q)
	a = m.M
	*B(p.Add(a, v(u(c))+28)) = b(W)
	*I(p.Add(a, v(u(c))+8)) = 0
	*J(p.Add(a, u(c))) = 0
	X = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*I(p.Add(a, v(u(c))+24)) = X
	A = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	C = 86400
	D = base.I64_div_s(A, C)
	r = base.I32_wrap_i64(A - D*C)
	s = 3600
	t = base.I32_div_s(r, s)
	*I(p.Add(a, v(u(c))+12)) = t
	w = r - t*s
	x = 60
	y = base.I32_div_s(base.I32_extend16_s(w), x)
	*I(p.Add(a, v(u(c))+16)) = base.I32_extend16_s(y)
	*I(p.Add(a, v(u(c))+20)) = base.I32_extend16_s(w - y*x)
	Fn65706(m, base.I64_extend32_s(D), c, c+q, c+o)
	a = m.M
e:
	*I(p.Add(a, v(u(c))+32)) = 1
	m.G0 = d + 16
	Z = *I(p.Add(a, v(u(c))+16))
	aa = *I(p.Add(a, v(u(c))+12))
	ab = *I(p.Add(a, u(h)))
	ac = *I(p.Add(a, u(c)))
	ad = *I(p.Add(a, v(u(c))+4))
	ae = *I(p.Add(a, v(u(c))+8))
	ai = j(*U(p.Add(a, v(u(c))+24)))
	E = base.I64_extend_i32_u(Z<<6|aa<<12|ab)<<24 | base.I64_extend_i32_u((ac*13+ad)<<5|ae)<<41 + ai
	af = i(*B(p.Add(a, v(u(c))+28)))
	if af != 0 {
		goto f
	}
	F = E
g:
	G = F
b:
	m.G0 = c + 80
	return G
a:
	return 0
h:
	*I(p.Add(a, v(u(c))+12)) = l
	Y = *I(p.Add(a, v(u(e))+16))
	*I(p.Add(a, v(u(c))+16)) = Y
	ah = *J(p.Add(a, v(u(e))+20))
	*J(p.Add(a, v(u(c))+20)) = ah
	goto e
c:
	l = *I(p.Add(a, v(u(e))+12))
	if u(l) <= 23 {
		goto h
	}
	n = -1
	goto d
f:
	F = 0 - E
	goto g
}
func Fn10907(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var o, c, d, q, r, s, t, e, w, x, f, y, z, g, A, h i
	var C, D, E, j, k, l, F, G, n, H, J, K, L i
	_ = F
	o = m.G0
	c = o - 368
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	q = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 308, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 88, 4)))
	w = base.B2i32(u(d) < u(e))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(w)
	if u(d) < u(e) {
		g = 0
		goto b
	}
	x = base.I32_div_u_s(d, e)
	f = Fn65639(m, l1, 1, x, c+16, c+15)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = i(*B(p.Add(a, v(u(c))+15)))
	if z != 1 {
		n = f
		goto c
	}
	g = f
b:
	A = m.G1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(A+384)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 1024, 4)))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 1042, 1))))
	if D != 0 {
		goto d
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 1434, 1))))
	if E&96 != 0 {
		j = 1406
		goto e
	}
d:
	j = 1265
e:
	k = 1
	l = 0
	F = Fn10626(m, l0, k, j, k, l, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = g
c:
	H = *I(p.Add(a, u(l0)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 24, 4)))
	K = m.T0[J].(func(*base.Module, i, i, i, i) i)(m, l0, c+16, n, 15078284)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		m.G0 = c + 368
		return K
	}
a:
	return 0
}
func Fn11516(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, k, l, n, d, o, q, r, s, t, w, x, y i
	var z, A, C, D, E, F, c i
	var e, G j
	_ = r
	f = m.G0
	b = f - 64
	m.G0 = b
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))))
	switch g + -11 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 8)))
	if e&8388608 == 0 {
		goto e
	}
	d = 17
f:
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 732, 4)))
	r = m.T0[q].(func(*base.Module, i, i, i) i)(m, l0, b+8, d|i(u(base.I32_wrap_i64(e))>>19)&96)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = i(*B(p.Add(a, v(u(l0))+106)))
	if t != 0 {
		c = 0
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if w != 2 {
		goto g
	}
	G = j(*U(p.Add(a, v(u(b))+32)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = G * 1000
	x = *I(p.Add(a, v(u(b))+24))
	y = *I(p.Add(a, v(u(b))+20))
	z = *I(p.Add(a, v(u(b))+28))
	*J(p.Add(a, v(u(b))+48)) = base.I64_extend_i32_u(x*100 + y*10000 + z)
	A = i(*B(p.Add(a, v(u(b))+36)))
	C = Fn28817(m, b+48, A, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = C
b:
	m.G0 = b + 64
	return c
d:
	l = Fn13003(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = l
	goto b
c:
	h = Fn13004(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		c = h
		goto b
	}
a:
	return 0
e:
	d = 1
	goto f
g:
	E = Fn28816(m, b+8, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = E
	goto b
}
func Fn12083(m *base.Module, l0 int32) {
	a := m.M
	var f, d, g, A, h, j, C, D, E, F, k, G, H, l, J, K i
	var L, N, O, P, Q, R, S, T, U, V, n, W, o, X, q, e i
	var r, s, t, c, w, Y, x, y, z i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 1))))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 104, 1))))
	if u(h) < u(g) {
		goto b
	}
	j = h
c:
	*B(p.Add(a, v(u(l0))+104)) = b(j)
	C = *I(p.Add(a, u(d)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 208, 4)))
	E = m.T0[D].(func(*base.Module, i) i)(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(l0))+116))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 104, 1))))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 208, 4)))
	L = m.T0[K].(func(*base.Module, i) i)(m, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = i(*B(p.Add(a, v(u(l0))+104)))
	P = *I(p.Add(a, v(u(l0))+116))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 104, 1))))
	S = *I(p.Add(a, u(l0)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 84, 4)))
	U = m.T0[T].(func(*base.Module, i) i)(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+116))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 107, 1))))
	X = *I(p.Add(a, u(n)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 107, 1))))
	if U == 2 {
		goto d
	}
	e = o & q
e:
	*B(p.Add(a, v(u(l0))+107)) = b(e)
	r = E - H
	s = L - R
	if s < r {
		goto f
	}
	t = s
g:
	c = 1
	w = O + t + c
	Y = i(*B(p.Add(a, v(u(l0))+104)))
	x = 0
	y = w + base.B2i32(Y != x) + base.B2i32(w != x)&(e^c)
	if u(c) < u(y) {
		goto h
	}
	z = c
i:
	*I(p.Add(a, v(u(l0))+80)) = z
	return
b:
	j = g
	goto c
a:
	return
d:
	e = o | q
	goto e
f:
	t = r
	goto g
h:
	z = y
	goto i
}
func Fn12156(m *base.Module, l0 float64, l1 int64, l2 int32, l3 int32) float64 {
	h := m.M
	var e i
	var b j
	var k, l, a, c, f, g d
	e = base.B2i32(-1 < l1) | l2
	if e != 0 {
		goto b
	}
	if v(l1) < 18446744073709551308 {
		g = d(0)
		goto a
	}
b:
	if e != 0 {
		goto c
	}
	b = 0 - l1
d:
	if 308 < v(b) {
		goto e
	}
	k = *D(p.Add(h, base.MemoryEA(m, v(u(base.I32_wrap_i64(b)<<3)), 9722720, 8)))
	a = k
f:
	c = base.F64_mul(l0, a)
	if e&base.B2i32(9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807) == 0 {
		goto g
	}
	return l0
a:
	return g
e:
	l = Fn9793(m, d(10), base.F64_convert_i64_u(b))
	h = m.M
	a = l
	goto f
c:
	b = l1
	goto d
g:
	f = base.F64_div(l0, a)
	if l3 == 0 {
		goto h
	}
	if base.F64_ge(l0, d(0)) == 0 {
		goto i
	}
	if -1 < l1 {
		goto j
	}
	return base.F64_mul(a, base.F64_floor(f))
h:
	if -1 < l1 {
		goto k
	}
	return base.F64_mul(a, base.F64_nearest(f))
i:
	if -1 < l1 {
		goto l
	}
	return base.F64_mul(a, base.F64_ceil(f))
j:
	return base.F64_div(base.F64_floor(c), a)
l:
	return base.F64_div(base.F64_ceil(c), a)
k:
	g = base.F64_div(base.F64_nearest(c), a)
	goto a
}
func Fn12256(m *base.Module, l0 int32) int64 {
	a := m.M
	var x, c, y, n, z, A, C, D, E, F, G, J, K, d, L, e i
	var o, q, N, g, f, r, s, t, O, P, Q, R, S, T, w, U i
	var l j
	x = m.G0
	c = x - 624
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4))) = 0
	y = *I(p.Add(a, v(u(l0))+116))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 144, 4)))
	C = m.T0[A].(func(*base.Module, i, i) i)(m, n, l0+160)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 1
	*B(p.Add(a, v(u(l0))+106)) = b(E)
	F = m.G1
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F+384)), 0, 4)))
	J = Fn12244(m, c+416, C)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		l = 0
		goto b
	}
	base.MemoryFill(m, c+22, i(0), i(393))
	d = c + 22
	L = 10
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 6, 1))) = b(L)
	e = 0
c:
	o = d + e
	if e == 192 {
		goto d
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[4]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(o+7)), 0, 1))) = b(q)
	if q != 0 {
		e = e + 1
		goto c
	}
e:
	*H(p.Add(a, v(u(d))+2)) = h(e)
	g = 0
	f = e + 8
f:
	r = d + f
	if g == 192 {
		goto g
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+416+g)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(s)
	t = 1
	if s != 0 {
		g = g + t
		f = f + t
		goto f
	}
h:
	P = f + -5
	*H(p.Add(a, u(d))) = h(P)
	Q = i(*H(p.Add(a, v(u(d))+2)))
	R = f - Q + -8
	*H(p.Add(a, v(u(d))+4)) = h(R)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 0
	*I(p.Add(a, v(u(c))+12)) = 9912568
	S = Fn15038(m, G+776, c+22, c+12)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		l = 0
		goto b
	}
	w = 0
	*B(p.Add(a, v(u(l0))+106)) = b(w)
	U = *I(p.Add(a, v(u(c))+16))
	l = base.I64_extend_i32_u(base.B2i32(U == w))
b:
	m.G0 = c + 624
	return l
a:
	return 0
d:
	N = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o+7)), 0, 1))) = b(N)
	goto e
g:
	O = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(O)
	goto h
}
func Fn12258(m *base.Module, l0 int32) int64 {
	a := m.M
	var y, c, z, n, A, C, D, E, F, G, J, K, L, d, N, e i
	var o, q, O, g, f, r, s, t, P, Q, R, S, T, U, w, V i
	var x, l j
	y = m.G0
	c = y - 624
	m.G0 = c
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 144, 4)))
	D = m.T0[C].(func(*base.Module, i, i) i)(m, n, l0+160)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 1
	*B(p.Add(a, v(u(l0))+106)) = b(F)
	G = m.G1
	J = *I(p.Add(a, base.MemoryEA(m, v(u(G+384)), 0, 4)))
	K = Fn12244(m, c+416, D)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		l = 0
		goto b
	}
	base.MemoryFill(m, c+22, i(0), i(393))
	d = c + 22
	N = 10
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 6, 1))) = b(N)
	e = 0
c:
	o = d + e
	if e == 192 {
		goto d
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[4]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(o+7)), 0, 1))) = b(q)
	if q != 0 {
		e = e + 1
		goto c
	}
e:
	*H(p.Add(a, v(u(d))+2)) = h(e)
	g = 0
	f = e + 8
f:
	r = d + f
	if g == 192 {
		goto g
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+416+g)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(s)
	t = 1
	if s != 0 {
		g = g + t
		f = f + t
		goto f
	}
h:
	Q = f + -5
	*H(p.Add(a, u(d))) = h(Q)
	R = i(*H(p.Add(a, v(u(d))+2)))
	S = f - R + -8
	*H(p.Add(a, v(u(d))+4)) = h(S)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 0
	*I(p.Add(a, v(u(c))+12)) = 9912568
	x = 0
	T = Fn15038(m, J+776, c+22, c+12)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		l = x
		goto b
	}
	w = *I(p.Add(a, v(u(c))+16))
	if w == 0 {
		l = x
		goto b
	}
	V = 0
	*B(p.Add(a, v(u(l0))+106)) = b(V)
	l = base.I64_extend_i32_u(w)
b:
	m.G0 = c + 624
	return l
a:
	return 0
d:
	O = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o+7)), 0, 1))) = b(O)
	goto e
g:
	P = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(P)
	goto h
}
func Fn13065(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, e, c, q, r, f, s, t, w, x, y, z, A, g, C i
	var E, F, h, k, l, G, H i
	var K d
	var L j
	_, _ = s, x
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4)))
	if n == 1 {
		o = 1
		*B(p.Add(a, v(u(l0))+106)) = b(o)
		return 0
	}
	e = *I(p.Add(a, v(u(l0))+240))
	switch e + -5 {
	case 0:
		goto c
	case 1, 2, 4, 8, 9:
		goto b
	case 3:
		goto d
	case 5, 6, 7:
		goto e
	case 10:
		goto f
	default:
	}
	if e != 246 {
		goto b
	}
	c = 0
	q = Fn28812(m, 30, l0+136, c, c, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q < 2 {
		goto g
	}
	f = c
h:
	return f
b:
	return l1
e:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	A = *I(p.Add(a, v(u(l1))+4))
	g = A + 36
	if u(g) <= u(z) {
		goto i
	}
	C = Fn28751(m, l1, g, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if C != 0 {
		goto b
	}
i:
	F = *I(p.Add(a, u(l1)))
	h = i(*B(p.Add(a, v(u(l0))+104)))
	k = 6
	if u(h) < u(k) {
		goto j
	}
	l = k
k:
	G = Fn65686(m, l0+192, F, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+8)) = 15060140
	*I(p.Add(a, v(u(l1))+4)) = G
	goto b
d:
	L = *J(p.Add(a, v(u(l0))+192))
	w = i(*B(p.Add(a, v(u(l0))+244)))
	x = Fn28753(m, l1, L, w, 15060140)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return l1
c:
	K = *D(p.Add(a, v(u(l0))+192))
	s = Fn28754(m, l1, K, 31, 15060140)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return l1
f:
	return l0 + 116
a:
	return 0
g:
	f = l1
	goto h
j:
	l = h
	goto k
}
func Fn13265(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var h, k, e, c, o, q, r, s, t, d, f, w, l, g i
	var n j
	h = 0
	if l2 != 0 {
		k = 14770904
	} else {
		k = h
	}
	e = 0
	c = Fn10623(m, l0, h, l1, k, e, e, l3)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4))) = l4
	*I(p.Add(a, u(c))) = 9767332
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 12, 1))))
	if o&16 == e {
	} else {
		q = *I(p.Add(a, v(u(c))+100))
		*I(p.Add(a, v(u(c))+100)) = q | 128
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 148, 4))) = 2
	r = *I(p.Add(a, v(u(c))+96))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 88, 4)))
	t = base.I32_div_u_s(r, s)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 4))) = t
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 220, 1))) = b(d)
	*I(p.Add(a, v(u(c))+216)) = d
	f = 15060140
	*I(p.Add(a, v(u(c))+212)) = f
	n = 0
	*J(p.Add(a, v(u(c))+204)) = n
	*B(p.Add(a, v(u(c))+200)) = b(d)
	*B(p.Add(a, v(u(c))+196)) = b(d)
	*I(p.Add(a, v(u(c))+192)) = d
	*I(p.Add(a, v(u(c))+188)) = f
	*J(p.Add(a, v(u(c))+180)) = n
	*B(p.Add(a, v(u(c))+176)) = b(d)
	*I(p.Add(a, v(u(c))+172)) = d
	*I(p.Add(a, v(u(c))+168)) = f
	*I(p.Add(a, v(u(c))+164)) = d
	*J(p.Add(a, v(u(c))+156)) = 4
	*I(p.Add(a, u(c))) = 9774432
	w = *I(p.Add(a, v(u(c))+100))
	*I(p.Add(a, v(u(c))+100)) = w | 16
	if l5 == d {
	} else {
		if 256 <= u(l1) {
			if 65536 <= u(l1) {
				if u(l1) < 16777216 {
					l = 3
				} else {
					l = 4
				}
				g = l
			} else {
				g = 2
			}
		} else {
			g = 1
		}
		*I(p.Add(a, v(u(c))+156)) = g
	}
	return c
}
func Fn13797(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, c, n, o, e, g, h, q, r, s, t, w, x, y, z, A i
	var C, D, E, F, G, H, J, K, L, j, f, k, N, O, P, Q i
	var R, S, d i
	_, _, _ = D, H, N
	l = m.G0
	c = l - 32
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if n != 0 {
		goto c
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if o != 1 {
		goto d
	}
c:
	e = 0
	g = *I(p.Add(a, v(u(l0))+12))
	if g == e {
		goto e
	}
	h = g + e
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	s = q | r
	*B(p.Add(a, u(h))) = b(s)
f:
	A = *I(p.Add(a, u(l0)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 136, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = e
b:
	m.G0 = c + 32
	return d
d:
	F = *I(p.Add(a, u(l0)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 136, 4)))
	H = m.T0[G].(func(*base.Module, i) i)(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = m.G1
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K+384)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 6244, 4)))
	switch j {
	case 0:
		d = j
		goto b
	case 1:
		goto g
	case 2:
		goto h
	default:
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = R
	Fn52178(m, 1048, 0, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
i:
	d = 6
	goto b
e:
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if t != 1 {
		goto j
	}
	w = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))) = b(w)
	x = m.G1
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x+384)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = z
j:
	goto f
a:
	return 0
h:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = P
	Fn52178(m, 1048, 0, c+16)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto i
g:
	f = 0
	k = 1
	N = Fn10626(m, l0, k, 1265, k, f, f)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	d = f
	goto b
}
func Fn13808(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, w, f, x, y, z, A, C, D, n, e, E, F, o, G, c i
	var K, L, N, d, O, P, Q, R, q, S, g, T, U, V, W, X i
	var Y, r, k, Z, aa, s, t, ab, ac i
	var ad j
	_ = ab
	l = 0
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	f = w + l
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 156, 4)))
	switch x + -1 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	default:
		n = l
	}
i:
	e = n
b:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 132, 4)))
	o = m.T0[F].(func(*base.Module, i) i)(m, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto d
	}
	if u(o) < u(e) {
		goto j
	}
	c = e
k:
	K = *I(p.Add(a, v(u(l1))+4))
	L = *I(p.Add(a, v(u(l1))+156))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(K+L)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 156, 4)))
	switch O + -1 {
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
	R = *I(p.Add(a, v(u(l2))+156))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+R)), 0, 4))) = N
	q = 0
	S = *I(p.Add(a, v(u(l2))+4))
	g = S + q
	T = *I(p.Add(a, v(u(l2))+156))
	switch T + -1 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	default:
		r = q
	}
t:
	k = r
c:
	if u(e) <= u(k) {
		goto u
	}
	Z = m.G1
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z+384)), 0, 4)))
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(aa)), 1432, 8)))
	if ad&6291456 == 0 {
		goto v
	}
	s = 1406
w:
	t = 0
	ab = Fn10626(m, l2, 1, s, 1, t, t)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto d
	}
u:
	return
h:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	n = D
	goto i
g:
	A = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 2))))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))))
	e = A | C<<16
	goto b
f:
	z = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 2))))
	e = z
	goto b
e:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	e = y
	goto b
d:
	return
j:
	c = o
	goto k
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = c
	goto a
n:
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(c)
	P = i(u(c) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(P)
	Q = i(u(c) >> 8)
	*B(p.Add(a, v(u(d))+1)) = b(Q)
	goto a
m:
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))) = h(c)
	goto a
l:
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(c)
	goto a
s:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	r = Y
	goto t
r:
	W = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))))
	k = W | X<<16
	goto c
q:
	V = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	k = V
	goto c
p:
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	k = U
	goto c
v:
	s = 1265
	goto w
}
func Fn13827(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, e, g, h, q, c, r, k, f, l, n, s i
	var d j
	o = m.G0
	e = o - 16
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = 0
	if l1 != 0 {
		goto a
	}
	n = e + 12
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 0
	s = *I(p.Add(a, v(u(e))+12))
	m.G0 = e + 16
	return s
a:
	g = l1
	h = e + 12
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = Fn13828(m, 88, q, 9685386)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 8))) = d
	k = 0
	*B(p.Add(a, v(u(c))+48)) = b(k)
	*J(p.Add(a, v(u(c))+24)) = d
	*J(p.Add(a, v(u(c))+40)) = 8589934592
	*I(p.Add(a, v(u(c))+32)) = k
	*I(p.Add(a, u(c))) = 10229032
	*J(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 8))) = d
	*I(p.Add(a, v(u(c))+36)) = c + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(c+60)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+68)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+73)), 0, 8))) = d
	f = c + 24
	base.MemoryCopy(m, f, g, i(64))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = f
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if l != 0 {
		g = l
		h = f
		goto c
	}
	n = f
	goto b
d:
	return 0
}
func Fn13838(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, S, b, T, c, d, U, A, C, D, V, E, e, f, l, F i
	var W, n, o, g, q, G, H, K, r, X, h, j, s, L, Y, t i
	var w, N, k, x, O, P, Q, y, Z, R i
	z = 0
	S = m.G0
	b = S - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = z
	*J(p.Add(a, u(l0))) = 0
	if l1 == z {
		goto a
	}
	Fn13839(m, l0, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto e
	}
	c = *I(p.Add(a, v(u(l0))+4))
	d = c + l1
	*I(p.Add(a, v(u(l0))+4)) = d
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if c == 0 {
		goto f
	}
	A = -1
	if u(d+A^(c+A)) < 32 {
		goto b
	}
f:
	C = *I(p.Add(a, u(l0)))
	if 32 < u(d) {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = 0
b:
	D = c & 31
	V = *I(p.Add(a, u(l0)))
	E = V + i(u(c)>>3)&536870908
	if U&1 == 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = D
	*I(p.Add(a, v(u(b))+8)) = E
	e = b + 8
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if l != 0 {
		goto i
	}
	g = l1
	q = f
j:
	G = i(u(g) >> 5)
	if u(g) < 32 {
		goto c
	}
	H = G << 2
	if H == 0 {
		goto c
	}
	base.MemoryFill(m, q, i(255), H)
c:
	K = g & 31
	if K == 0 {
		goto a
	}
	r = q + G<<2
	*I(p.Add(a, u(e))) = r
	X = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, u(r))) = X | i(base.Ui32(i(-1))>>(uint(32-K)%32))
a:
	m.G0 = b + 16
	return l0
e:
	return 0
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(C+i(u(d+-1)>>3)&536870908)), 0, 4))) = 0
	goto b
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = D
	*I(p.Add(a, v(u(b))+8)) = E
	h = b + 8
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if s != 0 {
		goto k
	}
	k = l1
	x = j
l:
	O = i(u(k) >> 5)
	if u(k) < 32 {
		goto d
	}
	P = O << 2
	if P == 0 {
		goto d
	}
	base.MemoryFill(m, x, i(0), P)
d:
	Q = k & 31
	if Q == 0 {
		goto m
	}
	y = x + O<<2
	*I(p.Add(a, u(h))) = y
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	R = -1
	*I(p.Add(a, u(y))) = Z & (i(u(R)>>(uint(32-Q)%32)) ^ R)
m:
	goto a
i:
	F = f + 4
	*I(p.Add(a, u(e))) = F
	W = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	n = 32 - l
	if u(l1) < u(n) {
		goto n
	}
	o = n
o:
	*I(p.Add(a, u(f))) = W | i(base.Ui32(i(-1))>>(uint(n-o)%32))&(i(-1)<<(uint(l)%32))
	g = l1 - o
	q = F
	goto j
n:
	o = l1
	goto o
k:
	L = j + 4
	*I(p.Add(a, u(h))) = L
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	t = 32 - s
	if u(l1) < u(t) {
		goto p
	}
	w = t
q:
	N = -1
	*I(p.Add(a, u(j))) = Y & (i(base.Ui32(i(-1))>>(uint(t-w)%32))&(N<<(uint(s)%32)) ^ N)
	k = l1 - w
	x = L
	goto l
p:
	w = l1
	goto q
}
func Fn14683(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, r, s, t, w, f, n, g, x, y, z, A, d, C, l, D i
	var E, F, G, K, L, N, e, o, O i
	var q j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5844, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 204, 4)))
	if l1 == 0 {
		goto c
	}
	s = *I(p.Add(a, v(u(l0))+v(k[5])))
	if s != 0 {
		goto d
	}
	f = 1
e:
	n = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18365616, 4)))
	if g == n {
		d = n
		goto f
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 20, 4)))
	z = m.T0[y].(func(*base.Module, i, i, i) i)(m, g, l0, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = z
f:
	if f == 0 {
		goto g
	}
	*I(p.Add(a, v(u(c))+4)) = 0
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 212, 4)))
	if C != 0 {
		goto h
	}
	*I(p.Add(a, v(u(c))+40)) = -1
h:
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 312, 8))) = q
	l = 0
	*I(p.Add(a, v(u(c))+308)) = l
	*J(p.Add(a, v(u(c))+296)) = q
	*H(p.Add(a, base.MemoryEA(m, v(u(c+304)), 0, 2))) = h(l)
	Fn22830(m, c+320)
	a = m.M
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 368, 1))) = b(l)
	Fn52153(m, c+220)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6236, 4))) = 0
g:
	if l1 == 0 {
		goto i
	}
	D = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6324, 1))) = b(D)
i:
	if base.B2i32(r == 3)|(f^1) != 0 {
		goto j
	}
	E = *I(p.Add(a, k[6]))
	Fn44975(m, E, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
j:
	if f == 0 {
		e = d
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 4)))
	if G == 0 {
		e = d
		goto a
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6321, 1))))
	if K != 0 {
		e = d
		goto a
	}
	L = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(6288), 4)))))
	if L == 1053 {
		e = d
		goto a
	}
	Fn28323(m, c, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	e = d
a:
	return e
d:
	o = 0
	Fn52178(m, 1422, o, o)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	return 1
c:
	t = *I(p.Add(a, v(u(l0))+v(k[5])))
	if t != 0 {
		e = 0
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	f = base.B2i32(w == 0)
	goto e
b:
	return 0
}
func Fn14784(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int64 {
	a := m.M
	var c, r, b, e, s, t, w, f, g, h, x, y, z, k, l, n i
	var o, q d
	var A, B, C, D, E, F, G, H j
	c = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	*I(p.Add(a, u(l5))) = e | 320
	o = base.F64_convert_i32_u(l3)
	q = base.F64_convert_i32_u(l2)
	if e&16 == c {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 80, 4)))
	m.T0[t].(func(*base.Module, i, i, i, d, d))(m, b, l0, l1, q, o)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	f = 24
	A = *J(p.Add(a, base.MemoryEA(m, v(u(b+f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l6+f)), 0, 8))) = A
	g = 16
	B = *J(p.Add(a, base.MemoryEA(m, v(u(b+g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l6+g)), 0, 8))) = B
	h = 8
	C = *J(p.Add(a, base.MemoryEA(m, v(u(b+h)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l6+h)), 0, 8))) = C
	D = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 8))) = D
c:
	m.G0 = b + 32
	return 0
a:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 84, 4)))
	m.T0[y].(func(*base.Module, i, i, i, d, d))(m, b, l0, l1, q, o)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		k = 24
		E = *J(p.Add(a, base.MemoryEA(m, v(u(b+k)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l6+k)), 0, 8))) = E
		l = 16
		F = *J(p.Add(a, base.MemoryEA(m, v(u(b+l)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l6+l)), 0, 8))) = F
		n = 8
		G = *J(p.Add(a, base.MemoryEA(m, v(u(b+n)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l6+n)), 0, 8))) = G
		H = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 8))) = H
		goto c
	}
b:
	return 0
}
func Fn15318(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var J, f, s, e, h, g, k, t, w, x, K, L, y, z, l, c i
	var N, O, d, n, o, q, P, Q, R, A, C, D, T, U, E, F i
	var r, G, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai i
	var aj, ak, al, am, an, ao, ap, aq, H i
	var ar j
	_, _ = P, V
	J = m.G0
	f = J - 48
	m.G0 = f
	if l0 == l1 {
		goto a
	}
	s = l0 + 40
	if s == l1 {
		goto a
	}
	h = s
	k = l0
	e = h
	g = k
g:
	t = 24
	w = e + t
	x = g + t
	K = Fn15126(m, w, x)
	a = m.M
	if 0 <= base.I32_extend8_s(K) {
		goto h
	}
	l = 255
b:
	if -1 < base.I32_extend8_s(l) {
		goto c
	}
	c = Fn15512(m, f+8, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 76, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 44, 1))) = b(O)
	n = g
	q = e
	d = n
	o = q
i:
	P = Fn15324(m, o, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto e
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 36, 1))) = b(R)
	if d != l0 {
		goto j
	}
	G = l0
k:
	V = Fn15324(m, G, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto e
	}
	ah = i(*B(p.Add(a, v(u(f))+44)))
	*B(p.Add(a, v(u(d))+36)) = b(ah)
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < ai {
		goto l
	}
	aj = *I(p.Add(a, v(u(c))+24))
	ak = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, aj, ak&2147483647)
	a = m.M
l:
	al = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < al {
		goto m
	}
	am = *I(p.Add(a, v(u(c))+12))
	an = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, am, an&2147483647)
	a = m.M
m:
	ao = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < ao {
		goto c
	}
	ap = *I(p.Add(a, u(c)))
	aq = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, ap, aq&2147483647)
	a = m.M
c:
	H = e + 40
	if H != l1 {
		h = H
		k = e
		e = h
		g = k
		goto g
	}
a:
	m.G0 = f + 48
	return
h:
	L = Fn15126(m, x, w)
	a = m.M
	if !(0 <= base.I32_extend8_s(L)) {
		l = 1
		goto b
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 1))))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 1))))
	l = base.B2i32(u(z) < u(y)) - base.B2i32(u(y) < u(z))
	goto b
d:
	return
e:
	X = i(m.ExcTag)
	ar = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < Y {
		goto n
	}
	Z = *I(p.Add(a, v(u(c))+24))
	aa = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, Z, aa&2147483647)
	a = m.M
n:
	ab = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < ab {
		goto o
	}
	ac = *I(p.Add(a, v(u(c))+12))
	ad = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, ac, ad&2147483647)
	a = m.M
o:
	ae = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < ae {
		goto p
	}
	af = *I(p.Add(a, u(c)))
	ag = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, af, ag&2147483647)
	a = m.M
p:
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(ar)
		m.ExcPending = 1
	}
	goto d
q:
	G = d
	goto k
j:
	A = d + -40
	C = c + 24
	D = d + -16
	T = Fn15126(m, C, D)
	a = m.M
	if 0 <= base.I32_extend8_s(T) {
		goto r
	}
	r = 255
f:
	if base.I32_extend8_s(r) < 0 {
		n = A
		q = d
		d = n
		o = q
		goto i
	}
	goto q
r:
	U = Fn15126(m, D, C)
	a = m.M
	if !(0 <= base.I32_extend8_s(U)) {
		r = 1
		goto f
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 1))))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 36, 1))))
	r = base.B2i32(u(F) < u(E)) - base.B2i32(u(E) < u(F))
	goto f
}
func Fn15760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ai, n, aj, d, ak, C, D, al, E, f, am, F, o, G, H, K i
	var an, ao, q, ap, L, N, aq, O, g, e, ar, P, r, Q, R, S i
	var as, at, T, U, au, av, V, W, aw, s, ax, X, h, t, Y, Z i
	var j, c, w, k, ay, az, aa, x, ab, ac, ad, l, y, ae, af, z i
	var A, ag, ah i
	ai = l5
	n = 0
	aj = m.G0
	d = aj - 16
	m.G0 = d
	if l2 == n {
		D = n
		goto j
	}
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if ak != 0 {
		goto k
	}
	C = 0
l:
	D = C
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = D
	if l1 == 0 {
		f = n
		goto m
	}
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if al != 0 {
		goto n
	}
	E = 0
o:
	f = E
m:
	*I(p.Add(a, u(l0))) = f
	*J(p.Add(a, v(u(l0))+8)) = 0
	if f != 0 {
		goto p
	}
	*I(p.Add(a, v(u(l0))+4)) = 0
a:
	q = 0
	if l4 == q {
		N = q
		goto q
	}
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))))
	if ap != 0 {
		goto r
	}
	L = 0
s:
	N = L
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4))) = N
	if l3 == 0 {
		g = q
		goto t
	}
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))))
	if aq != 0 {
		goto u
	}
	O = 0
v:
	g = O
t:
	e = l0 + 32
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = 0
	if g != 0 {
		goto w
	}
	*I(p.Add(a, v(u(e))+4)) = 0
b:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 1))) = b(ai)
	T = *I(p.Add(a, u(l0)))
	U = *I(p.Add(a, v(u(l0))+32))
	au = *I(p.Add(a, v(u(l0))+28))
	av = *I(p.Add(a, v(u(l0))+52))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = av
	*I(p.Add(a, v(u(d))+4)) = au
	if U != 0 {
		goto x
	}
	V = 9359917
y:
	*I(p.Add(a, v(u(d))+8)) = V
	if T != 0 {
		goto z
	}
	W = 9359917
A:
	*I(p.Add(a, u(d))) = W
	aw = m.G0
	s = aw - 16
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4))) = d
	ax = *I(p.Add(a, v(u(s))+12))
	X = 4
	h = 0
	t = ax
B:
	Y = t + 4
	*I(p.Add(a, v(u(s))+12)) = Y
	Z = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if j == Z {
		ab = Z
		goto d
	}
	c = j
	w = 0
C:
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	switch k + -92 {
	case 0:
		goto D
	case 1, 2:
		x = c
		goto c
	case 3:
		goto E
	default:
	}
	if k == 0 {
		ab = w
		goto d
	}
	if k != 37 {
		x = c
		goto c
	}
E:
	if c != j {
		goto F
	}
	if k != 37 {
		goto e
	}
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 1, 1))))
	if ay != 0 {
		goto e
	}
	l = 1
	y = h << 8
f:
	ae = 127
	if u(l) < u(ae) {
		goto G
	}
	af = ae
H:
	z = af
	A = y
g:
	ag = z + A
	ah = X + -1
	if ah != 0 {
		X = ah
		h = ag
		t = Y
		goto B
	}
	*I(p.Add(a, v(u(l0))+20)) = ag
	m.G0 = d + 16
	return
k:
	C = l2
	goto l
n:
	E = l1
	goto o
p:
	am = Fn9478(m, f)
	a = m.M
	*I(p.Add(a, v(u(l0))+4)) = am
	F = l0 + 8
	o = Fn15750(m, f, F)
	a = m.M
	if o == 0 {
		goto h
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if G == 47 {
		goto I
	}
	if G == 0 {
		*J(p.Add(a, v(u(l0))+12)) = 4294967295
		goto a
	}
h:
	goto a
I:
	H = o + 1
	K = l0 + 12
	an = Fn15749(m, H, K)
	a = m.M
	if an == 0 {
		*I(p.Add(a, v(u(l0))+16)) = 2
		goto a
	}
	ao = Fn15748(m, H, K)
	a = m.M
	if ao == 0 {
		*I(p.Add(a, v(u(l0))+16)) = 1
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = 0
	goto h
r:
	L = l4
	goto s
u:
	O = l3
	goto v
w:
	ar = Fn9478(m, g)
	a = m.M
	*I(p.Add(a, v(u(e))+4)) = ar
	P = l0 + 40
	r = Fn15750(m, g, P)
	a = m.M
	if r == 0 {
		goto i
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if Q == 47 {
		goto J
	}
	if Q == 0 {
		*J(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 8))) = 4294967295
		goto b
	}
i:
	goto b
J:
	R = r + 1
	S = l0 + 44
	as = Fn15749(m, R, S)
	a = m.M
	if as == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = 2
		goto b
	}
	at = Fn15748(m, R, S)
	a = m.M
	if at == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = 1
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = 0
	goto i
x:
	V = U
	goto y
z:
	W = T
	goto A
F:
	ac = h << 8
	ad = c - j + 2
	if ad == 0 {
		z = w
		A = ac
		goto g
	}
	l = ad
	y = ac
	goto f
e:
	l = 2
	y = h << 8
	goto f
d:
	z = ab
	A = h << 8
	goto g
c:
	c = x + 1
	w = 128
	goto C
D:
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	if az != 0 {
		goto K
	}
	aa = c
L:
	x = aa
	goto c
K:
	aa = c + 1
	goto L
G:
	af = l
	goto H
}
func Fn15883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, d, n, f, o, q, r, s, g, t, w, h, x, y, j i
	var z, A, k, B, C, D, E, c, F, G, e i
	_, _ = n, D
	l = m.G0
	b = l - 12016
	m.G0 = b
	if l1 != 0 {
		goto c
	}
	d = 0
e:
	n = Fn12388(m, b+d)
	a = m.M
	f = d + 1200
	if f != 12000 {
		d = f
		goto e
	}
	Fn16233(m, b, 2, 7)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12012, 4))) = 10282684
	o = Fn23974(m, l0, b, 2048, b+12012)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		goto f
	}
	Fn16220(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = 1
d:
	m.G0 = b + 12016
	return e
c:
	g = 1
	t = Fn15815(m, l0, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		c = g
		goto b
	}
	h = 1
	x = Fn15816(m, l0, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		c = h
		goto b
	}
	j = 1
	z = Fn15817(m, l0, j, l2, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		c = j
		goto b
	}
	k = 1
	B = Fn15852(m, l0, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		c = k
		goto b
	}
	D = Fn9755(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = 0
b:
	if l1 != 0 {
		e = c
		goto d
	}
	Fn23920(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn16220(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = c
	goto d
f:
	Fn23920(m, l0)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto c
	}
a:
	return 0
}
func Fn15898(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, c, t, e, f, w, x, y, g, h, j, z, l, A, C, D i
	var n, E, o, d, q, r, F i
	_, _ = w, A
	s = m.G0
	c = s - 8208
	m.G0 = c
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if t == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if f == 0 {
		g = l1
		h = e
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = l1
	*I(p.Add(a, u(c))) = f
	w = Fn9423(m, c+16, 8192, 1490367, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = *I(p.Add(a, v(u(l0))+4))
	g = c + 16
	h = y
c:
	j = Fn9444(m, h, 8192, g, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if u(j) < 8192 {
		n = j
		goto d
	}
	l = *I(p.Add(a, v(u(l0))+4))
	A = 0
	C = *I(p.Add(a, base.MemoryEA(m, 0, 1018315, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 8185, 4))) = C
	D = *I(p.Add(a, base.MemoryEA(m, 0, 1018318, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l+i(k[7]))), 0, 4))) = D
	n = 8191
d:
	E = *I(p.Add(a, u(l0)))
	o = 0
	d = Fn64572(m, E, 524288, o, 2)
	a = m.M
	if d == o {
		goto e
	}
	q = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = n
	if q != 0 {
		goto f
	}
	r = 9359917
g:
	*I(p.Add(a, u(d))) = r
e:
	F = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))) = b(F)
a:
	m.G0 = c + 8208
	return l0
b:
	return 0
f:
	r = q
	goto g
}
func Fn15943(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, o, c, q, e, d, l, r, s, f, t, w, x, y, z, g i
	var A, n i
	var C j
	h = 0
	o = m.G0
	c = o - 16
	m.G0 = c
	q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))) = b(q)
	*I(p.Add(a, v(u(l0))+8)) = h
	*J(p.Add(a, u(l0))) = 0
	e = l0 + 12
	d = h
	l = h
d:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[8]))), 0, 4)))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if s == 0 {
		goto e
	}
	f = Fn26321(m, 0, d+9970032, 7)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = f
	if d == 8 {
		goto c
	}
	if f != 0 {
		goto c
	}
	w = 0
	*B(p.Add(a, v(u(l0))+24)) = b(w)
a:
	n = d + 8
	if n != 24 {
		e = e + 4
		d = n
		l = l + 1
		goto d
	}
	m.G0 = c + 16
	return l0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 0
	goto a
b:
	z = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if g == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = g
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn9018(m, g, A-g)
	a = m.M
f:
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	return 0
c:
	if f == 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 72, 4)))
	if x == 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l
	Fn15944(m, l0, c+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn16279(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, z, b, A, B, C, k, l, n, D, E, g, c, o, q, r i
	var d, s, G, h, e, t, H, w, K, x, L, y, N i
	var O f
	j = 0
	z = m.G0
	b = z - 32
	m.G0 = b
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if A == j {
		g = j
	} else {
		B = *I(p.Add(a, v(u(l0))+12))
		if B == 0 {
		} else {
			C = *I(p.Add(a, v(u(l0))+8))
			Fn16302(m, C)
			a = m.M
			k = 0
			*I(p.Add(a, v(u(l0))+8)) = k
			l = *I(p.Add(a, v(u(l0))+4))
			if l == k {
			} else {
				n = l << 2
				if n == 0 {
				} else {
					D = *I(p.Add(a, u(l0)))
					base.MemoryFill(m, D, i(0), n)
				}
			}
			*I(p.Add(a, v(u(l0))+12)) = 0
		}
		E = *I(p.Add(a, v(u(l0))+12))
		g = E
	}
	c = *I(p.Add(a, v(u(l0))+4))
	o = *I(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = 0
	q = *I(p.Add(a, v(u(l0))+8))
	r = 0
	*I(p.Add(a, v(u(l0))+8)) = r
	O = *F(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	*J(p.Add(a, v(u(l0))+12)) = 4575657221408423936
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = g
	*I(p.Add(a, v(u(b))+12)) = o
	*I(p.Add(a, v(u(b))+16)) = c
	*I(p.Add(a, v(u(b))+20)) = q
	*F(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = O
	if g == r {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
		s = c + -1
		if c&s != 0 {
			if u(d) < u(c) {
				h = d
			} else {
				G = base.I32_rem_u_s(d, c)
				h = G
			}
		} else {
			h = d & s
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(o+h<<2)), 0, 4))) = b + 20
	}
	e = b + 12
	t = 0
	H = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	Fn16302(m, H)
	a = m.M
	w = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = t
	if w == t {
	} else {
		K = *I(p.Add(a, v(u(e))+4))
		Fn9018(m, w, K<<2)
		a = m.M
	}
	x = 0
	L = *I(p.Add(a, v(u(l0))+8))
	Fn16302(m, L)
	a = m.M
	y = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = x
	if y == x {
	} else {
		N = *I(p.Add(a, v(u(l0))+4))
		Fn9018(m, y, N<<2)
		a = m.M
	}
	m.G0 = b + 32
	return l0
}
func Fn16665(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, c, k, d, l, n, o, q, r, e, s, t, w, x, y, z i
	var A, C, f, D i
	var E, F j
	_ = y
	g = m.G0
	c = Fn12000(m, l0, l1, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 170, 1))) = b(d)
	*H(p.Add(a, v(u(c))+168)) = h(d)
	*I(p.Add(a, v(u(c))+160)) = d
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 208, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 208, 2))) = h(l)
	*I(p.Add(a, u(c))) = 9978124
	*I(p.Add(a, v(u(c))+180)) = d
	n = *I(p.Add(a, v(u(l2))+164))
	*I(p.Add(a, v(u(c))+164)) = n
	E = *J(p.Add(a, v(u(l2))+188))
	*J(p.Add(a, v(u(c))+188)) = E
	o = i(*B(p.Add(a, v(u(l2))+198)))
	*B(p.Add(a, v(u(c))+198)) = b(o)
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 210, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 210, 1))) = b(q)
	r = i(*B(p.Add(a, v(u(l2))+170)))
	*B(p.Add(a, v(u(c))+170)) = b(r)
	e = *I(p.Add(a, v(u(l2))+160))
	if e == d {
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = Fn16666(m, c, w)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
c:
	return c
a:
	return 0
b:
	A = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9948048
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))))
	if C != 1 {
		goto d
	}
	f = 0
	*I(p.Add(a, v(u(c))+36)) = f
	*B(p.Add(a, v(u(c))+40)) = b(f)
	D = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, D)
	a = m.M
	*J(p.Add(a, v(u(c))+24)) = 0
d:
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
	goto a
}
func Fn17335(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, f, g, h, k, c, l, n, o, q, r, b, s, t, w, x i
	var y, z, A, B, d, C, D, E i
	var F j
	_, _, _ = h, q, z
	e = m.G0
	if l0 == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4))) = l0
	f = *I(p.Add(a, u(l0)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+64))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = l
	*I(p.Add(a, u(c))) = 10839004
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	q = Fn9782(m, c+12, n, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return
b:
	b = Fn52206(m, 24, 16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	if b == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 0
	*I(p.Add(a, u(b))) = 10839004
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = w
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	z = Fn9782(m, b+12, x, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto e
	}
d:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = b
	if d == 0 {
		goto f
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	m.T0[D].(func(*base.Module, i))(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
f:
	return
a:
	return
c:
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	B = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	Fn9058(m, b)
	a = m.M
	{
		m.ExcTag = u(B)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
	goto a
}
func Fn17561(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, f, b, h, c, j, k, d, l, n, o, q, e i
	g = m.G0
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 22, 2))))
	switch f + -3 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	if f != 3077 {
		goto a
	}
	q = *I(p.Add(a, v(u(l0))+16))
	e = q
b:
	Fn9058(m, e)
	a = m.M
a:
	return l0
d:
	Fn17567(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto f
	}
	goto a
e:
	b = *I(p.Add(a, v(u(l0))+16))
	h = *I(p.Add(a, u(l0)))
	if h == 0 {
		e = b
		goto b
	}
	c = b
g:
	j = Fn17561(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	d = 24
	l = *I(p.Add(a, u(l0)))
	if j+d != b+l*d {
		c = c + d
		goto g
	}
	e = b
	goto b
c:
	return 0
f:
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn17567(m *base.Module, l0 int32) {
	a := m.M
	var d, g, b, h, j, k, l, c, e, n, f i
	_ = h
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	g = *I(p.Add(a, u(l0)))
	if g != 0 {
		goto b
	}
	f = d
c:
	Fn9058(m, f)
	a = m.M
	return
b:
	b = d
d:
	h = Fn17561(m, b+24)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn17561(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = 48
	e = *I(p.Add(a, v(u(l0))+16))
	n = *I(p.Add(a, u(l0)))
	if k+c != e+n*c {
		b = b + c
		goto d
	}
	f = e
	goto c
a:
	return
}
func Fn17743(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ae, S, g, aH, r, af, ag, s, aI, t, ah, ai, w, aJ, x, aj i
	var ak, al, y, aK, am, h, c, d, aL, J, T, aM, an, ao, ap, U i
	var V, K, l, n, L, aq, aN, ar, W, z, aO, aP, N, aQ, aR, X i
	var b, Y, j, as, aS, A, at, au, C, aT, D, av, aw, E, aU, F i
	var ax, ay, az, G, aV, aA, k, e, f, aW, O, Z, aX, aB, aC, aD i
	var aa, ab, P, o, q, Q, aE, aY, aF, ac, H, aZ, a0, R, a1, a2 i
	var a3, ad, aG i
	_, _ = aO, aZ
	ae = 0
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	g = l2 - l1
	if l1&3 == ae {
		goto h
	}
	if g == 0 {
		goto h
	}
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if aH != 10 {
		goto l
	}
	l = l1
	n = g
c:
	L = l
	aq = n
m:
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	if aN != 10 {
		goto n
	}
	W = L
o:
	if W != 0 {
		goto p
	}
	z = l2
q:
	if z == l1 {
		goto r
	}
	aO = Fn17746(m, l0, l1, z)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto d
	}
s:
	X = z + base.B2i32(z != l2)
	if X == l2 {
		aG = X
		goto t
	}
	b = X
u:
	Y = *I(p.Add(a, v(u(l0))+36))
	j = l2 - b
	as = 0
	if b&3 == as {
		goto i
	}
	if j == 0 {
		goto i
	}
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if aS != 10 {
		goto v
	}
	o = b
	q = j
e:
	Q = o
	aE = q
w:
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	if aY != 10 {
		goto x
	}
	ac = Q
y:
	if ac != 0 {
		goto z
	}
	H = l2
A:
	if H == b {
		goto B
	}
	aZ = Fn17746(m, l0, b, H)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto d
	}
C:
	Fn17749(m, l0, S, Y)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto d
	}
	ad = H + base.B2i32(H != l2)
	if ad != l2 {
		b = ad
		goto u
	}
	aG = ad
t:
	return aG
r:
	N = Fn9012(m, 8)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto d
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4))) = aR
	*I(p.Add(a, u(N))) = 10037816
	*I(p.Add(a, v(u(l0))+36)) = N
	*I(p.Add(a, v(u(S))+4)) = N
	goto s
f:
	W = 0
	goto o
a:
	if h == 0 {
		goto f
	}
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if aL == 10 {
		V = c
		K = d
		goto j
	}
	if u(d) < 4 {
		V = c
		K = d
		goto j
	}
	J = c
	T = d
D:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	an = aM ^ 168430090
	ao = -2139062144
	if (16843008-an|an)&ao != ao {
		l = J
		n = T
		goto c
	}
	ap = J + 4
	U = T + -4
	if 3 < u(U) {
		J = ap
		T = U
		goto D
	}
	V = ap
	K = U
j:
	if K == 0 {
		goto f
	}
	l = V
	n = K
	goto c
h:
	h = base.B2i32(g != ae)
	c = l1
	d = g
	goto a
l:
	r = g + -1
	af = 0
	ag = base.B2i32(r != af)
	s = l1 + 1
	if s&3 == af {
		h = ag
		c = s
		d = r
		goto a
	}
	if r == 0 {
		h = ag
		c = s
		d = r
		goto a
	}
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if aI == 10 {
		l = s
		n = r
		goto c
	}
	t = g + -2
	ah = 0
	ai = base.B2i32(t != ah)
	w = l1 + 2
	if w&3 == ah {
		h = ai
		c = w
		d = t
		goto a
	}
	if t == 0 {
		h = ai
		c = w
		d = t
		goto a
	}
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if aJ == 10 {
		l = w
		n = t
		goto c
	}
	x = g + -3
	aj = 0
	ak = base.B2i32(x != aj)
	al = 3
	y = l1 + al
	if y&al == aj {
		h = ak
		c = y
		d = x
		goto a
	}
	if x == 0 {
		h = ak
		c = y
		d = x
		goto a
	}
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if aK == 10 {
		l = y
		n = x
		goto c
	}
	am = g + -4
	h = base.B2i32(am != 0)
	c = l1 + 4
	d = am
	goto a
n:
	ar = aq + -1
	if ar != 0 {
		L = L + 1
		aq = ar
		goto m
	}
	goto f
p:
	z = W
	goto q
d:
	return 0
B:
	R = Fn9012(m, 8)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto d
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4))) = a2
	*I(p.Add(a, u(R))) = 10037816
	*I(p.Add(a, v(u(l0))+36)) = R
	*I(p.Add(a, v(u(Y))+4)) = R
	goto C
g:
	ac = 0
	goto y
b:
	if k == 0 {
		goto g
	}
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if aW == 10 {
		ab = e
		P = f
		goto k
	}
	if u(f) < 4 {
		ab = e
		P = f
		goto k
	}
	O = e
	Z = f
E:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	aB = aX ^ 168430090
	aC = -2139062144
	if (16843008-aB|aB)&aC != aC {
		o = O
		q = Z
		goto e
	}
	aD = O + 4
	aa = Z + -4
	if 3 < u(aa) {
		O = aD
		Z = aa
		goto E
	}
	ab = aD
	P = aa
k:
	if P == 0 {
		goto g
	}
	o = ab
	q = P
	goto e
i:
	k = base.B2i32(j != as)
	e = b
	f = j
	goto b
v:
	A = j + -1
	at = 0
	au = base.B2i32(A != at)
	C = b + 1
	if C&3 == at {
		k = au
		e = C
		f = A
		goto b
	}
	if A == 0 {
		k = au
		e = C
		f = A
		goto b
	}
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if aT == 10 {
		o = C
		q = A
		goto e
	}
	D = j + -2
	av = 0
	aw = base.B2i32(D != av)
	E = b + 2
	if E&3 == av {
		k = aw
		e = E
		f = D
		goto b
	}
	if D == 0 {
		k = aw
		e = E
		f = D
		goto b
	}
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if aU == 10 {
		o = E
		q = D
		goto e
	}
	F = j + -3
	ax = 0
	ay = base.B2i32(F != ax)
	az = 3
	G = b + az
	if G&az == ax {
		k = ay
		e = G
		f = F
		goto b
	}
	if F == 0 {
		k = ay
		e = G
		f = F
		goto b
	}
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	if aV == 10 {
		o = G
		q = F
		goto e
	}
	aA = j + -4
	k = base.B2i32(aA != 0)
	e = b + 4
	f = aA
	goto b
x:
	aF = aE + -1
	if aF != 0 {
		Q = Q + 1
		aE = aF
		goto w
	}
	goto g
z:
	H = ac
	goto A
}
func Fn17744(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ae, S, g, aH, r, af, ag, s, aI, t, ah, ai, w, aJ, x, aj i
	var ak, al, y, aK, am, h, c, d, aL, J, T, aM, an, ao, ap, U i
	var V, K, l, n, L, aq, aN, ar, W, z, aO, aP, N, aQ, aR, X i
	var b, Y, j, as, aS, A, at, au, C, aT, D, av, aw, E, aU, F i
	var ax, ay, az, G, aV, aA, k, e, f, aW, O, Z, aX, aB, aC, aD i
	var aa, ab, P, o, q, Q, aE, aY, aF, ac, H, aZ, a0, R, a1, a2 i
	var a3, ad, aG i
	_, _ = aO, aZ
	ae = 0
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	g = l2 - l1
	if l1&3 == ae {
		goto h
	}
	if g == 0 {
		goto h
	}
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if aH != 10 {
		goto l
	}
	l = l1
	n = g
c:
	L = l
	aq = n
m:
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	if aN != 10 {
		goto n
	}
	W = L
o:
	if W != 0 {
		goto p
	}
	z = l2
q:
	if z == l1 {
		goto r
	}
	aO = Fn17741(m, l0, l1, z)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto d
	}
s:
	X = z + base.B2i32(z != l2)
	if X == l2 {
		aG = X
		goto t
	}
	b = X
u:
	Y = *I(p.Add(a, v(u(l0))+36))
	j = l2 - b
	as = 0
	if b&3 == as {
		goto i
	}
	if j == 0 {
		goto i
	}
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if aS != 10 {
		goto v
	}
	o = b
	q = j
e:
	Q = o
	aE = q
w:
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	if aY != 10 {
		goto x
	}
	ac = Q
y:
	if ac != 0 {
		goto z
	}
	H = l2
A:
	if H == b {
		goto B
	}
	aZ = Fn17741(m, l0, b, H)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto d
	}
C:
	Fn17749(m, l0, S, Y)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto d
	}
	ad = H + base.B2i32(H != l2)
	if ad != l2 {
		b = ad
		goto u
	}
	aG = ad
t:
	return aG
r:
	N = Fn9012(m, 8)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto d
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4))) = aR
	*I(p.Add(a, u(N))) = 10037816
	*I(p.Add(a, v(u(l0))+36)) = N
	*I(p.Add(a, v(u(S))+4)) = N
	goto s
f:
	W = 0
	goto o
a:
	if h == 0 {
		goto f
	}
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if aL == 10 {
		V = c
		K = d
		goto j
	}
	if u(d) < 4 {
		V = c
		K = d
		goto j
	}
	J = c
	T = d
D:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	an = aM ^ 168430090
	ao = -2139062144
	if (16843008-an|an)&ao != ao {
		l = J
		n = T
		goto c
	}
	ap = J + 4
	U = T + -4
	if 3 < u(U) {
		J = ap
		T = U
		goto D
	}
	V = ap
	K = U
j:
	if K == 0 {
		goto f
	}
	l = V
	n = K
	goto c
h:
	h = base.B2i32(g != ae)
	c = l1
	d = g
	goto a
l:
	r = g + -1
	af = 0
	ag = base.B2i32(r != af)
	s = l1 + 1
	if s&3 == af {
		h = ag
		c = s
		d = r
		goto a
	}
	if r == 0 {
		h = ag
		c = s
		d = r
		goto a
	}
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if aI == 10 {
		l = s
		n = r
		goto c
	}
	t = g + -2
	ah = 0
	ai = base.B2i32(t != ah)
	w = l1 + 2
	if w&3 == ah {
		h = ai
		c = w
		d = t
		goto a
	}
	if t == 0 {
		h = ai
		c = w
		d = t
		goto a
	}
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if aJ == 10 {
		l = w
		n = t
		goto c
	}
	x = g + -3
	aj = 0
	ak = base.B2i32(x != aj)
	al = 3
	y = l1 + al
	if y&al == aj {
		h = ak
		c = y
		d = x
		goto a
	}
	if x == 0 {
		h = ak
		c = y
		d = x
		goto a
	}
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if aK == 10 {
		l = y
		n = x
		goto c
	}
	am = g + -4
	h = base.B2i32(am != 0)
	c = l1 + 4
	d = am
	goto a
n:
	ar = aq + -1
	if ar != 0 {
		L = L + 1
		aq = ar
		goto m
	}
	goto f
p:
	z = W
	goto q
d:
	return 0
B:
	R = Fn9012(m, 8)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto d
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4))) = a2
	*I(p.Add(a, u(R))) = 10037816
	*I(p.Add(a, v(u(l0))+36)) = R
	*I(p.Add(a, v(u(Y))+4)) = R
	goto C
g:
	ac = 0
	goto y
b:
	if k == 0 {
		goto g
	}
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if aW == 10 {
		ab = e
		P = f
		goto k
	}
	if u(f) < 4 {
		ab = e
		P = f
		goto k
	}
	O = e
	Z = f
E:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	aB = aX ^ 168430090
	aC = -2139062144
	if (16843008-aB|aB)&aC != aC {
		o = O
		q = Z
		goto e
	}
	aD = O + 4
	aa = Z + -4
	if 3 < u(aa) {
		O = aD
		Z = aa
		goto E
	}
	ab = aD
	P = aa
k:
	if P == 0 {
		goto g
	}
	o = ab
	q = P
	goto e
i:
	k = base.B2i32(j != as)
	e = b
	f = j
	goto b
v:
	A = j + -1
	at = 0
	au = base.B2i32(A != at)
	C = b + 1
	if C&3 == at {
		k = au
		e = C
		f = A
		goto b
	}
	if A == 0 {
		k = au
		e = C
		f = A
		goto b
	}
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if aT == 10 {
		o = C
		q = A
		goto e
	}
	D = j + -2
	av = 0
	aw = base.B2i32(D != av)
	E = b + 2
	if E&3 == av {
		k = aw
		e = E
		f = D
		goto b
	}
	if D == 0 {
		k = aw
		e = E
		f = D
		goto b
	}
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if aU == 10 {
		o = E
		q = D
		goto e
	}
	F = j + -3
	ax = 0
	ay = base.B2i32(F != ax)
	az = 3
	G = b + az
	if G&az == ax {
		k = ay
		e = G
		f = F
		goto b
	}
	if F == 0 {
		k = ay
		e = G
		f = F
		goto b
	}
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	if aV == 10 {
		o = G
		q = F
		goto e
	}
	aA = j + -4
	k = base.B2i32(aA != 0)
	e = b + 4
	f = aA
	goto b
x:
	aF = aE + -1
	if aF != 0 {
		Q = Q + 1
		aE = aF
		goto w
	}
	goto g
z:
	H = ac
	goto A
}
func Fn18318(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, h, f, d, j, k, e, l, n, o, q, r, s, t, w i
	var x, y, z i
	_ = x
	g = m.G0
	c = g - 16
	m.G0 = c
	h = m.G1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(h+384)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4260, 4)))
	if d == 0 {
		goto c
	}
	Fn15659(m, c+14, d, 859543, 10)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 14, 1))))
	if k != 0 {
		goto d
	}
	e = Fn9646(m, c, 9359917)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 825, 1))))
	o = i(*B(p.Add(a, base.MemoryEA(m, 0, 17822428, 1))))
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < q {
		goto e
	}
	r = *I(p.Add(a, u(e)))
	s = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
e:
	if i(u(n)>>7)&o != 0 {
		goto b
	}
c:
	x = Fn28761(m, l0+160, 1018265, 49)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
f:
	z = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 1))) = b(z)
	m.G0 = c + 16
	return l0 + 160
a:
	return 0
b:
	Fn15223(m, f, l0+160)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto f
d:
	t = i(*B(p.Add(a, base.MemoryEA(m, 0, 17822428, 1))))
	if t != 1 {
		goto c
	}
	goto b
	goto b
}
func Fn18712(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, d, o, e, q, r, s, c, f, t, g, h, w, x, y, z i
	var A, C, D, k, l i
	var E, F, G j
	n = m.G0
	d = n - 16
	m.G0 = d
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	e = *I(p.Add(a, v(u(l0))+44))
	if u(o-e) < 32 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+44)) = e + 32
	c = e
d:
	if c != 0 {
		goto e
	}
	k = 1
f:
	m.G0 = d + 16
	return k
c:
	q = Fn52150(m, l0+40, 32)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto d
	}
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = E
	f = 16
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+f)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+f)), 0, 1))) = b(t)
	g = 8
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l1+g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+g)), 0, 8))) = F
	h = c + 20
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 31, 1))))
	if w < 0 {
		goto g
	}
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l1+20)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = G
	l = 28
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1+l)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+l)), 0, 4))) = x
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = c
	C = Fn17364(m, l0, d+12)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = C
	goto f
g:
	y = *I(p.Add(a, v(u(l1))+20))
	z = *I(p.Add(a, v(u(l1))+24))
	Fn7948(m, h, y, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn18826(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var f, o, g, h, j, c, q, y, z, A, B, C, E, k, F, G i
	var l, n, H, J, r, s, b, t, K, L, N, O, P, Q, R, S i
	var T i
	var w, x, U, e d
	_ = G
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if o != 0 {
		goto c
	}
	r = f
	s = 0
	b = f
d:
	w = d(0)
	if b == r+s<<5 {
		e = w
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	K = *I(p.Add(a, u(l1)))
	L = *I(p.Add(a, v(u(l1))+4))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 112, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 12, 4)))
	R = m.T0[Q].(func(*base.Module, i, i, i, i, i) i)(m, t, K, L, N, O)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if R < 0 {
		e = w
		goto a
	}
	x = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	T = *I(p.Add(a, v(u(l0))+76))
	if b == T {
		e = x
		goto a
	}
	U = *D(p.Add(a, base.MemoryEA(m, v(u(b+-8)), 0, 8)))
	e = base.F64_sub(x, U)
a:
	return e
c:
	g = o
	h = f
e:
	j = i(u(g) >> 1)
	c = h + j<<5
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	y = *I(p.Add(a, u(c)))
	z = *I(p.Add(a, v(u(c))+4))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 112, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 4)))
	k = m.T0[E].(func(*base.Module, i, i, i, i, i) i)(m, q, y, z, A, B)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = base.B2i32(k < 0)
	if k < 0 {
		goto f
	}
	l = h
g:
	if k < 0 {
		goto h
	}
	n = j
i:
	if n != 0 {
		g = n
		h = l
		goto e
	}
	H = *I(p.Add(a, v(u(l0))+80))
	J = *I(p.Add(a, v(u(l0))+76))
	r = J
	s = H
	b = l
	goto d
b:
	return d(0)
f:
	l = c + 32
	goto g
h:
	n = g + (j ^ -1)
	goto i
}
func Fn19082(m *base.Module, l0 int32) {
	a := m.M
	var c, f, d, g, j, q, r, s, t, k, w, x, y, z, e, A i
	var l, C, n, D, E, F, o, G, J, K, L, N i
	_ = s
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 4)))
	if c == 0 {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if f == 14814388 {
		goto d
	}
	d = f
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, j)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if g != 14814388 {
		d = g
		goto e
	}
d:
	*I(p.Add(a, u(c))) = 14814388
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = k
	*I(p.Add(a, v(u(l0))+200)) = k
	*I(p.Add(a, v(u(c))+4)) = c
c:
	w = 256
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 204, 2))) = h(w)
	x = *I(p.Add(a, v(u(l0))+172))
	switch x + -6 {
	case 0:
		goto a
	case 1:
		goto f
	default:
	}
g:
	Fn19068(m, l0)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		return
	}
b:
	return
a:
	F = *I(p.Add(a, v(u(l0))+120))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 40, 4)))
	K = m.T0[J].(func(*base.Module, i) i)(m, o)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+172)) = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 352, 4))) = 0
	goto g
f:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4)))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 2, 1))))
	if z != 1 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+120))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 1))))
	l = 1
	C = A | l
	*B(p.Add(a, v(u(e))+56)) = b(C)
	n = *I(p.Add(a, v(u(e))+12))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 488, 1))))
	E = D | l
	*B(p.Add(a, v(u(n))+488)) = b(E)
	goto a
}
func Fn19084(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, c, d, f, g, q, r, h, s, t, w, x, y, k, l i
	var z, A, n, B, C, e i
	var D j
	o = m.G0
	b = o - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = *I(p.Add(a, u(l1)))
	if l2&1 == 0 {
		goto d
	}
	f = 1
	g = l0 + c>>(uint(f)%32)
	if c&f == 0 {
		goto e
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q+d)), 0, 4)))
	h = r
f:
	s = m.T0[h].(func(*base.Module, i, i) i)(m, g, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto b
	}
d:
	if l2&4 == 0 {
		goto g
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	*I(p.Add(a, v(u(b))+8)) = d
	D = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = D
	x = Fn27395(m, w, b, l2, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto b
	}
g:
	if l2&2 != 0 {
		goto h
	}
	e = 0
c:
	m.G0 = b + 16
	return e
b:
	e = 1
	goto c
e:
	h = d
	goto f
a:
	return 0
h:
	k = 1
	l = l0 + c>>(uint(k)%32)
	if c&k == 0 {
		n = d
		goto i
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z+d)), 0, 4)))
	n = A
i:
	B = m.T0[n].(func(*base.Module, i, i) i)(m, l, l3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = B
	goto c
}
func Fn20484(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, d, g, e, h, k, c, l, n, o, q, r, s, t, w i
	var x, y, z, A, C, D i
	var E, F j
	_, _, _, _ = k, n, x, D
	f = m.G0
	b = f - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 254
	*I(p.Add(a, v(u(b))+24)) = 509611
	d = l0 + 16
	*I(p.Add(a, v(u(b))+20)) = d
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if g&15 != 0 {
		goto b
	}
	e = 0
	h = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(e), base.Ui32(i(10))))
	if h == e {
		goto c
	}
b:
	k = Fn9547(m, d, 0)
	a = m.M
c:
	c = Fn20475(m, b+8, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn20485(m, l0, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < z {
		goto e
	}
	A = *I(p.Add(a, u(c)))
	C = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, A, C&2147483647)
	a = m.M
e:
	D = Fn9550(m, d)
	a = m.M
	m.G0 = b + 32
	return
a:
	w = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	x = Fn12971(m, b+20)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto f
	}
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
f:
	return
d:
	q = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < r {
		goto g
	}
	s = *I(p.Add(a, u(c)))
	t = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, s, t&2147483647)
	a = m.M
g:
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto a
}
func Fn20678(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, b, H, e, c, l, J, n, f, o, q, r, K, L, s, t i
	var g, N, h, d, O, w, j, x, y, z, P, Q, A, B, C, D i
	var E, R, S, F, G i
	k = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4)))
	e = *I(p.Add(a, v(u(b))+80))
	if e < k {
		c = H
	} else {
		c = e
	}
	if c+-1 < 0 {
		g = k
	} else {
		l = 0
		J = *I(p.Add(a, v(u(b))+84))
		if e < l {
			n = J
		} else {
			n = b + 84
		}
		f = c<<2 + n + -4
		o = l
		q = c
		for {
			r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
			K = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 112, 4)))
			L = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 140, 4)))
			s = K + o + L
			t = q + -1
			if t != 0 {
				f = f + -4
				o = s
				q = t
				continue
			}
			break
			break
		}
		g = s
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 4)))
	h = *I(p.Add(a, v(u(b))+152))
	if h < 0 {
		d = N
	} else {
		d = h
	}
	if d+-1 < 0 {
		C = g
	} else {
		O = *I(p.Add(a, v(u(b))+156))
		if h < 0 {
			w = O
		} else {
			w = b + 156
		}
		j = d<<2 + w + -4
		x = g
		y = d
		for {
			z = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
			P = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 112, 4)))
			Q = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 140, 4)))
			A = P + x + Q
			B = y + -1
			if B != 0 {
				j = j + -4
				x = A
				y = B
				continue
			}
			break
			break
		}
		C = A
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 236, 4)))
	E = *I(p.Add(a, u(b)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 112, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 140, 4)))
	F = D + (R + S - C)
	if u(D) < u(F) {
		G = 0
	} else {
		G = F
	}
	return G
}
func Fn21340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var z, d, g, n, A, C, D, E, e, F, o, G, H, K, f, L i
	var q, N, O, h, r, s, c, P, t, k, w, x, l i
	var y, Q j
	z = m.G0
	d = z - 32
	m.G0 = d
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	if l2 != 0 {
		e = l2
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 1108, 4)))
	if n == 0 {
		e = l2
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	D = Fn23435(m, n, A, C, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = D
b:
	if e != 0 {
		goto d
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = F
	o = 0
	Fn52178(m, 1327, o, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	l = o
c:
	m.G0 = d + 32
	return l
a:
	return 0
d:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 940, 4)))
	if H != 0 {
		goto e
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 952, 1))))
	if K != 1 {
		f = l3
		goto f
	}
e:
	f = 0
f:
	L = *I(p.Add(a, v(u(l0))+12))
	q = Fn9693(m, 140, L, 9685386)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if q == 0 {
		l = 0
		goto c
	}
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8))) = y
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	h = *I(p.Add(a, v(u(e))+8))
	*J(p.Add(a, v(u(d))+16)) = y
	if f != 0 {
		goto g
	}
	r = 0
h:
	if f != 0 {
		goto i
	}
	s = 0
j:
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	c = Fn12990(m, q)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4))) = s
	*I(p.Add(a, v(u(c))+132)) = r
	P = 0
	*B(p.Add(a, v(u(c))+128)) = b(P)
	*I(p.Add(a, v(u(c))+124)) = O
	*I(p.Add(a, v(u(c))+120)) = 9919836
	*I(p.Add(a, u(c))) = 9919164
	*J(p.Add(a, v(u(c))+112)) = Q
	t = 1
	*B(p.Add(a, v(u(c))+105)) = b(t)
	k = h + -14
	if i(base.Ui32(i(57))>>(uint(k&255)%32))&t != 0 {
		goto k
	}
	w = h
l:
	if u(k) < 6 {
		goto m
	}
	x = h
n:
	*B(p.Add(a, v(u(c))+98)) = b(x)
	l = c
	goto c
g:
	r = l4 - f
	goto h
i:
	s = l5 - l4
	goto j
k:
	w = base.I32_wrap_i64(j(base.Ui64(j(12146284953610)) >> (uint(base.I64_extend_i32_u(k)<<3) % 64)))
	goto l
m:
	x = w
	goto n
}
func Fn21968(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, f, b, g, d, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C i
	var D, E j
	_, _ = o, s
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	if f == 0 {
		goto b
	}
	b = Fn9646(m, c+4, 168172)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = Fn52206(m, 20, 16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto d
	}
	if d == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9823728
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = 0
	l = *I(p.Add(a, v(u(l0))+124))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	o = Fn9782(m, d+8, l, n)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
e:
	s = Fn28845(m, l1, b, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < A {
		goto b
	}
	B = *I(p.Add(a, u(b)))
	C = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, B, C&2147483647)
	a = m.M
b:
	m.G0 = c + 16
	return
a:
	return
d:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	w = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < x {
		goto g
	}
	y = *I(p.Add(a, u(b)))
	z = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, y, z&2147483647)
	a = m.M
g:
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto a
f:
	r = i(m.ExcTag)
	D = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9058(m, d)
	a = m.M
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(D)
		m.ExcPending = 1
	}
	goto c
}
func Fn22033(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, o, q, e, r, s, t, w, x, f, g, c, y, z, h, A i
	var C, D, E, j, F, G, H, J, K, k, l, n i
	d = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	e = m.T0[q].(func(*base.Module, i) i)(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if u(e+-1) < 4 {
		goto d
	}
	if e == 0 {
		goto e
	}
b:
	l = d
	n = 0
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))) = b(l)
	*B(p.Add(a, u(l0))) = b(n)
	return
c:
	if l3 == 0 {
		k = d
		goto g
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 352, 4)))
	k = base.B2i32(K == 0)
g:
	l = k
	n = 1
	goto f
e:
	F = *I(p.Add(a, u(l1)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 40, 4)))
	H = m.T0[G].(func(*base.Module, i) i)(m, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H != l2 {
		goto b
	}
	goto c
d:
	s = *I(p.Add(a, u(l1)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == l2 {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	if f == g {
		goto b
	}
	c = f
h:
	y = *I(p.Add(a, v(u(l1))+32))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	h = 2
	A = *I(p.Add(a, base.MemoryEA(m, v(u(y+z<<(uint(h)%32)+i(u(c)>>6)&67108860)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A+c&255<<(uint(h)%32))), 0, 4)))
	Fn22033(m, l0, C, l2, l3+1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if E != 0 {
		goto i
	}
	j = c + 1
	if g == j {
		goto b
	}
	c = j
	goto h
a:
	return
i:
	return
}
func Fn22148(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, e, c, j, k, l, n, o, d, f, q, g, r, s, t i
	var w, x, y, z, A, C i
	h = m.G0
	b = h - 48
	m.G0 = b
	if l1 != 0 {
		goto d
	}
	e = 120
e:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 116, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 1 {
		goto b
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 308, 1))))
	if o != 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	if d == 0 {
		goto b
	}
	if l1 != 0 {
		goto f
	}
	f = 244
g:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 4)))
	if l1 != 0 {
		goto h
	}
	g = 302
i:
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+g)), 0, 1))))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 84, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 2 {
		goto b
	}
	if base.B2i32(q == 2)&r != 0 {
		goto b
	}
	y = *I(p.Add(a, v(u(c))+56))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = y
	Fn52178(m, 1659, 0, b+32)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	m.G0 = b + 48
	return
b:
	if l1 == 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 847805
	Fn52178(m, 1491, 0, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto c
d:
	e = 124
	goto e
a:
	return
f:
	f = 248
	goto g
h:
	g = 303
	goto i
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 847808
	Fn52178(m, 1491, 0, b+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn23081(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, k, l, n, o, q, r, s, t, w, x, y, z i
	var A, B, c, C, d, D, E, F, b i
	var G, H, J j
	e = m.G0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 140, 4)))
	G = m.T0[g].(func(*base.Module, i) j)(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = Fn52007(m, base.I32_wrap_i64(G), 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 148, 4)))
	H = m.T0[o].(func(*base.Module, i) j)(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn52007(m, base.I32_wrap_i64(H), 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 156, 4)))
	J = m.T0[w].(func(*base.Module, i) j)(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn52007(m, base.I32_wrap_i64(J), 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = m.G1
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(C-d) < 16 {
		goto b
	}
	*I(p.Add(a, v(u(c))+4)) = d + 16
	b = d
c:
	if b == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = y
	*I(p.Add(a, v(u(b))+8)) = r
	*I(p.Add(a, v(u(b))+4)) = k
	*I(p.Add(a, u(b))) = 10274436
d:
	return b
a:
	return 0
b:
	D = Fn52150(m, c, 16)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		b = D
		goto c
	}
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn23509(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, f, o, q, b, g, c, r j
	var s, t, w, d, h, x, y, k, e, z, l i
	if l0 == l1 {
		goto a
	}
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	f = 2199023255552
	*J(p.Add(a, v(u(l0))+16)) = n | f
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*J(p.Add(a, v(u(l1))+16)) = o | f
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = s
	t = *I(p.Add(a, v(u(l0))+4))
	if t != 0 {
		goto b
	}
	w = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l0))+4)) = w
b:
	q = *J(p.Add(a, v(u(l1))+16))
	d = base.I32_wrap_i64(j(v(q)>>9)) & 1073741823
	h = *I(p.Add(a, v(u(l0))+8))
	if h != 0 {
		e = h
		goto c
	}
	b = *J(p.Add(a, v(u(l0))+16))
	g = 8192
	if b&549755813376 == g {
		goto d
	}
	c = b&-4947802324481 | g
e:
	*J(p.Add(a, v(u(l0))+16)) = c & -9
	x = Fn52206(m, base.I32_wrap_i64(j(v(c)>>9))&1073741823+9, 8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto f
	}
	k = x + 9
	*I(p.Add(a, v(u(l0))+8)) = k
	e = k
c:
	if d == 0 {
		goto g
	}
	if d != 0 {
		z = *I(p.Add(a, v(u(l1))+8))
		base.MemoryCopy(m, e, z, d)
		return l0
	}
a:
	return l0
d:
	c = b
	goto e
f:
	return 0
g:
	r = *J(p.Add(a, v(u(l0))+16))
	l = base.I32_wrap_i64(j(v(r)>>9)) & 1073741823
	if l == 0 {
		goto a
	}
	base.MemoryFill(m, e, i(0), l)
	goto a
}
func Fn23915(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, d, g, e, c, h, k, l, n, o, q, r, b, s, t, w i
	var x, y, z, A, B, C, D i
	var E j
	_ = t
	f = m.G0
	d = f - 16
	m.G0 = d
	if l1 == 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 576, 4)))
	if h == 0 {
		goto c
	}
	if u(e+-3) < 2 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 580, 4))) = 0
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	Fn28239(m, 18362016, l, e, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	m.G0 = d + 16
	return
c:
	if e == 4 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, 0, 17902576, 4)))
	q = *I(p.Add(a, v(u(c))+188))
	r = *I(p.Add(a, v(u(c))+192))
	b = Fn9782(m, d+4, q, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = Fn23897(m, o, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto e
	}
	B = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < B {
		goto a
	}
	C = *I(p.Add(a, u(b)))
	D = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, C, D&2147483647)
	a = m.M
	goto a
b:
	return
e:
	x = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < y {
		goto f
	}
	z = *I(p.Add(a, u(b)))
	A = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, z, A&2147483647)
	a = m.M
f:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto b
	goto b
}
func Fn24114(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, t, h, w, x, f, j, y, k, l, z, n, e, c, A, C i
	var g, D, o, E, q, r, F, s, G, H i
	_, _ = x, E
	d = l0 + 3128
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if t&15 != 0 {
		goto d
	}
	h = 0
	w = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(h), base.Ui32(i(10))))
	if w == h {
		goto e
	}
d:
	x = Fn9547(m, d, 0)
	a = m.M
e:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1072, 4)))
	if f == 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if j == 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1076, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if u(y) < u(k) {
		goto a
	}
	l = k + 1
	if l == 0 {
		goto f
	}
	base.MemoryCopy(m, f, j, l)
f:
	z = *I(p.Add(a, v(u(l0))+1072))
	g = z
b:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g != 0 {
		goto g
	}
	o = 0
h:
	*I(p.Add(a, v(u(l0))+1076)) = o
	E = Fn9550(m, d)
	a = m.M
	q = *I(p.Add(a, u(l1)))
	r = 0
	F = *I(p.Add(a, v(u(l0))+1072))
	s = base.B2i32(q != r) & base.B2i32(F == r)
	if s != 0 {
		goto i
	}
	G = *I(p.Add(a, v(u(l1))+4))
	Fn61439(m, q, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
i:
	return s
a:
	Fn9058(m, f)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1072, 8))) = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if n == 0 {
		g = 0
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = Fn52206(m, e+1, 1040)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	if c == 0 {
		goto j
	}
	if e == 0 {
		goto k
	}
	base.MemoryCopy(m, c, n, e)
k:
	C = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+e)), 0, 1))) = b(C)
j:
	*I(p.Add(a, v(u(l0))+1072)) = c
	g = c
	goto b
c:
	return 0
g:
	o = D
	goto h
}
func Fn24166(m *base.Module, l0 int32) {
	a := m.M
	var c, n, o, d, q, r, s, t, w, e, x, y, z, A, C, D i
	var f, E, g, F, G, H, K, h, L, N, O, P, Q, R, S i
	var l, T, U j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 1))))
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	switch o + -1 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto b
	default:
	}
	f = *I(p.Add(a, v(u(l0))+v(k[9])))
	E = *I(p.Add(a, v(u(l0))+v(k[10])))
	g = 0
	l = 0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 136, 4)))
	H = m.T0[G].(func(*base.Module, i, i, i, j, j, i) i)(m, f, E, g, l, l, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	if H == 0 {
		goto b
	}
a:
	return
b:
	S = 1
	*B(p.Add(a, v(u(c))+68)) = b(S)
	goto a
d:
	h = *I(p.Add(a, v(u(l0))+v(k[9])))
	L = *I(p.Add(a, v(u(l0))+v(k[10])))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 624, 4)))
	T = *J(p.Add(a, v(u(c))+608))
	U = *J(p.Add(a, v(u(c))+616))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 136, 4)))
	Q = m.T0[P].(func(*base.Module, i, i, i, j, j, i) i)(m, h, L, N, T, U, c+76)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	if Q != 0 {
		goto a
	}
	goto b
e:
	e = *I(p.Add(a, v(u(l0))+v(k[9])))
	x = *I(p.Add(a, v(u(l0))+v(k[10])))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 624, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 140, 4)))
	C = m.T0[A].(func(*base.Module, i, i, i) i)(m, e, x, y)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	if C == 0 {
		goto b
	}
	goto a
f:
	d = *I(p.Add(a, v(u(l0))+v(k[9])))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 600, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 144, 4)))
	t = m.T0[s].(func(*base.Module, i, i, i, i) i)(m, d, q, c+76, c+592)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	if t == 0 {
		goto b
	}
	goto a
c:
	return
}
func Fn24207(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Y, Z, aa, ab, ac, n, a4, ad, ae, o, q, af, ag, ah, r, ai i
	var a5, aj, ak, s, al, c, t, am, an, ao, w, a6, ap, aq, x, ar i
	var y, g, as, z, at, a7, au, av, A, aw, k, ax, a8, ay, B, az i
	var d, aA, l, C, aB, aC, aD, D, a9, aE, aF, E, aG, F, h, aH i
	var G, aI, ba, aJ, aK, H, aL, aM, aN, K, aO, L, N, O, e, f i
	var P, aP, aQ, aR, Q, bb, aS, aT, R, S, T, b, aU, U, aV, bc i
	var aW, aX, V, aY, W, aZ, bd, be, bf, a0, X, a1, a2, a3 i
	var bg, bh j
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if Y != -1 {
		q = Y
	} else {
		Z = 0
		aa = *I(p.Add(a, v(u(l1))+4))
		ab = *I(p.Add(a, v(u(l1))+8))
		if aa == ab {
			o = Z
		} else {
			ac = Z
			n = aa
			for {
				a4 = *I(p.Add(a, base.MemoryEA(m, v(u(n+8)), 0, 4)))
				ad = a4 + ac
				ae = n + 12
				if ae != ab {
					ac = ad
					n = ae
					continue
				}
				break
				break
			}
			o = ad
		}
		*I(p.Add(a, v(u(l1))+12)) = o
		q = o
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	if af != -1 {
		al = af
	} else {
		ag = *I(p.Add(a, v(u(l2))+4))
		ah = *I(p.Add(a, v(u(l2))+8))
		if ag != ah {
			r = ag
			ai = 0
			for {
				a5 = *I(p.Add(a, base.MemoryEA(m, v(u(r+8)), 0, 4)))
				aj = a5 + ai
				ak = r + 12
				if ak != ah {
					r = ak
					ai = aj
					continue
				}
				break
				break
			}
			s = aj
		} else {
			s = 0
		}
		*I(p.Add(a, v(u(l2))+12)) = s
		al = s
	}
	c = *I(p.Add(a, v(u(l1))+8))
	t = *I(p.Add(a, v(u(l1))+4))
	am = *I(p.Add(a, v(u(l1))+12))
	if am != -1 {
		ar = am
	} else {
		an = 0
		if t == c {
			x = an
		} else {
			ao = an
			w = t
			for {
				a6 = *I(p.Add(a, base.MemoryEA(m, v(u(w+8)), 0, 4)))
				ap = a6 + ao
				aq = w + 12
				if aq != c {
					ao = ap
					w = aq
					continue
				}
				break
				break
			}
			x = ap
		}
		*I(p.Add(a, v(u(l1))+12)) = x
		ar = x
	}
	y = *I(p.Add(a, v(u(l2))+8))
	g = *I(p.Add(a, v(u(l2))+4))
	as = *I(p.Add(a, v(u(l2))+12))
	if as != -1 {
		aw = as
	} else {
		if g != y {
			z = g
			at = 0
			for {
				a7 = *I(p.Add(a, base.MemoryEA(m, v(u(z+8)), 0, 4)))
				au = a7 + at
				av = z + 12
				if av != y {
					z = av
					at = au
					continue
				}
				break
				break
			}
			A = au
		} else {
			A = 0
		}
		*I(p.Add(a, v(u(l2))+12)) = A
		aw = A
	}
	if c != g {
		ay = 0
	} else {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = 0
		ax = c + -4
		a8 = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
		*I(p.Add(a, u(ax))) = k + a8
		*I(p.Add(a, v(u(l1))+12)) = k + ar
		*I(p.Add(a, v(u(l1))+8)) = c
		*I(p.Add(a, v(u(l1))+4)) = t
		*I(p.Add(a, v(u(l2))+12)) = aw - k
		*I(p.Add(a, v(u(l2))+8)) = y
		*I(p.Add(a, v(u(l2))+4)) = g + 12
		ay = k
	}
	B = ay + q
	az = al + q
	if u(az) < u(l0) {
		d = az
	} else {
		d = l0
	}
	if u(B) <= u(d) {
		N = B
	} else {
		aA = B
		for {
			l = *I(p.Add(a, v(u(l1))+8))
			C = *I(p.Add(a, v(u(l1))+4))
			aB = *I(p.Add(a, v(u(l1))+12))
			if aB != -1 {
				aG = aB
			} else {
				aC = 0
				if C == l {
					E = aC
				} else {
					aD = aC
					D = C
					for {
						a9 = *I(p.Add(a, base.MemoryEA(m, v(u(D+8)), 0, 4)))
						aE = a9 + aD
						aF = D + 12
						if aF != l {
							aD = aE
							D = aF
							continue
						}
						break
						break
					}
					E = aE
				}
				*I(p.Add(a, v(u(l1))+12)) = E
				aG = E
			}
			F = *I(p.Add(a, v(u(l2))+8))
			h = *I(p.Add(a, v(u(l2))+4))
			aH = *I(p.Add(a, v(u(l2))+12))
			if aH != -1 {
				aL = aH
			} else {
				if h != F {
					G = h
					aI = 0
					for {
						ba = *I(p.Add(a, base.MemoryEA(m, v(u(G+8)), 0, 4)))
						aJ = ba + aI
						aK = G + 12
						if aK != F {
							G = aK
							aI = aJ
							continue
						}
						break
						break
					}
					H = aJ
				} else {
					H = 0
				}
				*I(p.Add(a, v(u(l2))+12)) = H
				aL = H
			}
			aM = -8
			aN = l + aM
			bg = *J(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(h+aM)), 0, 8))) = bg
			*J(p.Add(a, u(aN))) = 0
			K = *I(p.Add(a, base.MemoryEA(m, v(u(h+-4)), 0, 4)))
			aO = -12
			*I(p.Add(a, v(u(l1))+8)) = l + aO
			*I(p.Add(a, v(u(l1))+4)) = C
			*I(p.Add(a, v(u(l1))+12)) = aG - K
			*I(p.Add(a, v(u(l2))+12)) = K + aL
			*I(p.Add(a, v(u(l2))+8)) = F
			*I(p.Add(a, v(u(l2))+4)) = h + aO
			L = aA - K
			if u(d) < u(L) {
				aA = L
				continue
			}
			break
			break
		}
		N = L
	}
	if u(d) <= u(N) {
	} else {
		O = N
		for {
			e = d - O
			f = *I(p.Add(a, v(u(l1))+8))
			P = *I(p.Add(a, v(u(l1))+4))
			aP = *I(p.Add(a, v(u(l1))+12))
			if aP != -1 {
				S = aP
			} else {
				aQ = 0
				if P == f {
					R = aQ
				} else {
					aR = aQ
					Q = P
					for {
						bb = *I(p.Add(a, base.MemoryEA(m, v(u(Q+8)), 0, 4)))
						aS = bb + aR
						aT = Q + 12
						if aT != f {
							aR = aS
							Q = aT
							continue
						}
						break
						break
					}
					R = aS
				}
				*I(p.Add(a, v(u(l1))+12)) = R
				S = R
			}
			T = *I(p.Add(a, v(u(l2))+8))
			b = *I(p.Add(a, v(u(l2))+4))
			aU = *I(p.Add(a, v(u(l2))+12))
			if aU != -1 {
				aY = aU
			} else {
				if b != T {
					U = b
					aV = 0
					for {
						bc = *I(p.Add(a, base.MemoryEA(m, v(u(U+8)), 0, 4)))
						aW = bc + aV
						aX = U + 12
						if aX != T {
							U = aX
							aV = aW
							continue
						}
						break
						break
					}
					V = aW
				} else {
					V = 0
				}
				*I(p.Add(a, v(u(l2))+12)) = V
				aY = V
			}
			W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
			if u(e) < u(W) {
				bd = *I(p.Add(a, v(u(b))+4))
				*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = e
				*I(p.Add(a, v(u(f))+4)) = bd
				be = *I(p.Add(a, v(u(b))+4))
				*I(p.Add(a, v(u(b))+4)) = be + e
				bf = *I(p.Add(a, v(u(b))+8))
				a0 = S + e
				X = e
				a1 = bf - e
				a2 = b
			} else {
				bh = *J(p.Add(a, v(u(b))+4))
				*J(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 8))) = bh
				aZ = 0
				*I(p.Add(a, v(u(b))+4)) = aZ
				a0 = W + S
				X = W
				a1 = aZ
				a2 = b + 12
			}
			*I(p.Add(a, v(u(b))+8)) = a1
			*I(p.Add(a, v(u(l1))+12)) = a0
			*I(p.Add(a, v(u(l1))+8)) = f + 12
			*I(p.Add(a, v(u(l1))+4)) = P
			*I(p.Add(a, v(u(l2))+12)) = aY - X
			*I(p.Add(a, v(u(l2))+8)) = T
			*I(p.Add(a, v(u(l2))+4)) = a2
			a3 = X + O
			if u(a3) < u(d) {
				O = a3
				continue
			}
			break
			break
		}
	}
	return
}
func Fn25036(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, q, g, r, s, t, c, h, w, x, y, k, l, z, A i
	var C, n, f, e, D, E i
	var F, G, H j
	o = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4))) = 0
	d = l0 + 12
	q = *I(p.Add(a, v(u(l0))+20))
	g = *I(p.Add(a, v(u(l0))+16))
	if u(q-g) < 56 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+16)) = g + 56
	c = g
b:
	if c != 0 {
		goto c
	}
	h = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4))) = h
	*I(p.Add(a, v(u(l0))+52)) = h
d:
	return base.B2i32(c == 0)
a:
	r = Fn52150(m, d, 56)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		c = r
		goto b
	}
	m.ExcPending = 0
	m.G0 = o
	Fn8954(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return 0
c:
	w = *I(p.Add(a, v(u(l0))+56))
	x = *I(p.Add(a, v(u(l0))+52))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	k = 0
	F = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = F
	G = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = G
	H = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = H
	l = *I(p.Add(a, v(u(d))+16))
	*I(p.Add(a, v(u(c))+16)) = l
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(z)
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = A
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = C
	n = 18399584
	*I(p.Add(a, v(u(d))+4)) = n
	*I(p.Add(a, v(u(d))+12)) = l
	*I(p.Add(a, v(u(d))+24)) = k
	*I(p.Add(a, u(d))) = k
	*I(p.Add(a, v(u(d))+8)) = n
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = f
	*I(p.Add(a, v(u(c))+48)) = y
	*I(p.Add(a, v(u(c))+44)) = x
	*I(p.Add(a, v(u(c))+40)) = w
	*I(p.Add(a, v(u(l0))+68)) = f
	*I(p.Add(a, v(u(l0))+52)) = f
	e = *I(p.Add(a, v(u(l0))+8))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 660, 4)))
	if D == f {
		goto f
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 664, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 52, 4))) = c
	*I(p.Add(a, v(u(e))+664)) = c
g:
	*I(p.Add(a, v(u(l0))+56)) = 0
	goto d
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 664, 4))) = c
	*I(p.Add(a, v(u(e))+660)) = c
	goto g
}
func Fn25121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, e, j, w, x, k, y, z, l, A, n, C, f, o, D, E i
	var g, h, d, q, r, F, G, s, H, J, t i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1072, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if c|e == 0 {
		j = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(j)
		return j
	}
	if c == 0 {
		goto b
	}
	if e != 0 {
		goto c
	}
b:
	w = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(w)
	f = c
d:
	if f != 0 {
		goto e
	}
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = o
	s = o
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = s
	H = Fn25120(m, l0, l1, l3)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	t = H
g:
	return t
c:
	x = 0
	k = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 112, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 32, 4)))
	l = m.T0[z].(func(*base.Module, i, i, i) i)(m, k, c, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(base.B2i32(l != n))
	if l == n {
		t = x
		goto g
	}
	C = *I(p.Add(a, v(u(l0))+1072))
	f = C
	goto d
a:
	return 0
e:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	E = *I(p.Add(a, u(l2)))
	g = D + -1
	h = f
	d = E
h:
	if g == 0 {
		goto i
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(q)
	r = 1
	if q != 0 {
		g = g + -1
		h = h + r
		d = d + r
		goto h
	}
j:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1076, 4)))
	s = G
	goto f
i:
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(F)
	goto j
}
func Fn25237(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, h, e, o, q, r, j, s, t, d, w, f, x, y, z i
	var c, A, C, D, k, E, g i
	l = m.G0
	if l1 == 0 {
		goto c
	}
	n = m.G1
	h = 1
	e = l1
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	j = Fn13873(m, o, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if j == 0 {
		g = h
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(n+380)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	f = *I(p.Add(a, v(u(d))+4))
	if u(w-f) < 8 {
		goto e
	}
	*I(p.Add(a, v(u(d))+4)) = f + 8
	c = f
f:
	if c == 0 {
		g = h
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = j
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4)))
	*I(p.Add(a, u(c))) = A
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 4)))
	if C != l0+228 {
		goto g
	}
	*I(p.Add(a, v(u(l0))+232)) = c
g:
	*I(p.Add(a, v(u(l0))+228)) = c
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 236, 4)))
	*I(p.Add(a, v(u(l0))+236)) = D + 1
	k = *I(p.Add(a, u(e)))
	if k != 0 {
		e = k
		goto d
	}
c:
	E = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 1))) = b(E)
	g = 0
b:
	return g
a:
	return 0
e:
	x = Fn52150(m, d, 8)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		c = x
		goto f
	}
	m.ExcPending = 0
	m.G0 = l
	Fn8954(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn25286(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, aE, aF, x, y, z, aG, g, A, aH, d, aI, aJ, C, D, E i
	var aK, h, F, aL, G, H, J, aM, j, K, aN, L, N, O, P, aO i
	var k, Q, aP, R, S, T, U, aQ, l, V, aR, e, aS, aT, W, X i
	var Y, aU, n, Z, aV, aa, ab, ac, aW, o, ad, aX, ae, af, ag, ah i
	var aY, q, ai, aZ, aj, ak, al, am, an, a0, r, ao, a1, f, a2, a3 i
	var ap, aq, ar, a4, s, as, a5, at, au, av, a6, t, aw, a7, ax, ay i
	var az, aA, a8, w, aB, a9, aC, aD i
	c = l0
e:
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	aF = aE&254 | l1
	*B(p.Add(a, v(u(c))+2)) = b(aF)
	x = i(*B(p.Add(a, u(c))))
	if x == 14 {
		goto f
	}
	switch x + -13 {
	case 0:
		goto g
	default:
	case 2:
		goto h
	}
b:
	return
h:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 8, 4)))
	if an == 0 {
		goto b
	}
	a0 = *I(p.Add(a, v(u(am))+4))
	r = a0
	ao = an << 2
i:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	f = a1
j:
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))))
	a3 = a2&254 | l1
	*B(p.Add(a, v(u(f))+2)) = b(a3)
	ap = i(*B(p.Add(a, u(f))))
	if ap == 14 {
		goto k
	}
	switch ap + -13 {
	case 0:
		goto l
	default:
	case 2:
		goto m
	}
a:
	aD = ao + -4
	if aD != 0 {
		r = r + 4
		ao = aD
		goto i
	}
	goto b
f:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4)))
	if U == 0 {
		goto n
	}
	aQ = *I(p.Add(a, v(u(T))+4))
	l = aQ
	V = U << 2
o:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	e = aR
p:
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	aT = aS&254 | l1
	*B(p.Add(a, v(u(e))+2)) = b(aT)
	W = i(*B(p.Add(a, u(e))))
	if W == 14 {
		goto q
	}
	switch W + -13 {
	case 0:
		goto r
	default:
	case 2:
		goto s
	}
c:
	ak = V + -4
	if ak != 0 {
		l = l + 4
		V = ak
		goto o
	}
n:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	if al != 0 {
		c = al
		goto e
	}
	goto b
g:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	if z == 0 {
		goto b
	}
	aG = *I(p.Add(a, v(u(y))+4))
	g = aG
	A = z << 2
t:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	d = aH
u:
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	aJ = aI&254 | l1
	*B(p.Add(a, v(u(d))+2)) = b(aJ)
	C = i(*B(p.Add(a, u(d))))
	if C == 14 {
		goto v
	}
	switch C + -13 {
	case 0:
		goto w
	default:
	case 2:
		goto x
	}
d:
	S = A + -4
	if S != 0 {
		g = g + 4
		A = S
		goto t
	}
	goto b
x:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 100, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	if P == 0 {
		goto d
	}
	aO = *I(p.Add(a, v(u(O))+4))
	k = aO
	Q = P << 2
y:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	Fn25286(m, aP, l1)
	a = m.M
	R = Q + -4
	if R != 0 {
		k = k + 4
		Q = R
		goto y
	}
	goto d
v:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 100, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	if J == 0 {
		goto z
	}
	aM = *I(p.Add(a, v(u(H))+4))
	j = aM
	K = J << 2
A:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	Fn25286(m, aN, l1)
	a = m.M
	L = K + -4
	if L != 0 {
		j = j + 4
		K = L
		goto A
	}
z:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 4)))
	if N != 0 {
		d = N
		goto u
	}
	goto d
w:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4)))
	if E == 0 {
		goto d
	}
	aK = *I(p.Add(a, v(u(D))+4))
	h = aK
	F = E << 2
B:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn25286(m, aL, l1)
	a = m.M
	G = F + -4
	if G != 0 {
		h = h + 4
		F = G
		goto B
	}
	goto d
s:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 100, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4)))
	if ah == 0 {
		goto c
	}
	aY = *I(p.Add(a, v(u(ag))+4))
	q = aY
	ai = ah << 2
C:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	Fn25286(m, aZ, l1)
	a = m.M
	aj = ai + -4
	if aj != 0 {
		q = q + 4
		ai = aj
		goto C
	}
	goto c
q:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 100, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4)))
	if ac == 0 {
		goto D
	}
	aW = *I(p.Add(a, v(u(ab))+4))
	o = aW
	ad = ac << 2
E:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Fn25286(m, aX, l1)
	a = m.M
	ae = ad + -4
	if ae != 0 {
		o = o + 4
		ad = ae
		goto E
	}
D:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 4)))
	if af != 0 {
		e = af
		goto p
	}
	goto c
r:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4)))
	if Y == 0 {
		goto c
	}
	aU = *I(p.Add(a, v(u(X))+4))
	n = aU
	Z = Y << 2
F:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	Fn25286(m, aV, l1)
	a = m.M
	aa = Z + -4
	if aa != 0 {
		n = n + 4
		Z = aa
		goto F
	}
	goto c
m:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 100, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 8, 4)))
	if aA == 0 {
		goto a
	}
	a8 = *I(p.Add(a, v(u(az))+4))
	w = a8
	aB = aA << 2
G:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	Fn25286(m, a9, l1)
	a = m.M
	aC = aB + -4
	if aC != 0 {
		w = w + 4
		aB = aC
		goto G
	}
	goto a
k:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 100, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 8, 4)))
	if av == 0 {
		goto H
	}
	a6 = *I(p.Add(a, v(u(au))+4))
	t = a6
	aw = av << 2
I:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	Fn25286(m, a7, l1)
	a = m.M
	ax = aw + -4
	if ax != 0 {
		t = t + 4
		aw = ax
		goto I
	}
H:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 4)))
	if ay != 0 {
		f = ay
		goto j
	}
	goto a
l:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 8, 4)))
	if ar == 0 {
		goto a
	}
	a4 = *I(p.Add(a, v(u(aq))+4))
	s = a4
	as = ar << 2
J:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	Fn25286(m, a5, l1)
	a = m.M
	at = as + -4
	if at != 0 {
		s = s + 4
		as = at
		goto J
	}
	goto a
	goto a
}
func Fn25548(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, f, b, e, g, c, h, j, k, l, n, o, q, r i
	_, _ = n, q
	d = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d
	*I(p.Add(a, v(u(b))+8)) = e
	if e == d {
		goto b
	}
	Fn13779(m, b+8)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
c:
	c = *I(p.Add(a, v(u(b))+8))
	if c == 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	k = m.T0[j].(func(*base.Module, i) i)(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn25549(m, k, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn13780(m, b+8)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto c
b:
	m.G0 = b + 16
	return 0
a:
	return 0
}
func Fn25549(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, h, j, e, k, l, f, b, n, o, q, r, s, g i
	_ = h
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 528, 4)))
	if d == 0 {
		goto d
	}
	c = d
e:
	h = Fn25548(m, c, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if e != 0 {
		c = e
		goto e
	}
d:
	k = Fn25550(m, l0, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto c
	}
	f = *I(p.Add(a, v(u(l0))+344))
	if f == 0 {
		goto f
	}
	b = f
g:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
	if n != 0 {
		goto b
	}
	o = *I(p.Add(a, v(u(b))+120))
	if o != 0 {
		goto b
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1070, 1))))
	if q&1 != 0 {
		goto b
	}
	r = Fn28130(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto c
	}
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 212, 4)))
	if g != 0 {
		b = g
		goto g
	}
f:
	return 0
a:
	return 0
c:
	return 1
}
func Fn25567(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var f, b, g, h, k, l, n, d, o, q, c i
	var e j
	f = m.G0
	b = f - 64
	m.G0 = b
	e = 16777217
	if l2&e != e {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 786194
	*I(p.Add(a, u(b))) = 879692
	Fn52178(m, 1221, 0, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	c = 1
c:
	m.G0 = b + 64
	return c
f:
	if l2&17179869184 == 0 {
		goto d
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 68, 4)))
	if l0 == h {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = 749166
	Fn52178(m, 1234, 0, b+48)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto a
	}
b:
	return 0
d:
	if l2&131072 == 0 {
		goto e
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 68, 4)))
	if l0 == l {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = 779947
	Fn52178(m, 1234, 0, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	goto a
e:
	d = 0
	if l2&32 == 0 {
		c = d
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 68, 4)))
	if l0 == o {
		c = d
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 790470
	Fn52178(m, 1234, 0, b+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn26015(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, r, f, g, h, s, t, w, e, x, b, k, y, z, l, A i
	var B, C, D, n, o, q i
	var E, F, c, G, H, K, L j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d != r {
		e = d
		goto a
	}
	f = d << 1
	g = 20
	if u(g) < u(f) {
		goto b
	}
	h = g
c:
	s = Fn25993(m, l0, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	if s != 0 {
		goto e
	}
	w = *I(p.Add(a, v(u(l0))+8))
	e = w
a:
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	x = *I(p.Add(a, v(u(l0))+4))
	b = x + e<<6
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = E
	k = l1 + 8
	F = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = F
	c = 0
	*J(p.Add(a, u(k))) = c
	*J(p.Add(a, u(l1))) = c
	y = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(l1))) = y
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = z
	l = l1 + 24
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, v(u(b))+24)) = A
	B = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(b))+20)) = B
	C = *I(p.Add(a, v(u(l1))+16))
	*I(p.Add(a, v(u(b))+16)) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = c
	*J(p.Add(a, v(u(l1))+16)) = c
	D = *I(p.Add(a, v(u(b))+16))
	*I(p.Add(a, v(u(l1))+16)) = D
	n = 56
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l1+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+n)), 0, 8))) = G
	o = 48
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l1+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+o)), 0, 8))) = H
	q = 40
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l1+q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+q)), 0, 8))) = K
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = L
e:
	return
b:
	h = f
	goto c
d:
	return
}
func Fn26192(m *base.Module, l0 int32) {
	a := m.M
	var h, j, c, k, l, n, o, q, r, d, s, t, w, x, e, b i
	var y, z, f, A, C, g, D i
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 8))) = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 244, 4)))
	switch h + -1 {
	case 0, 2:
		goto e
	default:
	}
f:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 4)))
	if q != 1 {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+68))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 168, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	e = w + -1
	if 8 < u(e) {
		goto a
	}
	if i(base.Ui32(i(391))>>(uint(e&65535)%32))&1 == 0 {
		goto a
	}
	b = 14921
d:
	*I(p.Add(a, v(u(l0))+172)) = b
a:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 276, 4)))
	if y != 1 {
		goto c
	}
	z = *I(p.Add(a, v(u(l0))+72))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 168, 4)))
	g = m.T0[C].(func(*base.Module, i) i)(m, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if 8 < u(g) {
		goto c
	}
	if i(1)<<(uint(g)%32)&270 == 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+176)) = 14921
c:
	return
e:
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 308, 1))))
	if j != 0 {
		b = 14919
		goto d
	}
	c = *I(p.Add(a, v(u(l0))+120))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 120, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		goto f
	}
	b = 14920
	goto d
b:
	return
}
func Fn26564(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, g, h, c, r, s, k, t, d, l, w, x, e, y, z i
	var A, C, D, f, E, F, n, o i
	var G, H, K j
	_ = A
	q = m.G0
	b = q - 16
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if g == h {
		goto c
	}
	c = g
d:
	r = *I(p.Add(a, u(l1)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	k = 2
	t = *I(p.Add(a, base.MemoryEA(m, v(u(r+s<<(uint(k)%32)+i(u(c)>>6)&67108860)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(t+c&255<<(uint(k)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 520, 4)))
	if l != 0 {
		goto e
	}
	w = *I(p.Add(a, v(u(d))+56))
	if w == 0 {
		goto a
	}
	n = d + 48
f:
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 8)))
	K = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(a, v(u(l0))+248)) = H | K
a:
	o = c + 1
	if h != o {
		c = o
		goto d
	}
c:
	m.G0 = b + 16
	return
e:
	Fn26564(m, l0, l)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	e = *I(p.Add(a, v(u(b))+12))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 60, 1))))
	if y != 1 {
		f = e
		goto g
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 520, 4)))
	G = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 32, 8)))
	*J(p.Add(a, v(u(e))+64)) = G
	A = Fn25685(m, l0+96, b+12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	D = *I(p.Add(a, v(u(b))+12))
	f = D
g:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 4)))
	if E == 0 {
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 520, 4)))
	n = F + 32
	goto f
b:
	return
}
func Fn26944(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, r, s, t, f, c, w, g, x, y, h, z, A, C, D i
	var E, e, l, n, o, F, d i
	var G j
	_, _, _ = y, C, F
	q = m.G0
	b = q - 16
	m.G0 = b
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(3300), 4)))))
	if r == 0 {
		goto b
	}
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(3300), 4)))))
	if s == 2 {
		d = 82731
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4500, 4)))
	if t != 0 {
		goto c
	}
	f = 9359917
d:
	d = f
a:
	m.G0 = b + 16
	return d
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 2798
	*I(p.Add(a, v(u(b))+8)) = 503812
	c = l1 + 4408
	*I(p.Add(a, v(u(b))+4)) = c
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+i(k[11]))), 0, 1))))
	if w&15 != 0 {
		goto e
	}
	g = 0
	x = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(g), base.Ui32(i(10))))
	if x == g {
		goto f
	}
e:
	y = Fn9547(m, c, 0)
	a = m.M
f:
	h = Fn24074(m, l1, l0+1336)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto g
	}
	if h != 0 {
		n = h
		o = c
		goto h
	}
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(4440), 4)))))
	if E != 0 {
		goto i
	}
	e = 0
j:
	l = *I(p.Add(a, v(u(b))+4))
	if l == 0 {
		d = e
		goto a
	}
	n = e
	o = l
h:
	F = Fn9550(m, o)
	a = m.M
	d = n
	goto a
c:
	f = 82818
	goto d
g:
	A = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	C = Fn12971(m, b+4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto k
	}
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
k:
	return 0
i:
	e = 446545
	goto j
}
func Fn27015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var h, k, d, l, e, f, n, c, o, q, r, s, t, w, x, y i
	var z, A, g, C i
	var D j
	_, _, _, _ = o, r, t, x
	h = l4
	k = l5
	d = 0
	l = m.G0
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(18379848), 4)))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 1))) = b(d)
	*I(p.Add(a, v(u(l0))+24)) = d
	*I(p.Add(a, v(u(l0))+20)) = 15060140
	*J(p.Add(a, v(u(l0))+12)) = 0
	*B(p.Add(a, v(u(l0))+9)) = b(k)
	*B(p.Add(a, v(u(l0))+8)) = b(h)
	*I(p.Add(a, v(u(l0))+4)) = l1
	f = 1
	*B(p.Add(a, u(l0))) = b(base.B2i32(e != f))
	if e == f {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(l0))+20)) = n
	c = l0 + 12
	o = Fn28764(m, c, 1531626, 5)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if l2 == 0 {
		goto c
	}
	r = Fn28764(m, c, 1529224, 10)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	t = Fn28764(m, c, 1534967, 6)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if l3 == 0 {
		goto b
	}
	x = Fn28764(m, c, 1529865, 10)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	return l0
a:
	z = i(m.ExcTag)
	D = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = l
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 1))))
	if A != 1 {
		goto d
	}
	g = 0
	*I(p.Add(a, v(u(l0))+24)) = g
	*B(p.Add(a, v(u(l0))+28)) = b(g)
	C = *I(p.Add(a, v(u(l0))+12))
	Fn9058(m, C)
	a = m.M
	*J(p.Add(a, v(u(l0))+12)) = 0
d:
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(D)
		m.ExcPending = 1
	}
	return 0
}
func Fn27136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, x, d, y, e, f, c, z, g, b, A, B, h, C, D, E i
	var F, G, l, H, K, n, L, N, O, P, o, Q, R, q, T, U i
	var r, V, W, s, t i
	var X j
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 324, 4)))
	d = m.T0[x].(func(*base.Module, i) i)(m, l4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if e == f {
		goto b
	}
	c = e
c:
	z = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 17710968, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	B = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if B < z {
		goto d
	}
	h = b
e:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 112, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 32, 4)))
	E = m.T0[D].(func(*base.Module, i, i, i) i)(m, g, h, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto f
	}
	G = 0
	l = *I(p.Add(a, k[12]))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
	if K < G {
		goto g
	}
	n = b + 12
h:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 112, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 32, 4)))
	O = m.T0[N].(func(*base.Module, i, i, i) i)(m, l, n, l2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto i
	}
f:
	o = 1
	X = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1440, 8)))
	Q = *I(p.Add(a, u(b)))
	R = i(*S(p.Add(a, v(u(b))+11)))
	if R < 0 {
		goto j
	}
	q = b
k:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
	if U < 0 {
		goto l
	}
	r = b + 12
m:
	V = Fn27083(m, l0, o, base.B2i32(X&67108864 == 0), q, r, l1, l2, l3, l5, l6, l4)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		t = o
		goto n
	}
i:
	s = c + 4
	if s != f {
		c = s
		goto c
	}
b:
	t = 0
n:
	return t
a:
	return 0
d:
	h = A
	goto e
g:
	n = H
	goto h
j:
	q = Q
	goto k
l:
	r = T
	goto m
}
func Fn27783(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, e, c, h, f, k, l, n, o, q, r, s, t, w, x i
	var y, z, A, B, d i
	var C j
	g = m.G0
	b = g - 32
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	if e != 0 {
		goto c
	}
	d = 1
a:
	m.G0 = b + 32
	return d
c:
	c = Fn9646(m, b+20, e)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
	f = Fn28726(m, c, b+8, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if -1 < w {
		goto e
	}
	x = *I(p.Add(a, v(u(b))+8))
	y = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, x, y&2147483647)
	a = m.M
e:
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < z {
		d = f
		goto a
	}
	A = *I(p.Add(a, u(c)))
	B = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, A, B&2147483647)
	a = m.M
	d = f
	goto a
b:
	return 0
d:
	l = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if -1 < n {
		goto f
	}
	o = *I(p.Add(a, v(u(b))+8))
	q = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, o, q&2147483647)
	a = m.M
f:
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < r {
		goto g
	}
	s = *I(p.Add(a, u(c)))
	t = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, s, t&2147483647)
	a = m.M
g:
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	goto b
}
func Fn28009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var x u
	a := m.M
	var y, z, A, C, D, E, F, e, G, g, H, K, c, L, N, O i
	var P, n, Q, R, S, o, f, d, T, q, h, r, l, V, W, s i
	var X, Y, t, Z, aa, w i
	var ab, ac j
	_, _, _, _ = O, R, W, aa
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 6544, 4)))
	switch y + 2 {
	case 0:
		goto d
	case 1:
		w = 0
		goto b
	case 2:
		goto e
	default:
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	g = *I(p.Add(a, v(u(e))+4))
	if u(G-g) < 96 {
		goto f
	}
	*I(p.Add(a, v(u(e))+4)) = g + 96
	c = g
g:
	if c == 0 {
		goto h
	}
	if l2 == l1 {
		goto i
	}
	L = 0
	N = *I(p.Add(a, base.MemoryEA(m, 0, 17818740, 4)))
	O = Fn9559(m, N+4, L)
	a = m.M
	P = Fn65738(m, l2+6560, c, 1028868)
	a = m.M
	n = c + P
	Q = 58
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(Q)
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(l1+i(k[13]))), 8, 8)))
	R = Fn65654(m, ab, n+1, 10)
	a = m.M
	S = 0
	o = *I(p.Add(a, k[14]))
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(S)
	f = o + 4
j:
	x++
	if x&16383 == 0 {
		base.SpinRelax()
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	q = 0
	h = d & 2147483647
	if h == 1 {
		goto k
	}
	r = d + -1
l:
	if h == 2147483647 {
		goto m
	}
	l = r
n:
	V = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), base.Ui32(d), base.Ui32(l)))
	if d != V {
		goto j
	}
	if l != 0 {
		goto c
	}
	if T != 0 {
		goto o
	}
	if -1 < d {
		goto c
	}
o:
	W = Fn9368(m, f, h)
	a = m.M
c:
	return c
b:
	return w
d:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	E = Fn52155(m, D, 791116, 9)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return E
e:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	A = Fn52155(m, z, 9359917, 0)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		return A
	}
a:
	return 0
f:
	H = Fn52150(m, e, 96)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = H
	goto g
i:
	Y = Fn65738(m, l2+6560, c, 1028868)
	a = m.M
	t = c + Y
	Z = 58
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(Z)
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(l1+i(k[13]))), 8, 8)))
	aa = Fn65654(m, ac, t+1, 10)
	a = m.M
	w = c
	goto b
h:
	s = 0
	Fn52178(m, 1041, s, s)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	return 0
k:
	r = q
	goto l
m:
	l = q
	goto n
}
func Fn28190(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, g, ab, D, E, ac, ad, l, n, ae, af, o, ag, F, ah, ai i
	var G, aj, K, L, q, ak, N, O, al, am, r, s, an, ao, t, ap i
	var P, aq, ar, Q, as, R, S, w, at, au, T, x, U, av, aw, y i
	var z, e, V, A, ax, W, ay, X, Y, az, aA, Z, aB, C, aC, aD i
	var aa, aE, aF, aG, aH, aI, aJ, f i
	var d, aK, aL, aM j
	_ = aH
	c = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 2))) = h(c)
	d = 0
	*J(p.Add(a, u(l0))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4))) = c
	g = 1
	*B(p.Add(a, v(u(l0))+40)) = b(g)
	*B(p.Add(a, v(u(l0))+30)) = b(g)
	*I(p.Add(a, v(u(l0))+60)) = c
	*I(p.Add(a, v(u(l0))+52)) = c
	*I(p.Add(a, v(u(l0))+44)) = c
	*J(p.Add(a, v(u(l0))+32)) = d
	*B(p.Add(a, v(u(l0))+64)) = b(c)
	*B(p.Add(a, v(u(l0))+56)) = b(c)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+23)), 0, 4))) = c
	aK = *J(p.Add(a, base.MemoryEA(m, 0, 9912664, 8)))
	*J(p.Add(a, v(u(l0))+72)) = aK
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+88)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+96)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 8))) = d
	*I(p.Add(a, v(u(l0))+112)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+124)), 0, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4))) = c
	*I(p.Add(a, v(u(l0))+128)) = 14814388
	*I(p.Add(a, v(u(l0))+132)) = l0 + 128
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 1))) = b(c)
	ab = 0
	D = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if E == ab {
		goto a
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 36, 4)))
	ad = *I(p.Add(a, u(l2)))
	l = E
	n = ad
f:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac+1+ae)), 0, 1))))
	if af&8 != 0 {
		goto g
	}
	o = l
h:
	ag = *I(p.Add(a, v(u(D))+36))
	F = *I(p.Add(a, u(l2)))
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(F+o+-1)), 0, 1))))
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag+ah)), 1, 1))))
	if ai&8 == 0 {
		goto a
	}
	G = o + -1
	*I(p.Add(a, v(u(l2))+4)) = G
	aj = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(F+G)), 0, 1))) = b(aj)
	K = *I(p.Add(a, v(u(l2))+4))
	if K != 0 {
		o = K
		goto h
	}
a:
	if l3 != 0 {
		goto i
	}
	*I(p.Add(a, v(u(l0))+8)) = 1499037
	aL = *J(p.Add(a, u(l2)))
	*J(p.Add(a, u(l0))) = aL
	T = 1
	x = l0 + 8
j:
	*I(p.Add(a, v(u(l0))+12)) = T
	U = 0
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1756, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 52, 4)))
	y = 1468
	z = U
	e = -40
k:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[15]))), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[16]))), 0, 4)))
	if y < A {
		goto e
	}
	if V+A <= y {
		goto e
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 4, 4)))
	W = 2
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax+(y-A)<<(uint(W)%32)+z<<(uint(W)%32))), 0, 4)))
	Y = ay
l:
	az = 0
	aA = *I(p.Add(a, k[17]))
	Z = Fn26135(m, l0, Y, 32, aA, az)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	if Z != 0 {
		goto m
	}
	C = l0
n:
	if l3 == 0 {
		f = C
		goto c
	}
	if Z != 0 {
		f = C
		goto c
	}
	aC = Fn26156(m, x)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	if aC != 0 {
		f = 0
		goto c
	}
	aa = *I(p.Add(a, k[17]))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 108, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 48, 4)))
	aH = m.T0[aG].(func(*base.Module, i, i) i)(m, aa, aE)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	aJ = *I(p.Add(a, u(l3)))
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = aJ
	f = l0
c:
	return f
g:
	L = n + 1
	*I(p.Add(a, u(l2))) = L
	q = l + -1
	*I(p.Add(a, v(u(l2))+4)) = q
	if q != 0 {
		l = q
		n = L
		goto f
	}
	goto a
i:
	ak = 0
	N = *I(p.Add(a, k[17]))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	if O == ak {
		goto d
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 36, 4)))
	am = *I(p.Add(a, u(l3)))
	r = O
	s = am
o:
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(al+1+an)), 0, 1))))
	if ao&8 != 0 {
		goto p
	}
	t = r
q:
	ap = *I(p.Add(a, v(u(N))+36))
	P = *I(p.Add(a, u(l3)))
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(P+t+-1)), 0, 1))))
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap+aq)), 1, 1))))
	if ar&8 == 0 {
		goto d
	}
	Q = t + -1
	*I(p.Add(a, v(u(l3))+4)) = Q
	as = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(P+Q)), 0, 1))) = b(as)
	R = *I(p.Add(a, v(u(l3))+4))
	if R != 0 {
		t = R
		goto q
	}
d:
	aM = *J(p.Add(a, u(l2)))
	*J(p.Add(a, u(l0))) = aM
	at = *I(p.Add(a, u(l3)))
	*I(p.Add(a, v(u(l0))+8)) = at
	au = *I(p.Add(a, v(u(l3))+4))
	T = au
	x = l0 + 8
	goto j
p:
	S = s + 1
	*I(p.Add(a, u(l3))) = S
	w = r + -1
	*I(p.Add(a, v(u(l3))+4)) = w
	if w != 0 {
		r = w
		s = S
		goto o
	}
	goto d
r:
	Y = 433701
	goto l
e:
	X = e + 4
	if X != 0 {
		z = V + z
		e = X
		goto k
	}
	goto r
b:
	return 0
m:
	C = U
	goto n
}
func Fn28308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, h, e, q, n, j, r, s, f, t, k, l, w, x, c, d i
	var y, z, g, A i
	o = m.G0
	h = o - 16
	m.G0 = h
	e = l3 + -1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 88, 4)))
	n = q * l1
	if u(e) < u(n) {
		goto b
	}
	j = n
c:
	r = m.G1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+380)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	k = *I(p.Add(a, v(u(f))+4))
	l = j&-8 + 8
	if u(t-k) < u(l) {
		goto d
	}
	*I(p.Add(a, v(u(f))+4)) = k + l
	c = k
e:
	if c == 0 {
		goto f
	}
	if l2 == 15060140 {
		goto g
	}
	if l4 != 15060140 {
		goto h
	}
g:
	if u(e) < u(l1) {
		goto i
	}
	d = l1
j:
	if d == 0 {
		g = d
		goto a
	}
	base.MemoryCopy(m, c, l0, d)
	g = d
a:
	A = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+g)), 0, 1))) = b(A)
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = g
f:
	m.G0 = h + 16
	return c
b:
	j = e
	goto c
d:
	w = Fn52150(m, f, l)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		c = w
		goto e
	}
k:
	return 0
h:
	y = Fn65624(m, c, j, l4, l0, l1, l2, h+12)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto k
	}
	g = y
	goto a
i:
	d = e
	goto j
}
func Fn28801(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, l, t, w, x, y, z, g, n, b, o, J, K, c, d i
	var q, r, s, A, C, D, E, F, h, j, k, G i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if e == 0 {
		return 0
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 21, 1))))
	if f != 0 {
		goto e
	}
	l = 2
f:
	t = l << 1
	if f != 0 {
		goto g
	}
	w = 7
h:
	if f != 0 {
		goto i
	}
	x = 4
j:
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, v(u(l0))+12))
	g = 0
	n = e
k:
	b = i(u(n+g) >> 1)
	o = y + t + b*x
	if f == 0 {
		goto l
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	c = J
m:
	if u(c) < u(t+w*e) {
		goto a
	}
	if u(z) < u(c) {
		goto a
	}
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(o+l)), 0, 2))))
	if u(z-c) < u(d) {
		goto a
	}
	if u(d) < u(l2) {
		goto b
	}
	if u(d) <= u(l2) {
		goto n
	}
	j = g
	k = b
c:
	if u(j) < u(k) {
		g = j
		n = k
		goto k
	}
a:
	G = e
o:
	return G
e:
	l = 4
	goto f
g:
	w = 11
	goto h
i:
	x = 6
	goto j
l:
	K = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))))
	c = K
	goto m
b:
	j = b + 1
	k = n
	goto c
n:
	q = 0
	if d == q {
		h = q
		goto d
	}
	r = l1
	s = y + c
	A = d
p:
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if C != D {
		goto q
	}
	E = 1
	F = A + -1
	if F != 0 {
		r = r + E
		s = s + E
		A = F
		goto p
	}
	h = q
d:
	if 1 <= h {
		goto b
	}
	if -1 < h {
		G = b
		goto o
	}
	j = g
	k = b
	goto c
q:
	h = C - D
	goto d
}
func Fn28915(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var aD, c, aa, aE, ab, ac, aF, ad, aG, aH, w, aI, aJ, H, x, ae i
	var af, K, L, y, aK, N, ag, ah, ai, aj, l, O, aL, z, aM, aN i
	var aO, ak, al, am, n, o, an, ao, P, aP, f, aQ, A, d, Q, R i
	var aR, g, aS, C, S, e, T, h, ap, aT, V, k, aq, aU, D, W i
	var aV, ar, as, q, at, r, au, E, F, G, s, aW, av, aw, aX, X i
	var ax, aY, ay, az, aA, aB, t i
	var Y, aZ, Z, aC, a0 j
	aD = m.G0
	c = aD - 64
	m.G0 = c
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	aE = *I(p.Add(a, u(l0)))
	ab = 8
	ac = 9
	aF = base.I32_div_s(aE+ab, ac)
	ad = 2
	aG = *I(p.Add(a, v(u(l0))+4))
	aH = base.I32_div_s(aG+ab, ac)
	w = aa
g:
	if u(aa+aF<<(uint(ad)%32)+aH<<(uint(ad)%32)) <= u(w) {
		goto h
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if aI == 0 {
		w = w + 4
		goto g
	}
	aJ = i(*B(p.Add(a, v(u(l0))+12)))
	if aJ == 0 {
		goto i
	}
	t = -1
a:
	m.G0 = c + 64
	return t
h:
	if l1 != 0 {
		goto j
	}
	aB = 0
k:
	t = aB
	goto a
i:
	if base.B2i32(l1 == 0) != 0 {
		t = 1
		goto a
	}
	H = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = H
	*I(p.Add(a, v(u(c))+16)) = 9
	*B(p.Add(a, v(u(c))+20)) = b(H)
	*J(p.Add(a, v(u(c))+8)) = 1
	*I(p.Add(a, v(u(c))+24)) = c + 28
	x = c + 8
	if base.B2i32(l1 == 0) == H {
		goto l
	}
	K = 1
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = 0
	L = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	if K < L {
		goto n
	}
	y = L
o:
	*I(p.Add(a, u(x))) = y * 9
	if L == 0 {
		goto p
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4)))
	Z = l1
	N = y<<2 + aK + -4
	ag = y
q:
	aC = base.I64_div_u_s(Z, j(1000000000))
	a0 = aC*3294967296 + Z
	*U(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = u(a0)
	ah = ag + -1
	if ah != 0 {
		Z = aC
		N = N + -4
		ag = ah
		goto q
	}
p:
	ai = i(*B(p.Add(a, v(u(l0))+12)))
	aj = i(*B(p.Add(a, v(u(c))+20)))
	if ai != aj {
		goto r
	}
	l = 8
	O = c + l
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	z = 9
	aM = base.I32_div_s(aL+l, z)
	aN = *I(p.Add(a, v(u(l0))+4))
	aO = base.I32_div_s(aN+l, z)
	ak = *I(p.Add(a, u(O)))
	al = base.I32_div_s(ak+l, z)
	am = 2
	n = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 4)))
	o = *I(p.Add(a, v(u(l0))+16))
	an = *I(p.Add(a, u(l0)))
	ao = base.I32_div_s(an+l, z)
	P = o + ao<<(uint(am)%32)
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if aP != 0 {
		d = o
		Q = ao
		goto s
	}
	if an < 1 {
		A = o
		goto c
	}
	f = o + 4
t:
	if u(P) <= u(f) {
		A = f
		goto c
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if aQ == 0 {
		f = f + 4
		goto t
	}
	A = f
c:
	d = A
	Q = (P - A) >> 2
s:
	R = n + al<<(uint(am)%32)
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if aR != 0 {
		S = al
		e = n
		goto u
	}
	if ak < 1 {
		C = n
		goto d
	}
	g = n + 4
v:
	if u(R) <= u(g) {
		C = g
		goto d
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if aS == 0 {
		g = g + 4
		goto v
	}
	C = g
d:
	S = (R - C) >> 2
	e = C
u:
	if S <= Q {
		goto w
	}
	X = 1
e:
	ax = X
x:
	aY = i(*B(p.Add(a, v(u(l0))+12)))
	if aY == ax {
		goto y
	}
	ay = -1
z:
	az = ay
A:
	t = az
	goto a
l:
	ae = 0
	Y = l1
B:
	af = ae + 1
	aZ = base.I64_div_u_s(Y, j(1000000000))
	if 999999999 < v(Y) {
		ae = af
		Y = aZ
		goto B
	}
	K = af
	goto m
n:
	y = K
	goto o
r:
	if u(aj) < u(ai) {
		goto C
	}
	aA = 1
D:
	t = aA
	goto a
w:
	if S != Q {
		goto f
	}
	T = aO<<2 + -4
E:
	h = P + T
	ap = base.B2i32(u(h) < u(d))
	if u(h) < u(d) {
		goto F
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if aT == 0 {
		T = T + -4
		goto E
	}
F:
	V = aM<<2 + -4
G:
	k = R + V
	aq = base.B2i32(u(k) < u(e))
	if u(k) < u(e) {
		goto H
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if aU == 0 {
		V = V + -4
		goto G
	}
H:
	if u(d) <= u(h) {
		goto I
	}
	E = d
	F = e
	G = ap
	s = aq
b:
	if G != 0 {
		goto J
	}
	if s != 0 {
		goto f
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	av = E
	aw = aW
K:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	X = base.B2i32(aX < aw)
	goto e
f:
	ax = 0
	goto x
J:
	if s != 0 {
		goto L
	}
	X = 1
	goto e
I:
	if u(k) < u(e) {
		E = d
		F = e
		G = ap
		s = aq
		goto b
	}
	D = d
	W = e
M:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	if aV != ar {
		av = D
		aw = ar
		goto K
	}
	as = 4
	q = W + as
	at = base.B2i32(u(k) < u(q))
	r = D + as
	au = base.B2i32(u(h) < u(r))
	if u(h) < u(r) {
		E = r
		F = q
		G = au
		s = at
		goto b
	}
	if u(q) <= u(k) {
		D = r
		W = q
		goto M
	}
	E = r
	F = q
	G = au
	s = at
	goto b
L:
	az = 0
	goto A
y:
	ay = 1
	goto z
C:
	aA = -1
	goto D
j:
	aB = -1
	goto k
}
func Fn29317(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, j, k, c, e, f, y, z, l, A, n, o, g, C, D, E i
	var F, q, r, G, s, h, H, J, t, w, K, L, x, N i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	j = 6
	if d&j == j {
		goto a
	}
	k = 0
	c = l1
	e = k
	f = k
c:
	if c == l2 {
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch y + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
a:
	return
d:
	if e&1 == 0 {
		h = d
		goto g
	}
	g = *I(p.Add(a, v(u(l0))+12))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if 247 < u((C+-58)&255) {
		q = g
		r = d
		goto h
	}
	D = 50
	*B(p.Add(a, u(g))) = b(D)
	E = *I(p.Add(a, v(u(l0))+12))
	F = *I(p.Add(a, v(u(l0))+20))
	q = E
	r = F
h:
	G = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 9, 1))) = b(G)
	s = r | 5
	*I(p.Add(a, v(u(l0))+20)) = s
	h = s
g:
	if f&1 == 0 {
		w = h
		goto i
	}
	H = *I(p.Add(a, v(u(l0))+12))
	J = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(H)), 9, 1))) = b(J)
	t = h | 2
	*I(p.Add(a, v(u(l0))+20)) = t
	w = t
i:
	if w == 7 {
		x = 1
		goto j
	}
	K = *I(p.Add(a, v(u(l0))+12))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 9, 1))))
	x = L
j:
	N = x & 1
	*B(p.Add(a, v(u(l0))+8)) = b(N)
	goto a
b:
	c = c + 144
	e = n
	f = o
	goto c
e:
	l = 1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if A != l {
		goto a
	}
	n = e
	o = l
	goto b
f:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if z == 2 {
		n = 1
		o = f
		goto b
	}
	goto a
	goto a
}
func Fn29318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, n, c, e, o, q, r, h, s, f, j, t, w, x, y, z i
	var d, A, C, D, k, E, F, G, H, l, J i
	if l2 < l3 {
		goto b
	}
	g = l2
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	c = l2
	e = l2 * 24
d:
	if g == c {
		goto e
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if o == 7 {
		goto a
	}
	q = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	h = r + n*44
	if -1 < c {
		goto f
	}
	f = h + 4
g:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if j == t {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+4))
	x = *I(p.Add(a, v(u(l0))+16))
	y = Fn30373(m, j, w, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto h
	}
	d = *I(p.Add(a, v(u(l0))+12))
	if y < 1 {
		goto i
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if 247 < u((A+-58)&255) {
		k = d
		goto j
	}
	C = 50
	*B(p.Add(a, u(d))) = b(C)
	D = *I(p.Add(a, v(u(l0))+12))
	k = D
j:
	E = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 9, 1))) = b(E)
	F = *I(p.Add(a, v(u(l0))+20))
	l = F | 5
k:
	J = 1
	*B(p.Add(a, v(u(l0))+8)) = b(J)
	*I(p.Add(a, v(u(l0))+20)) = l
a:
	c = c + 1
	e = e + 24
	goto d
b:
	g = l3
	goto c
e:
	return
f:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 4)))
	f = s + e
	goto g
h:
	return
i:
	G = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 9, 1))) = b(G)
	H = *I(p.Add(a, v(u(l0))+20))
	l = H | 2
	goto k
}
func Fn29323(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, j, k, c, e, f, y, z, l, A, n, o, g, C, D, E i
	var F, q, r, G, s, h, H, J, t, w, K, L, x, N i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	j = 6
	if d&j == j {
		goto a
	}
	k = 0
	c = l1
	e = k
	f = k
c:
	if c == l2 {
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch y + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
a:
	return
d:
	if e&1 == 0 {
		h = d
		goto g
	}
	g = *I(p.Add(a, v(u(l0))+12))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if 247 < u((C+-58)&255) {
		q = g
		r = d
		goto h
	}
	D = 50
	*B(p.Add(a, u(g))) = b(D)
	E = *I(p.Add(a, v(u(l0))+12))
	F = *I(p.Add(a, v(u(l0))+20))
	q = E
	r = F
h:
	G = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 9, 1))) = b(G)
	s = r | 5
	*I(p.Add(a, v(u(l0))+20)) = s
	h = s
g:
	if f&1 == 0 {
		w = h
		goto i
	}
	H = *I(p.Add(a, v(u(l0))+12))
	J = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(H)), 9, 1))) = b(J)
	t = h | 2
	*I(p.Add(a, v(u(l0))+20)) = t
	w = t
i:
	if w == 7 {
		x = 1
		goto j
	}
	K = *I(p.Add(a, v(u(l0))+12))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 9, 1))))
	x = L
j:
	N = x & 1
	*B(p.Add(a, v(u(l0))+8)) = b(N)
	goto a
b:
	c = c + 144
	e = n
	f = o
	goto c
e:
	l = 1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if A != l {
		goto a
	}
	n = e
	o = l
	goto b
f:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if z == 2 {
		n = 1
		o = f
		goto b
	}
	goto a
	goto a
}
func Fn29324(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, n, c, e, o, q, r, h, s, f, j, t, w, x, y, z i
	var d, A, C, D, k, E, F, G, H, l, J i
	if l2 < l3 {
		goto b
	}
	g = l2
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	c = l2
	e = l2 * 24
d:
	if g == c {
		goto e
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if o == 7 {
		goto a
	}
	q = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	h = r + n*44
	if -1 < c {
		goto f
	}
	f = h + 4
g:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if j == t {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+4))
	x = *I(p.Add(a, v(u(l0))+16))
	y = Fn30373(m, j, w, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto h
	}
	d = *I(p.Add(a, v(u(l0))+12))
	if y < 1 {
		goto i
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if 247 < u((A+-58)&255) {
		k = d
		goto j
	}
	C = 50
	*B(p.Add(a, u(d))) = b(C)
	D = *I(p.Add(a, v(u(l0))+12))
	k = D
j:
	E = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 9, 1))) = b(E)
	F = *I(p.Add(a, v(u(l0))+20))
	l = F | 5
k:
	J = 1
	*B(p.Add(a, v(u(l0))+8)) = b(J)
	*I(p.Add(a, v(u(l0))+20)) = l
a:
	c = c + 1
	e = e + 24
	goto d
b:
	g = l3
	goto c
e:
	return
f:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 4)))
	f = s + e
	goto g
h:
	return
i:
	G = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 9, 1))) = b(G)
	H = *I(p.Add(a, v(u(l0))+20))
	l = H | 2
	goto k
}
func Fn29360(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, j, k, c, e, f, y, z, l, A, n, o, g, C, D, E i
	var F, q, r, G, s, h, H, J, t, w, K, L, x, N i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	j = 6
	if d&j == j {
		goto a
	}
	k = 0
	c = l1
	e = k
	f = k
c:
	if c == l2 {
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch y + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
a:
	return
d:
	if e&1 == 0 {
		h = d
		goto g
	}
	g = *I(p.Add(a, v(u(l0))+12))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if 247 < u((C+-58)&255) {
		q = g
		r = d
		goto h
	}
	D = 50
	*B(p.Add(a, u(g))) = b(D)
	E = *I(p.Add(a, v(u(l0))+12))
	F = *I(p.Add(a, v(u(l0))+20))
	q = E
	r = F
h:
	G = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 9, 1))) = b(G)
	s = r | 5
	*I(p.Add(a, v(u(l0))+20)) = s
	h = s
g:
	if f&1 == 0 {
		w = h
		goto i
	}
	H = *I(p.Add(a, v(u(l0))+12))
	J = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(H)), 9, 1))) = b(J)
	t = h | 2
	*I(p.Add(a, v(u(l0))+20)) = t
	w = t
i:
	if w == 7 {
		x = 1
		goto j
	}
	K = *I(p.Add(a, v(u(l0))+12))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 9, 1))))
	x = L
j:
	N = x & 1
	*B(p.Add(a, v(u(l0))+8)) = b(N)
	goto a
b:
	c = c + 144
	e = n
	f = o
	goto c
e:
	l = 1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if A != l {
		goto a
	}
	n = e
	o = l
	goto b
f:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if z == 2 {
		n = 1
		o = f
		goto b
	}
	goto a
	goto a
}
func Fn29364(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, j, k, c, e, f, y, z, l, A, n, o, g, C, D, E i
	var F, q, r, G, s, h, H, J, t, w, K, L, x, N i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	j = 6
	if d&j == j {
		goto a
	}
	k = 0
	c = l1
	e = k
	f = k
c:
	if c == l2 {
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch y + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
a:
	return
d:
	if e&1 == 0 {
		h = d
		goto g
	}
	g = *I(p.Add(a, v(u(l0))+12))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if 247 < u((C+-58)&255) {
		q = g
		r = d
		goto h
	}
	D = 50
	*B(p.Add(a, u(g))) = b(D)
	E = *I(p.Add(a, v(u(l0))+12))
	F = *I(p.Add(a, v(u(l0))+20))
	q = E
	r = F
h:
	G = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 9, 1))) = b(G)
	s = r | 5
	*I(p.Add(a, v(u(l0))+20)) = s
	h = s
g:
	if f&1 == 0 {
		w = h
		goto i
	}
	H = *I(p.Add(a, v(u(l0))+12))
	J = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(H)), 9, 1))) = b(J)
	t = h | 2
	*I(p.Add(a, v(u(l0))+20)) = t
	w = t
i:
	if w == 7 {
		x = 1
		goto j
	}
	K = *I(p.Add(a, v(u(l0))+12))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 9, 1))))
	x = L
j:
	N = x & 1
	*B(p.Add(a, v(u(l0))+8)) = b(N)
	goto a
b:
	c = c + 144
	e = n
	f = o
	goto c
e:
	l = 1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if A != l {
		goto a
	}
	n = e
	o = l
	goto b
f:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if z == 2 {
		n = 1
		o = f
		goto b
	}
	goto a
	goto a
}
func Fn30360(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, j, k, c, e, f, y, z, l, A, n, o, g, C, D, E i
	var F, q, r, G, s, h, H, J, t, w, K, L, x, N i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	j = 6
	if d&j == j {
		goto a
	}
	k = 0
	c = l1
	e = k
	f = k
c:
	if c == l2 {
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch y + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
a:
	return
d:
	if e&1 == 0 {
		h = d
		goto g
	}
	g = *I(p.Add(a, v(u(l0))+12))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if 247 < u((C+-58)&255) {
		q = g
		r = d
		goto h
	}
	D = 50
	*B(p.Add(a, u(g))) = b(D)
	E = *I(p.Add(a, v(u(l0))+12))
	F = *I(p.Add(a, v(u(l0))+20))
	q = E
	r = F
h:
	G = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 9, 1))) = b(G)
	s = r | 5
	*I(p.Add(a, v(u(l0))+20)) = s
	h = s
g:
	if f&1 == 0 {
		w = h
		goto i
	}
	H = *I(p.Add(a, v(u(l0))+12))
	J = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(H)), 9, 1))) = b(J)
	t = h | 2
	*I(p.Add(a, v(u(l0))+20)) = t
	w = t
i:
	if w == 7 {
		x = 1
		goto j
	}
	K = *I(p.Add(a, v(u(l0))+12))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 9, 1))))
	x = L
j:
	N = x & 1
	*B(p.Add(a, v(u(l0))+8)) = b(N)
	goto a
b:
	c = c + 144
	e = n
	f = o
	goto c
e:
	l = 1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if A != l {
		goto a
	}
	n = e
	o = l
	goto b
f:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if z == 2 {
		n = 1
		o = f
		goto b
	}
	goto a
	goto a
}
func Fn30364(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, j, k, c, e, f, y, z, l, A, n, o, g, C, D, E i
	var F, q, r, G, s, h, H, J, t, w, K, L, x, N i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	j = 6
	if d&j == j {
		goto a
	}
	k = 0
	c = l1
	e = k
	f = k
c:
	if c == l2 {
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch y + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
a:
	return
d:
	if e&1 == 0 {
		h = d
		goto g
	}
	g = *I(p.Add(a, v(u(l0))+12))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if 247 < u((C+-58)&255) {
		q = g
		r = d
		goto h
	}
	D = 50
	*B(p.Add(a, u(g))) = b(D)
	E = *I(p.Add(a, v(u(l0))+12))
	F = *I(p.Add(a, v(u(l0))+20))
	q = E
	r = F
h:
	G = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 9, 1))) = b(G)
	s = r | 5
	*I(p.Add(a, v(u(l0))+20)) = s
	h = s
g:
	if f&1 == 0 {
		w = h
		goto i
	}
	H = *I(p.Add(a, v(u(l0))+12))
	J = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(H)), 9, 1))) = b(J)
	t = h | 2
	*I(p.Add(a, v(u(l0))+20)) = t
	w = t
i:
	if w == 7 {
		x = 1
		goto j
	}
	K = *I(p.Add(a, v(u(l0))+12))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 9, 1))))
	x = L
j:
	N = x & 1
	*B(p.Add(a, v(u(l0))+8)) = b(N)
	goto a
b:
	c = c + 144
	e = n
	f = o
	goto c
e:
	l = 1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if A != l {
		goto a
	}
	n = e
	o = l
	goto b
f:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if z == 2 {
		n = 1
		o = f
		goto b
	}
	goto a
	goto a
}
func Fn30365(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, n, c, e, o, q, r, h, s, f, j, t, w, x, y, z i
	var d, A, C, D, k, E, F, G, H, l, J i
	if l2 < l3 {
		goto b
	}
	g = l2
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	c = l2
	e = l2 * 24
d:
	if g == c {
		goto e
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if o == 7 {
		goto a
	}
	q = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	h = r + n*44
	if -1 < c {
		goto f
	}
	f = h + 4
g:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if j == t {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+4))
	x = *I(p.Add(a, v(u(l0))+16))
	y = Fn29357(m, j, w, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto h
	}
	d = *I(p.Add(a, v(u(l0))+12))
	if y < 1 {
		goto i
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if 247 < u((A+-58)&255) {
		k = d
		goto j
	}
	C = 50
	*B(p.Add(a, u(d))) = b(C)
	D = *I(p.Add(a, v(u(l0))+12))
	k = D
j:
	E = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 9, 1))) = b(E)
	F = *I(p.Add(a, v(u(l0))+20))
	l = F | 5
k:
	J = 1
	*B(p.Add(a, v(u(l0))+8)) = b(J)
	*I(p.Add(a, v(u(l0))+20)) = l
a:
	c = c + 1
	e = e + 24
	goto d
b:
	g = l3
	goto c
e:
	return
f:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 4)))
	f = s + e
	goto g
h:
	return
i:
	G = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 9, 1))) = b(G)
	H = *I(p.Add(a, v(u(l0))+20))
	l = H | 2
	goto k
}
func Fn31309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var x, e, l, y, b, f, z, A, n, o, B, c, g, d, q, r i
	var s, C, h, k, D, t, E, w i
	var F, G j
	x = m.G0
	e = x - 32
	m.G0 = e
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if l == 0 {
		goto a
	}
	y = *I(p.Add(a, u(l2)))
	b = y
	f = 1
b:
	if b == l2+4 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	o = A + n
	B = *I(p.Add(a, base.MemoryEA(m, v(u(z+i(u(o)>>2)&1073741820)), 0, 4)))
	c = B + o&15*248
	if f&1 == 0 {
		goto c
	}
	F = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = F
	w = 16
	G = *J(p.Add(a, base.MemoryEA(m, v(u(c+w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+w)), 0, 8))) = G
c:
	g = c + 40
	d = 0
	q = f
d:
	if d != 2 {
		goto e
	}
	r = 0
	s = *I(p.Add(a, v(u(b))+4))
	if s == r {
		goto f
	}
	C = Fn31424(m, s)
	a = m.M
	t = C
g:
	b = t
	f = r
	goto b
a:
	m.G0 = e + 32
	return base.B2i32(l != 0)
e:
	Fn31503(m, e+8, l0, c, g, n, d, l4, l5, q&1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto h
	}
	g = g + 104
	d = d + 1
	q = 0
	goto d
f:
	h = b
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if h != D {
		h = k
		goto i
	}
	t = k
	goto g
h:
	return 0
}
func Fn31500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ab, e, y, h, ac, k, ad, f, l, z, A, B, C, D, n, E i
	var F, G, H, K, o, b, L, ae, N, q, af, O, ag, P, ah, Q i
	var R, ai, c, S, T, r, aj, U, ak, g, s, t, w, d, x, V i
	var al, W, X, Y, am, Z, an, aa i
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD j
	ab = m.G0
	e = ab - 32
	m.G0 = e
	if l3 < 2 {
		goto a
	}
	y = 16
	h = e + 24
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0+y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = ac
	k = e + y
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = ao
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = ap
	ad = base.I32_div_s(l3+-2, i(2))
	f = l0
	l = 0
c:
	z = 1
	A = l << (uint(z) % 32)
	B = A | z
	C = 20
	D = f + l*C
	n = D + C
	E = A + 2
	if E < l3 {
		goto d
	}
	o = B
	b = n
e:
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = aq
	L = 16
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(b+L)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+L)), 0, 4))) = ae
	N = 8
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(b+N)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+N)), 0, 8))) = ar
	if o <= ad {
		f = b
		l = o
		goto c
	}
	q = l1 + -20
	if b != q {
		goto f
	}
	as = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, u(b))) = as
	af = *I(p.Add(a, u(h)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = af
	at = *J(p.Add(a, u(k)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = at
a:
	m.G0 = e + 32
	return
f:
	au = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, u(b))) = au
	O = l1 + -4
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = ag
	P = l1 + -12
	av = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = av
	aw = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, u(q))) = aw
	ax = *J(p.Add(a, u(k)))
	*J(p.Add(a, u(P))) = ax
	ah = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(O))) = ah
	Q = 20
	R = base.I32_div_s(b+Q-l0, Q)
	ai = m.G0
	c = ai - 32
	m.G0 = c
	if R < 2 {
		goto b
	}
	S = i(u(R+-2) >> 1)
	T = l0 + S*20
	aa = 0
	r = b + aa
	aj = Fn31479(m, l2, T, r)
	a = m.M
	if aj == aa {
		goto b
	}
	U = 16
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(b+U)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = ak
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+U)), 0, 8))) = ay
	az = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = az
	s = r
	w = S
	x = T
	g = s
	t = w
	d = x
g:
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = aA
	V = 16
	al = *I(p.Add(a, base.MemoryEA(m, v(u(d+V)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+V)), 0, 4))) = al
	W = 8
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(d+W)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+W)), 0, 8))) = aB
	if t == 0 {
		goto h
	}
	X = i(u(t+-1) >> 1)
	Y = l0 + X*20
	am = Fn31479(m, l2, Y, c+8)
	a = m.M
	if am != 0 {
		s = d
		w = X
		x = Y
		g = s
		t = w
		d = x
		goto g
	}
h:
	aC = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(d))) = aC
	Z = 16
	an = *I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+Z)), 0, 4))) = an
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(c+Z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = aD
b:
	m.G0 = c + 32
	goto a
d:
	F = D + 40
	G = Fn31479(m, l2, n, F)
	a = m.M
	if G != 0 {
		goto i
	}
	H = n
j:
	if G != 0 {
		goto k
	}
	K = B
l:
	o = K
	b = H
	goto e
i:
	H = F
	goto j
k:
	K = E
	goto l
}
func Fn31818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, b, o, e, c, q, f, r, g, h, j, d, s, t, w, x i
	var k, l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = *I(p.Add(a, u(l0)))
	o = base.I32_div_s(n-b, i(12))
	if u(o) < u(l3) {
		goto e
	}
	e = *I(p.Add(a, v(u(l0))+4))
	c = e - b
	q = base.I32_div_s(c, i(12))
	if u(l3) <= u(q) {
		goto f
	}
	f = l1 + c
	if e == b {
		g = e
		goto g
	}
	if c == 0 {
		goto h
	}
	base.MemoryCopy(m, b, l1, c)
h:
	r = *I(p.Add(a, v(u(l0))+4))
	g = r
g:
	h = l2 - f
	if l2 == f {
		goto a
	}
	if h == 0 {
		goto a
	}
	base.MemoryCopy(m, g, f, h)
a:
	*I(p.Add(a, v(u(l0))+4)) = g + h
	return
e:
	d = *I(p.Add(a, u(l0)))
	if d == 0 {
		goto i
	}
	*I(p.Add(a, v(u(l0))+4)) = d
	s = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, d, s-d)
	a = m.M
	*I(p.Add(a, v(u(l0))+8)) = 0
	*J(p.Add(a, u(l0))) = 0
i:
	t = Fn31820(m, l0, l3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	Fn31812(m, l0, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	k = l2 - l1
	l = *I(p.Add(a, v(u(l0))+4))
	if l2 == l1 {
		goto c
	}
	if k == 0 {
		goto c
	}
	base.MemoryCopy(m, l, l1, k)
c:
	*I(p.Add(a, v(u(l0))+4)) = l + k
	return
f:
	j = l2 - l1
	if l2 == l1 {
		goto d
	}
	if j == 0 {
		goto d
	}
	base.MemoryCopy(m, b, l1, j)
d:
	*I(p.Add(a, v(u(l0))+4)) = b + j
	return
b:
	return
}
func Fn31980(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var x, e, l, y, b, f, z, A, n, o, B, c, g, d, q, r i
	var s, C, h, k, D, t, E, w i
	var F, G j
	x = m.G0
	e = x - 32
	m.G0 = e
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if l == 0 {
		goto a
	}
	y = *I(p.Add(a, u(l2)))
	b = y
	f = 1
b:
	if b == l2+4 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	o = A + n
	B = *I(p.Add(a, base.MemoryEA(m, v(u(z+i(u(o)>>2)&1073741820)), 0, 4)))
	c = B + o&15*248
	if f&1 == 0 {
		goto c
	}
	F = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = F
	w = 16
	G = *J(p.Add(a, base.MemoryEA(m, v(u(c+w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+w)), 0, 8))) = G
c:
	g = c + 40
	d = 0
	q = f
d:
	if d != 2 {
		goto e
	}
	r = 0
	s = *I(p.Add(a, v(u(b))+4))
	if s == r {
		goto f
	}
	C = Fn31424(m, s)
	a = m.M
	t = C
g:
	b = t
	f = r
	goto b
a:
	m.G0 = e + 32
	return base.B2i32(l != 0)
e:
	Fn32007(m, e+8, l0, c, g, n, d, l4, l5, q&1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto h
	}
	g = g + 104
	d = d + 1
	q = 0
	goto d
f:
	h = b
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if h != D {
		h = k
		goto i
	}
	t = k
	goto g
h:
	return 0
}
func Fn32004(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ab, e, y, h, ac, k, ad, f, l, z, A, B, C, D, n, E i
	var F, G, H, K, o, b, L, ae, N, q, af, O, ag, P, ah, Q i
	var R, ai, c, S, T, r, aj, U, ak, g, s, t, w, d, x, V i
	var al, W, X, Y, am, Z, an, aa i
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD j
	ab = m.G0
	e = ab - 32
	m.G0 = e
	if l3 < 2 {
		goto a
	}
	y = 16
	h = e + 24
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0+y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = ac
	k = e + y
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = ao
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = ap
	ad = base.I32_div_s(l3+-2, i(2))
	f = l0
	l = 0
c:
	z = 1
	A = l << (uint(z) % 32)
	B = A | z
	C = 20
	D = f + l*C
	n = D + C
	E = A + 2
	if E < l3 {
		goto d
	}
	o = B
	b = n
e:
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = aq
	L = 16
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(b+L)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+L)), 0, 4))) = ae
	N = 8
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(b+N)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+N)), 0, 8))) = ar
	if o <= ad {
		f = b
		l = o
		goto c
	}
	q = l1 + -20
	if b != q {
		goto f
	}
	as = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, u(b))) = as
	af = *I(p.Add(a, u(h)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = af
	at = *J(p.Add(a, u(k)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = at
a:
	m.G0 = e + 32
	return
f:
	au = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, u(b))) = au
	O = l1 + -4
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = ag
	P = l1 + -12
	av = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = av
	aw = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, u(q))) = aw
	ax = *J(p.Add(a, u(k)))
	*J(p.Add(a, u(P))) = ax
	ah = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(O))) = ah
	Q = 20
	R = base.I32_div_s(b+Q-l0, Q)
	ai = m.G0
	c = ai - 32
	m.G0 = c
	if R < 2 {
		goto b
	}
	S = i(u(R+-2) >> 1)
	T = l0 + S*20
	aa = 0
	r = b + aa
	aj = Fn31986(m, l2, T, r)
	a = m.M
	if aj == aa {
		goto b
	}
	U = 16
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(b+U)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = ak
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+U)), 0, 8))) = ay
	az = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = az
	s = r
	w = S
	x = T
	g = s
	t = w
	d = x
g:
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = aA
	V = 16
	al = *I(p.Add(a, base.MemoryEA(m, v(u(d+V)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+V)), 0, 4))) = al
	W = 8
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(d+W)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+W)), 0, 8))) = aB
	if t == 0 {
		goto h
	}
	X = i(u(t+-1) >> 1)
	Y = l0 + X*20
	am = Fn31986(m, l2, Y, c+8)
	a = m.M
	if am != 0 {
		s = d
		w = X
		x = Y
		g = s
		t = w
		d = x
		goto g
	}
h:
	aC = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(d))) = aC
	Z = 16
	an = *I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+Z)), 0, 4))) = an
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(c+Z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = aD
b:
	m.G0 = c + 32
	goto a
d:
	F = D + 40
	G = Fn31986(m, l2, n, F)
	a = m.M
	if G != 0 {
		goto i
	}
	H = n
j:
	if G != 0 {
		goto k
	}
	K = B
l:
	o = K
	b = H
	goto e
i:
	H = F
	goto j
k:
	K = E
	goto l
}
func Fn32473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var x, e, l, y, b, f, z, A, n, o, B, c, g, d, q, r i
	var s, C, h, k, D, t, E, w i
	var F, G j
	x = m.G0
	e = x - 32
	m.G0 = e
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if l == 0 {
		goto a
	}
	y = *I(p.Add(a, u(l2)))
	b = y
	f = 1
b:
	if b == l2+4 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	o = A + n
	B = *I(p.Add(a, base.MemoryEA(m, v(u(z+i(u(o)>>2)&1073741820)), 0, 4)))
	c = B + o&15*248
	if f&1 == 0 {
		goto c
	}
	F = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = F
	w = 16
	G = *J(p.Add(a, base.MemoryEA(m, v(u(c+w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+w)), 0, 8))) = G
c:
	g = c + 40
	d = 0
	q = f
d:
	if d != 2 {
		goto e
	}
	r = 0
	s = *I(p.Add(a, v(u(b))+4))
	if s == r {
		goto f
	}
	C = Fn31424(m, s)
	a = m.M
	t = C
g:
	b = t
	f = r
	goto b
a:
	m.G0 = e + 32
	return base.B2i32(l != 0)
e:
	Fn32498(m, e+8, l0, c, g, n, d, l4, l5, q&1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto h
	}
	g = g + 104
	d = d + 1
	q = 0
	goto d
f:
	h = b
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if h != D {
		h = k
		goto i
	}
	t = k
	goto g
h:
	return 0
}
func Fn32495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ab, e, y, h, ac, k, ad, f, l, z, A, B, C, D, n, E i
	var F, G, H, K, o, b, L, ae, N, q, af, O, ag, P, ah, Q i
	var R, ai, c, S, T, r, aj, U, ak, g, s, t, w, d, x, V i
	var al, W, X, Y, am, Z, an, aa i
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD j
	ab = m.G0
	e = ab - 32
	m.G0 = e
	if l3 < 2 {
		goto a
	}
	y = 16
	h = e + 24
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0+y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = ac
	k = e + y
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = ao
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = ap
	ad = base.I32_div_s(l3+-2, i(2))
	f = l0
	l = 0
c:
	z = 1
	A = l << (uint(z) % 32)
	B = A | z
	C = 20
	D = f + l*C
	n = D + C
	E = A + 2
	if E < l3 {
		goto d
	}
	o = B
	b = n
e:
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = aq
	L = 16
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(b+L)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+L)), 0, 4))) = ae
	N = 8
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(b+N)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+N)), 0, 8))) = ar
	if o <= ad {
		f = b
		l = o
		goto c
	}
	q = l1 + -20
	if b != q {
		goto f
	}
	as = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, u(b))) = as
	af = *I(p.Add(a, u(h)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = af
	at = *J(p.Add(a, u(k)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = at
a:
	m.G0 = e + 32
	return
f:
	au = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, u(b))) = au
	O = l1 + -4
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = ag
	P = l1 + -12
	av = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = av
	aw = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, u(q))) = aw
	ax = *J(p.Add(a, u(k)))
	*J(p.Add(a, u(P))) = ax
	ah = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(O))) = ah
	Q = 20
	R = base.I32_div_s(b+Q-l0, Q)
	ai = m.G0
	c = ai - 32
	m.G0 = c
	if R < 2 {
		goto b
	}
	S = i(u(R+-2) >> 1)
	T = l0 + S*20
	aa = 0
	r = b + aa
	aj = Fn32477(m, l2, T, r)
	a = m.M
	if aj == aa {
		goto b
	}
	U = 16
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(b+U)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = ak
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+U)), 0, 8))) = ay
	az = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = az
	s = r
	w = S
	x = T
	g = s
	t = w
	d = x
g:
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = aA
	V = 16
	al = *I(p.Add(a, base.MemoryEA(m, v(u(d+V)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+V)), 0, 4))) = al
	W = 8
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(d+W)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+W)), 0, 8))) = aB
	if t == 0 {
		goto h
	}
	X = i(u(t+-1) >> 1)
	Y = l0 + X*20
	am = Fn32477(m, l2, Y, c+8)
	a = m.M
	if am != 0 {
		s = d
		w = X
		x = Y
		g = s
		t = w
		d = x
		goto g
	}
h:
	aC = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(d))) = aC
	Z = 16
	an = *I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+Z)), 0, 4))) = an
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(c+Z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = aD
b:
	m.G0 = c + 32
	goto a
d:
	F = D + 40
	G = Fn32477(m, l2, n, F)
	a = m.M
	if G != 0 {
		goto i
	}
	H = n
j:
	if G != 0 {
		goto k
	}
	K = B
l:
	o = K
	b = H
	goto e
i:
	H = F
	goto j
k:
	K = E
	goto l
}
func Fn32621(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var x, e, l, y, b, f, z, A, n, o, B, c, g, d, q, r i
	var s, C, h, k, D, t, E, w i
	var F, G j
	x = m.G0
	e = x - 32
	m.G0 = e
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if l == 0 {
		goto a
	}
	y = *I(p.Add(a, u(l2)))
	b = y
	f = 1
b:
	if b == l2+4 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	o = A + n
	B = *I(p.Add(a, base.MemoryEA(m, v(u(z+i(u(o)>>2)&1073741820)), 0, 4)))
	c = B + o&15*248
	if f&1 == 0 {
		goto c
	}
	F = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = F
	w = 16
	G = *J(p.Add(a, base.MemoryEA(m, v(u(c+w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+w)), 0, 8))) = G
c:
	g = c + 40
	d = 0
	q = f
d:
	if d != 2 {
		goto e
	}
	r = 0
	s = *I(p.Add(a, v(u(b))+4))
	if s == r {
		goto f
	}
	C = Fn31424(m, s)
	a = m.M
	t = C
g:
	b = t
	f = r
	goto b
a:
	m.G0 = e + 32
	return base.B2i32(l != 0)
e:
	Fn32644(m, e+8, l0, c, g, n, d, l4, l5, q&1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto h
	}
	g = g + 104
	d = d + 1
	q = 0
	goto d
f:
	h = b
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if h != D {
		h = k
		goto i
	}
	t = k
	goto g
h:
	return 0
}
func Fn32641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ab, e, y, h, ac, k, ad, f, l, z, A, B, C, D, n, E i
	var F, G, H, K, o, b, L, ae, N, q, af, O, ag, P, ah, Q i
	var R, ai, c, S, T, r, aj, U, ak, g, s, t, w, d, x, V i
	var al, W, X, Y, am, Z, an, aa i
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD j
	ab = m.G0
	e = ab - 32
	m.G0 = e
	if l3 < 2 {
		goto a
	}
	y = 16
	h = e + 24
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0+y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = ac
	k = e + y
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = ao
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = ap
	ad = base.I32_div_s(l3+-2, i(2))
	f = l0
	l = 0
c:
	z = 1
	A = l << (uint(z) % 32)
	B = A | z
	C = 20
	D = f + l*C
	n = D + C
	E = A + 2
	if E < l3 {
		goto d
	}
	o = B
	b = n
e:
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = aq
	L = 16
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(b+L)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+L)), 0, 4))) = ae
	N = 8
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(b+N)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+N)), 0, 8))) = ar
	if o <= ad {
		f = b
		l = o
		goto c
	}
	q = l1 + -20
	if b != q {
		goto f
	}
	as = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, u(b))) = as
	af = *I(p.Add(a, u(h)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = af
	at = *J(p.Add(a, u(k)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = at
a:
	m.G0 = e + 32
	return
f:
	au = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, u(b))) = au
	O = l1 + -4
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = ag
	P = l1 + -12
	av = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = av
	aw = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, u(q))) = aw
	ax = *J(p.Add(a, u(k)))
	*J(p.Add(a, u(P))) = ax
	ah = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(O))) = ah
	Q = 20
	R = base.I32_div_s(b+Q-l0, Q)
	ai = m.G0
	c = ai - 32
	m.G0 = c
	if R < 2 {
		goto b
	}
	S = i(u(R+-2) >> 1)
	T = l0 + S*20
	aa = 0
	r = b + aa
	aj = Fn32624(m, l2, T, r)
	a = m.M
	if aj == aa {
		goto b
	}
	U = 16
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(b+U)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = ak
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+U)), 0, 8))) = ay
	az = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = az
	s = r
	w = S
	x = T
	g = s
	t = w
	d = x
g:
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = aA
	V = 16
	al = *I(p.Add(a, base.MemoryEA(m, v(u(d+V)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+V)), 0, 4))) = al
	W = 8
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(d+W)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+W)), 0, 8))) = aB
	if t == 0 {
		goto h
	}
	X = i(u(t+-1) >> 1)
	Y = l0 + X*20
	am = Fn32624(m, l2, Y, c+8)
	a = m.M
	if am != 0 {
		s = d
		w = X
		x = Y
		g = s
		t = w
		d = x
		goto g
	}
h:
	aC = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(d))) = aC
	Z = 16
	an = *I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+Z)), 0, 4))) = an
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(c+Z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = aD
b:
	m.G0 = c + 32
	goto a
d:
	F = D + 40
	G = Fn32624(m, l2, n, F)
	a = m.M
	if G != 0 {
		goto i
	}
	H = n
j:
	if G != 0 {
		goto k
	}
	K = B
l:
	o = K
	b = H
	goto e
i:
	H = F
	goto j
k:
	K = E
	goto l
}
func Fn33326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var x, e, l, y, b, f, z, A, n, o, B, c, g, d, q, r i
	var s, C, h, k, D, t, E, w i
	var F, G j
	x = m.G0
	e = x - 32
	m.G0 = e
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if l == 0 {
		goto a
	}
	y = *I(p.Add(a, u(l2)))
	b = y
	f = 1
b:
	if b == l2+4 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	o = A + n
	B = *I(p.Add(a, base.MemoryEA(m, v(u(z+i(u(o)>>2)&1073741820)), 0, 4)))
	c = B + o&15*248
	if f&1 == 0 {
		goto c
	}
	F = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = F
	w = 16
	G = *J(p.Add(a, base.MemoryEA(m, v(u(c+w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+w)), 0, 8))) = G
c:
	g = c + 40
	d = 0
	q = f
d:
	if d != 2 {
		goto e
	}
	r = 0
	s = *I(p.Add(a, v(u(b))+4))
	if s == r {
		goto f
	}
	C = Fn31424(m, s)
	a = m.M
	t = C
g:
	b = t
	f = r
	goto b
a:
	m.G0 = e + 32
	return base.B2i32(l != 0)
e:
	Fn33444(m, e+8, l0, c, g, n, d, l4, l5, q&1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto h
	}
	g = g + 104
	d = d + 1
	q = 0
	goto d
f:
	h = b
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if h != D {
		h = k
		goto i
	}
	t = k
	goto g
h:
	return 0
}
func Fn33441(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ab, e, y, h, ac, k, ad, f, l, z, A, B, C, D, n, E i
	var F, G, H, K, o, b, L, ae, N, q, af, O, ag, P, ah, Q i
	var R, ai, c, S, T, r, aj, U, ak, g, s, t, w, d, x, V i
	var al, W, X, Y, am, Z, an, aa i
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD j
	ab = m.G0
	e = ab - 32
	m.G0 = e
	if l3 < 2 {
		goto a
	}
	y = 16
	h = e + 24
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0+y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = ac
	k = e + y
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = ao
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = ap
	ad = base.I32_div_s(l3+-2, i(2))
	f = l0
	l = 0
c:
	z = 1
	A = l << (uint(z) % 32)
	B = A | z
	C = 20
	D = f + l*C
	n = D + C
	E = A + 2
	if E < l3 {
		goto d
	}
	o = B
	b = n
e:
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = aq
	L = 16
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(b+L)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+L)), 0, 4))) = ae
	N = 8
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(b+N)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+N)), 0, 8))) = ar
	if o <= ad {
		f = b
		l = o
		goto c
	}
	q = l1 + -20
	if b != q {
		goto f
	}
	as = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, u(b))) = as
	af = *I(p.Add(a, u(h)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = af
	at = *J(p.Add(a, u(k)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = at
a:
	m.G0 = e + 32
	return
f:
	au = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, u(b))) = au
	O = l1 + -4
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = ag
	P = l1 + -12
	av = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = av
	aw = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, u(q))) = aw
	ax = *J(p.Add(a, u(k)))
	*J(p.Add(a, u(P))) = ax
	ah = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(O))) = ah
	Q = 20
	R = base.I32_div_s(b+Q-l0, Q)
	ai = m.G0
	c = ai - 32
	m.G0 = c
	if R < 2 {
		goto b
	}
	S = i(u(R+-2) >> 1)
	T = l0 + S*20
	aa = 0
	r = b + aa
	aj = Fn33420(m, l2, T, r)
	a = m.M
	if aj == aa {
		goto b
	}
	U = 16
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(b+U)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = ak
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+U)), 0, 8))) = ay
	az = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = az
	s = r
	w = S
	x = T
	g = s
	t = w
	d = x
g:
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = aA
	V = 16
	al = *I(p.Add(a, base.MemoryEA(m, v(u(d+V)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+V)), 0, 4))) = al
	W = 8
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(d+W)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+W)), 0, 8))) = aB
	if t == 0 {
		goto h
	}
	X = i(u(t+-1) >> 1)
	Y = l0 + X*20
	am = Fn33420(m, l2, Y, c+8)
	a = m.M
	if am != 0 {
		s = d
		w = X
		x = Y
		g = s
		t = w
		d = x
		goto g
	}
h:
	aC = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(d))) = aC
	Z = 16
	an = *I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+Z)), 0, 4))) = an
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(c+Z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = aD
b:
	m.G0 = c + 32
	goto a
d:
	F = D + 40
	G = Fn33420(m, l2, n, F)
	a = m.M
	if G != 0 {
		goto i
	}
	H = n
j:
	if G != 0 {
		goto k
	}
	K = B
l:
	o = K
	b = H
	goto e
i:
	H = F
	goto j
k:
	K = E
	goto l
}
func Fn33930(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var x, e, l, y, b, f, z, A, n, o, B, c, g, d, q, r i
	var s, C, h, k, D, t, E, w i
	var F, G j
	x = m.G0
	e = x - 32
	m.G0 = e
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if l == 0 {
		goto a
	}
	y = *I(p.Add(a, u(l2)))
	b = y
	f = 1
b:
	if b == l2+4 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	o = A + n
	B = *I(p.Add(a, base.MemoryEA(m, v(u(z+i(u(o)>>2)&1073741820)), 0, 4)))
	c = B + o&15*248
	if f&1 == 0 {
		goto c
	}
	F = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = F
	w = 16
	G = *J(p.Add(a, base.MemoryEA(m, v(u(c+w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+w)), 0, 8))) = G
c:
	g = c + 40
	d = 0
	q = f
d:
	if d != 2 {
		goto e
	}
	r = 0
	s = *I(p.Add(a, v(u(b))+4))
	if s == r {
		goto f
	}
	C = Fn31424(m, s)
	a = m.M
	t = C
g:
	b = t
	f = r
	goto b
a:
	m.G0 = e + 32
	return base.B2i32(l != 0)
e:
	Fn33957(m, e+8, l0, c, g, n, d, l4, l5, q&1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto h
	}
	g = g + 104
	d = d + 1
	q = 0
	goto d
f:
	h = b
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if h != D {
		h = k
		goto i
	}
	t = k
	goto g
h:
	return 0
}
func Fn33954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ab, e, y, h, ac, k, ad, f, l, z, A, B, C, D, n, E i
	var F, G, H, K, o, b, L, ae, N, q, af, O, ag, P, ah, Q i
	var R, ai, c, S, T, r, aj, U, ak, g, s, t, w, d, x, V i
	var al, W, X, Y, am, Z, an, aa i
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD j
	ab = m.G0
	e = ab - 32
	m.G0 = e
	if l3 < 2 {
		goto a
	}
	y = 16
	h = e + 24
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0+y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = ac
	k = e + y
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = ao
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = ap
	ad = base.I32_div_s(l3+-2, i(2))
	f = l0
	l = 0
c:
	z = 1
	A = l << (uint(z) % 32)
	B = A | z
	C = 20
	D = f + l*C
	n = D + C
	E = A + 2
	if E < l3 {
		goto d
	}
	o = B
	b = n
e:
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = aq
	L = 16
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(b+L)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+L)), 0, 4))) = ae
	N = 8
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(b+N)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+N)), 0, 8))) = ar
	if o <= ad {
		f = b
		l = o
		goto c
	}
	q = l1 + -20
	if b != q {
		goto f
	}
	as = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, u(b))) = as
	af = *I(p.Add(a, u(h)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = af
	at = *J(p.Add(a, u(k)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = at
a:
	m.G0 = e + 32
	return
f:
	au = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, u(b))) = au
	O = l1 + -4
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = ag
	P = l1 + -12
	av = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = av
	aw = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, u(q))) = aw
	ax = *J(p.Add(a, u(k)))
	*J(p.Add(a, u(P))) = ax
	ah = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(O))) = ah
	Q = 20
	R = base.I32_div_s(b+Q-l0, Q)
	ai = m.G0
	c = ai - 32
	m.G0 = c
	if R < 2 {
		goto b
	}
	S = i(u(R+-2) >> 1)
	T = l0 + S*20
	aa = 0
	r = b + aa
	aj = Fn33936(m, l2, T, r)
	a = m.M
	if aj == aa {
		goto b
	}
	U = 16
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(b+U)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = ak
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+U)), 0, 8))) = ay
	az = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = az
	s = r
	w = S
	x = T
	g = s
	t = w
	d = x
g:
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = aA
	V = 16
	al = *I(p.Add(a, base.MemoryEA(m, v(u(d+V)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+V)), 0, 4))) = al
	W = 8
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(d+W)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+W)), 0, 8))) = aB
	if t == 0 {
		goto h
	}
	X = i(u(t+-1) >> 1)
	Y = l0 + X*20
	am = Fn33936(m, l2, Y, c+8)
	a = m.M
	if am != 0 {
		s = d
		w = X
		x = Y
		g = s
		t = w
		d = x
		goto g
	}
h:
	aC = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(d))) = aC
	Z = 16
	an = *I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+Z)), 0, 4))) = an
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(c+Z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = aD
b:
	m.G0 = c + 32
	goto a
d:
	F = D + 40
	G = Fn33936(m, l2, n, F)
	a = m.M
	if G != 0 {
		goto i
	}
	H = n
j:
	if G != 0 {
		goto k
	}
	K = B
l:
	o = K
	b = H
	goto e
i:
	H = F
	goto j
k:
	K = E
	goto l
}
func Fn34457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var x, e, l, y, b, f, z, A, n, o, B, c, g, d, q, r i
	var s, C, h, k, D, t, E, w i
	var F, G j
	x = m.G0
	e = x - 32
	m.G0 = e
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if l == 0 {
		goto a
	}
	y = *I(p.Add(a, u(l2)))
	b = y
	f = 1
b:
	if b == l2+4 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	o = A + n
	B = *I(p.Add(a, base.MemoryEA(m, v(u(z+i(u(o)>>2)&1073741820)), 0, 4)))
	c = B + o&15*248
	if f&1 == 0 {
		goto c
	}
	F = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = F
	w = 16
	G = *J(p.Add(a, base.MemoryEA(m, v(u(c+w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+w)), 0, 8))) = G
c:
	g = c + 40
	d = 0
	q = f
d:
	if d != 2 {
		goto e
	}
	r = 0
	s = *I(p.Add(a, v(u(b))+4))
	if s == r {
		goto f
	}
	C = Fn31424(m, s)
	a = m.M
	t = C
g:
	b = t
	f = r
	goto b
a:
	m.G0 = e + 32
	return base.B2i32(l != 0)
e:
	Fn34482(m, e+8, l0, c, g, n, d, l4, l5, q&1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto h
	}
	g = g + 104
	d = d + 1
	q = 0
	goto d
f:
	h = b
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if h != D {
		h = k
		goto i
	}
	t = k
	goto g
h:
	return 0
}
func Fn34479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ab, e, y, h, ac, k, ad, f, l, z, A, B, C, D, n, E i
	var F, G, H, K, o, b, L, ae, N, q, af, O, ag, P, ah, Q i
	var R, ai, c, S, T, r, aj, U, ak, g, s, t, w, d, x, V i
	var al, W, X, Y, am, Z, an, aa i
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD j
	ab = m.G0
	e = ab - 32
	m.G0 = e
	if l3 < 2 {
		goto a
	}
	y = 16
	h = e + 24
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0+y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = ac
	k = e + y
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = ao
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = ap
	ad = base.I32_div_s(l3+-2, i(2))
	f = l0
	l = 0
c:
	z = 1
	A = l << (uint(z) % 32)
	B = A | z
	C = 20
	D = f + l*C
	n = D + C
	E = A + 2
	if E < l3 {
		goto d
	}
	o = B
	b = n
e:
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = aq
	L = 16
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(b+L)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+L)), 0, 4))) = ae
	N = 8
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(b+N)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+N)), 0, 8))) = ar
	if o <= ad {
		f = b
		l = o
		goto c
	}
	q = l1 + -20
	if b != q {
		goto f
	}
	as = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, u(b))) = as
	af = *I(p.Add(a, u(h)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = af
	at = *J(p.Add(a, u(k)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = at
a:
	m.G0 = e + 32
	return
f:
	au = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, u(b))) = au
	O = l1 + -4
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = ag
	P = l1 + -12
	av = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = av
	aw = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, u(q))) = aw
	ax = *J(p.Add(a, u(k)))
	*J(p.Add(a, u(P))) = ax
	ah = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(O))) = ah
	Q = 20
	R = base.I32_div_s(b+Q-l0, Q)
	ai = m.G0
	c = ai - 32
	m.G0 = c
	if R < 2 {
		goto b
	}
	S = i(u(R+-2) >> 1)
	T = l0 + S*20
	aa = 0
	r = b + aa
	aj = Fn34461(m, l2, T, r)
	a = m.M
	if aj == aa {
		goto b
	}
	U = 16
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(b+U)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = ak
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+U)), 0, 8))) = ay
	az = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = az
	s = r
	w = S
	x = T
	g = s
	t = w
	d = x
g:
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = aA
	V = 16
	al = *I(p.Add(a, base.MemoryEA(m, v(u(d+V)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+V)), 0, 4))) = al
	W = 8
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(d+W)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+W)), 0, 8))) = aB
	if t == 0 {
		goto h
	}
	X = i(u(t+-1) >> 1)
	Y = l0 + X*20
	am = Fn34461(m, l2, Y, c+8)
	a = m.M
	if am != 0 {
		s = d
		w = X
		x = Y
		g = s
		t = w
		d = x
		goto g
	}
h:
	aC = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(d))) = aC
	Z = 16
	an = *I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+Z)), 0, 4))) = an
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(c+Z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = aD
b:
	m.G0 = c + 32
	goto a
d:
	F = D + 40
	G = Fn34461(m, l2, n, F)
	a = m.M
	if G != 0 {
		goto i
	}
	H = n
j:
	if G != 0 {
		goto k
	}
	K = B
l:
	o = K
	b = H
	goto e
i:
	H = F
	goto j
k:
	K = E
	goto l
}
func Fn34605(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var x, e, l, y, b, f, z, A, n, o, B, c, g, d, q, r i
	var s, C, h, k, D, t, E, w i
	var F, G j
	x = m.G0
	e = x - 32
	m.G0 = e
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if l == 0 {
		goto a
	}
	y = *I(p.Add(a, u(l2)))
	b = y
	f = 1
b:
	if b == l2+4 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	o = A + n
	B = *I(p.Add(a, base.MemoryEA(m, v(u(z+i(u(o)>>2)&1073741820)), 0, 4)))
	c = B + o&15*248
	if f&1 == 0 {
		goto c
	}
	F = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = F
	w = 16
	G = *J(p.Add(a, base.MemoryEA(m, v(u(c+w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+w)), 0, 8))) = G
c:
	g = c + 40
	d = 0
	q = f
d:
	if d != 2 {
		goto e
	}
	r = 0
	s = *I(p.Add(a, v(u(b))+4))
	if s == r {
		goto f
	}
	C = Fn31424(m, s)
	a = m.M
	t = C
g:
	b = t
	f = r
	goto b
a:
	m.G0 = e + 32
	return base.B2i32(l != 0)
e:
	Fn34628(m, e+8, l0, c, g, n, d, l4, l5, q&1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto h
	}
	g = g + 104
	d = d + 1
	q = 0
	goto d
f:
	h = b
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if h != D {
		h = k
		goto i
	}
	t = k
	goto g
h:
	return 0
}
func Fn34625(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ab, e, y, h, ac, k, ad, f, l, z, A, B, C, D, n, E i
	var F, G, H, K, o, b, L, ae, N, q, af, O, ag, P, ah, Q i
	var R, ai, c, S, T, r, aj, U, ak, g, s, t, w, d, x, V i
	var al, W, X, Y, am, Z, an, aa i
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD j
	ab = m.G0
	e = ab - 32
	m.G0 = e
	if l3 < 2 {
		goto a
	}
	y = 16
	h = e + 24
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0+y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = ac
	k = e + y
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = ao
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = ap
	ad = base.I32_div_s(l3+-2, i(2))
	f = l0
	l = 0
c:
	z = 1
	A = l << (uint(z) % 32)
	B = A | z
	C = 20
	D = f + l*C
	n = D + C
	E = A + 2
	if E < l3 {
		goto d
	}
	o = B
	b = n
e:
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = aq
	L = 16
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(b+L)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+L)), 0, 4))) = ae
	N = 8
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(b+N)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+N)), 0, 8))) = ar
	if o <= ad {
		f = b
		l = o
		goto c
	}
	q = l1 + -20
	if b != q {
		goto f
	}
	as = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, u(b))) = as
	af = *I(p.Add(a, u(h)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = af
	at = *J(p.Add(a, u(k)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = at
a:
	m.G0 = e + 32
	return
f:
	au = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, u(b))) = au
	O = l1 + -4
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = ag
	P = l1 + -12
	av = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = av
	aw = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, u(q))) = aw
	ax = *J(p.Add(a, u(k)))
	*J(p.Add(a, u(P))) = ax
	ah = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(O))) = ah
	Q = 20
	R = base.I32_div_s(b+Q-l0, Q)
	ai = m.G0
	c = ai - 32
	m.G0 = c
	if R < 2 {
		goto b
	}
	S = i(u(R+-2) >> 1)
	T = l0 + S*20
	aa = 0
	r = b + aa
	aj = Fn34608(m, l2, T, r)
	a = m.M
	if aj == aa {
		goto b
	}
	U = 16
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(b+U)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = ak
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+U)), 0, 8))) = ay
	az = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = az
	s = r
	w = S
	x = T
	g = s
	t = w
	d = x
g:
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = aA
	V = 16
	al = *I(p.Add(a, base.MemoryEA(m, v(u(d+V)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+V)), 0, 4))) = al
	W = 8
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(d+W)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+W)), 0, 8))) = aB
	if t == 0 {
		goto h
	}
	X = i(u(t+-1) >> 1)
	Y = l0 + X*20
	am = Fn34608(m, l2, Y, c+8)
	a = m.M
	if am != 0 {
		s = d
		w = X
		x = Y
		g = s
		t = w
		d = x
		goto g
	}
h:
	aC = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(d))) = aC
	Z = 16
	an = *I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+Z)), 0, 4))) = an
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(c+Z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = aD
b:
	m.G0 = c + 32
	goto a
d:
	F = D + 40
	G = Fn34608(m, l2, n, F)
	a = m.M
	if G != 0 {
		goto i
	}
	H = n
j:
	if G != 0 {
		goto k
	}
	K = B
l:
	o = K
	b = H
	goto e
i:
	H = F
	goto j
k:
	K = E
	goto l
}
func Fn36214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ab, e, y, h, ac, k, ad, f, l, z, A, B, C, D, n, E i
	var F, G, H, K, o, b, L, ae, N, q, af, O, ag, P, ah, Q i
	var R, ai, c, S, T, r, aj, U, ak, g, s, t, w, d, x, V i
	var al, W, X, Y, am, Z, an, aa i
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD j
	ab = m.G0
	e = ab - 32
	m.G0 = e
	if l3 < 2 {
		goto a
	}
	y = 16
	h = e + 24
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0+y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = ac
	k = e + y
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = ao
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = ap
	ad = base.I32_div_s(l3+-2, i(2))
	f = l0
	l = 0
c:
	z = 1
	A = l << (uint(z) % 32)
	B = A | z
	C = 20
	D = f + l*C
	n = D + C
	E = A + 2
	if E < l3 {
		goto d
	}
	o = B
	b = n
e:
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = aq
	L = 16
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(b+L)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+L)), 0, 4))) = ae
	N = 8
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(b+N)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+N)), 0, 8))) = ar
	if o <= ad {
		f = b
		l = o
		goto c
	}
	q = l1 + -20
	if b != q {
		goto f
	}
	as = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, u(b))) = as
	af = *I(p.Add(a, u(h)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = af
	at = *J(p.Add(a, u(k)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = at
a:
	m.G0 = e + 32
	return
f:
	au = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, u(b))) = au
	O = l1 + -4
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = ag
	P = l1 + -12
	av = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = av
	aw = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, u(q))) = aw
	ax = *J(p.Add(a, u(k)))
	*J(p.Add(a, u(P))) = ax
	ah = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(O))) = ah
	Q = 20
	R = base.I32_div_s(b+Q-l0, Q)
	ai = m.G0
	c = ai - 32
	m.G0 = c
	if R < 2 {
		goto b
	}
	S = i(u(R+-2) >> 1)
	T = l0 + S*20
	aa = 0
	r = b + aa
	aj = Fn36197(m, l2, T, r)
	a = m.M
	if aj == aa {
		goto b
	}
	U = 16
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(b+U)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = ak
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+U)), 0, 8))) = ay
	az = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = az
	s = r
	w = S
	x = T
	g = s
	t = w
	d = x
g:
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = aA
	V = 16
	al = *I(p.Add(a, base.MemoryEA(m, v(u(d+V)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+V)), 0, 4))) = al
	W = 8
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(d+W)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+W)), 0, 8))) = aB
	if t == 0 {
		goto h
	}
	X = i(u(t+-1) >> 1)
	Y = l0 + X*20
	am = Fn36197(m, l2, Y, c+8)
	a = m.M
	if am != 0 {
		s = d
		w = X
		x = Y
		g = s
		t = w
		d = x
		goto g
	}
h:
	aC = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(d))) = aC
	Z = 16
	an = *I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+Z)), 0, 4))) = an
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(c+Z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = aD
b:
	m.G0 = c + 32
	goto a
d:
	F = D + 40
	G = Fn36197(m, l2, n, F)
	a = m.M
	if G != 0 {
		goto i
	}
	H = n
j:
	if G != 0 {
		goto k
	}
	K = B
l:
	o = K
	b = H
	goto e
i:
	H = F
	goto j
k:
	K = E
	goto l
}
func Fn36305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ab, e, y, h, ac, k, ad, f, l, z, A, B, C, D, n, E i
	var F, G, H, K, o, b, L, ae, N, q, af, O, ag, P, ah, Q i
	var R, ai, c, S, T, r, aj, U, ak, g, s, t, w, d, x, V i
	var al, W, X, Y, am, Z, an, aa i
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD j
	ab = m.G0
	e = ab - 32
	m.G0 = e
	if l3 < 2 {
		goto a
	}
	y = 16
	h = e + 24
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0+y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = ac
	k = e + y
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = ao
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = ap
	ad = base.I32_div_s(l3+-2, i(2))
	f = l0
	l = 0
c:
	z = 1
	A = l << (uint(z) % 32)
	B = A | z
	C = 20
	D = f + l*C
	n = D + C
	E = A + 2
	if E < l3 {
		goto d
	}
	o = B
	b = n
e:
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = aq
	L = 16
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(b+L)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+L)), 0, 4))) = ae
	N = 8
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(b+N)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+N)), 0, 8))) = ar
	if o <= ad {
		f = b
		l = o
		goto c
	}
	q = l1 + -20
	if b != q {
		goto f
	}
	as = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, u(b))) = as
	af = *I(p.Add(a, u(h)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = af
	at = *J(p.Add(a, u(k)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = at
a:
	m.G0 = e + 32
	return
f:
	au = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, u(b))) = au
	O = l1 + -4
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = ag
	P = l1 + -12
	av = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = av
	aw = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, u(q))) = aw
	ax = *J(p.Add(a, u(k)))
	*J(p.Add(a, u(P))) = ax
	ah = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(O))) = ah
	Q = 20
	R = base.I32_div_s(b+Q-l0, Q)
	ai = m.G0
	c = ai - 32
	m.G0 = c
	if R < 2 {
		goto b
	}
	S = i(u(R+-2) >> 1)
	T = l0 + S*20
	aa = 0
	r = b + aa
	aj = Fn36288(m, l2, T, r)
	a = m.M
	if aj == aa {
		goto b
	}
	U = 16
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(b+U)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = ak
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+U)), 0, 8))) = ay
	az = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = az
	s = r
	w = S
	x = T
	g = s
	t = w
	d = x
g:
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = aA
	V = 16
	al = *I(p.Add(a, base.MemoryEA(m, v(u(d+V)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+V)), 0, 4))) = al
	W = 8
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(d+W)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+W)), 0, 8))) = aB
	if t == 0 {
		goto h
	}
	X = i(u(t+-1) >> 1)
	Y = l0 + X*20
	am = Fn36288(m, l2, Y, c+8)
	a = m.M
	if am != 0 {
		s = d
		w = X
		x = Y
		g = s
		t = w
		d = x
		goto g
	}
h:
	aC = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(d))) = aC
	Z = 16
	an = *I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+Z)), 0, 4))) = an
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(c+Z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = aD
b:
	m.G0 = c + 32
	goto a
d:
	F = D + 40
	G = Fn36288(m, l2, n, F)
	a = m.M
	if G != 0 {
		goto i
	}
	H = n
j:
	if G != 0 {
		goto k
	}
	K = B
l:
	o = K
	b = H
	goto e
i:
	H = F
	goto j
k:
	K = E
	goto l
}
func Fn36346(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ab, e, y, h, ac, k, ad, f, l, z, A, B, C, D, n, E i
	var F, G, H, K, o, b, L, ae, N, q, af, O, ag, P, ah, Q i
	var R, ai, c, S, T, r, aj, U, ak, g, s, t, w, d, x, V i
	var al, W, X, Y, am, Z, an, aa i
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD j
	ab = m.G0
	e = ab - 32
	m.G0 = e
	if l3 < 2 {
		goto a
	}
	y = 16
	h = e + 24
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0+y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = ac
	k = e + y
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = ao
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = ap
	ad = base.I32_div_s(l3+-2, i(2))
	f = l0
	l = 0
c:
	z = 1
	A = l << (uint(z) % 32)
	B = A | z
	C = 20
	D = f + l*C
	n = D + C
	E = A + 2
	if E < l3 {
		goto d
	}
	o = B
	b = n
e:
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = aq
	L = 16
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(b+L)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+L)), 0, 4))) = ae
	N = 8
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(b+N)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+N)), 0, 8))) = ar
	if o <= ad {
		f = b
		l = o
		goto c
	}
	q = l1 + -20
	if b != q {
		goto f
	}
	as = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, u(b))) = as
	af = *I(p.Add(a, u(h)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = af
	at = *J(p.Add(a, u(k)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = at
a:
	m.G0 = e + 32
	return
f:
	au = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, u(b))) = au
	O = l1 + -4
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = ag
	P = l1 + -12
	av = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = av
	aw = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, u(q))) = aw
	ax = *J(p.Add(a, u(k)))
	*J(p.Add(a, u(P))) = ax
	ah = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(O))) = ah
	Q = 20
	R = base.I32_div_s(b+Q-l0, Q)
	ai = m.G0
	c = ai - 32
	m.G0 = c
	if R < 2 {
		goto b
	}
	S = i(u(R+-2) >> 1)
	T = l0 + S*20
	aa = 0
	r = b + aa
	aj = Fn36329(m, l2, T, r)
	a = m.M
	if aj == aa {
		goto b
	}
	U = 16
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(b+U)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = ak
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+U)), 0, 8))) = ay
	az = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = az
	s = r
	w = S
	x = T
	g = s
	t = w
	d = x
g:
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = aA
	V = 16
	al = *I(p.Add(a, base.MemoryEA(m, v(u(d+V)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+V)), 0, 4))) = al
	W = 8
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(d+W)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+W)), 0, 8))) = aB
	if t == 0 {
		goto h
	}
	X = i(u(t+-1) >> 1)
	Y = l0 + X*20
	am = Fn36329(m, l2, Y, c+8)
	a = m.M
	if am != 0 {
		s = d
		w = X
		x = Y
		g = s
		t = w
		d = x
		goto g
	}
h:
	aC = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(d))) = aC
	Z = 16
	an = *I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+Z)), 0, 4))) = an
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(c+Z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = aD
b:
	m.G0 = c + 32
	goto a
d:
	F = D + 40
	G = Fn36329(m, l2, n, F)
	a = m.M
	if G != 0 {
		goto i
	}
	H = n
j:
	if G != 0 {
		goto k
	}
	K = B
l:
	o = K
	b = H
	goto e
i:
	H = F
	goto j
k:
	K = E
	goto l
}
func Fn36388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ab, e, y, h, ac, k, ad, f, l, z, A, B, C, D, n, E i
	var F, G, H, K, o, b, L, ae, N, q, af, O, ag, P, ah, Q i
	var R, ai, c, S, T, r, aj, U, ak, g, s, t, w, d, x, V i
	var al, W, X, Y, am, Z, an, aa i
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD j
	ab = m.G0
	e = ab - 32
	m.G0 = e
	if l3 < 2 {
		goto a
	}
	y = 16
	h = e + 24
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0+y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = ac
	k = e + y
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = ao
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = ap
	ad = base.I32_div_s(l3+-2, i(2))
	f = l0
	l = 0
c:
	z = 1
	A = l << (uint(z) % 32)
	B = A | z
	C = 20
	D = f + l*C
	n = D + C
	E = A + 2
	if E < l3 {
		goto d
	}
	o = B
	b = n
e:
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = aq
	L = 16
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(b+L)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+L)), 0, 4))) = ae
	N = 8
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(b+N)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+N)), 0, 8))) = ar
	if o <= ad {
		f = b
		l = o
		goto c
	}
	q = l1 + -20
	if b != q {
		goto f
	}
	as = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, u(b))) = as
	af = *I(p.Add(a, u(h)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = af
	at = *J(p.Add(a, u(k)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = at
a:
	m.G0 = e + 32
	return
f:
	au = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, u(b))) = au
	O = l1 + -4
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = ag
	P = l1 + -12
	av = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = av
	aw = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, u(q))) = aw
	ax = *J(p.Add(a, u(k)))
	*J(p.Add(a, u(P))) = ax
	ah = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(O))) = ah
	Q = 20
	R = base.I32_div_s(b+Q-l0, Q)
	ai = m.G0
	c = ai - 32
	m.G0 = c
	if R < 2 {
		goto b
	}
	S = i(u(R+-2) >> 1)
	T = l0 + S*20
	aa = 0
	r = b + aa
	aj = Fn36371(m, l2, T, r)
	a = m.M
	if aj == aa {
		goto b
	}
	U = 16
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(b+U)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = ak
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+U)), 0, 8))) = ay
	az = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = az
	s = r
	w = S
	x = T
	g = s
	t = w
	d = x
g:
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = aA
	V = 16
	al = *I(p.Add(a, base.MemoryEA(m, v(u(d+V)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+V)), 0, 4))) = al
	W = 8
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(d+W)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+W)), 0, 8))) = aB
	if t == 0 {
		goto h
	}
	X = i(u(t+-1) >> 1)
	Y = l0 + X*20
	am = Fn36371(m, l2, Y, c+8)
	a = m.M
	if am != 0 {
		s = d
		w = X
		x = Y
		g = s
		t = w
		d = x
		goto g
	}
h:
	aC = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(d))) = aC
	Z = 16
	an = *I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+Z)), 0, 4))) = an
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(c+Z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = aD
b:
	m.G0 = c + 32
	goto a
d:
	F = D + 40
	G = Fn36371(m, l2, n, F)
	a = m.M
	if G != 0 {
		goto i
	}
	H = n
j:
	if G != 0 {
		goto k
	}
	K = B
l:
	o = K
	b = H
	goto e
i:
	H = F
	goto j
k:
	K = E
	goto l
}
func Fn36479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ab, e, y, h, ac, k, ad, f, l, z, A, B, C, D, n, E i
	var F, G, H, K, o, b, L, ae, N, q, af, O, ag, P, ah, Q i
	var R, ai, c, S, T, r, aj, U, ak, g, s, t, w, d, x, V i
	var al, W, X, Y, am, Z, an, aa i
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD j
	ab = m.G0
	e = ab - 32
	m.G0 = e
	if l3 < 2 {
		goto a
	}
	y = 16
	h = e + 24
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0+y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = ac
	k = e + y
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = ao
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = ap
	ad = base.I32_div_s(l3+-2, i(2))
	f = l0
	l = 0
c:
	z = 1
	A = l << (uint(z) % 32)
	B = A | z
	C = 20
	D = f + l*C
	n = D + C
	E = A + 2
	if E < l3 {
		goto d
	}
	o = B
	b = n
e:
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = aq
	L = 16
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(b+L)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+L)), 0, 4))) = ae
	N = 8
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(b+N)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+N)), 0, 8))) = ar
	if o <= ad {
		f = b
		l = o
		goto c
	}
	q = l1 + -20
	if b != q {
		goto f
	}
	as = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, u(b))) = as
	af = *I(p.Add(a, u(h)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = af
	at = *J(p.Add(a, u(k)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = at
a:
	m.G0 = e + 32
	return
f:
	au = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, u(b))) = au
	O = l1 + -4
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = ag
	P = l1 + -12
	av = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = av
	aw = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, u(q))) = aw
	ax = *J(p.Add(a, u(k)))
	*J(p.Add(a, u(P))) = ax
	ah = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(O))) = ah
	Q = 20
	R = base.I32_div_s(b+Q-l0, Q)
	ai = m.G0
	c = ai - 32
	m.G0 = c
	if R < 2 {
		goto b
	}
	S = i(u(R+-2) >> 1)
	T = l0 + S*20
	aa = 0
	r = b + aa
	aj = Fn36462(m, l2, T, r)
	a = m.M
	if aj == aa {
		goto b
	}
	U = 16
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(b+U)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = ak
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+U)), 0, 8))) = ay
	az = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = az
	s = r
	w = S
	x = T
	g = s
	t = w
	d = x
g:
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = aA
	V = 16
	al = *I(p.Add(a, base.MemoryEA(m, v(u(d+V)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+V)), 0, 4))) = al
	W = 8
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(d+W)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+W)), 0, 8))) = aB
	if t == 0 {
		goto h
	}
	X = i(u(t+-1) >> 1)
	Y = l0 + X*20
	am = Fn36462(m, l2, Y, c+8)
	a = m.M
	if am != 0 {
		s = d
		w = X
		x = Y
		g = s
		t = w
		d = x
		goto g
	}
h:
	aC = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(d))) = aC
	Z = 16
	an = *I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+Z)), 0, 4))) = an
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(c+Z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = aD
b:
	m.G0 = c + 32
	goto a
d:
	F = D + 40
	G = Fn36462(m, l2, n, F)
	a = m.M
	if G != 0 {
		goto i
	}
	H = n
j:
	if G != 0 {
		goto k
	}
	K = B
l:
	o = K
	b = H
	goto e
i:
	H = F
	goto j
k:
	K = E
	goto l
}
func Fn36520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ab, e, y, h, ac, k, ad, f, l, z, A, B, C, D, n, E i
	var F, G, H, K, o, b, L, ae, N, q, af, O, ag, P, ah, Q i
	var R, ai, c, S, T, r, aj, U, ak, g, s, t, w, d, x, V i
	var al, W, X, Y, am, Z, an, aa i
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD j
	ab = m.G0
	e = ab - 32
	m.G0 = e
	if l3 < 2 {
		goto a
	}
	y = 16
	h = e + 24
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0+y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = ac
	k = e + y
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = ao
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = ap
	ad = base.I32_div_s(l3+-2, i(2))
	f = l0
	l = 0
c:
	z = 1
	A = l << (uint(z) % 32)
	B = A | z
	C = 20
	D = f + l*C
	n = D + C
	E = A + 2
	if E < l3 {
		goto d
	}
	o = B
	b = n
e:
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = aq
	L = 16
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(b+L)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+L)), 0, 4))) = ae
	N = 8
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(b+N)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+N)), 0, 8))) = ar
	if o <= ad {
		f = b
		l = o
		goto c
	}
	q = l1 + -20
	if b != q {
		goto f
	}
	as = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, u(b))) = as
	af = *I(p.Add(a, u(h)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = af
	at = *J(p.Add(a, u(k)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = at
a:
	m.G0 = e + 32
	return
f:
	au = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, u(b))) = au
	O = l1 + -4
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = ag
	P = l1 + -12
	av = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = av
	aw = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, u(q))) = aw
	ax = *J(p.Add(a, u(k)))
	*J(p.Add(a, u(P))) = ax
	ah = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(O))) = ah
	Q = 20
	R = base.I32_div_s(b+Q-l0, Q)
	ai = m.G0
	c = ai - 32
	m.G0 = c
	if R < 2 {
		goto b
	}
	S = i(u(R+-2) >> 1)
	T = l0 + S*20
	aa = 0
	r = b + aa
	aj = Fn36503(m, l2, T, r)
	a = m.M
	if aj == aa {
		goto b
	}
	U = 16
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(b+U)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = ak
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+U)), 0, 8))) = ay
	az = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = az
	s = r
	w = S
	x = T
	g = s
	t = w
	d = x
g:
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = aA
	V = 16
	al = *I(p.Add(a, base.MemoryEA(m, v(u(d+V)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+V)), 0, 4))) = al
	W = 8
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(d+W)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+W)), 0, 8))) = aB
	if t == 0 {
		goto h
	}
	X = i(u(t+-1) >> 1)
	Y = l0 + X*20
	am = Fn36503(m, l2, Y, c+8)
	a = m.M
	if am != 0 {
		s = d
		w = X
		x = Y
		g = s
		t = w
		d = x
		goto g
	}
h:
	aC = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(d))) = aC
	Z = 16
	an = *I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+Z)), 0, 4))) = an
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(c+Z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = aD
b:
	m.G0 = c + 32
	goto a
d:
	F = D + 40
	G = Fn36503(m, l2, n, F)
	a = m.M
	if G != 0 {
		goto i
	}
	H = n
j:
	if G != 0 {
		goto k
	}
	K = B
l:
	o = K
	b = H
	goto e
i:
	H = F
	goto j
k:
	K = E
	goto l
}
func Fn36658(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var h, c, j, l, n, o, e, q, r, s, f, t, w, x, y, z i
	var A, C, D, E, F, G, g, H, d i
	h = m.G0
	c = h - 32
	m.G0 = c
	if l1 != 0 {
		goto d
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 664, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = l2
	*I(p.Add(a, u(c))) = n
	e = 0
	Fn52178(m, 3070, e, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = e
b:
	m.G0 = c + 32
	return d
d:
	if l4 == 0 {
		goto e
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	f = m.T0[s].(func(*base.Module, i) i)(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = base.B2i32(f == 0)
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))) = b(w)
	if f == 0 {
		goto c
	}
e:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == l3 {
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3<<2+i(k[18]))), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 664, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = C
	*I(p.Add(a, v(u(c))+20)) = l2
	*I(p.Add(a, v(u(c))+16)) = F
	g = 0
	Fn52178(m, 3071, g, c+16)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		d = g
		goto b
	}
a:
	return 0
c:
	d = 1
	goto b
}
func Fn37022(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, l, w, b, d, n, e, f, o, q, g, r, s, x, h, y i
	var t, j, k, z, A i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(l) <= u(c) {
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = w
	k = c + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = k
	return
d:
	Fn9770(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn37025(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = *I(p.Add(a, u(l0)))
	d = c - b
	n = d >> 2
	e = n + 1
	if 1073741824 <= u(e) {
		goto e
	}
	f = l - b
	o = f >> 1
	if u(e) < u(o) {
		goto f
	}
	q = e
g:
	if u(f) < 2147483644 {
		goto h
	}
	g = 1073741823
i:
	if 1073741824 <= u(g) {
		goto d
	}
	r = g << 2
	s = Fn9012(m, r)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = s + d
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = y
	t = h - n<<2
	if d == 0 {
		goto j
	}
	base.MemoryCopy(m, t, b, d)
j:
	*I(p.Add(a, v(u(l0))+8)) = s + r
	j = h + 4
	*I(p.Add(a, v(u(l0))+4)) = j
	*I(p.Add(a, u(l0))) = t
	if b == 0 {
		k = j
		goto b
	}
	Fn9018(m, b, f)
	a = m.M
	k = j
	goto b
f:
	q = o
	goto g
h:
	g = q
	goto i
a:
	return
}
func Fn37586(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, l, c, n, o, q, r, s, t, w, x, y, z, A, C, E i
	var F, g i
	var h, G, H, e, f d
	var J j
	_ = z
	k = 0
	l = m.G0
	c = l - 48
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(k)
	if l0 != 0 {
		goto c
	}
	h = d(0)
	e = h
	f = h
d:
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = f
	*D(p.Add(a, v(u(c))+32)) = e
	*D(p.Add(a, v(u(c))+24)) = f
	*D(p.Add(a, v(u(c))+16)) = e
	*I(p.Add(a, v(u(c))+8)) = 10888764
	w = Fn37574(m, c+8, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(w)
	g = 0
e:
	m.G0 = c + 48
	return g
a:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	y = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	if y == 0 {
		goto g
	}
	m.ExcPending = 1
	goto a
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 116, 4)))
	G = m.T0[o].(func(*base.Module, i) d)(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 120, 4)))
	H = m.T0[s].(func(*base.Module, i) d)(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	e = G
	f = H
	goto d
g:
	m.G0 = c
	z = Fn9042(m, i(J))
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn25233(m, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	g = 1
	goto e
f:
	return 0
}
func Fn37906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, O, P, s, Q, R, t, S, k, T, U, l, f, c, n, o i
	var w, g, x, e, V, b, W, X, y, z, Y, Z, h, A, q, r i
	var j, B, aa, ab, C, E, F, G, ac, ad, H, J, ae, af, K, L i
	var ag, ah d
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4)))
	if N == 1 {
		L = 0
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	s = O + P*44
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	R = *I(p.Add(a, v(u(l2))+40))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	if -1 < t {
		goto d
	}
	k = s + 4
e:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(Q+R*20)), 4, 4)))
	U = *I(p.Add(a, v(u(l2))+48))
	l = 24
	f = T + U*l
	c = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	n = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 112, 4)))
	w = -24
	g = c + (n-o)*l + w
	x = *I(p.Add(a, v(u(k))+4))
	e = c + (o^-1)*l + w
	V = m.G0
	b = V - 16
	m.G0 = b
	ag = *D(p.Add(a, u(l2)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = ag
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*D(p.Add(a, u(b))) = ah
	W = Fn29370(m, b+8, b)
	a = m.M
	if W == n {
		y = n
		goto f
	}
	X = Fn38176(m, l2, e)
	a = m.M
	y = X
f:
	m.G0 = b + 16
	if y == 0 {
		goto g
	}
	z = -24
	Y = base.I32_div_s(x-c, z)
	Z = base.I32_rem_u_s(o+1, Y+-1)
	h = c + (0-Z)*24
	A = h + z
	q = h
h:
	r = q + -24
	if r != x {
		goto i
	}
	j = c
j:
	if j != h {
		goto k
	}
	E = h
l:
	F = E + -24
	G = Fn38174(m, g, l2, f)
	a = m.M
	ac = Fn38174(m, g, l2, F)
	a = m.M
	if G*ac == -1 {
		H = G
		goto m
	}
	ad = Fn29558(m, e, F, f)
	a = m.M
	H = ad
m:
	return base.B2i32(H == -1)
a:
	return L
d:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 28, 4)))
	k = S + t*24
	goto e
g:
	J = Fn38174(m, g, l2, f)
	a = m.M
	ae = Fn38174(m, g, l2, e)
	a = m.M
	if J*ae == -1 {
		K = J
		goto n
	}
	af = Fn38175(m, l2, e, f)
	a = m.M
	K = af
n:
	L = base.B2i32(K == -1)
	goto a
b:
	E = C
	goto l
o:
	C = r
	goto b
i:
	ab = Fn29294(m, A, q+-48)
	a = m.M
	if ab != 0 {
		q = r
		goto h
	}
	goto o
c:
	C = j + 0
	goto b
k:
	B = j + -24
	aa = Fn29294(m, A, B)
	a = m.M
	if aa != 0 {
		j = B
		goto j
	}
	goto c
	goto c
}
func Fn38168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, O, P, s, Q, R, t, S, k, T, U, l, f, c, n, o i
	var w, g, x, e, V, b, W, X, y, z, Y, Z, h, A, q, r i
	var j, B, aa, ab, C, E, F, G, ac, ad, H, J, ae, af, K, L i
	var ag, ah d
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4)))
	if N == 1 {
		L = 0
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	s = O + P*44
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	R = *I(p.Add(a, v(u(l2))+40))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	if -1 < t {
		goto d
	}
	k = s + 4
e:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(Q+R*20)), 4, 4)))
	U = *I(p.Add(a, v(u(l2))+48))
	l = 24
	f = T + U*l
	c = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	n = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 112, 4)))
	w = -24
	g = c + (n-o)*l + w
	x = *I(p.Add(a, v(u(k))+4))
	e = c + (o^-1)*l + w
	V = m.G0
	b = V - 16
	m.G0 = b
	ag = *D(p.Add(a, u(l2)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = ag
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*D(p.Add(a, u(b))) = ah
	W = Fn29370(m, b+8, b)
	a = m.M
	if W == n {
		y = n
		goto f
	}
	X = Fn38176(m, l2, e)
	a = m.M
	y = X
f:
	m.G0 = b + 16
	if y == 0 {
		goto g
	}
	z = -24
	Y = base.I32_div_s(x-c, z)
	Z = base.I32_rem_u_s(o+1, Y+-1)
	h = c + (0-Z)*24
	A = h + z
	q = h
h:
	r = q + -24
	if r != x {
		goto i
	}
	j = c
j:
	if j != h {
		goto k
	}
	E = h
l:
	F = E + -24
	G = Fn38174(m, g, l2, f)
	a = m.M
	ac = Fn38174(m, g, l2, F)
	a = m.M
	if G*ac == -1 {
		H = G
		goto m
	}
	ad = Fn29558(m, e, F, f)
	a = m.M
	H = ad
m:
	return base.B2i32(H == -1)
a:
	return L
d:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 28, 4)))
	k = S + t*24
	goto e
g:
	J = Fn38174(m, g, l2, f)
	a = m.M
	ae = Fn38174(m, g, l2, e)
	a = m.M
	if J*ae == -1 {
		K = J
		goto n
	}
	af = Fn38175(m, l2, e, f)
	a = m.M
	K = af
n:
	L = base.B2i32(K == -1)
	goto a
b:
	E = C
	goto l
o:
	C = r
	goto b
i:
	ab = Fn29294(m, A, q+-48)
	a = m.M
	if ab != 0 {
		q = r
		goto h
	}
	goto o
c:
	C = j + 0
	goto b
k:
	B = j + -24
	aa = Fn29294(m, A, B)
	a = m.M
	if aa != 0 {
		j = B
		goto j
	}
	goto c
	goto c
}
func Fn38475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, S, T, t, U, V, w, W, n, X, Y, o, f, d, q, x i
	var g, y, h, Z, z, e, A, aa, B, ab, ac, k, C, r, s, l i
	var D, ad, ae, E, F, G, af, b, H, K, ag, ah, L, ai, c, N i
	var O, aj, ak, P, Q i
	var al, am, an, ao j
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4)))
	if R == 1 {
		Q = 0
		goto a
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	t = S + T*44
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	V = *I(p.Add(a, v(u(l2))+40))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	if -1 < w {
		goto d
	}
	n = t + 4
e:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(U+V*20)), 4, 4)))
	Y = *I(p.Add(a, v(u(l2))+48))
	o = 24
	f = X + Y*o
	d = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 112, 4)))
	x = -24
	g = d + (0-q)*o + x
	y = *I(p.Add(a, v(u(n))+4))
	h = d + (q^-1)*o + x
	Z = m.G0
	z = 32
	e = Z - z
	m.G0 = e
	A = e + 16
	Fn29877(m, l2, A)
	a = m.M
	Fn29839(m, h, e)
	a = m.M
	aa = Fn29840(m, A, e)
	a = m.M
	m.G0 = e + z
	if aa == 0 {
		goto f
	}
	B = -24
	ab = base.I32_div_s(y-d, B)
	ac = base.I32_rem_u_s(q+1, ab+-1)
	k = d + (0-ac)*24
	C = k + B
	r = k
g:
	s = r + -24
	if s != y {
		goto h
	}
	l = d
i:
	if l != k {
		goto j
	}
	F = k
k:
	G = F + -24
	af = m.G0
	b = af - 16
	m.G0 = b
	H = 8
	al = *J(p.Add(a, base.MemoryEA(m, v(u(l3+H)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+H)), 0, 8))) = al
	am = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = am
	K = Fn38480(m, b, g, l2, f)
	a = m.M
	ag = Fn38480(m, b, g, l2, G)
	a = m.M
	if K*ag == -1 {
		L = K
		goto l
	}
	ah = Fn30039(m, b, h, G, f)
	a = m.M
	L = ah
l:
	m.G0 = b + 16
	return base.B2i32(L == -1)
a:
	return Q
d:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 28, 4)))
	n = W + w*24
	goto e
f:
	ai = m.G0
	c = ai - 16
	m.G0 = c
	N = 8
	an = *J(p.Add(a, base.MemoryEA(m, v(u(l3+N)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+N)), 0, 8))) = an
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = ao
	O = Fn38480(m, c, g, l2, f)
	a = m.M
	aj = Fn38480(m, c, g, l2, h)
	a = m.M
	if O*aj == -1 {
		P = O
		goto m
	}
	ak = Fn38481(m, c, l2, h, f)
	a = m.M
	P = ak
m:
	m.G0 = c + 16
	Q = base.B2i32(P == -1)
	goto a
b:
	F = E
	goto k
n:
	E = s
	goto b
h:
	ae = Fn29296(m, C, r+-48)
	a = m.M
	if ae != 0 {
		r = s
		goto g
	}
	goto n
c:
	E = l + 0
	goto b
j:
	D = l + -24
	ad = Fn29296(m, C, D)
	a = m.M
	if ad != 0 {
		l = D
		goto i
	}
	goto c
	goto c
}
func Fn38529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, S, T, t, U, V, w, W, n, X, Y, o, f, d, q, x i
	var g, y, h, Z, z, e, A, aa, B, ab, ac, k, C, r, s, l i
	var D, ad, ae, E, F, G, af, b, H, K, ag, ah, L, ai, c, N i
	var O, aj, ak, P, Q i
	var al, am, an, ao j
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4)))
	if R == 1 {
		Q = 0
		goto a
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	t = S + T*44
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	V = *I(p.Add(a, v(u(l2))+40))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	if -1 < w {
		goto d
	}
	n = t + 4
e:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(U+V*20)), 4, 4)))
	Y = *I(p.Add(a, v(u(l2))+48))
	o = 24
	f = X + Y*o
	d = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 112, 4)))
	x = -24
	g = d + (0-q)*o + x
	y = *I(p.Add(a, v(u(n))+4))
	h = d + (q^-1)*o + x
	Z = m.G0
	z = 32
	e = Z - z
	m.G0 = e
	A = e + 16
	Fn29877(m, l2, A)
	a = m.M
	Fn29839(m, h, e)
	a = m.M
	aa = Fn29840(m, A, e)
	a = m.M
	m.G0 = e + z
	if aa == 0 {
		goto f
	}
	B = -24
	ab = base.I32_div_s(y-d, B)
	ac = base.I32_rem_u_s(q+1, ab+-1)
	k = d + (0-ac)*24
	C = k + B
	r = k
g:
	s = r + -24
	if s != y {
		goto h
	}
	l = d
i:
	if l != k {
		goto j
	}
	F = k
k:
	G = F + -24
	af = m.G0
	b = af - 16
	m.G0 = b
	H = 8
	al = *J(p.Add(a, base.MemoryEA(m, v(u(l3+H)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+H)), 0, 8))) = al
	am = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = am
	K = Fn38480(m, b, g, l2, f)
	a = m.M
	ag = Fn38480(m, b, g, l2, G)
	a = m.M
	if K*ag == -1 {
		L = K
		goto l
	}
	ah = Fn30039(m, b, h, G, f)
	a = m.M
	L = ah
l:
	m.G0 = b + 16
	return base.B2i32(L == -1)
a:
	return Q
d:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 28, 4)))
	n = W + w*24
	goto e
f:
	ai = m.G0
	c = ai - 16
	m.G0 = c
	N = 8
	an = *J(p.Add(a, base.MemoryEA(m, v(u(l3+N)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+N)), 0, 8))) = an
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = ao
	O = Fn38480(m, c, g, l2, f)
	a = m.M
	aj = Fn38480(m, c, g, l2, h)
	a = m.M
	if O*aj == -1 {
		P = O
		goto m
	}
	ak = Fn38481(m, c, l2, h, f)
	a = m.M
	P = ak
m:
	m.G0 = c + 16
	Q = base.B2i32(P == -1)
	goto a
b:
	F = E
	goto k
n:
	E = s
	goto b
h:
	ae = Fn29296(m, C, r+-48)
	a = m.M
	if ae != 0 {
		r = s
		goto g
	}
	goto n
c:
	E = l + 0
	goto b
j:
	D = l + -24
	ad = Fn29296(m, C, D)
	a = m.M
	if ad != 0 {
		l = D
		goto i
	}
	goto c
	goto c
}
func Fn38840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var W, g, c, X, b, Y, h, Z, aa, j, k, l, ab, ac, n, o i
	var q, ad, ae, r, s, af, t, w, ag, x, ah, d, y, z, A, ai i
	var aj, B, C, D, ak, al, E, F, am, G, H, an, J, ao, e, K i
	var L, N, ap, aq, O, P, Q, ar, as, R, S, at, T, U, au, V i
	var av, f i
	W = m.G0
	g = 160
	c = W - g
	m.G0 = c
	X = m.G0
	b = X - g
	m.G0 = b
	Y = Fn38839(m, l1, l0)
	a = m.M
	h = Fn38839(m, l2, l1)
	a = m.M
	if Y != 0 {
		goto i
	}
	if h == 0 {
		goto a
	}
	base.MemoryCopy(m, b, l1, i(160))
	base.MemoryCopy(m, l1, l2, i(160))
	base.MemoryCopy(m, l2, b, i(160))
	Z = Fn38839(m, l1, l0)
	a = m.M
	if Z == 0 {
		goto a
	}
	base.MemoryCopy(m, b, l0, i(160))
	base.MemoryCopy(m, l0, l1, i(160))
	base.MemoryCopy(m, l1, b, i(160))
a:
	m.G0 = b + 160
	j = 100
	k = l3 + j
	l = l2 + j
	ab = Fn29683(m, k, l)
	a = m.M
	if ab == 0 {
		goto j
	}
	d = 1
b:
	if d == 0 {
		goto c
	}
	base.MemoryCopy(m, c, l2, i(160))
	base.MemoryCopy(m, l2, l3, i(160))
	base.MemoryCopy(m, l3, c, i(160))
	y = 100
	z = l2 + y
	A = l1 + y
	ai = Fn29683(m, z, A)
	a = m.M
	if ai == 0 {
		goto k
	}
	e = 1
d:
	if e == 0 {
		goto c
	}
	base.MemoryCopy(m, c, l1, i(160))
	base.MemoryCopy(m, l1, l2, i(160))
	base.MemoryCopy(m, l2, c, i(160))
	K = 100
	L = l1 + K
	N = l0 + K
	ap = Fn29683(m, L, N)
	a = m.M
	if ap == 0 {
		goto l
	}
	f = 1
e:
	if f == 0 {
		goto c
	}
	base.MemoryCopy(m, c, l0, i(160))
	base.MemoryCopy(m, l0, l1, i(160))
	base.MemoryCopy(m, l1, c, i(160))
c:
	m.G0 = c + 160
	return
i:
	if h != 0 {
		base.MemoryCopy(m, b, l0, i(160))
		base.MemoryCopy(m, l0, l2, i(160))
		base.MemoryCopy(m, l2, b, i(160))
		goto a
	}
	base.MemoryCopy(m, b, l0, i(160))
	base.MemoryCopy(m, l0, l1, i(160))
	base.MemoryCopy(m, l1, b, i(160))
	aa = Fn38839(m, l2, l1)
	a = m.M
	if aa == 0 {
		goto a
	}
	base.MemoryCopy(m, b, l1, i(160))
	base.MemoryCopy(m, l1, l2, i(160))
	base.MemoryCopy(m, l2, b, i(160))
	goto a
j:
	ac = Fn29684(m, k, l)
	a = m.M
	if ac == 0 {
		d = 0
		goto b
	}
	n = 120
	o = l3 + n
	q = l2 + n
	ad = Fn29687(m, o, q)
	a = m.M
	if ad == 0 {
		goto f
	}
	ae = Fn29651(m, l3, l2)
	a = m.M
	if ae == 0 {
		goto f
	}
	r = -1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 96, 4)))
	if 5 < u(s) {
		t = r
		goto m
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(s<<2)), 10889172, 4)))
	t = af
m:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4)))
	if 5 < u(w) {
		x = r
		goto n
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(w<<2)), 10889172, 4)))
	x = ag
n:
	d = base.B2i32(t < x)
	goto b
f:
	ah = Fn29606(m, o, q)
	a = m.M
	d = ah
	goto b
k:
	aj = Fn29684(m, z, A)
	a = m.M
	if aj == 0 {
		e = 0
		goto d
	}
	B = 120
	C = l2 + B
	D = l1 + B
	ak = Fn29687(m, C, D)
	a = m.M
	if ak == 0 {
		goto g
	}
	al = Fn29651(m, l2, l1)
	a = m.M
	if al == 0 {
		goto g
	}
	E = -1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4)))
	if 5 < u(F) {
		G = E
		goto o
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(F<<2)), 10889172, 4)))
	G = am
o:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	if 5 < u(H) {
		J = E
		goto p
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(H<<2)), 10889172, 4)))
	J = an
p:
	e = base.B2i32(G < J)
	goto d
g:
	ao = Fn29606(m, C, D)
	a = m.M
	e = ao
	goto d
l:
	aq = Fn29684(m, L, N)
	a = m.M
	if aq == 0 {
		f = 0
		goto e
	}
	O = 120
	P = l1 + O
	Q = l0 + O
	ar = Fn29687(m, P, Q)
	a = m.M
	if ar == 0 {
		goto h
	}
	as = Fn29651(m, l1, l0)
	a = m.M
	if as == 0 {
		goto h
	}
	R = -1
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	if 5 < u(S) {
		T = R
		goto q
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(S<<2)), 10889172, 4)))
	T = at
q:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if 5 < u(U) {
		V = R
		goto r
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(U<<2)), 10889172, 4)))
	V = au
r:
	f = base.B2i32(T < V)
	goto e
h:
	av = Fn29606(m, P, Q)
	a = m.M
	f = av
	goto e
}
func Fn39090(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var W, g, c, X, b, Y, h, Z, aa, j, k, l, ab, ac, n, o i
	var q, ad, ae, r, s, af, t, w, ag, x, ah, d, y, z, A, ai i
	var aj, B, C, D, ak, al, E, F, am, G, H, an, J, ao, e, K i
	var L, N, ap, aq, O, P, Q, ar, as, R, S, at, T, U, au, V i
	var av, f i
	W = m.G0
	g = 160
	c = W - g
	m.G0 = c
	X = m.G0
	b = X - g
	m.G0 = b
	Y = Fn39089(m, l1, l0)
	a = m.M
	h = Fn39089(m, l2, l1)
	a = m.M
	if Y != 0 {
		goto i
	}
	if h == 0 {
		goto a
	}
	base.MemoryCopy(m, b, l1, i(160))
	base.MemoryCopy(m, l1, l2, i(160))
	base.MemoryCopy(m, l2, b, i(160))
	Z = Fn39089(m, l1, l0)
	a = m.M
	if Z == 0 {
		goto a
	}
	base.MemoryCopy(m, b, l0, i(160))
	base.MemoryCopy(m, l0, l1, i(160))
	base.MemoryCopy(m, l1, b, i(160))
a:
	m.G0 = b + 160
	j = 100
	k = l3 + j
	l = l2 + j
	ab = Fn29683(m, k, l)
	a = m.M
	if ab == 0 {
		goto j
	}
	d = 1
b:
	if d == 0 {
		goto c
	}
	base.MemoryCopy(m, c, l2, i(160))
	base.MemoryCopy(m, l2, l3, i(160))
	base.MemoryCopy(m, l3, c, i(160))
	y = 100
	z = l2 + y
	A = l1 + y
	ai = Fn29683(m, z, A)
	a = m.M
	if ai == 0 {
		goto k
	}
	e = 1
d:
	if e == 0 {
		goto c
	}
	base.MemoryCopy(m, c, l1, i(160))
	base.MemoryCopy(m, l1, l2, i(160))
	base.MemoryCopy(m, l2, c, i(160))
	K = 100
	L = l1 + K
	N = l0 + K
	ap = Fn29683(m, L, N)
	a = m.M
	if ap == 0 {
		goto l
	}
	f = 1
e:
	if f == 0 {
		goto c
	}
	base.MemoryCopy(m, c, l0, i(160))
	base.MemoryCopy(m, l0, l1, i(160))
	base.MemoryCopy(m, l1, c, i(160))
c:
	m.G0 = c + 160
	return
i:
	if h != 0 {
		base.MemoryCopy(m, b, l0, i(160))
		base.MemoryCopy(m, l0, l2, i(160))
		base.MemoryCopy(m, l2, b, i(160))
		goto a
	}
	base.MemoryCopy(m, b, l0, i(160))
	base.MemoryCopy(m, l0, l1, i(160))
	base.MemoryCopy(m, l1, b, i(160))
	aa = Fn39089(m, l2, l1)
	a = m.M
	if aa == 0 {
		goto a
	}
	base.MemoryCopy(m, b, l1, i(160))
	base.MemoryCopy(m, l1, l2, i(160))
	base.MemoryCopy(m, l2, b, i(160))
	goto a
j:
	ac = Fn29684(m, k, l)
	a = m.M
	if ac == 0 {
		d = 0
		goto b
	}
	n = 120
	o = l3 + n
	q = l2 + n
	ad = Fn29687(m, o, q)
	a = m.M
	if ad == 0 {
		goto f
	}
	ae = Fn30112(m, l3, l2)
	a = m.M
	if ae == 0 {
		goto f
	}
	r = -1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 96, 4)))
	if 5 < u(s) {
		t = r
		goto m
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(s<<2)), 10889172, 4)))
	t = af
m:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4)))
	if 5 < u(w) {
		x = r
		goto n
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(w<<2)), 10889172, 4)))
	x = ag
n:
	d = base.B2i32(t < x)
	goto b
f:
	ah = Fn29606(m, o, q)
	a = m.M
	d = ah
	goto b
k:
	aj = Fn29684(m, z, A)
	a = m.M
	if aj == 0 {
		e = 0
		goto d
	}
	B = 120
	C = l2 + B
	D = l1 + B
	ak = Fn29687(m, C, D)
	a = m.M
	if ak == 0 {
		goto g
	}
	al = Fn30112(m, l2, l1)
	a = m.M
	if al == 0 {
		goto g
	}
	E = -1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4)))
	if 5 < u(F) {
		G = E
		goto o
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(F<<2)), 10889172, 4)))
	G = am
o:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	if 5 < u(H) {
		J = E
		goto p
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(H<<2)), 10889172, 4)))
	J = an
p:
	e = base.B2i32(G < J)
	goto d
g:
	ao = Fn29606(m, C, D)
	a = m.M
	e = ao
	goto d
l:
	aq = Fn29684(m, L, N)
	a = m.M
	if aq == 0 {
		f = 0
		goto e
	}
	O = 120
	P = l1 + O
	Q = l0 + O
	ar = Fn29687(m, P, Q)
	a = m.M
	if ar == 0 {
		goto h
	}
	as = Fn30112(m, l1, l0)
	a = m.M
	if as == 0 {
		goto h
	}
	R = -1
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	if 5 < u(S) {
		T = R
		goto q
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(S<<2)), 10889172, 4)))
	T = at
q:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if 5 < u(U) {
		V = R
		goto r
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(U<<2)), 10889172, 4)))
	V = au
r:
	f = base.B2i32(T < V)
	goto e
h:
	av = Fn29606(m, P, Q)
	a = m.M
	f = av
	goto e
}
func Fn39296(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, c, d, o, j, q, e, k, r, s, t, w, x, f, y, z i
	var A, l, C, D, E, g, F, G, n, H i
	if l1 < l2 {
		goto b
	}
	h = l1
c:
	c = l1
	d = l1 * 24
d:
	if h == c {
		goto e
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if o == 7 {
		goto a
	}
	j = *I(p.Add(a, u(l0)))
	if -1 < c {
		goto f
	}
	e = j + 4
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if k == r {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+4))
	t = *I(p.Add(a, v(u(l0))+16))
	w = Fn29357(m, k, s, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto h
	}
	if w < 1 {
		goto i
	}
	f = *I(p.Add(a, v(u(l0))+12))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if 247 < u((y+-58)&255) {
		l = f
		goto j
	}
	z = 50
	*B(p.Add(a, u(f))) = b(z)
	A = *I(p.Add(a, v(u(l0))+12))
	l = A
j:
	C = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 9, 1))) = b(C)
	D = *I(p.Add(a, v(u(l0))+20))
	g = D | 5
k:
	*I(p.Add(a, v(u(l0))+20)) = g
	if g == 7 {
		n = 1
		goto l
	}
	F = *I(p.Add(a, v(u(l0))+12))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 9, 1))))
	n = G
l:
	H = n & 1
	*B(p.Add(a, v(u(l0))+8)) = b(H)
a:
	c = c + 1
	d = d + 24
	goto d
b:
	h = l2
	goto c
e:
	return
f:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 28, 4)))
	e = q + d
	goto g
i:
	E = *I(p.Add(a, v(u(l0))+20))
	g = E | 2
	goto k
h:
	return
}
func Fn39344(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, c, d, o, j, q, e, k, r, s, t, w, x, f, y, z i
	var A, l, C, D, E, g, F, G, n, H i
	if l1 < l2 {
		goto b
	}
	h = l1
c:
	c = l1
	d = l1 * 24
d:
	if h == c {
		goto e
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if o == 7 {
		goto a
	}
	j = *I(p.Add(a, u(l0)))
	if -1 < c {
		goto f
	}
	e = j + 4
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if k == r {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+4))
	t = *I(p.Add(a, v(u(l0))+16))
	w = Fn30703(m, k, s, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto h
	}
	if w < 1 {
		goto i
	}
	f = *I(p.Add(a, v(u(l0))+12))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if 247 < u((y+-58)&255) {
		l = f
		goto j
	}
	z = 50
	*B(p.Add(a, u(f))) = b(z)
	A = *I(p.Add(a, v(u(l0))+12))
	l = A
j:
	C = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 9, 1))) = b(C)
	D = *I(p.Add(a, v(u(l0))+20))
	g = D | 5
k:
	*I(p.Add(a, v(u(l0))+20)) = g
	if g == 7 {
		n = 1
		goto l
	}
	F = *I(p.Add(a, v(u(l0))+12))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 9, 1))))
	n = G
l:
	H = n & 1
	*B(p.Add(a, v(u(l0))+8)) = b(H)
a:
	c = c + 1
	d = d + 24
	goto d
b:
	h = l2
	goto c
e:
	return
f:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 28, 4)))
	e = q + d
	goto g
i:
	E = *I(p.Add(a, v(u(l0))+20))
	g = E | 2
	goto k
h:
	return
}
func Fn39484(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, c, d, o, j, q, e, k, r, s, t, w, x, f, y, z i
	var A, l, C, D, E, g, F, G, n, H i
	if l1 < l2 {
		goto b
	}
	h = l1
c:
	c = l1
	d = l1 * 24
d:
	if h == c {
		goto e
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if o == 7 {
		goto a
	}
	j = *I(p.Add(a, u(l0)))
	if -1 < c {
		goto f
	}
	e = j + 4
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if k == r {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+4))
	t = *I(p.Add(a, v(u(l0))+16))
	w = Fn30711(m, k, s, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto h
	}
	if w < 1 {
		goto i
	}
	f = *I(p.Add(a, v(u(l0))+12))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if 247 < u((y+-58)&255) {
		l = f
		goto j
	}
	z = 50
	*B(p.Add(a, u(f))) = b(z)
	A = *I(p.Add(a, v(u(l0))+12))
	l = A
j:
	C = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 9, 1))) = b(C)
	D = *I(p.Add(a, v(u(l0))+20))
	g = D | 5
k:
	*I(p.Add(a, v(u(l0))+20)) = g
	if g == 7 {
		n = 1
		goto l
	}
	F = *I(p.Add(a, v(u(l0))+12))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 9, 1))))
	n = G
l:
	H = n & 1
	*B(p.Add(a, v(u(l0))+8)) = b(H)
a:
	c = c + 1
	d = d + 24
	goto d
b:
	h = l2
	goto c
e:
	return
f:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 28, 4)))
	e = q + d
	goto g
i:
	E = *I(p.Add(a, v(u(l0))+20))
	g = E | 2
	goto k
h:
	return
}
func Fn39616(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, c, d, o, j, q, e, k, r, s, t, w, x, f, y, z i
	var A, l, C, D, E, g, F, G, n, H i
	if l1 < l2 {
		goto b
	}
	h = l1
c:
	c = l1
	d = l1 * 24
d:
	if h == c {
		goto e
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if o == 7 {
		goto a
	}
	j = *I(p.Add(a, u(l0)))
	if -1 < c {
		goto f
	}
	e = j + 4
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if k == r {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+4))
	t = *I(p.Add(a, v(u(l0))+16))
	w = Fn30373(m, k, s, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto h
	}
	if w < 1 {
		goto i
	}
	f = *I(p.Add(a, v(u(l0))+12))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if 247 < u((y+-58)&255) {
		l = f
		goto j
	}
	z = 50
	*B(p.Add(a, u(f))) = b(z)
	A = *I(p.Add(a, v(u(l0))+12))
	l = A
j:
	C = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 9, 1))) = b(C)
	D = *I(p.Add(a, v(u(l0))+20))
	g = D | 5
k:
	*I(p.Add(a, v(u(l0))+20)) = g
	if g == 7 {
		n = 1
		goto l
	}
	F = *I(p.Add(a, v(u(l0))+12))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 9, 1))))
	n = G
l:
	H = n & 1
	*B(p.Add(a, v(u(l0))+8)) = b(H)
a:
	c = c + 1
	d = d + 24
	goto d
b:
	h = l2
	goto c
e:
	return
f:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 28, 4)))
	e = q + d
	goto g
i:
	E = *I(p.Add(a, v(u(l0))+20))
	g = E | 2
	goto k
h:
	return
}
func Fn40150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) float64 {
	a := m.M
	var ai, C, e, aj, f, ak, O, g, al, P, E, am, an, Q, h, R i
	var ao, S, b, T, U, ap, o, F, aq, ar, q, G, as, at, r, H i
	var au i
	var av, aw, ax, ay, s, az, aA, aB, aC, aD, aE, aF, aG, aH, I, V d
	var K, W, L, aI, aJ, X, aK, Y, Z, aa, aL, ab, ac, ad, aM, aN d
	var aO, aP, t, aQ, w, x, aR, aS, aT, aU, l, ae, c, aV, y, z d
	var aW, aX, aY, aZ, n, a0, A, B, a1, a2, a3, a4, k, af, ag, ah d
	var N d
	ai = m.G0
	C = 32
	e = ai - C
	m.G0 = e
	aj = m.G0
	f = aj - C
	m.G0 = f
	av = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8))) = av
	aw = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, v(u(f))+16)) = aw
	ax = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(a, v(u(f))+8)) = ax
	ay = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, u(f))) = ay
	s = Fn40158(m, f+24, f+16, f+8, f)
	a = m.M
	m.G0 = f + C
	ak = m.G0
	O = 32
	g = ak - O
	m.G0 = g
	az = *D(p.Add(a, u(l2)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8))) = az
	aA = *D(p.Add(a, v(u(l2))+8))
	*D(p.Add(a, v(u(g))+16)) = aA
	aB = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*D(p.Add(a, v(u(g))+8)) = aB
	aC = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*D(p.Add(a, u(g))) = aC
	aD = Fn40158(m, g+24, g+16, g+8, g)
	a = m.M
	m.G0 = g + O
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = aD
	*J(p.Add(a, v(u(e))+8)) = 0
	al = m.G0
	P = 16
	E = al - P
	m.G0 = E
	am = Fn29441(m, e+24, e+8, E+15)
	a = m.M
	m.G0 = E + P
	if am != 0 {
		N = s
		goto d
	}
	an = m.G0
	Q = 32
	h = an - Q
	m.G0 = h
	aE = *D(p.Add(a, u(l3)))
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8))) = aE
	aF = *D(p.Add(a, v(u(l3))+8))
	*D(p.Add(a, v(u(h))+16)) = aF
	aG = *D(p.Add(a, u(l1)))
	*D(p.Add(a, v(u(h))+8)) = aG
	aH = *D(p.Add(a, v(u(l1))+8))
	*D(p.Add(a, u(h))) = aH
	I = Fn40158(m, h+24, h+16, h+8, h)
	a = m.M
	m.G0 = h + Q
	R = e + 8
	ao = m.G0
	S = 64
	b = ao - S
	m.G0 = b
	V = *D(p.Add(a, u(l2)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = V
	K = *D(p.Add(a, v(u(l2))+8))
	*D(p.Add(a, v(u(b))+48)) = K
	W = *D(p.Add(a, u(l3)))
	*D(p.Add(a, v(u(b))+40)) = W
	L = *D(p.Add(a, v(u(l3))+8))
	*D(p.Add(a, v(u(b))+32)) = L
	aI = *D(p.Add(a, u(l1)))
	*D(p.Add(a, v(u(b))+24)) = aI
	aJ = *D(p.Add(a, v(u(l1))+8))
	*D(p.Add(a, v(u(b))+16)) = aJ
	X = Fn11986(m, K)
	a = m.M
	aK = Fn11987(m, L)
	a = m.M
	Y = base.F64_sub(W, V)
	Z = Fn11986(m, Y)
	a = m.M
	aa = Fn11986(m, L)
	a = m.M
	aL = Fn11987(m, K)
	a = m.M
	ab = Fn11987(m, Y)
	a = m.M
	ac = base.F64_mul(X, aK)
	ad = base.F64_mul(aL, aa)
	aM = Fn11981(m, base.F64_mul(X, ab), base.F64_sub(base.F64_mul(Z, ac), ad))
	a = m.M
	T = b + 24
	U = b + 16
	Fn40152(m, b, b+56, b+48, T, U)
	a = m.M
	aN = *D(p.Add(a, u(b)))
	Fn40152(m, b, b+40, b+32, T, U)
	a = m.M
	aO = *D(p.Add(a, u(b)))
	*D(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 8))) = base.F64_sub(aO, base.F64_add(aM, d(-3.141592653589793)))
	aP = Fn11981(m, base.F64_mul(ab, aa), base.F64_sub(ac, base.F64_mul(ad, Z)))
	a = m.M
	*D(p.Add(a, u(R))) = base.F64_sub(aN, aP)
	m.G0 = b + S
	t = *D(p.Add(a, v(u(e))+16))
	ap = m.G0
	o = ap - 16
	m.G0 = o
	F = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(t))>>32)) & 2147483647
	if 1072243195 < u(F) {
		goto f
	}
	if u(F) < 1044816030 {
		l = d(1)
		goto a
	}
	aQ = Fn11982(m, t, d(0))
	a = m.M
	l = aQ
a:
	m.G0 = o + 16
	ae = *D(p.Add(a, v(u(e))+24))
	c = *D(p.Add(a, v(u(e))+8))
	ar = m.G0
	q = ar - 16
	m.G0 = q
	G = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(G) {
		goto g
	}
	if u(G) < 1044816030 {
		n = d(1)
		goto b
	}
	aV = Fn11982(m, c, d(0))
	a = m.M
	n = aV
b:
	m.G0 = q + 16
	if base.F64_gt(base.F64_div(base.F64_mul(s, n), ae), d(0)) == 0 {
		goto e
	}
	if base.F64_gt(base.F64_div(base.F64_mul(I, l), ae), d(0)) == 0 {
		goto e
	}
	at = m.G0
	r = at - 16
	m.G0 = r
	H = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(H) {
		goto h
	}
	if u(H) < 1045430272 {
		k = c
		goto c
	}
	a0 = Fn11985(m, c, d(0), 0)
	a = m.M
	k = a0
c:
	m.G0 = r + 16
	af = base.F64_mul(s, k)
	ag = base.F64_mul(af, base.F64_sub(k, af))
	N = base.F64_div(ag, base.F64_add(base.F64_sqrt(base.F64_sub(d(0.25), ag)), d(0.5)))
d:
	m.G0 = e + 32
	return N
f:
	if !(u(F) < 2146435072) {
		l = base.F64_sub(t, t)
		goto a
	}
	aq = Fn11984(m, t, o)
	a = m.M
	w = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	x = *D(p.Add(a, u(o)))
	switch aq & 3 {
	default:
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	}
	aR = Fn11982(m, x, w)
	a = m.M
	l = aR
	goto a
k:
	aU = Fn11985(m, x, w, 1)
	a = m.M
	l = aU
	goto a
j:
	aT = Fn11982(m, x, w)
	a = m.M
	l = base.F64_neg(aT)
	goto a
i:
	aS = Fn11985(m, x, w, 1)
	a = m.M
	l = base.F64_neg(aS)
	goto a
e:
	if base.F64_lt(I, s) != 0 {
		goto l
	}
	ah = s
m:
	N = ah
	goto d
g:
	if !(u(G) < 2146435072) {
		n = base.F64_sub(c, c)
		goto b
	}
	as = Fn11984(m, c, q)
	a = m.M
	y = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	z = *D(p.Add(a, u(q)))
	switch as & 3 {
	default:
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	}
	aW = Fn11982(m, z, y)
	a = m.M
	n = aW
	goto b
p:
	aZ = Fn11985(m, z, y, 1)
	a = m.M
	n = aZ
	goto b
o:
	aY = Fn11982(m, z, y)
	a = m.M
	n = base.F64_neg(aY)
	goto b
n:
	aX = Fn11985(m, z, y, 1)
	a = m.M
	n = base.F64_neg(aX)
	goto b
h:
	if !(u(H) < 2146435072) {
		k = base.F64_sub(c, c)
		goto c
	}
	au = Fn11984(m, c, r)
	a = m.M
	A = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	B = *D(p.Add(a, u(r)))
	switch au & 3 {
	default:
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	}
	a1 = Fn11985(m, B, A, 1)
	a = m.M
	k = a1
	goto c
s:
	a4 = Fn11982(m, B, A)
	a = m.M
	k = base.F64_neg(a4)
	goto c
r:
	a3 = Fn11985(m, B, A, 1)
	a = m.M
	k = base.F64_neg(a3)
	goto c
q:
	a2 = Fn11982(m, B, A)
	a = m.M
	k = a2
	goto c
l:
	ah = I
	goto m
}
func Fn40369(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var A, b, B, e, c, f, k, C, l, g, E, n, o, h i
	var F, G, q, H, K, r, j, L, N, s, O, P, t, w, x, Q d
	var R, y, S, T, z d
	A = m.G0
	b = A - 16
	m.G0 = b
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	e = *I(p.Add(a, v(u(l1))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
	F = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	G = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	q = base.F64_sub(F, G)
	H = *D(p.Add(a, v(u(l0))+8))
	K = *D(p.Add(a, v(u(e))+8))
	r = base.F64_sub(H, K)
	c = e + 40
	f = e
	j = base.F64_add(base.F64_mul(q, q), base.F64_add(base.F64_mul(r, r), d(0)))
b:
	k = c + -16
	if k == B {
		h = f
		goto a
	}
	L = *D(p.Add(a, v(u(l0))+16))
	N = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	s = base.F64_sub(L, N)
	O = *D(p.Add(a, v(u(l0))+8))
	P = *D(p.Add(a, base.MemoryEA(m, v(u(c+-8)), 0, 8)))
	t = base.F64_sub(O, P)
	*D(p.Add(a, u(b))) = base.F64_add(base.F64_mul(s, s), base.F64_add(base.F64_mul(t, t), d(0)))
	C = m.G0
	l = 16
	g = C - l
	m.G0 = g
	E = Fn29441(m, b, b+8, g+15)
	a = m.M
	m.G0 = g + l
	if E != 0 {
		goto c
	}
	w = *D(p.Add(a, u(b)))
	n = base.F64_lt(w, j)
	if n != 0 {
		goto d
	}
	o = f
e:
	if n != 0 {
		goto f
	}
	x = j
g:
	c = c + 24
	f = o
	j = x
	goto b
a:
	Q = *D(p.Add(a, v(u(l0))+16))
	R = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	y = base.F64_sub(Q, R)
	S = *D(p.Add(a, v(u(l0))+8))
	T = *D(p.Add(a, v(u(h))+8))
	z = base.F64_sub(S, T)
	m.G0 = b + 16
	return base.F64_sqrt(base.F64_add(base.F64_mul(y, y), base.F64_add(base.F64_mul(z, z), d(0))))
c:
	h = c + -16
	goto a
d:
	o = k
	goto e
f:
	x = w
	goto g
}
func Fn40383(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var A, g, B, C, E, F, q, f, r, n, G, s, b, t, H, w i
	var c, h, x, K, y, e i
	var L, N j
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, k, ac d
	var ad, ae, af, ag, ah, o, z, l d
	A = m.G0
	g = A - 16
	m.G0 = g
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 44, 4)))
	E = m.T0[C].(func(*base.Module, i) i)(m, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E != 0 {
		goto c
	}
	l = d(0)
a:
	m.G0 = g + 16
	return l
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	f = *I(p.Add(a, v(u(l1))+4))
	r = 8
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l2+r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+r)), 0, 8))) = L
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = N
	n = f + 24
	if q != n {
		goto d
	}
	G = m.G0
	s = 80
	b = G - s
	m.G0 = b
	O = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = O
	P = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	*D(p.Add(a, v(u(b))+40)) = P
	Q = *D(p.Add(a, v(u(f))+8))
	*D(p.Add(a, v(u(b))+32)) = Q
	R = *D(p.Add(a, v(u(f))+16))
	*D(p.Add(a, v(u(b))+24)) = R
	S = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, v(u(b))+16)) = S
	T = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, v(u(b))+8)) = T
	Fn40731(m, b+56, b+48, b+40, b+32, b+24, b+16, b+8, g)
	a = m.M
	U = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8)))
	m.G0 = b + s
	l = U
	goto a
b:
	return d(0)
d:
	t = 48
	H = m.G0
	w = 80
	c = H - w
	m.G0 = c
	V = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = V
	W = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	*D(p.Add(a, v(u(c))+40)) = W
	X = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	*D(p.Add(a, v(u(c))+32)) = X
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 8)))
	*D(p.Add(a, v(u(c))+24)) = Y
	Z = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, v(u(c))+16)) = Z
	aa = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, v(u(c))+8)) = aa
	Fn40731(m, c+56, c+t, c+40, c+32, c+24, c+16, c+8, g)
	a = m.M
	ab = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	m.G0 = c + w
	h = f + t
	k = ab
e:
	if h == q {
		l = k
		goto a
	}
	x = h + -24
	K = m.G0
	y = 80
	e = K - y
	m.G0 = e
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8))) = ac
	ad = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 8)))
	*D(p.Add(a, v(u(e))+40)) = ad
	ae = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*D(p.Add(a, v(u(e))+32)) = ae
	af = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	*D(p.Add(a, v(u(e))+24)) = af
	ag = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, v(u(e))+16)) = ag
	ah = *D(p.Add(a, v(u(l0))+16))
	*D(p.Add(a, v(u(e))+8)) = ah
	Fn40731(m, e+56, e+48, e+40, e+32, e+24, e+16, e+8, g)
	a = m.M
	o = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 8)))
	m.G0 = e + y
	if base.F64_eq(o, d(0)) != 0 {
		l = d(0)
		goto a
	}
	if base.F64_lt(o, k) != 0 {
		goto f
	}
	z = k
g:
	h = h + 24
	k = z
	goto e
f:
	z = o
	goto g
}
func Fn40734(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var A, g, B, C, E, F, q, f, r, n, G, s, b, t, H, w i
	var c, h, x, K, y, e i
	var L, N j
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, k, ac d
	var ad, ae, af, ag, ah, o, z, l d
	A = m.G0
	g = A - 16
	m.G0 = g
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 44, 4)))
	E = m.T0[C].(func(*base.Module, i) i)(m, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E != 0 {
		goto c
	}
	l = d(0)
a:
	m.G0 = g + 16
	return l
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	f = *I(p.Add(a, v(u(l1))+4))
	r = 8
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l2+r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+r)), 0, 8))) = L
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = N
	n = f + 24
	if q != n {
		goto d
	}
	G = m.G0
	s = 80
	b = G - s
	m.G0 = b
	O = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = O
	P = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	*D(p.Add(a, v(u(b))+40)) = P
	Q = *D(p.Add(a, v(u(f))+8))
	*D(p.Add(a, v(u(b))+32)) = Q
	R = *D(p.Add(a, v(u(f))+16))
	*D(p.Add(a, v(u(b))+24)) = R
	S = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, v(u(b))+16)) = S
	T = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, v(u(b))+8)) = T
	Fn40731(m, b+56, b+48, b+40, b+32, b+24, b+16, b+8, g)
	a = m.M
	U = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8)))
	m.G0 = b + s
	l = U
	goto a
b:
	return d(0)
d:
	t = 48
	H = m.G0
	w = 80
	c = H - w
	m.G0 = c
	V = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = V
	W = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	*D(p.Add(a, v(u(c))+40)) = W
	X = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	*D(p.Add(a, v(u(c))+32)) = X
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 8)))
	*D(p.Add(a, v(u(c))+24)) = Y
	Z = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, v(u(c))+16)) = Z
	aa = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, v(u(c))+8)) = aa
	Fn40731(m, c+56, c+t, c+40, c+32, c+24, c+16, c+8, g)
	a = m.M
	ab = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	m.G0 = c + w
	h = f + t
	k = ab
e:
	if h == q {
		l = k
		goto a
	}
	x = h + -24
	K = m.G0
	y = 80
	e = K - y
	m.G0 = e
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8))) = ac
	ad = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 8)))
	*D(p.Add(a, v(u(e))+40)) = ad
	ae = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*D(p.Add(a, v(u(e))+32)) = ae
	af = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	*D(p.Add(a, v(u(e))+24)) = af
	ag = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, v(u(e))+16)) = ag
	ah = *D(p.Add(a, v(u(l0))+16))
	*D(p.Add(a, v(u(e))+8)) = ah
	Fn40731(m, e+56, e+48, e+40, e+32, e+24, e+16, e+8, g)
	a = m.M
	o = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 8)))
	m.G0 = e + y
	if base.F64_eq(o, d(0)) != 0 {
		l = d(0)
		goto a
	}
	if base.F64_lt(o, k) != 0 {
		goto f
	}
	z = k
g:
	h = h + 24
	k = z
	goto e
f:
	z = o
	goto g
}
func Fn42320(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aH, af, k, aI, y, R, aJ, aK, z, S, aL, A, aM, B, T, aN i
	var q, C, ag i
	var aO, aP, ah, r, aQ, F, G, aR, aS, aT, aU, s, aV, ai, aj, ak d
	var al, aW, aX, aY, c, aZ, H, I, a0, a1, a2, a3, t, K, L, U d
	var am, an, ao, a4, ap, V, e, f, aq, b, ar, x, as, at, E, au d
	var W, av, aw, N, a5, a6, ax, ay, az, aA, a7, a8, a9, ba, bb, O d
	var X, l, bc, aB, Y, bd, P, Q, be, bf, bg, bh, w, bi, n, o d
	var g, Z, h, aC, aD, bj, bk, aE, aF, aa, ab, bl, bm d
	var ac, ad, ae, aG j
	aH = m.G0
	af = 16
	k = aH - af
	m.G0 = k
	aO = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	aP = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 312, 8)))
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 320, 8)))
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = base.F64_neg(r)
	aI = m.G0
	y = aI - af
	m.G0 = y
	R = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(r))>>32)) & 2147483647
	if 1072243195 < u(R) {
		goto m
	}
	if u(R) < 1045430272 {
		s = r
		goto a
	}
	aQ = Fn11985(m, r, d(0), 0)
	a = m.M
	s = aQ
a:
	m.G0 = y + 16
	aV = *D(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 8)))
	ai = d(1)
	aj = *D(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 0, 8)))
	ak = base.F64_mul(base.F64_neg(s), aj)
	al = d(0.5)
	aW = Fn9793(m, base.F64_div(base.F64_sub(ai, ak), base.F64_add(ak, ai)), base.F64_mul(aj, al))
	a = m.M
	aX = Fn11989(m, base.F64_mul(base.F64_sub(d(1.5707963267948966), aV), al))
	a = m.M
	aY = Fn9283(m, base.F64_div(aX, aW))
	a = m.M
	c = base.F64_mul(ah, aO)
	aK = m.G0
	z = aK - 16
	m.G0 = z
	S = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(S) {
		goto n
	}
	if u(S) < 1045430272 {
		t = c
		goto b
	}
	aZ = Fn11985(m, c, d(0), 0)
	a = m.M
	t = aZ
b:
	m.G0 = z + 16
	K = base.F64_add(aP, base.F64_mul(ah, aY))
	L = base.F64_abs(K)
	ac = base.I64_reinterpret_f64(L)
	if 4604418530035630079 < v(ac) {
		goto o
	}
	if v(ac) < 4490088828488384512 {
		ap = d(1)
		goto g
	}
	U = Fn41793(m, L)
	a = m.M
	am = d(1)
	an = base.F64_add(U, am)
	V = base.F64_add(base.F64_div(base.F64_mul(U, U), base.F64_add(an, an)), am)
h:
	e = base.F64_div(t, V)
	ad = base.I64_reinterpret_f64(e)
	A = base.I32_wrap_i64(j(v(ad)>>32)) & 2147483647
	if u(A) < 1072693248 {
		goto p
	}
	if A+-1072693248|base.I32_wrap_i64(ad) != 0 {
		goto q
	}
	N = base.F64_add(base.F64_mul(e, d(1.5707963267948966)), d(7.52316384526264e-37))
e:
	*D(p.Add(a, v(u(k))+8)) = base.F64_neg(N)
	*J(p.Add(a, u(k))) = 0
	a5 = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 328, 8)))
	a6 = *D(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 8)))
	ax = d(1)
	ay = *D(p.Add(a, u(k)))
	az = base.F64_mul(d(0), ay)
	aA = d(0.5)
	a7 = Fn9793(m, base.F64_div(base.F64_sub(ax, az), base.F64_add(az, ax)), base.F64_mul(ay, aA))
	a = m.M
	a8 = Fn11989(m, base.F64_mul(base.F64_sub(d(1.5707963267948966), a6), aA))
	a = m.M
	a9 = Fn9283(m, base.F64_div(a8, a7))
	a = m.M
	ba = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 336, 8)))
	bb = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(base.F64_add(base.F64_mul(a5, a9), ba), bb)
	O = base.F64_copysign(d(0.5), K)
	X = base.F64_abs(K)
	ae = base.I64_reinterpret_f64(X)
	if 4649454526309335039 < v(ae) {
		goto r
	}
	l = Fn41793(m, X)
	a = m.M
	if 4607182418800017407 < v(ae) {
		goto s
	}
	if v(ae) < 4490088828488384512 {
		aB = K
		goto i
	}
	Y = base.F64_mul(O, base.F64_sub(base.F64_add(l, l), base.F64_div(base.F64_mul(l, l), base.F64_add(l, d(1)))))
j:
	aM = m.G0
	B = aM - 16
	m.G0 = B
	T = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(T) {
		goto t
	}
	if u(T) < 1044816030 {
		w = d(1)
		goto c
	}
	bd = Fn11982(m, c, d(0))
	a = m.M
	w = bd
c:
	m.G0 = B + 16
	bi = *D(p.Add(a, v(u(l0))+328))
	n = base.F64_div(Y, w)
	aG = base.I64_reinterpret_f64(n)
	q = base.I32_wrap_i64(j(v(aG)>>32)) & 2147483647
	if u(q) < 1141899264 {
		goto u
	}
	if base.F64_ne(n, n) != 0 {
		aa = n
		goto f
	}
	ab = base.F64_copysign(d(1.5707963267948966), n)
k:
	bl = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 344, 8)))
	bm = *D(p.Add(a, v(u(l1))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_mul(base.F64_add(base.F64_mul(bi, ab), bl), bm)
	m.G0 = k + 16
	return
m:
	if !(u(R) < 2146435072) {
		s = base.F64_sub(r, r)
		goto a
	}
	aJ = Fn11984(m, r, y)
	a = m.M
	F = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	G = *D(p.Add(a, u(y)))
	switch aJ & 3 {
	default:
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	}
	aR = Fn11985(m, G, F, 1)
	a = m.M
	s = aR
	goto a
x:
	aU = Fn11982(m, G, F)
	a = m.M
	s = base.F64_neg(aU)
	goto a
w:
	aT = Fn11985(m, G, F, 1)
	a = m.M
	s = base.F64_neg(aT)
	goto a
v:
	aS = Fn11982(m, G, F)
	a = m.M
	s = aS
	goto a
n:
	if !(u(S) < 2146435072) {
		t = base.F64_sub(c, c)
		goto b
	}
	aL = Fn11984(m, c, z)
	a = m.M
	H = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	I = *D(p.Add(a, u(z)))
	switch aL & 3 {
	default:
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	}
	a0 = Fn11985(m, I, H, 1)
	a = m.M
	t = a0
	goto b
A:
	a3 = Fn11982(m, I, H)
	a = m.M
	t = base.F64_neg(a3)
	goto b
z:
	a2 = Fn11985(m, I, H, 1)
	a = m.M
	t = base.F64_neg(a2)
	goto b
y:
	a1 = Fn11982(m, I, H)
	a = m.M
	t = a1
	goto b
g:
	V = ap
	goto h
o:
	if !(4649454526309335039 < v(ac)) {
		ao = Fn11976(m, L)
		a = m.M
		V = base.F64_mul(base.F64_add(ao, base.F64_div(d(1), ao)), d(0.5))
		goto h
	}
	a4 = Fn41794(m, L)
	a = m.M
	ap = a4
	goto g
p:
	if 1071644671 < u(A) {
		goto B
	}
	if u(A+-1048576) < 1044381696 {
		aw = e
		goto l
	}
	f = base.F64_mul(e, e)
	N = base.F64_add(base.F64_mul(e, base.F64_div(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1)))), e)
	goto e
q:
	N = base.F64_div(d(0), base.F64_sub(e, e))
	goto e
l:
	N = aw
	goto e
B:
	aq = d(1)
	b = base.F64_mul(base.F64_sub(aq, base.F64_abs(e)), d(0.5))
	ar = base.F64_div(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), aq))
	x = base.F64_sqrt(b)
	if u(A) < 1072640819 {
		goto C
	}
	as = base.F64_add(base.F64_mul(x, ar), x)
	W = base.F64_sub(d(1.5707963267948966), base.F64_add(base.F64_add(as, as), d(-6.123233995736766e-17)))
D:
	if ad < 0 {
		goto E
	}
	av = W
F:
	aw = av
	goto l
C:
	at = d(0.7853981633974483)
	E = base.F64_reinterpret_i64(base.I64_reinterpret_f64(x) & -4294967296)
	au = base.F64_div(base.F64_sub(b, base.F64_mul(E, E)), base.F64_add(x, E))
	W = base.F64_add(base.F64_sub(base.F64_sub(at, base.F64_add(E, E)), base.F64_sub(base.F64_mul(base.F64_add(x, x), ar), base.F64_sub(d(6.123233995736766e-17), base.F64_add(au, au)))), at)
	goto D
E:
	av = base.F64_neg(W)
	goto F
i:
	Y = aB
	goto j
r:
	bc = Fn41794(m, X)
	a = m.M
	aB = base.F64_mul(base.F64_add(O, O), bc)
	goto i
s:
	Y = base.F64_mul(O, base.F64_add(l, base.F64_div(l, base.F64_add(l, d(1)))))
	goto j
t:
	if !(u(T) < 2146435072) {
		w = base.F64_sub(c, c)
		goto c
	}
	aN = Fn11984(m, c, B)
	a = m.M
	P = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 8)))
	Q = *D(p.Add(a, u(B)))
	switch aN & 3 {
	default:
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	}
	be = Fn11982(m, Q, P)
	a = m.M
	w = be
	goto c
I:
	bh = Fn11985(m, Q, P, 1)
	a = m.M
	w = bh
	goto c
H:
	bg = Fn11982(m, Q, P)
	a = m.M
	w = base.F64_neg(bg)
	goto c
G:
	bf = Fn11985(m, Q, P, 1)
	a = m.M
	w = base.F64_neg(bf)
	goto c
f:
	ab = aa
	goto k
u:
	if 1071382527 < u(q) {
		goto J
	}
	if 1044381696 <= u(q) {
		g = n
		C = -1
		goto d
	}
	aa = n
	goto f
d:
	Z = base.F64_mul(g, g)
	h = base.F64_mul(Z, Z)
	aC = base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	aD = base.F64_mul(Z, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(q) {
		goto K
	}
	ab = base.F64_sub(g, base.F64_mul(g, base.F64_add(aC, aD)))
	goto k
J:
	o = base.F64_abs(n)
	if 1072889855 < u(q) {
		goto L
	}
	if 1072037887 < u(q) {
		goto M
	}
	g = base.F64_div(base.F64_add(base.F64_add(o, o), d(-1)), base.F64_add(o, d(2)))
	C = 0
	goto d
L:
	if 1073971199 < u(q) {
		goto N
	}
	g = base.F64_div(base.F64_add(o, d(-1.5)), base.F64_add(base.F64_mul(o, d(1.5)), d(1)))
	C = 2
	goto d
M:
	g = base.F64_div(base.F64_add(o, d(-1)), base.F64_add(o, d(1)))
	C = 1
	goto d
N:
	g = base.F64_div(d(-1), o)
	C = 3
	goto d
K:
	ag = C << 3
	bj = *D(p.Add(a, base.MemoryEA(m, v(u(ag)), 9826080, 8)))
	bk = *D(p.Add(a, base.MemoryEA(m, v(u(ag)), 9826112, 8)))
	aE = base.F64_sub(bj, base.F64_sub(base.F64_sub(base.F64_mul(g, base.F64_add(aC, aD)), bk), g))
	if aG < 0 {
		goto O
	}
	aF = aE
P:
	aa = aF
	goto f
O:
	aF = base.F64_neg(aE)
	goto P
}
func Fn42618(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, c, g, b, h, k, l, n, o, q, r i
	var s j
	var t, e d
	f = m.G0
	c = Fn9012(m, 296)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = Fn41958(m, c, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10948432
	l = base.AtomicLoad32_8u(m, i(0), i(18375360))
	if l&1 != 0 {
		goto b
	}
	n = Fn8947(m, 18375360)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	t = Fn41901(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, 0, 18375352, 8))) = t
	Fn8949(m, 18375360)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = 4505018986939548983
	*J(p.Add(a, v(u(b))+8)) = 4708606752940097536
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 8))) = 4708225319042023424
	*J(p.Add(a, v(u(b))+88)) = 4702644595303907328
	*I(p.Add(a, u(b))) = 10947968
	e = *D(p.Add(a, base.MemoryEA(m, 0, 18375352, 8)))
	*D(p.Add(a, v(u(b))+80)) = base.F64_mul(e, d(-41))
	*D(p.Add(a, v(u(b))+72)) = base.F64_mul(e, d(173))
	return b
c:
	k = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	Fn9018(m, c, 296)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn42816(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, e, h, k, l, n, c, o, q, r, s, t, w, x, y, z i
	var A, C, f, E, F, G, H, K, L, N, O i
	var P j
	var Q d
	g = m.G0
	e = g - 16
	m.G0 = e
	h = base.AtomicLoad32_8u(m, i(0), i(18375904))
	if h&1 != 0 {
		goto b
	}
	k = Fn8947(m, 18375904)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18375896, 8))) = 4609753056924675352
	Fn8949(m, 18375904)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	c = Fn9646(m, e+4, 114676)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn41899(m, l0, c, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < y {
		goto d
	}
	z = *I(p.Add(a, u(c)))
	A = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, z, A&2147483647)
	a = m.M
d:
	if q != 0 {
		goto e
	}
	Q = *D(p.Add(a, base.MemoryEA(m, 0, 18375896, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = Q
e:
	C = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 36, 1))) = b(C)
	f = Fn9646(m, e+4, 520210)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn41910(m, l0, f)
	a = m.M
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < H {
		goto f
	}
	K = *I(p.Add(a, u(f)))
	L = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, K, L&2147483647)
	a = m.M
f:
	if base.B2i32(F != G) == 0 {
		goto g
	}
	N = 1
	*B(p.Add(a, v(u(l2))+36)) = b(N)
g:
	Fn42824(m, l1, l2)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		m.G0 = e + 16
		return
	}
a:
	return
c:
	s = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < t {
		goto h
	}
	w = *I(p.Add(a, u(c)))
	x = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, w, x&2147483647)
	a = m.M
h:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn44021(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, c, b, g, d i
	var h, k, l, n, o, e j
	f = 1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if c == 0 {
		d = f
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if 250 < u(g) {
		goto c
	}
	*I(p.Add(a, u(l1))) = c + -1
	*I(p.Add(a, u(l0))) = b + 1
	h = j(*B(p.Add(a, u(b))))
	e = h
b:
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = e
	d = 0
a:
	return d
c:
	switch g + -251 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
	}
	if u(c) < 9 {
		d = f
		goto a
	}
	*I(p.Add(a, u(l1))) = c + -9
	*I(p.Add(a, u(l0))) = b + 9
	o = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 8)))
	e = o
	goto b
f:
	if u(c) < 4 {
		d = f
		goto a
	}
	*I(p.Add(a, u(l1))) = c + -4
	*I(p.Add(a, u(l0))) = b + 4
	l = j(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 2))))
	n = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	e = l | n<<16
	goto b
e:
	if u(c) < 3 {
		d = f
		goto a
	}
	*I(p.Add(a, u(l1))) = c + -3
	*I(p.Add(a, u(l0))) = b + 3
	k = j(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 2))))
	e = k
	goto b
d:
	*I(p.Add(a, u(l1))) = c + -1
	*I(p.Add(a, u(l0))) = b + 1
	e = 4294967295
	goto b
}
func Fn44230(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, c, h, t, w, x, y, z, A, C, D, E, F, G, f, H i
	var J, K, L, N, O, P, g, Q, R, S, T, k, U, V, e, l i
	var n, o, W, q, d, r, X, Y, Z i
	_ = y
	s = m.G0
	c = s - 48
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if h == 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if t == 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 364, 4)))
	y = Fn52159(m, l2, 0, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = *I(p.Add(a, u(l0)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 4)))
	m.T0[C].(func(*base.Module, i, i))(m, c+28, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
d:
	E = *I(p.Add(a, u(l0)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 20, 4)))
	m.T0[F].(func(*base.Module, i, i))(m, c+8, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	H = *I(p.Add(a, v(u(c))+16))
	if f != H {
		goto e
	}
	J = *I(p.Add(a, v(u(c))+32))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4)))
	L = *I(p.Add(a, v(u(c))+12))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	if K == N {
		goto a
	}
e:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	P = *I(p.Add(a, v(u(c))+40))
	g = O + P
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if u(Q) <= u(g) {
		goto a
	}
	R = *I(p.Add(a, u(l1)))
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(R+i(u(g)>>3))), 0, 1))))
	if i(u(S)>>(uint(g&7)%32))&1 == 0 {
		goto f
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	k = T + i(u(f)>>3)
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	V = i(j(U) | j(i(1)<<(uint(f&7)%32)))
	*B(p.Add(a, u(k))) = b(V)
f:
	e = c + 28
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if n == 0 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 364, 4)))
	if o == q {
		goto c
	}
	d = o + 1
g:
	*I(p.Add(a, v(u(e))+8)) = d
	if q == d {
		goto h
	}
	r = 1
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 44, 4)))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(d)>>3)+X)), 0, 1))))
	if i(u(Y)>>(uint(d&7)%32))&r != 0 {
		d = d + r
		goto g
	}
h:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	*I(p.Add(a, v(u(e))+12)) = Z + 1
c:
	goto d
a:
	m.G0 = c + 48
	return l0
b:
	return 0
}
func Fn45653(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, d, e, g, h, j, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, c i
	f = m.G0
	b = f - 1040
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if d != 2 {
		c = d
		goto a
	}
	base.MemoryFill(m, b+528, i(0), i(512))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1508, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 0 {
		goto c
	}
	l = *I(p.Add(a, v(u(l0))+1508))
	n = Fn45567(m, l, b+528, 512, 9359917)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 524, 4))) = 0
	q = Fn9460(m, b+528, b+524, 10)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 528, 1))))
	if s == 0 {
		c = d
		goto a
	}
	t = *I(p.Add(a, v(u(b))+524))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if w != 0 {
		c = d
		goto a
	}
	if q < 11 {
		c = d
		goto a
	}
	base.MemoryFill(m, b, i(0), i(512))
	x = *I(p.Add(a, v(u(l0))+1508))
	y = Fn45567(m, x, b, 512, 9359917)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y != 2 {
		goto d
	}
c:
	c = 4
a:
	m.G0 = b + 1040
	return c
d:
	A = i(*B(p.Add(a, u(b))))
	if A != 0 {
		c = d
		goto a
	}
	c = 10
	goto a
b:
	return 0
}
func Fn46170(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var P, d, w, x, y, f, z, Q, A, k, B, R, C, S, D, e i
	var E, T, F, c, G, l, g, H, U, n, J, b, K, h, o, q i
	var V, L, N, j, r, O, s, W, t i
	P = m.G0
	d = P - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	y = (x - w) >> 2
	if y == 0 {
		goto a
	}
	f = w
	z = y
d:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if Q != l1 {
		goto e
	}
	k = f
f:
	if k != 0 {
		goto g
	}
	B = x
h:
	R = *I(p.Add(a, v(u(l0))+4))
	if B == R {
		goto b
	}
	C = 12
	Fn46048(m, l0+C, d+C)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto i
	}
	D = *I(p.Add(a, u(l0)))
	e = *I(p.Add(a, v(u(l0))+4))
	E = d + 12
	T = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	F = Fn9494(m, D, T, (e-D)>>2)
	a = m.M
	if F != 0 {
		goto j
	}
	c = e
k:
	if c == e {
		b = c
		goto c
	}
	G = c + 4
	if G == e {
		b = c
		goto c
	}
	l = G
	g = c
l:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	U = *I(p.Add(a, u(E)))
	if H == U {
		n = g
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = H
	n = g + 4
m:
	J = l + 4
	if J != e {
		l = J
		g = n
		goto l
	}
	b = n
c:
	K = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, v(u(l0))+4))
	if b == h {
		j = K
		r = b
		goto n
	}
	o = b + (h - b)
	q = h - o
	if h == o {
		L = K
		goto o
	}
	if q == 0 {
		goto p
	}
	base.MemoryCopy(m, b, o, q)
p:
	V = *I(p.Add(a, u(l0)))
	L = V
o:
	N = b + q
	*I(p.Add(a, v(u(l0))+4)) = N
	j = L
	r = N
n:
	if r == j {
		goto b
	}
	O = 0
	s = j
q:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	t = O + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 52, 4))) = t
	if (r-j)>>2 != t {
		O = t
		s = s + 4
		goto q
	}
b:
	m.G0 = d + 16
	return
a:
	k = 0
	goto f
e:
	A = z + -1
	if A != 0 {
		f = f + 4
		z = A
		goto d
	}
	goto a
g:
	B = k
	goto h
i:
	return
j:
	c = F
	goto k
}
func Fn46194(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var P, d, w, x, y, f, z, Q, A, k, B, R, C, S, D, e i
	var E, T, F, c, G, l, g, H, U, n, J, b, K, h, o, q i
	var V, L, N, j, r, O, s, W, t i
	P = m.G0
	d = P - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	y = (x - w) >> 2
	if y == 0 {
		goto a
	}
	f = w
	z = y
d:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if Q != l1 {
		goto e
	}
	k = f
f:
	if k != 0 {
		goto g
	}
	B = x
h:
	R = *I(p.Add(a, v(u(l0))+4))
	if B == R {
		goto b
	}
	C = 12
	Fn46113(m, l0+C, d+C)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto i
	}
	D = *I(p.Add(a, u(l0)))
	e = *I(p.Add(a, v(u(l0))+4))
	E = d + 12
	T = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	F = Fn9494(m, D, T, (e-D)>>2)
	a = m.M
	if F != 0 {
		goto j
	}
	c = e
k:
	if c == e {
		b = c
		goto c
	}
	G = c + 4
	if G == e {
		b = c
		goto c
	}
	l = G
	g = c
l:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	U = *I(p.Add(a, u(E)))
	if H == U {
		n = g
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = H
	n = g + 4
m:
	J = l + 4
	if J != e {
		l = J
		g = n
		goto l
	}
	b = n
c:
	K = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, v(u(l0))+4))
	if b == h {
		j = K
		r = b
		goto n
	}
	o = b + (h - b)
	q = h - o
	if h == o {
		L = K
		goto o
	}
	if q == 0 {
		goto p
	}
	base.MemoryCopy(m, b, o, q)
p:
	V = *I(p.Add(a, u(l0)))
	L = V
o:
	N = b + q
	*I(p.Add(a, v(u(l0))+4)) = N
	j = L
	r = N
n:
	if r == j {
		goto b
	}
	O = 0
	s = j
q:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	t = O + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 4))) = t
	if (r-j)>>2 != t {
		O = t
		s = s + 4
		goto q
	}
b:
	m.G0 = d + 16
	return
a:
	k = 0
	goto f
e:
	A = z + -1
	if A != 0 {
		f = f + 4
		z = A
		goto d
	}
	goto a
g:
	B = k
	goto h
i:
	return
j:
	c = F
	goto k
}
func Fn46205(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var P, d, w, x, y, f, z, Q, A, k, B, R, C, S, D, e i
	var E, T, F, c, G, l, g, H, U, n, J, b, K, h, o, q i
	var V, L, N, j, r, O, s, W, t i
	P = m.G0
	d = P - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	y = (x - w) >> 2
	if y == 0 {
		goto a
	}
	f = w
	z = y
d:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if Q != l1 {
		goto e
	}
	k = f
f:
	if k != 0 {
		goto g
	}
	B = x
h:
	R = *I(p.Add(a, v(u(l0))+4))
	if B == R {
		goto b
	}
	C = 12
	Fn46127(m, l0+C, d+C)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto i
	}
	D = *I(p.Add(a, u(l0)))
	e = *I(p.Add(a, v(u(l0))+4))
	E = d + 12
	T = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	F = Fn9494(m, D, T, (e-D)>>2)
	a = m.M
	if F != 0 {
		goto j
	}
	c = e
k:
	if c == e {
		b = c
		goto c
	}
	G = c + 4
	if G == e {
		b = c
		goto c
	}
	l = G
	g = c
l:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	U = *I(p.Add(a, u(E)))
	if H == U {
		n = g
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = H
	n = g + 4
m:
	J = l + 4
	if J != e {
		l = J
		g = n
		goto l
	}
	b = n
c:
	K = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, v(u(l0))+4))
	if b == h {
		j = K
		r = b
		goto n
	}
	o = b + (h - b)
	q = h - o
	if h == o {
		L = K
		goto o
	}
	if q == 0 {
		goto p
	}
	base.MemoryCopy(m, b, o, q)
p:
	V = *I(p.Add(a, u(l0)))
	L = V
o:
	N = b + q
	*I(p.Add(a, v(u(l0))+4)) = N
	j = L
	r = N
n:
	if r == j {
		goto b
	}
	O = 0
	s = j
q:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	t = O + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 12, 4))) = t
	if (r-j)>>2 != t {
		O = t
		s = s + 4
		goto q
	}
b:
	m.G0 = d + 16
	return
a:
	k = 0
	goto f
e:
	A = z + -1
	if A != 0 {
		f = f + 4
		z = A
		goto d
	}
	goto a
g:
	B = k
	goto h
i:
	return
j:
	c = F
	goto k
}
func Fn46873(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, t, w, k, x, y, z, g, l, n, e, o, A, c, q i
	var r, f, B, C, D, E, F, G, H, K, L, N i
	var d, h, O j
	_, _ = A, C
	s = m.G0
	b = s - 16
	m.G0 = b
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+-48)), 0, 4)))
	k = l1 + w
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	d = m.T0[y].(func(*base.Module, i) j)(m, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = d
	*I(p.Add(a, u(b))) = 11027292
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if g == 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4)))
	if l == 0 {
		goto b
	}
	n = g + 36
	e = l
	o = n
c:
	h = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	A = base.B2i32(v(h) < v(d))
	if v(h) < v(d) {
		goto d
	}
	c = e
e:
	if v(h) < v(d) {
		goto f
	}
	q = 0
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e+q)), 0, 4)))
	if r != 0 {
		e = r
		o = c
		goto c
	}
	if c == n {
		goto b
	}
	O = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	if v(d) < v(O) {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	if f == 0 {
		goto b
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	C = Fn46875(m, B, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn46871(m, l0+12, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn47833(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn47541(m, F+240, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
h:
	m.G0 = b + 16
	return
a:
	return
b:
	K = Fn47833(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn47550(m, K+240, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto h
d:
	c = o
	goto e
f:
	q = 4
	goto g
}
func Fn46891(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, t, w, k, x, y, z, g, l, n, e, o, A, c, q i
	var r, f, B, C, D, E, F, G, H, K, L, N i
	var d, h, O j
	_, _ = A, C
	s = m.G0
	b = s - 16
	m.G0 = b
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+-48)), 0, 4)))
	k = l1 + w
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	d = m.T0[y].(func(*base.Module, i) j)(m, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = d
	*I(p.Add(a, u(b))) = 11027292
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if g == 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4)))
	if l == 0 {
		goto b
	}
	n = g + 36
	e = l
	o = n
c:
	h = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	A = base.B2i32(v(h) < v(d))
	if v(h) < v(d) {
		goto d
	}
	c = e
e:
	if v(h) < v(d) {
		goto f
	}
	q = 0
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e+q)), 0, 4)))
	if r != 0 {
		e = r
		o = c
		goto c
	}
	if c == n {
		goto b
	}
	O = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	if v(d) < v(O) {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	if f == 0 {
		goto b
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	C = Fn46893(m, B, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn46889(m, l0+12, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn47833(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn47568(m, F+480, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
h:
	m.G0 = b + 16
	return
a:
	return
b:
	K = Fn47833(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn47574(m, K+480, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto h
d:
	c = o
	goto e
f:
	q = 4
	goto g
}
func Fn46905(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, t, w, k, x, y, z, g, l, n, e, o, A, c, q i
	var r, f, B, C, D, E, F, G, H, K, L, N i
	var d, h, O j
	_, _ = A, C
	s = m.G0
	b = s - 16
	m.G0 = b
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+-48)), 0, 4)))
	k = l1 + w
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	d = m.T0[y].(func(*base.Module, i) j)(m, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = d
	*I(p.Add(a, u(b))) = 11027292
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if g == 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4)))
	if l == 0 {
		goto b
	}
	n = g + 36
	e = l
	o = n
c:
	h = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	A = base.B2i32(v(h) < v(d))
	if v(h) < v(d) {
		goto d
	}
	c = e
e:
	if v(h) < v(d) {
		goto f
	}
	q = 0
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e+q)), 0, 4)))
	if r != 0 {
		e = r
		o = c
		goto c
	}
	if c == n {
		goto b
	}
	O = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	if v(d) < v(O) {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	if f == 0 {
		goto b
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	C = Fn46907(m, B, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn46879(m, l0+12, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn47833(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn47676(m, F+1680, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
h:
	m.G0 = b + 16
	return
a:
	return
b:
	K = Fn47833(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn47685(m, K+1680, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto h
d:
	c = o
	goto e
f:
	q = 4
	goto g
}
func Fn46924(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, t, w, k, x, y, z, g, l, n, e, o, A, c, q i
	var r, f, B, C, D, E, F, G, H, K, L, N i
	var d, h, O j
	_, _ = A, C
	s = m.G0
	b = s - 16
	m.G0 = b
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+-48)), 0, 4)))
	k = l1 + w
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	d = m.T0[y].(func(*base.Module, i) j)(m, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = d
	*I(p.Add(a, u(b))) = 11027292
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if g == 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4)))
	if l == 0 {
		goto b
	}
	n = g + 36
	e = l
	o = n
c:
	h = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	A = base.B2i32(v(h) < v(d))
	if v(h) < v(d) {
		goto d
	}
	c = e
e:
	if v(h) < v(d) {
		goto f
	}
	q = 0
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e+q)), 0, 4)))
	if r != 0 {
		e = r
		o = c
		goto c
	}
	if c == n {
		goto b
	}
	O = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	if v(d) < v(O) {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	if f == 0 {
		goto b
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	C = Fn46926(m, B, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn46921(m, l0+12, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn47833(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn47703(m, F+1920, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
h:
	m.G0 = b + 16
	return
a:
	return
b:
	K = Fn47833(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn47709(m, K+1920, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto h
d:
	c = o
	goto e
f:
	q = 4
	goto g
}
func Fn46945(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, t, w, k, x, y, z, g, l, n, e, o, A, c, q i
	var r, f, B, C, D, E, F, G, H, K, L, N i
	var d, h, O j
	_, _ = A, C
	s = m.G0
	b = s - 16
	m.G0 = b
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+-48)), 0, 4)))
	k = l1 + w
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	d = m.T0[y].(func(*base.Module, i) j)(m, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = d
	*I(p.Add(a, u(b))) = 11027292
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if g == 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4)))
	if l == 0 {
		goto b
	}
	n = g + 36
	e = l
	o = n
c:
	h = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	A = base.B2i32(v(h) < v(d))
	if v(h) < v(d) {
		goto d
	}
	c = e
e:
	if v(h) < v(d) {
		goto f
	}
	q = 0
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e+q)), 0, 4)))
	if r != 0 {
		e = r
		o = c
		goto c
	}
	if c == n {
		goto b
	}
	O = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	if v(d) < v(O) {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	if f == 0 {
		goto b
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	C = Fn46947(m, B, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn46940(m, l0+12, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn47833(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn47592(m, F+720, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
h:
	m.G0 = b + 16
	return
a:
	return
b:
	K = Fn47833(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn47601(m, K+720, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto h
d:
	c = o
	goto e
f:
	q = 4
	goto g
}
func Fn46981(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, t, w, k, x, y, z, g, l, n, e, o, A, c, q i
	var r, f, B, C, D, E, F, G, H, K, L, N i
	var d, h, O j
	_, _ = A, C
	s = m.G0
	b = s - 16
	m.G0 = b
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+-48)), 0, 4)))
	k = l1 + w
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	d = m.T0[y].(func(*base.Module, i) j)(m, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = d
	*I(p.Add(a, u(b))) = 11027292
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if g == 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4)))
	if l == 0 {
		goto b
	}
	n = g + 36
	e = l
	o = n
c:
	h = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	A = base.B2i32(v(h) < v(d))
	if v(h) < v(d) {
		goto d
	}
	c = e
e:
	if v(h) < v(d) {
		goto f
	}
	q = 0
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e+q)), 0, 4)))
	if r != 0 {
		e = r
		o = c
		goto c
	}
	if c == n {
		goto b
	}
	O = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	if v(d) < v(O) {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	if f == 0 {
		goto b
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	C = Fn46983(m, B, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn46973(m, l0+12, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn47833(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn47729(m, F+2160, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
h:
	m.G0 = b + 16
	return
a:
	return
b:
	K = Fn47833(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn47739(m, K+2160, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto h
d:
	c = o
	goto e
f:
	q = 4
	goto g
}
func Fn47009(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, t, w, k, x, y, z, g, l, n, e, o, A, c, q i
	var r, f, B, C, D, E, F, G, H, K, L, N i
	var d, h, O j
	_, _ = A, C
	s = m.G0
	b = s - 16
	m.G0 = b
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+-48)), 0, 4)))
	k = l1 + w
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	d = m.T0[y].(func(*base.Module, i) j)(m, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = d
	*I(p.Add(a, u(b))) = 11027292
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if g == 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4)))
	if l == 0 {
		goto b
	}
	n = g + 36
	e = l
	o = n
c:
	h = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	A = base.B2i32(v(h) < v(d))
	if v(h) < v(d) {
		goto d
	}
	c = e
e:
	if v(h) < v(d) {
		goto f
	}
	q = 0
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e+q)), 0, 4)))
	if r != 0 {
		e = r
		o = c
		goto c
	}
	if c == n {
		goto b
	}
	O = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	if v(d) < v(O) {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	if f == 0 {
		goto b
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	C = Fn47011(m, B, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn47007(m, l0+12, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn47833(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn47619(m, F+960, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
h:
	m.G0 = b + 16
	return
a:
	return
b:
	K = Fn47833(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn47628(m, K+960, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto h
d:
	c = o
	goto e
f:
	q = 4
	goto g
}
func Fn47036(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, t, w, k, x, y, z, g, l, n, e, o, A, c, q i
	var r, f, B, C, D, E, F, G, H, K, L, N i
	var d, h, O j
	_, _ = A, C
	s = m.G0
	b = s - 16
	m.G0 = b
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+-48)), 0, 4)))
	k = l1 + w
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	d = m.T0[y].(func(*base.Module, i) j)(m, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = d
	*I(p.Add(a, u(b))) = 11027292
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if g == 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4)))
	if l == 0 {
		goto b
	}
	n = g + 36
	e = l
	o = n
c:
	h = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	A = base.B2i32(v(h) < v(d))
	if v(h) < v(d) {
		goto d
	}
	c = e
e:
	if v(h) < v(d) {
		goto f
	}
	q = 0
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e+q)), 0, 4)))
	if r != 0 {
		e = r
		o = c
		goto c
	}
	if c == n {
		goto b
	}
	O = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	if v(d) < v(O) {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	if f == 0 {
		goto b
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	C = Fn47037(m, B, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn47029(m, l0+12, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn47833(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn47646(m, F+1440, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
h:
	m.G0 = b + 16
	return
a:
	return
b:
	K = Fn47833(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn47658(m, K+1440, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto h
d:
	c = o
	goto e
f:
	q = 4
	goto g
}
func Fn47063(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, t, w, k, x, y, z, g, l, n, e, o, A, c, q i
	var r, f, B, C, D, E, F, G, H, K, L, N i
	var d, h, O j
	_, _ = A, C
	s = m.G0
	b = s - 16
	m.G0 = b
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+-48)), 0, 4)))
	k = l1 + w
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	d = m.T0[y].(func(*base.Module, i) j)(m, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = d
	*I(p.Add(a, u(b))) = 11027292
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if g == 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4)))
	if l == 0 {
		goto b
	}
	n = g + 36
	e = l
	o = n
c:
	h = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	A = base.B2i32(v(h) < v(d))
	if v(h) < v(d) {
		goto d
	}
	c = e
e:
	if v(h) < v(d) {
		goto f
	}
	q = 0
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e+q)), 0, 4)))
	if r != 0 {
		e = r
		o = c
		goto c
	}
	if c == n {
		goto b
	}
	O = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	if v(d) < v(O) {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	if f == 0 {
		goto b
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	C = Fn47065(m, B, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn47060(m, l0+12, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn47833(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn47757(m, F+1200, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
h:
	m.G0 = b + 16
	return
a:
	return
b:
	K = Fn47833(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn47766(m, K+1200, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto h
d:
	c = o
	goto e
f:
	q = 4
	goto g
}
func Fn47498(m *base.Module, l0 int32) int32 {
	var j u
	a := m.M
	var C, q, D, E, d, k, F, l, n, G, r, H, s, t, w, x i
	var e, J, o, K, L, y, b, N, O, P, Q, R, T, z, c, V i
	var W, X, Y, Z, aa, A, f, ab, ac, B, g, ad, ae, h, af, ag i
	_, _ = C, H
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0+128)), 0, 4)))
	q = l0 + 156
	D = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if D == 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	if E == 0 {
		goto a
	}
	d = l0 + 168
c:
	j++
	if j&16383 == 0 {
		base.SpinRelax()
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	F = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(k), base.Ui32(k|-2147483648)))
	if k != F {
		goto c
	}
	l = l0 + 164
d:
	j++
	if j&16383 == 0 {
		base.SpinRelax()
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	G = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4))), base.Ui32(n), base.Ui32(n+1)))
	if n != G {
		goto d
	}
	r = 2147483647
	H = Fn9368(m, l, r)
	a = m.M
	s = *I(p.Add(a, u(d)))
	if s&r == 0 {
		goto a
	}
	t = s
e:
	w = 0
	Fn9503(m, d, w, t, w)
	a = m.M
	x = *I(p.Add(a, u(d)))
	if x&2147483647 != 0 {
		t = x
		goto e
	}
a:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4)))
	if e == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4))) = e
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 4)))
	Fn9018(m, e, J-e)
	a = m.M
f:
	o = *I(p.Add(a, v(u(l0))+208))
	if o == 0 {
		goto g
	}
	*I(p.Add(a, v(u(l0))+212)) = o
	Fn9058(m, o)
	a = m.M
g:
	K = *I(p.Add(a, v(u(l0))+116))
	Fn46515(m, l0+112, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	y = l0 + 96
	b = *I(p.Add(a, v(u(l0))+100))
	if b == 0 {
		goto h
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn46464(m, y, N)
	a = m.M
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn46464(m, y, O)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 11027536
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 39, 1))))
	if -1 < P {
		goto i
	}
	Q = *I(p.Add(a, v(u(b))+28))
	Fn9058(m, Q)
	a = m.M
i:
	Fn9058(m, b)
	a = m.M
h:
	R = *I(p.Add(a, v(u(l0))+84))
	Fn46465(m, l0+80, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	z = l0 + 64
	c = *I(p.Add(a, v(u(l0))+68))
	if c == 0 {
		goto j
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn46463(m, z, V)
	a = m.M
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn46463(m, z, W)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 11027476
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 51, 1))))
	if -1 < X {
		goto k
	}
	Y = *I(p.Add(a, v(u(c))+40))
	Fn9058(m, Y)
	a = m.M
k:
	Fn9058(m, c)
	a = m.M
j:
	Z = *I(p.Add(a, v(u(l0))+52))
	Fn46466(m, l0+48, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	A = l0 + 32
	f = *I(p.Add(a, v(u(l0))+36))
	if f == 0 {
		goto l
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn46462(m, A, ab)
	a = m.M
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	Fn46462(m, A, ac)
	a = m.M
	Fn9058(m, f)
	a = m.M
l:
	B = l0 + 16
	g = *I(p.Add(a, v(u(l0))+20))
	if g == 0 {
		goto m
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn46467(m, B, ad)
	a = m.M
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	Fn46467(m, B, ae)
	a = m.M
	Fn9058(m, g)
	a = m.M
m:
	h = *I(p.Add(a, v(u(l0))+4))
	if h == 0 {
		goto n
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn46461(m, l0, af)
	a = m.M
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	Fn46461(m, l0, ag)
	a = m.M
	Fn9058(m, h)
	a = m.M
n:
	return l0
b:
	return 0
}
func Fn47536(m *base.Module, l0 int32) int32 {
	var j u
	a := m.M
	var C, q, D, E, c, k, F, l, n, G, r, H, s, t, w, x i
	var d, J, o, K, L, y, e, N, O, P, Q, z, b, R, T, V i
	var W, X, Y, A, f, Z, aa, B, g, ab, ac, h, ad, ae i
	_, _ = C, H
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0+128)), 0, 4)))
	q = l0 + 156
	D = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if D == 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	if E == 0 {
		goto a
	}
	c = l0 + 168
c:
	j++
	if j&16383 == 0 {
		base.SpinRelax()
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	F = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(k), base.Ui32(k|-2147483648)))
	if k != F {
		goto c
	}
	l = l0 + 164
d:
	j++
	if j&16383 == 0 {
		base.SpinRelax()
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	G = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4))), base.Ui32(n), base.Ui32(n+1)))
	if n != G {
		goto d
	}
	r = 2147483647
	H = Fn9368(m, l, r)
	a = m.M
	s = *I(p.Add(a, u(c)))
	if s&r == 0 {
		goto a
	}
	t = s
e:
	w = 0
	Fn9503(m, c, w, t, w)
	a = m.M
	x = *I(p.Add(a, u(c)))
	if x&2147483647 != 0 {
		t = x
		goto e
	}
a:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4)))
	if d == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4))) = d
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 4)))
	Fn9018(m, d, J-d)
	a = m.M
f:
	o = *I(p.Add(a, v(u(l0))+208))
	if o == 0 {
		goto g
	}
	*I(p.Add(a, v(u(l0))+212)) = o
	Fn9058(m, o)
	a = m.M
g:
	K = *I(p.Add(a, v(u(l0))+116))
	Fn46516(m, l0+112, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	y = l0 + 96
	e = *I(p.Add(a, v(u(l0))+100))
	if e == 0 {
		goto h
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn46471(m, y, N)
	a = m.M
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn46471(m, y, O)
	a = m.M
	Fn9058(m, e)
	a = m.M
h:
	P = *I(p.Add(a, v(u(l0))+84))
	Fn46472(m, l0+80, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	z = l0 + 64
	b = *I(p.Add(a, v(u(l0))+68))
	if b == 0 {
		goto i
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn46470(m, z, R)
	a = m.M
	T = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn46470(m, z, T)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 11027416
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < V {
		goto j
	}
	W = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, W)
	a = m.M
j:
	Fn9058(m, b)
	a = m.M
i:
	X = *I(p.Add(a, v(u(l0))+52))
	Fn46466(m, l0+48, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	A = l0 + 32
	f = *I(p.Add(a, v(u(l0))+36))
	if f == 0 {
		goto k
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn46469(m, A, Z)
	a = m.M
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	Fn46469(m, A, aa)
	a = m.M
	Fn9058(m, f)
	a = m.M
k:
	B = l0 + 16
	g = *I(p.Add(a, v(u(l0))+20))
	if g == 0 {
		goto l
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn46473(m, B, ab)
	a = m.M
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	Fn46473(m, B, ac)
	a = m.M
	Fn9058(m, g)
	a = m.M
l:
	h = *I(p.Add(a, v(u(l0))+4))
	if h == 0 {
		goto m
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn46468(m, l0, ad)
	a = m.M
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	Fn46468(m, l0, ae)
	a = m.M
	Fn9058(m, h)
	a = m.M
m:
	return l0
b:
	return 0
}
func Fn47563(m *base.Module, l0 int32) int32 {
	var j u
	a := m.M
	var C, q, D, E, c, k, F, l, n, G, r, H, s, t, w, x i
	var d, J, o, K, L, y, e, N, O, P, Q, z, b, R, T, V i
	var W, X, Y, A, f, Z, aa, B, g, ab, ac, h, ad, ae i
	_, _ = C, H
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0+128)), 0, 4)))
	q = l0 + 156
	D = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if D == 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	if E == 0 {
		goto a
	}
	c = l0 + 168
c:
	j++
	if j&16383 == 0 {
		base.SpinRelax()
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	F = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(k), base.Ui32(k|-2147483648)))
	if k != F {
		goto c
	}
	l = l0 + 164
d:
	j++
	if j&16383 == 0 {
		base.SpinRelax()
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	G = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4))), base.Ui32(n), base.Ui32(n+1)))
	if n != G {
		goto d
	}
	r = 2147483647
	H = Fn9368(m, l, r)
	a = m.M
	s = *I(p.Add(a, u(c)))
	if s&r == 0 {
		goto a
	}
	t = s
e:
	w = 0
	Fn9503(m, c, w, t, w)
	a = m.M
	x = *I(p.Add(a, u(c)))
	if x&2147483647 != 0 {
		t = x
		goto e
	}
a:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4)))
	if d == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4))) = d
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 4)))
	Fn9018(m, d, J-d)
	a = m.M
f:
	o = *I(p.Add(a, v(u(l0))+208))
	if o == 0 {
		goto g
	}
	*I(p.Add(a, v(u(l0))+212)) = o
	Fn9058(m, o)
	a = m.M
g:
	K = *I(p.Add(a, v(u(l0))+116))
	Fn46516(m, l0+112, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	y = l0 + 96
	e = *I(p.Add(a, v(u(l0))+100))
	if e == 0 {
		goto h
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn46477(m, y, N)
	a = m.M
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn46477(m, y, O)
	a = m.M
	Fn9058(m, e)
	a = m.M
h:
	P = *I(p.Add(a, v(u(l0))+84))
	Fn46472(m, l0+80, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	z = l0 + 64
	b = *I(p.Add(a, v(u(l0))+68))
	if b == 0 {
		goto i
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn46476(m, z, R)
	a = m.M
	T = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn46476(m, z, T)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 11027416
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < V {
		goto j
	}
	W = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, W)
	a = m.M
j:
	Fn9058(m, b)
	a = m.M
i:
	X = *I(p.Add(a, v(u(l0))+52))
	Fn46466(m, l0+48, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	A = l0 + 32
	f = *I(p.Add(a, v(u(l0))+36))
	if f == 0 {
		goto k
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn46475(m, A, Z)
	a = m.M
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	Fn46475(m, A, aa)
	a = m.M
	Fn9058(m, f)
	a = m.M
k:
	B = l0 + 16
	g = *I(p.Add(a, v(u(l0))+20))
	if g == 0 {
		goto l
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn46478(m, B, ab)
	a = m.M
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	Fn46478(m, B, ac)
	a = m.M
	Fn9058(m, g)
	a = m.M
l:
	h = *I(p.Add(a, v(u(l0))+4))
	if h == 0 {
		goto m
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn46474(m, l0, ad)
	a = m.M
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	Fn46474(m, l0, ae)
	a = m.M
	Fn9058(m, h)
	a = m.M
m:
	return l0
b:
	return 0
}
func Fn47587(m *base.Module, l0 int32) int32 {
	var j u
	a := m.M
	var C, q, D, E, c, k, F, l, n, G, r, H, s, t, w, x i
	var d, J, o, K, L, y, e, N, O, P, Q, z, b, R, T, V i
	var W, X, Y, A, f, Z, aa, B, g, ab, ac, h, ad, ae i
	_, _ = C, H
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0+128)), 0, 4)))
	q = l0 + 156
	D = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if D == 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	if E == 0 {
		goto a
	}
	c = l0 + 168
c:
	j++
	if j&16383 == 0 {
		base.SpinRelax()
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	F = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(k), base.Ui32(k|-2147483648)))
	if k != F {
		goto c
	}
	l = l0 + 164
d:
	j++
	if j&16383 == 0 {
		base.SpinRelax()
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	G = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4))), base.Ui32(n), base.Ui32(n+1)))
	if n != G {
		goto d
	}
	r = 2147483647
	H = Fn9368(m, l, r)
	a = m.M
	s = *I(p.Add(a, u(c)))
	if s&r == 0 {
		goto a
	}
	t = s
e:
	w = 0
	Fn9503(m, c, w, t, w)
	a = m.M
	x = *I(p.Add(a, u(c)))
	if x&2147483647 != 0 {
		t = x
		goto e
	}
a:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4)))
	if d == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4))) = d
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 4)))
	Fn9018(m, d, J-d)
	a = m.M
f:
	o = *I(p.Add(a, v(u(l0))+208))
	if o == 0 {
		goto g
	}
	*I(p.Add(a, v(u(l0))+212)) = o
	Fn9058(m, o)
	a = m.M
g:
	K = *I(p.Add(a, v(u(l0))+116))
	Fn46516(m, l0+112, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	y = l0 + 96
	e = *I(p.Add(a, v(u(l0))+100))
	if e == 0 {
		goto h
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn46482(m, y, N)
	a = m.M
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn46482(m, y, O)
	a = m.M
	Fn9058(m, e)
	a = m.M
h:
	P = *I(p.Add(a, v(u(l0))+84))
	Fn46465(m, l0+80, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	z = l0 + 64
	b = *I(p.Add(a, v(u(l0))+68))
	if b == 0 {
		goto i
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn46481(m, z, R)
	a = m.M
	T = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn46481(m, z, T)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 11027476
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 51, 1))))
	if -1 < V {
		goto j
	}
	W = *I(p.Add(a, v(u(b))+40))
	Fn9058(m, W)
	a = m.M
j:
	Fn9058(m, b)
	a = m.M
i:
	X = *I(p.Add(a, v(u(l0))+52))
	Fn46466(m, l0+48, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	A = l0 + 32
	f = *I(p.Add(a, v(u(l0))+36))
	if f == 0 {
		goto k
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn46480(m, A, Z)
	a = m.M
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	Fn46480(m, A, aa)
	a = m.M
	Fn9058(m, f)
	a = m.M
k:
	B = l0 + 16
	g = *I(p.Add(a, v(u(l0))+20))
	if g == 0 {
		goto l
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn46483(m, B, ab)
	a = m.M
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	Fn46483(m, B, ac)
	a = m.M
	Fn9058(m, g)
	a = m.M
l:
	h = *I(p.Add(a, v(u(l0))+4))
	if h == 0 {
		goto m
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn46479(m, l0, ad)
	a = m.M
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	Fn46479(m, l0, ae)
	a = m.M
	Fn9058(m, h)
	a = m.M
m:
	return l0
b:
	return 0
}
func Fn47614(m *base.Module, l0 int32) int32 {
	var j u
	a := m.M
	var C, q, D, E, c, k, F, l, n, G, r, H, s, t, w, x i
	var d, J, o, K, L, y, e, N, O, P, Q, z, b, R, T, V i
	var W, X, Y, A, f, Z, aa, B, g, ab, ac, h, ad, ae i
	_, _ = C, H
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0+128)), 0, 4)))
	q = l0 + 156
	D = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if D == 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	if E == 0 {
		goto a
	}
	c = l0 + 168
c:
	j++
	if j&16383 == 0 {
		base.SpinRelax()
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	F = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(k), base.Ui32(k|-2147483648)))
	if k != F {
		goto c
	}
	l = l0 + 164
d:
	j++
	if j&16383 == 0 {
		base.SpinRelax()
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	G = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4))), base.Ui32(n), base.Ui32(n+1)))
	if n != G {
		goto d
	}
	r = 2147483647
	H = Fn9368(m, l, r)
	a = m.M
	s = *I(p.Add(a, u(c)))
	if s&r == 0 {
		goto a
	}
	t = s
e:
	w = 0
	Fn9503(m, c, w, t, w)
	a = m.M
	x = *I(p.Add(a, u(c)))
	if x&2147483647 != 0 {
		t = x
		goto e
	}
a:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4)))
	if d == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4))) = d
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 4)))
	Fn9018(m, d, J-d)
	a = m.M
f:
	o = *I(p.Add(a, v(u(l0))+208))
	if o == 0 {
		goto g
	}
	*I(p.Add(a, v(u(l0))+212)) = o
	Fn9058(m, o)
	a = m.M
g:
	K = *I(p.Add(a, v(u(l0))+116))
	Fn46516(m, l0+112, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	y = l0 + 96
	e = *I(p.Add(a, v(u(l0))+100))
	if e == 0 {
		goto h
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn46487(m, y, N)
	a = m.M
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn46487(m, y, O)
	a = m.M
	Fn9058(m, e)
	a = m.M
h:
	P = *I(p.Add(a, v(u(l0))+84))
	Fn46465(m, l0+80, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	z = l0 + 64
	b = *I(p.Add(a, v(u(l0))+68))
	if b == 0 {
		goto i
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn46486(m, z, R)
	a = m.M
	T = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn46486(m, z, T)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 11027476
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 51, 1))))
	if -1 < V {
		goto j
	}
	W = *I(p.Add(a, v(u(b))+40))
	Fn9058(m, W)
	a = m.M
j:
	Fn9058(m, b)
	a = m.M
i:
	X = *I(p.Add(a, v(u(l0))+52))
	Fn46466(m, l0+48, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	A = l0 + 32
	f = *I(p.Add(a, v(u(l0))+36))
	if f == 0 {
		goto k
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn46485(m, A, Z)
	a = m.M
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	Fn46485(m, A, aa)
	a = m.M
	Fn9058(m, f)
	a = m.M
k:
	B = l0 + 16
	g = *I(p.Add(a, v(u(l0))+20))
	if g == 0 {
		goto l
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn46488(m, B, ab)
	a = m.M
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	Fn46488(m, B, ac)
	a = m.M
	Fn9058(m, g)
	a = m.M
l:
	h = *I(p.Add(a, v(u(l0))+4))
	if h == 0 {
		goto m
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn46484(m, l0, ad)
	a = m.M
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	Fn46484(m, l0, ae)
	a = m.M
	Fn9058(m, h)
	a = m.M
m:
	return l0
b:
	return 0
}
func Fn47641(m *base.Module, l0 int32) int32 {
	var j u
	a := m.M
	var C, q, D, E, c, k, F, l, n, G, r, H, s, t, w, x i
	var d, J, o, K, L, y, e, N, O, P, Q, z, b, R, T, V i
	var W, X, Y, A, f, Z, aa, B, g, ab, ac, h, ad, ae i
	_, _ = C, H
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0+128)), 0, 4)))
	q = l0 + 156
	D = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if D == 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	if E == 0 {
		goto a
	}
	c = l0 + 168
c:
	j++
	if j&16383 == 0 {
		base.SpinRelax()
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	F = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(k), base.Ui32(k|-2147483648)))
	if k != F {
		goto c
	}
	l = l0 + 164
d:
	j++
	if j&16383 == 0 {
		base.SpinRelax()
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	G = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4))), base.Ui32(n), base.Ui32(n+1)))
	if n != G {
		goto d
	}
	r = 2147483647
	H = Fn9368(m, l, r)
	a = m.M
	s = *I(p.Add(a, u(c)))
	if s&r == 0 {
		goto a
	}
	t = s
e:
	w = 0
	Fn9503(m, c, w, t, w)
	a = m.M
	x = *I(p.Add(a, u(c)))
	if x&2147483647 != 0 {
		t = x
		goto e
	}
a:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4)))
	if d == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4))) = d
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 4)))
	Fn9018(m, d, J-d)
	a = m.M
f:
	o = *I(p.Add(a, v(u(l0))+208))
	if o == 0 {
		goto g
	}
	*I(p.Add(a, v(u(l0))+212)) = o
	Fn9058(m, o)
	a = m.M
g:
	K = *I(p.Add(a, v(u(l0))+116))
	Fn46516(m, l0+112, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	y = l0 + 96
	e = *I(p.Add(a, v(u(l0))+100))
	if e == 0 {
		goto h
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn46497(m, y, N)
	a = m.M
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn46497(m, y, O)
	a = m.M
	Fn9058(m, e)
	a = m.M
h:
	P = *I(p.Add(a, v(u(l0))+84))
	Fn46498(m, l0+80, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	z = l0 + 64
	b = *I(p.Add(a, v(u(l0))+68))
	if b == 0 {
		goto i
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn46496(m, z, R)
	a = m.M
	T = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn46496(m, z, T)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 11027920
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 63, 1))))
	if -1 < V {
		goto j
	}
	W = *I(p.Add(a, v(u(b))+52))
	Fn9058(m, W)
	a = m.M
j:
	Fn9058(m, b)
	a = m.M
i:
	X = *I(p.Add(a, v(u(l0))+52))
	Fn46466(m, l0+48, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	A = l0 + 32
	f = *I(p.Add(a, v(u(l0))+36))
	if f == 0 {
		goto k
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn46495(m, A, Z)
	a = m.M
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	Fn46495(m, A, aa)
	a = m.M
	Fn9058(m, f)
	a = m.M
k:
	B = l0 + 16
	g = *I(p.Add(a, v(u(l0))+20))
	if g == 0 {
		goto l
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn46499(m, B, ab)
	a = m.M
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	Fn46499(m, B, ac)
	a = m.M
	Fn9058(m, g)
	a = m.M
l:
	h = *I(p.Add(a, v(u(l0))+4))
	if h == 0 {
		goto m
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn46494(m, l0, ad)
	a = m.M
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	Fn46494(m, l0, ae)
	a = m.M
	Fn9058(m, h)
	a = m.M
m:
	return l0
b:
	return 0
}
func Fn47671(m *base.Module, l0 int32) int32 {
	var j u
	a := m.M
	var C, q, D, E, c, k, F, l, n, G, r, H, s, t, w, x i
	var d, J, o, K, L, y, e, N, O, P, Q, z, b, R, T, V i
	var W, X, Y, A, f, Z, aa, B, g, ab, ac, h, ad, ae i
	_, _ = C, H
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0+128)), 0, 4)))
	q = l0 + 156
	D = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if D == 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	if E == 0 {
		goto a
	}
	c = l0 + 168
c:
	j++
	if j&16383 == 0 {
		base.SpinRelax()
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	F = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(k), base.Ui32(k|-2147483648)))
	if k != F {
		goto c
	}
	l = l0 + 164
d:
	j++
	if j&16383 == 0 {
		base.SpinRelax()
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	G = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4))), base.Ui32(n), base.Ui32(n+1)))
	if n != G {
		goto d
	}
	r = 2147483647
	H = Fn9368(m, l, r)
	a = m.M
	s = *I(p.Add(a, u(c)))
	if s&r == 0 {
		goto a
	}
	t = s
e:
	w = 0
	Fn9503(m, c, w, t, w)
	a = m.M
	x = *I(p.Add(a, u(c)))
	if x&2147483647 != 0 {
		t = x
		goto e
	}
a:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4)))
	if d == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4))) = d
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 4)))
	Fn9018(m, d, J-d)
	a = m.M
f:
	o = *I(p.Add(a, v(u(l0))+208))
	if o == 0 {
		goto g
	}
	*I(p.Add(a, v(u(l0))+212)) = o
	Fn9058(m, o)
	a = m.M
g:
	K = *I(p.Add(a, v(u(l0))+116))
	Fn46516(m, l0+112, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	y = l0 + 96
	e = *I(p.Add(a, v(u(l0))+100))
	if e == 0 {
		goto h
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn46503(m, y, N)
	a = m.M
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn46503(m, y, O)
	a = m.M
	Fn9058(m, e)
	a = m.M
h:
	P = *I(p.Add(a, v(u(l0))+84))
	Fn46465(m, l0+80, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	z = l0 + 64
	b = *I(p.Add(a, v(u(l0))+68))
	if b == 0 {
		goto i
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn46502(m, z, R)
	a = m.M
	T = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn46502(m, z, T)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 11027476
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 51, 1))))
	if -1 < V {
		goto j
	}
	W = *I(p.Add(a, v(u(b))+40))
	Fn9058(m, W)
	a = m.M
j:
	Fn9058(m, b)
	a = m.M
i:
	X = *I(p.Add(a, v(u(l0))+52))
	Fn46466(m, l0+48, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	A = l0 + 32
	f = *I(p.Add(a, v(u(l0))+36))
	if f == 0 {
		goto k
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn46501(m, A, Z)
	a = m.M
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	Fn46501(m, A, aa)
	a = m.M
	Fn9058(m, f)
	a = m.M
k:
	B = l0 + 16
	g = *I(p.Add(a, v(u(l0))+20))
	if g == 0 {
		goto l
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn46504(m, B, ab)
	a = m.M
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	Fn46504(m, B, ac)
	a = m.M
	Fn9058(m, g)
	a = m.M
l:
	h = *I(p.Add(a, v(u(l0))+4))
	if h == 0 {
		goto m
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn46500(m, l0, ad)
	a = m.M
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	Fn46500(m, l0, ae)
	a = m.M
	Fn9058(m, h)
	a = m.M
m:
	return l0
b:
	return 0
}
func Fn47698(m *base.Module, l0 int32) int32 {
	var j u
	a := m.M
	var C, q, D, E, c, k, F, l, n, G, r, H, s, t, w, x i
	var d, J, o, K, L, y, e, N, O, P, Q, z, b, R, T, V i
	var W, X, Y, A, f, Z, aa, B, g, ab, ac, h, ad, ae i
	_, _ = C, H
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0+128)), 0, 4)))
	q = l0 + 156
	D = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if D == 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	if E == 0 {
		goto a
	}
	c = l0 + 168
c:
	j++
	if j&16383 == 0 {
		base.SpinRelax()
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	F = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(k), base.Ui32(k|-2147483648)))
	if k != F {
		goto c
	}
	l = l0 + 164
d:
	j++
	if j&16383 == 0 {
		base.SpinRelax()
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	G = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4))), base.Ui32(n), base.Ui32(n+1)))
	if n != G {
		goto d
	}
	r = 2147483647
	H = Fn9368(m, l, r)
	a = m.M
	s = *I(p.Add(a, u(c)))
	if s&r == 0 {
		goto a
	}
	t = s
e:
	w = 0
	Fn9503(m, c, w, t, w)
	a = m.M
	x = *I(p.Add(a, u(c)))
	if x&2147483647 != 0 {
		t = x
		goto e
	}
a:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4)))
	if d == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4))) = d
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 4)))
	Fn9018(m, d, J-d)
	a = m.M
f:
	o = *I(p.Add(a, v(u(l0))+208))
	if o == 0 {
		goto g
	}
	*I(p.Add(a, v(u(l0))+212)) = o
	Fn9058(m, o)
	a = m.M
g:
	K = *I(p.Add(a, v(u(l0))+116))
	Fn46516(m, l0+112, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	y = l0 + 96
	e = *I(p.Add(a, v(u(l0))+100))
	if e == 0 {
		goto h
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn46508(m, y, N)
	a = m.M
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn46508(m, y, O)
	a = m.M
	Fn9058(m, e)
	a = m.M
h:
	P = *I(p.Add(a, v(u(l0))+84))
	Fn46465(m, l0+80, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	z = l0 + 64
	b = *I(p.Add(a, v(u(l0))+68))
	if b == 0 {
		goto i
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn46507(m, z, R)
	a = m.M
	T = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn46507(m, z, T)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 11027476
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 51, 1))))
	if -1 < V {
		goto j
	}
	W = *I(p.Add(a, v(u(b))+40))
	Fn9058(m, W)
	a = m.M
j:
	Fn9058(m, b)
	a = m.M
i:
	X = *I(p.Add(a, v(u(l0))+52))
	Fn46466(m, l0+48, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	A = l0 + 32
	f = *I(p.Add(a, v(u(l0))+36))
	if f == 0 {
		goto k
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn46506(m, A, Z)
	a = m.M
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	Fn46506(m, A, aa)
	a = m.M
	Fn9058(m, f)
	a = m.M
k:
	B = l0 + 16
	g = *I(p.Add(a, v(u(l0))+20))
	if g == 0 {
		goto l
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn46509(m, B, ab)
	a = m.M
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	Fn46509(m, B, ac)
	a = m.M
	Fn9058(m, g)
	a = m.M
l:
	h = *I(p.Add(a, v(u(l0))+4))
	if h == 0 {
		goto m
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn46505(m, l0, ad)
	a = m.M
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	Fn46505(m, l0, ae)
	a = m.M
	Fn9058(m, h)
	a = m.M
m:
	return l0
b:
	return 0
}
func Fn47752(m *base.Module, l0 int32) int32 {
	var j u
	a := m.M
	var C, q, D, E, c, k, F, l, n, G, r, H, s, t, w, x i
	var d, J, o, K, L, y, e, N, O, P, Q, z, b, R, T, V i
	var W, X, Y, A, f, Z, aa, B, g, ab, ac, h, ad, ae i
	_, _ = C, H
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0+128)), 0, 4)))
	q = l0 + 156
	D = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if D == 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	if E == 0 {
		goto a
	}
	c = l0 + 168
c:
	j++
	if j&16383 == 0 {
		base.SpinRelax()
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	F = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(k), base.Ui32(k|-2147483648)))
	if k != F {
		goto c
	}
	l = l0 + 164
d:
	j++
	if j&16383 == 0 {
		base.SpinRelax()
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	G = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4))), base.Ui32(n), base.Ui32(n+1)))
	if n != G {
		goto d
	}
	r = 2147483647
	H = Fn9368(m, l, r)
	a = m.M
	s = *I(p.Add(a, u(c)))
	if s&r == 0 {
		goto a
	}
	t = s
e:
	w = 0
	Fn9503(m, c, w, t, w)
	a = m.M
	x = *I(p.Add(a, u(c)))
	if x&2147483647 != 0 {
		t = x
		goto e
	}
a:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4)))
	if d == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4))) = d
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 4)))
	Fn9018(m, d, J-d)
	a = m.M
f:
	o = *I(p.Add(a, v(u(l0))+208))
	if o == 0 {
		goto g
	}
	*I(p.Add(a, v(u(l0))+212)) = o
	Fn9058(m, o)
	a = m.M
g:
	K = *I(p.Add(a, v(u(l0))+116))
	Fn46516(m, l0+112, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	y = l0 + 96
	e = *I(p.Add(a, v(u(l0))+100))
	if e == 0 {
		goto h
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn46492(m, y, N)
	a = m.M
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn46492(m, y, O)
	a = m.M
	Fn9058(m, e)
	a = m.M
h:
	P = *I(p.Add(a, v(u(l0))+84))
	Fn46472(m, l0+80, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	z = l0 + 64
	b = *I(p.Add(a, v(u(l0))+68))
	if b == 0 {
		goto i
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn46491(m, z, R)
	a = m.M
	T = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn46491(m, z, T)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 11027416
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < V {
		goto j
	}
	W = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, W)
	a = m.M
j:
	Fn9058(m, b)
	a = m.M
i:
	X = *I(p.Add(a, v(u(l0))+52))
	Fn46466(m, l0+48, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	A = l0 + 32
	f = *I(p.Add(a, v(u(l0))+36))
	if f == 0 {
		goto k
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn46490(m, A, Z)
	a = m.M
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	Fn46490(m, A, aa)
	a = m.M
	Fn9058(m, f)
	a = m.M
k:
	B = l0 + 16
	g = *I(p.Add(a, v(u(l0))+20))
	if g == 0 {
		goto l
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn46493(m, B, ab)
	a = m.M
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	Fn46493(m, B, ac)
	a = m.M
	Fn9058(m, g)
	a = m.M
l:
	h = *I(p.Add(a, v(u(l0))+4))
	if h == 0 {
		goto m
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn46489(m, l0, ad)
	a = m.M
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	Fn46489(m, l0, ae)
	a = m.M
	Fn9058(m, h)
	a = m.M
m:
	return l0
b:
	return 0
}
func Fn47920(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, c, n, o, q, r, s, e, t, w, f, x, y, z, A i
	var B, b, C, D, E, F, G, H, g, J, K, L, N, O, P, Q i
	var R, S, h, T, U, d i
	var V j
	_, _, _ = o, R, T
	k = 0
	l = m.G0
	c = l - 256
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18385924, 4)))
	if 3 < n {
		goto d
	}
	o = Fn47844(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = k
c:
	m.G0 = c + 256
	return d
d:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+-48)), 0, 4)))
	e = l1 + s
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 32, 4)))
	f = m.T0[w].(func(*base.Module, i) i)(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		d = 1
		goto c
	}
	b = Fn47148(m, c+8, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn48681(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = Fn47146(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E != 0 {
		h = 1
		goto e
	}
	G = *I(p.Add(a, u(l1)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G+-48)), 0, 4)))
	g = l1 + H
	J = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 32, 4)))
	L = m.T0[K].(func(*base.Module, i) i)(m, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	O = Fn51878(m, L, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	h = O
e:
	T = Fn47150(m, b)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		d = h
		goto c
	}
a:
	return 0
b:
	Q = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	R = Fn47150(m, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn47923(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, c, n, o, q, r, s, e, t, w, f, x, y, z, A i
	var B, b, C, D, E, F, G, H, g, J, K, L, N, O, P, Q i
	var R, S, h, T, U, d i
	var V j
	_, _, _ = o, R, T
	k = 0
	l = m.G0
	c = l - 256
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18385924, 4)))
	if 3 < n {
		goto d
	}
	o = Fn47844(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = k
c:
	m.G0 = c + 256
	return d
d:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+-48)), 0, 4)))
	e = l1 + s
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 32, 4)))
	f = m.T0[w].(func(*base.Module, i) i)(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		d = 1
		goto c
	}
	b = Fn47148(m, c+8, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn48603(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = Fn47146(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E != 0 {
		h = 1
		goto e
	}
	G = *I(p.Add(a, u(l1)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G+-48)), 0, 4)))
	g = l1 + H
	J = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 32, 4)))
	L = m.T0[K].(func(*base.Module, i) i)(m, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	O = Fn51878(m, L, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	h = O
e:
	T = Fn47150(m, b)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		d = h
		goto c
	}
a:
	return 0
b:
	Q = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	R = Fn47150(m, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn50510(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, k, l, n, o, q, c, r, s, t, w, x, y, z i
	var A, B, C, D, E, d, F, G, H, K, L, e, N, O, P, Q i
	var R, S, T i
	var U, V, W, f, X j
	g = m.G0
	b = Fn46436(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+-148)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 60, 4)))
	U = m.T0[o].(func(*base.Module, i) j)(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = b + l
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 52, 4)))
	m.T0[s].(func(*base.Module, i, j))(m, c, U)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, u(l0)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 84, 4)))
	V = m.T0[x].(func(*base.Module, i) j)(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, u(b)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 144, 4)))
	m.T0[A].(func(*base.Module, i, j))(m, b, V)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	W = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4528, 8)))
	f = Fn46674(m, W)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, u(b)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D+-148)), 0, 4)))
	d = b + E
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 80, 4)))
	m.T0[G].(func(*base.Module, i, j))(m, d, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = *I(p.Add(a, u(b)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K+-148)), 0, 4)))
	e = b + L
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 88, 4)))
	m.T0[O].(func(*base.Module, i, j))(m, e, f)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return b
b:
	return 0
a:
	Q = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	m.T0[S].(func(*base.Module, i))(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
	goto b
}
func Fn50693(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, n, b, d, o, e, f, q, r, g, s, t, x, h, w, k i
	var l, y, z i
	var A, B j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(n) <= u(c) {
		goto c
	}
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = A
	l = c + 8
b:
	*I(p.Add(a, v(u(l0))+4)) = l
	return
d:
	Fn9770(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn50960(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = *I(p.Add(a, u(l0)))
	d = c - b
	o = d >> 3
	e = o + 1
	if 536870912 <= u(e) {
		goto e
	}
	f = n - b
	q = f >> 2
	if u(e) < u(q) {
		goto f
	}
	r = e
g:
	if u(f) < 2147483640 {
		goto h
	}
	g = 536870911
i:
	if 536870912 <= u(g) {
		goto d
	}
	s = g << 3
	t = Fn9012(m, s)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = t + d
	B = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = B
	w = h - o<<3
	if d == 0 {
		goto j
	}
	base.MemoryCopy(m, w, b, d)
j:
	*I(p.Add(a, v(u(l0))+8)) = t + s
	k = h + 8
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = w
	if b == 0 {
		l = k
		goto b
	}
	Fn9018(m, b, f)
	a = m.M
	l = k
	goto b
f:
	r = q
	goto g
h:
	g = r
	goto i
a:
	return
}
func Fn51257(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, f, g i
	var d, e j
	*I(p.Add(c, base.MemoryEA(m, v(u(l0)), 456, 4))) = 11104636
	a = Fn48753(m, l0, 11103000)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	d = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(a+160)), 0, 8))) = d
	*I(p.Add(c, v(u(l0))+456)) = 11102568
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 4))) = 11101668
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 136, 8))) = d
	*J(p.Add(c, v(u(a))+128)) = -1
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 172, 8))) = d
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 184, 8))) = d
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 192, 8))) = d
	g = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 224, 1))) = b(g)
	*J(p.Add(c, base.MemoryEA(m, v(u(a+144)), 0, 8))) = d
	*J(p.Add(c, base.MemoryEA(m, v(u(a+152)), 0, 8))) = d
	*I(p.Add(c, v(u(a))+168)) = a + 172
	*I(p.Add(c, v(u(a))+180)) = a + 184
	*J(p.Add(c, base.MemoryEA(m, v(u(a+200)), 0, 8))) = d
	*J(p.Add(c, base.MemoryEA(m, v(u(a+208)), 0, 8))) = d
	*J(p.Add(c, base.MemoryEA(m, v(u(a+216)), 0, 8))) = 4294967296
	*I(p.Add(c, v(u(a))+164)) = 11021644
	base.MemoryFill(m, a+228, i(0), i(208))
	e = -1
	*J(p.Add(c, base.MemoryEA(m, v(u(a+448)), 0, 8))) = e
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 440, 8))) = e
	return a
}
func Fn52174(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, c, o, A, q, f, C, D, E, g, r, d, F, s, G, h i
	var j, l, t, w, H, J, K, L, e, x, N, y, O, P, Q, n i
	_ = J
	z = m.G0
	c = z - 160
	m.G0 = c
	o = m.G4
e:
	A = *I(p.Add(a, base.MemoryEA(m, 0, 14844648, 4)))
	if l1 != 0 {
		goto f
	}
	q = A
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = q
	f = Fn9209(m, l0, l2|4096, c+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if f != -1 {
		goto h
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if D == 27 {
		goto e
	}
i:
	E = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(E+496)), 0, 4))) = g
	r = -1
	if l3&24 == 0 {
		n = r
		goto b
	}
	d = c + 32
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(F)
	s = g + -120
	if 89 < u(s) {
		goto j
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(s<<2)), 11141184, 4)))
	h = d
	j = G
	l = 127
k:
	if l == 0 {
		goto l
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(t)
	w = 1
	if t != 0 {
		h = h + w
		j = j + w
		l = l + -1
		goto k
	}
c:
	K = i(*B(p.Add(a, u(d))))
	if K == 0 {
		goto m
	}
	L = Fn9471(m, d, 276951)
	a = m.M
	if L != 0 {
		goto d
	}
m:
	e = 0
n:
	x = d + e
	if 127 == e {
		goto o
	}
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[19]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(N)
	y = e + 1
	if y != 14 {
		e = y
		goto n
	}
d:
	*I(p.Add(a, v(u(c))+8)) = d
	*I(p.Add(a, v(u(c))+4)) = g
	*I(p.Add(a, u(c))) = l0
	Fn52178(m, 1, 0, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	n = r
b:
	m.G0 = c + 160
	return n
p:
	Fn52184(m, f, l0, 2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	n = f
	goto b
h:
	if -1 < f {
		goto p
	}
	goto i
f:
	q = l1
	goto g
a:
	return 0
j:
	J = Fn9475(m, g, d, 128)
	a = m.M
	goto c
l:
	H = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(H)
	goto c
o:
	O = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(O)
	goto d
}
func Fn52210(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, c, s, t, w, x, y, z, b, A, h, d, j, l, f, n i
	var o, g, q, C, D, e, E, F, G, H, J, K i
	_, _, _, _, _, _ = t, y, C, E, G, J
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *I(p.Add(a, base.MemoryEA(m, 0, 9720784, 4)))
	t = Fn9376(m, s)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if l2&4 == 0 {
		goto b
	}
	x = *I(p.Add(a, k[20]))
	y = Fn9389(m, 7, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18399636, 4)))
	if b != 0 {
		goto c
	}
	A = *I(p.Add(a, k[20]))
	e = A
d:
	E = Fn9391(m, l1, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn9389(m, 10, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = Fn9376(m, e)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		m.G0 = c + 16
		return
	}
a:
	return
c:
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if h != 0 {
		goto e
	}
	o = b
	g = b
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = g
	*I(p.Add(a, u(c))) = o - g
	q = *I(p.Add(a, k[20]))
	C = Fn9386(m, q, 1538979, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = q
	goto d
e:
	d = b + 1
	j = b
	l = h
g:
	if l&255 == 47 {
		goto h
	}
	f = j
i:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if n != 0 {
		d = d + 1
		j = f
		l = n
		goto g
	}
	o = d + 0
	g = f
	goto f
h:
	f = d
	goto i
}
func Fn52305(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, w, h, b, j, d, e, x, o, y, k, c, q, z, r, s i
	var t, A, f, B, C, D, E, F, G, H, J, K, L, N, O, g i
	var l i
	if u(l1) < 2 {
		goto d
	}
	n = l0 + l1<<2 + -4
	w = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	h = n
	b = w
e:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	d = h + -4
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if j != x {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 84, 4)))
	if o == 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if 5 < y {
		goto f
	}
	k = h
	c = d
	q = e
g:
	if c == l0 {
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 4)))
	if 5 < z {
		goto b
	}
	r = -4
	s = c + r
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	if A == j {
		k = k + r
		c = s
		q = t
		goto g
	}
b:
	f = k
h:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 24, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 24, 4)))
	F = *I(p.Add(a, v(u(b))+12))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 84, 4)))
	m.T0[G].(func(*base.Module, i, i))(m, C, E)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto i
	}
	J = *I(p.Add(a, u(f)))
	if J != b {
		f = f + 4
		goto h
	}
	K = *I(p.Add(a, u(c)))
	g = c
	l = K
c:
	if g != l0 {
		h = g
		b = l
		goto e
	}
d:
	return
a:
	g = d
	l = e
	goto c
f:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	m.T0[o].(func(*base.Module, i, i))(m, L, N)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		g = d
		l = b
		goto c
	}
i:
	return
}
func Fn52317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int64 {
	a := m.M
	var z, k, l, c, n, A, o, B, q, C, b, D, r i
	var s, e, f, t, g, h, w d
	var x, y j
	_ = D
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 276, 4)))
	s = base.F64_convert_i32_u(z)
	k = *I(p.Add(a, u(l0)))
	l = l0 + 4
	if k != l {
		goto b
	}
	w = s
	x = 1
c:
	switch l2 {
	case 0, 4:
		goto d
	default:
		y = -1
	case 3:
		goto e
	}
f:
	return y
g:
	y = -1
	goto f
b:
	e = s
	c = k
	f = d(1)
h:
	n = *I(p.Add(a, v(u(l0))+272))
	if n == 0 {
		goto i
	}
	o = c + n
j:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 292, 4)))
	q = m.T0[B].(func(*base.Module, i, i, i) i)(m, l3, o, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto k
	}
	if q != 0 {
		b = q
		goto a
	}
	switch l2 {
	case 0, 4:
		b = 1
		goto a
	default:
		goto g
	case 3:
		goto l
	}
m:
	w = g
	x = base.I64_trunc_sat_f64_u(h)
	goto c
i:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	o = A
	goto j
a:
	t = base.F64_mul(base.F64_add(e, f), d(0.5))
	D = base.B2i32(b < 0)
	if b < 0 {
		goto n
	}
	g = t
o:
	if b < 0 {
		goto p
	}
	h = f
q:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(u(b)>>29)&4)), 0, 4)))
	if r != l {
		e = g
		c = r
		f = h
		goto h
	}
	goto m
k:
	return 0
l:
	b = -1
	goto a
n:
	g = e
	goto o
p:
	h = t
	goto q
e:
	return x
d:
	return base.I64_trunc_sat_f64_u(w)
}
func Fn52564(m *base.Module, l0 int32, l1 int32) int32 {
	var b, a, c, d i
	switch l0 + -1 {
	case 0, 6, 12, 16:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		d = 12
		goto e
	case 4:
		goto f
	case 5:
		goto g
	case 7:
		goto h
	case 8:
		goto i
	case 9, 10, 13, 18:
		goto j
	case 11, 17:
		goto k
	case 14:
		goto a
	case 15:
		goto l
	default:
	}
	switch l0 + -246 {
	case 0:
		goto m
	case 1, 2:
		goto n
	case 3:
		goto o
	case 4:
		goto p
	default:
	case 6:
		goto q
	case 7:
		goto a
	case 8:
		goto r
	}
	d = -1
e:
	return d
q:
	a = -1
	c = 1
	return i(j(a<<(uint(l1<<3+a)%32))^j(a))<<(uint(c)%32) | c
p:
	return 16777215
o:
	return 255
a:
	return l1
l:
	return i(u(l1)>>5)&134217720 + l1&255
k:
	return 8
j:
	return 3
g:
	return 0
h:
	return 20
d:
	return 11
i:
	return 9
c:
	return 6
b:
	return 4
r:
	if 1 < u(i(u(l1)>>8)&255+-247) {
		goto s
	}
	return l1 & 255
n:
	return l1 & 255
f:
	return 22
m:
	return i(u(l1) >> 8)
s:
	b = 768
	return i(u(l1)>>4)&b | l1&255 ^ b
}
func Fn52853(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, l, n, o, q, r, C, D, b, s, t, c, w, x, E, d i
	var F, G, H, J, K, e, f, L, N, O, P, g, h, y, z, A i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 156, 4)))
	l = 9
	if j&l == l {
		h = 2
		goto b
	}
	n = 1
	o = j & n
	q = *I(p.Add(a, v(u(l1))+148))
	switch q + n {
	case 0, 2, 7:
		goto c
	case 1:
		goto g
	case 3, 5, 6:
		h = q
		goto b
	case 4:
		goto h
	default:
	}
a:
	y = *I(p.Add(a, base.MemoryEA(m, 0, 14845504, 4)))
	if y == 1 {
		goto i
	}
	z = 2
j:
	if y != 0 {
		goto k
	}
	A = 4
l:
	return A
d:
	return 3
b:
	return h
c:
	h = 2
	goto b
e:
	e = 0
	f = *I(p.Add(a, v(u(l1))+24))
	if f == e {
		g = e
		goto f
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if L == 0 {
		g = e
		goto f
	}
	N = 0
	O = *I(p.Add(a, k[21]))
	P = Fn9471(m, f, O)
	a = m.M
	g = base.B2i32(P != N)
f:
	if g != 0 {
		goto d
	}
	goto c
h:
	if o != 0 {
		goto c
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, 0, 18459576, 1))))
	if K != 0 {
		goto d
	}
	goto e
g:
	r = *I(p.Add(a, v(u(l1))+120))
	if r == 0 {
		goto a
	}
	C = 0
	D = *I(p.Add(a, base.MemoryEA(m, 0, 14870608, 4)))
	b = D + -9
	if b == C {
		goto a
	}
	s = 5
	if u(b) < u(s) {
		goto m
	}
	t = s
n:
	c = 1
	w = t
o:
	if c == r {
		goto p
	}
	x = w + -1
	if x != 0 {
		c = c << 1
		w = x
		goto o
	}
	goto a
m:
	t = b
	goto n
p:
	if o != 0 {
		goto a
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, 0, 18459576, 1))))
	if E != 0 {
		goto d
	}
	d = *I(p.Add(a, v(u(l1))+24))
	if d == 0 {
		goto a
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if F == 0 {
		goto a
	}
	G = 0
	H = *I(p.Add(a, k[21]))
	J = Fn9471(m, d, H)
	a = m.M
	if J == G {
		goto a
	}
	goto e
i:
	z = 5
	goto j
k:
	A = z
	goto l
}
func Fn53281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var C, c, l, d, D, n, o, q, r, E, s, f, t, F, e, g i
	var G, k, w, x, y, K, L, z, A, N, O i
	var P j
	C = m.G0
	c = C - 32
	m.G0 = c
	l = 16
	d = c + l
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+22)), 0, 1))))
	n = i(u(l1)>>6) & 15
	if n != 0 {
		goto b
	}
	o = 16384
c:
	q = o & 130560
	r = D<<(uint(l)%32)&-131072 | q
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	s = i(u(l1)>>1) & 15
	if s != 0 {
		goto d
	}
	f = r & 16645632
	t = q
e:
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 2))) = h(f)
	F = i(u(f) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+22)), 0, 1))) = b(F)
	*I(p.Add(a, u(d))) = t | E&-131072
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = e
	*I(p.Add(a, v(u(c))+8)) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 851
	*I(p.Add(a, v(u(c))+24)) = 509650
	P = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, u(c))) = P
	g = Fn53750(m, c+8, d, 4, e, e, c, l5, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if g == 0 {
		goto f
	}
	k = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if u(k) < 32769 {
		goto g
	}
	w = 4194304
h:
	if u(k) < 16385 {
		goto i
	}
	x = w
j:
	y = base.I32_div_u_s(x, k)
	K = *I(p.Add(a, u(d)))
	L = base.I32_div_u_s(K&131071, y)
	z = (i(u(y<<1+7)>>3)+24)*L + 273
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 184, 4)))
	if l4 == 0 {
		goto k
	}
	Fn57541(m, A+z, l3, 1, l5)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
k:
	Fn57541(m, A+z+1, l2, 4, l5)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
f:
	m.G0 = c + 32
	return base.B2i32(g != 0)
b:
	o = i(512) << (uint(n) % 32)
	goto c
d:
	f = r | 131072
	t = i(512) << (uint(s) % 32) & 130048
	goto e
a:
	return 0
g:
	w = 2097152
	goto h
i:
	x = 1048576
	goto j
}
func Fn53450(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, b, t, q, d, w, x, y, e, f, r, g, z, A, h i
	var k, c, l, B, C, D, E i
	var s, F j
	_ = C
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if n != 0 {
		e = n
		goto c
	}
	o = 0
	b = Fn59055(m, o, 524, o)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	q = b + 16
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
	d = b + 24
	w = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = w
	*I(p.Add(a, u(q))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = b
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	y = x + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), u(y))
d:
	*I(p.Add(a, u(l0))) = b
	e = b
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	F = j(*U(p.Add(a, v(u(f))+28)))
	if v(base.I64_extend_i32_u(r)+528) <= v(F) {
		h = r
		k = f
		goto b
	}
	g = Fn59052(m, e, 524)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if g != 0 {
		goto e
	}
	c = 0
f:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 516, 8))) = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(c))+512)) = l
	if l == 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 516, 4))) = c
g:
	*I(p.Add(a, v(u(l0))+8)) = c
	B = *I(p.Add(a, v(u(l0))+4))
	if B != 0 {
		goto h
	}
	*I(p.Add(a, v(u(l0))+4)) = c
h:
	C = 12
	D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(12), 4)))))
	E = D + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(12), 4))), u(E))
	return c
a:
	return 0
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4))) = h + 528
	c = k + h
	goto f
e:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	h = A
	k = g
	goto b
}
func Fn53478(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, c, e, f, d, b, o, g, q, r, s, t, w, x, y, z i
	var h, A, B, C, D, E, F, G, j, l i
	_, _ = y, F
	n = m.G0
	c = n - 16
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == f {
		goto c
	}
	d = e
d:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn53366(m, b, 1432)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l1
	g = Fn53398(m, b+24, c+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if g != 0 {
		goto e
	}
	r = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(88), 4))), u(r))
	s = base.AtomicLoad32_8u(m, b, i(116))
	if s != 1 {
		goto b
	}
	t = 0
	base.AtomicStore32_8(m, b, i(116), t)
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4)))
	Fn57688(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 0
	z = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[22])) = z + 1
b:
	j = d + 4
	if j != f {
		d = j
		goto d
	}
c:
	l = 0
f:
	m.G0 = c + 16
	return l
a:
	return 0
e:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	A = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(88), 4))), u(A))
	B = base.AtomicLoad32_8u(m, b, i(116))
	if B != 1 {
		goto g
	}
	C = 0
	base.AtomicStore32_8(m, b, i(116), C)
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4)))
	Fn57688(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 0
	G = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[22])) = G + 1
g:
	if h != 0 {
		l = h
		goto f
	}
	goto b
	goto b
}
func Fn53585(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, h, k, c, s, t, d, w, x, y, z, A, C, D, E, F i
	var e, l, n, f, G, g, H, o, q, K i
	var L j
	_ = x
	r = m.G0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if h != k {
		goto b
	}
	g = -1
c:
	H = g & 127
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))) = b(H)
	o = l0
	q = g
d:
	K = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o+q)), 0, 1))) = b(K)
	return
b:
	c = h + 60
e:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(c+11)), 0, 1))))
	if t < 0 {
		goto f
	}
	d = c
g:
	w = Fn9478(m, d)
	a = m.M
	x = Fn7953(m, l0, d, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn7959(m, l0, 59)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if c+24 != k {
		c = c + 84
		goto e
	}
	F = *I(p.Add(a, v(u(l0))+4))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if e < 0 {
		goto h
	}
	l = e
i:
	n = -1
	f = l + n
	if n < e {
		g = f
		goto c
	}
	*I(p.Add(a, v(u(l0))+4)) = f
	G = *I(p.Add(a, u(l0)))
	o = G
	q = f
	goto d
f:
	d = s
	goto g
a:
	A = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = r
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < C {
		goto j
	}
	D = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, D, E&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
	return
h:
	l = F
	goto i
}
func Fn53943(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, z, j, A, g, k, l, C, D, n, o, q, E, r, h, s i
	var b, c, f, F, G, t, H, J, K, d, e, w, x i
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 47, 1))))
	if y&4 == 0 {
		goto c
	}
	z = *I(p.Add(a, v(u(l0))+40))
	j = z & 1023
	if j != 0 {
		goto d
	}
e:
	return 0
b:
	return x
d:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	r = 0
	h = E
	s = j
	b = r
	c = r
f:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 1))))
	if u((F+-1)&255) < 254 {
		d = b
		e = c
		goto a
	}
	G = *I(p.Add(a, v(u(f))+16))
	t = G & 32767
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 21, 1))))
	if 253 < u((H+-1)&255) {
		goto g
	}
	if u(l1) <= u(t) {
		d = b
		e = c
		goto a
	}
	J = *I(p.Add(a, v(u(f))+4))
	d = i(u(J^-1)>>8)&1 + b
	e = c
a:
	w = s + -1
	if w != 0 {
		h = h + 12
		s = w
		b = d
		c = e
		goto f
	}
	x = d + e
	goto b
c:
	if l1 == 0 {
		goto e
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	g = A
	k = l1
	l = 0
h:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	n = -1
	o = i(u(D^n)>>8)&1 + l
	q = k + n
	if q != 0 {
		g = g + 12
		k = q
		l = o
		goto h
	}
	x = o
	goto b
g:
	if u(l1) <= u(t) {
		d = b
		e = c
		goto a
	}
	K = *I(p.Add(a, v(u(f))+4))
	d = b
	e = i(u(K^-1)>>8)&1 + c
	goto a
}
func Fn54361(m *base.Module, l0 int32) {
	a := m.M
	var j, A, b, d, l, n, o, q, e, f, B, c, g, r, s, t i
	var h, w, x, y, C, D, E, F, z i
	_ = D
	j = 0
	A = m.G0
	b = A - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+-2)), 0, 2))))
	n = 8
	o = l<<(uint(n)%32) | i(u(l)>>(uint(n)%32))
	q = o & 65535
	e = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	f = (j - e) & d
	B = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 42, 1))))
	if B <= -1 {
		goto c
	}
	c = q
a:
	if u(c) < u(e) {
		goto d
	}
	g = *I(p.Add(a, v(u(f))+34))
	r = 24
	s = 65280
	t = 8
	h = *I(p.Add(a, v(u(f))+4))
	w = 24
	x = 65280
	y = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = h<<(uint(w)%32) | h&x<<(uint(y)%32) | (i(u(h)>>(uint(y)%32))&x | i(u(h)>>(uint(w)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = g<<(uint(r)%32) | g&s<<(uint(t)%32) | (i(u(g)>>(uint(t)%32))&s | i(u(g)>>(uint(r)%32)))
	*I(p.Add(a, u(b))) = c
	*I(p.Add(a, v(u(b))+8)) = d
	*I(p.Add(a, v(u(b))+4)) = (e + -1) & d
	C = *I(p.Add(a, k[20]))
	D = Fn9386(m, C, 1557723, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if o&65535 == 0 {
		c = j
		goto a
	}
	c = (e + -1) & (d + q)
	goto a
d:
	if c != 0 {
		goto e
	}
	z = 0
f:
	*I(p.Add(a, v(u(l0))+4)) = z
	m.G0 = b + 32
	return
b:
	return
e:
	z = f + c
	goto f
}
func Fn54511(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, k, l, g, h, w, c, n, o, x, d, q, r, j, s, t i
	var y, z, A, C, D, E, F, G, J, K, L, N, O, e, b i
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 2))))
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 2))))
	l = base.B2i32(f == k)
	if f == 0 {
		b = l
		goto a
	}
	if f != k {
		b = l
		goto a
	}
	g = 8
	h = 1
c:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	c = w + g
	n = -8
	o = c + n
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = x + g
	q = d + n
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	if r&16384 == 0 {
		goto d
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if s != -1 {
		goto e
	}
	e = base.B2i32(j == -1)
b:
	if e == 0 {
		b = e
		goto a
	}
	if u(h) < u(f) {
		g = g + 20
		h = h + 1
		goto c
	}
	b = e
a:
	return b
d:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 1))))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	N = Fn57921(m, F, r, 1, G, J, K, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto f
	}
	e = base.B2i32(N == 0)
	goto b
e:
	t = 0
	if s == -3 {
		b = t
		goto a
	}
	if j == -1 {
		b = t
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 1))))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	D = Fn54512(m, y, z, A, C, base.I64_extend_i32_u(j))
	a = m.M
	E = m.ExcPending
	if E == 0 {
		e = D
		goto b
	}
f:
	return 0
}
func Fn54645(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, f, c, d, l, n, o, q, r, s, t, w, g, h i
	var x, y i
	var z j
	k = m.G0
	b = k - 16
	m.G0 = b
	e = l2 - l1
	if e < 2 {
		goto a
	}
	f = e + -2
	c = 0
d:
	d = l1 + c
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if l != 46 {
		goto e
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+1)), 0, 1))))
	if n == 93 {
		goto f
	}
	if f != c {
		goto c
	}
a:
	Fn17828(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if d == l2 {
		goto a
	}
	Fn54644(m, b+4, l0, l1, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if -1 < q {
		goto g
	}
	r = *I(p.Add(a, u(l3)))
	s = *I(p.Add(a, v(u(l3))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
g:
	z = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8)))
	*J(p.Add(a, u(l3))) = z
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 4))) = t
	w = *I(p.Add(a, v(u(l3))+4))
	g = i(*S(p.Add(a, v(u(l3))+11)))
	if g < 0 {
		goto h
	}
	h = g
i:
	if 2 <= u(h+-1) {
		goto j
	}
	m.G0 = b + 16
	return d + 2
c:
	c = c + 1
	goto d
e:
	if f == c {
		goto a
	}
	goto c
b:
	return 0
j:
	Fn17868(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	h = w
	goto i
}
func Fn54952(m *base.Module, l0 int32, l1 int32) int32 {
	var f u
	a := m.M
	var r, b, c, s, h, t, w, k, d, l, x j
	var n, y, z, o, g, q, A, B, e, C i
	r = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(64), 8)))))
	b = r
	n = 0
b:
	f++
	if f&4095 == 0 {
		base.SpinRelax()
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	z = *I(p.Add(a, u(l0)))
	o = y + (z+-1)&base.I32_wrap_i64(b)<<3
	c = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, o, i(0), 8)))))
	s = j(*U(p.Add(a, u(l0))))
	if v(c) < v(b+s) {
		goto c
	}
	h = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(64), 8)))))
	if h != b {
		b = h
		goto b
	}
c:
	g = 0
	if v(c) <= v(b) {
		e = g
		goto a
	}
	t = j(base.AtomicRmwCmpxchgU64(V(p.Add(a, base.AtomicEA(m, o, i(0), 8))), base.Ui64(c), base.Ui64(b)))
	if t != c {
		goto d
	}
	w = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(64), 8)))))
	if w == b {
		goto e
	}
d:
	q = n + 1
	if u(l1) < u(q) {
		e = g
		goto a
	}
	k = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(64), 8)))))
	if k != b {
		b = k
		n = q
		goto b
	}
	e = g
a:
	return e
f:
	Fn58989(m, 1430748, 340055, 389)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	A = *I(p.Add(a, u(l0)))
	B = *I(p.Add(a, v(u(l0))+4))
	d = c
h:
	f++
	if f&16383 == 0 {
		base.SpinRelax()
	}
	l = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, B+(A+-1)&base.I32_wrap_i64(d)<<3, i(0), 8)))))
	if v(d) < v(l) {
		d = l
		goto h
	}
	x = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(64), 8)))))
	if b != x {
		goto f
	}
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(64), 8))), v(d))
	e = base.B2i32(d != b)
	goto a
g:
	return 0
}
func Fn55009(m *base.Module, l0 int32, l1 int64, l2 int64) {
	a := m.M
	var y, b, c, z, A, B i
	var d, e, f, g, k, l, n, o, q, r, s, t, w, x j
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 2))))
	c = 8
	z = b<<(uint(c)%32) | i(u(b)>>(uint(c)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(y)), 6, 2))) = h(z)
	if l1 == 9223372036854775807 {
	} else {
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = l1
		A = *I(p.Add(a, u(l0)))
		d = 56
		e = 65280
		f = 40
		g = 16711680
		k = 24
		l = 4278190080
		n = 8
		*J(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8))) = l1<<(uint(d)%64) | l1&e<<(uint(f)%64) | (l1&g<<(uint(k)%64) | l1&l<<(uint(n)%64)) | (j(v(l1)>>(uint(n)%64))&l | j(v(l1)>>(uint(k)%64))&g | (j(v(l1)>>(uint(f)%64))&e | j(v(l1)>>(uint(d)%64))))
	}
	if l2 == 9223372036854775807 {
	} else {
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = l2
		B = *I(p.Add(a, u(l0)))
		o = 56
		q = 65280
		r = 40
		s = 16711680
		t = 24
		w = 4278190080
		x = 8
		*J(p.Add(a, base.MemoryEA(m, v(u(B)), 16, 8))) = l2<<(uint(o)%64) | l2&q<<(uint(r)%64) | (l2&s<<(uint(t)%64) | l2&w<<(uint(x)%64)) | (j(v(l2)>>(uint(x)%64))&w | j(v(l2)>>(uint(t)%64))&s | (j(v(l2)>>(uint(r)%64))&q | j(v(l2)>>(uint(o)%64))))
	}
	return
}
func Fn55029(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, b, e, q, E, F, r, s, G, H, c, t, w, d, x i
	var y, z, A, f, J, g, K, L, N, O, P, h, Q, j, B, R i
	var C, l, D i
	_ = G
	n = m.G0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	b = l0 + 36
	if o == b {
		goto d
	}
	e = o
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if q == 0 {
		goto f
	}
	E = Fn54975(m, q)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	Fn9058(m, E)
	a = m.M
f:
	r = *I(p.Add(a, v(u(e))+4))
	if r != b {
		e = r
		goto e
	}
d:
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18408880, 4)))
	if s == -1 {
		goto g
	}
	G = Fn57604(m, s)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*I(p.Add(a, k[23])) = -1
g:
	c = l0 + 124
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if t == w {
		goto h
	}
	d = t
i:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if x == 0 {
		goto j
	}
	Fn9058(m, x)
	a = m.M
j:
	*I(p.Add(a, u(d))) = 0
	y = d + 4
	if y != w {
		d = y
		goto i
	}
h:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if z == 0 {
		goto k
	}
	Fn9058(m, z)
	a = m.M
	*I(p.Add(a, v(u(c))+12)) = 0
k:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if A == 0 {
		goto l
	}
	Fn9058(m, A)
	a = m.M
	*I(p.Add(a, v(u(c))+16)) = 0
l:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if f == 0 {
		goto m
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(f+-4)), 0, 4)))
	Fn9058(m, f-J)
	a = m.M
m:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 244, 4)))
	if g == 0 {
		goto n
	}
	Fn53150(m, g+72)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto o
	}
	Fn9058(m, g)
	a = m.M
n:
	Fn53150(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn53150(m, l0+88)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	h = *I(p.Add(a, u(c)))
	if h == 0 {
		goto p
	}
	*I(p.Add(a, v(u(l0))+128)) = h
	Fn9058(m, h)
	a = m.M
p:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if Q == 0 {
		goto c
	}
	*I(p.Add(a, v(u(b))+8)) = 0
	j = *I(p.Add(a, v(u(b))+4))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	R = *I(p.Add(a, u(b)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(B)), 4, 4))) = C
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = B
	if j == b {
		goto c
	}
	l = j
q:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	Fn9058(m, l)
	a = m.M
	if D != b {
		l = D
		goto q
	}
c:
	return l0
b:
	return 0
a:
	m.ExcPending = 0
	m.G0 = n
	Fn8954(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.ExcPending = 0
	m.G0 = n
	Fn8954(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn55198(m *base.Module, l0 int32, l1 int32) {
	var l u
	a := m.M
	var n, f, b, o, c, q, r, e, d, g, h, s, t, w, x, y i
	var j, z, A, k, B, C, D i
	_ = D
	n = m.G0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if f == 0 {
		goto c
	}
	Fn9058(m, f)
	a = m.M
	*I(p.Add(a, u(l1))) = 0
c:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 792, 4)))
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(204), 4)))))
	c = o
b:
	l++
	if l&8191 == 0 {
		base.SpinRelax()
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4)))
	e = q + r&c<<3
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4)))))
	g = c + 1
	if d != g {
		goto d
	}
	h = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(204), 4))), base.Ui32(c), base.Ui32(d)))
	if h == c {
		goto e
	}
	c = h
	goto b
f:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	*I(p.Add(a, u(l1))) = t
	w = *I(p.Add(a, v(u(b))+68))
	x = w + d
	y = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), u(x))
	j = *I(p.Add(a, u(l1)))
	if j == y {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(812), 4)))))
	k = z + 32
	if u(k) <= u(A) {
		goto g
	}
	Fn58989(m, 10744, 505913, 836)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto h
	}
	goto f
d:
	if d < g {
		goto a
	}
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(204), 4)))))
	c = s
	goto b
g:
	D = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l0, i(812), 4))), base.Ui32(k)))
	goto a
h:
	m.ExcPending = 0
	m.G0 = n
	Fn8954(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	return
}
func Fn55667(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, W, b, f, g, L, X, Y, o, c, d, e, q, r, s, t i
	var w, x, N, Z, O, aa, P, ab, Q, y, l, K, ac, ad, R, ae i
	var S, T, af, z, U, ag, ah, V, ai, aj, ak, al, am, n i
	var h, A, B, C, D, E, F, G, k, an, ao j
	_ = aj
	H = 0
	W = m.G0
	b = W - 80
	m.G0 = b
	f = b + 24
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	if u(L) < 52 {
		x = H
		goto c
	}
	X = Fn55512(m, f, g, L)
	a = m.M
	if X == 0 {
		x = H
		goto c
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if Y != 5 {
		x = H
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	c = 24
	d = 65280
	e = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = o<<(uint(c)%32) | o&d<<(uint(e)%32) | (i(u(o)>>(uint(e)%32))&d | i(u(o)>>(uint(c)%32)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4))) = q<<(uint(c)%32) | q&d<<(uint(e)%32) | (i(u(q)>>(uint(e)%32))&d | i(u(q)>>(uint(c)%32)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4))) = r<<(uint(c)%32) | r&d<<(uint(e)%32) | (i(u(r)>>(uint(e)%32))&d | i(u(r)>>(uint(c)%32)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4))) = s<<(uint(c)%32) | s&d<<(uint(e)%32) | (i(u(s)>>(uint(e)%32))&d | i(u(s)>>(uint(c)%32)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4))) = t<<(uint(c)%32) | t&d<<(uint(e)%32) | (i(u(t)>>(uint(e)%32))&d | i(u(t)>>(uint(c)%32)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4))) = w<<(uint(c)%32) | w&d<<(uint(e)%32) | (i(u(w)>>(uint(e)%32))&d | i(u(w)>>(uint(c)%32)))
	h = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 8)))
	A = 56
	B = 65280
	C = 40
	D = 16711680
	E = 24
	F = 4278190080
	G = 8
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8))) = h<<(uint(A)%64) | h&B<<(uint(C)%64) | (h&D<<(uint(E)%64) | h&F<<(uint(G)%64)) | (j(v(h)>>(uint(G)%64))&F | j(v(h)>>(uint(E)%64))&D | (j(v(h)>>(uint(C)%64))&B | j(v(h)>>(uint(A)%64))))
	k = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 44, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 8))) = k<<(uint(A)%64) | k&B<<(uint(C)%64) | (k&D<<(uint(E)%64) | k&F<<(uint(G)%64)) | (j(v(k)>>(uint(G)%64))&F | j(v(k)>>(uint(E)%64))&D | (j(v(k)>>(uint(C)%64))&B | j(v(k)>>(uint(A)%64))))
	x = 1
c:
	if x != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 208292
	N = 3863
	Fn52178(m, N, 0, b+16)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	n = N
b:
	m.G0 = b + 80
	return n
f:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	if O == aa {
		y = O
		goto g
	}
	P = Fn55584(m, l0, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if P != 0 {
		n = P
		goto b
	}
	Q = *I(p.Add(a, v(u(b))+52))
	*I(p.Add(a, v(u(l1))+32)) = Q
	y = Q
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6952, 4)))
	K = 0
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 68, 4)))
	switch ac + -2 {
	case 0, 1:
		goto h
	case 2:
		goto i
	default:
		z = K
	}
d:
	if z != 0 {
		goto j
	}
	*I(p.Add(a, u(b))) = 37287
	U = 3863
	Fn52178(m, U, 0, b)
	a = m.M
	ag = m.ExcPending
	if ag == 0 {
		n = U
		goto b
	}
a:
	return 0
j:
	an = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8)))
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8)))
	ah = *I(p.Add(a, v(u(b))+56))
	V = Fn55666(m, l0, l1, an, ao, ah, l2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if V == 0 {
		goto k
	}
	aj = Fn55584(m, l0, l1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	n = V
	goto b
e:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(T+y<<2)), 0, 4)))
	z = af
	goto d
i:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 316, 4)))
	S = *I(p.Add(a, v(u(l))+312))
	if u((ae-S)>>2) <= u(y) {
		z = K
		goto d
	}
	T = S
	goto e
h:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 100, 4)))
	R = *I(p.Add(a, v(u(l))+96))
	if u(y) < u((ad-R)>>2) {
		T = R
		goto e
	}
	z = K
	goto d
k:
	al = Fn55567(m, l0+180, l1, b+40)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	n = al
	goto b
}
func Fn55695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, l, n, e, c, f, x, o, y, q, g, h, d, z, A, r i
	var C, s, D, t, w i
	var E j
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if k != 0 {
		goto d
	}
	l = l1 + 4
	g = l
	h = l
a:
	d = Fn9012(m, 24)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = 0
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = E
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = d
	*I(p.Add(a, v(u(d))+8)) = g
	A = *I(p.Add(a, u(l1)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if r == 0 {
		goto f
	}
	*I(p.Add(a, u(l1))) = r
f:
	C = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, C, d)
	a = m.M
	s = 1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = D + s
	t = d
	w = s
g:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(w)
	*I(p.Add(a, u(l0))) = t
	return
d:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	e = *I(p.Add(a, u(l2)))
	c = k
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if u(e) < u(f) {
		goto h
	}
	if e != f {
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	if u(x) <= u(n) {
		goto c
	}
h:
	o = *I(p.Add(a, u(c)))
	if o != 0 {
		c = o
		goto b
	}
	g = c
	h = c
	goto a
i:
	g = c
	h = c + 4
	goto a
c:
	if u(f) < u(e) {
		goto j
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	if !(u(y) < u(n)) {
		t = c
		w = 0
		goto g
	}
j:
	q = *I(p.Add(a, v(u(c))+4))
	if q != 0 {
		c = q
		goto b
	}
	goto i
e:
	return
}
func Fn55996(m *base.Module, l0 int32) {
	var r u
	a := m.M
	var s, d, t, e, c, f, w, x, y, z, g, A, h, C, l, D i
	var E, F, n, G i
	var o, q, H, K j
	_, _ = A, K
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	d = s + -1
	*I(p.Add(a, v(u(l0))+48)) = d
	if d == 0 {
		goto c
	}
	t = *I(p.Add(a, v(u(l0))+40))
	if t == 0 {
		goto a
	}
	e = 0
	c = e
	f = e
d:
	r++
	if r&8191 == 0 {
		base.SpinRelax()
	}
	w = *I(p.Add(a, v(u(l0))+32))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+c)), 0, 4)))
	y = 0
	z = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427020, 1))))
	if z&16 == y {
		goto b
	}
	g = 0
	A = 18427480
	o = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, g, i(18427480), 8)))))
	q = o + -1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, g, i(18427480), 8))), v(q))
	H = *J(p.Add(a, base.MemoryEA(m, 0, 18427496, 8)))
	if H < o {
		goto b
	}
	*J(p.Add(a, k[24])) = q
b:
	K = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, x, i(336), 8))), base.Ui64(j(1))))
	h = f + 1
	C = *I(p.Add(a, v(u(l0))+40))
	if u(h) < u(C) {
		c = c + 4
		f = h
		goto d
	}
a:
	return
c:
	l = *I(p.Add(a, v(u(l0))+32))
	if l == 0 {
		goto e
	}
	D = *I(p.Add(a, v(u(l0))+40))
	Fn55995(m, l, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto f
	}
	F = *I(p.Add(a, v(u(l0))+32))
	Fn9058(m, F)
	a = m.M
	*I(p.Add(a, v(u(l0))+32)) = 0
e:
	n = *I(p.Add(a, v(u(l0))+36))
	if n == 0 {
		goto g
	}
	Fn9058(m, n)
	a = m.M
	*I(p.Add(a, v(u(l0))+36)) = 0
g:
	G = 0
	*B(p.Add(a, v(u(l0))+4)) = b(G)
	*J(p.Add(a, v(u(l0))+40)) = 0
	goto a
f:
	return
}
func Fn56077(m *base.Module, l0 int32) int64 {
	a := m.M
	var ac, ad, aX, aY, ae, aZ, a0, af, a1, n, ag, a2, g, ah, o, ai i
	var q, r, aj, s, t, ak, w, al, x, am, an, ao, ap, aq, a3, a4 i
	var ar, y, z, as, A, at, C, au, av, h, a5, D, a6, a7, a8, aw i
	var ax, a9, ba, bb, e, bc, c, f, bd, E, be, F, G, bf, ay, k i
	var az, bg, bh, H, bi, aA, J, K, aB, L, aC, N, aD, aE, aF, l i
	var O, aG, P, Q, aH, R, aI, S, aJ, aK, bj, bk, T, V, aL, W i
	var aM, X, aN, aO, Y, Z, aP, aa, aQ, ab, aR, aS, d, bl, bm, bn i
	var aT i
	var aU, bo, bp, bq, aV, aW j
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if ac == 0 {
		goto h
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 44, 4)))
	if ad != 0 {
		ae = ad
		goto i
	}
h:
	aX = m.G1
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX+384)), 0, 4)))
	ae = aY
i:
	Fn52817(m, l0, ae)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto c
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 216, 4))) = 102121
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 564, 4)))
	n = a1 + 132
	ag = 0
	a2 = m.G0
	g = a2 - 16
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	if u(o) <= u(ah) {
		aq = ag
		goto d
	}
	ai = 0
	q = ah
	r = -1
j:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if aj == 0 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4))) = aj
	s = 0
	t = g + 8
l:
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if ak == 0 {
		goto m
	}
	w = 0
	al = r - s
n:
	x = 1
	am = al + x
	if i(u(ak)>>(uint(w)%32))&x == 0 {
		w = w + x
		al = am
		goto n
	}
	h = am
e:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 572, 4)))
	if u(a5) <= u(h) {
		aT = af
		aW = 0
		goto o
	}
	D = h
	aU = 0
p:
	a6 = *I(p.Add(a, v(u(l0))+504))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 688, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 32, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(a8+D<<2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(a6)), 4, 4))) = aw
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 100, 4)))
	bo = j(*U(p.Add(a, base.MemoryEA(m, v(u(ax)), 376, 4))))
	bp = j(*U(p.Add(a, base.MemoryEA(m, 0, 14870640, 4))))
	a9 = Fn53961(m, ax)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto c
	}
	bq = base.I64_div_u_s(bo*bp<<1, base.I64_extend_i32_u(a9))
	aV = bq + aU
	bb = *I(p.Add(a, v(u(l0))+564))
	e = bb + 132
	bc = m.G0
	c = bc - 16
	f = D + 1
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if u(bd) <= u(f) {
		d = -1
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	be = *I(p.Add(a, u(e)))
	F = i(u(f) >> 5)
	G = be + F<<2
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = bf
	ay = 3
	k = i(u(f)>>(uint(ay)%32)) & ay
	if k == 0 {
		goto f
	}
	if k == 0 {
		goto f
	}
	base.MemoryFill(m, c+8, i(0), k)
f:
	az = c + 8 | k
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))))
	bh = bg & (i(255) << (uint(f&7) % 32))
	*B(p.Add(a, u(az))) = b(bh)
	H = *I(p.Add(a, v(u(c))+8))
	if G != E {
		goto q
	}
	bi = *I(p.Add(a, v(u(e))+8))
	aA = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = H & (bi ^ aA)
	J = 0
	K = f&-32 + aA
r:
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12+J)), 0, 1))))
	if aB == 0 {
		goto s
	}
	L = 0
	aC = K
t:
	N = 1
	aD = aC + N
	if i(u(aB)>>(uint(L)%32))&N == 0 {
		L = L + N
		aC = aD
		goto t
	}
	d = aD
a:
	bl = *I(p.Add(a, v(u(l0))+572))
	if u(d) < u(bl) {
		D = d
		aU = aV
		goto p
	}
	bm = *I(p.Add(a, v(u(l0))+504))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 12, 4)))
	aT = bn
	aW = aV
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(aT)), 216, 4))) = 9359917
	return aW
c:
	return 0
g:
	h = -1
	goto e
d:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	a4 = *I(p.Add(a, v(u(n))+8))
	ar = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = a3 & (a4 ^ ar)
	y = ag
	z = aq + ar
u:
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+12+y)), 0, 1))))
	if as == 0 {
		goto v
	}
	A = 0
	at = z
w:
	C = 1
	au = at + C
	if i(u(as)>>(uint(A)%32))&C == 0 {
		A = A + C
		at = au
		goto w
	}
	h = au
	goto e
x:
	aq = ao << 5
	goto d
k:
	ao = ai + 1
	ap = q + 4
	if u(ap) < u(o) {
		ai = ao
		q = ap
		r = r + 32
		goto j
	}
	goto x
m:
	an = s + -8
	if an != -32 {
		s = an
		t = t + 1
		goto l
	}
	goto g
v:
	av = y + 1
	if av != 4 {
		y = av
		z = z + 8
		goto u
	}
	goto g
b:
	d = -1
	goto a
q:
	if H != 0 {
		goto y
	}
	aF = G
	l = F<<5 | 31
z:
	O = aF + 4
	if u(E) <= u(O) {
		goto A
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if aG == 0 {
		aF = O
		l = l + 32
		goto z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = aG
	P = 0
	Q = l
B:
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12+P)), 0, 1))))
	if aH == 0 {
		goto C
	}
	R = 0
	aI = Q
D:
	S = 1
	aJ = aI + S
	if i(u(aH)>>(uint(R)%32))&S == 0 {
		R = R + S
		aI = aJ
		goto D
	}
	d = aJ
	goto a
s:
	aE = J + 1
	if aE != 4 {
		J = aE
		K = K + 8
		goto r
	}
	goto b
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = H
	Y = 0
	Z = F<<5 + -1
E:
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12+Y)), 0, 1))))
	if aP == 0 {
		goto F
	}
	aa = 0
	aQ = Z
G:
	ab = 1
	aR = aQ + ab
	if i(u(aP)>>(uint(aa)%32))&ab == 0 {
		aa = aa + ab
		aQ = aR
		goto G
	}
	d = aR
	goto a
A:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	bk = *I(p.Add(a, v(u(e))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = bj & (bk ^ -1)
	T = 0
	V = c + 12
H:
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	if aL == 0 {
		goto I
	}
	W = 0
	aM = l - T
J:
	X = 1
	aN = aM + X
	if i(u(aL)>>(uint(W)%32))&X == 0 {
		W = W + X
		aM = aN
		goto J
	}
	d = aN
	goto a
C:
	aK = P + 1
	if aK != 4 {
		P = aK
		Q = Q + 8
		goto B
	}
	goto b
I:
	aO = T + -8
	if aO != -32 {
		T = aO
		V = V + 1
		goto H
	}
	goto b
F:
	aS = Y + 1
	if aS != 4 {
		Y = aS
		Z = Z + 8
		goto E
	}
	goto b
	goto b
}
func Fn56721(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, d, o, q, r, s, t, w, x, y, z, A, B, C, D i
	var E, F, G, b, e, f, g, H, J, K, L, N, O, c, h, j i
	var k, P, Q, R i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, v(u(l0))+4))
	d = Fn56804(m, l, n, -1, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = d
	if d != 0 {
		goto b
	}
	return 0
a:
	return 0
b:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 184, 4)))
	r = *I(p.Add(a, v(u(l0))+4))
	Fn57541(m, q+24, 27, 2, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 184, 4)))
	x = *I(p.Add(a, v(u(l0))+4))
	Fn57541(m, w+38, 0, 1, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 184, 4)))
	B = *I(p.Add(a, v(u(l0))+4))
	Fn56722(m, l0, A+72, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 184, 4)))
	F = *I(p.Add(a, u(l1)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 184, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 64, 4)))
	e = 24
	f = 65280
	g = 8
	H = *I(p.Add(a, v(u(l0))+4))
	Fn57541(m, E+12, b<<(uint(e)%32)|b&f<<(uint(g)%32)|(i(u(b)>>(uint(g)%32))&f|i(u(b)>>(uint(e)%32))), 4, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *I(p.Add(a, u(l1)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 184, 4)))
	N = *I(p.Add(a, u(l0)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 184, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	h = 24
	j = 65280
	k = 8
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Fn57541(m, L+64, c<<(uint(h)%32)|c&j<<(uint(k)%32)|(i(u(c)>>(uint(k)%32))&j|i(u(c)>>(uint(h)%32))), 4, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, u(l0)))
	return R
}
func Fn56860(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, g, c, h, j, l, d, n, o, e, q, r, s, t, w, x i
	var y, z, A, B, C, f, D i
	_, _, _, _ = s, x, B, C
	if l0 == l1 {
		goto c
	}
	b = l0
d:
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if g != 0 {
		goto e
	}
	c = 0
	base.AtomicStore32_8(m, b+5, c, c)
e:
	h = 0
	j = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if j == h {
		goto f
	}
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if l != -268435456 {
		goto g
	}
f:
	d = 536870912
	n = 0
	o = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(d)))
	if o+d <= n {
		goto h
	}
	e = b + 4
	q = base.AtomicLoad32_8u(m, e, i(0))
	if q != 1 {
		goto a
	}
	r = 0
	s = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, e, i(0), 1)), 255, base.Ui32(i(1)), base.Ui32(r)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	Fn57688(m, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = 0
	y = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[22])) = y + 1
a:
	f = b + 136
	if f != l1 {
		b = f
		goto d
	}
c:
	return
h:
	Fn58989(m, 0, 500378, 399)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if z == -536870912 {
		goto i
	}
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if A != -805306368 {
		goto j
	}
i:
	B = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(i(536870912))))
	goto a
b:
	return
j:
	C = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(i(1))))
	goto a
}
func Fn56930(m *base.Module, l0 int32) {
	a := m.M
	var l, n, b, d, f, o, e, g, q, h, r, c, s, t, w, x i
	var y, z, A, B, C, D, E i
	var F, G j
	_, _ = B, D
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 68, 4)))
	if f == l {
		c = d
		goto c
	}
	o = *I(p.Add(a, v(u(d))+64))
	e = o
	g = f * 136
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 345
	*I(p.Add(a, v(u(b))+24)) = 512797
	F = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+8)) = F
	Fn58611(m, e, 0, b+8)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = g + -136
	if h != 0 {
		e = e + 136
		g = h
		goto d
	}
	r = *I(p.Add(a, k[25]))
	c = r
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 98424, 4)))
	*I(p.Add(a, v(u(c))+v(k[26]))) = s + 1
	Fn56931(m, c+98376, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	w = *I(p.Add(a, k[25]))
	Fn56931(m, w+98392, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = *I(p.Add(a, k[25]))
	Fn56931(m, y+98408, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	D = Fn56859(m, b+23)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		m.G0 = b + 32
		return
	}
a:
	return
b:
	A = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	B = Fn56859(m, b+23)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
	goto a
}
func Fn57092(m *base.Module, l0 int32, l1 int32) int32 {
	var f u
	a := m.M
	var r, b, c, s, h, t, w, k, d, l, x j
	var n, y, z, o, g, q, A, B, e, C i
	r = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(64), 8)))))
	b = r
	n = 0
b:
	f++
	if f&4095 == 0 {
		base.SpinRelax()
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	z = *I(p.Add(a, u(l0)))
	o = y + (z+-1)&base.I32_wrap_i64(b)<<3
	c = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, o, i(0), 8)))))
	s = j(*U(p.Add(a, u(l0))))
	if v(c) < v(b+s) {
		goto c
	}
	h = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(64), 8)))))
	if h != b {
		b = h
		goto b
	}
c:
	g = 0
	if v(c) <= v(b) {
		e = g
		goto a
	}
	t = j(base.AtomicRmwCmpxchgU64(V(p.Add(a, base.AtomicEA(m, o, i(0), 8))), base.Ui64(c), base.Ui64(b)))
	if t != c {
		goto d
	}
	w = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(64), 8)))))
	if w == b {
		goto e
	}
d:
	q = n + 1
	if u(l1) < u(q) {
		e = g
		goto a
	}
	k = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(64), 8)))))
	if k != b {
		b = k
		n = q
		goto b
	}
	e = g
a:
	return e
f:
	Fn58989(m, 1430748, 340055, 389)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	A = *I(p.Add(a, u(l0)))
	B = *I(p.Add(a, v(u(l0))+4))
	d = c
h:
	f++
	if f&16383 == 0 {
		base.SpinRelax()
	}
	l = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, B+(A+-1)&base.I32_wrap_i64(d)<<3, i(0), 8)))))
	if v(d) < v(l) {
		d = l
		goto h
	}
	x = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(64), 8)))))
	if b != x {
		goto f
	}
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(64), 8))), v(d))
	e = base.B2i32(d != b)
	goto a
g:
	return 0
}
func Fn57181(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var n, o, q, e, r, h, l, s, t, w, x, y, f, c, z, A i
	var C, D, E, F, G, H, K, L, N, d i
	var O, g j
	_ = F
	n = m.G1
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+520)), 0, 1))))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 264, 4)))
	e = 10
	r = i(*B(p.Add(a, base.MemoryEA(m, 0, 18416393, 1))))
	if r != 0 {
		d = e
		goto a
	}
	if o&1 != 0 {
		d = e
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 6224, 4)))
	l = base.I32_rotl(h+-512, i(23))
	if 7 < u(l) {
		goto c
	}
	if i(1)<<(uint(l)%32)&139 == 0 {
		goto c
	}
	if h != 4096 {
		d = e
		goto a
	}
c:
	s = 1
	*B(p.Add(a, v(u(l1))+236)) = b(s)
	t = *I(p.Add(a, k[27]))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 80, 4)))
	Fn53896(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = *I(p.Add(a, k[27]))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 80, 4)))
	O = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 288, 8)))
	g = O + 1
	if g == 0 {
		goto d
	}
	*J(p.Add(a, v(u(f))+288)) = g
d:
	c = *I(p.Add(a, v(u(f))+284))
	z = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), u(z))
	A = base.AtomicLoad32_8u(m, c, i(28))
	if A != 1 {
		goto e
	}
	C = 0
	base.AtomicStore32_8(m, c, i(28), C)
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn57688(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = 0
	G = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[22])) = G + 1
e:
	H = *I(p.Add(a, v(u(l1))+264))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 6208, 4)))
	L = Fn57182(m, l1, l1, g, K, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	d = L
a:
	return d
b:
	return 0
}
func Fn57298(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A i
	var B, C j
	c = m.G0
	a = c - 32
	m.G0 = a
	Fn57274(m, a+20, l0, l1)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn57275(m, a+8, l0, l1)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	f = Fn57297(m, a+20, a+8, 13904)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	t = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 19, 1))))
	if -1 < t {
		goto d
	}
	w = *I(p.Add(b, v(u(a))+8))
	x = *I(p.Add(b, v(u(a))+16))
	Fn9018(m, w, x&2147483647)
	b = m.M
d:
	y = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 31, 1))))
	if -1 < y {
		goto e
	}
	z = *I(p.Add(b, v(u(a))+20))
	A = *I(p.Add(b, v(u(a))+28))
	Fn9018(m, z, A&2147483647)
	b = m.M
e:
	m.G0 = a + 32
	return f
a:
	return 0
b:
	o = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	q = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 31, 1))))
	if -1 < q {
		goto f
	}
	r = *I(p.Add(b, v(u(a))+20))
	s = *I(p.Add(b, v(u(a))+28))
	Fn9018(m, r, s&2147483647)
	b = m.M
f:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	goto a
c:
	h = i(m.ExcTag)
	B = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	k = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 19, 1))))
	if -1 < k {
		goto g
	}
	l = *I(p.Add(b, v(u(a))+8))
	n = *I(p.Add(b, v(u(a))+16))
	Fn9018(m, l, n&2147483647)
	b = m.M
g:
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(B)
		m.ExcPending = 1
	}
	goto b
}
func Fn57299(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A i
	var B, C j
	c = m.G0
	a = c - 32
	m.G0 = a
	Fn57275(m, a+20, l0, l1)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn57274(m, a+8, l0, l1)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	f = Fn57297(m, a+20, a+8, 13905)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	t = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 19, 1))))
	if -1 < t {
		goto d
	}
	w = *I(p.Add(b, v(u(a))+8))
	x = *I(p.Add(b, v(u(a))+16))
	Fn9018(m, w, x&2147483647)
	b = m.M
d:
	y = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 31, 1))))
	if -1 < y {
		goto e
	}
	z = *I(p.Add(b, v(u(a))+20))
	A = *I(p.Add(b, v(u(a))+28))
	Fn9018(m, z, A&2147483647)
	b = m.M
e:
	m.G0 = a + 32
	return f
a:
	return 0
b:
	o = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	q = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 31, 1))))
	if -1 < q {
		goto f
	}
	r = *I(p.Add(b, v(u(a))+20))
	s = *I(p.Add(b, v(u(a))+28))
	Fn9018(m, r, s&2147483647)
	b = m.M
f:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	goto a
c:
	h = i(m.ExcTag)
	B = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	k = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 19, 1))))
	if -1 < k {
		goto g
	}
	l = *I(p.Add(b, v(u(a))+8))
	n = *I(p.Add(b, v(u(a))+16))
	Fn9018(m, l, n&2147483647)
	b = m.M
g:
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(B)
		m.ExcPending = 1
	}
	goto b
}
func Fn57440(m *base.Module, l0 int32) {
	a := m.M
	var h, c, j, l, n, o, q, d, r, s, t, w, x, e, y, z i
	var A, C, D, f, E, F, G, H, J, g, K, L, N, O, P i
	_, _, _, _, _ = l, s, z, F, L
	if l0 == 0 {
		goto b
	}
	h = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18416232, 4)))
	if c == h {
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	l = m.T0[j].(func(*base.Module, i) i)(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 0
	*I(p.Add(a, k[32])) = o
c:
	q = 0
	d = *I(p.Add(a, k[28]))
	if d == q {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = 0
	*I(p.Add(a, k[28])) = w
d:
	x = 0
	e = *I(p.Add(a, k[29]))
	if e == x {
		goto e
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = 0
	*I(p.Add(a, k[29])) = C
e:
	D = 0
	f = *I(p.Add(a, k[30]))
	if f == D {
		goto f
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = 0
	*I(p.Add(a, k[30])) = H
f:
	J = 0
	g = *I(p.Add(a, k[31]))
	if g == J {
		goto g
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	L = m.T0[K].(func(*base.Module, i) i)(m, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = 0
	*I(p.Add(a, k[31])) = O
g:
	P = 0
	*B(p.Add(a, base.MemoryEA(m, 0, 18416236, 1))) = b(P)
b:
	return
a:
	return
}
func Fn58271(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, d, e, c, o, q, h, r, s, t, f, w, x, y, z i
	var g, k, A, C i
	var D, l j
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	if n != 1 {
		k = 10
		goto c
	}
	b = *I(p.Add(a, v(u(l1))+4))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if u(d) < u(e) {
		goto d
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	D = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	l = base.I64_extend_i32_u(d - e)
	if v(D) < v(l) {
		goto e
	}
	o = *I(p.Add(a, u(l1)))
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(236), 4)))))
	h = 10
	if d == e {
		f = h
		goto b
	}
	if q != 10 {
		f = h
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	s = Fn58277(m, c, l1, r, l)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = s
b:
	w = *I(p.Add(a, u(c)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+o<<2)), 0, 4)))
	y = *I(p.Add(a, v(u(c))+44))
	m.T0[y].(func(*base.Module, i, i))(m, c+36, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if g == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = g
	Fn9058(m, g)
	a = m.M
f:
	Fn9058(m, b)
	a = m.M
	*I(p.Add(a, v(u(l1))+4)) = 0
	k = f
c:
	return k
e:
	Fn58989(m, 361320, 507991, 253)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 490920, 507991, 252)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn58365(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var h, t, j, k, e, f, l, w, c, x, n, y, o, q, z, A i
	var C, d, r, D, E, s, g, F i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 292, 4)))
	if l3 == 0 {
		goto a
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 264, 1))))
	if t != 1 {
		goto a
	}
	j = *I(p.Add(a, v(u(l2))+16))
	if j&130944 == 0 {
		goto a
	}
	k = 0
	e = k
	f = j
	l = k
e:
	w = *I(p.Add(a, v(u(l2))+20))
	c = w + e
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 4)))
	if x == 0 {
		d = f
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	if n == -1 {
		d = f
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c+68)), 0, 4)))
	if y != 0 {
		goto f
	}
	o = 0
	q = *I(p.Add(a, v(u(l2))+8))
	z = Fn58343(m, l0, l2, l1, q, q, l4, n, c, -1, o, l2+184)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z == 0 {
		g = o
		goto c
	}
	C = *I(p.Add(a, v(u(l2))+16))
	d = C
d:
	r = l + 1
	if u(r) < u(i(u(d)>>7)&1023) {
		e = e + 72
		f = d
		l = r
		goto e
	}
a:
	D = Fn14807(m, h, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if 1 <= D {
		goto g
	}
	return 0
f:
	Fn58989(m, 312391, 512284, 3886)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return g
b:
	return 0
g:
	if l5 == 0 {
		g = 1
		goto c
	}
	s = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 28, 1))) = b(s)
	g = s
	goto c
}
func Fn58370(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, g, b, h, t, e, w, x, c, f, k, d, l, n, y, z i
	var A, C, o, q, D i
	var r j
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 228, 1))))
	if s != 1 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 292, 4)))
	if g == 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 220, 4)))
	if b != 0 {
		goto c
	}
b:
	h = l1 + 144
	t = *I(p.Add(a, v(u(l1))+144))
	if t != 0 {
		goto d
	}
	e = *I(p.Add(a, v(u(l1))+132))
	w = Fn9055(m, e<<3+64)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto e
	}
	c = w
	f = 0
f:
	k = 923124507
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = k
	d = 4
	l = c + d
	*I(p.Add(a, base.MemoryEA(m, v(u(h+f)), 0, 4))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c+e+d)), 0, 4))) = k
	n = f + d
	if n != 32 {
		c = l + e + d
		f = n
		goto f
	}
d:
	y = *I(p.Add(a, v(u(l1))+180))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h+y<<2)), 0, 4)))
	o = z
g:
	q = *I(p.Add(a, v(u(l1))+128))
	if q == 0 {
		goto a
	}
	base.MemoryCopy(m, o, l0, q)
a:
	D = *I(p.Add(a, v(u(l1))+180))
	*I(p.Add(a, v(u(l1))+180)) = D + 1
	return
c:
	r = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	*J(p.Add(a, v(u(b))+16)) = r + 1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	C = *I(p.Add(a, v(u(b))+8))
	o = A + C*base.I32_wrap_i64(r)
	goto g
e:
	return
}
func Fn58446(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, r, l, f, n, b, g, s, t, h, k, c, w, o, x i
	var q i
	var y j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if u(e) <= u(d) {
		goto b
	}
	*I(p.Add(a, v(u(l0))+24)) = d + 1
	r = *I(p.Add(a, v(u(l0))+28))
	base.MemoryCopy(m, r+d*96, l1, i(92))
	return
c:
	return
b:
	*I(p.Add(a, v(u(l0))+32)) = e << 1
	l = *I(p.Add(a, u(l0)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	b = e * 192
	y = j(*U(p.Add(a, v(u(f))+28)))
	if v(base.I64_extend_i32_u(n)+base.I64_extend_i32_u(b)) <= v(y) {
		h = f
		k = n
		goto a
	}
	g = Fn59052(m, l, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	if g != 0 {
		goto e
	}
	c = 0
f:
	if b == 0 {
		goto g
	}
	base.MemoryFill(m, c, i(0), b)
g:
	w = *I(p.Add(a, v(u(l0))+24))
	o = w * 96
	if o == 0 {
		goto h
	}
	x = *I(p.Add(a, v(u(l0))+28))
	base.MemoryCopy(m, c, x, o)
h:
	q = *I(p.Add(a, v(u(l0))+24))
	*I(p.Add(a, v(u(l0))+24)) = q + 1
	base.MemoryCopy(m, c+q*96, l1, i(92))
	*I(p.Add(a, v(u(l0))+28)) = c
	goto c
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4))) = k + b
	c = h + k
	goto f
e:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	h = g
	k = t
	goto a
d:
	return
}
func Fn58489(m *base.Module) {
	a := m.M
	var e, b, d, c, r, f, s, t, w, g, h, l, n i
	var x, y, o, q, z j
	e = 0
	b = e
	d = 14862396
	c = e
b:
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if r&32 == 0 {
		goto c
	}
	f = i(u(c)>>3) & 536870908
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 18427020, 4)))
	*I(p.Add(a, v(u(f))+v(k[33]))) = i(j(s) | j(i(1)<<(uint(c)%32)))
	h = b + i(k[34])
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if t != 0 {
		goto a
	}
	l = b + i(k[35])
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	if x != 0 {
		goto a
	}
	n = b + i(k[36])
	y = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	if y != 0 {
		goto a
	}
	o = 9223372036854775807
	*J(p.Add(a, base.MemoryEA(m, v(u(b+i(k[37]))), 0, 8))) = o
	*J(p.Add(a, u(l))) = o
	q = j(-9223372036854775807 - 1)
	*J(p.Add(a, base.MemoryEA(m, v(u(b+i(k[38]))), 0, 8))) = q
	*J(p.Add(a, u(n))) = q
a:
	*I(p.Add(a, u(h))) = 1
	z = Fn7920(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b+i(k[39]))), 0, 8))) = z
c:
	g = b + 96
	if g != 32352 {
		b = g
		d = d + 24
		c = c + 1
		goto b
	}
	return
d:
	return
}
func Fn58787(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var n, f, g, c, o, q, h, r, s, b, t, w, d, k, x, l i
	var e, y, z, A, B i
	var C j
	_ = z
	Fn58913(m, l0, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = l0 + 316
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 316, 4)))
	if g == 0 {
		goto b
	}
	c = g
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = Fn9471(m, o, l1)
	a = m.M
	if q == 0 {
		goto d
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if h != 0 {
		c = h
		goto c
	}
b:
	b = Fn9055(m, 32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn9478(m, l1)
	a = m.M
	d = w + 1
	k = Fn9055(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	base.MemoryCopy(m, k, l1, d)
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = k
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l
	*J(p.Add(a, v(u(b))+16)) = l2
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 360, 8)))
	*J(p.Add(a, v(u(b))+8)) = C
	e = *I(p.Add(a, v(u(l0))+320))
	*I(p.Add(a, v(u(b))+24)) = e
	if e == l {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4))) = b
f:
	*I(p.Add(a, v(u(l0))+320)) = b
	y = *I(p.Add(a, v(u(l0))+316))
	if y != 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = b
g:
	z = 324
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(324), 4)))))
	B = A + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(324), 4))), u(B))
	return 10
a:
	return 0
d:
	Fn58785(m, f, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, u(c)))
	Fn9058(m, s)
	a = m.M
	Fn9058(m, c)
	a = m.M
	goto b
}
func Fn58872(m *base.Module) int32 {
	a := m.M
	var l, b, c, n, o, q, g, d, f, r, s, t, h, w, x, e i
	var y, z, A, B, C, D i
	var E j
	_, _ = s, C
	l = m.G0
	b = l - 16
	m.G0 = b
	c = Fn58867(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 599
	*I(p.Add(a, v(u(b))+8)) = 338297
	E = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = E
	o = *I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4)))
	Fn52839(m, o+440, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 4))) = g
	d = *I(p.Add(a, k[40]))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 612, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 292, 4))) = f
	if f == g {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 288, 4))) = c
b:
	*I(p.Add(a, v(u(d))+612)) = c
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 616, 4)))
	if r != 0 {
		goto c
	}
	*I(p.Add(a, v(u(d))+616)) = c
c:
	s = 620
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(620), 4)))))
	h = 1
	w = t + h
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(620), 4))), u(w))
	x = 0
	e = *I(p.Add(a, k[40]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(440), 4))), u(x))
	y = base.AtomicLoad32_8u(m, e, i(468))
	if y != h {
		goto d
	}
	z = 0
	base.AtomicStore32_8(m, e, i(468), z)
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 444, 4)))
	Fn57688(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = 0
	D = *I(p.Add(a, k[22]))
	*I(p.Add(a, k[22])) = D + 1
d:
	m.G0 = b + 16
	return c
a:
	return 0
}
func Fn58977(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, l, n, o, q, f, d, r, s, c, t, w, x, y, z i
	var g, e, A, C i
	var D j
	h = m.G0
	b = h - 32
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if u(i(u(n)>>4)) <= u(l) {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = o
	q = *I(p.Add(a, v(u(l0))+180))
	*I(p.Add(a, v(u(b))+16)) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 127
	*I(p.Add(a, v(u(b))+24)) = 501171
	D = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+8)) = D
	f = 2
	d = 0
	r = Fn53750(m, b+16, l0+184, f, d, d, b+8, l1, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 184, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 204, 4)))
	if t != 1 {
		goto c
	}
	w = *I(p.Add(a, k[41]))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 42, 1))))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if u(x<<8|y) < u(i(u(w*3)>>2)) {
		e = f
		goto d
	}
c:
	z = *I(p.Add(a, v(u(l0))+4))
	if z == 1 {
		goto e
	}
	g = 4
f:
	e = g
d:
	*I(p.Add(a, v(u(l0))+8)) = e
	Fn57541(m, c+56, e, 2, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.G0 = b + 32
	return c
b:
	Fn58989(m, 792541, 510481, 1808)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	g = 3
	goto f
}
func Fn59056(m *base.Module, l0 int32) {
	a := m.M
	var d, b, c, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B i
	var C, D j
	_, _, _, _, _, _, _, _ = f, h, l, o, r, w, y, A
	d = m.G0
	b = d - 160
	m.G0 = b
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	if C == 4923954431178418875 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11200428
	c = Fn15420(m, b+4)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4))) = 112
	*I(p.Add(a, v(u(b))+152)) = 501221
	*I(p.Add(a, u(b))) = 11200404
	*J(p.Add(a, v(u(b))+144)) = 4294979121
	f = Fn9639(m, c, 1526904, 59)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn8127(m, c, 4923954431178418875)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn9639(m, c, 1512800, 12)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	D = *J(p.Add(a, u(l0)))
	o = Fn8127(m, c, D)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn9639(m, c, 1520695, 21)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	w = Fn8123(m, c, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	A = Fn59017(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 160
	return
b:
	return
a:
	m.ExcPending = 0
	m.G0 = b
	y = Fn59017(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn59590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var c, k, l, d, n, o, q, r, s, t, e, w, x, y, z, f i
	var A, B, C, D, E, F, G, H, K, g i
	var L, N, h, O, P, b j
	_ = C
	c = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	if c < k {
		g = c
		goto b
	}
	Fn60583(m, l1, base.I64_extend_i32_s(l2))
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	n = *I(p.Add(a, v(u(l1))+28))
	if n < d {
		goto e
	}
	L = *J(p.Add(a, v(u(l1))+32))
	h = L + base.I64_extend_i32_u(d)
c:
	s = Fn60585(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l1))+40))
	w = *I(p.Add(a, v(u(l1))+28))
	if w < e {
		goto f
	}
	O = *J(p.Add(a, v(u(l1))+32))
	b = O + base.I64_extend_i32_u(e)
g:
	f = base.I32_wrap_i64(b)
	if l3 <= f {
		goto d
	}
	A = Fn60258(m, l0+4, s)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto d
	}
	C = Fn60581(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
b:
	return g
a:
	return 0
e:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	N = m.T0[q].(func(*base.Module, i) j)(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = N
	goto c
h:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 24, 4)))
	G = m.T0[F].(func(*base.Module, i, i, i, i, i, i, i) i)(m, l0, l1, base.I32_wrap_i64(h), f, l4, l5, l6)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn60583(m, l1, base.I64_extend32_s(b))
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	g = G
	goto b
f:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 40, 4)))
	P = m.T0[y].(func(*base.Module, i) j)(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	b = P
	goto g
d:
	goto h
}
func Fn59671(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, b, K, n, L, N, o, q, d, c, O, P, e, Q, r, R i
	var s, t, j, w, x, S, k, y, z, U, A, V, C, D, W, f i
	var g, E, X, F, Y, Z, G, J, aa, h i
	l = 1
	if l1 == l2 {
		h = l
		goto a
	}
	b = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 2))))
	K = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 6, 2))))
	if u(b) < u(K) {
		h = l
		goto a
	}
	if b&63488 == 55296 {
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	N = i(*H(p.Add(a, base.MemoryEA(m, v(u(L+i(u(b)>>5)&2046)), 0, 2))))
	f = n
	g = b&63 + N
b:
	E = 1
	X = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	F = i(*H(p.Add(a, base.MemoryEA(m, v(u(X+g<<(uint(E)%32))), 0, 2))))
	Y = i(*H(p.Add(a, v(u(l0))+18)))
	if u(F) < u(Y) {
		h = E
		goto a
	}
	Z = i(*H(p.Add(a, v(u(l0))+22)))
	G = 65535
	J = F & G
	aa = i(*H(p.Add(a, v(u(l0))+26)))
	h = base.B2i32(u(Z) <= u(J)) & base.B2i32(u(J) < u(aa&G))
a:
	return h
d:
	if b&1024 != 0 {
		goto c
	}
	o = l1 + 2
	if o == l2 {
		goto c
	}
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))))
	if q&64512 != 56320 {
		goto c
	}
	d = b<<10 + q + -56613888
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if d < O {
		goto e
	}
	P = *I(p.Add(a, v(u(c))+12))
	f = c
	g = P + -2
	goto b
c:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4)))
	f = D
	g = W + -1
	goto b
e:
	e = *I(p.Add(a, u(c)))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 22, 1))))
	if Q != 0 {
		goto f
	}
	r = 2040
g:
	R = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+d>>14<<1+r)), 0, 2))))
	s = i(*T(p.Add(a, base.MemoryEA(m, v(u(e+i(u(d)>>8)&62+R<<1)), 0, 2))))
	t = s & 65535
	j = i(u(d) >> 4)
	w = j & 31
	if s < 0 {
		goto h
	}
	x = 1
	S = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+w<<(uint(x)%32)+t<<(uint(x)%32))), 0, 2))))
	C = S
i:
	f = c
	g = C + d&15
	goto b
f:
	r = 128
	goto g
h:
	k = 1
	y = 2
	z = e + t&32767<<(uint(k)%32) + j&24<<(uint(k)%32) + i(u(w)>>(uint(y)%32))&6
	U = i(*H(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 2))))
	A = j & 7 << (uint(k) % 32)
	V = i(*H(p.Add(a, base.MemoryEA(m, v(u(z+A)), 2, 2))))
	C = U<<(uint(A+y)%32)&196608 | V
	goto i
}
func Fn59686(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var W, c, d, j, e, X, Y, s, A, f, Z, aa, k, ab, C, ac i
	var D, E, t, F, G, ad, w, J, K, ae, L, af, N, ag, g, l i
	var n, ah, ai, b, aj, o, ak, O, al, am, P, x, an, Q, R, y i
	var ao, q, h, S, ap, aq, ar, U, as, at, z, V, r i
	W = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 2))))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	d = l2
g:
	if u(d) <= u(l1) {
		r = d
		goto c
	}
	j = d + -2
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 2))))
	if e&63488 == 55296 {
		goto h
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Y = i(*H(p.Add(a, base.MemoryEA(m, v(u(X+i(u(e)>>5)&2046)), 0, 2))))
	g = j
	l = e
	n = e&63 + Y
d:
	if u(l) < u(W) {
		r = d
		goto c
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	ai = i(*H(p.Add(a, base.MemoryEA(m, v(u(ah+n<<1)), 0, 2))))
	b = ai & 65535
	aj = i(*H(p.Add(a, v(u(l0))+10)))
	if u(aj) < u(b) {
		goto i
	}
	h = 1
a:
	if h != 0 {
		r = d
		goto c
	}
	S = 1
	ap = i(*H(p.Add(a, v(u(l0))+18)))
	if u(b) < u(ap) {
		z = S
		goto e
	}
	aq = i(*H(p.Add(a, v(u(l0))+22)))
	if u(b) < u(aq) {
		goto j
	}
	V = base.B2i32(u(b) < 64513) | base.B2i32(b == 65024)
k:
	if V == 0 {
		d = g
		goto g
	}
	r = g
c:
	return r
h:
	if j == l1 {
		goto f
	}
	if e&1024 == 0 {
		goto f
	}
	s = d + -4
	A = i(*H(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 2))))
	if A&64512 != 55296 {
		goto f
	}
	f = e + A<<10 + -56613888
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if f < Z {
		goto l
	}
	aa = *I(p.Add(a, v(u(c))+12))
	g = s
	l = f
	n = aa + -2
	goto d
f:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	g = j
	l = e
	n = ag + -1
	goto d
l:
	k = *I(p.Add(a, u(c)))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 22, 1))))
	if ab != 0 {
		goto m
	}
	C = 2040
n:
	ac = i(*H(p.Add(a, base.MemoryEA(m, v(u(k+f>>14<<1+C)), 0, 2))))
	D = i(*T(p.Add(a, base.MemoryEA(m, v(u(k+i(u(f)>>8)&62+ac<<1)), 0, 2))))
	E = D & 65535
	t = i(u(f) >> 4)
	F = t & 31
	if D < 0 {
		goto o
	}
	G = 1
	ad = i(*H(p.Add(a, base.MemoryEA(m, v(u(k+F<<(uint(G)%32)+E<<(uint(G)%32))), 0, 2))))
	N = ad
p:
	g = s
	l = f
	n = N + f&15
	goto d
m:
	C = 128
	goto n
o:
	w = 1
	J = 2
	K = k + E&32767<<(uint(w)%32) + t&24<<(uint(w)%32) + i(u(F)>>(uint(J)%32))&6
	ae = i(*H(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 2))))
	L = t & 7 << (uint(w) % 32)
	af = i(*H(p.Add(a, base.MemoryEA(m, v(u(K+L)), 2, 2))))
	N = ae<<(uint(L+J)%32)&196608 | af
	goto p
i:
	o = 1
	ak = i(*H(p.Add(a, v(u(l0))+12)))
	if b == ak|o {
		q = o
		goto b
	}
	O = i(*H(p.Add(a, v(u(l0))+22)))
	if u(O) <= u(b) {
		goto q
	}
	al = i(*H(p.Add(a, v(u(l0))+26)))
	x = al
r:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if u(b) < u(x&65535) {
		goto s
	}
	Q = O + b - x
t:
	R = an + Q&65534
	y = i(*H(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 2))))
	if u(y) <= 511 {
		goto u
	}
	h = 0
	goto a
b:
	h = q
	goto a
q:
	am = i(*H(p.Add(a, v(u(l0))+30)))
	if !(u(b) < u(am)) {
		h = base.B2i32(u(b) < 64513) | base.B2i32(b == 65024)
		goto a
	}
	P = i(*H(p.Add(a, v(u(l0))+26)))
	if u(P) <= u(b) {
		x = P
		goto r
	}
	h = base.B2i32(u(b&6) < 3)
	goto a
u:
	if u(y) < 256 {
		q = o
		goto b
	}
	if y&128 == 0 {
		q = o
		goto b
	}
	ao = i(*H(p.Add(a, base.MemoryEA(m, v(u(R+-2)), 0, 2))))
	q = base.B2i32(u(ao) < 256)
	goto b
s:
	Q = b
	goto t
e:
	V = z
	goto k
j:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	U = ar + b&65534
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	if as&128 == 0 {
		z = S
		goto e
	}
	at = i(*H(p.Add(a, base.MemoryEA(m, v(u(U+-2)), 0, 2))))
	z = base.B2i32(u(at) < 256)
	goto e
}
func Fn59819(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, k, l, c, n, o, q, r, s, t, d, e, w, x, y i
	var z, A, B, C, D, E, F, G, J, K, f i
	var L j
	_, _, _ = s, E, J
	g = m.G0
	b = g - 80
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 32, 4)))
	c = m.T0[l].(func(*base.Module, i, i) i)(m, l0, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
	f = 0
d:
	m.G0 = b + 80
	return f
c:
	o = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 2))) = h(o)
	*I(p.Add(a, v(u(b))+8)) = 11515044
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 4)))
	s = m.T0[r].(func(*base.Module, i, i) i)(m, l1, b+8)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	e = b + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = e
	*I(p.Add(a, v(u(b))+72)) = e
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	x = *I(p.Add(a, v(u(b))+72))
	*I(p.Add(a, v(u(b))+4)) = x
	y = m.T0[w].(func(*base.Module, i) i)(m, b+4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = *I(p.Add(a, v(u(b))+76))
	*I(p.Add(a, u(b))) = A
	B = Fn60056(m, d, b, y)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 4, 4)))
	J = Fn60353(m, b+8)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		f = base.B2i32(G != 0)
		goto d
	}
a:
	return 0
b:
	D = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	E = Fn60353(m, b+8)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
	goto a
}
func Fn59891(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, d, g, h, j, b, c, k, e i
	if 55295 < u(l0) {
		if 65535 < u(l0) {
			if u(l0) <= 1114111 {
				if u(l0) <= 919551 {
					h = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>10)&4194302)), 11306304, 2))))
					j = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>4)&126+h<<1)), 11302144, 2))))
					b = j<<2 + l0&31
				} else {
					b = 13368
				}
			} else {
				b = 3596
			}
		} else {
			if u(l0) < 56320 {
				d = 640
			} else {
				d = 0
			}
			g = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+i(u(l0)>>4)&268435454)), 11302144, 2))))
			b = g<<2 + l0&31
		}
	} else {
		f = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>4)&268435454)), 11302144, 2))))
		b = f<<2 + l0&31
	}
	c = i(*H(p.Add(a, base.MemoryEA(m, v(u(b<<1)), 11302144, 2))))
	if c&8 != 0 {
		k = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(c)>>3)&8190)), 11298048, 2))))
		e = i(u(k)>>7) & 96
	} else {
		e = c & 96
	}
	return base.B2i32(e == 32)
}
func Fn59892(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, d, g, h, j, b, c, k, e i
	if 55295 < u(l0) {
		if 65535 < u(l0) {
			if u(l0) <= 1114111 {
				if u(l0) <= 919551 {
					h = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>10)&4194302)), 11306304, 2))))
					j = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>4)&126+h<<1)), 11302144, 2))))
					b = j<<2 + l0&31
				} else {
					b = 13368
				}
			} else {
				b = 3596
			}
		} else {
			if u(l0) < 56320 {
				d = 640
			} else {
				d = 0
			}
			g = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+i(u(l0)>>4)&268435454)), 11302144, 2))))
			b = g<<2 + l0&31
		}
	} else {
		f = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>4)&268435454)), 11302144, 2))))
		b = f<<2 + l0&31
	}
	c = i(*H(p.Add(a, base.MemoryEA(m, v(u(b<<1)), 11302144, 2))))
	if c&8 != 0 {
		k = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(c)>>3)&8190)), 11298048, 2))))
		e = i(u(k) >> 11)
	} else {
		e = i(u(c&240) >> 4)
	}
	return e & 1
}
func Fn59920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, q, b, r, s, c, h, d, t, e, f, j, w, x, k, g i
	var l, y, z, A, n i
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if 0 < o {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	if q <= 0 {
		goto d
	}
	n = 30
e:
	*I(p.Add(a, u(l3))) = n
a:
	return l0
d:
	b = *I(p.Add(a, v(u(l0))+80))
	r = *I(p.Add(a, v(u(l0))+76))
	if b == r {
		goto f
	}
	s = *I(p.Add(a, v(u(l0))+72))
	g = b
	l = s
g:
	*I(p.Add(a, v(u(l0))+80)) = g + 1
	Fn59916(m, l+g<<3, l1, l2, l0+8, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *I(p.Add(a, u(l3)))
	if 0 < z {
		goto a
	}
	A = i(*B(p.Add(a, v(u(l0))+12)))
	if A&1 == 0 {
		goto a
	}
h:
	n = 7
	goto e
f:
	if b != 0 {
		goto i
	}
	c = 1024
j:
	if 536870911 < u(c) {
		goto k
	}
	h = c << 3
l:
	d = Fn60394(m, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if d == 0 {
		goto h
	}
	e = *I(p.Add(a, v(u(l0))+72))
	f = *I(p.Add(a, v(u(l0))+80))
	if f < 1 {
		goto c
	}
	j = f << 3
	if j == 0 {
		goto c
	}
	base.MemoryCopy(m, d, e, j)
c:
	if e == 0 {
		k = f
		goto m
	}
	Fn60395(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *I(p.Add(a, v(u(l0))+80))
	k = x
m:
	*I(p.Add(a, v(u(l0))+76)) = c
	*I(p.Add(a, v(u(l0))+72)) = d
	g = k
	l = d
	goto g
i:
	c = b << 2
	goto j
k:
	h = -1
	goto l
b:
	return 0
}
func Fn60168(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, d, h, e, j, q, l, r, s, t, w, x, b, c, y i
	var n, z, o, A, B i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = f + l1
	d = *I(p.Add(a, v(u(l0))+16))
	if g <= d {
		goto d
	}
	h = 131072
	if d < h {
		e = h
		goto e
	}
	if 1114111 < u(d) {
		goto a
	}
	e = 1114112
e:
	j = e << 2
	q = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18525556, 4)))
	if l == q {
		goto f
	}
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18525560, 4)))
	s = m.T0[l].(func(*base.Module, i, i) i)(m, r, j)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	b = s
g:
	if b == 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+12))
	y = *I(p.Add(a, v(u(l0))+20))
	n = y << 2
	if n == 0 {
		goto h
	}
	base.MemoryCopy(m, b, c, n)
h:
	if c == 11206224 {
		goto c
	}
	z = 0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if o == z {
		goto i
	}
	A = *I(p.Add(a, k[42]))
	m.T0[o].(func(*base.Module, i, i))(m, A, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
c:
	*I(p.Add(a, v(u(l0))+16)) = e
	*I(p.Add(a, v(u(l0))+12)) = b
d:
	*I(p.Add(a, v(u(l0))+20)) = g
	return f
a:
	return -1
f:
	w = Fn9055(m, j)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		b = w
		goto g
	}
b:
	return 0
i:
	Fn9058(m, c)
	a = m.M
	goto c
}
func Fn60244(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, o, g, q, r, d, e, j, s, l, t, w, x, y, z, c i
	var f, A, n, B i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if b == 0 {
		goto c
	}
	if b == 11206224 {
		goto b
	}
	o = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if g == o {
		goto d
	}
	q = *I(p.Add(a, k[42]))
	m.T0[g].(func(*base.Module, i, i))(m, q, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = 0
c:
	d = l2 << 1
	e = d + 2
	if e != 0 {
		goto e
	}
	j = 11206224
	*I(p.Add(a, v(u(l0))+36)) = j
	f = j
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = l2
	if l2 < 1 {
		n = f
		goto g
	}
	if d == 0 {
		goto h
	}
	base.MemoryCopy(m, f, l1, d)
h:
	A = *I(p.Add(a, v(u(l0))+36))
	n = A
g:
	B = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(n+l2<<1)), 0, 2))) = h(B)
i:
	return
d:
	Fn9058(m, b)
	a = m.M
	goto b
a:
	return
e:
	s = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18525556, 4)))
	if l == s {
		goto j
	}
	t = *I(p.Add(a, base.MemoryEA(m, 0, 18525560, 4)))
	w = m.T0[l].(func(*base.Module, i, i) i)(m, t, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = w
k:
	*I(p.Add(a, v(u(l0))+36)) = c
	if c == 0 {
		goto i
	}
	f = c
	goto f
j:
	y = Fn9055(m, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = y
	goto k
}
func Fn60521(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, o, g, q, h, j, r, s, k, e, t, b, w, f, x, l i
	var y, z, A, c, n i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	o = *I(p.Add(a, v(u(l0))+28))
	if o < d {
		goto b
	}
	*I(p.Add(a, v(u(l0))+8)) = d
	*I(p.Add(a, v(u(l0))+4)) = d
	*I(p.Add(a, v(u(l0))+32)) = d + 1
	c = 0
a:
	*I(p.Add(a, v(u(l0))+12)) = c
	n = 1
c:
	return n
b:
	g = *I(p.Add(a, v(u(l0))+24))
	q = *I(p.Add(a, v(u(l0))+20))
	if !(q <= g) {
		h = 1
		j = g + h
		*I(p.Add(a, v(u(l0))+24)) = j
		r = *I(p.Add(a, v(u(l0))+16))
		s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
		k = s + j<<3
		e = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
		*I(p.Add(a, v(u(l0))+32)) = e
		t = *I(p.Add(a, base.MemoryEA(m, v(u(k+4)), 0, 4)))
		*I(p.Add(a, v(u(l0))+4)) = e
		*I(p.Add(a, v(u(l0))+8)) = e
		*I(p.Add(a, v(u(l0))+32)) = e + h
		*I(p.Add(a, v(u(l0))+28)) = t + -1
		c = 0
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if w <= b {
		n = 0
		goto c
	}
	*I(p.Add(a, v(u(l0))+4)) = -1
	*I(p.Add(a, v(u(l0))+36)) = b + 1
	f = 0
	if b < f {
		c = f
		goto a
	}
	x = *I(p.Add(a, v(u(l0))+16))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 44, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if y <= b {
		c = f
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z+b<<2)), 0, 4)))
	c = A
	goto a
}
func Fn61081(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, q, d, r, f, s, b, g, t, w, h, x, y, z, A, B i
	var C, j, l, D, E, F, G, n, H, J, K, L, N, o, c i
	e = 0
	q = m.G0
	d = q - 512
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, 0, 18527620, 4))) = l0
	if l0 == e {
		goto c
	}
	r = *I(p.Add(a, k[44]))
	if r != 0 {
		goto d
	}
	f = 0
	s = m.G0
	b = s - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = f
	g = Fn9165(m, b+12)
	a = m.M
	if g == f {
		goto e
	}
	t = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(t+28)), 0, 4))) = g
	h = -1
f:
	m.G0 = b + 16
	*I(p.Add(a, k[44])) = h
d:
	x = 0
	y = *I(p.Add(a, k[43]))
	if -1 < y {
		c = x
		goto a
	}
	z = 0
	A = *I(p.Add(a, k[45]))
	B = Fn52070(m, d, A, 9359917, 342676, 4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	j = 0
	l = Fn52174(m, B, j, 335544321, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*I(p.Add(a, k[43])) = l
	if -1 < l {
		c = z
		goto a
	}
	E = m.G1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+496)), 0, 4)))
	c = F
a:
	m.G0 = d + 512
	return c
c:
	G = 0
	n = *I(p.Add(a, k[43]))
	if n < G {
		c = e
		goto a
	}
	H = Fn52215(m, n, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	K = 0
	*I(p.Add(a, k[43])) = -1
	L = m.G1
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+496)), 0, 4)))
	if H != 0 {
		goto g
	}
	o = K
h:
	c = o
	goto a
e:
	w = *I(p.Add(a, v(u(b))+12))
	h = w
	goto f
b:
	return 0
g:
	o = N
	goto h
}
func Fn61133(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var l, d, n, o, q, r, s, t, f, c, w, x, y, z, A, g i
	var C, D, e, h, j, E, F, k i
	l = m.G0
	d = l - 16
	m.G0 = d
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 464, 4)))
	q = Fn60877(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 556, 4)))
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 10, 2))))
	c = Fn52101(m, o, q, t, l2, l3, l4, f, f, l5)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	if c != x {
		goto b
	}
	y = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 564, 1))) = b(y)
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 256, 8))) = l2
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	g = z<<8&32512 | A
	if u(g) < 4 {
		goto d
	}
	C = i(*H(p.Add(a, v(u(l1))+10)))
	if u(g) <= u(C) {
		k = c
		goto e
	}
d:
	*J(p.Add(a, v(u(l0))+256)) = -1
f:
	D = *I(p.Add(a, u(l0)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 456, 4)))
	h = Fn9478(m, e)
	a = m.M
	if 64 < u(h) {
		goto g
	}
	j = e
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = j
	Fn52178(m, 126, 64, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(F+496)), 0, 4))) = 126
	k = 0
e:
	m.G0 = d + 16
	return k
b:
	if c != 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 256, 8))) = -1
	goto f
a:
	return 0
g:
	j = e + h + -64
	goto h
}
func Fn61207(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, F, G, K, n, L, N, O, o, P, Q, R, g, h, q, k i
	var r, c, S, T, V, l, W, X, Y, Z, aa, ab, ac, s i
	var t, e, w, x, y, z, A, C, D, ad, ae, af, ag, ah, ai, aj j
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az j
	var aA, aB, aC, aD, d, aE, E j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 124, 4)))
	t = *J(p.Add(a, base.MemoryEA(m, v(u(F+l1<<3)), 0, 8)))
	if t == -1 {
		G = m.G1
		*I(p.Add(a, base.MemoryEA(m, v(u(G+496)), 0, 4))) = 137
		return -1
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 412, 4)))
	n = K + l1*68
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 564, 1))))
	if L != 0 {
		goto b
	}
	N = i(*B(p.Add(a, v(u(l0))+563)))
	if N != 0 {
		goto b
	}
	O = *I(p.Add(a, v(u(f))+296))
	o = 0
	P = *I(p.Add(a, v(u(l0))+164))
	Q = *I(p.Add(a, v(u(l0))+188))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	g = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 14, 2))))
	h = P + R + g
	q = h + g
	k = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 544, 4)))
	c = q - (o + r)
	switch r + -2 {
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
	case 5:
		goto i
	case 6:
		goto j
	default:
		d = 0
	}
a:
	S = i(*B(p.Add(a, v(u(k))+528)))
	if S&5 != 0 {
		E = d
		goto k
	}
	aE = j(*U(p.Add(a, v(u(k))+272)))
	E = d * aE
k:
	*J(p.Add(a, v(u(l0))+224)) = E
	T = *I(p.Add(a, u(l0)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 296, 4)))
	l = V + (g - O)
	*I(p.Add(a, v(u(l0))+308)) = l
	if l == 0 {
		goto l
	}
	W = *I(p.Add(a, v(u(l0))+168))
	base.MemoryCopy(m, W, h, l)
l:
	X = *I(p.Add(a, v(u(l0))+188))
	Y = *I(p.Add(a, v(u(l0))+164))
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))) = h - Y
	Z = *I(p.Add(a, v(u(l0))+192))
	if u(q) < u(Z) {
		s = o
		goto c
	}
	aa = 1
	*B(p.Add(a, v(u(l0))+564)) = b(aa)
	return 0
c:
	return s
b:
	ab = Fn61206(m, l0, n, t, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto m
	}
	s = ab
	goto c
d:
	aC = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	aD = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	d = aC<<8 | aD
	goto a
e:
	az = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	aA = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	aB = j(*B(p.Add(a, u(c))))
	d = az<<8 | aA | aB<<16
	goto a
f:
	av = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	aw = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
	ax = j(*B(p.Add(a, v(u(c))+1)))
	ay = j(*B(p.Add(a, u(c))))
	d = av<<8 | aw | ax<<16 | ay<<24
	goto a
g:
	aq = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
	ar = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
	as = j(*B(p.Add(a, v(u(c))+2)))
	at = j(*B(p.Add(a, v(u(c))+1)))
	au = j(*B(p.Add(a, u(c))))
	d = aq<<8 | ar | as<<16 | at<<24 | au<<32
	goto a
h:
	ak = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
	al = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 1))))
	am = j(*B(p.Add(a, v(u(c))+3)))
	an = j(*B(p.Add(a, v(u(c))+2)))
	ao = j(*B(p.Add(a, v(u(c))+1)))
	ap = j(*B(p.Add(a, u(c))))
	d = ak<<8 | al | am<<16 | an<<24 | ao<<32 | ap<<40
	goto a
i:
	ad = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 1))))
	ae = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 6, 1))))
	af = j(*B(p.Add(a, v(u(c))+4)))
	ag = j(*B(p.Add(a, v(u(c))+3)))
	ah = j(*B(p.Add(a, v(u(c))+2)))
	ai = j(*B(p.Add(a, v(u(c))+1)))
	aj = j(*B(p.Add(a, u(c))))
	d = ad<<8 | ae | af<<16 | ag<<24 | ah<<32 | ai<<40 | aj<<48
	goto a
j:
	e = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	w = 56
	x = 65280
	y = 40
	z = 16711680
	A = 24
	C = 4278190080
	D = 8
	d = e<<(uint(w)%64) | e&x<<(uint(y)%64) | (e&z<<(uint(A)%64) | e&C<<(uint(D)%64)) | (j(v(e)>>(uint(D)%64))&C | j(v(e)>>(uint(A)%64))&z | (j(v(e)>>(uint(y)%64))&x | j(v(e)>>(uint(w)%64))))
	goto a
m:
	return 0
}
func Fn61315(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, q, r, e, s, c, d, t, f, w, x, g, y, h, z i
	var A, k, b, B, C, D, E, F, G, l i
	var H j
	n = Fn61316(m, l0, l2, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		q = m.G1
		r = *I(p.Add(a, base.MemoryEA(m, v(u(q+496)), 0, 4)))
		return r
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if e == s {
		h = e
		goto c
	}
	c = e
d:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 224, 8))) = -1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 300, 4)))
	*I(p.Add(a, v(u(d))+300)) = t | 32
	f = Fn61145(m, d, 0, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if f == 137 {
		goto e
	}
	if f != 0 {
		l = f
		goto b
	}
	Fn60934(m, l0+80, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
e:
	g = c + 16
	y = *I(p.Add(a, v(u(l0))+8))
	if g != y {
		c = g
		goto d
	}
	h = g
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = h
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	if z != 0 {
		goto f
	}
	return 137
a:
	return 0
b:
	return l
f:
	A = *I(p.Add(a, v(u(l0))+80))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	*I(p.Add(a, v(u(l0))+4)) = k
	b = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	H = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 224, 8)))
	B = *I(p.Add(a, v(u(b))+204))
	C = m.T0[B].(func(*base.Module, i, j, i) i)(m, b, H, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 300, 4)))
		*I(p.Add(a, v(u(b))+300)) = E | 2
		return 0
	}
	F = m.G1
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F+496)), 0, 4)))
	l = G
	goto b
}
func Fn61319(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, q, r, e, s, c, d, t, f, w, x, g, y, h, z i
	var A, k, b, B, C, D, E, F, G, l i
	var H j
	n = Fn61316(m, l0, l2, 2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		q = m.G1
		r = *I(p.Add(a, base.MemoryEA(m, v(u(q+496)), 0, 4)))
		return r
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(s) <= u(e) {
		h = e
		goto c
	}
	c = e
d:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 224, 8))) = -1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 300, 4)))
	*I(p.Add(a, v(u(d))+300)) = t | 16
	f = Fn61147(m, d, 0, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if f == 137 {
		goto e
	}
	if f != 0 {
		l = f
		goto b
	}
	Fn60934(m, l0+80, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
e:
	g = c + 16
	y = *I(p.Add(a, v(u(l0))+8))
	if u(g) < u(y) {
		c = g
		goto d
	}
	h = g
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = h
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	if z != 0 {
		goto f
	}
	return 137
a:
	return 0
b:
	return l
f:
	A = *I(p.Add(a, v(u(l0))+80))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	*I(p.Add(a, v(u(l0))+4)) = k
	b = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	H = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 224, 8)))
	B = *I(p.Add(a, v(u(b))+204))
	C = m.T0[B].(func(*base.Module, i, j, i) i)(m, b, H, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 300, 4)))
		*I(p.Add(a, v(u(b))+300)) = E | 2
		return 0
	}
	F = m.G1
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F+496)), 0, 4)))
	l = G
	goto b
}
func Fn61860(m *base.Module) {
	var n u
	a := m.M
	var e, d, o, g, q, r, h, b, k, l i
	var c, f j
	_ = o
	e = 0
	for {
		n++
		if n&2047 == 0 {
			base.SpinRelax()
		}
		d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e<<2, i(18548668), 4)))))
		if d == 0 {
		} else {
			o = 68
			g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
			q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
			r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
			h = q + r*704
			if u(h) <= u(g) {
			} else {
				b = g
				for {
					c = 0
					*J(p.Add(a, base.MemoryEA(m, v(u(b+560)), 0, 8))) = c
					*J(p.Add(a, base.MemoryEA(m, v(u(b+552)), 0, 8))) = c
					*J(p.Add(a, base.MemoryEA(m, v(u(b+576)), 0, 8))) = c
					f = -1
					*J(p.Add(a, base.MemoryEA(m, v(u(b+568)), 0, 8))) = f
					*J(p.Add(a, base.MemoryEA(m, v(u(b+584)), 0, 8))) = c
					*J(p.Add(a, base.MemoryEA(m, v(u(b+592)), 0, 8))) = c
					*J(p.Add(a, base.MemoryEA(m, v(u(b+600)), 0, 8))) = c
					*J(p.Add(a, base.MemoryEA(m, v(u(b+616)), 0, 8))) = c
					*J(p.Add(a, base.MemoryEA(m, v(u(b+608)), 0, 8))) = f
					*J(p.Add(a, base.MemoryEA(m, v(u(b+624)), 0, 8))) = c
					*J(p.Add(a, base.MemoryEA(m, v(u(b+632)), 0, 8))) = c
					*J(p.Add(a, base.MemoryEA(m, v(u(b+640)), 0, 8))) = c
					*J(p.Add(a, base.MemoryEA(m, v(u(b+656)), 0, 8))) = c
					*J(p.Add(a, base.MemoryEA(m, v(u(b+648)), 0, 8))) = f
					*J(p.Add(a, base.MemoryEA(m, v(u(b+664)), 0, 8))) = c
					k = b + 704
					if u(k) < u(h) {
						b = k
						continue
					}
					break
					break
				}
			}
		}
		l = e + 1
		if l != 4096 {
			e = l
			continue
		}
		break
		break
	}
	return
}
func Fn61861(m *base.Module) {
	var n u
	a := m.M
	var e, d, o, g, q, r, h, b, k, l i
	var c, f j
	_ = o
	e = 0
	for {
		n++
		if n&2047 == 0 {
			base.SpinRelax()
		}
		d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e<<2, i(18569508), 4)))))
		if d == 0 {
		} else {
			o = 68
			g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
			q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
			r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
			h = q + r*224
			if u(h) <= u(g) {
			} else {
				b = g
				for {
					c = 0
					*J(p.Add(a, base.MemoryEA(m, v(u(b+104)), 0, 8))) = c
					*J(p.Add(a, base.MemoryEA(m, v(u(b+96)), 0, 8))) = c
					*J(p.Add(a, base.MemoryEA(m, v(u(b+120)), 0, 8))) = c
					f = -1
					*J(p.Add(a, base.MemoryEA(m, v(u(b+112)), 0, 8))) = f
					*J(p.Add(a, base.MemoryEA(m, v(u(b+128)), 0, 8))) = c
					*J(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8))) = c
					*J(p.Add(a, base.MemoryEA(m, v(u(b+144)), 0, 8))) = c
					*J(p.Add(a, base.MemoryEA(m, v(u(b+160)), 0, 8))) = c
					*J(p.Add(a, base.MemoryEA(m, v(u(b+152)), 0, 8))) = f
					*J(p.Add(a, base.MemoryEA(m, v(u(b+168)), 0, 8))) = c
					*J(p.Add(a, base.MemoryEA(m, v(u(b+176)), 0, 8))) = c
					*J(p.Add(a, base.MemoryEA(m, v(u(b+184)), 0, 8))) = c
					*J(p.Add(a, base.MemoryEA(m, v(u(b+200)), 0, 8))) = c
					*J(p.Add(a, base.MemoryEA(m, v(u(b+192)), 0, 8))) = f
					*J(p.Add(a, base.MemoryEA(m, v(u(b+208)), 0, 8))) = c
					k = b + 224
					if u(k) < u(h) {
						b = k
						continue
					}
					break
					break
				}
			}
		}
		l = e + 1
		if l != 256 {
			e = l
			continue
		}
		break
		break
	}
	return
}
func Fn61957(m *base.Module, l0 int32) {
	a := m.M
	var f, b, c, h, d, e, l, n, o, q i
	var r, w, x, y, z, s, A, t, g j
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(416), 4)))))
	if f == 0 {
	} else {
		b = -32
		for {
			c = f + b
			r = *J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8)))
			if r == 0 {
			} else {
				l = b + i(k[46])
				w = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
				*J(p.Add(a, u(l))) = w + r
				n = b + i(k[47])
				x = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
				y = *J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8)))
				*J(p.Add(a, u(n))) = x + y
				o = b + i(k[48])
				z = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
				s = *J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8)))
				if v(z) <= v(s) {
				} else {
					*J(p.Add(a, u(o))) = s
				}
				q = b + i(k[49])
				A = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
				t = *J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8)))
				if v(t) <= v(A) {
				} else {
					*J(p.Add(a, u(q))) = t
				}
			}
			h = b + 32
			if u(h) < 288 {
				b = h
				continue
			}
			break
			break
		}
		d = 32
		for {
			e = f + d
			g = 0
			*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = g
			*J(p.Add(a, base.MemoryEA(m, v(u(e+-24)), 0, 8))) = g
			*J(p.Add(a, base.MemoryEA(m, v(u(e+-8)), 0, 8))) = -1
			*J(p.Add(a, base.MemoryEA(m, v(u(e+-16)), 0, 8))) = g
			if u(d+-32) < 288 {
				d = d + 32
				continue
			}
			break
			break
		}
	}
	return
}
func Fn62084(m *base.Module) {
	a := m.M
	var c, d i
	c = 0
	*B(p.Add(a, base.MemoryEA(m, 0, 18689472, 1))) = b(c)
	*B(p.Add(a, base.MemoryEA(m, 0, 18691457, 1))) = b(c)
	*B(p.Add(a, k[50])) = b(c)
	*B(p.Add(a, k[51])) = b(c)
	*B(p.Add(a, k[52])) = b(c)
	*B(p.Add(a, k[53])) = b(c)
	*B(p.Add(a, k[54])) = b(c)
	*B(p.Add(a, k[55])) = b(c)
	*B(p.Add(a, k[56])) = b(c)
	*B(p.Add(a, k[57])) = b(c)
	*B(p.Add(a, k[58])) = b(c)
	*B(p.Add(a, k[59])) = b(c)
	*B(p.Add(a, k[60])) = b(c)
	*B(p.Add(a, k[61])) = b(c)
	*B(p.Add(a, k[62])) = b(c)
	*B(p.Add(a, k[63])) = b(c)
	*B(p.Add(a, k[64])) = b(c)
	*B(p.Add(a, base.MemoryEA(m, 0, 18700036, 1))) = b(c)
	*B(p.Add(a, base.MemoryEA(m, 0, 18700228, 1))) = b(c)
	*B(p.Add(a, base.MemoryEA(m, 0, 18700612, 1))) = b(c)
	*B(p.Add(a, k[65])) = b(c)
	*B(p.Add(a, base.MemoryEA(m, 0, 18700804, 1))) = b(c)
	*B(p.Add(a, base.MemoryEA(m, 0, 18700996, 1))) = b(c)
	Fn62080(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn63371(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var a, c, d, e, f i
	var g j
	_ = e
	switch l1 {
	case 0:
		a = l0
		goto a
	case 1:
		goto b
	case 2:
		goto c
	case 3:
		goto d
	case 4:
		goto e
	case 5, 6, 7, 8, 9:
		goto f
	case 10, 11, 12, 13, 14:
		goto g
	default:
	}
h:
	return
a:
	g = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8)))
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 4)))
	d = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 32, 4)))
	e = m.T0[d].(func(*base.Module, i, j, i) i)(m, l2, g, 1)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto i
	}
	goto h
g:
	switch l1 + -10 {
	default:
		a = l0 + 80
		goto a
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	}
f:
	switch l1 + -5 {
	default:
		a = l0 + 40
		goto a
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	}
e:
	a = l0 + 32
	goto a
d:
	a = l0 + 24
	goto a
c:
	a = l0 + 16
	goto a
b:
	a = l0 + 8
	goto a
q:
	a = l0 + 72
	goto a
p:
	a = l0 + 64
	goto a
o:
	a = l0 + 56
	goto a
n:
	a = l0 + 48
	goto a
m:
	a = l0 + 112
	goto a
l:
	a = l0 + 104
	goto a
k:
	a = l0 + 96
	goto a
j:
	a = l0 + 88
	goto a
i:
	return
}
func Fn63656(m *base.Module, l0 int32) {
	a := m.M
	var j, c, l, d, n, e, o, q, r, s, t, g, f, h, b i
	j = m.G0
	c = j - 16
	m.G0 = c
	l = m.G1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l+384)), 0, 4)))
	if d != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 640, 4))) = 0
a:
	m.G0 = c + 16
	return
b:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4260, 4)))
	e = Fn9646(m, c+4, 9359917)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 824, 4)))
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < r {
		goto d
	}
	s = *I(p.Add(a, u(e)))
	t = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, s, t&2147483647)
	a = m.M
d:
	if q&256 == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 640, 4))) = 2
	goto a
c:
	return
e:
	g = *I(p.Add(a, v(u(d))+v(k[66])))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 196, 4)))
	if f == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 640, 4))) = 0
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 640, 4))) = 1
	h = 96
	if u(f) < u(h) {
		goto f
	}
	b = h
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 740, 4))) = b
	if b == 0 {
		goto a
	}
	base.MemoryCopy(m, l0+644, g+100, b)
	goto a
f:
	b = f
	goto g
}
func Fn64131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, g, c, d, q, r, s, e, t, h, w, x, y, z, A, C i
	var D, E, F, G, K, L, N, O, P, k, l, n, Q, R, S, T i
	var U, V, W, X, o i
	var Y, Z j
	_, _, _ = A, F, O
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
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	h = q
f:
	switch h & 65535 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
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
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+i(u(e)>>3))), 0, 1))))
	if i(u(t)>>(uint(e&7)%32))&1 == 0 {
		goto a
	}
	h = e
	goto f
i:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))))
	if K != 1 {
		goto j
	}
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
	L = *I(p.Add(a, u(c)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 32, 4)))
	O = m.T0[N].(func(*base.Module, i, j, i) i)(m, c, Z, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	goto a
h:
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	D = *I(p.Add(a, u(c)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 32, 4)))
	F = m.T0[E].(func(*base.Module, i, j, i) i)(m, c, Y, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto a
g:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	y = *I(p.Add(a, u(c)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 4)))
	A = m.T0[z].(func(*base.Module, i, i, i, i) i)(m, c, w, x, 16044356)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		goto a
	}
b:
	return 0
j:
	k = 0
	l = *I(p.Add(a, v(u(c))+12))
	if l == k {
		goto k
	}
	n = l + k
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	S = Q | R
	*B(p.Add(a, u(n))) = b(S)
l:
	goto a
k:
	T = i(*B(p.Add(a, v(u(c))+16)))
	if T != 1 {
		goto m
	}
	U = 1
	*B(p.Add(a, v(u(c))+17)) = b(U)
	V = m.G1
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V+384)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 6244, 4)))
	*I(p.Add(a, v(u(c))+20)) = X
m:
	goto l
}
func Fn64285(m *base.Module, l0 int32) int32 {
	var q u
	a := m.M
	var r, c, b, s, t, w, x, y, z, f, g, A, B, C, l, d i
	var D, n, h, o, k, E, F i
	var e j
	_, _ = x, F
	r = m.G0
	c = r - 16
	m.G0 = c
	b = Fn9012(m, 44)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = e
	*I(p.Add(a, v(u(b))+4)) = 15055296
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 8))) = e
	*I(p.Add(a, u(b))) = 11575652
	*I(p.Add(a, v(u(b))+8)) = b + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 8))) = e
	t = m.G1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+384)), 0, 4)))
	x = Fn9559(m, 17906928, 0)
	a = m.M
	y = 0
	z = *I(p.Add(a, base.MemoryEA(m, 0, 17906964, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 20, 4)))
	if f == y {
		goto b
	}
	g = Fn13858(m, w+4, f*1128)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = g
	if g == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = g
	Fn27378(m, 27651, c+8)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+24)) = f
	C = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(b))+20)) = C
b:
	l = 17906928
d:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	d = *I(p.Add(a, base.MemoryEA(m, 17906928, 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, 17906928, 4, 4)))
	n = 0
	h = d & 2147483647
	if h == 1 {
		goto e
	}
	o = d + -1
f:
	if h == 2147483647 {
		goto g
	}
	k = o
h:
	E = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4))), base.Ui32(d), base.Ui32(k)))
	if d != E {
		goto d
	}
	if k != 0 {
		goto c
	}
	if D != 0 {
		goto i
	}
	if -1 < d {
		goto c
	}
i:
	F = Fn9368(m, l, h)
	a = m.M
c:
	m.G0 = c + 16
	return b
a:
	return 0
e:
	o = n
	goto f
g:
	k = n
	goto h
}
func Fn64709(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, k, l, e, n, o, q, r, s, t, w, x, y i
	var z, A, B, C, c, D, E, F, d i
	var G, H j
	_ = z
	f = m.G0
	b = f - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = 0
	g = Fn64710(m, l0, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		c = 1
		goto d
	}
	k = *I(p.Add(a, u(b)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if l < 0 {
		goto e
	}
	e = b
f:
	n = *I(p.Add(a, base.MemoryEA(m, 0, 17697884, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	q = m.T0[o].(func(*base.Module, i, i) i)(m, e, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = q
d:
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < D {
		d = c
		goto b
	}
	E = *I(p.Add(a, u(b)))
	F = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, E, F&2147483647)
	a = m.M
	d = c
b:
	m.G0 = b + 16
	return d
a:
	s = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < t {
		goto g
	}
	w = *I(p.Add(a, u(b)))
	x = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, w, x&2147483647)
	a = m.M
g:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
	y = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	if y == 0 {
		goto h
	}
	m.ExcPending = 1
c:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	e = k
	goto f
h:
	m.G0 = b
	z = Fn9042(m, i(H))
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	Fn9043(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	d = 1
	goto b
i:
	return 0
}
func Fn64982(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, o, q, r, s, d, t, e, f, w, x, c, h, k, y, z i
	var A, C, D, E, F, G, H, l, J, n i
	var K j
	_ = A
	g = m.G0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	s = *I(p.Add(a, v(u(l0))+8))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	e = *I(p.Add(a, v(u(d))+4))
	f = l2&-8 + 8
	if u(t-e) < u(f) {
		goto c
	}
	*I(p.Add(a, v(u(d))+4)) = e + f
	c = e
d:
	h = r + o<<2
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = c
	if c != 0 {
		goto e
	}
	k = 0
	Fn52178(m, 3950, k, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
f:
	n = base.B2i32(c == 0)
g:
	return n
e:
	if l2 == 0 {
		goto h
	}
	base.MemoryCopy(m, c, l1, l2)
h:
	G = *I(p.Add(a, u(h)))
	H = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(G+l2)), 0, 1))) = b(H)
	l = *I(p.Add(a, v(u(l0))+28))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	*I(p.Add(a, v(u(l))+8)) = J + l2
	goto f
a:
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	z = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	if z == 0 {
		goto j
	}
	m.ExcPending = 1
	goto a
c:
	w = Fn52150(m, d, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	c = w
	goto d
j:
	m.G0 = g
	A = Fn9042(m, i(K))
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn52473(m, 537668)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = 1
	goto g
i:
	return 0
}
func Fn65257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var g, h, b, f, q, r, c, s, t, j, e, k, l, n, o, d i
	g = 0
	if u(l2) < u(l4) {
		d = g
		goto a
	}
	if l4 != 0 {
		goto e
	}
	if l6 != 0 {
		goto f
	}
	return 1
a:
	return d
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l5+n)), 0, 4))) = l4
	*I(p.Add(a, base.MemoryEA(m, v(u(l5+o)), 0, 4))) = k
	d = l
	goto a
e:
	b = l1
c:
	if b == l1+l2-l4+1 {
		d = g
		goto a
	}
	f = b + 1
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))))
	if q != r {
		b = f
		goto c
	}
	c = 1
g:
	if l4 == c {
		goto d
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+c)), 0, 1))))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+c)), 0, 1))))
	if s != t {
		b = f
		goto c
	}
	c = c + 1
	goto g
f:
	h = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = h
	k = h
	l = 1
	n = 8
	o = 4
	goto b
d:
	j = 2
	if l6 == 0 {
		d = j
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = 0
	e = f + (l1 ^ -1)
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4))) = e
	*I(p.Add(a, v(u(l5))+4)) = e
	if l6 == 1 {
		d = j
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 12, 4))) = e
	k = e + l4
	l = 2
	n = 20
	o = 16
	goto b
	goto d
}
func Fn65306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, o, Q, R, d, e, T, U, aD, V, w, aE, aF, f, W, X i
	var aG, Y, x, aH, aI, g, Z, aJ, aK, aL, q, aa, ab, ac, ad, b i
	var ae, af, y, ag, z, ah, A, ai, C, aj, h, D, ak, E, F, al i
	var aM, aN, aO, r, am, an, ao, ap, c, aq, ar, G, as, J, at, K i
	var au, L, av, j, N, aw, O, P, ax, aP, ay, aQ, az, aA, k, l i
	var s, t, aB, aC i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if l2 == 0 {
		s = n
		t = o
		goto c
	}
	if l4 == 0 {
		s = n
		t = o
		goto c
	}
	Q = n + l4
	R = o + l2
	d = n
	e = o
o:
	T = 0
	U = R - e
	if U < 2 {
		f = T
		goto a
	}
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if u((aD+1)&255) < 130 {
		f = T
		goto a
	}
	V = 2
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	if w < -1 {
		f = V
		goto a
	}
	if 192 < u((w+-127)&255) {
		f = V
		goto a
	}
	if u(U) < 4 {
		goto d
	}
	if 9 < u((w+-48)&255) {
		goto d
	}
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	if u((aE+1)&255) < 130 {
		goto d
	}
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))))
	if u((aF+-48)&255) < 10 {
		f = 4
		goto a
	}
d:
	f = 0
a:
	W = 0
	X = Q - d
	if X < 2 {
		g = W
		goto b
	}
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if u((aG+1)&255) < 130 {
		g = W
		goto b
	}
	Y = 2
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	if x < -1 {
		g = Y
		goto b
	}
	if 192 < u((x+-127)&255) {
		g = Y
		goto b
	}
	if u(X) < 4 {
		goto e
	}
	if 9 < u((x+-48)&255) {
		goto e
	}
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	if u((aH+1)&255) < 130 {
		goto e
	}
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
	if u((aI+-48)&255) < 10 {
		g = 4
		goto b
	}
e:
	g = 0
b:
	if f == 0 {
		goto h
	}
	if g == 0 {
		goto h
	}
	Z = -1
	switch f + Z {
	case 0:
		goto p
	case 1:
		goto q
	default:
		C = 0
	case 3:
		goto r
	}
i:
	aj = Fn65303(m, l0, e, f, 1)
	a = m.M
	if aj != 0 {
		goto s
	}
	h = C
t:
	if u(h) < 65536 {
		E = h
		goto j
	}
	D = 255
	ak = 10
	E = h&D + ((i(u(h)>>24)*ak+i(u(h)>>16)&D)*126+i(u(h)>>8)&D)*ak + -18464434
j:
	F = E
u:
	al = -1
	switch g + al {
	case 0:
		goto v
	case 1:
		goto w
	default:
		L = 0
	case 3:
		goto x
	}
k:
	av = Fn65303(m, l0, d, g, 1)
	a = m.M
	if av != 0 {
		goto y
	}
	j = L
z:
	if u(j) < 65536 {
		O = j
		goto l
	}
	N = 255
	aw = 10
	O = j&N + ((i(u(j)>>24)*aw+i(u(j)>>16)&N)*126+i(u(j)>>8)&N)*aw + -18464434
l:
	P = O
A:
	if F != P {
		goto B
	}
	k = d + g
	l = e + f
C:
	if u(R) <= u(l) {
		s = k
		t = l
		goto c
	}
	if u(k) < u(Q) {
		d = k
		e = l
		goto o
	}
	s = k
	t = l
c:
	*I(p.Add(a, u(l1))) = t
	*I(p.Add(a, u(l3))) = s
	return 0
D:
	if f != 0 {
		goto E
	}
	aC = -1
F:
	return aC
G:
	return ay - az
B:
	if u(P) < u(F) {
		goto H
	}
	aB = -1
I:
	return aB
h:
	if g|f != 0 {
		goto D
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax+aP)), 0, 1))))
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax+aQ)), 0, 1))))
	if ay != az {
		goto G
	}
	aA = 1
	k = d + aA
	l = e + aA
	goto C
f:
	if 32095 < u(b+-33088) {
		goto J
	}
	ae = b & 255
	if 127 < u(ae) {
		goto K
	}
	af = -64
L:
	A = (ae+i(u(b)>>8)*190+af)<<1 + 12953588
m:
	ai = i(*H(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 2))))
	if ai == 0 {
		C = b
		goto i
	}
	F = ai | -6291456
	goto u
r:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aa = 24
	ab = 65280
	ac = 8
	ad = q<<(uint(aa)%32) | q&ab<<(uint(ac)%32) | (i(u(q)>>(uint(ac)%32))&ab | i(u(q)>>(uint(aa)%32)))
	if ad == -29753799 {
		E = Z
		goto j
	}
	b = ad
	goto f
q:
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	b = aK<<8 | aL
	goto f
p:
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	b = aJ
	goto f
J:
	if 16553210 < u(b+2126971592) {
		goto M
	}
	y = 255
	ag = 10
	A = (b&y+((i(u(b)>>24)*ag+i(u(b)>>16)&y)*126+i(u(b)>>8)&y)*ag)<<1 + 9653212
	goto m
K:
	af = -65
	goto L
M:
	if 50796032 < u(b+1791851978) {
		C = b
		goto i
	}
	z = 255
	ah = 10
	A = (b&z+((i(u(b)>>24)*ah+i(u(b)>>16)&z)*126+i(u(b)>>8)&z)*ah)<<1 + 9182300
	goto m
s:
	h = aj
	goto t
g:
	if 32095 < u(c+-33088) {
		goto N
	}
	aq = c & 255
	if 127 < u(aq) {
		goto O
	}
	ar = -64
P:
	K = (aq+i(u(c)>>8)*190+ar)<<1 + 12953588
n:
	au = i(*H(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 2))))
	if au == 0 {
		L = c
		goto k
	}
	P = au | -6291456
	goto A
x:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	am = 24
	an = 65280
	ao = 8
	ap = r<<(uint(am)%32) | r&an<<(uint(ao)%32) | (i(u(r)>>(uint(ao)%32))&an | i(u(r)>>(uint(am)%32)))
	if ap == -29753799 {
		O = al
		goto l
	}
	c = ap
	goto g
w:
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	c = aN<<8 | aO
	goto g
v:
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	c = aM
	goto g
N:
	if 16553210 < u(c+2126971592) {
		goto Q
	}
	G = 255
	as = 10
	K = (c&G+((i(u(c)>>24)*as+i(u(c)>>16)&G)*126+i(u(c)>>8)&G)*as)<<1 + 9653212
	goto n
O:
	ar = -65
	goto P
Q:
	if 50796032 < u(c+1791851978) {
		L = c
		goto k
	}
	J = 255
	at = 10
	K = (c&J+((i(u(c)>>24)*at+i(u(c)>>16)&J)*126+i(u(c)>>8)&J)*at)<<1 + 9182300
	goto n
y:
	j = av
	goto z
H:
	aB = 1
	goto I
E:
	aC = 1
	goto F
}
func Fn65411(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, f, d, g, n, o, q, e, r, s, t, y, z, w, h, j i
	var l, x i
	if l1 == 0 {
		goto d
	}
	a = l0
	f = 248
	d = l1
e:
	g = i(*B(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 1))))
	n = base.I32_extend8_s(g)
	if -1 < n {
		goto f
	}
	o = g * 20
	q = *I(p.Add(c, base.MemoryEA(m, v(u(o)), 13725104, 4)))
	if q&16 != 0 {
		goto g
	}
	e = f
h:
	if d == 1 {
		goto a
	}
	if q&32 == 0 {
		goto a
	}
	r = i(*B(p.Add(c, base.MemoryEA(m, v(u(a)), 1, 1))))
	if u(r+-207) < 4294967250 {
		goto a
	}
	*B(p.Add(c, v(u(a))+1)) = b(n)
	*B(p.Add(c, u(a))) = b(r)
	h = e
	j = d + -1
	l = a + 1
b:
	x = j + -1
	if x != 0 {
		a = l + 1
		f = h
		d = x
		goto e
	}
d:
	return l1
c:
	h = w
	j = d
	l = a
	goto b
f:
	z = i(*B(p.Add(c, base.MemoryEA(m, v(u(g)), 13721744, 1))))
	*B(p.Add(c, u(a))) = b(z)
	w = f + -8
	goto c
g:
	e = f + -8
	goto h
a:
	s = *I(p.Add(c, base.MemoryEA(m, v(u(o+i(k[67]))), 4, 4)))
	if s < 9 {
		w = e
		goto c
	}
	t = d + -1
	if t == 0 {
		goto i
	}
	base.MemoryCopy(m, a, a+1, t)
i:
	y = e + s + -8
	*B(p.Add(c, base.MemoryEA(m, v(u(l0+l1+-1)), 0, 1))) = b(y)
	h = e
	j = d
	l = a + -1
	goto b
}
func Fn65646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, f, g, w, c, h, k, x, y, l, z, A, n, o, B, C i
	var q, r, D, d, E i
	var s, F, e, t j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	f = 1
	if f < b {
		goto a
	}
	g = f
b:
	w = *I(p.Add(a, u(l0)))
	c = w
	h = g
	s = base.I64_extend_i32_s(l2)
c:
	F = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))))
	e = F*base.I64_extend_i32_s(l1) + s
	*U(p.Add(a, u(c))) = u(e)
	t = j(v(e) >> 32)
	k = h + -1
	if k != 0 {
		c = c + 4
		h = k
		s = t
		goto c
	}
	if 4294967296 <= v(e) {
		goto d
	}
	return l0
a:
	g = b
	goto b
d:
	x = *I(p.Add(a, v(u(l0))+8))
	if x <= b {
		goto e
	}
	d = l0
f:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*U(p.Add(a, base.MemoryEA(m, v(u(E+b<<2)), 0, 4))) = u(t)
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = b + 1
	return d
e:
	y = *I(p.Add(a, v(u(l0))+4))
	l = Fn65647(m, y+1, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto g
	}
	A = *I(p.Add(a, v(u(l0))+16))
	n = A<<2 + 8
	if n == 0 {
		goto h
	}
	o = 12
	base.MemoryCopy(m, l+o, l0+o, n)
h:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if u(l0) < u(B) {
		goto i
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	if u(l0) < u(C) {
		goto j
	}
i:
	Fn9058(m, l0)
	a = m.M
k:
	d = l
	goto f
g:
	return 0
j:
	q = *I(p.Add(a, v(u(l0))+4))
	if 15 < q {
		goto l
	}
	r = l3 + q<<2 + 12
	D = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, u(l0))) = D
	*I(p.Add(a, u(r))) = l0
l:
	goto k
}
func Fn65710(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var al, d, am, z, h, an, ao, ap, aq, ar, as, A, at, au, av, aw i
	var ax, ay, l, n, az, C, aA, D, aB, aC, aD, aE, aF, aG, E, F i
	var G, H, K, L, o, N, q, O, r, P, Q, aH, R, c, e, aI i
	var aJ, S, T, f, V, W, X, g, s, Y, Z, aa, t, ab, ac, aK i
	var ad, w, aL, aM, x, ae, af, ag, ah, aN, ai, aj, ak, y, aO j
	al = m.G0
	d = al - 16
	m.G0 = d
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 1))))
	if am == 0 {
		goto d
	}
	h = 1
e:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if an != 2 {
		goto f
	}
	ao = *I(p.Add(a, v(u(l1))+8))
	ap = *I(p.Add(a, v(u(l0))+8))
	l = ao
	n = ap
a:
	az = *I(p.Add(a, v(u(l0))+16))
	C = 60
	aA = *I(p.Add(a, v(u(l0))+12))
	D = 3600
	aB = *I(p.Add(a, v(u(l0))+20))
	aC = *I(p.Add(a, v(u(l1))+16))
	aD = *I(p.Add(a, v(u(l1))+12))
	aE = *I(p.Add(a, v(u(l1))+20))
	ad = base.I64_extend_i32_s(h)
	w = 1000000
	aL = j(*U(p.Add(a, v(u(l0))+24)))
	aM = j(*U(p.Add(a, v(u(l1))+24)))
	x = (base.I64_extend_i32_s(n-l*h)*86400+base.I64_extend_i32_u(az*C+aA*D+aB)-base.I64_extend_i32_u(aC*C+aD*D+aE)*ad)*w + (aL - aM*ad)
	ae = 63
	af = x >> (uint(ae) % 64)
	ag = x ^ af - af
	ah = base.I64_div_u_s(ag, w)
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = ah
	aN = ag - ah*w
	*U(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4))) = u(aN)
	aF = base.I32_wrap_i64(j(v(x) >> (uint(ae) % 64)))
	*B(p.Add(a, v(u(l0))+28)) = b(aF)
	*I(p.Add(a, v(u(l0))+8)) = 0
	*J(p.Add(a, u(l0))) = 0
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*I(p.Add(a, v(u(l0))+24)) = aG
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	aj = 86400
	ak = base.I64_div_s(ai, aj)
	E = base.I32_wrap_i64(ai - ak*aj)
	F = 3600
	G = base.I32_div_s(E, F)
	*I(p.Add(a, v(u(l0))+12)) = G
	H = E - G*F
	K = 60
	L = base.I32_div_s(base.I32_extend16_s(H), K)
	*I(p.Add(a, v(u(l0))+16)) = base.I32_extend16_s(L)
	*I(p.Add(a, v(u(l0))+20)) = base.I32_extend16_s(H - L*K)
	y = base.I64_extend32_s(ak)
	o = l0 + 4
	N = l0 + 8
	if 18446744073705899481 < v(y+-3652500) {
		goto g
	}
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = q
	*I(p.Add(a, u(l0))) = q
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = 1
	m.G0 = d + 16
	return
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = z
	aK = *I(p.Add(a, v(u(l1))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = aK
	aO = *J(p.Add(a, v(u(l1))+20))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8))) = aO
	goto b
d:
	z = *I(p.Add(a, v(u(l1))+12))
	if u(z) <= 23 {
		goto h
	}
	h = -1
	goto e
f:
	aq = *I(p.Add(a, u(l0)))
	ar = *I(p.Add(a, v(u(l0))+4))
	as = *I(p.Add(a, v(u(l0))+8))
	A = Fn65681(m, aq, ar, as)
	a = m.M
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	if at == 2 {
		au = *I(p.Add(a, v(u(l1))+8))
		l = au
		n = A
		goto a
	}
	av = *I(p.Add(a, u(l1)))
	aw = *I(p.Add(a, v(u(l1))+4))
	ax = *I(p.Add(a, v(u(l1))+8))
	ay = Fn65681(m, av, aw, ax)
	a = m.M
	l = ay
	n = A
	goto a
g:
	O = 100
	r = base.I32_div_u_s(base.I32_wrap_i64(y)*O, i(36525))
	P = r + -1
	Q = 2
	aH = base.I32_div_u_s(P&65535, O)
	R = 3
	c = r
	e = base.I32_wrap_i64(base.I64_extend_i32_u(r)*4294966931+y) - i(u(P)>>(uint(Q)%32)) + i(u(aH*R+R)>>(uint(Q)%32))
i:
	aI = base.I32_div_u_s(c, i(100))
	aJ = base.I32_div_u_s(c, i(400))
	if c&3 != 0 {
		f = 365
		goto c
	}
	if aI*100 != c {
		f = 366
		goto c
	}
	if aJ*400 == c {
		goto j
	}
	S = 365
k:
	if c != 0 {
		goto l
	}
	T = 365
m:
	f = T
c:
	if !(u(e) <= u(f)) {
		c = c + 1
		e = e - f
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 1
	V = 59
	W = base.B2i32(f == 366) & base.B2i32(u(V) < u(e))
	X = e + -1
	if W != 0 {
		goto n
	}
	g = e
o:
	if u(g) < 32 {
		ac = g
		goto p
	}
	s = 1
	Y = g
	Z = 31
q:
	aa = s + 1
	*I(p.Add(a, u(o))) = aa
	t = Y - Z
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+i(k[68]))), 0, 1))))
	if u(ab) < u(t) {
		s = aa
		Y = t
		Z = ab
		goto q
	}
	ac = t
p:
	*I(p.Add(a, u(l0))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = ac + W&base.B2i32(X == V)
	goto b
j:
	S = 366
	goto k
l:
	T = S
	goto m
n:
	g = X
	goto o
}
func Fn65802(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c j
	var d, e, f, n, g, b, o, h, k, q, l i
	if l2 == 0 {
		c = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = c
		*I(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 4))) = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = c
		return -72
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = l1
	d = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l1 + d
	if u(l2) < u(d) {
		goto b
	}
	e = l1 + l2
	f = e + -4
	*I(p.Add(a, v(u(l0))+8)) = f
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, u(l0))) = n
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+-1)), 0, 1))))
	if g == 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+4)) = 8 - (base.I32_clz(g) ^ 31)
	return l2
b:
	*I(p.Add(a, v(u(l0))+8)) = l1
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	*I(p.Add(a, u(l0))) = b
	switch l2 + -2 {
	case 0:
		k = b
		goto a
	case 1:
		goto d
	default:
	}
e:
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+l2+-1)), 0, 1))))
	if l != 0 {
		goto f
	}
	*I(p.Add(a, v(u(l0))+4)) = 0
	return -20
c:
	*I(p.Add(a, v(u(l0))+4)) = 0
	return -1
a:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
	*I(p.Add(a, u(l0))) = q<<8 + k
	goto e
d:
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 1))))
	h = o<<16 | b
	*I(p.Add(a, u(l0))) = h
	k = h
	goto a
f:
	*I(p.Add(a, v(u(l0))+4)) = base.I32_clz(l) - l2<<3 + 9
	return l2
}
func Fn65981(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, g, h, l, c, n, o, d, e i
	var q j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 30060, 4)))
	b = Fn65977(m, l0+29888, l1, l2, f)
	a = m.M
	if 4294967176 < u(b) {
		e = b
		goto a
	}
	if b == 0 {
		goto e
	}
	return -72
a:
	return e
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 30128, 4)))
	if g != 1 {
		goto b
	}
	h = *I(p.Add(a, v(u(l0))+v(k[77])))
	if h == 0 {
		goto b
	}
	Fn65984(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto f
	}
b:
	c = *I(p.Add(a, v(u(l0))+v(k[69])))
	if c == 0 {
		goto c
	}
	n = *I(p.Add(a, v(u(l0))+v(k[78])))
	if n == c {
		goto c
	}
	return -32
f:
	return 0
c:
	o = *I(p.Add(a, v(u(l0))+v(k[70])))
	if o == 0 {
		goto g
	}
	d = *I(p.Add(a, v(u(l0))+v(k[72])))
	*I(p.Add(a, v(u(l0))+v(k[71]))) = base.B2i32(d == 0)
	if d != 0 {
		goto d
	}
	base.MemoryFill(m, l0+29968, i(0), i(88))
	*J(p.Add(a, v(u(l0))+v(k[73]))) = 7046029288634856825
	*J(p.Add(a, v(u(l0))+v(k[74]))) = -4417276706812531889
	*J(p.Add(a, v(u(l0))+v(k[75]))) = 6983438078262162902
d:
	q = *J(p.Add(a, v(u(l0))+v(k[76])))
	*J(p.Add(a, v(u(l0))+v(k[76]))) = q + base.I64_extend_i32_u(l2)
	e = 0
	goto a
g:
	*I(p.Add(a, v(u(l0))+v(k[71]))) = 0
	goto d
}
func Fn65998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var V, w, h, W, d, X, C, e, Y, Z, D, E, aN, aa, ab, ac i
	var ad, F, l, n, ae, af, ag, ah, G, ai, H, K, aO, aj, ak, y i
	var al, am, an, ao, x, f, c, z, L, N, aP, ap, aq, ar, aQ, aR i
	var aS, aT, as, aU, at, aV, aW, o, au, av, g, k, aw, O, P, ax i
	var ay, q, r, az, aA, aB, aC, Q, R, aD, aE, s, t, aF, aG, aH i
	var S, aI, T, U, aX, aJ, aK, A, aL, aM i
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd j
	var be, bf, bg, bh, bi j
	V = -70
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	h = *I(p.Add(a, u(l3)))
	W = w + h
	if u(l1-l0) < u(W) {
		A = V
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if u(h) <= u(l5-d) {
		goto f
	}
	return -20
b:
	return A
f:
	X = d + h
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	if u(l0) <= u(d) {
		goto g
	}
	if u(l0) < u(X) {
		A = V
		goto b
	}
g:
	e = l0 + h
	Y = e - C
	if h < 8 {
		goto h
	}
	Z = l0 - d
	if Z < -7 {
		goto i
	}
h:
	if h < 1 {
		goto d
	}
	D = l0
	E = d
j:
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))) = b(aN)
	aa = 1
	ab = D + aa
	if u(ab) < u(e) {
		D = ab
		E = E + aa
		goto j
	}
d:
	*I(p.Add(a, u(l4))) = X
	if u(e-l6) < u(C) {
		goto k
	}
	x = w
	f = Y
	c = e
l:
	z = c + x
	if 7 < x {
		goto m
	}
	if x < 1 {
		goto a
	}
	L = c
	N = f
n:
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))) = b(aP)
	ap = 1
	aq = L + ap
	if u(aq) < u(z) {
		L = aq
		N = N + ap
		goto n
	}
a:
	A = W
	goto b
i:
	if u(h) < 32 {
		goto e
	}
	if 4294967279 < u(Z) {
		goto e
	}
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	ac = 8
	aZ = *J(p.Add(a, base.MemoryEA(m, v(u(d+ac)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+ac)), 0, 8))) = aZ
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = aY
	ad = -32
	F = h + ad
	if u(F) < 17 {
		goto o
	}
	l = l0 + 16
	n = d + 32
p:
	a0 = *J(p.Add(a, base.MemoryEA(m, v(u(n+-16)), 0, 8)))
	ae = 8
	a1 = *J(p.Add(a, base.MemoryEA(m, v(u(n+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l+ae)), 0, 8))) = a1
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = a0
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(n+ae)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l+24)), 0, 8))) = a3
	*J(p.Add(a, base.MemoryEA(m, v(u(l+16)), 0, 8))) = a2
	af = 32
	ag = l + af
	if u(ag) < u(l0+F) {
		l = ag
		n = n + af
		goto p
	}
o:
	ah = d + F
	G = e + ad
q:
	ai = e - G
	H = ah
	K = G
r:
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))) = b(aO)
	aj = 1
	ak = ai + -1
	if ak != 0 {
		ai = ak
		H = H + aj
		K = K + aj
		goto r
	}
	goto d
e:
	ah = d
	G = l0
	goto q
k:
	if u(e-l7) < u(C) {
		A = -20
		goto b
	}
	y = Y - l6
	al = l8 + y
	am = y + w
	if 0 < am {
		goto s
	}
	if w == 0 {
		goto a
	}
	base.MemoryCopy(m, e, al, w)
	goto a
s:
	an = 0
	ao = an - y
	if ao == an {
		goto t
	}
	base.MemoryCopy(m, e, al, ao)
t:
	x = am
	f = l6
	c = e - y
	goto l
m:
	ar = c - f
	if 7 < u(ar) {
		goto u
	}
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(aQ)
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(aR)
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))) = b(aS)
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 3, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(aT)
	as = ar << 2
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 14733328, 4)))
	at = f + aU
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = aV
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 14733360, 4)))
	o = at - aW
v:
	au = x + -8
	av = 8
	g = c + av
	k = o + av
	if u(l2) < u(z) {
		goto w
	}
	aw = g + au
	if 15 < g-k {
		goto x
	}
	O = g
	P = k
y:
	a5 = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = a5
	ax = 8
	ay = O + ax
	if u(ay) < u(aw) {
		O = ay
		P = P + ax
		goto y
	}
	goto a
u:
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = a4
	o = f
	goto v
w:
	if u(g) <= u(l2) {
		goto z
	}
	S = g
	aI = k
A:
	if u(z) <= u(S) {
		goto a
	}
	T = S
	U = aI
B:
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))) = b(aX)
	aJ = 1
	aK = T + aJ
	if u(aK) < u(z) {
		T = aK
		U = U + aJ
		goto B
	}
	goto a
x:
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	aL = 16
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(o+aL)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aL)), 0, 8))) = a7
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = a6
	if u(au) < 17 {
		goto a
	}
	q = o + 40
	r = c + 24
C:
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(q+-16)), 0, 8)))
	az = 8
	a9 = *J(p.Add(a, base.MemoryEA(m, v(u(q+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r+az)), 0, 8))) = a9
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = a8
	ba = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(q+az)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r+24)), 0, 8))) = bb
	*J(p.Add(a, base.MemoryEA(m, v(u(r+16)), 0, 8))) = ba
	aA = 32
	aB = r + aA
	if u(aB) < u(aw) {
		q = q + aA
		r = aB
		goto C
	}
	goto a
z:
	aC = l2 - g
	if 15 < g-k {
		goto D
	}
	Q = g
	R = k
E:
	bc = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = bc
	aD = 8
	aE = Q + aD
	if u(aE) < u(l2) {
		Q = aE
		R = R + aD
		goto E
	}
c:
	S = l2
	aI = k + aC
	goto A
D:
	bd = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	aM = 16
	be = *J(p.Add(a, base.MemoryEA(m, v(u(o+aM)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aM)), 0, 8))) = be
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = bd
	if aC < 17 {
		goto c
	}
	s = c + 24
	t = o + 40
F:
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(t+-16)), 0, 8)))
	aF = 8
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(t+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(s+aF)), 0, 8))) = bg
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = bf
	bh = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	bi = *J(p.Add(a, base.MemoryEA(m, v(u(t+aF)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(s+24)), 0, 8))) = bi
	*J(p.Add(a, base.MemoryEA(m, v(u(s+16)), 0, 8))) = bh
	aG = 32
	aH = s + aG
	if u(aH) < u(l2) {
		s = aH
		t = t + aG
		goto F
	}
	goto c
	goto c
}
func Fn66011(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c j
	var d, e, f, n, g, b, o, h, k, q, l i
	if l2 == 0 {
		c = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = c
		*I(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 4))) = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = c
		return -72
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = l1
	d = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l1 + d
	if u(l2) < u(d) {
		goto b
	}
	e = l1 + l2
	f = e + -4
	*I(p.Add(a, v(u(l0))+8)) = f
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, u(l0))) = n
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+-1)), 0, 1))))
	if g == 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+4)) = 8 - (base.I32_clz(g) ^ 31)
	return l2
b:
	*I(p.Add(a, v(u(l0))+8)) = l1
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	*I(p.Add(a, u(l0))) = b
	switch l2 + -2 {
	case 0:
		k = b
		goto a
	case 1:
		goto d
	default:
	}
e:
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+l2+-1)), 0, 1))))
	if l != 0 {
		goto f
	}
	*I(p.Add(a, v(u(l0))+4)) = 0
	return -20
c:
	*I(p.Add(a, v(u(l0))+4)) = 0
	return -1
a:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
	*I(p.Add(a, u(l0))) = q<<8 + k
	goto e
d:
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 1))))
	h = o<<16 | b
	*I(p.Add(a, u(l0))) = h
	k = h
	goto a
f:
	*I(p.Add(a, v(u(l0))+4)) = base.I32_clz(l) - l2<<3 + 9
	return l2
}
func Fn66440(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, c, C, D, q, E, F, r, s, G, H, K, L, b, N, t i
	var w, x, g, e, y, h, l, z, O, P, Q, R, n i
	var S, f, A, d, o, T j
	_, _ = H, R
	B = m.G0
	c = B - 16
	m.G0 = c
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(23988416), 4)))))
	if C == 221 {
		goto f
	}
	Fn66441(m, 23988416)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
f:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1<<2)), 23988424, 4)))
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(23988416), 4)))))
	if E == 221 {
		goto g
	}
	Fn66441(m, 23988416)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
g:
	if q <= l0 {
		goto h
	}
	n = l0 + 1
b:
	m.G0 = c + 16
	return n
a:
	return 0
h:
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = r
	if l0 != q {
		goto i
	}
	s = Fn9143(m)
	a = m.M
	if s != 0 {
		goto j
	}
k:
	n = l0 + 1
	goto b
i:
	H = 0
	K = *I(p.Add(a, base.MemoryEA(m, 0, 23988440, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = K
	S = *J(p.Add(a, k[79]))
	*J(p.Add(a, u(c))) = S
	L = m.G0
	b = L - 48
	m.G0 = b
	N = m.G4
l:
	t = *I(p.Add(a, v(u(c))+8))
	f = *J(p.Add(a, u(c)))
	if f == 0 {
		goto m
	}
	if 0 < f {
		goto c
	}
n:
	m.G0 = b + 48
	n = r
	goto b
j:
	G = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(G+28)), 0, 4))) = s
	goto k
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 8))) = 2147483647
	*I(p.Add(a, v(u(b))+32)) = -1
	w = b + 24
	A = *J(p.Add(a, v(u(b))+32))
	if A == f {
		goto o
	}
	x = base.B2i32(A < f)
p:
	if x != 0 {
		goto q
	}
	g = c
r:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = e
	d = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, v(u(b))+16)) = d
	if e == -1 {
		goto s
	}
	if -1 < d {
		h = e
		o = d
		goto d
	}
	y = e + 3
	if 4000000000 <= u(y) {
		goto t
	}
	h = y
	o = d
d:
	*J(p.Add(a, v(u(b))+32)) = o
	l = i(u(h) >> 2)
e:
	*I(p.Add(a, v(u(b))+40)) = l
u:
	z = b + 32
	O = Fn9094(m, z, z)
	a = m.M
	if O == 0 {
		goto v
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if P == 27 {
		goto u
	}
v:
	Q = *I(p.Add(a, u(w)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = Q
	T = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, u(b))) = T
	R = Fn66488(m, c, b)
	a = m.M
	goto l
m:
	if t == 0 {
		goto n
	}
	goto c
o:
	x = base.B2i32(t != 0)
	goto p
q:
	g = b + 32
	goto r
s:
	if d < 0 {
		goto w
	}
	*J(p.Add(a, v(u(b))+32)) = 9223372036854775807
	l = 999999999
	goto e
t:
	h = e + 294967299
	o = d + 1
	goto d
w:
	*J(p.Add(a, v(u(b))+32)) = j(-9223372036854775807 - 1)
	l = 0
	goto e
}
