package p228

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p227"
	"sync/atomic"
	p "unsafe"
)

func Fn422(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, x, b, f, y, l, n, o, d, z, A, B, q, C, D, g i
	var E, F, G, H, J, K, r, L, N, O, P, Q, R, S, T, s i
	var U, h, V, j, t, W, k, X, c, Y, Z, aa, ab, w i
	_, _, _, _ = F, Q, S, aa
	e = 0
	x = m.G0
	b = x - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	y = *I(p.Add(a, v(u(l0))+12))
	if f|y == e {
		w = 1
		goto e
	}
	l = l0 + 12
	if f != 0 {
		goto f
	}
	n = l
g:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	d = Fn1259(m, 9376888)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if d == 0 {
		c = e
		goto b
	}
	A = Fn1277(m, d, 108, 3, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A < 1 {
		c = e
		goto b
	}
	q = 0
	C = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 560, 4)))
	g = Fn2407(m, b+12, 865851, q, 890277, 4, C, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if g == 0 {
		c = q
		goto b
	}
	F = Fn2576(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
h:
	H = Fn2337(m, g, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H != 0 {
		goto c
	}
	K = *I(p.Add(a, v(u(b))+12))
	if K != 0 {
		goto c
	}
	r = 0
	L = Fn1277(m, d, 2, r, r)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto h
	}
c:
	Fn2384(m, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, v(u(b))+12))
	if P != 0 {
		goto i
	}
	Q = Fn2580(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	c = 0
b:
	Y = *I(p.Add(a, v(u(b))+12))
	Fn3229(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = Fn1260(m, d)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	w = base.B2i32(0 < c)
e:
	m.G0 = b + 16
	return w
f:
	n = f + 4
	goto g
a:
	return 0
i:
	S = Fn2578(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if s != 0 {
		goto j
	}
	j = 0
d:
	t = *I(p.Add(a, v(u(l0))+16))
	if t == 0 {
		c = j
		goto b
	}
	W = *I(p.Add(a, v(u(b))+12))
	k = Fn379(m, t, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if k < 1 {
		c = k
		goto b
	}
	*I(p.Add(a, v(u(b))+12)) = 0
	c = k
	goto b
j:
	U = *I(p.Add(a, v(u(b))+12))
	h = Fn380(m, s, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if h < 1 {
		j = h
		goto d
	}
	*I(p.Add(a, v(u(b))+12)) = 0
	j = h
	goto d
}
func Fn519(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, b, D, q, E, F, r, h, G, J, K, s, L, N, O, j i
	var P, Q, R, S, g, k, t, T, d, U, V, W, w, e, X, Y i
	var Z, l, aa, ab, ac, f, n, ad, ae, x, c, y, af, ag, ah, z i
	var o, ai, aj, A, B i
	if l1 != -1 {
		d = l1
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if C == 0 {
		goto e
	}
	b = 0
f:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	if u(b) < u(D) {
		goto g
	}
	j = -1
h:
	switch j + -4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		d = j
	}
b:
	if u(d) <= 8 {
		e = d
		goto a
	}
k:
	return 0
a:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 116, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 40, 4)))
	if Z&2|e != 0 {
		goto l
	}
	o = 9372564
m:
	ai = Fn521(m, l0, 327691, o)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto n
	}
	if ai != 0 {
		goto o
	}
	A = 0
p:
	B = A
q:
	return B
j:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 20, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 124, 4)))
	if W != 0 {
		goto r
	}
	w = 5
s:
	e = w
	goto a
e:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 20, 4)))
	O = base.I32_div_s(L-N, i(20))
	d = O
	goto b
g:
	q = *I(p.Add(a, v(u(l0))+4))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 860, 4)))
	if u(E+9) <= u(b) {
		r = 0
		goto c
	}
	if u(b) < 9 {
		goto t
	}
	F = *I(p.Add(a, v(u(q))+220))
	h = F + b<<3 + -72
u:
	if h == 0 {
		goto v
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 604, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 20, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if J&K != 0 {
		j = b
		goto h
	}
v:
	b = b + 1
	goto f
c:
	h = r
	goto u
t:
	r = b<<3 + 9361680
	goto c
i:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 604, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 20, 4)))
	if Q == 32 {
		e = 4
		goto a
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 20, 4)))
	g = 6
	k = S + 124
w:
	t = 4
	if u(g) < u(t) {
		e = t
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if T != 0 {
		d = g
		goto b
	}
	g = g + -1
	k = k + -20
	goto w
r:
	w = 6
	goto s
l:
	l = *I(p.Add(a, v(u(l0))+4))
	aa = i(*H(p.Add(a, base.MemoryEA(m, v(u(e<<1)), 9372544, 2))))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 828, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 836, 4)))
	f = ac
	n = ab
x:
	if n != 0 {
		goto y
	}
	c = 0
z:
	if c == 0 {
		goto k
	}
	y = 0
	if c == y {
		goto d
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if af != 0 {
		goto A
	}
B:
	z = 1
C:
	if z == 0 {
		B = y
		goto q
	}
	o = c
	goto m
y:
	ad = i(*H(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 2))))
	if ad != aa {
		goto D
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(f+36)), 0, 4)))
	if ae != 0 {
		goto E
	}
	x = 0
F:
	c = x
	goto z
D:
	f = f + 60
	n = n + -1
	goto x
E:
	x = f
	goto F
d:
	z = 0
	goto C
A:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	ah = Fn230(m, l, ag)
	a = m.M
	if ah == 0 {
		goto d
	}
	goto B
n:
	return 0
o:
	A = o
	goto p
}
func Fn555(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, y, f, n, j, g, c, o, z, A, b, q, r, B, C, D i
	var E, F, s, G, H, J, K, L, N, O, P, Q, R, S, T, U i
	var k, t, V, W, l, w, X, Y, d, e, Z, x i
	h = 0
	y = m.G0
	f = y - 16
	m.G0 = f
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = h
	g = h
	c = -1
	o = h
e:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3756, 4)))
	if u(z) <= u(g) {
		e = o
		goto c
	}
	A = *I(p.Add(a, v(u(l0))+3752))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(A+j)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if q == 64 {
		d = c
		goto a
	}
	if q == 675 {
		d = c
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if r == 6 {
		d = c
		goto a
	}
	if r == 116 {
		d = c
		goto a
	}
	B = Fn525(m, l0, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B == 0 {
		d = c
		goto a
	}
	if b == 0 {
		goto d
	}
	D = *I(p.Add(a, v(u(b))+12))
	if D != 0 {
		goto f
	}
g:
	s = 1
h:
	if s == 0 {
		d = c
		goto a
	}
	if l2 != 0 {
		goto i
	}
	G = Fn559(m, l0, b, -1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G == 0 {
		d = c
		goto a
	}
	J = *I(p.Add(a, v(u(l0))+1768))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 20, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(K+L*20)), 4, 4)))
	k = N
j:
	t = *I(p.Add(a, v(u(b))+20))
	if t == 912 {
		goto k
	}
	if t != 408 {
		e = b
		goto c
	}
	if c != -1 {
		l = c
		goto l
	}
	V = Fn526(m, k)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	l = V
l:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	if w == 0 {
		e = b
		goto c
	}
	if l != w {
		d = l
		goto a
	}
	e = b
c:
	Z = *I(p.Add(a, v(u(l0))+3756))
	m.G0 = f + 16
	if Z == g {
		goto m
	}
	x = e
n:
	return x
a:
	j = j + 4
	g = g + 1
	c = d
	o = b
	goto e
b:
	return 0
d:
	s = 0
	goto h
f:
	E = *I(p.Add(a, v(u(b))+16))
	F = Fn230(m, n, E)
	a = m.M
	if F == 0 {
		goto d
	}
	goto g
i:
	O = *I(p.Add(a, v(u(l0))+4))
	P = Fn221(m, l2, f+12, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if P == 0 {
		d = c
		goto a
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if R != S {
		d = c
		goto a
	}
	T = Fn560(m, l0, b, l1, l2)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if T == 0 {
		d = c
		goto a
	}
	k = l2
	goto j
k:
	X = Fn561(m, n, k, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if X != 0 {
		e = b
		goto c
	}
	d = c
	goto a
m:
	x = 0
	goto n
}
func Fn838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var N, b, O, d, P, Q, z, A, R, S, T, e, U, j, V, W i
	var f, C, g, k, l, X, Y, h, Z, D, n, aa, ab, ac, E, o i
	var q, ad, r, F, ae, G, J, af, ag, ah, s, K, ai, aj, ak, t i
	var al, am, an, ao, ap, aq, ar, as, w, L, at, au, av, aw, c, ax i
	var ay, x, az, y i
	N = m.G0
	b = N - 16
	m.G0 = b
	O = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 914, 2))))
	if O == 0 {
		goto e
	}
	d = b + 12
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 4)))
	Q = i(*H(p.Add(a, base.MemoryEA(m, v(u(P)), 18, 2))))
	switch Q & 3 {
	default:
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2132, 4)))
	if z != 0 {
		goto l
	}
	A = *I(p.Add(a, v(u(l0))+4))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 392, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = R
	S = *I(p.Add(a, v(u(A))+388))
	e = S
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = e
	U = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if U != 0 {
		goto m
	}
	c = 1705
b:
	Fn2571(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn2573(m, 523925, c, 122950)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	x = 0
	Fn863(m, l0, 80, 786691, x, x)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	y = x
f:
	m.G0 = b + 16
	return y
e:
	y = 2
	goto f
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9370446
	e = 1
	goto c
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9370444
	e = 1
	goto c
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9370444
	e = 2
	goto c
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = z
	T = *I(p.Add(a, v(u(l0))+2128))
	e = T
	goto c
m:
	j = 0
	if l0 == j {
		f = j
		goto g
	}
	V = *I(p.Add(a, u(l0)))
	if V != 0 {
		f = j
		goto g
	}
	W = *I(p.Add(a, v(u(l0))+36))
	f = W
g:
	C = 0
	g = 1
	k = C
	l = C
n:
	X = *I(p.Add(a, v(u(b))+8))
	if u(X) <= u(l) {
		goto o
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	h = i(*H(p.Add(a, base.MemoryEA(m, v(u(Y+k)), 0, 2))))
	Z = *I(p.Add(a, v(u(l0))+4))
	D = Fn495(m, Z, h)
	a = m.M
	if D != 0 {
		goto p
	}
	K = 0
q:
	if K == 0 {
		w = g
		goto d
	}
	ai = Fn502(m, l0, h, 131076)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		w = g
		goto d
	}
	if g == 0 {
		goto r
	}
	ak = i(*H(p.Add(a, v(u(l0))+914)))
	if ak == h {
		goto e
	}
	t = 1729
	al = Fn3788(m, l1, 10, 2)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		c = t
		goto b
	}
	an = Fn3774(m, l1, 2)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		c = t
		goto b
	}
	ap = Fn3774(m, l1, 2)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		c = t
		goto b
	}
r:
	ar = Fn3788(m, l1, base.I64_extend_i32_u(h), 2)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		w = 0
		goto d
	}
	c = 1736
	goto b
o:
	L = 1743
	at = Fn3775(m, l1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		c = L
		goto b
	}
	av = Fn3775(m, l1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		c = L
		goto b
	}
	y = 1
	goto f
d:
	g = w
	k = k + 2
	l = l + 1
	goto n
p:
	n = 0
	aa = *I(p.Add(a, v(u(l0))+12))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 116, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 40, 4)))
	E = D + ac&8
	o = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 20, 4)))
	if o < n {
		s = n
		goto h
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 24, 4)))
	if q < 0 {
		s = n
		goto h
	}
	if q != 0 {
		goto s
	}
	r = 1
t:
	if o == 0 {
		J = r
		goto u
	}
	F = 0
	ae = Fn934(m, l0, f, o)
	a = m.M
	if ae < F {
		goto v
	}
	G = r
w:
	J = G
u:
	af = *I(p.Add(a, v(u(l0))+12))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 116, 4)))
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 40, 1))))
	if ah&8 == 0 {
	}
	s = 1 & J
h:
	K = s
	goto q
s:
	ad = Fn934(m, l0, f, q)
	a = m.M
	r = base.B2i32(ad < 1)
	goto t
v:
	G = F
	goto w
a:
	return 0
}
func Fn1195(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, d, x, y, c, z, A, f, l, C, D, E, F, G, g, n i
	var H, J, K, o, q, r, s, L, e, h, N, t, O, P, j, Q i
	var R, S, k, T, b i
	w = m.G0
	d = w - 16
	m.G0 = d
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
	if x&3 == 0 {
		b = l1
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	c = m.T0[y].(func(*base.Module) i)(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0+A)), 0, 4)))
	if f != 0 {
		goto d
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if l == 0 {
		goto c
	}
	b = l
b:
	m.G0 = d + 16
	return b
e:
	Fn2571(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn2573(m, 526005, 261, 534618)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 13, 164, k, k)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	b = k
	goto b
c:
	if l2 != 0 {
		goto f
	}
	b = 0
	goto b
d:
	C = i(*B(p.Add(a, v(u(l1))+1)))
	if C&1 == 0 {
		goto g
	}
	D = Fn4149(m, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	g = D
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = g
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if n == 0 {
		o = g
		goto i
	}
	H = m.T0[n].(func(*base.Module, i) i)(m, d+12)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H == 0 {
		goto e
	}
	K = *I(p.Add(a, v(u(d))+12))
	o = K
i:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	r = 0
	if r < q {
		goto j
	}
	s = r
k:
	L = *I(p.Add(a, v(u(c))+12))
	e = L
	h = s
l:
	if h == 0 {
		goto m
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if N != o {
		goto n
	}
	b = e + 4
	goto b
a:
	return 0
g:
	F = Fn1024(m, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	g = F
	goto h
j:
	s = q
	goto k
m:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	if t != 0 {
		b = t
		goto b
	}
	goto c
n:
	e = e + 24
	h = h + -1
	goto l
f:
	Fn2571(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn2573(m, 526005, 286, 534618)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 13, 164, j, j)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	b = j
	goto b
}
func Fn2139(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, g, ah, F, G, H, j, e, r, s, J, ai, t, aj, ak, al i
	var K, L, am, an, ao, w, ap, aq, ar, N, as, at, O, au, x, av i
	var y, aw, b, P, ax, c, ay, az, aA, aB, f, aC, aD, aE, Q, aF i
	var R, aG, aH, aI, aJ, aK, aL, aM, aN, S, T, aO, aP, aQ, aR, h i
	var U, z, k, aS, l, V, W, n, X, Y, aT, Z, aU, aa, o, A i
	var d, ab, aV, ac, aW, C, ad, ae, af, D, E, aX, aY, ag, aZ i
	_ = ai
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = q + -1
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	if ah&4 == 0 {
		goto l
	}
	F = *I(p.Add(a, v(u(l1))+8))
	G = 0
	if G < F {
		goto m
	}
	H = G
n:
	j = 0
	e = j
	r = j
	s = j
	J = j
o:
	if H == e {
		goto p
	}
	ai = base.B2i32(g == e)
	if g == e {
		goto q
	}
	t = J
r:
	aj = *I(p.Add(a, u(l1)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj+r)), 0, 4)))
	al = Fn1357(m, ak)
	a = m.M
	if g == e {
		goto s
	}
	K = 0
t:
	e = e + 1
	r = r + 4
	s = (t^-1)&32 + s + K
	J = t
	goto o
u:
	x = 0
	if l4 != 0 {
		b = l4
		P = x
		goto e
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	y = Fn1416(m, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if y != 0 {
		b = y
		P = y
		goto e
	}
	return 0
f:
	Fn2571(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn2573(m, 526294, 151, 367465)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	O = 0
	Fn2574(m, 16, 103, O, O)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	return 0
d:
	if w < 3 {
		goto f
	}
	ap = *I(p.Add(a, v(u(l1))+4))
	if 1 <= ap {
		goto v
	}
	N = 0
w:
	if N != 0 {
		goto u
	}
	goto f
l:
	if q != 0 {
		goto x
	}
	w = 0
	goto d
m:
	H = F
	goto n
p:
	if q != 0 {
		goto y
	}
	L = 0
z:
	w = L
	goto d
q:
	t = -1
	goto r
s:
	K = al
	goto t
y:
	L = s
	goto z
x:
	am = *I(p.Add(a, u(l1)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am+g<<2)), 0, 4)))
	ao = Fn1357(m, an)
	a = m.M
	w = ao + g<<5
	goto d
v:
	aq = *I(p.Add(a, u(l1)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	N = ar & 1
	goto w
a:
	return 0
e:
	Fn1421(m, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	c = Fn1423(m, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if c == 0 {
		d = x
		goto b
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	aA = Fn1369(m, az, l1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		d = x
		goto b
	}
	f = 0
	aC = *I(p.Add(a, v(u(l0))+40))
	*I(p.Add(a, base.MemoryEA(m, v(u(aC)), 12, 4))) = 0
	aD = Fn1440(m, c, l2, l1, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		d = f
		goto b
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	aF = *I(p.Add(a, u(l0)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 144, 4)))
	if R == 0 {
		goto A
	}
	aG = m.T0[R].(func(*base.Module, i, i, i, i) i)(m, l0, Q, c, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		goto g
	}
	d = f
b:
	if b == 0 {
		goto h
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if ab == 0 {
		goto B
	}
	*I(p.Add(a, v(u(b))+36)) = ab + -1
C:
	Fn1420(m, P)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	return d
g:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	aL = Fn1440(m, aK, l3, l1, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		d = f
		goto b
	}
	aN = *I(p.Add(a, u(l0)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 144, 4)))
	if S == 0 {
		goto D
	}
	T = *I(p.Add(a, v(u(l0))+72))
	aO = m.T0[S].(func(*base.Module, i, i, i, i) i)(m, l0, T, T, b)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		d = f
		goto b
	}
D:
	aQ = Fn1485(m, c, 3)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		d = f
		goto b
	}
	h = *I(p.Add(a, v(u(l0))+40))
	if c == 0 {
		goto E
	}
	if h != 0 {
		goto F
	}
E:
	if c != 0 {
		goto G
	}
	U = base.B2i32(h != 0)
H:
	A = U
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4))) = base.B2i32(A == 0)
	d = 1
	goto b
A:
	aI = Fn1369(m, Q, c)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		d = f
		goto b
	}
	goto g
F:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if z != 0 {
		goto I
	}
	k = 1
J:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	if z != aS {
		o = k
		goto c
	}
	l = *I(p.Add(a, v(u(c))+4))
	V = *I(p.Add(a, v(u(h))+4))
	if V < l {
		o = k
		goto c
	}
	if z != 0 {
		goto K
	}
	W = -1
L:
	if l < V {
		goto j
	}
	n = l<<2 + -4
	X = l + 1
M:
	Y = X + -1
	if 1 <= Y {
		goto N
	}
	A = 0
	goto i
G:
	U = -1
	goto H
I:
	k = -1
	goto J
c:
	A = o
	goto i
K:
	W = 1
	goto L
j:
	o = W
	goto c
N:
	aT = *I(p.Add(a, u(c)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(aT+n)), 0, 4)))
	aU = *I(p.Add(a, u(h)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(aU+n)), 0, 4)))
	if u(aa) < u(Z) {
		o = k
		goto c
	}
	if u(aa) <= u(Z) {
		n = n + -4
		X = Y
		goto M
	}
	goto j
h:
	goto C
B:
	aV = *I(p.Add(a, v(u(b))+24))
	ac = aV + -1
	*I(p.Add(a, v(u(b))+24)) = ac
	aW = *I(p.Add(a, v(u(b))+20))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(aW+ac<<2)), 0, 4)))
	ad = *I(p.Add(a, v(u(b))+32))
	if u(ad) <= u(C) {
		goto k
	}
	ae = *I(p.Add(a, v(u(b))+12))
	af = C - ad
	*I(p.Add(a, v(u(b))+12)) = ae + af
	D = af
	E = (ae + -1) & 15
O:
	if D == 0 {
		goto k
	}
	if E != 0 {
		goto P
	}
	aX = *I(p.Add(a, v(u(b))+4))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 320, 4)))
	*I(p.Add(a, v(u(b))+4)) = aY
	ag = 15
Q:
	D = D + 1
	E = ag
	goto O
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = 0
	*I(p.Add(a, v(u(b))+32)) = C
	goto h
P:
	ag = E + -1
	goto Q
}
func Fn2739(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, c, g, k, l, n, o, q, r, s, t, w, e, x, d, h i
	var y, z, A, C, D, E, F, G, H, K, L, N, O, P, Q, f i
	var R, b i
	j = m.G0
	c = j - 64
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 68, 4)))
	if k == 0 {
		goto d
	}
	base.MemoryFill(m, c+16, i(0), i(40))
	l = Fn2814(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == l1 {
		b = 1
		goto b
	}
	o = *I(p.Add(a, u(l0)))
	q = Fn2740(m, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn3819(m, q, 293991)
	a = m.M
	if s != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn2573(m, 530709, 1382, 329595)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 6, 130, e, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	b = e
b:
	m.G0 = c + 64
	return b
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4))) = l1
	b = 1
	goto b
d:
	F = i(*B(p.Add(a, v(u(g))+16)))
	if F&128 == 0 {
		goto f
	}
	G = Fn2721(m, l0, 1, l1, 0)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		b = G
		goto b
	}
a:
	return 0
e:
	d = c + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(d))+8)) = c + 12
	*I(p.Add(a, v(u(d))+4)) = 2
	*I(p.Add(a, u(d))) = 293991
	h = 0
	y = Fn3825(m, c+16, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		b = h
		goto b
	}
	A = *I(p.Add(a, u(l0)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	D = Fn2910(m, A, C, c+16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D < 1 {
		b = h
		goto b
	}
	goto c
f:
	K = Fn2814(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == l1 {
		b = 1
		goto b
	}
	if l1 < 1 {
		goto g
	}
	N = *I(p.Add(a, u(l0)))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 16, 1))))
	if O&8 != 0 {
		goto c
	}
g:
	Fn2571(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn2573(m, 530709, 1410, 329595)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 6, 130, f, f)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	b = f
	goto b
}
func Fn2785(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, c, j, d, k, w, x, l, g, n, y, z, A, B, C, D i
	var E, F, G, H, e, J, K, o, L, f, h, N, O, q, P, b i
	var r, s i
	t = m.G0
	c = t - 16
	m.G0 = c
	j = -1
	if l0 == 0 {
		h = j
		goto c
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if d == 0 {
		h = j
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	if k == 0 {
		goto g
	}
	w = m.T0[k].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = w
e:
	if e != -2 {
		f = e
		goto f
	}
d:
	Fn2571(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn2573(m, 531193, 144, 38593)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	o = 0
	Fn2574(m, 6, 107, o, o)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	b = -2
b:
	m.G0 = c + 16
	r = -1
	if r < b {
		goto h
	}
	s = r
i:
	return s
c:
	Fn2571(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn2573(m, 531193, 146, 38593)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	q = 0
	Fn2574(m, 6, 122, q, q)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	b = h
	goto b
f:
	if 0 < f {
		b = f
		goto b
	}
	h = f
	goto c
g:
	l = *I(p.Add(a, v(u(d))+16))
	if l&16777216 != 0 {
		goto j
	}
	g = l & 983047
	switch g + -65537 {
	case 0, 2:
		goto d
	case 1:
		goto k
	default:
	}
	switch g + -6 {
	case 0:
		goto l
	case 1:
		goto d
	default:
	}
	B = Fn2787(m, l0, l1)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		e = B
		goto e
	}
a:
	return 0
l:
	G = Fn2789(m, g, l1, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = G
	goto e
j:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 68, 4)))
	if D == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l1
	*I(p.Add(a, v(u(c))+8)) = 0
	E = Fn2788(m, l0, c+8)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = E
	goto f
k:
	n = 1
	y = Fn2786(m, d, 251499)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		b = n
		goto b
	}
	Fn1095(m, l1, 5, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	b = n
	goto b
h:
	s = b
	goto i
}
func Fn2847(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, y, l, n, f, o, c, Q, q, g, z, R, A, b, T, U i
	var C, r, V, D, E, s, F, t, G, W, H, J, X, Y, K, Z i
	var aa, L, N, h, ab, j, w, ac, x, O, ad, d, P, ae, af, e i
	if l1 == 0 {
		goto d
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if k == 0 {
		e = k
		goto a
	}
	if k != 45 {
		l = l1
		n = 0
		goto e
	}
	y = 1
	l = l1 + y
	n = y
e:
	f = 0
	o = f
	c = f
f:
	if c == 536870912 {
		d = f
		goto b
	}
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l+c)), 0, 1))))
	if base.B2i32(u(Q+-48) < 10) == 0 {
		goto g
	}
	o = o + 4
	c = c + 1
	goto f
d:
	return 0
a:
	return e
b:
	P = 0
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if ae != 0 {
		e = P
		goto a
	}
	Fn1363(m, d)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	e = P
	goto a
g:
	if c == 0 {
		d = f
		goto b
	}
	q = n + c
	if l0 == 0 {
		e = q
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if g != 0 {
		goto h
	}
	z = Fn1365(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	if z == 0 {
		goto d
	}
	b = z
i:
	T = Fn2846(m, b, o)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	if T == 0 {
		d = b
		goto b
	}
	C = 0
	r = 9
	V = base.I32_div_u_s(c, r)
	D = V * r
	if D == c {
		goto j
	}
	E = D - c + r
k:
	s = l
	F = E
	t = c
	G = C
l:
	if t < 1 {
		goto m
	}
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	H = G*10 + W + -48
	J = F + 1
	if J == 9 {
		goto n
	}
	L = J
	N = H
o:
	s = s + 1
	F = L
	t = t + -1
	G = N
	goto l
h:
	A = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = A
	b = g
	goto i
c:
	return 0
j:
	E = C
	goto k
m:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if h < 1 {
		O = h
		goto p
	}
	ab = *I(p.Add(a, u(b)))
	j = h
	w = h<<2 + ab + -4
q:
	if 1 <= j {
		goto r
	}
	x = 0
s:
	*I(p.Add(a, v(u(b))+4)) = x
	O = x
p:
	if O != 0 {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
t:
	*I(p.Add(a, u(l0))) = b
	ad = *I(p.Add(a, v(u(b))+4))
	if ad == 0 {
		e = q
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = n
	return q
n:
	X = Fn1487(m, b, 1000000000)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	if X == 0 {
		d = b
		goto b
	}
	K = 0
	Z = Fn1485(m, b, H)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	if Z == 0 {
		d = b
		goto b
	}
	L = K
	N = K
	goto o
r:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if ac != 0 {
		x = j
		goto s
	}
	j = j + -1
	w = w + -4
	goto q
}
func Fn3234(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, b, f, A, B, C, n, D, E, F, G, o, H, J, K, L i
	var N, O, e, g, q, r, P, s, t, Q, R, S, w, x, T, h i
	var j, k, d, l, y, U, V, W, c i
	z = m.G0
	b = z - 16
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if A != 0 {
		goto i
	}
	if f != 0 {
		goto j
	}
	c = -2
b:
	m.G0 = b + 16
	return c
e:
	c = -1
	goto b
c:
	o = *I(p.Add(a, u(l1)))
	if o == 0 {
		goto f
	}
	H = *I(p.Add(a, v(u(l1))+56))
	if H != 0 {
		goto f
	}
	J = *I(p.Add(a, v(u(l0))+56))
	K = Fn4140(m, o)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn2985(m, J, K)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto e
	}
f:
	e = *I(p.Add(a, v(u(l0))+56))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e
	g = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(b))+8)) = g
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if g == 0 {
		goto d
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 100, 4)))
	if P == 0 {
		goto d
	}
	s = 0
	t = Fn3228(m, l0, s, b+8, s)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if t == 0 {
		goto d
	}
	R = *I(p.Add(a, v(u(b))+8))
	k = t
	d = R
	l = q
g:
	y = -2
	if d == 0 {
		c = y
		goto b
	}
	U = *I(p.Add(a, v(u(b))+8))
	if d != U {
		c = y
		goto b
	}
	V = Fn3001(m, d, k, l, l2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	c = V
	goto b
j:
	n = *I(p.Add(a, u(l0)))
	if n == 0 {
		goto c
	}
	D = Fn4140(m, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn2985(m, f, D)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto e
	}
	goto c
i:
	if f == 0 {
		goto c
	}
	B = Fn2968(m, l0, l1, l2)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		c = B
		goto b
	}
a:
	return 0
d:
	if e != 0 {
		goto k
	}
	j = 0
h:
	k = r
	d = j
	l = q
	goto g
l:
	*I(p.Add(a, v(u(b))+8)) = h
	k = r
	d = h
	l = x
	goto g
k:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 100, 4)))
	if S == 0 {
		j = e
		goto h
	}
	w = 0
	x = Fn3228(m, l1, w, b+12, w)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(b))+12))
	if x != 0 {
		goto l
	}
	j = h
	goto h
}
func Fn4332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, d, r, e, f, s, t, g, w, x, y, z, A, B, C, D i
	var E, F, G, H, h, J, j, k, l, K, b, L, N, n, O, P i
	var Q, c, R, o i
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	d = Fn4149(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	switch l1 + -1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	Fn2571(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn2573(m, 531684, 66, 305098)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 33, 110, c, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	o = c
e:
	return o
a:
	return 0
d:
	if d != 22 {
		goto f
	}
	j = 1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if k == 0 {
		b = j
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	if l == 0 {
		b = j
		goto b
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	b = base.B2i32(K == 0)
b:
	*I(p.Add(a, v(u(l0))+12)) = b
	return b
c:
	if d != 22 {
		goto g
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if e == 0 {
		goto h
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	if f != 0 {
		goto i
	}
h:
	Fn2571(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn2573(m, 531684, 32, 305098)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 33, 122, g, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return 0
g:
	Fn2571(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn2573(m, 531684, 45, 305098)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 33, 104, h, h)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return 0
i:
	*I(p.Add(a, v(u(l0))+12)) = l2
	if l2 == 0 {
		return 0
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	y = Fn4149(m, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 21 {
		o = l2
		goto e
	}
	A = *I(p.Add(a, v(u(l0))+20))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 20, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 20, 4)))
	Fn1146(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(l0))+20))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 20, 4))) = 0
	return l2
f:
	Fn2571(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn2573(m, 531684, 60, 305098)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	n = 0
	Fn2574(m, 33, 104, n, n)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return 0
}
func Fn7391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var n, x, c, f, e, y, g, z, o, A, C, D, q, l, h, k i
	var j, E, F, G, H, J, K, L, N, O, P, Q, R, r, S, T i
	var U, V, s, W, X, t, w, d, Y, Z i
	n = l2
	x = m.G0
	c = x - 16
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	y = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 10, 1))) = b(y)
	g = *I(p.Add(a, v(u(l0))+132))
	z = g << 3
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 14, 1))) = b(z)
	o = 5
	A = i(u(g) >> (uint(o) % 32))
	*B(p.Add(a, v(u(c))+13)) = b(A)
	C = i(u(g) >> 13)
	*B(p.Add(a, v(u(c))+12)) = b(C)
	D = i(u(g) >> 21)
	*B(p.Add(a, v(u(c))+11)) = b(D)
	if n == 255 {
		q = o
		goto d
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(n)
	q = 6
d:
	l = f + 242
	h = g
	k = l1
e:
	j = 0
	E = *I(p.Add(a, u(f)))
	F = Fn2614(m, e, E, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		d = j
		goto b
	}
	H = Fn2615(m, e, c+10, q)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H == 0 {
		d = j
		goto b
	}
	K = Fn2615(m, e, l3, l4)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		d = j
		goto b
	}
	if l5 == 0 {
		goto f
	}
	N = Fn2615(m, e, l5, l6)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		d = j
		goto b
	}
f:
	if l7 == 0 {
		goto g
	}
	P = Fn2615(m, e, l7, l8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		d = j
		goto b
	}
g:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	if u(R) <= u(h) {
		goto h
	}
	r = 0
	S = Fn2616(m, e, l, r)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		d = r
		goto b
	}
	if h == 0 {
		goto i
	}
	base.MemoryCopy(m, k, l, h)
i:
	U = *I(p.Add(a, v(u(f))+16))
	Fn3737(m, l, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	d = 1
b:
	m.G0 = c + 16
	return d
j:
	Y = i(*B(p.Add(a, v(u(c))+10)))
	Z = Y + 1
	*B(p.Add(a, v(u(c))+10)) = b(Z)
	h = w
	k = k + t
	goto e
a:
	return 0
h:
	s = 0
	W = Fn2616(m, e, k, s)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		d = s
		goto b
	}
	t = *I(p.Add(a, v(u(f))+16))
	w = h - t
	if w != 0 {
		goto j
	}
	goto c
	goto c
}
func Fn8238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var h, C, D, n, E, o, q, j, F, f, g, r, G, s, l, t i
	var d, e, w, H, x, J, y, z, K, L, c, A i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if h != l2 {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l9)), 96, 4)))
	if l0 != C {
		goto e
	}
	n = 43
f:
	*I(p.Add(a, u(l3))) = h + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(n)
g:
	A = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = A
	return A
b:
	if l0 != l5 {
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 4, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l6)), 11, 1))))
	if o < 0 {
		goto h
	}
	q = o
i:
	if q == 0 {
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 4)))
	if 159 < j-l7 {
		c = 0
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = F
	*I(p.Add(a, u(l8))) = j + 4
	goto g
e:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l9)), 100, 4)))
	if l0 != D {
		goto b
	}
	n = 45
	goto f
a:
	return c
c:
	f = -1
	g = l9
	r = 26
j:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if G != l0 {
		goto k
	}
	l = g
l:
	if l != 0 {
		goto m
	}
	t = l9 + 104
n:
	d = (t - l9) >> 2
	if 23 < d {
		c = f
		goto a
	}
	switch l1 + -8 {
	case 0, 2:
		goto o
	default:
	case 8:
		goto p
	}
d:
	y = *I(p.Add(a, u(l3)))
	z = 1
	*I(p.Add(a, u(l3))) = y + z
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[0]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))) = b(K)
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, u(l4))) = L + z
	c = 0
	goto a
h:
	q = E
	goto i
q:
	l = 0
	goto l
k:
	s = r + -1
	if s != 0 {
		g = g + 4
		r = s
		goto j
	}
	goto q
m:
	t = l
	goto n
o:
	if l1 <= d {
		c = f
		goto a
	}
	goto d
p:
	if d < 22 {
		goto d
	}
	e = *I(p.Add(a, u(l3)))
	if e == l2 {
		c = f
		goto a
	}
	if 2 < e-l2 {
		c = f
		goto a
	}
	w = -1
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+w)), 0, 1))))
	if H != 48 {
		c = w
		goto a
	}
	x = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = x
	*I(p.Add(a, u(l3))) = e + 1
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 9688016, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(J)
	return x
}
func Fn9462(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var x, O, g, y, z, h, P, j, A, C, k, Q, l, D, E, F i
	var n, R, G, c, a, b, S, o, s, T, H, J, K, t, w, q i
	var e, f, r, L, U, N i
	x = 0
	if l0&3 == x {
		goto d
	}
	if l2 == 0 {
		goto d
	}
	O = i(*B(p.Add(d, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if O != l1&255 {
		goto f
	}
	e = l0
	f = l2
b:
	r = e
	L = f
g:
	U = i(*B(p.Add(d, base.MemoryEA(m, v(u(r)), 0, 1))))
	if U != l1&255 {
		goto h
	}
	return r
c:
	return 0
a:
	if c == 0 {
		goto c
	}
	S = i(*B(p.Add(d, base.MemoryEA(m, v(u(a)), 0, 1))))
	if S == l1&255 {
		w = a
		q = b
		goto e
	}
	if u(b) < 4 {
		w = a
		q = b
		goto e
	}
	o = a
	s = b
i:
	T = *I(p.Add(d, base.MemoryEA(m, v(u(o)), 0, 4)))
	H = T ^ l1&255*16843009
	J = -2139062144
	if (16843008-H|H)&J != J {
		e = o
		f = s
		goto b
	}
	K = o + 4
	t = s + -4
	if 3 < u(t) {
		o = K
		s = t
		goto i
	}
	w = K
	q = t
e:
	if q == 0 {
		goto c
	}
	e = w
	f = q
	goto b
d:
	c = base.B2i32(l2 != x)
	a = l0
	b = l2
	goto a
f:
	g = l2 + -1
	y = 0
	z = base.B2i32(g != y)
	h = l0 + 1
	if h&3 == y {
		c = z
		a = h
		b = g
		goto a
	}
	if g == 0 {
		c = z
		a = h
		b = g
		goto a
	}
	P = i(*B(p.Add(d, base.MemoryEA(m, v(u(h)), 0, 1))))
	if P == l1&255 {
		e = h
		f = g
		goto b
	}
	j = l2 + -2
	A = 0
	C = base.B2i32(j != A)
	k = l0 + 2
	if k&3 == A {
		c = C
		a = k
		b = j
		goto a
	}
	if j == 0 {
		c = C
		a = k
		b = j
		goto a
	}
	Q = i(*B(p.Add(d, base.MemoryEA(m, v(u(k)), 0, 1))))
	if Q == l1&255 {
		e = k
		f = j
		goto b
	}
	l = l2 + -3
	D = 0
	E = base.B2i32(l != D)
	F = 3
	n = l0 + F
	if n&F == D {
		c = E
		a = n
		b = l
		goto a
	}
	if l == 0 {
		c = E
		a = n
		b = l
		goto a
	}
	R = i(*B(p.Add(d, base.MemoryEA(m, v(u(n)), 0, 1))))
	if R == l1&255 {
		e = n
		f = l
		goto b
	}
	G = l2 + -4
	c = base.B2i32(G != 0)
	a = l0 + 4
	b = G
	goto a
h:
	N = L + -1
	if N != 0 {
		r = r + 1
		L = N
		goto g
	}
	goto c
	goto c
}
func Fn10115(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, ab, C, ac, ad, D, ae, af, E, ag, ah, ai, c, aj, g, F i
	var w, G, ak, K, al, am, L, an, N, O, ao, ap, aq, d, ar, k i
	var P, x, Q, y, as, at, R, f, z, S, au, av, T, aw, V, ax i
	var W, ay, az, aA, e, aB, l, X, A, Y, t, r i
	var n, o, Z, aC, aa, q j
	s = 0
	if l2 != 7 {
		r = s
		goto b
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 560, 4)))
	D = m.T0[ad].(func(*base.Module, i, i, i) i)(m, C, l1, 7)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if D == 0 {
		goto d
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	E = Fn9693(m, 296, af, 9685386)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if E == 0 {
		r = s
		goto b
	}
	ah = *I(p.Add(a, v(u(l0))+116))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4)))
	c = Fn10571(m, E, D, ai)
	a = m.M
	aj = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(aj)
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(g)
	*B(p.Add(a, v(u(c))+104)) = b(g)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	F = 1
	*I(p.Add(a, v(u(c))+80)) = F
	*I(p.Add(a, u(c))) = 9758276
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 8))) = n
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 1))) = b(g)
	*I(p.Add(a, v(u(c))+284)) = -1
	*J(p.Add(a, v(u(c))+276)) = n
	*B(p.Add(a, v(u(c))+272)) = b(g)
	*I(p.Add(a, v(u(c))+268)) = g
	w = 15060140
	*I(p.Add(a, v(u(c))+264)) = w
	*J(p.Add(a, v(u(c))+256)) = n
	*B(p.Add(a, v(u(c))+252)) = b(g)
	*I(p.Add(a, v(u(c))+248)) = g
	*I(p.Add(a, v(u(c))+244)) = w
	*J(p.Add(a, v(u(c))+236)) = n
	*J(p.Add(a, v(u(c))+228)) = 12884901889
	*I(p.Add(a, v(u(c))+224)) = w
	*I(p.Add(a, v(u(c))+220)) = g
	*B(p.Add(a, v(u(c))+216)) = b(F)
	G = *I(p.Add(a, v(u(c))+116))
	*I(p.Add(a, v(u(c))+168)) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = n
	*H(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 2))) = h(g)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = n
	*I(p.Add(a, v(u(c))+172)) = G + 4
	t = c
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = 9733648
	r = t
b:
	return r
d:
	ak = *I(p.Add(a, v(u(l0))+116))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 560, 4)))
	L = m.T0[am].(func(*base.Module, i, i, i) i)(m, K, l1, 7)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if L == 0 {
		goto e
	}
	O = Fn9693(m, 296, N, 9685386)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if O == 0 {
		r = s
		goto b
	}
	ap = *I(p.Add(a, v(u(l0))+116))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	d = Fn10571(m, O, aq, L)
	a = m.M
	ar = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 98, 1))) = b(ar)
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 1))) = b(k)
	*B(p.Add(a, v(u(d))+104)) = b(k)
	*J(p.Add(a, v(u(d))+48)) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	P = 1
	*I(p.Add(a, v(u(d))+80)) = P
	*I(p.Add(a, u(d))) = 9758276
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 176, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 200, 8))) = o
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 288, 1))) = b(k)
	*I(p.Add(a, v(u(d))+284)) = -1
	*J(p.Add(a, v(u(d))+276)) = o
	*B(p.Add(a, v(u(d))+272)) = b(k)
	*I(p.Add(a, v(u(d))+268)) = k
	x = 15060140
	*I(p.Add(a, v(u(d))+264)) = x
	*J(p.Add(a, v(u(d))+256)) = o
	*B(p.Add(a, v(u(d))+252)) = b(k)
	*I(p.Add(a, v(u(d))+248)) = k
	*I(p.Add(a, v(u(d))+244)) = x
	*J(p.Add(a, v(u(d))+236)) = o
	*J(p.Add(a, v(u(d))+228)) = 12884901889
	*I(p.Add(a, v(u(d))+224)) = x
	*I(p.Add(a, v(u(d))+220)) = k
	*B(p.Add(a, v(u(d))+216)) = b(P)
	Q = *I(p.Add(a, v(u(d))+116))
	*I(p.Add(a, v(u(d))+168)) = Q
	*J(p.Add(a, base.MemoryEA(m, v(u(d+184)), 0, 8))) = o
	*H(p.Add(a, base.MemoryEA(m, v(u(d+192)), 0, 2))) = h(k)
	*J(p.Add(a, base.MemoryEA(m, v(u(d+208)), 0, 8))) = o
	*I(p.Add(a, v(u(d))+172)) = Q + 4
	t = d
	goto c
a:
	return 0
e:
	y = Fn9693(m, 168, N, 9685386)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if y == 0 {
		goto f
	}
	at = *I(p.Add(a, v(u(l0))+116))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	Z = 0
	f = Fn12990(m, y)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 144, 8))) = Z
	*J(p.Add(a, base.MemoryEA(m, v(u(f+152)), 0, 8))) = Z
	z = 1
	*I(p.Add(a, v(u(f))+136)) = z
	*B(p.Add(a, v(u(f))+132)) = b(z)
	*I(p.Add(a, v(u(f))+128)) = z
	S = 0
	*I(p.Add(a, v(u(f))+112)) = S
	*I(p.Add(a, v(u(f))+120)) = R
	au = 8
	*B(p.Add(a, v(u(f))+98)) = b(au)
	*I(p.Add(a, u(f))) = 9918340
	*B(p.Add(a, v(u(f))+104)) = b(S)
	*J(p.Add(a, v(u(f))+48)) = 4294967301
	*I(p.Add(a, v(u(f))+44)) = 15078284
	*I(p.Add(a, v(u(f))+116)) = f + 120
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 111, 1))))
	*B(p.Add(a, v(u(f))+111)) = b(av)
	aC = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	aa = aC * 21
	if base.I32_wrap_i64(j(v(aa)>>32)) != 0 {
		goto g
	}
	T = base.I32_wrap_i64(aa)
h:
	*I(p.Add(a, v(u(f))+80)) = T
	aw = 8
	*B(p.Add(a, v(u(f))+98)) = b(aw)
	V = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 160, 1))) = b(V)
	*B(p.Add(a, v(u(f))+104)) = b(V)
	*J(p.Add(a, v(u(f))+48)) = 4294967301
	*I(p.Add(a, v(u(f))+44)) = 15078284
	*I(p.Add(a, v(u(f))+80)) = 1
	*I(p.Add(a, u(f))) = 9734424
f:
	ax = *I(p.Add(a, v(u(l1))+12))
	W = Fn9693(m, 296, ax, 9685386)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if W == 0 {
		r = s
		goto b
	}
	az = *I(p.Add(a, v(u(l0))+116))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 4, 4)))
	e = Fn10571(m, W, y, aA)
	a = m.M
	aB = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 98, 1))) = b(aB)
	l = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 160, 1))) = b(l)
	*B(p.Add(a, v(u(e))+104)) = b(l)
	*J(p.Add(a, v(u(e))+48)) = 4294967301
	*I(p.Add(a, v(u(e))+44)) = 15078284
	X = 1
	*I(p.Add(a, v(u(e))+80)) = X
	*I(p.Add(a, u(e))) = 9758276
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 176, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 200, 8))) = q
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 288, 1))) = b(l)
	*I(p.Add(a, v(u(e))+284)) = -1
	*J(p.Add(a, v(u(e))+276)) = q
	*B(p.Add(a, v(u(e))+272)) = b(l)
	*I(p.Add(a, v(u(e))+268)) = l
	A = 15060140
	*I(p.Add(a, v(u(e))+264)) = A
	*J(p.Add(a, v(u(e))+256)) = q
	*B(p.Add(a, v(u(e))+252)) = b(l)
	*I(p.Add(a, v(u(e))+248)) = l
	*I(p.Add(a, v(u(e))+244)) = A
	*J(p.Add(a, v(u(e))+236)) = q
	*J(p.Add(a, v(u(e))+228)) = 12884901889
	*I(p.Add(a, v(u(e))+224)) = A
	*I(p.Add(a, v(u(e))+220)) = l
	*B(p.Add(a, v(u(e))+216)) = b(X)
	Y = *I(p.Add(a, v(u(e))+116))
	*I(p.Add(a, v(u(e))+168)) = Y
	*J(p.Add(a, base.MemoryEA(m, v(u(e+184)), 0, 8))) = q
	*H(p.Add(a, base.MemoryEA(m, v(u(e+192)), 0, 2))) = h(l)
	*J(p.Add(a, base.MemoryEA(m, v(u(e+208)), 0, 8))) = q
	*I(p.Add(a, v(u(e))+172)) = Y + 4
	t = e
	goto c
g:
	T = -1
	goto h
}
func Fn11017(m *base.Module, l0 int32) int64 {
	a := m.M
	var o, c, g, q, r, s, h, t, w, x, k, y, z, A, C, D i
	var E, d, F, G, H, J, l, K, L, N, O, P, e, Q, R, S i
	var n, T, U, f j
	o = m.G0
	c = o - 48
	m.G0 = c
	g = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))) = b(g)
	*B(p.Add(a, v(u(c))+20)) = b(g)
	*I(p.Add(a, v(u(c))+16)) = 0
	q = Fn11016(m, l0, c+16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		f = 0
		goto e
	}
	*I(p.Add(a, v(u(c))+12)) = 9780968
	*I(p.Add(a, v(u(c))+8)) = 5071
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	*I(p.Add(a, u(c))) = s
	h = 0
	n = Fn28919(m, c+16, c, h, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto f
	}
	J = *I(p.Add(a, v(u(c))+12))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4)))
	if l == 0 {
		f = n
		goto e
	}
	K = *I(p.Add(a, u(c)))
	m.T0[l].(func(*base.Module, i))(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto g
	}
	f = n
e:
	O = i(*B(p.Add(a, v(u(c))+40)))
	if O != 1 {
		goto b
	}
	P = i(*B(p.Add(a, v(u(c))+20)))
	if P&1 != 0 {
		goto b
	}
	e = *I(p.Add(a, v(u(c))+16))
	if e == 0 {
		goto b
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	m.T0[R].(func(*base.Module, i))(m, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
b:
	m.G0 = c + 48
	return f
a:
	C = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))))
	if D != 1 {
		goto d
	}
	E = i(*B(p.Add(a, v(u(c))+20)))
	if E&1 != 0 {
		goto d
	}
	d = *I(p.Add(a, v(u(c))+16))
	if d == 0 {
		goto d
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	m.T0[G].(func(*base.Module, i))(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
d:
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
c:
	return 0
f:
	w = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if k == 0 {
		goto h
	}
	y = *I(p.Add(a, u(c)))
	m.T0[k].(func(*base.Module, i))(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto i
	}
h:
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
	goto a
i:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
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
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11593(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ag, l, ah, D, ai, aj, ak, al, am, E, F, n, r, s, G, t i
	var H, J, an, K, c, e, ao, ap, L, N, g, O, P, Q, o, w i
	var R, S, T, x, U, V, f, aq, ar, as, at, au, av, aw, ax, W i
	var d, ay, X, az, aA, y, z, q, Y, A, aB, Z, aC, aa, ab, ac i
	var aD, aE, aF, aG, ad, ae, aH, af, h i
	var C j
	ag = m.G0
	l = ag - 16
	m.G0 = l
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 132, 4)))
	C = m.T0[aj].(func(*base.Module, i) j)(m, D)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	al = *I(p.Add(a, v(u(l0))+116))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(E)
	F = 1
	if E != 0 {
		h = F
		goto b
	}
	base.MemoryFill(m, l1, i(0), i(40))
	n = l1 + 4
	r = l1 + 8
	if 18446744073705899481 < v(C+-3652500) {
		goto h
	}
	s = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = s
i:
	f = 1
	aq = *I(p.Add(a, u(l1)))
	if 9999 < u(aq) {
		d = f
		goto a
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if 12 < u(ar) {
		d = f
		goto a
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if 31 < u(as) {
		d = f
		goto a
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if 59 < u(at) {
		d = f
		goto a
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if 59 < u(au) {
		d = f
		goto a
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	if 999999 < u(av) {
		d = f
		goto a
	}
	aw = *I(p.Add(a, v(u(l1))+12))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	if ax == 2 {
		goto j
	}
	W = 23
k:
	d = base.B2i32(u(W) < u(aw))
a:
	if d == 0 {
		goto l
	}
	ay = m.G1
	X = *I(p.Add(a, base.MemoryEA(m, v(u(ay+384)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 1756, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 52, 4)))
	y = 1441
	z = 0
	q = -40
m:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(q+i(k[1]))), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(q+i(k[2]))), 0, 4)))
	if y < A {
		goto d
	}
	if Y+A <= y {
		goto d
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 4, 4)))
	Z = 2
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB+(y-A)<<(uint(Z)%32)+z<<(uint(Z)%32))), 0, 4)))
	ab = aC
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 101434
	ac = 1
	Fn25222(m, X, ac, 1441, ab, l)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto c
	}
	aE = 1
	*B(p.Add(a, v(u(l0))+106)) = b(aE)
	h = ac
b:
	m.G0 = l + 16
	return h
c:
	return 0
h:
	G = 100
	t = base.I32_div_u_s(base.I32_wrap_i64(C)*G, i(36525))
	H = t + -1
	J = 2
	an = base.I32_div_u_s(H&65535, G)
	K = 3
	c = t
	e = base.I32_wrap_i64(base.I64_extend_i32_u(t)*4294966931+C) - i(u(H)>>(uint(J)%32)) + i(u(an*K+K)>>(uint(J)%32))
o:
	ao = base.I32_div_u_s(c, i(100))
	ap = base.I32_div_u_s(c, i(400))
	if c&3 != 0 {
		g = 365
		goto e
	}
	if ao*100 != c {
		g = 366
		goto e
	}
	if ap*400 == c {
		goto p
	}
	L = 365
q:
	if c != 0 {
		goto r
	}
	N = 365
s:
	g = N
e:
	if !(u(e) <= u(g)) {
		c = c + 1
		e = e - g
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 1
	O = 59
	P = base.B2i32(g == 366) & base.B2i32(u(O) < u(e))
	Q = e + -1
	if P != 0 {
		goto t
	}
	o = e
u:
	if u(o) < 32 {
		V = o
		goto v
	}
	w = 1
	R = o
	S = 31
w:
	T = w + 1
	*I(p.Add(a, u(n))) = T
	x = R - S
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+i(k[3]))), 0, 1))))
	if u(U) < u(x) {
		w = T
		R = x
		S = U
		goto w
	}
	V = x
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = V + P&base.B2i32(Q == O)
	goto i
p:
	L = 366
	goto q
r:
	N = L
	goto s
t:
	o = Q
	goto u
l:
	if l2&32 == 0 {
		goto x
	}
	aF = *I(p.Add(a, u(l1)))
	if aF == 0 {
		goto f
	}
	aG = *I(p.Add(a, u(n)))
	if aG == 0 {
		goto f
	}
	ad = *I(p.Add(a, u(r)))
	*B(p.Add(a, v(u(l0))+106)) = b(base.B2i32(ad == 0))
	if ad != 0 {
		goto g
	}
	h = F
	goto b
j:
	W = 838
	goto k
y:
	ab = 433701
	goto n
d:
	aa = q + 4
	if aa != 0 {
		z = Y + z
		q = aa
		goto m
	}
	goto y
g:
	af = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = af
	h = af
	goto b
x:
	aH = 0
	*B(p.Add(a, v(u(l0))+106)) = b(aH)
	goto g
f:
	ae = 1
	*B(p.Add(a, v(u(l0))+106)) = b(ae)
	h = ae
	goto b
}
func Fn12282(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, R, S, T, t, V, w, o, x, W, y, X, z, A, Y, C i
	var Z, aa, e, ab, ac, ad, ae, E, F, f, g, h, af, q, G, H i
	var K, ag, ah, ai, aj, L, k, ak, N, al, am, an, ao i
	var ap d
	var l, O, aq, P, n, r, ar, s, Q, as, at j
	_, _ = ag, an
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(base.B2i32(c == 0))
	if c == 0 {
		return 0
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	switch R {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	default:
	case 4:
		goto f
	}
a:
	return l2
c:
	al = *I(p.Add(a, v(u(l0))+4))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	an = Fn28815(m, 30, c, al, am, l2)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	goto a
f:
	if l2 == c {
		goto g
	}
	at = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = at
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4))) = ai
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 1))) = b(aj)
	L = 20
	k = L
h:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(c+k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2+k)), 0, 4))) = ak
	N = k + 4
	if N != 56 {
		k = N
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = l2 + L
g:
	return l2
e:
	l = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 1))))
	if ad != 1 {
		goto i
	}
	ae = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 1))) = b(ae)
	n = l
j:
	if base.B2i32(n == 0) == 0 {
		goto k
	}
	f = 1
l:
	*I(p.Add(a, v(u(l2))+4)) = 0
	g = *I(p.Add(a, v(u(l2))+8))
	if f < g {
		goto m
	}
	h = g
n:
	*I(p.Add(a, u(l2))) = h * 9
	if g == 0 {
		goto o
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	s = n
	q = h<<2 + af + -4
	G = h
p:
	Q = base.I64_div_u_s(s, j(1000000000))
	as = Q*3294967296 + s
	*U(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = u(as)
	H = G + -1
	if H != 0 {
		s = Q
		q = q + -4
		G = H
		goto p
	}
o:
	if g < f {
		goto q
	}
	K = 0
r:
	ag = Fn28811(m, l2, 30, K)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	return l2
d:
	ap = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	S = Fn52026(m, ap, l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	t = Fn28811(m, l2, 30, S)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if t&2 == 0 {
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 65
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = 99
	o = 4
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(w+o)), 0, 4))) = 999999999
	x = o + 4
	if x != 32 {
		o = x
		goto t
	}
	*I(p.Add(a, v(u(l2))+4)) = 0
s:
	if t == 4 {
		goto a
	}
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 1))))
	if W != 1 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	X = *I(p.Add(a, u(l2)))
	z = 8
	A = 9
	Y = base.I32_div_s(X+z, A)
	C = 2
	Z = *I(p.Add(a, v(u(l2))+4))
	aa = base.I32_div_s(Z+z, A)
	e = y
u:
	if u(y+Y<<(uint(C)%32)+aa<<(uint(C)%32)) <= u(e) {
		goto v
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if ab == 0 {
		e = e + 4
		goto u
	}
	goto a
b:
	return 0
v:
	ac = 0
	*B(p.Add(a, v(u(l2))+12)) = b(ac)
	return l2
i:
	O = 63
	aq = j(v(l) >> (uint(O) % 64))
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 1))) = b(aq)
	P = l >> (uint(O) % 64)
	n = l ^ P - P
	goto j
k:
	E = 0
	r = n
w:
	F = E + 1
	ar = base.I64_div_u_s(r, j(1000000000))
	if 999999999 < v(r) {
		E = F
		r = ar
		goto w
	}
	f = F
	goto l
m:
	h = f
	goto n
q:
	K = 2
	goto r
}
func Fn13295(m *base.Module, l0 int32) int64 {
	a := m.M
	var Q, c, e, d, w, g, R, x, S, l, n, y, z, T, A, U i
	var o, C, V, W, D, X, Y, q, r, f, E, s, Z, F, aa, G i
	var J, ab, K, t, L i
	var N, ac, O, P j
	Q = m.G0
	c = Q - 528
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if u(d) < 9 {
		goto a
	}
	if d < 9 {
		goto b
	}
	w = e + d
	g = e
f:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if R != 0 {
		goto g
	}
	x = g + 1
	if u(w+-8) <= u(x) {
		goto a
	}
	g = x
	goto f
c:
	m.G0 = c + 528
	return P
b:
	K = d
	t = e
	N = 0
h:
	ac = j(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	O = N<<8 | ac
	L = K + -1
	if L != 0 {
		K = L
		t = t + 1
		N = O
		goto h
	}
	P = O
	goto c
d:
	P = 0
	goto c
a:
	if d != 0 {
		goto b
	}
	goto d
g:
	S = 10104
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 2))) = h(S)
	l = 0
	n = e
i:
	y = c + 16 + l
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(z&15)), 9923932, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(y+3)), 0, 1))) = b(T)
	A = 2
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(z)>>4))), 9923932, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(y+A)), 0, 1))) = b(U)
	o = l + A
	C = n + 1
	if u(w) <= u(C) {
		goto j
	}
	if u(o) < 508 {
		l = o
		n = C
		goto i
	}
j:
	V = 39
	*H(p.Add(a, base.MemoryEA(m, v(u(c+16+o+2)), 0, 2))) = h(V)
	W = m.G1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(W+384)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 1756, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 52, 4)))
	q = 1292
	r = 0
	f = -40
k:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[1]))), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[2]))), 0, 4)))
	if q < s {
		goto e
	}
	if E+s <= q {
		goto e
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	F = 2
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z+(q-s)<<(uint(F)%32)+r<<(uint(F)%32))), 0, 4)))
	J = aa
l:
	*I(p.Add(a, u(c))) = 752177
	*I(p.Add(a, v(u(c))+4)) = c + 16
	Fn25222(m, D, 1, 1292, J, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto m
	}
	goto d
n:
	J = 433701
	goto l
e:
	G = f + 4
	if G != 0 {
		r = E + r
		f = G
		goto k
	}
	goto n
m:
	return 0
}
func Fn14660(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, B, c, C, l, n, d, o, D, q, r, s, t, b, E, F i
	var G, H, J, K, L, N, e, O, P, Q, w, R, S, T, x, f i
	var U, y, V, g, z, W, X, Y, h, Z i
	var aa j
	_, _ = A, J
	A = 0
	B = m.G0
	c = B - 32
	m.G0 = c
	C = *I(p.Add(a, base.MemoryEA(m, 0, 17821092, 4)))
	l = *I(p.Add(a, k[4]))
	n = base.I32_div_s(C-l, i(12))
	d = n + 1
	if 357913942 <= u(d) {
		goto b
	}
	o = 12
	D = *I(p.Add(a, base.MemoryEA(m, 0, 17821096, 4)))
	q = base.I32_div_s(D-l, o)
	r = q << 1
	if u(d) < u(r) {
		goto c
	}
	s = d
d:
	if u(q) < 178956970 {
		goto e
	}
	t = 357913941
f:
	b = Fn14963(m, c+o, t, n, 17821088)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	J = Fn9782(m, F, G, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto g
	}
	Q = *I(p.Add(a, v(u(b))+8))
	w = 12
	*I(p.Add(a, v(u(b))+8)) = Q + w
	R = *I(p.Add(a, v(u(b))+4))
	S = 0
	T = *I(p.Add(a, k[5]))
	x = *I(p.Add(a, k[4]))
	f = T - x
	U = base.I32_div_s(f, i(-12))
	y = R + U*w
	if f == S {
		goto h
	}
	base.MemoryCopy(m, y, x, f)
h:
	V = 0
	g = *I(p.Add(a, k[4]))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, k[4])) = y
	z = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, k[5])) = z
	W = *I(p.Add(a, k[6]))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, k[6])) = X
	*I(p.Add(a, v(u(b))+12)) = W
	*I(p.Add(a, u(b))) = g
	Y = *I(p.Add(a, v(u(b))+4))
	Fn14966(m, b, Y)
	a = m.M
	h = *I(p.Add(a, u(b)))
	if h == V {
		goto i
	}
	Z = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, h, Z-h)
	a = m.M
i:
	m.G0 = c + 32
	return z
b:
	Fn14965(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	L = i(m.ExcTag)
	aa = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn14966(m, b, N)
	a = m.M
	e = *I(p.Add(a, u(b)))
	if e == 0 {
		goto j
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	Fn9018(m, e, O-e)
	a = m.M
j:
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(aa)
		m.ExcPending = 1
	}
a:
	return 0
c:
	s = r
	goto d
e:
	t = s
	goto f
}
func Fn14810(m *base.Module) int32 {
	a := m.M
	var A, b, B, n, C, d, D, h, E, F, c, e, o, G, H, J i
	var K, f, L, j, k, N, O, g, P, q, r, s, l, t, w, x i
	var y, z i
	_ = G
	A = m.G0
	b = A - 32
	m.G0 = b
	B = m.G1
	n = B + 380
	C = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	h = *I(p.Add(a, v(u(d))+4))
	if u(D-h) < 16 {
		goto b
	}
	*I(p.Add(a, v(u(d))+4)) = h + 16
	c = h
c:
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = e
	*I(p.Add(a, v(u(c))+4)) = 104183
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = e
	o = b + 12
	*I(p.Add(a, v(u(b))+16)) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = e
	*I(p.Add(a, v(u(b))+24)) = 8485
	G = Fn26360(m, e, b+24, 1, 8, o)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = *I(p.Add(a, v(u(b))+20))
	K = *I(p.Add(a, u(n)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	j = *I(p.Add(a, v(u(f))+4))
	k = (J<<2 + 11) & -8
	if u(L-j) < u(k) {
		goto d
	}
	*I(p.Add(a, v(u(f))+4)) = j + k
	g = j
e:
	*I(p.Add(a, v(u(c))+8)) = g
	P = *I(p.Add(a, v(u(b))+20))
	*I(p.Add(a, u(c))) = P
	q = *I(p.Add(a, v(u(b))+12))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if r == 0 {
		z = g
		goto f
	}
	s = q
	l = g
	t = r
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = t
	w = l + 4
	x = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if y != 0 {
		s = x
		l = w
		t = y
		goto g
	}
	z = w
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = 0
	m.G0 = b + 32
	return c
b:
	E = Fn52150(m, d, 16)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		c = E
		goto c
	}
a:
	return 0
d:
	N = Fn52150(m, f, k)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = N
	goto e
}
func Fn15036(m *base.Module, l0 int32, l1 int32) {
	var L u
	a := m.M
	var w, g, k, x, N, O, c, P, Q, R, S, T, U, W, y, l i
	var n, o, z, A, q, X, Y, Z, r, aa, C, ab, ac, ad, e, s i
	var ae, af, ag, ah, D, d, ai, aj, ak, al, am, E, an, ao, ap, aq i
	var ar, F, as, at, au, av, aw i
	var ax, t, G, f, K j
	_, _, _, _, _, _ = P, S, ab, al, ao, ap
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if w == l1 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 536, 4)))
	x = 1
	N = i(*H(p.Add(a, base.MemoryEA(m, v(u(k+w<<(uint(x)%32))), 0, 2))))
	O = i(*H(p.Add(a, base.MemoryEA(m, v(u(k+l1<<(uint(x)%32))), 0, 2))))
	if (N^-1)&O != 0 {
		goto a
	}
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(k+l1<<3)), 112, 8)))
	c = g + 396
	P = Fn9546(m, c)
	a = m.M
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	if Q == 0 {
		goto f
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	*I(p.Add(a, v(u(c))+76)) = R + 1
g:
	S = Fn9522(m, g+420, c)
	a = m.M
	T = *I(p.Add(a, v(u(c))+72))
	if T != 0 {
		goto g
	}
	U = *I(p.Add(a, v(u(c))+76))
	*I(p.Add(a, v(u(c))+76)) = U + -1
f:
	W = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 1))) = b(W)
	y = *I(p.Add(a, v(u(l0))+28))
	l = y + 488
	n = *I(p.Add(a, v(u(l0))+16))
	o = *I(p.Add(a, v(u(l0))+12))
	if o == 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4))) = n
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = o
	z = *I(p.Add(a, v(u(l0))+20))
	A = y + 492
j:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if q == 0 {
		goto k
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 4)))
	if X != z {
		A = q + 12
		goto j
	}
l:
	if ax == 0 {
		goto b
	}
	r = *I(p.Add(a, v(u(l0))+28))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 524, 4)))
	C = aa + -1
	*I(p.Add(a, v(u(r))+524)) = C
	if C != 0 {
		goto b
	}
	ab = 528
	t = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, r, i(528), 8)))))
	ac = *I(p.Add(a, v(u(l0))+28))
	G = j(base.AtomicRmwCmpxchgU64(V(p.Add(a, base.AtomicEA(m, ac, i(528), 8))), base.Ui64(t), base.Ui64(t&-2305843009213693953)))
	if t == G {
		goto b
	}
	f = G
m:
	L++
	if L&16383 == 0 {
		base.SpinRelax()
	}
	ad = *I(p.Add(a, v(u(l0))+28))
	K = j(base.AtomicRmwCmpxchgU64(V(p.Add(a, base.AtomicEA(m, ad, i(528), 8))), base.Ui64(f), base.Ui64(f&-2305843009213693953)))
	if K != f {
		f = K
		goto m
	}
b:
	e = *I(p.Add(a, v(u(l0))+28))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 488, 4)))
	*I(p.Add(a, v(u(l0))+16)) = s
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	*I(p.Add(a, v(u(l0))+12)) = ae
	*I(p.Add(a, v(u(l0))+20)) = l1
	*I(p.Add(a, v(u(e))+488)) = l0 + 12
	af = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 496, 2))))
	ag = i(j(af) | j(i(1)<<(uint(l1)%32)))
	*H(p.Add(a, v(u(e))+496)) = h(ag)
	*I(p.Add(a, u(s))) = l0
	Fn14994(m, e)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto e
	}
	D = *I(p.Add(a, v(u(l0))+28))
	d = D + 396
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 1))))
	if ai != 1 {
		goto n
	}
	aj = 0
	*B(p.Add(a, v(u(d))+80)) = b(aj)
	ak = *I(p.Add(a, v(u(d))+76))
	if ak != 0 {
		goto c
	}
d:
	ap = Fn9550(m, d)
	a = m.M
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 33, 1))))
	if aq != 1 {
		goto a
	}
	ar = *I(p.Add(a, v(u(l0))+24))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 124, 4)))
	as = *I(p.Add(a, v(u(l0))+28))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 40, 4)))
	m.T0[au].(func(*base.Module, i, i))(m, F, as)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto e
	}
	aw = 0
	*B(p.Add(a, v(u(l0))+33)) = b(aw)
a:
	return
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = n
	goto i
k:
	Y = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 2))))
	Z = Y & base.I32_rotl(i(-2), z)
	*H(p.Add(a, v(u(l))+8)) = h(Z)
	goto l
e:
	return
c:
	ao = Fn9517(m, D+420)
	a = m.M
	goto d
n:
	al = Fn9546(m, d)
	a = m.M
	am = *I(p.Add(a, v(u(d))+72))
	E = am + -1
	*I(p.Add(a, v(u(d))+72)) = E
	if E != 0 {
		goto d
	}
	an = *I(p.Add(a, v(u(d))+76))
	if an == 0 {
		goto d
	}
	goto c
	goto c
}
func Fn15145(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var l, d, e, b, n, o, f, c, q, r, s, t, w, x, y, z i
	var g, A, B, C, h, D, E, F, G, k i
	var H j
	l = m.G0
	d = l - 1216
	m.G0 = d
	e = Fn12388(m, d+16)
	a = m.M
	base.MemoryFill(m, e, i(0), i(1200))
	b = Fn12388(m, e)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l2
	n = Fn9478(m, l2)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = l3
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 480, 4))) = n
	*I(p.Add(a, v(u(b))+16)) = l3
	o = Fn9478(m, l3)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 484, 4))) = o
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4260, 4)))
	c = Fn9646(m, d+4, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if l1&233258047 == 0 {
		goto c
	}
	r = Fn15645(m, f, l1, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	if r != l1 {
		g = 0
		goto e
	}
c:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 824, 4)))
	g = base.B2i32(z&l1 == l1)
e:
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < A {
		goto f
	}
	B = *I(p.Add(a, u(c)))
	C = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, B, C&2147483647)
	a = m.M
f:
	h = b + 452
	if g == 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = l1
b:
	F = Fn15146(m, l0, l1, b, l4, l5)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = F
h:
	m.G0 = d + 1216
	return k
a:
	return 0
d:
	t = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < w {
		goto i
	}
	x = *I(p.Add(a, u(c)))
	y = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, x, y&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
	goto a
g:
	D = Fn15060(m, l0, l1, l2, h, b+456, 0, l5)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		k = 1
		goto h
	}
	goto b
	goto b
}
func Fn15321(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ah, f, c, ai, aj, F, G, ak, al, H, J, k, l, e, K, L i
	var am, an, N, O, n, o, q, P, Q, ao, ap, R, T, r, g, s i
	var t, U, V, aq, ar, W, X, w, Y, h, d, as, x, y, Z, aa i
	var at, au, ab, ac, z, A, C, ad, ae, av, aw, af, ag, D, E, ax i
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN i
	var aO, aP, aQ, aR, aS, aT, aU, aV i
	var aW j
	_, _ = ax, aA
	ah = m.G0
	f = ah - 48
	m.G0 = f
	c = Fn15512(m, f+8, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 1))) = b(aj)
	F = c + 24
	G = l1 + -16
	ak = Fn15126(m, F, G)
	a = m.M
	if 0 <= base.I32_extend8_s(ak) {
		goto j
	}
	k = 255
c:
	if base.I32_extend8_s(k) < 0 {
		goto k
	}
	l = l0
l:
	e = l + 40
	if u(l1) <= u(e) {
		g = e
		goto d
	}
	K = c + 24
	L = l + 64
	am = Fn15126(m, K, L)
	a = m.M
	if 0 <= base.I32_extend8_s(am) {
		goto m
	}
	n = 255
e:
	if -1 < base.I32_extend8_s(n) {
		l = e
		goto l
	}
	g = e
d:
	if u(l1) <= u(g) {
		Y = l1
		goto n
	}
	s = l1
o:
	t = s + -40
	U = c + 24
	V = s + -16
	aq = Fn15126(m, U, V)
	a = m.M
	if 0 <= base.I32_extend8_s(aq) {
		goto p
	}
	w = 255
f:
	if base.I32_extend8_s(w) < 0 {
		s = t
		goto o
	}
	Y = t
n:
	h = Y
	d = g
q:
	if u(h) <= u(d) {
		goto r
	}
	Fn15315(m, d, h)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	x = d
s:
	y = x + 40
	Z = c + 24
	aa = x + 64
	at = Fn15126(m, Z, aa)
	a = m.M
	if 0 <= base.I32_extend8_s(at) {
		goto t
	}
	z = 255
g:
	if -1 < base.I32_extend8_s(z) {
		x = y
		goto s
	}
	A = h
u:
	C = A + -40
	ad = c + 24
	ae = A + -16
	av = Fn15126(m, ad, ae)
	a = m.M
	if 0 <= base.I32_extend8_s(av) {
		goto v
	}
	D = 255
h:
	if 0 <= base.I32_extend8_s(D) {
		h = C
		d = y
		goto q
	}
	A = C
	goto u
b:
	return 0
w:
	aM = i(*B(p.Add(a, v(u(c))+36)))
	*B(p.Add(a, base.MemoryEA(m, v(u(d+-4)), 0, 1))) = b(aM)
	aN = i(*S(p.Add(a, v(u(c))+35)))
	if -1 < aN {
		goto x
	}
	aO = *I(p.Add(a, v(u(c))+24))
	aP = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, aO, aP&2147483647)
	a = m.M
x:
	aQ = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < aQ {
		goto y
	}
	aR = *I(p.Add(a, v(u(c))+12))
	aS = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, aR, aS&2147483647)
	a = m.M
y:
	aT = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < aT {
		goto z
	}
	aU = *I(p.Add(a, u(c)))
	aV = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aU, aV&2147483647)
	a = m.M
z:
	m.G0 = f + 48
	return d
a:
	aC = i(m.ExcTag)
	aW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < aD {
		goto A
	}
	aE = *I(p.Add(a, v(u(c))+24))
	aF = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, aE, aF&2147483647)
	a = m.M
A:
	aG = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < aG {
		goto B
	}
	aH = *I(p.Add(a, v(u(c))+12))
	aI = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, aH, aI&2147483647)
	a = m.M
B:
	aJ = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < aJ {
		goto C
	}
	aK = *I(p.Add(a, u(c)))
	aL = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aK, aL&2147483647)
	a = m.M
C:
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(aW)
		m.ExcPending = 1
	}
	goto b
j:
	al = Fn15126(m, G, F)
	a = m.M
	if !(0 <= base.I32_extend8_s(al)) {
		k = 1
		goto c
	}
	H = i(*B(p.Add(a, v(u(c))+36)))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+-40)), 36, 1))))
	k = base.B2i32(u(J) < u(H)) - base.B2i32(u(H) < u(J))
	goto c
k:
	o = l0
D:
	q = o + 40
	P = c + 24
	Q = o + 64
	ao = Fn15126(m, P, Q)
	a = m.M
	if 0 <= base.I32_extend8_s(ao) {
		goto E
	}
	r = 255
i:
	if 0 <= base.I32_extend8_s(r) {
		o = q
		goto D
	}
	g = q
	goto d
m:
	an = Fn15126(m, L, K)
	a = m.M
	if !(0 <= base.I32_extend8_s(an)) {
		n = 1
		goto e
	}
	N = i(*B(p.Add(a, v(u(c))+36)))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 1))))
	n = base.B2i32(u(O) < u(N)) - base.B2i32(u(N) < u(O))
	goto e
E:
	ap = Fn15126(m, Q, P)
	a = m.M
	if !(0 <= base.I32_extend8_s(ap)) {
		r = 1
		goto i
	}
	R = i(*B(p.Add(a, v(u(c))+36)))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 36, 1))))
	r = base.B2i32(u(T) < u(R)) - base.B2i32(u(R) < u(T))
	goto i
p:
	ar = Fn15126(m, V, U)
	a = m.M
	if !(0 <= base.I32_extend8_s(ar)) {
		w = 1
		goto f
	}
	W = i(*B(p.Add(a, v(u(c))+36)))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 36, 1))))
	w = base.B2i32(u(X) < u(W)) - base.B2i32(u(W) < u(X))
	goto f
r:
	E = d + -40
	if l0 == E {
		goto F
	}
	ax = Fn15324(m, l0, E)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+-4)), 0, 1))))
	*B(p.Add(a, v(u(l0))+36)) = b(az)
F:
	aA = Fn15324(m, E, c)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto w
t:
	au = Fn15126(m, aa, Z)
	a = m.M
	if !(0 <= base.I32_extend8_s(au)) {
		z = 1
		goto g
	}
	ab = i(*B(p.Add(a, v(u(c))+36)))
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 36, 1))))
	z = base.B2i32(u(ac) < u(ab)) - base.B2i32(u(ab) < u(ac))
	goto g
v:
	aw = Fn15126(m, ae, ad)
	a = m.M
	if !(0 <= base.I32_extend8_s(aw)) {
		D = 1
		goto h
	}
	af = i(*B(p.Add(a, v(u(c))+36)))
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 36, 1))))
	D = base.B2i32(u(ag) < u(af)) - base.B2i32(u(af) < u(ag))
	goto h
}
func Fn15798(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f i
	b = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = b
	if c == b {
	} else {
		Fn9058(m, c)
		a = m.M
	}
	d = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < d {
	} else {
		e = *I(p.Add(a, u(l0)))
		f = *I(p.Add(a, v(u(l0))+8))
		Fn9018(m, e, f&2147483647)
		a = m.M
	}
	return
}
func Fn16702(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, s, t, w, x, y, z, A, g, C, c, D, h, e, E, F i
	var l, n, f, G, H, J, K, L, N, O, k, P, Q, R, S, o i
	var T, U, V, W, q, X, Y, Z, aa, d i
	var ab j
	r = m.G0
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	if s == 0 {
		goto d
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 1))))
	if t != 0 {
		goto d
	}
	w = Fn13831(m, l1, l0, l0+164)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	if w != 0 {
		goto e
	}
	y = 1
	*B(p.Add(a, v(u(l0))+168)) = b(y)
d:
	z = Fn16660(m, l0, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	if z != 0 {
		goto e
	}
	g = 0
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 76, 4)))
	if c == g {
		h = g
		goto g
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 476, 4)))
	*I(p.Add(a, v(u(c))+476)) = 0
	h = D
g:
	e = g
h:
	E = *I(p.Add(a, v(u(l0))+128))
	if u(E) <= u(e) {
		goto i
	}
	F = *I(p.Add(a, v(u(l0))+116))
	l = e << 2
	n = F + l
	f = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 103, 1))))
	if G != 0 {
		k = f
		goto f
	}
	H = *I(p.Add(a, u(f)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 44, 4)))
	K = m.T0[J].(func(*base.Module, i, i, i) i)(m, f, l1, n)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto j
	}
	d = 1
b:
	if c == 0 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 476, 4))) = h
k:
	return d
e:
	return 1
c:
	return 0
l:
	if X != 0 {
		d = q
		goto b
	}
	aa = 1
	*B(p.Add(a, v(u(l0))+103)) = b(aa)
	d = 0
	goto b
a:
	Z = i(m.ExcTag)
	ab = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = r
	if c == 0 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 476, 4))) = h
m:
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(ab)
		m.ExcPending = 1
	}
	goto c
i:
	T = *I(p.Add(a, u(l0)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 660, 4)))
	V = m.T0[U].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	q = 1
	if V != 0 {
		d = q
		goto b
	}
	X = Fn16661(m, l0, l1, l2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto l
f:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 544, 4)))
	R = m.T0[Q].(func(*base.Module, i, i) i)(m, k, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	o = 1
	if R == 0 {
		e = e + o
		goto h
	}
	d = o
	goto b
j:
	N = *I(p.Add(a, v(u(l0))+116))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N+l)), 0, 4)))
	k = O
	goto f
}
func Fn19090(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var x, b, d, l, n, e, y, z, o, f, g, A, B, q, C, D i
	var c, E, h, F, G, r, H, K, L, s, t, N, O, w, P, Q i
	var k i
	var R, S j
	x = m.G0
	b = x - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	l = 1
	n = l0 + d>>(uint(l)%32)
	e = *I(p.Add(a, u(l1)))
	if d&l == 0 {
		goto c
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y+e)), 0, 4)))
	o = z
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	g = *I(p.Add(a, u(l3)))
	A = m.T0[o].(func(*base.Module, i, i) i)(m, n, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		k = l0
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = d
	*I(p.Add(a, v(u(b))+24)) = e
	*I(p.Add(a, v(u(b))+20)) = f
	*I(p.Add(a, v(u(b))+16)) = g
	C = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 308, 4)))
	R = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, u(b))) = R
	S = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+8)) = S
	c = m.T0[D].(func(*base.Module, i, i, i, i, i) i)(m, q, b+8, l2, b, l4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
	k = 0
b:
	m.G0 = b + 32
	return k
c:
	o = e
	goto d
a:
	return 0
e:
	h = l0 + 164
	F = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if c == F {
		goto f
	}
	G = m.G1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(G+384)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 5884, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 16, 4)))
	if K == 3 {
		goto g
	}
	Fn24138(m, r, h, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
g:
	*I(p.Add(a, u(h))) = c
f:
	s = 1
	t = l0 + f>>(uint(s)%32)
	if f&s == 0 {
		w = g
		goto h
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N+g)), 0, 4)))
	w = O
h:
	P = m.T0[w].(func(*base.Module, i, i) i)(m, t, l4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	k = P
	goto b
}
func Fn19159(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, f, g, b, d, h, j, k, l, n, o, q, r, s, t, w i
	var x, y, z, e, A, C, D, E, F, G, H, J, K, L, N, O i
	var P, Q, R, S, T i
	_, _, _, _, _, _, _, _, _, _, _ = j, l, o, s, w, y, F, H, K, P, S
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c<<2)), 14770864, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 1))))
	if g != 0 {
		goto c
	}
	b = f
d:
	d = *I(p.Add(a, v(u(l0))+172))
	if d == 6 {
		goto e
	}
	if d != 1 {
		goto f
	}
e:
	if c != 7 {
		goto g
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if h == 0 {
		goto h
	}
	j = Fn28764(m, l2, 1476967, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn28764(m, l2, 1511624, 4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn28764(m, l2, 1017064, 8)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn19095(m, l0, l1, l2, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn28764(m, l2, 1475708, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
i:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if O == 0 {
		goto j
	}
	P = Fn28764(m, l2, 1555618, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn9478(m, b)
	a = m.M
	S = Fn28764(m, l2, b, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
j:
	return
c:
	b = 9359917
	goto d
b:
	Fn19095(m, l0, l1, l2, l3)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto i
g:
	K = Fn28764(m, l2, 1017064, 8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
f:
	e = *I(p.Add(a, v(u(l0))+164))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 220, 4)))
	m.T0[C].(func(*base.Module, i, i, i, i))(m, e, l1, l2, l3)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(l0))+184))
	if E != 7 {
		goto k
	}
	F = Fn28764(m, l2, 71404, 4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
k:
	H = Fn28764(m, l2, 1517922, 4)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
h:
	w = Fn28764(m, l2, 1511624, 4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn28764(m, l2, 1017064, 8)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		goto b
	}
a:
	return
}
func Fn19313(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, D, n, E, F, o, G, f, q, H, K, r, s, t, L, N i
	var O, P, Q, R, d, S, T, U, V, g, W, X, Y, Z, aa, w i
	var ab, h, e, x, y, z, ac, k, A, l, C i
	c = l0 + 20
a:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	switch D {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto b
	case 3:
		h = -1
		goto c
	default:
		goto a
	}
e:
	return 0
f:
	*I(p.Add(a, v(u(l0))+8)) = C
	goto a
g:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if e == 0 {
		goto h
	}
	x = e + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = x
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	z = 0
	*I(p.Add(a, u(e))) = z
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = ac - x
	if y == z {
		goto h
	}
	k = y
l:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	Fn9058(m, k)
	a = m.M
	if A != 0 {
		k = A
		goto l
	}
h:
	l = 0
	*I(p.Add(a, v(u(l0))+460)) = l
	*I(p.Add(a, v(u(l0))+72)) = l
	*J(p.Add(a, v(u(l0))+64)) = 0
	*I(p.Add(a, v(u(l0))+60)) = c
	C = l
	goto f
c:
	return h
j:
	w = Fn19310(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto d
	}
	if w == 0 {
		goto a
	}
	h = w
	goto c
i:
	C = 3
	goto f
m:
	aa = i(*B(p.Add(a, v(u(l0))+464)))
	if aa == 0 {
		goto g
	}
	goto i
b:
	X = Fn19312(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto d
	}
	if X != -1 {
		goto e
	}
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 464, 1))))
	if Z != 0 {
		goto i
	}
	goto g
k:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	o = m.T0[F].(func(*base.Module, i) i)(m, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto d
	}
	switch o + 1 {
	case 0:
	case 1:
		goto n
	default:
		h = o
		goto c
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 480, 4)))
	if 1 < u(P+-1) {
		goto m
	}
	*I(p.Add(a, v(u(l0))+8)) = 2
	Q = *I(p.Add(a, v(u(l0))+64))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 484, 4))) = Q
	R = *I(p.Add(a, v(u(l0))+476))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	S = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1690, 1))) = b(S)
	T = i(*B(p.Add(a, v(u(d))+1689)))
	U = T | 32
	*B(p.Add(a, v(u(d))+1689)) = b(U)
	V = *I(p.Add(a, u(d)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 356, 4)))
	if g == 0 {
		goto b
	}
	if g == 0 {
		goto b
	}
	W = *I(p.Add(a, v(u(d))+236))
	base.MemoryFill(m, W, i(255), g)
	goto b
n:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 476, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 52, 4)))
	if q == 0 {
		goto o
	}
	H = *I(p.Add(a, v(u(f))+36))
	K = *I(p.Add(a, v(u(f))+24))
	r = 3
	s = (H - K) >> (uint(r) % 32)
	t = q + i(u(s)>>(uint(r)%32))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	N = i(j(L) | j(i(1)<<(uint(s&7)%32)))
	*B(p.Add(a, u(t))) = b(N)
o:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 480, 4)))
	if O == 2 {
		goto a
	}
	goto e
d:
	return 0
}
func Fn19755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, d, G, K, L, r, N, O, c, P, s, Q, R, k, t, l i
	var w, x, S, y, T, f, z, U, V, W, A, n, X, Y, Z, C i
	var D, o, q i
	var e, aa, ab, E, g j
	F = m.G0
	d = F - 32
	m.G0 = d
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	L = *I(p.Add(a, v(u(l3))+24))
	if K-L == 2 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = G
	r = 0
	Fn52178(m, 1582, r, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	q = r
b:
	m.G0 = d + 32
	return q
d:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 192, O, 9685386)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if c == 0 {
		q = c
		goto b
	}
	s = d + 24
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = e
	Q = *I(p.Add(a, v(u(l3))+20))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	k = 2
	t = Q + R<<(uint(k)%32)
	l = *I(p.Add(a, v(u(l3))+24))
	w = 6
	x = 67108860
	S = *I(p.Add(a, base.MemoryEA(m, v(u(t+i(u(l)>>(uint(w)%32))&x)), 0, 4)))
	y = 255
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S+l&y<<(uint(k)%32))), 0, 4)))
	f = 1
	z = l + f
	U = *I(p.Add(a, base.MemoryEA(m, v(u(t+i(u(z)>>(uint(w)%32))&x)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U+z&y<<(uint(k)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aa
	W = 12
	ab = *J(p.Add(a, u(s)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+W)), 0, 8))) = ab
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	A = 15060140
	*I(p.Add(a, v(u(c))+44)) = A
	n = 0
	*B(p.Add(a, v(u(c))+40)) = b(n)
	*I(p.Add(a, v(u(c))+36)) = n
	*I(p.Add(a, v(u(c))+32)) = A
	*I(p.Add(a, v(u(c))+28)) = n
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	X = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(X)
	Y = 256
	*H(p.Add(a, v(u(c))+96)) = h(Y)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	*B(p.Add(a, v(u(c))+76)) = b(f)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(f)
	*J(p.Add(a, v(u(c))+56)) = e
	Z = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if Z&4096 != 0 {
		goto e
	}
	C = 3
f:
	*I(p.Add(a, v(u(c))+52)) = C
	E = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = E
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = g
	D = 1
	*I(p.Add(a, v(u(c))+136)) = D
	*B(p.Add(a, v(u(c))+132)) = b(D)
	*I(p.Add(a, v(u(c))+128)) = 2
	o = 0
	*I(p.Add(a, v(u(c))+112)) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 8))) = g
	*I(p.Add(a, v(u(c))+124)) = V
	*I(p.Add(a, v(u(c))+120)) = T
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 1))) = b(o)
	*I(p.Add(a, v(u(c))+180)) = o
	*I(p.Add(a, v(u(c))+176)) = 15060140
	*I(p.Add(a, u(c))) = 9817484
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = g
	q = c
	goto b
a:
	return 0
e:
	C = f
	goto f
}
func Fn20830(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, D, d, e, E, F, c, G, n, H, K, o, L, N, O, P i
	var Q, q, R, r, f, s, S, T, g, h, t, U, k, V, w, x i
	var y, z, A, W, C, X i
	var Y, Z j
	_ = P
	l = 0
	D = m.G0
	d = D - 48
	m.G0 = d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = E
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 988, 8))) = base.I64_rotl(Y, j(32))
	F = *I(p.Add(a, v(u(e))+76))
	c = Fn20689(m, d, l1, F, l, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if n == 0 {
		goto d
	}
	H = Fn10178(m, n, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if H != 0 {
		goto c
	}
d:
	o = *I(p.Add(a, v(u(e))+76))
	L = Fn26899(m, l1, o, 6)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L != 0 {
		goto c
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 132, 4)))
	R = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 164, 1))) = b(R)
	*I(p.Add(a, v(u(q))+160)) = 0
	r = l0 + 36
e:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if f == s {
		goto f
	}
	S = *I(p.Add(a, v(u(c))+16))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	g = f
	h = f * 40
g:
	t = base.I32_div_u_s(g, i(25))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(S+T<<2+t<<2)), 0, 4)))
	k = U + (h - t*1000)
	V = *I(p.Add(a, base.MemoryEA(m, v(u(k+16)), 0, 4)))
	w = 1
	x = i(u(V) >> (uint(w) % 32))
	*I(p.Add(a, base.MemoryEA(m, v(u(k+12)), 0, 4))) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 4))) = x
	y = g + w
	if s != y {
		g = y
		h = h + 40
		goto g
	}
f:
	z = *I(p.Add(a, u(c)))
	A = 0
	*I(p.Add(a, u(c))) = A
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	C = i(u(W) >> 1)
	*I(p.Add(a, v(u(c))+24)) = C
	*I(p.Add(a, v(u(c))+20)) = C
	if z == A {
		goto h
	}
	Fn20692(m, c, z)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
h:
	m.G0 = d + 48
	return r
a:
	return 0
c:
	r = 0
	goto e
b:
	O = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	P = Fn20728(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
	goto a
}
func Fn20832(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, c, d, D, E, F, G, H, K, n, b, L, o, N, O, P i
	var Q, R, q, e, f, r, S, T, g, h, s, U, k, V, t, w i
	var x, y, z, W, A, X, l i
	var B, Y j
	_ = Q
	C = m.G0
	c = C - 64
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = D
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 588, 4))) = E
	B = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = B
	*J(p.Add(a, u(c))) = B
	F = Fn25573(m, d, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		l = 0
		goto b
	}
	H = *I(p.Add(a, v(u(l1))+1024))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 76, 4)))
	n = 0
	b = Fn20689(m, c+8, l1, K, n, n)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+32))
	if o != 0 {
		goto c
	}
	e = l0 + 44
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if f == r {
		goto e
	}
	S = *I(p.Add(a, v(u(b))+16))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	g = f
	h = f * 40
f:
	s = base.I32_div_u_s(g, i(25))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(S+T<<2+s<<2)), 0, 4)))
	k = U + (h - s*1000)
	V = *I(p.Add(a, base.MemoryEA(m, v(u(k+16)), 0, 4)))
	t = 1
	w = i(u(V) >> (uint(t) % 32))
	*I(p.Add(a, base.MemoryEA(m, v(u(k+12)), 0, 4))) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 4))) = w
	x = g + t
	if r != x {
		g = x
		h = h + 40
		goto f
	}
e:
	y = *I(p.Add(a, u(b)))
	z = 0
	*I(p.Add(a, u(b))) = z
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	A = i(u(W) >> 1)
	*I(p.Add(a, v(u(b))+24)) = A
	*I(p.Add(a, v(u(b))+20)) = A
	if y == z {
		l = e
		goto b
	}
	Fn20692(m, b, y)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	l = e
b:
	m.G0 = c + 64
	return l
a:
	return 0
c:
	N = Fn10178(m, o, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto g
	}
	if N != 0 {
		goto h
	}
	q = l0 + 44
i:
	e = q
	goto d
g:
	P = i(m.ExcTag)
	Y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Q = Fn20728(m, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(Y)
		m.ExcPending = 1
	}
	goto a
h:
	q = 0
	goto i
}
func Fn20897(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, c, e, z, A, B, l, C, D, n, b, o, h, E, F, G i
	var q, H, K, k, L, N, O, f, P, Q, r, R, S, T, U, s i
	var V, g, W, X, Y, Z, aa, d i
	var t, w, x j
	y = m.G0
	c = y - 48
	m.G0 = c
	e = 1
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	A = Fn16390(m, z, 20000, c+47)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		d = e
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	if l == 0 {
		goto d
	}
	C = Fn10068(m, l, l1, l0+52)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		d = e
		goto b
	}
d:
	n = *I(p.Add(a, v(u(l1))+4))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8964, 4)))
	o = b + 52
e:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if h == 0 {
		goto f
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 220, 4)))
	if E != 4119 {
		o = h + 236
		goto e
	}
	F = *I(p.Add(a, v(u(n))+1024))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 1096, 4)))
	if G != 2 {
		goto g
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 640, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 648, 4))) = q
	H = *I(p.Add(a, v(u(b))+632))
	K = *I(p.Add(a, v(u(b))+636))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 652, 4))) = q + H + K
g:
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = k
	*I(p.Add(a, v(u(b))+44)) = k
	*I(p.Add(a, v(u(b))+52)) = k
	*I(p.Add(a, v(u(b))+56)) = 14814388
	*I(p.Add(a, v(u(b))+48)) = b + 52
	*I(p.Add(a, v(u(b))+60)) = b + 56
	Fn52153(m, b+4)
	a = m.M
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+636)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 628, 8))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 644, 4))) = 1
f:
	L = *I(p.Add(a, v(u(l0))+36))
	N = Fn20898(m, l1, l0+36)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(l1))+4))
	if N == 0 {
		goto h
	}
	Fn24163(m, f, l0+20, 1149, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	d = e
b:
	m.G0 = c + 48
	return d
a:
	return 0
h:
	if L != 0 {
		g = f
		goto c
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 1024, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 1108, 4)))
	if r == 0 {
		g = f
		goto c
	}
	R = *I(p.Add(a, v(u(l0))+44))
	S = *I(p.Add(a, v(u(l0))+48))
	T = Fn23435(m, r, R, S, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l1))+4))
	if T == 0 {
		g = s
		goto c
	}
	Fn24163(m, s, l0+20, 1149, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	d = e
	goto b
c:
	w = *J(p.Add(a, v(u(l0))+36))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = w
	x = *J(p.Add(a, v(u(l0))+44))
	*J(p.Add(a, v(u(c))+24)) = x
	W = *I(p.Add(a, v(u(l0))+52))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 1024, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 980, 4)))
	*J(p.Add(a, v(u(c))+8)) = x
	*J(p.Add(a, v(u(c))+16)) = w
	Z = Fn20720(m, g, c+16, c+8, Y, W)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	d = Z
	goto b
}
func Fn21476(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, q, r, s, t, e, w, g, x, y, z, c, l, A, B, C i
	var D, n, E, o, F, G, d, H, J, K, f, L, h, N, O, P i
	var b, Q, R, S, j i
	k = m.G0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if q != 0 {
		goto c
	}
	r = Fn21473(m, l0, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return r
c:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	g = *I(p.Add(a, v(u(e))+4))
	if u(w-g) < 8 {
		goto d
	}
	*I(p.Add(a, v(u(e))+4)) = g + 8
	c = g
e:
	l = 1
	if c == 0 {
		j = l
		goto b
	}
	A = *I(p.Add(a, v(u(l0))+4))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4)))
	C = *I(p.Add(a, u(l2)))
	D = *I(p.Add(a, v(u(l2))+4))
	n = Fn52155(m, B, C, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = n
	*I(p.Add(a, u(c))) = l1
	if n == 0 {
		j = l
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 32, 4)))
	d = m.T0[G].(func(*base.Module, i) i)(m, o)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = m.G1
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J+380)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	h = *I(p.Add(a, v(u(f))+4))
	if u(L-h) < 8 {
		goto f
	}
	*I(p.Add(a, v(u(f))+4)) = h + 8
	b = h
g:
	if b != 0 {
		goto h
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 116, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = 0
	return 1
a:
	return 0
d:
	x = Fn52150(m, e, 8)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		c = x
		goto e
	}
	m.ExcPending = 0
	m.G0 = k
	Fn8954(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return j
f:
	N = Fn52150(m, f, 8)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		b = N
		goto g
	}
	m.ExcPending = 0
	m.G0 = k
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
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = c
	R = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 116, 4)))
	*I(p.Add(a, v(u(d))+116)) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = b
	S = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 120, 4)))
	*I(p.Add(a, v(u(d))+120)) = S + 1
	j = 0
	goto b
}
func Fn21525(m *base.Module, l0 int32) {
	a := m.M
	var c, e, f, g i
	var d j
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = c
	*I(p.Add(a, v(u(l0))+28)) = c
	d = 0
	*J(p.Add(a, v(u(l0))+20)) = d
	e = 1
	*B(p.Add(a, v(u(l0))+4)) = b(e)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4))) = c
	*I(p.Add(a, v(u(l0))+52)) = c
	*J(p.Add(a, v(u(l0))+44)) = d
	f = 14814388
	*I(p.Add(a, v(u(l0))+32)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4))) = c
	*I(p.Add(a, v(u(l0))+56)) = f
	*J(p.Add(a, v(u(l0))+68)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4))) = c
	*B(p.Add(a, v(u(l0))+104)) = b(e)
	*I(p.Add(a, v(u(l0))+92)) = f
	*I(p.Add(a, v(u(l0))+36)) = l0 + 32
	*I(p.Add(a, v(u(l0))+60)) = l0 + 56
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+76)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+84)), 0, 8))) = d
	*I(p.Add(a, v(u(l0))+96)) = l0 + 92
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 292, 4))) = c
	*I(p.Add(a, v(u(l0))+116)) = l0 + 112
	*I(p.Add(a, v(u(l0))+112)) = f
	*J(p.Add(a, v(u(l0))+124)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+132)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+140)), 0, 8))) = d
	*I(p.Add(a, v(u(l0))+284)) = f
	*I(p.Add(a, v(u(l0))+288)) = l0 + 284
	*I(p.Add(a, v(u(l0))+240)) = c
	*I(p.Add(a, v(u(l0))+268)) = c
	*I(p.Add(a, v(u(l0))+280)) = c
	*J(p.Add(a, v(u(l0))+232)) = d
	*B(p.Add(a, v(u(l0))+216)) = b(e)
	*B(p.Add(a, v(u(l0))+200)) = b(e)
	*B(p.Add(a, v(u(l0))+184)) = b(e)
	*B(p.Add(a, v(u(l0))+168)) = b(e)
	*B(p.Add(a, v(u(l0))+152)) = b(e)
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 304, 1))) = b(c)
	*B(p.Add(a, v(u(l0))+298)) = b(c)
	g = 256
	*H(p.Add(a, v(u(l0))+296)) = h(g)
	*I(p.Add(a, v(u(l0))+300)) = c
	*I(p.Add(a, v(u(l0))+276)) = l0 + 272
	*I(p.Add(a, v(u(l0))+272)) = f
	return
}
func Fn22144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var C, c, d, e, D, E, k, F, G, h, l, n, o, q, f, j i
	var r, s, H, J, t, w, x, y, K, L, z, A, g i
	C = m.G0
	c = C - 48
	m.G0 = c
	d = l3 - l1
	e = Fn28307(m, l1, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if e != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = d
	Fn52178(m, 1037, 1024, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	g = 1
b:
	m.G0 = c + 48
	return g
c:
	k = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	F = Fn28781(m, k, e, d, c+44, c+43)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto d
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	if d == h {
		x = c + 36
		goto e
	}
	l = d - h
	n = 3
	if u(l) < u(n) {
		goto f
	}
	o = n
g:
	q = o
	f = c + 36
	j = e + h
h:
	r = 1
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(s&15)), 10108264, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f+r)), 0, 1))) = b(H)
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(s)>>4))), 10108264, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(J)
	t = f + 2
	w = q + -1
	if w != 0 {
		q = w
		f = t
		j = j + r
		goto h
	}
	x = t
e:
	y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(y)
	K = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	*I(p.Add(a, v(u(c))+16)) = K
	*I(p.Add(a, v(u(c))+20)) = c + 36
	Fn52178(m, 1300, y, c+16)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		g = 1
		goto b
	}
a:
	return 0
d:
	if l4 == 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 256, 4))) = d
	*I(p.Add(a, v(u(l0))+196)) = e
	*I(p.Add(a, v(u(l0))+124)) = l2
	z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 303, 1))) = b(z)
	g = z
	goto b
f:
	o = l
	goto g
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 252, 4))) = d
	*I(p.Add(a, v(u(l0))+192)) = e
	*I(p.Add(a, v(u(l0))+120)) = l2
	A = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 302, 1))) = b(A)
	g = A
	goto b
}
func Fn22487(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var J, f, g, d, e, K, L, N, O, h, P, q, Q, R, j, r i
	var b, s, S, t, T, U, V, W, X, Y, w, k, l, n, x, y i
	var z, A, C, o, D, Z, aa, ab, ac, E, F, G, c i
	J = m.G0
	f = J - 16
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4))) = 1
	if l2 != 0 {
		goto g
	}
	g = l3
h:
	if l1 == g {
		F = l1
		goto b
	}
	d = l1
i:
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = e
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 52, 4)))
	L = base.I32_div_s(d-K, i(24))
	N = Fn22659(m, L, l0, f+12)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto j
	}
	if N != 0 {
		c = e
		goto a
	}
	h = *I(p.Add(a, v(u(f))+12))
	if h == 0 {
		goto k
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if P == 2 {
		goto l
	}
k:
	if l2 == 0 {
		G = d
		goto c
	}
	c = e
a:
	m.G0 = f + 16
	return c
d:
	c = 1
	goto a
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = G
	goto d
b:
	if l2 != 0 {
		goto d
	}
	if F != l3 {
		c = 1
		goto a
	}
	G = l3
	goto c
g:
	g = l2
	goto h
m:
	F = g
	goto b
j:
	return 0
l:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 4)))
	if Q == 0 {
		goto n
	}
	R = *I(p.Add(a, base.MemoryEA(m, 0, 17901872, 4)))
	j = q
o:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 20, 4)))
	if r != R {
		j = r
		goto o
	}
	b = j
p:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if s&1 != 0 {
		c = e
		goto a
	}
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	if s&4|S&10 != 0 {
		c = e
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	T = *I(p.Add(a, v(u(b))+8))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	if U == 0 {
		goto e
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if V == 0 {
		goto e
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	if X != 0 {
		goto q
	}
e:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 14, 2))))
	k = 0
	if w == k {
		o = k
		goto f
	}
	l = t
	n = Y
	x = w
r:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if y != z {
		goto s
	}
	A = 1
	C = x + -1
	if C != 0 {
		l = l + A
		n = n + A
		x = C
		goto r
	}
	o = k
f:
	if o != 0 {
		c = e
		goto a
	}
q:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	if D != 0 {
		b = D
		goto p
	}
n:
	Z = *I(p.Add(a, u(l4)))
	aa = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 14, 2))))
	*I(p.Add(a, u(l4))) = Z + aa
	ab = *I(p.Add(a, u(l6)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	*I(p.Add(a, u(l6))) = ab * ac
	E = d + 24
	if E != g {
		d = E
		goto i
	}
	goto m
s:
	o = y - z
	goto f
}
func Fn22744(m *base.Module, l0 int32) int32 {
	a := m.M
	var R, t, d, e, S, l, w, c, T, U, x, V, W, q, X, f i
	var Y, Z, aa, ab, y, z, o, A, C, ac, ad, D, E, ae, r, F i
	var af, ag, ah, n, g, G, K, L, ai, s, N, aj i
	var O, P, Q j
	_ = af
	R = m.G0
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8964, 4)))
	if d != l0+8 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, v(u(t))+v(k[7]))) = e
	*I(p.Add(a, u(d))) = 0
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if S != 3 {
		goto a
	}
	l = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 76, 1))) = b(l)
	*H(p.Add(a, v(u(e))+68)) = h(l)
	O = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 608, 8))) = O
	*J(p.Add(a, base.MemoryEA(m, v(u(e+616)), 0, 8))) = O
	*I(p.Add(a, base.MemoryEA(m, v(u(e+624)), 0, 4))) = l
	*I(p.Add(a, v(u(e))+600)) = l
	*I(p.Add(a, v(u(e))+588)) = l
	*I(p.Add(a, v(u(e))+72)) = l
	w = *I(p.Add(a, u(l0)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8964, 4)))
	T = *I(p.Add(a, v(u(w))+1024))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 1096, 4)))
	if U != 2 {
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 640, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 648, 4))) = x
	V = *I(p.Add(a, v(u(c))+632))
	W = *I(p.Add(a, v(u(c))+636))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 652, 4))) = x + V + W
c:
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = q
	*I(p.Add(a, v(u(c))+44)) = q
	*I(p.Add(a, v(u(c))+52)) = q
	*I(p.Add(a, v(u(c))+56)) = 14814388
	*I(p.Add(a, v(u(c))+48)) = c + 52
	*I(p.Add(a, v(u(c))+60)) = c + 56
	Fn52153(m, c+4)
	a = m.M
	P = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+636)), 0, 8))) = P
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 628, 8))) = P
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 644, 4))) = 1
	X = *I(p.Add(a, u(l0)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 8964, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 608, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 72, 4)))
	if Z == 4 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 600, 4))) = Y
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0+600)), 0, 4)))
	*I(p.Add(a, v(u(f))+592)) = aa
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+604)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f+596)), 0, 1))) = b(ab)
	y = 0
	*B(p.Add(a, v(u(f))+597)) = b(y)
	z = f + 76
	o = y
e:
	A = z + o
	if o == 511 {
		goto f
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+84+o)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(C)
	if C != 0 {
		o = o + 1
		goto e
	}
g:
	ad = Fn9478(m, z)
	a = m.M
	*I(p.Add(a, v(u(f))+72)) = 3
	*I(p.Add(a, v(u(f))+588)) = ad
d:
	D = *I(p.Add(a, v(u(l0))+60))
	if D == 0 {
		goto a
	}
	E = *I(p.Add(a, u(l0)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8964, 4)))
	r = D
h:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 236, 4)))
	af = Fn25215(m, ae, E, r)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto i
	}
	if F != 0 {
		r = F
		goto h
	}
a:
	g = l0 + 12
	G = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if G == 0 {
		goto j
	}
	K = 0
	*I(p.Add(a, u(g))) = K
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4))) = K
	L = 18399584
	*I(p.Add(a, v(u(g))+8)) = L
	*I(p.Add(a, v(u(g))+4)) = L
	ai = *I(p.Add(a, v(u(g))+16))
	*I(p.Add(a, v(u(g))+12)) = ai
	s = G
k:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	Fn9058(m, s)
	a = m.M
	if N != 0 {
		s = N
		goto k
	}
j:
	return l0
i:
	m.ExcPending = 0
	m.G0 = R
	Fn8954(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 4)))
	if ah == 3 {
		goto a
	}
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 600, 4))) = n
	*I(p.Add(a, v(u(d))+588)) = n
	*B(p.Add(a, v(u(d))+76)) = b(n)
	*H(p.Add(a, v(u(d))+68)) = h(n)
	Q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 608, 8))) = Q
	*I(p.Add(a, v(u(d))+72)) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(d+616)), 0, 8))) = Q
	*I(p.Add(a, base.MemoryEA(m, v(u(d+624)), 0, 4))) = n
	goto a
f:
	ac = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(ac)
	goto g
l:
	return 0
}
func Fn22750(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, d, f, H, n, K, L, N, O, g, o, P, Q, R, S, T i
	var e, s, t, h, U, V, w, W, x, X, y, q, z, c, A, C i
	var D, Y, r, E, k, Z, F, aa, ab, ac i
	var l j
	_ = ab
	G = m.G0
	d = G - 16
	m.G0 = d
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	if f != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = 785330
	*I(p.Add(a, v(u(d))+4)) = 308417
	*I(p.Add(a, u(d))) = 4
	Fn52178(m, 1243, 0, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	m.G0 = d + 16
	return base.B2i32(f == 0)
d:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4)))
	if n == 0 {
		e = f
		goto b
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	N = m.T0[L].(func(*base.Module, i) i)(m, n)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+220))
	if N == 0 {
		e = g
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4)))
	if o == 0 {
		e = g
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 12, 4)))
	m.T0[Q].(func(*base.Module, i))(m, o)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 576, 1))) = b(S)
	T = *I(p.Add(a, v(u(l0))+220))
	e = T
b:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4)))
	if s == 0 {
		goto f
	}
	t = *I(p.Add(a, v(u(e))+24))
	h = t
g:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn13198(m, U)
	a = m.M
	V = *I(p.Add(a, u(h)))
	Fn13192(m, V)
	a = m.M
	w = h + 4
	if u(w) < u(t+s<<2) {
		h = w
		goto g
	}
f:
	if l1 == 0 {
		goto c
	}
	W = *I(p.Add(a, v(u(l0))+220))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 36, 4)))
	if x == 0 {
		goto c
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4)))
	y = x
	q = X + 4
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = 243
	z = y + -1
	if z != 0 {
		y = z
		q = q + 28
		goto h
	}
c:
	c = l0 + 116
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if A == 0 {
		goto i
	}
	C = 0
	*I(p.Add(a, u(c))) = C
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = C
	D = 18399584
	*I(p.Add(a, v(u(c))+8)) = D
	*I(p.Add(a, v(u(c))+4)) = D
	Y = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, v(u(c))+12)) = Y
	r = A
j:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	Fn9058(m, r)
	a = m.M
	if E != 0 {
		r = E
		goto j
	}
i:
	l = 0
	*J(p.Add(a, v(u(l0))+156)) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+164)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+172)), 0, 8))) = l
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+180)), 0, 4))) = k
	*I(p.Add(a, v(u(l0))+188)) = k
	*J(p.Add(a, v(u(l0))+80)) = l
	Z = *I(p.Add(a, v(u(l0))+220))
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 20, 4))) = 2
	F = *I(p.Add(a, v(u(l0))+76))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4500, 4)))
	ab = Fn16042(m, 17823484, F, aa, k, k)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		goto e
	}
a:
	return 0
}
func Fn23604(m *base.Module, l0 int32) int32 {
	a := m.M
	var B, b, C, D, E, F, c, e, r, s, t, h, G, w, H, K i
	var x, L, N, k, O, y, P, l, n, o, q, d i
	var f, z, g, A j
	B = m.G0
	b = B - 48
	m.G0 = b
	C = m.G1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+384)), 0, 4)))
	E = Fn16390(m, D, 20000, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E != 0 {
		d = -1
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	e = base.I32_wrap_i64(j(v(f)>>9)) & 1073741823
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = c + e
	if f&4398046511104 == 0 {
		goto e
	}
	d = e
a:
	m.G0 = b + 48
	return d
b:
	return 0
e:
	if 4 <= u(e) {
		goto f
	}
	l = c
	g = f
	n = e
	o = c
c:
	q = o - l
	if q == n {
		A = g
		goto g
	}
	A = base.I64_extend_i32_u(q&1073741823)<<9 | g&-4947802324481
g:
	*J(p.Add(a, v(u(l0))+16)) = A | 4398046511104
	d = q
	goto a
f:
	r = c + 4
	*I(p.Add(a, v(u(b))+40)) = r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if s == 0 {
		l = c
		g = f
		n = e
		o = r
		goto c
	}
	t = s
h:
	h = Fn23601(m, b+40, b+8)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if h != 0 {
		goto i
	}
	d = -1
	goto a
d:
	z = *J(p.Add(a, v(u(l0))+16))
	P = *I(p.Add(a, v(u(l0))+8))
	l = P
	g = z
	n = base.I32_wrap_i64(j(v(z)>>9)) & 1073741823
	o = k
	goto c
i:
	w = -1
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 4)))
	x = m.T0[K].(func(*base.Module, i) i)(m, h)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if x == -1 {
		d = w
		goto a
	}
	N = *I(p.Add(a, v(u(b))+40))
	k = N + x
	O = *I(p.Add(a, v(u(b))+44))
	if u(O) < u(k) {
		d = w
		goto a
	}
	*I(p.Add(a, v(u(b))+40)) = k
	y = t + -1
	if y != 0 {
		t = y
		goto h
	}
	goto d
	goto d
}
func Fn23757(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, c, g, n, t, d, w, x, y, z, A, o, C, D, E, F i
	var G, q, H, K, L, N, e, h, O, P, Q, R, S, T, U, V i
	var f, r, W, l i
	var X j
	s = m.G0
	c = s - 32
	m.G0 = c
	g = 1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 68, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 132, 4)))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 1029, 1))))
	if w != g {
		goto f
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4260, 4)))
	Fn15659(m, c+24, x, 938981, 20)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))))
	if z != 0 {
		goto d
	}
	*I(p.Add(a, v(u(c))+16)) = 938981
	Fn52178(m, 1227, 0, c+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = g
e:
	m.G0 = c + 32
	return l
d:
	E = 0
	F = i(*B(p.Add(a, base.MemoryEA(m, 0, 17818736, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6335, 1))) = b(F)
	G = i(*B(p.Add(a, k[8])))
	if G&2 == E {
		goto g
	}
	q = 1
	H = Fn27162(m, l1, d, q)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H == 0 {
		goto b
	}
	f = q
c:
	r = *I(p.Add(a, v(u(l1))+1024))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = d
	W = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 68, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 132, 4))) = d
	l = f
	goto e
f:
	o = 0
	C = Fn15133(m, l1, 3, d, o, -1, o)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		l = g
		goto e
	}
	goto d
a:
	return 0
b:
	Q = *I(p.Add(a, v(u(l1))+1024))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 1029, 1))))
	if R != 0 {
		f = 0
		goto c
	}
	S = *I(p.Add(a, v(u(l1))+1032))
	T = *I(p.Add(a, v(u(l1))+1036))
	U = Fn26993(m, l1, 1, S, T, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	f = base.B2i32(U != 0)
	goto c
g:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	N = *I(p.Add(a, v(u(l1))+1024))
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = e
	*I(p.Add(a, v(u(c))+24)) = 13976
	X = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+8)) = X
	h = 1
	O = Fn23748(m, l1, d, N+512, 366885, 11, h, e, e, e, c+8, e, L, h)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		f = h
		goto c
	}
	goto b
	goto b
}
func Fn24780(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var q, a, c, r, s, t, w, x, y, z, d, e, f, A, g, k i
	var l, n, o, C, D, E i
	var F, G j
	q = m.G0
	a = q - 832
	m.G0 = a
	base.MemoryFill(m, a+438, i(0), i(393))
	c = Fn11138(m, a+12, l1)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn50429(m, c, a+438)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	y = i(*S(p.Add(b, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < y {
		goto c
	}
	z = *I(p.Add(b, u(c)))
	Fn9058(m, z)
	b = m.M
c:
	base.MemoryFill(m, a+20, i(0), i(405))
	d = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 444, 1))))
	if u(d+-5) < 4 {
		goto d
	}
	if d != 15 {
		goto e
	}
d:
	e = i(*H(p.Add(b, v(u(a))+438)))
	f = i(*H(p.Add(b, v(u(a))+442)))
	k = e
	l = f
	n = e + f + 1
f:
	o = n & 65535
	if o == 0 {
		goto g
	}
	base.MemoryCopy(m, a+38, a+444, o)
g:
	*H(p.Add(b, v(u(a))+32)) = h(k)
	*H(p.Add(b, v(u(a))+36)) = h(l)
	*I(p.Add(b, v(u(a))+432)) = 90
	*I(p.Add(b, v(u(a))+428)) = 516979
	*I(p.Add(b, v(u(a))+28)) = 0
	*J(p.Add(b, v(u(a))+12)) = 4294967306
	C = i(*H(p.Add(b, v(u(a))+440)))
	*H(p.Add(b, v(u(a))+34)) = h(C)
	G = j(*U(p.Add(b, base.MemoryEA(m, v(u(l0)), 1500, 4))))
	D = Fn15017(m, l0+776, a+12, G)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.G0 = a + 832
	return D
b:
	t = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	w = i(*S(p.Add(b, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < w {
		goto h
	}
	x = *I(p.Add(b, u(c)))
	Fn9058(m, x)
	b = m.M
h:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
a:
	return 0
e:
	A = i(*H(p.Add(b, v(u(a))+442)))
	g = i(*H(p.Add(b, v(u(a))+438)))
	k = g
	l = A
	n = g
	goto f
}
func Fn25635(m *base.Module, l0 int32) int32 {
	a := m.M
	var D, f, E, d, g, w, F, x, G, H, y, K, l, L, N, O i
	var h, P, Q, q, R, r, n, S, T, c, e, V, W, X, Y, Z i
	var aa, ab i
	var s, ac, ad, ae, t, o, z, af, ag, A, C, ah j
	_, _, _, _ = H, P, Q, V
	D = m.G0
	f = D - 16
	m.G0 = f
	E = 1
	*B(p.Add(a, base.MemoryEA(m, 0, 17904665, 1))) = b(E)
c:
	d = 0
	g = 1
d:
	w = 17904668
	F = i(*B(p.Add(a, base.MemoryEA(m, 17904668, 0, 1))))
	if F&15 != 0 {
		goto e
	}
	x = 0
	G = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, w, i(4), 4))), base.Ui32(x), base.Ui32(i(10))))
	if G == x {
		goto f
	}
e:
	H = Fn9547(m, w, 0)
	a = m.M
f:
	y = *I(p.Add(a, k[9]))
	if y != 0 {
		goto g
	}
	if base.B2i32(d != 0)&base.B2i32(d != 27) != 0 {
		c = d
		e = g
		goto a
	}
	K = i(*B(p.Add(a, k[10])))
	if K&1 != 0 {
		c = d
		e = g
		goto a
	}
h:
	l = Fn9520(m, 17904696, 17904668, 0)
	a = m.M
	if base.B2i32(l != 0)&base.B2i32(l != 27) != 0 {
		c = l
		e = g
		goto a
	}
	L = 0
	N = i(*B(p.Add(a, k[10])))
	if N&1 == L {
		goto h
	}
	c = l
	e = g
a:
	V = Fn9550(m, 17904668)
	a = m.M
	W = i(*B(p.Add(a, k[10])))
	if W != 0 {
		goto i
	}
	if c == 218 {
		goto j
	}
	if c != 73 {
		d = c
		g = e
		goto d
	}
j:
	Fn24004(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	goto c
i:
	Y = 0
	*B(p.Add(a, k[11])) = b(Y)
	Z = *I(p.Add(a, k[12]))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 92, 4)))
	m.T0[aa].(func(*base.Module))(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	m.G0 = f + 16
	return 0
g:
	if g&1 == 0 {
		goto k
	}
	s = base.I64_extend_i32_u(y) * 1000000000
	O = m.G0
	h = O - 16
	m.G0 = h
	if s != -2 {
		goto l
	}
	P = 0
	ac = *J(p.Add(a, k[13]))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 8))) = ac
	ad = *J(p.Add(a, k[14]))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = ad
m:
	m.G0 = h + 16
k:
	q = 0
	if base.B2i32(d != q)&base.B2i32(d != 27) != 0 {
		c = d
		e = q
		goto a
	}
	R = i(*B(p.Add(a, k[10])))
	if R&1 != 0 {
		c = d
		e = q
		goto a
	}
n:
	r = 0
	n = Fn9520(m, 17904696, 17904668, f)
	a = m.M
	if base.B2i32(n != r)&base.B2i32(n != 27) != 0 {
		c = n
		e = r
		goto a
	}
	S = 0
	T = i(*B(p.Add(a, k[10])))
	if T&1 == S {
		goto n
	}
	c = n
	e = r
	goto a
l:
	Q = Fn9092(m, 0, h)
	a = m.M
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	t = 10000000
	o = 100
	z = base.I64_div_u_s(s, o)
	af = j(*I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4))))
	ag = base.I64_div_u_s(af, o)
	A = ae*t + z + ag
	C = base.I64_div_u_s(A, t)
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = C
	ah = (A-C*t)*o + (s - z*o)
	*U(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = u(ah)
	goto m
b:
	return 0
}
func Fn25856(m *base.Module, l0 int64, l1 int32) int64 {
	a := m.M
	var R, S, q, T, k, r, s, l, t, w, U, x, y, V, d, z i
	var A, B i
	var e, f, W, C, D, g, E, F, G, H, K, n, b, L, X, h j
	var Y, N, O, P, c, o, Q j
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 304, 4)))
	S = *I(p.Add(a, v(u(l1))+20))
	q = *I(p.Add(a, v(u(l1))+288))
	T = *I(p.Add(a, v(u(l1))+4))
	e = 0
	f = l0
b:
	k = T + base.I32_wrap_i64(base.I64_ctz(f))<<6
	W = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 8)))
	C = W & (e ^ -1)
	if C == 0 {
		n = e
		goto c
	}
	D = e
	g = C
d:
	E = base.I64_ctz(g)
	F = *J(p.Add(a, base.MemoryEA(m, v(u(q+base.I32_wrap_i64(E)*48)), 40, 8)))
	if F&l0 == F {
		goto e
	}
	G = 0
f:
	H = G | D
	K = (g + -1) & g
	if base.B2i32(K == 0) == 0 {
		D = H
		g = K
		goto d
	}
	n = H
c:
	r = *I(p.Add(a, u(k)))
	s = *I(p.Add(a, v(u(k))+4))
	if r == s {
		o = n
		goto g
	}
	b = n
	l = r
h:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	w = S + t<<4
	L = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	if L&l0 != L {
		c = b
		goto a
	}
	X = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	h = X & (l0 ^ -1)
	if base.I64_popcnt(h) != 1 {
		c = b
		goto a
	}
	if h&b != 0 {
		c = b
		goto a
	}
	U = base.I32_div_s(t, i(2))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(R+U*56)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 152, 4)))
	if y == 0 {
		goto i
	}
	V = *I(p.Add(a, v(u(x))+148))
	d = V
	z = y << 4
j:
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	if Y&l0 == 0 {
		goto k
	}
	N = *J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8)))
	if N&l0 != N {
		c = b
		goto a
	}
k:
	A = z + -16
	if A != 0 {
		d = d + 16
		z = A
		goto j
	}
i:
	O = *J(p.Add(a, base.MemoryEA(m, v(u(q+base.I32_wrap_i64(base.I64_ctz(h))*48)), 40, 8)))
	if O&l0 == O {
		goto l
	}
	P = 0
m:
	c = P | b
a:
	B = l + 4
	if B != s {
		b = c
		l = B
		goto h
	}
	o = c
g:
	Q = (f + -1) & f
	if base.B2i32(Q == 0) == 0 {
		e = o
		f = Q
		goto b
	}
	return o
e:
	G = j(1) << (uint(E) % 64)
	goto f
l:
	P = h
	goto m
}
func Fn26047(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var w, g, x, f, h, k, l, y, z i
	var A, B, c, e, n, C, o, q, E, F, r, s, G, b, t, H d
	var K d
	var L, N, O, P j
	w = m.G0
	g = w - 16
	m.G0 = g
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if f&-5 != 0 {
		goto b
	}
	A = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	B = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	if base.F64_lt(A, B) == 0 {
		goto b
	}
	L = *J(p.Add(a, u(l3)))
	N = *J(p.Add(a, u(l2)))
	*J(p.Add(a, u(l3))) = N
	*J(p.Add(a, u(l2))) = L
	h = 8
	k = l3 + h
	O = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	l = l2 + h
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, u(k))) = P
	*J(p.Add(a, u(l))) = O
b:
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	switch f {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	default:
	}
	if f != 101 {
		b = d(0)
		goto a
	}
d:
	G = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 8)))
	b = base.F64_mul(base.F64_mul(e, c), G)
a:
	*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = b
	t = d(0.1)
	H = *D(p.Add(a, u(l2)))
	K = *D(p.Add(a, u(l3)))
	*D(p.Add(a, u(l0))) = base.F64_add(base.F64_add(base.F64_mul(b, d(0.07)), base.F64_add(base.F64_mul(e, t), base.F64_mul(c, t))), base.F64_add(H, K))
	m.G0 = g + 16
	return
f:
	F = Fn18673(m, l1, c, l4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	r = base.F64_sub(d(1), F)
	if base.F64_lt(r, d(0.1)) != 0 {
		goto h
	}
	s = r
i:
	b = base.F64_mul(e, s)
	goto a
g:
	E = Fn18673(m, l1, c, l4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	b = base.F64_mul(e, E)
	goto a
e:
	n = d(1)
	C = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 8)))
	o = base.F64_mul(c, C)
	if base.F64_lt(o, n) != 0 {
		goto j
	}
	q = o
k:
	b = base.F64_mul(e, q)
	goto a
j:
	q = n
	goto k
c:
	return
h:
	s = d(0.1)
	goto i
}
func Fn26463(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, c, C, d, D, E, F, G, H, K, h, f, l, L, N, O i
	var P, n, Q, R, o, S, T, U, W, X, Y, Z, aa, ab, ac, q i
	var r, e, ad, ae, s, g, t, af, ag, ah, ai, aj, w, ak, al, am i
	var an, x, ao, ap, y, aq i
	var ar, z, as, at, au, av, aw, ax j
	_, _, _, _, _, _, _, _, _, _ = L, P, Q, R, X, af, ai, ak, al, as
	A = m.G0
	c = A - 48
	m.G0 = c
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 2336, 8)))
	z = 1
	*J(p.Add(a, v(u(l0))+2336)) = ar + z
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6208, 4)))
	as = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, C&63*1680, i(17711240), 8))), base.Ui64(z)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	if d == 0 {
		goto e
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto f
	}
e:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 556, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = H
	Fn52178(m, 1421, 0, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	return
f:
	*I(p.Add(a, v(u(l0))+v(k[15]))) = l1 + 4
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))) = b(h)
	*I(p.Add(a, v(u(c))+36)) = h
	*I(p.Add(a, v(u(c))+32)) = 15060140
	*J(p.Add(a, v(u(c))+24)) = 0
	f = c + 12
	l = l0 + 3128
	L = Fn9546(m, l)
	a = m.M
	N = *I(p.Add(a, v(u(l0))+1024))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = N
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 560, 4)))
	*I(p.Add(a, v(u(l0))+1024)) = O
	P = Fn9550(m, l)
	a = m.M
	at = *J(p.Add(a, v(u(l0))+1032))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 8))) = at
	au = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 564, 8)))
	n = l0 + 3156
	Q = Fn9546(m, n)
	a = m.M
	*J(p.Add(a, v(u(l0))+1032)) = au
	R = Fn9550(m, n)
	a = m.M
	o = 1060
	S = base.AtomicLoad32_8u(m, l0, o)
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 1))) = b(S)
	T = 1
	base.AtomicStore32_8(m, l0, o, T)
	U = *I(p.Add(a, u(d)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4)))
	X = m.T0[W].(func(*base.Module, i, i) i)(m, d, l2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	Z = *I(p.Add(a, u(d)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	ab = m.T0[aa].(func(*base.Module, i) i)(m, d)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	if ab != 0 {
		goto d
	}
	q = *I(p.Add(a, v(u(l1))+36))
	if q == 0 {
		goto d
	}
	r = *I(p.Add(a, v(u(l1))+24))
	e = r
g:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn13198(m, ad)
	a = m.M
	ae = *I(p.Add(a, u(e)))
	Fn13192(m, ae)
	a = m.M
	s = e + 4
	if u(s) < u(r+q<<2) {
		e = s
		goto g
	}
d:
	g = c + 12
	t = l0 + 3128
	af = Fn9546(m, t)
	a = m.M
	ag = *I(p.Add(a, v(u(l0))+1024))
	*I(p.Add(a, v(u(l1))+560)) = ag
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, v(u(l0))+1024)) = ah
	ai = Fn9550(m, t)
	a = m.M
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 1))))
	base.AtomicStore32_8(m, l0, i(1060), aj)
	av = *J(p.Add(a, v(u(l0))+1032))
	*J(p.Add(a, v(u(l1))+564)) = av
	aw = *J(p.Add(a, v(u(g))+4))
	w = l0 + 3156
	ak = Fn9546(m, w)
	a = m.M
	*J(p.Add(a, v(u(l0))+1032)) = aw
	al = Fn9550(m, w)
	a = m.M
	*I(p.Add(a, v(u(l0))+v(k[15]))) = l0 + 4
	ap = i(*B(p.Add(a, v(u(c))+40)))
	if ap != 1 {
		goto b
	}
	y = 0
	*I(p.Add(a, v(u(c))+36)) = y
	*B(p.Add(a, v(u(c))+40)) = b(y)
	aq = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, aq)
	a = m.M
	goto b
a:
	return
c:
	am = i(m.ExcTag)
	ax = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))))
	if an != 1 {
		goto h
	}
	x = 0
	*I(p.Add(a, v(u(c))+36)) = x
	*B(p.Add(a, v(u(c))+40)) = b(x)
	ao = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, ao)
	a = m.M
h:
	{
		m.ExcTag = u(am)
		m.ExcVals[0] = v(ax)
		m.ExcPending = 1
	}
	goto a
}
func Fn27421(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, g, C, c, D, E, F, G, H, e, n, o, q, h, r, J i
	var d, s, K, f, L, N, j, t, O, P, Q, R, S, T, U, w i
	var V, W, X, k, x, Y, Z, y, l, aa, z i
	Fn22037(m, l0, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 300, 4)))
	if g == 0 {
		goto d
	}
	if l1 == 0 {
		goto e
	}
	Fn26708(m, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+300))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 492, 4)))
	if -1 < D {
		goto f
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 496, 4)))
	Fn9058(m, E)
	a = m.M
f:
	F = *I(p.Add(a, v(u(c))+468))
	if -1 < F {
		goto g
	}
	G = *I(p.Add(a, v(u(c))+472))
	Fn9058(m, G)
	a = m.M
g:
	H = *I(p.Add(a, v(u(c))+408))
	if H == 0 {
		goto h
	}
	*I(p.Add(a, v(u(c))+408)) = 0
h:
	e = c + 272
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if n == 0 {
		goto i
	}
	o = 0
	q = n
	h = o
	r = o
j:
	J = *I(p.Add(a, v(u(e))+4))
	d = J + h
	s = d + 16
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if K != 1 {
		j = q
		goto k
	}
	f = 0
	*B(p.Add(a, u(s))) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4))) = f
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn9058(m, L)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4))) = f
	*I(p.Add(a, u(d))) = f
	N = *I(p.Add(a, v(u(e))+8))
	j = N
k:
	t = r + 1
	if u(t) < u(j) {
		q = j
		h = h + 36
		r = t
		goto j
	}
	*I(p.Add(a, v(u(e))+8)) = 0
i:
	P = *I(p.Add(a, v(u(c))+52))
	if -1 < P {
		goto l
	}
	Q = *I(p.Add(a, v(u(c))+56))
	Fn9058(m, Q)
	a = m.M
l:
	R = *I(p.Add(a, v(u(c))+32))
	if -1 < R {
		goto m
	}
	S = *I(p.Add(a, v(u(c))+36))
	Fn9058(m, S)
	a = m.M
m:
	*I(p.Add(a, v(u(l0))+300)) = 0
c:
	T = *I(p.Add(a, v(u(l0))+132))
	Fn27422(m, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 508, 4)))
	if w == 0 {
		goto n
	}
	*I(p.Add(a, v(u(l0))+508)) = 0
	V = *I(p.Add(a, v(u(l0))+36))
	*I(p.Add(a, v(u(l0))+36)) = V + w
n:
	W = *I(p.Add(a, v(u(l0))+72))
	if W == 0 {
		goto b
	}
	X = *I(p.Add(a, v(u(l0))+64))
	k = X
o:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if x == 0 {
		goto b
	}
	Fn13844(m, x)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		Z = *I(p.Add(a, u(k)))
		k = Z
		goto o
	}
a:
	return
b:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 528, 4)))
	if y == 0 {
		goto p
	}
	l = y
q:
	Fn27414(m, l, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if z != 0 {
		l = z
		goto q
	}
p:
	return
e:
	Fn26740(m, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
d:
	if l1 == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn28166(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, h, k, l, c, d, F, G, n, o, K, L, q, N, e, O i
	var P, Q, R, S, f, T, V, r, W, X, Y, Z, s, t, aa, w i
	var g, ab, ac, x, y, ad, ae, z, A, af, ag, ah, ai, aj, ak, al i
	var C, am, an, ao, D j
	if l2 == 0 {
		goto c
	}
	Fn28164(m, l0, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	C = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	if C&64 == 0 {
		D = C
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if l == 0 {
		e = h
		goto e
	}
	c = l
	d = k + 4
f:
	am = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8)))
	an = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8)))
	if am&an == 0 {
		goto g
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 340, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	n = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	o = G + i(u(n)>>3)
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	L = i(j(K) | j(i(1)<<(uint(n&7)%32)))
	*B(p.Add(a, u(o))) = b(L)
g:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if q != 0 {
		c = q
		d = d + 4
		goto f
	}
	N = *I(p.Add(a, v(u(l0))+4))
	e = N
e:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 152, 4)))
	m.T0[P].(func(*base.Module, i))(m, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, v(u(l0))+4))
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 16, 8)))
	D = ao
d:
	if D&524288 == 0 {
		goto h
	}
	S = *I(p.Add(a, u(l0)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 444, 4)))
	if f != 64 {
		goto i
	}
	T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18379848), 4)))))
	if T == 1 {
		goto j
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5180, 4)))
	if V == 2 {
		goto b
	}
j:
	r = *I(p.Add(a, v(u(l0))+4))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 448, 4)))
	m.T0[X].(func(*base.Module, i))(m, r)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	A = *I(p.Add(a, v(u(l0))+4))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 152, 4)))
	m.T0[ag].(func(*base.Module, i))(m, A)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
h:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4)))
	if ai == 0 {
		goto k
	}
	Fn28165(m, l0, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
k:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1684, 4)))
	if ak == 0 {
		goto l
	}
	Fn28167(m, l0, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
l:
	return
a:
	return
i:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 340, 4)))
	s = *I(p.Add(a, v(u(l0))+160))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+f*112)), 12, 4)))
	if t == 0 {
		goto m
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(s+f*112)), 52, 4)))
	w = t * 24
	g = aa + 16
n:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	ac = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	x = ac + -1
	y = ab + i(u(x)>>3)
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	ae = i(j(ad) | j(i(1)<<(uint(x&7)%32)))
	*B(p.Add(a, u(y))) = b(ae)
	z = w + -24
	if z != 0 {
		w = z
		g = g + 24
		goto n
	}
m:
	goto b
	goto b
}
func Fn28328(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int64, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32, l16 int32) int32 {
	a := m.M
	var d, C, c, q, D, r, g, E, k, F, e, f, l, s, t, w i
	var x, n, G, y, z, K, A i
	var o, L, N, O, P, Q, R, S, T, U, V, W, X j
	d = 0
	o = 0
	C = m.G0
	c = C - 384
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = l2
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 8))) = L
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8))) = N
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 8))) = O
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = l7
	*J(p.Add(a, v(u(l0))+36)) = P
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8))) = Q
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l9)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8))) = R
	S = *J(p.Add(a, base.MemoryEA(m, v(u(l10)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8))) = S
	T = *J(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 8))) = T
	U = *J(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 8)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4))) = l14
	*I(p.Add(a, v(u(l0))+104)) = l13
	*J(p.Add(a, v(u(l0))+96)) = U
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8))) = base.I64_extend_i32_u(l15)
	V = *J(p.Add(a, base.MemoryEA(m, v(u(l16)), 0, 8)))
	*J(p.Add(a, v(u(l0))+112)) = V
	W = *J(p.Add(a, base.MemoryEA(m, v(u(l16+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+120)), 0, 8))) = W
	X = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+149)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8))) = X
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 8))) = o
	*I(p.Add(a, v(u(l0))+160)) = d
	*J(p.Add(a, v(u(l0))+144)) = o
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 2))) = h(d)
	*B(p.Add(a, v(u(l0))+164)) = b(d)
	*I(p.Add(a, v(u(l0))+152)) = -2147483648
	q = *I(p.Add(a, u(l8)))
	D = *I(p.Add(a, u(l9)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = d
	*I(p.Add(a, v(u(c))+4)) = D
	*I(p.Add(a, u(c))) = 1015363
	r = 16
	g = c + r
	E = m.G0
	k = E - r
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = c
	if q == d {
		n = g
	} else {
		F = *I(p.Add(a, v(u(k))+12))
		e = g
		f = q
		l = F
		for {
			s = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
			*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(s)
			if s == 0 {
			} else {
				t = 1
				e = e + t
				f = f + t
				continue
			}
			w = l + 4
			*I(p.Add(a, v(u(k))+12)) = w
			x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
			if x != 0 {
				f = x
				l = w
				continue
			}
			break
			break
		}
		n = e
	}
	G = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(G)
	y = n - (c + 16)
	z = Fn52155(m, l2, g, y)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		return 0
	}
	*I(p.Add(a, v(u(l0))+56)) = z
	if z != 0 {
		A = y
	} else {
		A = 0
	}
	*I(p.Add(a, v(u(l0))+60)) = A
	m.G0 = c + 384
	return l0
}
func Fn28468(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, d, b, h, y, k, z, l, n, o, e, q, r, s, t, c i
	var A, f, B, w, C, D, E, F, G, H, K, L, N, O, g i
	var P, Q, R j
	_, _ = G, N
	x = m.G0
	d = x - 32
	m.G0 = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(h) <= u(b) {
		goto b
	}
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = P
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = y
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = k
	z = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if z == 0 {
		goto c
	}
	*I(p.Add(a, v(u(l1))+8)) = 15931
	*I(p.Add(a, v(u(l1))+12)) = 9916788
c:
	l = b + 16
	*I(p.Add(a, v(u(l0))+4)) = l
	g = l
d:
	*I(p.Add(a, v(u(l0))+4)) = g
	m.G0 = d + 32
	return g + -16
b:
	n = *I(p.Add(a, u(l0)))
	o = (b - n) >> 4
	e = o + 1
	if 268435456 <= u(e) {
		goto e
	}
	q = h - n
	r = q >> 3
	if u(e) < u(r) {
		goto f
	}
	s = e
g:
	if u(q) < 2147483632 {
		goto h
	}
	t = 268435455
i:
	c = Fn28474(m, d+12, t, o, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = Q
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = B
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = w
	C = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if C == 0 {
		goto j
	}
	*I(p.Add(a, v(u(l1))+8)) = 15931
	*I(p.Add(a, v(u(l1))+12)) = 9916788
j:
	D = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+8)) = D + 16
	Fn28475(m, l0, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto k
	}
	L = *I(p.Add(a, v(u(l0))+4))
	N = Fn28476(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = L
	goto d
e:
	Fn28477(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	s = r
	goto g
h:
	t = s
	goto i
a:
	return 0
k:
	F = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	G = Fn28476(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(R)
		m.ExcPending = 1
	}
	goto a
}
func Fn28767(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, d, b, n, o, q, f, g, r, c, h, s, t, j, w, x i
	var y, z, A, B, C, D, E, k, F, G, H, J, K, L, N, O i
	var P, Q, R, S, T, U, e i
	l = m.G0
	d = l - 16
	m.G0 = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if l3 == b {
		goto a
	}
	if b == 0 {
		goto a
	}
	if b == 15060140 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	q = Fn9471(m, n, o)
	a = m.M
	if q == 0 {
		goto a
	}
	if l3 != 15060140 {
		goto f
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 84, 4)))
	g = base.I32_rem_u_s(l2, f)
	if g == 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+4))
	c = f - g
	h = c + l2
	s = Fn28752(m, l0, r+h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s != 0 {
		goto c
	}
	j = 0
	if c == j {
		goto g
	}
	w = *I(p.Add(a, u(l0)))
	x = *I(p.Add(a, v(u(l0))+4))
	base.MemoryFill(m, w+x, i(0), c)
g:
	if l2 == 0 {
		goto h
	}
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, v(u(l0))+4))
	base.MemoryCopy(m, y+z+c, l1, l2)
h:
	A = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = A + h
	e = j
d:
	m.G0 = d + 16
	return e
c:
	e = 1
	goto d
e:
	e = 0
	goto d
a:
	P = *I(p.Add(a, v(u(l0))+4))
	Q = Fn28752(m, l0, P+l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q != 0 {
		goto c
	}
	if l2 == 0 {
		goto i
	}
	S = *I(p.Add(a, u(l0)))
	T = *I(p.Add(a, v(u(l0))+4))
	base.MemoryCopy(m, S+T, l1, l2)
i:
	U = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = U + l2
	goto e
f:
	B = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 84, 4)))
	E = base.I32_div_u_s(l2, D)
	k = C * E
	F = Fn28752(m, l0, B+k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F != 0 {
		goto c
	}
	H = *I(p.Add(a, u(l0)))
	J = *I(p.Add(a, v(u(l0))+4))
	K = *I(p.Add(a, v(u(l0))+8))
	L = Fn65624(m, H+J, k, K, l1, l2, l3, d+12)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		O = *I(p.Add(a, v(u(l0))+4))
		*I(p.Add(a, v(u(l0))+4)) = L + O
		goto e
	}
b:
	return 0
}
func Fn29545(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, b, c, g, G, e, q, f, r, s, h, t, w i
	var H, K, x, L, N, O, P, Q, R, S, T, U j
	var y, k, z, V, l, W, A, B, n, C, X, o, Y, E d
	F = m.G0
	b = F - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l1
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, u(l0))) = H
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = K
	c = l0 + 56
	g = 0
	for {
		if g == 8 {
			break
		}
		G = *I(p.Add(a, base.MemoryEA(m, v(u(l3+36+g)), 0, 4)))
		switch G + 1 {
		case 0:
			f = b + 8
			r = b + 16
			*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = 4607182418800017408
			*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
			B = d(0)
			n = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
			if base.F64_lt(n, B) == 0 {
				o = n
			} else {
				C = base.F64_neg(n)
				*D(p.Add(a, v(u(f))+8)) = C
				X = *D(p.Add(a, u(f)))
				*D(p.Add(a, u(f))) = base.F64_neg(X)
				o = C
			}
			if base.F64_eq(o, d(0)) != 0 {
				E = B
			} else {
				Y = *D(p.Add(a, u(f)))
				E = base.F64_div(base.F64_mul(Y, d(1e+06)), o)
			}
			*D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = E
			P = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = P
			Q = *J(p.Add(a, u(r)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = Q
			R = *J(p.Add(a, v(u(b))+8))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = R
		default:
			if g != 0 {
				s = 64
			} else {
				s = 40
			}
			h = l2 + s
			S = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = S
			t = 16
			T = *J(p.Add(a, base.MemoryEA(m, v(u(h+t)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+t)), 0, 8))) = T
			w = 8
			U = *J(p.Add(a, base.MemoryEA(m, v(u(h+w)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+w)), 0, 8))) = U
		case 2:
			e = b + 8
			q = b + 16
			x = 4607182418800017408
			*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = x
			*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = x
			y = d(0)
			k = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
			if base.F64_lt(k, y) == 0 {
				l = k
			} else {
				z = base.F64_neg(k)
				*D(p.Add(a, v(u(e))+8)) = z
				V = *D(p.Add(a, u(e)))
				*D(p.Add(a, u(e))) = base.F64_neg(V)
				l = z
			}
			if base.F64_eq(l, d(0)) != 0 {
				A = y
			} else {
				W = *D(p.Add(a, u(e)))
				A = base.F64_div(base.F64_mul(W, d(1e+06)), l)
			}
			*D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = A
			L = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = L
			N = *J(p.Add(a, u(q)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = N
			O = *J(p.Add(a, v(u(b))+8))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = O
		}
		c = c + 64
		g = g + 4
		continue
		break
	}
	m.G0 = b + 32
	return
}
func Fn29767(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var V, c, A, C, E, z, o, W, f, X, Y, F, G, q, Z, g i
	var aa, ab, H, r, s, ac, h, ad, ae, K, t, e, n, L, N, O i
	var P, Q, R, w, af, k, ag, ah, S, T, x, ai, l, aj, ak, U i
	var y i
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw j
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM d
	var aN, aO, aP, aQ d
	V = m.G0
	c = V - 32
	m.G0 = c
	A = 8
	al = *J(p.Add(a, base.MemoryEA(m, v(u(l1+A)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+A)), 0, 8))) = al
	am = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = am
	C = 0
b:
	E = 16
	z = C + E
	o = z + l1
	W = m.G0
	f = W - E
	m.G0 = f
	ax = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = ax
	ay = *D(p.Add(a, u(c)))
	*D(p.Add(a, u(f))) = ay
	X = Fn29370(m, f+8, f)
	a = m.M
	if X == 0 {
		goto c
	}
	Y = Fn29770(m, o, c)
	a = m.M
	F = Y
d:
	m.G0 = f + 16
	if F != 0 {
		C = z
		goto b
	}
	if z == 16 {
		goto e
	}
	G = l2
f:
	q = G + -16
	Z = m.G0
	g = Z - 16
	m.G0 = g
	aB = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = aB
	aC = *D(p.Add(a, u(c)))
	*D(p.Add(a, u(g))) = aC
	aa = Fn29370(m, g+8, g)
	a = m.M
	if aa == 0 {
		goto g
	}
	ab = Fn29770(m, q, c)
	a = m.M
	H = ab
h:
	m.G0 = g + 16
	if H == 0 {
		G = q
		goto f
	}
	t = q
a:
	e = o
	n = t
i:
	if u(n) <= u(e) {
		goto j
	}
	L = 8
	N = c + 24
	O = e + L
	an = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = an
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = ao
	P = n + L
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
	*J(p.Add(a, u(O))) = ap
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(a, u(e))) = aq
	ar = *J(p.Add(a, u(N)))
	*J(p.Add(a, u(P))) = ar
	as = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, u(n))) = as
	Q = e
k:
	R = 16
	w = Q + R
	af = m.G0
	k = af - R
	m.G0 = k
	aJ = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = aJ
	aK = *D(p.Add(a, u(c)))
	*D(p.Add(a, u(k))) = aK
	ag = Fn29370(m, k+8, k)
	a = m.M
	if ag == 0 {
		goto l
	}
	ah = Fn29770(m, w, c)
	a = m.M
	S = ah
m:
	m.G0 = k + 16
	if S != 0 {
		Q = w
		goto k
	}
	T = n
n:
	x = T + -16
	ai = m.G0
	l = ai - 16
	m.G0 = l
	aN = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = aN
	aO = *D(p.Add(a, u(c)))
	*D(p.Add(a, u(l))) = aO
	aj = Fn29370(m, l+8, l)
	a = m.M
	if aj == 0 {
		goto o
	}
	ak = Fn29770(m, x, c)
	a = m.M
	U = ak
p:
	m.G0 = l + 16
	if U == 0 {
		T = x
		goto n
	}
	e = w
	n = x
	goto i
c:
	az = *D(p.Add(a, v(u(f))+8))
	aA = *D(p.Add(a, u(f)))
	F = base.F64_lt(az, aA)
	goto d
e:
	r = l2
q:
	if u(r) <= u(o) {
		t = r
		goto a
	}
	s = r + -16
	ac = m.G0
	h = ac - 16
	m.G0 = h
	aF = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = aF
	aG = *D(p.Add(a, u(c)))
	*D(p.Add(a, u(h))) = aG
	ad = Fn29370(m, h+8, h)
	a = m.M
	if ad == 0 {
		goto r
	}
	ae = Fn29770(m, s, c)
	a = m.M
	K = ae
s:
	m.G0 = h + 16
	if K == 0 {
		r = s
		goto q
	}
	t = s
	goto a
g:
	aD = *D(p.Add(a, v(u(g))+8))
	aE = *D(p.Add(a, u(g)))
	H = base.F64_lt(aD, aE)
	goto h
r:
	aH = *D(p.Add(a, v(u(h))+8))
	aI = *D(p.Add(a, u(h)))
	K = base.F64_lt(aH, aI)
	goto s
j:
	y = e + -16
	if l1 == y {
		goto t
	}
	at = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, u(l1))) = at
	au = *J(p.Add(a, base.MemoryEA(m, v(u(e+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = au
t:
	av = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = av
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(base.B2i32(u(t) <= u(o)))
	*I(p.Add(a, u(l0))) = y
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+-8)), 0, 8))) = aw
	m.G0 = c + 32
	return
l:
	aL = *D(p.Add(a, v(u(k))+8))
	aM = *D(p.Add(a, u(k)))
	S = base.F64_lt(aL, aM)
	goto m
o:
	aP = *D(p.Add(a, v(u(l))+8))
	aQ = *D(p.Add(a, u(l)))
	U = base.F64_lt(aP, aQ)
	goto p
}
func Fn30026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, b, c, g, G, e, q, f, r, s, h, t, w i
	var H, K, x, L, N, O, P, Q, R, S, T, U j
	var y, k, z, V, l, W, A, B, n, C, X, o, Y, E d
	F = m.G0
	b = F - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l1
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, u(l0))) = H
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = K
	c = l0 + 56
	g = 0
	for {
		if g == 8 {
			break
		}
		G = *I(p.Add(a, base.MemoryEA(m, v(u(l3+36+g)), 0, 4)))
		switch G + 1 {
		case 0:
			f = b + 8
			r = b + 16
			*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = 4607182418800017408
			*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
			B = d(0)
			n = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
			if base.F64_lt(n, B) == 0 {
				o = n
			} else {
				C = base.F64_neg(n)
				*D(p.Add(a, v(u(f))+8)) = C
				X = *D(p.Add(a, u(f)))
				*D(p.Add(a, u(f))) = base.F64_neg(X)
				o = C
			}
			if base.F64_eq(o, d(0)) != 0 {
				E = B
			} else {
				Y = *D(p.Add(a, u(f)))
				E = base.F64_div(base.F64_mul(Y, d(1e+06)), o)
			}
			*D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = E
			P = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = P
			Q = *J(p.Add(a, u(r)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = Q
			R = *J(p.Add(a, v(u(b))+8))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = R
		default:
			if g != 0 {
				s = 64
			} else {
				s = 40
			}
			h = l2 + s
			S = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = S
			t = 16
			T = *J(p.Add(a, base.MemoryEA(m, v(u(h+t)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+t)), 0, 8))) = T
			w = 8
			U = *J(p.Add(a, base.MemoryEA(m, v(u(h+w)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+w)), 0, 8))) = U
		case 2:
			e = b + 8
			q = b + 16
			x = 4607182418800017408
			*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = x
			*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = x
			y = d(0)
			k = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
			if base.F64_lt(k, y) == 0 {
				l = k
			} else {
				z = base.F64_neg(k)
				*D(p.Add(a, v(u(e))+8)) = z
				V = *D(p.Add(a, u(e)))
				*D(p.Add(a, u(e))) = base.F64_neg(V)
				l = z
			}
			if base.F64_eq(l, d(0)) != 0 {
				A = y
			} else {
				W = *D(p.Add(a, u(e)))
				A = base.F64_div(base.F64_mul(W, d(1e+06)), l)
			}
			*D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = A
			L = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = L
			N = *J(p.Add(a, u(q)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = N
			O = *J(p.Add(a, v(u(b))+8))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = O
		}
		c = c + 64
		g = g + 4
		continue
		break
	}
	m.G0 = b + 32
	return
}
func Fn30205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, c, s, t, l, f, F, G, w, n, H, K, g, o, L, N i
	var h, d, e, x, y, z, A, C, q, O, P, D, r, Q, R, k i
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, ad j
	E = m.G0
	c = E - 32
	m.G0 = c
	s = 8
	S = *J(p.Add(a, base.MemoryEA(m, v(u(l1+s)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+s)), 0, 8))) = S
	T = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = T
	t = 0
c:
	l = t + 16
	f = l + l1
	F = Fn30197(m, f, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		t = l
		goto c
	}
	if l == 16 {
		goto d
	}
	w = l2
e:
	n = w + -16
	H = Fn30197(m, n, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H == 0 {
		w = n
		goto e
	}
	h = n
b:
	d = f
	e = h
f:
	if u(e) <= u(d) {
		goto g
	}
	x = 8
	y = c + 24
	z = d + x
	U = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = U
	V = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = V
	A = e + x
	W = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(a, u(z))) = W
	X = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, u(d))) = X
	Y = *J(p.Add(a, u(y)))
	*J(p.Add(a, u(A))) = Y
	Z = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, u(e))) = Z
	C = d
h:
	q = C + 16
	O = Fn30197(m, q, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		C = q
		goto h
	}
	D = e
i:
	r = D + -16
	Q = Fn30197(m, r, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		D = r
		goto i
	}
	d = q
	e = r
	goto f
a:
	return
d:
	g = l2
j:
	if u(g) <= u(f) {
		h = g
		goto b
	}
	o = g + -16
	L = Fn30197(m, o, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		g = o
		goto j
	}
	h = o
	goto b
g:
	k = d + -16
	if l1 == k {
		goto k
	}
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, u(l1))) = aa
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(d+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = ab
k:
	ac = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = ac
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(base.B2i32(u(h) <= u(f)))
	*I(p.Add(a, u(l0))) = k
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+-8)), 0, 8))) = ad
	m.G0 = c + 32
	return
}
func Fn30244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, k, l, n, c, o, q, O, P, Q, r, s, R, S, T, t i
	var w, e, U, x, y, z, A, V, W, X, Y, Z, f, aa, ab, ac i
	var ad, ae, g i
	var af, ag, ah, ai, aj, ak, al, am j
	var C, an, E, F, ao, G, ap, aq, H, K, ar, L, as, N d
	_ = U
	h = Fn29606(m, l3+64, l3+120)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = 5
	k = l3 + h<<4
	af = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*J(p.Add(a, u(l2))) = af
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(k+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8))) = ag
	l = 72
	n = 56
	c = l3 + h*n
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(c+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+l)), 0, 8))) = ah
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+64)), 0, 8))) = ai
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 8))) = aj
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(c+l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+120)), 0, 8))) = ak
	al = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 112, 8))) = al
	am = *J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+128)), 0, 8))) = am
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 36, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	Q = Fn30271(m, l5)
	a = m.M
	r = Fn30039(m, l5, O, P, Q)
	a = m.M
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	T = Fn30270(m, l5)
	a = m.M
	t = Fn30039(m, l5, R, S, T)
	a = m.M
	if o == 1 {
		w = r
	} else {
		w = t
	}
	e = o * w
	U = base.B2i32(e == 1)
	if e == 1 {
		x = 2
	} else {
		x = 1
	}
	if e != 0 {
		y = x
	} else {
		y = 4
	}
	*I(p.Add(a, v(u(l2))+88)) = y
	if e == 1 {
		z = 1
	} else {
		z = 2
	}
	if e != 0 {
		A = z
	} else {
		A = 4
	}
	*I(p.Add(a, v(u(l2))+32)) = A
	if r != 0 {
		Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		f = Z
	} else {
		V = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
		if V != 0 {
		} else {
			W = *I(p.Add(a, v(u(l0))+12))
			Fn30269(m, l0, W, l0+16)
			a = m.M
			X = 1
			*B(p.Add(a, v(u(l0))+32)) = b(X)
		}
		Y = *I(p.Add(a, v(u(l0))+16))
		f = Y + -24
	}
	C = *D(p.Add(a, u(l2)))
	an = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	E = base.F64_sub(C, an)
	F = *D(p.Add(a, v(u(l2))+8))
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	G = base.F64_sub(F, ao)
	*D(p.Add(a, v(u(l2))+80)) = base.F64_add(base.F64_mul(E, E), base.F64_mul(G, G))
	if t != 0 {
		ae = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
		g = ae
		H = C
		K = F
	} else {
		aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
		if aa != 0 {
		} else {
			ab = *I(p.Add(a, v(u(l1))+12))
			Fn30269(m, l1, ab, l1+16)
			a = m.M
			ac = 1
			*B(p.Add(a, v(u(l1))+32)) = b(ac)
		}
		ad = *I(p.Add(a, v(u(l1))+16))
		ap = *D(p.Add(a, v(u(l2))+8))
		aq = *D(p.Add(a, u(l2)))
		g = ad + -24
		H = aq
		K = ap
	}
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	L = base.F64_sub(H, ar)
	as = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	N = base.F64_sub(K, as)
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 136, 8))) = base.F64_add(base.F64_mul(L, L), base.F64_mul(N, N))
	return
}
func Fn30249(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, b, c, g, G, e, q, f, r, s, h, t, w i
	var H, K, x, L, N, O, P, Q, R, S, T, U j
	var y, k, z, V, l, W, A, B, n, C, X, o, Y, E d
	F = m.G0
	b = F - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l1
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, u(l0))) = H
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = K
	c = l0 + 56
	g = 0
	for {
		if g == 8 {
			break
		}
		G = *I(p.Add(a, base.MemoryEA(m, v(u(l3+36+g)), 0, 4)))
		switch G + 1 {
		case 0:
			f = b + 8
			r = b + 16
			*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = 4607182418800017408
			*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
			B = d(0)
			n = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
			if base.F64_lt(n, B) == 0 {
				o = n
			} else {
				C = base.F64_neg(n)
				*D(p.Add(a, v(u(f))+8)) = C
				X = *D(p.Add(a, u(f)))
				*D(p.Add(a, u(f))) = base.F64_neg(X)
				o = C
			}
			if base.F64_eq(o, d(0)) != 0 {
				E = B
			} else {
				Y = *D(p.Add(a, u(f)))
				E = base.F64_div(base.F64_mul(Y, d(1e+06)), o)
			}
			*D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = E
			P = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = P
			Q = *J(p.Add(a, u(r)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = Q
			R = *J(p.Add(a, v(u(b))+8))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = R
		default:
			if g != 0 {
				s = 64
			} else {
				s = 40
			}
			h = l2 + s
			S = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = S
			t = 16
			T = *J(p.Add(a, base.MemoryEA(m, v(u(h+t)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+t)), 0, 8))) = T
			w = 8
			U = *J(p.Add(a, base.MemoryEA(m, v(u(h+w)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+w)), 0, 8))) = U
		case 2:
			e = b + 8
			q = b + 16
			x = 4607182418800017408
			*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = x
			*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = x
			y = d(0)
			k = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
			if base.F64_lt(k, y) == 0 {
				l = k
			} else {
				z = base.F64_neg(k)
				*D(p.Add(a, v(u(e))+8)) = z
				V = *D(p.Add(a, u(e)))
				*D(p.Add(a, u(e))) = base.F64_neg(V)
				l = z
			}
			if base.F64_eq(l, d(0)) != 0 {
				A = y
			} else {
				W = *D(p.Add(a, u(e)))
				A = base.F64_div(base.F64_mul(W, d(1e+06)), l)
			}
			*D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = A
			L = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = L
			N = *J(p.Add(a, u(q)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = N
			O = *J(p.Add(a, v(u(b))+8))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = O
		}
		c = c + 56
		g = g + 4
		continue
		break
	}
	m.G0 = b + 32
	return
}
func Fn30893(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var g, h, k, l, d, n, o, q, C, D, E, F, G, H, r, K i
	var L, N, O, b, c, s, P, Q, R, e, S, T, U, V, W, X i
	var f, Y, t, w, x, Z, y, z, aa, A, B i
	var ab, ac, ad, ae, af, ag, ah, ai j
	_, _, _, _ = S, Y, Z, aa
	g = Fn29606(m, l3+80, l3+136)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 6
	h = 16
	k = 24
	l = l3 + g*k
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(l+k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+h)), 0, 8))) = ab
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(l+h)), 0, 8)))
	*J(p.Add(a, v(u(l2))+8)) = ac
	d = l3 + g*56
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 64, 8))) = ad
	n = 72
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(d+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+n)), 0, 8))) = ae
	af = *J(p.Add(a, base.MemoryEA(m, v(u(d+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+80)), 0, 8))) = af
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 128, 8))) = ag
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(d+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+136)), 0, 8))) = ah
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(d+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+144)), 0, 8))) = ai
	o = 0
	q = Fn30960(m, l0)
	a = m.M
	C = base.B2i32(q == 2)
	if q == 2 {
		b = o
		c = o
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4)))
	F = Fn30921(m, l5)
	a = m.M
	G = Fn30920(m, l5)
	a = m.M
	H = Fn29558(m, E, F, G)
	a = m.M
	r = *I(p.Add(a, v(u(l5))+4))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	N = Fn30920(m, l5)
	a = m.M
	O = Fn29558(m, K, L, N)
	a = m.M
	b = H
	c = O
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	R = Fn30921(m, l5)
	a = m.M
	e = Fn29558(m, P, Q, R)
	a = m.M
	S = base.B2i32(c != e)
	if c != e {
		goto a
	}
	if C^1 == 0 {
		goto a
	}
	T = *I(p.Add(a, v(u(l5))+4))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	V = Fn30920(m, l5)
	a = m.M
	W = Fn30921(m, l5)
	a = m.M
	X = Fn29558(m, U, V, W)
	a = m.M
	if X*b != -1 {
		goto a
	}
	f = 1
	Y = base.B2i32(b == f)
	if b == f {
		goto d
	}
	t = f
e:
	*I(p.Add(a, v(u(l2))+104)) = t
	if b == f {
		goto f
	}
	w = 2
g:
	*I(p.Add(a, v(u(l2))+40)) = w
	return
a:
	if b != 0 {
		goto b
	}
	if c != e {
		goto b
	}
	x = 4
	*I(p.Add(a, v(u(l2))+104)) = x
	*I(p.Add(a, v(u(l2))+40)) = x
	return
d:
	t = 2
	goto e
f:
	w = 1
	goto g
b:
	if e*c == -1 {
		goto h
	}
	Z = base.B2i32(b == -1)
	if b == -1 {
		goto i
	}
	y = 2
j:
	*I(p.Add(a, v(u(l2))+104)) = y
	if b == -1 {
		goto k
	}
	z = 1
l:
	*I(p.Add(a, v(u(l2))+40)) = z
	return
h:
	aa = base.B2i32(c == -1)
	if c == -1 {
		goto m
	}
	A = 2
n:
	*I(p.Add(a, v(u(l2))+104)) = A
	if c == -1 {
		goto o
	}
	B = 1
p:
	*I(p.Add(a, v(u(l2))+40)) = B
	return
i:
	y = 1
	goto j
k:
	z = 2
	goto l
m:
	A = 1
	goto n
o:
	B = 2
	goto p
}
func Fn30905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, b, c, g, G, e, q, f, r, s, h, t, w i
	var H, K, x, L, N, O, P, Q, R, S, T, U j
	var y, k, z, V, l, W, A, B, n, C, X, o, Y, E d
	F = m.G0
	b = F - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = l1
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*J(p.Add(a, v(u(l0))+8)) = H
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l2+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = K
	c = l0 + 64
	g = 0
	for {
		if g == 8 {
			break
		}
		G = *I(p.Add(a, base.MemoryEA(m, v(u(l3+36+g)), 0, 4)))
		switch G + 1 {
		case 0:
			f = b + 8
			r = b + 16
			*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = 4607182418800017408
			*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
			B = d(0)
			n = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
			if base.F64_lt(n, B) == 0 {
				o = n
			} else {
				C = base.F64_neg(n)
				*D(p.Add(a, v(u(f))+8)) = C
				X = *D(p.Add(a, u(f)))
				*D(p.Add(a, u(f))) = base.F64_neg(X)
				o = C
			}
			if base.F64_eq(o, d(0)) != 0 {
				E = B
			} else {
				Y = *D(p.Add(a, u(f)))
				E = base.F64_div(base.F64_mul(Y, d(1e+06)), o)
			}
			*D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = E
			P = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = P
			Q = *J(p.Add(a, u(r)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = Q
			R = *J(p.Add(a, v(u(b))+8))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = R
		default:
			if g != 0 {
				s = 80
			} else {
				s = 56
			}
			h = l2 + s
			S = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = S
			t = 16
			T = *J(p.Add(a, base.MemoryEA(m, v(u(h+t)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+t)), 0, 8))) = T
			w = 8
			U = *J(p.Add(a, base.MemoryEA(m, v(u(h+w)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+w)), 0, 8))) = U
		case 2:
			e = b + 8
			q = b + 16
			x = 4607182418800017408
			*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = x
			*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = x
			y = d(0)
			k = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
			if base.F64_lt(k, y) == 0 {
				l = k
			} else {
				z = base.F64_neg(k)
				*D(p.Add(a, v(u(e))+8)) = z
				V = *D(p.Add(a, u(e)))
				*D(p.Add(a, u(e))) = base.F64_neg(V)
				l = z
			}
			if base.F64_eq(l, d(0)) != 0 {
				A = y
			} else {
				W = *D(p.Add(a, u(e)))
				A = base.F64_div(base.F64_mul(W, d(1e+06)), l)
			}
			*D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = A
			L = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = L
			N = *J(p.Add(a, u(q)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = N
			O = *J(p.Add(a, v(u(b))+8))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = O
		}
		c = c + 64
		g = g + 4
		continue
		break
	}
	m.G0 = b + 32
	return
}
func Fn31079(m *base.Module, l0 int32) {
	a := m.M
	var ak, d, k, al, n, am, P, A, l, C, an, ao, ap, Q, R, S i
	var aq, o, T, ar, as, at, au, U, g, D, V, E, av, h, aw, F i
	var ax, q, W, ay, az, aA, X, aB, Y, aC, r, Z, aD, aE, aF, aa i
	var aG, G, H, aH, ab, aI, f, aJ, s, aK, ac, aL, aM, aN, ad, aO i
	var t, aP, aQ, aR, aS, w, x, aT, aU, aV, aW, aX, aY, aZ, a0, a1 i
	var a2, c, ae, a3, e, a4, af, a5, a6, K, a7, a8, a9, ba, y, z i
	var bb, L, N, bc, ag, O, ah, ai, bd, be, aj i
	var bf, bg j
	ak = m.G0
	d = ak - 32
	m.G0 = d
	k = l0 + 16
	al = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	Fn31577(m, k, al)
	a = m.M
	*I(p.Add(a, u(k))) = l0 + 20
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 8))) = 0
	n = l0 + 28
	am = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	Fn31578(m, n, am)
	a = m.M
	*I(p.Add(a, u(n))) = l0 + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 8))) = 0
	P = 0
	A = P
	l = P
i:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 20, 4)))
	if u(l) < u(an) {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = 1
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	g = ao
k:
	if g == l0+20 {
		goto l
	}
	D = d + 20
	V = 16
	E = g + 28
	av = m.G0
	h = av - V
	m.G0 = h
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if 0 < aw {
		goto e
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	*I(p.Add(a, u(D))) = F + 1
	*I(p.Add(a, u(E))) = F
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	q = ax
m:
	if q == g+36 {
		goto e
	}
	W = *I(p.Add(a, v(u(l0))+8))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	X = az + aA
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(ay+i(u(X)>>2)&1073741820)), 0, 4)))
	Y = aB + X&15*248
	aC = Fn31567(m, l0, Y)
	a = m.M
	if aC == 0 {
		goto f
	}
	r = 0
n:
	if r == 208 {
		goto f
	}
	Z = Y + r
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(Z+52)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = aD
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(Z+44)), 0, 8)))
	*J(p.Add(a, v(u(h))+4)) = bg
	aE = Fn31568(m, h+4, g+V)
	a = m.M
	if aE == 0 {
		goto o
	}
	Fn31569(m, l0, D, h+4, F)
	a = m.M
o:
	r = r + 104
	goto n
j:
	ap = *I(p.Add(a, v(u(C))+4))
	Q = *I(p.Add(a, v(u(C))+16))
	R = Q + l
	S = *I(p.Add(a, base.MemoryEA(m, v(u(ap+i(u(R)>>2)&1073741820)), 0, 4)))
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(S+R&15*248)), 36, 1))))
	if aq != 0 {
		goto g
	}
	o = 0
p:
	if o == 208 {
		goto g
	}
	T = S + (A+Q)&15*248 + o
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(T+52)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = ar
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(T+44)), 0, 8)))
	*J(p.Add(a, v(u(d))+20)) = bf
	as = Fn31557(m, k, d+20)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*I(p.Add(a, v(u(d))+16)) = l
	Fn31350(m, d+8, as+4, d+16)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	o = o + 104
	goto p
g:
	U = 1
	A = A + U
	l = l + U
	goto i
a:
	return
l:
	aI = *I(p.Add(a, v(u(l0))+16))
	f = aI
q:
	if f == l0+20 {
		goto r
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	s = aJ
s:
	if s != f+36 {
		goto t
	}
	aK = Fn31077(m, f)
	a = m.M
	f = aK
	goto q
u:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if aa == 0 {
		goto v
	}
	aG = Fn31424(m, aa)
	a = m.M
	ab = aG
w:
	g = ab
	goto k
e:
	m.G0 = h + 16
	goto u
f:
	aF = Fn31077(m, q)
	a = m.M
	q = aF
	goto m
v:
	G = g
x:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if G != aH {
		G = H
		goto x
	}
	ab = H
	goto w
r:
	Fn31560(m, l0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn31561(m, l0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = m.G0
	c = a2 - 16
	m.G0 = c
	ae = *I(p.Add(a, v(u(l0))+8))
	Fn31068(m, c+8, ae)
	a = m.M
	Fn31069(m, c, ae)
	a = m.M
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	e = a3
h:
	a4 = *I(p.Add(a, v(u(c))+4))
	if e == a4 {
		goto y
	}
	af = 0
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 148, 4)))
	if a5 == a6 {
		y = af
		goto b
	}
	K = 0
	a7 = *I(p.Add(a, v(u(e))+32))
	if K < a7 {
		y = K
		goto b
	}
	a8 = Fn31575(m, l0, e)
	a = m.M
	if a8 == 0 {
		y = K
		goto b
	}
	a9 = *I(p.Add(a, v(u(e))+128))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 232, 4)))
	y = base.B2i32(a9 != ba)
b:
	z = af
z:
	if z != 208 {
		goto A
	}
	bb = *I(p.Add(a, v(u(c))+12))
	L = bb + 248
	*I(p.Add(a, v(u(c))+12)) = L
	N = *I(p.Add(a, v(u(c))+8))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L-bc != 3968 {
		e = L
		goto h
	}
	*I(p.Add(a, v(u(c))+8)) = N + 4
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	*I(p.Add(a, v(u(c))+12)) = ag
	e = ag
	goto h
t:
	ac = *I(p.Add(a, v(u(l0))+8))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 16, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	ad = aM + aN
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aL+i(u(ad)>>2)&1073741820)), 0, 4)))
	t = aO + ad&15*248
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 36, 1))))
	if aP != 0 {
		goto c
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	if aQ != 3 {
		goto B
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 144, 4)))
	if aR == 3 {
		goto c
	}
B:
	aS = *I(p.Add(a, v(u(f))+16))
	w = 0
C:
	if w == 208 {
		goto c
	}
	x = t + w
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(x+44)), 0, 4)))
	if aT != aS {
		goto d
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(x+52)), 0, 4)))
	aV = *I(p.Add(a, v(u(f))+24))
	if aU != aV {
		goto d
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(x+48)), 0, 4)))
	aX = *I(p.Add(a, v(u(f))+20))
	if aW != aX {
		goto d
	}
	aY = *I(p.Add(a, v(u(f))+28))
	*I(p.Add(a, base.MemoryEA(m, v(u(x+128)), 0, 4))) = aY
d:
	w = w + 104
	goto C
c:
	aZ = Fn31077(m, s)
	a = m.M
	s = aZ
	goto s
D:
	m.G0 = d + 32
	return
y:
	m.G0 = c + 16
	goto D
A:
	O = e + z
	ah = Fn31576(m, l0+28, O+128)
	a = m.M
	if ah == l0+32 {
		goto E
	}
	ai = 0
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(O+44)), 0, 4)))
	if y&base.B2i32(bd == ai) != 0 {
		aj = ai
		goto F
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 24, 4)))
	aj = base.B2i32(be == 1)
F:
	*B(p.Add(a, base.MemoryEA(m, v(u(O+132)), 0, 1))) = b(aj)
E:
	z = z + 104
	goto z
}
func Fn31144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, b, c, g, G, e, q, f, r, s, h, t, w i
	var H, K, x, L, N, O, P, Q, R, S, T, U j
	var y, k, z, V, l, W, A, B, n, C, X, o, Y, E d
	F = m.G0
	b = F - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = l1
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*J(p.Add(a, v(u(l0))+8)) = H
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l2+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = K
	c = l0 + 64
	g = 0
	for {
		if g == 8 {
			break
		}
		G = *I(p.Add(a, base.MemoryEA(m, v(u(l3+36+g)), 0, 4)))
		switch G + 1 {
		case 0:
			f = b + 8
			r = b + 16
			*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = 4607182418800017408
			*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
			B = d(0)
			n = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
			if base.F64_lt(n, B) == 0 {
				o = n
			} else {
				C = base.F64_neg(n)
				*D(p.Add(a, v(u(f))+8)) = C
				X = *D(p.Add(a, u(f)))
				*D(p.Add(a, u(f))) = base.F64_neg(X)
				o = C
			}
			if base.F64_eq(o, d(0)) != 0 {
				E = B
			} else {
				Y = *D(p.Add(a, u(f)))
				E = base.F64_div(base.F64_mul(Y, d(1e+06)), o)
			}
			*D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = E
			P = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = P
			Q = *J(p.Add(a, u(r)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = Q
			R = *J(p.Add(a, v(u(b))+8))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = R
		default:
			if g != 0 {
				s = 80
			} else {
				s = 56
			}
			h = l2 + s
			S = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = S
			t = 16
			T = *J(p.Add(a, base.MemoryEA(m, v(u(h+t)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+t)), 0, 8))) = T
			w = 8
			U = *J(p.Add(a, base.MemoryEA(m, v(u(h+w)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+w)), 0, 8))) = U
		case 2:
			e = b + 8
			q = b + 16
			x = 4607182418800017408
			*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = x
			*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = x
			y = d(0)
			k = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
			if base.F64_lt(k, y) == 0 {
				l = k
			} else {
				z = base.F64_neg(k)
				*D(p.Add(a, v(u(e))+8)) = z
				V = *D(p.Add(a, u(e)))
				*D(p.Add(a, u(e))) = base.F64_neg(V)
				l = z
			}
			if base.F64_eq(l, d(0)) != 0 {
				A = y
			} else {
				W = *D(p.Add(a, u(e)))
				A = base.F64_div(base.F64_mul(W, d(1e+06)), l)
			}
			*D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = A
			L = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = L
			N = *J(p.Add(a, u(q)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = N
			O = *J(p.Add(a, v(u(b))+8))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = O
		}
		c = c + 104
		g = g + 4
		continue
		break
	}
	m.G0 = b + 32
	return
}
func Fn31479(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, am, r, b, an, c, ao, ap, aq, ar, as, at, au, av, aw, ax i
	var e, s, t, w, f, g, x, y, z, A, B, C, E, F, ay, az i
	var h, G, H, J, K, aA, L, aB, N, O, aC, P, aD, Q, R, S i
	var T, U, V, n, W, aE, X, Y, o, Z, aa, aF, q, aG, aH, aI i
	var ab, l, ac, ad, ae, af, ag, j, ah, ai, aj i
	var aJ, aK, ak, al d
	k = 0
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	r = 4
	b = am + r
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	c = an + r
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if ao != ap {
		e = k
		goto a
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if aq != ar {
		e = k
		goto a
	}
	as = *I(p.Add(a, v(u(b))+8))
	at = *I(p.Add(a, v(u(c))+8))
	if as != at {
		e = k
		goto a
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if au != av {
		e = k
		goto a
	}
	aw = *I(p.Add(a, v(u(b))+4))
	ax = *I(p.Add(a, v(u(c))+4))
	e = base.B2i32(aw == ax)
a:
	s = *I(p.Add(a, v(u(l2))+16))
	t = *I(p.Add(a, v(u(l1))+16))
	if e != 0 {
		goto d
	}
	w = 4
	f = t + w
	g = s + w
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if x == y {
		goto e
	}
	h = base.B2i32(x < y)
b:
	return h
d:
	G = 24
	H = t + G
	J = s + G
	K = 0
	aJ = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 16, 8)))
	aK = *D(p.Add(a, base.MemoryEA(m, v(u(J)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(aJ, aK)), d(50)) == K {
		L = K
		goto f
	}
	aA = Fn29690(m, H, J)
	a = m.M
	L = aA
f:
	if L != 0 {
		goto g
	}
	aB = *I(p.Add(a, v(u(l1))+16))
	N = 24
	O = aB + N
	aC = *I(p.Add(a, v(u(l2))+16))
	P = aC + N
	ak = *D(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 8)))
	al = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(ak, al)), d(50)) == 0 {
		goto h
	}
	aD = Fn29607(m, O, P)
	a = m.M
	Q = aD
i:
	return Q
e:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if z != A {
		h = base.B2i32(z < A)
		goto b
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if B != C {
		h = base.B2i32(B < C)
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if E != F {
		h = base.B2i32(E < F)
		goto b
	}
	ay = *I(p.Add(a, v(u(f))+12))
	az = *I(p.Add(a, v(u(g))+12))
	h = base.B2i32(ay < az)
	goto b
g:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	T = *I(p.Add(a, u(l2)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 16, 4)))
	V = T + U
	n = 2
	W = 1073741820
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(S+i(u(V)>>(uint(n)%32))&W)), 0, 4)))
	X = 15
	Y = 248
	o = aE + V&X*Y
	Z = *I(p.Add(a, u(l1)))
	aa = U + Z
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(S+i(u(aa)>>(uint(n)%32))&W)), 0, 4)))
	q = aF + aa&X*Y
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 4)))
	if aG != n {
		goto c
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 4)))
	if aH != 2 {
		goto c
	}
	aI = Fn31489(m, l0, l1, l2)
	a = m.M
	return aI
h:
	Q = base.F64_lt(ak, al)
	goto i
c:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	l = 3
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 144, 4)))
	ad = base.B2i32(ab == l) & base.B2i32(ac == l)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 144, 4)))
	ag = base.B2i32(ae != l) | base.B2i32(af != l)
	if ag != 0 {
		goto j
	}
	if ad == 0 {
		return 1
	}
j:
	if ag&ad != 0 {
		return 0
	}
	j = 1
	ah = base.B2i32(ab == j) & base.B2i32(ac == j)
	ai = base.B2i32(ae != j) | base.B2i32(af != j)
	if ai != 0 {
		goto k
	}
	if ah == 0 {
		aj = j
		goto l
	}
k:
	aj = base.B2i32(u(Z) < u(T)) & (ai&ah ^ 1)
l:
	return aj
}
func Fn31745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, b, c, g, G, e, q, f, r, s, h, t, w i
	var H, K, x, L, N, O, P, Q, R, S, T, U j
	var y, k, z, V, l, W, A, B, n, C, X, o, Y, E d
	F = m.G0
	b = F - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = l1
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*J(p.Add(a, v(u(l0))+8)) = H
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l2+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = K
	c = l0 + 64
	g = 0
	for {
		if g == 8 {
			break
		}
		G = *I(p.Add(a, base.MemoryEA(m, v(u(l3+36+g)), 0, 4)))
		switch G + 1 {
		case 0:
			f = b + 8
			r = b + 16
			*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = 4607182418800017408
			*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
			B = d(0)
			n = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
			if base.F64_lt(n, B) == 0 {
				o = n
			} else {
				C = base.F64_neg(n)
				*D(p.Add(a, v(u(f))+8)) = C
				X = *D(p.Add(a, u(f)))
				*D(p.Add(a, u(f))) = base.F64_neg(X)
				o = C
			}
			if base.F64_eq(o, d(0)) != 0 {
				E = B
			} else {
				Y = *D(p.Add(a, u(f)))
				E = base.F64_div(base.F64_mul(Y, d(1e+06)), o)
			}
			*D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = E
			P = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = P
			Q = *J(p.Add(a, u(r)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = Q
			R = *J(p.Add(a, v(u(b))+8))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = R
		default:
			if g != 0 {
				s = 80
			} else {
				s = 56
			}
			h = l2 + s
			S = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = S
			t = 16
			T = *J(p.Add(a, base.MemoryEA(m, v(u(h+t)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+t)), 0, 8))) = T
			w = 8
			U = *J(p.Add(a, base.MemoryEA(m, v(u(h+w)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+w)), 0, 8))) = U
		case 2:
			e = b + 8
			q = b + 16
			x = 4607182418800017408
			*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = x
			*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = x
			y = d(0)
			k = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
			if base.F64_lt(k, y) == 0 {
				l = k
			} else {
				z = base.F64_neg(k)
				*D(p.Add(a, v(u(e))+8)) = z
				V = *D(p.Add(a, u(e)))
				*D(p.Add(a, u(e))) = base.F64_neg(V)
				l = z
			}
			if base.F64_eq(l, d(0)) != 0 {
				A = y
			} else {
				W = *D(p.Add(a, u(e)))
				A = base.F64_div(base.F64_mul(W, d(1e+06)), l)
			}
			*D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = A
			L = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = L
			N = *J(p.Add(a, u(q)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = N
			O = *J(p.Add(a, v(u(b))+8))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = O
		}
		c = c + 56
		g = g + 4
		continue
		break
	}
	m.G0 = b + 32
	return
}
func Fn31934(m *base.Module, l0 int32) {
	a := m.M
	var ak, d, k, al, n, am, P, A, l, C, an, ao, ap, Q, R, S i
	var aq, o, T, ar, as, at, au, U, g, D, V, E, av, h, aw, F i
	var ax, q, W, ay, az, aA, X, aB, Y, aC, r, Z, aD, aE, aF, aa i
	var aG, G, H, aH, ab, aI, f, aJ, s, aK, ac, aL, aM, aN, ad, aO i
	var t, aP, aQ, aR, aS, w, x, aT, aU, aV, aW, aX, aY, aZ, a0, a1 i
	var a2, c, ae, a3, e, a4, af, a5, a6, K, a7, a8, a9, ba, y, z i
	var bb, L, N, bc, ag, O, ah, ai, bd, be, aj i
	var bf, bg j
	ak = m.G0
	d = ak - 32
	m.G0 = d
	k = l0 + 16
	al = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	Fn32030(m, k, al)
	a = m.M
	*I(p.Add(a, u(k))) = l0 + 20
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 8))) = 0
	n = l0 + 28
	am = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	Fn32031(m, n, am)
	a = m.M
	*I(p.Add(a, u(n))) = l0 + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 8))) = 0
	P = 0
	A = P
	l = P
i:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 20, 4)))
	if u(l) < u(an) {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = 1
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	g = ao
k:
	if g == l0+20 {
		goto l
	}
	D = d + 20
	V = 16
	E = g + 28
	av = m.G0
	h = av - V
	m.G0 = h
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if 0 < aw {
		goto e
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	*I(p.Add(a, u(D))) = F + 1
	*I(p.Add(a, u(E))) = F
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	q = ax
m:
	if q == g+36 {
		goto e
	}
	W = *I(p.Add(a, v(u(l0))+8))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	X = az + aA
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(ay+i(u(X)>>2)&1073741820)), 0, 4)))
	Y = aB + X&15*248
	aC = Fn32022(m, l0, Y)
	a = m.M
	if aC == 0 {
		goto f
	}
	r = 0
n:
	if r == 208 {
		goto f
	}
	Z = Y + r
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(Z+52)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = aD
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(Z+44)), 0, 8)))
	*J(p.Add(a, v(u(h))+4)) = bg
	aE = Fn31568(m, h+4, g+V)
	a = m.M
	if aE == 0 {
		goto o
	}
	Fn32023(m, l0, D, h+4, F)
	a = m.M
o:
	r = r + 104
	goto n
j:
	ap = *I(p.Add(a, v(u(C))+4))
	Q = *I(p.Add(a, v(u(C))+16))
	R = Q + l
	S = *I(p.Add(a, base.MemoryEA(m, v(u(ap+i(u(R)>>2)&1073741820)), 0, 4)))
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(S+R&15*248)), 36, 1))))
	if aq != 0 {
		goto g
	}
	o = 0
p:
	if o == 208 {
		goto g
	}
	T = S + (A+Q)&15*248 + o
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(T+52)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = ar
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(T+44)), 0, 8)))
	*J(p.Add(a, v(u(d))+20)) = bf
	as = Fn32012(m, k, d+20)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*I(p.Add(a, v(u(d))+16)) = l
	Fn31350(m, d+8, as+4, d+16)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	o = o + 104
	goto p
g:
	U = 1
	A = A + U
	l = l + U
	goto i
a:
	return
l:
	aI = *I(p.Add(a, v(u(l0))+16))
	f = aI
q:
	if f == l0+20 {
		goto r
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	s = aJ
s:
	if s != f+36 {
		goto t
	}
	aK = Fn31077(m, f)
	a = m.M
	f = aK
	goto q
u:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if aa == 0 {
		goto v
	}
	aG = Fn31424(m, aa)
	a = m.M
	ab = aG
w:
	g = ab
	goto k
e:
	m.G0 = h + 16
	goto u
f:
	aF = Fn31077(m, q)
	a = m.M
	q = aF
	goto m
v:
	G = g
x:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if G != aH {
		G = H
		goto x
	}
	ab = H
	goto w
r:
	Fn32015(m, l0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn32016(m, l0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = m.G0
	c = a2 - 16
	m.G0 = c
	ae = *I(p.Add(a, v(u(l0))+8))
	Fn31068(m, c+8, ae)
	a = m.M
	Fn31069(m, c, ae)
	a = m.M
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	e = a3
h:
	a4 = *I(p.Add(a, v(u(c))+4))
	if e == a4 {
		goto y
	}
	af = 0
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 148, 4)))
	if a5 == a6 {
		y = af
		goto b
	}
	K = 0
	a7 = *I(p.Add(a, v(u(e))+32))
	if K < a7 {
		y = K
		goto b
	}
	a8 = Fn32028(m, l0, e)
	a = m.M
	if a8 == 0 {
		y = K
		goto b
	}
	a9 = *I(p.Add(a, v(u(e))+128))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 232, 4)))
	y = base.B2i32(a9 != ba)
b:
	z = af
z:
	if z != 208 {
		goto A
	}
	bb = *I(p.Add(a, v(u(c))+12))
	L = bb + 248
	*I(p.Add(a, v(u(c))+12)) = L
	N = *I(p.Add(a, v(u(c))+8))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L-bc != 3968 {
		e = L
		goto h
	}
	*I(p.Add(a, v(u(c))+8)) = N + 4
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	*I(p.Add(a, v(u(c))+12)) = ag
	e = ag
	goto h
t:
	ac = *I(p.Add(a, v(u(l0))+8))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 16, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	ad = aM + aN
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aL+i(u(ad)>>2)&1073741820)), 0, 4)))
	t = aO + ad&15*248
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 36, 1))))
	if aP != 0 {
		goto c
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	if aQ != 3 {
		goto B
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 144, 4)))
	if aR == 3 {
		goto c
	}
B:
	aS = *I(p.Add(a, v(u(f))+16))
	w = 0
C:
	if w == 208 {
		goto c
	}
	x = t + w
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(x+44)), 0, 4)))
	if aT != aS {
		goto d
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(x+52)), 0, 4)))
	aV = *I(p.Add(a, v(u(f))+24))
	if aU != aV {
		goto d
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(x+48)), 0, 4)))
	aX = *I(p.Add(a, v(u(f))+20))
	if aW != aX {
		goto d
	}
	aY = *I(p.Add(a, v(u(f))+28))
	*I(p.Add(a, base.MemoryEA(m, v(u(x+128)), 0, 4))) = aY
d:
	w = w + 104
	goto C
c:
	aZ = Fn31077(m, s)
	a = m.M
	s = aZ
	goto s
D:
	m.G0 = d + 32
	return
y:
	m.G0 = c + 16
	goto D
A:
	O = e + z
	ah = Fn32029(m, l0+28, O+128)
	a = m.M
	if ah == l0+32 {
		goto E
	}
	ai = 0
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(O+44)), 0, 4)))
	if y&base.B2i32(bd == ai) != 0 {
		aj = ai
		goto F
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 24, 4)))
	aj = base.B2i32(be == 1)
F:
	*B(p.Add(a, base.MemoryEA(m, v(u(O+132)), 0, 1))) = b(aj)
E:
	z = z + 104
	goto z
}
func Fn31986(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, am, r, b, an, c, ao, ap, aq, ar, as, at, au, av, aw, ax i
	var e, s, t, w, f, g, x, y, z, A, B, C, E, F, ay, az i
	var h, G, H, J, K, aA, L, aB, N, O, aC, P, aD, Q, R, S i
	var T, U, V, n, W, aE, X, Y, o, Z, aa, aF, q, aG, aH, aI i
	var ab, l, ac, ad, ae, af, ag, j, ah, ai, aj i
	var aJ, aK, ak, al d
	k = 0
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	r = 4
	b = am + r
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	c = an + r
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if ao != ap {
		e = k
		goto a
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if aq != ar {
		e = k
		goto a
	}
	as = *I(p.Add(a, v(u(b))+8))
	at = *I(p.Add(a, v(u(c))+8))
	if as != at {
		e = k
		goto a
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if au != av {
		e = k
		goto a
	}
	aw = *I(p.Add(a, v(u(b))+4))
	ax = *I(p.Add(a, v(u(c))+4))
	e = base.B2i32(aw == ax)
a:
	s = *I(p.Add(a, v(u(l2))+16))
	t = *I(p.Add(a, v(u(l1))+16))
	if e != 0 {
		goto d
	}
	w = 4
	f = t + w
	g = s + w
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if x == y {
		goto e
	}
	h = base.B2i32(x < y)
b:
	return h
d:
	G = 24
	H = t + G
	J = s + G
	K = 0
	aJ = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 16, 8)))
	aK = *D(p.Add(a, base.MemoryEA(m, v(u(J)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(aJ, aK)), d(50)) == K {
		L = K
		goto f
	}
	aA = Fn29690(m, H, J)
	a = m.M
	L = aA
f:
	if L != 0 {
		goto g
	}
	aB = *I(p.Add(a, v(u(l1))+16))
	N = 24
	O = aB + N
	aC = *I(p.Add(a, v(u(l2))+16))
	P = aC + N
	ak = *D(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 8)))
	al = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(ak, al)), d(50)) == 0 {
		goto h
	}
	aD = Fn29607(m, O, P)
	a = m.M
	Q = aD
i:
	return Q
e:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if z != A {
		h = base.B2i32(z < A)
		goto b
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if B != C {
		h = base.B2i32(B < C)
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if E != F {
		h = base.B2i32(E < F)
		goto b
	}
	ay = *I(p.Add(a, v(u(f))+12))
	az = *I(p.Add(a, v(u(g))+12))
	h = base.B2i32(ay < az)
	goto b
g:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	T = *I(p.Add(a, u(l2)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 16, 4)))
	V = T + U
	n = 2
	W = 1073741820
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(S+i(u(V)>>(uint(n)%32))&W)), 0, 4)))
	X = 15
	Y = 248
	o = aE + V&X*Y
	Z = *I(p.Add(a, u(l1)))
	aa = U + Z
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(S+i(u(aa)>>(uint(n)%32))&W)), 0, 4)))
	q = aF + aa&X*Y
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 4)))
	if aG != n {
		goto c
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 4)))
	if aH != 2 {
		goto c
	}
	aI = Fn31996(m, l0, l1, l2)
	a = m.M
	return aI
h:
	Q = base.F64_lt(ak, al)
	goto i
c:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	l = 3
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 144, 4)))
	ad = base.B2i32(ab == l) & base.B2i32(ac == l)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 144, 4)))
	ag = base.B2i32(ae != l) | base.B2i32(af != l)
	if ag != 0 {
		goto j
	}
	if ad == 0 {
		return 1
	}
j:
	if ag&ad != 0 {
		return 0
	}
	j = 1
	ah = base.B2i32(ab == j) & base.B2i32(ac == j)
	ai = base.B2i32(ae != j) | base.B2i32(af != j)
	if ai != 0 {
		goto k
	}
	if ah == 0 {
		aj = j
		goto l
	}
k:
	aj = base.B2i32(u(Z) < u(T)) & (ai&ah ^ 1)
l:
	return aj
}
func Fn32408(m *base.Module, l0 int32) {
	a := m.M
	var ak, d, k, al, n, am, P, A, l, C, an, ao, ap, Q, R, S i
	var aq, o, T, ar, as, at, au, U, g, D, V, E, av, h, aw, F i
	var ax, q, W, ay, az, aA, X, aB, Y, aC, r, Z, aD, aE, aF, aa i
	var aG, G, H, aH, ab, aI, f, aJ, s, aK, ac, aL, aM, aN, ad, aO i
	var t, aP, aQ, aR, aS, w, x, aT, aU, aV, aW, aX, aY, aZ, a0, a1 i
	var a2, c, ae, a3, e, a4, af, a5, a6, K, a7, a8, a9, ba, y, z i
	var bb, L, N, bc, ag, O, ah, ai, bd, be, aj i
	var bf, bg j
	ak = m.G0
	d = ak - 32
	m.G0 = d
	k = l0 + 16
	al = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	Fn32521(m, k, al)
	a = m.M
	*I(p.Add(a, u(k))) = l0 + 20
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 8))) = 0
	n = l0 + 28
	am = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	Fn32522(m, n, am)
	a = m.M
	*I(p.Add(a, u(n))) = l0 + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 8))) = 0
	P = 0
	A = P
	l = P
i:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 20, 4)))
	if u(l) < u(an) {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = 1
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	g = ao
k:
	if g == l0+20 {
		goto l
	}
	D = d + 20
	V = 16
	E = g + 28
	av = m.G0
	h = av - V
	m.G0 = h
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if 0 < aw {
		goto e
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	*I(p.Add(a, u(D))) = F + 1
	*I(p.Add(a, u(E))) = F
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	q = ax
m:
	if q == g+36 {
		goto e
	}
	W = *I(p.Add(a, v(u(l0))+8))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	X = az + aA
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(ay+i(u(X)>>2)&1073741820)), 0, 4)))
	Y = aB + X&15*248
	aC = Fn32513(m, l0, Y)
	a = m.M
	if aC == 0 {
		goto f
	}
	r = 0
n:
	if r == 208 {
		goto f
	}
	Z = Y + r
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(Z+52)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = aD
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(Z+44)), 0, 8)))
	*J(p.Add(a, v(u(h))+4)) = bg
	aE = Fn31568(m, h+4, g+V)
	a = m.M
	if aE == 0 {
		goto o
	}
	Fn32514(m, l0, D, h+4, F)
	a = m.M
o:
	r = r + 104
	goto n
j:
	ap = *I(p.Add(a, v(u(C))+4))
	Q = *I(p.Add(a, v(u(C))+16))
	R = Q + l
	S = *I(p.Add(a, base.MemoryEA(m, v(u(ap+i(u(R)>>2)&1073741820)), 0, 4)))
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(S+R&15*248)), 36, 1))))
	if aq != 0 {
		goto g
	}
	o = 0
p:
	if o == 208 {
		goto g
	}
	T = S + (A+Q)&15*248 + o
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(T+52)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = ar
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(T+44)), 0, 8)))
	*J(p.Add(a, v(u(d))+20)) = bf
	as = Fn32503(m, k, d+20)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*I(p.Add(a, v(u(d))+16)) = l
	Fn31350(m, d+8, as+4, d+16)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	o = o + 104
	goto p
g:
	U = 1
	A = A + U
	l = l + U
	goto i
a:
	return
l:
	aI = *I(p.Add(a, v(u(l0))+16))
	f = aI
q:
	if f == l0+20 {
		goto r
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	s = aJ
s:
	if s != f+36 {
		goto t
	}
	aK = Fn31077(m, f)
	a = m.M
	f = aK
	goto q
u:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if aa == 0 {
		goto v
	}
	aG = Fn31424(m, aa)
	a = m.M
	ab = aG
w:
	g = ab
	goto k
e:
	m.G0 = h + 16
	goto u
f:
	aF = Fn31077(m, q)
	a = m.M
	q = aF
	goto m
v:
	G = g
x:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if G != aH {
		G = H
		goto x
	}
	ab = H
	goto w
r:
	Fn32506(m, l0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn32507(m, l0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = m.G0
	c = a2 - 16
	m.G0 = c
	ae = *I(p.Add(a, v(u(l0))+8))
	Fn31068(m, c+8, ae)
	a = m.M
	Fn31069(m, c, ae)
	a = m.M
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	e = a3
h:
	a4 = *I(p.Add(a, v(u(c))+4))
	if e == a4 {
		goto y
	}
	af = 0
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 148, 4)))
	if a5 == a6 {
		y = af
		goto b
	}
	K = 0
	a7 = *I(p.Add(a, v(u(e))+32))
	if K < a7 {
		y = K
		goto b
	}
	a8 = Fn32519(m, l0, e)
	a = m.M
	if a8 == 0 {
		y = K
		goto b
	}
	a9 = *I(p.Add(a, v(u(e))+128))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 232, 4)))
	y = base.B2i32(a9 != ba)
b:
	z = af
z:
	if z != 208 {
		goto A
	}
	bb = *I(p.Add(a, v(u(c))+12))
	L = bb + 248
	*I(p.Add(a, v(u(c))+12)) = L
	N = *I(p.Add(a, v(u(c))+8))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L-bc != 3968 {
		e = L
		goto h
	}
	*I(p.Add(a, v(u(c))+8)) = N + 4
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	*I(p.Add(a, v(u(c))+12)) = ag
	e = ag
	goto h
t:
	ac = *I(p.Add(a, v(u(l0))+8))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 16, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	ad = aM + aN
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aL+i(u(ad)>>2)&1073741820)), 0, 4)))
	t = aO + ad&15*248
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 36, 1))))
	if aP != 0 {
		goto c
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	if aQ != 3 {
		goto B
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 144, 4)))
	if aR == 3 {
		goto c
	}
B:
	aS = *I(p.Add(a, v(u(f))+16))
	w = 0
C:
	if w == 208 {
		goto c
	}
	x = t + w
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(x+44)), 0, 4)))
	if aT != aS {
		goto d
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(x+52)), 0, 4)))
	aV = *I(p.Add(a, v(u(f))+24))
	if aU != aV {
		goto d
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(x+48)), 0, 4)))
	aX = *I(p.Add(a, v(u(f))+20))
	if aW != aX {
		goto d
	}
	aY = *I(p.Add(a, v(u(f))+28))
	*I(p.Add(a, base.MemoryEA(m, v(u(x+128)), 0, 4))) = aY
d:
	w = w + 104
	goto C
c:
	aZ = Fn31077(m, s)
	a = m.M
	s = aZ
	goto s
D:
	m.G0 = d + 32
	return
y:
	m.G0 = c + 16
	goto D
A:
	O = e + z
	ah = Fn32520(m, l0+28, O+128)
	a = m.M
	if ah == l0+32 {
		goto E
	}
	ai = 0
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(O+44)), 0, 4)))
	if y&base.B2i32(bd == ai) != 0 {
		aj = ai
		goto F
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 24, 4)))
	aj = base.B2i32(be == 1)
F:
	*B(p.Add(a, base.MemoryEA(m, v(u(O+132)), 0, 1))) = b(aj)
E:
	z = z + 104
	goto z
}
func Fn32477(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, am, r, b, an, c, ao, ap, aq, ar, as, at, au, av, aw, ax i
	var e, s, t, w, f, g, x, y, z, A, B, C, E, F, ay, az i
	var h, G, H, J, K, aA, L, aB, N, O, aC, P, aD, Q, R, S i
	var T, U, V, n, W, aE, X, Y, o, Z, aa, aF, q, aG, aH, aI i
	var ab, l, ac, ad, ae, af, ag, j, ah, ai, aj i
	var aJ, aK, ak, al d
	k = 0
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	r = 4
	b = am + r
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	c = an + r
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if ao != ap {
		e = k
		goto a
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if aq != ar {
		e = k
		goto a
	}
	as = *I(p.Add(a, v(u(b))+8))
	at = *I(p.Add(a, v(u(c))+8))
	if as != at {
		e = k
		goto a
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if au != av {
		e = k
		goto a
	}
	aw = *I(p.Add(a, v(u(b))+4))
	ax = *I(p.Add(a, v(u(c))+4))
	e = base.B2i32(aw == ax)
a:
	s = *I(p.Add(a, v(u(l2))+16))
	t = *I(p.Add(a, v(u(l1))+16))
	if e != 0 {
		goto d
	}
	w = 4
	f = t + w
	g = s + w
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if x == y {
		goto e
	}
	h = base.B2i32(x < y)
b:
	return h
d:
	G = 24
	H = t + G
	J = s + G
	K = 0
	aJ = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 16, 8)))
	aK = *D(p.Add(a, base.MemoryEA(m, v(u(J)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(aJ, aK)), d(50)) == K {
		L = K
		goto f
	}
	aA = Fn29690(m, H, J)
	a = m.M
	L = aA
f:
	if L != 0 {
		goto g
	}
	aB = *I(p.Add(a, v(u(l1))+16))
	N = 24
	O = aB + N
	aC = *I(p.Add(a, v(u(l2))+16))
	P = aC + N
	ak = *D(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 8)))
	al = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(ak, al)), d(50)) == 0 {
		goto h
	}
	aD = Fn29607(m, O, P)
	a = m.M
	Q = aD
i:
	return Q
e:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if z != A {
		h = base.B2i32(z < A)
		goto b
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if B != C {
		h = base.B2i32(B < C)
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if E != F {
		h = base.B2i32(E < F)
		goto b
	}
	ay = *I(p.Add(a, v(u(f))+12))
	az = *I(p.Add(a, v(u(g))+12))
	h = base.B2i32(ay < az)
	goto b
g:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	T = *I(p.Add(a, u(l2)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 16, 4)))
	V = T + U
	n = 2
	W = 1073741820
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(S+i(u(V)>>(uint(n)%32))&W)), 0, 4)))
	X = 15
	Y = 248
	o = aE + V&X*Y
	Z = *I(p.Add(a, u(l1)))
	aa = U + Z
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(S+i(u(aa)>>(uint(n)%32))&W)), 0, 4)))
	q = aF + aa&X*Y
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 4)))
	if aG != n {
		goto c
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 4)))
	if aH != 2 {
		goto c
	}
	aI = Fn32487(m, l0, l1, l2)
	a = m.M
	return aI
h:
	Q = base.F64_lt(ak, al)
	goto i
c:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	l = 3
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 144, 4)))
	ad = base.B2i32(ab == l) & base.B2i32(ac == l)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 144, 4)))
	ag = base.B2i32(ae != l) | base.B2i32(af != l)
	if ag != 0 {
		goto j
	}
	if ad == 0 {
		return 1
	}
j:
	if ag&ad != 0 {
		return 0
	}
	j = 1
	ah = base.B2i32(ab == j) & base.B2i32(ac == j)
	ai = base.B2i32(ae != j) | base.B2i32(af != j)
	if ai != 0 {
		goto k
	}
	if ah == 0 {
		aj = j
		goto l
	}
k:
	aj = base.B2i32(u(Z) < u(T)) & (ai&ah ^ 1)
l:
	return aj
}
func Fn32597(m *base.Module, l0 int32) {
	a := m.M
	var ak, d, k, al, n, am, P, A, l, C, an, ao, ap, Q, R, S i
	var aq, o, T, ar, as, at, au, U, g, D, V, E, av, h, aw, F i
	var ax, q, W, ay, az, aA, X, aB, Y, aC, r, Z, aD, aE, aF, aa i
	var aG, G, H, aH, ab, aI, f, aJ, s, aK, ac, aL, aM, aN, ad, aO i
	var t, aP, aQ, aR, aS, w, x, aT, aU, aV, aW, aX, aY, aZ, a0, a1 i
	var a2, c, ae, a3, e, a4, af, a5, a6, K, a7, a8, a9, ba, y, z i
	var bb, L, N, bc, ag, O, ah, ai, bd, be, aj i
	var bf, bg j
	ak = m.G0
	d = ak - 32
	m.G0 = d
	k = l0 + 16
	al = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	Fn32667(m, k, al)
	a = m.M
	*I(p.Add(a, u(k))) = l0 + 20
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 8))) = 0
	n = l0 + 28
	am = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	Fn32668(m, n, am)
	a = m.M
	*I(p.Add(a, u(n))) = l0 + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 8))) = 0
	P = 0
	A = P
	l = P
i:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 20, 4)))
	if u(l) < u(an) {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = 1
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	g = ao
k:
	if g == l0+20 {
		goto l
	}
	D = d + 20
	V = 16
	E = g + 28
	av = m.G0
	h = av - V
	m.G0 = h
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if 0 < aw {
		goto e
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	*I(p.Add(a, u(D))) = F + 1
	*I(p.Add(a, u(E))) = F
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	q = ax
m:
	if q == g+36 {
		goto e
	}
	W = *I(p.Add(a, v(u(l0))+8))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	X = az + aA
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(ay+i(u(X)>>2)&1073741820)), 0, 4)))
	Y = aB + X&15*248
	aC = Fn32659(m, l0, Y)
	a = m.M
	if aC == 0 {
		goto f
	}
	r = 0
n:
	if r == 208 {
		goto f
	}
	Z = Y + r
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(Z+52)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = aD
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(Z+44)), 0, 8)))
	*J(p.Add(a, v(u(h))+4)) = bg
	aE = Fn31568(m, h+4, g+V)
	a = m.M
	if aE == 0 {
		goto o
	}
	Fn32660(m, l0, D, h+4, F)
	a = m.M
o:
	r = r + 104
	goto n
j:
	ap = *I(p.Add(a, v(u(C))+4))
	Q = *I(p.Add(a, v(u(C))+16))
	R = Q + l
	S = *I(p.Add(a, base.MemoryEA(m, v(u(ap+i(u(R)>>2)&1073741820)), 0, 4)))
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(S+R&15*248)), 36, 1))))
	if aq != 0 {
		goto g
	}
	o = 0
p:
	if o == 208 {
		goto g
	}
	T = S + (A+Q)&15*248 + o
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(T+52)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = ar
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(T+44)), 0, 8)))
	*J(p.Add(a, v(u(d))+20)) = bf
	as = Fn32649(m, k, d+20)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*I(p.Add(a, v(u(d))+16)) = l
	Fn31350(m, d+8, as+4, d+16)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	o = o + 104
	goto p
g:
	U = 1
	A = A + U
	l = l + U
	goto i
a:
	return
l:
	aI = *I(p.Add(a, v(u(l0))+16))
	f = aI
q:
	if f == l0+20 {
		goto r
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	s = aJ
s:
	if s != f+36 {
		goto t
	}
	aK = Fn31077(m, f)
	a = m.M
	f = aK
	goto q
u:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if aa == 0 {
		goto v
	}
	aG = Fn31424(m, aa)
	a = m.M
	ab = aG
w:
	g = ab
	goto k
e:
	m.G0 = h + 16
	goto u
f:
	aF = Fn31077(m, q)
	a = m.M
	q = aF
	goto m
v:
	G = g
x:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if G != aH {
		G = H
		goto x
	}
	ab = H
	goto w
r:
	Fn32652(m, l0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn32653(m, l0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = m.G0
	c = a2 - 16
	m.G0 = c
	ae = *I(p.Add(a, v(u(l0))+8))
	Fn31068(m, c+8, ae)
	a = m.M
	Fn31069(m, c, ae)
	a = m.M
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	e = a3
h:
	a4 = *I(p.Add(a, v(u(c))+4))
	if e == a4 {
		goto y
	}
	af = 0
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 148, 4)))
	if a5 == a6 {
		y = af
		goto b
	}
	K = 0
	a7 = *I(p.Add(a, v(u(e))+32))
	if K < a7 {
		y = K
		goto b
	}
	a8 = Fn32665(m, l0, e)
	a = m.M
	if a8 == 0 {
		y = K
		goto b
	}
	a9 = *I(p.Add(a, v(u(e))+128))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 232, 4)))
	y = base.B2i32(a9 != ba)
b:
	z = af
z:
	if z != 208 {
		goto A
	}
	bb = *I(p.Add(a, v(u(c))+12))
	L = bb + 248
	*I(p.Add(a, v(u(c))+12)) = L
	N = *I(p.Add(a, v(u(c))+8))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L-bc != 3968 {
		e = L
		goto h
	}
	*I(p.Add(a, v(u(c))+8)) = N + 4
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	*I(p.Add(a, v(u(c))+12)) = ag
	e = ag
	goto h
t:
	ac = *I(p.Add(a, v(u(l0))+8))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 16, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	ad = aM + aN
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aL+i(u(ad)>>2)&1073741820)), 0, 4)))
	t = aO + ad&15*248
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 36, 1))))
	if aP != 0 {
		goto c
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	if aQ != 3 {
		goto B
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 144, 4)))
	if aR == 3 {
		goto c
	}
B:
	aS = *I(p.Add(a, v(u(f))+16))
	w = 0
C:
	if w == 208 {
		goto c
	}
	x = t + w
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(x+44)), 0, 4)))
	if aT != aS {
		goto d
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(x+52)), 0, 4)))
	aV = *I(p.Add(a, v(u(f))+24))
	if aU != aV {
		goto d
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(x+48)), 0, 4)))
	aX = *I(p.Add(a, v(u(f))+20))
	if aW != aX {
		goto d
	}
	aY = *I(p.Add(a, v(u(f))+28))
	*I(p.Add(a, base.MemoryEA(m, v(u(x+128)), 0, 4))) = aY
d:
	w = w + 104
	goto C
c:
	aZ = Fn31077(m, s)
	a = m.M
	s = aZ
	goto s
D:
	m.G0 = d + 32
	return
y:
	m.G0 = c + 16
	goto D
A:
	O = e + z
	ah = Fn32666(m, l0+28, O+128)
	a = m.M
	if ah == l0+32 {
		goto E
	}
	ai = 0
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(O+44)), 0, 4)))
	if y&base.B2i32(bd == ai) != 0 {
		aj = ai
		goto F
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 24, 4)))
	aj = base.B2i32(be == 1)
F:
	*B(p.Add(a, base.MemoryEA(m, v(u(O+132)), 0, 1))) = b(aj)
E:
	z = z + 104
	goto z
}
func Fn32624(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, am, r, b, an, c, ao, ap, aq, ar, as, at, au, av, aw, ax i
	var e, s, t, w, f, g, x, y, z, A, B, C, E, F, ay, az i
	var h, G, H, J, K, aA, L, aB, N, O, aC, P, aD, Q, R, S i
	var T, U, V, n, W, aE, X, Y, o, Z, aa, aF, q, aG, aH, aI i
	var ab, l, ac, ad, ae, af, ag, j, ah, ai, aj i
	var aJ, aK, ak, al d
	k = 0
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	r = 4
	b = am + r
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	c = an + r
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if ao != ap {
		e = k
		goto a
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if aq != ar {
		e = k
		goto a
	}
	as = *I(p.Add(a, v(u(b))+8))
	at = *I(p.Add(a, v(u(c))+8))
	if as != at {
		e = k
		goto a
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if au != av {
		e = k
		goto a
	}
	aw = *I(p.Add(a, v(u(b))+4))
	ax = *I(p.Add(a, v(u(c))+4))
	e = base.B2i32(aw == ax)
a:
	s = *I(p.Add(a, v(u(l2))+16))
	t = *I(p.Add(a, v(u(l1))+16))
	if e != 0 {
		goto d
	}
	w = 4
	f = t + w
	g = s + w
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if x == y {
		goto e
	}
	h = base.B2i32(x < y)
b:
	return h
d:
	G = 24
	H = t + G
	J = s + G
	K = 0
	aJ = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 16, 8)))
	aK = *D(p.Add(a, base.MemoryEA(m, v(u(J)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(aJ, aK)), d(50)) == K {
		L = K
		goto f
	}
	aA = Fn29690(m, H, J)
	a = m.M
	L = aA
f:
	if L != 0 {
		goto g
	}
	aB = *I(p.Add(a, v(u(l1))+16))
	N = 24
	O = aB + N
	aC = *I(p.Add(a, v(u(l2))+16))
	P = aC + N
	ak = *D(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 8)))
	al = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(ak, al)), d(50)) == 0 {
		goto h
	}
	aD = Fn29607(m, O, P)
	a = m.M
	Q = aD
i:
	return Q
e:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if z != A {
		h = base.B2i32(z < A)
		goto b
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if B != C {
		h = base.B2i32(B < C)
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if E != F {
		h = base.B2i32(E < F)
		goto b
	}
	ay = *I(p.Add(a, v(u(f))+12))
	az = *I(p.Add(a, v(u(g))+12))
	h = base.B2i32(ay < az)
	goto b
g:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	T = *I(p.Add(a, u(l2)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 16, 4)))
	V = T + U
	n = 2
	W = 1073741820
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(S+i(u(V)>>(uint(n)%32))&W)), 0, 4)))
	X = 15
	Y = 248
	o = aE + V&X*Y
	Z = *I(p.Add(a, u(l1)))
	aa = U + Z
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(S+i(u(aa)>>(uint(n)%32))&W)), 0, 4)))
	q = aF + aa&X*Y
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 4)))
	if aG != n {
		goto c
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 4)))
	if aH != 2 {
		goto c
	}
	aI = Fn32634(m, l0, l1, l2)
	a = m.M
	return aI
h:
	Q = base.F64_lt(ak, al)
	goto i
c:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	l = 3
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 144, 4)))
	ad = base.B2i32(ab == l) & base.B2i32(ac == l)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 144, 4)))
	ag = base.B2i32(ae != l) | base.B2i32(af != l)
	if ag != 0 {
		goto j
	}
	if ad == 0 {
		return 1
	}
j:
	if ag&ad != 0 {
		return 0
	}
	j = 1
	ah = base.B2i32(ab == j) & base.B2i32(ac == j)
	ai = base.B2i32(ae != j) | base.B2i32(af != j)
	if ai != 0 {
		goto k
	}
	if ah == 0 {
		aj = j
		goto l
	}
k:
	aj = base.B2i32(u(Z) < u(T)) & (ai&ah ^ 1)
l:
	return aj
}
func Fn32942(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var g, h, k, l, d, n, o, q, C, D, E, F, G, H, r, K i
	var L, N, O, b, c, s, P, Q, R, e, S, T, U, V, W, X i
	var f, Y, t, w, x, Z, y, z, aa, A, B i
	var ab, ac, ad, ae, af, ag, ah, ai j
	_, _, _, _ = S, Y, Z, aa
	g = Fn29606(m, l3+80, l3+136)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 6
	h = 16
	k = 24
	l = l3 + g*k
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(l+k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+h)), 0, 8))) = ab
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(l+h)), 0, 8)))
	*J(p.Add(a, v(u(l2))+8)) = ac
	d = l3 + g*56
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 64, 8))) = ad
	n = 72
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(d+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+n)), 0, 8))) = ae
	af = *J(p.Add(a, base.MemoryEA(m, v(u(d+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+80)), 0, 8))) = af
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 128, 8))) = ag
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(d+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+136)), 0, 8))) = ah
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(d+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+144)), 0, 8))) = ai
	o = 0
	q = Fn32994(m, l0)
	a = m.M
	C = base.B2i32(q == 2)
	if q == 2 {
		b = o
		c = o
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4)))
	F = Fn32971(m, l5)
	a = m.M
	G = Fn32970(m, l5)
	a = m.M
	H = Fn30039(m, l5, E, F, G)
	a = m.M
	r = *I(p.Add(a, v(u(l5))+16))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	N = Fn32970(m, l5)
	a = m.M
	O = Fn30039(m, l5, K, L, N)
	a = m.M
	b = H
	c = O
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	R = Fn32971(m, l5)
	a = m.M
	e = Fn30039(m, l5, P, Q, R)
	a = m.M
	S = base.B2i32(c != e)
	if c != e {
		goto a
	}
	if C^1 == 0 {
		goto a
	}
	T = *I(p.Add(a, v(u(l5))+16))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	V = Fn32970(m, l5)
	a = m.M
	W = Fn32971(m, l5)
	a = m.M
	X = Fn30039(m, l5, U, V, W)
	a = m.M
	if X*b != -1 {
		goto a
	}
	f = 1
	Y = base.B2i32(b == f)
	if b == f {
		goto d
	}
	t = f
e:
	*I(p.Add(a, v(u(l2))+104)) = t
	if b == f {
		goto f
	}
	w = 2
g:
	*I(p.Add(a, v(u(l2))+40)) = w
	return
a:
	if b != 0 {
		goto b
	}
	if c != e {
		goto b
	}
	x = 4
	*I(p.Add(a, v(u(l2))+104)) = x
	*I(p.Add(a, v(u(l2))+40)) = x
	return
d:
	t = 2
	goto e
f:
	w = 1
	goto g
b:
	if e*c == -1 {
		goto h
	}
	Z = base.B2i32(b == -1)
	if b == -1 {
		goto i
	}
	y = 2
j:
	*I(p.Add(a, v(u(l2))+104)) = y
	if b == -1 {
		goto k
	}
	z = 1
l:
	*I(p.Add(a, v(u(l2))+40)) = z
	return
h:
	aa = base.B2i32(c == -1)
	if c == -1 {
		goto m
	}
	A = 2
n:
	*I(p.Add(a, v(u(l2))+104)) = A
	if c == -1 {
		goto o
	}
	B = 1
p:
	*I(p.Add(a, v(u(l2))+40)) = B
	return
i:
	y = 1
	goto j
k:
	z = 2
	goto l
m:
	A = 1
	goto n
o:
	B = 2
	goto p
}
func Fn32955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, b, c, g, G, e, q, f, r, s, h, t, w i
	var H, K, x, L, N, O, P, Q, R, S, T, U j
	var y, k, z, V, l, W, A, B, n, C, X, o, Y, E d
	F = m.G0
	b = F - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = l1
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*J(p.Add(a, v(u(l0))+8)) = H
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l2+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = K
	c = l0 + 64
	g = 0
	for {
		if g == 8 {
			break
		}
		G = *I(p.Add(a, base.MemoryEA(m, v(u(l3+36+g)), 0, 4)))
		switch G + 1 {
		case 0:
			f = b + 8
			r = b + 16
			*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = 4607182418800017408
			*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
			B = d(0)
			n = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
			if base.F64_lt(n, B) == 0 {
				o = n
			} else {
				C = base.F64_neg(n)
				*D(p.Add(a, v(u(f))+8)) = C
				X = *D(p.Add(a, u(f)))
				*D(p.Add(a, u(f))) = base.F64_neg(X)
				o = C
			}
			if base.F64_eq(o, d(0)) != 0 {
				E = B
			} else {
				Y = *D(p.Add(a, u(f)))
				E = base.F64_div(base.F64_mul(Y, d(1e+06)), o)
			}
			*D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = E
			P = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = P
			Q = *J(p.Add(a, u(r)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = Q
			R = *J(p.Add(a, v(u(b))+8))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = R
		default:
			if g != 0 {
				s = 80
			} else {
				s = 56
			}
			h = l2 + s
			S = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = S
			t = 16
			T = *J(p.Add(a, base.MemoryEA(m, v(u(h+t)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+t)), 0, 8))) = T
			w = 8
			U = *J(p.Add(a, base.MemoryEA(m, v(u(h+w)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+w)), 0, 8))) = U
		case 2:
			e = b + 8
			q = b + 16
			x = 4607182418800017408
			*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = x
			*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = x
			y = d(0)
			k = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
			if base.F64_lt(k, y) == 0 {
				l = k
			} else {
				z = base.F64_neg(k)
				*D(p.Add(a, v(u(e))+8)) = z
				V = *D(p.Add(a, u(e)))
				*D(p.Add(a, u(e))) = base.F64_neg(V)
				l = z
			}
			if base.F64_eq(l, d(0)) != 0 {
				A = y
			} else {
				W = *D(p.Add(a, u(e)))
				A = base.F64_div(base.F64_mul(W, d(1e+06)), l)
			}
			*D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = A
			L = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = L
			N = *J(p.Add(a, u(q)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = N
			O = *J(p.Add(a, v(u(b))+8))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = O
		}
		c = c + 64
		g = g + 4
		continue
		break
	}
	m.G0 = b + 32
	return
}
func Fn33112(m *base.Module, l0 int32) {
	a := m.M
	var ak, d, k, al, n, am, P, A, l, C, an, ao, ap, Q, R, S i
	var aq, o, T, ar, as, at, au, U, g, D, V, E, av, h, aw, F i
	var ax, q, W, ay, az, aA, X, aB, Y, aC, r, Z, aD, aE, aF, aa i
	var aG, G, H, aH, ab, aI, f, aJ, s, aK, ac, aL, aM, aN, ad, aO i
	var t, aP, aQ, aR, aS, w, x, aT, aU, aV, aW, aX, aY, aZ, a0, a1 i
	var a2, c, ae, a3, e, a4, af, a5, a6, K, a7, a8, a9, ba, y, z i
	var bb, L, N, bc, ag, O, ah, ai, bd, be, aj i
	var bf, bg j
	ak = m.G0
	d = ak - 32
	m.G0 = d
	k = l0 + 16
	al = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	Fn33513(m, k, al)
	a = m.M
	*I(p.Add(a, u(k))) = l0 + 20
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 8))) = 0
	n = l0 + 28
	am = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	Fn33514(m, n, am)
	a = m.M
	*I(p.Add(a, u(n))) = l0 + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 8))) = 0
	P = 0
	A = P
	l = P
i:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 20, 4)))
	if u(l) < u(an) {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = 1
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	g = ao
k:
	if g == l0+20 {
		goto l
	}
	D = d + 20
	V = 16
	E = g + 28
	av = m.G0
	h = av - V
	m.G0 = h
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if 0 < aw {
		goto e
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	*I(p.Add(a, u(D))) = F + 1
	*I(p.Add(a, u(E))) = F
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	q = ax
m:
	if q == g+36 {
		goto e
	}
	W = *I(p.Add(a, v(u(l0))+8))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	X = az + aA
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(ay+i(u(X)>>2)&1073741820)), 0, 4)))
	Y = aB + X&15*248
	aC = Fn33505(m, l0, Y)
	a = m.M
	if aC == 0 {
		goto f
	}
	r = 0
n:
	if r == 208 {
		goto f
	}
	Z = Y + r
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(Z+52)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = aD
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(Z+44)), 0, 8)))
	*J(p.Add(a, v(u(h))+4)) = bg
	aE = Fn31568(m, h+4, g+V)
	a = m.M
	if aE == 0 {
		goto o
	}
	Fn33506(m, l0, D, h+4, F)
	a = m.M
o:
	r = r + 104
	goto n
j:
	ap = *I(p.Add(a, v(u(C))+4))
	Q = *I(p.Add(a, v(u(C))+16))
	R = Q + l
	S = *I(p.Add(a, base.MemoryEA(m, v(u(ap+i(u(R)>>2)&1073741820)), 0, 4)))
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(S+R&15*248)), 36, 1))))
	if aq != 0 {
		goto g
	}
	o = 0
p:
	if o == 208 {
		goto g
	}
	T = S + (A+Q)&15*248 + o
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(T+52)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = ar
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(T+44)), 0, 8)))
	*J(p.Add(a, v(u(d))+20)) = bf
	as = Fn33495(m, k, d+20)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*I(p.Add(a, v(u(d))+16)) = l
	Fn31350(m, d+8, as+4, d+16)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	o = o + 104
	goto p
g:
	U = 1
	A = A + U
	l = l + U
	goto i
a:
	return
l:
	aI = *I(p.Add(a, v(u(l0))+16))
	f = aI
q:
	if f == l0+20 {
		goto r
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	s = aJ
s:
	if s != f+36 {
		goto t
	}
	aK = Fn31077(m, f)
	a = m.M
	f = aK
	goto q
u:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if aa == 0 {
		goto v
	}
	aG = Fn31424(m, aa)
	a = m.M
	ab = aG
w:
	g = ab
	goto k
e:
	m.G0 = h + 16
	goto u
f:
	aF = Fn31077(m, q)
	a = m.M
	q = aF
	goto m
v:
	G = g
x:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if G != aH {
		G = H
		goto x
	}
	ab = H
	goto w
r:
	Fn33498(m, l0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn33499(m, l0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = m.G0
	c = a2 - 16
	m.G0 = c
	ae = *I(p.Add(a, v(u(l0))+8))
	Fn33102(m, c+8, ae)
	a = m.M
	Fn33103(m, c, ae)
	a = m.M
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	e = a3
h:
	a4 = *I(p.Add(a, v(u(c))+4))
	if e == a4 {
		goto y
	}
	af = 0
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 148, 4)))
	if a5 == a6 {
		y = af
		goto b
	}
	K = 0
	a7 = *I(p.Add(a, v(u(e))+32))
	if K < a7 {
		y = K
		goto b
	}
	a8 = Fn33511(m, l0, e)
	a = m.M
	if a8 == 0 {
		y = K
		goto b
	}
	a9 = *I(p.Add(a, v(u(e))+128))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 232, 4)))
	y = base.B2i32(a9 != ba)
b:
	z = af
z:
	if z != 208 {
		goto A
	}
	bb = *I(p.Add(a, v(u(c))+12))
	L = bb + 248
	*I(p.Add(a, v(u(c))+12)) = L
	N = *I(p.Add(a, v(u(c))+8))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L-bc != 3968 {
		e = L
		goto h
	}
	*I(p.Add(a, v(u(c))+8)) = N + 4
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	*I(p.Add(a, v(u(c))+12)) = ag
	e = ag
	goto h
t:
	ac = *I(p.Add(a, v(u(l0))+8))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 16, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	ad = aM + aN
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aL+i(u(ad)>>2)&1073741820)), 0, 4)))
	t = aO + ad&15*248
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 36, 1))))
	if aP != 0 {
		goto c
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	if aQ != 3 {
		goto B
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 144, 4)))
	if aR == 3 {
		goto c
	}
B:
	aS = *I(p.Add(a, v(u(f))+16))
	w = 0
C:
	if w == 208 {
		goto c
	}
	x = t + w
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(x+44)), 0, 4)))
	if aT != aS {
		goto d
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(x+52)), 0, 4)))
	aV = *I(p.Add(a, v(u(f))+24))
	if aU != aV {
		goto d
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(x+48)), 0, 4)))
	aX = *I(p.Add(a, v(u(f))+20))
	if aW != aX {
		goto d
	}
	aY = *I(p.Add(a, v(u(f))+28))
	*I(p.Add(a, base.MemoryEA(m, v(u(x+128)), 0, 4))) = aY
d:
	w = w + 104
	goto C
c:
	aZ = Fn31077(m, s)
	a = m.M
	s = aZ
	goto s
D:
	m.G0 = d + 32
	return
y:
	m.G0 = c + 16
	goto D
A:
	O = e + z
	ah = Fn33512(m, l0+28, O+128)
	a = m.M
	if ah == l0+32 {
		goto E
	}
	ai = 0
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(O+44)), 0, 4)))
	if y&base.B2i32(bd == ai) != 0 {
		aj = ai
		goto F
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 24, 4)))
	aj = base.B2i32(be == 1)
F:
	*B(p.Add(a, base.MemoryEA(m, v(u(O+132)), 0, 1))) = b(aj)
E:
	z = z + 104
	goto z
}
func Fn33175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, b, c, g, G, e, q, f, r, s, h, t, w i
	var H, K, x, L, N, O, P, Q, R, S, T, U j
	var y, k, z, V, l, W, A, B, n, C, X, o, Y, E d
	F = m.G0
	b = F - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = l1
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*J(p.Add(a, v(u(l0))+8)) = H
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l2+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = K
	c = l0 + 64
	g = 0
	for {
		if g == 8 {
			break
		}
		G = *I(p.Add(a, base.MemoryEA(m, v(u(l3+36+g)), 0, 4)))
		switch G + 1 {
		case 0:
			f = b + 8
			r = b + 16
			*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = 4607182418800017408
			*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
			B = d(0)
			n = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
			if base.F64_lt(n, B) == 0 {
				o = n
			} else {
				C = base.F64_neg(n)
				*D(p.Add(a, v(u(f))+8)) = C
				X = *D(p.Add(a, u(f)))
				*D(p.Add(a, u(f))) = base.F64_neg(X)
				o = C
			}
			if base.F64_eq(o, d(0)) != 0 {
				E = B
			} else {
				Y = *D(p.Add(a, u(f)))
				E = base.F64_div(base.F64_mul(Y, d(1e+06)), o)
			}
			*D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = E
			P = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = P
			Q = *J(p.Add(a, u(r)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = Q
			R = *J(p.Add(a, v(u(b))+8))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = R
		default:
			if g != 0 {
				s = 80
			} else {
				s = 56
			}
			h = l2 + s
			S = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = S
			t = 16
			T = *J(p.Add(a, base.MemoryEA(m, v(u(h+t)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+t)), 0, 8))) = T
			w = 8
			U = *J(p.Add(a, base.MemoryEA(m, v(u(h+w)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+w)), 0, 8))) = U
		case 2:
			e = b + 8
			q = b + 16
			x = 4607182418800017408
			*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = x
			*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = x
			y = d(0)
			k = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
			if base.F64_lt(k, y) == 0 {
				l = k
			} else {
				z = base.F64_neg(k)
				*D(p.Add(a, v(u(e))+8)) = z
				V = *D(p.Add(a, u(e)))
				*D(p.Add(a, u(e))) = base.F64_neg(V)
				l = z
			}
			if base.F64_eq(l, d(0)) != 0 {
				A = y
			} else {
				W = *D(p.Add(a, u(e)))
				A = base.F64_div(base.F64_mul(W, d(1e+06)), l)
			}
			*D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = A
			L = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = L
			N = *J(p.Add(a, u(q)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = N
			O = *J(p.Add(a, v(u(b))+8))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = O
		}
		c = c + 104
		g = g + 4
		continue
		break
	}
	m.G0 = b + 32
	return
}
func Fn33420(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, am, r, b, an, c, ao, ap, aq, ar, as, at, au, av, aw, ax i
	var e, s, t, w, f, g, x, y, z, A, B, C, E, F, ay, az i
	var h, G, H, J, K, aA, L, aB, N, O, aC, P, aD, Q, R, S i
	var T, U, V, n, W, aE, X, Y, o, Z, aa, aF, q, aG, aH, aI i
	var ab, l, ac, ad, ae, af, ag, j, ah, ai, aj i
	var aJ, aK, ak, al d
	k = 0
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	r = 4
	b = am + r
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	c = an + r
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if ao != ap {
		e = k
		goto a
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if aq != ar {
		e = k
		goto a
	}
	as = *I(p.Add(a, v(u(b))+8))
	at = *I(p.Add(a, v(u(c))+8))
	if as != at {
		e = k
		goto a
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if au != av {
		e = k
		goto a
	}
	aw = *I(p.Add(a, v(u(b))+4))
	ax = *I(p.Add(a, v(u(c))+4))
	e = base.B2i32(aw == ax)
a:
	s = *I(p.Add(a, v(u(l2))+16))
	t = *I(p.Add(a, v(u(l1))+16))
	if e != 0 {
		goto d
	}
	w = 4
	f = t + w
	g = s + w
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if x == y {
		goto e
	}
	h = base.B2i32(x < y)
b:
	return h
d:
	G = 24
	H = t + G
	J = s + G
	K = 0
	aJ = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 16, 8)))
	aK = *D(p.Add(a, base.MemoryEA(m, v(u(J)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(aJ, aK)), d(50)) == K {
		L = K
		goto f
	}
	aA = Fn29690(m, H, J)
	a = m.M
	L = aA
f:
	if L != 0 {
		goto g
	}
	aB = *I(p.Add(a, v(u(l1))+16))
	N = 24
	O = aB + N
	aC = *I(p.Add(a, v(u(l2))+16))
	P = aC + N
	ak = *D(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 8)))
	al = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(ak, al)), d(50)) == 0 {
		goto h
	}
	aD = Fn29607(m, O, P)
	a = m.M
	Q = aD
i:
	return Q
e:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if z != A {
		h = base.B2i32(z < A)
		goto b
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if B != C {
		h = base.B2i32(B < C)
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if E != F {
		h = base.B2i32(E < F)
		goto b
	}
	ay = *I(p.Add(a, v(u(f))+12))
	az = *I(p.Add(a, v(u(g))+12))
	h = base.B2i32(ay < az)
	goto b
g:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	T = *I(p.Add(a, u(l2)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 16, 4)))
	V = T + U
	n = 2
	W = 1073741820
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(S+i(u(V)>>(uint(n)%32))&W)), 0, 4)))
	X = 15
	Y = 248
	o = aE + V&X*Y
	Z = *I(p.Add(a, u(l1)))
	aa = U + Z
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(S+i(u(aa)>>(uint(n)%32))&W)), 0, 4)))
	q = aF + aa&X*Y
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 4)))
	if aG != n {
		goto c
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 4)))
	if aH != 2 {
		goto c
	}
	aI = Fn33430(m, l0, l1, l2)
	a = m.M
	return aI
h:
	Q = base.F64_lt(ak, al)
	goto i
c:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	l = 3
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 144, 4)))
	ad = base.B2i32(ab == l) & base.B2i32(ac == l)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 144, 4)))
	ag = base.B2i32(ae != l) | base.B2i32(af != l)
	if ag != 0 {
		goto j
	}
	if ad == 0 {
		return 1
	}
j:
	if ag&ad != 0 {
		return 0
	}
	j = 1
	ah = base.B2i32(ab == j) & base.B2i32(ac == j)
	ai = base.B2i32(ae != j) | base.B2i32(af != j)
	if ai != 0 {
		goto k
	}
	if ah == 0 {
		aj = j
		goto l
	}
k:
	aj = base.B2i32(u(Z) < u(T)) & (ai&ah ^ 1)
l:
	return aj
}
func Fn33671(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, b, c, g, G, e, q, f, r, s, h, t, w i
	var H, K, x, L, N, O, P, Q, R, S, T, U j
	var y, k, z, V, l, W, A, B, n, C, X, o, Y, E d
	F = m.G0
	b = F - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = l1
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*J(p.Add(a, v(u(l0))+8)) = H
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l2+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = K
	c = l0 + 64
	g = 0
	for {
		if g == 8 {
			break
		}
		G = *I(p.Add(a, base.MemoryEA(m, v(u(l3+36+g)), 0, 4)))
		switch G + 1 {
		case 0:
			f = b + 8
			r = b + 16
			*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = 4607182418800017408
			*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
			B = d(0)
			n = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
			if base.F64_lt(n, B) == 0 {
				o = n
			} else {
				C = base.F64_neg(n)
				*D(p.Add(a, v(u(f))+8)) = C
				X = *D(p.Add(a, u(f)))
				*D(p.Add(a, u(f))) = base.F64_neg(X)
				o = C
			}
			if base.F64_eq(o, d(0)) != 0 {
				E = B
			} else {
				Y = *D(p.Add(a, u(f)))
				E = base.F64_div(base.F64_mul(Y, d(1e+06)), o)
			}
			*D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = E
			P = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = P
			Q = *J(p.Add(a, u(r)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = Q
			R = *J(p.Add(a, v(u(b))+8))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = R
		default:
			if g != 0 {
				s = 80
			} else {
				s = 56
			}
			h = l2 + s
			S = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = S
			t = 16
			T = *J(p.Add(a, base.MemoryEA(m, v(u(h+t)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+t)), 0, 8))) = T
			w = 8
			U = *J(p.Add(a, base.MemoryEA(m, v(u(h+w)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+w)), 0, 8))) = U
		case 2:
			e = b + 8
			q = b + 16
			x = 4607182418800017408
			*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = x
			*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = x
			y = d(0)
			k = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
			if base.F64_lt(k, y) == 0 {
				l = k
			} else {
				z = base.F64_neg(k)
				*D(p.Add(a, v(u(e))+8)) = z
				V = *D(p.Add(a, u(e)))
				*D(p.Add(a, u(e))) = base.F64_neg(V)
				l = z
			}
			if base.F64_eq(l, d(0)) != 0 {
				A = y
			} else {
				W = *D(p.Add(a, u(e)))
				A = base.F64_div(base.F64_mul(W, d(1e+06)), l)
			}
			*D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = A
			L = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = L
			N = *J(p.Add(a, u(q)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = N
			O = *J(p.Add(a, v(u(b))+8))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = O
		}
		c = c + 56
		g = g + 4
		continue
		break
	}
	m.G0 = b + 32
	return
}
func Fn33884(m *base.Module, l0 int32) {
	a := m.M
	var ak, d, k, al, n, am, P, A, l, C, an, ao, ap, Q, R, S i
	var aq, o, T, ar, as, at, au, U, g, D, V, E, av, h, aw, F i
	var ax, q, W, ay, az, aA, X, aB, Y, aC, r, Z, aD, aE, aF, aa i
	var aG, G, H, aH, ab, aI, f, aJ, s, aK, ac, aL, aM, aN, ad, aO i
	var t, aP, aQ, aR, aS, w, x, aT, aU, aV, aW, aX, aY, aZ, a0, a1 i
	var a2, c, ae, a3, e, a4, af, a5, a6, K, a7, a8, a9, ba, y, z i
	var bb, L, N, bc, ag, O, ah, ai, bd, be, aj i
	var bf, bg j
	ak = m.G0
	d = ak - 32
	m.G0 = d
	k = l0 + 16
	al = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	Fn33980(m, k, al)
	a = m.M
	*I(p.Add(a, u(k))) = l0 + 20
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 8))) = 0
	n = l0 + 28
	am = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	Fn33981(m, n, am)
	a = m.M
	*I(p.Add(a, u(n))) = l0 + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 8))) = 0
	P = 0
	A = P
	l = P
i:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 20, 4)))
	if u(l) < u(an) {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = 1
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	g = ao
k:
	if g == l0+20 {
		goto l
	}
	D = d + 20
	V = 16
	E = g + 28
	av = m.G0
	h = av - V
	m.G0 = h
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if 0 < aw {
		goto e
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	*I(p.Add(a, u(D))) = F + 1
	*I(p.Add(a, u(E))) = F
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	q = ax
m:
	if q == g+36 {
		goto e
	}
	W = *I(p.Add(a, v(u(l0))+8))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	X = az + aA
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(ay+i(u(X)>>2)&1073741820)), 0, 4)))
	Y = aB + X&15*248
	aC = Fn33972(m, l0, Y)
	a = m.M
	if aC == 0 {
		goto f
	}
	r = 0
n:
	if r == 208 {
		goto f
	}
	Z = Y + r
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(Z+52)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = aD
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(Z+44)), 0, 8)))
	*J(p.Add(a, v(u(h))+4)) = bg
	aE = Fn31568(m, h+4, g+V)
	a = m.M
	if aE == 0 {
		goto o
	}
	Fn33973(m, l0, D, h+4, F)
	a = m.M
o:
	r = r + 104
	goto n
j:
	ap = *I(p.Add(a, v(u(C))+4))
	Q = *I(p.Add(a, v(u(C))+16))
	R = Q + l
	S = *I(p.Add(a, base.MemoryEA(m, v(u(ap+i(u(R)>>2)&1073741820)), 0, 4)))
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(S+R&15*248)), 36, 1))))
	if aq != 0 {
		goto g
	}
	o = 0
p:
	if o == 208 {
		goto g
	}
	T = S + (A+Q)&15*248 + o
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(T+52)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = ar
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(T+44)), 0, 8)))
	*J(p.Add(a, v(u(d))+20)) = bf
	as = Fn33962(m, k, d+20)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*I(p.Add(a, v(u(d))+16)) = l
	Fn31350(m, d+8, as+4, d+16)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	o = o + 104
	goto p
g:
	U = 1
	A = A + U
	l = l + U
	goto i
a:
	return
l:
	aI = *I(p.Add(a, v(u(l0))+16))
	f = aI
q:
	if f == l0+20 {
		goto r
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	s = aJ
s:
	if s != f+36 {
		goto t
	}
	aK = Fn31077(m, f)
	a = m.M
	f = aK
	goto q
u:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if aa == 0 {
		goto v
	}
	aG = Fn31424(m, aa)
	a = m.M
	ab = aG
w:
	g = ab
	goto k
e:
	m.G0 = h + 16
	goto u
f:
	aF = Fn31077(m, q)
	a = m.M
	q = aF
	goto m
v:
	G = g
x:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if G != aH {
		G = H
		goto x
	}
	ab = H
	goto w
r:
	Fn33965(m, l0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn33966(m, l0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = m.G0
	c = a2 - 16
	m.G0 = c
	ae = *I(p.Add(a, v(u(l0))+8))
	Fn33102(m, c+8, ae)
	a = m.M
	Fn33103(m, c, ae)
	a = m.M
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	e = a3
h:
	a4 = *I(p.Add(a, v(u(c))+4))
	if e == a4 {
		goto y
	}
	af = 0
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 148, 4)))
	if a5 == a6 {
		y = af
		goto b
	}
	K = 0
	a7 = *I(p.Add(a, v(u(e))+32))
	if K < a7 {
		y = K
		goto b
	}
	a8 = Fn33978(m, l0, e)
	a = m.M
	if a8 == 0 {
		y = K
		goto b
	}
	a9 = *I(p.Add(a, v(u(e))+128))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 232, 4)))
	y = base.B2i32(a9 != ba)
b:
	z = af
z:
	if z != 208 {
		goto A
	}
	bb = *I(p.Add(a, v(u(c))+12))
	L = bb + 248
	*I(p.Add(a, v(u(c))+12)) = L
	N = *I(p.Add(a, v(u(c))+8))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L-bc != 3968 {
		e = L
		goto h
	}
	*I(p.Add(a, v(u(c))+8)) = N + 4
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	*I(p.Add(a, v(u(c))+12)) = ag
	e = ag
	goto h
t:
	ac = *I(p.Add(a, v(u(l0))+8))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 16, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	ad = aM + aN
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aL+i(u(ad)>>2)&1073741820)), 0, 4)))
	t = aO + ad&15*248
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 36, 1))))
	if aP != 0 {
		goto c
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	if aQ != 3 {
		goto B
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 144, 4)))
	if aR == 3 {
		goto c
	}
B:
	aS = *I(p.Add(a, v(u(f))+16))
	w = 0
C:
	if w == 208 {
		goto c
	}
	x = t + w
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(x+44)), 0, 4)))
	if aT != aS {
		goto d
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(x+52)), 0, 4)))
	aV = *I(p.Add(a, v(u(f))+24))
	if aU != aV {
		goto d
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(x+48)), 0, 4)))
	aX = *I(p.Add(a, v(u(f))+20))
	if aW != aX {
		goto d
	}
	aY = *I(p.Add(a, v(u(f))+28))
	*I(p.Add(a, base.MemoryEA(m, v(u(x+128)), 0, 4))) = aY
d:
	w = w + 104
	goto C
c:
	aZ = Fn31077(m, s)
	a = m.M
	s = aZ
	goto s
D:
	m.G0 = d + 32
	return
y:
	m.G0 = c + 16
	goto D
A:
	O = e + z
	ah = Fn33979(m, l0+28, O+128)
	a = m.M
	if ah == l0+32 {
		goto E
	}
	ai = 0
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(O+44)), 0, 4)))
	if y&base.B2i32(bd == ai) != 0 {
		aj = ai
		goto F
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 24, 4)))
	aj = base.B2i32(be == 1)
F:
	*B(p.Add(a, base.MemoryEA(m, v(u(O+132)), 0, 1))) = b(aj)
E:
	z = z + 104
	goto z
}
func Fn33936(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, am, r, b, an, c, ao, ap, aq, ar, as, at, au, av, aw, ax i
	var e, s, t, w, f, g, x, y, z, A, B, C, E, F, ay, az i
	var h, G, H, J, K, aA, L, aB, N, O, aC, P, aD, Q, R, S i
	var T, U, V, n, W, aE, X, Y, o, Z, aa, aF, q, aG, aH, aI i
	var ab, l, ac, ad, ae, af, ag, j, ah, ai, aj i
	var aJ, aK, ak, al d
	k = 0
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	r = 4
	b = am + r
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	c = an + r
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if ao != ap {
		e = k
		goto a
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if aq != ar {
		e = k
		goto a
	}
	as = *I(p.Add(a, v(u(b))+8))
	at = *I(p.Add(a, v(u(c))+8))
	if as != at {
		e = k
		goto a
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if au != av {
		e = k
		goto a
	}
	aw = *I(p.Add(a, v(u(b))+4))
	ax = *I(p.Add(a, v(u(c))+4))
	e = base.B2i32(aw == ax)
a:
	s = *I(p.Add(a, v(u(l2))+16))
	t = *I(p.Add(a, v(u(l1))+16))
	if e != 0 {
		goto d
	}
	w = 4
	f = t + w
	g = s + w
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if x == y {
		goto e
	}
	h = base.B2i32(x < y)
b:
	return h
d:
	G = 24
	H = t + G
	J = s + G
	K = 0
	aJ = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 16, 8)))
	aK = *D(p.Add(a, base.MemoryEA(m, v(u(J)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(aJ, aK)), d(50)) == K {
		L = K
		goto f
	}
	aA = Fn29690(m, H, J)
	a = m.M
	L = aA
f:
	if L != 0 {
		goto g
	}
	aB = *I(p.Add(a, v(u(l1))+16))
	N = 24
	O = aB + N
	aC = *I(p.Add(a, v(u(l2))+16))
	P = aC + N
	ak = *D(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 8)))
	al = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(ak, al)), d(50)) == 0 {
		goto h
	}
	aD = Fn29607(m, O, P)
	a = m.M
	Q = aD
i:
	return Q
e:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if z != A {
		h = base.B2i32(z < A)
		goto b
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if B != C {
		h = base.B2i32(B < C)
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if E != F {
		h = base.B2i32(E < F)
		goto b
	}
	ay = *I(p.Add(a, v(u(f))+12))
	az = *I(p.Add(a, v(u(g))+12))
	h = base.B2i32(ay < az)
	goto b
g:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	T = *I(p.Add(a, u(l2)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 16, 4)))
	V = T + U
	n = 2
	W = 1073741820
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(S+i(u(V)>>(uint(n)%32))&W)), 0, 4)))
	X = 15
	Y = 248
	o = aE + V&X*Y
	Z = *I(p.Add(a, u(l1)))
	aa = U + Z
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(S+i(u(aa)>>(uint(n)%32))&W)), 0, 4)))
	q = aF + aa&X*Y
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 4)))
	if aG != n {
		goto c
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 4)))
	if aH != 2 {
		goto c
	}
	aI = Fn33946(m, l0, l1, l2)
	a = m.M
	return aI
h:
	Q = base.F64_lt(ak, al)
	goto i
c:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	l = 3
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 144, 4)))
	ad = base.B2i32(ab == l) & base.B2i32(ac == l)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 144, 4)))
	ag = base.B2i32(ae != l) | base.B2i32(af != l)
	if ag != 0 {
		goto j
	}
	if ad == 0 {
		return 1
	}
j:
	if ag&ad != 0 {
		return 0
	}
	j = 1
	ah = base.B2i32(ab == j) & base.B2i32(ac == j)
	ai = base.B2i32(ae != j) | base.B2i32(af != j)
	if ai != 0 {
		goto k
	}
	if ah == 0 {
		aj = j
		goto l
	}
k:
	aj = base.B2i32(u(Z) < u(T)) & (ai&ah ^ 1)
l:
	return aj
}
func Fn34396(m *base.Module, l0 int32) {
	a := m.M
	var ak, d, k, al, n, am, P, A, l, C, an, ao, ap, Q, R, S i
	var aq, o, T, ar, as, at, au, U, g, D, V, E, av, h, aw, F i
	var ax, q, W, ay, az, aA, X, aB, Y, aC, r, Z, aD, aE, aF, aa i
	var aG, G, H, aH, ab, aI, f, aJ, s, aK, ac, aL, aM, aN, ad, aO i
	var t, aP, aQ, aR, aS, w, x, aT, aU, aV, aW, aX, aY, aZ, a0, a1 i
	var a2, c, ae, a3, e, a4, af, a5, a6, K, a7, a8, a9, ba, y, z i
	var bb, L, N, bc, ag, O, ah, ai, bd, be, aj i
	var bf, bg j
	ak = m.G0
	d = ak - 32
	m.G0 = d
	k = l0 + 16
	al = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	Fn34505(m, k, al)
	a = m.M
	*I(p.Add(a, u(k))) = l0 + 20
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 8))) = 0
	n = l0 + 28
	am = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	Fn34506(m, n, am)
	a = m.M
	*I(p.Add(a, u(n))) = l0 + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 8))) = 0
	P = 0
	A = P
	l = P
i:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 20, 4)))
	if u(l) < u(an) {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = 1
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	g = ao
k:
	if g == l0+20 {
		goto l
	}
	D = d + 20
	V = 16
	E = g + 28
	av = m.G0
	h = av - V
	m.G0 = h
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if 0 < aw {
		goto e
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	*I(p.Add(a, u(D))) = F + 1
	*I(p.Add(a, u(E))) = F
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	q = ax
m:
	if q == g+36 {
		goto e
	}
	W = *I(p.Add(a, v(u(l0))+8))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	X = az + aA
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(ay+i(u(X)>>2)&1073741820)), 0, 4)))
	Y = aB + X&15*248
	aC = Fn34497(m, l0, Y)
	a = m.M
	if aC == 0 {
		goto f
	}
	r = 0
n:
	if r == 208 {
		goto f
	}
	Z = Y + r
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(Z+52)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = aD
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(Z+44)), 0, 8)))
	*J(p.Add(a, v(u(h))+4)) = bg
	aE = Fn31568(m, h+4, g+V)
	a = m.M
	if aE == 0 {
		goto o
	}
	Fn34498(m, l0, D, h+4, F)
	a = m.M
o:
	r = r + 104
	goto n
j:
	ap = *I(p.Add(a, v(u(C))+4))
	Q = *I(p.Add(a, v(u(C))+16))
	R = Q + l
	S = *I(p.Add(a, base.MemoryEA(m, v(u(ap+i(u(R)>>2)&1073741820)), 0, 4)))
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(S+R&15*248)), 36, 1))))
	if aq != 0 {
		goto g
	}
	o = 0
p:
	if o == 208 {
		goto g
	}
	T = S + (A+Q)&15*248 + o
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(T+52)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = ar
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(T+44)), 0, 8)))
	*J(p.Add(a, v(u(d))+20)) = bf
	as = Fn34487(m, k, d+20)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*I(p.Add(a, v(u(d))+16)) = l
	Fn31350(m, d+8, as+4, d+16)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	o = o + 104
	goto p
g:
	U = 1
	A = A + U
	l = l + U
	goto i
a:
	return
l:
	aI = *I(p.Add(a, v(u(l0))+16))
	f = aI
q:
	if f == l0+20 {
		goto r
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	s = aJ
s:
	if s != f+36 {
		goto t
	}
	aK = Fn31077(m, f)
	a = m.M
	f = aK
	goto q
u:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if aa == 0 {
		goto v
	}
	aG = Fn31424(m, aa)
	a = m.M
	ab = aG
w:
	g = ab
	goto k
e:
	m.G0 = h + 16
	goto u
f:
	aF = Fn31077(m, q)
	a = m.M
	q = aF
	goto m
v:
	G = g
x:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if G != aH {
		G = H
		goto x
	}
	ab = H
	goto w
r:
	Fn34490(m, l0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn34491(m, l0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = m.G0
	c = a2 - 16
	m.G0 = c
	ae = *I(p.Add(a, v(u(l0))+8))
	Fn33102(m, c+8, ae)
	a = m.M
	Fn33103(m, c, ae)
	a = m.M
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	e = a3
h:
	a4 = *I(p.Add(a, v(u(c))+4))
	if e == a4 {
		goto y
	}
	af = 0
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 148, 4)))
	if a5 == a6 {
		y = af
		goto b
	}
	K = 0
	a7 = *I(p.Add(a, v(u(e))+32))
	if K < a7 {
		y = K
		goto b
	}
	a8 = Fn34503(m, l0, e)
	a = m.M
	if a8 == 0 {
		y = K
		goto b
	}
	a9 = *I(p.Add(a, v(u(e))+128))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 232, 4)))
	y = base.B2i32(a9 != ba)
b:
	z = af
z:
	if z != 208 {
		goto A
	}
	bb = *I(p.Add(a, v(u(c))+12))
	L = bb + 248
	*I(p.Add(a, v(u(c))+12)) = L
	N = *I(p.Add(a, v(u(c))+8))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L-bc != 3968 {
		e = L
		goto h
	}
	*I(p.Add(a, v(u(c))+8)) = N + 4
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	*I(p.Add(a, v(u(c))+12)) = ag
	e = ag
	goto h
t:
	ac = *I(p.Add(a, v(u(l0))+8))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 16, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	ad = aM + aN
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aL+i(u(ad)>>2)&1073741820)), 0, 4)))
	t = aO + ad&15*248
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 36, 1))))
	if aP != 0 {
		goto c
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	if aQ != 3 {
		goto B
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 144, 4)))
	if aR == 3 {
		goto c
	}
B:
	aS = *I(p.Add(a, v(u(f))+16))
	w = 0
C:
	if w == 208 {
		goto c
	}
	x = t + w
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(x+44)), 0, 4)))
	if aT != aS {
		goto d
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(x+52)), 0, 4)))
	aV = *I(p.Add(a, v(u(f))+24))
	if aU != aV {
		goto d
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(x+48)), 0, 4)))
	aX = *I(p.Add(a, v(u(f))+20))
	if aW != aX {
		goto d
	}
	aY = *I(p.Add(a, v(u(f))+28))
	*I(p.Add(a, base.MemoryEA(m, v(u(x+128)), 0, 4))) = aY
d:
	w = w + 104
	goto C
c:
	aZ = Fn31077(m, s)
	a = m.M
	s = aZ
	goto s
D:
	m.G0 = d + 32
	return
y:
	m.G0 = c + 16
	goto D
A:
	O = e + z
	ah = Fn34504(m, l0+28, O+128)
	a = m.M
	if ah == l0+32 {
		goto E
	}
	ai = 0
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(O+44)), 0, 4)))
	if y&base.B2i32(bd == ai) != 0 {
		aj = ai
		goto F
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 24, 4)))
	aj = base.B2i32(be == 1)
F:
	*B(p.Add(a, base.MemoryEA(m, v(u(O+132)), 0, 1))) = b(aj)
E:
	z = z + 104
	goto z
}
func Fn34461(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, am, r, b, an, c, ao, ap, aq, ar, as, at, au, av, aw, ax i
	var e, s, t, w, f, g, x, y, z, A, B, C, E, F, ay, az i
	var h, G, H, J, K, aA, L, aB, N, O, aC, P, aD, Q, R, S i
	var T, U, V, n, W, aE, X, Y, o, Z, aa, aF, q, aG, aH, aI i
	var ab, l, ac, ad, ae, af, ag, j, ah, ai, aj i
	var aJ, aK, ak, al d
	k = 0
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	r = 4
	b = am + r
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	c = an + r
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if ao != ap {
		e = k
		goto a
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if aq != ar {
		e = k
		goto a
	}
	as = *I(p.Add(a, v(u(b))+8))
	at = *I(p.Add(a, v(u(c))+8))
	if as != at {
		e = k
		goto a
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if au != av {
		e = k
		goto a
	}
	aw = *I(p.Add(a, v(u(b))+4))
	ax = *I(p.Add(a, v(u(c))+4))
	e = base.B2i32(aw == ax)
a:
	s = *I(p.Add(a, v(u(l2))+16))
	t = *I(p.Add(a, v(u(l1))+16))
	if e != 0 {
		goto d
	}
	w = 4
	f = t + w
	g = s + w
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if x == y {
		goto e
	}
	h = base.B2i32(x < y)
b:
	return h
d:
	G = 24
	H = t + G
	J = s + G
	K = 0
	aJ = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 16, 8)))
	aK = *D(p.Add(a, base.MemoryEA(m, v(u(J)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(aJ, aK)), d(50)) == K {
		L = K
		goto f
	}
	aA = Fn29690(m, H, J)
	a = m.M
	L = aA
f:
	if L != 0 {
		goto g
	}
	aB = *I(p.Add(a, v(u(l1))+16))
	N = 24
	O = aB + N
	aC = *I(p.Add(a, v(u(l2))+16))
	P = aC + N
	ak = *D(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 8)))
	al = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(ak, al)), d(50)) == 0 {
		goto h
	}
	aD = Fn29607(m, O, P)
	a = m.M
	Q = aD
i:
	return Q
e:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if z != A {
		h = base.B2i32(z < A)
		goto b
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if B != C {
		h = base.B2i32(B < C)
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if E != F {
		h = base.B2i32(E < F)
		goto b
	}
	ay = *I(p.Add(a, v(u(f))+12))
	az = *I(p.Add(a, v(u(g))+12))
	h = base.B2i32(ay < az)
	goto b
g:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	T = *I(p.Add(a, u(l2)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 16, 4)))
	V = T + U
	n = 2
	W = 1073741820
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(S+i(u(V)>>(uint(n)%32))&W)), 0, 4)))
	X = 15
	Y = 248
	o = aE + V&X*Y
	Z = *I(p.Add(a, u(l1)))
	aa = U + Z
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(S+i(u(aa)>>(uint(n)%32))&W)), 0, 4)))
	q = aF + aa&X*Y
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 4)))
	if aG != n {
		goto c
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 4)))
	if aH != 2 {
		goto c
	}
	aI = Fn34471(m, l0, l1, l2)
	a = m.M
	return aI
h:
	Q = base.F64_lt(ak, al)
	goto i
c:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	l = 3
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 144, 4)))
	ad = base.B2i32(ab == l) & base.B2i32(ac == l)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 144, 4)))
	ag = base.B2i32(ae != l) | base.B2i32(af != l)
	if ag != 0 {
		goto j
	}
	if ad == 0 {
		return 1
	}
j:
	if ag&ad != 0 {
		return 0
	}
	j = 1
	ah = base.B2i32(ab == j) & base.B2i32(ac == j)
	ai = base.B2i32(ae != j) | base.B2i32(af != j)
	if ai != 0 {
		goto k
	}
	if ah == 0 {
		aj = j
		goto l
	}
k:
	aj = base.B2i32(u(Z) < u(T)) & (ai&ah ^ 1)
l:
	return aj
}
func Fn34581(m *base.Module, l0 int32) {
	a := m.M
	var ak, d, k, al, n, am, P, A, l, C, an, ao, ap, Q, R, S i
	var aq, o, T, ar, as, at, au, U, g, D, V, E, av, h, aw, F i
	var ax, q, W, ay, az, aA, X, aB, Y, aC, r, Z, aD, aE, aF, aa i
	var aG, G, H, aH, ab, aI, f, aJ, s, aK, ac, aL, aM, aN, ad, aO i
	var t, aP, aQ, aR, aS, w, x, aT, aU, aV, aW, aX, aY, aZ, a0, a1 i
	var a2, c, ae, a3, e, a4, af, a5, a6, K, a7, a8, a9, ba, y, z i
	var bb, L, N, bc, ag, O, ah, ai, bd, be, aj i
	var bf, bg j
	ak = m.G0
	d = ak - 32
	m.G0 = d
	k = l0 + 16
	al = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	Fn34651(m, k, al)
	a = m.M
	*I(p.Add(a, u(k))) = l0 + 20
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 8))) = 0
	n = l0 + 28
	am = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	Fn34652(m, n, am)
	a = m.M
	*I(p.Add(a, u(n))) = l0 + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 8))) = 0
	P = 0
	A = P
	l = P
i:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 20, 4)))
	if u(l) < u(an) {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = 1
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	g = ao
k:
	if g == l0+20 {
		goto l
	}
	D = d + 20
	V = 16
	E = g + 28
	av = m.G0
	h = av - V
	m.G0 = h
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if 0 < aw {
		goto e
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	*I(p.Add(a, u(D))) = F + 1
	*I(p.Add(a, u(E))) = F
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	q = ax
m:
	if q == g+36 {
		goto e
	}
	W = *I(p.Add(a, v(u(l0))+8))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	X = az + aA
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(ay+i(u(X)>>2)&1073741820)), 0, 4)))
	Y = aB + X&15*248
	aC = Fn34643(m, l0, Y)
	a = m.M
	if aC == 0 {
		goto f
	}
	r = 0
n:
	if r == 208 {
		goto f
	}
	Z = Y + r
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(Z+52)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = aD
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(Z+44)), 0, 8)))
	*J(p.Add(a, v(u(h))+4)) = bg
	aE = Fn31568(m, h+4, g+V)
	a = m.M
	if aE == 0 {
		goto o
	}
	Fn34644(m, l0, D, h+4, F)
	a = m.M
o:
	r = r + 104
	goto n
j:
	ap = *I(p.Add(a, v(u(C))+4))
	Q = *I(p.Add(a, v(u(C))+16))
	R = Q + l
	S = *I(p.Add(a, base.MemoryEA(m, v(u(ap+i(u(R)>>2)&1073741820)), 0, 4)))
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(S+R&15*248)), 36, 1))))
	if aq != 0 {
		goto g
	}
	o = 0
p:
	if o == 208 {
		goto g
	}
	T = S + (A+Q)&15*248 + o
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(T+52)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = ar
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(T+44)), 0, 8)))
	*J(p.Add(a, v(u(d))+20)) = bf
	as = Fn34633(m, k, d+20)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*I(p.Add(a, v(u(d))+16)) = l
	Fn31350(m, d+8, as+4, d+16)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	o = o + 104
	goto p
g:
	U = 1
	A = A + U
	l = l + U
	goto i
a:
	return
l:
	aI = *I(p.Add(a, v(u(l0))+16))
	f = aI
q:
	if f == l0+20 {
		goto r
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	s = aJ
s:
	if s != f+36 {
		goto t
	}
	aK = Fn31077(m, f)
	a = m.M
	f = aK
	goto q
u:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if aa == 0 {
		goto v
	}
	aG = Fn31424(m, aa)
	a = m.M
	ab = aG
w:
	g = ab
	goto k
e:
	m.G0 = h + 16
	goto u
f:
	aF = Fn31077(m, q)
	a = m.M
	q = aF
	goto m
v:
	G = g
x:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if G != aH {
		G = H
		goto x
	}
	ab = H
	goto w
r:
	Fn34636(m, l0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn34637(m, l0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = m.G0
	c = a2 - 16
	m.G0 = c
	ae = *I(p.Add(a, v(u(l0))+8))
	Fn33102(m, c+8, ae)
	a = m.M
	Fn33103(m, c, ae)
	a = m.M
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	e = a3
h:
	a4 = *I(p.Add(a, v(u(c))+4))
	if e == a4 {
		goto y
	}
	af = 0
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 148, 4)))
	if a5 == a6 {
		y = af
		goto b
	}
	K = 0
	a7 = *I(p.Add(a, v(u(e))+32))
	if K < a7 {
		y = K
		goto b
	}
	a8 = Fn34649(m, l0, e)
	a = m.M
	if a8 == 0 {
		y = K
		goto b
	}
	a9 = *I(p.Add(a, v(u(e))+128))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 232, 4)))
	y = base.B2i32(a9 != ba)
b:
	z = af
z:
	if z != 208 {
		goto A
	}
	bb = *I(p.Add(a, v(u(c))+12))
	L = bb + 248
	*I(p.Add(a, v(u(c))+12)) = L
	N = *I(p.Add(a, v(u(c))+8))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L-bc != 3968 {
		e = L
		goto h
	}
	*I(p.Add(a, v(u(c))+8)) = N + 4
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	*I(p.Add(a, v(u(c))+12)) = ag
	e = ag
	goto h
t:
	ac = *I(p.Add(a, v(u(l0))+8))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 16, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	ad = aM + aN
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aL+i(u(ad)>>2)&1073741820)), 0, 4)))
	t = aO + ad&15*248
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 36, 1))))
	if aP != 0 {
		goto c
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	if aQ != 3 {
		goto B
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 144, 4)))
	if aR == 3 {
		goto c
	}
B:
	aS = *I(p.Add(a, v(u(f))+16))
	w = 0
C:
	if w == 208 {
		goto c
	}
	x = t + w
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(x+44)), 0, 4)))
	if aT != aS {
		goto d
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(x+52)), 0, 4)))
	aV = *I(p.Add(a, v(u(f))+24))
	if aU != aV {
		goto d
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(x+48)), 0, 4)))
	aX = *I(p.Add(a, v(u(f))+20))
	if aW != aX {
		goto d
	}
	aY = *I(p.Add(a, v(u(f))+28))
	*I(p.Add(a, base.MemoryEA(m, v(u(x+128)), 0, 4))) = aY
d:
	w = w + 104
	goto C
c:
	aZ = Fn31077(m, s)
	a = m.M
	s = aZ
	goto s
D:
	m.G0 = d + 32
	return
y:
	m.G0 = c + 16
	goto D
A:
	O = e + z
	ah = Fn34650(m, l0+28, O+128)
	a = m.M
	if ah == l0+32 {
		goto E
	}
	ai = 0
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(O+44)), 0, 4)))
	if y&base.B2i32(bd == ai) != 0 {
		aj = ai
		goto F
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 24, 4)))
	aj = base.B2i32(be == 1)
F:
	*B(p.Add(a, base.MemoryEA(m, v(u(O+132)), 0, 1))) = b(aj)
E:
	z = z + 104
	goto z
}
func Fn34608(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, am, r, b, an, c, ao, ap, aq, ar, as, at, au, av, aw, ax i
	var e, s, t, w, f, g, x, y, z, A, B, C, E, F, ay, az i
	var h, G, H, J, K, aA, L, aB, N, O, aC, P, aD, Q, R, S i
	var T, U, V, n, W, aE, X, Y, o, Z, aa, aF, q, aG, aH, aI i
	var ab, l, ac, ad, ae, af, ag, j, ah, ai, aj i
	var aJ, aK, ak, al d
	k = 0
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	r = 4
	b = am + r
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	c = an + r
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if ao != ap {
		e = k
		goto a
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if aq != ar {
		e = k
		goto a
	}
	as = *I(p.Add(a, v(u(b))+8))
	at = *I(p.Add(a, v(u(c))+8))
	if as != at {
		e = k
		goto a
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if au != av {
		e = k
		goto a
	}
	aw = *I(p.Add(a, v(u(b))+4))
	ax = *I(p.Add(a, v(u(c))+4))
	e = base.B2i32(aw == ax)
a:
	s = *I(p.Add(a, v(u(l2))+16))
	t = *I(p.Add(a, v(u(l1))+16))
	if e != 0 {
		goto d
	}
	w = 4
	f = t + w
	g = s + w
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if x == y {
		goto e
	}
	h = base.B2i32(x < y)
b:
	return h
d:
	G = 24
	H = t + G
	J = s + G
	K = 0
	aJ = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 16, 8)))
	aK = *D(p.Add(a, base.MemoryEA(m, v(u(J)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(aJ, aK)), d(50)) == K {
		L = K
		goto f
	}
	aA = Fn29690(m, H, J)
	a = m.M
	L = aA
f:
	if L != 0 {
		goto g
	}
	aB = *I(p.Add(a, v(u(l1))+16))
	N = 24
	O = aB + N
	aC = *I(p.Add(a, v(u(l2))+16))
	P = aC + N
	ak = *D(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 8)))
	al = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(ak, al)), d(50)) == 0 {
		goto h
	}
	aD = Fn29607(m, O, P)
	a = m.M
	Q = aD
i:
	return Q
e:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if z != A {
		h = base.B2i32(z < A)
		goto b
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if B != C {
		h = base.B2i32(B < C)
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if E != F {
		h = base.B2i32(E < F)
		goto b
	}
	ay = *I(p.Add(a, v(u(f))+12))
	az = *I(p.Add(a, v(u(g))+12))
	h = base.B2i32(ay < az)
	goto b
g:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	T = *I(p.Add(a, u(l2)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 16, 4)))
	V = T + U
	n = 2
	W = 1073741820
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(S+i(u(V)>>(uint(n)%32))&W)), 0, 4)))
	X = 15
	Y = 248
	o = aE + V&X*Y
	Z = *I(p.Add(a, u(l1)))
	aa = U + Z
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(S+i(u(aa)>>(uint(n)%32))&W)), 0, 4)))
	q = aF + aa&X*Y
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 4)))
	if aG != n {
		goto c
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 4)))
	if aH != 2 {
		goto c
	}
	aI = Fn34618(m, l0, l1, l2)
	a = m.M
	return aI
h:
	Q = base.F64_lt(ak, al)
	goto i
c:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	l = 3
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 144, 4)))
	ad = base.B2i32(ab == l) & base.B2i32(ac == l)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 144, 4)))
	ag = base.B2i32(ae != l) | base.B2i32(af != l)
	if ag != 0 {
		goto j
	}
	if ad == 0 {
		return 1
	}
j:
	if ag&ad != 0 {
		return 0
	}
	j = 1
	ah = base.B2i32(ab == j) & base.B2i32(ac == j)
	ai = base.B2i32(ae != j) | base.B2i32(af != j)
	if ai != 0 {
		goto k
	}
	if ah == 0 {
		aj = j
		goto l
	}
k:
	aj = base.B2i32(u(Z) < u(T)) & (ai&ah ^ 1)
l:
	return aj
}
func Fn35551(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, k, l, n, c, o, q, O, P, Q, r, s, R, S, T, t i
	var w, e, U, x, y, z, A, V, W, X, Y, Z, f, aa, ab, ac i
	var ad, ae, g i
	var af, ag, ah, ai, aj, ak, al, am j
	var C, an, E, F, ao, G, ap, aq, H, K, ar, L, as, N d
	_ = U
	h = Fn29606(m, l3+64, l3+120)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = 5
	k = l3 + h<<4
	af = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*J(p.Add(a, u(l2))) = af
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(k+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8))) = ag
	l = 72
	n = 56
	c = l3 + h*n
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(c+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+l)), 0, 8))) = ah
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+64)), 0, 8))) = ai
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 8))) = aj
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(c+l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+120)), 0, 8))) = ak
	al = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 112, 8))) = al
	am = *J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+128)), 0, 8))) = am
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 36, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	Q = Fn35580(m, l5)
	a = m.M
	r = Fn29558(m, O, P, Q)
	a = m.M
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	T = Fn35579(m, l5)
	a = m.M
	t = Fn29558(m, R, S, T)
	a = m.M
	if o == 1 {
		w = r
	} else {
		w = t
	}
	e = o * w
	U = base.B2i32(e == 1)
	if e == 1 {
		x = 2
	} else {
		x = 1
	}
	if e != 0 {
		y = x
	} else {
		y = 4
	}
	*I(p.Add(a, v(u(l2))+88)) = y
	if e == 1 {
		z = 1
	} else {
		z = 2
	}
	if e != 0 {
		A = z
	} else {
		A = 4
	}
	*I(p.Add(a, v(u(l2))+32)) = A
	if r != 0 {
		Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		f = Z
	} else {
		V = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
		if V != 0 {
		} else {
			W = *I(p.Add(a, v(u(l0))+12))
			Fn35446(m, l0, W, l0+16)
			a = m.M
			X = 1
			*B(p.Add(a, v(u(l0))+32)) = b(X)
		}
		Y = *I(p.Add(a, v(u(l0))+16))
		f = Y + -24
	}
	C = *D(p.Add(a, u(l2)))
	an = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	E = base.F64_sub(C, an)
	F = *D(p.Add(a, v(u(l2))+8))
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	G = base.F64_sub(F, ao)
	*D(p.Add(a, v(u(l2))+80)) = base.F64_add(base.F64_mul(E, E), base.F64_mul(G, G))
	if t != 0 {
		ae = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
		g = ae
		H = C
		K = F
	} else {
		aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
		if aa != 0 {
		} else {
			ab = *I(p.Add(a, v(u(l1))+12))
			Fn35446(m, l1, ab, l1+16)
			a = m.M
			ac = 1
			*B(p.Add(a, v(u(l1))+32)) = b(ac)
		}
		ad = *I(p.Add(a, v(u(l1))+16))
		ap = *D(p.Add(a, v(u(l2))+8))
		aq = *D(p.Add(a, u(l2)))
		g = ad + -24
		H = aq
		K = ap
	}
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	L = base.F64_sub(H, ar)
	as = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	N = base.F64_sub(K, as)
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 136, 8))) = base.F64_add(base.F64_mul(L, L), base.F64_mul(N, N))
	return
}
func Fn35559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, b, c, g, G, e, q, f, r, s, h, t, w i
	var H, K, x, L, N, O, P, Q, R, S, T, U j
	var y, k, z, V, l, W, A, B, n, C, X, o, Y, E d
	F = m.G0
	b = F - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l1
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, u(l0))) = H
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = K
	c = l0 + 56
	g = 0
	for {
		if g == 8 {
			break
		}
		G = *I(p.Add(a, base.MemoryEA(m, v(u(l3+36+g)), 0, 4)))
		switch G + 1 {
		case 0:
			f = b + 8
			r = b + 16
			*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = 4607182418800017408
			*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
			B = d(0)
			n = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
			if base.F64_lt(n, B) == 0 {
				o = n
			} else {
				C = base.F64_neg(n)
				*D(p.Add(a, v(u(f))+8)) = C
				X = *D(p.Add(a, u(f)))
				*D(p.Add(a, u(f))) = base.F64_neg(X)
				o = C
			}
			if base.F64_eq(o, d(0)) != 0 {
				E = B
			} else {
				Y = *D(p.Add(a, u(f)))
				E = base.F64_div(base.F64_mul(Y, d(1e+06)), o)
			}
			*D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = E
			P = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = P
			Q = *J(p.Add(a, u(r)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = Q
			R = *J(p.Add(a, v(u(b))+8))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = R
		default:
			if g != 0 {
				s = 64
			} else {
				s = 40
			}
			h = l2 + s
			S = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = S
			t = 16
			T = *J(p.Add(a, base.MemoryEA(m, v(u(h+t)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+t)), 0, 8))) = T
			w = 8
			U = *J(p.Add(a, base.MemoryEA(m, v(u(h+w)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+w)), 0, 8))) = U
		case 2:
			e = b + 8
			q = b + 16
			x = 4607182418800017408
			*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = x
			*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = x
			y = d(0)
			k = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
			if base.F64_lt(k, y) == 0 {
				l = k
			} else {
				z = base.F64_neg(k)
				*D(p.Add(a, v(u(e))+8)) = z
				V = *D(p.Add(a, u(e)))
				*D(p.Add(a, u(e))) = base.F64_neg(V)
				l = z
			}
			if base.F64_eq(l, d(0)) != 0 {
				A = y
			} else {
				W = *D(p.Add(a, u(e)))
				A = base.F64_div(base.F64_mul(W, d(1e+06)), l)
			}
			*D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = A
			L = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = L
			N = *J(p.Add(a, u(q)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = N
			O = *J(p.Add(a, v(u(b))+8))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = O
		}
		c = c + 56
		g = g + 4
		continue
		break
	}
	m.G0 = b + 32
	return
}
func Fn36197(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, am, r, b, an, c, ao, ap, aq, ar, as, at, au, av, aw, ax i
	var e, s, t, w, f, g, x, y, z, A, B, C, E, F, ay, az i
	var h, G, H, J, K, aA, L, aB, N, O, aC, P, aD, Q, R, S i
	var T, U, V, n, W, aE, X, Y, o, Z, aa, aF, q, aG, aH, aI i
	var ab, l, ac, ad, ae, af, ag, j, ah, ai, aj i
	var aJ, aK, ak, al d
	k = 0
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	r = 4
	b = am + r
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	c = an + r
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if ao != ap {
		e = k
		goto a
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if aq != ar {
		e = k
		goto a
	}
	as = *I(p.Add(a, v(u(b))+8))
	at = *I(p.Add(a, v(u(c))+8))
	if as != at {
		e = k
		goto a
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if au != av {
		e = k
		goto a
	}
	aw = *I(p.Add(a, v(u(b))+4))
	ax = *I(p.Add(a, v(u(c))+4))
	e = base.B2i32(aw == ax)
a:
	s = *I(p.Add(a, v(u(l2))+16))
	t = *I(p.Add(a, v(u(l1))+16))
	if e != 0 {
		goto d
	}
	w = 4
	f = t + w
	g = s + w
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if x == y {
		goto e
	}
	h = base.B2i32(x < y)
b:
	return h
d:
	G = 24
	H = t + G
	J = s + G
	K = 0
	aJ = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 16, 8)))
	aK = *D(p.Add(a, base.MemoryEA(m, v(u(J)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(aJ, aK)), d(50)) == K {
		L = K
		goto f
	}
	aA = Fn29690(m, H, J)
	a = m.M
	L = aA
f:
	if L != 0 {
		goto g
	}
	aB = *I(p.Add(a, v(u(l1))+16))
	N = 24
	O = aB + N
	aC = *I(p.Add(a, v(u(l2))+16))
	P = aC + N
	ak = *D(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 8)))
	al = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(ak, al)), d(50)) == 0 {
		goto h
	}
	aD = Fn29607(m, O, P)
	a = m.M
	Q = aD
i:
	return Q
e:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if z != A {
		h = base.B2i32(z < A)
		goto b
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if B != C {
		h = base.B2i32(B < C)
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if E != F {
		h = base.B2i32(E < F)
		goto b
	}
	ay = *I(p.Add(a, v(u(f))+12))
	az = *I(p.Add(a, v(u(g))+12))
	h = base.B2i32(ay < az)
	goto b
g:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	T = *I(p.Add(a, u(l2)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 16, 4)))
	V = T + U
	n = 2
	W = 1073741820
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(S+i(u(V)>>(uint(n)%32))&W)), 0, 4)))
	X = 15
	Y = 248
	o = aE + V&X*Y
	Z = *I(p.Add(a, u(l1)))
	aa = U + Z
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(S+i(u(aa)>>(uint(n)%32))&W)), 0, 4)))
	q = aF + aa&X*Y
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 4)))
	if aG != n {
		goto c
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 4)))
	if aH != 2 {
		goto c
	}
	aI = Fn36207(m, l0, l1, l2)
	a = m.M
	return aI
h:
	Q = base.F64_lt(ak, al)
	goto i
c:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	l = 3
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 144, 4)))
	ad = base.B2i32(ab == l) & base.B2i32(ac == l)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 144, 4)))
	ag = base.B2i32(ae != l) | base.B2i32(af != l)
	if ag != 0 {
		goto j
	}
	if ad == 0 {
		return 1
	}
j:
	if ag&ad != 0 {
		return 0
	}
	j = 1
	ah = base.B2i32(ab == j) & base.B2i32(ac == j)
	ai = base.B2i32(ae != j) | base.B2i32(af != j)
	if ai != 0 {
		goto k
	}
	if ah == 0 {
		aj = j
		goto l
	}
k:
	aj = base.B2i32(u(Z) < u(T)) & (ai&ah ^ 1)
l:
	return aj
}
func Fn36288(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, am, r, b, an, c, ao, ap, aq, ar, as, at, au, av, aw, ax i
	var e, s, t, w, f, g, x, y, z, A, B, C, E, F, ay, az i
	var h, G, H, J, K, aA, L, aB, N, O, aC, P, aD, Q, R, S i
	var T, U, V, n, W, aE, X, Y, o, Z, aa, aF, q, aG, aH, aI i
	var ab, l, ac, ad, ae, af, ag, j, ah, ai, aj i
	var aJ, aK, ak, al d
	k = 0
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	r = 4
	b = am + r
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	c = an + r
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if ao != ap {
		e = k
		goto a
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if aq != ar {
		e = k
		goto a
	}
	as = *I(p.Add(a, v(u(b))+8))
	at = *I(p.Add(a, v(u(c))+8))
	if as != at {
		e = k
		goto a
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if au != av {
		e = k
		goto a
	}
	aw = *I(p.Add(a, v(u(b))+4))
	ax = *I(p.Add(a, v(u(c))+4))
	e = base.B2i32(aw == ax)
a:
	s = *I(p.Add(a, v(u(l2))+16))
	t = *I(p.Add(a, v(u(l1))+16))
	if e != 0 {
		goto d
	}
	w = 4
	f = t + w
	g = s + w
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if x == y {
		goto e
	}
	h = base.B2i32(x < y)
b:
	return h
d:
	G = 24
	H = t + G
	J = s + G
	K = 0
	aJ = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 16, 8)))
	aK = *D(p.Add(a, base.MemoryEA(m, v(u(J)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(aJ, aK)), d(50)) == K {
		L = K
		goto f
	}
	aA = Fn29690(m, H, J)
	a = m.M
	L = aA
f:
	if L != 0 {
		goto g
	}
	aB = *I(p.Add(a, v(u(l1))+16))
	N = 24
	O = aB + N
	aC = *I(p.Add(a, v(u(l2))+16))
	P = aC + N
	ak = *D(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 8)))
	al = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(ak, al)), d(50)) == 0 {
		goto h
	}
	aD = Fn29607(m, O, P)
	a = m.M
	Q = aD
i:
	return Q
e:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if z != A {
		h = base.B2i32(z < A)
		goto b
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if B != C {
		h = base.B2i32(B < C)
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if E != F {
		h = base.B2i32(E < F)
		goto b
	}
	ay = *I(p.Add(a, v(u(f))+12))
	az = *I(p.Add(a, v(u(g))+12))
	h = base.B2i32(ay < az)
	goto b
g:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	T = *I(p.Add(a, u(l2)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 16, 4)))
	V = T + U
	n = 2
	W = 1073741820
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(S+i(u(V)>>(uint(n)%32))&W)), 0, 4)))
	X = 15
	Y = 248
	o = aE + V&X*Y
	Z = *I(p.Add(a, u(l1)))
	aa = U + Z
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(S+i(u(aa)>>(uint(n)%32))&W)), 0, 4)))
	q = aF + aa&X*Y
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 4)))
	if aG != n {
		goto c
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 4)))
	if aH != 2 {
		goto c
	}
	aI = Fn36298(m, l0, l1, l2)
	a = m.M
	return aI
h:
	Q = base.F64_lt(ak, al)
	goto i
c:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	l = 3
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 144, 4)))
	ad = base.B2i32(ab == l) & base.B2i32(ac == l)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 144, 4)))
	ag = base.B2i32(ae != l) | base.B2i32(af != l)
	if ag != 0 {
		goto j
	}
	if ad == 0 {
		return 1
	}
j:
	if ag&ad != 0 {
		return 0
	}
	j = 1
	ah = base.B2i32(ab == j) & base.B2i32(ac == j)
	ai = base.B2i32(ae != j) | base.B2i32(af != j)
	if ai != 0 {
		goto k
	}
	if ah == 0 {
		aj = j
		goto l
	}
k:
	aj = base.B2i32(u(Z) < u(T)) & (ai&ah ^ 1)
l:
	return aj
}
func Fn36329(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, am, r, b, an, c, ao, ap, aq, ar, as, at, au, av, aw, ax i
	var e, s, t, w, f, g, x, y, z, A, B, C, E, F, ay, az i
	var h, G, H, J, K, aA, L, aB, N, O, aC, P, aD, Q, R, S i
	var T, U, V, n, W, aE, X, Y, o, Z, aa, aF, q, aG, aH, aI i
	var ab, l, ac, ad, ae, af, ag, j, ah, ai, aj i
	var aJ, aK, ak, al d
	k = 0
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	r = 4
	b = am + r
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	c = an + r
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if ao != ap {
		e = k
		goto a
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if aq != ar {
		e = k
		goto a
	}
	as = *I(p.Add(a, v(u(b))+8))
	at = *I(p.Add(a, v(u(c))+8))
	if as != at {
		e = k
		goto a
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if au != av {
		e = k
		goto a
	}
	aw = *I(p.Add(a, v(u(b))+4))
	ax = *I(p.Add(a, v(u(c))+4))
	e = base.B2i32(aw == ax)
a:
	s = *I(p.Add(a, v(u(l2))+16))
	t = *I(p.Add(a, v(u(l1))+16))
	if e != 0 {
		goto d
	}
	w = 4
	f = t + w
	g = s + w
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if x == y {
		goto e
	}
	h = base.B2i32(x < y)
b:
	return h
d:
	G = 24
	H = t + G
	J = s + G
	K = 0
	aJ = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 16, 8)))
	aK = *D(p.Add(a, base.MemoryEA(m, v(u(J)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(aJ, aK)), d(50)) == K {
		L = K
		goto f
	}
	aA = Fn29690(m, H, J)
	a = m.M
	L = aA
f:
	if L != 0 {
		goto g
	}
	aB = *I(p.Add(a, v(u(l1))+16))
	N = 24
	O = aB + N
	aC = *I(p.Add(a, v(u(l2))+16))
	P = aC + N
	ak = *D(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 8)))
	al = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(ak, al)), d(50)) == 0 {
		goto h
	}
	aD = Fn29607(m, O, P)
	a = m.M
	Q = aD
i:
	return Q
e:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if z != A {
		h = base.B2i32(z < A)
		goto b
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if B != C {
		h = base.B2i32(B < C)
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if E != F {
		h = base.B2i32(E < F)
		goto b
	}
	ay = *I(p.Add(a, v(u(f))+12))
	az = *I(p.Add(a, v(u(g))+12))
	h = base.B2i32(ay < az)
	goto b
g:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	T = *I(p.Add(a, u(l2)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 16, 4)))
	V = T + U
	n = 2
	W = 1073741820
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(S+i(u(V)>>(uint(n)%32))&W)), 0, 4)))
	X = 15
	Y = 248
	o = aE + V&X*Y
	Z = *I(p.Add(a, u(l1)))
	aa = U + Z
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(S+i(u(aa)>>(uint(n)%32))&W)), 0, 4)))
	q = aF + aa&X*Y
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 4)))
	if aG != n {
		goto c
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 4)))
	if aH != 2 {
		goto c
	}
	aI = Fn36339(m, l0, l1, l2)
	a = m.M
	return aI
h:
	Q = base.F64_lt(ak, al)
	goto i
c:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	l = 3
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 144, 4)))
	ad = base.B2i32(ab == l) & base.B2i32(ac == l)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 144, 4)))
	ag = base.B2i32(ae != l) | base.B2i32(af != l)
	if ag != 0 {
		goto j
	}
	if ad == 0 {
		return 1
	}
j:
	if ag&ad != 0 {
		return 0
	}
	j = 1
	ah = base.B2i32(ab == j) & base.B2i32(ac == j)
	ai = base.B2i32(ae != j) | base.B2i32(af != j)
	if ai != 0 {
		goto k
	}
	if ah == 0 {
		aj = j
		goto l
	}
k:
	aj = base.B2i32(u(Z) < u(T)) & (ai&ah ^ 1)
l:
	return aj
}
func Fn36371(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, am, r, b, an, c, ao, ap, aq, ar, as, at, au, av, aw, ax i
	var e, s, t, w, f, g, x, y, z, A, B, C, E, F, ay, az i
	var h, G, H, J, K, aA, L, aB, N, O, aC, P, aD, Q, R, S i
	var T, U, V, n, W, aE, X, Y, o, Z, aa, aF, q, aG, aH, aI i
	var ab, l, ac, ad, ae, af, ag, j, ah, ai, aj i
	var aJ, aK, ak, al d
	k = 0
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	r = 4
	b = am + r
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	c = an + r
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if ao != ap {
		e = k
		goto a
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if aq != ar {
		e = k
		goto a
	}
	as = *I(p.Add(a, v(u(b))+8))
	at = *I(p.Add(a, v(u(c))+8))
	if as != at {
		e = k
		goto a
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if au != av {
		e = k
		goto a
	}
	aw = *I(p.Add(a, v(u(b))+4))
	ax = *I(p.Add(a, v(u(c))+4))
	e = base.B2i32(aw == ax)
a:
	s = *I(p.Add(a, v(u(l2))+16))
	t = *I(p.Add(a, v(u(l1))+16))
	if e != 0 {
		goto d
	}
	w = 4
	f = t + w
	g = s + w
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if x == y {
		goto e
	}
	h = base.B2i32(x < y)
b:
	return h
d:
	G = 24
	H = t + G
	J = s + G
	K = 0
	aJ = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 16, 8)))
	aK = *D(p.Add(a, base.MemoryEA(m, v(u(J)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(aJ, aK)), d(50)) == K {
		L = K
		goto f
	}
	aA = Fn29690(m, H, J)
	a = m.M
	L = aA
f:
	if L != 0 {
		goto g
	}
	aB = *I(p.Add(a, v(u(l1))+16))
	N = 24
	O = aB + N
	aC = *I(p.Add(a, v(u(l2))+16))
	P = aC + N
	ak = *D(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 8)))
	al = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(ak, al)), d(50)) == 0 {
		goto h
	}
	aD = Fn29607(m, O, P)
	a = m.M
	Q = aD
i:
	return Q
e:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if z != A {
		h = base.B2i32(z < A)
		goto b
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if B != C {
		h = base.B2i32(B < C)
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if E != F {
		h = base.B2i32(E < F)
		goto b
	}
	ay = *I(p.Add(a, v(u(f))+12))
	az = *I(p.Add(a, v(u(g))+12))
	h = base.B2i32(ay < az)
	goto b
g:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	T = *I(p.Add(a, u(l2)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 16, 4)))
	V = T + U
	n = 2
	W = 1073741820
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(S+i(u(V)>>(uint(n)%32))&W)), 0, 4)))
	X = 15
	Y = 248
	o = aE + V&X*Y
	Z = *I(p.Add(a, u(l1)))
	aa = U + Z
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(S+i(u(aa)>>(uint(n)%32))&W)), 0, 4)))
	q = aF + aa&X*Y
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 4)))
	if aG != n {
		goto c
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 4)))
	if aH != 2 {
		goto c
	}
	aI = Fn36381(m, l0, l1, l2)
	a = m.M
	return aI
h:
	Q = base.F64_lt(ak, al)
	goto i
c:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	l = 3
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 144, 4)))
	ad = base.B2i32(ab == l) & base.B2i32(ac == l)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 144, 4)))
	ag = base.B2i32(ae != l) | base.B2i32(af != l)
	if ag != 0 {
		goto j
	}
	if ad == 0 {
		return 1
	}
j:
	if ag&ad != 0 {
		return 0
	}
	j = 1
	ah = base.B2i32(ab == j) & base.B2i32(ac == j)
	ai = base.B2i32(ae != j) | base.B2i32(af != j)
	if ai != 0 {
		goto k
	}
	if ah == 0 {
		aj = j
		goto l
	}
k:
	aj = base.B2i32(u(Z) < u(T)) & (ai&ah ^ 1)
l:
	return aj
}
func Fn36462(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, am, r, b, an, c, ao, ap, aq, ar, as, at, au, av, aw, ax i
	var e, s, t, w, f, g, x, y, z, A, B, C, E, F, ay, az i
	var h, G, H, J, K, aA, L, aB, N, O, aC, P, aD, Q, R, S i
	var T, U, V, n, W, aE, X, Y, o, Z, aa, aF, q, aG, aH, aI i
	var ab, l, ac, ad, ae, af, ag, j, ah, ai, aj i
	var aJ, aK, ak, al d
	k = 0
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	r = 4
	b = am + r
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	c = an + r
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if ao != ap {
		e = k
		goto a
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if aq != ar {
		e = k
		goto a
	}
	as = *I(p.Add(a, v(u(b))+8))
	at = *I(p.Add(a, v(u(c))+8))
	if as != at {
		e = k
		goto a
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if au != av {
		e = k
		goto a
	}
	aw = *I(p.Add(a, v(u(b))+4))
	ax = *I(p.Add(a, v(u(c))+4))
	e = base.B2i32(aw == ax)
a:
	s = *I(p.Add(a, v(u(l2))+16))
	t = *I(p.Add(a, v(u(l1))+16))
	if e != 0 {
		goto d
	}
	w = 4
	f = t + w
	g = s + w
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if x == y {
		goto e
	}
	h = base.B2i32(x < y)
b:
	return h
d:
	G = 24
	H = t + G
	J = s + G
	K = 0
	aJ = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 16, 8)))
	aK = *D(p.Add(a, base.MemoryEA(m, v(u(J)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(aJ, aK)), d(50)) == K {
		L = K
		goto f
	}
	aA = Fn29690(m, H, J)
	a = m.M
	L = aA
f:
	if L != 0 {
		goto g
	}
	aB = *I(p.Add(a, v(u(l1))+16))
	N = 24
	O = aB + N
	aC = *I(p.Add(a, v(u(l2))+16))
	P = aC + N
	ak = *D(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 8)))
	al = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(ak, al)), d(50)) == 0 {
		goto h
	}
	aD = Fn29607(m, O, P)
	a = m.M
	Q = aD
i:
	return Q
e:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if z != A {
		h = base.B2i32(z < A)
		goto b
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if B != C {
		h = base.B2i32(B < C)
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if E != F {
		h = base.B2i32(E < F)
		goto b
	}
	ay = *I(p.Add(a, v(u(f))+12))
	az = *I(p.Add(a, v(u(g))+12))
	h = base.B2i32(ay < az)
	goto b
g:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	T = *I(p.Add(a, u(l2)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 16, 4)))
	V = T + U
	n = 2
	W = 1073741820
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(S+i(u(V)>>(uint(n)%32))&W)), 0, 4)))
	X = 15
	Y = 248
	o = aE + V&X*Y
	Z = *I(p.Add(a, u(l1)))
	aa = U + Z
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(S+i(u(aa)>>(uint(n)%32))&W)), 0, 4)))
	q = aF + aa&X*Y
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 4)))
	if aG != n {
		goto c
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 4)))
	if aH != 2 {
		goto c
	}
	aI = Fn36472(m, l0, l1, l2)
	a = m.M
	return aI
h:
	Q = base.F64_lt(ak, al)
	goto i
c:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	l = 3
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 144, 4)))
	ad = base.B2i32(ab == l) & base.B2i32(ac == l)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 144, 4)))
	ag = base.B2i32(ae != l) | base.B2i32(af != l)
	if ag != 0 {
		goto j
	}
	if ad == 0 {
		return 1
	}
j:
	if ag&ad != 0 {
		return 0
	}
	j = 1
	ah = base.B2i32(ab == j) & base.B2i32(ac == j)
	ai = base.B2i32(ae != j) | base.B2i32(af != j)
	if ai != 0 {
		goto k
	}
	if ah == 0 {
		aj = j
		goto l
	}
k:
	aj = base.B2i32(u(Z) < u(T)) & (ai&ah ^ 1)
l:
	return aj
}
func Fn36503(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, am, r, b, an, c, ao, ap, aq, ar, as, at, au, av, aw, ax i
	var e, s, t, w, f, g, x, y, z, A, B, C, E, F, ay, az i
	var h, G, H, J, K, aA, L, aB, N, O, aC, P, aD, Q, R, S i
	var T, U, V, n, W, aE, X, Y, o, Z, aa, aF, q, aG, aH, aI i
	var ab, l, ac, ad, ae, af, ag, j, ah, ai, aj i
	var aJ, aK, ak, al d
	k = 0
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	r = 4
	b = am + r
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	c = an + r
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if ao != ap {
		e = k
		goto a
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if aq != ar {
		e = k
		goto a
	}
	as = *I(p.Add(a, v(u(b))+8))
	at = *I(p.Add(a, v(u(c))+8))
	if as != at {
		e = k
		goto a
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if au != av {
		e = k
		goto a
	}
	aw = *I(p.Add(a, v(u(b))+4))
	ax = *I(p.Add(a, v(u(c))+4))
	e = base.B2i32(aw == ax)
a:
	s = *I(p.Add(a, v(u(l2))+16))
	t = *I(p.Add(a, v(u(l1))+16))
	if e != 0 {
		goto d
	}
	w = 4
	f = t + w
	g = s + w
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if x == y {
		goto e
	}
	h = base.B2i32(x < y)
b:
	return h
d:
	G = 24
	H = t + G
	J = s + G
	K = 0
	aJ = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 16, 8)))
	aK = *D(p.Add(a, base.MemoryEA(m, v(u(J)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(aJ, aK)), d(50)) == K {
		L = K
		goto f
	}
	aA = Fn29690(m, H, J)
	a = m.M
	L = aA
f:
	if L != 0 {
		goto g
	}
	aB = *I(p.Add(a, v(u(l1))+16))
	N = 24
	O = aB + N
	aC = *I(p.Add(a, v(u(l2))+16))
	P = aC + N
	ak = *D(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 8)))
	al = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(ak, al)), d(50)) == 0 {
		goto h
	}
	aD = Fn29607(m, O, P)
	a = m.M
	Q = aD
i:
	return Q
e:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if z != A {
		h = base.B2i32(z < A)
		goto b
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if B != C {
		h = base.B2i32(B < C)
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if E != F {
		h = base.B2i32(E < F)
		goto b
	}
	ay = *I(p.Add(a, v(u(f))+12))
	az = *I(p.Add(a, v(u(g))+12))
	h = base.B2i32(ay < az)
	goto b
g:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	T = *I(p.Add(a, u(l2)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 16, 4)))
	V = T + U
	n = 2
	W = 1073741820
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(S+i(u(V)>>(uint(n)%32))&W)), 0, 4)))
	X = 15
	Y = 248
	o = aE + V&X*Y
	Z = *I(p.Add(a, u(l1)))
	aa = U + Z
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(S+i(u(aa)>>(uint(n)%32))&W)), 0, 4)))
	q = aF + aa&X*Y
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 4)))
	if aG != n {
		goto c
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 4)))
	if aH != 2 {
		goto c
	}
	aI = Fn36513(m, l0, l1, l2)
	a = m.M
	return aI
h:
	Q = base.F64_lt(ak, al)
	goto i
c:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	l = 3
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 144, 4)))
	ad = base.B2i32(ab == l) & base.B2i32(ac == l)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 144, 4)))
	ag = base.B2i32(ae != l) | base.B2i32(af != l)
	if ag != 0 {
		goto j
	}
	if ad == 0 {
		return 1
	}
j:
	if ag&ad != 0 {
		return 0
	}
	j = 1
	ah = base.B2i32(ab == j) & base.B2i32(ac == j)
	ai = base.B2i32(ae != j) | base.B2i32(af != j)
	if ai != 0 {
		goto k
	}
	if ah == 0 {
		aj = j
		goto l
	}
k:
	aj = base.B2i32(u(Z) < u(T)) & (ai&ah ^ 1)
l:
	return aj
}
func Fn36676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var n, c, f, h, o, q, d, r, e, s, t, w, x, y, z, A i
	var C, D, E, F, G, g i
	var k, l j
	_, _, _ = y, D, F
	n = m.G0
	c = n - 80
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = f + h
	if 3 < u(h) {
		goto c
	}
	*I(p.Add(a, u(c))) = l2
	Fn52178(m, 3037, 0, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = 1
b:
	m.G0 = c + 80
	return g
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4))) = q
	*I(p.Add(a, v(u(c))+72)) = f + 4
	k = -4503599627370497
	*J(p.Add(a, v(u(c))+64)) = k
	l = 9218868437227405311
	*J(p.Add(a, v(u(c))+40)) = l
	*J(p.Add(a, v(u(c))+48)) = l
	*J(p.Add(a, v(u(c))+56)) = k
	d = Fn28846(m, 24, 9685386)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	e = 0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = s
	*I(p.Add(a, u(d))) = 10836904
	*I(p.Add(a, v(u(d))+4)) = e
	*I(p.Add(a, v(u(d))+12)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = e
	*I(p.Add(a, v(u(d))+8)) = d + 12
	t = *I(p.Add(a, u(l7)))
	w = Fn36677(m, c+72, d, 1, c+40, l2, l3, l4, l5, l6, t, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto e
	}
	y = Fn36678(m, d+8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
d:
	Fn9058(m, d)
	a = m.M
	g = 1
	goto b
a:
	return 0
e:
	A = 1
	*B(p.Add(a, v(u(c))+32)) = b(A)
	C = 0
	*B(p.Add(a, v(u(c))+12)) = b(C)
	*I(p.Add(a, v(u(c))+8)) = d
	D = Fn28887(m, l0, c+8)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn28885(m, c+8)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	g = e
	goto b
}
func Fn37614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, X, Y, Z, s, g, t, aa, ab, ac, w, x, ad, ae, af, ag i
	var h, ah, ai, aj, y, l, ak, al, am, n, an, ao, ap, c, z, aq i
	var ar, as, e, at, au, av, f, aw, ax, ay, o, A, C, q, E, F i
	var az, aA, G, aB, aC, H, K, aD, aE, L, aF, aG, N, O, aH, P d
	var Q, aI, R, aJ, aK, aL, aM, j, S, T, U, aN, V, aO, aP, aQ d
	var aR, k, W d
	_ = ad
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 97, 1))))
	if X != 1 {
		g = 3
		goto i
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Z = *I(p.Add(a, v(u(r))+76))
	if Y+1 < Z {
		goto j
	}
	s = 2
k:
	g = s
i:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 97, 1))))
	if aa != 1 {
		x = 3
		goto l
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	ac = *I(p.Add(a, v(u(t))+76))
	if ab+1 < ac {
		goto m
	}
	w = 2
n:
	x = w
l:
	ad = base.B2i32(u(g) <= u(l3))
	if u(g) <= u(l3) {
		K = d(0)
		goto o
	}
	switch l3 {
	default:
	case 1:
		goto p
	case 2:
		goto q
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = ae
b:
	az = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 8)))
	aA = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	G = base.F64_sub(az, aA)
	aB = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 16, 8)))
	aC = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	H = base.F64_sub(aB, aC)
	K = base.F64_add(base.F64_mul(G, G), base.F64_mul(H, H))
o:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 88, 8))) = K
	if 2 < u(x) {
		goto r
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 144, 8))) = 0
a:
	C = 4
	*I(p.Add(a, v(u(l4))+96)) = C
	*I(p.Add(a, v(u(l4))+40)) = C
	return
j:
	s = 3
	goto k
m:
	w = 3
	goto n
q:
	ag = Fn30923(m, l0)
	a = m.M
	h = ag
	goto b
p:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	h = af
	goto b
c:
	if q != 0 {
		goto s
	}
	E = 1
t:
	*I(p.Add(a, v(u(l4))+96)) = E
	if q != 0 {
		goto u
	}
	F = 2
v:
	*I(p.Add(a, v(u(l4))+40)) = F
	return
r:
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if ah != 0 {
		goto w
	}
	ai = *I(p.Add(a, v(u(l1))+12))
	Fn30936(m, l1, ai, l1+16)
	a = m.M
	aj = 1
	*B(p.Add(a, v(u(l1))+32)) = b(aj)
w:
	y = *I(p.Add(a, v(u(l1))+16))
	aD = *D(p.Add(a, v(u(l4))+8))
	aE = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	L = base.F64_sub(aD, aE)
	aF = *D(p.Add(a, v(u(l4))+16))
	aG = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 8)))
	N = base.F64_sub(aF, aG)
	O = base.F64_add(base.F64_mul(L, L), base.F64_mul(N, N))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 144, 8))) = O
	if u(g) <= u(l3) {
		goto a
	}
	aH = *D(p.Add(a, v(u(l4))+88))
	if base.F64_lt(aH, O) == 0 {
		goto x
	}
	l = *I(p.Add(a, v(u(l1))+12))
	ak = i(*B(p.Add(a, v(u(l1))+32)))
	if ak != 0 {
		goto y
	}
	al = *I(p.Add(a, v(u(l1))+12))
	Fn30936(m, l1, al, l1+16)
	a = m.M
	am = 1
	*B(p.Add(a, v(u(l1))+32)) = b(am)
y:
	n = *I(p.Add(a, v(u(l1))+16))
	switch l3 {
	default:
	case 1:
		goto z
	case 2:
		goto A
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = an
d:
	P = d(0)
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	aI = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	R = *D(p.Add(a, v(u(c))+8))
	if base.F64_ne(aI, R) != 0 {
		goto B
	}
	aJ = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8)))
	if base.F64_eq(aJ, Q) != 0 {
		j = P
		goto e
	}
B:
	aK = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	if base.F64_ne(aK, R) != 0 {
		goto C
	}
	aL = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 8)))
	if base.F64_eq(aL, Q) != 0 {
		j = P
		goto e
	}
C:
	aM = Fn30740(m, l, n, c)
	a = m.M
	j = aM
e:
	S = d(0)
	z = base.F64_gt(j, S)
	if z|base.F64_lt(j, S) != 1 {
		goto a
	}
	q = z
	goto c
x:
	switch l3 + -1 {
	default:
	case 1:
		goto D
	case 2:
		goto E
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = aq
f:
	switch l3 {
	default:
	case 1:
		goto F
	case 2:
		goto G
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = at
g:
	aw = i(*B(p.Add(a, v(u(l1))+32)))
	if aw != 0 {
		goto H
	}
	ax = *I(p.Add(a, v(u(l1))+12))
	Fn30936(m, l1, ax, l1+16)
	a = m.M
	ay = 1
	*B(p.Add(a, v(u(l1))+32)) = b(ay)
H:
	o = *I(p.Add(a, v(u(l1))+16))
	T = d(0)
	U = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 8)))
	aN = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	V = *D(p.Add(a, v(u(o))+8))
	if base.F64_ne(aN, V) != 0 {
		goto I
	}
	aO = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	if base.F64_eq(aO, U) != 0 {
		k = T
		goto h
	}
I:
	aP = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_ne(aP, V) != 0 {
		goto J
	}
	aQ = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_eq(aQ, U) != 0 {
		k = T
		goto h
	}
J:
	aR = Fn30740(m, e, f, o)
	a = m.M
	k = aR
h:
	W = d(0)
	A = base.F64_lt(k, W)
	if base.F64_gt(k, W)|A == 1 {
		q = A
		goto c
	}
	goto a
A:
	ap = Fn30923(m, l0)
	a = m.M
	c = ap
	goto d
z:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = ao
	goto d
E:
	as = Fn30923(m, l0)
	a = m.M
	e = as
	goto f
D:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	e = ar
	goto f
G:
	av = Fn30923(m, l0)
	a = m.M
	f = av
	goto g
F:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	f = au
	goto g
s:
	E = 2
	goto t
u:
	F = 1
	goto v
}
func Fn38105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, b, c, g, G, e, q, f, r, s, h, t, w i
	var H, K, x, L, N, O, P, Q, R, S, T, U j
	var y, k, z, V, l, W, A, B, n, C, X, o, Y, E d
	F = m.G0
	b = F - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l1
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, u(l0))) = H
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = K
	c = l0 + 56
	g = 0
	for {
		if g == 8 {
			break
		}
		G = *I(p.Add(a, base.MemoryEA(m, v(u(l3+36+g)), 0, 4)))
		switch G + 1 {
		case 0:
			f = b + 8
			r = b + 16
			*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = 4607182418800017408
			*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
			B = d(0)
			n = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
			if base.F64_lt(n, B) == 0 {
				o = n
			} else {
				C = base.F64_neg(n)
				*D(p.Add(a, v(u(f))+8)) = C
				X = *D(p.Add(a, u(f)))
				*D(p.Add(a, u(f))) = base.F64_neg(X)
				o = C
			}
			if base.F64_eq(o, d(0)) != 0 {
				E = B
			} else {
				Y = *D(p.Add(a, u(f)))
				E = base.F64_div(base.F64_mul(Y, d(1e+06)), o)
			}
			*D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = E
			P = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = P
			Q = *J(p.Add(a, u(r)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = Q
			R = *J(p.Add(a, v(u(b))+8))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = R
		default:
			if g != 0 {
				s = 64
			} else {
				s = 40
			}
			h = l2 + s
			S = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = S
			t = 16
			T = *J(p.Add(a, base.MemoryEA(m, v(u(h+t)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+t)), 0, 8))) = T
			w = 8
			U = *J(p.Add(a, base.MemoryEA(m, v(u(h+w)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+w)), 0, 8))) = U
		case 2:
			e = b + 8
			q = b + 16
			x = 4607182418800017408
			*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = x
			*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = x
			y = d(0)
			k = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
			if base.F64_lt(k, y) == 0 {
				l = k
			} else {
				z = base.F64_neg(k)
				*D(p.Add(a, v(u(e))+8)) = z
				V = *D(p.Add(a, u(e)))
				*D(p.Add(a, u(e))) = base.F64_neg(V)
				l = z
			}
			if base.F64_eq(l, d(0)) != 0 {
				A = y
			} else {
				W = *D(p.Add(a, u(e)))
				A = base.F64_div(base.F64_mul(W, d(1e+06)), l)
			}
			*D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = A
			L = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = L
			N = *J(p.Add(a, u(q)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = N
			O = *J(p.Add(a, v(u(b))+8))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = O
		}
		c = c + 64
		g = g + 4
		continue
		break
	}
	m.G0 = b + 32
	return
}
func Fn38128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var w, g, a, x, b, y, z, A, B, h, j, k, C, D, E, c i
	var l, n, o, F, G, H, d, q, r, s, I, J, K, e, t, u i
	var v, L, M, N, f i
	_ = y
	w = m.G0
	g = 176
	a = w - g
	m.G0 = a
	x = m.G0
	b = x - g
	m.G0 = b
	y = Fn38126(m, l0, l1, l2, l5)
	z = Fn38125(m, l5, l3, l2)
	if z == 0 {
	} else {
		base.MemoryCopy(m, b+8, l2, i(168))
		base.MemoryCopy(m, l2, l3, i(164))
		base.MemoryCopy(m, l3, b+8, i(164))
		A = Fn38125(m, l5, l2, l1)
		if A == 0 {
		} else {
			base.MemoryCopy(m, b+8, l1, i(168))
			base.MemoryCopy(m, l1, l2, i(164))
			base.MemoryCopy(m, l2, b+8, i(164))
			B = Fn38125(m, l5, l1, l0)
			if B == 0 {
			} else {
				base.MemoryCopy(m, b+8, l0, i(168))
				base.MemoryCopy(m, l0, l1, i(164))
				base.MemoryCopy(m, l1, b+8, i(164))
			}
		}
	}
	m.G0 = b + 176
	h = 36
	j = l4 + h
	k = l3 + h
	C = Fn29683(m, j, k)
	if C == 0 {
		D = Fn29684(m, j, k)
		if D != 0 {
			E = Fn38135(m, l4, l3)
			c = E
		} else {
			c = 0
		}
	} else {
		c = 1
	}
	if c == 0 {
	} else {
		base.MemoryCopy(m, a+8, l3, i(168))
		base.MemoryCopy(m, l3, l4, i(164))
		base.MemoryCopy(m, l4, a+8, i(164))
		l = 36
		n = l3 + l
		o = l2 + l
		F = Fn29683(m, n, o)
		if F == 0 {
			G = Fn29684(m, n, o)
			if G != 0 {
				H = Fn38135(m, l3, l2)
				d = H
			} else {
				d = 0
			}
		} else {
			d = 1
		}
		if d == 0 {
		} else {
			base.MemoryCopy(m, a+8, l2, i(168))
			base.MemoryCopy(m, l2, l3, i(164))
			base.MemoryCopy(m, l3, a+8, i(164))
			q = 36
			r = l2 + q
			s = l1 + q
			I = Fn29683(m, r, s)
			if I == 0 {
				J = Fn29684(m, r, s)
				if J != 0 {
					K = Fn38135(m, l2, l1)
					e = K
				} else {
					e = 0
				}
			} else {
				e = 1
			}
			if e == 0 {
			} else {
				base.MemoryCopy(m, a+8, l1, i(168))
				base.MemoryCopy(m, l1, l2, i(164))
				base.MemoryCopy(m, l2, a+8, i(164))
				t = 36
				u = l1 + t
				v = l0 + t
				L = Fn29683(m, u, v)
				if L == 0 {
					M = Fn29684(m, u, v)
					if M != 0 {
						N = Fn38135(m, l1, l0)
						f = N
					} else {
						f = 0
					}
				} else {
					f = 1
				}
				if f == 0 {
				} else {
					base.MemoryCopy(m, a+8, l0, i(168))
					base.MemoryCopy(m, l0, l1, i(164))
					base.MemoryCopy(m, l1, a+8, i(164))
				}
			}
		}
	}
	m.G0 = a + 176
	return
}
func Fn38148(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var o, h, b, q, c, r, s, t, w, x, d, y, z, A, B, C i
	var j, D, e, E, F, G, H, J, k, K, f, L, N, O, P, Q i
	var l, R, g, S, T, U, V, W, n i
	_ = r
	o = m.G0
	h = 176
	b = o - h
	m.G0 = b
	q = m.G0
	c = q - h
	m.G0 = c
	r = Fn38146(m, l0, l1, l2, l5)
	a = m.M
	s = Fn38145(m, l5, l3, l2)
	a = m.M
	if s == 0 {
	} else {
		base.MemoryCopy(m, c+8, l2, i(168))
		base.MemoryCopy(m, l2, l3, i(164))
		base.MemoryCopy(m, l3, c+8, i(164))
		t = Fn38145(m, l5, l2, l1)
		a = m.M
		if t == 0 {
		} else {
			base.MemoryCopy(m, c+8, l1, i(168))
			base.MemoryCopy(m, l1, l2, i(164))
			base.MemoryCopy(m, l2, c+8, i(164))
			w = Fn38145(m, l5, l1, l0)
			a = m.M
			if w == 0 {
			} else {
				base.MemoryCopy(m, c+8, l0, i(168))
				base.MemoryCopy(m, l0, l1, i(164))
				base.MemoryCopy(m, l1, c+8, i(164))
			}
		}
	}
	m.G0 = c + 176
	x = m.G0
	d = x - 16
	m.G0 = d
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 104, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 104, 4)))
	if y != z {
		B = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 160, 4)))
		C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 160, 4)))
		j = base.B2i32(B < C)
	} else {
		A = Fn38155(m, d+15, l4, l3)
		a = m.M
		j = A
	}
	m.G0 = d + 16
	if j == 0 {
	} else {
		base.MemoryCopy(m, b+8, l3, i(168))
		base.MemoryCopy(m, l3, l4, i(164))
		base.MemoryCopy(m, l4, b+8, i(164))
		D = m.G0
		e = D - 16
		m.G0 = e
		E = *I(p.Add(a, v(u(l3))+104))
		F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
		if E != F {
			H = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 160, 4)))
			J = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 160, 4)))
			k = base.B2i32(H < J)
		} else {
			G = Fn38155(m, e+15, l3, l2)
			a = m.M
			k = G
		}
		m.G0 = e + 16
		if k == 0 {
		} else {
			base.MemoryCopy(m, b+8, l2, i(168))
			base.MemoryCopy(m, l2, l3, i(164))
			base.MemoryCopy(m, l3, b+8, i(164))
			K = m.G0
			f = K - 16
			m.G0 = f
			L = *I(p.Add(a, v(u(l2))+104))
			N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
			if L != N {
				P = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 160, 4)))
				Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4)))
				l = base.B2i32(P < Q)
			} else {
				O = Fn38155(m, f+15, l2, l1)
				a = m.M
				l = O
			}
			m.G0 = f + 16
			if l == 0 {
			} else {
				base.MemoryCopy(m, b+8, l1, i(168))
				base.MemoryCopy(m, l1, l2, i(164))
				base.MemoryCopy(m, l2, b+8, i(164))
				R = m.G0
				g = R - 16
				m.G0 = g
				S = *I(p.Add(a, v(u(l1))+104))
				T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
				if S != T {
					V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4)))
					W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
					n = base.B2i32(V < W)
				} else {
					U = Fn38155(m, g+15, l1, l0)
					a = m.M
					n = U
				}
				m.G0 = g + 16
				if n == 0 {
				} else {
					base.MemoryCopy(m, b+8, l0, i(168))
					base.MemoryCopy(m, l0, l1, i(164))
					base.MemoryCopy(m, l1, b+8, i(164))
				}
			}
		}
	}
	m.G0 = b + 176
	return
}
func Fn38202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var w, g, a, x, b, y, z, A, B, h, j, k, C, D, E, c i
	var l, n, o, F, G, H, d, q, r, s, I, J, K, e, t, u i
	var v, L, M, N, f i
	_ = y
	w = m.G0
	g = 176
	a = w - g
	m.G0 = a
	x = m.G0
	b = x - g
	m.G0 = b
	y = Fn38200(m, l0, l1, l2, l5)
	z = Fn38199(m, l5, l3, l2)
	if z == 0 {
	} else {
		base.MemoryCopy(m, b+8, l2, i(168))
		base.MemoryCopy(m, l2, l3, i(164))
		base.MemoryCopy(m, l3, b+8, i(164))
		A = Fn38199(m, l5, l2, l1)
		if A == 0 {
		} else {
			base.MemoryCopy(m, b+8, l1, i(168))
			base.MemoryCopy(m, l1, l2, i(164))
			base.MemoryCopy(m, l2, b+8, i(164))
			B = Fn38199(m, l5, l1, l0)
			if B == 0 {
			} else {
				base.MemoryCopy(m, b+8, l0, i(168))
				base.MemoryCopy(m, l0, l1, i(164))
				base.MemoryCopy(m, l1, b+8, i(164))
			}
		}
	}
	m.G0 = b + 176
	h = 100
	j = l4 + h
	k = l3 + h
	C = Fn29683(m, j, k)
	if C == 0 {
		D = Fn29684(m, j, k)
		if D != 0 {
			E = Fn38209(m, l4, l3)
			c = E
		} else {
			c = 0
		}
	} else {
		c = 1
	}
	if c == 0 {
	} else {
		base.MemoryCopy(m, a+8, l3, i(168))
		base.MemoryCopy(m, l3, l4, i(164))
		base.MemoryCopy(m, l4, a+8, i(164))
		l = 100
		n = l3 + l
		o = l2 + l
		F = Fn29683(m, n, o)
		if F == 0 {
			G = Fn29684(m, n, o)
			if G != 0 {
				H = Fn38209(m, l3, l2)
				d = H
			} else {
				d = 0
			}
		} else {
			d = 1
		}
		if d == 0 {
		} else {
			base.MemoryCopy(m, a+8, l2, i(168))
			base.MemoryCopy(m, l2, l3, i(164))
			base.MemoryCopy(m, l3, a+8, i(164))
			q = 100
			r = l2 + q
			s = l1 + q
			I = Fn29683(m, r, s)
			if I == 0 {
				J = Fn29684(m, r, s)
				if J != 0 {
					K = Fn38209(m, l2, l1)
					e = K
				} else {
					e = 0
				}
			} else {
				e = 1
			}
			if e == 0 {
			} else {
				base.MemoryCopy(m, a+8, l1, i(168))
				base.MemoryCopy(m, l1, l2, i(164))
				base.MemoryCopy(m, l2, a+8, i(164))
				t = 100
				u = l1 + t
				v = l0 + t
				L = Fn29683(m, u, v)
				if L == 0 {
					M = Fn29684(m, u, v)
					if M != 0 {
						N = Fn38209(m, l1, l0)
						f = N
					} else {
						f = 0
					}
				} else {
					f = 1
				}
				if f == 0 {
				} else {
					base.MemoryCopy(m, a+8, l0, i(168))
					base.MemoryCopy(m, l0, l1, i(164))
					base.MemoryCopy(m, l1, a+8, i(164))
				}
			}
		}
	}
	m.G0 = a + 176
	return
}
func Fn38221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, b, c, g, G, e, q, f, r, s, h, t, w i
	var H, K, x, L, N, O, P, Q, R, S, T, U j
	var y, k, z, V, l, W, A, B, n, C, X, o, Y, E d
	F = m.G0
	b = F - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l1
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, u(l0))) = H
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = K
	c = l0 + 56
	g = 0
	for {
		if g == 8 {
			break
		}
		G = *I(p.Add(a, base.MemoryEA(m, v(u(l3+36+g)), 0, 4)))
		switch G + 1 {
		case 0:
			f = b + 8
			r = b + 16
			*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = 4607182418800017408
			*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
			B = d(0)
			n = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
			if base.F64_lt(n, B) == 0 {
				o = n
			} else {
				C = base.F64_neg(n)
				*D(p.Add(a, v(u(f))+8)) = C
				X = *D(p.Add(a, u(f)))
				*D(p.Add(a, u(f))) = base.F64_neg(X)
				o = C
			}
			if base.F64_eq(o, d(0)) != 0 {
				E = B
			} else {
				Y = *D(p.Add(a, u(f)))
				E = base.F64_div(base.F64_mul(Y, d(1e+06)), o)
			}
			*D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = E
			P = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = P
			Q = *J(p.Add(a, u(r)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = Q
			R = *J(p.Add(a, v(u(b))+8))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = R
		default:
			if g != 0 {
				s = 64
			} else {
				s = 40
			}
			h = l2 + s
			S = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = S
			t = 16
			T = *J(p.Add(a, base.MemoryEA(m, v(u(h+t)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+t)), 0, 8))) = T
			w = 8
			U = *J(p.Add(a, base.MemoryEA(m, v(u(h+w)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+w)), 0, 8))) = U
		case 2:
			e = b + 8
			q = b + 16
			x = 4607182418800017408
			*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = x
			*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = x
			y = d(0)
			k = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
			if base.F64_lt(k, y) == 0 {
				l = k
			} else {
				z = base.F64_neg(k)
				*D(p.Add(a, v(u(e))+8)) = z
				V = *D(p.Add(a, u(e)))
				*D(p.Add(a, u(e))) = base.F64_neg(V)
				l = z
			}
			if base.F64_eq(l, d(0)) != 0 {
				A = y
			} else {
				W = *D(p.Add(a, u(e)))
				A = base.F64_div(base.F64_mul(W, d(1e+06)), l)
			}
			*D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = A
			L = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = L
			N = *J(p.Add(a, u(q)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = N
			O = *J(p.Add(a, v(u(b))+8))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = O
		}
		c = c + 64
		g = g + 4
		continue
		break
	}
	m.G0 = b + 32
	return
}
func Fn38412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, b, c, g, G, e, q, f, r, s, h, t, w i
	var H, K, x, L, N, O, P, Q, R, S, T, U j
	var y, k, z, V, l, W, A, B, n, C, X, o, Y, E d
	F = m.G0
	b = F - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l1
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, u(l0))) = H
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = K
	c = l0 + 56
	g = 0
	for {
		if g == 8 {
			break
		}
		G = *I(p.Add(a, base.MemoryEA(m, v(u(l3+36+g)), 0, 4)))
		switch G + 1 {
		case 0:
			f = b + 8
			r = b + 16
			*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = 4607182418800017408
			*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
			B = d(0)
			n = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
			if base.F64_lt(n, B) == 0 {
				o = n
			} else {
				C = base.F64_neg(n)
				*D(p.Add(a, v(u(f))+8)) = C
				X = *D(p.Add(a, u(f)))
				*D(p.Add(a, u(f))) = base.F64_neg(X)
				o = C
			}
			if base.F64_eq(o, d(0)) != 0 {
				E = B
			} else {
				Y = *D(p.Add(a, u(f)))
				E = base.F64_div(base.F64_mul(Y, d(1e+06)), o)
			}
			*D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = E
			P = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = P
			Q = *J(p.Add(a, u(r)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = Q
			R = *J(p.Add(a, v(u(b))+8))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = R
		default:
			if g != 0 {
				s = 64
			} else {
				s = 40
			}
			h = l2 + s
			S = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = S
			t = 16
			T = *J(p.Add(a, base.MemoryEA(m, v(u(h+t)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+t)), 0, 8))) = T
			w = 8
			U = *J(p.Add(a, base.MemoryEA(m, v(u(h+w)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+w)), 0, 8))) = U
		case 2:
			e = b + 8
			q = b + 16
			x = 4607182418800017408
			*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = x
			*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = x
			y = d(0)
			k = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
			if base.F64_lt(k, y) == 0 {
				l = k
			} else {
				z = base.F64_neg(k)
				*D(p.Add(a, v(u(e))+8)) = z
				V = *D(p.Add(a, u(e)))
				*D(p.Add(a, u(e))) = base.F64_neg(V)
				l = z
			}
			if base.F64_eq(l, d(0)) != 0 {
				A = y
			} else {
				W = *D(p.Add(a, u(e)))
				A = base.F64_div(base.F64_mul(W, d(1e+06)), l)
			}
			*D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = A
			L = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = L
			N = *J(p.Add(a, u(q)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = N
			O = *J(p.Add(a, v(u(b))+8))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = O
		}
		c = c + 64
		g = g + 4
		continue
		break
	}
	m.G0 = b + 32
	return
}
func Fn38435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var w, g, a, x, b, y, z, A, B, h, j, k, C, D, E, c i
	var l, n, o, F, G, H, d, q, r, s, I, J, K, e, t, u i
	var v, L, M, N, f i
	_ = y
	w = m.G0
	g = 176
	a = w - g
	m.G0 = a
	x = m.G0
	b = x - g
	m.G0 = b
	y = Fn38433(m, l0, l1, l2, l5)
	z = Fn38432(m, l5, l3, l2)
	if z == 0 {
	} else {
		base.MemoryCopy(m, b+8, l2, i(168))
		base.MemoryCopy(m, l2, l3, i(164))
		base.MemoryCopy(m, l3, b+8, i(164))
		A = Fn38432(m, l5, l2, l1)
		if A == 0 {
		} else {
			base.MemoryCopy(m, b+8, l1, i(168))
			base.MemoryCopy(m, l1, l2, i(164))
			base.MemoryCopy(m, l2, b+8, i(164))
			B = Fn38432(m, l5, l1, l0)
			if B == 0 {
			} else {
				base.MemoryCopy(m, b+8, l0, i(168))
				base.MemoryCopy(m, l0, l1, i(164))
				base.MemoryCopy(m, l1, b+8, i(164))
			}
		}
	}
	m.G0 = b + 176
	h = 36
	j = l4 + h
	k = l3 + h
	C = Fn29683(m, j, k)
	if C == 0 {
		D = Fn29684(m, j, k)
		if D != 0 {
			E = Fn38442(m, l4, l3)
			c = E
		} else {
			c = 0
		}
	} else {
		c = 1
	}
	if c == 0 {
	} else {
		base.MemoryCopy(m, a+8, l3, i(168))
		base.MemoryCopy(m, l3, l4, i(164))
		base.MemoryCopy(m, l4, a+8, i(164))
		l = 36
		n = l3 + l
		o = l2 + l
		F = Fn29683(m, n, o)
		if F == 0 {
			G = Fn29684(m, n, o)
			if G != 0 {
				H = Fn38442(m, l3, l2)
				d = H
			} else {
				d = 0
			}
		} else {
			d = 1
		}
		if d == 0 {
		} else {
			base.MemoryCopy(m, a+8, l2, i(168))
			base.MemoryCopy(m, l2, l3, i(164))
			base.MemoryCopy(m, l3, a+8, i(164))
			q = 36
			r = l2 + q
			s = l1 + q
			I = Fn29683(m, r, s)
			if I == 0 {
				J = Fn29684(m, r, s)
				if J != 0 {
					K = Fn38442(m, l2, l1)
					e = K
				} else {
					e = 0
				}
			} else {
				e = 1
			}
			if e == 0 {
			} else {
				base.MemoryCopy(m, a+8, l1, i(168))
				base.MemoryCopy(m, l1, l2, i(164))
				base.MemoryCopy(m, l2, a+8, i(164))
				t = 36
				u = l1 + t
				v = l0 + t
				L = Fn29683(m, u, v)
				if L == 0 {
					M = Fn29684(m, u, v)
					if M != 0 {
						N = Fn38442(m, l1, l0)
						f = N
					} else {
						f = 0
					}
				} else {
					f = 1
				}
				if f == 0 {
				} else {
					base.MemoryCopy(m, a+8, l0, i(168))
					base.MemoryCopy(m, l0, l1, i(164))
					base.MemoryCopy(m, l1, a+8, i(164))
				}
			}
		}
	}
	m.G0 = a + 176
	return
}
func Fn38455(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var o, h, b, q, c, r, s, t, w, x, d, y, z, A, B, C i
	var j, D, e, E, F, G, H, J, k, K, f, L, N, O, P, Q i
	var l, R, g, S, T, U, V, W, n i
	_ = r
	o = m.G0
	h = 176
	b = o - h
	m.G0 = b
	q = m.G0
	c = q - h
	m.G0 = c
	r = Fn38453(m, l0, l1, l2, l5)
	a = m.M
	s = Fn38452(m, l5, l3, l2)
	a = m.M
	if s == 0 {
	} else {
		base.MemoryCopy(m, c+8, l2, i(168))
		base.MemoryCopy(m, l2, l3, i(164))
		base.MemoryCopy(m, l3, c+8, i(164))
		t = Fn38452(m, l5, l2, l1)
		a = m.M
		if t == 0 {
		} else {
			base.MemoryCopy(m, c+8, l1, i(168))
			base.MemoryCopy(m, l1, l2, i(164))
			base.MemoryCopy(m, l2, c+8, i(164))
			w = Fn38452(m, l5, l1, l0)
			a = m.M
			if w == 0 {
			} else {
				base.MemoryCopy(m, c+8, l0, i(168))
				base.MemoryCopy(m, l0, l1, i(164))
				base.MemoryCopy(m, l1, c+8, i(164))
			}
		}
	}
	m.G0 = c + 176
	x = m.G0
	d = x - 16
	m.G0 = d
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 104, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 104, 4)))
	if y != z {
		B = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 160, 4)))
		C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 160, 4)))
		j = base.B2i32(B < C)
	} else {
		A = Fn38462(m, d+15, l4, l3)
		a = m.M
		j = A
	}
	m.G0 = d + 16
	if j == 0 {
	} else {
		base.MemoryCopy(m, b+8, l3, i(168))
		base.MemoryCopy(m, l3, l4, i(164))
		base.MemoryCopy(m, l4, b+8, i(164))
		D = m.G0
		e = D - 16
		m.G0 = e
		E = *I(p.Add(a, v(u(l3))+104))
		F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
		if E != F {
			H = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 160, 4)))
			J = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 160, 4)))
			k = base.B2i32(H < J)
		} else {
			G = Fn38462(m, e+15, l3, l2)
			a = m.M
			k = G
		}
		m.G0 = e + 16
		if k == 0 {
		} else {
			base.MemoryCopy(m, b+8, l2, i(168))
			base.MemoryCopy(m, l2, l3, i(164))
			base.MemoryCopy(m, l3, b+8, i(164))
			K = m.G0
			f = K - 16
			m.G0 = f
			L = *I(p.Add(a, v(u(l2))+104))
			N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
			if L != N {
				P = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 160, 4)))
				Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4)))
				l = base.B2i32(P < Q)
			} else {
				O = Fn38462(m, f+15, l2, l1)
				a = m.M
				l = O
			}
			m.G0 = f + 16
			if l == 0 {
			} else {
				base.MemoryCopy(m, b+8, l1, i(168))
				base.MemoryCopy(m, l1, l2, i(164))
				base.MemoryCopy(m, l2, b+8, i(164))
				R = m.G0
				g = R - 16
				m.G0 = g
				S = *I(p.Add(a, v(u(l1))+104))
				T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
				if S != T {
					V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4)))
					W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
					n = base.B2i32(V < W)
				} else {
					U = Fn38462(m, g+15, l1, l0)
					a = m.M
					n = U
				}
				m.G0 = g + 16
				if n == 0 {
				} else {
					base.MemoryCopy(m, b+8, l0, i(168))
					base.MemoryCopy(m, l0, l1, i(164))
					base.MemoryCopy(m, l1, b+8, i(164))
				}
			}
		}
	}
	m.G0 = b + 176
	return
}
func Fn38504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var w, g, a, x, b, y, z, A, B, h, j, k, C, D, E, c i
	var l, n, o, F, G, H, d, q, r, s, I, J, K, e, t, u i
	var v, L, M, N, f i
	_ = y
	w = m.G0
	g = 176
	a = w - g
	m.G0 = a
	x = m.G0
	b = x - g
	m.G0 = b
	y = Fn38502(m, l0, l1, l2, l5)
	z = Fn38501(m, l5, l3, l2)
	if z == 0 {
	} else {
		base.MemoryCopy(m, b+8, l2, i(168))
		base.MemoryCopy(m, l2, l3, i(164))
		base.MemoryCopy(m, l3, b+8, i(164))
		A = Fn38501(m, l5, l2, l1)
		if A == 0 {
		} else {
			base.MemoryCopy(m, b+8, l1, i(168))
			base.MemoryCopy(m, l1, l2, i(164))
			base.MemoryCopy(m, l2, b+8, i(164))
			B = Fn38501(m, l5, l1, l0)
			if B == 0 {
			} else {
				base.MemoryCopy(m, b+8, l0, i(168))
				base.MemoryCopy(m, l0, l1, i(164))
				base.MemoryCopy(m, l1, b+8, i(164))
			}
		}
	}
	m.G0 = b + 176
	h = 100
	j = l4 + h
	k = l3 + h
	C = Fn29683(m, j, k)
	if C == 0 {
		D = Fn29684(m, j, k)
		if D != 0 {
			E = Fn38511(m, l4, l3)
			c = E
		} else {
			c = 0
		}
	} else {
		c = 1
	}
	if c == 0 {
	} else {
		base.MemoryCopy(m, a+8, l3, i(168))
		base.MemoryCopy(m, l3, l4, i(164))
		base.MemoryCopy(m, l4, a+8, i(164))
		l = 100
		n = l3 + l
		o = l2 + l
		F = Fn29683(m, n, o)
		if F == 0 {
			G = Fn29684(m, n, o)
			if G != 0 {
				H = Fn38511(m, l3, l2)
				d = H
			} else {
				d = 0
			}
		} else {
			d = 1
		}
		if d == 0 {
		} else {
			base.MemoryCopy(m, a+8, l2, i(168))
			base.MemoryCopy(m, l2, l3, i(164))
			base.MemoryCopy(m, l3, a+8, i(164))
			q = 100
			r = l2 + q
			s = l1 + q
			I = Fn29683(m, r, s)
			if I == 0 {
				J = Fn29684(m, r, s)
				if J != 0 {
					K = Fn38511(m, l2, l1)
					e = K
				} else {
					e = 0
				}
			} else {
				e = 1
			}
			if e == 0 {
			} else {
				base.MemoryCopy(m, a+8, l1, i(168))
				base.MemoryCopy(m, l1, l2, i(164))
				base.MemoryCopy(m, l2, a+8, i(164))
				t = 100
				u = l1 + t
				v = l0 + t
				L = Fn29683(m, u, v)
				if L == 0 {
					M = Fn29684(m, u, v)
					if M != 0 {
						N = Fn38511(m, l1, l0)
						f = N
					} else {
						f = 0
					}
				} else {
					f = 1
				}
				if f == 0 {
				} else {
					base.MemoryCopy(m, a+8, l0, i(168))
					base.MemoryCopy(m, l0, l1, i(164))
					base.MemoryCopy(m, l1, a+8, i(164))
				}
			}
		}
	}
	m.G0 = a + 176
	return
}
func Fn38537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, b, c, g, G, e, q, f, r, s, h, t, w i
	var H, K, x, L, N, O, P, Q, R, S, T, U j
	var y, k, z, V, l, W, A, B, n, C, X, o, Y, E d
	F = m.G0
	b = F - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l1
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, u(l0))) = H
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = K
	c = l0 + 56
	g = 0
	for {
		if g == 8 {
			break
		}
		G = *I(p.Add(a, base.MemoryEA(m, v(u(l3+36+g)), 0, 4)))
		switch G + 1 {
		case 0:
			f = b + 8
			r = b + 16
			*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = 4607182418800017408
			*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
			B = d(0)
			n = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
			if base.F64_lt(n, B) == 0 {
				o = n
			} else {
				C = base.F64_neg(n)
				*D(p.Add(a, v(u(f))+8)) = C
				X = *D(p.Add(a, u(f)))
				*D(p.Add(a, u(f))) = base.F64_neg(X)
				o = C
			}
			if base.F64_eq(o, d(0)) != 0 {
				E = B
			} else {
				Y = *D(p.Add(a, u(f)))
				E = base.F64_div(base.F64_mul(Y, d(1e+06)), o)
			}
			*D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = E
			P = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = P
			Q = *J(p.Add(a, u(r)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = Q
			R = *J(p.Add(a, v(u(b))+8))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = R
		default:
			if g != 0 {
				s = 64
			} else {
				s = 40
			}
			h = l2 + s
			S = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = S
			t = 16
			T = *J(p.Add(a, base.MemoryEA(m, v(u(h+t)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+t)), 0, 8))) = T
			w = 8
			U = *J(p.Add(a, base.MemoryEA(m, v(u(h+w)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+w)), 0, 8))) = U
		case 2:
			e = b + 8
			q = b + 16
			x = 4607182418800017408
			*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = x
			*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = x
			y = d(0)
			k = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
			if base.F64_lt(k, y) == 0 {
				l = k
			} else {
				z = base.F64_neg(k)
				*D(p.Add(a, v(u(e))+8)) = z
				V = *D(p.Add(a, u(e)))
				*D(p.Add(a, u(e))) = base.F64_neg(V)
				l = z
			}
			if base.F64_eq(l, d(0)) != 0 {
				A = y
			} else {
				W = *D(p.Add(a, u(e)))
				A = base.F64_div(base.F64_mul(W, d(1e+06)), l)
			}
			*D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = A
			L = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = L
			N = *J(p.Add(a, u(q)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = N
			O = *J(p.Add(a, v(u(b))+8))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = O
		}
		c = c + 64
		g = g + 4
		continue
		break
	}
	m.G0 = b + 32
	return
}
func Fn38643(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var x, y, c, z, A, C, E, F, G, H, J, K, L, N, O, P i
	var Q, R, S, T, g, U, V, W, X, Y, Z, aa, ab, h, ac, ad i
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at i
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, j, aG, k, l i
	var aH, e, aI, aJ, n, o, aK, aL, aM, aN, q, aO, r, s, aP, f i
	var aQ, aR, t, aS, w, aT, aU, aV, aW, aX, aY, aZ, a0, a1 i
	var a2, a3, a4, a5 d
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	c = x + y*20
	z = *I(p.Add(a, v(u(l2))+88))
	switch z {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	default:
	}
a:
	return
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = l2
	goto a
f:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 152, 4)))
	if aw != 0 {
		goto a
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 1))))
	if ay != 70 {
		goto i
	}
	az = 1
	*B(p.Add(a, v(u(l1))+9)) = b(az)
j:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 44, 4)))
	aE = m.T0[aD].(func(*base.Module, i) i)(m, l3)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto c
	}
	if aE != 2 {
		o = 1
		goto k
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	k = aG + -24
	l = 0
	aH = m.G0
	e = aH - 16
	m.G0 = e
	a2 = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = a2
	a3 = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*D(p.Add(a, u(e))) = a3
	aI = Fn29370(m, e+8, e)
	a = m.M
	if aI == l {
		n = l
		goto l
	}
	aJ = Fn29440(m, j, k)
	a = m.M
	n = aJ
l:
	m.G0 = e + 16
	o = n ^ 1
k:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 44, 4)))
	aM = m.T0[aL].(func(*base.Module, i) i)(m, c)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto c
	}
	if aM != 2 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	r = aO + -24
	s = 0
	aP = m.G0
	f = aP - 16
	m.G0 = f
	a4 = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = a4
	a5 = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	*D(p.Add(a, u(f))) = a5
	aQ = Fn29370(m, f+8, f)
	a = m.M
	if aQ == s {
		t = s
		goto m
	}
	aR = Fn29440(m, q, r)
	a = m.M
	t = aR
m:
	m.G0 = f + 16
	if o&t != 1 {
		goto a
	}
	aS = *I(p.Add(a, v(u(l1))+12))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(aS)), 2, 1))))
	if w == 70 {
		goto n
	}
	if w != 48 {
		goto o
	}
n:
	aT = 1
	*B(p.Add(a, v(u(l1))+9)) = b(aT)
p:
	if l7 == 0 {
		goto b
	}
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))))
	if aW != 1 {
		goto b
	}
	aX = *I(p.Add(a, v(u(l1))+12))
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(aX)), 5, 1))))
	if aY != 70 {
		goto q
	}
	aZ = 1
	*B(p.Add(a, v(u(l1))+9)) = b(aZ)
r:
	goto b
h:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 44, 4)))
	Z = m.T0[Y].(func(*base.Module, i) i)(m, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	if Z != 2 {
		goto a
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 2, 1))))
	if h == 70 {
		goto s
	}
	if h != 48 {
		goto t
	}
s:
	ac = 1
	*B(p.Add(a, v(u(l1))+9)) = b(ac)
u:
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))))
	if af != 1 {
		goto v
	}
	ag = *I(p.Add(a, v(u(l1))+12))
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 3, 1))))
	if ah != 70 {
		goto w
	}
	ai = 1
	*B(p.Add(a, v(u(l1))+9)) = b(ai)
d:
	if l7 == 0 {
		goto a
	}
	aq = i(*B(p.Add(a, u(l5))))
	if aq != 1 {
		goto a
	}
	ar = *I(p.Add(a, v(u(l1))+12))
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 5, 1))))
	if as != 70 {
		goto x
	}
	at = 1
	*B(p.Add(a, v(u(l1))+9)) = b(at)
y:
	return
g:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 44, 4)))
	E = m.T0[C].(func(*base.Module, i) i)(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	if E != 2 {
		goto a
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))))
	if G != 1 {
		goto z
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 3, 1))))
	if J != 70 {
		goto A
	}
	K = 1
	*B(p.Add(a, v(u(l1))+9)) = b(K)
e:
	T = *I(p.Add(a, v(u(l1))+12))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 2, 1))))
	if g == 70 {
		goto B
	}
	if g != 48 {
		goto C
	}
B:
	U = 1
	*B(p.Add(a, v(u(l1))+9)) = b(U)
D:
	goto b
c:
	return
z:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	if P != 70 {
		goto E
	}
	Q = 1
	*B(p.Add(a, v(u(l1))+9)) = b(Q)
F:
	goto e
A:
	L = i(*B(p.Add(a, v(u(l1))+3)))
	if 245 < u((L+-58)&255) {
		goto G
	}
	N = 48
	*B(p.Add(a, v(u(l1))+3)) = b(N)
G:
	goto e
E:
	R = i(*B(p.Add(a, u(l1))))
	if 245 < u((R+-58)&255) {
		goto H
	}
	S = 48
	*B(p.Add(a, u(l1))) = b(S)
H:
	goto F
C:
	V = i(*B(p.Add(a, v(u(l1))+2)))
	if 246 < u((V+-58)&255) {
		goto I
	}
	W = 49
	*B(p.Add(a, v(u(l1))+2)) = b(W)
I:
	goto D
t:
	ad = i(*B(p.Add(a, v(u(l1))+2)))
	if 246 < u((ad+-58)&255) {
		goto J
	}
	ae = 49
	*B(p.Add(a, v(u(l1))+2)) = b(ae)
J:
	goto u
v:
	al = *I(p.Add(a, v(u(l1))+12))
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	if am != 70 {
		goto K
	}
	an = 1
	*B(p.Add(a, v(u(l1))+9)) = b(an)
L:
	goto d
w:
	aj = i(*B(p.Add(a, v(u(l1))+3)))
	if 245 < u((aj+-58)&255) {
		goto M
	}
	ak = 48
	*B(p.Add(a, v(u(l1))+3)) = b(ak)
M:
	goto d
K:
	ao = i(*B(p.Add(a, u(l1))))
	if 245 < u((ao+-58)&255) {
		goto N
	}
	ap = 48
	*B(p.Add(a, u(l1))) = b(ap)
N:
	goto L
x:
	au = i(*B(p.Add(a, v(u(l1))+5)))
	if 245 < u((au+-58)&255) {
		goto O
	}
	av = 48
	*B(p.Add(a, v(u(l1))+5)) = b(av)
O:
	goto y
i:
	aA = i(*B(p.Add(a, u(l1))))
	if 245 < u((aA+-58)&255) {
		goto P
	}
	aB = 48
	*B(p.Add(a, u(l1))) = b(aB)
P:
	goto j
o:
	aU = i(*B(p.Add(a, v(u(l1))+2)))
	if 246 < u((aU+-58)&255) {
		goto Q
	}
	aV = 49
	*B(p.Add(a, v(u(l1))+2)) = b(aV)
Q:
	goto p
q:
	a0 = i(*B(p.Add(a, v(u(l1))+5)))
	if 245 < u((a0+-58)&255) {
		goto R
	}
	a1 = 48
	*B(p.Add(a, v(u(l1))+5)) = b(a1)
R:
	goto r
}
func Fn38699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, b, c, g, G, e, q, f, r, s, h, t, w i
	var H, K, x, L, N, O, P, Q, R, S, T, U j
	var y, k, z, V, l, W, A, B, n, C, X, o, Y, E d
	F = m.G0
	b = F - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l1
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, u(l0))) = H
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = K
	c = l0 + 56
	g = 0
	for {
		if g == 8 {
			break
		}
		G = *I(p.Add(a, base.MemoryEA(m, v(u(l3+36+g)), 0, 4)))
		switch G + 1 {
		case 0:
			f = b + 8
			r = b + 16
			*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = 4607182418800017408
			*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
			B = d(0)
			n = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
			if base.F64_lt(n, B) == 0 {
				o = n
			} else {
				C = base.F64_neg(n)
				*D(p.Add(a, v(u(f))+8)) = C
				X = *D(p.Add(a, u(f)))
				*D(p.Add(a, u(f))) = base.F64_neg(X)
				o = C
			}
			if base.F64_eq(o, d(0)) != 0 {
				E = B
			} else {
				Y = *D(p.Add(a, u(f)))
				E = base.F64_div(base.F64_mul(Y, d(1e+06)), o)
			}
			*D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = E
			P = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = P
			Q = *J(p.Add(a, u(r)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = Q
			R = *J(p.Add(a, v(u(b))+8))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = R
		default:
			if g != 0 {
				s = 64
			} else {
				s = 40
			}
			h = l2 + s
			S = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = S
			t = 16
			T = *J(p.Add(a, base.MemoryEA(m, v(u(h+t)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+t)), 0, 8))) = T
			w = 8
			U = *J(p.Add(a, base.MemoryEA(m, v(u(h+w)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+w)), 0, 8))) = U
		case 2:
			e = b + 8
			q = b + 16
			x = 4607182418800017408
			*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = x
			*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = x
			y = d(0)
			k = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
			if base.F64_lt(k, y) == 0 {
				l = k
			} else {
				z = base.F64_neg(k)
				*D(p.Add(a, v(u(e))+8)) = z
				V = *D(p.Add(a, u(e)))
				*D(p.Add(a, u(e))) = base.F64_neg(V)
				l = z
			}
			if base.F64_eq(l, d(0)) != 0 {
				A = y
			} else {
				W = *D(p.Add(a, u(e)))
				A = base.F64_div(base.F64_mul(W, d(1e+06)), l)
			}
			*D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = A
			L = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = L
			N = *J(p.Add(a, u(q)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = N
			O = *J(p.Add(a, v(u(b))+8))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = O
		}
		c = c + 64
		g = g + 4
		continue
		break
	}
	m.G0 = b + 32
	return
}
func Fn38720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var w, g, a, x, b, y, z, A, B, h, j, k, C, D, E, c i
	var l, n, o, F, G, H, d, q, r, s, I, J, K, e, t, u i
	var v, L, M, N, f i
	_ = y
	w = m.G0
	g = 176
	a = w - g
	m.G0 = a
	x = m.G0
	b = x - g
	m.G0 = b
	y = Fn38718(m, l0, l1, l2, l5)
	z = Fn38717(m, l5, l3, l2)
	if z == 0 {
	} else {
		base.MemoryCopy(m, b+8, l2, i(168))
		base.MemoryCopy(m, l2, l3, i(164))
		base.MemoryCopy(m, l3, b+8, i(164))
		A = Fn38717(m, l5, l2, l1)
		if A == 0 {
		} else {
			base.MemoryCopy(m, b+8, l1, i(168))
			base.MemoryCopy(m, l1, l2, i(164))
			base.MemoryCopy(m, l2, b+8, i(164))
			B = Fn38717(m, l5, l1, l0)
			if B == 0 {
			} else {
				base.MemoryCopy(m, b+8, l0, i(168))
				base.MemoryCopy(m, l0, l1, i(164))
				base.MemoryCopy(m, l1, b+8, i(164))
			}
		}
	}
	m.G0 = b + 176
	h = 36
	j = l4 + h
	k = l3 + h
	C = Fn29683(m, j, k)
	if C == 0 {
		D = Fn29684(m, j, k)
		if D != 0 {
			E = Fn38727(m, l4, l3)
			c = E
		} else {
			c = 0
		}
	} else {
		c = 1
	}
	if c == 0 {
	} else {
		base.MemoryCopy(m, a+8, l3, i(168))
		base.MemoryCopy(m, l3, l4, i(164))
		base.MemoryCopy(m, l4, a+8, i(164))
		l = 36
		n = l3 + l
		o = l2 + l
		F = Fn29683(m, n, o)
		if F == 0 {
			G = Fn29684(m, n, o)
			if G != 0 {
				H = Fn38727(m, l3, l2)
				d = H
			} else {
				d = 0
			}
		} else {
			d = 1
		}
		if d == 0 {
		} else {
			base.MemoryCopy(m, a+8, l2, i(168))
			base.MemoryCopy(m, l2, l3, i(164))
			base.MemoryCopy(m, l3, a+8, i(164))
			q = 36
			r = l2 + q
			s = l1 + q
			I = Fn29683(m, r, s)
			if I == 0 {
				J = Fn29684(m, r, s)
				if J != 0 {
					K = Fn38727(m, l2, l1)
					e = K
				} else {
					e = 0
				}
			} else {
				e = 1
			}
			if e == 0 {
			} else {
				base.MemoryCopy(m, a+8, l1, i(168))
				base.MemoryCopy(m, l1, l2, i(164))
				base.MemoryCopy(m, l2, a+8, i(164))
				t = 36
				u = l1 + t
				v = l0 + t
				L = Fn29683(m, u, v)
				if L == 0 {
					M = Fn29684(m, u, v)
					if M != 0 {
						N = Fn38727(m, l1, l0)
						f = N
					} else {
						f = 0
					}
				} else {
					f = 1
				}
				if f == 0 {
				} else {
					base.MemoryCopy(m, a+8, l0, i(168))
					base.MemoryCopy(m, l0, l1, i(164))
					base.MemoryCopy(m, l1, a+8, i(164))
				}
			}
		}
	}
	m.G0 = a + 176
	return
}
func Fn38740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var o, h, b, q, c, r, s, t, w, x, d, y, z, A, B, C i
	var j, D, e, E, F, G, H, J, k, K, f, L, N, O, P, Q i
	var l, R, g, S, T, U, V, W, n i
	_ = r
	o = m.G0
	h = 176
	b = o - h
	m.G0 = b
	q = m.G0
	c = q - h
	m.G0 = c
	r = Fn38738(m, l0, l1, l2, l5)
	a = m.M
	s = Fn38737(m, l5, l3, l2)
	a = m.M
	if s == 0 {
	} else {
		base.MemoryCopy(m, c+8, l2, i(168))
		base.MemoryCopy(m, l2, l3, i(164))
		base.MemoryCopy(m, l3, c+8, i(164))
		t = Fn38737(m, l5, l2, l1)
		a = m.M
		if t == 0 {
		} else {
			base.MemoryCopy(m, c+8, l1, i(168))
			base.MemoryCopy(m, l1, l2, i(164))
			base.MemoryCopy(m, l2, c+8, i(164))
			w = Fn38737(m, l5, l1, l0)
			a = m.M
			if w == 0 {
			} else {
				base.MemoryCopy(m, c+8, l0, i(168))
				base.MemoryCopy(m, l0, l1, i(164))
				base.MemoryCopy(m, l1, c+8, i(164))
			}
		}
	}
	m.G0 = c + 176
	x = m.G0
	d = x - 16
	m.G0 = d
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 104, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 104, 4)))
	if y != z {
		B = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 160, 4)))
		C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 160, 4)))
		j = base.B2i32(B < C)
	} else {
		A = Fn38747(m, d+15, l4, l3)
		a = m.M
		j = A
	}
	m.G0 = d + 16
	if j == 0 {
	} else {
		base.MemoryCopy(m, b+8, l3, i(168))
		base.MemoryCopy(m, l3, l4, i(164))
		base.MemoryCopy(m, l4, b+8, i(164))
		D = m.G0
		e = D - 16
		m.G0 = e
		E = *I(p.Add(a, v(u(l3))+104))
		F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
		if E != F {
			H = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 160, 4)))
			J = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 160, 4)))
			k = base.B2i32(H < J)
		} else {
			G = Fn38747(m, e+15, l3, l2)
			a = m.M
			k = G
		}
		m.G0 = e + 16
		if k == 0 {
		} else {
			base.MemoryCopy(m, b+8, l2, i(168))
			base.MemoryCopy(m, l2, l3, i(164))
			base.MemoryCopy(m, l3, b+8, i(164))
			K = m.G0
			f = K - 16
			m.G0 = f
			L = *I(p.Add(a, v(u(l2))+104))
			N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
			if L != N {
				P = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 160, 4)))
				Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4)))
				l = base.B2i32(P < Q)
			} else {
				O = Fn38747(m, f+15, l2, l1)
				a = m.M
				l = O
			}
			m.G0 = f + 16
			if l == 0 {
			} else {
				base.MemoryCopy(m, b+8, l1, i(168))
				base.MemoryCopy(m, l1, l2, i(164))
				base.MemoryCopy(m, l2, b+8, i(164))
				R = m.G0
				g = R - 16
				m.G0 = g
				S = *I(p.Add(a, v(u(l1))+104))
				T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
				if S != T {
					V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4)))
					W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
					n = base.B2i32(V < W)
				} else {
					U = Fn38747(m, g+15, l1, l0)
					a = m.M
					n = U
				}
				m.G0 = g + 16
				if n == 0 {
				} else {
					base.MemoryCopy(m, b+8, l0, i(168))
					base.MemoryCopy(m, l0, l1, i(164))
					base.MemoryCopy(m, l1, b+8, i(164))
				}
			}
		}
	}
	m.G0 = b + 176
	return
}
func Fn38782(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var w, g, a, x, b, y, z, A, B, h, j, k, C, D, E, c i
	var l, n, o, F, G, H, d, q, r, s, I, J, K, e, t, u i
	var v, L, M, N, f i
	_ = y
	w = m.G0
	g = 176
	a = w - g
	m.G0 = a
	x = m.G0
	b = x - g
	m.G0 = b
	y = Fn38780(m, l0, l1, l2, l5)
	z = Fn38779(m, l5, l3, l2)
	if z == 0 {
	} else {
		base.MemoryCopy(m, b+8, l2, i(168))
		base.MemoryCopy(m, l2, l3, i(164))
		base.MemoryCopy(m, l3, b+8, i(164))
		A = Fn38779(m, l5, l2, l1)
		if A == 0 {
		} else {
			base.MemoryCopy(m, b+8, l1, i(168))
			base.MemoryCopy(m, l1, l2, i(164))
			base.MemoryCopy(m, l2, b+8, i(164))
			B = Fn38779(m, l5, l1, l0)
			if B == 0 {
			} else {
				base.MemoryCopy(m, b+8, l0, i(168))
				base.MemoryCopy(m, l0, l1, i(164))
				base.MemoryCopy(m, l1, b+8, i(164))
			}
		}
	}
	m.G0 = b + 176
	h = 100
	j = l4 + h
	k = l3 + h
	C = Fn29683(m, j, k)
	if C == 0 {
		D = Fn29684(m, j, k)
		if D != 0 {
			E = Fn38789(m, l4, l3)
			c = E
		} else {
			c = 0
		}
	} else {
		c = 1
	}
	if c == 0 {
	} else {
		base.MemoryCopy(m, a+8, l3, i(168))
		base.MemoryCopy(m, l3, l4, i(164))
		base.MemoryCopy(m, l4, a+8, i(164))
		l = 100
		n = l3 + l
		o = l2 + l
		F = Fn29683(m, n, o)
		if F == 0 {
			G = Fn29684(m, n, o)
			if G != 0 {
				H = Fn38789(m, l3, l2)
				d = H
			} else {
				d = 0
			}
		} else {
			d = 1
		}
		if d == 0 {
		} else {
			base.MemoryCopy(m, a+8, l2, i(168))
			base.MemoryCopy(m, l2, l3, i(164))
			base.MemoryCopy(m, l3, a+8, i(164))
			q = 100
			r = l2 + q
			s = l1 + q
			I = Fn29683(m, r, s)
			if I == 0 {
				J = Fn29684(m, r, s)
				if J != 0 {
					K = Fn38789(m, l2, l1)
					e = K
				} else {
					e = 0
				}
			} else {
				e = 1
			}
			if e == 0 {
			} else {
				base.MemoryCopy(m, a+8, l1, i(168))
				base.MemoryCopy(m, l1, l2, i(164))
				base.MemoryCopy(m, l2, a+8, i(164))
				t = 100
				u = l1 + t
				v = l0 + t
				L = Fn29683(m, u, v)
				if L == 0 {
					M = Fn29684(m, u, v)
					if M != 0 {
						N = Fn38789(m, l1, l0)
						f = N
					} else {
						f = 0
					}
				} else {
					f = 1
				}
				if f == 0 {
				} else {
					base.MemoryCopy(m, a+8, l0, i(168))
					base.MemoryCopy(m, l0, l1, i(164))
					base.MemoryCopy(m, l1, a+8, i(164))
				}
			}
		}
	}
	m.G0 = a + 176
	return
}
func Fn38886(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var q, r, c, s, t, w, x, y, z, A, C, D, E, F, G, H i
	var J, K, L, N, f, O, P, Q, R, S, T, U, V, g, W, X i
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an i
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, h i
	var d, j, aD, k, aE, aF, aG, aH, aI, aJ, aK, l, e, n, aL, aM i
	var o, aN, aO, aP, aQ, aR, aS, aT, aU, aV i
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	c = q + r*20
	s = *I(p.Add(a, v(u(l2))+88))
	switch s {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	default:
	}
a:
	return
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = l2
	goto a
f:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 152, 4)))
	if aq != 0 {
		goto a
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))))
	if as != 70 {
		goto i
	}
	at = 1
	*B(p.Add(a, v(u(l1))+9)) = b(at)
j:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 44, 4)))
	ay = m.T0[ax].(func(*base.Module, i) i)(m, l3)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto c
	}
	if ay != 2 {
		k = 1
		goto k
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	aC = m.G0
	h = 32
	d = aC - h
	m.G0 = d
	j = d + 16
	Fn29839(m, aA, j)
	a = m.M
	Fn29839(m, aB+-24, d)
	a = m.M
	aD = Fn29840(m, j, d)
	a = m.M
	m.G0 = d + h
	k = aD ^ 1
k:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 44, 4)))
	aG = m.T0[aF].(func(*base.Module, i) i)(m, c)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto c
	}
	if aG != 2 {
		goto a
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	aK = m.G0
	l = 32
	e = aK - l
	m.G0 = e
	n = e + 16
	Fn29839(m, aI, n)
	a = m.M
	Fn29839(m, aJ+-24, e)
	a = m.M
	aL = Fn29840(m, n, e)
	a = m.M
	m.G0 = e + l
	if k&aL != 1 {
		goto a
	}
	aM = *I(p.Add(a, v(u(l1))+12))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(aM)), 2, 1))))
	if o == 70 {
		goto l
	}
	if o != 48 {
		goto m
	}
l:
	aN = 1
	*B(p.Add(a, v(u(l1))+9)) = b(aN)
n:
	if l7 == 0 {
		goto b
	}
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))))
	if aQ != 1 {
		goto b
	}
	aR = *I(p.Add(a, v(u(l1))+12))
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(aR)), 5, 1))))
	if aS != 70 {
		goto o
	}
	aT = 1
	*B(p.Add(a, v(u(l1))+9)) = b(aT)
p:
	goto b
h:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 44, 4)))
	T = m.T0[S].(func(*base.Module, i) i)(m, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	if T != 2 {
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 2, 1))))
	if g == 70 {
		goto q
	}
	if g != 48 {
		goto r
	}
q:
	W = 1
	*B(p.Add(a, v(u(l1))+9)) = b(W)
s:
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))))
	if Z != 1 {
		goto t
	}
	aa = *I(p.Add(a, v(u(l1))+12))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 3, 1))))
	if ab != 70 {
		goto u
	}
	ac = 1
	*B(p.Add(a, v(u(l1))+9)) = b(ac)
d:
	if l7 == 0 {
		goto a
	}
	ak = i(*B(p.Add(a, u(l5))))
	if ak != 1 {
		goto a
	}
	al = *I(p.Add(a, v(u(l1))+12))
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 5, 1))))
	if am != 70 {
		goto v
	}
	an = 1
	*B(p.Add(a, v(u(l1))+9)) = b(an)
w:
	return
g:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 44, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	if x != 2 {
		goto a
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))))
	if z != 1 {
		goto x
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 3, 1))))
	if C != 70 {
		goto y
	}
	D = 1
	*B(p.Add(a, v(u(l1))+9)) = b(D)
e:
	N = *I(p.Add(a, v(u(l1))+12))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 2, 1))))
	if f == 70 {
		goto z
	}
	if f != 48 {
		goto A
	}
z:
	O = 1
	*B(p.Add(a, v(u(l1))+9)) = b(O)
B:
	goto b
c:
	return
x:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	if H != 70 {
		goto C
	}
	J = 1
	*B(p.Add(a, v(u(l1))+9)) = b(J)
D:
	goto e
y:
	E = i(*B(p.Add(a, v(u(l1))+3)))
	if 245 < u((E+-58)&255) {
		goto E
	}
	F = 48
	*B(p.Add(a, v(u(l1))+3)) = b(F)
E:
	goto e
C:
	K = i(*B(p.Add(a, u(l1))))
	if 245 < u((K+-58)&255) {
		goto F
	}
	L = 48
	*B(p.Add(a, u(l1))) = b(L)
F:
	goto D
A:
	P = i(*B(p.Add(a, v(u(l1))+2)))
	if 246 < u((P+-58)&255) {
		goto G
	}
	Q = 49
	*B(p.Add(a, v(u(l1))+2)) = b(Q)
G:
	goto B
r:
	X = i(*B(p.Add(a, v(u(l1))+2)))
	if 246 < u((X+-58)&255) {
		goto H
	}
	Y = 49
	*B(p.Add(a, v(u(l1))+2)) = b(Y)
H:
	goto s
t:
	af = *I(p.Add(a, v(u(l1))+12))
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))))
	if ag != 70 {
		goto I
	}
	ah = 1
	*B(p.Add(a, v(u(l1))+9)) = b(ah)
J:
	goto d
u:
	ad = i(*B(p.Add(a, v(u(l1))+3)))
	if 245 < u((ad+-58)&255) {
		goto K
	}
	ae = 48
	*B(p.Add(a, v(u(l1))+3)) = b(ae)
K:
	goto d
I:
	ai = i(*B(p.Add(a, u(l1))))
	if 245 < u((ai+-58)&255) {
		goto L
	}
	aj = 48
	*B(p.Add(a, u(l1))) = b(aj)
L:
	goto J
v:
	ao = i(*B(p.Add(a, v(u(l1))+5)))
	if 245 < u((ao+-58)&255) {
		goto M
	}
	ap = 48
	*B(p.Add(a, v(u(l1))+5)) = b(ap)
M:
	goto w
i:
	au = i(*B(p.Add(a, u(l1))))
	if 245 < u((au+-58)&255) {
		goto N
	}
	av = 48
	*B(p.Add(a, u(l1))) = b(av)
N:
	goto j
m:
	aO = i(*B(p.Add(a, v(u(l1))+2)))
	if 246 < u((aO+-58)&255) {
		goto O
	}
	aP = 49
	*B(p.Add(a, v(u(l1))+2)) = b(aP)
O:
	goto n
o:
	aU = i(*B(p.Add(a, v(u(l1))+5)))
	if 245 < u((aU+-58)&255) {
		goto P
	}
	aV = 48
	*B(p.Add(a, v(u(l1))+5)) = b(aV)
P:
	goto p
}
func Fn38942(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, b, c, g, G, e, q, f, r, s, h, t, w i
	var H, K, x, L, N, O, P, Q, R, S, T, U j
	var y, k, z, V, l, W, A, B, n, C, X, o, Y, E d
	F = m.G0
	b = F - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l1
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, u(l0))) = H
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = K
	c = l0 + 56
	g = 0
	for {
		if g == 8 {
			break
		}
		G = *I(p.Add(a, base.MemoryEA(m, v(u(l3+36+g)), 0, 4)))
		switch G + 1 {
		case 0:
			f = b + 8
			r = b + 16
			*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = 4607182418800017408
			*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
			B = d(0)
			n = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
			if base.F64_lt(n, B) == 0 {
				o = n
			} else {
				C = base.F64_neg(n)
				*D(p.Add(a, v(u(f))+8)) = C
				X = *D(p.Add(a, u(f)))
				*D(p.Add(a, u(f))) = base.F64_neg(X)
				o = C
			}
			if base.F64_eq(o, d(0)) != 0 {
				E = B
			} else {
				Y = *D(p.Add(a, u(f)))
				E = base.F64_div(base.F64_mul(Y, d(1e+06)), o)
			}
			*D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = E
			P = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = P
			Q = *J(p.Add(a, u(r)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = Q
			R = *J(p.Add(a, v(u(b))+8))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = R
		default:
			if g != 0 {
				s = 64
			} else {
				s = 40
			}
			h = l2 + s
			S = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = S
			t = 16
			T = *J(p.Add(a, base.MemoryEA(m, v(u(h+t)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+t)), 0, 8))) = T
			w = 8
			U = *J(p.Add(a, base.MemoryEA(m, v(u(h+w)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+w)), 0, 8))) = U
		case 2:
			e = b + 8
			q = b + 16
			x = 4607182418800017408
			*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = x
			*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = x
			y = d(0)
			k = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
			if base.F64_lt(k, y) == 0 {
				l = k
			} else {
				z = base.F64_neg(k)
				*D(p.Add(a, v(u(e))+8)) = z
				V = *D(p.Add(a, u(e)))
				*D(p.Add(a, u(e))) = base.F64_neg(V)
				l = z
			}
			if base.F64_eq(l, d(0)) != 0 {
				A = y
			} else {
				W = *D(p.Add(a, u(e)))
				A = base.F64_div(base.F64_mul(W, d(1e+06)), l)
			}
			*D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = A
			L = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = L
			N = *J(p.Add(a, u(q)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = N
			O = *J(p.Add(a, v(u(b))+8))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = O
		}
		c = c + 64
		g = g + 4
		continue
		break
	}
	m.G0 = b + 32
	return
}
func Fn38963(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var w, g, a, x, b, y, z, A, B, h, j, k, C, D, E, c i
	var l, n, o, F, G, H, d, q, r, s, I, J, K, e, t, u i
	var v, L, M, N, f i
	_ = y
	w = m.G0
	g = 176
	a = w - g
	m.G0 = a
	x = m.G0
	b = x - g
	m.G0 = b
	y = Fn38961(m, l0, l1, l2, l5)
	z = Fn38960(m, l5, l3, l2)
	if z == 0 {
	} else {
		base.MemoryCopy(m, b+8, l2, i(168))
		base.MemoryCopy(m, l2, l3, i(164))
		base.MemoryCopy(m, l3, b+8, i(164))
		A = Fn38960(m, l5, l2, l1)
		if A == 0 {
		} else {
			base.MemoryCopy(m, b+8, l1, i(168))
			base.MemoryCopy(m, l1, l2, i(164))
			base.MemoryCopy(m, l2, b+8, i(164))
			B = Fn38960(m, l5, l1, l0)
			if B == 0 {
			} else {
				base.MemoryCopy(m, b+8, l0, i(168))
				base.MemoryCopy(m, l0, l1, i(164))
				base.MemoryCopy(m, l1, b+8, i(164))
			}
		}
	}
	m.G0 = b + 176
	h = 36
	j = l4 + h
	k = l3 + h
	C = Fn29683(m, j, k)
	if C == 0 {
		D = Fn29684(m, j, k)
		if D != 0 {
			E = Fn38970(m, l4, l3)
			c = E
		} else {
			c = 0
		}
	} else {
		c = 1
	}
	if c == 0 {
	} else {
		base.MemoryCopy(m, a+8, l3, i(168))
		base.MemoryCopy(m, l3, l4, i(164))
		base.MemoryCopy(m, l4, a+8, i(164))
		l = 36
		n = l3 + l
		o = l2 + l
		F = Fn29683(m, n, o)
		if F == 0 {
			G = Fn29684(m, n, o)
			if G != 0 {
				H = Fn38970(m, l3, l2)
				d = H
			} else {
				d = 0
			}
		} else {
			d = 1
		}
		if d == 0 {
		} else {
			base.MemoryCopy(m, a+8, l2, i(168))
			base.MemoryCopy(m, l2, l3, i(164))
			base.MemoryCopy(m, l3, a+8, i(164))
			q = 36
			r = l2 + q
			s = l1 + q
			I = Fn29683(m, r, s)
			if I == 0 {
				J = Fn29684(m, r, s)
				if J != 0 {
					K = Fn38970(m, l2, l1)
					e = K
				} else {
					e = 0
				}
			} else {
				e = 1
			}
			if e == 0 {
			} else {
				base.MemoryCopy(m, a+8, l1, i(168))
				base.MemoryCopy(m, l1, l2, i(164))
				base.MemoryCopy(m, l2, a+8, i(164))
				t = 36
				u = l1 + t
				v = l0 + t
				L = Fn29683(m, u, v)
				if L == 0 {
					M = Fn29684(m, u, v)
					if M != 0 {
						N = Fn38970(m, l1, l0)
						f = N
					} else {
						f = 0
					}
				} else {
					f = 1
				}
				if f == 0 {
				} else {
					base.MemoryCopy(m, a+8, l0, i(168))
					base.MemoryCopy(m, l0, l1, i(164))
					base.MemoryCopy(m, l1, a+8, i(164))
				}
			}
		}
	}
	m.G0 = a + 176
	return
}
func Fn38983(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var o, h, b, q, c, r, s, t, w, x, d, y, z, A, B, C i
	var j, D, e, E, F, G, H, J, k, K, f, L, N, O, P, Q i
	var l, R, g, S, T, U, V, W, n i
	_ = r
	o = m.G0
	h = 176
	b = o - h
	m.G0 = b
	q = m.G0
	c = q - h
	m.G0 = c
	r = Fn38981(m, l0, l1, l2, l5)
	a = m.M
	s = Fn38980(m, l5, l3, l2)
	a = m.M
	if s == 0 {
	} else {
		base.MemoryCopy(m, c+8, l2, i(168))
		base.MemoryCopy(m, l2, l3, i(164))
		base.MemoryCopy(m, l3, c+8, i(164))
		t = Fn38980(m, l5, l2, l1)
		a = m.M
		if t == 0 {
		} else {
			base.MemoryCopy(m, c+8, l1, i(168))
			base.MemoryCopy(m, l1, l2, i(164))
			base.MemoryCopy(m, l2, c+8, i(164))
			w = Fn38980(m, l5, l1, l0)
			a = m.M
			if w == 0 {
			} else {
				base.MemoryCopy(m, c+8, l0, i(168))
				base.MemoryCopy(m, l0, l1, i(164))
				base.MemoryCopy(m, l1, c+8, i(164))
			}
		}
	}
	m.G0 = c + 176
	x = m.G0
	d = x - 16
	m.G0 = d
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 104, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 104, 4)))
	if y != z {
		B = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 160, 4)))
		C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 160, 4)))
		j = base.B2i32(B < C)
	} else {
		A = Fn38990(m, d+15, l4, l3)
		a = m.M
		j = A
	}
	m.G0 = d + 16
	if j == 0 {
	} else {
		base.MemoryCopy(m, b+8, l3, i(168))
		base.MemoryCopy(m, l3, l4, i(164))
		base.MemoryCopy(m, l4, b+8, i(164))
		D = m.G0
		e = D - 16
		m.G0 = e
		E = *I(p.Add(a, v(u(l3))+104))
		F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
		if E != F {
			H = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 160, 4)))
			J = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 160, 4)))
			k = base.B2i32(H < J)
		} else {
			G = Fn38990(m, e+15, l3, l2)
			a = m.M
			k = G
		}
		m.G0 = e + 16
		if k == 0 {
		} else {
			base.MemoryCopy(m, b+8, l2, i(168))
			base.MemoryCopy(m, l2, l3, i(164))
			base.MemoryCopy(m, l3, b+8, i(164))
			K = m.G0
			f = K - 16
			m.G0 = f
			L = *I(p.Add(a, v(u(l2))+104))
			N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
			if L != N {
				P = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 160, 4)))
				Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4)))
				l = base.B2i32(P < Q)
			} else {
				O = Fn38990(m, f+15, l2, l1)
				a = m.M
				l = O
			}
			m.G0 = f + 16
			if l == 0 {
			} else {
				base.MemoryCopy(m, b+8, l1, i(168))
				base.MemoryCopy(m, l1, l2, i(164))
				base.MemoryCopy(m, l2, b+8, i(164))
				R = m.G0
				g = R - 16
				m.G0 = g
				S = *I(p.Add(a, v(u(l1))+104))
				T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
				if S != T {
					V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4)))
					W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
					n = base.B2i32(V < W)
				} else {
					U = Fn38990(m, g+15, l1, l0)
					a = m.M
					n = U
				}
				m.G0 = g + 16
				if n == 0 {
				} else {
					base.MemoryCopy(m, b+8, l0, i(168))
					base.MemoryCopy(m, l0, l1, i(164))
					base.MemoryCopy(m, l1, b+8, i(164))
				}
			}
		}
	}
	m.G0 = b + 176
	return
}
func Fn39025(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var w, g, a, x, b, y, z, A, B, h, j, k, C, D, E, c i
	var l, n, o, F, G, H, d, q, r, s, I, J, K, e, t, u i
	var v, L, M, N, f i
	_ = y
	w = m.G0
	g = 176
	a = w - g
	m.G0 = a
	x = m.G0
	b = x - g
	m.G0 = b
	y = Fn39023(m, l0, l1, l2, l5)
	z = Fn39022(m, l5, l3, l2)
	if z == 0 {
	} else {
		base.MemoryCopy(m, b+8, l2, i(168))
		base.MemoryCopy(m, l2, l3, i(164))
		base.MemoryCopy(m, l3, b+8, i(164))
		A = Fn39022(m, l5, l2, l1)
		if A == 0 {
		} else {
			base.MemoryCopy(m, b+8, l1, i(168))
			base.MemoryCopy(m, l1, l2, i(164))
			base.MemoryCopy(m, l2, b+8, i(164))
			B = Fn39022(m, l5, l1, l0)
			if B == 0 {
			} else {
				base.MemoryCopy(m, b+8, l0, i(168))
				base.MemoryCopy(m, l0, l1, i(164))
				base.MemoryCopy(m, l1, b+8, i(164))
			}
		}
	}
	m.G0 = b + 176
	h = 100
	j = l4 + h
	k = l3 + h
	C = Fn29683(m, j, k)
	if C == 0 {
		D = Fn29684(m, j, k)
		if D != 0 {
			E = Fn39032(m, l4, l3)
			c = E
		} else {
			c = 0
		}
	} else {
		c = 1
	}
	if c == 0 {
	} else {
		base.MemoryCopy(m, a+8, l3, i(168))
		base.MemoryCopy(m, l3, l4, i(164))
		base.MemoryCopy(m, l4, a+8, i(164))
		l = 100
		n = l3 + l
		o = l2 + l
		F = Fn29683(m, n, o)
		if F == 0 {
			G = Fn29684(m, n, o)
			if G != 0 {
				H = Fn39032(m, l3, l2)
				d = H
			} else {
				d = 0
			}
		} else {
			d = 1
		}
		if d == 0 {
		} else {
			base.MemoryCopy(m, a+8, l2, i(168))
			base.MemoryCopy(m, l2, l3, i(164))
			base.MemoryCopy(m, l3, a+8, i(164))
			q = 100
			r = l2 + q
			s = l1 + q
			I = Fn29683(m, r, s)
			if I == 0 {
				J = Fn29684(m, r, s)
				if J != 0 {
					K = Fn39032(m, l2, l1)
					e = K
				} else {
					e = 0
				}
			} else {
				e = 1
			}
			if e == 0 {
			} else {
				base.MemoryCopy(m, a+8, l1, i(168))
				base.MemoryCopy(m, l1, l2, i(164))
				base.MemoryCopy(m, l2, a+8, i(164))
				t = 100
				u = l1 + t
				v = l0 + t
				L = Fn29683(m, u, v)
				if L == 0 {
					M = Fn29684(m, u, v)
					if M != 0 {
						N = Fn39032(m, l1, l0)
						f = N
					} else {
						f = 0
					}
				} else {
					f = 1
				}
				if f == 0 {
				} else {
					base.MemoryCopy(m, a+8, l0, i(168))
					base.MemoryCopy(m, l0, l1, i(164))
					base.MemoryCopy(m, l1, a+8, i(164))
				}
			}
		}
	}
	m.G0 = a + 176
	return
}
func Fn39744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, c, l, n, o, q, r, s, t, w, x, y, z, A, C, E i
	var F, G, H, J, K, L, f, N, O, P, Q, R, S, g, T, h i
	var U, V, W, X, e d
	var Y j
	_ = P
	k = m.G0
	c = k - 128
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		goto e
	}
	f = 1
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(f)
	h = 0
g:
	m.G0 = c + 128
	return h
b:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	h = g
	goto g
a:
	O = i(m.ExcTag)
	Y = j(m.ExcVals[0])
	m.ExcPending = 0
	if O == 0 {
		goto i
	}
	m.ExcPending = 1
	goto b
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = l2
	*I(p.Add(a, u(c))) = 84164
	Fn52178(m, 1690, 0, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	g = 1
	goto c
e:
	if l0 == 0 {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 108, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 0 {
		goto d
	}
	x = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 116, 4)))
	U = m.T0[y].(func(*base.Module, i) d)(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, u(l0)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 120, 4)))
	V = m.T0[C].(func(*base.Module, i) d)(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn39736(m, c+16, U, V)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	W = Fn39738(m, F, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = W
k:
	*D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = e
	if 9218868437227405312 <= base.I64_reinterpret_f64(e)&9223372036854775807 {
		goto j
	}
	f = 0
	goto f
d:
	J = Fn39735(m, c+16)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	X = Fn39738(m, J, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	e = X
	goto k
i:
	m.G0 = c
	P = Fn9042(m, i(Y))
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	Fn25233(m, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	Fn9043(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	g = 1
	goto c
h:
	return 0
}
func Fn39919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, b, c, g, G, e, q, f, r, s, h, t, w i
	var H, K, x, L, N, O, P, Q, R, S, T, U j
	var y, k, z, V, l, W, A, B, n, C, X, o, Y, E d
	F = m.G0
	b = F - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = l1
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*J(p.Add(a, v(u(l0))+8)) = H
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l2+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = K
	c = l0 + 64
	g = 0
	for {
		if g == 8 {
			break
		}
		G = *I(p.Add(a, base.MemoryEA(m, v(u(l3+36+g)), 0, 4)))
		switch G + 1 {
		case 0:
			f = b + 8
			r = b + 16
			*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = 4607182418800017408
			*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
			B = d(0)
			n = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
			if base.F64_lt(n, B) == 0 {
				o = n
			} else {
				C = base.F64_neg(n)
				*D(p.Add(a, v(u(f))+8)) = C
				X = *D(p.Add(a, u(f)))
				*D(p.Add(a, u(f))) = base.F64_neg(X)
				o = C
			}
			if base.F64_eq(o, d(0)) != 0 {
				E = B
			} else {
				Y = *D(p.Add(a, u(f)))
				E = base.F64_div(base.F64_mul(Y, d(1e+06)), o)
			}
			*D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = E
			P = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = P
			Q = *J(p.Add(a, u(r)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = Q
			R = *J(p.Add(a, v(u(b))+8))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = R
		default:
			if g != 0 {
				s = 80
			} else {
				s = 56
			}
			h = l2 + s
			S = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = S
			t = 16
			T = *J(p.Add(a, base.MemoryEA(m, v(u(h+t)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+t)), 0, 8))) = T
			w = 8
			U = *J(p.Add(a, base.MemoryEA(m, v(u(h+w)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+w)), 0, 8))) = U
		case 2:
			e = b + 8
			q = b + 16
			x = 4607182418800017408
			*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = x
			*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = x
			y = d(0)
			k = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
			if base.F64_lt(k, y) == 0 {
				l = k
			} else {
				z = base.F64_neg(k)
				*D(p.Add(a, v(u(e))+8)) = z
				V = *D(p.Add(a, u(e)))
				*D(p.Add(a, u(e))) = base.F64_neg(V)
				l = z
			}
			if base.F64_eq(l, d(0)) != 0 {
				A = y
			} else {
				W = *D(p.Add(a, u(e)))
				A = base.F64_div(base.F64_mul(W, d(1e+06)), l)
			}
			*D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = A
			L = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = L
			N = *J(p.Add(a, u(q)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = N
			O = *J(p.Add(a, v(u(b))+8))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = O
		}
		c = c + 112
		g = g + 4
		continue
		break
	}
	m.G0 = b + 32
	return
}
func Fn40173(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, b, c, g, G, e, q, f, r, s, h, t, w i
	var H, K, x, L, N, O, P, Q, R, S, T, U j
	var y, k, z, V, l, W, A, B, n, C, X, o, Y, E d
	F = m.G0
	b = F - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = l1
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*J(p.Add(a, v(u(l0))+8)) = H
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l2+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = K
	c = l0 + 64
	g = 0
	for {
		if g == 8 {
			break
		}
		G = *I(p.Add(a, base.MemoryEA(m, v(u(l3+36+g)), 0, 4)))
		switch G + 1 {
		case 0:
			f = b + 8
			r = b + 16
			*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = 4607182418800017408
			*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
			B = d(0)
			n = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
			if base.F64_lt(n, B) == 0 {
				o = n
			} else {
				C = base.F64_neg(n)
				*D(p.Add(a, v(u(f))+8)) = C
				X = *D(p.Add(a, u(f)))
				*D(p.Add(a, u(f))) = base.F64_neg(X)
				o = C
			}
			if base.F64_eq(o, d(0)) != 0 {
				E = B
			} else {
				Y = *D(p.Add(a, u(f)))
				E = base.F64_div(base.F64_mul(Y, d(1e+06)), o)
			}
			*D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = E
			P = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = P
			Q = *J(p.Add(a, u(r)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = Q
			R = *J(p.Add(a, v(u(b))+8))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = R
		default:
			if g != 0 {
				s = 80
			} else {
				s = 56
			}
			h = l2 + s
			S = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = S
			t = 16
			T = *J(p.Add(a, base.MemoryEA(m, v(u(h+t)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+t)), 0, 8))) = T
			w = 8
			U = *J(p.Add(a, base.MemoryEA(m, v(u(h+w)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+w)), 0, 8))) = U
		case 2:
			e = b + 8
			q = b + 16
			x = 4607182418800017408
			*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = x
			*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = x
			y = d(0)
			k = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
			if base.F64_lt(k, y) == 0 {
				l = k
			} else {
				z = base.F64_neg(k)
				*D(p.Add(a, v(u(e))+8)) = z
				V = *D(p.Add(a, u(e)))
				*D(p.Add(a, u(e))) = base.F64_neg(V)
				l = z
			}
			if base.F64_eq(l, d(0)) != 0 {
				A = y
			} else {
				W = *D(p.Add(a, u(e)))
				A = base.F64_div(base.F64_mul(W, d(1e+06)), l)
			}
			*D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = A
			L = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = L
			N = *J(p.Add(a, u(q)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = N
			O = *J(p.Add(a, v(u(b))+8))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = O
		}
		c = c + 112
		g = g + 4
		continue
		break
	}
	m.G0 = b + 32
	return
}
func Fn41207(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, k, l, d, n, o, q, C, D, E, F, G, H, r, K i
	var L, N, O, b, c, s, P, Q, R, e, S, T, U, V, W, X i
	var f, Y, t, w, x, Z, y, z, aa, A, B i
	var ab, ac, ad, ae, af, ag, ah, ai j
	_, _, _, _ = S, Y, Z, aa
	g = Fn29606(m, l2+80, l2+136)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 6
	h = 16
	k = 24
	l = l2 + g*k
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(l+k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+h)), 0, 8))) = ab
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(l+h)), 0, 8)))
	*J(p.Add(a, v(u(l1))+8)) = ac
	d = l2 + g*56
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 8))) = ad
	n = 72
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(d+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+n)), 0, 8))) = ae
	af = *J(p.Add(a, base.MemoryEA(m, v(u(d+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+80)), 0, 8))) = af
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 8))) = ag
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(d+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+136)), 0, 8))) = ah
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(d+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+144)), 0, 8))) = ai
	o = 0
	q = Fn30960(m, l0)
	a = m.M
	C = base.B2i32(q == 2)
	if q == 2 {
		b = o
		c = o
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4)))
	F = Fn41212(m, l3)
	a = m.M
	G = Fn41211(m, l3)
	a = m.M
	H = Fn29558(m, E, F, G)
	a = m.M
	r = *I(p.Add(a, v(u(l3))+4))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	N = Fn41211(m, l3)
	a = m.M
	O = Fn29558(m, K, L, N)
	a = m.M
	b = H
	c = O
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	R = Fn41212(m, l3)
	a = m.M
	e = Fn29558(m, P, Q, R)
	a = m.M
	S = base.B2i32(c != e)
	if c != e {
		goto a
	}
	if C^1 == 0 {
		goto a
	}
	T = *I(p.Add(a, v(u(l3))+4))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	V = Fn41211(m, l3)
	a = m.M
	W = Fn41212(m, l3)
	a = m.M
	X = Fn29558(m, U, V, W)
	a = m.M
	if X*b != -1 {
		goto a
	}
	f = 1
	Y = base.B2i32(b == f)
	if b == f {
		goto d
	}
	t = f
e:
	*I(p.Add(a, v(u(l1))+104)) = t
	if b == f {
		goto f
	}
	w = 2
g:
	*I(p.Add(a, v(u(l1))+40)) = w
	return
a:
	if b != 0 {
		goto b
	}
	if c != e {
		goto b
	}
	x = 4
	*I(p.Add(a, v(u(l1))+104)) = x
	*I(p.Add(a, v(u(l1))+40)) = x
	return
d:
	t = 2
	goto e
f:
	w = 1
	goto g
b:
	if e*c == -1 {
		goto h
	}
	Z = base.B2i32(b == -1)
	if b == -1 {
		goto i
	}
	y = 2
j:
	*I(p.Add(a, v(u(l1))+104)) = y
	if b == -1 {
		goto k
	}
	z = 1
l:
	*I(p.Add(a, v(u(l1))+40)) = z
	return
h:
	aa = base.B2i32(c == -1)
	if c == -1 {
		goto m
	}
	A = 2
n:
	*I(p.Add(a, v(u(l1))+104)) = A
	if c == -1 {
		goto o
	}
	B = 1
p:
	*I(p.Add(a, v(u(l1))+40)) = B
	return
i:
	y = 1
	goto j
k:
	z = 2
	goto l
m:
	A = 1
	goto n
o:
	B = 2
	goto p
}
func Fn41414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, k, l, d, n, o, q, C, D, E, F, G, H, r, K i
	var L, N, O, b, c, s, P, Q, R, e, S, T, U, V, W, X i
	var f, Y, t, w, x, Z, y, z, aa, A, B i
	var ab, ac, ad, ae, af, ag, ah, ai j
	_, _, _, _ = S, Y, Z, aa
	g = Fn29606(m, l2+80, l2+136)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 6
	h = 16
	k = 24
	l = l2 + g*k
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(l+k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+h)), 0, 8))) = ab
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(l+h)), 0, 8)))
	*J(p.Add(a, v(u(l1))+8)) = ac
	d = l2 + g*56
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 8))) = ad
	n = 72
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(d+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+n)), 0, 8))) = ae
	af = *J(p.Add(a, base.MemoryEA(m, v(u(d+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+80)), 0, 8))) = af
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 8))) = ag
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(d+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+136)), 0, 8))) = ah
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(d+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+144)), 0, 8))) = ai
	o = 0
	q = Fn32994(m, l0)
	a = m.M
	C = base.B2i32(q == 2)
	if q == 2 {
		b = o
		c = o
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4)))
	F = Fn41419(m, l3)
	a = m.M
	G = Fn41418(m, l3)
	a = m.M
	H = Fn30039(m, l3, E, F, G)
	a = m.M
	r = *I(p.Add(a, v(u(l3))+16))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	N = Fn41418(m, l3)
	a = m.M
	O = Fn30039(m, l3, K, L, N)
	a = m.M
	b = H
	c = O
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	R = Fn41419(m, l3)
	a = m.M
	e = Fn30039(m, l3, P, Q, R)
	a = m.M
	S = base.B2i32(c != e)
	if c != e {
		goto a
	}
	if C^1 == 0 {
		goto a
	}
	T = *I(p.Add(a, v(u(l3))+16))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	V = Fn41418(m, l3)
	a = m.M
	W = Fn41419(m, l3)
	a = m.M
	X = Fn30039(m, l3, U, V, W)
	a = m.M
	if X*b != -1 {
		goto a
	}
	f = 1
	Y = base.B2i32(b == f)
	if b == f {
		goto d
	}
	t = f
e:
	*I(p.Add(a, v(u(l1))+104)) = t
	if b == f {
		goto f
	}
	w = 2
g:
	*I(p.Add(a, v(u(l1))+40)) = w
	return
a:
	if b != 0 {
		goto b
	}
	if c != e {
		goto b
	}
	x = 4
	*I(p.Add(a, v(u(l1))+104)) = x
	*I(p.Add(a, v(u(l1))+40)) = x
	return
d:
	t = 2
	goto e
f:
	w = 1
	goto g
b:
	if e*c == -1 {
		goto h
	}
	Z = base.B2i32(b == -1)
	if b == -1 {
		goto i
	}
	y = 2
j:
	*I(p.Add(a, v(u(l1))+104)) = y
	if b == -1 {
		goto k
	}
	z = 1
l:
	*I(p.Add(a, v(u(l1))+40)) = z
	return
h:
	aa = base.B2i32(c == -1)
	if c == -1 {
		goto m
	}
	A = 2
n:
	*I(p.Add(a, v(u(l1))+104)) = A
	if c == -1 {
		goto o
	}
	B = 1
p:
	*I(p.Add(a, v(u(l1))+40)) = B
	return
i:
	y = 1
	goto j
k:
	z = 2
	goto l
m:
	A = 1
	goto n
o:
	B = 2
	goto p
}
func Fn41988(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, c, g, n, b, o, q, r, s, t, e, w, x, y, z, A i
	var B, C, E, F, f, G, H, K, L, N, O, P, Q, R, T, U i
	var V, W, X i
	var Y, h, k d
	var Z, aa, ab, ac j
	_ = W
	l = m.G0
	c = l - 16
	m.G0 = c
	g = Fn9012(m, 408)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	b = Fn41958(m, g, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10894744
	q = base.AtomicLoad32_8u(m, i(0), i(18372432))
	if q&1 != 0 {
		goto c
	}
	r = Fn8947(m, 18372432)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18372424, 8))) = 4609753056924675352
	Fn8949(m, 18372432)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
c:
	e = Fn9646(m, c+4, 1071258)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Y = Fn41900(m, l1, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto e
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 352, 8))) = Y
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < C {
		goto f
	}
	E = *I(p.Add(a, u(e)))
	F = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, E, F&2147483647)
	a = m.M
f:
	f = Fn9646(m, c+4, 328661)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn41898(m, l1, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto g
	}
	h = *D(p.Add(a, base.MemoryEA(m, 0, 18372424, 8)))
	if H != 0 {
		goto h
	}
	k = h
i:
	*D(p.Add(a, v(u(b))+344)) = k
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < Q {
		goto j
	}
	R = *I(p.Add(a, u(f)))
	T = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, R, T&2147483647)
	a = m.M
j:
	Fn41959(m, b+8, b+296)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*I(p.Add(a, u(b))) = 10894376
	m.G0 = c + 16
	return b
b:
	X = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, g, 408)
	a = m.M
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
d:
	return 0
a:
	V = i(m.ExcTag)
	ab = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10893948
	W = Fn41872(m, b+8)
	a = m.M
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(ab)
		m.ExcPending = 1
	}
	goto b
e:
	y = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < z {
		goto k
	}
	A = *I(p.Add(a, u(e)))
	B = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, A, B&2147483647)
	a = m.M
k:
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
	goto a
g:
	L = i(m.ExcTag)
	aa = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < N {
		goto l
	}
	O = *I(p.Add(a, u(f)))
	P = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, O, P&2147483647)
	a = m.M
l:
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(aa)
		m.ExcPending = 1
	}
	goto a
h:
	k = base.F64_neg(h)
	goto i
}
func Fn42835(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, o, q, r, c, s, t, w, x, y, z, A, B, C i
	var E, e, F, G, H, K, L, N i
	var O, P, f j
	var g, h, Q, R d
	_, _ = K, L
	l = m.G0
	b = l - 32
	m.G0 = b
	n = base.AtomicLoad32_8u(m, i(0), i(18376032))
	if n&1 != 0 {
		goto b
	}
	o = Fn8947(m, 18376032)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18376024, 8))) = 4609753056924675352
	Fn8949(m, 18376032)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	c = Fn9646(m, b+16, 328661)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn41898(m, l0, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	g = *D(p.Add(a, base.MemoryEA(m, 0, 18376024, 8)))
	if t != 0 {
		goto d
	}
	h = g
e:
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 8))) = h
	B = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < B {
		goto f
	}
	C = *I(p.Add(a, u(c)))
	E = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, C, E&2147483647)
	a = m.M
f:
	Q = *D(p.Add(a, v(u(l1))+24))
	if base.F64_ne(Q, d(0)) != 0 {
		goto g
	}
	e = Fn41819(m, b+16, -34)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 408021893526
	*I(p.Add(a, v(u(b))+4)) = 565753
	*I(p.Add(a, u(b))) = 245766
	Fn41820(m, e, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	x = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < y {
		goto i
	}
	z = *I(p.Add(a, u(c)))
	A = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, z, A&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
	goto a
d:
	h = base.F64_neg(g)
	goto e
g:
	f = 4701340746312056832
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 8))) = f
	*J(p.Add(a, v(u(l1))+80)) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 8))) = 4607128375604488962
	*J(p.Add(a, v(u(l1))+64)) = 0
	R = *D(p.Add(a, k[16]))
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = R
	Fn42824(m, l1, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.G0 = b + 32
	return
h:
	H = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 10891920
	K = Fn8971(m, e+8)
	a = m.M
	L = Fn8959(m, e)
	a = m.M
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	goto a
}
func Fn43859(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, b, l, n, c, x, y, z, A, B, C, o, D, E, F, G i
	var H, K, d, q, L, N, O, e, r, P, Q, R, s, f, t, g i
	var h, T, k i
	var U, V, W j
	w = m.G0
	b = w - 48
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = l0 + 8
	if l == n {
		goto c
	}
	c = l
d:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	Fn43841(m, b+8, x, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	U = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
	z = i(*S(p.Add(a, v(u(b))+19)))
	if -1 < z {
		goto e
	}
	A = *I(p.Add(a, v(u(b))+8))
	B = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, A, B&2147483647)
	a = m.M
e:
	if U == 0 {
		goto b
	}
	C = *I(p.Add(a, v(u(c))+24))
	o = Fn9012(m, 48)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn43840(m, o, C)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto f
	}
	*I(p.Add(a, v(u(b))+8)) = E
	Fn43860(m, l1, b+8)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto g
	}
	e = *I(p.Add(a, v(u(b))+8))
	r = 0
	*I(p.Add(a, v(u(b))+8)) = r
	if e == r {
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	m.T0[Q].(func(*base.Module, i))(m, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	s = *I(p.Add(a, v(u(c))+4))
	if s == 0 {
		goto h
	}
	f = s
i:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if t != 0 {
		f = t
		goto i
	}
	k = f
j:
	if k != n {
		c = k
		goto d
	}
c:
	m.G0 = b + 48
	return
a:
	return
f:
	G = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, o, 48)
	a = m.M
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	goto a
g:
	K = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	q = 0
	*I(p.Add(a, v(u(b))+8)) = q
	if d == q {
		goto k
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	m.T0[N].(func(*base.Module, i))(m, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
k:
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
	goto a
h:
	g = c
l:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if g != T {
		g = h
		goto l
	}
	k = h
	goto j
}
func Fn44056(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, c, l, n, e, o, d, q, r, s, t, w, x, y, z, A i
	var C, D, E, f, F, G, H, K, g, L, h, N, O i
	var P, Q, R, S j
	_, _ = D, N
	k = m.G0
	c = k - 976
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 4)))
	d = Fn45684(m, c+76, n, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 896, 1))))
	if r != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4))) = 1
	*I(p.Add(a, v(u(c))+64)) = 32768
	*I(p.Add(a, v(u(c))+68)) = c + 64
	P = *J(p.Add(a, v(u(c))+68))
	*J(p.Add(a, v(u(c))+24)) = P
	s = Fn45687(m, d, c+24)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s != 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+52)) = 22
	*I(p.Add(a, v(u(c))+48)) = 859149
	*I(p.Add(a, v(u(c))+60)) = 1
	*I(p.Add(a, v(u(c))+56)) = c + 48
	Q = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, v(u(c))+16)) = Q
	w = Fn45688(m, d, c+16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w != 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+36)) = 23
	*I(p.Add(a, v(u(c))+32)) = 859068
	*I(p.Add(a, v(u(c))+44)) = 1
	*I(p.Add(a, v(u(c))+40)) = c + 32
	R = *J(p.Add(a, v(u(c))+40))
	*J(p.Add(a, v(u(c))+8)) = R
	y = Fn45688(m, d, c+8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y != 0 {
		goto c
	}
	*I(p.Add(a, u(c))) = 859035
	Fn52178(m, 1227, 0, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	g = 1
	L = *I(p.Add(a, v(u(e))+64))
	*B(p.Add(a, base.MemoryEA(m, v(u(L)), 6330, 1))) = b(g)
	h = g
e:
	N = Fn45685(m, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.G0 = c + 976
	return h
d:
	f = 0
	F = *I(p.Add(a, v(u(e))+64))
	G = *I(p.Add(a, u(e)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G+-12)), 0, 4)))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+H)), 3290, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 1932, 1))) = b(base.B2i32(K != f))
	h = f
	goto e
a:
	return 0
c:
	goto d
b:
	C = i(m.ExcTag)
	S = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	D = Fn45685(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(S)
		m.ExcPending = 1
	}
	goto a
}
func Fn44920(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, x, c, y, l, f, n, z, g, A, C, o, q, r, D, E i
	var F, G, h, H, s, J, K, t, L, d, N, O, w, P, Q, R i
	var S, e, T, U i
	var V j
	_, _ = R, T
	k = 0
	x = m.G0
	c = x - 16
	m.G0 = c
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	l = *I(p.Add(a, v(u(l1))+40))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = l0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(k)
	if l < k {
		goto e
	}
	f = l
f:
	n = *I(p.Add(a, v(u(l1))+32))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if n == z {
		goto g
	}
	g = 1
h:
	if g <= f {
		goto i
	}
	e = 0
b:
	T = Fn43801(m, c+8)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	m.G0 = c + 16
	return e
e:
	f = y
	goto f
a:
	Q = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	R = Fn43801(m, c+8)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
c:
	return 0
g:
	t = Fn44908(m, l0, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if t != 0 {
		e = t
		goto b
	}
	d = 1
j:
	if f < d {
		e = 0
		goto b
	}
	N = *I(p.Add(a, v(u(l1))+44))
	O = *I(p.Add(a, v(u(l1))+40))
	if O < 0 {
		goto k
	}
	w = l1 + 44
l:
	Fn44917(m, l0, d, w+d<<2+-4, c+8)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	d = d + 1
	goto j
i:
	A = *I(p.Add(a, v(u(l1))+44))
	C = *I(p.Add(a, v(u(l1))+40))
	if C < 0 {
		goto m
	}
	o = l1 + 44
n:
	q = g << 2
	r = o + q + -4
	D = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if D == 0 {
		goto d
	}
	E = *I(p.Add(a, v(u(l0))+32))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F+q+-4)), 0, 4)))
	h = Fn44950(m, E, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if 1 <= h {
		goto o
	}
	e = 2
	goto b
d:
	g = g + 1
	goto h
m:
	o = A
	goto n
o:
	s = Fn44908(m, l0, h)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if s != 0 {
		e = s
		goto b
	}
	Fn44917(m, l0, h, r, c+8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto d
k:
	w = N
	goto l
}
func Fn44976(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var D u
	a := m.M
	var E, F, c, G, n, H, o, q, r, K, L, N, O, s, t, P i
	var w, f, e, d, Q, x, g, y, h, R, S, T, z, V, W, l i
	var A, X, Y, Z, aa, ab i
	var C, ac, ad, ae j
	_, _, _, _ = E, S, W, Y
	E = 0
	F = m.G0
	c = F - 32
	m.G0 = c
	C = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = C
	ac = *J(p.Add(a, base.MemoryEA(m, 0, 14770808, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = ac
	ad = *J(p.Add(a, k[17]))
	*J(p.Add(a, u(c))) = ad
	if l4 != 0 {
		goto c
	}
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4316, 8)))
	*J(p.Add(a, u(c))) = ae
c:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	n = l0 + 40
	H = *I(p.Add(a, v(u(l0))+36))
	if H < 0 {
		goto d
	}
	o = n
e:
	q = l2 << 2
	r = *I(p.Add(a, base.MemoryEA(m, v(u(o+q)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	m.T0[L].(func(*base.Module, i, i, i, i, i, i, i, i))(m, l1, r+28, r, c, c+16, 446009, 503347, 70)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, v(u(l0))+40))
	s = *I(p.Add(a, v(u(l0))+28))
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(t)
	P = *I(p.Add(a, v(u(l0))+36))
	if P < t {
		goto f
	}
	w = n
g:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(w+q)), 0, 4)))
	e = s + 4
h:
	D++
	if D&16383 == 0 {
		base.SpinRelax()
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	x = 0
	g = d & 2147483647
	if g == 1 {
		goto i
	}
	y = d + -1
j:
	if g == 2147483647 {
		goto k
	}
	h = y
l:
	R = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(d), base.Ui32(h)))
	if d != R {
		goto h
	}
	if h != 0 {
		goto b
	}
	if Q != 0 {
		goto m
	}
	if -1 < d {
		goto b
	}
m:
	S = Fn9368(m, e, g)
	a = m.M
b:
	T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(6288), 4)))))
	if T != 0 {
		A = 1
		goto n
	}
	z = f + 28
	if l3 == 0 {
		goto o
	}
	V = Fn9520(m, z, f, l3)
	a = m.M
	l = V
p:
	A = base.B2i32(l == 73) | base.B2i32(l == 218)
n:
	X = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(4436), 4)))))
	Y = Fn9550(m, X)
	a = m.M
	Z = *I(p.Add(a, u(l1)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 4)))
	m.T0[aa].(func(*base.Module, i, i, i, i, i))(m, l1, c+16, 254313, 514528, 304)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.G0 = c + 32
	return A
d:
	o = G
	goto e
a:
	return 0
f:
	w = O
	goto g
i:
	y = x
	goto j
k:
	h = x
	goto l
o:
	W = Fn9520(m, z, f, 0)
	a = m.M
	l = 0
	goto p
}
func Fn45117(m *base.Module) {
	a := m.M
	var w, g, x, y, h, z, A, j, C, D, l, E, F, n, G, H i
	var b, J, K, o, L, c, N, O, q, P, d, Q, R, r, S, e i
	var T, V, s, W, f, X, Y, t i
	w = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18380744, 4)))
	if g == w {
		goto g
	}
	Fn45113(m, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
g:
	y = 0
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18380748, 4)))
	if h == y {
		goto h
	}
	Fn45113(m, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
h:
	A = 0
	j = *I(p.Add(a, base.MemoryEA(m, 0, 18381548, 4)))
	if j == A {
		goto i
	}
	Fn45113(m, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
i:
	D = 0
	l = *I(p.Add(a, k[18]))
	if l == D {
		goto j
	}
	Fn45113(m, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
j:
	F = 0
	n = *I(p.Add(a, k[19]))
	if n == F {
		goto k
	}
	Fn45113(m, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
k:
	H = 0
	b = *I(p.Add(a, k[20]))
	if b == H {
		goto b
	}
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 1))))
	if J != 1 {
		goto b
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, 0, 18381552, 1))))
	if K != 0 {
		goto l
	}
	o = -1
m:
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(132), 4))), u(o))
b:
	L = 0
	c = *I(p.Add(a, k[21]))
	if c == L {
		goto c
	}
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 1))))
	if N != 1 {
		goto c
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, 0, 18381552, 1))))
	if O != 0 {
		goto n
	}
	q = -1
o:
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(132), 4))), u(q))
c:
	P = 0
	d = *I(p.Add(a, k[22]))
	if d == P {
		goto d
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 128, 1))))
	if Q != 1 {
		goto d
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, 0, 18381552, 1))))
	if R != 0 {
		goto p
	}
	r = -1
q:
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(132), 4))), u(r))
d:
	S = 0
	e = *I(p.Add(a, k[18]))
	if e == S {
		goto e
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 128, 1))))
	if T != 1 {
		goto e
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, 0, 18381552, 1))))
	if V != 0 {
		goto r
	}
	s = -1
s:
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(132), 4))), u(s))
e:
	W = 0
	f = *I(p.Add(a, k[19]))
	if f == W {
		goto f
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 128, 1))))
	if X != 1 {
		goto f
	}
	Y = i(*B(p.Add(a, base.MemoryEA(m, 0, 18381552, 1))))
	if Y != 0 {
		goto t
	}
	t = -1
u:
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(132), 4))), u(t))
f:
	return
a:
	return
l:
	o = 1
	goto m
n:
	q = 1
	goto o
p:
	r = 1
	goto q
r:
	s = 1
	goto s
t:
	t = 1
	goto u
}
func Fn45703(m *base.Module, l0 int32) int32 {
	var c u
	a := m.M
	var N, O, f, P, Q, R, S, q, r, T, V, W, X, Y, Z, s i
	var g, aa, t, h, ab, w, ac, x, y, z, A, C, ad, ae, d, j i
	var af, l, n, ag, D, ah, E, F, G, H, e, ai, J, aj, ak, K i
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, L, o i
	_, _, _, _, _, _ = X, ac, ah, ak, al, ao
	N = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11017768
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1496, 1))))
	if O != 1 {
		goto g
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1508, 4)))
	if f == 0 {
		goto h
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 36, 4)))
	m.T0[Q].(func(*base.Module, i))(m, f)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	S = i(*B(p.Add(a, v(u(l0))+1496)))
	if S != 1 {
		goto d
	}
h:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16040, 4)))
	if q == 0 {
		goto i
	}
	Fn9058(m, q)
	a = m.M
	*I(p.Add(a, v(u(l0))+v(k[29]))) = 0
i:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16056, 4)))
	if r == 0 {
		goto d
	}
	Fn9058(m, r)
	a = m.M
	*I(p.Add(a, v(u(l0))+v(k[30]))) = 0
d:
	T = 0
	*B(p.Add(a, v(u(l0))+1496)) = b(T)
g:
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 14808, 1))))
	if V != 1 {
		goto e
	}
	W = *I(p.Add(a, v(u(l0))+v(k[23])))
	if W < 0 {
		goto j
	}
	*I(p.Add(a, v(u(l0))+v(k[23]))) = 0
e:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[25]))), 0, 4)))
	L = l0 + i(k[26])
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if Y == 0 {
		goto a
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 12, 4)))
	if Z == 0 {
		goto a
	}
	o = l0 + i(k[27])
	s = l0 + 14864
k:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aa = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, s, i(0), 4))), base.Ui32(g), base.Ui32(g|-2147483648)))
	if g != aa {
		goto k
	}
	t = l0 + 14860
l:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[28]))), 0, 4)))
	ab = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, t, i(0), 4))), base.Ui32(h), base.Ui32(h+1)))
	if h != ab {
		goto l
	}
	w = 2147483647
	ac = Fn9368(m, t, w)
	a = m.M
	x = *I(p.Add(a, u(o)))
	if x&w == 0 {
		goto a
	}
	y = x
m:
	z = 0
	Fn9503(m, s, z, y, z)
	a = m.M
	A = *I(p.Add(a, u(o)))
	if A&2147483647 != 0 {
		y = A
		goto m
	}
a:
	C = l0 + 1796
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if ad == 0 {
		goto b
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 4)))
	if ae == 0 {
		goto b
	}
	d = l0 + 1808
n:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	af = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(j), base.Ui32(j|-2147483648)))
	if j != af {
		goto n
	}
	l = l0 + 1804
o:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	ag = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4))), base.Ui32(n), base.Ui32(n+1)))
	if n != ag {
		goto o
	}
	D = 2147483647
	ah = Fn9368(m, l, D)
	a = m.M
	E = *I(p.Add(a, u(d)))
	if E&D == 0 {
		goto b
	}
	F = E
p:
	G = 0
	Fn9503(m, d, G, F, G)
	a = m.M
	H = *I(p.Add(a, u(d)))
	if H&2147483647 != 0 {
		F = H
		goto p
	}
b:
	e = l0 + 1224
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if ai&15 != 0 {
		goto q
	}
	J = 0
	aj = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(J), base.Ui32(i(10))))
	if aj == J {
		goto r
	}
q:
	ak = Fn9547(m, e, 0)
	a = m.M
r:
	K = 0
	*I(p.Add(a, v(u(l0))+1492)) = K
	al = Fn9550(m, e)
	a = m.M
	am = *I(p.Add(a, u(l0)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 44, 4)))
	ao = m.T0[an].(func(*base.Module, i, i) i)(m, l0, K)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 14912, 4)))
	if -1 < ar {
		goto s
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 14916, 4)))
	Fn9058(m, as)
	a = m.M
s:
	at = *I(p.Add(a, v(u(l0))+v(k[23])))
	if -1 < at {
		goto t
	}
	au = *I(p.Add(a, v(u(l0))+v(k[31])))
	Fn9058(m, au)
	a = m.M
t:
	av = Fn45632(m, l0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto f
	}
	return av
c:
	m.ExcPending = 0
	m.G0 = N
	Fn8954(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*I(p.Add(a, v(u(l0))+v(k[24]))) = 0
	goto e
f:
	return 0
}
func Fn45812(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var C, b, D, k, E, F, G, H, K, L, N, O, l, d, P, n i
	var Q, R, S, T, V, W, X, o, q, f, Y, e, r, Z, aa, s i
	var ab, t, ac, ad, g, ae, c i
	var w, x, y, af, ag, h, ah, ai, z, A j
	_, _, _, _, _, _, _, _ = F, L, R, T, X, aa, ac, ae
	C = m.G0
	b = C - 32
	m.G0 = b
	if l5 == 0 {
		goto e
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if D&15 != 0 {
		goto f
	}
	k = 0
	E = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(k), base.Ui32(i(10))))
	if E == k {
		goto g
	}
f:
	F = Fn9547(m, l1, 0)
	a = m.M
g:
	G = 0
	H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l3, i(0), 4)))))
	if H == G {
		goto h
	}
i:
	N = 0
	O = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l3, i(0), 4)))))
	if O == N {
		goto j
	}
	if l6 != 0 {
		goto k
	}
	l = 0
l:
	d = l0 + 3128
m:
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if P&15 != 0 {
		goto n
	}
	n = 0
	Q = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(n), base.Ui32(i(10))))
	if Q == n {
		goto o
	}
n:
	R = Fn9547(m, d, 0)
	a = m.M
o:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6204, 4)))
	T = Fn9543(m, S, 14)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	Fn24131(m, l0, l)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	X = Fn9550(m, d)
	a = m.M
	o = 0
	q = 16
	f = b + q
	Y = m.G0
	e = Y - q
	m.G0 = e
	r = Fn9115(m, o, 1, e+8)
	a = m.M
	if r == o {
		goto p
	}
	Z = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(Z+28)), 0, 4))) = r
q:
	m.G0 = e + 16
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	h = 10000000
	ah = j(*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))))
	ai = base.I64_div_u_s(ah, j(100))
	z = ag*h + ai + 20000000
	A = base.I64_div_u_s(z, h)
	*J(p.Add(a, u(b))) = A
	*I(p.Add(a, v(u(b))+8)) = base.I32_wrap_i64(z-A*h) * 100
	aa = Fn9520(m, l2, l1, b)
	a = m.M
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if u(s) < 2 {
		goto r
	}
	*I(p.Add(a, u(l4))) = s + -2
s:
	ad = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l3, i(0), 4)))))
	if ad != 0 {
		goto m
	}
j:
	g = 0
	if l5 == g {
		c = g
		goto a
	}
	ae = Fn9550(m, l1)
	a = m.M
	c = g
a:
	m.G0 = b + 32
	return c
h:
	L = Fn9550(m, l1)
	a = m.M
	c = 0
	goto a
e:
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l3, i(0), 4)))))
	if K != 0 {
		goto i
	}
	c = 3082
	goto a
k:
	l = 1053
	goto l
b:
	return 0
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = 0
	w = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	x = 1000000000
	y = base.I64_div_u_s(w, x)
	*J(p.Add(a, u(f))) = y
	af = w - y*x
	*U(p.Add(a, v(u(f))+8)) = u(af)
	goto q
r:
	ab = 0
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l3, i(0), 4)))))
	if l5 == ab {
		goto c
	}
	if t == 0 {
		goto c
	}
	ac = Fn9550(m, l1)
	a = m.M
d:
	c = 1
	goto a
c:
	if t == 0 {
		goto s
	}
	goto d
	goto d
}
func Fn46801(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, A, f, c, B, C, D, s, E, F, b, g, t, d, h, w i
	var k, l, x, y, e, G, H, n, o, z, q, r, J, K i
	j = 0
	A = m.G0
	f = A - 16
	m.G0 = f
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = j
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c == j {
		s = j
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+-48)), 0, 4)))
	s = c + D
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = s
	Fn46851(m, B, f+12)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if u(t) <= u(g) {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = c
	r = g + 4
b:
	*I(p.Add(a, v(u(b))+4)) = r
	m.G0 = f + 16
	return 0
a:
	return 0
e:
	Fn9770(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn47127(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d = *I(p.Add(a, u(b)))
	h = g - d
	w = h >> 2
	k = w + 1
	if 1073741824 <= u(k) {
		goto f
	}
	l = t - d
	x = l >> 1
	if u(k) < u(x) {
		goto g
	}
	y = k
h:
	if u(l) < 2147483644 {
		goto i
	}
	e = 1073741823
j:
	if e != 0 {
		goto k
	}
	n = 0
l:
	o = n + h
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = c
	z = o - w<<2
	if h == 0 {
		goto m
	}
	base.MemoryCopy(m, z, d, h)
m:
	*I(p.Add(a, v(u(b))+8)) = n + e<<2
	q = o + 4
	*I(p.Add(a, v(u(b))+4)) = q
	*I(p.Add(a, u(b))) = z
	if d == 0 {
		r = q
		goto b
	}
	Fn9018(m, d, l)
	a = m.M
	r = q
	goto b
k:
	if 1073741824 <= u(e) {
		goto e
	}
	G = Fn9012(m, e<<2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	n = G
	goto l
g:
	y = x
	goto h
i:
	e = y
	goto j
}
func Fn46805(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, A, f, c, B, C, D, s, E, F, b, g, t, d, h, w i
	var k, l, x, y, e, G, H, n, o, z, q, r, J, K i
	j = 0
	A = m.G0
	f = A - 16
	m.G0 = f
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = j
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c == j {
		s = j
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+-48)), 0, 4)))
	s = c + D
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = s
	Fn46851(m, B, f+12)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if u(t) <= u(g) {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = c
	r = g + 4
b:
	*I(p.Add(a, v(u(b))+4)) = r
	m.G0 = f + 16
	return 0
a:
	return 0
e:
	Fn9770(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn47128(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d = *I(p.Add(a, u(b)))
	h = g - d
	w = h >> 2
	k = w + 1
	if 1073741824 <= u(k) {
		goto f
	}
	l = t - d
	x = l >> 1
	if u(k) < u(x) {
		goto g
	}
	y = k
h:
	if u(l) < 2147483644 {
		goto i
	}
	e = 1073741823
j:
	if e != 0 {
		goto k
	}
	n = 0
l:
	o = n + h
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = c
	z = o - w<<2
	if h == 0 {
		goto m
	}
	base.MemoryCopy(m, z, d, h)
m:
	*I(p.Add(a, v(u(b))+8)) = n + e<<2
	q = o + 4
	*I(p.Add(a, v(u(b))+4)) = q
	*I(p.Add(a, u(b))) = z
	if d == 0 {
		r = q
		goto b
	}
	Fn9018(m, d, l)
	a = m.M
	r = q
	goto b
k:
	if 1073741824 <= u(e) {
		goto e
	}
	G = Fn9012(m, e<<2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	n = G
	goto l
g:
	y = x
	goto h
i:
	e = y
	goto j
}
func Fn46809(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, A, f, c, B, C, D, s, E, F, b, g, t, d, h, w i
	var k, l, x, y, e, G, H, n, o, z, q, r, J, K i
	j = 0
	A = m.G0
	f = A - 16
	m.G0 = f
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = j
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c == j {
		s = j
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+-48)), 0, 4)))
	s = c + D
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = s
	Fn46851(m, B, f+12)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if u(t) <= u(g) {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = c
	r = g + 4
b:
	*I(p.Add(a, v(u(b))+4)) = r
	m.G0 = f + 16
	return 0
a:
	return 0
e:
	Fn9770(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn47129(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d = *I(p.Add(a, u(b)))
	h = g - d
	w = h >> 2
	k = w + 1
	if 1073741824 <= u(k) {
		goto f
	}
	l = t - d
	x = l >> 1
	if u(k) < u(x) {
		goto g
	}
	y = k
h:
	if u(l) < 2147483644 {
		goto i
	}
	e = 1073741823
j:
	if e != 0 {
		goto k
	}
	n = 0
l:
	o = n + h
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = c
	z = o - w<<2
	if h == 0 {
		goto m
	}
	base.MemoryCopy(m, z, d, h)
m:
	*I(p.Add(a, v(u(b))+8)) = n + e<<2
	q = o + 4
	*I(p.Add(a, v(u(b))+4)) = q
	*I(p.Add(a, u(b))) = z
	if d == 0 {
		r = q
		goto b
	}
	Fn9018(m, d, l)
	a = m.M
	r = q
	goto b
k:
	if 1073741824 <= u(e) {
		goto e
	}
	G = Fn9012(m, e<<2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	n = G
	goto l
g:
	y = x
	goto h
i:
	e = y
	goto j
}
func Fn46812(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, A, f, c, B, C, D, s, E, F, b, g, t, d, h, w i
	var k, l, x, y, e, G, H, n, o, z, q, r, J, K i
	j = 0
	A = m.G0
	f = A - 16
	m.G0 = f
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = j
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c == j {
		s = j
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+-48)), 0, 4)))
	s = c + D
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = s
	Fn46851(m, B, f+12)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if u(t) <= u(g) {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = c
	r = g + 4
b:
	*I(p.Add(a, v(u(b))+4)) = r
	m.G0 = f + 16
	return 0
a:
	return 0
e:
	Fn9770(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn47131(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d = *I(p.Add(a, u(b)))
	h = g - d
	w = h >> 2
	k = w + 1
	if 1073741824 <= u(k) {
		goto f
	}
	l = t - d
	x = l >> 1
	if u(k) < u(x) {
		goto g
	}
	y = k
h:
	if u(l) < 2147483644 {
		goto i
	}
	e = 1073741823
j:
	if e != 0 {
		goto k
	}
	n = 0
l:
	o = n + h
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = c
	z = o - w<<2
	if h == 0 {
		goto m
	}
	base.MemoryCopy(m, z, d, h)
m:
	*I(p.Add(a, v(u(b))+8)) = n + e<<2
	q = o + 4
	*I(p.Add(a, v(u(b))+4)) = q
	*I(p.Add(a, u(b))) = z
	if d == 0 {
		r = q
		goto b
	}
	Fn9018(m, d, l)
	a = m.M
	r = q
	goto b
k:
	if 1073741824 <= u(e) {
		goto e
	}
	G = Fn9012(m, e<<2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	n = G
	goto l
g:
	y = x
	goto h
i:
	e = y
	goto j
}
func Fn46815(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, A, f, c, B, C, D, s, E, F, b, g, t, d, h, w i
	var k, l, x, y, e, G, H, n, o, z, q, r, J, K i
	j = 0
	A = m.G0
	f = A - 16
	m.G0 = f
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = j
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c == j {
		s = j
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+-48)), 0, 4)))
	s = c + D
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = s
	Fn46851(m, B, f+12)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if u(t) <= u(g) {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = c
	r = g + 4
b:
	*I(p.Add(a, v(u(b))+4)) = r
	m.G0 = f + 16
	return 0
a:
	return 0
e:
	Fn9770(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn47132(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d = *I(p.Add(a, u(b)))
	h = g - d
	w = h >> 2
	k = w + 1
	if 1073741824 <= u(k) {
		goto f
	}
	l = t - d
	x = l >> 1
	if u(k) < u(x) {
		goto g
	}
	y = k
h:
	if u(l) < 2147483644 {
		goto i
	}
	e = 1073741823
j:
	if e != 0 {
		goto k
	}
	n = 0
l:
	o = n + h
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = c
	z = o - w<<2
	if h == 0 {
		goto m
	}
	base.MemoryCopy(m, z, d, h)
m:
	*I(p.Add(a, v(u(b))+8)) = n + e<<2
	q = o + 4
	*I(p.Add(a, v(u(b))+4)) = q
	*I(p.Add(a, u(b))) = z
	if d == 0 {
		r = q
		goto b
	}
	Fn9018(m, d, l)
	a = m.M
	r = q
	goto b
k:
	if 1073741824 <= u(e) {
		goto e
	}
	G = Fn9012(m, e<<2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	n = G
	goto l
g:
	y = x
	goto h
i:
	e = y
	goto j
}
func Fn46818(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, A, f, c, B, C, D, s, E, F, b, g, t, d, h, w i
	var k, l, x, y, e, G, H, n, o, z, q, r, J, K i
	j = 0
	A = m.G0
	f = A - 16
	m.G0 = f
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = j
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c == j {
		s = j
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+-48)), 0, 4)))
	s = c + D
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = s
	Fn46851(m, B, f+12)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if u(t) <= u(g) {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = c
	r = g + 4
b:
	*I(p.Add(a, v(u(b))+4)) = r
	m.G0 = f + 16
	return 0
a:
	return 0
e:
	Fn9770(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn47133(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d = *I(p.Add(a, u(b)))
	h = g - d
	w = h >> 2
	k = w + 1
	if 1073741824 <= u(k) {
		goto f
	}
	l = t - d
	x = l >> 1
	if u(k) < u(x) {
		goto g
	}
	y = k
h:
	if u(l) < 2147483644 {
		goto i
	}
	e = 1073741823
j:
	if e != 0 {
		goto k
	}
	n = 0
l:
	o = n + h
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = c
	z = o - w<<2
	if h == 0 {
		goto m
	}
	base.MemoryCopy(m, z, d, h)
m:
	*I(p.Add(a, v(u(b))+8)) = n + e<<2
	q = o + 4
	*I(p.Add(a, v(u(b))+4)) = q
	*I(p.Add(a, u(b))) = z
	if d == 0 {
		r = q
		goto b
	}
	Fn9018(m, d, l)
	a = m.M
	r = q
	goto b
k:
	if 1073741824 <= u(e) {
		goto e
	}
	G = Fn9012(m, e<<2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	n = G
	goto l
g:
	y = x
	goto h
i:
	e = y
	goto j
}
func Fn46956(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var o, c, d, g, h, q, r, k, s, l, f, t, w, x, e, y i
	var z, A, n, C, D, E, F, G, H i
	var K j
	_, _ = E, G
	o = m.G0
	c = o - 80
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = l1
	*I(p.Add(a, v(u(c))+56)) = 11027292
	*I(p.Add(a, v(u(c))+52)) = 0
	*I(p.Add(a, v(u(c))+4)) = l0
	base.MemoryFill(m, c+8, i(0), i(40))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1764, 4)))
	h = 0
	q = *I(p.Add(a, base.MemoryEA(m, 0, 14841516, 4)))
	*I(p.Add(a, v(u(d))+1764)) = q
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	*I(p.Add(a, v(u(c))+48)) = r
	*I(p.Add(a, v(u(l0))+184)) = c + 4
	*B(p.Add(a, v(u(c))+3)) = b(h)
	*B(p.Add(a, v(u(c))+2)) = b(h)
	k = Fn46864(m, l0, c+56, c+52, c+3, c+2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if k != 0 {
		goto b
	}
	l = *I(p.Add(a, v(u(c))+52))
	if l == 0 {
		goto d
	}
	f = Fn8999(m, l, 10282704, 10282752, -1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if f != 0 {
		goto e
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 0
b:
	*I(p.Add(a, v(u(d))+1764)) = g
	G = Fn46843(m, c+4)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	m.G0 = c + 80
	return k
a:
	D = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 1764, 4))) = g
	E = Fn46843(m, c+4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
c:
	return 0
e:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 412, 4)))
	e = m.T0[x].(func(*base.Module, i) i)(m, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = e
	if e != 0 {
		goto f
	}
	n = 0
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = n
	Fn46851(m, l0, c+76)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
f:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z+-48)), 0, 4)))
	n = e + A
	goto g
}
func Fn51309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, c, b, D, l, E, F, n, o, q, r, s, d, t, G, w i
	var e, f, g, x, y, H, z, h, j, A, J, k, K, L, N, O i
	var P, Q, R, S, T, U, V, B i
	C = m.G0
	c = C - 16
	m.G0 = c
	b = Fn51304(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
	B = 0
e:
	m.G0 = c + 16
	return B
d:
	l = 0
	if l1 == l {
		n = l
		goto f
	}
	E = Fn8999(m, l1, 11105116, 11107924, -1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = E
f:
	o = l0 + 388
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 388, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 392, 4)))
	s = (r - q) >> 2
	if s == 0 {
		goto b
	}
	d = q
	t = s
g:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if G != n {
		goto h
	}
	e = d
i:
	if e != 0 {
		goto j
	}
	f = r
k:
	g = *I(p.Add(a, v(u(l0))+392))
	if f == g {
		goto l
	}
	x = 4
m:
	y = f + x
	if y == g {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = b
	Fn51310(m, o, y, c+8)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+392))
	h = *I(p.Add(a, v(u(l0))+388))
	if z == h {
		goto c
	}
	j = h
	A = 0
o:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	k = A + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 12, 4))) = k
	if (z-h)>>2 != k {
		j = j + 4
		A = k
		goto o
	}
c:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 56, 4)))
	m.T0[O].(func(*base.Module, i, i))(m, b, l2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, u(b)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 48, 4)))
	m.T0[R].(func(*base.Module, i, i))(m, b, l3)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn51303(m, l0, l2, l3)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		U = *I(p.Add(a, u(b)))
		V = *I(p.Add(a, base.MemoryEA(m, v(u(U+-164)), 0, 4)))
		B = b + V
		goto e
	}
a:
	return 0
n:
	K = *I(p.Add(a, v(u(l0))+388))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = (g-K)>>2 + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = b
	Fn46127(m, o, c+12)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto c
b:
	e = 0
	goto i
h:
	w = t + -1
	if w != 0 {
		d = d + 4
		t = w
		goto g
	}
	goto b
j:
	f = e
	goto k
l:
	x = 0
	goto m
}
func Fn51625(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, q, r, s, t, e, d, w, f, x, y, z, g, h, k, A i
	var C, D, l, E, F, G, H, K, n i
	var o, L, N, O, P, Q, R j
	c = 0
	o = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	*J(p.Add(a, v(u(l0))+32)) = o
	s = *I(p.Add(a, v(u(l0))+12))
	t = *I(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, v(u(l0))+8)) = o
	e = 16
	d = l0 + e
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, u(d))) = c
	f = l0 + 40
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, u(f))) = c
	L = *J(p.Add(a, u(l0)))
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, u(l0))) = N
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 4)))
	*I(p.Add(a, u(d))) = y
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = O
	P = *J(p.Add(a, v(u(l0))+24))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 1))))
	*B(p.Add(a, v(u(l1))+8)) = b(c)
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 19, 1))) = b(c)
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(a, v(u(l0))+24)) = Q
	g = 32
	h = l1 + g
	k = l0 + g
	A = i(*S(p.Add(a, v(u(l0))+43)))
	if -1 < A {
	} else {
		C = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
		Fn9058(m, C)
		a = m.M
	}
	R = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = R
	n = 40
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1+n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+n)), 0, 4))) = D
	l = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 43, 1))) = b(l)
	*B(p.Add(a, v(u(l1))+32)) = b(l)
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 1))))
	*B(p.Add(a, v(u(l0))+44)) = b(E)
	*J(p.Add(a, u(l1))) = L
	F = i(*S(p.Add(a, v(u(l1))+19)))
	if -1 < F {
	} else {
		G = *I(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 4)))
		Fn9058(m, G)
		a = m.M
	}
	*J(p.Add(a, v(u(l1))+24)) = P
	*I(p.Add(a, v(u(l1))+16)) = w
	*I(p.Add(a, v(u(l1))+12)) = s
	*I(p.Add(a, v(u(l1))+8)) = t
	H = i(*S(p.Add(a, v(u(l1))+43)))
	if -1 < H {
	} else {
		K = *I(p.Add(a, u(h)))
		Fn9058(m, K)
		a = m.M
	}
	*B(p.Add(a, v(u(l1))+44)) = b(z)
	*I(p.Add(a, v(u(l1))+40)) = x
	*I(p.Add(a, v(u(l1))+36)) = r
	*I(p.Add(a, v(u(l1))+32)) = q
	return
}
func Fn52173(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, b, g, x, y, z, A, n, B, C, o, c, D, q, r, E i
	var s, F, G, d, H, K, h, e, L, N, t, O, l, f i
	var P j
	_ = z
	w = m.G0
	b = w - 32
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if g == 0 {
		goto f
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	switch x + -2 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
f:
	*I(p.Add(a, u(l3))) = l2
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	f = 1
	goto b
g:
	e = Fn52206(m, g, 16)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	N = *I(p.Add(a, u(l3)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = N
	*I(p.Add(a, v(u(b))+24)) = l2
	t = Fn66547(m, e, b+28, l1, b+24)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(b))+28))
	*I(p.Add(a, u(l3))) = l
	if t != 0 {
		goto d
	}
	if l == 0 {
		goto d
	}
	base.MemoryCopy(m, l1, e, l)
d:
	Fn9058(m, e)
	a = m.M
	f = base.B2i32(t != 0)
	goto b
h:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if y != 0 {
		o = g
		goto i
	}
	z = 0
	A = *I(p.Add(a, base.MemoryEA(m, 0, 14730536, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = A
	P = *J(p.Add(a, k[32]))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = P
	n = Fn65974(m, b+8)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = n
	if n == 0 {
		goto c
	}
	C = *I(p.Add(a, u(l3)))
	o = C
i:
	c = Fn52206(m, o, 16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	q = *I(p.Add(a, v(u(l0))+8))
	r = 1
	E = *I(p.Add(a, u(l3)))
	s = 0
	F = Fn65982(m, q)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = Fn65978(m, q, c, E, l1, l2, s, s, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if 4294967176 < u(d) {
		h = r
		goto e
	}
	K = *I(p.Add(a, u(l3)))
	if d != K {
		h = r
		goto e
	}
	if d == 0 {
		goto j
	}
	base.MemoryCopy(m, l1, c, d)
j:
	h = 0
e:
	Fn9058(m, c)
	a = m.M
	f = h
	goto b
a:
	return 0
}
func Fn52358(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ap, y, b, aq, ar, z, as, A, at, C, P, e, f, Q, au, o i
	var R, T, q, av, r, U, V, s, aw, t, W, X, Y, w, ax, Z i
	var g, c, d, ay, D, J, az, aa, ab, ac, K, L, E, k, l, F i
	var ad, aA, ae, n, aB, af, ag, ah, ai, aj, aC, aD, N, ak, G, al i
	var aE, am, x, an, aF, h, aG, aH, aI, aJ, aK, H, aL, O, aM, ao i
	var aN, aO, aP, aQ i
	var aR j
	_, _, _ = as, aC, aL
	ap = m.G0
	y = ap - 16
	m.G0 = y
	b = Fn9646(m, y+4, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto e
	}
j:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	as = base.B2i32(z < 0)
	if z < 0 {
		goto k
	}
	A = z
l:
	if A < 1 {
		goto c
	}
	at = *I(p.Add(a, u(b)))
	if z < 0 {
		goto m
	}
	C = b
n:
	P = C + A
	e = A
	f = C
o:
	Q = 0
	if f&3 == Q {
		goto f
	}
	if e == 0 {
		goto f
	}
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if au != 45 {
		goto p
	}
	k = f
	l = e
b:
	F = k
	ad = l
q:
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	if aA != 45 {
		goto r
	}
	n = F
s:
	if n == 0 {
		goto c
	}
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if aB == 45 {
		goto t
	}
	af = 1
	ag = n + af
	ah = P - ag
	if af <= ah {
		e = ah
		f = ag
		goto o
	}
c:
	N = 18401004
	ak = *I(p.Add(a, base.MemoryEA(m, 18401000, 4, 4)))
	if ak == 0 {
		goto g
	}
	G = ak
	al = N
u:
	aE = Fn15126(m, G+16, b)
	a = m.M
	am = base.I32_extend8_s(aE)
	if am < 0 {
		goto v
	}
	x = G
w:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(am)>>29)&4)), 0, 4)))
	if an != 0 {
		G = an
		al = x
		goto u
	}
	if x == N {
		goto g
	}
	aF = Fn15126(m, b, x+16)
	a = m.M
	if -1 < base.I32_extend8_s(aF) {
		h = x
		goto x
	}
g:
	h = N
x:
	if l1 == 0 {
		goto h
	}
	if h == 18401004 {
		goto h
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 4)))
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 39, 1))))
	aL = base.B2i32(H < 0)
	if H < 0 {
		goto y
	}
	O = H
z:
	if O == 0 {
		goto A
	}
	aM = *I(p.Add(a, v(u(h))+28))
	if H < 0 {
		goto B
	}
	ao = h + 28
C:
	base.MemoryCopy(m, l1, ao, O)
A:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 512, 4))) = aN
h:
	aO = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < aO {
		goto D
	}
	aP = *I(p.Add(a, u(b)))
	aQ = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, aP, aQ&2147483647)
	a = m.M
D:
	m.G0 = y + 16
	return
e:
	return
E:
	aG = i(m.ExcTag)
	aR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = y
	aH = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < aH {
		goto F
	}
	aI = *I(p.Add(a, u(b)))
	aJ = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, aI, aJ&2147483647)
	a = m.M
F:
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(aR)
		m.ExcPending = 1
	}
	goto e
k:
	A = ar
	goto l
m:
	C = at
	goto n
t:
	if n == P {
		goto c
	}
	ai = n - C
	if ai == -1 {
		goto c
	}
	aj = 1
	aC = Fn7943(m, b, ai, aj, 545311, aj)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto E
	}
	goto j
d:
	n = 0
	goto s
a:
	if g == 0 {
		goto d
	}
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if ay == 45 {
		L = c
		E = d
		goto i
	}
	if u(d) < 4 {
		L = c
		E = d
		goto i
	}
	D = c
	J = d
G:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	aa = az ^ 757935405
	ab = -2139062144
	if (16843008-aa|aa)&ab != ab {
		k = D
		l = J
		goto b
	}
	ac = D + 4
	K = J + -4
	if 3 < u(K) {
		D = ac
		J = K
		goto G
	}
	L = ac
	E = K
i:
	if E == 0 {
		goto d
	}
	k = L
	l = E
	goto b
f:
	g = base.B2i32(e != Q)
	c = f
	d = e
	goto a
p:
	o = e + -1
	R = 0
	T = base.B2i32(o != R)
	q = f + 1
	if q&3 == R {
		g = T
		c = q
		d = o
		goto a
	}
	if o == 0 {
		g = T
		c = q
		d = o
		goto a
	}
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if av == 45 {
		k = q
		l = o
		goto b
	}
	r = e + -2
	U = 0
	V = base.B2i32(r != U)
	s = f + 2
	if s&3 == U {
		g = V
		c = s
		d = r
		goto a
	}
	if r == 0 {
		g = V
		c = s
		d = r
		goto a
	}
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if aw == 45 {
		k = s
		l = r
		goto b
	}
	t = e + -3
	W = 0
	X = base.B2i32(t != W)
	Y = 3
	w = f + Y
	if w&Y == W {
		g = X
		c = w
		d = t
		goto a
	}
	if t == 0 {
		g = X
		c = w
		d = t
		goto a
	}
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if ax == 45 {
		k = w
		l = t
		goto b
	}
	Z = e + -4
	g = base.B2i32(Z != 0)
	c = f + 4
	d = Z
	goto a
r:
	ae = ad + -1
	if ae != 0 {
		F = F + 1
		ad = ae
		goto q
	}
	goto d
v:
	x = al
	goto w
y:
	O = aK
	goto z
B:
	ao = aM
	goto C
}
func Fn52381(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var V, c, W, d, b, X, h, k, G, Y, l, e, n, o, H, K i
	var Z, L, N, q, r, s, O, aa, t, w, x, ab, y, f, z, A i
	var P, Q, ac, R, S, C, D, E, T, U, ad, F i
	var g j
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	c = base.I32_wrap_i64(g)
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = base.I32_wrap_i64(j(v(g) >> 32))
	b = (V-c)<<3 + (W - d)
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if X != 1 {
		goto b
	}
	if 4294967296 <= v(g) {
		goto c
	}
	l = c
	e = b
	n = 0
d:
	if 32 <= u(e) {
		goto e
	}
	r = e
	s = n
	O = l
f:
	if r == 0 {
		F = s
		goto a
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	return base.I32_popcnt(aa&i(base.Ui32(i(-1))>>(uint(32-r)%32))) + s
a:
	return F
b:
	if 4294967296 <= v(g) {
		goto g
	}
	y = c
	f = b
	z = 0
h:
	if 32 <= u(f) {
		goto i
	}
	D = f
	E = z
	T = y
j:
	if D == 0 {
		F = E
		goto a
	}
	U = -1
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	F = base.I32_popcnt(i(u(U)>>(uint(32-D)%32))&(ad^U)) + E
	goto a
c:
	h = 32 - d
	if u(b) < u(h) {
		goto k
	}
	k = h
l:
	G = -1
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = c + 4
	e = b - k
	n = base.I32_popcnt(i(u(G)>>(uint(h-k)%32)) & (G << (uint(d) % 32)) & Y)
	goto d
k:
	k = b
	goto l
e:
	o = l
	H = e
	K = n
m:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	L = base.I32_popcnt(Z) + K
	N = o + 4
	q = H + -32
	if 31 < u(q) {
		o = N
		H = q
		K = L
		goto m
	}
	r = q
	s = L
	O = N
	goto f
g:
	t = 32 - d
	if u(b) < u(t) {
		goto n
	}
	w = t
o:
	x = -1
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	y = c + 4
	f = b - w
	z = base.I32_popcnt(i(u(x)>>(uint(t-w)%32)) & (x << (uint(d) % 32)) & (ab ^ x))
	goto h
n:
	w = b
	goto o
i:
	A = y
	P = f
	Q = z
p:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	R = base.I32_popcnt(ac^-1) + Q
	S = A + 4
	C = P + -32
	if 31 < u(C) {
		A = S
		P = C
		Q = R
		goto p
	}
	D = C
	E = R
	T = S
	goto j
}
func Fn52580(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, d, c, C, D, E, F, e, h, o, q, G, H, k, l, r i
	var f, s, t, w, K, x, g, n i
	var y, L, N, z j
	A = m.G0
	d = A - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l1
	c = Fn52576(m, l0, d+12, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4))) = 2
	*I(p.Add(a, v(u(c))+92)) = 0
	*I(p.Add(a, u(c))) = 10997512
	D = i(*B(p.Add(a, v(u(c))+82)))
	if D != 1 {
		goto e
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 160, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 3, 1))))
	if F == 0 {
		goto f
	}
	e = *I(p.Add(a, v(u(c))+12))
	h = *I(p.Add(a, v(u(c))+8))
	if u(e) < u(h) {
		goto g
	}
	y = *J(p.Add(a, v(u(c))+24))
	if 7 < v(y-base.I64_extend_i32_s(e-h)) {
		goto h
	}
g:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 8))) = 0
	g = 163899
b:
	*I(p.Add(a, v(u(c))+32)) = g
	n = g
c:
	*B(p.Add(a, v(u(c))+82)) = b(base.B2i32(n == 0))
e:
	m.G0 = d + 16
	return c
a:
	return 0
d:
	r = base.I32_wrap_i64(z) - l + k
	if u(l) < u(k) {
		goto i
	}
	f = r
j:
	*I(p.Add(a, v(u(c))+96)) = f
	if f != 0 {
		goto k
	}
	g = 468236
	goto b
f:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 8))) = 4
	G = *I(p.Add(a, v(u(c))+8))
	H = *I(p.Add(a, v(u(c))+12))
	N = *J(p.Add(a, v(u(c))+24))
	k = G
	z = N
	l = H
	goto d
h:
	L = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	o = e + 8
	*I(p.Add(a, v(u(c))+12)) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 8))) = L
	q = *I(p.Add(a, v(u(c))+32))
	if q == 0 {
		k = h
		z = y
		l = o
		goto d
	}
	n = q
	goto c
i:
	f = 0
	goto j
k:
	if u(f) < 512 {
		t = r
		goto l
	}
	s = 511
	*I(p.Add(a, v(u(c))+96)) = s
	t = s
l:
	w = Fn52581(m, c+8, t)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+92)) = w
	x = *I(p.Add(a, v(u(c))+32))
	if w|x != 0 {
		n = x
		goto c
	}
	g = 78822
	goto b
}
func Fn52593(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, d, c, z, A, f, e, C, D, h, g, E, k, l, n, F i
	var G, H, K, L, N, o, O, q, r, s, t, P, Q, R i
	var w, S, T, x, V j
	_ = D
	y = m.G0
	d = y - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l1
	c = Fn52576(m, l0, d+12, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = w
	*I(p.Add(a, v(u(c))+112)) = 255
	*J(p.Add(a, v(u(c))+104)) = w
	*I(p.Add(a, v(u(c))+92)) = 0
	*I(p.Add(a, u(c))) = 11144896
	A = i(*B(p.Add(a, v(u(c))+82)))
	if A != 1 {
		goto b
	}
	f = *I(p.Add(a, v(u(c))+56))
	e = Fn9012(m, 8)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = 0
	D = base.B2i32(f == 40)
	if f == 40 {
		goto c
	}
	h = 11144684
d:
	*I(p.Add(a, u(e))) = h
	g = *I(p.Add(a, v(u(c))+12))
	E = *I(p.Add(a, v(u(c))+24))
	k = *I(p.Add(a, v(u(c))+8))
	if u(g) < u(k) {
		goto e
	}
	l = E - g + k
f:
	if f == 40 {
		goto g
	}
	n = 11144676
h:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	m.T0[F].(func(*base.Module, i, i, i, i, i))(m, d+4, e, g, l, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto i
	}
	o = i(*B(p.Add(a, v(u(d))+8)))
	O = o ^ 1
	*B(p.Add(a, v(u(c))+82)) = b(O)
	if o != 0 {
		goto j
	}
	q = *I(p.Add(a, v(u(c))+12))
	r = *I(p.Add(a, v(u(c))+8))
	T = j(*U(p.Add(a, v(u(d))+4)))
	x = base.I64_extend_i32_s(q-r) + T
	V = *J(p.Add(a, v(u(c))+24))
	if v(x) < v(V) {
		goto k
	}
	*I(p.Add(a, v(u(c))+32)) = 163862
	t = q
l:
	*I(p.Add(a, v(u(c))+92)) = t
j:
	P = *I(p.Add(a, u(e)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 12, 4)))
	m.T0[Q].(func(*base.Module, i))(m, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	return c
a:
	return 0
c:
	h = 11144484
	goto d
i:
	H = i(m.ExcTag)
	S = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 12, 4)))
	m.T0[L].(func(*base.Module, i))(m, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(S)
		m.ExcPending = 1
	}
	goto a
e:
	l = 0
	goto f
g:
	n = 11144476
	goto h
k:
	s = r + base.I32_wrap_i64(x)
	*I(p.Add(a, v(u(c))+12)) = s
	t = s
	goto l
}
func Fn52934(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, d, t, j, w, x, y, z, A, C, D, e, E, F, G i
	var f, l, c, n, g, o, q, r, K, L i
	_ = K
	s = m.G0
	b = s - 80
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
	if t&2 == 0 {
		goto b
	}
	j = *I(p.Add(a, v(u(l0))+36))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 94, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = w
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+98)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(j+4)), 0, 2))) = h(x)
	f = 6
c:
	l = *I(p.Add(a, v(u(l0))+280))
	if f == l {
		goto d
	}
	c = 50
e:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[33]))), 0, 1))))
	if n == 47 {
		goto a
	}
	if n == 92 {
		goto a
	}
	g = -1
	o = c + g
	if o != g {
		c = o
		goto e
	}
	q = g
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 4))) = l
	r = 64
	*I(p.Add(a, base.MemoryEA(m, v(u(b+r)), 0, 4))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8))) = 11046
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = 1048576
	*I(p.Add(a, base.MemoryEA(m, v(u(b+44)), 0, 4))) = q + 518333
	*I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = 11535
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = 128
	*I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 4))) = 11149128
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = 512
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 1
	*I(p.Add(a, u(b))) = 65536
	K = Fn16056(m, 1, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto g
	}
d:
	m.G0 = b + 80
	return
b:
	y = *I(p.Add(a, v(u(l0))+36))
	z = *I(p.Add(a, v(u(l0))+8))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 160, 4)))
	C = *I(p.Add(a, v(u(l0))+4))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 444, 4)))
	e = A + D*112
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn16211(m, y, l1, e, E)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		G = *I(p.Add(a, u(e)))
		f = G
		goto c
	}
g:
	return
a:
	q = c
	goto f
}
func Fn52936(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, y, Q, z, f, h, b, c, R, d, S, T, U, V, W, j i
	var A, e, C, k, X, l, D, Y, n, E, F, G, H, Z, J, o i
	var K, aa, ab, ac, ad, L, ae, q, r, s, af, ag, N, ah, O, ai i
	var t, g, w, P, aj i
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 364, 4)))
	if Q == 0 {
		goto a
	}
	z = 0
	f = x
	h = y
	b = z
	c = z
e:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(R+c<<2)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 132, 4)))
	if S == 0 {
		goto f
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 136, 1))))
	if T != 1 {
		t = f
		g = h
		w = b
		goto b
	}
f:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 132, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 20, 4)))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(V+i(u(c)>>3))), 0, 1))))
	if i(u(W)>>(uint(c&7)%32))&1 == 0 {
		t = f
		g = h
		w = b
		goto b
	}
	j = 0
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	if A&1047552 == j {
		s = j
		goto c
	}
	e = j
	C = A
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	if k != 0 {
		goto h
	}
	X = *I(p.Add(a, v(u(d))+40))
	G = X
i:
	if G != 0 {
		goto j
	}
	H = 0
k:
	L = H
l:
	if L == 0 {
		s = e
		goto c
	}
	ae = *I(p.Add(a, v(u(l0))+52))
	q = ae
m:
	r = e + 1
	if u(r) < u(i(u(q)>>10)&1023) {
		e = r
		C = q
		goto g
	}
	s = r
c:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(af+b<<2)), 0, 4))) = ag + s*24
	N = b + 1
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if N == ah {
		goto a
	}
	O = *I(p.Add(a, v(u(l1))+24))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	t = O
	g = ai
	w = N
b:
	P = c + 1
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 364, 4)))
	if u(P) < u(aj) {
		f = t
		h = g
		b = w
		c = P
		goto e
	}
a:
	return
d:
	if o == 0 {
		q = C
		goto m
	}
	K = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 112, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 32, 4)))
	ac = m.T0[ab].(func(*base.Module, i, i, i) i)(m, K, J, o)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto n
	}
	L = ac
	goto l
o:
	Z = *I(p.Add(a, v(u(d))+40))
	J = k
	o = Z
	goto d
h:
	if e == 0 {
		goto o
	}
	l = k
	D = e
p:
	Y = Fn9478(m, l)
	a = m.M
	n = l + Y + 1
	E = D + -1
	if E != 0 {
		l = n
		D = E
		goto p
	}
	F = *I(p.Add(a, v(u(d))+40))
	if n != 0 {
		J = n
		o = F
		goto d
	}
	G = F
	goto i
j:
	H = -1
	goto k
n:
	return
}
func Fn53480(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64) int32 {
	a := m.M
	var H, c, g, s, h, K, t, w, k, x, y, z, L, A, e, d i
	var l, N, O, C, P, D, Q i
	var E, n, o, q, f, r, F, G j
	H = m.G0
	c = H - 48
	m.G0 = c
	if l3 == 0 {
		goto d
	}
	E = 1048576
	if v(l3) < v(E) {
		goto e
	}
	n = E
f:
	g = base.I32_wrap_i64(n)
	s = l1 + g
	h = Fn9060(m, 1, s)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if h == 0 {
		d = 0
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = h + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = s + -1
	t = c + 4
	w = c + 44
	k = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if u(k) < u(g) {
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	y = (x + l1 + -1) & (0 - l1)
	z = y - x
	if u(k-g) < u(z) {
		goto c
	}
	*I(p.Add(a, u(t))) = y
	*I(p.Add(a, u(w))) = k - z
c:
	A = 0
	e = *I(p.Add(a, v(u(c))+4))
	if e == A {
		d = A
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e+-8)), 0, 4))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(e+-4)), 0, 4))) = e - h
	d = e
b:
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = l
	*J(p.Add(a, v(u(c))+32)) = 0
	*I(p.Add(a, v(u(c))+16)) = l
	*B(p.Add(a, v(u(c))+12)) = b(l)
	*J(p.Add(a, v(u(c))+4)) = 8589935104
	o = l3 + l2
	if v(o) <= v(l2) {
		goto g
	}
	q = l2
	f = n
h:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	C = Fn57613(m, c+4, N, O, d, q, base.I32_wrap_i64(f))
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if C != 10 {
		D = C
		goto i
	}
	r = f + q
	F = o - r
	if v(F) < v(f) {
		goto j
	}
	G = f
k:
	if v(r) < v(o) {
		q = r
		f = G
		goto h
	}
g:
	D = 10
i:
	if d == 0 {
		goto l
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d+-4)), 0, 4)))
	Fn9058(m, d-Q)
	a = m.M
l:
	m.G0 = c + 48
	return D
d:
	Fn58989(m, 1083524, 512239, 6470)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	n = l3
	goto f
a:
	return 0
j:
	G = F
	goto k
}
func Fn53530(m *base.Module, l0 int32) {
	a := m.M
	var n, b, o, q, c, d, r, s, t, e, w, x, y, z, A, C i
	var D, f, E, g, F, G, h, H, K, L, N, k, O, P i
	var l, Q, R j
	n = m.G0
	b = n - 32
	m.G0 = b
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = 1065353216
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = l
	Fn53197(m, b+4, 18405948)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if c < 0 {
		goto b
	}
	d = c
c:
	if d == 0 {
		k = c
		goto d
	}
	*I(p.Add(a, u(b))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 11151152
	*I(p.Add(a, v(u(b))+24)) = 23059
	*I(p.Add(a, v(u(b))+16)) = b
	Fn57608(m, b+4, 0, b+16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto e
	}
	G = *I(p.Add(a, v(u(b))+28))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	if h == 0 {
		goto f
	}
	H = *I(p.Add(a, v(u(b))+16))
	m.T0[h].(func(*base.Module, i))(m, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto g
	}
f:
	N = i(*B(p.Add(a, v(u(b))+15)))
	k = N
d:
	if -1 < base.I32_extend8_s(k) {
		goto h
	}
	O = *I(p.Add(a, v(u(b))+4))
	P = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, O, P&2147483647)
	a = m.M
h:
	m.G0 = b + 32
	return
a:
	D = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	f = 0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn15409(m, l0, E)
	a = m.M
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = f
	if g == f {
		goto i
	}
	F = *I(p.Add(a, v(u(l0))+4))
	Fn9018(m, g, F<<2)
	a = m.M
i:
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(R)
		m.ExcPending = 1
	}
j:
	return
b:
	d = q
	goto c
e:
	s = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if e == 0 {
		goto k
	}
	w = *I(p.Add(a, v(u(b))+16))
	m.T0[e].(func(*base.Module, i))(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto l
	}
k:
	z = i(*S(p.Add(a, v(u(b))+15)))
	if 0 <= z {
		goto m
	}
	A = *I(p.Add(a, v(u(b))+4))
	C = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, A, C&2147483647)
	a = m.M
m:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
	goto a
l:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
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
	L = m.ExcPending
	if L != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn53668(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, D, b, E, l, n, o, q, e, r, F, f, g, s, c, t i
	var G, w, H, K, L, x, y, N, z, O, P, Q, R, S, A, B i
	var T, C i
	var V j
	_ = Q
	h = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	E = *I(p.Add(a, base.MemoryEA(m, 0, 18514296, 4)))
	if E == h {
		C = h
		goto c
	}
	l = l0 << 10
	n = base.I32_div_u_s(l, i(100))
	o = 1024
	if u(n) < u(o) {
		goto d
	}
	q = o
e:
	if u(l) < 5100 {
		goto f
	}
	e = q
g:
	r = 0
	F = *I(p.Add(a, k[34]))
	f = r
	g = F
	s = r
h:
	c = g + f
	if l1 == 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 2352
	*I(p.Add(a, v(u(b))+8)) = 504031
	V = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = V
	t = c + 32
	Fn52839(m, t, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	w = c + 220
	H = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if e == H {
		goto b
	}
	*I(p.Add(a, u(w))) = e
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c+9016, i(0), 4)))))
	if u(K) < 512 {
		goto b
	}
	Fn53653(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	x = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, t, i(0), 4))), u(x))
	y = c + 60
	N = base.AtomicLoad32_8u(m, y, x)
	if N != 1 {
		goto j
	}
	z = 0
	base.AtomicStore32_8(m, y, z, z)
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 4)))
	Fn57688(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = 0
	R = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[35])) = R + 1
j:
	S = *I(p.Add(a, k[34]))
	A = S
k:
	B = s + 1
	T = *I(p.Add(a, k[36]))
	if u(B) < u(T) {
		f = f + 9120
		g = A
		s = B
		goto h
	}
	C = base.I32_trunc_sat_f64_u(base.F64_add(base.F64_mul(base.F64_convert_i32_u(e*100), d(0.0009765625)), d(0.5)))
c:
	m.G0 = b + 16
	return C
d:
	q = n
	goto e
f:
	e = 51
	goto g
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+220)), 0, 4))) = e
	A = g
	goto k
a:
	return 0
}
func Fn53717(m *base.Module, l0 int32) int32 {
	a := m.M
	var G, d, f, H, o, q, r, g, s, t, w, c, x, e, h, K i
	var k, y, z, A, C, l, D, n, E, F, L, N i
	var O j
	G = m.G0
	d = G - 16
	m.G0 = d
	f = Fn9055(m, 16512)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = f + 1
	*I(p.Add(a, v(u(d))+8)) = 16511
	o = 16448
	q = d + 12
	r = d + 8
	g = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if u(g) < u(o) {
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	t = (s + 63) & -64
	w = t - s
	if u(g-o) < u(w) {
		goto c
	}
	*I(p.Add(a, u(q))) = t
	*I(p.Add(a, u(r))) = g - w
c:
	c = *I(p.Add(a, v(u(d))+12))
	if c == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+-8)), 0, 4))) = 16448
	*I(p.Add(a, base.MemoryEA(m, v(u(c+-4)), 0, 4))) = c - f
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = x << 4
	h = Fn9055(m, e+16)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = e
	if e == 0 {
		goto d
	}
	k = 0
e:
	y = h + k
	*J(p.Add(a, base.MemoryEA(m, v(u(y+24)), 0, 8))) = 9223372036854775807
	z = 16
	*J(p.Add(a, base.MemoryEA(m, v(u(y+z)), 0, 8))) = -1
	A = k + z
	if u(A) < u(e) {
		k = A
		goto e
	}
d:
	C = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = C
	*B(p.Add(a, v(u(c))+8)) = b(C)
	*I(p.Add(a, v(u(c))+4)) = x
	*I(p.Add(a, u(c))) = h + 16
	l = 64
f:
	*J(p.Add(a, base.MemoryEA(m, v(u(c+l)), 0, 8))) = 0
	D = l + 64
	if D != 16448 {
		l = D
		goto f
	}
	n = 64
g:
	O = 0
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, c+n, i(0), 8))), v(O))
	E = n + 64
	if E != 16448 {
		n = E
		goto g
	}
	m.G0 = d + 16
	return c
b:
	F = Fn9036(m, 4)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = 9706628
	Fn9040(m, F, 9706744, 3542)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn53951(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var ag, ah, F, e, ai, o, G, aj, q, ak, al, g, am, an, r, ao i
	var s, ap, t, w, aq, J, x, ar, K, L, y, z, N, as, O, P i
	var c, Q, R, at, au, av, aw, S, ax, T, U, V, ay, W, az, d i
	var h, X, b, j, Y, k, l, Z, aa, ab, A, n, aA, C, D, ac i
	var aB, f, E, ad, ae, af i
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 40, 4)))
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 47, 1))))
	if ah&4 != 0 {
		goto l
	}
	F = 10
m:
	if u(i(u(ag)>>(uint(F)%32))&1023) < u(l3) {
		goto a
	}
	if l3 != 0 {
		goto n
	}
	return 1
a:
	return 0
l:
	F = 20
	goto m
n:
	e = 0
o:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 60, 4)))
	o = e * 12
	G = ai + o
	aj = i(*H(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 2))))
	if aj&4095 != 0 {
		goto a
	}
	q = *I(p.Add(a, u(G)))
	ak = i(*H(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 2))))
	if l7 == 0 {
		goto p
	}
	al = i(*B(p.Add(a, v(u(q))+5)))
	if al&1 != 0 {
		goto a
	}
p:
	g = ak & 1023
	if l1 == 0 {
		goto q
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l1+g<<2)), 0, 4)))
	c = am
c:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l2+e<<2)), 0, 4)))
	if Q == 0 {
		T = c
		goto f
	}
	if c == 0 {
		goto a
	}
	R = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 112, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 32, 4)))
	av = m.T0[au].(func(*base.Module, i, i, i) i)(m, R, Q, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto r
	}
	V = av
s:
	if V != 0 {
		goto a
	}
	if l5 == 0 {
		goto t
	}
	ay = *I(p.Add(a, v(u(l4))+60))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(ay+o)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 60, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(az+o)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 4)))
	b = X & 255
	if u(b) < 6 {
		goto g
	}
	if u(b+-12) < 2 {
		goto g
	}
	l = b + -3
d:
	if u(l) < 2 {
		goto e
	}
	Z = i(u(h&1024) >> 10)
u:
	if b != 5 {
		goto v
	}
	if Z != 0 {
		goto e
	}
v:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	C = aa & 255
	D = aa
h:
	ac = 0
	if b != C {
		f = ac
		goto b
	}
	if b != 6 {
		goto i
	}
	aB = *I(p.Add(a, v(u(d))+4))
	if (aB^h)&512 != 0 {
		f = ac
		goto b
	}
	f = base.B2i32((D^X)&16776960 == 0)
b:
	E = f
j:
	if E == 0 {
		goto a
	}
t:
	ad = 1
	ae = e + ad
	if ae != l3 {
		e = ae
		goto o
	}
	af = ad
w:
	return af
f:
	if T != 0 {
		goto x
	}
	U = 0
y:
	V = U
	goto s
z:
	S = 0
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l2+e<<2)), 0, 4)))
	if ax != 0 {
		af = S
		goto w
	}
	T = S
	goto f
q:
	an = i(*B(p.Add(a, v(u(q))+5)))
	if an&32 == 0 {
		goto A
	}
	r = 0
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	s = i(u(ao)>>20) & 1023
	if s == r {
		x = r
		goto k
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	t = 0
	w = ap + 12
B:
	aq = i(*H(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 2))))
	if g == aq&1023 {
		x = t
		goto k
	}
	J = t + 1
	if s != J {
		t = J
		w = w + 40
		goto B
	}
	L = 0
C:
	c = L
	goto c
A:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	if y == 0 {
		goto z
	}
	if g == 0 {
		c = y
		goto c
	}
	z = y
	N = g
D:
	as = Fn9478(m, z)
	a = m.M
	O = z + as + 1
	P = N + -1
	if P != 0 {
		z = O
		N = P
		goto D
	}
	c = O
	goto c
k:
	if x == s {
		K = r
		goto E
	}
	ar = Fn53893(m, l0, x)
	a = m.M
	K = ar
E:
	L = K
	goto C
r:
	return 0
x:
	U = -1
	goto y
i:
	E = 1
	goto j
e:
	ab = 1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	n = A & 255
	if u(n+-3) < 2 {
		f = ab
		goto b
	}
	if n != 5 {
		C = n
		D = A
		goto h
	}
	aA = *I(p.Add(a, v(u(d))+4))
	if aA&1024 != 0 {
		f = ab
		goto b
	}
	C = n
	D = A
	goto h
g:
	j = b + -3
	if u(j) < 2 {
		goto e
	}
	if b != 5 {
		goto F
	}
	if h&1024 != 0 {
		Z = 1
		goto u
	}
F:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 1))))
	if u(k) < 6 {
		goto G
	}
	if 1 < u(k+-12) {
		l = j
		goto d
	}
G:
	if u(k+-3) < 2 {
		l = j
		goto d
	}
	if k != 5 {
		goto H
	}
	if Y&1024 != 0 {
		l = j
		goto d
	}
H:
	if l6 == 0 {
		goto i
	}
	E = base.B2i32((Y^h)&2147418112 == 0)
	goto j
}
func Fn54848(m *base.Module) {
	a := m.M
	var l, b, g, n, o, q, r, c, s, t, d, w, x i
	var y, e, f j
	_, _, _, _ = n, q, s, w
	l = m.G0
	b = l - 112
	m.G0 = b
	base.MemoryCopy(m, b+8, i(11156776), i(96))
	g = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = g
	*I(p.Add(a, v(u(b))+104)) = b + g
	y = *J(p.Add(a, v(u(b))+104))
	*J(p.Add(a, u(b))) = y
	n = Fn52780(m, 18408232, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn9255(m, 23273, 0, 1024)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = 0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 18408260, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, 0, 18408268, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, 0, 18408280, 8))) = e
	*I(p.Add(a, k[37])) = -1
	*J(p.Add(a, base.MemoryEA(m, 0, 18408288, 8))) = e
	*I(p.Add(a, k[38])) = 11156880
	*I(p.Add(a, base.MemoryEA(m, 0, 18408300, 4))) = c
	*H(p.Add(a, k[39])) = h(c)
	*I(p.Add(a, base.MemoryEA(m, 0, 18408303, 4))) = c
	s = Fn9255(m, 23274, c, 1024)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = 0
	f = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 18408324, 8))) = f
	*J(p.Add(a, k[40])) = f
	*J(p.Add(a, base.MemoryEA(m, 0, 18408336, 8))) = f
	*I(p.Add(a, k[41])) = -1
	*J(p.Add(a, base.MemoryEA(m, 0, 18408344, 8))) = f
	*I(p.Add(a, k[42])) = 11156880
	*I(p.Add(a, base.MemoryEA(m, 0, 18408356, 4))) = d
	*H(p.Add(a, k[43])) = h(d)
	*I(p.Add(a, base.MemoryEA(m, 0, 18408359, 4))) = d
	w = Fn9255(m, 23275, d, 1024)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		m.G0 = b + 112
		return
	}
a:
	return
}
func Fn56287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ai, B, C, aj, ak, D, al, am, h, an, ao, ap, E, aq, ar, j i
	var as, at, k, au, F, av, l, aw, G, ax, b, ay, c, H, J, K i
	var n, L, az, aA, N, O, aB, aC, P, aD, aE, o, aF, aG, aH, Q i
	var aI, aJ, q, aK, aL, r, aM, R, aN, s, aO, T, aP, d, aQ, e i
	var U, V, W, t, X, aR, aS, Y, Z, aT, aU, aa, aV, aW, w, aX i
	var aY, aZ, ab, a0, a1, x, a2, a3, y, a4, ac, a5, z, a6, ad, a7 i
	var f, a8, g, ae, af, ag, A, ah, a9, ba i
	_, _, _, _, _, _ = au, aw, aM, aO, a4, a6
	Fn56289(m, l0, l1, l2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj+-48)), 0, 4)))
	D = C + ak
	al = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 20, 4)))
	h = m.T0[am].(func(*base.Module, i) i)(m, D)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao+-48)), 0, 4)))
	E = B + ap
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 20, 4)))
	j = m.T0[ar].(func(*base.Module, i) i)(m, E)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	au = base.B2i32(k < 0)
	if k < 0 {
		goto f
	}
	F = h
g:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 11, 1))))
	aw = base.B2i32(l < 0)
	if l < 0 {
		goto h
	}
	G = j
i:
	ax = *I(p.Add(a, v(u(j))+4))
	if l < 0 {
		goto j
	}
	b = l
k:
	ay = *I(p.Add(a, v(u(h))+4))
	if k < 0 {
		goto l
	}
	c = k
m:
	if u(b) < u(c) {
		goto n
	}
	H = c
o:
	J = Fn9463(m, F, G, H)
	a = m.M
	if J != 0 {
		n = J
		goto c
	}
	if c == b {
		n = 0
		goto c
	}
	if u(c) < u(b) {
		goto p
	}
	K = 1
q:
	n = K
c:
	L = 0
	if -1 < base.I32_extend8_s(base.B2i32(L < n)-base.B2i32(n < L)) {
		goto b
	}
	az = *I(p.Add(a, u(l2)))
	aA = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l2))) = aA
	*I(p.Add(a, u(l3))) = az
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	O = *I(p.Add(a, u(l2)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB+-48)), 0, 4)))
	P = O + aC
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 20, 4)))
	o = m.T0[aE].(func(*base.Module, i) i)(m, P)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG+-48)), 0, 4)))
	Q = N + aH
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 20, 4)))
	q = m.T0[aJ].(func(*base.Module, i) i)(m, Q)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	aM = base.B2i32(r < 0)
	if r < 0 {
		goto r
	}
	R = o
s:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	aO = base.B2i32(s < 0)
	if s < 0 {
		goto t
	}
	T = q
u:
	aP = *I(p.Add(a, v(u(q))+4))
	if s < 0 {
		goto v
	}
	d = s
w:
	aQ = *I(p.Add(a, v(u(o))+4))
	if r < 0 {
		goto x
	}
	e = r
y:
	if u(d) < u(e) {
		goto z
	}
	U = e
A:
	V = Fn9463(m, R, T, U)
	a = m.M
	if V != 0 {
		t = V
		goto d
	}
	if e == d {
		t = 0
		goto d
	}
	if u(e) < u(d) {
		goto B
	}
	W = 1
C:
	t = W
d:
	X = 0
	if -1 < base.I32_extend8_s(base.B2i32(X < t)-base.B2i32(t < X)) {
		goto b
	}
	aR = *I(p.Add(a, u(l1)))
	aS = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = aS
	*I(p.Add(a, u(l2))) = aR
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Z = *I(p.Add(a, u(l1)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT+-48)), 0, 4)))
	aa = Z + aU
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 20, 4)))
	w = m.T0[aW].(func(*base.Module, i) i)(m, aa)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY+-48)), 0, 4)))
	ab = Y + aZ
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 20, 4)))
	x = m.T0[a1].(func(*base.Module, i) i)(m, ab)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	a4 = base.B2i32(y < 0)
	if y < 0 {
		goto D
	}
	ac = w
E:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	a6 = base.B2i32(z < 0)
	if z < 0 {
		goto F
	}
	ad = x
G:
	a7 = *I(p.Add(a, v(u(x))+4))
	if z < 0 {
		goto H
	}
	f = z
I:
	a8 = *I(p.Add(a, v(u(w))+4))
	if y < 0 {
		goto J
	}
	g = y
K:
	if u(f) < u(g) {
		goto L
	}
	ae = g
M:
	af = Fn9463(m, ac, ad, ae)
	a = m.M
	if af != 0 {
		A = af
		goto e
	}
	if g == f {
		A = 0
		goto e
	}
	if u(g) < u(f) {
		goto N
	}
	ag = 1
O:
	A = ag
e:
	ah = 0
	if -1 < base.I32_extend8_s(base.B2i32(ah < A)-base.B2i32(A < ah)) {
		goto b
	}
	a9 = *I(p.Add(a, u(l0)))
	ba = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = ba
	*I(p.Add(a, u(l1))) = a9
b:
	return
a:
	return
f:
	F = at
	goto g
h:
	G = av
	goto i
j:
	b = ax
	goto k
l:
	c = ay
	goto m
n:
	H = b
	goto o
p:
	K = -1
	goto q
r:
	R = aL
	goto s
t:
	T = aN
	goto u
v:
	d = aP
	goto w
x:
	e = aQ
	goto y
z:
	U = d
	goto A
B:
	W = -1
	goto C
D:
	ac = a3
	goto E
F:
	ad = a5
	goto G
H:
	f = a7
	goto I
J:
	g = a8
	goto K
L:
	ae = f
	goto M
N:
	ag = -1
	goto O
}
func Fn56602(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, b, D, E, c, j, d, k, l, F, e, n, o, f, G, q i
	var g, H, J, r, K, L, s, N, t, w, O, P, x, h, y, Q i
	var R, T, U, z, A i
	C = m.G0
	b = C - 16
	m.G0 = b
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	c = E & 63
	j = D&-256 | c
	*I(p.Add(a, v(u(l0))+4)) = j
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
	*I(p.Add(a, u(l0))) = d
	k = i(*S(p.Add(a, u(l1))))
	if -1 < k {
		e = d
		n = k
		goto c
	}
	l = d | 1024
	*I(p.Add(a, u(l0))) = l
	F = i(*B(p.Add(a, u(l1))))
	e = l
	n = F
c:
	if n&64 == 0 {
		f = e
		goto d
	}
	o = e | 16384
	*I(p.Add(a, u(l0))) = o
	f = o
d:
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))))
	if -1 < G {
		g = f
		goto e
	}
	q = f | 256
	*I(p.Add(a, u(l0))) = q
	g = q
e:
	H = i(*B(p.Add(a, v(u(l1))+2)))
	J = i(*B(p.Add(a, v(u(l1))+3)))
	r = H<<16 | j&-16777153 | J<<8
	*I(p.Add(a, v(u(l0))+4)) = r
	if u(c) < 6 {
		goto f
	}
	if 1 < u(c+-12) {
		x = g
		h = r
		goto g
	}
f:
	K = i(*B(p.Add(a, v(u(l1))+4)))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 5, 1))))
	s = K<<8&32512 | L
	N = *I(p.Add(a, base.MemoryEA(m, 0, 18407348, 4)))
	if s != 0 {
		goto h
	}
	t = N
i:
	w = Fn54297(m, g, t)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = w
	P = *I(p.Add(a, v(u(l0))+4))
	x = w
	h = P
g:
	y = h & 255
	if u(y) < 6 {
		goto b
	}
	if u(y+-12) <= 1 {
		goto b
	}
	z = 0
	A = h
j:
	*I(p.Add(a, v(u(l0))+4)) = A&-520093697 | z
	m.G0 = b + 16
	return
h:
	t = s
	goto i
a:
	return
b:
	Fn52803(m, i(u(x)>>16), b+12, b+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	U = *I(p.Add(a, v(u(l0))+4))
	z = (R*5 + T) << 24 & 520093696
	A = U
	goto j
}
func Fn56898(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, c, G, K, o, f, L, N, O, P, q, b, r, Q, R, S i
	var T, U, V, W, X, Y, Z, aa, ab, h i
	var k, l, s, e, d, t, g, w, x, y, z, A, B, C, n, ac j
	var D, E j
	F = m.G0
	c = F - 48
	m.G0 = c
	if l0&8192 == 0 {
		goto e
	}
	G = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	f = G + 98392
b:
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn52871(m, c+24, L+16, c+47)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	s = 0
	e = 4294967295
	d = 32
	t = j(v(k) >> (uint(d) % 64))
	g = k&e*1048577 + t ^ 1653893711
	w = j(v(g) >> (uint(d) % 64))
	x = j(v(l) >> (uint(d) % 64))
	y = g & e
	z = l & e
	A = y * z
	B = j(v(A)>>(uint(d)%64)) + y*x
	C = B&e + w*z
	*J(p.Add(a, v(u(c))+8)) = s*l + s*g + w*x + j(v(B)>>(uint(d)%64)) + j(v(C)>>(uint(d)%64))
	*J(p.Add(a, u(c))) = C<<(uint(d)%64) | A&e
	O = *I(p.Add(a, u(f)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 40, 4)))
	n = *J(p.Add(a, v(u(c))+24))
	ac = *J(p.Add(a, v(u(c))+8))
	D = g - n*ac
	if v(D) < v(n) {
		goto f
	}
	E = n
g:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(P+base.I32_wrap_i64(D-E)<<2)), 0, 4)))
	if q == 0 {
		goto h
	}
	b = q
i:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if Q != base.I32_wrap_i64(k) {
		goto a
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if R != base.I32_wrap_i64(t) {
		goto a
	}
	S = *I(p.Add(a, u(b)))
	if S != l3 {
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	if T != l0 {
		goto a
	}
	if l0&16384 != 0 {
		h = b
		goto d
	}
	U = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 2))))
	V = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 2))))
	if U != V {
		goto a
	}
	W = *I(p.Add(a, v(u(b))+12))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 56, 4)))
	Y = *I(p.Add(a, v(u(b))+60))
	Z = *I(p.Add(a, u(l2)))
	aa = Fn35212(m, X, Y, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	if aa != 0 {
		h = b
		goto d
	}
a:
	if r != 0 {
		b = r
		goto i
	}
h:
	h = 0
d:
	m.G0 = c + 48
	return h
e:
	K = 0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	if l0&16384 != K {
		f = o + 98408
		goto b
	}
	f = o + 98376
	goto b
c:
	return 0
f:
	E = 0
	goto g
}
func Fn57344(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, f, g, c, h, l, n, o, q, r, s, t, w, x i
	var y, z, A, C, D, E, F, G, H i
	var K, L j
	_, _ = t, D
	d = m.G0
	b = d - 32
	m.G0 = b
	e = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if e == 1 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 1520
	*I(p.Add(a, v(u(b))+24)) = 513418
	K = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+8)) = K
	Fn52839(m, l0+1224, b+8)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+20)) = 1521
	*I(p.Add(a, v(u(b))+16)) = 513418
	L = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, u(b))) = L
	Fn52839(m, l0+1600, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2624, 4)))
	if c&1 == 0 {
		goto c
	}
	h = Fn57256(m, l0, c&-3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if h != 10 {
		goto d
	}
	n = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(1600), 4))), u(n))
	o = base.AtomicLoad32_8u(m, l0, i(1628))
	if o != 1 {
		goto e
	}
	q = 0
	base.AtomicStore32_8(m, l0, i(1628), q)
	r = *I(p.Add(a, v(u(l0))+1604))
	Fn57688(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 0
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[35])) = w + 1
e:
	x = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(1224), 4))), u(x))
	y = base.AtomicLoad32_8u(m, l0, i(1252))
	if y != 1 {
		goto f
	}
	z = 0
	base.AtomicStore32_8(m, l0, i(1252), z)
	A = *I(p.Add(a, v(u(l0))+1228))
	Fn57688(m, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = 0
	E = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[35])) = E + 1
f:
	m.G0 = b + 32
	return
d:
	Fn58989(m, 795263, 513418, 1527)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 1450941, 513418, 1549)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn58989(m, 427958, 513418, 1518)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn57345(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, f, g, c, h, l, n, o, q, r, s, t, w, x i
	var y, z, A, C, D, E, F, G, H i
	var K, L j
	_, _ = t, D
	d = m.G0
	b = d - 32
	m.G0 = b
	e = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if e == 1 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 1520
	*I(p.Add(a, v(u(b))+24)) = 513418
	K = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+8)) = K
	Fn52839(m, l0+1224, b+8)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+20)) = 1521
	*I(p.Add(a, v(u(b))+16)) = 513418
	L = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, u(b))) = L
	Fn52839(m, l0+1600, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2624, 4)))
	if c&4 == 0 {
		goto c
	}
	h = Fn57256(m, l0, c&-5)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if h != 10 {
		goto d
	}
	n = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(1600), 4))), u(n))
	o = base.AtomicLoad32_8u(m, l0, i(1628))
	if o != 1 {
		goto e
	}
	q = 0
	base.AtomicStore32_8(m, l0, i(1628), q)
	r = *I(p.Add(a, v(u(l0))+1604))
	Fn57688(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 0
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[35])) = w + 1
e:
	x = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(1224), 4))), u(x))
	y = base.AtomicLoad32_8u(m, l0, i(1252))
	if y != 1 {
		goto f
	}
	z = 0
	base.AtomicStore32_8(m, l0, i(1252), z)
	A = *I(p.Add(a, v(u(l0))+1228))
	Fn57688(m, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = 0
	E = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[35])) = E + 1
f:
	m.G0 = b + 32
	return
d:
	Fn58989(m, 795263, 513418, 1527)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 1416735, 513418, 1557)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn58989(m, 427958, 513418, 1518)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn57728(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, c, b, h, W, X, j, q, r, s, t, w, k, x, Y, y i
	var z, A, C, d, l, Z, aa, D, ab, E, F, ac, e, G, J, K i
	var L, n, ad, N, O, P, Q, f, o, ae, af, R, ag, T, U, V i
	g = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	b = g - c
	h = b & l0
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 42, 1))))
	if W < g {
		ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+-5)), 0, 1))))
		if ac&15 != 0 {
			N = l0
			O = 0
		} else {
			e = l0
			G = 0
			for {
				J = G + -1
				K = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+-2)), 0, 2))))
				L = 8
				n = e&b + (c+-1)&(e+(K<<(uint(L)%32)|i(u(K)>>(uint(L)%32)))&65535)
				ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+-5)), 0, 1))))
				if ad&15 == 0 {
					e = n
					G = J
					continue
				}
				break
				break
			}
			N = n
			O = J
		}
		P = c + h + -10
		Q = O
		f = P
		o = P
		for {
			ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
			af = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+1)), 0, 1))))
			R = o&b + ae<<8 + af
			ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(R+-5)), 0, 1))))
			T = Q + ag&15
			U = -2
			if N != R {
				Q = T
				f = f + U
				o = o + U
				continue
			}
			break
			break
		}
		V = T
	} else {
		X = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+-6)), 0, 1))))
		if X&15 != 0 {
			y = l0
			z = g
		} else {
			j = l0
			q = 0
			for {
				r = i(*H(p.Add(a, base.MemoryEA(m, v(u(j+-2)), 0, 2))))
				s = 8
				t = (r<<(uint(s)%32) | i(u(r)>>(uint(s)%32))) & 65535
				w = j&b + t
				if t != 0 {
					k = w
				} else {
					k = 0
				}
				x = q + -1
				Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+-6)), 0, 1))))
				if Y&15 == 0 {
					j = k
					q = x
					continue
				}
				break
				break
			}
			y = k
			z = x
		}
		A = c + h + -10
		C = z
		d = A
		l = A
		for {
			Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
			aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+1)), 0, 1))))
			D = l&b + Z<<8 + aa
			ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(D+-6)), 0, 1))))
			E = C + ab&15
			F = -2
			if y != D {
				C = E
				d = d + F
				l = l + F
				continue
			}
			break
			break
		}
		V = E
	}
	return V + -1
}
func Fn58453(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, q, g, h, b, K, j, L, r, N, s, c, O, P, t, k i
	var Q, w, l, n, x, y, z, A, C, D, d, E, F, R, T, U i
	var V, e, f, G, J, W, X, Y, Z i
	o = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 2))))
	if o != 0 {
		goto c
	}
	J = 0
d:
	return J & 1
e:
	Fn58989(m, 1466733, 516888, 2531)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn58989(m, 1467801, 516888, 2527)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn58989(m, 909253, 516888, 2524)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn58989(m, 869532, 516888, 2523)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	q = 0
	g = o
	h = q
	b = q
i:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	j = K + b*20
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 1))))
	if L != 1 {
		e = g
		f = h
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	if r == 0 {
		goto j
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 4)))
	s = r
	c = N
k:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+41)), 0, 1))))
	if O&32 != 0 {
		goto l
	}
	P = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
	if P == b {
		e = g
		f = h
		goto b
	}
l:
	t = s + -1
	if t != 0 {
		s = t
		c = c + 96
		goto k
	}
j:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	if k == -1 {
		goto h
	}
	if u(k) <= 19 {
		goto g
	}
	Q = *I(p.Add(a, u(j)))
	w = Q + k
	l = 11179840
	n = w + -20
	x = 20
m:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if y != z {
		goto n
	}
	A = 1
	C = x + -1
	if C != 0 {
		l = l + A
		n = n + A
		x = C
		goto m
	}
	D = 0
o:
	if D == 0 {
		goto f
	}
	d = w + -8
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if l0 == 0 {
		goto p
	}
	if E <= -1 {
		goto e
	}
p:
	F = 1
	Fn57541(m, d, E&127, F, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	T = i(*B(p.Add(a, u(d))))
	Fn57541(m, d, T|64, 1, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = i(*H(p.Add(a, v(u(l1))+2)))
	e = V
	f = F
b:
	G = b + 1
	if u(G) < u(e&65535) {
		g = e
		h = f
		b = G
		goto i
	}
	J = f
	goto d
n:
	D = y - z
	goto o
a:
	return 0
}
func Fn58594(m *base.Module) {
	a := m.M
	var D, E, e, F, b, o, G, q, r, f, g, s, h, t, H, K i
	var l, L, w, N, O, P, c, d, Q, x, R, S, T, U, V i
	var y, z, A, B, W, n, C j
	_ = N
	D = 0
	E = *I(p.Add(a, base.MemoryEA(m, 0, 18515156, 4)))
	if E == D {
		goto c
	}
	e = 0
d:
	F = *I(p.Add(a, base.MemoryEA(m, 0, 18515160, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(F+e<<2)), 0, 4)))
	o = b + 12
	Fn53125(m, o)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	y = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8)))
	if base.B2i32(y&1 == 0) == 0 {
		goto e
	}
	z = y | 1
	*J(p.Add(a, v(u(b))+72)) = z
	q = *I(p.Add(a, u(b)))
	if q == 0 {
		n = z
		goto f
	}
	r = 0
	f = q
	g = r
	s = -1
	h = r
g:
	t = s + 1
	H = *I(p.Add(a, v(u(b))+4))
	if u(H) <= u(t) {
		goto h
	}
	K = *I(p.Add(a, v(u(b))+8))
	l = K + g
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if L == 0 {
		c = f
		d = h
		goto b
	}
	w = h + 1
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l+40)), 0, 8)))
	B = *J(p.Add(a, v(u(b))+72))
	if A == B+1 {
		c = f
		d = w
		goto b
	}
	if A == B {
		goto i
	}
	N = Fn58595(m, b, l, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, u(b)))
	c = P
	d = w
b:
	if u(d) < u(c) {
		f = c
		g = g + 48
		s = t
		h = d
		goto g
	}
	W = *J(p.Add(a, v(u(b))+72))
	n = W
f:
	C = 1
	*J(p.Add(a, v(u(b))+72)) = n + C
	if n&C == 0 {
		goto j
	}
	Fn53127(m, o)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	x = e + 1
	R = *I(p.Add(a, k[44]))
	if u(x) < u(R) {
		e = x
		goto d
	}
c:
	return
j:
	Fn58989(m, 1087206, 507439, 301)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn58989(m, 297322, 507439, 296)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn58989(m, 134276, 507439, 148)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn58989(m, 1087206, 507439, 286)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn59162(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int32) int32 {
	a := m.M
	var k, e, f, l, n i
	var d, c, g j
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if 0 < k {
		goto a
	}
	if l2 < l1 {
		goto b
	}
	if -1 < l2|l1 {
		goto c
	}
b:
	*I(p.Add(a, u(l4))) = 1
c:
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	if d < l1 {
		goto d
	}
	if l2 <= d {
		goto e
	}
d:
	*I(p.Add(a, u(l4))) = 1
e:
	if l3 != -1 {
		goto f
	}
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8))) = c
	*J(p.Add(a, v(u(l0))+80)) = d
	*J(p.Add(a, v(u(l0))+72)) = c
	*J(p.Add(a, v(u(l0))+64)) = d
	*J(p.Add(a, v(u(l0))+56)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8))) = c
	*J(p.Add(a, v(u(l0))+128)) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 8))) = 42949672960000
	e = 0
	*H(p.Add(a, v(u(l0))+144)) = h(e)
	*B(p.Add(a, v(u(l0))+106)) = b(e)
	*J(p.Add(a, v(u(l0))+96)) = l2
	*J(p.Add(a, v(u(l0))+88)) = l1
	*J(p.Add(a, v(u(l0))+48)) = l2
	*J(p.Add(a, v(u(l0))+40)) = l1
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+120)), 0, 8))) = c
g:
	l = i(*B(p.Add(a, v(u(l0))+104)))
	if l != 0 {
		goto h
	}
	*J(p.Add(a, v(u(l0))+80)) = l2
	*J(p.Add(a, v(u(l0))+72)) = l1
h:
	n = i(*B(p.Add(a, v(u(l0))+105)))
	if n == 0 {
		goto a
	}
	*J(p.Add(a, v(u(l0))+64)) = l2
	*J(p.Add(a, v(u(l0))+56)) = l1
a:
	return l0
f:
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8))) = g
	*J(p.Add(a, v(u(l0))+128)) = -1
	*J(p.Add(a, v(u(l0))+112)) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 8))) = 42949672960000
	f = 0
	*H(p.Add(a, v(u(l0))+144)) = h(f)
	*B(p.Add(a, v(u(l0))+106)) = b(f)
	*J(p.Add(a, v(u(l0))+96)) = l2
	*J(p.Add(a, v(u(l0))+88)) = l1
	*J(p.Add(a, v(u(l0))+48)) = l2
	*J(p.Add(a, v(u(l0))+40)) = l1
	if l3 < l1 {
		goto i
	}
	if l3 <= l2 {
		goto j
	}
i:
	*I(p.Add(a, u(l4))) = 8
j:
	*J(p.Add(a, v(u(l0))+120)) = l3
	goto g
}
func Fn59257(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, A, B, r, C, D, E, b, n, F, s, t, G, J i
	var w, K, f, o, d, L, N, O, P, Q, R, S, e, q, T, U i
	var x, V, W, g, h, j, y, z i
	_, _ = P, R
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if l0 != k+1 {
		goto h
	}
	c = *I(p.Add(a, u(l1)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	if A <= l {
		goto c
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	r = i(*H(p.Add(a, base.MemoryEA(m, v(u(B+l<<1)), 0, 2))))
	if 55295 < u(r) {
		goto c
	}
	*I(p.Add(a, v(u(c))+40)) = l + 1
	g = l0
	h = r
b:
	*I(p.Add(a, v(u(l1))+4)) = g
	j = h
d:
	y = 65536
	if u(j) < u(y) {
		goto i
	}
	z = y
j:
	return z & 65535
h:
	b = *I(p.Add(a, u(l1)))
	if l0 != k {
		goto k
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if n < 1 {
		goto e
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	s = i(*H(p.Add(a, base.MemoryEA(m, v(u(F+n<<1+-2)), 0, 2))))
	if 55295 < u(s) {
		goto e
	}
	t = n + -1
	*I(p.Add(a, v(u(b))+40)) = t
	f = t
	o = s
	d = b
l:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	if L <= f {
		goto f
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	O = i(*H(p.Add(a, base.MemoryEA(m, v(u(N+f<<1)), 0, 2))))
	if 55295 < u(O) {
		goto f
	}
	*I(p.Add(a, v(u(d))+40)) = f + 1
	j = o
	goto d
c:
	C = Fn60581(m, c)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		E = *I(p.Add(a, v(u(l1))+4))
		g = E + 1
		h = C
		goto b
	}
a:
	return 0
k:
	R = Fn60580(m, b, l0+(k^-1))
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	e = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	if T <= q {
		goto g
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 4)))
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(U+q<<1)), 0, 2))))
	if 55295 < u(x) {
		goto g
	}
	*I(p.Add(a, v(u(e))+40)) = q + 1
	g = l0
	h = x
	goto b
e:
	G = Fn60582(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	w = *I(p.Add(a, u(l1)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	f = K
	o = G
	d = w
	goto l
f:
	P = Fn60581(m, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	j = o
	goto d
g:
	V = Fn60581(m, e)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	g = l0
	h = V
	goto b
i:
	z = j
	goto j
}
func Fn60050(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, E, b, r, s, F, t, d, e, G, J, K, j, w, L, x i
	var N, O, P, Q, R, c, k, S, l, y, n, o, z, q, T, A i
	var C, D, f, U i
	g = 0
	E = m.G0
	b = E - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = g
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if r != 0 {
		goto f
	}
	D = 16
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = D
	f = g
b:
	if l1 == 0 {
		goto h
	}
	U = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = U
h:
	m.G0 = b + 16
	return f
f:
	s = m.T0[r].(func(*base.Module, i, i, i) i)(m, l0, b+12, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if s == 0 {
		f = g
		goto b
	}
	t = *I(p.Add(a, v(u(b))+12))
	d = t << 1
	e = *I(p.Add(a, u(l0)))
	if e == 0 {
		goto i
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if d+2 <= G {
		l = t
		y = e
		goto c
	}
	J = Fn59309(m, e, d+14)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = J
d:
	*I(p.Add(a, u(l0))) = c
	if c != 0 {
		k = c
		goto e
	}
	D = 7
	goto g
a:
	return 0
c:
	n = y + 4
	if l < 0 {
		f = n
		goto b
	}
	o = n
	z = l + 2
	q = s
j:
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))) = h(T)
	A = 1
	C = z + -1
	if u(A) < u(C) {
		o = o + 2
		z = C
		q = q + A
		goto j
	}
	f = n
	goto b
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = d + 10
	S = *I(p.Add(a, v(u(b))+12))
	l = S
	y = k
	goto c
i:
	j = d + 14
	if j == 0 {
		w = 11206224
		*I(p.Add(a, u(l0))) = w
		k = w
		goto e
	}
	L = 0
	x = *I(p.Add(a, base.MemoryEA(m, 0, 18525556, 4)))
	if x == L {
		goto k
	}
	N = *I(p.Add(a, base.MemoryEA(m, 0, 18525560, 4)))
	O = m.T0[x].(func(*base.Module, i, i) i)(m, N, j)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = O
	goto d
k:
	Q = Fn9055(m, j)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	c = Q
	goto d
}
func Fn60055(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, c, e, f, d, h, x, y, j, z, A, l, b, n, o, q i
	var r, g, B, C, D, E, F, s, G, t, H, J i
	w = m.G0
	c = w - 16
	m.G0 = c
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	f = *I(p.Add(a, v(u(l0))+28))
	d = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, v(u(l0))+24))
	x = *I(p.Add(a, v(u(l0))+32))
	if h <= x {
		goto c
	}
	if 27 < e {
		goto a
	}
	j = e + 1
d:
	Fn60053(m, l0, j, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if 0 < A {
		goto e
	}
	if f < 1 {
		goto f
	}
	l = f + 1
	b = f*12 + d + -12
g:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if n < 0 {
		goto h
	}
	o = 8
	q = b + o
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = r
	*I(p.Add(a, v(u(c))+8)) = r
	g = Fn60056(m, l0, c+o, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	C = *I(p.Add(a, u(q)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4))) = C
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4)))
	*I(p.Add(a, v(u(g))+4)) = D
	E = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(g))) = E
	F = *I(p.Add(a, v(u(l0))+24))
	*I(p.Add(a, v(u(l0))+24)) = F + 1
h:
	s = l + -1
	if 1 < u(s) {
		l = s
		b = b + -12
		goto g
	}
f:
	if d == 11206224 {
		goto a
	}
	G = 0
	t = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if t == G {
		goto i
	}
	H = *I(p.Add(a, k[45]))
	m.T0[t].(func(*base.Module, i, i))(m, H, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	return
c:
	y = *I(p.Add(a, v(u(l0))+36))
	if y <= h {
		goto a
	}
	if e < 1 {
		goto a
	}
	j = e + -1
	goto d
b:
	return
e:
	*I(p.Add(a, v(u(l0))+28)) = f
	*I(p.Add(a, u(l0))) = d
	goto a
i:
	Fn9058(m, d)
	a = m.M
	goto a
}
func Fn60079(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, c, y, z, l, A, g, C, n, D, o, E, f, e, F, q i
	var G, r, H, J, K, L, N, O, P, d, s, h, Q, k, t, R i
	var S, w, T, U, V i
	var W j
	_, _, _ = H, O, U
	x = m.G0
	c = x - 64
	m.G0 = c
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if y < 1 {
		goto e
	}
	z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(z)
	*I(p.Add(a, v(u(l0))+4)) = 40
	*I(p.Add(a, u(l0))) = l0 + 9
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4))) = l
	A = *I(p.Add(a, u(l0)))
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(l)
f:
	m.G0 = c + 64
	return
e:
	g = c + 8
	C = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 1))) = b(C)
	*I(p.Add(a, v(u(g))+4)) = 40
	*I(p.Add(a, u(g))) = c + 17
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = n
	D = *I(p.Add(a, v(u(c))+8))
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))) = b(n)
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	f = o
g:
	if f == o+E {
		goto h
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if u((e+-48)&255) < 10 {
		goto a
	}
	if u((e&-33+-65)&255) < 26 {
		goto a
	}
	*I(p.Add(a, u(l2))) = 1
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(F)
	*I(p.Add(a, v(u(l0))+4)) = 40
	*I(p.Add(a, u(l0))) = l0 + 9
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4))) = q
	G = *I(p.Add(a, u(l0)))
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))) = b(q)
b:
	U = Fn59114(m, c+8)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	goto f
i:
	w = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4))) = w
	T = *I(p.Add(a, u(l0)))
	*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))) = b(w)
	goto b
j:
	d = c + 8
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = s
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = h
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(Q)
	k = c + 17
	if s != k {
		goto k
	}
	t = l0 + 9
	*I(p.Add(a, u(l0))) = t
	if h == 0 {
		goto d
	}
	base.MemoryCopy(m, t, k, h)
l:
	S = *I(p.Add(a, v(u(c))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4))) = S
	*I(p.Add(a, v(u(c))+60)) = 0
	goto b
m:
	N = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	O = Fn59114(m, c+8)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
c:
	return
h:
	K = *I(p.Add(a, v(u(c))+60))
	if K != 0 {
		goto j
	}
	*I(p.Add(a, u(l2))) = 1
	L = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(L)
	*I(p.Add(a, v(u(l0))+4)) = 40
	*I(p.Add(a, u(l0))) = l0 + 9
	goto i
a:
	if u((e+-65)&255) < 26 {
		goto n
	}
	r = e
o:
	H = Fn59302(m, c+8, base.I32_extend8_s(r), l2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto m
	}
	f = f + 1
	goto g
n:
	r = e | 32
	goto o
d:
	goto l
k:
	R = 0
	*B(p.Add(a, v(u(d))+8)) = b(R)
	*I(p.Add(a, v(u(d))+4)) = 40
	*I(p.Add(a, u(d))) = k
	goto d
}
func Fn60112(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, c, d, f, z, q, A, C, D, E, F, g, h, r, l, s i
	var t, G, H, n, K, w, L, N, O, e, P, x, Q i
	var o j
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if y != c {
		goto e
	}
	if c == 8 {
		goto f
	}
	d = c << 1
g:
	if d < 1 {
		goto c
	}
	f = d << 2
	if f != 0 {
		goto h
	}
	h = 11206224
i:
	if c < 1 {
		goto d
	}
	r = *I(p.Add(a, v(u(l0))+8))
	if c < r {
		goto j
	}
	l = r
k:
	if l < d {
		goto l
	}
	s = d
m:
	t = s << 2
	if t == 0 {
		goto d
	}
	G = *I(p.Add(a, v(u(l0))+4))
	base.MemoryCopy(m, h, G, t)
d:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if H == 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+4))
	if n == 11206224 {
		goto a
	}
	K = 0
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if w == K {
		goto n
	}
	L = *I(p.Add(a, k[45]))
	m.T0[w].(func(*base.Module, i, i))(m, L, n)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
a:
	O = 1
	*B(p.Add(a, v(u(l0))+12)) = b(O)
	*I(p.Add(a, v(u(l0))+8)) = d
	*I(p.Add(a, v(u(l0))+4)) = h
e:
	e = Fn60392(m, 24)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if e == 0 {
		goto o
	}
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 8))) = o
o:
	x = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = x + 1
	Q = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(Q+x<<2)), 0, 4))) = e
	return e
c:
	return 0
f:
	d = 32
	goto g
h:
	z = 0
	q = *I(p.Add(a, base.MemoryEA(m, 0, 18525556, 4)))
	if q == z {
		goto p
	}
	A = *I(p.Add(a, base.MemoryEA(m, 0, 18525560, 4)))
	C = m.T0[q].(func(*base.Module, i, i) i)(m, A, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	g = C
q:
	if g == 0 {
		goto c
	}
	h = g
	goto i
p:
	E = Fn9055(m, f)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		g = E
		goto q
	}
b:
	return 0
j:
	l = c
	goto k
l:
	s = l
	goto m
n:
	Fn9058(m, n)
	a = m.M
	goto a
}
func Fn60719(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var b, c, d, e, f, g, h, i, l, n, o, q, r, s, t, w j
	var x, y, z, A, C, D, E, F, G, H, I, K, L, N, O, P j
	var Q, R, S, T, k j
	switch l1 + -1 {
	case 0:
		goto a
	case 1:
		goto b
	case 2:
		goto c
	case 3:
		goto d
	case 4:
		goto e
	case 5:
		goto f
	case 6:
		goto g
	case 7:
		goto h
	default:
		k = 0
	}
i:
	return k
a:
	T = j(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	k = T
	goto i
b:
	R = j(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	S = j(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))))
	return R<<8 | S
c:
	O = j(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))))
	P = j(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 1))))
	Q = j(*B(p.Add(a, u(l0))))
	return O<<8 | P | Q<<16
d:
	I = j(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 1))))
	K = j(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 3, 1))))
	L = j(*B(p.Add(a, v(u(l0))+1)))
	N = j(*B(p.Add(a, u(l0))))
	return I<<8 | K | L<<16 | N<<24
e:
	D = j(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 3, 1))))
	E = j(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	F = j(*B(p.Add(a, v(u(l0))+2)))
	G = j(*B(p.Add(a, v(u(l0))+1)))
	H = j(*B(p.Add(a, u(l0))))
	return D<<8 | E | F<<16 | G<<24 | H<<32
f:
	w = j(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	x = j(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 5, 1))))
	y = j(*B(p.Add(a, v(u(l0))+3)))
	z = j(*B(p.Add(a, v(u(l0))+2)))
	A = j(*B(p.Add(a, v(u(l0))+1)))
	C = j(*B(p.Add(a, u(l0))))
	return w<<8 | x | y<<16 | z<<24 | A<<32 | C<<40
g:
	l = j(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 5, 1))))
	n = j(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6, 1))))
	o = j(*B(p.Add(a, v(u(l0))+4)))
	q = j(*B(p.Add(a, v(u(l0))+3)))
	r = j(*B(p.Add(a, v(u(l0))+2)))
	s = j(*B(p.Add(a, v(u(l0))+1)))
	t = j(*B(p.Add(a, u(l0))))
	return l<<8 | n | o<<16 | q<<24 | r<<32 | s<<40 | t<<48
h:
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	c = 56
	d = 65280
	e = 40
	f = 16711680
	g = 24
	h = 4278190080
	i = 8
	return b<<(uint(c)%64) | b&d<<(uint(e)%64) | (b&f<<(uint(g)%64) | b&h<<(uint(i)%64)) | (j(v(b)>>(uint(i)%64))&h | j(v(b)>>(uint(g)%64))&f | (j(v(b)>>(uint(e)%64))&d | j(v(b)>>(uint(c)%64))))
}
func Fn60776(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, j, k, B, o, b, C, D, q, c, E, F, r, G, H i
	var J, s, l, e, t, w, x, y, f, g, n, z, A i
	d = l0 + 4
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if h != 0 {
		goto b
	}
	b = 0
a:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	D = *I(p.Add(a, v(u(l0))+68))
	q = C*D + b<<9
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = q
	c = Fn52206(m, q, 16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	if c != 0 {
		goto d
	}
	return 1
b:
	j = 0
	k = d
e:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if B != 0 {
		b = j
		goto a
	}
	o = j + 1
	if h != o {
		j = o
		k = k + 12
		goto e
	}
	b = h
	goto a
d:
	if b != 0 {
		goto f
	}
	*I(p.Add(a, v(u(l0))+12)) = c
	*I(p.Add(a, v(u(l0))+64)) = 1
	*I(p.Add(a, u(l0))) = c
g:
	return 0
c:
	return 0
f:
	F = *I(p.Add(a, v(u(l0))+64))
	if b == F {
		goto h
	}
	r = d + b*12
	G = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	s = H
	l = G
	e = c
i:
	t = b * 12
	w = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(d+t)), 0, 4))) = l + w
	*I(p.Add(a, base.MemoryEA(m, v(u(s+(128-l)<<2)), 0, 4))) = e
	x = b + w
	if x != 0 {
		goto j
	}
	A = e
k:
	*I(p.Add(a, v(u(l0))+12)) = A
	goto g
h:
	J = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = J
	*I(p.Add(a, v(u(l0))+64)) = b + 1
	*I(p.Add(a, u(l0))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(d+b*12)), 8, 4))) = c
	s = c
	l = 127
	e = c + 512
	goto i
j:
	y = x
	f = t + l0 + -8
	g = e
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 127
	n = g + 512
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 4))) = g
	z = y + -1
	if z != 0 {
		y = z
		f = f + -12
		g = n
		goto l
	}
	A = n
	goto k
}
func Fn61040(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, c, d, x, y, l, z, A, C, D, n, E, e, o, q, r i
	var f, F, s, h, G, g i
	var t, H, K, L, N, k, O, P j
	w = m.G0
	c = w - 80
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	t = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 8)))
	if t == -1 {
		goto b
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 561, 1))))
	if x != 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = t
	y = 1
	*B(p.Add(a, v(u(l0))+508)) = b(y)
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4))) = l
	z = *I(p.Add(a, v(u(l0))+292))
	H = *J(p.Add(a, v(u(d))+88))
	A = Fn61044(m, c+8, z, H)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	if A&4 != 0 {
		goto d
	}
	D = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(D+496)), 0, 4))) = 127
	g = -1
a:
	m.G0 = c + 80
	return g
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = k
	O = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 224, 8)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 284, 4)))
	r = l1 + base.B2i32(65516 < u(l1))
	if u(r+3) < u(q) {
		goto e
	}
	f = (r + 6) & -4
f:
	if v(k) <= v(O-base.I64_extend_i32_u(f)) {
		goto g
	}
	F = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(F+496)), 0, 4))) = 135
	g = -1
	goto a
d:
	n = *I(p.Add(a, v(u(c))+36))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = n
	E = *I(p.Add(a, u(l0)))
	K = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 88, 8))) = K
	e = *I(p.Add(a, v(u(l0))+4))
	L = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*J(p.Add(a, v(u(e))+8)) = L + -1
	N = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	*J(p.Add(a, v(u(e))+16)) = N - base.I64_extend_i32_u(n)
	g = l
	goto a
c:
	return 0
g:
	s = 16777212
	if u(f) < u(s) {
		goto h
	}
	h = s
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = h
	P = *J(p.Add(a, v(u(d))+80))
	*J(p.Add(a, v(u(d))+80)) = P + 1
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 300, 4)))
	*I(p.Add(a, v(u(l0))+300)) = G | 256
	*J(p.Add(a, v(u(o))+40)) = k + base.I64_extend_i32_u(h)
	g = 0
	goto a
e:
	f = q
	goto f
h:
	h = f
	goto i
}
func Fn61168(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var Q, k, R, w, T, V, l, W, X, Y, g, x, b, Z, aa, n i
	var ab, ac, o, ad, ae, af, q, ag, r, y, c, ah, ai, s, z i
	var A, C, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw j
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, D, e j
	var aL, f, E, F, G, K, L, N, O, aM, aN, aO, aP, aQ, aR, aS j
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 j
	var a9, ba, bb, bc, d, bd, P, t j
	Q = m.G0
	k = Q - 16
	m.G0 = k
	A = -1
	if l2 == A {
		goto e
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	C = l2
	w = R
f:
	T = Fn61133(m, l0, l1, C, 3, w, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	if T != 0 {
		goto g
	}
	t = -1
	s = -1
d:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 8))) = t
	z = s
h:
	m.G0 = k + 16
	return z
e:
	ai = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(ai+496)), 0, 4))) = 120
	t = A
	s = -1
	goto d
i:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	n = m.T0[aa].(func(*base.Module, i, i, i, i) i)(m, l1, g, k+12, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 308, 4))) = n
	if n != 0 {
		goto j
	}
	z = -1
	goto h
g:
	l = *I(p.Add(a, v(u(l0))+164))
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if -1 < W {
		g = 0
		goto k
	}
	X = *I(p.Add(a, u(l0)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 300, 4)))
	g = Y
k:
	x = l + g + 2
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = x
	b = x - g
	switch g + -1 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto p
	case 5:
		goto q
	case 6:
		goto r
	default:
		D = -1
	}
s:
	e = D
b:
	if e != -1 {
		C = e
		w = l
		goto f
	}
	goto i
c:
	return 0
l:
	aK = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	D = aK << 10
	goto s
m:
	aI = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	aJ = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	e = aI<<18 | aJ<<10
	goto b
n:
	aF = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	aG = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	aH = j(*B(p.Add(a, u(b))))
	e = aF<<18 | aG<<10 | aH<<26
	goto b
o:
	aB = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	aC = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	aD = j(*B(p.Add(a, v(u(b))+1)))
	aE = j(*B(p.Add(a, u(b))))
	e = aB<<18 | aC<<10 | aD<<26 | aE<<34
	goto b
p:
	aw = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	ax = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 1))))
	ay = j(*B(p.Add(a, v(u(b))+2)))
	az = j(*B(p.Add(a, v(u(b))+1)))
	aA = j(*B(p.Add(a, u(b))))
	e = aw<<18 | ax<<10 | ay<<26 | az<<34 | aA<<42
	goto b
q:
	aq = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 1))))
	ar = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 5, 1))))
	as = j(*B(p.Add(a, v(u(b))+3)))
	at = j(*B(p.Add(a, v(u(b))+2)))
	au = j(*B(p.Add(a, v(u(b))+1)))
	av = j(*B(p.Add(a, u(b))))
	e = aq<<18 | ar<<10 | as<<26 | at<<34 | au<<42 | av<<50
	goto b
r:
	aj = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 5, 1))))
	ak = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 6, 1))))
	al = j(*B(p.Add(a, v(u(b))+4)))
	am = j(*B(p.Add(a, v(u(b))+3)))
	an = j(*B(p.Add(a, v(u(b))+2)))
	ao = j(*B(p.Add(a, v(u(b))+1)))
	ap = j(*B(p.Add(a, u(b))))
	e = aj<<18 | ak<<10 | al<<26 | am<<34 | an<<42 | ao<<50 | ap<<58
	goto b
j:
	ac = *I(p.Add(a, v(u(k))+12))
	*I(p.Add(a, v(u(l0))+188)) = ac
	o = *I(p.Add(a, v(u(l0))+164))
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 1, 1))))
	ae = i(*B(p.Add(a, u(o))))
	*I(p.Add(a, v(u(l0))+196)) = g
	af = *I(p.Add(a, v(u(l1))+24))
	*I(p.Add(a, v(u(l0))+200)) = af
	q = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 563, 2))) = h(q)
	aL = *J(p.Add(a, v(u(l0))+256))
	*J(p.Add(a, v(u(l0))+264)) = aL
	*I(p.Add(a, v(u(l0))+192)) = ad + (o + ae<<8&32512) + -1
	ag = *I(p.Add(a, v(u(l0))+168))
	r = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 544, 4)))
	c = ag + n - (q + y)
	switch y + -2 {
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
		d = 0
	}
a:
	ah = i(*B(p.Add(a, v(u(r))+528)))
	if ah&5 != 0 {
		P = d
		goto A
	}
	bd = j(*U(p.Add(a, v(u(r))+272)))
	P = d * bd
A:
	t = P
	s = q
	goto d
t:
	bb = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	bc = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	d = bb<<8 | bc
	goto a
u:
	a8 = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	a9 = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	ba = j(*B(p.Add(a, u(c))))
	d = a8<<8 | a9 | ba<<16
	goto a
v:
	a4 = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	a5 = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
	a6 = j(*B(p.Add(a, v(u(c))+1)))
	a7 = j(*B(p.Add(a, u(c))))
	d = a4<<8 | a5 | a6<<16 | a7<<24
	goto a
w:
	aZ = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
	a0 = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
	a1 = j(*B(p.Add(a, v(u(c))+2)))
	a2 = j(*B(p.Add(a, v(u(c))+1)))
	a3 = j(*B(p.Add(a, u(c))))
	d = aZ<<8 | a0 | a1<<16 | a2<<24 | a3<<32
	goto a
x:
	aT = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
	aU = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 1))))
	aV = j(*B(p.Add(a, v(u(c))+3)))
	aW = j(*B(p.Add(a, v(u(c))+2)))
	aX = j(*B(p.Add(a, v(u(c))+1)))
	aY = j(*B(p.Add(a, u(c))))
	d = aT<<8 | aU | aV<<16 | aW<<24 | aX<<32 | aY<<40
	goto a
y:
	aM = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 1))))
	aN = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 6, 1))))
	aO = j(*B(p.Add(a, v(u(c))+4)))
	aP = j(*B(p.Add(a, v(u(c))+3)))
	aQ = j(*B(p.Add(a, v(u(c))+2)))
	aR = j(*B(p.Add(a, v(u(c))+1)))
	aS = j(*B(p.Add(a, u(c))))
	d = aM<<8 | aN | aO<<16 | aP<<24 | aQ<<32 | aR<<40 | aS<<48
	goto a
z:
	f = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	E = 56
	F = 65280
	G = 40
	K = 16711680
	L = 24
	N = 4278190080
	O = 8
	d = f<<(uint(E)%64) | f&F<<(uint(G)%64) | (f&K<<(uint(L)%64) | f&N<<(uint(O)%64)) | (j(v(f)>>(uint(O)%64))&N | j(v(f)>>(uint(L)%64))&K | (j(v(f)>>(uint(G)%64))&F | j(v(f)>>(uint(E)%64))))
	goto a
}
func Fn61318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var y, z, A, C, q, D, g, e, k, l, n, c, E, F, G, K i
	var L, N, O, P, Q, R, S, T, r, s, t, f, o, U, V, W i
	var X, w, d, Y, Z, aa, ab, ac, ad, ae, af, x i
	var ag j
	y = Fn61316(m, l0, l2, l5)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		A = m.G1
		C = *I(p.Add(a, base.MemoryEA(m, v(u(A+496)), 0, 4)))
		return C
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if q == D {
		goto c
	}
	g = 0
	e = q
	k = g
	l = g
	n = g
d:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	E = *I(p.Add(a, u(l0)))
	if e != E {
		goto e
	}
	F = Fn61144(m, c, 0, l2, l3, l4, l5)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 4)))
	L = *I(p.Add(a, u(c)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 324, 4)))
	O = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 328, 2))))
	P = *I(p.Add(a, v(u(c))+324))
	r = O
	s = P
	t = K + N
	f = F
f:
	o = e + 16
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = o
	if f == 120 {
		goto g
	}
	if f != 0 {
		x = f
		goto b
	}
	Fn60934(m, l0+80, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
g:
	V = *I(p.Add(a, v(u(l0))+8))
	if o != V {
		e = o
		k = r
		l = s
		n = t
		goto d
	}
c:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	if W != 0 {
		goto h
	}
	return 120
a:
	return 0
b:
	return x
e:
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 328, 2))) = h(k)
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 565, 1))))
	R = Q | 1
	*B(p.Add(a, v(u(c))+565)) = b(R)
	S = Fn61144(m, c, 0, l2, n, l, l5)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	r = k
	s = l
	t = n
	f = S
	goto f
h:
	X = *I(p.Add(a, v(u(l0))+80))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	*I(p.Add(a, v(u(l0))+4)) = w
	d = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 565, 1))))
	Z = Y | 2
	*B(p.Add(a, v(u(d))+565)) = b(Z)
	ag = *J(p.Add(a, v(u(d))+224))
	aa = *I(p.Add(a, v(u(d))+204))
	ab = m.T0[aa].(func(*base.Module, i, j, i) i)(m, d, ag, l1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		ad = *I(p.Add(a, v(u(d))+300))
		*I(p.Add(a, v(u(d))+300)) = ad | 2
		return 0
	}
	ae = m.G1
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae+496)), 0, 4)))
	x = af
	goto b
}
func Fn61904(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, n, o, c, g, q, h, j, r, l, s, d, e i
	b = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(18701352), 4))), u(b))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(18701356), 4))), u(b))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(18701360), 4))), u(b))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(18701364), 4))), u(b))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(18701368), 4))), u(b))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(18701372), 4))), u(b))
	*I(p.Add(a, base.MemoryEA(m, 0, 18699088, 4))) = l1
	*I(p.Add(a, k[46])) = l0
	*I(p.Add(a, base.MemoryEA(m, 0, 18699096, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, 0, 18699100, 4))) = b
	*I(p.Add(a, k[47])) = b
	*I(p.Add(a, k[48])) = b
	*I(p.Add(a, base.MemoryEA(m, 0, 18699164, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, 0, 18699168, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, 0, 18699172, 4))) = b
	if l0 == b {
		c = l1
		goto b
	}
	f = Fn61769(m, 18663552, l0, 256, 32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, k[51])) = f
	if f != 0 {
		goto f
	}
	d = 18699080
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 0
	e = 1
d:
	return e
b:
	if c == 0 {
		goto e
	}
	g = Fn61769(m, 18663808, c, 256, 32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, k[52])) = g
	if g != 0 {
		goto e
	}
	d = 18699088
	goto c
a:
	return 0
f:
	o = *I(p.Add(a, k[53]))
	c = o
	goto b
e:
	h = 0
	j = *I(p.Add(a, k[49]))
	if j == h {
		e = h
		goto d
	}
	r = 0
	l = Fn61769(m, 18664064, j, 256, 32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, k[50])) = l
	if l != 0 {
		e = r
		goto d
	}
	d = 18699096
	goto c
}
func Fn63607(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, y, z, f, A, C, g, n, o, D, K, L, q, E, c, N i
	var O, P, Q, R, S, T, r, h, d, s, F, e, G, t, H, U i
	var J, w, V, j, W, x i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1004468, 4)))
	*I(p.Add(a, v(u(l0))+v(k[54]))) = l
	y = 137
	z = *I(p.Add(a, v(u(l0))+68))
	f = *I(p.Add(a, v(u(l0))+60))
	if f < 0 {
		goto d
	}
	A = f
e:
	if u(A) <= u(l) {
		x = y
		goto a
	}
	C = l0 + 64
	g = l
	n = z
	o = f
	D = i(u(f) >> 31)
f:
	K = i(*B(p.Add(a, v(u(l0))+v(k[55]))))
	if K != 1 {
		r = g
		h = n
		d = o
		goto b
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if D&1 != 0 {
		goto g
	}
	q = C
h:
	if q == 0 {
		r = g
		h = n
		d = o
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1004472, 4)))
	c = q + g*4592
	N = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	P = m.T0[O].(func(*base.Module, i, i) i)(m, E, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto i
	}
	if P != 0 {
		goto j
	}
	R = *I(p.Add(a, v(u(l0))+68))
	S = *I(p.Add(a, v(u(l0))+60))
	T = *I(p.Add(a, v(u(l0))+v(k[54])))
	r = T
	h = R
	d = S
b:
	s = r + 1
	*I(p.Add(a, v(u(l0))+v(k[54]))) = s
	if d < 0 {
		goto k
	}
	F = d
l:
	if u(s) < u(F) {
		g = s
		n = h
		o = d
		D = i(u(d) >> 31)
		goto f
	}
	x = y
a:
	return x
d:
	A = z
	goto e
j:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4)))
	G = 64
	if u(e) < u(G) {
		goto m
	}
	t = G
n:
	*I(p.Add(a, v(u(l0))+v(k[56]))) = t
	H = l0 + 1003360
	if e == 0 {
		J = t
		goto o
	}
	if e == 0 {
		goto p
	}
	base.MemoryCopy(m, H, c, e)
p:
	U = *I(p.Add(a, v(u(l0))+v(k[56])))
	J = U
o:
	w = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(H+J)), 0, 1))) = b(w)
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1112, 4)))
	j = *I(p.Add(a, v(u(c))+1100))
	if j == w {
		goto c
	}
	if j == 0 {
		goto c
	}
	base.MemoryCopy(m, l0+1003432, c+72, j)
c:
	*I(p.Add(a, v(u(l0))+v(k[57]))) = V
	*I(p.Add(a, v(u(l0))+v(k[58]))) = j
	W = *I(p.Add(a, v(u(l0))+v(k[54])))
	*I(p.Add(a, v(u(l0))+v(k[59]))) = W + 1
	x = w
	goto a
g:
	q = L
	goto h
i:
	return 0
k:
	F = h
	goto l
m:
	t = e
	goto n
}
func Fn63878(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, y, z, f, A, C, g, n, o, D, K, L, q, E, c, N i
	var O, P, Q, R, S, T, r, h, d, s, F, e, G, t, H, U i
	var J, w, V, j, W, x i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1004468, 4)))
	*I(p.Add(a, v(u(l0))+v(k[54]))) = l
	y = 137
	z = *I(p.Add(a, v(u(l0))+68))
	f = *I(p.Add(a, v(u(l0))+60))
	if f < 0 {
		goto d
	}
	A = f
e:
	if u(A) <= u(l) {
		x = y
		goto a
	}
	C = l0 + 64
	g = l
	n = z
	o = f
	D = i(u(f) >> 31)
f:
	K = i(*B(p.Add(a, v(u(l0))+v(k[55]))))
	if K != 1 {
		r = g
		h = n
		d = o
		goto b
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if D&1 != 0 {
		goto g
	}
	q = C
h:
	if q == 0 {
		r = g
		h = n
		d = o
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1004472, 4)))
	c = q + g*4592
	N = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	P = m.T0[O].(func(*base.Module, i, i) i)(m, E, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto i
	}
	if P != 0 {
		goto j
	}
	R = *I(p.Add(a, v(u(l0))+68))
	S = *I(p.Add(a, v(u(l0))+60))
	T = *I(p.Add(a, v(u(l0))+v(k[54])))
	r = T
	h = R
	d = S
b:
	s = r + 1
	*I(p.Add(a, v(u(l0))+v(k[54]))) = s
	if d < 0 {
		goto k
	}
	F = d
l:
	if u(s) < u(F) {
		g = s
		n = h
		o = d
		D = i(u(d) >> 31)
		goto f
	}
	x = y
a:
	return x
d:
	A = z
	goto e
j:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4)))
	G = 64
	if u(e) < u(G) {
		goto m
	}
	t = G
n:
	*I(p.Add(a, v(u(l0))+v(k[56]))) = t
	H = l0 + 1003360
	if e == 0 {
		J = t
		goto o
	}
	if e == 0 {
		goto p
	}
	base.MemoryCopy(m, H, c, e)
p:
	U = *I(p.Add(a, v(u(l0))+v(k[56])))
	J = U
o:
	w = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(H+J)), 0, 1))) = b(w)
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1112, 4)))
	j = *I(p.Add(a, v(u(c))+1100))
	if j == w {
		goto c
	}
	if j == 0 {
		goto c
	}
	base.MemoryCopy(m, l0+1003432, c+72, j)
c:
	*I(p.Add(a, v(u(l0))+v(k[57]))) = V
	*I(p.Add(a, v(u(l0))+v(k[58]))) = j
	W = *I(p.Add(a, v(u(l0))+v(k[54])))
	*I(p.Add(a, v(u(l0))+v(k[59]))) = W + 1
	x = w
	goto a
g:
	q = L
	goto h
i:
	return 0
k:
	F = h
	goto l
m:
	t = e
	goto n
}
func Fn64410(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, g, q, k, r, c, F, G, s, l, t, w, H, x, y, z i
	var K, h, A, n, L, d, C, e, N, O, P, Q, R, S, f, T i
	var D, U, V i
	var W, o j
	E = m.G0
	g = E - 16
	m.G0 = g
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if q == 0 {
	} else {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 44, 4)))
		if k == 0 {
		} else {
			W = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 2048, 8)))
			*J(p.Add(a, v(u(k))+2048)) = W + 1
		}
	}
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 480, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = o
	r = base.I32_wrap_i64(j(v(o) >> 32))
	c = *I(p.Add(a, v(u(l0))+472))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	if F != 0 {
		G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
		s = 4
		l = G + s
		t = *I(p.Add(a, v(u(c))+28))
		w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+t)), 0, 1))))
		if w&s == 0 {
			n = l
		} else {
			H = *I(p.Add(a, v(u(c))+32))
			x = l
			y = w
			for {
				z = x + H
				if y&2 == 0 {
					h = z
				} else {
					K = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
					h = K + 4
				}
				A = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+t)), 0, 1))))
				if A&4 != 0 {
					x = h
					y = A
					continue
				}
				break
				break
			}
			n = h
		}
	} else {
		n = 0
	}
	if n != r {
		d = base.I32_wrap_i64(o)
		C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
		e = r
		for {
			if e != 0 {
				O = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+C)), 0, 1))))
				if O&1 == 0 {
					S = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
					f = e - S
				} else {
					P = *I(p.Add(a, base.MemoryEA(m, v(u(e+-4)), 0, 4)))
					Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
					R = *I(p.Add(a, v(u(d))+8))
					f = P + (Q+-1)*R + 4
				}
			} else {
				N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
				f = N
			}
			*I(p.Add(a, v(u(l0))+484)) = f
			T = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+C)), 0, 1))))
			if T&4 != 0 {
				e = f
				continue
			}
			break
			break
		}
	} else {
		L = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 488, 1))) = b(L)
	}
	D = Fn64494(m, c, l1, g+8)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		return 0
	}
	if D != 0 {
	} else {
		V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 508, 4)))
		*I(p.Add(a, v(u(l0))+508)) = V + 1
	}
	m.G0 = g + 16
	return D
}
func Fn64574(m *base.Module, l0 int32) int32 {
	var C u
	a := m.M
	var D, e, E, n, F, o, c, f, G, H, q, g, r, K, L, N i
	var O, s, P, Q, t, R, S, T, w, b, V, W, X, Y, Z, x i
	var aa, ab, y, ac, ad, z, d, ae, A, h, B, k, af, ag i
	var l j
	_, _, _, _, _, _ = E, N, Q, S, Y, ag
	D = m.G0
	e = D - 8192
	m.G0 = e
	E = Fn9559(m, 23987756, 0)
	a = m.M
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = l
	n = l0 + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8))) = l
	*J(p.Add(a, v(u(l0))+16)) = 22011707392
	*I(p.Add(a, v(u(l0))+24)) = 233945
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = 8192
	*I(p.Add(a, u(n))) = e
	F = 0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 23987744, 4)))
	if o == F {
		goto d
	}
	c = o
g:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if f == 0 {
		goto d
	}
	G = 0
	H = *I(p.Add(a, base.MemoryEA(m, 0, 23987748, 4)))
	if c == H {
		goto h
	}
	q = G
i:
	*I(p.Add(a, v(u(l0))+20)) = q
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	if g&4 != 0 {
		goto j
	}
	r = *I(p.Add(a, v(u(f))+12))
	if r == 0 {
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	N = m.T0[L].(func(*base.Module, i, i) i)(m, K, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
a:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if w != 0 {
		c = w
		goto g
	}
d:
	b = l0 + 16
	V = *I(p.Add(a, base.MemoryEA(m, 0, 23987752, 4)))
	if V != 2 {
		goto c
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if W != 1073741824 {
		goto c
	}
	X = *I(p.Add(a, v(u(l0))+36))
	if X == 0 {
		goto c
	}
	Y = Fn64671(m, 0, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
c:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if x&1 == 0 {
		y = x
		goto k
	}
	aa = *I(p.Add(a, v(u(b))+8))
	Fn9058(m, aa)
	a = m.M
	ab = *I(p.Add(a, v(u(b))+24))
	y = ab
k:
	if y&2 == 0 {
		goto e
	}
	ac = *I(p.Add(a, v(u(b))+4))
	if ac&-2 != 4 {
		goto e
	}
	ad = *I(p.Add(a, v(u(b))+16))
	Fn9058(m, ad)
	a = m.M
e:
	*I(p.Add(a, v(u(b))+24)) = 0
	z = 23987756
l:
	C++
	if C&16383 == 0 {
		base.SpinRelax()
	}
	d = *I(p.Add(a, base.MemoryEA(m, 23987756, 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, 23987756, 4, 4)))
	A = 0
	h = d & 2147483647
	if h == 1 {
		goto m
	}
	B = d + -1
n:
	if h == 2147483647 {
		goto o
	}
	k = B
p:
	af = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, z, i(0), 4))), base.Ui32(d), base.Ui32(k)))
	if d != af {
		goto l
	}
	if k != 0 {
		goto f
	}
	if ae != 0 {
		goto q
	}
	if -1 < d {
		goto f
	}
q:
	ag = Fn9368(m, z, h)
	a = m.M
f:
	m.G0 = e + 8192
	return 0
h:
	q = 5
	goto i
j:
	s = 260
	if g&s != s {
		goto r
	}
	P = *I(p.Add(a, base.MemoryEA(m, 0, 23987844, 4)))
	Q = Fn64651(m, P, l0)
	a = m.M
	goto a
b:
	return 0
r:
	t = 516
	if g&t != t {
		goto a
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	S = Fn64674(m, R, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	goto a
m:
	B = A
	goto n
o:
	k = A
	goto p
}
func Fn64652(m *base.Module, l0 int32) int32 {
	var L u
	a := m.M
	var N, t, w, O, P, Q, R, d, g, x, c, S, T, V, W, y i
	var b, z, X, Y, A, Z, e, C, D, E, aa, n, ab, o, h, F i
	var f, ac, G, q, H, r, ad, ae, s, K i
	var l, af, ag, ah, ai j
	_, _, _ = Q, X, ae
	N = 0
	t = -1
	w = *I(p.Add(a, base.MemoryEA(m, 0, 23987844, 4)))
	if w == N {
		s = t
		goto b
	}
	O = 0
	P = i(*B(p.Add(a, k[60])))
	if P&1 == O {
		s = t
		goto b
	}
	Q = Fn9563(m, w+73744, 0)
	a = m.M
	R = 0
	d = *I(p.Add(a, k[61]))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if g == R {
		goto c
	}
	x = g
	c = d + 112
f:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c+-88)), 0, 4)))
	if S != 65536 {
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c+-52)), 0, 4)))
	if T != 1 {
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c+-56)), 0, 4)))
	if V != 6 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c+-72)), 0, 8))) = base.I64_extend_i32_s(l0)
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, u(c))) = W & -3
	o = 0
	h = d
d:
	K = h + i(k[62])
	F = h + 73744
g:
	L++
	if L&16383 == 0 {
		base.SpinRelax()
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	G = 0
	q = f & 2147483647
	if q == 1 {
		goto h
	}
	H = f + -1
i:
	if q == 2147483647 {
		goto j
	}
	r = H
k:
	ad = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, F, i(0), 4))), base.Ui32(f), base.Ui32(r)))
	if f != ad {
		goto g
	}
	if r != 0 {
		goto e
	}
	if ac != 0 {
		goto l
	}
	if -1 < f {
		goto e
	}
l:
	ae = Fn9368(m, F, q)
	a = m.M
e:
	s = o
b:
	return s
c:
	b = d + g*144
	base.MemoryFill(m, b+16, i(0), i(144))
	z = 1
	X = 0
	Y = *I(p.Add(a, k[63]))
	A = Y + z
	*I(p.Add(a, k[63])) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4))) = 60
	*I(p.Add(a, v(u(b))+16)) = A
	Z = m.G0
	e = Z - 32
	C = e + 8
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = l
	D = e + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = l
	E = e + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = l
	af = *J(p.Add(a, u(e)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+120)), 0, 8))) = af
	ag = *J(p.Add(a, u(C)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+128)), 0, 8))) = ag
	ah = *J(p.Add(a, u(D)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8))) = ah
	ai = *J(p.Add(a, u(E)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+144)), 0, 8))) = ai
	*J(p.Add(a, v(u(b))+40)) = base.I64_extend_i32_s(l0)
	*I(p.Add(a, v(u(b))+32)) = 254944
	aa = 0
	*I(p.Add(a, v(u(b))+48)) = aa
	*J(p.Add(a, v(u(b))+24)) = 8590000128
	*J(p.Add(a, v(u(b))+56)) = 4294967302
	n = *I(p.Add(a, k[61]))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	*I(p.Add(a, v(u(n))+4)) = ab + 1
	o = z
	h = n
	goto d
m:
	if 511 < u(g) {
		o = -2
		h = d
		goto d
	}
	goto c
a:
	y = x + -1
	if y != 0 {
		x = y
		c = c + 144
		goto f
	}
	goto m
h:
	H = G
	goto i
j:
	r = G
	goto k
}
func Fn64790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var t, b, w, h, f, x, l, n, o, q, y, c, z, g, A, d i
	var C, r, D, s, E, F, G, H, J, K, L, N, O, e, P i
	var Q j
	_, _ = C, K
	t = m.G0
	b = t - 16
	m.G0 = b
	w = m.G1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(w+384)), 0, 4)))
	if h == 0 {
		goto d
	}
	l = h
	n = 0
	o = 1
e:
	q = Fn15808(m, l, l0, l1, l2, l3, l4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 872, 4)))
	if c == 0 {
		goto f
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4260, 4)))
	g = 0
	A = *I(p.Add(a, base.MemoryEA(m, 0, 17821784, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, 0, 17821795, 1))))
	C = base.B2i32(d < g)
	if d < g {
		goto g
	}
	r = 17821784
h:
	D = *I(p.Add(a, k[64]))
	if d < g {
		goto i
	}
	s = d
j:
	Fn15659(m, b+14, z, r, s)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 14, 1))))
	base.AtomicStore32_8(m, c, i(9081), F)
	Fn15518(m, c, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
f:
	if o != 0 {
		e = q
		goto c
	}
	Fn27256(m, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = q
c:
	m.G0 = b + 16
	return e
b:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	e = 1
	goto c
a:
	J = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	if J == 0 {
		goto m
	}
	m.ExcPending = 1
	goto b
d:
	f = Fn27255(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if f == 0 {
		goto l
	}
	l = f
	n = f
	o = 0
	goto e
g:
	r = A
	goto h
i:
	s = D
	goto j
m:
	m.G0 = b
	K = Fn9042(m, i(Q))
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	Fn52473(m, 240672)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	Fn9043(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	e = 1
	goto c
k:
	return 0
}
func Fn64856(m *base.Module, l0 int32) int32 {
	var C u
	a := m.M
	var q, D, d, r, s, t, e, E, F, k, G, H, J, K, L, N i
	var O, P, Q, R, S, w, h, T, l, V, f, W, X, Y, Z, aa i
	var ab, x, c, y, g, ac, z, n, A, o, ad, ae i
	var af j
	_, _ = Q, ae
	q = 0
	D = m.G0
	d = D - 16
	m.G0 = d
	r = 17697152
	s = Fn9559(m, r, q)
	a = m.M
	if s != 0 {
		goto f
	}
	t = r
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = t
	e = 3
	E = i(*B(p.Add(a, base.MemoryEA(m, 0, 17697188, 1))))
	if E != 0 {
		c = e
		goto a
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if F != 1 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if k == 0 {
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 5852, 4)))
	if G == 0 {
		goto h
	}
	c = 1
a:
	if s != 0 {
		goto c
	}
	y = 17697152
i:
	C++
	if C&16383 == 0 {
		base.SpinRelax()
	}
	g = *I(p.Add(a, base.MemoryEA(m, 17697152, 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, 17697152, 4, 4)))
	z = 0
	n = g & 2147483647
	if n == 1 {
		goto j
	}
	A = g + -1
k:
	if n == 2147483647 {
		goto l
	}
	o = A
m:
	ad = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, y, i(0), 4))), base.Ui32(g), base.Ui32(o)))
	if g != ad {
		goto i
	}
	if o != 0 {
		goto c
	}
	if ac != 0 {
		goto n
	}
	if -1 < g {
		goto c
	}
n:
	ae = Fn9368(m, y, n)
	a = m.M
c:
	m.G0 = d + 16
	return c
f:
	t = q
	goto g
o:
	if N != 0 {
		c = e
		goto a
	}
	S = 1
	*B(p.Add(a, v(u(l0))+17)) = b(S)
	w = *I(p.Add(a, u(l0)))
	if w == 0 {
		goto p
	}
	h = w
q:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 436, 4)))
	if T != 11 {
		goto d
	}
	l = *I(p.Add(a, v(u(h))+100))
	if l == 0 {
		goto d
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 176, 4)))
	if V != 0 {
		c = e
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 216, 4)))
	if f == 0 {
		goto d
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	if W|X != 0 {
		c = e
		goto a
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4)))
	if Y|Z != 0 {
		c = e
		goto a
	}
	aa = *I(p.Add(a, v(u(f))+8))
	if aa != 0 {
		c = e
		goto a
	}
	ab = *I(p.Add(a, v(u(f))+12))
	if ab != 0 {
		c = e
		goto a
	}
d:
	x = *I(p.Add(a, v(u(h))+4))
	if x != 0 {
		h = x
		goto q
	}
p:
	c = 0
	goto a
e:
	P = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Q = Fn22857(m, d+8)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto r
	}
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
r:
	return 0
b:
	K = *I(p.Add(a, u(l0)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 10282684
	N = Fn23974(m, L, K, 2048, d+12)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto e
	}
	goto o
h:
	H = Fn15141(m, k, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto e
	}
	if H == 0 {
		goto b
	}
	c = 2
	goto a
j:
	A = z
	goto k
l:
	o = z
	goto m
}
func Fn65763(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, b, h, q, r, s, j, f, t, w, x, y, z, e, c, K i
	var L, A, k, d, N, O, C, l, D, n, E, g, P, F, G, o i
	if l1 == 1 {
		goto a
	}
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	b = l1 & 15
	if b == 0 {
		goto f
	}
	h = l0 + b
	q = l0 + 1
	if u(b) < 5 {
		e = l0
		c = q
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 4)))
	if r != s {
		goto g
	}
	j = 0
h:
	f = l0 + j
	t = f + 5
	if u(h+-3) <= u(t) {
		goto i
	}
	w = 4
	x = j + w
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f+w)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if y == z {
		j = x
		goto h
	}
	l = i(u(base.I32_ctz(z^y))>>3) + x
c:
	if l != b+-1 {
		o = 0
		goto d
	}
f:
	if u(l1) < 16 {
		goto a
	}
	D = b
	n = l0 + b
j:
	E = 0
	g = E
k:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(n+g)), 0, 4)))
	if P != J*16843009 {
		o = E
		goto d
	}
	if base.B2i32(11 < u(g)) == 0 {
		g = g + 4
		goto k
	}
	F = 16
	G = D + F
	if G != l1 {
		D = G
		n = n + F
		goto j
	}
a:
	o = 1
d:
	return o
g:
	l = i(u(base.I32_ctz(s^r)) >> 3)
	goto c
b:
	if u(h+-1) <= u(c) {
		k = e
		d = c
		goto e
	}
	K = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
	L = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
	if K != L {
		k = e
		d = c
		goto e
	}
	A = 2
	k = e + A
	d = c + A
e:
	if u(h) <= u(d) {
		C = d
		goto l
	}
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	C = d + base.B2i32(N == O)
l:
	l = C - q
	goto c
i:
	e = f + 4
	c = f + 5
	goto b
}
func Fn66141(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int64) int32 {
	a := m.M
	var k, f, l, n, o, q, r, U, b, c, e, V, s, g, t, w i
	var W, x, y, h, z, A, B, C, D, E, F, G, J, K, X, L i
	var N, d, Y, Z, aa, ab, ac, ad, ae i
	var O, P, Q, R, T j
	k = l1 + 1
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if f <= -1 {
		goto e
	}
	b = f & 255
	c = k
a:
	e = i(u(b) >> 3)
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 16, 4)))
	s = V + l4
	g = e + -1
	if 31 < u(g) {
		goto f
	}
	t = *I(p.Add(a, v(u(l4))+12))
	w = i(1) << (uint(g) % 32)
	if t&w == 0 {
		goto g
	}
	d = 0
b:
	if d != 0 {
		goto h
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 32, 4)))
	Z = m.T0[Y].(func(*base.Module, i, i, i, j, i, j) i)(m, l0, c, l2, base.I64_extend_i32_u(b), l4, l5)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto d
	}
	return Z
e:
	O = 255
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	P = base.I64_extend_i32_u(f)&O<<57 | base.I64_extend_i32_u(l)&O
	if -1 < l {
		goto i
	}
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 1))))
	Q = base.I64_rotl(P, j(57))&-1125899906842624 | base.I64_extend_i32_u(n)&255
	if -1 < n {
		goto j
	}
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 3, 1))))
	R = base.I64_rotl(Q, j(57))&-8796093022208 | base.I64_extend_i32_u(o)&255
	if -1 < o {
		goto k
	}
	T = j(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))))
	if T < 0 {
		goto l
	}
	b = base.I32_wrap_i64(base.I64_rotl(base.I64_rotl(R, j(57))&-68719476736|T, j(28)))
	c = l1 + 5
	goto a
k:
	b = base.I32_wrap_i64(base.I64_rotl(R, j(21)))
	c = l1 + 4
	goto a
l:
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 2))))
	if q == 0 {
		goto m
	}
	r = l0 + q
	U = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, u(r))) = U | base.I32_wrap_i64(l5)
m:
	return 0
i:
	b = base.I32_wrap_i64(base.I64_rotl(P, j(7)))
	c = l1 + 2
	goto a
j:
	b = base.I32_wrap_i64(base.I64_rotl(Q, j(14)))
	c = l1 + 3
	goto a
h:
	ab = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 10, 2))))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab&15<<2)), 14734704, 4)))
	ad = m.T0[ac].(func(*base.Module, i, i, i, j, i, j) i)(m, l0, c, l2, base.I64_extend_i32_u(d-l4)<<32|base.I64_extend_i32_u(b), l4, l5)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto d
	}
	return ad
f:
	W = i(*H(p.Add(a, v(u(l4))+10)))
	x = W + l4
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if u(e) < u(y) {
		goto c
	}
	h = x
	z = y
n:
	A = h + 6
	B = e - z
	C = i(u(B) >> 4)
	D = i(*H(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 2))))
	if u(D) <= u(C) {
		goto o
	}
	E = B & 15
	F = i(1) << (uint(E) % 32)
	G = A + C<<2
	J = i(*H(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 2))))
	if F&J != 0 {
		goto c
	}
	K = 12
	X = i(*H(p.Add(a, base.MemoryEA(m, v(u(G)), 2, 2))))
	d = s + (E-base.I32_popcnt(i(j(F)+j(i(-1)))&J))*K + X*K
	goto b
g:
	d = s + (g-base.I32_popcnt(t&i(j(w)+j(i(-1)))))*12
	goto b
c:
	d = 0
	goto b
o:
	L = A + D<<2
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if u(N) <= u(e) {
		h = L
		z = N
		goto n
	}
	goto c
d:
	return 0
}
